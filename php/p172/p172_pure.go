//go:build !arm64 && !amd64

package p172
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p171"
"unsafe"
)
func Fn278(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,cd,d,ae,ce,G,af,cf,a1,cg,ch,ag,a2,a3,a4,ci int32
var a5,ah,cj,E,g,ck,a6,F,cl,cm,a7,cn,co,cp,e,a8 int32
var cq,cr,cs,a9,ct,cu,cv,cw,cx,b,ba,bb,ai,h,aj,i int32
var ak,cy,cz,al,bc,bd,be,H,I,cA,cB,cC,bf,bg,am,j int32
var an,k,ao,cD,cE,ap,bh,bi,bj,J,K,cF,cG,cH,bk,bl int32
var aq,l,ar,n,as,cI,cJ,at,bm,bn,bo,L,N,cK,cL,cM int32
var bp,bq,au,o,av,p,aw,cN,cO,ax,br,bs,bt,O,P,cP int32
var cQ,cR,bu,bv,ay,q,az,r,aA,cS,cT,aB,bw,bx,by,Q int32
var R,cU,cV,cW,bz,bA,aC,s,aD,t,aE,cX,cY,aF,bB,bC int32
var bD,S,T,cZ,c0,c1,bE,bF,aG,u,aH,v,aI,c2,c3,aJ int32
var bG,bH,bI,U,V,c4,c5,c6,bJ,bK,aK,w,aL,x,aM,c7 int32
var c8,aN,bL,bM,bN,W,X,c9,da,db,bO,bP,aO,y,aP,z int32
var aQ,dc,dd,aR,bQ,bR,bS,Y,Z,de,df,dg,bT,bU,aS,A int32
var aT,B,aU,dh,di,aV,bV,bW,bX,aa,ab,dj,dk,dl,bY,bZ int32
var aW,C,aX,D,aY,dm,dn,aZ,b0,b1,b2,ac,ad,do,dp,dq int32
var dr,b3,ds,dt,a0,du,b4,dv,b5,b6,b7,b8,b9,ca,cb,dw int32
var dx,dy,c,cc int64
f=0
cd=m.G0
d=cd-16
m.G0=d
*_i64(a,uint32(d))=2047
ae= *_i32(a,uint32(l0)+28)
if 3<=uint32(ae){goto u
}
G=1
if ae==0{E=G
g=f
goto c
}
af=l0+48
cf=int32(*_u8(a,uint32(l0)+56))
if cf==4{goto v
}
a1=1
cg=Fn11526(m,af,d,a1)
a=m.M
ch=m.ExcPending
if ch!=0{goto b
}
if cg!=0{goto q
}
b5=9
b6=af
b7=a1
w:b8=b5
b9=b6
ca=b7
cb=0
x:Fn11503(m,b8,ca,0,cb,b9)
a=m.M
dw=m.ExcPending
if dw!=0{goto b
}
e:m.G0=d+16
return
u:Fn11502(m,0,2)
a=m.M
ce=m.ExcPending
if ce==0{b5=1
b6=f
b7=f
goto w
}
b:return
c:dy= *_i64(a,uint32(d))
if dy!=4096{goto r
}
if E==0{goto r
}
Fn11511(m,2,9167370,0)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
goto e
q:if ae!=2{E=G
g=f
goto c
}
ag=l0- -64
a2=int32(*_u8(a,uint32(l0)+72))
if a2!=6{goto y
}
a5= *_i32(a,uint32(ag))
if a5==0{E=G
g=f
goto c
}
ah=a5
z:cj= *_i32(a,uint32(ah)+16)
E=base.B2i32(cj!=2)
g=ah+20
goto c
v:dx= *_i64(a,uint32(af))
*_i64(a,uint32(d))=dx
goto q
y:if a2==1{E=G
g=f
goto c
}
a3=2
a4=Fn11520(m,ag,a3)
a=m.M
ci=m.ExcPending
if ci!=0{goto b
}
if a4!=0{ah=a4
goto z
}
b8=9
b9=ag
ca=a3
cb=5
goto x
r:a6= *(*int32)(unsafe.Add(a,_consts[0]))
if a6==0{goto A
}
F=a6
B:cl= *_i32(a,uint32(F)+4)
*_i32(a,uint32(d+12))=cl
cm= *_i32(a,uint32(F)+8)
a7=Fn13254(m)
a=m.M
cn=m.ExcPending
if cn!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=a7
Fn13263(m,a7)
a=m.M
co=m.ExcPending
if co!=0{goto b
}
cp= *_i32(a,uint32(d)+12)
if cp<=0{goto e
}
e=cm
a8=0
C:c= *_i64(a,uint32(d))
cc=c-4095
if uint64(cc)<=1{goto D
}
b= *_i32(a,uint32(e))
if base.I32_wrap_i64(c&1)!=0{goto E
}
F:if c&2!=0{goto G
}
H:if c&4!=0{goto I
}
J:if c&8!=0{goto K
}
L:if c&16!=0{goto M
}
N:if c&32!=0{goto O
}
P:if c&64!=0{goto Q
}
R:if c&128!=0{goto S
}
T:if c&256!=0{goto U
}
V:if c&512!=0{goto W
}
X:if c&1024==0{goto d
}
bY=9320635
bZ=int32(*_u8(a,uint32(b)))
if bZ!=0{goto Y
}
b2=bY
Z:ac=b2
ad=0
f:do=Fn37838(m,ad)
a=m.M
dp=int32(*_u8(a,uint32(ac)))
dq=Fn37838(m,dp)
a=m.M
if do-dq!=0{goto d
}
a:dr= *_i32(a,uint32(F)+12)
b3=4
ds= *_i32(a,uint32(e+b3))
dt=int32(*_u8(a,uint32(dr+ds+b3)))
if dt!=1{goto d
}
a0=b
s:Fn11571(m,l1,a0)
a=m.M
du=m.ExcPending
if du!=0{goto b
}
d:b4=a8+1
dv= *_i32(a,uint32(d)+12)
if b4<dv{e=e+8
a8=b4
goto C
}
goto e
A:F=10236884
goto B
D:if base.I32_wrap_i64(cc)!=1{goto aa
}
cr= *_i32(a,uint32(F)+12)
cs= *_i32(a,uint32(e+4))
a9=cr+cs
ct=int32(*_u8(a,uint32(a9+5)))
cu=int32(*_i8(a,uint32(g)))
if ct!=cu{goto d
}
cv=int32(*_u8(a,uint32(a9+6)))
cw=int32(*_i8(a,uint32(g)+1))
if cv!=cw{goto d
}
cx= *_i32(a,uint32(e))
a0=cx
goto s
aa:cq= *_i32(a,uint32(e))
a0=cq
goto s
E:ba=9437642
bb=int32(*_u8(a,uint32(b)))
if bb!=0{goto ab
}
be=ba
ac:H=be
I=0
g:cA=Fn37838(m,I)
a=m.M
cB=int32(*_u8(a,uint32(H)))
cC=Fn37838(m,cB)
a=m.M
if cA-cC==0{goto a
}
goto F
ab:ai=b+1
h=ba
aj=6
i=bb
ad:ak=int32(*_u8(a,uint32(h)))
if ak==0{H=h
I=i
goto g
}
if aj==0{H=h
I=i
goto g
}
if i!=ak{goto ae
}
af:al=1
bc=h+al
bd=int32(*_u8(a,uint32(ai)))
if bd!=0{ai=ai+al
h=bc
aj=aj-al
i=bd
goto ad
}
be=bc
goto ac
ae:cy=Fn37838(m,i)
a=m.M
cz=Fn37838(m,ak)
a=m.M
if cy!=cz{H=h
I=i
goto g
}
goto af
G:bf=9437650
bg=int32(*_u8(a,uint32(b)))
if bg!=0{goto ag
}
bj=bf
ah:J=bj
K=0
h:cF=Fn37838(m,K)
a=m.M
cG=int32(*_u8(a,uint32(J)))
cH=Fn37838(m,cG)
a=m.M
if cF-cH==0{goto a
}
goto H
ag:am=b+1
j=bf
an=7
k=bg
ai:ao=int32(*_u8(a,uint32(j)))
if ao==0{J=j
K=k
goto h
}
if an==0{J=j
K=k
goto h
}
if k!=ao{goto aj
}
ak:ap=1
bh=j+ap
bi=int32(*_u8(a,uint32(am)))
if bi!=0{am=am+ap
j=bh
an=an-ap
k=bi
goto ai
}
bj=bh
goto ah
aj:cD=Fn37838(m,k)
a=m.M
cE=Fn37838(m,ao)
a=m.M
if cD!=cE{J=j
K=k
goto h
}
goto ak
I:bk=9437630
bl=int32(*_u8(a,uint32(b)))
if bl!=0{goto al
}
bo=bk
am:L=bo
N=0
i:cK=Fn37838(m,N)
a=m.M
cL=int32(*_u8(a,uint32(L)))
cM=Fn37838(m,cL)
a=m.M
if cK-cM==0{goto a
}
goto J
al:aq=b+1
l=bk
ar=10
n=bl
an:as=int32(*_u8(a,uint32(l)))
if as==0{L=l
N=n
goto i
}
if ar==0{L=l
N=n
goto i
}
if n!=as{goto ao
}
ap:at=1
bm=l+at
bn=int32(*_u8(a,uint32(aq)))
if bn!=0{aq=aq+at
l=bm
ar=ar-at
n=bn
goto an
}
bo=bm
goto am
ao:cI=Fn37838(m,n)
a=m.M
cJ=Fn37838(m,as)
a=m.M
if cI!=cJ{L=l
N=n
goto i
}
goto ap
K:bp=9437580
bq=int32(*_u8(a,uint32(b)))
if bq!=0{goto aq
}
bt=bp
ar:O=bt
P=0
j:cP=Fn37838(m,P)
a=m.M
cQ=int32(*_u8(a,uint32(O)))
cR=Fn37838(m,cQ)
a=m.M
if cP-cR==0{goto a
}
goto L
aq:au=b+1
o=bp
av=6
p=bq
as:aw=int32(*_u8(a,uint32(o)))
if aw==0{O=o
P=p
goto j
}
if av==0{O=o
P=p
goto j
}
if p!=aw{goto at
}
au:ax=1
br=o+ax
bs=int32(*_u8(a,uint32(au)))
if bs!=0{au=au+ax
o=br
av=av-ax
p=bs
goto as
}
bt=br
goto ar
at:cN=Fn37838(m,p)
a=m.M
cO=Fn37838(m,aw)
a=m.M
if cN!=cO{O=o
P=p
goto j
}
goto au
M:bu=9437613
bv=int32(*_u8(a,uint32(b)))
if bv!=0{goto av
}
by=bu
aw:Q=by
R=0
k:cU=Fn37838(m,R)
a=m.M
cV=int32(*_u8(a,uint32(Q)))
cW=Fn37838(m,cV)
a=m.M
if cU-cW==0{goto a
}
goto N
av:ay=b+1
q=bu
az=4
r=bv
ax:aA=int32(*_u8(a,uint32(q)))
if aA==0{Q=q
R=r
goto k
}
if az==0{Q=q
R=r
goto k
}
if r!=aA{goto ay
}
az:aB=1
bw=q+aB
bx=int32(*_u8(a,uint32(ay)))
if bx!=0{ay=ay+aB
q=bw
az=az-aB
r=bx
goto ax
}
by=bw
goto aw
ay:cS=Fn37838(m,r)
a=m.M
cT=Fn37838(m,aA)
a=m.M
if cS!=cT{Q=q
R=r
goto k
}
goto az
O:bz=9437570
bA=int32(*_u8(a,uint32(b)))
if bA!=0{goto aA
}
bD=bz
aB:S=bD
T=0
l:cZ=Fn37838(m,T)
a=m.M
c0=int32(*_u8(a,uint32(S)))
c1=Fn37838(m,c0)
a=m.M
if cZ-c1==0{goto a
}
goto P
aA:aC=b+1
s=bz
aD=8
t=bA
aC:aE=int32(*_u8(a,uint32(s)))
if aE==0{S=s
T=t
goto l
}
if aD==0{S=s
T=t
goto l
}
if t!=aE{goto aD
}
aE:aF=1
bB=s+aF
bC=int32(*_u8(a,uint32(aC)))
if bC!=0{aC=aC+aF
s=bB
aD=aD-aF
t=bC
goto aC
}
bD=bB
goto aB
aD:cX=Fn37838(m,t)
a=m.M
cY=Fn37838(m,aE)
a=m.M
if cX!=cY{S=s
T=t
goto l
}
goto aE
Q:bE=9437619
bF=int32(*_u8(a,uint32(b)))
if bF!=0{goto aF
}
bI=bE
aG:U=bI
V=0
m:c4=Fn37838(m,V)
a=m.M
c5=int32(*_u8(a,uint32(U)))
c6=Fn37838(m,c5)
a=m.M
if c4-c6==0{goto a
}
goto R
aF:aG=b+1
u=bE
aH=9
v=bF
aH:aI=int32(*_u8(a,uint32(u)))
if aI==0{U=u
V=v
goto m
}
if aH==0{U=u
V=v
goto m
}
if v!=aI{goto aI
}
aJ:aJ=1
bG=u+aJ
bH=int32(*_u8(a,uint32(aG)))
if bH!=0{aG=aG+aJ
u=bG
aH=aH-aJ
v=bH
goto aH
}
bI=bG
goto aG
aI:c2=Fn37838(m,v)
a=m.M
c3=Fn37838(m,aI)
a=m.M
if c2!=c3{U=u
V=v
goto m
}
goto aJ
S:bJ=9437470
bK=int32(*_u8(a,uint32(b)))
if bK!=0{goto aK
}
bN=bJ
aL:W=bN
X=0
n:c9=Fn37838(m,X)
a=m.M
da=int32(*_u8(a,uint32(W)))
db=Fn37838(m,da)
a=m.M
if c9-db==0{goto a
}
goto T
aK:aK=b+1
w=bJ
aL=6
x=bK
aM:aM=int32(*_u8(a,uint32(w)))
if aM==0{W=w
X=x
goto n
}
if aL==0{W=w
X=x
goto n
}
if x!=aM{goto aN
}
aO:aN=1
bL=w+aN
bM=int32(*_u8(a,uint32(aK)))
if bM!=0{aK=aK+aN
w=bL
aL=aL-aN
x=bM
goto aM
}
bN=bL
goto aL
aN:c7=Fn37838(m,x)
a=m.M
c8=Fn37838(m,aM)
a=m.M
if c7!=c8{W=w
X=x
goto n
}
goto aO
U:bO=9437324
bP=int32(*_u8(a,uint32(b)))
if bP!=0{goto aP
}
bS=bO
aQ:Y=bS
Z=0
o:de=Fn37838(m,Z)
a=m.M
df=int32(*_u8(a,uint32(Y)))
dg=Fn37838(m,df)
a=m.M
if de-dg==0{goto a
}
goto V
aP:aO=b+1
y=bO
aP=6
z=bP
aR:aQ=int32(*_u8(a,uint32(y)))
if aQ==0{Y=y
Z=z
goto o
}
if aP==0{Y=y
Z=z
goto o
}
if z!=aQ{goto aS
}
aT:aR=1
bQ=y+aR
bR=int32(*_u8(a,uint32(aO)))
if bR!=0{aO=aO+aR
y=bQ
aP=aP-aR
z=bR
goto aR
}
bS=bQ
goto aQ
aS:dc=Fn37838(m,z)
a=m.M
dd=Fn37838(m,aQ)
a=m.M
if dc!=dd{Y=y
Z=z
goto o
}
goto aT
W:bT=9437588
bU=int32(*_u8(a,uint32(b)))
if bU!=0{goto aU
}
bX=bT
aV:aa=bX
ab=0
p:dj=Fn37838(m,ab)
a=m.M
dk=int32(*_u8(a,uint32(aa)))
dl=Fn37838(m,dk)
a=m.M
if dj-dl==0{goto a
}
goto X
aU:aS=b+1
A=bT
aT=7
B=bU
aW:aU=int32(*_u8(a,uint32(A)))
if aU==0{aa=A
ab=B
goto p
}
if aT==0{aa=A
ab=B
goto p
}
if B!=aU{goto aX
}
aY:aV=1
bV=A+aV
bW=int32(*_u8(a,uint32(aS)))
if bW!=0{aS=aS+aV
A=bV
aT=aT-aV
B=bW
goto aW
}
bX=bV
goto aV
aX:dh=Fn37838(m,B)
a=m.M
di=Fn37838(m,aU)
a=m.M
if dh!=di{aa=A
ab=B
goto p
}
goto aY
Y:aW=b+1
C=bY
aX=2
D=bZ
aZ:aY=int32(*_u8(a,uint32(C)))
if aY==0{ac=C
ad=D
goto f
}
if aX==0{ac=C
ad=D
goto f
}
if D!=aY{goto a0
}
t:aZ=1
b0=C+aZ
b1=int32(*_u8(a,uint32(aW)))
if b1!=0{aW=aW+aZ
C=b0
aX=aX-aZ
D=b1
goto aZ
}
b2=b0
goto Z
a0:dm=Fn37838(m,D)
a=m.M
dn=Fn37838(m,aY)
a=m.M
if dm!=dn{ac=C
ad=D
goto f
}
goto t
goto t
}
func Fn654(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aQ,b,h,i,j,f,aR,o,ae,k,c,d,e,af,ag,r int32
var ah,ai,aj,ak,al,s,am,an,aS,t,u,v,w,ao,ap,aq int32
var x,y,z,A,ar,as,at,au,B,C,D,E,av,aw,ax,F int32
var G,H,I,ay,az,aA,aB,J,K,L,N,aC,aD,aE,O,P int32
var Q,R,aF,aG,aH,l,aI,aJ,S,aK,aT,aU,aL,aV,p,T int32
var aM,U,V,W,X,aW,Y,Z,aa,ab,aN,aO,n,aX,aP,aY int32
var aZ,ac,ad,g,q int32
_=aZ
aQ=m.G0
b=aQ+ -64
m.G0=b
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l5)+32)
if uint32(i)<=uint32(h){g=h
goto a
}
j=int32(*_u8(a,uint32(h)))
*_i32(a,uint32(l1))=0
f=h+1
if j==123{goto l
}
aT= *_i32(a,uint32(l5)+16)
aU=int32(*_u8(a,uint32(aT+j)))
if aU&2==0{goto m
}
if uint32(j-65)<26{goto n
}
aL=j
o: *_i32(a,uint32(l0))=f
aV=0
*_u8(a,uint32(b)+1)=uint8(aV)
*_u8(a,uint32(b))=uint8(aL)
p=255
T=1
e:aM= *(*int32)(unsafe.Add(a,_consts[1]))
if aM==0{goto f
}
U=aM
V=0
p:W=int32(uint32(U+V)>>1)
X=W*6
aW=int32(*_u16(a,uint32(X)+uint32(_consts[2])))
Y=b
Z=aW+10256992
q:aa=int32(*_u8(a,uint32(Y)))
ab=int32(*_u8(a,uint32(Z)))
if aa|ab==0{goto r
}
aN=1
if aa==ab{Y=Y+aN
Z=Z+aN
goto q
}
if uint32(ab)<uint32(aa){goto s
}
aO= -1
t:n=aO
u:if n==0{goto v
}
aZ=base.B2i32(0<n)
if 0<n{goto w
}
ac=V
x:if 0<n{goto y
}
ad=W
z:if uint32(ac)<uint32(ad){U=ad
V=ac
goto p
}
f: *_i32(a,uint32(l4))=147
g:q=0
c:m.G0=b- -64
return q
a: *_i32(a,uint32(l0))=g
*_i32(a,uint32(l4))=146
goto g
l:if uint32(i)<=uint32(f){goto A
}
aR=int32(*_u8(a,uint32(f)))
if aR==94{goto B
}
o=f
C:if uint32(i)<=uint32(o){goto D
}
ae=0
k=ae
c=ae
d=o
h:e=int32(*_u8(a,uint32(d)))
switch e{case 0:goto i
case 1,2,3,4,5,6,7,8,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,33,34,35,36,37,38,39,40,41,42,43,44:goto E
case 9,10,11,12,13,32,45:goto j
default:}
if e==95{goto j
}
if e==125{goto F
}
E:af=k+b
if uint32(e-65)<26{goto G
}
ag=e
H: *_u8(a,uint32(af))=uint8(ag)
if uint32(k)<=47{goto I
}
J:g=d+1
goto a
A:g=f
goto a
B: *_i32(a,uint32(l1))=1
o=h+2
goto C
D:g=o
goto a
K:g=d+1
goto a
i:goto K
j:aK=d+1
if uint32(aK)<uint32(i){d=aK
goto h
}
goto i
F:al=1
*_i32(a,uint32(l0))=d+al
s=k+b
am=0
*_u8(a,uint32(s))=uint8(am)
an=255
if c==am{p=an
T=al
goto e
}
aS=0
*_u8(a,uint32(c))=uint8(aS)
t=b
u=8547417
L:v=int32(*_u8(a,uint32(t)))
w=int32(*_u8(a,uint32(u)))
if v|w==0{goto M
}
ao=1
if v==w{t=t+ao
u=u+ao
goto L
}
if uint32(w)<uint32(v){goto N
}
ap= -1
O:aq=ap
P:if aq==0{goto k
}
x=b
y=9117523
Q:z=int32(*_u8(a,uint32(x)))
A=int32(*_u8(a,uint32(y)))
if z|A==0{goto R
}
ar=1
if z==A{x=x+ar
y=y+ar
goto Q
}
if uint32(A)<uint32(z){goto S
}
as= -1
T:at=as
U:if at==0{goto k
}
au=4
B=b
C=8475327
V:D=int32(*_u8(a,uint32(B)))
E=int32(*_u8(a,uint32(C)))
if D|E==0{goto W
}
av=1
if D==E{B=B+av
C=C+av
goto V
}
if uint32(E)<uint32(D){goto X
}
aw= -1
Y:ax=aw
Z:if ax==0{l=au
goto b
}
F=b
G=9106976
aa:H=int32(*_u8(a,uint32(F)))
I=int32(*_u8(a,uint32(G)))
if H|I==0{goto ab
}
ay=1
if H==I{F=F+ay
G=G+ay
goto aa
}
if uint32(I)<uint32(H){goto ac
}
az= -1
ad:aA=az
ae:if aA==0{l=au
goto b
}
aB=5
J=b
K=8564417
af:L=int32(*_u8(a,uint32(J)))
N=int32(*_u8(a,uint32(K)))
if L|N==0{goto ag
}
aC=1
if L==N{J=J+aC
K=K+aC
goto af
}
if uint32(N)<uint32(L){goto ah
}
aD= -1
ai:aE=aD
aj:if aE==0{l=aB
goto b
}
O=b
P=8431079
ak:Q=int32(*_u8(a,uint32(O)))
R=int32(*_u8(a,uint32(P)))
if Q|R==0{goto al
}
aF=1
if Q==R{O=O+aF
P=P+aF
goto ak
}
if uint32(R)<uint32(Q){goto am
}
aG= -1
an:aH=aG
ao:if aH==0{l=aB
goto b
}
*_i32(a,uint32(l4))=147
goto g
G:ag=e|32
goto H
I:if c!=0{goto ap
}
r=af
aq:if e==61{goto ar
}
ah=c
as:if e==58{goto at
}
ai=ah
au:aj=1
ak=d+aj
if uint32(ak)<uint32(i){k=k+aj
c=ai
d=ak
goto h
}
goto J
ap:r=c
goto aq
ar:ah=r
goto as
at:ai=r
goto au
d:p=S
T=0
goto e
k:aJ=s-c
if aJ!=0{goto av
}
aw: *_i32(a,uint32(b))=1768188258
S=an
goto d
M:aq=0
goto P
N:ap=1
goto O
R:at=0
goto U
S:as=1
goto T
b:aI=s-c
if aI==0{S=l
goto d
}
base.MemoryCopy(m,b,c+1,aI)
S=l
goto d
W:ax=0
goto Z
X:aw=1
goto Y
ab:aA=0
goto ae
ac:az=1
goto ad
ag:aE=0
goto aj
ah:aD=1
goto ai
al:aH=0
goto ao
am:aG=1
goto an
av:base.MemoryCopy(m,b|4,c+1,aJ)
goto aw
m:g=f
goto a
n:aL=j|32
goto o
r:n=0
goto u
s:aO=1
goto t
v:aX=int32(*_u16(a,uint32(X)+uint32(_consts[3])))
*_u16(a,uint32(l3))=uint16(aX)
aP=int32(*_u16(a,uint32(X)+uint32(_consts[4])))
if(T^-1)&base.B2i32(p!=255)==0{goto ax
}
switch aP-4{case 0:goto ay
case 1:goto az
default:goto f
}
ax: *_u16(a,uint32(l2))=uint16(aP)
q=1
goto c
az: *_u16(a,uint32(l2))=uint16(p)
q=1
goto c
ay:aY=4
*_u16(a,uint32(l2))=uint16(aY)
q=1
goto c
w:ac=W+1
goto x
y:ad=U
goto z
}
func Fn689(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,t,b,n,c,u,f,v,h,d,i,j,y,z,o,A int32
var B,C,p,D,w,E,F,G,q,H,x,k,l,e,g,s int32
r=0
if l1==r{s=r
goto c
}
t=l1
b=l0
g:n=t-1
c=int32(*_i8(a,uint32(b)))
if 0<=c{e=n
g=b
goto a
}
if uint32(c)<=4294967231{goto h
}
if 4294967294<=uint32(c){goto i
}
u=c&255
f=int32(*_u8(a,uint32(u&63)+uint32(_consts[5])))
if uint32(n)<uint32(f){goto j
}
k:h=b+1
d=int32(*_u8(a,uint32(b)+1))
if d&192!=128{goto l
}
i=n-f
switch f-1{case 0:goto m
case 1:goto n
case 2:goto o
case 3:goto p
case 4:goto q
default:}
if uint32(f)<4{goto r
}
k= -14
l=h
b: *_i32(a,uint32(l2))=l-(l0+f)
return k
c:return s
s:s=r
goto c
a:if e!=0{t=e
b=g+1
goto g
}
goto s
h: *_i32(a,uint32(l2))=b-l0
return-22
i: *_i32(a,uint32(l2))=b-l0
return-23
d:e=i
g=o
goto a
t:s= -3-v&255
goto c
j: *_i32(a,uint32(l2))=b-l0
v=f+(n^ -1)
if uint32(v&255)<5{goto t
}
goto k
l: *_i32(a,uint32(l2))=h+(l0^ -1)
return-8
q:E=int32(*_i8(a,uint32(b)+2))
if-64<=E{goto u
}
F=int32(*_i8(a,uint32(b)+3))
if-64<=F{goto v
}
G=int32(*_i8(a,uint32(b)+4))
if-64<=G{goto w
}
q=b+5
H=int32(*_i8(a,uint32(b)+5))
if-64<=H{goto x
}
x= -14
if c!= -4{k=x
l=q
goto b
}
if d&60!=0{k=x
l=q
goto b
}
*_i32(a,uint32(l2))=q-l0-5
return-21
p:B=int32(*_i8(a,uint32(b)+2))
if-64<=B{goto y
}
C=int32(*_i8(a,uint32(b)+3))
if-64<=C{goto z
}
p=b+4
D=int32(*_i8(a,uint32(b)+4))
if-64<=D{goto A
}
w= -13
if c!= -8{k=w
l=p
goto b
}
if d&56!=0{k=w
l=p
goto b
}
*_i32(a,uint32(l2))=p-l0-4
return-20
o:z=int32(*_i8(a,uint32(b)+2))
if-64<=z{goto B
}
o=b+3
A=int32(*_i8(a,uint32(b)+3))
if-64<=A{goto C
}
if c!= -16{goto e
}
if d&48!=0{goto e
}
*_i32(a,uint32(l2))=o-l0-3
return-19
n:j=b+2
y=int32(*_i8(a,uint32(b)+2))
if-64<=y{goto D
}
if c!= -32{goto f
}
if d&32!=0{goto f
}
*_i32(a,uint32(l2))=j-l0-2
return-18
m:if u&62==0{*_i32(a,uint32(l2))=h+(l0^ -1)
return-17
}
e=i
g=h
goto a
D: *_i32(a,uint32(l2))=j-l0-2
return-9
f:if c!= -19{goto E
}
if uint32(d)<160{goto F
}
*_i32(a,uint32(l2))=j-l0-2
return-16
E:e=i
g=j
goto a
F:e=i
g=j
goto a
B: *_i32(a,uint32(l2))=b-l0
return-9
C: *_i32(a,uint32(l2))=o-l0-3
return-10
e:if uint32(c)<=4294967284{goto G
}
H: *_i32(a,uint32(l2))=o-l0-3
return-15
G:if c!= -12{goto d
}
if uint32(d)<144{goto d
}
goto H
y: *_i32(a,uint32(l2))=b-l0
return-9
z: *_i32(a,uint32(l2))=b-l0
return-10
A: *_i32(a,uint32(l2))=p-l0-4
return-11
u: *_i32(a,uint32(l2))=b-l0
return-9
v: *_i32(a,uint32(l2))=b-l0
return-10
w: *_i32(a,uint32(l2))=b-l0
return-11
x: *_i32(a,uint32(l2))=q-l0-5
return-12
r:e=i
g=h
goto a
}
func Fn699(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int64){a:=m.M
var u,b,v,w,x,y,f,z,j,A,k,B,l,g,C,D int32
var E,F,G,H,I,h,J,n,K,o,L,p,i,N,q,c int32
var d,O,r,P,Q,R,S,e,T,s,U,V,W,X,Y,Z int32
var aa,ab,t,ac,ad,ae int32
_,_=W,ad
u=m.G0
b=u-48
m.G0=b
if l2== -1{goto e
}
q=l1+l2
c=l3-l2
if 2<=uint32(c){goto f
}
if l2==l3{goto g
}
R=int32(*_u8(a,uint32(q)))
S= *_i32(a,uint32(R<<2)+uint32(_consts[8]))
e=S
d: *_i32(a,uint32(b)+32)=e
T= *_i32(a,uint32(e)+4)
*_i64(a,uint32(b)+16)=base.I64_extend_i32_u(l2)
*_i32(a,uint32(b)+24)=4
if T&64!=0{goto h
}
s=262
i: *_i32(a,uint32(b)+40)=s
U=Fn13259(m,b+32,b+16)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=U
if l4==0{goto c
}
W=Fn13286(m,l0,l4,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=int32(*_u8(a,uint32(b)+9))
if Y==0{goto c
}
j:t= *_i32(a,uint32(b))
ac= *_i32(a,uint32(t))
*_i32(a,uint32(t))=ac+1
c:ad=Fn13302(m,l0,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
m.G0=b+48
return
b:if l4==0{goto c
}
Z=Fn13284(m,l0,l4,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{goto c
}
ab=int32(*_u8(a,uint32(b)+9))
if ab==0{goto c
}
goto j
e:if l5!=0{goto k
}
D=int32(*(*uint8)(unsafe.Add(a,_consts[9])))
if D==0{goto l
}
o= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(b)+8)=o
L= *(*int32)(unsafe.Add(a,_consts[10]))
*_i32(a,uint32(b)+4)=L
p= *(*int32)(unsafe.Add(a,_consts[11]))
*_i32(a,uint32(b))=p
if o&65280==0{goto b
}
i=p
m:N= *_i32(a,uint32(i))
*_i32(a,uint32(i))=N+1
goto b
k:v=int32(*(*uint8)(unsafe.Add(a,_consts[6])))
if v==0{goto n
}
k= *(*int32)(unsafe.Add(a,_consts[6]))
*_i32(a,uint32(b)+8)=k
B= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(b)+4)=B
l= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(b))=l
if k&65280==0{goto b
}
g=l
o:C= *_i32(a,uint32(g))
*_i32(a,uint32(g))=C+1
goto b
n:w=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if w&1!=0{goto p
}
*_i32(a,uint32(b)+40)=1
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)= -1
f=Fn13259(m,b+32,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
j=775
*(*int32)(unsafe.Add(a,_consts[6]))=j
*(*int32)(unsafe.Add(a,_consts[13]))=f
*_i32(a,uint32(b)+8)=j
*_i32(a,uint32(b))=f
A= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(b)+4)=A
g=f
goto o
p: *_i32(a,uint32(b)+40)=1
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)= -1
x=Fn13259(m,b+32,b+16)
a=m.M
y=m.ExcPending
if y==0{*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=x
goto b
}
a:return
l:E=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if E&1!=0{goto q
}
*_i32(a,uint32(b)+40)=6
I= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b)+32)=I
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)= -1
h=Fn13259(m,b+32,b+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
n=775
*(*int32)(unsafe.Add(a,_consts[9]))=n
*(*int32)(unsafe.Add(a,_consts[11]))=h
*_i32(a,uint32(b)+8)=n
*_i32(a,uint32(b))=h
K= *(*int32)(unsafe.Add(a,_consts[10]))
*_i32(a,uint32(b)+4)=K
i=h
goto m
q: *_i32(a,uint32(b)+40)=6
F= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b)+32)=F
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)= -1
G=Fn13259(m,b+32,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=G
goto b
f:d=Fn11465(m,c,1,24)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
r=d+20
if c!=0{goto r
}
s:P=0
*_u8(a,uint32(c+r))=uint8(P)
e=d
goto d
r:base.MemoryCopy(m,r,q,c)
goto s
g:Q= *(*int32)(unsafe.Add(a,_consts[14]))
e=Q
goto d
h:s=6
goto i
}
func Fn708(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int64,l8 int32,l9 int32){a:=m.M
var n,F,b,G,o,H,I,f,J,K,L,N,O,P,Q,c int32
var R,S,r,T,U,s,V,W,p,X,t,q,Y,u,d,k int32
var v,Z,aa,w,l,x,y,ab,ac,z,ad,g,i,ae,af,h int32
var ag,ah,ai,aj,ak,al,am,e,an,ao,A,ap,aq,ar,as,at int32
var au,B,av,aw,ax,C,ay,D,j,az,aA,aB int32
var aC,E,aD,aE int64
_,_=ap,ar
n=0
F=m.G0
b=F-32
m.G0=b
*_i32(a,uint32(b)+28)=n
if l1!=0{goto g
}
if l3==0{goto g
}
Fn11510(m,1,8757987,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c:m.G0=b+32
return
g:if l6!=0{goto i
}
W= *_i32(a,uint32(l5)+24)
p=Fn13257(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=p
t= *_i32(a,uint32(l5)+20)
if t==0{goto d
}
if 2147483647<uint64(l7){goto j
}
q=base.I32_wrap_i64(l7)
k:Y= *_i32(a,uint32(l5)+16)
u=t
d=Y
k=n
v=n
l:Z=int32(*_u8(a,uint32(l5)+8))
if Z&4!=0{goto m
}
aa= *_i32(a,uint32(d)+24)
aC= *_i64(a,uint32(d)+16)
E=aC
w=k
l=aa
x=d+32
n:y=int32(*_u8(a,uint32(d)+8))
if y==0{goto e
}
ab= *_i32(a,uint32(b)+28)
if y==6{goto o
}
z=Fn13655(m,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
g=z
i=z
p:if l2!=0{goto q
}
al=Fn710(m,l1,l4,l3,i,q,b+28)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
e=al
r:if e==0{goto b
}
if l9!=0{goto s
}
t: *_i32(a,uint32(b)+8)=e
ao= *_i32(a,uint32(e)+4)
if ao&64!=0{goto u
}
A=262
v: *_i32(a,uint32(b)+16)=A
if l!=0{goto w
}
ar=Fn13300(m,p,E,b+8)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b:if g==0{goto e
}
aw=int32(*_u8(a,uint32(g)+4))
if aw&64!=0{goto e
}
ax= *_i32(a,uint32(g))
C=ax-1
*_i32(a,uint32(g))=C
if C!=0{goto e
}
Fn11415(m,g)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
e:D=u-1
if D!=0{u=D
d=x
k=w
v=l
goto l
}
d:if l8==0{goto c
}
j= *_i32(a,uint32(l8))
az= *_i32(a,uint32(j)+24)
if az!=0{goto x
}
Fn13804(m,j+8)
a=m.M
aB=m.ExcPending
if aB==0{*_i32(a,uint32(j)+16)=4
aE=int64(*_u32(a,uint32(b)+28))
*_i64(a,uint32(j)+8)=aE
goto c
}
a:return
i:if 2147483647<uint64(l7){goto y
}
o=base.I32_wrap_i64(l7)
z:if l2!=0{goto A
}
P=Fn710(m,l1,l4,l3,l6,o,b+28)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c=P
B:if c==0{goto f
}
if l9!=0{goto C
}
D: *_i32(a,uint32(l0))=c
S= *_i32(a,uint32(c)+4)
if S&64!=0{goto E
}
r=262
F: *_i32(a,uint32(l0)+8)=r
goto d
y:o= -1
goto z
f: *_i32(a,uint32(l0)+8)=1
goto d
A:H= *(*int32)(unsafe.Add(a,_consts[15]))
if H!=0{goto f
}
I= *_i32(a,uint32(l6)+16)
f=Fn691(m,l2,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if f==0{goto f
}
K= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+24)=K+1
L=Fn705(m,f,l6,l6+20,I,l4,o,b+28)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+24)=O-1
c=L
goto B
G:T=int32(*_u8(a,uint32(c)+4))
if T&64!=0{goto h
}
U= *_i32(a,uint32(c))
s=U-1
*_i32(a,uint32(c))=s
if s!=0{goto h
}
Fn11415(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
h: *_i32(a,uint32(l0)+8)=1
goto d
C:R= *_i32(a,uint32(b)+28)
if R==0{goto G
}
goto D
E:r=6
goto F
j:q= -1
goto k
m:E=base.I64_extend_i32_u(k)
w=k+1
l=v
x=d+16
goto n
o:ac= *_i32(a,uint32(d))
g=0
i=ac
goto p
q:ae= *(*int32)(unsafe.Add(a,_consts[15]))
if ae!=0{goto b
}
af= *_i32(a,uint32(i)+16)
h=Fn691(m,l2,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if h==0{goto b
}
ah= *_i32(a,uint32(h)+24)
*_i32(a,uint32(h)+24)=ah+1
ai=Fn705(m,h,i,i+20,af,l4,q,b+28)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(h)+24)
*_i32(a,uint32(h)+24)=ak-1
e=ai
goto r
H:at=int32(*_u8(a,uint32(e)+4))
if at&64!=0{goto b
}
au= *_i32(a,uint32(e))
B=au-1
*_i32(a,uint32(e))=B
if B!=0{goto b
}
Fn11415(m,e)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
s:an= *_i32(a,uint32(b)+28)
if uint32(an)<=uint32(ab){goto H
}
goto t
u:A=6
goto v
w:ap=Fn13285(m,p,l,b+8)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
x:aD=int64(*_u32(a,uint32(b)+28))
Fn11616(m,j,aD)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto c
goto c
}
func Fn710(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var w,V,W,x,X,Y,b,i,j,y,z,Z,A,aa,e,B int32
var q,ab,ac,C,k,n,ad,D,ae,af,E,ag,d,r,s,F int32
var ah,ai,f,aj,ak,al,am,an,o,ao,ap,G,aq,ar,as,H int32
var at,au,av,I,aw,t,J,K,L,ax,ay,c,l,N,O,az int32
var P,aA,g,Q,R,aB,aC,h,aD,aE,aF,aG,aH,p,aI,aJ int32
var S,aK,aL,aM,T,aN,u,U,v int32
w=0
V=int32(*_u8(a,uint32(l3)+4))
if V&64==w{goto l
}
m:if l2!=0{goto n
}
L= *_i32(a,uint32(l0)+20)
if L==0{goto o
}
ax= *_i32(a,uint32(l0)+8)
ay= *_i32(a,uint32(l0)+16)
c=l3
l=ay
N=L
p:O=int32(*_u8(a,uint32(l+8)))
if O!=6{goto q
}
az= *_i32(a,uint32(l))
g=0
Q=az
r:R=0
aB= *(*int32)(unsafe.Add(a,_consts[15]))
if aB!=0{p=R
goto e
}
aC= *_i32(a,uint32(c)+16)
h=Fn691(m,Q,1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if h==0{p=R
goto e
}
aE= *_i32(a,uint32(h)+24)
*_i32(a,uint32(h)+24)=aE+1
aF=Fn705(m,h,c,c+20,aC,l1,l4,l5)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(h)+24)
*_i32(a,uint32(h)+24)=aH-1
p=aF
e:if g==0{goto b
}
aI=int32(*_u8(a,uint32(g)+4))
if aI&64!=0{goto b
}
aJ= *_i32(a,uint32(g))
S=aJ-1
*_i32(a,uint32(g))=S
if S!=0{goto b
}
Fn11415(m,g)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
b:aL=int32(*_u8(a,uint32(c)+4))
if aL&64!=0{goto f
}
aM= *_i32(a,uint32(c))
T=aM-1
*_i32(a,uint32(c))=T
if T!=0{goto f
}
Fn11415(m,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
f:if p==0{goto g
}
u=p
s:U=N-1
if U!=0{c=u
l=l+(32-ax<<2&16)
N=U
goto p
}
v=u
h:return v
l:W= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=W+1
goto m
g:v=0
goto h
n:x= *_i32(a,uint32(l0)+20)
if x==0{goto t
}
X= *_i32(a,uint32(l0)+8)
Y= *_i32(a,uint32(l0)+16)
b=l3
i=w
j=Y
y=x
u:z=int32(*_u8(a,uint32(j)+8))
if z!=6{goto v
}
Z= *_i32(a,uint32(j))
e=0
B=Z
w:q= *_i32(a,uint32(l2)+20)
if q!=i{goto x
}
y:ae= *(*int32)(unsafe.Add(a,_consts[14]))
d=0
r=q
s=ae
i:F=0
ah= *(*int32)(unsafe.Add(a,_consts[15]))
if ah!=0{o=F
goto j
}
ai= *_i32(a,uint32(b)+16)
f=Fn691(m,B,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if f==0{o=F
goto j
}
ak= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+24)=ak+1
al=Fn705(m,f,b,b+20,ai,s,l4,l5)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+24)=an-1
o=al
j:if d==0{goto c
}
ao=int32(*_u8(a,uint32(d)+4))
if ao&64!=0{goto c
}
ap= *_i32(a,uint32(d))
G=ap-1
*_i32(a,uint32(d))=G
if G!=0{goto c
}
Fn11415(m,d)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c:if e==0{goto d
}
ar=int32(*_u8(a,uint32(e)+4))
if ar&64!=0{goto d
}
as= *_i32(a,uint32(e))
H=as-1
*_i32(a,uint32(e))=H
if H!=0{goto d
}
Fn11415(m,e)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d:au=int32(*_u8(a,uint32(b)+4))
if au&64!=0{goto k
}
av= *_i32(a,uint32(b))
I=av-1
*_i32(a,uint32(b))=I
if I!=0{goto k
}
Fn11415(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
k:if o==0{goto g
}
t=o
J=r
z:K=y-1
if K!=0{b=t
i=J
j=j+(32-X<<2&16)
y=K
goto u
}
v=t
goto h
t:return l3
A:A=Fn13655(m,j)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
e=A
B=A
goto w
v:if z!=0{goto A
}
t=b
J=i
goto z
a:return 0
B:E=Fn13655(m,k)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
d=E
r=n+1
s=E
goto i
C:af= *_i32(a,uint32(k))
d=0
r=n+1
s=af
goto i
x:ab= *_i32(a,uint32(l2)+16)
ac= *_i32(a,uint32(l2)+8)
C=32-ac<<2&16
k=ab+i*C
n=i
D:ad=int32(*_u8(a,uint32(k+8)))
switch ad{case 0:goto E
default:goto B
case 6:goto C
}
F:goto y
E:D=n+1
if q!=D{k=k+C
n=D
goto D
}
goto F
o:return l3
G:P=Fn13655(m,l)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
g=P
Q=P
goto r
q:if O!=0{goto G
}
u=c
goto s
}
func Fn1956(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aL,i,y,aM,z,aN,aO,S,A,f,T,b,aP,aQ,aR,n int32
var h,aS,U,aT,B,C,V,W,X,o,Y,p,Z,aU,aa,ab int32
var aV,aW,ac,aX,aY,aZ,a0,a1,a2,D,a3,ad,a4,ae,a5,a6 int32
var a7,a8,a9,ba,q,bb,E,af,F,bc,r,ag,ah,bd,s,G int32
var t,j,H,ai,aj,I,ak,al,d,e,am,be,an,ao,ap,bf int32
var bg,bh,aq,ar,as,at,bi,bj,bk,bl,bm,au,av,bn,bo,aw int32
var J,u,ax,v,K,bp,bq,ay,br,az,bs,bt,k,L,bu,bv int32
var aA,bw,N,aB,aC,bx,O,w,P,aD,c,g,x,aE,aF,by int32
var bz,bA,aG,bB,bC,aH,Q,R,aI,aJ,aK,l int32
var bD,bE,bF,bG,bH,bI,bJ,bK int64
_=aX
aL=m.G0
i=aL-16
m.G0=i
y=Fn1942(m,l1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
z= -1
aN= *_i32(a,uint32(l0)+4)
aO= *_i32(a,uint32(l0)+16)
S= *_i32(a,uint32(aN+y&(aO-1)<<2))
if S!=z{goto j
}
k:if l2==0{l=z
goto c
}
*_i32(a,uint32(l2)+8)=1
l=z
c:m.G0=i+16
return l
a:return 0
j:A=0
f=S
l:T= *_i32(a,uint32(l0))
b=T+f<<5
aP= *_i32(a,uint32(b)+12)
if aP!=y{goto b
}
aQ=int32(*_u8(a,uint32(b)+8))
if aQ!=8{goto f
}
aR= *_i32(a,uint32(b))
n= *_i32(a,uint32(aR)+16)
h= *(*int32)(unsafe.Add(a,_consts[16]))
if n!=h{goto m
}
n:aU=int32(*_u8(a,uint32(l1)+8))
if aU!=8{goto b
}
aa= *_i32(a,uint32(b))
ab= *_i32(a,uint32(aa)+16)
aV= *_i32(a,uint32(l1))
aW= *_i32(a,uint32(aV)+16)
if ab!=aW{goto b
}
ac=0
aX=Fn13433(m,aa,ab,ac,8571510,6,i,1,l1,ac)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=int32(*_u8(a,uint32(i)+8))
switch aZ-2{case 0:goto b
case 1:goto g
default:}
Fn13803(m,i)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
b:aK= *_i32(a,uint32(b)+28)
if aK!= -1{A=b
f=aK
goto l
}
goto k
g:if l2==0{goto h
}
D= *_i32(a,uint32(b)+16)
a3= *_i32(a,uint32(b)+20)
ad= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l2)+8)=ad
*_i32(a,uint32(l2)+4)=a3
*_i32(a,uint32(l2))=D
if ad&65280==0{goto h
}
a4= *_i32(a,uint32(D))
*_i32(a,uint32(D))=a4+1
h:ae= *_i32(a,uint32(b)+28)
if A==0{goto o
}
*_i32(a,uint32(A)+28)=ae
p:a7=int32(*_u8(a,uint32(b)+24))
if a7!=0{goto q
}
r:a9=int32(*_u8(a,uint32(b)+8))
if a9!=0{goto s
}
t: *_i32(a,uint32(b)+28)= -1
q= *_i32(a,uint32(l0)+8)
if f!=q-1{r=q
goto i
}
bb= *_i32(a,uint32(l0)+12)
if uint32(bb)<2{r=q
goto i
}
E=T+f<<5-24
af=q
u:F=af-1
*_i32(a,uint32(l0)+8)=F
bc=int32(*_u8(a,uint32(E)))
if bc==0{E=E-32
af=F
goto u
}
r=F
i:ag= *_i32(a,uint32(l0)+20)
if uint32(f)<uint32(ag){goto v
}
ah=ag
w:bd= *_i32(a,uint32(l0)+12)
s=bd-1
*_i32(a,uint32(l0)+12)=s
G=0
t= *_i32(a,uint32(l0)+16)
if uint32(t)<16{l=G
goto c
}
if uint32(int32(uint32(t)>>2))<uint32(s){l=G
goto c
}
j=int32(uint32(t)>>1)
H= *_i32(a,uint32(l0))
if s!=r{goto x
}
at=H
y:bi=Fn11463(m,at,j<<5)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(l0))=bi
bk= *_i32(a,uint32(l0)+4)
bl=Fn11463(m,bk,j<<2)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(l0)+16)=j
*_i32(a,uint32(l0)+4)=bl
au=0
av=j<<2
if av!=0{goto z
}
A:bo= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=bo
aw= *_i32(a,uint32(l0)+12)
if aw==0{goto B
}
J=j-1
u= *_i32(a,uint32(l0))
ax= *_i32(a,uint32(l0)+8)
if ax==aw{goto C
}
bt=int32(*_u8(a,uint32(u)+8))
if bt==0{goto D
}
k=u
L=au
E:bu= *_i32(a,uint32(l0)+4)
bv= *_i32(a,uint32(k+12))
aA=bu+bv&J<<2
bw= *_i32(a,uint32(aA))
*_i32(a,uint32(k+28))=bw
*_i32(a,uint32(aA))=L
N=L+1
aB= *_i32(a,uint32(l0)+8)
if uint32(aB)<=uint32(N){goto d
}
aC=k+32
bx=int32(*_u8(a,uint32(k+40)))
if bx!=0{k=aC
L=N
goto E
}
O=aC
w=N
P=aB
F:aD=w+1
if uint32(aD)<uint32(P){goto G
}
aJ=w
H: *_i32(a,uint32(l0)+8)=aJ
d:l=G
goto c
f:a1=Fn13691(m,b,l1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1==0{goto b
}
goto g
m:aS=int32(*_u8(a,uint32(h)+16))
if aS&1!=0{goto I
}
X=n
J:o= *_i32(a,uint32(X)+8)
Y=base.B2i32(o==h)
if o==h{p=Y
goto e
}
if o!=0{X=o
goto J
}
p=Y
e:Z=p
K:if Z==0{goto f
}
goto n
I:U= *_i32(a,uint32(n)+312)
if U==0{goto L
}
aT= *_i32(a,uint32(n)+328)
B=aT
C=U-1
M:V= *_i32(a,uint32(B))
W=base.B2i32(V==h)
if V==h{p=W
goto e
}
if C!=0{B=B+4
C=C-1
goto M
}
p=W
goto e
L:Z=0
goto K
o:a5= *_i32(a,uint32(l0)+4)
a6= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(a5+(a6-1)&y<<2))=ae
goto p
q:Fn13803(m,b+16)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(b)+24)=0
goto r
s:Fn13803(m,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto t
v: *_i32(a,uint32(l0)+20)=f
ah=f
goto w
x:ai=5
aj=r<<(uint(ai)%32)
I=ah<<(uint(ai)%32)
if aj!=I+32{goto N
}
aq=H
ar=s
as=t
O: *_i32(a,uint32(l0)+20)=as
*_i32(a,uint32(l0)+8)=ar
at=aq
goto y
N:ak=32
al=H+I
d=al+ak
e=al
am=aj-I-ak
P:be=int32(*_u8(a,uint32(d+8)))
if be!=0{goto Q
}
an=e
R:ao=32
ap=am-ao
if ap!=0{d=d+ao
e=an
am=ap
goto P
}
bf= *_i32(a,uint32(l0)+16)
bg= *_i32(a,uint32(l0)+12)
bh= *_i32(a,uint32(l0))
aq=bh
ar=bg
as=bf
goto O
Q:if d!=e{goto S
}
T:an=e+32
goto R
S:bD= *_i64(a,uint32(d)+24)
*_i64(a,uint32(e)+24)=bD
bE= *_i64(a,uint32(d)+16)
*_i64(a,uint32(e)+16)=bE
bF= *_i64(a,uint32(d)+8)
*_i64(a,uint32(e)+8)=bF
bG= *_i64(a,uint32(d))
*_i64(a,uint32(e))=bG
goto T
z:bn= *_i32(a,uint32(l0)+4)
base.MemoryFill(m,bn,int32(255),av)
goto A
B: *_i32(a,uint32(l0)+8)=0
goto d
C:v=u+28
K=0
U:bp= *_i32(a,uint32(l0)+4)
bq= *_i32(a,uint32(v-16))
ay=bp+bq&J<<2
br= *_i32(a,uint32(ay))
*_i32(a,uint32(v))=br
*_i32(a,uint32(ay))=K
az=K+1
bs= *_i32(a,uint32(l0)+8)
if uint32(az)<uint32(bs){v=v+32
K=az
goto U
}
goto d
D:O=u
w=au
P=ax
goto F
G:c=O
g=O+32
x=w
aE=P
aF=aD
V:by=int32(*_u8(a,uint32(g+8)))
if by!=0{goto W
}
aH=c
Q=x
R=aE
X:aI=aF+1
if uint32(aI)<uint32(R){c=aH
g=g+32
x=Q
aE=R
aF=aI
goto V
}
aJ=Q
goto H
W:bH= *_i64(a,uint32(g)+8)
*_i64(a,uint32(c)+8)=bH
bI= *_i64(a,uint32(g)+24)
*_i64(a,uint32(c)+24)=bI
bJ= *_i64(a,uint32(g)+16)
*_i64(a,uint32(c)+16)=bJ
bK= *_i64(a,uint32(g))
*_i64(a,uint32(c))=bK
bz= *_i32(a,uint32(l0)+4)
bA= *_i32(a,uint32(c)+12)
aG=bz+bA&J<<2
bB= *_i32(a,uint32(aG))
*_i32(a,uint32(c)+28)=bB
*_i32(a,uint32(aG))=x
bC= *_i32(a,uint32(l0)+8)
aH=c+32
Q=x+1
R=bC
goto X
}
func Fn2494(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,E,b,l,n,F,G,H,I,J,K,L,f,N,o,O int32
var P,p,Q,R,e,S,T,U,V,W,X,Y,Z,aa,ab,h int32
var i,ac,ad,j,ae,q,af,ag,c,ah,ai,aj,r,ak,al,s int32
var am,t,an,ao,u,ap,aq,ar,as,at,k,v,au,av,g,aw int32
var ax,w,ay,x,az int32
var aA,y,z,A,B,C,D int64
_,_,_,_,_,_,_=Y,aa,ag,ak,an,aq,av
d=0
E=m.G0
b=E-4208
m.G0=b
*_i32(a,uint32(b)+uint32(_consts[17]))=d
*_i64(a,uint32(b)+uint32(_consts[18]))=128
*_i64(a,uint32(b)+uint32(_consts[19]))=1
*_i32(a,uint32(b)+uint32(_consts[20]))=d
l= *(*int32)(unsafe.Add(a,_consts[21]))
n= *_i32(a,uint32(l0)+28)
if l2==8{goto e
}
*_i32(a,uint32(b)+52)=l
*_i32(a,uint32(b+68))=b+4184
*_i32(a,uint32(b- -64))=b+4192
*_i32(a,uint32(b)+60)=b+4180
*_i32(a,uint32(b)+56)=b+4200
*_i32(a,uint32(b)+48)=b+4204
H=Fn11538(m,n,8796884,b+48)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H== -1{goto b
}
f:aA= *_i64(a,uint32(b)+uint32(_consts[18]))
if uint64(aA-2147483648)<=18446744069414584319{goto g
}
K= *_i32(a,uint32(b)+uint32(_consts[22]))
L= *_i32(a,uint32(K))
f= *_i32(a,uint32(L-8))
N= *_i32(a,uint32(b)+uint32(_consts[20]))
if N!=0{goto h
}
h=b+76
if h!=0{goto i
}
j:i=Fn11022(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if i==0{c=d
goto c
}
ad=int32(*_u8(a,uint32(i)))
if ad==0{c=d
goto c
}
j=Fn11024(m,i,9455793,h)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if j== -1{c=d
goto c
}
q=Fn37915(m,j,9140525)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if q!=0{c=q
goto c
}
ag=Fn14042(m,j)
a=m.M
c=0
c:if c==0{goto k
}
if l2==8{goto l
}
B= *_i64(a,uint32(b)+uint32(_consts[18]))
if B== -1{goto m
}
D=B
n:ai= *_i32(a,uint32(b)+uint32(_consts[19]))
Fn2592(m,f,c,base.I32_wrap_i64(D),ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
o:r=0
ak=Fn37948(m,c,r,r)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
s=Fn37944(m,b+80,1,4096,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if s!=0{goto p
}
q:aq=Fn37923(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b)+76)
at=m.G0
k=at-16
m.G0=k
v=Fn14097(m,as+20,k+12,28254700,28254704,1)
a=m.M
if v== -1{goto r
}
au= *(*int32)(unsafe.Add(a,_consts[23]))
av=Fn37760(m,v,au)
a=m.M
s:m.G0=k+16
g= *_i32(a,uint32(b)+76)
aw=int32(*_u8(a,uint32(g)+4))
if aw&64!=0{goto d
}
ax= *_i32(a,uint32(g))
w=ax-1
*_i32(a,uint32(g))=w
if w!=0{goto d
}
Fn11415(m,g)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
d: *_i32(a,uint32(l1)+8)=3
b:m.G0=b+4208
return
e: *_i32(a,uint32(b)+36)=l
*_i32(a,uint32(b)+44)=b+4180
*_i32(a,uint32(b)+40)=b+4200
*_i32(a,uint32(b)+32)=b+4204
F=Fn11538(m,n,9600469,b+32)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!= -1{goto f
}
goto b
a:return
g: *_i64(a,uint32(b))=9223372034707292160
Fn10898(m,0,2,9101468,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
k:x=0
Fn10898(m,x,2,8944306,x)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
h:o= *_i32(a,uint32(b)+uint32(_consts[17]))
if o!=0{goto t
}
u:p=0
Fn10898(m,p,2,8934952,p)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
v:R= *_i32(a,uint32(b)+uint32(_consts[17]))
e=Fn37934(m,R,9136329)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if e==0{goto w
}
if l2==8{goto x
}
y= *_i64(a,uint32(b)+uint32(_consts[18]))
if y== -1{goto y
}
A=y
z:W= *_i32(a,uint32(b)+uint32(_consts[19]))
Fn2592(m,f,e,base.I32_wrap_i64(A),W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
A:Y=Fn37926(m,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=Fn37923(m,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto d
t:O=Fn10881(m,o)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto v
}
goto u
w:T= *_i32(a,uint32(b)+uint32(_consts[17]))
*_i32(a,uint32(b)+16)=T
Fn10898(m,0,2,8843920,b+16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
x:Fn2587(m,f,e)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto A
y:z=128
*_i64(a,uint32(b)+uint32(_consts[18]))=z
A=z
goto z
i: *_i32(a,uint32(h))=0
goto j
l:Fn2587(m,f,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto o
m:C=128
*_i64(a,uint32(b)+uint32(_consts[18]))=C
D=C
goto n
p:t=s
B:an=Fn10962(m,b+80,t)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
u=Fn37944(m,b+80,1,4096,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if u!=0{t=u
goto B
}
goto q
r: *(*int32)(unsafe.Add(a,_consts[24]))=44
goto s
}
func Fn2706(m*base.Module,l0 int32)int32{a:=m.M
var d,ar,b,as,at,au,h,i,q,y,av,aw,ax,ay,K,L int32
var az,N,z,aA,O,aB,P,Q,aC,aD,aE,aF,R,aG,aH,aI int32
var aJ,j,A,S,aK,T,U,aL,r,s,t,u,aM,aN,V,W int32
var v,w,c,aO,B,X,aP,k,C,D,aQ,Y,Z,l,aa,n int32
var aR,o,E,F,aS,ab,ac,p,ad,G,g,ae,af,x,ag,ah int32
var aT,ai,aU,aj,aV,ak,aW,al,aX,aY,aZ,H,I,a0,J,a1 int32
var am,an,a2,ao,ap,aq,e,a3,a4,f int32
d=0
ar=m.G0
b=ar-624
m.G0=b
Fn37956(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=Fn37931(m,b+368,255,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto h
}
h=d
i=d
q=d
y=d
i:av=0
*_u8(a,uint32(b)+622)=uint8(av)
aw=Fn37997(m,b+368)
a=m.M
if aw==254{f=d
goto b
}
*_i32(a,uint32(b)+84)=b+108
*_i32(a,uint32(b)+80)=b+112
ax=Fn37960(m,b+368,9097381,b+80)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==2{goto j
}
*_i32(a,uint32(b)+64)=b+112
Q=128
aC=Fn37960(m,b+368,8391000,b- -64)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==1{j=Q
goto d
}
*_i32(a,uint32(b)+48)=b+112
aE=Fn37960(m,b+368,8391028,b+48)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==1{j=Q
goto d
}
*_i32(a,uint32(b)+32)=b+112
R=32768
aG=Fn37960(m,b+368,8390951,b+32)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==1{j=R
goto d
}
*_i32(a,uint32(b)+16)=b+112
aI=Fn37960(m,b+368,8390980,b+16)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI==1{j=R
goto d
}
if q!=0{j=q
goto d
}
r=h
s=i
t=0
u=y
e:aM=Fn37931(m,b+368,255,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=0{h=r
i=s
q=t
y=u
goto i
}
V=r
W=s
v=t
w=u
k:if w==0{f=d
goto b
}
if v==0{f=d
goto b
}
c=Fn2711(m,W,V)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if c==0{f=d
goto b
}
B=255
X=0
aP= *_i32(a,uint32(c)+uint32(_consts[25]))
if aP==X{goto l
}
m:n=0
aR= *_i32(a,uint32(c)+uint32(_consts[25]))
if aR==n{goto n
}
o:G=0
*_u8(a,uint32(b)+104)=uint8(G)
*_u8(a,uint32(b)+102)=uint8(G)
g=8890322
if w<=G{e=g
goto c
}
ae=0
af=ae
x=ae
ag=d
f:ah=Fn37930(m,l0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if ah== -1{e=g
goto c
}
if ah!=120{goto f
}
ai=Fn37930(m,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if ai== -1{e=g
goto c
}
*_u8(a,uint32(b)+100)=uint8(ai)
aj=Fn37930(m,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aj== -1{e=g
goto c
}
*_u8(a,uint32(b)+101)=uint8(aj)
if base.B2i32(v!=32768)==0{goto p
}
q: *_i32(a,uint32(b))=b+96
aY=Fn37960(m,b+100,8433090,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY!=1{goto r
}
H=1
I=af
s:a0= *_i32(a,uint32(b)+96)
Fn2721(m,c,I,x,base.B2i32(a0&H!=0))
a=m.M
J=I+1
a1= *_i32(a,uint32(c)+4)
if J==a1{goto g
}
am=H<<1
if am<=v{H=am
I=J
goto s
}
ao=J
ap=x
t:aq=ag+1
if aq!=w{af=ao
x=ap
ag=aq
goto f
}
e=g
c:Fn2708(m,e,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn2713(m,c)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
f=d
b:m.G0=b+624
return f
a:return 0
h:f=d
goto b
j:K= *_i32(a,uint32(b)+108)
L=b+112
az=Fn37997(m,L)
a=m.M
N=Fn37984(m,L,95,az+1)
a=m.M
if N!=0{goto u
}
z=b+112
v:aA=Fn37990(m,8826803,z)
a=m.M
if aA!=0{goto w
}
O=K
x:aB=Fn37990(m,8504552,z)
a=m.M
if aB!=0{goto y
}
P=K
z:r=P
s=O
t=q
u=y
goto e
u:z=N+1
goto v
w:O=i
goto x
y:P=h
goto z
d:A=int32(uint32(i+7)>>3)*h
if A==0{f=d
goto b
}
S=b+112
aK=Fn37997(m,S)
a=m.M
T=Fn37984(m,S,95,aK+1)
a=m.M
if T!=0{goto A
}
U=b+112
B:aL=Fn37990(m,9161135,U)
a=m.M
if aL==0{V=h
W=i
v=j
w=A
goto k
}
r=h
s=i
t=j
u=A
goto e
A:U=T+1
goto B
l:k= *_i32(a,uint32(c)+12)
if 0<k{goto C
}
D: *_i32(a,uint32(c)+12)=k+1
Z=k
E:l=c+Z<<2
*_i32(a,uint32(l+1040))=B
*_i32(a,uint32(l+16))=B
*_i32(a,uint32(l+2064))=B
aa=0
*_i32(a,uint32(l)+uint32(_consts[26]))=aa
*_i32(a,uint32(l+3088))=aa
F:goto m
C:C=c+3088
D=X
G:aQ= *_i32(a,uint32(C))
if aQ!=0{goto H
}
Y=D+1
if k!=Y{C=C+4
D=Y
goto G
}
if k==256{goto F
}
goto D
H:Z=D
goto E
n:o= *_i32(a,uint32(c)+12)
if 0<o{goto I
}
J: *_i32(a,uint32(c)+12)=o+1
ac=o
K:p=c+ac<<2
*_i32(a,uint32(p+1040))=n
*_i32(a,uint32(p+16))=n
*_i32(a,uint32(p+2064))=n
ad=0
*_i32(a,uint32(p)+uint32(_consts[26]))=ad
*_i32(a,uint32(p+3088))=ad
L:goto o
I:E=c+3088
F=n
M:aS= *_i32(a,uint32(E))
if aS!=0{goto N
}
ab=F+1
if o!=ab{E=E+4
F=ab
goto M
}
if o==256{goto L
}
goto J
N:ac=F
goto K
p:ak=Fn37930(m,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if ak== -1{e=g
goto c
}
*_u8(a,uint32(b)+102)=uint8(ak)
al=Fn37930(m,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if al== -1{e=g
goto c
}
*_u8(a,uint32(b)+103)=uint8(al)
goto q
r:e=9255521
goto c
g:an=x+1
a2= *_i32(a,uint32(c)+8)
if an!=a2{ao=0
ap=an
goto t
}
f=c
goto b
goto g
}
func Fn2936(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,c,p,j,d,q,e,r,s,t,f,u,g,v,w,k int32
var x,h,y,l,C,i,n,o,z,A,D,E,F,b,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB int32
B=m.G0
c=B-16
m.G0=c
p=56
j= *_i32(a,uint32(l1)+40)
d=int32(uint32(j)>>3)&63
if uint32(d)<uint32(p){q=p
}else{q=120
}
e=q-d
r=e<<3
s=r+j
*_i32(a,uint32(l1)+40)=s
t= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(l1)+44)=t+int32(uint32(e)>>29)+base.B2i32(uint32(s)<uint32(r))
*_i32(a,uint32(c)+8)=j
*_i32(a,uint32(c)+12)=t
f=64-d
if uint32(f)<=uint32(e){u=l1+48
if f!=0{base.MemoryCopy(m,u+d,int32(21276864),f)
}else{}
Fn2935(m,l1,u)
a=m.M
if uint32(d^127)<uint32(e){g=f
for{Fn2935(m,l1,g+21276864)
a=m.M
v=g- -64
if uint32(g+127)<uint32(e){g=v
continue
}
break
break
}
w=v
}else{w=f
}
k=w
x=0
}else{k=0
x=d
}
h=l1+48
y=e-k
if y!=0{base.MemoryCopy(m,x+h,k+21276864,y)
}else{}
l= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l1)+40)=l- -64
C= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(l1)+44)=C+base.B2i32(4294967231<uint32(l))
i=int32(uint32(l)>>3)&63
if 56<=uint32(i){n=64-i
if n!=0{base.MemoryCopy(m,i+h,c+8,n)
}else{}
Fn2935(m,l1,h)
a=m.M
o=n
z=0
}else{o=0
z=i
}
A=8-o
if A!=0{base.MemoryCopy(m,z+h,c+8+o,A)
}else{}
D=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0)+3)=uint8(D)
E=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+2)=uint8(E)
F= *_i32(a,uint32(l1))
b=8
G=int32(uint32(F)>>(uint(b)%32))
*_u8(a,uint32(l0)+1)=uint8(G)
H= *_i32(a,uint32(l1))
*_u8(a,uint32(l0))=uint8(H)
I=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(l0)+7)=uint8(I)
J=int32(*_u16(a,uint32(l1)+6))
*_u8(a,uint32(l0)+6)=uint8(J)
K= *_i32(a,uint32(l1)+4)
L=int32(uint32(K)>>(uint(b)%32))
*_u8(a,uint32(l0)+5)=uint8(L)
N= *_i32(a,uint32(l1)+4)
*_u8(a,uint32(l0)+4)=uint8(N)
O=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(l0)+11)=uint8(O)
P=int32(*_u16(a,uint32(l1)+10))
*_u8(a,uint32(l0)+10)=uint8(P)
Q= *_i32(a,uint32(l1)+8)
R=int32(uint32(Q)>>(uint(b)%32))
*_u8(a,uint32(l0)+9)=uint8(R)
S= *_i32(a,uint32(l1)+8)
*_u8(a,uint32(l0)+8)=uint8(S)
T=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(l0)+15)=uint8(T)
U=int32(*_u16(a,uint32(l1)+14))
*_u8(a,uint32(l0)+14)=uint8(U)
V= *_i32(a,uint32(l1)+12)
W=int32(uint32(V)>>(uint(b)%32))
*_u8(a,uint32(l0)+13)=uint8(W)
X= *_i32(a,uint32(l1)+12)
*_u8(a,uint32(l0)+12)=uint8(X)
Y=int32(*_u8(a,uint32(l1)+19))
*_u8(a,uint32(l0)+19)=uint8(Y)
Z=int32(*_u16(a,uint32(l1)+18))
*_u8(a,uint32(l0)+18)=uint8(Z)
aa= *_i32(a,uint32(l1)+16)
ab=int32(uint32(aa)>>(uint(b)%32))
*_u8(a,uint32(l0)+17)=uint8(ab)
ac= *_i32(a,uint32(l1)+16)
*_u8(a,uint32(l0)+16)=uint8(ac)
ad=int32(*_u8(a,uint32(l1)+23))
*_u8(a,uint32(l0)+23)=uint8(ad)
ae=int32(*_u16(a,uint32(l1)+22))
*_u8(a,uint32(l0)+22)=uint8(ae)
af= *_i32(a,uint32(l1)+20)
ag=int32(uint32(af)>>(uint(b)%32))
*_u8(a,uint32(l0)+21)=uint8(ag)
ah= *_i32(a,uint32(l1)+20)
*_u8(a,uint32(l0)+20)=uint8(ah)
ai=int32(*_u8(a,uint32(l1)+27))
*_u8(a,uint32(l0)+27)=uint8(ai)
aj=int32(*_u16(a,uint32(l1)+26))
*_u8(a,uint32(l0)+26)=uint8(aj)
ak= *_i32(a,uint32(l1)+24)
al=int32(uint32(ak)>>(uint(b)%32))
*_u8(a,uint32(l0)+25)=uint8(al)
am= *_i32(a,uint32(l1)+24)
*_u8(a,uint32(l0)+24)=uint8(am)
an=int32(*_u8(a,uint32(l1)+31))
*_u8(a,uint32(l0)+31)=uint8(an)
ao=int32(*_u16(a,uint32(l1)+30))
*_u8(a,uint32(l0)+30)=uint8(ao)
ap= *_i32(a,uint32(l1)+28)
aq=int32(uint32(ap)>>(uint(b)%32))
*_u8(a,uint32(l0)+29)=uint8(aq)
ar= *_i32(a,uint32(l1)+28)
*_u8(a,uint32(l0)+28)=uint8(ar)
as=int32(*_u8(a,uint32(l1)+35))
*_u8(a,uint32(l0)+35)=uint8(as)
at=int32(*_u16(a,uint32(l1)+34))
*_u8(a,uint32(l0)+34)=uint8(at)
au= *_i32(a,uint32(l1)+32)
av=int32(uint32(au)>>(uint(b)%32))
*_u8(a,uint32(l0)+33)=uint8(av)
aw= *_i32(a,uint32(l1)+32)
*_u8(a,uint32(l0)+32)=uint8(aw)
ax=int32(*_u8(a,uint32(l1)+39))
*_u8(a,uint32(l0)+39)=uint8(ax)
ay=int32(*_u16(a,uint32(l1)+38))
*_u8(a,uint32(l0)+38)=uint8(ay)
az= *_i32(a,uint32(l1)+36)
aA=int32(uint32(az)>>(uint(b)%32))
*_u8(a,uint32(l0)+37)=uint8(aA)
aB= *_i32(a,uint32(l1)+36)
*_u8(a,uint32(l0)+36)=uint8(aB)
base.MemoryFill(m,l1,int32(0),int32(112))
m.G0=c+16
return
}
func Fn3248(m*base.Module,l0 int32,l1 int32){a:=m.M
var ag,a3,j,B,a4,C,a5,a6,ah,ai,a7,D,E,c,a8,a9 int32
var aj,ak,ba,p,b,al,F,bb,am,bc,bd,G,be,an,ao,bf int32
var ap,u,bg,bh,aq,ar,as,H,at,q,g,r,I,au,av,aw int32
var bi,ax,h,bj,bk,bl,ay,J,K,az,aA,bm,aB,bn,L,s int32
var bo,N,O,P,aC,aD,aE,Q,aF,R,aG,S,bp,d,aH,e int32
var T,f,aI,aJ,aK,k,U,v,bq,l,aL,br,bs,aM,bt,aN int32
var V,W,X,Y,aO,bu,Z,aP,aa,i,t,bv,bw,aQ,aR,bx int32
var by,aS,n,w,aT,ab,aU,aV,aW,bz,aX,ac,ad,aY,bA,aZ int32
var a0,x,y,z,A,bB int32
var bC,o,a1,ae,a2,af int64
ag=0
a3=m.G0
j=a3-16
m.G0=j
*_i64(a,uint32(j)+8)=0
B= *_i32(a,uint32(l0)+28)
if uint32(B-5)<=4294967292{goto r
}
C=l0+48
a5=int32(*_u8(a,uint32(l0)+56))
if a5==6{goto s
}
ah=1
ai=Fn11520(m,C,ah)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if ai==0{aZ=C
a0=ah
goto i
}
D=ai
t:E=l0- -64
c= *_i32(a,uint32(D)+16)
a8=int32(*_u8(a,uint32(l0)+72))
if a8==6{goto u
}
aj=2
ak=Fn11520(m,E,aj)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if ak==0{aZ=E
a0=aj
goto i
}
p=ak
v:b= *_i32(a,uint32(p)+16)
al=9844351
if B==2{H=al
goto e
}
F=l0+80
bb=int32(*_u8(a,uint32(l0)+88))
if bb==4{goto w
}
am=3
bc=Fn11526(m,F,j+8,am)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc!=0{goto j
}
x=9
y=F
z=am
A=0
f:Fn11503(m,x,z,0,A,y)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
b:m.G0=j+16
return
r:Fn11502(m,2,4)
a=m.M
a4=m.ExcPending
if a4==0{x=1
y=ag
z=ag
A=0
goto f
}
a:return
i:x=9
y=aZ
z=a0
A=4
goto f
s:a6= *_i32(a,uint32(C))
D=a6
goto t
u:a9= *_i32(a,uint32(E))
p=a9
goto v
e:o= *_i64(a,uint32(j)+8)
if uint64(o-2147483648)<18446744069414584321{goto k
}
at=20
q=D+at
g=p+at
if 0<=o{goto x
}
if uint64(0-o)<=uint64(base.I64_extend_i32_u(c)){goto y
}
k:Fn11511(m,3,9526658,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto b
j:if B!=4{H=al
goto e
}
G=l0+96
be=int32(*_u8(a,uint32(l0)+104))
if be!=6{goto z
}
ap= *_i32(a,uint32(G))
if ap!=0{u=ap
goto l
}
as=0
A:H=as+20
goto e
w:bC= *_i64(a,uint32(F))
*_i64(a,uint32(j)+8)=bC
goto j
m:x=ar
y=G
z=aq
A=16
goto f
l:bg= *_i32(a,uint32(u)+16)
bh=Fn37997(m,u+20)
a=m.M
if bg==bh{as=u
goto A
}
aq=4
ar=9
goto m
z:an=4
ao=Fn11520(m,G,an)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if ao!=0{u=ao
goto l
}
aq=an
ar=9
goto m
g:ad=0
aY=Fn3263(m,q,c,g,b,ac,ad,ad,ad,H)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if 0<=aY{goto B
}
*_i32(a,uint32(l1)+8)=2
goto b
c:if b!=0{goto C
}
D:af=base.I64_extend_i32_s(b)
n:if af<0{ac=r
goto g
}
*_i32(a,uint32(l1)+8)=2
goto b
y:ac=base.I32_wrap_i64(o)
goto g
o: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(aT-q)
goto b
h:if w==0{goto c
}
aT=w
goto o
E:ay=c-r
if uint32(ay)<uint32(b){goto c
}
J=q+c
if base.B2i32(1023<uint32(ay))&base.B2i32(9<=uint32(b))==0{goto F
}
S=0
bp=m.G0
d=bp-1024
m.G0=d
aH=b-1
if uint32(J-h)<=uint32(aH){goto G
}
e=b+1
T= -1024
H:f=d+T
*_i32(a,uint32(f+1052))=e
*_i32(a,uint32(f+1048))=e
*_i32(a,uint32(f+1044))=e
*_i32(a,uint32(f+1040))=e
*_i32(a,uint32(f+1036))=e
*_i32(a,uint32(f+1032))=e
*_i32(a,uint32(f+1028))=e
*_i32(a,uint32(f+1024))=e
aI=T+32
if aI!=0{T=aI
goto H
}
aJ=3
aK=b&aJ
if uint32(aJ)<=uint32(aH){goto I
}
W=S
J:X=b-W
Y=g+W
aO=aK
K:bu=int32(*_u8(a,uint32(Y)))
*_i32(a,uint32(d+bu<<2))=X
Z=1
aP=aO-Z
if aP!=0{X=X-Z
Y=Y+Z
aO=aP
goto K
}
L:aa=J-b
if uint32(aa)<uint32(h){goto M
}
i=h
N:t=0
O:bv=int32(*_u8(a,uint32(g+t)))
bw=int32(*_u8(a,uint32(i+t)))
if bv!=bw{goto P
}
aQ=t+1
if b!=aQ{t=aQ
goto O
}
n=i
d:m.G0=d+1024
w=n
goto h
Q:bk=int32(*_i8(a,uint32(g)))
bl=Fn37982(m,h,bk,c-r)
a=m.M
w=bl
goto h
x:if uint64(base.I64_extend_i32_u(c))<uint64(o){goto k
}
r=base.I32_wrap_i64(o)
if c!=0{goto R
}
S:ae=base.I64_extend_i32_s(c)
p:if ae<0{ac=r
goto g
}
h=q+r
switch b{case 0:w=h
goto h
case 1:goto Q
default:goto E
}
R:I=q
au=c
T:a1= -1
av=int32(*_i8(a,uint32(I)))
if av<0{ae=a1
goto p
}
aw=I+1
if av==13{goto U
}
V:ax=au-1
if ax!=0{I=aw
au=ax
goto T
}
goto S
U:bi=int32(*_u8(a,uint32(aw)))
if bi==10{ae=a1
goto p
}
goto V
F:K=J-b
if uint32(K)<uint32(h){goto c
}
az=b-2
aA=1
bm=int32(*_i8(a,uint32(p)+20))
aB=b-aA
bn=int32(*_u8(a,uint32(g+aB)))
L=h
W:s=Fn37982(m,L,bm,K+aA-L)
a=m.M
if s==0{goto c
}
bo=int32(*_u8(a,uint32(s+aB)))
if bo==bn{goto X
}
Y:aG=s+1
if uint32(aG)<=uint32(K){L=aG
goto W
}
goto c
X:N=0
if az==N{R=N
goto q
}
O=p+21
P=s+1
aC=az
Z:aD=int32(*_u8(a,uint32(O)))
aE=int32(*_u8(a,uint32(P)))
if aD==aE{goto aa
}
R=aD-aE
q:if R==0{aT=s
goto o
}
goto Y
aa:Q=1
aF=aC-Q
if aF!=0{O=O+Q
P=P+Q
aC=aF
goto Z
}
R=N
goto q
G:n=S
goto d
I:k=b
U=S
ab:v=g+U
bq=int32(*_u8(a,uint32(v)))
l=2
*_i32(a,uint32(d+bq<<(uint(l)%32)))=k
aL=1
br=int32(*_u8(a,uint32(v+aL)))
*_i32(a,uint32(d+br<<(uint(l)%32)))=k-aL
bs=int32(*_u8(a,uint32(v+l)))
*_i32(a,uint32(d+bs<<(uint(l)%32)))=k-l
aM=3
bt=int32(*_u8(a,uint32(v+aM)))
*_i32(a,uint32(d+bt<<(uint(l)%32)))=k-aM
aN=4
V=U+aN
if b&-4!=V{k=k-aN
U=V
goto ab
}
if aK==0{goto L
}
W=V
goto J
M:n=0
goto d
ac:n=aR
goto d
P:if b==t{goto ad
}
aR=0
if i==aa{n=aR
goto d
}
bx=int32(*_u8(a,uint32(i+b)))
by= *_i32(a,uint32(d+bx<<2))
aS=i+by
if uint32(aS)<=uint32(aa){i=aS
goto N
}
goto ac
ad:n=i
goto d
C:ab=g
aU=b
ae:a2= -1
aV=int32(*_i8(a,uint32(ab)))
if aV<0{af=a2
goto n
}
aW=ab+1
if aV==13{goto af
}
ag:aX=aU-1
if aX!=0{ab=aW
aU=aX
goto ae
}
goto D
af:bz=int32(*_u8(a,uint32(aW)))
if bz==10{af=a2
goto n
}
goto ag
B: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(aY)
goto b
}
func Fn3879(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,V,D,k,n,E,i,W,F,G,o,p,X,H,I,q int32
var r,Y,J,s,t,u,Z,K,L,v,w,aa,N,e,c,ab int32
var x,y,ac,O,g,h,ad,ae,f,b,P,Q,z,R,l,af int32
var d,ag,ah,ai,aj,S,T,ak,al,am,A,B,an,ao,ap,aq int32
var j,ar,U,as int32
C=0
V=base.B2i32(uint32(l1)<uint32(l2))
if V==C{g=l1
h=C
goto b
}
D=int32(*_u8(a,uint32(l1)))
k=int32(*_u8(a,uint32(D)+uint32(_consts[29])))
if k==255{goto f
}
n=l1+1
E=l2-l1
if uint32(E)<=uint32(l2){goto g
}
i=0
h:if i==1{goto i
}
W=int32(*_u8(a,uint32(n)))
F=int32(*_u8(a,uint32(W)+uint32(_consts[29])))
if F==255{goto j
}
G=2
o=l1+G
p=k<<4|F
if i==G{goto k
}
X=int32(*_u8(a,uint32(o)))
H=int32(*_u8(a,uint32(X)+uint32(_consts[29])))
if H==255{e=p
c=o
goto c
}
I=3
q=l1+I
r=p<<4|H
if i==I{goto l
}
Y=int32(*_u8(a,uint32(q)))
J=int32(*_u8(a,uint32(Y)+uint32(_consts[29])))
if J==255{e=r
c=q
goto c
}
s=4
t=l1+s
u=r<<(uint(s)%32)|J
if i==s{goto m
}
Z=int32(*_u8(a,uint32(t)))
K=int32(*_u8(a,uint32(Z)+uint32(_consts[29])))
if K==255{e=u
c=t
goto c
}
L=5
v=l1+L
w=u<<4|K
if i==L{goto n
}
aa=int32(*_u8(a,uint32(v)))
N=int32(*_u8(a,uint32(aa)+uint32(_consts[29])))
if N==255{e=w
c=v
goto c
}
e=w<<4|N
c=l1+6
c:if uint32(l2)<=uint32(c){goto o
}
ab=int32(*_u8(a,uint32(c)))
x=ab-9
if 23<uint32(x){goto p
}
if int32(1)<<(uint(x)%32)&8388619==0{goto q
}
f=c+1
b=e
a:P= *_i32(a,uint32(l0)+40)
Q= *_i32(a,uint32(l0)+36)
if P-Q<=5{goto r
}
s:d= *_i32(a,uint32(l0)+36)
if base.B2i32(b&2095104!=55296)&base.B2i32(4293853185<=uint32(b-1114112))==0{goto t
}
if uint32(b)<=127{goto u
}
if uint32(b)<=2047{goto v
}
if uint32(b)<=65535{goto w
}
A=63
B=128
an=b&A|B
*_u8(a,uint32(d)+3)=uint8(an)
ao=int32(uint32(b)>>18)|240
*_u8(a,uint32(d))=uint8(ao)
ap=int32(uint32(b)>>6)&A|B
*_u8(a,uint32(d)+2)=uint8(ap)
aq=int32(uint32(b)>>12)&A|B
*_u8(a,uint32(d)+1)=uint8(aq)
j=4
d:ar= *_i32(a,uint32(l0)+36)
U=j+ar
*_i32(a,uint32(l0)+36)=U
as=0
*_u8(a,uint32(U))=uint8(as)
return f
b:if uint32(l1)<uint32(l2){f=g
b=h
goto a
}
ad= *_i32(a,uint32(l0)+4)
Fn3912(m,ad,g,4)
a=m.M
ae=m.ExcPending
if ae!=0{goto e
}
f=g
b=h
goto a
f:f=l1+1
b=D
goto a
g:i=E
goto h
i:g=n
h=k
goto b
j:e=k
c=n
goto c
k:g=o
h=p
goto b
l:g=q
h=r
goto b
m:g=t
h=u
goto b
n:g=v
h=w
goto b
o:f=c
b=e
goto a
p:f=c
b=e
goto a
q:if x!=4{goto x
}
y=c+1
if uint32(l2)<=uint32(y){f=y
b=e
goto a
}
ac=int32(*_u8(a,uint32(c)+1))
if ac==10{goto y
}
O=y
z:f=O
b=e
goto a
x:f=c
b=e
goto a
y:O=c+2
goto z
e:return 0
A: *_i32(a,uint32(l0)+52)=2
return 0
r:z= *_i32(a,uint32(l0)+32)
R=P-z+1024
l=Fn4328(m,z,R)
a=m.M
af=m.ExcPending
if af!=0{goto e
}
if l==0{goto A
}
*_i32(a,uint32(l0)+32)=l
*_i32(a,uint32(l0)+40)=l+R
*_i32(a,uint32(l0)+36)=l+(Q-z)
goto s
t:ag=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
*_u8(a,uint32(d)+2)=uint8(ag)
ah=int32(*(*uint16)(unsafe.Add(a,_consts[28])))
*_u16(a,uint32(d))=uint16(ah)
j=3
goto d
u: *_u8(a,uint32(d))=uint8(b)
j=1
goto d
v:ai=b&63|128
*_u8(a,uint32(d)+1)=uint8(ai)
aj=int32(uint32(b)>>6)|192
*_u8(a,uint32(d))=uint8(aj)
j=2
goto d
w:S=63
T=128
ak=b&S|T
*_u8(a,uint32(d)+2)=uint8(ak)
al=int32(uint32(b)>>12)|224
*_u8(a,uint32(d))=uint8(al)
am=int32(uint32(b)>>6)&S|T
*_u8(a,uint32(d)+1)=uint8(am)
j=3
goto d
}
func Fn4314(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,Q,R,S,c,T,e,U,i,V,W,X,Y,Z,w,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,j,f,ao int32
var k,ap,aq,ar,as,at,x,au,av,aw,ax,ay,y,az,aA,aB int32
var z,l,aC,d,aD,A,B,n,C,aE,aF,D,aG,aH,aI,aJ int32
var aK,o,aL,aM,p,q,aN,aO,E,aP,r,F,aQ,aR,G,H int32
var aS,I,aT,J,K,aU,g,aV,s,aW,aX,aY,aZ,a0,L,a1 int32
var a2,a3,a4,t,a5,a6,N,a7,O,a8,h,a9,u,ba,bb,bc int32
var bd,be,P,bf,bg,bh,bi,bj,bk,v int32
b= *_i32(a,uint32(l0)+28)
Q= *_i32(a,uint32(l1)+40)
if Q==2{goto g
}
aG=int32(*_u8(a,uint32(l0)+32))
if aG==0{goto h
}
Fn4265(m,l0,l1,29)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=1
*_u8(a,uint32(l0)+40)=uint8(aJ)
aK= *_i32(a,uint32(b)+8)
if aK==0{goto e
}
o=0
i:aL= *_i32(a,uint32(b))
aM= *_i32(a,uint32(b)+12)
p=aL+aM*o
q=Fn4289(m,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(l0)+60)=q
if q==0{goto j
}
J=q
k:if J==0{goto l
}
g= *_i32(a,uint32(l0)+28)
aV= *_i32(a,uint32(g)+8)
if aV!=0{goto m
}
n:a2= *_i32(a,uint32(l0)+60)
if a2==0{goto o
}
p:a3= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(a3)+8)=0
a4= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(a4)+144)=3
return 1
b:return v
g:R= *_i32(a,uint32(l1)+36)
if R!=0{goto q
}
r:c=Fn3744(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if c==0{goto s
}
ae= *_i32(a,uint32(l1)+36)
if ae!=0{goto t
}
ak= *_i32(a,uint32(l0)+4)
al= *_i32(a,uint32(ak)+88)
am=Fn4152(m,l1,c,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
j=am
u: *_i32(a,uint32(l0)+60)=j
if j!=0{goto v
}
ay= *_i32(a,uint32(c)+4)
if ay==0{goto w
}
z=1
l= *_i32(a,uint32(c)+4)
if l!=0{goto x
}
C=0
y:aE= *_i32(a,uint32(c)+4)
if C==aE{v=z
goto b
}
aF=int32(*_u8(a,uint32(l0)+32))
if aF!=0{v=z
goto b
}
D=1
*_u8(a,uint32(l0)+32)=uint8(D)
return D
q:Fn4265(m,l0,l1,2)
a=m.M
S=m.ExcPending
if S==0{goto r
}
a:return 0
s: *_i32(a,uint32(l0)+60)=2
e= *_i32(a,uint32(l0)+28)
U= *_i32(a,uint32(e)+8)
if U!=0{goto z
}
A:ab= *_i32(a,uint32(l0)+60)
if ab==0{goto B
}
C:ac= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(ac)+8)=0
ad= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ad)+144)=3
return 1
z:i=0
D:V= *_i32(a,uint32(e))
W= *_i32(a,uint32(e)+12)
X= *_i32(a,uint32(l0)+4)
Y= *_i32(a,uint32(X)+88)
Fn3790(m,V+W*i,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
w=i+1
aa= *_i32(a,uint32(e)+8)
if uint32(w)<uint32(aa){i=w
goto D
}
goto A
B: *_i32(a,uint32(l0)+60)=16
goto C
t:Fn4265(m,l0,l1,2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l0)+4)
ah= *_i32(a,uint32(ag)+88)
ai=Fn4153(m,l1,c,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
j=ai
goto u
v:f= *_i32(a,uint32(l0)+28)
ao= *_i32(a,uint32(f)+8)
if ao!=0{goto E
}
F:av= *_i32(a,uint32(l0)+60)
if av==0{goto G
}
H:aw= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aw)+8)=0
ax= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ax)+144)=3
return 1
E:k=0
I:ap= *_i32(a,uint32(f))
aq= *_i32(a,uint32(f)+12)
ar= *_i32(a,uint32(l0)+4)
as= *_i32(a,uint32(ar)+88)
Fn3790(m,ap+aq*k,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
x=k+1
au= *_i32(a,uint32(f)+8)
if uint32(x)<uint32(au){k=x
goto I
}
goto F
G: *_i32(a,uint32(l0)+60)=16
goto H
w:y= *_i32(a,uint32(b)+8)
if y==0{goto J
}
*_i32(a,uint32(b)+8)=y-1
J:az= *_i32(a,uint32(l0)+4)
aA= *_i32(a,uint32(az)+88)
Fn3790(m,c,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
return 1
x:aC= *_i32(a,uint32(c))
d=0
K:aD=int32(*_u8(a,uint32(d+aC)))
A=aD-9
if 23<uint32(A){n=d
goto f
}
if int32(1)<<(uint(A)%32)&8388635==0{n=d
goto f
}
B=d+1
if l!=B{d=B
goto K
}
n=l
f:C=n
goto y
c:bk= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+48)=bk
v=0
goto b
e:bj=0
*_u8(a,uint32(l0)+40)=uint8(bj)
goto c
L:t=0
M:a5= *_i32(a,uint32(b))
a6= *_i32(a,uint32(b)+12)
N=Fn4273(m,l0,a5+a6*t)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(l0)+60)=N
if N!=0{goto N
}
O=t+1
a8= *_i32(a,uint32(b)+8)
if uint32(O)<uint32(a8){t=O
goto M
}
goto c
h:aH= *_i32(a,uint32(b)+8)
if aH==0{goto c
}
goto L
j:aO=int32(*_u8(a,uint32(l0)+41))
if aO!=1{goto d
}
E= *_i32(a,uint32(p)+4)
if E==0{goto d
}
aP= *_i32(a,uint32(p))
r=aP
F=E
O:aQ=int32(*_u8(a,uint32(r)))
aR=int32(*_u8(a,uint32(aQ)+uint32(_consts[30])))
if aR==2{goto P
}
aS=0
*_u8(a,uint32(l0)+41)=uint8(aS)
d:I=Fn4273(m,l0,p)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l0)+60)=I
J=I
goto k
P:G=1
H=F-G
if H!=0{r=r+G
F=H
goto O
}
goto d
l:K=o+1
aU= *_i32(a,uint32(b)+8)
if uint32(K)<uint32(aU){o=K
goto i
}
goto e
m:s=0
Q:aW= *_i32(a,uint32(g))
aX= *_i32(a,uint32(g)+12)
aY= *_i32(a,uint32(l0)+4)
aZ= *_i32(a,uint32(aY)+88)
Fn3790(m,aW+aX*s,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
L=s+1
a1= *_i32(a,uint32(g)+8)
if uint32(L)<uint32(a1){s=L
goto Q
}
goto n
o: *_i32(a,uint32(l0)+60)=16
goto p
N:h= *_i32(a,uint32(l0)+28)
a9= *_i32(a,uint32(h)+8)
if a9!=0{goto R
}
S:bg= *_i32(a,uint32(l0)+60)
if bg==0{goto T
}
U:bh= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(bh)+8)=0
bi= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bi)+144)=3
return 1
R:u=0
V:ba= *_i32(a,uint32(h))
bb= *_i32(a,uint32(h)+12)
bc= *_i32(a,uint32(l0)+4)
bd= *_i32(a,uint32(bc)+88)
Fn3790(m,ba+bb*u,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
P=u+1
bf= *_i32(a,uint32(h)+8)
if uint32(P)<uint32(bf){u=P
goto V
}
goto S
T: *_i32(a,uint32(l0)+60)=16
goto U
}
func Fn5153(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,O,b,i,e,j,z,c,d,A,P,Q,R,S,T,g int32
var p,U,V,W,k,w,B,X,Y,Z,C,D,q,h,l,E int32
var F,aa,ab,ac,G,H,n,r,s,t,u,v,ad,ae,I,af int32
var ag,J,K,x,L,N,ah,y,ai,aj,ak,al,am,an int32
var o,ao int64
_,_=W,Y
f=0
O=m.G0
b=O-272
m.G0=b
i=f
e=f
j=f
z= -1
c=f
d=f
A=f
d:if z!=1{goto e
}
q=i
h=e
l=j
E=A
f:if E==0{goto g
}
*(*int32)(unsafe.Add(a,_consts[31]))=l
*(*int32)(unsafe.Add(a,_consts[32]))=h
*_i32(a,uint32(b)+252)=c
*_i32(a,uint32(b)+256)=h
*_i32(a,uint32(b)+260)=d
*_i32(a,uint32(b)+264)=q
*_i32(a,uint32(b)+268)=l
ab= *_i32(a,uint32(b)+228)
*_i32(a,uint32(b))=ab+20
Fn13870(m,2,8618191,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
G=0
H=c
h: *(*int32)(unsafe.Add(a,_consts[32]))=h
n=q
r=h
s=l
t=G
u=H
v=d
i: *(*int32)(unsafe.Add(a,_consts[33]))=n
if t!=0{goto j
}
I=2
k: *_i32(a,uint32(l1)+8)=I
*_i32(a,uint32(b)+252)=u
*_i32(a,uint32(b)+256)=r
*_i32(a,uint32(b)+260)=v
*_i32(a,uint32(b)+264)=n
*_i32(a,uint32(b)+268)=s
Fn13768(m,b+208)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
b:m.G0=b+272
return
a:ag=int32(m.ExcTag)
ao=int64(m.ExcVals[0])
m.ExcPending=0
if ag==0{goto l
}
m.ExcPending=1
m:return
e: *_i32(a,uint32(b)+252)=c
*_i32(a,uint32(b)+256)=e
*_i32(a,uint32(b)+260)=d
*_i32(a,uint32(b)+264)=i
*_i32(a,uint32(b)+268)=j
P= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+248
Q=Fn11538(m,P,9223099,b+16)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q== -1{goto b
}
S=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
if S==0{goto n
}
*_i32(a,uint32(b)+252)=c
*_i32(a,uint32(b)+256)=e
*_i32(a,uint32(b)+260)=d
*_i32(a,uint32(b)+264)=i
*_i32(a,uint32(b)+268)=j
g=b+208
p= *_i32(a,uint32(b)+248)
o=0
*_i64(a,uint32(g)+32)=o
*_i64(a,uint32(g)+24)=o
*_i64(a,uint32(g)+16)=o
*_i64(a,uint32(g)+8)=o
*_i64(a,uint32(g))=o
U=int32(*_u8(a,uint32(p)+4))
if U&64==0{goto o
}
p: *_i32(a,uint32(g)+20)=p
W=28088664
k= *(*int32)(unsafe.Add(a,_consts[33]))
*(*int32)(unsafe.Add(a,_consts[33]))=k|16384
w= *(*int32)(unsafe.Add(a,_consts[31]))
if k&32768!=0{goto q
}
Y=28089328
Z= *(*int32)(unsafe.Add(a,_consts[32]))
*(*int32)(unsafe.Add(a,_consts[32]))=b+32
C=b+32
D=b+28
if D==0{goto r
}
*_i32(a,uint32(C)+4)=1
*_i32(a,uint32(C))=D
q=k
h=Z
l=w
E=0
goto f
n: *_i32(a,uint32(b)+256)=e
*_i32(a,uint32(b)+252)=c
*_i32(a,uint32(b)+260)=d
*_i32(a,uint32(b)+264)=i
*_i32(a,uint32(b)+268)=j
Fn13870(m,8,8946677,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
o:V= *_i32(a,uint32(p))
*_i32(a,uint32(p))=V+1
goto p
q: *_i32(a,uint32(b)+256)=e
*_i32(a,uint32(b)+252)=c
*_i32(a,uint32(b)+260)=d
*_i32(a,uint32(b)+264)=k
*_i32(a,uint32(b)+268)=w
B=Fn5245(m,b+208,2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
n=k
r=e
s=w
t=B
u=c
v=B
goto i
r:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(b)+256)=h
*_i32(a,uint32(b)+252)=c
*_i32(a,uint32(b)+260)=d
*_i32(a,uint32(b)+264)=q
*_i32(a,uint32(b)+268)=l
F=Fn5245(m,b+208,2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
G=F
H=F
goto h
j: *_i32(a,uint32(b)+256)=r
*_i32(a,uint32(b)+252)=u
*_i32(a,uint32(b)+260)=v
*_i32(a,uint32(b)+264)=n
*_i32(a,uint32(b)+268)=s
Fn13619(m,t)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b)+256)=r
*_i32(a,uint32(b)+252)=u
*_i32(a,uint32(b)+260)=v
*_i32(a,uint32(b)+264)=n
*_i32(a,uint32(b)+268)=s
Fn11415(m,t)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
I=3
goto k
l:J=int32(ao)
m.G0=b
K= *_i32(a,uint32(J+4))
x= *_i32(a,uint32(J))
L=b+28
N= *_i32(a,uint32(x)+4)
if N==0{goto c
}
if L==0{goto c
}
ah= *_i32(a,uint32(x))
if ah==L{goto s
}
y=0
t:if y!=0{goto u
}
Fn14365(m,x,K)
a=m.M
an=m.ExcPending
if an!=0{goto m
}
base.Wasm_trap_unreachable()
for{}
c:base.Wasm_trap_unreachable()
for{}
s:y=N
goto t
u:ai= *_i32(a,uint32(b)+268)
aj= *_i32(a,uint32(b)+264)
ak= *_i32(a,uint32(b)+260)
al= *_i32(a,uint32(b)+256)
am= *_i32(a,uint32(b)+252)
i=aj
e=al
j=ai
z=y
c=am
d=ak
A=K
goto d
}
func Fn5357(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,C,c,k,D,l,E,F,b,h,G,n,H,I,o,p int32
var q,r,J,K,L,N,s,d,O,t,P,Q,R,i,S,T int32
var U,V,W,u,X,e,f,Y,v,Z,aa,ab,ac,g,ad,ae int32
var af,ag,w,ah,x,ai,aj,ak,al,am,y,an,z,ao,ap,aq int32
var ar,as,at int32
var au,A,B,av,aw,ax,ay int64
_=ak
j=0
C=m.G0
c=C-16
m.G0=c
k=1
D= *_i32(a,uint32(l0)+28)
if D!=k{goto g
}
F= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(F-8))
h=l0+48
G=int32(*_u8(a,uint32(l0)+56))
if G==4{goto h
}
n=1
H=Fn11526(m,h,c+8,n)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H!=0{goto c
}
o=9
p=h
q=n
i:r=0
Fn11503(m,o,q,r,r,p)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
a:m.G0=c+16
return
c:K=int32(*(*uint16)(unsafe.Add(a,_consts[35])))
*_u16(a,uint32(b)+36)=uint16(K)
L= *(*int32)(unsafe.Add(a,_consts[36]))
*_i32(a,uint32(b)+32)=L
N= *_i32(a,uint32(b)+88)
if N!=0{goto j
}
k:i= *_i32(a,uint32(b)+60)
if i==0{goto l
}
A= *_i64(a,uint32(c)+8)
B=A-3
if 16<uint64(B){goto d
}
switch base.I32_wrap_i64(B)-1{case 0,1,2,3,5,6,10,11,14:goto d
case 4:goto m
case 7:goto n
case 8:goto o
case 9:goto p
case 12:goto q
case 13:goto r
case 15:goto s
default:}
ax=int64(*_u8(a,uint32(b)+18))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=ax
goto a
g:l=1
Fn11502(m,l,l)
a=m.M
E=m.ExcPending
if E==0{o=k
p=j
q=j
goto i
}
b:return
h:au= *_i64(a,uint32(h))
*_i64(a,uint32(c)+8)=au
goto c
j:s=0
*_i32(a,uint32(b)+88)=s
d= *_i32(a,uint32(b)+92)
O= *_i32(a,uint32(d))
t=O-1
*_i32(a,uint32(d))=t
if t==s{goto t
}
Q= *_i32(a,uint32(d)+4)
if Q&-1008!=0{goto e
}
Fn13207(m,d)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
e: *_i32(a,uint32(b)+92)=0
goto k
t:Fn13596(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
goto e
l:S= *_i32(a,uint32(l0)+16)
T= *_i32(a,uint32(S)+16)
U= *_i32(a,uint32(T)+4)
*_i32(a,uint32(c))=U+20
Fn13876(m,0,9022203,c)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
goto a
d:an= *_i32(a,uint32(b))
z= *_i32(a,uint32(an)+40)
if z==0{goto u
}
ap=m.T0[z].(func(*base.Module,int32,int64,int32)int32)(m,b,A,l1)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
switch ap+1{case 0:goto v
case 1:goto w
default:goto a
}
r:am=int32(*_u8(a,uint32(b)+16))
if am&32!=0{goto x
}
y=2
y: *_i32(a,uint32(l1)+8)=y
goto a
s:ay=int64(*_u16(a,uint32(b)+38))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=ay
goto a
p:aa=Fn13254(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aa
ac= *_i32(a,uint32(b)+64)
g= *_i32(a,uint32(ac)+4)
ad=int32(*_u8(a,uint32(g)+4))
if ad&64==0{goto z
}
A:Fn11570(m,l1,g)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
ag=int32(*_u8(a,uint32(b)+80))
if ag==0{goto a
}
w=b+72
ah=int32(*_u8(a,uint32(b)+81))
if ah!=0{goto B
}
C:aj= *_i32(a,uint32(l1))
ak=Fn13301(m,aj,w)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
goto a
q:X= *_i32(a,uint32(i))
e= *_i32(a,uint32(i)+4)
f=Fn11462(m,(e+28)&-8)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
v=f+20
if e!=0{goto D
}
E: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
Z=0
*_u8(a,uint32(e+v))=uint8(Z)
goto a
n:aw=int64(*_u8(a,uint32(b)+19))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=aw
goto a
m:av=int64(*_u8(a,uint32(b)+21))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=av
goto a
o:W=int32(*_u8(a,uint32(b)+16))
if W&1!=0{goto F
}
u=2
G: *_i32(a,uint32(l1)+8)=u
goto a
F:u=3
goto G
D:base.MemoryCopy(m,v,X,e)
goto E
z:ae= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ae+1
goto A
B:x= *_i32(a,uint32(w))
ai= *_i32(a,uint32(x))
*_i32(a,uint32(x))=ai+1
goto C
x:y=3
goto y
u:Fn5342(m,b,0,9424061,8584527)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto a
w:Fn5342(m,b,0,9424061,8887115)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto a
v:ar=Fn37990(m,b+32,9432357)
a=m.M
if ar!=0{goto H
}
f: *_i32(a,uint32(l1)+8)=2
goto a
H:Fn5343(m,b,0)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
goto f
goto f
}
func Fn5563(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var g,N,h,q,j,r,O,P,u,Q,R,S,T,U,V,W int32
var f,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al int32
var am,an,ao,ap,k,aq,v,w,b,ar,x,l,y,z,as,at int32
var au,av,aw,A,ax,B,ay,C,az,D,d,s,aA,n,i,aB int32
var E,F,c,aC,o,G,H,aD,aE,aF,aG,aH,I,aI,J,aJ int32
var K,aK,L,e,t,aL,aM,p int32
g=0
N=m.G0
h=N-16
m.G0=h
q= -1
j= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(j)+4)
if r==g{p=q
goto e
}
O=int32(*_u8(a,uint32(l0)+14))
if O&1==0{p=q
goto e
}
if r==0{goto j
}
P=int32(*_u16(a,uint32(r)+144))
u=P
k:if base.I64_extend_i32_s(u)<=l1{goto l
}
S=Fn13254(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l2)+8)=775
*_i32(a,uint32(l2))=S
U=Fn13254(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(h)+8)=775
*_i32(a,uint32(h))=U
W= *_i32(a,uint32(j)+4)
f=base.I32_wrap_i64(l1)
X=Fn23019(m,W,f)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
switch X-1{case 0:goto m
case 1:goto n
case 2:goto f
case 3:goto o
case 4:goto p
default:}
d:k= *_i32(a,uint32(j)+4)
if f<0{d=g
goto b
}
aq=int32(*_u8(a,uint32(k)+152))
if aq&12!=0{d=g
goto b
}
v=int32(*_u16(a,uint32(k)+144))
if uint32(v)<=uint32(f){d=g
goto b
}
w= *_i32(a,uint32(k)+116)
if w==0{d=g
goto b
}
b= *_i32(a,uint32(k))
ar=int32(*_u8(a,uint32(b)+87))
x=40
l=w+v*x+f*x
y=int32(*_u16(a,uint32(l)+16))
z=514
if y&z!=z{goto g
}
as=int32(*_u8(a,uint32(l)+18))
if as!=1{goto g
}
at= *_i32(a,uint32(l)+8)
s=at
q:if s!=0{goto r
}
s:n= *_i32(a,uint32(j)+4)
i=0
if f<i{e=i
goto c
}
aB=int32(*_u8(a,uint32(n)+152))
if aB&12!=0{e=i
goto c
}
E=int32(*_u16(a,uint32(n)+144))
if uint32(E)<=uint32(f){e=i
goto c
}
F= *_i32(a,uint32(n)+116)
if F==0{e=i
goto c
}
c= *_i32(a,uint32(n))
aC=int32(*_u8(a,uint32(c)+87))
o=F+E*120+f*40
G=int32(*_u16(a,uint32(o)+16))
H=514
if G&H!=H{goto h
}
aD=int32(*_u8(a,uint32(o)+18))
if aD!=1{goto h
}
aE= *_i32(a,uint32(o)+8)
t=aE
t:if t!=0{goto u
}
i:Fn11557(m,l2,8577833,5,h)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
p=0
e:m.G0=h+16
return p
j:u=0
goto k
l:Q= *_i32(a,uint32(l0)+64)
Fn5529(m,Q,l0,9121568,325)
a=m.M
R=m.ExcPending
if R==0{p=q
goto e
}
a:return 0
m:am= *(*int32)(unsafe.Add(a,_consts[37]))
an= *_i32(a,uint32(am)+176)
Fn11554(m,l2,8916298,11,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn11550(m,l2,8915958,8,1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto d
f:ai= *(*int32)(unsafe.Add(a,_consts[37]))
aj= *_i32(a,uint32(ai)+120)
Fn11554(m,l2,8916298,11,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn11550(m,l2,8915958,8,2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto d
o:Fn11571(m,h,9138100)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto f
n:ad= *(*int32)(unsafe.Add(a,_consts[37]))
ae= *_i32(a,uint32(ad)+180)
Fn11554(m,l2,8916298,11,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn11550(m,l2,8915958,8,2)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto d
p:Z= *(*int32)(unsafe.Add(a,_consts[37]))
aa= *_i32(a,uint32(Z)+248)
Fn11554(m,l2,8916298,11,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn11550(m,l2,8915958,8,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto d
b:s=d
goto q
g:if y&1!=0{d=g
goto b
}
au=Fn22866(m,l,1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=int32(*_u8(a,uint32(b)+87))
if uint32(aw)<=uint32(ar){d=au
goto b
}
A=0
ax= *_i32(a,uint32(b)+200)
if ax!=0{d=A
goto b
}
B=0
*_i32(a,uint32(b)+296)=B
*_u8(a,uint32(b)+87)=uint8(B)
ay= *_i32(a,uint32(b)+304)
C=ay-1
*_i32(a,uint32(b)+304)=C
if C!=0{goto v
}
az=int32(*_u16(a,uint32(b)+310))
D=az
w: *_u16(a,uint32(b)+308)=uint16(D)
d=A
goto b
v:D=0
goto w
r:Fn11555(m,l2,8916103,16,s)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto s
c:t=e
goto t
h:if G&1!=0{e=i
goto c
}
aF=Fn22866(m,o,1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=int32(*_u8(a,uint32(c)+87))
if uint32(aH)<=uint32(aC){e=aF
goto c
}
I=0
aI= *_i32(a,uint32(c)+200)
if aI!=0{e=I
goto c
}
J=0
*_i32(a,uint32(c)+296)=J
*_u8(a,uint32(c)+87)=uint8(J)
aJ= *_i32(a,uint32(c)+304)
K=aJ-1
*_i32(a,uint32(c)+304)=K
if K!=0{goto x
}
aK=int32(*_u16(a,uint32(c)+310))
L=aK
y: *_u16(a,uint32(c)+308)=uint16(L)
e=I
goto c
x:L=0
goto y
u:Fn11555(m,l2,8952291,5,t)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto i
goto i
}
func Fn6429(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var k,c,b,ad,x,ae,l,af,ag,y,z,ah,A,n,ai,B int32
var aj,o,ak,C,al,p,am,D,an,q,ao,ap,E,F,aq,G int32
var H,I,J,K,L,ar,as,N,O,at,au,av,aw,P,ax,Q int32
var ay,r,R,S,T,d,az,aA,aB,aC,aD,aE,aF,U,aG,V int32
var aH,W,aI,aJ,aK,X,aL,aM,aN,aO,aP,s,t,Y,Z,f int32
var g,h,i,aQ,j int32
var e,aR int64
var aS,u,aa,aT,v,ab,aU,w,ac float64
k=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+56)=k
e=0
*_i64(a,uint32(b)+48)=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
ad=65535
*_u16(a,uint32(b)+6)=uint16(ad)
x= *_i32(a,uint32(l0)+28)
if uint32(x-7)<=4294967293{goto i
}
l=l0+48
af=int32(*_u8(a,uint32(l0)+56))
if af==6{goto j
}
y=1
z=Fn11520(m,l,y)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if z==0{Y=l
Z=y
goto g
}
A=z
k:n=l0- -64
ai=int32(*_u8(a,uint32(l0)+72))
if ai==5{goto l
}
B=2
u=Fn11529(m,n,B)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if base.F64_ne(u,u)!=0{s=n
t=B
goto d
}
aa=u
m:o=l0+80
ak=int32(*_u8(a,uint32(l0)+88))
if ak==5{goto n
}
C=3
v=Fn11529(m,o,C)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if base.F64_ne(v,v)!=0{s=o
t=C
goto d
}
ab=v
o:p=l0+96
am=int32(*_u8(a,uint32(l0)+104))
if am==5{goto p
}
D=4
w=Fn11529(m,p,D)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if base.F64_ne(w,w)!=0{s=p
t=D
goto d
}
ac=w
q:q=l0+112
ao=int32(*_u8(a,uint32(l0)+120))
if ao==6{goto r
}
E=5
F=Fn11520(m,q,E)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if F==0{Y=q
Z=E
goto g
}
G=F
s:H=5
if x==H{goto e
}
I=l0+128
J=7
K=int32(*_u8(a,uint32(l0)+136))
if K!=J{goto t
}
L= *_i32(a,uint32(I))
if L==0{goto e
}
ar=Fn6430(m,L,c+-56)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{j= -1
goto f
}
N= *_i32(a,uint32(b)+40)
if N!=0{goto u
}
O=0
v:at= *_i32(a,uint32(b)+16)
au= *_i32(a,uint32(b)+8)
av= *_i32(a,uint32(b)+12)
aw= *_i32(a,uint32(b)+36)
P=0
ax=int32(*_u8(a,uint32(b)+32))
aR= *_i64(a,uint32(b)+24)
if aR==0{goto w
}
Q=ax|2
x:ay= *_i32(a,uint32(b)+44)
R=base.B2i32(N!=0)
S=O
T=at+(au+av)+base.B2i32(aw!=P)+Q+5
d=ay
y:az=Fn37997(m,l2)
a=m.M
Fn6483(m,c+-16,S+T,l2,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn6526(m,c+-16,A,l1,l5)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn6519(m,c+-16,aa)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn6519(m,c+-16,ab)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn6519(m,c+-16,ac)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn6524(m,c+-16,G)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if l5!=0{goto z
}
U=0
A:Fn6428(m,l1,c+-16,U,c+-56)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if d==0{goto b
}
V= *_i32(a,uint32(d)+4)
if V&64!=0{goto b
}
aH= *_i32(a,uint32(d))
W=aH-1
*_i32(a,uint32(d))=W
if W!=0{goto b
}
if V&128!=0{goto B
}
Fn11415(m,d)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
b:if base.B2i32(l5==0)|(R^1)!=0{goto h
}
aJ=int32(*_u16(a,uint32(l5)))
aK=int32(*_u16(a,uint32(b)+6))
if aJ==aK{goto h
}
X=0
Fn10898(m,X,2,8476347,X)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(b)+48)
Fn11415(m,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
j= -1
f:m.G0=b- -64
return j
c:Fn11503(m,i,h,0,g,f)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
j= -1
goto f
i:Fn11502(m,5,6)
a=m.M
ae=m.ExcPending
if ae==0{f=k
g=0
h=k
i=1
goto c
}
a:return 0
g:f=Y
g=4
h=Z
i=9
goto c
j:ag= *_i32(a,uint32(l))
A=ag
goto k
d:f=s
g=20
h=t
i=9
goto c
l:aS= *_f64(a,uint32(n))
aa=aS
goto m
n:aT= *_f64(a,uint32(o))
ab=aT
goto o
p:aU= *_f64(a,uint32(p))
ac=aU
goto q
r:ap= *_i32(a,uint32(q))
G=ap
goto s
e:r=0
R=r
S=r
T=H
d=r
goto y
t:if K==1{goto e
}
f=I
g=J
h=6
i=9
goto c
u:O=2
goto v
w:Q=P
goto x
z:U=c+ -58
goto A
B:Fn38023(m,d)
a=m.M
goto b
h:aO= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l3))=aO
aP= *_i32(a,uint32(b)+52)
*_i32(a,uint32(l4))=aP
j=0
goto f
}
func Fn7534(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,af,b,r,ag,ah,d,ai,D,e,aj,k,s,t,E,ak int32
var F,g,al,am,an,G,f,ao,l,u,v,H,ap,I,h,aq int32
var ar,as,J,at,K,au,av,aw,ax,ay,L,az,N,O,aA,aB int32
var P,aC,aD,w,aE,x,aF,y,aG,aH,Q,z,aI,A,B,R int32
var n,aJ,aK,aL,S,aM,T,U,V,aN,aO,aP,aQ,i,aR,aS int32
var W,aT,aU,aV,X,Y,o,aW,j,aX,aY,Z,aZ,c int32
var aa,p,ab,ac,q,ad,ae int64
_,_,_=az,aA,aK
C=0
af=m.G0
b=af-48
m.G0=b
if l1==C{goto i
}
r=Fn15434(m,l0,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if r==0{goto h
}
ah= *_i32(a,uint32(r)+12)
if ah!=0{c=r
goto b
}
d=l0
j:ai= *_i32(a,uint32(d)+4)
switch ai-1{case 0:goto k
default:case 4,5,16:goto h
}
c:J= *_i32(a,uint32(d)+20)
if J!=0{d=J
goto j
}
h:at=Fn37997(m,l1)
a=m.M
K=Fn13251(m,27997640,l1,at)
a=m.M
if K!=0{goto l
}
*_i64(a,uint32(b)+8)=0
L=b+47
m:az=27997700
N= *(*int32)(unsafe.Add(a,_consts[38]))
O=N+1
*(*int32)(unsafe.Add(a,_consts[38]))=O
aA=Fn13743(m,b+8,2,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
P= *_i32(a,uint32(b)+8)
aC= *_i32(a,uint32(P)+16)
aD=29550
*_u16(a,uint32(P+aC)+20)=uint16(aD)
w= *_i32(a,uint32(b)+8)
*_i32(a,uint32(w)+16)=2
aa=base.I64_extend_i32_s(O)
if N<= -2{goto n
}
aH=0
*_u8(a,uint32(b)+47)=uint8(aH)
Q=L
q=aa
o:z=Q-1
ad=10
ae=base.I64_div_u_s(q,ad)
aI=base.I32_wrap_i64(q-ae*ad)|48
*_u8(a,uint32(z))=uint8(aI)
if 9<uint64(q){Q=z
q=ae
goto o
}
A=z
p:B=L-A
R= *_i32(a,uint32(w)+16)
n=B+R
aJ= *_i32(a,uint32(b)+12)
if uint32(aJ)<=uint32(n){goto q
}
T=w
U=R
r:if B!=0{goto s
}
t:V= *_i32(a,uint32(b)+8)
*_i32(a,uint32(V)+16)=n
aN=0
*_u8(a,uint32(V+n)+20)=uint8(aN)
aO= *_i32(a,uint32(b)+8)
aP=Fn15433(m,l0,aO+20)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto u
}
aU= *_i32(a,uint32(l0)+32)
aV= *_i32(a,uint32(aU)+12)
X= *_i32(a,uint32(b)+8)
if X!=0{goto v
}
Y=9844351
w:o=Fn15353(m,aV,l1,Y)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
j= *_i32(a,uint32(b)+8)
if j==0{c=o
goto b
}
aX=int32(*_u8(a,uint32(j)+4))
if aX&64!=0{c=o
goto b
}
aY= *_i32(a,uint32(j))
Z=aY-1
*_i32(a,uint32(j))=Z
if Z!=0{c=o
goto b
}
Fn11415(m,j)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
c=o
b:m.G0=b+48
return c
i:c=C
goto b
a:return 0
k:D= *_i32(a,uint32(d)+48)
if D!=0{goto x
}
y:if l0==d{goto c
}
f= *_i32(a,uint32(d)+36)
if f==0{goto c
}
ao= *_i32(a,uint32(f)+12)
if ao==0{goto c
}
l= *_i32(a,uint32(f)+8)
if l==0{goto c
}
if l==l1{goto z
}
if l==0{goto A
}
if l1==0{goto B
}
u=l
v=l1
C:H=int32(*_u8(a,uint32(u)))
ap=int32(*_u8(a,uint32(v)))
if H!=ap{goto D
}
I=1
if H!=0{u=u+I
v=v+I
goto C
}
h=1
d:if h==0{goto c
}
aq= *_i32(a,uint32(f)+12)
ar=Fn15433(m,d,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==f{c=f
goto b
}
goto c
x:e=D
E:aj= *_i32(a,uint32(e)+12)
if aj==0{goto f
}
k= *_i32(a,uint32(e)+8)
if k==0{goto f
}
if k==l1{goto F
}
if k==0{goto G
}
if l1==0{goto H
}
s=k
t=l1
I:E=int32(*_u8(a,uint32(s)))
ak=int32(*_u8(a,uint32(t)))
if E!=ak{goto J
}
F=1
if E!=0{s=s+F
t=t+F
goto I
}
g=1
e:if g==0{goto f
}
al= *_i32(a,uint32(e)+12)
am=Fn15433(m,d,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==e{c=e
goto b
}
f:G= *_i32(a,uint32(e))
if G!=0{e=G
goto E
}
goto y
F:g=1
goto e
G:g=0
goto e
H:g=0
goto e
J:g=0
goto e
z:h=1
goto d
A:h=0
goto d
B:h=0
goto d
D:h=0
goto d
l:au= *_i32(a,uint32(l0)+32)
av= *_i32(a,uint32(au)+12)
aw= *_i32(a,uint32(K))
ax=Fn15353(m,av,l1,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
c=ax
goto b
n:aE=0
*_u8(a,uint32(b)+47)=uint8(aE)
x=b+46
p=0-aa
K:ab=10
ac=base.I64_div_u_s(p,ab)
aF=base.I32_wrap_i64(p-ac*ab)|48
*_u8(a,uint32(x))=uint8(aF)
y=x-1
if 9<uint64(p){x=y
p=ac
goto K
}
aG=45
*_u8(a,uint32(y))=uint8(aG)
A=y
goto p
q:aK=Fn13743(m,b+8,n,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
S= *_i32(a,uint32(b)+8)
aM= *_i32(a,uint32(S)+16)
T=S
U=aM
goto r
s:base.MemoryCopy(m,T+U+20,A,B)
goto t
u:i= *_i32(a,uint32(b)+8)
if i==0{goto g
}
aR=int32(*_u8(a,uint32(i)+4))
if aR&64!=0{goto g
}
aS= *_i32(a,uint32(i))
W=aS-1
*_i32(a,uint32(i))=W
if W!=0{goto g
}
Fn11415(m,i)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
g: *_i64(a,uint32(b)+8)=0
goto m
v:Y=X+20
goto w
}
func Fn7557(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var B,af,b,ag,c,ah,ai,aj,ak,al,am,an,ao,o,C,ap int32
var d,aq,p,ar,D,as,E,q,at,F,au,G,r,av,H,aw int32
var I,s,ax,J,ay,K,t,az,u,aA,L,aB,aC,f,g,h int32
var v,N,O,w,P,Q,aD,R,S,aE,aF,aG,aH,aI,T,U int32
var aJ,aK,i,aL,aM,aN,aO,V,aP,aQ,aR,x,j,aS,W,aT int32
var y,z,X,Y,Z,l,aa,n,ab,aU,A,aV,aW,aX,e,aY int32
var aZ,a0,a1,ac,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,k,bc int32
var bd,ad,be int32
var bf,ae,bg,bh int64
_,_,_,_,_=ai,an,aE,aM,ba
B=0
af=m.G0
b=af-96
m.G0=b
ag= *_i32(a,uint32(l6)+32)
c=Fn15378(m,ag,B,9205761,B)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn15399(m,l6,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if l1==0{goto f
}
ak=int32(*_u8(a,uint32(l1)+8))
switch ak-1{case 0:goto f
default:case 3:goto g
case 5:goto h
case 7:goto i
}
b:if l5!=1{goto c
}
a4= *_i32(a,uint32(l0)+4)
a5= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(b)+88)=0
Fn7537(m,c,a5,a4,b+88)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(b)+88)
a8=Fn7534(m,c,8991167)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=Fn15420(m,c,a8,8922776,a7+20)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
k= *_i32(a,uint32(b)+88)
if k==0{goto c
}
bc=int32(*_u8(a,uint32(k)+4))
if bc&64!=0{goto c
}
bd= *_i32(a,uint32(k))
ad=bd-1
*_i32(a,uint32(k))=ad
if ad!=0{goto c
}
Fn11415(m,k)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
c:m.G0=b+96
return c
a:return 0
i:aR= *_i32(a,uint32(l1))
x= *_i32(a,uint32(aR)+16)
j= *(*int32)(unsafe.Add(a,_consts[39]))
aS=int32(*_u8(a,uint32(j)+16))
if aS&1!=0{goto j
}
Z=x
k:l= *_i32(a,uint32(Z)+8)
aa=base.B2i32(l==j)
if l==j{n=aa
goto e
}
if l!=0{Z=l
goto k
}
n=aa
e:ab=n
l:if ab==0{goto b
}
aU= *_i32(a,uint32(l1))
A= *_i32(a,uint32(aU-8))
if A!=0{goto m
}
e=0
n:if e!=0{goto o
}
Fn13870(m,1,8995921,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
h:V= *_i32(a,uint32(l1))
aP= *_i32(a,uint32(V)+16)
Fn15428(m,c,V+20,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
g:bf= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+32)=bf
o=b+40
ae= *_i64(a,uint32(b+32))
if 18310926899920143615<=uint64(ae-67908586878892801){goto p
}
q: *(*int32)(unsafe.Add(a,_consts[24]))=61
d=0
r:if d==0{goto s
}
t:p=Fn11441(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
D=Fn37822(m,p,64,l2,d)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if D&-65!=0{f=p
g=D
h=64
goto d
}
E=128
q=Fn11463(m,p,E)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
F=Fn37822(m,q,128,l2,d)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if F&-129!=0{f=q
g=F
h=E
goto d
}
G=256
r=Fn11463(m,q,G)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
H=Fn37822(m,r,256,l2,d)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if H&-257!=0{f=r
g=H
h=G
goto d
}
I=512
s=Fn11463(m,r,I)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
J=Fn37822(m,s,512,l2,d)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if J&-513!=0{f=s
g=J
h=I
goto d
}
K=1024
t=Fn11463(m,s,K)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
u=Fn37822(m,t,1024,l2,d)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if u&-1025!=0{f=t
g=u
h=K
goto d
}
L=2048
aB=Fn11463(m,t,L)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
f=aB
g=u
h=L
d:v= *_i32(a,uint32(d)+36)
if v<0{goto u
}
N=43
v: *_i32(a,uint32(b))=N
O=3600
w=base.I32_div_s(v,O)
P=31
Q=w>>(uint(P)%32)
*_i32(a,uint32(b)+4)=w^Q-Q
aD=base.I32_div_s(base.I32_extend16_s(v-w*O),int32(60))
R=base.I32_extend16_s(aD)
S=R>>(uint(P)%32)
*_i32(a,uint32(b)+8)=R^S-S
aE=Fn11088(m,b+24,8,9016093,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(b)+24)
aH= *_i32(a,uint32(b+27))
if aG^976236587|(aH^3158074)!=0{goto w
}
aI=90
*_u16(a,uint32(b)+24)=uint16(aI)
T=1
x:U=T+g
if uint32(h)<=uint32(U){goto y
}
i=f
z:aL=Fn37997(m,i)
a=m.M
aM=Fn37991(m,aL+i,b+24)
a=m.M
Fn15427(m,c,i)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn11415(m,i)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
f:if l5!=1{goto c
}
al=Fn7534(m,c,8991167)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn15420(m,c,al,8796988,8879606)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto c
p:C=0
Fn37816(m,b+72,b+76,C,b+80)
a=m.M
bg=int64(*_i32(a,uint32(o)+36))
ap=Fn37813(m,ae+bg,o)
a=m.M
if C<=ap{d=o
goto r
}
goto q
s:bh= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+16)=bh
Fn13870(m,1,9011775,b+16)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto t
u:N=45
goto v
w:T=6
goto x
y:aJ=Fn11463(m,f,U+1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
i=aJ
goto z
j:W= *_i32(a,uint32(x)+312)
if W==0{goto A
}
aT= *_i32(a,uint32(x)+328)
y=aT
z=W-1
B:X= *_i32(a,uint32(y))
Y=base.B2i32(X==j)
if X==j{n=Y
goto e
}
if z!=0{y=y+4
z=z-1
goto B
}
n=Y
goto e
A:ab=0
goto l
m:aV= *_i32(a,uint32(A)+212)
aW=Fn169(m,l3,l4,A,base.B2i32(aV!=0))
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
e=aW
goto n
o:aY= *_i32(a,uint32(e)+16)
Fn15428(m,c,e+20,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=int32(*_u8(a,uint32(e)+4))
if a0&64!=0{goto b
}
a1= *_i32(a,uint32(e))
ac=a1-1
*_i32(a,uint32(e))=ac
if ac!=0{goto b
}
Fn11415(m,e)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
goto b
}
func Fn7712(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,c,b,W,X,Y,Z,aa,w,x,ab,ac,o,ad,y,ae int32
var af,z,ag,A,ah,B,C,i,ai,D,p,q,E,F,aj,ak int32
var r,G,j,H,I,al,am,k,s,an,J,ao,d,ap,K,L int32
var aq,ar,t,as,at,N,e,au,O,P,av,aw,u,ax,ay,Q int32
var f,az,R,S,aA,aB,v,aC,aD,T,g,aE,U,V,aF,aG int32
var l,aH,aI,aJ int32
var n,aK,aL,aM int64
_=ad
h=0
c=m.G0
b=c+ -64
m.G0=b
W=1
*_u8(a,uint32(b)+47)=uint8(W)
*_i32(a,uint32(b)+40)=h
*_i32(a,uint32(b)+36)=h
*_i32(a,uint32(b)+32)=h
*_i32(a,uint32(b)+28)=h
X= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+-48))=c+ -28
*_i32(a,uint32(c+-44))=c+ -32
*_i32(a,uint32(c+-40))=c+ -36
*_i32(a,uint32(b))=c+ -4
*_i32(a,uint32(b)+4)=c+ -16
*_i32(a,uint32(b)+8)=c+ -17
*_i32(a,uint32(b)+12)=c+ -24
Y=Fn11538(m,X,9602919,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
if Y== -1{goto a
}
aa=int32(*_u8(a,uint32(b)+47))
if aa==1{goto j
}
ad=27997584
n= *_i64(a,uint32(b)+48)
y=0
ae=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if ae&4!=0{goto k
}
A= *(*int32)(unsafe.Add(a,_consts[41]))
ah= *(*int32)(unsafe.Add(a,_consts[42]))
B= *_i32(a,uint32(A+(ah|base.I32_wrap_i64(n))<<2))
if B== -1{p=y
goto b
}
C=B
l:i=C+A
aL= *_i64(a,uint32(i)+16)
if aL!=n{goto d
}
ai= *_i32(a,uint32(i)+24)
if ai!=0{goto d
}
q=i
e:if q==0{goto m
}
E= *_i32(a,uint32(l0)+16)
F=E+32
aj=int32(*_u8(a,uint32(E)+40))
if aj==10{goto n
}
r=F
o:aM= *_i64(a,uint32(b)+48)
*_i64(a,uint32(r))=aM
G=r
p: *_i32(a,uint32(G)+8)=4
j= *_i32(a,uint32(b)+60)
if j==0{goto f
}
H= *_i32(a,uint32(l0)+16)
I=H+48
al=int32(*_u8(a,uint32(H)+56))
if al==10{goto q
}
k=I
r:s= *_i32(a,uint32(j))
an= *_i32(a,uint32(j)+4)
J= *_i32(a,uint32(j)+8)
*_i32(a,uint32(k)+8)=J
*_i32(a,uint32(k)+4)=an
*_i32(a,uint32(k))=s
if J&65280==0{goto f
}
ao= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ao+1
f:d= *_i32(a,uint32(b)+40)
if d==0{goto g
}
ap= *_i32(a,uint32(d)+16)
if ap==0{goto g
}
K= *_i32(a,uint32(l0)+16)
L=K- -64
aq=int32(*_u8(a,uint32(K)+72))
if aq==10{goto s
}
t=L
t: *_i32(a,uint32(t))=d
as=int32(*_u8(a,uint32(d)+4))
if as&64!=0{goto u
}
at= *_i32(a,uint32(d))
*_i32(a,uint32(d))=at+1
N=262
v: *_i32(a,uint32(t)+8)=N
g:e= *_i32(a,uint32(b)+36)
if e==0{goto h
}
au= *_i32(a,uint32(e)+16)
if au==0{goto h
}
O= *_i32(a,uint32(l0)+16)
P=O+80
av=int32(*_u8(a,uint32(O)+88))
if av==10{goto w
}
u=P
x: *_i32(a,uint32(u))=e
ax=int32(*_u8(a,uint32(e)+4))
if ax&64!=0{goto y
}
ay= *_i32(a,uint32(e))
*_i32(a,uint32(e))=ay+1
Q=262
z: *_i32(a,uint32(u)+8)=Q
h:f= *_i32(a,uint32(b)+32)
if f==0{goto i
}
az= *_i32(a,uint32(f)+16)
if az==0{goto i
}
R= *_i32(a,uint32(l0)+16)
S=R+96
aA=int32(*_u8(a,uint32(R)+104))
if aA==10{goto A
}
v=S
B: *_i32(a,uint32(v))=f
aC=int32(*_u8(a,uint32(f)+4))
if aC&64!=0{goto C
}
aD= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aD+1
T=262
D: *_i32(a,uint32(v)+8)=T
i:g= *_i32(a,uint32(b)+28)
if g==0{goto a
}
aE= *_i32(a,uint32(g)+16)
if aE==0{goto a
}
U= *_i32(a,uint32(l0)+16)
V=U+112
aF=int32(*_u8(a,uint32(U)+120))
if aF==10{goto E
}
l=V
F: *_i32(a,uint32(l))=g
aH=int32(*_u8(a,uint32(g)+4))
if aH&64!=0{goto G
}
aI= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aI+1
*_i32(a,uint32(l)+8)=262
a:m.G0=b- -64
return
c:return
m:Fn11511(m,2,8857122,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
goto a
j:w= *_i32(a,uint32(l0)+16)
x=w+32
ab=int32(*_u8(a,uint32(w)+40))
if ab==10{goto H
}
o=x
I: *_i64(a,uint32(o))=999998
G=o
goto p
H:ac= *_i32(a,uint32(x))
o=ac+8
goto I
b:q=p
goto e
k:aK=int64(*(*uint32)(unsafe.Add(a,_consts[43])))
if uint64(n)<uint64(aK){goto J
}
K:q=0
goto e
J:af= *(*int32)(unsafe.Add(a,_consts[41]))
z=af+base.I32_wrap_i64(n)<<4
ag=int32(*_u8(a,uint32(z)+8))
if ag!=0{p=z
goto b
}
goto K
L:p=y
goto b
d:D= *_i32(a,uint32(i)+12)
if D!= -1{C=D
goto l
}
goto L
n:ak= *_i32(a,uint32(F))
r=ak+8
goto o
q:am= *_i32(a,uint32(I))
k=am+8
goto r
s:ar= *_i32(a,uint32(L))
t=ar+8
goto t
u:N=6
goto v
w:aw= *_i32(a,uint32(P))
u=aw+8
goto x
y:Q=6
goto z
A:aB= *_i32(a,uint32(S))
v=aB+8
goto B
C:T=6
goto D
E:aG= *_i32(a,uint32(V))
l=aG+8
goto F
G: *_i32(a,uint32(l)+8)=6
goto a
}
func Fn7932(m*base.Module,l0 int32,l1 int32){a:=m.M
var bc,c,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,w,bo,bp int32
var bq,i,br,L,s,bs,bt,o,d,N,bu,b,O,P,bv,Q int32
var bw,R,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,S,x,T,U int32
var V,W,X,y,z,A,Y,Z,aa,ab,ac,ad,ae,af,e,ag int32
var ah,f,ai,aj,g,ak,al,h,am,an,ao,ap,aq,ar,as,at int32
var au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,B int32
var C,aJ,aK,aL,aM,aN,aO,aP,aQ,D,E,aR,aS,aT,aU,aV int32
var aW,aX,F,G,aY,aZ,a0,a1,a2,a3,H,I,a4,a5,a6,bH int32
var bI,bJ,p,k,bK,t,bL,bM,bN,a7,bO,bP,bQ,bR,bS,bT int32
var bU,bV,bW,q,l,bX,u,bY,bZ,b0,a8,a9,b1,r,n,b2 int32
var v,b3,b4,b5,ba,b6,b7,b8,b9,ca,bb,cb int32
var J,j,cc,K int64
_,_=bp,b9
bc=m.G0
c=bc-80
m.G0=c
bd= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+28))=c+40
*_i32(a,uint32(c+24))=c- -64
*_i32(a,uint32(c+20))=c+44
*_i32(a,uint32(c+16))=c+68
*_i32(a,uint32(c)+12)=c+52
*_i32(a,uint32(c)+8)=c+76
*_i32(a,uint32(c)+4)=c+48
*_i32(a,uint32(c))=c+72
be=Fn11538(m,bd,8543680,c)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be== -1{goto c
}
bi= *_i32(a,uint32(c)+44)
if bi!=24{goto d
}
bl= *_i32(a,uint32(c)+40)
if bl!=32{goto e
}
w= *_i32(a,uint32(c)+48)
if uint32(w+41)<=16{goto f
}
i=Fn11462(m,(w+44)&-8)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
L=w+16
*_i32(a,uint32(i)+16)=L
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
s=i+20
bs= *_i32(a,uint32(c)+72)
bt= *_i32(a,uint32(c)+76)
J=int64(*_u32(a,uint32(c)+52))
o= *_i32(a,uint32(c)+68)
d= *_i32(a,uint32(c)+64)
j=int64(*_u32(a,uint32(c)+48))
if uint64(j)<4294967280{goto g
}
Fn37036(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=c+80
return
a:return
c:bg= *(*int32)(unsafe.Add(a,_consts[15]))
Fn7880(m,bg)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto b
d:bj= *(*int32)(unsafe.Add(a,_consts[44]))
Fn11514(m,bj,3,8840657,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto b
e:bm= *(*int32)(unsafe.Add(a,_consts[44]))
Fn11514(m,bm,4,8838220,0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto b
f:bo= *(*int32)(unsafe.Add(a,_consts[44]))
bp=Fn11970(m,bo,8435638,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto b
h:K= *_i64(a,uint32(c)+56)
if base.B2i32(uint64(K)<=uint64(base.I64_extend_i32_u(L)))&base.B2i32(18446744069414584345<uint64(K-4294967271))==0{goto i
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=i
bb=base.I32_wrap_i64(K)
*_i32(a,uint32(i)+16)=bb
cb=0
*_u8(a,uint32(bb+s))=uint8(cb)
goto b
g:N=c+56
bu=m.G0
b=bu-384
m.G0=b
*_i32(a,uint32(b)+4)=0
O=16
P=12
bv= *_i32(a,uint32(o+P))
Q=8
bw= *_i32(a,uint32(o+Q))
R=4
bx= *_i32(a,uint32(o+R))
by= *_i32(a,uint32(d+28))
bz= *_i32(a,uint32(d+24))
bA= *_i32(a,uint32(d+20))
bB= *_i32(a,uint32(d+O))
bC= *_i32(a,uint32(d+P))
bD= *_i32(a,uint32(d+Q))
bE= *_i32(a,uint32(d+R))
bF= *_i32(a,uint32(o))
bG= *_i32(a,uint32(d))
S=bF
x=bG
T=857760878
U=1634760805
V=2036477234
W=bv
X=bx
y=bC
z=bD
A=bE
Y=by
Z=bz
aa=bB
ab=1797285236
ac=bw
ad=bA
ae=10
j:af=x+U
e=16
ag=base.I32_rotl(S^af,e)
ah=ag+aa
f=12
ai=base.I32_rotl(ah^x,f)
aj=ai+af
g=8
ak=base.I32_rotl(aj^ag,g)
al=ak+ah
h=7
am=base.I32_rotl(al^ai,h)
an=y+ab
ao=base.I32_rotl(W^an,e)
ap=ao+Y
aq=base.I32_rotl(ap^y,f)
ar=aq+an
as=am+ar
at=V+z
au=base.I32_rotl(ac^at,e)
av=au+Z
aw=base.I32_rotl(av^z,f)
ax=aw+at
ay=base.I32_rotl(ax^au,g)
az=base.I32_rotl(as^ay,e)
aA=T+A
aB=base.I32_rotl(X^aA,e)
aC=aB+ad
aD=base.I32_rotl(aC^A,f)
aE=aD+aA
aF=base.I32_rotl(aE^aB,g)
aG=aF+aC
aH=az+aG
aI=base.I32_rotl(aH^am,f)
B=aI+as
C=base.I32_rotl(B^az,g)
aJ=C+aH
aK=base.I32_rotl(ao^ar,g)
aL=aK+ap
aM=base.I32_rotl(aL^aq,h)
aN=aM+ax
aO=base.I32_rotl(aN^aF,e)
aP=aO+al
aQ=base.I32_rotl(aP^aM,f)
D=aQ+aN
E=base.I32_rotl(D^aO,g)
aR=E+aP
aS=av+ay
aT=base.I32_rotl(aS^aw,h)
aU=aT+aE
aV=base.I32_rotl(aU^ak,e)
aW=aV+aL
aX=base.I32_rotl(aW^aT,f)
F=aX+aU
G=base.I32_rotl(F^aV,g)
aY=G+aW
aZ=base.I32_rotl(aD^aG,h)
a0=aZ+aj
a1=base.I32_rotl(a0^aK,e)
a2=a1+aS
a3=base.I32_rotl(a2^aZ,f)
H=a3+a0
I=base.I32_rotl(H^a1,g)
a4=I+a2
a5=ae-1
if a5!=0{S=G
x=base.I32_rotl(aJ^aI,h)
T=F
U=H
V=D
W=I
X=E
y=base.I32_rotl(aR^aQ,h)
z=base.I32_rotl(aY^aX,h)
A=base.I32_rotl(a4^a3,h)
Y=aY
Z=a4
aa=aR
ab=B
ac=C
ad=aJ
ae=a5
goto j
}
*_i32(a,uint32(b+O))=H
*_i32(a,uint32(b+44))=I
*_i32(a,uint32(b+40))=C
*_i32(a,uint32(b+36))=E
*_i32(a,uint32(b+32))=G
*_i32(a,uint32(b+28))=B
*_i32(a,uint32(b+24))=D
*_i32(a,uint32(b+20))=F
a6=16
cc= *_i64(a,uint32(o+a6))
*_i64(a,uint32(b)+8)=cc
Fn37004(m,b- -64,b+4,b+a6)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
Fn36941(m,b+128,b- -64)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=m.G0
p=bJ-16
*_i32(a,uint32(p)+12)=b- -64
k=0
k:bK= *_i32(a,uint32(p)+12)
t=0
*_u8(a,uint32(bK+k))=uint8(t)
bL= *_i32(a,uint32(p)+12)
*_u8(a,uint32(bL+k+1))=uint8(t)
bM= *_i32(a,uint32(p)+12)
*_u8(a,uint32(bM+k+2))=uint8(t)
bN= *_i32(a,uint32(p)+12)
*_u8(a,uint32(bN+k+3))=uint8(t)
a7=k+4
if 64!=a7{k=a7
goto k
}
Fn36942(m,b+128,bt,J)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
Fn36942(m,b+128,26713248,(0-J)&15)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn37005(m,s,bs,j,b+4,b+16)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn36942(m,b+128,s,j)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn36942(m,b+128,26713248,(0-j)&15)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i64(a,uint32(b)+56)=J
Fn36942(m,b+128,b+56,8)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*_i64(a,uint32(b)+56)=j
Fn36942(m,b+128,b+56,8)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn36943(m,b+128,s+base.I32_wrap_i64(j))
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW=m.G0
q=bW-16
*_i32(a,uint32(q)+12)=b+128
l=0
l:bX= *_i32(a,uint32(q)+12)
u=0
*_u8(a,uint32(bX+l))=uint8(u)
bY= *_i32(a,uint32(q)+12)
*_u8(a,uint32(bY+l+1))=uint8(u)
bZ= *_i32(a,uint32(q)+12)
*_u8(a,uint32(bZ+l+2))=uint8(u)
b0= *_i32(a,uint32(q)+12)
*_u8(a,uint32(b0+l+3))=uint8(u)
a8=l+4
if 256!=a8{l=a8
goto l
}
a9=16
b1=m.G0
r=b1-a9
*_i32(a,uint32(r)+12)=b+a9
n=0
m:b2= *_i32(a,uint32(r)+12)
v=0
*_u8(a,uint32(b2+n))=uint8(v)
b3= *_i32(a,uint32(r)+12)
*_u8(a,uint32(b3+n+1))=uint8(v)
b4= *_i32(a,uint32(r)+12)
*_u8(a,uint32(b4+n+2))=uint8(v)
b5= *_i32(a,uint32(r)+12)
*_u8(a,uint32(b5+n+3))=uint8(v)
ba=n+4
if 32!=ba{n=ba
goto m
}
m.G0=b+384
if N!=0{goto n
}
o:goto h
n: *_i64(a,uint32(N))=j+16
goto o
i:Fn11415(m,i)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *(*int32)(unsafe.Add(a,_consts[44]))
b9=Fn11970(m,b8,8435638,0)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto b
goto b
}
func Fn8285(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aZ,a0,b,a1,z,a2,P,s,A,a3,Q,a4,a5,R,t,S int32
var a6,n,o,T,a7,B,U,V,a8,W,a9,X,Y,Z,u,aa int32
var v,ab,ac,ad,ae,af,ag,c,d,ah,ai,aj,ak,al,am,an int32
var ao,f,ba,p,ap,C,aq,ar,as,at,au,e,g,av,aw,h int32
var r,q,ax,ay,az,D,bb,aA,aB,aC,aD,bc,E,F,i,j int32
var aE,bd,G,aF,aG,be,aH,H,aI,bf,aJ,aK,bg,aL,aM,bh int32
var bi,aN,bj,k,I,bk,aO,J,aP,w,x,aQ,bl,bm,aR,K int32
var aS,L,N,aT,bn,bo,aU int32
var y,bp,bq,br,bs,bt,bu,bv,bw,bx,by,aV,l,aW,aX,aY int64
var bz,bA,O,bB int64
_=bz
aZ= *_i32(a,uint32(l0)+24)
a0= *_i32(a,uint32(l0)+16)
b=Fn11462(m,(aZ-int32(uint32(a0^-1)>>30)&1)<<4+80)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
y=0
*_i64(a,uint32(b)+24)=y
*_i64(a,uint32(b)+16)=y
*_i64(a,uint32(b)+8)=y
*_i64(a,uint32(b))=y
z=b+32
Fn13598(m,z,l0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
P=0
*_i32(a,uint32(z)+24)=P
s= *_i32(a,uint32(l0)+24)
if s==P{goto b
}
A=b+64
a3=int32(*_u8(a,uint32(l0)+19))
if a3&2==0{goto g
}
Q= *_i32(a,uint32(l0)+216)
if Q==0{goto g
}
a4= *(*int32)(unsafe.Add(a,_consts[45]))
a5= *_i32(a,uint32(a4+Q))
R=a5
m:t= *_i32(a,uint32(R))
S=t+s<<4
a6=int32(*_u8(a,uint32(l0)))
if a6!=1{goto n
}
Z=s&3
if Z!=0{goto o
}
af=A
ag=t
p:if uint32((s-1)&268435455)<3{goto b
}
c=af
d=ag
q:br= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=br
bs= *_i64(a,uint32(d))
*_i64(a,uint32(c))=bs
ah=24
bt= *_i64(a,uint32(d+ah))
*_i64(a,uint32(c+ah))=bt
ai=16
bu= *_i64(a,uint32(d+ai))
*_i64(a,uint32(c+ai))=bu
aj=40
bv= *_i64(a,uint32(d+aj))
*_i64(a,uint32(c+aj))=bv
ak=32
bw= *_i64(a,uint32(d+ak))
*_i64(a,uint32(c+ak))=bw
al=48
bx= *_i64(a,uint32(d+al))
*_i64(a,uint32(c+al))=bx
am=56
by= *_i64(a,uint32(d+am))
*_i64(a,uint32(c+am))=by
an= -64
ao=d-an
if ao!=S{c=c-an
d=ao
goto q
}
b:if l1==0{goto h
}
if l2==0{goto h
}
aV=0
*_i64(a,uint32(b))=aV
l= *_i64(a,uint32(l1-32))
if aV<l{goto r
}
*_i64(a,uint32(b)+16)= -1
aw=0
*_i32(a,uint32(b)+8)=aw
if l==0{goto c
}
h=aw
r=base.I32_wrap_i64(l)
d:if r==0{goto c
}
q= *_i32(a,uint32(l1-24))
ax=r<<4
ay=16
az=ax-ay
if az&ay!=0{goto s
}
D= *_i32(a,uint32(q))
bb= *_i32(a,uint32(q)+4)
aA= *_i32(a,uint32(q)+8)
*_i32(a,uint32(h)+8)=aA
*_i32(a,uint32(h)+4)=bb
*_i32(a,uint32(h))=D
aB=16
aC=q+aB
aD=h+aB
if aA&65280==0{E=aD
F=aC
goto i
}
bc= *_i32(a,uint32(D))
*_i32(a,uint32(D))=bc+1
E=aD
F=aC
i:if az==0{goto c
}
i=E
j=F
t:aE=4
bd= *_i32(a,uint32(j+aE))
G= *_i32(a,uint32(j))
aF=8
aG= *_i32(a,uint32(j+aF))
*_i32(a,uint32(i+aF))=aG
*_i32(a,uint32(i+aE))=bd
*_i32(a,uint32(i))=G
if aG&65280!=0{goto u
}
v:aH=16
H= *_i32(a,uint32(j+aH))
aI=20
bf= *_i32(a,uint32(j+aI))
aJ=24
aK= *_i32(a,uint32(j+aJ))
*_i32(a,uint32(i+aJ))=aK
*_i32(a,uint32(i+aI))=bf
*_i32(a,uint32(i+aH))=H
if aK&65280!=0{goto w
}
x:aL=32
aM=j+aL
if aM!=q+ax{i=i+aL
j=aM
goto t
}
c:bh= *(*int32)(unsafe.Add(a,_consts[46]))
if l0!=bh{goto j
}
e:return z
a:return 0
g:R=l0+32
goto m
n:n=A
o=t
y:T=4
a7= *_i32(a,uint32(o+T))
B= *_i32(a,uint32(o))
U=8
V= *_i32(a,uint32(o+U))
*_i32(a,uint32(n+U))=V
*_i32(a,uint32(n+T))=a7
*_i32(a,uint32(n))=B
if V&65280!=0{goto z
}
A:W=12
a9= *_i32(a,uint32(o+W))
*_i32(a,uint32(n+W))=a9
X=16
Y=o+X
if Y!=S{n=n+X
o=Y
goto y
}
goto b
z:a8= *_i32(a,uint32(B))
*_i32(a,uint32(B))=a8+1
goto A
o:u=A
aa=Z
v=t
B:bp= *_i64(a,uint32(v)+8)
*_i64(a,uint32(u)+8)=bp
bq= *_i64(a,uint32(v))
*_i64(a,uint32(u))=bq
ab=16
ac=u+ab
ad=v+ab
ae=aa-1
if ae!=0{u=ac
aa=ae
v=ad
goto B
}
af=ac
ag=ad
goto p
j:aN=l0+48
bj= *(*int32)(unsafe.Add(a,_consts[37]))
k= *_i32(a,uint32(bj)+304)
aY= *_i64(a,uint32(k)+8)
if aY==0{goto C
}
O=aY
D:I= *_i32(a,uint32(aN)+16)
bk= *_i32(a,uint32(aN)+12)
aO= *_i32(a,uint32(I+(bk|base.I32_wrap_i64(O))<<2))
if aO== -1{goto E
}
J=aO+I
aP= *_i32(a,uint32(J)+24)
if aP==k{L=J
goto k
}
w=J
x=aP
F:bB= *_i64(a,uint32(w)+16)
if bB!=O{goto f
}
if x==0{goto f
}
aQ= *_i32(a,uint32(x)+16)
bl= *_i32(a,uint32(k)+16)
if aQ!=bl{goto f
}
bm=Fn37983(m,x+20,k+20,aQ)
a=m.M
if bm==0{L=w
goto k
}
f:aR= *_i32(a,uint32(w)+12)
if aR== -1{goto G
}
K=aR+I
aS= *_i32(a,uint32(K)+24)
if aS!=k{w=K
x=aS
goto F
}
L=K
k:N=L
l:aT= *_i32(a,uint32(N))
bn= *_i32(a,uint32(aT)+12)
bo= *(*int32)(unsafe.Add(a,_consts[46]))
if bn!=bo{goto H
}
aU=0
I: *_i32(a,uint32(b)+24)=aU
goto e
h: *_i64(a,uint32(b)+16)= -1
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
bi= *(*int32)(unsafe.Add(a,_consts[46]))
if l0==bi{goto e
}
goto j
r: *_i64(a,uint32(b)+16)= -1
aW=4026531840
if uint64(aW)<=uint64(l){goto J
}
aX=l
K:f=Fn11476(m,base.I32_wrap_i64(aX),16,0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(b)+8)=f
if f==0{goto e
}
*_i64(a,uint32(b))=l
p=base.I32_wrap_i64(l)
if p==0{goto L
}
ap=p&7
if ap!=0{goto M
}
au=f
N:if uint32((p-1)&268435455)<7{h=f
r=p
goto d
}
e=au
O:g=1
*_i32(a,uint32(e+120))=g
*_i32(a,uint32(e+104))=g
*_i32(a,uint32(e+88))=g
*_i32(a,uint32(e+72))=g
*_i32(a,uint32(e+56))=g
*_i32(a,uint32(e+40))=g
*_i32(a,uint32(e+24))=g
*_i32(a,uint32(e+8))=g
av=e+128
if av!=f+p<<4{e=av
goto O
}
h=f
r=p
goto d
J:aX=aW
goto K
L:h=f
r=0
goto d
M:C=f
aq=ap
P:ar=1
*_i32(a,uint32(C+8))=ar
as=C+16
at=aq-ar
if at!=0{C=as
aq=at
goto P
}
au=as
goto N
s:E=h
F=q
goto i
u:be= *_i32(a,uint32(G))
*_i32(a,uint32(G))=be+1
goto v
w:bg= *_i32(a,uint32(H))
*_i32(a,uint32(H))=bg+1
goto x
C:bz=Fn13772(m,k)
a=m.M
bA= *_i64(a,uint32(k)+8)
O=bA
goto D
E:N=0
goto l
G:N=0
goto l
H:aU=aT
goto I
}
func Fn8365(m*base.Module,l0 int32)int32{a:=m.M
var n,ax,b,K,c,ay,az,L,aA,N,aB,aC,o,O,aD,P int32
var aE,aF,d,aG,aH,aI,Q,e,p,R,q,aJ,r,aK,aL,S int32
var aM,s,T,U,V,W,f,t,X,u,aN,v,aO,aP,Y,aQ int32
var w,Z,aa,ab,g,aR,aS,x,aT,ac,aU,ad,aV,aW,h,aX int32
var aY,aZ,ae,i,y,af,z,a0,A,a1,a2,ag,a3,B,ah,ai int32
var aj,ak,j,C,al,D,a4,E,a5,a6,am,a7,F,an,ao,ap int32
var k,a8,a9,aq,l,G,ar,H,ba,I,bb,bc,as,bd,J,at int32
var au,av,aw,be,bf int32
_,_,_,_,_,_,_,_=ay,aG,aK,aO,aX,a1,a5,bb
n=0
ax=m.G0
b=ax-32
m.G0=b
*_i64(a,uint32(b)+24)=0
K= *_i32(a,uint32(l0)+56)
c= *_i32(a,uint32(K)+16)
ay=Fn13743(m,b+24,c,n)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if c!=0{goto d
}
e:aB= *_i32(a,uint32(b)+24)
*_i32(a,uint32(aB)+16)=c
aC= *_i32(a,uint32(l0)+4)
if 0<aC{goto f
}
ac=n
g:aU= *_i32(a,uint32(l0))
ad=aU+ac*40
aV= *_i32(a,uint32(ad)+8)
aW= *_i32(a,uint32(ad)+24)
h=0
aX=Fn13433(m,aV,aW,h,8451107,7,b+8,h,h,h)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=int32(*_u8(a,uint32(b)+16))
switch aZ{case 0:goto h
default:case 3:goto i
}
ak= *_i32(a,uint32(l0)+72)
j= *_i32(a,uint32(ak)+16)
C= *_i32(a,uint32(b)+24)
if C!=0{goto j
}
E=j
k:a5=Fn13743(m,b+24,E,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
am= *_i32(a,uint32(b)+24)
a7= *_i32(a,uint32(am)+16)
F=E
an=am
ao=a7
l:if j==0{k=F
goto b
}
ap=20
base.MemoryCopy(m,an+ao+ap,ak+ap,j)
k=F
b:a8= *_i32(a,uint32(b)+24)
*_i32(a,uint32(a8)+16)=k
Fn13803(m,b+8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
h:aq= *_i32(a,uint32(l0)+76)
l= *_i32(a,uint32(aq)+16)
G= *_i32(a,uint32(b)+24)
if G!=0{goto m
}
I=l
n:bb=Fn13743(m,b+24,I,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
as= *_i32(a,uint32(b)+24)
bd= *_i32(a,uint32(as)+16)
J=I
at=bd
au=as
o:if l!=0{goto p
}
q:aw= *_i32(a,uint32(b)+24)
be=0
*_u8(a,uint32(aw+J)+20)=uint8(be)
*_i32(a,uint32(aw)+16)=J
bf= *_i32(a,uint32(b)+24)
m.G0=b+32
return bf
a:return 0
d:L= *_i32(a,uint32(b)+24)
aA= *_i32(a,uint32(L)+16)
N=20
base.MemoryCopy(m,L+aA+N,K+N,c)
goto e
f:o=24
O=n
r:aD= *_i32(a,uint32(l0))
P=aD+o
aE= *_i32(a,uint32(P-16))
aF= *_i32(a,uint32(P))
d=0
aG=Fn13433(m,aE,aF,d,8451107,7,b+8,d,d,d)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=int32(*_u8(a,uint32(b)+16))
switch aI{case 0:goto s
default:case 3:goto t
}
W= *_i32(a,uint32(l0)+64)
f= *_i32(a,uint32(W)+16)
t= *_i32(a,uint32(b)+24)
if t!=0{goto u
}
v=f
v:aO=Fn13743(m,b+24,v,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Y= *_i32(a,uint32(b)+24)
aQ= *_i32(a,uint32(Y)+16)
w=v
Z=Y
aa=aQ
w:if f==0{g=w
goto c
}
ab=20
base.MemoryCopy(m,Z+aa+ab,W+ab,f)
g=w
c:aR= *_i32(a,uint32(b)+24)
*_i32(a,uint32(aR)+16)=g
Fn13803(m,b+8)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
s:x=O+1
aT= *_i32(a,uint32(l0)+4)
if x<aT{o=o+40
O=x
goto r
}
ac=x
goto g
t:Q= *_i32(a,uint32(l0)+60)
e= *_i32(a,uint32(Q)+16)
p= *_i32(a,uint32(b)+24)
if p!=0{goto x
}
r=e
y:aK=Fn13743(m,b+24,r,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
S= *_i32(a,uint32(b)+24)
aM= *_i32(a,uint32(S)+16)
s=r
T=S
U=aM
z:if e==0{g=s
goto c
}
V=20
base.MemoryCopy(m,T+U+V,Q+V,e)
g=s
goto c
x:R= *_i32(a,uint32(p)+16)
q=R+e
aJ= *_i32(a,uint32(b)+28)
if uint32(q)<uint32(aJ){s=q
T=p
U=R
goto z
}
r=q
goto y
u:X= *_i32(a,uint32(t)+16)
u=X+f
aN= *_i32(a,uint32(b)+28)
if uint32(u)<uint32(aN){w=u
Z=t
aa=X
goto w
}
v=u
goto v
i:ae= *_i32(a,uint32(l0)+68)
i= *_i32(a,uint32(ae)+16)
y= *_i32(a,uint32(b)+24)
if y!=0{goto A
}
A=i
B:a1=Fn13743(m,b+24,A,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
ag= *_i32(a,uint32(b)+24)
a3= *_i32(a,uint32(ag)+16)
B=A
ah=ag
ai=a3
C:if i==0{k=B
goto b
}
aj=20
base.MemoryCopy(m,ah+ai+aj,ae+aj,i)
k=B
goto b
A:af= *_i32(a,uint32(y)+16)
z=af+i
a0= *_i32(a,uint32(b)+28)
if uint32(z)<uint32(a0){B=z
ah=y
ai=af
goto C
}
A=z
goto B
j:al= *_i32(a,uint32(C)+16)
D=al+j
a4= *_i32(a,uint32(b)+28)
if uint32(D)<uint32(a4){F=D
an=C
ao=al
goto l
}
E=D
goto k
m:ar= *_i32(a,uint32(G)+16)
H=ar+l
ba= *_i32(a,uint32(b)+28)
if uint32(H)<uint32(ba){J=H
at=ar
au=G
goto o
}
I=H
goto n
p:av=20
base.MemoryCopy(m,at+au+av,aq+av,l)
goto q
}
func Fn9194(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,S,b,x,y,T,l,U,z,A,V,B,h,W,X,C int32
var D,E,F,G,Y,i,H,e,Z,n,aa,o,d,ab,p,I int32
var J,j,g,k,K,L,q,N,O,r,ac,P,ad,ae,af,ag int32
var c,ah,ai,aj,ak,al,f,am,Q,an,R,s,t,u,v,ao int32
var ap,aq int64
_,_=af,ak
w=0
S=m.G0
b=S-1152
m.G0=b
x= *_i32(a,uint32(l0)+28)
if uint32(x-3)<=4294967293{goto g
}
l=l0+48
U=int32(*_u8(a,uint32(l0)+56))
if U!=6{goto h
}
B= *_i32(a,uint32(l))
if B!=0{h=B
goto e
}
C=0
i:if x==1{i=0
goto c
}
D=int32(*_u8(a,uint32(l0)+72))
if D==3{i=1
goto c
}
E=2
if D!=E{goto j
}
i=0
c:H=0
e=Fn11241(m,C+20,9137603,8,H,H)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if e==0{goto k
}
*_i32(a,uint32(b)+28)=0
*_i64(a,uint32(b)+20)=3285377520
*_i64(a,uint32(b)+12)=1167088121787636990
*_i64(a,uint32(b)+4)= -1167088121787636991
n=Fn11211(m,e,b+128,1024)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if 0<n{goto l
}
P=n
m:if 0<=P{goto n
}
Fn9192(m,b+96,b+4)
a=m.M
ak=Fn11207(m,e,3)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
o: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+1152
return
d:Fn11503(m,s,v,0,u,t)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
g:y=1
Fn11502(m,y,2)
a=m.M
T=m.ExcPending
if T==0{s=y
t=w
u=0
v=w
goto d
}
a:return
f:s=9
t=l
u=16
v=R
goto d
e:W= *_i32(a,uint32(h)+16)
X=Fn37997(m,h+20)
a=m.M
if W==X{C=h
goto i
}
R=1
goto f
h:z=1
A=Fn11520(m,l,z)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if A!=0{h=A
goto e
}
R=z
goto f
p:i=base.B2i32(G!=0)
goto c
j:F=l0- -64
G=Fn11523(m,F,2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if G!=2{goto p
}
s=9
t=F
u=E
v=2
goto d
k: *_i32(a,uint32(l1)+8)=2
goto b
l:o=b+32
d=n
q:ab= *_i32(a,uint32(b)+28)
p= *_i32(a,uint32(b)+24)
I=3
J=p+d<<(uint(I)%32)
*_i32(a,uint32(b)+24)=J
*_i32(a,uint32(b)+28)=ab+int32(uint32(d)>>29)+base.B2i32(uint32(J)<uint32(p))
j=int32(uint32(p)>>(uint(I)%32))&63
g=64-j
if uint32(g)<=uint32(d){goto r
}
q=0
N=j
s:O=d-q
if O!=0{goto t
}
u:r=Fn11211(m,e,b+128,1024)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if 0<r{d=r
goto q
}
P=r
goto m
r:if g!=0{goto v
}
w:Fn9191(m,b+4,o)
a=m.M
if uint32(j^127)<uint32(d){goto x
}
L=g
y:q=L
N=0
goto s
v:base.MemoryCopy(m,j+o,b+128,g)
goto w
x:k=g
z:Fn9191(m,b+4,k+(b+128))
a=m.M
K=k- -64
if uint32(k+127)<uint32(d){k=K
goto z
}
L=K
goto y
t:base.MemoryCopy(m,N+o,b+128+q,O)
goto u
A:f=Fn11441(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(f)+16)=40
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
Q=20
Fn13774(m,f+Q,b+96,Q)
a=m.M
an=0
*_u8(a,uint32(f+60))=uint8(an)
goto b
n:ad=Fn11213(m,e)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn9192(m,b+96,b+4)
a=m.M
af=Fn11207(m,e,3)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if ad==0{goto o
}
if i==0{goto A
}
c=Fn11439(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(c)+16)=20
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
ai=0
*_u8(a,uint32(c)+40)=uint8(ai)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
ap= *_i64(a,uint32(b)+96)
*_i64(a,uint32(c)+20)=ap
aq= *_i64(a,uint32(b)+104)
*_i64(a,uint32(c)+28)=aq
aj= *_i32(a,uint32(b)+112)
*_i32(a,uint32(c)+36)=aj
goto b
}
func Fn10075(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var aV,d,c,aW,aX,aY,Z,aa,aZ,ab,e,a0,A,ac,B,a1 int32
var a2,ad,f,a3,C,ae,t,af,a4,ag,a5,D,a6,a7,ah,g int32
var a8,E,ai,F,a9,ba,aj,h,bb,G,ak,bc,H,u,bd,al int32
var i,be,I,am,bf,J,v,bg,an,j,bh,K,ao,bi,L,w int32
var bj,x,y,bk,ap,bl,b,aq,k,bm,N,ar,as,l,bn,O int32
var at,P,bo,bp,au,n,bq,Q,av,aw,br,ax,o,bs,R,ay int32
var bt,az,bu,aA,p,bv,S,aB,bw,aC,bx,aD,q,by,T,aE int32
var U,aF,bz,bA,r,aG,bB,bC,V,aH,W,aI,bD,s,bE,X int32
var aJ,bF,bG,bH,bI,aK,aL,aM,bJ,bK,z,bL,aN,bM,aO,bN int32
var aP,bO,bP,Y,bQ,aQ,bR,bS int32
var aR,aS,aT,aU int64
aV=m.G0
d=aV-32
m.G0=d
c=Fn38022(m,24)
a=m.M
aR=0
*_i64(a,uint32(c)+4)=aR
*_i32(a,uint32(c))=8964579
*_i64(a,uint32(c)+12)=aR
*_i32(a,uint32(c)+20)=0
if l2==0{goto b
}
*_i32(a,uint32(d)+28)=0
aW=Fn10054(m,l2,d+28)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW!=0{goto m
}
D=Fn9862(m,l2)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7=Fn37997(m,D)
a=m.M
ah=0
g=Fn38022(m,20)
a=m.M
*_i32(a,uint32(g)+4)=8
*_i32(a,uint32(g))=8934998
a8=Fn9952(m,D,a7)
a=m.M
*_i32(a,uint32(g)+16)=ah
*_i32(a,uint32(g)+12)=ah
*_i32(a,uint32(g)+8)=a8
Fn38023(m,D)
a=m.M
E=c+8
n:ai= *_i32(a,uint32(E))
if ai!=0{E=ai+12
goto n
}
*_i32(a,uint32(E))=g
*_i32(a,uint32(d)+16)=l3
F=Fn9949(m,8442666,d+16)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=Fn37997(m,F)
a=m.M
aj=0
h=Fn38022(m,20)
a=m.M
*_i32(a,uint32(h)+4)=6
*_i32(a,uint32(h))=8699416
bb=Fn9952(m,F,ba)
a=m.M
*_i32(a,uint32(h)+16)=aj
*_i32(a,uint32(h)+12)=aj
*_i32(a,uint32(h)+8)=bb
Fn38023(m,F)
a=m.M
G=c+8
o:ak= *_i32(a,uint32(G))
if ak!=0{G=ak+12
goto o
}
*_i32(a,uint32(G))=h
b:if l5!=0{goto p
}
q:if l6!=0{goto r
}
s:if l7!=0{goto t
}
u: *(*int64)(unsafe.Add(a,_consts[47]))=5
b=Fn38022(m,24)
a=m.M
aS=0
*_i64(a,uint32(b)+4)=aS
*_i32(a,uint32(b))=8905105
*_i64(a,uint32(b)+12)=aS
*_i32(a,uint32(b)+20)=0
aq=0
k=Fn38022(m,20)
a=m.M
*_i32(a,uint32(k)+4)=5
*_i32(a,uint32(k))=8565601
bm=Fn9952(m,9413470,24)
a=m.M
*_i32(a,uint32(k)+16)=aq
*_i32(a,uint32(k)+12)=aq
*_i32(a,uint32(k)+8)=bm
N=b+8
v:ar= *_i32(a,uint32(N))
if ar!=0{N=ar+12
goto v
}
*_i32(a,uint32(N))=k
as=0
l=Fn38022(m,20)
a=m.M
*_i32(a,uint32(l)+4)=12
*_i32(a,uint32(l))=8835609
bn=Fn9952(m,8835622,30)
a=m.M
*_i32(a,uint32(l)+16)=as
*_i32(a,uint32(l)+12)=as
*_i32(a,uint32(l)+8)=bn
O=b+8
w:at= *_i32(a,uint32(O))
if at!=0{O=at+12
goto w
}
*_i32(a,uint32(O))=l
P= *(*int32)(unsafe.Add(a,_consts[48]))
if P==0{goto c
}
bo= *(*int32)(unsafe.Add(a,_consts[49]))
if bo==0{goto c
}
bp=Fn37997(m,P)
a=m.M
au=0
n=Fn38022(m,20)
a=m.M
*_i32(a,uint32(n)+4)=7
*_i32(a,uint32(n))=9008392
bq=Fn9952(m,P,bp)
a=m.M
*_i32(a,uint32(n)+16)=au
*_i32(a,uint32(n)+12)=au
*_i32(a,uint32(n)+8)=bq
Q=b+8
x:av= *_i32(a,uint32(Q))
if av!=0{Q=av+12
goto x
}
*_i32(a,uint32(Q))=n
aw= *(*int32)(unsafe.Add(a,_consts[49]))
br=Fn37997(m,aw)
a=m.M
ax=0
o=Fn38022(m,20)
a=m.M
*_i32(a,uint32(o)+4)=14
*_i32(a,uint32(o))=9020201
bs=Fn9952(m,aw,br)
a=m.M
*_i32(a,uint32(o)+16)=ax
*_i32(a,uint32(o)+12)=ax
*_i32(a,uint32(o)+8)=bs
R=b+8
y:ay= *_i32(a,uint32(R))
if ay!=0{R=ay+12
goto y
}
*_i32(a,uint32(R))=o
c:bt= *(*int32)(unsafe.Add(a,_consts[47]))
az= *_i32(a,uint32(bt<<2)+uint32(_consts[50]))
bu=Fn37997(m,az)
a=m.M
aA=0
p=Fn38022(m,20)
a=m.M
*_i32(a,uint32(p)+4)=6
*_i32(a,uint32(p))=8530283
bv=Fn9952(m,az,bu)
a=m.M
*_i32(a,uint32(p)+16)=aA
*_i32(a,uint32(p)+12)=aA
*_i32(a,uint32(p)+8)=bv
S=b+8
z:aB= *_i32(a,uint32(S))
if aB!=0{S=aB+12
goto z
}
*_i32(a,uint32(S))=p
bw= *(*int32)(unsafe.Add(a,_consts[51]))
aC= *_i32(a,uint32(bw<<2)+uint32(_consts[52]))
bx=Fn37997(m,aC)
a=m.M
aD=0
q=Fn38022(m,20)
a=m.M
*_i32(a,uint32(q)+4)=6
*_i32(a,uint32(q))=8711517
by=Fn9952(m,aC,bx)
a=m.M
*_i32(a,uint32(q)+16)=aD
*_i32(a,uint32(q)+12)=aD
*_i32(a,uint32(q)+8)=by
T=b+8
A:aE= *_i32(a,uint32(T))
if aE!=0{T=aE+12
goto A
}
*_i32(a,uint32(T))=q
U=b+12
B:aF= *_i32(a,uint32(U))
if aF!=0{U=aF+16
goto B
}
*_i32(a,uint32(U))=c
if l9==0{goto d
}
bz= *(*int32)(unsafe.Add(a,_consts[54]))
if bz==0{goto d
}
bA= *_i32(a,uint32(l0)+8)
r=Fn38022(m,24)
a=m.M
aT=0
*_i64(a,uint32(r)+4)=aT
*_i32(a,uint32(r))=8880471
*_i64(a,uint32(r)+12)=aT
*_i32(a,uint32(r)+20)=0
aG=0
bB=Fn9983(m,aG,l9,aG,bA)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
V=r+12
C:aH= *_i32(a,uint32(V))
if aH!=0{V=aH+16
goto C
}
*_i32(a,uint32(V))=bB
W=b+12
D:aI= *_i32(a,uint32(W))
if aI!=0{W=aI+16
goto D
}
*_i32(a,uint32(W))=r
d:if l8==0{goto e
}
bD= *(*int32)(unsafe.Add(a,_consts[55]))
if bD==0{goto e
}
s=Fn38022(m,24)
a=m.M
aU=0
*_i64(a,uint32(s)+4)=aU
*_i32(a,uint32(s))=8479533
*_i64(a,uint32(s)+12)=aU
*_i32(a,uint32(s)+20)=0
Fn10076(m,s,l8)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
X=b+12
E:aJ= *_i32(a,uint32(X))
if aJ!=0{X=aJ+16
goto E
}
*_i32(a,uint32(X))=s
e:Fn10068(m,l0,b)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG=m.G0
bH=m.G4
if bG-bH<65536{goto F
}
bI=m.G0
m.G0=bI-32
aK= *_i32(a,uint32(b)+16)
if aK!=0{goto G
}
H:aL= *_i32(a,uint32(b)+12)
if aL!=0{goto I
}
J:aM= *_i32(a,uint32(b)+8)
if aM!=0{goto K
}
L:bJ= *_i32(a,uint32(b)+20)
if bJ!=0{goto M
}
N:z= *_i32(a,uint32(b)+4)
if z!=0{goto O
}
P:Fn38023(m,b)
a=m.M
bM=m.G0
m.G0=bM+32
*(*int32)(unsafe.Add(a,_consts[48]))=0
aO= *(*int32)(unsafe.Add(a,_consts[49]))
if aO!=0{goto Q
}
R: *(*int32)(unsafe.Add(a,_consts[53]))=l9
if l9==0{goto f
}
bN=int32(*_u8(a,uint32(l9)+9))
if bN==0{goto f
}
aP= *_i32(a,uint32(l9))
bO= *_i32(a,uint32(aP))
*_i32(a,uint32(aP))=bO+1
f:Fn10071(m,l0,1)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[53]))
if Y==0{goto g
}
bQ=int32(*_u8(a,uint32(Y)+9))
if bQ==0{goto g
}
aQ= *_i32(a,uint32(Y))
bR= *_i32(a,uint32(aQ))
*_i32(a,uint32(aQ))=bR-1
g: *(*int32)(unsafe.Add(a,_consts[53]))=0
bS=int32(*(*uint8)(unsafe.Add(a,_consts[56])))
m.G0=d+32
return bS
a:return 0
m:aY= *_i32(a,uint32(d)+28)
Z=20
aa=aY+Z
aZ=Fn37997(m,aa)
a=m.M
ab=0
e=Fn38022(m,Z)
a=m.M
*_i32(a,uint32(e)+4)=8
*_i32(a,uint32(e))=8934998
a0=Fn9952(m,aa,aZ)
a=m.M
*_i32(a,uint32(e)+16)=ab
*_i32(a,uint32(e)+12)=ab
*_i32(a,uint32(e)+8)=a0
A=c+8
S:ac= *_i32(a,uint32(A))
if ac!=0{A=ac+12
goto S
}
*_i32(a,uint32(A))=e
*_i32(a,uint32(d))=l3
B=Fn9949(m,8442666,d)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=Fn37997(m,B)
a=m.M
ad=0
f=Fn38022(m,20)
a=m.M
*_i32(a,uint32(f)+4)=6
*_i32(a,uint32(f))=8699416
a3=Fn9952(m,B,a2)
a=m.M
*_i32(a,uint32(f)+16)=ad
*_i32(a,uint32(f)+12)=ad
*_i32(a,uint32(f)+8)=a3
Fn38023(m,B)
a=m.M
C=c+8
T:ae= *_i32(a,uint32(C))
if ae!=0{C=ae+12
goto T
}
*_i32(a,uint32(C))=f
t= *_i32(a,uint32(d)+28)
af= *_i32(a,uint32(t)+4)
if af&64!=0{goto b
}
a4= *_i32(a,uint32(t))
ag=a4-1
*_i32(a,uint32(t))=ag
if ag!=0{goto b
}
if af&128!=0{goto U
}
Fn11415(m,t)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
U:Fn38023(m,t)
a=m.M
goto b
p:bc=Fn37997(m,l5)
a=m.M
H=bc+1
u=Fn38022(m,H)
a=m.M
if u==0{goto h
}
if H==0{goto h
}
base.MemoryCopy(m,u,l5,H)
h:bd=Fn37997(m,u)
a=m.M
al=0
i=Fn38022(m,20)
a=m.M
*_i32(a,uint32(i)+4)=9
*_i32(a,uint32(i))=8715711
be=Fn9952(m,u,bd)
a=m.M
*_i32(a,uint32(i)+16)=al
*_i32(a,uint32(i)+12)=al
*_i32(a,uint32(i)+8)=be
Fn38023(m,u)
a=m.M
I=c+8
V:am= *_i32(a,uint32(I))
if am!=0{I=am+12
goto V
}
*_i32(a,uint32(I))=i
goto q
r:bf=Fn37997(m,l6)
a=m.M
J=bf+1
v=Fn38022(m,J)
a=m.M
if v==0{goto i
}
if J==0{goto i
}
base.MemoryCopy(m,v,l6,J)
i:bg=Fn37997(m,v)
a=m.M
an=0
j=Fn38022(m,20)
a=m.M
*_i32(a,uint32(j)+4)=4
*_i32(a,uint32(j))=8984818
bh=Fn9952(m,v,bg)
a=m.M
*_i32(a,uint32(j)+16)=an
*_i32(a,uint32(j)+12)=an
*_i32(a,uint32(j)+8)=bh
Fn38023(m,v)
a=m.M
K=c+8
W:ao= *_i32(a,uint32(K))
if ao!=0{K=ao+12
goto W
}
*_i32(a,uint32(K))=j
goto s
t:bi=Fn37997(m,l7)
a=m.M
L=bi+1
w=Fn38022(m,L)
a=m.M
if w==0{goto j
}
if L==0{goto j
}
base.MemoryCopy(m,w,l7,L)
j:bj=Fn37997(m,w)
a=m.M
x=Fn38022(m,16)
a=m.M
*_i64(a,uint32(x)+4)=1
y= *_i32(a,uint32(c)+4)
if y!=0{goto X
}
Y: *_i32(a,uint32(x)+12)=bj
*_i32(a,uint32(x))=w
*_i32(a,uint32(c)+4)=x
bl=Fn38006(m,w,9357596)
a=m.M
if bl!=0{goto Z
}
aa:goto u
X:bk= *_i32(a,uint32(y)+4)
if bk==0{goto k
}
ap= *_i32(a,uint32(y))
if ap==0{goto k
}
Fn38023(m,ap)
a=m.M
k:Fn38023(m,y)
a=m.M
goto Y
Z: *_i32(a,uint32(x)+8)=1
goto aa
F:base.Wasm_trap_unreachable()
for{}
G:Fn9997(m,aK)
a=m.M
goto H
I:Fn9997(m,aL)
a=m.M
goto J
K:Fn9998(m,aM)
a=m.M
goto L
M:bK= *_i32(a,uint32(b))
Fn38023(m,bK)
a=m.M
goto N
O:bL= *_i32(a,uint32(z)+4)
if bL==0{goto l
}
aN= *_i32(a,uint32(z))
if aN==0{goto l
}
Fn38023(m,aN)
a=m.M
l:Fn38023(m,z)
a=m.M
goto P
Q:Fn38023(m,aO)
a=m.M
*(*int32)(unsafe.Add(a,_consts[49]))=0
goto R
}
func Fn10943(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var q,an,b,K,ao,L,ap,aq,ar,as,l,r,s,N,at,O int32
var P,t,c,d,au,Q,av,u,aw,e,ax,ay,R,S,az,aA int32
var v,aB,w,aC,f,aD,aE,aF,T,aG,aH,U,g,aI,aJ,x int32
var y,z,V,aK,W,X,A,h,i,aL,Y,aM,Z,B int32
var n,C,D,aa,ab,ac,aN,ad,aO,E,F,G,j,o,H,ae int64
var af,aP,ag,ah,ai,I,aj,aQ,ak,p,J,k,al,am int64
_,_,_,_,_=ap,ax,aD,aF,aI
q=0
n=0
an=m.G0
b=an-1104
m.G0=b
*_i32(a,uint32(b)+76)=q
*_i32(a,uint32(b)+32)=q
K=Fn14043(m,l0,3,b+32)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
L=4
*_i32(a,uint32(b)+16)=K|L
ap=Fn14043(m,l0,L,b+16)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn14018(m,l0,l1,l2)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{g=q
goto b
}
l= *(*int32)(unsafe.Add(a,_consts[24]))
*_i32(a,uint32(b)+76)=l
if l6!=0{goto i
}
j:if l!=26{goto k
}
if l3!=0{goto l
}
if l4==0{F=n
G=n
j=n
o=n
goto e
}
C= *_i64(a,uint32(l4)+8)
D= *_i64(a,uint32(l4))
u=b+56
aw=m.G0
e=aw-16
m.G0=e
if u!=0{goto m
}
n:m.G0=e+16
aN= *_i64(a,uint32(b)+56)
ad=D+aN
aO= *_i64(a,uint32(b)+64)
E=C+aO
if E<1000000{F=D
G=C
j=ad
o=E
goto e
}
F=D
G=C
j=ad+1
o=E-1000000
e:H=F
ae=G
o:af=1000
aP=base.I64_div_s(ae,af)
if base.B2i32(l4!=0)&base.B2i32(uint64(H)<2147483)!=0{goto p
}
R= -1
f: *_i32(a,uint32(b)+84)=12291
*_i32(a,uint32(b)+80)=l0
S=Fn14047(m,b+80,1,R)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA=int32(*_i16(a,uint32(b)+86))
if 0<S{goto q
}
v=S
r:if 0<=v{goto s
}
aB= *(*int32)(unsafe.Add(a,_consts[24]))
if aB!=27{goto t
}
if l4==0{goto f
}
w=b+40
aC=m.G0
f=aC-16
m.G0=f
if w!=0{goto u
}
v:m.G0=f+16
I= *_i64(a,uint32(b)+40)
if I==j{goto w
}
if j<=I{goto g
}
aQ= *_i64(a,uint32(b)+48)
ak=aQ
x:p=o-ak
if p<0{goto y
}
J=p
z:k=j-I+p>>63
aF=base.B2i32(k<0)
if k<0{goto A
}
al=J
B:if k<0{goto C
}
am=k
D:H=am
ae=al
goto o
a:return 0
c:m.G0=b+1104
return B
d:B= -1
goto c
h: *_i32(a,uint32(l5))=Z
goto d
b:if l3==0{goto E
}
F:x= *_i32(a,uint32(b)+76)
if l6!=0{goto G
}
H:if x==0{B=g
goto c
}
if l5==0{goto d
}
y=b+80
z=Fn37789(m,x)
a=m.M
V=Fn37997(m,z)
a=m.M
if 1024<=uint32(V){goto I
}
W=V+1
if W!=0{goto J
}
K:X=0
L:if X!=0{goto M
}
A=y
N:h=Fn37997(m,A)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
Y=i+20
if h!=0{goto O
}
P:aM=0
*_u8(a,uint32(Y+h))=uint8(aM)
Z=i
goto h
i: *_i32(a,uint32(l6))=l
goto j
k:if l5==0{goto d
}
r=b+80
s=Fn37789(m,l)
a=m.M
N=Fn37997(m,s)
a=m.M
if 1024<=uint32(N){goto Q
}
O=N+1
if O!=0{goto R
}
S:P=0
T:if P!=0{goto U
}
t=r
V:c=Fn37997(m,t)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
Q=d+20
if c!=0{goto W
}
X:av=0
*_u8(a,uint32(Q+c))=uint8(av)
Z=d
goto h
Q:base.MemoryCopy(m,r,s,int32(1023))
at=0
*_u8(a,uint32(b+1103))=uint8(at)
P=68
goto T
R:base.MemoryCopy(m,r,s,O)
goto S
U:t=8646096
goto V
W:base.MemoryCopy(m,Q,t,c)
goto X
l:B=0
goto c
m: *_i64(a,uint32(e)+8)=0
ax=Fn37745(m,0,1000,e+8)
a=m.M
aa= *_i64(a,uint32(e)+8)
ab=1000000000
ac=base.I64_div_u_s(aa,ab)
*_i64(a,uint32(u))=ac
ay=base.I32_div_u_s(base.I32_wrap_i64(aa-ac*ab),int32(1000))
*_i64(a,uint32(u)+8)=base.I64_extend_i32_u(ay)
goto n
g: *_i32(a,uint32(b)+76)=73
g=0
goto b
s:if v==0{goto Y
}
T=4
*_i32(a,uint32(b)+72)=T
aG=Fn14029(m,l0,2147483647,T,b+76,b+72)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG!=0{goto Z
}
U=0
aa:g=U
goto b
p:R=base.I32_wrap_i64(H*af+aP)
goto f
q:v=aA
goto r
t:g= -1
goto b
u: *_i64(a,uint32(f)+8)=0
aD=Fn37745(m,0,1000,f+8)
a=m.M
ag= *_i64(a,uint32(f)+8)
ah=1000000000
ai=base.I64_div_u_s(ag,ah)
*_i64(a,uint32(w))=ai
aE=base.I32_div_u_s(base.I32_wrap_i64(ag-ai*ah),int32(1000))
*_i64(a,uint32(w)+8)=base.I64_extend_i32_u(aE)
goto v
w:aj= *_i64(a,uint32(b)+48)
if aj<o{ak=aj
goto x
}
goto g
y:J=p+1000000
goto z
A:al=J-1000000
goto B
C:am=k+1
goto D
Y: *_i32(a,uint32(b)+76)=73
g=0
goto b
Z:U= -1
goto aa
E: *_i32(a,uint32(b))=K
aI=Fn14043(m,l0,4,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto F
G: *_i32(a,uint32(l6))=x
goto H
I:base.MemoryCopy(m,y,z,int32(1023))
aK=0
*_u8(a,uint32(b+1103))=uint8(aK)
X=68
goto L
J:base.MemoryCopy(m,y,z,W)
goto K
M:A=8646096
goto N
O:base.MemoryCopy(m,Y,A,h)
goto P
}
func Fn11350(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,cG,an,cH,F,b,e,cI,cJ,ao,cK,cL,cM,cN,cO,z int32
var K,cP,g,k,cQ,cR,L,ap,N,aq,ar,as,at,O,au,av int32
var aw,ax,ay,az,aA,aB,aC,P,l,aD,aE,aF,aG,aH,aI,aJ int32
var aK,aL,aM,aN,aO,A,aP,aQ,aR,aS,cS,aT,aU,Q,aV,n int32
var R,aW,cT,aX,S,aY,cU,aZ,T,a0,o,a1,cV,a2,cW,a3 int32
var a4,a5,a6,cX,c,f,G,cY,cZ,a7,c0,c1,c2,c3,c4,B int32
var U,c5,h,p,c6,c7,V,a8,W,a9,ba,bb,bc,X,bd,be int32
var bf,bg,bh,bi,bj,bk,bl,Y,q,bm,bn,bo,bp,bq,br,bs int32
var bt,bu,bv,bw,bx,C,by,bz,bA,bB,c8,bC,bD,Z,bE,r int32
var aa,bF,c9,bG,ab,bH,da,bI,ac,bJ,s,bK,bL,db,bM,bN int32
var bO,bP,dc,d,dd,H,bQ,de,df,bR,dg,dh,di,dj,dk,D int32
var ad,dl,i,t,dm,dn,ae,bS,af,bT,bU,bV,bW,ag,bX,bY int32
var bZ,b0,b1,b2,b3,b4,b5,ah,u,b6,b7,b8,b9,ca,cb,cc int32
var cd,ce,cf,cg,ch,E,ci,cj,ck,cl,do,cm,cn,ai,co,v int32
var aj,cp,dp,cq,ak,cr,dq,cs,al,ct,w,cu,cv,dr,cw,cx int32
var cy,cz,ds,j,cA,cB,am,cC,cD,I,cE,J,cF,x int32
y=1612824704
cG=int32(*_u8(a,uint32(l0)+25))
if cG!=0{x=y
goto d
}
an= *_i32(a,uint32(l0)+32)
if an!=2{goto h
}
if l1==0{x=y
goto d
}
i:cH=int32(*_u8(a,uint32(l1)+21))
if cH&16!=0{x=y
goto d
}
F= *_i32(a,uint32(l0)+36)
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l1)+36)
if e!=0{goto j
}
ao=0
k:cK=int32(*_u8(a,uint32(F)+25))
if cK==1{goto l
}
a4= -486539265
a5= *_i32(a,uint32(l1)+44)
if a5==0{c=a4
f=e
goto a
}
a6= *_i32(a,uint32(ao))
if a6<0{c=a4
f=e
goto a
}
cX= *_i32(a,uint32(a5+a6*40))
c=cX
f=e
a:G= *_i32(a,uint32(l0)+40)
if f!=0{goto m
}
a7=0
n:c0=int32(*_u8(a,uint32(G)+25))
if c0==1{goto o
}
bN= -486539265
bO= *_i32(a,uint32(l1)+44)
if bO==0{d=bN
goto b
}
bP= *_i32(a,uint32(a7))
if bP<0{d=bN
goto b
}
dc= *_i32(a,uint32(bO+bP*40))
d=dc
b:dd= *_i32(a,uint32(l0)+32)
if dd==3{goto p
}
cA=0
q:if d&64!=0{goto r
}
cB=1073741952
s:if c&64!=0{goto t
}
am=1073741952
u:cC=am|32768
if cA&1!=0{goto v
}
cD=am
w:if(c|d)&96!=0{goto x
}
I=cD
y:if d&991!=0{goto z
}
cE=I
A:if c&991!=0{goto B
}
J=I
C:if J&114688!=0{goto D
}
cF=J
E:x=cF
d:return x
h:if l1==0{x=y
goto d
}
if an==3{goto i
}
x=y
goto d
j:cI= *_i32(a,uint32(b)+68)
cJ=base.I32_div_s(F-cI,int32(28))
ao=e+cJ*36
goto k
l:cL=int32(*_u8(a,uint32(b)+7))
if cL&2!=0{goto F
}
cN= *_i32(a,uint32(b)+124)
cO= *_i32(a,uint32(F)+4)
z=cN+cO<<4
G:K=int32(*_u8(a,uint32(z)+8))
switch K-7{case 0:goto H
default:case 4:c= -521143298
f=e
goto a
}
a2=int32(1)<<(uint(K)%32)
cW=int32(*_u8(a,uint32(z)+9))
if cW!=0{c=a2
f=e
goto a
}
if K==6{goto I
}
a3=a2
J:c=a3
f=e
goto a
F:cM= *_i32(a,uint32(F)+4)
z=cM
goto G
H:cP=int32(*_u8(a,uint32(z)+9))
if cP!=0{goto K
}
g= -2147483520
L:k= *_i32(a,uint32(z))
cQ= *_i32(a,uint32(k)+24)
if cQ==0{goto M
}
cR=int32(*_u8(a,uint32(k)+8))
if cR&4!=0{goto N
}
aO= *_i32(a,uint32(k)+20)
if aO==0{o=g
goto e
}
A= *_i32(a,uint32(k)+16)
aP=aO<<5
aQ=32
aR=aP-aQ
if aR&aQ!=0{goto O
}
aS=int32(*_u8(a,uint32(A)+8))
if aS!=0{goto P
}
aU=g
Q:Q=aU
aV=A+32
R:if aR==0{o=Q
goto e
}
n=aV
R=Q
S:aW=int32(*_u8(a,uint32(n+8)))
if aW!=0{goto T
}
S=R
U:aY=int32(*_u8(a,uint32(n+40)))
if aY!=0{goto V
}
T=S
W:a0=n- -64
if a0!=A+aP{n=a0
R=T
goto S
}
o=T
e:a1=o
X:cV= *_i32(a,uint32(l1)+36)
c=a1
f=cV
goto a
K:g= -1073741696
goto L
M:a1=g|536870912
goto X
N:L=g|2097152
ap= *_i32(a,uint32(k)+20)
if ap==0{o=L
goto e
}
N= *_i32(a,uint32(k)+16)
aq=4
ar=ap<<(uint(aq)%32)
as=ar-16
at=(int32(uint32(as)>>(uint(aq)%32))+1)&3
if at==0{goto Y
}
O=N
au=at<<4
av=L
Z:aw=int32(*_u8(a,uint32(O+8)))
if aw!=0{goto aa
}
ax=0
ab:ay=ax|av
az=16
aA=O+az
aB=au-az
if aB!=0{O=aA
au=aB
av=ay
goto Z
}
aC=aA
P=ay
ac:if uint32(as)<48{o=P
goto e
}
l=aC
aD=P
ad:aE=int32(*_u8(a,uint32(l+56)))
if aE!=0{goto ae
}
aF=0
af:aG=int32(*_u8(a,uint32(l+40)))
if aG!=0{goto ag
}
aH=0
ah:aI=int32(*_u8(a,uint32(l+24)))
if aI!=0{goto ai
}
aJ=0
aj:aK=int32(*_u8(a,uint32(l+8)))
if aK!=0{goto ak
}
aL=0
al:aM=aF|(aH|(aJ|(aL|aD)))
aN=l- -64
if aN!=N+ar{l=aN
aD=aM
goto ad
}
o=aM
goto e
Y:aC=N
P=L
goto ac
aa:ax=int32(1024)<<(uint(aw)%32)
goto ab
ae:aF=int32(1024)<<(uint(aE)%32)
goto af
ag:aH=int32(1024)<<(uint(aG)%32)
goto ah
ai:aJ=int32(1024)<<(uint(aI)%32)
goto aj
ak:aL=int32(1024)<<(uint(aK)%32)
goto al
O:Q=g
aV=A
goto R
P:cS= *_i32(a,uint32(A)+24)
if cS!=0{goto am
}
aT=4194304
an:aU=int32(int64(int32(1024)<<(uint(aS)%32))|int64(aT))|g
goto Q
am:aT=8388608
goto an
T:cT= *_i32(a,uint32(n+24))
if cT!=0{goto ao
}
aX=4194304
ap:S=int32(int64(int32(1024)<<(uint(aW)%32))|int64(aX))|R
goto U
ao:aX=8388608
goto ap
V:cU= *_i32(a,uint32(n+56))
if cU!=0{goto aq
}
aZ=4194304
ar:T=int32(int64(int32(1024)<<(uint(aY)%32))|int64(aZ))|S
goto W
aq:aZ=8388608
goto ar
I:a3= -2147483584
goto J
m:cY= *_i32(a,uint32(b)+68)
cZ=base.I32_div_s(G-cY,int32(28))
a7=f+cZ*36
goto n
o:c1=int32(*_u8(a,uint32(b)+7))
if c1&2!=0{goto as
}
c3= *_i32(a,uint32(b)+124)
c4= *_i32(a,uint32(G)+4)
B=c3+c4<<4
at:U=int32(*_u8(a,uint32(B)+8))
switch U-7{case 0:goto au
default:case 4:d= -521143298
goto b
}
bL=int32(1)<<(uint(U)%32)
db=int32(*_u8(a,uint32(B)+9))
if db!=0{d=bL
goto b
}
if U==6{goto av
}
bM=bL
aw:d=bM
goto b
au:c5=int32(*_u8(a,uint32(B)+9))
if c5!=0{goto ax
}
h= -2147483520
ay:p= *_i32(a,uint32(B))
c6= *_i32(a,uint32(p)+24)
if c6==0{goto az
}
c7=int32(*_u8(a,uint32(p)+8))
if c7&4!=0{goto aA
}
bx= *_i32(a,uint32(p)+20)
if bx==0{s=h
goto f
}
C= *_i32(a,uint32(p)+16)
by=bx<<5
bz=32
bA=by-bz
if bA&bz!=0{goto aB
}
bB=int32(*_u8(a,uint32(C)+8))
if bB!=0{goto aC
}
bD=h
aD:Z=bD
bE=C+32
aE:if bA==0{s=Z
goto f
}
r=bE
aa=Z
aF:bF=int32(*_u8(a,uint32(r+8)))
if bF!=0{goto aG
}
ab=aa
aH:bH=int32(*_u8(a,uint32(r+40)))
if bH!=0{goto aI
}
ac=ab
aJ:bJ=r- -64
if bJ!=C+by{r=bJ
aa=ac
goto aF
}
s=ac
f:bK=s
aK:d=bK
goto b
as:c2= *_i32(a,uint32(G)+4)
B=c2
goto at
ax:h= -1073741696
goto ay
az:bK=h|536870912
goto aK
aA:V=h|2097152
a8= *_i32(a,uint32(p)+20)
if a8==0{s=V
goto f
}
W= *_i32(a,uint32(p)+16)
a9=4
ba=a8<<(uint(a9)%32)
bb=ba-16
bc=(int32(uint32(bb)>>(uint(a9)%32))+1)&3
if bc==0{goto aL
}
X=W
bd=bc<<4
be=V
aM:bf=int32(*_u8(a,uint32(X+8)))
if bf!=0{goto aN
}
bg=0
aO:bh=bg|be
bi=16
bj=X+bi
bk=bd-bi
if bk!=0{X=bj
bd=bk
be=bh
goto aM
}
bl=bj
Y=bh
aP:if uint32(bb)<48{s=Y
goto f
}
q=bl
bm=Y
aQ:bn=int32(*_u8(a,uint32(q+56)))
if bn!=0{goto aR
}
bo=0
aS:bp=int32(*_u8(a,uint32(q+40)))
if bp!=0{goto aT
}
bq=0
aU:br=int32(*_u8(a,uint32(q+24)))
if br!=0{goto aV
}
bs=0
aW:bt=int32(*_u8(a,uint32(q+8)))
if bt!=0{goto aX
}
bu=0
aY:bv=bo|(bq|(bs|(bu|bm)))
bw=q- -64
if bw!=W+ba{q=bw
bm=bv
goto aQ
}
s=bv
goto f
aL:bl=W
Y=V
goto aP
aN:bg=int32(1024)<<(uint(bf)%32)
goto aO
aR:bo=int32(1024)<<(uint(bn)%32)
goto aS
aT:bq=int32(1024)<<(uint(bp)%32)
goto aU
aV:bs=int32(1024)<<(uint(br)%32)
goto aW
aX:bu=int32(1024)<<(uint(bt)%32)
goto aY
aB:Z=h
bE=C
goto aE
aC:c8= *_i32(a,uint32(C)+24)
if c8!=0{goto aZ
}
bC=4194304
a0:bD=int32(int64(int32(1024)<<(uint(bB)%32))|int64(bC))|h
goto aD
aZ:bC=8388608
goto a0
aG:c9= *_i32(a,uint32(r+24))
if c9!=0{goto a1
}
bG=4194304
a2:ab=int32(int64(int32(1024)<<(uint(bF)%32))|int64(bG))|aa
goto aH
a1:bG=8388608
goto a2
aI:da= *_i32(a,uint32(r+56))
if da!=0{goto a3
}
bI=4194304
a4:ac=int32(int64(int32(1024)<<(uint(bH)%32))|int64(bI))|ab
goto aJ
a3:bI=8388608
goto a4
av:bM= -2147483584
goto aw
p:H= *_i32(a,uint32(l0)+44)
bQ= *_i32(a,uint32(l1)+36)
if bQ!=0{goto a5
}
bR=0
a6:dg=int32(*_u8(a,uint32(H)+25))
if dg==1{goto a7
}
cx= -486539265
cy= *_i32(a,uint32(l1)+44)
if cy==0{j=cx
goto c
}
cz= *_i32(a,uint32(bR))
if cz<0{j=cx
goto c
}
ds= *_i32(a,uint32(cy+cz*40))
j=ds
c:cA=base.B2i32(j&96!=0)
goto q
a5:de= *_i32(a,uint32(b)+68)
df=base.I32_div_s(H-de,int32(28))
bR=bQ+df*36
goto a6
a7:dh=int32(*_u8(a,uint32(b)+7))
if dh&2!=0{goto a8
}
dj= *_i32(a,uint32(b)+124)
dk= *_i32(a,uint32(H)+4)
D=dj+dk<<4
a9:ad=int32(*_u8(a,uint32(D)+8))
switch ad-7{case 0:goto ba
default:case 4:j= -521143298
goto c
}
cv=int32(1)<<(uint(ad)%32)
dr=int32(*_u8(a,uint32(D)+9))
if dr!=0{j=cv
goto c
}
if ad==6{goto bb
}
cw=cv
bc:j=cw
goto c
a8:di= *_i32(a,uint32(H)+4)
D=di
goto a9
ba:dl=int32(*_u8(a,uint32(D)+9))
if dl!=0{goto bd
}
i= -2147483520
be:t= *_i32(a,uint32(D))
dm= *_i32(a,uint32(t)+24)
if dm==0{goto bf
}
dn=int32(*_u8(a,uint32(t)+8))
if dn&4!=0{goto bg
}
ch= *_i32(a,uint32(t)+20)
if ch==0{w=i
goto g
}
E= *_i32(a,uint32(t)+16)
ci=ch<<5
cj=32
ck=ci-cj
if ck&cj!=0{goto bh
}
cl=int32(*_u8(a,uint32(E)+8))
if cl!=0{goto bi
}
cn=i
bj:ai=cn
co=E+32
bk:if ck==0{w=ai
goto g
}
v=co
aj=ai
bl:cp=int32(*_u8(a,uint32(v+8)))
if cp!=0{goto bm
}
ak=aj
bn:cr=int32(*_u8(a,uint32(v+40)))
if cr!=0{goto bo
}
al=ak
bp:ct=v- -64
if ct!=E+ci{v=ct
aj=al
goto bl
}
w=al
g:cu=w
bq:j=cu
goto c
bd:i= -1073741696
goto be
bf:cu=i|536870912
goto bq
bg:ae=i|2097152
bS= *_i32(a,uint32(t)+20)
if bS==0{w=ae
goto g
}
af= *_i32(a,uint32(t)+16)
bT=4
bU=bS<<(uint(bT)%32)
bV=bU-16
bW=(int32(uint32(bV)>>(uint(bT)%32))+1)&3
if bW==0{goto br
}
ag=af
bX=bW<<4
bY=ae
bs:bZ=int32(*_u8(a,uint32(ag+8)))
if bZ!=0{goto bt
}
b0=0
bu:b1=b0|bY
b2=16
b3=ag+b2
b4=bX-b2
if b4!=0{ag=b3
bX=b4
bY=b1
goto bs
}
b5=b3
ah=b1
bv:if uint32(bV)<48{w=ah
goto g
}
u=b5
b6=ah
bw:b7=int32(*_u8(a,uint32(u+56)))
if b7!=0{goto bx
}
b8=0
by:b9=int32(*_u8(a,uint32(u+40)))
if b9!=0{goto bz
}
ca=0
bA:cb=int32(*_u8(a,uint32(u+24)))
if cb!=0{goto bB
}
cc=0
bC:cd=int32(*_u8(a,uint32(u+8)))
if cd!=0{goto bD
}
ce=0
bE:cf=b8|(ca|(cc|(ce|b6)))
cg=u- -64
if cg!=af+bU{u=cg
b6=cf
goto bw
}
w=cf
goto g
br:b5=af
ah=ae
goto bv
bt:b0=int32(1024)<<(uint(bZ)%32)
goto bu
bx:b8=int32(1024)<<(uint(b7)%32)
goto by
bz:ca=int32(1024)<<(uint(b9)%32)
goto bA
bB:cc=int32(1024)<<(uint(cb)%32)
goto bC
bD:ce=int32(1024)<<(uint(cd)%32)
goto bE
bh:ai=i
co=E
goto bk
bi:do= *_i32(a,uint32(E)+24)
if do!=0{goto bF
}
cm=4194304
bG:cn=int32(int64(int32(1024)<<(uint(cl)%32))|int64(cm))|i
goto bj
bF:cm=8388608
goto bG
bm:dp= *_i32(a,uint32(v+24))
if dp!=0{goto bH
}
cq=4194304
bI:ak=int32(int64(int32(1024)<<(uint(cp)%32))|int64(cq))|aj
goto bn
bH:cq=8388608
goto bI
bo:dq= *_i32(a,uint32(v+56))
if dq!=0{goto bJ
}
cs=4194304
bK:al=int32(int64(int32(1024)<<(uint(cr)%32))|int64(cs))|ak
goto bp
bJ:cs=8388608
goto bK
bb:cw= -2147483584
goto bc
r:cB=1073856640
goto s
t:am=cB
goto u
v:cD=cC
goto w
x:I=cC
goto y
z:cE=I|16384
goto A
B:J=cE
goto C
D:cF=J|2097152
goto E
}
func Fn12368(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,K,L,b,u,N,O,P,v,Q,w,i,f,R,S,T int32
var U,V,W,X,Y,Z,x,aa,ab,g,c,ac,y,ad,k,ae int32
var af,ag,ah,ai,l,aj,ak,al,am,an,n,ao,z,ap,A,aq int32
var ar,as,j,B,C,at,au,d,av,o,D,aw,ax,e,ay,az int32
var aA,aB,aC,aD,h,aE,p,aF,aG,q,E,aH,aI,aJ,r,aK int32
var F,aL,G,aM,aN,aO,aP,aQ,aR,aS,s,aT,H,aU,I,aV int32
var aW,aX,t int32
_,_=W,aC
J=m.G0
K=m.G4
if J-K<65536{goto p
}
L=m.G0
b=L-32
m.G0=b
*_i32(a,uint32(l0))=l1
u= *_i32(a,uint32(l1)+44)
N=int32(*_u8(a,uint32(l1)+25))
if N!=1{goto c
}
O=int32(*_u8(a,uint32(l1)+26))
switch O{case 0:goto q
case 1:goto g
default:}
c:x=Fn12088(m,b+20,u,2,l1,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if x==0{goto h
}
ab= *_i32(a,uint32(b)+20)
g=x
c=ab
i:ac=int32(*_u8(a,uint32(c)+5))
if ac&28==0{goto j
}
y= *(*int32)(unsafe.Add(a,_consts[57]))
if y==0{goto r
}
k=y
s:ae= *_i32(a,uint32(c)+20)
if k==ae{goto t
}
af=int32(*_u8(a,uint32(c)+5))
if af&8==0{goto u
}
ag= *_i32(a,uint32(c)+32)
ah= *_i32(a,uint32(ag)+20)
ai=Fn13547(m,ah,k)
a=m.M
l=ai
k:if l!=0{goto j
}
Fn12056(m,c,8411317)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=int32(*_u8(a,uint32(l1)+27))
if ak&6!=0{goto v
}
w:am=int32(*_u8(a,uint32(l1)+53))
if am&6==0{goto d
}
an= *_i32(a,uint32(l1)+32)
n=l0+an
ao=int32(*_u8(a,uint32(n)+9))
if ao==0{goto d
}
z= *_i32(a,uint32(n))
ap= *_i32(a,uint32(z))
A=ap-1
*_i32(a,uint32(z))=A
if A!=0{goto d
}
aq= *_i32(a,uint32(n))
Fn13802(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d:as= *_i32(a,uint32(l0))
t=as
l:m.G0=b+32
return t
p:base.Wasm_trap_unreachable()
for{}
h:aP=int32(*_u8(a,uint32(l1)+27))
if aP&6!=0{goto x
}
y:aR=int32(*_u8(a,uint32(l1)+53))
if aR&6==0{goto e
}
aS= *_i32(a,uint32(l1)+32)
s=l0+aS
aT=int32(*_u8(a,uint32(s)+9))
if aT==0{goto e
}
H= *_i32(a,uint32(s))
aU= *_i32(a,uint32(H))
I=aU-1
*_i32(a,uint32(H))=I
if I!=0{goto e
}
aV= *_i32(a,uint32(s))
Fn13802(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
e:aX= *_i32(a,uint32(l0))
t=aX
goto l
g:Q= *_i32(a,uint32(l0)+40)
w=Q+u
i= *_i32(a,uint32(w+4))
if i==0{goto c
}
f= *_i32(a,uint32(w+8))
R=int32(*_u8(a,uint32(i)+8))
if R!=0{g=i
c=f
goto i
}
S= *_i32(a,uint32(f)+28)
if S&33554431==0{g=i
c=f
goto i
}
T= *_i32(a,uint32(f)+20)
U= *_i32(a,uint32(T)+4)
V= *_i32(a,uint32(f)+8)
W=Fn11837(m,V,b+28,b+24,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(b))=U
Y= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+4)=Y
Fn13876(m,0,8726332,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto h
q:P= *_i32(a,uint32(l1)+8)
v=1
if uint32(v)<uint32(P&15-v){goto c
}
goto g
a:return 0
j:j= *_i32(a,uint32(l1)+32)
B=int32(*_u8(a,uint32(l1)+53))
if B&6!=0{goto z
}
switch B-1{case 0:goto A
default:d=0
case 7:goto B
}
b:av=int32(*_u8(a,uint32(g)+8))
if av!=10{e=g
goto m
}
o= *_i32(a,uint32(g))
D=o+8
aw= *_i32(a,uint32(o)+24)
if aw==0{e=D
goto m
}
Fn12339(m,o,d,l1,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
h=D
n:aE=int32(*_u8(a,uint32(l1)+27))
if aE==0{goto o
}
p= *_i32(a,uint32(h))
aF= *_i32(a,uint32(h)+4)
aG= *_i32(a,uint32(l1)+12)
q=l0+aG
E= *_i32(a,uint32(h)+8)
*_i32(a,uint32(q)+8)=E
*_i32(a,uint32(q)+4)=aF
*_i32(a,uint32(q))=p
if E&65280==0{goto o
}
aH= *_i32(a,uint32(p))
*_i32(a,uint32(p))=aH+1
o:aI=int32(*_u8(a,uint32(l1)+53))
if aI&6==0{goto f
}
aJ= *_i32(a,uint32(l1)+32)
r=l0+aJ
aK=int32(*_u8(a,uint32(r)+9))
if aK==0{goto f
}
F= *_i32(a,uint32(r))
aL= *_i32(a,uint32(F))
G=aL-1
*_i32(a,uint32(F))=G
if G!=0{goto f
}
aM= *_i32(a,uint32(r))
Fn13802(m,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
f:aO= *_i32(a,uint32(l0))
t=aO+56
goto l
r:ad=Fn12017(m)
a=m.M
k=ad
goto s
t:l=1
goto k
u:l=0
goto k
v:al= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+al)+8)=0
goto w
z:d=l0+j
goto b
B:C=l0+j
at=int32(*_u8(a,uint32(C)+8))
if at!=0{d=C
goto b
}
Fn12090(m,j,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
d=28089048
goto b
A:d=j
goto b
m:ay= *_i32(a,uint32(c)+28)
if ay&33554431!=0{goto C
}
aA= *_i32(a,uint32(l1)+16)
aB= *_i32(a,uint32(aA<<2)+uint32(_consts[58]))
aC=m.T0[aB].(func(*base.Module,int32,int32,int32)int32)(m,e,e,d)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
h=e
goto n
C:Fn12358(m,c,e,d,l1,l0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
h=e
goto n
x:aQ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aQ)+8)=0
goto y
}
func Fn12759(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Q,R,S,d,T,U,j,u,v,V,g,k,W,b,w,X int32
var Y,Z,c,aa,ab,ac,ad,ae,af,x,ag,ah,ai,aj,ak,l int32
var al,y,am,z,an,ao,ap,A,aq,ar,n,as,B,at,C,au int32
var av,aw,ax,ay,o,az,D,aA,E,aB,aC,aD,p,aE,F,aF int32
var G,aG,aH,q,aI,aJ,H,aK,h,aL,aM,I,aN,aO,aP,r int32
var J,i,aQ,K,aR,aS,L,N,O,s,aT,t,aU,aV,e,P int32
var aW,f int32
Q=m.G0
R=m.G4
if Q-R<65536{goto k
}
S=m.G0
d=S-16
m.G0=d
*_i32(a,uint32(l0))=l1
T= *_i32(a,uint32(l1)+4)
U= *_i32(a,uint32(l1)+8)
j=l0+U
u=int32(*_u8(a,uint32(j)+8))
if u!=6{goto l
}
g=j
m:k=l0+T
W=int32(*_u8(a,uint32(k)+8))
if W!=8{goto n
}
b= *_i32(a,uint32(k))
*_i32(a,uint32(d)+12)=b
w= *_i32(a,uint32(b)+16)
X= *_i32(a,uint32(g))
Y= *_i32(a,uint32(b)+20)
Z= *_i32(a,uint32(Y)+60)
c=m.T0[Z].(func(*base.Module,int32,int32,int32)int32)(m,d+12,X,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if c!=0{goto o
}
ab= *(*int32)(unsafe.Add(a,_consts[15]))
if ab==0{goto p
}
q:af= *_i32(a,uint32(b))
x=af-1
*_i32(a,uint32(b))=x
if x==0{goto r
}
s:ah= *_i32(a,uint32(l0))
f=ah
b:m.G0=d+16
return f
k:base.Wasm_trap_unreachable()
for{}
o:p= *_i32(a,uint32(d)+12)
if p==b{goto d
}
aE= *_i32(a,uint32(p))
F=1
*_i32(a,uint32(p))=aE+F
aF= *_i32(a,uint32(b))
G=aF-F
*_i32(a,uint32(b))=G
if G!=0{goto d
}
Fn13596(m,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
d:aH=int32(*_u8(a,uint32(c)))
if aH!=2{goto e
}
q= *_i32(a,uint32(c)+36)
if q&1!=0{goto t
}
H=q
u:if H!=0{goto e
}
Fn12102(m,c)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
e:h= *_i32(a,uint32(d)+12)
aL=int32(*_u8(a,uint32(c)+4))
if aL&16==0{goto v
}
aM= *_i32(a,uint32(h))
I=aM-1
*_i32(a,uint32(h))=I
if I!=0{goto f
}
Fn13596(m,h)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *(*int32)(unsafe.Add(a,_consts[15]))
if aO==0{goto f
}
aP= *_i32(a,uint32(l0))
f=aP
goto b
n:Fn12754(m,k,g)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l1)+4)
o=l0+ay
az=int32(*_u8(a,uint32(o)+9))
if az==0{goto g
}
D= *_i32(a,uint32(o))
aA= *_i32(a,uint32(D))
E=aA-1
*_i32(a,uint32(D))=E
if E!=0{goto g
}
aB= *_i32(a,uint32(o))
Fn13802(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
g:aD= *_i32(a,uint32(l0))
f=aD
goto b
c:A=0
Fn13876(m,A,8850268,A)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l1)+4)
n=l0+ar
as=int32(*_u8(a,uint32(n)+9))
if as==0{goto h
}
B= *_i32(a,uint32(n))
at= *_i32(a,uint32(B))
C=at-1
*_i32(a,uint32(B))=C
if C!=0{goto h
}
au= *_i32(a,uint32(n))
Fn13802(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
h:aw= *_i32(a,uint32(l0))
f=aw
goto b
w:Fn12086(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *(*int32)(unsafe.Add(a,_consts[15]))
if aj==0{goto c
}
ak= *_i32(a,uint32(l1)+4)
l=l0+ak
al=int32(*_u8(a,uint32(l)+9))
if al==0{goto i
}
y= *_i32(a,uint32(l))
am= *_i32(a,uint32(y))
z=am-1
*_i32(a,uint32(y))=z
if z!=0{goto i
}
an= *_i32(a,uint32(l))
Fn13802(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
i:ap= *_i32(a,uint32(l0))
f=ap
goto b
l:switch u{case 0:goto w
default:goto c
case 10:}
v= *_i32(a,uint32(j))
V=int32(*_u8(a,uint32(v)+16))
if V!=6{goto c
}
g=v+8
goto m
a:return 0
p:ac= *_i32(a,uint32(b)+16)
ad= *_i32(a,uint32(g))
Fn12076(m,ac,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto q
r:Fn13596(m,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto s
t:aI= *(*int32)(unsafe.Add(a,_consts[45]))
aJ= *_i32(a,uint32(aI+q))
H=aJ
goto u
j:i= *_i32(a,uint32(l1)+16)
aQ= *_i32(a,uint32(c)+44)
K=i+aQ+3
aR=int32(*_u8(a,uint32(c)))
if aR!=1{goto x
}
O=K
y:s=O<<4
aT= *(*int32)(unsafe.Add(a,_consts[59]))
t= *(*int32)(unsafe.Add(a,_consts[60]))
if uint32(aT-t)<uint32(s){goto z
}
*(*int32)(unsafe.Add(a,_consts[60]))=t+s
e=t
P=r
A: *_i32(a,uint32(e)+28)=i
*_i32(a,uint32(e)+24)=P
*_i32(a,uint32(e)+16)=J
*_i32(a,uint32(e)+12)=c
aW= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=e
*_i32(a,uint32(e)+32)=aW
f=l1+28
goto b
v:r=2097928
J=h
goto j
f: *_i32(a,uint32(d)+12)=w
r=0
J=w
goto j
x:aS= *_i32(a,uint32(c)+60)
L= *_i32(a,uint32(c)+20)
if uint32(L)<uint32(i){goto B
}
N=i
C:O=aS+K-N
goto y
B:N=L
goto C
z:aU=Fn12045(m,s)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
e=aU
P=r|262144
goto A
}
func Fn12837(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,I,J,h,b,K,L,N,O,e,i,P,g,Q,R,n int32
var S,o,T,p,U,V,W,X,Y,Z,q,aa,ab,ac,r,ad int32
var ae,s,f,t,af,u,ag,v,ah,ai,w,j,aj,ak,al,c int32
var x,am,y,z,an,ao,A,ap,aq,ar,as,at,au,d,av,B int32
var aw,C,ax,D,ay,E,F,az,aA,k,aB,G,l int32
var aC int64
_,_,_,_=ab,al,an,aq
H=m.G0
I=m.G4
if H-I<65536{goto h
}
J=m.G0
h=J-16
m.G0=h
b= *_i32(a,uint32(l0)+4)
*(*int32)(unsafe.Add(a,_consts[31]))=b
K= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0))=l1
L= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(l0)+4)=L
N=int32(*_u8(a,uint32(l1)+27))
if N!=0{goto i
}
e=h
j: *_i32(a,uint32(e)+8)=1
i= *_i32(a,uint32(b)+12)
P=int32(*_u16(a,uint32(i)+6))
if P&260!=0{goto d
}
g= *_i32(a,uint32(i)+36)
if g==0{goto d
}
if g&1!=0{goto k
}
n=g
l:S=int32(*_u8(a,uint32(i)))
if S==1{goto m
}
o=28094504
n:T= *_i32(a,uint32(o))
p=n+T<<2
U= *_i32(a,uint32(p))
if U==3{goto d
}
Fn13607(m,b,p)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d:W= *_i32(a,uint32(K)+56)
m.T0[W].(func(*base.Module,int32,int32))(m,b,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[61]))
if Y==b{goto o
}
p:ab=27830836
ac= *(*int32)(unsafe.Add(a,_consts[62]))
r=ac-1
*(*int32)(unsafe.Add(a,_consts[62]))=r
if r==0{goto q
}
r:ad=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if ad==1{goto s
}
t: *(*int32)(unsafe.Add(a,_consts[31]))=l0
s= *_i32(a,uint32(b)+28)
if s!=0{goto u
}
v:j= *_i32(a,uint32(b)+24)
if j&134479872!=0{goto w
}
*(*int32)(unsafe.Add(a,_consts[60]))=b
c:at=int32(*_u8(a,uint32(l1)+27))
if at!=0{goto b
}
au=int32(*_u8(a,uint32(e)+9))
if au==0{goto b
}
d= *_i32(a,uint32(e))
av= *_i32(a,uint32(d))
B=av-1
*_i32(a,uint32(d))=B
if B==0{goto x
}
C= *_i32(a,uint32(d)+4)
if C==26{goto y
}
E=d
F=C
z:if F&-1008!=0{goto b
}
Fn13207(m,E)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
b:aA= *(*int32)(unsafe.Add(a,_consts[15]))
if aA!=0{goto A
}
l=l1+28
e:m.G0=h+16
return l
h:base.Wasm_trap_unreachable()
for{}
i:O= *_i32(a,uint32(l1)+12)
e=l0+O
goto j
k:Q= *(*int32)(unsafe.Add(a,_consts[45]))
R= *_i32(a,uint32(Q+g))
n=R
goto l
m:o=28094508
goto n
a:return 0
o:Z= *(*int32)(unsafe.Add(a,_consts[15]))
if Z!=0{goto B
}
q=e
C:Fn13609(m,b,q)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto p
B:q=0
goto C
q: *(*int32)(unsafe.Add(a,_consts[62]))=65536
m.Gophper.Yield(m)
a=m.M
goto r
s:Fn12099(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto t
u:f=b+48
t=s
D:af=int32(*_u8(a,uint32(f+9)))
if af==0{goto f
}
u= *_i32(a,uint32(f))
ag= *_i32(a,uint32(u))
v=ag-1
*_i32(a,uint32(u))=v
if v!=0{goto f
}
ah= *_i32(a,uint32(f))
Fn13802(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f:w=t-1
if w!=0{f=f+16
t=w
goto D
}
goto v
w:if j&134217728!=0{goto E
}
F:if j&262144!=0{goto G
}
*(*int32)(unsafe.Add(a,_consts[60]))=b
goto c
E:aj= *_i32(a,uint32(b)+44)
Fn12107(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto F
G:al=28089384
c= *(*int32)(unsafe.Add(a,_consts[64]))
x= *_i32(a,uint32(c)+8)
*(*int32)(unsafe.Add(a,_consts[64]))=x
aC= *_i64(a,uint32(x))
*(*int64)(unsafe.Add(a,_consts[60]))=aC
am= *_i32(a,uint32(c)+4)
y=am-c
if y==16384{goto H
}
A= *(*int32)(unsafe.Add(a,_consts[65]))
if 31<uint32(A){goto g
}
ap= *(*int32)(unsafe.Add(a,_consts[66]))
if y==ap{aq=28090640
ar= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(c)+8)=ar
*(*int32)(unsafe.Add(a,_consts[65]))=A+1
*(*int32)(unsafe.Add(a,_consts[67]))=c
goto c
}
g:Fn11415(m,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto c
H:z= *(*int32)(unsafe.Add(a,_consts[68]))
if 31<uint32(z){goto g
}
an=28090648
ao= *(*int32)(unsafe.Add(a,_consts[69]))
*_i32(a,uint32(c)+8)=ao
*(*int32)(unsafe.Add(a,_consts[68]))=z+1
*(*int32)(unsafe.Add(a,_consts[69]))=c
goto c
x:Fn13802(m,d)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
y:ax=int32(*_u8(a,uint32(d)+17))
if ax&2==0{goto b
}
D= *_i32(a,uint32(d)+8)
ay= *_i32(a,uint32(D)+4)
E=D
F=ay
goto z
A:k= *_i32(a,uint32(l0))
aB=int32(*_u8(a,uint32(k)+24))
if aB==149{l=k
goto e
}
*(*int32)(unsafe.Add(a,_consts[70]))=k
G=28089832
*_i32(a,uint32(l0))=G
l=G
goto e
}
func Fn12976(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var V,d,W,c,X,Y,v,Z,aa,w,x,ab,ac,ad,e,ae int32
var y,af,z,A,ag,ah,h,p,ai,B,q,C,i,j,D,aj int32
var ak,E,r,F,s,k,b,al,G,H,I,am,an,ao,J,K int32
var L,N,O,ap,aq,ar,as,t,at,au,av,aw,u,P,ax,ay int32
var az,aA,aB,aC,aD,aE,l,aF,aG,aH,aI,aJ,aK,aL,aM,aN int32
var aO,aP,aQ,aR,aS,Q,g,n,aT,aU,o,R,S,T,aV,aW int32
var aX,aY,aZ,a0,a1,a2,f int32
var U,a3 int64
V=m.G0
d=V-48
m.G0=d
*_i32(a,uint32(l0))=l1
W= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l0+W))
X= *_i32(a,uint32(l0)+40)
Y= *_i32(a,uint32(l1)+16)
v=X+Y
Z= *_i32(a,uint32(v))
if c==Z{goto l
}
w= *_i32(a,uint32(l1)+8)
x=int32(*_u8(a,uint32(w)+8))
if x!=6{goto m
}
e= *_i32(a,uint32(w))
ae=int32(*_u8(a,uint32(c)+19))
if ae&1==0{goto f
}
y= *_i32(a,uint32(c)+216)
if y==0{goto f
}
af= *(*int32)(unsafe.Add(a,_consts[45]))
z= *_i32(a,uint32(af+y))
if z!=0{goto n
}
o:ag=Fn11541(m,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
h=ag
g:p= *_i32(a,uint32(h)+16)
ai= *_i32(a,uint32(h)+12)
U= *_i64(a,uint32(e)+8)
B= *_i32(a,uint32(p+(ai|base.I32_wrap_i64(U))<<2))
if B== -1{goto p
}
q=B+p
C= *_i32(a,uint32(q)+24)
if C==e{s=q
goto h
}
i=q
j=C
q:a3= *_i64(a,uint32(i)+16)
if a3!=U{goto d
}
if j==0{goto d
}
D= *_i32(a,uint32(j)+16)
aj= *_i32(a,uint32(e)+16)
if D!=aj{goto d
}
ak=Fn37983(m,j+20,e+20,D)
a=m.M
if ak==0{s=i
goto h
}
d:E= *_i32(a,uint32(i)+12)
if E== -1{goto r
}
r=E+p
F= *_i32(a,uint32(r)+24)
if F!=e{i=r
j=F
goto q
}
s=r
h:k=s
i:if k==0{goto s
}
b= *_i32(a,uint32(k))
al= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(al)+12)
H=1
I= *_i32(a,uint32(b)+12)
if I&H!=0{goto t
}
if I&4!=0{goto u
}
an= *_i32(a,uint32(b)+24)
ao=Fn13571(m,an,G)
a=m.M
J=ao
v:K=J
w:if K==0{goto x
}
t= *_i32(a,uint32(c)+16)
if t&2!=0{goto y
}
u= *_i32(a,uint32(b)+12)
P=u&2048
if P==0{l=t
goto j
}
if u&16!=0{l=t
goto j
}
ax= *_i32(a,uint32(b)+24)
ay=int32(*_u8(a,uint32(ax)))
if ay==2{goto z
}
A:Fn12070(m,b,e)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b)+24)
aB=int32(*_u8(a,uint32(aA)))
if aB==2{goto B
}
C:aD= *(*int32)(unsafe.Add(a,_consts[15]))
if aD!=0{goto D
}
aE= *_i32(a,uint32(c)+16)
l=aE
j:if l&268435456==0{goto c
}
aF= *_i32(a,uint32(c)+348)
if aF==0{goto c
}
if l&4096!=0{goto c
}
aG=int32(*_u8(a,uint32(c)))
if aG!=2{goto c
}
aH=Fn11543(m,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!= -1{goto c
}
aJ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aJ)+8)=0
aK= *_i32(a,uint32(l0))
f=aK
b:m.G0=d+48
return f
s:aZ= *_i32(a,uint32(c)+4)
*_i32(a,uint32(d)+4)=e
*_i32(a,uint32(d))=aZ
Fn13876(m,0,9198916,d)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+a1)+8)=0
a2= *_i32(a,uint32(l0))
f=a2
goto b
D:aX= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aX)+8)=0
aY= *_i32(a,uint32(l0))
f=aY
goto b
e:n= *_i32(a,uint32(g))
aT= *_i32(a,uint32(g)+4)
aU= *_i32(a,uint32(l1)+12)
o=l0+aU
R= *_i32(a,uint32(g)+8)
*_i32(a,uint32(o)+8)=R
*_i32(a,uint32(o)+4)=aT
*_i32(a,uint32(o))=n
if R&65280==0{goto k
}
S= *_i32(a,uint32(n)+4)
if S&15!=8{goto E
}
T=0
F:if T==0{goto G
}
Fn13807(m,o)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
k:f=l1+28
goto b
l:aa= *_i32(a,uint32(v+4))
g=aa
goto e
m:Fn12055(m,x)
a=m.M
ab=m.ExcPending
if ab==0{ac= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ac)+8)=0
ad= *_i32(a,uint32(l0))
f=ad
goto b
}
a:return 0
f:h=c+160
goto g
n:A= *_i32(a,uint32(z)+4)
if A!=0{h=A
goto g
}
goto o
p:k=0
goto i
r:k=0
goto i
t:J=H
goto v
u:am= *_i32(a,uint32(b)+24)
K=base.B2i32(am==G)
goto w
x:L= *_i32(a,uint32(b)+12)
if L&4!=0{goto H
}
N=9037322
I:if L&1!=0{goto J
}
O=N
K:ap= *_i32(a,uint32(c)+4)
*_i32(a,uint32(d)+40)=e
*_i32(a,uint32(d)+36)=ap
*_i32(a,uint32(d)+32)=O
Fn13876(m,0,9198782,d+32)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ar)+8)=0
as= *_i32(a,uint32(l0))
f=as
goto b
H:N=8891405
goto I
J:O=9114399
goto K
y:at= *_i32(a,uint32(c)+4)
*_i32(a,uint32(d)+20)=e
*_i32(a,uint32(d)+16)=at
Fn13876(m,0,8406595,d+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+av)+8)=0
aw= *_i32(a,uint32(l0))
f=aw
goto b
z: *_i32(a,uint32(b)+12)=u|16
goto A
B:aC= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=aC& -17
goto C
c:aL=int32(*_u8(a,uint32(b)+8))
if aL!=11{goto L
}
aM= *_i32(a,uint32(b)+24)
aN=Fn11542(m,b,e,aM)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN!=0{aP= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aP)+8)=0
aQ= *_i32(a,uint32(l0))
f=aQ
goto b
}
L:if P!=0{g=b
goto e
}
aR= *_i32(a,uint32(l0)+40)
aS= *_i32(a,uint32(l1)+16)
Q=aR+aS
*_i32(a,uint32(Q)+4)=b
*_i32(a,uint32(Q))=c
g=b
goto e
E:T=S&128
goto F
G:aV= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aV+1
goto k
}
func Fn13673(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var H,I,J,e,n,K,L,b,N,O,c,o,P,p,k,q int32
var h,Q,R,S,r,T,s,U,V,W,X,Y,t,Z,aa,ab int32
var ac,ad,u,v,ae,af,w,ag,ah,ai,aj,ak,x,al,l,i int32
var j,f,am,y,an,g,z,ao,ap,aq,ar,A,B,as,C,at int32
var au,D,av,E,aw,ax,d int32
var ay,az,aA,aB,F,aC,aD,G int64
H=m.G0
I=m.G4
if H-I<65536{goto k
}
J=m.G0
e=J-16
m.G0=e
n=int32(*_u8(a,uint32(l1)+8))
if n!=4{goto l
}
L=int32(*_u8(a,uint32(l2)+8))
if L!=4{b=l1
goto c
}
ay= *_i64(a,uint32(l2))
az= *_i64(a,uint32(l1))
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=ay&az
d:d=0
b:m.G0=e+16
return d
k:base.Wasm_trap_unreachable()
for{}
c:N=int32(*_u8(a,uint32(l2)+8))
if N==10{goto m
}
c=l2
n:o=int32(*_u8(a,uint32(b)+8))
switch o-4{case 0:goto o
default:case 2:goto p
}
if o!=8{goto e
}
X= *_i32(a,uint32(b))
Y= *_i32(a,uint32(X)+20)
t= *_i32(a,uint32(Y)+92)
if t==0{goto e
}
Z=m.T0[t].(func(*base.Module,int32,int32,int32,int32)int32)(m,10,l0,b,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{d=0
goto b
}
e:aA=Fn13639(m,b,e+15)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=int32(*_u8(a,uint32(e)+15))
if ac!=1{F=aA
goto i
}
Fn13659(m,9582293,b,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
u= -1
if l0==b{d=u
goto b
}
*_i32(a,uint32(l0)+8)=0
d=u
goto b
l:if n!=10{b=l1
goto c
}
K= *_i32(a,uint32(l1))
b=K+8
goto c
m:O= *_i32(a,uint32(l2))
c=O+8
goto n
f:f=Fn11462(m,(i+28)&-8)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(f)+16)=i
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
y= *_i32(a,uint32(j))
an= *_i32(a,uint32(y)+16)
if an!=0{goto q
}
C=0
r:at=0
*_u8(a,uint32(C+f)+20)=uint8(at)
if l0!=b{goto g
}
au=int32(*_u8(a,uint32(l0)+9))
if au==0{goto g
}
D= *_i32(a,uint32(l0))
av= *_i32(a,uint32(D))
E=av-1
*_i32(a,uint32(D))=E
if E!=0{goto g
}
aw= *_i32(a,uint32(l0))
Fn11415(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
g: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=f
goto d
i:v=int32(*_u8(a,uint32(c)+8))
if v!=4{goto s
}
aD= *_i64(a,uint32(c))
G=aD
t:if l0==b{goto u
}
v: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=F&G
goto d
o:aB= *_i64(a,uint32(b))
F=aB
goto i
p:P=int32(*_u8(a,uint32(c)+8))
if P!=6{goto e
}
p= *_i32(a,uint32(b))
k= *_i32(a,uint32(p)+16)
q= *_i32(a,uint32(c))
h= *_i32(a,uint32(q)+16)
if uint32(k)<uint32(h){goto w
}
if k!=1{goto x
}
if h!=1{l=b
i=h
j=c
goto f
}
Q=int32(*_u8(a,uint32(q)+20))
R=int32(*_u8(a,uint32(p)+20))
if l0!=b{goto h
}
S=int32(*_u8(a,uint32(l0)+9))
if S==0{goto h
}
r= *_i32(a,uint32(l0))
T= *_i32(a,uint32(r))
s=T-1
*_i32(a,uint32(r))=s
if s!=0{goto h
}
U= *_i32(a,uint32(l0))
Fn11415(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
h:W= *_i32(a,uint32(Q&R&255<<2)+uint32(_consts[8]))
*_i32(a,uint32(l0)+8)=6
*_i32(a,uint32(l0))=W
goto d
w:l=c
i=k
j=b
goto f
x:l=b
i=h
j=c
goto f
a:return 0
s:if v!=8{goto j
}
ae= *_i32(a,uint32(c))
af= *_i32(a,uint32(ae)+20)
w= *_i32(a,uint32(af)+92)
if w==0{goto j
}
ag=m.T0[w].(func(*base.Module,int32,int32,int32,int32)int32)(m,10,l0,b,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{d=0
goto b
}
j:aC=Fn13639(m,c,e+14)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=int32(*_u8(a,uint32(e)+14))
if aj!=1{G=aC
goto t
}
Fn13659(m,9582293,b,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
x= -1
if l0==b{d=x
goto b
}
*_i32(a,uint32(l0)+8)=0
d=x
goto b
u:Fn13803(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto v
q:g=20
z=y
y:ao= *_i32(a,uint32(l))
ap=int32(*_u8(a,uint32(ao+g)))
aq=int32(*_u8(a,uint32(g+z)))
ar=ap&aq
*_u8(a,uint32(g+f))=uint8(ar)
A=g+1
B= *_i32(a,uint32(j))
as= *_i32(a,uint32(B)+16)
if uint32(g-19)<uint32(as){g=A
z=B
goto y
}
C=A-20
goto r
}
func Fn13674(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var H,I,J,e,n,K,L,b,N,O,c,o,P,p,k,q int32
var h,Q,R,S,r,T,s,U,V,W,X,Y,t,Z,aa,ab int32
var ac,ad,u,v,ae,af,w,ag,ah,ai,aj,ak,x,al,l,i int32
var j,f,am,y,an,g,z,ao,ap,aq,ar,A,B,as,C,at int32
var au,D,av,E,aw,ax,d int32
var ay,az,aA,aB,F,aC,aD,G int64
H=m.G0
I=m.G4
if H-I<65536{goto k
}
J=m.G0
e=J-16
m.G0=e
n=int32(*_u8(a,uint32(l1)+8))
if n!=4{goto l
}
L=int32(*_u8(a,uint32(l2)+8))
if L!=4{b=l1
goto c
}
ay= *_i64(a,uint32(l2))
az= *_i64(a,uint32(l1))
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=ay^az
d:d=0
b:m.G0=e+16
return d
k:base.Wasm_trap_unreachable()
for{}
c:N=int32(*_u8(a,uint32(l2)+8))
if N==10{goto m
}
c=l2
n:o=int32(*_u8(a,uint32(b)+8))
switch o-4{case 0:goto o
default:case 2:goto p
}
if o!=8{goto e
}
X= *_i32(a,uint32(b))
Y= *_i32(a,uint32(X)+20)
t= *_i32(a,uint32(Y)+92)
if t==0{goto e
}
Z=m.T0[t].(func(*base.Module,int32,int32,int32,int32)int32)(m,11,l0,b,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{d=0
goto b
}
e:aA=Fn13639(m,b,e+15)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=int32(*_u8(a,uint32(e)+15))
if ac!=1{F=aA
goto i
}
Fn13659(m,9155650,b,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
u= -1
if l0==b{d=u
goto b
}
*_i32(a,uint32(l0)+8)=0
d=u
goto b
l:if n!=10{b=l1
goto c
}
K= *_i32(a,uint32(l1))
b=K+8
goto c
m:O= *_i32(a,uint32(l2))
c=O+8
goto n
f:f=Fn11462(m,(i+28)&-8)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(f)+16)=i
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
y= *_i32(a,uint32(j))
an= *_i32(a,uint32(y)+16)
if an!=0{goto q
}
C=0
r:at=0
*_u8(a,uint32(C+f)+20)=uint8(at)
if l0!=b{goto g
}
au=int32(*_u8(a,uint32(l0)+9))
if au==0{goto g
}
D= *_i32(a,uint32(l0))
av= *_i32(a,uint32(D))
E=av-1
*_i32(a,uint32(D))=E
if E!=0{goto g
}
aw= *_i32(a,uint32(l0))
Fn11415(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
g: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=f
goto d
i:v=int32(*_u8(a,uint32(c)+8))
if v!=4{goto s
}
aD= *_i64(a,uint32(c))
G=aD
t:if l0==b{goto u
}
v: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=F^G
goto d
o:aB= *_i64(a,uint32(b))
F=aB
goto i
p:P=int32(*_u8(a,uint32(c)+8))
if P!=6{goto e
}
p= *_i32(a,uint32(b))
k= *_i32(a,uint32(p)+16)
q= *_i32(a,uint32(c))
h= *_i32(a,uint32(q)+16)
if uint32(k)<uint32(h){goto w
}
if k!=1{goto x
}
if h!=1{l=b
i=h
j=c
goto f
}
Q=int32(*_u8(a,uint32(q)+20))
R=int32(*_u8(a,uint32(p)+20))
if l0!=b{goto h
}
S=int32(*_u8(a,uint32(l0)+9))
if S==0{goto h
}
r= *_i32(a,uint32(l0))
T= *_i32(a,uint32(r))
s=T-1
*_i32(a,uint32(r))=s
if s!=0{goto h
}
U= *_i32(a,uint32(l0))
Fn11415(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
h:W= *_i32(a,uint32((Q^R)&255<<2)+uint32(_consts[8]))
*_i32(a,uint32(l0)+8)=6
*_i32(a,uint32(l0))=W
goto d
w:l=c
i=k
j=b
goto f
x:l=b
i=h
j=c
goto f
a:return 0
s:if v!=8{goto j
}
ae= *_i32(a,uint32(c))
af= *_i32(a,uint32(ae)+20)
w= *_i32(a,uint32(af)+92)
if w==0{goto j
}
ag=m.T0[w].(func(*base.Module,int32,int32,int32,int32)int32)(m,11,l0,b,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{d=0
goto b
}
j:aC=Fn13639(m,c,e+14)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=int32(*_u8(a,uint32(e)+14))
if aj!=1{G=aC
goto t
}
Fn13659(m,9155650,b,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
x= -1
if l0==b{d=x
goto b
}
*_i32(a,uint32(l0)+8)=0
d=x
goto b
u:Fn13803(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto v
q:g=20
z=y
y:ao= *_i32(a,uint32(l))
ap=int32(*_u8(a,uint32(ao+g)))
aq=int32(*_u8(a,uint32(g+z)))
ar=ap^aq
*_u8(a,uint32(g+f))=uint8(ar)
A=g+1
B= *_i32(a,uint32(j))
as= *_i32(a,uint32(B)+16)
if uint32(g-19)<uint32(as){g=A
z=B
goto y
}
C=A-20
goto r
}
func Fn13789(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,ap,x,d,T,U,V,y,b,z,c,W,A,X,B,l int32
var Y,C,n,Z,D,o,aa,p,e,ab,ac,j,E,ad,F,ae int32
var G,q,af,H,r,ag,I,s,ah,J,f,ai,aj,t,u,ak int32
var aq,al,am,K,L,v,N,k,ar,O,g,as,P,h,at,Q int32
var i,au,R,S,an,ao int32
_,_,_,_=ar,as,at,au
w= *(*int32)(unsafe.Add(a,_consts[71]))
if w!=0{goto e
}
x=Fn38022(m,28)
a=m.M
if x==0{goto f
}
*_i64(a,uint32(x)+4)=8589934593
d=x
g: *_i64(a,uint32(d)+12)=0
T= *_i32(a,uint32(l0)+4)
U=T&2147483647
*_i32(a,uint32(l0)+4)=U
V=T&1048575
y=int32(uint32(U)>>20)
if y!=0{goto h
}
b=V
i:z=d+20
c= *_i32(a,uint32(l0))
if c!=0{goto j
}
if b&7!=0{goto k
}
ae=b&65528
if ae!=0{goto l
}
G=16
m:if ae!=0{goto n
}
q=int32(uint32(b)>>16)
o:af=q&255
if af!=0{goto p
}
H=G|8
q:if af!=0{goto r
}
r=int32(uint32(q)>>8)
s:ag=r&15
if ag!=0{goto t
}
I=H|4
u:if ag!=0{goto v
}
s=int32(uint32(r)>>4)
w:ah=s&3
if ah!=0{goto x
}
J=I|2
y:if ah!=0{goto z
}
f=int32(uint32(s)>>2)
A:if f&1!=0{goto B
}
if f!=0{goto C
}
ai=32
D:if f!=0{goto E
}
aj=b
F:t=ai
u=aj
a:ak=1
*_i32(a,uint32(d)+16)=ak
*_i32(a,uint32(d)+20)=u
v=t+32
N=ak
G:if y!=0{goto H
}
*_i32(a,uint32(l1))=v-1074
k= *_i32(a,uint32(z+N<<2-4))
ar=base.B2i32(uint32(k)<65536)
if uint32(k)<65536{goto I
}
O=0
J:if uint32(k)<65536{goto K
}
g=k
L:as=base.B2i32(uint32(g)<16777216)
if uint32(g)<16777216{goto M
}
P=O
N:if uint32(g)<16777216{goto O
}
h=g
P:at=base.B2i32(uint32(h)<268435456)
if uint32(h)<268435456{goto Q
}
Q=P
R:if uint32(h)<268435456{goto S
}
i=h
T:au=base.B2i32(uint32(i)<1073741824)
if uint32(i)<1073741824{goto U
}
R=Q
V:if uint32(i)<1073741824{goto W
}
S=i
X:if uint32(S)<1073741824{goto Y
}
an=R+1
Z:if S<0{goto aa
}
ao=an
ab: *_i32(a,uint32(l2))=N<<5-ao
return d
b: *_i32(a,uint32(d)+24)=K
if K!=0{goto ac
}
L=1
ad: *_i32(a,uint32(d)+16)=L
v=am
N=L
goto G
c: *_i32(a,uint32(z))=al
am=0
K=b
goto b
f:Fn13872(m,1,8402509,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto ae
}
base.Wasm_trap_unreachable()
for{}
e:ap= *_i32(a,uint32(w))
*(*int32)(unsafe.Add(a,_consts[71]))=ap
d=w
goto g
h:b=V|1048576
goto i
j:if c&7!=0{goto af
}
X=c&65528
if X!=0{goto ag
}
B=16
ah:if X!=0{goto ai
}
l=int32(uint32(c)>>16)
aj:Y=l&255
if Y!=0{goto ak
}
C=B|8
al:if Y!=0{goto am
}
n=int32(uint32(l)>>8)
an:Z=n&15
if Z!=0{goto ao
}
D=C|4
ap:if Z!=0{goto aq
}
o=int32(uint32(n)>>4)
ar:aa=o&3
if aa!=0{goto as
}
p=D|2
at:if aa!=0{goto au
}
e=int32(uint32(o)>>2)
av:if e&1==0{goto aw
}
if p==0{al=e
goto c
}
j=p
E=e
d: *_i32(a,uint32(z))=int32(int64(b<<(uint(32-j)%32))|int64(E))
am=j
K=int32(uint32(b)>>(uint(j)%32))
goto b
af:if c&1!=0{goto ax
}
W=2
if c&W!=0{goto ay
}
A=W
az:j=A
E=int32(uint32(c)>>(uint(A)%32))
goto d
ax:al=c
goto c
ay:A=1
goto az
ag:B=0
goto ah
ai:l=c
goto aj
ak:C=B
goto al
am:n=l
goto an
ao:D=C
goto ap
aq:o=n
goto ar
as:p=D
goto at
au:e=o
goto av
aw:if e!=0{goto aA
}
ab=32
aB:if e!=0{goto aC
}
ac=c
aD:j=ab
E=ac
goto d
aA:ab=p+1
goto aB
aC:ac=int32(uint32(e)>>1)
goto aD
k:if b&1!=0{t=0
u=b
goto a
}
ad=2
if b&ad!=0{goto aE
}
F=ad
aF:t=F
u=int32(uint32(b)>>(uint(F)%32))
goto a
aE:F=1
goto aF
l:G=0
goto m
n:q=b
goto o
p:H=G
goto q
r:r=q
goto s
t:I=H
goto u
v:s=r
goto w
x:J=I
goto y
z:f=s
goto A
B:t=J
u=f
goto a
C:ai=J+1
goto D
E:aj=int32(uint32(f)>>1)
goto F
ae:return 0
ac:L=2
goto ad
H: *_i32(a,uint32(l1))=v+y-1075
*_i32(a,uint32(l2))=53-v
return d
I:O=16
goto J
K:g=k<<16
goto L
M:P=O|8
goto N
O:h=g<<8
goto P
Q:Q=P|4
goto R
S:i=h<<4
goto T
U:R=Q|2
goto V
W:S=i<<2
goto X
Y:an=32
goto Z
aa:ao=R
goto ab
}
func Fn13928(m*base.Module,l0 int32){a:=m.M
var b,U,V,W,X,Y,c,p,d,q,u,v,j,Z,aa,w int32
var r,x,y,k,ab,ac,z,ad,A,B,l,f,C,s,ae,D int32
var E,t,af,F,n,g,ag,ah,G,H,I,J,K,ai,aj,L int32
var N,ak,al,o,am,an,O,h,ao,ap,P,i,aq,ar,Q,as int32
var R,e,S,at,T int32
_,_,_=V,Y,ak
b= *_i32(a,uint32(l0))
U= *_i32(a,uint32(b)+4)
V=Fn14041(m,U,3)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+4)
Y=Fn14042(m,X)
a=m.M
c= *_i32(a,uint32(b))
p=c+4
d= *_i32(a,uint32(b)+4)
if 1023<d{goto b
}
q= *_i32(a,uint32(p))
if q==0{goto b
}
u=c+8
v=u+q<<2
j=u
l:Z= *_i32(a,uint32(j))
if d==Z{goto m
}
w=j+4
if uint32(w)<uint32(v){j=w
goto l
}
b:if 1023<d{goto c
}
r= *_i32(a,uint32(c)+uint32(_consts[72]))
if r==0{goto c
}
x=c+4108
y=x+r<<2
k=x
n:ab= *_i32(a,uint32(k))
if d==ab{goto o
}
z=k+4
if uint32(z)<uint32(y){k=z
goto n
}
c:ad= *_i32(a,uint32(c)+uint32(_consts[73]))
if ad==d{goto p
}
q:g= *_i32(a,uint32(b)+72)
if g==0{goto d
}
ag=int32(*_u8(a,uint32(g)+4))
if ag&64!=0{goto d
}
ah= *_i32(a,uint32(g))
G=ah-1
*_i32(a,uint32(g))=G
if G!=0{goto d
}
Fn38023(m,g)
a=m.M
d:H= *_i32(a,uint32(b)+76)
if H!=0{goto r
}
s:I= *_i32(a,uint32(b)+84)
if I!=0{goto t
}
u:J= *_i32(a,uint32(b)+92)
if J!=0{goto v
}
w:K= *_i32(a,uint32(b)+100)
if K!=0{goto x
}
y:Fn13313(m,b+112)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn13313(m,b+168)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
L= *_i32(a,uint32(b)+224)
if L!=0{goto z
}
A:N= *_i32(a,uint32(b)+396)
if 0<=N{goto B
}
C:al= *_i32(a,uint32(b)+8)
Fn38023(m,al)
a=m.M
o= *_i32(a,uint32(b)+16)
am=int32(*_u8(a,uint32(o)+4))
if am&64!=0{goto f
}
an= *_i32(a,uint32(o))
O=an-1
*_i32(a,uint32(o))=O
if O!=0{goto f
}
Fn38023(m,o)
a=m.M
f:h= *_i32(a,uint32(b)+48)
if h!=0{goto D
}
E:i= *_i32(a,uint32(b)+52)
if i!=0{goto F
}
G:as=int32(*_u8(a,uint32(b)+384))
if as!=1{goto g
}
R= *_i32(a,uint32(b)+388)
if R==0{goto g
}
e=R
H:S= *_i32(a,uint32(e))
at= *_i32(a,uint32(e)+4)
if at!=0{goto h
}
T= *_i32(a,uint32(e)+8)
if T==e{goto h
}
Fn38023(m,T)
a=m.M
h:Fn38023(m,e)
a=m.M
if S!=0{e=S
goto H
}
g:Fn38023(m,b)
a=m.M
return
a:return
m: *_i32(a,uint32(p))=q-1
aa= *_i32(a,uint32(v-4))
*_i32(a,uint32(j))=aa
goto b
o: *_i32(a,uint32(c)+uint32(_consts[72]))=r-1
ac= *_i32(a,uint32(y-4))
*_i32(a,uint32(k))=ac
goto c
p:if d<=0{n=d
goto e
}
A=c+4108
B=c+8
l=d
I:f=l-1
if 1024<uint32(l){goto i
}
C= *_i32(a,uint32(p))
if C!=0{goto J
}
K:E= *_i32(a,uint32(c)+uint32(_consts[72]))
if E==0{goto i
}
t=A
L:af= *_i32(a,uint32(t))
if af==f{n=f
goto e
}
F=t+4
if uint32(F)<uint32(A+E<<2){t=F
goto L
}
i:if 1<l{l=f
goto I
}
n=0
e: *_i32(a,uint32(c)+uint32(_consts[73]))=n
goto q
J:s=B
M:ae= *_i32(a,uint32(s))
if ae==f{n=f
goto e
}
D=s+4
if uint32(D)<uint32(B+C<<2){s=D
goto M
}
goto K
r:Fn38023(m,H)
a=m.M
goto s
t:Fn38023(m,I)
a=m.M
goto u
v:Fn38023(m,J)
a=m.M
goto w
x:Fn38023(m,K)
a=m.M
goto y
z:Fn38023(m,L)
a=m.M
goto A
B:ak=Fn14042(m,N)
a=m.M
*_i32(a,uint32(b)+396)= -1
goto C
D:ao=int32(*_u8(a,uint32(h)+4))
if ao&64!=0{goto j
}
ap= *_i32(a,uint32(h))
P=ap-1
*_i32(a,uint32(h))=P
if P!=0{goto j
}
Fn38023(m,h)
a=m.M
j: *_i32(a,uint32(b)+48)=0
goto E
F:aq=int32(*_u8(a,uint32(i)+4))
if aq&64!=0{goto k
}
ar= *_i32(a,uint32(i))
Q=ar-1
*_i32(a,uint32(i))=Q
if Q!=0{goto k
}
Fn38023(m,i)
a=m.M
k: *_i32(a,uint32(b)+52)=0
goto G
}
func Fn14169(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var az,aA,aB,b,s,G,H,d,t,I,J,K,aC,L,N,n int32
var O,aD,u,v,aE,aF,aG,f,aH,aI,g,P,aJ,Q,o,R int32
var S,T,aK,U,V,w,W,x,X,y,p,Y,h,q,r,e int32
var Z,aa,ab,ac,ad,aL,z,ae,af,aM,aN,A,ag,ah,ai,aj int32
var aO,ak,al,am,c,an,ao,ap,aq,k,ar,aP,as,B,aQ,at int32
var i,aR,au,aS,aT,aU int32
var aV,aW,C,av,aw,l float64
var aX,ax,ay,D,aY,E,aZ,F,a0,j int64
_=aT
az=m.G0
aA=m.G4
if az-aA<65536{goto g
}
aB=m.G0
b=aB-544
m.G0=b
if 36<l1{goto h
}
if-2<l1{goto i
}
if uint32(l1)<4294967260{goto b
}
s=0-l1
G=9166164
j:if 62<uint32(s){goto b
}
d=s
t=G
k:I= *_i32(a,uint32(l2))
if I==0{goto l
}
J=I-1
K=J*28
aC= *_i32(a,uint32(l2)+12)
L= *_i32(a,uint32(aC+J<<2))
if L!=0{goto m
}
N=K
n:n=N
o:if n==0{u=1
goto f
}
if d&(d-1)==0{goto p
}
aV=Fn37884(m,base.F64_convert_i32_u(d))
a=m.M
u=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_div(base.F64_convert_i32_s(n),aV),float64(1e-06)))+1
f:v=u+2
if l0==0{goto q
}
f=l0
r:aH= *_i32(a,uint32(l2)+8)
if aH==1{goto s
}
g=f
t:aX= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+536)=aX
ax= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+528)=ax
P=0
*_i32(a,uint32(b)+536)=P
if base.I32_wrap_i64(ax)==P{goto u
}
Q=d-1
if d&Q==0{goto v
}
Fn14170(m,b,d)
a=m.M
aM=m.ExcPending
if aM!=0{goto c
}
aN= *_i32(a,uint32(b)+4)
aW=Fn37884(m,base.F64_convert_i32_u(d))
a=m.M
C=base.F64_mul(base.F64_mul(aW,base.F64_convert_i32_s(aN)),float64(0.999999999))
A= -1
w:ag=b+528
ah= *_i32(a,uint32(ag))
if ah==0{goto x
}
ai=ah-1
aj=ai*28
aO= *_i32(a,uint32(ag)+12)
ak= *_i32(a,uint32(aO+ai<<2))
if ak!=0{goto y
}
al=aj
z:am=al
A:c=A+1
if 1024<=c{goto B
}
if-1023<c{l=C
k=c
goto d
}
aw=base.F64_mul(C,float64(2.004168360008973e-292))
if 4294965304<uint32(c){goto C
}
ap= -2960
if uint32(c)<=uint32(ap){goto D
}
aq=c
E:l=base.F64_mul(aw,float64(2.004168360008973e-292))
k=aq+1938
d:if base.F64_lt(base.F64_mul(l,base.F64_reinterpret_i64(base.I64_extend_i32_u(k+1023)<<52)),base.F64_convert_i32_s(am))!=0{A=c
goto w
}
ar=Fn14171(m,g,b+528,b,c,0,t)
a=m.M
aP=m.ExcPending
if aP!=0{goto c
}
as= *_i32(a,uint32(b)+12)
if as==0{i=ar
goto e
}
B=as
F: *_i32(a,uint32(b)+12)=B-1
Fn31597(m,b+B<<4)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto c
}
at= *_i32(a,uint32(b)+12)
if at!=0{B=at
goto F
}
i=ar
e:aR=0
*_u8(a,uint32(i))=uint8(aR)
if l0!=0{goto b
}
au=i-f+1
if au==v{goto b
}
aS= *(*int32)(unsafe.Add(a,_consts[74]))
aT=m.T0[aS].(func(*base.Module,int32,int32,int32)int32)(m,f,v,au)
a=m.M
aU=m.ExcPending
if aU!=0{goto c
}
b:m.G0=b+544
return
g:base.Wasm_trap_unreachable()
for{}
i:if l1<2{goto G
}
H=l1
H:d=H
t=8391271
goto k
h:s=l1
G=8391208
goto j
G:H=10
goto H
l:n=0
goto o
m:N=K-base.I32_clz(L)+32
goto n
p:O=base.I32_ctz(d)
aD=base.I32_div_u_s(O+n-1,O)
u=aD
goto f
q:aE= *(*int32)(unsafe.Add(a,_consts[75]))
aF=m.T0[aE].(func(*base.Module,int32)int32)(m,v)
a=m.M
aG=m.ExcPending
if aG==0{f=aF
goto r
}
c:return
s:aI=45
*_u8(a,uint32(f))=uint8(aI)
g=f+1
goto t
u:aJ=48
*_u8(a,uint32(g))=uint8(aJ)
i=g+1
goto e
v:o=base.I32_ctz(d)
R= *_i32(a,uint32(l2))
if R==0{goto I
}
S=R-1
T=S*28
aK= *_i32(a,uint32(l2)+12)
U= *_i32(a,uint32(aK+S<<2))
if U!=0{goto J
}
V=T
K:w=V
L:if w!=0{goto M
}
x=1
N:X=1
y=g
p=o*(x-X)
Y=x+X
O:h=base.I32_div_s(p,int32(28))
q= *_i32(a,uint32(b)+528)
if h<q{goto P
}
ad=0
Q:aL=int32(*_u8(a,uint32(ad+t)))
*_u8(a,uint32(y))=uint8(aL)
z=1
ae=y+z
af=Y-z
if z<af{y=ae
p=p-o
Y=af
goto O
}
i=ae
goto e
I:w=0
goto L
J:V=T-base.I32_clz(U)+32
goto K
M:W=base.I32_div_u_s(w+o-1,o)
if W<=0{i=g
goto e
}
x=W
goto N
P:r= *_i32(a,uint32(b)+540)
ay=int64(*_u32(a,uint32(r+h<<2)))
e=p-h*28
Z=0
if Z<e{goto R
}
D=ay<<(uint(base.I64_extend_i32_u(Z-e))%64)
S:aa=h+1
if q<=aa{j=D
goto a
}
aY=int64(*_u32(a,uint32(r+aa<<2)))
E=aY<<(uint(base.I64_extend_i32_u(28-e))%64)|D
if e< -7{j=E
goto a
}
ab=h+2
if q<=ab{j=E
goto a
}
aZ=int64(*_u32(a,uint32(r+ab<<2)))
F=aZ<<(uint(base.I64_extend_i32_u(56-e))%64)|E
if e<21{j=F
goto a
}
ac=h+3
if q<=ac{j=F
goto a
}
a0=int64(*_u32(a,uint32(r+ac<<2)))
j=a0<<(uint(base.I64_extend_i32_u(84-e))%64)|F
a:ad=Q&base.I32_wrap_i64(j)
goto Q
R:D=int64(uint64(ay)>>(uint(base.I64_extend_i32_u(e))%64))
goto S
x:am=0
goto A
y:al=aj-base.I32_clz(ak)+32
goto z
B:av=base.F64_mul(C,float64(8.98846567431158e+307))
if uint32(c)<2047{goto T
}
an=3069
if uint32(an)<=uint32(c){goto U
}
ao=c
V:l=base.F64_mul(av,float64(8.98846567431158e+307))
k=ao-2046
goto d
T:l=av
k=c-1023
goto d
U:ao=an
goto V
C:l=aw
k=A+970
goto d
D:aq=ap
goto E
}
func Fn14491(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ab,y,ac,ad,z,ae,af,b,j,k,A,c,B,ag,ah,ai int32
var l,aj,C,D,E,F,G,H,d,e,ak,al,I,am,an,n int32
var o,p,q,J,ao,K,L,N,ap,O,aq,ar,f,r,s,P int32
var g,Q,as,at,au,t,av,R,S,T,U,V,W,h,i,aw int32
var ax,X,ay,az,u,v,w,x,Y,aA,Z,aa,aB,aC int32
_,_=ac,aB
ab= *_i32(a,uint32(l0)+444)
y= *_i32(a,uint32(l0)+456)
if y==0{goto f
}
g:z= *_i32(a,uint32(l0)+uint32(_consts[76]))
ae=int32(*(*uint8)(unsafe.Add(a,_consts[77])))
if ae==0{b=0
goto h
}
af=Fn37997(m,9165917)
a=m.M
b=af+1
h:j=z+b
k= *_i32(a,uint32(l0)+uint32(_consts[78]))
if uint32(j)<uint32(k){goto b
}
if k!=0{goto i
}
A=256
j:c=A
k:if uint32(c)<=uint32(j){c=c<<1
goto k
}
B= *_i32(a,uint32(l0)+uint32(_consts[83]))
ag= *_i32(a,uint32(l0)+uint32(_consts[79]))
ah= *_i32(a,uint32(B))
ai= *_i32(a,uint32(ah)+4)
l=m.T0[ai].(func(*base.Module,int32,int32,int32)int32)(m,B,ag,c<<2)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if l==0{goto b
}
C= *_i32(a,uint32(l0)+uint32(_consts[78]))
D=(c-C)<<2
if D!=0{goto l
}
m: *_i32(a,uint32(l0)+uint32(_consts[79]))=l
*_i32(a,uint32(l0)+uint32(_consts[78]))=c
b:if b==0{goto c
}
E=b&3
F=z<<2
G= *_i32(a,uint32(l0)+uint32(_consts[79]))
H=0
if 4<=uint32(b){goto n
}
o=H
o:p=o+9165916
q=G+(o<<2+F)
J=E
p:ao=int32(*_i8(a,uint32(p)))
*_i32(a,uint32(q))=ao
K=1
L=J-K
if L!=0{p=p+K
q=q+4
J=L
goto p
}
c: *_i32(a,uint32(l0)+uint32(_consts[76]))=j
if y!=0{goto q
}
N=2
r:Fn14485(m,l0,N,l1,l2)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
O= *_i32(a,uint32(l0)+uint32(_consts[76]))
aq=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
if aq==0{f=0
goto s
}
ar=Fn37997(m,9357598)
a=m.M
f=ar+1
s:r=O+f
s= *_i32(a,uint32(l0)+uint32(_consts[78]))
if uint32(r)<uint32(s){goto d
}
if s!=0{goto t
}
P=256
u:g=P
v:if uint32(g)<=uint32(r){g=g<<1
goto v
}
Q= *_i32(a,uint32(l0)+uint32(_consts[83]))
as= *_i32(a,uint32(l0)+uint32(_consts[79]))
at= *_i32(a,uint32(Q))
au= *_i32(a,uint32(at)+4)
t=m.T0[au].(func(*base.Module,int32,int32,int32)int32)(m,Q,as,g<<2)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if t==0{goto d
}
R= *_i32(a,uint32(l0)+uint32(_consts[78]))
S=(g-R)<<2
if S!=0{goto w
}
x: *_i32(a,uint32(l0)+uint32(_consts[79]))=t
*_i32(a,uint32(l0)+uint32(_consts[78]))=g
d:if f==0{goto e
}
T=f&3
U=O<<2
V= *_i32(a,uint32(l0)+uint32(_consts[79]))
W=0
if 4<=uint32(f){goto y
}
v=W
z:w=v+9357597
x=V+(v<<2+U)
Y=T
A:aA=int32(*_i8(a,uint32(w)))
*_i32(a,uint32(x))=aA
Z=1
aa=Y-Z
if aa!=0{w=w+Z
x=x+4
Y=aa
goto A
}
e: *_i32(a,uint32(l0)+uint32(_consts[76]))=r
aB=Fn14597(m,l0,93,ab)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
return
f:ac=Fn14597(m,l0,93,-1)
a=m.M
ad=m.ExcPending
if ad==0{goto g
}
a:return
i:A=k
goto j
l:base.MemoryFill(m,l+C<<2,int32(0),D)
goto m
n:d=H
e=F+G
B:ak=int32(*_i8(a,uint32(d)+uint32(_consts[80])))
*_i32(a,uint32(e+12))=ak
al=int32(*_i8(a,uint32(d)+uint32(_consts[81])))
*_i32(a,uint32(e+8))=al
I=4
am=int32(*_i8(a,uint32(d)+uint32(_consts[82])))
*_i32(a,uint32(e+I))=am
an=int32(*_i8(a,uint32(d)+uint32(_consts[77])))
*_i32(a,uint32(e))=an
n=d+I
if b&-4!=n{d=n
e=e+16
goto B
}
if E==0{goto c
}
o=n
goto o
q:N=16
goto r
t:P=s
goto u
w:base.MemoryFill(m,t+R<<2,int32(0),S)
goto x
y:h=W
i=V+U
C:aw=int32(*_i8(a,uint32(h)+uint32(_consts[85])))
*_i32(a,uint32(i+12))=aw
ax=int32(*_i8(a,uint32(h)+uint32(_consts[86])))
*_i32(a,uint32(i+8))=ax
X=4
ay=int32(*_i8(a,uint32(h)+uint32(_consts[87])))
*_i32(a,uint32(i+X))=ay
az=int32(*_i8(a,uint32(h)+uint32(_consts[84])))
*_i32(a,uint32(i))=az
u=h+X
if f&-4!=u{h=u
i=i+16
goto C
}
if T==0{goto e
}
v=u
goto z
}
func Fn14493(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aa,ab,ac,ad,y,ae,af,b,j,k,z,c,A,ag,ah,ai int32
var l,aj,B,C,D,E,F,G,d,e,ak,al,H,am,an,n int32
var o,p,q,I,ao,J,K,ap,L,aq,N,ar,as,f,r,s int32
var O,g,P,at,au,av,t,aw,Q,R,S,T,U,V,h,i int32
var ax,ay,W,az,aA,u,v,w,x,X,aB,Y,Z,aC,aD int32
_,_=ac,aC
aa= *_i32(a,uint32(l0)+444)
ab= *_i32(a,uint32(l0)+432)
if ab==0{goto f
}
g:y= *_i32(a,uint32(l0)+uint32(_consts[76]))
ae=int32(*(*uint8)(unsafe.Add(a,_consts[88])))
if ae==0{b=0
goto h
}
af=Fn37997(m,9582940)
a=m.M
b=af+1
h:j=y+b
k= *_i32(a,uint32(l0)+uint32(_consts[78]))
if uint32(j)<uint32(k){goto b
}
if k!=0{goto i
}
z=256
j:c=z
k:if uint32(c)<=uint32(j){c=c<<1
goto k
}
A= *_i32(a,uint32(l0)+uint32(_consts[83]))
ag= *_i32(a,uint32(l0)+uint32(_consts[79]))
ah= *_i32(a,uint32(A))
ai= *_i32(a,uint32(ah)+4)
l=m.T0[ai].(func(*base.Module,int32,int32,int32)int32)(m,A,ag,c<<2)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if l==0{goto b
}
B= *_i32(a,uint32(l0)+uint32(_consts[78]))
C=(c-B)<<2
if C!=0{goto l
}
m: *_i32(a,uint32(l0)+uint32(_consts[79]))=l
*_i32(a,uint32(l0)+uint32(_consts[78]))=c
b:if b==0{goto c
}
D=b&3
E=y<<2
F= *_i32(a,uint32(l0)+uint32(_consts[79]))
G=0
if 4<=uint32(b){goto n
}
o=G
o:p=o+9582939
q=F+(o<<2+E)
I=D
p:ao=int32(*_i8(a,uint32(p)))
*_i32(a,uint32(q))=ao
J=1
K=I-J
if K!=0{p=p+J
q=q+4
I=K
goto p
}
c: *_i32(a,uint32(l0)+uint32(_consts[76]))=j
ap= *_i32(a,uint32(l0)+440)
if ap!=0{goto q
}
L=2
r:Fn14485(m,l0,L,l1,l2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
N= *_i32(a,uint32(l0)+uint32(_consts[76]))
ar=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if ar==0{f=0
goto s
}
as=Fn37997(m,9358035)
a=m.M
f=as+1
s:r=N+f
s= *_i32(a,uint32(l0)+uint32(_consts[78]))
if uint32(r)<uint32(s){goto d
}
if s!=0{goto t
}
O=256
u:g=O
v:if uint32(g)<=uint32(r){g=g<<1
goto v
}
P= *_i32(a,uint32(l0)+uint32(_consts[83]))
at= *_i32(a,uint32(l0)+uint32(_consts[79]))
au= *_i32(a,uint32(P))
av= *_i32(a,uint32(au)+4)
t=m.T0[av].(func(*base.Module,int32,int32,int32)int32)(m,P,at,g<<2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if t==0{goto d
}
Q= *_i32(a,uint32(l0)+uint32(_consts[78]))
R=(g-Q)<<2
if R!=0{goto w
}
x: *_i32(a,uint32(l0)+uint32(_consts[79]))=t
*_i32(a,uint32(l0)+uint32(_consts[78]))=g
d:if f==0{goto e
}
S=f&3
T=N<<2
U= *_i32(a,uint32(l0)+uint32(_consts[79]))
V=0
if 4<=uint32(f){goto y
}
v=V
z:w=v+9358034
x=U+(v<<2+T)
X=S
A:aB=int32(*_i8(a,uint32(w)))
*_i32(a,uint32(x))=aB
Y=1
Z=X-Y
if Z!=0{w=w+Y
x=x+4
X=Z
goto A
}
e: *_i32(a,uint32(l0)+uint32(_consts[76]))=r
aC=Fn14597(m,l0,93,aa)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
return
f:ac=Fn14597(m,l0,93,-1)
a=m.M
ad=m.ExcPending
if ad==0{goto g
}
a:return
i:z=k
goto j
l:base.MemoryFill(m,l+B<<2,int32(0),C)
goto m
n:d=G
e=E+F
B:ak=int32(*_i8(a,uint32(d)+uint32(_consts[89])))
*_i32(a,uint32(e+12))=ak
al=int32(*_i8(a,uint32(d)+uint32(_consts[90])))
*_i32(a,uint32(e+8))=al
H=4
am=int32(*_i8(a,uint32(d)+uint32(_consts[91])))
*_i32(a,uint32(e+H))=am
an=int32(*_i8(a,uint32(d)+uint32(_consts[88])))
*_i32(a,uint32(e))=an
n=d+H
if b&-4!=n{d=n
e=e+16
goto B
}
if D==0{goto c
}
o=n
goto o
q:L=16
goto r
t:O=s
goto u
w:base.MemoryFill(m,t+Q<<2,int32(0),R)
goto x
y:h=V
i=U+T
C:ax=int32(*_i8(a,uint32(h)+uint32(_consts[93])))
*_i32(a,uint32(i+12))=ax
ay=int32(*_i8(a,uint32(h)+uint32(_consts[94])))
*_i32(a,uint32(i+8))=ay
W=4
az=int32(*_i8(a,uint32(h)+uint32(_consts[95])))
*_i32(a,uint32(i+W))=az
aA=int32(*_i8(a,uint32(h)+uint32(_consts[92])))
*_i32(a,uint32(i))=aA
u=h+W
if f&-4!=u{h=u
i=i+16
goto C
}
if S==0{goto e
}
v=u
goto z
}
func Fn16824(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ac,ad,ae,v,w,af,f,c,ag,ah,x,g,b,y,z,A int32
var ai,aj,B,ak,h,al,C,i,D,e,E,j,k,l,F,G int32
var H,n,I,o,am,an,d,ao,ap,aq,J,ar,K,as,at,L int32
var au,N,O,P,av,p,q,r,Q,R,S,s,T,t,U,aw int32
var ax,ay,az,V,aA,W,aB,X,aC,u,aD,aE,Y,aF,aG,Z int32
var aH,aI,aa,aJ,aK,aL,ab,aM int32
ac= *_i32(a,uint32(l0)+924)
if ac==0{goto g
}
f= *_i32(a,uint32(l1)+8)
if uint32(f)<2{goto b
}
c= *_i32(a,uint32(l1))
ag=int32(*_u8(a,uint32(c)+1))
ah=int32(*_u8(a,uint32(c)))
x=2
g=f-x
*_i32(a,uint32(l1)+8)=g
*_i32(a,uint32(l1))=c+x
if g==0{goto b
}
if g!=ah<<8|ag{goto b
}
b=int32(*_u8(a,uint32(c)+2))
y=3
z=f-y
*_i32(a,uint32(l1)+8)=z
A=c+y
*_i32(a,uint32(l1))=A
if b==z{goto h
}
b:Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9121362,1973,8710213)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
B=0
Fn16899(m,l0,50,110,B,B)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
return 0
g:Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9121362,1961,8710213)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
v=110
w=0
Fn16899(m,l0,v,v,w,w)
a=m.M
af=m.ExcPending
if af==0{return 0
}
a:return 0
h:h= *_i32(a,uint32(l0)+2212)
if 0<=h{goto i
}
Fn17928(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn17929(m,9121362,1979,8710213)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
ab=0
Fn16899(m,l0,80,786691,ab,ab)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
return 0
i:if h==0{goto c
}
al= *_i32(a,uint32(l0)+2208)
C=h
i=al
j:D=C-1
e=int32(*_u8(a,uint32(i)))
if uint32(D)<uint32(e){goto c
}
E=i+1
if e!=b{goto d
}
j=0
if b==j{o=j
goto e
}
k=A
l=E
F=b
k:G=int32(*_u8(a,uint32(k)))
H=int32(*_u8(a,uint32(l)))
if G==H{goto l
}
o=G-H
e:if o!=0{goto d
}
am= *_i32(a,uint32(l0)+908)
Fn18829(m,am,9121362,1998)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d=Fn18826(m,b,9121362,1999)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l0)+908)=d
if d==0{goto m
}
K= *_i32(a,uint32(l1)+8)
if uint32(K)<uint32(b){goto n
}
N= *_i32(a,uint32(l1))
if b!=0{goto o
}
p: *_i32(a,uint32(l1)+8)=K-b
*_i32(a,uint32(l1))=b+N
*_i32(a,uint32(l0)+912)=b
O= *_i32(a,uint32(l0)+1896)
P= *_i32(a,uint32(O)+760)
if P!=0{goto q
}
W=0
*_i32(a,uint32(l0)+2236)=W
aB= *_i32(a,uint32(l0)+952)
if aB==W{goto r
}
s:return 1
c:Fn17928(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17929(m,9121362,1994,8710213)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aa=0
Fn16899(m,l0,50,110,aa,aa)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
return 0
d:Z=D-e
if Z!=0{C=Z
i=e+E
goto j
}
goto c
l:n=1
I=F-n
if I!=0{k=k+n
l=l+n
F=I
goto k
}
o=j
goto e
m: *_i32(a,uint32(l0)+912)=0
Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9121362,2002,8710213)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
J=0
Fn16899(m,l0,80,786691,J,J)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
return 0
n:Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9121362,2006,8710213)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
L=0
Fn16899(m,l0,50,110,L,L)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
return 0
o:base.MemoryCopy(m,d,N,b)
goto p
q:av= *_i32(a,uint32(O)+764)
if b==av{goto t
}
u:U=0
*_i32(a,uint32(l0)+2236)=U
aw= *_i32(a,uint32(l0)+952)
if aw!=U{return 1
}
v:Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9121362,2024,8710213)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
V=0
Fn16899(m,l0,80,786691,V,V)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
return 0
w:ax= *_i32(a,uint32(l0)+952)
if ax==0{goto v
}
return 1
t:p=0
if b==p{t=p
goto f
}
q=P
r=d
Q=b
x:R=int32(*_u8(a,uint32(q)))
S=int32(*_u8(a,uint32(r)))
if R==S{goto y
}
t=R-S
f:if t==0{goto w
}
goto u
y:s=1
T=Q-s
if T!=0{q=q+s
r=r+s
Q=T
goto x
}
t=p
goto f
r:X=Fn18843(m,d,b,9121362,2027)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
u= *_i32(a,uint32(l0)+1896)
*_i32(a,uint32(u)+760)=X
if X!=0{aG= *_i32(a,uint32(l0)+912)
*_i32(a,uint32(u)+764)=aG
goto s
}
*_i32(a,uint32(u)+764)=0
Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9121362,2030,8710213)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Y=0
Fn16899(m,l0,80,786691,Y,Y)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
return 0
}
func Fn18024(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var C,ac,b,c,f,D,ad,p,g,E,ae,e,h,q,r,k int32
var F,l,G,af,s,H,ag,t,I,J,ah,u,K,ai,v,w int32
var L,aj,N,ak,al,O,x,d,i,P,Q,R,am,y,S,an int32
var z,T,U,ao,n,V,ap,o,W,X,Y,Z,aa,A,ab,B int32
var aq,ar,as,j int32
C=0
if l0!=0{goto f
}
g:b=24173504
h:if l3<=0{goto i
}
c=l3
f=l2
j:D=int32(*_i8(a,uint32(f)))
if D<0{goto c
}
ad=int32(*_u8(a,uint32(D+b)))
if ad!=224{goto c
}
p=1
if p<c{c=c-p
f=f+p
goto j
}
return 0
f:ac=int32(*_u8(a,uint32(l0)+88))
if ac&2!=0{b=24173376
goto h
}
goto g
a:return j
b:q= -1
if e&3!=0{j=q
goto a
}
if e==0{goto k
}
if 5<=e{goto l
}
d=l1
i=h
P=3
m:Q=255
R=int32(*_i8(a,uint32(i)))
if 0<=R{goto n
}
y=Q
o:S=int32(*_i8(a,uint32(i)+1))
if 0<=S{goto p
}
z=Q
q:T=255
U=int32(*_i8(a,uint32(i)+2))
if 0<=U{goto r
}
n=T
s:V=int32(*_i8(a,uint32(i)+3))
if 0<=V{goto t
}
o=T
u:if base.I32_extend8_s(y|z|n|o)<0{j=q
goto a
}
W=255
X=z&W<<12|y&W<<18
Y=n<<6&16320
if l4== -1{goto v
}
A=l4
w:ab=X|Y
B=int32(uint32(X)>>16)
switch A-1{case 0:goto x
case 1:goto y
default:}
*_u8(a,uint32(d))=uint8(B)
ar=o|Y
*_u8(a,uint32(d)+2)=uint8(ar)
as=int32(uint32(ab)>>8)
*_u8(a,uint32(d)+1)=uint8(as)
d:j=P-A
goto a
i:e=l3
h=l2
goto b
c:if uint32(c)<4{goto z
}
g=0
A:E=int32(*_i8(a,uint32(l2+l3-1+g)))
if E<0{goto e
}
ae=int32(*_u8(a,uint32(E+b)))
if ae&236!=224{goto e
}
if 4<c+g{g=g-1
goto A
}
j= -1
goto a
z:e=c
h=f
goto b
B:e=c+g
h=f
goto b
e:goto B
k:return 0
l:r=C
k=C
C:F=255
l=h+r
G=int32(*_i8(a,uint32(l)))
if 0<=G{goto D
}
s=F
E:H=int32(*_i8(a,uint32(l+1)))
if 0<=H{goto F
}
t=F
G:I=255
J=int32(*_i8(a,uint32(l+2)))
if 0<=J{goto H
}
u=I
I:K=int32(*_i8(a,uint32(l+3)))
if 0<=K{goto J
}
v=I
K:if base.I32_extend8_s(s|t|u|v)<0{j=q
goto a
}
w=l1+k
L=u<<6
aj=v|L
*_u8(a,uint32(w+2))=uint8(aj)
N=t<<12
ak=int32(uint32(N|L&16128)>>8)
*_u8(a,uint32(w+1))=uint8(ak)
al=int32(uint32(N&983040|s<<18)>>16)
*_u8(a,uint32(w))=uint8(al)
O=k+3
x=r+4
if x<e-4{r=x
k=O
goto C
}
d=l1+O
i=h+x
P=k+6
goto m
D:af=int32(*_u8(a,uint32(G+b)))
s=af
goto E
F:ag=int32(*_u8(a,uint32(H+b)))
t=ag
goto G
H:ah=int32(*_u8(a,uint32(b+J)))
u=ah
goto I
J:ai=int32(*_u8(a,uint32(K+b)))
v=ai
goto K
n:am=int32(*_u8(a,uint32(R+b)))
y=am
goto o
p:an=int32(*_u8(a,uint32(S+b)))
z=an
goto q
r:ao=int32(*_u8(a,uint32(b+U)))
n=ao
goto s
t:ap=int32(*_u8(a,uint32(V+b)))
o=ap
goto u
v:Z=255
aa=61
A=base.B2i32(o&Z==aa)+base.B2i32(n&Z==aa)
goto w
x: *_u8(a,uint32(d))=uint8(B)
aq=int32(uint32(ab)>>8)
*_u8(a,uint32(d)+1)=uint8(aq)
goto d
y: *_u8(a,uint32(d))=uint8(B)
goto d
}
func Fn18559(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Q,R,S,f,r,T,U,V,W,s,t,g,X,u,v,j int32
var Y,Z,aa,ab,h,w,ac,ad,ae,af,k,ag,i,d,ah,ai int32
var aj,x,y,ak,al,am,an,l,ao,b,ap,aq,ar,z,A,B int32
var as,at,C,D,au,av,aw,ax,ay,E,F,az,aA,G,H,aB int32
var aC,n,aD,o,aE,aF,aG,aH,p,I,aI,aJ,aK,J,aL,aM int32
var K,aN,q,L,N,aO,aP,c,e,O,P,aQ,aR,aS,aT,aU int32
var aV,aW int32
Q=m.G0
R=m.G4
if Q-R<65536{goto m
}
S=m.G0
f=S-16
m.G0=f
*_i32(a,uint32(f)+12)=0
r= *_i32(a,uint32(l0))
if r!=0{goto n
}
g=l1
o:X= *_i32(a,uint32(l0)+48)
if X!=0{i=g
goto d
}
u= *_i32(a,uint32(g)+48)
v= *_i32(a,uint32(g))
if v==0{goto g
}
if u!=0{goto g
}
j=0
Y=Fn18561(m,l0,v,j,-1,j)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{c=j
goto b
}
d=g
e:ah= *_i32(a,uint32(d)+48)
if ah!=0{goto p
}
x= *_i32(a,uint32(d)+8)
if x==0{b=d
goto c
}
y= *_i32(a,uint32(x)+68)
if y==0{b=d
goto c
}
ak=m.T0[y].(func(*base.Module,int32)int32)(m,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{b=d
goto c
}
q:Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9133819,186,8551988)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
l=0
Fn17930(m,6,103,l,l)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c=l
b:e= *_i32(a,uint32(f)+12)
if e==0{goto h
}
O= *_i32(a,uint32(e)+20)
P=1
*_i32(a,uint32(e)+20)=O-P
if P<O{goto h
}
Fn18565(m,e)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn18789(m,17,e,e+40)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(e)+24)
Fn19031(m,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(e)+28)
Fn19451(m,aU,11585)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn18829(m,e,9133819,1769)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
h:m.G0=f+16
return c
m:base.Wasm_trap_unreachable()
for{}
c:ap= *_i32(a,uint32(l0)+48)
if ap!=0{goto r
}
A= *_i32(a,uint32(l0)+8)
if A==0{goto i
}
B= *_i32(a,uint32(A)+68)
if B==0{goto i
}
as=m.T0[B].(func(*base.Module,int32)int32)(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
C= *_i32(a,uint32(l0)+48)
if as!=0{o=C
goto j
}
D=C
s:if D!=0{goto t
}
i:au= *_i32(a,uint32(b)+48)
if au==0{goto u
}
t:av=Fn18563(m,l0,b,4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
G=av
v:H=1
if G==H{c=H
goto b
}
f:Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9133819,194,8551988)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
n=0
Fn17930(m,6,153,n,n)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c=n
goto b
d:if i!=0{d=i
goto e
}
b=0
goto c
k:ac= *_i32(a,uint32(l0)+48)
if ac!=0{i=h
goto d
}
ad= *_i32(a,uint32(h))
if w==ad{d=h
goto e
}
Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9133819,179,8551988)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
k=0
Fn17930(m,6,101,k,k)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c=k
goto b
n:T= *_i32(a,uint32(l0)+48)
if T!=0{i=l1
goto d
}
U= *_i32(a,uint32(l1)+48)
if U==0{h=l1
w=r
goto k
}
V=Fn18560(m,f+12,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto w
}
s= *_i32(a,uint32(f)+12)
t= *_i32(a,uint32(l0))
if t!=0{h=s
w=t
goto k
}
g=s
goto o
a:return 0
w:c=0
goto b
g:aa=Fn18562(m,l0,u)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{d=g
goto e
}
c=0
goto b
p:ai=Fn18426(m,d,4)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{goto q
}
b=d
goto c
j:if o==0{goto l
}
aE= *_i32(a,uint32(b)+48)
if aE!=0{goto x
}
aH= *_i32(a,uint32(l0)+52)
if aH!=0{goto l
}
*_i32(a,uint32(f)+8)=o
p=0
I=Fn18564(m,b,p,f+8,p)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if I==0{goto y
}
aM= *_i32(a,uint32(l0)+48)
K=Fn18446(m,aM,I,4)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(l0)+52)=K
c=base.B2i32(K!=0)
goto b
u:ax= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(b))
if ax!=ay{goto f
}
E= *_i32(a,uint32(l0)+8)
if E==0{goto f
}
F= *_i32(a,uint32(E)+76)
if F==0{goto f
}
az=m.T0[F].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
G=az
goto v
r:aq=Fn18426(m,l0,4)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
z= *_i32(a,uint32(l0)+48)
if aq!=0{D=z
goto s
}
o=z
goto j
l:q=0
L= *_i32(a,uint32(b)+8)
if L==q{c=q
goto b
}
N= *_i32(a,uint32(L)+72)
if N==0{c=q
goto b
}
aO=m.T0[N].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
c=aO
goto b
x:aF=Fn18427(m,l0,b,4)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
c=aF
goto b
y:Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17929(m,9133819,222,8551988)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
J=0
Fn17930(m,6,101,J,J)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
c=p
goto b
}
func Fn19713(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var Q,R,S,e,o,T,y,d,U,z,V,W,X,Y,Z,aa int32
var ab,f,A,p,ac,ad,ae,B,q,b,af,ag,r,ah,c,ai int32
var C,aj,ak,al,D,am,an,ao,E,ap,F,aq,ar,i,as,at int32
var au,j,s,t,av,aw,ax,ay,az,aA,aB,G,g,aC,aD,aE int32
var aF,aG,aH,k,aI,aJ,aK,h,u,v,aL,aM,aN,aO,aP,aQ int32
var H,aR,I,J,aS,aT,K,L,N,O,w,x,l,aU,aV,P int32
var aW,aX,aY,aZ,a0,n int32
_,_,_,_,_,_,_,_,_,_,_,_,_=ad,aj,am,aq,av,ax,az,aC,aE,aG,aL,aN,aP
Q=m.G0
R=m.G4
if Q-R<65536{goto k
}
S=m.G0
e=S-48
m.G0=e
if l1!=0{goto l
}
o=0
m:T= *_i32(a,uint32(o)+8)
*_i32(a,uint32(e)+44)=T
y= *_i32(a,uint32(o))
d=Fn19680(m,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if d==0{goto n
}
z= *_i32(a,uint32(d)+8)
if z!=0{goto o
}
Z= *_i32(a,uint32(d)+20)
aa=m.T0[Z].(func(*base.Module,int32,int32,int32)int32)(m,0,e+44,y)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
f=aa
p:if f==0{goto q
}
A= *_i32(a,uint32(d)+28)
if A!=0{goto r
}
B= *_i32(a,uint32(d)+36)
if B!=0{goto s
}
J= *_i32(a,uint32(d)+44)
if J==0{goto e
}
aS=m.T0[J].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,f,l0,l2)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
K=0
L=base.B2i32(aS!=0)
t:w=0
x=K
l=L
f:Fn19451(m,w,11122)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn18829(m,x,9125373,130)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
P= *_i32(a,uint32(d)+8)
if P!=0{goto u
}
aZ= *_i32(a,uint32(d)+16)
m.T0[aZ].(func(*base.Module,int32))(m,f)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
n=l
c:m.G0=e+48
return n
k:base.Wasm_trap_unreachable()
for{}
l:o=l1+8
goto m
a:return 0
n:n=0
goto c
o:V=m.T0[z].(func(*base.Module)int32)(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn17080(m,0,e+44,y,V)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
f=X
goto p
q:n=0
goto c
g:O=0
w=O
x=N
l=O
goto f
e:N=0
goto g
r:p=m.T0[A].(func(*base.Module,int32,int32)int32)(m,d,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if p==0{goto e
}
*_i32(a,uint32(e)+40)=p
*_i32(a,uint32(e)+36)=9844351
*_i32(a,uint32(e)+32)=l2
ad=Fn17237(m,l0,8605479,e+32)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
K=p
L=1
goto t
s:q=0
b=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,d,f,q)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if b==0{N=q
goto g
}
ag= *_i32(a,uint32(d)+4)
r=ag&4
ah=m.G0
c=ah-80
m.G0=c
if b==0{goto b
}
if r!=0{goto v
}
w: *_i32(a,uint32(c)+68)=9844351
*_i32(a,uint32(c)+64)=l2
aj=Fn17237(m,l0,8605332,c- -64)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if b==0{goto x
}
al= *_i32(a,uint32(b))
D=al
y:if D==0{goto z
}
A:if b==0{goto B
}
ao= *_i32(a,uint32(b))
E=ao
C:if E<=0{goto b
}
if r==0{goto D
}
E: *_i32(a,uint32(c)+52)=9844351
*_i32(a,uint32(c)+48)=l2
aq=Fn17237(m,l0,8605332,c+48)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
D:i=0
if b==i{j=i
goto h
}
as= *_i32(a,uint32(b))
if as<=i{j=i
goto h
}
at= *_i32(a,uint32(b)+4)
au= *_i32(a,uint32(at+0))
j=au
h:s= *_i32(a,uint32(j)+8)
t= *_i32(a,uint32(j)+4)
if t!=0{goto F
}
az=Fn17213(m,l0,s)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
i:if b==0{goto G
}
aB= *_i32(a,uint32(b))
G=aB
H:if G<2{goto b
}
g=1
I:if r!=0{goto J
}
aG=Fn17237(m,l0,9716809,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
K:k=0
if b==k{h=k
goto d
}
if g<0{h=k
goto d
}
aI= *_i32(a,uint32(b))
if aI<=g{h=k
goto d
}
aJ= *_i32(a,uint32(b)+4)
aK= *_i32(a,uint32(aJ+g<<2))
h=aK
d:u= *_i32(a,uint32(h)+8)
v= *_i32(a,uint32(h)+4)
if v==0{goto L
}
if u==0{goto M
}
*_i32(a,uint32(c)+4)=u
*_i32(a,uint32(c))=v
aP=Fn17237(m,l0,8608505,c)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
j:H=g+1
if b==0{goto N
}
aR= *_i32(a,uint32(b))
I=aR
O:if H<I{g=H
goto I
}
b:m.G0=c+80
w=b
x=q
l=1
goto f
P:if b==0{goto Q
}
ap= *_i32(a,uint32(b))
F=ap
R:if F<=0{goto b
}
goto E
v:if b==0{goto S
}
ai= *_i32(a,uint32(b))
C=ai
T:if C!=0{goto P
}
goto w
S:C= -1
goto T
x:D= -1
goto y
z:am=Fn17213(m,l0,9790002)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto A
B:E= -1
goto C
Q:F= -1
goto R
F:if s!=0{goto U
}
ax=Fn17213(m,l0,t)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto i
U: *_i32(a,uint32(c)+36)=s
*_i32(a,uint32(c)+32)=t
av=Fn17237(m,l0,8608505,c+32)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto i
G:G= -1
goto H
J:aC=Fn17237(m,l0,9843598,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(c)+20)=9844351
*_i32(a,uint32(c)+16)=l2
aE=Fn17237(m,l0,8605332,c+16)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto K
L:aL=Fn17213(m,l0,u)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto j
M:aN=Fn17213(m,l0,v)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto j
N:I= -1
goto O
u:aW=m.T0[P].(func(*base.Module)int32)(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17094(m,f,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
n=l
goto c
}
func Fn20229(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,P,d,D,E,e,j,f,n,k,l,o,p,Q,R,S int32
var F,G,T,t,u,U,V,W,q,c,r,s,h,i,H,I int32
var X,Y,Z,v,aa,J,K,ab,ac,w,ad,ae,af,ag,x,ah int32
var y,ai,aj,ak,z,al,am,an,ao,ap,A,aq,B,ar,L,as int32
var at,au,av,N,O,aw,ax,C,ay,b int32
g=0
P=m.G0
d=P-16
m.G0=d
if l0==g{b=g
goto b
}
D=1
if l1==0{b=D
goto b
}
E= *_i32(a,uint32(l1))
if E==0{b=D
goto b
}
e=l1
j=0
f=E
n=g
k=g
l=g
o=g
p=g
i:Q=int32(*_u8(a,uint32(f)))
switch Q-105{case 0:goto j
default:q=j
c=n
r=k
s=l
h=o
i=p
case 2:goto k
case 11:goto l
}
c:H=e+20
I= *_i32(a,uint32(H))
if I!=0{e=H
j=q
f=I
n=c
k=r
l=s
o=h
p=i
goto i
}
if c==0{goto d
}
X= *_i32(a,uint32(c)+4)
if X!=5{goto m
}
J= *_i32(a,uint32(c)+8)
if J==0{goto n
}
ae=int32(*_u8(a,uint32(l0)+80))
if ae&2!=0{goto o
}
y= *_i32(a,uint32(c)+12)
ai= *_i32(a,uint32(l0)+784)
if y!=ai{goto p
}
if y==0{goto d
}
base.MemoryCopy(m,l0+796,J,y)
d:if h==0{goto g
}
am=Fn18900(m,h,d+12)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{goto q
}
B= *_i32(a,uint32(d)+12)
if uint32(B-16)<4294967281{goto r
}
ar= *_i32(a,uint32(l0)+64)
if ar==B{goto g
}
*_i32(a,uint32(l0)+776)=0
*_i32(a,uint32(l0)+64)=B
g:L=1
if i==0{b=L
goto b
}
as=Fn18900(m,i,d+8)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto s
}
au= *_i32(a,uint32(l0)+60)
av= *_i32(a,uint32(d)+8)
if au==av{b=L
goto b
}
N=412
O=105
t:Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9134324,N,8568340)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
C=0
Fn17930(m,57,O,C,C)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
b=C
b:m.G0=d+16
return b
e:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9112514,u,8673796)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(d))=f
Fn17930(m,57,252,9040380,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b=0
goto b
u:if l==0{q=j
c=e
r=k
s=e
h=o
i=p
goto c
}
u=68
goto e
f:q=j
c=n
r=k
s=l
h=o
i=p
goto c
l:F=int32(*_u8(a,uint32(f)+1))
if F!=97{goto v
}
G=int32(*_u8(a,uint32(f)+2))
if G!=103{goto w
}
T=int32(*_u8(a,uint32(f)+3))
t=0-T
h:if t==0{goto u
}
goto f
k:S=Fn37990(m,8762351,f+1)
a=m.M
if S!=0{goto f
}
if k==0{q=j
c=n
r=e
s=l
h=o
i=e
goto c
}
u=57
goto e
j:R=Fn37990(m,8762365,f+1)
a=m.M
if R!=0{goto f
}
if j==0{q=e
c=n
r=k
s=l
h=e
i=p
goto c
}
u=46
goto e
v:t=97-F
goto h
w:t=103-G
goto h
a:return 0
m:Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9134324,367,8568340)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=0
Fn17930(m,57,103,v,v)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b=v
goto b
n:K= *_i32(a,uint32(c)+12)
if!(17<=uint32(K)){*_i32(a,uint32(l0)+784)=K
goto d
}
Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9134324,373,8568340)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
w=0
Fn17930(m,57,118,w,w)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b=w
goto b
o:Fn17928(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn17929(m,9134324,379,8568340)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
x=0
Fn17930(m,57,524550,x,x)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b=x
goto b
p:Fn17928(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17929(m,9134324,383,8568340)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
z=0
Fn17930(m,57,118,z,z)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
b=z
goto b
q:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9134324,392,8568340)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
A=0
Fn17930(m,57,103,A,A)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
b=A
goto b
r:b=0
goto b
s:N=408
O=103
goto t
}
func Fn20673(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bi,b,aj,c,j,ak,k,bj,al,s,bk,am,bl,bm,bn,an int32
var bo,ao,A,bp,d,B,l,n,ap,aq,t,C,D,o,ar,as int32
var at,E,F,au,e,G,H,av,aw,I,ax,J,ay,K,az,L int32
var aA,aB,aC,aD,aE,bq,br,aF,aG,N,bs,aH,bt,f,O,g int32
var P,aI,Q,R,bu,p,aJ,aK,aL,aM,S,T,aN,u,aO,U int32
var aP,V,aQ,W,aR,aS,aT,X,Y,aU,Z,aV,aW,aa,aX,aY int32
var aZ,ab,bv,bw,ac,ad,a0,v,bx,a1,by,ae,a2,a3,af,a4 int32
var a5,a6,a7,a8,q,a9,bz,bA,bB,r,w,ag,ba,x,bC,h int32
var ah,ai,bD,i,y,bE,bb,bc,bd,bF,z,bG,bH,be int32
var bI,bJ,bf,bg,bh int64
bi=m.G0
b=bi-32
m.G0=b
aj= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(aj)+28)
j= *_i32(a,uint32(aj)+24)
ak=c+j
k=Fn18720(m,ak+j*c,1024,9118877,333)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if k==0{goto c
}
*_i32(a,uint32(b)+4)=j
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+24)=c
*_i32(a,uint32(b)+20)=j
*_i32(a,uint32(b))=k
al=10
s=k+j<<(uint(al)%32)
*_i32(a,uint32(b)+8)=s
*_i32(a,uint32(b)+16)=s+c<<(uint(al)%32)
bk= *_i32(a,uint32(l0)+8)
am=16
bl=Fn20659(m,l1,bk,l0+am,b+am)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{goto d
}
bn= *_i32(a,uint32(l0)+188)
an=bn<<10
if an!=0{goto e
}
f:if c!=0{goto g
}
h:Fn20667(m,b+16,b+8,b)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(b)+4)
if br==0{goto i
}
aF=0
aG=aF
N=aF
j:bs= *_i32(a,uint32(b))
aH=bs+N
bt=m.G0
f=bt-16
O=256
g=1
k:P=int32(uint32(O)>>1)
if P!=0{goto l
}
X=g<<1
m:if X<256{O=P
g=X
goto k
}
Y=0
n:aU=aH+Y
bh=int64(*_u32(a,uint32(aU)))
Z=base.I32_wrap_i64(int64(uint64(bh*8395782&4294967294*8380417+bh*41978)>>32))
aV=Z-8380417
aW= -1
aa=aV&(Z^aW)>>31
*_i32(a,uint32(f)+12)=aa
aX=aa^aW
*_i32(a,uint32(f)+12)=aX
*_i32(a,uint32(aU))=aV&aX|Z&aa
aY=Y+4
if aY!=1024{Y=aY
goto n
}
aZ=aG+1
ab= *_i32(a,uint32(b)+4)
if uint32(aZ)<uint32(ab){aG=aZ
N=N+1024
goto j
}
if ab==0{goto o
}
bv= *_i32(a,uint32(l0)+176)
bw= *_i32(a,uint32(b))
ac=bv
ad=bw
a0=0
p:v=0
q:bx= *_i32(a,uint32(v+ac))
a1=v+ad
by= *_i32(a,uint32(a1))
ae=bx+by
a2=ae-8380417
a3= -1
af=a2&(ae^a3)>>31
*_i32(a,uint32(b)+28)=af
a4=af^a3
*_i32(a,uint32(b)+28)=a4
*_i32(a,uint32(a1))=a4&a2|ae&af
a5=v+4
if a5!=1024{v=a5
goto q
}
a6=1024
a7=a0+1
if a7!=ab{ac=ac+a6
ad=ad+a6
a0=a7
goto p
}
a8=0
q=a8
a9=a8
r:bz= *_i32(a,uint32(b))
bA= *_i32(a,uint32(l2))
bB= *_i32(a,uint32(l3))
r=0
s:w=r+(bA+q)
ag= *_i32(a,uint32(bz+q+r))
*_i32(a,uint32(w))=int32(uint32(ag)>>13)
ba=bB+q+r
x=ag&8191
*_i32(a,uint32(ba))=x
bC=m.G0
h=bC-16
ah= -1
*_i32(a,uint32(h)+12)=ah
ai=0
*_i32(a,uint32(h)+12)=ai
bD= *_i32(a,uint32(w))
if 4096<uint32(x){goto t
}
i=ai
u: *_i32(a,uint32(h)+12)=i
y=i^ -1
*_i32(a,uint32(h)+12)=y
*_i32(a,uint32(ba))=y&x|i&(ai&(ag|-8192)|ah&(x+8372225))
bE= *_i32(a,uint32(w))
*_i32(a,uint32(h)+12)=i
*_i32(a,uint32(h)+12)=y
*_i32(a,uint32(w))=bE&y|i&(bD+1)
bb=r+4
if bb!=1024{r=bb
goto s
}
bc=1
bd=a9+bc
bF= *_i32(a,uint32(b)+4)
if uint32(bd)<uint32(bF){q=q+1024
a9=bd
goto r
}
z=bc
b:Fn18832(m,k,ak<<10)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
Fn18829(m,k,9118877,365)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
be=z
v:m.G0=b+32
return be
a:return 0
c:be=0
goto v
d:z=0
goto b
e:bo= *_i32(a,uint32(l0)+184)
base.MemoryCopy(m,s,bo,an)
goto f
g:ao=0
A=s
w:bp=m.G0
d=bp-16
B=256
l=1
x:n=int32(uint32(B)>>1)
if 0<l{goto y
}
z:aD=l<<1
if aD<256{B=n
l=aD
goto x
}
aE=ao+1
if uint32(aE)<uint32(c){ao=aE
A=A+1024
goto w
}
goto h
y:ap=2
aq=0
t=aq
C=A
D=aq
A:if n!=0{goto B
}
C:aC=D+1
if aC!=l{t=t+B&510
C=C+n<<3
D=aC
goto A
}
goto z
B:bI=int64(*_u32(a,uint32(l<<(uint(ap)%32)+24439360+D<<2)))
o=C
ar=t
D:as= *_i32(a,uint32(o))
at=o+n<<(uint(ap)%32)
bJ=int64(*_u32(a,uint32(at)))
bf=bJ*bI
E=base.I32_wrap_i64(int64(uint64(bf*4236238847&4294967295*8380417+bf)>>32))
F=8380417
au=E-F
e= -1
G=31
H=au&(E^e)>>(uint(G)%32)
*_i32(a,uint32(d)+12)=H
av=H^e
*_i32(a,uint32(d)+12)=av
aw=au&av|E&H
I=as+aw
ax=I-F
J=ax&(I^e)>>(uint(G)%32)
*_i32(a,uint32(d)+12)=J
ay=J^e
*_i32(a,uint32(d)+12)=ay
*_i32(a,uint32(o))=ay&ax|I&J
K=as-aw
az=K+F
L=K&(az^e)>>(uint(G)%32)
*_i32(a,uint32(d)+12)=L
aA=L^e
*_i32(a,uint32(d)+12)=aA
*_i32(a,uint32(at))=aA&K|az&L
aB=ar+1
if uint32(aB)<uint32(n+t){o=o+4
ar=aB
goto D
}
goto C
i:z=1
goto b
l:aI=2
Q=0
R=aH
E:bu= *_i32(a,uint32(O&510<<(uint(aI)%32)+24439360+(Q^-1)<<2))
p=R
aJ=g
F:aK=p+g<<(uint(aI)%32)
aL= *_i32(a,uint32(aK))
aM= *_i32(a,uint32(p))
S=aL+aM
T=8380417
aN=S-T
u= -1
aO=31
U=aN&(S^u)>>(uint(aO)%32)
*_i32(a,uint32(f)+12)=U
aP=U^u
*_i32(a,uint32(f)+12)=aP
*_i32(a,uint32(p))=aP&aN|S&U
bg=base.I64_extend_i32_u(aM-aL+T)*base.I64_extend_i32_u(8380417-bu)
V=base.I32_wrap_i64(int64(uint64(bg*4236238847&4294967295*8380417+bg)>>32))
aQ=V-T
W=aQ&(V^u)>>(uint(aO)%32)
*_i32(a,uint32(f)+12)=W
aR=W^u
*_i32(a,uint32(f)+12)=aR
*_i32(a,uint32(aK))=aR&aQ|V&W
aS=aJ-1
if aS!=0{p=p+4
aJ=aS
goto F
}
aT=Q+1
if aT!=P{Q=aT
R=R+g<<3
goto E
}
X=g<<1
goto m
o:z=1
goto b
t:i=ah
goto u
}
func Fn22247(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,K,b,L,v,n,N,O,e,P,h,Q,R,S,T,U int32
var V,W,X,Y,Z,aa,w,x,ab,ac,y,ad,ae,af,z,ag int32
var ah,ai,aj,ak,al,am,an,ao,ap,A,aq,ar,o,c,d,as int32
var at,au,av,aw,ax,i,ay,az,aA,p,aB,f,q,B,C,D int32
var r,aC,aD,aE,aF,s,t,aG,u,E,j,F,G,H,k,I int32
var J,aH,aI,aJ,l int32
_=aI
g=0
K=m.G0
b=K-96
m.G0=b
if l2==g{goto j
}
v=l2
k:n=1
if l1==0{l=n
goto e
}
N=Fn37997(m,l1)
a=m.M
O= *_i32(a,uint32(l0))
e=Fn18003(m,O,l1,v)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
h=Fn22226(m,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if e==0{goto l
}
if h==0{goto m
}
if 50<=uint32(N){goto n
}
if e==0{goto o
}
aa= *_i32(a,uint32(e)+12)
w=1
x=int32(uint32(aa)>>(uint(w)%32))&w
p:if x!=0{goto q
}
ae=int32(*_u8(a,uint32(l0)+16))
if ae&2==0{goto r
}
am= *_i32(a,uint32(l0)+340)
Fn17985(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l0)+336)
Fn17981(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l0)+280)=0
A=l0+24
aq=Fn18863(m,b+68,A,256)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{goto g
}
o=b+68
switch h-672{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
default:}
switch h-1096{case 0:goto w
case 1:goto x
case 2:goto y
case 3:goto z
default:}
if h!=64{i=g
goto f
}
c=9
d=24557640
b:as=Fn21668(m,o)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{i=g
goto f
}
au=Fn21663(m,o,-1,d,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{i=g
goto f
}
aw=Fn21669(m,o)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
i=base.B2i32(aw!=0)
f:if i==0{goto g
}
ay=Fn18868(m,b+68)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{goto A
}
g:Fn18876(m,b+68)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
d: *_i32(a,uint32(l0)+336)=e
*_i32(a,uint32(l0)+340)=0
E=l0+284
j=0
B:F=E+j
G=l1+j
H=int32(*_u8(a,uint32(G)))
if H==0{goto C
}
*_u8(a,uint32(F))=uint8(H)
k=j+1
if 49!=k{j=k
goto B
}
I=E+k
J=l1+k
D:aH=0
*_u8(a,uint32(I))=uint8(aH)
aI=Fn37997(m,J)
a=m.M
l=n
e:m.G0=b+96
return l
j:L= *_i32(a,uint32(l0)+4)
v=L
goto k
a:return 0
c:Fn17981(m,e)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
l=0
goto e
l:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9130168,175,9008930)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b))=l1
Fn17930(m,57,122,9071018,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto c
m:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9130168,180,9008930)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+16)=l1
Fn17930(m,57,174,8607290,b+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
n:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9130168,185,9008930)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+32)=l1
Fn17930(m,57,122,8825016,b+32)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto c
o:x=0
goto p
q:Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9130168,191,9008930)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
y=0
Fn17930(m,57,183,y,y)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto c
r:af=int32(*_u8(a,uint32(l0)+284))
if af==0{goto h
}
z=l0+284
ag=Fn18072(m,e,z)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto h
}
Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9130168,213,9008930)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(b)+52)=z
*_i32(a,uint32(b)+48)=l1
Fn17930(m,57,174,8620675,b+48)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto c
h:Fn17981(m,e)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
l=n
goto e
A:p=l0+280
if p==0{goto E
}
aB= *_i32(a,uint32(b+68)+12)
*_i32(a,uint32(p))=aB
E:f=b+68
q=0
B= *_i32(a,uint32(f)+4)
if B==q{goto F
}
r=B
G:aC=int32(*_u8(a,uint32(f)+24))
if aC&1!=0{goto H
}
aF= *_i32(a,uint32(f)+8)
s=r+aF
i:t=s
I:Fn18876(m,b+68)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if t==0{goto d
}
u= *_i32(a,uint32(p))
if u==0{goto d
}
if u==0{goto d
}
base.MemoryCopy(m,A,t,u)
goto d
z:c=11
d=24557726
goto b
y:c=11
d=24557715
goto b
x:c=11
d=24557704
goto b
w:c=11
d=24557693
goto b
u:c=11
d=24557682
goto b
t:c=11
d=24557671
goto b
s:c=11
d=24557660
goto b
v:c=11
d=24557649
goto b
F:C= *_i32(a,uint32(f))
if C==0{s=q
goto i
}
D= *_i32(a,uint32(C)+4)
if D==0{s=q
goto i
}
r=D
goto G
H:aD= *_i32(a,uint32(f)+16)
aE= *_i32(a,uint32(f)+8)
t=r+aD-aE
goto I
C:I=F
J=G
goto D
}
func Fn22786(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var cA,cB,cC,bq,b9,H,hP,cD,hQ,cE,hR,cF,hS,cG,hT,cH int32
var hU,cI,hV,cJ,cK,G,K,bg,bh,aA,cL,hW,hX,hY,cM,cN int32
var hZ,b,cO,w,cP,ca,h0,h1,h2,h3,h4,h5,h6,h7,h8,h9 int32
var ia,ib,ic,id,ie,ig,ih,ii,ij,ik,il,im,in,io,ip,iq int32
var ir,is,it,iu,iv,iw,ix,iy,iz,iA,iB,iC,iD,iE,iF,iG int32
var iH,iI,iJ,iK,iL,iM,iN,iO,iP,iQ,iR,iS,iT,iU,B,l int32
var L,br,g,n,bs,N,bt,O,bu,P,iV,iW,iX,iY,iZ,i0 int32
var i1,i2,bv,bw,bx,by,cQ,bi,cR,cb,cS,i3,cT,i4,cU,i5 int32
var i6,cc,cV,i7,i8,i9,ja,cW,cX,jb,bz,jc,cd,cY,jd,je int32
var ce,jf,c,cZ,x,c0,cf,jg,jh,ji,jj,jk,jl,jm,jn,jo int32
var jp,jq,jr,js,jt,ju,jv,jw,jx,jy,jz,jA,jB,jC,jD,jE int32
var jF,jG,jH,jI,jJ,jK,jL,jM,jN,jO,jP,jQ,jR,jS,jT,jU int32
var jV,jW,jX,jY,jZ,j0,j1,j2,j3,j4,j5,j6,j7,j8,j9,C int32
var o,Q,bA,h,p,bB,R,bC,S,bD,T,ka,kb,kc,kd,ke int32
var kf,kg,kh,bE,bF,bG,bH,c1,bj,c2,cg,c3,ki,c4,kj,c5 int32
var kk,kl,ch,c6,km,kn,ko,kp,c7,c8,ci,c9,da,db,dc,kq int32
var kr,dd,ks,d,de,y,df,cj,kt,ku,kv,kw,kx,ky,kz,kA int32
var kB,kC,kD,kE,kF,kG,kH,kI,kJ,kK,kL,kM,kN,kO,kP,kQ int32
var kR,kS,kT,kU,kV,kW,kX,kY,kZ,k0,k1,k2,k3,k4,k5,k6 int32
var k7,k8,k9,la,lb,lc,ld,le,lf,lg,lh,li,lj,lk,ll,lm int32
var D,q,U,bI,i,r,bJ,V,bK,W,bL,X,ln,lo,lp,lq int32
var lr,ls,lt,lu,bM,bN,bO,bP,dg,bk,dh,ck,di,lv,dj,lw int32
var dk,lx,ly,cl,dl,lz,lA,lB,lC,dm,dn,do,cm,dp,dq,dr int32
var ds,dt,du,cn,bQ,bR,co,dv,cp,dw,bS,I,bl,J,bm,aB int32
var bn,dx,lD,e,dy,z,dz,cq,lE,lF,lG,lH,lI,lJ,lK,lL int32
var lM,lN,lO,lP,lQ,lR,lS,lT,lU,lV,lW,lX,lY,lZ,l3,l4 int32
var l5,l6,l7,l8,l9,ma,mb,mc,md,me,mf,mg,mh,mi,mj,mk int32
var ml,mm,mn,mo,mp,mq,mr,ms,mt,mu,mv,mw,mx,my,mz,mA int32
var E,s,Y,bT,j,t,bU,Z,bV,aa,bW,ab,mB,mC,mD,mE int32
var mF,mG,mH,mI,bX,bY,bZ,b0,dA,bo,dB,cr,dC,mJ,dD,mK int32
var dE,mL,mM,cs,dF,mN,mO,mP,mQ,dG,dH,dI,dJ,ct,cu,mR int32
var f,dK,A,dL,cv,mS,mT,mU,mV,mW,mX,mY,mZ,m0,m1,m2 int32
var m3,m4,m5,m6,m7,m8,m9,na,nb,nc,nd,ne,nf,ng,nh,ni int32
var nj,nk,nl,nm,nn,no,np,nq,nr,ns,nt,nu,nv,nw,nx,ny int32
var nz,nA,nB,nC,nD,nE,nF,nG,nH,nI,nJ,nK,nL,F,u,ac int32
var b1,k,v,b2,ad,b3,ae,b4,af,nM,nN,nO,nP,nQ,nR,nS int32
var nT,b5,b6,b7,b8,dM,bp,dN,cw,dO,nU,dP,nV,dQ,nW,nX int32
var cx,dR,nY,nZ,n0,n1,dS,dT,dU,dV,cy,cz int32
var dW,dX,dY,dZ,d0,d1,d2,d3,n2,d4,d5,d6,d7,d8,d9,ea int64
var eb,n3,ec,n4,ed,n5,ee,n6,ef,n7,eg,n8,eh,n9,ei,oa int64
var ej,ek,el,em,en,eo,ep,eq,er,aC,aD,aE,aF,aG,aH,aI int64
var aJ,ag,ob,ah,oc,ai,od,aj,oe,of,og,oh,oi,es,oj,ok int64
var ol,om,on,oo,op,oq,et,or,os,ot,ou,ov,ow,ox,oy,oz int64
var oA,oB,oC,oD,oE,oF,oG,eu,ev,oH,oI,oJ,oK,oL,oM,oN int64
var oO,oP,oQ,oR,oS,oT,oU,oV,oW,ew,ex,oX,oY,oZ,o0,o1 int64
var o2,o3,o4,o5,o6,o7,o8,o9,pa,pb,pc,ey,ez,pd,pe,pf int64
var pg,ph,pi,pj,pk,eA,pl,pm,pn,po,pp,pq,pr,ps,eB,pt int64
var pu,pv,pw,px,py,pz,pA,eC,pB,pC,pD,pE,pF,pG,pH,pI int64
var eD,pJ,pK,pL,pM,pN,pO,pP,pQ,eE,pR,pS,pT,pU,pV,pW int64
var pX,pY,eF,pZ,p0,p1,p2,p3,p4,p5,p6,p7,eG,p8,p9,qa int64
var qb,qc,qd,qe,qf,eH,qg,qh,qi,qj,qk,ql,qm,qn,qo,qp int64
var qq,qr,qs,qt,qu,qv,eI,eJ,eK,eL,eM,eN,eO,eP,qw,eQ int64
var eR,eS,eT,eU,eV,eW,eX,qx,eY,qy,eZ,qz,e0,qA,e1,qB int64
var e2,qC,e3,qD,e4,qE,e5,e6,e7,e8,e9,fa,fb,fc,fd,aK int64
var aL,aM,aN,aO,aP,aQ,aR,ak,qF,al,qG,am,qH,an,qI,qJ int64
var qK,qL,qM,fe,qN,qO,qP,qQ,qR,qS,qT,qU,ff,qV,qW,qX int64
var qY,qZ,q0,q1,q2,q3,q4,q5,q6,q7,q8,q9,ra,fg,fh,rb int64
var rc,rd,re,rf,rg,rh,ri,rj,rk,rl,rm,rn,ro,rp,rq,fi int64
var fj,rr,rs,rt,ru,rv,rw,rx,ry,rz,rA,rB,rC,rD,rE,rF int64
var rG,fk,fl,rH,rI,rJ,rK,rL,rM,rN,rO,fm,rP,rQ,rR,rS int64
var rT,rU,rV,rW,fn,rX,rY,rZ,r0,r1,r2,r3,r4,fo,r5,r6 int64
var r7,r8,r9,sa,sb,sc,fp,sd,se,sf,sg,sh,si,sj,sk,fq int64
var sl,sm,sn,so,sp,sq,sr,ss,fr,st,su,sv,sw,sx,sy,sz int64
var sA,sB,fs,sC,sD,sE,sF,sG,sH,sI,sJ,ft,sK,sL,sM,sN int64
var sO,sP,sQ,sR,sS,sT,sU,sV,sW,sX,sY,sZ,fu,fv,fw,fx int64
var fy,fz,fA,fB,s0,fC,fD,fE,fF,fG,fH,fI,fJ,s1,fK,s2 int64
var fL,s3,fM,s4,fN,s5,fO,s6,fP,s7,fQ,s8,fR,fS,fT,fU int64
var fV,fW,fX,fY,fZ,aS,aT,aU,aV,aW,aX,aY,aZ,ao,s9,ap int64
var ta,aq,tb,ar,tc,td,te,tf,tg,f0,th,ti,tj,tk,tl,tm int64
var tn,to,f1,tp,tq,tr,ts,tt,tu,tv,tw,tx,ty,tz,tA,tB int64
var tC,tD,tE,f2,f3,tF,tG,tH,tI,tJ,tK,tL,tM,tN,tO,tP int64
var tQ,tR,tS,tT,tU,f4,f5,tV,tW,tX,tY,tZ,t0,t1,t2,t3 int64
var t4,t5,t6,t7,t8,t9,ua,f6,f7,ub,uc,ud,ue,uf,ug,uh int64
var ui,f8,uj,uk,ul,um,un,uo,up,uq,f9,ur,us,ut,uu,uv int64
var uw,ux,uy,ga,uz,uA,uB,uC,uD,uE,uF,uG,gb,uH,uI,uJ int64
var uK,uL,uM,uN,uO,gc,uP,uQ,uR,uS,uT,uU,uV,uW,gd,uX int64
var uY,uZ,u0,u1,u2,u3,u4,u5,ge,u6,u7,u8,u9,va,vb,vc int64
var vd,gf,ve,vf,vg,vh,vi,vj,vk,vl,vm,vn,vo,vp,vq,vr int64
var vs,vt,gg,gh,gi,gj,gk,gl,gm,gn,vu,gp,gq,gr,gs,gt int64
var gu,gv,gw,vv,gx,vw,gy,vx,gz,vy,gA,vz,gB,vA,gC,vB int64
var gD,vC,gE,gF,gG,gH,gI,gJ,gK,gL,gM,a0,a1,a2,a3,a4 int64
var a5,a6,a7,as,vD,at,vE,au,vF,av,vG,vH,vI,vJ,vK,gN int64
var vL,vM,vN,vO,vP,vQ,vR,vS,gO,vT,vU,vV,vW,vX,vY,vZ int64
var v0,v1,v2,v3,v4,v5,v6,v7,v8,gP,gQ,v9,wa,wb,wc,wd int64
var we,wf,wg,wh,wi,wj,wk,wl,wm,wn,wo,gR,gS,wp,wq,wr int64
var ws,wt,wu,wv,ww,wx,wy,wz,wA,wB,wC,wD,wE,gT,gU,wF int64
var wG,wH,wI,wJ,wK,wL,wM,gV,wN,wO,wP,wQ,wR,wS,wT,wU int64
var gW,wV,wW,wX,wY,wZ,w0,w1,w2,gX,w3,w4,w5,w6,w7,w8 int64
var w9,xa,gY,xb,xc,xd,xe,xf,xg,xh,xi,gZ,xj,xk,xl,xm int64
var xn,xo,xp,xq,g0,xr,xs,xt,xu,xv,xw,xx,xy,xz,g1,xA int64
var xB,xC,xD,xE,xF,xG,xH,g2,xI,xJ,xK,xL,xM,xN,xO,xP int64
var xQ,xR,xS,xT,xU,xV,xW,xX,g3,g4,g5,g6,g7,g8,g9,ha int64
var xY,hb,hc,hd,he,hf,hg,hh,hi,xZ,hj,x0,hk,x1,hl,x2 int64
var hm,x3,hn,x4,ho,x5,hp,x6,hq,hr,hs,ht,hu,hv,hw,hx int64
var hy,a8,a9,ba,bb,bc,bd,be,bf,aw,x7,ax,x8,ay,x9,az int64
var ya,yb,yc,yd,ye,hz,yf,yg,yh,yi,yj,yk,yl,ym,hA,yn int64
var yo,yp,yq,yr,ys,yt,yu,yv,yw,yx,yy,yz,yA,yB,yC,hB int64
var hC,yD,yE,yF,yG,yH,yI,yJ,yK,yL,yM,yN,yO,yP,yQ,yR int64
var yS,hD,hE,yT,yU,yV,yW,yX,yY,yZ,y0,y1,y2,y3,y4,y5 int64
var y6,y7,y8,hF,hG,y9,za,zb,zc,zd,ze,zf,zg,hH,zh,zi int64
var zj,zk,zl,zm,zn,zo,hI,zp,zq,zr,zs,zt,zu,zv,zw,hJ int64
var zx,zy,zz,zA,zB,zC,zD,zE,hK,zF,zG,zH,zI,zJ,zK,zL int64
var zM,hL,zN,zO,zP,zQ,zR,zS,zT,zU,hM,zV,zW,zX,zY,zZ int64
var z0,z1,z2,z3,hN,z4,z5,z6,z7,z8,z9,Aa,Ab,hO,Ac,Ad int64
var Ae,Af,Ag,Ah,Ai,Aj,Ak,Al,Am,An,Ao,Ap,Aq,Ar int64
cA= *_i32(a,uint32(l0)+132)
cB=cA+l2
*_i32(a,uint32(l0)+132)=cB
cC=7
bq=(0-l2)&cC
b9= *_i32(a,uint32(l0)+128)
H=b9&cC
if uint32(cA)<=uint32(cB){goto a
}
hP= *_i32(a,uint32(l0)+136)
cD=hP+1
*_i32(a,uint32(l0)+136)=cD
if cD!=0{goto a
}
hQ= *_i32(a,uint32(l0)+140)
cE=hQ+1
*_i32(a,uint32(l0)+140)=cE
if cE!=0{goto a
}
hR= *_i32(a,uint32(l0)+144)
cF=hR+1
*_i32(a,uint32(l0)+144)=cF
if cF!=0{goto a
}
hS= *_i32(a,uint32(l0)+148)
cG=hS+1
*_i32(a,uint32(l0)+148)=cG
if cG!=0{goto a
}
hT= *_i32(a,uint32(l0)+152)
cH=hT+1
*_i32(a,uint32(l0)+152)=cH
if cH!=0{goto a
}
hU= *_i32(a,uint32(l0)+156)
cI=hU+1
*_i32(a,uint32(l0)+156)=cI
if cI!=0{goto a
}
hV= *_i32(a,uint32(l0)+160)
*_i32(a,uint32(l0)+160)=hV+1
a:if H|bq!=0{goto g
}
dv=l1
cp=l2
dw=b9
h:if cp==0{goto b
}
bS=l0- -64
bl=dv
bm=cp
bn=dw
I=bl
J=bm
aB=bn
c:if aB!=0{goto d
}
dx=int32(uint32(J)>>9)
if dx==0{goto d
}
lD=m.G0
e=lD+ -64
dy=I&7
z=I
dz=dx
i:if dy!=0{goto j
}
gw= *_i64(a,uint32(l0))
vv= *_i64(a,uint32(z))
*_i64(a,uint32(e))=gw^vv
gx= *_i64(a,uint32(l0)+8)
vw= *_i64(a,uint32(z)+8)
*_i64(a,uint32(e)+8)=gx^vw
gy= *_i64(a,uint32(l0)+16)
vx= *_i64(a,uint32(z)+16)
*_i64(a,uint32(e)+16)=gy^vx
gz= *_i64(a,uint32(l0)+24)
vy= *_i64(a,uint32(z)+24)
*_i64(a,uint32(e)+24)=gz^vy
gA= *_i64(a,uint32(l0)+32)
vz= *_i64(a,uint32(z)+32)
*_i64(a,uint32(e)+32)=gA^vz
gB= *_i64(a,uint32(l0)+40)
vA= *_i64(a,uint32(z)+40)
*_i64(a,uint32(e)+40)=gB^vA
gC= *_i64(a,uint32(l0)+48)
vB= *_i64(a,uint32(z)+48)
*_i64(a,uint32(e)+48)=gC^vB
gD= *_i64(a,uint32(l0)+56)
vC= *_i64(a,uint32(z)+56)
gE=gw
gF=gx
gG=gy
gH=gz
gI=gA
gJ=gB
gK=gC
gL=gD
gM=gD^vC
k: *_i64(a,uint32(e)+56)=gM
a0=gE
a1=gF
a2=gG
a3=gH
a4=gI
a5=gJ
a6=gK
a7=gL
cq=16384
l:lE=int32(*_u8(a,uint32(e)+57))
lF=int32(*_u8(a,uint32(e)+50))
lG=int32(*_u8(a,uint32(e)+43))
lH=int32(*_u8(a,uint32(e)+36))
lI=int32(*_u8(a,uint32(e)+29))
lJ=int32(*_u8(a,uint32(e)+22))
lK=int32(*_u8(a,uint32(e)))
lL=int32(*_u8(a,uint32(e)+15))
lM=int32(*_u8(a,uint32(e)+61))
lN=int32(*_u8(a,uint32(e)+54))
lO=int32(*_u8(a,uint32(e)+47))
lP=int32(*_u8(a,uint32(e)+32))
lQ=int32(*_u8(a,uint32(e)+25))
lR=int32(*_u8(a,uint32(e)+18))
lS=int32(*_u8(a,uint32(e)+4))
lT=int32(*_u8(a,uint32(e)+11))
lU=int32(*_u8(a,uint32(e)+62))
lV=int32(*_u8(a,uint32(e)+55))
lW=int32(*_u8(a,uint32(e)+40))
lX=int32(*_u8(a,uint32(e)+33))
lY=int32(*_u8(a,uint32(e)+26))
lZ=int32(*_u8(a,uint32(e)+19))
l3=int32(*_u8(a,uint32(e)+5))
l4=int32(*_u8(a,uint32(e)+12))
l5=int32(*_u8(a,uint32(e)+63))
l6=int32(*_u8(a,uint32(e)+48))
l7=int32(*_u8(a,uint32(e)+41))
l8=int32(*_u8(a,uint32(e)+34))
l9=int32(*_u8(a,uint32(e)+27))
ma=int32(*_u8(a,uint32(e)+20))
mb=int32(*_u8(a,uint32(e)+6))
mc=int32(*_u8(a,uint32(e)+13))
md=int32(*_u8(a,uint32(e)+56))
me=int32(*_u8(a,uint32(e)+49))
mf=int32(*_u8(a,uint32(e)+42))
mg=int32(*_u8(a,uint32(e)+35))
mh=int32(*_u8(a,uint32(e)+28))
mi=int32(*_u8(a,uint32(e)+21))
mj=int32(*_u8(a,uint32(e)+7))
mk=int32(*_u8(a,uint32(e)+14))
ml=int32(*_u8(a,uint32(e)+58))
mm=int32(*_u8(a,uint32(e)+51))
mn=int32(*_u8(a,uint32(e)+44))
mo=int32(*_u8(a,uint32(e)+37))
mp=int32(*_u8(a,uint32(e)+30))
mq=int32(*_u8(a,uint32(e)+23))
mr=int32(*_u8(a,uint32(e)+1))
ms=int32(*_u8(a,uint32(e)+8))
mt=int32(*_u8(a,uint32(e)+59))
mu=int32(*_u8(a,uint32(e)+52))
mv=int32(*_u8(a,uint32(e)+45))
mw=int32(*_u8(a,uint32(e)+38))
mx=int32(*_u8(a,uint32(e)+31))
my=int32(*_u8(a,uint32(e)+16))
mz=int32(*_u8(a,uint32(e)+2))
mA=int32(*_u8(a,uint32(e)+9))
as=29
E=2040
s=3
vD= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[96]))
at=37
vE= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[97]))
au=45
vF= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[98]))
av=53
Y=56
vG= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[99]))
bT=base.I32_wrap_i64(a3)
j=6
t=16320
vH= *_i64(a,uint32(bT<<(uint(j)%32)&t)+uint32(_consts[99]))
bU=base.I32_wrap_i64(a2)
Z=2
vI= *_i64(a,uint32(int32(uint32(bU)>>(uint(Z)%32))&t)+uint32(_consts[100]))
bV=base.I32_wrap_i64(a1)
aa=10
vJ= *_i64(a,uint32(int32(uint32(bV)>>(uint(aa)%32))&t)+uint32(_consts[101]))
bW=base.I32_wrap_i64(a0)
ab=18
vK= *_i64(a,uint32(int32(uint32(bW)>>(uint(ab)%32))&t)+uint32(_consts[102]))
gN=vD^(vE^(vF^(vG^(vH^(vI^(vJ^vK))))))
mB=int32(*_u8(a,uint32(e)+60))
vL= *_i64(a,uint32(mB<<(uint(j)%32))+uint32(_consts[96]))
mC=int32(*_u8(a,uint32(e)+53))
vM= *_i64(a,uint32(mC<<(uint(j)%32))+uint32(_consts[97]))
mD=int32(*_u8(a,uint32(e)+46))
vN= *_i64(a,uint32(mD<<(uint(j)%32))+uint32(_consts[98]))
mE=int32(*_u8(a,uint32(e)+39))
vO= *_i64(a,uint32(mE<<(uint(j)%32))+uint32(_consts[103]))
mF=int32(*_u8(a,uint32(e)+24))
vP= *_i64(a,uint32(mF<<(uint(j)%32))+uint32(_consts[99]))
mG=int32(*_u8(a,uint32(e)+17))
vQ= *_i64(a,uint32(mG<<(uint(j)%32))+uint32(_consts[100]))
mH=int32(*_u8(a,uint32(e)+3))
vR= *_i64(a,uint32(mH<<(uint(j)%32))+uint32(_consts[102]))
mI=int32(*_u8(a,uint32(e)+10))
vS= *_i64(a,uint32(mI<<(uint(j)%32))+uint32(_consts[101]))
gO=gN^(vL^(vM^(vN^(vO^(vP^(vQ^(vR^vS)))))))
*_i64(a,uint32(e)+24)=gO
vT= *_i64(a,uint32(mt<<(uint(j)%32))+uint32(_consts[102]))
vU= *_i64(a,uint32(mu<<(uint(j)%32))+uint32(_consts[96]))
vV= *_i64(a,uint32(mv<<(uint(j)%32))+uint32(_consts[97]))
vW= *_i64(a,uint32(mw<<(uint(j)%32))+uint32(_consts[98]))
vX= *_i64(a,uint32(mx<<(uint(j)%32))+uint32(_consts[103]))
vY= *_i64(a,uint32(my<<(uint(j)%32))+uint32(_consts[99]))
vZ= *_i64(a,uint32(mz<<(uint(j)%32))+uint32(_consts[101]))
v0= *_i64(a,uint32(mA<<(uint(j)%32))+uint32(_consts[100]))
bX=base.I32_wrap_i64(a7)
v1= *_i64(a,uint32(int32(uint32(bX)>>(uint(ab)%32))&t)+uint32(_consts[102]))
v2= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[96]))
v3= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[97]))
v4= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[98]))
v5= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[99]))
v6= *_i64(a,uint32(bU<<(uint(j)%32)&t)+uint32(_consts[99]))
v7= *_i64(a,uint32(int32(uint32(bV)>>(uint(Z)%32))&t)+uint32(_consts[100]))
v8= *_i64(a,uint32(int32(uint32(bW)>>(uint(aa)%32))&t)+uint32(_consts[101]))
gP=v1^(v2^(v3^(v4^(v5^(v6^(v7^v8))))))
gQ=vT^(vU^(vV^(vW^(vX^(vY^(vZ^v0))))))^gP
*_i64(a,uint32(e)+16)=gQ
v9= *_i64(a,uint32(ml<<(uint(j)%32))+uint32(_consts[101]))
wa= *_i64(a,uint32(mm<<(uint(j)%32))+uint32(_consts[102]))
wb= *_i64(a,uint32(mn<<(uint(j)%32))+uint32(_consts[96]))
wc= *_i64(a,uint32(mo<<(uint(j)%32))+uint32(_consts[97]))
wd= *_i64(a,uint32(mp<<(uint(j)%32))+uint32(_consts[98]))
we= *_i64(a,uint32(mq<<(uint(j)%32))+uint32(_consts[103]))
wf= *_i64(a,uint32(mr<<(uint(j)%32))+uint32(_consts[100]))
wg= *_i64(a,uint32(ms<<(uint(j)%32))+uint32(_consts[99]))
wh= *_i64(a,uint32(int32(uint32(bX)>>(uint(aa)%32))&t)+uint32(_consts[101]))
bY=base.I32_wrap_i64(a6)
wi= *_i64(a,uint32(int32(uint32(bY)>>(uint(ab)%32))&t)+uint32(_consts[102]))
wj= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[96]))
wk= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[97]))
wl= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[98]))
wm= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[99]))
wn= *_i64(a,uint32(bV<<(uint(j)%32)&t)+uint32(_consts[99]))
wo= *_i64(a,uint32(int32(uint32(bW)>>(uint(Z)%32))&t)+uint32(_consts[100]))
gR=wh^(wi^(wj^(wk^(wl^(wm^(wn^wo))))))
gS=v9^(wa^(wb^(wc^(wd^(we^(wf^wg))))))^gR
*_i64(a,uint32(e)+8)=gS
wp= *_i64(a,uint32(md<<(uint(j)%32))+uint32(_consts[99]))
wq= *_i64(a,uint32(me<<(uint(j)%32))+uint32(_consts[100]))
wr= *_i64(a,uint32(mf<<(uint(j)%32))+uint32(_consts[101]))
ws= *_i64(a,uint32(mg<<(uint(j)%32))+uint32(_consts[102]))
wt= *_i64(a,uint32(mh<<(uint(j)%32))+uint32(_consts[96]))
wu= *_i64(a,uint32(mi<<(uint(j)%32))+uint32(_consts[97]))
wv= *_i64(a,uint32(mj<<(uint(j)%32))+uint32(_consts[103]))
ww= *_i64(a,uint32(mk<<(uint(j)%32))+uint32(_consts[98]))
wx= *_i64(a,uint32(bX<<(uint(j)%32)&t)+uint32(_consts[99]))
wy= *_i64(a,uint32(int32(uint32(bY)>>(uint(Z)%32))&t)+uint32(_consts[100]))
bZ=base.I32_wrap_i64(a5)
wz= *_i64(a,uint32(int32(uint32(bZ)>>(uint(aa)%32))&t)+uint32(_consts[101]))
b0=base.I32_wrap_i64(a4)
wA= *_i64(a,uint32(int32(uint32(b0)>>(uint(ab)%32))&t)+uint32(_consts[102]))
wB= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[96]))
wC= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[97]))
wD= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[98]))
wE= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[99]))
gT=wx^(wy^(wz^(wA^(wB^(wC^(wD^wE))))))
gU=wp^(wq^(wr^(ws^(wt^(wu^(wv^ww))))))^gT
*_i64(a,uint32(e)+56)=gU
wF= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[99]))
wG= *_i64(a,uint32(bY<<(uint(j)%32)&t)+uint32(_consts[99]))
wH= *_i64(a,uint32(int32(uint32(bZ)>>(uint(Z)%32))&t)+uint32(_consts[100]))
wI= *_i64(a,uint32(int32(uint32(b0)>>(uint(aa)%32))&t)+uint32(_consts[101]))
wJ= *_i64(a,uint32(int32(uint32(bT)>>(uint(ab)%32))&t)+uint32(_consts[102]))
wK= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[96]))
wL= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[97]))
wM= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[98]))
gV=wF^(wG^(wH^(wI^(wJ^(wK^(wL^wM))))))
wN= *_i64(a,uint32(l5<<(uint(j)%32))+uint32(_consts[103]))
wO= *_i64(a,uint32(l6<<(uint(j)%32))+uint32(_consts[99]))
wP= *_i64(a,uint32(l7<<(uint(j)%32))+uint32(_consts[100]))
wQ= *_i64(a,uint32(l8<<(uint(j)%32))+uint32(_consts[101]))
wR= *_i64(a,uint32(l9<<(uint(j)%32))+uint32(_consts[102]))
wS= *_i64(a,uint32(ma<<(uint(j)%32))+uint32(_consts[96]))
wT= *_i64(a,uint32(mb<<(uint(j)%32))+uint32(_consts[98]))
wU= *_i64(a,uint32(mc<<(uint(j)%32))+uint32(_consts[97]))
gW=gV^(wN^(wO^(wP^(wQ^(wR^(wS^(wT^wU)))))))
*_i64(a,uint32(e)+48)=gW
wV= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[98]))
wW= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[99]))
wX= *_i64(a,uint32(bZ<<(uint(j)%32)&t)+uint32(_consts[99]))
wY= *_i64(a,uint32(int32(uint32(b0)>>(uint(Z)%32))&t)+uint32(_consts[100]))
wZ= *_i64(a,uint32(int32(uint32(bT)>>(uint(aa)%32))&t)+uint32(_consts[101]))
w0= *_i64(a,uint32(int32(uint32(bU)>>(uint(ab)%32))&t)+uint32(_consts[102]))
w1= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[96]))
w2= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[97]))
gX=wV^(wW^(wX^(wY^(wZ^(w0^(w1^w2))))))
w3= *_i64(a,uint32(lU<<(uint(j)%32))+uint32(_consts[98]))
w4= *_i64(a,uint32(lV<<(uint(j)%32))+uint32(_consts[103]))
w5= *_i64(a,uint32(lW<<(uint(j)%32))+uint32(_consts[99]))
w6= *_i64(a,uint32(lX<<(uint(j)%32))+uint32(_consts[100]))
w7= *_i64(a,uint32(lY<<(uint(j)%32))+uint32(_consts[101]))
w8= *_i64(a,uint32(lZ<<(uint(j)%32))+uint32(_consts[102]))
w9= *_i64(a,uint32(l3<<(uint(j)%32))+uint32(_consts[97]))
xa= *_i64(a,uint32(l4<<(uint(j)%32))+uint32(_consts[96]))
gY=gX^(w3^(w4^(w5^(w6^(w7^(w8^(w9^xa)))))))
*_i64(a,uint32(e)+40)=gY
xb= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[97]))
xc= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[98]))
xd= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[99]))
xe= *_i64(a,uint32(b0<<(uint(j)%32)&t)+uint32(_consts[99]))
xf= *_i64(a,uint32(int32(uint32(bT)>>(uint(Z)%32))&t)+uint32(_consts[100]))
xg= *_i64(a,uint32(int32(uint32(bU)>>(uint(aa)%32))&t)+uint32(_consts[101]))
xh= *_i64(a,uint32(int32(uint32(bV)>>(uint(ab)%32))&t)+uint32(_consts[102]))
xi= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[96]))
gZ=xb^(xc^(xd^(xe^(xf^(xg^(xh^xi))))))
xj= *_i64(a,uint32(lM<<(uint(j)%32))+uint32(_consts[97]))
xk= *_i64(a,uint32(lN<<(uint(j)%32))+uint32(_consts[98]))
xl= *_i64(a,uint32(lO<<(uint(j)%32))+uint32(_consts[103]))
xm= *_i64(a,uint32(lP<<(uint(j)%32))+uint32(_consts[99]))
xn= *_i64(a,uint32(lQ<<(uint(j)%32))+uint32(_consts[100]))
xo= *_i64(a,uint32(lR<<(uint(j)%32))+uint32(_consts[101]))
xp= *_i64(a,uint32(lS<<(uint(j)%32))+uint32(_consts[96]))
xq= *_i64(a,uint32(lT<<(uint(j)%32))+uint32(_consts[102]))
g0=gZ^(xj^(xk^(xl^(xm^(xn^(xo^(xp^xq)))))))
*_i64(a,uint32(e)+32)=g0
xr= *_i64(a,uint32(int32(uint32(bX)>>(uint(Z)%32))&t)+uint32(_consts[100]))
xs= *_i64(a,uint32(int32(uint32(bY)>>(uint(aa)%32))&t)+uint32(_consts[101]))
xt= *_i64(a,uint32(int32(uint32(bZ)>>(uint(ab)%32))&t)+uint32(_consts[102]))
xu= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[96]))
xv= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[97]))
xw= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[98]))
xx= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[99]))
xy= *_i64(a,uint32(cq)+uint32(_consts[99]))
xz= *_i64(a,uint32(bW<<(uint(j)%32)&t)+uint32(_consts[99]))
g1=xr^(xs^(xt^(xu^(xv^(xw^(xx^(xy^xz)))))))
xA= *_i64(a,uint32(lE<<(uint(j)%32))+uint32(_consts[100]))
xB= *_i64(a,uint32(lF<<(uint(j)%32))+uint32(_consts[101]))
xC= *_i64(a,uint32(lG<<(uint(j)%32))+uint32(_consts[102]))
xD= *_i64(a,uint32(lH<<(uint(j)%32))+uint32(_consts[96]))
xE= *_i64(a,uint32(lI<<(uint(j)%32))+uint32(_consts[97]))
xF= *_i64(a,uint32(lJ<<(uint(j)%32))+uint32(_consts[98]))
xG= *_i64(a,uint32(lK<<(uint(j)%32))+uint32(_consts[99]))
xH= *_i64(a,uint32(lL<<(uint(j)%32))+uint32(_consts[103]))
g2=g1^(xA^(xB^(xC^(xD^(xE^(xF^(xG^xH)))))))
*_i64(a,uint32(e))=g2
dA=cq+8
if dA!=16464{a0=g1
a1=gR
a2=gP
a3=gN
a4=gZ
a5=gX
a6=gV
a7=gT
cq=dA
goto l
}
if dy!=0{goto m
}
xI= *_i64(a,uint32(z))
xJ= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=xI^xJ^g2
xK= *_i64(a,uint32(z)+8)
xL= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=xK^xL^gS
xM= *_i64(a,uint32(z)+16)
xN= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=xM^xN^gQ
xO= *_i64(a,uint32(z)+24)
xP= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l0)+24)=xO^xP^gO
xQ= *_i64(a,uint32(z)+32)
xR= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+32)=xQ^xR^g0
xS= *_i64(a,uint32(z)+40)
xT= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=xS^xT^gY
xU= *_i64(a,uint32(z)+48)
xV= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=xU^xV^gW
xW= *_i64(a,uint32(z)+56)
xX= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l0)+56)=xW^xX^gU
n:dH=dz-1
if dH!=0{z=z- -64
dz=dH
goto i
}
dI=J&511
if dI!=0{bl=I+int32(uint32(J)>>3)&536870848
bm=dI
bn=0
I=bl
J=bm
aB=bn
goto c
}
b:return
g:if l2==0{goto b
}
cJ=8
cK=cJ-H
G=l0- -64
K=l1
bg=l2
bh=b9
o:aA=int32(uint32(bh)>>3)
if H==bq{goto p
}
jb=int32(*_u8(a,uint32(K)))
bz=jb<<(uint(bq)%32)
if 9<=uint32(bg){goto q
}
if H!=0{goto r
}
*_u8(a,uint32(aA+G))=uint8(bz)
s:dd=bg+bh
if dd!=512{goto t
}
ks=m.G0
d=ks+ -64
de=G&7
y=G
df=1
u:if de!=0{goto v
}
fJ= *_i64(a,uint32(l0))
s1= *_i64(a,uint32(y))
*_i64(a,uint32(d))=fJ^s1
fK= *_i64(a,uint32(l0)+8)
s2= *_i64(a,uint32(y)+8)
*_i64(a,uint32(d)+8)=fK^s2
fL= *_i64(a,uint32(l0)+16)
s3= *_i64(a,uint32(y)+16)
*_i64(a,uint32(d)+16)=fL^s3
fM= *_i64(a,uint32(l0)+24)
s4= *_i64(a,uint32(y)+24)
*_i64(a,uint32(d)+24)=fM^s4
fN= *_i64(a,uint32(l0)+32)
s5= *_i64(a,uint32(y)+32)
*_i64(a,uint32(d)+32)=fN^s5
fO= *_i64(a,uint32(l0)+40)
s6= *_i64(a,uint32(y)+40)
*_i64(a,uint32(d)+40)=fO^s6
fP= *_i64(a,uint32(l0)+48)
s7= *_i64(a,uint32(y)+48)
*_i64(a,uint32(d)+48)=fP^s7
fQ= *_i64(a,uint32(l0)+56)
s8= *_i64(a,uint32(y)+56)
fR=fJ
fS=fK
fT=fL
fU=fM
fV=fN
fW=fO
fX=fP
fY=fQ
fZ=fQ^s8
w: *_i64(a,uint32(d)+56)=fZ
aS=fR
aT=fS
aU=fT
aV=fU
aW=fV
aX=fW
aY=fX
aZ=fY
cj=16384
x:kt=int32(*_u8(a,uint32(d)+57))
ku=int32(*_u8(a,uint32(d)+50))
kv=int32(*_u8(a,uint32(d)+43))
kw=int32(*_u8(a,uint32(d)+36))
kx=int32(*_u8(a,uint32(d)+29))
ky=int32(*_u8(a,uint32(d)+22))
kz=int32(*_u8(a,uint32(d)))
kA=int32(*_u8(a,uint32(d)+15))
kB=int32(*_u8(a,uint32(d)+61))
kC=int32(*_u8(a,uint32(d)+54))
kD=int32(*_u8(a,uint32(d)+47))
kE=int32(*_u8(a,uint32(d)+32))
kF=int32(*_u8(a,uint32(d)+25))
kG=int32(*_u8(a,uint32(d)+18))
kH=int32(*_u8(a,uint32(d)+4))
kI=int32(*_u8(a,uint32(d)+11))
kJ=int32(*_u8(a,uint32(d)+62))
kK=int32(*_u8(a,uint32(d)+55))
kL=int32(*_u8(a,uint32(d)+40))
kM=int32(*_u8(a,uint32(d)+33))
kN=int32(*_u8(a,uint32(d)+26))
kO=int32(*_u8(a,uint32(d)+19))
kP=int32(*_u8(a,uint32(d)+5))
kQ=int32(*_u8(a,uint32(d)+12))
kR=int32(*_u8(a,uint32(d)+63))
kS=int32(*_u8(a,uint32(d)+48))
kT=int32(*_u8(a,uint32(d)+41))
kU=int32(*_u8(a,uint32(d)+34))
kV=int32(*_u8(a,uint32(d)+27))
kW=int32(*_u8(a,uint32(d)+20))
kX=int32(*_u8(a,uint32(d)+6))
kY=int32(*_u8(a,uint32(d)+13))
kZ=int32(*_u8(a,uint32(d)+56))
k0=int32(*_u8(a,uint32(d)+49))
k1=int32(*_u8(a,uint32(d)+42))
k2=int32(*_u8(a,uint32(d)+35))
k3=int32(*_u8(a,uint32(d)+28))
k4=int32(*_u8(a,uint32(d)+21))
k5=int32(*_u8(a,uint32(d)+7))
k6=int32(*_u8(a,uint32(d)+14))
k7=int32(*_u8(a,uint32(d)+58))
k8=int32(*_u8(a,uint32(d)+51))
k9=int32(*_u8(a,uint32(d)+44))
la=int32(*_u8(a,uint32(d)+37))
lb=int32(*_u8(a,uint32(d)+30))
lc=int32(*_u8(a,uint32(d)+23))
ld=int32(*_u8(a,uint32(d)+1))
le=int32(*_u8(a,uint32(d)+8))
lf=int32(*_u8(a,uint32(d)+59))
lg=int32(*_u8(a,uint32(d)+52))
lh=int32(*_u8(a,uint32(d)+45))
li=int32(*_u8(a,uint32(d)+38))
lj=int32(*_u8(a,uint32(d)+31))
lk=int32(*_u8(a,uint32(d)+16))
ll=int32(*_u8(a,uint32(d)+2))
lm=int32(*_u8(a,uint32(d)+9))
ao=29
D=2040
q=3
s9= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[96]))
ap=37
ta= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[97]))
aq=45
tb= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[98]))
ar=53
U=56
tc= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[99]))
bI=base.I32_wrap_i64(aV)
i=6
r=16320
td= *_i64(a,uint32(bI<<(uint(i)%32)&r)+uint32(_consts[99]))
bJ=base.I32_wrap_i64(aU)
V=2
te= *_i64(a,uint32(int32(uint32(bJ)>>(uint(V)%32))&r)+uint32(_consts[100]))
bK=base.I32_wrap_i64(aT)
W=10
tf= *_i64(a,uint32(int32(uint32(bK)>>(uint(W)%32))&r)+uint32(_consts[101]))
bL=base.I32_wrap_i64(aS)
X=18
tg= *_i64(a,uint32(int32(uint32(bL)>>(uint(X)%32))&r)+uint32(_consts[102]))
f0=s9^(ta^(tb^(tc^(td^(te^(tf^tg))))))
ln=int32(*_u8(a,uint32(d)+60))
th= *_i64(a,uint32(ln<<(uint(i)%32))+uint32(_consts[96]))
lo=int32(*_u8(a,uint32(d)+53))
ti= *_i64(a,uint32(lo<<(uint(i)%32))+uint32(_consts[97]))
lp=int32(*_u8(a,uint32(d)+46))
tj= *_i64(a,uint32(lp<<(uint(i)%32))+uint32(_consts[98]))
lq=int32(*_u8(a,uint32(d)+39))
tk= *_i64(a,uint32(lq<<(uint(i)%32))+uint32(_consts[103]))
lr=int32(*_u8(a,uint32(d)+24))
tl= *_i64(a,uint32(lr<<(uint(i)%32))+uint32(_consts[99]))
ls=int32(*_u8(a,uint32(d)+17))
tm= *_i64(a,uint32(ls<<(uint(i)%32))+uint32(_consts[100]))
lt=int32(*_u8(a,uint32(d)+3))
tn= *_i64(a,uint32(lt<<(uint(i)%32))+uint32(_consts[102]))
lu=int32(*_u8(a,uint32(d)+10))
to= *_i64(a,uint32(lu<<(uint(i)%32))+uint32(_consts[101]))
f1=f0^(th^(ti^(tj^(tk^(tl^(tm^(tn^to)))))))
*_i64(a,uint32(d)+24)=f1
tp= *_i64(a,uint32(lf<<(uint(i)%32))+uint32(_consts[102]))
tq= *_i64(a,uint32(lg<<(uint(i)%32))+uint32(_consts[96]))
tr= *_i64(a,uint32(lh<<(uint(i)%32))+uint32(_consts[97]))
ts= *_i64(a,uint32(li<<(uint(i)%32))+uint32(_consts[98]))
tt= *_i64(a,uint32(lj<<(uint(i)%32))+uint32(_consts[103]))
tu= *_i64(a,uint32(lk<<(uint(i)%32))+uint32(_consts[99]))
tv= *_i64(a,uint32(ll<<(uint(i)%32))+uint32(_consts[101]))
tw= *_i64(a,uint32(lm<<(uint(i)%32))+uint32(_consts[100]))
bM=base.I32_wrap_i64(aZ)
tx= *_i64(a,uint32(int32(uint32(bM)>>(uint(X)%32))&r)+uint32(_consts[102]))
ty= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[96]))
tz= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[97]))
tA= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[98]))
tB= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[99]))
tC= *_i64(a,uint32(bJ<<(uint(i)%32)&r)+uint32(_consts[99]))
tD= *_i64(a,uint32(int32(uint32(bK)>>(uint(V)%32))&r)+uint32(_consts[100]))
tE= *_i64(a,uint32(int32(uint32(bL)>>(uint(W)%32))&r)+uint32(_consts[101]))
f2=tx^(ty^(tz^(tA^(tB^(tC^(tD^tE))))))
f3=tp^(tq^(tr^(ts^(tt^(tu^(tv^tw))))))^f2
*_i64(a,uint32(d)+16)=f3
tF= *_i64(a,uint32(k7<<(uint(i)%32))+uint32(_consts[101]))
tG= *_i64(a,uint32(k8<<(uint(i)%32))+uint32(_consts[102]))
tH= *_i64(a,uint32(k9<<(uint(i)%32))+uint32(_consts[96]))
tI= *_i64(a,uint32(la<<(uint(i)%32))+uint32(_consts[97]))
tJ= *_i64(a,uint32(lb<<(uint(i)%32))+uint32(_consts[98]))
tK= *_i64(a,uint32(lc<<(uint(i)%32))+uint32(_consts[103]))
tL= *_i64(a,uint32(ld<<(uint(i)%32))+uint32(_consts[100]))
tM= *_i64(a,uint32(le<<(uint(i)%32))+uint32(_consts[99]))
tN= *_i64(a,uint32(int32(uint32(bM)>>(uint(W)%32))&r)+uint32(_consts[101]))
bN=base.I32_wrap_i64(aY)
tO= *_i64(a,uint32(int32(uint32(bN)>>(uint(X)%32))&r)+uint32(_consts[102]))
tP= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[96]))
tQ= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[97]))
tR= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[98]))
tS= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[99]))
tT= *_i64(a,uint32(bK<<(uint(i)%32)&r)+uint32(_consts[99]))
tU= *_i64(a,uint32(int32(uint32(bL)>>(uint(V)%32))&r)+uint32(_consts[100]))
f4=tN^(tO^(tP^(tQ^(tR^(tS^(tT^tU))))))
f5=tF^(tG^(tH^(tI^(tJ^(tK^(tL^tM))))))^f4
*_i64(a,uint32(d)+8)=f5
tV= *_i64(a,uint32(kZ<<(uint(i)%32))+uint32(_consts[99]))
tW= *_i64(a,uint32(k0<<(uint(i)%32))+uint32(_consts[100]))
tX= *_i64(a,uint32(k1<<(uint(i)%32))+uint32(_consts[101]))
tY= *_i64(a,uint32(k2<<(uint(i)%32))+uint32(_consts[102]))
tZ= *_i64(a,uint32(k3<<(uint(i)%32))+uint32(_consts[96]))
t0= *_i64(a,uint32(k4<<(uint(i)%32))+uint32(_consts[97]))
t1= *_i64(a,uint32(k5<<(uint(i)%32))+uint32(_consts[103]))
t2= *_i64(a,uint32(k6<<(uint(i)%32))+uint32(_consts[98]))
t3= *_i64(a,uint32(bM<<(uint(i)%32)&r)+uint32(_consts[99]))
t4= *_i64(a,uint32(int32(uint32(bN)>>(uint(V)%32))&r)+uint32(_consts[100]))
bO=base.I32_wrap_i64(aX)
t5= *_i64(a,uint32(int32(uint32(bO)>>(uint(W)%32))&r)+uint32(_consts[101]))
bP=base.I32_wrap_i64(aW)
t6= *_i64(a,uint32(int32(uint32(bP)>>(uint(X)%32))&r)+uint32(_consts[102]))
t7= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[96]))
t8= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[97]))
t9= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[98]))
ua= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[99]))
f6=t3^(t4^(t5^(t6^(t7^(t8^(t9^ua))))))
f7=tV^(tW^(tX^(tY^(tZ^(t0^(t1^t2))))))^f6
*_i64(a,uint32(d)+56)=f7
ub= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[99]))
uc= *_i64(a,uint32(bN<<(uint(i)%32)&r)+uint32(_consts[99]))
ud= *_i64(a,uint32(int32(uint32(bO)>>(uint(V)%32))&r)+uint32(_consts[100]))
ue= *_i64(a,uint32(int32(uint32(bP)>>(uint(W)%32))&r)+uint32(_consts[101]))
uf= *_i64(a,uint32(int32(uint32(bI)>>(uint(X)%32))&r)+uint32(_consts[102]))
ug= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[96]))
uh= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[97]))
ui= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[98]))
f8=ub^(uc^(ud^(ue^(uf^(ug^(uh^ui))))))
uj= *_i64(a,uint32(kR<<(uint(i)%32))+uint32(_consts[103]))
uk= *_i64(a,uint32(kS<<(uint(i)%32))+uint32(_consts[99]))
ul= *_i64(a,uint32(kT<<(uint(i)%32))+uint32(_consts[100]))
um= *_i64(a,uint32(kU<<(uint(i)%32))+uint32(_consts[101]))
un= *_i64(a,uint32(kV<<(uint(i)%32))+uint32(_consts[102]))
uo= *_i64(a,uint32(kW<<(uint(i)%32))+uint32(_consts[96]))
up= *_i64(a,uint32(kX<<(uint(i)%32))+uint32(_consts[98]))
uq= *_i64(a,uint32(kY<<(uint(i)%32))+uint32(_consts[97]))
f9=f8^(uj^(uk^(ul^(um^(un^(uo^(up^uq)))))))
*_i64(a,uint32(d)+48)=f9
ur= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[98]))
us= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[99]))
ut= *_i64(a,uint32(bO<<(uint(i)%32)&r)+uint32(_consts[99]))
uu= *_i64(a,uint32(int32(uint32(bP)>>(uint(V)%32))&r)+uint32(_consts[100]))
uv= *_i64(a,uint32(int32(uint32(bI)>>(uint(W)%32))&r)+uint32(_consts[101]))
uw= *_i64(a,uint32(int32(uint32(bJ)>>(uint(X)%32))&r)+uint32(_consts[102]))
ux= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[96]))
uy= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[97]))
ga=ur^(us^(ut^(uu^(uv^(uw^(ux^uy))))))
uz= *_i64(a,uint32(kJ<<(uint(i)%32))+uint32(_consts[98]))
uA= *_i64(a,uint32(kK<<(uint(i)%32))+uint32(_consts[103]))
uB= *_i64(a,uint32(kL<<(uint(i)%32))+uint32(_consts[99]))
uC= *_i64(a,uint32(kM<<(uint(i)%32))+uint32(_consts[100]))
uD= *_i64(a,uint32(kN<<(uint(i)%32))+uint32(_consts[101]))
uE= *_i64(a,uint32(kO<<(uint(i)%32))+uint32(_consts[102]))
uF= *_i64(a,uint32(kP<<(uint(i)%32))+uint32(_consts[97]))
uG= *_i64(a,uint32(kQ<<(uint(i)%32))+uint32(_consts[96]))
gb=ga^(uz^(uA^(uB^(uC^(uD^(uE^(uF^uG)))))))
*_i64(a,uint32(d)+40)=gb
uH= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[97]))
uI= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[98]))
uJ= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[99]))
uK= *_i64(a,uint32(bP<<(uint(i)%32)&r)+uint32(_consts[99]))
uL= *_i64(a,uint32(int32(uint32(bI)>>(uint(V)%32))&r)+uint32(_consts[100]))
uM= *_i64(a,uint32(int32(uint32(bJ)>>(uint(W)%32))&r)+uint32(_consts[101]))
uN= *_i64(a,uint32(int32(uint32(bK)>>(uint(X)%32))&r)+uint32(_consts[102]))
uO= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[96]))
gc=uH^(uI^(uJ^(uK^(uL^(uM^(uN^uO))))))
uP= *_i64(a,uint32(kB<<(uint(i)%32))+uint32(_consts[97]))
uQ= *_i64(a,uint32(kC<<(uint(i)%32))+uint32(_consts[98]))
uR= *_i64(a,uint32(kD<<(uint(i)%32))+uint32(_consts[103]))
uS= *_i64(a,uint32(kE<<(uint(i)%32))+uint32(_consts[99]))
uT= *_i64(a,uint32(kF<<(uint(i)%32))+uint32(_consts[100]))
uU= *_i64(a,uint32(kG<<(uint(i)%32))+uint32(_consts[101]))
uV= *_i64(a,uint32(kH<<(uint(i)%32))+uint32(_consts[96]))
uW= *_i64(a,uint32(kI<<(uint(i)%32))+uint32(_consts[102]))
gd=gc^(uP^(uQ^(uR^(uS^(uT^(uU^(uV^uW)))))))
*_i64(a,uint32(d)+32)=gd
uX= *_i64(a,uint32(int32(uint32(bM)>>(uint(V)%32))&r)+uint32(_consts[100]))
uY= *_i64(a,uint32(int32(uint32(bN)>>(uint(W)%32))&r)+uint32(_consts[101]))
uZ= *_i64(a,uint32(int32(uint32(bO)>>(uint(X)%32))&r)+uint32(_consts[102]))
u0= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[96]))
u1= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[97]))
u2= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[98]))
u3= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[99]))
u4= *_i64(a,uint32(cj)+uint32(_consts[99]))
u5= *_i64(a,uint32(bL<<(uint(i)%32)&r)+uint32(_consts[99]))
ge=uX^(uY^(uZ^(u0^(u1^(u2^(u3^(u4^u5)))))))
u6= *_i64(a,uint32(kt<<(uint(i)%32))+uint32(_consts[100]))
u7= *_i64(a,uint32(ku<<(uint(i)%32))+uint32(_consts[101]))
u8= *_i64(a,uint32(kv<<(uint(i)%32))+uint32(_consts[102]))
u9= *_i64(a,uint32(kw<<(uint(i)%32))+uint32(_consts[96]))
va= *_i64(a,uint32(kx<<(uint(i)%32))+uint32(_consts[97]))
vb= *_i64(a,uint32(ky<<(uint(i)%32))+uint32(_consts[98]))
vc= *_i64(a,uint32(kz<<(uint(i)%32))+uint32(_consts[99]))
vd= *_i64(a,uint32(kA<<(uint(i)%32))+uint32(_consts[103]))
gf=ge^(u6^(u7^(u8^(u9^(va^(vb^(vc^vd)))))))
*_i64(a,uint32(d))=gf
dg=cj+8
if dg!=16464{aS=ge
aT=f4
aU=f2
aV=f0
aW=gc
aX=ga
aY=f8
aZ=f6
cj=dg
goto x
}
if de!=0{goto y
}
ve= *_i64(a,uint32(y))
vf= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=ve^vf^gf
vg= *_i64(a,uint32(y)+8)
vh= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=vg^vh^f5
vi= *_i64(a,uint32(y)+16)
vj= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=vi^vj^f3
vk= *_i64(a,uint32(y)+24)
vl= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l0)+24)=vk^vl^f1
vm= *_i64(a,uint32(y)+32)
vn= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+32)=vm^vn^gd
vo= *_i64(a,uint32(y)+40)
vp= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=vo^vp^gb
vq= *_i64(a,uint32(y)+48)
vr= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=vq^vr^f9
vs= *_i64(a,uint32(y)+56)
vt= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l0)+56)=vs^vt^f7
z:dn=df-1
if dn!=0{y=y- -64
df=dn
goto u
}
do=0
cm=do
dp=do
A:if H==0{goto B
}
dq=K
dr=0
ds=dp
dt=cm
du=bz<<(uint(cK)%32)
C: *_u8(a,uint32(ds+G))=uint8(du)
cn=dq
bQ=dr
bR=dt
e: *_i32(a,uint32(l0)+128)=bR
if bQ!=0{K=cn
bg=bQ
bh=bR
goto o
}
goto b
D: *_i32(a,uint32(l0)+128)=co
dv=K+1
cp=bg-cM
dw=co
goto h
f:goto D
p:cL=aA+G
hW=int32(*_u8(a,uint32(cL)))
hX=int32(*_u8(a,uint32(K)))
hY=hW|hX&int32(base.Ui32(int32(255))>>(uint(H)%32))
*_u8(a,uint32(cL))=uint8(hY)
cM=8-H
cN=cM+bh
if cN!=512{co=cN
goto f
}
hZ=m.G0
b=hZ+ -64
cO=G&7
w=G
cP=1
E:if cO!=0{goto F
}
eb= *_i64(a,uint32(l0))
n3= *_i64(a,uint32(w))
*_i64(a,uint32(b))=eb^n3
ec= *_i64(a,uint32(l0)+8)
n4= *_i64(a,uint32(w)+8)
*_i64(a,uint32(b)+8)=ec^n4
ed= *_i64(a,uint32(l0)+16)
n5= *_i64(a,uint32(w)+16)
*_i64(a,uint32(b)+16)=ed^n5
ee= *_i64(a,uint32(l0)+24)
n6= *_i64(a,uint32(w)+24)
*_i64(a,uint32(b)+24)=ee^n6
ef= *_i64(a,uint32(l0)+32)
n7= *_i64(a,uint32(w)+32)
*_i64(a,uint32(b)+32)=ef^n7
eg= *_i64(a,uint32(l0)+40)
n8= *_i64(a,uint32(w)+40)
*_i64(a,uint32(b)+40)=eg^n8
eh= *_i64(a,uint32(l0)+48)
n9= *_i64(a,uint32(w)+48)
*_i64(a,uint32(b)+48)=eh^n9
ei= *_i64(a,uint32(l0)+56)
oa= *_i64(a,uint32(w)+56)
ej=eb
ek=ec
el=ed
em=ee
en=ef
eo=eg
ep=eh
eq=ei
er=ei^oa
G: *_i64(a,uint32(b)+56)=er
aC=ej
aD=ek
aE=el
aF=em
aG=en
aH=eo
aI=ep
aJ=eq
ca=16384
H:h0=int32(*_u8(a,uint32(b)+57))
h1=int32(*_u8(a,uint32(b)+50))
h2=int32(*_u8(a,uint32(b)+43))
h3=int32(*_u8(a,uint32(b)+36))
h4=int32(*_u8(a,uint32(b)+29))
h5=int32(*_u8(a,uint32(b)+22))
h6=int32(*_u8(a,uint32(b)))
h7=int32(*_u8(a,uint32(b)+15))
h8=int32(*_u8(a,uint32(b)+61))
h9=int32(*_u8(a,uint32(b)+54))
ia=int32(*_u8(a,uint32(b)+47))
ib=int32(*_u8(a,uint32(b)+32))
ic=int32(*_u8(a,uint32(b)+25))
id=int32(*_u8(a,uint32(b)+18))
ie=int32(*_u8(a,uint32(b)+4))
ig=int32(*_u8(a,uint32(b)+11))
ih=int32(*_u8(a,uint32(b)+62))
ii=int32(*_u8(a,uint32(b)+55))
ij=int32(*_u8(a,uint32(b)+40))
ik=int32(*_u8(a,uint32(b)+33))
il=int32(*_u8(a,uint32(b)+26))
im=int32(*_u8(a,uint32(b)+19))
in=int32(*_u8(a,uint32(b)+5))
io=int32(*_u8(a,uint32(b)+12))
ip=int32(*_u8(a,uint32(b)+63))
iq=int32(*_u8(a,uint32(b)+48))
ir=int32(*_u8(a,uint32(b)+41))
is=int32(*_u8(a,uint32(b)+34))
it=int32(*_u8(a,uint32(b)+27))
iu=int32(*_u8(a,uint32(b)+20))
iv=int32(*_u8(a,uint32(b)+6))
iw=int32(*_u8(a,uint32(b)+13))
ix=int32(*_u8(a,uint32(b)+56))
iy=int32(*_u8(a,uint32(b)+49))
iz=int32(*_u8(a,uint32(b)+42))
iA=int32(*_u8(a,uint32(b)+35))
iB=int32(*_u8(a,uint32(b)+28))
iC=int32(*_u8(a,uint32(b)+21))
iD=int32(*_u8(a,uint32(b)+7))
iE=int32(*_u8(a,uint32(b)+14))
iF=int32(*_u8(a,uint32(b)+58))
iG=int32(*_u8(a,uint32(b)+51))
iH=int32(*_u8(a,uint32(b)+44))
iI=int32(*_u8(a,uint32(b)+37))
iJ=int32(*_u8(a,uint32(b)+30))
iK=int32(*_u8(a,uint32(b)+23))
iL=int32(*_u8(a,uint32(b)+1))
iM=int32(*_u8(a,uint32(b)+8))
iN=int32(*_u8(a,uint32(b)+59))
iO=int32(*_u8(a,uint32(b)+52))
iP=int32(*_u8(a,uint32(b)+45))
iQ=int32(*_u8(a,uint32(b)+38))
iR=int32(*_u8(a,uint32(b)+31))
iS=int32(*_u8(a,uint32(b)+16))
iT=int32(*_u8(a,uint32(b)+2))
iU=int32(*_u8(a,uint32(b)+9))
ag=29
B=2040
l=3
ob= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[96]))
ah=37
oc= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[97]))
ai=45
od= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[98]))
aj=53
L=56
oe= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[99]))
br=base.I32_wrap_i64(aF)
g=6
n=16320
of= *_i64(a,uint32(br<<(uint(g)%32)&n)+uint32(_consts[99]))
bs=base.I32_wrap_i64(aE)
N=2
og= *_i64(a,uint32(int32(uint32(bs)>>(uint(N)%32))&n)+uint32(_consts[100]))
bt=base.I32_wrap_i64(aD)
O=10
oh= *_i64(a,uint32(int32(uint32(bt)>>(uint(O)%32))&n)+uint32(_consts[101]))
bu=base.I32_wrap_i64(aC)
P=18
oi= *_i64(a,uint32(int32(uint32(bu)>>(uint(P)%32))&n)+uint32(_consts[102]))
es=ob^(oc^(od^(oe^(of^(og^(oh^oi))))))
iV=int32(*_u8(a,uint32(b)+60))
oj= *_i64(a,uint32(iV<<(uint(g)%32))+uint32(_consts[96]))
iW=int32(*_u8(a,uint32(b)+53))
ok= *_i64(a,uint32(iW<<(uint(g)%32))+uint32(_consts[97]))
iX=int32(*_u8(a,uint32(b)+46))
ol= *_i64(a,uint32(iX<<(uint(g)%32))+uint32(_consts[98]))
iY=int32(*_u8(a,uint32(b)+39))
om= *_i64(a,uint32(iY<<(uint(g)%32))+uint32(_consts[103]))
iZ=int32(*_u8(a,uint32(b)+24))
on= *_i64(a,uint32(iZ<<(uint(g)%32))+uint32(_consts[99]))
i0=int32(*_u8(a,uint32(b)+17))
oo= *_i64(a,uint32(i0<<(uint(g)%32))+uint32(_consts[100]))
i1=int32(*_u8(a,uint32(b)+3))
op= *_i64(a,uint32(i1<<(uint(g)%32))+uint32(_consts[102]))
i2=int32(*_u8(a,uint32(b)+10))
oq= *_i64(a,uint32(i2<<(uint(g)%32))+uint32(_consts[101]))
et=es^(oj^(ok^(ol^(om^(on^(oo^(op^oq)))))))
*_i64(a,uint32(b)+24)=et
or= *_i64(a,uint32(iN<<(uint(g)%32))+uint32(_consts[102]))
os= *_i64(a,uint32(iO<<(uint(g)%32))+uint32(_consts[96]))
ot= *_i64(a,uint32(iP<<(uint(g)%32))+uint32(_consts[97]))
ou= *_i64(a,uint32(iQ<<(uint(g)%32))+uint32(_consts[98]))
ov= *_i64(a,uint32(iR<<(uint(g)%32))+uint32(_consts[103]))
ow= *_i64(a,uint32(iS<<(uint(g)%32))+uint32(_consts[99]))
ox= *_i64(a,uint32(iT<<(uint(g)%32))+uint32(_consts[101]))
oy= *_i64(a,uint32(iU<<(uint(g)%32))+uint32(_consts[100]))
bv=base.I32_wrap_i64(aJ)
oz= *_i64(a,uint32(int32(uint32(bv)>>(uint(P)%32))&n)+uint32(_consts[102]))
oA= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[96]))
oB= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[97]))
oC= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[98]))
oD= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[99]))
oE= *_i64(a,uint32(bs<<(uint(g)%32)&n)+uint32(_consts[99]))
oF= *_i64(a,uint32(int32(uint32(bt)>>(uint(N)%32))&n)+uint32(_consts[100]))
oG= *_i64(a,uint32(int32(uint32(bu)>>(uint(O)%32))&n)+uint32(_consts[101]))
eu=oz^(oA^(oB^(oC^(oD^(oE^(oF^oG))))))
ev=or^(os^(ot^(ou^(ov^(ow^(ox^oy))))))^eu
*_i64(a,uint32(b)+16)=ev
oH= *_i64(a,uint32(iF<<(uint(g)%32))+uint32(_consts[101]))
oI= *_i64(a,uint32(iG<<(uint(g)%32))+uint32(_consts[102]))
oJ= *_i64(a,uint32(iH<<(uint(g)%32))+uint32(_consts[96]))
oK= *_i64(a,uint32(iI<<(uint(g)%32))+uint32(_consts[97]))
oL= *_i64(a,uint32(iJ<<(uint(g)%32))+uint32(_consts[98]))
oM= *_i64(a,uint32(iK<<(uint(g)%32))+uint32(_consts[103]))
oN= *_i64(a,uint32(iL<<(uint(g)%32))+uint32(_consts[100]))
oO= *_i64(a,uint32(iM<<(uint(g)%32))+uint32(_consts[99]))
oP= *_i64(a,uint32(int32(uint32(bv)>>(uint(O)%32))&n)+uint32(_consts[101]))
bw=base.I32_wrap_i64(aI)
oQ= *_i64(a,uint32(int32(uint32(bw)>>(uint(P)%32))&n)+uint32(_consts[102]))
oR= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[96]))
oS= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[97]))
oT= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[98]))
oU= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[99]))
oV= *_i64(a,uint32(bt<<(uint(g)%32)&n)+uint32(_consts[99]))
oW= *_i64(a,uint32(int32(uint32(bu)>>(uint(N)%32))&n)+uint32(_consts[100]))
ew=oP^(oQ^(oR^(oS^(oT^(oU^(oV^oW))))))
ex=oH^(oI^(oJ^(oK^(oL^(oM^(oN^oO))))))^ew
*_i64(a,uint32(b)+8)=ex
oX= *_i64(a,uint32(ix<<(uint(g)%32))+uint32(_consts[99]))
oY= *_i64(a,uint32(iy<<(uint(g)%32))+uint32(_consts[100]))
oZ= *_i64(a,uint32(iz<<(uint(g)%32))+uint32(_consts[101]))
o0= *_i64(a,uint32(iA<<(uint(g)%32))+uint32(_consts[102]))
o1= *_i64(a,uint32(iB<<(uint(g)%32))+uint32(_consts[96]))
o2= *_i64(a,uint32(iC<<(uint(g)%32))+uint32(_consts[97]))
o3= *_i64(a,uint32(iD<<(uint(g)%32))+uint32(_consts[103]))
o4= *_i64(a,uint32(iE<<(uint(g)%32))+uint32(_consts[98]))
o5= *_i64(a,uint32(bv<<(uint(g)%32)&n)+uint32(_consts[99]))
o6= *_i64(a,uint32(int32(uint32(bw)>>(uint(N)%32))&n)+uint32(_consts[100]))
bx=base.I32_wrap_i64(aH)
o7= *_i64(a,uint32(int32(uint32(bx)>>(uint(O)%32))&n)+uint32(_consts[101]))
by=base.I32_wrap_i64(aG)
o8= *_i64(a,uint32(int32(uint32(by)>>(uint(P)%32))&n)+uint32(_consts[102]))
o9= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[96]))
pa= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[97]))
pb= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[98]))
pc= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[99]))
ey=o5^(o6^(o7^(o8^(o9^(pa^(pb^pc))))))
ez=oX^(oY^(oZ^(o0^(o1^(o2^(o3^o4))))))^ey
*_i64(a,uint32(b)+56)=ez
pd= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[99]))
pe= *_i64(a,uint32(bw<<(uint(g)%32)&n)+uint32(_consts[99]))
pf= *_i64(a,uint32(int32(uint32(bx)>>(uint(N)%32))&n)+uint32(_consts[100]))
pg= *_i64(a,uint32(int32(uint32(by)>>(uint(O)%32))&n)+uint32(_consts[101]))
ph= *_i64(a,uint32(int32(uint32(br)>>(uint(P)%32))&n)+uint32(_consts[102]))
pi= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[96]))
pj= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[97]))
pk= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[98]))
eA=pd^(pe^(pf^(pg^(ph^(pi^(pj^pk))))))
pl= *_i64(a,uint32(ip<<(uint(g)%32))+uint32(_consts[103]))
pm= *_i64(a,uint32(iq<<(uint(g)%32))+uint32(_consts[99]))
pn= *_i64(a,uint32(ir<<(uint(g)%32))+uint32(_consts[100]))
po= *_i64(a,uint32(is<<(uint(g)%32))+uint32(_consts[101]))
pp= *_i64(a,uint32(it<<(uint(g)%32))+uint32(_consts[102]))
pq= *_i64(a,uint32(iu<<(uint(g)%32))+uint32(_consts[96]))
pr= *_i64(a,uint32(iv<<(uint(g)%32))+uint32(_consts[98]))
ps= *_i64(a,uint32(iw<<(uint(g)%32))+uint32(_consts[97]))
eB=eA^(pl^(pm^(pn^(po^(pp^(pq^(pr^ps)))))))
*_i64(a,uint32(b)+48)=eB
pt= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[98]))
pu= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[99]))
pv= *_i64(a,uint32(bx<<(uint(g)%32)&n)+uint32(_consts[99]))
pw= *_i64(a,uint32(int32(uint32(by)>>(uint(N)%32))&n)+uint32(_consts[100]))
px= *_i64(a,uint32(int32(uint32(br)>>(uint(O)%32))&n)+uint32(_consts[101]))
py= *_i64(a,uint32(int32(uint32(bs)>>(uint(P)%32))&n)+uint32(_consts[102]))
pz= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[96]))
pA= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[97]))
eC=pt^(pu^(pv^(pw^(px^(py^(pz^pA))))))
pB= *_i64(a,uint32(ih<<(uint(g)%32))+uint32(_consts[98]))
pC= *_i64(a,uint32(ii<<(uint(g)%32))+uint32(_consts[103]))
pD= *_i64(a,uint32(ij<<(uint(g)%32))+uint32(_consts[99]))
pE= *_i64(a,uint32(ik<<(uint(g)%32))+uint32(_consts[100]))
pF= *_i64(a,uint32(il<<(uint(g)%32))+uint32(_consts[101]))
pG= *_i64(a,uint32(im<<(uint(g)%32))+uint32(_consts[102]))
pH= *_i64(a,uint32(in<<(uint(g)%32))+uint32(_consts[97]))
pI= *_i64(a,uint32(io<<(uint(g)%32))+uint32(_consts[96]))
eD=eC^(pB^(pC^(pD^(pE^(pF^(pG^(pH^pI)))))))
*_i64(a,uint32(b)+40)=eD
pJ= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[97]))
pK= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[98]))
pL= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[99]))
pM= *_i64(a,uint32(by<<(uint(g)%32)&n)+uint32(_consts[99]))
pN= *_i64(a,uint32(int32(uint32(br)>>(uint(N)%32))&n)+uint32(_consts[100]))
pO= *_i64(a,uint32(int32(uint32(bs)>>(uint(O)%32))&n)+uint32(_consts[101]))
pP= *_i64(a,uint32(int32(uint32(bt)>>(uint(P)%32))&n)+uint32(_consts[102]))
pQ= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[96]))
eE=pJ^(pK^(pL^(pM^(pN^(pO^(pP^pQ))))))
pR= *_i64(a,uint32(h8<<(uint(g)%32))+uint32(_consts[97]))
pS= *_i64(a,uint32(h9<<(uint(g)%32))+uint32(_consts[98]))
pT= *_i64(a,uint32(ia<<(uint(g)%32))+uint32(_consts[103]))
pU= *_i64(a,uint32(ib<<(uint(g)%32))+uint32(_consts[99]))
pV= *_i64(a,uint32(ic<<(uint(g)%32))+uint32(_consts[100]))
pW= *_i64(a,uint32(id<<(uint(g)%32))+uint32(_consts[101]))
pX= *_i64(a,uint32(ie<<(uint(g)%32))+uint32(_consts[96]))
pY= *_i64(a,uint32(ig<<(uint(g)%32))+uint32(_consts[102]))
eF=eE^(pR^(pS^(pT^(pU^(pV^(pW^(pX^pY)))))))
*_i64(a,uint32(b)+32)=eF
pZ= *_i64(a,uint32(int32(uint32(bv)>>(uint(N)%32))&n)+uint32(_consts[100]))
p0= *_i64(a,uint32(int32(uint32(bw)>>(uint(O)%32))&n)+uint32(_consts[101]))
p1= *_i64(a,uint32(int32(uint32(bx)>>(uint(P)%32))&n)+uint32(_consts[102]))
p2= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[96]))
p3= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[97]))
p4= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[98]))
p5= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[99]))
p6= *_i64(a,uint32(ca)+uint32(_consts[99]))
p7= *_i64(a,uint32(bu<<(uint(g)%32)&n)+uint32(_consts[99]))
eG=pZ^(p0^(p1^(p2^(p3^(p4^(p5^(p6^p7)))))))
p8= *_i64(a,uint32(h0<<(uint(g)%32))+uint32(_consts[100]))
p9= *_i64(a,uint32(h1<<(uint(g)%32))+uint32(_consts[101]))
qa= *_i64(a,uint32(h2<<(uint(g)%32))+uint32(_consts[102]))
qb= *_i64(a,uint32(h3<<(uint(g)%32))+uint32(_consts[96]))
qc= *_i64(a,uint32(h4<<(uint(g)%32))+uint32(_consts[97]))
qd= *_i64(a,uint32(h5<<(uint(g)%32))+uint32(_consts[98]))
qe= *_i64(a,uint32(h6<<(uint(g)%32))+uint32(_consts[99]))
qf= *_i64(a,uint32(h7<<(uint(g)%32))+uint32(_consts[103]))
eH=eG^(p8^(p9^(qa^(qb^(qc^(qd^(qe^qf)))))))
*_i64(a,uint32(b))=eH
cQ=ca+8
if cQ!=16464{aC=eG
aD=ew
aE=eu
aF=es
aG=eE
aH=eC
aI=eA
aJ=ey
ca=cQ
goto H
}
if cO!=0{goto I
}
qg= *_i64(a,uint32(w))
qh= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=qg^qh^eH
qi= *_i64(a,uint32(w)+8)
qj= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=qi^qj^ex
qk= *_i64(a,uint32(w)+16)
ql= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=qk^ql^ev
qm= *_i64(a,uint32(w)+24)
qn= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l0)+24)=qm^qn^et
qo= *_i64(a,uint32(w)+32)
qp= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+32)=qo^qp^eF
qq= *_i64(a,uint32(w)+40)
qr= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=qq^qr^eD
qs= *_i64(a,uint32(w)+48)
qt= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=qs^qt^eB
qu= *_i64(a,uint32(w)+56)
qv= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l0)+56)=qu^qv^ez
J:cX=cP-1
if cX!=0{w=w- -64
cP=cX
goto E
}
co=0
goto f
F:dW= *_i64(a,uint32(w)+56)
*_i64(a,uint32(b)+56)=dW
dX= *_i64(a,uint32(w)+48)
*_i64(a,uint32(b)+48)=dX
dY= *_i64(a,uint32(w)+40)
*_i64(a,uint32(b)+40)=dY
dZ= *_i64(a,uint32(w)+32)
*_i64(a,uint32(b)+32)=dZ
d0= *_i64(a,uint32(w)+24)
*_i64(a,uint32(b)+24)=d0
d1= *_i64(a,uint32(w)+16)
*_i64(a,uint32(b)+16)=d1
d2= *_i64(a,uint32(w)+8)
*_i64(a,uint32(b)+8)=d2
d3= *_i64(a,uint32(l0))
n2= *_i64(a,uint32(w))
*_i64(a,uint32(b))=d3^n2
d4= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=d4^d2
d5= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=d5^d1
d6= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+24)=d6^d0
d7= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+32)=d7^dZ
d8= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+40)=d8^dY
d9= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(b)+48)=d9^dX
ea= *_i64(a,uint32(l0)+56)
ej=d3
ek=d4
el=d5
em=d6
en=d7
eo=d8
ep=d9
eq=ea
er=ea^dW
goto G
I:bi= -64
K:cR=l0+bi
cb= -64
cS=cR-cb
i3=int32(*_u8(a,uint32(cS)))
cT=w+bi
i4=int32(*_u8(a,uint32(cT-cb)))
cU=b+bi
i5=int32(*_u8(a,uint32(cU-cb)))
i6=i3^(i4^i5)
*_u8(a,uint32(cS))=uint8(i6)
cc=65
cV=cR+cc
i7=int32(*_u8(a,uint32(cV)))
i8=int32(*_u8(a,uint32(cT+cc)))
i9=int32(*_u8(a,uint32(cU+cc)))
ja=i7^(i8^i9)
*_u8(a,uint32(cV))=uint8(ja)
cW=bi+2
if cW!=0{bi=cW
goto K
}
goto J
q:jc=int32(*_u8(a,uint32(K)+1))
cd=int32(int64(int32(uint32(jc)>>(uint(cJ-bq)%32)))|int64(bz))
if H!=0{goto L
}
*_u8(a,uint32(aA+G))=uint8(cd)
M:ce=bh+8
if uint32(ce)<512{goto N
}
jf=m.G0
c=jf+ -64
cZ=G&7
x=G
c0=1
O:if cZ!=0{goto P
}
eX= *_i64(a,uint32(l0))
qx= *_i64(a,uint32(x))
*_i64(a,uint32(c))=eX^qx
eY= *_i64(a,uint32(l0)+8)
qy= *_i64(a,uint32(x)+8)
*_i64(a,uint32(c)+8)=eY^qy
eZ= *_i64(a,uint32(l0)+16)
qz= *_i64(a,uint32(x)+16)
*_i64(a,uint32(c)+16)=eZ^qz
e0= *_i64(a,uint32(l0)+24)
qA= *_i64(a,uint32(x)+24)
*_i64(a,uint32(c)+24)=e0^qA
e1= *_i64(a,uint32(l0)+32)
qB= *_i64(a,uint32(x)+32)
*_i64(a,uint32(c)+32)=e1^qB
e2= *_i64(a,uint32(l0)+40)
qC= *_i64(a,uint32(x)+40)
*_i64(a,uint32(c)+40)=e2^qC
e3= *_i64(a,uint32(l0)+48)
qD= *_i64(a,uint32(x)+48)
*_i64(a,uint32(c)+48)=e3^qD
e4= *_i64(a,uint32(l0)+56)
qE= *_i64(a,uint32(x)+56)
e5=eX
e6=eY
e7=eZ
e8=e0
e9=e1
fa=e2
fb=e3
fc=e4
fd=e4^qE
Q: *_i64(a,uint32(c)+56)=fd
aK=e5
aL=e6
aM=e7
aN=e8
aO=e9
aP=fa
aQ=fb
aR=fc
cf=16384
R:jg=int32(*_u8(a,uint32(c)+57))
jh=int32(*_u8(a,uint32(c)+50))
ji=int32(*_u8(a,uint32(c)+43))
jj=int32(*_u8(a,uint32(c)+36))
jk=int32(*_u8(a,uint32(c)+29))
jl=int32(*_u8(a,uint32(c)+22))
jm=int32(*_u8(a,uint32(c)))
jn=int32(*_u8(a,uint32(c)+15))
jo=int32(*_u8(a,uint32(c)+61))
jp=int32(*_u8(a,uint32(c)+54))
jq=int32(*_u8(a,uint32(c)+47))
jr=int32(*_u8(a,uint32(c)+32))
js=int32(*_u8(a,uint32(c)+25))
jt=int32(*_u8(a,uint32(c)+18))
ju=int32(*_u8(a,uint32(c)+4))
jv=int32(*_u8(a,uint32(c)+11))
jw=int32(*_u8(a,uint32(c)+62))
jx=int32(*_u8(a,uint32(c)+55))
jy=int32(*_u8(a,uint32(c)+40))
jz=int32(*_u8(a,uint32(c)+33))
jA=int32(*_u8(a,uint32(c)+26))
jB=int32(*_u8(a,uint32(c)+19))
jC=int32(*_u8(a,uint32(c)+5))
jD=int32(*_u8(a,uint32(c)+12))
jE=int32(*_u8(a,uint32(c)+63))
jF=int32(*_u8(a,uint32(c)+48))
jG=int32(*_u8(a,uint32(c)+41))
jH=int32(*_u8(a,uint32(c)+34))
jI=int32(*_u8(a,uint32(c)+27))
jJ=int32(*_u8(a,uint32(c)+20))
jK=int32(*_u8(a,uint32(c)+6))
jL=int32(*_u8(a,uint32(c)+13))
jM=int32(*_u8(a,uint32(c)+56))
jN=int32(*_u8(a,uint32(c)+49))
jO=int32(*_u8(a,uint32(c)+42))
jP=int32(*_u8(a,uint32(c)+35))
jQ=int32(*_u8(a,uint32(c)+28))
jR=int32(*_u8(a,uint32(c)+21))
jS=int32(*_u8(a,uint32(c)+7))
jT=int32(*_u8(a,uint32(c)+14))
jU=int32(*_u8(a,uint32(c)+58))
jV=int32(*_u8(a,uint32(c)+51))
jW=int32(*_u8(a,uint32(c)+44))
jX=int32(*_u8(a,uint32(c)+37))
jY=int32(*_u8(a,uint32(c)+30))
jZ=int32(*_u8(a,uint32(c)+23))
j0=int32(*_u8(a,uint32(c)+1))
j1=int32(*_u8(a,uint32(c)+8))
j2=int32(*_u8(a,uint32(c)+59))
j3=int32(*_u8(a,uint32(c)+52))
j4=int32(*_u8(a,uint32(c)+45))
j5=int32(*_u8(a,uint32(c)+38))
j6=int32(*_u8(a,uint32(c)+31))
j7=int32(*_u8(a,uint32(c)+16))
j8=int32(*_u8(a,uint32(c)+2))
j9=int32(*_u8(a,uint32(c)+9))
ak=29
C=2040
o=3
qF= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[96]))
al=37
qG= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[97]))
am=45
qH= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[98]))
an=53
Q=56
qI= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[99]))
bA=base.I32_wrap_i64(aN)
h=6
p=16320
qJ= *_i64(a,uint32(bA<<(uint(h)%32)&p)+uint32(_consts[99]))
bB=base.I32_wrap_i64(aM)
R=2
qK= *_i64(a,uint32(int32(uint32(bB)>>(uint(R)%32))&p)+uint32(_consts[100]))
bC=base.I32_wrap_i64(aL)
S=10
qL= *_i64(a,uint32(int32(uint32(bC)>>(uint(S)%32))&p)+uint32(_consts[101]))
bD=base.I32_wrap_i64(aK)
T=18
qM= *_i64(a,uint32(int32(uint32(bD)>>(uint(T)%32))&p)+uint32(_consts[102]))
fe=qF^(qG^(qH^(qI^(qJ^(qK^(qL^qM))))))
ka=int32(*_u8(a,uint32(c)+60))
qN= *_i64(a,uint32(ka<<(uint(h)%32))+uint32(_consts[96]))
kb=int32(*_u8(a,uint32(c)+53))
qO= *_i64(a,uint32(kb<<(uint(h)%32))+uint32(_consts[97]))
kc=int32(*_u8(a,uint32(c)+46))
qP= *_i64(a,uint32(kc<<(uint(h)%32))+uint32(_consts[98]))
kd=int32(*_u8(a,uint32(c)+39))
qQ= *_i64(a,uint32(kd<<(uint(h)%32))+uint32(_consts[103]))
ke=int32(*_u8(a,uint32(c)+24))
qR= *_i64(a,uint32(ke<<(uint(h)%32))+uint32(_consts[99]))
kf=int32(*_u8(a,uint32(c)+17))
qS= *_i64(a,uint32(kf<<(uint(h)%32))+uint32(_consts[100]))
kg=int32(*_u8(a,uint32(c)+3))
qT= *_i64(a,uint32(kg<<(uint(h)%32))+uint32(_consts[102]))
kh=int32(*_u8(a,uint32(c)+10))
qU= *_i64(a,uint32(kh<<(uint(h)%32))+uint32(_consts[101]))
ff=fe^(qN^(qO^(qP^(qQ^(qR^(qS^(qT^qU)))))))
*_i64(a,uint32(c)+24)=ff
qV= *_i64(a,uint32(j2<<(uint(h)%32))+uint32(_consts[102]))
qW= *_i64(a,uint32(j3<<(uint(h)%32))+uint32(_consts[96]))
qX= *_i64(a,uint32(j4<<(uint(h)%32))+uint32(_consts[97]))
qY= *_i64(a,uint32(j5<<(uint(h)%32))+uint32(_consts[98]))
qZ= *_i64(a,uint32(j6<<(uint(h)%32))+uint32(_consts[103]))
q0= *_i64(a,uint32(j7<<(uint(h)%32))+uint32(_consts[99]))
q1= *_i64(a,uint32(j8<<(uint(h)%32))+uint32(_consts[101]))
q2= *_i64(a,uint32(j9<<(uint(h)%32))+uint32(_consts[100]))
bE=base.I32_wrap_i64(aR)
q3= *_i64(a,uint32(int32(uint32(bE)>>(uint(T)%32))&p)+uint32(_consts[102]))
q4= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[96]))
q5= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[97]))
q6= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[98]))
q7= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[99]))
q8= *_i64(a,uint32(bB<<(uint(h)%32)&p)+uint32(_consts[99]))
q9= *_i64(a,uint32(int32(uint32(bC)>>(uint(R)%32))&p)+uint32(_consts[100]))
ra= *_i64(a,uint32(int32(uint32(bD)>>(uint(S)%32))&p)+uint32(_consts[101]))
fg=q3^(q4^(q5^(q6^(q7^(q8^(q9^ra))))))
fh=qV^(qW^(qX^(qY^(qZ^(q0^(q1^q2))))))^fg
*_i64(a,uint32(c)+16)=fh
rb= *_i64(a,uint32(jU<<(uint(h)%32))+uint32(_consts[101]))
rc= *_i64(a,uint32(jV<<(uint(h)%32))+uint32(_consts[102]))
rd= *_i64(a,uint32(jW<<(uint(h)%32))+uint32(_consts[96]))
re= *_i64(a,uint32(jX<<(uint(h)%32))+uint32(_consts[97]))
rf= *_i64(a,uint32(jY<<(uint(h)%32))+uint32(_consts[98]))
rg= *_i64(a,uint32(jZ<<(uint(h)%32))+uint32(_consts[103]))
rh= *_i64(a,uint32(j0<<(uint(h)%32))+uint32(_consts[100]))
ri= *_i64(a,uint32(j1<<(uint(h)%32))+uint32(_consts[99]))
rj= *_i64(a,uint32(int32(uint32(bE)>>(uint(S)%32))&p)+uint32(_consts[101]))
bF=base.I32_wrap_i64(aQ)
rk= *_i64(a,uint32(int32(uint32(bF)>>(uint(T)%32))&p)+uint32(_consts[102]))
rl= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[96]))
rm= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[97]))
rn= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[98]))
ro= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[99]))
rp= *_i64(a,uint32(bC<<(uint(h)%32)&p)+uint32(_consts[99]))
rq= *_i64(a,uint32(int32(uint32(bD)>>(uint(R)%32))&p)+uint32(_consts[100]))
fi=rj^(rk^(rl^(rm^(rn^(ro^(rp^rq))))))
fj=rb^(rc^(rd^(re^(rf^(rg^(rh^ri))))))^fi
*_i64(a,uint32(c)+8)=fj
rr= *_i64(a,uint32(jM<<(uint(h)%32))+uint32(_consts[99]))
rs= *_i64(a,uint32(jN<<(uint(h)%32))+uint32(_consts[100]))
rt= *_i64(a,uint32(jO<<(uint(h)%32))+uint32(_consts[101]))
ru= *_i64(a,uint32(jP<<(uint(h)%32))+uint32(_consts[102]))
rv= *_i64(a,uint32(jQ<<(uint(h)%32))+uint32(_consts[96]))
rw= *_i64(a,uint32(jR<<(uint(h)%32))+uint32(_consts[97]))
rx= *_i64(a,uint32(jS<<(uint(h)%32))+uint32(_consts[103]))
ry= *_i64(a,uint32(jT<<(uint(h)%32))+uint32(_consts[98]))
rz= *_i64(a,uint32(bE<<(uint(h)%32)&p)+uint32(_consts[99]))
rA= *_i64(a,uint32(int32(uint32(bF)>>(uint(R)%32))&p)+uint32(_consts[100]))
bG=base.I32_wrap_i64(aP)
rB= *_i64(a,uint32(int32(uint32(bG)>>(uint(S)%32))&p)+uint32(_consts[101]))
bH=base.I32_wrap_i64(aO)
rC= *_i64(a,uint32(int32(uint32(bH)>>(uint(T)%32))&p)+uint32(_consts[102]))
rD= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[96]))
rE= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[97]))
rF= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[98]))
rG= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[99]))
fk=rz^(rA^(rB^(rC^(rD^(rE^(rF^rG))))))
fl=rr^(rs^(rt^(ru^(rv^(rw^(rx^ry))))))^fk
*_i64(a,uint32(c)+56)=fl
rH= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[99]))
rI= *_i64(a,uint32(bF<<(uint(h)%32)&p)+uint32(_consts[99]))
rJ= *_i64(a,uint32(int32(uint32(bG)>>(uint(R)%32))&p)+uint32(_consts[100]))
rK= *_i64(a,uint32(int32(uint32(bH)>>(uint(S)%32))&p)+uint32(_consts[101]))
rL= *_i64(a,uint32(int32(uint32(bA)>>(uint(T)%32))&p)+uint32(_consts[102]))
rM= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[96]))
rN= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[97]))
rO= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[98]))
fm=rH^(rI^(rJ^(rK^(rL^(rM^(rN^rO))))))
rP= *_i64(a,uint32(jE<<(uint(h)%32))+uint32(_consts[103]))
rQ= *_i64(a,uint32(jF<<(uint(h)%32))+uint32(_consts[99]))
rR= *_i64(a,uint32(jG<<(uint(h)%32))+uint32(_consts[100]))
rS= *_i64(a,uint32(jH<<(uint(h)%32))+uint32(_consts[101]))
rT= *_i64(a,uint32(jI<<(uint(h)%32))+uint32(_consts[102]))
rU= *_i64(a,uint32(jJ<<(uint(h)%32))+uint32(_consts[96]))
rV= *_i64(a,uint32(jK<<(uint(h)%32))+uint32(_consts[98]))
rW= *_i64(a,uint32(jL<<(uint(h)%32))+uint32(_consts[97]))
fn=fm^(rP^(rQ^(rR^(rS^(rT^(rU^(rV^rW)))))))
*_i64(a,uint32(c)+48)=fn
rX= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[98]))
rY= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[99]))
rZ= *_i64(a,uint32(bG<<(uint(h)%32)&p)+uint32(_consts[99]))
r0= *_i64(a,uint32(int32(uint32(bH)>>(uint(R)%32))&p)+uint32(_consts[100]))
r1= *_i64(a,uint32(int32(uint32(bA)>>(uint(S)%32))&p)+uint32(_consts[101]))
r2= *_i64(a,uint32(int32(uint32(bB)>>(uint(T)%32))&p)+uint32(_consts[102]))
r3= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[96]))
r4= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[97]))
fo=rX^(rY^(rZ^(r0^(r1^(r2^(r3^r4))))))
r5= *_i64(a,uint32(jw<<(uint(h)%32))+uint32(_consts[98]))
r6= *_i64(a,uint32(jx<<(uint(h)%32))+uint32(_consts[103]))
r7= *_i64(a,uint32(jy<<(uint(h)%32))+uint32(_consts[99]))
r8= *_i64(a,uint32(jz<<(uint(h)%32))+uint32(_consts[100]))
r9= *_i64(a,uint32(jA<<(uint(h)%32))+uint32(_consts[101]))
sa= *_i64(a,uint32(jB<<(uint(h)%32))+uint32(_consts[102]))
sb= *_i64(a,uint32(jC<<(uint(h)%32))+uint32(_consts[97]))
sc= *_i64(a,uint32(jD<<(uint(h)%32))+uint32(_consts[96]))
fp=fo^(r5^(r6^(r7^(r8^(r9^(sa^(sb^sc)))))))
*_i64(a,uint32(c)+40)=fp
sd= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[97]))
se= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[98]))
sf= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[99]))
sg= *_i64(a,uint32(bH<<(uint(h)%32)&p)+uint32(_consts[99]))
sh= *_i64(a,uint32(int32(uint32(bA)>>(uint(R)%32))&p)+uint32(_consts[100]))
si= *_i64(a,uint32(int32(uint32(bB)>>(uint(S)%32))&p)+uint32(_consts[101]))
sj= *_i64(a,uint32(int32(uint32(bC)>>(uint(T)%32))&p)+uint32(_consts[102]))
sk= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[96]))
fq=sd^(se^(sf^(sg^(sh^(si^(sj^sk))))))
sl= *_i64(a,uint32(jo<<(uint(h)%32))+uint32(_consts[97]))
sm= *_i64(a,uint32(jp<<(uint(h)%32))+uint32(_consts[98]))
sn= *_i64(a,uint32(jq<<(uint(h)%32))+uint32(_consts[103]))
so= *_i64(a,uint32(jr<<(uint(h)%32))+uint32(_consts[99]))
sp= *_i64(a,uint32(js<<(uint(h)%32))+uint32(_consts[100]))
sq= *_i64(a,uint32(jt<<(uint(h)%32))+uint32(_consts[101]))
sr= *_i64(a,uint32(ju<<(uint(h)%32))+uint32(_consts[96]))
ss= *_i64(a,uint32(jv<<(uint(h)%32))+uint32(_consts[102]))
fr=fq^(sl^(sm^(sn^(so^(sp^(sq^(sr^ss)))))))
*_i64(a,uint32(c)+32)=fr
st= *_i64(a,uint32(int32(uint32(bE)>>(uint(R)%32))&p)+uint32(_consts[100]))
su= *_i64(a,uint32(int32(uint32(bF)>>(uint(S)%32))&p)+uint32(_consts[101]))
sv= *_i64(a,uint32(int32(uint32(bG)>>(uint(T)%32))&p)+uint32(_consts[102]))
sw= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[96]))
sx= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[97]))
sy= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[98]))
sz= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[99]))
sA= *_i64(a,uint32(cf)+uint32(_consts[99]))
sB= *_i64(a,uint32(bD<<(uint(h)%32)&p)+uint32(_consts[99]))
fs=st^(su^(sv^(sw^(sx^(sy^(sz^(sA^sB)))))))
sC= *_i64(a,uint32(jg<<(uint(h)%32))+uint32(_consts[100]))
sD= *_i64(a,uint32(jh<<(uint(h)%32))+uint32(_consts[101]))
sE= *_i64(a,uint32(ji<<(uint(h)%32))+uint32(_consts[102]))
sF= *_i64(a,uint32(jj<<(uint(h)%32))+uint32(_consts[96]))
sG= *_i64(a,uint32(jk<<(uint(h)%32))+uint32(_consts[97]))
sH= *_i64(a,uint32(jl<<(uint(h)%32))+uint32(_consts[98]))
sI= *_i64(a,uint32(jm<<(uint(h)%32))+uint32(_consts[99]))
sJ= *_i64(a,uint32(jn<<(uint(h)%32))+uint32(_consts[103]))
ft=fs^(sC^(sD^(sE^(sF^(sG^(sH^(sI^sJ)))))))
*_i64(a,uint32(c))=ft
c1=cf+8
if c1!=16464{aK=fs
aL=fi
aM=fg
aN=fe
aO=fq
aP=fo
aQ=fm
aR=fk
cf=c1
goto R
}
if cZ!=0{goto S
}
sK= *_i64(a,uint32(x))
sL= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=sK^sL^ft
sM= *_i64(a,uint32(x)+8)
sN= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=sM^sN^fj
sO= *_i64(a,uint32(x)+16)
sP= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=sO^sP^fh
sQ= *_i64(a,uint32(x)+24)
sR= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l0)+24)=sQ^sR^ff
sS= *_i64(a,uint32(x)+32)
sT= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+32)=sS^sT^fr
sU= *_i64(a,uint32(x)+40)
sV= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=sU^sV^fp
sW= *_i64(a,uint32(x)+48)
sX= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=sW^sX^fn
sY= *_i64(a,uint32(x)+56)
sZ= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l0)+56)=sY^sZ^fl
T:c8=c0-1
if c8!=0{x=x- -64
c0=c8
goto O
}
ci=ce&511
c9=0
U:da=K+1
db=bg-8
if H==0{cn=da
bQ=db
bR=ci
goto e
}
dq=da
dr=db
ds=c9
dt=ci
du=cd<<(uint(cK)%32)
goto C
L:cY=aA+G
jd=int32(*_u8(a,uint32(cY)))
je=jd|int32(uint32(cd&255)>>(uint(H)%32))
*_u8(a,uint32(cY))=uint8(je)
goto M
N:ci=ce
c9=aA+1
goto U
P:eI= *_i64(a,uint32(x)+56)
*_i64(a,uint32(c)+56)=eI
eJ= *_i64(a,uint32(x)+48)
*_i64(a,uint32(c)+48)=eJ
eK= *_i64(a,uint32(x)+40)
*_i64(a,uint32(c)+40)=eK
eL= *_i64(a,uint32(x)+32)
*_i64(a,uint32(c)+32)=eL
eM= *_i64(a,uint32(x)+24)
*_i64(a,uint32(c)+24)=eM
eN= *_i64(a,uint32(x)+16)
*_i64(a,uint32(c)+16)=eN
eO= *_i64(a,uint32(x)+8)
*_i64(a,uint32(c)+8)=eO
eP= *_i64(a,uint32(l0))
qw= *_i64(a,uint32(x))
*_i64(a,uint32(c))=eP^qw
eQ= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(c)+8)=eQ^eO
eR= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(c)+16)=eR^eN
eS= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(c)+24)=eS^eM
eT= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(c)+32)=eT^eL
eU= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(c)+40)=eU^eK
eV= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(c)+48)=eV^eJ
eW= *_i64(a,uint32(l0)+56)
e5=eP
e6=eQ
e7=eR
e8=eS
e9=eT
fa=eU
fb=eV
fc=eW
fd=eW^eI
goto Q
S:bj= -64
V:c2=l0+bj
cg= -64
c3=c2-cg
ki=int32(*_u8(a,uint32(c3)))
c4=x+bj
kj=int32(*_u8(a,uint32(c4-cg)))
c5=c+bj
kk=int32(*_u8(a,uint32(c5-cg)))
kl=ki^(kj^kk)
*_u8(a,uint32(c3))=uint8(kl)
ch=65
c6=c2+ch
km=int32(*_u8(a,uint32(c6)))
kn=int32(*_u8(a,uint32(c4+ch)))
ko=int32(*_u8(a,uint32(c5+ch)))
kp=km^(kn^ko)
*_u8(a,uint32(c6))=uint8(kp)
c7=bj+2
if c7!=0{bj=c7
goto V
}
goto T
r:dc=aA+G
kq=int32(*_u8(a,uint32(dc)))
kr=kq|int32(uint32(bz&255)>>(uint(H)%32))
*_u8(a,uint32(dc))=uint8(kr)
goto s
t:cm=dd
dp=aA+1
goto A
v:fu= *_i64(a,uint32(y)+56)
*_i64(a,uint32(d)+56)=fu
fv= *_i64(a,uint32(y)+48)
*_i64(a,uint32(d)+48)=fv
fw= *_i64(a,uint32(y)+40)
*_i64(a,uint32(d)+40)=fw
fx= *_i64(a,uint32(y)+32)
*_i64(a,uint32(d)+32)=fx
fy= *_i64(a,uint32(y)+24)
*_i64(a,uint32(d)+24)=fy
fz= *_i64(a,uint32(y)+16)
*_i64(a,uint32(d)+16)=fz
fA= *_i64(a,uint32(y)+8)
*_i64(a,uint32(d)+8)=fA
fB= *_i64(a,uint32(l0))
s0= *_i64(a,uint32(y))
*_i64(a,uint32(d))=fB^s0
fC= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(d)+8)=fC^fA
fD= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(d)+16)=fD^fz
fE= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(d)+24)=fE^fy
fF= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(d)+32)=fF^fx
fG= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(d)+40)=fG^fw
fH= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(d)+48)=fH^fv
fI= *_i64(a,uint32(l0)+56)
fR=fB
fS=fC
fT=fD
fU=fE
fV=fF
fW=fG
fX=fH
fY=fI
fZ=fI^fu
goto w
y:bk= -64
W:dh=l0+bk
ck= -64
di=dh-ck
lv=int32(*_u8(a,uint32(di)))
dj=y+bk
lw=int32(*_u8(a,uint32(dj-ck)))
dk=d+bk
lx=int32(*_u8(a,uint32(dk-ck)))
ly=lv^(lw^lx)
*_u8(a,uint32(di))=uint8(ly)
cl=65
dl=dh+cl
lz=int32(*_u8(a,uint32(dl)))
lA=int32(*_u8(a,uint32(dj+cl)))
lB=int32(*_u8(a,uint32(dk+cl)))
lC=lz^(lA^lB)
*_u8(a,uint32(dl))=uint8(lC)
dm=bk+2
if dm!=0{bk=dm
goto W
}
goto z
B:cn=K
bQ=0
bR=cm
goto e
d:dJ=int32(uint32(aB)>>3)
ct=512-aB
if uint32(ct)<=uint32(J){goto X
}
dU=int32(uint32(J)>>3)
if dU!=0{goto Y
}
Z:dV=I
cy=J+aB
cz=0
aa: *_i32(a,uint32(l0)+128)=cy
if cz!=0{bl=dV
bm=cz
bn=cy
I=bl
J=bm
aB=bn
goto c
}
goto b
j:gg= *_i64(a,uint32(z)+56)
*_i64(a,uint32(e)+56)=gg
gh= *_i64(a,uint32(z)+48)
*_i64(a,uint32(e)+48)=gh
gi= *_i64(a,uint32(z)+40)
*_i64(a,uint32(e)+40)=gi
gj= *_i64(a,uint32(z)+32)
*_i64(a,uint32(e)+32)=gj
gk= *_i64(a,uint32(z)+24)
*_i64(a,uint32(e)+24)=gk
gl= *_i64(a,uint32(z)+16)
*_i64(a,uint32(e)+16)=gl
gm= *_i64(a,uint32(z)+8)
*_i64(a,uint32(e)+8)=gm
gn= *_i64(a,uint32(l0))
vu= *_i64(a,uint32(z))
*_i64(a,uint32(e))=gn^vu
gp= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(e)+8)=gp^gm
gq= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(e)+16)=gq^gl
gr= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(e)+24)=gr^gk
gs= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(e)+32)=gs^gj
gt= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(e)+40)=gt^gi
gu= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(e)+48)=gu^gh
gv= *_i64(a,uint32(l0)+56)
gE=gn
gF=gp
gG=gq
gH=gr
gI=gs
gJ=gt
gK=gu
gL=gv
gM=gv^gg
goto k
m:bo= -64
ab:dB=l0+bo
cr= -64
dC=dB-cr
mJ=int32(*_u8(a,uint32(dC)))
dD=z+bo
mK=int32(*_u8(a,uint32(dD-cr)))
dE=e+bo
mL=int32(*_u8(a,uint32(dE-cr)))
mM=mJ^(mK^mL)
*_u8(a,uint32(dC))=uint8(mM)
cs=65
dF=dB+cs
mN=int32(*_u8(a,uint32(dF)))
mO=int32(*_u8(a,uint32(dD+cs)))
mP=int32(*_u8(a,uint32(dE+cs)))
mQ=mN^(mO^mP)
*_u8(a,uint32(dF))=uint8(mQ)
dG=bo+2
if dG!=0{bo=dG
goto ab
}
goto n
X:cu=int32(uint32(ct)>>3)
if cu!=0{goto ac
}
ad:mR=m.G0
f=mR+ -64
dK=bS&7
A=bS
dL=1
ae:if dK!=0{goto af
}
hi= *_i64(a,uint32(l0))
xZ= *_i64(a,uint32(A))
*_i64(a,uint32(f))=hi^xZ
hj= *_i64(a,uint32(l0)+8)
x0= *_i64(a,uint32(A)+8)
*_i64(a,uint32(f)+8)=hj^x0
hk= *_i64(a,uint32(l0)+16)
x1= *_i64(a,uint32(A)+16)
*_i64(a,uint32(f)+16)=hk^x1
hl= *_i64(a,uint32(l0)+24)
x2= *_i64(a,uint32(A)+24)
*_i64(a,uint32(f)+24)=hl^x2
hm= *_i64(a,uint32(l0)+32)
x3= *_i64(a,uint32(A)+32)
*_i64(a,uint32(f)+32)=hm^x3
hn= *_i64(a,uint32(l0)+40)
x4= *_i64(a,uint32(A)+40)
*_i64(a,uint32(f)+40)=hn^x4
ho= *_i64(a,uint32(l0)+48)
x5= *_i64(a,uint32(A)+48)
*_i64(a,uint32(f)+48)=ho^x5
hp= *_i64(a,uint32(l0)+56)
x6= *_i64(a,uint32(A)+56)
hq=hi
hr=hj
hs=hk
ht=hl
hu=hm
hv=hn
hw=ho
hx=hp
hy=hp^x6
ag: *_i64(a,uint32(f)+56)=hy
a8=hq
a9=hr
ba=hs
bb=ht
bc=hu
bd=hv
be=hw
bf=hx
cv=16384
ah:mS=int32(*_u8(a,uint32(f)+57))
mT=int32(*_u8(a,uint32(f)+50))
mU=int32(*_u8(a,uint32(f)+43))
mV=int32(*_u8(a,uint32(f)+36))
mW=int32(*_u8(a,uint32(f)+29))
mX=int32(*_u8(a,uint32(f)+22))
mY=int32(*_u8(a,uint32(f)))
mZ=int32(*_u8(a,uint32(f)+15))
m0=int32(*_u8(a,uint32(f)+61))
m1=int32(*_u8(a,uint32(f)+54))
m2=int32(*_u8(a,uint32(f)+47))
m3=int32(*_u8(a,uint32(f)+32))
m4=int32(*_u8(a,uint32(f)+25))
m5=int32(*_u8(a,uint32(f)+18))
m6=int32(*_u8(a,uint32(f)+4))
m7=int32(*_u8(a,uint32(f)+11))
m8=int32(*_u8(a,uint32(f)+62))
m9=int32(*_u8(a,uint32(f)+55))
na=int32(*_u8(a,uint32(f)+40))
nb=int32(*_u8(a,uint32(f)+33))
nc=int32(*_u8(a,uint32(f)+26))
nd=int32(*_u8(a,uint32(f)+19))
ne=int32(*_u8(a,uint32(f)+5))
nf=int32(*_u8(a,uint32(f)+12))
ng=int32(*_u8(a,uint32(f)+63))
nh=int32(*_u8(a,uint32(f)+48))
ni=int32(*_u8(a,uint32(f)+41))
nj=int32(*_u8(a,uint32(f)+34))
nk=int32(*_u8(a,uint32(f)+27))
nl=int32(*_u8(a,uint32(f)+20))
nm=int32(*_u8(a,uint32(f)+6))
nn=int32(*_u8(a,uint32(f)+13))
no=int32(*_u8(a,uint32(f)+56))
np=int32(*_u8(a,uint32(f)+49))
nq=int32(*_u8(a,uint32(f)+42))
nr=int32(*_u8(a,uint32(f)+35))
ns=int32(*_u8(a,uint32(f)+28))
nt=int32(*_u8(a,uint32(f)+21))
nu=int32(*_u8(a,uint32(f)+7))
nv=int32(*_u8(a,uint32(f)+14))
nw=int32(*_u8(a,uint32(f)+58))
nx=int32(*_u8(a,uint32(f)+51))
ny=int32(*_u8(a,uint32(f)+44))
nz=int32(*_u8(a,uint32(f)+37))
nA=int32(*_u8(a,uint32(f)+30))
nB=int32(*_u8(a,uint32(f)+23))
nC=int32(*_u8(a,uint32(f)+1))
nD=int32(*_u8(a,uint32(f)+8))
nE=int32(*_u8(a,uint32(f)+59))
nF=int32(*_u8(a,uint32(f)+52))
nG=int32(*_u8(a,uint32(f)+45))
nH=int32(*_u8(a,uint32(f)+38))
nI=int32(*_u8(a,uint32(f)+31))
nJ=int32(*_u8(a,uint32(f)+16))
nK=int32(*_u8(a,uint32(f)+2))
nL=int32(*_u8(a,uint32(f)+9))
aw=29
F=2040
u=3
x7= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[96]))
ax=37
x8= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[97]))
ay=45
x9= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[98]))
az=53
ac=56
ya= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[99]))
b1=base.I32_wrap_i64(bb)
k=6
v=16320
yb= *_i64(a,uint32(b1<<(uint(k)%32)&v)+uint32(_consts[99]))
b2=base.I32_wrap_i64(ba)
ad=2
yc= *_i64(a,uint32(int32(uint32(b2)>>(uint(ad)%32))&v)+uint32(_consts[100]))
b3=base.I32_wrap_i64(a9)
ae=10
yd= *_i64(a,uint32(int32(uint32(b3)>>(uint(ae)%32))&v)+uint32(_consts[101]))
b4=base.I32_wrap_i64(a8)
af=18
ye= *_i64(a,uint32(int32(uint32(b4)>>(uint(af)%32))&v)+uint32(_consts[102]))
hz=x7^(x8^(x9^(ya^(yb^(yc^(yd^ye))))))
nM=int32(*_u8(a,uint32(f)+60))
yf= *_i64(a,uint32(nM<<(uint(k)%32))+uint32(_consts[96]))
nN=int32(*_u8(a,uint32(f)+53))
yg= *_i64(a,uint32(nN<<(uint(k)%32))+uint32(_consts[97]))
nO=int32(*_u8(a,uint32(f)+46))
yh= *_i64(a,uint32(nO<<(uint(k)%32))+uint32(_consts[98]))
nP=int32(*_u8(a,uint32(f)+39))
yi= *_i64(a,uint32(nP<<(uint(k)%32))+uint32(_consts[103]))
nQ=int32(*_u8(a,uint32(f)+24))
yj= *_i64(a,uint32(nQ<<(uint(k)%32))+uint32(_consts[99]))
nR=int32(*_u8(a,uint32(f)+17))
yk= *_i64(a,uint32(nR<<(uint(k)%32))+uint32(_consts[100]))
nS=int32(*_u8(a,uint32(f)+3))
yl= *_i64(a,uint32(nS<<(uint(k)%32))+uint32(_consts[102]))
nT=int32(*_u8(a,uint32(f)+10))
ym= *_i64(a,uint32(nT<<(uint(k)%32))+uint32(_consts[101]))
hA=hz^(yf^(yg^(yh^(yi^(yj^(yk^(yl^ym)))))))
*_i64(a,uint32(f)+24)=hA
yn= *_i64(a,uint32(nE<<(uint(k)%32))+uint32(_consts[102]))
yo= *_i64(a,uint32(nF<<(uint(k)%32))+uint32(_consts[96]))
yp= *_i64(a,uint32(nG<<(uint(k)%32))+uint32(_consts[97]))
yq= *_i64(a,uint32(nH<<(uint(k)%32))+uint32(_consts[98]))
yr= *_i64(a,uint32(nI<<(uint(k)%32))+uint32(_consts[103]))
ys= *_i64(a,uint32(nJ<<(uint(k)%32))+uint32(_consts[99]))
yt= *_i64(a,uint32(nK<<(uint(k)%32))+uint32(_consts[101]))
yu= *_i64(a,uint32(nL<<(uint(k)%32))+uint32(_consts[100]))
b5=base.I32_wrap_i64(bf)
yv= *_i64(a,uint32(int32(uint32(b5)>>(uint(af)%32))&v)+uint32(_consts[102]))
yw= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[96]))
yx= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[97]))
yy= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[98]))
yz= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[99]))
yA= *_i64(a,uint32(b2<<(uint(k)%32)&v)+uint32(_consts[99]))
yB= *_i64(a,uint32(int32(uint32(b3)>>(uint(ad)%32))&v)+uint32(_consts[100]))
yC= *_i64(a,uint32(int32(uint32(b4)>>(uint(ae)%32))&v)+uint32(_consts[101]))
hB=yv^(yw^(yx^(yy^(yz^(yA^(yB^yC))))))
hC=yn^(yo^(yp^(yq^(yr^(ys^(yt^yu))))))^hB
*_i64(a,uint32(f)+16)=hC
yD= *_i64(a,uint32(nw<<(uint(k)%32))+uint32(_consts[101]))
yE= *_i64(a,uint32(nx<<(uint(k)%32))+uint32(_consts[102]))
yF= *_i64(a,uint32(ny<<(uint(k)%32))+uint32(_consts[96]))
yG= *_i64(a,uint32(nz<<(uint(k)%32))+uint32(_consts[97]))
yH= *_i64(a,uint32(nA<<(uint(k)%32))+uint32(_consts[98]))
yI= *_i64(a,uint32(nB<<(uint(k)%32))+uint32(_consts[103]))
yJ= *_i64(a,uint32(nC<<(uint(k)%32))+uint32(_consts[100]))
yK= *_i64(a,uint32(nD<<(uint(k)%32))+uint32(_consts[99]))
yL= *_i64(a,uint32(int32(uint32(b5)>>(uint(ae)%32))&v)+uint32(_consts[101]))
b6=base.I32_wrap_i64(be)
yM= *_i64(a,uint32(int32(uint32(b6)>>(uint(af)%32))&v)+uint32(_consts[102]))
yN= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[96]))
yO= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[97]))
yP= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[98]))
yQ= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[99]))
yR= *_i64(a,uint32(b3<<(uint(k)%32)&v)+uint32(_consts[99]))
yS= *_i64(a,uint32(int32(uint32(b4)>>(uint(ad)%32))&v)+uint32(_consts[100]))
hD=yL^(yM^(yN^(yO^(yP^(yQ^(yR^yS))))))
hE=yD^(yE^(yF^(yG^(yH^(yI^(yJ^yK))))))^hD
*_i64(a,uint32(f)+8)=hE
yT= *_i64(a,uint32(no<<(uint(k)%32))+uint32(_consts[99]))
yU= *_i64(a,uint32(np<<(uint(k)%32))+uint32(_consts[100]))
yV= *_i64(a,uint32(nq<<(uint(k)%32))+uint32(_consts[101]))
yW= *_i64(a,uint32(nr<<(uint(k)%32))+uint32(_consts[102]))
yX= *_i64(a,uint32(ns<<(uint(k)%32))+uint32(_consts[96]))
yY= *_i64(a,uint32(nt<<(uint(k)%32))+uint32(_consts[97]))
yZ= *_i64(a,uint32(nu<<(uint(k)%32))+uint32(_consts[103]))
y0= *_i64(a,uint32(nv<<(uint(k)%32))+uint32(_consts[98]))
y1= *_i64(a,uint32(b5<<(uint(k)%32)&v)+uint32(_consts[99]))
y2= *_i64(a,uint32(int32(uint32(b6)>>(uint(ad)%32))&v)+uint32(_consts[100]))
b7=base.I32_wrap_i64(bd)
y3= *_i64(a,uint32(int32(uint32(b7)>>(uint(ae)%32))&v)+uint32(_consts[101]))
b8=base.I32_wrap_i64(bc)
y4= *_i64(a,uint32(int32(uint32(b8)>>(uint(af)%32))&v)+uint32(_consts[102]))
y5= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[96]))
y6= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[97]))
y7= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[98]))
y8= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[99]))
hF=y1^(y2^(y3^(y4^(y5^(y6^(y7^y8))))))
hG=yT^(yU^(yV^(yW^(yX^(yY^(yZ^y0))))))^hF
*_i64(a,uint32(f)+56)=hG
y9= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[99]))
za= *_i64(a,uint32(b6<<(uint(k)%32)&v)+uint32(_consts[99]))
zb= *_i64(a,uint32(int32(uint32(b7)>>(uint(ad)%32))&v)+uint32(_consts[100]))
zc= *_i64(a,uint32(int32(uint32(b8)>>(uint(ae)%32))&v)+uint32(_consts[101]))
zd= *_i64(a,uint32(int32(uint32(b1)>>(uint(af)%32))&v)+uint32(_consts[102]))
ze= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[96]))
zf= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[97]))
zg= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[98]))
hH=y9^(za^(zb^(zc^(zd^(ze^(zf^zg))))))
zh= *_i64(a,uint32(ng<<(uint(k)%32))+uint32(_consts[103]))
zi= *_i64(a,uint32(nh<<(uint(k)%32))+uint32(_consts[99]))
zj= *_i64(a,uint32(ni<<(uint(k)%32))+uint32(_consts[100]))
zk= *_i64(a,uint32(nj<<(uint(k)%32))+uint32(_consts[101]))
zl= *_i64(a,uint32(nk<<(uint(k)%32))+uint32(_consts[102]))
zm= *_i64(a,uint32(nl<<(uint(k)%32))+uint32(_consts[96]))
zn= *_i64(a,uint32(nm<<(uint(k)%32))+uint32(_consts[98]))
zo= *_i64(a,uint32(nn<<(uint(k)%32))+uint32(_consts[97]))
hI=hH^(zh^(zi^(zj^(zk^(zl^(zm^(zn^zo)))))))
*_i64(a,uint32(f)+48)=hI
zp= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[98]))
zq= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[99]))
zr= *_i64(a,uint32(b7<<(uint(k)%32)&v)+uint32(_consts[99]))
zs= *_i64(a,uint32(int32(uint32(b8)>>(uint(ad)%32))&v)+uint32(_consts[100]))
zt= *_i64(a,uint32(int32(uint32(b1)>>(uint(ae)%32))&v)+uint32(_consts[101]))
zu= *_i64(a,uint32(int32(uint32(b2)>>(uint(af)%32))&v)+uint32(_consts[102]))
zv= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[96]))
zw= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[97]))
hJ=zp^(zq^(zr^(zs^(zt^(zu^(zv^zw))))))
zx= *_i64(a,uint32(m8<<(uint(k)%32))+uint32(_consts[98]))
zy= *_i64(a,uint32(m9<<(uint(k)%32))+uint32(_consts[103]))
zz= *_i64(a,uint32(na<<(uint(k)%32))+uint32(_consts[99]))
zA= *_i64(a,uint32(nb<<(uint(k)%32))+uint32(_consts[100]))
zB= *_i64(a,uint32(nc<<(uint(k)%32))+uint32(_consts[101]))
zC= *_i64(a,uint32(nd<<(uint(k)%32))+uint32(_consts[102]))
zD= *_i64(a,uint32(ne<<(uint(k)%32))+uint32(_consts[97]))
zE= *_i64(a,uint32(nf<<(uint(k)%32))+uint32(_consts[96]))
hK=hJ^(zx^(zy^(zz^(zA^(zB^(zC^(zD^zE)))))))
*_i64(a,uint32(f)+40)=hK
zF= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[97]))
zG= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[98]))
zH= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[99]))
zI= *_i64(a,uint32(b8<<(uint(k)%32)&v)+uint32(_consts[99]))
zJ= *_i64(a,uint32(int32(uint32(b1)>>(uint(ad)%32))&v)+uint32(_consts[100]))
zK= *_i64(a,uint32(int32(uint32(b2)>>(uint(ae)%32))&v)+uint32(_consts[101]))
zL= *_i64(a,uint32(int32(uint32(b3)>>(uint(af)%32))&v)+uint32(_consts[102]))
zM= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[96]))
hL=zF^(zG^(zH^(zI^(zJ^(zK^(zL^zM))))))
zN= *_i64(a,uint32(m0<<(uint(k)%32))+uint32(_consts[97]))
zO= *_i64(a,uint32(m1<<(uint(k)%32))+uint32(_consts[98]))
zP= *_i64(a,uint32(m2<<(uint(k)%32))+uint32(_consts[103]))
zQ= *_i64(a,uint32(m3<<(uint(k)%32))+uint32(_consts[99]))
zR= *_i64(a,uint32(m4<<(uint(k)%32))+uint32(_consts[100]))
zS= *_i64(a,uint32(m5<<(uint(k)%32))+uint32(_consts[101]))
zT= *_i64(a,uint32(m6<<(uint(k)%32))+uint32(_consts[96]))
zU= *_i64(a,uint32(m7<<(uint(k)%32))+uint32(_consts[102]))
hM=hL^(zN^(zO^(zP^(zQ^(zR^(zS^(zT^zU)))))))
*_i64(a,uint32(f)+32)=hM
zV= *_i64(a,uint32(int32(uint32(b5)>>(uint(ad)%32))&v)+uint32(_consts[100]))
zW= *_i64(a,uint32(int32(uint32(b6)>>(uint(ae)%32))&v)+uint32(_consts[101]))
zX= *_i64(a,uint32(int32(uint32(b7)>>(uint(af)%32))&v)+uint32(_consts[102]))
zY= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[96]))
zZ= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[97]))
z0= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[98]))
z1= *_i64(a,uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[99]))
z2= *_i64(a,uint32(cv)+uint32(_consts[99]))
z3= *_i64(a,uint32(b4<<(uint(k)%32)&v)+uint32(_consts[99]))
hN=zV^(zW^(zX^(zY^(zZ^(z0^(z1^(z2^z3)))))))
z4= *_i64(a,uint32(mS<<(uint(k)%32))+uint32(_consts[100]))
z5= *_i64(a,uint32(mT<<(uint(k)%32))+uint32(_consts[101]))
z6= *_i64(a,uint32(mU<<(uint(k)%32))+uint32(_consts[102]))
z7= *_i64(a,uint32(mV<<(uint(k)%32))+uint32(_consts[96]))
z8= *_i64(a,uint32(mW<<(uint(k)%32))+uint32(_consts[97]))
z9= *_i64(a,uint32(mX<<(uint(k)%32))+uint32(_consts[98]))
Aa= *_i64(a,uint32(mY<<(uint(k)%32))+uint32(_consts[99]))
Ab= *_i64(a,uint32(mZ<<(uint(k)%32))+uint32(_consts[103]))
hO=hN^(z4^(z5^(z6^(z7^(z8^(z9^(Aa^Ab)))))))
*_i64(a,uint32(f))=hO
dM=cv+8
if dM!=16464{a8=hN
a9=hD
ba=hB
bb=hz
bc=hL
bd=hJ
be=hH
bf=hF
cv=dM
goto ah
}
if dK!=0{goto ai
}
Ac= *_i64(a,uint32(A))
Ad= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=Ac^Ad^hO
Ae= *_i64(a,uint32(A)+8)
Af= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=Ae^Af^hE
Ag= *_i64(a,uint32(A)+16)
Ah= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=Ag^Ah^hC
Ai= *_i64(a,uint32(A)+24)
Aj= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l0)+24)=Ai^Aj^hA
Ak= *_i64(a,uint32(A)+32)
Al= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+32)=Ak^Al^hM
Am= *_i64(a,uint32(A)+40)
An= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=Am^An^hK
Ao= *_i64(a,uint32(A)+48)
Ap= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=Ao^Ap^hI
Aq= *_i64(a,uint32(A)+56)
Ar= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l0)+56)=Aq^Ar^hG
aj:dT=dL-1
if dT!=0{A=A- -64
dL=dT
goto ae
}
dV=I+cu
cy=0
cz=J-ct
goto aa
ac:base.MemoryCopy(m,dJ+bS,I,cu)
goto ad
af:g3= *_i64(a,uint32(A)+56)
*_i64(a,uint32(f)+56)=g3
g4= *_i64(a,uint32(A)+48)
*_i64(a,uint32(f)+48)=g4
g5= *_i64(a,uint32(A)+40)
*_i64(a,uint32(f)+40)=g5
g6= *_i64(a,uint32(A)+32)
*_i64(a,uint32(f)+32)=g6
g7= *_i64(a,uint32(A)+24)
*_i64(a,uint32(f)+24)=g7
g8= *_i64(a,uint32(A)+16)
*_i64(a,uint32(f)+16)=g8
g9= *_i64(a,uint32(A)+8)
*_i64(a,uint32(f)+8)=g9
ha= *_i64(a,uint32(l0))
xY= *_i64(a,uint32(A))
*_i64(a,uint32(f))=ha^xY
hb= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(f)+8)=hb^g9
hc= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(f)+16)=hc^g8
hd= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(f)+24)=hd^g7
he= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(f)+32)=he^g6
hf= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(f)+40)=hf^g5
hg= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(f)+48)=hg^g4
hh= *_i64(a,uint32(l0)+56)
hq=ha
hr=hb
hs=hc
ht=hd
hu=he
hv=hf
hw=hg
hx=hh
hy=hh^g3
goto ag
ai:bp= -64
ak:dN=l0+bp
cw= -64
dO=dN-cw
nU=int32(*_u8(a,uint32(dO)))
dP=A+bp
nV=int32(*_u8(a,uint32(dP-cw)))
dQ=f+bp
nW=int32(*_u8(a,uint32(dQ-cw)))
nX=nU^(nV^nW)
*_u8(a,uint32(dO))=uint8(nX)
cx=65
dR=dN+cx
nY=int32(*_u8(a,uint32(dR)))
nZ=int32(*_u8(a,uint32(dP+cx)))
n0=int32(*_u8(a,uint32(dQ+cx)))
n1=nY^(nZ^n0)
*_u8(a,uint32(dR))=uint8(n1)
dS=bp+2
if dS!=0{bp=dS
goto ak
}
goto aj
Y:base.MemoryCopy(m,dJ+bS,I,dU)
goto Z
}
func Fn23096(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ab,ac,ad,G,ae,H,af,h,I,ag,J,ah,K,d,j,L int32
var k,l,n,N,ai,aj,O,i,o,P,ak,al,am,f,p,Q int32
var q,r,s,R,t,u,an,v,w,x,ao,c,S,T,ap,y int32
var aq,ar,U,V,z,as,at,au,av,aw,ax,b,ay,W,X,az int32
var Y,A,e,B,Z,C,aA,D,aB,E,aC,g,aD,F,aE,aF int32
var aG,aa,aH,aI int32
_,_,_=aq,ay,aE
ab=m.G0
ac=m.G4
if ab-ac<65536{goto o
}
ad=m.G0
m.G0=ad-32
if l3<l0{goto d
}
G= *(*int32)(unsafe.Add(a,_consts[104]))
if G!=0{goto p
}
q:H=0
af=m.G0
h=af-32
m.G0=h
I=12
if l2==H{f=I
goto b
}
ag=int32(*_u8(a,uint32(l2)))
if ag==0{f=I
goto b
}
J= *_i32(a,uint32(l1)+20)
if J<=0{goto e
}
ah= *_i32(a,uint32(l1)+16)
K=J-1
d=K
j=ah+K<<4
r:L= *_i32(a,uint32(j))
if L==0{goto g
}
k=L
l=l2
s:n=int32(*_u8(a,uint32(k)))
N=int32(*_u8(a,uint32(l)))
if n==N{goto t
}
ai=int32(*_u8(a,uint32(n)+uint32(_consts[105])))
aj=int32(*_u8(a,uint32(N)+uint32(_consts[105])))
if ai!=aj{goto g
}
u:O=1
k=k+O
l=l+O
goto s
o:base.Wasm_trap_unreachable()
for{}
v:aI=m.G0
m.G0=aI+32
return 0
d:goto v
p:m.T0[G].(func(*base.Module))(m)
a=m.M
ae=m.ExcPending
if ae==0{goto q
}
a:return 0
h:aG= *_i32(a,uint32(l1)+188)
if aG==0{goto w
}
x:m.G0=h+32
aa= *(*int32)(unsafe.Add(a,_consts[106]))
if aa==0{goto d
}
m.T0[aa].(func(*base.Module))(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto d
f:aE=Fn22912(m,l1,F)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto h
b:p=0
*_i32(a,uint32(l1)+456)=p
Q= *_i32(a,uint32(l1)+20)
if Q<=p{goto y
}
q=H
r=p
s=0
R=Q
t=4
z:if f==12{goto i
}
if s==f{goto i
}
Y=q
A=r
e=0
B=R
A:Z=s+1
if Z<B{goto B
}
C:if e!=0{goto j
}
if A==0{goto j
}
C=5
*_i32(a,uint32(l1)+64)=C
Fn22921(m,l1,C)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
g=C
k:if g!=0{F=g
goto f
}
aD=int32(*_u8(a,uint32(l1)+87))
if aD==0{goto h
}
F=g
goto f
e: *_i32(a,uint32(h)+16)=l2
Fn22926(m,l1,1,8626748,h+16)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
F=1
goto f
g:if d!=0{goto l
}
i=0
D:o=int32(*_u8(a,uint32(i)+uint32(_consts[107])))
P=int32(*_u8(a,uint32(l2+i)))
if o==P{goto E
}
ak=int32(*_u8(a,uint32(o)+uint32(_consts[105])))
al=int32(*_u8(a,uint32(P)+uint32(_consts[105])))
if ak!=al{goto l
}
F:i=i+1
goto D
t:if n!=0{goto u
}
if d<0{goto e
}
f=d
goto b
l:if 0<d{d=d-1
j=j-16
goto r
}
goto e
E:if o!=0{goto F
}
f=0
goto b
G: *_i32(a,uint32(l1)+68)= -1
g=D
goto k
m:Fn22921(m,l1,E)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
g=E
goto k
n:D=0
aB= *_i32(a,uint32(l1)+292)
if aB==D{goto G
}
E=D
goto m
y: *_i32(a,uint32(l1)+64)=0
goto n
i:u=0
an= *_i32(a,uint32(l1)+16)
v= *_i32(a,uint32(an+t))
if v==u{b=u
goto c
}
w= *_i32(a,uint32(v)+4)
x= *_i32(a,uint32(v))
*_i32(a,uint32(w)+4)=x
ao=int32(*_u8(a,uint32(w)+20))
if ao!=0{b=6
goto c
}
c= *_i32(a,uint32(w))
S= *_i32(a,uint32(c)+232)
if S==0{goto H
}
V=S
I:z=0
as= *_i32(a,uint32(c)+196)
at=int32(*_u8(a,uint32(c)+11))
au= *_i32(a,uint32(c)+168)
av= *_i32(a,uint32(c)+224)
aw=Fn23097(m,V,x,z,z,as,at,au,av,q,z)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
b=aw
c:ay=base.B2i32(b==5)
if b==5{goto J
}
W=r
K:if b==5{goto L
}
X=b
M:az= *_i32(a,uint32(l1)+20)
Y=u
A=W
e=X
B=az
goto A
H:T=0
ap=int32(*_u8(a,uint32(c)+5))
if ap!=5{b=T
goto c
}
y=0
aq=Fn22904(m,x,8459527,y,y,y)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
U= *_i32(a,uint32(c)+232)
if U==0{b=T
goto c
}
V=U
goto I
J:W=1
goto K
L:X=0
goto M
B:if e==0{q=Y
r=A
s=Z
R=B
t=t+16
goto z
}
goto C
j: *_i32(a,uint32(l1)+64)=e
if e!=0{E=e
goto m
}
goto n
w: *_i32(a,uint32(l1)+296)=0
goto x
}
func Fn23574(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,ad,i,f,F,G,H,I,n,o,j,b,ae,J,af,p int32
var q,r,K,ag,ah,ai,L,aj,ak,N,O,P,g,al,Q,s int32
var R,am,t,u,S,c,d,v,w,T,U,x,an,y,ao,z int32
var A,B,V,ap,aq,W,X,Y,k,C,ar,D,as,l,at,au int32
var av,aw,e,Z,aa,ab,E,ac int32
_=ar
h=l2
ad=m.G0
i=ad-16
m.G0=i
f= *_i32(a,uint32(l1)+56)
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F)+16)
H= *_i32(a,uint32(G)+28)
I= *_i32(a,uint32(H)+48)
if I!=0{goto k
}
g=f
l:if g==0{goto g
}
al=int32(*_u8(a,uint32(F)+34))
if al&4!=0{goto d
}
if f==0{goto d
}
Q= *_i32(a,uint32(f)+20)
if Q!=0{goto m
}
n:if g==f{goto g
}
t=g
o:u= *_i32(a,uint32(t)+32)
if u!=0{goto p
}
q: *_i32(a,uint32(t)+32)=0
d:if h==129{goto r
}
S=9292918
s:c=g
d=0
t:v=int32(*_u8(a,uint32(c)+8))
if h!=v{goto b
}
if l3==0{goto e
}
w= *_i32(a,uint32(c)+16)
if w==0{goto e
}
T= *_i32(a,uint32(l3))
if T<=0{goto b
}
U= *_i32(a,uint32(w))
if U<=0{goto b
}
x=0
u:an= *_i32(a,uint32(l3+x<<4)+12)
y=0
v:ao= *_i32(a,uint32(w+4+y<<2))
z=ao
A=an
w:B=int32(*_u8(a,uint32(z)))
V=int32(*_u8(a,uint32(A)))
if B==V{goto x
}
ap=int32(*_u8(a,uint32(B)+uint32(_consts[105])))
aq=int32(*_u8(a,uint32(V)+uint32(_consts[105])))
if ap!=aq{goto y
}
z:W=1
z=z+W
A=A+W
goto w
k:n= *_i32(a,uint32(l1)+60)
o=I
j=f
A:b= *_i32(a,uint32(o)+8)
ae= *_i32(a,uint32(b)+24)
if ae!=n{goto c
}
J= *_i32(a,uint32(b)+4)
if J==0{goto c
}
af= *_i32(a,uint32(l1))
p=J
q=af
B:r=int32(*_u8(a,uint32(p)))
K=int32(*_u8(a,uint32(q)))
if r==K{goto C
}
ah=int32(*_u8(a,uint32(r)+uint32(_consts[105])))
ai=int32(*_u8(a,uint32(K)+uint32(_consts[105])))
if ah!=ai{goto c
}
D:L=1
p=p+L
q=q+L
goto B
E:g=N
goto l
h:P= *_i32(a,uint32(o))
if P!=0{o=P
j=O
goto A
}
goto E
f: *_i32(a,uint32(b)+32)=j
N=b
O=b
goto h
c:aj=int32(*_u8(a,uint32(b)+8))
if aj!=151{goto F
}
*_i32(a,uint32(b)+24)=n
ak= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+4)=ak
goto f
C:if r!=0{goto D
}
if n!=H{goto f
}
ag=int32(*_u8(a,uint32(b)+10))
if ag!=0{goto f
}
goto c
F:N=j
O=j
goto h
i:if l4!=0{goto G
}
H:m.G0=i+16
if E!=0{goto I
}
ac=0
J:return ac
g:aa=0
ab=aa
E=aa
goto i
m:s=0
K:R=s+16
am= *_i32(a,uint32(s+(G+12)))
if am!=Q{s=R
goto K
}
if R==32{goto d
}
goto n
p:if u!=f{t=u
goto o
}
goto q
r:S=9291830
goto s
L:ab=g
E=e
goto i
a:Z= *_i32(a,uint32(c)+32)
if Z!=0{c=Z
d=e
goto t
}
goto L
e:aw=int32(*_u8(a,uint32(c)+9))
e=d|aw
goto a
b:if v==151{goto M
}
at=int32(*_u8(a,uint32(c)+10))
if at==0{e=d
goto a
}
if h!=130{e=d
goto a
}
if v!=128{e=d
goto a
}
au= *_i32(a,uint32(l0)+120)
if au!=0{e=d
goto a
}
av=int32(*_u8(a,uint32(c)+9))
e=d|av
goto a
N:Y=x+1
if Y!=T{x=Y
goto u
}
goto b
y:X=y+1
if X!=U{y=X
goto v
}
goto N
x:if B!=0{goto z
}
goto e
M: *_u8(a,uint32(c)+8)=uint8(h)
k=1
C=int32(*_u8(a,uint32(l1)+43))
ar=base.B2i32(C!=k)
if C!=k{goto O
}
D=k
P:if C!=k{l=D
goto j
}
if h==128{l=D
goto j
}
*_i32(a,uint32(i))=S
Fn22913(m,l0,8592725,i)
a=m.M
as=m.ExcPending
if as!=0{goto Q
}
l=1
j: *_u8(a,uint32(c)+9)=uint8(l)
e=l|d
goto a
O:D=2
goto P
Q:return 0
G: *_i32(a,uint32(l4))=E
goto H
I:ac=ab
goto J
}
func Fn23579(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var V,j,W,t,X,Y,Z,aa,h,E,ab,k,c,u,i,ac int32
var ad,ae,af,ag,ah,ai,F,G,l,aj,v,H,I,ak,w,x int32
var al,J,d,K,y,n,e,L,N,am,o,p,q,an,ao,ap int32
var z,A,O,P,B,Q,R,aq,S,T,U,r,ar,as,s,f int32
var g,C,at,au,av,aw,b,D,ax int32
_,_=Y,au
V=m.G0
j=V-16
m.G0=j
if 0<=l3{goto g
}
h:t= *_i32(a,uint32(l0)+108)
X= *_i32(a,uint32(l0)+112)
if X<=t{goto i
}
*_i32(a,uint32(l0)+108)=t+1
aa= *_i32(a,uint32(l0)+104)
h=aa+t*20
E=0
*_i32(a,uint32(h)+16)=E
*_i32(a,uint32(h)+12)=E
*_i32(a,uint32(h)+8)=l4
*_i32(a,uint32(h)+4)=l2
*_i32(a,uint32(h))=137
a:m.G0=j+16
return
j:ab=int32(*_u8(a,uint32(l1)+43))
if ab==1{f=l3
g=178
goto b
}
k= *_i32(a,uint32(l1)+4)
c=k+l3*12
u=int32(*_u16(a,uint32(c)+10))
if u&32!=0{goto k
}
F= *_i32(a,uint32(l1)+28)
if F&128!=0{goto l
}
d=base.I32_extend16_s(l3)
if d<0{s=d
goto d
}
if F&32==0{s=d
goto d
}
if l3&65535==0{goto m
}
K=3
y=l3&K
n=0
if uint32(K)<=uint32(d-1){goto n
}
O=n
P=n
o:B=P*12+k+10
Q=O
R=y
p:aq=int32(*_u16(a,uint32(B)))
S=1
T=int32(uint32(aq^-1)>>5)&S+Q
U=R-S
if U!=0{B=B+12
Q=T
R=U
goto p
}
r=T
e:ar=int32(*_u8(a,uint32(k+d*12)+10))
if ar&32==0{goto q
}
as=int32(*_u16(a,uint32(l1)+36))
s=as+(l3-r)
d:f=base.I32_extend16_s(s)
g=96
b:C= *_i32(a,uint32(l0)+108)
at= *_i32(a,uint32(l0)+112)
if at<=C{goto r
}
*_i32(a,uint32(l0)+108)=C+1
aw= *_i32(a,uint32(l0)+104)
b=aw+C*20
D=0
*_i32(a,uint32(b)+16)=D
*_i32(a,uint32(b)+12)=l4
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b)+4)=l2
*_u16(a,uint32(b)+2)=uint16(D)
*_u8(a,uint32(b))=uint8(g)
*_u8(a,uint32(b)+1)=uint8(D)
f:Fn23617(m,l0,l1,l3,l4)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
goto a
g:W=int32(*_i16(a,uint32(l1)+32))
if l3!=W{goto j
}
goto h
i:Y=Fn23055(m,l0,137,l2,l4,0)
a=m.M
Z=m.ExcPending
if Z==0{goto a
}
c:return
k:i= *_i32(a,uint32(l0)+12)
if u&256!=0{goto s
}
ae=u|256
*_u16(a,uint32(c)+10)=uint16(ae)
af= *_i32(a,uint32(i)+56)
*_i32(a,uint32(i)+56)=l2+1
Fn23639(m,i,l1,c,l4)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
*_i32(a,uint32(i)+56)=af
ah=int32(*_u16(a,uint32(c)+10))
ai=ah&65279
*_u16(a,uint32(c)+10)=uint16(ai)
goto a
s:ac= *_i32(a,uint32(c))
*_i32(a,uint32(j))=ac
Fn22913(m,i,9590342,j)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
goto a
l:G=l1+8
t:l= *_i32(a,uint32(G))
aj=int32(*_u16(a,uint32(l)+55))
if aj&3!=2{G=l+20
goto t
}
v=96
H= -1
I=int32(*_u16(a,uint32(l)+52))
if I==0{f=H
g=v
goto b
}
ak= *_i32(a,uint32(l)+4)
w=ak
x=0
u:al=int32(*_i16(a,uint32(w)))
if al==base.I32_extend16_s(l3){goto v
}
J=x+1
if I!=J{w=w+2
x=J
goto u
}
f=H
g=v
goto b
v:f=x
g=v
goto b
m:r=0
goto e
n:e=k+46
L=n
N=n
w:am=int32(*_u16(a,uint32(e-36)))
o= -1
p=5
q=1
an=int32(*_u16(a,uint32(e-24)))
ao=int32(*_u16(a,uint32(e-12)))
ap=int32(*_u16(a,uint32(e)))
z=int32(uint32(am^o)>>(uint(p)%32))&q+L+int32(uint32(an^o)>>(uint(p)%32))&q+int32(uint32(ao^o)>>(uint(p)%32))&q+int32(uint32(ap^o)>>(uint(p)%32))&q
A=N+4
if d-y!=A{e=e+48
L=z
N=A
goto w
}
if y==0{r=z
goto e
}
O=z
P=A
goto o
q:s=r
goto d
r:au=Fn23055(m,l0,g,l2,f,l4)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
goto f
goto f
}
func Fn24142(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var A,aY,h,aZ,V,B,W,X,Y,d,C,Z,aa,ab,D,ac int32
var i,ad,p,ae,E,af,ag,F,q,ah,ai,aj,ak,al,am,a0 int32
var an,e,a1,r,j,ao,ap,aq,G,a2,ar,H,as,a3,a4,at int32
var a5,I,s,t,k,au,av,u,v,a6,c,J,a7,K,aw,a8 int32
var a9,ax,ba,w,b,ay,L,az,aA,aB,f,N,aC,aD,aE,O int32
var aF,l,aG,x,aH,P,aI,aJ,Q,y,aK,aL,aM,aN,aO,aP int32
var bb,aQ,g,bc,R,S,aR,n,aS,aT,T,aU,bd,aV,U,aW int32
var be,bf,aX,bg,o,z int32
A=0
aY=m.G0
h=aY-16
m.G0=h
if A<l3{goto j
}
k:m.G0=h+16
return
j:aZ= *_i32(a,uint32(l1)+8)
if aZ!=2{I=A
goto e
}
V=int32(*_i8(a,uint32(l2)))
B=V&255
if 0<=V{goto l
}
W=int32(*_i8(a,uint32(l2)+1))
X=W&255
if 0<=W{goto m
}
Y=int32(*_i8(a,uint32(l2)+2))
if 0<=Y{goto n
}
d=h+8
C=int32(*_i8(a,uint32(l2)))
if 0<=C{goto o
}
Z=255
aa=C&Z
ab=int32(*_i8(a,uint32(l2)+1))
D=ab&Z
if 0<=ab{goto p
}
ac=int32(*_i8(a,uint32(l2)+2))
i=(ac&127|aa<<14)&2080895
if 0<=ac{goto q
}
ad=int32(*_i8(a,uint32(l2)+3))
p=(D<<14|ad&127)&2080895
if 0<=ad{goto r
}
ae=int32(*_u8(a,uint32(l2)+4))
E=ae|i<<14
af=base.I32_extend8_s(ae)
if 0<=af{goto s
}
ag=int32(*_i8(a,uint32(l2)+5))
F=ag&255|p<<14
q=p|i<<7
if 0<=ag{goto t
}
ah=int32(*_i8(a,uint32(l2)+6))
ai=ah&255|E<<14
if 0<=ah{goto u
}
ak=int32(*_i8(a,uint32(l2)+7))
al=ak&255|F<<14
am=ai&2080895
if 0<=ak{goto v
}
a0=int32(*_u8(a,uint32(l2)+8))
an=15
*_i64(a,uint32(d))=base.I64_extend_i32_u(al<<8&532709120|(a0|am<<(uint(an)%32)))|base.I64_extend_i32_u(int32(uint32(af)>>3)&an|q<<4)<<32
e=9
a:a1= *_i32(a,uint32(h)+8)
r=a1&2147483647
j=e
c:ao= *_i32(a,uint32(l1)+4)
ap= *_i32(a,uint32(ao))
if ap<=0{goto f
}
aq=ap
G=ao+4
w:a2= *_i32(a,uint32(G))
if r!=a2{goto x
}
H=1
*_i32(a,uint32(l1)+8)=H
as= *_i32(a,uint32(l1))
a3= *_i32(a,uint32(as))
a4= *_i32(a,uint32(as)+4)
*_u8(a,uint32(a3+a4))=uint8(H)
at= *_i32(a,uint32(l1))
a5= *_i32(a,uint32(at)+4)
*_i32(a,uint32(at)+4)=a5+H
I=j
e:s=I
t=A
y:if l3<=s{goto z
}
k=s
A:au=int32(*_u8(a,uint32(k+l2)))
av=base.B2i32(au==1)
if au==1{c=k
J=av
goto g
}
u=k
B:v=u+1
a6=int32(*_i8(a,uint32(l2+u)))
if 0<=a6{goto C
}
if u<k+8{u=v
goto B
}
C:if v<l3{k=v
goto A
}
c=v
J=av
g:a7= *_i32(a,uint32(l1)+8)
if a7!=0{goto D
}
E:if J==0{goto F
}
w=c+1
if l3<=w{goto G
}
b=l2+w
ay=int32(*_i8(a,uint32(b)))
L=ay&255
if 0<=ay{goto H
}
az=int32(*_i8(a,uint32(b)+1))
aA=az&255
if 0<=az{goto I
}
aB=int32(*_i8(a,uint32(b)+2))
if 0<=aB{goto J
}
f=h+8
N=int32(*_i8(a,uint32(b)))
if 0<=N{goto K
}
aC=255
aD=N&aC
aE=int32(*_i8(a,uint32(b)+1))
O=aE&aC
if 0<=aE{goto L
}
aF=int32(*_i8(a,uint32(b)+2))
l=(aF&127|aD<<14)&2080895
if 0<=aF{goto M
}
aG=int32(*_i8(a,uint32(b)+3))
x=(O<<14|aG&127)&2080895
if 0<=aG{goto N
}
aH=int32(*_u8(a,uint32(b)+4))
P=aH|l<<14
aI=base.I32_extend8_s(aH)
if 0<=aI{goto O
}
aJ=int32(*_i8(a,uint32(b)+5))
Q=aJ&255|x<<14
y=x|l<<7
if 0<=aJ{goto P
}
aK=int32(*_i8(a,uint32(b)+6))
aL=aK&255|P<<14
if 0<=aK{goto Q
}
aN=int32(*_i8(a,uint32(b)+7))
aO=aN&255|Q<<14
aP=aL&2080895
if 0<=aN{goto R
}
bb=int32(*_u8(a,uint32(b)+8))
aQ=15
*_i64(a,uint32(f))=base.I64_extend_i32_u(aO<<8&532709120|(bb|aP<<(uint(aQ)%32)))|base.I64_extend_i32_u(int32(uint32(aI)>>3)&aQ|y<<4)<<32
g=9
b:bc= *_i32(a,uint32(h)+8)
R=g
S=bc&2147483647
h:aR=S
n=R+w
S:aS= *_i32(a,uint32(l1)+4)
aT= *_i32(a,uint32(aS))
if aT<=0{goto i
}
T=aS+4
aU=aT
T:bd= *_i32(a,uint32(T))
if aR!=bd{goto U
}
*_i32(a,uint32(l1)+8)=1
U=n-c
if U!=0{goto V
}
W:aX= *_i32(a,uint32(l1))
bg= *_i32(a,uint32(aX)+4)
*_i32(a,uint32(aX)+4)=bg+U
o=n
z=n
d:if o<l3{s=o
t=z
goto y
}
goto k
l:r=B
j=1
goto c
m:r=B<<7&16256|X
j=2
goto c
n:r=X<<7&16256|B<<14&2080768|Y
j=3
goto c
o: *_i64(a,uint32(d))=base.I64_extend_i32_u(C)&255
e=1
goto a
p: *_i64(a,uint32(d))=base.I64_extend_i32_u(aa<<7&16256|D)
e=2
goto a
q: *_i64(a,uint32(d))=base.I64_extend_i32_u(i|D<<7&16256)
e=3
goto a
r: *_i64(a,uint32(d))=base.I64_extend_i32_u(p|i<<7)
e=4
goto a
s: *_i64(a,uint32(d))=base.I64_extend_i32_u(E|p<<7)|base.I64_extend_i32_u(int32(uint32(i)>>18))<<32
e=5
goto a
t: *_i64(a,uint32(d))=base.I64_extend_i32_u(F|E<<7&266354560)|base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
e=6
goto a
u:aj=7
*_i64(a,uint32(d))=base.I64_extend_i32_u(ai&-266354561|F<<(uint(aj)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(q)>>11))<<32
e=aj
goto a
v: *_i64(a,uint32(d))=base.I64_extend_i32_u(al&-266354561|am<<7)|base.I64_extend_i32_u(int32(uint32(q)>>4))<<32
e=8
goto a
f: *_i32(a,uint32(l1)+8)=0
I=j
goto e
x:ar=aq-1
if ar!=0{aq=ar
G=G+4
goto w
}
goto f
z:c=s
J=0
goto g
D:K=c-t
if K!=0{goto X
}
Y:ax= *_i32(a,uint32(l1))
ba= *_i32(a,uint32(ax)+4)
*_i32(a,uint32(ax)+4)=ba+K
goto E
X:aw= *_i32(a,uint32(l1))
a8= *_i32(a,uint32(aw))
a9= *_i32(a,uint32(aw)+4)
base.MemoryCopy(m,a8+a9,l2+t,K)
goto Y
F:o=c
z=t
goto d
G: *_i32(a,uint32(l1)+8)=2
o=w
z=c
goto d
H:aR=L
n=c+2
goto S
I:R=2
S=L<<7&16256|aA
goto h
J:R=3
S=aA<<7&16256|L<<14&2080768|aB
goto h
K: *_i64(a,uint32(f))=base.I64_extend_i32_u(N)&255
g=1
goto b
L: *_i64(a,uint32(f))=base.I64_extend_i32_u(aD<<7&16256|O)
g=2
goto b
M: *_i64(a,uint32(f))=base.I64_extend_i32_u(l|O<<7&16256)
g=3
goto b
N: *_i64(a,uint32(f))=base.I64_extend_i32_u(x|l<<7)
g=4
goto b
O: *_i64(a,uint32(f))=base.I64_extend_i32_u(P|x<<7)|base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
g=5
goto b
P: *_i64(a,uint32(f))=base.I64_extend_i32_u(Q|P<<7&266354560)|base.I64_extend_i32_u(int32(uint32(y)>>18))<<32
g=6
goto b
Q:aM=7
*_i64(a,uint32(f))=base.I64_extend_i32_u(aL&-266354561|Q<<(uint(aM)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(y)>>11))<<32
g=aM
goto b
R: *_i64(a,uint32(f))=base.I64_extend_i32_u(aO&-266354561|aP<<7)|base.I64_extend_i32_u(int32(uint32(y)>>4))<<32
g=8
goto b
i: *_i32(a,uint32(l1)+8)=0
o=n
z=c
goto d
U:aV=aU-1
if aV!=0{T=T+4
aU=aV
goto T
}
goto i
V:aW= *_i32(a,uint32(l1))
be= *_i32(a,uint32(aW))
bf= *_i32(a,uint32(aW)+4)
base.MemoryCopy(m,be+bf,c+l2,U)
goto W
}
func Fn24176(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var J,av,h,aw,K,L,N,q,O,ax,i,ay,az,aA,r,P int64
var Q,aB,R,s,aC,g,aD,aE,S,T,U,t,V,aF,j,aG int64
var aH,aI,u,W,X,aJ,Y,v,aK int64
var Z,aL,e,aa,w,x,ab,c,ac,aM,aN,aO,k,y,aP,aQ int32
var ad,ae,z,l,A,af,B,ag,ah,ai,aj,f,aR,ak,C,al int32
var D,n,E,aS,o,aT,am,b,an,ao,aU,aV,ap,aq,F,p int32
var G,ar,as,H,at,au,d,I int32
J=0
Z=0
aL=m.G0
e=aL-16
m.G0=e
aa=1
w= *_i32(a,uint32(l0)+12)
if l1&aa==Z{goto h
}
if w!=0{ab=w
goto i
}
x=aa
j: *_i32(a,uint32(l0)+12)=x
ab=x
i:if l3<32768{goto k
}
c=32768
l:ac= *_i32(a,uint32(l0)+24)
aM= *_i32(a,uint32(l0)+28)
aN= *_i32(a,uint32(aM)+68)
switch aN{case 0:goto m
default:k=Z
h=J
case 2:goto n
}
b:y=Fn24179(m,ac,0,l2,c,e+12)
a=m.M
aP=m.ExcPending
if aP!=0{goto c
}
aQ= *_i32(a,uint32(e)+12)
if y|aQ==0{goto o
}
if y!=0{I=y
goto d
}
p:g=0
q:aj= *_i32(a,uint32(l0)+28)
aD=int64(*_i32(a,uint32(aj)+28))
if aD<=g{goto r
}
f=0
aR= *_i32(a,uint32(aj)+32)
ak=base.I32_wrap_i64(g)
C= *_i32(a,uint32(aR+ak<<2))
if C<=f{d=f
goto a
}
al=0
D=al
n=al
s:if c<=n{d=f
goto a
}
E=n+1
aS=int32(*_u8(a,uint32(l2+n)))
if uint32(aS)<192{goto t
}
if c<=E{d=f
goto a
}
o=E
u:aT=int32(*_i8(a,uint32(l2+o)))
if-65<aT{goto v
}
am=o+1
if c!=am{o=am
goto u
}
if D+1!=C{d=f
goto a
}
b=c
e:an=D+1
if an!=C{D=an
n=b
goto s
}
if b==0{d=f
goto a
}
ao=Fn24179(m,ac,ak+1,l2,b,e+12)
a=m.M
aU=m.ExcPending
if aU!=0{goto c
}
aV= *_i32(a,uint32(e)+12)
if aV!=0{d=ao
goto a
}
aE= *_i64(a,uint32(l0))
S=aE*9+h
T=3
U=S+base.I64_extend_i32_s(k)+S<<(uint(T)%64)
t=g+U+U<<(uint(T)%64)+49
if b<=0{v=t
goto f
}
ap=b&3
aq=0
if 4<=uint32(b){goto w
}
ar=aq
W=t
x:as=ap
H=l2+ar
X=W
y:aJ=int64(*_i8(a,uint32(H)))
Y=aJ+X*9
at=1
au=as-at
if au!=0{as=au
H=H+at
X=Y
goto y
}
v=Y
f:aK= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=aK^v
d=ao
a:if d==0{g=g+1
goto q
}
I=d
d:m.G0=e+16
return I
h:x=w+1
goto j
k:c=l3
goto l
n:aO= *_i32(a,uint32(l0)+8)
k=aO
h=J
goto b
m:av=int64(*_i32(a,uint32(l0)+8))
k=ab-1
h=av
goto b
c:return 0
o:aw= *_i64(a,uint32(l0))
K=aw*9+h
L=3
N=K+base.I64_extend_i32_s(k)+K<<(uint(L)%64)
q=N+N<<(uint(L)%64)+48
if l3<=0{s=q
goto g
}
ad=c&3
ae=0
if 4<=l3{goto z
}
af=ae
P=q
A:B=af+l2
ag=ad
Q=P
B:aB=int64(*_i8(a,uint32(B)))
R=aB+Q*9
ah=1
ai=ag-ah
if ai!=0{B=B+ah
ag=ai
Q=R
goto B
}
s=R
g:aC= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=aC^s
goto p
z:z=ae
O=q
C:l=z+l2
ax=int64(*_i8(a,uint32(l)))
i=9
ay=int64(*_i8(a,uint32(l+1)))
az=int64(*_i8(a,uint32(l+2)))
aA=int64(*_i8(a,uint32(l+3)))
r=(((ax+O*i)*i+ay)*i+az)*i+aA
A=z+4
if c&65532!=A{z=A
O=r
goto C
}
if ad==0{s=r
goto g
}
af=A
P=r
goto A
r:I=0
goto d
t:b=E
goto e
v:b=o
goto e
w:F=aq
V=t
D:p=l2+F
aF=int64(*_i8(a,uint32(p)))
j=9
aG=int64(*_i8(a,uint32(p+1)))
aH=int64(*_i8(a,uint32(p+2)))
aI=int64(*_i8(a,uint32(p+3)))
u=(((aF+V*j)*j+aG)*j+aH)*j+aI
G=F+4
if b&2147483644!=G{F=G
V=u
goto D
}
if ap==0{v=u
goto f
}
ar=G
W=u
goto x
}
func Fn25760(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var Z,b,C,D,aa,f,ab,E,c,o,F,p,G,H,n,ac int32
var ad,q,ae,af,ag,r,s,I,t,ah,ai,J,K,g,u,v int32
var aj,ak,w,h,al,am,L,an,x,ao,d,ap,N,aq,y,O int32
var ar,as,at,z,au,av,P,Q,aw,ax,ay,R,az,aA,S,aB int32
var aC,aD,aE,aF,aG,aH,A,aI,aJ,aK,aL,aM,aN,aO,aP,aQ int32
var i,aR,B,T,U,aS,aT,V,aU,aV,aW,aX,aY,aZ,a0,a1 int32
var e,a2,W,a3,X,a4,j int32
var Y,a5,a6,a7,k,l int64
_=ab
Z=m.G0
b=Z-16
m.G0=b
if l0==0{goto g
}
if l3==1{goto h
}
C=17
i:if l3==2{goto j
}
D=C
k:aa=m.G0
f=aa-16
m.G0=f
*_i64(a,uint32(f)+8)=0
Y=1000000000
ab=Fn37745(m,0,Y,f+8)
a=m.M
a5= *_i64(a,uint32(f)+8)
a6=base.I64_div_u_s(a5,Y)
m.G0=f+16
l:E= *_i32(a,uint32(l0))
c= *_i32(a,uint32(E)+76)
o=0
*_i32(a,uint32(b)+12)=o
F=base.B2i32(l3!=2)
if F==o{goto m
}
H=o
n: *_i32(a,uint32(b)+4)=0
n=H+(l2+13)
ac= *_i32(a,uint32(l0)+236)
switch ac{case 0:goto o
default:case 2:goto d
}
p:aH= *_i32(a,uint32(l0)+244)
A=Fn25753(m,l0,24646228,aH,b+4,b+12,9)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
switch A+38{case 0:goto q
case 1:goto e
default:}
if A!=0{goto r
}
*_i32(a,uint32(l0)+236)=0
i= *_i32(a,uint32(b)+4)
aR=int32(*_u8(a,uint32(i)))
if aR==101{goto s
}
l=0
*_i64(a,uint32(l4)+32)=l
*_i64(a,uint32(l4)+24)=l
*_i64(a,uint32(l4)+16)=l
*_i64(a,uint32(l4)+8)=l
*_i64(a,uint32(l4))=l
V=5
aU= *_i32(a,uint32(b)+12)
aV=Fn25756(m,l4,i+V,aU-V)
a=m.M
aW= *_i32(a,uint32(c)+12)
m.T0[aW].(func(*base.Module,int32,int32))(m,i,c)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if 0<=aV{goto f
}
aY=Fn25714(m,c,-31,8524310)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
e=aY
b:if e!= -37{j=e
goto c
}
e:a2= *_i32(a,uint32(l0))
W= *_i32(a,uint32(a2)+76)
a3= *_i32(a,uint32(W)+96)
if a3==0{goto t
}
X=Fn25744(m,W,a6)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if X==0{goto l
}
j=X
c:m.G0=b+16
return j
g:j= -39
goto c
h:C=7
goto i
j:D=9
goto k
u:j=0
goto c
m:p= *_i32(a,uint32(l4))
G=8
H=p&12+p<<3&G+p<<2&G+4
goto n
f:goto u
d:aA= *_i32(a,uint32(l0)+240)
S=Fn25601(m,E,aA,n)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if S== -37{goto e
}
aC= *_i32(a,uint32(l0)+240)
aD= *_i32(a,uint32(c)+12)
m.T0[aD].(func(*base.Module,int32,int32))(m,aC,c)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(l0)+240)=0
if n!=S{goto v
}
*_i32(a,uint32(l0)+236)=3
goto p
o: *_i32(a,uint32(l0)+40)=0
ad= *_i32(a,uint32(c)+4)
q=m.T0[ad].(func(*base.Module,int32,int32)int32)(m,n,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l0)+240)=q
*_i32(a,uint32(b)+8)=q
if q==0{goto w
}
r=8
s=b+r
I=4
t=n-I
ah= *_i32(a,uint32(s))
*_i32(a,uint32(ah))=int32(uint32((t^base.I32_rotr(t,int32(16)))&-16711936)>>(uint(r)%32))^base.I32_rotr(t,r)
ai= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ai+I
J= *_i32(a,uint32(b)+8)
K=1
*_i32(a,uint32(b)+8)=J+K
*_u8(a,uint32(J))=uint8(D)
g= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+244)=g
*_i32(a,uint32(l0)+4)=g+K
u=8
v=b+u
aj= *_i32(a,uint32(v))
*_i32(a,uint32(aj))=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(u)%32))^base.I32_rotr(g,u)
ak= *_i32(a,uint32(v))
*_i32(a,uint32(v))=ak+4
w=8
h=b+w
al= *_i32(a,uint32(h))
*_i32(a,uint32(al))=int32(uint32((l2^base.I32_rotr(l2,int32(16)))&-16711936)>>(uint(w)%32))^base.I32_rotr(l2,w)
am= *_i32(a,uint32(h))
L=am+4
*_i32(a,uint32(h))=L
if l2!=0{goto x
}
y:if F==0{goto z
}
A: *_i32(a,uint32(l0)+236)=2
goto d
a:return 0
w:af=Fn25714(m,c,-6,8514094)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e=af
goto b
x:if l2!=0{goto B
}
C:an= *_i32(a,uint32(h))
*_i32(a,uint32(h))=an+l2
goto y
B:base.MemoryCopy(m,L,l1,l2)
goto C
z:x= *_i32(a,uint32(b)+8)
ao=m.G0
d=ao-16
m.G0=d
*_i32(a,uint32(d)+12)=x
if l4==0{goto D
}
ap= *_i32(a,uint32(l4))
Fn25718(m,d+12,ap&15)
a=m.M
N= *_i32(a,uint32(l4))
if N&1!=0{goto E
}
y=N
F:if y&2!=0{goto G
}
z=y
H:if z&4!=0{goto I
}
P=z
J:if P&8!=0{goto K
}
L:ay= *_i32(a,uint32(d)+12)
R=ay-x
M:m.G0=d+16
az= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=R+az
goto A
D:Fn20854(m,x,0)
a=m.M
R=4
goto M
E:a7= *_i64(a,uint32(l4)+8)
Fn25719(m,d+12,a7)
a=m.M
aq= *_i32(a,uint32(l4))
y=aq
goto F
G:O=d+12
ar= *_i32(a,uint32(l4)+16)
Fn25718(m,O,ar)
a=m.M
as= *_i32(a,uint32(l4)+20)
Fn25718(m,O,as)
a=m.M
at= *_i32(a,uint32(l4))
z=at
goto H
I:au= *_i32(a,uint32(l4)+24)
Fn25718(m,d+12,au)
a=m.M
av= *_i32(a,uint32(l4))
P=av
goto J
K:Q=d+12
aw= *_i32(a,uint32(l4)+28)
Fn25718(m,Q,aw)
a=m.M
ax= *_i32(a,uint32(l4)+32)
Fn25718(m,Q,ax)
a=m.M
goto L
v: *_i32(a,uint32(l0)+236)=0
aF=Fn25714(m,c,-7,9007974)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
e=aF
goto b
q:aJ= *_i32(a,uint32(b)+12)
if aJ!=0{goto N
}
O:aN=Fn25714(m,c,-31,8468799)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
e=aN
goto b
N:aK= *_i32(a,uint32(b)+4)
aL= *_i32(a,uint32(c)+12)
m.T0[aL].(func(*base.Module,int32,int32))(m,aK,c)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto O
r: *_i32(a,uint32(l0)+236)=0
aP=Fn25714(m,c,A,8964841)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
e=aP
goto b
P: *_i32(a,uint32(l0)+40)=U
a0=Fn25714(m,c,-31,8650140)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
e=a0
goto b
s:B= *_i32(a,uint32(i+5))
T=8
U=int32(uint32((B^base.I32_rotr(B,int32(16)))&-16711936)>>(uint(T)%32))^base.I32_rotr(B,T)
aS= *_i32(a,uint32(c)+12)
m.T0[aS].(func(*base.Module,int32,int32))(m,i,c)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if U!=0{goto P
}
k=0
*_i64(a,uint32(l4)+32)=k
*_i64(a,uint32(l4)+24)=k
*_i64(a,uint32(l4)+16)=k
*_i64(a,uint32(l4)+8)=k
*_i64(a,uint32(l4))=k
goto f
t:j= -37
goto c
}
func Fn25832(m*base.Module,l0 int32,l1 int32){a:=m.M
var Q,R,f,B,C,p,S,T,U,q,V,W,j,X,D,r int32
var Y,Z,aa,b,g,ab,ac,s,E,h,d,ad,F,G,H,I int32
var J,e,c,K,k,l,ae,L,n,N,o,t,af,i,u,v int32
var w,x,y,O,P,z,A,ag int32
var ah int64
if l0!=0{goto m
}
n:return
m:Q=int32(*_u8(a,uint32(l0)+220))
if Q&64==0{goto o
}
Fn25815(m,l0,8796368)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto n
o:Fn25858(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
f=int32(*_u8(a,uint32(l1)+25))
if f==3{goto p
}
j= *_i32(a,uint32(l0)+224)
if j&4096==0{b=j
g=f
goto b
}
if j&33554432==0{r=f
goto f
}
X=int32(*_u16(a,uint32(l0)+432))
if X==0{r=f
goto f
}
D=f|4
*_u8(a,uint32(l1)+25)=uint8(D)
r=D
f:Y=int32(*_u8(a,uint32(l1)+24))
if uint32(Y)<=7{goto q
}
r:aa=0
*_u16(a,uint32(l1)+22)=uint16(aa)
b=j
g=r
b:if b&128!=0{goto s
}
t:ac= *_i32(a,uint32(l0)+532)
*_i32(a,uint32(l1)+268)=ac
s=int32(*_u8(a,uint32(l1)+24))
if b&67109888==0{h=s
goto g
}
if s&255!=16{h=s
goto g
}
E=8
*_u8(a,uint32(l1)+24)=uint8(E)
h=E
g:if b&6291456!=0{goto u
}
d=g|int32(uint32(b)>>13)&2
v:if b&6307840!=0{goto w
}
x:if b&64==0{goto c
}
switch d-2{case 0,4:goto y
default:}
c:if b&512==0{goto h
}
G=8
if h&255!=G{goto h
}
H=3
if d==H{e=G
c=H
goto d
}
I=16
*_u8(a,uint32(l1)+24)=uint8(I)
e=I
c=d
d:if b&4==0{k=e
goto i
}
if 7<uint32(e&255){k=e
goto i
}
K=8
*_u8(a,uint32(l1)+24)=uint8(K)
k=K
i:if c==3{goto j
}
if c&2==0{goto j
}
l=3
z: *_u8(a,uint32(l1)+29)=uint8(l)
if b&262144!=0{goto A
}
n=c
B:if n&4!=0{goto C
}
o=l
D:if b&32768==0{i=o
goto e
}
switch n{case 0,2:goto E
default:i=o
}
e:if b&1048576==0{goto F
}
u=int32(*_u8(a,uint32(l0)+212))
if u!=0{goto G
}
v=k
H:w=int32(*_u8(a,uint32(l0)+213))
if w==0{goto I
}
*_u8(a,uint32(l1)+29)=uint8(w)
x=w
y=v
k:O=x*y
*_u8(a,uint32(l1)+30)=uint8(O)
P= *_i32(a,uint32(l1))
z=O&255
if 8<=uint32(z){goto J
}
A=int32(uint32(z*P+7)>>3)
K: *_i32(a,uint32(l0)+408)=A
*_i32(a,uint32(l1)+12)=A
return
a:return
p:B= *_i32(a,uint32(l1)+16)
if B==0{goto l
}
C= *_i32(a,uint32(l0)+420)
if C==0{goto l
}
base.MemoryCopy(m,B,C,int32(768))
l:p= *_i32(a,uint32(l0)+224)
if p&4096==0{b=p
g=3
goto b
}
S=8
*_u8(a,uint32(l1)+24)=uint8(S)
T=0
*_u16(a,uint32(l1)+22)=uint16(T)
U=int32(*_u16(a,uint32(l0)+432))
if U!=0{goto L
}
q=2
M: *_u8(a,uint32(l1)+25)=uint8(q)
V= *_i32(a,uint32(l0)+420)
if V!=0{b=p
g=q
goto b
}
Fn25806(m,l0,8966484)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
L:q=6
goto M
q:Z=8
*_u8(a,uint32(l1)+24)=uint8(Z)
goto r
s:ab=int32(*_u16(a,uint32(l0)+468))
*_u16(a,uint32(l1)+138)=uint16(ab)
ah= *_i64(a,uint32(l0)+460)
*_i64(a,uint32(l1)+130)=ah
goto t
u:d=g&253
goto v
w: *_u8(a,uint32(l1)+25)=uint8(d)
goto x
h:e=h
c=d
goto d
N:J=3
*_u8(a,uint32(l1)+25)=uint8(J)
e=F
c=J
goto d
y:ad= *_i32(a,uint32(l0)+664)
if ad==0{goto c
}
F=8
if h&255==F{goto N
}
goto c
j:l=1
goto z
A:ae=0
*_u16(a,uint32(l1)+22)=uint16(ae)
L=c&251
*_u8(a,uint32(l1)+25)=uint8(L)
n=L
goto B
C:N=l+1
*_u8(a,uint32(l1)+29)=uint8(N)
o=N
goto D
E:t=o+1
*_u8(a,uint32(l1)+29)=uint8(t)
if b&16777216==0{i=t
goto e
}
af=n|4
*_u8(a,uint32(l1)+25)=uint8(af)
i=t
goto e
F:x=i
y=k
goto k
G: *_u8(a,uint32(l1)+24)=uint8(u)
v=u
goto H
I:x=i
y=v
goto k
J:A=P*int32(uint32(z)>>3)
goto K
}
func Fn25918(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var X,b,h,Y,i,y,Z,aa,j,ab,k,ac,f,l,z,c int32
var g,r,d,n,ad,ae,af,ag,ah,A,o,B,ai,aj,ak,al int32
var s,am,C,D,an,E,ao,ap,aq,F,G,ar,H,as,at,au int32
var I,J,av,K,aw,ax,ay,L,N,az,O,aA,aB,aC,t,P int32
var u,p,e,v,aD,Q,R,aE,S,aF,aG,w,aH,aI,q,aJ int32
var T,U,aK,V,aL,aM,x,W,aN,aO,aP,aQ int32
X=m.G0
b=X-1136
m.G0=b
h=Fn25893(m,l0,l2,b+1040)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if h!=0{goto i
}
Fn25806(m,l0,8998151)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:Fn25806(m,l0,8841033)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
k:Fn25806(m,l0,8739447)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
i:i=l1+1
if 4<=uint32(i){goto k
}
y=h+(b+1040)
Z=0
*_u8(a,uint32(y+2))=uint8(Z)
aa=int32(base.Ui32(int32(16777472))>>(uint(i<<3)%32))
*_u8(a,uint32(y+1))=uint8(aa)
if l3!=0{goto l
}
j=9844351
m:ab=Fn37997(m,j)
a=m.M
if l4!=0{goto n
}
k=9844351
o:ac=Fn37997(m,k)
a=m.M
if l5!=0{goto p
}
f=9844351
q:l=Fn37997(m,f)
a=m.M
*_i32(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)=l
*_i32(a,uint32(b)+4)=f
z=2147483647
c=ab+1
g=h+3
if uint32(2147483644-h)<uint32(c){goto r
}
r=c+g
s:d=ac+1
if uint32(r^2147483647)<uint32(d){goto t
}
n=r+d
u:if i&1!=0{goto v
}
if uint32(n^2147483647)<uint32(l){goto j
}
*_i32(a,uint32(b)+12)=l
A=l
w:if l0==0{goto b
}
*_i32(a,uint32(l0)+832)=34
*_i32(a,uint32(b)+1132)=1951945833
o=n+A
*_u8(a,uint32(b)+1131)=uint8(o)
B=8
ai=int32(uint32(o)>>(uint(B)%32))
*_u8(a,uint32(b)+1130)=uint8(ai)
aj=int32(uint32(o)>>16)
*_u8(a,uint32(b)+1129)=uint8(aj)
ak=int32(uint32(o)>>24)
*_u8(a,uint32(b)+1128)=uint8(ak)
Fn25902(m,l0,b+1128,B)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l0)+388)=1767135348
s=0
am=Fn14991(m,s,s,s)
a=m.M
*_i32(a,uint32(l0)+416)=am
C= *_i32(a,uint32(l0)+220)
D=768
an=int32(*_u8(a,uint32(l0)+391))
if an&32!=0{goto x
}
E=base.B2i32(C&2048==0)
y:if E==0{goto z
}
ao= *_i32(a,uint32(l0)+416)
ap=Fn14991(m,ao,b+1132,4)
a=m.M
*_i32(a,uint32(l0)+416)=ap
z: *_i32(a,uint32(l0)+832)=66
if g!=0{goto A
}
B:if c!=0{goto C
}
D:if d==0{goto b
}
Fn25902(m,l0,k,d)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if d==0{goto b
}
L= *_i32(a,uint32(l0)+220)
N=768
az=int32(*_u8(a,uint32(l0)+391))
if az&32!=0{goto E
}
O=base.B2i32(L&2048==0)
F:if O==0{goto b
}
aA= *_i32(a,uint32(l0)+416)
aB=Fn14991(m,aA,k,d)
a=m.M
*_i32(a,uint32(l0)+416)=aB
b:if i&1!=0{goto G
}
if l0==0{goto d
}
q= *_i32(a,uint32(b)+12)
if q==0{goto d
}
Fn25902(m,l0,f,q)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if q==0{goto e
}
T= *_i32(a,uint32(l0)+220)
U=768
aK=int32(*_u8(a,uint32(l0)+391))
if aK&32!=0{goto H
}
V=base.B2i32(T&2048==0)
I:if V==0{goto e
}
aL= *_i32(a,uint32(l0)+416)
aM=Fn14991(m,aL,f,q)
a=m.M
*_i32(a,uint32(l0)+416)=aM
e: *_i32(a,uint32(l0)+832)=130
x= *_i32(a,uint32(l0)+416)
W=8
*_i32(a,uint32(b)+1128)=int32(uint32((x^base.I32_rotr(x,int32(16)))&-16711936)>>(uint(W)%32))^base.I32_rotr(x,W)
Fn25902(m,l0,b+1128,4)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
J:m.G0=b+1136
return
l:j=l3
goto m
n:k=l4
goto o
p:f=l5
goto q
r:r=z
goto s
t:n=z
goto u
v:ad=Fn25914(m,l0,1767135348,b+4,n)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto K
}
ag= *_i32(a,uint32(l0)+256)
Fn25806(m,l0,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
K:af= *_i32(a,uint32(b)+12)
A=af
goto w
x:E=base.B2i32(C&D!=D)
goto y
A:Fn25902(m,l0,b+1040,g)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if g==0{goto f
}
F= *_i32(a,uint32(l0)+220)
G=768
ar=int32(*_u8(a,uint32(l0)+391))
if ar&32!=0{goto L
}
H=base.B2i32(F&2048==0)
M:if H==0{goto f
}
as= *_i32(a,uint32(l0)+416)
at=Fn14991(m,as,b+1040,g)
a=m.M
*_i32(a,uint32(l0)+416)=at
f:goto B
L:H=base.B2i32(F&G!=G)
goto M
C:Fn25902(m,l0,j,c)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if c==0{goto g
}
I= *_i32(a,uint32(l0)+220)
J=768
av=int32(*_u8(a,uint32(l0)+391))
if av&32!=0{goto N
}
K=base.B2i32(I&2048==0)
O:if K==0{goto g
}
aw= *_i32(a,uint32(l0)+416)
ax=Fn14991(m,aw,j,c)
a=m.M
*_i32(a,uint32(l0)+416)=ax
g:goto D
N:K=base.B2i32(I&J!=J)
goto O
E:O=base.B2i32(L&N!=N)
goto F
d:if l0==0{goto J
}
goto e
G:aC= *_i32(a,uint32(b)+12)
t=1024
P=l0+288
u=b+16
p=aC
P:if uint32(t)<uint32(p){goto Q
}
e=p
R:v= *_i32(a,uint32(P))
if l0==0{goto c
}
if e==0{goto c
}
Fn25902(m,l0,u,e)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if e==0{goto c
}
Q= *_i32(a,uint32(l0)+220)
R=768
aE=int32(*_u8(a,uint32(l0)+391))
if aE&32!=0{goto S
}
S=base.B2i32(Q&2048==0)
T:if S==0{goto c
}
aF= *_i32(a,uint32(l0)+416)
aG=Fn14991(m,aF,u,e)
a=m.M
*_i32(a,uint32(l0)+416)=aG
c:w=p-e
if w==0{goto h
}
if v==0{goto h
}
aH= *_i32(a,uint32(l0)+292)
t=aH
P=v
u=v+4
p=w
goto P
U:if w==0{goto d
}
Fn25806(m,l0,9147047)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
Q:e=t
goto R
S:S=base.B2i32(Q&R!=R)
goto T
h:goto U
H:V=base.B2i32(T&U!=U)
goto I
}
func Fn26173(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,A,b,X,Y,B,C,k,Z,D,l,E,aa,c,n,h int32
var o,ab,p,F,G,ac,ad,ae,q,aY,aZ,af,ag,d,ah,ai int32
var aj,ak,al,am,H,r,i,s,an,I,t,J,ao,u,K,L int32
var ap,aq,v,a0,a1,ar,as,e,at,au,av,aw,ax,ay,N,az int32
var w,O,P,a2,aA,a3,aB,aC,f,aD,aE,aF,aG,aH,aI,Q int32
var aJ,aK,aL,R,x,S,aM,y,T,U,V,aN,aO,aP,z,a4 int32
var a5,aQ,aR,g,aS,aT,aU,aV,aW,aX,W int32
j=0
A=base.I32_div_s(l3,int32(2))
b=base.I32_div_u_s(A+l1<<14,l3)
if l3<l1{X=A
}else{X=j-A
}
Y=base.I32_div_s((l1-l3)<<13+X,l3)
B=Y+128
C=B
k=j
for{if base.B2i32(49151<C)==0{C=C+b
k=k+1
continue
}
break
break
}
Z=l3-1
D=b*Z+Y+128
l=Z
for{if base.B2i32(D>>14+4<l1)==0{D=D-b
l=l-1
continue
}
break
break
}
if l1<=l3{c=24780560
}else{E=l3<<4
if l1*13<=E{c=24781600
}else{if l1*11<=E{c=24782624
}else{if E<l1*9{aa=24784672
}else{aa=24783648
}
c=aa
}
}
}
if k<=l{n=l2
h=B
o=j
for{if uint32(o)<uint32(k){ab=0
p= -3
F=ab
G=ab
for{if base.B2i32(p==5)==0{ac=p+h>>14
ad=0
if ad<ac{ae=ac
}else{ae=ad
}
q=1
aY=int32(*_u16(a,uint32(l0+ae<<(uint(q)%32))))
aZ=int32(*_i16(a,uint32(c+int32(uint32(h)>>4)&1008+F<<(uint(q)%32))))
p=p+q
F=F+q
G=aY*aZ+G
continue
}
break
break
}
af=(G- -64)>>7
ag=0
if ag<af{d=af
}else{d=ag
}
switch l4-10{case 0:aj=1023
if uint32(aj)<=uint32(d){ak=aj
}else{ak=d
}
H=ak
default:ah=255
if uint32(ah)<=uint32(d){ai=ah
}else{ai=d
}
H=ai
case 2:al=4095
if uint32(al)<=uint32(d){am=al
}else{am=d
}
H=am
}
*_u16(a,uint32(n))=uint16(H)
n=n+2
h=h+b
o=o+1
continue
}
break
break
}
r=n
i=h
s=o
for{if l<s{break
}
az=0
w= -6
O=az
P=az
for{if base.B2i32(w==10)==0{a2=int32(*_u16(a,uint32(w+(l0+i>>14<<1))))
aA=1
a3=int32(*_i16(a,uint32(c+int32(uint32(i)>>4)&1008+O<<(uint(aA)%32))))
w=w+2
O=O+aA
P=a2*a3+P
continue
}
break
break
}
aB=(P- -64)>>7
aC=0
if aC<aB{f=aB
}else{f=aC
}
switch l4-10{case 0:aF=1023
if uint32(aF)<=uint32(f){aG=aF
}else{aG=f
}
Q=aG
default:aD=255
if uint32(aD)<=uint32(f){aE=aD
}else{aE=f
}
Q=aE
case 2:aH=4095
if uint32(aH)<=uint32(f){aI=aH
}else{aI=f
}
Q=aI
}
*_u16(a,uint32(r))=uint16(Q)
r=r+2
i=i+b
s=s+1
continue
break
}
an=l1-1
I=r
t=i
J=s
for{if l3<=J{break
}
ao=0
u= -3
K=ao
L=ao
for{if base.B2i32(u==5)==0{ap=u+t>>14
if ap<an{aq=ap
}else{aq=an
}
v=1
a0=int32(*_u16(a,uint32(l0+aq<<(uint(v)%32))))
a1=int32(*_i16(a,uint32(c+int32(uint32(t)>>4)&1008+K<<(uint(v)%32))))
u=u+v
K=K+v
L=a0*a1+L
continue
}
break
break
}
ar=(L- -64)>>7
as=0
if as<ar{e=ar
}else{e=as
}
switch l4-10{case 0:av=1023
if uint32(av)<=uint32(e){aw=av
}else{aw=e
}
N=aw
default:at=255
if uint32(at)<=uint32(e){au=at
}else{au=e
}
N=au
case 2:ax=4095
if uint32(ax)<=uint32(e){ay=ax
}else{ay=e
}
N=ay
}
*_u16(a,uint32(I))=uint16(N)
I=I+2
t=t+b
J=J+1
continue
break
}
}else{aJ=0
if aJ<l3{aK=l3
}else{aK=aJ
}
aL=l1-1
R=l2
x=B
S=j
for{if S==aK{break
}
aM=0
y= -3
T=aM
U=aM
for{if base.B2i32(y==5)==0{V=y+x>>14
if V<aL{aN=V
}else{aN=aL
}
aO=0
if aO<=V{aP=aN
}else{aP=aO
}
z=1
a4=int32(*_u16(a,uint32(l0+aP<<(uint(z)%32))))
a5=int32(*_i16(a,uint32(c+int32(uint32(x)>>4)&1008+T<<(uint(z)%32))))
y=y+z
T=T+z
U=a4*a5+U
continue
}
break
break
}
aQ=(U- -64)>>7
aR=0
if aR<aQ{g=aQ
}else{g=aR
}
switch l4-10{case 0:aU=1023
if uint32(aU)<=uint32(g){aV=aU
}else{aV=g
}
W=aV
default:aS=255
if uint32(aS)<=uint32(g){aT=aS
}else{aT=g
}
W=aT
case 2:aW=4095
if uint32(aW)<=uint32(g){aX=aW
}else{aX=g
}
W=aX
}
*_u16(a,uint32(R))=uint16(W)
R=R+2
x=x+b
S=S+1
continue
break
}
}
return
}
func Fn29573(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,G,H,I,J,d,K,L,e,N,f,g,O,h,i int32
var P,j,Q,R,S,T,U,V,W,X,Y,k,l,Z,n,aa int32
var o,ab,p,q,ac,r,s,ad,t,u,ae,af,ag,ah,ai,aj int32
var ak,al,am,v,w,an,x,ao,y,ap,z,A,aq,B,C,ar int32
var D,E,as,at,F int32
b=1
c= *_i32(a,uint32(l0)+uint32(_consts[108]))
*_i32(a,uint32(l1)+uint32(_consts[109]))=base.B2i32(c==b)
switch l2-b{case 0:i= *_i32(a,uint32(l0)+uint32(_consts[110]))
if i!=2{P=int32(*_u8(a,uint32(l0)+uint32(_consts[111])))
j=P
}else{j=b
}
*_i32(a,uint32(l1)+uint32(_consts[112]))=j
*_i32(a,uint32(l1)+uint32(_consts[113]))=base.B2i32(i==1)
Q= *_i32(a,uint32(l0)+uint32(_consts[114]))
*_i32(a,uint32(l1)+uint32(_consts[115]))=Q
R= *_i32(a,uint32(l0)+uint32(_consts[116]))
*_i32(a,uint32(l1)+uint32(_consts[117]))=R
S= *_i32(a,uint32(l0)+uint32(_consts[118]))
*_i32(a,uint32(l1)+uint32(_consts[119]))=S
T= *_i32(a,uint32(l0)+uint32(_consts[120]))
U= *_i32(a,uint32(l1)+uint32(_consts[109]))
if U!=0{*_i32(a,uint32(l1)+uint32(_consts[121]))=0
*_i32(a,uint32(l1)+uint32(_consts[122]))=1
}else{if T==0{V= *_i32(a,uint32(l0)+uint32(_consts[123]))
*_i32(a,uint32(l1)+uint32(_consts[122]))=V
W= *_i32(a,uint32(l0)+uint32(_consts[124]))
*_i32(a,uint32(l1)+uint32(_consts[121]))=W
}else{X= *_i32(a,uint32(l0)+uint32(_consts[125]))
*_i32(a,uint32(l1)+uint32(_consts[122]))=X
Y= *_i32(a,uint32(l0)+uint32(_consts[126]))
*_i32(a,uint32(l1)+uint32(_consts[121]))=Y
}
}
k= *_i32(a,uint32(l0)+uint32(_consts[127]))
if k!=0{l=383332
}else{l=383324
}
Z= *_i32(a,uint32(l0+l))
*_i32(a,uint32(l1)+uint32(_consts[128]))=Z
if k!=0{n=383336
}else{n=383328
}
aa= *_i32(a,uint32(l0+n))
*_i32(a,uint32(l1)+uint32(_consts[129]))=aa
o=int32(*_u8(a,uint32(l0)+uint32(_consts[130])))
*_u8(a,uint32(l1)+uint32(_consts[131]))=uint8(o)
ab= *_i32(a,uint32(l0)+uint32(_consts[132]))
if ab!=0{p=int32(*_u8(a,uint32(l0)+uint32(_consts[133])))
*_u8(a,uint32(l1)+uint32(_consts[131]))=uint8(p)
q=p
}else{q=o
}
ac=int32(*_u8(a,uint32(l0)+uint32(_consts[134])))
*_i32(a,uint32(l1)+uint32(_consts[135]))=ac
r=2
if q&255==r{s=1
}else{s=r
}
ad=int32(*_u8(a,uint32(l0)+uint32(_consts[136])))
if ad!=0{t=0
}else{t=s
}
*_u8(a,uint32(l1)+uint32(_consts[137]))=uint8(t)
u= *_i32(a,uint32(l0)+uint32(_consts[138]))
if u==0{}else{ae= *_i32(a,uint32(u<<3)+uint32(_consts[139]))
*_i32(a,uint32(l1)+uint32(_consts[135]))=ae
}
case 1: *_i64(a,uint32(l1)+uint32(_consts[112]))=0
*_i32(a,uint32(l1)+uint32(_consts[115]))=2147483647
af= *_i32(a,uint32(l0)+uint32(_consts[140]))
*_i32(a,uint32(l1)+uint32(_consts[117]))=af
ag= *_i32(a,uint32(l0)+uint32(_consts[141]))
*_i32(a,uint32(l1)+uint32(_consts[119]))=ag
ah= *_i32(a,uint32(l0)+uint32(_consts[120]))
ai= *_i32(a,uint32(l1)+uint32(_consts[109]))
if ai!=0{*_i32(a,uint32(l1)+uint32(_consts[121]))=0
*_i32(a,uint32(l1)+uint32(_consts[122]))=1
}else{if ah==0{aj= *_i32(a,uint32(l0)+uint32(_consts[123]))
*_i32(a,uint32(l1)+uint32(_consts[122]))=aj
ak= *_i32(a,uint32(l0)+uint32(_consts[124]))
*_i32(a,uint32(l1)+uint32(_consts[121]))=ak
}else{al= *_i32(a,uint32(l0)+uint32(_consts[142]))
*_i32(a,uint32(l1)+uint32(_consts[122]))=al
am= *_i32(a,uint32(l0)+uint32(_consts[143]))
*_i32(a,uint32(l1)+uint32(_consts[121]))=am
}
}
v= *_i32(a,uint32(l0)+uint32(_consts[127]))
if v!=0{w=383340
}else{w=383324
}
an= *_i32(a,uint32(l0+w))
*_i32(a,uint32(l1)+uint32(_consts[128]))=an
if v!=0{x=383344
}else{x=383328
}
ao= *_i32(a,uint32(l0+x))
*_i32(a,uint32(l1)+uint32(_consts[129]))=ao
y=int32(*_u8(a,uint32(l0)+uint32(_consts[130])))
*_u8(a,uint32(l1)+uint32(_consts[131]))=uint8(y)
ap= *_i32(a,uint32(l0)+uint32(_consts[132]))
if ap!=0{z=int32(*_u8(a,uint32(l0)+uint32(_consts[144])))
*_u8(a,uint32(l1)+uint32(_consts[131]))=uint8(z)
A=z
}else{A=y
}
aq=int32(*_u8(a,uint32(l0)+uint32(_consts[134])))
*_i32(a,uint32(l1)+uint32(_consts[135]))=aq
B=2
if A&255==B{C=1
}else{C=B
}
ar=int32(*_u8(a,uint32(l0)+uint32(_consts[136])))
if ar!=0{D=0
}else{D=C
}
*_u8(a,uint32(l1)+uint32(_consts[137]))=uint8(D)
E= *_i32(a,uint32(l0)+uint32(_consts[138]))
if E==0{}else{as= *_i32(a,uint32(E<<3)+uint32(_consts[145]))
*_i32(a,uint32(l1)+uint32(_consts[135]))=as
}
default: *_i64(a,uint32(l1)+uint32(_consts[112]))=0
*_i32(a,uint32(l1)+uint32(_consts[115]))=2147483647
G= *_i32(a,uint32(l0)+uint32(_consts[146]))
*_i32(a,uint32(l1)+uint32(_consts[117]))=G
H= *_i32(a,uint32(l0)+uint32(_consts[147]))
*_i32(a,uint32(l1)+uint32(_consts[119]))=H
if c==1{*_i32(a,uint32(l1)+uint32(_consts[122]))=1
d=0
}else{I= *_i32(a,uint32(l0)+uint32(_consts[123]))
*_i32(a,uint32(l1)+uint32(_consts[122]))=I
J= *_i32(a,uint32(l0)+uint32(_consts[124]))
d=J
}
*_i32(a,uint32(l1)+uint32(_consts[121]))=d
K= *_i32(a,uint32(l0)+uint32(_consts[148]))
*_i32(a,uint32(l1)+uint32(_consts[128]))=K
L= *_i32(a,uint32(l0)+uint32(_consts[149]))
*_i32(a,uint32(l1)+uint32(_consts[129]))=L
e=int32(*_u8(a,uint32(l0)+uint32(_consts[130])))
*_u8(a,uint32(l1)+uint32(_consts[131]))=uint8(e)
N=int32(*_u8(a,uint32(l0)+uint32(_consts[134])))
*_i32(a,uint32(l1)+uint32(_consts[135]))=N
f=2
if e==f{g=1
}else{g=f
}
O=int32(*_u8(a,uint32(l0)+uint32(_consts[136])))
if O!=0{h=0
}else{h=g
}
*_u8(a,uint32(l1)+uint32(_consts[137]))=uint8(h)
}
at= *_i32(a,uint32(l1)+uint32(_consts[150]))
if at==l2{}else{F= *_i32(a,uint32(l1)+uint32(_consts[151]))
if F==0{}else{*_i64(a,uint32(F)+uint32(_consts[152]))=0
}
}
*_i32(a,uint32(l1)+uint32(_consts[150]))=l2
return
}
func Fn29816(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d3,c,b,d4,bA,aI,d5,n,o,aJ,bB,ab,ac,bC,d6,bD int32
var bE,bF,p,bG,d7,bH,aK,d8,q,r,aL,bI,ad,ae,bJ,d9 int32
var bK,bL,bM,s,bN,ea,bO,aM,eb,t,u,aN,bP,af,ag,bQ int32
var ec,bR,bS,bT,v,ah,bU,ed,bV,aO,ee,w,x,aP,bW,ai int32
var aj,bX,ef,bY,bZ,aQ,y,b0,eg,b1,aR,eh,z,A,aS,b2 int32
var ak,al,b3,ei,b4,b5,b6,B,b7,ej,b8,aT,ek,C,D,aU int32
var b9,am,an,ca,el,cb,cc,cd,k,aV,em,en,ce,aW,eo,E int32
var F,aX,cf,ao,ap,cg,ep,ch,ci,cj,G,ck,cl,l,cm,aY int32
var cn,aq,co,cp,aZ,eq,a0,H,a1,cq,cr,er,a2,a3,f,a4 int32
var ar,es,cs,et,a5,eu,ct,a6,ev,I,J,a7,cu,as,at,cv int32
var ew,cw,cx,cy,K,ex,cz,a8,ey,L,N,a9,cA,au,av,cB int32
var ez,cC,cD,cE,O,ba,cF,eA,cG,bb,eB,P,Q,bc,cH,aw int32
var ax,cI,eC,cJ,cK,bd,R,cL,be,g,cM,S,cN,ay,i,eD int32
var eE,cO,bf,az,aA,eF,bg,bh,cP,cQ,cR,cS,eG,cT,eH,bi int32
var eI,eJ,cU,eK,j,cV,eL,bj,cW,eM,cX,bk,eN,T,U,bl int32
var cY,aB,aC,cZ,eO,c0,c1,bm,V,W,c2,d,aD,bn,c3,c4 int32
var c5,e,c6,c7,c8,aE,bo,c9,X,da,eP,bp,aF,db,eQ,Y int32
var dc,eR,bq,aG,dd,eS,eT,eU,br,bs,eV,bt,Z,bu,de,df int32
var eW,bv,bw,h,bx,aH,eX,dg,eY,by,eZ,e0,e1,aa,dh,e2 int32
var bz int32
var di,dj,dk,e3,dl,dm,dn,do,e4,dp,dq,dr,ds,e5,dt,du int64
var dv,dw,e6,dx,dy,dz,dA,e7,dB,dC,dD,dE,e8,dF,dG,dH int64
var dI,e9,dJ,dK,dL,dM,fa,dN,dO,dP,dQ,fb,dR,dS,dT,dU int64
var fc,dV,fd,dW,dX,fe,ff,dY,fg,fh,dZ,d0,d1,fi,d2 int64
_,_,_=et,eY,e1
d3=m.G0
c=d3-96
m.G0=c
b=l1+24
d4= *_i32(a,uint32(b)+24)
if d4!=0{bF=0
goto A
}
bA= *_i32(a,uint32(b)+20)
aI=bA+1
*_i32(a,uint32(b)+20)=aI
d5= *(*int32)(unsafe.Add(a,_consts[153]))
di= *_i64(a,uint32(b))
n=d5&base.I32_wrap_i64(int64(uint64(di)>>(uint(base.I64_extend_i32_u(bA))%64)))
if aI<8{p=n
goto a
}
o= *_i32(a,uint32(b)+16)
aJ= *_i32(a,uint32(b)+12)
if uint32(aJ)<uint32(o){goto B
}
bB=aJ
C:ab=0
ac=aI
dj=di
D:if ab+(o-bB)!=0{goto E
}
if uint32(ac)<65{p=n
goto a
}
if uint32(aJ)<uint32(o){p=n
goto a
}
bF=n
A: *_i64(a,uint32(b)+20)=4294967296
p=bF
a:bG=l0<<2
if bG!=0{goto F
}
G:if p!=0{goto H
}
b7=0
base.MemoryFill(m,c,b7,int32(76))
ej= *_i32(a,uint32(b)+24)
if ej!=0{cd=b7
goto I
}
b8= *_i32(a,uint32(b)+20)
aT=b8+4
*_i32(a,uint32(b)+20)=aT
ek= *(*int32)(unsafe.Add(a,_consts[154]))
dC= *_i64(a,uint32(b))
C=ek&base.I32_wrap_i64(int64(uint64(dC)>>(uint(base.I64_extend_i32_u(b8))%64)))
if aT<8{k=C
goto b
}
D= *_i32(a,uint32(b)+16)
aU= *_i32(a,uint32(b)+12)
if uint32(aU)<uint32(D){goto J
}
b9=aU
K:am=0
an=aT
dD=dC
L:if am+(D-b9)!=0{goto M
}
if uint32(an)<65{k=C
goto b
}
if uint32(aU)<uint32(D){k=C
goto b
}
cd=C
I: *_i64(a,uint32(b)+20)=4294967296
k=cd
b:if 0<k+4{goto N
}
O:cl=128
l=c+76
cm=0
*_i32(a,uint32(l)+8)=cm
*_i32(a,uint32(l)+16)=l
aY=Fn30193(m,base.I64_extend_i32_s(cl),4)
a=m.M
*_i32(a,uint32(l))=aY
if aY!=0{goto P
}
cn=cm
Q:if cn==0{goto c
}
aq=c+76
co=7
cp=19
aZ=0
eq=m.G0
a0=eq-1024
m.G0=a0
H=Fn30179(m,aZ,co,c,cp,aZ)
a=m.M
if aq==aZ{goto r
}
if H==0{goto r
}
a1= *_i32(a,uint32(aq)+16)
cq= *_i32(a,uint32(a1)+4)
cr=2
er= *_i32(a,uint32(a1))
a2= *_i32(a,uint32(a1)+12)
if uint32(er+a2<<(uint(cr)%32))<=uint32(cq+H<<(uint(cr)%32)){goto R
}
cs=cq
S:et=Fn30179(m,cs,co,c,cp,a0)
a=m.M
r:a5=H
s:m.G0=a0+1024
if a5==0{goto c
}
eu= *_i32(a,uint32(b)+24)
if eu!=0{cy=0
goto T
}
ct= *_i32(a,uint32(b)+20)
a6=ct+1
*_i32(a,uint32(b)+20)=a6
ev= *(*int32)(unsafe.Add(a,_consts[153]))
dK= *_i64(a,uint32(b))
I=ev&base.I32_wrap_i64(int64(uint64(dK)>>(uint(base.I64_extend_i32_u(ct))%64)))
if a6<8{K=I
goto d
}
J= *_i32(a,uint32(b)+16)
a7= *_i32(a,uint32(b)+12)
if uint32(a7)<uint32(J){goto U
}
cu=a7
V:as=0
at=a6
dL=dK
W:if as+(J-cu)!=0{goto X
}
if uint32(at)<65{K=I
goto d
}
if uint32(a7)<uint32(J){K=I
goto d
}
cy=I
T: *_i64(a,uint32(b)+20)=4294967296
K=cy
d:if K!=0{goto Y
}
be=l0
Z:if l0<=0{goto n
}
if be==0{goto n
}
g=0
cM=be
S=8
aa:cN= *_i32(a,uint32(l1)+44)
if 32<=cN{goto ab
}
bi=cN
ac:eI= *_i32(a,uint32(c)+92)
eJ= *_i32(a,uint32(eI))
fh= *_i64(a,uint32(l1)+24)
cU=eJ+base.I32_wrap_i64(int64(uint64(fh)>>(uint(base.I64_extend_i32_u(bi))%64)))&127<<2
eK=int32(*_u8(a,uint32(cU)))
*_i32(a,uint32(l1)+44)=bi+eK
j=int32(*_u16(a,uint32(cU)+2))
if uint32(j)<=15{goto ad
}
eL=int32(*_u8(a,uint32(j)+uint32(_consts[155])))
bj=int32(*_u8(a,uint32(j)+uint32(_consts[156])))
cW=0
if 24<bj{bm=cW
goto t
}
eM= *_i32(a,uint32(b)+24)
if eM!=0{bm=cW
goto t
}
cX= *_i32(a,uint32(b)+20)
bk=cX+bj
*_i32(a,uint32(b)+20)=bk
eN= *_i32(a,uint32(bj<<2)+uint32(_consts[157]))
dZ= *_i64(a,uint32(b))
T=eN&base.I32_wrap_i64(int64(uint64(dZ)>>(uint(base.I64_extend_i32_u(cX))%64)))
if bk<8{V=T
goto e
}
U= *_i32(a,uint32(b)+16)
bl= *_i32(a,uint32(b)+12)
if uint32(bl)<uint32(U){goto ae
}
cY=bl
af:aB=0
aC=bk
d0=dZ
ag:if aB+(U-cY)!=0{goto ah
}
if uint32(aC)<65{V=T
goto e
}
if uint32(bl)<uint32(U){V=T
goto e
}
bm=T
t: *_i64(a,uint32(b)+20)=4294967296
V=bm
e:W=eL+V
c2=W+g
if l0<c2{goto c
}
if W<=0{aE=g
bo=S
goto u
}
if j==16{goto ai
}
d=0
aj:aD=W&7
if aD!=0{goto ak
}
c5=g
al:if 7<=uint32(W-1){goto am
}
an:aE=c2
bo=S
u:if l0<=aE{goto n
}
c9=cM-1
if c9!=0{g=aE
cM=c9
S=bo
goto aa
}
n:X=c+76
if X==0{goto f
}
da= *_i32(a,uint32(X)+8)
eP= *_i32(a,uint32(X))
Fn38023(m,eP)
a=m.M
bp=0
*_i32(a,uint32(X)+8)=bp
*_i32(a,uint32(X))=bp
if da==bp{goto f
}
aF=da
ao:db= *_i32(a,uint32(aF)+8)
eQ= *_i32(a,uint32(aF))
Fn38023(m,eQ)
a=m.M
Fn38023(m,aF)
a=m.M
if db!=0{aF=db
goto ao
}
f:eU= *_i32(a,uint32(l1)+48)
if eU!=0{goto o
}
br=8
bs=0
eV=m.G0
bt=eV-1024
m.G0=bt
Z=Fn30179(m,bs,br,l2,l0,bs)
a=m.M
if l3==bs{goto p
}
if Z==0{goto p
}
bu= *_i32(a,uint32(l3)+16)
de= *_i32(a,uint32(bu)+4)
df=2
eW= *_i32(a,uint32(bu))
bv= *_i32(a,uint32(bu)+12)
if uint32(eW+bv<<(uint(df)%32))<=uint32(de+Z<<(uint(df)%32)){goto ap
}
dg=de
aq:if l0<=512{goto ar
}
by=Fn30193(m,base.I64_extend_i32_u(l0),2)
a=m.M
if by==0{goto as
}
eZ= *_i32(a,uint32(l3)+16)
e0= *_i32(a,uint32(eZ)+4)
e1=Fn30179(m,e0,br,l2,l0,by)
a=m.M
Fn38023(m,by)
a=m.M
p:aa=Z
q:m.G0=bt+1024
if aa!=0{bz=aa
goto v
}
o:dh=0
e2= *_i32(a,uint32(l1))
switch e2{case 0,5:goto at
default:bz=dh
}
v:m.G0=c+96
return bz
B:bB=o
goto C
E:dk=int64(uint64(dj)>>8)
*_i64(a,uint32(b))=dk
bC=ab+o
d6= *_i32(a,uint32(b)+8)
e3=int64(*_u8(a,uint32(bC+d6)))
bD=ac-8
*_i32(a,uint32(b)+20)=bD
bE=1
*_i32(a,uint32(b)+16)=bC+bE
dl=e3<<56|dk
*_i64(a,uint32(b))=dl
if 15<ac{ab=ab+bE
ac=bD
dj=dl
goto D
}
p=n
goto a
F:base.MemoryFill(m,l2,int32(0),bG)
goto G
H:d7= *_i32(a,uint32(b)+24)
if d7!=0{bM=0
goto au
}
bH= *_i32(a,uint32(b)+20)
aK=bH+1
*_i32(a,uint32(b)+20)=aK
d8= *(*int32)(unsafe.Add(a,_consts[153]))
dm= *_i64(a,uint32(b))
q=d8&base.I32_wrap_i64(int64(uint64(dm)>>(uint(base.I64_extend_i32_u(bH))%64)))
if aK<8{s=q
goto g
}
r= *_i32(a,uint32(b)+16)
aL= *_i32(a,uint32(b)+12)
if uint32(aL)<uint32(r){goto av
}
bI=aL
aw:ad=0
ae=aK
dn=dm
ax:if ad+(r-bI)!=0{goto ay
}
if uint32(ae)<65{s=q
goto g
}
if uint32(aL)<uint32(r){s=q
goto g
}
bM=q
au: *_i64(a,uint32(b)+20)=4294967296
s=bM
g:bN=1
ea= *_i32(a,uint32(b)+24)
if ea!=0{bT=0
goto az
}
bO= *_i32(a,uint32(b)+20)
aM=bO+bN
*_i32(a,uint32(b)+20)=aM
eb= *(*int32)(unsafe.Add(a,_consts[153]))
dq= *_i64(a,uint32(b))
t=eb&base.I32_wrap_i64(int64(uint64(dq)>>(uint(base.I64_extend_i32_u(bO))%64)))
if aM<8{v=t
goto h
}
u= *_i32(a,uint32(b)+16)
aN= *_i32(a,uint32(b)+12)
if uint32(aN)<uint32(u){goto aA
}
bP=aN
aB:af=0
ag=aM
dr=dq
aC:if af+(u-bP)!=0{goto aD
}
if uint32(ag)<65{v=t
goto h
}
if uint32(aN)<uint32(u){v=t
goto h
}
bT=t
az: *_i64(a,uint32(b)+20)=4294967296
v=bT
h:if v!=0{goto aE
}
ah=bN
aF:bU=0
if 24<ah{aQ=bU
goto w
}
ed= *_i32(a,uint32(b)+24)
if ed!=0{aQ=bU
goto w
}
bV= *_i32(a,uint32(b)+20)
aO=bV+ah
*_i32(a,uint32(b)+20)=aO
ee= *_i32(a,uint32(ah<<2)+uint32(_consts[157]))
du= *_i64(a,uint32(b))
w=ee&base.I32_wrap_i64(int64(uint64(du)>>(uint(base.I64_extend_i32_u(bV))%64)))
if aO<8{y=w
goto i
}
x= *_i32(a,uint32(b)+16)
aP= *_i32(a,uint32(b)+12)
if uint32(aP)<uint32(x){goto aG
}
bW=aP
aH:ai=0
aj=aO
dv=du
aI:if ai+(x-bW)!=0{goto aJ
}
if uint32(aj)<65{y=w
goto i
}
if uint32(aP)<uint32(x){y=w
goto i
}
aQ=w
w: *_i64(a,uint32(b)+20)=4294967296
y=aQ
i:b0=1
*_i32(a,uint32(l2+y<<2))=b0
if s!=b0{goto f
}
eg= *_i32(a,uint32(b)+24)
if eg!=0{b6=0
goto aK
}
b1= *_i32(a,uint32(b)+20)
aR=b1+8
*_i32(a,uint32(b)+20)=aR
eh= *(*int32)(unsafe.Add(a,_consts[158]))
dy= *_i64(a,uint32(b))
z=eh&base.I32_wrap_i64(int64(uint64(dy)>>(uint(base.I64_extend_i32_u(b1))%64)))
if aR<8{B=z
goto j
}
A= *_i32(a,uint32(b)+16)
aS= *_i32(a,uint32(b)+12)
if uint32(aS)<uint32(A){goto aL
}
b2=aS
aM:ak=0
al=aR
dz=dy
aN:if ak+(A-b2)!=0{goto aO
}
if uint32(al)<65{B=z
goto j
}
if uint32(aS)<uint32(A){B=z
goto j
}
b6=z
aK: *_i64(a,uint32(b)+20)=4294967296
B=b6
j: *_i32(a,uint32(l2+B<<2))=1
goto f
av:bI=r
goto aw
ay:do=int64(uint64(dn)>>8)
*_i64(a,uint32(b))=do
bJ=ad+r
d9= *_i32(a,uint32(b)+8)
e4=int64(*_u8(a,uint32(bJ+d9)))
bK=ae-8
*_i32(a,uint32(b)+20)=bK
bL=1
*_i32(a,uint32(b)+16)=bJ+bL
dp=e4<<56|do
*_i64(a,uint32(b))=dp
if 15<ae{ad=ad+bL
ae=bK
dn=dp
goto ax
}
s=q
goto g
aA:bP=u
goto aB
aD:ds=int64(uint64(dr)>>8)
*_i64(a,uint32(b))=ds
bQ=af+u
ec= *_i32(a,uint32(b)+8)
e5=int64(*_u8(a,uint32(bQ+ec)))
bR=ag-8
*_i32(a,uint32(b)+20)=bR
bS=1
*_i32(a,uint32(b)+16)=bQ+bS
dt=e5<<56|ds
*_i64(a,uint32(b))=dt
if 15<ag{af=af+bS
ag=bR
dr=dt
goto aC
}
v=t
goto h
aE:ah=8
goto aF
aG:bW=x
goto aH
aJ:dw=int64(uint64(dv)>>8)
*_i64(a,uint32(b))=dw
bX=ai+x
ef= *_i32(a,uint32(b)+8)
e6=int64(*_u8(a,uint32(bX+ef)))
bY=aj-8
*_i32(a,uint32(b)+20)=bY
bZ=1
*_i32(a,uint32(b)+16)=bX+bZ
dx=e6<<56|dw
*_i64(a,uint32(b))=dx
if 15<aj{ai=ai+bZ
aj=bY
dv=dx
goto aI
}
y=w
goto i
aL:b2=A
goto aM
aO:dA=int64(uint64(dz)>>8)
*_i64(a,uint32(b))=dA
b3=ak+A
ei= *_i32(a,uint32(b)+8)
e7=int64(*_u8(a,uint32(b3+ei)))
b4=al-8
*_i32(a,uint32(b)+20)=b4
b5=1
*_i32(a,uint32(b)+16)=b3+b5
dB=e7<<56|dA
*_i64(a,uint32(b))=dB
if 15<al{ak=ak+b5
al=b4
dz=dB
goto aN
}
B=z
goto j
J:b9=D
goto K
M:dE=int64(uint64(dD)>>8)
*_i64(a,uint32(b))=dE
ca=am+D
el= *_i32(a,uint32(b)+8)
e8=int64(*_u8(a,uint32(ca+el)))
cb=an-8
*_i32(a,uint32(b)+20)=cb
cc=1
*_i32(a,uint32(b)+16)=ca+cc
dF=e8<<56|dE
*_i64(a,uint32(b))=dF
if 15<an{am=am+cc
an=cb
dD=dF
goto L
}
k=C
goto b
N:aV= -4
aP:em=int32(*_u8(a,uint32(aV)+uint32(_consts[159])))
en= *_i32(a,uint32(b)+24)
if en!=0{cj=0
goto aQ
}
ce= *_i32(a,uint32(b)+20)
aW=ce+3
*_i32(a,uint32(b)+20)=aW
eo= *(*int32)(unsafe.Add(a,_consts[160]))
dG= *_i64(a,uint32(b))
E=eo&base.I32_wrap_i64(int64(uint64(dG)>>(uint(base.I64_extend_i32_u(ce))%64)))
if aW<8{G=E
goto k
}
F= *_i32(a,uint32(b)+16)
aX= *_i32(a,uint32(b)+12)
if uint32(aX)<uint32(F){goto aR
}
cf=aX
aS:ao=0
ap=aW
dH=dG
aT:if ao+(F-cf)!=0{goto aU
}
if uint32(ap)<65{G=E
goto k
}
if uint32(aX)<uint32(F){G=E
goto k
}
cj=E
aQ: *_i64(a,uint32(b)+20)=4294967296
G=cj
k: *_i32(a,uint32(c+em<<2))=G
ck=aV+1
if k!=ck{aV=ck
goto aP
}
goto O
aR:cf=F
goto aS
aU:dI=int64(uint64(dH)>>8)
*_i64(a,uint32(b))=dI
cg=ao+F
ep= *_i32(a,uint32(b)+8)
e9=int64(*_u8(a,uint32(cg+ep)))
ch=ap-8
*_i32(a,uint32(b)+20)=ch
ci=1
*_i32(a,uint32(b)+16)=cg+ci
dJ=e9<<56|dI
*_i64(a,uint32(b))=dJ
if 15<ap{ao=ao+ci
ap=ch
dH=dJ
goto aT
}
G=E
goto k
c:Y=c+76
if Y==0{goto x
}
dc= *_i32(a,uint32(Y)+8)
eR= *_i32(a,uint32(Y))
Fn38023(m,eR)
a=m.M
bq=0
*_i32(a,uint32(Y)+8)=bq
*_i32(a,uint32(Y))=bq
if dc==bq{goto x
}
aG=dc
aV:dd= *_i32(a,uint32(aG)+8)
eS= *_i32(a,uint32(aG))
Fn38023(m,eS)
a=m.M
Fn38023(m,aG)
a=m.M
if dd!=0{aG=dd
goto aV
}
x:eT= *_i32(a,uint32(l1))
switch eT{case 0,5:goto aW
default:goto o
}
P: *_i32(a,uint32(l)+12)=cl
*_i32(a,uint32(l)+4)=aY
cn=1
goto Q
R:a3=0
f=Fn30193(m,1,16)
a=m.M
if f==a3{a5=a3
goto s
}
if a2<H{goto aX
}
a4=a2
aY: *_i32(a,uint32(f)+12)=a4
ar=Fn30193(m,base.I64_extend_i32_s(a4),4)
a=m.M
*_i32(a,uint32(f))=ar
if ar==0{goto aZ
}
*_i32(a,uint32(f)+8)=0
*_i32(a,uint32(f)+4)=ar
es= *_i32(a,uint32(aq)+16)
*_i32(a,uint32(es)+8)=f
*_i32(a,uint32(aq)+16)=f
cs=ar
goto S
aX:a4=H
goto aY
aZ:Fn38023(m,f)
a=m.M
a5=a3
goto s
U:cu=J
goto V
X:dM=int64(uint64(dL)>>8)
*_i64(a,uint32(b))=dM
cv=as+J
ew= *_i32(a,uint32(b)+8)
fa=int64(*_u8(a,uint32(cv+ew)))
cw=at-8
*_i32(a,uint32(b)+20)=cw
cx=1
*_i32(a,uint32(b)+16)=cv+cx
dN=fa<<56|dM
*_i64(a,uint32(b))=dN
if 15<at{as=as+cx
at=cw
dL=dN
goto W
}
K=I
goto d
Y:ex= *_i32(a,uint32(b)+24)
if ex!=0{cE=0
goto a0
}
cz= *_i32(a,uint32(b)+20)
a8=cz+3
*_i32(a,uint32(b)+20)=a8
ey= *(*int32)(unsafe.Add(a,_consts[160]))
dO= *_i64(a,uint32(b))
L=ey&base.I32_wrap_i64(int64(uint64(dO)>>(uint(base.I64_extend_i32_u(cz))%64)))
if a8<8{O=L
goto l
}
N= *_i32(a,uint32(b)+16)
a9= *_i32(a,uint32(b)+12)
if uint32(a9)<uint32(N){goto a1
}
cA=a9
a2:au=0
av=a8
dP=dO
a3:if au+(N-cA)!=0{goto a4
}
if uint32(av)<65{O=L
goto l
}
if uint32(a9)<uint32(N){O=L
goto l
}
cE=L
a0: *_i64(a,uint32(b)+20)=4294967296
O=cE
l:ba=O<<1+2
cF=0
if 24<ba{bd=cF
goto y
}
eA= *_i32(a,uint32(b)+24)
if eA!=0{bd=cF
goto y
}
cG= *_i32(a,uint32(b)+20)
bb=cG+ba
*_i32(a,uint32(b)+20)=bb
eB= *_i32(a,uint32(ba<<2)+uint32(_consts[157]))
dS= *_i64(a,uint32(b))
P=eB&base.I32_wrap_i64(int64(uint64(dS)>>(uint(base.I64_extend_i32_u(cG))%64)))
if bb<8{R=P
goto m
}
Q= *_i32(a,uint32(b)+16)
bc= *_i32(a,uint32(b)+12)
if uint32(bc)<uint32(Q){goto a5
}
cH=bc
a6:aw=0
ax=bb
dT=dS
a7:if aw+(Q-cH)!=0{goto a8
}
if uint32(ax)<65{R=P
goto m
}
if uint32(bc)<uint32(Q){R=P
goto m
}
bd=P
y: *_i64(a,uint32(b)+20)=4294967296
R=bd
m:cL=R+2
if l0<cL{goto c
}
be=cL
goto Z
a1:cA=N
goto a2
a4:dQ=int64(uint64(dP)>>8)
*_i64(a,uint32(b))=dQ
cB=au+N
ez= *_i32(a,uint32(b)+8)
fb=int64(*_u8(a,uint32(cB+ez)))
cC=av-8
*_i32(a,uint32(b)+20)=cC
cD=1
*_i32(a,uint32(b)+16)=cB+cD
dR=fb<<56|dQ
*_i64(a,uint32(b))=dR
if 15<av{au=au+cD
av=cC
dP=dR
goto a3
}
O=L
goto l
a5:cH=Q
goto a6
a8:dU=int64(uint64(dT)>>8)
*_i64(a,uint32(b))=dU
cI=aw+Q
eC= *_i32(a,uint32(b)+8)
fc=int64(*_u8(a,uint32(cI+eC)))
cJ=ax-8
*_i32(a,uint32(b)+20)=cJ
cK=1
*_i32(a,uint32(b)+16)=cI+cK
dV=fc<<56|dU
*_i64(a,uint32(b))=dV
if 15<ax{aw=aw+cK
ax=cJ
dT=dV
goto a7
}
R=P
goto m
ab:ay= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(b)+16)
if uint32(i+8)<uint32(ay){goto a9
}
cO= *_i32(a,uint32(b)+20)
if 8<=cO{goto ba
}
cR=i
cS=1
bb:eG= *_i32(a,uint32(b)+24)
if cS|base.B2i32(cR!=ay)!=0{goto bc
}
cT=1
bd:if cT!=0{goto be
}
z:eH= *_i32(a,uint32(l1)+44)
bi=eH
goto ac
a9:fd= *_i64(a,uint32(b))
dW=32
dX=int64(uint64(fd)>>(uint(dW)%64))
*_i64(a,uint32(b))=dX
eD= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=eD-32
eE= *_i32(a,uint32(b)+8)
fe=int64(*_u32(a,uint32(eE+i)))
*_i32(a,uint32(b)+16)=i+4
*_i64(a,uint32(b))=fe<<(uint(dW)%64)|dX
goto z
ba:if uint32(ay)<uint32(i){goto bf
}
bf=ay
bg:az=i
aA=cO
bh:if az==bf{goto bi
}
ff= *_i64(a,uint32(b))
dY=int64(uint64(ff)>>8)
*_i64(a,uint32(b))=dY
eF= *_i32(a,uint32(b)+8)
fg=int64(*_u8(a,uint32(eF+az)))
bg=aA-8
*_i32(a,uint32(b)+20)=bg
bh=az+1
*_i32(a,uint32(b)+16)=bh
*_i64(a,uint32(b))=fg<<56|dY
if 15<aA{az=bh
aA=bg
goto bh
}
cP=bh
cQ=bg
bj:cR=cP
cS=base.B2i32(cQ<65)
goto bb
bf:bf=i
goto bg
bi:cP=bf
cQ=aA
goto bj
bc:cT=eG
goto bd
be: *_i64(a,uint32(b)+20)=4294967296
goto z
ad: *_i32(a,uint32(l2+g<<2))=j
if j!=0{goto bk
}
cV=S
bl:aE=g+1
bo=cV
goto u
bk:cV=j
goto bl
ae:cY=U
goto af
ah:d1=int64(uint64(d0)>>8)
*_i64(a,uint32(b))=d1
cZ=aB+U
eO= *_i32(a,uint32(b)+8)
fi=int64(*_u8(a,uint32(cZ+eO)))
c0=aC-8
*_i32(a,uint32(b)+20)=c0
c1=1
*_i32(a,uint32(b)+16)=cZ+c1
d2=fi<<56|d1
*_i64(a,uint32(b))=d2
if 15<aC{aB=aB+c1
aC=c0
d0=d2
goto ag
}
V=T
goto e
ai:d=S
goto aj
ak:bn=l2+g<<2
c3=aD
bm: *_i32(a,uint32(bn))=d
c4=c3-1
if c4!=0{bn=bn+4
c3=c4
goto bm
}
c5=g+aD
goto al
am:e=l2+c5<<2
c6=W-aD
bn: *_i32(a,uint32(e))=d
*_i32(a,uint32(e+28))=d
*_i32(a,uint32(e+24))=d
*_i32(a,uint32(e+20))=d
*_i32(a,uint32(e+16))=d
*_i32(a,uint32(e+12))=d
c7=8
*_i32(a,uint32(e+c7))=d
*_i32(a,uint32(e+4))=d
c8=c6-c7
if c8!=0{e=e+32
c6=c8
goto bn
}
goto an
aW: *_i32(a,uint32(l1))=3
goto o
ap:bw=0
h=Fn30193(m,1,16)
a=m.M
if h==bw{aa=bw
goto q
}
if bv<Z{goto bo
}
bx=bv
bp: *_i32(a,uint32(h)+12)=bx
aH=Fn30193(m,base.I64_extend_i32_s(bx),4)
a=m.M
*_i32(a,uint32(h))=aH
if aH==0{goto bq
}
*_i32(a,uint32(h)+8)=0
*_i32(a,uint32(h)+4)=aH
eX= *_i32(a,uint32(l3)+16)
*_i32(a,uint32(eX)+8)=h
*_i32(a,uint32(l3)+16)=h
dg=aH
goto aq
bo:bx=Z
goto bp
bq:Fn38023(m,h)
a=m.M
aa=bw
goto q
ar:eY=Fn30179(m,dg,br,l2,l0,bt)
a=m.M
goto p
as:aa=0
goto q
at: *_i32(a,uint32(l1))=3
bz=dh
goto v
}
func Fn30383(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,i,n,j,aq,ar,d,k,o,as,at,au,D,e,f,c int32
var E,g,F,G,l,av,H,aw,ax,I,ay,az,J,aA,aB,K int32
var aC,p,L,q,N,aD,O,aE,P,aF,r,Q,s,t,R,aG int32
var S,u,v,T,U,w,x,aH,V,b,W,X,aI,aJ,aK,aL int32
var aM,aN,aO,aP,y,Y,Z,aa,ab,ac,z,ad,ae,aQ,af,ag int32
var ah,A,ai,aR,aj,ak,al,aS,aT,am,B,aU,an,aV,aW,ao int32
var C,aX,ap,aY int32
h=0
i= *_i32(a,uint32(l0)+236)
n= *_i32(a,uint32(l1)+12)
j=base.I32_div_s(i,n)
aq= *_i32(a,uint32(l0)+232)
ar= *_i32(a,uint32(l1)+8)
d=base.I32_div_s(aq,ar)
k=j*d
o=base.I32_div_s(k,int32(2))
as= *_i32(a,uint32(l1)+28)
at= *_i32(a,uint32(l0)+332)
au= *_i32(a,uint32(at)+20)
if au!=0{goto c
}
D=3
d:e=as<<(uint(D)%32)
if i<=0{r=n
goto b
}
f= *_i32(a,uint32(l0)+28)
c=e*d-f
if c<=0{r=n
goto b
}
E=i&3
if 4<=uint32(i){goto e
}
L=h
f:q=l2+L<<2
N=E
g:if c!=0{goto h
}
i:P=N-1
if P!=0{q=q+4
N=P
goto g
}
j:aF= *_i32(a,uint32(l1)+12)
r=aF
b:if r<=0{goto a
}
if e==0{goto a
}
if 0<j{goto k
}
aW=base.I32_div_s(o,k)
ao=0
C=l3
l:if e!=0{goto m
}
n:ap=ao+1
aY= *_i32(a,uint32(l1)+12)
if ap<aY{ao=ap
C=C+4
goto l
}
a:return
c:D=h
goto d
e:g=l2
F=h
o:G=0
l=base.B2i32(c==G)
if l==G{goto p
}
q:if l==0{goto r
}
s:if l==0{goto t
}
u:if l==0{goto v
}
w:p=F+4
if i&2147483644!=p{g=g+16
F=p
goto o
}
if E==0{goto j
}
L=p
goto f
p:av= *_i32(a,uint32(g))
H=av+f
aw=int32(*_u8(a,uint32(H-1)))
base.MemoryFill(m,H,aw,c)
goto q
r:ax= *_i32(a,uint32(g+4))
I=ax+f
ay=int32(*_u8(a,uint32(I-1)))
base.MemoryFill(m,I,ay,c)
goto s
t:az= *_i32(a,uint32(g+8))
J=az+f
aA=int32(*_u8(a,uint32(J-1)))
base.MemoryFill(m,J,aA,c)
goto u
v:aB= *_i32(a,uint32(g+12))
K=aB+f
aC=int32(*_u8(a,uint32(K-1)))
base.MemoryFill(m,K,aC,c)
goto w
h:aD= *_i32(a,uint32(q))
O=aD+f
aE=int32(*_u8(a,uint32(O-1)))
base.MemoryFill(m,O,aE,c)
goto i
k:if 0<d{goto x
}
aT=base.I32_div_s(o,k)
am=0
B=l3
y:if e!=0{goto z
}
A:an=am+1
aV= *_i32(a,uint32(l1)+12)
if an<aV{am=an
B=B+4
goto y
}
goto a
x:Q=d&7
s=h
t=h
B:R=2
aG= *_i32(a,uint32(l3+t<<(uint(R)%32)))
S=0
u=S
v=aG
T=S
C:U=0
w=U
x=U
D:aH= *_i32(a,uint32(l2+s<<(uint(R)%32)+x<<2))
V=aH+u
if base.B2i32(uint32(d)<8)==0{goto E
}
ab=V
ac=w
F:z=ab
ad=ac
ae=Q
G:aQ=int32(*_u8(a,uint32(z)))
af=ad+aQ
ag=1
ah=ae-ag
if ah!=0{z=z+ag
ad=af
ae=ah
goto G
}
A=af
H:ai=x+1
if ai!=j{w=A
x=ai
goto D
}
aR=base.I32_div_s(A+o,k)
*_u8(a,uint32(v))=uint8(aR)
aj=1
ak=T+aj
if ak!=e{u=u+d
v=v+aj
T=ak
goto C
}
al=t+1
aS= *_i32(a,uint32(l1)+12)
if al<aS{s=j+s
t=al
goto B
}
goto a
E:b=V
W=w
X=d&2147483640
I:aI=int32(*_u8(a,uint32(b+7)))
aJ=int32(*_u8(a,uint32(b+6)))
aK=int32(*_u8(a,uint32(b+5)))
aL=int32(*_u8(a,uint32(b+4)))
aM=int32(*_u8(a,uint32(b+3)))
aN=int32(*_u8(a,uint32(b+2)))
aO=int32(*_u8(a,uint32(b+1)))
aP=int32(*_u8(a,uint32(b)))
y=aI+(aJ+(aK+(aL+(aM+(aN+(aO+(W+aP)))))))
Y=8
Z=b+Y
aa=X-Y
if aa!=0{b=Z
W=y
X=aa
goto I
}
if Q==0{A=y
goto H
}
ab=Z
ac=y
goto F
z:aU= *_i32(a,uint32(B))
base.MemoryFill(m,aU,aT,e)
goto A
m:aX= *_i32(a,uint32(C))
base.MemoryFill(m,aX,aW,e)
goto n
}
func Fn30578(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var an,ao,ap,b,aq,F,c,G,ar,as,n,at,au,av,aw,ax int32
var ay,o,H,I,az,p,aA,i,aB,J,aC,K,L,N,aD,O int32
var j,q,r,P,aE,aF,Q,s,k,l,t,R,u,S,T,U int32
var V,aG,aH,aI,v,f,d,e,h,aJ,aK,aL,aM,W,w,X int32
var aN,x,Y,Z,aa,ab,ac,aO,aP,aQ,aR,aS,ad,y,ae,af int32
var ag,z,A,B,ah,ai,C,D,E,aT,aU,aj,ak,al,am,aV int32
var g int32
var aW,aX int64
an=m.G0
ao=m.G4
if an-ao<65536{goto f
}
ap=m.G0
b=ap-32
m.G0=b
aq= *_i32(a,uint32(l0)+412)
F= *_i32(a,uint32(l0)+404)
c= *_i32(a,uint32(l0)+444)
G= *_i32(a,uint32(l0)+276)
if G==0{goto g
}
ar= *_i32(a,uint32(c)+48)
if ar!=0{i=G
goto c
}
as= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=0
n= *_i32(a,uint32(l0)+440)
at= *_i32(a,uint32(n)+24)
au=base.I32_div_s(as,int32(8))
*_i32(a,uint32(n)+24)=at+au
av= *_i32(a,uint32(n)+8)
aw=m.T0[av].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
if aw==0{g=0
goto a
}
ay= *_i32(a,uint32(l0)+328)
if 0<ay{goto h
}
i: *_i32(a,uint32(c)+28)=0
p= *_i32(a,uint32(l0)+276)
*_i32(a,uint32(c)+48)=p
aA= *_i32(a,uint32(l0)+416)
if aA!=0{i=p
goto c
}
*_i32(a,uint32(c)+16)=0
i=p
c:aB= *_i32(a,uint32(c)+16)
if aB==0{goto j
}
al=i
k:am=1
if al==0{g=am
goto a
}
aV= *_i32(a,uint32(c)+48)
*_i32(a,uint32(c)+48)=aV-1
g=am
a:m.G0=b+32
return g
f:base.Wasm_trap_unreachable()
for{}
g:i=0
goto c
b:return 0
h:o=c+32
H=0
l: *_i32(a,uint32(o))=0
I=H+1
az= *_i32(a,uint32(l0)+328)
if I<az{o=o+4
H=I
goto l
}
goto i
j:J= *_i32(a,uint32(c)+28)
if J!=0{goto m
}
*_i32(a,uint32(b)+28)=l0
aC= *_i32(a,uint32(l0)+24)
aW= *_i64(a,uint32(aC))
*_i64(a,uint32(b)+12)=aW
K= *_i32(a,uint32(c)+24)
L= *_i32(a,uint32(c)+20)
N= *_i32(a,uint32(l0)+400)
if N<=F{goto n
}
ah=K
ai=L
o:C=ah
D=ai
E=0
d: *_i32(a,uint32(c)+24)=C
*_i32(a,uint32(c)+20)=D
aT= *_i32(a,uint32(l0)+24)
aX= *_i64(a,uint32(b)+12)
*_i64(a,uint32(aT))=aX
aU= *_i32(a,uint32(l0)+276)
aj=aU
ak=E
p: *_i32(a,uint32(c)+28)=ak
al=aj
goto k
m:aj=i
ak=J-1
goto p
n:aD= *_i32(a,uint32(l1))
O= *_i32(a,uint32(c)+68)
j=K
q=L
r=N
q:if j<=7{goto r
}
k=j
l=q
s:t=8
R= *_i32(a,uint32(O+148+int32(uint32(l)>>(uint(k-t)%32))&255<<2))
u=R>>(uint(t)%32)
if t<u{S=k
T=l
U=u
goto e
}
v=R&255
f=l
d=k-u
t:e=int32(uint32(v)>>4)
h=v&15
if h!=0{goto u
}
if e!=15{goto v
}
z=r+15
A=d
B=f
w:if z<F{j=A
q=B
r=z+1
goto q
}
ah=A
ai=B
goto o
e:V=Fn30499(m,b+12,T,S,O,U)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
if V<0{g=0
goto a
}
aH= *_i32(a,uint32(b)+20)
aI= *_i32(a,uint32(b)+24)
v=V
f=aH
d=aI
goto t
r:P=0
aE=Fn30498(m,b+12,q,j,P)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
if aE==0{g=P
goto a
}
Q= *_i32(a,uint32(b)+20)
s= *_i32(a,uint32(b)+24)
if s<8{S=s
T=Q
U=1
goto e
}
k=s
l=Q
goto s
u:if d<h{goto x
}
W=d
w=f
y:X=e+r
aN= *_i32(a,uint32(X<<2)+uint32(_consts[161]))
x=1
Y= -1
Z=Y<<(uint(h)%32)
aa=W-h
ab=int32(int64(Z)^int64(Y))&int32(uint32(w)>>(uint(aa)%32))
if int32(uint32(ab)>>(uint(h-x)%32))!=0{goto z
}
ac=int32(int64(Z)|int64(x))
A:aO=(ac+ab)<<(uint(aq)%32)
*_u16(a,uint32(aD+aN<<(uint(x)%32)))=uint16(aO)
z=X
A=aa
B=w
goto w
x:aJ=Fn30498(m,b+12,f,d,h)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if aJ!=0{aL= *_i32(a,uint32(b)+20)
aM= *_i32(a,uint32(b)+24)
W=aM
w=aL
goto y
}
g=0
goto a
z:ac=0
goto A
v:if e==0{C=d
D=f
E=e
goto d
}
if d<e{goto B
}
ad=d
y=f
C:ae= -1
af=int32(int64(ae<<(uint(e)%32))^int64(ae))
ag=ad-e
C=ag
D=y
E=af&int32(uint32(y)>>(uint(ag)%32))+af
goto d
B:aP=Fn30498(m,b+12,f,d,e)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
if aP!=0{aR= *_i32(a,uint32(b)+20)
aS= *_i32(a,uint32(b)+24)
ad=aS
y=aR
goto C
}
g=0
goto a
}
func Fn30618(m*base.Module,l0 int32){a:=m.M
var g,b,t,u,v,w,x,y,z,A,B,C,D,E,F,G int32
var H,I,J,K,L,N,O,P,h,i,j,Q,k,R,l,S int32
var T,U,d,V,W,X,Y,Z,aa,n,c,ab,ac,ad,ae,af int32
var ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av int32
var aw,f,o,p,q,ax,r,ay,s,az,aA,aB,e,aC,aD,aE int32
var aF,aG,aH int32
g=0
for{b=l0+g
t=b+16
u= *_i32(a,uint32(t))
v=b+12
w= *_i32(a,uint32(v))
x=u+w
y=b+28
z= *_i32(a,uint32(y))
A= *_i32(a,uint32(b))
B=z+A
C=x+B
D=b+20
E= *_i32(a,uint32(D))
F=b+8
G= *_i32(a,uint32(F))
H=E+G
I=b+24
J= *_i32(a,uint32(I))
K=b+4
L= *_i32(a,uint32(K))
N=J+L
O=H+N
P=2
*_i32(a,uint32(t))=(C-O)<<(uint(P)%32)
*_i32(a,uint32(b))=(C+O)<<(uint(P)%32)
h=w-u
i=A-z
j=1024
Q=(h+i)*-7373+j
k=L-J
R=h+k
l=G-E
S=l+i
T=(R+S)*9633
U=T+R*-16069
d=11
*_i32(a,uint32(y))=(Q+h*2446+U)>>(uint(d)%32)
V=B-x
W=N-H
X=(V+W)*4433+j
*_i32(a,uint32(I))=(X+W*-15137)>>(uint(d)%32)
*_i32(a,uint32(F))=(X+V*6270)>>(uint(d)%32)
Y=(l+k)*-20995+j
Z=T+S*-3196
*_i32(a,uint32(D))=(Y+l*16819+Z)>>(uint(d)%32)
*_i32(a,uint32(v))=(Y+k*25172+U)>>(uint(d)%32)
*_i32(a,uint32(K))=(Q+i*12299+Z)>>(uint(d)%32)
aa=g+32
if aa!=256{g=aa
continue
}
break
break
}
n=0
for{c=l0+n
ab=c+128
ac= *_i32(a,uint32(ab))
ad=c+96
ae= *_i32(a,uint32(ad))
af=ac+ae
ag=c+224
ah= *_i32(a,uint32(ag))
ai= *_i32(a,uint32(c))
aj=ah+ai
ak=af+aj
al=c+160
am= *_i32(a,uint32(al))
an=c- -64
ao= *_i32(a,uint32(an))
ap=am+ao
aq=c+192
ar= *_i32(a,uint32(aq))
as=32
at=c+as
au= *_i32(a,uint32(at))
av=ar+au
aw=ap+av
f=2
*_i32(a,uint32(ab))=(ak-aw+f)>>(uint(f)%32)
*_i32(a,uint32(c))=(ak+aw+f)>>(uint(f)%32)
o=ae-ac
p=ai-ah
q=16384
ax=(o+p)*-7373+q
r=au-ar
ay=o+r
s=ao-am
az=s+p
aA=(ay+az)*9633
aB=aA+ay*-16069
e=15
*_i32(a,uint32(ag))=(ax+o*2446+aB)>>(uint(e)%32)
aC=aj-af
aD=av-ap
aE=(aC+aD)*4433+q
*_i32(a,uint32(aq))=(aE+aD*-15137)>>(uint(e)%32)
*_i32(a,uint32(an))=(aE+aC*6270)>>(uint(e)%32)
aF=(s+r)*-20995+q
aG=aA+az*-3196
*_i32(a,uint32(al))=(aF+s*16819+aG)>>(uint(e)%32)
*_i32(a,uint32(ad))=(aF+r*25172+aB)>>(uint(e)%32)
*_i32(a,uint32(at))=(ax+p*12299+aG)>>(uint(e)%32)
aH=n+4
if aH!=as{n=aH
continue
}
break
break
}
return
}
func Fn30659(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ae,af,ag,b,ah,ai,aj,w,ak,al,x,am,an,y,ao,ap int32
var aq,z,ar,A,as,at,c,g,B,h,C,i,au,av,D,E int32
var j,aw,F,k,ax,ay,G,az,aA,H,I,J,l,n,K,L int32
var aB,o,aC,N,aD,d,p,O,q,P,r,aE,aF,Q,R,s int32
var aG,S,t,aH,aI,T,aJ,aK,U,V,W,f,X,aL,aM,aN int32
var aO,Y,aP,aQ,Z,aR,e,u,aS,aa,ab,v,ac,aT,aU,ad int32
var aV,aW,aX int32
ae=m.G0
af=m.G4
if ae-af<65536{goto j
}
ag=m.G0
m.G0=ag-32
b=l2+l3
ah= *_i32(a,uint32(l1)+4)
if uint32(ah)<uint32(b){goto e
}
ai= *_i32(a,uint32(l1)+12)
if uint32(ai)<uint32(l3){goto e
}
aj= *_i32(a,uint32(l1))
if aj!=0{goto k
}
e:w= *_i32(a,uint32(l0))
*_i32(a,uint32(w)+20)=22
ak= *_i32(a,uint32(w))
m.T0[ak].(func(*base.Module,int32))(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
k:x= *_i32(a,uint32(l1)+24)
if uint32(x)<=uint32(l2){goto l
}
m:an= *_i32(a,uint32(l1)+40)
if an==0{goto n
}
o:aq= *_i32(a,uint32(l1)+36)
if aq!=0{goto p
}
q:l=0
n= *_i32(a,uint32(l1)+16)
K=b-n
if l<K{goto r
}
L=l
s:aB= *_i32(a,uint32(l1)+24)
if uint32(aB)<uint32(l2){goto t
}
o=L
u: *_i32(a,uint32(l1)+24)=o
if n<=0{goto b
}
aC= *_i32(a,uint32(l1)+8)
N=aC<<7
aD= *_i32(a,uint32(l1)+20)
d=l
p=aD
O=n
q=N*o
v:P=O-d
if p<P{goto w
}
r=P
x:aE= *_i32(a,uint32(l1)+28)
aF= *_i32(a,uint32(l1)+24)
Q=aF+d
R=aE-Q
if r<R{goto y
}
s=R
z:aG= *_i32(a,uint32(l1)+4)
S=aG-Q
if s<S{goto A
}
t=S
B:if t<=0{goto b
}
aH= *_i32(a,uint32(l1))
aI= *_i32(a,uint32(aH+d<<2))
T=t*N
aJ= *_i32(a,uint32(l1)+48)
m.T0[aJ].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,l1+48,aI,q,T)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
U= *_i32(a,uint32(l1)+20)
V=U+d
W= *_i32(a,uint32(l1)+16)
if V<W{d=V
p=U
O=W
q=T+q
goto v
}
b:f= *_i32(a,uint32(l1)+28)
if uint32(b)<=uint32(f){goto c
}
if uint32(f)<uint32(l2){goto C
}
if l4!=0{Z=f
goto f
}
aN= *_i32(a,uint32(l1)+32)
if aN!=0{e=f
goto d
}
D:Y= *_i32(a,uint32(l0))
*_i32(a,uint32(Y)+20)=22
aP= *_i32(a,uint32(Y))
m.T0[aP].(func(*base.Module,int32))(m,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
g:aV= *_i32(a,uint32(l1))
aW= *_i32(a,uint32(l1)+24)
aX=m.G0
m.G0=aX+32
return aV+(l2-aW)<<2
j:base.Wasm_trap_unreachable()
for{}
a:return 0
l:am= *_i32(a,uint32(l1)+16)
if uint32(b)<=uint32(am+x){goto b
}
goto m
n:y= *_i32(a,uint32(l0))
*_i32(a,uint32(y)+20)=69
ao= *_i32(a,uint32(y))
m.T0[ao].(func(*base.Module,int32))(m,l0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto o
p:z= *_i32(a,uint32(l1)+16)
if z<=0{goto h
}
ar= *_i32(a,uint32(l1)+8)
A=ar<<7
as= *_i32(a,uint32(l1)+24)
at= *_i32(a,uint32(l1)+20)
c=0
g=at
B=z
h=A*as
E:C=B-c
if g<C{goto F
}
i=C
G:au= *_i32(a,uint32(l1)+28)
av= *_i32(a,uint32(l1)+24)
D=av+c
E=au-D
if i<E{goto H
}
j=E
I:aw= *_i32(a,uint32(l1)+4)
F=aw-D
if j<F{goto J
}
k=F
K:if k<=0{goto h
}
ax= *_i32(a,uint32(l1))
ay= *_i32(a,uint32(ax+c<<2))
G=k*A
az= *_i32(a,uint32(l1)+52)
m.T0[az].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,l1+48,ay,h,G)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
H= *_i32(a,uint32(l1)+20)
I=H+c
J= *_i32(a,uint32(l1)+16)
if I<J{c=I
g=H
B=J
h=G+h
goto E
}
h: *_i32(a,uint32(l1)+36)=0
goto q
F:i=g
goto G
H:j=i
goto I
J:k=j
goto K
r:L=K
goto s
t:o=l2
goto u
w:r=p
goto x
y:s=r
goto z
A:t=s
goto B
i: *_i32(a,uint32(l1)+36)=1
goto g
c:if l4==0{goto g
}
goto i
d:u= *_i32(a,uint32(l1)+24)
if uint32(b-u)<=uint32(e-u){goto c
}
aS= *_i32(a,uint32(l1)+8)
aa=aS<<7
ab=2
v=e<<(uint(ab)%32)-u<<(uint(ab)%32)
ac=b-e
L:aT= *_i32(a,uint32(l1))
aU= *_i32(a,uint32(aT+v))
if aa!=0{goto M
}
N:ad=ac-1
if ad!=0{v=v+4
ac=ad
goto L
}
goto c
f: *_i32(a,uint32(l1)+28)=b
aR= *_i32(a,uint32(l1)+32)
if aR==0{goto i
}
e=Z
goto d
O:aO= *_i32(a,uint32(l1)+32)
if aO!=0{e=l2
goto d
}
goto D
C:if l4==0{goto O
}
X= *_i32(a,uint32(l0))
*_i32(a,uint32(X)+20)=22
aL= *_i32(a,uint32(X))
m.T0[aL].(func(*base.Module,int32))(m,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Z=l2
goto f
M:base.MemoryFill(m,aU,int32(0),aa)
goto N
}
func Fn30668(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,aK,aL,L,N,O,c,aM,d,e,P,Q,f,k,l,R int32
var n,aN,aO,S,T,o,aP,U,p,aQ,aR,V,aS,aT,W,X int32
var Y,Z,g,q,r,aa,s,aU,aV,ab,ac,t,aW,ad,u,aX int32
var aY,ae,aZ,a0,af,ag,ah,v,ai,aj,w,h,x,ak,y,a1 int32
var a2,al,am,z,a3,an,A,a4,a5,ao,a6,a7,ap,aq,ar,as int32
var B,i,C,at,D,a8,a9,au,av,E,ba,aw,F,bb,bc,ax int32
var bd,be,ay,az,aA,aB,G,j,H,aC,I,bf,bg,aD,aE,J int32
var bh,aF,K,bi,bj,aG,bk,bl,aH,aI,aJ int32
b= *_i32(a,uint32(l1)+16)
if b<=0{goto a
}
aK= *_i32(a,uint32(l1)+8)
aL= *_i32(a,uint32(l0)+16)
if aL!=0{goto c
}
L=56
d:N= *_i32(a,uint32(l0+L))
O=base.B2i32(8<N)
c=aK<<(uint(O)%32)
aM= *_i32(a,uint32(l1)+24)
d=c*aM
e=l1+48
if O==0{goto e
}
v= *_i32(a,uint32(l1)+20)
if uint32(N)<=12{goto f
}
if l2!=0{goto g
}
aB=b
G=v
j=0
H=d
h:aC=aB-j
if G<aC{goto i
}
I=aC
j:bf= *_i32(a,uint32(l1)+28)
bg= *_i32(a,uint32(l1)+24)
aD=bg+j
aE=bf-aD
if I<aE{goto k
}
J=aE
l:bh= *_i32(a,uint32(l1)+4)
aF=bh-aD
if J<aF{goto m
}
K=aF
n:if K<=0{goto a
}
bi= *_i32(a,uint32(l1))
bj= *_i32(a,uint32(bi+j<<2))
aG=K*c
bk= *_i32(a,uint32(l1)+48)
m.T0[bk].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,e,bj,H,aG)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
aH= *_i32(a,uint32(l1)+20)
aI=aH+j
aJ= *_i32(a,uint32(l1)+16)
if aI<aJ{aB=aJ
G=aH
j=aI
H=aG+H
goto h
}
a:return
c:L=212
goto d
e:P= *_i32(a,uint32(l1)+20)
if l2!=0{goto o
}
Z=b
g=0
q=P
r=d
p:aa=Z-g
if q<aa{goto q
}
s=aa
r:aU= *_i32(a,uint32(l1)+28)
aV= *_i32(a,uint32(l1)+24)
ab=aV+g
ac=aU-ab
if s<ac{goto s
}
t=ac
t:aW= *_i32(a,uint32(l1)+4)
ad=aW-ab
if t<ad{goto u
}
u=ad
v:if u<=0{goto a
}
aX= *_i32(a,uint32(l1))
aY= *_i32(a,uint32(aX+g<<2))
ae=u*c
aZ= *_i32(a,uint32(l1)+48)
m.T0[aZ].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,e,aY,r,ae)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
af= *_i32(a,uint32(l1)+20)
ag=af+g
ah= *_i32(a,uint32(l1)+16)
if ag<ah{Z=ah
g=ag
q=af
r=ae+r
goto p
}
goto a
o:Q=b
f=0
k=P
l=d
w:R=Q-f
if k<R{goto x
}
n=R
y:aN= *_i32(a,uint32(l1)+28)
aO= *_i32(a,uint32(l1)+24)
S=aO+f
T=aN-S
if n<T{goto z
}
o=T
A:aP= *_i32(a,uint32(l1)+4)
U=aP-S
if o<U{goto B
}
p=U
C:if p<=0{goto a
}
aQ= *_i32(a,uint32(l1))
aR= *_i32(a,uint32(aQ+f<<2))
V=p*c
aS= *_i32(a,uint32(l1)+52)
m.T0[aS].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,e,aR,l,V)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
W= *_i32(a,uint32(l1)+20)
X=W+f
Y= *_i32(a,uint32(l1)+16)
if X<Y{Q=Y
f=X
k=W
l=V+l
goto w
}
goto a
x:n=k
goto y
z:o=n
goto A
B:p=o
goto C
b:return
q:s=q
goto r
s:t=s
goto t
u:u=t
goto v
f:if l2!=0{goto D
}
ai=48
E:aj=b
w=v
h=0
x=d
F:ak=aj-h
if w<ak{goto G
}
y=ak
H:a1= *_i32(a,uint32(l1)+28)
a2= *_i32(a,uint32(l1)+24)
al=a2+h
am=a1-al
if y<am{goto I
}
z=am
J:a3= *_i32(a,uint32(l1)+4)
an=a3-al
if z<an{goto K
}
A=an
L:if A<=0{goto a
}
a4= *_i32(a,uint32(l1))
a5= *_i32(a,uint32(a4+h<<2))
ao=A*c
a6= *_i32(a,uint32(l1+ai))
m.T0[a6].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,e,a5,x,ao)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
ap= *_i32(a,uint32(l1)+20)
aq=ap+h
ar= *_i32(a,uint32(l1)+16)
if aq<ar{aj=ar
w=ap
h=aq
x=ao+x
goto F
}
goto a
D:ai=52
goto E
G:y=w
goto H
I:z=y
goto J
K:A=z
goto L
g:as=b
B=v
i=0
C=d
M:at=as-i
if B<at{goto N
}
D=at
O:a8= *_i32(a,uint32(l1)+28)
a9= *_i32(a,uint32(l1)+24)
au=a9+i
av=a8-au
if D<av{goto P
}
E=av
Q:ba= *_i32(a,uint32(l1)+4)
aw=ba-au
if E<aw{goto R
}
F=aw
S:if F<=0{goto a
}
bb= *_i32(a,uint32(l1))
bc= *_i32(a,uint32(bb+i<<2))
ax=F*c
bd= *_i32(a,uint32(l1)+52)
m.T0[bd].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,e,bc,C,ax)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
ay= *_i32(a,uint32(l1)+20)
az=ay+i
aA= *_i32(a,uint32(l1)+16)
if az<aA{as=aA
B=ay
i=az
C=ax+C
goto M
}
goto a
N:D=B
goto O
P:E=D
goto Q
R:F=E
goto S
i:I=G
goto j
k:J=I
goto l
m:K=J
goto n
}
func Fn30720(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,K,L,b,N,u,O,P,Q,R,v,S,T,U,k,h int32
var w,x,V,W,X,Y,c,l,Z,aa,ab,ac,y,z,ad,ae int32
var A,af,B,e,n,i,ag,ah,C,o,D,p,E,ai,aj,f int32
var ak,F,al,am,g,j,q,an,r,ao,ap,aq,s,ar,as,at int32
var au,G,av,H,aw,ax,t,ay,I,az int32
var d int64
J=m.G0
K=m.G4
if J-K<65536{goto h
}
L=m.G0
m.G0=L-32
b= *_i32(a,uint32(l0)+444)
N= *_i32(a,uint32(l0)+276)
if N!=0{goto i
}
j:af= *_i32(a,uint32(b)+28)
if af== -1{goto b
}
B= *_i32(a,uint32(l1))
e= *_i32(a,uint32(l0)+404)
if e<=0{o=e
goto d
}
n=e<<2+25722816
i=e
k:ag= *_i32(a,uint32(n))
ah=int32(*_u16(a,uint32(B+ag<<1)))
if ah!=0{o=i
goto d
}
C=1
if C<i{n=n-4
i=i-C
goto k
}
o=0
d:D= *_i32(a,uint32(l0)+400)
if e<D{goto b
}
p= *_i32(a,uint32(l0)+412)
E=int32(1)<<(uint(p)%32)
ai= *_i32(a,uint32(l0)+332)
aj= *_i32(a,uint32(ai)+24)
f=D
l:ak= *_i32(a,uint32(b+aj<<2+132))
F=ak+f*3
if o<f{goto m
}
n:g=f
j=F-1
q=f<<2+25722816
o:an= *_i32(a,uint32(q))
r=B+an<<1
ao=int32(*_u16(a,uint32(r)))
if ao!=0{goto p
}
ar=Fn30722(m,l0,j-1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto q
}
av= *_i32(a,uint32(l0)+404)
if g<av{g=g+1
j=j+3
q=q+4
goto o
}
H= *_i32(a,uint32(l0))
*_i32(a,uint32(H)+20)=126
aw= *_i32(a,uint32(H)+4)
m.T0[aw].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(b)+28)= -1
I=1
r:az=m.G0
m.G0=az+32
return I
h:base.Wasm_trap_unreachable()
for{}
i:u= *_i32(a,uint32(b)+64)
if u!=0{goto s
}
O= *_i32(a,uint32(l0)+440)
P= *_i32(a,uint32(O)+8)
Q=m.T0[P].(func(*base.Module,int32)int32)(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto t
}
u:U= *_i32(a,uint32(l0)+328)
if 0<U{goto v
}
w: *_i32(a,uint32(b)+28)= -16
*_i64(a,uint32(b)+20)=0
ae= *_i32(a,uint32(l0)+276)
A=ae
x: *_i32(a,uint32(b)+64)=A-1
goto j
s:A=u
goto x
a:return 0
t:v= *_i32(a,uint32(l0))
*_i32(a,uint32(v)+20)=24
S= *_i32(a,uint32(v))
m.T0[S].(func(*base.Module,int32))(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto u
v:k=l0+332
h=b+48
w=0
y:x= *_i32(a,uint32(k))
V= *_i32(a,uint32(l0)+220)
if V!=0{goto z
}
A:Y= *_i32(a,uint32(x)+20)
c= *_i32(a,uint32(b+68+Y<<2))
d=0
*_i64(a,uint32(c)+56)=d
*_i64(a,uint32(c)+48)=d
*_i64(a,uint32(c)+40)=d
*_i64(a,uint32(c)+32)=d
*_i64(a,uint32(c)+24)=d
*_i64(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=d
*_i64(a,uint32(c))=d
l=0
*_i32(a,uint32(h))=l
*_i32(a,uint32(h-16))=l
Z= *_i32(a,uint32(l0)+220)
if Z==l{goto e
}
aa= *_i32(a,uint32(l0)+400)
if aa==0{goto f
}
e:ab= *_i32(a,uint32(x)+24)
ac= *_i32(a,uint32(b+132+ab<<2))
base.MemoryFill(m,ac,int32(0),int32(256))
f:y=4
z=w+1
ad= *_i32(a,uint32(l0)+328)
if z<ad{k=k+y
h=h+y
w=z
goto y
}
goto w
z:W= *_i32(a,uint32(l0)+400)
if W!=0{goto e
}
X= *_i32(a,uint32(l0)+408)
if X!=0{goto f
}
goto A
b:I=1
goto r
m:al=Fn30722(m,l0,F-3)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{goto b
}
goto n
g:ay= *_i32(a,uint32(l0)+404)
if g<ay{f=g+1
goto l
}
goto b
c: *_u16(a,uint32(r))=uint16(t)
goto g
B:t=int32(int64(E)+int64(s))
goto c
p:ap=Fn30722(m,l0,j)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{goto g
}
s=int32(*_i16(a,uint32(r)))
if 0<=s{goto B
}
t=int32(int64(s)+int64(int32(65535)<<(uint(p)%32)))
goto c
q:at=Fn30722(m,l0,b+196)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{goto C
}
G=E
D:t=G
goto c
C:G=int32(-1)<<(uint(p)%32)
goto D
}
func Fn32160(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var E,F,G,H,t,h,I,J,K,g,u,b,v,L,N,O int32
var P,Q,R,S,T,U,i,j,k,w,l,c,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,e,d,f,aj,x,ak int32
var al,y,am,z,n,an,ao,o,ap,aq,A,ar,as,p,B,C int32
var D,at int32
var q,r,s int64
E=m.G0
F=m.G4
if E-F<65536{goto i
}
G=m.G0
m.G0=G-32
H= *_i32(a,uint32(l2))
if 0<H{goto d
}
t=l1-347997
h=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(base.F64_mul(base.F64_convert_i32_s(t),float64(25920)),float64(765433))),float64(19)),float64(234)),float64(235))),float64(1)))
I=Fn32157(m,h,l2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l2))
if 0<K{goto d
}
g=h
u=I
q=base.I64_extend_i32_s(h)*12+17
j:b=t-u
if b<=0{goto k
}
P=Fn32157(m,g+1,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn32157(m,g,l2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l2))
if 0<T{goto d
}
r=base.I64_rem_s(q,int64(19))
if r<0{goto l
}
s=12
m:U=base.B2i32(r<s)
if r<s{goto n
}
i=25844192
o:j=P-R
if 380<j{goto p
}
k=j
q:if k==355{goto r
}
w=1
s:if k!=353{goto t
}
l=0
u:c=i+l<<1
V=int32(*_i16(a,uint32(c)))
if b<=V{goto f
}
W=int32(*_i16(a,uint32(c+6)))
if b<=W{d=1
f=0
goto b
}
X=int32(*_i16(a,uint32(c+12)))
if b<=X{goto v
}
Y=int32(*_i16(a,uint32(c+18)))
if b<=Y{goto w
}
Z=int32(*_i16(a,uint32(c+24)))
if b<=Z{goto x
}
aa=int32(*_i16(a,uint32(c+30)))
if b<=aa{goto y
}
ab=int32(*_i16(a,uint32(c+36)))
if b<=ab{goto z
}
ac=int32(*_i16(a,uint32(c+42)))
if b<=ac{e=7
goto c
}
ad=int32(*_i16(a,uint32(c+48)))
if b<=ad{e=8
goto c
}
ae=int32(*_i16(a,uint32(c+54)))
if b<=ae{e=9
goto c
}
af=int32(*_i16(a,uint32(c+60)))
if b<=af{e=10
goto c
}
ag=int32(*_i16(a,uint32(c+66)))
if b<=ag{e=11
goto c
}
ah=int32(*_i16(a,uint32(c+72)))
if b<=ah{e=12
goto c
}
ai=int32(*_i16(a,uint32(c+78)))
if ai<b{goto f
}
e=13
c:d=e
f=U
b:aj=1
*_u8(a,uint32(l0)+100)=uint8(aj)
x=0
*_i32(a,uint32(l0)+4)=x
ak= *_i32(a,uint32(l0))
al= *_i32(a,uint32(ak)+152)
y=m.T0[al].(func(*base.Module,int32,int32,int32)int32)(m,l0,19,x)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
z=1
n=d-z
an=int32(*_i16(a,uint32(i+n*6+l<<(uint(z)%32))))
if y<=g{o=g
goto g
}
ao=int32(*_u8(a,uint32(l0)+140))
if int32(uint32(ao)>>4)&1!=0{o=y
goto g
}
*_i32(a,uint32(l2))=1
e:at=m.G0
m.G0=at+32
return
i:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(l2))=1
goto e
d:goto e
a:return
k:v=g-1
L=Fn32157(m,v,l2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l2))
if O<=0{g=v
u=L
q=q-12
goto j
}
goto d
l:s= -7
goto m
n:i=25844288
goto o
p:k=j-30
goto q
r:w=2
goto s
t:l=w
goto u
v:d=2
f=0
goto b
w:d=3
f=0
goto b
x:d=4
f=0
goto b
y:d=5
f=0
goto b
z:d=6
f=0
goto b
g:ap= *_i32(a,uint32(l0))
aq= *_i32(a,uint32(ap)+152)
A=m.T0[aq].(func(*base.Module,int32,int32,int32)int32)(m,l0,19,3)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if o<=A{p=o
goto h
}
as=int32(*_u8(a,uint32(l0)+140))
if int32(uint32(as)>>4)&1!=0{p=A
goto h
}
*_i32(a,uint32(l2))=1
goto e
h: *_i32(a,uint32(l0)+8)=p
B=1
*_u8(a,uint32(l0)+119)=uint8(B)
*_i32(a,uint32(l0)+80)=p
*_u8(a,uint32(l0)+123)=uint8(B)
C=257
*_u16(a,uint32(l0)+101)=uint16(C)
*_i32(a,uint32(l0)+12)=n
*_i32(a,uint32(l0)+24)=b-an
*_u16(a,uint32(l0)+105)=uint16(C)
*_i32(a,uint32(l0)+28)=b
if f!=0{goto A
}
D=n
B: *_i32(a,uint32(l0)+96)=D
goto d
A:D=d-2
goto B
}
func Fn32303(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,t,aj,bk,u,v,e,ak,h,w,bl,al,i,am,x int32
var bm,bn,y,z,A,an,ao,ap,aq,ar,as,at,B,j,au,av int32
var aw,ax,C,D,E,F,ay,az,aA,G,H,f,aB,aC,k,I int32
var bo,aD,l,aE,J,bp,bq,K,L,N,aF,aG,aH,aI,aJ,aK int32
var aL,O,n,aM,aN,aO,aP,P,Q,R,b,br,aQ,bs,bt,o int32
var S,bu,bv,aR,bw,aS,bx,aT,aU,T,aV,by,aW,bz,bA,U int32
var aX,bB,bC,bD,bE,bF,aY,aZ,a0,V,a1,bG,W,X,g,a2 int32
var p,Y,bH,a3,q,a4,Z,bI,bJ,aa,ab,ac,a5,a6,a7,a8 int32
var a9,ba,bb,ad,r,bc,bd,be,bf,ae,af,ag,ah,bK,bL,bg int32
var bh,s,ai,bi,bj int64
c=m.G0
d=c+ -64
m.G0=d
t=c+ -24
aj=8420285
*_i32(a,uint32(t))=aj
bk=Fn37997(m,aj)
a=m.M
*_i32(a,uint32(t)+4)=bk
bh= *_i64(a,uint32(t))
u=24
v=0
e:e=c+ -8
ak=2
h=base.I32_div_s(u+v,ak)
w= *_i32(a,uint32(h<<(uint(ak)%32))+uint32(_consts[162]))
*_i32(a,uint32(e))=w
if w==0{goto f
}
bl=Fn37997(m,w)
a=m.M
*_i32(a,uint32(e)+4)=bl
g: *_i64(a,uint32(d)+24)=bh
*_i64(a,uint32(d)+48)=bh
al=c+ -40
i=0
am= *_i32(a,uint32(al)+4)
x= *_i32(a,uint32(e)+4)
if i<x{goto h
}
av=i
i:if av<am{goto j
}
aw=i
k:ax=aw
l:C=ax
m:if C<0{goto n
}
if C==0{F=h
goto o
}
D=h
E=v
p:if E<D{u=D
v=E
goto e
}
F= -1
o: *_u8(a,uint32(l0)+10)=uint8(F)
s= *_i64(a,uint32(l1))
ay=F<<24>>22
az= *_i32(a,uint32(ay)+uint32(_consts[163]))
aA= *_i32(a,uint32(ay)+uint32(_consts[164]))
if aA<=az{goto b
}
G=az
H=aA
q:f=c+ -8
aB=G+H
aC=2
k=base.I32_div_s(aB,aC)
I= *_i32(a,uint32(k<<(uint(aC)%32))+uint32(_consts[165]))
*_i32(a,uint32(f))=I
if I==0{goto r
}
bo=Fn37997(m,I)
a=m.M
*_i32(a,uint32(f)+4)=bo
s: *_i64(a,uint32(d)+16)=s
*_i64(a,uint32(d)+48)=s
aD=c+ -48
l=0
aE= *_i32(a,uint32(aD)+4)
J= *_i32(a,uint32(f)+4)
if l<J{goto t
}
aN=l
u:if aN<aE{goto v
}
aO=l
w:aP=aO
x:P=aP
y:if P<0{goto z
}
if P==0{goto A
}
Q=G
R=k
B:if Q<R{G=Q
H=R
goto q
}
b:b=Fn34278(m,64)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if b!=0{goto C
}
*_i32(a,uint32(l0)+4)=0
D:bF=int32(*_i8(a,uint32(l0)+10))
aY=bF<<2
aZ= *_i32(a,uint32(aY)+uint32(_consts[164]))
a0= *_i32(a,uint32(aY)+uint32(_consts[163]))
V=c+ -32
a1=25852199
*_i32(a,uint32(V))=a1
bG=Fn37997(m,a1)
a=m.M
*_i32(a,uint32(V)+4)=bG
if a0<aZ{goto E
}
F:ah= -1
c:bK=int32(*_i8(a,uint32(l0)+10))
bL= *_i32(a,uint32(bK<<2)+uint32(_consts[163]))
bg=ah-bL
G: *_u16(a,uint32(l0)+8)=uint16(bg)
m.G0=d- -64
return
f: *_i32(a,uint32(e)+4)=0
goto g
h:bm= *_i32(a,uint32(al))
bn= *_i32(a,uint32(e))
y=am
z=bm
A=bn
an=i
ao=x
H:if y==0{goto I
}
ap=int32(*_u8(a,uint32(A)))
aq=base.I32_extend8_s(ap)
ar=int32(*_u8(a,uint32(z)))
as=base.I32_extend8_s(ar)
if as<aq{goto J
}
at=an
K:if aq<as{goto L
}
B=at
M:if ap!=ar{ax=B
goto l
}
j=1
au=ao-j
if au!=0{y=y-j
z=z+j
A=A+j
an=B
ao=au
goto H
}
av=x
goto i
I:C=1
goto m
J:at=1
goto K
L:B= -1
goto M
j:aw= -1
goto k
n:D=u
E=h+1
goto p
A:if 1<uint32(aB+3){ah=k
goto c
}
goto b
r: *_i32(a,uint32(f)+4)=0
goto s
t:bp= *_i32(a,uint32(aD))
bq= *_i32(a,uint32(f))
K=aE
L=bp
N=bq
aF=l
aG=J
N:if K==0{goto O
}
aH=int32(*_u8(a,uint32(N)))
aI=base.I32_extend8_s(aH)
aJ=int32(*_u8(a,uint32(L)))
aK=base.I32_extend8_s(aJ)
if aK<aI{goto P
}
aL=aF
Q:if aI<aK{goto R
}
O=aL
S:if aH!=aJ{aP=O
goto x
}
n=1
aM=aG-n
if aM!=0{K=K-n
L=L+n
N=N+n
aF=O
aG=aM
goto N
}
aN=J
goto u
O:P=1
goto y
P:aL=1
goto Q
R:O= -1
goto S
v:aO= -1
goto w
z:Q=k+1
R=H
goto B
a:return
C:ai=0
*_i64(a,uint32(b)+56)=ai
aQ=0
*_i32(a,uint32(b)+52)=aQ
*_u8(a,uint32(b)+16)=uint8(aQ)
*_i32(a,uint32(b)+12)=8
*_i64(a,uint32(b))=ai
*_i32(a,uint32(b)+8)=b+20
bi=int64(uint64(s)>>32)
if bi==ai{goto T
}
Fn33742(m,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
o=base.I32_wrap_i64(bi)
S=Fn34278(m,o+1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(b)+52)=S
if S==0{goto d
}
if o!=0{goto U
}
V:bv= *_i32(a,uint32(b)+52)
aR=0
*_u8(a,uint32(bv+o))=uint8(aR)
bw= *_i32(a,uint32(b)+52)
if bw==aR{goto d
}
W: *_i32(a,uint32(l0)+4)=b
bg=65535
goto G
d: *_i32(a,uint32(l0)+4)=b
aS=0
Fn33742(m,aS)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
aT= *_i32(a,uint32(b)+4)
if 0<aT{goto X
}
Y:bB=int32(*_u8(a,uint32(b)+16))
if bB!=0{goto Z
}
aa:Fn33742(m,b)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
goto D
T:Fn33742(m,0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(b)+52)=0
goto W
U:base.MemoryCopy(m,S,base.I32_wrap_i64(s),o)
goto V
X:aU=0
T=aS
aV=aT
ab:by= *_i32(a,uint32(b)+8)
aW= *_i32(a,uint32(by+T))
if aW!=0{goto ac
}
U=aV
ad:aX=aU+1
if aX<U{aU=aX
T=T+4
aV=U
goto ab
}
goto Y
ac:Fn33742(m,aW)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(b)+4)
U=bA
goto ad
Z:bC= *_i32(a,uint32(b)+8)
Fn34280(m,bC)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto aa
E:bj= *_i64(a,uint32(V))
W=a0
X=aZ
ae:g=c+ -8
a2=2
p=base.I32_div_s(W+X,a2)
Y= *_i32(a,uint32(p<<(uint(a2)%32))+uint32(_consts[165]))
*_i32(a,uint32(g))=Y
if Y==0{goto af
}
bH=Fn37997(m,Y)
a=m.M
*_i32(a,uint32(g)+4)=bH
ag: *_i64(a,uint32(d)+8)=bj
*_i64(a,uint32(d)+48)=bj
a3=c+ -56
q=0
a4= *_i32(a,uint32(a3)+4)
Z= *_i32(a,uint32(g)+4)
if q<Z{goto ah
}
bd=q
ai:if bd<a4{goto aj
}
be=q
ak:bf=be
al:ae=bf
am:if ae<0{goto an
}
if ae==0{ah=p
goto c
}
af=W
ag=p
ao:if af<ag{W=af
X=ag
goto ae
}
goto F
af: *_i32(a,uint32(g)+4)=0
goto ag
ah:bI= *_i32(a,uint32(a3))
bJ= *_i32(a,uint32(g))
aa=a4
ab=bI
ac=bJ
a5=q
a6=Z
ap:if aa==0{goto aq
}
a7=int32(*_u8(a,uint32(ac)))
a8=base.I32_extend8_s(a7)
a9=int32(*_u8(a,uint32(ab)))
ba=base.I32_extend8_s(a9)
if ba<a8{goto ar
}
bb=a5
as:if a8<ba{goto at
}
ad=bb
au:if a7!=a9{bf=ad
goto al
}
r=1
bc=a6-r
if bc!=0{aa=aa-r
ab=ab+r
ac=ac+r
a5=ad
a6=bc
goto ap
}
bd=Z
goto ai
aq:ae=1
goto am
ar:bb=1
goto as
at:ad= -1
goto au
aj:be= -1
goto ak
an:af=p+1
ag=X
goto ao
}
func Fn32316(m*base.Module,l0 int32)int32{a:=m.M
var am,an,ao,p,ap,aq,f,b,ar,x,as,at,y,g,au,q int32
var av,h,i,z,c,aw,e,d,ax,A,ay,az,B,C,r,s int32
var aA,aB,D,E,F,aC,G,aD,H,aE,I,aF,J,aG,aH,aI int32
var K,L,N,aJ,O,P,Q,R,S,aK,T,j,t,aL,U,k int32
var V,aM,aN,W,aO,aP,aQ,aR,X,Y,aS,aT,aU,aV,Z,aa int32
var ab,aW,ac,ad,ae,af,ag,aX,ah,l,u,aY,ai,n,aZ,a0 int32
var a1,a2,aj,a3,v,ak,al,a4,a5,a6,a7,w,a8 int32
var o int64
_=as
am=m.G0
an=m.G4
if am-an<65536{goto g
}
ao=m.G0
m.G0=ao-32
p=Fn34278(m,284)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if p!=0{goto h
}
i:a8=m.G0
m.G0=a8+32
return p
g:base.Wasm_trap_unreachable()
for{}
a:return 0
h:aq=m.G0
f=aq-16
m.G0=f
b=Fn32062(m,p,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(b))=25852304
x=76
as=Fn34402(m,b+x,l0+x)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
y=112
g=Fn34474(m,b+y,l0+y)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
q=0
*_i32(a,uint32(b)+228)=q
o=0
*_i64(a,uint32(b)+220)=o
*_i64(a,uint32(b)+212)=o
av=int32(*_u8(a,uint32(l0)+232))
*_i64(a,uint32(b)+236)=o
*_u8(a,uint32(b)+232)=uint8(av)
*_i64(a,uint32(b)+244)=o
h=b+252
*_i32(a,uint32(h)+12)=q
*_i32(a,uint32(h)+8)=q
*_i32(a,uint32(h)+4)=b
*_i32(a,uint32(h))=25852656
i=b+268
*_i32(a,uint32(i)+12)=1
*_i32(a,uint32(i)+8)=0
*_i32(a,uint32(i)+4)=b
*_i32(a,uint32(i))=25852656
z=0
*_i32(a,uint32(f)+12)=z
c=f+12
aw=m.G0
e=aw-16
m.G0=e
d= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(b)+224)=d
if d<=z{goto d
}
ax= *_i32(a,uint32(c))
if 0<ax{goto b
}
A= *_i32(a,uint32(b)+228)
if d<=A{goto j
}
az= *_i32(a,uint32(b)+220)
B=A<<1
if B<d{goto k
}
C=B
l:if uint32(d)<10{goto m
}
r=C
n:s=Fn34279(m,az,r<<2)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if s==0{goto o
}
*_i32(a,uint32(b)+228)=r
*_i32(a,uint32(b)+220)=s
aB= *_i32(a,uint32(b)+224)
D=aB
E=s
p:F=D<<2
if F==0{goto d
}
aC= *_i32(a,uint32(l0)+220)
base.MemoryCopy(m,E,aC,F)
d:G= *_i32(a,uint32(b)+244)
if G!=0{goto q
}
r:H= *_i32(a,uint32(b)+248)
if H!=0{goto s
}
t:I= *_i32(a,uint32(l0)+244)
if I==0{goto c
}
aF= *_i32(a,uint32(b)+244)
if aF!=0{goto u
}
J=Fn35240(m,20423,20424,20874,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(b)+244)=J
aH= *_i32(a,uint32(c))
if 0<aH{goto b
}
*_i32(a,uint32(J)+20)=20621
aI= *_i32(a,uint32(l0)+244)
K=aI
v:L= *_i32(a,uint32(K)+24)
*_i32(a,uint32(e)+12)= -1
if L<=0{goto c
}
N=L
w:aJ= *_i32(a,uint32(c))
if 0<aJ{goto c
}
O= *_i32(a,uint32(l0)+244)
P=e+12
Q= *_i32(a,uint32(P))
R=Q+1
S= *_i32(a,uint32(O)+28)
if S<=R{goto x
}
aK= *_i32(a,uint32(O))
T=12
j=aK+Q*T+T
t=R
y:aL= *_i32(a,uint32(j))
if 0<=aL{goto z
}
U=t+1
if U<S{j=j+12
t=U
goto y
}
k=0
e:V= *_i32(a,uint32(k)+4)
aM= *_i32(a,uint32(V))
aN= *_i32(a,uint32(aM)+16)
W=m.T0[aN].(func(*base.Module,int32)int32)(m,V)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if W==0{goto A
}
aP= *_i32(a,uint32(b)+244)
aQ= *_i32(a,uint32(k)+8)
Fn35255(m,aP,aQ,W,c)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
X=N-1
if X!=0{N=X
goto w
}
c:Y= *_i32(a,uint32(l0)+248)
if Y==0{goto b
}
aS= *_i32(a,uint32(b)+248)
if aS!=0{goto B
}
aT=Fn35240(m,20423,20424,0,c)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(b)+248)=aT
aV= *_i32(a,uint32(l0)+248)
Z=aV
C:aa= *_i32(a,uint32(Z)+24)
*_i32(a,uint32(e)+8)= -1
if aa<=0{goto b
}
ab=aa
D:aW= *_i32(a,uint32(c))
if 0<aW{goto b
}
ac= *_i32(a,uint32(l0)+248)
ad=e+8
ae= *_i32(a,uint32(ad))
af=ae+1
ag= *_i32(a,uint32(ac)+28)
if ag<=af{goto E
}
aX= *_i32(a,uint32(ac))
ah=12
l=aX+ae*ah+ah
u=af
F:aY= *_i32(a,uint32(l))
if 0<=aY{goto G
}
ai=u+1
if ai<ag{l=l+12
u=ai
goto F
}
n=0
f:aZ= *_i32(a,uint32(b)+248)
a0= *_i32(a,uint32(n)+8)
a1= *_i32(a,uint32(n)+4)
Fn35257(m,aZ,a0,a1,c)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
aj=ab-1
if aj!=0{ab=aj
goto D
}
b:m.G0=e+16
a3= *_i32(a,uint32(f)+12)
if 0<a3{goto H
}
I:m.G0=f+16
goto i
j:ay= *_i32(a,uint32(b)+220)
D=d
E=ay
goto p
k:C=d
goto l
m:r=10
goto n
o: *_i32(a,uint32(c))=7
goto b
q:Fn35260(m,G)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto r
s:Fn35260(m,H)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto t
A: *_i32(a,uint32(c))=7
goto b
u:K=I
goto v
x:k=0
goto e
z: *_i32(a,uint32(P))=t
k=j
goto e
B:Z=Y
goto C
E:n=0
goto f
G: *_i32(a,uint32(ad))=u
n=l
goto f
H:v=0
*_i32(a,uint32(g)+92)=v
*_i32(a,uint32(g)+80)=v
*_i32(a,uint32(g)+95)=v
ak=int32(*_u16(a,uint32(g)+12))
if ak&1!=0{goto J
}
al=ak&30
K: *_u16(a,uint32(g)+12)=uint16(al)
a4= *_i32(a,uint32(b)+244)
Fn35245(m,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(b)+244)=0
a6= *_i32(a,uint32(b)+248)
Fn35245(m,a6)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
w=0
*_u8(a,uint32(b)+232)=uint8(w)
*_i32(a,uint32(b)+224)=w
*_i32(a,uint32(b)+248)=w
goto I
J:al=2
goto K
}
func Fn32402(m*base.Module,l0 int32){a:=m.M
var n,Z,e,aa,b,ab,G,H,o,ac,I,ad,p,J,q,r int32
var s,t,ae,af,K,L,N,f,ag,u,c,ah,ai,v,O,P int32
var aj,ak,Q,al,am,d,an,ao,ap,w,aq,ar,R,as,g,x int32
var at,y,z,A,au,av,j int32
var B,S,aw,T,U,ax,h,C,k,D,i,V,W,l,E,X int64
var Y,F int64
n=0
B=0
Z=int32(*_u8(a,uint32(l0)+56))
if Z==1{goto i
}
k= *_i64(a,uint32(l0)+48)
if k==0{goto j
}
g= *_i32(a,uint32(l0)+12)
if 0<g{goto k
}
*_i64(a,uint32(l0)+48)=k
z=g
d: *_i32(a,uint32(l0)+12)=z
a:return
b:au= *_i32(a,uint32(l0)+48)
Fn34280(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
F=0
*_i64(a,uint32(l0)+48)=F
j=0
*_u8(a,uint32(l0)+56)=uint8(j)
*_i32(a,uint32(l0)+44)=j
*_i32(a,uint32(l0)+32)=j
*_i64(a,uint32(l0)+24)=F
*_u8(a,uint32(l0)+17)=uint8(j)
*_i64(a,uint32(l0)+8)=F
return
j:A=0
*_i32(a,uint32(l0)+44)=A
*_i32(a,uint32(l0)+32)=A
Y=0
*_i64(a,uint32(l0)+24)=Y
*_u8(a,uint32(l0)+17)=uint8(A)
*_i64(a,uint32(l0)+8)=Y
return
i:e= *_i32(a,uint32(l0)+12)
if 0<e{goto l
}
if e!=0{q=n
r=n
s=e
goto e
}
goto b
e:if r<s{goto m
}
N=s
n:f=N-q
*_i32(a,uint32(l0)+12)=f
ag= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=ag+q
if f<=0{goto f
}
u= *_i32(a,uint32(l0)+48)
c=f
o:ah=int32(*_u8(a,uint32(c+u-1)))
if ah==0{goto p
}
*_i32(a,uint32(l0)+12)=c
if 16<uint32(c){goto a
}
ai=int32(*_u8(a,uint32(l0)+56))
if ai!=1{goto g
}
v=c+1
S=B
q:aw=int64(*_i8(a,uint32(v+u-2)))
T=aw|S<<4
O=1
P=v-O
if uint32(O)<uint32(P){v=P
S=T
goto q
}
U=T
Q=u
r:Fn34280(m,Q)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
am=0
*_u8(a,uint32(l0)+56)=uint8(am)
*_i64(a,uint32(l0)+48)=U
return
s:if b==e{goto b
}
H=0
o=H
t:ac= *_i32(a,uint32(l0)+48)
I=ac+o
ad=int32(*_u8(a,uint32(b+I)))
*_u8(a,uint32(I))=uint8(ad)
p=o+1
J= *_i32(a,uint32(l0)+12)
if p<H-b+J{o=p
goto t
}
q=b
r=p
s=J
goto e
l:aa= *_i32(a,uint32(l0)+48)
b=n
u:ab=int32(*_u8(a,uint32(b+aa)))
if ab!=0{goto s
}
G=b+1
if e!=G{b=G
goto u
}
goto b
m:t=r
v:ae= *_i32(a,uint32(l0)+48)
af=0
*_u8(a,uint32(ae+t))=uint8(af)
K=t+1
L= *_i32(a,uint32(l0)+12)
if K<L{t=K
goto v
}
N=L
goto n
g:ax= *_i64(a,uint32(l0)+48)
d=Fn34278(m,40)
a=m.M
an=m.ExcPending
if an!=0{goto c
}
*_i32(a,uint32(l0)+52)=40
*_i32(a,uint32(l0)+48)=d
h=0
*_i64(a,uint32(d))=h
*_i64(a,uint32(d)+8)=h
*_i64(a,uint32(d)+16)=h
*_i64(a,uint32(d)+24)=h
*_i64(a,uint32(d)+32)=h
ao=1
*_u8(a,uint32(l0)+56)=uint8(ao)
ap= *_i32(a,uint32(l0)+12)
if ap<=0{goto a
}
w=0
C=ax
w:aq= *_i32(a,uint32(l0)+48)
ar=base.I32_wrap_i64(C)&15
*_u8(a,uint32(aq+w))=uint8(ar)
R=w+1
as= *_i32(a,uint32(l0)+12)
if R<as{w=R
C=int64(uint64(C)>>4)
goto w
}
goto a
f: *_i32(a,uint32(l0)+12)=f&(f>>31)
aj=int32(*_u8(a,uint32(l0)+56))
if aj!=1{goto g
}
ak= *_i32(a,uint32(l0)+48)
U=B
Q=ak
goto r
p:if base.B2i32(c<2)==0{c=c-1
goto o
}
goto f
c:return
k:D=base.I64_extend_i32_u(g)
i=B
x:if uint64(i)<=15{goto y
}
z:V=i+1
if V!=D{i=V
goto x
}
x=g
A:at= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=x+at
W=int64(uint64(k)>>(uint(base.I64_extend_i32_u(x<<2))%64))
*_i64(a,uint32(l0)+48)=W
y=g
l=D
E=D<<2-4
B:if uint64(l)<=16{goto C
}
h:X=1
if uint64(X)<uint64(l){y=y-1
l=l-X
E=E-4
goto B
}
z=0
goto d
D:x=base.I32_wrap_i64(i)
goto A
y:if int64(uint64(k)>>(uint(i<<2)%64))&15!=0{goto D
}
goto z
C:if int64(uint64(W)>>(uint(E)%64))&15!=0{z=y
goto d
}
goto h
goto h
}
func Fn33449(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var Y,b,Z,aa,y,ab,ac,z,ad,A,k,ae,af,f,B,q int32
var ag,g,C,D,l,ah,E,F,G,c,d,e,H,n,h,i int32
var r,ai,o,aj,I,s,ak,p,J,K,t,u,L,v,N,O int32
var al,P,am,an,Q,ao,ap,R,S,T,aq,ar,as,U,j,at int32
var au,w,av,aw,ax,V,W,x,ay,az,aA,aB,aC,aD,aE,aF int32
var X,aG,aH,aI int32
_,_,_,_=al,ar,aE,aH
Y=m.G0
b=Y-160
m.G0=b
Z= *_i32(a,uint32(l7))
if Z<=0{goto g
}
h:m.G0=b+160
return
g: *_i32(a,uint32(l1))=0
aa= *_i32(a,uint32(l3))
y=Fn35512(m,b+96,aa,-1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l2)+116)
z=Fn35250(m,ac,y)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if z!=0{goto i
}
*_i32(a,uint32(l7))=2
d:aH=Fn35521(m,y)
a=m.M
aI=m.ExcPending
if aI==0{goto h
}
a:return
b:if k==0{goto d
}
Fn35641(m,k)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto d
j: *_i32(a,uint32(l7))=7
*_i32(a,uint32(l0))=0
goto b
i:A=0
*_i32(a,uint32(b)+92)=A
k=Fn35660(m,l4,l5,A,b+92)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(b)+92)
f=l6+1
if 67108863<uint32(f){goto k
}
B=f<<6|4
l:q=Fn34278(m,B)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if q==0{goto j
}
*_i32(a,uint32(q))=f
g=q+4
if f==0{goto m
}
C=(l6+1)&7
if C!=0{goto n
}
G=g
o:if 7<=uint32(l6&67108863){goto p
}
q: *_i32(a,uint32(l1))=f
*_i32(a,uint32(l0))=g
if l6<0{goto b
}
n=0
h=n
i=n
r:r=b+80
ai=m.G0
o=ai-32
m.G0=o
if 0<=h{goto s
}
aj=45
*_u8(a,uint32(r))=uint8(aj)
I=0-h
s=1
t:ak=0
*_u8(a,uint32(o)+29)=uint8(ak)
p=I
J=o+29
K=s
u:t=J-1
u=10
L=base.I32_div_u_s(p,u)
v=p-L*u
if uint32(v&254)<uint32(u){goto v
}
N=v+55
w: *_u8(a,uint32(t))=uint8(N)
O=K+1
if 10<=uint32(p){p=L
J=t
K=O
goto u
}
al=Fn37991(m,r+s,t)
a=m.M
m.G0=o+32
P=Fn35512(m,b+16,r,O)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(z))
Q=Fn35250(m,an,P)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l0))
R=ap+i+4
S=int32(*_u16(a,uint32(R)))
if S&1!=0{goto x
}
T=S&30
y: *_u16(a,uint32(R))=uint16(T)
if Q!=0{goto z
}
if base.B2i32(k==n)|base.B2i32(n<af)!=0{goto c
}
U=0
*_i32(a,uint32(b)+92)=U
j=Fn35660(m,k,b+80,U,b+92)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(b)+92)
if 0<au{goto e
}
w=b+92
if w!=0{goto A
}
B:x=0
f:ay= *_i32(a,uint32(b)+92)
if 0<ay{goto e
}
*_i32(a,uint32(b)+8)=x
az= *_i32(a,uint32(l0))
aA= *_i32(a,uint32(b)+12)
Fn35513(m,az+i,0,b+8,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=aC
e:if j==0{goto c
}
Fn35641(m,j)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c:aE=Fn35521(m,P)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
X=h+1
if l6+1!=X{h=X
i=i- -64
goto r
}
goto b
k:B= -1
goto l
m: *_i32(a,uint32(l1))=f
*_i32(a,uint32(l0))=g
goto b
n:D=C
l=g
C:ah=2
*_u16(a,uint32(l+4))=uint16(ah)
*_i32(a,uint32(l))=26254004
E=l- -64
F=D-1
if F!=0{D=F
l=E
goto C
}
G=E
goto o
p:c=G
D:d=2
*_u16(a,uint32(c+452))=uint16(d)
e=26254004
*_i32(a,uint32(c+448))=e
*_u16(a,uint32(c+388))=uint16(d)
*_i32(a,uint32(c+384))=e
*_u16(a,uint32(c+324))=uint16(d)
*_i32(a,uint32(c+320))=e
*_u16(a,uint32(c+260))=uint16(d)
*_i32(a,uint32(c+256))=e
*_u16(a,uint32(c+196))=uint16(d)
*_i32(a,uint32(c+192))=e
*_u16(a,uint32(c+132))=uint16(d)
*_i32(a,uint32(c+128))=e
*_u16(a,uint32(c+68))=uint16(d)
*_i32(a,uint32(c- -64))=e
*_u16(a,uint32(c+4))=uint16(d)
*_i32(a,uint32(c))=e
H=c+512
if H!=g+f<<6{c=H
goto D
}
goto q
s:I=h
s=0
goto t
v:N=v|48
goto w
x:T=2
goto y
z:aq= *_i32(a,uint32(l0))
ar=Fn35528(m,aq+i,Q)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto c
A:av= *_i32(a,uint32(w))
if 0<av{x=0
goto f
}
if j!=0{goto E
}
W=1
F: *_i32(a,uint32(w))=W
goto B
E:aw= *_i32(a,uint32(j)+4)
ax= *_i32(a,uint32(j)+88)
V=Fn35694(m,aw+20,ax,b+12)
a=m.M
if V!=0{x=V
goto f
}
W=17
goto F
}
func Fn34089(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var D,b,c,E,d,F,G,H,I,k,J,K,l,n,L,o int32
var N,O,p,P,Q,R,S,T,U,V,W,X,f,q,Y,r int32
var s,t,u,h,Z,v,aa,ab,w,ac,ad,ae,af,ag,ah,ai int32
var aj,ak,al,am,an,g,x,ao,ap,aq,ar,as,at,y,z,au int32
var av,aw,ax,A,ay,B,C,az,aA,aB,aC,e,aD,aE,i,aF int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,j,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY,aZ,a0 int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=Q,ad,af,ap,ar,au,az,aD,aI,aK,aM,aO,aT,aV,aX,aZ
D=m.G0
b=D-736
m.G0=b
c=Fn34084(m,b+404,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=Fn34084(m,b+136,l2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=2
*_u16(a,uint32(b)+76)=uint16(G)
*_i32(a,uint32(b)+72)=26254004
Fn33970(m,l1,l2,l3,b+72)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+4)
k=Fn35250(m,I,b+72)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if k!=0{e=k
goto b
}
K= *_i32(a,uint32(l3)+8)
l=int32(*_i16(a,uint32(l3)+4))
if l<0{goto f
}
n=l>>5
g:if n==0{goto c
}
L=2
*_u16(a,uint32(b)+676)=uint16(L)
*_i32(a,uint32(b)+672)=26254004
o=68
Fn33970(m,c+o,d+o,l3,b+672)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0)+4)
p=Fn35250(m,O,b+672)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn35521(m,b+672)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if p!=0{e=p
goto b
}
S=int32(*_u8(a,uint32(c)+260))
if S!=0{goto h
}
V=int32(*_u8(a,uint32(d)+260))
if V==0{goto c
}
W=Fn34095(m,d,c,l3,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
f=W
i:if f==0{goto c
}
q=4
Fn34094(m,l0,c+q,d+q,l3,f)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
e=f
b:aD=Fn35521(m,b+72)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
i= *_i32(a,uint32(d)+264)
if i!=0{goto j
}
k:aI=Fn35521(m,d+196)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=Fn35521(m,d+132)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=Fn35521(m,d+68)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=Fn35521(m,d+4)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
j= *_i32(a,uint32(c)+264)
if j!=0{goto l
}
d:aT=Fn35521(m,c+196)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=Fn35521(m,c+132)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=Fn35521(m,c+68)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn35521(m,c+4)
a=m.M
a0=m.ExcPending
if a0==0{m.G0=b+736
return e
}
a:return 0
c:r=132
s=68
t=d+s
u=c+s
h=26254004
m:Fn34085(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
n:v=2
*_u16(a,uint32(b)+12)=uint16(v)
*_i32(a,uint32(b)+8)=h
*_u16(a,uint32(b)+676)=uint16(v)
*_i32(a,uint32(b)+672)=h
Fn33970(m,u,t,b+8,b+672)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l0)+4)
w=Fn35250(m,ab,b+672)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn35521(m,b+672)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn35521(m,b+8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if w!=0{e=w
goto b
}
ah=2
*_u16(a,uint32(b)+676)=uint16(ah)
*_i32(a,uint32(b)+672)=h
ai=int32(*_u8(a,uint32(c)+260))
if ai!=0{goto o
}
al=int32(*_u8(a,uint32(d)+260))
if al==0{goto e
}
am=Fn34095(m,d,c,b+672,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
g=am
p:if g==0{goto e
}
x=4
Fn34094(m,l0,c+x,d+x,b+672,g)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=Fn35521(m,b+672)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e=g
goto b
f:n=K
goto g
h:T=Fn34095(m,c,d,l3,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
f=T
goto i
q:A=0
ay= *_i32(a,uint32(d)+140)
B=int32(*_i16(a,uint32(d)+136))
if B<A{goto r
}
C=B>>5
s:if C==0{e=A
goto b
}
az=Fn35527(m,t,d+r)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=int32(*_u8(a,uint32(d)+261))
*_u8(a,uint32(d)+260)=uint8(aB)
Fn34086(m,d)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto m
e:ar=Fn35521(m,b+672)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(c)+140)
y=int32(*_i16(a,uint32(c)+136))
if y<0{goto t
}
z=y>>5
u:if z!=0{goto v
}
goto q
o:aj=Fn34095(m,c,d,b+672,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
g=aj
goto p
t:z=at
goto u
v:au=Fn35527(m,u,c+r)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=int32(*_u8(a,uint32(c)+261))
*_u8(a,uint32(c)+260)=uint8(aw)
Fn34086(m,c)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto n
r:C=ay
goto s
j:aF= *_i32(a,uint32(i))
aG= *_i32(a,uint32(aF)+4)
m.T0[aG].(func(*base.Module,int32))(m,i)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto k
l:aQ= *_i32(a,uint32(j))
aR= *_i32(a,uint32(aQ)+4)
m.T0[aR].(func(*base.Module,int32))(m,j)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto d
goto d
}
func Fn34177(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ai,aj,ak,b,G,al,am,an,ao,H,I,c,j,J,K,ap int32
var aq,L,ar,as,at,au,av,N,O,k,f,P,Q,aw,ax,R int32
var ay,az,aA,aB,aC,aD,S,o,aE,d,e,l,aF,aG,p,aH int32
var aI,aJ,aK,T,U,aL,aM,aN,aO,q,V,g,i,W,r,s int32
var X,t,aP,aQ,aR,u,h,n,Y,aS,aT,aU,aV,aW,aX,aY int32
var Z,aZ,a0,a1,a2,v,w,x,y,aa,ab,a3,a4,a5,a6,z int32
var ac,ad,A,a7,ae,a8,a9,ba,bb,bc,bd,be,bf,B,C,bg int32
var af,ag,D,E,bh,ah,F int32
_,_=aX,bb
ai=m.G0
aj=m.G4
if ai-aj<65536{goto h
}
ak=m.G0
b=ak+ -64
m.G0=b
G= *_i32(a,uint32(l0)+68)
if l4!=0{goto b
}
if G!=0{goto b
}
al= *_i32(a,uint32(l0))
am= *_i32(a,uint32(al)+40)
m.T0[am].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,l3)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
i:m.G0=b- -64
return
h:base.Wasm_trap_unreachable()
for{}
b:ao= *_i32(a,uint32(l2)+12)
H=26254004
I=base.B2i32(G==0)
c=ao
j:j= *_i32(a,uint32(l2)+8)
if I&1!=0{d=j
goto c
}
if c<=j{f=j
goto d
}
J=j
k:K= *_i32(a,uint32(l0)+68)
ap= *_i32(a,uint32(l1))
aq= *_i32(a,uint32(ap)+40)
L=m.T0[aq].(func(*base.Module,int32,int32)int32)(m,l1,J)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(K))
at= *_i32(a,uint32(as)+28)
au=m.T0[at].(func(*base.Module,int32,int32)int32)(m,K,L)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
N= *_i32(a,uint32(l2)+8)
if au!=0{f=N
goto d
}
if uint32(L)<65536{goto l
}
O=2
m:k=N+O
*_i32(a,uint32(l2)+8)=k
if k<c{J=k
goto k
}
f=k
d: *_i32(a,uint32(l2)+12)=f
if c<=f{d=f
goto c
}
P=f
n:Q= *_i32(a,uint32(l0)+68)
aw= *_i32(a,uint32(l1))
ax= *_i32(a,uint32(aw)+40)
R=m.T0[ax].(func(*base.Module,int32,int32)int32)(m,l1,P)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(Q))
aA= *_i32(a,uint32(az)+28)
aB=m.T0[aA].(func(*base.Module,int32,int32)int32)(m,Q,R)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto o
}
p:aE= *_i32(a,uint32(l2)+8)
d=aE
c:e= *_i32(a,uint32(l2)+12)
if e==d{F=c
goto e
}
if c<=e{goto q
}
l=0
r:if l4==0{goto f
}
if l==0{goto f
}
aF= *_i32(a,uint32(l1))
aG= *_i32(a,uint32(aF)+32)
p=m.T0[aG].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(l1))
aJ= *_i32(a,uint32(aI)+20)
m.T0[aJ].(func(*base.Module,int32,int32,int32,int32))(m,l1,d,e,p)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
T=0
U= *_i32(a,uint32(l2)+8)
aL= *_i32(a,uint32(l1))
aM= *_i32(a,uint32(aL)+40)
aN=m.T0[aM].(func(*base.Module,int32,int32)int32)(m,l1,U)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if uint32(aN)<65536{goto s
}
q=2
t:V=q+U
if V<=e{goto u
}
ad=d
A=T
v:a7=2
*_u16(a,uint32(b)+4)=uint16(a7)
*_i32(a,uint32(b))=H
ae=A+p
a8= *_i32(a,uint32(l1))
a9= *_i32(a,uint32(a8)+16)
m.T0[a9].(func(*base.Module,int32,int32,int32,int32))(m,l1,ae,ae+(e-d),b)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=Fn35521(m,b)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
af=ad
ag=A
w: *_i32(a,uint32(l2)+8)=af
D=ag
g:E=c+D
bh= *_i32(a,uint32(l0)+68)
if bh==0{F=E
goto e
}
ah=0
if l==ah{I=ah
c=E
goto j
}
F=E
e: *_i32(a,uint32(l2)+12)=F
goto i
a:return
l:O=1
goto m
o:aD= *_i32(a,uint32(l2)+12)
if uint32(R)<65536{goto x
}
S=2
y:o=aD+S
*_i32(a,uint32(l2)+12)=o
if o<c{P=o
goto n
}
goto p
x:S=1
goto y
q:l=l3
goto r
f:bd= *_i32(a,uint32(l0))
be= *_i32(a,uint32(bd)+40)
m.T0[be].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,l)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
B= *_i32(a,uint32(l2)+12)
C=B-e
if l3!=0{D=C
goto g
}
bg= *_i32(a,uint32(l2)+8)
if bg==B{D=C
goto g
}
af=B
ag=C
goto w
s:q=1
goto t
u:g=d
i=V
W=q
r=e
s=T
X=0
t=p
z: *_i32(a,uint32(l2)+12)=i
aP= *_i32(a,uint32(l0))
aQ= *_i32(a,uint32(aP)+40)
m.T0[aQ].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
u=W+X
h= *_i32(a,uint32(l2)+12)
n=h-i
Y=n+t
aS= *_i32(a,uint32(l2)+8)
if h!=aS{goto A
}
v=h
w=h
x=r+n
y=s+n
aa=0
ab=u+Y
B:a3= *_i32(a,uint32(l1))
a4= *_i32(a,uint32(a3)+40)
a5=m.T0[a4].(func(*base.Module,int32,int32)int32)(m,l1,w)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if uint32(a5)<65536{goto C
}
z=2
D:ac=z+w
if ac<=x{g=v
i=ac
W=z
r=x
s=y
X=aa
t=ab
goto z
}
ad=v
A=y
goto v
A:aT=2
*_u16(a,uint32(b)+4)=uint16(aT)
*_i32(a,uint32(b))=H
aU= *_i32(a,uint32(l1))
aV= *_i32(a,uint32(aU)+16)
m.T0[aV].(func(*base.Module,int32,int32,int32,int32))(m,l1,g,h,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=Fn35521(m,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Z=Y+(g-h)
aZ= *_i32(a,uint32(l1))
a0= *_i32(a,uint32(aZ)+20)
m.T0[a0].(func(*base.Module,int32,int32,int32,int32))(m,l1,Z,Z+u,g)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(l2)+12)=i
*_i32(a,uint32(l2)+8)=g
a2= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=a2-n
v=g
w=i
x=r
y=s
aa=u
ab=t
goto B
C:z=1
goto D
}
func Fn34458(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var dm,b,dn,do,bD,E,aV,bE,bF,bG,aW,aX,bH,bI,aa,ab int32
var aY,ac,aZ,a0,bJ,n,ad,ae,af,dp,bK,bL,bM,bN,o,bO int32
var a1,bP,bQ,dq,bR,F,G,bS,ag,ah,a2,ai,a3,a4,bT,p int32
var aj,ak,al,dr,bU,bV,bW,bX,q,bY,a5,bZ,b0,ds,b1,H int32
var I,a6,a7,b2,b3,am,an,a8,ao,a9,ba,b4,r,ap,aq,ar int32
var dt,b5,b6,b7,b8,s,b9,bb,ca,cb,du,cc,J,K,bc,as int32
var at,bd,au,be,bf,cd,t,av,aw,ax,dv,ce,cf,cg,ch,u int32
var ci,bg,cj,ck,dw,cl,L,N,cm,cn,d,dx,e,dy,dz,dA int32
var co,cp,cq,dB,f,dC,dD,dE,dF,dG,dH,dI,bh,cr,bi,bj int32
var cs,ct,ay,az,bk,aA,bl,bm,cu,v,aB,aC,aD,dJ,cv,cw int32
var cx,cy,w,cz,bn,cA,cB,dK,cC,O,P,bo,aE,aF,bp,aG int32
var bq,br,cD,x,aH,aI,aJ,dL,cE,cF,cG,cH,y,cI,bs,cJ int32
var cK,dM,cL,Q,R,cM,cN,g,dN,h,dO,dP,dQ,cO,cP,cQ int32
var dR,z,dS,dT,S,aK,bt,aL,bu,bv,cR,A,aM,aN,aO,dU int32
var cS,cT,cU,cV,B,cW,bw,cX,cY,dV,cZ,T,U,c0,c1,i int32
var dW,j,dX,dY,dZ,c2,c3,c4,d0,V,bx,c5,aP,aQ,by,aR int32
var bz,bA,c6,C,aS,aT,aU,d1,c7,c8,c9,da,D,db,bB,dc int32
var dd,d2,de,W,X,df,dg,k,d3,l,d4,d5,d6,dh,di,dj int32
var d7,Y,c,d8,d9 int32
var ea,bC,dk,Z,dl int64
_=d8
dm=m.G0
b=dm-16
m.G0=b
dn=Fn37990(m,l1,9005765)
a=m.M
do=Fn37990(m,l2,8391155)
a=m.M
*_i32(a,uint32(b))=0
bD= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+4)=bD
ea= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+8)=ea
if dn!=0{goto T
}
E=9844351
U:aV=int32(*_i8(a,uint32(E)))
bE=aV-97
if 25<uint32(bE){goto x
}
bF=int32(*_u8(a,uint32(E)+1))
if bF==0{goto x
}
bC= *_i64(a,uint32(l0+bE<<3)+56)
if bC==0{goto x
}
*_i32(a,uint32(b)+8)=bD+base.I32_wrap_i64(bC)
bG=2
*_i32(a,uint32(b)+12)=base.I32_wrap_i64(int64(uint64(bC)>>59))-bG
aW=E+bG
aX=bF
V:bH=int32(*_u8(a,uint32(aW)))
if bH!=0{goto W
}
bS=(aX|128)&255
ag= *_i32(a,uint32(b)+8)
if ag==0{goto X
}
ah=ag+1
a2=int32(uint32(bS)>>23)&256+bS
ai=int32(*_u8(a,uint32(ag)))
a3= *_i32(a,uint32(b)+12)
if 0<=a3{goto Y
}
if 16<=uint32(ai){goto Z
}
bZ=ai
b0=ah
aa:ds=Fn34231(m,b,b0,bZ,a2)
a=m.M
I=ds
k:switch I-1{case 0:goto O
case 1:goto P
case 2:goto b
default:}
l:dC= *_i32(a,uint32(b)+4)
dk= *_i64(a,uint32(l0)+32)
*_i32(a,uint32(b)+8)=dC+base.I32_wrap_i64(dk)
*_i32(a,uint32(b)+12)=base.I32_wrap_i64(int64(uint64(dk)>>59))-2
Z=0
Q:if do!=0{goto ab
}
bh=9844351
ac:cr=int32(*_u8(a,uint32(bh)))
if cr!=0{goto ad
}
bo=42
ae:aE= *_i32(a,uint32(b)+8)
if aE==0{goto af
}
aF=aE+1
bp=int32(uint32(bo)>>23)&256+bo
aG=int32(*_u8(a,uint32(aE)))
bq= *_i32(a,uint32(b)+12)
if 0<=bq{goto ag
}
if 16<=uint32(aG){goto ah
}
cJ=aG
cK=aF
ai:dM=Fn34231(m,b,cK,cJ,bp)
a=m.M
R=dM
m:switch R-1{case 0:goto b
case 1:goto aj
case 2:c=1
goto a
default:}
R:if Z==0{goto ak
}
dT= *_i32(a,uint32(b)+4)
S=dT+base.I32_wrap_i64(Z)
*_i32(a,uint32(b)+8)=S
*_i32(a,uint32(b)+12)=base.I32_wrap_i64(int64(uint64(Z)>>59))-2
if S==0{goto al
}
aK=S+1
bt=42
aL=int32(*_u8(a,uint32(S)))
bu= *_i32(a,uint32(b)+12)
if 0<=bu{goto am
}
if 16<=uint32(aL){goto an
}
cX=aL
cY=aK
ao:dV=Fn34231(m,b,cY,cX,bt)
a=m.M
U=dV
n:switch U-2{case 0:goto ap
case 1:c=1
goto a
default:}
b:c5=0
aP= *_i32(a,uint32(b)+8)
if aP==c5{goto aq
}
aQ=aP+1
by=42
aR=int32(*_u8(a,uint32(aP)))
bz= *_i32(a,uint32(b)+12)
if 0<=bz{goto ar
}
if 16<=uint32(aR){goto as
}
dc=aR
dd=aQ
at:d2=Fn34231(m,b,dd,dc,by)
a=m.M
X=d2
o:switch X-1{case 0:c=c5
goto a
case 1:goto au
case 2:goto av
default:}
c= -1
a:d8=Fn32234(m,b)
a=m.M
d9=m.ExcPending
if d9!=0{goto aw
}
m.G0=b+16
return c
O:dG= *_i32(a,uint32(b)+8)
dH= *_i32(a,uint32(b)+4)
dI= *_i32(a,uint32(b)+12)
Z=base.I64_extend_i32_s(dG-dH)|base.I64_extend_i32_u(dI+2)<<59
goto Q
ax:dD= *_i32(a,uint32(b)+8)
dE= *_i32(a,uint32(b)+4)
dF= *_i32(a,uint32(b)+12)
switch f{case 0:Z=base.I64_extend_i32_s(dD-dE)|base.I64_extend_i32_u(dF+2)<<59
goto Q
case 1:goto b
default:c=f
goto a
}
P:cm= *_i32(a,uint32(b)+8)
cn=1
d=cm+cn
dx=int32(*_u8(a,uint32(cm)))
e=int32(uint32(dx)>>(uint(cn)%32))
if e<=80{goto ay
}
if uint32(e)<=107{goto az
}
if uint32(e)<=125{goto aA
}
co=int32(*_u8(a,uint32(d)+2))
cp=int32(*_u8(a,uint32(d)+1))
cq=int32(*_u8(a,uint32(d)))
if e==126{goto aB
}
dB=int32(*_u8(a,uint32(d)+3))
f=dB|(cp<<16|cq<<24|co<<8)
p:if 0<=f{goto ax
}
goto l
x:if aV!=0{goto aC
}
bc=42
aD:as= *_i32(a,uint32(b)+8)
if as==0{goto aE
}
at=as+1
bd=int32(uint32(bc)>>23)&256+bc
au=int32(*_u8(a,uint32(as)))
be= *_i32(a,uint32(b)+12)
if 0<=be{goto aF
}
if 16<=uint32(au){goto aG
}
cj=au
ck=at
aH:dw=Fn34231(m,b,ck,cj,bd)
a=m.M
N=dw
q:switch N-1{case 0:goto O
case 1:goto P
case 2:goto b
default:goto l
}
T:E=l1
goto U
W:bI=aX&255
aa= *_i32(a,uint32(b)+8)
if aa==0{goto aI
}
ab=aa+1
aY=int32(uint32(bI)>>23)&256+bI
ac=int32(*_u8(a,uint32(aa)))
aZ= *_i32(a,uint32(b)+12)
if 0<=aZ{goto aJ
}
if 16<=uint32(ac){goto aK
}
bP=ac
bQ=ab
aL:dq=Fn34231(m,b,bQ,bP,aY)
a=m.M
G=dq
r:if G&1!=0{aW=aW+1
aX=bH
goto V
}
goto l
aI:G=0
goto r
c:G=F
goto r
y:bR=0
*_i32(a,uint32(b)+8)=bR
F=bR
goto c
aJ:if ac!=aY{goto y
}
*_i32(a,uint32(b)+8)=ab
a0=1
*_i32(a,uint32(b)+12)=aZ-a0
if aZ!=0{F=a0
goto c
}
bJ=int32(*_u8(a,uint32(ab)))
if uint32(bJ)<32{F=a0
goto c
}
G=bJ&1^3
goto r
aK:n=ac
ad=aa
ae=ab
aM:af=n&255
if uint32(af)<=31{goto aN
}
if n&1!=0{goto y
}
if uint32(af)<162{o=ae
goto z
}
if uint32(af)<=215{o=ad+2
goto z
}
if uint32(af)<=251{o=ad+3
goto z
}
bN=1
o=ae+int32(uint32(n)>>(uint(bN)%32))&bN+3
z:bO=o+1
a1=int32(*_u8(a,uint32(o)))
if 16<=uint32(a1){n=a1
ad=o
ae=bO
goto aM
}
bP=a1
bQ=bO
goto aL
aN:dp=int32(*_u8(a,uint32(ae)))
if aY!=dp{goto y
}
bK=ad+2
*_i32(a,uint32(b)+8)=bK
*_i32(a,uint32(b)+12)=n-17
bL=1
if n&255!=16{F=bL
goto c
}
bM=int32(*_u8(a,uint32(bK)))
if uint32(bM)<32{F=bL
goto c
}
G=bM&1^3
goto r
X:I=0
goto k
d:I=H
goto k
A:b1=0
*_i32(a,uint32(b)+8)=b1
H=b1
goto d
Y:if ai!=a2{goto A
}
*_i32(a,uint32(b)+8)=ah
a4=1
*_i32(a,uint32(b)+12)=a3-a4
if a3!=0{H=a4
goto d
}
bT=int32(*_u8(a,uint32(ah)))
if uint32(bT)<32{H=a4
goto d
}
I=bT&1^3
goto k
Z:p=ai
aj=ag
ak=ah
aO:al=p&255
if uint32(al)<=31{goto aP
}
if p&1!=0{goto A
}
if uint32(al)<162{q=ak
goto B
}
if uint32(al)<=215{q=aj+2
goto B
}
if uint32(al)<=251{q=aj+3
goto B
}
bX=1
q=ak+int32(uint32(p)>>(uint(bX)%32))&bX+3
B:bY=q+1
a5=int32(*_u8(a,uint32(q)))
if 16<=uint32(a5){p=a5
aj=q
ak=bY
goto aO
}
bZ=a5
b0=bY
goto aa
aP:dr=int32(*_u8(a,uint32(ak)))
if a2!=dr{goto A
}
bU=aj+2
*_i32(a,uint32(b)+8)=bU
*_i32(a,uint32(b)+12)=p-17
bV=1
if p&255!=16{H=bV
goto d
}
bW=int32(*_u8(a,uint32(bU)))
if uint32(bW)<32{H=bV
goto d
}
I=bW&1^3
goto k
aC:a6=E+1
a7=aV
aQ:b2=int32(*_u8(a,uint32(a6)))
if b2==0{bc=(a7|128)&255
goto aD
}
b3=a7&255
am= *_i32(a,uint32(b)+8)
if am==0{goto aR
}
an=am+1
a8=int32(uint32(b3)>>23)&256+b3
ao=int32(*_u8(a,uint32(am)))
a9= *_i32(a,uint32(b)+12)
if 0<=a9{goto aS
}
if 16<=uint32(ao){goto aT
}
ca=ao
cb=an
aU:du=Fn34231(m,b,cb,ca,a8)
a=m.M
K=du
s:if K&1!=0{a6=a6+1
a7=b2
goto aQ
}
goto l
aR:K=0
goto s
e:K=J
goto s
C:cc=0
*_i32(a,uint32(b)+8)=cc
J=cc
goto e
aS:if ao!=a8{goto C
}
*_i32(a,uint32(b)+8)=an
ba=1
*_i32(a,uint32(b)+12)=a9-ba
if a9!=0{J=ba
goto e
}
b4=int32(*_u8(a,uint32(an)))
if uint32(b4)<32{J=ba
goto e
}
K=b4&1^3
goto s
aT:r=ao
ap=am
aq=an
aV:ar=r&255
if uint32(ar)<=31{goto aW
}
if r&1!=0{goto C
}
if uint32(ar)<162{s=aq
goto D
}
if uint32(ar)<=215{s=ap+2
goto D
}
if uint32(ar)<=251{s=ap+3
goto D
}
b8=1
s=aq+int32(uint32(r)>>(uint(b8)%32))&b8+3
D:b9=s+1
bb=int32(*_u8(a,uint32(s)))
if 16<=uint32(bb){r=bb
ap=s
aq=b9
goto aV
}
ca=bb
cb=b9
goto aU
aW:dt=int32(*_u8(a,uint32(aq)))
if a8!=dt{goto C
}
b5=ap+2
*_i32(a,uint32(b)+8)=b5
*_i32(a,uint32(b)+12)=r-17
b6=1
if r&255!=16{J=b6
goto e
}
b7=int32(*_u8(a,uint32(b5)))
if uint32(b7)<32{J=b6
goto e
}
K=b7&1^3
goto s
aE:N=0
goto q
f:N=L
goto q
E:cl=0
*_i32(a,uint32(b)+8)=cl
L=cl
goto f
aF:if au!=bd{goto E
}
*_i32(a,uint32(b)+8)=at
bf=1
*_i32(a,uint32(b)+12)=be-bf
if be!=0{L=bf
goto f
}
cd=int32(*_u8(a,uint32(at)))
if uint32(cd)<32{L=bf
goto f
}
N=cd&1^3
goto q
aG:t=au
av=as
aw=at
aX:ax=t&255
if uint32(ax)<=31{goto aY
}
if t&1!=0{goto E
}
if uint32(ax)<162{u=aw
goto F
}
if uint32(ax)<=215{u=av+2
goto F
}
if uint32(ax)<=251{u=av+3
goto F
}
ch=1
u=aw+int32(uint32(t)>>(uint(ch)%32))&ch+3
F:ci=u+1
bg=int32(*_u8(a,uint32(u)))
if 16<=uint32(bg){t=bg
av=u
aw=ci
goto aX
}
cj=bg
ck=ci
goto aH
aY:dv=int32(*_u8(a,uint32(aw)))
if bd!=dv{goto E
}
ce=av+2
*_i32(a,uint32(b)+8)=ce
*_i32(a,uint32(b)+12)=t-17
cf=1
if t&255!=16{L=cf
goto f
}
cg=int32(*_u8(a,uint32(ce)))
if uint32(cg)<32{L=cf
goto f
}
N=cg&1^3
goto q
ay:f=e-16
goto p
az:dy=int32(*_u8(a,uint32(d)))
f=dy|e<<8-20736
goto p
aA:dz=int32(*_u8(a,uint32(d)+1))
dA=int32(*_u8(a,uint32(d)))
f=dz|(e<<16|dA<<8)-7077888
goto p
aB:f=cp<<8|cq<<16|co
goto p
S:if 0<bx{c=bx
goto a
}
goto b
ab:bh=l2
goto ac
ad:bi=bh+1
bj=cr
aZ:cs=int32(*_u8(a,uint32(bi)))
if cs==0{bo=(bj|128)&255
goto ae
}
ct=bj&255
ay= *_i32(a,uint32(b)+8)
if ay==0{goto a0
}
az=ay+1
bk=int32(uint32(ct)>>23)&256+ct
aA=int32(*_u8(a,uint32(ay)))
bl= *_i32(a,uint32(b)+12)
if 0<=bl{goto a1
}
if 16<=uint32(aA){goto a2
}
cA=aA
cB=az
a3:dK=Fn34231(m,b,cB,cA,bk)
a=m.M
P=dK
t:if P&1!=0{bi=bi+1
bj=cs
goto aZ
}
goto R
a0:P=0
goto t
g:P=O
goto t
G:cC=0
*_i32(a,uint32(b)+8)=cC
O=cC
goto g
a1:if aA!=bk{goto G
}
*_i32(a,uint32(b)+8)=az
bm=1
*_i32(a,uint32(b)+12)=bl-bm
if bl!=0{O=bm
goto g
}
cu=int32(*_u8(a,uint32(az)))
if uint32(cu)<32{O=bm
goto g
}
P=cu&1^3
goto t
a2:v=aA
aB=ay
aC=az
a4:aD=v&255
if uint32(aD)<=31{goto a5
}
if v&1!=0{goto G
}
if uint32(aD)<162{w=aC
goto H
}
if uint32(aD)<=215{w=aB+2
goto H
}
if uint32(aD)<=251{w=aB+3
goto H
}
cy=1
w=aC+int32(uint32(v)>>(uint(cy)%32))&cy+3
H:cz=w+1
bn=int32(*_u8(a,uint32(w)))
if 16<=uint32(bn){v=bn
aB=w
aC=cz
goto a4
}
cA=bn
cB=cz
goto a3
a5:dJ=int32(*_u8(a,uint32(aC)))
if bk!=dJ{goto G
}
cv=aB+2
*_i32(a,uint32(b)+8)=cv
*_i32(a,uint32(b)+12)=v-17
cw=1
if v&255!=16{O=cw
goto g
}
cx=int32(*_u8(a,uint32(cv)))
if uint32(cx)<32{O=cw
goto g
}
P=cx&1^3
goto t
aj:cM= *_i32(a,uint32(b)+8)
cN=1
g=cM+cN
dN=int32(*_u8(a,uint32(cM)))
h=int32(uint32(dN)>>(uint(cN)%32))
if h<=80{goto a6
}
if uint32(h)<=107{goto a7
}
if uint32(h)<=125{goto a8
}
cO=int32(*_u8(a,uint32(g)+2))
cP=int32(*_u8(a,uint32(g)+1))
cQ=int32(*_u8(a,uint32(g)))
if h==126{goto a9
}
dR=int32(*_u8(a,uint32(g)+3))
z=dR|(cP<<16|cQ<<24|cO<<8)
u:if 0<=z{bx=z
goto S
}
goto R
af:R=0
goto m
h:R=Q
goto m
I:cL=0
*_i32(a,uint32(b)+8)=cL
Q=cL
goto h
ag:if aG!=bp{goto I
}
*_i32(a,uint32(b)+8)=aF
br=1
*_i32(a,uint32(b)+12)=bq-br
if bq!=0{Q=br
goto h
}
cD=int32(*_u8(a,uint32(aF)))
if uint32(cD)<32{Q=br
goto h
}
R=cD&1^3
goto m
ah:x=aG
aH=aE
aI=aF
ba:aJ=x&255
if uint32(aJ)<=31{goto bb
}
if x&1!=0{goto I
}
if uint32(aJ)<162{y=aI
goto J
}
if uint32(aJ)<=215{y=aH+2
goto J
}
if uint32(aJ)<=251{y=aH+3
goto J
}
cH=1
y=aI+int32(uint32(x)>>(uint(cH)%32))&cH+3
J:cI=y+1
bs=int32(*_u8(a,uint32(y)))
if 16<=uint32(bs){x=bs
aH=y
aI=cI
goto ba
}
cJ=bs
cK=cI
goto ai
bb:dL=int32(*_u8(a,uint32(aI)))
if bp!=dL{goto I
}
cE=aH+2
*_i32(a,uint32(b)+8)=cE
*_i32(a,uint32(b)+12)=x-17
cF=1
if x&255!=16{Q=cF
goto h
}
cG=int32(*_u8(a,uint32(cE)))
if uint32(cG)<32{Q=cF
goto h
}
R=cG&1^3
goto m
a6:z=h-16
goto u
a7:dO=int32(*_u8(a,uint32(g)))
z=dO|h<<8-20736
goto u
a8:dP=int32(*_u8(a,uint32(g)+1))
dQ=int32(*_u8(a,uint32(g)))
z=dP|(h<<16|dQ<<8)-7077888
goto u
a9:z=cP<<8|cQ<<16|cO
goto u
ak:dS= *_i32(a,uint32(b)+4)
dl= *_i64(a,uint32(l0)+40)
*_i32(a,uint32(b)+8)=dS+base.I32_wrap_i64(dl)
*_i32(a,uint32(b)+12)=base.I32_wrap_i64(int64(uint64(dl)>>59))-2
goto b
ap:c0= *_i32(a,uint32(b)+8)
c1=1
i=c0+c1
dW=int32(*_u8(a,uint32(c0)))
j=int32(uint32(dW)>>(uint(c1)%32))
if j<=80{goto bc
}
if uint32(j)<=107{goto bd
}
if uint32(j)<=125{goto be
}
c2=int32(*_u8(a,uint32(i)+2))
c3=int32(*_u8(a,uint32(i)+1))
c4=int32(*_u8(a,uint32(i)))
if j==126{goto bf
}
d0=int32(*_u8(a,uint32(i)+3))
V=d0|(c3<<16|c4<<24|c2<<8)
v:bx=V
goto S
al:U=0
goto n
i:U=T
goto n
K:cZ=0
*_i32(a,uint32(b)+8)=cZ
T=cZ
goto i
am:if aL!=bt{goto K
}
*_i32(a,uint32(b)+8)=aK
bv=1
*_i32(a,uint32(b)+12)=bu-bv
if bu!=0{T=bv
goto i
}
cR=int32(*_u8(a,uint32(aK)))
if uint32(cR)<32{T=bv
goto i
}
U=cR&1^3
goto n
an:A=aL
aM=S
aN=aK
bg:aO=A&255
if uint32(aO)<=31{goto bh
}
if A&1!=0{goto K
}
if uint32(aO)<162{B=aN
goto L
}
if uint32(aO)<=215{B=aM+2
goto L
}
if uint32(aO)<=251{B=aM+3
goto L
}
cV=1
B=aN+int32(uint32(A)>>(uint(cV)%32))&cV+3
L:cW=B+1
bw=int32(*_u8(a,uint32(B)))
if 16<=uint32(bw){A=bw
aM=B
aN=cW
goto bg
}
cX=bw
cY=cW
goto ao
bh:dU=int32(*_u8(a,uint32(aN)))
if bt!=dU{goto K
}
cS=aM+2
*_i32(a,uint32(b)+8)=cS
*_i32(a,uint32(b)+12)=A-17
cT=1
if A&255!=16{T=cT
goto i
}
cU=int32(*_u8(a,uint32(cS)))
if uint32(cU)<32{T=cT
goto i
}
U=cU&1^3
goto n
bc:V=j-16
goto v
bd:dX=int32(*_u8(a,uint32(i)))
V=dX|j<<8-20736
goto v
be:dY=int32(*_u8(a,uint32(i)+1))
dZ=int32(*_u8(a,uint32(i)))
V=dY|(j<<16|dZ<<8)-7077888
goto v
bf:V=c3<<8|c4<<16|c2
goto v
au:df= *_i32(a,uint32(b)+8)
dg=1
k=df+dg
d3=int32(*_u8(a,uint32(df)))
l=int32(uint32(d3)>>(uint(dg)%32))
if l<=80{goto bi
}
if uint32(l)<=107{goto bj
}
if uint32(l)<=125{goto bk
}
dh=int32(*_u8(a,uint32(k)+2))
di=int32(*_u8(a,uint32(k)+1))
dj=int32(*_u8(a,uint32(k)))
if l==126{goto bl
}
d7=int32(*_u8(a,uint32(k)+3))
Y=d7|(di<<16|dj<<24|dh<<8)
w:c=Y
goto a
av:c=1
goto a
aq:X=0
goto o
j:X=W
goto o
M:de=0
*_i32(a,uint32(b)+8)=de
W=de
goto j
ar:if aR!=by{goto M
}
*_i32(a,uint32(b)+8)=aQ
bA=1
*_i32(a,uint32(b)+12)=bz-bA
if bz!=0{W=bA
goto j
}
c6=int32(*_u8(a,uint32(aQ)))
if uint32(c6)<32{W=bA
goto j
}
X=c6&1^3
goto o
as:C=aR
aS=aP
aT=aQ
bm:aU=C&255
if uint32(aU)<=31{goto bn
}
if C&1!=0{goto M
}
if uint32(aU)<162{D=aT
goto N
}
if uint32(aU)<=215{D=aS+2
goto N
}
if uint32(aU)<=251{D=aS+3
goto N
}
da=1
D=aT+int32(uint32(C)>>(uint(da)%32))&da+3
N:db=D+1
bB=int32(*_u8(a,uint32(D)))
if 16<=uint32(bB){C=bB
aS=D
aT=db
goto bm
}
dc=bB
dd=db
goto at
bn:d1=int32(*_u8(a,uint32(aT)))
if by!=d1{goto M
}
c7=aS+2
*_i32(a,uint32(b)+8)=c7
*_i32(a,uint32(b)+12)=C-17
c8=1
if C&255!=16{W=c8
goto j
}
c9=int32(*_u8(a,uint32(c7)))
if uint32(c9)<32{W=c8
goto j
}
X=c9&1^3
goto o
bi:Y=l-16
goto w
bj:d4=int32(*_u8(a,uint32(k)))
Y=d4|l<<8-20736
goto w
bk:d5=int32(*_u8(a,uint32(k)+1))
d6=int32(*_u8(a,uint32(k)))
Y=d5|(l<<16|d6<<8)-7077888
goto w
bl:Y=di<<8|dj<<16|dh
goto w
aw:return 0
}
func Fn35035(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var X,aJ,l,c,d,F,G,H,I,J,Y,Z,aa,ab,g,h int32
var aK,e,ac,b,ad,ae,K,i,L,n,af,N,ag,ah,t,u int32
var ai,aj,aL,o,f,p,ak,q,aM,al,v,am,w,an,x,y int32
var z,A,aN,O,P,ao,ap,Q,j,R,r,aq,S,ar,as,B int32
var C,at,au,aO,av,aP,aw,ax,aQ,ay,az,aA,T,k,U,s int32
var aB,V,aC,aD,D,E,aE,aF,aR,aS,aG,W,aH,aI,aT int32
*_i32(a,uint32(l2)+20)=l0
X=l1+60
*_i32(a,uint32(l2)+24)=X
aJ= *_i32(a,uint32(l1)+220)
*_i32(a,uint32(l2)+12)=aJ
l=0
q:c=l1+l
d=l0+l
F=int32(*_u8(a,uint32(d)))
if F==0{g=d
h=c
goto a
}
if F==44{g=d
h=c
goto a
}
*_u8(a,uint32(c))=uint8(F)
G=int32(*_u8(a,uint32(d+1)))
if G==0{goto g
}
if G==44{goto g
}
*_u8(a,uint32(c+1))=uint8(G)
H=int32(*_u8(a,uint32(d+2)))
if H==0{goto h
}
if H==44{goto h
}
*_u8(a,uint32(c+2))=uint8(H)
I=int32(*_u8(a,uint32(d+3)))
if I==0{goto i
}
if I==44{goto i
}
*_u8(a,uint32(c+3))=uint8(I)
J=int32(*_u8(a,uint32(d+4)))
if J==0{goto j
}
if J==44{goto j
}
if l!=55{*_u8(a,uint32(c+4))=uint8(J)
l=l+5
goto q
}
*_i32(a,uint32(l3))=1
aT=0
*_u8(a,uint32(l1))=uint8(aT)
return
a:aK=0
*_u8(a,uint32(h))=uint8(aK)
*_i32(a,uint32(l2)+20)=l1
e=g
b:ac=int32(*_u8(a,uint32(e)))
if ac!=44{goto r
}
b=e+1
s:ad=9358736
ae=int32(*_u8(a,uint32(b)))
if ae==0{goto t
}
K=b+1
i=ad
L=6
n=ae
u:af=int32(*_u8(a,uint32(i)))
if n!=af{t=i
u=n
goto d
}
if af==0{t=i
u=n
goto d
}
if L==0{t=i
u=n
goto d
}
N=1
ag=i+N
ah=int32(*_u8(a,uint32(K)))
if ah!=0{K=K+N
i=ag
L=L-N
n=ah
goto u
}
t=ag
u=0
d:ai=t
aj=u
v:aL=int32(*_u8(a,uint32(ai)))
if aj-aL==0{goto w
}
ao=9358522
ap=int32(*_u8(a,uint32(b)))
if ap==0{goto x
}
Q=b+1
j=ao
R=7
r=ap
y:aq=int32(*_u8(a,uint32(j)))
if r!=aq{B=j
C=r
goto e
}
if aq==0{B=j
C=r
goto e
}
if R==0{B=j
C=r
goto e
}
S=1
ar=j+S
as=int32(*_u8(a,uint32(Q)))
if as!=0{Q=Q+S
j=ar
R=R-S
r=as
goto y
}
B=ar
C=0
e:at=B
au=C
z:aO=int32(*_u8(a,uint32(at)))
if au-aO==0{goto A
}
az=8788387
aA=int32(*_u8(a,uint32(b)))
if aA==0{goto B
}
T=b+1
k=az
U=7
s=aA
C:aB=int32(*_u8(a,uint32(k)))
if s!=aB{D=k
E=s
goto f
}
if aB==0{D=k
E=s
goto f
}
if U==0{D=k
E=s
goto f
}
V=1
aC=k+V
aD=int32(*_u8(a,uint32(T)))
if aD!=0{T=T+V
k=aC
U=U-V
s=aD
goto C
}
D=aC
E=0
f:aE=D
aF=E
D:aR=int32(*_u8(a,uint32(aE)))
if aF-aR==0{goto E
}
W=b
F:aH=W+1
aI=int32(*_u8(a,uint32(W)))
if aI==44{e=aH
goto b
}
if aI!=0{W=aH
goto F
}
k:return
g:ab=1
g=d+ab
h=c+ab
goto a
h:aa=2
g=d+aa
h=c+aa
goto a
i:Z=3
g=d+Z
h=c+Z
goto a
G:Y=4
g=d+Y
h=c+Y
goto a
j:goto G
r:if ac!=0{b=e
goto s
}
goto k
t:ai=ad
aj=0
goto v
w:o=0
H:f=l1+o
p=b+o
ak=p+7
q=int32(*_u8(a,uint32(ak)))
if q==0{goto l
}
if q==44{goto l
}
if o==156{goto I
}
*_u8(a,uint32(f+60))=uint8(q)
al=p+8
v=int32(*_u8(a,uint32(al)))
if v==0{goto m
}
if v==44{goto m
}
*_u8(a,uint32(f+61))=uint8(v)
am=p+9
w=int32(*_u8(a,uint32(am)))
if w==0{goto n
}
if w==44{goto n
}
*_u8(a,uint32(f+62))=uint8(w)
an=p+10
x=int32(*_u8(a,uint32(an)))
if x==0{goto o
}
if x==44{goto o
}
*_u8(a,uint32(f+63))=uint8(x)
o=o+4
goto H
p:if P==0{e=O
goto b
}
if P==44{e=O
goto b
}
goto k
c:aN=0
*_u8(a,uint32(A))=uint8(aN)
O=y
P=z
goto p
l:y=ak
z=q
A=f+60
goto c
m:y=al
z=v
A=f+61
goto c
n:y=am
z=w
A=f+62
goto c
J:y=an
z=x
A=f+63
goto c
I: *_i32(a,uint32(l3))=1
aM=0
*_u8(a,uint32(X))=uint8(aM)
O=p+8
P=q
goto p
o:goto J
x:at=ao
au=0
goto z
A:av=int32(*_i8(a,uint32(b)+8))
if av==0{goto K
}
ax=av-48
if 9<uint32(ax&254){e=b+8
goto b
}
aQ= *_i32(a,uint32(l1)+220)
ay=aQ&-16|ax
*_i32(a,uint32(l2)+12)=ay
*_i32(a,uint32(l1)+220)=ay
e=b+9
goto b
K:aP= *_i32(a,uint32(l1)+220)
aw=aP& -16
*_i32(a,uint32(l2)+12)=aw
*_i32(a,uint32(l1)+220)=aw
return
B:aE=az
aF=0
goto D
E:aS= *_i32(a,uint32(l1)+220)
aG=aS|16
*_i32(a,uint32(l2)+12)=aG
*_i32(a,uint32(l1)+220)=aG
e=b+8
goto b
}
func Fn35131(m*base.Module,l0 int32)int32{a:=m.M
var u,v,w,e,ap,x,f,y,z,g,aq,A,ar,h,as,B int32
var i,C,D,j,at,E,F,k,au,G,av,H,I,J,K,L int32
var N,O,P,Q,l,aw,R,S,n,T,o,U,V,b,ax,W int32
var X,Y,Z,aa,ab,ac,ad,p,ay,ae,af,q,ag,r,ah,ai int32
var c,az,aj,ak,al,s,am,t,d,aA,an,aB,ao int32
if-64<=l0{if l0<=10512{u=l0+ -64
v=243
w=base.I32_div_s(base.I32_extend16_s(u),v)
e=base.I32_extend16_s(u-w*v)
if 20<=e{x=e+13
}else{ap=int32(*_i8(a,uint32(e)+uint32(_consts[166])))
x=ap
}
return x|(w&65535<<8+53248)|33554432
}
if uint32(l0)<=187659{f=l0-10513
y=243
z=base.I32_div_u_s(f,y)
g=f-z*y
if 20<=uint32(g){A=g+13
}else{aq=int32(*_i8(a,uint32(g)+uint32(_consts[166])))
A=aq
}
ar=base.I32_div_u_s(f,int32(59049))
h=base.I32_rem_u_s(z&65535,int32(243))
if 20<=uint32(h){B=h+13
}else{as=int32(*_i8(a,uint32(h)+uint32(_consts[166])))
B=as
}
return A|(ar<<16+16449536)|B<<8|50331648
}
i=l0-187660
C=243
D=base.I32_div_u_s(i,C)
j=i-D*C
if 20<=uint32(j){E=j+13
}else{at=int32(*_i8(a,uint32(j)+uint32(_consts[166])))
E=at
}
F=base.I32_div_u_s(i,int32(59049))
k=base.I32_rem_u_s(D,int32(243))
if 20<=uint32(k){G=k+13
}else{au=int32(*_i8(a,uint32(k)+uint32(_consts[166])))
G=au
}
if 1368640<=uint32(l0){H=F+13
}else{av=int32(*_i8(a,uint32(F)+uint32(_consts[166])))
H=av
}
return E|G<<8|H<<16| -33554432
}
if 4294956783<=uint32(l0){I= -64-l0
J=65535
K=243
L=base.I32_div_u_s(I&J,K)
N=I-L*K
O=N&J
if O!=0{P= -1
}else{P=0
}
if O!=0{Q=243-N
}else{Q=0
}
l=Q&65535
if 20<=uint32(l){R=l+13
}else{aw=int32(*_i8(a,uint32(l)+uint32(_consts[166])))
R=aw
}
return R|((P-L)<<8+20480)|33554432
}
if 4294779636<=uint32(l0){S= -10513-l0
n=243
T=base.I32_div_u_s(S,n)
o=S-T*n
U=0
V=T+base.B2i32(o!=U)
if o!=0{b=n-o
}else{b=U
}
if 20<=uint32(b){W=b+13
}else{ax=int32(*_i8(a,uint32(b)+uint32(_consts[166])))
W=ax
}
X=65535
Y=243
Z=base.I32_div_u_s(V&X,Y)
aa=V-Z*Y
ab=aa&X
if ab!=0{ac= -1
}else{ac=0
}
if ab!=0{ad=243-aa
}else{ad=0
}
p=ad&65535
if 20<=uint32(p){ae=p+13
}else{ay=int32(*_i8(a,uint32(p)+uint32(_consts[166])))
ae=ay
}
return W|((ac-Z)<<16+2424832)|ae<<8|50331648
}
af= -187660-l0
q=243
ag=base.I32_div_u_s(af,q)
r=af-ag*q
ah=0
ai=ag+base.B2i32(r!=ah)
if r!=0{c=q-r
}else{c=ah
}
if 20<=uint32(c){aj=c+13
}else{az=int32(*_i8(a,uint32(c)+uint32(_consts[166])))
aj=az
}
ak=243
al=base.I32_div_u_s(ai,ak)
s=ai-al*ak
if s!=0{am= -1
}else{am=0
}
t=am-al
if s!=0{d=243-s
}else{d=0
}
if 20<=uint32(d){an=d+13
}else{aA=int32(*_i8(a,uint32(d)+uint32(_consts[166])))
an=aA
}
if-223<=t{ao=t+256
}else{aB=int32(*_i8(a,uint32(t)+uint32(_consts[167])))
ao=aB
}
return aj|an<<8|ao<<16|553648128
}
func Fn36550(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var L,N,O,d,p,P,Q,b,q,R,S,T,U,V,W,r int32
var s,t,X,u,v,Y,w,x,Z,y,i,aa,z,A,B,C int32
var D,ab,ac,ad,ae,f,af,c,E,ag,F,ah,g,e,j,ai int32
var aj,G,k,H,I,J,ak,al,am,an,ao,K,ap,h,l,n int32
var aq int32
var o int64
_,_=ad,an
L=m.G0
N=m.G4
if L-N<65536{goto k
}
O=m.G0
m.G0=O-32
if l0==0{goto l
}
d= *_i32(a,uint32(l2)+12)
p= *_i32(a,uint32(l2)+8)
P=int32(*_u8(a,uint32(l0)+1))
if P&2!=0{goto m
}
af=m.G0
c=af-384
m.G0=c
*_i32(a,uint32(c)+372)=2
*_i32(a,uint32(c)+364)=d
*_i32(a,uint32(c)+360)=p
*_i32(a,uint32(c)+356)=6
*_i32(a,uint32(c)+368)=9836296
*_i32(a,uint32(c)+352)=9604561
E=Fn36455(m,l1,c+352,3,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
switch E{case 0,15,21,22,23,24,25,32:goto n
default:h=E
}
c:switch h-11{case 0:l=38
goto d
default:case 10:goto o
}
l=h
d:m.G0=c+384
n=l
e:aq=m.G0
m.G0=aq+32
return n
k:base.Wasm_trap_unreachable()
for{}
l:n=38
goto e
m:Q=m.G0
b=Q-384
m.G0=b
o=0
*_i64(a,uint32(b)+24)=o
*_i64(a,uint32(b)+16)=o
*_i64(a,uint32(b)+8)=o
q=b+8
R= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=R+1
S=128
*_u8(a,uint32(q))=uint8(S)
T=int32(*_u16(a,uint32(l1)+28))
U=Fn2321(m,T)
a=m.M
*_i32(a,uint32(q)+12)=U
V=0
*_u8(a,uint32(b)+13)=uint8(V)
W=16
*_u8(a,uint32(b)+9)=uint8(W)
if d!=0{goto p
}
*_i32(a,uint32(b)+36)=24
*_i32(a,uint32(b)+32)=b+8
w=1
x=Fn36455(m,l1,b+32,w,w)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
switch x{case 0,15,21,22,23,24,25,32,42:goto f
default:f=x
}
b:m.G0=b+384
n=f
goto e
f:y= *_i32(a,uint32(l1)+12)
if y!=0{goto q
}
g:i=Fn36535(m,l1,b+32,350,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if i!=0{goto r
}
if l2==0{goto h
}
A= *_i32(a,uint32(l2))
if A==0{goto h
}
B=b+32
C=Fn37997(m,B)
a=m.M
D=b+C+33
ab=Fn37997(m,D)
a=m.M
ac= *_i32(a,uint32(l2)+4)
ad=m.T0[A].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l1,B,C,D,ab,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
h:goto g
p:r=65535
s=d&r
t=8
X=(s<<(uint(t)%32)|int32(uint32(s)>>(uint(t)%32)))&r
*_u16(a,uint32(b)+10)=uint16(X)
u=8
*_i32(a,uint32(b)+16)=int32(uint32((d^base.I32_rotr(d,int32(16)))&-16711936)>>(uint(u)%32))^base.I32_rotr(d,u)
*_i32(a,uint32(b)+44)=d
*_i32(a,uint32(b)+40)=p
*_i32(a,uint32(b)+36)=24
*_i32(a,uint32(b)+32)=b+8
v=Fn36455(m,l1,b+32,2,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
switch v{case 0,15,21,22,23,24,25,32,42:goto f
default:f=v
goto b
}
a:return 0
q: *_i32(a,uint32(l1)+12)=y-1
goto g
r:if i!=21{f=i
goto b
}
z=0
*_i32(a,uint32(l1)+12)=z
f=z
goto b
n:F=Fn36535(m,l1,c,350,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if F!=24{h=F
goto c
}
g=c|5
e=g
i:j=e+1
ai=int32(*_i8(a,uint32(e)))
if uint32(ai-33)<94{e=j
goto i
}
aj=0
*_u8(a,uint32(e))=uint8(aj)
G=e
s:k=G+1
H=int32(*_i8(a,uint32(k)))
if base.B2i32(H==32)|base.B2i32(uint32(H-9)<5)==0{G=k
goto s
}
I=0
*_u8(a,uint32(k))=uint8(I)
if l2==I{goto j
}
J= *_i32(a,uint32(l2))
if J==0{goto j
}
ak=Fn37997(m,g)
a=m.M
al=Fn37997(m,j)
a=m.M
am= *_i32(a,uint32(l2)+4)
an=m.T0[J].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l1,g,ak,j,al,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
j:K=Fn36535(m,l1,c,350,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if K==24{e=g
goto i
}
h=K
goto c
o:l=0
goto d
}
func Fn36778(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var P,Q,C,p,b,R,S,T,U,s,D,at,V,W,X,Y int32
var j,k,q,au,E,F,Z,av,t,aa,ab,u,G,aw,ac,ad int32
var ae,af,f,g,l,ax,H,I,J,ay,ag,n,r,az,v,ah int32
var ai,w,K,aA,aj,ak,al,h,i,x,y,L,am,z,N,A int32
var an,ao,ap,c,d,e,aB,aq,aC,aD,o,ar,B,aE,aF,aG int32
var aH,as,aI,aJ,aK,O int32
P=0
Q=1
C= *_i32(a,uint32(l0))
p=l1-C
b= *_i32(a,uint32(l0)+4)
if uint32(b)<=uint32(p){j=l1
k=p
q=Q
goto c
}
R=int32(*_u8(a,uint32(l1)))
if R==48{goto n
}
if 8<uint32((R-49)&255){j=l1
k=p
q=Q
goto c
}
T=b+C
if b-1==p{c=T
d=b
e=P
goto a
}
U=l1+1
s=U
D=U-C
o:at=int32(*_u8(a,uint32(s)))
if 10<=uint32((at-48)&255){X=s
Y=D
goto g
}
V=1
W=D+V
if b!=W{s=s+V
D=W
goto o
}
c=T
d=b
e=P
a:aB=int32(*_u8(a,uint32(l0)+24))
if aB!=1{goto d
}
aq= *_i32(a,uint32(l0)+52)
aC=int32(*_u8(a,uint32(aq)+1))
if aC!=0{goto d
}
aD= *_i32(a,uint32(l0)+4)
if uint32(d)<uint32(aD){goto d
}
o=aq+4
ar= *_i32(a,uint32(l0)+12)
B=c-ar
aE=Fn36743(m,o,B)
a=m.M
if aE!=0{goto p
}
q:O=1
h:return O
c:if uint32(b)<=uint32(k){goto i
}
au=int32(*_u8(a,uint32(j)))
if au!=46{goto i
}
E=1
F=j+E
Z=k+E
if Z==b{c=F
d=b
e=E
goto a
}
av=int32(*_u8(a,uint32(F)))
if uint32((av-58)&255)<246{f=F
g=Z
l=1
goto j
}
t=k+2
if uint32(t)<uint32(b){goto r
}
aa=t
s:ab=j+2
if uint32(b)<=uint32(t){af=ab
goto k
}
u=ab
G=t
t:aw=int32(*_u8(a,uint32(u)))
if uint32((aw-48)&255)<10{goto u
}
f=u
g=G
l=q
j:if uint32(b)<=uint32(g){h=f
i=g
x=l
goto b
}
ax=int32(*_u8(a,uint32(f)))
if ax|32!=101{h=f
i=g
x=l
goto b
}
H=1
I=f+H
J=g+H
if uint32(b)<=uint32(J){n=I
r=J
goto l
}
ay=int32(*_u8(a,uint32(I)))
switch ay-43{case 0,2:goto v
default:n=I
r=J
}
l:if b==r{goto w
}
az=int32(*_u8(a,uint32(n)))
if uint32((az-58)&255)<246{goto x
}
v=r+1
if uint32(v)<uint32(b){goto y
}
ah=v
z:ai=n+1
if uint32(b)<=uint32(v){ap=ai
goto A
}
w=ai
K=v
B:aA=int32(*_u8(a,uint32(w)))
if 10<=uint32((aA-48)&255){h=w
i=K
x=l
goto b
}
aj=1
ak=w+aj
al=K+aj
if uint32(al)<uint32(b){w=ak
K=al
goto B
}
ap=ak
A:c=ap
d=ah
e=l
goto a
g:j=X
k=Y
q=0
goto c
n:S=1
X=l1+S
Y=p+S
goto g
i:f=j
g=k
l=q
goto j
r:aa=b
goto s
k:c=af
d=aa
e=q
goto a
u:ac=1
ad=u+ac
ae=G+ac
if uint32(ae)<uint32(b){u=ad
G=ae
goto t
}
af=ad
goto k
b:if uint32(b)<=uint32(i){goto m
}
y=int32(*_i8(a,uint32(h)))
if uint32((y-48)&255)<10{goto e
}
if uint32((y&-33-65)&255)<26{goto e
}
if y==95{goto e
}
if 0<=y{goto m
}
e:L=1
am=i+L
if b!=am{goto C
}
D:c=h+(b-i)
d=b
e=L
goto a
v:ag=2
n=f+ag
r=g+ag
goto l
w:c=n
d=b
e=H
goto a
x:h=n
i=r
x=1
goto b
y:ah=b
goto z
m:c=h
d=i
e=x
goto a
C:z=h+1
N=am
E:A=int32(*_i8(a,uint32(z)))
if uint32((A-48)&255)<10{goto f
}
if uint32((A&-33-65)&255)<26{goto f
}
if A==95{goto f
}
if!(A<0){c=z
d=N
e=L
goto a
}
f:an=1
ao=N+an
if b!=ao{z=z+an
N=ao
goto E
}
goto D
d:aK= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=aK
*_i32(a,uint32(l0)+16)=c
if e!=0{O=15
goto h
}
O=0
goto h
p:if B!=0{goto F
}
G:aH= *_i32(a,uint32(o)+4)
as=aH+B
*_i32(a,uint32(o)+4)=as
aI= *_i32(a,uint32(o))
aJ=0
*_u8(a,uint32(aI+as))=uint8(aJ)
goto q
F:aF= *_i32(a,uint32(o))
aG= *_i32(a,uint32(o)+4)
base.MemoryCopy(m,aF+aG,ar,B)
goto G
}
func Fn37043(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,f int32
var w,x,g,y,z,ac,h,ad,ae,af,ag,i,ah,ai,aj,ak int32
var b,j,c,A,d,al,k,B,am,e,C,l,n,o,D,p int32
var E,an,F,ao,G,q,r,H,ap,aq,I,s,t,J,ar,K int32
var u,v,L,as,at int32
N= *_i32(a,uint32(l2))
O=4
P= *_i32(a,uint32(l2+O))
Q=8
R= *_i32(a,uint32(l2+Q))
S=12
T= *_i32(a,uint32(l2+S))
U= *_i32(a,uint32(l1))
V= *_i32(a,uint32(l1+O))
W= *_i32(a,uint32(l1+Q))
X= *_i32(a,uint32(l1+S))
Y= *_i32(a,uint32(l2+16))
Z= *_i32(a,uint32(l2+28))
aa= *_i32(a,uint32(l2+24))
ab= *_i32(a,uint32(l2+20))
f=2036477234
w=ab
x=Y
g=1634760805
y=N
z=U
ac=V
h=1797285236
ad=P
ae=R
af=T
ag=W
i=857760878
ah=aa
ai=X
aj=Z
ak=0
for{b=7
j=base.I32_rotl(w+g,b)^af
c=9
A=base.I32_rotl(j+g,c)^ag
d=13
al=base.I32_rotl(A+j,d)^w
k=ae^base.I32_rotl(x+h,b)
B=base.I32_rotl(k+h,c)^ac
am=base.I32_rotl(B+k,d)^x
e=18
C=base.I32_rotl(am+B,e)^h
l=base.I32_rotl(f+z,b)^aj
n=al^base.I32_rotl(C+l,b)
o=base.I32_rotl(y+i,b)^ai
D=base.I32_rotl(o+i,c)^ah
p=base.I32_rotl(n+C,c)^D
E=base.I32_rotl(p+n,d)^l
an=base.I32_rotl(E+p,e)^C
F=base.I32_rotl(f+l,c)^ad
ao=base.I32_rotl(l+F,d)^z
G=base.I32_rotl(ao+F,e)^f
q=base.I32_rotl(G+o,b)^am
r=base.I32_rotl(q+G,c)^A
H=base.I32_rotl(r+q,d)^o
ap=base.I32_rotl(H+r,e)^G
aq=base.I32_rotl(o+D,d)^y
I=base.I32_rotl(D+aq,e)^i
s=base.I32_rotl(I+j,b)^ao
t=B^base.I32_rotl(s+I,c)
J=base.I32_rotl(t+s,d)^j
ar=base.I32_rotl(J+t,e)^I
K=base.I32_rotl(A+al,e)^g
u=base.I32_rotl(K+k,b)^aq
v=base.I32_rotl(u+K,c)^F
L=base.I32_rotl(v+u,d)^k
as=base.I32_rotl(L+v,e)^K
at=ak+2
if uint32(at)<20{f=ap
w=n
x=q
g=as
y=u
z=s
ac=t
h=an
ad=v
ae=L
af=J
ag=r
i=ar
ah=p
ai=H
aj=E
ak=at
continue
}
break
break
}
*_i32(a,uint32(l0+60))=an+1797285236
*_i32(a,uint32(l0+56))=E+Z
*_i32(a,uint32(l0+52))=p+aa
*_i32(a,uint32(l0+48))=n+ab
*_i32(a,uint32(l0+44))=q+Y
*_i32(a,uint32(l0+40))=ap+2036477234
*_i32(a,uint32(l0+36))=H+X
*_i32(a,uint32(l0+32))=r+W
*_i32(a,uint32(l0+28))=t+V
*_i32(a,uint32(l0+24))=s+U
*_i32(a,uint32(l0+20))=ar+857760878
*_i32(a,uint32(l0+16))=J+T
*_i32(a,uint32(l0+12))=L+R
*_i32(a,uint32(l0+8))=v+P
*_i32(a,uint32(l0+4))=u+N
*_i32(a,uint32(l0))=as+1634760805
return
}
func Fn37183(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,aC,c,aD,aE,X,q,aF,t,aG,aH,aI,Y,r,aJ,aK int32
var Z,aL,aa,aM,aN,aO,aP,aQ,aR,aS,aT,aU,ab,e,ac,g int32
var u,v,w,ad,aV,ae,h,x,y,af,aW,ag,i,z,A,B int32
var ah,aX,ai,j,aj,aY,ak,C,aZ,f,al,s,D,E,F,am int32
var a0,an,k,G,H,ao,a1,ap,l,I,J,K,aq,a2,ar,n int32
var a3,L,a4,N,O,P,as,a5,at,o,au,Q,av,R,S,T int32
var aw,a6,ax,p,ay,a7,az,a8,a9,U,ba,bb,bc,bd,aA,V int32
var be,bf,bg,bh,bi,bj,aB,W,bk,b int32
_,_,_=aN,ba,bg
d=0
aC=m.G0
c=aC-80
m.G0=c
if l0==d{b=d
goto a
}
if l4==0{b=d
goto a
}
aD= *_i32(a,uint32(l4)+4)
if aD!=1{b=d
goto a
}
if l3==0{goto q
}
aP=int32(*_u8(a,uint32(l3)))
if aP!=120{goto c
}
aQ=int32(*_u8(a,uint32(l3)+1))
if aQ!=109{goto c
}
aR=int32(*_u8(a,uint32(l3)+2))
if aR!=108{goto c
}
aS=int32(*_u8(a,uint32(l3)+3))
if aS!=0{goto c
}
aT=Fn15433(m,l4,l3)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
b=aT
a:m.G0=c+80
return b
c:ab= *_i32(a,uint32(l4)+48)
if ab!=0{goto r
}
s:C= *_i32(a,uint32(l4)+20)
if C==0{goto d
}
aZ= *_i32(a,uint32(C)+4)
if aZ!=1{goto d
}
f= *_i32(a,uint32(C)+36)
if f==0{goto e
}
al=0
s= *_i32(a,uint32(f)+12)
if base.B2i32(l3==al)==base.B2i32(s!=al){goto e
}
if l3==0{goto t
}
if s==l3{goto u
}
if s==0{goto v
}
if l3==0{goto w
}
G=s
H=l3
x:ao=int32(*_u8(a,uint32(G)))
a1=int32(*_u8(a,uint32(H)))
if ao!=a1{goto y
}
ap=1
if ao!=0{G=G+ap
H=H+ap
goto x
}
l=1
f:if l==0{goto e
}
I= *_i32(a,uint32(f)+8)
if I==l2{goto z
}
if I==0{goto A
}
if l2==0{goto B
}
J=I
K=l2
C:aq=int32(*_u8(a,uint32(J)))
a2=int32(*_u8(a,uint32(K)))
if aq!=a2{goto D
}
ar=1
if aq!=0{J=J+ar
K=K+ar
goto C
}
n=1
g:if n!=0{b=f
goto a
}
e:a3= *_i32(a,uint32(l4)+20)
L=Fn15433(m,a3,l3)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if L==0{goto d
}
N= *_i32(a,uint32(L)+8)
if N==l2{goto E
}
if N==0{goto F
}
if l2==0{goto G
}
O=N
P=l2
H:as=int32(*_u8(a,uint32(O)))
a5=int32(*_u8(a,uint32(P)))
if as!=a5{goto I
}
at=1
if as!=0{O=O+at
P=P+at
goto H
}
o=1
h:if o!=0{b=L
goto a
}
au= *_i32(a,uint32(l4)+44)
if au==0{goto d
}
Q=au
J:av= *_i32(a,uint32(Q)+36)
if av==0{goto n
}
R= *_i32(a,uint32(av)+12)
if R==l3{goto K
}
if R==0{goto L
}
if l3==0{goto M
}
S=R
T=l3
N:aw=int32(*_u8(a,uint32(S)))
a6=int32(*_u8(a,uint32(T)))
if aw!=a6{goto O
}
ax=1
if aw!=0{S=S+ax
T=T+ax
goto N
}
p=1
i:if p==0{goto n
}
ay=Fn15434(m,l4,l2)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
if ay==0{goto o
}
b=ay
goto a
q:if l2!=0{goto P
}
Q:X= *_i32(a,uint32(l4)+48)
if X!=0{goto R
}
S:r= *_i32(a,uint32(l4)+20)
if r==0{b=d
goto a
}
aJ= *_i32(a,uint32(r)+4)
if aJ!=1{b=d
goto a
}
aK= *_i32(a,uint32(r)+36)
if aK==0{b=d
goto a
}
Z=Fn15433(m,r,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if Z==0{b=d
goto a
}
aa= *_i32(a,uint32(Z)+8)
if aa==0{b=d
goto a
}
aM=int32(*_u8(a,uint32(aa)))
if aM==0{b=d
goto a
}
aN=Fn15353(m,l4,9844351,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
b=d
goto a
P:aE=int32(*_u8(a,uint32(l2)))
if aE!=0{goto c
}
goto Q
R:q=X
T:aF= *_i32(a,uint32(q)+12)
if aF==0{goto U
}
Y= *_i32(a,uint32(q))
if Y!=0{q=Y
goto T
}
goto S
U:t= *_i32(a,uint32(q)+8)
if t==0{b=d
goto a
}
aG=int32(*_u8(a,uint32(t)))
if aG==0{b=d
goto a
}
aH= *_i32(a,uint32(l4)+8)
*_i32(a,uint32(c)+4)=aH
*_i32(a,uint32(c))=t
Fn37099(m,l0,0,l1,9821875,c)
a=m.M
aI=m.ExcPending
if aI==0{b=d
goto a
}
b:return 0
o: *_i32(a,uint32(c)+36)=1
if l3!=0{goto V
}
U=8566279
W: *_i32(a,uint32(c)+32)=U
ba=Fn37958(m,c+48,30,9091855,c+32)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
bc=Fn15433(m,l4,c+48)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
aA=bc
V=2
X:if aA==0{goto Y
}
*_i32(a,uint32(c)+16)=U
*_i32(a,uint32(c)+20)=V
bg=Fn37958(m,c+48,30,9091855,c+16)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
bi=Fn15433(m,l4,c+48)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
aB=V+1
if aB!=1001{aA=bi
V=aB
goto X
}
W=0
Fn37099(m,l0,W,l1,8492374,W)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
b=W
goto a
r:e=ab
Z:ac=0
g= *_i32(a,uint32(e)+12)
if base.B2i32(l3==ac)==base.B2i32(g!=ac){goto p
}
if l3==g{goto aa
}
if g==l3{goto ab
}
if g==0{goto ac
}
if l3==0{goto ad
}
x=g
y=l3
ae:af=int32(*_u8(a,uint32(x)))
aW=int32(*_u8(a,uint32(y)))
if af!=aW{goto af
}
ag=1
if af!=0{x=x+ag
y=y+ag
goto ae
}
i=1
j:if i==0{goto p
}
z= *_i32(a,uint32(e)+8)
if z==l2{goto ag
}
if z==0{goto ah
}
if l2==0{goto ai
}
A=z
B=l2
aj:ah=int32(*_u8(a,uint32(A)))
aX=int32(*_u8(a,uint32(B)))
if ah!=aX{goto ak
}
ai=1
if ah!=0{A=A+ai
B=B+ai
goto aj
}
j=1
k:if j!=0{b=e
goto a
}
al:aj=Fn15434(m,l4,l2)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
if aj!=0{b=aj
goto a
}
goto o
p:ak= *_i32(a,uint32(e))
if ak!=0{e=ak
goto Z
}
goto s
aa:u= *_i32(a,uint32(e)+8)
if u==l2{goto am
}
if u==0{goto an
}
if l2==0{goto ao
}
v=u
w=l2
ap:ad=int32(*_u8(a,uint32(v)))
aV=int32(*_u8(a,uint32(w)))
if ad!=aV{goto aq
}
ae=1
if ad!=0{v=v+ae
w=w+ae
goto ap
}
h=1
l:if h==0{goto al
}
b=e
goto a
am:h=1
goto l
an:h=0
goto l
ao:h=0
goto l
aq:h=0
goto l
ab:i=1
goto j
ac:i=0
goto j
ad:i=0
goto j
af:i=0
goto j
ag:j=1
goto k
ah:j=0
goto k
ai:j=0
goto k
ak:j=0
goto k
d:a8=Fn15353(m,l4,l2,l3)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
b=a8
goto a
t:D= *_i32(a,uint32(f)+8)
if D==l2{goto ar
}
if D==0{goto as
}
if l2==0{goto at
}
E=D
F=l2
au:am=int32(*_u8(a,uint32(E)))
a0=int32(*_u8(a,uint32(F)))
if am!=a0{goto av
}
an=1
if am!=0{E=E+an
F=F+an
goto au
}
k=1
m:if k==0{goto e
}
b=f
goto a
ar:k=1
goto m
as:k=0
goto m
at:k=0
goto m
av:k=0
goto m
u:l=1
goto f
v:l=0
goto f
w:l=0
goto f
y:l=0
goto f
z:n=1
goto g
A:n=0
goto g
B:n=0
goto g
D:n=0
goto g
E:o=1
goto h
F:o=0
goto h
G:o=0
goto h
I:o=0
goto h
n:az= *_i32(a,uint32(Q)+24)
if az!=0{Q=az
goto J
}
goto d
K:p=1
goto i
L:p=0
goto i
M:p=0
goto i
O:p=0
goto i
V:U=l3
goto W
Y:be=Fn15353(m,l4,l2,c+48)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
b=be
goto a
}
func Fn37214(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,bK,bL,y,n,O,au,bM,e,av,bN,P,bO,z,A,aw int32
var ax,ay,bP,az,aA,bQ,q,r,aB,bR,bS,bT,bU,aC,B,h int32
var aD,bV,s,C,aE,bW,f,aF,aG,aH,bX,aI,aJ,d,aK,Q int32
var aL,i,aM,aN,bY,bZ,R,S,b0,b1,T,t,aO,D,aP,aQ int32
var aR,g,aS,aT,E,F,U,aU,G,aV,aW,aX,aY,aZ,V,a0 int32
var W,a1,a2,b2,b3,b4,b5,b6,b7,b8,a3,a4,X,u,a5,a6 int32
var a7,a8,a9,ba,bb,bc,Y,bd,be,bf,b9,ca,cb,cc,cd,ce int32
var cf,bg,bh,Z,j,k,aa,ab,cg,ch,ci,cj,H,I,ck,cl int32
var bi,bj,bk,ac,v,c,cm,cn,ad,bl,co,bm,cp,cq,cr,w int32
var o,cs,bn,bo,J,bp,bq,br,ae,ct,af,b,K,ag,bs,ah int32
var bt,ai,x,cu,bu,cv,bv,aj,bw,cw,cx,ak,cy,al,cz,cA int32
var cB,cC,cD,am,cE,bx,an,cF,ao,cG,cH,ap,by,cI,cJ,cK int32
var cL,aq,cM,p,cN,ar,cO,cP,cQ,cR,cS,bz,L,as,bA,bB int32
var bC,bD,bE,cT,at,bF,bG,bH,bI,bJ,cU,cV,cW,cX,l,cY int32
_,_=cP,cR
N=0
bK=m.G0
bL=m.G4
if bK-bL<65536{goto r
}
y=m.G0
n=y+ -64
m.G0=n
O=0
if l0==O{e=O
goto i
}
au= *_i32(a,uint32(l0)+12)
if au==0{e=O
goto i
}
bM= *_i32(a,uint32(au)+100)
e=bM
i:switch l1{case 0:goto s
case 1:goto t
default:}
*_i32(a,uint32(n))=l1
bm=0
Fn37099(m,e,bm,bm,9770763,n)
a=m.M
cp=m.ExcPending
if cp!=0{goto b
}
*_i32(a,uint32(l0)+8)=12
l=N
c:Fn16142(m,l)
a=m.M
cY=m.ExcPending
if cY!=0{goto b
}
m.G0=n- -64
return
r:base.Wasm_trap_unreachable()
for{}
h:cs= *_i32(a,uint32(w)+4)
if cs!=18{goto u
}
bo= *_i32(a,uint32(w)+12)
if bo!=0{goto v
}
J=9844351
w:if J==0{goto x
}
bp=Fn37997(m,J)
a=m.M
bq=0
if bq<bp{goto y
}
br=bq
z:ae=br
A:ct= *_i32(a,uint32(w))
af=J
b=ct
K=ae<<1+32
ag=ae
B:bs=0
ah= *_i32(a,uint32(b)+4)
if 13<uint32(ah){ai=bs
goto j
}
bt=int32(1)<<(uint(ah)%32)
if bt&410==0{goto C
}
ai=b+52
j:x=ai
k:if x==0{goto D
}
bv=0
aj= *_i32(a,uint32(b)+4)
if 13<uint32(aj){ak=bv
goto l
}
bw=int32(1)<<(uint(aj)%32)
if bw&410==0{goto E
}
cx=int32(*_u16(a,uint32(b)+58))
ak=int32(uint32(cx)>>12)
l:al=ak
m:if al&2!=0{goto F
}
cA= *_i32(a,uint32(b)+4)
if cA!=3{goto n
}
cB=int32(*_u16(a,uint32(b)+56))
if cB!=65535{goto n
}
cC=0
*_u16(a,uint32(b)+56)=uint16(cC)
G:bx= *_i32(a,uint32(e)+280)
if bx== -1{goto H
}
ao=bx+1
*_i32(a,uint32(x))=ao
*_i32(a,uint32(e)+280)=ao
cG= *_i32(a,uint32(b)+32)
cH= *_i32(a,uint32(e)+232)
if cG==cH{goto I
}
J:ap= *_i32(a,uint32(b)+4)
if 13<uint32(ap){goto g
}
by=int32(1)<<(uint(ap)%32)
if by&410==0{goto K
}
cJ=int32(*_u16(a,uint32(b)+58))
cK=cJ|8192
*_u16(a,uint32(b)+58)=uint16(cK)
g:aq=ao
L:cM= *(*int32)(unsafe.Add(a,_consts[168]))
p=m.T0[cM].(func(*base.Module,int32)int32)(m,K)
a=m.M
cN=m.ExcPending
if cN!=0{goto b
}
if p==0{goto M
}
if af==0{goto N
}
*_i32(a,uint32(n)+48)=aq
cR=Fn37958(m,p,K,8560753,y+-16)
a=m.M
cS=m.ExcPending
if cS!=0{goto b
}
bz=Fn37997(m,p)
a=m.M
if ag!=0{goto O
}
bJ=bz
P:cU=0
*_u8(a,uint32(bJ+p))=uint8(cU)
Q:cV=Fn16176(m,p)
a=m.M
cW=m.ExcPending
if cW!=0{goto b
}
Fn16145(m,l0,cV)
a=m.M
cX=m.ExcPending
if cX!=0{goto b
}
l=o
goto c
s:cq= *_i32(a,uint32(l0)+12)
cr= *_i32(a,uint32(cq)+4)
w=cr
o=N
goto h
t:av= *_i32(a,uint32(l0)+16)
if av!=0{goto R
}
S: *_i32(a,uint32(l0)+8)=11
P=0
Fn37099(m,e,P,P,9728134,P)
a=m.M
bO=m.ExcPending
if bO!=0{goto b
}
l=N
goto c
T:z=0
if l0==z{q=z
goto o
}
A= *_i32(a,uint32(l0)+20)
if A<=0{q=z
goto o
}
aw=1
ax=A-aw
*_i32(a,uint32(l0)+20)=ax
ay= *_i32(a,uint32(l0)+28)
if A!=aw{goto U
}
az=z
V: *_i32(a,uint32(l0)+16)=az
aA=ay+ax<<2
bQ= *_i32(a,uint32(aA))
*_i32(a,uint32(aA))=0
q=bQ
o:r= *_i32(a,uint32(q)+4)
if r!=0{goto W
}
X:bR=Fn16175(m,9844351)
a=m.M
bS=m.ExcPending
if bS!=0{goto b
}
Fn16145(m,l0,bR)
a=m.M
bT=m.ExcPending
if bT!=0{goto b
}
l=q
goto c
R:bN= *_i32(a,uint32(av))
if bN==1{goto T
}
goto S
b:return
Y:bU= *_i32(a,uint32(r)+8)
aC= *_i32(a,uint32(bU))
if aB==1{w=aC
o=q
goto h
}
B=4
h=aC
aD=1
Z:bV= *_i32(a,uint32(r)+8)
s= *_i32(a,uint32(bV+B))
C=0
if h==C{goto aa
}
if s==0{goto ab
}
if h==s{goto ac
}
aE= *_i32(a,uint32(h)+4)
if aE!=2{goto ad
}
bW= *_i32(a,uint32(h)+20)
f=bW
aF=1
aG=h
ae:aH= *_i32(a,uint32(s)+4)
if aH!=2{goto af
}
bX= *_i32(a,uint32(s)+20)
aI=s
aJ=1
d=bX
ag:if f==d{goto ah
}
i=1
aM= *_i32(a,uint32(f)+4)
if aM==18{v=i
goto d
}
aN= *_i32(a,uint32(d)+4)
if aN==18{v=i
goto d
}
bY= *_i32(a,uint32(d)+28)
if f==bY{v=i
goto d
}
bZ= *_i32(a,uint32(d)+24)
if bZ==f{goto ai
}
if aM!=1{t=i
goto f
}
if aN!=1{t=i
goto f
}
R= *_i32(a,uint32(f)+40)
if 0<=R{t=i
goto f
}
S= *_i32(a,uint32(d)+40)
if 0<=S{t=i
goto f
}
b0= *_i32(a,uint32(f)+32)
b1= *_i32(a,uint32(d)+32)
if b0!=b1{t=i
goto f
}
if S<R{goto aj
}
T= -1
ak:if R!=S{v=T
goto d
}
t=T
f:aO= *_i32(a,uint32(d)+20)
if aO==0{goto al
}
D=aO
aP=0
am:if D==f{goto an
}
aQ=aP+1
aR= *_i32(a,uint32(D)+20)
if aR!=0{D=aR
aP=aQ
goto am
}
g=aQ
aS=D
ao:aT= *_i32(a,uint32(f)+20)
if aT==0{goto ap
}
E=0
F=aT
U=1-g
aq:if d==F{goto ar
}
aU=1
G=E+aU
aV= *_i32(a,uint32(F)+20)
if aV!=0{E=G
F=aV
U=U+aU
goto aq
}
if F!=aS{goto as
}
if E<g{X=f
u=G
goto p
}
aW=E-g
if(aW+1)&7!=0{goto at
}
a0=G
W=f
au:if uint32(aW)<7{X=W
u=g
goto p
}
a1=a0
a2=W
av:b2= *_i32(a,uint32(a2)+20)
b3= *_i32(a,uint32(b2)+20)
b4= *_i32(a,uint32(b3)+20)
b5= *_i32(a,uint32(b4)+20)
b6= *_i32(a,uint32(b5)+20)
b7= *_i32(a,uint32(b6)+20)
b8= *_i32(a,uint32(b7)+20)
a3= *_i32(a,uint32(b8)+20)
a4=a1-8
if g<a4{a1=a4
a2=a3
goto av
}
X=a3
u=g
p:if g<=u{Z=d
goto q
}
a5=(g-u)&7
if a5==0{goto aw
}
a6=d
a7=g
a8=a5
ax:a9=1
ba=a7-a9
bb= *_i32(a,uint32(a6)+20)
bc=a8-a9
if bc!=0{a6=bb
a7=ba
a8=bc
goto ax
}
Y=bb
bd=ba
ay:if 4294967288<uint32(u-g){Z=Y
goto q
}
be=Y
bf=bd
az:b9= *_i32(a,uint32(be)+20)
ca= *_i32(a,uint32(b9)+20)
cb= *_i32(a,uint32(ca)+20)
cc= *_i32(a,uint32(cb)+20)
cd= *_i32(a,uint32(cc)+20)
ce= *_i32(a,uint32(cd)+20)
cf= *_i32(a,uint32(ce)+20)
bg= *_i32(a,uint32(cf)+20)
bh=bf-8
if u<bh{be=bg
bf=bh
goto az
}
Z=bg
q:j=Z
k=X
aA:aa= *_i32(a,uint32(k)+20)
ab= *_i32(a,uint32(j)+20)
if aa==ab{goto aB
}
if aa==0{goto aC
}
if ab!=0{j=ab
k=aa
goto aA
}
c= -2
a:if c== -1{goto aD
}
ad=h
aE:bl=aD+1
co= *_i32(a,uint32(r))
if bl<co{B=B+4
h=ad
aD=bl
goto Z
}
w=ad
o=q
goto h
U:bP= *_i32(a,uint32(ay+A<<2-8))
az=bP
goto V
W:aB= *_i32(a,uint32(r))
if 0<aB{goto Y
}
goto X
aa:c= -2
goto a
ab:c= -2
goto a
ac:c=0
goto a
ad:f=h
aF=C
aG=0
goto ae
d:c=v
goto a
af:aI=C
aJ=C
d=s
goto ag
ah:if aF==aJ{goto aF
}
if aH==2{goto aG
}
aL= -1
aH:c=aL
goto a
aF:if aE!=2{goto aI
}
aK=aI
aJ:Q= *_i32(a,uint32(aK)+28)
if Q!=0{goto aK
}
c= -1
goto a
aI:c=0
goto a
aK:if Q!=aG{aK=Q
goto aJ
}
v=1
goto d
aG:aL=1
goto aH
ai:c= -1
goto a
aj:T=1
goto ak
al:g=0
aS=d
goto ao
an:c=1
goto a
ap:c= -2
goto a
ar:c= -1
goto a
as:c= -2
goto a
at:aX=f
aY=0
aL:aZ= *_i32(a,uint32(aX)+20)
V=aY+1
if U&7!=V{aX=aZ
aY=V
goto aL
}
a0=G-V
W=aZ
goto au
aw:Y=d
bd=g
goto ay
aB:cg= *_i32(a,uint32(j)+28)
if cg==k{goto aM
}
ch= *_i32(a,uint32(j)+24)
if ch==k{goto aN
}
ci= *_i32(a,uint32(k)+4)
if ci!=1{goto e
}
cj= *_i32(a,uint32(j)+4)
if cj!=1{goto e
}
H= *_i32(a,uint32(k)+40)
if 0<=H{goto e
}
I= *_i32(a,uint32(j)+40)
if 0<=I{goto e
}
ck= *_i32(a,uint32(k)+32)
cl= *_i32(a,uint32(j)+32)
if ck!=cl{goto e
}
if H==I{goto e
}
if H<I{goto aO
}
bi=t
aP:if I<H{goto aQ
}
bj=bi
aR:c=bj
goto a
aC:c= -2
goto a
aM:c=1
goto a
aN:c= -1
goto a
e:bk=k
aS:ac= *_i32(a,uint32(bk)+24)
if ac==0{goto aT
}
if j!=ac{bk=ac
goto aS
}
v=1
goto d
aO:bi= -1
goto aP
aQ:bj=1
goto aR
aT:c= -1
goto a
aD:cm= *_i32(a,uint32(r)+8)
cn= *_i32(a,uint32(cm+B))
ad=cn
goto aE
u:bn=0
af=bn
b=w
K=30
ag=bn
goto B
v:J=bo
goto w
x:ae=0
goto A
y:br=bp
goto z
aU:x=b+84
goto k
C:if bt&8704!=0{goto aU
}
if ah!=2{ai=bs
goto j
}
x=b+44
goto k
D:cu= *_i32(a,uint32(b)+4)
*_i32(a,uint32(n)+16)=cu
bu=0
Fn37099(m,e,bu,bu,9771647,y+-48)
a=m.M
cv=m.ExcPending
if cv!=0{goto b
}
*_i32(a,uint32(l0)+8)=11
l=o
goto c
aV:cy= *_i32(a,uint32(b)+92)
al=cy>>27
goto m
E:if bw&8704!=0{goto aV
}
if aj!=2{ak=bv
goto l
}
cw= *_i32(a,uint32(b)+40)
al=int32(uint32(cw)>>27)
goto m
F:cz= *_i32(a,uint32(x))
aq=cz
goto L
n:cD= *_i32(a,uint32(x))
if cD==0{goto G
}
am=0
Fn37099(m,e,am,am,9728184,am)
a=m.M
cE=m.ExcPending
if cE!=0{goto b
}
*_i32(a,uint32(l0)+8)=15
l=o
goto c
H:an=0
Fn37099(m,e,an,an,9723665,an)
a=m.M
cF=m.ExcPending
if cF!=0{goto b
}
*_i32(a,uint32(l0)+8)=15
l=o
goto c
I: *_i32(a,uint32(e)+276)=1
goto J
aW:cL= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=cL|268435456
goto g
K:if by&8704!=0{goto aW
}
if ap!=2{goto g
}
cI= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+40)=cI|268435456
goto g
M:ar=0
Fn37099(m,e,ar,ar,9722620,ar)
a=m.M
cO=m.ExcPending
if cO!=0{goto b
}
*_i32(a,uint32(l0)+8)=15
l=o
goto c
N: *_i32(a,uint32(n)+32)=aq
cP=Fn37958(m,p,K,8442297,y+-32)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto b
}
goto Q
O:L=af
as=bz
bA=ag
aX:bB=as+p
bC=int32(*_u8(a,uint32(L)))
bD=int32(uint32(bC)>>4)
if uint32(bC)<160{goto aY
}
bE=bD+55
aZ: *_u8(a,uint32(bB))=uint8(bE)
cT=int32(*_u8(a,uint32(L)))
at=cT&15
if uint32(at)<10{goto a0
}
bF=at+55
a1: *_u8(a,uint32(bB+1))=uint8(bF)
bG=1
bH=as+2
bI=bA-bG
if bI!=0{L=L+bG
as=bH
bA=bI
goto aX
}
bJ=bH
goto P
aY:bE=bD|48
goto aZ
a0:bF=at|48
goto a1
}
func Fn37288(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,aR,aS,aT,aU,ac,e,aV,ad,t,ae,u,v,af,aW,ag int32
var f,w,ah,x,y,ai,aX,aj,g,aY,aZ,a0,a1,ak,al,c int32
var a2,am,z,an,A,B,ao,a3,ap,h,C,aq,D,E,ar,a4 int32
var as,i,a5,a6,a7,a8,at,F,au,G,H,av,a9,aw,j,I int32
var ax,J,K,ay,ba,az,k,L,aA,N,O,aB,bb,aC,l,bc int32
var bd,be,bf,bg,aD,P,aE,Q,R,aF,bh,aG,n,S,aH,T int32
var U,aI,bi,aJ,o,V,aK,W,X,aL,bj,aM,p,bk,bl,bm int32
var bn,aN,bo,b,bp,Y,bq,br,bs,bt,bu,bv,aO,Z,bw,bx int32
var by,bz,bA,aa,bB,aP,ab,aQ,bC,q,d,bD int32
var r int64
s=0
aR=m.G0
aS=m.G4
if aR-aS<65536{goto u
}
aT=m.G0
m.G0=aT-32
if l0==0{q=s
goto c
}
if l1==0{q=s
goto c
}
aU= *_i32(a,uint32(l1)+4)
if aU!=1{q=s
goto c
}
ac= *_i32(a,uint32(l1)+24)
if ac!=0{goto v
}
w:al= *_i32(a,uint32(l1)+20)
if al==0{goto e
}
c=al
x:a2= *_i32(a,uint32(c)+4)
switch a2-1{case 0:goto y
default:case 8:goto r
}
f:at= *_i32(a,uint32(c)+36)
if at==0{goto g
}
F= *_i32(a,uint32(at)+8)
au=8562254
if F==au{goto z
}
if F==0{goto A
}
G=F
H=au
B:av=int32(*_u8(a,uint32(G)))
a9=int32(*_u8(a,uint32(H)))
if av!=a9{goto C
}
aw=1
if av!=0{G=G+aw
H=H+aw
goto B
}
j=1
h:if j==0{goto g
}
I= *_i32(a,uint32(c)+8)
ax=8721985
if I==ax{goto D
}
if I==0{goto E
}
J=I
K=ax
F:ay=int32(*_u8(a,uint32(J)))
ba=int32(*_u8(a,uint32(K)))
if ay!=ba{goto G
}
az=1
if ay!=0{J=J+az
K=K+az
goto F
}
k=1
i:if k!=0{goto e
}
L= *_i32(a,uint32(c)+8)
aA=8496566
if L==aA{goto H
}
if L==0{goto I
}
N=L
O=aA
J:aB=int32(*_u8(a,uint32(N)))
bb=int32(*_u8(a,uint32(O)))
if aB!=bb{goto K
}
aC=1
if aB!=0{N=N+aC
O=O+aC
goto J
}
l=1
j:if l==0{goto g
}
bc= *(*int32)(unsafe.Add(a,_consts[169]))
bd= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[bd].(func(*base.Module,int32,int32,int32))(m,bc,9726691,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=bf+1
d=0
b:bD=m.G0
m.G0=bD+32
return d
u:base.Wasm_trap_unreachable()
for{}
c:d=q
goto b
v:e=ac
L:aV= *_i32(a,uint32(e)+4)
if aV!=1{goto s
}
ad= *_i32(a,uint32(e)+36)
if ad==0{goto t
}
t= *_i32(a,uint32(ad)+8)
ae=8772801
if t==ae{goto M
}
if t==0{goto N
}
u=t
v=ae
O:af=int32(*_u8(a,uint32(u)))
aW=int32(*_u8(a,uint32(v)))
if af!=aW{goto P
}
ag=1
if af!=0{u=u+ag
v=v+ag
goto O
}
f=1
k:if f==0{goto t
}
w= *_i32(a,uint32(e)+8)
ah=8811349
if w==ah{goto Q
}
if w==0{goto R
}
x=w
y=ah
S:ai=int32(*_u8(a,uint32(x)))
aX=int32(*_u8(a,uint32(y)))
if ai!=aX{goto T
}
aj=1
if ai!=0{x=x+aj
y=y+aj
goto S
}
g=1
l:if g!=0{goto s
}
t:aY= *(*int32)(unsafe.Add(a,_consts[169]))
aZ= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[aZ].(func(*base.Module,int32,int32,int32))(m,aY,9727331,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=a1+1
d=0
goto b
s:ak= *_i32(a,uint32(e)+24)
if ak!=0{e=ak
goto L
}
goto w
M:f=1
goto k
N:f=0
goto k
P:f=0
goto k
Q:g=1
goto l
R:g=0
goto l
T:g=0
goto l
a:return 0
e:bo= *(*int32)(unsafe.Add(a,_consts[168]))
b=m.T0[bo].(func(*base.Module,int32)int32)(m,32)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if b==0{goto U
}
r=0
*_i64(a,uint32(b)+24)=r
*_i64(a,uint32(b)+16)=r
*_i64(a,uint32(b)+8)=r
*_i64(a,uint32(b))=r
*_i32(a,uint32(b)+16)=23574
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=22
bv= *_i32(a,uint32(l0)+140)
*_i32(a,uint32(l0)+140)=b
*_i32(a,uint32(b))=bv
aO=0
*_i32(a,uint32(b)+20)=aO
Z=Fn15440(m,l1,8519769,aO)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if Z!=0{goto V
}
W:aa=Fn15432(m,l1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
*_i32(a,uint32(b)+24)=aa
if aa!=0{goto X
}
Y:q=b
goto c
r:a5= *(*int32)(unsafe.Add(a,_consts[169]))
a6= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[a6].(func(*base.Module,int32,int32,int32))(m,a5,9744565,0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=a8+1
d=0
goto b
y:am= *_i32(a,uint32(c)+36)
if am==0{goto f
}
z= *_i32(a,uint32(am)+8)
an=8772801
if z==an{goto Z
}
if z==0{goto aa
}
A=z
B=an
ab:ao=int32(*_u8(a,uint32(A)))
a3=int32(*_u8(a,uint32(B)))
if ao!=a3{goto ac
}
ap=1
if ao!=0{A=A+ap
B=B+ap
goto ab
}
h=1
m:if h==0{goto f
}
C= *_i32(a,uint32(c)+8)
aq=8515744
if C==aq{goto ad
}
if C==0{goto ae
}
D=C
E=aq
af:ar=int32(*_u8(a,uint32(D)))
a4=int32(*_u8(a,uint32(E)))
if ar!=a4{goto ag
}
as=1
if ar!=0{D=D+as
E=E+as
goto af
}
i=1
n:if i==0{goto f
}
goto r
Z:h=1
goto m
aa:h=0
goto m
ac:h=0
goto m
ad:i=1
goto n
ae:i=0
goto n
ag:i=0
goto n
g:bg= *_i32(a,uint32(c)+4)
if bg!=1{goto d
}
aD= *_i32(a,uint32(c)+36)
if aD==0{goto d
}
P= *_i32(a,uint32(aD)+8)
aE=8772801
if P==aE{goto ah
}
if P==0{goto ai
}
Q=P
R=aE
aj:aF=int32(*_u8(a,uint32(Q)))
bh=int32(*_u8(a,uint32(R)))
if aF!=bh{goto ak
}
aG=1
if aF!=0{Q=Q+aG
R=R+aG
goto aj
}
n=1
o:if n==0{goto d
}
S= *_i32(a,uint32(c)+8)
aH=8955414
if S==aH{goto al
}
if S==0{goto am
}
T=S
U=aH
an:aI=int32(*_u8(a,uint32(T)))
bi=int32(*_u8(a,uint32(U)))
if aI!=bi{goto ao
}
aJ=1
if aI!=0{T=T+aJ
U=U+aJ
goto an
}
o=1
p:if o==0{goto ap
}
aq:bk= *(*int32)(unsafe.Add(a,_consts[169]))
bl= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[bl].(func(*base.Module,int32,int32,int32))(m,bk,9727116,0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=bn+1
d=0
goto b
z:j=1
goto h
A:j=0
goto h
C:j=0
goto h
D:k=1
goto i
E:k=0
goto i
G:k=0
goto i
H:l=1
goto j
I:l=0
goto j
K:l=0
goto j
d:aN= *_i32(a,uint32(c)+20)
if aN!=0{c=aN
goto x
}
goto e
ah:n=1
goto o
ai:n=0
goto o
ak:n=0
goto o
al:o=1
goto p
am:o=0
goto p
ao:o=0
goto p
ap:V= *_i32(a,uint32(c)+8)
aK=8781093
if V==aK{goto ar
}
if V==0{goto as
}
W=V
X=aK
at:aL=int32(*_u8(a,uint32(W)))
bj=int32(*_u8(a,uint32(X)))
if aL!=bj{goto au
}
aM=1
if aL!=0{W=W+aM
X=X+aM
goto at
}
p=1
q:if p==0{goto d
}
goto aq
ar:p=1
goto q
as:p=0
goto q
au:p=0
goto q
U:Y=0
Fn37100(m,Y,Y,Y)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *(*int32)(unsafe.Add(a,_consts[169]))
bs= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[bs].(func(*base.Module,int32,int32,int32))(m,br,9768396,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=bu+1
d=0
goto b
V:bx=Fn37116(m,l0,Z,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(b)+20)=bx
bz= *(*int32)(unsafe.Add(a,_consts[171]))
m.T0[bz].(func(*base.Module,int32))(m,Z)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto W
X:aP= -1
ab=aa
av:aQ=aP+1
bC= *_i32(a,uint32(ab))
if bC!=0{aP=aQ
ab=ab+4
goto av
}
*_i32(a,uint32(b)+28)=aQ
goto Y
}
func Fn37997(m*base.Module,l0 int32)int32{b:=m.M
var u,d,v,e,w,j,f,x,g,a,k,l,n,o,h,p int32
var q,r,i,s,t,y,c int32
if l0&3==0{a=l0
goto a
}
u=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if u==0{goto c
}
d=l0+1
if d&3==0{a=d
goto a
}
v=int32(*(*uint8)(unsafe.Add(b,uint32(d))))
if v==0{c=d
goto b
}
e=l0+2
if e&3==0{a=e
goto a
}
w=int32(*(*uint8)(unsafe.Add(b,uint32(e))))
if w==0{c=e
goto b
}
j=3
f=l0+j
if f&j==0{a=f
goto a
}
x=int32(*(*uint8)(unsafe.Add(b,uint32(f))))
if x==0{c=f
goto b
}
g=l0+4
if g&3!=0{c=g
goto b
}
a=g
a:k=a-5
l=a-4
d:n=4
o=k+n
h=l+n
p= *(*int32)(unsafe.Add(b,uint32(h)))
q= -2139062144
if(16843008-p|p)&q==q{k=o
l=h
goto d
}
r=o
i=h
e:s=1
t=r+s
y=int32(*(*uint8)(unsafe.Add(b,uint32(i))))
if y!=0{r=t
i=i+s
goto e
}
c=t
b:return c-l0
c:return 0
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
