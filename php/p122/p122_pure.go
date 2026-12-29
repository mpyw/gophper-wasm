//go:build !arm64 && !amd64

package p122
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p121"
"unsafe"
)
func Fn2285(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,bn,bo,bp,b,an,L,bq,aw,ax,c,d,o,ay,az,N int32
var z,ao,g,O,Z,ap,br,aA,aB,aC,aD,aE,aF,G,t,u int32
var aa,aG,H,bs,aH,aI,A,bt,bu,B,aJ,aK,aq,bv,ab,P int32
var aL,aM,ac,Q,bw,aN,aO,p,aP,bx,by,R,C,ar,h,S int32
var ad,as,bz,aQ,aR,aS,aT,aU,aV,I,v,w,ae,af,T,bA int32
var aW,aX,x,bB,bC,J,ag,aY,k,l,aZ,a0,bD,bE,a1,a2 int32
var a3,bF,bG,bH,a4,bI,a5,a6,bJ,bK,a7,bL,bM,U,bN,ah int32
var a8,ai,bO,a9,y,D,bP,V,bQ,aj,ba,ak,bR,bb,n,E int32
var bS,at,al,bT,K,bU,au,bc,am,bV,bd,be,q,r,W,X int32
var bW,f,bf,bg,bX,i,j,av,Y,bY,bh,bi,F,bj,bk,bZ int32
var b0,bl,b1,b2,b3,b4,b5,bm,s int32
e=0
bn=m.G0
bo=m.G4
if bn-bo<65536{goto z
}
bp=m.G0
b=bp-16
m.G0=b
an= *_i32(a,uint32(l0))
if uint32(l1)<=uint32(an){c=an
goto n
}
L=an
A:bq=int32(*_u8(a,uint32(L)))
aw=bq-9
if 23<uint32(aw){c=L
goto n
}
if int32(1)<<(uint(aw)%32)&8388627==0{c=L
goto n
}
ax=L+1
if ax!=l1{L=ax
goto A
}
c=l1
n:if l1!=c{goto B
}
*_i32(a,uint32(l0))=c
s=e
d:m.G0=b+16
return s
z:base.Wasm_trap_unreachable()
for{}
C:if l1==F{goto D
}
bl=0
b1=int32(*_u8(a,uint32(c)))
b2=int32(*_u8(a,uint32(F)))
if b1!=b2{s=bl
goto d
}
b3=Fn2285(m,b+4,l1,l2,1)
a=m.M
if b3==0{s=bl
goto d
}
b4= *_i32(a,uint32(l2)+20)
if b4!=0{goto E
}
b5= *_i32(a,uint32(l2)+12)
if b5!=0{goto F
}
bm=0
G:s=bm
goto d
B:if 500<uint32(l3){goto H
}
d=1
o=c+d
*_i32(a,uint32(b)+4)=o
ay=int32(*_u8(a,uint32(c)))
switch ay-91{case 0:goto I
case 1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,17,18,20,21,22,23,24,26,27,28,29,30,31:goto s
case 11:goto J
case 19:goto K
case 25:goto L
case 32:goto M
default:}
if ay!=34{goto s
}
az=4
N=b+az
z=0
ao= *_i32(a,uint32(N))
if uint32(l1)<=uint32(ao){t=ao
u=z
goto f
}
g=ao
N:O=g+1
Z=int32(*_u8(a,uint32(g)))
if Z!=92{goto O
}
if l1==O{t=O
u=z
goto f
}
ap=g+2
br=int32(*_u8(a,uint32(g)+1))
switch br-34{case 0,13,58,64,68,76,80,82:G=ap
goto i
default:t=ap
u=z
case 83:goto P
}
f: *_i32(a,uint32(N))=t
aa=u
o:W=az
X=aa
j:if X!=0{f=W
goto a
}
i=1
j=0
b:av= *_i32(a,uint32(b)+4)
if uint32(l1)<=uint32(av){F=av
goto p
}
Y=av
Q:bY=int32(*_u8(a,uint32(Y)))
bh=bY-9
if 23<uint32(bh){F=Y
goto p
}
if int32(1)<<(uint(bh)%32)&8388627==0{F=Y
goto p
}
bi=Y+1
if bi!=l1{Y=bi
goto Q
}
F=l1
p: *_i32(a,uint32(l0))=F
*_i32(a,uint32(b)+4)=F
bj=0
if base.B2i32(l3!=bj)|i==bj{goto C
}
if l3!=0{goto R
}
bk=0
S:s=bk
goto d
H:s=e
goto d
a:bf=1
bg=l2+f<<2
bX= *_i32(a,uint32(bg))
*_i32(a,uint32(bg))=bX+bf
i=0
j=bf
goto b
T:bW=int32(*_u8(a,uint32(a1)))
if bW!=101{i=d
j=e
goto b
}
f=d
goto a
s: *_i32(a,uint32(b)+4)=c
bM=int32(*_u8(a,uint32(c)))
U=c+base.B2i32(bM==45)
if uint32(l1)<=uint32(U){y=U
D=e
goto k
}
bN=int32(*_u8(a,uint32(U)))
if uint32((bN-58)&255)<246{y=U
D=e
goto k
}
ah=1
a8=U+ah
if uint32(l1)<=uint32(a8){goto U
}
ai=a8
V:bO=int32(*_u8(a,uint32(ai)))
if uint32((bO-58)&255)<246{y=ai
D=ah
goto k
}
a9=ai+1
if uint32(a9)<uint32(l1){ai=a9
goto V
}
y=l1
D=ah
k:if l1==y{q=y
r=D
goto e
}
bP=int32(*_u8(a,uint32(y)))
V=y+base.B2i32(bP==46)
if uint32(l1)<=uint32(V){n=V
E=D
goto l
}
bQ=int32(*_u8(a,uint32(V)))
if uint32((bQ-58)&255)<246{n=V
E=D
goto l
}
aj=1
ba=V+aj
if uint32(l1)<=uint32(ba){goto W
}
ak=ba
X:bR=int32(*_u8(a,uint32(ak)))
if uint32((bR-58)&255)<246{n=ak
E=aj
goto l
}
bb=ak+1
if uint32(bb)<uint32(l1){ak=bb
goto X
}
n=l1
E=aj
l:if l1==n{q=n
r=E
goto e
}
if E==0{q=n
r=E
goto e
}
bS=int32(*_u8(a,uint32(n)))
if bS|32==101{goto Y
}
be=n
Z:q=be
r=1
e: *_i32(a,uint32(b)+4)=q
W=2
X=r
goto j
K:a5=c+4
if uint32(l1)<uint32(a5){goto aa
}
a6=a5
ab: *_i32(a,uint32(b)+4)=a6
if uint32(l1)<=uint32(o){f=d
goto a
}
bJ=int32(*_u8(a,uint32(c)+1))
if bJ!=117{goto ac
}
if uint32(l1)<=uint32(c+2){goto ad
}
bK=int32(*_u8(a,uint32(c)+2))
if bK!=108{goto ae
}
a7=c+3
if uint32(l1)<=uint32(a7){goto af
}
bL=int32(*_u8(a,uint32(a7)))
if bL==108{f=d
goto a
}
i=d
j=e
goto b
J:a2=c+5
if uint32(l1)<uint32(a2){goto ag
}
a3=a2
ah: *_i32(a,uint32(b)+4)=a3
if uint32(l1)<=uint32(o){f=d
goto a
}
bF=int32(*_u8(a,uint32(c)+1))
if bF!=97{goto ai
}
if uint32(l1)<=uint32(c+2){goto aj
}
bG=int32(*_u8(a,uint32(c)+2))
if bG!=108{goto ak
}
if uint32(l1)<=uint32(c+3){goto al
}
bH=int32(*_u8(a,uint32(c)+3))
if bH!=115{goto am
}
a4=c+4
if uint32(l1)<=uint32(a4){goto an
}
bI=int32(*_u8(a,uint32(a4)))
if bI==101{f=d
goto a
}
i=d
j=e
goto b
L:aZ=c+4
if uint32(l1)<uint32(aZ){goto ao
}
a0=aZ
ap: *_i32(a,uint32(b)+4)=a0
if uint32(l1)<=uint32(o){f=d
goto a
}
bD=int32(*_u8(a,uint32(c)+1))
if bD!=114{goto aq
}
if uint32(l1)<=uint32(c+2){goto ar
}
bE=int32(*_u8(a,uint32(c)+2))
if bE!=117{goto as
}
a1=c+3
if uint32(a1)<uint32(l1){goto T
}
f=d
goto a
M: *_i32(a,uint32(b)+12)=o
ac=o
at:if uint32(l1)<=uint32(ac){k=ac
l=e
goto c
}
Q=ac
au:bw=int32(*_u8(a,uint32(Q)))
aN=bw-9
if 23<uint32(aN){p=Q
goto t
}
if int32(1)<<(uint(aN)%32)&8388627==0{p=Q
goto t
}
aO=Q+1
if aO!=l1{Q=aO
goto au
}
p=l1
t: *_i32(a,uint32(b)+12)=p
if l1==p{k=p
l=e
goto c
}
aP=p+1
bx=int32(*_u8(a,uint32(p)))
if bx==125{goto av
}
*_i32(a,uint32(b)+12)=aP
by=int32(*_u8(a,uint32(p)))
if by!=34{goto aw
}
R=b+12
C=0
ar= *_i32(a,uint32(R))
if uint32(l1)<=uint32(ar){v=ar
w=C
goto g
}
h=ar
ax:S=h+1
ad=int32(*_u8(a,uint32(h)))
if ad!=92{goto ay
}
if l1==S{v=S
w=C
goto g
}
as=h+2
bz=int32(*_u8(a,uint32(h)+1))
switch bz-34{case 0,13,58,64,68,76,80,82:I=as
goto m
default:v=as
w=C
case 83:goto az
}
g: *_i32(a,uint32(R))=v
ae=w
q:af= *_i32(a,uint32(b)+12)
if ae==0{k=af
l=e
goto c
}
if uint32(l1)<=uint32(af){x=af
goto r
}
T=af
aA:bA=int32(*_u8(a,uint32(T)))
aW=bA-9
if 23<uint32(aW){x=T
goto r
}
if int32(1)<<(uint(aW)%32)&8388627==0{x=T
goto r
}
aX=T+1
if aX!=l1{T=aX
goto aA
}
x=l1
r:if l1==x{k=x
l=e
goto c
}
*_i32(a,uint32(b)+12)=x+1
bB=int32(*_u8(a,uint32(x)))
if bB!=58{goto aB
}
bC=Fn2285(m,b+12,l1,l2,l3+2)
a=m.M
J= *_i32(a,uint32(b)+12)
if bC==0{goto aC
}
if l1==J{goto aD
}
ag=J+1
*_i32(a,uint32(b)+12)=ag
aY=int32(*_u8(a,uint32(J)))
if aY==44{ac=ag
goto at
}
if aY==125{goto aE
}
*_i32(a,uint32(b)+4)=J
k=ag
l=e
c: *_i32(a,uint32(b)+4)=k
W=3
X=l
goto j
I: *_i32(a,uint32(b)+8)=o
aG=0
if uint32(l1)<=uint32(o){P=o
goto h
}
H=o
u:bs=int32(*_u8(a,uint32(H)))
aH=bs-9
if 23<uint32(aH){A=H
goto v
}
if int32(1)<<(uint(aH)%32)&8388627==0{A=H
goto v
}
aI=H+1
if aI!=l1{H=aI
goto u
}
A=l1
v: *_i32(a,uint32(b)+8)=A
if l1==A{P=A
goto h
}
bt=int32(*_u8(a,uint32(A)))
if bt!=93{goto aF
}
aK=A
aG:aq=1
bv= *_i32(a,uint32(l2)+20)
*_i32(a,uint32(l2)+20)=bv+aq
*_i32(a,uint32(b)+4)=aK+aq
W=aG
X=aq
goto j
aH:t=G
u=z
goto f
i:if uint32(G)<uint32(l1){g=G
goto N
}
goto aH
aI:t=O
u=1
goto f
O:if Z==0{goto aJ
}
if Z==34{goto aI
}
G=O
goto i
aJ: *_i32(a,uint32(N))=O
aa=Z
goto o
P:if l1-ap<4{goto aK
}
aA=int32(*_u8(a,uint32(g)+2))
if 245<uint32((aA-58)&255){goto w
}
switch aA-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto w
default:t=g+3
u=z
goto f
}
aK: *_i32(a,uint32(N))=l1
aa=0
goto o
w:aB=int32(*_u8(a,uint32(g)+3))
if 245<uint32((aB-58)&255){goto aL
}
switch aB-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:t=g+4
u=z
goto f
}
aL:aC=g+5
aD=int32(*_u8(a,uint32(g)+4))
if 245<uint32((aD-58)&255){goto aM
}
switch aD-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:t=aC
u=z
goto f
}
aM:aE=g+6
aF=int32(*_u8(a,uint32(aC)))
if 245<uint32((aF-58)&255){goto aN
}
switch aF-65{case 0,1,2,3,4,5,32,33,34,35,36,37:G=aE
goto i
default:}
*_i32(a,uint32(N))=g+6
aa=0
goto o
aN:G=aE
goto i
x: *_i32(a,uint32(b)+4)=aL
W=aG
X=aM
goto j
h:aL=P
aM=0
goto x
aO:P=ab
goto h
aP:ab=B+1
*_i32(a,uint32(b)+8)=ab
if uint32(ab)<uint32(l1){H=ab
goto u
}
goto aO
aF:bu=Fn2285(m,b+8,l1,l2,l3+2)
a=m.M
B= *_i32(a,uint32(b)+8)
if bu==0{P=B
goto h
}
if l1==B{P=B
goto h
}
aJ=int32(*_u8(a,uint32(B)))
if aJ==44{goto aP
}
if aJ!=93{aL=B
aM=0
goto x
}
aK=B
goto aG
aw:k=p+1
l=e
goto c
aB:k=x+1
l=e
goto c
av:k=aP
l=1
goto c
aQ:v=I
w=C
goto g
m:if uint32(I)<uint32(l1){h=I
goto ax
}
goto aQ
aR:v=S
w=1
goto g
ay:if ad==0{goto aS
}
if ad==34{goto aR
}
I=S
goto m
aS: *_i32(a,uint32(R))=S
ae=ad
goto q
az:if l1-as<4{goto aT
}
aQ=int32(*_u8(a,uint32(h)+2))
if 245<uint32((aQ-58)&255){goto y
}
switch aQ-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto y
default:v=h+3
w=C
goto g
}
aT: *_i32(a,uint32(R))=l1
ae=0
goto q
y:aR=int32(*_u8(a,uint32(h)+3))
if 245<uint32((aR-58)&255){goto aU
}
switch aR-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:v=h+4
w=C
goto g
}
aU:aS=h+5
aT=int32(*_u8(a,uint32(h)+4))
if 245<uint32((aT-58)&255){goto aV
}
switch aT-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:v=aS
w=C
goto g
}
aV:aU=h+6
aV=int32(*_u8(a,uint32(aS)))
if 245<uint32((aV-58)&255){goto aW
}
switch aV-65{case 0,1,2,3,4,5,32,33,34,35,36,37:I=aU
goto m
default:}
*_i32(a,uint32(R))=h+6
ae=0
goto q
aW:I=aU
goto m
aC:k=J
l=e
goto c
aD:k=J
l=e
goto c
aE:k=ag
l=1
goto c
ao:a0=l1
goto ap
aq:i=d
j=e
goto b
ar:f=d
goto a
as:i=d
j=e
goto b
ag:a3=l1
goto ah
ai:i=d
j=e
goto b
aj:f=d
goto a
ak:i=d
j=e
goto b
al:f=d
goto a
am:i=d
j=e
goto b
an:f=d
goto a
aa:a6=l1
goto ab
ac:i=d
j=e
goto b
ad:f=d
goto a
ae:i=d
j=e
goto b
af:f=d
goto a
U:y=l1
D=ah
goto k
W:n=l1
E=aj
goto l
Y:at=0
al=n+1
if l1==al{goto aX
}
bT=int32(*_u8(a,uint32(al)))
switch bT-43{case 0,2:goto aY
default:K=al
}
aZ:if uint32(l1)<=uint32(K){goto a0
}
bU=int32(*_u8(a,uint32(K)))
if uint32((bU-58)&255)<246{goto a1
}
au=1
bc=K+au
if l1==bc{goto a2
}
am=bc
a3:bV=int32(*_u8(a,uint32(am)))
if uint32((bV-58)&255)<246{q=am
r=au
goto e
}
bd=am+1
if bd!=l1{am=bd
goto a3
}
be=l1
goto Z
aX:q=al
r=at
goto e
aY:K=n+2
goto aZ
a0:q=K
r=at
goto e
a1:q=K
r=at
goto e
a2:q=l1
r=au
goto e
R:bk=j
goto S
D:bZ= *_i32(a,uint32(l2)+20)
if bZ==0{b0= *_i32(a,uint32(l2)+12)
s=base.B2i32(b0!=0)
goto d
}
s=1
goto d
E:s=2
goto d
F:bm=2
goto G
}
func Fn2478(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,a0,a1,a2,i,ai,a3,u,a4,v,f,a5,a6,w,a7,aj int32
var a8,I,J,ak,al,am,x,an,y,ao,a9,K,ba,L,ap,aq int32
var bb,ar,N,bc,as,bd,j,O,at,au,be,bf,bg,bh,bi,P int32
var bj,c,av,aw,bk,l,bl,z,bm,b,Q,bn,n,o,bo,bp int32
var bq,ax,R,br,g,A,bs,ay,B,bt,az,aA,e,bu,bv,C int32
var aB,S,aC,T,p,q,U,bw,bx,aD,aE,aF,D,E,by,bz int32
var bA,bB,F,aG,V,W,X,bC,aH,Y,bD,Z,aI,aJ,aa,bE int32
var bF,bG,bH,d,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT int32
var bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9 int32
var ca,cb,cc,cd,ce,cf,cg,aK,ab,aL,aM,aN,aO,aP,k,aQ int32
var G,h,r,s,ch,ci,cj,ck,cl,cm,aR,cn,co,cp,cq,cr int32
var t,aS,aT,aU,ac,cs,ct,cu,cv,cw,cx,cy,ad,cz,aV,ae int32
var af,ag,aW,aX,cA,cB,cC,cD,cE,cF int32
var cG,aY,cH,ah,aZ int64
_,_,_,_,_,_,_,_,_,_,_,_=bJ,bN,bQ,bV,bZ,b2,b7,cb,ce,ct,cx,cB
H=0
a0=m.G0
a1=m.G4
if a0-a1<65536{goto s
}
a2=m.G0
i=a2-16
m.G0=i
ai= *_i32(a,uint32(l0)+28)
if ai&-2!=2{goto t
}
v=l0+48
f= *(*int32)(unsafe.Add(a,_consts[0]))
a5=int32(*_u8(a,uint32(l0)+56))
if a5==8{goto u
}
K=f
v:if K!=0{goto w
}
Fn11503(m,9,1,0,18,v)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
b:m.G0=i+16
return
s:base.Wasm_trap_unreachable()
for{}
t:Fn11502(m,2,3)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
u=0
Fn11503(m,1,u,u,u,u)
a=m.M
a4=m.ExcPending
if a4==0{goto b
}
a:return
m:Fn11503(m,9,2,0,17,L)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto b
e:bj= *_i32(a,uint32(v))
c= *_i32(a,uint32(bj-8))
if j!=0{goto x
}
z=Fn11470(m,1,32)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(z)+24)=1625
*_i32(a,uint32(z)+12)=1626
*_i32(a,uint32(z)+8)=1627
b=z
y:if P==0{goto z
}
Q= *_i32(a,uint32(c)+12)
if Q<=0{goto A
}
bn= *_i32(a,uint32(c)+uint32(_consts[1]))
n=0
o=c+2064
B:if bn!=0{goto C
}
bo= *_i32(a,uint32(o-2048))
if bo!=0{goto f
}
bp= *_i32(a,uint32(o-1024))
if bp!=0{goto f
}
bq= *_i32(a,uint32(o))
if bq==0{R=n
goto n
}
f:ax=n+1
if Q!=ax{n=ax
o=o+4
goto B
}
R=Q
n:ah=base.I64_extend_i32_u(R)
D: *_i64(a,uint32(i)+8)=ah
aZ=ah
E:br=m.G0
g=br-48
m.G0=g
if j!=0{goto F
}
A=9844351
G:bs=Fn37997(m,A)
a=m.M
ay=Fn37984(m,A,47,bs+1)
a=m.M
if ay!=0{goto H
}
B=A
I:bt=Fn37997(m,B)
a=m.M
az=Fn37984(m,B,92,bt+1)
a=m.M
if az!=0{goto J
}
aA=B
K:e=Fn11471(m,aA)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv=Fn37997(m,e)
a=m.M
C=Fn37984(m,e,46,bv+1)
a=m.M
if C==0{goto o
}
aB=9255516
S=0
aC=int32(*_u8(a,uint32(C)))
if aC==S{D=aB
E=S
goto g
}
T=C+1
p=aB
q=aC
L:U=int32(*_u8(a,uint32(p)))
if U==0{goto M
}
if q==U{goto p
}
bw=Fn37838(m,q)
a=m.M
bx=Fn37838(m,U)
a=m.M
if bw==bx{goto p
}
D=p
E=q
g:by=Fn37838(m,E)
a=m.M
bz=int32(*_u8(a,uint32(D)))
bA=Fn37838(m,bz)
a=m.M
if by-bA!=0{goto o
}
bB=0
*_u8(a,uint32(C))=uint8(bB)
o:F=Fn37997(m,e)
a=m.M
if F!=0{goto N
}
Fn11415(m,e)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG=Fn11471(m,8966687)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
d=bG
c:bI= *_i32(a,uint32(b)+12)
bJ=m.T0[bI].(func(*base.Module,int32,int32,int32)int32)(m,b,9606449,8)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL=Fn37997(m,d)
a=m.M
bM= *_i32(a,uint32(b)+12)
bN=m.T0[bM].(func(*base.Module,int32,int32,int32)int32)(m,b,d,bL)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(b)+12)
bQ=m.T0[bP].(func(*base.Module,int32,int32,int32)int32)(m,b,9605929,7)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(c)+4)
*_i32(a,uint32(g)+32)=bS
Fn2707(m,b,9773439,g+32)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *_i32(a,uint32(b)+12)
bV=m.T0[bU].(func(*base.Module,int32,int32,int32)int32)(m,b,9606449,8)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX=Fn37997(m,d)
a=m.M
bY= *_i32(a,uint32(b)+12)
bZ=m.T0[bY].(func(*base.Module,int32,int32,int32)int32)(m,b,d,bX)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(b)+12)
b2=m.T0[b1].(func(*base.Module,int32,int32,int32)int32)(m,b,9604385,8)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *_i32(a,uint32(c)+8)
*_i32(a,uint32(g)+16)=b4
Fn2707(m,b,9773439,g+16)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *_i32(a,uint32(b)+12)
b7=m.T0[b6].(func(*base.Module,int32,int32,int32)int32)(m,b,9605065,21)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9=Fn37997(m,d)
a=m.M
ca= *_i32(a,uint32(b)+12)
cb=m.T0[ca].(func(*base.Module,int32,int32,int32)int32)(m,b,d,b9)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd= *_i32(a,uint32(b)+12)
ce=m.T0[cd].(func(*base.Module,int32,int32,int32)int32)(m,b,9718092,14)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
Fn11415(m,d)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
aK= *_i32(a,uint32(c)+8)
if aK<=0{goto q
}
ab= *_i32(a,uint32(c)+4)
if ab<=0{goto q
}
aL=1
aM=0
aN=aM
aO=aL
aP=aM
k=H
O:aQ=aN
G=aO
h=0
r=aP
P:s=0
ch= *_i32(a,uint32(c)+uint32(_consts[2]))
if k<ch{t=s
goto d
}
ci= *_i32(a,uint32(c)+uint32(_consts[3]))
if ci<k{t=s
goto d
}
cj= *_i32(a,uint32(c)+uint32(_consts[4]))
if h<cj{t=s
goto d
}
ck= *_i32(a,uint32(c)+uint32(_consts[5]))
if ck<h{t=s
goto d
}
cl= *_i32(a,uint32(c)+uint32(_consts[1]))
if cl!=0{goto Q
}
cp= *_i32(a,uint32(c))
cq= *_i32(a,uint32(cp+k<<2))
cr=int32(*_u8(a,uint32(cq+h)))
t=cr
d:aS=t
R:if aS==base.I32_wrap_i64(aZ){goto S
}
aT=s
T:aU=aT|aQ
if base.B2i32(G!=128)&base.B2i32(h!=ab-aL)==0{goto U
}
ae=aU
af=r
ag=G<<1
V:aW=h+1
if ab!=aW{aQ=ae
G=ag
h=aW
r=af
goto P
}
aX=k+1
if aX!=aK{aN=ae
aO=ag
aP=af
k=aX
goto O
}
q:cA= *_i32(a,uint32(b)+12)
cB=m.T0[cA].(func(*base.Module,int32,int32,int32)int32)(m,b,9791186,3)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
m.G0=g+48
cD= *_i32(a,uint32(b)+24)
m.T0[cD].(func(*base.Module,int32))(m,b)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
w:bh= *_i32(a,uint32(K)+4)
Fn11503(m,3,1,bh+20,0,v)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto b
h:L=l0- -64
ap=int32(*_u8(a,uint32(l0)+72))
if ap!=6{goto W
}
ar= *_i32(a,uint32(L))
if ar==0{j=H
goto i
}
N=ar
X:bc= *_i32(a,uint32(N)+16)
as=N+20
bd=Fn37997(m,as)
a=m.M
if bc==bd{j=as
goto i
}
goto m
u:if f==0{goto h
}
a6= *_i32(a,uint32(v))
w= *_i32(a,uint32(a6)+16)
if w==f{goto h
}
a7=int32(*_u8(a,uint32(f)+16))
if a7&1!=0{goto Y
}
am=w
Z:x= *_i32(a,uint32(am)+8)
an=base.B2i32(x==f)
if x==f{y=an
goto j
}
if x!=0{am=x
goto Z
}
y=an
j:ao=y
aa:if ao!=0{goto h
}
a9= *(*int32)(unsafe.Add(a,_consts[0]))
K=a9
goto v
Y:aj= *_i32(a,uint32(w)+312)
if aj==0{goto ab
}
a8= *_i32(a,uint32(w)+328)
I=a8
J=aj-1
ac:ak= *_i32(a,uint32(I))
al=base.B2i32(ak==f)
if ak==f{y=al
goto j
}
if J!=0{I=I+4
J=J-1
goto ac
}
y=al
goto j
ab:ao=0
goto aa
i:if ai==2{goto ad
}
O=l0+80
at=int32(*_u8(a,uint32(l0)+88))
if at!=4{goto ae
}
cG= *_i64(a,uint32(O))
aY=cG
au=0
af: *_i64(a,uint32(i)+8)=aY
P=au
goto e
W:if ap==1{j=H
goto i
}
aq=Fn11520(m,L,2)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if aq!=0{N=aq
goto X
}
goto m
ad:P=1
goto e
ag:be=Fn11526(m,O,i+8,3)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be!=0{P=0
goto e
}
Fn11503(m,9,3,0,1,O)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto b
ae:if at!=1{goto ag
}
aY=0
au=1
goto af
x:av=0
aw=Fn11241(m,j,9136329,8,av,av)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if aw==0{goto ah
}
l=Fn11470(m,1,8228)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(l)+28)=aw
*_i32(a,uint32(l)+24)=1622
*_i32(a,uint32(l)+12)=1623
*_i32(a,uint32(l)+8)=1624
b=l
goto y
ah: *_i32(a,uint32(l1)+8)=2
goto b
z:cH= *_i64(a,uint32(i)+8)
aZ=cH
goto E
A:ah=0
goto D
C:if n&16777215!=0{goto f
}
R=n
goto n
F:A=j
goto G
H:B=ay+1
goto I
J:aA=az+1
goto K
ai:D=aE
E=S
goto g
M:D=p
E=q
goto g
p:aD=1
aE=p+aD
aF=int32(*_u8(a,uint32(T)))
if aF!=0{T=T+aD
p=aE
q=aF
goto L
}
goto ai
N:aG=0
if F!=1{goto aj
}
aI=aG
ak:aJ=e+aI
aa=int32(*_u8(a,uint32(aJ)))
if uint32((aa&223-65)&255)<26{d=e
goto c
}
if aa==95{d=e
goto c
}
if uint32((aa-48)&255)<10{d=e
goto c
}
bE=95
*_u8(a,uint32(aJ))=uint8(bE)
d=e
goto c
aj:V=aG
al:W=e+V
X=int32(*_u8(a,uint32(W)))
if uint32((X&223-65)&255)<26{goto k
}
if X==95{goto k
}
if uint32((X-48)&255)<10{goto k
}
bC=95
*_u8(a,uint32(W))=uint8(bC)
k:aH=W+1
Y=int32(*_u8(a,uint32(aH)))
if uint32((Y&223-65)&255)<26{goto l
}
if Y==95{goto l
}
if uint32((Y-48)&255)<10{goto l
}
bD=95
*_u8(a,uint32(aH))=uint8(bD)
l:Z=V+2
if F&-2!=Z{V=Z
goto al
}
if F&1==0{d=e
goto c
}
aI=Z
goto ak
Q:cm= *_i32(a,uint32(c)+uint32(_consts[6]))
aR=2
cn= *_i32(a,uint32(cm+k<<(uint(aR)%32)))
co= *_i32(a,uint32(cn+h<<(uint(aR)%32)))
aS=co
goto R
S:aT=G
goto T
U:ac=0
if r==ac{ad=ac
goto r
}
cs= *_i32(a,uint32(b)+12)
ct=m.T0[cs].(func(*base.Module,int32,int32,int32)int32)(m,b,9716809,2)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv=base.I32_rem_s(r,int32(12))
if cv!=0{ad=r
goto r
}
cw= *_i32(a,uint32(b)+12)
cx=m.T0[cw].(func(*base.Module,int32,int32,int32)int32)(m,b,9718108,3)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
ad=12
r: *_i32(a,uint32(g))=aU
Fn2707(m,b,9176467,g)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
aV=1
ae=ac
af=ad+aV
ag=aV
goto V
}
func Fn3730(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,am,b,an,ao,F,t,G,H,ap,aq,ar,as,g,p,I int32
var at,au,J,av,aw,u,K,ax,ay,az,aA,aB,j,v,aC,q int32
var aD,r,L,aE,c,aF,aG,N,d,aH,O,aI,aJ,aK,aL,aM int32
var aN,aO,aP,aQ,aR,aS,aT,aU,P,Q,R,aV,aW,aX,aY,aZ int32
var a0,S,k,T,a1,a2,a3,U,a4,a5,a6,a7,a8,l,w,a9 int32
var ba,V,bb,bc,W,bd,x,be,e,bf,bg,X,bh,Y,y,bi int32
var bj,bk,bl,z,A,B,Z,s,bm,bn,bo,bp,bq,br,aa,bs int32
var bt,bu,C,bv,ab,D,bw,bx,by,ac,bz,ad,bA,bB,bC,bD int32
var h,bE,bF,n,bG,ae,bH,E,af,bI,bJ,bK,ag,ah,ai,bL int32
var f,aj,bM,ak,bN,al,bO int32
var o int64
_,_,_,_,_,_=aI,aK,aM,aO,aQ,a9
i=0
am=m.G0
b=am-192
m.G0=b
*_i32(a,uint32(b)+180)=i
o=0
*_i64(a,uint32(b)+168)=o
*_i64(a,uint32(b)+160)=o
*_i64(a,uint32(b)+152)=o
*_i64(a,uint32(b)+144)=o
*_i32(a,uint32(b)+136)=i
*_i64(a,uint32(b)+128)=o
*_i32(a,uint32(b)+124)=i
*_i32(a,uint32(b)+116)=i
an= *_i32(a,uint32(l0)+28)
ao= *(*int32)(unsafe.Add(a,_consts[7]))
F=b+152
t=4
*_i32(a,uint32(b+104))=F|t
G=b+160
*_i32(a,uint32(b+96))=G|t
*_i32(a,uint32(b+112))=b+180
*_i32(a,uint32(b+108))=F
*_i32(a,uint32(b+100))=G
H=b+168
*_i32(a,uint32(b)+88)=H|t
*_i32(a,uint32(b)+84)=ao
*_i32(a,uint32(b)+92)=H
*_i32(a,uint32(b)+80)=b+184
ap=Fn11538(m,an,9436746,b+80)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap== -1{goto c
}
ar= *_i32(a,uint32(b)+184)
as= *_i32(a,uint32(ar))
g=as-24
p= *_i32(a,uint32(g))
if p==0{goto i
}
au= *_i32(a,uint32(b)+180)
if au==0{goto d
}
J=b+140
if p!=0{goto j
}
Fn37790(m,9260851,9119152,64,8786773)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:m.G0=b+192
return
a:return
i:I=0
Fn13876(m,I,9048938,I)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto c
d:j= *_i32(a,uint32(g))
v=b+168
aC= *_i32(a,uint32(b)+160)
if aC!=0{goto k
}
q=0
l:aD= *_i32(a,uint32(b)+152)
if aD!=0{goto m
}
r=0
n:L=b+120
aE=m.G0
c=aE-48
m.G0=c
*_i64(a,uint32(c)+40)=0
if j!=0{goto o
}
Fn37790(m,9260851,9132280,91,8996740)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
p:if K!=0{goto d
}
aB= *_i32(a,uint32(b)+140)
*_i32(a,uint32(b)+128)=aB
goto d
q:Fn37790(m,9260532,9119152,66,8786773)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
r:Fn37790(m,9560263,9119152,65,8786773)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:av= *_i32(a,uint32(p))
aw=int32(*_u16(a,uint32(av)+48))
if aw!=2{goto r
}
if J==0{goto q
}
u=0
K=Fn35921(m,9424508,u,u,u,J)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(p)+4)=K
goto p
k:q=b+160
goto l
m:r=b+152
goto n
e:m.G0=c+48
T= *_i32(a,uint32(b)+128)
if T!=0{goto s
}
t:if k!=0{goto u
}
a5= *_i32(a,uint32(g))
a6= *_i32(a,uint32(b)+120)
a7=Fn35910(m,a5,a6,0,b+124)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
l= *_i32(a,uint32(g))
if 0<=a7{goto v
}
w:a9=Fn35998(m,l,49,b+188)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
V= *_i32(a,uint32(b)+188)
bb=Fn35913(m,V)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(b)+52)=V
*_i32(a,uint32(b)+48)=bb
W=2
Fn10898(m,0,W,9536334,b+48)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
f=W
b: *_i32(a,uint32(l1)+8)=f
aj= *_i32(a,uint32(b)+148)
if aj!=0{goto x
}
y:ak= *_i32(a,uint32(b)+124)
if ak!=0{goto z
}
f:al= *_i32(a,uint32(b)+116)
if al==0{goto c
}
Fn35945(m,al)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto c
A:S= -3
*_i32(a,uint32(j)+4)=S
k=S
goto e
B:Fn37790(m,9260558,9132280,93,8996740)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
C:Fn37790(m,9560263,9132280,92,8996740)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
o:aF= *_i32(a,uint32(j))
aG=int32(*_u16(a,uint32(aF)+48))
if aG!=2{goto C
}
if L==0{goto B
}
if v!=0{goto g
}
if q!=0{goto g
}
N=0
if r==N{Q=i
R=N
goto D
}
g:d=Fn36072(m,1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if d==0{goto E
}
aI=Fn36067(m,d,8391101,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if v!=0{goto F
}
G:if q!=0{goto H
}
I:if r!=0{goto J
}
K:aQ=Fn36067(m,d,8390571,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=Fn36076(m,d,c+40,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS<0{goto A
}
aU= *_i32(a,uint32(c)+44)
if aU!=0{goto L
}
P=0
M:Q=d
R=P
D:aV=Fn35923(m,j,9425289,R,b+128,L)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn36070(m,Q,1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
k=aV
goto e
E:O= -10
*_i32(a,uint32(j)+4)=O
k=O
goto e
F: *_i32(a,uint32(c)+36)=v
*_i32(a,uint32(c)+32)=128
aK=Fn36067(m,d,9240651,c+32)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto G
H: *_i32(a,uint32(c)+20)=q
*_i32(a,uint32(c)+16)=129
aM=Fn36067(m,d,9240651,c+16)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto I
J: *_i32(a,uint32(c)+4)=r
*_i32(a,uint32(c))=130
aO=Fn36067(m,d,9240651,c)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto K
L:P=c+40
goto M
s:Fn35919(m,T)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto t
u:a2=Fn35913(m,k)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(b)+68)=k
*_i32(a,uint32(b)+64)=a2
U=2
Fn10898(m,0,U,9536334,b- -64)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
f=U
goto b
N:x=b+144
be=m.G0
e=be-16
m.G0=e
*_i32(a,uint32(e)+12)=0
if l!=0{goto O
}
Fn37790(m,9260851,9132280,41,8996752)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
v:w= *_i32(a,uint32(b)+124)
if w!=0{goto N
}
goto w
P:if s!=0{goto Q
}
bt= *_i32(a,uint32(g))
bu= *_i32(a,uint32(b)+124)
C=0
bv= *_i32(a,uint32(b)+180)
if bv!=0{goto R
}
ab=C
S:D=Fn35915(m,bt,bu,b+188,C,b+116,C,ab,0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if D!=0{goto T
}
ad= *_i32(a,uint32(b)+180)
if ad!=0{goto U
}
V:bD= *_i32(a,uint32(b)+152)
if bD==0{goto W
}
E= *_i32(a,uint32(b)+188)
if E==0{f=3
goto b
}
af= *_i32(a,uint32(b)+116)
if af!=0{goto X
}
bI=Fn35913(m,E)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(b)+188)
ag=bI
ah=bK
Y: *_i32(a,uint32(b)+4)=ah
*_i32(a,uint32(b))=ag
ai=2
Fn10898(m,0,ai,9536334,b)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
f=ai
goto b
Z:Fn37790(m,9260800,9132280,44,8996752)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aa:Fn37790(m,9260433,9132280,43,8996752)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ab:Fn37790(m,9560263,9132280,42,8996752)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
O:bf= *_i32(a,uint32(l))
bg=int32(*_u16(a,uint32(bf)+48))
if bg!=2{goto ab
}
if w==0{goto aa
}
if x==0{goto Z
}
*_i64(a,uint32(x))=0
X=Fn35925(m,l,w,0,e+12)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if X==0{goto ac
}
s=X
ad:m.G0=e+16
goto P
ac:Y= *_i32(a,uint32(e)+12)
if Y==0{goto ae
}
y=Fn36074(m,Y)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if y!=0{goto af
}
z= -10
ag: *_i32(a,uint32(l)+4)=z
A=z
h:B= *_i32(a,uint32(e)+12)
if B!=0{goto ah
}
ai:s=A
goto ad
ae:A=0
goto h
af: *_i32(a,uint32(e))=x
bj=Fn36063(m,y,8390111,e)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn36070(m,y,1)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bj!= -1{A=0
goto h
}
z= -4
goto ag
ah:Z= *_i32(a,uint32(B)+4)
if Z!=0{goto aj
}
ak:Fn38023(m,B)
a=m.M
goto ai
aj:Fn38023(m,Z)
a=m.M
goto ak
Q:bq=Fn35913(m,s)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(b)+36)=s
*_i32(a,uint32(b)+32)=bq
aa=2
Fn10898(m,0,aa,9536334,b+32)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
f=aa
goto b
R:ab=b+136
goto S
T:bx=Fn35913(m,D)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(b)+20)=D
*_i32(a,uint32(b)+16)=bx
ac=2
Fn10898(m,0,ac,9536334,b+16)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
f=ac
goto b
U:bA= *_i32(a,uint32(g))
bB= *_i32(a,uint32(b)+136)
Fn3712(m,bA,bB,ad,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto V
W:h= *_i32(a,uint32(b)+144)
if h==0{goto al
}
bF= *_i32(a,uint32(b)+148)
n=Fn11462(m,(h+28)&-8)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(n)+16)=h
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
ae=n+20
if h!=0{goto am
}
an: *_i32(a,uint32(l1))=n
bH=0
*_u8(a,uint32(h+ae))=uint8(bH)
f=262
goto b
al:bE= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(l1))=bE
f=6
goto b
am:base.MemoryCopy(m,ae,bF,h)
goto an
X:ag=af
ah=E
goto Y
x:Fn35945(m,aj)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto y
z:Fn35911(m,ak)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto f
goto f
}
func Fn4560(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ad,D,r,s,ae,af,ag,ah,ai,aj,E,bh,bi,ak,al,bj int32
var F,am,an,ao,e,c,G,b,f,g,ap,bk,aq,bl,t,ar int32
var H,as,at,au,av,n,u,v,bm,bn,aw,k,l,bo,bp,bq int32
var br,ax,o,ay,az,aA,aB,d,bs,aC,I,aD,aE,aF,J,K int32
var aG,L,aH,N,O,aI,aJ,aK,aL,P,Q,aM,R,aN,S,T int32
var aO,aP,aQ,aR,U,V,aS,W,aT,X,Y,bt,w,x,aU,aV int32
var aW,aX,aY,aZ,Z,bu,bv,a0,a1,a2,a3,a4,j,i,h,a5 int32
var a6,bw,aa,a7,ab,a8,a9,ba,bb,bc,bd,ac,bx,by,be,bf int32
var y,bg,z,A,B,C,p,q int32
ad= *_i32(a,uint32(l2)+8)
D=l1+base.B2i32(ad!=0)
r= *_i32(a,uint32(l2)+4)
s= *_i32(a,uint32(l2))
if uint32(r-s)<uint32(D){goto o
}
F=ad
am=s
an=r
p:if F!=0{goto q
}
ao=0
r:e=l0
c=l1
G=ao
b=F
f=am
g=an
i:if G==0{goto s
}
if uint32(b)<=1119{t=b<<1+22603168
goto f
}
if uint32(b+-8192)<=4351{t=b<<1+22589024
goto f
}
if uint32(b-19968)<=20991{t=b<<1+22574176
goto f
}
aq= *(*int32)(unsafe.Add(a,_consts[9]))
if uint32(b)<uint32(aq){goto j
}
bl= *(*int32)(unsafe.Add(a,_consts[10]))
if uint32(bl)<=uint32(b){goto j
}
t=(b-aq)<<1+22656096
f:ar=int32(*_u16(a,uint32(t)))
if ar==0{goto k
}
n=ar
l:if b!=0{goto t
}
d=n
a:if base.B2i32(b!=35)&base.B2i32(9<uint32(b-48))==0{goto u
}
switch b-169{case 0:j=e
i=c
h=37464
goto b
default:case 5:goto v
}
if uint32(b-8252)<=4701{goto w
}
if uint32(b-127359)<=1340{goto x
}
if 1542<uint32(b-1042477){goto c
}
aR=b-983040
U=36
V=0
y:aS=U+V
W=int32(uint32(aS)>>1)
aT=int32(*_u16(a,uint32(aS&-2)+uint32(_consts[11])))
if aR<aT{goto z
}
if uint32(aR)<=uint32(aT){goto A
}
X=U
Y=W+1
B:if Y<=X{U=X
V=Y
goto y
}
c:if b==0{goto m
}
if d!=0{goto m
}
*_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=f
Fn4757(m,b,3344,l2)
a=m.M
bt=m.ExcPending
if bt!=0{goto e
}
w= *_i32(a,uint32(l2)+4)
x= *_i32(a,uint32(l2))
if uint32(c)<=uint32(w-x){z=e
A=c
B=x
C=w
goto g
}
aU= *_i32(a,uint32(l2)+24)
aV=1
aW=w-aU-20
aX=int32(uint32(aW)>>(uint(aV)%32))
if uint32(c)<uint32(aX){goto C
}
aY=c
D:aZ=aY+aW
Z=Fn11479(m,aU,aV,aZ,21)
a=m.M
bu=m.ExcPending
if bu!=0{goto e
}
if Z==0{p=x
q=w
goto d
}
bv= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=Z
a0=20
a1=Z+a0
z=e
A=c
B=a1+(x-bv)-a0
C=a1+aZ
g:e=z
c=A
G=0
f=B
g=C
goto i
d: *_i32(a,uint32(l2)+4)=q
*_i32(a,uint32(l2))=p
return
o:ae= *_i32(a,uint32(l2)+24)
af=1
ag=r-ae-20
ah=int32(uint32(ag)>>(uint(af)%32))
if uint32(D)<uint32(ah){goto E
}
ai=D
F:aj=ai+ag
E=Fn11479(m,ae,af,aj,21)
a=m.M
bh=m.ExcPending
if bh!=0{goto e
}
if E==0{p=s
q=r
goto d
}
bi= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=E
ak=20
al=E+ak
bj= *_i32(a,uint32(l2)+8)
F=bj
am=al+(s-bi)-ak
an=aj+al
goto p
E:ai=ah
goto F
e:return
G:ao=1
goto r
q: *_i32(a,uint32(l2)+8)=0
goto G
s:if c==0{p=f
q=g
goto d
}
ap=1
bk= *_i32(a,uint32(e))
e=e+4
c=c-ap
G=ap
b=bk
goto i
t:if 4294934400<uint32(n-32896){d=n
goto a
}
u=22656560
v=1
H:bm=int32(*_u16(a,uint32(u)))
if bm==b{goto I
}
bn=int32(*_u16(a,uint32(u+2)))
if b==bn{aB=v
goto n
}
aw=v+2
if aw!=95{u=u+4
v=aw
goto H
}
k=22657088
l=3
J:bo=int32(*_u16(a,uint32(k)))
if bo==b{goto K
}
bp=int32(*_u16(a,uint32(k+2)))
if b==bp{goto L
}
bq=int32(*_u16(a,uint32(k+4)))
if bq!=b{goto M
}
o=l-1
h:ay=65535
az=94
aA=base.I32_div_u_s(o&ay,az)
d=(o-aA*az+aA<<8+31009)&ay
goto a
N:d=8780
goto a
O:d=8562
goto a
P:d=8561
goto a
Q:d=8514
goto a
R:d=8512
goto a
k:av=0
if b<=65339{goto S
}
switch b-65504{case 0:goto P
case 1:goto O
case 2:goto N
default:}
if b==65340{goto R
}
n=av
goto l
j:H=b-57344
if 1879<uint32(H){goto k
}
as=65535
at=94
au=base.I32_div_u_s(H&as,at)
d=(au<<8|(H-au*at)+32545)&as
goto a
S:if b==165{d=8559
goto a
}
if b==8741{goto Q
}
if b!=65293{n=av
goto l
}
d=8541
goto a
n:d=aB+11553
goto a
I:aB=v-1
goto n
L:o=l-2
goto h
K:o=l-3
goto h
M:br=int32(*_u16(a,uint32(k+6)))
if b==br{o=l
goto h
}
ax=l+4
if ax!=379{k=k+8
l=ax
goto J
}
d=0
goto a
b:a5=int32(uint32(h)>>8)&255
if uint32(a5)<95{goto T
}
a6=177
U:bw=int32(uint32(a5+511)>>1)+a6
aa=h&255
if h&256!=0{goto V
}
a7=aa+126
W:ab=i+2
if uint32(g-f)<uint32(ab){goto X
}
y=f
bg=g
Y: *_u8(a,uint32(y)+1)=uint8(a7)
*_u8(a,uint32(y))=uint8(bw)
z=j
A=i
B=y+2
C=bg
goto g
A:a2=int32(*_u16(a,uint32(W<<1)+uint32(_consts[12])))
a3=94
a4=base.I32_div_u_s(a2,a3)
j=e
i=c
h=a4<<8+(a2-a4*a3+33)&65535+8448
goto b
v:j=e
i=c
h=37469
goto b
u:if c==0{goto Z
}
bs= *_i32(a,uint32(e))
if bs!=8419{goto c
}
if b==48{goto aa
}
aC=b+10549
ab:if b==35{goto ac
}
I=aC
ad:aD=65535
aE=94
aF=base.I32_div_u_s(I&aD,aE)
j=e+4
i=c-1
h=(aF<<8|(I-aF*aE)+8481)&aD
goto b
Z:if l3!=0{goto c
}
*_i32(a,uint32(l2)+8)=b
p=f
q=g
goto d
aa:aC=10607
goto ab
ac:I=10596
goto ad
w:J=62
K=0
ae:aG=J+K
L=int32(uint32(aG)>>1)
aH=int32(*_u16(a,uint32(aG&-2)+uint32(_consts[13])))
if b<aH{goto af
}
if uint32(b)<=uint32(aH){goto ag
}
N=J
O=L+1
ah:if O<=N{J=N
K=O
goto ae
}
goto c
ag:aI=int32(*_u16(a,uint32(L<<1)+uint32(_consts[14])))
aJ=94
aK=base.I32_div_u_s(aI,aJ)
j=e
i=c
h=aK<<8+(aI-aK*aJ+33)&65535+8448
goto b
af:N=L-1
O=K
goto ah
x:aL=b-65536
P=168
Q=0
ai:aM=P+Q
R=int32(uint32(aM)>>1)
aN=int32(*_u16(a,uint32(aM&-2)+uint32(_consts[15])))
if aL<aN{goto aj
}
if uint32(aL)<=uint32(aN){goto ak
}
S=P
T=R+1
al:if T<=S{P=S
Q=T
goto ai
}
goto c
ak:aO=int32(*_u16(a,uint32(R<<1)+uint32(_consts[16])))
aP=94
aQ=base.I32_div_u_s(aO,aP)
j=e
i=c
h=aQ<<8+(aO-aQ*aP+33)&65535+8448
goto b
aj:S=R-1
T=Q
goto al
z:X=W-1
Y=V
goto B
m:if uint32(d)<=255{goto am
}
j=e
i=c
h=d
goto b
C:aY=aX
goto D
am: *_u8(a,uint32(f))=uint8(d)
z=e
A=c
B=f+1
C=g
goto g
T:a6=113
goto U
V:a7=aa-base.B2i32(uint32(aa)<96)+32
goto W
X:a8= *_i32(a,uint32(l2)+24)
a9=1
ba=g-a8-20
bb=int32(uint32(ba)>>(uint(a9)%32))
if uint32(ab)<uint32(bb){goto an
}
bc=ab
ao:bd=bc+ba
ac=Fn11479(m,a8,a9,bd,21)
a=m.M
bx=m.ExcPending
if bx!=0{goto e
}
if ac==0{p=f
q=g
goto d
}
by= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ac
be=20
bf=ac+be
y=bf+(f-by)-be
bg=bf+bd
goto Y
an:bc=bb
goto ao
}
func Fn4847(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,aM,b,p,aN,q,aO,T,U,w,V,W,aP,aQ,aR,g int32
var aS,x,X,aT,aU,y,Y,Z,aV,aW,z,aX,aY,aa,aZ,a0 int32
var a1,i,ab,ac,a2,r,s,c,a3,ad,a4,a5,ae,a6,A,a7 int32
var af,B,ag,t,u,ah,a8,a9,ai,C,aj,D,v,ak,ba,bb int32
var bc,bd,al,be,am,k,l,an,E,ao,bf,bg,F,G,H,I int32
var J,ap,bh,bi,d,f,n,aq,K,L,ar,bj,bk,bl,bm,bn int32
var e,bo,as,bp,bq,N,br,bs,at,bt,bu,bv,O,bw,bx,au int32
var by,bz,P,bA,bB,av,bC,bD,Q,bE,bF,aw,bG,bH,ax,bI int32
var R,bJ,bK,bL,ay,az,aA,bM,aB,bN,bO,bP,bQ,aC,bR,bS int32
var aD,bT,bU,bV,bW,bX,bY,bZ,aE,b0,b1,b2,b3,b4,b5,aF int32
var b6,aG,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,o int32
var ck,cl,aH,cm,aI,aJ,cn int32
var j,aK,co,cp,S,cq,cr,cs,ct,cu,cv,aL int64
_,_,_,_,_,_,_=a4,a6,bR,bW,bY,ck,co
h=0
j=0
aM=m.G0
b=aM-272
m.G0=b
*_i64(a,uint32(b)+200)=j
*_i64(a,uint32(b)+192)=j
*_i64(a,uint32(b)+184)=j
*_i64(a,uint32(b)+176)=j
*_i64(a,uint32(b)+168)=j
*_i64(a,uint32(b)+160)=j
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+208)=h
if 4<=uint32(p){goto t
}
if p==0{goto u
}
w=l0+48
V=int32(*_u8(a,uint32(l0)+56))
if V!=6{goto v
}
aR= *_i32(a,uint32(w))
g=aR
h:if p==1{i=h
goto c
}
aS=int32(*_u8(a,uint32(l0)+72))
if aS==1{goto w
}
X=l0- -64
aT=Fn11608(m,X,b+160,b+140,b+208)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{goto i
}
y= *_i32(a,uint32(b)+208)
if y!=0{goto x
}
Y=9
y:if y!=0{goto z
}
Z=13
A:Fn11503(m,Y,2,y,Z,X)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
b:m.G0=b+272
return
t:Fn11502(m,0,3)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
q=0
Fn11503(m,1,q,q,q,q)
a=m.M
aO=m.ExcPending
if aO==0{goto b
}
a:return
j:Fn11415(m,aJ)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
goto b
k: *_i32(a,uint32(f))=L
if L==0{goto B
}
C:if K!=0{goto D
}
bm=Fn11470(m,1,56)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
e=bm
E:bo=1
*_u16(a,uint32(e)+1)=uint16(bo)
*_i64(a,uint32(e)+40)= -1
*_u8(a,uint32(e))=uint8(K)
cr=int64(*(*uint32)(unsafe.Add(a,_consts[17])))
*_i64(a,uint32(e)+8)=cr
cs=int64(*(*uint32)(unsafe.Add(a,_consts[18])))
*_i64(a,uint32(e)+16)=cs
ct= *(*int64)(unsafe.Add(a,_consts[19]))
*_i64(a,uint32(e)+24)=ct
cu= *(*int64)(unsafe.Add(a,_consts[20]))
*_i64(a,uint32(e)+32)=cu
cv= *(*int64)(unsafe.Add(a,_consts[21]))
*_i64(a,uint32(e)+48)=cv
as= *_i32(a,uint32(f))
if as==0{goto F
}
*_i32(a,uint32(as)+104)=e
F:bp=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
if bp!=1{goto l
}
bq= *_i32(a,uint32(f))
N=Fn36443(m,bq,9,1)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if N==0{goto l
}
if 48<uint32(N){goto G
}
bs= *_i32(a,uint32(N<<2)+uint32(_consts[23]))
at=bs
H: *_i32(a,uint32(b)+112)=at
Fn10898(m,0,2,8625873,b+112)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
l:bu=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
if bu!=1{goto m
}
bv= *_i32(a,uint32(f))
O=Fn36443(m,bv,18,1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if O!=0{goto I
}
J:bz= *_i32(a,uint32(f))
P=Fn36443(m,bz,1,1)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if P==0{goto m
}
if 48<uint32(P){goto K
}
bB= *_i32(a,uint32(P<<2)+uint32(_consts[23]))
av=bB
L: *_i32(a,uint32(b)+80)=av
Fn10898(m,0,2,8631831,b+80)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
m:aL= *(*int64)(unsafe.Add(a,_consts[25]))
if aL==0{goto n
}
bD= *_i32(a,uint32(f))
Q=Fn36443(m,bD,14,aL)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if Q==0{goto n
}
if 48<uint32(Q){goto M
}
bF= *_i32(a,uint32(Q<<2)+uint32(_consts[23]))
aw=bF
N: *_i32(a,uint32(b)+64)=aw
Fn10898(m,0,2,8621443,b- -64)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
n:bH= *_i32(a,uint32(b)+160)
if bH==0{goto o
}
ax= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+216)=ax
bI= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+212)=bI
R= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+208)=R
if ax&65280!=0{goto O
}
P:if aq==0{goto Q
}
az=1
R: *_i32(a,uint32(b)+196)=2
*_i32(a,uint32(b)+232)=az
*_i32(a,uint32(b)+188)=b+208
*_i32(a,uint32(b)+184)=b+248
aA=Fn12021(m,b+160,b+140)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if aA== -1{goto S
}
T:Fn13803(m,b+208)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
Fn13803(m,b+224)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn13803(m,b+248)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if aA!= -1{goto U
}
V:if d==0{goto d
}
aF= *_i32(a,uint32(d)+4)
if aF&64!=0{goto d
}
b6= *_i32(a,uint32(d))
aG=b6-1
*_i32(a,uint32(d))=aG
if aG!=0{goto d
}
if aF&128!=0{goto W
}
Fn11415(m,d)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
d:b8= *_i32(a,uint32(f))
Fn36509(m,b8)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca=int32(*_u8(a,uint32(e)))
if ca==1{goto X
}
Fn11415(m,e)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Y: *_i32(a,uint32(f))=0
goto b
e:ap=0
bh=Fn36510(m,ap,ap)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
d=F
f=G
n=H
aq=I
K=J
L=bh
goto k
u:T=1
U= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(U-12))=uint8(T)
F=h
G=U-16
H=h
I=T
J=h
goto e
v:if V==1{g=h
goto h
}
W=Fn11520(m,w,1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if W!=0{g=W
goto h
}
Fn11503(m,9,1,0,5,w)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
c:ab= *_i32(a,uint32(l0)+16)
ac=ab-12
a2=1
*_u8(a,uint32(ac))=uint8(a2)
r=ab-16
if g==0{goto p
}
s= *_i32(a,uint32(g)+16)
if s==0{goto p
}
c=Fn11462(m,(s+41)&-8)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(c)+16)=s+13
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
ad=20
*_i32(a,uint32(b)+128)=g+ad
a4=Fn11088(m,c+ad,s+14,8607910,b+128)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
ae=1
a6=28089568
aK= *_i64(a,uint32(c)+8)
if aK==0{goto Z
}
S=aK
aa:A= *(*int32)(unsafe.Add(a,_consts[26]))
a7= *(*int32)(unsafe.Add(a,_consts[27]))
af= *_i32(a,uint32(A+(a7|base.I32_wrap_i64(S))<<2))
if af== -1{goto ab
}
B=af+A
ag= *_i32(a,uint32(B)+24)
if ag==c{D=B
goto q
}
t=B
u=ag
ac:cq= *_i64(a,uint32(t)+16)
if cq!=S{goto f
}
if u==0{goto f
}
ah= *_i32(a,uint32(u)+16)
a8= *_i32(a,uint32(c)+16)
if ah!=a8{goto f
}
a9=Fn37983(m,u+20,c+20,ah)
a=m.M
if a9==0{D=t
goto q
}
f:ai= *_i32(a,uint32(t)+12)
if ai== -1{goto ad
}
C=ai+A
aj= *_i32(a,uint32(C)+24)
if aj!=c{t=C
u=aj
goto ac
}
D=C
q:v=D
r:if v==0{k=c
l=ae
goto g
}
ak= *_i32(a,uint32(v))
ba= *_i32(a,uint32(ak)+16)
bb= *(*int32)(unsafe.Add(a,_consts[28]))
if ba!=bb{k=c
l=ae
goto g
}
bc=0
*_u8(a,uint32(ac))=uint8(bc)
bd= *_i32(a,uint32(ak)+20)
*_i32(a,uint32(r))=bd
al= *_i32(a,uint32(c)+4)
if al&64!=0{goto b
}
be= *_i32(a,uint32(c))
am=be-1
*_i32(a,uint32(c))=am
if am!=0{goto b
}
if al&128==0{aJ=c
goto j
}
Fn38023(m,c)
a=m.M
goto b
i:Fn11603(m,b+140)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if p!=3{i=h
goto c
}
z=l0+80
aX=int32(*_u8(a,uint32(l0)+88))
if aX==6{goto ae
}
aa=Fn11520(m,z,3)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aa!=0{i=aa
goto c
}
a0= *_i32(a,uint32(b)+208)
Fn11503(m,9,3,a0,4,z)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
w:x=0
*_i32(a,uint32(b)+140)=x
*_i32(a,uint32(b)+160)=x
*_i32(a,uint32(b)+208)=x
goto i
x:Y=11
goto y
z:Z=0
goto A
ae:aY= *_i32(a,uint32(z))
i=aY
goto c
g:an=0
E=base.B2i32(g==an)
if i==an{F=k
G=r
H=g
I=E
J=l
goto e
}
ao= *_i32(a,uint32(i)+16)
if ao==0{F=k
G=r
H=g
I=E
J=l
goto e
}
bf=Fn36510(m,i+20,ao)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
d=k
f=r
n=g
aq=E
K=l
L=bf
goto k
p:k=0
l=h
goto g
Z:co=Fn13772(m,c)
a=m.M
cp= *_i64(a,uint32(c)+8)
S=cp
goto aa
ab:v=0
goto r
ad:v=0
goto r
B:ar=0
Fn10898(m,ar,1,8908742,ar)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto C
D:bk=Fn11492(m,1,56)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
e=bk
goto E
G:at=8527166
goto H
I:if 48<uint32(O){goto af
}
bx= *_i32(a,uint32(O<<2)+uint32(_consts[23]))
au=bx
ag: *_i32(a,uint32(b)+96)=au
Fn10898(m,0,2,8625719,b+96)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto J
af:au=8527166
goto ag
K:av=8527166
goto L
M:aw=8527166
goto N
o:if d==0{goto b
}
cc= *_i32(a,uint32(d)+16)
cd= *_i32(a,uint32(f))
ce= *(*int32)(unsafe.Add(a,_consts[28]))
cf=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
if cf&128!=0{goto ah
}
ci=Fn11436(m)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
o=ci
ai: *_i32(a,uint32(o)+20)=cd
*_i32(a,uint32(o)+16)=ce
*_i32(a,uint32(o))=1
*_i32(a,uint32(b)+216)=13
*_i32(a,uint32(b)+208)=o
ck=Fn13293(m,28089568,d+20,cc,b+208)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
aH= *_i32(a,uint32(d)+4)
if aH&64!=0{goto b
}
cm= *_i32(a,uint32(d))
aI=cm-1
*_i32(a,uint32(d))=aI
if aI!=0{goto b
}
if aH&128==0{aJ=d
goto j
}
Fn38023(m,d)
a=m.M
goto b
O:bJ= *_i32(a,uint32(R))
*_i32(a,uint32(R))=bJ+1
goto P
Q:bK=int32(*_u8(a,uint32(n)+4))
if bK&64==0{goto aj
}
ay=6
ak: *_i32(a,uint32(b)+224)=n
az=ay
goto R
aj:bL= *_i32(a,uint32(n))
*_i32(a,uint32(n))=bL+1
ay=262
goto ak
S: *_i32(a,uint32(b)+268)=0
aB= *_i32(a,uint32(b)+192)
if aB!=0{goto al
}
aD= *_i32(a,uint32(b)+168)
bT=int32(*_u8(a,uint32(b)+176))
if bT==8{goto am
}
*_i32(a,uint32(b)+32)=aD+20
bY=Fn13850(m,b+268,0,8635152,b+32)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
s:aE= *_i32(a,uint32(b)+268)
*_i32(a,uint32(b))=aE
Fn10898(m,0,2,9553206,b)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
Fn11415(m,aE)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto T
al:bN= *_i32(a,uint32(aB)+16)
bO= *_i32(a,uint32(bN)+4)
bP= *_i32(a,uint32(b)+140)
bQ= *_i32(a,uint32(bP)+8)
aC=20
*_i32(a,uint32(b)+52)=bQ+aC
*_i32(a,uint32(b)+48)=bO+aC
bR=Fn13850(m,b+268,0,8609520,b+48)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto s
am:bU= *_i32(a,uint32(aD)+16)
bV= *_i32(a,uint32(bU)+4)
*_i32(a,uint32(b)+16)=bV+20
bW=Fn13850(m,b+268,0,8635152,b+16)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto s
U:b5= *(*int32)(unsafe.Add(a,_consts[30]))
if b5==0{goto o
}
goto V
W:Fn38023(m,d)
a=m.M
goto d
X:Fn38023(m,e)
a=m.M
goto Y
ah:cg=Fn11413(m,24)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
o=cg
goto ai
}
func Fn5388(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,bH,b,z,au,bI,O,bJ,av,bK,bL,bM,A,aw,ax,ay int32
var az,aA,aB,aC,aD,aE,aF,aG,bN,bO,d,i,j,aH,bP,bQ int32
var bR,bS,aI,bT,aJ,bU,bV,k,bW,P,bX,g,Q,bY,bZ,b0 int32
var aK,b1,b2,b3,R,b4,b5,b6,b7,l,b8,b9,ca,aL,cb,aM int32
var cc,cd,B,ce,cf,aN,cg,ch,ci,cj,ck,n,cl,cm,cn,aO int32
var co,aP,cp,cq,cr,cs,aQ,ct,o,cu,cv,cw,aR,cx,aS,cy int32
var aT,aU,p,h,q,C,cz,cA,cB,cC,cD,cE,cF,cG,aV,aW int32
var cH,cI,c,r,e,S,D,cJ,T,v,aX,U,aY,aZ,a0,V int32
var cK,a1,a2,a3,cL,s,cM,cN,cO,cP,W,E,cQ,X,w,a4 int32
var Y,a5,a6,a7,Z,cR,a8,a9,ba,cS,t,bb,cT,cU,bc,cV int32
var bd,cW,be,bf,F,cX,bg,aa,ab,ac,cY,bh,ad,bi,G,H int32
var bj,cZ,c0,bk,ae,bl,af,ag,ah,c1,c2,bm,x,ai,I,c3 int32
var aj,ak,y,bn,al,bo,bp,bq,am,c4,br,bs,bt,c5,u,c6 int32
var c7,c8,c9,bu,da,db,dc,dd,bv,de,bw,df,dg,dh,di,dj int32
var bx,dk,dl,dm,dn,do,dp,by,dq,dr,ds,dt,du,dv int32
var dw,dx,bz,bA,an,bB,ao,J,dy,bC,ap,bD,aq,K,L,dz int64
var dA,bE,dB,dC,ar,dD,bF,as,bG,at,N,dE int64
_,_,_,_,_,_,_=cM,cO,c6,c8,db,dn,dB
f=0
bH=m.G0
b=bH-144
m.G0=b
*_i64(a,uint32(b)+128)=0
z= *_i32(a,uint32(l0)+28)
if 4<=uint32(z){goto w
}
if z==0{d=f
i=f
goto c
}
O=l0+48
bJ=int32(*_u8(a,uint32(l0)+56))
if bJ==4{goto x
}
av=1
bK=Fn11526(m,O,b+128,av)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK!=0{goto n
}
aA=0
aB=O
aC=av
y:aD=aA
aE=aB
aF=aC
aG=9
z:Fn11503(m,aG,aF,0,aD,aE)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
b:m.G0=b+144
return
c:j= *_i32(a,uint32(l0)+16)
aH=j-32
bP= *_i32(a,uint32(aH))
if bP==0{goto A
}
aI=j-60
bT= *_i32(a,uint32(aI))
dx= *_i64(a,uint32(b)+128)
aJ=1
bU=Fn5380(m,bT,dx,aJ,aJ)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bU==0{goto b
}
k=j-56
bW= *_i32(a,uint32(k))
P=j-52
bX= *_i32(a,uint32(P))
g= *_i32(a,uint32(b)+128)
Q=g&15
switch Q-7{case 0:goto B
case 1:goto C
default:case 3:goto D
}
ct= *_i32(a,uint32(l0)+28)
if 2<=uint32(ct){goto E
}
if Q!=0{p=Q
h=g
goto d
}
aT= *_i32(a,uint32(aI))
aU=aT|g
*_i64(a,uint32(b)+128)=base.I64_extend_i32_s(aU)
p=aT&15
h=aU
d:q=j-96
C=j-88
cz=int32(*(*uint16)(unsafe.Add(a,_consts[31])))
*_u16(a,uint32(C)+4)=uint16(cz)
cA= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(C))=cA
*_i32(a,uint32(b)+120)=0
cB=Fn13254(m)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=cB
if p==12{goto o
}
aV= *_i32(a,uint32(b)+128)
if h&96!=0{goto F
}
bx=0
dk=Fn5382(m,q,b+112,aV,bx,0,bx)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if dk==0{goto k
}
G:dm= *_i32(a,uint32(l1))
dn=Fn13302(m,dm,b+112)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
dp= *_i32(a,uint32(b)+128)
by=0
dq=Fn5382(m,q,b+112,dp,by,0,by)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if dq!=0{goto G
}
k: *_i32(a,uint32(k))=bW
*_i32(a,uint32(P))=bX
ds=Fn37990(m,C,9432357)
a=m.M
if ds==0{goto b
}
Fn13803(m,l1)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
*_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
H:du= *_i32(a,uint32(aH))
Fn5343(m,du,q)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
goto b
I:bO= *_i32(a,uint32(ax))
d=A
i=bO
goto c
w:au=0
Fn11502(m,au,3)
a=m.M
bI=m.ExcPending
if bI==0{aD=au
aE=f
aF=f
aG=1
goto z
}
a:return
n:if z==1{d=f
i=f
goto c
}
bM=int32(*_u8(a,uint32(l0)+72))
if bM!=1{goto J
}
A=0
K:aw=3
if z!=aw{d=A
i=f
goto c
}
ax=l0+80
ay=7
az=int32(*_u8(a,uint32(l0)+88))
if az==ay{goto I
}
if az==1{d=A
i=f
goto c
}
aA=ay
aB=ax
aC=aw
goto y
x:dw= *_i64(a,uint32(O))
*_i64(a,uint32(b)+128)=dw
goto n
J:A=l0- -64
goto K
A:bQ= *_i32(a,uint32(j)+16)
bR= *_i32(a,uint32(bQ)+4)
*_i32(a,uint32(b))=bR+20
Fn13876(m,0,9022203,b)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto b
B:ck= *_i32(a,uint32(l0)+28)
if 3<=uint32(ck){goto L
}
if d!=0{goto M
}
if g&96!=0{goto N
}
aQ=0
O: *_i32(a,uint32(k))=aQ
p=7
h=g
goto d
D:b7= *_i32(a,uint32(l0)+28)
if b7!=2{goto P
}
if d==0{goto Q
}
B=0
*_i32(a,uint32(b)+112)=B
ce=Fn11607(m,d,B,B,B,k,b+112)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce==0{goto R
}
p=10
h=g
goto d
C:if d!=0{goto S
}
b3= *(*int32)(unsafe.Add(a,_consts[33]))
R=b3
T:if i==0{goto p
}
b4= *_i32(a,uint32(i)+24)
if b4==0{goto p
}
b5= *_i32(a,uint32(R)+228)
if b5==0{goto U
}
*_i32(a,uint32(k))=i
p: *_i32(a,uint32(P))=R
p=8
h=g
goto d
S:bY=int32(*_u8(a,uint32(d)+8))
if bY!=6{goto V
}
b0= *_i32(a,uint32(d))
aK=Fn12028(m,b0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if aK!=0{R=aK
goto T
}
Fn11510(m,2,8548867,0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
goto b
V:Fn11508(m,2,4,d)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto b
U:Fn11511(m,3,8639225,0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto b
P:l=Fn12010(m)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+52)=b9
*_i32(a,uint32(b)+48)=l+20
Fn13879(m,8759333,b+48)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
aL= *_i32(a,uint32(l)+4)
if aL&64!=0{goto b
}
cb= *_i32(a,uint32(l))
aM=cb-1
*_i32(a,uint32(l))=aM
if aM!=0{goto b
}
if aL&128!=0{goto W
}
Fn11415(m,l)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto b
W:Fn38023(m,l)
a=m.M
goto b
Q:Fn11510(m,2,8757931,0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto b
R:aN= *_i32(a,uint32(b)+112)
if aN!=0{goto X
}
Fn13878(m,8812358,0)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto b
X: *_i32(a,uint32(b)+32)=aN
Fn13878(m,8635152,b+32)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *_i32(a,uint32(b)+112)
Fn11415(m,ch)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
goto b
L:n=Fn12010(m)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+68)=cm
*_i32(a,uint32(b)+64)=n+20
Fn13879(m,8758976,b- -64)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
aO= *_i32(a,uint32(n)+4)
if aO&64!=0{goto b
}
co= *_i32(a,uint32(n))
aP=co-1
*_i32(a,uint32(n))=aP
if aP!=0{goto b
}
if aO&128!=0{goto Y
}
Fn11415(m,n)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto b
Y:Fn38023(m,n)
a=m.M
goto b
M:cq=int32(*_u8(a,uint32(d)+8))
if cq!=4{goto Z
}
bz= *_i64(a,uint32(d))
if bz<0{goto aa
}
*_u32(a,uint32(k))=uint32(bz)
p=7
h=g
goto d
Z:Fn11508(m,2,0,d)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto b
aa:Fn11511(m,2,9434711,0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto b
N:aQ= -1
goto O
E:o=Fn12010(m)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=cv
*_i32(a,uint32(b)+16)=o+20
Fn13879(m,8759046,b+16)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
aR= *_i32(a,uint32(o)+4)
if aR&64!=0{goto b
}
cx= *_i32(a,uint32(o))
aS=cx-1
*_i32(a,uint32(o))=aS
if aS!=0{goto b
}
if aR&128!=0{goto ab
}
Fn11415(m,o)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto b
ab:Fn38023(m,o)
a=m.M
goto b
o:cD= *_i32(a,uint32(l1))
cE=Fn5381(m,q,0,0,cD)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if cE!=0{goto o
}
cG=Fn37990(m,C,9432357)
a=m.M
if cG!=0{goto H
}
goto b
F:aW=h& -16
cH=Fn5382(m,q,b+112,aW|aV,0,0,b+96)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH==0{goto k
}
ac:c= *_i32(a,uint32(b)+96)
r=c+20
e= *_i32(a,uint32(l1))
if h&64!=0{goto ad
}
W=int32(*_i8(a,uint32(c)+20))
if 57<W{goto h
}
E= *_i32(a,uint32(c)+16)
if W<=47{goto ae
}
af:X=b+80
w=0
a4=int32(*_u8(a,uint32(r)))
Y=base.B2i32(a4==45)
a5=r+Y
bC=int64(*_i8(a,uint32(a5)))
if base.B2i32(1<uint32(E))&base.B2i32(bC==48)!=0{t=w
goto e
}
if 19<E-Y{t=w
goto e
}
ap=bC-48
*_i64(a,uint32(X))=ap
if a4==45{goto ag
}
a6=1
ah:if E!=a6{goto ai
}
K=ap
aj:cS=int32(*_u8(a,uint32(r)))
if cS==45{goto ak
}
if K<0{t=w
goto e
}
al:t=1
e:if t==0{goto h
}
L= *_i64(a,uint32(b)+80)
bb=0
cT=int32(*_u8(a,uint32(e)+8))
if cT&4!=0{goto am
}
bd= *_i32(a,uint32(e)+16)
cW= *_i32(a,uint32(e)+12)
be= *_i32(a,uint32(bd+(cW|base.I32_wrap_i64(L))<<2))
if be== -1{aa=bb
goto l
}
bf=be
an:F=bf+bd
dA= *_i64(a,uint32(F)+16)
if dA!=L{goto q
}
cX= *_i32(a,uint32(F)+24)
if cX!=0{goto q
}
ab=F
r:ah=ab
ao:if ah!=0{goto ap
}
c1=Fn13254(m)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
*_i32(a,uint32(b)+88)=775
*_i32(a,uint32(b)+80)=c1
bm= *_i32(a,uint32(l1))
x= *_i32(a,uint32(b)+96)
ai=int32(*_i8(a,uint32(x)+20))
if 57<ai{goto i
}
I= *_i32(a,uint32(x)+16)
if ai<=47{goto aq
}
ar:aj=x+20
ak=b+136
y=0
bn=int32(*_u8(a,uint32(aj)))
al=base.B2i32(bn==45)
bo=aj+al
bF=int64(*_i8(a,uint32(bo)))
if base.B2i32(1<uint32(I))&base.B2i32(bF==48)!=0{u=y
goto f
}
if 19<I-al{u=y
goto f
}
as=bF-48
*_i64(a,uint32(ak))=as
if bn==45{goto as
}
bp=1
at:if I!=bp{goto au
}
N=as
av:c5=int32(*_u8(a,uint32(aj)))
if c5==45{goto aw
}
if N<0{u=y
goto f
}
ax:u=1
f:if u==0{goto i
}
dE= *_i64(a,uint32(b)+136)
c6=Fn13303(m,bm,dE,b+80)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
ay:bu=b+80
az:da= *_i32(a,uint32(bu))
db=Fn13301(m,da,b+112)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
s:dd=int32(*_u8(a,uint32(b)+105))
if dd==0{goto t
}
bv= *_i32(a,uint32(b)+96)
de= *_i32(a,uint32(bv))
bw=de-1
*_i32(a,uint32(bv))=bw
if bw!=0{goto t
}
df= *_i32(a,uint32(b)+96)
Fn11415(m,df)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
t:dh= *_i32(a,uint32(b)+128)
di=Fn5382(m,q,b+112,aW|dh,0,0,b+96)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if di!=0{goto ac
}
goto k
ad:S=int32(*_i8(a,uint32(c)+20))
if 57<S{goto j
}
D= *_i32(a,uint32(c)+16)
if S<=47{goto aA
}
aB:T=b+80
v=0
aX=int32(*_u8(a,uint32(r)))
U=base.B2i32(aX==45)
aY=r+U
bA=int64(*_i8(a,uint32(aY)))
if base.B2i32(1<uint32(D))&base.B2i32(bA==48)!=0{s=v
goto g
}
if 19<D-U{s=v
goto g
}
an=bA-48
*_i64(a,uint32(T))=an
if aX==45{goto aC
}
aZ=1
aD:if D!=aZ{goto aE
}
J=an
aF:cL=int32(*_u8(a,uint32(r)))
if cL==45{goto aG
}
if J<0{s=v
goto g
}
aH:s=1
g:if s==0{goto j
}
dy= *_i64(a,uint32(b)+80)
cM=Fn13303(m,e,dy,b+112)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto s
j:cO=Fn13286(m,e,c,b+112)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
goto s
aA:if S!=45{goto j
}
cJ=int32(*_u8(a,uint32(c)+21))
if uint32((cJ-58)&255)<246{goto j
}
goto aB
aC:aZ=2
goto aD
aE:a0=U^ -1+D
bB=an
V=aY+1
aI:cK=int32(*_u8(a,uint32(V)))
a1=cK-48
if 9<uint32(a1&255){s=v
goto g
}
ao=bB*10+base.I64_extend_i32_u(a1)&255
*_i64(a,uint32(T))=ao
a2=1
a3=a0-a2
if a3!=0{a0=a3
bB=ao
V=V+a2
goto aI
}
J=ao
goto aF
aG:if J-1<0{s=v
goto g
}
*_i64(a,uint32(T))=0-J
goto aH
h:bE= *_i64(a,uint32(c)+8)
if bE==0{goto aJ
}
ar=bE
aK:ac= *_i32(a,uint32(e)+16)
cY= *_i32(a,uint32(e)+12)
bh= *_i32(a,uint32(ac+(cY|base.I32_wrap_i64(ar))<<2))
if bh== -1{goto aL
}
ad=bh+ac
bi= *_i32(a,uint32(ad)+24)
if bi==c{af=ad
goto u
}
G=ad
H=bi
aM:dD= *_i64(a,uint32(G)+16)
if dD!=ar{goto m
}
if H==0{goto m
}
bj= *_i32(a,uint32(H)+16)
cZ= *_i32(a,uint32(c)+16)
if bj!=cZ{goto m
}
c0=Fn37983(m,H+20,c+20,bj)
a=m.M
if c0==0{af=G
goto u
}
m:bk= *_i32(a,uint32(G)+12)
if bk== -1{goto aN
}
ae=bk+ac
bl= *_i32(a,uint32(ae)+24)
if bl!=c{G=ae
H=bl
goto aM
}
af=ae
u:ag=af
v:ah=ag
goto ao
ae:if W!=45{goto h
}
cQ=int32(*_u8(a,uint32(c)+21))
if uint32((cQ-58)&255)<246{goto h
}
goto af
ag:a6=2
goto ah
ai:a7=Y^ -1+E
bD=ap
Z=a5+1
aO:cR=int32(*_u8(a,uint32(Z)))
a8=cR-48
if 9<uint32(a8&255){t=w
goto e
}
aq=bD*10+base.I64_extend_i32_u(a8)&255
*_i64(a,uint32(X))=aq
a9=1
ba=a7-a9
if ba!=0{a7=ba
bD=aq
Z=Z+a9
goto aO
}
K=aq
goto aj
ak:if K-1<0{t=w
goto e
}
*_i64(a,uint32(X))=0-K
goto al
l:ab=aa
goto r
am:dz=int64(*_u32(a,uint32(e)+20))
if uint64(L)<uint64(dz){goto aP
}
aQ:ab=0
goto r
aP:cU= *_i32(a,uint32(e)+16)
bc=cU+base.I32_wrap_i64(L)<<4
cV=int32(*_u8(a,uint32(bc)+8))
if cV!=0{aa=bc
goto l
}
goto aQ
aR:aa=bb
goto l
q:bg= *_i32(a,uint32(F)+12)
if bg!= -1{bf=bg
goto an
}
goto aR
aJ:dB=Fn13772(m,c)
a=m.M
dC= *_i64(a,uint32(c)+8)
ar=dC
goto aK
aL:ag=0
goto v
aN:ag=0
goto v
ap:bu=ah
goto az
i:c8=Fn13286(m,bm,x,b+80)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto ay
aq:if ai!=45{goto i
}
c3=int32(*_u8(a,uint32(x)+21))
if uint32((c3-58)&255)<246{goto i
}
goto ar
as:bp=2
goto at
au:bq=al^ -1+I
bG=as
am=bo+1
aS:c4=int32(*_u8(a,uint32(am)))
br=c4-48
if 9<uint32(br&255){u=y
goto f
}
at=bG*10+base.I64_extend_i32_u(br)&255
*_i64(a,uint32(ak))=at
bs=1
bt=bq-bs
if bt!=0{bq=bt
bG=at
am=am+bs
goto aS
}
N=at
goto av
aw:if N-1<0{u=y
goto f
}
*_i64(a,uint32(ak))=0-N
goto ax
}
func Fn6275(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,aS,d,aT,aU,c,aV,aW,aX,aY,aZ,a0,a1,b,E,w int32
var a2,F,a3,a4,W,X,a5,Y,G,a6,Z,a7,a8,H,aa,a9 int32
var ba,bb,I,bc,ab,bd,be,ac,ad,ae,af,ag,bf,f,ah,ai int32
var aj,ak,al,bg,i,bh,bi,bj,am,bk,an,g,h,x,J,bl int32
var bm,bn,ao,bo,ap,K,aq,ar,bp,bq,as,br,bs,bt,bu,bv int32
var j,bw,bx,at,by,au,bz,bA,bB,bC,bD,av,bE,bF,bG,bH int32
var bI,bJ,bK,bL,bM,L,aw,bN,bO,y,ax,bP,k,bQ,bR,ay int32
var bS,az,bT,aA,l,aB,bU,aC,bV,n,aD,bW,aE,bX,bY,bZ int32
var N,O,r,s,t,u,b0,P,o,z,b1,aF,b2,aG,b3,b4 int32
var b5,Q,aH,b6,b7,b8,b9,aI,ca,cb,cc,A,cd,aJ,aK,R int32
var p,S,v,aL,T,aM,aN,B,C,aO,aP,ce,cf,cg,U,ch int32
var ci,q,cj,ck,aQ,cl,V,cm,aR,cn int32
var D,co,cp,cq,cr,cs,ct int64
_,_,_=aW,bl,cb
e=0
aS=m.G0
d=aS-16
m.G0=d
*_i32(a,uint32(d)+8)=e
aT=int32(*_u8(a,uint32(l0)+24))
if aT==8{goto t
}
u:aV= *(*int32)(unsafe.Add(a,_consts[34]))
aW=Fn11970(m,aV,8421528,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
v: *_i32(a,uint32(l1)+8)=2
b:m.G0=d+16
return
w:a1=m.G0
b=a1-48
m.G0=b
E=0
*_i32(a,uint32(b)+44)=E
*_i32(a,uint32(b)+40)=E
D=0
*_i64(a,uint32(b)+32)=D
*_i64(a,uint32(b)+24)=D
*_i64(a,uint32(b)+16)=D
*_i32(a,uint32(b)+8)=E
*_i64(a,uint32(b))=D
w= *_i32(a,uint32(l0)+28)
if uint32(w-9)<=4294967291{goto x
}
F=l0+48
a3=int32(*_u8(a,uint32(l0)+56))
if a3==6{goto y
}
W=1
X=Fn11520(m,F,W)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if X!=0{Y=X
goto k
}
r=F
s=W
t=4
u=9
d:Fn11503(m,u,s,0,t,r)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
P= -1
l:m.G0=b+48
if P== -1{goto z
}
o= *_i32(a,uint32(d)+4)
z= *_i32(a,uint32(d))
b1=int32(*_u8(a,uint32(c)+148))
if b1&2!=0{goto A
}
b6=Fn6489(m,c,z,o)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if 0<=b6{goto m
}
Fn11415(m,z)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
B:aY=Fn6590(m,c)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if 0<=aY{goto w
}
Fn6055(m,c)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto v
t:aU= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(aU-8))
if c!=0{goto B
}
goto u
a:return
x:Fn11502(m,5,8)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
r=e
s=e
t=e
u=1
goto d
k:G=l0- -64
a6=int32(*_u8(a,uint32(l0)+72))
if a6==4{goto C
}
Z=2
a7=Fn11526(m,G,b+24,Z)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7==0{N=G
O=Z
goto i
}
D:H=l0+96
aa=4
a9=int32(*_u8(a,uint32(l0)+104))
if a9==aa{goto E
}
ba=Fn11526(m,H,b+32,4)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba==0{N=H
O=aa
goto i
}
F:I=l0+112
bc=int32(*_u8(a,uint32(l0)+120))
if bc==4{goto G
}
ab=5
bd=Fn11526(m,I,b+16,ab)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd==0{N=I
O=ab
goto i
}
H:if w==5{g=e
h=e
goto c
}
ac=int32(*_u8(a,uint32(l0)+136))
if ac==3{f=1
goto n
}
ad=2
if ac!=ad{goto I
}
f=0
n:if uint32(w)<7{g=f
h=e
goto c
}
ah=int32(*_u8(a,uint32(l0)+152))
if ah==3{i=1
goto o
}
ai=2
if ah!=ai{goto J
}
i=0
o:if w!=8{g=f
h=i
goto c
}
bh=int32(*_u8(a,uint32(l0)+168))
if bh==1{g=f
h=i
goto c
}
bi=Fn6482(m,l0+160,b+44,b+40)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi!= -1{g=f
h=i
goto c
}
am=0
Fn10898(m,am,2,8576157,am)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
an=0
*_i32(a,uint32(b)+44)=an
*_i32(a,uint32(b)+40)=an
g=f
h=i
c:x=l0+80
J=int32(*_u8(a,uint32(l0)+88))
bl=base.B2i32(J!=7)
if J!=7{goto p
}
bm= *_i32(a,uint32(x))
bn= *_i32(a,uint32(bm)+24)
if bn!=0{goto p
}
ao=0
Fn10898(m,ao,2,8394875,ao)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
P= -1
goto l
y:a4= *_i32(a,uint32(F))
Y=a4
goto k
i:r=N
s=O
t=e
u=9
goto d
C:co= *_i64(a,uint32(G))
*_i64(a,uint32(b)+24)=co
goto D
E:cp= *_i64(a,uint32(H))
*_i64(a,uint32(b)+32)=cp
goto F
G:cq= *_i64(a,uint32(I))
*_i64(a,uint32(b)+16)=cq
goto H
I:ae=6
af=l0+128
ag=Fn11523(m,af,ae)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if ag==2{r=af
s=ae
t=ad
u=9
goto d
}
f=base.B2i32(ag!=0)
goto n
J:aj=7
ak=l0+144
al=Fn11523(m,ak,aj)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if al==2{r=ak
s=aj
t=ai
u=9
goto d
}
i=base.B2i32(al!=0)
goto o
p:ap= *_i32(a,uint32(b)+44)
K=0
aq= *_i32(a,uint32(b)+40)
ar=g+h+base.B2i32(ap!=K)+base.B2i32(aq!=K)+base.B2i32(ap|aq!=K)+5
if J!=7{goto K
}
bp= *_i32(a,uint32(x))
bq= *_i32(a,uint32(bp)+24)
as=ar+bq+1
L:Fn6483(m,b,as,9292052,7)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn6524(m,b,Y)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
cr= *_i64(a,uint32(b)+24)
Fn6521(m,b,cr)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu=int32(*_u8(a,uint32(l0)+88))
if bu==7{goto M
}
j=Fn6598(m,c,x)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Fn6524(m,b,j)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
at= *_i32(a,uint32(j)+4)
if at&64!=0{goto e
}
by= *_i32(a,uint32(j))
au=by-1
*_i32(a,uint32(j))=au
if au!=0{goto e
}
if at&128!=0{goto N
}
Fn11415(m,j)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
e:cs= *_i64(a,uint32(b)+32)
Fn6521(m,b,cs)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
ct= *_i64(a,uint32(b)+16)
Fn6521(m,b,ct)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if g!=0{goto O
}
P:if h!=0{goto Q
}
R:av= *_i32(a,uint32(b)+40)
bE= *_i32(a,uint32(b)+44)
if bE==0{goto q
}
if av==0{goto q
}
Fn6484(m,b,9405290,5)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(b)+44)
Fn6524(m,b,bG)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
S:bJ= *_i32(a,uint32(b)+40)
Fn6524(m,b,bJ)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
T:bL=int32(*_u8(a,uint32(l0)+88))
if bL!=7{goto r
}
Fn6484(m,b,9205104,4)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
L= *_i32(a,uint32(x))
aw= *_i32(a,uint32(L)+20)
if aw==0{goto r
}
bN= *_i32(a,uint32(L)+8)
bO= *_i32(a,uint32(L)+16)
y=bO
ax=aw
U:bP=int32(*_u8(a,uint32(y+8)))
if bP==0{goto f
}
k=Fn6598(m,c,y)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn6524(m,b,k)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
ay= *_i32(a,uint32(k)+4)
if ay&64!=0{goto f
}
bS= *_i32(a,uint32(k))
az=bS-1
*_i32(a,uint32(k))=az
if az!=0{goto f
}
if ay&128!=0{goto V
}
Fn11415(m,k)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
f:aA=ax-1
if aA!=0{y=y+(32-bN<<2&16)
ax=aA
goto U
}
r:l= *_i32(a,uint32(b)+44)
if l==0{goto g
}
aB= *_i32(a,uint32(l)+4)
if aB&64!=0{goto g
}
bU= *_i32(a,uint32(l))
aC=bU-1
*_i32(a,uint32(l))=aC
if aC!=0{goto g
}
if aB&128!=0{goto W
}
Fn11415(m,l)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
g:n= *_i32(a,uint32(b)+40)
if n==0{goto h
}
aD= *_i32(a,uint32(n)+4)
if aD&64!=0{goto h
}
bW= *_i32(a,uint32(n))
aE=bW-1
*_i32(a,uint32(n))=aE
if aE!=0{goto h
}
if aD&128!=0{goto X
}
Fn11415(m,n)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
h:bY= *_i32(a,uint32(b))
*_i32(a,uint32(d))=bY
bZ= *_i32(a,uint32(b)+4)
*_i32(a,uint32(d+4))=bZ
P=0
goto l
K:as=ar
goto L
M:Fn6484(m,b,9844351,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto e
N:Fn38023(m,j)
a=m.M
goto e
O:Fn6484(m,b,9168685,4)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto P
Q:Fn6484(m,b,9308953,7)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto R
q:if av==0{goto T
}
Fn6484(m,b,9272815,4)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto S
V:Fn38023(m,k)
a=m.M
goto f
W:Fn38023(m,l)
a=m.M
goto g
X:Fn38023(m,n)
a=m.M
goto h
z: *_i32(a,uint32(l1)+8)=2
goto b
m:Fn11415(m,z)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
aI=int32(*_u16(a,uint32(c)+148))
if aI==0{goto Y
}
if aI&2!=0{goto s
}
A=Fn6501(m,c,d+12)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if A!=0{goto Z
}
aa: *_i32(a,uint32(l1)+8)=2
goto b
A:aF= *_i32(a,uint32(c)+164)
if aF!=0{goto ab
}
ac:Fn13748(m,c+164,o)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *_i32(a,uint32(c)+164)
b5= *_i32(a,uint32(c)+168)
Q=b5
aH=b4
ad:if o!=0{goto ae
}
af: *_i32(a,uint32(c)+168)=o+Q
goto m
ab:b2= *_i32(a,uint32(c)+172)
aG= *_i32(a,uint32(c)+168)
if uint32(o)<uint32(b2-aG){Q=aG
aH=aF
goto ad
}
goto ac
ae:base.MemoryCopy(m,Q+aH,z,o)
goto af
Y:ca= *_i32(a,uint32(d)+8)
cb=Fn6531(m,l0,l1,c,0,ca)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto b
s:cg= *_i32(a,uint32(d)+8)
U=Fn6595(m,c)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(U)+8)=cg
*_i32(a,uint32(U))=4577
ci=int32(*_u8(a,uint32(c)+200))
*_u8(a,uint32(U)+4)=uint8(ci)
q= *_i32(a,uint32(l0)+16)
cj=int32(*_u8(a,uint32(l0)+24))
if cj!=10{goto ag
}
V= *_i32(a,uint32(q)+8)
cm= *_i32(a,uint32(q)+12)
aR= *_i32(a,uint32(q)+16)
*_i32(a,uint32(l1)+8)=aR
*_i32(a,uint32(l1)+4)=cm
*_i32(a,uint32(l1))=V
if aR&65280==0{goto b
}
cn= *_i32(a,uint32(V))
*_i32(a,uint32(V))=cn+1
goto b
Z:aJ=9314852
aK=int32(*_u8(a,uint32(A)))
if aK==0{goto ah
}
R=A+1
p=aJ
S=6
v=aK
ai:aL=int32(*_u8(a,uint32(p)))
if v!=aL{B=p
C=v
goto j
}
if aL==0{B=p
C=v
goto j
}
if S==0{B=p
C=v
goto j
}
T=1
aM=p+T
aN=int32(*_u8(a,uint32(R)))
if aN!=0{R=R+T
p=aM
S=S-T
v=aN
goto ai
}
B=aM
C=0
j:aO=B
aP=C
aj:ce=int32(*_u8(a,uint32(aO)))
Fn11415(m,A)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if aP-ce==0{goto s
}
goto aa
ah:aO=aJ
aP=0
goto aj
ag:ck= *_i32(a,uint32(l0)+20)
aQ= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=aQ
*_i32(a,uint32(l1)+4)=ck
*_i32(a,uint32(l1))=q
if aQ&65280==0{goto b
}
cl= *_i32(a,uint32(q))
*_i32(a,uint32(q))=cl+1
goto b
}
func Fn6587(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var cE,p,aN,cF,aO,aP,g,cG,cH,c,aQ,aR,cI,b,aS,q int32
var aT,w,x,aU,cJ,aV,cK,aW,y,aX,z,cL,i,aY,cM,aZ int32
var cN,cO,n,cP,cQ,cR,cS,a0,a1,a2,A,B,a3,cT,a4,cU int32
var a5,C,a6,D,cV,cW,r,a7,a8,E,F,a9,cX,ba,cY,bb int32
var G,bc,H,cZ,c0,c1,I,bd,be,J,K,bf,c2,bg,c3,bh int32
var L,bi,N,c4,O,s,bj,P,Q,bk,c5,bl,c6,bm,R,bn int32
var S,c7,j,bo,c8,bp,c9,da,db,dc,o,dd,de,df,dg,T int32
var dh,di,dj,bq,br,U,V,bs,dk,bt,dl,bu,W,bv,X,bw int32
var dm,dn,t,bx,by,Y,Z,bz,do,bA,dp,bB,aa,bC,ab,dq int32
var dr,ds,ac,bD,bE,ad,ae,bF,dt,bG,du,bH,af,bI,ag,dv int32
var ah,bJ,bK,ai,aj,bL,dw,bM,dx,bN,ak,bO,al,dy,bP,dz int32
var dA,dB,dC,am,bQ,dD,bR,k,bS,dE,dF,u,bT,dG,dH,dI int32
var bU,dJ,dK,an,bV,bW,ao,ap,bX,dL,bY,dM,bZ,aq,b0,ar int32
var dN,b1,b2,b3,as,at,b4,dO,b5,dP,b6,au,b7,av,dQ,v int32
var b8,dR,aw,b9,dS,ca,h,cb,dT,dU,e,cc,cd,dV,f,ce int32
var cf,cg,ax,ay,ch,dW,ci,dX,cj,az,ck,aA,dY,dZ,d0,aB int32
var cl,cm,aC,aD,cn,d1,co,d2,cp,aE,cq,aF,d3,cr,cs,ct int32
var aG,aH,cu,d4,cv,d5,cw,aI,cx,aJ,d6,d7,d8,d9,ea,cy int32
var l,cz,eb,ec,cA,d,ed,cB int32
var ee,cC,ef,eg,eh,ei,aK,ej,ek,aL,el,em,aM,cD int64
var en,eo,ep,eq float64
cE=m.G0
p=cE-16
m.G0=p
aN= *_i32(a,uint32(l1)+20)
if aN!=0{goto C
}
D:cB=0
E:m.G0=p+16
return cB
c:Fn13880(m,d,0)
a=m.M
ed=m.ExcPending
if ed!=0{goto b
}
cB= -1
goto E
C:cF= *_i32(a,uint32(l1)+16)
aO=0
aP=aN
g=cF
F:cG=int32(*_u8(a,uint32(l1)+8))
if cG&4!=0{goto G
}
cH= *_i32(a,uint32(g)+24)
c=cH
aQ=g+32
H:aR=int32(*_u8(a,uint32(g)+8))
if aR==0{goto a
}
if c==0{goto a
}
if aR==10{goto I
}
b=g
J:aS= *_i32(a,uint32(c)+16)
if aS!=4{r=aS
goto i
}
q=c+20
aT=8455570
if q==aT{goto K
}
w=q
x=aT
aU=4
L:cJ=int32(*_u8(a,uint32(w)))
aV=int32(*_u8(a,uint32(cJ)+uint32(_consts[35])))
cK=int32(*_u8(a,uint32(x)))
aW=int32(*_u8(a,uint32(cK)+uint32(_consts[35])))
if aV==aW{goto M
}
z=aV-aW
j:if z==0{goto N
}
a1= *_i32(a,uint32(c)+16)
if a1!=4{r=a1
goto i
}
a2=8468567
if q==a2{goto O
}
A=q
B=a2
a3=4
P:cT=int32(*_u8(a,uint32(A)))
a4=int32(*_u8(a,uint32(cT)+uint32(_consts[35])))
cU=int32(*_u8(a,uint32(B)))
a5=int32(*_u8(a,uint32(cU)+uint32(_consts[35])))
if a4==a5{goto Q
}
D=a4-a5
k:if D==0{goto R
}
cW= *_i32(a,uint32(c)+16)
r=cW
i:if r==14{goto S
}
I=r
T:if I==11{goto U
}
O=I
V:if O!=10{t=O
goto f
}
s=c+20
bj=8482596
if s==bj{goto W
}
P=s
Q=bj
bk=10
X:c5=int32(*_u8(a,uint32(P)))
bl=int32(*_u8(a,uint32(c5)+uint32(_consts[35])))
c6=int32(*_u8(a,uint32(Q)))
bm=int32(*_u8(a,uint32(c6)+uint32(_consts[35])))
if bl==bm{goto Y
}
S=bl-bm
l:if S!=0{goto Z
}
c7=int32(*_u8(a,uint32(b)+8))
if c7!=6{goto aa
}
j= *_i32(a,uint32(l0)+96)
if j==0{goto ab
}
bo= *_i32(a,uint32(j)+4)
if bo&64!=0{goto g
}
c8= *_i32(a,uint32(j))
bp=c8-1
*_i32(a,uint32(j))=bp
if bp!=0{goto g
}
if bo&128==0{goto ac
}
Fn38023(m,j)
a=m.M
g:dc=int32(*_u8(a,uint32(b)+8))
if dc!=6{goto ad
}
ab:o= *_i32(a,uint32(b))
dd=int32(*_u8(a,uint32(o)+4))
if dd&64!=0{T=o
goto m
}
de= *_i32(a,uint32(o))
*_i32(a,uint32(o))=de+1
T=o
m:dh=1
*_u8(a,uint32(l0)+92)=uint8(dh)
*_i32(a,uint32(l0)+96)=T
a:cA=aP-1
if cA!=0{aO=c
aP=cA
g=aQ
goto F
}
goto D
G:c=aO
aQ=g+16
goto H
I:cI= *_i32(a,uint32(g))
b=cI+8
goto J
K:z=0
goto j
ae:z=0
goto j
M:y=1
aX=aU-y
if aX!=0{w=w+y
x=x+y
aU=aX
goto L
}
goto ae
N:cL=int32(*_u8(a,uint32(b)+8))
if cL!=6{goto af
}
i= *_i32(a,uint32(l0)+8)
if i!=0{goto ag
}
ah:n= *_i32(a,uint32(b))
cP=int32(*_u8(a,uint32(n)+4))
if cP&64!=0{a0=n
goto n
}
cQ= *_i32(a,uint32(n))
*_i32(a,uint32(n))=cQ+1
*_i32(a,uint32(l0)+8)=n
goto a
af:d=8455407
goto c
n: *_i32(a,uint32(l0)+8)=a0
goto a
ai:cR=Fn13655(m,b)
a=m.M
cS=m.ExcPending
if cS!=0{goto b
}
a0=cR
goto n
ag:aY= *_i32(a,uint32(i)+4)
if aY&64!=0{goto h
}
cM= *_i32(a,uint32(i))
aZ=cM-1
*_i32(a,uint32(i))=aZ
if aZ!=0{goto h
}
if aY&128!=0{goto aj
}
Fn11415(m,i)
a=m.M
cN=m.ExcPending
if cN!=0{goto b
}
h:cO=int32(*_u8(a,uint32(b)+8))
if cO!=6{goto ai
}
goto ah
aj:Fn38023(m,i)
a=m.M
goto h
b:return 0
O:D=0
goto k
ak:D=0
goto k
Q:C=1
a6=a3-C
if a6!=0{A=A+C
B=B+C
a3=a6
goto P
}
goto ak
R:cV=int32(*_u8(a,uint32(b)+8))
if cV==4{ee= *_i64(a,uint32(b))
*_u32(a,uint32(l0)+12)=uint32(ee)
goto a
}
d=8468462
goto c
S:a7=c+20
a8=8453596
if a7==a8{goto al
}
E=a7
F=a8
a9=14
am:cX=int32(*_u8(a,uint32(E)))
ba=int32(*_u8(a,uint32(cX)+uint32(_consts[35])))
cY=int32(*_u8(a,uint32(F)))
bb=int32(*_u8(a,uint32(cY)+uint32(_consts[35])))
if ba==bb{goto an
}
H=ba-bb
o:if H==0{goto ao
}
c1= *_i32(a,uint32(c)+16)
I=c1
goto T
al:H=0
goto o
ap:H=0
goto o
an:G=1
bc=a9-G
if bc!=0{E=E+G
F=F+G
a9=bc
goto am
}
goto ap
ao:cZ=int32(*_u8(a,uint32(b)+8))
switch cZ-4{case 0:case 1:goto aq
default:d=8453275
goto c
}
eo=Fn13654(m,b)
a=m.M
c0=m.ExcPending
if c0!=0{goto b
}
*_f64(a,uint32(l0)+24)=eo
goto a
aq:en= *_f64(a,uint32(b))
*_f64(a,uint32(l0)+24)=en
goto a
f:if t==13{goto ar
}
ac=t
as:if ac==3{goto at
}
ah=ac
au:if ah!=4{an=ah
goto p
}
bJ=c+20
bK=8822008
if bJ==bK{goto av
}
ai=bJ
aj=bK
bL=4
aw:dw=int32(*_u8(a,uint32(ai)))
bM=int32(*_u8(a,uint32(dw)+uint32(_consts[35])))
dx=int32(*_u8(a,uint32(aj)))
bN=int32(*_u8(a,uint32(dx)+uint32(_consts[35])))
if bM==bN{goto ax
}
al=bM-bN
q:if al!=0{goto ay
}
dy=int32(*_u8(a,uint32(b)+8))
if dy&254==6{goto az
}
d=8571802
goto c
Z:bq= *_i32(a,uint32(c)+16)
if bq!=10{t=bq
goto f
}
br=8595484
if s==br{goto aA
}
U=s
V=br
bs=10
aB:dk=int32(*_u8(a,uint32(U)))
bt=int32(*_u8(a,uint32(dk)+uint32(_consts[35])))
dl=int32(*_u8(a,uint32(V)))
bu=int32(*_u8(a,uint32(dl)+uint32(_consts[35])))
if bt==bu{goto aC
}
X=bt-bu
r:if X==0{goto aD
}
dn= *_i32(a,uint32(c)+16)
t=dn
goto f
aa:di=Fn13668(m,b)
a=m.M
dj=m.ExcPending
if dj!=0{goto b
}
*_u8(a,uint32(l0)+92)=uint8(di)
goto a
ad:df=Fn13655(m,b)
a=m.M
dg=m.ExcPending
if dg!=0{goto b
}
T=df
goto m
ac:Fn11415(m,j)
a=m.M
db=m.ExcPending
if db!=0{goto b
}
goto g
aE:c9=int32(*_u8(a,uint32(b)+8))
switch c9-4{case 0:goto aF
case 1:goto aG
default:d=8453516
goto c
}
U:bd=c+20
be=8453611
if bd==be{goto aH
}
J=bd
K=be
bf=11
aI:c2=int32(*_u8(a,uint32(J)))
bg=int32(*_u8(a,uint32(c2)+uint32(_consts[35])))
c3=int32(*_u8(a,uint32(K)))
bh=int32(*_u8(a,uint32(c3)+uint32(_consts[35])))
if bg==bh{goto aJ
}
N=bg-bh
s:if N==0{goto aE
}
c4= *_i32(a,uint32(c)+16)
O=c4
goto V
aH:N=0
goto s
aK:N=0
goto s
aJ:L=1
bi=bf-L
if bi!=0{J=J+L
K=K+L
bf=bi
goto aI
}
goto aK
W:S=0
goto l
aL:S=0
goto l
Y:R=1
bn=bk-R
if bn!=0{P=P+R
Q=Q+R
bk=bn
goto X
}
goto aL
aF:eq=Fn13654(m,b)
a=m.M
da=m.ExcPending
if da!=0{goto b
}
*_f64(a,uint32(l0)+32)=eq
goto a
aG:ep= *_f64(a,uint32(b))
*_f64(a,uint32(l0)+32)=ep
goto a
aA:X=0
goto r
aM:X=0
goto r
aC:W=1
bv=bs-W
if bv!=0{U=U+W
V=V+W
bs=bv
goto aB
}
goto aM
aD:bw=8668875
dm=int32(*_u8(a,uint32(b)+8))
if dm!=4{d=bw
goto c
}
cC= *_i64(a,uint32(b))
if cC<0{d=bw
goto c
}
*_u32(a,uint32(l0)+48)=uint32(cC)
goto a
ar:bx=c+20
by=8800715
if bx==by{goto aN
}
Y=bx
Z=by
bz=13
aO:do=int32(*_u8(a,uint32(Y)))
bA=int32(*_u8(a,uint32(do)+uint32(_consts[35])))
dp=int32(*_u8(a,uint32(Z)))
bB=int32(*_u8(a,uint32(dp)+uint32(_consts[35])))
if bA==bB{goto aP
}
ab=bA-bB
t:if ab==0{goto aQ
}
ds= *_i32(a,uint32(c)+16)
ac=ds
goto as
aN:ab=0
goto t
aR:ab=0
goto t
aP:aa=1
bC=bz-aa
if bC!=0{Y=Y+aa
Z=Z+aa
bz=bC
goto aO
}
goto aR
aQ:dq=int32(*_u8(a,uint32(b)+8))
switch dq-4{case 0:goto aS
case 1:default:d=8800692
goto c
}
eg=Fn13641(m,b,0)
a=m.M
dr=m.ExcPending
if dr!=0{goto b
}
*_i64(a,uint32(l0)+40)=eg
goto a
aS:ef= *_i64(a,uint32(b))
*_i64(a,uint32(l0)+40)=ef
goto a
p:if an==8{goto aT
}
b1=an
aU:if b1!=7{goto u
}
b2=c+20
b3=8866802
if b2==b3{goto aV
}
as=b2
at=b3
b4=7
aW:dO=int32(*_u8(a,uint32(as)))
b5=int32(*_u8(a,uint32(dO)+uint32(_consts[35])))
dP=int32(*_u8(a,uint32(at)))
b6=int32(*_u8(a,uint32(dP)+uint32(_consts[35])))
if b5==b6{goto aX
}
av=b5-b6
v:if av!=0{goto u
}
dQ=m.G0
v=dQ-16
m.G0=v
b8= -1
if l0==0{l=b8
goto d
}
dR=int32(*_u8(a,uint32(b)+8))
if dR!=7{l=b8
goto d
}
aw= *_i32(a,uint32(b))
b9= *_i32(a,uint32(aw)+20)
if b9!=0{goto aY
}
aZ:l=0
d:m.G0=v+16
if l==0{goto a
}
d=8561706
goto c
ay:dK= *_i32(a,uint32(c)+16)
an=dK
goto p
az:Fn6481(m,l0,b)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto b
}
goto a
a0:bP=8561512
if l0==0{d=bP
goto c
}
dz=int32(*_u8(a,uint32(b)+8))
if dz!=7{d=bP
goto c
}
dA= *_i32(a,uint32(l0)+4)
if dA==0{goto a1
}
a2:am= *_i32(a,uint32(b))
bQ= *_i32(a,uint32(am)+20)
if bQ==0{goto a
}
dD= *_i32(a,uint32(am)+16)
bR=bQ
k=dD
bS=0
a3:dE=int32(*_u8(a,uint32(am)+8))
if dE&4!=0{goto a4
}
dF= *_i32(a,uint32(k)+24)
u=dF
bT=k+32
a5:dG=int32(*_u8(a,uint32(k)+8))
if dG==0{goto w
}
if u==0{goto w
}
dH= *_i32(a,uint32(l0)+4)
Fn11245(m,dH,8785150,u+20,k)
a=m.M
dI=m.ExcPending
if dI!=0{goto b
}
w:bU=bR-1
if bU!=0{bR=bU
k=bT
bS=u
goto a3
}
goto a
at:bD=c+20
bE=8785150
if bD==bE{goto a6
}
ad=bD
ae=bE
bF=3
a7:dt=int32(*_u8(a,uint32(ad)))
bG=int32(*_u8(a,uint32(dt)+uint32(_consts[35])))
du=int32(*_u8(a,uint32(ae)))
bH=int32(*_u8(a,uint32(du)+uint32(_consts[35])))
if bG==bH{goto a8
}
ag=bG-bH
x:if ag==0{goto a0
}
dv= *_i32(a,uint32(c)+16)
ah=dv
goto au
a6:ag=0
goto x
a9:ag=0
goto x
a8:af=1
bI=bF-af
if bI!=0{ad=ad+af
ae=ae+af
bF=bI
goto a7
}
goto a9
av:al=0
goto q
ba:al=0
goto q
ax:ak=1
bO=bL-ak
if bO!=0{ai=ai+ak
aj=aj+ak
bL=bO
goto aw
}
goto ba
a1:dB=Fn11243(m)
a=m.M
dC=m.ExcPending
if dC!=0{goto b
}
*_i32(a,uint32(l0)+4)=dB
goto a2
a4:u=bS
bT=k+16
goto a5
u: *_i32(a,uint32(p))=c+20
Fn10898(m,0,2,9565784,p)
a=m.M
ec=m.ExcPending
if ec!=0{goto b
}
goto a
bb:cz=8679969
eb=int32(*_u8(a,uint32(b)+8))
if eb!=4{d=cz
goto c
}
cD= *_i64(a,uint32(b))
if 2147483647<uint64(cD){d=cz
goto c
}
*_i64(a,uint32(l0)+128)=cD
goto a
aT:bV=c+20
bW=8907668
if bV==bW{goto bc
}
ao=bV
ap=bW
bX=8
bd:dL=int32(*_u8(a,uint32(ao)))
bY=int32(*_u8(a,uint32(dL)+uint32(_consts[35])))
dM=int32(*_u8(a,uint32(ap)))
bZ=int32(*_u8(a,uint32(dM)+uint32(_consts[35])))
if bY==bZ{goto be
}
ar=bY-bZ
y:if ar==0{goto bb
}
dN= *_i32(a,uint32(c)+16)
b1=dN
goto aU
bc:ar=0
goto y
bf:ar=0
goto y
be:aq=1
b0=bX-aq
if b0!=0{ao=ao+aq
ap=ap+aq
bX=b0
goto bd
}
goto bf
aV:av=0
goto v
bg:av=0
goto v
aX:au=1
b7=b4-au
if b7!=0{as=as+au
at=at+au
b4=b7
goto aW
}
goto bg
aY:dS= *_i32(a,uint32(aw)+16)
ca=0
h=dS
cb=b9
bh:dT=int32(*_u8(a,uint32(aw)+8))
if dT&4!=0{goto bi
}
dU= *_i32(a,uint32(h)+24)
e=dU
cc=h+32
bj:cd=int32(*_u8(a,uint32(h)+8))
if cd==0{goto e
}
if e==0{goto e
}
if cd==10{goto bk
}
f=h
bl:ce= *_i32(a,uint32(e)+16)
if ce==9{goto bm
}
aB=ce
bn:if aB==4{goto bo
}
cr=aB
bp:if cr==3{goto bq
}
br: *_i32(a,uint32(v))=e+20
Fn10898(m,0,2,9565850,v)
a=m.M
d6=m.ExcPending
if d6!=0{goto b
}
e:cy=cb-1
if cy!=0{ca=e
h=cc
cb=cy
goto bh
}
goto aZ
bi:e=ca
cc=h+16
goto bj
bk:dV= *_i32(a,uint32(h))
f=dV+8
goto bl
bm:cf=e+20
cg=8777123
if cf==cg{goto bs
}
ax=cf
ay=cg
ch=9
bt:dW=int32(*_u8(a,uint32(ax)))
ci=int32(*_u8(a,uint32(dW)+uint32(_consts[35])))
dX=int32(*_u8(a,uint32(ay)))
cj=int32(*_u8(a,uint32(dX)+uint32(_consts[35])))
if ci==cj{goto bu
}
aA=ci-cj
z:if aA==0{goto bv
}
d0= *_i32(a,uint32(e)+16)
aB=d0
goto bn
bs:aA=0
goto z
bw:aA=0
goto z
bu:az=1
ck=ch-az
if ck!=0{ax=ax+az
ay=ay+az
ch=ck
goto bt
}
goto bw
bv:dY=int32(*_u8(a,uint32(f)+8))
if dY==4{goto bx
}
ei=Fn13641(m,f,0)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto b
}
aK=ei
by:if 6<uint64(aK){goto bz
}
*_u32(a,uint32(l0)+56)=uint32(aK)
goto e
bx:eh= *_i64(a,uint32(f))
aK=eh
goto by
bz:l= -1
goto d
bA:d9=int32(*_u8(a,uint32(f)+8))
if d9==4{goto bB
}
em=Fn13641(m,f,0)
a=m.M
ea=m.ExcPending
if ea!=0{goto b
}
aM=em
bC:if aM<0{goto bD
}
*_i64(a,uint32(l0)+72)=aM*1000
goto e
bE:d7=int32(*_u8(a,uint32(f)+8))
if d7==4{goto bF
}
ek=Fn13641(m,f,0)
a=m.M
d8=m.ExcPending
if d8!=0{goto b
}
aL=ek
bG:if aL<0{goto bH
}
*_i64(a,uint32(l0)+64)=aL*1000
goto e
bo:cl=e+20
cm=8908005
if cl==cm{goto bI
}
aC=cl
aD=cm
cn=4
bJ:d1=int32(*_u8(a,uint32(aC)))
co=int32(*_u8(a,uint32(d1)+uint32(_consts[35])))
d2=int32(*_u8(a,uint32(aD)))
cp=int32(*_u8(a,uint32(d2)+uint32(_consts[35])))
if co==cp{goto bK
}
aF=co-cp
A:if aF==0{goto bE
}
d3= *_i32(a,uint32(e)+16)
cr=d3
goto bp
bI:aF=0
goto A
bL:aF=0
goto A
bK:aE=1
cq=cn-aE
if cq!=0{aC=aC+aE
aD=aD+aE
cn=cq
goto bJ
}
goto bL
bq:cs=e+20
ct=8696003
if cs==ct{goto bM
}
aG=cs
aH=ct
cu=3
bN:d4=int32(*_u8(a,uint32(aG)))
cv=int32(*_u8(a,uint32(d4)+uint32(_consts[35])))
d5=int32(*_u8(a,uint32(aH)))
cw=int32(*_u8(a,uint32(d5)+uint32(_consts[35])))
if cv==cw{goto bO
}
aJ=cv-cw
B:if aJ==0{goto bA
}
goto br
bM:aJ=0
goto B
bP:aJ=0
goto B
bO:aI=1
cx=cu-aI
if cx!=0{aG=aG+aI
aH=aH+aI
cu=cx
goto bN
}
goto bP
bF:ej= *_i64(a,uint32(f))
aL=ej
goto bG
bH:l= -1
goto d
bB:el= *_i64(a,uint32(f))
aM=el
goto bC
bD:l= -1
goto d
}
func Fn6974(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var w,aO,b,r,x,Y,aP,aQ,aR,aS,y,aT,i,aU,aV,d int32
var aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,Z,a6,a7,a8,a9,ba int32
var bb,aa,bc,bd,be,bf,bg,bh,bi,bj,bk,ab,ac,bl,ad,ae int32
var z,bm,A,B,C,af,ag,ah,D,ai,E,bn,bo,bp,aj,bq int32
var ak,br,s,al,bs,bt,t,am,bu,an,ao,bv,bw,ap,F,bx int32
var G,H,I,aq,ar,as,J,at,K,by,bz,au,bA,bB,e,bC int32
var j,k,L,bD,N,bE,O,bF,bG,bH,bI,bJ,bK,bL,bM,bN int32
var bO,bP,bQ,bR,bS,av,bT,bU,bV,bW,f,bX,l,n,P,bY int32
var Q,bZ,R,b0,b1,b2,b3,g,b4,aw,b5,ax,b6,b7,b8,b9 int32
var ca,cb,cc,ay,cd,ce,cf,cg,h,ch,o,p,S,ci,T,cj int32
var U,ck,cl,cm,cn,az,aA,co,cp,cq,V,cr,q,cs,ct,u int32
var W,v,X,aB,cu,cv,cw,cx,cy,cz,aC,cA,cB,aD,cC,cD int32
var aE,cE,cF,cG,cH,aF,cI,cJ,cK,aG,cL,cM,cN,c int32
var aH,aI,aJ,cO,cP,cQ,cR,aK,aL,aM,cS,cT,aN,cU,cV int64
var cW,cX,cY,cZ,c0,c1 float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aQ,aU,ba,bh,bN,b7,cp,cs,cu,cx,cA,cC,cE,cG,cJ,cM
w=l1
aO=m.G0
b=aO-2128
m.G0=b
r=l0+24
x=r+w<<2
Y= *_i32(a,uint32(x))
if Y==0{goto m
}
*_u16(a,uint32(l0)+uint32(_consts[36]))=uint16(w)
aS= *_i32(a,uint32(Y))
*_i32(a,uint32(l0)+uint32(_consts[37]))=aS
y=b+1104
aT=m.G0
i=aT-16
m.G0=i
if y!=0{goto n
}
o:m.G0=i+16
d=l0+83052
cO= *_i64(a,uint32(b)+1112)
cP=base.I64_div_s(cO,int64(-1000))
cQ= *_i64(a,uint32(b)+1104)
p:aW= *_i32(a,uint32(l0))
aX=int32(*_u16(a,uint32(aW)+148))
if aX!=1{goto e
}
aY= *_i32(a,uint32(l0)+uint32(_consts[37]))
aZ=int32(*_u16(a,uint32(aY)+148))
if aZ==1{goto e
}
a0= *_i32(a,uint32(x))
a1= *_i32(a,uint32(a0))
a2=Fn6957(m,a1,9835830,15)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=0{goto q
}
a4= *_i32(a,uint32(l0)+uint32(_consts[37]))
a5=1
*_u16(a,uint32(a4)+148)=uint16(a5)
Z= *_i32(a,uint32(l0))
a6= *_i32(a,uint32(Z)+192)
*_i32(a,uint32(Z)+192)=a6+15
e:a7=Fn6958(m,l0,l2,l3,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7== -1{goto r
}
aa=Fn6959(m,l0,l0+83032)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if aa<=0{goto s
}
be= *_i32(a,uint32(l0))
bf=int32(*_u16(a,uint32(be)+148))
if bf==1{goto t
}
bj= *_i32(a,uint32(l0)+uint32(_consts[38]))
switch bj-1{case 0:goto u
case 1:goto v
default:}
f:cR= *_i64(a,uint32(l0)+8)
if cR==0{goto w
}
V=b+1104
cr=m.G0
q=cr-16
m.G0=q
if V!=0{goto x
}
y:m.G0=q+16
cS= *_i64(a,uint32(l0)+8)
cT= *_i64(a,uint32(b)+1112)
aN=1000
cU=base.I64_div_s(cT,aN)
cV= *_i64(a,uint32(b)+1104)
u=base.B2i32(cS<=cU+cP+(cV-cQ)*aN)
z:W=int32(*_u16(a,uint32(l0)+uint32(_consts[39])))
if W!=0{v=u
X=W
goto g
}
if u==0{goto p
}
v=u
X=W
g:if X&65535!=0{goto A
}
if(v^1)&base.B2i32(aa!= -1)==0{goto B
}
aF=0
*_i32(a,uint32(l0)+uint32(_consts[38]))=aF
c=aF
b:m.G0=b+2128
return base.I32_extend16_s(c)
m: *_i32(a,uint32(b))=w
aP= *(*int32)(unsafe.Add(a,_consts[40]))
aQ=Fn11991(m,aP,0,8656488,b)
a=m.M
aR=m.ExcPending
if aR==0{c=65535
goto b
}
a:return 0
n: *_i64(a,uint32(i)+8)=0
aU=Fn37745(m,0,1000,i+8)
a=m.M
aH= *_i64(a,uint32(i)+8)
aI=1000000000
aJ=base.I64_div_u_s(aH,aI)
*_i64(a,uint32(y))=aJ
aV=base.I32_div_u_s(base.I32_wrap_i64(aH-aJ*aI),int32(1000))
*_i64(a,uint32(y)+8)=base.I64_extend_i32_u(aV)
goto o
h:cL= *(*int32)(unsafe.Add(a,_consts[40]))
cM=Fn11970(m,cL,aG,0)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
c=65535
goto b
q:cI= *(*int32)(unsafe.Add(a,_consts[40]))
cJ=Fn11970(m,cI,8476623,0)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
c=65535
goto b
r:a9= *(*int32)(unsafe.Add(a,_consts[40]))
ba=Fn11970(m,a9,8656616,0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
c=65535
goto b
s:bd=int32(*_u16(a,uint32(l0)+uint32(_consts[39])))
v=0
X=bd
goto g
t:bg= *(*int32)(unsafe.Add(a,_consts[40]))
bh=Fn11970(m,bg,8855503,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
c=65535
goto b
v:b9=int32(*_u16(a,uint32(l0)+uint32(_consts[41])))
*_i32(a,uint32(b)+68)=b9
*_i32(a,uint32(b)+64)=d
ca=Fn11088(m,b+1104,1024,8444626,b- -64)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(l0)+uint32(_consts[42]))
ay=Fn13251(m,cc,b+1104,ca)
a=m.M
if ay!=0{goto C
}
ce=int32(*_u16(a,uint32(l0)+uint32(_consts[41])))
cf= *_i32(a,uint32(l0)+uint32(_consts[43]))
cg=int32(*_u16(a,uint32(l0)+uint32(_consts[44])))
h=Fn11439(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
o=0
*_i32(a,uint32(h)+40)=o
*_u16(a,uint32(h)+36)=uint16(o)
*_u16(a,uint32(h)+4)=uint16(cg)
p=h+8
*_u8(a,uint32(p)+20)=uint8(o)
*_i32(a,uint32(p)+16)=o
*_i32(a,uint32(p)+12)=4
*_i32(a,uint32(p)+8)=o
*_i64(a,uint32(p))=0
S= *_i32(a,uint32(l0))
c0= *_f64(a,uint32(S)+24)
c1= *_f64(a,uint32(S)+32)
ci=int32(*_u8(a,uint32(S)+92))
T=Fn6589(m,d,cf,ce,c0,c1,ci,0,0)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
*_i32(a,uint32(h))=T
U= *_i32(a,uint32(l0))
ck= *_i32(a,uint32(U)+4)
*_i32(a,uint32(T)+4)=ck
cl= *_i32(a,uint32(U)+16)
cm= *_i32(a,uint32(U)+20)
Fn6479(m,T,cl,cm)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
az=h
D:aA= *_i32(a,uint32(az))
*_i32(a,uint32(l0)+uint32(_consts[37]))=aA
if aA!=0{goto f
}
co= *(*int32)(unsafe.Add(a,_consts[40]))
cp=Fn11970(m,co,8722989,0)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
c=65535
goto b
u:bk=int32(*_u16(a,uint32(l0)+uint32(_consts[44])))
ab= *_i32(a,uint32(r+bk<<2))
if ab!=0{goto E
}
bP=int32(*_u16(a,uint32(l0)+uint32(_consts[41])))
*_i32(a,uint32(b)+16)=d
*_i32(a,uint32(b)+20)=bP
bQ=Fn11088(m,b+1104,1024,9094969,b+16)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(l0)+uint32(_consts[42]))
av=Fn13251(m,bS,b+1104,bQ)
a=m.M
if av!=0{goto F
}
bU=int32(*_u16(a,uint32(l0)+uint32(_consts[41])))
bV= *_i32(a,uint32(l0)+uint32(_consts[43]))
bW=int32(*_u16(a,uint32(l0)+uint32(_consts[44])))
f=Fn11439(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
l=0
*_i32(a,uint32(f)+40)=l
*_u16(a,uint32(f)+36)=uint16(l)
*_u16(a,uint32(f)+4)=uint16(bW)
n=f+8
*_u8(a,uint32(n)+20)=uint8(l)
*_i32(a,uint32(n)+16)=l
*_i32(a,uint32(n)+12)=4
*_i32(a,uint32(n)+8)=l
*_i64(a,uint32(n))=0
P= *_i32(a,uint32(l0))
cY= *_f64(a,uint32(P)+24)
cZ= *_f64(a,uint32(P)+32)
bY=int32(*_u8(a,uint32(P)+92))
Q=Fn6589(m,d,bV,bU,cY,cZ,bY,0,0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(f))=Q
R= *_i32(a,uint32(l0))
b0= *_i32(a,uint32(R)+4)
*_i32(a,uint32(Q)+4)=b0
b1= *_i32(a,uint32(R)+16)
b2= *_i32(a,uint32(R)+20)
Fn6479(m,Q,b1,b2)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
g=f
d:b4=0
*_u16(a,uint32(g)+36)=uint16(b4)
aw=int32(*_u16(a,uint32(l0)+uint32(_consts[44])))
*_u16(a,uint32(g)+4)=uint16(aw)
*_i32(a,uint32(r+aw<<2))=g
i:b5= *_i32(a,uint32(x))
ax= *_i32(a,uint32(b5))
*_i32(a,uint32(l0)+uint32(_consts[37]))=ax
if ax!=0{goto f
}
b6= *(*int32)(unsafe.Add(a,_consts[40]))
b7=Fn11970(m,b6,8723026,0)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
c=65535
goto b
E:ac= *_i32(a,uint32(ab))
bl= *_i32(a,uint32(ac)+12)
ad=int32(*_u16(a,uint32(l0)+uint32(_consts[41])))
if bl!=ad{goto j
}
ae= *_i32(a,uint32(ac)+8)
z= *_i32(a,uint32(ae)+16)
bm= *_i32(a,uint32(l0)+uint32(_consts[43]))
if z!=bm{goto j
}
A=0
if z==A{E=A
goto k
}
B=ae+20
C=d
af=z
G:ag=int32(*_u8(a,uint32(B)))
ah=int32(*_u8(a,uint32(C)))
if ag==ah{goto H
}
E=ag-ah
k:if E==0{goto i
}
j: *_i32(a,uint32(b)+48)=d
*_i32(a,uint32(b)+52)=ad
bn=Fn11088(m,b+1104,1024,9094969,b+48)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(l0)+uint32(_consts[42]))
aj=Fn13251(m,bp,b+1104,bn)
a=m.M
if aj!=0{goto I
}
ak=int32(*_u16(a,uint32(l0)+uint32(_consts[44])))
br= *_i32(a,uint32(r+ak<<2))
s= *_i32(a,uint32(br)+40)
if s==0{goto J
}
al= *_i32(a,uint32(s)+20)
if al!=0{goto K
}
L:bA=int32(*_u16(a,uint32(l0)+uint32(_consts[41])))
bB= *_i32(a,uint32(l0)+uint32(_consts[43]))
e=Fn11439(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
j=0
*_i32(a,uint32(e)+40)=j
*_u16(a,uint32(e)+36)=uint16(j)
*_u16(a,uint32(e)+4)=uint16(ak)
k=e+8
*_u8(a,uint32(k)+20)=uint8(j)
*_i32(a,uint32(k)+16)=j
*_i32(a,uint32(k)+12)=4
*_i32(a,uint32(k)+8)=j
*_i64(a,uint32(k))=0
L= *_i32(a,uint32(l0))
cW= *_f64(a,uint32(L)+24)
cX= *_f64(a,uint32(L)+32)
bD=int32(*_u8(a,uint32(L)+92))
N=Fn6589(m,d,bB,bA,cW,cX,bD,0,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(e))=N
O= *_i32(a,uint32(l0))
bF= *_i32(a,uint32(O)+4)
*_i32(a,uint32(N)+4)=bF
bG= *_i32(a,uint32(O)+16)
bH= *_i32(a,uint32(O)+20)
Fn6479(m,N,bG,bH)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=int32(*_u16(a,uint32(l0)+uint32(_consts[41])))
*_i32(a,uint32(b)+36)=bJ
*_i32(a,uint32(b)+32)=d
bK=Fn11088(m,b+80,1024,9094969,b+32)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *_i32(a,uint32(l0)+uint32(_consts[42]))
*_i32(a,uint32(b)+1112)=13
*_i32(a,uint32(b)+1104)=e
bN=Fn13293(m,bM,b+80,bK,b+1104)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
g=e
goto d
H:D=1
ai=af-D
if ai!=0{B=B+D
C=C+D
af=ai
goto G
}
E=A
goto k
I:bq= *_i32(a,uint32(aj))
g=bq
goto d
J:aG=9471915
goto h
K:bs= *_i32(a,uint32(s)+8)
bt= *_i32(a,uint32(s)+16)
t=bt
am=al
M:bu=int32(*_u8(a,uint32(t+8)))
if bu==0{goto c
}
an= *_i32(a,uint32(t))
if an==0{goto c
}
ao= *_i32(a,uint32(an))
bv= *_i32(a,uint32(ao)+12)
bw=int32(*_u16(a,uint32(l0)+uint32(_consts[41])))
if bv!=bw{goto c
}
ap= *_i32(a,uint32(ao)+8)
F= *_i32(a,uint32(ap)+16)
bx= *_i32(a,uint32(l0)+uint32(_consts[43]))
if F!=bx{goto c
}
G=0
if F==G{K=G
goto l
}
H=ap+20
I=d
aq=F
N:ar=int32(*_u8(a,uint32(H)))
as=int32(*_u8(a,uint32(I)))
if ar==as{goto O
}
K=ar-as
l:if K!=0{goto c
}
by=Fn6971(m,l0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by!= -1{goto i
}
aG=8654777
goto h
c:au=am-1
if au!=0{t=t+(32-bs<<2&16)
am=au
goto M
}
goto L
O:J=1
at=aq-J
if at!=0{H=H+J
I=I+J
aq=at
goto N
}
K=G
goto l
F:bT= *_i32(a,uint32(av))
g=bT
goto d
C:cd= *_i32(a,uint32(ay))
az=cd
goto D
w:u=0
goto z
x: *_i64(a,uint32(q)+8)=0
cs=Fn37745(m,0,1000,q+8)
a=m.M
aK= *_i64(a,uint32(q)+8)
aL=1000000000
aM=base.I64_div_u_s(aK,aL)
*_i64(a,uint32(V))=aM
ct=base.I32_div_u_s(base.I32_wrap_i64(aK-aM*aL),int32(1000))
*_i64(a,uint32(V)+8)=base.I64_extend_i32_u(ct)
goto y
A:aB= *_i32(a,uint32(l0)+uint32(_consts[45]))
if aB!=0{goto P
}
Q:cw= *(*int32)(unsafe.Add(a,_consts[40]))
cx=Fn11970(m,cw,9541906,0)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
c=65535
goto b
P:cu=Fn13309(m,28089568,aB)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto Q
B:cz= *_i32(a,uint32(l0)+uint32(_consts[37]))
aC=1
cA=Fn6490(m,cz,aC,aC)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
aD= *_i32(a,uint32(l0)+uint32(_consts[45]))
if aD!=0{goto R
}
S:aE= *(*int32)(unsafe.Add(a,_consts[40]))
if v!=0{goto T
}
cG=Fn11970(m,aE,9601372,0)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
c=65535
goto b
R:cC=Fn13309(m,28089568,aD)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto S
T:cE=Fn11970(m,aE,9601317,0)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
c=65535
goto b
}
func Fn7729(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var B,bj,n,bk,bl,Z,aa,as,bm,bn,bo,at,bp,bq,br,bs int32
var bt,C,ab,bu,au,bv,bw,s,j,g,p,bx,av,by,bz,aw int32
var bA,ax,bB,ay,az,R,bC,aA,ac,S,bD,d,ad,h,i,D int32
var bE,bF,bG,bH,bI,E,bJ,bK,aB,bL,bM,ae,aC,bN,bO,af int32
var bP,bQ,bR,t,u,aD,aE,bS,bT,bU,bV,F,bW,G,bX,bY int32
var aF,bZ,b0,ag,aG,b1,b2,ah,b3,b4,b5,v,w,aH,aI,b6 int32
var b7,H,b8,I,b9,ca,aJ,cb,cc,ai,aK,cd,ce,aj,cf,cg int32
var ch,x,y,aL,aM,k,ci,cj,ck,aN,cl,cm,cn,co,cp,cq int32
var cr,aO,cs,ct,cu,cv,cw,cx,aP,cy,ak,aQ,cz,aR,aS,b int32
var J,aT,T,cA,cB,K,aU,aV,cC,U,L,o,cD,aW,aX,cE int32
var cF,aY,V,cG,aZ,a0,cH,a1,a2,cI,cJ,a3,cK,a4,cL,a5 int32
var a6,W,cM,a7,al,X,a8,cN,c,l,cO,N,cP,cQ,a9,cR int32
var cS,am,ba,cT,cU,an,cV,cW,cX,z,q,bb,cY,cZ,ao,c0 int32
var c1,c2,O,c3,c4,bc,c5,c6,ap,bd,c7,c8,aq,c9,da,db int32
var A,r,be,dc,dd,ar,P,de,df,dg,bf,dh,di,dj,dk,dl int32
var dm,dn,bg,bh,bi,e,f,do,dp,dq int32
var Y,dr,ds,dt,Q,du,dv int64
_,_,_,_,_=b6,cY,c0,dc,dp
B=0
bj=m.G0
n=bj-32
m.G0=n
if l1==B{goto o
}
bk= *_i32(a,uint32(l1)+20)
bl= *_i32(a,uint32(bk)+8)
if bl!=1{goto o
}
Z= *_i32(a,uint32(l1)+24)
aa= *_i32(a,uint32(Z)+28)
as= *_i32(a,uint32(Z)+4)
if as!=1{s=as
j=B
g=aa
goto j
}
bm= *_i32(a,uint32(Z)+24)
bn=Fn7534(m,l0,bm)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
at= *_i32(a,uint32(l1)+8)
if at!=0{au=at
goto p
}
bp= *_i32(a,uint32(l1)+16)
if bp!=0{goto B
}
s=1
j=B
g=aa
j:p= *_i32(a,uint32(l1)+16)
if p==0{e=j
f=g
goto b
}
bx= *_i32(a,uint32(p)+24)
switch bx{case 0:e=j
f=g
goto b
case 1:goto C
default:}
cy=int32(*_u8(a,uint32(l4)+8))
if cy!=7{e=j
f=g
goto b
}
ak= *_i32(a,uint32(l4))
aQ= *_i32(a,uint32(ak)+20)
if aQ==0{e=j
f=g
goto b
}
cz= *_i32(a,uint32(ak)+16)
aR=0
aS=aR
b=cz
J=aR
aT=aQ
T=B
D:cA=int32(*_u8(a,uint32(ak)+8))
if cA&4!=0{goto E
}
cB= *_i32(a,uint32(b)+24)
dt= *_i64(a,uint32(b)+16)
K=cB
aU=T
Q=dt
aV=b+32
F:cC=int32(*_u8(a,uint32(b)+8))
if cC!=0{goto G
}
bh=J
H:bi=aT-1
if bi!=0{aS=K
b=aV
J=bh
aT=bi
T=aU
goto D
}
e=j
f=g
b:if l5!=2{goto k
}
if f!=1{goto k
}
if e==0{goto k
}
do= *_i32(a,uint32(l0)+36)
dp=Fn15420(m,e,do,8941425,8856155)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
k:if l7!=0{goto I
}
J:m.G0=n+32
return f
l:if ad==1{goto K
}
H=8709009
if l4==0{goto L
}
b8=int32(*_u8(a,uint32(l4)+8))
if b8!=8{x=l4
y=H
goto e
}
I= *_i32(a,uint32(l4))
b9= *_i32(a,uint32(I)+16)
ca= *(*int32)(unsafe.Add(a,_consts[46]))
if b9!=ca{x=l4
y=H
goto e
}
aJ=I+32
cb=int32(*_u8(a,uint32(I)+40))
if cb==10{goto M
}
ai=aJ
N:aK=I+48
cd=int32(*_u8(a,uint32(I)+56))
if cd==10{goto O
}
aj=aK
P:cf=int32(*_u8(a,uint32(ai)+8))
if cf!=6{x=l4
y=H
goto e
}
cg=int32(*_u8(a,uint32(aj)+8))
if cg==0{x=l4
y=H
goto e
}
ch= *_i32(a,uint32(ai))
x=aj
y=ch+20
e:if d!=0{goto Q
}
R:aM=y
S:k=Fn7731(m,x,d,aM,i,l0)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if l1==0{goto q
}
cj= *_i32(a,uint32(l1)+20)
ck= *_i32(a,uint32(cj)+8)
if ck!=1{goto q
}
if d==0{e=h
f=i
goto b
}
aN= *_i32(a,uint32(d)+4)
if aN==0{e=h
f=i
goto b
}
cl= *_i32(a,uint32(aN)+12)
cm=Fn7534(m,k,cl)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co= *_i32(a,uint32(d)+4)
cp= *_i32(a,uint32(co)+8)
Fn15424(m,k,cp)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if k==0{goto r
}
cr= *_i32(a,uint32(k)+4)
aO=1
if uint32(aO)<uint32(cr-aO){goto r
}
*_i32(a,uint32(k)+36)=cm
r:e=h
f=i
goto b
p:bv=Fn15393(m,l0,bn,au,0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
s=1
j=bv
g=aa
goto j
B:bu= *_i32(a,uint32(l1))
au=bu
goto p
o:if l6==0{goto T
}
bq=Fn7534(m,l0,l3)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs=Fn15393(m,l0,bq,l2,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
C=1
ab=bs
U:if l1!=0{s=C
j=ab
g=C
goto j
}
d=B
ad=C
h=ab
i=C
goto l
a:return 0
T:C=2
ab=0
goto U
C:Y=0
av=0
by=int32(*_u8(a,uint32(p)+8))
if by&4!=0{goto V
}
ax= *_i32(a,uint32(p)+16)
bB= *_i32(a,uint32(p)+12)
ay= *_i32(a,uint32(ax+(bB|base.I32_wrap_i64(Y))<<2))
if ay== -1{ac=av
goto m
}
az=ay
W:R=az+ax
ds= *_i64(a,uint32(R)+16)
if ds!=Y{goto s
}
bC= *_i32(a,uint32(R)+24)
if bC!=0{goto s
}
S=R
t:if S==0{goto X
}
bD= *_i32(a,uint32(S))
d=bD
ad=s
h=j
i=g
goto l
m:S=ac
goto t
V:dr=int64(*_u32(a,uint32(p)+20))
if uint64(Y)<uint64(dr){goto Y
}
Z:S=0
goto t
Y:bz= *_i32(a,uint32(p)+16)
aw=bz+base.I32_wrap_i64(Y)<<4
bA=int32(*_u8(a,uint32(aw)+8))
if bA!=0{ac=aw
goto m
}
goto Z
aa:ac=av
goto m
s:aA= *_i32(a,uint32(R)+12)
if aA!= -1{az=aA
goto W
}
goto aa
X:d=0
ad=s
h=j
i=g
goto l
K:if l5!=2{goto u
}
if l6==0{goto u
}
D=8709009
bE=Fn15353(m,l0,9107412,9107443)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG=Fn15393(m,h,bE,8496566,0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if l4==0{goto ab
}
bI=int32(*_u8(a,uint32(l4)+8))
if bI!=8{t=l4
u=D
goto f
}
E= *_i32(a,uint32(l4))
bJ= *_i32(a,uint32(E)+16)
bK= *(*int32)(unsafe.Add(a,_consts[46]))
if bJ!=bK{t=l4
u=D
goto f
}
aB=E+32
bL=int32(*_u8(a,uint32(E)+40))
if bL==10{goto ac
}
ae=aB
ad:aC=E+48
bN=int32(*_u8(a,uint32(E)+56))
if bN==10{goto ae
}
af=aC
af:bP=int32(*_u8(a,uint32(ae)+8))
if bP!=6{t=l4
u=D
goto f
}
bQ=int32(*_u8(a,uint32(af)+8))
if bQ==0{t=l4
u=D
goto f
}
bR= *_i32(a,uint32(ae))
t=af
u=bR+20
f:if d!=0{goto ag
}
ah:aE=u
ai:bS=Fn7731(m,t,d,aE,i,h)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *_i32(a,uint32(bS)+8)
Fn15427(m,bG,bU)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
e=h
f=i
goto b
u:F=8709009
if l4==0{goto aj
}
bW=int32(*_u8(a,uint32(l4)+8))
if bW!=8{v=l4
w=F
goto g
}
G= *_i32(a,uint32(l4))
bX= *_i32(a,uint32(G)+16)
bY= *(*int32)(unsafe.Add(a,_consts[46]))
if bX!=bY{v=l4
w=F
goto g
}
aF=G+32
bZ=int32(*_u8(a,uint32(G)+40))
if bZ==10{goto ak
}
ag=aF
al:aG=G+48
b1=int32(*_u8(a,uint32(G)+56))
if b1==10{goto am
}
ah=aG
an:b3=int32(*_u8(a,uint32(ag)+8))
if b3!=6{v=l4
w=F
goto g
}
b4=int32(*_u8(a,uint32(ah)+8))
if b4==0{v=l4
w=F
goto g
}
b5= *_i32(a,uint32(ag))
v=ah
w=b5+20
g:if d!=0{goto ao
}
ap:aI=w
aq:b6=Fn7731(m,v,d,aI,i,h)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
e=h
f=i
goto b
ab:t=0
u=D
goto f
ac:bM= *_i32(a,uint32(aB))
ae=bM+8
goto ad
ae:bO= *_i32(a,uint32(aC))
af=bO+8
goto af
ag:aD= *_i32(a,uint32(d)+12)
if aD!=0{aE=aD
goto ai
}
goto ah
aj:v=0
w=F
goto g
ak:b0= *_i32(a,uint32(aF))
ag=b0+8
goto al
am:b2= *_i32(a,uint32(aG))
ah=b2+8
goto an
ao:aH= *_i32(a,uint32(d)+12)
if aH!=0{aI=aH
goto aq
}
goto ap
L:x=0
y=H
goto e
M:cc= *_i32(a,uint32(aJ))
ai=cc+8
goto N
O:ce= *_i32(a,uint32(aK))
aj=ce+8
goto P
Q:aL= *_i32(a,uint32(d)+12)
if aL!=0{aM=aL
goto S
}
goto R
q:cs= *_i32(a,uint32(k)+8)
ct=Fn37990(m,cs,8709009)
a=m.M
if ct!=0{e=h
f=i
goto b
}
cu=Fn7534(m,k,l3)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
Fn15424(m,k,l2)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if k==0{goto v
}
cx= *_i32(a,uint32(k)+4)
aP=1
if uint32(aP)<uint32(cx-aP){goto v
}
*_i32(a,uint32(k)+36)=cu
v:e=h
f=i
goto b
E:K=aS
aU=T+1
Q=base.I64_extend_i32_u(T)
aV=b+16
goto F
G:U=K+20
L=0
if l1==L{c=L
goto d
}
o= *_i32(a,uint32(l1)+16)
if o==0{c=L
goto d
}
if K!=0{goto ar
}
a2=0
cI=int32(*_u8(a,uint32(o)+8))
if cI&4!=0{goto as
}
a4= *_i32(a,uint32(o)+16)
cL= *_i32(a,uint32(o)+12)
a5= *_i32(a,uint32(a4+(cL|base.I32_wrap_i64(Q))<<2))
if a5== -1{al=a2
goto n
}
a6=a5
at:W=a6+a4
dv= *_i64(a,uint32(W)+16)
if dv!=Q{goto w
}
cM= *_i32(a,uint32(W)+24)
if cM!=0{goto w
}
X=W
x:if X==0{c=L
goto d
}
a8=X
au:cN= *_i32(a,uint32(a8))
c=cN
d:if K!=0{goto av
}
l=0
aw:if base.B2i32(s!=1)==0{goto ax
}
if b==0{goto ay
}
c2=int32(*_u8(a,uint32(b)+8))
if c2!=8{A=b
r=l
goto h
}
O= *_i32(a,uint32(b))
c3= *_i32(a,uint32(O)+16)
c4= *(*int32)(unsafe.Add(a,_consts[46]))
if c3!=c4{A=b
r=l
goto h
}
bc=O+32
c5=int32(*_u8(a,uint32(O)+40))
if c5==10{goto az
}
ap=bc
aA:bd=O+48
c7=int32(*_u8(a,uint32(O)+56))
if c7==10{goto aB
}
aq=bd
aC:c9=int32(*_u8(a,uint32(ap)+8))
if c9!=6{A=b
r=l
goto h
}
da=int32(*_u8(a,uint32(aq)+8))
if da==0{A=b
r=l
goto h
}
db= *_i32(a,uint32(ap))
A=aq
r=db+20
h:if c!=0{goto aD
}
aE:if r!=0{ar=r
goto y
}
*_i32(a,uint32(n)+16)=J
dc=Fn11088(m,n+22,10,9091756,n+16)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
ar=n+22
y:P=Fn7731(m,A,c,ar,g,l0)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if l1==0{goto c
}
if c==0{goto c
}
df= *_i32(a,uint32(l1)+20)
dg= *_i32(a,uint32(df)+8)
if dg!=1{goto c
}
bf= *_i32(a,uint32(c)+4)
if bf==0{goto c
}
dh= *_i32(a,uint32(bf)+12)
di=Fn7534(m,P,dh)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk= *_i32(a,uint32(c)+4)
dl= *_i32(a,uint32(dk)+8)
Fn15424(m,P,dl)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if P==0{goto c
}
dn= *_i32(a,uint32(P)+4)
bg=1
if uint32(bg)<uint32(dn-bg){goto c
}
*_i32(a,uint32(P)+36)=di
c:bh=J+1
goto H
ar:cD=Fn37997(m,U)
a=m.M
aW=Fn13251(m,o,U,cD)
a=m.M
if aW!=0{a8=aW
goto au
}
aX= *_i32(a,uint32(o)+20)
if aX==0{c=L
goto d
}
cE= *_i32(a,uint32(o)+8)
cF= *_i32(a,uint32(o)+16)
aY=aX
V=cF
aF:cG=int32(*_u8(a,uint32(V+8)))
if cG==0{goto z
}
aZ= *_i32(a,uint32(V))
a0= *_i32(a,uint32(aZ)+12)
if a0==0{goto z
}
cH=Fn37990(m,U,a0)
a=m.M
if cH==0{c=aZ
goto d
}
z:a1=aY-1
if a1!=0{aY=a1
V=V+(32-cE<<2&16)
goto aF
}
c=0
goto d
n:X=al
goto x
as:du=int64(*_u32(a,uint32(o)+20))
if uint64(Q)<uint64(du){goto aG
}
aH:X=0
goto x
aG:cJ= *_i32(a,uint32(o)+16)
a3=cJ+base.I32_wrap_i64(Q)<<4
cK=int32(*_u8(a,uint32(a3)+8))
if cK!=0{al=a3
goto n
}
goto aH
aI:al=a2
goto n
w:a7= *_i32(a,uint32(W)+12)
if a7!= -1{a6=a7
goto at
}
goto aI
av:l=U
goto aw
ax:if b==0{goto aJ
}
cO=int32(*_u8(a,uint32(b)+8))
if cO!=8{z=b
q=l
goto i
}
N= *_i32(a,uint32(b))
cP= *_i32(a,uint32(N)+16)
cQ= *(*int32)(unsafe.Add(a,_consts[46]))
if cP!=cQ{z=b
q=l
goto i
}
a9=N+32
cR=int32(*_u8(a,uint32(N)+40))
if cR==10{goto aK
}
am=a9
aL:ba=N+48
cT=int32(*_u8(a,uint32(N)+56))
if cT==10{goto aM
}
an=ba
aN:cV=int32(*_u8(a,uint32(am)+8))
if cV!=6{z=b
q=l
goto i
}
cW=int32(*_u8(a,uint32(an)+8))
if cW==0{z=b
q=l
goto i
}
cX= *_i32(a,uint32(am))
z=an
q=cX+20
i:if c!=0{goto aO
}
aP:if q!=0{ao=q
goto A
}
*_i32(a,uint32(n))=J
cY=Fn11088(m,n+22,10,9091756,n)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
ao=n+22
A:c0=Fn7731(m,z,c,ao,g,j)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto c
aJ:z=0
q=l
goto i
aK:cS= *_i32(a,uint32(a9))
am=cS+8
goto aL
aM:cU= *_i32(a,uint32(ba))
an=cU+8
goto aN
aO:bb= *_i32(a,uint32(c)+12)
if bb!=0{ao=bb
goto A
}
goto aP
ay:A=0
r=l
goto h
az:c6= *_i32(a,uint32(bc))
ap=c6+8
goto aA
aB:c8= *_i32(a,uint32(bd))
aq=c8+8
goto aC
aD:be= *_i32(a,uint32(c)+12)
if be!=0{ar=be
goto y
}
goto aE
I: *_i32(a,uint32(l7))=e
goto J
}
func Fn14422(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var bf,b,bg,n,e,c,d,bh,ap,r,C,bi,D,aq,E,bj int32
var bk,f,bl,ar,F,bm,bn,bo,as,at,G,bp,bq,br,bs,s int32
var t,au,u,bt,bu,v,H,bv,I,av,J,bw,bx,g,by,aw int32
var K,bz,bA,bB,ax,ay,bC,az,L,bD,bE,N,O,bF,o,h int32
var aA,aB,aC,aD,aE,aF,aG,w,P,p,i,aH,Q,R,S,aI int32
var aJ,T,aK,x,U,V,aL,W,aM,y,X,Y,Z,aN,aa,aO int32
var z,aP,bG,bH,A,ab,bI,ac,aQ,ad,bJ,bK,j,bL,aR,ae int32
var bM,bN,bO,aS,aT,aU,bP,af,k,ag,aV,bQ,aW,bR,ah,aX int32
var bS,aY,bT,ai,aZ,bU,a0,bV,aj,a1,bW,a2,bX,ak,bY,bZ int32
var a3,a4,a5,b0,b1,b2,b3,B,al,b4,am,a6,an,b5,b6,l int32
var b7,a7,ao,b8,b9,ca,a8,a9,ba,cb,cc,cd,q,bb,ce,cf int32
var bc,bd int32
var be,cg,ch,ci,cj int64
bf=m.G0
b=bf-16
m.G0=b
if l2!=0{goto l
}
n=0
m: *_i64(a,uint32(b)+8)=0
e=Fn38022(m,16)
a=m.M
*_i32(a,uint32(b)+4)=e
if e!=0{goto n
}
*_i32(a,uint32(l0))=1
a:bc= *_i32(a,uint32(b)+4)
if bc!=0{goto o
}
p:bd=0
q:m.G0=b+16
return bd
l:bg=Fn37997(m,l2)
a=m.M
n=bg
goto m
b: *_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=q
if l1!=0{goto r
}
bb=8862216
s: *_i32(a,uint32(l0)+28)=bb
ci= *_i64(a,uint32(l3))
*_i64(a,uint32(l0)+32)=ci
ce= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(l0)+40)=ce
cj= *_i64(a,uint32(s))
*_i64(a,uint32(l0)+16)=cj
cf= *_i32(a,uint32(s)+8)
*_i32(a,uint32(l0)+24)=cf
goto a
t: *_i32(a,uint32(l0))=1
goto a
n:be=0
*_i64(a,uint32(e)+8)=be
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b)+8)=e+16
*_i64(a,uint32(e))=be
c=b+8
d=b+12
u:bh= *_i32(a,uint32(b)+8)
ap= *_i32(a,uint32(b)+4)
if uint32(n)<uint32(bh-ap){goto v
}
r=b+4
C=1
bi= *_i32(a,uint32(c))
D= *_i32(a,uint32(r))
aq=(bi-D)<<(uint(C)%32)
if uint32(aq)<=uint32(C){goto w
}
E=aq
x:if D!=0{goto y
}
bk=Fn38022(m,E)
a=m.M
f=bk
z:if f==0{goto A
}
bl= *_i32(a,uint32(c))
ar= *_i32(a,uint32(r))
F=bl-ar
if F!=0{goto B
}
C:bm= *_i32(a,uint32(d))
*_i32(a,uint32(d))=f+(bm-ar)
bn= *_i32(a,uint32(c))
bo= *_i32(a,uint32(r))
as=1
*_i32(a,uint32(c))=f+(bn-bo)<<(uint(as)%32)
*_i32(a,uint32(r))=f
at=as
D:if at!=0{goto u
}
*_i32(a,uint32(l0))=1
goto a
v:if 2<=uint32(n){goto E
}
F:bq= *_i32(a,uint32(l0)+84)
if bq==0{goto G
}
H:s=l0+112
t=n
i:au= *_i32(a,uint32(l0)+76)
u=int32(*_u8(a,uint32(au)))
if uint32((u-48)&255)<10{goto d
}
if uint32((u&223-65)&255)<26{goto d
}
switch u-33{case 0,3,5,6,7,8,9,10,11,12,13,14,25,26,28,30,31,58,60,62,93:goto d
default:case 4:goto I
}
if t==0{goto J
}
cd= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l4))=cd
bd=1
goto q
w:E=C
goto x
y:bj=Fn38025(m,D,E)
a=m.M
f=bj
goto z
A:at=0
goto D
B:base.MemoryFill(m,f+F,int32(0),F)
goto C
E:G=n-1
if G!=0{goto K
}
L:bp= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=bp+G
goto F
K:base.MemoryCopy(m,ap,l2+1,G)
goto L
G:br=Fn14412(m,l0,1)
a=m.M
bs=m.ExcPending
if bs!=0{goto e
}
if br==0{goto a
}
goto H
e:return 0
j:a5=t+1
if a4!=0{t=a5
goto i
}
b0=Fn14412(m,l0,1)
a=m.M
b1=m.ExcPending
if b1!=0{goto e
}
if b0!=0{t=a5
goto i
}
goto a
d:bG= *_i32(a,uint32(b)+8)
bH= *_i32(a,uint32(b)+12)
if uint32(bG)<=uint32(bH+5){goto M
}
af=u
k=au
N:if base.I32_extend8_s(af)<0{goto O
}
aj=k
P:a1=1
*_i32(a,uint32(l0)+76)=aj+a1
bW=int32(*_u8(a,uint32(aj)))
a2= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=a2+a1
*_u8(a,uint32(a2))=uint8(bW)
Q:bX= *_i32(a,uint32(l0)+112)
ak=1
*_i32(a,uint32(l0)+112)=bX+ak
bY= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=bY+ak
bZ= *_i32(a,uint32(l0)+84)
a3=bZ-ak
*_i32(a,uint32(l0)+84)=a3
a4=a3
goto j
I:bt= *_i32(a,uint32(b)+8)
bu= *_i32(a,uint32(b)+12)
if uint32(bu+5)<uint32(bt){goto R
}
v=b+4
H=1
bv= *_i32(a,uint32(c))
I= *_i32(a,uint32(v))
av=(bv-I)<<(uint(H)%32)
if uint32(av)<=uint32(H){goto S
}
J=av
T:if I!=0{goto U
}
bx=Fn38022(m,J)
a=m.M
g=bx
V:if g==0{goto W
}
by= *_i32(a,uint32(c))
aw= *_i32(a,uint32(v))
K=by-aw
if K!=0{goto X
}
Y:bz= *_i32(a,uint32(d))
*_i32(a,uint32(d))=g+(bz-aw)
bA= *_i32(a,uint32(c))
bB= *_i32(a,uint32(v))
ax=1
*_i32(a,uint32(c))=g+(bA-bB)<<(uint(ax)%32)
*_i32(a,uint32(v))=g
ay=ax
Z:if ay==0{*_i32(a,uint32(l0))=1
goto a
}
R:bC= *_i32(a,uint32(l0)+84)
az=bC
L=0
aa:if uint32(az)<=2{goto ab
}
ac:N=8505886
O= *_i32(a,uint32(l0)+76)
bF=int32(*_u8(a,uint32(O)))
if bF!=37{q=N
goto b
}
o=int32(*_u8(a,uint32(O)+1))
if uint32((o-48)&255)<10{goto k
}
switch o&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto k
default:q=N
goto b
}
S:J=H
goto T
U:bw=Fn38025(m,I,J)
a=m.M
g=bw
goto V
W:ay=0
goto Z
X:base.MemoryFill(m,g+K,int32(0),K)
goto Y
ad:a4=Z
goto j
ab:bD=Fn14412(m,l0,3)
a=m.M
bE=m.ExcPending
if bE!=0{goto e
}
if bD==0{goto a
}
goto ac
k:h=int32(*_u8(a,uint32(O)+2))
aA=h-48
if uint32(aA&255)<10{goto ae
}
switch h&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:q=N
goto b
}
ae:if 96<uint32(h&255){goto af
}
aB=aA
ag:if uint32((h-65)&255)<6{goto ah
}
aC=aB
ai:aD=o<<4
aE=aD-112
if 96<uint32(o&255){goto aj
}
aF=aD
ak:if uint32((o-65)&255)<6{goto al
}
aG=aF
am:w=base.I32_extend8_s(aC+aG)
if L==0{goto an
}
if w<= -65{p=L
goto c
}
q=8505917
goto b
af:aB=h-87
goto ag
ah:aC=h-55
goto ai
aj:aF=aE
goto ak
al:aG=aE
goto am
c:i=1
aH= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=aH+i
*_u8(a,uint32(aH))=uint8(w)
Q= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=Q+i
R= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=R+i
S= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=S-i
aI= *_i32(a,uint32(l0)+76)
aJ=int32(*_i8(a,uint32(aI)))
if 0<=aJ{x=i
goto f
}
T=aJ&255
if T&224==192{x=2
goto f
}
if T&240==224{x=3
goto f
}
if T&248==240{goto ao
}
aK=0
ap:x=aK
f:U=2
*_i32(a,uint32(l0)+120)=R+U
*_i32(a,uint32(l0)+112)=Q+U
V=x+aI
*_i32(a,uint32(l0)+76)=V
*_i32(a,uint32(l0)+84)=S-U
aL=int32(*_i8(a,uint32(V)))
if 0<=aL{y=i
goto g
}
W=aL&255
if W&224==192{goto aq
}
if W&240==224{goto ar
}
if W&248==240{goto as
}
aM=0
at:y=aM
g:X=3
*_i32(a,uint32(l0)+120)=R+X
*_i32(a,uint32(l0)+112)=Q+X
Y=V+y
*_i32(a,uint32(l0)+76)=Y
Z=S-X
*_i32(a,uint32(l0)+84)=Z
aN=int32(*_i8(a,uint32(Y)))
if 0<=aN{z=1
goto h
}
aa=aN&255
if aa&224==192{z=2
goto h
}
if aa&240==224{z=3
goto h
}
if aa&248==240{goto au
}
aO=0
av:z=aO
h: *_i32(a,uint32(l0)+76)=z+Y
aP=p-1
if aP!=0{az=Z
L=aP
goto aa
}
goto ad
aw:p=4
goto c
an:if 0<=w{goto ax
}
P=w&255
if P&224==192{goto ay
}
if P&240==224{goto az
}
if P&248==240{goto aw
}
q=8505986
goto b
ax:p=1
goto c
ay:p=2
goto c
az:p=3
goto c
ao:aK=4
goto ap
aq:y=2
goto g
ar:y=3
goto g
as:aM=4
goto at
au:aO=4
goto av
M:A=b+4
ab=1
bI= *_i32(a,uint32(c))
ac= *_i32(a,uint32(A))
aQ=(bI-ac)<<(uint(ab)%32)
if uint32(aQ)<=uint32(ab){goto aA
}
ad=aQ
aB:if ac!=0{goto aC
}
bK=Fn38022(m,ad)
a=m.M
j=bK
aD:if j==0{goto aE
}
bL= *_i32(a,uint32(c))
aR= *_i32(a,uint32(A))
ae=bL-aR
if ae!=0{goto aF
}
aG:bM= *_i32(a,uint32(d))
*_i32(a,uint32(d))=j+(bM-aR)
bN= *_i32(a,uint32(c))
bO= *_i32(a,uint32(A))
aS=1
*_i32(a,uint32(c))=j+(bN-bO)<<(uint(aS)%32)
*_i32(a,uint32(A))=j
aT=aS
aH:if aT==0{goto t
}
aU= *_i32(a,uint32(l0)+76)
bP=int32(*_u8(a,uint32(aU)))
af=bP
k=aU
goto N
aA:ad=ab
goto aB
aC:bJ=Fn38025(m,ac,ad)
a=m.M
j=bJ
goto aD
aE:aT=0
goto aH
aF:base.MemoryFill(m,j+ae,int32(0),ae)
goto aG
O:ag=af&255
if ag&224!=192{goto aI
}
ai=k
aJ:aZ=1
*_i32(a,uint32(l0)+76)=ai+aZ
bU=int32(*_u8(a,uint32(ai)))
a0= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=a0+aZ
*_u8(a,uint32(a0))=uint8(bU)
bV= *_i32(a,uint32(l0)+76)
aj=bV
goto P
aI:if ag&240!=224{goto aK
}
ah=k
aL:aX=1
*_i32(a,uint32(l0)+76)=ah+aX
bS=int32(*_u8(a,uint32(ah)))
aY= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=aY+aX
*_u8(a,uint32(aY))=uint8(bS)
bT= *_i32(a,uint32(l0)+76)
ai=bT
goto aJ
aK:if ag&248!=240{goto Q
}
aV=1
*_i32(a,uint32(l0)+76)=k+aV
bQ=int32(*_u8(a,uint32(k)))
aW= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=aW+aV
*_u8(a,uint32(aW))=uint8(bQ)
bR= *_i32(a,uint32(l0)+76)
ah=bR
goto aL
J:b2= *_i32(a,uint32(b)+8)
b3= *_i32(a,uint32(b)+12)
if uint32(b3+5)<uint32(b2){goto aM
}
B=b+4
al=1
b4= *_i32(a,uint32(c))
am= *_i32(a,uint32(B))
a6=(b4-am)<<(uint(al)%32)
if uint32(a6)<=uint32(al){goto aN
}
an=a6
aO:if am!=0{goto aP
}
b6=Fn38022(m,an)
a=m.M
l=b6
aQ:if l==0{goto aR
}
b7= *_i32(a,uint32(c))
a7= *_i32(a,uint32(B))
ao=b7-a7
if ao!=0{goto aS
}
aT:b8= *_i32(a,uint32(d))
*_i32(a,uint32(d))=l+(b8-a7)
b9= *_i32(a,uint32(c))
ca= *_i32(a,uint32(B))
a8=1
*_i32(a,uint32(c))=l+(b9-ca)<<(uint(a8)%32)
*_i32(a,uint32(B))=l
a9=a8
aU:if a9==0{*_i32(a,uint32(l0))=1
goto a
}
aM: *_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=9270863
if l1!=0{goto aV
}
ba=8862216
aW: *_i32(a,uint32(l0)+28)=ba
cg= *_i64(a,uint32(l3))
*_i64(a,uint32(l0)+32)=cg
cb= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(l0)+40)=cb
ch= *_i64(a,uint32(s))
*_i64(a,uint32(l0)+16)=ch
cc= *_i32(a,uint32(s)+8)
*_i32(a,uint32(l0)+24)=cc
goto a
aN:an=al
goto aO
aP:b5=Fn38025(m,am,an)
a=m.M
l=b5
goto aQ
aR:a9=0
goto aU
aS:base.MemoryFill(m,l+ao,int32(0),ao)
goto aT
aV:ba=8874911
goto aW
r:bb=8874911
goto s
o:Fn38023(m,bc)
a=m.M
goto p
}
func Fn14922(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var az,b6,H,g,c,b7,Y,b8,Z,aA,aB,aa,I,J,b9,K int32
var w,L,aC,aD,aE,aF,ab,aG,ca,aH,aI,ac,aJ,aK,cb,cc int32
var ad,ae,n,aL,aM,aN,aO,aP,aQ,af,cd,N,aR,aS,aT,O int32
var ag,ah,ce,cf,x,aU,aV,aW,ai,aX,cg,aY,aZ,aj,a0,a1 int32
var a2,ch,y,ci,ak,a3,d,al,a4,a5,e,h,cj,a6,b,i int32
var P,Q,ck,a7,R,am,cl,a8,cm,a9,cn,ba,co,bb,cp,bc int32
var cq,bd,be,bf,bg,bh,bi,bj,an,z,bk,bl,bm,ao,S,A int32
var bn,bo,bp,ap,bq,br,T,bs,bt,f,bu,aq,j,B,ar,bv int32
var cr,cs,bw,bx,U,by,as,bz,bA,bB,at,ct,cu,C,bC,V int32
var bD,bE,bF,o,bG,bH,bI,bJ,bK,D,p,cv,cw,bL,au,q int32
var cx,cy,bM,k,W,bN,bO,bP,bQ,bR,r,bS,bT,bU,bV,bW int32
var E,s,cz,cA,bX,av,t,cB,cC,bY,aw,bZ,u,F,cD,cE int32
var b0,v,ax,cF,cG,b1,l,G,b2,ay,b3 int32
var b4,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,X,b5 int64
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
*_i32(a,uint32(l0)+28)=c
cS= *_i64(a,uint32(l1))
y=base.I32_wrap_i64(int64(uint64(cS*-3523014627271114752^b4)>>(uint(base.I64_extend_i32_u(56-aa))%64)))
n:ci= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=ci+y
ak=3
a3=int32(uint32(y)>>(uint(ak)%32))&536870880
d=I+a3
al=int32(*_u8(a,uint32(d)))
a4=J+a3<<2
a5=0
e=16843009
h=y&255*e
cj= *_i32(a,uint32(d)+28)
a6=h^cj
b= -2139062144
i=2113665
P=24
Q=240
ck= *_i32(a,uint32(d)+24)
a7=ck^h
R=28
am=8
cl= *_i32(a,uint32(d)+20)
a8=cl^h
cm= *_i32(a,uint32(d)+16)
a9=cm^h
cn= *_i32(a,uint32(d)+12)
ba=cn^h
co= *_i32(a,uint32(d)+8)
bb=co^h
cp= *_i32(a,uint32(d)+4)
bc=cp^h
cq= *_i32(a,uint32(d))
bd=cq^h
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
ct= *_i32(a,uint32(at))
cu= *_i32(a,uint32(l1))
if ct!=cu{G=j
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
cv=int32(*_u16(a,uint32(D)))
cw=int32(*_u16(a,uint32(p)))
if cv!=cw{au=D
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
cd= *_i32(a,uint32(l0)+36)
cK= *_i64(a,uint32(l0)+80)
N=n
aR=af
Q:cL= *_i64(a,uint32(N+g))
cM=int64(uint64(cL*-3523014627271114752^cK)>>(uint(base.I64_extend_i32_u(56-cd))%64))
*_u32(a,uint32(K+N&7<<2))=uint32(cM)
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
ch= *_i32(a,uint32(a2))
cQ= *_i64(a,uint32(c+g)+8)
cR=int64(uint64(cQ*-3523014627271114752^b4)>>(uint(base.I64_extend_i32_u(56-aa))%64))
*_u32(a,uint32(a2))=uint32(cR)
y=ch
goto n
J:O=w
ag=I
ah=J
goto h
K:L=az
T:aC=w+L
aD=K+aC&7<<2
aE= *_i32(a,uint32(aD))
cH= *_i64(a,uint32(l0)+80)
cI= *_i64(a,uint32(L+(w+g+8)))
cJ=int64(uint64(cH^cI*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-aa))%64))
*_u32(a,uint32(aD))=uint32(cJ)
aF=int32(uint32(aE)>>3)&536870880
ab=I+aF
aG=31
ca=int32(*_u8(a,uint32(ab)))
aH=(ca-1)&aG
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
cb= *_i32(a,uint32(l0)+92)
cc= *_i32(a,uint32(l0)+40)
ad=cc
ae=cb
goto L
U:aI=0
goto V
M:aQ=aL
goto N
O:af=aQ
goto P
R:ce= *_i32(a,uint32(l0)+4)
cf= *_i32(a,uint32(l0)+36)
x=O
W:aU=K+x&7<<2
aV= *_i32(a,uint32(aU))
cN= *_i64(a,uint32(l0)+80)
cO= *_i64(a,uint32(x+(ce+8)))
cP=int64(uint64(cN^cO*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-cf))%64))
*_u32(a,uint32(aU))=uint32(cP)
aW=int32(uint32(aV)>>3)&536870880
ai=ag+aW
aX=31
cg=int32(*_u8(a,uint32(ai)))
aY=(cg-1)&aX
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
cD=int32(*_u16(a,uint32(F)))
cE=int32(*_u16(a,uint32(u)))
if cD!=cE{v=u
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
cr= *_i32(a,uint32(ar+j-bv))
cs= *_i32(a,uint32(l1+j-bv))
if cr!=cs{G=j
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
F:cx=int32(*_u8(a,uint32(au)))
cy=int32(*_u8(a,uint32(q)))
bM=q+base.B2i32(cx==cy)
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
cz=int32(*_u16(a,uint32(E)))
cA=int32(*_u16(a,uint32(s)))
if cz!=cA{av=E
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
al:cB=int32(*_u8(a,uint32(av)))
cC=int32(*_u8(a,uint32(t)))
bY=t+base.B2i32(cB==cC)
goto am
Z:cF=int32(*_u8(a,uint32(ax)))
cG=int32(*_u8(a,uint32(v)))
b1=v+base.B2i32(cF==cG)
goto aa
}
func Fn14925(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var az,b6,H,g,c,b7,Y,b8,Z,aA,aB,aa,I,J,b9,K int32
var w,L,aC,aD,aE,aF,ab,aG,ca,aH,aI,ac,aJ,aK,cb,cc int32
var ad,ae,n,aL,aM,aN,aO,aP,aQ,af,cd,N,aR,aS,aT,O int32
var ag,ah,ce,cf,x,aU,aV,aW,ai,aX,cg,aY,aZ,aj,a0,a1 int32
var a2,ch,y,ci,ak,a3,d,al,a4,a5,e,h,cj,a6,b,i int32
var P,Q,ck,a7,R,am,cl,a8,cm,a9,cn,ba,co,bb,cp,bc int32
var cq,bd,be,bf,bg,bh,bi,bj,an,z,bk,bl,bm,ao,S,A int32
var bn,bo,bp,ap,bq,br,T,bs,bt,f,bu,aq,j,B,ar,bv int32
var cr,cs,bw,bx,U,by,as,bz,bA,bB,at,ct,cu,C,bC,V int32
var bD,bE,bF,o,bG,bH,bI,bJ,bK,D,p,cv,cw,bL,au,q int32
var cx,cy,bM,k,W,bN,bO,bP,bQ,bR,r,bS,bT,bU,bV,bW int32
var E,s,cz,cA,bX,av,t,cB,cC,bY,aw,bZ,u,F,cD,cE int32
var b0,v,ax,cF,cG,b1,l,G,b2,ay,b3 int32
var b4,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,X,b5 int64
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
*_i32(a,uint32(l0)+28)=c
cS= *_i64(a,uint32(l1))
y=base.I32_wrap_i64(int64(uint64(cS*-3523014627193847808^b4)>>(uint(base.I64_extend_i32_u(56-aa))%64)))
n:ci= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=ci+y
ak=3
a3=int32(uint32(y)>>(uint(ak)%32))&536870880
d=I+a3
al=int32(*_u8(a,uint32(d)))
a4=J+a3<<2
a5=0
e=16843009
h=y&255*e
cj= *_i32(a,uint32(d)+28)
a6=h^cj
b= -2139062144
i=2113665
P=24
Q=240
ck= *_i32(a,uint32(d)+24)
a7=ck^h
R=28
am=8
cl= *_i32(a,uint32(d)+20)
a8=cl^h
cm= *_i32(a,uint32(d)+16)
a9=cm^h
cn= *_i32(a,uint32(d)+12)
ba=cn^h
co= *_i32(a,uint32(d)+8)
bb=co^h
cp= *_i32(a,uint32(d)+4)
bc=cp^h
cq= *_i32(a,uint32(d))
bd=cq^h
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
ct= *_i32(a,uint32(at))
cu= *_i32(a,uint32(l1))
if ct!=cu{G=j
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
cv=int32(*_u16(a,uint32(D)))
cw=int32(*_u16(a,uint32(p)))
if cv!=cw{au=D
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
cd= *_i32(a,uint32(l0)+36)
cK= *_i64(a,uint32(l0)+80)
N=n
aR=af
Q:cL= *_i64(a,uint32(N+g))
cM=int64(uint64(cL*-3523014627193847808^cK)>>(uint(base.I64_extend_i32_u(56-cd))%64))
*_u32(a,uint32(K+N&7<<2))=uint32(cM)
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
ch= *_i32(a,uint32(a2))
cQ= *_i64(a,uint32(c+g)+8)
cR=int64(uint64(cQ*-3523014627193847808^b4)>>(uint(base.I64_extend_i32_u(56-aa))%64))
*_u32(a,uint32(a2))=uint32(cR)
y=ch
goto n
J:O=w
ag=I
ah=J
goto h
K:L=az
T:aC=w+L
aD=K+aC&7<<2
aE= *_i32(a,uint32(aD))
cH= *_i64(a,uint32(l0)+80)
cI= *_i64(a,uint32(L+(w+g+8)))
cJ=int64(uint64(cH^cI*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-aa))%64))
*_u32(a,uint32(aD))=uint32(cJ)
aF=int32(uint32(aE)>>3)&536870880
ab=I+aF
aG=31
ca=int32(*_u8(a,uint32(ab)))
aH=(ca-1)&aG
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
cb= *_i32(a,uint32(l0)+92)
cc= *_i32(a,uint32(l0)+40)
ad=cc
ae=cb
goto L
U:aI=0
goto V
M:aQ=aL
goto N
O:af=aQ
goto P
R:ce= *_i32(a,uint32(l0)+4)
cf= *_i32(a,uint32(l0)+36)
x=O
W:aU=K+x&7<<2
aV= *_i32(a,uint32(aU))
cN= *_i64(a,uint32(l0)+80)
cO= *_i64(a,uint32(x+(ce+8)))
cP=int64(uint64(cN^cO*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-cf))%64))
*_u32(a,uint32(aU))=uint32(cP)
aW=int32(uint32(aV)>>3)&536870880
ai=ag+aW
aX=31
cg=int32(*_u8(a,uint32(ai)))
aY=(cg-1)&aX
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
cD=int32(*_u16(a,uint32(F)))
cE=int32(*_u16(a,uint32(u)))
if cD!=cE{v=u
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
cr= *_i32(a,uint32(ar+j-bv))
cs= *_i32(a,uint32(l1+j-bv))
if cr!=cs{G=j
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
F:cx=int32(*_u8(a,uint32(au)))
cy=int32(*_u8(a,uint32(q)))
bM=q+base.B2i32(cx==cy)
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
cz=int32(*_u16(a,uint32(E)))
cA=int32(*_u16(a,uint32(s)))
if cz!=cA{av=E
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
al:cB=int32(*_u8(a,uint32(av)))
cC=int32(*_u8(a,uint32(t)))
bY=t+base.B2i32(cB==cC)
goto am
Z:cF=int32(*_u8(a,uint32(ax)))
cG=int32(*_u8(a,uint32(v)))
b1=v+base.B2i32(cF==cG)
goto aa
}
func Fn14962(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var aO,di,ag,ah,aP,N,aQ,dj,br,bs,O,b,dk,dl,dm,bt int32
var bu,bv,dn,p,P,do,aR,dp,bw,bx,dq,Q,R,aS,ai,aj int32
var by,aT,i,dr,ds,bz,bA,bB,bC,bD,bE,c,t,g,j,dt int32
var du,S,aU,bF,dv,dw,bG,bH,bI,bJ,ak,bK,aV,bL,bM,bN int32
var dx,aW,dy,T,bO,al,bP,bQ,bR,u,bS,bT,bU,bV,bW,U int32
var v,dz,dA,bX,aX,w,dB,dC,bY,q,am,bZ,b0,b1,b2,b3 int32
var x,b4,b5,b6,b7,b8,V,y,dD,dE,b9,aY,z,dF,dG,ca int32
var aZ,cb,A,W,dH,dI,cc,B,a0,dJ,dK,cd,an,X,ce,a1 int32
var k,l,a2,a3,cf,cg,ao,a4,a5,ch,a6,ci,a7,a8,cj,ck int32
var cl,e,ap,Y,a9,aq,Z,ar,as,at,cm,C,cn,au,co,cp int32
var av,cq,ba,cr,cs,ct,aa,D,dL,dM,cu,bb,E,dN,dO,cv int32
var bc,f,cw,bd,cx,aw,be,ax,bf,dP,dQ,cy,cz,ay,az,cA int32
var cB,aA,cC,aB,aC,ab,bg,bh,cD,bi,cE,dR,dS,cF,cG,bj int32
var cH,dT,cI,aD,bk,r,aE,aF,bl,aG,aH,h,cJ,F,cK,aI int32
var cL,cM,cN,cO,G,cP,cQ,cR,cS,cT,ac,H,dU,dV,cU,bm int32
var I,dW,dX,cV,s,aJ,cW,cX,cY,cZ,c0,J,c1,c2,c3,c4 int32
var c5,ad,K,dY,dZ,c6,bn,L,d0,d1,c7,bo,c8,d,c9,bp int32
var aK,bq,ae,da,af,db,aL,aM,d2,dc,dd,de,df,dg,n,o int32
var aN,dh int32
_=d2
aO=0
di=m.G0
ag=di-16
m.G0=ag
ah= *_i32(a,uint32(l1)+4)
aP= *_i32(a,uint32(l1)+28)
if uint32(l3)<uint32(ah+aP){aN=aO
goto c
}
N=l3-ah
if uint32(N)<=uint32(aP){goto w
}
aQ=aP
x:dj=Fn14939(m,l1,aQ+ah,l4,N,4,0)
a=m.M
br=dj+aQ
if uint32(br)<uint32(N){aQ=br
goto x
}
bs= *_i32(a,uint32(l1)+4)
O=bs
b=l3-bs
y: *_i32(a,uint32(l1)+28)=N
dk= *_i32(a,uint32(l1)+92)
dl= *_i32(a,uint32(l3))
dm= *_i32(a,uint32(l1)+192)
bt=dk+int32(uint32(dl*-1640531535)>>(uint(32-dm)%32))<<2
bu= *_i32(a,uint32(bt))
bv= *_i32(a,uint32(l1)+100)
dn= *_i32(a,uint32(l1)+188)
p= *_i32(a,uint32(l1)+180)
P= *_i32(a,uint32(p)+16)
do= *_i32(a,uint32(p)+188)
aR= *_i32(a,uint32(l1)+16)
dp= *_i32(a,uint32(l1)+184)
bw=int32(1)<<(uint(dp)%32)
if uint32(bw)<uint32(b-aR){goto z
}
bx=aR
A:dq= *_i32(a,uint32(l1)+24)
if dq!=0{goto B
}
Q=bx
C:R= *_i32(a,uint32(p))
aS= *_i32(a,uint32(p)+4)
ai=R-aS
aj=Q-ai
by=l7-1
aT= *_i32(a,uint32(l1)+12)
i=O+aT
dr= *_i32(a,uint32(l1)+196)
ds= *_i32(a,uint32(p)+192)
if 4294967292<uint32(l6){goto D
}
bz=4095
bA= *_i32(a,uint32(l1)+204)
if uint32(bz)<=uint32(bA){goto E
}
bB=bA
F:bC=l3+8
bD=1
bE=l4-3
c=l3+4
t=l6
g=aO
j=by
G:if t==3{goto H
}
du= *_i32(a,uint32(l5+t<<2))
S=du
I:aU=b-S
bF=S-1
if uint32(bF)<uint32(b-aT){goto J
}
if uint32(b-(P+aj))<=uint32(bF){k=g
l=j
goto b
}
if 4294967292<uint32(aU-aT){k=g
l=j
goto b
}
dx= *_i32(a,uint32(l3))
aW=aU+(aS-aj)
dy= *_i32(a,uint32(aW))
if dx!=dy{k=g
l=j
goto b
}
T=aW+4
bO=c+(R-T)
if uint32(bO)<uint32(l4){goto K
}
al=l4
L:bP=al-3
if uint32(c)<uint32(bP){goto M
}
U=T
v=c
N:if uint32(al-1)<=uint32(v){aX=U
w=v
goto h
}
dz=int32(*_u16(a,uint32(U)))
dA=int32(*_u16(a,uint32(v)))
if dz!=dA{aX=U
w=v
goto h
}
bX=2
aX=U+bX
w=v+bX
h:if uint32(w)<uint32(al){goto O
}
bY=w
P:q=bY-c
i:if R==q+T{goto Q
}
cb=q
R:an=cb
d:X=an+4
if uint32(X)<=uint32(j){k=g
l=j
goto b
}
ce=l0+g<<3
*_i32(a,uint32(ce)+4)=X
*_i32(a,uint32(ce))=t+(bD-l6)
a1=g+1
if uint32(bB)<uint32(X){aN=a1
goto c
}
if X+l3==l4{aN=a1
goto c
}
k=a1
l=X
b:if t!=l6+2{t=t+1
g=k
j=l
goto G
}
a2=k
a3=l
S:cf=b+9
cg= -1
ao=1
a4=int32(int64(cg<<(uint(dn-ao)%32))^int64(cg))
a5=bv+b&a4<<3
ch=ao<<(uint(dr)%32)
*_i32(a,uint32(bt))=b
if uint32(Q)<=uint32(ao){goto T
}
a6=Q
U:if uint32(bu)<uint32(a6){goto V
}
ci=b-a4
if uint32(ci)<=uint32(b){goto W
}
a7=0
X:a8=4
cj=3
ck=l4-cj
cl=0
e=bu
ap=a2
Y=a5
a9=a3
aq=cf
Z=a5+a8
ar=cl
as=ch
at=cl
Y:cm=e+O
if uint32(ar)<uint32(at){goto Z
}
C=at
aa:cn=cm+C
au=l3+C
if uint32(ck)<=uint32(au){goto ab
}
co= *_i32(a,uint32(cn))
cp= *_i32(a,uint32(au))
if co==cp{goto ac
}
bc=int32(uint32(base.I32_ctz(co^cp))>>3)
j:f=bc+C
if uint32(a9)<uint32(f){goto ad
}
aw=ap
be=a9
ax=aq
ae:bf=bv+e&a4<<3
dP=int32(*_u8(a,uint32(f+cm)))
dQ=int32(*_u8(a,uint32(f+l3)))
if uint32(dP)<uint32(dQ){goto af
}
*_i32(a,uint32(Z))=e
if uint32(a7)<uint32(e){goto ag
}
aB=Y
aC=ag+12
ab=as
e:bg=0
*_i32(a,uint32(aC))=bg
*_i32(a,uint32(aB))=bg
if ab==bg{n=aw
o=ax
goto a
}
bh=aw
cD=be
bi=ax
cE=ab
ah:dR= *_i32(a,uint32(p)+92)
dS= *_i32(a,uint32(l3))
cF= *_i32(a,uint32(dR+int32(uint32(dS*-1640531535)>>(uint(32-ds)%32))<<2))
if uint32(cF)<=uint32(P){n=bh
o=bi
goto a
}
cG= -1
bj=int32(int64(cG<<(uint(do-1)%32))^int64(cG))
if uint32(bj)<uint32(ai-P){goto ai
}
cH=P
aj:dT= *_i32(a,uint32(p)+100)
cI=0
aD=cI
bk=cE-1
r=cF
aE=cI
aF=bh
bl=cD
aG=bi
ak:if uint32(aD)<uint32(aE){goto al
}
aH=aE
am:h=l3+aH
cJ=r+aS
F=cJ+aH
cK=h+(R-F)
if uint32(cK)<uint32(l4){goto an
}
aI=l4
ao:cL=aI-3
if uint32(h)<uint32(cL){goto ap
}
ac=F
H=h
aq:if uint32(aI-1)<=uint32(H){bm=ac
I=H
goto k
}
dU=int32(*_u16(a,uint32(ac)))
dV=int32(*_u16(a,uint32(H)))
if dU!=dV{bm=ac
I=H
goto k
}
cU=2
bm=ac+cU
I=H+cU
k:if uint32(I)<uint32(aI){goto ar
}
cV=I
as:s=cV-h
l:if R==s+F{goto at
}
c8=s
au:d=c8+aH
if uint32(bl)<uint32(d){goto av
}
ae=aF
da=bl
af=aG
aw:if uint32(r)<=uint32(cH){n=ae
o=af
goto a
}
if bk==0{n=ae
o=af
goto a
}
if uint32(d+r)<uint32(ai){goto ax
}
db=r+(O+aj)
ay:aL=int32(*_u8(a,uint32(db+d)))
aM=int32(*_u8(a,uint32(d+l3)))
d2=base.B2i32(uint32(aL)<uint32(aM))
if uint32(aL)<uint32(aM){goto az
}
dc=aD
aA:if uint32(aL)<uint32(aM){goto aB
}
dd=d
aC:if uint32(aL)<uint32(aM){goto aD
}
de=0
aE:df= *_i32(a,uint32(dT+bj&r<<3+de))
if uint32(P)<uint32(df){aD=dc
bk=bk-1
r=df
aE=dd
aF=ae
bl=da
aG=af
goto ak
}
n=ae
o=af
a: *_i32(a,uint32(l1)+28)=o-8
aN=n
c:m.G0=ag+16
return aN
w:O=ah
b=N
goto y
z:bx=b-bw
goto A
B:Q=aR
goto C
D:a2=aO
a3=by
goto S
E:bB=bz
goto F
H:dt= *_i32(a,uint32(l5))
S=dt-1
goto I
m:if uint32(l4-bD)<=uint32(A){B=A
a0=W
goto n
}
dH=int32(*_u16(a,uint32(W)))
dI=int32(*_u16(a,uint32(A)))
if dH!=dI{B=A
a0=W
goto n
}
cc=2
B=A+cc
a0=W+cc
n:if uint32(B)<uint32(l4){goto aF
}
cd=B
aG:an=cd-c
goto d
aH:an=int32(uint32(base.I32_ctz(bI^bJ))>>3)
goto d
J:if uint32(aU)<uint32(Q){k=g
l=j
goto b
}
dv= *_i32(a,uint32(l3))
dw= *_i32(a,uint32(l3-S))
if dv!=dw{k=g
l=j
goto b
}
bG=0-S
bH=c+bG
if uint32(bE)<=uint32(c){goto aI
}
bI= *_i32(a,uint32(bH))
bJ= *_i32(a,uint32(c))
if bI!=bJ{goto aH
}
ak=0
aJ:bK=ak+(bG+bC)
aV=ak+bC
if uint32(bE)<=uint32(aV){A=aV
W=bK
goto m
}
bL=ak+4
bM= *_i32(a,uint32(bK))
bN= *_i32(a,uint32(aV))
if bM==bN{ak=bL
goto aJ
}
an=int32(uint32(base.I32_ctz(bN^bM))>>3)+bL
goto d
aI:A=c
W=bH
goto m
aK:q=int32(uint32(base.I32_ctz(bQ^bR))>>3)
goto i
K:al=bO
goto L
M:bQ= *_i32(a,uint32(T))
bR= *_i32(a,uint32(c))
if bQ!=bR{goto aK
}
dh=8
u=0
aL:bS=u+(l3+dh)
if uint32(bP)<=uint32(bS){goto aM
}
bT=u+4
bU= *_i32(a,uint32(u+(aW+dh)))
bV= *_i32(a,uint32(bS))
if bU==bV{u=bT
goto aL
}
q=int32(uint32(base.I32_ctz(bV^bU))>>3)+bT
goto i
aM:bW=4
U=T+u+bW
v=c+u+bW
goto N
O:dB=int32(*_u8(a,uint32(aX)))
dC=int32(*_u8(a,uint32(w)))
bY=w+base.B2i32(dB==dC)
goto P
Q:am=c+q
bZ=l4-3
if uint32(bZ)<=uint32(am){goto aN
}
b0= *_i32(a,uint32(i))
b1= *_i32(a,uint32(am))
if b0!=b1{goto aO
}
b2=4
b3=c+q
x=0
aP:b4=b3+b2+x
if uint32(bZ)<=uint32(b4){goto aQ
}
b5=x+4
b6= *_i32(a,uint32(x+(i+b2)))
b7= *_i32(a,uint32(b4))
if b6==b7{x=b5
goto aP
}
aZ=int32(uint32(base.I32_ctz(b6^b7))>>3)+b5
o:cb=aZ+q
goto R
aO:aZ=int32(uint32(base.I32_ctz(b0^b1))>>3)
goto o
f:if uint32(z)<uint32(l4){goto aR
}
ca=z
aS:aZ=ca-am
goto o
p:if uint32(l4-1)<=uint32(y){aY=V
z=y
goto f
}
dD=int32(*_u16(a,uint32(V)))
dE=int32(*_u16(a,uint32(y)))
if dD!=dE{aY=V
z=y
goto f
}
b9=2
aY=V+b9
z=y+b9
goto f
aN:V=i
y=am
goto p
aQ:b8=4
V=i+x+b8
y=b3+x+b8
goto p
aR:dF=int32(*_u8(a,uint32(aY)))
dG=int32(*_u8(a,uint32(z)))
ca=z+base.B2i32(dF==dG)
goto aS
aF:dJ=int32(*_u8(a,uint32(a0)))
dK=int32(*_u8(a,uint32(B)))
cd=B+base.B2i32(dJ==dK)
goto aG
q:dg=0
*_i32(a,uint32(Z))=dg
*_i32(a,uint32(Y))=dg
n=cx
o=bd
goto a
T:a6=ao
goto U
V: *_i64(a,uint32(a5))=0
bh=a2
cD=a3
bi=cf
cE=ch
goto ah
W:a7=ci
goto X
Z:C=ar
goto aa
r:if uint32(l4-1)<=uint32(D){bb=aa
E=D
goto s
}
dL=int32(*_u16(a,uint32(aa)))
dM=int32(*_u16(a,uint32(D)))
if dL!=dM{bb=aa
E=D
goto s
}
cu=2
bb=aa+cu
E=D+cu
s:if uint32(E)<uint32(l4){goto aT
}
cv=E
aU:bc=cv-au
goto j
ab:aa=cn
D=au
goto r
ac:av=0
aV:cq=av+(O+a8+(e+C))
ba=av+(C+(l3+a8))
if uint32(ck)<=uint32(ba){aa=cq
D=ba
goto r
}
cr=av+4
cs= *_i32(a,uint32(cq))
ct= *_i32(a,uint32(ba))
if cs==ct{av=cr
goto aV
}
bc=int32(uint32(base.I32_ctz(cs^ct))>>3)+cr
goto j
aT:dN=int32(*_u8(a,uint32(bb)))
dO=int32(*_u8(a,uint32(E)))
cv=E+base.B2i32(dN==dO)
goto aU
ad:cw=l0+ap<<3
*_i32(a,uint32(cw)+4)=f
*_i32(a,uint32(cw))=b+cj-e
if uint32(aq-e)<uint32(f){goto aW
}
bd=aq
aX:cx=ap+1
if 4096<uint32(f){goto q
}
if f+l3==l4{goto q
}
aw=cx
be=f
ax=bd
goto ae
aW:bd=f+e
goto aX
t:aA=as-1
if aA==0{aB=ay
aC=az
ab=aA
goto e
}
cC= *_i32(a,uint32(cz))
if uint32(a6)<=uint32(cC){e=cC
ap=aw
Y=ay
a9=be
aq=ax
Z=az
ar=cA
as=aA
at=cB
goto Y
}
aB=ay
aC=az
ab=aA
goto e
aY:cy=bf+4
cz=cy
ay=cy
az=Z
cA=f
cB=at
goto t
af: *_i32(a,uint32(Y))=e
if uint32(a7)<uint32(e){goto aY
}
aB=ag+12
aC=Z
ab=as
goto e
ag:cz=bf
ay=Y
az=bf
cA=ar
cB=f
goto t
ai:cH=ai-bj
goto aj
al:aH=aD
goto am
aZ:s=int32(uint32(base.I32_ctz(cM^cN))>>3)
goto l
an:aI=cK
goto ao
ap:cM= *_i32(a,uint32(F))
cN= *_i32(a,uint32(h))
if cM!=cN{goto aZ
}
cO=4
G=0
a0:cP=G+(h+cO)
if uint32(cL)<=uint32(cP){goto a1
}
cQ=G+4
cR= *_i32(a,uint32(G+(F+cO)))
cS= *_i32(a,uint32(cP))
if cR==cS{G=cQ
goto a0
}
s=int32(uint32(base.I32_ctz(cS^cR))>>3)+cQ
goto l
a1:cT=4
ac=F+G+cT
H=h+G+cT
goto aq
ar:dW=int32(*_u8(a,uint32(bm)))
dX=int32(*_u8(a,uint32(I)))
cV=I+base.B2i32(dW==dX)
goto as
at:aJ=h+s
cW=l4-3
if uint32(cW)<=uint32(aJ){goto a2
}
cX= *_i32(a,uint32(i))
cY= *_i32(a,uint32(aJ))
if cX!=cY{goto a3
}
cZ=4
c0=h+s
J=0
a4:c1=c0+cZ+J
if uint32(cW)<=uint32(c1){goto a5
}
c2=J+4
c3= *_i32(a,uint32(J+(i+cZ)))
c4= *_i32(a,uint32(c1))
if c3==c4{J=c2
goto a4
}
bo=int32(uint32(base.I32_ctz(c3^c4))>>3)+c2
u:c8=bo+s
goto au
a3:bo=int32(uint32(base.I32_ctz(cX^cY))>>3)
goto u
g:if uint32(L)<uint32(l4){goto a6
}
c7=L
a7:bo=c7-aJ
goto u
v:if uint32(l4-1)<=uint32(K){bn=ad
L=K
goto g
}
dY=int32(*_u16(a,uint32(ad)))
dZ=int32(*_u16(a,uint32(K)))
if dY!=dZ{bn=ad
L=K
goto g
}
c6=2
bn=ad+c6
L=K+c6
goto g
a2:ad=i
K=aJ
goto v
a5:c5=4
ad=i+J+c5
K=c0+J+c5
goto v
a6:d0=int32(*_u8(a,uint32(bn)))
d1=int32(*_u8(a,uint32(L)))
c7=L+base.B2i32(d0==d1)
goto a7
av:c9=l0+aF<<3
*_i32(a,uint32(c9)+4)=d
bp=r+aj
*_i32(a,uint32(c9))=b+3-bp
if uint32(aG-bp)<uint32(d){goto a8
}
aK=aG
a9:bq=aF+1
if 4096<uint32(d){n=bq
o=aK
goto a
}
if d+l3==l4{n=bq
o=aK
goto a
}
ae=bq
da=d
af=aK
goto aw
a8:aK=d+bp
goto a9
ax:db=cJ
goto ay
az:dc=d
goto aA
aB:dd=aE
goto aC
aD:de=4
goto aE
}
func Fn14963(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var aO,dk,ag,ah,aP,N,aQ,dl,br,bs,O,b,dm,dn,bt,bu int32
var bv,do,p,P,dp,aR,dq,bw,bx,dr,Q,R,aS,ai,aj,by int32
var aT,i,ds,dt,bz,bA,bB,bC,bD,bE,bF,c,t,g,j,du int32
var dv,S,aU,bG,dw,dx,bH,bI,bJ,ak,bK,aV,bL,bM,bN,dy int32
var aW,dz,T,bO,al,bP,bQ,bR,u,bS,bT,bU,bV,bW,U,v int32
var dA,dB,bX,aX,w,dC,dD,bY,q,am,bZ,b0,b1,b2,b3,x int32
var b4,b5,b6,b7,b8,V,y,dE,dF,b9,aY,z,dG,dH,ca,aZ int32
var cb,A,W,dI,dJ,cc,B,a0,dK,dL,cd,an,X,ce,a1,k int32
var l,a2,a3,cf,cg,ao,a4,a5,ch,a6,ci,a7,a8,cj,ck,cl int32
var e,ap,Y,a9,aq,ar,Z,as,at,cm,C,cn,au,co,cp,av int32
var cq,ba,cr,cs,ct,aa,D,dM,dN,cu,bb,E,dO,dP,cv,bc int32
var f,cw,bd,cx,aw,be,ax,bf,dQ,dR,cy,cz,ay,cA,az,cB int32
var aA,cC,aB,aC,ab,bg,bh,cD,bi,cE,dS,cF,cG,bj,cH,dT int32
var cI,aD,bk,r,aE,aF,bl,aG,aH,h,cJ,F,cK,aI,cL,cM int32
var cN,cO,G,cP,cQ,cR,cS,cT,ac,H,dU,dV,cU,bm,I,dW int32
var dX,cV,s,aJ,cW,cX,cY,cZ,c0,J,c1,c2,c3,c4,c5,ad int32
var K,dY,dZ,c6,bn,L,d0,d1,c7,bo,c8,d,c9,bp,aK,bq int32
var ae,da,af,db,aL,aM,d2,dc,dd,de,df,dg,n,o,aN,dh int32
var di,dj int64
_=d2
aO=0
dk=m.G0
ag=dk-16
m.G0=ag
ah= *_i32(a,uint32(l1)+4)
aP= *_i32(a,uint32(l1)+28)
if uint32(l3)<uint32(ah+aP){aN=aO
goto c
}
N=l3-ah
if uint32(N)<=uint32(aP){goto w
}
aQ=aP
x:dl=Fn14939(m,l1,aQ+ah,l4,N,5,0)
a=m.M
br=dl+aQ
if uint32(br)<uint32(N){aQ=br
goto x
}
bs= *_i32(a,uint32(l1)+4)
O=bs
b=l3-bs
y: *_i32(a,uint32(l1)+28)=N
dm= *_i32(a,uint32(l1)+92)
di= *_i64(a,uint32(l3))
dj=di* -3523014627271114752
dn= *_i32(a,uint32(l1)+192)
bt=dm+base.I32_wrap_i64(int64(uint64(dj)>>(uint(base.I64_extend_i32_u(64-dn))%64)))<<2
bu= *_i32(a,uint32(bt))
bv= *_i32(a,uint32(l1)+100)
do= *_i32(a,uint32(l1)+188)
p= *_i32(a,uint32(l1)+180)
P= *_i32(a,uint32(p)+16)
dp= *_i32(a,uint32(p)+188)
aR= *_i32(a,uint32(l1)+16)
dq= *_i32(a,uint32(l1)+184)
bw=int32(1)<<(uint(dq)%32)
if uint32(bw)<uint32(b-aR){goto z
}
bx=aR
A:dr= *_i32(a,uint32(l1)+24)
if dr!=0{goto B
}
Q=bx
C:R= *_i32(a,uint32(p))
aS= *_i32(a,uint32(p)+4)
ai=R-aS
aj=Q-ai
by=l7-1
aT= *_i32(a,uint32(l1)+12)
i=O+aT
ds= *_i32(a,uint32(l1)+196)
dt= *_i32(a,uint32(p)+192)
if 4294967292<uint32(l6){goto D
}
bz=4095
bA= *_i32(a,uint32(l1)+204)
if uint32(bz)<=uint32(bA){goto E
}
bB=bA
F:bC=base.I32_wrap_i64(int64(uint64(di)>>32))
bD=l3+8
bE=1
bF=l4-3
c=l3+4
t=l6
g=aO
j=by
G:if t==3{goto H
}
dv= *_i32(a,uint32(l5+t<<2))
S=dv
I:aU=b-S
bG=S-1
if uint32(bG)<uint32(b-aT){goto J
}
if uint32(b-(P+aj))<=uint32(bG){k=g
l=j
goto b
}
if 4294967292<uint32(aU-aT){k=g
l=j
goto b
}
dy= *_i32(a,uint32(l3))
aW=aU+(aS-aj)
dz= *_i32(a,uint32(aW))
if dy!=dz{k=g
l=j
goto b
}
T=aW+4
bO=c+(R-T)
if uint32(bO)<uint32(l4){goto K
}
al=l4
L:bP=al-3
if uint32(c)<uint32(bP){goto M
}
U=T
v=c
N:if uint32(al-1)<=uint32(v){aX=U
w=v
goto h
}
dA=int32(*_u16(a,uint32(U)))
dB=int32(*_u16(a,uint32(v)))
if dA!=dB{aX=U
w=v
goto h
}
bX=2
aX=U+bX
w=v+bX
h:if uint32(w)<uint32(al){goto O
}
bY=w
P:q=bY-c
i:if R==q+T{goto Q
}
cb=q
R:an=cb
d:X=an+4
if uint32(X)<=uint32(j){k=g
l=j
goto b
}
ce=l0+g<<3
*_i32(a,uint32(ce)+4)=X
*_i32(a,uint32(ce))=t+(bE-l6)
a1=g+1
if uint32(bB)<uint32(X){aN=a1
goto c
}
if X+l3==l4{aN=a1
goto c
}
k=a1
l=X
b:if t!=l6+2{t=t+1
g=k
j=l
goto G
}
a2=k
a3=l
S:cf=b+9
cg= -1
ao=1
a4=int32(int64(cg<<(uint(do-ao)%32))^int64(cg))
a5=bv+b&a4<<3
ch=ao<<(uint(ds)%32)
*_i32(a,uint32(bt))=b
if uint32(Q)<=uint32(ao){goto T
}
a6=Q
U:if uint32(bu)<uint32(a6){goto V
}
ci=b-a4
if uint32(ci)<=uint32(b){goto W
}
a7=0
X:a8=4
cj=3
ck=l4-cj
cl=0
e=bu
ap=a2
Y=a5
a9=a3
aq=cl
ar=cf
Z=a5+a8
as=cl
at=ch
Y:cm=e+O
if uint32(as)<uint32(aq){goto Z
}
C=aq
aa:cn=cm+C
au=l3+C
if uint32(ck)<=uint32(au){goto ab
}
co= *_i32(a,uint32(cn))
cp= *_i32(a,uint32(au))
if co==cp{goto ac
}
bc=int32(uint32(base.I32_ctz(co^cp))>>3)
j:f=bc+C
if uint32(a9)<uint32(f){goto ad
}
aw=ap
be=a9
ax=ar
ae:bf=bv+e&a4<<3
dQ=int32(*_u8(a,uint32(f+cm)))
dR=int32(*_u8(a,uint32(f+l3)))
if uint32(dQ)<uint32(dR){goto af
}
*_i32(a,uint32(Z))=e
if uint32(a7)<uint32(e){goto ag
}
aB=Y
aC=ag+12
ab=at
e:bg=0
*_i32(a,uint32(aC))=bg
*_i32(a,uint32(aB))=bg
if ab==bg{n=aw
o=ax
goto a
}
bh=aw
cD=be
bi=ax
cE=ab
ah:dS= *_i32(a,uint32(p)+92)
cF= *_i32(a,uint32(dS+base.I32_wrap_i64(int64(uint64(dj)>>(uint(base.I64_extend_i32_u(64-dt))%64)))<<2))
if uint32(cF)<=uint32(P){n=bh
o=bi
goto a
}
cG= -1
bj=int32(int64(cG<<(uint(dp-1)%32))^int64(cG))
if uint32(bj)<uint32(ai-P){goto ai
}
cH=P
aj:dT= *_i32(a,uint32(p)+100)
cI=0
aD=cI
bk=cE-1
r=cF
aE=cI
aF=bh
bl=cD
aG=bi
ak:if uint32(aD)<uint32(aE){goto al
}
aH=aE
am:h=l3+aH
cJ=r+aS
F=cJ+aH
cK=h+(R-F)
if uint32(cK)<uint32(l4){goto an
}
aI=l4
ao:cL=aI-3
if uint32(h)<uint32(cL){goto ap
}
ac=F
H=h
aq:if uint32(aI-1)<=uint32(H){bm=ac
I=H
goto k
}
dU=int32(*_u16(a,uint32(ac)))
dV=int32(*_u16(a,uint32(H)))
if dU!=dV{bm=ac
I=H
goto k
}
cU=2
bm=ac+cU
I=H+cU
k:if uint32(I)<uint32(aI){goto ar
}
cV=I
as:s=cV-h
l:if R==s+F{goto at
}
c8=s
au:d=c8+aH
if uint32(bl)<uint32(d){goto av
}
ae=aF
da=bl
af=aG
aw:if uint32(r)<=uint32(cH){n=ae
o=af
goto a
}
if bk==0{n=ae
o=af
goto a
}
if uint32(d+r)<uint32(ai){goto ax
}
db=r+(O+aj)
ay:aL=int32(*_u8(a,uint32(db+d)))
aM=int32(*_u8(a,uint32(d+l3)))
d2=base.B2i32(uint32(aL)<uint32(aM))
if uint32(aL)<uint32(aM){goto az
}
dc=aD
aA:if uint32(aL)<uint32(aM){goto aB
}
dd=d
aC:if uint32(aL)<uint32(aM){goto aD
}
de=0
aE:df= *_i32(a,uint32(dT+bj&r<<3+de))
if uint32(P)<uint32(df){aD=dc
bk=bk-1
r=df
aE=dd
aF=ae
bl=da
aG=af
goto ak
}
n=ae
o=af
a: *_i32(a,uint32(l1)+28)=o-8
aN=n
c:m.G0=ag+16
return aN
w:O=ah
b=N
goto y
z:bx=b-bw
goto A
B:Q=aR
goto C
D:a2=aO
a3=by
goto S
E:bB=bz
goto F
H:du= *_i32(a,uint32(l5))
S=du-1
goto I
m:if uint32(l4-bE)<=uint32(A){B=A
a0=W
goto n
}
dI=int32(*_u16(a,uint32(W)))
dJ=int32(*_u16(a,uint32(A)))
if dI!=dJ{B=A
a0=W
goto n
}
cc=2
B=A+cc
a0=W+cc
n:if uint32(B)<uint32(l4){goto aF
}
cd=B
aG:an=cd-c
goto d
aH:an=int32(uint32(base.I32_ctz(bJ^bC))>>3)
goto d
J:if uint32(aU)<uint32(Q){k=g
l=j
goto b
}
dw= *_i32(a,uint32(l3))
dx= *_i32(a,uint32(l3-S))
if dw!=dx{k=g
l=j
goto b
}
bH=0-S
bI=c+bH
if uint32(bF)<=uint32(c){goto aI
}
bJ= *_i32(a,uint32(bI))
if bJ!=bC{goto aH
}
ak=0
aJ:bK=ak+(bH+bD)
aV=ak+bD
if uint32(bF)<=uint32(aV){A=aV
W=bK
goto m
}
bL=ak+4
bM= *_i32(a,uint32(bK))
bN= *_i32(a,uint32(aV))
if bM==bN{ak=bL
goto aJ
}
an=int32(uint32(base.I32_ctz(bN^bM))>>3)+bL
goto d
aI:A=c
W=bI
goto m
aK:q=int32(uint32(base.I32_ctz(bQ^bR))>>3)
goto i
K:al=bO
goto L
M:bQ= *_i32(a,uint32(T))
bR= *_i32(a,uint32(c))
if bQ!=bR{goto aK
}
dh=8
u=0
aL:bS=u+(l3+dh)
if uint32(bP)<=uint32(bS){goto aM
}
bT=u+4
bU= *_i32(a,uint32(u+(aW+dh)))
bV= *_i32(a,uint32(bS))
if bU==bV{u=bT
goto aL
}
q=int32(uint32(base.I32_ctz(bV^bU))>>3)+bT
goto i
aM:bW=4
U=T+u+bW
v=c+u+bW
goto N
O:dC=int32(*_u8(a,uint32(aX)))
dD=int32(*_u8(a,uint32(w)))
bY=w+base.B2i32(dC==dD)
goto P
Q:am=c+q
bZ=l4-3
if uint32(bZ)<=uint32(am){goto aN
}
b0= *_i32(a,uint32(i))
b1= *_i32(a,uint32(am))
if b0!=b1{goto aO
}
b2=4
b3=c+q
x=0
aP:b4=b3+b2+x
if uint32(bZ)<=uint32(b4){goto aQ
}
b5=x+4
b6= *_i32(a,uint32(x+(i+b2)))
b7= *_i32(a,uint32(b4))
if b6==b7{x=b5
goto aP
}
aZ=int32(uint32(base.I32_ctz(b6^b7))>>3)+b5
o:cb=aZ+q
goto R
aO:aZ=int32(uint32(base.I32_ctz(b0^b1))>>3)
goto o
f:if uint32(z)<uint32(l4){goto aR
}
ca=z
aS:aZ=ca-am
goto o
p:if uint32(l4-1)<=uint32(y){aY=V
z=y
goto f
}
dE=int32(*_u16(a,uint32(V)))
dF=int32(*_u16(a,uint32(y)))
if dE!=dF{aY=V
z=y
goto f
}
b9=2
aY=V+b9
z=y+b9
goto f
aN:V=i
y=am
goto p
aQ:b8=4
V=i+x+b8
y=b3+x+b8
goto p
aR:dG=int32(*_u8(a,uint32(aY)))
dH=int32(*_u8(a,uint32(z)))
ca=z+base.B2i32(dG==dH)
goto aS
aF:dK=int32(*_u8(a,uint32(a0)))
dL=int32(*_u8(a,uint32(B)))
cd=B+base.B2i32(dK==dL)
goto aG
q:dg=0
*_i32(a,uint32(Z))=dg
*_i32(a,uint32(Y))=dg
n=cx
o=bd
goto a
T:a6=ao
goto U
V: *_i64(a,uint32(a5))=0
bh=a2
cD=a3
bi=cf
cE=ch
goto ah
W:a7=ci
goto X
Z:C=as
goto aa
r:if uint32(l4-1)<=uint32(D){bb=aa
E=D
goto s
}
dM=int32(*_u16(a,uint32(aa)))
dN=int32(*_u16(a,uint32(D)))
if dM!=dN{bb=aa
E=D
goto s
}
cu=2
bb=aa+cu
E=D+cu
s:if uint32(E)<uint32(l4){goto aT
}
cv=E
aU:bc=cv-au
goto j
ab:aa=cn
D=au
goto r
ac:av=0
aV:cq=av+(O+a8+(e+C))
ba=av+(C+(l3+a8))
if uint32(ck)<=uint32(ba){aa=cq
D=ba
goto r
}
cr=av+4
cs= *_i32(a,uint32(cq))
ct= *_i32(a,uint32(ba))
if cs==ct{av=cr
goto aV
}
bc=int32(uint32(base.I32_ctz(cs^ct))>>3)+cr
goto j
aT:dO=int32(*_u8(a,uint32(bb)))
dP=int32(*_u8(a,uint32(E)))
cv=E+base.B2i32(dO==dP)
goto aU
ad:cw=l0+ap<<3
*_i32(a,uint32(cw)+4)=f
*_i32(a,uint32(cw))=b+cj-e
if uint32(ar-e)<uint32(f){goto aW
}
bd=ar
aX:cx=ap+1
if 4096<uint32(f){goto q
}
if f+l3==l4{goto q
}
aw=cx
be=f
ax=bd
goto ae
aW:bd=f+e
goto aX
t:aA=at-1
if aA==0{aB=ay
aC=az
ab=aA
goto e
}
cC= *_i32(a,uint32(cz))
if uint32(a6)<=uint32(cC){e=cC
ap=aw
Y=ay
a9=be
aq=cA
ar=ax
Z=az
as=cB
at=aA
goto Y
}
aB=ay
aC=az
ab=aA
goto e
aY:cy=bf+4
cz=cy
ay=cy
cA=aq
az=Z
cB=f
goto t
af: *_i32(a,uint32(Y))=e
if uint32(a7)<uint32(e){goto aY
}
aB=ag+12
aC=Z
ab=at
goto e
ag:cz=bf
ay=Y
cA=f
az=bf
cB=as
goto t
ai:cH=ai-bj
goto aj
al:aH=aD
goto am
aZ:s=int32(uint32(base.I32_ctz(cM^cN))>>3)
goto l
an:aI=cK
goto ao
ap:cM= *_i32(a,uint32(F))
cN= *_i32(a,uint32(h))
if cM!=cN{goto aZ
}
cO=4
G=0
a0:cP=G+(h+cO)
if uint32(cL)<=uint32(cP){goto a1
}
cQ=G+4
cR= *_i32(a,uint32(G+(F+cO)))
cS= *_i32(a,uint32(cP))
if cR==cS{G=cQ
goto a0
}
s=int32(uint32(base.I32_ctz(cS^cR))>>3)+cQ
goto l
a1:cT=4
ac=F+G+cT
H=h+G+cT
goto aq
ar:dW=int32(*_u8(a,uint32(bm)))
dX=int32(*_u8(a,uint32(I)))
cV=I+base.B2i32(dW==dX)
goto as
at:aJ=h+s
cW=l4-3
if uint32(cW)<=uint32(aJ){goto a2
}
cX= *_i32(a,uint32(i))
cY= *_i32(a,uint32(aJ))
if cX!=cY{goto a3
}
cZ=4
c0=h+s
J=0
a4:c1=c0+cZ+J
if uint32(cW)<=uint32(c1){goto a5
}
c2=J+4
c3= *_i32(a,uint32(J+(i+cZ)))
c4= *_i32(a,uint32(c1))
if c3==c4{J=c2
goto a4
}
bo=int32(uint32(base.I32_ctz(c3^c4))>>3)+c2
u:c8=bo+s
goto au
a3:bo=int32(uint32(base.I32_ctz(cX^cY))>>3)
goto u
g:if uint32(L)<uint32(l4){goto a6
}
c7=L
a7:bo=c7-aJ
goto u
v:if uint32(l4-1)<=uint32(K){bn=ad
L=K
goto g
}
dY=int32(*_u16(a,uint32(ad)))
dZ=int32(*_u16(a,uint32(K)))
if dY!=dZ{bn=ad
L=K
goto g
}
c6=2
bn=ad+c6
L=K+c6
goto g
a2:ad=i
K=aJ
goto v
a5:c5=4
ad=i+J+c5
K=c0+J+c5
goto v
a6:d0=int32(*_u8(a,uint32(bn)))
d1=int32(*_u8(a,uint32(L)))
c7=L+base.B2i32(d0==d1)
goto a7
av:c9=l0+aF<<3
*_i32(a,uint32(c9)+4)=d
bp=r+aj
*_i32(a,uint32(c9))=b+3-bp
if uint32(aG-bp)<uint32(d){goto a8
}
aK=aG
a9:bq=aF+1
if 4096<uint32(d){n=bq
o=aK
goto a
}
if d+l3==l4{n=bq
o=aK
goto a
}
ae=bq
da=d
af=aK
goto aw
a8:aK=d+bp
goto a9
ax:db=cJ
goto ay
az:dc=d
goto aA
aB:dd=aE
goto aC
aD:de=4
goto aE
}
func Fn14964(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var aO,dk,ag,ah,aP,N,aQ,dl,br,bs,O,b,dm,dn,bt,bu int32
var bv,do,p,P,dp,aR,dq,bw,bx,dr,Q,R,aS,ai,aj,by int32
var aT,i,ds,dt,bz,bA,bB,bC,bD,bE,bF,c,t,g,j,du int32
var dv,S,aU,bG,dw,dx,bH,bI,bJ,ak,bK,aV,bL,bM,bN,dy int32
var aW,dz,T,bO,al,bP,bQ,bR,u,bS,bT,bU,bV,bW,U,v int32
var dA,dB,bX,aX,w,dC,dD,bY,q,am,bZ,b0,b1,b2,b3,x int32
var b4,b5,b6,b7,b8,V,y,dE,dF,b9,aY,z,dG,dH,ca,aZ int32
var cb,A,W,dI,dJ,cc,B,a0,dK,dL,cd,an,X,ce,a1,k int32
var l,a2,a3,cf,cg,ao,a4,a5,ch,a6,ci,a7,a8,cj,ck,cl int32
var e,ap,Y,a9,aq,ar,Z,as,at,cm,C,cn,au,co,cp,av int32
var cq,ba,cr,cs,ct,aa,D,dM,dN,cu,bb,E,dO,dP,cv,bc int32
var f,cw,bd,cx,aw,be,ax,bf,dQ,dR,cy,cz,ay,cA,az,cB int32
var aA,cC,aB,aC,ab,bg,bh,cD,bi,cE,dS,cF,cG,bj,cH,dT int32
var cI,aD,bk,r,aE,aF,bl,aG,aH,h,cJ,F,cK,aI,cL,cM int32
var cN,cO,G,cP,cQ,cR,cS,cT,ac,H,dU,dV,cU,bm,I,dW int32
var dX,cV,s,aJ,cW,cX,cY,cZ,c0,J,c1,c2,c3,c4,c5,ad int32
var K,dY,dZ,c6,bn,L,d0,d1,c7,bo,c8,d,c9,bp,aK,bq int32
var ae,da,af,db,aL,aM,d2,dc,dd,de,df,dg,n,o,aN,dh int32
var di,dj int64
_=d2
aO=0
dk=m.G0
ag=dk-16
m.G0=ag
ah= *_i32(a,uint32(l1)+4)
aP= *_i32(a,uint32(l1)+28)
if uint32(l3)<uint32(ah+aP){aN=aO
goto c
}
N=l3-ah
if uint32(N)<=uint32(aP){goto w
}
aQ=aP
x:dl=Fn14939(m,l1,aQ+ah,l4,N,6,0)
a=m.M
br=dl+aQ
if uint32(br)<uint32(N){aQ=br
goto x
}
bs= *_i32(a,uint32(l1)+4)
O=bs
b=l3-bs
y: *_i32(a,uint32(l1)+28)=N
dm= *_i32(a,uint32(l1)+92)
di= *_i64(a,uint32(l3))
dj=di* -3523014627193847808
dn= *_i32(a,uint32(l1)+192)
bt=dm+base.I32_wrap_i64(int64(uint64(dj)>>(uint(base.I64_extend_i32_u(64-dn))%64)))<<2
bu= *_i32(a,uint32(bt))
bv= *_i32(a,uint32(l1)+100)
do= *_i32(a,uint32(l1)+188)
p= *_i32(a,uint32(l1)+180)
P= *_i32(a,uint32(p)+16)
dp= *_i32(a,uint32(p)+188)
aR= *_i32(a,uint32(l1)+16)
dq= *_i32(a,uint32(l1)+184)
bw=int32(1)<<(uint(dq)%32)
if uint32(bw)<uint32(b-aR){goto z
}
bx=aR
A:dr= *_i32(a,uint32(l1)+24)
if dr!=0{goto B
}
Q=bx
C:R= *_i32(a,uint32(p))
aS= *_i32(a,uint32(p)+4)
ai=R-aS
aj=Q-ai
by=l7-1
aT= *_i32(a,uint32(l1)+12)
i=O+aT
ds= *_i32(a,uint32(l1)+196)
dt= *_i32(a,uint32(p)+192)
if 4294967292<uint32(l6){goto D
}
bz=4095
bA= *_i32(a,uint32(l1)+204)
if uint32(bz)<=uint32(bA){goto E
}
bB=bA
F:bC=base.I32_wrap_i64(int64(uint64(di)>>32))
bD=l3+8
bE=1
bF=l4-3
c=l3+4
t=l6
g=aO
j=by
G:if t==3{goto H
}
dv= *_i32(a,uint32(l5+t<<2))
S=dv
I:aU=b-S
bG=S-1
if uint32(bG)<uint32(b-aT){goto J
}
if uint32(b-(P+aj))<=uint32(bG){k=g
l=j
goto b
}
if 4294967292<uint32(aU-aT){k=g
l=j
goto b
}
dy= *_i32(a,uint32(l3))
aW=aU+(aS-aj)
dz= *_i32(a,uint32(aW))
if dy!=dz{k=g
l=j
goto b
}
T=aW+4
bO=c+(R-T)
if uint32(bO)<uint32(l4){goto K
}
al=l4
L:bP=al-3
if uint32(c)<uint32(bP){goto M
}
U=T
v=c
N:if uint32(al-1)<=uint32(v){aX=U
w=v
goto h
}
dA=int32(*_u16(a,uint32(U)))
dB=int32(*_u16(a,uint32(v)))
if dA!=dB{aX=U
w=v
goto h
}
bX=2
aX=U+bX
w=v+bX
h:if uint32(w)<uint32(al){goto O
}
bY=w
P:q=bY-c
i:if R==q+T{goto Q
}
cb=q
R:an=cb
d:X=an+4
if uint32(X)<=uint32(j){k=g
l=j
goto b
}
ce=l0+g<<3
*_i32(a,uint32(ce)+4)=X
*_i32(a,uint32(ce))=t+(bE-l6)
a1=g+1
if uint32(bB)<uint32(X){aN=a1
goto c
}
if X+l3==l4{aN=a1
goto c
}
k=a1
l=X
b:if t!=l6+2{t=t+1
g=k
j=l
goto G
}
a2=k
a3=l
S:cf=b+9
cg= -1
ao=1
a4=int32(int64(cg<<(uint(do-ao)%32))^int64(cg))
a5=bv+b&a4<<3
ch=ao<<(uint(ds)%32)
*_i32(a,uint32(bt))=b
if uint32(Q)<=uint32(ao){goto T
}
a6=Q
U:if uint32(bu)<uint32(a6){goto V
}
ci=b-a4
if uint32(ci)<=uint32(b){goto W
}
a7=0
X:a8=4
cj=3
ck=l4-cj
cl=0
e=bu
ap=a2
Y=a5
a9=a3
aq=cl
ar=cf
Z=a5+a8
as=cl
at=ch
Y:cm=e+O
if uint32(as)<uint32(aq){goto Z
}
C=aq
aa:cn=cm+C
au=l3+C
if uint32(ck)<=uint32(au){goto ab
}
co= *_i32(a,uint32(cn))
cp= *_i32(a,uint32(au))
if co==cp{goto ac
}
bc=int32(uint32(base.I32_ctz(co^cp))>>3)
j:f=bc+C
if uint32(a9)<uint32(f){goto ad
}
aw=ap
be=a9
ax=ar
ae:bf=bv+e&a4<<3
dQ=int32(*_u8(a,uint32(f+cm)))
dR=int32(*_u8(a,uint32(f+l3)))
if uint32(dQ)<uint32(dR){goto af
}
*_i32(a,uint32(Z))=e
if uint32(a7)<uint32(e){goto ag
}
aB=Y
aC=ag+12
ab=at
e:bg=0
*_i32(a,uint32(aC))=bg
*_i32(a,uint32(aB))=bg
if ab==bg{n=aw
o=ax
goto a
}
bh=aw
cD=be
bi=ax
cE=ab
ah:dS= *_i32(a,uint32(p)+92)
cF= *_i32(a,uint32(dS+base.I32_wrap_i64(int64(uint64(dj)>>(uint(base.I64_extend_i32_u(64-dt))%64)))<<2))
if uint32(cF)<=uint32(P){n=bh
o=bi
goto a
}
cG= -1
bj=int32(int64(cG<<(uint(dp-1)%32))^int64(cG))
if uint32(bj)<uint32(ai-P){goto ai
}
cH=P
aj:dT= *_i32(a,uint32(p)+100)
cI=0
aD=cI
bk=cE-1
r=cF
aE=cI
aF=bh
bl=cD
aG=bi
ak:if uint32(aD)<uint32(aE){goto al
}
aH=aE
am:h=l3+aH
cJ=r+aS
F=cJ+aH
cK=h+(R-F)
if uint32(cK)<uint32(l4){goto an
}
aI=l4
ao:cL=aI-3
if uint32(h)<uint32(cL){goto ap
}
ac=F
H=h
aq:if uint32(aI-1)<=uint32(H){bm=ac
I=H
goto k
}
dU=int32(*_u16(a,uint32(ac)))
dV=int32(*_u16(a,uint32(H)))
if dU!=dV{bm=ac
I=H
goto k
}
cU=2
bm=ac+cU
I=H+cU
k:if uint32(I)<uint32(aI){goto ar
}
cV=I
as:s=cV-h
l:if R==s+F{goto at
}
c8=s
au:d=c8+aH
if uint32(bl)<uint32(d){goto av
}
ae=aF
da=bl
af=aG
aw:if uint32(r)<=uint32(cH){n=ae
o=af
goto a
}
if bk==0{n=ae
o=af
goto a
}
if uint32(d+r)<uint32(ai){goto ax
}
db=r+(O+aj)
ay:aL=int32(*_u8(a,uint32(db+d)))
aM=int32(*_u8(a,uint32(d+l3)))
d2=base.B2i32(uint32(aL)<uint32(aM))
if uint32(aL)<uint32(aM){goto az
}
dc=aD
aA:if uint32(aL)<uint32(aM){goto aB
}
dd=d
aC:if uint32(aL)<uint32(aM){goto aD
}
de=0
aE:df= *_i32(a,uint32(dT+bj&r<<3+de))
if uint32(P)<uint32(df){aD=dc
bk=bk-1
r=df
aE=dd
aF=ae
bl=da
aG=af
goto ak
}
n=ae
o=af
a: *_i32(a,uint32(l1)+28)=o-8
aN=n
c:m.G0=ag+16
return aN
w:O=ah
b=N
goto y
z:bx=b-bw
goto A
B:Q=aR
goto C
D:a2=aO
a3=by
goto S
E:bB=bz
goto F
H:du= *_i32(a,uint32(l5))
S=du-1
goto I
m:if uint32(l4-bE)<=uint32(A){B=A
a0=W
goto n
}
dI=int32(*_u16(a,uint32(W)))
dJ=int32(*_u16(a,uint32(A)))
if dI!=dJ{B=A
a0=W
goto n
}
cc=2
B=A+cc
a0=W+cc
n:if uint32(B)<uint32(l4){goto aF
}
cd=B
aG:an=cd-c
goto d
aH:an=int32(uint32(base.I32_ctz(bJ^bC))>>3)
goto d
J:if uint32(aU)<uint32(Q){k=g
l=j
goto b
}
dw= *_i32(a,uint32(l3))
dx= *_i32(a,uint32(l3-S))
if dw!=dx{k=g
l=j
goto b
}
bH=0-S
bI=c+bH
if uint32(bF)<=uint32(c){goto aI
}
bJ= *_i32(a,uint32(bI))
if bJ!=bC{goto aH
}
ak=0
aJ:bK=ak+(bH+bD)
aV=ak+bD
if uint32(bF)<=uint32(aV){A=aV
W=bK
goto m
}
bL=ak+4
bM= *_i32(a,uint32(bK))
bN= *_i32(a,uint32(aV))
if bM==bN{ak=bL
goto aJ
}
an=int32(uint32(base.I32_ctz(bN^bM))>>3)+bL
goto d
aI:A=c
W=bI
goto m
aK:q=int32(uint32(base.I32_ctz(bQ^bR))>>3)
goto i
K:al=bO
goto L
M:bQ= *_i32(a,uint32(T))
bR= *_i32(a,uint32(c))
if bQ!=bR{goto aK
}
dh=8
u=0
aL:bS=u+(l3+dh)
if uint32(bP)<=uint32(bS){goto aM
}
bT=u+4
bU= *_i32(a,uint32(u+(aW+dh)))
bV= *_i32(a,uint32(bS))
if bU==bV{u=bT
goto aL
}
q=int32(uint32(base.I32_ctz(bV^bU))>>3)+bT
goto i
aM:bW=4
U=T+u+bW
v=c+u+bW
goto N
O:dC=int32(*_u8(a,uint32(aX)))
dD=int32(*_u8(a,uint32(w)))
bY=w+base.B2i32(dC==dD)
goto P
Q:am=c+q
bZ=l4-3
if uint32(bZ)<=uint32(am){goto aN
}
b0= *_i32(a,uint32(i))
b1= *_i32(a,uint32(am))
if b0!=b1{goto aO
}
b2=4
b3=c+q
x=0
aP:b4=b3+b2+x
if uint32(bZ)<=uint32(b4){goto aQ
}
b5=x+4
b6= *_i32(a,uint32(x+(i+b2)))
b7= *_i32(a,uint32(b4))
if b6==b7{x=b5
goto aP
}
aZ=int32(uint32(base.I32_ctz(b6^b7))>>3)+b5
o:cb=aZ+q
goto R
aO:aZ=int32(uint32(base.I32_ctz(b0^b1))>>3)
goto o
f:if uint32(z)<uint32(l4){goto aR
}
ca=z
aS:aZ=ca-am
goto o
p:if uint32(l4-1)<=uint32(y){aY=V
z=y
goto f
}
dE=int32(*_u16(a,uint32(V)))
dF=int32(*_u16(a,uint32(y)))
if dE!=dF{aY=V
z=y
goto f
}
b9=2
aY=V+b9
z=y+b9
goto f
aN:V=i
y=am
goto p
aQ:b8=4
V=i+x+b8
y=b3+x+b8
goto p
aR:dG=int32(*_u8(a,uint32(aY)))
dH=int32(*_u8(a,uint32(z)))
ca=z+base.B2i32(dG==dH)
goto aS
aF:dK=int32(*_u8(a,uint32(a0)))
dL=int32(*_u8(a,uint32(B)))
cd=B+base.B2i32(dK==dL)
goto aG
q:dg=0
*_i32(a,uint32(Z))=dg
*_i32(a,uint32(Y))=dg
n=cx
o=bd
goto a
T:a6=ao
goto U
V: *_i64(a,uint32(a5))=0
bh=a2
cD=a3
bi=cf
cE=ch
goto ah
W:a7=ci
goto X
Z:C=as
goto aa
r:if uint32(l4-1)<=uint32(D){bb=aa
E=D
goto s
}
dM=int32(*_u16(a,uint32(aa)))
dN=int32(*_u16(a,uint32(D)))
if dM!=dN{bb=aa
E=D
goto s
}
cu=2
bb=aa+cu
E=D+cu
s:if uint32(E)<uint32(l4){goto aT
}
cv=E
aU:bc=cv-au
goto j
ab:aa=cn
D=au
goto r
ac:av=0
aV:cq=av+(O+a8+(e+C))
ba=av+(C+(l3+a8))
if uint32(ck)<=uint32(ba){aa=cq
D=ba
goto r
}
cr=av+4
cs= *_i32(a,uint32(cq))
ct= *_i32(a,uint32(ba))
if cs==ct{av=cr
goto aV
}
bc=int32(uint32(base.I32_ctz(cs^ct))>>3)+cr
goto j
aT:dO=int32(*_u8(a,uint32(bb)))
dP=int32(*_u8(a,uint32(E)))
cv=E+base.B2i32(dO==dP)
goto aU
ad:cw=l0+ap<<3
*_i32(a,uint32(cw)+4)=f
*_i32(a,uint32(cw))=b+cj-e
if uint32(ar-e)<uint32(f){goto aW
}
bd=ar
aX:cx=ap+1
if 4096<uint32(f){goto q
}
if f+l3==l4{goto q
}
aw=cx
be=f
ax=bd
goto ae
aW:bd=f+e
goto aX
t:aA=at-1
if aA==0{aB=ay
aC=az
ab=aA
goto e
}
cC= *_i32(a,uint32(cz))
if uint32(a6)<=uint32(cC){e=cC
ap=aw
Y=ay
a9=be
aq=cA
ar=ax
Z=az
as=cB
at=aA
goto Y
}
aB=ay
aC=az
ab=aA
goto e
aY:cy=bf+4
cz=cy
ay=cy
cA=aq
az=Z
cB=f
goto t
af: *_i32(a,uint32(Y))=e
if uint32(a7)<uint32(e){goto aY
}
aB=ag+12
aC=Z
ab=at
goto e
ag:cz=bf
ay=Y
cA=f
az=bf
cB=as
goto t
ai:cH=ai-bj
goto aj
al:aH=aD
goto am
aZ:s=int32(uint32(base.I32_ctz(cM^cN))>>3)
goto l
an:aI=cK
goto ao
ap:cM= *_i32(a,uint32(F))
cN= *_i32(a,uint32(h))
if cM!=cN{goto aZ
}
cO=4
G=0
a0:cP=G+(h+cO)
if uint32(cL)<=uint32(cP){goto a1
}
cQ=G+4
cR= *_i32(a,uint32(G+(F+cO)))
cS= *_i32(a,uint32(cP))
if cR==cS{G=cQ
goto a0
}
s=int32(uint32(base.I32_ctz(cS^cR))>>3)+cQ
goto l
a1:cT=4
ac=F+G+cT
H=h+G+cT
goto aq
ar:dW=int32(*_u8(a,uint32(bm)))
dX=int32(*_u8(a,uint32(I)))
cV=I+base.B2i32(dW==dX)
goto as
at:aJ=h+s
cW=l4-3
if uint32(cW)<=uint32(aJ){goto a2
}
cX= *_i32(a,uint32(i))
cY= *_i32(a,uint32(aJ))
if cX!=cY{goto a3
}
cZ=4
c0=h+s
J=0
a4:c1=c0+cZ+J
if uint32(cW)<=uint32(c1){goto a5
}
c2=J+4
c3= *_i32(a,uint32(J+(i+cZ)))
c4= *_i32(a,uint32(c1))
if c3==c4{J=c2
goto a4
}
bo=int32(uint32(base.I32_ctz(c3^c4))>>3)+c2
u:c8=bo+s
goto au
a3:bo=int32(uint32(base.I32_ctz(cX^cY))>>3)
goto u
g:if uint32(L)<uint32(l4){goto a6
}
c7=L
a7:bo=c7-aJ
goto u
v:if uint32(l4-1)<=uint32(K){bn=ad
L=K
goto g
}
dY=int32(*_u16(a,uint32(ad)))
dZ=int32(*_u16(a,uint32(K)))
if dY!=dZ{bn=ad
L=K
goto g
}
c6=2
bn=ad+c6
L=K+c6
goto g
a2:ad=i
K=aJ
goto v
a5:c5=4
ad=i+J+c5
K=c0+J+c5
goto v
a6:d0=int32(*_u8(a,uint32(bn)))
d1=int32(*_u8(a,uint32(L)))
c7=L+base.B2i32(d0==d1)
goto a7
av:c9=l0+aF<<3
*_i32(a,uint32(c9)+4)=d
bp=r+aj
*_i32(a,uint32(c9))=b+3-bp
if uint32(aG-bp)<uint32(d){goto a8
}
aK=aG
a9:bq=aF+1
if 4096<uint32(d){n=bq
o=aK
goto a
}
if d+l3==l4{n=bq
o=aK
goto a
}
ae=bq
da=d
af=aK
goto aw
a8:aK=d+bp
goto a9
ax:db=cJ
goto ay
az:dc=d
goto aA
aB:dd=aE
goto aC
aD:de=4
goto aE
}
func Fn14991(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,y,a4,a5,G,W,X,Y,a6,H,a7,I,Z,aa,a8,a9 int32
var J,ab,ac,ad,ba,bb,ae,o,r,s,K,af,ag,p,ah,ai int32
var aj,ak,al,bc,z,t,e,bd,u,be,v,bf,w,x,bg,am int32
var bh,A,bi,bj,bk,bl,an,bm,B,bn,bo,bp,bq,ao,br,C int32
var bs,bt,bu,bv,ap,bw,D,bx,by,bz,bA,aq,ar,as,q,at int32
var au,av,aw,ax,bB,bC,bD,bE,bF,ay,b,c,d,bG,az,bH int32
var aA,bI,aB,bJ,aC,bK,aD,bL,aE,bM,aF,bN,aG,bO,aH,bP int32
var aI,bQ,aJ,bR,aK,bS,aL,bT,aM,bU,aN,bV,aO,bW,aP,bX int32
var aQ,bY,aR,bZ,L,E,N,f,aS,O,b0,j,i,b1,g,aT int32
var b2,b3,aU,b4,b5,aV,b6,b7,aW,b8,b9,aX,ca,cb,aY,cc int32
var cd,aZ,a0,ce,cf,a1,a2,P,k,l,F,cg,ch,Q,ci,a3 int32
var cj,R,ck,cl,S,cm,cn,T,co,cp,U,cq,cr,V,cs,ct int32
var n int32
h=0
if l1==h{goto f
}
y=l0^ -1
if 23<=uint32(l2){goto g
}
L=l1
E=l2
N=y
h:if 8<=uint32(E){goto i
}
k=L
l=E
F=N
j:if l==0{n=F
goto a
}
cg=int32(*_u8(a,uint32(k)))
ch= *_i32(a,uint32((cg^F)&255<<2)+uint32(_consts[47]))
Q=ch^int32(uint32(F)>>8)
if l==1{n=Q
goto a
}
ci=int32(*_u8(a,uint32(k)+1))
a3=2
cj= *_i32(a,uint32((ci^Q)&255<<(uint(a3)%32))+uint32(_consts[47]))
R=cj^int32(uint32(Q)>>8)
if l==a3{n=R
goto a
}
ck=int32(*_u8(a,uint32(k)+2))
cl= *_i32(a,uint32((ck^R)&255<<2)+uint32(_consts[47]))
S=cl^int32(uint32(R)>>8)
if l==3{n=S
goto a
}
cm=int32(*_u8(a,uint32(k)+3))
cn= *_i32(a,uint32((cm^S)&255<<2)+uint32(_consts[47]))
T=cn^int32(uint32(S)>>8)
if l==4{n=T
goto a
}
co=int32(*_u8(a,uint32(k)+4))
cp= *_i32(a,uint32((co^T)&255<<2)+uint32(_consts[47]))
U=cp^int32(uint32(T)>>8)
if l==5{n=U
goto a
}
cq=int32(*_u8(a,uint32(k)+5))
cr= *_i32(a,uint32((cq^U)&255<<2)+uint32(_consts[47]))
V=cr^int32(uint32(U)>>8)
if l==6{n=V
goto a
}
cs=int32(*_u8(a,uint32(k)+6))
ct= *_i32(a,uint32((cs^V)&255<<2)+uint32(_consts[47]))
n=ct^int32(uint32(V)>>8)
a:return n^ -1
f:return 0
g:if l1&3==0{o=l1
r=l2
s=y
goto b
}
a4=int32(*_u8(a,uint32(l1)))
a5= *_i32(a,uint32((a4^y)&255<<2)+uint32(_consts[47]))
G=a5^int32(uint32(y)>>8)
W=1
X=l1+W
Y=l2-W
if Y==0{goto c
}
if X&3==0{goto c
}
a6=int32(*_u8(a,uint32(l1)+1))
H=2
a7= *_i32(a,uint32((a6^G)&255<<(uint(H)%32))+uint32(_consts[47]))
I=a7^int32(uint32(G)>>8)
Z=l1+H
aa=l2-H
if aa==0{goto d
}
if Z&3==0{goto d
}
a8=int32(*_u8(a,uint32(l1)+2))
a9= *_i32(a,uint32((a8^I)&255<<2)+uint32(_consts[47]))
J=a9^int32(uint32(I)>>8)
ab=3
ac=l1+ab
ad=l2-ab
if ad==0{goto e
}
if ac&3==0{goto e
}
ba=int32(*_u8(a,uint32(l1)+3))
bb= *_i32(a,uint32((ba^J)&255<<2)+uint32(_consts[47]))
ae=4
o=l1+ae
r=l2-ae
s=bb^int32(uint32(J)>>8)
b:K=base.I32_div_u_s(r,int32(20))
af=K-1
if af==0{goto k
}
ag=s
p=o
ah=h
ai=h
aj=h
ak=h
al=af
l:bc= *_i32(a,uint32(p))
z=bc^ag
t=22
e=1020
bd= *_i32(a,uint32(int32(uint32(z)>>(uint(t)%32))&e)+uint32(_consts[48]))
u=14
be= *_i32(a,uint32(int32(uint32(z)>>(uint(u)%32))&e)+uint32(_consts[49]))
v=6
bf= *_i32(a,uint32(int32(uint32(z)>>(uint(v)%32))&e)+uint32(_consts[50]))
w=255
x=2
bg= *_i32(a,uint32(z&w<<(uint(x)%32))+uint32(_consts[51]))
am=bd^(be^(bf^bg))
bh= *_i32(a,uint32(p+16))
A=bh^ak
bi= *_i32(a,uint32(int32(uint32(A)>>(uint(t)%32))&e)+uint32(_consts[48]))
bj= *_i32(a,uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[49]))
bk= *_i32(a,uint32(int32(uint32(A)>>(uint(v)%32))&e)+uint32(_consts[50]))
bl= *_i32(a,uint32(A&w<<(uint(x)%32))+uint32(_consts[51]))
an=bi^(bj^(bk^bl))
bm= *_i32(a,uint32(p+12))
B=bm^aj
bn= *_i32(a,uint32(int32(uint32(B)>>(uint(t)%32))&e)+uint32(_consts[48]))
bo= *_i32(a,uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[49]))
bp= *_i32(a,uint32(int32(uint32(B)>>(uint(v)%32))&e)+uint32(_consts[50]))
bq= *_i32(a,uint32(B&w<<(uint(x)%32))+uint32(_consts[51]))
ao=bn^(bo^(bp^bq))
br= *_i32(a,uint32(p+8))
C=br^ah
bs= *_i32(a,uint32(int32(uint32(C)>>(uint(t)%32))&e)+uint32(_consts[48]))
bt= *_i32(a,uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[49]))
bu= *_i32(a,uint32(int32(uint32(C)>>(uint(v)%32))&e)+uint32(_consts[50]))
bv= *_i32(a,uint32(C&w<<(uint(x)%32))+uint32(_consts[51]))
ap=bs^(bt^(bu^bv))
bw= *_i32(a,uint32(p+4))
D=bw^ai
bx= *_i32(a,uint32(int32(uint32(D)>>(uint(t)%32))&e)+uint32(_consts[48]))
by= *_i32(a,uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[49]))
bz= *_i32(a,uint32(int32(uint32(D)>>(uint(v)%32))&e)+uint32(_consts[50]))
bA= *_i32(a,uint32(D&w<<(uint(x)%32))+uint32(_consts[51]))
aq=bx^(by^(bz^bA))
ar=al-1
if ar!=0{ag=am
p=p+20
ah=ap
ai=aq
aj=ao
ak=an
al=ar
goto l
}
as=20
q=o+K*as-as
at=am
au=ap
av=aq
aw=ao
ax=an
m:bB= *_i32(a,uint32(q)+16)
bC= *_i32(a,uint32(q)+12)
bD= *_i32(a,uint32(q)+8)
bE= *_i32(a,uint32(q)+4)
bF= *_i32(a,uint32(q))
ay=bF^at
b=8
c=255
d=2
bG= *_i32(a,uint32(ay&c<<(uint(d)%32))+uint32(_consts[47]))
az=int32(uint32(ay)>>(uint(b)%32))^bG
bH= *_i32(a,uint32(az&c<<(uint(d)%32))+uint32(_consts[47]))
aA=int32(uint32(az)>>(uint(b)%32))^bH
bI= *_i32(a,uint32(aA&c<<(uint(d)%32))+uint32(_consts[47]))
aB=int32(uint32(aA)>>(uint(b)%32))^bI
bJ= *_i32(a,uint32(aB&c<<(uint(d)%32))+uint32(_consts[47]))
aC=bE^(bJ^av)^int32(uint32(aB)>>(uint(b)%32))
bK= *_i32(a,uint32(aC&c<<(uint(d)%32))+uint32(_consts[47]))
aD=int32(uint32(aC)>>(uint(b)%32))^bK
bL= *_i32(a,uint32(aD&c<<(uint(d)%32))+uint32(_consts[47]))
aE=int32(uint32(aD)>>(uint(b)%32))^bL
bM= *_i32(a,uint32(aE&c<<(uint(d)%32))+uint32(_consts[47]))
aF=int32(uint32(aE)>>(uint(b)%32))^bM
bN= *_i32(a,uint32(aF&c<<(uint(d)%32))+uint32(_consts[47]))
aG=bD^(bN^au)^int32(uint32(aF)>>(uint(b)%32))
bO= *_i32(a,uint32(aG&c<<(uint(d)%32))+uint32(_consts[47]))
aH=int32(uint32(aG)>>(uint(b)%32))^bO
bP= *_i32(a,uint32(aH&c<<(uint(d)%32))+uint32(_consts[47]))
aI=int32(uint32(aH)>>(uint(b)%32))^bP
bQ= *_i32(a,uint32(aI&c<<(uint(d)%32))+uint32(_consts[47]))
aJ=int32(uint32(aI)>>(uint(b)%32))^bQ
bR= *_i32(a,uint32(aJ&c<<(uint(d)%32))+uint32(_consts[47]))
aK=bC^(bR^aw)^int32(uint32(aJ)>>(uint(b)%32))
bS= *_i32(a,uint32(aK&c<<(uint(d)%32))+uint32(_consts[47]))
aL=int32(uint32(aK)>>(uint(b)%32))^bS
bT= *_i32(a,uint32(aL&c<<(uint(d)%32))+uint32(_consts[47]))
aM=int32(uint32(aL)>>(uint(b)%32))^bT
bU= *_i32(a,uint32(aM&c<<(uint(d)%32))+uint32(_consts[47]))
aN=int32(uint32(aM)>>(uint(b)%32))^bU
bV= *_i32(a,uint32(aN&c<<(uint(d)%32))+uint32(_consts[47]))
aO=bB^(bV^ax)^int32(uint32(aN)>>(uint(b)%32))
bW= *_i32(a,uint32(aO&c<<(uint(d)%32))+uint32(_consts[47]))
aP=int32(uint32(aO)>>(uint(b)%32))^bW
bX= *_i32(a,uint32(aP&c<<(uint(d)%32))+uint32(_consts[47]))
aQ=int32(uint32(aP)>>(uint(b)%32))^bX
bY= *_i32(a,uint32(aQ&c<<(uint(d)%32))+uint32(_consts[47]))
aR=int32(uint32(aQ)>>(uint(b)%32))^bY
bZ= *_i32(a,uint32(aR&c<<(uint(d)%32))+uint32(_consts[47]))
L=q+20
E=r+K*-20
N=int32(uint32(aR)>>(uint(b)%32))^bZ
goto h
c:o=X
r=Y
s=G
goto b
d:o=Z
r=aa
s=I
goto b
e:o=ac
r=ad
s=J
goto b
k:q=o
at=s
au=h
av=h
aw=h
ax=h
goto m
i:f=L
aS=E
O=N
n:b0=int32(*_u8(a,uint32(f)))
j=255
i=2
b1= *_i32(a,uint32((b0^O)&j<<(uint(i)%32))+uint32(_consts[47]))
g=8
aT=b1^int32(uint32(O)>>(uint(g)%32))
b2=int32(*_u8(a,uint32(f+1)))
b3= *_i32(a,uint32((b2^aT)&j<<(uint(i)%32))+uint32(_consts[47]))
aU=int32(uint32(aT)>>(uint(g)%32))^b3
b4=int32(*_u8(a,uint32(f+i)))
b5= *_i32(a,uint32((b4^aU)&j<<(uint(i)%32))+uint32(_consts[47]))
aV=int32(uint32(aU)>>(uint(g)%32))^b5
b6=int32(*_u8(a,uint32(f+3)))
b7= *_i32(a,uint32((b6^aV)&j<<(uint(i)%32))+uint32(_consts[47]))
aW=int32(uint32(aV)>>(uint(g)%32))^b7
b8=int32(*_u8(a,uint32(f+4)))
b9= *_i32(a,uint32((b8^aW)&j<<(uint(i)%32))+uint32(_consts[47]))
aX=int32(uint32(aW)>>(uint(g)%32))^b9
ca=int32(*_u8(a,uint32(f+5)))
cb= *_i32(a,uint32((ca^aX)&j<<(uint(i)%32))+uint32(_consts[47]))
aY=int32(uint32(aX)>>(uint(g)%32))^cb
cc=int32(*_u8(a,uint32(f+6)))
cd= *_i32(a,uint32((cc^aY)&j<<(uint(i)%32))+uint32(_consts[47]))
aZ=int32(uint32(aY)>>(uint(g)%32))^cd
a0=7
ce=int32(*_u8(a,uint32(f+a0)))
cf= *_i32(a,uint32((ce^aZ)&j<<(uint(i)%32))+uint32(_consts[47]))
a1=int32(uint32(aZ)>>(uint(g)%32))^cf
a2=f+g
P=aS-g
if uint32(a0)<uint32(P){f=a2
aS=P
O=a1
goto n
}
k=a2
l=P
F=a1
goto j
}
func Fn15000(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var jE,c3,c4,c5,jF,c6,aS,ad,c7,jG,c8,c9,da,bw,jH,aT int32
var db,aU,w,dc,aV,aW,jI,dd,de,df,jJ,dg,jK,jL,dh,di int32
var jM,dj,bx,aX,dk,dl,jN,dm,jO,jP,dn,jQ,by,jR,do,ae int32
var jS,dp,jT,dq,jU,jV,dr,jW,jX,jY,jZ,j0,j1,j2,ds,j3 int32
var j4,j5,dt,j6,j7,j8,D,c,du,dv,dw,j9,ka,dx,kb,kc int32
var dy,dz,kd,ke,kf,kg,dA,dB,dC,x,kh,ki,kj,kk,kl,km int32
var dD,kn,K,ko,kp,kq,kr,ks,af,kt,ku,kv,W,u,f,aY int32
var e,kw,kx,ky,dE,ag,ah,kz,bz,bA,dF,dG,dH,bB,dI,dJ int32
var dK,dL,dM,bC,q,kA,dN,kB,dO,kC,dP,kD,dQ,kE,dR,kF int32
var dS,kG,dT,kH,dU,kI,dV,kJ,dW,kK,dX,kL,dY,kM,dZ,kN int32
var d0,kO,d1,kP,bD,d2,d3,d4,aZ,a0,d5,bE,ai,d6,d7,d8 int32
var d9,o,ea,eb,ec,kQ,ed,kR,ee,kS,ef,kT,eg,kU,eh,kV int32
var ei,kW,ej,kX,ek,kY,el,kZ,em,k0,en,k1,eo,k2,ep,k3 int32
var eq,k4,er,es,k5,a1,bF,et,eu,a2,bG,aA,bH,bI,ev,ew int32
var ex,bJ,ey,ez,eA,bK,eB,eC,k6,bL,eD,eE,eF,eG,bM,bN int32
var eH,aj,eI,eJ,k7,eK,k8,eL,k9,eM,la,bO,eN,eO,eP,aB int32
var bP,eQ,lb,eR,eS,bQ,eT,eU,eV,bR,eW,eX,lc,bS,eY,eZ int32
var e0,e1,bT,bU,e2,ak,e3,e4,ld,e5,le,e6,lf,e7,lg,bV int32
var e8,e9,fa,bW,bX,fb,lh,li,fc,fd,fe,bY,lj,E,a3,lk int32
var ll,bZ,ff,fg,fh,lm,b0,ln,b1,fi,fj,lo,lp,b2,fk,fl int32
var fm,lq,lr,fn,X,al,am,b3,fo,fp,Y,fq,fr,fs,ft,fu int32
var ls,a4,aC,s,lt,aD,lu,aE,lv,aF,aG,lw,fv,lx,a5,ly int32
var lz,lA,lB,fw,lC,a6,lD,lE,lF,lG,fx,lH,a7,lI,lJ,lK int32
var lL,fy,lM,a8,lN,lO,lP,lQ,fz,fA,fB,Z,fC,fD,fE,fF int32
var fG,lR,lS,lT,lU,lV,fH,g,h,i,lW,fI,lX,fJ,lY,fK int32
var lZ,fL,l2,fM,l3,fN,l4,fO,l5,fP,l6,fQ,l7,fR,l8,fS int32
var l9,fT,ma,fU,mb,fV,mc,fW,md,fX,me,fY,mf,fZ,mg,f0 int32
var mh,b4,a9,b5,y,f1,b6,mi,L,F,mj,z,f2,mk,ml,f3 int32
var mm,mn,f4,mo,mp,f5,mq,mr,f6,ms,mt,f7,mu,mv,f8,f9 int32
var mw,mx,ga,gb,b7,N,O,ba,my,mz,b8,mA,gc,mB,b9,mC int32
var mD,ca,mE,mF,cb,mG,mH,cc,mI,mJ,cd,mK,mL,P,gd,mM int32
var mN,ge,mO,an,gf,mP,mQ,mR,ao,aH,gg,mS,Q,ap,mT,mU int32
var ce,mV,cf,cg,gh,gi,bb,mW,ch,mX,mY,mZ,m0,gj,m1,gk int32
var gl,gm,ci,R,m2,m3,m4,m5,m6,bc,m7,m8,gn,bd,cj,gp int32
var gq,m9,gr,be,na,aI,aJ,v,ck,b,nb,n,nc,nd,ne,gs int32
var aq,ar,nf,cl,cm,gt,gu,gv,cn,gw,gx,gy,gz,gA,co,r int32
var ng,gB,nh,gC,ni,gD,nj,gE,nk,gF,nl,gG,nm,gH,nn,gI int32
var no,gJ,np,gK,nq,gL,nr,gM,ns,gN,nt,gO,nu,gP,nv,cp int32
var gQ,gR,gS,bf,bg,gT,cq,as,gU,gV,gW,gX,p,gY,gZ,g0 int32
var nw,g1,nx,g2,ny,g3,nz,g4,nA,g5,nB,g6,nC,g7,nD,g8 int32
var nE,g9,nF,ha,nG,hb,nH,hc,nI,hd,nJ,he,nK,hf,hg,nL int32
var bh,cr,hh,hi,bi,cs,aK,ct,cu,hj,hk,hl,cv,hm,hn,ho int32
var cw,hp,hq,nM,cx,hr,hs,ht,hu,cy,cz,hv,at,hw,hx,nN int32
var hy,nO,hz,nP,hA,nQ,cA,hB,hC,hD,aL,cB,hE,nR,hF,hG int32
var cC,hH,hI,hJ,cD,hK,hL,nS,cE,hM,hN,hO,hP,cF,cG,hQ int32
var au,hR,hS,nT,hT,nU,hU,nV,hV,nW,cH,hW,hX,hY,cI,cJ int32
var hZ,nX,nY,h0,h1,h2,cK,nZ,G,bj,n0,n1,cL,h3,h4,h5 int32
var n2,cM,n3,cN,h6,h7,n4,n5,cO,h8,h9,ia,n6,n7,ib,aa int32
var av,aw,cP,ic,id,ab,ie,ig,ih,ii,ij,n8,bk,aM,t,n9 int32
var aN,oa,aO,ob,aP,aQ,oc,ik,od,bl,oe,of,og,oh,il,oi int32
var bm,oj,ok,ol,om,im,on,bn,oo,op,oq,or,in,os,bo,ot int32
var ou,ov,ow,io,ip,iq,ac,ir,is,it,iu,iv,ox,oy,oz,oA int32
var oB,iw,j,k,l,oC,ix,oD,iy,oE,iz,oF,iA,oG,iB,oH int32
var iC,oI,iD,oJ,iE,oK,iF,oL,iG,oM,iH,oN,iI,oO,iJ,oP int32
var iK,oQ,iL,oR,iM,oS,iN,oT,iO,oU,iP,oV,cQ,bp,cR,A int32
var iQ,cS,oW,S,H,oX,B,iR,oY,oZ,iS,o0,o1,iT,o2,o3 int32
var iU,o4,o5,iV,o6,o7,iW,o8,o9,iX,iY,pa,pb,iZ,i0,cT int32
var T,U,bq,pc,pd,cU,pe,i1,pf,cV,pg,ph,cW,pi,pj,cX int32
var pk,pl,cY,pm,pn,cZ,po,pp,V,i2,pq,pr,ps,i3,pt,i4 int32
var i5,i6,aR,pu,c0,br,i7,pv,pw,i8,ax,i9,ja,bs,px,py int32
var I,jb,pz,pA,ay,pB,bt,pC,jc,jd,je,pD,jf,pE,pF,jg int32
var jh,pG,ji,c1,bu,jj,jk,pH,jl,pI,pJ,jm,pK,c2,pL,jn int32
var az,pM,jo,pN,jp,pO,jq,pP,jr,js,pQ,pR,pS,pT,pU,pV int32
var J,d,jt,ju,jv,pW,pX,jw,pY,pZ,jx,jy,p0,p1,p2,p3 int32
var jz,jA,jB,C,p4,p5,p6,p7,p8,p9,jC,qa,jD,bv int32
jE= *_i32(a,uint32(l0)+12)
c3=jE-5
c4= *_i32(a,uint32(l0)+44)
if uint32(c3)<uint32(c4){goto H
}
c5=c4
I:jF= *_i32(a,uint32(l0))
c6= *_i32(a,uint32(jF)+4)
J:aS=1
ad= *_i32(a,uint32(l0))
c7= *_i32(a,uint32(ad)+16)
jG= *_i32(a,uint32(l0)+uint32(_consts[52]))
c8=int32(uint32(jG+42)>>3)
if uint32(c7)<uint32(c8){ao=ad
aH=aS
goto c
}
c9= *_i32(a,uint32(l0)+108)
da= *_i32(a,uint32(l0)+92)
bw=c9-da
jH= *_i32(a,uint32(ad)+4)
aT=bw+jH
db=c7-c8
if uint32(aT)<uint32(db){goto K
}
aU=db
L:if 65535<=uint32(aU){goto M
}
w=aU
N:if uint32(w)<uint32(c5){goto O
}
P:dc=0
aV=base.B2i32(l1==4)&base.B2i32(aT==w)
aW= *_i32(a,uint32(l0)+uint32(_consts[52]))
if 14<=aW{goto Q
}
jM=int32(*_u16(a,uint32(l0)+uint32(_consts[53])))
dj=int32(int64(jM)|int64(aV<<(uint(aW)%32)))
*_u16(a,uint32(l0)+uint32(_consts[53]))=uint16(dj)
bx=dj
aX=aW+3
R: *_i32(a,uint32(l0)+uint32(_consts[52]))=aX
if 9<=aX{goto S
}
if aX<=0{goto j
}
dn= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=dn+1
jQ= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(dn+jQ))=uint8(bx)
j:by=0
*_u16(a,uint32(l0)+uint32(_consts[53]))=uint16(by)
jR= *_i32(a,uint32(l0)+uint32(_consts[52]))
*_i32(a,uint32(l0)+uint32(_consts[52]))=by
do= *_i32(a,uint32(l0)+20)
ae=1
*_i32(a,uint32(l0)+20)=do+ae
*_i32(a,uint32(l0)+uint32(_consts[54]))=(jR-ae)&7+ae
jS= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(do+jS))=uint8(dc)
dp= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=dp+ae
jT= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(dp+jT))=uint8(by)
dq= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=dq+ae
jU= *_i32(a,uint32(l0)+8)
jV=65535
*_u8(a,uint32(dq+jU))=uint8(jV)
dr= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=dr+ae
jW= *_i32(a,uint32(l0)+8)
jX=255
*_u8(a,uint32(dr+jW))=uint8(jX)
jY= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=jY+dc
jZ= *_i32(a,uint32(l0)+8)
j0= *_i32(a,uint32(l0)+20)
*_u8(a,uint32(jZ+j0-4))=uint8(w)
j1= *_i32(a,uint32(l0)+8)
j2= *_i32(a,uint32(l0)+20)
ds=8
j3=int32(uint32(w)>>(uint(ds)%32))
*_u8(a,uint32(j1+j2-3))=uint8(j3)
j4= *_i32(a,uint32(l0)+8)
j5= *_i32(a,uint32(l0)+20)
dt=w^ -1
*_u8(a,uint32(j4+j5-2))=uint8(dt)
j6= *_i32(a,uint32(l0)+8)
j7= *_i32(a,uint32(l0)+20)
j8=int32(uint32(dt)>>(uint(ds)%32))
*_u8(a,uint32(j6+j7-1))=uint8(j8)
D= *_i32(a,uint32(l0))
c= *_i32(a,uint32(D)+28)
du= *_i32(a,uint32(c)+uint32(_consts[52]))
if du==16{goto T
}
if du<8{goto U
}
dz= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=dz+1
kd= *_i32(a,uint32(c)+8)
ke=int32(*_u8(a,uint32(c)+uint32(_consts[53])))
*_u8(a,uint32(dz+kd))=uint8(ke)
kf=int32(*_u8(a,uint32(c)+uint32(_consts[55])))
*_u16(a,uint32(c)+uint32(_consts[53]))=uint16(kf)
kg= *_i32(a,uint32(c)+uint32(_consts[52]))
dA=kg-8
V: *_i32(a,uint32(c)+uint32(_consts[52]))=dA
U:dB= *_i32(a,uint32(c)+20)
dC= *_i32(a,uint32(D)+16)
if uint32(dB)<uint32(dC){goto W
}
x=dC
X:if x==0{goto k
}
if x!=0{goto Y
}
Z:kj= *_i32(a,uint32(D)+12)
*_i32(a,uint32(D)+12)=kj+x
kk= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=kk+x
kl= *_i32(a,uint32(D)+20)
*_i32(a,uint32(D)+20)=kl+x
km= *_i32(a,uint32(D)+16)
*_i32(a,uint32(D)+16)=km-x
dD= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=dD-x
if dD!=x{goto k
}
kn= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+16)=kn
k:if c9!=da{goto aa
}
W=w
ab:if W!=0{goto ac
}
ad:if aV==0{goto J
}
mR= *_i32(a,uint32(l0))
ao=mR
aH=0
c:gg= *_i32(a,uint32(ao)+4)
if gg==c6{goto ae
}
Q=c6-gg
ap= *_i32(a,uint32(l0)+44)
if uint32(ap)<=uint32(Q){goto af
}
mV= *_i32(a,uint32(l0)+60)
cf= *_i32(a,uint32(l0)+108)
if uint32(Q)<uint32(mV-cf){ch=cf
goto l
}
cg=cf-ap
*_i32(a,uint32(l0)+108)=cg
if cg!=0{goto ag
}
ah:gi= *_i32(a,uint32(l0)+uint32(_consts[56]))
if uint32(gi)<=1{goto ai
}
aj:bb= *_i32(a,uint32(l0)+108)
mW= *_i32(a,uint32(l0)+uint32(_consts[57]))
if uint32(mW)<=uint32(bb){ch=bb
goto l
}
*_i32(a,uint32(l0)+uint32(_consts[57]))=bb
ch=bb
l:if Q!=0{goto ak
}
al:m0= *_i32(a,uint32(l0)+108)
gj=m0+Q
*_i32(a,uint32(l0)+108)=gj
m1= *_i32(a,uint32(l0)+44)
gk= *_i32(a,uint32(l0)+uint32(_consts[57]))
gl=m1-gk
if uint32(Q)<uint32(gl){goto am
}
gm=gl
an: *_i32(a,uint32(l0)+uint32(_consts[57]))=gm+gk
ci=gj
ao: *_i32(a,uint32(l0)+92)=ci
R=ci
ap:m2= *_i32(a,uint32(l0)+uint32(_consts[58]))
if uint32(m2)<uint32(R){goto aq
}
ar:if aH!=0{goto as
}
jD=3
at: *_i32(a,uint32(l0)+uint32(_consts[54]))=8
bv=jD
f:return bv
H:c5=c3
goto I
K:aU=aT
goto L
M:w=65535
goto N
O:if base.B2i32(l1!=4)&base.B2i32(aU==0)!=0{ao=ad
aH=aS
goto c
}
if aT!=w{ao=ad
aH=aS
goto c
}
if l1==0{ao=ad
aH=aS
goto c
}
goto P
Q:jI=int32(*_u16(a,uint32(l0)+uint32(_consts[53])))
dd=int32(int64(jI)|int64(aV<<(uint(aW)%32)))
*_u16(a,uint32(l0)+uint32(_consts[53]))=uint16(dd)
de= *_i32(a,uint32(l0)+20)
df=1
*_i32(a,uint32(l0)+20)=de+df
jJ= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(de+jJ))=uint8(dd)
dg= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=dg+df
jK= *_i32(a,uint32(l0)+8)
jL=int32(*_u8(a,uint32(l0)+uint32(_consts[55])))
*_u8(a,uint32(dg+jK))=uint8(jL)
dh= *_i32(a,uint32(l0)+uint32(_consts[52]))
di=int32(uint32(aV&65535)>>(uint(16-dh)%32))
*_u16(a,uint32(l0)+uint32(_consts[53]))=uint16(di)
bx=di
aX=dh-13
goto R
S:dk= *_i32(a,uint32(l0)+20)
dl=1
*_i32(a,uint32(l0)+20)=dk+dl
jN= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(dk+jN))=uint8(bx)
dm= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=dm+dl
jO= *_i32(a,uint32(l0)+8)
jP=int32(*_u8(a,uint32(l0)+uint32(_consts[55])))
*_u8(a,uint32(dm+jO))=uint8(jP)
goto j
T:dv= *_i32(a,uint32(c)+20)
dw=1
*_i32(a,uint32(c)+20)=dv+dw
j9= *_i32(a,uint32(c)+8)
ka=int32(*_u8(a,uint32(c)+uint32(_consts[53])))
*_u8(a,uint32(dv+j9))=uint8(ka)
dx= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=dx+dw
kb= *_i32(a,uint32(c)+8)
kc=int32(*_u8(a,uint32(c)+uint32(_consts[55])))
*_u8(a,uint32(dx+kb))=uint8(kc)
dy=0
*_u16(a,uint32(c)+uint32(_consts[53]))=uint16(dy)
dA=dy
goto V
W:x=dB
goto X
Y:kh= *_i32(a,uint32(D)+12)
ki= *_i32(a,uint32(c)+16)
base.MemoryCopy(m,kh,ki,x)
goto Z
aa:if uint32(bw)<uint32(w){goto au
}
K=w
av:if K!=0{goto aw
}
ax:ks= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(l0)+92)=ks+K
af= *_i32(a,uint32(l0))
kt= *_i32(a,uint32(af)+12)
*_i32(a,uint32(af)+12)=kt+K
ku= *_i32(a,uint32(af)+16)
*_i32(a,uint32(af)+16)=ku-K
kv= *_i32(a,uint32(af)+20)
*_i32(a,uint32(af)+20)=kv+K
W=w-K
goto ab
au:K=bw
goto av
aw:ko= *_i32(a,uint32(l0))
kp= *_i32(a,uint32(ko)+12)
kq= *_i32(a,uint32(l0)+56)
kr= *_i32(a,uint32(l0)+92)
base.MemoryCopy(m,kp,kq+kr,K)
goto ax
ac:u= *_i32(a,uint32(l0))
f= *_i32(a,uint32(u)+12)
aY= *_i32(a,uint32(u)+4)
if aY!=0{goto ay
}
an=u
gf=f
az: *_i32(a,uint32(an)+12)=W+gf
mP= *_i32(a,uint32(an)+16)
*_i32(a,uint32(an)+16)=mP-W
mQ= *_i32(a,uint32(an)+20)
*_i32(a,uint32(an)+20)=mQ+W
goto ad
ay:if uint32(aY)<uint32(W){goto aA
}
e=W
aB: *_i32(a,uint32(u)+4)=aY-e
if e!=0{goto aC
}
aD:kx= *_i32(a,uint32(u)+28)
ky= *_i32(a,uint32(kx)+24)
switch ky-1{case 0:goto aE
case 1:goto aF
default:}
m:mM= *_i32(a,uint32(u))
*_i32(a,uint32(u))=mM+e
mN= *_i32(a,uint32(u)+8)
*_i32(a,uint32(u)+8)=mN+e
ge= *_i32(a,uint32(l0))
mO= *_i32(a,uint32(ge)+12)
an=ge
gf=mO
goto az
aA:e=aY
goto aB
aC:kw= *_i32(a,uint32(u))
base.MemoryCopy(m,f,kw,e)
goto aD
aF:lj= *_i32(a,uint32(u)+48)
E=0
if f==E{goto aG
}
a3=lj^ -1
if 23<=uint32(e){goto aH
}
b4=f
a9=e
b5=a3
aI:if 8<=uint32(a9){goto aJ
}
N=b4
O=a9
ba=b5
aK:if O==0{P=ba
goto a
}
my=int32(*_u8(a,uint32(N)))
mz= *_i32(a,uint32((my^ba)&255<<2)+uint32(_consts[47]))
b8=mz^int32(uint32(ba)>>8)
if O==1{P=b8
goto a
}
mA=int32(*_u8(a,uint32(N)+1))
gc=2
mB= *_i32(a,uint32((mA^b8)&255<<(uint(gc)%32))+uint32(_consts[47]))
b9=mB^int32(uint32(b8)>>8)
if O==gc{P=b9
goto a
}
mC=int32(*_u8(a,uint32(N)+2))
mD= *_i32(a,uint32((mC^b9)&255<<2)+uint32(_consts[47]))
ca=mD^int32(uint32(b9)>>8)
if O==3{P=ca
goto a
}
mE=int32(*_u8(a,uint32(N)+3))
mF= *_i32(a,uint32((mE^ca)&255<<2)+uint32(_consts[47]))
cb=mF^int32(uint32(ca)>>8)
if O==4{P=cb
goto a
}
mG=int32(*_u8(a,uint32(N)+4))
mH= *_i32(a,uint32((mG^cb)&255<<2)+uint32(_consts[47]))
cc=mH^int32(uint32(cb)>>8)
if O==5{P=cc
goto a
}
mI=int32(*_u8(a,uint32(N)+5))
mJ= *_i32(a,uint32((mI^cc)&255<<2)+uint32(_consts[47]))
cd=mJ^int32(uint32(cc)>>8)
if O==6{P=cd
goto a
}
mK=int32(*_u8(a,uint32(N)+6))
mL= *_i32(a,uint32((mK^cd)&255<<2)+uint32(_consts[47]))
P=mL^int32(uint32(cd)>>8)
a:gd=P^ -1
aL: *_i32(a,uint32(u)+48)=gd
goto m
aE:dE= *_i32(a,uint32(u)+48)
ag=dE&65535
ah=int32(uint32(dE)>>16)
if e==1{goto aM
}
if f!=0{goto aN
}
fe=1
aO:bY=fe
n: *_i32(a,uint32(u)+48)=bY
goto m
aM:kz=int32(*_u8(a,uint32(f)))
bz=ag+kz
if 65520<uint32(bz){goto aP
}
bA=bz
aQ:dF=bA+ah
dG=dF<<16
if 65520<uint32(dF){goto aR
}
dH=dG
aS:bY=dH|bA
goto n
aP:bA=bz-65521
goto aQ
aR:dH=dG+983040
goto aS
aN:if 16<=uint32(e){goto aT
}
if e==0{aB=ag
bP=ah
goto o
}
ew=e&3
if ew==0{goto aU
}
ex=e
bJ=f
ey=ag
ez=ah
eA=ew
aV:bK=1
eB=bJ+bK
eC=ex-bK
k6=int32(*_u8(a,uint32(bJ)))
bL=ey+k6
eD=bL+ez
eE=eA-bK
if eE!=0{ex=eC
bJ=eB
ey=bL
ez=eD
eA=eE
goto aV
}
eF=eC
eG=eB
bM=bL
bN=eD
aW:if uint32(e)<4{aB=bM
bP=bN
goto o
}
eH=eF
aj=eG
eI=bM
eJ=bN
aX:k7=int32(*_u8(a,uint32(aj)))
eK=eI+k7
k8=int32(*_u8(a,uint32(aj+1)))
eL=eK+k8
k9=int32(*_u8(a,uint32(aj+2)))
eM=eL+k9
la=int32(*_u8(a,uint32(aj+3)))
bO=eM+la
eN=bO+(eM+(eL+(eJ+eK)))
eO=4
eP=eH-eO
if eP!=0{eH=eP
aj=aj+eO
eI=bO
eJ=eN
goto aX
}
aB=bO
bP=eN
o:eQ=65521
lb=base.I32_rem_u_s(bP,eQ)
if 65520<uint32(aB){goto aY
}
eR=aB
aZ:bY=lb<<16|eR
goto n
p:fe=fd<<16|fc
goto aO
g:fb=65521
lh=base.I32_rem_u_s(bX,fb)
li=base.I32_rem_u_s(bW,fb)
fc=li
fd=lh
goto p
q:if uint32(aA)<4{bW=bT
bX=bU
goto g
}
e2=e0
ak=e1
e3=bT
e4=bU
a0:ld=int32(*_u8(a,uint32(ak)))
e5=e3+ld
le=int32(*_u8(a,uint32(ak+1)))
e6=e5+le
lf=int32(*_u8(a,uint32(ak+2)))
e7=e6+lf
lg=int32(*_u8(a,uint32(ak+3)))
bV=e7+lg
e8=bV+(e7+(e6+(e4+e5)))
e9=4
fa=e2-e9
if fa!=0{e2=fa
ak=ak+e9
e3=bV
e4=e8
goto a0
}
bW=bV
bX=e8
goto g
a1:eS=aA
bQ=bG
eT=bH
eU=bI
eV=ev
a2:bR=1
eW=bQ+bR
eX=eS-bR
lc=int32(*_u8(a,uint32(bQ)))
bS=eT+lc
eY=bS+eU
eZ=eV-bR
if eZ!=0{eS=eX
bQ=eW
eT=bS
eU=eY
eV=eZ
goto a2
}
e0=eX
e1=eW
bT=bS
bU=eY
goto q
aT:if 5552<=uint32(e){goto a3
}
d6=f
d7=e
d8=ag
d9=ah
a4:o=d6
ea=d7
eb=d8
ec=d9
a5:kQ=int32(*_u8(a,uint32(o)))
ed=eb+kQ
kR=int32(*_u8(a,uint32(o+1)))
ee=ed+kR
kS=int32(*_u8(a,uint32(o+2)))
ef=ee+kS
kT=int32(*_u8(a,uint32(o+3)))
eg=ef+kT
kU=int32(*_u8(a,uint32(o+4)))
eh=eg+kU
kV=int32(*_u8(a,uint32(o+5)))
ei=eh+kV
kW=int32(*_u8(a,uint32(o+6)))
ej=ei+kW
kX=int32(*_u8(a,uint32(o+7)))
ek=ej+kX
kY=int32(*_u8(a,uint32(o+8)))
el=ek+kY
kZ=int32(*_u8(a,uint32(o+9)))
em=el+kZ
k0=int32(*_u8(a,uint32(o+10)))
en=em+k0
k1=int32(*_u8(a,uint32(o+11)))
eo=en+k1
k2=int32(*_u8(a,uint32(o+12)))
ep=eo+k2
k3=int32(*_u8(a,uint32(o+13)))
eq=ep+k3
k4=int32(*_u8(a,uint32(o+14)))
er=eq+k4
es=15
k5=int32(*_u8(a,uint32(o+es)))
a1=er+k5
bF=ed+ec+ee+ef+eg+eh+ei+ej+ek+el+em+en+eo+ep+eq+er+a1
et=16
eu=o+et
a2=ea-et
if uint32(es)<uint32(a2){o=eu
ea=a2
eb=a1
ec=bF
goto a5
}
if a2==0{bW=a1
bX=bF
goto g
}
bG=eu
aA=a2
bH=a1
bI=bF
a6:ev=aA&3
if ev!=0{goto a1
}
e0=aA
e1=bG
bT=bH
bU=bI
goto q
a3:bB=f
dI=e
dJ=ag
dK=ah
a7:dL=dJ
dM=dK
bC=0
a8:q=bB+bC
kA=int32(*_u8(a,uint32(q)))
dN=dL+kA
kB=int32(*_u8(a,uint32(q+1)))
dO=dN+kB
kC=int32(*_u8(a,uint32(q+2)))
dP=dO+kC
kD=int32(*_u8(a,uint32(q+3)))
dQ=dP+kD
kE=int32(*_u8(a,uint32(q+4)))
dR=dQ+kE
kF=int32(*_u8(a,uint32(q+5)))
dS=dR+kF
kG=int32(*_u8(a,uint32(q+6)))
dT=dS+kG
kH=int32(*_u8(a,uint32(q+7)))
dU=dT+kH
kI=int32(*_u8(a,uint32(q+8)))
dV=dU+kI
kJ=int32(*_u8(a,uint32(q+9)))
dW=dV+kJ
kK=int32(*_u8(a,uint32(q+10)))
dX=dW+kK
kL=int32(*_u8(a,uint32(q+11)))
dY=dX+kL
kM=int32(*_u8(a,uint32(q+12)))
dZ=dY+kM
kN=int32(*_u8(a,uint32(q+13)))
d0=dZ+kN
kO=int32(*_u8(a,uint32(q+14)))
d1=d0+kO
kP=int32(*_u8(a,uint32(q+15)))
bD=d1+kP
d2=dN+dM+dO+dP+dQ+dR+dS+dT+dU+dV+dW+dX+dY+dZ+d0+d1+bD
d3=bC+16
if d3!=5552{dL=bD
dM=d2
bC=d3
goto a8
}
d4=65521
aZ=base.I32_rem_u_s(d2,d4)
a0=base.I32_rem_u_s(bD,d4)
d5=5552
bE=bB+d5
ai=dI-d5
if 5551<uint32(ai){bB=bE
dI=ai
dJ=a0
dK=aZ
goto a7
}
if ai==0{fc=a0
fd=aZ
goto p
}
if uint32(ai)<16{bG=bE
aA=ai
bH=a0
bI=aZ
goto a6
}
d6=bE
d7=ai
d8=a0
d9=aZ
goto a4
aU:eF=e
eG=f
bM=ag
bN=ah
goto aW
aY:eR=aB-eQ
goto aZ
aG:gd=0
goto aL
aH:if f&3==0{X=f
al=e
am=a3
goto d
}
lk=int32(*_u8(a,uint32(f)))
ll= *_i32(a,uint32((lk^a3)&255<<2)+uint32(_consts[47]))
bZ=ll^int32(uint32(a3)>>8)
ff=1
fg=f+ff
fh=e-ff
if fh==0{goto r
}
if fg&3==0{goto r
}
lm=int32(*_u8(a,uint32(f)+1))
b0=2
ln= *_i32(a,uint32((lm^bZ)&255<<(uint(b0)%32))+uint32(_consts[47]))
b1=ln^int32(uint32(bZ)>>8)
fi=f+b0
fj=e-b0
if fj==0{goto s
}
if fi&3==0{goto s
}
lo=int32(*_u8(a,uint32(f)+2))
lp= *_i32(a,uint32((lo^b1)&255<<2)+uint32(_consts[47]))
b2=lp^int32(uint32(b1)>>8)
fk=3
fl=f+fk
fm=e-fk
if fm==0{goto t
}
if fl&3==0{goto t
}
lq=int32(*_u8(a,uint32(f)+3))
lr= *_i32(a,uint32((lq^b2)&255<<2)+uint32(_consts[47]))
fn=4
X=f+fn
al=e-fn
am=lr^int32(uint32(b2)>>8)
d:b3=base.I32_div_u_s(al,int32(20))
fo=b3-1
if fo==0{goto a9
}
fp=am
Y=X
fq=E
fr=E
fs=E
ft=E
fu=fo
ba:ls= *_i32(a,uint32(Y))
a4=ls^fp
aC=22
s=1020
lt= *_i32(a,uint32(int32(uint32(a4)>>(uint(aC)%32))&s)+uint32(_consts[48]))
aD=14
lu= *_i32(a,uint32(int32(uint32(a4)>>(uint(aD)%32))&s)+uint32(_consts[49]))
aE=6
lv= *_i32(a,uint32(int32(uint32(a4)>>(uint(aE)%32))&s)+uint32(_consts[50]))
aF=255
aG=2
lw= *_i32(a,uint32(a4&aF<<(uint(aG)%32))+uint32(_consts[51]))
fv=lt^(lu^(lv^lw))
lx= *_i32(a,uint32(Y+16))
a5=lx^ft
ly= *_i32(a,uint32(int32(uint32(a5)>>(uint(aC)%32))&s)+uint32(_consts[48]))
lz= *_i32(a,uint32(int32(uint32(a5)>>(uint(aD)%32))&s)+uint32(_consts[49]))
lA= *_i32(a,uint32(int32(uint32(a5)>>(uint(aE)%32))&s)+uint32(_consts[50]))
lB= *_i32(a,uint32(a5&aF<<(uint(aG)%32))+uint32(_consts[51]))
fw=ly^(lz^(lA^lB))
lC= *_i32(a,uint32(Y+12))
a6=lC^fs
lD= *_i32(a,uint32(int32(uint32(a6)>>(uint(aC)%32))&s)+uint32(_consts[48]))
lE= *_i32(a,uint32(int32(uint32(a6)>>(uint(aD)%32))&s)+uint32(_consts[49]))
lF= *_i32(a,uint32(int32(uint32(a6)>>(uint(aE)%32))&s)+uint32(_consts[50]))
lG= *_i32(a,uint32(a6&aF<<(uint(aG)%32))+uint32(_consts[51]))
fx=lD^(lE^(lF^lG))
lH= *_i32(a,uint32(Y+8))
a7=lH^fq
lI= *_i32(a,uint32(int32(uint32(a7)>>(uint(aC)%32))&s)+uint32(_consts[48]))
lJ= *_i32(a,uint32(int32(uint32(a7)>>(uint(aD)%32))&s)+uint32(_consts[49]))
lK= *_i32(a,uint32(int32(uint32(a7)>>(uint(aE)%32))&s)+uint32(_consts[50]))
lL= *_i32(a,uint32(a7&aF<<(uint(aG)%32))+uint32(_consts[51]))
fy=lI^(lJ^(lK^lL))
lM= *_i32(a,uint32(Y+4))
a8=lM^fr
lN= *_i32(a,uint32(int32(uint32(a8)>>(uint(aC)%32))&s)+uint32(_consts[48]))
lO= *_i32(a,uint32(int32(uint32(a8)>>(uint(aD)%32))&s)+uint32(_consts[49]))
lP= *_i32(a,uint32(int32(uint32(a8)>>(uint(aE)%32))&s)+uint32(_consts[50]))
lQ= *_i32(a,uint32(a8&aF<<(uint(aG)%32))+uint32(_consts[51]))
fz=lN^(lO^(lP^lQ))
fA=fu-1
if fA!=0{fp=fv
Y=Y+20
fq=fy
fr=fz
fs=fx
ft=fw
fu=fA
goto ba
}
fB=20
Z=X+b3*fB-fB
fC=fv
fD=fy
fE=fz
fF=fx
fG=fw
bb:lR= *_i32(a,uint32(Z)+16)
lS= *_i32(a,uint32(Z)+12)
lT= *_i32(a,uint32(Z)+8)
lU= *_i32(a,uint32(Z)+4)
lV= *_i32(a,uint32(Z))
fH=lV^fC
g=8
h=255
i=2
lW= *_i32(a,uint32(fH&h<<(uint(i)%32))+uint32(_consts[47]))
fI=int32(uint32(fH)>>(uint(g)%32))^lW
lX= *_i32(a,uint32(fI&h<<(uint(i)%32))+uint32(_consts[47]))
fJ=int32(uint32(fI)>>(uint(g)%32))^lX
lY= *_i32(a,uint32(fJ&h<<(uint(i)%32))+uint32(_consts[47]))
fK=int32(uint32(fJ)>>(uint(g)%32))^lY
lZ= *_i32(a,uint32(fK&h<<(uint(i)%32))+uint32(_consts[47]))
fL=lU^(lZ^fE)^int32(uint32(fK)>>(uint(g)%32))
l2= *_i32(a,uint32(fL&h<<(uint(i)%32))+uint32(_consts[47]))
fM=int32(uint32(fL)>>(uint(g)%32))^l2
l3= *_i32(a,uint32(fM&h<<(uint(i)%32))+uint32(_consts[47]))
fN=int32(uint32(fM)>>(uint(g)%32))^l3
l4= *_i32(a,uint32(fN&h<<(uint(i)%32))+uint32(_consts[47]))
fO=int32(uint32(fN)>>(uint(g)%32))^l4
l5= *_i32(a,uint32(fO&h<<(uint(i)%32))+uint32(_consts[47]))
fP=lT^(l5^fD)^int32(uint32(fO)>>(uint(g)%32))
l6= *_i32(a,uint32(fP&h<<(uint(i)%32))+uint32(_consts[47]))
fQ=int32(uint32(fP)>>(uint(g)%32))^l6
l7= *_i32(a,uint32(fQ&h<<(uint(i)%32))+uint32(_consts[47]))
fR=int32(uint32(fQ)>>(uint(g)%32))^l7
l8= *_i32(a,uint32(fR&h<<(uint(i)%32))+uint32(_consts[47]))
fS=int32(uint32(fR)>>(uint(g)%32))^l8
l9= *_i32(a,uint32(fS&h<<(uint(i)%32))+uint32(_consts[47]))
fT=lS^(l9^fF)^int32(uint32(fS)>>(uint(g)%32))
ma= *_i32(a,uint32(fT&h<<(uint(i)%32))+uint32(_consts[47]))
fU=int32(uint32(fT)>>(uint(g)%32))^ma
mb= *_i32(a,uint32(fU&h<<(uint(i)%32))+uint32(_consts[47]))
fV=int32(uint32(fU)>>(uint(g)%32))^mb
mc= *_i32(a,uint32(fV&h<<(uint(i)%32))+uint32(_consts[47]))
fW=int32(uint32(fV)>>(uint(g)%32))^mc
md= *_i32(a,uint32(fW&h<<(uint(i)%32))+uint32(_consts[47]))
fX=lR^(md^fG)^int32(uint32(fW)>>(uint(g)%32))
me= *_i32(a,uint32(fX&h<<(uint(i)%32))+uint32(_consts[47]))
fY=int32(uint32(fX)>>(uint(g)%32))^me
mf= *_i32(a,uint32(fY&h<<(uint(i)%32))+uint32(_consts[47]))
fZ=int32(uint32(fY)>>(uint(g)%32))^mf
mg= *_i32(a,uint32(fZ&h<<(uint(i)%32))+uint32(_consts[47]))
f0=int32(uint32(fZ)>>(uint(g)%32))^mg
mh= *_i32(a,uint32(f0&h<<(uint(i)%32))+uint32(_consts[47]))
b4=Z+20
a9=al+b3*-20
b5=int32(uint32(f0)>>(uint(g)%32))^mh
goto aI
r:X=fg
al=fh
am=bZ
goto d
s:X=fi
al=fj
am=b1
goto d
t:X=fl
al=fm
am=b2
goto d
a9:Z=X
fC=am
fD=E
fE=E
fF=E
fG=E
goto bb
aJ:y=b4
f1=a9
b6=b5
bc:mi=int32(*_u8(a,uint32(y)))
L=255
F=2
mj= *_i32(a,uint32((mi^b6)&L<<(uint(F)%32))+uint32(_consts[47]))
z=8
f2=mj^int32(uint32(b6)>>(uint(z)%32))
mk=int32(*_u8(a,uint32(y+1)))
ml= *_i32(a,uint32((mk^f2)&L<<(uint(F)%32))+uint32(_consts[47]))
f3=int32(uint32(f2)>>(uint(z)%32))^ml
mm=int32(*_u8(a,uint32(y+F)))
mn= *_i32(a,uint32((mm^f3)&L<<(uint(F)%32))+uint32(_consts[47]))
f4=int32(uint32(f3)>>(uint(z)%32))^mn
mo=int32(*_u8(a,uint32(y+3)))
mp= *_i32(a,uint32((mo^f4)&L<<(uint(F)%32))+uint32(_consts[47]))
f5=int32(uint32(f4)>>(uint(z)%32))^mp
mq=int32(*_u8(a,uint32(y+4)))
mr= *_i32(a,uint32((mq^f5)&L<<(uint(F)%32))+uint32(_consts[47]))
f6=int32(uint32(f5)>>(uint(z)%32))^mr
ms=int32(*_u8(a,uint32(y+5)))
mt= *_i32(a,uint32((ms^f6)&L<<(uint(F)%32))+uint32(_consts[47]))
f7=int32(uint32(f6)>>(uint(z)%32))^mt
mu=int32(*_u8(a,uint32(y+6)))
mv= *_i32(a,uint32((mu^f7)&L<<(uint(F)%32))+uint32(_consts[47]))
f8=int32(uint32(f7)>>(uint(z)%32))^mv
f9=7
mw=int32(*_u8(a,uint32(y+f9)))
mx= *_i32(a,uint32((mw^f8)&L<<(uint(F)%32))+uint32(_consts[47]))
ga=int32(uint32(f8)>>(uint(z)%32))^mx
gb=y+z
b7=f1-z
if uint32(f9)<uint32(b7){y=gb
f1=b7
b6=ga
goto bc
}
N=gb
O=b7
ba=ga
goto aK
ae:mS= *_i32(a,uint32(l0)+108)
R=mS
goto ap
af: *_i32(a,uint32(l0)+uint32(_consts[56]))=2
if ap!=0{goto bd
}
be:ce= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+uint32(_consts[57]))=ce
*_i32(a,uint32(l0)+108)=ce
ci=ce
goto ao
bd:mT= *_i32(a,uint32(l0)+56)
mU= *_i32(a,uint32(ao))
base.MemoryCopy(m,mT,mU-ap,ap)
goto be
ag:gh= *_i32(a,uint32(l0)+56)
base.MemoryCopy(m,gh,ap+gh,cg)
goto ah
ai: *_i32(a,uint32(l0)+uint32(_consts[56]))=gi+1
goto aj
ak:mX= *_i32(a,uint32(l0)+56)
mY= *_i32(a,uint32(l0))
mZ= *_i32(a,uint32(mY))
base.MemoryCopy(m,mX+ch,mZ-Q,Q)
goto al
am:gm=Q
goto an
aq: *_i32(a,uint32(l0)+uint32(_consts[58]))=R
goto ar
bf:return 0
as:switch l1{case 0,4:goto u
default:}
m3= *_i32(a,uint32(l0))
m4= *_i32(a,uint32(m3)+4)
if m4!=0{goto u
}
m5= *_i32(a,uint32(l0)+92)
if R==m5{return 1
}
u:m6= *_i32(a,uint32(l0)+60)
bc=m6-R
m7= *_i32(a,uint32(l0))
m8= *_i32(a,uint32(m7)+4)
if uint32(m8)<=uint32(bc){aI=bc
aJ=R
goto h
}
gn= *_i32(a,uint32(l0)+92)
bd= *_i32(a,uint32(l0)+44)
if gn<bd{aI=bc
aJ=R
goto h
}
cj=R-bd
*_i32(a,uint32(l0)+108)=cj
*_i32(a,uint32(l0)+92)=gn-bd
if cj!=0{goto bg
}
bh:gq= *_i32(a,uint32(l0)+uint32(_consts[56]))
if uint32(gq)<=1{goto bi
}
bj:m9= *_i32(a,uint32(l0)+44)
gr=m9+bc
be= *_i32(a,uint32(l0)+108)
na= *_i32(a,uint32(l0)+uint32(_consts[57]))
if uint32(na)<=uint32(be){aI=gr
aJ=be
goto h
}
*_i32(a,uint32(l0)+uint32(_consts[57]))=be
aI=gr
aJ=be
h:v= *_i32(a,uint32(l0))
ck= *_i32(a,uint32(v)+4)
if uint32(aI)<uint32(ck){goto bk
}
b=ck
bl:if b!=0{goto bm
}
aR=aJ
bn:pu= *_i32(a,uint32(l0)+uint32(_consts[58]))
if uint32(pu)<uint32(aR){goto bo
}
bp:c0= *_i32(a,uint32(l0)+92)
br=aR-c0
i7=65535
pv= *_i32(a,uint32(l0)+12)
pw= *_i32(a,uint32(l0)+uint32(_consts[52]))
i8=pv-int32(uint32(pw+42)>>3)
if uint32(i7)<=uint32(i8){goto bq
}
ax=i8
br:i9= *_i32(a,uint32(l0)+44)
if uint32(ax)<uint32(i9){goto bs
}
ja=i9
bt:if uint32(br)<uint32(ja){goto bu
}
bv:if uint32(br)<uint32(ax){goto bw
}
I=ax
bx:jb=0
if l1!=4{ay=jb
goto v
}
pz= *_i32(a,uint32(l0))
pA= *_i32(a,uint32(pz)+4)
if pA!=0{ay=jb
goto v
}
ay=base.B2i32(uint32(br)<=uint32(ax))
v:pB= *_i32(a,uint32(l0)+56)
bt= *_i32(a,uint32(l0)+uint32(_consts[52]))
if 14<=bt{goto by
}
pG=int32(*_u16(a,uint32(l0)+uint32(_consts[53])))
ji=int32(int64(pG)|int64(ay<<(uint(bt)%32)))
*_u16(a,uint32(l0)+uint32(_consts[53]))=uint16(ji)
c1=ji
bu=bt+3
bz: *_i32(a,uint32(l0)+uint32(_consts[52]))=bu
if 9<=bu{goto bA
}
if bu<=0{goto w
}
jm= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=jm+1
pK= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(jm+pK))=uint8(c1)
w:c2=0
*_u16(a,uint32(l0)+uint32(_consts[53]))=uint16(c2)
pL= *_i32(a,uint32(l0)+uint32(_consts[52]))
*_i32(a,uint32(l0)+uint32(_consts[52]))=c2
jn= *_i32(a,uint32(l0)+20)
az=1
*_i32(a,uint32(l0)+20)=jn+az
*_i32(a,uint32(l0)+uint32(_consts[54]))=(pL-az)&7+az
pM= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(jn+pM))=uint8(I)
jo= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=jo+az
pN= *_i32(a,uint32(l0)+8)
jp=8
pO=int32(uint32(I)>>(uint(jp)%32))
*_u8(a,uint32(jo+pN))=uint8(pO)
jq= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=jq+az
pP= *_i32(a,uint32(l0)+8)
jr=I^65535
*_u8(a,uint32(jq+pP))=uint8(jr)
js= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=js+az
pQ= *_i32(a,uint32(l0)+8)
pR=int32(uint32(jr)>>(uint(jp)%32))
*_u8(a,uint32(js+pQ))=uint8(pR)
if I==c2{goto x
}
if I==0{goto x
}
pS= *_i32(a,uint32(l0)+8)
pT= *_i32(a,uint32(l0)+20)
base.MemoryCopy(m,pS+pT,pB+c0,I)
x:pU= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=pU+I
pV= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(l0)+92)=pV+I
J= *_i32(a,uint32(l0))
d= *_i32(a,uint32(J)+28)
jt= *_i32(a,uint32(d)+uint32(_consts[52]))
if jt==16{goto bB
}
if jt<8{goto bC
}
jy= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=jy+1
p0= *_i32(a,uint32(d)+8)
p1=int32(*_u8(a,uint32(d)+uint32(_consts[53])))
*_u8(a,uint32(jy+p0))=uint8(p1)
p2=int32(*_u8(a,uint32(d)+uint32(_consts[55])))
*_u16(a,uint32(d)+uint32(_consts[53]))=uint16(p2)
p3= *_i32(a,uint32(d)+uint32(_consts[52]))
jz=p3-8
bD: *_i32(a,uint32(d)+uint32(_consts[52]))=jz
bC:jA= *_i32(a,uint32(d)+20)
jB= *_i32(a,uint32(J)+16)
if uint32(jA)<uint32(jB){goto bE
}
C=jB
bF:if C==0{goto y
}
if C!=0{goto bG
}
bH:p6= *_i32(a,uint32(J)+12)
*_i32(a,uint32(J)+12)=p6+C
p7= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=p7+C
p8= *_i32(a,uint32(J)+20)
*_i32(a,uint32(J)+20)=p8+C
p9= *_i32(a,uint32(J)+16)
*_i32(a,uint32(J)+16)=p9-C
jC= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=jC-C
if C!=jC{goto y
}
qa= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+16)=qa
y:if ay==0{goto bf
}
jD=2
goto at
bg:gp= *_i32(a,uint32(l0)+56)
base.MemoryCopy(m,gp,bd+gp,cj)
goto bh
bi: *_i32(a,uint32(l0)+uint32(_consts[56]))=gq+1
goto bj
bk:b=aI
goto bl
bm: *_i32(a,uint32(v)+4)=ck-b
nb= *_i32(a,uint32(l0)+56)
n=nb+aJ
if b!=0{goto bI
}
bJ:nd= *_i32(a,uint32(v)+28)
ne= *_i32(a,uint32(nd)+24)
switch ne-1{case 0:goto bK
case 1:goto bL
default:}
z:pq= *_i32(a,uint32(v))
*_i32(a,uint32(v))=pq+b
pr= *_i32(a,uint32(v)+8)
*_i32(a,uint32(v)+8)=pr+b
ps= *_i32(a,uint32(l0)+108)
i3=ps+b
*_i32(a,uint32(l0)+108)=i3
pt= *_i32(a,uint32(l0)+44)
i4= *_i32(a,uint32(l0)+uint32(_consts[57]))
i5=pt-i4
if uint32(b)<uint32(i5){goto bM
}
i6=i5
bN: *_i32(a,uint32(l0)+uint32(_consts[57]))=i6+i4
aR=i3
goto bn
bI:nc= *_i32(a,uint32(v))
base.MemoryCopy(m,n,nc,b)
goto bJ
bL:nZ= *_i32(a,uint32(v)+48)
G=0
if n==G{goto bO
}
bj=nZ^ -1
if 23<=uint32(b){goto bP
}
cQ=n
bp=b
cR=bj
bQ:if 8<=uint32(bp){goto bR
}
T=cQ
U=bp
bq=cR
bS:if U==0{V=bq
goto b
}
pc=int32(*_u8(a,uint32(T)))
pd= *_i32(a,uint32((pc^bq)&255<<2)+uint32(_consts[47]))
cU=pd^int32(uint32(bq)>>8)
if U==1{V=cU
goto b
}
pe=int32(*_u8(a,uint32(T)+1))
i1=2
pf= *_i32(a,uint32((pe^cU)&255<<(uint(i1)%32))+uint32(_consts[47]))
cV=pf^int32(uint32(cU)>>8)
if U==i1{V=cV
goto b
}
pg=int32(*_u8(a,uint32(T)+2))
ph= *_i32(a,uint32((pg^cV)&255<<2)+uint32(_consts[47]))
cW=ph^int32(uint32(cV)>>8)
if U==3{V=cW
goto b
}
pi=int32(*_u8(a,uint32(T)+3))
pj= *_i32(a,uint32((pi^cW)&255<<2)+uint32(_consts[47]))
cX=pj^int32(uint32(cW)>>8)
if U==4{V=cX
goto b
}
pk=int32(*_u8(a,uint32(T)+4))
pl= *_i32(a,uint32((pk^cX)&255<<2)+uint32(_consts[47]))
cY=pl^int32(uint32(cX)>>8)
if U==5{V=cY
goto b
}
pm=int32(*_u8(a,uint32(T)+5))
pn= *_i32(a,uint32((pm^cY)&255<<2)+uint32(_consts[47]))
cZ=pn^int32(uint32(cY)>>8)
if U==6{V=cZ
goto b
}
po=int32(*_u8(a,uint32(T)+6))
pp= *_i32(a,uint32((po^cZ)&255<<2)+uint32(_consts[47]))
V=pp^int32(uint32(cZ)>>8)
b:i2=V^ -1
bT: *_i32(a,uint32(v)+48)=i2
goto z
bK:gs= *_i32(a,uint32(v)+48)
aq=gs&65535
ar=int32(uint32(gs)>>16)
if b==1{goto bU
}
if n!=0{goto bV
}
h2=1
bW:cK=h2
A: *_i32(a,uint32(v)+48)=cK
goto z
bU:nf=int32(*_u8(a,uint32(n)))
cl=aq+nf
if 65520<uint32(cl){goto bX
}
cm=cl
bY:gt=cm+ar
gu=gt<<16
if 65520<uint32(gt){goto bZ
}
gv=gu
b0:cK=gv|cm
goto A
bX:cm=cl-65521
goto bY
bZ:gv=gu+983040
goto b0
bV:if 16<=uint32(b){goto b1
}
if b==0{aL=aq
cB=ar
goto B
}
hk=b&3
if hk==0{goto b2
}
hl=b
cv=n
hm=aq
hn=ar
ho=hk
b3:cw=1
hp=cv+cw
hq=hl-cw
nM=int32(*_u8(a,uint32(cv)))
cx=hm+nM
hr=cx+hn
hs=ho-cw
if hs!=0{hl=hq
cv=hp
hm=cx
hn=hr
ho=hs
goto b3
}
ht=hq
hu=hp
cy=cx
cz=hr
b4:if uint32(b)<4{aL=cy
cB=cz
goto B
}
hv=ht
at=hu
hw=cy
hx=cz
b5:nN=int32(*_u8(a,uint32(at)))
hy=hw+nN
nO=int32(*_u8(a,uint32(at+1)))
hz=hy+nO
nP=int32(*_u8(a,uint32(at+2)))
hA=hz+nP
nQ=int32(*_u8(a,uint32(at+3)))
cA=hA+nQ
hB=cA+(hA+(hz+(hx+hy)))
hC=4
hD=hv-hC
if hD!=0{hv=hD
at=at+hC
hw=cA
hx=hB
goto b5
}
aL=cA
cB=hB
B:hE=65521
nR=base.I32_rem_u_s(cB,hE)
if 65520<uint32(aL){goto b6
}
hF=aL
b7:cK=nR<<16|hF
goto A
C:h2=h1<<16|h0
goto bW
i:hZ=65521
nX=base.I32_rem_u_s(cJ,hZ)
nY=base.I32_rem_u_s(cI,hZ)
h0=nY
h1=nX
goto C
D:if uint32(aK)<4{cI=cF
cJ=cG
goto i
}
hQ=hO
au=hP
hR=cF
hS=cG
b8:nT=int32(*_u8(a,uint32(au)))
hT=hR+nT
nU=int32(*_u8(a,uint32(au+1)))
hU=hT+nU
nV=int32(*_u8(a,uint32(au+2)))
hV=hU+nV
nW=int32(*_u8(a,uint32(au+3)))
cH=hV+nW
hW=cH+(hV+(hU+(hS+hT)))
hX=4
hY=hQ-hX
if hY!=0{hQ=hY
au=au+hX
hR=cH
hS=hW
goto b8
}
cI=cH
cJ=hW
goto i
b9:hG=aK
cC=cs
hH=ct
hI=cu
hJ=hj
ca:cD=1
hK=cC+cD
hL=hG-cD
nS=int32(*_u8(a,uint32(cC)))
cE=hH+nS
hM=cE+hI
hN=hJ-cD
if hN!=0{hG=hL
cC=hK
hH=cE
hI=hM
hJ=hN
goto ca
}
hO=hL
hP=hK
cF=cE
cG=hM
goto D
b1:if 5552<=uint32(b){goto cb
}
gU=n
gV=b
gW=aq
gX=ar
cc:p=gU
gY=gV
gZ=gW
g0=gX
cd:nw=int32(*_u8(a,uint32(p)))
g1=gZ+nw
nx=int32(*_u8(a,uint32(p+1)))
g2=g1+nx
ny=int32(*_u8(a,uint32(p+2)))
g3=g2+ny
nz=int32(*_u8(a,uint32(p+3)))
g4=g3+nz
nA=int32(*_u8(a,uint32(p+4)))
g5=g4+nA
nB=int32(*_u8(a,uint32(p+5)))
g6=g5+nB
nC=int32(*_u8(a,uint32(p+6)))
g7=g6+nC
nD=int32(*_u8(a,uint32(p+7)))
g8=g7+nD
nE=int32(*_u8(a,uint32(p+8)))
g9=g8+nE
nF=int32(*_u8(a,uint32(p+9)))
ha=g9+nF
nG=int32(*_u8(a,uint32(p+10)))
hb=ha+nG
nH=int32(*_u8(a,uint32(p+11)))
hc=hb+nH
nI=int32(*_u8(a,uint32(p+12)))
hd=hc+nI
nJ=int32(*_u8(a,uint32(p+13)))
he=hd+nJ
nK=int32(*_u8(a,uint32(p+14)))
hf=he+nK
hg=15
nL=int32(*_u8(a,uint32(p+hg)))
bh=hf+nL
cr=g1+g0+g2+g3+g4+g5+g6+g7+g8+g9+ha+hb+hc+hd+he+hf+bh
hh=16
hi=p+hh
bi=gY-hh
if uint32(hg)<uint32(bi){p=hi
gY=bi
gZ=bh
g0=cr
goto cd
}
if bi==0{cI=bh
cJ=cr
goto i
}
cs=hi
aK=bi
ct=bh
cu=cr
ce:hj=aK&3
if hj!=0{goto b9
}
hO=aK
hP=cs
cF=ct
cG=cu
goto D
cb:cn=n
gw=b
gx=aq
gy=ar
cf:gz=gx
gA=gy
co=0
cg:r=cn+co
ng=int32(*_u8(a,uint32(r)))
gB=gz+ng
nh=int32(*_u8(a,uint32(r+1)))
gC=gB+nh
ni=int32(*_u8(a,uint32(r+2)))
gD=gC+ni
nj=int32(*_u8(a,uint32(r+3)))
gE=gD+nj
nk=int32(*_u8(a,uint32(r+4)))
gF=gE+nk
nl=int32(*_u8(a,uint32(r+5)))
gG=gF+nl
nm=int32(*_u8(a,uint32(r+6)))
gH=gG+nm
nn=int32(*_u8(a,uint32(r+7)))
gI=gH+nn
no=int32(*_u8(a,uint32(r+8)))
gJ=gI+no
np=int32(*_u8(a,uint32(r+9)))
gK=gJ+np
nq=int32(*_u8(a,uint32(r+10)))
gL=gK+nq
nr=int32(*_u8(a,uint32(r+11)))
gM=gL+nr
ns=int32(*_u8(a,uint32(r+12)))
gN=gM+ns
nt=int32(*_u8(a,uint32(r+13)))
gO=gN+nt
nu=int32(*_u8(a,uint32(r+14)))
gP=gO+nu
nv=int32(*_u8(a,uint32(r+15)))
cp=gP+nv
gQ=gB+gA+gC+gD+gE+gF+gG+gH+gI+gJ+gK+gL+gM+gN+gO+gP+cp
gR=co+16
if gR!=5552{gz=cp
gA=gQ
co=gR
goto cg
}
gS=65521
bf=base.I32_rem_u_s(gQ,gS)
bg=base.I32_rem_u_s(cp,gS)
gT=5552
cq=cn+gT
as=gw-gT
if 5551<uint32(as){cn=cq
gw=as
gx=bg
gy=bf
goto cf
}
if as==0{h0=bg
h1=bf
goto C
}
if uint32(as)<16{cs=cq
aK=as
ct=bg
cu=bf
goto ce
}
gU=cq
gV=as
gW=bg
gX=bf
goto cc
b2:ht=b
hu=n
cy=aq
cz=ar
goto b4
b6:hF=aL-hE
goto b7
bO:i2=0
goto bT
bP:if n&3==0{aa=n
av=b
aw=bj
goto e
}
n0=int32(*_u8(a,uint32(n)))
n1= *_i32(a,uint32((n0^bj)&255<<2)+uint32(_consts[47]))
cL=n1^int32(uint32(bj)>>8)
h3=1
h4=n+h3
h5=b-h3
if h5==0{goto E
}
if h4&3==0{goto E
}
n2=int32(*_u8(a,uint32(n)+1))
cM=2
n3= *_i32(a,uint32((n2^cL)&255<<(uint(cM)%32))+uint32(_consts[47]))
cN=n3^int32(uint32(cL)>>8)
h6=n+cM
h7=b-cM
if h7==0{goto F
}
if h6&3==0{goto F
}
n4=int32(*_u8(a,uint32(n)+2))
n5= *_i32(a,uint32((n4^cN)&255<<2)+uint32(_consts[47]))
cO=n5^int32(uint32(cN)>>8)
h8=3
h9=n+h8
ia=b-h8
if ia==0{goto G
}
if h9&3==0{goto G
}
n6=int32(*_u8(a,uint32(n)+3))
n7= *_i32(a,uint32((n6^cO)&255<<2)+uint32(_consts[47]))
ib=4
aa=n+ib
av=b-ib
aw=n7^int32(uint32(cO)>>8)
e:cP=base.I32_div_u_s(av,int32(20))
ic=cP-1
if ic==0{goto ch
}
id=aw
ab=aa
ie=G
ig=G
ih=G
ii=G
ij=ic
ci:n8= *_i32(a,uint32(ab))
bk=n8^id
aM=22
t=1020
n9= *_i32(a,uint32(int32(uint32(bk)>>(uint(aM)%32))&t)+uint32(_consts[48]))
aN=14
oa= *_i32(a,uint32(int32(uint32(bk)>>(uint(aN)%32))&t)+uint32(_consts[49]))
aO=6
ob= *_i32(a,uint32(int32(uint32(bk)>>(uint(aO)%32))&t)+uint32(_consts[50]))
aP=255
aQ=2
oc= *_i32(a,uint32(bk&aP<<(uint(aQ)%32))+uint32(_consts[51]))
ik=n9^(oa^(ob^oc))
od= *_i32(a,uint32(ab+16))
bl=od^ii
oe= *_i32(a,uint32(int32(uint32(bl)>>(uint(aM)%32))&t)+uint32(_consts[48]))
of= *_i32(a,uint32(int32(uint32(bl)>>(uint(aN)%32))&t)+uint32(_consts[49]))
og= *_i32(a,uint32(int32(uint32(bl)>>(uint(aO)%32))&t)+uint32(_consts[50]))
oh= *_i32(a,uint32(bl&aP<<(uint(aQ)%32))+uint32(_consts[51]))
il=oe^(of^(og^oh))
oi= *_i32(a,uint32(ab+12))
bm=oi^ih
oj= *_i32(a,uint32(int32(uint32(bm)>>(uint(aM)%32))&t)+uint32(_consts[48]))
ok= *_i32(a,uint32(int32(uint32(bm)>>(uint(aN)%32))&t)+uint32(_consts[49]))
ol= *_i32(a,uint32(int32(uint32(bm)>>(uint(aO)%32))&t)+uint32(_consts[50]))
om= *_i32(a,uint32(bm&aP<<(uint(aQ)%32))+uint32(_consts[51]))
im=oj^(ok^(ol^om))
on= *_i32(a,uint32(ab+8))
bn=on^ie
oo= *_i32(a,uint32(int32(uint32(bn)>>(uint(aM)%32))&t)+uint32(_consts[48]))
op= *_i32(a,uint32(int32(uint32(bn)>>(uint(aN)%32))&t)+uint32(_consts[49]))
oq= *_i32(a,uint32(int32(uint32(bn)>>(uint(aO)%32))&t)+uint32(_consts[50]))
or= *_i32(a,uint32(bn&aP<<(uint(aQ)%32))+uint32(_consts[51]))
in=oo^(op^(oq^or))
os= *_i32(a,uint32(ab+4))
bo=os^ig
ot= *_i32(a,uint32(int32(uint32(bo)>>(uint(aM)%32))&t)+uint32(_consts[48]))
ou= *_i32(a,uint32(int32(uint32(bo)>>(uint(aN)%32))&t)+uint32(_consts[49]))
ov= *_i32(a,uint32(int32(uint32(bo)>>(uint(aO)%32))&t)+uint32(_consts[50]))
ow= *_i32(a,uint32(bo&aP<<(uint(aQ)%32))+uint32(_consts[51]))
io=ot^(ou^(ov^ow))
ip=ij-1
if ip!=0{id=ik
ab=ab+20
ie=in
ig=io
ih=im
ii=il
ij=ip
goto ci
}
iq=20
ac=aa+cP*iq-iq
ir=ik
is=in
it=io
iu=im
iv=il
cj:ox= *_i32(a,uint32(ac)+16)
oy= *_i32(a,uint32(ac)+12)
oz= *_i32(a,uint32(ac)+8)
oA= *_i32(a,uint32(ac)+4)
oB= *_i32(a,uint32(ac))
iw=oB^ir
j=8
k=255
l=2
oC= *_i32(a,uint32(iw&k<<(uint(l)%32))+uint32(_consts[47]))
ix=int32(uint32(iw)>>(uint(j)%32))^oC
oD= *_i32(a,uint32(ix&k<<(uint(l)%32))+uint32(_consts[47]))
iy=int32(uint32(ix)>>(uint(j)%32))^oD
oE= *_i32(a,uint32(iy&k<<(uint(l)%32))+uint32(_consts[47]))
iz=int32(uint32(iy)>>(uint(j)%32))^oE
oF= *_i32(a,uint32(iz&k<<(uint(l)%32))+uint32(_consts[47]))
iA=oA^(oF^it)^int32(uint32(iz)>>(uint(j)%32))
oG= *_i32(a,uint32(iA&k<<(uint(l)%32))+uint32(_consts[47]))
iB=int32(uint32(iA)>>(uint(j)%32))^oG
oH= *_i32(a,uint32(iB&k<<(uint(l)%32))+uint32(_consts[47]))
iC=int32(uint32(iB)>>(uint(j)%32))^oH
oI= *_i32(a,uint32(iC&k<<(uint(l)%32))+uint32(_consts[47]))
iD=int32(uint32(iC)>>(uint(j)%32))^oI
oJ= *_i32(a,uint32(iD&k<<(uint(l)%32))+uint32(_consts[47]))
iE=oz^(oJ^is)^int32(uint32(iD)>>(uint(j)%32))
oK= *_i32(a,uint32(iE&k<<(uint(l)%32))+uint32(_consts[47]))
iF=int32(uint32(iE)>>(uint(j)%32))^oK
oL= *_i32(a,uint32(iF&k<<(uint(l)%32))+uint32(_consts[47]))
iG=int32(uint32(iF)>>(uint(j)%32))^oL
oM= *_i32(a,uint32(iG&k<<(uint(l)%32))+uint32(_consts[47]))
iH=int32(uint32(iG)>>(uint(j)%32))^oM
oN= *_i32(a,uint32(iH&k<<(uint(l)%32))+uint32(_consts[47]))
iI=oy^(oN^iu)^int32(uint32(iH)>>(uint(j)%32))
oO= *_i32(a,uint32(iI&k<<(uint(l)%32))+uint32(_consts[47]))
iJ=int32(uint32(iI)>>(uint(j)%32))^oO
oP= *_i32(a,uint32(iJ&k<<(uint(l)%32))+uint32(_consts[47]))
iK=int32(uint32(iJ)>>(uint(j)%32))^oP
oQ= *_i32(a,uint32(iK&k<<(uint(l)%32))+uint32(_consts[47]))
iL=int32(uint32(iK)>>(uint(j)%32))^oQ
oR= *_i32(a,uint32(iL&k<<(uint(l)%32))+uint32(_consts[47]))
iM=ox^(oR^iv)^int32(uint32(iL)>>(uint(j)%32))
oS= *_i32(a,uint32(iM&k<<(uint(l)%32))+uint32(_consts[47]))
iN=int32(uint32(iM)>>(uint(j)%32))^oS
oT= *_i32(a,uint32(iN&k<<(uint(l)%32))+uint32(_consts[47]))
iO=int32(uint32(iN)>>(uint(j)%32))^oT
oU= *_i32(a,uint32(iO&k<<(uint(l)%32))+uint32(_consts[47]))
iP=int32(uint32(iO)>>(uint(j)%32))^oU
oV= *_i32(a,uint32(iP&k<<(uint(l)%32))+uint32(_consts[47]))
cQ=ac+20
bp=av+cP*-20
cR=int32(uint32(iP)>>(uint(j)%32))^oV
goto bQ
E:aa=h4
av=h5
aw=cL
goto e
F:aa=h6
av=h7
aw=cN
goto e
G:aa=h9
av=ia
aw=cO
goto e
ch:ac=aa
ir=aw
is=G
it=G
iu=G
iv=G
goto cj
bR:A=cQ
iQ=bp
cS=cR
ck:oW=int32(*_u8(a,uint32(A)))
S=255
H=2
oX= *_i32(a,uint32((oW^cS)&S<<(uint(H)%32))+uint32(_consts[47]))
B=8
iR=oX^int32(uint32(cS)>>(uint(B)%32))
oY=int32(*_u8(a,uint32(A+1)))
oZ= *_i32(a,uint32((oY^iR)&S<<(uint(H)%32))+uint32(_consts[47]))
iS=int32(uint32(iR)>>(uint(B)%32))^oZ
o0=int32(*_u8(a,uint32(A+H)))
o1= *_i32(a,uint32((o0^iS)&S<<(uint(H)%32))+uint32(_consts[47]))
iT=int32(uint32(iS)>>(uint(B)%32))^o1
o2=int32(*_u8(a,uint32(A+3)))
o3= *_i32(a,uint32((o2^iT)&S<<(uint(H)%32))+uint32(_consts[47]))
iU=int32(uint32(iT)>>(uint(B)%32))^o3
o4=int32(*_u8(a,uint32(A+4)))
o5= *_i32(a,uint32((o4^iU)&S<<(uint(H)%32))+uint32(_consts[47]))
iV=int32(uint32(iU)>>(uint(B)%32))^o5
o6=int32(*_u8(a,uint32(A+5)))
o7= *_i32(a,uint32((o6^iV)&S<<(uint(H)%32))+uint32(_consts[47]))
iW=int32(uint32(iV)>>(uint(B)%32))^o7
o8=int32(*_u8(a,uint32(A+6)))
o9= *_i32(a,uint32((o8^iW)&S<<(uint(H)%32))+uint32(_consts[47]))
iX=int32(uint32(iW)>>(uint(B)%32))^o9
iY=7
pa=int32(*_u8(a,uint32(A+iY)))
pb= *_i32(a,uint32((pa^iX)&S<<(uint(H)%32))+uint32(_consts[47]))
iZ=int32(uint32(iX)>>(uint(B)%32))^pb
i0=A+B
cT=iQ-B
if uint32(iY)<uint32(cT){A=i0
iQ=cT
cS=iZ
goto ck
}
T=i0
U=cT
bq=iZ
goto bS
bM:i6=b
goto bN
bo: *_i32(a,uint32(l0)+uint32(_consts[58]))=aR
goto bp
bq:ax=i7
goto br
bs:ja=ax
goto bt
bu:bs=0
if l1==bs{bv=bs
goto f
}
if base.B2i32(l1==4)|base.B2i32(aR!=c0)==0{bv=bs
goto f
}
px= *_i32(a,uint32(l0))
py= *_i32(a,uint32(px)+4)
if py!=0{bv=bs
goto f
}
goto bv
bw:I=br
goto bx
by:pC=int32(*_u16(a,uint32(l0)+uint32(_consts[53])))
jc=int32(int64(pC)|int64(ay<<(uint(bt)%32)))
*_u16(a,uint32(l0)+uint32(_consts[53]))=uint16(jc)
jd= *_i32(a,uint32(l0)+20)
je=1
*_i32(a,uint32(l0)+20)=jd+je
pD= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(jd+pD))=uint8(jc)
jf= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=jf+je
pE= *_i32(a,uint32(l0)+8)
pF=int32(*_u8(a,uint32(l0)+uint32(_consts[55])))
*_u8(a,uint32(jf+pE))=uint8(pF)
jg= *_i32(a,uint32(l0)+uint32(_consts[52]))
jh=int32(uint32(ay&65535)>>(uint(16-jg)%32))
*_u16(a,uint32(l0)+uint32(_consts[53]))=uint16(jh)
c1=jh
bu=jg-13
goto bz
bA:jj= *_i32(a,uint32(l0)+20)
jk=1
*_i32(a,uint32(l0)+20)=jj+jk
pH= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(jj+pH))=uint8(c1)
jl= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=jl+jk
pI= *_i32(a,uint32(l0)+8)
pJ=int32(*_u8(a,uint32(l0)+uint32(_consts[55])))
*_u8(a,uint32(jl+pI))=uint8(pJ)
goto w
bB:ju= *_i32(a,uint32(d)+20)
jv=1
*_i32(a,uint32(d)+20)=ju+jv
pW= *_i32(a,uint32(d)+8)
pX=int32(*_u8(a,uint32(d)+uint32(_consts[53])))
*_u8(a,uint32(ju+pW))=uint8(pX)
jw= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=jw+jv
pY= *_i32(a,uint32(d)+8)
pZ=int32(*_u8(a,uint32(d)+uint32(_consts[55])))
*_u8(a,uint32(jw+pY))=uint8(pZ)
jx=0
*_u16(a,uint32(d)+uint32(_consts[53]))=uint16(jx)
jz=jx
goto bD
bE:C=jA
goto bF
bG:p4= *_i32(a,uint32(J)+12)
p5= *_i32(a,uint32(d)+16)
base.MemoryCopy(m,p4,p5,C)
goto bH
}
func Fn16419(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,ai,b,aj,ak,al,am,an,ao,ap,aq,ar,as,F,at,au int32
var av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK int32
var aL,h,s,aM,aN,aO,n,aP,aQ,f,aR,aS,G,i,g,H int32
var I,J,aT,d,aU,j,aV,K,aW,aX,L,aY,t,aZ,u,a0 int32
var a1,v,a2,w,o,a3,a4,a5,c,a6,a7,x,a8,p,N,O int32
var a9,ba,bb,e,bc,bd,be,P,bf,Q,bg,bh,R,bi,S,bj int32
var bk,bl,y,z,bm,A,bn,bo,bp,bq,br,T,bs,bt,bu,U int32
var V,W,bv,bw,bx,B,by,bz,bA,bB,X,bC,bD,C,bE,Y int32
var Z,bF,bG,q,bH,D,bI,bJ,bK,bL,bM,aa,bN,E,bO,bP int32
var bQ,bR,ab,bS,bT,bU,bV,bW,bX,k,ac,bY,bZ,ad,b0,b1 int32
var b2,b3,b4,b5,b6,ae,b7,b8,af,b9,ca,cb,cc,l,cd,ce int32
var cf,cg,ch,ci,ag,cj,ck,cl int32
var ah,cm,cn,co,cp int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aj,al,ao,ar,at,av,ay,aB,aE,aH,aK,aM,aP,aR,aV,bg
_,_,_,_,_,_,_,_,_,_,_,_,_,_=bj,bq,bs,bv,bA,bF,bO,bW,b0,b3,ca,cd,ch,ck
r=0
ai=m.G0
b=ai-256
m.G0=b
*_i64(a,uint32(b)+240)=0
*_i32(a,uint32(b)+236)=r
*_i32(a,uint32(b)+232)=r
aj=Fn17237(m,l0,9725605,r)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+224)=l1
al=Fn17237(m,l0,9743764,b+224)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l1)+2400)
*_i32(a,uint32(b)+208)=an
ao=Fn17237(m,l0,9770160,b+208)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=int32(*_u16(a,uint32(l1)+2408))
*_i32(a,uint32(b)+192)=aq
ar=Fn17237(m,l0,9723543,b+192)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
F= *_i32(a,uint32(l1)+2412)
if F== -1{goto k
}
*_i32(a,uint32(b)+176)=F
av=Fn17237(m,l0,9723569,b+176)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
l:ax= *_i32(a,uint32(l1)+2404)
*_i32(a,uint32(b)+160)=ax
ay=Fn17237(m,l0,9770028,b+160)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(l1)+2436)
*_i32(a,uint32(b)+144)=aA
aB=Fn17237(m,l0,9769886,b+144)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l1)+1856)
*_i32(a,uint32(b)+128)=aD
aE=Fn17237(m,l0,9770178,b+128)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(l1)+2416)
*_i32(a,uint32(b)+112)=aG
aH=Fn17237(m,l0,9770041,b+112)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l1)+2424)
*_i32(a,uint32(b)+96)=aJ
aK=Fn17237(m,l0,9769721,b+96)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
h= *_i32(a,uint32(l1)+2284)
if h!=0{goto m
}
n:aM=Fn17237(m,l0,9776780,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
f:b9= *_i32(a,uint32(l1)+2452)
if b9!=0{goto o
}
p:m.G0=b+256
return
a:return
k:at=Fn17237(m,l0,9727578,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto l
q:if s==0{goto r
}
aO= *_i32(a,uint32(s))
n=aO
s: *_i32(a,uint32(b)+80)=n
aP=Fn17237(m,l0,9769587,b+80)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if n==0{goto f
}
f=0
t: *_i32(a,uint32(b)+64)=f
aR=Fn17237(m,l0,9614725,b- -64)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
G=b+240
i=b+236
g=b+232
H=b+252
I=b+248
J=0
aT=m.G0
d=aT-80
m.G0=d
aU=m.G0
j=aU-16
m.G0=j
*_i64(a,uint32(j)+8)=0
ah=1000000000
aV=Fn37745(m,J,ah,j+8)
a=m.M
cm= *_i64(a,uint32(j)+8)
cn=base.I64_div_u_s(cm,ah)
m.G0=j+16
K=0
*_i32(a,uint32(d)+76)=K
if h==K{goto b
}
if G==0{goto b
}
if i==0{goto b
}
if g==0{goto b
}
if H==0{goto b
}
if I!=0{goto u
}
b:Fn17928(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn17929(m,9131380,957,8702495)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
L=0
Fn17930(m,20,786690,L,L)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
k=J
c:m.G0=d+80
ac= *_i32(a,uint32(b)+236)
if k!=1{goto v
}
bZ= *_i32(a,uint32(b)+252)
if bZ!=0{goto w
}
ad=9844351
x: *_i32(a,uint32(b+48))=ad
*_i32(a,uint32(b)+32)=f
*_i32(a,uint32(b)+36)=ac
cp= *_i64(a,uint32(b)+240)
*_i64(a,uint32(b)+40)=cp
b0=Fn17237(m,l0,9732816,b+32)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+16)=b2
b3=Fn17237(m,l0,9742250,b+16)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5= *_i32(a,uint32(b)+236)
Fn18829(m,b5,9127954,810)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
ae=811
y:b7= *_i32(a,uint32(b)+232)
Fn18829(m,b7,9127954,ae)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
af=f+1
if n!=af{f=af
goto t
}
goto f
m:s= *_i32(a,uint32(h))
if s!=0{goto q
}
goto n
r:n= -1
goto s
u:t= *_i32(a,uint32(h))
if t==0{goto d
}
if t==0{goto z
}
aZ= *_i32(a,uint32(t))
u=aZ
A:if u<=f{goto d
}
if f<0{goto d
}
if u!=0{goto B
}
d:Fn17928(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn17929(m,9131380,962,8702495)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
v=0
Fn17930(m,20,524550,v,v)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
k=v
goto c
B:w= *_i32(a,uint32(h))
o=0
if w==o{c=o
goto e
}
if f<0{c=o
goto e
}
a3= *_i32(a,uint32(w))
if a3<=f{c=o
goto e
}
a4= *_i32(a,uint32(w)+4)
a5= *_i32(a,uint32(a4+f<<2))
c=a5
e:if c==0{goto C
}
p=0
*_i32(a,uint32(i))=p
*_i32(a,uint32(g))=p
co= *_i64(a,uint32(c)+32)
*_i64(a,uint32(G))=cn-co
N= *_i32(a,uint32(c)+4)
if N!=0{goto D
}
E:ba= *_i32(a,uint32(c)+40)
*_i32(a,uint32(H))=base.B2i32(ba!=0)
bb= *_i32(a,uint32(c)+44)
*_i32(a,uint32(I))=bb
e=Fn17197(m,24127388)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if e==0{goto F
}
Q=int32(*_u16(a,uint32(c)))
if Q!=65037{goto G
}
R= *_i32(a,uint32(c)+4)
bi=int32(*_u8(a,uint32(c)+25))
*_i32(a,uint32(d)+52)=bi
*_i32(a,uint32(d)+48)=65037
if R!=0{goto H
}
S=9260975
I: *_i32(a,uint32(d)+56)=S
bj=Fn17237(m,e,9165900,d+48)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *_i32(a,uint32(c)+16)
if bl!=0{goto J
}
K:W=0
bv=Fn17237(m,e,9510803,W)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(c)+8)
if bx!=0{goto L
}
M:bD=int32(*_u8(a,uint32(c)+24))
C= *_i32(a,uint32(c)+28)
if C!=0{goto N
}
Z=0
O: *_i32(a,uint32(d)+4)=Z
*_i32(a,uint32(d))=bD
bF=Fn17237(m,e,9155810,d)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
P:q=Fn17205(m,e,3,0,d+76)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if q<0{goto g
}
D=Fn18826(m,q+1,9131380,1011)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
*_i32(a,uint32(g))=D
if D==0{goto g
}
bJ=Fn17207(m,e,D,q)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if 0<bJ{goto Q
}
Fn17928(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn17929(m,9131380,1015,8702495)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
aa=0
Fn17930(m,20,786691,aa,aa)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
g:E=e
h:bO=Fn17198(m,E)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *_i32(a,uint32(i))
Fn18829(m,bQ,9131380,1023)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
ab=0
*_i32(a,uint32(i))=ab
bS= *_i32(a,uint32(g))
Fn18829(m,bS,9131380,1025)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*_i32(a,uint32(g))=0
k=ab
goto c
z:u= -1
goto A
C:Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17929(m,9131380,967,8702495)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
x=0
Fn17930(m,20,524550,x,x)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
k=x
goto c
Q:bU= *_i32(a,uint32(g))
bV=0
*_u8(a,uint32(bU+q))=uint8(bV)
bW=Fn17198(m,e)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
k=1
goto c
D:O=Fn18840(m,N,9131380,974)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(i))=O
if O==0{E=p
goto h
}
goto E
F:Fn17928(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn17929(m,9131380,983,8702495)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
P=0
Fn17930(m,20,786691,P,P)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
E=p
goto h
G: *_i32(a,uint32(d)+64)=Q
bg=Fn17237(m,e,9165653,d- -64)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto P
H:S=R
goto I
J:y=4
z=0
R:bm= *_i32(a,uint32(c)+20)
A=bm+y
bn=int32(*_u16(a,uint32(A-4)))
bo=int32(*_u16(a,uint32(A-2)))
bp=int32(*_u16(a,uint32(A)))
*_i32(a,uint32(d)+40)=bp
*_i32(a,uint32(d)+36)=bo
*_i32(a,uint32(d)+32)=bn
bq=Fn17237(m,e,8432127,d+32)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
T= *_i32(a,uint32(c)+16)
if uint32(z)<uint32(T-1){goto S
}
U=T
T:V=z+1
if V!=U{y=y+6
z=V
goto R
}
goto K
S:bs=Fn17237(m,e,9510910,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(c)+16)
U=bu
goto T
L:B=W
U:by= *_i32(a,uint32(c)+12)
bz=int32(*_u8(a,uint32(by+B)))
*_i32(a,uint32(d)+16)=bz
bA=Fn17237(m,e,8432604,d+16)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
X=B+1
bC= *_i32(a,uint32(c)+8)
if X!=bC{B=X
goto U
}
goto M
N:if C==0{goto V
}
bE= *_i32(a,uint32(C))
Y=bE
W:Z=Y
goto O
V:Y= -1
goto W
v:Fn18829(m,ac,9127954,803)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
ae=804
goto y
w:ad=9512236
goto x
o:ca=Fn17237(m,l0,9358404,0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(l1)+2456)
if cc!=0{goto X
}
i:ck=Fn17237(m,l0,9843598,0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto p
X:l=0
Y:if l==0{goto j
}
if l&15!=0{goto j
}
cd=Fn17237(m,l0,9718050,0)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
j:cf= *_i32(a,uint32(l1)+2452)
cg=int32(*_u8(a,uint32(cf+l)))
*_i32(a,uint32(b))=cg
ch=Fn17237(m,l0,9360573,b)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
ag=l+1
cj= *_i32(a,uint32(l1)+2456)
if ag!=cj{l=ag
goto Y
}
goto i
goto i
}
func Fn17517(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,aD,d,aE,s,aF,aG,aH,N,aI,F,aJ,W,aK,X,Y int32
var aL,aM,Z,aN,aa,aO,ab,aP,f,O,ac,aQ,aR,aS,ad,aT int32
var aU,ae,G,aV,aW,aX,af,i,t,aY,aZ,a0,a1,a2,H,a3 int32
var a4,a5,a6,a7,a8,a9,ba,n,o,p,bb,bc,bd,q,be,bf int32
var bg,ag,bh,I,j,P,bi,bj,bk,bl,Q,bm,ah,bn,bo,bp int32
var bq,ai,u,J,br,bs,bt,v,bu,bv,bw,bx,by,bz,bA,bB int32
var bC,bD,bE,bF,aj,ak,bG,al,bH,bI,am,bJ,g,an,w,bK int32
var ao,bL,ap,aq,bM,bN,ar,bO,as,x,K,bP,bQ,bR,at,bS int32
var bT,R,bU,au,bV,av,k,bW,bX,bY,S,bZ,aw,b0,l,b1 int32
var ax,h,b2,b3,b4,T,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce int32
var cf,cg,ch,ci,ay,cj,ck,cl,U,cm,cn,co,az,cp,y,z int32
var A,cq,cr,cs,ct,cu,cv,c,cw,cx,cy,aA,cz,cA,B,V int32
var cB,cC,cD,cE,cF,cG,cH,aB,cI,cJ,cK,r,cL,cM,L,cN int32
var cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1,c2,C int32
var D,c3,c4,c5,E,c6,c7,aC,c8,c9,da,db,dc,e int32
b=0
aD=m.G0
d=aD-16
m.G0=d
aE= *_i32(a,uint32(l1)+8)
switch aE{case 0:goto n
case 1:goto o
case 2:goto p
case 3:goto q
default:case 5:goto r
}
Fn17928(m)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
Fn17929(m,9120591,1070,8472672)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
aC=0
Fn17930(m,46,154,aC,aC)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
e=b
b:m.G0=d+16
return e
s:c9= *_i32(a,uint32(K)+12)
Fn17053(m,c9,l,U)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
Fn18028(m,k)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
Fn18030(m,h)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
e=1
goto b
r:cv=m.G0
c=cv-16
m.G0=c
*_i32(a,uint32(c)+8)=0
cw= *_i32(a,uint32(l1)+8)
if cw!=5{goto t
}
cA= *_i32(a,uint32(l1)+4)
B= *_i32(a,uint32(cA)+4)
V=Fn17511(m,l0)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC= *_i32(a,uint32(V)+12)
cD=Fn17519(m,l1,cC)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD==0{E=b
goto e
}
cF=Fn17510(m,l1,0)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if cF==0{E=b
goto e
}
cH= *_i32(a,uint32(B)+36)
aB=0
cI=Fn18414(m,cH,aB,c+12,aB,c+8)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if cI<=0{E=b
goto e
}
cK= *_i32(a,uint32(c)+12)
r=Fn18826(m,cK,9128453,344)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM= *_i32(a,uint32(c)+8)
L=Fn18826(m,cM,9128453,345)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if r==0{C=r
D=b
goto f
}
if L==0{C=r
D=b
goto f
}
cO= *_i32(a,uint32(B)+36)
cP=Fn18414(m,cO,r,c+12,L,c+8)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if cP<=0{C=r
D=b
goto f
}
cR= *_i32(a,uint32(B)+12)
cS= *_i32(a,uint32(c)+12)
Fn17053(m,cR,r,cS)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU= *_i32(a,uint32(c)+8)
cV= *_i32(a,uint32(V)+16)
cW= *_i32(a,uint32(V)+20)
cX=Fn17502(m,c+4,c,L,cU,cV,cW,B,1)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX==0{goto u
}
cZ= *_i32(a,uint32(B)+32)
c0= *_i32(a,uint32(c)+4)
c1= *_i32(a,uint32(c))
Fn17053(m,cZ,c0,c1)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
C=0
D=1
f:Fn18829(m,C,9128453,362)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4= *_i32(a,uint32(c)+8)
Fn18831(m,L,c4,9128453,363)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
E=D
e:m.G0=c+16
e=E
goto b
q:ct=Fn17543(m,l0,l1,1)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
e=ct
goto b
p:an=0
*_i32(a,uint32(d)+8)=an
if l0!=0{goto v
}
w=an
w:bK= *_i32(a,uint32(l0))
ao=Fn19065(m,bK)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if ao==1059{goto x
}
ap=0
y:if ao==23{goto z
}
aq=ap
A:switch aq-1{case 0,1:goto B
default:}
Fn17928(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
Fn17929(m,9120591,57,8916501)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
ar=0
Fn17930(m,46,107,ar,ar)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
e=b
goto b
o:bd=m.G0
q=bd-16
m.G0=q
be= *_i32(a,uint32(l1)+8)
if be!=1{goto C
}
I= *_i32(a,uint32(l1)+4)
j= *_i32(a,uint32(I)+16)
P=Fn17511(m,l0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(P)+12)
bk=Fn17519(m,l1,bj)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk==0{g=b
goto c
}
Q= *_i32(a,uint32(I)+4)
bm= *_i32(a,uint32(Q))
if bm== -1{goto D
}
Fn17928(m)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
Fn17929(m,9128476,454,8472868)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
am=0
Fn17930(m,46,196,am,am)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
g=b
c:m.G0=q+16
e=g
goto b
n:if l0!=0{goto E
}
s=0
F:aF= *_i32(a,uint32(l1)+8)
if aF!=0{goto G
}
F= *_i32(a,uint32(l1)+4)
aJ= *_i32(a,uint32(l0))
W=Fn19065(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if W==1059{goto H
}
X=0
I:if W==23{goto J
}
Y=X
K:switch Y-1{case 0:goto L
case 1:goto M
default:}
Fn17928(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn17929(m,9120591,57,8916501)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Z=0
Fn17930(m,46,107,Z,Z)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
f=b
g:O= *_i32(a,uint32(F)+24)
if O!=0{goto N
}
if s==0{goto O
}
aS= *_i32(a,uint32(s))
ad=aS
P:aT= *_i32(a,uint32(F)+20)
if s==0{goto Q
}
aU= *_i32(a,uint32(s)+4)
ae=aU
R:G=Fn18623(m,ad,aT,ae)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if G==0{goto S
}
aW=Fn17948(m,G)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if 0<aW{i=G
goto k
}
af=0
n=G
o=af
p=af
d:Fn18622(m,n)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(F)+24)=0
Fn18829(m,p,9120591,583)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
e=o
goto b
E:s=l0+8
goto F
G:Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9120591,543,8472768)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
N=0
Fn17930(m,46,124,N,N)
a=m.M
aI=m.ExcPending
if aI==0{e=N
goto b
}
a:return 0
M:ab= *_i32(a,uint32(l0)+4)
if ab==0{f=b
goto g
}
aP= *_i32(a,uint32(ab)+12)
f=aP
goto g
L:aa= *_i32(a,uint32(l0)+4)
if aa==0{f=b
goto g
}
aO= *_i32(a,uint32(aa)+12)
f=aO
goto g
H:X=2
goto I
J:Y=1
goto K
k:t=0
aY= *_i32(a,uint32(f)+16)
aZ= *_i32(a,uint32(f)+20)
a0=Fn17953(m,i,t,d+4,aY,aZ)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0<=0{n=i
o=t
p=t
goto d
}
a2= *_i32(a,uint32(d)+4)
H=Fn18826(m,a2,9120591,568)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if H==0{goto T
}
a4= *_i32(a,uint32(f)+16)
a5= *_i32(a,uint32(f)+20)
a6=Fn17953(m,i,H,d+4,a4,a5)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6<=0{n=i
o=t
p=H
goto d
}
a8= *_i32(a,uint32(F)+12)
a9= *_i32(a,uint32(d)+4)
Fn17053(m,a8,H,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
n=i
o=1
p=0
goto d
N:ac=0
aQ=Fn17510(m,l1,ac)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=0{i=O
goto k
}
n=O
o=0
p=ac
goto d
O:ad=0
goto P
Q:ae=0
goto R
S:e=0
goto b
T:n=i
o=t
p=0
goto d
C:Fn17928(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn17929(m,9128476,430,8472868)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
ag=0
Fn17930(m,46,181,ag,ag)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
g=b
goto c
D: *_i32(a,uint32(Q))=2
ah=Fn17099(m,24143476)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(Q)+4)=ah
if ah==0{g=b
goto c
}
bo=Fn17510(m,l1,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo==0{g=b
goto c
}
if j==0{goto U
}
bq= *_i32(a,uint32(j))
ai=bq
V:if ai<=0{g=1
goto c
}
u=0
W:J=0
if j==J{v=J
goto i
}
if u<0{v=J
goto i
}
br= *_i32(a,uint32(j))
if br<=u{v=J
goto i
}
bs= *_i32(a,uint32(j)+4)
bt= *_i32(a,uint32(bs+u<<2))
v=bt
i:bu= *_i32(a,uint32(I)+20)
bv= *_i32(a,uint32(v)+8)
bw=Fn18399(m,bu,bv)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw<=0{goto l
}
by= *_i32(a,uint32(P)+16)
bz= *_i32(a,uint32(P)+20)
bA=Fn17507(m,q+12,q+8,by,bz,I,1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA==0{goto l
}
bC= *_i32(a,uint32(v)+4)
bD= *_i32(a,uint32(q)+12)
bE= *_i32(a,uint32(q)+8)
Fn17053(m,bC,bD,bE)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
aj=1
ak=u+aj
if j==0{goto X
}
bG= *_i32(a,uint32(j))
al=bG
Y:if ak<al{u=ak
goto W
}
g=aj
goto c
U:ai= -1
goto V
Z:g=0
goto c
l:goto Z
X:al= -1
goto Y
v:w=l0+8
goto w
B:as= *_i32(a,uint32(l0)+4)
if as==0{e=b
goto b
}
x= *_i32(a,uint32(as)+12)
if x==0{e=b
goto b
}
K= *_i32(a,uint32(l1)+4)
bP= *_i32(a,uint32(K)+16)
if bP==0{goto aa
}
bT= *_i32(a,uint32(K)+20)
switch bT-16{case 0:R=9240362
goto j
default:case 8:goto ab
case 16:goto ac
}
ad:Fn17928(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn17929(m,9120591,907,8472836)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
S=0
Fn17930(m,46,118,S,S)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
aw=0
y=aw
z=aw
A=S
h:Fn18028(m,y)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
Fn18829(m,A,9120591,942)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
Fn18030(m,z)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
e=0
goto b
x:ap=2
goto y
z:aq=1
goto A
aa:Fn17928(m)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17929(m,9120591,901,8472836)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
at=0
Fn17930(m,46,130,at,at)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
e=b
goto b
ae:b0= *_i32(a,uint32(x)+20)
l=Fn18826(m,b0+8,9120591,912)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if l==0{goto af
}
h=Fn18029(m)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if h==0{goto ag
}
Fn18088(m,h)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7= *_i32(a,uint32(K)+16)
b8=Fn18041(m,h,k,b7,0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8==0{goto m
}
ca= *_i32(a,uint32(x)+16)
cb= *_i32(a,uint32(x)+20)
cc=Fn18036(m,h,l,d+12,ca,cb)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if cc==0{goto m
}
ce= *_i32(a,uint32(d)+12)
cf=Fn18039(m,h,l+ce,d+8)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf!=0{goto ah
}
m:Fn17928(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
Fn17929(m,9120591,926,8472836)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
ay=0
Fn17930(m,46,159,ay,ay)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
y=k
z=h
A=l
goto h
j:if w==0{goto ai
}
bU= *_i32(a,uint32(w))
au=bU
aj:if w==0{goto ak
}
bV= *_i32(a,uint32(w)+4)
av=bV
al:k=Fn18049(m,au,R,av)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if k!=0{goto ae
}
goto ad
ac:R=9240375
goto j
ab:R=9240398
goto j
ai:au=0
goto aj
ak:av=0
goto al
af:ax=0
y=k
z=ax
A=ax
goto h
ag:Fn17928(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn17929(m,9120591,918,8472836)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
T=0
Fn17930(m,46,524294,T,T)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
y=k
z=T
A=l
goto h
ah:ck= *_i32(a,uint32(d)+12)
cl= *_i32(a,uint32(d)+8)
U=ck+cl
*_i32(a,uint32(d)+12)=U
cm= *_i32(a,uint32(x)+20)
if U==cm+8{goto s
}
Fn17928(m)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
Fn17929(m,9120591,931,8472836)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
az=0
Fn17930(m,46,159,az,az)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
y=k
z=h
A=l
goto h
t:Fn17928(m)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
Fn17929(m,9128453,327,8472799)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
aA=0
Fn17930(m,46,197,aA,aA)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
E=b
goto e
u:C=0
D=b
goto f
}
func Fn17610(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,ba,bb,bc,s,bd,be,bf,bg,j,G,H,ar,Q,bh,R int32
var as,S,T,bi,at,bj,au,t,U,bk,bl,bm,av,V,bn,bo int32
var bp,k,bq,l,b,br,bs,bt,aw,bu,ax,n,c,bv,bw,bx int32
var by,bz,bA,W,bB,u,bC,bD,bE,bF,bG,bH,ay,bI,az,f int32
var bJ,aA,aB,X,Y,bK,bL,bM,aC,o,bN,bO,aD,bP,aE,bQ int32
var bR,bS,Z,g,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,aF int32
var aG,v,I,b4,b5,b6,w,b7,b8,aa,d,b9,ca,cb,cc,aH int32
var cd,ab,ce,cf,cg,h,ch,aI,x,J,ci,cj,ck,y,aJ,aK int32
var aL,ac,p,ad,z,aM,ae,aN,aO,K,L,aP,aQ,cl,aR,aS int32
var cm,aT,aU,cn,af,A,co,aV,cp,cq,cr,aW,cs,ag,ct,cu int32
var cv,cw,cx,cy,cz,q,e,cA,aX,cB,aY,cC,ah,aZ,a0,cD int32
var cE,N,cF,cG,cH,ai,aj,cI,cJ,cK,B,cL,cM,cN,a1,cO int32
var cP,a2,cQ,O,a3,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1 int32
var c2,c3,c4,c5,c6,c7,c8,a4,c9,a5,i,da,db,C,D,P int32
var E,F,ak,al,am,an,ao,dc,a6,ap,a7,a8,dd,a9,aq,de int32
var df,dg,dh,di int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_=be,bo,bv,bz,bN,bR,bU,bZ,b1,b7,c0,c7,de,dg
r=0
ba=m.G0
bb=m.G4
if ba-bb<65536{goto v
}
bc=m.G0
m.G0=bc-32
s=Fn18742(m,l0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=Fn17932(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if l1!=0{l=l1
goto m
}
bg=m.G0
j=bg-16
m.G0=j
G=9285120
H=0
Fn37763(m)
a=m.M
ar=Fn37989(m,G,61)
a=m.M
if G==ar{goto w
}
Q=ar-G
bh=int32(*_u8(a,uint32(Q)+uint32(_consts[59])))
if bh!=0{t=H
goto d
}
R= *(*int32)(unsafe.Add(a,_consts[60]))
if R==0{t=H
goto d
}
as= *_i32(a,uint32(R))
if as==0{t=H
goto d
}
S=as
T=R+4
x:bi=Fn38000(m,G,S,Q)
a=m.M
if bi==0{goto y
}
z:au= *_i32(a,uint32(T))
if au!=0{S=au
T=T+4
goto x
}
t=H
d:U=t
A:if U!=0{goto B
}
bm=Fn37997(m,8785137)
a=m.M
av=bm+13
V=Fn18826(m,av,9132328,671)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if V==0{goto C
}
*_i32(a,uint32(j)+8)=8865303
*_i32(a,uint32(j)+4)=9440401
*_i32(a,uint32(j))=8785137
bo=Fn17239(m,V,av,8606163,j)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
k=V
n:m.G0=j+16
if k==0{goto D
}
bq=int32(*_u8(a,uint32(k)))
if bq!=0{l=k
goto m
}
ak=l3
al=1
am=k
an=r
ao=s
o:Fn18829(m,am,9132328,193)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
a6=ak
ap=al
a7=an
a8=ao
E:Fn17596(m,a7)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if a8!=0{goto F
}
a9=1
G:if a6&2!=0{goto H
}
aq=ap
I:if 0<aq{goto J
}
dg=Fn17935(m)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
p:di=m.G0
m.G0=di+32
return aq
v:base.Wasm_trap_unreachable()
for{}
a:return 0
m:b=Fn17595(m,l0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if b==0{C=l3
D=r
P=l
E=b
F=s
goto g
}
bs=Fn17597(m,b,l)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs<=0{goto K
}
n=m.G0
c=n+ -64
m.G0=c
if b==0{goto L
}
*_i32(a,uint32(c)+60)=0
bv=Fn17932(m)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx=Fn17593(m,b,0,8600648,n+-4)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz=Fn17933(m)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
W= *_i32(a,uint32(b)+24)
if 0<bx{goto M
}
bL=Fn18742(m,W)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
aC=base.B2i32(bL==0)
N:if aC!=0{goto O
}
o=l3& -24
P:bN=Fn17932(m)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if l2!=0{goto Q
}
R:aE=Fn17592(m,b,0,8865098)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if aE!=0{Z=aE
goto q
}
S:bR=Fn17933(m)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
i=1
b:m.G0=c- -64
da=Fn18742(m,l0)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
C=l3
D=i
P=l
E=b
F=da
g:if l1!=0{a6=C
ap=D
a7=E
a8=F
goto E
}
ak=C
al=D
am=P
an=E
ao=F
goto o
w:U=0
goto A
T:t=at+1
goto d
y:at=S+Q
bj=int32(*_u8(a,uint32(at)))
if bj==61{goto T
}
goto z
B:bk=Fn18840(m,U,9132328,652)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
k=bk
goto n
C:k=0
goto n
D:ak=l3
al=r
am=0
an=r
ao=s
goto o
K:if l3&16==0{C=l3
D=r
P=l
E=b
F=s
goto g
}
aw=Fn17921(m)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if aw<0{goto U
}
ax=8388607
V:C=l3
D=base.B2i32(ax&aw==114)
P=l
E=b
F=s
goto g
U:ax=2147483647
goto V
L:i=1
goto b
M:bB= *_i32(a,uint32(c)+60)
u=0
if W!=0{Y=W
goto r
}
bC=Fn19032(m,28161076,11602)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC==0{f=u
goto e
}
bE= *(*int32)(unsafe.Add(a,_consts[61]))
if bE==0{f=u
goto e
}
bF=Fn19032(m,28161084,11603)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF==0{f=u
goto e
}
bH= *(*int32)(unsafe.Add(a,_consts[62]))
if bH==0{f=u
goto e
}
ay= *(*int32)(unsafe.Add(a,_consts[63]))
if uint32(ay)<=255{goto W
}
az=0
X:f=az
e:bJ=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
aA=bJ&1
if aA!=0{goto Y
}
aB=f
Z:if f!=0{goto aa
}
X=aB
ab:if f!=0{Y=X
goto r
}
if aA==0{goto ac
}
Y=X
r: *_i32(a,uint32(Y)+160)=base.B2i32(u<bB)
ac:bK= *_i32(a,uint32(c)+60)
aC=base.B2i32(bK<=0)
goto N
W:bI= *_i32(a,uint32(ay<<3)+uint32(_consts[65]))
az=bI
goto X
Y:aB=28160908
goto Z
aa:X=f
goto ab
O:o=l3
goto P
q:g=Fn17591(m,b,Z)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if g==0{goto ad
}
b1=Fn17933(m)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if g==0{goto ae
}
b3= *_i32(a,uint32(g))
aF=b3
af:if aF<=0{i=1
goto b
}
aG=o&4
v=0
ag:I=0
if g==I{w=I
goto h
}
if v<0{w=I
goto h
}
b4= *_i32(a,uint32(g))
if b4<=v{w=I
goto h
}
b5= *_i32(a,uint32(g)+4)
b6= *_i32(a,uint32(b5+v<<2))
w=b6
h:b7=Fn17932(m)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
aa= *_i32(a,uint32(w)+8)
d= *_i32(a,uint32(w)+4)
b9=Fn19032(m,28160864,11123)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9==0{goto c
}
cb=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if cb&1==0{goto c
}
cc=Fn37997(m,d)
a=m.M
aH=Fn37984(m,d,46,cc+1)
a=m.M
if aH!=0{goto ah
}
cd=Fn37997(m,d)
a=m.M
ab=cd
ai:ce=Fn19032(m,28160872,11124)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce==0{goto i
}
cg= *(*int32)(unsafe.Add(a,_consts[67]))
if cg==0{goto i
}
h= *(*int32)(unsafe.Add(a,_consts[68]))
if h==0{goto aj
}
ch= *_i32(a,uint32(h))
aI=ch
ak:if aI<=0{goto s
}
x=0
al:J=0
if h==J{y=J
goto j
}
if x<0{y=J
goto j
}
ci= *_i32(a,uint32(h))
if ci<=x{y=J
goto j
}
cj= *_i32(a,uint32(h)+4)
ck= *_i32(a,uint32(cj+x<<2))
y=ck
j:aJ= *_i32(a,uint32(y)+4)
if ab==0{goto am
}
aK=int32(*_u8(a,uint32(aJ)))
if aK==0{goto an
}
aL=1
ac=aJ+aL
p=d
ad=ab-aL
z=aK
ao:aM=int32(*_u8(a,uint32(p)))
if z!=aM{K=p
L=z
goto k
}
if aM==0{K=p
L=z
goto k
}
if ad==0{K=p
L=z
goto k
}
ae=1
aN=p+ae
aO=int32(*_u8(a,uint32(ac)))
if aO!=0{ac=ac+ae
p=aN
ad=ad-ae
z=aO
goto ao
}
K=aN
L=0
k:aP=K
aQ=L
ap:cl=int32(*_u8(a,uint32(aP)))
aR=aQ-cl
aq:if aR!=0{goto ar
}
q=y
as:e=Fn18826(m,24,9132328,400)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if e!=0{goto at
}
au:if aG!=0{goto c
}
Fn17928(m)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
Fn17929(m,9132328,246,8708554)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
*_i32(a,uint32(c)+56)= -1
*_i32(a,uint32(c)+52)=aa
*_i32(a,uint32(c)+48)=d
Fn17930(m,14,109,9090896,n+-16)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c:if o&1!=0{goto t
}
c0=Fn17935(m)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
i= -1
goto b
Q:aD=Fn17592(m,b,0,l2)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if aD!=0{Z=aD
goto q
}
if o&32==0{goto S
}
goto R
ad:if o&4==0{goto av
}
bZ=Fn17933(m)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
i=0
goto b
av:bU=Fn17935(m)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
Fn17928(m)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Fn17929(m,9132328,127,9077712)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
*_i32(a,uint32(c))=Z
Fn17930(m,14,124,8607678,c)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
i=0
goto b
ae:aF= -1
goto af
aw:i=1
goto b
t:c7=Fn17933(m)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
a4=v+1
if g==0{goto ax
}
c9= *_i32(a,uint32(g))
a5=c9
ay:if a4<a5{v=a4
goto ag
}
goto aw
az:c2= *_i32(a,uint32(q)+16)
*_i32(a,uint32(q)+16)=c2+1
c3= *_i32(a,uint32(n+-4))
*(*int32)(unsafe.Add(a,_consts[69]))=c3
c4= *(*int32)(unsafe.Add(a,_consts[70]))
Fn19025(m,c4)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
Fn19439(m,ai)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
goto t
ah:ab=aH-d
goto ai
i:if o&8==0{goto aA
}
aB:if aG!=0{goto c
}
Fn17928(m)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
Fn17929(m,9132328,236,8708554)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
*_i32(a,uint32(c)+16)=d
Fn17930(m,14,113,8607893,n+-48)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
goto c
s:goto i
aj:aI= -1
goto ak
am:aR=0
goto aq
an:aP=d
aQ=0
goto ap
ar:aS=x+1
if h==0{goto aC
}
cm= *_i32(a,uint32(h))
aT=cm
aD:if aS<aT{x=aS
goto al
}
goto s
aC:aT= -1
goto aD
aA:aU=Fn17569(m,b,aa,8827907)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if aU!=0{goto aE
}
af=d
aF:A=Fn17630(m,0,af)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if A==0{ag=110
goto u
}
aV=Fn17631(m,A,8499872)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if aV==0{ag=112
goto u
}
cq=Fn17631(m,A,8828888)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
aW=Fn17609(m,A,d,aV,cq)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if aW!=0{q=aW
goto as
}
ag=0
u:Fn17629(m,A)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
Fn17928(m)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
Fn17929(m,9132328,291,8697979)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
*_i32(a,uint32(c)+36)=af
*_i32(a,uint32(c)+32)=d
Fn17930(m,14,ag,8607652,n+-32)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto aB
aE:af=aU
goto aF
at: *_i32(a,uint32(e))=q
aX=Fn18840(m,d,9132328,405)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
*_i32(a,uint32(e)+8)=aX
aY=Fn18840(m,aa,9132328,406)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
ah=0
*_i32(a,uint32(e)+20)=ah
*_i32(a,uint32(e)+12)=aY
*_i32(a,uint32(e)+4)=ah
if aX==ah{goto f
}
if aY==0{goto f
}
aZ= *_i32(a,uint32(q)+8)
if aZ==0{goto aG
}
a0=1
cD=m.T0[aZ].(func(*base.Module,int32,int32)int32)(m,e,b)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD<=0{O=a0
goto l
}
N=a0
aH:cF=Fn19032(m,28160872,11124)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if cF==0{O=N
goto l
}
cH= *(*int32)(unsafe.Add(a,_consts[67]))
if cH==0{O=N
goto l
}
ai= *(*int32)(unsafe.Add(a,_consts[69]))
if ai==0{goto aI
}
cJ=Fn19434(m,ai)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
B=cJ
aJ: *_i32(a,uint32(c)+60)=B
if B==0{goto aK
}
cL=Fn19448(m,B,e)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL!=0{goto az
}
Fn19439(m,B)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
a1=443
aL:Fn17928(m)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
Fn17929(m,9132328,a1,8499684)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
a2=0
Fn17930(m,14,524303,a2,a2)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
O=N
l:if O==0{goto f
}
a3= *_i32(a,uint32(q)+12)
if a3==0{goto f
}
m.T0[a3].(func(*base.Module,int32))(m,e)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
f:cS= *_i32(a,uint32(e)+8)
Fn18829(m,cS,9132328,463)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU= *_i32(a,uint32(e)+12)
Fn18829(m,cU,9132328,464)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
Fn18829(m,e,9132328,465)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
goto au
aG:N=0
goto aH
aI:aj=Fn19435(m)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if aj!=0{goto aM
}
aN:B=aj
goto aJ
aM: *_i32(a,uint32(aj)+24)=11125
goto aN
aK:a1=436
goto aL
ax:a5= -1
goto ay
F:a9=ap
goto G
H:aq=a9
goto I
J:de=Fn17933(m)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
goto p
goto p
}
func Fn18303(m*base.Module,l0 int32,l1 int32){a:=m.M
var ej,b,be,A,bf,bg,aG,bh,aH,bi,bj,bk,bl,aI,aJ,f int32
var g,bm,B,bn,bo,aK,bp,aL,bq,br,bs,bt,aM,aN,bu,c int32
var bv,bw,bx,by,aO,X,bz,aw,aP,bA,aQ,bB,bC,bD,bE,bF int32
var bG,bH,bI,bJ,bK,ek,el,em,en,eo,ep,eq,er,es,et,eu int32
var ev,ew,ex,ey,ez,eA,eB,eC,eD,h,bL,bM,bN,aR,bO,aS int32
var bP,bQ,bR,aT,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3 int32
var b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj int32
var ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,eE,eF,eG,eH int32
var eI,eJ,eK,eL,eM,eN int32
var C,aU,D,Y,Z,o,K,p,L,ax,q,aV,ay,ag,ah,aW int64
var cw,N,cx,O,cy,ai,cz,aj,cA,cB,ak,eO,cC,aX,aY,cD int64
var cE,cF,cG,cH,cI,cJ,eP,cK,cL,al,eQ,cM,cN,eR,cO,cP int64
var cQ,eS,cR,cS,cT,eT,eU,cU,cV,eV,cW,cX,eW,eX,E,aZ int64
var F,aa,ab,r,P,s,Q,az,t,a0,aA,am,an,a1,cY,R int64
var cZ,S,c0,ao,c1,ap,c2,c3,aq,eY,c4,a2,a3,c5,c6,c7 int64
var c8,c9,da,db,eZ,dc,dd,ar,e0,de,df,e1,dg,dh,di,e2 int64
var dj,dk,dl,e3,e4,dm,dn,e5,do,dp,e6,e7,G,u,as,H int64
var v,at,a4,T,w,ac,i,dq,d,dr,e,ad,a5,aB,a6,U int64
var ds,j,dt,k,aC,du,dv,l,dw,a7,a8,dx,dy,dz,dA,dB int64
var dC,dD,dE,dF,n,dG,dH,dI,dJ,dK,aD,dL,dM,dN,dO,dP int64
var dQ,dR,I,a9,J,ae,af,x,V,y,W,aE,z,ba,aF,au int64
var av,bb,dS,dT,dU,dV,dW,dX,e8,dY,bc,bd,dZ,d0,d1,d2 int64
var d3,d4,d5,e9,d6,d7,fa,d8,d9,fb,ea,eb,ec,fc,ed,ee int64
var fd,fe,ef,eg,ff,eh,ei,fg,fh int64
ej=m.G0
b=ej-48
m.G0=b
be= *_i32(a,uint32(l1)+12)
A=1
C=base.I64_extend_i32_s(be<<(uint(A)%32))
aU=base.I64_extend_i32_s(be)
bf= *_i32(a,uint32(l1)+16)
D=base.I64_extend_i32_s(bf)
bg= *_i32(a,uint32(l1)+8)
Y=base.I64_extend_i32_s(bg<<(uint(A)%32))
aG= *_i32(a,uint32(l1)+20)
Z=base.I64_extend_i32_s(aG<<(uint(A)%32))
bh= *_i32(a,uint32(l1)+4)
o=base.I64_extend_i32_s(bh<<(uint(A)%32))
aH= *_i32(a,uint32(l1)+24)
K=base.I64_extend_i32_s(aH)
bi= *_i32(a,uint32(l1))
p=base.I64_extend_i32_s(bi<<(uint(A)%32))
bj= *_i32(a,uint32(l1)+32)
bk=19
L=base.I64_extend_i32_s(bj*bk)
ax=base.I64_extend_i32_s(bj)
bl= *_i32(a,uint32(l1)+36)
aI=38
q=base.I64_extend_i32_s(bl*aI)
aJ= *_i32(a,uint32(l1)+28)
aV=base.I64_extend_i32_s(aJ<<(uint(A)%32))
ay=base.I64_extend_i32_s(aG)
ag=base.I64_extend_i32_s(bg)
ah=base.I64_extend_i32_s(aJ*aI)
aW=base.I64_extend_i32_s(aJ)
cw=o*C+ag*ag+p*D+ah*aW+L*base.I64_extend_i32_s(aH<<(uint(A)%32))+q*Z
N=33554432
cx=cw+N
O=26
cy=o*D+Y*aU+ay*p+L*aV+q*K+cx>>(uint(O)%64)
ai=16777216
cz=cy+ai
aj=25
cA=C*aU+D*Y+Z*o+K*p+L*ax+q*aV+cz>>(uint(aj)%64)
cB=cA+N
ak=4227858432
eO=cA-cB&ak
*_u32(a,uint32(l0)+24)=uint32(eO)
cC=base.I64_extend_i32_s(bh)
aX=base.I64_extend_i32_s(aH*bk)
aY=base.I64_extend_i32_s(bf<<(uint(A)%32))
cD=base.I64_extend_i32_s(bi)
cE=base.I64_extend_i32_s(aG*aI)*ay+cD*cD+aX*aY+C*ah+L*Y+o*q
cF=cE+N
cG=Z*aX+p*cC+D*ah+L*C+q*ag+cF>>(uint(O)%64)
cH=cG+ai
cI=p*ag+o*cC+aX*K+Z*ah+L*aY+q*C+cH>>(uint(aj)%64)
cJ=cI+N
eP=cI-cJ&ak
*_u32(a,uint32(l0)+8)=uint32(eP)
cK=Y*ay+D*C+o*K+p*aW+q*ax+cB>>(uint(O)%64)
cL=cK+ai
al=4261412864
eQ=cK-cL&al
*_u32(a,uint32(l0)+28)=uint32(eQ)
cM=p*aU+o*ag+K*ah+L*Z+q*D+cJ>>(uint(O)%64)
cN=cM+ai
eR=cM-cN&al
*_u32(a,uint32(l0)+12)=uint32(eR)
cO=base.I64_extend_i32_s(bl)
cP=K*Y+D*D+C*Z+o*aV+p*ax+q*cO+cL>>(uint(aj)%64)
cQ=cP+N
eS=cP-cQ&ak
*_u32(a,uint32(l0)+32)=uint32(eS)
cR= -67108864
cS=cw-cx&cR+cN>>(uint(aj)%64)
cT=cS+N
eT=cy-cz&al+int64(uint64(cT)>>(uint(O)%64))
*_u32(a,uint32(l0)+20)=uint32(eT)
eU=cS-cT&ak
*_u32(a,uint32(l0)+16)=uint32(eU)
cU=C*K+ay*aY+Y*aW+o*ax+p*cO+cQ>>(uint(O)%64)
cV=cU+ai
eV=cU-cV&al
*_u32(a,uint32(l0)+36)=uint32(eV)
cW=cE-cF&cR+cV>>(uint(aj)%64)*19
cX=cW+N
eW=cG-cH&al+int64(uint64(cX)>>(uint(O)%64))
*_u32(a,uint32(l0)+4)=uint32(eW)
eX=cW-cX&ak
*_u32(a,uint32(l0))=uint32(eX)
f=l0+80
g=l1+40
bm= *_i32(a,uint32(g)+12)
B=1
E=base.I64_extend_i32_s(bm<<(uint(B)%32))
aZ=base.I64_extend_i32_s(bm)
bn= *_i32(a,uint32(g)+16)
F=base.I64_extend_i32_s(bn)
bo= *_i32(a,uint32(g)+8)
aa=base.I64_extend_i32_s(bo<<(uint(B)%32))
aK= *_i32(a,uint32(g)+20)
ab=base.I64_extend_i32_s(aK<<(uint(B)%32))
bp= *_i32(a,uint32(g)+4)
r=base.I64_extend_i32_s(bp<<(uint(B)%32))
aL= *_i32(a,uint32(g)+24)
P=base.I64_extend_i32_s(aL)
bq= *_i32(a,uint32(g))
s=base.I64_extend_i32_s(bq<<(uint(B)%32))
br= *_i32(a,uint32(g)+32)
bs=19
Q=base.I64_extend_i32_s(br*bs)
az=base.I64_extend_i32_s(br)
bt= *_i32(a,uint32(g)+36)
aM=38
t=base.I64_extend_i32_s(bt*aM)
aN= *_i32(a,uint32(g)+28)
a0=base.I64_extend_i32_s(aN<<(uint(B)%32))
aA=base.I64_extend_i32_s(aK)
am=base.I64_extend_i32_s(bo)
an=base.I64_extend_i32_s(aN*aM)
a1=base.I64_extend_i32_s(aN)
cY=r*E+am*am+s*F+an*a1+Q*base.I64_extend_i32_s(aL<<(uint(B)%32))+t*ab
R=33554432
cZ=cY+R
S=26
c0=r*F+aa*aZ+aA*s+Q*a0+t*P+cZ>>(uint(S)%64)
ao=16777216
c1=c0+ao
ap=25
c2=E*aZ+F*aa+ab*r+P*s+Q*az+t*a0+c1>>(uint(ap)%64)
c3=c2+R
aq=4227858432
eY=c2-c3&aq
*_u32(a,uint32(f)+24)=uint32(eY)
c4=base.I64_extend_i32_s(bp)
a2=base.I64_extend_i32_s(aL*bs)
a3=base.I64_extend_i32_s(bn<<(uint(B)%32))
c5=base.I64_extend_i32_s(bq)
c6=base.I64_extend_i32_s(aK*aM)*aA+c5*c5+a2*a3+E*an+Q*aa+r*t
c7=c6+R
c8=ab*a2+s*c4+F*an+Q*E+t*am+c7>>(uint(S)%64)
c9=c8+ao
da=s*am+r*c4+a2*P+ab*an+Q*a3+t*E+c9>>(uint(ap)%64)
db=da+R
eZ=da-db&aq
*_u32(a,uint32(f)+8)=uint32(eZ)
dc=aa*aA+F*E+r*P+s*a1+t*az+c3>>(uint(S)%64)
dd=dc+ao
ar=4261412864
e0=dc-dd&ar
*_u32(a,uint32(f)+28)=uint32(e0)
de=s*aZ+r*am+P*an+Q*ab+t*F+db>>(uint(S)%64)
df=de+ao
e1=de-df&ar
*_u32(a,uint32(f)+12)=uint32(e1)
dg=base.I64_extend_i32_s(bt)
dh=P*aa+F*F+E*ab+r*a0+s*az+t*dg+dd>>(uint(ap)%64)
di=dh+R
e2=dh-di&aq
*_u32(a,uint32(f)+32)=uint32(e2)
dj= -67108864
dk=cY-cZ&dj+df>>(uint(ap)%64)
dl=dk+R
e3=c0-c1&ar+int64(uint64(dl)>>(uint(S)%64))
*_u32(a,uint32(f)+20)=uint32(e3)
e4=dk-dl&aq
*_u32(a,uint32(f)+16)=uint32(e4)
dm=E*P+aA*a3+aa*a1+r*az+s*dg+di>>(uint(S)%64)
dn=dm+ao
e5=dm-dn&ar
*_u32(a,uint32(f)+36)=uint32(e5)
do=c6-c7&dj+dn>>(uint(ap)%64)*19
dp=do+R
e6=c8-c9&ar+int64(uint64(dp)>>(uint(S)%64))
*_u32(a,uint32(f)+4)=uint32(e6)
e7=do-dp&aq
*_u32(a,uint32(f))=uint32(e7)
bu= *_i32(a,uint32(l1)+92)
c=1
G=base.I64_extend_i32_s(bu<<(uint(c)%32))
bv= *_i32(a,uint32(l1)+84)
u=base.I64_extend_i32_s(bv<<(uint(c)%32))
bw= *_i32(a,uint32(l1)+88)
as=base.I64_extend_i32_s(bw)
bx= *_i32(a,uint32(l1)+96)
H=base.I64_extend_i32_s(bx)
by= *_i32(a,uint32(l1)+80)
v=base.I64_extend_i32_s(by<<(uint(c)%32))
aO= *_i32(a,uint32(l1)+108)
X=38
at=base.I64_extend_i32_s(aO*X)
a4=base.I64_extend_i32_s(aO)
bz= *_i32(a,uint32(l1)+112)
aw=19
T=base.I64_extend_i32_s(bz*aw)
aP= *_i32(a,uint32(l1)+104)
bA= *_i32(a,uint32(l1)+116)
w=base.I64_extend_i32_s(bA*X)
aQ= *_i32(a,uint32(l1)+100)
ac=base.I64_extend_i32_s(aQ<<(uint(c)%32))
i=1
dq=(G*u+as*as+H*v+at*a4+T*base.I64_extend_i32_s(aP<<(uint(c)%32))+w*ac)<<(uint(i)%64)
d=33554432
dr=dq+d
e=26
ad=base.I64_extend_i32_s(bw<<(uint(c)%32))
a5=base.I64_extend_i32_s(bu)
aB=base.I64_extend_i32_s(aQ)
a6=base.I64_extend_i32_s(aO<<(uint(c)%32))
U=base.I64_extend_i32_s(aP)
ds=dr>>(uint(e)%64)+(u*H+ad*a5+aB*v+T*a6+w*U)<<(uint(i)%64)
j=16777216
dt=ds+j
k=25
aC=base.I64_extend_i32_s(bz)
du=dt>>(uint(k)%64)+(G*a5+H*ad+u*ac+v*U+T*aC+w*a6)<<(uint(i)%64)
dv=du+d
l=4227858432
bB=base.I32_wrap_i64(du-dv&l)
*_i32(a,uint32(l0)+144)=bB
dw=base.I64_extend_i32_s(by)
a7=base.I64_extend_i32_s(aP*aw)
a8=base.I64_extend_i32_s(bx<<(uint(c)%32))
dx=(base.I64_extend_i32_s(aQ*X)*aB+dw*dw+a7*a8+G*at+T*ad+u*w)<<(uint(i)%64)
dy=dx+d
dz=base.I64_extend_i32_s(bv)
dA=dy>>(uint(e)%64)+(a7*ac+v*dz+H*at+T*G+w*as)<<(uint(i)%64)
dB=dA+j
dC=dB>>(uint(k)%64)+(v*as+u*dz+a7*U+ac*at+T*a8+w*G)<<(uint(i)%64)
dD=dC+d
bC=base.I32_wrap_i64(dC-dD&l)
*_i32(a,uint32(l0)+128)=bC
dE=(ad*aB+H*G+u*U+v*a4+w*aC)<<(uint(i)%64)+dv>>(uint(e)%64)
dF=dE+j
n=4261412864
bD=base.I32_wrap_i64(dE-dF&n)
*_i32(a,uint32(l0)+148)=bD
dG=(v*a5+u*as+U*at+T*ac+w*H)<<(uint(i)%64)+dD>>(uint(e)%64)
dH=dG+j
bE=base.I32_wrap_i64(dG-dH&n)
*_i32(a,uint32(l0)+132)=bE
dI=base.I64_extend_i32_s(bA)
dJ=(U*ad+H*H+G*ac+u*a6+v*aC+w*dI)<<(uint(i)%64)+dF>>(uint(k)%64)
dK=dJ+d
bF=base.I32_wrap_i64(dJ-dK&l)
*_i32(a,uint32(l0)+152)=bF
aD= -67108864
dL=dq-dr&aD+dH>>(uint(k)%64)
dM=dL+d
bG=base.I32_wrap_i64(ds-dt&n+int64(uint64(dM)>>(uint(e)%64)))
*_i32(a,uint32(l0)+140)=bG
bH=base.I32_wrap_i64(dL-dM&l)
*_i32(a,uint32(l0)+136)=bH
dN=(G*U+aB*a8+ad*a4+u*aC+v*dI)<<(uint(i)%64)+dK>>(uint(e)%64)
dO=dN+j
bI=base.I32_wrap_i64(dN-dO&n)
*_i32(a,uint32(l0)+156)=bI
dP=19
dQ=dx-dy&aD+dO>>(uint(k)%64)*dP
dR=dQ+d
bJ=base.I32_wrap_i64(dA-dB&n+int64(uint64(dR)>>(uint(e)%64)))
*_i32(a,uint32(l0)+124)=bJ
bK=base.I32_wrap_i64(dQ-dR&l)
*_i32(a,uint32(l0)+120)=bK
ek= *_i32(a,uint32(l1)+40)
el= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+40)=ek+el
em= *_i32(a,uint32(l1)+44)
en= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+44)=em+en
eo= *_i32(a,uint32(l1)+48)
ep= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+48)=eo+ep
eq= *_i32(a,uint32(l1)+52)
er= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+52)=eq+er
es= *_i32(a,uint32(l1)+56)
et= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+56)=es+et
eu= *_i32(a,uint32(l1)+60)
ev= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+60)=eu+ev
ew= *_i32(a,uint32(l1)+64)
ex= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+64)=ew+ex
ey= *_i32(a,uint32(l1)+68)
ez= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0)+68)=ey+ez
eA= *_i32(a,uint32(l1)+72)
eB= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l0)+72)=eA+eB
eC= *_i32(a,uint32(l1)+76)
eD= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l0)+76)=eC+eD
h=l0+40
bL= *_i32(a,uint32(h)+12)
I=base.I64_extend_i32_s(bL<<(uint(c)%32))
a9=base.I64_extend_i32_s(bL)
bM= *_i32(a,uint32(h)+16)
J=base.I64_extend_i32_s(bM)
bN= *_i32(a,uint32(h)+8)
ae=base.I64_extend_i32_s(bN<<(uint(c)%32))
aR= *_i32(a,uint32(h)+20)
af=base.I64_extend_i32_s(aR<<(uint(c)%32))
bO= *_i32(a,uint32(h)+4)
x=base.I64_extend_i32_s(bO<<(uint(c)%32))
aS= *_i32(a,uint32(h)+24)
V=base.I64_extend_i32_s(aS)
bP= *_i32(a,uint32(h))
y=base.I64_extend_i32_s(bP<<(uint(c)%32))
bQ= *_i32(a,uint32(h)+32)
W=base.I64_extend_i32_s(bQ*aw)
aE=base.I64_extend_i32_s(bQ)
bR= *_i32(a,uint32(h)+36)
z=base.I64_extend_i32_s(bR*X)
aT= *_i32(a,uint32(h)+28)
ba=base.I64_extend_i32_s(aT<<(uint(c)%32))
aF=base.I64_extend_i32_s(aR)
au=base.I64_extend_i32_s(bN)
av=base.I64_extend_i32_s(aT*X)
bb=base.I64_extend_i32_s(aT)
dS=x*I+au*au+y*J+av*bb+W*base.I64_extend_i32_s(aS<<(uint(c)%32))+z*af
dT=dS+d
dU=x*J+ae*a9+aF*y+W*ba+z*V+dT>>(uint(e)%64)
dV=dU+j
dW=I*a9+J*ae+af*x+V*y+W*aE+z*ba+dV>>(uint(k)%64)
dX=dW+d
e8=dW-dX&l
*_u32(a,uint32(b)+24)=uint32(e8)
dY=base.I64_extend_i32_s(bO)
bc=base.I64_extend_i32_s(aS*aw)
bd=base.I64_extend_i32_s(bM<<(uint(c)%32))
dZ=base.I64_extend_i32_s(bP)
d0=base.I64_extend_i32_s(aR*X)*aF+dZ*dZ+bc*bd+I*av+W*ae+x*z
d1=d0+d
d2=af*bc+y*dY+J*av+W*I+z*au+d1>>(uint(e)%64)
d3=d2+j
d4=y*au+x*dY+bc*V+af*av+W*bd+z*I+d3>>(uint(k)%64)
d5=d4+d
e9=d4-d5&l
*_u32(a,uint32(b)+8)=uint32(e9)
d6=ae*aF+J*I+x*V+y*bb+z*aE+dX>>(uint(e)%64)
d7=d6+j
fa=d6-d7&n
*_u32(a,uint32(b)+28)=uint32(fa)
d8=y*a9+x*au+V*av+W*af+z*J+d5>>(uint(e)%64)
d9=d8+j
fb=d8-d9&n
*_u32(a,uint32(b)+12)=uint32(fb)
ea=base.I64_extend_i32_s(bR)
eb=V*ae+J*J+I*af+x*ba+y*aE+z*ea+d7>>(uint(k)%64)
ec=eb+d
fc=eb-ec&l
*_u32(a,uint32(b)+32)=uint32(fc)
ed=dS-dT&aD+d9>>(uint(k)%64)
ee=ed+d
fd=dU-dV&n+int64(uint64(ee)>>(uint(e)%64))
*_u32(a,uint32(b)+20)=uint32(fd)
fe=ed-ee&l
*_u32(a,uint32(b)+16)=uint32(fe)
ef=I*V+aF*bd+ae*bb+x*aE+y*ea+ec>>(uint(e)%64)
eg=ef+j
ff=ef-eg&n
*_u32(a,uint32(b)+36)=uint32(ff)
eh=d0-d1&aD+eg>>(uint(k)%64)*dP
ei=eh+d
fg=d2-d3&n+int64(uint64(ei)>>(uint(e)%64))
*_u32(a,uint32(b)+4)=uint32(fg)
fh=eh-ei&l
*_u32(a,uint32(b))=uint32(fh)
bS= *_i32(a,uint32(l0))
bT= *_i32(a,uint32(l0)+80)
bU=bS+bT
*_i32(a,uint32(l0)+40)=bU
bV= *_i32(a,uint32(l0)+4)
bW= *_i32(a,uint32(l0)+84)
bX=bV+bW
*_i32(a,uint32(l0)+44)=bX
bY= *_i32(a,uint32(l0)+8)
bZ= *_i32(a,uint32(l0)+88)
b0=bY+bZ
*_i32(a,uint32(l0)+48)=b0
b1= *_i32(a,uint32(l0)+12)
b2= *_i32(a,uint32(l0)+92)
b3=b1+b2
*_i32(a,uint32(l0)+52)=b3
b4= *_i32(a,uint32(l0)+16)
b5= *_i32(a,uint32(l0)+96)
b6=b4+b5
*_i32(a,uint32(l0)+56)=b6
b7= *_i32(a,uint32(l0)+20)
b8= *_i32(a,uint32(l0)+100)
b9=b7+b8
*_i32(a,uint32(l0)+60)=b9
ca=b8-b7
*_i32(a,uint32(l0)+100)=ca
cb=b5-b4
*_i32(a,uint32(l0)+96)=cb
cc=b2-b1
*_i32(a,uint32(l0)+92)=cc
cd=bZ-bY
*_i32(a,uint32(l0)+88)=cd
ce=bW-bV
*_i32(a,uint32(l0)+84)=ce
cf=bT-bS
*_i32(a,uint32(l0)+80)=cf
cg= *_i32(a,uint32(l0)+24)
ch= *_i32(a,uint32(l0)+104)
ci=cg+ch
*_i32(a,uint32(l0)+64)=ci
cj= *_i32(a,uint32(l0)+108)
ck= *_i32(a,uint32(l0)+28)
cl=cj-ck
*_i32(a,uint32(l0)+108)=cl
cm=ck+cj
*_i32(a,uint32(l0)+68)=cm
cn= *_i32(a,uint32(l0)+112)
co= *_i32(a,uint32(l0)+32)
cp=cn-co
*_i32(a,uint32(l0)+112)=cp
cq=cn+co
*_i32(a,uint32(l0)+72)=cq
cr= *_i32(a,uint32(l0)+116)
cs= *_i32(a,uint32(l0)+36)
ct=cr-cs
*_i32(a,uint32(l0)+116)=ct
cu=ch-cg
*_i32(a,uint32(l0)+104)=cu
cv=cr+cs
*_i32(a,uint32(l0)+76)=cv
eE= *_i32(a,uint32(b))
*_i32(a,uint32(l0))=eE-bU
eF= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l0)+4)=eF-bX
eG= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+8)=eG-b0
eH= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+12)=eH-b3
eI= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0)+16)=eI-b6
eJ= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l0)+20)=eJ-b9
eK= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0)+24)=eK-ci
eL= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l0)+28)=eL-cm
eM= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+32)=eM-cq
eN= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l0)+156)=bI-ct
*_i32(a,uint32(l0)+152)=bF-cp
*_i32(a,uint32(l0)+148)=bD-cl
*_i32(a,uint32(l0)+144)=bB-cu
*_i32(a,uint32(l0)+140)=bG-ca
*_i32(a,uint32(l0)+136)=bH-cb
*_i32(a,uint32(l0)+132)=bE-cc
*_i32(a,uint32(l0)+128)=bC-cd
*_i32(a,uint32(l0)+124)=bJ-ce
*_i32(a,uint32(l0)+120)=bK-cf
*_i32(a,uint32(l0)+36)=eN-cv
m.G0=b+48
return
}
func Fn19117(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var k,d9,d,bP,ea,eb,bQ,ec,f,a1,j,ed,g,ee,bR,ef int32
var eg,bS,eh,ei,ej,ek,el,b,Y,em,F,en,eo,au,ep,G int32
var Z,eq,bT,aa,bU,er,es,et,bV,av,bW,bX,eu,ev,bY,H int32
var ew,a2,bZ,b0,a3,I,a4,ab,b1,a5,b2,b3,aw,ax,b4,b5 int32
var ex,a6,b6,b7,a7,J,a8,ac,b8,a9,b9,ca,ay,az,cb,cc int32
var ey,cd,ez,ad,ae,eA,ce,af,cf,eB,eC,eD,cg,aA,ch,ci int32
var eE,eF,cj,K,eG,ba,ck,cl,bb,L,bc,ag,cm,bd,cn,co int32
var aB,aC,cp,cq,eH,be,cr,cs,bf,N,bg,ah,ct,bh,cu,cv int32
var aD,aE,cw,cx,eI,cy,eJ,eK,eL,cz,eM,cA,cB,eN,O,bi int32
var eO,eP,cC,eQ,bj,eR,eS,eT,eU,eV,eW,eX,l,c,aF,aG int32
var aH,aI,cD,P,cE,eY,cF,cG,cH,aJ,cI,B,bk,bl,cJ,eZ int32
var bm,e0,w,cK,cL,cM,bn,Q,bo,ai,cN,bp,cO,cP,aK,aL int32
var cQ,cR,e1,bq,aj,e2,cS,ak,cT,e3,e4,e5,cU,aM,cV,cW int32
var e6,e7,cX,R,e8,cY,e9,cZ,fa,fb,c0,fc,c1,c2,c3,fd int32
var c4,c5,br,S,bs,al,c6,bt,c7,c8,aN,aO,c9,da,fe,db int32
var bu,dc,bv,T,bw,am,dd,bx,de,df,aP,aQ,dg,dh,ff,di int32
var dj,dk,dl,by,U,bz,an,dm,bA,dn,do,aR,aS,dp,dq,fg int32
var fh,fi,dr,fj,ds,dt,fk,fl,du,fm,fn,fo,dv,dw,fp,fq int32
var fr,dx,fs,h,i,C,ft,fu,bB,fv,fw,fx,V,fy,fz,dy int32
var fA,e,fB,fC,fD,bC,fE,D,fF,bD,aT,W,dz,fG,dA,dB int32
var fH,dC,ao,fI,dD,E,ap,bE,dE,q,aU,r,aV,aq,bF,X int32
var dF,dG,bG,aW,aX,dH,bH,bI,bJ,dI,dJ,bK,x,ar,y,aY int32
var dK,bL,aZ,bM,dL,n,o,p,fJ,fK,fL,dM,dN,dO,dP,dQ int32
var bN,fM,fN,dR,fO,fP,fQ,fR,dS,bO,as,fS,fT,fU,fV,dT int32
var fW,at,fX,fY,dU,dV,fZ,f0,f1,dW,f2,f3,f4,a0,f5,f6 int32
var f7,z,s,t,u,A,v,f8,dX,dY,dZ,d0,f9,ga,d1,gb int32
var d2,d3,d4,d5,gc,d6,d7,d8,gd,ge,gf,gg int32
_,_,_=fv,gd,gf
k=0
d9=m.G0
d=d9-16
m.G0=d
*_i32(a,uint32(l2))=k
*_i32(a,uint32(l1))=k
*_i32(a,uint32(l4))=k
*_i32(a,uint32(l3))=k
bP=6
if l5&bP==bP{goto G
}
f=l5&1
if f!=0{goto H
}
a1=24127388
I:j=Fn17197(m,a1)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
g=Fn17197(m,a1)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
if g!=0{goto J
}
bR=0
K:if bR==0{goto L
}
if f!=0{goto M
}
ek=Fn18826(m,256,9133923,782)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
b=ek
N:if b==0{aF=k
aG=g
aH=f
aI=j
goto e
}
Y=Fn17214(m,l0,b,255)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if Y<=0{goto s
}
F=l5& -5
if uint32(Y)<4{G=Y
goto t
}
en=int32(*_u16(a,uint32(b)))
eo=int32(*_u8(a,uint32(b+2)))
if en^48111|(eo^191)!=0{G=Y
goto t
}
au=Y-3
if au!=0{goto O
}
P:ep=0
*_u8(a,uint32(b+au))=uint8(ep)
G=au
t:if F&2!=0{goto Q
}
if F&4!=0{goto R
}
av=0
S:bW=b+av
bX=int32(*_u8(a,uint32(bW)))
switch bX-10{case 0,3:H=av
goto f
default:}
eu=Fn18775(m,base.I32_extend8_s(bX),64)
a=m.M
if eu!=0{goto T
}
U:bY=av+1
if G!=bY{av=bY
goto S
}
V:H=G
f:ew=10
*_u16(a,uint32(b+H))=uint16(ew)
a2=H+1
bZ=9608217
b0=int32(*_u8(a,uint32(b)))
if b0==0{goto W
}
a3=b+1
I=bZ
a4=10
ab=b0
X:b1=int32(*_u8(a,uint32(I)))
if ab!=b1{aw=I
ax=ab
goto i
}
if b1==0{aw=I
ax=ab
goto i
}
if a4==0{aw=I
ax=ab
goto i
}
a5=1
b2=I+a5
b3=int32(*_u8(a,uint32(a3)))
if b3!=0{a3=a3+a5
I=b2
a4=a4-a5
ab=b3
goto X
}
aw=b2
ax=0
i:b4=aw
b5=ax
Y:ex=int32(*_u8(a,uint32(b4)))
if b5-ex!=0{goto u
}
if a2<6{goto u
}
a6=b+a2-6
b6=9823019
b7=int32(*_u8(a,uint32(a6)))
if b7==0{goto Z
}
a7=a6+1
J=b6
a8=5
ac=b7
aa:b8=int32(*_u8(a,uint32(J)))
if ac!=b8{ay=J
az=ac
goto j
}
if b8==0{ay=J
az=ac
goto j
}
if a8==0{ay=J
az=ac
goto j
}
a9=1
b9=J+a9
ca=int32(*_u8(a,uint32(a7)))
if ca!=0{a7=a7+a9
J=b9
a8=a8-a9
ac=ca
goto aa
}
ay=b9
az=0
j:cb=ay
cc=az
ab:ey=int32(*_u8(a,uint32(cb)))
if cc-ey==0{cA=a6
cB=a2
goto v
}
u:cd=Fn17214(m,l0,b,255)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
if cd<=0{goto s
}
ad=cd
ac:if F&2!=0{goto ad
}
if F&4!=0{goto ae
}
aA=0
af:ch=b+aA
ci=int32(*_u8(a,uint32(ch)))
switch ci-10{case 0,3:K=aA
goto g
default:}
eE=Fn18775(m,base.I32_extend8_s(ci),64)
a=m.M
if eE!=0{goto ag
}
ah:cj=aA+1
if ad!=cj{aA=cj
goto af
}
ai:K=ad
g:eG=10
*_u16(a,uint32(b+K))=uint16(eG)
ba=K+1
ck=9608217
cl=int32(*_u8(a,uint32(b)))
if cl==0{goto aj
}
bb=b+1
L=ck
bc=10
ag=cl
ak:cm=int32(*_u8(a,uint32(L)))
if ag!=cm{aB=L
aC=ag
goto k
}
if cm==0{aB=L
aC=ag
goto k
}
if bc==0{aB=L
aC=ag
goto k
}
bd=1
cn=L+bd
co=int32(*_u8(a,uint32(bb)))
if co!=0{bb=bb+bd
L=cn
bc=bc-bd
ag=co
goto ak
}
aB=cn
aC=0
k:cp=aB
cq=aC
al:eH=int32(*_u8(a,uint32(cp)))
if cq-eH!=0{goto w
}
if ba<6{goto w
}
be=b+ba-6
cr=9823019
cs=int32(*_u8(a,uint32(be)))
if cs==0{goto am
}
bf=be+1
N=cr
bg=5
ah=cs
an:ct=int32(*_u8(a,uint32(N)))
if ah!=ct{aD=N
aE=ah
goto l
}
if ct==0{aD=N
aE=ah
goto l
}
if bg==0{aD=N
aE=ah
goto l
}
bh=1
cu=N+bh
cv=int32(*_u8(a,uint32(bf)))
if cv!=0{bf=bf+bh
N=cu
bg=bg-bh
ah=cv
goto an
}
aD=cu
aE=0
l:cw=aD
cx=aE
ao:eI=int32(*_u8(a,uint32(cw)))
if cx-eI==0{cA=be
cB=ba
goto v
}
w:cy=Fn17214(m,l0,b,255)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
if 0<cy{ad=cy
goto ac
}
s:Fn17928(m)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
Fn17929(m,9133923,790,8935441)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
cz=0
Fn17930(m,9,108,cz,cz)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
if f==0{goto x
}
ap:Fn18836(m,b,256,9133923,811)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
d1=0
Fn18019(m,d1)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
d2=d1
d3=0
d4=g
d5=j
aq:Fn18836(m,d3,0,9133923,1025)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
d6=d2
d7=d4
d8=d5
ar:gd=Fn17198(m,d8)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
gf=Fn17198(m,d7)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
m.G0=d+16
return d6
y:Fn18829(m,dY,9133923,1025)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
d6=dX
d7=dZ
d8=d0
goto ar
c:Fn18019(m,z)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
if A!=0{d2=s
d3=t
d4=u
d5=v
goto aq
}
dX=s
dY=t
dZ=u
d0=v
goto y
as:P=1
cE=Fn17214(m,l0,c,255)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
if cE<=0{goto z
}
cF=cE
cG=k
cH=k
aJ=j
cI=k
at:B=cF
bk=cG
bl=cI
cJ=cH
au:if B==254{goto av
}
bm=0
aw:if bk==0{goto ax
}
w=bk
ay:if w==1{goto az
}
cK=l5
aA:cL=9609253
cM=int32(*_u8(a,uint32(c)))
if cM==0{goto aB
}
bn=c+1
Q=cL
bo=8
ai=cM
aC:cN=int32(*_u8(a,uint32(Q)))
if ai!=cN{aK=Q
aL=ai
goto m
}
if cN==0{aK=Q
aL=ai
goto m
}
if bo==0{aK=Q
aL=ai
goto m
}
bp=1
cO=Q+bp
cP=int32(*_u8(a,uint32(bn)))
if cP!=0{bn=bn+bp
Q=cO
bo=bo-bp
ai=cP
goto aC
}
aK=cO
aL=0
m:cQ=aK
cR=aL
aD:e1=int32(*_u8(a,uint32(cQ)))
if cR-e1!=0{goto aE
}
bq=F
aF:if bq&2!=0{goto aG
}
if bq&4!=0{goto aH
}
aM=0
aI:cV=c+aM
cW=int32(*_u8(a,uint32(cV)))
switch cW-10{case 0,3:R=aM
goto h
default:}
e6=Fn18775(m,base.I32_extend8_s(cW),64)
a=m.M
if e6!=0{goto aJ
}
aK:cX=aM+1
if B!=cX{aM=cX
goto aI
}
aL:R=B
h:e8=10
*_u16(a,uint32(c+R))=uint16(e8)
cY=R+1
e9=int32(*_u8(a,uint32(c)))
if e9==10{goto aM
}
c4=9609253
c5=int32(*_u8(a,uint32(c)))
if c5==0{goto aN
}
br=c+1
S=c4
bs=8
al=c5
aO:c6=int32(*_u8(a,uint32(S)))
if al!=c6{aN=S
aO=al
goto n
}
if c6==0{aN=S
aO=al
goto n
}
if bs==0{aN=S
aO=al
goto n
}
bt=1
c7=S+bt
c8=int32(*_u8(a,uint32(br)))
if c8!=0{br=br+bt
S=c7
bs=bs-bt
al=c8
goto aO
}
aN=c7
aO=0
n:c9=aN
da=aO
aP:fe=int32(*_u8(a,uint32(c9)))
if da-fe==0{goto aQ
}
if bl!=0{goto aR
}
fn=Fn17213(m,aJ,c)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
if fn<0{h=g
i=j
C=P
goto d
}
if w==2{goto aS
}
dv=0
aT:dw=Fn17214(m,l0,c,255)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
if 0<dw{B=dw
bk=w
bl=dv
cJ=bm
goto au
}
z:Fn17928(m)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
Fn17929(m,9133923,854,9143684)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
dx=0
Fn17930(m,9,102,dx,dx)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
h=g
i=j
C=P
d:if f!=0{goto aU
}
Fn18829(m,c,9133923,930)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
aV:bB=0
if C!=0{goto aW
}
fv=Fn17205(m,h,115,0,d+4)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
fx= *_i32(a,uint32(d)+4)
V= *_i32(a,uint32(fx))
if V<0{goto aX
}
*_i32(a,uint32(d)+12)=V
if V==0{goto aY
}
e=Fn18018(m)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
if e==0{goto aZ
}
*_i64(a,uint32(e)+84)=0
*_i32(a,uint32(e))=0
D=0
fF= *_i32(a,uint32(d)+4)
bD= *_i32(a,uint32(fF)+4)
aT=e+4
W= *_i32(a,uint32(e))
if W<=D{ao=D
goto o
}
dz=W+aT
fG=int32(*_u8(a,uint32(dz-1)))
if fG!=61{ao=0
goto o
}
dA=1
if W==dA{ao=dA
goto o
}
dB=2
fH=int32(*_u8(a,uint32(dz-dB)))
if fH==61{goto a0
}
dC=1
a1:ao=dC
o:if V==0{goto a2
}
if V<=0{goto a3
}
fI=int32(*_u8(a,uint32(e)+88))
if fI&2!=0{goto a4
}
dD=24173504
a5:E= -1
ap=bD
bE=bD
dE=V
q=W
aU=ao
r=D
a6:aV=int32(*_i8(a,uint32(bE)))
if aV<0{n=q
o=r
p=E
goto b
}
aq=int32(*_u8(a,uint32(aV+dD)))
if aq==255{n=q
o=r
p=E
goto b
}
if aV==61{goto a7
}
if aU<=0{goto a8
}
if aq&236!=224{n=q
o=r
p=E
goto b
}
bF=aU
a9:if 2<bF{n=q
o=r
p=E
goto b
}
X=bF
ba:dF=242
dG=base.B2i32(aq!=dF)
if aq==dF{bK=ap
x=q
ar=X
y=r
aY=dG
goto A
}
if aq&236!=224{goto bb
}
bG=q
bc:if bG==64{goto bd
}
bH=ap
bI=bG
bJ=r
be:dI=1
dJ=dE-dI
if dJ!=0{ap=bH
bE=bE+dI
dE=dJ
q=bI
aU=X
r=bJ
goto a6
}
bK=bH
x=bI
ar=X
y=bJ
aY=dG
A:if x<=0{aZ=x
bM=y
goto B
}
if x&3==0{goto bf
}
if aY==0{n=x
o=y
p= -1
goto b
}
aZ=x
bM=y
B:dL=0
n=aZ
o=bM
p=aY&(base.B2i32(ar==dL)|base.B2i32(aZ!=dL))
b: *_i32(a,uint32(d+12))=o
*_i32(a,uint32(e))=n
if 0<=p{goto bg
}
bh:Fn17928(m)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
Fn17929(m,9133923,996,8429836)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
dR=0
Fn17930(m,9,100,dR,dR)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
z=e
s=D
t=l
u=h
A=f
v=i
goto c
e:cD=0
z=cD
s=cD
t=aF
u=aG
A=aH
v=aI
goto c
G:Fn17928(m)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
Fn17929(m,9133923,955,8429836)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
bQ=0
Fn17930(m,9,524550,bQ,bQ)
a=m.M
ec=m.ExcPending
if ec==0{aF=k
aG=k
aH=l5&1
aI=k
goto e
}
a:return 0
H:a1=24127444
goto I
J:bR=j
goto K
L:Fn17928(m)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
Fn17929(m,9133923,963,8429836)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
bS=0
Fn17930(m,9,524320,bS,bS)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
aF=k
aG=g
aH=f
aI=j
goto e
M:ei=Fn18826(m,256,9133923,782)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
b=ei
goto N
C:if c!=0{goto as
}
aF=l
aG=g
aH=f
aI=j
goto e
bi:if O!=0{goto bj
}
bk:Fn18829(m,b,9133923,811)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
eW=Fn18826(m,256,9133923,846)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
l=bi
c=eW
goto C
bl:bj=Fn18826(m,O,9133923,804)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
if bj==0{goto ap
}
if O!=0{goto bm
}
bn:Fn18836(m,b,256,9133923,811)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
eT=Fn18826(m,256,9133923,846)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
l=bj
c=eT
goto C
x:Fn18829(m,b,9133923,811)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
cC=0
Fn18019(m,cC)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
dX=cC
dY=0
dZ=g
d0=j
goto y
v:eN=0
*_u8(a,uint32(cA))=uint8(eN)
O=cB-16
if f!=0{goto bl
}
bi=Fn18826(m,O,9133923,804)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
if bi!=0{goto bi
}
goto x
O:base.MemoryCopy(m,b,b+3,au)
goto P
Q:Z=G
bo:eq=int32(*_i8(a,uint32(b+Z)))
if 32<eq{goto bp
}
if 0<Z{Z=Z-1
goto bo
}
bT= -1
bq:H=bT+1
goto f
bp:bT=Z
goto bq
R:aa=0
br:bU=b+aa
er=int32(*_i8(a,uint32(bU)))
es=Fn18775(m,er,1024)
a=m.M
if es==0{H=aa
goto f
}
et=int32(*_u8(a,uint32(bU)))
switch et-10{case 0,3:H=aa
goto f
default:}
bV=aa+1
if G!=bV{aa=bV
goto br
}
goto V
T:ev=32
*_u8(a,uint32(bW))=uint8(ev)
goto U
W:b4=bZ
b5=0
goto Y
Z:cb=b6
cc=0
goto ab
ad:ae=ad
bs:eA=int32(*_i8(a,uint32(b+ae)))
if 32<eA{goto bt
}
if 0<ae{ae=ae-1
goto bs
}
ce= -1
bu:K=ce+1
goto g
bt:ce=ae
goto bu
ae:af=0
bv:cf=b+af
eB=int32(*_i8(a,uint32(cf)))
eC=Fn18775(m,eB,1024)
a=m.M
if eC==0{K=af
goto g
}
eD=int32(*_u8(a,uint32(cf)))
switch eD-10{case 0,3:K=af
goto g
default:}
cg=af+1
if ad!=cg{af=cg
goto bv
}
goto ai
ag:eF=32
*_u8(a,uint32(ch))=uint8(eF)
goto ah
aj:cp=ck
cq=0
goto al
am:cw=cr
cx=0
goto ao
bm:base.MemoryCopy(m,bj,b+11,O)
goto bn
bj:base.MemoryCopy(m,bi,b+11,O)
goto bk
av:eZ=int32(*_u8(a,uint32(c)+253))
bm=base.B2i32(eZ!=10)
goto aw
ax:e0=Fn37982(m,c,58,B)
a=m.M
w=base.B2i32(e0!=0)
goto ay
az:cK=F
goto aA
aB:cQ=cL
cR=0
goto aD
aE:bq=cK
goto aF
aG:aj=B
bw:e2=int32(*_i8(a,uint32(c+aj)))
if 32<e2{goto bx
}
if 0<aj{aj=aj-1
goto bw
}
cS= -1
by:R=cS+1
goto h
bx:cS=aj
goto by
aH:ak=0
bz:cT=c+ak
e3=int32(*_i8(a,uint32(cT)))
e4=Fn18775(m,e3,1024)
a=m.M
if e4==0{R=ak
goto h
}
e5=int32(*_u8(a,uint32(cT)))
switch e5-10{case 0,3:R=ak
goto h
default:}
cU=ak+1
if B!=cU{ak=cU
goto bz
}
goto aL
aJ:e7=32
*_u8(a,uint32(cV))=uint8(e7)
goto aK
aM:if cJ&1!=0{c1=w
c2=aJ
goto D
}
cZ=2
if w!=cZ{c1=cZ
c2=g
goto D
}
Fn17928(m)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
Fn17929(m,9133923,883,9143684)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
c0=0
Fn17930(m,9,102,c0,c0)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
h=g
i=j
C=P
goto d
D:c3=Fn17214(m,l0,c,255)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
if 0<c3{cF=c3
cG=c1
cH=bm
aJ=c2
cI=bl
goto at
}
goto z
aN:c9=c4
da=0
goto aP
aQ:db=c+9
bu=Fn37997(m,l)
a=m.M
if bu==0{goto bA
}
dc=int32(*_u8(a,uint32(db)))
if dc==0{goto bB
}
bv=c+10
T=l
bw=bu-1
am=dc
bC:dd=int32(*_u8(a,uint32(T)))
if am!=dd{aP=T
aQ=am
goto p
}
if dd==0{aP=T
aQ=am
goto p
}
if bw==0{aP=T
aQ=am
goto p
}
bx=1
de=T+bx
df=int32(*_u8(a,uint32(bv)))
if df!=0{bv=bv+bx
T=de
bw=bw-bx
am=df
goto bC
}
aP=de
aQ=0
p:dg=aP
dh=aQ
bD:ff=int32(*_u8(a,uint32(dg)))
di=dh-ff
bE:if di==0{goto bF
}
bG:Fn17928(m)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
Fn17929(m,9133923,897,9143684)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
dr=0
Fn17930(m,9,102,dr,dr)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
h=g
i=j
C=P
goto d
bH:if w!=0{goto bI
}
ds=g
bJ:if w!=0{goto bK
}
dt=aJ
bL:h=dt
i=ds
C=0
goto d
bA:di=0
goto bE
bB:dg=l
dh=0
goto bD
bF:dj=db+bu
dk=9823019
dl=int32(*_u8(a,uint32(dj)))
if dl==0{goto bM
}
by=dj+1
U=dk
bz=5
an=dl
bN:dm=int32(*_u8(a,uint32(U)))
if an!=dm{aR=U
aS=an
goto q
}
if dm==0{aR=U
aS=an
goto q
}
if bz==0{aR=U
aS=an
goto q
}
bA=1
dn=U+bA
do=int32(*_u8(a,uint32(by)))
if do!=0{by=by+bA
U=dn
bz=bz-bA
an=do
goto bN
}
aR=dn
aS=0
q:dp=aR
dq=aS
bO:fg=int32(*_u8(a,uint32(dp)))
if dq-fg==0{goto bH
}
goto bG
bM:dp=dk
dq=0
goto bO
bI:ds=j
goto bJ
bK:dt=g
goto bL
aR:Fn17928(m)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
Fn17929(m,9133923,907,9143684)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
du=0
Fn17930(m,9,102,du,du)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
h=g
i=j
C=P
goto d
aS:if 65<cY{h=g
i=j
C=P
goto d
}
dv=base.B2i32(cY!=65)
goto aT
aU:Fn18836(m,c,256,9133923,930)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
goto aV
aW:z=bB
s=0
t=l
u=h
A=f
v=i
goto c
aX:Fn17928(m)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
Fn17929(m,9133923,974,8429836)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
dy=0
Fn17930(m,9,100,dy,dy)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
z=bB
s=0
t=l
u=h
A=f
v=i
goto c
aY:z=bB
s=0
t=l
u=h
A=f
v=i
goto c
aZ:Fn17928(m)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
Fn17929(m,9133923,985,8429836)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
bC=0
Fn17930(m,9,524294,bC,bC)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
z=bC
s=0
t=l
u=h
A=f
v=i
goto c
bP:fP= *_i32(a,uint32(d)+4)
fQ= *_i32(a,uint32(d)+12)
fR= *_i32(a,uint32(d)+8)
dS=fQ+fR
*_i32(a,uint32(fP))=dS
*_i32(a,uint32(d)+12)=dS
bO=0
as=Fn17205(m,i,3,bO,bO)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
fT=Fn19125(m,as+1,l5,1003)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
*_i32(a,uint32(l2))=fT
fV= *_i32(a,uint32(d)+12)
dT=Fn19125(m,fV,l5,1004)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
*_i32(a,uint32(l3))=dT
at= *_i32(a,uint32(l2))
if at==0{a0=at
goto r
}
if dT==0{a0=at
goto r
}
if as!=0{goto bQ
}
dV=at
bR:fZ=0
*_u8(a,uint32(as+dV))=uint8(fZ)
f0= *_i32(a,uint32(l3))
f1= *_i32(a,uint32(d)+12)
dW=Fn17207(m,h,f0,f1)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
f3= *_i32(a,uint32(d)+12)
if dW==f3{goto bS
}
f4= *_i32(a,uint32(l2))
a0=f4
r:Fn19126(m,a0,l5,1019)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
*_i32(a,uint32(l2))=0
f6= *_i32(a,uint32(l3))
Fn19126(m,f6,l5,1021)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
*_i32(a,uint32(l3))=0
z=e
s=bO
t=l
u=h
A=f
v=i
goto c
a0:dC=dB
goto a1
a2:n=W
o=D
p=D
goto b
a3:bK=bD
x=W
ar=ao
y=D
aY=1
goto A
a4:dD=24173376
goto a5
a7:bF=aU+1
goto a9
a8:X=0
goto ba
bb:if 63<q{n=q
o=r
p=E
goto b
}
*_u8(a,uint32(q+aT))=uint8(aV)
bG=q+1
goto bc
bd:aW=0
aX=Fn18024(m,e,ap,aT,64,X)
a=m.M
if aX<aW{n=aW
o=r
p=E
goto b
}
dH=0
if base.B2i32(aX==dH)&base.B2i32(dH<X)!=0{n=aW
o=r
p=E
goto b
}
bH=ap+aX
bI=aW
bJ=aX+r
goto be
bf:dK= -1
bL=Fn18024(m,e,bK,aT,x,ar)
a=m.M
if bL<0{goto bT
}
if ar<=0{goto E
}
if bL!=0{goto E
}
n=0
o=y
p=dK
goto b
bT:n=0
o=y
p=dK
goto b
E:aZ=0
bM=bL+y
goto B
bg:fJ= *_i32(a,uint32(d)+4)
fK= *_i32(a,uint32(fJ)+4)
fL= *_i32(a,uint32(d)+12)
dM=d+8
dN=0
*_i32(a,uint32(dM))=dN
dO= *_i32(a,uint32(e))
if dO==dN{bN=1
goto F
}
dP= -1
dQ=Fn18024(m,e,fK+fL,e+4,dO,dP)
a=m.M
if dQ<0{bN=dP
goto F
}
*_i32(a,uint32(e))=0
*_i32(a,uint32(dM))=dQ
bN=1
F:if 0<=bN{goto bP
}
goto bh
bS: *_i32(a,uint32(l1))=l
*_i32(a,uint32(l4))=dW
z=e
s=1
t=0
u=h
A=f
v=i
goto c
bQ:fX=Fn17207(m,i,at,as)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
dU= *_i32(a,uint32(l2))
if as!=fX{a0=dU
goto r
}
dV=dU
goto bR
}
func Fn19154(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,aN,b,Z,aO,aP,aa,aQ,aR,aS,aT,aU,ab,x,ac,y int32
var aV,aW,z,A,B,ad,C,ae,D,aX,aY,E,aZ,af,ag,a0 int32
var a1,a2,F,a3,ah,l,r,a4,a5,a6,k,ai,aj,G,ak,H int32
var a7,a8,I,al,J,am,K,a9,ba,L,bb,bc,bd,be,an,bf int32
var ao,N,bg,bh,bi,O,n,ap,P,bj,bk,bl,bm,bn,o,bo int32
var bp,bq,aq,Q,br,bs,s,bt,bu,bv,bw,bx,by,ar,bz,bA int32
var bB,f,bC,as,bD,bE,p,bF,bG,bH,bI,bJ,t,bK,g,at int32
var bL,bM,bN,bO,bP,au,bQ,bR,bS,bT,bU,bV,bW,av,bX,bY int32
var R,aw,bZ,b0,S,b1,ax,i,b2,b3,b4,ay,b5,b6,b7,b8 int32
var b9,ca,az,aA,aB,cb,aC,cc,cd,ce,cf,aD,cg,ch,aE,c int32
var ci,cj,ck,cl,cm,u,cn,h,co,cp,v,cq,cr,aF,cs,T int32
var ct,cu,cv,cw,U,cx,cy,cz,cA,cB,V,cC,W,cD,cE,aG int32
var X,aH,cF,cG,cH,cI,cJ,cK,aI,cL,cM,cN,cO,cP,cQ,cR int32
var cS,aJ,cT,j,cU,cV,aK,cW,cX,cY,cZ,c0,aL,c1,c2,c3 int32
var aM,c4,c5,c6,c7,c8,c9,da,Y,db,w,e,dc,dd,de,df int32
var dg,q int32
_,_,_=a1,bk,bp
d=0
aN=m.G0
b=aN-96
m.G0=b
*_i32(a,uint32(b)+84)=d
*_i32(a,uint32(b)+80)=d
*_i32(a,uint32(b)+12)=d
Z= -1
*_i32(a,uint32(b)+8)=Z
*_i32(a,uint32(b)+4)=Z
if l2!=0{goto e
}
if l3!=0{goto e
}
if l4!=0{goto e
}
Fn17928(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn17929(m,9121118,63,9402977)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aa=0
Fn17930(m,35,104,aa,aa)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
q=d
d:m.G0=b+96
return q
e:if l2==0{goto j
}
if l3==0{goto j
}
aR=Fn19830(m,l3,l2)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR==0{q=d
goto d
}
aT=Fn19956(m,l3,24236220,b+16,b+12)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto k
}
q=d
goto d
a:return 0
l:if l4==0{goto t
}
a3= *_i32(a,uint32(l4))
ah=a3
u:if 0<ah{goto v
}
w:N= *_i32(a,uint32(b)+80)
if N==0{goto m
}
bg=Fn19156(m,b+84,N,427,2048,l0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg!=0{goto m
}
e=d
b:Fn19143(m,e)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
dd= *_i32(a,uint32(b)+84)
Fn19451(m,dd,11794)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
df= *_i32(a,uint32(b)+80)
Fn19451(m,df,11795)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
q=0
goto d
k:if l1==0{goto x
}
A=l1
y:B= *_i32(a,uint32(b)+12)
if B!=0{goto z
}
ad=b+4
C=0
ae= *_i32(a,uint32(l3)+200)
if ae==C{E=C
goto n
}
D= *_i32(a,uint32(ae)+12)
if D==0{E=C
goto n
}
if ad!=0{goto A
}
B:aY= *_i32(a,uint32(D)+8)
E=aY
n:aZ= *_i32(a,uint32(b)+4)
af=aZ
ag=E
C:a0= *_i32(a,uint32(b)+8)
a1=Fn19155(m,b+80,l3,A,a0,ag,af)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
F=A
goto l
j:if l3==0{F=l1
goto l
}
goto k
x:ab=b+8
x=0
ac= *_i32(a,uint32(l3)+200)
if ac==x{z=x
goto o
}
y= *_i32(a,uint32(ac)+8)
if y==0{z=x
goto o
}
if ab!=0{goto D
}
E:aW= *_i32(a,uint32(y)+8)
z=aW
o:A=z
goto y
D:aV= *_i32(a,uint32(y))
*_i32(a,uint32(ab))=aV
goto E
z: *_i32(a,uint32(b)+4)=B
af=B
ag=b+16
goto C
A:aX= *_i32(a,uint32(D))
*_i32(a,uint32(ad))=aX
goto B
t:ah= -1
goto u
v:l=0
F:r=0
if l4==r{k=r
goto f
}
if l<0{k=r
goto f
}
a4= *_i32(a,uint32(l4))
if a4<=l{k=r
goto f
}
a5= *_i32(a,uint32(l4)+4)
a6= *_i32(a,uint32(a5+l<<2))
k=a6
f:ai= -1
*_i32(a,uint32(b)+92)=ai
*_i32(a,uint32(b)+88)=ai
aj=b+92
G=0
ak= *_i32(a,uint32(k)+200)
if ak==G{I=G
goto p
}
H= *_i32(a,uint32(ak)+8)
if H==0{I=G
goto p
}
if aj!=0{goto G
}
H:a8= *_i32(a,uint32(H)+8)
I=a8
p:al=b+88
J=0
am= *_i32(a,uint32(k)+200)
if am==J{L=J
goto q
}
K= *_i32(a,uint32(am)+12)
if K==0{L=J
goto q
}
if al!=0{goto I
}
J:ba= *_i32(a,uint32(K)+8)
L=ba
q:bb= *_i32(a,uint32(b)+92)
bc= *_i32(a,uint32(b)+88)
bd=Fn19155(m,b+80,k,I,bb,L,bc)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd==0{e=d
goto b
}
an=l+1
if l4==0{goto K
}
bf= *_i32(a,uint32(l4))
ao=bf
L:if an<ao{l=an
goto F
}
goto w
G:a7= *_i32(a,uint32(H))
*_i32(a,uint32(aj))=a7
goto H
I:a9= *_i32(a,uint32(K))
*_i32(a,uint32(al))=a9
goto J
K:ao= -1
goto L
m:Fn19451(m,N,11795)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
O=0
*_i32(a,uint32(b)+80)=O
if l2==O{S=O
goto r
}
n=b+80
ap=0
P=Fn18388(m,l2)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if P==0{t=ap
goto g
}
bk=Fn17932(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm=Fn19057(m,427)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
o=Fn18049(m,0,bm,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=Fn17933(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if o!=0{goto M
}
aq=427
N:Q=Fn19166(m,aq,o,l0,-1,2048,P,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if Q==0{goto O
}
s=Fn17099(m,24338584)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if s!=0{goto P
}
Fn17928(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn17929(m,9130299,237,9366013)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
ar=0
Fn17930(m,35,524301,ar,ar)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn19131(m,Q)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn18028(m,o)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
f=0
s:Fn17071(m,P)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if f==0{t=ap
goto g
}
if n==0{g=f
goto h
}
as= *_i32(a,uint32(n))
if as!=0{goto Q
}
p=Fn19435(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if p!=0{goto R
}
S: *_i32(a,uint32(n))=p
if p!=0{goto T
}
U:t=f
g:Fn19147(m,t)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
g=0
h:if g==0{e=d
goto b
}
at=Fn18389(m,l2,417,-1)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if 0<=at{goto V
}
W:au=Fn18389(m,l2,856,-1)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if 0<=au{goto X
}
Y:if F!=0{goto Z
}
aa:av= *_i32(a,uint32(b)+12)
if av!=0{goto ab
}
ac:R= *_i32(a,uint32(b)+80)
if R==0{goto ad
}
aw=0
bZ=Fn19156(m,b+84,R,-1,aw,aw)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ==0{e=d
goto b
}
S=R
r:Fn19451(m,S,11795)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*_i32(a,uint32(b)+80)=0
ax= *_i32(a,uint32(b)+84)
i=Fn17099(m,24338312)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if i==0{goto ae
}
b6= *_i32(a,uint32(i))
b7=Fn17000(m,b6,3)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!=0{goto af
}
ag:Fn19143(m,i)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
aE=0
ah:c=aE
ai:if c==0{goto aj
}
ci= *_i32(a,uint32(c)+8)
cj=Fn17060(m,ax,24338732,ci+20)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if cj==0{goto ak
}
Fn19451(m,ax,11794)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
u=0
*_i32(a,uint32(b)+84)=u
cn=m.G0
h=cn-80
m.G0=h
co= *(*int32)(unsafe.Add(a,_consts[71]))
cp=m.G0
v=cp-16
m.G0=v
cq= *_i32(a,uint32(c)+4)
Fn17094(m,cq,24338412)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
*_i32(a,uint32(c)+4)=0
aF=Fn17099(m,24338412)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
*_i32(a,uint32(c)+4)=aF
if aF==0{j=u
goto c
}
T=Fn17054(m,2)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu= *_i32(a,uint32(c)+4)
*_i32(a,uint32(cu)+8)=T
if T==0{goto al
}
cy=Fn17000(m,T,2048)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy==0{goto am
}
W=Fn18826(m,16,9127078,428)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE= *_i32(a,uint32(c)+4)
aG= *_i32(a,uint32(cE)+4)
*_i32(a,uint32(aG)+8)=W
X=0
if W==X{j=X
goto c
}
aH=16
*_i32(a,uint32(aG))=aH
cF= *_i32(a,uint32(c)+8)
cG= *_i32(a,uint32(cF)+24)
cH=Fn19282(m,cG,W,aH,0)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH<=0{j=X
goto c
}
cJ= *_i32(a,uint32(c)+4)
cK= *_i32(a,uint32(cJ))
aI=v+12
if aI!=0{goto an
}
ao:cM= *_i32(a,uint32(v)+12)
cN=Fn19055(m,co)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP=Fn17141(m,cM,cN,5,0)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if cP!=0{j=1
goto c
}
Fn17928(m)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
Fn17929(m,9127078,441,9117850)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
aJ=0
Fn17930(m,35,524301,aJ,aJ)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
j=0
c:m.G0=v+16
if j==0{goto ap
}
cX=Fn19164(m,c,l0,-1,h+16,h+12,0)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX==0{goto aq
}
c2= *_i32(a,uint32(c)+4)
c3= *_i32(a,uint32(c2))
aM=h+8
if aM!=0{goto ar
}
as:c5= *_i32(a,uint32(h)+8)
c6= *_i32(a,uint32(h)+12)
c7=Fn17049(m,c5,h+16,c6)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
if c7!=0{w=1
goto i
}
Fn17928(m)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
Fn17929(m,9127078,387,9117835)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
Y=0
Fn17930(m,35,111,Y,Y)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
w=Y
i:m.G0=h+80
if w!=0{q=c
goto d
}
e=c
goto b
M:aq= -1
goto N
O:Fn18028(m,o)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
f=0
goto s
P:bu=Fn19055(m,151)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(s)+4)=Q
*_i32(a,uint32(s))=bu
Fn18028(m,o)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
f=s
goto s
Q:bD=Fn19448(m,as,f)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD==0{t=f
goto g
}
g=f
goto h
R: *_i32(a,uint32(p)+24)=11796
goto S
T:bG=Fn19448(m,p,f)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG!=0{g=f
goto h
}
bI= *_i32(a,uint32(n))
Fn19439(m,bI)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(n))=0
goto U
V:bM=Fn18390(m,l2,at)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=Fn19810(m,g+8,bM)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO==0{e=d
goto b
}
goto W
X:bR=Fn18390(m,l2,au)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT=Fn19810(m,g+8,bR)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT==0{e=d
goto b
}
goto Y
Z:bV=Fn19153(m,g,F,-1)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV==0{e=d
goto b
}
goto aa
ab:bX=Fn19152(m,g,b+16,av)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX==0{e=d
goto b
}
goto ac
ad:S=0
goto r
ae:Fn17928(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn17929(m,9122230,23,8429577)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
ay=0
Fn17930(m,35,524301,ay,ay)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
c=0
goto ai
af:b9=Fn19055(m,21)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
az= *_i32(a,uint32(i)+8)
*_i32(a,uint32(az)+16)=b9
*_i32(a,uint32(az)+24)=0
aA= *_i32(a,uint32(i)+8)
aB= *_i32(a,uint32(aA)+28)
if aB!=0{goto at
}
au:aC=Fn17054(m,4)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd= *_i32(a,uint32(i)+8)
*_i32(a,uint32(cd)+20)=aC
if aC!=0{aE=i
goto ah
}
Fn17928(m)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
Fn17929(m,9122230,39,8429577)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
aD=0
Fn17930(m,35,524301,aD,aD)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
goto ag
at:Fn18829(m,aB,9134218,497)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
*_i32(a,uint32(aA)+28)=0
goto au
aj:e=0
goto b
ak:Fn19143(m,c)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
e=0
goto b
al:Fn17928(m)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
Fn17929(m,9127078,416,9117850)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
U=0
Fn17930(m,35,524301,U,U)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
j=U
goto c
am:Fn17928(m)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
Fn17929(m,9127078,420,9117850)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
V=0
Fn17930(m,35,524301,V,V)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
j=V
goto c
an:cL= *_i32(a,uint32(cK))
*_i32(a,uint32(aI))=cL
goto ao
ap:Fn17928(m)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
Fn17929(m,9127078,375,9117835)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
aK=0
Fn17930(m,35,110,aK,aK)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
w=u
goto i
aq:Fn17928(m)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
Fn17929(m,9127078,382,9117835)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
aL=0
Fn17930(m,35,109,aL,aL)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
w=u
goto i
ar:c4= *_i32(a,uint32(c3)+4)
*_i32(a,uint32(aM))=c4
goto as
}
func Fn23273(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var E,F,G,d,g,H,I,f,n,J,h,K,o,L,p,q int32
var c,e,b,N,O,P,Q,R,S,T,r,U,i,s,j,t int32
var V,W,X,k,u,l,v,Y,Z,w,x,y,z,A,B,C int32
var aa,ab,ac,ad,D int32
E=m.G0
F=m.G4
if E-F<65536{goto e
}
G=m.G0
d=G-16
m.G0=d
g= *_i32(a,uint32(l0)+4)
H= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(I)+4)
n=Fn23337(m,H+f*56)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if n==0{goto f
}
D=n
g:m.G0=d+16
return D
e:base.Wasm_trap_unreachable()
for{}
b:return 0
f: *_i32(a,uint32(d)+12)=0
h= *_i32(a,uint32(l0)+12)
K= *_i32(a,uint32(l0))
o=K+f
if o<=1{goto h
}
p=1
q=56
c=h+(f|p)*q
e=int32(uint32(o)>>(uint(p)%32))
b=h+f&65534*q
i:N= *_i32(a,uint32(b)+24)
if N==0{goto a
}
O= *_i32(a,uint32(c)+24)
if O==0{goto c
}
P= *_i32(a,uint32(b)+32)
Q= *_i32(a,uint32(b)+20)
R= *_i32(a,uint32(c)+32)
S= *_i32(a,uint32(c)+20)
T= *_i32(a,uint32(g)+40)
r=m.T0[T].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,g,d+12,P,Q,R,S)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if r<0{goto c
}
if r!=0{goto d
}
if uint32(c)<=uint32(b){goto d
}
c:i= *_i32(a,uint32(l0)+8)
s=2
j= *_i32(a,uint32(l0)+12)
t=56
V=base.I32_div_s(b-j,t)
*_i32(a,uint32(i+e<<(uint(s)%32)))=V
W= *_i32(a,uint32(i+(e^1)<<(uint(s)%32)))
*_i32(a,uint32(d)+12)=0
w=j+W*t
x=j
y=b
z=i
j:A=int32(uint32(e)>>1)
if A!=0{c=w
e=A
b=y
goto i
}
B=x
C=z
k:aa= *_i32(a,uint32(C)+4)
ab= *_i32(a,uint32(B+aa*56)+24)
*_i32(a,uint32(l1))=base.B2i32(ab==0)
ac= *_i32(a,uint32(g)+16)
ad=int32(*_u8(a,uint32(ac)+23))
D=ad
goto g
h:L= *_i32(a,uint32(l0)+8)
B=h
C=L
goto k
a:k= *_i32(a,uint32(l0)+8)
u=2
l= *_i32(a,uint32(l0)+12)
v=56
Y=base.I32_div_s(c-l,v)
*_i32(a,uint32(k+e<<(uint(u)%32)))=Y
Z= *_i32(a,uint32(k+(e^1)<<(uint(u)%32)))
w=c
x=l
y=l+Z*v
z=k
goto j
d:X= *_i32(a,uint32(b)+24)
if X==0{goto a
}
*_i32(a,uint32(d)+12)=0
goto a
}
func Fn23337(m*base.Module,l0 int32)int32{a:=m.M
var ad,bp,bq,ae,aJ,aK,aL,aM,r,G,c,aN,aO,aP,aQ,br int64
var af,aR,s,H,ag,ah,I,J,t,K,ai,aj,L,N,u,v int64
var bs,aS,bt,bu,aT,bv,aU,j int64
var bw,d,b,bx,aV,k,by,aW,f,bz,ak,aX,h,l,al,aY int32
var w,O,P,bA,bB,bC,am,bD,g,bE,bF,e,bG,x,y,an int32
var Q,bH,ao,ap,bI,bJ,aZ,a0,n,aq,R,a1,bK,a2,a3,bL int32
var bM,bN,a4,S,a5,a6,ar,as,a7,bO,at,a8,au,i,bP,bQ int32
var bR,bS,bT,bU,bV,bW,av,T,z,aw,A,o,a9,B,ba,bb int32
var bX,bY,bZ,b0,ax,ay,az,bc,U,V,W,b1,C,aA,D,p int32
var bd,E,be,bf,b2,b3,b4,b5,aB,aC,aD,bg,X,Y,Z,b6 int32
var bh,b7,q,aa,aE,F,bi,b8,b9,ca,cb,bj,bk,cc,cd,ce int32
var cf,cg,ch,ci,cj,ck,cl,aF,aG,cm,bl,aH,cn,co,cp,cq int32
var cr,cs,ct,cu,cv,cw,aI,cx,cy,cz,cA,cB,cC,cD,cE,cF int32
var cG,ab,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT,bm int32
var cU,bn,cV,bo,cW,cX,ac int32
_,_,_,_,_,_,_,_=cg,ci,cr,ct,cB,cD,cN,cP
ad=0
bw=m.G0
d=bw-32
m.G0=d
*_i64(a,uint32(d)+8)=ad
bp= *_i64(a,uint32(l0))
bq= *_i64(a,uint32(l0)+8)
if bq<=bp{goto h
}
i:bn=Fn23339(m,l0,d+8)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if bn!=0{ac=bn
goto b
}
bo= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l0)+20)=bo
cW=Fn23340(m,l0,bo,l0+32)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
ac=cW
b:m.G0=d+32
return ac
h:b= *_i32(a,uint32(l0)+48)
if b!=0{goto j
}
k:bl=0
l:aH= *_i32(a,uint32(l0)+28)
if aH!=0{goto m
}
n:aI= *_i32(a,uint32(l0)+36)
if aI!=0{goto o
}
p:ab= *_i32(a,uint32(l0)+48)
if ab!=0{goto q
}
r:j=0
*_i64(a,uint32(l0)+48)=j
*_i64(a,uint32(l0)+40)=j
*_i64(a,uint32(l0)+32)=j
*_i64(a,uint32(l0)+24)=j
*_i64(a,uint32(l0)+16)=j
*_i64(a,uint32(l0)+8)=j
*_i64(a,uint32(l0))=j
ac=bl
goto b
s:cT= *_i32(a,uint32(b))
bm=Fn23338(m,cT,l0,b+32,aU)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if bm!=0{ac=bm
goto b
}
goto i
j:bx= *_i32(a,uint32(b)+48)
aV= *_i32(a,uint32(b)+4)
ae= *_i64(a,uint32(b)+8)
k= *_i32(a,uint32(b))
by= *_i32(a,uint32(k)+12)
aW= *_i32(a,uint32(by)+12)
aJ=base.I64_extend_i32_s(aW)
f=Fn22859(m,aJ)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if f==0{goto t
}
aK=base.I64_rem_s(ae,aJ)
aX=0
aL=ae-aK
h=aW
l=bx
al=base.I32_wrap_i64(aK)
u:aY=b+48
aM=base.I64_extend_i32_s(h)
w=al
O=aX
r=aL
P=al
G=ad
v:bA= *_i32(a,uint32(aV)+12)
bB= *_i32(a,uint32(aV)+8)
bC= *_i32(a,uint32(bB)+4)
am=bA+bC*56
bD= *_i32(a,uint32(am)+24)
if bD==0{goto c
}
g= *_i32(a,uint32(am)+20)
c=base.I64_extend_i32_s(g)
aN=c+(r+base.I64_extend_i32_s(w))
aO=c
w:aP=aN+1
aQ=int64(uint64(aO)>>7)
if aQ!=0{aN=aP
aO=aQ
goto w
}
br=int64(*_i32(a,uint32(b)+16))
if ae+br<aP{goto c
}
if uint32(g)<=127{goto x
}
if uint32(g)<=16383{goto y
}
e=d+22
if uint64(c)<=72057594037927935{goto z
}
*_u8(a,uint32(e)+8)=uint8(c)
au=base.I32_wrap_i64(c)
i=128
bP=int32(uint32(au)>>8)|i
*_u8(a,uint32(e)+7)=uint8(bP)
bQ=int32(uint32(au)>>15)|i
*_u8(a,uint32(e)+6)=uint8(bQ)
bR=int32(uint32(au)>>22)|i
*_u8(a,uint32(e)+5)=uint8(bR)
bS=base.I32_wrap_i64(int64(uint64(c)>>29))|i
*_u8(a,uint32(e)+4)=uint8(bS)
bT=base.I32_wrap_i64(int64(uint64(c)>>36))|i
*_u8(a,uint32(e)+3)=uint8(bT)
bU=base.I32_wrap_i64(int64(uint64(c)>>43))|i
*_u8(a,uint32(e)+2)=uint8(bU)
bV=base.I32_wrap_i64(int64(uint64(c)>>50))|i
*_u8(a,uint32(e)+1)=uint8(bV)
bW=base.I32_wrap_i64(int64(uint64(c)>>57))|i
*_u8(a,uint32(e))=uint8(bW)
av=9
A:if av<=0{U=w
V=O
I=r
W=P
J=G
goto d
}
T=av
e:z=w
aw=O
A=T
s=r
o=P
H=G
B:if aw!=0{U=z
V=aw
I=s
W=o
J=H
goto d
}
a9=h-z
if A<a9{goto C
}
B=a9
D:if B!=0{goto E
}
F:ba=z+B
if h==ba{goto G
}
ax=ba
ay=0
ag=s
az=o
ah=H
H:bc=A-B
if 0<bc{z=ax
aw=ay
A=bc
s=ag
o=az
H=ah
goto B
}
U=ax
V=ay
I=ag
W=az
J=ah
d:if g<=0{X=U
Y=V
L=I
Z=W
N=J
goto f
}
b1= *_i32(a,uint32(am)+32)
C=U
aA=V
D=g
t=I
p=W
K=J
I:if aA!=0{X=C
Y=aA
L=t
Z=p
N=K
goto f
}
bd=h-C
if D<bd{goto J
}
E=bd
K:if E!=0{goto L
}
M:be=C+E
if h==be{goto N
}
aB=be
aC=0
ai=t
aD=p
aj=K
O:bg=D-E
if 0<bg{C=aB
aA=aC
D=bg
t=ai
p=aD
K=aj
goto I
}
X=aB
Y=aC
L=ai
Z=aD
N=aj
f:b6= *_i32(a,uint32(b)+4)
bh=Fn23273(m,b6,d+16)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if bh==0{w=X
O=Y
r=L
P=Z
G=N
goto v
}
q=X
aa=Y
aE=bh
u=L
F=Z
v=N
P:if aa==0{goto Q
}
*_i64(a,uint32(b)+56)=u+base.I64_extend_i32_s(q)
bu= *_i64(a,uint32(k)+80)
*_i64(a,uint32(k)+80)=bu+v
if f==0{aF=aa
goto g
}
bk=aa
R:cc= *(*int32)(unsafe.Add(a,_consts[72]))
if cc!=0{goto S
}
T:ck= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[ck].(func(*base.Module,int32))(m,f)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
aF=bk
g:aT= *_i64(a,uint32(aY)+8)
*_i64(a,uint32(b)+40)=aT
bv= *_i64(a,uint32(aY))
*_i64(a,uint32(b)+32)=bv
if aE!=0{goto U
}
aG=aF
V:aU= *_i64(a,uint32(b)+8)
if aU==aT{goto W
}
X:if aG!=0{bl=aG
goto l
}
cm= *_i32(a,uint32(b)+20)
if cm==0{goto s
}
goto k
a:return 0
t:ak=0
aX=7
aL=ad
h=ak
l=ak
al=ak
goto u
Y:q=w
aa=O
aE=0
u=r
F=P
v=G
goto P
c:goto Y
x: *_u8(a,uint32(d)+22)=uint8(g)
T=1
goto e
y:bE=g&127
*_u8(a,uint32(d)+23)=uint8(bE)
bF=int32(uint32(g)>>7)|128
*_u8(a,uint32(d)+22)=uint8(bF)
T=2
goto e
z:bG=m.G0
x=bG-16
af=c
y=1
an=x+3
Q=0
Z:bH=base.I32_wrap_i64(af)|128
*_u8(a,uint32(Q+(x+6)))=uint8(bH)
ao=1
ap=Q+ao
aR=int64(uint64(af)>>7)
if aR!=0{af=aR
y=y+ao
an=an+ao
Q=ap
goto Z
}
bI=int32(*_u8(a,uint32(x)+6))
bJ=bI&127
*_u8(a,uint32(x)+6)=uint8(bJ)
aZ=y&3
a0=0
if 4<=uint32(y){goto aa
}
a5=Q
a6=a0
ab:ar=e+a6
as=x+6+a5
a7=aZ
ac:bO=int32(*_u8(a,uint32(as)))
*_u8(a,uint32(ar))=uint8(bO)
at=1
a8=a7-at
if a8!=0{ar=ar+at
as=as-at
a7=a8
goto ac
}
ad:av=ap
goto A
aa:n=an
aq=a0
ae:R=e+aq
a1=3
bK=int32(*_u8(a,uint32(n+a1)))
*_u8(a,uint32(R))=uint8(bK)
a2=1
a3=2
bL=int32(*_u8(a,uint32(n+a3)))
*_u8(a,uint32(R+a2))=uint8(bL)
bM=int32(*_u8(a,uint32(n+a2)))
*_u8(a,uint32(R+a3))=uint8(bM)
bN=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(R+a1))=uint8(bN)
a4=4
S=aq+a4
if y&-4!=S{n=n-a4
aq=S
goto ae
}
if aZ==0{goto ad
}
a5=S^ -1+ap
a6=S
goto ab
C:B=A
goto D
E:base.MemoryCopy(m,z+f,d+22+(T-A),B)
goto F
G:bb=h-o
bX= *_i32(a,uint32(l))
bY= *_i32(a,uint32(bX)+12)
bZ=m.T0[bY].(func(*base.Module,int32,int32,int32,int64)int32)(m,l,o+f,bb,base.I64_extend_i32_s(o)+s)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
ax=0
ay=bZ
ag=s+aM
az=0
ah=H+base.I64_extend_i32_s(bb)
goto H
J:E=D
goto K
L:base.MemoryCopy(m,C+f,b1+(g-D),E)
goto M
N:bf=h-p
b2= *_i32(a,uint32(l))
b3= *_i32(a,uint32(b2)+12)
b4=m.T0[b3].(func(*base.Module,int32,int32,int32,int64)int32)(m,l,p+f,bf,base.I64_extend_i32_s(p)+t)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
aB=0
aC=b4
ai=t+aM
aD=0
aj=K+base.I64_extend_i32_s(bf)
goto O
Q:if f==0{goto af
}
if F<q{goto ag
}
bj=0
aS=v
ah: *_i64(a,uint32(b)+56)=u+base.I64_extend_i32_s(q)
bt= *_i64(a,uint32(k)+80)
*_i64(a,uint32(k)+80)=bt+aS
bk=bj
goto R
af: *_i64(a,uint32(b)+56)=u+base.I64_extend_i32_s(q)
bs= *_i64(a,uint32(k)+80)
*_i64(a,uint32(k)+80)=bs+v
aF=0
goto g
ag:bi=q-F
b8= *_i32(a,uint32(l))
b9= *_i32(a,uint32(b8)+12)
ca=m.T0[b9].(func(*base.Module,int32,int32,int32,int64)int32)(m,l,F+f,bi,u+base.I64_extend_i32_s(F))
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
bj=ca
aS=v+base.I64_extend_i32_u(bi)
goto ah
S:cd= *(*int32)(unsafe.Add(a,_consts[74]))
ce=m.T0[cd].(func(*base.Module,int32)int32)(m,f)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg=28166848
ch= *(*int32)(unsafe.Add(a,_consts[75]))
*(*int32)(unsafe.Add(a,_consts[75]))=ch-ce
ci=28166884
cj= *(*int32)(unsafe.Add(a,_consts[76]))
*(*int32)(unsafe.Add(a,_consts[76]))=cj-1
goto T
U:aG=aE
goto V
W: *_i32(a,uint32(b)+20)=1
goto X
m:cn= *(*int32)(unsafe.Add(a,_consts[72]))
if cn!=0{goto ai
}
aj:cv= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[cv].(func(*base.Module,int32))(m,aH)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto n
ai:co= *(*int32)(unsafe.Add(a,_consts[74]))
cp=m.T0[co].(func(*base.Module,int32)int32)(m,aH)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr=28166848
cs= *(*int32)(unsafe.Add(a,_consts[75]))
*(*int32)(unsafe.Add(a,_consts[75]))=cs-cp
ct=28166884
cu= *(*int32)(unsafe.Add(a,_consts[76]))
*(*int32)(unsafe.Add(a,_consts[76]))=cu-1
goto aj
o:cx= *(*int32)(unsafe.Add(a,_consts[72]))
if cx!=0{goto ak
}
al:cF= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[cF].(func(*base.Module,int32))(m,aI)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto p
ak:cy= *(*int32)(unsafe.Add(a,_consts[74]))
cz=m.T0[cy].(func(*base.Module,int32)int32)(m,aI)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB=28166848
cC= *(*int32)(unsafe.Add(a,_consts[75]))
*(*int32)(unsafe.Add(a,_consts[75]))=cC-cz
cD=28166884
cE= *(*int32)(unsafe.Add(a,_consts[76]))
*(*int32)(unsafe.Add(a,_consts[76]))=cE-1
goto al
q:cH= *_i32(a,uint32(ab)+4)
Fn23233(m,cH)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ= *(*int32)(unsafe.Add(a,_consts[72]))
if cJ!=0{goto am
}
an:cR= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[cR].(func(*base.Module,int32))(m,ab)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto r
am:cK= *(*int32)(unsafe.Add(a,_consts[74]))
cL=m.T0[cK].(func(*base.Module,int32)int32)(m,ab)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN=28166848
cO= *(*int32)(unsafe.Add(a,_consts[75]))
*(*int32)(unsafe.Add(a,_consts[75]))=cO-cL
cP=28166884
cQ= *(*int32)(unsafe.Add(a,_consts[76]))
*(*int32)(unsafe.Add(a,_consts[76]))=cQ-1
goto an
}
func Fn23384(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aV,b,e,c,k,o,Y,x,i,Z,aa,ab,ac,aW,ad,ae int32
var aX,aY,af,ag,aZ,a0,a1,a2,ah,ai,a3,aj,a4,ak,a5,al int32
var a6,am,a7,a8,a9,ba,s,t,bb,an,ao,f,ap,bc,bd,be int32
var p,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,C,u int32
var aq,q,D,ar,d,bs,bt,as,bu,bv,J,at,y,K,bw,L int32
var N,O,P,au,bx,av,aw,by,bz,ax,bA,bB,ay,z,bC,bD int32
var bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT int32
var E,bU,bV,bW,bX,F,bY,bZ,b0,az,b1,aA,v,Q,b2,aB int32
var g,b3,aC,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg int32
var ch,ci,cj,ck,cl,w,cm,cn,co,cp,cq,cr,G,cs,ct,cu int32
var cv,l,aD,A,j,aE,aF,cw,h,aG,cx,cy,R,aH,aI,cz int32
var cA,cB,H,S,T,cC,cD,cE,cF,B,aJ,U,aK,V,cG,cH int32
var cI,cJ,cK,cL,cM,cN,cO,cP,aL,cQ,cR,n,aM,cS,cT int32
var aN,aO,aP,aQ,aR,I,W,aS,r int64
var aT,aU,X float64
_,_,_,_,_,_,_,_=bc,bN,bP,bX,cg,ci,cO,cS
aV=m.G0
b=aV-208
m.G0=b
e= *_i32(a,uint32(l2))
c= *_i32(a,uint32(e)+20)
k=b+20
o= *_i32(a,uint32(l0)+4)
if uint32(o)<=uint32(l1){goto t
}
x= *_i32(a,uint32(l0))
i=x+l1
Z=int32(*_u8(a,uint32(i)))
aa=int32(uint32(Z)>>4)
if uint32(Z)<=191{s=aa
t=1
goto f
}
switch aa-12{case 0:goto u
case 1:goto v
case 2:goto w
default:}
ah=l1+8
if uint32(o)<=uint32(ah){goto x
}
a3=int32(*_u8(a,uint32(i+1)))
if a3!=0{goto y
}
a4=int32(*_u8(a,uint32(i+2)))
if a4!=0{goto z
}
a5=int32(*_u8(a,uint32(i+3)))
if a5!=0{goto A
}
a6=int32(*_u8(a,uint32(i+4)))
if a6!=0{goto B
}
a7=int32(*_u8(a,uint32(ah+x)))
a8=int32(*_u8(a,uint32(i+6)))
a9=int32(*_u8(a,uint32(i+5)))
ba=int32(*_u8(a,uint32(i+7)))
s=a7|(a8<<16|a9<<24|ba<<8)
t=9
f:aN=base.I64_extend_i32_u(t)+(base.I64_extend_i32_u(s)+base.I64_extend_i32_u(l1))
if uint64(base.I64_extend_i32_u(o))<uint64(aN){goto C
}
D:an=s
ao=t
E: *_i32(a,uint32(k))=an
f=ao
c:if f==0{goto F
}
be= *_i32(a,uint32(l0))
p=be+l1
bf=int32(*_u8(a,uint32(p)))
switch bf&15{case 0:goto G
case 1:goto H
case 2:goto I
case 3,4:goto J
case 5,6:goto K
case 7,10:goto L
case 8,9:goto M
case 11,12:goto N
default:n=e
}
d:aM=1
*_i32(a,uint32(l2)+20)=aM
cS=Fn22917(m,n,9243949,-1,aM,-1)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
b:m.G0=b+208
return
t:Y=0
*_i32(a,uint32(k))=Y
f=Y
goto c
w:af=l1+4
if uint32(o)<=uint32(af){goto O
}
aZ=int32(*_u8(a,uint32(af+x)))
a0=int32(*_u8(a,uint32(i+2)))
a1=int32(*_u8(a,uint32(i+1)))
a2=int32(*_u8(a,uint32(i+3)))
s=aZ|(a0<<16|a1<<24|a2<<8)
t=5
goto f
v:ad=l1+2
if uint32(o)<=uint32(ad){goto P
}
aX=int32(*_u8(a,uint32(ad+x)))
aY=int32(*_u8(a,uint32(i+1)))
s=aX|aY<<8
t=3
goto f
u:ab=l1+1
if!(uint32(o)<=uint32(ab)){aW=int32(*_u8(a,uint32(ab+x)))
s=aW
t=2
goto f
}
ac=0
*_i32(a,uint32(k))=ac
f=ac
goto c
P:ae=0
*_i32(a,uint32(k))=ae
f=ae
goto c
O:ag=0
*_i32(a,uint32(k))=ag
f=ag
goto c
x:ai=0
*_i32(a,uint32(k))=ai
f=ai
goto c
y:aj=0
*_i32(a,uint32(k))=aj
f=aj
goto c
z:ak=0
*_i32(a,uint32(k))=ak
f=ak
goto c
A:al=0
*_i32(a,uint32(k))=al
f=al
goto c
B:am=0
*_i32(a,uint32(k))=am
f=am
goto c
C:bb= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(o-bb))<uint64(aN){an=0
ao=0
goto E
}
goto D
F:ap=1
*_i32(a,uint32(l2)+20)=ap
bc=Fn22917(m,e,9243949,-1,ap,-1)
a=m.M
bd=m.ExcPending
if bd==0{goto b
}
a:return
e:Fn22993(m,l2)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto b
N:switch l3{case 0:goto Q
default:case 2:goto h
}
R:cM= *_i32(a,uint32(b)+20)
r=0
*_i64(a,uint32(b)+160)=r
*_i64(a,uint32(b)+168)=r
*_i64(a,uint32(b)+176)=r
*_i64(a,uint32(b)+184)=r
*_i64(a,uint32(b)+192)=r
*_i64(a,uint32(b)+200)=r
*_i32(a,uint32(b)+156)=cM+f
*_i32(a,uint32(b)+152)=p
*_i32(a,uint32(b)+24)=l2
cN=1
*_u16(a,uint32(b)+48)=uint16(cN)
*_i64(a,uint32(b)+40)=r
*_i64(a,uint32(b)+32)=100
*_i32(a,uint32(b)+28)=b+50
cO=Fn23402(m,b+152,0,b+24)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
aL=0
Fn23403(m,b+24,aL,aL)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto b
M:G= *_i32(a,uint32(b)+20)
aS=base.I64_extend_i32_u(G)+1
if c!=0{goto S
}
cu=Fn22859(m,aS)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
l=cu
T:if l==0{goto e
}
aD=0
if G!=0{goto U
}
V=aD
V:cG=0
*_u8(a,uint32(V+l))=uint8(cG)
Fn22991(m,l2,l,V,1,15567)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
goto b
L:cq= *_i32(a,uint32(b)+20)
Fn22991(m,l2,f+p,cq,1,-1)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto b
i:b2= *_i32(a,uint32(l0))
aB=b2+l1+Q
if aB==0{goto e
}
g=Fn22872(m,c,base.I64_extend_i32_s(v)+1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if g==0{goto e
}
if v!=0{goto W
}
X:aC=0
*_u8(a,uint32(g+v))=uint8(aC)
b4=Fn23116(m,g,b+8)
a=m.M
if c==aC{goto l
}
b5= *_i32(a,uint32(c)+356)
if uint32(b5)<=uint32(g){goto m
}
b6= *_i32(a,uint32(c)+348)
if uint32(b6)<=uint32(g){goto Y
}
b8= *_i32(a,uint32(c)+352)
if uint32(g)<uint32(b8){goto m
}
b9= *_i32(a,uint32(c)+336)
*_i32(a,uint32(g))=b9
*_i32(a,uint32(c)+336)=g
j:w= *_i32(a,uint32(l2))
if b4<=0{n=w
goto d
}
X= *_f64(a,uint32(b)+8)
cm=int32(*_u8(a,uint32(w)+17))
if cm&144!=0{goto Z
}
co=1
*_u16(a,uint32(w)+16)=uint16(co)
aa:if base.F64_ne(X,X)!=0{goto b
}
cp=8
*_u16(a,uint32(w)+16)=uint16(cp)
*_f64(a,uint32(w))=X
goto b
K:aA= *_i32(a,uint32(b)+20)
if aA==0{n=e
goto d
}
v=aA
Q=f
goto i
J: *_i64(a,uint32(b)+24)=0
C= *_i32(a,uint32(b)+20)
if C==0{n=e
goto d
}
u=int32(*_u8(a,uint32(f+p)))
if u==45{goto ab
}
q=C
D=f
ac:ar=D+p
if ar==0{goto e
}
d=Fn22872(m,c,base.I64_extend_i32_s(q)+1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if d==0{goto e
}
if q!=0{goto ad
}
ae:bt=0
*_u8(a,uint32(q+d))=uint8(bt)
as=b+24
aO=0
bu=int32(*_u8(a,uint32(d)))
if bu!=48{goto n
}
bv=int32(*_u8(a,uint32(d)+1))
if bv|32!=120{goto n
}
J=1
af:at=1
y=J+at
K=int32(*_u8(a,uint32(d+J+at)))
if K==48{J=y
goto af
}
bw=int32(*_u8(a,uint32(K)+uint32(_consts[77])))
if bw&8==0{goto ag
}
L=K
N=y
aP=aO
ah:O=1
aQ=base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(L<<(uint(O)%32)))>>7)&9+L)&15)|aP<<4
P=N+O
au=int32(*_u8(a,uint32(d+N+O)))
bx=int32(*_u8(a,uint32(au)+uint32(_consts[77])))
if bx&8!=0{L=au
N=P
aP=aQ
goto ah
}
av=P
aR=aQ
aw=d+P
ai: *_i64(a,uint32(as))=aR
if 16<av-y{ay=2
goto o
}
by=int32(*_u8(a,uint32(aw)))
z=base.B2i32(by!=0)
aj:if c==0{goto p
}
bC= *_i32(a,uint32(c)+356)
if uint32(bC)<=uint32(d){goto q
}
bD= *_i32(a,uint32(c)+348)
if uint32(bD)<=uint32(d){goto ak
}
bF= *_i32(a,uint32(c)+352)
if uint32(d)<uint32(bF){goto q
}
bG= *_i32(a,uint32(c)+336)
*_i32(a,uint32(d))=bG
*_i32(a,uint32(c)+336)=d
k:if z==0{goto al
}
bX=base.B2i32(u!=45)
if u!=45{goto r
}
if z!=3{goto r
}
F= *_i32(a,uint32(l2))
bY=int32(*_u8(a,uint32(F)+17))
if bY&144!=0{goto am
}
b0=4
*_u16(a,uint32(F)+16)=uint16(b0)
*_i64(a,uint32(F))=int64(-9223372036854775807-1)
goto b
I:bo= *_i32(a,uint32(b)+20)
if bo!=0{n=e
goto d
}
bp=int32(*_u8(a,uint32(e)+17))
if bp&144!=0{goto an
}
br=4
*_u16(a,uint32(e)+16)=uint16(br)
*_i64(a,uint32(e))=0
goto b
H:bk= *_i32(a,uint32(b)+20)
if bk!=0{n=e
goto d
}
bl=int32(*_u8(a,uint32(e)+17))
if bl&144!=0{goto ao
}
bn=4
*_u16(a,uint32(e)+16)=uint16(bn)
*_i64(a,uint32(e))=1
goto b
G:bg= *_i32(a,uint32(b)+20)
if bg!=0{n=e
goto d
}
bh=int32(*_u8(a,uint32(e)+17))
if bh&144==0{bj=1
*_u16(a,uint32(e)+16)=uint16(bj)
goto b
}
Fn22918(m,e)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto b
ao:Fn22916(m,e,1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto b
an:Fn22916(m,e,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto b
ab:if C==1{n=e
goto d
}
aq=1
q=C-aq
D=f+aq
goto ac
ad:base.MemoryCopy(m,d,ar,q)
goto ae
o:z=ay
goto aj
n:bz=Fn38005(m,d,9363044)
a=m.M
ax=bz&1073741823
bA=int32(*_u8(a,uint32(d+ax)))
bB=Fn23037(m,d,as,ax+base.B2i32(bA!=0),1)
a=m.M
ay=bB
goto o
ag:av=y
aR=aO
aw=d+y
goto ai
p:bJ= *(*int32)(unsafe.Add(a,_consts[72]))
if bJ!=0{goto ap
}
aq:bR= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[bR].(func(*base.Module,int32))(m,d)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto k
q:bH= *_i32(a,uint32(c)+528)
if bH==0{goto p
}
Fn22852(m,c,d)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto k
ak:bE= *_i32(a,uint32(c)+344)
*_i32(a,uint32(d))=bE
*_i32(a,uint32(c)+344)=d
goto k
ap:bK= *(*int32)(unsafe.Add(a,_consts[74]))
bL=m.T0[bK].(func(*base.Module,int32)int32)(m,d)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN=28166848
bO= *(*int32)(unsafe.Add(a,_consts[75]))
*(*int32)(unsafe.Add(a,_consts[75]))=bO-bL
bP=28166884
bQ= *(*int32)(unsafe.Add(a,_consts[76]))
*(*int32)(unsafe.Add(a,_consts[76]))=bQ-1
goto aq
al:I= *_i64(a,uint32(b)+24)
if I<0{goto ar
}
if u==45{goto as
}
W=I
at:E= *_i32(a,uint32(l2))
bU=int32(*_u8(a,uint32(E)+17))
if bU&144!=0{goto au
}
bW=4
*_u16(a,uint32(E)+16)=uint16(bW)
*_i64(a,uint32(E))=W
goto b
ar:aT=base.F64_convert_i64_u(I)
if u==45{goto av
}
aU=aT
aw:Fn22995(m,l2,aU)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto b
av:aU=base.F64_neg(aT)
goto aw
as:W=0-I
goto at
au:Fn22916(m,E,W)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto b
r:if u!=45{goto s
}
if z==1{goto s
}
az=1
v=q+az
Q=D-az
goto i
am:Fn22916(m,F,int64(-9223372036854775807-1))
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto b
s:if z!=1{v=q
Q=D
goto i
}
b1= *_i32(a,uint32(l2))
n=b1
goto d
W:base.MemoryCopy(m,g,aB,v)
goto X
l:cc= *(*int32)(unsafe.Add(a,_consts[72]))
if cc!=0{goto ax
}
ay:ck= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[ck].(func(*base.Module,int32))(m,g)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto j
m:ca= *_i32(a,uint32(c)+528)
if ca==0{goto l
}
Fn22852(m,c,g)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto j
Y:b7= *_i32(a,uint32(c)+344)
*_i32(a,uint32(g))=b7
*_i32(a,uint32(c)+344)=g
goto j
ax:cd= *(*int32)(unsafe.Add(a,_consts[74]))
ce=m.T0[cd].(func(*base.Module,int32)int32)(m,g)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg=28166848
ch= *(*int32)(unsafe.Add(a,_consts[75]))
*(*int32)(unsafe.Add(a,_consts[75]))=ch-ce
ci=28166884
cj= *(*int32)(unsafe.Add(a,_consts[76]))
*(*int32)(unsafe.Add(a,_consts[76]))=cj-1
goto ay
Z:Fn22918(m,w)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
goto aa
S:cs=Fn22872(m,c,aS)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
l=cs
goto T
U:A=0
j=aD
az:aE=A+(f+p)
aF=int32(*_u8(a,uint32(aE)))
if aF==92{goto aA
}
*_u8(a,uint32(j+l))=uint8(aF)
aJ=A
U=j+1
aB:aK=aJ+1
if uint32(aK)<uint32(G){A=aK
j=U
goto az
}
V=U
goto V
aA:cw=Fn23395(m,aE,G-A,b+24)
a=m.M
h= *_i32(a,uint32(b)+24)
if uint32(h)<=127{goto aC
}
if uint32(h)<=2047{goto aD
}
if uint32(h)<=65535{goto aE
}
if h==629145{B=j
goto g
}
H=j+l
S=63
T=128
cC=h&S|T
*_u8(a,uint32(H+3))=uint8(cC)
cD=int32(uint32(h)>>18)|240
*_u8(a,uint32(H))=uint8(cD)
cE=int32(uint32(h)>>6)&S|T
*_u8(a,uint32(H+2))=uint8(cE)
cF=int32(uint32(h)>>12)&S|T
*_u8(a,uint32(H+1))=uint8(cF)
B=j+4
g:aJ=A+cw-1
U=B
goto aB
aC: *_u8(a,uint32(j+l))=uint8(h)
B=j+1
goto g
aD:aG=j+l
cx=h&63|128
*_u8(a,uint32(aG+1))=uint8(cx)
cy=int32(uint32(h)>>6)|192
*_u8(a,uint32(aG))=uint8(cy)
B=j+2
goto g
aE:R=j+l
aH=63
aI=128
cz=h&aH|aI
*_u8(a,uint32(R+2))=uint8(cz)
cA=int32(uint32(h)>>12)|224
*_u8(a,uint32(R))=uint8(cA)
cB=int32(uint32(h)>>6)&aH|aI
*_u8(a,uint32(R+1))=uint8(cB)
B=j+3
goto g
h:cK= *_i32(a,uint32(b)+20)
Fn22991(m,l2,p,cK+f,0,-1)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
goto b
Q:cI= *_i32(a,uint32(l2)+4)
cJ=int32(*_u8(a,uint32(cI)+8))
if cJ&16==0{goto R
}
goto h
goto h
}
func Fn24703(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aq,ar,as,W,y,g,d,j,e,z,at,au,av,X,o,A int32
var Y,B,C,D,E,Z,aw,ax,ay,aa,F,G,p,ab,H,I int32
var J,az,aA,aB,q,K,aC,aD,aE,r,L,s,N,ac,t,k int32
var aF,O,ad,l,aG,ae,b,P,Q,R,af,aH,ag,aI,aJ,h int32
var aK,ah,ai,aL,n,S,u,v,w,aM,aj,aN,aO,aP,aQ,c int32
var T,aR,ak,aS,aT,f,al,U,i,am,an,ao,x,aU int32
var aV,aW,aX,aY,ap,V int64
_=aS
aq=m.G0
ar=m.G4
if aq-ar<65536{goto m
}
as=m.G0
m.G0=as-32
W=l4+1
if 40<uint32(W){goto n
}
if l2==0{goto o
}
y=l0+104
g=l1
d=l2
j=0
p:e= *_i32(a,uint32(l0)+76)
z=0
at= *_i32(a,uint32(l0)+72)
switch at{case 0:goto q
case 1:goto r
case 2:goto s
case 3:goto t
case 4:goto u
default:i=z
case 7:goto v
case 8:ao=j
goto w
}
e:am=i+j
an=d-i
if an!=0{g=g+i
d=an
j=am
goto p
}
ao=am
w:x=ao
f:aU=m.G0
m.G0=aU+32
return x
m:base.Wasm_trap_unreachable()
for{}
n:x= -1
goto f
o:x=0
goto f
g: *_i64(a,uint32(l0)+80)=V
i=U
goto e
b:U=0
V=0
goto g
a:if j!=0{goto x
}
al=f
y:x=al
goto f
c:switch c+2{case 0,1:f=c
goto a
case 2:goto z
default:}
if uint32(c-268435456)<2{f=c
goto a
}
i=c
goto e
A:aP=Fn24704(m,l0,g,d,l3,W)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto d
}
c=aP
goto c
u: *_i32(a,uint32(l0)+100)=0
ap=0
*_i64(a,uint32(l0)+92)=ap
*_i64(a,uint32(l0)+72)=7
U=z
V=ap
goto g
B: *_i32(a,uint32(l0)+72)=2
aO= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+76)=aO
goto b
v:aG= *_i32(a,uint32(l0)+88)
if aG==0{goto A
}
ae= -1
if 38<l4{f=ae
goto a
}
b=z
P=0
Q=g
R=d
h:af= *_i32(a,uint32(l0)+96)
aH= *_i32(a,uint32(l0)+100)
if(base.B2i32(uint32(af)<uint32(aH))|P)&1!=0{goto C
}
n=af
D:S= *_i32(a,uint32(l0)+100)
if n==0{goto E
}
u=S-n
if n==S{goto k
}
if u==0{goto k
}
base.MemoryCopy(m,y,n+y,u)
k: *_i32(a,uint32(l0)+100)=u
*_i32(a,uint32(l0)+96)=0
v=u
F:if 256<=uint32(v){goto G
}
w=Fn24704(m,l0,v+y,256-v,l3,l4+2)
a=m.M
aM=m.ExcPending
if aM!=0{goto d
}
switch w+2{case 0,1:goto H
case 2:goto I
default:}
if 2<=uint32(w-268435456){goto J
}
H:if b!=0{goto K
}
aj=w
L:c=aj
goto c
t:aX= *_i64(a,uint32(l0)+80)
O=base.I32_wrap_i64(aX)
if uint32(O)<=1{goto M
}
*_i64(a,uint32(l0)+72)=4
goto b
i:L=Fn37997(m,r)
a=m.M
aV= *_i64(a,uint32(l0)+80)
s=base.I32_wrap_i64(aV)
if uint32(s)<uint32(L){goto N
}
N=s-L
if 1<uint32(N){goto O
}
ac=N+9836296
t=2-N
P:if uint32(t)<uint32(d){goto Q
}
k=d
R:if k!=0{goto S
}
T:aW= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(l0)+80)=aW+base.I64_extend_i32_u(k)
if t!=0{i=k
goto e
}
O:aF= *_i32(a,uint32(e)+4)
*_i32(a,uint32(l0)+76)=aF
goto b
r:if e==0{goto B
}
aE= *_i32(a,uint32(e))
r=aE
goto i
s:if e==0{goto U
}
o= *_i32(a,uint32(e))
A=8924402
Y=12
if o==0{goto V
}
B=int32(*_u8(a,uint32(o)))
if B==0{goto W
}
C=o+1
D=A
E=Y
Z=B
X:aw=int32(*_u8(a,uint32(Z)+uint32(_consts[78])))
ax=int32(*_u8(a,uint32(D)))
ay=int32(*_u8(a,uint32(ax)+uint32(_consts[78])))
if aw!=ay{goto Y
}
aa=1
F=D+aa
G=E-aa
p=int32(*_u8(a,uint32(C)))
if p==0{H=F
I=p
J=G
goto l
}
ab=1
if E!=ab{C=C+ab
D=F
E=G
Z=p
goto X
}
H=F
I=p
J=G
l:if J==0{goto Z
}
az=int32(*_u8(a,uint32(I)+uint32(_consts[78])))
aA=int32(*_u8(a,uint32(H)))
aB=int32(*_u8(a,uint32(aA)+uint32(_consts[78])))
q=base.B2i32(az==aB)
j:K= *_i32(a,uint32(e))
if q==0{r=K
goto i
}
aC=int32(*_u8(a,uint32(K)+12))
if aC!=58{r=K
goto i
}
*_i32(a,uint32(l0)+72)=2
aD= *_i32(a,uint32(e)+4)
*_i32(a,uint32(l0)+76)=aD
goto b
q:au= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+76)=au
av= *_i32(a,uint32(l0)+12)
if av&2!=0{goto aa
}
X=1
ab: *_i32(a,uint32(l0)+72)=X
goto b
aa:X=4
goto ab
U: *_i32(a,uint32(l0)+72)=3
goto b
V:q=base.B2i32(o|A==0)&1
goto j
W:H=A
I=B
J=Y
goto l
Y:q=0
goto j
Z:q=1
goto j
N:ac=r+s
t=L-s
goto P
Q:k=t
goto R
S:base.MemoryCopy(m,g,ac,k)
goto T
M:ad=2-O
if uint32(ad)<uint32(d){goto ac
}
l=d
ad:if l!=0{goto ae
}
af:aY= *_i64(a,uint32(l0)+80)
U=l
V=aY+base.I64_extend_i32_u(l)
goto g
ac:l=ad
goto ad
ae:base.MemoryCopy(m,g,O+9836296,l)
goto af
ag:b=b+h
Q=h+Q
R=R-h
goto h
C:ag=P&1
aI= *_i32(a,uint32(l0)+88)
aJ= *_i32(a,uint32(aI)+4)
h=m.T0[aJ].(func(*base.Module,int32,int32,int32,int32)int32)(m,Q,R,ag,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto d
}
if h!=0{goto ah
}
if ag!=0{c=b
goto c
}
aL= *_i32(a,uint32(l0)+96)
n=aL
goto D
d:return 0
ah:ah=2
if uint32(ah)<=uint32(h+ah){goto ag
}
if b!=0{goto ai
}
ai=h
aj:c=ai
goto c
ai:ai=b
goto aj
E:v=S
goto F
G:if b!=0{c=b
goto c
}
f=ae
goto a
J:aN= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=aN+w
goto h
I:P=1
goto h
K:aj=b
goto L
z: *_i64(a,uint32(l0)+80)=0
*_i64(a,uint32(l0)+72)=8
T=0
aR= *_i32(a,uint32(l0)+8)
if aR!=2{f=T
goto a
}
ak= *_i32(a,uint32(l0)+36)
if ak==0{f=T
goto a
}
aS=Fn37923(m,ak)
a=m.M
aT=m.ExcPending
if aT!=0{goto d
}
*_i32(a,uint32(l0)+36)=0
f=T
goto a
x:al=j
goto y
}
func Fn24704(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var B,o,R,b,C,p,f,d,j,g,D,S,T,w,E,k int32
var q,F,G,H,I,l,r,x,y,J,n,z,s,U,K,V int32
var t,h,L,N,i,W,X,Y,O,A,P,Z,aa,ab,ac,ad int32
var ae,c,e,u int32
var Q,af,ag,ah,ai,aj,ak,al,v,am int64
B=l4+1
if 40<uint32(B){goto k
}
o= *_i32(a,uint32(l0)+360)
if uint32(o+1)<2{u=o
goto d
}
if uint32(o-268435456)<2{u=o
goto d
}
Q= *_i64(a,uint32(l0)+64)
if Q== -1{goto g
}
af= *_i64(a,uint32(l0)+80)
if af<Q{goto g
}
e=0
a: *_i32(a,uint32(l0)+360)=e
u=e
d:return u
k:return-1
g:R= *_i32(a,uint32(l0)+8)
switch R-2{case 0:goto l
default:case 2:goto m
}
h:P= *_i32(a,uint32(l0)+20)
if P==0{goto n
}
Z=int32(*_u8(a,uint32(l0)+12))
if Z&4==0{goto o
}
p:ac= *_i32(a,uint32(l0)+32)
ad=m.T0[P].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,1,l2,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto i
}
c=ad
e:switch c+2{case 0:u=c
goto d
case 1,2:e=c
goto a
default:}
if uint32(c-268435456)<2{e=c
goto a
}
am= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(l0)+80)=am+base.I64_extend_i32_u(c)
e=c
goto a
l:i= *_i32(a,uint32(l0)+36)
if i==0{goto h
}
W= *_i32(a,uint32(i)+68)
if W<0{goto q
}
Y=Fn37920(m,i)
a=m.M
O= *_i32(a,uint32(i))
if Y==0{A=O
goto j
}
Fn37921(m,i)
a=m.M
A=O
j:if int32(uint32(A)>>4)&1==0{goto h
}
e=0
goto a
m:if B==40{goto r
}
b= *_i32(a,uint32(l0)+32)
C=b+12
p=b- -64
f=l1
d=l2
j=0
s:g= *_i32(a,uint32(b)+68)
D=0
S= *_i32(a,uint32(b)+64)
switch S{case 0,4:goto t
default:h=D
case 5:goto u
case 6:goto v
case 7:goto w
case 8:c=j
goto e
}
f:L=h+j
N=d-h
if N!=0{f=f+h
d=N
j=L
goto s
}
c=L
goto e
r:e= -1
goto a
b: *_i64(a,uint32(b)+72)=v
h=t
goto f
c:t=0
v=0
goto b
w:if g==0{goto x
}
s=Fn24703(m,g,f,d,l3,l4+2)
a=m.M
U=m.ExcPending
if U!=0{goto i
}
switch s+2{case 0,1:goto y
case 2:goto z
default:}
if 2<=uint32(s-268435456){h=s
goto f
}
y:if j!=0{goto A
}
K=s
B:c=K
goto e
v:if g!=0{goto C
}
ak= *_i64(a,uint32(p)+8)
r=base.I32_wrap_i64(ak)
if uint32(r)<46{goto D
}
x=r-46
if 4<=uint32(x){z=0
goto E
}
y=4-x
J=x+9836207
F:if uint32(y)<uint32(d){goto G
}
n=d
H:if n!=0{goto I
}
J:al= *_i64(a,uint32(p)+8)
*_i64(a,uint32(p)+8)=al+base.I64_extend_i32_u(n)
z=n
E:if z!=0{h=z
goto f
}
K: *_i32(a,uint32(b)+68)=g
*_i32(a,uint32(b)+64)=7
goto c
u:ag= *_i64(a,uint32(b)+72)
w=base.I32_wrap_i64(ag)
if uint32(w)<=3{goto L
}
*_i32(a,uint32(b)+68)=g
*_i32(a,uint32(b)+64)=6
goto c
t: *_i32(a,uint32(b)+64)=5
T= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+68)=T
t=D
v=2
goto b
L:E=4-w
if uint32(E)<uint32(d){goto M
}
k=d
N:if k!=0{goto O
}
P:ah= *_i64(a,uint32(b)+72)
t=k
v=ah+base.I64_extend_i32_u(k)
goto b
M:k=E
goto N
O:base.MemoryCopy(m,f,w+9510586,k)
goto P
C:ai= *_i64(a,uint32(b)+72)
q=base.I32_wrap_i64(ai)
if uint32(q)<=45{goto Q
}
F=q-46
if 1<uint32(F){goto K
}
G=F+9836296
H=48
R:I=H-q
if uint32(I)<uint32(d){goto S
}
l=d
T:if l!=0{goto U
}
V:aj= *_i64(a,uint32(b)+72)
t=l
v=aj+base.I64_extend_i32_u(l)
goto b
Q:G=q+C
H=46
goto R
S:l=I
goto T
U:base.MemoryCopy(m,f,G,l)
goto V
D:y=46-r
J=C+r
goto F
G:n=y
goto H
I:base.MemoryCopy(m,f,J,n)
goto J
x: *_i32(a,uint32(p))=8
goto c
z: *_i32(a,uint32(b)+64)=5
V= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b)+68)=V
goto c
i:return 0
A:K=j
goto B
q:X= *_i32(a,uint32(i))
A=X
goto j
n:e=0
goto a
o:aa=int32(*_u8(a,uint32(l3)))
if aa==0{ab=1
*_u8(a,uint32(l3))=uint8(ab)
goto p
}
return-2
}
func Fn24827(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aY,aZ,a0,b,e,a1,a2,a3,V,W,X,a4,B,Y,Z,a5 int32
var a6,aa,l,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj int32
var r,ab,C,ac,n,bk,ad,bl,bm,bn,ae,bo,bp,bq,br,bs int32
var bt,af,bu,D,ag,bv,E,bw,bx,ah,by,bz,h,bA,bB,ai int32
var bC,s,aj,bD,ak,bE,i,al,am,F,bF,G,bG,an,bH,H int32
var bI,bJ,g,bK,bL,I,bM,ao,bN,bO,t,bP,bQ,bR,bS,bT int32
var bU,u,bV,ap,bW,bX,bY,bZ,aq,b0,b1,ar,b2,as,b3,b4 int32
var at,v,b5,J,b6,b7,b8,b9,ca,au,av,cb,aw,cc,cd,ax int32
var ce,ay,cf,cg,ch,ci,cj,ck,cl,f,cm,az,aA,cn,co,cp int32
var K,cq,w,cr,cs,ct,cu,aB,cv,aC,cw,cx,cy,cz,aD,aE int32
var x,cA,cB,cC,cD,aF,cE,aG,cF,cG,cH,L,aH,cI,N,aI int32
var cJ,O,d,aJ,P,cK,aK,cL,aL,cM,aM,aN,cN,aO,cO,cP int32
var cQ,cR,cS,cT,cU,aP,cV,cW,cX,cY,j,aQ,cZ,c0,c int32
var c1,Q,c2,c3,y,aR,c4,R,c5,k,c6,z,c7,S,aS,T int64
var aT,U,c8,aU,o,aV,aW,p,c9,A,da,q,aX int64
_,_,_,_,_=bg,bM,cJ,cR,cY
aY=m.G0
aZ=m.G4
if aY-aZ<65536{goto p
}
a0=m.G0
b=a0-384
m.G0=b
e=Fn24524(m,l0,8398663)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=1
*_u8(a,uint32(l1))=uint8(a2)
if e==0{goto q
}
a3=int32(*_u8(a,uint32(l0)+2166))
if a3&1!=0{goto r
}
t= *_i32(a,uint32(e)+8)
bP=int32(*_u8(a,uint32(e)+12))
if bP==1{goto s
}
bT=Fn14066(m,t,b+240)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
u=bT
t:if u== -1{goto u
}
R= *_i64(a,uint32(b)+328)
*_i64(a,uint32(l0)+2288)=R
bV= *_i32(a,uint32(b)+264)
ap=base.B2i32(t== -1)|base.B2i32(bV&61440==16384)
*_u8(a,uint32(e)+12)=uint8(ap)
c5= *_i64(a,uint32(b)+288)
bW= *_i32(a,uint32(l0)+1916)
if bW!=0{goto g
}
bX=int32(*_u8(a,uint32(l0)+1066))
if bX==0{goto g
}
bY=Fn25134(m,l0,R)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY!=0{goto g
}
c=0
b:m.G0=b+384
return c
p:base.Wasm_trap_unreachable()
for{}
a:return 0
q:c=2
goto b
r:V= *_i32(a,uint32(e))
W=47
X=Fn37989(m,V,W)
a=m.M
a4=int32(*_u8(a,uint32(X)))
if a4==W{goto v
}
B=0
w:Y=0
*_u8(a,uint32(b)+239)=uint8(Y)
Z=37
if B==Y{c=Z
goto b
}
a5=int32(*_u8(a,uint32(B)+1))
if a5==0{c=Z
goto b
}
c1= *_i64(a,uint32(l0)+1920)
a6= *_i32(a,uint32(l0)+900)
*_i32(a,uint32(b)+80)=a6
if c1==0{goto x
}
aa=268439553
y:l=Fn14064(m,V,aa,b+80)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if l<0{goto z
}
Q= *_i64(a,uint32(l0)+1928)
if Q!= -1{goto A
}
B:c2= *_i64(a,uint32(l0)+1920)
if c2<0{goto C
}
D:bj=m.G0
r=bj-16
m.G0=r
ab=b+180
C=0
*_i32(a,uint32(ab))=C
ac=b+96
*_i32(a,uint32(ac))=C
n= *_i32(a,uint32(l0)+20)
if n==C{goto E
}
ad= *_i32(a,uint32(l0)+740)
if ad==0{goto F
}
bm=int32(*_u8(a,uint32(n)+488))
if bm&64!=0{goto G
}
ae= *_i32(a,uint32(n)+240)
if ae!=0{goto H
}
I:bs= *_i32(a,uint32(l0)+740)
bt= *(*int32)(unsafe.Add(a,_consts[79]))
af=m.T0[bt].(func(*base.Module,int32)int32)(m,bs)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
D= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(D)+240)=af
ag= *_i32(a,uint32(l0)+740)
if af==0{goto J
}
*_i32(a,uint32(D)+244)=ag
E=D
K:bw=int32(*_u16(a,uint32(E)+488))
bx=bw|64
*_u16(a,uint32(E)+488)=uint16(bx)
ah= *_i32(a,uint32(l0)+20)
by= *_i32(a,uint32(ah)+240)
*_i32(a,uint32(ac))=by
bz= *_i32(a,uint32(ah)+244)
*_i32(a,uint32(ab))=bz
h=0
e:m.G0=r+16
if h!=0{I=h
goto i
}
L:bA= *_i32(a,uint32(b)+96)
bB= *_i32(a,uint32(b)+180)
ai=Fn25035(m,l0,bA,bB,b+228,b+239)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if ai!=0{g=ai
goto c
}
s= *_i32(a,uint32(b)+228)
if s==0{goto M
}
y= *_i64(a,uint32(l0)+1920)
if y!=0{goto N
}
aj=s
O:bD= *_i32(a,uint32(b)+96)
i=aj
al=bD
P:am=55
F=Fn14037(m,l,al,i)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
G=0
bG=base.B2i32(G<=F)
if G<=F{goto Q
}
an=G
R: *_i32(a,uint32(b+232))=an
if bG==0{g=am
goto c
}
bH= *_i32(a,uint32(b)+232)
if bH!=i{g=am
goto c
}
if i!=0{goto S
}
T:H=Fn24819(m,l0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if H!=0{g=H
goto c
}
bJ=int32(*_u8(a,uint32(b)+239))
if bJ&1==0{goto L
}
g=H
c:if g!=0{I=g
goto i
}
bK=Fn24805(m,l0)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
I=bK
i:bM=Fn14042(m,l)
a=m.M
ao= *_i32(a,uint32(l0)+20)
bN=int32(*_u16(a,uint32(ao)+488))
bO=bN&65471
*_u16(a,uint32(ao)+488)=uint16(bO)
c=I
goto b
v:B=X
goto w
x:aa=268472320
goto y
z:a8= *_i32(a,uint32(e))
*_i32(a,uint32(b)+48)=a8
Fn24486(m,l0,8843782,b+48)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
c=23
goto b
A:if 0<=Q{goto U
}
*_i64(a,uint32(l0)+1128)=0
bc=int32(*_u8(a,uint32(l0)+1564))
bd=bc& -3
*_u8(a,uint32(l0)+1564)=uint8(bd)
V:goto B
U: *_i64(a,uint32(l0)+1128)=Q
ba=int32(*_u8(a,uint32(l0)+1564))
bb=ba|2
*_u8(a,uint32(l0)+1564)=uint8(bb)
goto V
C:be=Fn14066(m,l,b+240)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be==0{c3= *_i64(a,uint32(b)+288)
*_i64(a,uint32(l0)+1920)=c3
goto D
}
bg=Fn14042(m,l)
a=m.M
bh= *_i32(a,uint32(e))
*_i32(a,uint32(b)+64)=bh
Fn24486(m,l0,8617105,b- -64)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
c=23
goto b
E:Fn24486(m,l0,8948571,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
h=2
goto e
F:Fn24486(m,l0,9434194,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
h=2
goto e
G:Fn24486(m,l0,9023581,0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
h=81
goto e
H:bo= *_i32(a,uint32(n)+244)
if uint32(ad)<=uint32(bo){E=n
goto K
}
bp= *(*int32)(unsafe.Add(a,_consts[80]))
m.T0[bp].(func(*base.Module,int32))(m,ae)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(l0)+20)
*_i64(a,uint32(br)+240)=0
goto I
J: *_i32(a,uint32(r))=ag
Fn24486(m,l0,8581921,r)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
h=27
goto e
M:g=0
goto c
W: *_i64(a,uint32(l0)+1920)=0
ak=base.I32_wrap_i64(y)
bE= *_i32(a,uint32(b)+96)
i=s-ak
al=bE+ak
goto P
N:aR=base.I64_extend_i32_u(s)
if y<aR{goto W
}
*_i64(a,uint32(l0)+1920)=y-aR
aj=0
goto O
Q:an=F
goto R
S:c4= *_i64(a,uint32(l0)+1136)
*_i64(a,uint32(l0)+1136)=c4+base.I64_extend_i32_u(i)
Fn24962(m,l0+1152,i)
a=m.M
goto T
j:cl=m.G0
f=cl-32
m.G0=f
cm=int32(*_u8(a,uint32(l0)+2165))
if cm&2==0{goto k
}
az= *_i32(a,uint32(l0)+1916)
if az==0{goto k
}
*_i32(a,uint32(f)+12)=az
aA=f+12
cn=Fn25415(m,aA,f+24,9223372036854775807)
a=m.M
co=Fn25413(m,aA,45)
a=m.M
if co!=0{goto f
}
cp=Fn25415(m,f+12,f+16,9223372036854775807)
a=m.M
if cp!=0{goto X
}
if cn!=0{goto Y
}
aS= *_i64(a,uint32(f)+16)
T= *_i64(a,uint32(f)+24)
if aS<T{goto f
}
aT=aS-T
if aT==9223372036854775807{goto f
}
*_i64(a,uint32(l0)+128)=aT+1
*_i64(a,uint32(l0)+1920)=T
h:K=0
Z:m.G0=f+32
if K!=0{c=K
goto b
}
U= *_i64(a,uint32(l0)+1920)
if U<0{goto aa
}
o=U
ab:if 0<o{goto ac
}
aV=z
ad:aW= *_i64(a,uint32(l0)+128)
if 0<aW{goto ae
}
p=aV
af:w=base.B2i32(u!= -1)&base.B2i32(0<p)
if w!=0{goto ag
}
A=o
ah:if A!=0{goto ai
}
aj:aC=Fn24768(m,l0,b+96,b+180)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if aC!=0{j=aC
goto d
}
cx=int32(*_u8(a,uint32(e)+12))
if cx==0{goto ak
}
cG= *_i32(a,uint32(e))
cH=m.G0
L=cH-16
m.G0=L
aH=Fn14097(m,cG,L+12,28254700,28254704,1)
a=m.M
if aH== -1{goto al
}
cI= *(*int32)(unsafe.Add(a,_consts[81]))
N=Fn37757(m,aH,cI,67117060)
a=m.M
if N== -1{O=0
goto l
}
aI=Fn14072(m,N)
a=m.M
if aI!=0{O=aI
goto l
}
cJ=Fn14042(m,N)
a=m.M
O=0
l:d=O
am:m.G0=L+16
if d==0{goto an
}
aJ=Fn37726(m,d)
a=m.M
if aJ!=0{goto ao
}
ap:cO= *_i32(a,uint32(d))
cP= *_i32(a,uint32(d)+16)
Fn38023(m,cP)
a=m.M
cQ= *_i32(a,uint32(d)+32)
Fn38023(m,cQ)
a=m.M
Fn38023(m,d)
a=m.M
cR=Fn14042(m,cO)
a=m.M
m:cS=Fn24805(m,l0)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
j=cS
d:aQ= *_i32(a,uint32(l0)+20)
cZ=int32(*_u16(a,uint32(aQ)+488))
c0=cZ&65503
*_u16(a,uint32(aQ)+488)=uint16(c0)
c=j
goto b
s:bQ= *_i32(a,uint32(e))
bR=Fn14104(m,bQ,b+240)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
u=bR
goto t
u:z= -1
goto j
g:if ap!=0{goto aq
}
k=c5
ar:if 0<=k{goto as
}
at:b4=m.G0
at=16
v=b4-at
m.G0=v
*_i64(a,uint32(v)+8)=R
b5=Fn37814(m,v+8,b+180)
a=m.M
m.G0=v+at
if b5!=0{goto au
}
J=43
av:if J!=0{c=J
goto b
}
b6= *_i32(a,uint32(b)+188)
*_i32(a,uint32(b+16))=b6
c6= *_i64(a,uint32(b)+180)
*_i64(a,uint32(b+20))=base.I64_rotl(c6,int64(32))
b7= *_i32(a,uint32(b)+192)
*_i32(a,uint32(b)+4)=b7
b8= *_i32(a,uint32(b)+200)
*_i32(a,uint32(b)+12)=b8+1900
b9= *_i32(a,uint32(b)+196)
ca= *_i32(a,uint32(b9<<2)+uint32(_consts[82]))
*_i32(a,uint32(b)+8)=ca
au= *_i32(a,uint32(b)+204)
if au!=0{goto aw
}
av=6
ax:cb= *_i32(a,uint32(av<<2)+uint32(_consts[83]))
*_i32(a,uint32(b))=cb
aw=b+96
cc=Fn24725(m,aw,80,9835492,b)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ax=Fn25019(m,l0,4,aw,cc)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if ax!=0{c=ax
goto b
}
ay=Fn25019(m,l0,4,9836296,2)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ay!=0{c=ay
goto b
}
if 0<=k{goto ay
}
*_i64(a,uint32(l0)+1232)=0
ci=int32(*_u8(a,uint32(l0)+1564))
cj=ci& -5
*_u8(a,uint32(l0)+1564)=uint8(cj)
az:ck=int32(*_u8(a,uint32(l0)+279))
if ck&1==0{z=k
goto j
}
c=0
goto b
aq:k= -1
goto ar
as: *_i64(a,uint32(b)+32)=k
aq=b+96
b0=Fn24725(m,aq,80,9835269,b+32)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
ar=Fn25019(m,l0,4,aq,b0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if ar!=0{c=ar
goto b
}
as=Fn25019(m,l0,4,24602432,22)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if as!=0{c=as
goto b
}
goto at
au:J=0
goto av
aw:av=au-1
goto ax
ay: *_i64(a,uint32(l0)+1232)=k
cg=int32(*_u8(a,uint32(l0)+1564))
ch=cg|4
*_u8(a,uint32(l0)+1564)=uint8(ch)
goto az
f:K=33
goto Z
k: *_i64(a,uint32(l0)+128)= -1
goto h
X:c7= *_i64(a,uint32(f)+24)
*_i64(a,uint32(l0)+1920)=c7
goto h
Y:S= *_i64(a,uint32(f)+16)
if S==0{goto f
}
*_i64(a,uint32(l0)+128)=S
*_i64(a,uint32(l0)+1920)=0-S
goto h
aa:if u!= -1{c8= *_i64(a,uint32(b)+288)
aU=c8+U
*_i64(a,uint32(l0)+1920)=aU
o=aU
goto ab
}
Fn24486(m,l0,9474115,0)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
c=26
goto b
n:cV= *_i32(a,uint32(d))
cW= *_i32(a,uint32(d)+16)
Fn38023(m,cW)
a=m.M
cX= *_i32(a,uint32(d)+32)
Fn38023(m,cX)
a=m.M
Fn38023(m,d)
a=m.M
cY=Fn14042(m,cV)
a=m.M
j=aP
goto d
aA:Fn24486(m,l0,8669268,0)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
c=36
goto b
ac:if z<o{goto aA
}
aV=z-o
goto ad
ae:p=aW
goto af
ag:if 0<=p{goto aB
}
*_i64(a,uint32(l0)+1232)=0
ct=int32(*_u8(a,uint32(l0)+1564))
cu=ct& -5
*_u8(a,uint32(l0)+1564)=uint8(cu)
aC:c9= *_i64(a,uint32(l0)+1920)
A=c9
goto ah
aB: *_i64(a,uint32(l0)+1232)=p
cr=int32(*_u8(a,uint32(l0)+1564))
cs=cr|4
*_u8(a,uint32(l0)+1564)=uint8(cs)
goto aC
ai:aB=36
cv=int32(*_u8(a,uint32(e)+12))
if cv!=0{c=aB
goto b
}
da=Fn14067(m,t,A,0)
a=m.M
if da!=A{c=aB
goto b
}
goto aj
ak:q=p
aD:cy= *_i32(a,uint32(b)+96)
cz= *_i32(a,uint32(b)+180)
aD=cz-1
if base.B2i32(q<base.I64_extend_i32_u(aD))&w!=0{goto aE
}
aE=aD
aF:x=Fn14034(m,t,cy,aE)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if x<=0{goto m
}
cB= *_i32(a,uint32(b)+96)
cC=0
*_u8(a,uint32(cB+x))=uint8(cC)
if w&base.B2i32(q==0)!=0{goto m
}
cD= *_i32(a,uint32(b)+96)
aF=Fn25019(m,l0,1,cD,x)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if aF!=0{j=aF
goto d
}
if w!=0{goto aG
}
aX=0
aH:aG=Fn24819(m,l0)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if aG==0{q=q-aX
goto aD
}
j=aG
goto d
aE:aE=base.I32_wrap_i64(q)
goto aF
aG:aX=base.I64_extend_i32_u(x)
goto aH
al: *(*int32)(unsafe.Add(a,_consts[84]))=44
d=0
goto am
an:j=26
goto d
ao:P=aJ
aI:cK=int32(*_u8(a,uint32(P)+9))
if cK!=46{goto aJ
}
o:aO=Fn37726(m,d)
a=m.M
if aO!=0{P=aO
goto aI
}
goto ap
aJ:aK=P+9
cL=Fn37997(m,aK)
a=m.M
aL=Fn25019(m,l0,1,aK,cL)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if aL!=0{aP=aL
goto n
}
aM=1
aN=Fn25019(m,l0,aM,9843598,aM)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if aN!=0{aP=aN
goto n
}
goto o
goto o
}
func Fn25117(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ag,b,ah,l,ai,n,aj,o,d,e,ak,p,al,am,an,q int32
var ao,ap,aq,ar,r,s,as,at,au,t,av,aw,ax,u,ay,az int32
var aA,aB,v,w,aC,aD,aE,x,aF,aG,aH,y,aI,aJ,f,aK int32
var h,g,z,A,aL,aM,aN,B,aO,aP,aQ,C,aR,aS,D,aT int32
var E,aU,aV,aW,aX,aY,F,aZ,a0,a1,G,H,a2,a3,I,J int32
var a4,a5,K,L,a6,a7,N,O,a8,c,a9,ba,P,i,Q,bb int32
var R,bc,bd,be,S,T,bf,U,bg,V,W,bh,bi,bj,X,bk int32
var bl,j,Y,bm,k,Z,aa,bn,bo,ab,bp,bq,ac,br,bs,ad int32
var ae,bt,af,bu,bv int32
ag=m.G0
b=ag-224
m.G0=b
ah=int32(*_u8(a,uint32(l0)+1075))
if ah&64==0{goto b
}
l= *_i32(a,uint32(l0)+2064)
if l!=0{goto o
}
p:if l1==60{goto q
}
n=9188353
r: *_i32(a,uint32(b)+208)=n
Fn24489(m,l0,9609305,b+208)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
s:if 3<=uint32(l3){goto t
}
if l3!=2{goto b
}
u:bt=int32(*_u8(a,uint32(l0)+1075))
if bt&64==0{goto b
}
af= *_i32(a,uint32(l0)+2064)
if af!=0{goto v
}
j:Fn24489(m,l0,9543329,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
b:m.G0=b+224
return
o:ai= *_i32(a,uint32(l)+4)
if ai<=0{goto s
}
goto p
q:n=9310167
goto r
a:return
t:o=l2+l3
d=int32(*_u8(a,uint32(o-1)))
e=int32(*_u8(a,uint32(o-2)))
if base.B2i32(e==255)&base.B2i32(d==240)!=0{goto i
}
ak=int32(*_u8(a,uint32(l0)+1075))
if ak&64==0{goto k
}
p= *_i32(a,uint32(l0)+2064)
if p!=0{goto w
}
x:Fn24489(m,l0,9603655,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
k:if uint32(e)<=39{goto y
}
ar= *_i32(a,uint32(l0)+1072)
r=ar&1073741824
if 236<=uint32(e){goto z
}
if r==0{goto d
}
t= *_i32(a,uint32(l0)+2064)
if t!=0{goto A
}
B: *_i32(a,uint32(b)+192)=e
Fn24489(m,l0,9604029,b+192)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d:if uint32(d)<=39{goto C
}
aB= *_i32(a,uint32(l0)+1072)
v=aB&1073741824
if 236<=uint32(d){goto D
}
if v==0{goto e
}
x= *_i32(a,uint32(l0)+2064)
if x!=0{goto E
}
F: *_i32(a,uint32(b)+144)=d
Fn24489(m,l0,9106399,b+144)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
e:aH=int32(*_u8(a,uint32(l0)+1075))
if aH&64==0{goto i
}
y= *_i32(a,uint32(l0)+2064)
if y!=0{goto G
}
H:Fn24489(m,l0,9716927,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
i:f=l3-2
if uint32(f)<=1{goto u
}
aK= *_i32(a,uint32(l0)+1072)
h=aK&1073741824
g=int32(*_u8(a,uint32(l2)))
if uint32(g)<=39{goto I
}
if h==0{goto f
}
C= *_i32(a,uint32(l0)+2064)
if C!=0{goto J
}
K: *_i32(a,uint32(b)+96)=g
Fn24489(m,l0,9524455,b+96)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
f:D=int32(*_u8(a,uint32(l2)))
if D==31{goto L
}
a0=int32(*_u8(a,uint32(l2)+1))
switch a0{case 0:goto M
case 1:goto N
case 2:goto O
case 3:goto P
default:P=D
}
Q:switch P&255-24{case 0,11:goto R
default:case 15:goto S
}
if f==2{goto b
}
i=l2+2
Q=l3-4
T:bb=int32(*_u8(a,uint32(l0)+1075))
if bb&64==0{goto l
}
R= *_i32(a,uint32(l0)+2064)
if R!=0{goto U
}
V:bd=int32(*_u8(a,uint32(i)))
*_i32(a,uint32(b)+16)=bd
Fn24489(m,l0,8432609,b+16)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
l:S=1
T=Q-S
if T!=0{i=i+S
Q=T
goto T
}
goto b
w:al= *_i32(a,uint32(p)+4)
if al<=0{goto k
}
goto x
y:an=int32(*_u8(a,uint32(l0)+1075))
if an&64==0{goto d
}
q= *_i32(a,uint32(l0)+2064)
if q!=0{goto W
}
X:ap= *_i32(a,uint32(e<<2)+uint32(_consts[85]))
*_i32(a,uint32(b)+160)=ap
Fn24489(m,l0,9604756,b+160)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto d
W:ao= *_i32(a,uint32(q)+4)
if ao<=0{goto d
}
goto X
z:if r==0{goto d
}
s= *_i32(a,uint32(l0)+2064)
if s!=0{goto Y
}
Z:at= *_i32(a,uint32(e<<2)+uint32(_consts[86]))
*_i32(a,uint32(b)+176)=at
Fn24489(m,l0,9604756,b+176)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto d
Y:as= *_i32(a,uint32(s)+4)
if as<=0{goto d
}
goto Z
A:av= *_i32(a,uint32(t)+4)
if av<=0{goto d
}
goto B
C:ax=int32(*_u8(a,uint32(l0)+1075))
if ax&64==0{goto e
}
u= *_i32(a,uint32(l0)+2064)
if u!=0{goto aa
}
ab:az= *_i32(a,uint32(d<<2)+uint32(_consts[85]))
*_i32(a,uint32(b)+112)=az
Fn24489(m,l0,8635152,b+112)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto e
aa:ay= *_i32(a,uint32(u)+4)
if ay<=0{goto e
}
goto ab
D:if v==0{goto e
}
w= *_i32(a,uint32(l0)+2064)
if w!=0{goto ac
}
ad:aD= *_i32(a,uint32(d<<2)+uint32(_consts[86]))
*_i32(a,uint32(b)+128)=aD
Fn24489(m,l0,8635152,b+128)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto e
ac:aC= *_i32(a,uint32(w)+4)
if aC<=0{goto e
}
goto ad
E:aF= *_i32(a,uint32(x)+4)
if aF<=0{goto e
}
goto F
G:aI= *_i32(a,uint32(y)+4)
if aI<=0{goto i
}
goto H
I:z=g-24
if 15<uint32(z){goto m
}
if int32(1)<<(uint(z)%32)&34945==0{goto m
}
if h==0{goto f
}
A= *_i32(a,uint32(l0)+2064)
if A!=0{goto ae
}
af:aM= *_i32(a,uint32(g<<2)+uint32(_consts[85]))
*_i32(a,uint32(b)+80)=aM
Fn24489(m,l0,8635152,b+80)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto f
m:if h==0{goto f
}
B= *_i32(a,uint32(l0)+2064)
if B!=0{goto ag
}
ah:aP= *_i32(a,uint32(g<<2)+uint32(_consts[85]))
*_i32(a,uint32(b)+64)=aP
Fn24489(m,l0,9532898,b- -64)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto f
ae:aL= *_i32(a,uint32(A)+4)
if aL<=0{goto f
}
goto af
ag:aO= *_i32(a,uint32(B)+4)
if aO<=0{goto f
}
goto ah
J:aR= *_i32(a,uint32(C)+4)
if aR<=0{goto f
}
goto K
L:if uint32(f)<5{goto b
}
aT=int32(*_u8(a,uint32(l0)+1075))
if aT&64==0{goto b
}
E= *_i32(a,uint32(l0)+2064)
if E!=0{goto ai
}
aj:aV=int32(*_u8(a,uint32(l2)+2))
aW=int32(*_u8(a,uint32(l2)+1))
aX=int32(*_u8(a,uint32(l2)+4))
aY=int32(*_u8(a,uint32(l2)+3))
F=8
*_i32(a,uint32(b)+4)=aX|aY<<(uint(F)%32)
*_i32(a,uint32(b))=aV|aW<<(uint(F)%32)
Fn24489(m,l0,9104656,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
ai:aU= *_i32(a,uint32(E)+4)
if aU<=0{goto b
}
goto aj
c:ba=int32(*_u8(a,uint32(l2)))
P=ba
goto Q
g:Fn24489(m,l0,c,0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto c
P:a7=int32(*_u8(a,uint32(l0)+1075))
if a7&64==0{goto c
}
N=9301527
O= *_i32(a,uint32(l0)+2064)
if O==0{c=N
goto g
}
a8= *_i32(a,uint32(O)+4)
if a8<=0{goto c
}
c=N
goto g
O:a5=int32(*_u8(a,uint32(l0)+1075))
if a5&64==0{goto c
}
K=9169218
L= *_i32(a,uint32(l0)+2064)
if L==0{c=K
goto g
}
a6= *_i32(a,uint32(L)+4)
if 0<a6{c=K
goto g
}
goto c
N:a3=int32(*_u8(a,uint32(l0)+1075))
if a3&64==0{goto c
}
I=9311770
J= *_i32(a,uint32(l0)+2064)
if J==0{c=I
goto g
}
a4= *_i32(a,uint32(J)+4)
if 0<a4{c=I
goto g
}
goto c
M:a1=int32(*_u8(a,uint32(l0)+1075))
if a1&64==0{goto c
}
G=9214982
H= *_i32(a,uint32(l0)+2064)
if H==0{c=G
goto g
}
a2= *_i32(a,uint32(H)+4)
if 0<a2{c=G
goto g
}
goto c
S:bi=int32(*_u8(a,uint32(l2)+1))
if bi!=0{goto b
}
bj=int32(*_u8(a,uint32(l0)+1075))
if bj&64==0{goto n
}
X= *_i32(a,uint32(l0)+2064)
if X!=0{goto ak
}
al:Fn24489(m,l0,9718121,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
n:if uint32(f)<4{goto b
}
j=l2+3
Y=l3-5
am:bm= *_i32(a,uint32(l0)+1072)
k=bm&1073741824
Z=int32(*_u8(a,uint32(j)))
switch Z{case 0:goto an
case 1:goto ao
default:}
if k==0{goto h
}
ac= *_i32(a,uint32(l0)+2064)
if ac!=0{goto ap
}
aq: *_i32(a,uint32(b)+48)=Z
Fn24489(m,l0,9136224,b+48)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
h:ad=1
ae=Y-ad
if ae!=0{j=j+ad
Y=ae
goto am
}
goto b
R:bf=int32(*_u8(a,uint32(l0)+1075))
if bf&64==0{goto b
}
U= *_i32(a,uint32(l0)+2064)
if U!=0{goto ar
}
as:V=2
*_i32(a,uint32(b)+36)=l2+V
if f!=V{goto at
}
W=0
au: *_i32(a,uint32(b)+32)=W
Fn24489(m,l0,9584467,b+32)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto b
U:bc= *_i32(a,uint32(R)+4)
if bc<=0{goto l
}
goto V
ar:bg= *_i32(a,uint32(U)+4)
if bg<=0{goto b
}
goto as
at:W=l3-4
goto au
ak:bk= *_i32(a,uint32(X)+4)
if bk<=0{goto n
}
goto al
ao:if k==0{goto h
}
ab= *_i32(a,uint32(l0)+2064)
if ab!=0{goto av
}
aw:Fn24489(m,l0,9611202,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto h
an:if k==0{goto h
}
aa= *_i32(a,uint32(l0)+2064)
if aa!=0{goto ax
}
ay:Fn24489(m,l0,9716809,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto h
ax:bn= *_i32(a,uint32(aa)+4)
if bn<=0{goto h
}
goto ay
av:bp= *_i32(a,uint32(ab)+4)
if bp<=0{goto h
}
goto aw
ap:br= *_i32(a,uint32(ac)+4)
if br<=0{goto h
}
goto aq
v:bu= *_i32(a,uint32(af)+4)
if bu<=0{goto b
}
goto j
goto j
}
func Fn26201(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var n,bh,G,H,bi,I,bj,h,J,bk,bl,bm,o,K,L,e int32
var bn,bo,bp,bq,br,N,O,P,Q,R,S,T,U,V,W,bs int32
var X,bt,bu,bv,bw,bx,Y,by,Z,bz,bA,bB,bC,aa,bD,bE int32
var f,p,bF,bG,bH,q,ab,ac,b,bI,bJ,bK,bL,bM,bN,bO int32
var bP,bQ,bR,i,ad,r,ae,s,af,ag,ah,t,ai,aj,ak,al int32
var am,an,ao,bS,ap,bT,u,aq,ar,c,co,bU,bV,bW,bX,bY int32
var v,as,j,at,w,au,av,aw,x,ax,ay,az,aA,aB,aC,aD int32
var cp,aE,bZ,aF,b0,b1,aG,aH,y,d,b2,b3,b4,b5,b6,b7 int32
var cq,z,aI,k,aJ,A,aK,B,aL,C,aM,aN,aO,aP,aQ,cr int32
var aR,aS,b8,aT,aU,D,g,cs,b9,ca,aV,aW,aX,aY,aZ,a0 int32
var a1,a2,a3,a4,cb,a5,cc,cd,ct,ce,a6,cf,cg,a7,ch,a8 int32
var E,l,ci,cj,cu,F,a9,ba,bb,bc,bd,ck,be,bf,bg,cl int32
var cm,cv,cn int32
n=0
switch l4-1{case 0:bh=0
if bh<l1{G=l1
}else{G=bh
}
H=3
bi=l0+l3<<(uint(H)%32)
I=l3<<2
bj=l0+I
if l2<=H{h=H
}else{h=l2
}
J=2
bk=l6+l7*(h-1)<<(uint(J)%32)
bl=l6+l7*(h-J)<<(uint(J)%32)
if l5==0{b8=l7<<2
aT=l0+l3*12
aU=l6+b8
D=n
for{if D==G{break
}
g=D<<2
cs= *_i32(a,uint32(bi+g))
b9= *_i32(a,uint32(g+bj))
ca= *_i32(a,uint32(l0+g))
*_i32(a,uint32(l6+g))=b9+ca
aW=cs
aY=b9
a0=h-3
a2=aU
a4=aT
a5=ca
aV=aW
aX=aY
aZ=a0
a1=a2
a3=a4
cb=a5
for{cc=aV+aX
cd=cc+cb
if aZ!=0{*_i32(a,uint32(a1))=cd
ct= *_i32(a,uint32(a3))
aW=ct
aY=aV
a0=aZ-1
a2=a1+b8
a4=a3+I
a5=aX
aV=aW
aX=aY
aZ=a0
a1=a2
a3=a4
cb=a5
continue
}
break
break
}
*_i32(a,uint32(g+bl))=cd
*_i32(a,uint32(g+bk))=cc
ce=4
aT=aT+ce
aU=aU+ce
D=D+1
continue
break
}
}else{bm=l7<<2
o=n
K=l0+l3*12
L=l6+bm
for{if o==G{break
}
e=o<<2
bn= *_i32(a,uint32(bi+e))
bo= *_i32(a,uint32(e+bj))
bp=bo*bo
bq= *_i32(a,uint32(l0+e))
br=bq*bq
*_i32(a,uint32(l6+e))=bp+br
O=bp
Q=bn*bn
S=h-3
U=L
W=K
X=br
N=O
P=Q
R=S
T=U
V=W
bs=X
for{bt=N+P
bu=bt+bs
if R!=0{*_i32(a,uint32(T))=bu
bv= *_i32(a,uint32(V))
O=P
Q=bv*bv
S=R-1
U=T+bm
W=V+I
X=N
N=O
P=Q
R=S
T=U
V=W
bs=X
continue
}
break
break
}
*_i32(a,uint32(e+bl))=bu
*_i32(a,uint32(e+bk))=bt
bw=4
o=o+1
K=K+bw
L=L+bw
continue
break
}
}
a6=0
if a6<l2{cf=l2
}else{cf=a6
}
cg=3
if l1<=cg{a7=cg
}else{a7=l1
}
ch=2
a8=l6+12
E=a6
for{if cf==E{break
}
l=l6+l7*E<<2
ci= *_i32(a,uint32(l+4))
cj= *_i32(a,uint32(l))
*_i32(a,uint32(l))=ci+cj
cu= *_i32(a,uint32(l+8))
a9=a8
bb=ci
bd=cu
be=cj
bg=a7-3
F=a9
ba=bb
bc=bd
ck=be
bf=bg
for{cl=ba+bc
cm=cl+ck
if bf!=0{*_i32(a,uint32(F-8))=cm
cv= *_i32(a,uint32(F))
a9=F+4
bb=bc
bd=cv
be=ba
bg=bf-1
F=a9
ba=bb
bc=bd
ck=be
bf=bg
continue
}
break
break
}
cn=l+(a7-ch)<<(uint(ch)%32)
*_i32(a,uint32(cn))=cm
*_i32(a,uint32(cn+4))=cl
a8=a8+l7<<2
E=E+1
continue
break
}
case 1:bx=0
if bx<l1{Y=l1
}else{Y=bx
}
by=2
Z=l7<<(uint(by)%32)
bz=l6+Z
bA=l0+l3<<4
bB=l0+l3*12
bC=l0+l3<<3
aa=l3<<(uint(by)%32)
bD=l0+aa
bE=5
if l2<=bE{f=bE
}else{f=l2
}
p=2
bF=l6+l7*(f-1)<<(uint(p)%32)
bG=l6+l7*(f-p)<<(uint(p)%32)
bH=l6+l7*(f-3)<<(uint(p)%32)
if l5!=0{q=n
ab=l0+l3*20
ac=l6+l7<<3
for{if q==Y{break
}
b=q<<2
bI= *_i32(a,uint32(bA+b))
bJ= *_i32(a,uint32(b+bB))
bK= *_i32(a,uint32(b+bD))
bL=bK*bK
bM= *_i32(a,uint32(l0+b))
bN=bM*bM
bO= *_i32(a,uint32(b+bC))
bP=bO*bO
bQ=bL+bN+bP
*_i32(a,uint32(l6+b))=bQ
bR=bJ*bJ
*_i32(a,uint32(b+bz))=bQ+bR
ad=bL
ae=bP
af=bR
ah=f-5
ai=bI*bI
ak=ab
am=ac
ao=bN
i=ad
r=ae
s=af
ag=ah
t=ai
aj=ak
al=am
an=ao
for{if ag!=0{*_i32(a,uint32(al))=i+t+an+r+s
bS= *_i32(a,uint32(aj))
ad=r
ae=s
af=t
ah=ag-1
ai=bS*bS
ak=aj+aa
am=al+Z
ao=i
i=ad
r=ae
s=af
ag=ah
t=ai
aj=ak
al=am
an=ao
continue
}
break
break
}
ap=r+s+t
*_i32(a,uint32(b+bH))=ap+(i+an)
*_i32(a,uint32(b+bG))=i+ap
*_i32(a,uint32(b+bF))=ap
bT=4
q=q+1
ab=ab+bT
ac=ac+bT
continue
break
}
}else{u=n
aq=l0+l3*20
ar=l6+l7<<3
for{if u==Y{break
}
c=u<<2
co= *_i32(a,uint32(bA+c))
bU= *_i32(a,uint32(c+bB))
bV= *_i32(a,uint32(c+bC))
bW= *_i32(a,uint32(c+bD))
bX= *_i32(a,uint32(l0+c))
bY=bV+(bW+bX)
*_i32(a,uint32(l6+c))=bY
*_i32(a,uint32(c+bz))=bU+bY
as=bU
at=bW
au=co
aw=f-5
ax=bV
az=aq
aB=ar
aD=bX
v=as
j=at
w=au
av=aw
x=ax
ay=az
aA=aB
aC=aD
for{if av!=0{*_i32(a,uint32(aA))=j+w+aC+x+v
cp= *_i32(a,uint32(ay))
as=w
at=x
au=cp
aw=av-1
ax=v
az=ay+aa
aB=aA+Z
aD=j
v=as
j=at
w=au
av=aw
x=ax
ay=az
aA=aB
aC=aD
continue
}
break
break
}
aE=v+x+w
*_i32(a,uint32(c+bH))=aE+(j+aC)
*_i32(a,uint32(c+bG))=aE+j
*_i32(a,uint32(c+bF))=aE
bZ=4
u=u+1
aq=aq+bZ
ar=ar+bZ
continue
break
}
}
aF=0
if aF<l2{b0=l2
}else{b0=aF
}
b1=5
if l1<=b1{aG=b1
}else{aG=l1
}
aH=l6+20
y=aF
for{if b0==y{break
}
d=l6+l7*y<<2
b2= *_i32(a,uint32(d+8))
b3=d+4
b4= *_i32(a,uint32(b3))
b5= *_i32(a,uint32(d))
b6=b2+(b4+b5)
*_i32(a,uint32(d))=b6
b7= *_i32(a,uint32(d+12))
*_i32(a,uint32(b3))=b6+b7
cq= *_i32(a,uint32(d+16))
aI=aH
aJ=b4
aK=b2
aL=cq
aM=b7
aO=aG-5
aQ=b5
z=aI
k=aJ
A=aK
B=aL
C=aM
aN=aO
aP=aQ
for{if aN!=0{*_i32(a,uint32(z-12))=k+B+aP+A+C
cr= *_i32(a,uint32(z))
aI=z+4
aJ=A
aK=C
aL=cr
aM=B
aO=aN-1
aQ=k
z=aI
k=aJ
A=aK
B=aL
C=aM
aN=aO
aP=aQ
continue
}
break
break
}
aR=d+(aG-3)<<2
aS=A+C+B
*_i32(a,uint32(aR+8))=aS
*_i32(a,uint32(aR+4))=k+aS
*_i32(a,uint32(aR))=aS+(k+aP)
aH=l7<<2+aH
y=y+1
continue
break
}
default:}
return
}
func Fn29282(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var aR,cw,b,cx,e,cy,cz,C,f,d,k,aS,aT,cA,c,D int32
var cB,aU,V,aV,aW,aX,aY,cC,aZ,a0,a1,cD,a2,a3,a4,a5 int32
var a6,a7,W,X,t,cE,a8,a9,ba,bb,bc,bd,Y,Z,aa,ab int32
var ac,be,l,ad,bf,ae,bg,cF,af,bh,i,u,E,ag,cG,bi int32
var v,w,cH,cI,cJ,cK,ah,cL,cM,cN,bj,cO,cP,bk,g,h int32
var cQ,bl,cR,cS,cT,cU,bm,cV,x,F,ai,cW,aj,bn,bo,bp int32
var bq,br,ak,al,n,bs,am,bt,an,o,p,q,cX,cY,cZ,c0 int32
var c1,c2,c3,ao,bu,bv,bw,ap,G,bx,aq,ar,as,at,c4,by int32
var c5,bz,c6,au,bA,bB,bC,av,H,bD,aw,I,bE,c7,c8,bF int32
var ax,bG,bH,bI,ay,J,bJ,az,aA,aB,aC,c9,bK,da,bL,aD int32
var bM,bN,bO,aE,K,bP,aF,L,bQ,db,dc,dd,de,df,dg,dh int32
var di,dj,dk,aG,dl,dm,y,aH,dn,do,z,dp,N,O,dq,dr int32
var j,bR,ds,dt,du,dv,dw,aI,dx,aJ,dy,P,Q,r,R,bS int32
var dz,dA,dB,A,s,bT,dC,dD,dE,dF,bU,dG,dH,bV,bW,dI int32
var dJ,dK,dL,bX,bY,dM,dN,bZ,dO,aK,b0,b1,b2,b3,b4,b5 int32
var S,b6,b7,b8,b9,ca,cb,T,cc,cd,ce,cf,cg,aL,ch,ci int32
var cj,ck,cl,cm,aM,cn,co,aN,cp,cq,cr,cs,aO,ct,cu,cv int32
var dP,dQ,B,U,aP,dR,dS,dT,dU,dV,aQ int32
var dW,dX,dY,dZ,d0,d1,d2,d3 int64
aR=0
cw=m.G0
b=cw-112
m.G0=b
cx= *_i32(a,uint32(l1)+uint32(_consts[87]))
e= *_i32(a,uint32(cx))
base.MemoryFill(m,b+48,aR,int32(60))
if l10!=0{goto o
}
C=aR
p:f=int32(*_u8(a,uint32(l2)+uint32(_consts[89])))
d=int32(*_u8(a,uint32(l2)+uint32(_consts[90])))
k=l4<<2
aS=k-l7
aT=0
cA= *_i32(a,uint32(l0)+uint32(_consts[91]))
c=cA& -16
D=aT-c
if l9==aT{goto e
}
if C==0{goto e
}
cB= *_i32(a,uint32(l0)+uint32(_consts[93]))
aU=cB+c
V=l3<<2
aV=V+f
if aU<l8+aV{goto q
}
aW=l8
r:if aS<D{goto s
}
aX=l7
t:if V-l8<D{goto u
}
aY=l8
v:cC= *_i32(a,uint32(l0)+uint32(_consts[92]))
aZ=cC+c
a0=k+d
if aZ<l7+a0{goto w
}
a1=l7
x:Y=a1
Z=aY
aa=aW
ab=aX
f:ac= *_i32(a,uint32(l0)+uint32(_consts[94]))
be=int32(*_u8(a,uint32(l2)+uint32(_consts[95])))
l= *_i32(a,uint32(l1)+40)
ad=int32(*_i8(a,uint32(e)+16))
bf=0
ae= *_i32(a,uint32(l0+ad<<2)+uint32(_consts[96]))
if 7<uint32((ad-1)&255){af=bf
goto g
}
bg= *_i32(a,uint32(l0+ad&255<<2)+uint32(_consts[97]))
if bg== -1{af=0
goto g
}
cF= *_i32(a,uint32(l0+bg<<2)+uint32(_consts[98]))
af=cF
g:if af!=ae{goto y
}
bh=bf
z:if ae!=0{goto A
}
i=0
B:if i!=0{goto C
}
D:bk=8
g=e+bk
h= *_i32(a,uint32(l1)+288)
cQ= *_i32(a,uint32(l1)+uint32(_consts[99]))
if cQ!=bk{goto E
}
aj=1
bn=base.B2i32(ac==aj)
bo=int32(uint32(d)>>5)+3
bp=be+aj
bq= -16
br=Y&bq
ak=ab&bq
al=br+(ak+d)
n=Fn26111(m,8,al<<(uint(aj)%32))
a=m.M
bs= -16
am=Z&bs
bt=aa&bs
an=am+(bt+f)
o=Fn26111(m,8,an<<1)
a=m.M
p=Fn26111(m,8,d<<1)
a=m.M
q=Fn26111(m,8,f<<1)
a=m.M
if n==0{goto c
}
if o==0{goto c
}
if p==0{goto c
}
if q!=0{goto F
}
c:if n!=0{goto G
}
H:if o!=0{goto I
}
J:if p!=0{goto K
}
L:if q!=0{goto M
}
N:c1= *_i32(a,uint32(l1)+uint32(_consts[100]))
Fn26098(m,c1,2,8863412,0)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
F:c3= *_i32(a,uint32(l1)+272)
ao=0
if ao<al{goto O
}
bu=ao
P:bv=0
if bv<f{goto Q
}
bw=bv
R:ap=c3-ak
G=ao
S:if G!=bu{goto T
}
c6= *_i32(a,uint32(l1)+272)
au=0
if au<an{goto U
}
bA=au
V:bB=0
if bB<d{goto W
}
bC=bB
X:av=c6-h*am
H=au
Y:if H!=bA{goto Z
}
bF= *_i32(a,uint32(l1)+24)
ax=0
if ax<d{goto aa
}
bG=ax
ab:bH=0
if bH<f{goto ac
}
bI=bH
ad:ay=bF
J=ax
ae:if J!=bG{goto af
}
aD=0
if aD<f{goto ag
}
bM=aD
ah:bN=0
if bN<d{goto ai
}
bO=bN
aj:aE=bF
K=aD
ak:if K!=bM{goto al
}
dd=int32(*_u8(a,uint32(l2)+uint32(_consts[101])))
de=Fn29281(m,n,p,dd,ak,br,bn,b+28)
a=m.M
*_u16(a,uint32(e)+10)=uint16(de)
df=Fn29281(m,o,q,be,am,bt,bn,b+24)
a=m.M
*_u16(a,uint32(e)+8)=uint16(df)
dg=base.B2i32(ac!=1)
if ac!=1{goto h
}
dh= *_i32(a,uint32(b)+28)
di= *_i32(a,uint32(b)+24)
if dh<di{goto am
}
dk=0
*_u16(a,uint32(e)+10)=uint16(dk)
h:aG= *_i32(a,uint32(l1)+24)
dl= *_i32(a,uint32(l1)+272)
dm= *_i32(a,uint32(l1)+288)
y= *_i32(a,uint32(g))
aH=dl+dm*base.I32_extend16_s(y)+y>>16
dn= *_i32(a,uint32(l0))
do= *_i32(a,uint32(dn+l2*56)+uint32(_consts[102]))
z=m.T0[do].(func(*base.Module,int32,int32,int32,int32)int32)(m,aG,l,aH,h)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
if dg&C==0{j=z
goto b
}
N= *_i32(a,uint32(b)+28)
O= *_i32(a,uint32(b)+24)
if O<=N{goto i
}
if z<=N{goto i
}
dq=0
*_u16(a,uint32(g))=uint16(dq)
j=N
b:bR=int32(uint32(y)>>16)
ds= *_i32(a,uint32(g))
if ds!=0{goto an
}
*_i32(a,uint32(l6))=j
P=j
Q=bR
r=aH
R=y
j:if C!=0{aK=P
goto k
}
*_i32(a,uint32(b)+12)=h+r
bS=1
*_i32(a,uint32(b)+8)=r+bS
*_i32(a,uint32(b)+4)=r-bS
*_i32(a,uint32(b))=r-h
dz= *_i32(a,uint32(l0))
dA= *_i32(a,uint32(dz+l2*56)+uint32(_consts[103]))
m.T0[dA].(func(*base.Module,int32,int32,int32,int32,int32))(m,aG,l,b,h,b+32)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
A=P
s=0
ao:if base.B2i32(s==16)==0{goto ap
}
dG= *_i32(a,uint32(b)+36)
dH= *_i32(a,uint32(b)+40)
if uint32(dG)<uint32(dH){goto aq
}
bV=1
ar:bW=bV+Q
dI= *_i32(a,uint32(l1)+272)
dJ= *_i32(a,uint32(l1)+288)
dK= *_i32(a,uint32(b)+32)
dL= *_i32(a,uint32(b)+44)
if uint32(dK)<uint32(dL){goto as
}
bX=1
at:bY=bX+R
dM= *_i32(a,uint32(l0))
dN= *_i32(a,uint32(dM+l2*56)+uint32(_consts[102]))
bZ=m.T0[dN].(func(*base.Module,int32,int32,int32,int32)int32)(m,aG,l,base.I32_extend16_s(bW)+(dI+dJ*base.I32_extend16_s(bY)),h)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if uint32(A)<=uint32(bZ){aK=A
goto k
}
*_i32(a,uint32(g))=bY&65535|bW<<16
aK=bZ
k:d0= *_i64(a,uint32(l1)+uint32(_consts[104]))
*_i64(a,uint32(b)+8)=d0
d1= *_i64(a,uint32(l1)+uint32(_consts[105]))
*_i64(a,uint32(b))=d1
b0= *_i32(a,uint32(b))
b1= -1024
b2=int32(*_i16(a,uint32(l5)+2))
b3=(b2+7)>>3
if b3<=b1{goto au
}
b4=b3
av:b5=b4-1023
if b5<b0{goto aw
}
S=b5
ax: *_i32(a,uint32(b))=S
b6= *_i32(a,uint32(b)+8)
b7= -1024
b8=int32(*_i16(a,uint32(l5)))
b9=(b8+7)>>3
if b9<=b7{goto ay
}
ca=b9
az:cb=ca-1023
if cb<b6{goto aA
}
T=cb
aB: *_i32(a,uint32(b)+8)=T
cc= *_i32(a,uint32(b)+4)
cd=1024
ce=b2>>3
if cd<=ce{goto aC
}
cf=ce
aD:cg=cf+1023
if cc<cg{goto aE
}
aL=cg
aF:if aL<S{goto aG
}
ch=aL
aH: *_i32(a,uint32(b)+4)=ch
ci= *_i32(a,uint32(b)+12)
cj=1024
ck=b8>>3
if cj<=ck{goto aI
}
cl=ck
aJ:cm=cl+1023
if ci<cm{goto aK
}
aM=cm
aL:if aM<T{goto aM
}
cn=aM
aN: *_i32(a,uint32(b)+12)=cn
co= *_i32(a,uint32(b))
aN=int32(*_i16(a,uint32(g)+2))
cp= *_i32(a,uint32(b)+4)
if aN<cp{goto aO
}
cq=cp
aP:if aN<co{goto aQ
}
cr=cq
aR: *_u16(a,uint32(g)+2)=uint16(cr)
cs= *_i32(a,uint32(b)+8)
aO=int32(*_i16(a,uint32(g)))
ct= *_i32(a,uint32(b)+12)
if aO<ct{goto aS
}
cu=ct
aT:if aO<cs{goto aU
}
cv=cu
aV: *_u16(a,uint32(g))=uint16(cv)
dP=int32(*_u16(a,uint32(e)+8))
dQ=int32(*_u16(a,uint32(e)+10))
*_i32(a,uint32(e)+8)=dP<<3&65528|dQ<<19
if i==0{goto l
}
B=l1+272
U=0
aW:if U==60{goto l
}
aP=b+48+U
dR= *_i32(a,uint32(aP)+16)
*_i32(a,uint32(B)+16)=dR
d2= *_i64(a,uint32(aP)+8)
*_i64(a,uint32(B)+8)=d2
d3= *_i64(a,uint32(aP))
*_i64(a,uint32(B))=d3
B=B+1336
U=U+20
goto aW
o:cy= *_i32(a,uint32(l0)+uint32(_consts[88]))
cz=int32(*_u8(a,uint32(cy)+28))
C=base.B2i32(l2==cz)
goto p
e:if aS<D{goto aX
}
a2=k+d
a3= *_i32(a,uint32(l0)+uint32(_consts[92]))
if a2+l7<=a3+c{W=l7
X=l7
goto aY
}
a4=a2
a5=a3
aZ:a6=c-a4+a5
if c<a6{goto a0
}
a7=a6
a1:W=a7
X=c+k&(k>>31)
aY:t=l3<<2
if t-l8<D{goto a2
}
a8=t+f
a9= *_i32(a,uint32(l0)+uint32(_consts[93]))
if a9+c<a8+l8{ba=a9
bb=a8
goto m
}
Y=W
Z=l8
aa=l8
ab=X
goto f
q:aW=aU-aV
goto r
s:aX=c+k
goto t
u:aY=V+c
goto v
w:a1=aZ-a0
goto x
aX:cD= *_i32(a,uint32(l0)+uint32(_consts[92]))
a4=k+d
a5=cD
goto aZ
a0:a7=c
goto a1
m:bc=c-bb+ba
if c<bc{goto a3
}
bd=bc
a4:Y=W
Z=c+t&(t>>31)
aa=bd
ab=X
goto f
a2:cE= *_i32(a,uint32(l0)+uint32(_consts[93]))
ba=cE
bb=t+f
goto m
a3:bd=c
goto a4
y:bh=ae+1228
goto z
A:i=bh
goto B
C:u=l1+272
E=0
a5:if base.B2i32(E==60)==0{goto a6
}
bi=0
if i==bi{goto n
}
v=0
w=l1+248
a7:if v==12{goto n
}
cH= *_i32(a,uint32(l1)+uint32(_consts[87]))
cI= *_i32(a,uint32(cH))
cJ=int32(*_u8(a,uint32(cI)))
cK= *_i32(a,uint32(v+(i+40)))
ah=base.B2i32(v!=0)<<2
cL= *_i32(a,uint32(i+16+ah))
cM= *_i32(a,uint32(ah+(i+24)))
cN= *_i32(a,uint32(ah+(i+32)))
bj=4
cO= *_i32(a,uint32(w-bj))
cP= *_i32(a,uint32(w))
Fn26793(m,w+24,cJ,cK,cL,cM,cN,l3,l4,bi,cO,cP)
a=m.M
v=v+bj
w=w+1336
goto a7
a6:ag=b+48+E
cG= *_i32(a,uint32(u)+16)
*_i32(a,uint32(ag)+16)=cG
dW= *_i64(a,uint32(u)+8)
*_i64(a,uint32(ag)+8)=dW
dX= *_i64(a,uint32(u))
*_i64(a,uint32(ag))=dX
u=u+1336
E=E+20
goto a5
n:goto D
d:m.G0=b+112
return aQ
E:bl=0
*_i32(a,uint32(g))=bl
cR= *_i32(a,uint32(l1)+24)
cS= *_i32(a,uint32(l1)+272)
cT= *_i32(a,uint32(l0))
cU= *_i32(a,uint32(cT+l2*56)+uint32(_consts[102]))
bm=m.T0[cU].(func(*base.Module,int32,int32,int32,int32)int32)(m,cR,l,cS,h)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if i==0{aQ=bm
goto d
}
x=l1+272
F=bl
a8:if F==60{aQ=bm
goto d
}
ai=b+48+F
cW= *_i32(a,uint32(ai)+16)
*_i32(a,uint32(x)+16)=cW
dY= *_i64(a,uint32(ai)+8)
*_i64(a,uint32(x)+8)=dY
dZ= *_i64(a,uint32(ai))
*_i64(a,uint32(x))=dZ
x=x+1336
F=F+20
goto a8
a:return 0
G:cX= *_i32(a,uint32(n-4))
Fn38023(m,cX)
a=m.M
goto H
I:cY= *_i32(a,uint32(o-4))
Fn38023(m,cY)
a=m.M
goto J
K:cZ= *_i32(a,uint32(p-4))
Fn38023(m,cZ)
a=m.M
goto L
M:c0= *_i32(a,uint32(q-4))
Fn38023(m,c0)
a=m.M
goto N
O:bu=al
goto P
Q:bw=f
goto R
T:bx=0
aq=n+G<<1
*_u16(a,uint32(aq))=uint16(bx)
ar=bw
as=ap
at=bx
a9:if ar==0{c5=base.I32_extend16_s(at)>>(uint(bp)%32)
*_u16(a,uint32(aq))=uint16(c5)
bz=1
ap=ap+bz
G=G+bz
goto S
}
c4=int32(*_u8(a,uint32(as)))
by=at+c4
*_u16(a,uint32(aq))=uint16(by)
ar=ar-1
as=h+as
at=by
goto a9
U:bA=an
goto V
W:bC=d
goto X
Z:bD=0
aw=bD
I=bD
ba:if I!=bC{c8=int32(*_u8(a,uint32(av+I)))
aw=aw+c8
I=I+1
goto ba
}
bE=1
c7=base.I32_extend16_s(aw)>>(uint(bo)%32)
*_u16(a,uint32(o+H<<(uint(bE)%32)))=uint16(c7)
av=av+h
H=H+bE
goto Y
aa:bG=d
goto ab
ac:bI=f
goto ad
af:bJ=0
az=p+J<<1
*_u16(a,uint32(az))=uint16(bJ)
aA=bI
aB=ay
aC=bJ
bb:if aA==0{da=base.I32_extend16_s(aC)>>(uint(bp)%32)
*_u16(a,uint32(az))=uint16(da)
bL=1
ay=ay+bL
J=J+bL
goto ae
}
c9=int32(*_u8(a,uint32(aB)))
bK=aC+c9
*_u16(a,uint32(az))=uint16(bK)
aA=aA-1
aB=l+aB
aC=bK
goto bb
ag:bM=f
goto ah
ai:bO=d
goto aj
al:bP=0
aF=bP
L=bP
bc:if L!=bO{dc=int32(*_u8(a,uint32(aE+L)))
aF=aF+dc
L=L+1
goto bc
}
bQ=1
db=base.I32_extend16_s(aF)>>(uint(bo)%32)
*_u16(a,uint32(q+K<<(uint(bQ)%32)))=uint16(db)
aE=aE+l
K=K+bQ
goto ak
am:dj=0
*_u16(a,uint32(g))=uint16(dj)
goto h
i:if N<=O{j=z
goto b
}
if z<=O{j=z
goto b
}
dr=0
*_u16(a,uint32(e)+10)=uint16(dr)
j=O
goto b
an:dt= *_i32(a,uint32(l1)+24)
du= *_i32(a,uint32(l1)+272)
dv= *_i32(a,uint32(l0))
dw= *_i32(a,uint32(dv+l2*56)+uint32(_consts[102]))
aI=m.T0[dw].(func(*base.Module,int32,int32,int32,int32)int32)(m,dt,l,du,h)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
*_i32(a,uint32(l6))=aI
if uint32(j)<=uint32(aI){P=j
Q=bR
r=aH
R=y
goto j
}
aJ=0
*_i32(a,uint32(g))=aJ
dy= *_i32(a,uint32(l1)+272)
P=aI
Q=aJ
r=dy
R=aJ
goto j
ap:bT= *_i32(a,uint32(b+32+s))
if uint32(bT)<uint32(A){goto bd
}
bU=A
be:A=bU
s=s+4
goto ao
bd:dC=int32(*_u16(a,uint32(s)+uint32(_consts[106])))
dD=dC+Q
*_u16(a,uint32(e)+10)=uint16(dD)
dE=int32(*_u16(a,uint32(s)+uint32(_consts[107])))
dF=dE+R
*_u16(a,uint32(e)+8)=uint16(dF)
bU=bT
goto be
aq:bV= -1
goto ar
as:bX= -1
goto at
au:b4=b1
goto av
aw:S=b0
goto ax
ay:ca=b7
goto az
aA:T=b6
goto aB
aC:cf=cd
goto aD
aE:aL=cc
goto aF
aG:ch=S
goto aH
aI:cl=cj
goto aJ
aK:aM=ci
goto aL
aM:cn=T
goto aN
aO:cq=aN
goto aP
aQ:cr=co
goto aR
aS:cu=aO
goto aT
aU:cv=cs
goto aV
l:if n!=0{goto bf
}
bg:if o!=0{goto bh
}
bi:if p!=0{goto bj
}
bk:if q!=0{goto bl
}
bm:aQ=aK
goto d
bf:dS= *_i32(a,uint32(n-4))
Fn38023(m,dS)
a=m.M
goto bg
bh:dT= *_i32(a,uint32(o-4))
Fn38023(m,dT)
a=m.M
goto bi
bj:dU= *_i32(a,uint32(p-4))
Fn38023(m,dU)
a=m.M
goto bk
bl:dV= *_i32(a,uint32(q-4))
Fn38023(m,dV)
a=m.M
goto bm
}
func Fn29655(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var cD,b,aB,aC,R,aD,l,i,S,cE,d,aE,aF,aG,c,n int32
var cF,T,aH,aI,U,V,aJ,aK,aL,cG,aM,aN,aO,W,X,aP int32
var Y,aQ,aR,cH,cI,Z,A,aS,aa,B,aT,aU,aV,cJ,cK,aW int32
var ab,cL,aX,cM,ac,cN,ad,aY,aZ,s,ae,t,af,cO,cP,cQ int32
var cR,ag,C,a0,a1,cS,q,a2,a3,cT,cU,cV,cW,cX,cY,a4 int32
var a5,cZ,c0,c1,c2,e,a6,a7,ah,a8,a9,ba,c3,ai,u,bb int32
var c4,bc,bd,be,bf,bg,g,c5,j,c6,bh,c7,c8,bi,bj,c9 int32
var da,db,bk,dc,dd,D,de,bl,bm,bn,bo,bp,bq,aj,br,bs int32
var E,bt,ak,bu,bv,F,df,al,bw,bx,dg,by,v,bz,am,dh int32
var an,G,di,dj,bA,bB,bC,bD,bE,r,bF,ao,bG,dk,H,o int32
var ap,dl,bH,dm,dn,do,dp,bI,bJ,dq,dr,ds,dt,f,bK,bL int32
var I,bM,bN,bO,du,bP,dv,bQ,w,bR,dw,bS,bT,dx,bU,dy int32
var bV,dz,bW,dA,dB,bX,bY,dC,bZ,dD,b0,aq,ar,J,b1,x int32
var b2,b3,y,K,b4,b5,b6,as,p,dE,b7,dF,b8,b9,dG,ca int32
var dH,cb,dI,L,cc,dJ,dK,dL,dM,dN,dO,dP,cd,dQ,dR,dS int32
var ce,dT,cf,dU,dV,dW,cg,ch,h,dX,k,dY,ci,dZ,d0,cj int32
var ck,d1,d2,d3,cl,d4,d5,N,d6,cm,cn,co,cp,cq,cr,at int32
var cs,ct,O,cu,au,cv,cw,P,d7,av,cx,cy,d8,d9,Q,ea int32
var eb,ec,ed,ee,ef,eg,eh,ei,ej,ek,el,aw,em,z int32
var en,eo,ax,cz,ay,cA,ep,eq,er,es,az,cB,aA,cC,et int64
_,_=c4,dw
cD=m.G0
b=cD-224
m.G0=b
aB=l1+4096
aC=b+120
R=b+116
aD=b+112
l=l4
i=l6
S=l6*1336
l:if l7<i{goto e
}
if i!=0{goto m
}
n:d=l1+16+i*1336
aE=int32(*_u8(a,uint32(d)+117))
aF=int32(*_u8(a,uint32(d)+116))
aG= *_i32(a,uint32(l1)+4048)
c= *_i32(a,uint32(aG))
n=int32(*_u8(a,uint32(c)))
cF=int32(*_u16(a,uint32(c)+155))
T=cF&128
if T!=0{goto b
}
aH=int32(base.Ui32(int32(65539))>>(uint(n)%32))
aI= *_i32(a,uint32(d)+4)
U=0
V=aH&base.B2i32(aI!=U)
aJ=int32(base.Ui32(int32(131077))>>(uint(n)%32))
aK= *_i32(a,uint32(d)+8)
aL=aJ&base.B2i32(aK!=U)
if V|aL==U{goto b
}
cG= *_i32(a,uint32(l1)+8)
aM=2
aN=cG<<(uint(aM)%32)
aO=0-aL
W=aO
X=aG+(aN*aO-V<<(uint(aM)%32))
o:if W<=0{goto p
}
Z=0
A=base.B2i32(aK!=Z)
aS=A&aJ
aa=2
B=base.B2i32(aI!=Z)
aT=B&aH
aU=1
aV=int32(*_u8(a,uint32(n<<(uint(aa)%32)+24791040+B<<(uint(aU)%32)+A)))
cJ=int32(*_u8(a,uint32(aV)+uint32(_consts[108])))
cK=int32(*_u8(a,uint32(aV)+uint32(_consts[109])))
if i==aU{goto q
}
aW=1276
r:ab=int32(*_i8(a,uint32(c)+17))
cL=base.B2i32(0<ab)
if 0<ab{goto s
}
aX=11
t:cM=int32(*_u8(a,uint32(n)+uint32(_consts[108])))
ac=int32(uint32(cM)>>(uint(A)%32))
cN=int32(*_u8(a,uint32(n)+uint32(_consts[109])))
ad=int32(uint32(cN)>>(uint(B)%32))
aY=0
aZ=2
s=Z
ae=(aY-aS)<<(uint(aZ)%32)
u:if uint32(cJ)<=uint32(s){goto f
}
t=0
af=(aY-aT)<<(uint(aZ)%32)
v:if uint32(cK)<=uint32(t){goto w
}
cO= *_i32(a,uint32(d)+12)
cP= *_i32(a,uint32(d)+28)
cQ= *_i32(a,uint32(l1)+4048)
cR= *_i32(a,uint32(l1)+8)
ag= *_i32(a,uint32(cQ+ae*cR+af))
C=int32(*_i8(a,uint32(ag)+16))
a0=0
if 7<uint32((C-1)&255){q=a0
goto g
}
a1= *_i32(a,uint32(l0+C<<2+216))
if a1== -1{q=a0
goto g
}
cS= *_i32(a,uint32(l0+a1<<2+396))
q=cS
g:if 7<uint32((C-1)&255){goto h
}
a2= *_i32(a,uint32(l0+C<<2+216))
if a2== -1{goto h
}
a3=l0+a2<<4+268
x: *_i32(a,uint32(b)+16)=0
cT= *_i32(a,uint32(q+aW))
*_i32(a,uint32(b)+20)=cT
cU= *_i32(a,uint32(q)+1248)
*_i32(a,uint32(b)+24)=cU
cV= *_i32(a,uint32(q)+1256)
*_i32(a,uint32(b)+28)=cV
cW= *_i32(a,uint32(q)+1264)
*_i32(a,uint32(b)+32)=cW
cX= *_i32(a,uint32(ag)+8)
*_i32(a,uint32(b)+212)=cX
cY= *_i32(a,uint32(l1)+uint32(_consts[110]))
a4= *_i32(a,uint32(d)+8)
a5= *_i32(a,uint32(d)+4)
cZ= *_i32(a,uint32(l1)+uint32(_consts[111]))
c0= *_i32(a,uint32(cZ)+140)
c1=int32(*_u16(a,uint32(c)+155))
c2= *_i32(a,uint32(ag)+20)
*_i32(a,uint32(b)+8)=c2
e=b+40
a6=1
a7=int32(uint32(c1)>>7)&a6
ah=b+16
*_i32(a,uint32(e)+160)=a7
*_i32(a,uint32(e)+144)=int32(uint32(c0)>>3)&a6
*_i32(a,uint32(e)+140)=cY
*_i32(a,uint32(e)+132)=a4
*_i32(a,uint32(e)+128)=a5
*_i32(a,uint32(e)+104)=t+(l3-aT)<<(uint(aa)%32)>>(uint(B)%32)
*_i32(a,uint32(e)+100)=s+(l2-aS)<<(uint(aa)%32)>>(uint(A)%32)
*_i32(a,uint32(e)+96)=ac
*_i32(a,uint32(e)+92)=ad
*_i64(a,uint32(e))=0
a8=4096
a9=288
ba=10
*_i32(a,uint32(e)+168)=a8-int32(uint32(a9)>>(uint(a5)%32))<<(uint(ba)%32)
*_i32(a,uint32(e)+164)=a8-int32(uint32(a9)>>(uint(a4)%32))<<(uint(ba)%32)
Fn29653(m,b+124,b+8,ad,ac,a7)
a=m.M
*_i32(a,uint32(e)+136)=a3
en= *_i64(a,uint32(ah))
*_i64(a,uint32(e)+108)=en
eo= *_i64(a,uint32(ah)+8)
*_i64(a,uint32(e)+116)=eo
c3= *_i32(a,uint32(ah)+16)
*_i32(a,uint32(e)+124)=c3
ai=0
*_i32(a,uint32(b)+112)=ai
*_i32(a,uint32(b)+108)=cL
*_i32(a,uint32(b)+104)=i
*_i32(a,uint32(b)+92)=ai
*_i64(a,uint32(b)+84)=0
u= *_i32(a,uint32(l1)+uint32(_consts[110]))
if ai<ab{goto y
}
bb=21-u
z:c4=base.B2i32(10<u)
if 10<u{goto A
}
bc=aX
B: *_i32(a,uint32(b)+100)=bc
if 10<u{goto C
}
bd=10
D: *_i32(a,uint32(b)+96)=bd-7
be=cO+cP*s+t
bf= *_i32(a,uint32(d)+28)
bg=b+212
g=b+40
c5=m.G0
j=c5-32
m.G0=j
c6=int32(*_i16(a,uint32(bg)+2))
bh=1
c7= *_i32(a,uint32(g)+128)
c8= *_i32(a,uint32(g)+104)
bi=4
bj=int32(int64(c6<<(uint(bh-c7)%32))+int64(c8<<(uint(bi)%32)))
c9=int32(*_i16(a,uint32(bg)))
da= *_i32(a,uint32(g)+132)
db= *_i32(a,uint32(g)+100)
bk=int32(int64(c9<<(uint(bh-da)%32))+int64(db<<(uint(bi)%32)))
dc= *_i32(a,uint32(g)+120)
dd= *_i32(a,uint32(g)+116)
D= *_i32(a,uint32(g)+136)
de=Fn26782(m,D)
a=m.M
if de==0{goto E
}
bm= *_i32(a,uint32(D)+4)
ax=base.I64_extend_i32_s(bm)*base.I64_extend_i32_s(bk)+base.I64_extend_i32_s(bm<<3-131072)
if ax<0{goto F
}
cz=int64(uint64(ax+128)>>8)
G:bn= *_i32(a,uint32(D))
ay=base.I64_extend_i32_s(bn)*base.I64_extend_i32_s(bj)+base.I64_extend_i32_s(bn<<3-131072)
if ay<0{goto H
}
cA=int64(uint64(ay+128)>>8)
I:bo=base.I32_wrap_i64(cA)
bp=base.I32_wrap_i64(cz)
J:ep= *_i64(a,uint32(D)+8)
*_i64(a,uint32(j)+8)=ep
bq= *_i32(a,uint32(g)+164)
aj=bp+32
br=dc<<10+4096
if aj<br{goto K
}
bs=br
L:if aj<bq{goto M
}
E=bs
N: *_i32(a,uint32(j)+28)=E
*_i32(a,uint32(j)+20)=E&1023
bt= *_i32(a,uint32(g)+168)
ak=bo+32
bu=dd<<10+4096
if ak<bu{goto O
}
bv=bu
P:if ak<bt{goto Q
}
F=bv
R: *_i32(a,uint32(j)+24)=F
*_i32(a,uint32(j)+16)=F&1023
df= *_i32(a,uint32(g)+112)
al= *_i32(a,uint32(g)+124)
bw=10
bx=df+al*(E>>(uint(bw)%32))+F>>(uint(bw)%32)
dg= *_i32(a,uint32(g)+4)
if uint32(dg)<=1{goto S
}
Fn26788(m,bx,al,be,bf,g,j+8)
a=m.M
T:m.G0=j+32
t=t+ad
af=af+4
goto v
f:d9= *_i32(a,uint32(l1)+4048)
Q= *_i32(a,uint32(d9))
ea=int32(*_i8(a,uint32(Q)+16))
if ea<=0{z=l
goto c
}
eb=int32(*_u8(a,uint32(Q)+17))
if eb!=0{z=l
goto c
}
ec=int32(*_u8(a,uint32(Q)))
if uint32((ec-10)&255)<249{z=l
goto c
}
ed=int32(*_u8(a,uint32(Q)+2))
if uint32((ed-17)&255)<252{z=l
goto c
}
ee= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(b)+40)=ee
ef= *_i32(a,uint32(l1)+1364)
*_i32(a,uint32(b)+44)=ef
eg= *_i32(a,uint32(l1)+2700)
*_i32(a,uint32(b)+48)=eg
eh= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(b)+52)=eh
ei= *_i32(a,uint32(l1)+1380)
*_i32(a,uint32(b)+56)=ei
ej= *_i32(a,uint32(l1)+2716)
*_i32(a,uint32(b)+60)=ej
ek= *_i32(a,uint32(d)+12)
el= *_i32(a,uint32(d)+28)
if l!=0{goto U
}
aw=b+40
V:Fn26808(m,l0,l1,ek,el,aw,i,l5)
a=m.M
em=m.ExcPending
if em!=0{goto W
}
z=aw
c:l=z
i=i+1
S=S+1336
goto l
b:by= *_i32(a,uint32(d)+12)
v=int32(*_i8(a,uint32(c)+17))
*_i64(a,uint32(b)+16)=0
bz=0
if bz<v{goto X
}
am=1
Y:dh= *_i32(a,uint32(l1)+uint32(_consts[112]))
an=b+16
G=bz
Z:if G!=am{goto aa
}
r=0
bF= *_i32(a,uint32(d)+8)
ao=2
bG= *_i32(a,uint32(d)+4)
dk=base.B2i32(r<v)
H=r
o=r
ap=S
ab:if o==am<<(uint(ao)%32){goto f
}
if T==0{goto ac
}
bH=l0+252
ad:dm= *_i32(a,uint32(o+(c+8)))
*_i32(a,uint32(b)+220)=dm
dn= *_i32(a,uint32(b+16+o))
*_i32(a,uint32(b)+212)=dn
do=int32(*_u8(a,uint32(c)+24))
*_i32(a,uint32(b)+216)=base.B2i32(do==2)
dp= *_i32(a,uint32(l1)+uint32(_consts[110]))
bI= *_i32(a,uint32(d)+8)
bJ= *_i32(a,uint32(d)+4)
dq= *_i32(a,uint32(l1)+uint32(_consts[111]))
dr= *_i32(a,uint32(dq)+140)
ds=int32(*_u16(a,uint32(c)+155))
dt= *_i32(a,uint32(c+20))
*_i32(a,uint32(b)+12)=dt
f=b+40
bK=1
bL=int32(uint32(ds)>>7)&bK
if T!=0{goto ae
}
I=ap+aB-4048
af: *_i32(a,uint32(f)+160)=bL
*_i32(a,uint32(f)+144)=int32(uint32(dr)>>3)&bK
*_i32(a,uint32(f)+140)=dp
*_i32(a,uint32(f)+132)=bI
*_i32(a,uint32(f)+128)=bJ
*_i32(a,uint32(f)+104)=(l3-int32(base.Ui32(int32(65539))>>(uint(n)%32))&base.B2i32(bG!=r))<<(uint(ao)%32)>>(uint(bG)%32)
*_i32(a,uint32(f)+100)=(l2-int32(base.Ui32(int32(131077))>>(uint(n)%32))&base.B2i32(bF!=r))<<(uint(ao)%32)>>(uint(bF)%32)
*_i32(a,uint32(f)+96)=aE
*_i32(a,uint32(f)+92)=aF
*_i64(a,uint32(f))=0
bM=4096
bN=288
bO=10
*_i32(a,uint32(f)+168)=bM-int32(uint32(bN)>>(uint(bJ)%32))<<(uint(bO)%32)
*_i32(a,uint32(f)+164)=bM-int32(uint32(bN)>>(uint(bI)%32))<<(uint(bO)%32)
Fn29653(m,b+124,b+12,aF,aE,bL)
a=m.M
*_i32(a,uint32(f)+136)=bH
eq= *_i64(a,uint32(I))
*_i64(a,uint32(f)+108)=eq
er= *_i64(a,uint32(I)+8)
*_i64(a,uint32(f)+116)=er
du= *_i32(a,uint32(I)+16)
*_i32(a,uint32(f)+124)=du
if v<=0{goto ag
}
*_i32(a,uint32(b)+44)=1
bP=7
ah: *_i32(a,uint32(b)+108)=dk
*_i32(a,uint32(b)+104)=i
*_i32(a,uint32(b)+92)=128
*_i32(a,uint32(b)+84)=H
dv= *_i32(a,uint32(l1)+uint32(_consts[113]))
*_i32(a,uint32(b)+88)=dv
bQ=0
*_i32(a,uint32(b)+112)=bQ
w= *_i32(a,uint32(l1)+uint32(_consts[110]))
if bQ<v{goto ai
}
bR=21-w
aj:dw=base.B2i32(10<w)
if 10<w{goto ak
}
bS=bP
al: *_i32(a,uint32(b)+100)=bS
if 10<w{goto am
}
bT=10
an: *_i32(a,uint32(b)+96)=bT-7
if r<v{goto ao
}
ap:bU=8
*_i32(a,uint32(R))=bU
*_i32(a,uint32(aC))=bU
*_i32(a,uint32(aD))=0
aq:L=b+40
cc=b+212
dJ= *_i32(a,uint32(L)+96)
if dJ<8{goto a
}
dK= *_i32(a,uint32(L)+92)
if dK<8{goto a
}
dL= *_i32(a,uint32(l1)+uint32(_consts[114]))
if dL!=0{goto a
}
dM=int32(*_i8(a,uint32(H+c+16)))
dN= *_i32(a,uint32(l1)+uint32(_consts[112]))
dO= *_i32(a,uint32(L)+136)
dP=Fn26782(m,dO)
a=m.M
if dP!=0{goto a
}
cd=b+48
base.MemoryCopy(m,cd,int32(24797592),int32(36))
dQ= *_i32(a,uint32(cc)+4)
if dQ==0{goto i
}
dR=int32(*_u8(a,uint32(c)+61))
if dR!=0{goto i
}
cf=c+28
ar:base.MemoryCopy(m,cd,cf,int32(36))
*_i32(a,uint32(L))=1
a:dU=int32(*_u8(a,uint32(c)+75))
if dU&254==2{goto as
}
at:cg= *_i32(a,uint32(d)+28)
ch=b+220
h=b+40
dX=m.G0
k=dX-32
m.G0=k
dY=int32(*_i16(a,uint32(ch)+2))
ci=1
dZ= *_i32(a,uint32(h)+128)
d0= *_i32(a,uint32(h)+104)
cj=4
ck=int32(int64(dY<<(uint(ci-dZ)%32))+int64(d0<<(uint(cj)%32)))
d1=int32(*_i16(a,uint32(ch)))
d2= *_i32(a,uint32(h)+132)
d3= *_i32(a,uint32(h)+100)
cl=int32(int64(d1<<(uint(ci-d2)%32))+int64(d3<<(uint(cj)%32)))
d4= *_i32(a,uint32(h)+120)
d5= *_i32(a,uint32(h)+116)
N= *_i32(a,uint32(h)+136)
d6=Fn26782(m,N)
a=m.M
if d6==0{goto au
}
cn= *_i32(a,uint32(N)+4)
az=base.I64_extend_i32_s(cn)*base.I64_extend_i32_s(cl)+base.I64_extend_i32_s(cn<<3-131072)
if az<0{goto av
}
cB=int64(uint64(az+128)>>8)
aw:co= *_i32(a,uint32(N))
aA=base.I64_extend_i32_s(co)*base.I64_extend_i32_s(ck)+base.I64_extend_i32_s(co<<3-131072)
if aA<0{goto ax
}
cC=int64(uint64(aA+128)>>8)
ay:cp=base.I32_wrap_i64(cC)
cq=base.I32_wrap_i64(cB)
az:et= *_i64(a,uint32(N)+8)
*_i64(a,uint32(k)+8)=et
cr= *_i32(a,uint32(h)+164)
at=cq+32
cs=d4<<10+4096
if at<cs{goto aA
}
ct=cs
aB:if at<cr{goto aC
}
O=ct
aD: *_i32(a,uint32(k)+28)=O
*_i32(a,uint32(k)+20)=O&1023
cu= *_i32(a,uint32(h)+168)
au=cp+32
cv=d5<<10+4096
if au<cv{goto aE
}
cw=cv
aF:if au<cu{goto aG
}
P=cw
aH: *_i32(a,uint32(k)+24)=P
*_i32(a,uint32(k)+16)=P&1023
d7= *_i32(a,uint32(h)+112)
av= *_i32(a,uint32(h)+124)
cx=10
cy=d7+av*(O>>(uint(cx)%32))+P>>(uint(cx)%32)
d8= *_i32(a,uint32(h)+4)
if uint32(d8)<=1{goto aI
}
Fn26788(m,cy,av,by,cg,h,k+8)
a=m.M
aJ:m.G0=k+32
H=H+1
o=o+4
ap=ap+20
goto ab
e:m.G0=b+224
return
m:cE=int32(*_u8(a,uint32(l1)+12))
if cE!=1{goto e
}
goto n
p:aP= -2-V
Y=X
aK:aQ=aP+1
if aQ==0{W=W+1
X=X+aN
goto o
}
aR= *_i32(a,uint32(Y))
cH=int32(*_u8(a,uint32(aR)+155))
if cH&128!=0{goto b
}
cI=int32(*_i8(a,uint32(aR)+16))
if 0<cI{aP=aQ
Y=Y+4
goto aK
}
goto b
q:aW=1272
goto r
s:aX=7
goto t
w:s=s+ac
ae=ae+4
goto u
h:a3=0
goto x
y:bb=7
goto z
A:bc=bb
goto B
C:bd=u
goto D
E:bl=6
bo=bj<<(uint(bl)%32)
bp=bk<<(uint(bl)%32)
goto J
F:cz=0-int64(uint64(128-ax)>>8)
goto G
H:cA=0-int64(uint64(128-ay)>>8)
goto I
K:bs=aj
goto L
M:E=bq
goto N
O:bv=ak
goto P
Q:F=bt
goto R
S:Fn26783(m,bx,al,be,bf,g,j+8)
a=m.M
goto T
X:am=2
goto Y
aa:di=int32(*_i8(a,uint32(G+c+16)))
dj=int32(*_u8(a,uint32(dh+di*36)+32))
bA=int32(*_u8(a,uint32(c)+2))
bB=int32(*_u8(a,uint32(c)))
bC=int32(*_u8(a,uint32(bB)+uint32(_consts[109])))
bD=int32(*_u8(a,uint32(bB)+uint32(_consts[108])))
if uint32(bC)<uint32(bD){goto aL
}
bE=bD
aM: *_i32(a,uint32(an))=base.B2i32(1<uint32(dj))&(base.B2i32(bA==15)|base.B2i32(bA==23))&base.B2i32(7<uint32(bE))
an=an+4
G=G+1
goto Z
aL:bE=bC
goto aM
ac:dl= *_i32(a,uint32(o+aB))
bH=dl
goto ad
ae:I=d+12
goto af
ag:bP=11
goto ah
ai:bR=7
goto aj
ak:bS=bR
goto al
am:bT=w
goto an
aN: *_i32(a,uint32(aD))=1
dy=int32(*_i8(a,uint32(c)+16))
bV=Fn26790(m,l0,dy)
a=m.M
dz=int32(*_i8(a,uint32(c)+17))
bW=Fn26790(m,l0,dz)
a=m.M
dA= *_i32(a,uint32(l0)+216)
if bV!=0{goto aO
}
bX=0
aP:bY= *_i32(a,uint32(dA)+4)
dC= *_i32(a,uint32(l0)+uint32(_consts[115]))
bZ=dC+40
if bW!=0{goto aQ
}
b0=0
aR:aq=Fn26791(m,bZ,b0,bY)
a=m.M
ar=Fn26791(m,bZ,bY,bX)
a=m.M
J=31
b1=ar>>(uint(J)%32)
x=ar^b1-b1
b2=aq>>(uint(J)%32)
b3=aq^b2-b2
if uint32(J)<=uint32(b3){goto aS
}
y=b3
aT:K=base.B2i32(uint32(y)<=uint32(x))
if aq==0{goto j
}
if ar==0{goto j
}
b4=31
if uint32(b4)<=uint32(x){goto aU
}
b5=x
aV:b6=2
as=base.B2i32(uint32(x)<uint32(y))
p=0
aW:if p==24{goto d
}
dE= *_i32(a,uint32(p+K<<(uint(b6)%32))+uint32(_consts[116]))
b7=dE*y
dF= *_i32(a,uint32(p+(as<<(uint(b6)%32)+24797312)))
b8=dF*b5
if as&base.B2i32(b7<b8)!=0{goto d
}
if K&base.B2i32(b8<b7)!=0{goto d
}
p=p+8
goto aW
ao:dx=int32(*_u8(a,uint32(c)+156))
if dx&2==0{goto aN
}
goto ap
aO:dB= *_i32(a,uint32(bV)+4)
bX=dB
goto aP
aQ:dD= *_i32(a,uint32(bW)+4)
b0=dD
goto aR
aS:y=J
goto aT
k:dI= *_i32(a,uint32(cb))
*_i32(a,uint32(aC))=dI
goto aq
j:ca=2
dH= *_i32(a,uint32(K<<(uint(ca)%32))+uint32(_consts[117]))
*_i32(a,uint32(R))=dH
cb=base.B2i32(uint32(x)<uint32(y))<<(uint(ca)%32)+24797304
goto k
aU:b5=b4
goto aV
aX:b9=2
dG= *_i32(a,uint32(K<<(uint(b9)%32)+p)+uint32(_consts[118]))
*_i32(a,uint32(R))=dG
cb=as<<(uint(b9)%32)+p+24797280
goto k
d:goto aX
i:dS= *_i32(a,uint32(cc))
if dS==0{goto a
}
ce=dN+dM*36
dT=int32(*_u8(a,uint32(ce)+33))
if dT!=0{goto a
}
cf=ce
goto ar
as:dV=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(b)+196)=uint8(dV)
es= *_i64(a,uint32(c)+68)
*_i64(a,uint32(b)+188)=es
if o==4{goto aY
}
aZ:dW= *_i32(a,uint32(l1)+uint32(_consts[119]))
*_i32(a,uint32(b)+188)=dW
goto at
aY: *_i32(a,uint32(b)+44)=2
*_i32(a,uint32(b)+84)=0
goto aZ
au:cm=6
cp=ck<<(uint(cm)%32)
cq=cl<<(uint(cm)%32)
goto az
av:cB=0-int64(uint64(128-az)>>8)
goto aw
ax:cC=0-int64(uint64(128-aA)>>8)
goto ay
aA:ct=at
goto aB
aC:O=cr
goto aD
aE:cw=au
goto aF
aG:P=cu
goto aH
aI:Fn26783(m,cy,av,by,cg,h,k+8)
a=m.M
goto aJ
U:aw=l
goto V
W:return
}
func Fn30649(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var br,u,bs,bt,bu,bv,G,j,c,bw,h,v,d,k,z,bx int32
var w,by,A,H,bz,B,bA,C,I,J,K,L,bB,bC,N,O int32
var bD,bE,x,P,Q,bF,bG,l,bH,bI,n,R,S,bJ,bK,o int32
var T,U,V,bL,bM,p,W,X,e,Y,Z,aa,ab,ac,ad,ae int32
var af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au int32
var av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,i,D,bN,f,q int32
var aG,r,aH,s,aI,aJ,t,aK,aL,E,F,aM,aN,aO,bO,y int32
var b,aP,aQ,aR,aS,g,bP,bQ,aT,aU,aV,aW,aX,aY,aZ,a0 int32
var a1,bR,bS,a2,a3,a4,a5,a6,bT,bU,a7,a8,a9,ba,bV,bW int32
var bb,bc,bd,be,bf,bg,bX,bY,bh,bi,bj,bk,bZ,b0,bl,bm int32
var bn,b1,b2,bo,bp,b3,b4,bq int32
br=m.G0
u=br-512
m.G0=u
bs= *_i32(a,uint32(l0)+324)
bt= *_i32(a,uint32(l0)+420)
bu= *_i32(a,uint32(bt)+124)
if bu==8{bv= *_i32(a,uint32(l0)+212)
if bv==12{G=16
}else{G=1
}
j=G
}else{j=1
}
c=bs+4096
bw= *_i32(a,uint32(l1)+80)
h=l2
v=0
for{d=v+u
k=v+bw
z= -64
bx= *_i32(a,uint32(k-z))
w=32
by=int32(*_i16(a,uint32(h+w)))
A=bx*(j*by)
H=192
bz= *_i32(a,uint32(k+H))
B=96
bA=int32(*_i16(a,uint32(h+B)))
C=bz*(j*bA)
I=A-C
J=I*11363
K=J+C*20995
L=128
bB= *_i32(a,uint32(k+L))
bC=int32(*_i16(a,uint32(h-z)))
N=bB*(j*bC)
O=N*10703
bD= *_i32(a,uint32(k))
bE=int32(*_i16(a,uint32(h)))
x=bD*(j<<13*bE)|2048
P=O+x
Q=K+P
bF= *_i32(a,uint32(k+B))
bG=int32(*_i16(a,uint32(h+48)))
l=bF*(j*bG)
bH= *_i32(a,uint32(k+w))
bI=int32(*_i16(a,uint32(h+16)))
n=bH*(j*bI)
R=(l+n)*11086
S=160
bJ= *_i32(a,uint32(k+S))
bK=int32(*_i16(a,uint32(h+80)))
o=bJ*(j*bK)
T=o+n
U=T*10217
V=224
bL= *_i32(a,uint32(k+V))
bM=int32(*_i16(a,uint32(h+112)))
p=bL*(j*bM)
W=(p+n)*8956
X=R+n*-18730+U+W
e=12
*_i32(a,uint32(d+480))=(Q-X)>>(uint(e)%32)
*_i32(a,uint32(d))=(Q+X)>>(uint(e)%32)
Y=I*2260
Z=Y+A*7373
aa=N*4433
ab=aa+x
ac=Z+ab
ad=p+l
ae=ad* -5461
af=(o+l)*1136
ag=ae+(R+l*589+af)
*_i32(a,uint32(d+448))=(ac-ag)>>(uint(e)%32)
*_i32(a,uint32(d+w))=(ac+ag)>>(uint(e)%32)
ah=(p+o)* -11086
ai=af+o*-9222+U+ah
aj=J+A*-4926
ak=x-aa
al=aj+ak
*_i32(a,uint32(d-z))=(ai+al)>>(uint(e)%32)
*_i32(a,uint32(d+416))=(al-ai)>>(uint(e)%32)
am=ae+p*8728+W+ah
an=Y+C*-4176
ao=x-O
ap=an+ao
*_i32(a,uint32(d+B))=(am+ap)>>(uint(e)%32)
*_i32(a,uint32(d+384))=(ap-am)>>(uint(e)%32)
aq=(n-p)*7350
ar=ad* -10217
as=3363
at=(p-o)*as
au=aq+(ar+p*25733)+at
av=ao-an
*_i32(a,uint32(d+L))=(au+av)>>(uint(e)%32)
*_i32(a,uint32(d+352))=(av-au)>>(uint(e)%32)
aw=(o-l)*11529
ax=T*5461
ay=aw+o*-6278+ax+at
az=ak-aj
*_i32(a,uint32(d+S))=(ay+az)>>(uint(e)%32)
*_i32(a,uint32(d+320))=(az-ay)>>(uint(e)%32)
aA=(n-l)*as
aB=aA+l*16154+aw+ar
aC=ab-Z
*_i32(a,uint32(d+H))=(aB+aC)>>(uint(e)%32)
*_i32(a,uint32(d+288))=(aC-aB)>>(uint(e)%32)
aD=aA+n*-15038+ax+aq
aE=P-K
*_i32(a,uint32(d+V))=(aD+aE)>>(uint(e)%32)
*_i32(a,uint32(d+256))=(aE-aD)>>(uint(e)%32)
aF=v+4
if aF!=w{h=h+2
v=aF
continue
}
break
break
}
i=u
D=0
for{bN= *_i32(a,uint32(l3+D))
f=bN+l4<<1
q= *_i32(a,uint32(i+12))
aG=4
r= *_i32(a,uint32(i+aG))
aH=(q+r)*11086
s= *_i32(a,uint32(i+20))
aI=s+r
aJ=aI*10217
t= *_i32(a,uint32(i+28))
aK=(t+r)*8956
aL=aH+r*-18730+aJ+aK
E= *_i32(a,uint32(i+8))
F= *_i32(a,uint32(i+24))
aM=E-F
aN=aM*11363
aO=aN+F*20995
bO= *_i32(a,uint32(i))
y=bO<<13+65536
b=16
aP= *_i32(a,uint32(i+b))
aQ=aP*10703
aR=y+aQ
aS=aO+aR
g=32766
bP=int32(*_u16(a,uint32(c+int32(uint32(aL+aS)>>(uint(b)%32))&g)))
*_u16(a,uint32(f))=uint16(bP)
bQ=int32(*_u16(a,uint32(c+int32(uint32(aS-aL)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+30)=uint16(bQ)
aT=q+t
aU=aT* -5461
aV=(q+s)*1136
aW=aU+(aH+q*589+aV)
aX=aM*2260
aY=aX+E*7373
aZ=aP*4433
a0=y+aZ
a1=aY+a0
bR=int32(*_u16(a,uint32(c+int32(uint32(aW+a1)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+2)=uint16(bR)
bS=int32(*_u16(a,uint32(c+int32(uint32(a1-aW)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+28)=uint16(bS)
a2=(s+t)* -11086
a3=aV+s*-9222+aJ+a2
a4=aN+E*-4926
a5=y-aZ
a6=a4+a5
bT=int32(*_u16(a,uint32(c+int32(uint32(a3+a6)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+4)=uint16(bT)
bU=int32(*_u16(a,uint32(c+int32(uint32(a6-a3)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+26)=uint16(bU)
a7=aU+t*8728+aK+a2
a8=aX+F*-4176
a9=y-aQ
ba=a8+a9
bV=int32(*_u16(a,uint32(c+int32(uint32(a7+ba)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+6)=uint16(bV)
bW=int32(*_u16(a,uint32(c+int32(uint32(ba-a7)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+24)=uint16(bW)
bb=(r-t)*7350
bc=aT* -10217
bd=3363
be=(t-s)*bd
bf=bb+(bc+t*25733)+be
bg=a9-a8
bX=int32(*_u16(a,uint32(c+int32(uint32(bf+bg)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+8)=uint16(bX)
bY=int32(*_u16(a,uint32(c+int32(uint32(bg-bf)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+22)=uint16(bY)
bh=(s-q)*11529
bi=aI*5461
bj=bh+s*-6278+bi+be
bk=a5-a4
bZ=int32(*_u16(a,uint32(c+int32(uint32(bj+bk)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+10)=uint16(bZ)
b0=int32(*_u16(a,uint32(c+int32(uint32(bk-bj)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+20)=uint16(b0)
bl=(r-q)*bd
bm=bl+q*16154+bh+bc
bn=a0-aY
b1=int32(*_u16(a,uint32(c+int32(uint32(bm+bn)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+12)=uint16(b1)
b2=int32(*_u16(a,uint32(c+int32(uint32(bn-bm)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+18)=uint16(b2)
bo=bl+r*-15038+bi+bb
bp=aR-aO
b3=int32(*_u16(a,uint32(c+int32(uint32(bo+bp)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+14)=uint16(b3)
b4=int32(*_u16(a,uint32(c+int32(uint32(bp-bo)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+16)=uint16(b4)
bq=D+aG
if bq!=64{i=i+32
D=bq
continue
}
break
break
}
m.G0=u+512
return
}
func Fn31472(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,b6,b,aE,g,W,b7,b8,b9,ca,cb,X,C,cc,aF,Y int32
var cd,p,Z,q,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aa,r,aP int32
var aQ,aR,aS,aT,aU,aV,aW,ab,ac,aX,ce,j,cf,aY,aZ,cg int32
var k,a0,ch,ci,l,cj,c,a1,ad,n,ck,cl,a2,a3,a4,a5 int32
var a6,h,a7,ae,a8,s,cm,cn,D,t,co,cp,cq,a9,u,w int32
var i,cr,ba,bb,cs,ct,bc,cu,cv,cw,bd,d,E,cx,cy,cz int32
var cA,cB,cC,be,cD,bf,cE,bg,cF,cG,cH,cI,bh,cJ,bi,cK int32
var af,cL,bj,bk,cM,cN,cO,cP,o,bl,bm,x,cQ,bn,F,bo int32
var bp,cR,ag,ah,G,ai,cS,cT,bq,cU,aj,cV,br,bs,bt,cW int32
var ak,al,am,H,bu,bv,I,J,an,ao,bw,bx,cX,K,by,ap int32
var cY,aq,bz,cZ,L,bA,ar,c0,N,bB,bC,as,bD,bE,O,at int32
var au,av,aw,bF,c1,P,bG,ax,c2,bH,bI,bJ,bK,bL,bM,bN int32
var bO,bP,bQ,bR,bS,bT,c3,ay,y,Q,bU,c4,c5,bV,c6,c7 int32
var z,A,R,c8,bW,c9,az,aA,S,T,bX,U,bY,bZ,aB,b0 int32
var da,db,dc,b1,dd,e,f int32
var V,aC,b2,b3,b4,b5,B,de,aD,df,dg int64
_,_,_,_=cQ,cY,c0,c2
v=0
b6=m.G0
b=b6-48
m.G0=b
aE=6
if l0==v{e=aE
f=b
goto a
}
if l1==0{e=aE
f=b
goto a
}
g= *_i32(a,uint32(l1)+4)
if g==0{goto t
}
W=0
b7=int32(*_u16(a,uint32(g)+2))
if b7==W{e=W
f=b
goto a
}
b8=int32(*_u16(a,uint32(g)))
if b8==0{e=W
f=b
goto a
}
b9= *_i32(a,uint32(g)+12)
if b9==0{goto u
}
ca= *_i32(a,uint32(g)+4)
if ca==0{e=20
f=b
goto a
}
cb= *_i32(a,uint32(l1)+48)
if uint32(cb-33)<4294967265{e=6
f=b
goto a
}
X= *_i32(a,uint32(l0))
if X==0{goto v
}
C=0
if g==C{ab=C
goto d
}
cc=int32(*_u16(a,uint32(g)+2))
if cc==0{ab=C
goto d
}
aF=int32(*_u16(a,uint32(g)))
if aF==0{goto g
}
Y= *_i32(a,uint32(g)+4)
cd= *_i32(a,uint32(g)+12)
V=0
p= -1
Z=C
w:q=int32(*_u16(a,uint32(cd+Z<<1)))
if q<=p{B=V
goto h
}
aG=Y+q<<3
aH= *_i32(a,uint32(aG))
aI= *_i32(a,uint32(aG)+4)
if(q-p)&1==0{goto x
}
aJ=p+1
aK=Y+aJ<<3
aL= *_i32(a,uint32(aK)+4)
aM= *_i32(a,uint32(aK))
aN=aL
aC=(base.I64_extend_i32_s(aL)-base.I64_extend_i32_s(aI))*(base.I64_extend_i32_s(aM)+base.I64_extend_i32_s(aH))+V
aO=aM
aa=aJ
y:if p==q-1{B=aC
goto h
}
r=Y+12+aa<<3
aP=aN
b2=aC
aQ=aO
aR=q-aa
z:aS=4
b3=int64(*_i32(a,uint32(r-aS)))
aT= *_i32(a,uint32(r+aS))
aU= *_i32(a,uint32(r+8))
b4=int64(*_i32(a,uint32(r)))
b5=(b3+base.I64_extend_i32_s(aT))*(base.I64_extend_i32_s(aU)-b4)+((base.I64_extend_i32_s(aQ)+b3)*(b4-base.I64_extend_i32_s(aP))+b2)
aV=aR-2
if aV!=0{r=r+16
aP=aU
b2=b5
aQ=aT
aR=aV
goto z
}
B=b5
h:aW=Z+1
if aW!=aF{V=B
p=q
Z=aW
goto w
}
if 0<B{goto A
}
if B==0{goto g
}
ac=0
i: *_i32(a,uint32(b)+28)=ac
aX=0
*_i32(a,uint32(b)+36)=aX
ce=int32(*_u16(a,uint32(l1)+52))
*_u16(a,uint32(b)+32)=uint16(ce)
*_i32(a,uint32(b)+44)=aX
j=Fn30775(m,X,8,b+44)
a=m.M
cf=m.ExcPending
if cf!=0{goto b
}
aY= *_i32(a,uint32(b)+44)
if aY!=0{e=aY
f=b
goto a
}
*_i64(a,uint32(j))=0
*_i32(a,uint32(j))=X
*_i32(a,uint32(b)+40)=j
aZ=Fn30794(m,g,25765816,j)
a=m.M
cg=m.ExcPending
if cg!=0{goto b
}
if aZ!=0{e=aZ
f=b
goto a
}
k= *_i32(a,uint32(l1))
a0= *_i32(a,uint32(l1)+48)
ch=int32(*_u8(a,uint32(l1)+54))
if ch!=0{goto B
}
c8= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+8)=c8
dg= *_i64(a,uint32(b)+28)
*_i64(a,uint32(b))=dg
bW=Fn31473(m,b,j,a0,k)
a=m.M
c9=m.ExcPending
if c9!=0{goto b
}
if bW!=0{e=bW
f=b
goto a
}
az=b
C:aA=az+40
S= *_i32(a,uint32(aA))
if S==0{goto j
}
T= *_i32(a,uint32(S))
if T==0{goto j
}
bX= *_i32(a,uint32(S)+4)
if bX!=0{goto D
}
b1=S
E:Fn30730(m,T,b1)
a=m.M
dd=m.ExcPending
if dd!=0{goto b
}
*_i32(a,uint32(aA))=0
j:e=0
f=az
a:m.G0=f+48
return e
t:e=20
f=b
goto a
u:e=20
f=b
goto a
v:e=32
f=b
goto a
d:ac=ab
goto i
g:ab=2
goto d
x:aN=aI
aC=V
aO=aH
aa=p
goto y
A:ac=1
goto i
b:return 0
B:ci= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+24)=ci
de= *_i64(a,uint32(b)+28)
*_i64(a,uint32(b)+16)=de
l=b+16
cj=m.G0
c=cj-32
m.G0=c
a1=0
*_i32(a,uint32(c)+28)=a1
ad=6
if j==a1{z=ad
A=b
R=c
goto e
}
if k==0{z=ad
A=b
R=c
goto e
}
n= *_i32(a,uint32(j))
if n==0{z=ad
A=b
R=c
goto e
}
ck=int32(*_u8(a,uint32(l)+4))
cl=0
*_u8(a,uint32(l)+4)=uint8(cl)
*_i32(a,uint32(c)+20)=n
a2= *_i32(a,uint32(j)+4)
if a2!=0{goto F
}
h=v
G:a7= *_i32(a,uint32(k))
ae= *_i32(a,uint32(k)+4)
a8=0
s=Fn30732(m,n,24,a8,h,a8,c+28)
a=m.M
cm=m.ExcPending
if cm!=0{goto b
}
cn= *_i32(a,uint32(c)+28)
if cn!=0{ay=b
y=c
goto k
}
D=0
t=Fn30732(m,n,4,D,h,D,c+28)
a=m.M
co=m.ExcPending
if co!=0{goto b
}
cp= *_i32(a,uint32(c)+28)
if cp!=0{goto c
}
if h!=0{goto H
}
bt=D
I: *_i32(a,uint32(j)+4)=bt
if a7<=0{goto c
}
if ae<=0{goto c
}
cW= *_i32(a,uint32(k)+12)
if ck&255!=0{goto J
}
ak=0
K:al=v
L:am=0
M:H=am+al*ae
if h!=0{goto N
}
bR=ak
O: *_u8(a,uint32(cW+H))=uint8(bR)
bS=am+1
if bS!=ae{am=bS
goto M
}
bT=al+1
if bT!=a7{al=bT
goto L
}
c:if t==0{ay=b
y=c
goto k
}
P:Fn30730(m,n,t)
a=m.M
c3=m.ExcPending
if c3!=0{goto b
}
ay=b
y=c
k:if s==0{goto l
}
if h!=0{goto Q
}
*_i32(a,uint32(y)+28)=97
l:c7= *_i32(a,uint32(y)+28)
z=c7
A=ay
R=y
e:m.G0=R+32
if z==0{az=A
goto C
}
e=z
f=A
goto a
F:a3=a2
a4=v
R:a5=a4+1
a6= *_i32(a,uint32(a3)+12)
if a6!=0{a3=a6
a4=a5
goto R
}
h=a5
goto G
H:cq= *_i32(a,uint32(j)+4)
a9=D
u=cq
w=v
S:i=s+w*24
if i!=0{goto T
}
U:cr= *_i32(a,uint32(k)+4)
*_i32(a,uint32(i)+4)=cr
ba= *_i32(a,uint32(k))
*_i32(a,uint32(i))=ba
bb= *_i32(a,uint32(k)+8)
*_i32(a,uint32(i)+8)=bb
cs=int32(*_u16(a,uint32(k)+16))
*_u16(a,uint32(i)+16)=uint16(cs)
ct=int32(*_u8(a,uint32(k)+18))
*_u8(a,uint32(i)+18)=uint8(ct)
bc=0
cu=Fn30732(m,n,bb,bc,ba,bc,c+28)
a=m.M
cv=m.ExcPending
if cv!=0{goto b
}
*_i32(a,uint32(i)+12)=cu
cw= *_i32(a,uint32(c)+28)
if cw!=0{goto c
}
if u==0{goto m
}
bd= *_i32(a,uint32(u)+8)
if bd==0{goto m
}
d=bd
E=0
V:cx= *_i32(a,uint32(d)+32)
switch cx-1{case 0:goto W
case 1:goto X
case 2:goto Y
default:}
m:bp=t+w<<2
*_i32(a,uint32(bp))=0
cR= *_i32(a,uint32(l))
ag=cR
ah=bp
n: *_i32(a,uint32(l)+8)=0
G=ah
ai=base.B2i32(ag==1)
o:cS= *_i32(a,uint32(u)+12)
*_i32(a,uint32(u)+12)=0
*_i32(a,uint32(c)+24)=u
df= *_i64(a,uint32(l))
*_i64(a,uint32(c)+8)=df
cT= *_i32(a,uint32(l)+8)
*_i32(a,uint32(c)+16)=cT
bq=Fn31473(m,c+8,c+20,a0,i)
a=m.M
cU=m.ExcPending
if cU!=0{goto b
}
*_i32(a,uint32(c)+28)=bq
if bq!=0{goto P
}
aj= *_i32(a,uint32(c)+24)
*_i32(a,uint32(aj)+12)=a9
if ai==0{goto p
}
cV= *_i32(a,uint32(G))
switch cV-1{case 0:br=2
goto q
case 1:goto Z
default:}
p:bs=w+1
if bs!=h{a9=aj
u=cS
w=bs
goto S
}
bt=aj
goto I
T:aD=0
*_i64(a,uint32(i)+16)=aD
*_i64(a,uint32(i)+8)=aD
*_i64(a,uint32(i))=aD
goto U
aa:bm=2
x=t+w<<(uint(bm)%32)
cQ=base.B2i32(o<=0)
if o<=0{goto ab
}
bn=1
ac: *_i32(a,uint32(x))=bn
F= *_i32(a,uint32(l))
if 0<o{goto r
}
if F!=0{goto r
}
*_i32(a,uint32(l)+8)=1
G=x
ai=0
goto o
f:bl= *_i32(a,uint32(d)+36)
if bl!=0{d=bl
E=o
goto V
}
goto aa
Y:bh= *_i32(a,uint32(d)+20)
cJ= *_i32(a,uint32(d)+4)
bi= *_i32(a,uint32(d)+16)
cK= *_i32(a,uint32(d))
af=64
cL=base.I32_div_s((bh+cJ)*(bi-cK),af)
bj= *_i32(a,uint32(d)+28)
bk= *_i32(a,uint32(d)+24)
cM=base.I32_div_s((bj+bh)*(bk-bi),af)
cN= *_i32(a,uint32(d)+12)
cO= *_i32(a,uint32(d)+8)
cP=base.I32_div_s((cN+bj)*(cO-bk),af)
o=cL+E+cM+cP
goto f
X:be= *_i32(a,uint32(d)+20)
cD= *_i32(a,uint32(d)+4)
bf= *_i32(a,uint32(d)+16)
cE= *_i32(a,uint32(d))
bg=64
cF=base.I32_div_s((be+cD)*(bf-cE),bg)
cG= *_i32(a,uint32(d)+12)
cH= *_i32(a,uint32(d)+8)
cI=base.I32_div_s((cG+be)*(cH-bf),bg)
o=cF+E+cI
goto f
W:cy= *_i32(a,uint32(d)+4)
cz= *_i32(a,uint32(d)+12)
cA= *_i32(a,uint32(d)+8)
cB= *_i32(a,uint32(d))
cC=base.I32_div_s((cy+cz)*(cA-cB),int32(64))
o=cC+E
goto f
ab:bn=bm
goto ac
r:if o<=0{ag=F
ah=x
goto n
}
if F!=1{ag=F
ah=x
goto n
}
bo=1
*_i32(a,uint32(l)+8)=bo
G=x
ai=bo
goto o
q: *_i32(a,uint32(G))=br
goto p
Z:br=1
goto q
J:ak= -1
goto K
N:if h==1{goto ad
}
bv=0
I=t
J=s+36
an=255
ao=bv
bw=bv
ae:bx=an&255
cX= *_i32(a,uint32(J-24))
K=int32(*_u8(a,uint32(cX+H)))
if uint32(bx)<uint32(K){goto af
}
by=K
ag:ap= *_i32(a,uint32(I))
cY=base.B2i32(ap==1)
if ap==1{goto ah
}
aq=by
ai:bz=aq&255
cZ= *_i32(a,uint32(J))
L=int32(*_u8(a,uint32(cZ+H)))
if uint32(bz)<uint32(L){goto aj
}
bA=L
ak:ar= *_i32(a,uint32(I+4))
c0=base.B2i32(ar==1)
if ar==1{goto al
}
N=bA
am:bB=ao&255
if uint32(K)<uint32(bB){goto an
}
bC=K
ao:if ap==1{goto ap
}
as=ao
aq:bD=as&255
if uint32(L)<uint32(bD){goto ar
}
bE=L
as:if ar==1{goto at
}
O=as
au:at=bw+2
if h&-2!=at{I=I+8
J=J+48
an=N
ao=O
bw=at
goto ae
}
if h&1==0{bL=N
bM=O
goto av
}
au=N
av=O
aw=at
aw:bF=au&255
c1= *_i32(a,uint32(s+aw*24)+12)
P=int32(*_u8(a,uint32(c1+H)))
if uint32(bF)<uint32(P){goto ax
}
bG=P
ay:ax= *_i32(a,uint32(t+aw<<2))
c2=base.B2i32(ax==1)
if ax==1{goto az
}
bH=bG
aA:bI=av&255
if uint32(P)<uint32(bI){goto aB
}
bJ=P
aC:if ax==1{goto aD
}
bK=av
aE:bL=bH
bM=bK
av:bN=255
bO=bM&bN
bP=bL&bN
if uint32(bO)<uint32(bP){goto aF
}
bQ=bP
aG:bR=bQ^ak
goto O
ad:bu=0
au=255
av=bu
aw=bu
goto aw
af:by=bx
goto ag
ah:aq=an
goto ai
aj:bA=bz
goto ak
al:N=aq
goto am
an:bC=bB
goto ao
ap:as=bC
goto aq
ar:bE=bD
goto as
at:O=bE
goto au
ax:bG=bF
goto ay
az:bH=au
goto aA
aB:bJ=bI
goto aC
aD:bK=bJ
goto aE
aF:bQ=bO
goto aG
Q:Q=s+12
bU=h
aH:c4= *_i32(a,uint32(Q))
Fn30730(m,n,c4)
a=m.M
c5=m.ExcPending
if c5!=0{goto b
}
*_i32(a,uint32(Q))=0
bV=bU-1
if bV!=0{Q=Q+24
bU=bV
goto aH
}
Fn30730(m,n,s)
a=m.M
c6=m.ExcPending
if c6!=0{goto b
}
goto l
D:U=bX
aI:bY= *_i32(a,uint32(U)+12)
bZ= *_i32(a,uint32(U)+8)
if bZ!=0{goto aJ
}
s:Fn30730(m,T,U)
a=m.M
db=m.ExcPending
if db!=0{goto b
}
if bY!=0{U=bY
goto aI
}
dc= *_i32(a,uint32(aA))
b1=dc
goto E
aJ:aB=bZ
aK:b0= *_i32(a,uint32(aB)+36)
Fn30730(m,T,aB)
a=m.M
da=m.ExcPending
if da!=0{goto b
}
if b0!=0{aB=b0
goto aK
}
goto s
goto s
}
func Fn33084(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var eC,c,eD,bU,eE,aI,l,E,eF,b,aJ,bV,bW,bX,bY,Z int32
var u,bZ,F,f,b0,aK,eG,b1,G,eH,b2,aL,eI,eJ,eK,aa int32
var eL,aM,eM,v,eN,b3,aN,ab,b4,b5,aO,b6,b7,b8,aP,b9 int32
var aQ,aR,eO,eP,eQ,ca,ac,h,w,eR,cb,ad,d,cc,ae,cd int32
var H,eS,af,I,ag,eT,eU,aS,eV,ah,ce,cf,aT,cg,ch,ci int32
var cj,ck,cl,cm,n,eW,eX,ai,cn,J,eY,aj,K,ak,eZ,e0 int32
var aU,e1,al,co,cp,aV,cq,cr,cs,ct,cu,cv,cw,x,L,e2 int32
var cx,cy,e3,cz,cA,e4,e5,e6,e7,am,e8,aW,e9,y,fa,cB int32
var aX,an,cC,cD,aY,cE,cF,cG,aZ,cH,a0,a1,fb,fc,fd,fe int32
var ff,fg,o,fh,fi,N,p,fj,cI,cJ,fk,fl,fm,fn,fo,ao int32
var e,fp,cK,ap,aq,a2,cL,ar,fq,fr,a3,fs,as,cM,cN,a4 int32
var cO,cP,cQ,cR,cS,cT,i,a5,cU,ft,cV,a6,cW,cX,O,cY int32
var a7,cZ,at,fu,fv,a8,fw,au,c0,c1,a9,c2,c3,c4,c5,c6 int32
var c7,ba,av,bb,fx,z,fy,c8,bc,aw,bd,c9,da,db,be,dc int32
var bf,bg,fz,fA,bh,dd,fB,A,fC,de,bi,ax,df,dg,bj,dh int32
var bk,di,bl,bm,fD,fE,dj,fF,fG,bn,g,bo,fH,bp,dk,bq int32
var dl,fI,br,ay,dm,dn,bs,do,dp,dq,B,fJ,dr,bt,fK,P int32
var fL,bu,bv,ds,dt,bw,du,bx,dv,dw,dx,dy,dz,Q,dA,dB int32
var dC,fM,fN,by,j,fO,bz,dD,bA,dE,fP,bB,az,dF,dG,bC int32
var dH,dI,dJ,C,fQ,dK,bD,fR,R,fS,bE,bF,dL,dM,bG,dN int32
var bH,dO,dP,dQ,dR,dS,S,dT,dU,fT,dV,bI,fU,dW,dX,dY int32
var fV,fW,fX,fY,fZ,dZ,d0,k,f0,d1,d2,bJ,d3,d4,d5,T int32
var bK,d6,f1,bL,q,aA,d7,U,f2,aB,d8,bM,V,aC,f3,f4 int32
var bN,f5,aD,d9,ea,bO,eb,ec,ed,ee,ef,eg,eh,D,f6,ei int32
var ej,bP,ek,el,em,W,en,f7,bQ,r,aE,eo,X,f8,aF,ep int32
var bR,Y,aG,f9,ga,bS,gb,aH,eq,er,bT,es,et,eu,ev,ew int32
var ex,ey,s,gc,gd,ez,eA,ge,gf,gg,gh,eB,gi,gj,t int32
_,_,_,_,_,_,_,_,_,_,_,_,_=eO,e4,fb,fd,ff,fh,fl,fn,fz,fD,ge,gg,gi
eC=m.G0
c=eC-240
m.G0=c
eD= *_i32(a,uint32(l0)+92)
if eD!=0{goto y
}
dY= *_i32(a,uint32(l0)+88)
fV= *_i32(a,uint32(dY))
fW= *_i32(a,uint32(fV)+100)
fX=m.T0[fW].(func(*base.Module,int32)int32)(m,dY)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
fZ= *_i32(a,uint32(l2)+8)
dZ=int32(*_i16(a,uint32(l2)+4))
if dZ<0{goto z
}
d0=dZ>>5
A: *_i32(a,uint32(l4))=d0
k=int32(*_i16(a,uint32(l1)+4))
if fX==0{goto B
}
if l3<0{goto C
}
ei= *_i32(a,uint32(l1)+8)
ej=k>>5
if k<0{goto D
}
bP=ej
E:if l3<bP{goto F
}
ek=bP
G:el=ei
em=ej
W=ek
H:en=int32(*_u16(a,uint32(l2)+4))
if en&1!=0{goto j
}
f7= *_i32(a,uint32(l2)+8)
bQ=base.I32_extend16_s(en)
if bQ<0{goto I
}
r=bQ>>5
J:if r<0{goto j
}
aE=r&(r>>31)
eo=r-aE
if uint32(r)<uint32(eo){goto K
}
X=eo
L:if X==0{goto j
}
f8= *_i32(a,uint32(l2)+16)
if bQ&2!=0{goto M
}
aF=f8
N:if k<0{goto O
}
ep=em
P:bR=ep-W
Y= -1
if X==0{s=Y
goto d
}
if aE<0{s=Y
goto d
}
if aF==0{s=Y
goto d
}
aG=int32(*_i16(a,uint32(l1)+4))
if aG&1!=0{s=Y
goto d
}
if X<0{goto Q
}
R:ga= *_i32(a,uint32(l1)+16)
if aG&2!=0{goto S
}
bS=ga
T:gb= *_i32(a,uint32(l1)+8)
if aG<0{goto U
}
aH=aG>>5
V:if W<aH{goto W
}
eq=aH
X:er=0
if er<=W{goto Y
}
bT=er
Z:es=aH-bT
if bR<es{goto aa
}
et=es
ab:eu=0
if eu<=bR{goto ac
}
ev=eu
ad:ew=1
ex=Fn35764(m,bS+bT<<1,ev,aF+aE<<(uint(ew)%32),X)
a=m.M
if ex!=0{goto ae
}
ey= -1
af:s=ey
d:if 0<=s{t=s
goto b
}
j:gc=Fn33085(m,l0,l1,l2,l3,l4)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
t=gc
b:m.G0=c+240
return t
m:gi=Fn32044(m,bU)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
t=eB
goto b
n: *_i32(a,uint32(l4))=0
eB= -1
goto m
o:ge=Fn35521(m,c)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
gg=Fn35521(m,c- -64)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
if eA==0{eB=ez
goto m
}
goto n
p:ez=e
eA=1
goto o
y:bU=Fn32037(m,c+144)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
aI=0
*_i32(a,uint32(c)+140)=aI
*_i32(a,uint32(c)+132)=aI
*_i32(a,uint32(c)+128)=25842244
*_i32(a,uint32(c)+136)=l3
l= *_i32(a,uint32(l0)+92)
E=c+128
eF=m.G0
b=eF-256
m.G0=b
aJ= *_i32(a,uint32(l)+192)
if aJ==aI{goto ag
}
bV= *_i32(a,uint32(E)+8)
bW=2
*_u16(a,uint32(b)+196)=uint16(bW)
bX=26254004
*_i32(a,uint32(b)+192)=bX
*_u16(a,uint32(b)+132)=uint16(bW)
*_i32(a,uint32(b)+128)=bX
if aJ<=0{goto q
}
bY=0
if bY<bV{goto ah
}
Z=bY
ai:u=l+120
bZ=b+70
F=0
f= -1
aj:b0=F+1
aK= *_i32(a,uint32(l)+188)
eG= *_i32(a,uint32(aK+F<<4))
if eG!=11{goto ak
}
b1=F+2
G=aK+b0<<4
eH= *_i32(a,uint32(G))
if eH!=0{goto al
}
b2=F+3
aL=aK+b1<<4
eI= *_i32(a,uint32(aL))
if eI!=1{N=b2
p=f
goto k
}
eJ= *_i32(a,uint32(G)+4)
eK=int32(*_u16(a,uint32(G)+8))
aa=eJ+eK
eL= *_i32(a,uint32(aL)+4)
aM=eL-aa
eM=m.G0
v=eM-16
m.G0=v
eN= *_i32(a,uint32(u)+8)
b3=int32(*_u16(a,uint32(u)+4))
aN=base.I32_extend16_s(b3)
if aN<0{goto am
}
ab=aN>>5
an:if aa<ab{goto ao
}
b4=ab
ap:b5=0
if b5<=aa{goto aq
}
aO=b5
ar:if b3&17==0{goto as
}
at:aQ= -2
aR=l+126
r: *_i32(a,uint32(v)+12)=aR+aO<<1
eO=Fn35510(m,b- -64,0,v+12,aQ)
a=m.M
eP= *_i32(a,uint32(v)+12)
*_i32(a,uint32(v)+8)=eP
m.G0=v+16
eQ= *_i32(a,uint32(l1)+8)
ca=int32(*_i16(a,uint32(l1)+4))
if ca<0{goto au
}
ac=ca>>5
av:if Z<ac{goto aw
}
h=ac
ax:w=ac-h
eR= *_i32(a,uint32(b)+72)
cb=int32(*_u16(a,uint32(b)+68))
ad=base.I32_extend16_s(cb)
if ad<0{goto ay
}
d=ad>>5
az:cc=cb&1
if l0!=0{goto aA
}
if cc!=0{o=f
goto c
}
if d<0{o=f
goto c
}
ai=d&(d>>31)
cn=d-ai
if uint32(d)<uint32(cn){goto aB
}
J=cn
aC:if J==0{o=f
goto c
}
eY= *_i32(a,uint32(b)+80)
if ad&2!=0{goto aD
}
aj=eY
aE:K= -1
if J==0{x=K
goto e
}
if ai<0{x=K
goto e
}
if aj==0{x=K
goto e
}
ak=int32(*_i16(a,uint32(l1)+4))
if ak&1!=0{x=K
goto e
}
if J<0{goto aF
}
aG:e0= *_i32(a,uint32(l1)+16)
if ak&2!=0{goto aH
}
aU=e0
aI:e1= *_i32(a,uint32(l1)+8)
if ak<0{goto aJ
}
al=ak>>5
aK:if h<al{goto aL
}
co=al
aM:cp=0
if cp<=h{goto aN
}
aV=cp
aO:cq=al-aV
if w<cq{goto aP
}
cr=cq
aQ:cs=0
if cs<=w{goto aR
}
ct=cs
aS:cu=1
cv=Fn35764(m,aU+aV<<1,ct,aj+ai<<(uint(cu)%32),J)
a=m.M
if cv!=0{goto aT
}
cw= -1
aU:x=cw
e:L=x
s:if L<0{o=f
goto c
}
if L<f{o=f
goto c
}
e2= *_i32(a,uint32(b)+72)
cx=int32(*_i16(a,uint32(b)+68))
if cx<0{goto aV
}
cy=cx>>5
aW:e3= *_i32(a,uint32(b)+136)
cz=int32(*_i16(a,uint32(b)+132))
if cz<0{goto aX
}
cA=cz>>5
aY:if cy<=cA{o=f
goto c
}
e4=Fn35527(m,b+128,b- -64)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
e6= *_i32(a,uint32(G)+4)
e7=int32(*_u16(a,uint32(G)+8))
am=e6+e7
e8= *_i32(a,uint32(aL)+4)
aW=e8-am
e9=m.G0
y=e9-16
m.G0=y
fa= *_i32(a,uint32(u)+8)
cB=int32(*_u16(a,uint32(u)+4))
aX=base.I32_extend16_s(cB)
if aX<0{goto aZ
}
an=aX>>5
a0:if am<an{goto a1
}
cC=an
a2:cD=0
if cD<=am{goto a3
}
aY=cD
a4:if cB&17==0{goto a5
}
a6:a0= -2
a1=l+126
t: *_i32(a,uint32(y)+12)=a1+aY<<1
fb=Fn35510(m,b,0,y+12,a0)
a=m.M
fc= *_i32(a,uint32(y)+12)
*_i32(a,uint32(y)+8)=fc
m.G0=y+16
fd=Fn35529(m,b+192,b)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
ff=Fn35521(m,b)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
o=L
c:fh=Fn35521(m,b- -64)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
N=b2
p=o
k:if N<aJ{F=N
f=p
goto aj
}
if p<0{goto q
}
*_i32(a,uint32(E)+8)=p
fj= *_i32(a,uint32(b)+136)
cI=int32(*_i16(a,uint32(b)+132))
if cI<0{goto a7
}
cJ=cI>>5
a8: *_i32(a,uint32(E)+12)=cJ+p
Fn32054(m,bU,b+192)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
a9:fl=Fn35521(m,b+128)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
fn=Fn35521(m,b+192)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
ba:m.G0=b+256
ao= *_i32(a,uint32(c)+136)
if ao<0{goto n
}
e=l0+16
fp= *_i32(a,uint32(l0)+24)
cK=int32(*_i16(a,uint32(l0)+20))
if cK<0{goto bb
}
ap=cK>>5
bc:aq=ap&(ap>>31)
a2=ap-aq
cL= -1
ar=int32(*_i16(a,uint32(e)+4))
if ar&1!=0{i=cL
goto u
}
fq=int32(*(*uint16)(unsafe.Add(a,_consts[120])))
if fq==0{i=cL
goto u
}
fr= *_i32(a,uint32(e)+16)
if ar&2!=0{goto bd
}
a3=fr
be:fs= *_i32(a,uint32(e)+8)
if ar<0{goto bf
}
as=ar>>5
bg:if aq<as{goto bh
}
cM=as
bi:cN=0
if cN<=aq{goto bj
}
a4=cN
bk:cO=as-a4
if a2<cO{goto bl
}
cP=cO
bm:cQ=0
if cQ<=a2{goto bn
}
cR=cQ
bo:cS=Fn35764(m,a3+a4<<1,cR,25873850,-1)
a=m.M
if cS!=0{goto bp
}
cT= -1
bq:i=cT
u:a5=int32(*_i16(a,uint32(l0)+20))
cU=a5>>5
if i<0{goto br
}
cV= *_i32(a,uint32(l0)+24)
if a5<0{goto bs
}
a6=cU
bt:if i<a6{goto bu
}
cW=a6
bv:cX=cV
O=cW
bw:if a5<0{goto bx
}
cY=cU
by:a7=cY-O
cZ= -1
at=int32(*_i16(a,uint32(e)+4))
if at&1!=0{ba=cZ
goto v
}
fu=int32(*(*uint16)(unsafe.Add(a,_consts[121])))
if fu==0{ba=cZ
goto v
}
fv= *_i32(a,uint32(e)+16)
if at&2!=0{goto bz
}
a8=fv
bA:fw= *_i32(a,uint32(e)+8)
if at<0{goto bB
}
au=at>>5
bC:if O<au{goto bD
}
c0=au
bE:c1=0
if c1<=O{goto bF
}
a9=c1
bG:c2=au-a9
if a7<c2{goto bH
}
c3=c2
bI:c4=0
if c4<=a7{goto bJ
}
c5=c4
bK:c6=Fn35764(m,a8+a9<<1,c5,25873856,-1)
a=m.M
if c6!=0{goto bL
}
c7= -1
bM:ba=c7
v:av= *_i32(a,uint32(c)+140)
bb=0
fx=m.G0
z=fx-16
m.G0=z
fy= *_i32(a,uint32(e)+8)
c8=int32(*_u16(a,uint32(e)+4))
bc=base.I32_extend16_s(c8)
if bc<bb{goto bN
}
aw=bc>>5
bO:if bb<aw{goto bP
}
bd=aw
bQ:if c8&17==0{goto bR
}
bS:bf= -2
bg=l0+22
w: *_i32(a,uint32(z)+12)=bg+bd<<1
fz=Fn35510(m,c- -64,0,z+12,bf)
a=m.M
fA= *_i32(a,uint32(z)+12)
*_i32(a,uint32(z)+8)=fA
m.G0=z+16
bh=ba+2
dd=2147483647
fB=m.G0
A=fB-16
m.G0=A
fC= *_i32(a,uint32(e)+8)
de=int32(*_u16(a,uint32(e)+4))
bi=base.I32_extend16_s(de)
if bi<0{goto bT
}
ax=bi>>5
bU:if bh<ax{goto bV
}
df=ax
bW:dg=0
if dg<=bh{goto bX
}
bj=dg
bY:if de&17==0{goto bZ
}
b0:bl= -2
bm=l0+22
x: *_i32(a,uint32(A)+12)=bm+bj<<1
fD=Fn35510(m,c,0,A+12,bl)
a=m.M
fE= *_i32(a,uint32(A)+12)
*_i32(a,uint32(A)+8)=fE
m.G0=A+16
dj=int32(*_u16(a,uint32(c)+68))
if dj&1!=0{goto b1
}
fG= *_i32(a,uint32(c)+72)
bn=base.I32_extend16_s(dj)
if bn<0{goto b2
}
g=bn>>5
b3:bo=ao-g
fH= *_i32(a,uint32(c)+80)
if bn&2!=0{goto b4
}
bp=fH
b5:dk=0
if dk<g{goto b6
}
bq=dk
b7:dl=int32(*_u16(a,uint32(l1)+4))
if dl&1!=0{Q=255
goto h
}
fI= *_i32(a,uint32(l1)+8)
br=base.I32_extend16_s(dl)
if br<0{goto b8
}
ay=br>>5
b9:if bo<ay{goto ca
}
dm=ay
cb:dn=0
if dn<=bo{goto cc
}
bs=dn
cd:do=ay-bs
if g<do{goto ce
}
dp=do
cf:dq=0
if dq<=g{goto cg
}
B=dq
ch:if bp==0{goto ci
}
fJ= *_i32(a,uint32(l1)+16)
dr=g&(g>>31)<<1
bt=bp+dr
if bq<0{goto cj
}
P=bq
ck:fL=base.B2i32(B<P)
bu=base.B2i32(P<B)-fL
if B<P{goto cl
}
bv=P
cm:if bv<=0{Q=bu
goto h
}
if br&2!=0{goto cn
}
ds=fJ
co:dt=bs<<1+ds
if dt==bt{Q=bu
goto h
}
bw=dt
du=bv+1
bx=bt
cp:dv=int32(*_u16(a,uint32(bw)))
dw=int32(*_u16(a,uint32(bx)))
if dv==dw{goto cq
}
Q=int32(uint32(dv-dw)>>15)|1
h:dA=base.I32_extend8_s(Q)
cr:dB=dA
cs:if dB!=0{goto p
}
dC=int32(*_u16(a,uint32(c)+4))
if dC&1!=0{goto ct
}
fN= *_i32(a,uint32(c)+8)
by=base.I32_extend16_s(dC)
if by<0{goto cu
}
j=by>>5
cv:fO= *_i32(a,uint32(c)+16)
if by&2!=0{goto cw
}
bz=fO
cx:dD=0
if dD<j{goto cy
}
bA=dD
cz:dE=int32(*_u16(a,uint32(l1)+4))
if dE&1!=0{S=255
goto i
}
fP= *_i32(a,uint32(l1)+8)
bB=base.I32_extend16_s(dE)
if bB<0{goto cA
}
az=bB>>5
cB:if av<az{goto cC
}
dF=az
cD:dG=0
if dG<=av{goto cE
}
bC=dG
cF:dH=az-bC
if j<dH{goto cG
}
dI=dH
cH:dJ=0
if dJ<=j{goto cI
}
C=dJ
cJ:if bz==0{goto cK
}
fQ= *_i32(a,uint32(l1)+16)
dK=j&(j>>31)<<1
bD=bz+dK
if bA<0{goto cL
}
R=bA
cM:fS=base.B2i32(C<R)
bE=base.B2i32(R<C)-fS
if C<R{goto cN
}
bF=R
cO:if bF<=0{S=bE
goto i
}
if bB&2!=0{goto cP
}
dL=fQ
cQ:dM=bC<<1+dL
if dM==bD{S=bE
goto i
}
bG=dM
dN=bF+1
bH=bD
cR:dO=int32(*_u16(a,uint32(bG)))
dP=int32(*_u16(a,uint32(bH)))
if dO==dP{goto cS
}
S=int32(uint32(dO-dP)>>15)|1
i:dT=base.I32_extend8_s(S)
cT:dU=dT
cU:if dU!=0{goto p
}
fT= *_i32(a,uint32(c)+72)
dV=int32(*_i16(a,uint32(c)+68))
if dV<0{goto cV
}
bI=dV>>5
cW:fU= *_i32(a,uint32(c)+8)
dW=int32(*_i16(a,uint32(c)+4))
if dW<0{goto cX
}
dX=dW>>5
cY: *_i32(a,uint32(l4))=bI+(av-ao)+dX
ez=ao-bI
eA=0
goto o
a:return 0
ag: *_i64(a,uint32(E)+8)= -1
goto ba
q: *_i64(a,uint32(E)+8)= -1
goto a9
ah:Z=bV
goto ai
ak:N=b0
p=f
goto k
al:N=b1
p=f
goto k
am:ab=eN
goto an
ao:b4=aa
goto ap
aq:aO=b4
goto ar
as:b6=ab-aO
if aM<b6{goto cZ
}
b7=b6
c0:b8=0
if b8<=aM{goto c1
}
aP=b8
c2:if aN&2!=0{goto c3
}
b9= *_i32(a,uint32(u)+16)
if b9!=0{aQ=aP
aR=b9
goto r
}
goto at
cZ:b7=aM
goto c0
c1:aP=b7
goto c2
c3:aQ=aP
aR=l+126
goto r
au:ac=eQ
goto av
aw:h=Z
goto ax
ay:d=eR
goto az
aA:if cc!=0{goto l
}
if d<0{goto l
}
ae=d&(d>>31)
cd=d-ae
if uint32(d)<uint32(cd){goto c4
}
H=cd
c5:if H==0{goto l
}
eS= *_i32(a,uint32(b)+80)
if ad&2!=0{goto c6
}
af=eS
c7:I= -1
if H==0{n=I
goto f
}
if ae<0{n=I
goto f
}
if af==0{n=I
goto f
}
ag=int32(*_i16(a,uint32(l1)+4))
if ag&1!=0{n=I
goto f
}
if H<0{goto c8
}
c9:eU= *_i32(a,uint32(l1)+16)
if ag&2!=0{goto da
}
aS=eU
db:eV= *_i32(a,uint32(l1)+8)
if ag<0{goto dc
}
ah=ag>>5
dd:if h<ah{goto de
}
ce=ah
df:cf=0
if cf<=h{goto dg
}
aT=cf
dh:cg=ah-aT
if w<cg{goto di
}
ch=cg
dj:ci=0
if ci<=w{goto dk
}
cj=ci
dl:ck=1
cl=Fn35764(m,aS+aT<<1,cj,af+ae<<(uint(ck)%32),H)
a=m.M
if cl!=0{goto dm
}
cm= -1
dn:n=cm
f:if 0<=n{L=n
goto s
}
l: *_i32(a,uint32(b))= -1
eW=Fn33085(m,l0,l1,b- -64,Z,b)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
L=eW
goto s
c4:H=d
goto c5
c6:af=bZ
goto c7
c8:eT=int32(*_u16(a,uint32(af+ae<<1)))
if eT==0{n=I
goto f
}
goto c9
da:aS=l1+6
goto db
dc:ah=eV
goto dd
de:ce=h
goto df
dg:aT=ce
goto dh
di:ch=w
goto dj
dk:cj=ch
goto dl
dm:cm=(cl-aS)>>(uint(ck)%32)
goto dn
aB:J=d
goto aC
aD:aj=bZ
goto aE
aF:eZ=int32(*_u16(a,uint32(aj+ai<<1)))
if eZ==0{x=K
goto e
}
goto aG
aH:aU=l1+6
goto aI
aJ:al=e1
goto aK
aL:co=h
goto aM
aN:aV=co
goto aO
aP:cr=w
goto aQ
aR:ct=cr
goto aS
aT:cw=(cv-aU)>>(uint(cu)%32)
goto aU
aV:cy=e2
goto aW
aX:cA=e3
goto aY
aZ:an=fa
goto a0
a1:cC=am
goto a2
a3:aY=cC
goto a4
a5:cE=an-aY
if aW<cE{goto do
}
cF=cE
dp:cG=0
if cG<=aW{goto dq
}
aZ=cG
dr:if aX&2!=0{goto ds
}
cH= *_i32(a,uint32(u)+16)
if cH!=0{a0=aZ
a1=cH
goto t
}
goto a6
do:cF=aW
goto dp
dq:aZ=cF
goto dr
ds:a0=aZ
a1=l+126
goto t
a7:cJ=fj
goto a8
bb:ap=fp
goto bc
bd:a3=l0+22
goto be
bf:as=fs
goto bg
bh:cM=aq
goto bi
bj:a4=cM
goto bk
bl:cP=a2
goto bm
bn:cR=cP
goto bo
bp:cT=(cS-a3)>>1
goto bq
br:ft= *_i32(a,uint32(l0)+24)
cX=ft
O=0
goto bw
bs:a6=cV
goto bt
bu:cW=i
goto bv
bx:cY=cX
goto by
bz:a8=l0+22
goto bA
bB:au=fw
goto bC
bD:c0=O
goto bE
bF:a9=c0
goto bG
bH:c3=a7
goto bI
bJ:c5=c3
goto bK
bL:c7=(c6-a8)>>1
goto bM
bN:aw=fy
goto bO
bP:bd=bb
goto bQ
bR:c9=aw-bd
if i<c9{goto dt
}
da=c9
du:db=0
if db<=i{goto dv
}
be=db
dw:if bc&2!=0{goto dx
}
dc= *_i32(a,uint32(e)+16)
if dc!=0{bf=be
bg=dc
goto w
}
goto bS
dt:da=i
goto du
dv:be=da
goto dw
dx:bf=be
bg=l0+22
goto w
bT:ax=fC
goto bU
bV:df=bh
goto bW
bX:bj=df
goto bY
bZ:dh=ax-bj
if dd<dh{goto dy
}
bk=dh
dz:if bi&2!=0{goto dA
}
di= *_i32(a,uint32(e)+16)
if di!=0{bl=bk
bm=di
goto x
}
goto b0
dy:bk=dd
goto dz
dA:bl=bk
bm=l0+22
goto x
b1:fF=int32(*_u8(a,uint32(l1)+4))
dB=(fF^ -1)&1
goto cs
b2:g=fG
goto b3
b4:bp=c+70
goto b5
b6:bq=g
goto b7
b8:ay=fI
goto b9
ca:dm=bo
goto cb
cc:bs=dm
goto cd
ce:dp=g
goto cf
cg:B=dp
goto ch
ci:dA=base.I32_extend8_s(base.B2i32(B!=0))
goto cr
cj:fK=Fn35766(m,bt+dr)
a=m.M
P=fK
goto ck
cl:bv=B
goto cm
cn:ds=l1+6
goto co
cq:dx=2
dy=1
dz=du-dy
if dy<dz{bw=bw+dx
du=dz
bx=bx+dx
goto cp
}
Q=bu
goto h
ct:fM=int32(*_u8(a,uint32(l1)+4))
dU=(fM^ -1)&1
goto cU
cu:j=fN
goto cv
cw:bz=c+6
goto cx
cy:bA=j
goto cz
cA:az=fP
goto cB
cC:dF=av
goto cD
cE:bC=dF
goto cF
cG:dI=j
goto cH
cI:C=dI
goto cJ
cK:dT=base.I32_extend8_s(base.B2i32(C!=0))
goto cT
cL:fR=Fn35766(m,bD+dK)
a=m.M
R=fR
goto cM
cN:bF=C
goto cO
cP:dL=l1+6
goto cQ
cS:dQ=2
dR=1
dS=dN-dR
if dR<dS{bG=bG+dQ
dN=dS
bH=bH+dQ
goto cR
}
S=bE
goto i
cV:bI=fT
goto cW
cX:dX=fU
goto cY
z:d0=fZ
goto A
B:if l3<0{goto dB
}
d1= *_i32(a,uint32(l1)+8)
d2=k>>5
if k<0{goto dC
}
bJ=d2
dD:if l3<bJ{goto dE
}
d3=bJ
dF:d4=d2
d5=d1
T=d3
dG:bK= -1
d6=int32(*_u16(a,uint32(l2)+4))
if d6&1!=0{t=bK
goto b
}
f1= *_i32(a,uint32(l2)+8)
bL=base.I32_extend16_s(d6)
if bL<0{goto dH
}
q=bL>>5
dI:if q<0{t=bK
goto b
}
aA=q&(q>>31)
d7=q-aA
if uint32(q)<uint32(d7){goto dJ
}
U=d7
dK:if U==0{t=bK
goto b
}
f2= *_i32(a,uint32(l2)+16)
if bL&2!=0{goto dL
}
aB=f2
dM:if k<0{goto dN
}
d8=d4
dO:bM=d8-T
V= -1
if U==0{D=V
goto g
}
if aA<0{D=V
goto g
}
if aB==0{D=V
goto g
}
aC=int32(*_i16(a,uint32(l1)+4))
if aC&1!=0{D=V
goto g
}
if U<0{goto dP
}
dQ:f4= *_i32(a,uint32(l1)+16)
if aC&2!=0{goto dR
}
bN=f4
dS:f5= *_i32(a,uint32(l1)+8)
if aC<0{goto dT
}
aD=aC>>5
dU:if T<aD{goto dV
}
d9=aD
dW:ea=0
if ea<=T{goto dX
}
bO=ea
dY:eb=aD-bO
if bM<eb{goto dZ
}
ec=eb
d0:ed=0
if ed<=bM{goto d1
}
ee=ed
d2:ef=1
eg=Fn35764(m,bN+bO<<1,ee,aB+aA<<(uint(ef)%32),U)
a=m.M
if eg!=0{goto d3
}
eh= -1
d4:D=eh
g:t=D
goto b
dB:f0= *_i32(a,uint32(l1)+8)
d4=k>>5
d5=f0
T=0
goto dG
dC:bJ=d1
goto dD
dE:d3=l3
goto dF
dH:q=f1
goto dI
dJ:U=q
goto dK
dL:aB=l2+6
goto dM
dN:d8=d5
goto dO
dP:f3=int32(*_u16(a,uint32(aB+aA<<1)))
if f3==0{D=V
goto g
}
goto dQ
dR:bN=l1+6
goto dS
dT:aD=f5
goto dU
dV:d9=T
goto dW
dX:bO=d9
goto dY
dZ:ec=bM
goto d0
d1:ee=ec
goto d2
d3:eh=(eg-bN)>>(uint(ef)%32)
goto d4
C:f6= *_i32(a,uint32(l1)+8)
el=f6
em=k>>5
W=0
goto H
D:bP=ei
goto E
F:ek=l3
goto G
I:r=f7
goto J
K:X=r
goto L
M:aF=l2+6
goto N
O:ep=el
goto P
Q:f9=int32(*_u16(a,uint32(aF+aE<<1)))
if f9==0{s=Y
goto d
}
goto R
S:bS=l1+6
goto T
U:aH=gb
goto V
W:eq=W
goto X
Y:bT=eq
goto Z
aa:et=bR
goto ab
ac:ev=et
goto ad
ae:ey=(ex-bS)>>(uint(ew)%32)
goto af
}
func Fn33494(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bg,nw,nx,f3,ny,f4,nz,f5,bh,nA,bi,f6,f7,nB,f8,nC int32
var nD,f9,nE,b,c,bj,R,nF,nG,nH,nI,nJ,nK,nL,nM,nN int32
var nO,nP,nQ,nR,nS,nT,nU,nV,nW,nX,nY,nZ,n0,n1,n2,n3 int32
var n4,n5,n6,n7,n8,n9,oa,ob,oc,od,oe,of,og,oh,oi,oj int32
var ok,ol,om,on,oo,op,oq,or,os,ot,ou,ov,ow,ox,oy,oz int32
var oA,oB,oC,oD,oE,oF,oG,oH,oI,oJ,oK,oL,ga,gb,oM,oN int32
var gc,gd,ge,gf,bk,bl,S,gg,bm,gh,oO,bn,T,gi,oP,gj int32
var bo,oQ,bp,gk,oR,gl,oS,gm,bq,gn,d,gp,gq,gr,br,gs int32
var bs,bt,U,gt,bu,gu,oT,bv,V,gv,oU,gw,bw,oV,bx,gx int32
var oW,gy,oX,gz,by,gA,e,gB,gC,gD,bz,gE,bA,bB,W,gF int32
var bC,gG,oY,bD,X,gH,oZ,gI,bE,o0,bF,gJ,o1,gK,o2,gL int32
var bG,gM,f,gN,gO,gP,bH,gQ,bI,bJ,Y,gR,bK,gS,o3,bL int32
var Z,gT,o4,gU,bM,o5,bN,gV,o6,gW,o7,gX,bO,gY,g,gZ int32
var g0,g1,bP,g2,bQ,bR,aa,g3,bS,g4,o8,bT,ab,g5,o9,g6 int32
var bU,pa,bV,g7,pb,g8,pc,g9,bW,ha,h,hb,hc,hd,bX,he int32
var bY,bZ,ac,hf,b0,hg,pd,b1,ad,hh,pe,hi,b2,pf,b3,hj int32
var pg,hk,ph,hl,b4,hm,i,hn,ho,hp,b5,hq,b6,b7,ae,hr int32
var b8,hs,pi,b9,af,ht,pj,hu,ca,pk,cb,hv,pl,hw,pm,hx int32
var cc,hy,j,hz,hA,hB,cd,hC,ce,cf,ag,hD,cg,hE,pn,ch int32
var ah,hF,po,hG,ci,pp,cj,hH,pq,hI,pr,hJ,ck,hK,k,hL int32
var hM,hN,cl,hO,cm,cn,ai,hP,co,hQ,ps,cp,aj,hR,pt,hS int32
var cq,pu,cr,hT,pv,hU,pw,hV,cs,hW,l,hX,hY,hZ,ct,h0 int32
var cu,cv,ak,h1,cw,h2,px,cx,al,h3,py,h4,cy,pz,cz,h5 int32
var pA,h6,pB,h7,cA,h8,n,h9,ia,ib,cB,ic,cC,cD,am,id int32
var cE,ie,pC,cF,an,ig,pD,ih,cG,pE,cH,ii,pF,ij,pG,ik int32
var cI,il,o,im,in,io,cJ,ip,cK,cL,ao,iq,cM,ir,pH,cN int32
var ap,is,pI,it,cO,pJ,cP,iu,pK,iv,pL,iw,cQ,ix,p,iy int32
var iz,iA,cR,iB,cS,cT,aq,iC,cU,iD,pM,cV,ar,iE,pN,iF int32
var cW,pO,cX,iG,pP,iH,pQ,iI,cY,iJ,q,iK,iL,iM,cZ,iN int32
var c0,c1,as,iO,c2,iP,pR,c3,at,iQ,pS,iR,c4,pT,c5,iS int32
var pU,iT,pV,iU,c6,iV,r,iW,iX,iY,c7,iZ,c8,c9,au,i0 int32
var da,i1,pW,db,av,i2,pX,i3,dc,pY,dd,i4,pZ,i5,p0,i6 int32
var de,i7,s,i8,i9,ja,df,jb,dg,dh,aw,jc,di,jd,p1,dj int32
var ax,je,p2,jf,dk,p3,dl,jg,p4,jh,p5,ji,dm,jj,t,jk int32
var jl,jm,dn,jn,do,dp,ay,jo,dq,jp,p6,dr,az,jq,p7,jr int32
var ds,p8,dt,js,p9,jt,qa,ju,du,jv,u,jw,jx,jy,dv,jz int32
var dw,dx,aA,jA,dy,jB,qb,dz,aB,jC,qc,jD,dA,qd,dB,jE int32
var qe,jF,qf,jG,dC,jH,v,jI,jJ,jK,dD,jL,dE,dF,aC,jM int32
var dG,jN,qg,dH,aD,jO,qh,jP,dI,qi,dJ,jQ,qj,jR,qk,jS int32
var dK,jT,w,jU,jV,jW,dL,jX,dM,dN,aE,jY,dO,jZ,ql,dP int32
var aF,j0,qm,j1,dQ,qn,dR,j2,qo,j3,qp,j4,dS,j5,x,j6 int32
var j7,dT,aG,j8,j9,qq,ka,qr,kb,dU,qs,dV,kc,qt,kd,qu int32
var aH,ke,kf,dW,kg,dX,dY,aI,kh,dZ,ki,qv,d0,aJ,kj,qw int32
var kk,d1,qx,d2,kl,qy,km,qz,kn,d3,ko,y,kp,kq,kr,d4 int32
var ks,d5,d6,aK,kt,d7,ku,qA,d8,aL,kv,qB,kw,d9,qC,ea int32
var kx,qD,ky,qE,kz,eb,kA,z,kB,kC,kD,ec,kE,ed,ee,aM int32
var kF,ef,kG,qF,eg,aN,kH,qG,kI,eh,qH,ei,kJ,qI,kK,qJ int32
var kL,ej,kM,A,kN,kO,kP,ek,kQ,el,em,aO,kR,en,kS,qK int32
var eo,aP,kT,qL,kU,ep,qM,eq,kV,qN,kW,qO,kX,er,kY,B int32
var kZ,k0,k1,es,k2,et,eu,aQ,k3,ev,k4,qP,ew,aR,k5,qQ int32
var k6,ex,qR,ey,k7,qS,k8,qT,k9,ez,la,C,lb,lc,ld,eA int32
var le,eB,eC,aS,lf,eD,lg,qU,eE,aT,lh,qV,li,eF,qW,eG int32
var lj,qX,lk,qY,ll,eH,lm,D,ln,lo,lp,eI,lq,eJ,eK,aU int32
var lr,eL,ls,qZ,eM,aV,lt,q0,lu,eN,q1,eO,lv,q2,lw,q3 int32
var lx,eP,ly,E,lz,lA,lB,eQ,lC,eR,eS,aW,lD,eT,lE,q4 int32
var eU,aX,lF,q5,lG,eV,q6,eW,lH,q7,lI,q8,lJ,eX,lK,F int32
var lL,lM,lN,eY,lO,eZ,e0,aY,lP,e1,lQ,q9,e2,aZ,lR,ra int32
var lS,e3,rb,e4,lT,rc,lU,rd,lV,e5,lW,G,lX,lY,lZ,e6 int32
var l2,e7,e8,a0,l3,e9,l4,re,fa,a1,l5,rf,l6,fb,rg,fc int32
var l7,rh,l8,ri,l9,fd,ma,H,mb,mc,md,fe,me,ff,fg,a2 int32
var mf,fh,mg,rj,fi,a3,mh,rk,mi,fj,rl,fk,mj,rm,mk,rn int32
var ml,fl,mm,I,mn,mo,mp,fm,mq,fn,fo,a4,mr,fp,ms,ro int32
var fq,a5,mt,rp,mu,fr,rq,fs,mv,rr,mw,rs,mx,ft,my,J int32
var mz,mA,mB,fu,mC,fv,fw,a6,mD,fx,mE,rt,fy,a7,mF,ru int32
var mG,fz,rv,fA,mH,rw,mI,rx,mJ,fB,mK,K,mL,mM,mN,fC int32
var mO,fD,fE,a8,mP,fF,mQ,ry,fG,a9,mR,rz,mS,fH,rA,fI int32
var mT,rB,mU,rC,mV,fJ,mW,L,mX,mY,mZ,fK,m0,fL,fM,ba int32
var m1,fN,m2,rD,fO,bb,m3,rE,m4,fP,rF,fQ,m5,rG,m6,rH int32
var m7,fR,m8,N,m9,na,rI,nb,nc,nd,ne,rJ,rK,nf,ng,fS int32
var rL,rM,nh,ni,fT,rN,nj,rO,rP,rQ,bc,fU,rR,nk,rS,nl int32
var fV,nm,fW,fX,bd,nn,fY,no,rT,fZ,be,np,rU,nq,f0,rV int32
var f1,nr,rW,ns,rX,nt,f2,nu,O,bf,rY,P,nv,rZ,r0,Q int32
var r1,r2,r3,r4,r5,r6 int64
var r7,r8 float64
bg=0
nw=Fn31849(m,l0,l1)
a=m.M
nx=m.ExcPending
if nx!=0{goto Q
}
if nw==0{goto R
}
f3=int32(*_u16(a,uint32(l0)+96))
if f3&1!=0{goto S
}
f4=int32(*_u16(a,uint32(l1)+96))
if f4&1!=0{Q=bg
goto L
}
nz= *_i32(a,uint32(l0)+100)
f5=base.I32_extend16_s(f3)
if f5<0{goto T
}
bh=f5>>5
U:nA= *_i32(a,uint32(l1)+100)
bi=base.I32_extend16_s(f4)
if bi<0{goto V
}
f6=bi>>5
W:if bh!=f6{Q=bg
goto L
}
f7=l0+92
nB= *_i32(a,uint32(l1)+108)
if bi&2!=0{goto X
}
f8=nB
Y:nC= *_i32(a,uint32(f7)+16)
nD=int32(*_u16(a,uint32(f7)+4))
if nD&2!=0{goto Z
}
f9=nC
aa:nE=Fn37983(m,f9,f8,bh<<1)
a=m.M
if base.B2i32(nE==0)==0{Q=bg
goto L
}
ab:b= *_i32(a,uint32(l0)+320)
if b==0{goto ac
}
c= *_i32(a,uint32(l1)+320)
if c==0{goto ad
}
bj=1
if b==c{P=bj
goto M
}
R= *_i32(a,uint32(b)+8)
nF= *_i32(a,uint32(c)+8)
if R!=nF{goto a
}
nG= *_i32(a,uint32(b)+16)
nH= *_i32(a,uint32(c)+16)
if nG!=nH{goto a
}
nI= *_i32(a,uint32(b)+24)
nJ= *_i32(a,uint32(c)+24)
if nI!=nJ{goto a
}
nK= *_i32(a,uint32(b)+32)
nL= *_i32(a,uint32(c)+32)
if nK!=nL{goto a
}
nM= *_i32(a,uint32(b)+40)
nN= *_i32(a,uint32(c)+40)
if nM!=nN{goto a
}
nO= *_i32(a,uint32(b)+48)
nP= *_i32(a,uint32(c)+48)
if nO!=nP{goto a
}
nQ= *_i32(a,uint32(b)+56)
nR= *_i32(a,uint32(c)+56)
if nQ!=nR{goto a
}
nS= *_i32(a,uint32(b)+64)
nT= *_i32(a,uint32(c)+64)
if nS!=nT{goto a
}
nU= *_i32(a,uint32(b)+72)
nV= *_i32(a,uint32(c)+72)
if nU!=nV{goto a
}
nW= *_i32(a,uint32(b)+80)
nX= *_i32(a,uint32(c)+80)
if nW!=nX{goto a
}
nY= *_i32(a,uint32(b)+88)
nZ= *_i32(a,uint32(c)+88)
if nY!=nZ{goto a
}
n0= *_i32(a,uint32(b)+96)
n1= *_i32(a,uint32(c)+96)
if n0!=n1{goto a
}
n2= *_i32(a,uint32(b)+104)
n3= *_i32(a,uint32(c)+104)
if n2!=n3{goto a
}
n4= *_i32(a,uint32(b)+112)
n5= *_i32(a,uint32(c)+112)
if n4!=n5{goto a
}
n6= *_i32(a,uint32(b)+120)
n7= *_i32(a,uint32(c)+120)
if n6!=n7{goto a
}
n8= *_i32(a,uint32(b)+128)
n9= *_i32(a,uint32(c)+128)
if n8!=n9{goto a
}
oa= *_i32(a,uint32(b)+136)
ob= *_i32(a,uint32(c)+136)
if oa!=ob{goto a
}
oc= *_i32(a,uint32(b)+144)
od= *_i32(a,uint32(c)+144)
if oc!=od{goto a
}
oe= *_i32(a,uint32(b)+152)
of= *_i32(a,uint32(c)+152)
if oe!=of{goto a
}
og= *_i32(a,uint32(b)+160)
oh= *_i32(a,uint32(c)+160)
if og!=oh{goto a
}
oi= *_i32(a,uint32(b)+232)
oj= *_i32(a,uint32(c)+232)
if oi!=oj{goto a
}
ok= *_i32(a,uint32(b)+240)
ol= *_i32(a,uint32(c)+240)
if ok!=ol{goto a
}
om= *_i32(a,uint32(b)+248)
on= *_i32(a,uint32(c)+248)
if om!=on{goto a
}
oo= *_i32(a,uint32(b)+256)
op= *_i32(a,uint32(c)+256)
if oo!=op{goto a
}
oq= *_i32(a,uint32(b)+264)
or= *_i32(a,uint32(c)+264)
if oq!=or{goto a
}
os= *_i32(a,uint32(b)+272)
ot= *_i32(a,uint32(c)+272)
if os!=ot{goto a
}
ou= *_i32(a,uint32(b)+280)
ov= *_i32(a,uint32(c)+280)
if ou!=ov{goto a
}
ow= *_i32(a,uint32(b)+288)
ox= *_i32(a,uint32(c)+288)
if ow!=ox{goto a
}
oy= *_i32(a,uint32(b)+296)
oz= *_i32(a,uint32(c)+296)
if oy!=oz{goto a
}
oA= *_i32(a,uint32(b)+448)
oB= *_i32(a,uint32(c)+448)
if oA!=oB{goto a
}
oC= *_i32(a,uint32(b)+456)
oD= *_i32(a,uint32(c)+456)
if oC!=oD{goto a
}
oE= *_i32(a,uint32(b)+464)
oF= *_i32(a,uint32(c)+464)
if oE!=oF{goto a
}
oG= *_i32(a,uint32(b)+472)
oH= *_i32(a,uint32(c)+472)
if oG!=oH{goto a
}
oI= *_i32(a,uint32(b)+480)
oJ= *_i32(a,uint32(c)+480)
if oI!=oJ{goto a
}
oK= *_i32(a,uint32(b)+488)
oL= *_i32(a,uint32(c)+488)
if oK!=oL{goto a
}
r1= *_i64(a,uint32(b)+416)
r2= *_i64(a,uint32(c)+416)
ga=424
r3= *_i64(a,uint32(b+ga))
r4= *_i64(a,uint32(c+ga))
gb=440
oM= *_i32(a,uint32(b+gb))
oN= *_i32(a,uint32(c+gb))
gc=432
r5= *_i64(a,uint32(b+gc))
r6= *_i64(a,uint32(c+gc))
if r1^r2|(r3^r4)|(base.I64_extend_i32_u(oM^oN)|(r5^r6))!=0{goto a
}
gd= *_i32(a,uint32(b)+4)
ge= *_i32(a,uint32(c)+4)
gf=1
if gd==ge{d=gf
goto b
}
if R<=0{d=gf
goto b
}
bk=R<<6
bl=gd
S=ge
gg=R+1
ae:bm=bl+bk
gh=int32(*_u16(a,uint32(bm-60)))
if gh&1!=0{goto af
}
bn=0
T=S+bk
gi=int32(*_u16(a,uint32(T-60)))
if gi&1!=0{d=bn
goto b
}
oP= *_i32(a,uint32(bm-56))
gj=base.I32_extend16_s(gh)
if gj<0{goto ag
}
bo=gj>>5
ah:oQ= *_i32(a,uint32(T-56))
bp=base.I32_extend16_s(gi)
if bp<0{goto ai
}
gk=bp>>5
aj:if bo!=gk{d=bn
goto b
}
oR= *_i32(a,uint32(T-48))
if bp&2!=0{goto ak
}
gl=oR
al:oS=Fn35533(m,bm+-64,gl,bo)
a=m.M
if oS==0{d=bn
goto b
}
am:gm= -64
bq=1
gn=gg-bq
if bq<gn{bl=bl+gm
S=S+gm
gg=gn
goto ae
}
d=bq
b:gp=d
an:if gp==0{goto a
}
gq= *_i32(a,uint32(b)+12)
gr= *_i32(a,uint32(c)+12)
br= *_i32(a,uint32(b)+16)
gs=1
if gq==gr{e=gs
goto c
}
if br<=0{e=gs
goto c
}
bs=br<<6
bt=gq
U=gr
gt=br+1
ao:bu=bt+bs
gu=int32(*_u16(a,uint32(bu-60)))
if gu&1!=0{goto ap
}
bv=0
V=U+bs
gv=int32(*_u16(a,uint32(V-60)))
if gv&1!=0{e=bv
goto c
}
oU= *_i32(a,uint32(bu-56))
gw=base.I32_extend16_s(gu)
if gw<0{goto aq
}
bw=gw>>5
ar:oV= *_i32(a,uint32(V-56))
bx=base.I32_extend16_s(gv)
if bx<0{goto as
}
gx=bx>>5
at:if bw!=gx{e=bv
goto c
}
oW= *_i32(a,uint32(V-48))
if bx&2!=0{goto au
}
gy=oW
av:oX=Fn35533(m,bu+-64,gy,bw)
a=m.M
if oX==0{e=bv
goto c
}
aw:gz= -64
by=1
gA=gt-by
if by<gA{bt=bt+gz
U=U+gz
gt=gA
goto ao
}
e=by
c:gB=e
ax:if gB==0{goto a
}
gC= *_i32(a,uint32(b)+20)
gD= *_i32(a,uint32(c)+20)
bz= *_i32(a,uint32(b)+24)
gE=1
if gC==gD{f=gE
goto d
}
if bz<=0{f=gE
goto d
}
bA=bz<<6
bB=gC
W=gD
gF=bz+1
ay:bC=bB+bA
gG=int32(*_u16(a,uint32(bC-60)))
if gG&1!=0{goto az
}
bD=0
X=W+bA
gH=int32(*_u16(a,uint32(X-60)))
if gH&1!=0{f=bD
goto d
}
oZ= *_i32(a,uint32(bC-56))
gI=base.I32_extend16_s(gG)
if gI<0{goto aA
}
bE=gI>>5
aB:o0= *_i32(a,uint32(X-56))
bF=base.I32_extend16_s(gH)
if bF<0{goto aC
}
gJ=bF>>5
aD:if bE!=gJ{f=bD
goto d
}
o1= *_i32(a,uint32(X-48))
if bF&2!=0{goto aE
}
gK=o1
aF:o2=Fn35533(m,bC+-64,gK,bE)
a=m.M
if o2==0{f=bD
goto d
}
aG:gL= -64
bG=1
gM=gF-bG
if bG<gM{bB=bB+gL
W=W+gL
gF=gM
goto ay
}
f=bG
d:gN=f
aH:if gN==0{goto a
}
gO= *_i32(a,uint32(b)+28)
gP= *_i32(a,uint32(c)+28)
bH= *_i32(a,uint32(b)+32)
gQ=1
if gO==gP{g=gQ
goto e
}
if bH<=0{g=gQ
goto e
}
bI=bH<<6
bJ=gO
Y=gP
gR=bH+1
aI:bK=bJ+bI
gS=int32(*_u16(a,uint32(bK-60)))
if gS&1!=0{goto aJ
}
bL=0
Z=Y+bI
gT=int32(*_u16(a,uint32(Z-60)))
if gT&1!=0{g=bL
goto e
}
o4= *_i32(a,uint32(bK-56))
gU=base.I32_extend16_s(gS)
if gU<0{goto aK
}
bM=gU>>5
aL:o5= *_i32(a,uint32(Z-56))
bN=base.I32_extend16_s(gT)
if bN<0{goto aM
}
gV=bN>>5
aN:if bM!=gV{g=bL
goto e
}
o6= *_i32(a,uint32(Z-48))
if bN&2!=0{goto aO
}
gW=o6
aP:o7=Fn35533(m,bK+-64,gW,bM)
a=m.M
if o7==0{g=bL
goto e
}
aQ:gX= -64
bO=1
gY=gR-bO
if bO<gY{bJ=bJ+gX
Y=Y+gX
gR=gY
goto aI
}
g=bO
e:gZ=g
aR:if gZ==0{goto a
}
g0= *_i32(a,uint32(b)+36)
g1= *_i32(a,uint32(c)+36)
bP= *_i32(a,uint32(b)+40)
g2=1
if g0==g1{h=g2
goto f
}
if bP<=0{h=g2
goto f
}
bQ=bP<<6
bR=g0
aa=g1
g3=bP+1
aS:bS=bR+bQ
g4=int32(*_u16(a,uint32(bS-60)))
if g4&1!=0{goto aT
}
bT=0
ab=aa+bQ
g5=int32(*_u16(a,uint32(ab-60)))
if g5&1!=0{h=bT
goto f
}
o9= *_i32(a,uint32(bS-56))
g6=base.I32_extend16_s(g4)
if g6<0{goto aU
}
bU=g6>>5
aV:pa= *_i32(a,uint32(ab-56))
bV=base.I32_extend16_s(g5)
if bV<0{goto aW
}
g7=bV>>5
aX:if bU!=g7{h=bT
goto f
}
pb= *_i32(a,uint32(ab-48))
if bV&2!=0{goto aY
}
g8=pb
aZ:pc=Fn35533(m,bS+-64,g8,bU)
a=m.M
if pc==0{h=bT
goto f
}
a0:g9= -64
bW=1
ha=g3-bW
if bW<ha{bR=bR+g9
aa=aa+g9
g3=ha
goto aS
}
h=bW
f:hb=h
a1:if hb==0{goto a
}
hc= *_i32(a,uint32(b)+44)
hd= *_i32(a,uint32(c)+44)
bX= *_i32(a,uint32(b)+48)
he=1
if hc==hd{i=he
goto g
}
if bX<=0{i=he
goto g
}
bY=bX<<6
bZ=hc
ac=hd
hf=bX+1
a2:b0=bZ+bY
hg=int32(*_u16(a,uint32(b0-60)))
if hg&1!=0{goto a3
}
b1=0
ad=ac+bY
hh=int32(*_u16(a,uint32(ad-60)))
if hh&1!=0{i=b1
goto g
}
pe= *_i32(a,uint32(b0-56))
hi=base.I32_extend16_s(hg)
if hi<0{goto a4
}
b2=hi>>5
a5:pf= *_i32(a,uint32(ad-56))
b3=base.I32_extend16_s(hh)
if b3<0{goto a6
}
hj=b3>>5
a7:if b2!=hj{i=b1
goto g
}
pg= *_i32(a,uint32(ad-48))
if b3&2!=0{goto a8
}
hk=pg
a9:ph=Fn35533(m,b0+-64,hk,b2)
a=m.M
if ph==0{i=b1
goto g
}
ba:hl= -64
b4=1
hm=hf-b4
if b4<hm{bZ=bZ+hl
ac=ac+hl
hf=hm
goto a2
}
i=b4
g:hn=i
bb:if hn==0{goto a
}
ho= *_i32(a,uint32(b)+52)
hp= *_i32(a,uint32(c)+52)
b5= *_i32(a,uint32(b)+56)
hq=1
if ho==hp{j=hq
goto h
}
if b5<=0{j=hq
goto h
}
b6=b5<<6
b7=ho
ae=hp
hr=b5+1
bc:b8=b7+b6
hs=int32(*_u16(a,uint32(b8-60)))
if hs&1!=0{goto bd
}
b9=0
af=ae+b6
ht=int32(*_u16(a,uint32(af-60)))
if ht&1!=0{j=b9
goto h
}
pj= *_i32(a,uint32(b8-56))
hu=base.I32_extend16_s(hs)
if hu<0{goto be
}
ca=hu>>5
bf:pk= *_i32(a,uint32(af-56))
cb=base.I32_extend16_s(ht)
if cb<0{goto bg
}
hv=cb>>5
bh:if ca!=hv{j=b9
goto h
}
pl= *_i32(a,uint32(af-48))
if cb&2!=0{goto bi
}
hw=pl
bj:pm=Fn35533(m,b8+-64,hw,ca)
a=m.M
if pm==0{j=b9
goto h
}
bk:hx= -64
cc=1
hy=hr-cc
if cc<hy{b7=b7+hx
ae=ae+hx
hr=hy
goto bc
}
j=cc
h:hz=j
bl:if hz==0{goto a
}
hA= *_i32(a,uint32(b)+60)
hB= *_i32(a,uint32(c)+60)
cd= *_i32(a,uint32(b)+64)
hC=1
if hA==hB{k=hC
goto i
}
if cd<=0{k=hC
goto i
}
ce=cd<<6
cf=hA
ag=hB
hD=cd+1
bm:cg=cf+ce
hE=int32(*_u16(a,uint32(cg-60)))
if hE&1!=0{goto bn
}
ch=0
ah=ag+ce
hF=int32(*_u16(a,uint32(ah-60)))
if hF&1!=0{k=ch
goto i
}
po= *_i32(a,uint32(cg-56))
hG=base.I32_extend16_s(hE)
if hG<0{goto bo
}
ci=hG>>5
bp:pp= *_i32(a,uint32(ah-56))
cj=base.I32_extend16_s(hF)
if cj<0{goto bq
}
hH=cj>>5
br:if ci!=hH{k=ch
goto i
}
pq= *_i32(a,uint32(ah-48))
if cj&2!=0{goto bs
}
hI=pq
bt:pr=Fn35533(m,cg+-64,hI,ci)
a=m.M
if pr==0{k=ch
goto i
}
bu:hJ= -64
ck=1
hK=hD-ck
if ck<hK{cf=cf+hJ
ag=ag+hJ
hD=hK
goto bm
}
k=ck
i:hL=k
bv:if hL==0{goto a
}
hM= *_i32(a,uint32(b)+68)
hN= *_i32(a,uint32(c)+68)
cl= *_i32(a,uint32(b)+72)
hO=1
if hM==hN{l=hO
goto j
}
if cl<=0{l=hO
goto j
}
cm=cl<<6
cn=hM
ai=hN
hP=cl+1
bw:co=cn+cm
hQ=int32(*_u16(a,uint32(co-60)))
if hQ&1!=0{goto bx
}
cp=0
aj=ai+cm
hR=int32(*_u16(a,uint32(aj-60)))
if hR&1!=0{l=cp
goto j
}
pt= *_i32(a,uint32(co-56))
hS=base.I32_extend16_s(hQ)
if hS<0{goto by
}
cq=hS>>5
bz:pu= *_i32(a,uint32(aj-56))
cr=base.I32_extend16_s(hR)
if cr<0{goto bA
}
hT=cr>>5
bB:if cq!=hT{l=cp
goto j
}
pv= *_i32(a,uint32(aj-48))
if cr&2!=0{goto bC
}
hU=pv
bD:pw=Fn35533(m,co+-64,hU,cq)
a=m.M
if pw==0{l=cp
goto j
}
bE:hV= -64
cs=1
hW=hP-cs
if cs<hW{cn=cn+hV
ai=ai+hV
hP=hW
goto bw
}
l=cs
j:hX=l
bF:if hX==0{goto a
}
hY= *_i32(a,uint32(b)+76)
hZ= *_i32(a,uint32(c)+76)
ct= *_i32(a,uint32(b)+80)
h0=1
if hY==hZ{n=h0
goto k
}
if ct<=0{n=h0
goto k
}
cu=ct<<6
cv=hY
ak=hZ
h1=ct+1
bG:cw=cv+cu
h2=int32(*_u16(a,uint32(cw-60)))
if h2&1!=0{goto bH
}
cx=0
al=ak+cu
h3=int32(*_u16(a,uint32(al-60)))
if h3&1!=0{n=cx
goto k
}
py= *_i32(a,uint32(cw-56))
h4=base.I32_extend16_s(h2)
if h4<0{goto bI
}
cy=h4>>5
bJ:pz= *_i32(a,uint32(al-56))
cz=base.I32_extend16_s(h3)
if cz<0{goto bK
}
h5=cz>>5
bL:if cy!=h5{n=cx
goto k
}
pA= *_i32(a,uint32(al-48))
if cz&2!=0{goto bM
}
h6=pA
bN:pB=Fn35533(m,cw+-64,h6,cy)
a=m.M
if pB==0{n=cx
goto k
}
bO:h7= -64
cA=1
h8=h1-cA
if cA<h8{cv=cv+h7
ak=ak+h7
h1=h8
goto bG
}
n=cA
k:h9=n
bP:if h9==0{goto a
}
ia= *_i32(a,uint32(b)+84)
ib= *_i32(a,uint32(c)+84)
cB= *_i32(a,uint32(b)+88)
ic=1
if ia==ib{o=ic
goto l
}
if cB<=0{o=ic
goto l
}
cC=cB<<6
cD=ia
am=ib
id=cB+1
bQ:cE=cD+cC
ie=int32(*_u16(a,uint32(cE-60)))
if ie&1!=0{goto bR
}
cF=0
an=am+cC
ig=int32(*_u16(a,uint32(an-60)))
if ig&1!=0{o=cF
goto l
}
pD= *_i32(a,uint32(cE-56))
ih=base.I32_extend16_s(ie)
if ih<0{goto bS
}
cG=ih>>5
bT:pE= *_i32(a,uint32(an-56))
cH=base.I32_extend16_s(ig)
if cH<0{goto bU
}
ii=cH>>5
bV:if cG!=ii{o=cF
goto l
}
pF= *_i32(a,uint32(an-48))
if cH&2!=0{goto bW
}
ij=pF
bX:pG=Fn35533(m,cE+-64,ij,cG)
a=m.M
if pG==0{o=cF
goto l
}
bY:ik= -64
cI=1
il=id-cI
if cI<il{cD=cD+ik
am=am+ik
id=il
goto bQ
}
o=cI
l:im=o
bZ:if im==0{goto a
}
in= *_i32(a,uint32(b)+92)
io= *_i32(a,uint32(c)+92)
cJ= *_i32(a,uint32(b)+96)
ip=1
if in==io{p=ip
goto m
}
if cJ<=0{p=ip
goto m
}
cK=cJ<<6
cL=in
ao=io
iq=cJ+1
b0:cM=cL+cK
ir=int32(*_u16(a,uint32(cM-60)))
if ir&1!=0{goto b1
}
cN=0
ap=ao+cK
is=int32(*_u16(a,uint32(ap-60)))
if is&1!=0{p=cN
goto m
}
pI= *_i32(a,uint32(cM-56))
it=base.I32_extend16_s(ir)
if it<0{goto b2
}
cO=it>>5
b3:pJ= *_i32(a,uint32(ap-56))
cP=base.I32_extend16_s(is)
if cP<0{goto b4
}
iu=cP>>5
b5:if cO!=iu{p=cN
goto m
}
pK= *_i32(a,uint32(ap-48))
if cP&2!=0{goto b6
}
iv=pK
b7:pL=Fn35533(m,cM+-64,iv,cO)
a=m.M
if pL==0{p=cN
goto m
}
b8:iw= -64
cQ=1
ix=iq-cQ
if cQ<ix{cL=cL+iw
ao=ao+iw
iq=ix
goto b0
}
p=cQ
m:iy=p
b9:if iy==0{goto a
}
iz= *_i32(a,uint32(b)+100)
iA= *_i32(a,uint32(c)+100)
cR= *_i32(a,uint32(b)+104)
iB=1
if iz==iA{q=iB
goto n
}
if cR<=0{q=iB
goto n
}
cS=cR<<6
cT=iz
aq=iA
iC=cR+1
ca:cU=cT+cS
iD=int32(*_u16(a,uint32(cU-60)))
if iD&1!=0{goto cb
}
cV=0
ar=aq+cS
iE=int32(*_u16(a,uint32(ar-60)))
if iE&1!=0{q=cV
goto n
}
pN= *_i32(a,uint32(cU-56))
iF=base.I32_extend16_s(iD)
if iF<0{goto cc
}
cW=iF>>5
cd:pO= *_i32(a,uint32(ar-56))
cX=base.I32_extend16_s(iE)
if cX<0{goto ce
}
iG=cX>>5
cf:if cW!=iG{q=cV
goto n
}
pP= *_i32(a,uint32(ar-48))
if cX&2!=0{goto cg
}
iH=pP
ch:pQ=Fn35533(m,cU+-64,iH,cW)
a=m.M
if pQ==0{q=cV
goto n
}
ci:iI= -64
cY=1
iJ=iC-cY
if cY<iJ{cT=cT+iI
aq=aq+iI
iC=iJ
goto ca
}
q=cY
n:iK=q
cj:if iK==0{goto a
}
iL= *_i32(a,uint32(b)+108)
iM= *_i32(a,uint32(c)+108)
cZ= *_i32(a,uint32(b)+112)
iN=1
if iL==iM{r=iN
goto o
}
if cZ<=0{r=iN
goto o
}
c0=cZ<<6
c1=iL
as=iM
iO=cZ+1
ck:c2=c1+c0
iP=int32(*_u16(a,uint32(c2-60)))
if iP&1!=0{goto cl
}
c3=0
at=as+c0
iQ=int32(*_u16(a,uint32(at-60)))
if iQ&1!=0{r=c3
goto o
}
pS= *_i32(a,uint32(c2-56))
iR=base.I32_extend16_s(iP)
if iR<0{goto cm
}
c4=iR>>5
cn:pT= *_i32(a,uint32(at-56))
c5=base.I32_extend16_s(iQ)
if c5<0{goto co
}
iS=c5>>5
cp:if c4!=iS{r=c3
goto o
}
pU= *_i32(a,uint32(at-48))
if c5&2!=0{goto cq
}
iT=pU
cr:pV=Fn35533(m,c2+-64,iT,c4)
a=m.M
if pV==0{r=c3
goto o
}
cs:iU= -64
c6=1
iV=iO-c6
if c6<iV{c1=c1+iU
as=as+iU
iO=iV
goto ck
}
r=c6
o:iW=r
ct:if iW==0{goto a
}
iX= *_i32(a,uint32(b)+116)
iY= *_i32(a,uint32(c)+116)
c7= *_i32(a,uint32(b)+120)
iZ=1
if iX==iY{s=iZ
goto p
}
if c7<=0{s=iZ
goto p
}
c8=c7<<6
c9=iX
au=iY
i0=c7+1
cu:da=c9+c8
i1=int32(*_u16(a,uint32(da-60)))
if i1&1!=0{goto cv
}
db=0
av=au+c8
i2=int32(*_u16(a,uint32(av-60)))
if i2&1!=0{s=db
goto p
}
pX= *_i32(a,uint32(da-56))
i3=base.I32_extend16_s(i1)
if i3<0{goto cw
}
dc=i3>>5
cx:pY= *_i32(a,uint32(av-56))
dd=base.I32_extend16_s(i2)
if dd<0{goto cy
}
i4=dd>>5
cz:if dc!=i4{s=db
goto p
}
pZ= *_i32(a,uint32(av-48))
if dd&2!=0{goto cA
}
i5=pZ
cB:p0=Fn35533(m,da+-64,i5,dc)
a=m.M
if p0==0{s=db
goto p
}
cC:i6= -64
de=1
i7=i0-de
if de<i7{c9=c9+i6
au=au+i6
i0=i7
goto cu
}
s=de
p:i8=s
cD:if i8==0{goto a
}
i9= *_i32(a,uint32(b)+124)
ja= *_i32(a,uint32(c)+124)
df= *_i32(a,uint32(b)+128)
jb=1
if i9==ja{t=jb
goto q
}
if df<=0{t=jb
goto q
}
dg=df<<6
dh=i9
aw=ja
jc=df+1
cE:di=dh+dg
jd=int32(*_u16(a,uint32(di-60)))
if jd&1!=0{goto cF
}
dj=0
ax=aw+dg
je=int32(*_u16(a,uint32(ax-60)))
if je&1!=0{t=dj
goto q
}
p2= *_i32(a,uint32(di-56))
jf=base.I32_extend16_s(jd)
if jf<0{goto cG
}
dk=jf>>5
cH:p3= *_i32(a,uint32(ax-56))
dl=base.I32_extend16_s(je)
if dl<0{goto cI
}
jg=dl>>5
cJ:if dk!=jg{t=dj
goto q
}
p4= *_i32(a,uint32(ax-48))
if dl&2!=0{goto cK
}
jh=p4
cL:p5=Fn35533(m,di+-64,jh,dk)
a=m.M
if p5==0{t=dj
goto q
}
cM:ji= -64
dm=1
jj=jc-dm
if dm<jj{dh=dh+ji
aw=aw+ji
jc=jj
goto cE
}
t=dm
q:jk=t
cN:if jk==0{goto a
}
jl= *_i32(a,uint32(b)+132)
jm= *_i32(a,uint32(c)+132)
dn= *_i32(a,uint32(b)+136)
jn=1
if jl==jm{u=jn
goto r
}
if dn<=0{u=jn
goto r
}
do=dn<<6
dp=jl
ay=jm
jo=dn+1
cO:dq=dp+do
jp=int32(*_u16(a,uint32(dq-60)))
if jp&1!=0{goto cP
}
dr=0
az=ay+do
jq=int32(*_u16(a,uint32(az-60)))
if jq&1!=0{u=dr
goto r
}
p7= *_i32(a,uint32(dq-56))
jr=base.I32_extend16_s(jp)
if jr<0{goto cQ
}
ds=jr>>5
cR:p8= *_i32(a,uint32(az-56))
dt=base.I32_extend16_s(jq)
if dt<0{goto cS
}
js=dt>>5
cT:if ds!=js{u=dr
goto r
}
p9= *_i32(a,uint32(az-48))
if dt&2!=0{goto cU
}
jt=p9
cV:qa=Fn35533(m,dq+-64,jt,ds)
a=m.M
if qa==0{u=dr
goto r
}
cW:ju= -64
du=1
jv=jo-du
if du<jv{dp=dp+ju
ay=ay+ju
jo=jv
goto cO
}
u=du
r:jw=u
cX:if jw==0{goto a
}
jx= *_i32(a,uint32(b)+140)
jy= *_i32(a,uint32(c)+140)
dv= *_i32(a,uint32(b)+144)
jz=1
if jx==jy{v=jz
goto s
}
if dv<=0{v=jz
goto s
}
dw=dv<<6
dx=jx
aA=jy
jA=dv+1
cY:dy=dx+dw
jB=int32(*_u16(a,uint32(dy-60)))
if jB&1!=0{goto cZ
}
dz=0
aB=aA+dw
jC=int32(*_u16(a,uint32(aB-60)))
if jC&1!=0{v=dz
goto s
}
qc= *_i32(a,uint32(dy-56))
jD=base.I32_extend16_s(jB)
if jD<0{goto c0
}
dA=jD>>5
c1:qd= *_i32(a,uint32(aB-56))
dB=base.I32_extend16_s(jC)
if dB<0{goto c2
}
jE=dB>>5
c3:if dA!=jE{v=dz
goto s
}
qe= *_i32(a,uint32(aB-48))
if dB&2!=0{goto c4
}
jF=qe
c5:qf=Fn35533(m,dy+-64,jF,dA)
a=m.M
if qf==0{v=dz
goto s
}
c6:jG= -64
dC=1
jH=jA-dC
if dC<jH{dx=dx+jG
aA=aA+jG
jA=jH
goto cY
}
v=dC
s:jI=v
c7:if jI==0{goto a
}
jJ= *_i32(a,uint32(b)+148)
jK= *_i32(a,uint32(c)+148)
dD= *_i32(a,uint32(b)+152)
jL=1
if jJ==jK{w=jL
goto t
}
if dD<=0{w=jL
goto t
}
dE=dD<<6
dF=jJ
aC=jK
jM=dD+1
c8:dG=dF+dE
jN=int32(*_u16(a,uint32(dG-60)))
if jN&1!=0{goto c9
}
dH=0
aD=aC+dE
jO=int32(*_u16(a,uint32(aD-60)))
if jO&1!=0{w=dH
goto t
}
qh= *_i32(a,uint32(dG-56))
jP=base.I32_extend16_s(jN)
if jP<0{goto da
}
dI=jP>>5
db:qi= *_i32(a,uint32(aD-56))
dJ=base.I32_extend16_s(jO)
if dJ<0{goto dc
}
jQ=dJ>>5
dd:if dI!=jQ{w=dH
goto t
}
qj= *_i32(a,uint32(aD-48))
if dJ&2!=0{goto de
}
jR=qj
df:qk=Fn35533(m,dG+-64,jR,dI)
a=m.M
if qk==0{w=dH
goto t
}
dg:jS= -64
dK=1
jT=jM-dK
if dK<jT{dF=dF+jS
aC=aC+jS
jM=jT
goto c8
}
w=dK
t:jU=w
dh:if jU==0{goto a
}
jV= *_i32(a,uint32(b)+156)
jW= *_i32(a,uint32(c)+156)
dL= *_i32(a,uint32(b)+160)
jX=1
if jV==jW{x=jX
goto u
}
if dL<=0{x=jX
goto u
}
dM=dL<<6
dN=jV
aE=jW
jY=dL+1
di:dO=dN+dM
jZ=int32(*_u16(a,uint32(dO-60)))
if jZ&1!=0{goto dj
}
dP=0
aF=aE+dM
j0=int32(*_u16(a,uint32(aF-60)))
if j0&1!=0{x=dP
goto u
}
qm= *_i32(a,uint32(dO-56))
j1=base.I32_extend16_s(jZ)
if j1<0{goto dk
}
dQ=j1>>5
dl:qn= *_i32(a,uint32(aF-56))
dR=base.I32_extend16_s(j0)
if dR<0{goto dm
}
j2=dR>>5
dn:if dQ!=j2{x=dP
goto u
}
qo= *_i32(a,uint32(aF-48))
if dR&2!=0{goto do
}
j3=qo
dp:qp=Fn35533(m,dO+-64,j3,dQ)
a=m.M
if qp==0{x=dP
goto u
}
dq:j4= -64
dS=1
j5=jY-dS
if dS<j5{dN=dN+j4
aE=aE+j4
jY=j5
goto di
}
x=dS
u:j6=x
dr:if j6==0{goto a
}
j7=164
dT=b+j7
aG=c+j7
j8=0
j9=int32(*_u16(a,uint32(dT)+4))
if j9&1!=0{goto ds
}
ka=int32(*_u16(a,uint32(aG)+4))
if ka&1!=0{aH=j8
goto N
}
qr= *_i32(a,uint32(dT)+8)
kb=base.I32_extend16_s(j9)
if kb<0{goto dt
}
dU=kb>>5
du:qs= *_i32(a,uint32(aG)+8)
dV=base.I32_extend16_s(ka)
if dV<0{goto dv
}
kc=dV>>5
dw:if dU!=kc{aH=j8
goto N
}
qt= *_i32(a,uint32(aG)+16)
if dV&2!=0{goto dx
}
kd=qt
dy:qu=Fn35533(m,dT,kd,dU)
a=m.M
aH=base.B2i32(qu!=0)
N:if aH&1==0{goto a
}
ke= *_i32(a,uint32(b)+228)
kf= *_i32(a,uint32(c)+228)
dW= *_i32(a,uint32(b)+232)
kg=1
if ke==kf{y=kg
goto v
}
if dW<=0{y=kg
goto v
}
dX=dW<<6
dY=ke
aI=kf
kh=dW+1
dz:dZ=dY+dX
ki=int32(*_u16(a,uint32(dZ-60)))
if ki&1!=0{goto dA
}
d0=0
aJ=aI+dX
kj=int32(*_u16(a,uint32(aJ-60)))
if kj&1!=0{y=d0
goto v
}
qw= *_i32(a,uint32(dZ-56))
kk=base.I32_extend16_s(ki)
if kk<0{goto dB
}
d1=kk>>5
dC:qx= *_i32(a,uint32(aJ-56))
d2=base.I32_extend16_s(kj)
if d2<0{goto dD
}
kl=d2>>5
dE:if d1!=kl{y=d0
goto v
}
qy= *_i32(a,uint32(aJ-48))
if d2&2!=0{goto dF
}
km=qy
dG:qz=Fn35533(m,dZ+-64,km,d1)
a=m.M
if qz==0{y=d0
goto v
}
dH:kn= -64
d3=1
ko=kh-d3
if d3<ko{dY=dY+kn
aI=aI+kn
kh=ko
goto dz
}
y=d3
v:kp=y
dI:if kp==0{goto a
}
kq= *_i32(a,uint32(b)+236)
kr= *_i32(a,uint32(c)+236)
d4= *_i32(a,uint32(b)+240)
ks=1
if kq==kr{z=ks
goto w
}
if d4<=0{z=ks
goto w
}
d5=d4<<6
d6=kq
aK=kr
kt=d4+1
dJ:d7=d6+d5
ku=int32(*_u16(a,uint32(d7-60)))
if ku&1!=0{goto dK
}
d8=0
aL=aK+d5
kv=int32(*_u16(a,uint32(aL-60)))
if kv&1!=0{z=d8
goto w
}
qB= *_i32(a,uint32(d7-56))
kw=base.I32_extend16_s(ku)
if kw<0{goto dL
}
d9=kw>>5
dM:qC= *_i32(a,uint32(aL-56))
ea=base.I32_extend16_s(kv)
if ea<0{goto dN
}
kx=ea>>5
dO:if d9!=kx{z=d8
goto w
}
qD= *_i32(a,uint32(aL-48))
if ea&2!=0{goto dP
}
ky=qD
dQ:qE=Fn35533(m,d7+-64,ky,d9)
a=m.M
if qE==0{z=d8
goto w
}
dR:kz= -64
eb=1
kA=kt-eb
if eb<kA{d6=d6+kz
aK=aK+kz
kt=kA
goto dJ
}
z=eb
w:kB=z
dS:if kB==0{goto a
}
kC= *_i32(a,uint32(b)+244)
kD= *_i32(a,uint32(c)+244)
ec= *_i32(a,uint32(b)+248)
kE=1
if kC==kD{A=kE
goto x
}
if ec<=0{A=kE
goto x
}
ed=ec<<6
ee=kC
aM=kD
kF=ec+1
dT:ef=ee+ed
kG=int32(*_u16(a,uint32(ef-60)))
if kG&1!=0{goto dU
}
eg=0
aN=aM+ed
kH=int32(*_u16(a,uint32(aN-60)))
if kH&1!=0{A=eg
goto x
}
qG= *_i32(a,uint32(ef-56))
kI=base.I32_extend16_s(kG)
if kI<0{goto dV
}
eh=kI>>5
dW:qH= *_i32(a,uint32(aN-56))
ei=base.I32_extend16_s(kH)
if ei<0{goto dX
}
kJ=ei>>5
dY:if eh!=kJ{A=eg
goto x
}
qI= *_i32(a,uint32(aN-48))
if ei&2!=0{goto dZ
}
kK=qI
d0:qJ=Fn35533(m,ef+-64,kK,eh)
a=m.M
if qJ==0{A=eg
goto x
}
d1:kL= -64
ej=1
kM=kF-ej
if ej<kM{ee=ee+kL
aM=aM+kL
kF=kM
goto dT
}
A=ej
x:kN=A
d2:if kN==0{goto a
}
kO= *_i32(a,uint32(b)+252)
kP= *_i32(a,uint32(c)+252)
ek= *_i32(a,uint32(b)+256)
kQ=1
if kO==kP{B=kQ
goto y
}
if ek<=0{B=kQ
goto y
}
el=ek<<6
em=kO
aO=kP
kR=ek+1
d3:en=em+el
kS=int32(*_u16(a,uint32(en-60)))
if kS&1!=0{goto d4
}
eo=0
aP=aO+el
kT=int32(*_u16(a,uint32(aP-60)))
if kT&1!=0{B=eo
goto y
}
qL= *_i32(a,uint32(en-56))
kU=base.I32_extend16_s(kS)
if kU<0{goto d5
}
ep=kU>>5
d6:qM= *_i32(a,uint32(aP-56))
eq=base.I32_extend16_s(kT)
if eq<0{goto d7
}
kV=eq>>5
d8:if ep!=kV{B=eo
goto y
}
qN= *_i32(a,uint32(aP-48))
if eq&2!=0{goto d9
}
kW=qN
ea:qO=Fn35533(m,en+-64,kW,ep)
a=m.M
if qO==0{B=eo
goto y
}
eb:kX= -64
er=1
kY=kR-er
if er<kY{em=em+kX
aO=aO+kX
kR=kY
goto d3
}
B=er
y:kZ=B
ec:if kZ==0{goto a
}
k0= *_i32(a,uint32(b)+260)
k1= *_i32(a,uint32(c)+260)
es= *_i32(a,uint32(b)+264)
k2=1
if k0==k1{C=k2
goto z
}
if es<=0{C=k2
goto z
}
et=es<<6
eu=k0
aQ=k1
k3=es+1
ed:ev=eu+et
k4=int32(*_u16(a,uint32(ev-60)))
if k4&1!=0{goto ee
}
ew=0
aR=aQ+et
k5=int32(*_u16(a,uint32(aR-60)))
if k5&1!=0{C=ew
goto z
}
qQ= *_i32(a,uint32(ev-56))
k6=base.I32_extend16_s(k4)
if k6<0{goto ef
}
ex=k6>>5
eg:qR= *_i32(a,uint32(aR-56))
ey=base.I32_extend16_s(k5)
if ey<0{goto eh
}
k7=ey>>5
ei:if ex!=k7{C=ew
goto z
}
qS= *_i32(a,uint32(aR-48))
if ey&2!=0{goto ej
}
k8=qS
ek:qT=Fn35533(m,ev+-64,k8,ex)
a=m.M
if qT==0{C=ew
goto z
}
el:k9= -64
ez=1
la=k3-ez
if ez<la{eu=eu+k9
aQ=aQ+k9
k3=la
goto ed
}
C=ez
z:lb=C
em:if lb==0{goto a
}
lc= *_i32(a,uint32(b)+268)
ld= *_i32(a,uint32(c)+268)
eA= *_i32(a,uint32(b)+272)
le=1
if lc==ld{D=le
goto A
}
if eA<=0{D=le
goto A
}
eB=eA<<6
eC=lc
aS=ld
lf=eA+1
en:eD=eC+eB
lg=int32(*_u16(a,uint32(eD-60)))
if lg&1!=0{goto eo
}
eE=0
aT=aS+eB
lh=int32(*_u16(a,uint32(aT-60)))
if lh&1!=0{D=eE
goto A
}
qV= *_i32(a,uint32(eD-56))
li=base.I32_extend16_s(lg)
if li<0{goto ep
}
eF=li>>5
eq:qW= *_i32(a,uint32(aT-56))
eG=base.I32_extend16_s(lh)
if eG<0{goto er
}
lj=eG>>5
es:if eF!=lj{D=eE
goto A
}
qX= *_i32(a,uint32(aT-48))
if eG&2!=0{goto et
}
lk=qX
eu:qY=Fn35533(m,eD+-64,lk,eF)
a=m.M
if qY==0{D=eE
goto A
}
ev:ll= -64
eH=1
lm=lf-eH
if eH<lm{eC=eC+ll
aS=aS+ll
lf=lm
goto en
}
D=eH
A:ln=D
ew:if ln==0{goto a
}
lo= *_i32(a,uint32(b)+276)
lp= *_i32(a,uint32(c)+276)
eI= *_i32(a,uint32(b)+280)
lq=1
if lo==lp{E=lq
goto B
}
if eI<=0{E=lq
goto B
}
eJ=eI<<6
eK=lo
aU=lp
lr=eI+1
ex:eL=eK+eJ
ls=int32(*_u16(a,uint32(eL-60)))
if ls&1!=0{goto ey
}
eM=0
aV=aU+eJ
lt=int32(*_u16(a,uint32(aV-60)))
if lt&1!=0{E=eM
goto B
}
q0= *_i32(a,uint32(eL-56))
lu=base.I32_extend16_s(ls)
if lu<0{goto ez
}
eN=lu>>5
eA:q1= *_i32(a,uint32(aV-56))
eO=base.I32_extend16_s(lt)
if eO<0{goto eB
}
lv=eO>>5
eC:if eN!=lv{E=eM
goto B
}
q2= *_i32(a,uint32(aV-48))
if eO&2!=0{goto eD
}
lw=q2
eE:q3=Fn35533(m,eL+-64,lw,eN)
a=m.M
if q3==0{E=eM
goto B
}
eF:lx= -64
eP=1
ly=lr-eP
if eP<ly{eK=eK+lx
aU=aU+lx
lr=ly
goto ex
}
E=eP
B:lz=E
eG:if lz==0{goto a
}
lA= *_i32(a,uint32(b)+284)
lB= *_i32(a,uint32(c)+284)
eQ= *_i32(a,uint32(b)+288)
lC=1
if lA==lB{F=lC
goto C
}
if eQ<=0{F=lC
goto C
}
eR=eQ<<6
eS=lA
aW=lB
lD=eQ+1
eH:eT=eS+eR
lE=int32(*_u16(a,uint32(eT-60)))
if lE&1!=0{goto eI
}
eU=0
aX=aW+eR
lF=int32(*_u16(a,uint32(aX-60)))
if lF&1!=0{F=eU
goto C
}
q5= *_i32(a,uint32(eT-56))
lG=base.I32_extend16_s(lE)
if lG<0{goto eJ
}
eV=lG>>5
eK:q6= *_i32(a,uint32(aX-56))
eW=base.I32_extend16_s(lF)
if eW<0{goto eL
}
lH=eW>>5
eM:if eV!=lH{F=eU
goto C
}
q7= *_i32(a,uint32(aX-48))
if eW&2!=0{goto eN
}
lI=q7
eO:q8=Fn35533(m,eT+-64,lI,eV)
a=m.M
if q8==0{F=eU
goto C
}
eP:lJ= -64
eX=1
lK=lD-eX
if eX<lK{eS=eS+lJ
aW=aW+lJ
lD=lK
goto eH
}
F=eX
C:lL=F
eQ:if lL==0{goto a
}
lM= *_i32(a,uint32(b)+292)
lN= *_i32(a,uint32(c)+292)
eY= *_i32(a,uint32(b)+296)
lO=1
if lM==lN{G=lO
goto D
}
if eY<=0{G=lO
goto D
}
eZ=eY<<6
e0=lM
aY=lN
lP=eY+1
eR:e1=e0+eZ
lQ=int32(*_u16(a,uint32(e1-60)))
if lQ&1!=0{goto eS
}
e2=0
aZ=aY+eZ
lR=int32(*_u16(a,uint32(aZ-60)))
if lR&1!=0{G=e2
goto D
}
ra= *_i32(a,uint32(e1-56))
lS=base.I32_extend16_s(lQ)
if lS<0{goto eT
}
e3=lS>>5
eU:rb= *_i32(a,uint32(aZ-56))
e4=base.I32_extend16_s(lR)
if e4<0{goto eV
}
lT=e4>>5
eW:if e3!=lT{G=e2
goto D
}
rc= *_i32(a,uint32(aZ-48))
if e4&2!=0{goto eX
}
lU=rc
eY:rd=Fn35533(m,e1+-64,lU,e3)
a=m.M
if rd==0{G=e2
goto D
}
eZ:lV= -64
e5=1
lW=lP-e5
if e5<lW{e0=e0+lV
aY=aY+lV
lP=lW
goto eR
}
G=e5
D:lX=G
e0:if lX==0{goto a
}
lY= *_i32(a,uint32(b)+444)
lZ= *_i32(a,uint32(c)+444)
e6= *_i32(a,uint32(b)+448)
l2=1
if lY==lZ{H=l2
goto E
}
if e6<=0{H=l2
goto E
}
e7=e6<<6
e8=lY
a0=lZ
l3=e6+1
e1:e9=e8+e7
l4=int32(*_u16(a,uint32(e9-60)))
if l4&1!=0{goto e2
}
fa=0
a1=a0+e7
l5=int32(*_u16(a,uint32(a1-60)))
if l5&1!=0{H=fa
goto E
}
rf= *_i32(a,uint32(e9-56))
l6=base.I32_extend16_s(l4)
if l6<0{goto e3
}
fb=l6>>5
e4:rg= *_i32(a,uint32(a1-56))
fc=base.I32_extend16_s(l5)
if fc<0{goto e5
}
l7=fc>>5
e6:if fb!=l7{H=fa
goto E
}
rh= *_i32(a,uint32(a1-48))
if fc&2!=0{goto e7
}
l8=rh
e8:ri=Fn35533(m,e9+-64,l8,fb)
a=m.M
if ri==0{H=fa
goto E
}
e9:l9= -64
fd=1
ma=l3-fd
if fd<ma{e8=e8+l9
a0=a0+l9
l3=ma
goto e1
}
H=fd
E:mb=H
fa:if mb==0{goto a
}
mc= *_i32(a,uint32(b)+452)
md= *_i32(a,uint32(c)+452)
fe= *_i32(a,uint32(b)+456)
me=1
if mc==md{I=me
goto F
}
if fe<=0{I=me
goto F
}
ff=fe<<6
fg=mc
a2=md
mf=fe+1
fb:fh=fg+ff
mg=int32(*_u16(a,uint32(fh-60)))
if mg&1!=0{goto fc
}
fi=0
a3=a2+ff
mh=int32(*_u16(a,uint32(a3-60)))
if mh&1!=0{I=fi
goto F
}
rk= *_i32(a,uint32(fh-56))
mi=base.I32_extend16_s(mg)
if mi<0{goto fd
}
fj=mi>>5
fe:rl= *_i32(a,uint32(a3-56))
fk=base.I32_extend16_s(mh)
if fk<0{goto ff
}
mj=fk>>5
fg:if fj!=mj{I=fi
goto F
}
rm= *_i32(a,uint32(a3-48))
if fk&2!=0{goto fh
}
mk=rm
fi:rn=Fn35533(m,fh+-64,mk,fj)
a=m.M
if rn==0{I=fi
goto F
}
fj:ml= -64
fl=1
mm=mf-fl
if fl<mm{fg=fg+ml
a2=a2+ml
mf=mm
goto fb
}
I=fl
F:mn=I
fk:if mn==0{goto a
}
mo= *_i32(a,uint32(b)+460)
mp= *_i32(a,uint32(c)+460)
fm= *_i32(a,uint32(b)+464)
mq=1
if mo==mp{J=mq
goto G
}
if fm<=0{J=mq
goto G
}
fn=fm<<6
fo=mo
a4=mp
mr=fm+1
fl:fp=fo+fn
ms=int32(*_u16(a,uint32(fp-60)))
if ms&1!=0{goto fm
}
fq=0
a5=a4+fn
mt=int32(*_u16(a,uint32(a5-60)))
if mt&1!=0{J=fq
goto G
}
rp= *_i32(a,uint32(fp-56))
mu=base.I32_extend16_s(ms)
if mu<0{goto fn
}
fr=mu>>5
fo:rq= *_i32(a,uint32(a5-56))
fs=base.I32_extend16_s(mt)
if fs<0{goto fp
}
mv=fs>>5
fq:if fr!=mv{J=fq
goto G
}
rr= *_i32(a,uint32(a5-48))
if fs&2!=0{goto fr
}
mw=rr
fs:rs=Fn35533(m,fp+-64,mw,fr)
a=m.M
if rs==0{J=fq
goto G
}
ft:mx= -64
ft=1
my=mr-ft
if ft<my{fo=fo+mx
a4=a4+mx
mr=my
goto fl
}
J=ft
G:mz=J
fu:if mz==0{goto a
}
mA= *_i32(a,uint32(b)+468)
mB= *_i32(a,uint32(c)+468)
fu= *_i32(a,uint32(b)+472)
mC=1
if mA==mB{K=mC
goto H
}
if fu<=0{K=mC
goto H
}
fv=fu<<6
fw=mA
a6=mB
mD=fu+1
fv:fx=fw+fv
mE=int32(*_u16(a,uint32(fx-60)))
if mE&1!=0{goto fw
}
fy=0
a7=a6+fv
mF=int32(*_u16(a,uint32(a7-60)))
if mF&1!=0{K=fy
goto H
}
ru= *_i32(a,uint32(fx-56))
mG=base.I32_extend16_s(mE)
if mG<0{goto fx
}
fz=mG>>5
fy:rv= *_i32(a,uint32(a7-56))
fA=base.I32_extend16_s(mF)
if fA<0{goto fz
}
mH=fA>>5
fA:if fz!=mH{K=fy
goto H
}
rw= *_i32(a,uint32(a7-48))
if fA&2!=0{goto fB
}
mI=rw
fC:rx=Fn35533(m,fx+-64,mI,fz)
a=m.M
if rx==0{K=fy
goto H
}
fD:mJ= -64
fB=1
mK=mD-fB
if fB<mK{fw=fw+mJ
a6=a6+mJ
mD=mK
goto fv
}
K=fB
H:mL=K
fE:if mL==0{goto a
}
mM= *_i32(a,uint32(b)+476)
mN= *_i32(a,uint32(c)+476)
fC= *_i32(a,uint32(b)+480)
mO=1
if mM==mN{L=mO
goto I
}
if fC<=0{L=mO
goto I
}
fD=fC<<6
fE=mM
a8=mN
mP=fC+1
fF:fF=fE+fD
mQ=int32(*_u16(a,uint32(fF-60)))
if mQ&1!=0{goto fG
}
fG=0
a9=a8+fD
mR=int32(*_u16(a,uint32(a9-60)))
if mR&1!=0{L=fG
goto I
}
rz= *_i32(a,uint32(fF-56))
mS=base.I32_extend16_s(mQ)
if mS<0{goto fH
}
fH=mS>>5
fI:rA= *_i32(a,uint32(a9-56))
fI=base.I32_extend16_s(mR)
if fI<0{goto fJ
}
mT=fI>>5
fK:if fH!=mT{L=fG
goto I
}
rB= *_i32(a,uint32(a9-48))
if fI&2!=0{goto fL
}
mU=rB
fM:rC=Fn35533(m,fF+-64,mU,fH)
a=m.M
if rC==0{L=fG
goto I
}
fN:mV= -64
fJ=1
mW=mP-fJ
if fJ<mW{fE=fE+mV
a8=a8+mV
mP=mW
goto fF
}
L=fJ
I:mX=L
fO:if mX==0{goto a
}
mY= *_i32(a,uint32(b)+484)
mZ= *_i32(a,uint32(c)+484)
fK= *_i32(a,uint32(b)+480)
m0=1
if mY==mZ{N=m0
goto J
}
if fK<=0{N=m0
goto J
}
fL=fK<<6
fM=mY
ba=mZ
m1=fK+1
fP:fN=fM+fL
m2=int32(*_u16(a,uint32(fN-60)))
if m2&1!=0{goto fQ
}
fO=0
bb=ba+fL
m3=int32(*_u16(a,uint32(bb-60)))
if m3&1!=0{N=fO
goto J
}
rE= *_i32(a,uint32(fN-56))
m4=base.I32_extend16_s(m2)
if m4<0{goto fR
}
fP=m4>>5
fS:rF= *_i32(a,uint32(bb-56))
fQ=base.I32_extend16_s(m3)
if fQ<0{goto fT
}
m5=fQ>>5
fU:if fP!=m5{N=fO
goto J
}
rG= *_i32(a,uint32(bb-48))
if fQ&2!=0{goto fV
}
m6=rG
fW:rH=Fn35533(m,fN+-64,m6,fP)
a=m.M
if rH==0{N=fO
goto J
}
fX:m7= -64
fR=1
m8=m1-fR
if fR<m8{fM=fM+m7
ba=ba+m7
m1=m8
goto fP
}
N=fR
J:m9=N
fY:if m9==0{goto a
}
na= *_i32(a,uint32(c)+300)
rI= *_i32(a,uint32(b)+300)
if rI==0{goto fZ
}
if na==0{goto a
}
nj= *_i32(a,uint32(b)+308)
rO= *_i32(a,uint32(c)+308)
if nj!=rO{goto a
}
rP= *_i32(a,uint32(b)+312)
rQ= *_i32(a,uint32(c)+312)
if rP!=rQ{goto a
}
if nj<=0{P=bj
goto M
}
bc=0
fU=1
f0:rR= *_i32(a,uint32(b)+300)
nk= *_i32(a,uint32(rR+bc))
rS= *_i32(a,uint32(c)+300)
nl= *_i32(a,uint32(rS+bc))
fV= *_i32(a,uint32(b)+312)
nm=1
if nk==nl{O=nm
goto K
}
if fV<=0{O=nm
goto K
}
fW=fV<<6
fX=nk
bd=nl
nn=fV+1
f1:fY=fX+fW
no=int32(*_u16(a,uint32(fY-60)))
if no&1!=0{goto f2
}
fZ=0
be=bd+fW
np=int32(*_u16(a,uint32(be-60)))
if np&1!=0{O=fZ
goto K
}
rU= *_i32(a,uint32(fY-56))
nq=base.I32_extend16_s(no)
if nq<0{goto f3
}
f0=nq>>5
f4:rV= *_i32(a,uint32(be-56))
f1=base.I32_extend16_s(np)
if f1<0{goto f5
}
nr=f1>>5
f6:if f0!=nr{O=fZ
goto K
}
rW= *_i32(a,uint32(be-48))
if f1&2!=0{goto f7
}
ns=rW
f8:rX=Fn35533(m,fY+-64,ns,f0)
a=m.M
if rX==0{O=fZ
goto K
}
f9:nt= -64
f2=1
nu=nn-f2
if f2<nu{fX=fX+nt
bd=bd+nt
nn=nu
goto f1
}
O=f2
K:bf=O
ga:if bf==0{P=bf
goto M
}
rY= *_i32(a,uint32(b)+308)
if fU<rY{bc=bc+4
fU=fU+1
goto f0
}
P=bf
M:nv=P
gb:if nv==0{goto gc
}
rZ=int32(*_u8(a,uint32(l0)+352))
r0=int32(*_u8(a,uint32(l1)+352))
if rZ!=r0{Q=0
goto L
}
r7= *_f64(a,uint32(l0)+328)
r8= *_f64(a,uint32(l1)+328)
Q=base.F64_eq(r7,r8)
L:return Q
Q:return 0
R:return 0
S:ny=int32(*_u16(a,uint32(l1)+96))
if ny&1!=0{goto ab
}
return 0
T:bh=nz
goto U
V:f6=nA
goto W
X:f8=l1+98
goto Y
Z:f9=l0+98
goto aa
ac:return 0
ad:return 0
a:nv=0
goto gb
af:oO=int32(*_u16(a,uint32(S+bk-60)))
if oO&1!=0{goto am
}
gp=0
goto an
ag:bo=oP
goto ah
ai:gk=oQ
goto aj
ak:gl=T-58
goto al
ap:oT=int32(*_u16(a,uint32(U+bs-60)))
if oT&1!=0{goto aw
}
gB=0
goto ax
aq:bw=oU
goto ar
as:gx=oV
goto at
au:gy=V-58
goto av
az:oY=int32(*_u16(a,uint32(W+bA-60)))
if oY&1!=0{goto aG
}
gN=0
goto aH
aA:bE=oZ
goto aB
aC:gJ=o0
goto aD
aE:gK=X-58
goto aF
aJ:o3=int32(*_u16(a,uint32(Y+bI-60)))
if o3&1!=0{goto aQ
}
gZ=0
goto aR
aK:bM=o4
goto aL
aM:gV=o5
goto aN
aO:gW=Z-58
goto aP
aT:o8=int32(*_u16(a,uint32(aa+bQ-60)))
if o8&1!=0{goto a0
}
hb=0
goto a1
aU:bU=o9
goto aV
aW:g7=pa
goto aX
aY:g8=ab-58
goto aZ
a3:pd=int32(*_u16(a,uint32(ac+bY-60)))
if pd&1!=0{goto ba
}
hn=0
goto bb
a4:b2=pe
goto a5
a6:hj=pf
goto a7
a8:hk=ad-58
goto a9
bd:pi=int32(*_u16(a,uint32(ae+b6-60)))
if pi&1!=0{goto bk
}
hz=0
goto bl
be:ca=pj
goto bf
bg:hv=pk
goto bh
bi:hw=af-58
goto bj
bn:pn=int32(*_u16(a,uint32(ag+ce-60)))
if pn&1!=0{goto bu
}
hL=0
goto bv
bo:ci=po
goto bp
bq:hH=pp
goto br
bs:hI=ah-58
goto bt
bx:ps=int32(*_u16(a,uint32(ai+cm-60)))
if ps&1!=0{goto bE
}
hX=0
goto bF
by:cq=pt
goto bz
bA:hT=pu
goto bB
bC:hU=aj-58
goto bD
bH:px=int32(*_u16(a,uint32(ak+cu-60)))
if px&1!=0{goto bO
}
h9=0
goto bP
bI:cy=py
goto bJ
bK:h5=pz
goto bL
bM:h6=al-58
goto bN
bR:pC=int32(*_u16(a,uint32(am+cC-60)))
if pC&1!=0{goto bY
}
im=0
goto bZ
bS:cG=pD
goto bT
bU:ii=pE
goto bV
bW:ij=an-58
goto bX
b1:pH=int32(*_u16(a,uint32(ao+cK-60)))
if pH&1!=0{goto b8
}
iy=0
goto b9
b2:cO=pI
goto b3
b4:iu=pJ
goto b5
b6:iv=ap-58
goto b7
cb:pM=int32(*_u16(a,uint32(aq+cS-60)))
if pM&1!=0{goto ci
}
iK=0
goto cj
cc:cW=pN
goto cd
ce:iG=pO
goto cf
cg:iH=ar-58
goto ch
cl:pR=int32(*_u16(a,uint32(as+c0-60)))
if pR&1!=0{goto cs
}
iW=0
goto ct
cm:c4=pS
goto cn
co:iS=pT
goto cp
cq:iT=at-58
goto cr
cv:pW=int32(*_u16(a,uint32(au+c8-60)))
if pW&1!=0{goto cC
}
i8=0
goto cD
cw:dc=pX
goto cx
cy:i4=pY
goto cz
cA:i5=av-58
goto cB
cF:p1=int32(*_u16(a,uint32(aw+dg-60)))
if p1&1!=0{goto cM
}
jk=0
goto cN
cG:dk=p2
goto cH
cI:jg=p3
goto cJ
cK:jh=ax-58
goto cL
cP:p6=int32(*_u16(a,uint32(ay+do-60)))
if p6&1!=0{goto cW
}
jw=0
goto cX
cQ:ds=p7
goto cR
cS:js=p8
goto cT
cU:jt=az-58
goto cV
cZ:qb=int32(*_u16(a,uint32(aA+dw-60)))
if qb&1!=0{goto c6
}
jI=0
goto c7
c0:dA=qc
goto c1
c2:jE=qd
goto c3
c4:jF=aB-58
goto c5
c9:qg=int32(*_u16(a,uint32(aC+dE-60)))
if qg&1!=0{goto dg
}
jU=0
goto dh
da:dI=qh
goto db
dc:jQ=qi
goto dd
de:jR=aD-58
goto df
dj:ql=int32(*_u16(a,uint32(aE+dM-60)))
if ql&1!=0{goto dq
}
j6=0
goto dr
dk:dQ=qm
goto dl
dm:j2=qn
goto dn
do:j3=aF-58
goto dp
ds:qq=int32(*_u16(a,uint32(aG)+4))
aH=qq
goto N
dt:dU=qr
goto du
dv:kc=qs
goto dw
dx:kd=c+170
goto dy
dA:qv=int32(*_u16(a,uint32(aI+dX-60)))
if qv&1!=0{goto dH
}
kp=0
goto dI
dB:d1=qw
goto dC
dD:kl=qx
goto dE
dF:km=aJ-58
goto dG
dK:qA=int32(*_u16(a,uint32(aK+d5-60)))
if qA&1!=0{goto dR
}
kB=0
goto dS
dL:d9=qB
goto dM
dN:kx=qC
goto dO
dP:ky=aL-58
goto dQ
dU:qF=int32(*_u16(a,uint32(aM+ed-60)))
if qF&1!=0{goto d1
}
kN=0
goto d2
dV:eh=qG
goto dW
dX:kJ=qH
goto dY
dZ:kK=aN-58
goto d0
d4:qK=int32(*_u16(a,uint32(aO+el-60)))
if qK&1!=0{goto eb
}
kZ=0
goto ec
d5:ep=qL
goto d6
d7:kV=qM
goto d8
d9:kW=aP-58
goto ea
ee:qP=int32(*_u16(a,uint32(aQ+et-60)))
if qP&1!=0{goto el
}
lb=0
goto em
ef:ex=qQ
goto eg
eh:k7=qR
goto ei
ej:k8=aR-58
goto ek
eo:qU=int32(*_u16(a,uint32(aS+eB-60)))
if qU&1!=0{goto ev
}
ln=0
goto ew
ep:eF=qV
goto eq
er:lj=qW
goto es
et:lk=aT-58
goto eu
ey:qZ=int32(*_u16(a,uint32(aU+eJ-60)))
if qZ&1!=0{goto eF
}
lz=0
goto eG
ez:eN=q0
goto eA
eB:lv=q1
goto eC
eD:lw=aV-58
goto eE
eI:q4=int32(*_u16(a,uint32(aW+eR-60)))
if q4&1!=0{goto eP
}
lL=0
goto eQ
eJ:eV=q5
goto eK
eL:lH=q6
goto eM
eN:lI=aX-58
goto eO
eS:q9=int32(*_u16(a,uint32(aY+eZ-60)))
if q9&1!=0{goto eZ
}
lX=0
goto e0
eT:e3=ra
goto eU
eV:lT=rb
goto eW
eX:lU=aZ-58
goto eY
e2:re=int32(*_u16(a,uint32(a0+e7-60)))
if re&1!=0{goto e9
}
mb=0
goto fa
e3:fb=rf
goto e4
e5:l7=rg
goto e6
e7:l8=a1-58
goto e8
fc:rj=int32(*_u16(a,uint32(a2+ff-60)))
if rj&1!=0{goto fj
}
mn=0
goto fk
fd:fj=rk
goto fe
ff:mj=rl
goto fg
fh:mk=a3-58
goto fi
fm:ro=int32(*_u16(a,uint32(a4+fn-60)))
if ro&1!=0{goto ft
}
mz=0
goto fu
fn:fr=rp
goto fo
fp:mv=rq
goto fq
fr:mw=a5-58
goto fs
fw:rt=int32(*_u16(a,uint32(a6+fv-60)))
if rt&1!=0{goto fD
}
mL=0
goto fE
fx:fz=ru
goto fy
fz:mH=rv
goto fA
fB:mI=a7-58
goto fC
fG:ry=int32(*_u16(a,uint32(a8+fD-60)))
if ry&1!=0{goto fN
}
mX=0
goto fO
fH:fH=rz
goto fI
fJ:mT=rA
goto fK
fL:mU=a9-58
goto fM
fQ:rD=int32(*_u16(a,uint32(ba+fL-60)))
if rD&1!=0{goto fX
}
m9=0
goto fY
fR:fP=rE
goto fS
fT:m5=rF
goto fU
fV:m6=bb-58
goto fW
fZ:if na!=0{goto a
}
nb=316
nc=b+nb
nd=c+nb
ne=9844351
rJ=int32(*_u8(a,uint32(nd)+4))
switch rJ{case 0:fS=ne
goto O
case 1:goto gd
case 2:goto ge
default:}
gf:base.Wasm_trap_unreachable()
for{}
gg:if rN==0{P=bj
goto M
}
goto a
P:rN=Fn37990(m,fS,fT)
a=m.M
goto gg
gh:fT=b+335
goto P
O:rL=int32(*_u8(a,uint32(nc)+4))
switch rL{case 0:fT=ne
goto P
case 1:goto gh
case 2:goto gi
default:goto gf
}
gd:fS=c+335
goto O
ge:rK= *_i32(a,uint32(nd)+28)
nf= *_i32(a,uint32(rK)+4)
if nf!=0{goto gj
}
ng=9844351
gk:fS=ng
goto O
gj:ng=nf
goto gk
gi:rM= *_i32(a,uint32(nc)+28)
nh= *_i32(a,uint32(rM)+4)
if nh!=0{goto gl
}
ni=9844351
gm:fT=ni
goto P
gl:ni=nh
goto gm
f2:rT=int32(*_u16(a,uint32(bd+fW-60)))
if rT&1!=0{goto f9
}
bf=0
goto ga
f3:f0=rU
goto f4
f5:nr=rV
goto f6
f7:ns=be-58
goto f8
gc:return 0
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
