//go:build !arm64 && !amd64

package p111
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p110"
"unsafe"
)
func Fn1374(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,aW,aX,as,bQ,aY,aa,bR,aZ,bS,bT,bU,bV,bW,bX,bY int32
var B,C,s,a0,a1,j,bZ,b0,b1,b2,b3,b4,at,au,av,b5 int32
var ab,D,E,t,b,h,F,e,i,b6,b7,b8,a2,G,a3,b9 int32
var H,a4,ca,I,a5,J,a6,u,cb,cc,ac,cd,ad,aw,ax,a7 int32
var ce,a8,K,a9,cf,ae,cg,g,ay,ch,ci,ba,cj,d,ck,bb int32
var L,N,bc,cl,az,cm,cn,aA,aB,bd,af,be,O,co,cp,cq int32
var cr,bf,P,ag,aC,cs,l,bg,Q,ct,cu,cv,cw,bh,cx,bi int32
var bj,bk,n,cy,cz,aD,v,cA,cB,ah,aE,aF,bl,cC,bm,R int32
var cD,bn,bo,cE,cF,aG,cG,bp,cH,S,cI,k,aH,cJ,cK,bq int32
var cL,f,cM,br,T,bs,bt,cN,bu,bv,U,V,cO,bw,ai,aj int32
var bx,o,W,X,aI,Y,w,ak,c,p,al,aJ,by,aK,cP,x int32
var y,cQ,cR,cS,bz,bA,am,cT,bB,Z,bC,aL,bD,bE,aM,bF int32
var cU,cV,bG,aN,bH,cW,cX,cY,cZ,c0,c1,c2,aO,aP,z,c3 int32
var c4,c5,c6,c7,c8,c9,da,db,aQ,bI,bJ,dc,dd,q,an,ao int32
var ap,aq,ar,bK,bL,de,bM,A,df,dg,bN,aR,bO,aS,bP,dh int32
var di,aT int32
var aU,aV int64
_=bU
r= *_i32(a,uint32(l0)+32)
if r==0{goto d
}
aW= *_i32(a,uint32(r))
if aW==0{goto d
}
aX= *_i32(a,uint32(aW)+8)
if aX==0{goto d
}
as= *_i32(a,uint32(aX)+4)
if as==0{goto d
}
bQ= *_i32(a,uint32(as)+8)
aY=bQ+1
if aY==0{goto d
}
*_i32(a,uint32(as)+8)=aY
d:if l2!=r{goto G
}
Fn15401(m,l0)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
H:aT=1
r:return aT
G:aa= *_i32(a,uint32(l1)+4)
if aa==0{goto s
}
bR= *_i32(a,uint32(aa)+8)
aZ=bR+1
if aZ!=0{goto I
}
J:bS=int32(*_u8(a,uint32(aa)+24))
if bS!=2{goto s
}
Fn15401(m,l0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU=Fn15390(m,l0,l2)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *_i32(a,uint32(l1)+4)
bX= *_i32(a,uint32(bW)+12)
Fn1583(m,bX+8,l0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
ar=l0
bK=l1
K:bL= *_i32(a,uint32(bK)+4)
Fn1375(m,ar,bL)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
bM= *_i32(a,uint32(ar)+12)
if bM==0{goto H
}
A=bM
t:Fn1375(m,A,bL)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg= *_i32(a,uint32(A)+4)
if dg==1{goto L
}
u:aR=A
M:bO= *_i32(a,uint32(aR)+24)
if bO!=0{A=bO
goto t
}
aS= *_i32(a,uint32(aR)+20)
if aS==ar{aT=1
goto r
}
if aS!=0{aR=aS
goto M
}
bP=0
Fn13876(m,bP,9479599,bP)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
return 1
s:B=0
C= -1
if l0==B{q=C
goto b
}
if l2==0{q=C
goto b
}
s= *_i32(a,uint32(l0)+4)
if s==18{q=C
goto b
}
a0= *_i32(a,uint32(l0)+32)
if r==0{goto N
}
if a0!=r{q=C
goto b
}
a1=r
O:if l2==a1{q=C
goto b
}
if uint32(s)<=11{goto P
}
Q:an=l0
ao=l1
ap=B
aq=1
k:if aq!=0{aT=ap
goto r
}
ar=an
bK=ao
goto K
I: *_i32(a,uint32(aa)+8)=aZ
goto J
a:return 0
b:an=l0
ao=l1
ap=B
aq=q
goto k
N:a1=a0
goto O
R:j= *_i32(a,uint32(l0)+20)
if j==0{goto v
}
if j==0{goto v
}
if s==2{goto S
}
b1= *_i32(a,uint32(j)+12)
if l0==b1{goto T
}
U:b3= *_i32(a,uint32(j)+16)
if b3!=l0{goto l
}
b4= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(j)+16)=b4
l: *_i32(a,uint32(l0)+20)=0
at= *_i32(a,uint32(l0)+28)
au= *_i32(a,uint32(l0)+24)
if au!=0{goto V
}
W:if at!=0{goto X
}
Y: *_i64(a,uint32(l0)+24)=0
v:switch s-1{case 0:goto Z
case 1:goto aa
default:}
dc=Fn15391(m,l0,l2)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
q=dc
goto b
P:if int32(1)<<(uint(s)%32)&446!=0{goto R
}
if s==11{q=2
goto b
}
goto Q
S:bZ= *_i32(a,uint32(j)+44)
if bZ!=l0{goto l
}
b0= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(j)+44)=b0
goto l
T:b2= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(j)+12)=b2
goto U
V: *_i32(a,uint32(au)+28)=at
goto W
X: *_i32(a,uint32(at)+24)=au
goto Y
aa:c0= *_i32(a,uint32(l0)+32)
if l2==c0{goto ab
}
c1=Fn15390(m,l0,l2)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
aO=c1
ac:aP= *_i32(a,uint32(l0)+36)
if aP!=0{goto ad
}
bJ=aO
ae:an=l0
ao=l1
ap=B
aq=bJ
goto k
Z:av=0
b5=m.G0
ab=b5-16
m.G0=ab
*_i32(a,uint32(ab)+12)=av
*_i32(a,uint32(ab)+8)=av
D=l0
E=l1
t=av
b=l0
h= -1
F=B
e=ab
i=l2
h:b6= *_i32(a,uint32(b)+32)
if i==b6{goto af
}
b7=Fn15391(m,b,i)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7<0{goto ag
}
a2=t
ah:G=a2
ai:a3= -1
b9= *_i32(a,uint32(b)+4)
switch b9-1{case 0:goto aj
case 1:az=h
goto w
case 2,3,4,6,7:goto ak
default:ai=a3
aj=h
case 18,19:o=D
W=E
X=a3
aI=h
Y=F
w=e
ak=i
goto x
}
y:bx= *_i32(a,uint32(b)+12)
if bx!=0{t=ai
b=bx
h=aj
goto h
}
o=D
W=E
X=ai
aI=aj
Y=F
w=e
ak=i
x:c= *_i32(a,uint32(w)+12)
if o!=b{goto al
}
am:if c!=0{goto an
}
ao:m.G0=w+16
an=o
ao=W
ap=Y
aq=X
goto k
af:G=t
goto ai
ag:a2= -1
goto ah
m:cO= *_i32(a,uint32(b)+4)
if cO!=1{ai=U
aj=V
goto y
}
*_i64(a,uint32(b)+52)=0
bw= *_i32(a,uint32(b)+44)
if bw!=0{t=U
b=bw
h=V
goto h
}
ai=U
aj=V
goto y
z:if aB==0{goto n
}
be= *_i32(a,uint32(aB))
if be==0{goto n
}
O=be
ap:co= *_i32(a,uint32(O)+16)
if co!= -1{goto A
}
cp= *_i32(a,uint32(af))
cq= *_i32(a,uint32(O)+8)
if cp!=cq{goto A
}
cr= *_i32(a,uint32(O)+12)
bu=aA
bv=cr
aq: *_i32(a,uint32(af))=bv
U=bu
V=bd
goto m
w:cm= *_i32(a,uint32(b)+36)
if cm==0{goto ar
}
cn= *_i32(a,uint32(e)+12)
aA=G
aB=cn
bd=az
af=b+36
goto z
ak:o=D
W=E
X=G
aI=h
Y=F
w=e
ak=i
goto x
aj:H=h+1
a4= *_i32(a,uint32(b)+48)
if a4==0{az=H
goto w
}
ca= *_i32(a,uint32(e)+12)
I=ca
a5=G
J=a4
as:if I!=0{goto at
}
cf= *(*int32)(unsafe.Add(a,_consts[0]))
ae=m.T0[cf].(func(*base.Module,int32)int32)(m,12)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if ae==0{goto au
}
*_i32(a,uint32(ae)+8)=0
*_i64(a,uint32(ae))=0
g=ae
B:ay= *_i32(a,uint32(g)+8)
if ay!=0{goto av
}
ci= *(*int32)(unsafe.Add(a,_consts[0]))
ba=m.T0[ci].(func(*base.Module,int32)int32)(m,24)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if ba!=0{d=ba
goto C
}
L=g
N= -1
D:bc= *_i32(a,uint32(J))
if bc!=0{I=L
a5=N
J=bc
goto as
}
*_i32(a,uint32(e)+12)=L
*_i32(a,uint32(e)+8)=0
cl= *_i32(a,uint32(b)+36)
if cl!=0{goto aw
}
U=N
V=H
goto m
at:a6= *_i32(a,uint32(I))
if a6==0{g=I
goto B
}
u=a6
ax:cb= *_i32(a,uint32(u)+20)
if cb< -1{goto o
}
cc= *_i32(a,uint32(u)+16)
if cc!= -1{goto o
}
ac= *_i32(a,uint32(J)+12)
cd= *_i32(a,uint32(u)+12)
ad= *_i32(a,uint32(cd)+12)
if ac!=ad{goto ay
}
az: *_i32(a,uint32(u)+16)=H
o:a9= *_i32(a,uint32(u))
if a9!=0{u=a9
goto ax
}
g=I
goto B
ay:if ac==ad{goto aA
}
if ac==0{goto aB
}
if ad==0{goto aC
}
aw=ac
ax=ad
aD:a7=int32(*_u8(a,uint32(aw)))
ce=int32(*_u8(a,uint32(ax)))
if a7!=ce{goto aE
}
a8=1
if a7!=0{aw=aw+a8
ax=ax+a8
goto aD
}
K=1
i:if K==0{goto o
}
goto az
aA:K=1
goto i
aB:K=0
goto i
aC:K=0
goto i
aE:K=0
goto i
au:L=0
N= -1
goto D
C:aU=0
*_i64(a,uint32(d)+16)=aU
*_i64(a,uint32(d)+8)=aU
*_i64(a,uint32(d))=aU
ck= *_i32(a,uint32(g))
if ck==0{goto aF
}
bb= *_i32(a,uint32(g)+4)
*_i32(a,uint32(d)+4)=bb
*_i32(a,uint32(bb))=d
*_i32(a,uint32(g)+4)=d
aG: *_i32(a,uint32(d)+20)=H
*_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=J
*_i32(a,uint32(d)+8)=J
L=g
N=a5
goto D
av:ch= *_i32(a,uint32(ay))
*_i32(a,uint32(g)+8)=ch
d=ay
goto C
aF: *_i32(a,uint32(g)+4)=d
*_i32(a,uint32(g))=d
goto aG
aw:aA=N
aB=L
bd=H
af=b+36
goto z
ar:U=G
V=az
goto m
n:P= -1
ag=e+8
aC=e+12
cs= *_i32(a,uint32(b)+4)
l= *_i32(a,uint32(af))
if l==0{T=P
goto e
}
bg=0
*_i32(a,uint32(ag))=bg
Q= *_i32(a,uint32(l)+12)
if Q==bg{goto f
}
ct=int32(*_u8(a,uint32(Q)))
if ct!=120{goto f
}
cu=int32(*_u8(a,uint32(Q)+1))
if cu!=109{goto f
}
cv=int32(*_u8(a,uint32(Q)+2))
if cv!=108{goto f
}
cw=int32(*_u8(a,uint32(Q)+3))
if cw!=0{goto f
}
bh=Fn15412(m,i)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
*_i32(a,uint32(ag))=bh
if bh!=0{goto aH
}
bi= -1
aI:bs=bi
aJ:if bs== -1{goto aK
}
bt=aA
aL:cN= *_i32(a,uint32(e)+8)
bu=bt
bv=cN
goto aq
A:bf= *_i32(a,uint32(O))
if bf!=0{O=bf
goto ap
}
goto n
e:bs=T
goto aJ
f:bj= *_i32(a,uint32(aC))
if bj==0{goto p
}
bk= *_i32(a,uint32(bj))
if bk==0{goto p
}
n=bk
aM:cy= *_i32(a,uint32(n)+20)
if cy< -1{goto c
}
cz= *_i32(a,uint32(n)+16)
if cz!= -1{goto c
}
aD= *_i32(a,uint32(n)+12)
v= *_i32(a,uint32(aD)+8)
if v==0{goto c
}
cA=int32(*_u8(a,uint32(v)))
if cA==0{goto c
}
if cs==2{goto aN
}
aO:ah= *_i32(a,uint32(l)+8)
if ah!=v{goto aP
}
bn=aD
aQ: *_i32(a,uint32(n)+8)=l
*_i32(a,uint32(ag))=bn
aR:T=0
goto e
aH:bi=0
goto aI
p:cE= *_i32(a,uint32(l)+8)
cF= *_i32(a,uint32(l)+12)
aG=Fn15446(m,i,cE,cF)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if aG==0{T=P
goto e
}
bp= *_i32(a,uint32(aC))
if bp==0{goto aS
}
k=bp
aT:aH= *_i32(a,uint32(k)+8)
if aH!=0{goto aU
}
cK= *(*int32)(unsafe.Add(a,_consts[0]))
bq=m.T0[cK].(func(*base.Module,int32)int32)(m,24)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if bq==0{T=P
goto e
}
f=bq
aV:aV=0
*_i64(a,uint32(f)+16)=aV
*_i64(a,uint32(f)+8)=aV
*_i64(a,uint32(f))=aV
cM= *_i32(a,uint32(k))
if cM==0{goto aW
}
br= *_i32(a,uint32(k)+4)
*_i32(a,uint32(f)+4)=br
*_i32(a,uint32(br))=f
*_i32(a,uint32(k)+4)=f
aX: *_i32(a,uint32(f)+12)=aG
*_i32(a,uint32(f)+8)=l
*_i64(a,uint32(f)+16)= -8589934593
*_i32(a,uint32(ag))=aG
goto aR
c:bo= *_i32(a,uint32(n))
if bo!=0{n=bo
goto aM
}
goto p
aN:cB= *_i32(a,uint32(aD)+12)
if cB==0{goto c
}
goto aO
aP:if v==ah{goto aY
}
if v==0{goto aZ
}
if ah==0{goto a0
}
aE=v
aF=ah
a1:bl=int32(*_u8(a,uint32(aE)))
cC=int32(*_u8(a,uint32(aF)))
if bl!=cC{goto a2
}
bm=1
if bl!=0{aE=aE+bm
aF=aF+bm
goto a1
}
R=1
j:if R==0{goto c
}
cD= *_i32(a,uint32(n)+12)
bn=cD
goto aQ
aY:R=1
goto j
aZ:R=0
goto j
a0:R=0
goto j
a2:R=0
goto j
aS:cH= *(*int32)(unsafe.Add(a,_consts[0]))
S=m.T0[cH].(func(*base.Module,int32)int32)(m,12)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if S==0{T=P
goto e
}
*_i32(a,uint32(S)+8)=0
*_i64(a,uint32(S))=0
*_i32(a,uint32(aC))=S
k=S
goto aT
aU:cJ= *_i32(a,uint32(aH))
*_i32(a,uint32(k)+8)=cJ
f=aH
goto aV
aW: *_i32(a,uint32(k)+4)=f
*_i32(a,uint32(k))=f
goto aX
aK:bt=P
goto aL
al:p=aI
al=b
a3:aJ= *_i32(a,uint32(al)+4)
if 20<uint32(aJ){Z=p
goto E
}
if int32(1)<<(uint(aJ)%32)&1572866==0{Z=p
goto E
}
if c==0{goto q
}
by= *_i32(a,uint32(c))
if by==0{goto q
}
aK= *_i32(a,uint32(c)+4)
if aK!=0{goto a4
}
bA=by
a5:am=bA
a6:cT= *_i32(a,uint32(am)+16)
if p<=cT{goto a7
}
a8:bB= *_i32(a,uint32(am))
if bB!=0{am=bB
goto a6
}
q:Z=p-1
E:bC= *_i32(a,uint32(al)+24)
if bC!=0{D=o
E=W
t=X
b=bC
h=Z
F=Y
e=w
i=ak
goto h
}
aL= *_i32(a,uint32(al)+20)
if aJ==2{goto a9
}
ba:if o!=aL{p=Z
al=aL
goto a3
}
goto am
a4:cP= *_i32(a,uint32(aK)+20)
if cP<p{goto F
}
x=aK
bb:y= *_i32(a,uint32(x)+4)
if y==0{goto bc
}
*_i32(a,uint32(y))=0
cR= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=x
*_i32(a,uint32(x))=cR
cS= *_i32(a,uint32(y)+20)
if p<=cS{x=y
goto bb
}
*_i32(a,uint32(c)+4)=y
F:bz= *_i32(a,uint32(c))
if bz==0{goto q
}
bA=bz
goto a5
bc: *_i32(a,uint32(c))=0
*_i32(a,uint32(c)+4)=y
cQ= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=x
*_i32(a,uint32(x))=cQ
goto F
a7: *_i32(a,uint32(am)+16)= -1
goto a8
a9:bD= *_i32(a,uint32(aL)+12)
if bD!=0{D=o
E=W
t=X
b=bD
h=Z
F=Y
e=w
i=ak
goto h
}
goto ba
an:bE= *_i32(a,uint32(c)+8)
if bE!=0{goto bd
}
be:bG= *_i32(a,uint32(c))
if bG!=0{goto bf
}
bg:cY= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[cY].(func(*base.Module,int32))(m,c)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto ao
bd:aM=bE
bh:bF= *_i32(a,uint32(aM))
cU= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[cU].(func(*base.Module,int32))(m,aM)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if bF!=0{aM=bF
goto bh
}
goto be
bf:aN=bG
bi:bH= *_i32(a,uint32(aN))
cW= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[cW].(func(*base.Module,int32))(m,aN)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if bH!=0{aN=bH
goto bi
}
goto bg
ab:aO=0
goto ac
ad:z= *_i32(a,uint32(aP)+12)
if z==0{goto g
}
c3=int32(*_u8(a,uint32(z)))
if c3!=120{goto g
}
c4=int32(*_u8(a,uint32(z)+1))
if c4!=109{goto g
}
c5=int32(*_u8(a,uint32(z)+2))
if c5!=108{goto g
}
c6=int32(*_u8(a,uint32(z)+3))
if c6!=0{goto g
}
c7=Fn15412(m,l2)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
aQ=c7
bj: *_i32(a,uint32(l0)+36)=aQ
if aQ!=0{goto bk
}
bI= -1
bl:bJ=bI
goto ae
g:c9= *_i32(a,uint32(aP)+8)
da=Fn15446(m,l2,c9,z)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
aQ=da
goto bj
bk:bI=aO
goto bl
L:bN= *_i32(a,uint32(A)+12)
if bN!=0{A=bN
goto t
}
goto u
goto u
}
func Fn4470(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,bm,bn,bo,b,bp,H,bq,S,br,bs,an,ao,bt,e,T int32
var bu,ap,bv,bw,U,bx,by,aq,ar,bz,s,V,bA,as,bB,bC int32
var W,at,au,av,bD,bE,t,f,g,bF,bG,aw,bH,bI,bJ,bK int32
var X,ax,ay,Y,bL,az,aA,aB,I,aC,bM,bN,bO,aD,bP,u int32
var bQ,bR,w,bS,bT,bU,aE,bV,bW,bX,aF,aG,Z,bY,aH,aI int32
var aJ,aK,bZ,b0,b1,aL,b2,n,b3,aa,J,aM,x,y,ab,ac int32
var v,aN,ad,h,ae,b4,b5,aO,af,o,z,b6,aP,b7,b8,b9 int32
var ca,cb,cc,d,j,A,cd,ce,aQ,cf,ag,p,B,cg,aR,ch int32
var ci,cj,ck,cl,cm,c,aS,k,aT,aU,aV,ah,ai,q,cn,co int32
var cp,aW,cq,cr,cs,aX,ct,i,C,cu,aY,aZ,D,a0,a1,K int32
var aj,E,ak,a2,al,l,F,cv,a3,a4,G,a5,a6,L,am,N int32
var a7,cw,cx,cy,cz,a8,cA,cB,cC,a9,cD,cE,cF,ba,cG,cH int32
var cI,bb,cJ,bc,cK,bd,be,bf,bg,O,P,Q,R,cL int32
var cM,cN,bh,cO,bi,bj,bk,bl int64
r=0
bm=m.G0
bn=m.G4
if bm-bn<65536{goto w
}
bo=m.G0
b=bo-544
m.G0=b
bp= *(*int32)(unsafe.Add(a,_consts[2]))
*_i64(a,uint32(b))=1
H= *_i32(a,uint32(l0)+28)
if uint32(H-6)<=4294967291{goto x
}
S=l0+48
br=int32(*_u8(a,uint32(l0)+56))
if br==6{goto y
}
an=1
ao=Fn11520(m,S,an)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if ao==0{bf=S
bg=an
goto m
}
e=ao
z:T=l0- -64
bu=int32(*_u8(a,uint32(l0)+72))
if bu==4{goto A
}
ap=2
bv=Fn11526(m,T,b+8,ap)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv==0{bd=T
be=ap
goto n
}
B:if H==2{t=r
f=bp
goto c
}
U=l0+80
bx=int32(*_u8(a,uint32(l0)+88))
if bx==6{goto C
}
aq=3
ar=Fn11520(m,U,aq)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if ar==0{bf=U
bg=aq
goto m
}
s=ar
D:if uint32(H)<4{t=r
f=s
goto c
}
V=l0+96
bA=int32(*_u8(a,uint32(l0)+104))
if bA==4{goto E
}
as=4
bB=Fn11526(m,V,b,as)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB==0{bd=V
be=as
goto n
}
F:if H!=5{t=r
f=s
goto c
}
W=l0+112
at=int32(*_u8(a,uint32(l0)+120))
if at!=6{goto G
}
bE= *_i32(a,uint32(W))
t=bE
f=s
c:g=Fn4414(m,t,5)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if g==0{goto b
}
bG= *_i32(a,uint32(g)+20)
aw=bG&7
if aw!=0{goto H
}
bJ= *_i32(a,uint32(g))
if 4<uint32(bJ-21){goto o
}
bK=int32(*_u8(a,uint32(e)+5))
if bK&2==0{goto o
}
X= *_i32(a,uint32(e)+16)
if X==0{goto I
}
ax=e+20
ay=X
Y=ax
J:bL=int32(*_i8(a,uint32(Y)))
az=ay-base.B2i32(bL< -64)
aA=Y+1
if uint32(aA)<uint32(ax+X){ay=az
Y=aA
goto J
}
u=az
f:bh= *_i64(a,uint32(b)+8)
if base.B2i32(0<=bh)&base.B2i32(uint64(base.I64_extend_i32_u(u))<uint64(bh))==0{goto K
}
w= *_i32(a,uint32(f)+16)
if w==0{goto L
}
cO= *_i64(a,uint32(b))
if 3<=uint64(cO){goto M
}
bU= *_i32(a,uint32(g)+20)
aE=bU&7
if aE!=0{goto N
}
bW= *_i32(a,uint32(g))
if 4<uint32(bW-21){goto p
}
bX=int32(*_u8(a,uint32(f)+5))
if bX&2==0{goto p
}
aF=f+20
aG=w
Z=aF
O:bY=int32(*_i8(a,uint32(Z)))
aH=aG-base.B2i32(bY< -64)
aI=Z+1
if uint32(aI)<uint32(aF+w){aG=aH
Z=aI
goto O
}
n=aH
q:if n==0{goto P
}
aa=0
bi= *_i64(a,uint32(b))
if 2<uint64(bi){x=aa
y=aa
goto j
}
bj=4026531840
bk= *_i64(a,uint32(b)+8)
if bj<=bk{goto Q
}
bl=bk
R:J=base.I32_wrap_i64(bl)-u
switch base.I32_wrap_i64(bi)-1{case 0:goto S
case 1:goto T
default:}
x=J
y=0
j:ab=base.I32_div_u_s(y,n)
ac=base.I32_div_u_s(x,n)
v= *_i32(a,uint32(f)+16)
aN=base.I32_div_u_s(int32(-1),v)
if uint32(aN)<uint32(ac){goto d
}
if uint32(aN)<uint32(ab){goto d
}
ad=y-n*ab
h=f+20
ae=x-n*ac
if ae==0{goto U
}
b5= *_i32(a,uint32(g)+20)
aO=b5&7
if aO!=0{goto V
}
cb=Fn4424(m,h,v,0,ae,g)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
d=cb
g:j=v*ac
if ad!=0{goto W
}
X:cd= *(*int32)(unsafe.Add(a,_consts[3]))
c=cd
e:aS= *_i32(a,uint32(d)+16)
if uint32(-25-aS)<uint32(j){goto h
}
k=v*ab
aT= *_i32(a,uint32(c)+16)
if uint32(-25-aT)<uint32(k){goto h
}
aU=j+aS
aV=aT+k
if uint32(-25-aV)<uint32(aU){goto h
}
ah= *_i32(a,uint32(e)+16)
ai=aU+aV
if uint32(-25-ai)<uint32(ah){goto h
}
q=Fn11476(m,1,ah,(ai+28)&-8)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if q==0{goto Y
}
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=94489280513
*_i32(a,uint32(q)+16)=ah+ai
i=q+20
if j==0{E=i
goto k
}
C= *_i32(a,uint32(f)+16)
if C==1{goto Z
}
if C!=0{goto aa
}
ab:aY=i+C
if j<=C{E=aY
goto k
}
aZ=j+i
D=aY
ac:a0=D-i
a1=aZ-D
if a0<a1{goto ad
}
K=a1
ae:if K!=0{goto af
}
ag:aj=D+K
if uint32(aj)<uint32(aZ){D=aj
goto ac
}
E=aj
k:ak= *_i32(a,uint32(d)+16)
if ak!=0{goto ah
}
ai:a2=E+ak
al= *_i32(a,uint32(e)+16)
if al!=0{goto aj
}
ak:l=a2+al
if k==0{goto al
}
F= *_i32(a,uint32(f)+16)
if F==1{goto am
}
if F!=0{goto an
}
ao:a3=F+l
if k<=F{N=a3
goto l
}
a4=l+k
G=a3
ap:a5=G-l
a6=a4-G
if a5<a6{goto aq
}
L=a6
ar:if L!=0{goto as
}
at:am=G+L
if uint32(am)<uint32(a4){G=am
goto ap
}
N=am
l:a7= *_i32(a,uint32(c)+16)
if a7!=0{goto au
}
av:cw= *_i32(a,uint32(q)+16)
cx=0
*_u8(a,uint32(i+cw))=uint8(cx)
cy=int32(*_u8(a,uint32(d)+4))
if cy&64!=0{goto r
}
cz= *_i32(a,uint32(d))
a8=cz-1
*_i32(a,uint32(d))=a8
if a8!=0{goto r
}
Fn11415(m,d)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
r:cB=int32(*_u8(a,uint32(c)+4))
if cB&64!=0{goto s
}
cC= *_i32(a,uint32(c))
a9=cC-1
*_i32(a,uint32(c))=a9
if a9!=0{goto s
}
Fn11415(m,c)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
s: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=q
b:m.G0=b+544
return
w:base.Wasm_trap_unreachable()
for{}
i:Fn11503(m,R,Q,0,P,O)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
goto b
x:Fn11502(m,2,5)
a=m.M
bq=m.ExcPending
if bq==0{O=r
P=0
Q=r
R=1
goto i
}
a:return
m:O=bf
P=4
Q=bg
R=9
goto i
y:bs= *_i32(a,uint32(S))
e=bs
goto z
n:O=bd
P=0
Q=be
R=9
goto i
A:cM= *_i64(a,uint32(T))
*_i64(a,uint32(b)+8)=cM
goto B
C:by= *_i32(a,uint32(U))
s=by
goto D
E:cN= *_i64(a,uint32(V))
*_i64(a,uint32(b))=cN
goto F
G:if at==1{t=r
f=s
goto c
}
au=5
av=Fn11520(m,W,au)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if av!=0{t=av
f=s
goto c
}
O=W
P=5
Q=au
R=9
goto i
H:bH= *_i32(a,uint32(e)+16)
bI=base.I32_div_u_s(bH,aw)
u=bI
goto f
o: *_i32(a,uint32(b)+28)=e+20
aB= *_i32(a,uint32(e)+16)
*_i32(a,uint32(b)+24)=aB
I=0
*_i32(a,uint32(b)+20)=I
if aB==I{u=I
goto f
}
aC=I
aw:bM= *_i32(a,uint32(g)+32)
bN=m.T0[bM].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+28,b+24,b+32,128,b+20)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
aD=bN+aC
bP= *_i32(a,uint32(b)+24)
if bP!=0{aC=aD
goto aw
}
u=aD
goto f
I:u=0
goto f
K: *_i32(a,uint32(l1))=e
bQ=int32(*_u8(a,uint32(e)+4))
if bQ&64==0{bR= *_i32(a,uint32(e))
*_i32(a,uint32(e))=bR+1
*_i32(a,uint32(l1)+8)=262
goto b
}
*_i32(a,uint32(l1)+8)=6
goto b
L:Fn11516(m,3)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto b
M:Fn11511(m,4,9273173,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto b
N:bV=base.I32_div_u_s(w,aE)
n=bV
goto q
p: *_i32(a,uint32(b)+28)=f+20
*_i32(a,uint32(b)+24)=w
aJ=0
*_i32(a,uint32(b)+20)=aJ
aK=aJ
ax:bZ= *_i32(a,uint32(g)+32)
b0=m.T0[bZ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+28,b+24,b+32,128,b+20)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
aL=b0+aK
b2= *_i32(a,uint32(b)+24)
if b2!=0{aK=aL
goto ax
}
n=aL
goto q
P:Fn11516(m,3)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto b
Q:bl=bj
goto R
T:aM=int32(uint32(J)>>1)
x=aM
y=J-aM
goto j
S:x=aa
y=J
goto j
d:bc=0
Fn13876(m,bc,8435332,bc)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto b
U:b4= *(*int32)(unsafe.Add(a,_consts[3]))
d=b4
goto g
V:af=ae*aO
if uint32(af)<uint32(v){goto ay
}
o=v
az:if 2<=uint32(o){goto aA
}
if af==0{goto aB
}
b9=int32(*_u8(a,uint32(h)))
ca= *_i32(a,uint32(b9<<2)+uint32(_consts[4]))
d=ca
goto g
ay:o=af
goto az
aA:z=Fn11465(m,o,1,24)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
*_i32(a,uint32(z)+16)=o
*_i64(a,uint32(z)+8)=0
*_i64(a,uint32(z))=94489280513
aP=z+20
if o!=0{goto aC
}
aD:b7=0
*_u8(a,uint32(o+aP))=uint8(b7)
d=z
goto g
aC:base.MemoryCopy(m,aP,h,o)
goto aD
aB:b8= *(*int32)(unsafe.Add(a,_consts[3]))
d=b8
goto g
t:ce= *_i32(a,uint32(g)+20)
aQ=ce&7
if aQ!=0{goto aE
}
cl=Fn4424(m,h,A,0,ad,g)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
c=cl
goto e
W:A= *_i32(a,uint32(f)+16)
if g==22922128{goto t
}
if A!=0{goto t
}
goto X
aE:if A==0{goto aF
}
ag=aQ*ad
if uint32(ag)<uint32(A){goto aG
}
p=A
aH:if 2<=uint32(p){goto aI
}
if ag==0{goto aJ
}
cj=int32(*_u8(a,uint32(h)))
ck= *_i32(a,uint32(cj<<2)+uint32(_consts[4]))
c=ck
goto e
aF:cf= *(*int32)(unsafe.Add(a,_consts[3]))
c=cf
goto e
aG:p=ag
goto aH
aI:B=Fn11465(m,p,1,24)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(B)+16)=p
*_i64(a,uint32(B)+8)=0
*_i64(a,uint32(B))=94489280513
aR=B+20
if p!=0{goto aK
}
aL:ch=0
*_u8(a,uint32(p+aR))=uint8(ch)
c=B
goto e
aK:base.MemoryCopy(m,aR,h,p)
goto aL
aJ:ci= *(*int32)(unsafe.Add(a,_consts[3]))
c=ci
goto e
h:cE=int32(*_u8(a,uint32(d)+4))
if cE&64!=0{goto u
}
cF= *_i32(a,uint32(d))
ba=cF-1
*_i32(a,uint32(d))=ba
if ba!=0{goto u
}
Fn11415(m,d)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
u:cH=int32(*_u8(a,uint32(c)+4))
if cH&64!=0{goto d
}
cI= *_i32(a,uint32(c))
bb=cI-1
*_i32(a,uint32(c))=bb
if bb!=0{goto d
}
Fn11415(m,c)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto d
Y:co=int32(*_u8(a,uint32(d)+4))
if co&64!=0{goto v
}
cp= *_i32(a,uint32(d))
aW=cp-1
*_i32(a,uint32(d))=aW
if aW!=0{goto v
}
Fn11415(m,d)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
v:cr=int32(*_u8(a,uint32(c)+4))
if cr&64!=0{goto b
}
cs= *_i32(a,uint32(c))
aX=cs-1
*_i32(a,uint32(c))=aX
if aX!=0{goto b
}
Fn11415(m,c)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto b
Z:if j!=0{goto aM
}
aN:E=j+i
goto k
aM:cu=int32(*_u8(a,uint32(h)))
base.MemoryFill(m,i,cu,j)
goto aN
aa:base.MemoryCopy(m,i,h,C)
goto ab
ad:K=a0
goto ae
af:base.MemoryCopy(m,D,i,K)
goto ag
ah:base.MemoryCopy(m,E,d+20,ak)
goto ai
aj:base.MemoryCopy(m,a2,e+20,al)
goto ak
al:N=l
goto l
am:if k!=0{goto aO
}
aP:N=l+k
goto l
aO:cv=int32(*_u8(a,uint32(h)))
base.MemoryFill(m,l,cv,k)
goto aP
an:base.MemoryCopy(m,l,h,F)
goto ao
aq:L=a5
goto ar
as:base.MemoryCopy(m,G,l,L)
goto at
au:base.MemoryCopy(m,N,c+20,a7)
goto av
}
func Fn8033(m*base.Module,l0 int32){a:=m.M
var z,d,A,B,b,C,D,E,F,G,H,I,J,K,L,N int32
var O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at int32
var au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ int32
var aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ int32
var a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf int32
var bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv int32
var bw,bx,by,bz,n,bA,o,bB,e,f,p,bC,bD,bE,bF,bG int32
var bH,i,q,r,j,bI,s,bJ,bK,c,bL,bM,bN,bO,bP,bQ int32
var bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6 int32
var b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm int32
var cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA,cB,cC int32
var cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS int32
var cT,cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8 int32
var c9,da,db,dc,dd,de,df,dg,dh,di,dj,dk,dl,dm,dn,do int32
var dp,dq,dr,ds,dt,du,dv,dw,dx,t,dy,u,dz,g,h,v int32
var dA,dB,dC,dD,dE,dF,k,w,x,l,dG,y,dH,dI,dJ int32
_,_=bE,dC
z=m.G0
d=z-80
m.G0=d
Fn9005(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(d)+68)=9066992
*_i32(a,uint32(d)+64)=8467009
Fn9007(m,2,d- -64)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b=Fn13254(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[5]))
Fn8024(m,b,D,0,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[6]))
Fn8024(m,b,F,0,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *(*int32)(unsafe.Add(a,_consts[7]))
Fn8024(m,b,H,0,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[8]))
Fn8024(m,b,J,0,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *(*int32)(unsafe.Add(a,_consts[9]))
Fn8024(m,b,L,0,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[10]))
Fn8024(m,b,O,0,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[11]))
Fn8024(m,b,Q,0,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *(*int32)(unsafe.Add(a,_consts[12]))
Fn8024(m,b,S,0,1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[13]))
Fn8024(m,b,U,0,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *(*int32)(unsafe.Add(a,_consts[14]))
Fn8024(m,b,W,0,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[15]))
Fn8024(m,b,Y,0,1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[16]))
Fn8024(m,b,aa,0,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *(*int32)(unsafe.Add(a,_consts[17]))
Fn8024(m,b,ac,0,1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *(*int32)(unsafe.Add(a,_consts[18]))
Fn8024(m,b,ae,0,1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *(*int32)(unsafe.Add(a,_consts[19]))
Fn8024(m,b,ag,0,1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *(*int32)(unsafe.Add(a,_consts[20]))
Fn8024(m,b,ai,0,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *(*int32)(unsafe.Add(a,_consts[21]))
Fn8024(m,b,ak,0,1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *(*int32)(unsafe.Add(a,_consts[22]))
Fn8024(m,b,am,0,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *(*int32)(unsafe.Add(a,_consts[23]))
Fn8024(m,b,ao,0,1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *(*int32)(unsafe.Add(a,_consts[24]))
Fn8024(m,b,aq,0,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *(*int32)(unsafe.Add(a,_consts[25]))
Fn8024(m,b,as,0,1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *(*int32)(unsafe.Add(a,_consts[26]))
Fn8024(m,b,au,0,1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *(*int32)(unsafe.Add(a,_consts[27]))
Fn8024(m,b,aw,0,1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *(*int32)(unsafe.Add(a,_consts[28]))
Fn8024(m,b,ay,0,1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *(*int32)(unsafe.Add(a,_consts[29]))
Fn8024(m,b,aA,0,1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *(*int32)(unsafe.Add(a,_consts[30]))
Fn8024(m,b,aC,0,1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *(*int32)(unsafe.Add(a,_consts[31]))
Fn8024(m,b,aE,0,1)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *(*int32)(unsafe.Add(a,_consts[32]))
Fn8024(m,b,aG,0,1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *(*int32)(unsafe.Add(a,_consts[33]))
Fn8024(m,b,aI,0,1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *(*int32)(unsafe.Add(a,_consts[34]))
Fn8024(m,b,aK,0,1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *(*int32)(unsafe.Add(a,_consts[35]))
Fn8024(m,b,aM,0,1)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *(*int32)(unsafe.Add(a,_consts[36]))
Fn8024(m,b,aO,0,1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *(*int32)(unsafe.Add(a,_consts[37]))
Fn8024(m,b,aQ,0,1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *(*int32)(unsafe.Add(a,_consts[38]))
Fn8024(m,b,aS,0,1)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *(*int32)(unsafe.Add(a,_consts[39]))
Fn8024(m,b,aU,0,1)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *(*int32)(unsafe.Add(a,_consts[40]))
Fn8024(m,b,aW,0,1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *(*int32)(unsafe.Add(a,_consts[41]))
Fn8024(m,b,aY,0,1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *(*int32)(unsafe.Add(a,_consts[42]))
Fn8024(m,b,a0,0,1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *(*int32)(unsafe.Add(a,_consts[43]))
Fn8024(m,b,a2,0,1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *(*int32)(unsafe.Add(a,_consts[44]))
Fn8024(m,b,a4,0,1)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *(*int32)(unsafe.Add(a,_consts[45]))
Fn8024(m,b,a6,0,1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *(*int32)(unsafe.Add(a,_consts[46]))
Fn8024(m,b,a8,0,1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *(*int32)(unsafe.Add(a,_consts[47]))
Fn8024(m,b,ba,0,1)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *(*int32)(unsafe.Add(a,_consts[48]))
Fn8024(m,b,bc,0,1)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *(*int32)(unsafe.Add(a,_consts[49]))
Fn8024(m,b,be,0,1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *(*int32)(unsafe.Add(a,_consts[50]))
Fn8024(m,b,bg,0,1)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *(*int32)(unsafe.Add(a,_consts[51]))
Fn8024(m,b,bi,0,1)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *(*int32)(unsafe.Add(a,_consts[52]))
Fn8024(m,b,bk,0,1)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *(*int32)(unsafe.Add(a,_consts[53]))
Fn8024(m,b,bm,0,1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *(*int32)(unsafe.Add(a,_consts[54]))
Fn8024(m,b,bo,0,1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *(*int32)(unsafe.Add(a,_consts[55]))
Fn8024(m,b,bq,0,1)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *(*int32)(unsafe.Add(a,_consts[56]))
Fn8024(m,b,bs,0,1)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *(*int32)(unsafe.Add(a,_consts[57]))
Fn8024(m,b,bu,0,1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *(*int32)(unsafe.Add(a,_consts[58]))
Fn8024(m,b,bw,0,1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *(*int32)(unsafe.Add(a,_consts[59]))
Fn8024(m,b,by,0,1)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
n=Fn11471(m,9844351)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
o= *_i32(a,uint32(b)+20)
if o!=0{goto b
}
j=n
c:Fn13315(m,b)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
s=2
*_i32(a,uint32(d)+36)=j+s
*_i32(a,uint32(d)+32)=8598640
Fn9007(m,s,d+32)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
Fn11415(m,j)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
c=Fn13254(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *(*int32)(unsafe.Add(a,_consts[5]))
Fn8024(m,c,bM,1,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *(*int32)(unsafe.Add(a,_consts[6]))
Fn8024(m,c,bO,1,0)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *(*int32)(unsafe.Add(a,_consts[7]))
Fn8024(m,c,bQ,1,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *(*int32)(unsafe.Add(a,_consts[8]))
Fn8024(m,c,bS,1,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *(*int32)(unsafe.Add(a,_consts[9]))
Fn8024(m,c,bU,1,0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *(*int32)(unsafe.Add(a,_consts[10]))
Fn8024(m,c,bW,1,0)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *(*int32)(unsafe.Add(a,_consts[11]))
Fn8024(m,c,bY,1,0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *(*int32)(unsafe.Add(a,_consts[12]))
Fn8024(m,c,b0,1,0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2= *(*int32)(unsafe.Add(a,_consts[13]))
Fn8024(m,c,b2,1,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *(*int32)(unsafe.Add(a,_consts[14]))
Fn8024(m,c,b4,1,0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *(*int32)(unsafe.Add(a,_consts[15]))
Fn8024(m,c,b6,1,0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *(*int32)(unsafe.Add(a,_consts[16]))
Fn8024(m,c,b8,1,0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *(*int32)(unsafe.Add(a,_consts[17]))
Fn8024(m,c,ca,1,0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *(*int32)(unsafe.Add(a,_consts[18]))
Fn8024(m,c,cc,1,0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *(*int32)(unsafe.Add(a,_consts[19]))
Fn8024(m,c,ce,1,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg= *(*int32)(unsafe.Add(a,_consts[20]))
Fn8024(m,c,cg,1,0)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci= *(*int32)(unsafe.Add(a,_consts[21]))
Fn8024(m,c,ci,1,0)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *(*int32)(unsafe.Add(a,_consts[22]))
Fn8024(m,c,ck,1,0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm= *(*int32)(unsafe.Add(a,_consts[23]))
Fn8024(m,c,cm,1,0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co= *(*int32)(unsafe.Add(a,_consts[24]))
Fn8024(m,c,co,1,0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *(*int32)(unsafe.Add(a,_consts[25]))
Fn8024(m,c,cq,1,0)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs= *(*int32)(unsafe.Add(a,_consts[26]))
Fn8024(m,c,cs,1,0)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu= *(*int32)(unsafe.Add(a,_consts[27]))
Fn8024(m,c,cu,1,0)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw= *(*int32)(unsafe.Add(a,_consts[28]))
Fn8024(m,c,cw,1,0)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy= *(*int32)(unsafe.Add(a,_consts[29]))
Fn8024(m,c,cy,1,0)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA= *(*int32)(unsafe.Add(a,_consts[30]))
Fn8024(m,c,cA,1,0)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC= *(*int32)(unsafe.Add(a,_consts[31]))
Fn8024(m,c,cC,1,0)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE= *(*int32)(unsafe.Add(a,_consts[32]))
Fn8024(m,c,cE,1,0)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG= *(*int32)(unsafe.Add(a,_consts[33]))
Fn8024(m,c,cG,1,0)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI= *(*int32)(unsafe.Add(a,_consts[34]))
Fn8024(m,c,cI,1,0)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK= *(*int32)(unsafe.Add(a,_consts[35]))
Fn8024(m,c,cK,1,0)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM= *(*int32)(unsafe.Add(a,_consts[36]))
Fn8024(m,c,cM,1,0)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO= *(*int32)(unsafe.Add(a,_consts[37]))
Fn8024(m,c,cO,1,0)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ= *(*int32)(unsafe.Add(a,_consts[38]))
Fn8024(m,c,cQ,1,0)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
cS= *(*int32)(unsafe.Add(a,_consts[39]))
Fn8024(m,c,cS,1,0)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU= *(*int32)(unsafe.Add(a,_consts[40]))
Fn8024(m,c,cU,1,0)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW= *(*int32)(unsafe.Add(a,_consts[41]))
Fn8024(m,c,cW,1,0)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
cY= *(*int32)(unsafe.Add(a,_consts[42]))
Fn8024(m,c,cY,1,0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0= *(*int32)(unsafe.Add(a,_consts[43]))
Fn8024(m,c,c0,1,0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2= *(*int32)(unsafe.Add(a,_consts[44]))
Fn8024(m,c,c2,1,0)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4= *(*int32)(unsafe.Add(a,_consts[45]))
Fn8024(m,c,c4,1,0)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6= *(*int32)(unsafe.Add(a,_consts[46]))
Fn8024(m,c,c6,1,0)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c8= *(*int32)(unsafe.Add(a,_consts[47]))
Fn8024(m,c,c8,1,0)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
da= *(*int32)(unsafe.Add(a,_consts[48]))
Fn8024(m,c,da,1,0)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc= *(*int32)(unsafe.Add(a,_consts[49]))
Fn8024(m,c,dc,1,0)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
de= *(*int32)(unsafe.Add(a,_consts[50]))
Fn8024(m,c,de,1,0)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg= *(*int32)(unsafe.Add(a,_consts[51]))
Fn8024(m,c,dg,1,0)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
di= *(*int32)(unsafe.Add(a,_consts[52]))
Fn8024(m,c,di,1,0)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk= *(*int32)(unsafe.Add(a,_consts[53]))
Fn8024(m,c,dk,1,0)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm= *(*int32)(unsafe.Add(a,_consts[54]))
Fn8024(m,c,dm,1,0)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
do= *(*int32)(unsafe.Add(a,_consts[55]))
Fn8024(m,c,do,1,0)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq= *(*int32)(unsafe.Add(a,_consts[56]))
Fn8024(m,c,dq,1,0)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
ds= *(*int32)(unsafe.Add(a,_consts[57]))
Fn8024(m,c,ds,1,0)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
du= *(*int32)(unsafe.Add(a,_consts[58]))
Fn8024(m,c,du,1,0)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
dw= *(*int32)(unsafe.Add(a,_consts[59]))
Fn8024(m,c,dw,1,0)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
t=Fn11471(m,9844351)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
u= *_i32(a,uint32(c)+20)
if u!=0{goto d
}
l=t
e:Fn13315(m,c)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
y=2
*_i32(a,uint32(d)+4)=l+y
*_i32(a,uint32(d))=8587295
Fn9007(m,y,d)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
Fn11415(m,l)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
Fn9008(m)
a=m.M
dJ=m.ExcPending
if dJ==0{m.G0=d+80
return
}
a:return
b:bB= *_i32(a,uint32(b)+16)
e=n
f=bB
p=o<<5
f:bC=int32(*_u8(a,uint32(f+8)))
if bC!=0{goto g
}
i=e
h:q=32
r=p-q
if r!=0{e=i
f=f+q
p=r
goto f
}
j=i
goto c
g:bD= *_i32(a,uint32(f))
*_i32(a,uint32(d)+52)=bD
*_i32(a,uint32(d)+48)=e
bE=Fn13850(m,d+76,0,9204971,d+48)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn11415(m,e)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(d)+76)
i=bH
goto h
d:dz= *_i32(a,uint32(c)+16)
g=t
h=dz
v=u<<5
i:dA=int32(*_u8(a,uint32(h+8)))
if dA!=0{goto j
}
k=g
k:w=32
x=v-w
if x!=0{g=k
h=h+w
v=x
goto i
}
l=k
goto e
j:dB= *_i32(a,uint32(h))
*_i32(a,uint32(d)+20)=dB
*_i32(a,uint32(d)+16)=g
dC=Fn13850(m,d+76,0,9204971,d+16)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
Fn11415(m,g)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
dF= *_i32(a,uint32(d)+76)
k=dF
goto k
}
func Fn8636(m*base.Module,l0 int32,l1 int32){a:=m.M
var bn,dp,g,dq,dr,ds,k,f,dt,b,l,am,du,bo,bp,dv int32
var bq,br,dw,dx,dy,bs,c,dz,bt,an,bu,dA,dB,bv,N,dC int32
var dD,bw,dE,dF,dG,j,bx,by,dH,bz,bA,n,O,dI,dJ,P int32
var bB,bC,dK,dL,dM,dN,dO,bD,bE,dP,dQ,dR,bF,dS,ao,bG int32
var dT,dU,x,bH,bI,bJ,dV,Q,bK,bL,dW,dX,ap,dY,o,p int32
var aq,R,dZ,ar,as,y,bM,at,bN,bO,bP,au,d0,bQ,bR,bS int32
var d1,q,d2,d3,d4,d5,d6,d7,bT,d8,bU,av,bV,d9,ea,z int32
var bW,bX,bY,eb,S,bZ,A,b0,aw,ec,d,r,ax,T,ed,ay int32
var az,B,b1,aA,b2,b3,b4,aB,ee,b5,b6,b7,ef,s,C,b8 int32
var eg,eh,b9,ei,ca,ej,cb,cc,U,ek,cd,aC,aD,ce,el,em int32
var cf,en,cg,eo,ch,ci,V,ep,cj,aE,aF,ck,aG,eq,cl,aH int32
var cm,W,X,cn,er,es,co,aI,cp,aJ,aK,D,et,eu,cq,ev int32
var i,cr,Y,ew,ex,cs,ey,ez,eA,h,aL,aM,aN,aO,Z,eB int32
var eC,ct,t,cu,cv,cw,aa,aP,eD,aQ,cx,cy,eE,ab,cz,E int32
var aR,eF,cA,cB,eG,eH,cC,eI,cD,eJ,cE,cF,ac,eK,cG,aS int32
var aT,e,u,aU,ad,eL,aV,aW,F,cH,aX,cI,cJ,cK,aY,eM int32
var cL,cM,cN,eN,v,G,cO,eO,eP,cP,eQ,cQ,eR,cR,cS,ae int32
var eS,cT,aZ,a0,cU,a1,eT,cV,a2,cW,af,ag,cX,eU,eV,cY int32
var a3,cZ,a4,a5,H,eW,eX,c0,eY,w,c1,c2,c3,a6,eZ,e0 int32
var c4,e1,c5,e2,I,a7,a8,a9,ba,e3,e4,e5,e6,c6,c7,e7 int32
var e8,e9,fa,c8,fb,bb,fc,fd,fe,c9,ff,da,fg int32
var fh,db,fi,dc,dd,bc,de,bd,ah,fj,J,df,be,dg,bf,ai int64
var aj,fk,fl,fm,K,fn,fo,dh,fp,fq,bg,fr,fs,di,ft,L int64
var fu,fv,dj,bh,dk,bi,ak,al,fw,fx,dl,fy,fz,bj,fA,fB int64
var fC,bk,dm,bl,bm,fD,dn,do int64
_,_,_,_,_,_,_,_,_,_=dL,dN,dW,d2,d4,e4,e7,e9,fp,fy
bn=0
dp=m.G0
g=dp-16
m.G0=g
dq= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(g)+4)=g+8
*_i32(a,uint32(g))=g+12
dr=Fn11538(m,dq,9510954,g)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if dr== -1{goto v
}
k= *_i32(a,uint32(g)+8)
if 2<=uint32(k){goto T
}
da=0
Fn8634(m,l0,l1,1,da,da)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
v:m.G0=g+16
return
a:return
T:f= *_i32(a,uint32(g)+12)
dt=m.G0
b=dt-96
m.G0=b
l=f
am=bn
U:du=int32(*_u8(a,uint32(l+8)))
if du!=7{goto V
}
bt=am+1
if k!=bt{l=l+16
am=bt
goto U
}
an=f
bu=k
W:dA= *_i32(a,uint32(an))
dB= *_i32(a,uint32(dA)+24)
if dB!=0{goto X
}
N= *_i32(a,uint32(f))
dC=int32(*_u8(a,uint32(f)+9))
if dC==0{goto w
}
dD=int32(*_u8(a,uint32(N)+4))
if dD&192!=0{goto w
}
bw=1
dE= *_i32(a,uint32(N))
if dE==bw{j=N
bx=bw
goto Y
}
w:dF=Fn13279(m,N)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
j=dF
bx=0
Y: *_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=j
by= *_i32(a,uint32(j)+20)
if by!=0{goto Z
}
aa:if bx==0{goto c
}
bE= *_i32(a,uint32(l1))
dP= *_i32(a,uint32(bE))
*_i32(a,uint32(bE))=dP+1
c:m.G0=b+96
goto v
V:bo=int32(*_u8(a,uint32(l)+8))
if bo==10{goto ab
}
bq=l
br=bo
ac:switch br&255-2{case 0:goto ad
case 1:goto ae
case 2:goto af
case 3:goto ag
case 4:goto ah
case 5:goto ai
case 6:goto aj
case 7:goto ak
case 8,9,13,15:goto al
case 10:goto am
case 11:goto an
case 12:goto ao
case 14:goto ap
case 16:goto aq
case 17:goto ar
default:bs=8793884
}
as:c=bs
b: *_i32(a,uint32(b))=c
Fn11510(m,am+1,8752040,b)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
goto c
aq:bs=8787396
goto as
ae:c=8879606
goto b
ad:c=8905609
goto b
al:base.Wasm_trap_unreachable()
for{}
ar:c=8524527
goto b
ap:c=9023364
goto b
ao:c=9017202
goto b
ai:c=8423666
goto b
an:c=8952703
goto b
am:c=8952984
goto b
ak:c=8987399
goto b
ah:c=8850815
goto b
ag:c=8524692
goto b
af:c=8482294
goto b
aj:dw= *_i32(a,uint32(bq))
dx= *_i32(a,uint32(dw)+16)
dy= *_i32(a,uint32(dx)+4)
c=dy+20
goto b
ab:bp= *_i32(a,uint32(l))
dv=int32(*_u8(a,uint32(bp)+16))
bq=bp+8
br=dv
goto ac
at: *_i32(a,uint32(b)+80)=4
*_i64(a,uint32(b)+72)=1
dQ= *_i32(a,uint32(f)+16)
dR= *_i32(a,uint32(dQ)+24)
bF=0
Fn13253(m,b+16,dR,bF,bF)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
ao= *_i32(a,uint32(f)+16)
bG= *_i32(a,uint32(ao)+20)
if bG!=0{goto au
}
av:if 3<=uint32(k){goto aw
}
ax:Y= *_i32(a,uint32(f))
ew=int32(*_u8(a,uint32(f)+9))
if ew==0{goto x
}
ex=int32(*_u8(a,uint32(Y)+4))
if ex&192!=0{goto x
}
cs=1
ey= *_i32(a,uint32(Y))
if ey==cs{h=Y
aL=cs
goto ay
}
x:ez=Fn13279(m,Y)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
h=ez
aL=0
ay: *_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=h
aM= *_i32(a,uint32(h)+20)
aN=aM+63
aO=int32(uint32(aN)>>6)
Z=aO<<3
if 262208<=uint32(aN){goto az
}
ct=b-(Z+15)&1073741808
m.G0=ct
t=ct
aA:if Z!=0{goto aB
}
aC:cu= *_i32(a,uint32(h)+8)
cv=32-cu<<2&16
if aM!=0{goto aD
}
aE:c3=0
if aL==c3{goto aF
}
a6= *_i32(a,uint32(f))
eZ=int32(*_u8(a,uint32(f)+9))
if eZ==0{goto y
}
e0=int32(*_u8(a,uint32(a6)+4))
if e0&192!=0{goto y
}
c4=1
e1= *_i32(a,uint32(a6))
if e1==c4{I=h
a7=c4
goto z
}
y:c5=Fn13279(m,a6)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=c5
I=c5
a7=0
z:if aO==0{goto aG
}
a8=0
a9=16
bk=0
aH:dm= *_i64(a,uint32(t+a8<<3))
if dm!=0{goto aI
}
aJ:c8=a8+1
if aO!=c8{a8=c8
a9=a9+(2048-cu<<8&1024)
bk=bk- -64
goto aH
}
aG:bb=a7
aK:if uint32(aN)<262208{goto A
}
if t==0{goto A
}
Fn11415(m,t)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
Fn13313(m,b+16)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
if bb!=0{goto m
}
goto c
X:bv=bu-1
if bv!=0{an=an+16
bu=bv
goto W
}
goto at
Z:dH= *_i32(a,uint32(j)+16)
bz=0
bA=by
n=dH
O=bn
aL:dI=int32(*_u8(a,uint32(j)+8))
if dI&4!=0{goto aM
}
dJ= *_i32(a,uint32(n)+24)
fh= *_i64(a,uint32(n)+16)
P=dJ
bB=O
db=fh
bC=n+32
aN:dK=int32(*_u8(a,uint32(n)+8))
if dK==0{goto B
}
if P!=0{goto aO
}
dN=Fn13312(m,j,db)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
B:bD=bA-1
if bD!=0{bz=P
bA=bD
n=bC
O=bB
goto aL
}
goto aa
aM:P=bz
bB=O+1
db=base.I64_extend_i32_u(O)
bC=n+16
goto aN
aO:dL=Fn13309(m,j,P)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
goto B
C:Fn13313(m,b+16)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
goto c
au:dT= *_i32(a,uint32(ao)+8)
dU= *_i32(a,uint32(ao)+16)
x=dU
bH=bG
aP:bI=int32(*_u8(a,uint32(x+8)))
switch bI{case 0:goto d
default:Q=x
bK=bI
case 10:goto aQ
}
aR:switch bK&255-4{case 0:goto aS
default:case 2:goto aT
}
ap=Fn13649(m,Q)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if ap==0{goto C
}
o=ap
p=ap
aU:aq=int32(*_i8(a,uint32(o)+20))
if 57<aq{goto h
}
R= *_i32(a,uint32(o)+16)
if aq<=47{goto aV
}
aW:ar=o+20
as=b+88
y=0
bM=int32(*_u8(a,uint32(ar)))
at=base.B2i32(bM==45)
bN=ar+at
dd=int64(*_i8(a,uint32(bN)))
if base.B2i32(1<uint32(R))&base.B2i32(dd==48)!=0{q=y
goto e
}
if 19<R-at{q=y
goto e
}
bc=dd-48
*_i64(a,uint32(as))=bc
if bM==45{goto aX
}
bO=1
aY:if R!=bO{goto aZ
}
ah=bc
a0:d1=int32(*_u8(a,uint32(ar)))
if d1==45{goto a1
}
if ah<0{q=y
goto e
}
a2:q=1
e:if q==0{goto h
}
fj= *_i64(a,uint32(b)+88)
d2=Fn13303(m,b+16,fj,b+72)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
a3:if p==0{goto d
}
d6=int32(*_u8(a,uint32(p)+4))
if d6&64!=0{goto d
}
d7= *_i32(a,uint32(p))
bT=d7-1
*_i32(a,uint32(p))=bT
if bT!=0{goto d
}
Fn11415(m,p)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
d:bU=bH-1
if bU!=0{x=x+(32-dT<<2&16)
bH=bU
goto aP
}
goto av
aQ:bJ= *_i32(a,uint32(x))
dV=int32(*_u8(a,uint32(bJ)+16))
Q=bJ+8
bK=dV
goto aR
D:dW=Fn13303(m,b+16,dc,b+72)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
goto d
aS:fi= *_i64(a,uint32(Q))
dc=fi
goto D
aT:bL= *_i32(a,uint32(Q))
if bL!=0{o=bL
p=0
goto aU
}
dc=0
goto D
h:d4=Fn13286(m,b+16,o,b+72)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
goto a3
aV:if aq!=45{goto h
}
dZ=int32(*_u8(a,uint32(o)+21))
if uint32((dZ-58)&255)<246{goto h
}
goto aW
aX:bO=2
goto aY
aZ:bP=at^ -1+R
de=bc
au=bN+1
a4:d0=int32(*_u8(a,uint32(au)))
bQ=d0-48
if 9<uint32(bQ&255){q=y
goto e
}
bd=de*10+base.I64_extend_i32_u(bQ)&255
*_i64(a,uint32(as))=bd
bR=1
bS=bP-bR
if bS!=0{bP=bS
de=bd
au=au+bR
goto a4
}
ah=bd
goto a0
a1:if ah-1<0{q=y
goto e
}
*_i64(a,uint32(as))=0-ah
goto a2
aw:J=2
a5:av= *_i32(a,uint32(f+base.I32_wrap_i64(J)<<4))
bV= *_i32(a,uint32(av)+20)
if bV!=0{goto a6
}
a7:di=J+1
if di!=base.I64_extend_i32_u(k){J=di
goto a5
}
goto ax
a6:d9= *_i32(a,uint32(av)+8)
ea= *_i32(a,uint32(av)+16)
z=ea
bW=bV
a8:bX=int32(*_u8(a,uint32(z+8)))
switch bX{case 0:goto n
default:S=z
bZ=bX
case 10:goto a9
}
ba:A=b+16
switch bZ&255-4{case 0:goto bb
default:case 2:goto bc
}
aw=Fn13649(m,S)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if aw==0{goto C
}
d=aw
r=aw
bd:ax=int32(*_i8(a,uint32(d)+20))
if 57<ax{goto i
}
T= *_i32(a,uint32(d)+16)
if ax<=47{goto be
}
bf:ay=d+20
az=b+88
B=0
b1=int32(*_u8(a,uint32(ay)))
aA=base.B2i32(b1==45)
b2=ay+aA
df=int64(*_i8(a,uint32(b2)))
if base.B2i32(1<uint32(T))&base.B2i32(df==48)!=0{s=B
goto f
}
if 19<T-aA{s=B
goto f
}
be=df-48
*_i64(a,uint32(az))=be
if b1==45{goto bg
}
b3=1
bh:if T!=b3{goto bi
}
ai=be
bj:ef=int32(*_u8(a,uint32(ay)))
if ef==45{goto bk
}
if ai<0{s=B
goto f
}
bl:s=1
f:if s==0{goto i
}
C=b+16
aj= *_i64(a,uint32(b)+88)
b8=0
eg=int32(*_u8(a,uint32(C)+8))
if eg&4!=0{goto bm
}
ca= *_i32(a,uint32(C)+16)
ej= *_i32(a,uint32(C)+12)
cb= *_i32(a,uint32(ca+(ej|base.I32_wrap_i64(aj))<<2))
if cb== -1{aC=b8
goto o
}
cc=cb
bn:U=cc+ca
fl= *_i64(a,uint32(U)+16)
if fl!=aj{goto E
}
ek= *_i32(a,uint32(U)+24)
if ek!=0{goto E
}
aD=U
F:D=aD
bo:if r==0{i=D
goto j
}
et=int32(*_u8(a,uint32(r)+4))
if et&64!=0{i=D
goto j
}
eu= *_i32(a,uint32(r))
cq=eu-1
*_i32(a,uint32(r))=cq
if cq!=0{i=D
goto j
}
Fn11415(m,r)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
i=D
j:if i==0{goto n
}
fs= *_i64(a,uint32(i))
if fs!=J-1{goto n
}
*_i32(a,uint32(i)+8)=4
*_i64(a,uint32(i))=J
n:cr=bW-1
if cr!=0{z=z+(32-d9<<2&16)
bW=cr
goto a8
}
goto a7
a9:bY= *_i32(a,uint32(z))
eb=int32(*_u8(a,uint32(bY)+16))
S=bY+8
bZ=eb
goto ba
i:ck=b+16
dh= *_i64(a,uint32(d)+8)
if dh==0{goto bp
}
bg=dh
bq:aG= *_i32(a,uint32(ck)+16)
eq= *_i32(a,uint32(ck)+12)
cl= *_i32(a,uint32(aG+(eq|base.I32_wrap_i64(bg))<<2))
if cl== -1{goto br
}
aH=cl+aG
cm= *_i32(a,uint32(aH)+24)
if cm==d{aJ=aH
goto G
}
W=aH
X=cm
bs:fr= *_i64(a,uint32(W)+16)
if fr!=bg{goto p
}
if X==0{goto p
}
cn= *_i32(a,uint32(X)+16)
er= *_i32(a,uint32(d)+16)
if cn!=er{goto p
}
es=Fn37983(m,X+20,d+20,cn)
a=m.M
if es==0{aJ=W
goto G
}
p:co= *_i32(a,uint32(W)+12)
if co== -1{goto bt
}
aI=co+aG
cp= *_i32(a,uint32(aI)+24)
if cp!=d{W=aI
X=cp
goto bs
}
aJ=aI
G:aK=aJ
H:D=aK
goto bo
I:ce=0
el=int32(*_u8(a,uint32(A)+8))
if el&4!=0{goto bu
}
cg= *_i32(a,uint32(A)+16)
eo= *_i32(a,uint32(A)+12)
ch= *_i32(a,uint32(cg+(eo|base.I32_wrap_i64(K))<<2))
if ch== -1{aE=ce
goto q
}
ci=ch
bv:V=ci+cg
fo= *_i64(a,uint32(V)+16)
if fo!=K{goto J
}
ep= *_i32(a,uint32(V)+24)
if ep!=0{goto J
}
aF=V
K:i=aF
goto j
bb:fm= *_i64(a,uint32(S))
K=fm
goto I
bc:b0= *_i32(a,uint32(S))
if b0!=0{d=b0
r=0
goto bd
}
K=0
goto I
be:if ax!=45{goto i
}
ed=int32(*_u8(a,uint32(d)+21))
if uint32((ed-58)&255)<246{goto i
}
goto bf
bg:b3=2
goto bh
bi:b4=aA^ -1+T
dg=be
aB=b2+1
bw:ee=int32(*_u8(a,uint32(aB)))
b5=ee-48
if 9<uint32(b5&255){s=B
goto f
}
bf=dg*10+base.I64_extend_i32_u(b5)&255
*_i64(a,uint32(az))=bf
b6=1
b7=b4-b6
if b7!=0{b4=b7
dg=bf
aB=aB+b6
goto bw
}
ai=bf
goto bj
bk:if ai-1<0{s=B
goto f
}
*_i64(a,uint32(az))=0-ai
goto bl
o:aD=aC
goto F
bm:fk=int64(*_u32(a,uint32(C)+20))
if uint64(aj)<uint64(fk){goto bx
}
by:aD=0
goto F
bx:eh= *_i32(a,uint32(C)+16)
b9=eh+base.I32_wrap_i64(aj)<<4
ei=int32(*_u8(a,uint32(b9)+8))
if ei!=0{aC=b9
goto o
}
goto by
bz:aC=b8
goto o
E:cd= *_i32(a,uint32(U)+12)
if cd!= -1{cc=cd
goto bn
}
goto bz
q:aF=aE
goto K
bu:fn=int64(*_u32(a,uint32(A)+20))
if uint64(K)<uint64(fn){goto bA
}
bB:aF=0
goto K
bA:em= *_i32(a,uint32(A)+16)
cf=em+base.I32_wrap_i64(K)<<4
en=int32(*_u8(a,uint32(cf)+8))
if en!=0{aE=cf
goto q
}
goto bB
bC:aE=ce
goto q
J:cj= *_i32(a,uint32(V)+12)
if cj!= -1{ci=cj
goto bv
}
goto bC
bp:fp=Fn13772(m,d)
a=m.M
fq= *_i64(a,uint32(d)+8)
bg=fq
goto bq
br:aK=0
goto H
bt:aK=0
goto H
az:eB=Fn11462(m,Z)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
t=eB
goto aA
aB:base.MemoryFill(m,t,int32(0),Z)
goto aC
aD:cw=0
aa=cw
aP=cw
bD:eD= *_i32(a,uint32(h)+16)
aQ=eD+aP
cx=int32(*_u8(a,uint32(aQ+8)))
switch cx{case 0:goto L
default:ab=aQ
cz=cx
case 10:goto bE
}
bF:E=b+16
switch cz&255-4{case 0:goto bG
default:case 2:goto bH
}
aR=Fn13649(m,ab)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
if aR==0{bb=aL
goto aK
}
e=aR
u=aR
bI:aU=int32(*_i8(a,uint32(e)+20))
if 57<aU{goto k
}
ad= *_i32(a,uint32(e)+16)
if aU<=47{goto bJ
}
bK:aV=e+20
aW=b+88
F=0
cH=int32(*_u8(a,uint32(aV)))
aX=base.B2i32(cH==45)
cI=aV+aX
dj=int64(*_i8(a,uint32(cI)))
if base.B2i32(1<uint32(ad))&base.B2i32(dj==48)!=0{v=F
goto g
}
if 19<ad-aX{v=F
goto g
}
bh=dj-48
*_i64(a,uint32(aW))=bh
if cH==45{goto bL
}
cJ=1
bM:if ad!=cJ{goto bN
}
ak=bh
bO:eN=int32(*_u8(a,uint32(aV)))
if eN==45{goto bP
}
if ak<0{v=F
goto g
}
bQ:v=1
g:if v==0{goto k
}
G=b+16
al= *_i64(a,uint32(b)+88)
cO=0
eO=int32(*_u8(a,uint32(G)+8))
if eO&4!=0{goto bR
}
cQ= *_i32(a,uint32(G)+16)
eR= *_i32(a,uint32(G)+12)
cR= *_i32(a,uint32(cQ+(eR|base.I32_wrap_i64(al))<<2))
if cR== -1{aZ=cO
goto r
}
cS=cR
bS:ae=cS+cQ
fx= *_i64(a,uint32(ae)+16)
if fx!=al{goto M
}
eS= *_i32(a,uint32(ae)+24)
if eS!=0{goto M
}
a0=ae
N:H=a0
bT:if u==0{w=H
goto l
}
eW=int32(*_u8(a,uint32(u)+4))
if eW&64!=0{w=H
goto l
}
eX= *_i32(a,uint32(u))
c0=eX-1
*_i32(a,uint32(u))=c0
if c0!=0{w=H
goto l
}
Fn11415(m,u)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
w=H
l:if w!=0{goto bU
}
bV:c1=t+int32(uint32(aa)>>3)&536870904
fC= *_i64(a,uint32(c1))
*_i64(a,uint32(c1))=fC|int64(1)<<(uint(base.I64_extend_i32_u(aa))%64)
L:c2=aa+1
if aM!=c2{aa=c2
aP=cv+aP
goto bD
}
goto aE
bE:cy= *_i32(a,uint32(aQ))
eE=int32(*_u8(a,uint32(cy)+16))
ab=cy+8
cz=eE
goto bF
O:cB=0
eG=int32(*_u8(a,uint32(E)+8))
if eG&4!=0{goto bW
}
cD= *_i32(a,uint32(E)+16)
eJ= *_i32(a,uint32(E)+12)
cE= *_i32(a,uint32(cD+(eJ|base.I32_wrap_i64(L))<<2))
if cE== -1{aS=cB
goto s
}
cF=cE
bX:ac=cF+cD
fv= *_i64(a,uint32(ac)+16)
if fv!=L{goto P
}
eK= *_i32(a,uint32(ac)+24)
if eK!=0{goto P
}
aT=ac
Q:w=aT
goto l
bG:ft= *_i64(a,uint32(ab))
L=ft
goto O
bH:cA= *_i32(a,uint32(ab))
if cA!=0{e=cA
u=0
goto bI
}
L=0
goto O
s:aT=aS
goto Q
bW:fu=int64(*_u32(a,uint32(E)+20))
if uint64(L)<uint64(fu){goto bY
}
bZ:aT=0
goto Q
bY:eH= *_i32(a,uint32(E)+16)
cC=eH+base.I32_wrap_i64(L)<<4
eI=int32(*_u8(a,uint32(cC)+8))
if eI!=0{aS=cC
goto s
}
goto bZ
b0:aS=cB
goto s
P:cG= *_i32(a,uint32(ac)+12)
if cG!= -1{cF=cG
goto bX
}
goto b0
k:cU=b+16
dl= *_i64(a,uint32(e)+8)
if dl==0{goto b1
}
bj=dl
b2:a1= *_i32(a,uint32(cU)+16)
eT= *_i32(a,uint32(cU)+12)
cV= *_i32(a,uint32(a1+(eT|base.I32_wrap_i64(bj))<<2))
if cV== -1{goto b3
}
a2=cV+a1
cW= *_i32(a,uint32(a2)+24)
if cW==e{a4=a2
goto R
}
af=a2
ag=cW
b4:fA= *_i64(a,uint32(af)+16)
if fA!=bj{goto t
}
if ag==0{goto t
}
cX= *_i32(a,uint32(ag)+16)
eU= *_i32(a,uint32(e)+16)
if cX!=eU{goto t
}
eV=Fn37983(m,ag+20,e+20,cX)
a=m.M
if eV==0{a4=af
goto R
}
t:cY= *_i32(a,uint32(af)+12)
if cY== -1{goto b5
}
a3=cY+a1
cZ= *_i32(a,uint32(a3)+24)
if cZ!=e{af=a3
ag=cZ
goto b4
}
a4=a3
R:a5=a4
S:H=a5
goto bT
bJ:if aU!=45{goto k
}
eL=int32(*_u8(a,uint32(e)+21))
if uint32((eL-58)&255)<246{goto k
}
goto bK
bL:cJ=2
goto bM
bN:cK=aX^ -1+ad
dk=bh
aY=cI+1
b6:eM=int32(*_u8(a,uint32(aY)))
cL=eM-48
if 9<uint32(cL&255){v=F
goto g
}
bi=dk*10+base.I64_extend_i32_u(cL)&255
*_i64(a,uint32(aW))=bi
cM=1
cN=cK-cM
if cN!=0{cK=cN
dk=bi
aY=aY+cM
goto b6
}
ak=bi
goto bO
bP:if ak-1<0{v=F
goto g
}
*_i64(a,uint32(aW))=0-ak
goto bQ
r:a0=aZ
goto N
bR:fw=int64(*_u32(a,uint32(G)+20))
if uint64(al)<uint64(fw){goto b7
}
b8:a0=0
goto N
b7:eP= *_i32(a,uint32(G)+16)
cP=eP+base.I32_wrap_i64(al)<<4
eQ=int32(*_u8(a,uint32(cP)+8))
if eQ!=0{aZ=cP
goto r
}
goto b8
b9:aZ=cO
goto r
M:cT= *_i32(a,uint32(ae)+12)
if cT!= -1{cS=cT
goto bS
}
goto b9
b1:fy=Fn13772(m,e)
a=m.M
fz= *_i64(a,uint32(e)+8)
bj=fz
goto b2
b3:a5=0
goto S
b5:a5=0
goto S
bU:fB= *_i64(a,uint32(w))
if fB==base.I64_extend_i32_u(k)-1{goto L
}
goto bV
aF:I=h
a7=c3
goto z
aI:ba=a9
bl=dm
bm=bk
ca:if bl&1==0{goto u
}
e3=int32(*_u8(a,uint32(h)+8))
if e3&4!=0{goto cb
}
e6= *_i32(a,uint32(h)+16)
c6=e6+ba
c7= *_i32(a,uint32(c6+8))
if c7!=0{goto cc
}
fD= *_i64(a,uint32(c6))
e9=Fn13312(m,I,fD)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
u:dn=1
do=int64(uint64(bl)>>(uint(dn)%64))
if do!=0{ba=ba+cv
bl=do
bm=bm+dn
goto ca
}
goto aJ
cb:e4=Fn13312(m,I,bm)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
goto u
cc:e7=Fn13309(m,I,c7)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
goto u
m:c9= *_i32(a,uint32(l1))
ff= *_i32(a,uint32(c9))
*_i32(a,uint32(c9))=ff+1
goto c
A:Fn13313(m,b+16)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
if bb==0{goto c
}
goto m
goto m
}
func Fn8672(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,bc,b,r,bd,z,be,N,bf,O,bg,bh,P,ag,ah,bi int32
var bj,bk,bl,bm,s,ai,i,l,Q,R,bn,aj,ak,bo,al,am int32
var bp,bq,br,an,d,bs,bt,ao,n,ap,A,bu,aq,bv,bw,bx int32
var by,ar,bz,as,bA,bB,bC,B,S,o,at,C,D,bD,bE,T int32
var t,au,bF,bG,U,av,bH,aw,bI,V,u,ax,bJ,bK,W,ay int32
var bL,az,bM,bN,bO,aA,bP,bQ,bR,aB,bS,aC,v,bT,aD,g int32
var aE,j,X,aF,Y,aG,aH,aI,Z,aJ,aK,k,p,E,F,bU int32
var bV,aa,G,aL,bW,bX,aM,bY,ab,H,aN,bZ,b0,aO,aP,b1 int32
var b2,b3,b4,b5,b6,aQ,b7,b8,b9,h,ca,aR,cb,aS,cc,cd int32
var ce,c,cf,cg,w,aT,ch,aU,ci,ac,aV,I,J,K,aW,ad int32
var cj,ck,cl,cm,cn,aX,co,aY,cp,aZ,ae,a0,af,a1,cq,a2 int32
var L,a3,cr,e,cs,ct,a4,cu,q,a5,cv,f,cw,cx,cy,a6 int32
var a7,cz,x,cA,cB,cC,cD,cE,cF,cG,a8,cH,cI,cJ,cK,cL int32
var cM,a9,ba int32
var cN,cO,cP,cQ,cR,cS,cT,bb int64
_,_,_,_,_,_,_=bN,bQ,b1,b5,ck,cw,cL
y=0
bc=m.G0
b=bc-112
m.G0=b
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+96)=y
if uint32(r)<=1{goto l
}
N=l0+48
bf=int32(*_u8(a,uint32(l0)+56))
if bf==1{goto m
}
bg=Fn11608(m,N,b+48,b+28,b+96)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg==0{goto f
}
P= *_i32(a,uint32(b)+96)
if P!=0{goto n
}
ag=9
o:if P!=0{goto p
}
ah=13
q:Fn11503(m,ag,1,P,ah,N)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
b:m.G0=b+112
return
l:Fn11502(m,2,-1)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
z=0
Fn11503(m,1,z,z,z,z)
a=m.M
be=m.ExcPending
if be==0{goto b
}
a:return
f:Fn11603(m,b+28)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=int32(*_u8(a,uint32(l0)+27))
if bk&8!=0{goto r
}
s=l0- -64
ai=1
i=r-ai
if i!=ai{goto s
}
b8=int32(*_u8(a,uint32(l0)+72))
if b8!=7{goto t
}
h= *_i32(a,uint32(s))
ca= *_i32(a,uint32(b)+48)
if ca!=0{goto u
}
v:cb= *_i32(a,uint32(l0)+68)
aS= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l1)+8)=aS
*_i32(a,uint32(l1)+4)=cb
*_i32(a,uint32(l1))=h
if aS&65280==0{goto b
}
cc= *_i32(a,uint32(h))
*_i32(a,uint32(h))=cc+1
goto b
m:O=0
*_i32(a,uint32(b)+28)=O
*_i32(a,uint32(b)+48)=O
*_i32(a,uint32(b)+96)=O
goto f
n:ag=11
goto o
p:ah=0
goto q
r:bl= *_i32(a,uint32(b)+96)
Fn11503(m,10,r,bl,0,N)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto b
s:l=s
Q=1
R=y
w:bn=int32(*_u8(a,uint32(l+8)))
if bn!=7{goto x
}
bt= *_i32(a,uint32(l))
ao= *_i32(a,uint32(bt)+24)
if uint32(R)<uint32(ao){goto y
}
n=R
z:ap=Q+1
if r!=ap{l=l+16
Q=ap
R=n
goto w
}
A=Fn13258(m,n)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if A==0{goto A
}
aq=1
bv=Fn13262(m,A,aq,aq)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv== -1{goto B
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=A
by= *_i32(a,uint32(b)+48)
if by==0{goto C
}
aC=i&7
v=Fn11465(m,i,16,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
aD=0
if 7<=uint32(r-2){goto D
}
aF=aD
E:Y=aF<<4+v+12
aG=aC
F: *_i32(a,uint32(Y))=0
aH=aG-1
if aH!=0{Y=Y+16
aG=aH
goto F
}
G: *_i32(a,uint32(b)+84)=i
*_i32(a,uint32(b)+76)=v
*_i32(a,uint32(b)+72)=b+96
if n==0{goto g
}
aI=y
H:Z=0
I:aJ=4
aK=Z<<(uint(aJ)%32)
k=v+aK
p= *_i32(a,uint32(k)+12)
E= *_i32(a,uint32(aK+s))
F= *_i32(a,uint32(E)+20)
bU=int32(*_u8(a,uint32(E)+8))
if bU&aJ!=0{goto J
}
if uint32(F)<=uint32(p){goto d
}
bY= *_i32(a,uint32(E)+16)
ab=p
H=bY+p<<5
K:aN=H+8
bZ=int32(*_u8(a,uint32(aN)))
if bZ!=0{goto L
}
aO=ab+1
if F!=aO{ab=aO
H=H+32
goto K
}
d: *_i32(a,uint32(k)+8)=1
h:aP=Z+1
if aP!=i{Z=aP
goto I
}
b1=Fn12021(m,b+48,b+28)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3=int32(*_u8(a,uint32(b)+104))
if b3==0{goto g
}
b4= *_i32(a,uint32(l1))
b5=Fn13302(m,b4,b+96)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
aQ=aI+1
if aQ!=n{aI=aQ
goto H
}
g:Fn11415(m,v)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto b
x:aj=int32(*_u8(a,uint32(l)+8))
if aj==10{goto M
}
al=l
am=aj
N:switch am&255-2{case 0:goto O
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
default:an=8793884
}
ad:d=an
c: *_i32(a,uint32(b))=d
Fn11510(m,Q+1,8752040,b)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto b
ab:an=8787396
goto ad
P:d=8879606
goto c
O:d=8905609
goto c
W:base.Wasm_trap_unreachable()
for{}
ac:d=8524527
goto c
aa:d=9023364
goto c
Z:d=9017202
goto c
T:d=8423666
goto c
Y:d=8952703
goto c
X:d=8952984
goto c
V:d=8987399
goto c
S:d=8850815
goto c
R:d=8524692
goto c
Q:d=8482294
goto c
U:bp= *_i32(a,uint32(al))
bq= *_i32(a,uint32(bp)+16)
br= *_i32(a,uint32(bq)+4)
d=br+20
goto c
M:ak= *_i32(a,uint32(l))
bo=int32(*_u8(a,uint32(ak)+16))
al=ak+8
am=bo
goto N
y:n=ao
goto z
A: *_i32(a,uint32(l1)+8)=1
goto b
B:Fn11415(m,A)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
C:ar=Fn11470(m,i,4)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if n==0{goto i
}
as=y
ae:bA= *(*int32)(unsafe.Add(a,_consts[60]))
if bA!=0{goto i
}
bB=Fn13257(m,i)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(b)+104)=775
*_i32(a,uint32(b)+96)=bB
B=0
af:S=ar+B<<2
o= *_i32(a,uint32(S))
at=4
C= *_i32(a,uint32(s+B<<(uint(at)%32)))
D= *_i32(a,uint32(C)+20)
bD=int32(*_u8(a,uint32(C)+8))
if bD&at!=0{goto ag
}
if uint32(D)<=uint32(o){goto e
}
bI= *_i32(a,uint32(C)+16)
V=o
u=bI+o<<5
ah:ax=u+8
bJ=int32(*_u8(a,uint32(ax)))
if bJ!=0{goto ai
}
az=V+1
if D!=az{V=az
u=u+32
goto ah
}
e: *_i32(a,uint32(b)+16)=1
j:bM= *_i32(a,uint32(b)+96)
bN=Fn13302(m,bM,b+8)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
aA=B+1
if aA!=i{B=aA
goto af
}
bP= *_i32(a,uint32(l1))
bQ=Fn13302(m,bP,b+96)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
aB=as+1
if aB!=n{as=aB
goto ae
}
i:Fn11415(m,ar)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto b
ag:if uint32(D)<=uint32(o){goto e
}
bE= *_i32(a,uint32(C)+16)
T=o
t=bE+o<<4
aj:au=t+8
bF=int32(*_u8(a,uint32(au)))
if bF!=0{goto ak
}
aw=T+1
if D!=aw{T=aw
t=t+16
goto aj
}
goto e
ak:bG= *_i32(a,uint32(t+4))
U= *_i32(a,uint32(t))
av= *_i32(a,uint32(au))
*_i32(a,uint32(b)+16)=av
*_i32(a,uint32(b)+12)=bG
*_i32(a,uint32(b)+8)=U
if av&65280!=0{goto al
}
am: *_i32(a,uint32(S))=T+1
goto j
al:bH= *_i32(a,uint32(U))
*_i32(a,uint32(U))=bH+1
goto am
ai:bK= *_i32(a,uint32(u+4))
W= *_i32(a,uint32(u))
ay= *_i32(a,uint32(ax))
*_i32(a,uint32(b)+16)=ay
*_i32(a,uint32(b)+12)=bK
*_i32(a,uint32(b)+8)=W
if ay&65280!=0{goto an
}
ao: *_i32(a,uint32(S))=V+1
goto j
an:bL= *_i32(a,uint32(W))
*_i32(a,uint32(W))=bL+1
goto ao
D:g=v
aE=aD
ap:j=0
*_i32(a,uint32(g+124))=j
*_i32(a,uint32(g+108))=j
*_i32(a,uint32(g+92))=j
*_i32(a,uint32(g+76))=j
*_i32(a,uint32(g+60))=j
*_i32(a,uint32(g+44))=j
*_i32(a,uint32(g+28))=j
*_i32(a,uint32(g+12))=j
X=aE+8
if i&-8!=X{g=g+128
aE=X
goto ap
}
if aC==0{goto G
}
aF=X
goto E
J:if uint32(F)<=uint32(p){goto d
}
bV= *_i32(a,uint32(E)+16)
aa=p
G=bV+p<<4
aq:aL=G+8
bW=int32(*_u8(a,uint32(aL)))
if bW!=0{goto ar
}
aM=aa+1
if F!=aM{aa=aM
G=G+16
goto aq
}
goto d
ar:bX= *_i32(a,uint32(aL))
cN= *_i64(a,uint32(G))
*_i32(a,uint32(k)+12)=aa+1
*_i32(a,uint32(k)+8)=bX
*_i64(a,uint32(k))=cN
goto h
L:b0= *_i32(a,uint32(aN))
cO= *_i64(a,uint32(H))
*_i32(a,uint32(k)+12)=ab+1
*_i32(a,uint32(k)+8)=b0
*_i64(a,uint32(k))=cO
goto h
t:Fn11508(m,2,6,s)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto b
as: *_i32(a,uint32(b)+84)=1
*_i32(a,uint32(b)+72)=b+96
cd=int32(*_u8(a,uint32(h)+8))
if cd&4!=0{goto at
}
e=Fn13257(m,aR)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=e
Fn13265(m,e)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
a4= *_i32(a,uint32(h)+20)
if a4==0{goto b
}
cu= *_i32(a,uint32(h)+16)
q=cu
a5=a4<<5
au:cv=int32(*_u8(a,uint32(q+8)))
if cv==0{goto k
}
*_i32(a,uint32(b)+76)=q
f= *_i32(a,uint32(q+24))
cQ= *_i64(a,uint32(q+16))
cw=Fn12021(m,b+48,b+28)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy=int32(*_u8(a,uint32(b)+104))
if cy==0{goto b
}
if f!=0{goto av
}
cL=Fn13300(m,e,cQ,b+96)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
k:a9=32
ba=a5-a9
if ba!=0{q=q+a9
a5=ba
goto au
}
goto b
u:aR= *_i32(a,uint32(h)+24)
if aR!=0{goto as
}
goto v
at:ce= *_i32(a,uint32(h)+20)
c=Fn13257(m,ce)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=c
Fn13263(m,c)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
w= *_i32(a,uint32(c)+20)
aT= *_i32(a,uint32(h)+20)
if aT==0{goto aw
}
ch= *_i32(a,uint32(h)+16)
aU=0
ci= *_i32(a,uint32(c)+16)
ac=4
aV=aT<<(uint(ac)%32)
I=ch
J=ci+w<<(uint(ac)%32)
K=aU-w
aW=aV
ad=aU
ax:cj=int32(*_u8(a,uint32(I+8)))
if cj!=0{goto ay
}
aZ=0
*_i32(a,uint32(b)+104)=aZ
ae=ad+1
a0=aZ
az:cP= *_i64(a,uint32(b)+96)
*_i64(a,uint32(J))=cP
*_i32(a,uint32(J+8))=a0
af=16
a1=aW-af
if a1!=0{I=I+af
J=J+af
K=K-1
aW=a1
ad=ae
goto ax
}
cq= *_i32(a,uint32(c)+20)
a2=cq
L=w+int32(uint32(aV-16)>>(uint(ac)%32))+1
a3=ae
aA: *_i32(a,uint32(c)+20)=L
*_i32(a,uint32(c)+32)=0
*_i64(a,uint32(c)+40)=base.I64_extend_i32_u(L)
cr= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=L+cr-(a2+a3)
goto b
aw:a2=w
L=w
a3=0
goto aA
ay: *_i32(a,uint32(b)+76)=I
ck=Fn12021(m,b+48,b+28)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm=int32(*_u8(a,uint32(b)+104))
if cm==0{aX=0
*_i32(a,uint32(c)+32)=aX
co= *_i32(a,uint32(c)+20)
aY=aX-K
*_i32(a,uint32(c)+20)=aY
*_i64(a,uint32(c)+40)=base.I64_extend_i32_u(aY)
cp= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=cp-co-K
goto b
}
cn= *_i32(a,uint32(b)+104)
ae=ad
a0=cn
goto az
av:a6= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=a6+1
cR= *_i64(a,uint32(b)+96)
a7=a6<<5
cz= *_i32(a,uint32(e)+16)
x=a7+cz
cA= *_i32(a,uint32(b)+104)
*_i32(a,uint32(x)+8)=cA
*_i64(a,uint32(x))=cR
cB=int32(*_u8(a,uint32(f)+4))
if cB&64!=0{goto aB
}
cC= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=cC& -17
cD=int32(*_u8(a,uint32(f)+4))
if cD&64==0{goto aC
}
aD:cS= *_i64(a,uint32(f)+8)
if cS==0{cF= *_i32(a,uint32(f)+16)
cT=Fn13773(m,f+20,cF)
a=m.M
*_i64(a,uint32(f)+8)=cT
}
aB: *_i32(a,uint32(x)+24)=f
bb= *_i64(a,uint32(f)+8)
*_i64(a,uint32(x)+16)=bb
cG= *_i32(a,uint32(e)+12)
a8=(cG|base.I32_wrap_i64(bb))<<2
cH= *_i32(a,uint32(e)+16)
cI= *_i32(a,uint32(a8+cH))
*_i32(a,uint32(x)+12)=cI
cJ= *_i32(a,uint32(e)+16)
*_i32(a,uint32(cJ+a8))=a7
cK= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=cK+1
goto k
aC:cE= *_i32(a,uint32(f))
*_i32(a,uint32(f))=cE+1
goto aD
}
func Fn10071(m*base.Module,l0 int32,l1 int32){a:=m.M
var cc,cd,ce,c,cf,e,cg,ag,U,ch,V,F,ci,t,cj,ck int32
var aY,cl,W,aZ,a0,cm,cn,co,cp,cq,cr,cs,ah,a1,G,a2 int32
var h,ai,aj,ak,ct,a3,cu,d,a4,u,cv,al,a5,a6,v,cw int32
var am,a7,a8,cx,an,cy,H,a9,ao,w,cz,ba,bb,bc,cA,X int32
var cB,cC,ap,aq,ar,as,bd,be,bf,Y,I,cD,f,at,cE,j int32
var cF,bg,cG,Z,cH,bh,au,av,bi,x,J,aw,bj,aa,bk,cI int32
var y,bl,bm,bn,cJ,cK,z,bo,ax,cL,bp,cM,bq,ay,cN,cO int32
var k,br,az,cP,cQ,cR,cS,cT,cU,cV,g,aA,cW,aB,K,cX int32
var bs,A,cY,aC,bt,cZ,bu,bv,c0,aD,L,c1,bw,B,c2,aE int32
var bx,i,l,aF,c3,c4,by,C,c5,aG,bz,aH,bA,n,b,c6 int32
var aI,N,c7,O,ab,c8,bB,c9,aJ,bC,bD,da,o,aK,db,bE int32
var p,bF,aL,dc,dd,bG,D,de,aM,bH,q,bI,df,aN,P,dg int32
var Q,ac,dh,bJ,di,aO,bK,aP,bL,dj,bM,bN,dk,bO,dl,aQ int32
var aR,dm,dn,do,dp,dq,r,aS,dr,ds,bP,E,dt,aT,bQ,s int32
var bR,du,aU,R,dv,S,ad,dw,bS,dx,aV,bT,aW,bU,ae,dy int32
var bV,aX,T,dz,bW,bX,bY,dA,dB,dC,dD,bZ,b0,b1,dE,dF int32
var af,dG,b2,dH,dI,dJ int32
var b3,b4,b5,b6,b7,b8,b9,ca,cb int64
_=cr
cc=m.G0
cd=m.G4
if cc-cd<65536{goto z
}
ce=m.G0
c=ce-208
m.G0=c
A:cf= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l0)+16)
cg= *_i32(a,uint32(e))
if cg==0{goto B
}
d:V= *_i32(a,uint32(e)+4)
if 0<V{goto C
}
D:t=Fn14031(m,cf,c- -64,128,0)
a=m.M
cj=m.ExcPending
if cj!=0{goto c
}
if 0<t{goto E
}
if t!= -1{goto e
}
cn= *(*int32)(unsafe.Add(a,_consts[61]))
if cn==27{goto d
}
e:co= *_i32(a,uint32(e))
Fn38023(m,co)
a=m.M
*_i64(a,uint32(e))=0
cp=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if cp==1{goto F
}
G: *(*int64)(unsafe.Add(a,_consts[63]))=0
cs=0
*(*uint8)(unsafe.Add(a,_consts[62]))=uint8(cs)
j:m.G0=c+208
return
z:base.Wasm_trap_unreachable()
for{}
H:if l1==0{goto j
}
dI= *(*int32)(unsafe.Add(a,_consts[64]))
if dI!=3{goto j
}
Fn13860(m)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
B:b3=base.I64_extend_i32_u(int32(1))
ag=base.I32_wrap_i64(b3*b3)
U=Fn38022(m,ag)
a=m.M
if U==0{goto f
}
ch=int32(*_u8(a,uint32(U-4)))
if ch&3==0{goto f
}
if ag==0{goto f
}
base.MemoryFill(m,U,int32(0),ag)
f: *_i32(a,uint32(e)+4)=0
*_i32(a,uint32(e))=U
goto d
I:ah=0
a1=Fn37982(m,F,ah,V)
a=m.M
G=a1-F
a2=G+1
h=Fn38022(m,a2)
a=m.M
*_u8(a,uint32(h+G))=uint8(ah)
if G!=0{goto J
}
K:ai=V-G
if 2<=ai{goto L
}
a3=ah
M:Fn38023(m,F)
a=m.M
*_i32(a,uint32(e))=a3
cu= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=cu-a2
d=Fn38022(m,24)
a=m.M
b4=0
*_i64(a,uint32(d)+4)=b4
*_i32(a,uint32(d))=8905105
*_i64(a,uint32(d)+12)=b4
*_i32(a,uint32(d)+20)=0
a4=0
u=Fn38022(m,20)
a=m.M
*_i32(a,uint32(u)+4)=5
*_i32(a,uint32(u))=8565601
cv=Fn9952(m,9413470,24)
a=m.M
*_i32(a,uint32(u)+16)=a4
*_i32(a,uint32(u)+12)=a4
*_i32(a,uint32(u)+8)=cv
al=d+8
N:a5= *_i32(a,uint32(al))
if a5!=0{al=a5+12
goto N
}
*_i32(a,uint32(al))=u
a6=0
v=Fn38022(m,20)
a=m.M
*_i32(a,uint32(v)+4)=12
*_i32(a,uint32(v))=8835609
cw=Fn9952(m,8835622,30)
a=m.M
*_i32(a,uint32(v)+16)=a6
*_i32(a,uint32(v)+12)=a6
*_i32(a,uint32(v)+8)=cw
am=d+8
O:a7= *_i32(a,uint32(am))
if a7!=0{am=a7+12
goto O
}
*_i32(a,uint32(am))=v
*_i32(a,uint32(c)+64)=d
a8=0
*_i32(a,uint32(c)+204)=a8
*_i32(a,uint32(c)+48)=h
Fn9927(m,2,5,a8,8633557,c+48)
a=m.M
cx=m.ExcPending
if cx!=0{goto c
}
an=c+204
cy=m.G0
H=cy-16
m.G0=H
a9=1
ao=base.I32_wrap_i64(base.I64_extend_i32_u(a9)*base.I64_extend_i32_u(int32(108)))
w=Fn38022(m,ao)
a=m.M
if w==0{goto g
}
cz=int32(*_u8(a,uint32(w-4)))
if cz&3==0{goto g
}
if ao==0{goto g
}
base.MemoryFill(m,w,int32(0),ao)
g:ba=0
*_i32(a,uint32(an))=ba
bb=32
bc=Fn37989(m,h,bb)
a=m.M
cA=int32(*_u8(a,uint32(bc)))
if cA==bb{goto P
}
X=ba
Q:if X==0{goto R
}
ar=1
as=X-h
bd=as+ar
b5=base.I64_extend_i32_u(ar)*base.I64_extend_i32_u(bd)
be=base.I32_wrap_i64(b5)
if uint32(ar|bd)<65536{Y=be
goto S
}
if base.I32_wrap_i64(int64(uint64(b5)>>32))!=0{goto T
}
bf=be
U:Y=bf
S:I=Fn38022(m,Y)
a=m.M
if I==0{goto h
}
cD=int32(*_u8(a,uint32(I-4)))
if cD&3==0{goto h
}
if Y==0{goto h
}
base.MemoryFill(m,I,int32(0),Y)
h: *_i32(a,uint32(an))=I
if as!=0{goto V
}
W:f=X
k:at=1
cE=int32(*_u8(a,uint32(f)+1))
if cE!=45{g=at
goto b
}
j=int32(*_u8(a,uint32(f)+2))
if j!=45{goto X
}
Y:cF=int32(*_u8(a,uint32(f)+3))
if cF!=32{g=at
goto b
}
bg=f+4
cG=int32(*_u8(a,uint32(f)+4))
if cG!=34{goto l
}
if j==45{goto l
}
Z=bg
Z:cH=int32(*_u8(a,uint32(Z)))
bh=cH
au=Z+1
av=Z+(-5-f)
aa:if bh&255==0{goto i
}
bi=1
x=av+bi
J=au+bi
aw=int32(*_u8(a,uint32(au)))
if aw==34{goto ab
}
if aw!=92{bh=aw
au=J
av=x
goto aa
}
Z=J
goto Z
C:F= *_i32(a,uint32(e))
ci=int32(*_u8(a,uint32(F+V-1)))
if ci==0{goto I
}
goto D
c:return
E:ck= *_i32(a,uint32(e)+4)
aY=ck+t
if 65535<aY{goto e
}
cl= *_i32(a,uint32(e))
W=Fn38025(m,cl,aY+1)
a=m.M
if W==0{goto e
}
*_i32(a,uint32(e))=W
aZ= *_i32(a,uint32(e)+4)
if t!=0{goto ac
}
ad:a0=t+aZ
*_i32(a,uint32(e)+4)=a0
cm=0
*_u8(a,uint32(W+a0))=uint8(cm)
goto d
ac:base.MemoryCopy(m,W+aZ,c- -64,t)
goto ad
F:cq= *(*int32)(unsafe.Add(a,_consts[65]))
cr=Fn14042(m,cq)
a=m.M
goto G
J:base.MemoryCopy(m,h,F,G)
goto K
L:aj=Fn38022(m,ai)
a=m.M
ak=ai-1
if ak!=0{goto ae
}
af:ct=0
*_u8(a,uint32(aj+ak))=uint8(ct)
a3=aj
goto M
ae:base.MemoryCopy(m,aj,a1+1,ak)
goto af
b: *_i32(a,uint32(c+200))=w
m.G0=H+16
aA= *_i32(a,uint32(c)+204)
if aA!=0{goto ag
}
ah:cZ= *_i32(a,uint32(c)+200)
bu= *_i32(a,uint32(cZ)+32)
if bu==0{goto ai
}
bv= *_i32(a,uint32(bu)+8)
c0=Fn37997(m,bv)
a=m.M
aD=c0+1
L=Fn38022(m,aD)
a=m.M
if L==0{goto m
}
if aD==0{goto m
}
base.MemoryCopy(m,L,bv,aD)
m:c1=Fn37997(m,L)
a=m.M
bw=0
B=Fn38022(m,20)
a=m.M
*_i32(a,uint32(B)+4)=14
*_i32(a,uint32(B))=9020201
c2=Fn9952(m,L,c1)
a=m.M
*_i32(a,uint32(B)+16)=bw
*_i32(a,uint32(B)+12)=bw
*_i32(a,uint32(B)+8)=c2
Fn38023(m,L)
a=m.M
aE=d+8
aj:bx= *_i32(a,uint32(aE))
if bx!=0{aE=bx+12
goto aj
}
*_i32(a,uint32(aE))=B
if g==0{goto ak
}
i=g
al:l=Fn38022(m,24)
a=m.M
b6=0
*_i64(a,uint32(l)+4)=b6
*_i32(a,uint32(l))=8649546
*_i64(a,uint32(l)+12)=b6
*_i32(a,uint32(l)+20)=0
*_i32(a,uint32(c))=i
aF=Fn9949(m,8442666,c)
a=m.M
c3=m.ExcPending
if c3!=0{goto c
}
c4=Fn37997(m,aF)
a=m.M
by=0
C=Fn38022(m,20)
a=m.M
*_i32(a,uint32(C)+4)=4
*_i32(a,uint32(C))=8984818
c5=Fn9952(m,aF,c4)
a=m.M
*_i32(a,uint32(C)+16)=by
*_i32(a,uint32(C)+12)=by
*_i32(a,uint32(C)+8)=c5
Fn38023(m,aF)
a=m.M
aG=l+8
am:bz= *_i32(a,uint32(aG))
if bz!=0{aG=bz+12
goto am
}
*_i32(a,uint32(aG))=C
aH=d+12
an:bA= *_i32(a,uint32(aH))
if bA!=0{aH=bA+16
goto an
}
*_i32(a,uint32(aH))=l
n=Fn38022(m,24)
a=m.M
b7=0
*_i64(a,uint32(n)+4)=b7
*_i32(a,uint32(n))=8965495
*_i64(a,uint32(n)+12)=b7
*_i32(a,uint32(n)+20)=0
if i<=799{goto ao
}
switch i-998{case 0:goto ap
case 1:goto aq
default:}
if i==800{goto ar
}
if i==900{goto as
}
n:b=0
a:c6=Fn37997(m,b)
a=m.M
aI=c6+1
N=Fn38022(m,aI)
a=m.M
if N==0{goto o
}
if aI==0{goto o
}
base.MemoryCopy(m,N,b,aI)
o:c7=Fn37997(m,N)
a=m.M
O=Fn38022(m,16)
a=m.M
*_i64(a,uint32(O)+4)=1
ab= *_i32(a,uint32(n)+4)
if ab!=0{goto at
}
au: *_i32(a,uint32(O)+12)=c7
*_i32(a,uint32(O))=N
*_i32(a,uint32(n)+4)=O
c9=Fn38006(m,N,9357596)
a=m.M
if c9!=0{goto av
}
aw:aJ=l+12
ax:bC= *_i32(a,uint32(aJ))
if bC!=0{aJ=bC+16
goto ax
}
*_i32(a,uint32(aJ))=n
ae=0
p:dy= *_i32(a,uint32(c)+204)
Fn38023(m,dy)
a=m.M
bV= *_i32(a,uint32(c)+200)
aX=0
ay:T= *_i32(a,uint32(aX+bV))
if T!=0{goto az
}
aA:bY=aX+4
if bY!=108{aX=bY
goto ay
}
Fn38023(m,bV)
a=m.M
if ae!=1{goto aB
}
aC:dB=m.G0
dC=m.G4
if dB-dC<65536{goto aD
}
dD=m.G0
m.G0=dD-32
bZ= *_i32(a,uint32(d)+16)
if bZ!=0{goto aE
}
aF:b0= *_i32(a,uint32(d)+12)
if b0!=0{goto aG
}
aH:b1= *_i32(a,uint32(d)+8)
if b1!=0{goto aI
}
aJ:dE= *_i32(a,uint32(d)+20)
if dE!=0{goto aK
}
aL:af= *_i32(a,uint32(d)+4)
if af!=0{goto aM
}
aN:Fn38023(m,d)
a=m.M
dH=m.G0
m.G0=dH+32
Fn38023(m,h)
a=m.M
if ae==0{goto A
}
goto H
i:g=0
goto b
P:X=bc
goto Q
R:cB=int32(*_u8(a,uint32(h)))
if cB==0{g=a9
goto b
}
cC=Fn37997(m,h)
a=m.M
ap=cC+1
aq=Fn38022(m,ap)
a=m.M
if aq==0{goto q
}
if ap==0{goto q
}
base.MemoryCopy(m,aq,h,ap)
q: *_i32(a,uint32(an))=aq
goto i
T:bf= -1
goto U
V:base.MemoryCopy(m,I,h,as)
goto W
aO:g=0
goto b
X:if uint32((j-123)&255)<230{g=at
goto b
}
goto Y
ab:bq=2
ay=w+j<<(uint(bq)%32)-388
cN= *_i32(a,uint32(ay))
if cN!=0{g=bq
goto b
}
*_i32(a,uint32(H)+12)=x
cO=0
k=Fn38022(m,20)
a=m.M
*_u8(a,uint32(k)+16)=uint8(cO)
*_i32(a,uint32(k)+12)=1
br=av+2
*_i32(a,uint32(k)+4)=br
*_i32(a,uint32(k))=x
az=Fn38022(m,br)
a=m.M
*_i32(a,uint32(k)+8)=az
if x!=0{goto aP
}
aQ:cP=0
*_u8(a,uint32(x+az))=uint8(cP)
*_i32(a,uint32(ay))=k
cQ= *_i32(a,uint32(k)+8)
Fn9958(m,cQ,H+12)
a=m.M
cR=m.ExcPending
if cR!=0{goto c
}
cS= *_i32(a,uint32(ay))
cT= *_i32(a,uint32(H)+12)
*_i32(a,uint32(cS))=cT
cU=int32(*_u8(a,uint32(J-1)))
if cU==0{goto i
}
cV=int32(*_u8(a,uint32(J)))
if cV!=0{f=J
goto k
}
goto aO
l:bj=0
aa=bj
aR:bk=f+aa
cI=int32(*_u8(a,uint32(bk+4)))
if cI==0{g=bj
goto b
}
y=aa+1
bl=int32(*_u8(a,uint32(bk+5)))
if bl!=0{goto aS
}
aT:if j==45{goto aU
}
bm=j-97
aV:bn=w+bm<<2
cJ= *_i32(a,uint32(bn))
if cJ!=0{g=2
goto b
}
cK=0
z=Fn38022(m,20)
a=m.M
*_u8(a,uint32(z)+16)=uint8(cK)
*_i32(a,uint32(z)+12)=1
bo=aa+2
*_i32(a,uint32(z)+4)=bo
*_i32(a,uint32(z))=y
ax=Fn38022(m,bo)
a=m.M
*_i32(a,uint32(z)+8)=ax
if y!=0{goto aW
}
aX:cL=0
*_u8(a,uint32(y+ax))=uint8(cL)
*_i32(a,uint32(bn))=z
bp=f+y+4
cM=int32(*_u8(a,uint32(bp)))
if cM!=0{f=bp
goto k
}
g=0
goto b
aS:if base.B2i32(bl==32)&base.B2i32(j!=45)==0{aa=y
goto aR
}
goto aT
aU:bm=26
goto aV
aW:base.MemoryCopy(m,ax,bg,y)
goto aX
aP:base.MemoryCopy(m,az,f+5,x)
goto aQ
ag:cW=Fn37997(m,aA)
a=m.M
aB=cW+1
K=Fn38022(m,aB)
a=m.M
if K==0{goto r
}
if aB==0{goto r
}
base.MemoryCopy(m,K,aA,aB)
r:cX=Fn37997(m,K)
a=m.M
bs=0
A=Fn38022(m,20)
a=m.M
*_i32(a,uint32(A)+4)=7
*_i32(a,uint32(A))=9008392
cY=Fn9952(m,K,cX)
a=m.M
*_i32(a,uint32(A)+16)=bs
*_i32(a,uint32(A)+12)=bs
*_i32(a,uint32(A)+8)=cY
Fn38023(m,K)
a=m.M
aC=d+8
aY:bt= *_i32(a,uint32(aC))
if bt!=0{aC=bt+12
goto aY
}
*_i32(a,uint32(aC))=A
goto ah
ak:bD= *(*int32)(unsafe.Add(a,_consts[66]))
if bD!=0{goto aZ
}
a0:p=Fn38022(m,24)
a=m.M
b8=0
*_i64(a,uint32(p)+4)=b8
*_i32(a,uint32(p))=8649546
*_i64(a,uint32(p)+12)=b8
*_i32(a,uint32(p)+20)=0
bF=4
*_i32(a,uint32(c)+16)=bF
aL=Fn9949(m,8442666,c+16)
a=m.M
dc=m.ExcPending
if dc!=0{goto c
}
dd=Fn37997(m,aL)
a=m.M
bG=0
D=Fn38022(m,20)
a=m.M
*_i32(a,uint32(D)+4)=bF
*_i32(a,uint32(D))=8984818
de=Fn9952(m,aL,dd)
a=m.M
*_i32(a,uint32(D)+16)=bG
*_i32(a,uint32(D)+12)=bG
*_i32(a,uint32(D)+8)=de
Fn38023(m,aL)
a=m.M
aM=p+8
a1:bH= *_i32(a,uint32(aM))
if bH!=0{aM=bH+12
goto a1
}
*_i32(a,uint32(aM))=D
q=Fn38022(m,24)
a=m.M
b9=0
*_i64(a,uint32(q)+4)=b9
*_i32(a,uint32(q))=8965495
*_i64(a,uint32(q)+12)=b9
*_i32(a,uint32(q)+20)=0
bI=9007907
df=Fn37997(m,bI)
a=m.M
aN=df+1
P=Fn38022(m,aN)
a=m.M
if P==0{goto s
}
if aN==0{goto s
}
base.MemoryCopy(m,P,bI,aN)
s:dg=Fn37997(m,P)
a=m.M
Q=Fn38022(m,16)
a=m.M
*_i64(a,uint32(Q)+4)=1
ac= *_i32(a,uint32(q)+4)
if ac!=0{goto a2
}
a3: *_i32(a,uint32(Q)+12)=dg
*_i32(a,uint32(Q))=P
*_i32(a,uint32(q)+4)=Q
di=Fn38006(m,P,9357596)
a=m.M
if di!=0{goto a4
}
a5:aO=p+12
a6:bK= *_i32(a,uint32(aO))
if bK!=0{aO=bK+16
goto a6
}
*_i32(a,uint32(aO))=q
aP=d+12
a7:bL= *_i32(a,uint32(aP))
if bL!=0{aP=bL+16
goto a7
}
*_i32(a,uint32(aP))=p
a8:ae= -1
goto p
ai:i=3
goto al
aq:b=8646069
goto a
ap:b=8667886
goto a
as:b=9031527
goto a
ar:b=9033889
goto a
a9:b=9017816
goto a
ba:b=9018704
goto a
bb:b=8392802
goto a
bc:b=8738557
goto a
bd:b=8984604
goto a
be:b=8479525
goto a
bf:b=8891718
goto a
bg:b=8928292
goto a
bh:b=8928319
goto a
bi:b=9029837
goto a
bj:b=8510267
goto a
bk:b=9058690
goto a
bl:b=8945222
goto a
bm:b=8953674
goto a
bn:b=9007907
goto a
bo:b=8561648
goto a
bp:b=9007813
goto a
ao:switch i-200{case 0:goto bj
case 1:goto bi
case 2:goto bh
case 3:goto bg
case 4:goto bf
case 5:goto be
case 6:goto bd
case 7:goto bc
case 8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99:goto n
case 100:goto bb
case 101:goto ba
case 102:goto a9
default:}
switch i-1{case 0:b=9007844
goto a
case 1:goto bp
case 2:goto bo
case 3:goto bn
case 4:goto bm
default:}
switch i-100{case 0:goto bl
case 1:goto bk
default:goto n
}
at:c8= *_i32(a,uint32(ab)+4)
if c8==0{goto t
}
bB= *_i32(a,uint32(ab))
if bB==0{goto t
}
Fn38023(m,bB)
a=m.M
t:Fn38023(m,ab)
a=m.M
goto au
av: *_i32(a,uint32(O)+8)=1
goto aw
bq:dj= *_i32(a,uint32(o))
if dj!=0{goto br
}
bs: *(*int32)(unsafe.Add(a,_consts[67]))=aK
bM= *(*int32)(unsafe.Add(a,_consts[68]))
if bM!=0{goto bt
}
bu:bN= *_i32(a,uint32(c)+200)
dk= *_i32(a,uint32(bN)+32)
bO= *_i32(a,uint32(dk)+8)
dl=Fn37997(m,bO)
a=m.M
aQ=dl+1
aR=Fn38022(m,aQ)
a=m.M
if aR==0{goto u
}
if aQ==0{goto u
}
base.MemoryCopy(m,aR,bO,aQ)
u: *(*int32)(unsafe.Add(a,_consts[68]))=aR
dm= *(*int32)(unsafe.Add(a,_consts[64]))
if dm==2{goto bv
}
bw:do= *_i32(a,uint32(o-4))
m.T0[do].(func(*base.Module,int32,int32,int32))(m,c- -64,l0,bN)
a=m.M
dp=m.ExcPending
if dp!=0{goto c
}
dq= *_i32(a,uint32(o))
ae=dq
goto p
aZ:da= *_i32(a,uint32(c)+204)
o=27827480
aK=bD
bx:db=Fn37990(m,aK,da)
a=m.M
if db==0{goto bq
}
bE= *_i32(a,uint32(o+8))
if bE!=0{o=o+16
aK=bE
goto bx
}
goto a0
a2:dh= *_i32(a,uint32(ac)+4)
if dh==0{goto v
}
bJ= *_i32(a,uint32(ac))
if bJ==0{goto v
}
Fn38023(m,bJ)
a=m.M
v:Fn38023(m,ac)
a=m.M
goto a3
a4: *_i32(a,uint32(Q)+8)=1
goto a5
br: *(*int64)(unsafe.Add(a,_consts[64]))=4
goto bs
bt:Fn38023(m,bM)
a=m.M
goto bu
by:r=Fn38022(m,24)
a=m.M
ca=0
*_i64(a,uint32(r)+4)=ca
*_i32(a,uint32(r))=8649546
*_i64(a,uint32(r)+12)=ca
*_i32(a,uint32(r)+20)=0
*_i32(a,uint32(c)+32)=5
aS=Fn9949(m,8442666,c+32)
a=m.M
dr=m.ExcPending
if dr!=0{goto c
}
ds=Fn37997(m,aS)
a=m.M
bP=0
E=Fn38022(m,20)
a=m.M
*_i32(a,uint32(E)+4)=4
*_i32(a,uint32(E))=8984818
dt=Fn9952(m,aS,ds)
a=m.M
*_i32(a,uint32(E)+16)=bP
*_i32(a,uint32(E)+12)=bP
*_i32(a,uint32(E)+8)=dt
Fn38023(m,aS)
a=m.M
aT=r+8
bz:bQ= *_i32(a,uint32(aT))
if bQ!=0{aT=bQ+12
goto bz
}
*_i32(a,uint32(aT))=E
s=Fn38022(m,24)
a=m.M
cb=0
*_i64(a,uint32(s)+4)=cb
*_i32(a,uint32(s))=8965495
*_i64(a,uint32(s)+12)=cb
*_i32(a,uint32(s)+20)=0
bR=8953674
du=Fn37997(m,bR)
a=m.M
aU=du+1
R=Fn38022(m,aU)
a=m.M
if R==0{goto w
}
if aU==0{goto w
}
base.MemoryCopy(m,R,bR,aU)
w:dv=Fn37997(m,R)
a=m.M
S=Fn38022(m,16)
a=m.M
*_i64(a,uint32(S)+4)=1
ad= *_i32(a,uint32(s)+4)
if ad!=0{goto bA
}
bB: *_i32(a,uint32(S)+12)=dv
*_i32(a,uint32(S))=R
*_i32(a,uint32(s)+4)=S
dx=Fn38006(m,R,9357596)
a=m.M
if dx!=0{goto bC
}
bD:aV=r+12
bE:bT= *_i32(a,uint32(aV))
if bT!=0{aV=bT+16
goto bE
}
*_i32(a,uint32(aV))=s
aW=d+12
bF:bU= *_i32(a,uint32(aW))
if bU!=0{aW=bU+16
goto bF
}
*_i32(a,uint32(aW))=r
goto a8
bv:dn=int32(*_u8(a,uint32(o+4)))
if dn&2==0{goto by
}
goto bw
bA:dw= *_i32(a,uint32(ad)+4)
if dw==0{goto x
}
bS= *_i32(a,uint32(ad))
if bS==0{goto x
}
Fn38023(m,bS)
a=m.M
x:Fn38023(m,ad)
a=m.M
goto bB
bC: *_i32(a,uint32(S)+8)=1
goto bD
az:dz= *_i32(a,uint32(T)+12)
bW=dz-1
*_i32(a,uint32(T)+12)=bW
if bW==0{goto bG
}
bH:goto aA
bG:bX= *_i32(a,uint32(T)+8)
if bX!=0{goto bI
}
bJ:Fn38023(m,T)
a=m.M
goto bH
bI:Fn38023(m,bX)
a=m.M
goto bJ
aB:Fn10068(m,l0,d)
a=m.M
dA=m.ExcPending
if dA!=0{goto c
}
goto aC
aD:base.Wasm_trap_unreachable()
for{}
aE:Fn9997(m,bZ)
a=m.M
goto aF
aG:Fn9997(m,b0)
a=m.M
goto aH
aI:Fn9998(m,b1)
a=m.M
goto aJ
aK:dF= *_i32(a,uint32(d))
Fn38023(m,dF)
a=m.M
goto aL
aM:dG= *_i32(a,uint32(af)+4)
if dG==0{goto y
}
b2= *_i32(a,uint32(af))
if b2==0{goto y
}
Fn38023(m,b2)
a=m.M
y:Fn38023(m,af)
a=m.M
goto aN
}
func Fn10098(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var B,gY,h,i,cY,gZ,at,ac,aZ,cZ,c0,c1,g0,c2,c3,c4 int32
var c5,c6,a0,c7,c8,c9,da,g1,db,a1,dc,a2,dd,g2,au,ad int32
var a3,de,df,dg,g3,dh,di,dj,dk,dl,a4,dm,dn,do,dp,g4 int32
var dq,a5,dr,u,g5,v,ds,dt,g6,g7,du,ae,dv,av,g8,aw int32
var dw,g9,a6,ha,hb,hc,hd,he,a7,dx,a8,dy,hf,dz,C,dA int32
var hg,hh,ax,dB,hi,dC,hj,dD,af,hk,p,dE,dF,a9,hl,hm int32
var hn,ho,dG,dH,dI,hp,hq,dJ,hr,ag,q,dK,dL,ba,hs,ht int32
var bb,hu,dM,ay,hv,hw,hx,dN,c,hy,bc,bd,dO,hz,hA,dP int32
var az,hB,dQ,dR,be,bf,hC,hD,dS,hE,hF,dT,D,bg,bh,hG int32
var hH,dU,aA,hI,dV,dW,bi,bj,hJ,hK,hL,hM,dX,E,hN,bk int32
var dY,bl,dZ,hO,d0,d1,d2,hP,hQ,d3,hR,hS,d4,hT,ah,r int32
var d5,d6,bm,hU,d7,hV,hW,bn,hX,d8,aB,hY,hZ,h0,d9,d int32
var h1,bo,bp,ea,h2,h3,eb,aC,h4,ec,ed,bq,br,h5,h6,ee int32
var h7,h8,ef,F,bs,bt,h9,ia,eg,aD,ib,eh,ei,bu,bv,ic int32
var id,ie,ig,ej,G,ih,bw,ek,bx,el,ii,em,en,ij,ik,eo int32
var il,ai,s,ep,eq,by,im,in,bz,io,er,aE,ip,iq,ir,es int32
var e,is,bA,bB,et,it,iu,eu,aF,iv,ev,ew,bC,bD,iw,ix int32
var ex,iy,iz,ey,H,bE,bF,iA,iB,ez,aG,iC,eA,eB,bG,bH int32
var iD,iE,iF,iG,eC,I,iH,bI,eD,bJ,eE,iI,eF,eG,aj,aH int32
var bK,eH,iJ,iK,k,bL,ak,aI,bM,eI,iL,iM,al,eJ,bN,eK int32
var iN,eL,iO,iP,iQ,iR,eM,iS,eN,bO,eO,eP,iT,iU,eQ,iV int32
var iW,iX,eR,eS,iY,eT,am,iZ,i0,i1,i2,i3,eU,eV,eW,bP int32
var i4,eX,eY,i5,i6,i7,bQ,i8,eZ,bR,aJ,i9,ja,jb,e0,jc int32
var jd,je,e1,bS,jf,jg,jh,ji,jj,l,jk,jl,jm,jn,jo,n int32
var o,bT,J,jp,bU,e2,e3,K,jq,bV,e4,e5,L,jr,bW,e6 int32
var js,e7,jt,bX,an,ju,e8,N,jv,bY,e9,O,fa,jw,bZ,jx int32
var jy,fb,jz,fc,fd,jA,jB,aK,aL,fe,jC,ao,jD,jE,ff,jF int32
var y,jG,jH,jI,jJ,jK,b0,jL,jM,fg,jN,jO,jP,jQ,b,jR int32
var b1,b2,fh,jS,jT,fi,aM,jU,fj,fk,b3,b4,jV,jW,fl,jX int32
var jY,fm,P,b5,b6,jZ,j0,fn,aN,j1,fo,fp,b7,b8,j2,j3 int32
var j4,j5,j6,b9,ca,fq,j7,j8,fr,aO,j9,fs,ft,cb,cc,ka int32
var kb,fu,kc,kd,Q,ke,cd,ce,kf,kg,fv,aP,kh,fw,fx,cf int32
var cg,ki,kj,kk,kl,ch,km,kn,fy,ko,kp,kq,kr,fz,fA,w int32
var ks,fB,fC,kt,fD,aQ,ku,kv,kw,fE,f,kx,ci,cj,fF,ky int32
var kz,fG,aR,kA,fH,fI,ck,cl,kB,kC,fJ,kD,kE,fK,R,cm int32
var cn,kF,kG,fL,aS,kH,fM,fN,co,cp,kI,kJ,kK,kL,fO,S int32
var kM,cq,fP,fQ,aT,kN,kO,kP,fR,g,kQ,cr,cs,fS,kR,kS int32
var fT,aU,kT,fU,fV,ct,cu,kU,kV,fW,kW,kX,fX,T,cv,cw int32
var kY,kZ,fY,aV,k0,fZ,f0,cx,cy,k1,k2,k3,k4,f1,k5,f2 int32
var U,k6,cz,f3,f4,f5,ap,k7,x,f6,f7,cA,k8,t,f8,f9 int32
var k9,ga,la,cB,j,lb,lc,gb,ld,le,lf,aW,lg,gc,cC,cD int32
var gd,lh,ge,gf,li,gg,cE,gh,lj,lk,ll,lm,ln,lo,gi,lp int32
var aX,lq,gj,cF,cG,gk,lr,gl,gm,ls,gn,cH,gp,lt,lu,lv int32
var lw,lx,ly,lz,gq,gr,gs,V,lA,cI,gt,cJ,cK,gu,aq,gv int32
var gw,gx,gy,gz,gA,W,lB,cL,gB,cM,lC,lD,gC,X,lE,cN int32
var gD,cO,gE,gF,cP,lF,lG,lH,gG,Y,lI,cQ,gH,z,A,lJ int32
var lK,gI,lL,gJ,Z,lM,cR,gK,lN,lO,gL,lP,gM,aa,lQ,cS int32
var gN,cT,lR,lS,gO,ab,lT,cU,gP,gQ,lU,cV,ar,lV,as,aY int32
var lW,gR,lX,cW,gS,lY,cX,gT int32
var gU,gV,gW,gX int64
_,_,_,_=hc,hm,iX,jg
B=0
gY=m.G0
h=gY-96
m.G0=h
i= *_i32(a,uint32(l1)+8)
cY= *_i32(a,uint32(l2)+8)
if cY!=0{goto ab
}
a2=B
ac:dd= *_i32(a,uint32(l2)+12)
if dd!=0{goto ad
}
u=B
ae:g5= *_i32(a,uint32(i)+28)
*_i32(a,uint32(g5))=0
v= *_i32(a,uint32(l0))
switch a2-1{case 0:goto af
case 1:goto ag
default:}
if u!=0{goto g
}
hp= *(*int32)(unsafe.Add(a,_consts[69]))
if hp==0{goto g
}
hq= *(*int32)(unsafe.Add(a,_consts[70]))
if hq==0{goto g
}
dJ=9290206
hr=0
ag=Fn37997(m,dJ)
a=m.M
q=Fn38022(m,20)
a=m.M
*_u8(a,uint32(q)+16)=uint8(hr)
dK=1
*_i32(a,uint32(q)+12)=dK
dL=ag+dK
*_i32(a,uint32(q)+4)=dL
*_i32(a,uint32(q))=ag
ba=Fn38022(m,dL)
a=m.M
*_i32(a,uint32(q)+8)=ba
if ag!=0{goto ah
}
ai:hs=0
*_u8(a,uint32(ag+ba))=uint8(hs)
ht= *(*int32)(unsafe.Add(a,_consts[70]))
bb=Fn9983(m,q,ht,0,i)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
dM= *_i32(a,uint32(bb)+8)
if dM!=0{goto aj
}
ak:c=0
al:if c!=0{goto am
}
dX=0
E=Fn38022(m,20)
a=m.M
*_i32(a,uint32(E)+4)=5
*_i32(a,uint32(E))=8516106
hN=Fn9952(m,8800891,29)
a=m.M
*_i32(a,uint32(E)+16)=dX
*_i32(a,uint32(E)+12)=dX
*_i32(a,uint32(E)+8)=hN
bk=bb+8
an:dY= *_i32(a,uint32(bk))
if dY!=0{bk=dY+12
goto an
}
*_i32(a,uint32(bk))=E
ao:bl=v+12
ap:dZ= *_i32(a,uint32(bl))
if dZ!=0{bl=dZ+16
goto ap
}
*_i32(a,uint32(bl))=bb
hO= *_i32(a,uint32(q)+12)
d0=hO-1
*_i32(a,uint32(q)+12)=d0
if d0==0{goto aq
}
b: *_i32(a,uint32(h))=a2
cP=Fn9949(m,9106399,h)
a=m.M
lF=m.ExcPending
if lF!=0{goto a
}
lG= *_i32(a,uint32(l0))
lH=Fn37997(m,cP)
a=m.M
gG=0
Y=Fn38022(m,20)
a=m.M
*_i32(a,uint32(Y)+4)=7
*_i32(a,uint32(Y))=8450068
lI=Fn9952(m,cP,lH)
a=m.M
*_i32(a,uint32(Y)+16)=gG
*_i32(a,uint32(Y)+12)=gG
*_i32(a,uint32(Y)+8)=lI
Fn38023(m,cP)
a=m.M
cQ=lG+8
ar:gH= *_i32(a,uint32(cQ))
if gH!=0{cQ=gH+12
goto ar
}
*_i32(a,uint32(cQ))=Y
as:m.G0=h+96
return
ab:gZ= *_i32(a,uint32(cY)+8)
at=gZ
A:ac=at+1
aZ=int32(*_i8(a,uint32(at)))
cZ=aZ&255
if cZ==32{at=ac
goto A
}
if 4294967290<uint32(aZ-14){at=ac
goto A
}
c0=1
switch cZ-43{case 0:c1=c0
goto B
default:case 2:goto at
}
c2=ac-1
c3=aZ
c4=c0
au:c5=0
c6=c3-48
if uint32(c6)<=9{goto av
}
a1=c5
aw:if c4!=0{goto ax
}
dc=a1
ay:a2=dc
goto ac
B:g0=int32(*_i8(a,uint32(ac)))
c2=ac
c3=g0
c4=c1
goto au
at:c1=0
goto B
av:a0=c2+1
c7=c6
c8=c5
az:c9=10
da=c8*c9-c7
g1=int32(*_i8(a,uint32(a0)))
db=g1-48
if uint32(db)<uint32(c9){a0=a0+1
c7=db
c8=da
goto az
}
a1=da
goto aw
ax:dc=0-a1
goto ay
ad:g2= *_i32(a,uint32(dd)+8)
au=g2
C:ad=au+1
a3=int32(*_i8(a,uint32(au)))
de=a3&255
if de==32{au=ad
goto C
}
if 4294967290<uint32(a3-14){au=ad
goto C
}
df=1
switch de-43{case 0:dg=df
goto D
default:case 2:goto aA
}
dh=ad-1
di=a3
dj=df
aB:dk=0
dl=di-48
if uint32(dl)<=9{goto aC
}
a5=dk
aD:if dj!=0{goto aE
}
dr=a5
aF:u=dr
goto ae
D:g3=int32(*_i8(a,uint32(ad)))
dh=ad
di=g3
dj=dg
goto aB
aA:dg=0
goto D
aC:a4=dh+1
dm=dl
dn=dk
aG:do=10
dp=dn*do-dm
g4=int32(*_i8(a,uint32(a4)))
dq=g4-48
if uint32(dq)<uint32(do){a4=a4+1
dm=dq
dn=dp
goto aG
}
a5=dp
goto aD
aE:dr=0-a5
goto aF
aH:z=Fn38022(m,24)
a=m.M
gW=0
*_i64(a,uint32(z)+4)=gW
*_i32(a,uint32(z))=8649546
*_i64(a,uint32(z)+12)=gW
*_i32(a,uint32(z)+20)=0
A=Fn38022(m,24)
a=m.M
gX=0
*_i64(a,uint32(A)+4)=gX
*_i32(a,uint32(A))=8965495
*_i64(a,uint32(A)+12)=gX
*_i32(a,uint32(A)+20)=0
lJ= *_i32(a,uint32(l0))
lK= *(*int32)(unsafe.Add(a,_consts[64]))
gI= *_i32(a,uint32(lK<<2)+uint32(_consts[71]))
lL=Fn37997(m,gI)
a=m.M
gJ=0
Z=Fn38022(m,20)
a=m.M
*_i32(a,uint32(Z)+4)=6
*_i32(a,uint32(Z))=8530283
lM=Fn9952(m,gI,lL)
a=m.M
*_i32(a,uint32(Z)+16)=gJ
*_i32(a,uint32(Z)+12)=gJ
*_i32(a,uint32(Z)+8)=lM
cR=lJ+8
aI:gK= *_i32(a,uint32(cR))
if gK!=0{cR=gK+12
goto aI
}
*_i32(a,uint32(cR))=Z
lN= *_i32(a,uint32(l0))
lO= *(*int32)(unsafe.Add(a,_consts[72]))
gL= *_i32(a,uint32(lO<<2)+uint32(_consts[73]))
lP=Fn37997(m,gL)
a=m.M
gM=0
aa=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aa)+4)=6
*_i32(a,uint32(aa))=8711517
lQ=Fn9952(m,gL,lP)
a=m.M
*_i32(a,uint32(aa)+16)=gM
*_i32(a,uint32(aa)+12)=gM
*_i32(a,uint32(aa)+8)=lQ
cS=lN+8
aJ:gN= *_i32(a,uint32(cS))
if gN!=0{cS=gN+12
goto aJ
}
*_i32(a,uint32(cS))=aa
*_i32(a,uint32(h)+16)=301
cT=Fn9949(m,8447544,h+16)
a=m.M
lR=m.ExcPending
if lR!=0{goto a
}
lS=Fn37997(m,cT)
a=m.M
gO=0
ab=Fn38022(m,20)
a=m.M
*_i32(a,uint32(ab)+4)=4
*_i32(a,uint32(ab))=8984818
lT=Fn9952(m,cT,lS)
a=m.M
*_i32(a,uint32(ab)+16)=gO
*_i32(a,uint32(ab)+12)=gO
*_i32(a,uint32(ab)+8)=lT
Fn38023(m,cT)
a=m.M
cU=z+8
aK:gP= *_i32(a,uint32(cU))
if gP!=0{cU=gP+12
goto aK
}
*_i32(a,uint32(cU))=ab
gQ=9018704
lU=Fn37997(m,gQ)
a=m.M
cV=lU+1
ar=Fn38022(m,cV)
a=m.M
if ar==0{goto E
}
if cV==0{goto E
}
base.MemoryCopy(m,ar,gQ,cV)
E:lV=Fn37997(m,ar)
a=m.M
as=Fn38022(m,16)
a=m.M
*_i64(a,uint32(as)+4)=1
aY= *_i32(a,uint32(A)+4)
if aY!=0{goto aL
}
aM: *_i32(a,uint32(as)+12)=lV
*_i32(a,uint32(as))=ar
*_i32(a,uint32(A)+4)=as
lX=Fn38006(m,ar,9357596)
a=m.M
if lX!=0{goto aN
}
aO:cW=z+12
aP:gS= *_i32(a,uint32(cW))
if gS!=0{cW=gS+16
goto aP
}
*_i32(a,uint32(cW))=A
lY= *_i32(a,uint32(l0))
cX=lY+12
aQ:gT= *_i32(a,uint32(cX))
if gT!=0{cX=gT+16
goto aQ
}
*_i32(a,uint32(cX))=z
goto as
ag:a8= *(*int32)(unsafe.Add(a,_consts[74]))
dy= *_i32(a,uint32(a8)+20)
if dy==0{goto b
}
hf= *_i32(a,uint32(a8)+16)
dz=dy
C=hf
dA=B
aR:hg=int32(*_u8(a,uint32(a8)+8))
if hg&4!=0{goto aS
}
hh= *_i32(a,uint32(C)+24)
ax=hh
dB=C+32
aT:hi=int32(*_u8(a,uint32(C)+8))
if hi==0{goto h
}
dC= *_i32(a,uint32(C))
hj= *_i32(a,uint32(dC)+12)
if hj&-256!=2147483392{goto h
}
dD=20
af= *_i32(a,uint32(ax)+16)
hk=0
p=Fn38022(m,dD)
a=m.M
*_u8(a,uint32(p)+16)=uint8(hk)
dE=1
*_i32(a,uint32(p)+12)=dE
dF=af+dE
*_i32(a,uint32(p)+4)=dF
*_i32(a,uint32(p))=af
a9=Fn38022(m,dF)
a=m.M
*_i32(a,uint32(p)+8)=a9
if af!=0{goto aU
}
aV:hl=0
*_u8(a,uint32(af+a9))=uint8(hl)
hm=Fn10100(m,v,p,dC,i)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
ho= *_i32(a,uint32(p)+12)
dG=ho-1
*_i32(a,uint32(p)+12)=dG
if dG==0{goto aW
}
h:dI=dz-1
if dI!=0{dz=dI
C=dB
dA=ax
goto aR
}
goto b
af: *(*int32)(unsafe.Add(a,_consts[75]))=28089216
ds=0
*(*int32)(unsafe.Add(a,_consts[76]))=ds
*(*int32)(unsafe.Add(a,_consts[77]))=ds
dt= *(*int32)(unsafe.Add(a,_consts[78]))
if dt!=0{goto aX
}
aY: *(*int32)(unsafe.Add(a,_consts[75]))=0
goto b
aX:g6= *(*int32)(unsafe.Add(a,_consts[79]))
g7= *(*int32)(unsafe.Add(a,_consts[80]))
du=dt
ae=g7
dv=B
av=g6
aZ:if av&4!=0{goto a0
}
g8= *_i32(a,uint32(ae)+24)
aw=g8
dw=ae+32
a1:g9=int32(*_u8(a,uint32(ae)+8))
if g9==0{a7=av
goto F
}
if aw==0{a7=av
goto F
}
a6=aw+20
ha=Fn37997(m,a6)
a=m.M
*_i32(a,uint32(h)+72)=ha
hb=Fn37997(m,a6)
a=m.M
*_i64(a,uint32(h)+84)=0
*_i32(a,uint32(h)+80)=a6
*_i32(a,uint32(h)+76)=hb+1
hc=Fn10099(m,v,h+72,i)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
he= *(*int32)(unsafe.Add(a,_consts[79]))
a7=he
F:dx=du-1
if dx!=0{du=dx
ae=dw
dv=aw
av=a7
goto aZ
}
goto aY
a0:aw=dv
dw=ae+16
goto a1
a:return
aS:ax=dA
dB=C+16
goto aT
aU:base.MemoryCopy(m,a9,ax+dD,af)
goto aV
aW:dH= *_i32(a,uint32(p)+8)
if dH!=0{goto a2
}
a3:Fn38023(m,p)
a=m.M
goto h
a2:Fn38023(m,dH)
a=m.M
goto a3
g:d2= *(*int32)(unsafe.Add(a,_consts[81]))
hP= *_i32(a,uint32(d2)+12)
hQ=int32(*_u8(a,uint32(hP)))
if hQ==1{goto i
}
d3= *_i32(a,uint32(d2))
hR=int32(*_u8(a,uint32(d3)+24))
if hR!=101{goto i
}
hS=int32(*_u8(a,uint32(d3)+25))
switch hS-2{case 0,2:goto a4
default:}
i:if u!=0{goto c
}
ij= *(*int32)(unsafe.Add(a,_consts[82]))
if ij==0{goto c
}
ik= *(*int32)(unsafe.Add(a,_consts[83]))
if ik==0{goto c
}
eo=9244371
il=0
ai=Fn37997(m,eo)
a=m.M
s=Fn38022(m,20)
a=m.M
*_u8(a,uint32(s)+16)=uint8(il)
ep=1
*_i32(a,uint32(s)+12)=ep
eq=ai+ep
*_i32(a,uint32(s)+4)=eq
*_i32(a,uint32(s))=ai
by=Fn38022(m,eq)
a=m.M
*_i32(a,uint32(s)+8)=by
if ai!=0{goto a5
}
a6:im=0
*_u8(a,uint32(ai+by))=uint8(im)
*_i32(a,uint32(h)+64)=776
in= *(*int32)(unsafe.Add(a,_consts[83]))
*_i32(a,uint32(h)+56)=in
bz=Fn9983(m,s,h+56,0,i)
a=m.M
io=m.ExcPending
if io!=0{goto a
}
er= *_i32(a,uint32(bz)+8)
if er!=0{goto a7
}
a8:e=0
a9:if e!=0{goto ba
}
eC=0
I=Fn38022(m,20)
a=m.M
*_i32(a,uint32(I)+4)=5
*_i32(a,uint32(I))=8516106
iH=Fn9952(m,8800874,16)
a=m.M
*_i32(a,uint32(I)+16)=eC
*_i32(a,uint32(I)+12)=eC
*_i32(a,uint32(I)+8)=iH
bI=bz+8
bb:eD= *_i32(a,uint32(bI))
if eD!=0{bI=eD+12
goto bb
}
*_i32(a,uint32(bI))=I
bc:bJ=v+12
bd:eE= *_i32(a,uint32(bJ))
if eE!=0{bJ=eE+16
goto bd
}
*_i32(a,uint32(bJ))=bz
iI= *_i32(a,uint32(s)+12)
eF=iI-1
*_i32(a,uint32(s)+12)=eF
if eF==0{goto be
}
c:aj=0
if u<aj{k=aj
goto d
}
aH= *(*int32)(unsafe.Add(a,_consts[84]))
if aH==0{k=aj
goto d
}
bK= *_i32(a,uint32(aH)+4)
if uint32(bK)<=uint32(u){k=aj
goto d
}
eH=bK+(u^ -1)
if uint32(bK)<=uint32(eH){k=aj
goto d
}
iJ= *_i32(a,uint32(aH)+12)
iK= *_i32(a,uint32(aH)+8)
k=iJ+iK*eH
d:if k==0{goto aH
}
bL=u-1
ak=0
if bL<ak{al=ak
goto e
}
aI= *(*int32)(unsafe.Add(a,_consts[84]))
if aI==0{al=ak
goto e
}
bM= *_i32(a,uint32(aI)+4)
if uint32(bM)<=uint32(bL){al=ak
goto e
}
eI=bM+(bL^ -1)
if uint32(bM)<=uint32(eI){al=ak
goto e
}
iL= *_i32(a,uint32(aI)+12)
iM= *_i32(a,uint32(aI)+8)
al=iL+iM*eI
e:if u<=0{goto bf
}
eJ=al+48
bg:bN= *_i32(a,uint32(eJ))
*(*int32)(unsafe.Add(a,_consts[76]))=bN
if bN!=0{goto bh
}
eK=0
bi: *(*int32)(unsafe.Add(a,_consts[77]))=eK
iN= *_i32(a,uint32(k)+44)
*(*int32)(unsafe.Add(a,_consts[75]))=iN
eL=0
iO= *_i32(a,uint32(k)+40)
if iO!=0{goto j
}
iP= *_i32(a,uint32(k)+148)
iQ= *_i32(a,uint32(iP)+80)
if iQ==0{goto j
}
iR=Fn9921(m,7680)
a=m.M
*_i32(a,uint32(k)+40)=iR
eM= *_i32(a,uint32(k)+148)
iS= *_i32(a,uint32(eM)+60)
if iS==0{goto j
}
eN=eM
bO=eL
eO=eL
bj:eP= *_i32(a,uint32(k)+40)
iT= *_i32(a,uint32(eP)+4)
iU= *_i32(a,uint32(eN)+80)
eQ= *_i32(a,uint32(iU+bO))
iV= *_i32(a,uint32(eQ)+16)
iW=Fn9952(m,eQ+20,iV)
a=m.M
iX=Fn9923(m,eP,iT,iW)
a=m.M
eR=eO+1
eS= *_i32(a,uint32(k)+148)
iY= *_i32(a,uint32(eS)+60)
if uint32(eR)<uint32(iY){eN=eS
bO=bO+4
eO=eR
goto bj
}
j:eT= *_i32(a,uint32(k)+40)
if eT!=0{goto bk
}
bl: *_i64(a,uint32(h)+48)=0
*_i32(a,uint32(h)+44)=8574157
*_i64(a,uint32(h)+36)=21474836484
jg=Fn10099(m,v,h+36,i)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
bm:ji= *_i32(a,uint32(k)+16)
if ji==2{goto bn
}
bo:gF=0
*(*int32)(unsafe.Add(a,_consts[76]))=gF
*(*int32)(unsafe.Add(a,_consts[77]))=gF
*(*int32)(unsafe.Add(a,_consts[75]))=0
goto b
ah:base.MemoryCopy(m,ba,dJ,ag)
goto ai
aj:ay=dM
bp:hv= *_i32(a,uint32(ay))
hw=Fn37990(m,hv,8516106)
a=m.M
if hw==0{goto bq
}
dN= *_i32(a,uint32(ay)+12)
if dN!=0{ay=dN
goto bp
}
goto ak
bq:hx= *_i32(a,uint32(ay)+8)
c=hx
goto al
am:hy=32
bc= *_i32(a,uint32(c)+4)
if bc==0{goto k
}
bd= *_i32(a,uint32(c))
if bd==0{goto k
}
dO=1
if uint32(bc-dO)<uint32(bd+dO){goto k
}
hz= *_i32(a,uint32(c)+8)
be=hz
bf=bd
G: *_u8(a,uint32(be+bf))=uint8(hy)
hC= *_i32(a,uint32(c)+8)
hD= *_i32(a,uint32(c))
dS=1
hE=0
*_u8(a,uint32(hC+hD+dS))=uint8(hE)
hF= *_i32(a,uint32(c))
*_i32(a,uint32(c))=hF+dS
dT=8800891
D=Fn37997(m,dT)
a=m.M
bg= *_i32(a,uint32(c)+4)
if bg==0{goto l
}
bh= *_i32(a,uint32(c))
if bh==0{goto l
}
if uint32(bg-1)<uint32(D+bh){goto l
}
hG= *_i32(a,uint32(c)+8)
bi=hG
bj=bh
H:if D!=0{goto br
}
bs:hJ= *_i32(a,uint32(c)+8)
hK= *_i32(a,uint32(c))
hL=0
*_u8(a,uint32(hJ+hK+D))=uint8(hL)
hM= *_i32(a,uint32(c))
*_i32(a,uint32(c))=hM+D
goto ao
k:hA= *_i32(a,uint32(c)+8)
dP=1025
az=Fn38025(m,hA,bc+dP)
a=m.M
*_i32(a,uint32(c)+8)=az
hB= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=hB+dP
dQ= *_i32(a,uint32(c))
if dQ!=0{be=az
bf=dQ
goto G
}
dR=0
*_u8(a,uint32(az))=uint8(dR)
be=az
bf=dR
goto G
l:hH= *_i32(a,uint32(c)+8)
dU=D+1024
aA=Fn38025(m,hH,bg+dU)
a=m.M
*_i32(a,uint32(c)+8)=aA
hI= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=hI+dU
dV= *_i32(a,uint32(c))
if dV!=0{bi=aA
bj=dV
goto H
}
dW=0
*_u8(a,uint32(aA))=uint8(dW)
bi=aA
bj=dW
goto H
br:base.MemoryCopy(m,bi+bj,dT,D)
goto bs
aq:d1= *_i32(a,uint32(q)+8)
if d1!=0{goto bt
}
bu:Fn38023(m,q)
a=m.M
goto b
bt:Fn38023(m,d1)
a=m.M
goto bu
a4:d4=9290284
hT=0
ah=Fn37997(m,d4)
a=m.M
r=Fn38022(m,20)
a=m.M
*_u8(a,uint32(r)+16)=uint8(hT)
d5=1
*_i32(a,uint32(r)+12)=d5
d6=ah+d5
*_i32(a,uint32(r)+4)=d6
*_i32(a,uint32(r))=ah
bm=Fn38022(m,d6)
a=m.M
*_i32(a,uint32(r)+8)=bm
if ah!=0{goto bv
}
bw:hU=0
*_u8(a,uint32(ah+bm))=uint8(hU)
d7= *(*int32)(unsafe.Add(a,_consts[81]))
hV= *_i32(a,uint32(d7))
hW= *_i32(a,uint32(hV)+4)
bn=Fn9983(m,r,d7+hW,0,i)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
d8= *_i32(a,uint32(bn)+8)
if d8!=0{goto bx
}
by:d=0
bz:if d!=0{goto bA
}
ej=0
G=Fn38022(m,20)
a=m.M
*_i32(a,uint32(G)+4)=5
*_i32(a,uint32(G))=8516106
ih=Fn9952(m,8800921,35)
a=m.M
*_i32(a,uint32(G)+16)=ej
*_i32(a,uint32(G)+12)=ej
*_i32(a,uint32(G)+8)=ih
bw=bn+8
bB:ek= *_i32(a,uint32(bw))
if ek!=0{bw=ek+12
goto bB
}
*_i32(a,uint32(bw))=G
bC:bx=v+12
bD:el= *_i32(a,uint32(bx))
if el!=0{bx=el+16
goto bD
}
*_i32(a,uint32(bx))=bn
ii= *_i32(a,uint32(r)+12)
em=ii-1
*_i32(a,uint32(r)+12)=em
if em==0{goto bE
}
bF:goto i
bv:base.MemoryCopy(m,bm,d4,ah)
goto bw
bx:aB=d8
bG:hY= *_i32(a,uint32(aB))
hZ=Fn37990(m,hY,8516106)
a=m.M
if hZ==0{goto bH
}
d9= *_i32(a,uint32(aB)+12)
if d9!=0{aB=d9
goto bG
}
goto by
bH:h0= *_i32(a,uint32(aB)+8)
d=h0
goto bz
bA:h1=32
bo= *_i32(a,uint32(d)+4)
if bo==0{goto m
}
bp= *_i32(a,uint32(d))
if bp==0{goto m
}
ea=1
if uint32(bo-ea)<uint32(bp+ea){goto m
}
h2= *_i32(a,uint32(d)+8)
bq=h2
br=bp
I: *_u8(a,uint32(bq+br))=uint8(h1)
h5= *_i32(a,uint32(d)+8)
h6= *_i32(a,uint32(d))
ee=1
h7=0
*_u8(a,uint32(h5+h6+ee))=uint8(h7)
h8= *_i32(a,uint32(d))
*_i32(a,uint32(d))=h8+ee
ef=8800921
F=Fn37997(m,ef)
a=m.M
bs= *_i32(a,uint32(d)+4)
if bs==0{goto n
}
bt= *_i32(a,uint32(d))
if bt==0{goto n
}
if uint32(bs-1)<uint32(F+bt){goto n
}
h9= *_i32(a,uint32(d)+8)
bu=h9
bv=bt
J:if F!=0{goto bI
}
bJ:ic= *_i32(a,uint32(d)+8)
id= *_i32(a,uint32(d))
ie=0
*_u8(a,uint32(ic+id+F))=uint8(ie)
ig= *_i32(a,uint32(d))
*_i32(a,uint32(d))=ig+F
goto bC
m:h3= *_i32(a,uint32(d)+8)
eb=1025
aC=Fn38025(m,h3,bo+eb)
a=m.M
*_i32(a,uint32(d)+8)=aC
h4= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=h4+eb
ec= *_i32(a,uint32(d))
if ec!=0{bq=aC
br=ec
goto I
}
ed=0
*_u8(a,uint32(aC))=uint8(ed)
bq=aC
br=ed
goto I
n:ia= *_i32(a,uint32(d)+8)
eg=F+1024
aD=Fn38025(m,ia,bs+eg)
a=m.M
*_i32(a,uint32(d)+8)=aD
ib= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=ib+eg
eh= *_i32(a,uint32(d))
if eh!=0{bu=aD
bv=eh
goto J
}
ei=0
*_u8(a,uint32(aD))=uint8(ei)
bu=aD
bv=ei
goto J
bI:base.MemoryCopy(m,bu+bv,ef,F)
goto bJ
bE:en= *_i32(a,uint32(r)+8)
if en!=0{goto bK
}
bL:Fn38023(m,r)
a=m.M
goto bF
bK:Fn38023(m,en)
a=m.M
goto bL
a5:base.MemoryCopy(m,by,eo,ai)
goto a6
a7:aE=er
bM:ip= *_i32(a,uint32(aE))
iq=Fn37990(m,ip,8516106)
a=m.M
if iq==0{goto bN
}
es= *_i32(a,uint32(aE)+12)
if es!=0{aE=es
goto bM
}
goto a8
bN:ir= *_i32(a,uint32(aE)+8)
e=ir
goto a9
ba:is=32
bA= *_i32(a,uint32(e)+4)
if bA==0{goto o
}
bB= *_i32(a,uint32(e))
if bB==0{goto o
}
et=1
if uint32(bA-et)<uint32(bB+et){goto o
}
it= *_i32(a,uint32(e)+8)
bC=it
bD=bB
K: *_u8(a,uint32(bC+bD))=uint8(is)
iw= *_i32(a,uint32(e)+8)
ix= *_i32(a,uint32(e))
ex=1
iy=0
*_u8(a,uint32(iw+ix+ex))=uint8(iy)
iz= *_i32(a,uint32(e))
*_i32(a,uint32(e))=iz+ex
ey=8800874
H=Fn37997(m,ey)
a=m.M
bE= *_i32(a,uint32(e)+4)
if bE==0{goto p
}
bF= *_i32(a,uint32(e))
if bF==0{goto p
}
if uint32(bE-1)<uint32(H+bF){goto p
}
iA= *_i32(a,uint32(e)+8)
bG=iA
bH=bF
L:if H!=0{goto bO
}
bP:iD= *_i32(a,uint32(e)+8)
iE= *_i32(a,uint32(e))
iF=0
*_u8(a,uint32(iD+iE+H))=uint8(iF)
iG= *_i32(a,uint32(e))
*_i32(a,uint32(e))=iG+H
goto bc
o:iu= *_i32(a,uint32(e)+8)
eu=1025
aF=Fn38025(m,iu,bA+eu)
a=m.M
*_i32(a,uint32(e)+8)=aF
iv= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=iv+eu
ev= *_i32(a,uint32(e))
if ev!=0{bC=aF
bD=ev
goto K
}
ew=0
*_u8(a,uint32(aF))=uint8(ew)
bC=aF
bD=ew
goto K
p:iB= *_i32(a,uint32(e)+8)
ez=H+1024
aG=Fn38025(m,iB,bE+ez)
a=m.M
*_i32(a,uint32(e)+8)=aG
iC= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=iC+ez
eA= *_i32(a,uint32(e))
if eA!=0{bG=aG
bH=eA
goto L
}
eB=0
*_u8(a,uint32(aG))=uint8(eB)
bG=aG
bH=eB
goto L
bO:base.MemoryCopy(m,bG+bH,ey,H)
goto bP
be:eG= *_i32(a,uint32(s)+8)
if eG!=0{goto bQ
}
bR:Fn38023(m,s)
a=m.M
goto c
bQ:Fn38023(m,eG)
a=m.M
goto bR
bf:eJ=28089392
goto bg
bh:eK=bN+16
goto bi
bk:am=Fn9908(m,eT)
a=m.M
iZ=m.ExcPending
if iZ!=0{goto a
}
i0= *(*int32)(unsafe.Add(a,_consts[75]))
if i0!=0{goto bS
}
bT:Fn9891(m,am,v,7714,i)
a=m.M
i3=m.ExcPending
if i3!=0{goto a
}
eU=8574157
eV=4
eW=5381
bP=eU
bU:i4=int32(*_i8(a,uint32(bP)))
eX=i4^eW*33
eY=bP+1
if uint32(eY)<8574161{eW=eX
bP=eY
goto bU
}
i5= *_i32(a,uint32(am))
i6= *_i32(a,uint32(am)+12)
i7=base.I32_rem_u_s(eX,i6)
bQ=0
i8= *_i32(a,uint32(i5+i7<<2))
eZ= *_i32(a,uint32(i8))
if eZ==bQ{bS=bQ
goto M
}
bR=eZ
bV:aJ= *_i32(a,uint32(bR))
i9= *_i32(a,uint32(aJ)+12)
if i9==1{goto f
}
ja= *_i32(a,uint32(aJ)+8)
if eV!=ja{goto f
}
jb=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
e0= *_i32(a,uint32(aJ)+4)
jc=int32(*_u8(a,uint32(e0)))
if jb!=jc{goto f
}
jd=Fn37983(m,eU,e0,eV)
a=m.M
if jd!=0{goto f
}
je= *_i32(a,uint32(aJ))
*_i32(a,uint32(h+92))=je
bS=1
M:Fn9893(m,am)
a=m.M
jf=m.ExcPending
if jf!=0{goto a
}
if bS!=0{goto bm
}
goto bl
bS:i1= *(*int32)(unsafe.Add(a,_consts[75]))
*_i32(a,uint32(h)+32)=am
Fn13320(m,i1,7713,h+32)
a=m.M
i2=m.ExcPending
if i2!=0{goto a
}
goto bT
bW:bS=bQ
goto M
f:e1= *_i32(a,uint32(bR)+8)
if e1!=0{bR=e1
goto bV
}
goto bW
bn:jj= *_i32(a,uint32(k))
l=Fn12035(m,jj,0)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
jl=int32(*_u8(a,uint32(l)))
if jl!=1{goto bX
}
bY:Fn13581(m,l)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
bZ:jo=m.G0
n=jo-16
m.G0=n
o=Fn38022(m,24)
a=m.M
gU=0
*_i64(a,uint32(o)+4)=gU
*_i32(a,uint32(o))=8394058
*_i64(a,uint32(o)+12)=gU
*_i32(a,uint32(o)+20)=0
bT=0
*_i32(a,uint32(i)+20)=bT
J=Fn38022(m,20)
a=m.M
*_i32(a,uint32(J)+4)=4
*_i32(a,uint32(J))=8939413
jp=Fn9952(m,9362338,2)
a=m.M
*_i32(a,uint32(J)+16)=bT
*_i32(a,uint32(J)+12)=bT
*_i32(a,uint32(J)+8)=jp
bU=o+8
b0:e2= *_i32(a,uint32(bU))
if e2!=0{bU=e2+12
goto b0
}
*_i32(a,uint32(bU))=J
e3=0
K=Fn38022(m,20)
a=m.M
*_i32(a,uint32(K)+4)=8
*_i32(a,uint32(K))=8934155
jq=Fn9952(m,9362338,2)
a=m.M
*_i32(a,uint32(K)+16)=e3
*_i32(a,uint32(K)+12)=e3
*_i32(a,uint32(K)+8)=jq
bV=o+8
b1:e4= *_i32(a,uint32(bV))
if e4!=0{bV=e4+12
goto b1
}
*_i32(a,uint32(bV))=K
e5=0
L=Fn38022(m,20)
a=m.M
*_i32(a,uint32(L)+4)=4
*_i32(a,uint32(L))=8922776
jr=Fn9952(m,8522623,6)
a=m.M
*_i32(a,uint32(L)+16)=e5
*_i32(a,uint32(L)+12)=e5
*_i32(a,uint32(L)+8)=jr
bW=o+8
b2:e6= *_i32(a,uint32(bW))
if e6!=0{bW=e6+12
goto b2
}
*_i32(a,uint32(bW))=L
js= *_i32(a,uint32(l)+4)
e7=js+20
jt=Fn37997(m,e7)
a=m.M
bX=jt+1
an=Fn38022(m,bX)
a=m.M
if an==0{goto N
}
if bX==0{goto N
}
base.MemoryCopy(m,an,e7,bX)
N:ju=Fn37997(m,an)
a=m.M
e8=0
N=Fn38022(m,20)
a=m.M
*_i32(a,uint32(N)+4)=9
*_i32(a,uint32(N))=8933788
jv=Fn9952(m,an,ju)
a=m.M
*_i32(a,uint32(N)+16)=e8
*_i32(a,uint32(N)+12)=e8
*_i32(a,uint32(N)+8)=jv
Fn38023(m,an)
a=m.M
bY=o+8
b3:e9= *_i32(a,uint32(bY))
if e9!=0{bY=e9+12
goto b3
}
*_i32(a,uint32(bY))=N
O=l+104
fa= *_i32(a,uint32(O)+4)
if fa&96==0{goto b4
}
b5:jw= *_i32(a,uint32(l)+28)
if jw==0{goto O
}
bZ= *_i32(a,uint32(l)+40)
if bZ&1!=0{goto b6
}
fb=bZ
b7:if fb!=0{goto O
}
Fn13581(m,l)
a=m.M
jz=m.ExcPending
if jz!=0{goto a
}
O:fc= *_i32(a,uint32(l)+124)
if fc==0{goto b8
}
jA= *_i32(a,uint32(l)+112)
jB= *_i32(a,uint32(l)+120)
aK=jB
aL=B
fe=fc
b9:jC=int32(*_u8(a,uint32(aK+8)))
if jC==0{aq=aL
goto P
}
ao= *_i32(a,uint32(aK))
jD=int32(*_u8(a,uint32(ao)+4))
if jD&16==0{aq=aL
goto P
}
jE= *_i32(a,uint32(l)+4)
ff= *_i32(a,uint32(ao)+8)
jF= *_i32(a,uint32(ff)+16)
y=Fn9969(m,ff+20,jF+1,n+12,n+8)
a=m.M
jG=m.ExcPending
if jG!=0{goto a
}
jH= *_i32(a,uint32(n)+12)
jI=Fn37990(m,jH,8891405)
a=m.M
if jI==0{goto ca
}
cb:b0= *_i32(a,uint32(l)+40)
if b0&1!=0{goto cc
}
fg=b0
cd:jN= *_i32(a,uint32(ao))
jO=Fn9983(m,y,fg+jN<<4,1,i)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
w=jO
ce:ks= *_i32(a,uint32(y)+12)
fB=ks-1
*_i32(a,uint32(y)+12)=fB
if fB==0{goto cf
}
cg:kt= *_i32(a,uint32(n)+8)
Fn38023(m,kt)
a=m.M
if w!=0{goto ch
}
f4= *_i32(a,uint32(ao)+8)
f5=20
ap= *_i32(a,uint32(f4)+16)
k7=0
x=Fn38022(m,f5)
a=m.M
*_u8(a,uint32(x)+16)=uint8(k7)
f6=1
*_i32(a,uint32(x)+12)=f6
f7=ap+f6
*_i32(a,uint32(x)+4)=f7
*_i32(a,uint32(x))=ap
cA=Fn38022(m,f7)
a=m.M
*_i32(a,uint32(x)+8)=cA
if ap!=0{goto ci
}
cj:k8=0
*_u8(a,uint32(ap+cA))=uint8(k8)
t=Fn38022(m,24)
a=m.M
gV=0
*_i64(a,uint32(t)+4)=gV
*_i32(a,uint32(t))=8394058
*_i64(a,uint32(t)+12)=gV
*_i32(a,uint32(t)+20)=0
f8=0
*_i32(a,uint32(i)+20)=f8
f9=8939413
k9= *_i32(a,uint32(x)+8)
ga=int32(*_u8(a,uint32(k9)))
if base.B2i32(ga!=58)&base.B2i32(ga!=36)==f8{goto ck
}
cB=Fn9951(m)
a=m.M
Fn9945(m,cB,36)
a=m.M
Fn9943(m,cB,x)
a=m.M
j=cB
cl:lb= *_i32(a,uint32(j)+8)
lc= *_i32(a,uint32(j))
gb=lb+lc
ld=int32(*_u8(a,uint32(gb-2)))
if ld!=58{goto Q
}
le=int32(*_u8(a,uint32(gb-1)))
if le!=58{goto Q
}
Fn9950(m,j)
a=m.M
Q:lf=m.G0
aW=lf-16
m.G0=aW
lg= *_i32(a,uint32(i)+20)
if lg==0{goto cm
}
cn:gg=1
*_i32(a,uint32(i)+20)=gg
cE=Fn9992(m,f9)
a=m.M
gh=0
Fn9991(m,cE,8857443,8,9393127,6,gh)
a=m.M
lj= *_i32(a,uint32(j)+8)
lk= *_i32(a,uint32(j))
ll=Fn9871(m,lj,lk,aW+12)
a=m.M
lm= *_i32(a,uint32(aW)+12)
Fn9996(m,cE,ll,lm,gg,gh)
a=m.M
Fn9994(m,t,cE)
a=m.M
co:m.G0=aW+16
gi=8934155
lp=m.G0
aX=lp-16
m.G0=aX
lq= *_i32(a,uint32(i)+20)
if lq==0{goto cp
}
cq:gn=1
*_i32(a,uint32(i)+20)=gn
cH=Fn9992(m,gi)
a=m.M
gp=0
Fn9991(m,cH,8857443,8,9393127,6,gp)
a=m.M
lt= *_i32(a,uint32(j)+8)
lu= *_i32(a,uint32(j))
lv=Fn9871(m,lt,lu,aX+12)
a=m.M
lw= *_i32(a,uint32(aX)+12)
Fn9996(m,cH,lv,lw,gn,gp)
a=m.M
Fn9994(m,t,cH)
a=m.M
cr:m.G0=aX+16
lz= *_i32(a,uint32(j)+12)
gq=lz-1
*_i32(a,uint32(j)+12)=gq
if gq==0{goto cs
}
ct:gs=0
V=Fn38022(m,20)
a=m.M
*_i32(a,uint32(V)+4)=4
*_i32(a,uint32(V))=8922776
lA=Fn9952(m,9022244,13)
a=m.M
*_i32(a,uint32(V)+16)=gs
*_i32(a,uint32(V)+12)=gs
*_i32(a,uint32(V)+8)=lA
cI=t+8
cu:gt= *_i32(a,uint32(cI))
if gt!=0{cI=gt+12
goto cu
}
*_i32(a,uint32(cI))=V
cJ=t
R:cK=o+12
cv:gu= *_i32(a,uint32(cK))
if gu!=0{cK=gu+16
goto cv
}
*_i32(a,uint32(cK))=cJ
aq=aL+1
P:gv=fe-1
if gv!=0{aK=aK+(32-jA<<2&16)
aL=aq
fe=gv
goto b9
}
gw= *_i32(a,uint32(O)+4)
if gw&96==32{goto cw
}
cx:if 0<aq{goto cy
}
gx=9436744
cz:gy=aq
gz=gx
cA:gA=0
W=Fn38022(m,20)
a=m.M
*_i32(a,uint32(W)+4)=8
*_i32(a,uint32(W))=8761207
lB=Fn9952(m,gz,1)
a=m.M
*_i32(a,uint32(W)+16)=gA
*_i32(a,uint32(W)+12)=gA
*_i32(a,uint32(W)+8)=lB
cL=o+8
cB:gB= *_i32(a,uint32(cL))
if gB!=0{cL=gB+12
goto cB
}
*_i32(a,uint32(cL))=W
*_i32(a,uint32(n))=gy
cM=Fn9949(m,9106399,n)
a=m.M
lC=m.ExcPending
if lC!=0{goto a
}
lD=Fn37997(m,cM)
a=m.M
gC=0
X=Fn38022(m,20)
a=m.M
*_i32(a,uint32(X)+4)=11
*_i32(a,uint32(X))=8761160
lE=Fn9952(m,cM,lD)
a=m.M
*_i32(a,uint32(X)+16)=gC
*_i32(a,uint32(X)+12)=gC
*_i32(a,uint32(X)+8)=lE
Fn38023(m,cM)
a=m.M
cN=o+8
cC:gD= *_i32(a,uint32(cN))
if gD!=0{cN=gD+12
goto cC
}
*_i32(a,uint32(cN))=X
cO=v+12
cD:gE= *_i32(a,uint32(cO))
if gE!=0{cO=gE+16
goto cD
}
*_i32(a,uint32(cO))=o
m.G0=n+16
goto bo
bX:jm=int32(*_u8(a,uint32(l)+16))
if jm&128==0{goto bZ
}
goto bY
b4: *_i32(a,uint32(O)+4)=fa|32
goto b5
b6:jx= *(*int32)(unsafe.Add(a,_consts[86]))
jy= *_i32(a,uint32(jx+bZ))
fb=jy
goto b7
b8:fd= *_i32(a,uint32(O)+4)
if fd&96==32{goto cE
}
cF:gy=B
gz=9436744
goto cA
cE: *_i32(a,uint32(O)+4)=fd& -97
goto cF
cG:jQ=0
b=Fn38022(m,20)
a=m.M
*_u8(a,uint32(b)+16)=uint8(jQ)
*_i64(a,uint32(b)+8)=4294967296
*_i64(a,uint32(b))=0
jR=42
b1= *_i32(a,uint32(b)+4)
if b1==0{goto q
}
b2= *_i32(a,uint32(b))
if b2==0{goto q
}
fh=1
if uint32(b1-fh)<uint32(b2+fh){goto q
}
jS= *_i32(a,uint32(b)+8)
b3=jS
b4=b2
S: *_u8(a,uint32(b3+b4))=uint8(jR)
jV= *_i32(a,uint32(b)+8)
jW= *_i32(a,uint32(b))
fl=1
jX=0
*_u8(a,uint32(jV+jW+fl))=uint8(jX)
jY= *_i32(a,uint32(b))
*_i32(a,uint32(b))=jY+fl
fm= *_i32(a,uint32(n)+8)
P=Fn37997(m,fm)
a=m.M
b5= *_i32(a,uint32(b)+4)
if b5==0{goto r
}
b6= *_i32(a,uint32(b))
if b6==0{goto r
}
if uint32(b5-1)<uint32(P+b6){goto r
}
jZ= *_i32(a,uint32(b)+8)
b7=jZ
b8=b6
T:if P!=0{goto cH
}
cI:j2= *_i32(a,uint32(b)+8)
j3= *_i32(a,uint32(b))
j4=0
*_u8(a,uint32(j2+j3+P))=uint8(j4)
j5= *_i32(a,uint32(b))
*_i32(a,uint32(b))=j5+P
j6=42
b9= *_i32(a,uint32(b)+4)
if b9==0{goto s
}
ca= *_i32(a,uint32(b))
if ca==0{goto s
}
fq=1
if uint32(b9-fq)<uint32(ca+fq){goto s
}
j7= *_i32(a,uint32(b)+8)
cb=j7
cc=ca
U: *_u8(a,uint32(cb+cc))=uint8(j6)
ka= *_i32(a,uint32(b)+8)
kb= *_i32(a,uint32(b))
fu=1
kc=0
*_u8(a,uint32(ka+kb+fu))=uint8(kc)
kd= *_i32(a,uint32(b))
*_i32(a,uint32(b))=kd+fu
Q= *_i32(a,uint32(y))
ke= *_i32(a,uint32(y)+8)
cd= *_i32(a,uint32(b)+4)
if cd==0{goto t
}
ce= *_i32(a,uint32(b))
if ce==0{goto t
}
if uint32(cd-1)<uint32(ce+Q){goto t
}
kf= *_i32(a,uint32(b)+8)
cf=ce
cg=kf
V:if Q!=0{goto cJ
}
cK:ki= *_i32(a,uint32(b)+8)
kj= *_i32(a,uint32(b))
kk=0
*_u8(a,uint32(ki+kj+Q))=uint8(kk)
kl= *_i32(a,uint32(b))
*_i32(a,uint32(b))=kl+Q
ch= *_i32(a,uint32(l)+40)
if ch&1!=0{goto cL
}
fy=ch
cM:ko= *_i32(a,uint32(ao))
kp=Fn9983(m,b,fy+ko<<4,1,i)
a=m.M
kq=m.ExcPending
if kq!=0{goto a
}
kr= *_i32(a,uint32(b)+12)
fz=kr-1
*_i32(a,uint32(b)+12)=fz
if fz==0{goto cN
}
cO:w=kp
goto ce
ca:jJ= *_i32(a,uint32(n)+8)
jK=Fn37990(m,jE+20,jJ)
a=m.M
if jK!=0{goto cG
}
goto cb
cc:jL= *(*int32)(unsafe.Add(a,_consts[86]))
jM= *_i32(a,uint32(jL+b0))
fg=jM
goto cd
q:jT= *_i32(a,uint32(b)+8)
fi=1025
aM=Fn38025(m,jT,b1+fi)
a=m.M
*_i32(a,uint32(b)+8)=aM
jU= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=jU+fi
fj= *_i32(a,uint32(b))
if fj!=0{b3=aM
b4=fj
goto S
}
fk=0
*_u8(a,uint32(aM))=uint8(fk)
b3=aM
b4=fk
goto S
r:j0= *_i32(a,uint32(b)+8)
fn=P+1024
aN=Fn38025(m,j0,b5+fn)
a=m.M
*_i32(a,uint32(b)+8)=aN
j1= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=j1+fn
fo= *_i32(a,uint32(b))
if fo!=0{b7=aN
b8=fo
goto T
}
fp=0
*_u8(a,uint32(aN))=uint8(fp)
b7=aN
b8=fp
goto T
cH:base.MemoryCopy(m,b7+b8,fm,P)
goto cI
s:j8= *_i32(a,uint32(b)+8)
fr=1025
aO=Fn38025(m,j8,b9+fr)
a=m.M
*_i32(a,uint32(b)+8)=aO
j9= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=j9+fr
fs= *_i32(a,uint32(b))
if fs!=0{cb=aO
cc=fs
goto U
}
ft=0
*_u8(a,uint32(aO))=uint8(ft)
cb=aO
cc=ft
goto U
t:kg= *_i32(a,uint32(b)+8)
fv=Q+1024
aP=Fn38025(m,kg,cd+fv)
a=m.M
*_i32(a,uint32(b)+8)=aP
kh= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=kh+fv
fw= *_i32(a,uint32(b))
if fw!=0{cf=fw
cg=aP
goto V
}
fx=0
*_u8(a,uint32(aP))=uint8(fx)
cf=fx
cg=aP
goto V
cJ:base.MemoryCopy(m,cf+cg,ke,Q)
goto cK
cL:km= *(*int32)(unsafe.Add(a,_consts[86]))
kn= *_i32(a,uint32(km+ch))
fy=kn
goto cM
cN:fA= *_i32(a,uint32(b)+8)
if fA!=0{goto cP
}
cQ:Fn38023(m,b)
a=m.M
goto cO
cP:Fn38023(m,fA)
a=m.M
goto cQ
cf:fC= *_i32(a,uint32(y)+8)
if fC!=0{goto cR
}
cS:Fn38023(m,y)
a=m.M
goto cg
cR:Fn38023(m,fC)
a=m.M
goto cS
ch:fD= *_i32(a,uint32(w)+8)
if fD!=0{goto cT
}
cU:f=0
cV:if f!=0{goto cW
}
fO=0
S=Fn38022(m,20)
a=m.M
*_i32(a,uint32(S)+4)=5
*_i32(a,uint32(S))=8516106
kM=Fn9952(m,9113645,6)
a=m.M
*_i32(a,uint32(S)+16)=fO
*_i32(a,uint32(S)+12)=fO
*_i32(a,uint32(S)+8)=kM
cq=w+8
cX:fP= *_i32(a,uint32(cq))
if fP!=0{cq=fP+12
goto cX
}
*_i32(a,uint32(cq))=S
cY:fQ= *_i32(a,uint32(w)+8)
if fQ!=0{goto cZ
}
c0:g=0
c1:if g!=0{goto c2
}
f1= *_i32(a,uint32(n)+12)
k5=Fn37997(m,f1)
a=m.M
f2=0
U=Fn38022(m,20)
a=m.M
*_i32(a,uint32(U)+4)=5
*_i32(a,uint32(U))=8516106
k6=Fn9952(m,f1,k5)
a=m.M
*_i32(a,uint32(U)+16)=f2
*_i32(a,uint32(U)+12)=f2
*_i32(a,uint32(U)+8)=k6
cz=w+8
c3:f3= *_i32(a,uint32(cz))
if f3!=0{cz=f3+12
goto c3
}
*_i32(a,uint32(cz))=U
cJ=w
goto R
cT:aQ=fD
c4:ku= *_i32(a,uint32(aQ))
kv=Fn37990(m,ku,8516106)
a=m.M
if kv==0{goto c5
}
fE= *_i32(a,uint32(aQ)+12)
if fE!=0{aQ=fE
goto c4
}
goto cU
c5:kw= *_i32(a,uint32(aQ)+8)
f=kw
goto cV
cW:kx=32
ci= *_i32(a,uint32(f)+4)
if ci==0{goto u
}
cj= *_i32(a,uint32(f))
if cj==0{goto u
}
fF=1
if uint32(ci-fF)<uint32(cj+fF){goto u
}
ky= *_i32(a,uint32(f)+8)
ck=ky
cl=cj
W: *_u8(a,uint32(ck+cl))=uint8(kx)
kB= *_i32(a,uint32(f)+8)
kC= *_i32(a,uint32(f))
fJ=1
kD=0
*_u8(a,uint32(kB+kC+fJ))=uint8(kD)
kE= *_i32(a,uint32(f))
*_i32(a,uint32(f))=kE+fJ
fK=9113645
R=Fn37997(m,fK)
a=m.M
cm= *_i32(a,uint32(f)+4)
if cm==0{goto v
}
cn= *_i32(a,uint32(f))
if cn==0{goto v
}
if uint32(cm-1)<uint32(R+cn){goto v
}
kF= *_i32(a,uint32(f)+8)
co=kF
cp=cn
X:if R!=0{goto c6
}
c7:kI= *_i32(a,uint32(f)+8)
kJ= *_i32(a,uint32(f))
kK=0
*_u8(a,uint32(kI+kJ+R))=uint8(kK)
kL= *_i32(a,uint32(f))
*_i32(a,uint32(f))=kL+R
goto cY
u:kz= *_i32(a,uint32(f)+8)
fG=1025
aR=Fn38025(m,kz,ci+fG)
a=m.M
*_i32(a,uint32(f)+8)=aR
kA= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=kA+fG
fH= *_i32(a,uint32(f))
if fH!=0{ck=aR
cl=fH
goto W
}
fI=0
*_u8(a,uint32(aR))=uint8(fI)
ck=aR
cl=fI
goto W
v:kG= *_i32(a,uint32(f)+8)
fL=R+1024
aS=Fn38025(m,kG,cm+fL)
a=m.M
*_i32(a,uint32(f)+8)=aS
kH= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=kH+fL
fM= *_i32(a,uint32(f))
if fM!=0{co=aS
cp=fM
goto X
}
fN=0
*_u8(a,uint32(aS))=uint8(fN)
co=aS
cp=fN
goto X
c6:base.MemoryCopy(m,co+cp,fK,R)
goto c7
cZ:aT=fQ
c8:kN= *_i32(a,uint32(aT))
kO=Fn37990(m,kN,8516106)
a=m.M
if kO==0{goto c9
}
fR= *_i32(a,uint32(aT)+12)
if fR!=0{aT=fR
goto c8
}
goto c0
c9:kP= *_i32(a,uint32(aT)+8)
g=kP
goto c1
c2:kQ=32
cr= *_i32(a,uint32(g)+4)
if cr==0{goto w
}
cs= *_i32(a,uint32(g))
if cs==0{goto w
}
fS=1
if uint32(cr-fS)<uint32(cs+fS){goto w
}
kR= *_i32(a,uint32(g)+8)
ct=kR
cu=cs
Y: *_u8(a,uint32(ct+cu))=uint8(kQ)
kU= *_i32(a,uint32(g)+8)
kV= *_i32(a,uint32(g))
fW=1
kW=0
*_u8(a,uint32(kU+kV+fW))=uint8(kW)
kX= *_i32(a,uint32(g))
*_i32(a,uint32(g))=kX+fW
fX= *_i32(a,uint32(n)+12)
T=Fn37997(m,fX)
a=m.M
cv= *_i32(a,uint32(g)+4)
if cv==0{goto x
}
cw= *_i32(a,uint32(g))
if cw==0{goto x
}
if uint32(cv-1)<uint32(T+cw){goto x
}
kY= *_i32(a,uint32(g)+8)
cx=kY
cy=cw
Z:if T!=0{goto da
}
db:k1= *_i32(a,uint32(g)+8)
k2= *_i32(a,uint32(g))
k3=0
*_u8(a,uint32(k1+k2+T))=uint8(k3)
k4= *_i32(a,uint32(g))
*_i32(a,uint32(g))=k4+T
cJ=w
goto R
w:kS= *_i32(a,uint32(g)+8)
fT=1025
aU=Fn38025(m,kS,cr+fT)
a=m.M
*_i32(a,uint32(g)+8)=aU
kT= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=kT+fT
fU= *_i32(a,uint32(g))
if fU!=0{ct=aU
cu=fU
goto Y
}
fV=0
*_u8(a,uint32(aU))=uint8(fV)
ct=aU
cu=fV
goto Y
x:kZ= *_i32(a,uint32(g)+8)
fY=T+1024
aV=Fn38025(m,kZ,cv+fY)
a=m.M
*_i32(a,uint32(g)+8)=aV
k0= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=k0+fY
fZ= *_i32(a,uint32(g))
if fZ!=0{cx=aV
cy=fZ
goto Z
}
f0=0
*_u8(a,uint32(aV))=uint8(f0)
cx=aV
cy=f0
goto Z
da:base.MemoryCopy(m,cx+cy,fX,T)
goto db
ci:base.MemoryCopy(m,cA,f4+f5,ap)
goto cj
ck:la=Fn9955(m,x)
a=m.M
j=la
goto cl
y:ln=Fn9988(m,gc,cC)
a=m.M
lo= *_i32(a,uint32(j))
Fn9991(m,t,f9,4,ln,lo,1)
a=m.M
goto co
cm:gc= *_i32(a,uint32(j)+8)
cC= *_i32(a,uint32(j))
if cC==0{goto y
}
cD=gc
gd=cC
dc:lh=int32(*_i8(a,uint32(cD)))
if 31<lh{goto dd
}
li= *_i32(a,uint32(i)+16)
if li==0{goto y
}
goto cn
dd:ge=1
gf=gd-ge
if gf!=0{cD=cD+ge
gd=gf
goto dc
}
goto y
z:lx=Fn9988(m,gj,cF)
a=m.M
ly= *_i32(a,uint32(j))
Fn9991(m,t,gi,8,lx,ly,1)
a=m.M
goto cr
cp:gj= *_i32(a,uint32(j)+8)
cF= *_i32(a,uint32(j))
if cF==0{goto z
}
cG=gj
gk=cF
de:lr=int32(*_i8(a,uint32(cG)))
if 31<lr{goto df
}
ls= *_i32(a,uint32(i)+16)
if ls==0{goto z
}
goto cq
df:gl=1
gm=gk-gl
if gm!=0{cG=cG+gl
gk=gm
goto de
}
goto z
cs:gr= *_i32(a,uint32(j)+8)
if gr!=0{goto dg
}
dh:Fn38023(m,j)
a=m.M
goto ct
dg:Fn38023(m,gr)
a=m.M
goto dh
cw: *_i32(a,uint32(O)+4)=gw& -97
goto cx
cy:gx=9426750
goto cz
aL:lW= *_i32(a,uint32(aY)+4)
if lW==0{goto aa
}
gR= *_i32(a,uint32(aY))
if gR==0{goto aa
}
Fn38023(m,gR)
a=m.M
aa:Fn38023(m,aY)
a=m.M
goto aM
aN: *_i32(a,uint32(as)+8)=1
goto aO
}
func Fn11854(m*base.Module,l0 int32,l1 int32){a:=m.M
var Y,a1,d,b,c,Z,a2,H,I,J,K,B,L,aa,N,a3 int32
var a4,a5,C,a6,ab,ac,a7,a8,a9,ba,bb,bc,bd,o,ad,O int32
var ae,af,P,j,be,p,bf,bg,bh,bi,bj,bk,bl,bm,h,bn int32
var bo,ag,bp,e,ah,ai,aj,Q,ak,bq,br,bs,q,R,al,bt int32
var am,bu,bv,bw,D,an,ao,bx,ap,by,aq,E,bz,bA,bB,bC int32
var S,bD,bE,bF,ar,bG,bH,bI,as,bJ,bK,at,bL,f,au,av int32
var aw,T,ax,bM,bN,bO,r,U,ay,bP,az,bQ,bR,bS,F,aA int32
var aB,bT,aC,bU,aD,s,aE,bV,aF,bW,bX,aG,bY,bZ,b0,b1 int32
var k,b2,aH,b3,b4,b5,b6,aI,b7,b8,b9,ca,cb,aJ,cc,aK int32
var aL,t,aM,V,aN,aO,W,l,cd,n,ce,cf,aP,cg,ch,ci int32
var cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,aQ,u,cw int32
var aR,cx,cy,cz,G,v,cA,cB,i,cC,aS,w,cD,X,aT,aU int32
var cE,cF,x,y,z,A,cG,cH,aV,g,cI,cJ,cK,cL,cM,cN int32
var aW,cO,cP,aX,cQ,aY,cR,cS,cT,aZ,cU,cV,cW,cX,a0,cY int32
var cZ,c0,c1,c2,c3,c4,c5 int32
Y=0
a1=m.G0
d=a1-48
m.G0=d
b= *_i32(a,uint32(l0))
if b==Y{goto e
}
c=int32(*_u16(a,uint32(b)))
if uint32(c)<=511{goto q
}
switch c-512{case 0,1,2,4,5,9,10,11,12,13,14,15,18,37:goto c
case 3,6,7,8,16,17,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36:goto d
default:}
if uint32(c-770)<2{goto c
}
if c==1028{goto c
}
d:Fn13872(m,64,8563549,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
r:Fn13872(m,64,8737959,0)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
s:Fn13872(m,64,8938200,0)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
t:Fn13872(m,64,8737903,0)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
u:Fn13872(m,64,8563549,0)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:m.G0=d+48
return
c:if c<=256{goto v
}
switch c-257{case 0:goto w
case 1,2,3,5,6,7,8,9,10,11,12,13,14,15,16,17:goto b
case 4:goto x
case 18:goto y
default:}
switch c-516{case 0:goto j
case 1:goto z
case 2,3,4,5,6,7,8,9,10:goto b
case 11:goto A
default:}
if c==770{goto j
}
b:Fn11672(m,b,8756,l1)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto e
k:switch c+ -64{case 0:goto e
case 1,2,3,4:goto d
case 5:goto c
default:}
if uint32(c-128)<2{goto c
}
goto d
B:if int32(1)<<(uint(c)%32)&25!=0{goto c
}
goto k
q:if c<=256{goto C
}
Z=c-257
if 18<uint32(Z){goto d
}
if int32(1)<<(uint(Z)%32)&266271==0{goto d
}
goto c
C:if uint32(c)<=4{goto B
}
goto k
a:return
v:if c!=0{goto D
}
Fn11670(m,b)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=Fn11655(m,2)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(l0))=bl
goto b
D:if c!=69{goto E
}
a8=int32(*_u8(a,uint32(b)+12))
if a8&16==0{goto F
}
a9= *_i32(a,uint32(b)+28)
if a9!=0{goto G
}
ba=Fn11864(m,d+24,b,2,0,-1)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(l0))
Fn11670(m,bc)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[87]))
ad= *_i32(a,uint32(o)+4)
O= *_i32(a,uint32(o))
if 16<=uint32(ad-O){goto H
}
ae=32
af=ad-o
if uint32(af)<=uint32(ae){goto I
}
P=af
J:j=Fn11462(m,P)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(j)+8)=o
*(*int32)(unsafe.Add(a,_consts[87]))=j
*_i32(a,uint32(j)+4)=j+P
*_i32(a,uint32(j))=j+32
p=j+16
K: *_i32(a,uint32(p))=66
*_i32(a,uint32(p)+8)=ba
bf= *(*int32)(unsafe.Add(a,_consts[88]))
*_i32(a,uint32(p)+4)=bf
*_i32(a,uint32(l0))=p
goto e
G:Fn13872(m,64,8737801,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
F:Fn13872(m,64,9113536,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
L:Fn13872(m,64,8988259,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
M:Fn13872(m,64,8487536,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
E:if c!=128{goto b
}
H= *_i32(a,uint32(b)+8)
if H==0{goto b
}
I=0
J=Y
N:K=b+12+I<<2
B=I
L=0
O:aa= *_i32(a,uint32(K))
N=int32(*_u16(a,uint32(aa)))
if N!=4{goto P
}
a5=int32(*_u16(a,uint32(aa)+2))
C=base.B2i32(a5==1)
Q:if(J^1|C)&1==0{goto M
}
if L&1!=0{goto R
}
ab=B+1
if H!=ab{K=K+4
B=ab
L=C
goto O
}
if J&1!=0{goto l
}
goto b
S:a7=1
*_u16(a,uint32(b)+2)=uint16(a7)
goto b
l:goto S
T:ac=1
if B!=H-1{I=B+ac
J=ac
goto N
}
goto l
P:if N!=549{goto U
}
if L&1==0{goto T
}
Fn13872(m,64,8465589,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
U:if N!=258{C=0
goto Q
}
Fn13872(m,64,9029544,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
R:if C!=0{goto L
}
Fn13872(m,64,8465589,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
H: *_i32(a,uint32(o))=O+16
p=O
goto K
I:P=ae
goto J
j:cv=int32(*_u16(a,uint32(b)))
if cv!=516{goto V
}
aQ=12
W:u= *_i32(a,uint32(aQ+b))
cw=int32(*_u16(a,uint32(u)))
if cw!=3{goto u
}
aR= *_i32(a,uint32(u)+16)
cx= *_i32(a,uint32(aR)+8)
if cx==1{goto X
}
Y:G= *(*int32)(unsafe.Add(a,_consts[89]))
v= *_i32(a,uint32(G)+104)
cA=int32(*_u8(a,uint32(v)+4))
if cA&64==0{goto Z
}
aa: *_i32(a,uint32(u)+8)=v
i= *(*int32)(unsafe.Add(a,_consts[3]))
cC= *_i32(a,uint32(u)+4)
aS=9844351
w= *_i32(a,uint32(G)+8)
if w==0{goto ab
}
cD=int32(*_u8(a,uint32(G)+6))
if cD&64!=0{goto ac
}
X=9557700
aT= *_i32(a,uint32(G)+12)
if aT==0{goto ad
}
aU= *_i32(a,uint32(aT)+4)
if aU==0{goto ae
}
cE= *(*int32)(unsafe.Add(a,_consts[90]))
cF= *_i32(a,uint32(cE)+28)
x=aU
y=cF
z=w
A=X
f: *_i32(a,uint32(d+16))=cC
*_i32(a,uint32(d)+12)=A
*_i32(a,uint32(d)+8)=z
*_i32(a,uint32(d)+4)=y
*_i32(a,uint32(d))=x
cG=Fn13852(m,0,8389971,d)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
*_i32(a,uint32(u)+12)=cG
af:aV= *_i32(a,uint32(l0))
g= *_i32(a,uint32(aV)+8)
cI=int32(*_u16(a,uint32(aV)))
if cI==516{goto ag
}
Fn11866(m,g)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
cX= *_i32(a,uint32(l0))
a0= *_i32(a,uint32(cX)+12)
cY=int32(*_u16(a,uint32(a0)))
if cY!=64{goto r
}
cZ=int32(*_u8(a,uint32(a0)+16))
if cZ==6{goto b
}
Fn13872(m,64,8939108,0)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ah:Fn13872(m,64,8448785,0)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ai:Fn13872(m,64,8564154,0)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aj:Fn13872(m,64,8937478,0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ak:Fn13872(m,64,8597940,0)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
A:ck=int32(*_u8(a,uint32(l1)))
if ck==0{goto ah
}
cl= *_i32(a,uint32(b)+8)
Fn11866(m,cl)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(l0))
co= *_i32(a,uint32(cn)+12)
cp=int32(*_u16(a,uint32(co)))
if cp!=3{goto b
}
Fn13872(m,64,8737662,0)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
x:ch=int32(*_u16(a,uint32(b)+2))
if ch!=8{goto b
}
ci=int32(*_u8(a,uint32(l1)))
if ci!=0{goto b
}
Fn13872(m,64,8448738,0)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
w:aG= *_i32(a,uint32(b)+8)
bY= *_i32(a,uint32(aG)+8)
bZ= *_i32(a,uint32(b)+4)
*(*int32)(unsafe.Add(a,_consts[88]))=bZ
b0=int32(*_u16(a,uint32(aG)+2))
b1= *(*int32)(unsafe.Add(a,_consts[91]))
k=Fn11857(m,bY,b0,d+23,1,b1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
aH=int32(*_u8(a,uint32(d)+23))
b3=Fn11858(m,d+24,k,aH)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3!=0{goto al
}
Fn11670(m,b)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
aJ=0
cc= *(*int32)(unsafe.Add(a,_consts[92]))
if cc!=0{goto am
}
aK=aJ
an:if aH!=0{goto ao
}
aL=aK
ap:t= *(*int32)(unsafe.Add(a,_consts[87]))
aM= *_i32(a,uint32(t)+4)
V= *_i32(a,uint32(t))
if 24<=uint32(aM-V){goto aq
}
aN=40
aO=aM-t
if uint32(aO)<=uint32(aN){goto ar
}
W=aO
as:l=Fn11462(m,W)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*_i32(a,uint32(l)+8)=t
*(*int32)(unsafe.Add(a,_consts[87]))=l
*_i32(a,uint32(l)+4)=l+W
*_i32(a,uint32(l))=l+40
n=l+16
at: *_i32(a,uint32(n)+8)=k
*_u16(a,uint32(n)+2)=uint16(aL)
ce=65
*_u16(a,uint32(n))=uint16(ce)
cf= *_i32(a,uint32(k)+4)
if cf&64!=0{goto au
}
aP=262
av: *_i32(a,uint32(n)+16)=aP
cg= *(*int32)(unsafe.Add(a,_consts[88]))
*_i32(a,uint32(n)+20)=cg
*_i32(a,uint32(l0))=n
goto b
y:at= *_i32(a,uint32(b)+8)
bL=int32(*_u16(a,uint32(at)))
if bL!=64{goto ai
}
f= *_i32(a,uint32(at)+8)
au= *_i32(a,uint32(f)+16)
av= *(*int32)(unsafe.Add(a,_consts[90]))
aw= *_i32(a,uint32(av)+260)
T= *_i32(a,uint32(aw)+16)
if au==T{goto aw
}
r=au
U=av
ax:ay= *_i32(a,uint32(U)+264)
bP= *_i32(a,uint32(ay)+16)
if bP==r{goto ay
}
F=r
aA=U
az:aB= *_i32(a,uint32(aA)+84)
bT= *_i32(a,uint32(aB)+16)
if bT!=F{goto aA
}
aC=20
bU=Fn13678(m,f+aC,F,aB+aC,F)
a=m.M
if bU!=0{goto aB
}
aD=3
aC:s=aD
h:if s!=3{goto aD
}
Fn13872(m,64,8712227,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
z:h= *_i32(a,uint32(b)+8)
bn=int32(*_u16(a,uint32(h)))
if bn!=64{goto ak
}
bo=int32(*_u8(a,uint32(h)+16))
if bo!=6{goto aE
}
aF:e= *_i32(a,uint32(h)+8)
ah= *_i32(a,uint32(e)+16)
ai= *(*int32)(unsafe.Add(a,_consts[90]))
aj= *_i32(a,uint32(ai)+260)
Q= *_i32(a,uint32(aj)+16)
if ah==Q{goto aG
}
q=ah
R=ai
aH:al= *_i32(a,uint32(R)+264)
bt= *_i32(a,uint32(al)+16)
if bt==q{goto aI
}
D=q
an=R
aJ:ao= *_i32(a,uint32(an)+84)
bx= *_i32(a,uint32(ao)+16)
if bx!=D{goto aK
}
ap=20
by=Fn13678(m,e+ap,D,ao+ap,D)
a=m.M
if by!=0{goto aL
}
aq=3
aM:E=aq
i:switch E{case 0:goto aN
default:case 3:goto aO
}
m:bJ=int32(*_u16(a,uint32(b)+2))
bK=bJ|512
*_u16(a,uint32(b)+2)=uint16(bK)
goto b
aE:ag=0
Fn13876(m,ag,8849976,ag)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto aF
aN:bA=int32(*_u8(a,uint32(h)+16))
if bA!=6{goto aj
}
bB= *_i32(a,uint32(h)+8)
bC=int32(*_u16(a,uint32(h)+2))
S=Fn11865(m,bB,bC)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=int32(*_u8(a,uint32(e)+4))
if bE&64!=0{goto n
}
bF= *_i32(a,uint32(e))
ar=bF-1
*_i32(a,uint32(e))=ar
if ar!=0{goto n
}
Fn11415(m,e)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
n:if e==S{goto m
}
*_i32(a,uint32(h)+8)=S
bH= *_i32(a,uint32(S)+4)
bI=0
*_u16(a,uint32(h)+2)=uint16(bI)
if bH&64!=0{goto aP
}
as=262
aQ: *_i32(a,uint32(h)+16)=as
goto m
aO:Fn13872(m,64,8539227,0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aG:ak=20
bq=Fn13678(m,e+ak,Q,aj+ak,Q)
a=m.M
if bq!=0{br= *(*int32)(unsafe.Add(a,_consts[90]))
bs= *_i32(a,uint32(e)+16)
q=bs
R=br
goto aH
}
E=1
goto i
aI:am=20
bu=Fn13678(m,e+am,q,al+am,q)
a=m.M
if bu!=0{bv= *(*int32)(unsafe.Add(a,_consts[90]))
bw= *_i32(a,uint32(e)+16)
D=bw
an=bv
goto aJ
}
E=2
goto i
aK:E=0
goto i
aL:aq=0
goto aM
aP:as=6
goto aQ
g: *_u16(a,uint32(b)+2)=uint16(s)
*_i32(a,uint32(b)+8)=0
goto b
aR:Fn11415(m,f)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto g
aw:ax=20
bM=Fn13678(m,f+ax,T,aw+ax,T)
a=m.M
if bM!=0{bN= *(*int32)(unsafe.Add(a,_consts[90]))
bO= *_i32(a,uint32(f)+16)
r=bO
U=bN
goto ax
}
s=1
goto h
ay:az=20
bQ=Fn13678(m,f+az,r,ay+az,r)
a=m.M
if bQ!=0{bR= *(*int32)(unsafe.Add(a,_consts[90]))
bS= *_i32(a,uint32(f)+16)
F=bS
aA=bR
goto az
}
s=2
goto h
aA:s=0
goto h
aB:aD=0
goto aC
aD:aE= *_i32(a,uint32(f)+4)
if aE&64!=0{goto g
}
bV= *_i32(a,uint32(f))
aF=bV-1
*_i32(a,uint32(f))=aF
if aF!=0{goto g
}
if aE&128==0{goto aR
}
Fn38023(m,f)
a=m.M
goto g
al:b5=int32(*_u8(a,uint32(k)+4))
if b5&64!=0{goto o
}
b6= *_i32(a,uint32(k))
aI=b6-1
*_i32(a,uint32(k))=aI
if aI!=0{goto o
}
Fn11415(m,k)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
o:Fn11670(m,b)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9=Fn11648(m,d+24)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
*_i32(a,uint32(l0))=b9
goto b
am:aK=2048
goto an
ao:aL=aJ
goto ap
aq: *_i32(a,uint32(t))=V+24
n=V
goto at
ar:W=aN
goto as
au:aP=6
goto av
V:aQ=16
goto W
X:cy= *_i32(a,uint32(aR)+12)
cz=int32(*_u16(a,uint32(cy)+2))
if cz==1{goto af
}
goto Y
Z:cB= *_i32(a,uint32(v))
*_i32(a,uint32(v))=cB+1
goto aa
ab:x=i
y=i
z=v
A=aS
goto f
ac:x=i
y=i
z=w
A=aS
goto f
ad:x=i
y=i
z=w
A=X
goto f
ae:x=i
y=i
z=w
A=X
goto f
ag:cJ=int32(*_u16(a,uint32(g)))
if cJ!=64{goto t
}
cK=int32(*_u8(a,uint32(g)+16))
if cK!=6{goto s
}
cL= *_i32(a,uint32(g)+8)
cM=int32(*_u16(a,uint32(g)+2))
cN= *(*int32)(unsafe.Add(a,_consts[93]))
aW=Fn11857(m,cL,cM,d+24,0,cN)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP=int32(*_u8(a,uint32(g)+17))
if cP==0{goto p
}
aX= *_i32(a,uint32(g)+8)
cQ= *_i32(a,uint32(aX))
aY=cQ-1
*_i32(a,uint32(aX))=aY
if aY!=0{goto p
}
cR= *_i32(a,uint32(g)+8)
Fn13802(m,cR)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
p: *_i32(a,uint32(g)+8)=aW
cT= *_i32(a,uint32(aW)+4)
if cT&64!=0{goto aS
}
aZ=262
aT: *_i32(a,uint32(g)+16)=aZ
cU=int32(*_u8(a,uint32(d)+24))
if cU!=1{goto b
}
cV=0
*_u16(a,uint32(g)+2)=uint16(cV)
goto b
aS:aZ=6
goto aT
}
func Fn14064(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var W,c,X,l,Y,n,Z,o,z,A,aa,ab,B,C,D,E int32
var p,ac,q,F,ad,ae,G,d,H,af,r,I,e,ag,h,g int32
var s,i,J,K,t,b,L,k,N,O,P,Q,j,ah,ai,aj int32
var u,v,R,w,S,ak,al,T,x,am,an,U,y,ao,ap int32
var V,f int64
_=ao
W=m.G0
c=W-4112
m.G0=c
if l1&4096!=0{goto f
}
l=0
g:Y=m.G0
n=Y-16
m.G0=n
if l1&4096==0{goto h
}
C= *(*int32)(unsafe.Add(a,_consts[95]))
if C<0{goto i
}
E=C
j:p= -1
m.Gophper.Create_mode(m,l&4095&(E^p))
a=m.M
*_i32(a,uint32(n))=l
ac=m.G0
q=ac-16
m.G0=q
F=Fn14097(m,l0,q+12,28254700,28254704,1)
a=m.M
if F==p{goto k
}
ad= *(*int32)(unsafe.Add(a,_consts[94]))
ae=Fn37757(m,F,ad,l1)
a=m.M
G=ae
l:m.G0=q+16
m.Gophper.Create_mode(m,int32(-1))
a=m.M
d=G
m:m.G0=n+16
if d<0{goto a
}
if uint32(d)<=1023{goto n
}
o:r= *(*int32)(unsafe.Add(a,_consts[97]))
if r<=d{goto p
}
P= *(*int32)(unsafe.Add(a,_consts[98]))
if P==0{goto a
}
Q=P
q:j=Q+d*20
ah= *_i32(a,uint32(j)+12)
Fn38023(m,ah)
a=m.M
*_i32(a,uint32(j)+12)=0
ai=int32(*_u8(a,uint32(l0)))
if ai==47{goto r
}
R=c+16
w= *(*int32)(unsafe.Add(a,_consts[99]))
if R==0{goto s
}
ak=Fn37997(m,w)
a=m.M
if 4096<uint32(ak+1){goto t
}
al=Fn37991(m,R,w)
a=m.M
T=al
u:x=T
c:if x==0{goto b
}
am=Fn37997(m,c+16)
a=m.M
an=Fn37997(m,l0)
a=m.M
U=am+an+2
y=Fn38022(m,U)
a=m.M
*_i32(a,uint32(j)+12)=y
if y==0{goto b
}
*_i32(a,uint32(c)+4)=l0
*_i32(a,uint32(c))=c+16
ao=Fn37958(m,y,U,8609615,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto v
}
b: *_i32(a,uint32(j)+16)=l1
a:m.G0=c+4112
return d
f: *_i32(a,uint32(c)+16)=l2+4
X= *_i32(a,uint32(l2))
l=X
goto g
h:Z=m.G0
o=Z-16
m.G0=o
z=Fn14097(m,l0,o+12,28254700,28254704,1)
a=m.M
A= -1
if z==A{goto w
}
aa= *(*int32)(unsafe.Add(a,_consts[94]))
ab=Fn37757(m,z,aa,l1)
a=m.M
B=ab
x:m.G0=o+16
d=B
goto m
w: *(*int32)(unsafe.Add(a,_consts[61]))=44
B=A
goto x
i:D=m.Gophper.Umask(m)
a=m.M
*(*int32)(unsafe.Add(a,_consts[95]))=D
E=D
goto j
k: *(*int32)(unsafe.Add(a,_consts[61]))=44
G=p
goto l
n:H=int32(uint32(d)>>3)&536870908
af= *_i32(a,uint32(H)+uint32(_consts[96]))
*_i32(a,uint32(H)+uint32(_consts[96]))=af&base.I32_rotl(int32(-2),d)
goto o
p:if r!=0{goto y
}
I=64
z:e=I
A:if e<=d{e=e<<1
goto A
}
ag= *(*int32)(unsafe.Add(a,_consts[98]))
h=Fn38025(m,ag,e*20)
a=m.M
if h==0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[97]))
if e<=g{goto d
}
s=(e-g)&3
if s!=0{goto B
}
t=g
C:if 4294967292<uint32(g-e){goto d
}
b=h+t*20
L=e-t
D:k= -1
*_i32(a,uint32(b))=k
N=4
f=0
*_i64(a,uint32(b+N))=f
*_i64(a,uint32(b+12))=f
*_i64(a,uint32(b+24))=f
*_i32(a,uint32(b+20))=k
*_i64(a,uint32(b+32))=f
*_i64(a,uint32(b+44))=f
*_i32(a,uint32(b+40))=k
*_i64(a,uint32(b+52))=f
*_i64(a,uint32(b- -64))=f
*_i32(a,uint32(b+60))=k
*_i64(a,uint32(b+72))=f
O=L-N
if O!=0{b=b+80
L=O
goto D
}
d: *(*int32)(unsafe.Add(a,_consts[97]))=e
*(*int32)(unsafe.Add(a,_consts[98]))=h
Q=h
goto q
y:I=r
goto z
B:i=h+g*20
J=s
E: *_i32(a,uint32(i))= -1
V=0
*_i64(a,uint32(i+4))=V
*_i64(a,uint32(i+12))=V
K=J-1
if K!=0{i=i+20
J=K
goto E
}
t=g+s
goto C
r:aj=Fn37997(m,l0)
a=m.M
u=aj+1
v=Fn38022(m,u)
a=m.M
if v==0{goto e
}
if u==0{goto e
}
base.MemoryCopy(m,v,l0,u)
e: *_i32(a,uint32(j)+12)=v
goto b
s:S=Fn37993(m,w)
a=m.M
if S!=0{T=S
goto u
}
*(*int32)(unsafe.Add(a,_consts[61]))=48
x=0
goto c
t: *(*int32)(unsafe.Add(a,_consts[61]))=68
x=0
goto c
v:return 0
}
func Fn14710(m*base.Module,l0 int32)int32{var a,d,f,g,h,e,i,j,k,l,c,n,o,p,q,r int32
var s,t,u,v,w,b int32
if uint32(l0-592)<89{goto a
}
if uint32(l0-506)<30{goto a
}
a=l0& -2
if a==500{goto a
}
if uint32(l0-461)<36{goto a
}
if uint32(l0-384)<68{goto a
}
if uint32(l0-330)<53{goto a
}
if uint32(l0-321)<8{goto a
}
if uint32(l0-308)<11{goto a
}
if uint32(l0-256)<50{goto a
}
d=l0& -8
if d==248{goto a
}
if uint32(l0-216)<31{goto a
}
if uint32(l0-192)<23{goto a
}
if uint32(l0&-33-65)<26{goto a
}
if uint32(l0-699)<7{goto a
}
f=l0-902
if int32(1)<<(uint(f)%32)&93!=0{goto c
}
g=0
d:if g!=0{goto a
}
if uint32(l0-910)<20{goto a
}
if uint32(l0-931)<44{goto a
}
h=l0-976
if base.B2i32(uint32(h)<=16)&(int32(base.Ui32(int32(87167))>>(uint(h)%32))&1)!=0{goto a
}
if a==1272{goto a
}
if uint32(l0-1262)<8{goto a
}
if uint32(l0-1232)<28{goto a
}
if uint32(l0-1227)<2{goto a
}
if uint32(l0-1223)<2{goto a
}
if uint32(l0-1168)<53{goto a
}
if uint32(l0-1118)<36{goto a
}
if uint32(l0-1105)<12{goto a
}
if uint32(l0-1038)<66{goto a
}
if uint32(l0-994)<18{goto a
}
if uint32(l0-1025)<12{goto a
}
e=l0& -4
if e==1744{goto a
}
if uint32(l0-1728)<15{goto a
}
if uint32(l0-1722)<5{goto a
}
if uint32(l0-1649)<71{goto a
}
if uint32(l0-1601)<10{goto a
}
if uint32(l0-1569)<26{goto a
}
if uint32(l0-1520)<3{goto a
}
if uint32(l0-1488)<27{goto a
}
if uint32(l0-1377)<38{goto a
}
if l0==1369{goto a
}
if uint32(l0-1329)<38{goto a
}
i=l0-1749
if int32(1)<<(uint(i)%32)&196609!=0{goto e
}
j=0
f:if j!=0{goto a
}
if uint32(l0-2451)<22{goto a
}
if uint32(l0-2447)<2{goto a
}
if uint32(l0-2437)<8{goto a
}
if uint32(l0-2392)<10{goto a
}
if l0==2365{goto a
}
if uint32(l0-2309)<53{goto a
}
k=l0-2474
if base.B2i32(uint32(k)<9)&int32(base.Ui32(int32(383))>>(uint(k)%32))!=0{goto a
}
if uint32(l0-2579)<22{goto a
}
switch l0-2486{case 0,1,2,3,38,39,41,42,43,58,59,79,80,81,82,83,84,89,90,116,117,118,119,120,121,122,124,125,127,128,130,131,163,164,165,166,168:b=1
goto b
default:}
if uint32(l0-2674)<3{goto a
}
l=l0-2693
if base.B2i32(uint32(l)<9)&int32(base.Ui32(int32(383))>>(uint(l)%32))!=0{goto a
}
if uint32(l0-2707)<22{goto a
}
c=1
switch l0-2703{case 0,1,2,27,28,29,30,31,32,33,35,36,38,39,40,41,42,46,81:b=c
goto b
default:}
if uint32(l0-2835)<22{goto a
}
switch l0-2821{case 0,1,2,3,4,5,6,7,10,11,37,38,39,40,41,42,43,45,46,49,50,51,52,56,87,88,90,91,92,128,129,130,131,132,133,137,138,139,141,142,143,144,148,149,151:b=c
goto b
default:}
if uint32(l0-3242)<10{goto a
}
if uint32(l0-3218)<23{goto a
}
if uint32(l0-3214)<3{goto a
}
if uint32(l0-3205)<8{goto a
}
if a==3168{goto a
}
if uint32(l0-3125)<5{goto a
}
if uint32(l0-3114)<10{goto a
}
if uint32(l0-3090)<23{goto a
}
if uint32(l0-3086)<3{goto a
}
if uint32(l0-3077)<8{goto a
}
if uint32(l0-2999)<3{goto a
}
if uint32(l0-2990)<8{goto a
}
if uint32(l0-2984)<3{goto a
}
if a==2974{goto a
}
if uint32(l0-2979)<2{goto a
}
n=l0-3253
if uint32(n)<42{goto g
}
h:if uint32(l0-3585)<46{goto a
}
if a==3424{goto a
}
if uint32(l0-3370)<16{goto a
}
if uint32(l0-3346)<23{goto a
}
if uint32(l0-3342)<3{goto a
}
if a==3296{goto a
}
if uint32(l0-3333)<8{goto a
}
switch l0-3632{case 0,2,3,16,17,18,19,20,21,81,82,84,87,88,90,93:b=c
goto b
default:}
if e==3732{goto a
}
if uint32(l0-3737)<7{goto a
}
o=l0-3745
if base.B2i32(uint32(o)<7)&int32(base.Ui32(int32(87))>>(uint(o)%32))!=0{goto a
}
if a==3754{goto a
}
p=l0-3757
if base.B2i32(uint32(p)<=16)&(int32(base.Ui32(int32(65643))>>(uint(p)%32))&1)!=0{goto a
}
if uint32(l0-4304)<39{goto a
}
if uint32(l0-4256)<38{goto a
}
if uint32(l0-3913)<33{goto a
}
if uint32(l0-3776)<5{goto a
}
if d==3904{goto a
}
q=l0-4352
if base.B2i32(uint32(q)<10)&int32(base.Ui32(int32(749))>>(uint(q)%32))!=0{goto a
}
if uint32(l0-4363)<2{goto a
}
switch l0-4366{case 0,1,2,3,4,46,48,50,62,64,66,70,71,75,81,82,83,85,87,89,91:b=1
goto b
default:}
if uint32(l0-4461)<2{goto a
}
r=l0-4466
if 58<=uint32(r){goto i
}
if a==4526{goto a
}
if base.I32_wrap_i64(int64(base.Ui64(int64(162147178771382283))>>(uint(base.I64_extend_i32_u(r))%64)))&1!=0{goto a
}
j:switch l0-4535{case 0,1,3,5,6,7,8,9,10,11,52,57,66:b=1
goto b
default:}
if d==8016{goto a
}
if uint32(l0-8008)<6{goto a
}
if uint32(l0-7968)<38{goto a
}
if uint32(l0-7960)<6{goto a
}
if uint32(l0-7936)<22{goto a
}
if uint32(l0-7680)<156{goto a
}
if uint32(l0-7840)<90{goto a
}
s=l0-8025
if int32(1)<<(uint(s)%32)&21!=0{goto k
}
t=0
l:if t!=0{goto a
}
if uint32(l0-8031)<31{goto a
}
if uint32(l0-8064)<53{goto a
}
u=l0-8118
if base.B2i32(uint32(u)<=8)&(int32(base.Ui32(int32(383))>>(uint(u)%32))&1)!=0{goto a
}
if uint32(l0-8178)<3{goto a
}
if uint32(l0-8160)<13{goto a
}
if uint32(l0-8150)<6{goto a
}
if e==8144{goto a
}
if uint32(l0-8130)<3{goto a
}
if uint32(l0-8134)<7{goto a
}
if uint32(l0-8182)<7{goto a
}
v=l0-8486
if int32(1)<<(uint(v)%32)&305!=0{goto m
}
w=0
n:if w!=0{goto a
}
if uint32(l0-44032)<11172{goto a
}
if uint32(l0-12549)<40{goto a
}
if uint32(l0-12449)<90{goto a
}
if uint32(l0-8576)<3{goto a
}
if uint32(l0-12353)<84{b=1
goto b
}
return base.B2i32(uint32(l0-19968)<20902)|base.B2i32(uint32(l0-12321)<9)|base.B2i32(l0==12295)
b:return b
a:b=1
goto b
c:g=base.B2i32(uint32(f)<=6)
goto d
e:j=base.B2i32(uint32(i)<=17)
goto f
g:if base.I32_wrap_i64(int64(base.Ui64(int64(2199023255583))>>(uint(base.I64_extend_i32_u(n))%64)))&1!=0{b=c
goto b
}
goto h
i:if a==4526{goto a
}
goto j
k:t=base.B2i32(uint32(s)<=4)
goto l
m:w=base.B2i32(uint32(v)<=8)
goto n
}
func Fn14900(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ew,e,b0,b1,b,o,c,d,bj,L,ex,b2,N,b3,b4,b5 int32
var b6,O,ax,aY,b7,f,g,ay,bk,b8,b9,ca,bl,P,ey,aZ int32
var ez,eA,q,az,bm,cb,a0,cc,cd,ce,Q,cf,cg,ch,ci,cj int32
var aA,R,eB,eC,ck,bn,S,eD,eE,cl,y,a1,cm,cn,co,cp int32
var cq,T,cr,cs,ct,cu,cv,aB,U,eF,eG,cw,bo,V,eH,eI int32
var cx,bp,cy,z,bq,eJ,eK,eL,A,eM,a2,br,eN,bs,B,W int32
var X,aC,r,Y,eO,a3,eP,eQ,s,aD,bt,cz,a4,cA,cB,cC int32
var Z,cD,cE,cF,cG,cH,aE,aa,eR,eS,cI,bu,ab,eT,eU,cJ int32
var C,a5,cK,cL,cM,cN,cO,ac,cP,cQ,cR,cS,cT,aF,ad,eV int32
var eW,cU,bv,ae,eX,eY,cV,bw,bx,cW,cX,h,i,p,eZ,e0 int32
var e1,aG,cY,cZ,D,af,e2,a6,e3,e4,t,aH,by,c0,a7,c1 int32
var c2,c3,ag,c4,c5,c6,c7,c8,aI,ah,e5,e6,c9,bz,ai,e7 int32
var e8,da,E,a8,db,dc,dd,de,df,aj,dg,dh,di,dj,dk,aJ int32
var ak,e9,fa,dl,bA,al,fb,fc,dm,bB,bC,dn,do,F,G,am int32
var fd,fe,ff,aK,dp,dq,bD,bE,aL,u,v,k,dr,a9,fg,bF int32
var bG,aM,ba,bH,fh,fi,ds,dt,du,bb,bc,bI,w,bJ,bK,H int32
var I,bd,aN,an,dv,dw,dx,dy,dz,dA,aO,ao,dB,dC,dD,dE int32
var ap,bL,dF,bM,bN,dG,fj,bO,dH,dI,dJ,dK,dL,l,n,fk int32
var dM,fl,dN,fm,dO,fn,dP,fo,dQ,fp,dR,fq,dS,fr,dT,dU int32
var fs,bP,ft,fu,fv,dV,J,dW,fw,dX,be,fx,j,bQ,dY,bR int32
var aP,bS,bf,bT,aQ,fy,dZ,bU,fz,fA,d0,x,aR,bV,d1,bg int32
var d2,d3,d4,aq,d5,d6,d7,d8,d9,aS,ar,fB,fC,ea,bW,as int32
var fD,fE,eb,K,bh,ec,ed,ee,ef,eg,at,eh,ei,ej,ek,el int32
var aT,au,fF,fG,em,bX,av,fH,fI,en,bY,bZ,eo,fJ,aw,ep int32
var fK,eq,fL,er,bi,aU,aV,aW,aX,es,et,eu,ev int32
var fM,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW,fX,fY,fZ,f0,f1 int64
_,_,_,_,_,_=ey,eM,eO,e2,fg,fy
ew=m.G0
e=ew-16
m.G0=e
b0= *_i32(a,uint32(l2)+4)
b1= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
b=l3+l4
o= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0)+12)
d=o+c
bj= *_i32(a,uint32(l0)+180)
L= *_i32(a,uint32(bj)+4)
ex= *_i32(a,uint32(bj)+12)
b2=L+ex
N= *_i32(a,uint32(bj))
b3=base.B2i32(l3-d==b2-N)
if b3<l4-8{goto I
}
es=l3
et=b1
eu=b0
J: *_i32(a,uint32(l2)+4)=eu
*_i32(a,uint32(l2))=et
m.G0=e+16
return b-es
I:b4=4
b5= *_i32(a,uint32(l0)+200)
if uint32(b5)<=uint32(b4){goto K
}
b6=b5
L:O=b-8
ax=b-32
aY=L-N+c
b7=L-aY
f=l3
g=l3+b3
ay=b1
bk=b0
M:b8=1
b9=g+b8
ca=0
bl=ay+o
P=g-bl+b8
if 4294967292<uint32(P-c){z=ca
goto l
}
ey=base.B2i32(uint32(P)<uint32(c))
if uint32(P)<uint32(c){goto N
}
aZ=P+o
O:ez= *_i32(a,uint32(aZ))
eA= *_i32(a,uint32(b9))
if ez!=eA{z=ca
goto l
}
q=g+5
az=aZ+4
if uint32(P)<uint32(c){goto P
}
bm=b
Q:cb=q+(bm-az)
if uint32(cb)<uint32(b){goto R
}
a0=b
S:cc=a0-3
if uint32(q)<uint32(cc){goto T
}
aA=az
R=q
U:if uint32(a0-1)<=uint32(R){bn=aA
S=R
goto m
}
eB=int32(*_u16(a,uint32(aA)))
eC=int32(*_u16(a,uint32(R)))
if eB!=eC{bn=aA
S=R
goto m
}
ck=2
bn=aA+ck
S=R+ck
m:if uint32(S)<uint32(a0){goto V
}
cl=S
W:y=cl-q
n:if bm==y+az{goto X
}
cy=y
Y:z=cy+4
l: *_i32(a,uint32(e)+12)=999999999
bq=b6-4
switch bq{case 0:goto Z
case 1:goto aa
default:}
eL=Fn14858(m,l0,g,b,e+12)
a=m.M
A=eL
o:eM=base.B2i32(uint32(z)<uint32(A))
if uint32(z)<uint32(A){goto ab
}
a2=z
ac:if 4<=uint32(a2){goto ad
}
dV=g-f
*_i32(a,uint32(l0)+220)=base.B2i32(2047<uint32(dV))
aU=f
aV=g+int32(uint32(dV)>>8)+1
aW=ay
aX=bk
d:if uint32(aV)<uint32(O){f=aU
g=aV
ay=aW
bk=aX
goto M
}
es=aU
et=aW
eu=aX
goto J
K:b6=b4
goto L
N:aZ=L+(P-aY)
goto O
P:bm=N
goto Q
ae:y=int32(uint32(base.I32_ctz(cd^ce))>>3)
goto n
R:a0=cb
goto S
T:cd= *_i32(a,uint32(az))
ce= *_i32(a,uint32(q))
if cd!=ce{goto ae
}
Q=0
af:cf=Q+(g+9)
if uint32(cc)<=uint32(cf){goto ag
}
cg=Q+4
ch= *_i32(a,uint32(Q+(aZ+8)))
ci= *_i32(a,uint32(cf))
if ch==ci{Q=cg
goto af
}
y=int32(uint32(base.I32_ctz(ci^ch))>>3)+cg
goto n
ag:cj=4
aA=az+Q+cj
R=q+Q+cj
goto U
V:eD=int32(*_u8(a,uint32(bn)))
eE=int32(*_u8(a,uint32(S)))
cl=S+base.B2i32(eD==eE)
goto W
X:a1=q+y
cm=b-3
if uint32(cm)<=uint32(a1){goto ah
}
cn= *_i32(a,uint32(d))
co= *_i32(a,uint32(a1))
if cn!=co{goto ai
}
cp=4
cq=q+y
T=0
aj:cr=cq+cp+T
if uint32(cm)<=uint32(cr){goto ak
}
cs=T+4
ct= *_i32(a,uint32(T+(d+cp)))
cu= *_i32(a,uint32(cr))
if ct==cu{T=cs
goto aj
}
bp=int32(uint32(base.I32_ctz(ct^cu))>>3)+cs
p:cy=bp+y
goto Y
ai:bp=int32(uint32(base.I32_ctz(cn^co))>>3)
goto p
e:if uint32(V)<uint32(b){goto al
}
cx=V
am:bp=cx-a1
goto p
q:if uint32(b-1)<=uint32(U){bo=aB
V=U
goto e
}
eF=int32(*_u16(a,uint32(aB)))
eG=int32(*_u16(a,uint32(U)))
if eF!=eG{bo=aB
V=U
goto e
}
cw=2
bo=aB+cw
V=U+cw
goto e
ah:aB=d
U=a1
goto q
ak:cv=4
aB=d+T+cv
U=cq+T+cv
goto q
al:eH=int32(*_u8(a,uint32(bo)))
eI=int32(*_u8(a,uint32(V)))
cx=V+base.B2i32(eH==eI)
goto am
f: *_i32(a,uint32(J))=v
*_u16(a,uint32(J)+4)=uint16(H)
dW=bI-3
if 65536<=uint32(dW){goto an
}
ao: *_u16(a,uint32(J)+6)=uint16(dW)
dX=J+8
*_i32(a,uint32(l1)+4)=dX
be=bI+w
fx= *_i32(a,uint32(l0)+220)
if fx!=0{goto ap
}
aq:if uint32(O)<uint32(be){goto ar
}
bQ=be
bR=dX
bS=bK
bT=bJ
j=bQ
dY=bR
aP=bS
bf=bT
as:aQ=j-(aP+o)
if 4294967292<uint32(aQ-c){goto r
}
fy=base.B2i32(uint32(aQ)<uint32(c))
if uint32(aQ)<uint32(c){goto at
}
dZ=o
au:bU=dZ+aQ
fz= *_i32(a,uint32(bU))
fA= *_i32(a,uint32(j))
if fz!=fA{goto r
}
d0=4
x=j+d0
aR=bU+d0
if uint32(aQ)<uint32(c){goto av
}
bV=b
aw:d1=x+(bV-aR)
if uint32(d1)<uint32(b){goto ax
}
bg=b
ay:d2=bg-3
if uint32(x)<uint32(d2){goto az
}
aS=aR
ar=x
aA:if uint32(bg-1)<=uint32(ar){bW=aS
as=ar
goto s
}
fB=int32(*_u16(a,uint32(aS)))
fC=int32(*_u16(a,uint32(ar)))
if fB!=fC{bW=aS
as=ar
goto s
}
ea=2
bW=aS+ea
as=ar+ea
s:if uint32(as)<uint32(bg){goto aB
}
eb=as
aC:K=eb-x
t:if bV==K+aR{goto aD
}
bZ=K
aE:if uint32(j)<=uint32(ax){goto aF
}
aw=dY
aG:ep=1
*_i32(a,uint32(aw))=ep
fK=0
*_u16(a,uint32(aw)+4)=uint16(fK)
eq=bZ+ep
if 65536<=uint32(eq){goto aH
}
aI: *_u16(a,uint32(aw)+6)=uint16(eq)
er=aw+8
*_i32(a,uint32(l1)+4)=er
bi=j+bZ+4
if uint32(bi)<=uint32(O){bQ=bi
bR=er
bS=bf
bT=aP
j=bQ
dY=bR
aP=bS
bf=bT
goto as
}
aU=bi
aV=bi
aW=aP
aX=bf
goto d
aa:eK=Fn14857(m,l0,g,b,e+12)
a=m.M
A=eK
goto o
Z:eJ=Fn14856(m,l0,g,b,e+12)
a=m.M
A=eJ
goto o
ab:a2=A
goto ac
ad:if uint32(z)<uint32(A){goto aJ
}
br=b9
aK:eN= *_i32(a,uint32(e)+12)
if uint32(z)<uint32(A){goto aL
}
bs=1
aM:if uint32(O)<=uint32(g){u=a2
v=bs
k=br
goto a
}
B=g
W=a2
X=bs
aC=br
aN:r=B+1
Y=r-bl
if 4294967292<uint32(Y-c){h=W
i=X
p=aC
goto b
}
eO=base.B2i32(uint32(Y)<uint32(c))
if uint32(Y)<uint32(c){goto aO
}
a3=Y+o
aP:eP= *_i32(a,uint32(a3))
eQ= *_i32(a,uint32(r))
if eP!=eQ{h=W
i=X
p=aC
goto b
}
s=B+5
aD=a3+4
if uint32(Y)<uint32(c){goto aQ
}
bt=b
aR:cz=s+(bt-aD)
if uint32(cz)<uint32(b){goto aS
}
a4=b
aT:cA=a4-3
if uint32(s)<uint32(cA){goto aU
}
aE=aD
aa=s
aV:if uint32(a4-1)<=uint32(aa){bu=aE
ab=aa
goto u
}
eR=int32(*_u16(a,uint32(aE)))
eS=int32(*_u16(a,uint32(aa)))
if eR!=eS{bu=aE
ab=aa
goto u
}
cI=2
bu=aE+cI
ab=aa+cI
u:if uint32(ab)<uint32(a4){goto aW
}
cJ=ab
aX:C=cJ-s
v:if bt==C+aD{goto aY
}
bx=C
aZ:if 4294967291<uint32(bx){h=W
i=X
p=aC
goto b
}
cW=3
cX=bx+4
if cX*cW<=base.I32_clz(X)+W*cW-30{h=W
i=X
p=aC
goto b
}
h=cX
i=1
p=r
b: *_i32(a,uint32(e)+8)=999999999
switch bq{case 0:goto a0
case 1:goto a1
default:}
e1=Fn14858(m,l0,r,b,e+8)
a=m.M
aG=e1
w:if uint32(aG)<4{goto x
}
cY= *_i32(a,uint32(e)+8)
cZ=2
if base.I32_clz(cY)+aG<<(uint(cZ)%32)-31<=base.I32_clz(i)+h<<(uint(cZ)%32)-27{goto x
}
bD=aG
bE=cY
aL=r
a2:if uint32(aL)<uint32(O){B=aL
W=bD
X=bE
aC=aL
goto aN
}
u=bD
v=bE
k=aL
a:if uint32(v)<4{goto a3
}
if uint32(k)<=uint32(f){bb=u
bc=k
goto g
}
dr=k-(v+o)
a9=dr+3
fg=base.B2i32(uint32(a9)<uint32(c))
if uint32(a9)<uint32(c){goto a4
}
bF=o
a5:if uint32(a9)<uint32(c){goto a6
}
bG=d
a7:if uint32(bF+a9)<=uint32(bG){bb=u
bc=k
goto g
}
aM=k-1
ba=dr+bF+2
bH=u
a8:fh=int32(*_u8(a,uint32(aM)))
fi=int32(*_u8(a,uint32(ba)))
if fh!=fi{goto a9
}
ds=1
dt=aM-ds
du=bH+ds
if uint32(f)<uint32(aM){goto ba
}
bb:bb=du
bc=dt+1
g:bI=bb
w=bc
bJ=v-3
bK=ay
bc:H=w-f
I= *_i32(a,uint32(l1)+12)
if uint32(w)<=uint32(ax){goto bd
}
if uint32(f)<=uint32(ax){goto be
}
ap=f
bL=I
bf:if uint32(w)<=uint32(ap){goto h
}
dF=(w-ap)&7
if dF==0{goto bg
}
bM=bL
bN=ap
dG=dF
bh:fj=int32(*_u8(a,uint32(bN)))
*_u8(a,uint32(bM))=uint8(fj)
bO=1
dH=bM+bO
dI=bN+bO
dJ=dG-bO
if dJ!=0{bM=dH
bN=dI
dG=dJ
goto bh
}
dK=dH
dL=dI
bi:if 4294967288<uint32(ap-w){goto h
}
l=dK
n=dL
bj:fk=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(l))=uint8(fk)
dM=1
fl=int32(*_u8(a,uint32(n+dM)))
*_u8(a,uint32(l+dM))=uint8(fl)
dN=2
fm=int32(*_u8(a,uint32(n+dN)))
*_u8(a,uint32(l+dN))=uint8(fm)
dO=3
fn=int32(*_u8(a,uint32(n+dO)))
*_u8(a,uint32(l+dO))=uint8(fn)
dP=4
fo=int32(*_u8(a,uint32(n+dP)))
*_u8(a,uint32(l+dP))=uint8(fo)
dQ=5
fp=int32(*_u8(a,uint32(n+dQ)))
*_u8(a,uint32(l+dQ))=uint8(fp)
dR=6
fq=int32(*_u8(a,uint32(n+dR)))
*_u8(a,uint32(l+dR))=uint8(fq)
dS=7
fr=int32(*_u8(a,uint32(n+dS)))
*_u8(a,uint32(l+dS))=uint8(fr)
dT=8
dU=n+dT
if dU!=w{l=l+dT
n=dU
goto bj
}
h:fs= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=fs+H
bP= *_i32(a,uint32(l1)+4)
if uint32(H)<65536{J=bP
goto f
}
*_i32(a,uint32(l1)+36)=1
ft= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(bP-ft)>>3
J=bP
goto f
aJ:br=g
goto aK
aL:bs=eN
goto aM
aO:a3=L+(Y-aY)
goto aP
aQ:bt=N
goto aR
bk:C=int32(uint32(base.I32_ctz(cB^cC))>>3)
goto v
aS:a4=cz
goto aT
aU:cB= *_i32(a,uint32(aD))
cC= *_i32(a,uint32(s))
if cB!=cC{goto bk
}
Z=0
bl:cD=Z+(B+9)
if uint32(cA)<=uint32(cD){goto bm
}
cE=Z+4
cF= *_i32(a,uint32(Z+(a3+8)))
cG= *_i32(a,uint32(cD))
if cF==cG{Z=cE
goto bl
}
C=int32(uint32(base.I32_ctz(cG^cF))>>3)+cE
goto v
bm:cH=4
aE=aD+Z+cH
aa=s+Z+cH
goto aV
aW:eT=int32(*_u8(a,uint32(bu)))
eU=int32(*_u8(a,uint32(ab)))
cJ=ab+base.B2i32(eT==eU)
goto aX
aY:a5=s+C
cK=b-3
if uint32(cK)<=uint32(a5){goto bn
}
cL= *_i32(a,uint32(d))
cM= *_i32(a,uint32(a5))
if cL!=cM{goto bo
}
cN=4
cO=s+C
ac=0
bp:cP=cO+cN+ac
if uint32(cK)<=uint32(cP){goto bq
}
cQ=ac+4
cR= *_i32(a,uint32(ac+(d+cN)))
cS= *_i32(a,uint32(cP))
if cR==cS{ac=cQ
goto bp
}
bw=int32(uint32(base.I32_ctz(cR^cS))>>3)+cQ
y:bx=bw+C
goto aZ
bo:bw=int32(uint32(base.I32_ctz(cL^cM))>>3)
goto y
i:if uint32(ae)<uint32(b){goto br
}
cV=ae
bs:bw=cV-a5
goto y
z:if uint32(b-1)<=uint32(ad){bv=aF
ae=ad
goto i
}
eV=int32(*_u16(a,uint32(aF)))
eW=int32(*_u16(a,uint32(ad)))
if eV!=eW{bv=aF
ae=ad
goto i
}
cU=2
bv=aF+cU
ae=ad+cU
goto i
bn:aF=d
ad=a5
goto z
bq:cT=4
aF=d+ac+cT
ad=cO+ac+cT
goto z
br:eX=int32(*_u8(a,uint32(bv)))
eY=int32(*_u8(a,uint32(ae)))
cV=ae+base.B2i32(eX==eY)
goto bs
x:if uint32(O)<=uint32(r){u=h
v=i
k=p
goto a
}
D=B+2
af=D-bl
if 4294967292<uint32(af-c){F=h
G=i
am=p
goto c
}
e2=base.B2i32(uint32(af)<uint32(c))
if uint32(af)<uint32(c){goto bt
}
a6=af+o
bu:e3= *_i32(a,uint32(a6))
e4= *_i32(a,uint32(D))
if e3!=e4{F=h
G=i
am=p
goto c
}
t=B+6
aH=a6+4
if uint32(af)<uint32(c){goto bv
}
by=b
bw:c0=t+(by-aH)
if uint32(c0)<uint32(b){goto bx
}
a7=b
by:c1=a7-3
if uint32(t)<uint32(c1){goto bz
}
aI=aH
ah=t
bA:if uint32(a7-1)<=uint32(ah){bz=aI
ai=ah
goto A
}
e5=int32(*_u16(a,uint32(aI)))
e6=int32(*_u16(a,uint32(ah)))
if e5!=e6{bz=aI
ai=ah
goto A
}
c9=2
bz=aI+c9
ai=ah+c9
A:if uint32(ai)<uint32(a7){goto bB
}
da=ai
bC:E=da-t
B:if by==E+aH{goto bD
}
bC=E
bE:if 4294967291<uint32(bC){F=h
G=i
am=p
goto c
}
dn=2
do=bC+4
if do<<(uint(dn)%32)<=base.I32_clz(i)+h<<(uint(dn)%32)-30{F=h
G=i
am=p
goto c
}
F=do
G=1
am=D
c: *_i32(a,uint32(e)+4)=999999999
switch bq{case 0:goto bF
case 1:goto bG
default:}
ff=Fn14858(m,l0,D,b,e+4)
a=m.M
aK=ff
C:if uint32(aK)<4{u=F
v=G
k=am
goto a
}
dp= *_i32(a,uint32(e)+4)
dq=2
if base.I32_clz(dp)+aK<<(uint(dq)%32)-31<=base.I32_clz(G)+F<<(uint(dq)%32)-24{u=F
v=G
k=am
goto a
}
bD=aK
bE=dp
aL=D
goto a2
a1:e0=Fn14857(m,l0,r,b,e+8)
a=m.M
aG=e0
goto w
a0:eZ=Fn14856(m,l0,r,b,e+8)
a=m.M
aG=eZ
goto w
bt:a6=L+(af-aY)
goto bu
bv:by=N
goto bw
bH:E=int32(uint32(base.I32_ctz(c2^c3))>>3)
goto B
bx:a7=c0
goto by
bz:c2= *_i32(a,uint32(aH))
c3= *_i32(a,uint32(t))
if c2!=c3{goto bH
}
ag=0
bI:c4=ag+(B+10)
if uint32(c1)<=uint32(c4){goto bJ
}
c5=ag+4
c6= *_i32(a,uint32(ag+(a6+8)))
c7= *_i32(a,uint32(c4))
if c6==c7{ag=c5
goto bI
}
E=int32(uint32(base.I32_ctz(c7^c6))>>3)+c5
goto B
bJ:c8=4
aI=aH+ag+c8
ah=t+ag+c8
goto bA
bB:e7=int32(*_u8(a,uint32(bz)))
e8=int32(*_u8(a,uint32(ai)))
da=ai+base.B2i32(e7==e8)
goto bC
bD:a8=t+E
db=b-3
if uint32(db)<=uint32(a8){goto bK
}
dc= *_i32(a,uint32(d))
dd= *_i32(a,uint32(a8))
if dc!=dd{goto bL
}
de=4
df=t+E
aj=0
bM:dg=df+de+aj
if uint32(db)<=uint32(dg){goto bN
}
dh=aj+4
di= *_i32(a,uint32(aj+(d+de)))
dj= *_i32(a,uint32(dg))
if di==dj{aj=dh
goto bM
}
bB=int32(uint32(base.I32_ctz(di^dj))>>3)+dh
D:bC=bB+E
goto bE
bL:bB=int32(uint32(base.I32_ctz(dc^dd))>>3)
goto D
j:if uint32(al)<uint32(b){goto bO
}
dm=al
bP:bB=dm-a8
goto D
E:if uint32(b-1)<=uint32(ak){bA=aJ
al=ak
goto j
}
e9=int32(*_u16(a,uint32(aJ)))
fa=int32(*_u16(a,uint32(ak)))
if e9!=fa{bA=aJ
al=ak
goto j
}
dl=2
bA=aJ+dl
al=ak+dl
goto j
bK:aJ=d
ak=a8
goto E
bN:dk=4
aJ=d+aj+dk
ak=df+aj+dk
goto E
bO:fb=int32(*_u8(a,uint32(bA)))
fc=int32(*_u8(a,uint32(al)))
dm=al+base.B2i32(fb==fc)
goto bP
bG:fe=Fn14857(m,l0,D,b,e+4)
a=m.M
aK=fe
goto C
bF:fd=Fn14856(m,l0,D,b,e+4)
a=m.M
aK=fd
goto C
a3:bI=u
w=k
bJ=ay
bK=bk
goto bc
a4:bF=b7
goto a5
a6:bG=b2
goto a7
a9:bb=bH
bc=aM+1
goto g
ba:if uint32(bG)<uint32(ba){aM=dt
ba=ba-1
bH=du
goto a8
}
goto bb
F:fu= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=fu+H
fv= *_i32(a,uint32(l1)+4)
J=fv
goto f
bd:fM= *_i64(a,uint32(f))
fN= *_i64(a,uint32(f)+8)
*_i64(a,uint32(I)+8)=fN
*_i64(a,uint32(I))=fM
if uint32(H)<17{goto F
}
fO= *_i64(a,uint32(f)+16)
bd= *_i32(a,uint32(l1)+12)
fP= *_i64(a,uint32(f)+24)
*_i64(a,uint32(bd)+24)=fP
*_i64(a,uint32(bd)+16)=fO
if uint32(H)<33{goto F
}
aN=f+48
an=bd+32
bQ:dv=16
dw=aN-dv
fQ= *_i64(a,uint32(dw))
fR= *_i64(a,uint32(dw)+8)
*_i64(a,uint32(an)+8)=fR
*_i64(a,uint32(an))=fQ
fS= *_i64(a,uint32(aN))
fT= *_i64(a,uint32(aN)+8)
*_i64(a,uint32(an+24))=fT
*_i64(a,uint32(an+dv))=fS
dx=32
dy=an+dx
if uint32(dy)<uint32(bd+H){aN=aN+dx
an=dy
goto bQ
}
goto h
be:fU= *_i64(a,uint32(f))
fV= *_i64(a,uint32(f)+8)
*_i64(a,uint32(I)+8)=fV
*_i64(a,uint32(I))=fU
dz=ax-f
dA=I+dz
if 17<=uint32(dz){goto bR
}
bS:ap=ax
bL=dA
goto bf
bR:aO=f+32
ao=I+16
bT:dB=16
dC=aO-dB
fW= *_i64(a,uint32(dC))
fX= *_i64(a,uint32(dC)+8)
*_i64(a,uint32(ao)+8)=fX
*_i64(a,uint32(ao))=fW
fY= *_i64(a,uint32(aO))
fZ= *_i64(a,uint32(aO)+8)
*_i64(a,uint32(ao+24))=fZ
*_i64(a,uint32(ao+dB))=fY
dD=32
dE=ao+dD
if uint32(dE)<uint32(dA){aO=aO+dD
ao=dE
goto bT
}
goto bS
bg:dK=bL
dL=ap
goto bi
an: *_i32(a,uint32(l1)+36)=2
fw= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(J-fw)>>3
goto ao
ap: *_i32(a,uint32(l0)+220)=0
goto aq
ar:aU=be
aV=be
aW=bJ
aX=bK
goto d
bU:aU=j
aV=j
aW=bf
aX=aP
goto d
r:goto bU
at:dZ=b7
goto au
av:bV=N
goto aw
bV:K=int32(uint32(base.I32_ctz(d3^d4))>>3)
goto t
ax:bg=d1
goto ay
az:d3= *_i32(a,uint32(aR))
d4= *_i32(a,uint32(x))
if d3!=d4{goto bV
}
ev=8
aq=0
bW:d5=aq+(j+ev)
if uint32(d2)<=uint32(d5){goto bX
}
d6=aq+4
d7= *_i32(a,uint32(aq+(bU+ev)))
d8= *_i32(a,uint32(d5))
if d7==d8{aq=d6
goto bW
}
K=int32(uint32(base.I32_ctz(d8^d7))>>3)+d6
goto t
bX:d9=4
aS=aR+aq+d9
ar=x+aq+d9
goto aA
aB:fD=int32(*_u8(a,uint32(bW)))
fE=int32(*_u8(a,uint32(as)))
eb=as+base.B2i32(fD==fE)
goto aC
aD:bh=x+K
ec=b-3
if uint32(ec)<=uint32(bh){goto bY
}
ed= *_i32(a,uint32(d))
ee= *_i32(a,uint32(bh))
if ed!=ee{goto bZ
}
ef=4
eg=x+K
at=0
b0:eh=eg+ef+at
if uint32(ec)<=uint32(eh){goto b1
}
ei=at+4
ej= *_i32(a,uint32(at+(d+ef)))
ek= *_i32(a,uint32(eh))
if ej==ek{at=ei
goto b0
}
bY=int32(uint32(base.I32_ctz(ej^ek))>>3)+ei
G:bZ=bY+K
goto aE
bZ:bY=int32(uint32(base.I32_ctz(ed^ee))>>3)
goto G
k:if uint32(av)<uint32(b){goto b2
}
en=av
b3:bY=en-bh
goto G
H:if uint32(b-1)<=uint32(au){bX=aT
av=au
goto k
}
fF=int32(*_u16(a,uint32(aT)))
fG=int32(*_u16(a,uint32(au)))
if fF!=fG{bX=aT
av=au
goto k
}
em=2
bX=aT+em
av=au+em
goto k
bY:aT=d
au=bh
goto H
b1:el=4
aT=d+at+el
au=eg+at+el
goto H
b2:fH=int32(*_u8(a,uint32(bX)))
fI=int32(*_u8(a,uint32(av)))
en=av+base.B2i32(fH==fI)
goto b3
aF:f0= *_i64(a,uint32(j))
eo= *_i32(a,uint32(l1)+12)
f1= *_i64(a,uint32(j)+8)
*_i64(a,uint32(eo)+8)=f1
*_i64(a,uint32(eo))=f0
fJ= *_i32(a,uint32(l1)+4)
aw=fJ
goto aG
aH: *_i32(a,uint32(l1)+36)=2
fL= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aw-fL)>>3
goto aI
}
func Fn14901(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ew,e,b0,b1,b,o,c,d,bj,L,ex,b2,N,b3,b4,b5 int32
var b6,O,ax,aY,b7,f,g,ay,bk,b8,b9,ca,bl,P,ey,aZ int32
var ez,eA,q,az,bm,cb,a0,cc,cd,ce,Q,cf,cg,ch,ci,cj int32
var aA,R,eB,eC,ck,bn,S,eD,eE,cl,y,a1,cm,cn,co,cp int32
var cq,T,cr,cs,ct,cu,cv,aB,U,eF,eG,cw,bo,V,eH,eI int32
var cx,bp,cy,z,bq,eJ,eK,eL,A,eM,a2,br,eN,bs,B,W int32
var X,aC,r,Y,eO,a3,eP,eQ,s,aD,bt,cz,a4,cA,cB,cC int32
var Z,cD,cE,cF,cG,cH,aE,aa,eR,eS,cI,bu,ab,eT,eU,cJ int32
var C,a5,cK,cL,cM,cN,cO,ac,cP,cQ,cR,cS,cT,aF,ad,eV int32
var eW,cU,bv,ae,eX,eY,cV,bw,bx,cW,cX,h,i,p,eZ,e0 int32
var e1,aG,cY,cZ,D,af,e2,a6,e3,e4,t,aH,by,c0,a7,c1 int32
var c2,c3,ag,c4,c5,c6,c7,c8,aI,ah,e5,e6,c9,bz,ai,e7 int32
var e8,da,E,a8,db,dc,dd,de,df,aj,dg,dh,di,dj,dk,aJ int32
var ak,e9,fa,dl,bA,al,fb,fc,dm,bB,bC,dn,do,F,G,am int32
var fd,fe,ff,aK,dp,dq,bD,bE,aL,u,v,k,dr,a9,fg,bF int32
var bG,aM,ba,bH,fh,fi,ds,dt,du,bb,bc,bI,w,bJ,bK,H int32
var I,bd,aN,an,dv,dw,dx,dy,dz,dA,aO,ao,dB,dC,dD,dE int32
var ap,bL,dF,bM,bN,dG,fj,bO,dH,dI,dJ,dK,dL,l,n,fk int32
var dM,fl,dN,fm,dO,fn,dP,fo,dQ,fp,dR,fq,dS,fr,dT,dU int32
var fs,bP,ft,fu,fv,dV,J,dW,fw,dX,be,fx,j,bQ,dY,bR int32
var aP,bS,bf,bT,aQ,fy,dZ,bU,fz,fA,d0,x,aR,bV,d1,bg int32
var d2,d3,d4,aq,d5,d6,d7,d8,d9,aS,ar,fB,fC,ea,bW,as int32
var fD,fE,eb,K,bh,ec,ed,ee,ef,eg,at,eh,ei,ej,ek,el int32
var aT,au,fF,fG,em,bX,av,fH,fI,en,bY,bZ,eo,fJ,aw,ep int32
var fK,eq,fL,er,bi,aU,aV,aW,aX,es,et,eu,ev int32
var fM,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW,fX,fY,fZ,f0,f1 int64
_,_,_,_,_,_=ey,eM,eO,e2,fg,fy
ew=m.G0
e=ew-16
m.G0=e
b0= *_i32(a,uint32(l2)+4)
b1= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
b=l3+l4
o= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0)+12)
d=o+c
bj= *_i32(a,uint32(l0)+180)
L= *_i32(a,uint32(bj)+4)
ex= *_i32(a,uint32(bj)+12)
b2=L+ex
N= *_i32(a,uint32(bj))
b3=base.B2i32(l3-d==b2-N)
if b3<l4-8{goto I
}
es=l3
et=b1
eu=b0
J: *_i32(a,uint32(l2)+4)=eu
*_i32(a,uint32(l2))=et
m.G0=e+16
return b-es
I:b4=4
b5= *_i32(a,uint32(l0)+200)
if uint32(b5)<=uint32(b4){goto K
}
b6=b5
L:O=b-8
ax=b-32
aY=L-N+c
b7=L-aY
f=l3
g=l3+b3
ay=b1
bk=b0
M:b8=1
b9=g+b8
ca=0
bl=ay+o
P=g-bl+b8
if 4294967292<uint32(P-c){z=ca
goto l
}
ey=base.B2i32(uint32(P)<uint32(c))
if uint32(P)<uint32(c){goto N
}
aZ=P+o
O:ez= *_i32(a,uint32(aZ))
eA= *_i32(a,uint32(b9))
if ez!=eA{z=ca
goto l
}
q=g+5
az=aZ+4
if uint32(P)<uint32(c){goto P
}
bm=b
Q:cb=q+(bm-az)
if uint32(cb)<uint32(b){goto R
}
a0=b
S:cc=a0-3
if uint32(q)<uint32(cc){goto T
}
aA=az
R=q
U:if uint32(a0-1)<=uint32(R){bn=aA
S=R
goto m
}
eB=int32(*_u16(a,uint32(aA)))
eC=int32(*_u16(a,uint32(R)))
if eB!=eC{bn=aA
S=R
goto m
}
ck=2
bn=aA+ck
S=R+ck
m:if uint32(S)<uint32(a0){goto V
}
cl=S
W:y=cl-q
n:if bm==y+az{goto X
}
cy=y
Y:z=cy+4
l: *_i32(a,uint32(e)+12)=999999999
bq=b6-4
switch bq{case 0:goto Z
case 1:goto aa
default:}
eL=Fn14862(m,l0,g,b,e+12)
a=m.M
A=eL
o:eM=base.B2i32(uint32(z)<uint32(A))
if uint32(z)<uint32(A){goto ab
}
a2=z
ac:if 4<=uint32(a2){goto ad
}
dV=g-f
*_i32(a,uint32(l0)+220)=base.B2i32(2047<uint32(dV))
aU=f
aV=g+int32(uint32(dV)>>8)+1
aW=ay
aX=bk
d:if uint32(aV)<uint32(O){f=aU
g=aV
ay=aW
bk=aX
goto M
}
es=aU
et=aW
eu=aX
goto J
K:b6=b4
goto L
N:aZ=L+(P-aY)
goto O
P:bm=N
goto Q
ae:y=int32(uint32(base.I32_ctz(cd^ce))>>3)
goto n
R:a0=cb
goto S
T:cd= *_i32(a,uint32(az))
ce= *_i32(a,uint32(q))
if cd!=ce{goto ae
}
Q=0
af:cf=Q+(g+9)
if uint32(cc)<=uint32(cf){goto ag
}
cg=Q+4
ch= *_i32(a,uint32(Q+(aZ+8)))
ci= *_i32(a,uint32(cf))
if ch==ci{Q=cg
goto af
}
y=int32(uint32(base.I32_ctz(ci^ch))>>3)+cg
goto n
ag:cj=4
aA=az+Q+cj
R=q+Q+cj
goto U
V:eD=int32(*_u8(a,uint32(bn)))
eE=int32(*_u8(a,uint32(S)))
cl=S+base.B2i32(eD==eE)
goto W
X:a1=q+y
cm=b-3
if uint32(cm)<=uint32(a1){goto ah
}
cn= *_i32(a,uint32(d))
co= *_i32(a,uint32(a1))
if cn!=co{goto ai
}
cp=4
cq=q+y
T=0
aj:cr=cq+cp+T
if uint32(cm)<=uint32(cr){goto ak
}
cs=T+4
ct= *_i32(a,uint32(T+(d+cp)))
cu= *_i32(a,uint32(cr))
if ct==cu{T=cs
goto aj
}
bp=int32(uint32(base.I32_ctz(ct^cu))>>3)+cs
p:cy=bp+y
goto Y
ai:bp=int32(uint32(base.I32_ctz(cn^co))>>3)
goto p
e:if uint32(V)<uint32(b){goto al
}
cx=V
am:bp=cx-a1
goto p
q:if uint32(b-1)<=uint32(U){bo=aB
V=U
goto e
}
eF=int32(*_u16(a,uint32(aB)))
eG=int32(*_u16(a,uint32(U)))
if eF!=eG{bo=aB
V=U
goto e
}
cw=2
bo=aB+cw
V=U+cw
goto e
ah:aB=d
U=a1
goto q
ak:cv=4
aB=d+T+cv
U=cq+T+cv
goto q
al:eH=int32(*_u8(a,uint32(bo)))
eI=int32(*_u8(a,uint32(V)))
cx=V+base.B2i32(eH==eI)
goto am
f: *_i32(a,uint32(J))=v
*_u16(a,uint32(J)+4)=uint16(H)
dW=bI-3
if 65536<=uint32(dW){goto an
}
ao: *_u16(a,uint32(J)+6)=uint16(dW)
dX=J+8
*_i32(a,uint32(l1)+4)=dX
be=bI+w
fx= *_i32(a,uint32(l0)+220)
if fx!=0{goto ap
}
aq:if uint32(O)<uint32(be){goto ar
}
bQ=be
bR=dX
bS=bK
bT=bJ
j=bQ
dY=bR
aP=bS
bf=bT
as:aQ=j-(aP+o)
if 4294967292<uint32(aQ-c){goto r
}
fy=base.B2i32(uint32(aQ)<uint32(c))
if uint32(aQ)<uint32(c){goto at
}
dZ=o
au:bU=dZ+aQ
fz= *_i32(a,uint32(bU))
fA= *_i32(a,uint32(j))
if fz!=fA{goto r
}
d0=4
x=j+d0
aR=bU+d0
if uint32(aQ)<uint32(c){goto av
}
bV=b
aw:d1=x+(bV-aR)
if uint32(d1)<uint32(b){goto ax
}
bg=b
ay:d2=bg-3
if uint32(x)<uint32(d2){goto az
}
aS=aR
ar=x
aA:if uint32(bg-1)<=uint32(ar){bW=aS
as=ar
goto s
}
fB=int32(*_u16(a,uint32(aS)))
fC=int32(*_u16(a,uint32(ar)))
if fB!=fC{bW=aS
as=ar
goto s
}
ea=2
bW=aS+ea
as=ar+ea
s:if uint32(as)<uint32(bg){goto aB
}
eb=as
aC:K=eb-x
t:if bV==K+aR{goto aD
}
bZ=K
aE:if uint32(j)<=uint32(ax){goto aF
}
aw=dY
aG:ep=1
*_i32(a,uint32(aw))=ep
fK=0
*_u16(a,uint32(aw)+4)=uint16(fK)
eq=bZ+ep
if 65536<=uint32(eq){goto aH
}
aI: *_u16(a,uint32(aw)+6)=uint16(eq)
er=aw+8
*_i32(a,uint32(l1)+4)=er
bi=j+bZ+4
if uint32(bi)<=uint32(O){bQ=bi
bR=er
bS=bf
bT=aP
j=bQ
dY=bR
aP=bS
bf=bT
goto as
}
aU=bi
aV=bi
aW=aP
aX=bf
goto d
aa:eK=Fn14861(m,l0,g,b,e+12)
a=m.M
A=eK
goto o
Z:eJ=Fn14860(m,l0,g,b,e+12)
a=m.M
A=eJ
goto o
ab:a2=A
goto ac
ad:if uint32(z)<uint32(A){goto aJ
}
br=b9
aK:eN= *_i32(a,uint32(e)+12)
if uint32(z)<uint32(A){goto aL
}
bs=1
aM:if uint32(O)<=uint32(g){u=a2
v=bs
k=br
goto a
}
B=g
W=a2
X=bs
aC=br
aN:r=B+1
Y=r-bl
if 4294967292<uint32(Y-c){h=W
i=X
p=aC
goto b
}
eO=base.B2i32(uint32(Y)<uint32(c))
if uint32(Y)<uint32(c){goto aO
}
a3=Y+o
aP:eP= *_i32(a,uint32(a3))
eQ= *_i32(a,uint32(r))
if eP!=eQ{h=W
i=X
p=aC
goto b
}
s=B+5
aD=a3+4
if uint32(Y)<uint32(c){goto aQ
}
bt=b
aR:cz=s+(bt-aD)
if uint32(cz)<uint32(b){goto aS
}
a4=b
aT:cA=a4-3
if uint32(s)<uint32(cA){goto aU
}
aE=aD
aa=s
aV:if uint32(a4-1)<=uint32(aa){bu=aE
ab=aa
goto u
}
eR=int32(*_u16(a,uint32(aE)))
eS=int32(*_u16(a,uint32(aa)))
if eR!=eS{bu=aE
ab=aa
goto u
}
cI=2
bu=aE+cI
ab=aa+cI
u:if uint32(ab)<uint32(a4){goto aW
}
cJ=ab
aX:C=cJ-s
v:if bt==C+aD{goto aY
}
bx=C
aZ:if 4294967291<uint32(bx){h=W
i=X
p=aC
goto b
}
cW=3
cX=bx+4
if cX*cW<=base.I32_clz(X)+W*cW-30{h=W
i=X
p=aC
goto b
}
h=cX
i=1
p=r
b: *_i32(a,uint32(e)+8)=999999999
switch bq{case 0:goto a0
case 1:goto a1
default:}
e1=Fn14862(m,l0,r,b,e+8)
a=m.M
aG=e1
w:if uint32(aG)<4{goto x
}
cY= *_i32(a,uint32(e)+8)
cZ=2
if base.I32_clz(cY)+aG<<(uint(cZ)%32)-31<=base.I32_clz(i)+h<<(uint(cZ)%32)-27{goto x
}
bD=aG
bE=cY
aL=r
a2:if uint32(aL)<uint32(O){B=aL
W=bD
X=bE
aC=aL
goto aN
}
u=bD
v=bE
k=aL
a:if uint32(v)<4{goto a3
}
if uint32(k)<=uint32(f){bb=u
bc=k
goto g
}
dr=k-(v+o)
a9=dr+3
fg=base.B2i32(uint32(a9)<uint32(c))
if uint32(a9)<uint32(c){goto a4
}
bF=o
a5:if uint32(a9)<uint32(c){goto a6
}
bG=d
a7:if uint32(bF+a9)<=uint32(bG){bb=u
bc=k
goto g
}
aM=k-1
ba=dr+bF+2
bH=u
a8:fh=int32(*_u8(a,uint32(aM)))
fi=int32(*_u8(a,uint32(ba)))
if fh!=fi{goto a9
}
ds=1
dt=aM-ds
du=bH+ds
if uint32(f)<uint32(aM){goto ba
}
bb:bb=du
bc=dt+1
g:bI=bb
w=bc
bJ=v-3
bK=ay
bc:H=w-f
I= *_i32(a,uint32(l1)+12)
if uint32(w)<=uint32(ax){goto bd
}
if uint32(f)<=uint32(ax){goto be
}
ap=f
bL=I
bf:if uint32(w)<=uint32(ap){goto h
}
dF=(w-ap)&7
if dF==0{goto bg
}
bM=bL
bN=ap
dG=dF
bh:fj=int32(*_u8(a,uint32(bN)))
*_u8(a,uint32(bM))=uint8(fj)
bO=1
dH=bM+bO
dI=bN+bO
dJ=dG-bO
if dJ!=0{bM=dH
bN=dI
dG=dJ
goto bh
}
dK=dH
dL=dI
bi:if 4294967288<uint32(ap-w){goto h
}
l=dK
n=dL
bj:fk=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(l))=uint8(fk)
dM=1
fl=int32(*_u8(a,uint32(n+dM)))
*_u8(a,uint32(l+dM))=uint8(fl)
dN=2
fm=int32(*_u8(a,uint32(n+dN)))
*_u8(a,uint32(l+dN))=uint8(fm)
dO=3
fn=int32(*_u8(a,uint32(n+dO)))
*_u8(a,uint32(l+dO))=uint8(fn)
dP=4
fo=int32(*_u8(a,uint32(n+dP)))
*_u8(a,uint32(l+dP))=uint8(fo)
dQ=5
fp=int32(*_u8(a,uint32(n+dQ)))
*_u8(a,uint32(l+dQ))=uint8(fp)
dR=6
fq=int32(*_u8(a,uint32(n+dR)))
*_u8(a,uint32(l+dR))=uint8(fq)
dS=7
fr=int32(*_u8(a,uint32(n+dS)))
*_u8(a,uint32(l+dS))=uint8(fr)
dT=8
dU=n+dT
if dU!=w{l=l+dT
n=dU
goto bj
}
h:fs= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=fs+H
bP= *_i32(a,uint32(l1)+4)
if uint32(H)<65536{J=bP
goto f
}
*_i32(a,uint32(l1)+36)=1
ft= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(bP-ft)>>3
J=bP
goto f
aJ:br=g
goto aK
aL:bs=eN
goto aM
aO:a3=L+(Y-aY)
goto aP
aQ:bt=N
goto aR
bk:C=int32(uint32(base.I32_ctz(cB^cC))>>3)
goto v
aS:a4=cz
goto aT
aU:cB= *_i32(a,uint32(aD))
cC= *_i32(a,uint32(s))
if cB!=cC{goto bk
}
Z=0
bl:cD=Z+(B+9)
if uint32(cA)<=uint32(cD){goto bm
}
cE=Z+4
cF= *_i32(a,uint32(Z+(a3+8)))
cG= *_i32(a,uint32(cD))
if cF==cG{Z=cE
goto bl
}
C=int32(uint32(base.I32_ctz(cG^cF))>>3)+cE
goto v
bm:cH=4
aE=aD+Z+cH
aa=s+Z+cH
goto aV
aW:eT=int32(*_u8(a,uint32(bu)))
eU=int32(*_u8(a,uint32(ab)))
cJ=ab+base.B2i32(eT==eU)
goto aX
aY:a5=s+C
cK=b-3
if uint32(cK)<=uint32(a5){goto bn
}
cL= *_i32(a,uint32(d))
cM= *_i32(a,uint32(a5))
if cL!=cM{goto bo
}
cN=4
cO=s+C
ac=0
bp:cP=cO+cN+ac
if uint32(cK)<=uint32(cP){goto bq
}
cQ=ac+4
cR= *_i32(a,uint32(ac+(d+cN)))
cS= *_i32(a,uint32(cP))
if cR==cS{ac=cQ
goto bp
}
bw=int32(uint32(base.I32_ctz(cR^cS))>>3)+cQ
y:bx=bw+C
goto aZ
bo:bw=int32(uint32(base.I32_ctz(cL^cM))>>3)
goto y
i:if uint32(ae)<uint32(b){goto br
}
cV=ae
bs:bw=cV-a5
goto y
z:if uint32(b-1)<=uint32(ad){bv=aF
ae=ad
goto i
}
eV=int32(*_u16(a,uint32(aF)))
eW=int32(*_u16(a,uint32(ad)))
if eV!=eW{bv=aF
ae=ad
goto i
}
cU=2
bv=aF+cU
ae=ad+cU
goto i
bn:aF=d
ad=a5
goto z
bq:cT=4
aF=d+ac+cT
ad=cO+ac+cT
goto z
br:eX=int32(*_u8(a,uint32(bv)))
eY=int32(*_u8(a,uint32(ae)))
cV=ae+base.B2i32(eX==eY)
goto bs
x:if uint32(O)<=uint32(r){u=h
v=i
k=p
goto a
}
D=B+2
af=D-bl
if 4294967292<uint32(af-c){F=h
G=i
am=p
goto c
}
e2=base.B2i32(uint32(af)<uint32(c))
if uint32(af)<uint32(c){goto bt
}
a6=af+o
bu:e3= *_i32(a,uint32(a6))
e4= *_i32(a,uint32(D))
if e3!=e4{F=h
G=i
am=p
goto c
}
t=B+6
aH=a6+4
if uint32(af)<uint32(c){goto bv
}
by=b
bw:c0=t+(by-aH)
if uint32(c0)<uint32(b){goto bx
}
a7=b
by:c1=a7-3
if uint32(t)<uint32(c1){goto bz
}
aI=aH
ah=t
bA:if uint32(a7-1)<=uint32(ah){bz=aI
ai=ah
goto A
}
e5=int32(*_u16(a,uint32(aI)))
e6=int32(*_u16(a,uint32(ah)))
if e5!=e6{bz=aI
ai=ah
goto A
}
c9=2
bz=aI+c9
ai=ah+c9
A:if uint32(ai)<uint32(a7){goto bB
}
da=ai
bC:E=da-t
B:if by==E+aH{goto bD
}
bC=E
bE:if 4294967291<uint32(bC){F=h
G=i
am=p
goto c
}
dn=2
do=bC+4
if do<<(uint(dn)%32)<=base.I32_clz(i)+h<<(uint(dn)%32)-30{F=h
G=i
am=p
goto c
}
F=do
G=1
am=D
c: *_i32(a,uint32(e)+4)=999999999
switch bq{case 0:goto bF
case 1:goto bG
default:}
ff=Fn14862(m,l0,D,b,e+4)
a=m.M
aK=ff
C:if uint32(aK)<4{u=F
v=G
k=am
goto a
}
dp= *_i32(a,uint32(e)+4)
dq=2
if base.I32_clz(dp)+aK<<(uint(dq)%32)-31<=base.I32_clz(G)+F<<(uint(dq)%32)-24{u=F
v=G
k=am
goto a
}
bD=aK
bE=dp
aL=D
goto a2
a1:e0=Fn14861(m,l0,r,b,e+8)
a=m.M
aG=e0
goto w
a0:eZ=Fn14860(m,l0,r,b,e+8)
a=m.M
aG=eZ
goto w
bt:a6=L+(af-aY)
goto bu
bv:by=N
goto bw
bH:E=int32(uint32(base.I32_ctz(c2^c3))>>3)
goto B
bx:a7=c0
goto by
bz:c2= *_i32(a,uint32(aH))
c3= *_i32(a,uint32(t))
if c2!=c3{goto bH
}
ag=0
bI:c4=ag+(B+10)
if uint32(c1)<=uint32(c4){goto bJ
}
c5=ag+4
c6= *_i32(a,uint32(ag+(a6+8)))
c7= *_i32(a,uint32(c4))
if c6==c7{ag=c5
goto bI
}
E=int32(uint32(base.I32_ctz(c7^c6))>>3)+c5
goto B
bJ:c8=4
aI=aH+ag+c8
ah=t+ag+c8
goto bA
bB:e7=int32(*_u8(a,uint32(bz)))
e8=int32(*_u8(a,uint32(ai)))
da=ai+base.B2i32(e7==e8)
goto bC
bD:a8=t+E
db=b-3
if uint32(db)<=uint32(a8){goto bK
}
dc= *_i32(a,uint32(d))
dd= *_i32(a,uint32(a8))
if dc!=dd{goto bL
}
de=4
df=t+E
aj=0
bM:dg=df+de+aj
if uint32(db)<=uint32(dg){goto bN
}
dh=aj+4
di= *_i32(a,uint32(aj+(d+de)))
dj= *_i32(a,uint32(dg))
if di==dj{aj=dh
goto bM
}
bB=int32(uint32(base.I32_ctz(di^dj))>>3)+dh
D:bC=bB+E
goto bE
bL:bB=int32(uint32(base.I32_ctz(dc^dd))>>3)
goto D
j:if uint32(al)<uint32(b){goto bO
}
dm=al
bP:bB=dm-a8
goto D
E:if uint32(b-1)<=uint32(ak){bA=aJ
al=ak
goto j
}
e9=int32(*_u16(a,uint32(aJ)))
fa=int32(*_u16(a,uint32(ak)))
if e9!=fa{bA=aJ
al=ak
goto j
}
dl=2
bA=aJ+dl
al=ak+dl
goto j
bK:aJ=d
ak=a8
goto E
bN:dk=4
aJ=d+aj+dk
ak=df+aj+dk
goto E
bO:fb=int32(*_u8(a,uint32(bA)))
fc=int32(*_u8(a,uint32(al)))
dm=al+base.B2i32(fb==fc)
goto bP
bG:fe=Fn14861(m,l0,D,b,e+4)
a=m.M
aK=fe
goto C
bF:fd=Fn14860(m,l0,D,b,e+4)
a=m.M
aK=fd
goto C
a3:bI=u
w=k
bJ=ay
bK=bk
goto bc
a4:bF=b7
goto a5
a6:bG=b2
goto a7
a9:bb=bH
bc=aM+1
goto g
ba:if uint32(bG)<uint32(ba){aM=dt
ba=ba-1
bH=du
goto a8
}
goto bb
F:fu= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=fu+H
fv= *_i32(a,uint32(l1)+4)
J=fv
goto f
bd:fM= *_i64(a,uint32(f))
fN= *_i64(a,uint32(f)+8)
*_i64(a,uint32(I)+8)=fN
*_i64(a,uint32(I))=fM
if uint32(H)<17{goto F
}
fO= *_i64(a,uint32(f)+16)
bd= *_i32(a,uint32(l1)+12)
fP= *_i64(a,uint32(f)+24)
*_i64(a,uint32(bd)+24)=fP
*_i64(a,uint32(bd)+16)=fO
if uint32(H)<33{goto F
}
aN=f+48
an=bd+32
bQ:dv=16
dw=aN-dv
fQ= *_i64(a,uint32(dw))
fR= *_i64(a,uint32(dw)+8)
*_i64(a,uint32(an)+8)=fR
*_i64(a,uint32(an))=fQ
fS= *_i64(a,uint32(aN))
fT= *_i64(a,uint32(aN)+8)
*_i64(a,uint32(an+24))=fT
*_i64(a,uint32(an+dv))=fS
dx=32
dy=an+dx
if uint32(dy)<uint32(bd+H){aN=aN+dx
an=dy
goto bQ
}
goto h
be:fU= *_i64(a,uint32(f))
fV= *_i64(a,uint32(f)+8)
*_i64(a,uint32(I)+8)=fV
*_i64(a,uint32(I))=fU
dz=ax-f
dA=I+dz
if 17<=uint32(dz){goto bR
}
bS:ap=ax
bL=dA
goto bf
bR:aO=f+32
ao=I+16
bT:dB=16
dC=aO-dB
fW= *_i64(a,uint32(dC))
fX= *_i64(a,uint32(dC)+8)
*_i64(a,uint32(ao)+8)=fX
*_i64(a,uint32(ao))=fW
fY= *_i64(a,uint32(aO))
fZ= *_i64(a,uint32(aO)+8)
*_i64(a,uint32(ao+24))=fZ
*_i64(a,uint32(ao+dB))=fY
dD=32
dE=ao+dD
if uint32(dE)<uint32(dA){aO=aO+dD
ao=dE
goto bT
}
goto bS
bg:dK=bL
dL=ap
goto bi
an: *_i32(a,uint32(l1)+36)=2
fw= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(J-fw)>>3
goto ao
ap: *_i32(a,uint32(l0)+220)=0
goto aq
ar:aU=be
aV=be
aW=bJ
aX=bK
goto d
bU:aU=j
aV=j
aW=bf
aX=aP
goto d
r:goto bU
at:dZ=b7
goto au
av:bV=N
goto aw
bV:K=int32(uint32(base.I32_ctz(d3^d4))>>3)
goto t
ax:bg=d1
goto ay
az:d3= *_i32(a,uint32(aR))
d4= *_i32(a,uint32(x))
if d3!=d4{goto bV
}
ev=8
aq=0
bW:d5=aq+(j+ev)
if uint32(d2)<=uint32(d5){goto bX
}
d6=aq+4
d7= *_i32(a,uint32(aq+(bU+ev)))
d8= *_i32(a,uint32(d5))
if d7==d8{aq=d6
goto bW
}
K=int32(uint32(base.I32_ctz(d8^d7))>>3)+d6
goto t
bX:d9=4
aS=aR+aq+d9
ar=x+aq+d9
goto aA
aB:fD=int32(*_u8(a,uint32(bW)))
fE=int32(*_u8(a,uint32(as)))
eb=as+base.B2i32(fD==fE)
goto aC
aD:bh=x+K
ec=b-3
if uint32(ec)<=uint32(bh){goto bY
}
ed= *_i32(a,uint32(d))
ee= *_i32(a,uint32(bh))
if ed!=ee{goto bZ
}
ef=4
eg=x+K
at=0
b0:eh=eg+ef+at
if uint32(ec)<=uint32(eh){goto b1
}
ei=at+4
ej= *_i32(a,uint32(at+(d+ef)))
ek= *_i32(a,uint32(eh))
if ej==ek{at=ei
goto b0
}
bY=int32(uint32(base.I32_ctz(ej^ek))>>3)+ei
G:bZ=bY+K
goto aE
bZ:bY=int32(uint32(base.I32_ctz(ed^ee))>>3)
goto G
k:if uint32(av)<uint32(b){goto b2
}
en=av
b3:bY=en-bh
goto G
H:if uint32(b-1)<=uint32(au){bX=aT
av=au
goto k
}
fF=int32(*_u16(a,uint32(aT)))
fG=int32(*_u16(a,uint32(au)))
if fF!=fG{bX=aT
av=au
goto k
}
em=2
bX=aT+em
av=au+em
goto k
bY:aT=d
au=bh
goto H
b1:el=4
aT=d+at+el
au=eg+at+el
goto H
b2:fH=int32(*_u8(a,uint32(bX)))
fI=int32(*_u8(a,uint32(av)))
en=av+base.B2i32(fH==fI)
goto b3
aF:f0= *_i64(a,uint32(j))
eo= *_i32(a,uint32(l1)+12)
f1= *_i64(a,uint32(j)+8)
*_i64(a,uint32(eo)+8)=f1
*_i64(a,uint32(eo))=f0
fJ= *_i32(a,uint32(l1)+4)
aw=fJ
goto aG
aH: *_i32(a,uint32(l1)+36)=2
fL= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aw-fL)>>3
goto aI
}
func Fn14909(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var it,h,dK,dL,b,q,d,g,bT,V,iu,dM,W,dN,dO,dP int32
var dQ,X,aP,bg,dR,i,c,aQ,bU,dS,dT,dU,bV,Y,iv,bh int32
var iw,ix,s,aR,bW,dV,bi,dW,dX,dY,Z,dZ,d0,d1,d2,d3 int32
var aS,aa,iy,iz,d4,bX,ab,iA,iB,d5,z,bj,d6,d7,d8,d9 int32
var ea,ac,eb,ec,ed,ee,ef,aT,ad,iC,iD,eg,bY,ae,iE,iF int32
var eh,bZ,ei,A,b0,bk,B,b1,b2,b3,iG,ej,b4,b5,b6,iH int32
var b7,iI,ek,iJ,el,em,en,af,eo,iK,ep,b8,eq,iL,er,es int32
var bl,iM,et,iN,eu,ev,ew,iO,ex,bm,C,b9,ca,cb,iP,ey int32
var cc,cd,ce,iQ,ez,iR,eA,eB,eC,ag,eD,cf,eE,iS,eF,eG int32
var bn,eH,iT,eI,eJ,eK,iU,eL,bo,D,cg,ch,ci,iV,eM,cj int32
var ck,cl,iW,eN,iX,eO,eP,eQ,ah,eR,cm,eS,iY,eT,eU,bp int32
var eV,iZ,eW,eX,eY,i0,eZ,E,i1,bq,cn,i2,co,F,ai,aj int32
var aU,e,ak,i3,br,i4,i5,t,aV,cp,e0,bs,e1,e2,e3,al int32
var e4,e5,e6,e7,e8,aW,am,i6,i7,e9,cq,an,i8,i9,fa,G int32
var bt,fb,fc,fd,fe,ff,ao,fg,fh,fi,fj,fk,aX,ap,ja,jb int32
var fl,cr,aq,jc,jd,fm,cs,ct,fn,fo,j,k,r,bu,H,cu int32
var cv,cw,je,fp,cx,cy,cz,jf,cA,jg,fq,jh,fr,fs,ft,ar int32
var fu,ji,fv,cB,fw,jj,fx,fy,bv,jk,fz,jl,fA,fB,fC,jm int32
var fD,bw,I,cC,cD,cE,jn,fE,cF,cG,cH,jo,fF,jp,fG,fH int32
var fI,as,fJ,cI,fK,jq,fL,fM,bx,fN,jr,fO,fP,fQ,js,fR int32
var by,J,cJ,cK,cL,jt,fS,cM,cN,cO,ju,fT,jv,fU,fV,fW int32
var at,fX,cP,fY,jw,fZ,f0,bz,f1,jx,f2,f3,f4,jy,f5,aY int32
var f6,f7,f,au,jz,bA,jA,jB,u,aZ,cQ,f8,bB,f9,ga,gb int32
var av,gc,gd,ge,gf,gg,a0,aw,jC,jD,gh,cR,ax,jE,jF,gi int32
var K,bC,gj,gk,gl,gm,gn,ay,gp,gq,gr,gs,gt,a1,az,jG int32
var jH,gu,cS,aA,jI,jJ,gv,cT,cU,gw,gx,L,N,aB,bD,O int32
var cV,cW,cX,jK,gy,cY,cZ,c0,jL,c1,jM,gz,jN,gA,gB,gC int32
var aC,gD,jO,gE,c2,gF,jP,gG,gH,bE,jQ,gI,jR,gJ,gK,gL int32
var jS,gM,bF,P,c3,c4,c5,jT,gN,c6,c7,c8,jU,gO,jV,gP int32
var gQ,gR,aD,gS,c9,gT,jW,gU,gV,bG,gW,jX,gX,gY,gZ,jY int32
var g0,bH,Q,da,db,dc,jZ,g1,dd,de,df,j0,g2,j1,g3,g4 int32
var g5,aE,g6,dg,g7,j2,g8,g9,bI,ha,j3,hb,hc,hd,j4,he int32
var a2,hf,hg,dh,di,a3,v,w,n,hh,bJ,j5,dj,dk,a4,bK int32
var dl,j6,j7,hi,hj,hk,bL,bM,dm,x,dn,do,R,S,bN,a5 int32
var aF,hl,hm,hn,ho,hp,hq,a6,aG,hr,hs,ht,hu,aH,dp,hv int32
var dq,dr,hw,j8,ds,hx,hy,hz,hA,hB,o,p,j9,hC,ka,hD int32
var kb,hE,kc,hF,kd,hG,ke,hH,kf,hI,kg,hJ,hK,kh,dt,ki int32
var kj,kk,hL,T,hM,kl,hN,bO,km,l,du,hO,dv,a7,dw,bP int32
var dx,a8,kn,hP,dy,ko,kp,hQ,y,a9,dz,hR,bQ,hS,hT,hU int32
var aI,hV,hW,hX,hY,hZ,ba,aJ,kq,kr,h0,dA,aK,ks,kt,h1 int32
var U,bR,h2,h3,h4,h5,h6,aL,h7,h8,h9,ia,ib,bb,aM,ku int32
var kv,ic,dB,aN,kw,kx,id,dC,dD,ie,ky,aO,ig,kz,ih,kA int32
var ii,bS,bc,bd,be,bf,ij,ik,il,im int32
var dE,kB,kC,in,kD,dF,kE,kF,io,kG,dG,kH,kI,ip,kJ,dH int64
var kK,kL,iq,kM,dI,kN,kO,ir,kP,dJ,kQ,kR,is,kS,kT,kU int64
var kV,kW,kX,kY,kZ,k0,k1,k2,k3,k4,k5,k6,k7,k8 int64
_,_,_,_,_,_=iv,i1,i3,jz,j5,kn
it=m.G0
h=it-16
m.G0=h
dK= *_i32(a,uint32(l2)+4)
dL= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
b=l3+l4
q= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+12)
g=q+d
bT= *_i32(a,uint32(l0)+180)
V= *_i32(a,uint32(bT)+4)
iu= *_i32(a,uint32(bT)+12)
dM=V+iu
W= *_i32(a,uint32(bT))
dN=base.B2i32(l3-g==dM-W)
if dN<l4-8{goto R
}
ij=l3
ik=dL
il=dK
S: *_i32(a,uint32(l2)+4)=il
*_i32(a,uint32(l2))=ik
m.G0=h+16
return b-ij
R:dO=4
dP= *_i32(a,uint32(l0)+200)
if uint32(dP)<=uint32(dO){goto T
}
dQ=dP
U:X=b-8
aP=b-32
bg=V-W+d
dR=V-bg
i=l3
c=l3+dN
aQ=dL
bU=dK
V:dS=1
dT=c+dS
dU=0
bV=aQ+q
Y=c-bV+dS
if 4294967292<uint32(Y-d){A=dU
goto l
}
iv=base.B2i32(uint32(Y)<uint32(d))
if uint32(Y)<uint32(d){goto W
}
bh=Y+q
X:iw= *_i32(a,uint32(bh))
ix= *_i32(a,uint32(dT))
if iw!=ix{A=dU
goto l
}
s=c+5
aR=bh+4
if uint32(Y)<uint32(d){goto Y
}
bW=b
Z:dV=s+(bW-aR)
if uint32(dV)<uint32(b){goto aa
}
bi=b
ab:dW=bi-3
if uint32(s)<uint32(dW){goto ac
}
aS=aR
aa=s
ad:if uint32(bi-1)<=uint32(aa){bX=aS
ab=aa
goto m
}
iy=int32(*_u16(a,uint32(aS)))
iz=int32(*_u16(a,uint32(aa)))
if iy!=iz{bX=aS
ab=aa
goto m
}
d4=2
bX=aS+d4
ab=aa+d4
m:if uint32(ab)<uint32(bi){goto ae
}
d5=ab
af:z=d5-s
n:if bW==z+aR{goto ag
}
ei=z
ah:A=ei+4
l: *_i32(a,uint32(h)+12)=999999999
b0=dQ-4
switch b0{case 0:goto ai
case 1:goto aj
default:}
bo= *_i32(a,uint32(l0)+4)
D= *_i32(a,uint32(l0)+28)
cg=bo+D
if uint32(cg)<=uint32(c){goto ak
}
eZ=0
al:E=eZ
o:i1=base.B2i32(uint32(A)<uint32(E))
if uint32(A)<uint32(E){goto am
}
bq=A
an:if 4<=uint32(bq){goto ao
}
hL=c-i
*_i32(a,uint32(l0)+220)=base.B2i32(2047<uint32(hL))
bc=i
bd=c+int32(uint32(hL)>>8)+1
be=aQ
bf=bU
d:if uint32(bd)<uint32(X){i=bc
c=bd
aQ=be
bU=bf
goto V
}
ij=bc
ik=be
il=bf
goto S
T:dQ=dO
goto U
W:bh=V+(Y-bg)
goto X
Y:bW=W
goto Z
ap:z=int32(uint32(base.I32_ctz(dX^dY))>>3)
goto n
aa:bi=dV
goto ab
ac:dX= *_i32(a,uint32(aR))
dY= *_i32(a,uint32(s))
if dX!=dY{goto ap
}
Z=0
aq:dZ=Z+(c+9)
if uint32(dW)<=uint32(dZ){goto ar
}
d0=Z+4
d1= *_i32(a,uint32(Z+(bh+8)))
d2= *_i32(a,uint32(dZ))
if d1==d2{Z=d0
goto aq
}
z=int32(uint32(base.I32_ctz(d2^d1))>>3)+d0
goto n
ar:d3=4
aS=aR+Z+d3
aa=s+Z+d3
goto ad
ae:iA=int32(*_u8(a,uint32(bX)))
iB=int32(*_u8(a,uint32(ab)))
d5=ab+base.B2i32(iA==iB)
goto af
ag:bj=s+z
d6=b-3
if uint32(d6)<=uint32(bj){goto as
}
d7= *_i32(a,uint32(g))
d8= *_i32(a,uint32(bj))
if d7!=d8{goto at
}
d9=4
ea=s+z
ac=0
au:eb=ea+d9+ac
if uint32(d6)<=uint32(eb){goto av
}
ec=ac+4
ed= *_i32(a,uint32(ac+(g+d9)))
ee= *_i32(a,uint32(eb))
if ed==ee{ac=ec
goto au
}
bZ=int32(uint32(base.I32_ctz(ed^ee))>>3)+ec
p:ei=bZ+z
goto ah
at:bZ=int32(uint32(base.I32_ctz(d7^d8))>>3)
goto p
e:if uint32(ae)<uint32(b){goto aw
}
eh=ae
ax:bZ=eh-bj
goto p
q:if uint32(b-1)<=uint32(ad){bY=aT
ae=ad
goto e
}
iC=int32(*_u16(a,uint32(aT)))
iD=int32(*_u16(a,uint32(ad)))
if iC!=iD{bY=aT
ae=ad
goto e
}
eg=2
bY=aT+eg
ae=ad+eg
goto e
as:aT=g
ad=bj
goto q
av:ef=4
aT=g+ac+ef
ad=ea+ac+ef
goto q
aw:iE=int32(*_u8(a,uint32(bY)))
iF=int32(*_u8(a,uint32(ae)))
eh=ae+base.B2i32(iE==iF)
goto ax
f: *_i32(a,uint32(T))=w
*_u16(a,uint32(T)+4)=uint16(R)
hM=dm-3
if 65536<=uint32(hM){goto ay
}
az: *_u16(a,uint32(T)+6)=uint16(hM)
hN=T+8
*_i32(a,uint32(l1)+4)=hN
bO=dm+x
km= *_i32(a,uint32(l0)+220)
if km!=0{goto aA
}
aB:if uint32(X)<uint32(bO){goto aC
}
du=bO
dv=hN
dw=do
dx=dn
l=du
hO=dv
a7=dw
bP=dx
aD:a8=l-(a7+q)
if 4294967292<uint32(a8-d){goto r
}
kn=base.B2i32(uint32(a8)<uint32(d))
if uint32(a8)<uint32(d){goto aE
}
hP=q
aF:dy=hP+a8
ko= *_i32(a,uint32(dy))
kp= *_i32(a,uint32(l))
if ko!=kp{goto r
}
hQ=4
y=l+hQ
a9=dy+hQ
if uint32(a8)<uint32(d){goto aG
}
dz=b
aH:hR=y+(dz-a9)
if uint32(hR)<uint32(b){goto aI
}
bQ=b
aJ:hS=bQ-3
if uint32(y)<uint32(hS){goto aK
}
ba=a9
aJ=y
aL:if uint32(bQ-1)<=uint32(aJ){dA=ba
aK=aJ
goto s
}
kq=int32(*_u16(a,uint32(ba)))
kr=int32(*_u16(a,uint32(aJ)))
if kq!=kr{dA=ba
aK=aJ
goto s
}
h0=2
dA=ba+h0
aK=aJ+h0
s:if uint32(aK)<uint32(bQ){goto aM
}
h1=aK
aN:U=h1-y
t:if dz==U+a9{goto aO
}
dD=U
aP:if uint32(l)<=uint32(aP){goto aQ
}
aO=hO
aR:ig=1
*_i32(a,uint32(aO))=ig
kz=0
*_u16(a,uint32(aO)+4)=uint16(kz)
ih=dD+ig
if 65536<=uint32(ih){goto aS
}
aT: *_u16(a,uint32(aO)+6)=uint16(ih)
ii=aO+8
*_i32(a,uint32(l1)+4)=ii
bS=l+dD+4
if uint32(bS)<=uint32(X){du=bS
dv=ii
dw=bP
dx=a7
l=du
hO=dv
a7=dw
bP=dx
goto aD
}
bc=bS
bd=bS
be=a7
bf=bP
goto d
aj:bm= *_i32(a,uint32(l0)+4)
C= *_i32(a,uint32(l0)+28)
b9=bm+C
if uint32(b9)<=uint32(c){goto aU
}
eL=0
aV:E=eL
goto o
ai:bk= *_i32(a,uint32(l0)+4)
B= *_i32(a,uint32(l0)+28)
b1=bk+B
if uint32(b1)<=uint32(c){goto aW
}
ex=0
aX:E=ex
goto o
aW:b2=c-bk
if uint32(b2)<=uint32(B){goto u
}
b3= -1
iG= *_i32(a,uint32(l0)+188)
ej=1
b4=int32(int64(b3<<(uint(iG-ej)%32))^int64(b3))
b5= *_i32(a,uint32(l0)+100)
b6= *_i32(a,uint32(l0)+92)
iH= *_i32(a,uint32(l0)+192)
b7=32-iH
if(c-b1)&ej!=0{goto aY
}
en=B
aZ:if B^b3+c==bk{goto u
}
af=en
a0:eo=af+bk
iK= *_i32(a,uint32(eo))
ep= -1640531535
b8=2
eq=b6+int32(uint32(iK*ep)>>(uint(b7)%32))<<(uint(b8)%32)
iL= *_i32(a,uint32(eq))
*_i32(a,uint32(eq))=af
er=3
es=b5+af&b4<<(uint(er)%32)
bl=1
*_i32(a,uint32(es)+4)=bl
*_i32(a,uint32(es))=iL
iM= *_i32(a,uint32(eo+bl))
et=b6+int32(uint32(iM*ep)>>(uint(b7)%32))<<(uint(b8)%32)
iN= *_i32(a,uint32(et))
eu=af+bl
*_i32(a,uint32(et))=eu
ev=b5+b4&eu<<(uint(er)%32)
*_i32(a,uint32(ev)+4)=bl
*_i32(a,uint32(ev))=iN
ew=af+b8
if uint32(ew)<uint32(b2){af=ew
goto a0
}
u: *_i32(a,uint32(l0)+28)=b2
iO=Fn14935(m,l0,c,b,h+12,4,2)
a=m.M
ex=iO
goto aX
aY:iI= *_i32(a,uint32(b1))
ek=b6+int32(uint32(iI*-1640531535)>>(uint(b7)%32))<<2
iJ= *_i32(a,uint32(ek))
*_i32(a,uint32(ek))=B
el=b5+B&b4<<3
em=1
*_i32(a,uint32(el)+4)=em
*_i32(a,uint32(el))=iJ
en=B+em
goto aZ
aU:ca=c-bm
if uint32(ca)<=uint32(C){goto v
}
cb= -1
iP= *_i32(a,uint32(l0)+188)
ey=1
cc=int32(int64(cb<<(uint(iP-ey)%32))^int64(cb))
cd= *_i32(a,uint32(l0)+100)
ce= *_i32(a,uint32(l0)+92)
iQ= *_i32(a,uint32(l0)+192)
dE=base.I64_extend_i32_u(64-iQ)
if(c-b9)&ey!=0{goto a1
}
eC=C
a2:if C^cb+c==bm{goto v
}
ag=eC
a3:eD=ag+bm
kC= *_i64(a,uint32(eD))
in= -3523014627271114752
cf=2
eE=ce+base.I32_wrap_i64(int64(uint64(kC*in)>>(uint(dE)%64)))<<(uint(cf)%32)
iS= *_i32(a,uint32(eE))
*_i32(a,uint32(eE))=ag
eF=3
eG=cd+ag&cc<<(uint(eF)%32)
bn=1
*_i32(a,uint32(eG)+4)=bn
*_i32(a,uint32(eG))=iS
kD= *_i64(a,uint32(eD+bn))
eH=ce+base.I32_wrap_i64(int64(uint64(kD*in)>>(uint(dE)%64)))<<(uint(cf)%32)
iT= *_i32(a,uint32(eH))
eI=ag+bn
*_i32(a,uint32(eH))=eI
eJ=cd+cc&eI<<(uint(eF)%32)
*_i32(a,uint32(eJ))=iT
*_i32(a,uint32(eJ)+4)=bn
eK=ag+cf
if uint32(eK)<uint32(ca){ag=eK
goto a3
}
v: *_i32(a,uint32(l0)+28)=ca
iU=Fn14935(m,l0,c,b,h+12,5,2)
a=m.M
eL=iU
goto aV
a1:kB= *_i64(a,uint32(b9))
ez=ce+base.I32_wrap_i64(int64(uint64(kB*-3523014627271114752)>>(uint(dE)%64)))<<2
iR= *_i32(a,uint32(ez))
*_i32(a,uint32(ez))=C
eA=cd+C&cc<<3
eB=1
*_i32(a,uint32(eA)+4)=eB
*_i32(a,uint32(eA))=iR
eC=C+eB
goto a2
ak:ch=c-bo
if uint32(ch)<=uint32(D){goto w
}
ci= -1
iV= *_i32(a,uint32(l0)+188)
eM=1
cj=int32(int64(ci<<(uint(iV-eM)%32))^int64(ci))
ck= *_i32(a,uint32(l0)+100)
cl= *_i32(a,uint32(l0)+92)
iW= *_i32(a,uint32(l0)+192)
dF=base.I64_extend_i32_u(64-iW)
if(c-cg)&eM!=0{goto a4
}
eQ=D
a5:if D^ci+c==bo{goto w
}
ah=eQ
a6:eR=ah+bo
kF= *_i64(a,uint32(eR))
io= -3523014627193847808
cm=2
eS=cl+base.I32_wrap_i64(int64(uint64(kF*io)>>(uint(dF)%64)))<<(uint(cm)%32)
iY= *_i32(a,uint32(eS))
*_i32(a,uint32(eS))=ah
eT=3
eU=ck+ah&cj<<(uint(eT)%32)
bp=1
*_i32(a,uint32(eU)+4)=bp
*_i32(a,uint32(eU))=iY
kG= *_i64(a,uint32(eR+bp))
eV=cl+base.I32_wrap_i64(int64(uint64(kG*io)>>(uint(dF)%64)))<<(uint(cm)%32)
iZ= *_i32(a,uint32(eV))
eW=ah+bp
*_i32(a,uint32(eV))=eW
eX=ck+cj&eW<<(uint(eT)%32)
*_i32(a,uint32(eX))=iZ
*_i32(a,uint32(eX)+4)=bp
eY=ah+cm
if uint32(eY)<uint32(ch){ah=eY
goto a6
}
w: *_i32(a,uint32(l0)+28)=ch
i0=Fn14935(m,l0,c,b,h+12,6,2)
a=m.M
eZ=i0
goto al
a4:kE= *_i64(a,uint32(cg))
eN=cl+base.I32_wrap_i64(int64(uint64(kE*-3523014627193847808)>>(uint(dF)%64)))<<2
iX= *_i32(a,uint32(eN))
*_i32(a,uint32(eN))=D
eO=ck+D&cj<<3
eP=1
*_i32(a,uint32(eO)+4)=eP
*_i32(a,uint32(eO))=iX
eQ=D+eP
goto a5
am:bq=E
goto an
ao:if uint32(A)<uint32(E){goto a7
}
cn=dT
a8:i2= *_i32(a,uint32(h)+12)
if uint32(A)<uint32(E){goto a9
}
co=1
ba:if uint32(X)<=uint32(c){v=bq
w=co
n=cn
goto a
}
F=c
ai=bq
aj=co
aU=cn
bb:e=F+1
ak=e-bV
if 4294967292<uint32(ak-d){j=ai
k=aj
r=aU
goto b
}
i3=base.B2i32(uint32(ak)<uint32(d))
if uint32(ak)<uint32(d){goto bc
}
br=ak+q
bd:i4= *_i32(a,uint32(br))
i5= *_i32(a,uint32(e))
if i4!=i5{j=ai
k=aj
r=aU
goto b
}
t=F+5
aV=br+4
if uint32(ak)<uint32(d){goto be
}
cp=b
bf:e0=t+(cp-aV)
if uint32(e0)<uint32(b){goto bg
}
bs=b
bh:e1=bs-3
if uint32(t)<uint32(e1){goto bi
}
aW=aV
am=t
bj:if uint32(bs-1)<=uint32(am){cq=aW
an=am
goto x
}
i6=int32(*_u16(a,uint32(aW)))
i7=int32(*_u16(a,uint32(am)))
if i6!=i7{cq=aW
an=am
goto x
}
e9=2
cq=aW+e9
an=am+e9
x:if uint32(an)<uint32(bs){goto bk
}
fa=an
bl:G=fa-t
y:if cp==G+aV{goto bm
}
ct=G
bn:if 4294967291<uint32(ct){j=ai
k=aj
r=aU
goto b
}
fn=3
fo=ct+4
if fo*fn<=base.I32_clz(aj)+ai*fn-30{j=ai
k=aj
r=aU
goto b
}
j=fo
k=1
r=e
b: *_i32(a,uint32(h)+8)=999999999
switch b0{case 0:goto bo
case 1:goto bp
default:}
by= *_i32(a,uint32(l0)+4)
J= *_i32(a,uint32(l0)+28)
cJ=by+J
if uint32(cJ)<=uint32(e){goto bq
}
f5=0
br:aY=f5
z:if uint32(aY)<4{goto A
}
f6= *_i32(a,uint32(h)+8)
f7=2
if base.I32_clz(f6)+aY<<(uint(f7)%32)-31<=base.I32_clz(k)+j<<(uint(f7)%32)-27{goto A
}
dh=aY
di=f6
a3=e
bs:if uint32(a3)<uint32(X){F=a3
ai=dh
aj=di
aU=a3
goto bb
}
v=dh
w=di
n=a3
a:if uint32(w)<4{goto bt
}
if uint32(n)<=uint32(i){bL=v
bM=n
goto g
}
hh=n-(w+q)
bJ=hh+3
j5=base.B2i32(uint32(bJ)<uint32(d))
if uint32(bJ)<uint32(d){goto bu
}
dj=q
bv:if uint32(bJ)<uint32(d){goto bw
}
dk=g
bx:if uint32(dj+bJ)<=uint32(dk){bL=v
bM=n
goto g
}
a4=n-1
bK=hh+dj+2
dl=v
by:j6=int32(*_u8(a,uint32(a4)))
j7=int32(*_u8(a,uint32(bK)))
if j6!=j7{goto bz
}
hi=1
hj=a4-hi
hk=dl+hi
if uint32(i)<uint32(a4){goto bA
}
bB:bL=hk
bM=hj+1
g:dm=bL
x=bM
dn=w-3
do=aQ
bC:R=x-i
S= *_i32(a,uint32(l1)+12)
if uint32(x)<=uint32(aP){goto bD
}
if uint32(i)<=uint32(aP){goto bE
}
aH=i
dp=S
bF:if uint32(x)<=uint32(aH){goto h
}
hv=(x-aH)&7
if hv==0{goto bG
}
dq=dp
dr=aH
hw=hv
bH:j8=int32(*_u8(a,uint32(dr)))
*_u8(a,uint32(dq))=uint8(j8)
ds=1
hx=dq+ds
hy=dr+ds
hz=hw-ds
if hz!=0{dq=hx
dr=hy
hw=hz
goto bH
}
hA=hx
hB=hy
bI:if 4294967288<uint32(aH-x){goto h
}
o=hA
p=hB
bJ:j9=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(o))=uint8(j9)
hC=1
ka=int32(*_u8(a,uint32(p+hC)))
*_u8(a,uint32(o+hC))=uint8(ka)
hD=2
kb=int32(*_u8(a,uint32(p+hD)))
*_u8(a,uint32(o+hD))=uint8(kb)
hE=3
kc=int32(*_u8(a,uint32(p+hE)))
*_u8(a,uint32(o+hE))=uint8(kc)
hF=4
kd=int32(*_u8(a,uint32(p+hF)))
*_u8(a,uint32(o+hF))=uint8(kd)
hG=5
ke=int32(*_u8(a,uint32(p+hG)))
*_u8(a,uint32(o+hG))=uint8(ke)
hH=6
kf=int32(*_u8(a,uint32(p+hH)))
*_u8(a,uint32(o+hH))=uint8(kf)
hI=7
kg=int32(*_u8(a,uint32(p+hI)))
*_u8(a,uint32(o+hI))=uint8(kg)
hJ=8
hK=p+hJ
if hK!=x{o=o+hJ
p=hK
goto bJ
}
h:kh= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=kh+R
dt= *_i32(a,uint32(l1)+4)
if uint32(R)<65536{T=dt
goto f
}
*_i32(a,uint32(l1)+36)=1
ki= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(dt-ki)>>3
T=dt
goto f
a7:cn=c
goto a8
a9:co=i2
goto ba
bc:br=V+(ak-bg)
goto bd
be:cp=W
goto bf
bK:G=int32(uint32(base.I32_ctz(e2^e3))>>3)
goto y
bg:bs=e0
goto bh
bi:e2= *_i32(a,uint32(aV))
e3= *_i32(a,uint32(t))
if e2!=e3{goto bK
}
al=0
bL:e4=al+(F+9)
if uint32(e1)<=uint32(e4){goto bM
}
e5=al+4
e6= *_i32(a,uint32(al+(br+8)))
e7= *_i32(a,uint32(e4))
if e6==e7{al=e5
goto bL
}
G=int32(uint32(base.I32_ctz(e7^e6))>>3)+e5
goto y
bM:e8=4
aW=aV+al+e8
am=t+al+e8
goto bj
bk:i8=int32(*_u8(a,uint32(cq)))
i9=int32(*_u8(a,uint32(an)))
fa=an+base.B2i32(i8==i9)
goto bl
bm:bt=t+G
fb=b-3
if uint32(fb)<=uint32(bt){goto bN
}
fc= *_i32(a,uint32(g))
fd= *_i32(a,uint32(bt))
if fc!=fd{goto bO
}
fe=4
ff=t+G
ao=0
bP:fg=ff+fe+ao
if uint32(fb)<=uint32(fg){goto bQ
}
fh=ao+4
fi= *_i32(a,uint32(ao+(g+fe)))
fj= *_i32(a,uint32(fg))
if fi==fj{ao=fh
goto bP
}
cs=int32(uint32(base.I32_ctz(fi^fj))>>3)+fh
B:ct=cs+G
goto bn
bO:cs=int32(uint32(base.I32_ctz(fc^fd))>>3)
goto B
i:if uint32(aq)<uint32(b){goto bR
}
fm=aq
bS:cs=fm-bt
goto B
C:if uint32(b-1)<=uint32(ap){cr=aX
aq=ap
goto i
}
ja=int32(*_u16(a,uint32(aX)))
jb=int32(*_u16(a,uint32(ap)))
if ja!=jb{cr=aX
aq=ap
goto i
}
fl=2
cr=aX+fl
aq=ap+fl
goto i
bN:aX=g
ap=bt
goto C
bQ:fk=4
aX=g+ao+fk
ap=ff+ao+fk
goto C
bR:jc=int32(*_u8(a,uint32(cr)))
jd=int32(*_u8(a,uint32(aq)))
fm=aq+base.B2i32(jc==jd)
goto bS
A:if uint32(X)<=uint32(e){v=j
w=k
n=r
goto a
}
f=F+2
au=f-bV
if 4294967292<uint32(au-d){L=j
N=k
aB=r
goto c
}
jz=base.B2i32(uint32(au)<uint32(d))
if uint32(au)<uint32(d){goto bT
}
bA=au+q
bU:jA= *_i32(a,uint32(bA))
jB= *_i32(a,uint32(f))
if jA!=jB{L=j
N=k
aB=r
goto c
}
u=F+6
aZ=bA+4
if uint32(au)<uint32(d){goto bV
}
cQ=b
bW:f8=u+(cQ-aZ)
if uint32(f8)<uint32(b){goto bX
}
bB=b
bY:f9=bB-3
if uint32(u)<uint32(f9){goto bZ
}
a0=aZ
aw=u
b0:if uint32(bB-1)<=uint32(aw){cR=a0
ax=aw
goto D
}
jC=int32(*_u16(a,uint32(a0)))
jD=int32(*_u16(a,uint32(aw)))
if jC!=jD{cR=a0
ax=aw
goto D
}
gh=2
cR=a0+gh
ax=aw+gh
D:if uint32(ax)<uint32(bB){goto b1
}
gi=ax
b2:K=gi-u
E:if cQ==K+aZ{goto b3
}
cU=K
b4:if 4294967291<uint32(cU){L=j
N=k
aB=r
goto c
}
gw=2
gx=cU+4
if gx<<(uint(gw)%32)<=base.I32_clz(k)+j<<(uint(gw)%32)-30{L=j
N=k
aB=r
goto c
}
L=gx
N=1
aB=f
c: *_i32(a,uint32(h)+4)=999999999
switch b0{case 0:goto b5
case 1:goto b6
default:}
bH= *_i32(a,uint32(l0)+4)
Q= *_i32(a,uint32(l0)+28)
da=bH+Q
if uint32(da)<=uint32(f){goto b7
}
he=0
b8:a2=he
F:if uint32(a2)<4{v=L
w=N
n=aB
goto a
}
hf= *_i32(a,uint32(h)+4)
hg=2
if base.I32_clz(hf)+a2<<(uint(hg)%32)-31<=base.I32_clz(N)+L<<(uint(hg)%32)-24{v=L
w=N
n=aB
goto a
}
dh=a2
di=hf
a3=f
goto bs
bp:bw= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(l0)+28)
cC=bw+I
if uint32(cC)<=uint32(e){goto b9
}
fR=0
ca:aY=fR
goto z
bo:bu= *_i32(a,uint32(l0)+4)
H= *_i32(a,uint32(l0)+28)
cu=bu+H
if uint32(cu)<=uint32(e){goto cb
}
fD=0
cc:aY=fD
goto z
cb:cv=e-bu
if uint32(cv)<=uint32(H){goto G
}
cw= -1
je= *_i32(a,uint32(l0)+188)
fp=1
cx=int32(int64(cw<<(uint(je-fp)%32))^int64(cw))
cy= *_i32(a,uint32(l0)+100)
cz= *_i32(a,uint32(l0)+92)
jf= *_i32(a,uint32(l0)+192)
cA=32-jf
if(e-cu)&fp!=0{goto cd
}
ft=H
ce:if H^cw+e==bu{goto G
}
ar=ft
cf:fu=ar+bu
ji= *_i32(a,uint32(fu))
fv= -1640531535
cB=2
fw=cz+int32(uint32(ji*fv)>>(uint(cA)%32))<<(uint(cB)%32)
jj= *_i32(a,uint32(fw))
*_i32(a,uint32(fw))=ar
fx=3
fy=cy+ar&cx<<(uint(fx)%32)
bv=1
*_i32(a,uint32(fy)+4)=bv
*_i32(a,uint32(fy))=jj
jk= *_i32(a,uint32(fu+bv))
fz=cz+int32(uint32(jk*fv)>>(uint(cA)%32))<<(uint(cB)%32)
jl= *_i32(a,uint32(fz))
fA=ar+bv
*_i32(a,uint32(fz))=fA
fB=cy+cx&fA<<(uint(fx)%32)
*_i32(a,uint32(fB)+4)=bv
*_i32(a,uint32(fB))=jl
fC=ar+cB
if uint32(fC)<uint32(cv){ar=fC
goto cf
}
G: *_i32(a,uint32(l0)+28)=cv
jm=Fn14935(m,l0,e,b,h+8,4,2)
a=m.M
fD=jm
goto cc
cd:jg= *_i32(a,uint32(cu))
fq=cz+int32(uint32(jg*-1640531535)>>(uint(cA)%32))<<2
jh= *_i32(a,uint32(fq))
*_i32(a,uint32(fq))=H
fr=cy+H&cx<<3
fs=1
*_i32(a,uint32(fr)+4)=fs
*_i32(a,uint32(fr))=jh
ft=H+fs
goto ce
b9:cD=e-bw
if uint32(cD)<=uint32(I){goto H
}
cE= -1
jn= *_i32(a,uint32(l0)+188)
fE=1
cF=int32(int64(cE<<(uint(jn-fE)%32))^int64(cE))
cG= *_i32(a,uint32(l0)+100)
cH= *_i32(a,uint32(l0)+92)
jo= *_i32(a,uint32(l0)+192)
dG=base.I64_extend_i32_u(64-jo)
if(e-cC)&fE!=0{goto cg
}
fI=I
ch:if I^cE+e==bw{goto H
}
as=fI
ci:fJ=as+bw
kI= *_i64(a,uint32(fJ))
ip= -3523014627271114752
cI=2
fK=cH+base.I32_wrap_i64(int64(uint64(kI*ip)>>(uint(dG)%64)))<<(uint(cI)%32)
jq= *_i32(a,uint32(fK))
*_i32(a,uint32(fK))=as
fL=3
fM=cG+as&cF<<(uint(fL)%32)
bx=1
*_i32(a,uint32(fM)+4)=bx
*_i32(a,uint32(fM))=jq
kJ= *_i64(a,uint32(fJ+bx))
fN=cH+base.I32_wrap_i64(int64(uint64(kJ*ip)>>(uint(dG)%64)))<<(uint(cI)%32)
jr= *_i32(a,uint32(fN))
fO=as+bx
*_i32(a,uint32(fN))=fO
fP=cG+cF&fO<<(uint(fL)%32)
*_i32(a,uint32(fP))=jr
*_i32(a,uint32(fP)+4)=bx
fQ=as+cI
if uint32(fQ)<uint32(cD){as=fQ
goto ci
}
H: *_i32(a,uint32(l0)+28)=cD
js=Fn14935(m,l0,e,b,h+8,5,2)
a=m.M
fR=js
goto ca
cg:kH= *_i64(a,uint32(cC))
fF=cH+base.I32_wrap_i64(int64(uint64(kH*-3523014627271114752)>>(uint(dG)%64)))<<2
jp= *_i32(a,uint32(fF))
*_i32(a,uint32(fF))=I
fG=cG+I&cF<<3
fH=1
*_i32(a,uint32(fG)+4)=fH
*_i32(a,uint32(fG))=jp
fI=I+fH
goto ch
bq:cK=e-by
if uint32(cK)<=uint32(J){goto I
}
cL= -1
jt= *_i32(a,uint32(l0)+188)
fS=1
cM=int32(int64(cL<<(uint(jt-fS)%32))^int64(cL))
cN= *_i32(a,uint32(l0)+100)
cO= *_i32(a,uint32(l0)+92)
ju= *_i32(a,uint32(l0)+192)
dH=base.I64_extend_i32_u(64-ju)
if(e-cJ)&fS!=0{goto cj
}
fW=J
ck:if J^cL+e==by{goto I
}
at=fW
cl:fX=at+by
kL= *_i64(a,uint32(fX))
iq= -3523014627193847808
cP=2
fY=cO+base.I32_wrap_i64(int64(uint64(kL*iq)>>(uint(dH)%64)))<<(uint(cP)%32)
jw= *_i32(a,uint32(fY))
*_i32(a,uint32(fY))=at
fZ=3
f0=cN+at&cM<<(uint(fZ)%32)
bz=1
*_i32(a,uint32(f0)+4)=bz
*_i32(a,uint32(f0))=jw
kM= *_i64(a,uint32(fX+bz))
f1=cO+base.I32_wrap_i64(int64(uint64(kM*iq)>>(uint(dH)%64)))<<(uint(cP)%32)
jx= *_i32(a,uint32(f1))
f2=at+bz
*_i32(a,uint32(f1))=f2
f3=cN+cM&f2<<(uint(fZ)%32)
*_i32(a,uint32(f3))=jx
*_i32(a,uint32(f3)+4)=bz
f4=at+cP
if uint32(f4)<uint32(cK){at=f4
goto cl
}
I: *_i32(a,uint32(l0)+28)=cK
jy=Fn14935(m,l0,e,b,h+8,6,2)
a=m.M
f5=jy
goto br
cj:kK= *_i64(a,uint32(cJ))
fT=cO+base.I32_wrap_i64(int64(uint64(kK*-3523014627193847808)>>(uint(dH)%64)))<<2
jv= *_i32(a,uint32(fT))
*_i32(a,uint32(fT))=J
fU=cN+J&cM<<3
fV=1
*_i32(a,uint32(fU)+4)=fV
*_i32(a,uint32(fU))=jv
fW=J+fV
goto ck
bT:bA=V+(au-bg)
goto bU
bV:cQ=W
goto bW
cm:K=int32(uint32(base.I32_ctz(ga^gb))>>3)
goto E
bX:bB=f8
goto bY
bZ:ga= *_i32(a,uint32(aZ))
gb= *_i32(a,uint32(u))
if ga!=gb{goto cm
}
av=0
cn:gc=av+(F+10)
if uint32(f9)<=uint32(gc){goto co
}
gd=av+4
ge= *_i32(a,uint32(av+(bA+8)))
gf= *_i32(a,uint32(gc))
if ge==gf{av=gd
goto cn
}
K=int32(uint32(base.I32_ctz(gf^ge))>>3)+gd
goto E
co:gg=4
a0=aZ+av+gg
aw=u+av+gg
goto b0
b1:jE=int32(*_u8(a,uint32(cR)))
jF=int32(*_u8(a,uint32(ax)))
gi=ax+base.B2i32(jE==jF)
goto b2
b3:bC=u+K
gj=b-3
if uint32(gj)<=uint32(bC){goto cp
}
gk= *_i32(a,uint32(g))
gl= *_i32(a,uint32(bC))
if gk!=gl{goto cq
}
gm=4
gn=u+K
ay=0
cr:gp=gn+gm+ay
if uint32(gj)<=uint32(gp){goto cs
}
gq=ay+4
gr= *_i32(a,uint32(ay+(g+gm)))
gs= *_i32(a,uint32(gp))
if gr==gs{ay=gq
goto cr
}
cT=int32(uint32(base.I32_ctz(gr^gs))>>3)+gq
J:cU=cT+K
goto b4
cq:cT=int32(uint32(base.I32_ctz(gk^gl))>>3)
goto J
j:if uint32(aA)<uint32(b){goto ct
}
gv=aA
cu:cT=gv-bC
goto J
K:if uint32(b-1)<=uint32(az){cS=a1
aA=az
goto j
}
jG=int32(*_u16(a,uint32(a1)))
jH=int32(*_u16(a,uint32(az)))
if jG!=jH{cS=a1
aA=az
goto j
}
gu=2
cS=a1+gu
aA=az+gu
goto j
cp:a1=g
az=bC
goto K
cs:gt=4
a1=g+ay+gt
az=gn+ay+gt
goto K
ct:jI=int32(*_u8(a,uint32(cS)))
jJ=int32(*_u8(a,uint32(aA)))
gv=aA+base.B2i32(jI==jJ)
goto cu
b6:bF= *_i32(a,uint32(l0)+4)
P= *_i32(a,uint32(l0)+28)
c3=bF+P
if uint32(c3)<=uint32(f){goto cv
}
g0=0
cw:a2=g0
goto F
b5:bD= *_i32(a,uint32(l0)+4)
O= *_i32(a,uint32(l0)+28)
cV=bD+O
if uint32(cV)<=uint32(f){goto cx
}
gM=0
cy:a2=gM
goto F
cx:cW=f-bD
if uint32(cW)<=uint32(O){goto L
}
cX= -1
jK= *_i32(a,uint32(l0)+188)
gy=1
cY=int32(int64(cX<<(uint(jK-gy)%32))^int64(cX))
cZ= *_i32(a,uint32(l0)+100)
c0= *_i32(a,uint32(l0)+92)
jL= *_i32(a,uint32(l0)+192)
c1=32-jL
if(f-cV)&gy!=0{goto cz
}
gC=O
cA:if O^cX+f==bD{goto L
}
aC=gC
cB:gD=aC+bD
jO= *_i32(a,uint32(gD))
gE= -1640531535
c2=2
gF=c0+int32(uint32(jO*gE)>>(uint(c1)%32))<<(uint(c2)%32)
jP= *_i32(a,uint32(gF))
*_i32(a,uint32(gF))=aC
gG=3
gH=cZ+aC&cY<<(uint(gG)%32)
bE=1
*_i32(a,uint32(gH)+4)=bE
*_i32(a,uint32(gH))=jP
jQ= *_i32(a,uint32(gD+bE))
gI=c0+int32(uint32(jQ*gE)>>(uint(c1)%32))<<(uint(c2)%32)
jR= *_i32(a,uint32(gI))
gJ=aC+bE
*_i32(a,uint32(gI))=gJ
gK=cZ+cY&gJ<<(uint(gG)%32)
*_i32(a,uint32(gK)+4)=bE
*_i32(a,uint32(gK))=jR
gL=aC+c2
if uint32(gL)<uint32(cW){aC=gL
goto cB
}
L: *_i32(a,uint32(l0)+28)=cW
jS=Fn14935(m,l0,f,b,h+4,4,2)
a=m.M
gM=jS
goto cy
cz:jM= *_i32(a,uint32(cV))
gz=c0+int32(uint32(jM*-1640531535)>>(uint(c1)%32))<<2
jN= *_i32(a,uint32(gz))
*_i32(a,uint32(gz))=O
gA=cZ+O&cY<<3
gB=1
*_i32(a,uint32(gA)+4)=gB
*_i32(a,uint32(gA))=jN
gC=O+gB
goto cA
cv:c4=f-bF
if uint32(c4)<=uint32(P){goto M
}
c5= -1
jT= *_i32(a,uint32(l0)+188)
gN=1
c6=int32(int64(c5<<(uint(jT-gN)%32))^int64(c5))
c7= *_i32(a,uint32(l0)+100)
c8= *_i32(a,uint32(l0)+92)
jU= *_i32(a,uint32(l0)+192)
dI=base.I64_extend_i32_u(64-jU)
if(f-c3)&gN!=0{goto cC
}
gR=P
cD:if P^c5+f==bF{goto M
}
aD=gR
cE:gS=aD+bF
kO= *_i64(a,uint32(gS))
ir= -3523014627271114752
c9=2
gT=c8+base.I32_wrap_i64(int64(uint64(kO*ir)>>(uint(dI)%64)))<<(uint(c9)%32)
jW= *_i32(a,uint32(gT))
*_i32(a,uint32(gT))=aD
gU=3
gV=c7+aD&c6<<(uint(gU)%32)
bG=1
*_i32(a,uint32(gV)+4)=bG
*_i32(a,uint32(gV))=jW
kP= *_i64(a,uint32(gS+bG))
gW=c8+base.I32_wrap_i64(int64(uint64(kP*ir)>>(uint(dI)%64)))<<(uint(c9)%32)
jX= *_i32(a,uint32(gW))
gX=aD+bG
*_i32(a,uint32(gW))=gX
gY=c7+c6&gX<<(uint(gU)%32)
*_i32(a,uint32(gY))=jX
*_i32(a,uint32(gY)+4)=bG
gZ=aD+c9
if uint32(gZ)<uint32(c4){aD=gZ
goto cE
}
M: *_i32(a,uint32(l0)+28)=c4
jY=Fn14935(m,l0,f,b,h+4,5,2)
a=m.M
g0=jY
goto cw
cC:kN= *_i64(a,uint32(c3))
gO=c8+base.I32_wrap_i64(int64(uint64(kN*-3523014627271114752)>>(uint(dI)%64)))<<2
jV= *_i32(a,uint32(gO))
*_i32(a,uint32(gO))=P
gP=c7+P&c6<<3
gQ=1
*_i32(a,uint32(gP)+4)=gQ
*_i32(a,uint32(gP))=jV
gR=P+gQ
goto cD
b7:db=f-bH
if uint32(db)<=uint32(Q){goto N
}
dc= -1
jZ= *_i32(a,uint32(l0)+188)
g1=1
dd=int32(int64(dc<<(uint(jZ-g1)%32))^int64(dc))
de= *_i32(a,uint32(l0)+100)
df= *_i32(a,uint32(l0)+92)
j0= *_i32(a,uint32(l0)+192)
dJ=base.I64_extend_i32_u(64-j0)
if(f-da)&g1!=0{goto cF
}
g5=Q
cG:if Q^dc+f==bH{goto N
}
aE=g5
cH:g6=aE+bH
kR= *_i64(a,uint32(g6))
is= -3523014627193847808
dg=2
g7=df+base.I32_wrap_i64(int64(uint64(kR*is)>>(uint(dJ)%64)))<<(uint(dg)%32)
j2= *_i32(a,uint32(g7))
*_i32(a,uint32(g7))=aE
g8=3
g9=de+aE&dd<<(uint(g8)%32)
bI=1
*_i32(a,uint32(g9)+4)=bI
*_i32(a,uint32(g9))=j2
kS= *_i64(a,uint32(g6+bI))
ha=df+base.I32_wrap_i64(int64(uint64(kS*is)>>(uint(dJ)%64)))<<(uint(dg)%32)
j3= *_i32(a,uint32(ha))
hb=aE+bI
*_i32(a,uint32(ha))=hb
hc=de+dd&hb<<(uint(g8)%32)
*_i32(a,uint32(hc))=j3
*_i32(a,uint32(hc)+4)=bI
hd=aE+dg
if uint32(hd)<uint32(db){aE=hd
goto cH
}
N: *_i32(a,uint32(l0)+28)=db
j4=Fn14935(m,l0,f,b,h+4,6,2)
a=m.M
he=j4
goto b8
cF:kQ= *_i64(a,uint32(da))
g2=df+base.I32_wrap_i64(int64(uint64(kQ*-3523014627193847808)>>(uint(dJ)%64)))<<2
j1= *_i32(a,uint32(g2))
*_i32(a,uint32(g2))=Q
g3=de+Q&dd<<3
g4=1
*_i32(a,uint32(g3)+4)=g4
*_i32(a,uint32(g3))=j1
g5=Q+g4
goto cG
bt:dm=v
x=n
dn=aQ
do=bU
goto bC
bu:dj=dR
goto bv
bw:dk=dM
goto bx
bz:bL=dl
bM=a4+1
goto g
bA:if uint32(dk)<uint32(bK){a4=hj
bK=bK-1
dl=hk
goto by
}
goto bB
O:kj= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=kj+R
kk= *_i32(a,uint32(l1)+4)
T=kk
goto f
bD:kT= *_i64(a,uint32(i))
kU= *_i64(a,uint32(i)+8)
*_i64(a,uint32(S)+8)=kU
*_i64(a,uint32(S))=kT
if uint32(R)<17{goto O
}
kV= *_i64(a,uint32(i)+16)
bN= *_i32(a,uint32(l1)+12)
kW= *_i64(a,uint32(i)+24)
*_i64(a,uint32(bN)+24)=kW
*_i64(a,uint32(bN)+16)=kV
if uint32(R)<33{goto O
}
a5=i+48
aF=bN+32
cI:hl=16
hm=a5-hl
kX= *_i64(a,uint32(hm))
kY= *_i64(a,uint32(hm)+8)
*_i64(a,uint32(aF)+8)=kY
*_i64(a,uint32(aF))=kX
kZ= *_i64(a,uint32(a5))
k0= *_i64(a,uint32(a5)+8)
*_i64(a,uint32(aF+24))=k0
*_i64(a,uint32(aF+hl))=kZ
hn=32
ho=aF+hn
if uint32(ho)<uint32(bN+R){a5=a5+hn
aF=ho
goto cI
}
goto h
bE:k1= *_i64(a,uint32(i))
k2= *_i64(a,uint32(i)+8)
*_i64(a,uint32(S)+8)=k2
*_i64(a,uint32(S))=k1
hp=aP-i
hq=S+hp
if 17<=uint32(hp){goto cJ
}
cK:aH=aP
dp=hq
goto bF
cJ:a6=i+32
aG=S+16
cL:hr=16
hs=a6-hr
k3= *_i64(a,uint32(hs))
k4= *_i64(a,uint32(hs)+8)
*_i64(a,uint32(aG)+8)=k4
*_i64(a,uint32(aG))=k3
k5= *_i64(a,uint32(a6))
k6= *_i64(a,uint32(a6)+8)
*_i64(a,uint32(aG+24))=k6
*_i64(a,uint32(aG+hr))=k5
ht=32
hu=aG+ht
if uint32(hu)<uint32(hq){a6=a6+ht
aG=hu
goto cL
}
goto cK
bG:hA=dp
hB=aH
goto bI
ay: *_i32(a,uint32(l1)+36)=2
kl= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(T-kl)>>3
goto az
aA: *_i32(a,uint32(l0)+220)=0
goto aB
aC:bc=bO
bd=bO
be=dn
bf=do
goto d
cM:bc=l
bd=l
be=bP
bf=a7
goto d
r:goto cM
aE:hP=dR
goto aF
aG:dz=W
goto aH
cN:U=int32(uint32(base.I32_ctz(hT^hU))>>3)
goto t
aI:bQ=hR
goto aJ
aK:hT= *_i32(a,uint32(a9))
hU= *_i32(a,uint32(y))
if hT!=hU{goto cN
}
im=8
aI=0
cO:hV=aI+(l+im)
if uint32(hS)<=uint32(hV){goto cP
}
hW=aI+4
hX= *_i32(a,uint32(aI+(dy+im)))
hY= *_i32(a,uint32(hV))
if hX==hY{aI=hW
goto cO
}
U=int32(uint32(base.I32_ctz(hY^hX))>>3)+hW
goto t
cP:hZ=4
ba=a9+aI+hZ
aJ=y+aI+hZ
goto aL
aM:ks=int32(*_u8(a,uint32(dA)))
kt=int32(*_u8(a,uint32(aK)))
h1=aK+base.B2i32(ks==kt)
goto aN
aO:bR=y+U
h2=b-3
if uint32(h2)<=uint32(bR){goto cQ
}
h3= *_i32(a,uint32(g))
h4= *_i32(a,uint32(bR))
if h3!=h4{goto cR
}
h5=4
h6=y+U
aL=0
cS:h7=h6+h5+aL
if uint32(h2)<=uint32(h7){goto cT
}
h8=aL+4
h9= *_i32(a,uint32(aL+(g+h5)))
ia= *_i32(a,uint32(h7))
if h9==ia{aL=h8
goto cS
}
dC=int32(uint32(base.I32_ctz(h9^ia))>>3)+h8
P:dD=dC+U
goto aP
cR:dC=int32(uint32(base.I32_ctz(h3^h4))>>3)
goto P
k:if uint32(aN)<uint32(b){goto cU
}
id=aN
cV:dC=id-bR
goto P
Q:if uint32(b-1)<=uint32(aM){dB=bb
aN=aM
goto k
}
ku=int32(*_u16(a,uint32(bb)))
kv=int32(*_u16(a,uint32(aM)))
if ku!=kv{dB=bb
aN=aM
goto k
}
ic=2
dB=bb+ic
aN=aM+ic
goto k
cQ:bb=g
aM=bR
goto Q
cT:ib=4
bb=g+aL+ib
aM=h6+aL+ib
goto Q
cU:kw=int32(*_u8(a,uint32(dB)))
kx=int32(*_u8(a,uint32(aN)))
id=aN+base.B2i32(kw==kx)
goto cV
aQ:k7= *_i64(a,uint32(l))
ie= *_i32(a,uint32(l1)+12)
k8= *_i64(a,uint32(l)+8)
*_i64(a,uint32(ie)+8)=k8
*_i64(a,uint32(ie))=k7
ky= *_i32(a,uint32(l1)+4)
aO=ky
goto aR
aS: *_i32(a,uint32(l1)+36)=2
kA= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aO-kA)>>3
goto aT
}
func Fn15770(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var E,a5,a6,a7,p,V,a8,W,X,Y,h,a9,ba,q,bb,bc int32
var Z,bd,aa,be,bf,ab,F,bg,ac,bh,bi,ad,G,bj,ae,af int32
var bk,ag,bl,bm,ah,H,bn,ai,aj,bo,bp,ak,I,bq,al,am int32
var br,bs,an,J,bt,ao,ap,bu,aq,bv,j,bw,bx,by,b,bz int32
var r,bA,ar,bB,as,bC,bD,k,at,bE,i,bF,bG,bH,bI,bJ int32
var d,bK,s,bL,au,av,bM,t,bN,aw,bO,bP,bQ,bR,bS,K int32
var bT,bU,u,bV,bW,e,ax,ay,bX,bY,bZ,b0,az,v,b1,b2 int32
var aA,b3,aB,b4,aC,L,b5,aD,b6,b7,w,b8,b9,aE,ca,aF int32
var cb,cc,cd,ce,aG,N,cf,aH,cg,ch,aI,ci,aJ,cj,aK,l int32
var ck,aL,O,cl,cm,P,cn,x,co,cp,y,aM,cq,cr,cs,aN int32
var ct,Q,aO,cu,cv,aP,cw,z,aQ,R,cx,aR,cy,cz,f,aS int32
var S,cA,aT,aU,aV,n,aW,cB,cC,aX,cD,aY,cE,aZ,cF,a0 int32
var cG,a1,cH,a2,o,cI,a3,T,cJ,cK,U,cL,A,cM,cN,B int32
var a4,C,cO,D,cP,c int32
var g,cQ,cR int64
E=0
a5=m.G0
a6=m.G4
if a5-a6<65536{goto p
}
a7=m.G0
p=a7-16
m.G0=p
if l3==0{goto q
}
bc= *_i32(a,uint32(l3)+4)
if bc==4{goto r
}
cq= *_i32(a,uint32(l3)+12)
if cq!=0{goto g
}
cr= *_i32(a,uint32(l3)+16)
if cr!=0{goto g
}
cs= *_i32(a,uint32(l3)+8)
if cs!=8{goto g
}
if l2!=0{Q=l2
goto i
}
aN=Fn15747(m,l0)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if aN!=0{Q=aN
goto i
}
c= -1
b:m.G0=p+16
return c
p:base.Wasm_trap_unreachable()
for{}
q:V=1450
*_i32(a,uint32(l0)+12)=V
a8= *_i32(a,uint32(l0)+4)
W= *_i32(a,uint32(l0))
X=9260180
*_i32(a,uint32(p))=X
Y= -1
h=0
a9=Fn15158(m,h,h,h,h,h,14,V,3,h,X,W,h,a8-W,9740734,p)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if 0<=a9{c=Y
goto b
}
*_i32(a,uint32(l0)+12)=2
q=0
Fn15147(m,q,q,q,14,q)
a=m.M
bb=m.ExcPending
if bb==0{c=Y
goto b
}
a:return 0
s: *_i32(a,uint32(l0)+12)=2
D=0
Fn15147(m,D,D,D,14,D)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
c= -1
goto b
t: *_i32(a,uint32(l0)+12)=2
C=0
Fn15147(m,C,C,C,14,C)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
c= -1
goto b
j:c=0
goto b
r:if l2==0{goto h
}
Z= *_i32(a,uint32(l3)+44)
if Z==l2{goto h
}
bd= *_i32(a,uint32(l3)+8)
if bd==8{goto h
}
aa= -1
Fn15753(m,l0,Z,0,l2,aa,aa)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
h:bf= *_i32(a,uint32(l3)+8)
switch bf-3{case 0:goto u
case 1:goto v
case 2:goto w
default:case 5:goto x
}
c: *_i32(a,uint32(l3)+44)=0
*_i64(a,uint32(l3)+36)=0
aK= *_i32(a,uint32(l0)+40)
l= *_i32(a,uint32(l0)+36)
if aK<l{goto y
}
if l<=0{goto z
}
if 536870911<uint32(l){goto t
}
aL=1
O=int32(uint32(l+aL)>>(uint(aL)%32))+l
A:cl= *_i32(a,uint32(l0)+44)
cm= *(*int32)(unsafe.Add(a,_consts[100]))
P=m.T0[cm].(func(*base.Module,int32,int32)int32)(m,cl,O<<2)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if P==0{goto B
}
*_i32(a,uint32(l0)+36)=O
*_i32(a,uint32(l0)+44)=P
cp= *_i32(a,uint32(l0)+40)
y=cp
aM=P
C: *_i32(a,uint32(l3))=y
*_i32(a,uint32(l0)+40)=y+1
*_i32(a,uint32(aM+y<<2))=l3
goto j
x:if l2!=0{j=l2
goto k
}
aq=Fn15747(m,l0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if aq!=0{j=aq
goto k
}
c= -1
goto b
w: *_i32(a,uint32(l3)+8)=2
bs= *_i32(a,uint32(l3)+44)
an= *_i32(a,uint32(l3)+36)
if an==0{goto D
}
ao=an
E:ap= -1
Fn15753(m,l0,bs,0,ao,ap,ap)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto c
v: *_i32(a,uint32(l3)+8)=2
bm= *_i32(a,uint32(l3)+36)
ah= *_i32(a,uint32(l3)+44)
if ah==0{goto F
}
ai=ah
G:aj= -1
Fn15753(m,l0,bm,0,ai,aj,aj)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
H:bp= *_i32(a,uint32(l3)+44)
ak= *_i32(a,uint32(l3)+36)
if ak==0{goto I
}
al=ak
J:am= -1
Fn15753(m,l0,bp,0,al,am,am)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto c
u: *_i32(a,uint32(l3)+8)=2
ab= *_i32(a,uint32(l3)+36)
if l2==0{goto K
}
ag= -1
Fn15753(m,l0,ab,0,l2,ag,ag)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto c
K:F=Fn15747(m,l0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if F!=0{goto L
}
M:bi= *_i32(a,uint32(l3)+44)
ad= *_i32(a,uint32(l0)+28)
if ad==0{goto N
}
ae=ad
O:af= -1
Fn15753(m,l0,bi,0,ae,af,af)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto c
L: *_i32(a,uint32(l0)+28)=F
ac= -1
Fn15753(m,l0,ab,0,F,ac,ac)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto M
N:G=Fn15747(m,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if G==0{goto c
}
*_i32(a,uint32(l0)+28)=G
ae=G
goto O
F:H=Fn15747(m,l0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if H==0{goto H
}
*_i32(a,uint32(l0)+28)=H
ai=H
goto G
I:I=Fn15747(m,l0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if I==0{goto c
}
*_i32(a,uint32(l0)+28)=I
al=I
goto J
D:J=Fn15747(m,l0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if J==0{goto c
}
*_i32(a,uint32(l0)+28)=J
ao=J
goto E
k:bw= *_i32(a,uint32(l3)+12)
if bw!=0{goto l
}
bx= *_i32(a,uint32(l3)+40)
if bx!=0{goto l
}
by= *(*int32)(unsafe.Add(a,_consts[0]))
b=m.T0[by].(func(*base.Module,int32)int32)(m,64)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if b==0{goto P
}
g=0
*_i64(a,uint32(b)+56)=g
*_i64(a,uint32(b)+48)=g
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
cQ= *_i64(a,uint32(l3)+4)
*_i64(a,uint32(b)+4)=cQ
cR= *_i64(a,uint32(l3)+12)
*_i64(a,uint32(b)+12)=cR
ar= *_i32(a,uint32(l3)+52)
if ar<=0{e=b
goto e
}
bB= *(*int32)(unsafe.Add(a,_consts[0]))
as=m.T0[bB].(func(*base.Module,int32)int32)(m,ar<<2)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(b)+56)=as
if as!=0{goto Q
}
*_i32(a,uint32(l0)+12)=2
u=0
Fn15147(m,u,u,u,14,u)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
R:Fn15757(m,b)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
e=0
e:if e==0{goto S
}
ax=0
*_i32(a,uint32(e)+16)=ax
*_i64(a,uint32(e)+8)=2
ay= -1
bX= *_i32(a,uint32(l3)+36)
bY=Fn15770(m,l0,bX,ax,e)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY<0{goto T
}
az= *_i32(a,uint32(l0)+28)
v=Fn15771(m,l0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if v<0{c=ay
goto b
}
b2= *_i32(a,uint32(l0)+68)
aA=b2+v<<3
b3= *_i32(a,uint32(l3)+12)
aB=1
*_i32(a,uint32(aA))=b3-aB
b4= *_i32(a,uint32(l3)+16)
*_i32(a,uint32(aA)+4)=b4-aB
aC= *_i32(a,uint32(l3)+44)
if aC==0{goto U
}
aD=aC
V:Fn15753(m,l0,az,0,aD,v,-1)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
W:Fn15753(m,l0,az,0,j,-1,v)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
aI=l3+36
X:ci= *_i32(a,uint32(aI))
aJ= -1
Fn15753(m,l0,ci,0,j,aJ,aJ)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
Y: *_i32(a,uint32(l3)+16)=0
*_i64(a,uint32(l3)+8)=2
*_i32(a,uint32(l0)+28)=j
goto c
l:w=Fn15771(m,l0)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if w<0{goto Z
}
b9= *_i32(a,uint32(l0)+68)
aE=b9+w<<3
ca= *_i32(a,uint32(l3)+12)
aF=1
*_i32(a,uint32(aE))=ca-aF
cb= *_i32(a,uint32(l3)+16)
*_i32(a,uint32(aE)+4)=cb-aF
cc= *_i32(a,uint32(l3)+44)
Fn15753(m,l0,cc,0,j,-1,w)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *_i32(a,uint32(l3)+44)
aG= *_i32(a,uint32(l3)+36)
if aG==0{goto aa
}
aH=aG
ab:Fn15753(m,l0,ce,0,aH,w,-1)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ac:ch= *_i32(a,uint32(l3)+12)
if ch!=0{goto Y
}
aI=l3+40
goto X
P: *_i32(a,uint32(l0)+12)=2
r=0
Fn15147(m,r,r,r,14,r)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
e=0
goto e
Q:bD= *_i32(a,uint32(l3)+52)
if bD<=0{e=b
goto e
}
k=E
at=E
ad:bE= *_i32(a,uint32(l3)+56)
i= *_i32(a,uint32(bE+k))
if i==0{goto m
}
bF= *_i32(a,uint32(i)+12)
bG= *_i32(a,uint32(i)+8)
bH= *_i32(a,uint32(i)+4)
bI= *_i32(a,uint32(i))
bJ= *(*int32)(unsafe.Add(a,_consts[0]))
d=m.T0[bJ].(func(*base.Module,int32)int32)(m,20)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if d==0{goto ae
}
*_i32(a,uint32(d)+12)=bF
*_i32(a,uint32(d)+8)=bG
*_i32(a,uint32(d)+4)=bH
*_i32(a,uint32(d))=bI
au= *_i32(a,uint32(i)+16)
if au==0{goto n
}
av=Fn15578(m,au)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(d)+16)=av
if av!=0{goto n
}
*_i32(a,uint32(l0)+12)=2
t=0
Fn15147(m,t,t,t,14,t)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
aw= *_i32(a,uint32(d)+16)
if aw!=0{goto af
}
ag:bQ= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[bQ].(func(*base.Module,int32))(m,d)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
m:bS= *_i32(a,uint32(b)+56)
*_i32(a,uint32(bS+k))=0
goto R
ah:e=b
goto e
n:K=at+1
*_i32(a,uint32(b)+52)=K
bT= *_i32(a,uint32(b)+56)
*_i32(a,uint32(bT+k))=d
bU= *_i32(a,uint32(l3)+52)
if K<bU{k=k+4
at=K
goto ad
}
goto ah
ae: *_i32(a,uint32(l0)+12)=2
s=0
Fn15147(m,s,s,s,14,s)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto m
af:bO= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[bO].(func(*base.Module,int32))(m,aw)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto ag
S:c= -1
goto b
T:Fn15757(m,e)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
c=ay
goto b
U:L=Fn15747(m,l0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if L==0{goto W
}
*_i32(a,uint32(l0)+28)=L
aD=L
goto V
Z:c= -1
goto b
aa:N=Fn15747(m,l0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if N==0{goto ac
}
*_i32(a,uint32(l0)+28)=N
aH=N
goto ab
y:ck= *_i32(a,uint32(l0)+44)
y=aK
aM=ck
goto C
z:O=4
goto A
B: *_i32(a,uint32(l0)+12)=2
x=0
Fn15147(m,x,x,x,14,x)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
c= -1
goto b
g:if l2!=0{z=l2
goto o
}
aP=Fn15747(m,l0)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if aP!=0{z=aP
goto o
}
c= -1
goto b
i:aO= -1
Fn15753(m,l0,l1,0,Q,aO,aO)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
*_i32(a,uint32(l0)+28)=Q
Fn15757(m,l3)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
c=E
goto b
o:aQ= *_i32(a,uint32(l3)+8)
if aQ&-2==4{goto ai
}
f=z
aS=aQ
aj:S=1
if aS!=8{n=S
goto f
}
cA= *_i32(a,uint32(l3)+12)
if cA!=0{n=S
goto f
}
aT= *_i32(a,uint32(l3)+16)
if aT<=0{n=S
goto f
}
aU=1
*_i32(a,uint32(l3)+12)=aU
aV=0
if aT!=aU{n=aV
goto f
}
*_i32(a,uint32(l3)+8)=3
n=aV
f:aW= -1
Fn15753(m,l0,l1,l3,f,aW,aW)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
*_i32(a,uint32(l0)+28)=z
cC= *_i32(a,uint32(l3)+8)
switch cC-3{case 0:goto ak
case 1:goto al
case 2:goto am
default:case 5:goto an
}
d:a2= *_i32(a,uint32(l0)+40)
o= *_i32(a,uint32(l0)+36)
if a2<o{goto ao
}
if o<=0{goto ap
}
if 536870911<uint32(o){goto s
}
a3=1
T=int32(uint32(o+a3)>>(uint(a3)%32))+o
aq:cJ= *_i32(a,uint32(l0)+44)
cK= *(*int32)(unsafe.Add(a,_consts[100]))
U=m.T0[cK].(func(*base.Module,int32,int32)int32)(m,cJ,T<<2)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if U==0{goto ar
}
*_i32(a,uint32(l0)+36)=T
*_i32(a,uint32(l0)+44)=U
cN= *_i32(a,uint32(l0)+40)
B=cN
a4=U
as: *_i32(a,uint32(l3))=B
*_i32(a,uint32(l0)+40)=B+1
*_i32(a,uint32(a4+B<<2))=l3
goto j
ai:R=Fn15747(m,l0)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if R==0{goto at
}
aR= -1
Fn15753(m,l0,R,0,z,aR,aR)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz= *_i32(a,uint32(l3)+8)
f=R
aS=cz
goto aj
at:c= -1
goto b
an:if n!=0{goto d
}
a1= -1
Fn15753(m,l0,l1,0,f,a1,a1)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
goto d
am: *_i32(a,uint32(l3)+8)=2
a0= -1
Fn15753(m,l0,f,l3,f,a0,a0)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto d
al: *_i32(a,uint32(l3)+8)=2
aY= -1
Fn15753(m,l0,l1,0,f,aY,aY)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
aZ= -1
Fn15753(m,l0,f,l3,f,aZ,aZ)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto d
ak: *_i32(a,uint32(l3)+8)=2
aX= -1
Fn15753(m,l0,l1,0,f,aX,aX)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto d
ao:cI= *_i32(a,uint32(l0)+44)
B=a2
a4=cI
goto as
ap:T=4
goto aq
ar: *_i32(a,uint32(l0)+12)=2
A=0
Fn15147(m,A,A,A,14,A)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
c= -1
goto b
}
func Fn15819(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aJ,aK,aL,b,f,al,aM,aN,aO,y,h,j,aP,aQ,aR,aS int32
var aT,aU,r,C,D,E,aV,aW,aX,aY,aZ,a0,s,F,G,H int32
var a1,am,i,k,a2,a3,a4,a5,a6,a7,t,I,J,K,a8,a9 int32
var ba,bb,bc,bd,u,L,N,O,be,an,bf,ao,ap,aq,ar,P int32
var bg,l,o,Q,as,R,S,at,T,au,U,V,bh,bi,bj,bk int32
var bl,z,av,bm,n,aw,ax,p,W,ay,X,Y,az,Z,aA,aa int32
var bn,bo,A,aB,q,bp,bq,br,aC,bs,aD,aE,aF,e,bt,aG int32
var bu,bv,bw,bx,by,bz,v,ab,ac,ad,bA,ae,bB,bC,bD,bE int32
var bF,w,af,ag,ah,bG,bH,bI,B,g,aH,bJ,bK,bL,bM,bN int32
var x,ai,aj,ak,bO,bP,c,d,aI,bQ int32
aJ=m.G0
aK=m.G4
if aJ-aK<65536{goto r
}
aL=m.G0
m.G0=aL-32
if l1!=0{goto s
}
b:bQ=m.G0
m.G0=bQ+32
return
r:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(l2))=1
goto b
s:b=l1
f=0
t:al= *_i32(a,uint32(b))
switch al{case 0:goto u
case 1:goto v
default:case 11,13:goto w
}
*_i32(a,uint32(b)+28)=l2
an= *_i32(a,uint32(b)+24)
if an!=0{goto x
}
ao=al
y:if ao==7{goto h
}
ap= *_i32(a,uint32(b)+36)
if ap==0{goto h
}
Fn15819(m,l0,ap,b)
a=m.M
h:aq= *_i32(a,uint32(b)+40)
if aq!=0{goto z
}
A:ar= *_i32(a,uint32(b))
if ar!=4{goto c
}
P= *_i32(a,uint32(b)+24)
if P==0{goto B
}
bg= *_i32(a,uint32(l0)+36)
l=P
C:if bg!=0{goto D
}
o=l
i:Q= *_i32(a,uint32(o))
as=10
if uint32(as)<=uint32(Q-as){goto E
}
R= *_i32(a,uint32(o)+24)
if R==0{goto d
}
S=R
F: *_i32(a,uint32(S)+28)=o
at= *_i32(a,uint32(S)+32)
if at!=0{S=at
goto F
}
o=R
goto i
a:aI= *_i32(a,uint32(c)+32)
if aI!=0{b=aI
f=d
goto t
}
goto b
c:if ar&-2!=18{e=b
goto e
}
q= *_i32(a,uint32(b)+24)
if q==0{goto G
}
bp= *_i32(a,uint32(q)+32)
if bp!=0{e=b
goto e
}
if l2|f==0{B=b
goto j
}
if f==0{goto H
}
bs= *_i32(a,uint32(b)+32)
*_i32(a,uint32(q)+32)=bs
aD=q
aE=f
aF=q
I: *_i32(a,uint32(aE)+32)=aD
e=aF
e:bt= *_i32(a,uint32(e))
switch bt{case 0:g=e
goto k
case 1:goto J
case 2:goto K
default:c=e
d=e
goto a
}
l:av= *_i32(a,uint32(z)+32)
if av==0{goto c
}
bm= *_i32(a,uint32(l0)+36)
n=av
aw=z
ax=z+32
L:if bm!=0{goto m
}
p=n
n:W= *_i32(a,uint32(p))
ay=10
if uint32(ay)<=uint32(W-ay){goto M
}
X= *_i32(a,uint32(p)+24)
if X==0{goto f
}
Y=X
N: *_i32(a,uint32(Y)+28)=p
az= *_i32(a,uint32(Y)+32)
if az!=0{Y=az
goto N
}
p=X
goto n
O:bl= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l2)+24)=bl
c=b
d=r
goto a
P:bk= *_i32(a,uint32(h)+32)
*_i32(a,uint32(j)+24)=bk
c=b
d=s
goto a
Q:bj= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l2)+24)=bj
c=b
d=t
goto a
R:bi= *_i32(a,uint32(i)+32)
*_i32(a,uint32(k)+24)=bi
c=b
d=u
goto a
u: *_i32(a,uint32(b)+28)=l2
if l2==0{goto S
}
am= *_i32(a,uint32(l2))
if uint32(am-15)<2{goto T
}
switch am-10{case 0:goto U
default:c=b
d=b
goto a
case 8,9:goto V
}
v: *_i32(a,uint32(b)+28)=l2
if l2==0{goto W
}
y= *_i32(a,uint32(l2))
if 19<uint32(y){goto X
}
if y!=10{goto Y
}
h= *_i32(a,uint32(l0)+48)
if h==0{goto Z
}
j= *_i32(a,uint32(h)+28)
if j==0{goto aa
}
aP= *_i32(a,uint32(j))
if aP==17{goto ab
}
c=b
d=b
goto a
w:aM=int32(*_u16(a,uint32(b)+48))
if aM!=65533{*_i32(a,uint32(l0)+48)=b
aN=65533
*_u16(a,uint32(b)+48)=uint16(aN)
aO= *_i32(a,uint32(b)+24)
Fn15819(m,l0,aO,b)
a=m.M
*_i32(a,uint32(l0)+48)=0
c=b
d=f
goto a
}
c=b
d=f
goto a
W:c=b
d=b
goto a
X:c=b
d=b
goto a
ab:if f!=0{goto ac
}
aX= *_i32(a,uint32(j)+36)
if h==aX{goto ad
}
aZ= *_i32(a,uint32(j)+40)
if h==aZ{goto ae
}
s=0
F= *_i32(a,uint32(j)+24)
if F==s{c=b
d=s
goto a
}
if h==F{goto P
}
G=F
af:H= *_i32(a,uint32(G)+32)
if H==0{c=b
d=s
goto a
}
if h!=H{G=H
goto af
}
a1= *_i32(a,uint32(h)+32)
*_i32(a,uint32(G)+32)=a1
c=b
d=s
goto a
ag:if f!=0{goto ah
}
aR= *_i32(a,uint32(l2)+36)
if b==aR{goto ai
}
aT= *_i32(a,uint32(l2)+40)
if b==aT{goto aj
}
r=0
C= *_i32(a,uint32(l2)+24)
if C==r{c=b
d=r
goto a
}
if b==C{goto O
}
D=C
ak:E= *_i32(a,uint32(D)+32)
if E==0{c=b
d=r
goto a
}
if b!=E{D=E
goto ak
}
aV= *_i32(a,uint32(b)+32)
*_i32(a,uint32(D)+32)=aV
c=b
d=r
goto a
Y:if y==17{goto ag
}
if int32(1)<<(uint(y)%32)&885504==0{c=b
d=b
goto a
}
goto g
Z:c=b
d=b
goto a
aa:c=b
d=b
goto a
ah:aQ= *_i32(a,uint32(b)+32)
*_i32(a,uint32(f)+32)=aQ
c=b
d=f
goto a
ai:aS= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l2)+36)=aS
c=b
d=0
goto a
aj:aU= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l2)+40)=aU
c=b
d=0
goto a
ac:aW= *_i32(a,uint32(h)+32)
*_i32(a,uint32(f)+32)=aW
c=b
d=f
goto a
ad:aY= *_i32(a,uint32(h)+32)
*_i32(a,uint32(j)+36)=aY
c=b
d=0
goto a
ae:a0= *_i32(a,uint32(h)+32)
*_i32(a,uint32(j)+40)=a0
c=b
d=0
goto a
S:c=b
d=b
goto a
T: *_i32(a,uint32(l2))=0
goto b
al:if f!=0{goto am
}
ba= *_i32(a,uint32(k)+36)
if i==ba{goto an
}
bc= *_i32(a,uint32(k)+40)
if i==bc{goto ao
}
u=0
L= *_i32(a,uint32(k)+24)
if L==u{c=b
d=u
goto a
}
if i==L{goto R
}
N=L
ap:O= *_i32(a,uint32(N)+32)
if O==0{c=b
d=u
goto a
}
if i!=O{N=O
goto ap
}
be= *_i32(a,uint32(i)+32)
*_i32(a,uint32(N)+32)=be
c=b
d=u
goto a
V:if f!=0{goto aq
}
a4= *_i32(a,uint32(l2)+36)
if b==a4{goto ar
}
a6= *_i32(a,uint32(l2)+40)
if b==a6{goto as
}
t=0
I= *_i32(a,uint32(l2)+24)
if I==t{c=b
d=t
goto a
}
if b==I{goto Q
}
J=I
at:K= *_i32(a,uint32(J)+32)
if K==0{c=b
d=t
goto a
}
if b!=K{J=K
goto at
}
a8= *_i32(a,uint32(b)+32)
*_i32(a,uint32(J)+32)=a8
c=b
d=t
goto a
U:i= *_i32(a,uint32(l0)+48)
if i==0{goto au
}
k= *_i32(a,uint32(i)+28)
if k==0{goto av
}
a2= *_i32(a,uint32(k))
if a2&-2==18{goto al
}
c=b
d=b
goto a
au:c=b
d=b
goto a
av:c=b
d=b
goto a
aq:a3= *_i32(a,uint32(b)+32)
*_i32(a,uint32(f)+32)=a3
c=b
d=f
goto a
ar:a5= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l2)+36)=a5
c=b
d=0
goto a
as:a7= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l2)+40)=a7
c=b
d=0
goto a
am:a9= *_i32(a,uint32(i)+32)
*_i32(a,uint32(f)+32)=a9
c=b
d=f
goto a
an:bb= *_i32(a,uint32(i)+32)
*_i32(a,uint32(k)+36)=bb
c=b
d=0
goto a
ao:bd= *_i32(a,uint32(i)+32)
*_i32(a,uint32(k)+40)=bd
c=b
d=0
goto a
x:Fn15819(m,l0,an,b)
a=m.M
bf= *_i32(a,uint32(b))
ao=bf
goto y
z:Fn15819(m,l0,aq,b)
a=m.M
goto A
B:c=b
d=b
goto a
D:z=P
goto l
aw:V= *_i32(a,uint32(l)+32)
*_i32(a,uint32(b)+24)=V
bh= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=l
*_i32(a,uint32(l)+32)=bh
if V!=0{l=V
goto C
}
goto c
d:if o==l{goto o
}
T=o
ax:au= *_i32(a,uint32(T)+32)
if au!=0{o=au
goto i
}
U= *_i32(a,uint32(T)+28)
if U==0{goto o
}
if U!=l{T=U
goto ax
}
o:goto aw
E:if 8<uint32(Q){goto d
}
if int32(1)<<(uint(Q)%32)&505!=0{z=l
goto l
}
goto d
p:aB= *_i32(a,uint32(A)+32)
if aB!=0{n=aB
aw=A
ax=A+32
goto L
}
goto c
m:A=n
goto p
ay:bn= *_i32(a,uint32(n)+32)
*_i32(a,uint32(ax))=bn
bo= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=n
*_i32(a,uint32(n)+32)=bo
A=aw
goto p
f:if p==n{goto q
}
Z=p
az:aA= *_i32(a,uint32(Z)+32)
if aA!=0{p=aA
goto n
}
aa= *_i32(a,uint32(Z)+28)
if aa==0{goto q
}
if aa!=n{Z=aa
goto az
}
q:goto ay
M:if 8<uint32(W){goto f
}
if int32(1)<<(uint(W)%32)&505!=0{goto m
}
goto f
k:if l2==0{goto aA
}
aH= *_i32(a,uint32(l2))
if uint32(aH-15)<2{goto aB
}
if 2<uint32(aH-17){goto aC
}
if f!=0{goto aD
}
bK= *_i32(a,uint32(l2)+36)
if g==bK{goto aE
}
bM= *_i32(a,uint32(l2)+40)
if g==bM{goto aF
}
x=0
ai= *_i32(a,uint32(l2)+24)
if ai==x{c=g
d=x
goto a
}
if g!=ai{goto aG
}
bP= *_i32(a,uint32(g)+32)
*_i32(a,uint32(l2)+24)=bP
c=g
d=x
goto a
j: *_i32(a,uint32(B))= -1
c=B
d=B
goto a
G: *_i32(a,uint32(b))=0
g=b
goto k
H:bq= *_i32(a,uint32(l2)+24)
if bq==q{e=b
goto e
}
*_i32(a,uint32(l2)+24)=q
br= *_i32(a,uint32(b)+32)
aC= *_i32(a,uint32(b)+24)
aD=br
aE=aC
aF=aC
goto I
aH:bI= *_i32(a,uint32(e)+32)
*_i32(a,uint32(l2)+24)=bI
c=e
d=w
goto a
aI:bH= *_i32(a,uint32(e)+32)
*_i32(a,uint32(l2)+24)=bH
c=e
d=v
goto a
J:if l2==0{goto aJ
}
ae= *_i32(a,uint32(l2))
if 19<uint32(ae){goto aK
}
if ae!=17{goto aL
}
if f!=0{goto aM
}
bC= *_i32(a,uint32(l2)+36)
if e==bC{goto aN
}
bE= *_i32(a,uint32(l2)+40)
if e==bE{goto aO
}
w=0
af= *_i32(a,uint32(l2)+24)
if af==w{c=e
d=w
goto a
}
if e==af{goto aH
}
ag=af
aP:ah= *_i32(a,uint32(ag)+32)
if ah==0{c=e
d=w
goto a
}
if e!=ah{ag=ah
goto aP
}
bG= *_i32(a,uint32(e)+32)
*_i32(a,uint32(ag)+32)=bG
c=e
d=w
goto a
K:aG= *_i32(a,uint32(e)+24)
if aG==0{goto aQ
}
bu= *_i32(a,uint32(aG))
if bu!=1{goto aR
}
if f!=0{goto aS
}
if l2==0{B=e
goto j
}
bw= *_i32(a,uint32(l2)+36)
if e==bw{goto aT
}
by= *_i32(a,uint32(l2)+40)
if e==by{goto aU
}
v=0
ab= *_i32(a,uint32(l2)+24)
if ab==v{c=e
d=v
goto a
}
if e==ab{goto aI
}
ac=ab
aV:ad= *_i32(a,uint32(ac)+32)
if ad==0{c=e
d=v
goto a
}
if e!=ad{ac=ad
goto aV
}
bA= *_i32(a,uint32(e)+32)
*_i32(a,uint32(ac)+32)=bA
c=e
d=v
goto a
aQ:c=e
d=e
goto a
aR:c=e
d=e
goto a
aS:bv= *_i32(a,uint32(e)+32)
*_i32(a,uint32(f)+32)=bv
c=e
d=f
goto a
aT:bx= *_i32(a,uint32(e)+32)
*_i32(a,uint32(l2)+36)=bx
c=e
d=0
goto a
aU:bz= *_i32(a,uint32(e)+32)
*_i32(a,uint32(l2)+40)=bz
c=e
d=0
goto a
aJ:c=e
d=e
goto a
aK:c=e
d=e
goto a
aL:if int32(1)<<(uint(ae)%32)&885504!=0{goto g
}
c=e
d=e
goto a
aM:bB= *_i32(a,uint32(e)+32)
*_i32(a,uint32(f)+32)=bB
c=e
d=f
goto a
aN:bD= *_i32(a,uint32(e)+32)
*_i32(a,uint32(l2)+36)=bD
c=e
d=0
goto a
aO:bF= *_i32(a,uint32(e)+32)
*_i32(a,uint32(l2)+40)=bF
c=e
d=0
goto a
aA:c=g
d=g
goto a
aB: *_i32(a,uint32(l2))=0
goto b
aC:c=g
d=g
goto a
aD:bJ= *_i32(a,uint32(g)+32)
*_i32(a,uint32(f)+32)=bJ
c=g
d=f
goto a
aE:bL= *_i32(a,uint32(g)+32)
*_i32(a,uint32(l2)+36)=bL
c=g
d=0
goto a
aF:bN= *_i32(a,uint32(g)+32)
*_i32(a,uint32(l2)+40)=bN
c=g
d=0
goto a
aG:aj=ai
aW:ak= *_i32(a,uint32(aj)+32)
if ak==0{c=g
d=x
goto a
}
if g!=ak{aj=ak
goto aW
}
bO= *_i32(a,uint32(g)+32)
*_i32(a,uint32(aj)+32)=bO
c=g
d=x
goto a
}
func Fn16668(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32,l17 int32)int32{a:=m.M
var a1,a2,a3,b,B,X,Y,Z,a4,aa,ab,a5,ac,ad,a6,a7 int32
var a8,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,p,aq,a9 int32
var q,ba,r,bb,e,f,g,C,s,bc,t,bd,D,be,bf,ar int32
var E,as,u,bg,v,bh,F,bi,bj,G,at,au,H,bk,h,bl int32
var bm,i,bn,bo,j,av,aw,bp,bq,c,I,ax,J,br,bs,ay int32
var az,K,bt,aA,aB,aC,bu,bv,aD,bw,aE,bx,d,aF,by,w int32
var bz,bA,L,bB,N,bC,bD,bE,bF,bG,O,P,aG,Q,bH,x int32
var aH,y,bI,bJ,bK,bL,bM,l,z,A,bN,R,aI,aJ,bO,aK int32
var bP,bQ,bR,aL,bS,bT,aM,bU,bV,bW,aN,aO,S,n,o,bX int32
var bY,T,bZ,b0,b1,b2,aP,b3,b4,b5,aQ,b6,b7,b8,b9,ca int32
var cb,U,cc,cd,aR,aS,aT,aU,ce,cf,aV,cg,V,aW,aX,ch int32
var ci,cj,W,ck,k int32
var cl,cm,cn,co,cp,cq,cr,cs,aY,ct,cu,cv,cw,cx,cy,aZ int64
var cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,a0,cL,cM,cN int64
var cO,cP,cQ int64
_=bV
a1=m.G0
a2=m.G4
if a1-a2<65536{goto o
}
a3=m.G0
b=a3-304
m.G0=b
B=0
*_i32(a,uint32(b)+60)=B
X= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+52)=B
*_i32(a,uint32(b)+48)=B
if l2==1{goto p
}
ab=16384
q: *_i32(a,uint32(b)+44)=ab
if l16!=0{goto r
}
ac=0
s:ad= *_i32(a,uint32(l0)+2712)
if ad==0{goto t
}
af=ad
u:if l2!=0{goto v
}
ag=2728
w:if l2!=0{goto x
}
ah=2720
y:if l2!=0{goto z
}
ai=40
A:ao=ag
ap=af
p=l0+ah
aq=ai
B:a9= *_i32(a,uint32(aq+l0))
q=b- -64
*_i64(a,uint32(q)+12)= -4294967288
*_i32(a,uint32(q)+8)=l0+2008
*_i32(a,uint32(q)+4)=2
*_i32(a,uint32(q))=8561775
ba= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+208)=ba
cl= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+200)=cl
cm= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+192)=cm
r=b- -64
*_i64(a,uint32(r)+12)= -4294967292
*_i32(a,uint32(r)+8)=l0+2016
*_i32(a,uint32(r)+4)=2
*_i32(a,uint32(r))=8972887
bb= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+228)=bb
cn= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+220)=cn
co= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+212)=co
e=b+272
f=b+252
g=b+232
C=base.B2i32(l2==0)
if l2==0{goto C
}
u=b- -64
*_i64(a,uint32(u)+12)= -4294967292
*_i32(a,uint32(u)+8)=l0+2788
*_i32(a,uint32(u)+4)=2
*_i32(a,uint32(u))=8858990
bg= *_i32(a,uint32(b)+80)
*_i32(a,uint32(g)+16)=bg
cv= *_i64(a,uint32(b)+72)
*_i64(a,uint32(g)+8)=cv
cw= *_i64(a,uint32(b)+64)
*_i64(a,uint32(g))=cw
v=b- -64
*_i64(a,uint32(v)+12)= -4294967292
*_i32(a,uint32(v)+8)=l0+2792
*_i32(a,uint32(v)+4)=2
*_i32(a,uint32(v))=8858979
bh= *_i32(a,uint32(b)+80)
*_i32(a,uint32(f)+16)=bh
cx= *_i64(a,uint32(b)+72)
*_i64(a,uint32(f)+8)=cx
cy= *_i64(a,uint32(b)+64)
*_i64(a,uint32(f))=cy
F=b- -64
*_i32(a,uint32(F)+16)=0
aZ=0
*_i64(a,uint32(F)+8)=aZ
*_i64(a,uint32(F))=aZ
bi= *_i32(a,uint32(b)+80)
*_i32(a,uint32(e)+16)=bi
cz= *_i64(a,uint32(b)+72)
*_i64(a,uint32(e)+8)=cz
cA= *_i64(a,uint32(b)+64)
*_i64(a,uint32(e))=cA
bj= *_i32(a,uint32(l0)+224)
G=int32(uint32(bj)>>10)&1
*_i32(a,uint32(b)+56)=G
at= *_i32(a,uint32(l0)+1012)
if at&2!=0{goto D
}
E:if at&8==0{H=G
goto h
}
au=G
F: *_i32(a,uint32(b)+48)=1
H=au
h:if H!=0{goto G
}
h=b- -64
H:bl= *_i32(a,uint32(b)+52)
if bl!=0{goto I
}
i=h
J:bn= *_i32(a,uint32(b)+48)
if bn!=0{goto K
}
j=i
L:if C==0{goto e
}
av= *_i32(a,uint32(l0)+1896)
if av==0{goto e
}
aw=int32(*_u8(a,uint32(av)+768))
if 3<uint32((aw-1)&255){goto e
}
*_i32(a,uint32(b)+44)=int32(256)<<(uint(aw)%32)
M: *_i64(a,uint32(b)+12)= -4294967292
*_i32(a,uint32(b)+8)=b+44
*_i32(a,uint32(b)+4)=2
*_i32(a,uint32(b))=8763120
bq= *_i32(a,uint32(b)+16)
*_i32(a,uint32(j)+16)=bq
cH= *_i64(a,uint32(b)+8)
*_i64(a,uint32(j)+8)=cH
cI= *_i64(a,uint32(b))
*_i64(a,uint32(j))=cI
c=j+20
N:I=0
ax= *_i32(a,uint32(l0)+60)
if base.B2i32(C==I)|base.B2i32(ax==I)==I{goto O
}
if l2!=1{d=c
goto b
}
if l3!=1{d=c
goto b
}
if ax!=0{d=c
goto b
}
bt= *_i32(a,uint32(l0)+1896)
aA= *_i32(a,uint32(bt)+756)
if aA!=0{aE=aA
goto i
}
aB= *_i32(a,uint32(l0)+1900)
if aB!=0{goto P
}
Q:Fn17928(m)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Fn17929(m,9135179,132,9142873)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
aD=0
Fn16899(m,l0,80,786691,aD,aD)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
*_i32(a,uint32(b)+40)=0
d=c
b:aF=l0+ao
*_i32(a,uint32(b)+16)=0
a0=0
*_i64(a,uint32(b)+8)=a0
*_i64(a,uint32(b))=a0
by= *_i32(a,uint32(b)+16)
*_i32(a,uint32(d)+16)=by
cL= *_i64(a,uint32(b)+8)
*_i64(a,uint32(d)+8)=cL
cM= *_i64(a,uint32(b))
*_i64(a,uint32(d))=cM
cN= *(*int64)(unsafe.Add(a,_consts[101]))
cO= *(*int64)(unsafe.Add(a,_consts[102]))
cP= *(*int64)(unsafe.Add(a,_consts[103]))
cQ= *(*int64)(unsafe.Add(a,_consts[104]))
w=ap
R:if l2==0{goto S
}
x=0
if l3==x{goto T
}
y=0
bI= *_i32(a,uint32(l0)+12)
bJ= *_i32(a,uint32(bI)+116)
bK= *_i32(a,uint32(bJ)+40)
if bK&8==y{l=x
z=y
A=y
goto f
}
bL= *_i32(a,uint32(l0)+2776)
bM=int32(*_u16(a,uint32(bL+2)))
l=x
z=y
A=bM
f: *_i64(a,uint32(b))=cQ
bN= *_i32(a,uint32(l0)+944)
if bN==0{goto U
}
*_i64(a,uint32(b)+8)=cP
R=2
aI=b+16
V: *_i64(a,uint32(aI))=cO
aJ=R+1
bO= *_i32(a,uint32(l0)+2780)
if bO!=0{goto W
}
aK=aJ
X: *_i64(a,uint32(b+aK<<3))=0
bP= *_i32(a,uint32(X))
bQ= *_i32(a,uint32(X)+672)
bR= *_i32(a,uint32(l0)+60)
aL=0
bS= *_i32(a,uint32(l0)+2716)
bT= *_i32(a,uint32(w))
aM=m.T0[bT].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,bP,bQ,l1,bR,l2,l3,A,l4,l5,l6,l7,l8,l9,l10,l11,l12,l13,l14,l15,ac,l17,l,a9,z,aL,aL,b- -64,b+192,b,l0,bS,b+60)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=Fn17198(m,l)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if aM!= -1{goto Y
}
aN=322
aO=1438
S= *_i32(a,uint32(p))
if S==w{n=aN
o=aO
goto d
}
if S==0{n=aN
o=aO
goto d
}
w=S
goto R
o:base.Wasm_trap_unreachable()
for{}
p:Y= *_i32(a,uint32(l0)+1896)
if Y==0{goto j
}
Z=int32(*_u8(a,uint32(Y)+768))
if 3<uint32((Z-1)&255){goto j
}
aa=int32(256)<<(uint(Z)%32)
Z:ab=aa
goto q
j:a4= *_i32(a,uint32(l0)+2044)
aa=a4
goto Z
r:a5= *_i32(a,uint32(l16)+8)
ac=a5
goto s
c:m.G0=b+304
return k
aa:Fn17928(m)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
Fn17929(m,9135179,1278,8653379)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
W=0
Fn17930(m,20,786691,W,W)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
k=W
goto c
ab:if l2!=0{goto ac
}
aj=2720
ad:ak=l0+aj
al= *_i32(a,uint32(ak))
if al==0{goto aa
}
if l2!=0{goto ae
}
am=2728
af:if l2!=0{goto ag
}
an=40
ah:ao=am
ap=al
p=ak
aq=an
goto B
t:if l3!=0{goto ab
}
a6= *_i32(a,uint32(l0)+12)
a7= *_i32(a,uint32(a6)+116)
a8=int32(*_u8(a,uint32(a7)+40))
if a8&8!=0{goto ai
}
ae=24122660
aj:af=ae
goto u
ai:ae=24122344
goto aj
v:ag=2732
goto w
x:ah=2724
goto y
z:ai=44
goto A
ac:aj=2724
goto ad
ae:am=2732
goto af
ag:an=44
goto ah
C:s=b- -64
*_i64(a,uint32(s)+12)= -4294967292
*_i32(a,uint32(s)+8)=l0+2740
*_i32(a,uint32(s)+4)=2
*_i32(a,uint32(s))=8763029
bc= *_i32(a,uint32(b)+80)
*_i32(a,uint32(g)+16)=bc
cp= *_i64(a,uint32(b)+72)
*_i64(a,uint32(g)+8)=cp
cq= *_i64(a,uint32(b)+64)
*_i64(a,uint32(g))=cq
t=b- -64
*_i64(a,uint32(t)+12)= -4294967292
*_i32(a,uint32(t)+8)=l0+2744
*_i32(a,uint32(t)+4)=1
*_i32(a,uint32(t))=9090312
bd= *_i32(a,uint32(b)+80)
*_i32(a,uint32(f)+16)=bd
cr= *_i64(a,uint32(b)+72)
*_i64(a,uint32(f)+8)=cr
cs= *_i64(a,uint32(b)+64)
*_i64(a,uint32(f))=cs
D=b- -64
*_i32(a,uint32(D)+16)=0
aY=0
*_i64(a,uint32(D)+8)=aY
*_i64(a,uint32(D))=aY
be= *_i32(a,uint32(b)+80)
*_i32(a,uint32(e)+16)=be
ct= *_i64(a,uint32(b)+72)
*_i64(a,uint32(e)+8)=ct
cu= *_i64(a,uint32(b)+64)
*_i64(a,uint32(e))=cu
bf= *_i32(a,uint32(l0)+224)
ar=1
E=int32(uint32(bf)>>8)&ar
*_i32(a,uint32(b)+56)=E
as= *_i32(a,uint32(l0)+1012)
if as&ar!=0{goto ak
}
al:if as&4!=0{au=E
goto F
}
H=E
goto h
ak: *_i32(a,uint32(b)+52)=1
goto al
D: *_i32(a,uint32(b)+52)=1
goto E
G: *_i64(a,uint32(b)+12)= -4294967292
*_i32(a,uint32(b)+8)=b+56
*_i32(a,uint32(b)+4)=1
*_i32(a,uint32(b))=8772048
bk= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+80)=bk
cB= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+72)=cB
cC= *_i64(a,uint32(b))
*_i64(a,uint32(b)+64)=cC
h=b+84
goto H
I: *_i64(a,uint32(b)+12)= -4294967292
*_i32(a,uint32(b)+8)=b+52
*_i32(a,uint32(b)+4)=1
*_i32(a,uint32(b))=9117882
bm= *_i32(a,uint32(b)+16)
*_i32(a,uint32(h)+16)=bm
cD= *_i64(a,uint32(b)+8)
*_i64(a,uint32(h)+8)=cD
cE= *_i64(a,uint32(b))
*_i64(a,uint32(h))=cE
i=h+20
goto J
K: *_i64(a,uint32(b)+12)= -4294967292
*_i32(a,uint32(b)+8)=b+48
*_i32(a,uint32(b)+4)=1
*_i32(a,uint32(b))=8967346
bo= *_i32(a,uint32(b)+16)
*_i32(a,uint32(i)+16)=bo
cF= *_i64(a,uint32(b)+8)
*_i64(a,uint32(i)+8)=cF
cG= *_i64(a,uint32(b))
*_i64(a,uint32(i))=cG
j=i+20
goto L
e:bp= *_i32(a,uint32(b)+44)
if bp==16384{c=j
goto N
}
goto M
k: *_i64(a,uint32(b)+12)= -4294967292
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+4)=2
*_i32(a,uint32(b))=9142882
bx= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c)+16)=bx
cJ= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+8)=cJ
cK= *_i64(a,uint32(b))
*_i64(a,uint32(c))=cK
d=c+20
goto b
O:if 2<=uint32(l3-1){d=c
goto b
}
J= *_i32(a,uint32(l0)+uint32(_consts[105]))
br= *_i32(a,uint32(l0)+2232)
if br==2{goto am
}
K=J
an: *_i32(a,uint32(b)+40)=K
if K!=0{goto k
}
d=c
goto b
am:bs= *_i32(a,uint32(l0)+1896)
ay= *_i32(a,uint32(bs)+756)
if uint32(J)<uint32(ay){goto ao
}
az=ay
ap:K=az
goto an
ao:az=J
goto ap
i: *_i32(a,uint32(b)+40)=aE
goto k
P:aC= *_i32(a,uint32(aB)+756)
if aC!=0{aE=aC
goto i
}
goto Q
a:return 0
aq:b0= *_i32(a,uint32(l0)+12)
b1= *_i32(a,uint32(b0)+116)
b2=int32(*_u8(a,uint32(b1)+40))
aP=0
if C|base.B2i32(b2&8==aP)==aP{goto ar
}
as:aQ= *_i32(a,uint32(p))
if aQ==0{goto g
}
b6= *_i32(a,uint32(aF))
b7= *_i32(a,uint32(aQ)+4)
b8=m.T0[b7].(func(*base.Module,int32)int32)(m,b6)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8!=0{goto g
}
Fn17928(m)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
Fn17929(m,9135179,1463,8653379)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
U=0
Fn16899(m,l0,80,786691,U,U)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
k=U
goto c
d:Fn17928(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn17929(m,9135179,o,8653379)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
T=0
Fn16899(m,l0,80,n,T,T)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
k=T
goto c
at:n=786691
o=1446
goto d
S:bz= *_i32(a,uint32(l0)+12)
bA= *_i32(a,uint32(bz)+116)
L= *_i32(a,uint32(bA)+40)
bB= *_i32(a,uint32(l0)+2736)
N=0
if l3==N{O=L
P=N
goto l
}
if L&8==0{O=L
P=N
goto l
}
bC= *_i32(a,uint32(l0)+2776)
bD=int32(*_u16(a,uint32(bC+0)))
bE= *_i32(a,uint32(l0)+12)
bF= *_i32(a,uint32(bE)+116)
bG= *_i32(a,uint32(bF)+40)
O=bG
P=bD
l:if O&8!=0{goto au
}
aG=24127388
av:Q=Fn17197(m,aG)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if Q==0{goto aw
}
*_i32(a,uint32(l0)+2736)=Q
l=bB
z=Q
A=P
goto f
au:aG=24127276
goto av
aw:n=786691
o=1385
goto d
T:aH=0
l=x
z=aH
A=aH
goto f
U:R=1
aI=b|8
goto V
W: *_i64(a,uint32(b+aJ<<3))=cN
aK=R+2
goto X
Y:switch aM+2{case 0:n=313
o=1426
goto d
default:goto at
case 3:goto aq
}
g: *_i32(a,uint32(p))=w
cd= *_i32(a,uint32(b)+60)
*_i32(a,uint32(aF))=cd
if l2==0{goto ax
}
aR=2724
ay:aS= *_i32(a,uint32(l0+aR))
if l2==0{goto az
}
aT=2732
aA:aU= *_i32(a,uint32(l0+aT))
ce= *_i32(a,uint32(l0)+464)
if ce!=0{goto aB
}
m:aV= *_i32(a,uint32(aS)+56)
if aV==0{goto n
}
m.T0[aV].(func(*base.Module,int32,int32))(m,aU,1)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
n:V=1
aW= *_i32(a,uint32(l0)+2048)
if aW==0{k=V
goto c
}
aX= *_i32(a,uint32(aS)+60)
if aX==0{k=V
goto c
}
m.T0[aX].(func(*base.Module,int32,int32))(m,aU,aW)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
k=V
goto c
ar:b3= *_i32(a,uint32(l0)+940)
b4= *_i32(a,uint32(b3)+276)
b5= *_i32(a,uint32(b4))
if b5!=0{goto g
}
goto as
ax:aR=2720
goto ay
az:aT=2728
goto aA
aB:cf= *_i32(a,uint32(l0)+596)
if cf!=0{goto n
}
goto m
goto m
}
func Fn17496(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var af,ag,ah,c,g,ai,aj,i,C,D,ak,al,am,an,ao,ap int32
var aq,E,ar,as,e,at,au,F,av,aw,ax,G,ay,H,t,k int32
var I,J,K,az,aA,aB,aC,u,L,N,aD,aE,aF,aG,aH,aI int32
var aJ,l,aK,aL,aM,aN,O,aO,aP,aQ,aR,aS,aT,aU,aV,aW int32
var aX,aY,P,aZ,a0,a1,v,Q,w,a2,x,a3,a4,a5,a6,a7 int32
var R,a8,a9,ba,bb,bc,bd,be,bf,n,o,bg,S,T,j,y int32
var bh,U,p,d,q,r,bi,bj,bk,bl,V,bm,z,W,X,bn int32
var bo,A,bp,bq,br,bs,Y,bt,bu,bv,Z,bw,bx,aa,by,f int32
var bz,bA,ab,bB,bC,bD,ac,bE,bF,bG,bH,bI,bJ,bK,bL,bM int32
var bN,bO,h,bP,bQ,bR,bS,bT,s,bU,bV,bW,bX,bY,bZ,ad int32
var ae,b0,b1,b2,B,b int32
_,_=be,bC
af=m.G0
ag=m.G4
if af-ag<65536{goto p
}
ah=m.G0
c=ah-80
m.G0=c
g= *_i32(a,uint32(l3)+16)
if g!=0{goto q
}
i=0
r:C=int32(*_i8(a,uint32(l3)))
D=C&255
if D==0{goto s
}
t:al= *_i32(a,uint32(l1))
if al==0{goto u
}
switch D{case 0:goto h
case 1,6:goto v
case 2:goto w
default:case 4:goto x
case 5:goto i
}
*_i32(a,uint32(c))=C
be=Fn17237(m,l0,9771684,c)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
b=0
b:m.G0=c+80
return b
p:base.Wasm_trap_unreachable()
for{}
q: *_i32(a,uint32(c)+76)=l7
*_i32(a,uint32(c)+68)=l0
*_i32(a,uint32(c)+72)=l2
ai= *_i32(a,uint32(g)+4)
aj= *_i32(a,uint32(g+ai&8)+16)
i=aj
goto r
c:b=1
goto b
e:if q!=5{goto y
}
bR=Fn17213(m,l0,9776186)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if 0<bR{goto c
}
b=e
goto b
j:if j&-9==258{goto z
}
y=j
A:if uint32(y)<=30{goto B
}
U=9524458
C:p=S
d=T
q=j
r=U
goto e
f:bg=int32(*_u8(a,uint32(l7)))
if bg&8!=0{S=l1
T=n
j=o
goto j
}
p=l1
d=n
q=o
r=0
goto e
v:if l6!=0{goto k
}
aS=Fn17497(m,l0,l2,l4,l5,l7)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS!=0{goto k
}
b=0
goto b
w:aI= *_i32(a,uint32(l1))
aJ= *_i32(a,uint32(l3)+4)
l= *_i32(a,uint32(aI+aJ))
if 0<=l{goto D
}
E: *_i32(a,uint32(c)+32)=l
aL=Fn17237(m,l0,9764130,c+32)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
b=base.B2i32(0<aL)
goto b
x:if l6==0{goto F
}
u=g
G:if u==0{goto l
}
L= *_i32(a,uint32(u)+24)
if L==0{goto l
}
N=m.T0[L].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,9844351,l7)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
switch N{case 0:b=N
goto b
default:goto c
case 2:goto H
}
i:e=0
at=Fn17497(m,l0,l2,l4,l5,l7)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{b=e
goto b
}
if g==0{goto m
}
F= *_i32(a,uint32(g)+28)
if F==0{goto m
}
av=m.T0[F].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l3,l2,l7)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{goto c
}
b=e
goto b
h:E= *_i32(a,uint32(l3)+8)
if E==0{goto i
}
ar=Fn17498(m,l0,l1,l2,E,l7)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto c
}
b=0
goto b
s:ak= *_i32(a,uint32(l3)+4)
if ak==1{goto h
}
goto t
u:am=int32(*_u8(a,uint32(l7)))
if am&1==0{goto c
}
if l6!=0{goto I
}
an=Fn17497(m,l0,l2,l4,l5,l7)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{b=0
goto b
}
I:ap=Fn17213(m,l0,9790062)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if 0<ap{goto c
}
b=0
goto b
a:return 0
m:ax=int32(*_u8(a,uint32(l3)))
if ax==5{goto J
}
H=1
t= *_i32(a,uint32(l3)+4)
if t==H{n=0
o=H
goto f
}
k= *_i32(a,uint32(l1))
if t!= -4{goto K
}
I=k+4
J= *_i32(a,uint32(k)+4)
K= *_i32(a,uint32(k))
az=int32(*_u8(a,uint32(l7)))
if az&16==0{S=I
T=J
j=K
goto j
}
p=I
d=J
q=K
r=0
goto e
J:G= *_i32(a,uint32(l1))
ay= *_i32(a,uint32(G)+4)
n=G
o=ay& -257
goto f
K:n=k
o=t
goto f
F:aA=Fn17497(m,l0,l2,l4,l5,l7)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{aC= *_i32(a,uint32(l3)+16)
u=aC
goto G
}
b=0
goto b
l:if l5==0{goto c
}
*_i32(a,uint32(c)+16)=l5
aG=Fn17237(m,l0,9739537,c+16)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if 0<aG{goto c
}
b=0
goto b
H:aE=Fn17213(m,l0,9843598)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if 0<aE{goto c
}
b=0
goto b
L:aN= *_i32(a,uint32(l3)+8)
O=aN+l*20
aO= *_i32(a,uint32(l1))
aP= *_i32(a,uint32(O)+8)
aQ=Fn17498(m,l0,aO+aP,l2,O,l7)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=0{goto c
}
b=0
goto b
D:aK= *_i32(a,uint32(l3)+12)
if l<aK{goto L
}
goto E
k:if l4|l5==0{goto n
}
aU=int32(*_u8(a,uint32(l7)))
if aU&2!=0{goto M
}
aX=Fn17213(m,l0,9843598)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if!(0<aX){b=0
goto b
}
n:if i==0{goto N
}
P=m.T0[i].(func(*base.Module,int32,int32,int32,int32)int32)(m,8,l1,l3,c+68)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
switch P{case 0:b=P
goto b
default:case 2:goto c
}
N:a0= *_i32(a,uint32(l3)+12)
if 0<a0{goto O
}
P:a9=int32(*_u8(a,uint32(l7)))
if a9&2!=0{goto Q
}
R:if i==0{goto c
}
bc=m.T0[i].(func(*base.Module,int32,int32,int32,int32)int32)(m,9,l1,l3,c+68)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc!=0{goto c
}
b=0
goto b
M:aV=Fn17213(m,l0,9721012)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if 0<aV{goto n
}
b=0
goto b
O:a1= *_i32(a,uint32(l3)+8)
v=0
Q=v
w=a1
S:a2= *_i32(a,uint32(l1))
x=Fn17135(m,a2,w,1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if x==0{b=v
goto b
}
a4= *_i32(a,uint32(l1))
a5= *_i32(a,uint32(x)+8)
a6=Fn17498(m,l0,a4+a5,l2+2,x,l7)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6==0{b=v
goto b
}
R=Q+1
a8= *_i32(a,uint32(l3)+12)
if R<a8{Q=R
w=w+20
goto S
}
goto P
Q: *_i32(a,uint32(c)+52)=9844351
*_i32(a,uint32(c)+48)=l2
ba=Fn17237(m,l0,9718253,c+48)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba<0{b=0
goto b
}
goto R
z:y=j&10
goto A
B:bh= *_i32(a,uint32(y<<2)+uint32(_consts[106]))
U=bh
goto C
T:bT=m.G0
s=bT-16
m.G0=s
bU= *_i32(a,uint32(d)+4)
if bU==3{goto U
}
bY=Fn17213(m,l0,9843598)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY<=0{goto g
}
V:ad=1
ae= *_i32(a,uint32(d))
if ae<=0{B=ad
goto o
}
b0= *_i32(a,uint32(d)+8)
b1=Fn17194(m,l0,b0,ae,l2+2)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if 0<b1{B=ad
goto o
}
g:B=0
o:m.G0=s+16
if B==0{b=e
goto b
}
goto c
y:if r!=0{goto W
}
X:switch q+3{case 0,19,20:goto Y
default:case 4:goto Z
case 5,13:goto aa
case 6,7:goto T
case 9:goto ab
case 26:goto ac
case 27:goto ad
}
bM= *_i32(a,uint32(l7)+16)
bN=Fn17027(m,l0,bM,d)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
h=bN
d:if h==0{b=e
goto b
}
bP=Fn17213(m,l0,9843598)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if 0<bP{goto c
}
b=e
goto b
W:bi=Fn17213(m,l0,r)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi<=0{b=e
goto b
}
bk=Fn17213(m,l0,9362624)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk<=0{b=e
goto b
}
goto X
Y:bG=Fn17213(m,l0,9843598)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG<=0{b=e
goto b
}
bI= *_i32(a,uint32(d)+8)
bJ= *_i32(a,uint32(d))
bK=Fn17058(m,l0,bI,bJ,l2,0)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if 0<bK{goto c
}
b=e
goto b
ab:aa= *_i32(a,uint32(p))
by=m.G0
f=by-96
m.G0=f
bz=Fn19065(m,aa)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
ab=Fn19058(m,bz)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC=Fn19064(m,f+16,80,aa,1)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if ab!=0{goto ae
}
ac=9844351
af: *_i32(a,uint32(f))=ac
*_i32(a,uint32(f)+4)=f+16
bE=Fn17237(m,l0,9520668,f)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
m.G0=f+96
h=base.B2i32(0<bE)
goto d
ad:bw=Fn17487(m,l0,d)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
h=bw
goto d
ac:bt= *_i32(a,uint32(d)+4)
if bt==23{goto ag
}
Z=0
ah:h=Z
goto d
aa:A=Fn19785(m,0,d)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if A!=0{goto ai
}
Y=0
aj:h=Y
goto d
Z:V= *_i32(a,uint32(p))
if V== -1{goto ak
}
z=V
al:if z!=0{goto am
}
W=9294062
an:if z== -1{goto ao
}
X=W
ap:bn=Fn17213(m,l0,X)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
h=base.B2i32(0<bn)
goto d
ak:bm= *_i32(a,uint32(l3)+20)
z=bm
goto al
am:W=9289887
goto an
ao:X=9188346
goto ap
ai:bq=Fn17213(m,l0,A)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn18829(m,A,9125330,398)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Y=base.B2i32(0<bq)
goto aj
ag:bu=Fn17494(m,l0,d)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Z=bu
goto ah
ae:ac=ab
goto af
U:bV= *_i32(a,uint32(d)+12)
*_i32(a,uint32(s))=bV&7
bW=Fn17237(m,l0,9823675,s)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if 0<bW{goto V
}
goto g
goto g
}
func Fn17498(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,A,b,j,q,B,C,D,E,F,k,r,G,f,l,H int32
var s,I,J,K,L,n,c,N,t,g,O,P,Q,o,R,S int32
var T,u,U,V,W,v,e,X,Y,h,Z,aa,ab,i,ac,ad int32
var ae,w,af,ag,x,ah,y,z,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,d int32
p=0
A=m.G0
b=A-80
m.G0=b
j= *_i32(a,uint32(l3))
q= *_i32(a,uint32(l4))
if q&128!=0{goto h
}
k=q
r=p
i:if k&64==0{goto j
}
f=p
k:if j&4096!=0{goto l
}
l=l1
m:if j&6!=0{goto n
}
ak= *_i32(a,uint32(l3)+16)
al=m.T0[ak].(func(*base.Module)int32)(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn17496(m,l0,l,l2,al,f,r,0,l4)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
d=an
b:m.G0=b+80
return d
h:B= *_i32(a,uint32(l3)+16)
C=m.T0[B].(func(*base.Module)int32)(m)
a=m.M
D=m.ExcPending
if D==0{E= *_i32(a,uint32(C)+24)
F= *_i32(a,uint32(l4))
k=F
r=E
goto i
}
a:return 0
j:G= *_i32(a,uint32(l3)+12)
f=G
goto k
l: *_i32(a,uint32(b)+76)=l1
l=b+76
goto m
c:ap=int32(*_u8(a,uint32(l4)))
if ap&2==0{goto e
}
*_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=l2
aq=Fn17237(m,l0,9718253,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if 0<aq{goto e
}
d=0
goto b
n:if f==0{goto f
}
if k&4!=0{goto o
}
*_i32(a,uint32(b)+40)=f
*_i32(a,uint32(b)+36)=9844351
*_i32(a,uint32(b)+32)=l2
K=Fn17237(m,l0,9792191,b+32)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if!(0<K){d=0
goto b
}
f:n=l2+2
c= *_i32(a,uint32(l))
if c==0{goto p
}
N= *_i32(a,uint32(c))
t=N
q:if 0<t{goto r
}
*_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=n
if c!=0{goto s
}
z=9188351
t: *_i32(a,uint32(b)+24)=z
ai=Fn17237(m,l0,9777823,b+16)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if 0<ai{goto c
}
d=0
goto b
o:H= *_i32(a,uint32(l3)+12)
*_i32(a,uint32(b)+60)=H
*_i32(a,uint32(b)+52)=9844351
*_i32(a,uint32(b)+48)=l2
if j&2!=0{goto u
}
s=9308009
v: *_i32(a,uint32(b)+56)=s
I=Fn17237(m,l0,9720511,b+48)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if 0<I{goto f
}
d=0
goto b
u:s=9194927
goto v
p:t= -1
goto q
r:g=0
if c==g{o=g
goto g
}
O= *_i32(a,uint32(c))
if O<=g{o=g
goto g
}
P= *_i32(a,uint32(c)+4)
Q= *_i32(a,uint32(P+0))
o=Q
g: *_i32(a,uint32(b)+72)=o
R= *_i32(a,uint32(l3)+16)
S=m.T0[R].(func(*base.Module)int32)(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
u=0
U=Fn17496(m,l0,b+72,n,S,u,u,1,l4)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto w
}
if c==0{goto x
}
W= *_i32(a,uint32(c))
v=W
y:if v<2{goto c
}
e=1
z:X=Fn17213(m,l0,9843598)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X<=0{goto A
}
h=0
if c==h{i=h
goto d
}
if e<0{i=h
goto d
}
Z= *_i32(a,uint32(c))
if Z<=e{i=h
goto d
}
aa= *_i32(a,uint32(c)+4)
ab= *_i32(a,uint32(aa+e<<2))
i=ab
d: *_i32(a,uint32(b)+72)=i
ac= *_i32(a,uint32(l3)+16)
ad=m.T0[ac].(func(*base.Module)int32)(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
w=0
af=Fn17496(m,l0,b+72,n,ad,w,w,1,l4)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{d=0
goto b
}
x=e+1
if c==0{goto B
}
ah= *_i32(a,uint32(c))
y=ah
C:if x<y{e=x
goto z
}
goto c
w:d=0
goto b
x:v= -1
goto y
A:d=0
goto b
B:y= -1
goto C
s:z=9166909
goto t
e:d=1
goto b
}
func Fn18332(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aX,l,b,g,h,i,j,f,n int32
var aY,aZ,e,o,c,a0,a1,p,d,a2,a3,q,a4,a5,a6,a7 int64
var a8,a9,ba,bb,r,bc,bd,s,t,u,v,k,w,be,bf,x int64
var bg,bh,y,bi,bj,z,A,bk,bl,B,bm,bn,bo,bp,bq,br int64
var C,bs,bt,D,E,F,G,H,I,J,K,L,N,O,P,Q int64
var R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag int64
var ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw int64
var ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM int64
var aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW int64
aX=m.G0
l=192
b=aX-l
m.G0=b
aY= *_i64(a,uint32(l0)+120)
aZ= *_i64(a,uint32(l0)+56)
e=144115188075855870
o=aY-aZ+e
c=72057594037927935
a0= *_i64(a,uint32(l0)+112)
a1= *_i64(a,uint32(l0)+48)
p=a0-a1+e
d=56
*_i64(a,uint32(b)+120)=o&c+int64(uint64(p)>>(uint(d)%64))
a2= *_i64(a,uint32(l0)+104)
a3= *_i64(a,uint32(l0)+40)
q=a2-a3+e
*_i64(a,uint32(b)+112)=p&c+int64(uint64(q)>>(uint(d)%64))
a4= *_i64(a,uint32(l0)+32)
a5= *_i64(a,uint32(l0)+96)
a6= *_i64(a,uint32(l0))
a7= *_i64(a,uint32(l0)+64)
a8= *_i64(a,uint32(l0)+8)
a9= *_i64(a,uint32(l0)+72)
ba= *_i64(a,uint32(l0)+88)
bb= *_i64(a,uint32(l0)+24)
r=ba-bb+e
bc= *_i64(a,uint32(l0)+80)
bd= *_i64(a,uint32(l0)+16)
s=bc-bd+e
*_i64(a,uint32(b)+88)=r&c+int64(uint64(s)>>(uint(d)%64))
t=a9-a8+e
*_i64(a,uint32(b)+80)=s&c+int64(uint64(t)>>(uint(d)%64))
u=a7-a6+e
*_i64(a,uint32(b)+72)=t&c+int64(uint64(u)>>(uint(d)%64))
v=int64(uint64(o)>>(uint(d)%64))
*_i64(a,uint32(b)+64)=v+u&c
k=144115188075855868
w=a5-a4+v+k
*_i64(a,uint32(b)+96)=w&c+int64(uint64(r)>>(uint(d)%64))
*_i64(a,uint32(b)+104)=q&c+int64(uint64(w)>>(uint(d)%64))
g=128
h=b+g
i= -64
j=b-i
Fn18313(m,h,l1,j)
a=m.M
be= *_i64(a,uint32(l0)+120)
bf= *_i64(a,uint32(l0)+56)
x=be+bf
bg= *_i64(a,uint32(l0)+112)
bh= *_i64(a,uint32(l0)+48)
y=bg+bh
*_i64(a,uint32(b)+120)=x&c+int64(uint64(y)>>(uint(d)%64))
bi= *_i64(a,uint32(l0)+104)
bj= *_i64(a,uint32(l0)+40)
z=bi+bj
*_i64(a,uint32(b)+112)=y&c+int64(uint64(z)>>(uint(d)%64))
A=int64(uint64(x)>>(uint(d)%64))
bk= *_i64(a,uint32(l0)+96)
bl= *_i64(a,uint32(l0)+32)
B=A+(bk+bl)
*_i64(a,uint32(b)+104)=z&c+int64(uint64(B)>>(uint(d)%64))
bm= *_i64(a,uint32(l0)+64)
bn= *_i64(a,uint32(l0))
bo= *_i64(a,uint32(l0)+72)
bp= *_i64(a,uint32(l0)+8)
bq= *_i64(a,uint32(l0)+88)
br= *_i64(a,uint32(l0)+24)
C=bq+br
bs= *_i64(a,uint32(l0)+80)
bt= *_i64(a,uint32(l0)+16)
D=bs+bt
*_i64(a,uint32(b)+88)=C&c+int64(uint64(D)>>(uint(d)%64))
*_i64(a,uint32(b)+96)=B&c+int64(uint64(C)>>(uint(d)%64))
E=bo+bp
*_i64(a,uint32(b)+80)=D&c+int64(uint64(E)>>(uint(d)%64))
F=bm+bn
*_i64(a,uint32(b)+72)=E&c+int64(uint64(F)>>(uint(d)%64))
*_i64(a,uint32(b)+64)=F&c+A
f=l0-i
Fn18313(m,f,l1-i,j)
a=m.M
n=l0+l
Fn18313(m,l0,l1+g,n)
a=m.M
G= *_i64(a,uint32(l0)+120)
H= *_i64(a,uint32(b)+184)
I=G+H
J= *_i64(a,uint32(l0)+112)
K= *_i64(a,uint32(b)+176)
L=J+K
*_i64(a,uint32(b)+56)=I&c+int64(uint64(L)>>(uint(d)%64))
N= *_i64(a,uint32(l0)+104)
O= *_i64(a,uint32(b)+168)
P=N+O
*_i64(a,uint32(b)+48)=L&c+int64(uint64(P)>>(uint(d)%64))
Q=int64(uint64(I)>>(uint(d)%64))
R= *_i64(a,uint32(l0)+96)
S= *_i64(a,uint32(b)+160)
T=Q+(R+S)
*_i64(a,uint32(b)+40)=P&c+int64(uint64(T)>>(uint(d)%64))
U= *_i64(a,uint32(l0)+64)
V= *_i64(a,uint32(l0)+72)
W= *_i64(a,uint32(b)+128)
X= *_i64(a,uint32(b)+136)
Y= *_i64(a,uint32(l0)+88)
Z= *_i64(a,uint32(b)+152)
aa=Y+Z
ab= *_i64(a,uint32(l0)+80)
ac= *_i64(a,uint32(b)+144)
ad=ab+ac
*_i64(a,uint32(b)+24)=aa&c+int64(uint64(ad)>>(uint(d)%64))
*_i64(a,uint32(b)+32)=T&c+int64(uint64(aa)>>(uint(d)%64))
ae=V+X
*_i64(a,uint32(b)+16)=ad&c+int64(uint64(ae)>>(uint(d)%64))
af=U+W
*_i64(a,uint32(b)+8)=ae&c+int64(uint64(af)>>(uint(d)%64))
*_i64(a,uint32(b))=af&c+Q
ag=G-H+e
ah=J-K+e
*_i64(a,uint32(b)+120)=ag&c+int64(uint64(ah)>>(uint(d)%64))
ai=N-O+e
*_i64(a,uint32(b)+112)=ah&c+int64(uint64(ai)>>(uint(d)%64))
aj=Y-Z+e
ak=ab-ac+e
*_i64(a,uint32(b)+88)=aj&c+int64(uint64(ak)>>(uint(d)%64))
al=V-X+e
*_i64(a,uint32(b)+80)=ak&c+int64(uint64(al)>>(uint(d)%64))
am=U-W+e
*_i64(a,uint32(b)+72)=al&c+int64(uint64(am)>>(uint(d)%64))
an=int64(uint64(ag)>>(uint(d)%64))
*_i64(a,uint32(b)+64)=an+am&c
ao=R-S+an+k
*_i64(a,uint32(b)+104)=ai&c+int64(uint64(ao)>>(uint(d)%64))
*_i64(a,uint32(b)+96)=ao&c+int64(uint64(aj)>>(uint(d)%64))
ap= *_i64(a,uint32(l0)+160)
aq= *_i64(a,uint32(l0)+32)
ar= *_i64(a,uint32(l0)+128)
as= *_i64(a,uint32(l0))
at= *_i64(a,uint32(l0)+136)
au= *_i64(a,uint32(l0)+8)
av= *_i64(a,uint32(l0)+152)
aw= *_i64(a,uint32(l0)+24)
ax= *_i64(a,uint32(l0)+144)
ay= *_i64(a,uint32(l0)+16)
az= *_i64(a,uint32(l0)+184)
aA= *_i64(a,uint32(l0)+56)
aB= *_i64(a,uint32(l0)+176)
aC= *_i64(a,uint32(l0)+48)
aD=aB-aC+e
aE= *_i64(a,uint32(l0)+168)
aF= *_i64(a,uint32(l0)+40)
aG=aE-aF+e
*_i64(a,uint32(l0)+112)=aD&c+int64(uint64(aG)>>(uint(d)%64))
aH=az-aA+e
*_i64(a,uint32(l0)+120)=aH&c+int64(uint64(aD)>>(uint(d)%64))
aI=av-aw+e
aJ=ax-ay+e
*_i64(a,uint32(l0)+88)=aI&c+int64(uint64(aJ)>>(uint(d)%64))
aK=at-au+e
*_i64(a,uint32(l0)+80)=aJ&c+int64(uint64(aK)>>(uint(d)%64))
aL=ar-as+e
*_i64(a,uint32(l0)+72)=aK&c+int64(uint64(aL)>>(uint(d)%64))
aM=int64(uint64(aH)>>(uint(d)%64))
*_i64(a,uint32(l0)+64)=aM+aL&c
aN=ap-aq+aM+k
*_i64(a,uint32(l0)+104)=aG&c+int64(uint64(aN)>>(uint(d)%64))
*_i64(a,uint32(l0)+96)=aN&c+int64(uint64(aI)>>(uint(d)%64))
aO=az+aA
aP=aB+aC
*_i64(a,uint32(b)+184)=aO&c+int64(uint64(aP)>>(uint(d)%64))
aQ=aF+aE
*_i64(a,uint32(b)+176)=aP&c+int64(uint64(aQ)>>(uint(d)%64))
aR=av+aw
aS=ax+ay
*_i64(a,uint32(b)+152)=aR&c+int64(uint64(aS)>>(uint(d)%64))
aT=at+au
*_i64(a,uint32(b)+144)=aS&c+int64(uint64(aT)>>(uint(d)%64))
aU=ar+as
*_i64(a,uint32(b)+136)=aT&c+int64(uint64(aU)>>(uint(d)%64))
aV=int64(uint64(aO)>>(uint(d)%64))
*_i64(a,uint32(b)+128)=aU&c+aV
aW=ap+aq+aV
*_i64(a,uint32(b)+168)=aQ&c+int64(uint64(aW)>>(uint(d)%64))
*_i64(a,uint32(b)+160)=aW&c+int64(uint64(aR)>>(uint(d)%64))
Fn18313(m,l0+g,h,f)
a=m.M
Fn18313(m,l0,f,j)
a=m.M
Fn18313(m,f,h,b)
a=m.M
if l2==0{Fn18313(m,n,b- -64,b)
a=m.M
}else{}
m.G0=b+192
return
}
func Fn18337(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aX,l,b,g,h,i,j,f,n int32
var aY,aZ,e,o,c,a0,a1,p,d,a2,a3,q,a4,a5,a6,a7 int64
var a8,a9,ba,bb,r,bc,bd,s,t,u,v,k,w,be,bf,x int64
var bg,bh,y,bi,bj,z,A,bk,bl,B,bm,bn,bo,bp,bq,br int64
var C,bs,bt,D,E,F,G,H,I,J,K,L,N,O,P,Q int64
var R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag int64
var ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw int64
var ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM int64
var aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW int64
aX=m.G0
l=192
b=aX-l
m.G0=b
aY= *_i64(a,uint32(l0)+120)
aZ= *_i64(a,uint32(l0)+56)
e=144115188075855870
o=aY-aZ+e
c=72057594037927935
a0= *_i64(a,uint32(l0)+112)
a1= *_i64(a,uint32(l0)+48)
p=a0-a1+e
d=56
*_i64(a,uint32(b)+120)=o&c+int64(uint64(p)>>(uint(d)%64))
a2= *_i64(a,uint32(l0)+104)
a3= *_i64(a,uint32(l0)+40)
q=a2-a3+e
*_i64(a,uint32(b)+112)=p&c+int64(uint64(q)>>(uint(d)%64))
a4= *_i64(a,uint32(l0)+32)
a5= *_i64(a,uint32(l0)+96)
a6= *_i64(a,uint32(l0))
a7= *_i64(a,uint32(l0)+64)
a8= *_i64(a,uint32(l0)+8)
a9= *_i64(a,uint32(l0)+72)
ba= *_i64(a,uint32(l0)+88)
bb= *_i64(a,uint32(l0)+24)
r=ba-bb+e
bc= *_i64(a,uint32(l0)+80)
bd= *_i64(a,uint32(l0)+16)
s=bc-bd+e
*_i64(a,uint32(b)+88)=r&c+int64(uint64(s)>>(uint(d)%64))
t=a9-a8+e
*_i64(a,uint32(b)+80)=s&c+int64(uint64(t)>>(uint(d)%64))
u=a7-a6+e
*_i64(a,uint32(b)+72)=t&c+int64(uint64(u)>>(uint(d)%64))
v=int64(uint64(o)>>(uint(d)%64))
*_i64(a,uint32(b)+64)=v+u&c
k=144115188075855868
w=a5-a4+v+k
*_i64(a,uint32(b)+96)=w&c+int64(uint64(r)>>(uint(d)%64))
*_i64(a,uint32(b)+104)=q&c+int64(uint64(w)>>(uint(d)%64))
g=128
h=b+g
i= -64
j=b-i
Fn18313(m,h,l1-i,j)
a=m.M
be= *_i64(a,uint32(l0)+120)
bf= *_i64(a,uint32(l0)+56)
x=be+bf
bg= *_i64(a,uint32(l0)+112)
bh= *_i64(a,uint32(l0)+48)
y=bg+bh
*_i64(a,uint32(b)+120)=x&c+int64(uint64(y)>>(uint(d)%64))
bi= *_i64(a,uint32(l0)+104)
bj= *_i64(a,uint32(l0)+40)
z=bi+bj
*_i64(a,uint32(b)+112)=y&c+int64(uint64(z)>>(uint(d)%64))
A=int64(uint64(x)>>(uint(d)%64))
bk= *_i64(a,uint32(l0)+96)
bl= *_i64(a,uint32(l0)+32)
B=A+(bk+bl)
*_i64(a,uint32(b)+104)=z&c+int64(uint64(B)>>(uint(d)%64))
bm= *_i64(a,uint32(l0)+64)
bn= *_i64(a,uint32(l0))
bo= *_i64(a,uint32(l0)+72)
bp= *_i64(a,uint32(l0)+8)
bq= *_i64(a,uint32(l0)+88)
br= *_i64(a,uint32(l0)+24)
C=bq+br
bs= *_i64(a,uint32(l0)+80)
bt= *_i64(a,uint32(l0)+16)
D=bs+bt
*_i64(a,uint32(b)+88)=C&c+int64(uint64(D)>>(uint(d)%64))
*_i64(a,uint32(b)+96)=B&c+int64(uint64(C)>>(uint(d)%64))
E=bo+bp
*_i64(a,uint32(b)+80)=D&c+int64(uint64(E)>>(uint(d)%64))
F=bm+bn
*_i64(a,uint32(b)+72)=E&c+int64(uint64(F)>>(uint(d)%64))
*_i64(a,uint32(b)+64)=F&c+A
f=l0-i
Fn18313(m,f,l1,j)
a=m.M
n=l0+l
Fn18313(m,l0,l1+g,n)
a=m.M
G= *_i64(a,uint32(l0)+120)
H= *_i64(a,uint32(b)+184)
I=G+H
J= *_i64(a,uint32(l0)+112)
K= *_i64(a,uint32(b)+176)
L=J+K
*_i64(a,uint32(b)+56)=I&c+int64(uint64(L)>>(uint(d)%64))
N= *_i64(a,uint32(l0)+104)
O= *_i64(a,uint32(b)+168)
P=N+O
*_i64(a,uint32(b)+48)=L&c+int64(uint64(P)>>(uint(d)%64))
Q=int64(uint64(I)>>(uint(d)%64))
R= *_i64(a,uint32(l0)+96)
S= *_i64(a,uint32(b)+160)
T=Q+(R+S)
*_i64(a,uint32(b)+40)=P&c+int64(uint64(T)>>(uint(d)%64))
U= *_i64(a,uint32(l0)+64)
V= *_i64(a,uint32(l0)+72)
W= *_i64(a,uint32(b)+128)
X= *_i64(a,uint32(b)+136)
Y= *_i64(a,uint32(l0)+88)
Z= *_i64(a,uint32(b)+152)
aa=Y+Z
ab= *_i64(a,uint32(l0)+80)
ac= *_i64(a,uint32(b)+144)
ad=ab+ac
*_i64(a,uint32(b)+24)=aa&c+int64(uint64(ad)>>(uint(d)%64))
*_i64(a,uint32(b)+32)=T&c+int64(uint64(aa)>>(uint(d)%64))
ae=V+X
*_i64(a,uint32(b)+16)=ad&c+int64(uint64(ae)>>(uint(d)%64))
af=U+W
*_i64(a,uint32(b)+8)=ae&c+int64(uint64(af)>>(uint(d)%64))
*_i64(a,uint32(b))=af&c+Q
ag=G-H+e
ah=J-K+e
*_i64(a,uint32(b)+120)=ag&c+int64(uint64(ah)>>(uint(d)%64))
ai=N-O+e
*_i64(a,uint32(b)+112)=ah&c+int64(uint64(ai)>>(uint(d)%64))
aj=Y-Z+e
ak=ab-ac+e
*_i64(a,uint32(b)+88)=aj&c+int64(uint64(ak)>>(uint(d)%64))
al=V-X+e
*_i64(a,uint32(b)+80)=ak&c+int64(uint64(al)>>(uint(d)%64))
am=U-W+e
*_i64(a,uint32(b)+72)=al&c+int64(uint64(am)>>(uint(d)%64))
an=int64(uint64(ag)>>(uint(d)%64))
*_i64(a,uint32(b)+64)=an+am&c
ao=R-S+an+k
*_i64(a,uint32(b)+104)=ai&c+int64(uint64(ao)>>(uint(d)%64))
*_i64(a,uint32(b)+96)=ao&c+int64(uint64(aj)>>(uint(d)%64))
ap= *_i64(a,uint32(l0)+160)
aq= *_i64(a,uint32(l0)+32)
ar= *_i64(a,uint32(l0)+128)
as= *_i64(a,uint32(l0))
at= *_i64(a,uint32(l0)+136)
au= *_i64(a,uint32(l0)+8)
av= *_i64(a,uint32(l0)+144)
aw= *_i64(a,uint32(l0)+16)
ax= *_i64(a,uint32(l0)+152)
ay= *_i64(a,uint32(l0)+24)
az= *_i64(a,uint32(l0)+184)
aA= *_i64(a,uint32(l0)+56)
aB= *_i64(a,uint32(l0)+48)
aC= *_i64(a,uint32(l0)+176)
aD=aB+aC
aE= *_i64(a,uint32(l0)+40)
aF= *_i64(a,uint32(l0)+168)
aG=aE+aF
*_i64(a,uint32(l0)+112)=aD&c+int64(uint64(aG)>>(uint(d)%64))
aH=aA+az
*_i64(a,uint32(l0)+120)=int64(uint64(aD)>>(uint(d)%64))+aH&c
aI=ax+ay
aJ=av+aw
*_i64(a,uint32(l0)+88)=aI&c+int64(uint64(aJ)>>(uint(d)%64))
aK=at+au
*_i64(a,uint32(l0)+80)=aJ&c+int64(uint64(aK)>>(uint(d)%64))
aL=ar+as
*_i64(a,uint32(l0)+72)=aK&c+int64(uint64(aL)>>(uint(d)%64))
aM=int64(uint64(aH)>>(uint(d)%64))
*_i64(a,uint32(l0)+64)=aM+aL&c
aN=ap+aq+aM
*_i64(a,uint32(l0)+104)=aG&c+int64(uint64(aN)>>(uint(d)%64))
*_i64(a,uint32(l0)+96)=aN&c+int64(uint64(aI)>>(uint(d)%64))
aO=az-aA+e
aP=aC-aB+e
*_i64(a,uint32(b)+184)=aO&c+int64(uint64(aP)>>(uint(d)%64))
aQ=aF-aE+e
*_i64(a,uint32(b)+176)=aP&c+int64(uint64(aQ)>>(uint(d)%64))
aR=ax-ay+e
aS=av-aw+e
*_i64(a,uint32(b)+152)=aR&c+int64(uint64(aS)>>(uint(d)%64))
aT=at-au+e
*_i64(a,uint32(b)+144)=aS&c+int64(uint64(aT)>>(uint(d)%64))
aU=ar-as+e
*_i64(a,uint32(b)+136)=aT&c+int64(uint64(aU)>>(uint(d)%64))
aV=int64(uint64(aO)>>(uint(d)%64))
*_i64(a,uint32(b)+128)=aV+aU&c
aW=ap-aq+aV+k
*_i64(a,uint32(b)+168)=aQ&c+int64(uint64(aW)>>(uint(d)%64))
*_i64(a,uint32(b)+160)=aW&c+int64(uint64(aR)>>(uint(d)%64))
Fn18313(m,l0+g,h,f)
a=m.M
Fn18313(m,l0,f,j)
a=m.M
Fn18313(m,f,h,b)
a=m.M
if l2==0{Fn18313(m,n,b- -64,b)
a=m.M
}else{}
m.G0=b+192
return
}
func Fn18681(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var y,cw,z,cx,P,bb,bc,K,S,ah,cy,c,cz,ai,aA,cA int32
var bd,A,cB,cC,be,cD,cE,cF,cG,cH,cI,bf,cJ,e,cK,b int32
var cL,bg,cM,r,cN,aB,cO,aC,cP,cQ,cR,T,cS,bh,G,cT int32
var bi,cU,aD,cV,cW,aE,C,bj,cX,L,cY,D,cZ,p,c0,bk int32
var c1,bl,bm,bn,h,aj,bo,c2,c3,c4,Q,c5,E,aF,N,c6 int32
var U,bp,bq,V,c7,c8,br,bs,W,bt,bu,X,c9,da,db,dc int32
var dd,de,df,dg,dh,di,dj,dk,bv,dl,dm,R,aG,aH,Y,bw int32
var bx,aI,ak,dn,Z,by,bz,bA,do,dp,aJ,aK,bB,bC,bD,bE int32
var bF,al,am,an,dq,dr,ds,dt,bG,du,dv,dw,dx,dy,aa,bH int32
var bI,aL,ao,dz,ab,bJ,bK,bL,dA,dB,aM,aN,bM,bN,bO,bP int32
var bQ,ap,aq,bR,f,H,q,ac,B,g,dC,dD,dE,aO,dF,dG int32
var dH,dI,dJ,dK,dL,bS,aP,dM,I,bT,dN,O,dO,J,ar,dP int32
var dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4,bU int32
var aQ,as,d5,ad,bV,bW,bX,d6,d7,aR,aS,bY,bZ,b0,b1,b2 int32
var at,au,b3,b4,F,d8,aT,b5,ae,b6,b7,aU,av,d9,af,b8 int32
var b9,ca,ea,eb,aV,aW,cb,cc,cd,ce,cf,aw,ax,aX,ec,ed int32
var ag,ee,ef,cg,eg,eh,ei,ch,ej,ek,el,ci,em,cj,en,ck int32
var eo,ep,eq,er,es,et,aY,aZ,a0,a1,a2,cl,cm,cn,a3,s int32
var t,u,v,w,x,i,j,d,k,l,n,o,eu,ev,ew,co int32
var ex,cp,a4,ey,ay,cq,az,a5,a6,cr,cs,ez,eA,a7,a8,a9 int32
var ct,eB,eC,ba,eD,eE,cu,cv,eF,eG,eH,eI int32
_=d4
y=0
cw=m.G0
z=cw-16
m.G0=z
*_i32(a,uint32(z)+12)=y
*_i32(a,uint32(z)+8)=y
*_i32(a,uint32(z)+4)=y
if l2==y{goto L
}
P=y
M: *_i32(a,uint32(l6))=0
bb= *_i32(a,uint32(l1)+44)
if bb!=0{S=l5
ah=bb
goto n
}
if 2047<uint32(l4){goto N
}
bc=160
O:if l5!=0{goto P
}
K=bc
Q:if K==160{goto R
}
if K!=256{goto S
}
S=K
ah=9380586
n:cy= *_i32(a,uint32(l1)+48)
c=Fn18003(m,l0,ah,cy)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if c!=0{goto T
}
U:ai=0
s=ai
t=ai
u=ai
v=y
w=ai
x=y
c:i=s
j=t
d=u
k=v
l=0
n=w
o=x
b:eu= *_i32(a,uint32(l1)+16)
if eu!=i{goto V
}
W:Fn18829(m,o,9131142,805)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
if d!=0{goto X
}
Y:Fn17285(m,d)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
Fn17373(m,k)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
Fn17985(m,j)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
Fn17981(m,n)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
m.G0=z+16
return l
L:cx= *_i32(a,uint32(l1)+40)
P=cx
goto M
T:aA=Fn18082(m,c)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if aA<=0{goto v
}
bd=aA<<3
if S!=0{goto Z
}
A=bd
aa:if uint32(l4)<=uint32(A){goto g
}
switch l3{case 0:goto ab
case 1:goto ac
default:}
g: *_i32(a,uint32(l6))=131072
v:a3=0
s=a3
t=a3
u=a3
v=y
w=c
x=y
goto c
N:bc=256
goto O
P:K=l5
goto Q
R:S=K
ah=9420218
goto n
S:if K!=224{*_i32(a,uint32(l6))=32
goto U
}
S=K
ah=9394478
goto n
a:return 0
e:e=Fn17984(m)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if e==0{goto v
}
b=Fn17281(m,l0)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if b==0{goto ad
}
Fn17286(m,b)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
r=Fn17288(m,b)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
aB=Fn17288(m,b)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
aC=Fn17288(m,b)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ=Fn17288(m,b)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
T=Fn17288(m,b)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if T==0{goto ae
}
bh= *_i32(a,uint32(l1)+20)
G= *_i32(a,uint32(l1)+16)
if l2!=0{goto af
}
aD=P&1
if aD==0{goto w
}
if G!=0{goto ag
}
ah: *_i32(a,uint32(l6))=512
h:cn=0
s=G
t=e
u=b
v=cn
w=c
x=cn
goto c
Z:A=S
goto aa
ab:if 513<=uint32(A){goto ai
}
if base.B2i32(255<uint32(A))&base.B2i32(3072<=uint32(l4))!=0{goto e
}
if base.B2i32(223<uint32(A))&base.B2i32(2048<=uint32(l4))!=0{goto e
}
if base.B2i32(159<uint32(A))&base.B2i32(1024<=uint32(l4))!=0{goto e
}
Fn17928(m)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
Fn17929(m,9131142,94,9248803)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
bf=0
Fn17930(m,10,114,bf,bf)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto g
ac:if base.B2i32(l4==1024)&base.B2i32(A==160)!=0{goto e
}
if l4==2048{goto aj
}
ak:Fn17928(m)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
Fn17929(m,9131142,77,9248803)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
be=0
Fn17930(m,5,127,be,be)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto g
aj:if A==224{goto e
}
if A==256{goto e
}
goto ak
ai:Fn17928(m)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
Fn17929(m,9131142,82,9248803)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*_i32(a,uint32(z))=A
Fn17930(m,10,114,9410095,z)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto g
ad:bg=0
s=bg
t=e
u=bg
v=y
w=c
x=y
goto c
ae:s=0
t=e
u=b
v=y
w=c
x=y
goto c
o:if bh!=0{goto al
}
C=aA
am:bj= *_i32(a,uint32(l1))
if bj==0{goto x
}
if aE!=0{goto x
}
cX= *_i32(a,uint32(l1)+4)
f=G
H=bj
q=0
ac=cX
an:B=0
g=Fn17372(m)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if g==0{goto ao
}
dD=Fn17374(m,g,H,b)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if dD==0{i=f
j=e
d=b
k=g
l=B
n=c
o=q
goto b
}
aO=P&2
if aO!=0{goto ap
}
aq:dI=Fn17351(m,aB,H,24142280)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if dI==0{i=f
j=e
d=b
k=g
l=B
n=c
o=q
goto b
}
dK=Fn17297(m,aC,0,aB,ac,b)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
if dK==0{i=f
j=e
d=b
k=g
l=B
n=c
o=q
goto b
}
if f==0{goto y
}
bS= *_i32(a,uint32(l1)+32)
if bS== -1{goto y
}
aP=0
dM=m.G0
I=dM+ -64
m.G0=I
bT=Fn18082(m,c)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if bT<=0{aT=aP
goto z
}
O=Fn17984(m)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if O==0{aT=aP
goto z
}
J=aP
ar=1
ar: *_u8(a,uint32(I))=uint8(bS)
*_u8(a,uint32(I)+2)=uint8(ar)
dP=int32(uint32(ar)>>8)
*_u8(a,uint32(I)+1)=uint8(dP)
dQ=Fn17991(m,O,c)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
if dQ==0{F=J
goto d
}
dS=Fn17992(m,O,f,C)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if dS==0{F=J
goto d
}
dU=Fn17992(m,O,24243752,4)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if dU==0{F=J
goto d
}
dW=Fn17992(m,O,I,3)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if dW==0{F=J
goto d
}
dY=Fn17994(m,O,I,0)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
if dY==0{F=J
goto d
}
d0=Fn17317(m,I,bT,T)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if d0==0{F=J
goto d
}
d2=Fn17299(m,r,T,aC,H,b,g)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if d2==0{F=J
goto d
}
d4=24142280
if r==0{goto as
}
aQ= *_i32(a,uint32(r)+12)
if aQ!=0{goto at
}
as=1
au:d5= *(*int32)(unsafe.Add(a,_consts[107]))
if aQ!=d5{at=as
goto i
}
ad= *_i32(a,uint32(r)+4)
bV= *(*int32)(unsafe.Add(a,_consts[108]))
if bV<ad{at=as
goto i
}
if aQ!=0{goto av
}
bW= -1
aw:if ad<bV{goto A
}
if ad<=0{goto ax
}
bX=ad<<2-4
d6= *_i32(a,uint32(r))
d7= *(*int32)(unsafe.Add(a,_consts[109]))
aR=bX+d6
aS=d7+bX
bY=ad+1
ay:bZ= *_i32(a,uint32(aR))
b0= *_i32(a,uint32(aS))
if uint32(b0)<uint32(bZ){at=as
goto i
}
if uint32(bZ)<uint32(b0){goto A
}
b1=4
b2=bY-1
if 2<=b2{aR=aR-b1
aS=aS-b1
bY=b2
goto ay
}
au=0
p:if 0<au{F=1
goto d
}
b3=0
b4=ar+1
if b4!=65536{J=b3
ar=b4
goto ar
}
F=b3
d:Fn17985(m,O)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
aT=F
z:m.G0=I- -64
if aT==0{goto az
}
b5=1
if l2!=0{ag=b5
goto j
}
ae= *_i32(a,uint32(l1)+8)
if ae!=0{goto aA
}
b6=0
aB:if b6==0{goto aC
}
aU= *_i32(a,uint32(r)+12)
if aU!=0{goto aD
}
av=1
aE:d9= *_i32(a,uint32(ae)+12)
if aU!=d9{aw=av
goto k
}
af= *_i32(a,uint32(r)+4)
b8= *_i32(a,uint32(ae)+4)
if b8<af{aw=av
goto k
}
if aU!=0{goto aF
}
b9= -1
aG:if af<b8{goto B
}
if af<=0{goto aH
}
ca=af<<2-4
ea= *_i32(a,uint32(r))
eb= *_i32(a,uint32(ae))
aV=ca+ea
aW=eb+ca
cb=af+1
aI:cc= *_i32(a,uint32(aV))
cd= *_i32(a,uint32(aW))
if uint32(cd)<uint32(cc){aw=av
goto k
}
if uint32(cc)<uint32(cd){goto B
}
ce=4
cf=cb-1
if 2<=cf{aV=aV-ce
aW=aW-ce
cb=cf
goto aI
}
ax=0
q:if ax==0{ag=b5
goto j
}
*_i32(a,uint32(l6))=32768
i=f
j=e
d=b
k=g
l=B
n=c
o=q
goto b
af:cT= *_i32(a,uint32(l1))
bi=0
cU= *_i32(a,uint32(l1)+4)
if base.B2i32(cT==bi)==base.B2i32(cU!=bi){*_i32(a,uint32(l6))=2048
s=G
t=e
u=b
v=y
w=c
x=0
goto c
}
aE=P&1
goto o
w:if P&2==0{aE=aD
goto o
}
cW= *_i32(a,uint32(l1)+8)
if cW!=0{aE=aD
goto o
}
*_i32(a,uint32(l6))=1024
goto h
ag:cV= *_i32(a,uint32(l1)+24)
if 0<=cV{goto w
}
goto ah
al:C=bh
goto am
C:s=h
t=e
u=b
v=0
w=c
x=p
goto c
r:if a0!=0{goto aJ
}
cl=2
aK:if aZ!=0{goto aL
}
cm=1
aM:i=aY
j=e
d=b
k=a1
l=cm
n=c
o=a2
goto b
x:L=Fn17288(m,b)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
D=Fn17288(m,b)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if D==0{goto h
}
if uint32(C<<3)<uint32(A){goto aN
}
p=Fn18826(m,C,9131142,653)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if p==0{goto h
}
if G==0{goto aO
}
bm=l4<<2-1
if l2!=0{h=G
aj=bm
goto s
}
bn= *_i32(a,uint32(l1)+24)
if bn<=bm{goto aP
}
*_i32(a,uint32(l6))=4096
s=G
t=e
u=b
v=0
w=c
x=p
goto c
aN: *_i32(a,uint32(l6))=262144
goto h
s:bo=l4-1
c2=base.I32_div_u_s(bo,bd)
c3=Fn17387(m,cQ,24142280,bo)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if c3==0{goto C
}
Q=int32(uint32(A)>>3)
c5= *_i32(a,uint32(l1)+16)
E=0
aF=base.B2i32(h!=c5)
aQ:N=0
c6=m.G0
U=c6+ -64
m.G0=U
bp=z+8
bq= *_i32(a,uint32(bp))
V=Fn18082(m,c)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if b==0{goto aR
}
c8= *_i32(a,uint32(b)+48)
br=c8
aS:if V<=0{aG=bq
aH=N
goto D
}
bs=V+U
if uint32(Q)<uint32(V){goto aT
}
W=U
aU:bt=W+Q-1
bu=Q-V
X=bq
aV:c9=Fn18127(m,l7,0,X)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if c9==0{R=N
goto f
}
if aF!=0{goto aW
}
aX:dd=Fn18001(m,h,C,U,0,c)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if dd==0{R=N
goto f
}
if uint32(Q)<=uint32(V){goto E
}
if bu==0{goto E
}
base.MemoryFill(m,bs,int32(0),bu)
E:df=int32(*_u8(a,uint32(W)))
dg=df|128
*_u8(a,uint32(W))=uint8(dg)
dh=int32(*_u8(a,uint32(bt)))
di=dh|1
*_u8(a,uint32(bt))=uint8(di)
dj=Fn17317(m,W,Q,D)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if dj==0{R=N
goto f
}
bv=Fn18132(m,D,b,l7)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if 0<bv{goto aY
}
if aF==0{goto aZ
}
if bv==0{X=X+1
goto aV
}
R=N
f:aG=X+1
aH=R
D: *_i32(a,uint32(bp))=aG
m.G0=U- -64
if aH==0{s=h
t=e
u=b
v=E
w=c
x=p
goto c
}
if l2!=0{goto F
}
Y= *_i32(a,uint32(l1)+4)
if Y!=0{goto a0
}
bw=0
a1:if bw==0{goto a2
}
aI= *_i32(a,uint32(D)+12)
if aI!=0{goto a3
}
ak=1
a4:dn= *_i32(a,uint32(Y)+12)
if aI!=dn{al=ak
goto l
}
Z= *_i32(a,uint32(D)+4)
by= *_i32(a,uint32(Y)+4)
if by<Z{al=ak
goto l
}
if aI!=0{goto a5
}
bz= -1
a6:if Z<by{goto G
}
if Z<=0{goto a7
}
bA=Z<<2-4
do= *_i32(a,uint32(D))
dp= *_i32(a,uint32(Y))
aJ=bA+do
aK=dp+bA
bB=Z+1
a8:bC= *_i32(a,uint32(aJ))
bD= *_i32(a,uint32(aK))
if uint32(bD)<uint32(bC){al=ak
goto l
}
if uint32(bC)<uint32(bD){goto G
}
bE=4
bF=bB-1
if 2<=bF{aJ=aJ-bE
aK=aK-bE
bB=bF
goto a8
}
am=0
t:if am==0{goto F
}
*_i32(a,uint32(l6))=16384
s=h
t=e
u=b
v=E
w=c
x=p
goto c
a9:h=bk
aj=l4<<2-1
goto s
aO:if l2==0{goto ba
}
bk=Fn18826(m,C,9131142,664)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if bk!=0{goto a9
}
bb:bl=0
s=bl
t=e
u=b
v=bl
w=c
x=p
goto c
ba: *_i32(a,uint32(l6))=512
goto bb
aP:h=G
aj=bn
goto s
bc:dw=Fn18127(m,l7,2,1)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
if dw==0{goto C
}
if l2==0{goto bd
}
be:bR=0
if P&3==1{aY=h
aZ=bR
a0=bR
a1=E
a2=p
goto r
}
f=h
H=L
q=p
ac=D
goto an
bf: *_i32(a,uint32(l6))=1
s=h
t=e
u=b
v=E
w=c
x=p
goto c
aR:br=0
goto aS
aT:W=bs-Q
goto aU
aW:db=Fn19282(m,br,h,C,0)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if db<=0{R=N
goto f
}
goto aX
aY:R=1
goto f
aZ:dm= *_i32(a,uint32(l6))
*_i32(a,uint32(l6))=dm|16
aG=X+1
aH=N
goto D
F:an=0
dq=Fn18127(m,l7,2,an)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if dq==0{i=h
j=e
d=b
k=E
l=an
n=c
o=p
goto b
}
ds=Fn18127(m,l7,3,0)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if ds==0{i=h
j=e
d=b
k=E
l=an
n=c
o=p
goto b
}
if C!=0{goto bg
}
bh:bG=Fn18682(m,b,c,aj,c2,p,C,D,L,l4,l7,z+12,l6)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if 0<bG{goto bc
}
if bG<0{i=h
j=e
d=b
k=E
l=an
n=c
o=p
goto b
}
dv= *_i32(a,uint32(l1)+16)
if h!=dv{aF=1
goto aQ
}
goto bf
a0:bw=D
goto a1
a2:if D!=0{goto bi
}
bx=base.B2i32(Y!=0)
bj:am=bx
goto t
bi:bx= -1
goto bj
a3:ak= -1
goto a4
l:am=al
goto t
a5:bz=1
goto a6
G:al=bz
goto l
a7:am=0
goto t
bg:base.MemoryCopy(m,p,h,C)
goto bh
bd:dy= *_i32(a,uint32(z)+12)
if dy!=aj{s=h
t=e
u=b
v=E
w=c
x=p
goto c
}
aa= *_i32(a,uint32(l1))
if aa!=0{goto bk
}
bH=0
bl:if bH==0{goto bm
}
aL= *_i32(a,uint32(L)+12)
if aL!=0{goto bn
}
ao=1
bo:dz= *_i32(a,uint32(aa)+12)
if aL!=dz{ap=ao
goto m
}
ab= *_i32(a,uint32(L)+4)
bJ= *_i32(a,uint32(aa)+4)
if bJ<ab{ap=ao
goto m
}
if aL!=0{goto bp
}
bK= -1
bq:if ab<bJ{goto H
}
if ab<=0{goto br
}
bL=ab<<2-4
dA= *_i32(a,uint32(L))
dB= *_i32(a,uint32(aa))
aM=bL+dA
aN=dB+bL
bM=ab+1
bs:bN= *_i32(a,uint32(aM))
bO= *_i32(a,uint32(aN))
if uint32(bO)<uint32(bN){ap=ao
goto m
}
if uint32(bN)<uint32(bO){goto H
}
bP=4
bQ=bM-1
if 2<=bQ{aM=aM-bP
aN=aN-bP
bM=bQ
goto bs
}
aq=0
u:if aq!=0{s=h
t=e
u=b
v=E
w=c
x=p
goto c
}
goto be
bk:bH=L
goto bl
bm:if L!=0{goto bt
}
bI=base.B2i32(aa!=0)
bu:aq=bI
goto u
bt:bI= -1
goto bu
bn:ao= -1
goto bo
m:aq=ap
goto u
bp:bK=1
goto bq
H:ap=bK
goto m
br:aq=0
goto u
ao:i=f
j=e
d=b
k=0
l=B
n=c
o=q
goto b
ap:dF= *_i32(a,uint32(l1)+8)
dG=Fn18687(m,b,g,H,ac,dF,T,l6)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
if dG==0{i=f
j=e
d=b
k=g
l=B
n=c
o=q
goto b
}
goto aq
j:ee=Fn18127(m,l7,3,1)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
if ee==0{i=f
j=e
d=b
k=g
l=B
n=c
o=q
goto b
}
if l2==0{aY=f
aZ=aO
a0=ag
a1=g
a2=q
goto r
}
cg= *_i32(a,uint32(l1))
if cg!=H{goto bv
}
bw:ch= *_i32(a,uint32(l1)+4)
if ch!=ac{goto bx
}
by:ci= *_i32(a,uint32(l1)+8)
if ci!=r{goto bz
}
ck=r
bA:eo= *_i32(a,uint32(l1))
if eo==0{i=f
j=e
d=b
k=g
l=B
n=c
o=q
goto b
}
ep= *_i32(a,uint32(l1)+4)
if ep==0{i=f
j=e
d=b
k=g
l=B
n=c
o=q
goto b
}
if ck==0{i=f
j=e
d=b
k=g
l=B
n=c
o=q
goto b
}
eq= *_i32(a,uint32(z)+12)
er=Fn18675(m,l1,f,C,eq)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
if er==0{i=f
j=e
d=b
k=g
l=B
n=c
o=q
goto b
}
et= *_i32(a,uint32(z)+4)
*_i32(a,uint32(l1)+36)=et
aY=f
aZ=aO
a0=ag
a1=g
a2=q
goto r
y:aX=0
if l2==aX{ag=aX
goto j
}
ec=Fn18683(m,b,g,r,T,H,aC,aB,z+4)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
if ec==0{s=f
t=e
u=b
v=g
w=c
x=q
goto c
}
ag=aX
goto j
as:if r!=0{goto bB
}
bU=1
bC:au=bU
goto p
bB:bU= -1
goto bC
at:as= -1
goto au
i:au=at
goto p
av:bW=1
goto aw
A:at=bW
goto i
ax:au=0
goto p
az: *_i32(a,uint32(l6))=1024
i=f
j=e
d=b
k=g
l=B
n=c
o=q
goto b
aA:b6=r
goto aB
aC:if r!=0{goto bD
}
b7=base.B2i32(ae!=0)
bE:ax=b7
goto q
bD:b7= -1
goto bE
aD:av= -1
goto aE
k:ax=aw
goto q
aF:b9=1
goto aG
B:aw=b9
goto k
aH:ax=0
goto q
bv:Fn17307(m,cg)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
eh=Fn17311(m,H)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
*_i32(a,uint32(l1))=eh
goto bw
bx:Fn17307(m,ch)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek=Fn17311(m,ac)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
*_i32(a,uint32(l1)+4)=ek
goto by
bz:Fn17307(m,ci)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
cj=Fn17311(m,r)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
*_i32(a,uint32(l1)+8)=cj
ck=cj
goto bA
aJ:cl=1
goto aK
aL:cm=cl
goto aM
V:Fn18829(m,i,9131142,804)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
goto W
X:if d!=0{goto bF
}
I:goto Y
bF:co= *_i32(a,uint32(d)+36)
if co!=0{goto bG
}
ex= *_i32(a,uint32(d)+24)
cp=ex-1
*_i32(a,uint32(d)+24)=cp
a4= *_i32(a,uint32(d)+32)
ey= *_i32(a,uint32(d)+20)
ay= *_i32(a,uint32(ey+cp<<2))
if uint32(a4)<=uint32(ay){goto J
}
cq= *_i32(a,uint32(d)+12)
az=a4-ay
*_i32(a,uint32(d)+12)=cq-az
a5=1
a6=(cq-a5)&15
if az&a5==0{a7=az
a8=a6
goto K
}
cr=1
cs=az-cr
if a6!=0{a7=cs
a8=a6-cr
goto K
}
ez= *_i32(a,uint32(d)+4)
eA= *_i32(a,uint32(ez)+320)
*_i32(a,uint32(d)+4)=eA
a7=cs
a8=15
K:if a4==ay+a5{goto J
}
a9=a8
ct=a7
bH:if a9==0{goto bI
}
ba=a9-1
bJ:if ba!=0{goto bK
}
eD= *_i32(a,uint32(d)+4)
eE= *_i32(a,uint32(eD)+320)
*_i32(a,uint32(d)+4)=eE
cu=15
bL:cv=ct-2
if cv!=0{a9=cu
ct=cv
goto bH
}
J: *_i32(a,uint32(d)+40)=0
*_i32(a,uint32(d)+32)=ay
goto I
bG: *_i32(a,uint32(d)+36)=co-1
goto I
bI:eB= *_i32(a,uint32(d)+4)
eC= *_i32(a,uint32(eB)+320)
*_i32(a,uint32(d)+4)=eC
ba=15
goto bJ
bK:cu=ba-1
goto bL
}
func Fn22828(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ax,b3,b4,b5,b,ay,I,b6,d,l,r,J,b7,K,g,az int32
var aA,L,aB,aC,aD,N,s,b8,aE,b9,aF,ca,O,aG,aH,aI int32
var aJ,t,aK,aL,cb,cc,aM,aN,aO,P,cd,ce,h,cf,aP,cg int32
var aQ,aR,aS,aT,ch,aU,aV,aW,ci,aX,aY,aZ,cj,a0,a1,ck int32
var a2,a3,cl,a4,a5,cm,a6,a7,cn,co,a8,f,Q,n,a9,ba int32
var bb,u,v,bc,cp,w,cq,cr,bd,cs,ct,cu,be,cv,cw,cx int32
var bf,cy,cz,cA,R,S,x,T,bg,cB,cC,cD,U,bh,cE,cF int32
var bi,o,bj,bk,cG,bl,cH,cI,V,cJ,cK,cL,W,y,cM,cN int32
var cO,bm,cP,X,cQ,c,i,j,Y,cR,Z,k,bn,bo,aa,bp int32
var bq,br,ab,z,cS,bs,cT,bt,cU,ac,bu,bv,bw,bx,A,by int32
var bz,cV,cW,bA,bB,bC,ad,cX,cY,bD,B,bE,C,cZ,c0,c1 int32
var ae,c2,af,c3,ag,c4,ah,c5,ai,c6,aj,c7,ak,c8,c9,al int32
var bF,bG,am,an,e,p,bH,bI,bJ,D,E,bK,da,F,db,dc int32
var bL,dd,de,df,bM,dg,dh,di,bN,dj,dk,dl,ao,ap,G,aq int32
var bO,dm,dn,do,ar,bP,dp,dq,bQ,q,bR,bS,dr,bT,ds,dt int32
var as,du,dv,dw,at,H,dx,dy,dz,bU,dA,au,av,bV,bW,dB int32
var bX,bY,aw,dC int32
var dD,dE,bZ,dF,dG,dH,dI,dJ,dK,b0,b1,b2,dL,dM,dN,dO int64
var dP,dQ,dR,dS int64
ax=0
b3=m.G0
b4=m.G4
if b3-b4<65536{goto k
}
b5=m.G0
m.G0=b5-32
b=l0+56
ay= *_i32(a,uint32(l0)+104)
if ay!=0{goto l
}
cQ=m.G0
c=cQ-16
m.G0=c
i= *_i32(a,uint32(b)+44)
j= *_i32(a,uint32(b)+40)
Y=int32(*_u8(a,uint32(b)))
if Y&64==0{goto m
}
n:Z=Y&7
*_u8(a,uint32(b))=uint8(Z)
k=Z^15
if Z==0{ad=ax
goto e
}
bn=14
bo=bn-k
if uint32(bo)<=uint32(bn){goto o
}
aa=0
p:bp=aa+1
bq=3
br=bp&bq
if uint32(bq)<=uint32(aa){goto q
}
bw=ax
bx=k
r:A=bx+b
by=bw
bz=br
s:cV=int32(*_u8(a,uint32(A)))
cW=0
*_u8(a,uint32(A))=uint8(cW)
bA=1
bB=(by|cV)<<8
bC=bz-bA
if bC!=0{A=A+bA
by=bB
bz=bC
goto s
}
ad=bB
e:cX=int32(*_u8(a,uint32(b)+15))
cY=1
*_u8(a,uint32(b)+15)=uint8(cY)
if l3!=cX|ad{goto t
}
dK= *_i64(a,uint32(b)+32)
b0=dK+base.I64_extend_i32_u(int32(uint32(l3+15)>>3)|1)
*_i64(a,uint32(b)+32)=b0
if 2305843009213693952<uint64(b0){goto u
}
if 16<=uint32(l3){goto v
}
an=l2
e=l3
p=l1
w:if e==0{goto f
}
bH=e&3
bI=l0+72
bJ=0
if 4<=uint32(e){goto x
}
ap=bJ
y:G=ap+b+16
aq=ap+p
bO=bH
z:dm=int32(*_u8(a,uint32(G)))
dn=int32(*_u8(a,uint32(aq)))
do=dm^dn
*_u8(a,uint32(G))=uint8(do)
ar=1
bP=bO-ar
if bP!=0{G=G+ar
aq=aq+ar
bO=bP
goto z
}
A:m.T0[j].(func(*base.Module,int32,int32,int32))(m,bI,bI,i)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
m.T0[j].(func(*base.Module,int32,int32,int32))(m,b,c,i)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
bQ=0
if e!=1{goto B
}
H=bQ
C:dx=int32(*_u8(a,uint32(H+p)))
dy=int32(*_u8(a,uint32(H+c)))
dz=dx^dy
*_u8(a,uint32(H+an))=uint8(dz)
f:bU=16-k
if bU!=0{goto D
}
E:m.T0[j].(func(*base.Module,int32,int32,int32))(m,b,c,i)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
*_u8(a,uint32(b))=uint8(Y)
dP= *_i64(a,uint32(b)+16)
dQ= *_i64(a,uint32(c))
*_i64(a,uint32(b)+16)=dP^dQ
dR= *_i64(a,uint32(b)+24)
dS= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+24)=dR^dS
au=0
g:m.G0=c+16
av=au
F:bV=0
bW=base.B2i32(av==bV)
if l4==bV{aw=bW
goto h
}
if av!=0{aw=bW
goto h
}
dB=int32(*_u8(a,uint32(l0+56)))
bX=2
if int32(uint32(dB)>>(uint(bX)%32))&14+bX==l5{goto G
}
bY=0
H:aw=base.B2i32(bY!=0)
h:dC=m.G0
m.G0=dC+32
return aw
k:base.Wasm_trap_unreachable()
for{}
l:I=0
b6=m.G0
d=b6-16
m.G0=d
l= *_i32(a,uint32(b)+44)
r= *_i32(a,uint32(b)+40)
J=int32(*_u8(a,uint32(b)))
if J&64==I{goto I
}
J:K=J&7
*_u8(a,uint32(b))=uint8(K)
g=K^15
if K==0{P=I
goto i
}
az=14
aA=az-g
if uint32(aA)<=uint32(az){goto K
}
L=0
L:aB=L+1
aC=3
aD=aB&aC
if uint32(aC)<=uint32(L){goto M
}
aI=I
aJ=g
N:t=aJ+b
aK=aI
aL=aD
O:cb=int32(*_u8(a,uint32(t)))
cc=0
*_u8(a,uint32(t))=uint8(cc)
aM=1
aN=(aK|cb)<<8
aO=aL-aM
if aO!=0{t=t+aM
aK=aN
aL=aO
goto O
}
P=aN
i:cd=int32(*_u8(a,uint32(b)+15))
ce=1
*_u8(a,uint32(b)+15)=uint8(ce)
if l3!=cd|P{goto P
}
dE= *_i64(a,uint32(b)+32)
bZ=dE+base.I64_extend_i32_u(int32(uint32(l3+15)>>3)|1)
*_i64(a,uint32(b)+32)=bZ
if 2305843009213693952<uint64(bZ){goto Q
}
h=int32(uint32(l3)>>4)
if h!=0{goto R
}
if l3==0{goto d
}
f=l3
Q=l2
n=l1
S:a9=f&3
ba=l0+72
bb=0
if 4<=uint32(f){goto T
}
S=bb
U:x=S+b+16
T=S+n
bg=a9
V:cB=int32(*_u8(a,uint32(x)))
cC=int32(*_u8(a,uint32(T)))
cD=cB^cC
*_u8(a,uint32(x))=uint8(cD)
U=1
bh=bg-U
if bh!=0{x=x+U
T=T+U
bg=bh
goto V
}
W:m.T0[r].(func(*base.Module,int32,int32,int32))(m,ba,ba,l)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
m.T0[r].(func(*base.Module,int32,int32,int32))(m,b,d,l)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
bi=0
if f!=1{goto X
}
y=bi
Y:cM=int32(*_u8(a,uint32(y+n)))
cN=int32(*_u8(a,uint32(y+d)))
cO=cM^cN
*_u8(a,uint32(y+Q))=uint8(cO)
d:bm=16-g
if bm!=0{goto Z
}
aa:m.T0[r].(func(*base.Module,int32,int32,int32))(m,b,d,l)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
*_u8(a,uint32(b))=uint8(J)
dF= *_i64(a,uint32(b)+16)
dG= *_i64(a,uint32(d))
*_i64(a,uint32(b)+16)=dF^dG
dH= *_i64(a,uint32(b)+24)
dI= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b)+24)=dH^dI
X=0
j:m.G0=d+16
av=X
goto F
I:m.T0[r].(func(*base.Module,int32,int32,int32))(m,b,l0+72,l)
a=m.M
b7=m.ExcPending
if b7==0{dD= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+32)=dD+1
goto J
}
a:return 0
K:L=aA
goto L
M:N=0
ab:s=g+b+N
b8=int32(*_u8(a,uint32(s+1)))
aE=0
*_u16(a,uint32(s))=uint16(aE)
b9=int32(*_u8(a,uint32(s+3)))
aF=s+2
ca=int32(*_u8(a,uint32(aF)))
*_u16(a,uint32(aF))=uint16(aE)
O=N+4
if aB&-4!=O{N=O
goto ab
}
aG=8
aH=(b8<<16|ca<<(uint(aG)%32)|b9)<<(uint(aG)%32)
if aD==0{P=aH
goto i
}
aI=aH
aJ=O+g
goto N
P:X= -1
goto j
Q:X= -2
goto j
R:m.T0[ay].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,l1,l2,h,l,b,l0+72)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
aP=l3&15
if aP==0{goto d
}
cg=int32(*_u8(a,uint32(b)+15))
aQ=cg+h&255
*_u8(a,uint32(b)+15)=uint8(aQ)
aR=8
aS=int32(uint32(h)>>(uint(aR)%32))
aT=int32(uint32(aQ)>>(uint(aR)%32))
if aS|aT==0{goto b
}
ch=int32(*_u8(a,uint32(b)+14))
aU=ch+(aT+aS&255)
*_u8(a,uint32(b)+14)=uint8(aU)
aV=int32(uint32(h)>>16)
aW=int32(uint32(aU)>>8)
if aV|aW==0{goto b
}
ci=int32(*_u8(a,uint32(b)+13))
aX=ci+(aW+aV&255)
*_u8(a,uint32(b)+13)=uint8(aX)
aY=int32(uint32(h)>>24)
aZ=int32(uint32(aX)>>8)
if aY|aZ==0{goto b
}
cj=int32(*_u8(a,uint32(b)+12))
a0=cj+(aY+aZ)
*_u8(a,uint32(b)+12)=uint8(a0)
a1=int32(uint32(a0)>>8)
if a1==0{goto b
}
ck=int32(*_u8(a,uint32(b)+11))
a2=a1+ck
*_u8(a,uint32(b)+11)=uint8(a2)
a3=int32(uint32(a2)>>8)
if a3==0{goto b
}
cl=int32(*_u8(a,uint32(b)+10))
a4=a3+cl
*_u8(a,uint32(b)+10)=uint8(a4)
a5=int32(uint32(a4)>>8)
if a5==0{goto b
}
cm=int32(*_u8(a,uint32(b)+9))
a6=a5+cm
*_u8(a,uint32(b)+9)=uint8(a6)
a7=int32(uint32(a6)>>8)
if a7==0{goto b
}
cn=int32(*_u8(a,uint32(b)+8))
co=cn+a7
*_u8(a,uint32(b)+8)=uint8(co)
b:a8=l3& -16
f=aP
Q=a8+l2
n=l1+a8
goto S
T:u=bb
ac:v=u+b
bc=v+16
cp=int32(*_u8(a,uint32(bc)))
w=u+n
cq=int32(*_u8(a,uint32(w)))
cr=cp^cq
*_u8(a,uint32(bc))=uint8(cr)
bd=v+17
cs=int32(*_u8(a,uint32(bd)))
ct=int32(*_u8(a,uint32(w+1)))
cu=cs^ct
*_u8(a,uint32(bd))=uint8(cu)
be=v+18
cv=int32(*_u8(a,uint32(be)))
cw=int32(*_u8(a,uint32(w+2)))
cx=cv^cw
*_u8(a,uint32(be))=uint8(cx)
bf=v+19
cy=int32(*_u8(a,uint32(bf)))
cz=int32(*_u8(a,uint32(w+3)))
cA=cy^cz
*_u8(a,uint32(bf))=uint8(cA)
R=u+4
if f&12!=R{u=R
goto ac
}
if a9==0{goto W
}
S=R
goto U
X:o=bi
ad:bj=o+Q
bk=o+n
cG=int32(*_u8(a,uint32(bk)))
bl=o+d
cH=int32(*_u8(a,uint32(bl)))
cI=cG^cH
*_u8(a,uint32(bj))=uint8(cI)
V=1
cJ=int32(*_u8(a,uint32(bk+V)))
cK=int32(*_u8(a,uint32(bl+V)))
cL=cJ^cK
*_u8(a,uint32(bj+V))=uint8(cL)
W=o+2
if f&14!=W{o=W
goto ad
}
if f&1==0{goto d
}
y=W
goto Y
Z:base.MemoryFill(m,b+g,int32(0),bm)
goto aa
m:m.T0[j].(func(*base.Module,int32,int32,int32))(m,b,l0+72,i)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
dJ= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+32)=dJ+1
goto n
o:aa=bo
goto p
q:ab=0
ae:z=k+b+ab
cS=int32(*_u8(a,uint32(z+1)))
bs=0
*_u16(a,uint32(z))=uint16(bs)
cT=int32(*_u8(a,uint32(z+3)))
bt=z+2
cU=int32(*_u8(a,uint32(bt)))
*_u16(a,uint32(bt))=uint16(bs)
ac=ab+4
if bp&-4!=ac{ab=ac
goto ae
}
bu=8
bv=(cS<<16|cU<<(uint(bu)%32)|cT)<<(uint(bu)%32)
if br==0{ad=bv
goto e
}
bw=bv
bx=ac+k
goto r
t:au= -1
goto g
u:au= -2
goto g
v:bD=l0+72
B=l2
bE=l3
C=l1
af:b1= *_i64(a,uint32(C+8))
b2= *_i64(a,uint32(C))
dL= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=b2^dL
dM= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+24)=b1^dM
m.T0[j].(func(*base.Module,int32,int32,int32))(m,bD,bD,i)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
m.T0[j].(func(*base.Module,int32,int32,int32))(m,b,c,i)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
c1=int32(*_u8(a,uint32(b)+15))
ae=c1+1
*_u8(a,uint32(b)+15)=uint8(ae)
if ae&255==ae{goto c
}
c2=int32(*_u8(a,uint32(b)+14))
af=c2+1
*_u8(a,uint32(b)+14)=uint8(af)
if af&255==af{goto c
}
c3=int32(*_u8(a,uint32(b)+13))
ag=c3+1
*_u8(a,uint32(b)+13)=uint8(ag)
if ag&255==ag{goto c
}
c4=int32(*_u8(a,uint32(b)+12))
ah=c4+1
*_u8(a,uint32(b)+12)=uint8(ah)
if ah&255==ah{goto c
}
c5=int32(*_u8(a,uint32(b)+11))
ai=c5+1
*_u8(a,uint32(b)+11)=uint8(ai)
if ai&255==ai{goto c
}
c6=int32(*_u8(a,uint32(b)+10))
aj=c6+1
*_u8(a,uint32(b)+10)=uint8(aj)
if aj&255==aj{goto c
}
c7=int32(*_u8(a,uint32(b)+9))
ak=c7+1
*_u8(a,uint32(b)+9)=uint8(ak)
if ak&255==ak{goto c
}
c8=int32(*_u8(a,uint32(b)+8))
c9=c8+1
*_u8(a,uint32(b)+8)=uint8(c9)
c:dN= *_i64(a,uint32(c)+8)
*_i64(a,uint32(B+8))=dN^b1
dO= *_i64(a,uint32(c))
*_i64(a,uint32(B))=dO^b2
al=16
bF=B+al
bG=C+al
am=bE-al
if 15<uint32(am){B=bF
bE=am
C=bG
goto af
}
an=bF
e=am
p=bG
goto w
x:D=bJ
ag:E=D+b
bK=E+16
da=int32(*_u8(a,uint32(bK)))
F=D+p
db=int32(*_u8(a,uint32(F)))
dc=da^db
*_u8(a,uint32(bK))=uint8(dc)
bL=E+17
dd=int32(*_u8(a,uint32(bL)))
de=int32(*_u8(a,uint32(F+1)))
df=dd^de
*_u8(a,uint32(bL))=uint8(df)
bM=E+18
dg=int32(*_u8(a,uint32(bM)))
dh=int32(*_u8(a,uint32(F+2)))
di=dg^dh
*_u8(a,uint32(bM))=uint8(di)
bN=E+19
dj=int32(*_u8(a,uint32(bN)))
dk=int32(*_u8(a,uint32(F+3)))
dl=dj^dk
*_u8(a,uint32(bN))=uint8(dl)
ao=D+4
if e&12!=ao{D=ao
goto ag
}
if bH==0{goto A
}
ap=ao
goto y
B:q=bQ
ah:bR=q+an
bS=q+p
dr=int32(*_u8(a,uint32(bS)))
bT=q+c
ds=int32(*_u8(a,uint32(bT)))
dt=dr^ds
*_u8(a,uint32(bR))=uint8(dt)
as=1
du=int32(*_u8(a,uint32(bS+as)))
dv=int32(*_u8(a,uint32(bT+as)))
dw=du^dv
*_u8(a,uint32(bR+as))=uint8(dw)
at=q+2
if e&14!=at{q=at
goto ah
}
if e&1==0{goto f
}
H=at
goto C
D:base.MemoryFill(m,b+k,int32(0),bU)
goto E
G:if l5!=0{goto ai
}
aj:bY=l5
goto H
ai:base.MemoryCopy(m,l4,l0+72,l5)
goto aj
}
func Fn23166(m*base.Module,l0 int32)int32{a:=m.M
var V,a8,b,W,a9,u,ba,X,bb,bc,v,bd,be,Y,bf,bg int32
var bh,bi,bj,h,w,bk,l,bl,bm,x,bn,bo,Z,bp,bq,aa int32
var br,bs,y,bt,ab,ac,ad,bu,ae,bv,n,bw,af,ag,bx,z int32
var by,ah,bz,bA,bB,bC,bD,ai,bE,aj,bF,bG,bH,bI,bJ,ak int32
var bK,al,bL,bM,bN,am,bO,bP,an,bQ,bR,ao,bS,A,ap,bT int32
var bU,bV,aq,bW,o,B,bX,ar,bY,as,bZ,b0,at,b1,b2,C int32
var b3,b4,b5,p,b6,b7,D,b8,E,b9,ca,cb,au,cc,av,cd int32
var F,ce,G,aw,cf,cg,ch,q,ci,H,I,cj,ck,ax,cl,cm int32
var ay,cn,az,co,cp,cq,cr,J,cs,ct,cu,cv,K,cw,cx,r int32
var j,cy,cz,cA,aA,aB,cB,cC,L,cD,cE,aC,N,aD,cF,cG int32
var cH,f,cI,aE,cJ,cK,aF,cL,cM,O,cN,aG,aH,aI,cO,aJ int32
var cP,s,cQ,aK,aL,cR,cS,cT,aM,cU,cV,P,cW,cX,cY,aN int32
var cZ,c0,Q,aO,c1,c2,c3,aP,c4,aQ,c5,d,aR,c,aS,c6 int32
var c7,c8,aT,c9,da,db,dc,R,dd,aU,de,df,dg,dh,di,dj int32
var dk,aV,t,dl,dm,dn,aW,S,aX,do,dp,g,dq,dr,T,ds int32
var aY,aZ,a0,dt,a1,du,k,dv,U,i,e,dw,a2,a3 int32
var a4,dx,dy,a5,dz,dA,dB,dC,a6,dD,dE,a7,dF,dG int64
_,_,_,_,_,_=bG,bU,cg,c2,db,dh
V=0
a8=m.G0
b=a8-48
m.G0=b
W= *_i32(a,uint32(l0)+232)
if W==V{goto z
}
c=W
A:aS=0
*_i32(a,uint32(b)+44)=aS
c6=int32(*_i16(a,uint32(c)+40))
if aS<=c6{goto B
}
aV=c
C: *_i32(a,uint32(b)+16)=0
D:t=Fn23173(m,aV,b+44,0,b+16)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if t== -1{goto D
}
dm= *_i32(a,uint32(b)+44)
if t|dm==0{g=t
goto f
}
dn= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=dn+1
aW= *_i32(a,uint32(l0)+96)
if aW!=0{goto E
}
F:do= *_i32(a,uint32(l0)+228)
Fn23113(m,do,0)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
g=t
f:dq=int32(*_u8(a,uint32(l0)+12))
if dq!=0{i=g
goto d
}
dr=int32(*_u8(a,uint32(l0)+17))
if dr!=0{i=g
goto d
}
if g!=0{i=g
goto d
}
T= *_i32(a,uint32(l0)+232)
if T==0{goto k
}
ds=int32(*_i16(a,uint32(T)+40))
if ds<0{goto k
}
aY= *_i32(a,uint32(T)+72)
if aY!=0{k=aY
goto G
}
k:aZ= *_i32(a,uint32(l0)+64)
a0= *_i32(a,uint32(aZ))
if a0==0{goto H
}
*_i64(a,uint32(b)+16)=0
dt= *_i32(a,uint32(a0)+24)
a1=m.T0[dt].(func(*base.Module,int32,int32)int32)(m,aZ,b+16)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if a1!=0{e=a1
goto c
}
a7= *_i64(a,uint32(l0)+168)
dF= *_i64(a,uint32(b)+16)
dG=base.I64_div_s(a7+dF-1,a7)
k=base.I32_wrap_i64(dG)
G:dv= *_i32(a,uint32(l0)+160)
if uint32(k)<=uint32(dv){U=k
goto l
}
*_i32(a,uint32(l0)+160)=k
U=k
l: *_i32(a,uint32(l0)+28)=U
I:a2=1
*_u8(a,uint32(l0)+24)=uint8(a2)
*_u8(a,uint32(l0)+17)=uint8(a2)
a3=0
J:m.G0=b+48
return a3
c:Fn23174(m,l0)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
a3=e
goto J
d:if i==0{goto I
}
e=i
goto c
z:a9=int32(*_u8(a,uint32(l0)+17))
if a9!=0{g=V
goto f
}
K:u=int32(*_u8(a,uint32(l0)+18))
switch u{case 0,5:goto L
default:}
if 1<uint32(u){goto g
}
M:h= *_i32(a,uint32(l0))
w=1
*_i32(a,uint32(b)+44)=w
bk= *_i32(a,uint32(l0)+68)
l= *_i32(a,uint32(bk))
if l==0{goto N
}
O: *_i32(a,uint32(b)+40)=0
Z= *_i32(a,uint32(l0)+64)
bp= *_i32(a,uint32(Z))
bq= *_i32(a,uint32(bp)+36)
aa=m.T0[bq].(func(*base.Module,int32,int32)int32)(m,Z,b+40)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(b)+40)
if aa|bs!=0{o=aa
B=w
goto m
}
y= *_i32(a,uint32(l0)+232)
if y==0{goto n
}
bt=int32(*_i16(a,uint32(y)+40))
if bt<0{goto n
}
ab= *_i32(a,uint32(y)+72)
if ab!=0{n=ab
goto P
}
n:ac= *_i32(a,uint32(l0)+64)
ad= *_i32(a,uint32(ac))
if ad==0{goto Q
}
*_i64(a,uint32(b)+16)=0
bu= *_i32(a,uint32(ad)+24)
ae=m.T0[bu].(func(*base.Module,int32,int32)int32)(m,ac,b+16)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if ae!=0{e=ae
goto c
}
a4= *_i64(a,uint32(l0)+168)
dx= *_i64(a,uint32(b)+16)
dy=base.I64_div_s(a4+dx-1,a4)
n=base.I32_wrap_i64(dy)
P:bw= *_i32(a,uint32(l0)+160)
if uint32(n)<=uint32(bw){af=n
goto o
}
*_i32(a,uint32(l0)+160)=n
p:if l!=0{goto q
}
al=2049
*_i32(a,uint32(b)+16)=al
bL= *_i32(a,uint32(l0)+188)
bM= *_i32(a,uint32(l0)+68)
bN= *_i32(a,uint32(h)+24)
am=m.T0[bN].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,h,bL,bM,al,b+16)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
switch am{case 0:goto q
default:o=am
B=w
case 14:goto g
}
m:if o!=0{e=o
goto c
}
if B!=0{goto e
}
g:bX=int32(*_u8(a,uint32(l0)+14))
if bX!=0{goto R
}
ar=int32(*_u8(a,uint32(l0)+18))
if base.B2i32(ar!=5)&base.B2i32(4<=uint32(ar))==0{goto S
}
T:C=0
U:if C!=0{e=C
goto c
}
b3= *_i32(a,uint32(l0)+68)
b4= *_i32(a,uint32(b3))
if b4==0{goto V
}
W:ck=int32(*_u8(a,uint32(l0)+7))
if ck==0{goto X
}
Y:az= *_i32(a,uint32(l0)+68)
co= *_i32(a,uint32(az))
cp= *_i32(a,uint32(co)+24)
cq=m.T0[cp].(func(*base.Module,int32,int32)int32)(m,az,l0+88)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
J=cq
Z:if J!=0{j=J
goto aa
}
cs=int32(*_u8(a,uint32(l0)+12))
ct=Fn23172(m,l0,base.B2i32(cs==0))
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv=0
*_u8(a,uint32(l0)+17)=uint8(cv)
r=ct
r:if r==0{goto e
}
j=r
aa:switch j&255-10{case 0,3:goto ab
default:e=j
goto c
}
e:cz=int32(*_u8(a,uint32(l0)+12))
if cz!=0{goto h
}
cA=int32(*_u8(a,uint32(l0)+24))
if cA==0{goto h
}
aA= *_i32(a,uint32(l0)+64)
aB=16
cB= *_i32(a,uint32(aA))
cC= *_i32(a,uint32(cB)+8)
L=m.T0[cC].(func(*base.Module,int32,int32,int32,int64)int32)(m,aA,b+aB,aB,24)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if L!=0{goto ac
}
ad:dz= *_i64(a,uint32(l0)+112)
dA= *_i64(a,uint32(b)+16)
dB= *_i64(a,uint32(l0+120))
dC= *_i64(a,uint32(b)+24)
if dz^dA|(dB^dC)==0{goto h
}
cE= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=cE+1
aC= *_i32(a,uint32(l0)+96)
if aC!=0{goto ae
}
af:cF= *_i32(a,uint32(l0)+228)
Fn23113(m,cF,0)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
h:cH=m.G0
f=cH-16
m.G0=f
cI=int32(*_u8(a,uint32(l0)+12))
if cI!=0{d=0
goto b
}
aE= *_i32(a,uint32(l0))
cJ= *_i32(a,uint32(l0)+236)
cK= *_i32(a,uint32(aE)+32)
aF=m.T0[cK].(func(*base.Module,int32,int32,int32,int32)int32)(m,aE,cJ,0,f+4)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if aF!=0{d=aF
goto b
}
cM= *_i32(a,uint32(f)+4)
if cM!=0{goto ag
}
aM=0
cU=int32(*_u8(a,uint32(l0)+5))
if cU!=5{d=aM
goto b
}
cV=0
*_u8(a,uint32(l0)+5)=uint8(cV)
d=aM
b:m.G0=f+16
aR= *_i32(a,uint32(l0)+232)
if aR==0{g=d
goto f
}
c=aR
goto A
ah:e=5
goto c
L:ba=int32(*_u8(a,uint32(l0)+13))
if ba!=0{goto ai
}
X= *_i32(a,uint32(l0)+64)
bb= *_i32(a,uint32(X))
bc= *_i32(a,uint32(bb)+28)
v=m.T0[bc].(func(*base.Module,int32,int32)int32)(m,X,1)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if v==5{goto aj
}
if v!=0{i=v
goto d
}
be=int32(*_u8(a,uint32(l0)+18))
Y=be
ak:if Y&255==5{goto g
}
bf=1
*_u8(a,uint32(l0)+18)=uint8(bf)
goto M
aj:bg= *_i32(a,uint32(l0)+196)
bh= *_i32(a,uint32(l0)+192)
bi=m.T0[bh].(func(*base.Module,int32)int32)(m,bg)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi!=0{goto K
}
goto ah
ai:Y=u
goto ak
a:return 0
o:if l!=0{goto p
}
if af!=0{goto p
}
ag= *(*int32)(unsafe.Add(a,_consts[110]))
if ag!=0{goto al
}
am:z=int32(*_u8(a,uint32(l0)+18))
if 5<uint32(z){goto i
}
if int32(1)<<(uint(z)%32)&35==0{goto i
}
by=int32(*_u8(a,uint32(l0)+13))
if by!=0{goto an
}
ah= *_i32(a,uint32(l0)+64)
bz= *_i32(a,uint32(ah))
bA= *_i32(a,uint32(bz)+28)
bB=m.T0[bA].(func(*base.Module,int32,int32)int32)(m,ah,2)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB!=0{goto s
}
bD=int32(*_u8(a,uint32(l0)+18))
ai=bD
ao:if ai&255==5{goto i
}
bE=2
*_u8(a,uint32(l0)+18)=uint8(bE)
i:aj= *_i32(a,uint32(h)+28)
if aj!=0{goto ap
}
aq:bI=int32(*_u8(a,uint32(l0)+4))
if bI!=0{goto s
}
Fn23171(m,l0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
s:ak= *(*int32)(unsafe.Add(a,_consts[111]))
if ak==0{goto e
}
m.T0[ak].(func(*base.Module))(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto e
t:if x!=0{e=x
goto c
}
goto e
N:bl= *_i32(a,uint32(l0)+188)
bm= *_i32(a,uint32(h)+32)
x=m.T0[bm].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,bl,0,b+44)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if x!=0{goto t
}
bo= *_i32(a,uint32(b)+44)
if bo==0{goto t
}
goto O
Q:af=0
goto o
al:m.T0[ag].(func(*base.Module))(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto am
an:ai=z
goto ao
ap:bF= *_i32(a,uint32(l0)+188)
bG=m.T0[aj].(func(*base.Module,int32,int32,int32)int32)(m,h,bF,0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto aq
q:bP=0
*_u8(a,uint32(b)+16)=uint8(bP)
an= *_i32(a,uint32(l0)+68)
bQ= *_i32(a,uint32(an))
bR= *_i32(a,uint32(bQ)+8)
ao=m.T0[bR].(func(*base.Module,int32,int32,int32,int64)int32)(m,an,b+16,1,0)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if l!=0{goto u
}
A= *_i32(a,uint32(l0)+68)
ap= *_i32(a,uint32(A))
if ap==0{goto u
}
bT= *_i32(a,uint32(ap)+4)
bU=m.T0[bT].(func(*base.Module,int32)int32)(m,A)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*_i32(a,uint32(A))=0
u:if ao==522{goto ar
}
aq=ao
as:bW=int32(*_u8(a,uint32(b)+16))
o=aq
B=base.B2i32(bW==0)
goto m
ar:aq=0
goto as
R:e=776
goto c
S:bY=int32(*_u8(a,uint32(l0)+13))
if bY!=0{goto at
}
as= *_i32(a,uint32(l0)+64)
bZ= *_i32(a,uint32(as))
b0= *_i32(a,uint32(bZ)+28)
at=m.T0[b0].(func(*base.Module,int32,int32)int32)(m,as,4)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if at!=0{C=at
goto U
}
at:b2=4
*_u8(a,uint32(l0)+18)=uint8(b2)
goto T
v:cw=int32(*_u8(a,uint32(l0)+4))
if cw!=0{r=K
goto r
}
Fn23171(m,l0)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
r=K
goto r
V:b5=int32(*_u8(a,uint32(l0)+5))
if b5==2{K=0
goto v
}
p= *_i32(a,uint32(l0))
b6= *_i32(a,uint32(l0)+188)
b7= *_i32(a,uint32(p)+32)
D=m.T0[b7].(func(*base.Module,int32,int32,int32,int32)int32)(m,p,b6,0,b+16)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
E= *_i32(a,uint32(l0)+68)
if D!=0{H=D
I=E
goto w
}
b9= *_i32(a,uint32(b)+16)
if b9==0{H=D
I=E
goto w
}
*_i32(a,uint32(b)+44)=0
ca= *_i32(a,uint32(l0)+188)
cb= *_i32(a,uint32(p)+24)
au=m.T0[cb].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,p,ca,E,2050,b+44)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if au!=0{q=au
goto j
}
av=0
cd=int32(*_u8(a,uint32(b)+44))
if cd&1==av{q=av
goto j
}
*_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=65018
*_i32(a,uint32(b))=8945188
F=14
Fn22847(m,F,9158234,b)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
G= *_i32(a,uint32(l0)+68)
aw= *_i32(a,uint32(G))
if aw==0{q=F
goto j
}
cf= *_i32(a,uint32(aw)+4)
cg=m.T0[cf].(func(*base.Module,int32)int32)(m,G)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(G))=0
q=F
j:ci= *_i32(a,uint32(l0)+68)
H=q
I=ci
w:cj= *_i32(a,uint32(I))
if cj==0{K=H
goto v
}
goto W
X:ax= *_i32(a,uint32(l0)+68)
cl= *_i32(a,uint32(ax))
cm= *_i32(a,uint32(cl)+20)
ay=m.T0[cm].(func(*base.Module,int32,int32)int32)(m,ax,2)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if ay!=0{J=ay
goto Z
}
goto Y
ab: *_i32(a,uint32(l0)+220)=15573
cy=6
*_u8(a,uint32(l0)+17)=uint8(cy)
*_i32(a,uint32(l0)+44)=j
e=j
goto c
ac:if L!=522{i=L
goto d
}
a5=0
*_i64(a,uint32(b)+24)=a5
*_i64(a,uint32(b)+16)=a5
goto ad
ae:N=aC
au: *_i32(a,uint32(N)+20)=1
aD= *_i32(a,uint32(N)+48)
if aD!=0{N=aD
goto au
}
goto af
x:P=14
cW=int32(*_u8(a,uint32(l0)+13))
if cW!=0{d=P
goto b
}
cX=int32(*_u8(a,uint32(l0)+4))
if cX==0{goto av
}
aw:Q= *_i32(a,uint32(l0)+68)
aO= *_i32(a,uint32(Q))
if aO!=0{goto ax
}
ay:aP=Fn23176(m,l0)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if aP!=0{d=aP
goto b
}
aQ=0
*_u8(a,uint32(l0)+17)=uint8(aQ)
c5=5
*_u8(a,uint32(l0)+5)=uint8(c5)
d=aQ
goto b
ag:O= *_i32(a,uint32(l0)+232)
if O==0{goto y
}
cN=int32(*_i16(a,uint32(O)+40))
if cN<0{goto y
}
aG= *_i32(a,uint32(O)+72)
if aG!=0{s=aG
goto az
}
y:aH= *_i32(a,uint32(l0)+64)
aI= *_i32(a,uint32(aH))
if aI==0{goto aA
}
*_i64(a,uint32(f)+8)=0
cO= *_i32(a,uint32(aI)+24)
aJ=m.T0[cO].(func(*base.Module,int32,int32)int32)(m,aH,f+8)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if aJ!=0{d=aJ
goto b
}
a6= *_i64(a,uint32(l0)+168)
dD= *_i64(a,uint32(f)+8)
dE=base.I64_div_s(a6+dD-1,a6)
s=base.I32_wrap_i64(dE)
az:cQ= *_i32(a,uint32(l0)+160)
if uint32(cQ)<uint32(s){goto aB
}
if s!=0{goto x
}
aA:aK= *_i32(a,uint32(l0))
aL= *_i32(a,uint32(aK)+28)
if aL==0{goto aC
}
cR= *_i32(a,uint32(l0)+236)
cS=m.T0[aL].(func(*base.Module,int32,int32,int32)int32)(m,aK,cR,0)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
d=cS
goto b
aB: *_i32(a,uint32(l0)+160)=s
goto x
aC:d=0
goto b
av:cY= *_i32(a,uint32(l0)+64)
aN= *_i32(a,uint32(cY))
cZ= *_i32(a,uint32(aN))
if cZ<2{d=P
goto b
}
c0= *_i32(a,uint32(aN)+52)
if c0==0{d=P
goto b
}
goto aw
ax:c1= *_i32(a,uint32(aO)+4)
c2=m.T0[c1].(func(*base.Module,int32)int32)(m,Q)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
*_i32(a,uint32(Q))=0
goto ay
B:c7=int32(*_u8(a,uint32(c)+44))
if c7!=0{goto aD
}
aE:dd=int32(*_u8(a,uint32(c)+43))
if dd==0{goto aF
}
aG:dj=65535
*_u16(a,uint32(c)+40)=uint16(dj)
dk= *_i32(a,uint32(l0)+232)
aV=dk
goto C
aD:c8=int32(*_u8(a,uint32(c)+43))
if c8==0{goto aH
}
aI:R=0
*_i32(a,uint32(c)+104)=R
*_u8(a,uint32(c)+44)=uint8(R)
*_u8(a,uint32(c)+47)=uint8(R)
goto aE
aH:aT= *_i32(a,uint32(c)+4)
c9= *_i32(a,uint32(aT))
da= *_i32(a,uint32(c9)+56)
db=m.T0[da].(func(*base.Module,int32,int32,int32,int32)int32)(m,aT,0,1,9)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
goto aI
aF:aU= *_i32(a,uint32(c)+4)
de=int32(*_i16(a,uint32(c)+40))
df= *_i32(a,uint32(aU))
dg= *_i32(a,uint32(df)+56)
dh=m.T0[dg].(func(*base.Module,int32,int32,int32,int32)int32)(m,aU,de+3,1,5)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
goto aG
E:S=aW
aJ: *_i32(a,uint32(S)+20)=1
aX= *_i32(a,uint32(S)+48)
if aX!=0{S=aX
goto aJ
}
goto F
H:U=0
goto l
}
func Fn23173(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bI,bJ,j,i,p,ag,ah,ai,aj,bK,bL,bM,bN,ak,bO,t int32
var bP,bQ,bR,al,bS,bT,z,bU,bV,am,bW,bX,bY,bZ,an,b0 int32
var b1,ao,b2,b3,A,b4,ap,B,aq,b5,b6,C,b7,b8,k,ar int32
var b9,ca,as,cb,at,au,av,cc,cd,aw,ce,cf,ax,cg,ch,ay int32
var c,ci,cj,ck,cl,az,cm,cn,aA,co,q,D,aB,aC,aD,aE int32
var aF,cp,aG,E,aH,aI,u,F,cq,cr,aJ,aK,aL,cs,G,aM int32
var ct,H,aN,I,aO,l,cu,v,cv,cw,cx,cy,cz,cA,cB,cC int32
var cD,cE,J,cF,aP,aQ,aR,cG,cH,aS,aT,cI,cJ,cK,cL,cM int32
var w,aU,aV,cN,cO,cP,cQ,n,aW,cR,aX,cS,cT,cU,cV,aY int32
var cW,cX,f,K,L,g,cY,N,O,aZ,P,Q,a0,R,S,a1 int32
var x,a2,a3,r,a4,cZ,a5,c0,a6,a7,a8,c1,c2,a9,c3,ba int32
var c4,bb,bc,c5,c6,bd,c7,be,c8,bf,bg,c9,da,bh,db,bi int32
var dc,bj,bk,dd,de,T,df,bl,bm,d,h,dg,bn,dh,di,dj int32
var dk,s,U,bo,dl,bp,dm,dn,V,do,bq,dp,dq,br,dr,ds int32
var dt,du,dv,o,bs,dw,bt,dx,dy,dz,dA,e,bu,dB,bv,bw int32
var y,W,bx,X,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN int32
var Y,Z,by,bz,dO,aa,dP,bA,dQ,dR,dS,dT,dU,bB,ab,bC int32
var bD,dV,dW,dX,dY,dZ,d0,b int32
var d1,d2,d3,d4,d5,d6,d7,d8,d9,ac,ea,bE,bF,eb,ad,ae int64
var bG,af,ec,ed,bH,ee,ef,eg,eh,ei,ej,ek,el,em,en,eo int64
var ep,eq,er,es,et,eu,ev,ew,ex,ey,ez,eA,eB,eC int64
_,_,_,_,_,_,_,_,_,_,_=bL,bY,cz,cB,cU,dj,dz,dG,dI,dS,dY
bI=m.G0
bJ=m.G4
if bI-bJ<65536{goto n
}
j=m.G0
i=j+ -64
m.G0=i
p= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=p+1
if 5<=p{goto o
}
p:if l2==0{goto q
}
cW= *_i32(a,uint32(l0)+32)
cX= *_i32(a,uint32(cW))
f=cX+96
K=0
i:L= *_i32(a,uint32(f)+8)
g= *_i32(a,uint32(l0)+68)
cY=base.B2i32(uint32(L)<=uint32(g))
if uint32(L)<=uint32(g){goto r
}
N=0
s:O= *_i32(a,uint32(f)+12)
aZ=base.B2i32(uint32(O)<uint32(N))|base.B2i32(uint32(g)<uint32(O))
if aZ!=0{goto t
}
P=O
u:Q= *_i32(a,uint32(f)+16)
a0=base.B2i32(uint32(Q)<uint32(P))|base.B2i32(uint32(g)<uint32(Q))
if a0!=0{goto v
}
R=Q
w:S= *_i32(a,uint32(f)+20)
a1=base.B2i32(uint32(S)<uint32(R))|base.B2i32(uint32(g)<uint32(S))
if a1!=0{goto x
}
x=S
y:if aZ!=0{goto z
}
a2=2
A:if a0!=0{goto B
}
a3=3
C:if a1!=0{goto D
}
r=4
E:a4=f+4
cZ=int32(*_u8(a,uint32(l0)+46))
if cZ&2!=0{bl=K
goto j
}
if r!=0{goto F
}
a5=0
G:if a5!=0{s=r
U=x
goto f
}
c0=int32(*_u8(a,uint32(l0)+43))
if c0!=0{goto H
}
a6=1
a7=4
a8= *_i32(a,uint32(l0)+4)
c1= *_i32(a,uint32(a8))
c2= *_i32(a,uint32(c1)+56)
a9=m.T0[c2].(func(*base.Module,int32,int32,int32,int32)int32)(m,a8,a7,a6,10)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
switch a9{case 0:d=a6
h=a7
goto d
default:b=a9
case 5:goto I
}
b:m.G0=i- -64
return b
n:base.Wasm_trap_unreachable()
for{}
o:if 99<uint32(p){b=15
goto b
}
ag= *_i32(a,uint32(l0))
ah=8
ai=p-ah
if uint32(p)<=uint32(ah){goto J
}
aj=ai*ai*39
K:bK= *_i32(a,uint32(ag)+60)
bL=m.T0[bK].(func(*base.Module,int32,int32)int32)(m,ag,aj)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto p
J:aj=1
goto K
a:return 0
c:bu= *_i32(a,uint32(l0)+24)
if 0<bu{goto L
}
M:bz=0
*_u8(a,uint32(l0)+50)=uint8(bz)
dO=int32(*_i16(a,uint32(l0)+40))
if bz<=dO{goto N
}
O: *_i32(a,uint32(l1))=1
b=e
goto b
g:b=0
goto b
q:bN=int32(*_u8(a,uint32(l0)+50))
if bN==0{goto P
}
Q:b1=int32(*_u8(a,uint32(l0)+43))
if b1!=0{goto k
}
ao= *_i32(a,uint32(l0)+4)
b2= *_i32(a,uint32(ao))
b3= *_i32(a,uint32(b2)+56)
A=m.T0[b3].(func(*base.Module,int32,int32,int32,int32)int32)(m,ao,3,1,6)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if A==0{goto k
}
if A==5{goto R
}
ap=A
S:e=ap
goto c
T:cF= *_i32(a,uint32(l0)+32)
aP= *_i32(a,uint32(cF))
aQ=aP+96
aR=0
cG= *_i32(a,uint32(aP)+96)
cH= *_i32(a,uint32(l0)+68)
if cG!=cH{f=aQ
K=aR
goto i
}
aS=int32(*_u8(a,uint32(l0)+43))
if aS!=0{goto U
}
aT= *_i32(a,uint32(l0)+4)
cI= *_i32(a,uint32(aT))
cJ= *_i32(a,uint32(cI)+56)
cK=m.T0[cJ].(func(*base.Module,int32,int32,int32,int32)int32)(m,aT,3,1,6)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM=int32(*_u8(a,uint32(l0)+43))
w=cK
aU=cM
V:if aU&255!=2{goto W
}
X:switch w{case 0:goto Y
default:b=w
goto b
case 5:f=aQ
K=w
goto i
}
P:ak=Fn23193(m,l0,l1)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
switch ak{case 0:default:b=ak
goto b
case 5:goto Z
}
b0=int32(*_u8(a,uint32(l0)+50))
if b0==0{goto T
}
goto Q
Z:t= -1
bP= *_i32(a,uint32(l0)+32)
bQ= *_i32(a,uint32(bP))
if bQ==0{b=t
goto b
}
bR=int32(*_u8(a,uint32(l0)+43))
if bR!=0{b=t
goto b
}
al= *_i32(a,uint32(l0)+4)
bS= *_i32(a,uint32(al))
bT= *_i32(a,uint32(bS)+56)
z=m.T0[bT].(func(*base.Module,int32,int32,int32,int32)int32)(m,al,2,1,6)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if z==0{goto aa
}
if z==5{goto ab
}
an=z
ac:b=an
goto b
aa:bV=int32(*_u8(a,uint32(l0)+43))
if bV!=0{b=t
goto b
}
am= *_i32(a,uint32(l0)+4)
bW= *_i32(a,uint32(am))
bX= *_i32(a,uint32(bW)+56)
bY=m.T0[bX].(func(*base.Module,int32,int32,int32,int32)int32)(m,am,2,1,5)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b=t
goto b
ab:an=261
goto ac
k:B=0
*_u16(a,uint32(l0)+40)=uint16(B)
aq= *_i32(a,uint32(l0)+4)
b5= *_i32(a,uint32(aq))
b6= *_i32(a,uint32(b5)+52)
C=m.T0[b6].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,aq,B,32768,B,j+-52)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if C==8{goto ad
}
if C==1288{goto ae
}
J=C
af:if J!=0{e=J
goto c
}
goto g
R:ap= -1
goto S
ad:e= -1
goto c
ae:b8= *_i32(a,uint32(l0)+32)
k= *_i32(a,uint32(b8))
d1= *_i64(a,uint32(k))
*_i64(a,uint32(l0)+52)=d1
d2= *_i64(a,uint32(k)+8)
*_i64(a,uint32(l0)+60)=d2
d3= *_i64(a,uint32(k)+16)
*_i64(a,uint32(l0)+68)=d3
d4= *_i64(a,uint32(k)+24)
*_i64(a,uint32(l0)+76)=d4
d5= *_i64(a,uint32(k)+32)
*_i64(a,uint32(l0)+84)=d5
d6= *_i64(a,uint32(k)+40)
*_i64(a,uint32(l0)+92)=d6
ar= *_i32(a,uint32(l0)+8)
b9= *_i32(a,uint32(ar))
ca= *_i32(a,uint32(b9)+24)
as=m.T0[ca].(func(*base.Module,int32,int32)int32)(m,ar,j+-8)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if as!=0{e=as
goto c
}
d7= *_i64(a,uint32(i)+56)
if d7<=31{goto ag
}
av= *_i32(a,uint32(l0)+8)
cc= *_i32(a,uint32(av))
cd= *_i32(a,uint32(cc)+8)
aw=m.T0[cd].(func(*base.Module,int32,int32,int32,int64)int32)(m,av,j+-48,32,0)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if aw!=0{e=aw
goto c
}
d8= *_i64(a,uint32(l0)+84)
d9= *_i64(a,uint32(i)+32)
if d8!=d9{e= -1
goto c
}
cf= *_i32(a,uint32(l0)+36)
ax=7
cg=Fn22857(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if cg!=0{e=ax
goto c
}
ay=cf+24
ac=base.I64_extend_i32_s(ay)
c=Fn22859(m,ac)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if c==0{e=ax
goto c
}
cj= *_i32(a,uint32(l0)+80)
ck= *_i32(a,uint32(l0)+76)
ea=int64(*_u32(a,uint32(l0)+68))
cl= *_i32(a,uint32(l0)+36)
bE=ea*base.I64_extend_i32_u(cl+24)+32
bF=bE+ac
eb= *_i64(a,uint32(i)+56)
if eb<bF{v=0
goto h
}
ae=bF
af=bE
ad=ae
bG=af
ah:az= *_i32(a,uint32(l0)+8)
cm= *_i32(a,uint32(az))
cn= *_i32(a,uint32(cm)+8)
aA=m.T0[cn].(func(*base.Module,int32,int32,int32,int64)int32)(m,az,c,ay,bG)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if aA!=0{v=aA
goto h
}
q=0
ec= *_i64(a,uint32(l0)+84)
ed= *_i64(a,uint32(c)+8)
if ec!=ed{l=q
goto e
}
D= *_i32(a,uint32(c))
aB=8
aC=int32(uint32((D^base.I32_rotr(D,int32(16)))&-16711936)>>(uint(aB)%32))^base.I32_rotr(D,aB)
if aC==0{l=q
goto e
}
aD= *_i32(a,uint32(l0)+36)
if aD==0{l=q
goto e
}
aE=l0+76
aF= *_i32(a,uint32(l0)+80)
cp= *_i32(a,uint32(l0)+76)
aG=int32(*_u8(a,uint32(l0)+65))
if aG!=0{goto ai
}
cq= *_i32(a,uint32(c))
cr= *_i32(a,uint32(c)+4)
aJ=cq
aK=cr
aj:aL=aJ+(aF+cp)
*_i32(a,uint32(l0)+76)=aL
*_i32(a,uint32(l0)+80)=aK+aF+aL
Fn23196(m,base.B2i32(aG==0),c+24,aD,aE,aE)
a=m.M
cs= *_i32(a,uint32(l0)+76)
G= *_i32(a,uint32(c)+16)
aM=8
if cs!=int32(uint32((G^base.I32_rotr(G,int32(16)))&-16711936)>>(uint(aM)%32))^base.I32_rotr(G,aM){l=q
goto e
}
ct= *_i32(a,uint32(l0)+80)
H= *_i32(a,uint32(c)+20)
aN=8
if ct!=int32(uint32((H^base.I32_rotr(H,int32(16)))&-16711936)>>(uint(aN)%32))^base.I32_rotr(H,aN){l=q
goto e
}
*_i32(a,uint32(j+-56))=aC
I= *_i32(a,uint32(c)+4)
aO=8
*_i32(a,uint32(j+-60))=int32(uint32((I^base.I32_rotr(I,int32(16)))&-16711936)>>(uint(aO)%32))^base.I32_rotr(I,aO)
l=1
e:if l!=0{goto ak
}
al:v=0
h: *_i32(a,uint32(l0)+80)=cj
*_i32(a,uint32(l0)+76)=ck
cv= *(*int32)(unsafe.Add(a,_consts[112]))
if cv!=0{goto am
}
an:cD= *(*int32)(unsafe.Add(a,_consts[113]))
m.T0[cD].(func(*base.Module,int32))(m,c)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
J=v
goto af
ag: *_i32(a,uint32(l1))=1
at= *_i32(a,uint32(l0)+68)
if at!=0{goto ao
}
au=0
ap:if at!=0{e=au
goto c
}
goto g
ao:au= -1
goto ap
ai:E= *_i32(a,uint32(c))
aH=16
aI= -16711936
u=8
F= *_i32(a,uint32(c)+4)
aJ=int32(uint32((E^base.I32_rotr(E,aH))&aI)>>(uint(u)%32))^base.I32_rotr(E,u)
aK=int32(uint32((F^base.I32_rotr(F,aH))&aI)>>(uint(u)%32))^base.I32_rotr(F,u)
goto aj
ak:cu= *_i32(a,uint32(i)+4)
if cu!=0{goto aq
}
bH=ad+ac
ee= *_i64(a,uint32(i)+56)
if bH<=ee{ae=bH
af=ad
ad=ae
bG=af
goto ah
}
goto al
aq:v= -1
goto h
am:cw= *(*int32)(unsafe.Add(a,_consts[114]))
cx=m.T0[cw].(func(*base.Module,int32)int32)(m,c)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz=28166848
cA= *(*int32)(unsafe.Add(a,_consts[115]))
*(*int32)(unsafe.Add(a,_consts[115]))=cA-cx
cB=28166884
cC= *(*int32)(unsafe.Add(a,_consts[116]))
*(*int32)(unsafe.Add(a,_consts[116]))=cC-1
goto an
U:w=aR
aU=aS
goto V
W:aV= *_i32(a,uint32(l0)+4)
cN= *_i32(a,uint32(aV))
cO= *_i32(a,uint32(cN)+60)
m.T0[cO].(func(*base.Module,int32))(m,aV)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
goto X
Y:cQ= *_i32(a,uint32(l0)+32)
n= *_i32(a,uint32(cQ))
ef= *_i64(a,uint32(n))
eg= *_i64(a,uint32(l0)+52)
eh= *_i64(a,uint32(n+8))
ei= *_i64(a,uint32(l0+60))
ej= *_i64(a,uint32(n+16))
ek= *_i64(a,uint32(l0+68))
el= *_i64(a,uint32(n+24))
em= *_i64(a,uint32(l0+76))
en= *_i64(a,uint32(n+32))
eo= *_i64(a,uint32(l0+84))
ep= *_i64(a,uint32(n+40))
eq= *_i64(a,uint32(l0+92))
if ef^eg|(eh^ei)|(ej^ek|(el^em))|(en^eo|(ep^eq))==0{aY=0
*_u16(a,uint32(l0)+40)=uint16(aY)
b=aY
goto b
}
aW= -1
cR=int32(*_u8(a,uint32(l0)+43))
if cR!=0{b=aW
goto b
}
aX= *_i32(a,uint32(l0)+4)
cS= *_i32(a,uint32(aX))
cT= *_i32(a,uint32(cS)+56)
cU=m.T0[cT].(func(*base.Module,int32,int32,int32,int32)int32)(m,aX,3,1,5)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
b=aW
goto b
r:N=L
goto s
t:P=N
goto u
v:R=P
goto w
x:x=R
goto y
z:a2=cY
goto A
B:a3=a2
goto C
D:r=a3
goto E
f:bo=s+3
dl=int32(*_u8(a,uint32(l0)+43))
if dl!=0{goto l
}
bp= *_i32(a,uint32(l0)+4)
dm= *_i32(a,uint32(bp))
dn= *_i32(a,uint32(dm)+56)
V=m.T0[dn].(func(*base.Module,int32,int32,int32,int32)int32)(m,bp,bo,1,6)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if V==0{goto l
}
if V&255==5{goto ar
}
bq=V
as:b=bq
goto b
d: *_i32(a,uint32(a4+d<<2))=g
dg=int32(*_u8(a,uint32(l0)+43))
if dg==0{goto at
}
au:s=d
U=g
goto f
j:if r!=0{s=r
U=x
goto f
}
if bl==5{goto av
}
bm=1288
aw:b=bm
goto b
F:a5=base.B2i32(uint32(g)<=uint32(x))
goto G
H:d=1
h=4
goto d
I:ba=2
c4=int32(*_u8(a,uint32(l0)+43))
if c4!=0{goto ax
}
bb=5
bc= *_i32(a,uint32(l0)+4)
c5= *_i32(a,uint32(bc))
c6= *_i32(a,uint32(c5)+56)
bd=m.T0[c6].(func(*base.Module,int32,int32,int32,int32)int32)(m,bc,bb,1,10)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
switch bd{case 0:d=ba
h=bb
goto d
default:b=bd
goto b
case 5:goto ay
}
ax:d=ba
h=5
goto d
ay:be=3
c8=int32(*_u8(a,uint32(l0)+43))
if c8!=0{goto az
}
bf=6
bg= *_i32(a,uint32(l0)+4)
c9= *_i32(a,uint32(bg))
da= *_i32(a,uint32(c9)+56)
bh=m.T0[da].(func(*base.Module,int32,int32,int32,int32)int32)(m,bg,bf,1,10)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
switch bh{case 0:d=be
h=bf
goto d
default:b=bh
goto b
case 5:goto aA
}
az:d=be
h=6
goto d
aA:bi=4
dc=int32(*_u8(a,uint32(l0)+43))
if dc!=0{goto aB
}
bj=7
bk= *_i32(a,uint32(l0)+4)
dd= *_i32(a,uint32(bk))
de= *_i32(a,uint32(dd)+56)
T=m.T0[de].(func(*base.Module,int32,int32,int32,int32)int32)(m,bk,bj,1,10)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
switch T{case 0:d=bi
h=bj
goto d
default:b=T
goto b
case 5:bl=T
goto j
}
aB:d=bi
h=7
goto d
av:bm= -1
goto aw
at:bn= *_i32(a,uint32(l0)+4)
dh= *_i32(a,uint32(bn))
di= *_i32(a,uint32(dh)+56)
dj=m.T0[di].(func(*base.Module,int32,int32,int32,int32)int32)(m,bn,h,1,9)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
goto au
l:dp= *_i32(a,uint32(f))
*_i32(a,uint32(l0)+100)=dp+1
dq=int32(*_u8(a,uint32(l0)+43))
if dq!=2{goto aC
}
aD:du= *_i32(a,uint32(a4+s<<2))
if U==du{goto aE
}
aF:bs= -1
dw=int32(*_u8(a,uint32(l0)+43))
if dw!=0{b=bs
goto b
}
bt= *_i32(a,uint32(l0)+4)
dx= *_i32(a,uint32(bt))
dy= *_i32(a,uint32(dx)+56)
dz=m.T0[dy].(func(*base.Module,int32,int32,int32,int32)int32)(m,bt,bo,1,5)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
b=bs
goto b
ar:bq= -1
goto as
aC:br= *_i32(a,uint32(l0)+4)
dr= *_i32(a,uint32(br))
ds= *_i32(a,uint32(dr)+60)
m.T0[ds].(func(*base.Module,int32))(m,br)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
goto aD
aG: *_u16(a,uint32(l0)+40)=uint16(s)
goto g
aE:dv= *_i32(a,uint32(l0)+32)
o= *_i32(a,uint32(dv))
er= *_i64(a,uint32(o))
es= *_i64(a,uint32(l0)+52)
et= *_i64(a,uint32(o+8))
eu= *_i64(a,uint32(l0+60))
ev= *_i64(a,uint32(o+16))
ew= *_i64(a,uint32(l0+68))
ex= *_i64(a,uint32(o+24))
ey= *_i64(a,uint32(l0+76))
ez= *_i64(a,uint32(o+32))
eA= *_i64(a,uint32(l0+84))
eB= *_i64(a,uint32(o+40))
eC= *_i64(a,uint32(l0+92))
if er^es|(et^eu)|(ev^ew|(ex^ey))|(ez^eA|(eB^eC))==0{goto aG
}
goto aF
L:dB= *_i32(a,uint32(l0)+32)
bv=0
bw=bv
y=bv
W=dB
bx=bu
aH:X= *_i32(a,uint32(y+W))
if X!=0{goto aI
}
Y=W
Z=bx
aJ: *_i32(a,uint32(y+Y))=0
by=bw+1
if by<Z{bw=by
y=y+4
W=Y
bx=Z
goto aH
}
goto M
aI:dC= *(*int32)(unsafe.Add(a,_consts[112]))
if dC!=0{goto aK
}
aL:dK= *(*int32)(unsafe.Add(a,_consts[113]))
m.T0[dK].(func(*base.Module,int32))(m,X)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
dM= *_i32(a,uint32(l0)+24)
dN= *_i32(a,uint32(l0)+32)
Y=dN
Z=dM
goto aJ
aK:dD= *(*int32)(unsafe.Add(a,_consts[114]))
dE=m.T0[dD].(func(*base.Module,int32)int32)(m,X)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG=28166848
dH= *(*int32)(unsafe.Add(a,_consts[115]))
*(*int32)(unsafe.Add(a,_consts[115]))=dH-dE
dI=28166884
dJ= *(*int32)(unsafe.Add(a,_consts[116]))
*(*int32)(unsafe.Add(a,_consts[116]))=dJ-1
goto aL
N:aa=int32(*_u8(a,uint32(l0)+43))
dP=int32(*_u8(a,uint32(l0)+44))
if dP!=0{goto aM
}
bC=aa
aN:if bC&255==0{goto aO
}
m:d0=65535
*_u16(a,uint32(l0)+40)=uint16(d0)
goto O
aM:if aa&255==0{goto aP
}
bB=aa
aQ:ab=0
*_i32(a,uint32(l0)+104)=ab
*_u8(a,uint32(l0)+44)=uint8(ab)
*_u8(a,uint32(l0)+47)=uint8(ab)
bC=bB
goto aN
aP:bA= *_i32(a,uint32(l0)+4)
dQ= *_i32(a,uint32(bA))
dR= *_i32(a,uint32(dQ)+56)
dS=m.T0[dR].(func(*base.Module,int32,int32,int32,int32)int32)(m,bA,0,1,9)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
dU=int32(*_u8(a,uint32(l0)+43))
bB=dU
goto aQ
aO:bD= *_i32(a,uint32(l0)+4)
dV=int32(*_i16(a,uint32(l0)+40))
dW= *_i32(a,uint32(bD))
dX= *_i32(a,uint32(dW)+56)
dY=m.T0[dX].(func(*base.Module,int32,int32,int32,int32)int32)(m,bD,dV+3,1,5)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
goto m
goto m
}
func Fn24238(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var T,t,d,a6,U,a7,v,as,at,w,a8,F,G,V,H,W int32
var a9,I,X,ba,au,av,bb,bc,J,K,Y,h,Z,bd,be,aw int32
var x,bf,bg,bh,bi,ax,i,aa,bj,bk,ay,y,bl,bm,bn,bo int32
var az,aA,aB,bp,bq,j,L,br,bs,aC,z,bt,bu,bv,bw,k int32
var N,bx,by,aD,A,bz,bA,bB,bC,aE,bD,bE,O,bF,bG,bH int32
var bI,bJ,bK,e,ab,bL,aF,bM,ac,bN,bO,bP,bQ,bR,ad,aG int32
var bS,bT,bU,bV,bW,B,C,l,P,bX,bY,aH,D,bZ,b0,b1 int32
var b2,b3,b4,Q,b5,b6,b7,b8,b9,ca,cb,cc,cd,f,ae,ce int32
var aI,cf,aJ,cg,ch,ci,cj,ck,cl,aK,cm,cn,aL,co,aM,aN int32
var cp,cq,cr,af,cs,b,ct,cu,R,cv,cw,cx,cy,ag,ah,aO int32
var cz,cA,cB,cC,aP,cD,cE,cF,ai,cG,aQ,cH,aj,cI,cJ,cK int32
var cL,cM,g,cN,aR int32
var ak,u,cO,cP,cQ,aS,cR,n,cS,aT,cT,o,S,cU,cV,c int64
var cW,cX,p,cY,aU,E,cZ,aV,c0,q,c1,aW,aX,aY,aZ,a0 int64
var c2,a1 int64
var c3,c4,r,a2,c5,c6,s,a3,al,am,an,ao,ap float64
var a4,aq,a5,ar float32
_,_,_,_,_,_,_,_,_,_=bi,bo,bw,bC,b2,b6,b9,cc,cB,cE
T=0
ak=0
t=m.G0
d=t+ -64
m.G0=d
a6= *_i32(a,uint32(l0)+60)
if a6==T{goto s
}
aR=518
t:m.G0=d- -64
return aR
s:U=1
a7= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=a7+U
u=0
*_i64(a,uint32(d)+16)=u
*_i64(a,uint32(d)+24)=u
*_i64(a,uint32(d)+32)=u
*_i64(a,uint32(d)+40)=u
*_i64(a,uint32(d)+48)=u
*_i64(a,uint32(d)+56)=u
v=0
if l1<2{goto u
}
as=l1-4
at=int32(*_u8(a,uint32(l0)+21))
if as<at{goto v
}
w=at
w:a8=int32(*_u8(a,uint32(l0)+22))
if a8!=0{goto x
}
if w<=0{goto i
}
F=l2+16
G=t+ -40
V=T
y:H= *_i32(a,uint32(F-4))
W=int32(*_u16(a,uint32(H)+16))
if W&8!=0{goto z
}
if W&36!=0{goto A
}
if W&18==0{r=float64(0)
goto j
}
c4=Fn22865(m,H)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
r=c4
j:if base.F64_lt(r,float64(0))!=0{goto B
}
a2=float64(0.9999998807907104)
C:a4=base.F32_demote_f64(r)
if base.F64_lt(r,base.F64_promote_f32(a4))!=0{goto D
}
aq=a4
E: *_f32(a,uint32(G))=aq
I= *_i32(a,uint32(F))
X=int32(*_u16(a,uint32(I)+16))
if X&8!=0{goto F
}
if X&36!=0{goto G
}
if X&18==0{s=float64(0)
goto k
}
c6=Fn22865(m,I)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
s=c6
k:if base.F64_lt(s,float64(0))!=0{goto H
}
a3=float64(1.0000001192092896)
I:a5=base.F32_demote_f64(s)
if base.F64_gt(s,base.F64_promote_f32(a5))!=0{goto J
}
ar=a5
K: *_f32(a,uint32(G+4))=ar
if base.F32_gt(aq,ar)==0{goto L
}
bb=Fn24239(m,l0,V+1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
g=bb
b:Fn24222(m,l0)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
aR=g
goto t
l:aL=Fn24241(m,l0,t+-48,0,t+-52)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if aL!=0{g=aL
goto b
}
aM= *_i32(a,uint32(d)+12)
aN=Fn24242(m,l0,aM,t+-48,0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq=Fn24232(m,l0,aM)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if aN!=0{goto M
}
af=cq
N:if af!=0{g=af
goto b
}
cs=int32(*_u16(a,uint32(l0)+26))
if cs==0{goto O
}
a0= *_i64(a,uint32(l3))
b= *_i32(a,uint32(l0)+108)
ct=Fn23021(m,b,0)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if ct!=0{goto m
}
R= *_i32(a,uint32(b)+100)
cv=int32(*_u8(a,uint32(R)+17))
if cv&144!=0{goto P
}
cx=4
*_u16(a,uint32(R)+16)=uint16(cx)
*_i64(a,uint32(R))=a0
m:cy=int32(*_u16(a,uint32(l0)+26))
if cy!=0{goto Q
}
R:cE=Fn22901(m,b)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if b==0{goto S
}
ai= *_i32(a,uint32(b))
c2= *_i64(a,uint32(b)+136)
if 0<c2{goto T
}
U:aQ=Fn22911(m,b)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
aj=0
*_i32(a,uint32(b)+36)=aj
cI=1
*_u8(a,uint32(b)+151)=uint8(cI)
a1=0
*_i64(a,uint32(b)+40)=a1
cJ=65282
*_u16(a,uint32(b)+148)=uint16(cJ)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=a1
*_i32(a,uint32(b)+48)=aj
if aQ==aj{goto V
}
n:cL=Fn22912(m,ai,aQ)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
g=cL
goto b
o:aK=Fn22912(m,ae,aI)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(l0)+12)
aZ= *_i64(a,uint32(cn)+40)
*_i64(a,uint32(l3))=aZ
*_i64(a,uint32(d)+16)=aZ
if aK!=0{g=aK
goto b
}
goto l
W:ck=Fn24239(m,l0,0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
g=ck
goto b
h:l= *_i32(a,uint32(l2))
P=int32(*_u16(a,uint32(l)+16))
if int64(1)<<(uint(base.I64_extend_i32_u(P))%64)&-6148914691236517206==0{goto X
}
Q=B
Y:if l1<2{g=Q
goto b
}
if Q!=0{g=Q
goto b
}
*_i32(a,uint32(d)+12)=0
if C!=0{goto Z
}
aY=E
aa: *_i64(a,uint32(l3))=aY
goto l
u:E=ak
B=v
C=U
goto h
v:w=as
goto w
i:S=0
j= *_i32(a,uint32(l2)+8)
L=int32(*_u16(a,uint32(j)+16))
if int64(1)<<(uint(base.I64_extend_i32_u(L))%64)&-6148914691236517206!=S{E=S
B=v
C=U
goto h
}
if L&36!=0{goto ab
}
if L&8!=0{goto ac
}
if L&18==0{c=S
goto c
}
br= *_i32(a,uint32(j)+8)
if br==0{c=S
goto c
}
bs=m.G0
aC=16
z=bs-aC
m.G0=z
*_i64(a,uint32(z)+8)=0
bt= *_i32(a,uint32(j)+8)
bu= *_i32(a,uint32(j)+12)
bv=int32(*_u8(a,uint32(j)+18))
bw=Fn23037(m,bt,z+8,bu,bv)
a=m.M
cV= *_i64(a,uint32(z)+8)
m.G0=z+aC
c=cV
c: *_i64(a,uint32(d)+16)=c
k= *_i32(a,uint32(l2))
N=int32(*_u16(a,uint32(k)+16))
if int64(1)<<(uint(base.I64_extend_i32_u(N))%64)&-6148914691236517206!=0{goto p
}
if N&36!=0{goto ad
}
if N&8!=0{goto ae
}
if N&18==0{p=ak
goto d
}
bx= *_i32(a,uint32(k)+8)
if bx==0{p=ak
goto d
}
by=m.G0
aD=16
A=by-aD
m.G0=A
*_i64(a,uint32(A)+8)=0
bz= *_i32(a,uint32(k)+8)
bA= *_i32(a,uint32(k)+12)
bB=int32(*_u8(a,uint32(k)+18))
bC=Fn23037(m,bz,A+8,bA,bB)
a=m.M
cX= *_i64(a,uint32(A)+8)
m.G0=A+aD
p=cX
d:if c!=p{goto p
}
E=c
B=v
C=0
goto h
af:J=l2+16
K=t+ -40
Y=T
ag:h= *_i32(a,uint32(J-4))
Z=int32(*_u16(a,uint32(h)+16))
if Z&36!=0{goto ah
}
if Z&8!=0{goto ai
}
aS=0
if Z&18==0{n=aS
goto e
}
bd= *_i32(a,uint32(h)+8)
if bd==0{n=aS
goto e
}
be=m.G0
aw=16
x=be-aw
m.G0=x
*_i64(a,uint32(x)+8)=0
bf= *_i32(a,uint32(h)+8)
bg= *_i32(a,uint32(h)+12)
bh=int32(*_u8(a,uint32(h)+18))
bi=Fn23037(m,bf,x+8,bg,bh)
a=m.M
cR= *_i64(a,uint32(x)+8)
m.G0=x+aw
n=cR
e:ax=base.I32_wrap_i64(n)
*_i32(a,uint32(K))=ax
i= *_i32(a,uint32(J))
aa=int32(*_u16(a,uint32(i)+16))
if aa&36!=0{goto aj
}
if aa&8!=0{goto ak
}
aT=0
if aa&18==0{o=aT
goto f
}
bj= *_i32(a,uint32(i)+8)
if bj==0{o=aT
goto f
}
bk=m.G0
ay=16
y=bk-ay
m.G0=y
*_i64(a,uint32(y)+8)=0
bl= *_i32(a,uint32(i)+8)
bm= *_i32(a,uint32(i)+12)
bn=int32(*_u8(a,uint32(i)+18))
bo=Fn23037(m,bl,y+8,bm,bn)
a=m.M
cT= *_i64(a,uint32(y)+8)
m.G0=y+ay
o=cT
f:az=base.I32_wrap_i64(o)
*_i32(a,uint32(K+4))=az
if ax<=az{goto al
}
bp=Fn24239(m,l0,Y+1)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
g=bp
goto b
x:if w<=0{goto i
}
goto af
z:c3= *_f64(a,uint32(H))
r=c3
goto j
A:cO= *_i64(a,uint32(H))
r=base.F64_convert_i64_s(cO)
goto j
a:return 0
B:a2=float64(1.0000001192092896)
goto C
D:aq=base.F32_demote_f64(base.F64_mul(r,a2))
goto E
F:c5= *_f64(a,uint32(I))
s=c5
goto k
G:cP= *_i64(a,uint32(I))
s=base.F64_convert_i64_s(cP)
goto k
H:a3=float64(0.9999998807907104)
goto I
J:ar=base.F32_demote_f64(base.F64_mul(s,a3))
goto K
L:au=8
av=V+2
if w<=av{goto i
}
F=F+au
G=G+au
V=av
goto y
ah:cQ= *_i64(a,uint32(h))
n=cQ
goto e
ai:al= *_f64(a,uint32(h))
if base.F64_lt(al,float64(-9.223372036854775e+18))!=0{goto am
}
if base.F64_gt(al,float64(9.223372036854775e+18))!=0{goto an
}
n=base.I64_trunc_sat_f64_s(al)
goto e
am:n=int64(-9223372036854775807-1)
goto e
an:n=9223372036854775807
goto e
aj:cS= *_i64(a,uint32(i))
o=cS
goto f
ak:am= *_f64(a,uint32(i))
if base.F64_lt(am,float64(-9.223372036854775e+18))!=0{goto ao
}
if base.F64_gt(am,float64(9.223372036854775e+18))!=0{goto ap
}
o=base.I64_trunc_sat_f64_s(am)
goto f
ao:o=int64(-9223372036854775807-1)
goto f
ap:o=9223372036854775807
goto f
al:aA=8
aB=Y+2
if w<=aB{goto i
}
J=J+aA
K=K+aA
Y=aB
goto ag
ab:cU= *_i64(a,uint32(j))
c=cU
goto c
ac:an= *_f64(a,uint32(j))
if base.F64_lt(an,float64(-9.223372036854775e+18))!=0{goto aq
}
if base.F64_gt(an,float64(9.223372036854775e+18))!=0{goto ar
}
c=base.I64_trunc_sat_f64_s(an)
goto c
aq:c=int64(-9223372036854775807-1)
goto c
ar:c=9223372036854775807
goto c
p:aE= *_i32(a,uint32(l0)+84)
bD=Fn23021(m,aE,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD!=0{goto q
}
O= *_i32(a,uint32(aE)+100)
bF=int32(*_u8(a,uint32(O)+17))
if bF&144!=0{goto as
}
bH=4
*_u16(a,uint32(O)+16)=uint16(bH)
*_i64(a,uint32(O))=c
q:bI= *_i32(a,uint32(l0)+84)
bJ=Fn22901(m,bI)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
e= *_i32(a,uint32(l0)+84)
if e==0{ad=v
goto r
}
ab= *_i32(a,uint32(e))
cY= *_i64(a,uint32(e)+136)
if 0<cY{goto at
}
au:aF=Fn22911(m,e)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
ac=0
*_i32(a,uint32(e)+36)=ac
bN=1
*_u8(a,uint32(e)+151)=uint8(bN)
aU=0
*_i64(a,uint32(e)+40)=aU
bO=65282
*_u16(a,uint32(e)+148)=uint16(bO)
*_i64(a,uint32(e)+28)= -4294967295
*_i64(a,uint32(e)+64)=aU
*_i32(a,uint32(e)+48)=ac
if aF==ac{goto av
}
aw:bQ=Fn22912(m,ab,aF)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
ad=bQ
r:aG=0
if bJ!=100{E=c
B=ad
C=aG
goto h
}
bS= *_i32(a,uint32(l0)+12)
bT=int32(*_u8(a,uint32(bS)+92))
bU=int32(*_u8(a,uint32(bT)+uint32(_consts[117])))
if bU!=5{goto W
}
bV=Fn24240(m,l0,c)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
E=c
B=bV
C=aG
goto h
ad:cW= *_i64(a,uint32(k))
p=cW
goto d
ae:ao= *_f64(a,uint32(k))
if base.F64_lt(ao,float64(-9.223372036854775e+18))!=0{goto ax
}
if base.F64_gt(ao,float64(9.223372036854775e+18))!=0{goto ay
}
p=base.I64_trunc_sat_f64_s(ao)
goto d
ax:p=int64(-9223372036854775807-1)
goto d
ay:p=9223372036854775807
goto d
as:Fn22916(m,O,c)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto q
at:Fn22910(m,ab,e)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto au
av:bP=int32(*_u8(a,uint32(ab)+87))
if bP==0{ad=v
goto r
}
goto aw
X:if P&36!=0{goto az
}
if P&8!=0{goto aA
}
aV=0
if P&18==0{q=aV
goto g
}
bX= *_i32(a,uint32(l)+8)
if bX==0{q=aV
goto g
}
bY=m.G0
aH=16
D=bY-aH
m.G0=D
*_i64(a,uint32(D)+8)=0
bZ= *_i32(a,uint32(l)+8)
b0= *_i32(a,uint32(l)+12)
b1=int32(*_u8(a,uint32(l)+18))
b2=Fn23037(m,bZ,D+8,b0,b1)
a=m.M
c0= *_i64(a,uint32(D)+8)
m.G0=D+aH
q=c0
g:b3=Fn24240(m,l0,q)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Q=b3
goto Y
az:cZ= *_i64(a,uint32(l))
q=cZ
goto g
aA:ap= *_f64(a,uint32(l))
if base.F64_lt(ap,float64(-9.223372036854775e+18))!=0{goto aB
}
if base.F64_gt(ap,float64(9.223372036854775e+18))!=0{goto aC
}
q=base.I64_trunc_sat_f64_s(ap)
goto g
aB:q=int64(-9223372036854775807-1)
goto g
aC:q=9223372036854775807
goto g
Z:b5= *_i32(a,uint32(l0)+88)
b6=Fn23021(m,b5,0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *_i32(a,uint32(l0)+88)
b9=Fn23021(m,b8,1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb= *_i32(a,uint32(l0)+88)
cc=Fn22901(m,cb)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
f= *_i32(a,uint32(l0)+88)
if f!=0{goto aD
}
aE:cj= *_i32(a,uint32(l0)+12)
aX= *_i64(a,uint32(cj)+40)
*_i64(a,uint32(d)+16)=aX
aY=aX
goto aa
aD:ae= *_i32(a,uint32(f))
c1= *_i64(a,uint32(f)+136)
if 0<c1{goto aF
}
aG:aI=Fn22911(m,f)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
aJ=0
*_i32(a,uint32(f)+36)=aJ
cg=1
*_u8(a,uint32(f)+151)=uint8(cg)
aW=0
*_i64(a,uint32(f)+40)=aW
ch=65282
*_u16(a,uint32(f)+148)=uint16(ch)
*_i64(a,uint32(f)+28)= -4294967295
*_i64(a,uint32(f)+64)=aW
*_i32(a,uint32(f)+48)=aJ
if aI!=0{goto o
}
ci=int32(*_u8(a,uint32(ae)+87))
if ci!=0{goto o
}
goto aE
aF:Fn22910(m,ae,f)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto aG
M:af=aN
goto N
O:g=0
goto b
P:Fn22916(m,R,a0)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto m
Q:ag=l2+12
ah=0
aH:aO=2
cz=int32(*_u8(a,uint32(l0)+21))
cA= *_i32(a,uint32(ag+cz<<(uint(aO)%32)))
cB=Fn23026(m,b,ah+aO,cA)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
aP=ah+1
cD=int32(*_u16(a,uint32(l0)+26))
if uint32(aP)<uint32(cD){ag=ag+4
ah=aP
goto aH
}
goto R
S:g=0
goto b
T:Fn22910(m,ai,b)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto U
V:cK=int32(*_u8(a,uint32(ai)+87))
if cK==0{g=0
goto b
}
goto n
goto n
}
func Fn24386(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,as,at,au,d,av,aw,b,F,t,G,H,ax,ay,I,az int32
var aA,aB,aC,c,J,aD,u,aE,aF,K,aG,aH,L,v,k,aI int32
var aJ,N,aK,aL,O,w,l,aM,aN,P,aO,aP,Q,x,R,aQ int32
var aR,aS,y,S,aT,aU,aV,aW,T,o,U,aX,aY,aZ,a0,V int32
var p,W,a1,a2,a3,a4,f,a5,a6,a7,a8,a9,X,ba,z,bb int32
var Y,bc,bd,Z,aa,ab,ac,ad,be,ae,bf,bg,bh,bi,bj,bk int32
var bl,q,bm,bn,bo,bp,bq,br,af,bs,bt,ag,ah,bu,A,bv int32
var bw,ai,bx,by,bz,bA,bB,B,e,bC,bD,bE,bF,aj,bG,bH int32
var bI,bJ,bK,bL,ak,bM,bN,bO,bP,al,bQ,bR,bS,bT,bU,bV int32
var C,bW,bX,bY,bZ,b0,b1,b2,am,b3,b4,b5,b6,b7,b8,b9 int32
var ca,cb,cc,cd,D,ce,cf,an,cg,ch,ci,cj,ck,n,cl,cm int32
var cn,co,ao,cp,cq,cr,cs,ct,h,ap,g,i,cu,aq,cv,cw int32
var cx,cy,cz,j int32
var cA,cB,cC,cD,cE,E,r,ar,cF,cG int64
_=bZ
s=0
as=m.G0
at=m.G4
if as-at<65536{goto A
}
au=m.G0
d=au-112
m.G0=d
av=int32(*_u8(a,uint32(l0)+17))
if av&1!=0{goto B
}
b= *_i32(a,uint32(l0)+8)
F=0
*_u8(a,uint32(l2))=uint8(F)
t=int32(*_u8(a,uint32(b)+113))
if t&1==F{goto C
}
H=t
D:ax= *_i32(a,uint32(b))
switch ax{case 0:goto E
case 1:goto q
case 2:ah=H
goto r
case 3:goto F
case 4:goto G
default:g=s
}
d:if l1==0{j=g
goto e
}
i=g
H:cu=int32(*_u8(a,uint32(l1)+1075))
if cu&64==0{j=i
goto e
}
aq= *_i32(a,uint32(l1)+2064)
if aq!=0{goto I
}
s:cw= *_i32(a,uint32(l0))
cx= *_i32(a,uint32(cw)+8)
if cx<=0{j=i
goto e
}
cy=int32(*_u8(a,uint32(l2)))
*_i32(a,uint32(d)+4)=cy
*_i32(a,uint32(d))=i
Fn24491(m,l1,l0,9093408,d)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
j=i
e:m.G0=d+112
return j
A:base.Wasm_trap_unreachable()
for{}
B:aw=1
*_u8(a,uint32(l2))=uint8(aw)
j=s
goto e
C:G=t|1
*_u8(a,uint32(b)+113)=uint8(G)
H=G
goto D
r:if ah&4==0{goto J
}
K:A= *_i32(a,uint32(b)+36)
if A==0{goto f
}
bv= *_i32(a,uint32(b)+40)
if bv!=0{goto f
}
bw= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=A
ai=Fn24311(m,A,l1,l2)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(b)+40)=ai
by= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bw
*_i32(a,uint32(b)+36)=by
if ai!=0{goto f
}
bz=int32(*_u8(a,uint32(l2)))
if bz!=1{goto f
}
bA=Fn24388(m,l0,l1,b+32)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
g=bA
goto d
k:Fn24387(m,l0,l1)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
q=l1+1096
Fn25425(m,q)
a=m.M
cA= *_i64(a,uint32(q)+8)
*_i64(a,uint32(b)+16)=cA
cB= *_i64(a,uint32(q))
*_i64(a,uint32(b)+8)=cB
bm= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=0
bn=int32(*_u8(a,uint32(b)+48))
bo=Fn24384(m,l0,bn)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(b)+40)=bo
bq= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bm
*_i32(a,uint32(b)+36)=bq
br= *_i32(a,uint32(b)+88)
if uint32(br)<=1{goto L
}
M:cC= *_i64(a,uint32(b)+96)
Fn24764(m,l1,10,cC,q)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt=int32(*_u8(a,uint32(b)+113))
ag=bt
N: *_i32(a,uint32(b))=2
ah=ag
goto r
t: *_i32(a,uint32(c)+88)=1
be=int32(*_u8(a,uint32(l1)+1075))
if be&64==0{goto l
}
ae= *_i32(a,uint32(l1)+2064)
if ae!=0{goto O
}
P:bg= *_i32(a,uint32(l0))
bh= *_i32(a,uint32(bg)+8)
if bh<=0{goto l
}
*_i32(a,uint32(d)+100)=ab
*_i32(a,uint32(d)+96)=ac
Fn24491(m,l1,l0,8616280,d+96)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
l:if ad==0{goto k
}
bj=int32(*_u8(a,uint32(l1)+2105))
bk=bj&253
*_u8(a,uint32(l1)+2105)=uint8(bk)
goto k
u:ab=Z
ac=aa
ad=0
goto t
m: *_i32(a,uint32(c)+44)= -1
*_i64(a,uint32(c)+36)=0
*_i32(a,uint32(c)+52)=32
bb=5
*_u8(a,uint32(c)+48)=uint8(bb)
Y=9399037
*_i32(a,uint32(c)+32)=Y
bc=int32(*_u8(a,uint32(c)+56))
bd=bc&254
*_u8(a,uint32(c)+56)=uint8(bd)
Z=z
aa=Y
goto u
F:a9=int32(*_u8(a,uint32(l0)+17))
X=1
ba=a9|X
*_u8(a,uint32(l0)+17)=uint8(ba)
*_u8(a,uint32(l2))=uint8(X)
g=s
goto d
G:a5= *_i32(a,uint32(b)+24)
a6=int32(*_u8(a,uint32(l0)+17))
a7=a6&254
*_u8(a,uint32(l0)+17)=uint8(a7)
a8=0
*_u8(a,uint32(l2))=uint8(a8)
g=a5
goto d
q:if l1==0{goto g
}
ay=int32(*_u8(a,uint32(l1)+1075))
if ay&64==0{goto g
}
I= *_i32(a,uint32(l1)+2064)
if I!=0{goto Q
}
R:aA= *_i32(a,uint32(l0))
aB= *_i32(a,uint32(aA)+8)
if aB<=0{goto g
}
Fn24491(m,l1,l0,8500110,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
g:c= *_i32(a,uint32(l0)+8)
J=int32(*_u8(a,uint32(l1)+2107))
aD=int32(*_u8(a,uint32(l1)+2106))
if J&aD==0{goto v
}
u=8741983
switch J-1{case 0:y=u
goto n
case 1:x=u
goto o
default:case 3:goto S
}
v:v=int32(*_u8(a,uint32(l1)+2105))
if v&4==0{goto w
}
k= *_i32(a,uint32(l0)+8)
aI=int32(*_u8(a,uint32(k)+113))
if aI&2!=0{goto T
}
N=4
*_i32(a,uint32(k)+28)=N
aK=int32(*_u8(a,uint32(k)+113))
aL=aK|2
*_u8(a,uint32(k)+113)=uint8(aL)
O=N
U:if O!=0{goto w
}
z=8564401
goto m
E: *_i32(a,uint32(b))=1
goto q
Q:az= *_i32(a,uint32(I)+4)
if az<=0{goto g
}
goto R
a:return 0
V:aW= *_i32(a,uint32(l1)+1072)
T=aW&1073741824
o= *_i32(a,uint32(c)+28)
if o!=0{goto W
}
p=2
if T==0{f=p
goto c
}
W= *_i32(a,uint32(l1)+2064)
if W!=0{goto X
}
Y:a2= *_i32(a,uint32(l0))
a3= *_i32(a,uint32(a2)+8)
if a3<=0{f=p
goto c
}
Fn24491(m,l1,l0,8742413,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
f=p
c: *_i32(a,uint32(b))=4
*_i32(a,uint32(b)+24)=f
i=f
goto H
n: *_i32(a,uint32(c)+52)=8
*_i32(a,uint32(c)+44)= -1
*_i64(a,uint32(c)+36)=0
S=9418164
*_i32(a,uint32(c)+32)=S
aT=int32(*_u8(a,uint32(c)+112))
*_u8(a,uint32(c)+48)=uint8(aT)
aU=int32(*_u8(a,uint32(c)+56))
aV=aU&254
*_u8(a,uint32(c)+56)=uint8(aV)
ab=y
ac=S
ad=1
goto t
Z:if w&1==0{goto V
}
y=8564384
goto n
o: *_i32(a,uint32(c)+52)=16
*_i32(a,uint32(c)+44)= -1
*_i64(a,uint32(c)+36)=0
R=9404147
*_i32(a,uint32(c)+32)=R
aQ=int32(*_u8(a,uint32(c)+112))
*_u8(a,uint32(c)+48)=uint8(aQ)
aR=int32(*_u8(a,uint32(c)+56))
aS=aR&254
*_u8(a,uint32(c)+56)=uint8(aS)
Z=x
aa=R
goto u
S:aE=int32(*_u8(a,uint32(c)+113))
if aE&2!=0{goto aa
}
K=4
*_i32(a,uint32(c)+28)=K
aG=int32(*_u8(a,uint32(c)+113))
aH=aG|2
*_u8(a,uint32(c)+113)=uint8(aH)
L=K
ab:if L!=0{goto v
}
z=u
goto m
aa:aF= *_i32(a,uint32(c)+28)
L=aF
goto ab
w:if v&2!=0{goto ac
}
if v&1!=0{goto ad
}
w=int32(*_u8(a,uint32(l1)+2106))
if w&4==0{goto x
}
l= *_i32(a,uint32(l0)+8)
aM=int32(*_u8(a,uint32(l)+113))
if aM&2!=0{goto ae
}
P=4
*_i32(a,uint32(l)+28)=P
aO=int32(*_u8(a,uint32(l)+113))
aP=aO|2
*_u8(a,uint32(l)+113)=uint8(aP)
Q=P
af:if Q!=0{goto x
}
z=8564384
goto m
T:aJ= *_i32(a,uint32(k)+28)
O=aJ
goto U
ac:x=8564401
goto o
ad:y=8564401
goto n
x:if w&2==0{goto Z
}
x=8564384
goto o
ae:aN= *_i32(a,uint32(l)+28)
Q=aN
goto af
W:if T==0{f=o
goto c
}
U= *_i32(a,uint32(l1)+2064)
if U!=0{goto ag
}
ah:aY= *_i32(a,uint32(l0))
aZ= *_i32(a,uint32(aY)+8)
if aZ<=0{f=o
goto c
}
Fn24491(m,l1,l0,9401743,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
V= *_i32(a,uint32(c)+28)
if V==0{goto k
}
f=V
goto c
ag:aX= *_i32(a,uint32(U)+4)
if aX<=0{f=o
goto c
}
goto ah
X:a1= *_i32(a,uint32(W)+4)
if a1<=0{f=p
goto c
}
goto Y
O:bf= *_i32(a,uint32(ae)+4)
if bf<=0{goto l
}
goto P
L:af=int32(*_u8(a,uint32(b)+113))
if af&4!=0{ag=af
goto N
}
goto M
J:Fn24387(m,l0,l1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto K
f:B=l1+1096
Fn25425(m,B)
a=m.M
e= *_i32(a,uint32(l0)+8)
bC= *_i32(a,uint32(e)+88)
if uint32(bC)<2{goto h
}
bD= *_i32(a,uint32(e)+64)
if bD!=0{goto h
}
bE= *_i32(a,uint32(e)+40)
if bE!=0{goto ai
}
ak=e+8
cD= *_i64(a,uint32(B))
cE= *_i64(a,uint32(ak))
E=cD-cE
if 9223372036854774<E{goto aj
}
if E< -9223372036854774{goto ak
}
bM= *_i32(a,uint32(B)+8)
bN= *_i32(a,uint32(ak)+8)
bO=base.I32_div_s(bM-bN,int32(1000))
r=base.I64_extend_i32_s(bO)+E*1000
y:ar= *_i64(a,uint32(e)+104)
if ar<=r{goto al
}
cF= *_i64(a,uint32(e)+96)
if r<cF{goto h
}
C= *_i32(a,uint32(e)+36)
if C==0{goto z
}
bW= *_i32(a,uint32(e)+44)
if 0<=bW{goto z
}
bX= *_i32(a,uint32(C))
bY= *_i32(a,uint32(bX)+52)
bZ=m.T0[bY].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,C,l1,2,e+44,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
z:b1= *_i32(a,uint32(e)+44)
if 0<=b1{goto h
}
if l1==0{goto b
}
b2=int32(*_u8(a,uint32(l1)+1075))
if b2&64==0{goto b
}
am= *_i32(a,uint32(l1)+2064)
if am!=0{goto am
}
an:b4= *_i32(a,uint32(l0))
b5= *_i32(a,uint32(b4)+8)
if b5<=0{goto b
}
b6= *_i32(a,uint32(e)+32)
cG= *_i64(a,uint32(e)+96)
b7= *_i32(a,uint32(e)+60)
*_i32(a,uint32(d+32))=b7
*_i64(a,uint32(d)+24)=cG
*_i32(a,uint32(d)+16)=b6
Fn24491(m,l1,l0,8616668,d+16)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b:b9= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=0
ca=int32(*_u8(a,uint32(b)+76))
cb=Fn24384(m,l0,ca)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(b)+68)=cb
cd= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=b9
*_i32(a,uint32(b)+64)=cd
h:D= *_i32(a,uint32(b)+64)
if D==0{goto i
}
ce= *_i32(a,uint32(b)+68)
if ce!=0{goto i
}
cf= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=D
an=Fn24311(m,D,l1,l2)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(b)+68)=an
ch= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=cf
*_i32(a,uint32(b)+64)=ch
if an!=0{goto i
}
ci=int32(*_u8(a,uint32(l2)))
if ci!=1{goto i
}
cj=Fn24388(m,l0,l1,b+60)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
g=cj
goto d
ai:if l1==0{goto b
}
bF=int32(*_u8(a,uint32(l1)+1075))
if bF&64==0{goto b
}
aj= *_i32(a,uint32(l1)+2064)
if aj!=0{goto ao
}
ap:bH= *_i32(a,uint32(l0))
bI= *_i32(a,uint32(bH)+8)
if bI<=0{goto b
}
bJ= *_i32(a,uint32(e)+32)
bK= *_i32(a,uint32(e)+60)
*_i32(a,uint32(d)+84)=bK
*_i32(a,uint32(d)+80)=bJ
Fn24491(m,l1,l0,8616759,d+80)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto b
ao:bG= *_i32(a,uint32(aj)+4)
if bG<=0{goto b
}
goto ap
aj:r=9223372036854775807
goto y
ak:r=int64(-9223372036854775807-1)
goto y
al:if l1==0{goto b
}
bP=int32(*_u8(a,uint32(l1)+1075))
if bP&64==0{goto b
}
al= *_i32(a,uint32(l1)+2064)
if al!=0{goto aq
}
ar:bR= *_i32(a,uint32(l0))
bS= *_i32(a,uint32(bR)+8)
if bS<=0{goto b
}
bT= *_i32(a,uint32(e)+32)
bU= *_i32(a,uint32(e)+60)
*_i32(a,uint32(d- -64))=bU
*_i64(a,uint32(d)+56)=ar
*_i32(a,uint32(d)+48)=bT
Fn24491(m,l1,l0,8616719,d+48)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto b
aq:bQ= *_i32(a,uint32(al)+4)
if bQ<=0{goto b
}
goto ar
am:b3= *_i32(a,uint32(am)+4)
if b3<=0{goto b
}
goto an
i:n= *_i32(a,uint32(b)+40)
if n==0{goto p
}
cl= *_i32(a,uint32(b)+68)
if cl==0{goto as
}
at:if l1==0{h=n
goto j
}
co=int32(*_u8(a,uint32(l1)+1075))
if co&64==0{h=n
goto j
}
ao= *_i32(a,uint32(l1)+2064)
if ao!=0{goto au
}
av:cq= *_i32(a,uint32(l0))
cr= *_i32(a,uint32(cq)+8)
if cr<=0{h=n
goto j
}
Fn24491(m,l1,l0,9058770,0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct= *_i32(a,uint32(b)+40)
h=ct
j: *_i32(a,uint32(b))=4
*_i32(a,uint32(b)+24)=h
g=h
goto d
p:ap=0
*_u8(a,uint32(l2))=uint8(ap)
g=ap
goto d
as:cm=int32(*_u8(a,uint32(b)+113))
if cm&4==0{goto p
}
cn= *_i32(a,uint32(b)+88)
if 1<uint32(cn){goto p
}
goto at
au:cp= *_i32(a,uint32(ao)+4)
if cp<=0{h=n
goto j
}
goto av
I:cv= *_i32(a,uint32(aq)+4)
if cv<=0{j=i
goto e
}
goto s
goto s
}
func Fn24843(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aK,aL,aM,b,aN,c,aO,e,aP,H,I,aQ,aR,J,aS,aT int32
var K,aU,aV,aW,aX,d,j,aY,h,q,aZ,w,a0,a1,a2,a3 int32
var L,a4,N,a5,a6,a7,O,a8,a9,ba,bb,bc,bd,be,k,bf int32
var bg,P,bh,bi,bj,Q,bk,x,bl,bm,R,bn,bo,bp,bq,S int32
var br,bs,y,bt,bu,bv,T,bw,bx,by,i,bz,U,bA,t,bB int32
var bC,bD,bE,bF,bG,bH,bI,l,bJ,z,bK,bL,bM,bN,bO,V int32
var bP,bQ,bR,bS,A,W,X,o,r,B,bT,Y,Z,aa,ab,bU int32
var bV,bW,bX,bY,ac,C,u,bZ,b0,b1,b2,ad,b3,b4,b5,b6 int32
var b7,b8,b9,ae,ca,cb,cc,af,cd,ce,cf,D,ag,ah,p,s int32
var E,cg,ai,aj,ak,al,ch,ci,cj,ck,am,F,v,cl,cm,cn int32
var co,cp,cq,an,ao,ap,cr,cs,aq,ar,as,ct,cu,at,f,cv int32
var cw,au,cx,cy,cz,cA,cB,cC,av,cD,cE,cF,cG,cH,cI,cJ int32
var cK,aw,cL,ax,ay,cM,cN,az,aA,cO,cP,cQ,G,cR,aB,aC int32
var cS,cT,cU,cV,aD,cW,cX,cY,cZ,c0,c1,c2,c3,aE,c4,c5 int32
var c6,c7,c8,c9,da,aF,db,dc,aG,dd,de,df,dg,dh,di,dj int32
var dk,dl,dm,dn,aH,do,dp,dq,aI,dr,ds,dt,aJ,du,dv,dw int32
var g int32
var dx,n int64
_=cj
aK=m.G0
aL=m.G4
if aK-aL<65536{goto v
}
aM=m.G0
b=aM-128
m.G0=b
aN= *_i32(a,uint32(l0)+16)
c=Fn25192(m,aN,8746198)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
e=Fn24524(m,l0,8398581)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
H=0
*_u8(a,uint32(l1))=uint8(H)
I=2
if c==H{g=I
goto c
}
if e==0{g=I
goto c
}
aQ=int32(*_u8(a,uint32(c)+155))
aR=aQ&223
*_u8(a,uint32(c)+155)=uint8(aR)
J=Fn25021(m,b+120,l0,24602676,4)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if J!=0{g=J
goto c
}
aT= *_i32(a,uint32(b)+120)
K=Fn25024(m,l0,aT)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if K!=0{goto w
}
aX=int32(*_u8(a,uint32(l0)+2164))
if aX&128!=0{goto x
}
au=Fn24844(m,l0,c,e)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if au!=0{g=au
goto c
}
y: *_i64(a,uint32(l0)+120)= -1
n=0
*_i64(a,uint32(l0)+1128)=n
*_i64(a,uint32(l0)+1240)=n
*_i64(a,uint32(l0)+1136)=n
*_i64(a,uint32(l0)+1232)=n
*_i32(a,uint32(l0)+1560)=0
*_i64(a,uint32(l0)+1584)=n
*_i64(a,uint32(l0)+1336)=n
*_i64(a,uint32(l0)+1592)=n
cy=int32(*_u8(a,uint32(l0)+1564))
cz=cy&249
*_u8(a,uint32(l0)+1564)=uint8(cz)
cA=int32(*_u8(a,uint32(c)+155))
cB=cA|4
*_u8(a,uint32(c)+155)=uint8(cB)
cC=int32(*_u8(a,uint32(l0)+1075))
if cC&64==0{goto i
}
av= *_i32(a,uint32(l0)+2064)
if av!=0{goto z
}
cF= *(*int32)(unsafe.Add(a,_consts[118]))
if cF<=0{goto i
}
A:cG=int32(*_u8(a,uint32(c)+152))
cH= *_i32(a,uint32(cG<<2)+uint32(_consts[119]))
*_i32(a,uint32(b)+64)=cH
Fn24498(m,l0,8534157,b- -64)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
i:cJ=int32(*_u8(a,uint32(l0)+279))
if cJ&1!=0{goto B
}
C:cK=0
*_u8(a,uint32(l1))=uint8(cK)
aw=Fn24846(m,l0,c,e,1,12)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if aw!=0{aI=aw
goto o
}
ax=0
ay=Fn24830(m,l0,c,ax,ax)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN=int32(*_u8(a,uint32(c)+152))
*_u8(a,uint32(l1))=uint8(base.B2i32(cN==0))
az= *_i32(a,uint32(l0)+16)
aA= *_i32(a,uint32(az+4)+192)
if aA!=0{goto D
}
cP= *_i32(a,uint32(az)+36)
cQ=int32(*_u8(a,uint32(cP)+24))
G=int32(uint32(cQ&16)>>4)
E:cR= *_i32(a,uint32(l0)+1072)
aB=cR&1073741824
if G!=0{goto F
}
if aB==0{goto d
}
aD= *_i32(a,uint32(l0)+2064)
if aD!=0{goto G
}
cY= *(*int32)(unsafe.Add(a,_consts[118]))
if cY<=0{goto d
}
H:cZ=int32(*_u8(a,uint32(c)+152))
c0= *_i32(a,uint32(cZ<<2)+uint32(_consts[119]))
*_i32(a,uint32(b)+48)=c0
Fn24498(m,l0,8519595,b+48)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
d:c2=int32(*_u8(a,uint32(l1)))
if c2!=1{goto f
}
c3=int32(*_u8(a,uint32(l0)+1075))
if c3&64==0{goto f
}
aE= *_i32(a,uint32(l0)+2064)
if aE!=0{goto I
}
c6= *(*int32)(unsafe.Add(a,_consts[118]))
if c6<=0{goto f
}
J:c7=int32(*_u8(a,uint32(c)+152))
c8= *_i32(a,uint32(c7<<2)+uint32(_consts[119]))
*_i32(a,uint32(b)+16)=c8
Fn24498(m,l0,9418336,b+16)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
f:if ay!=0{aI=ay
goto o
}
da=int32(*_u8(a,uint32(l1)))
if da!=1{g=0
goto c
}
if G!=0{goto K
}
dm= *_i32(a,uint32(e)+8)
if dm==0{goto L
}
M:Fn25138(m,l0)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
p:dp=int32(*_u8(a,uint32(c)+155))
dq=dp|4
*_u8(a,uint32(c)+155)=uint8(dq)
g=0
c:m.G0=b+128
return g
v:base.Wasm_trap_unreachable()
for{}
a:return 0
w:aV= *_i32(a,uint32(b)+120)
Fn25022(m,l0,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
g=K
goto c
x:d= *_i32(a,uint32(l0)+2168)
j=d+8
g:aY=int32(*_u8(a,uint32(d)+32))
switch aY{case 0,6,7:goto N
case 1:goto O
case 2:goto P
case 3:goto Q
case 4:goto R
case 5:goto S
default:goto g
}
b:cv= *_i32(a,uint32(l0)+2168)
cw=int32(*_u8(a,uint32(cv)+32))
switch cw-5{case 0,2:g=0
goto c
default:}
if f==0{goto y
}
g=f
goto c
N:as= *_i32(a,uint32(d)+28)
if as==0{goto T
}
ct= *_i32(a,uint32(d)+24)
m.T0[as].(func(*base.Module,int32))(m,ct)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
at=0
*_i32(a,uint32(d)+24)=at
f=at
goto b
R:ap= *_i32(a,uint32(d)+24)
if ap==0{goto U
}
cs= *_i32(a,uint32(ap))
aq= *_i32(a,uint32(cs)+12)
if aq!=0{goto V
}
ar=7
W: *_u8(a,uint32(d)+32)=uint8(ar)
f=aq
goto b
q: *_u8(a,uint32(d)+32)=uint8(ao)
goto g
S:cf= *_i32(a,uint32(l0)+936)
if cf!=0{goto X
}
Y:co= *_i32(a,uint32(j))
Fn24677(m,co)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *_i32(a,uint32(j)+12)
if cq!=0{goto Z
}
an=4
aa:ao=an
goto q
Q:bH= *_i32(a,uint32(d))
bI= *_i32(a,uint32(j))
l= *_i32(a,uint32(bI)+4)
bJ= *_i32(a,uint32(l))
*_i32(a,uint32(b)+116)=bJ
*_i32(a,uint32(b)+112)=bH
z=Fn24729(m,8606821,b+112)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if z==0{goto ab
}
bL= *_i32(a,uint32(e)+4)
bM= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[bM].(func(*base.Module,int32))(m,bL)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*_i32(a,uint32(e)+4)=z
*_i32(a,uint32(e))=z
bO=int32(*_u8(a,uint32(l0)+1075))
if bO&64==0{goto r
}
V= *_i32(a,uint32(l0)+2064)
if V!=0{goto ac
}
ad:bQ= *_i32(a,uint32(l))
*_i32(a,uint32(b)+96)=bQ
Fn24489(m,l0,9591195,b+96)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
r:bS= *_i32(a,uint32(l0)+932)
if bS==0{goto ae
}
A=b+120
W=0
X=16384
*_u16(a,uint32(A)+4)=uint16(W)
if l0==0{goto j
}
o= *_i32(a,uint32(l0)+20)
if o==0{goto j
}
r=int32(*_u16(a,uint32(o)+84))
if r==0{goto af
}
B=r<<1
ag:bT=int32(*_u16(a,uint32(B+(o+84))))
if X==bT{goto j
}
Y=B-2
if Y!=0{B=Y
goto ag
}
if 14<uint32(r){goto j
}
Z=r
ah:aa=1
*_u16(a,uint32(o+Z<<(uint(aa)%32))+86)=uint16(X)
*_i32(a,uint32(A))=o
ab=r+aa
*_u16(a,uint32(o)+84)=uint16(ab)
*_u16(a,uint32(A)+4)=uint16(ab)
j:bU= *_i32(a,uint32(l0)+948)
bV= *_i32(a,uint32(j)+12)
bW= *_i32(a,uint32(l0)+932)
bX=m.T0[bW].(func(*base.Module,int32,int32,int32)int32)(m,l,bU,bV)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
ac=b+120
C=int32(*_u16(a,uint32(ac)+4))
if C==0{goto k
}
u= *_i32(a,uint32(ac))
if u==0{goto k
}
bZ= *_i32(a,uint32(u))
if bZ!=764702{goto k
}
b0=int32(*_u16(a,uint32(u)+84))
if uint32(b0)<uint32(C){goto k
}
b1=C-1
*_u16(a,uint32(u)+84)=uint16(b1)
k:switch bX-1{case 0:goto ai
case 1:goto aj
default:}
ae:b7= *_i32(a,uint32(l)+4)
if b7!=0{goto ak
}
b9=int32(*_u8(a,uint32(l)+64))
if b9&64!=0{goto al
}
am:ae=Fn24844(m,l0,c,e)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if ae!=0{f=ae
goto b
}
cb= *_i32(a,uint32(j))
Fn24677(m,cb)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
af=0
cd= *_i32(a,uint32(j)+12)
if cd!=0{f=af
goto b
}
ce=4
*_u8(a,uint32(d)+32)=uint8(ce)
f=af
goto b
P:bA=3
*_u8(a,uint32(d)+32)=uint8(bA)
t= *_i32(a,uint32(d)+24)
bB= *_i32(a,uint32(t)+4)
*_i32(a,uint32(l0)+336)=bB
bC= *_i32(a,uint32(t)+8)
*_i32(a,uint32(l0)+292)=bC
*_i64(a,uint32(t)+4)=0
bD= *_i32(a,uint32(t))
bE= *_i32(a,uint32(bD)+12)
if bE!=0{ao=4
goto q
}
bF= *_i32(a,uint32(j)+12)
if bF!=0{goto g
}
bG=4
*_u8(a,uint32(d)+32)=uint8(bG)
f=78
goto b
O:h= *_i32(a,uint32(l0)+2168)
q= *_i32(a,uint32(e))
aZ=Fn37997(m,q)
a=m.M
w=Fn37984(m,q,47,aZ+1)
a=m.M
if w!=0{goto an
}
a6=int32(*_u8(a,uint32(q)))
if a6!=0{goto ao
}
ba=4
*_u8(a,uint32(h)+32)=uint8(ba)
bb=Fn24844(m,l0,c,e)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
i=bb
e:bz=int32(*_u8(a,uint32(d)+32))
if bz==4{f=i
goto b
}
if i!=0{goto ap
}
U=2
aq: *_u8(a,uint32(d)+32)=uint8(U)
f=i
goto b
s:be= *(*int32)(unsafe.Add(a,_consts[121]))
k=m.T0[be].(func(*base.Module,int32,int32)int32)(m,1,12)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if k==0{goto ar
}
bg= *(*int32)(unsafe.Add(a,_consts[121]))
P=m.T0[bg].(func(*base.Module,int32,int32)int32)(m,1,52)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(k))=P
if P==0{y=27
goto n
}
*_i32(a,uint32(h)+28)=16306
*_i32(a,uint32(h)+24)=k
bi=int32(*_u8(a,uint32(l0)+1061))
if bi==2{goto as
}
at:Q=Fn24844(m,l0,c,e)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if Q!=0{y=Q
goto n
}
x=0
bl= *_i32(a,uint32(e))
bm= *(*int32)(unsafe.Add(a,_consts[122]))
R=m.T0[bm].(func(*base.Module,int32)int32)(m,bl)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(h))=R
if R==0{y=27
goto n
}
bo= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(k)+4)=bo
bp= *_i32(a,uint32(l0)+292)
*_i32(a,uint32(k)+8)=bp
*_i32(a,uint32(l0)+336)=16307
*_i32(a,uint32(l0)+292)=l0
bq=int32(*_u8(a,uint32(l0)+1075))
if bq&64==0{i=x
goto e
}
S= *_i32(a,uint32(l0)+2064)
if S!=0{goto au
}
av:Fn24489(m,l0,9034172,0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
i=x
goto e
aw:bd=0
*_u8(a,uint32(L))=uint8(bd)
goto s
an:a0=int32(*_u8(a,uint32(w)+1))
if a0==0{goto ax
}
L=w+1
a4= *(*int32)(unsafe.Add(a,_consts[122]))
N=m.T0[a4].(func(*base.Module,int32)int32)(m,L)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(h)+4)=N
if N!=0{goto aw
}
i=27
goto e
ax:a1=4
*_u8(a,uint32(h)+32)=uint8(a1)
a2=Fn24844(m,l0,c,e)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
i=a2
goto e
ao:a7= *(*int32)(unsafe.Add(a,_consts[122]))
O=m.T0[a7].(func(*base.Module,int32)int32)(m,q)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(h)+4)=O
if O!=0{a9=0
*_u8(a,uint32(q))=uint8(a9)
goto s
}
i=27
goto e
t:bw= *_i32(a,uint32(h)+4)
bx= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[bx].(func(*base.Module,int32))(m,bw)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(h)+4)=0
*_i64(a,uint32(h)+24)=0
i=T
goto e
ar:T=27
goto t
n:Fn24736(m,k)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[bu].(func(*base.Module,int32))(m,k)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
T=y
goto t
as:bj=1
*_u8(a,uint32(l0)+1061)=uint8(bj)
goto at
au:br= *_i32(a,uint32(S)+4)
if br<=0{i=x
goto e
}
goto av
ap:U=6
goto aq
ab:f=27
goto b
ac:bP= *_i32(a,uint32(V)+4)
if bP<=0{goto r
}
goto ad
af:Z=W
goto ah
aj:b2=int32(*_u8(a,uint32(l0)+1075))
if b2&64==0{goto u
}
ad= *_i32(a,uint32(l0)+2064)
if ad!=0{goto ay
}
az:b4= *_i32(a,uint32(l))
*_i32(a,uint32(b)+80)=b4
Fn24489(m,l0,8661510,b+80)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
u:b6=5
*_u8(a,uint32(d)+32)=uint8(b6)
goto g
ai:f=88
goto b
ay:b3= *_i32(a,uint32(ad)+4)
if b3<=0{goto u
}
goto az
ak:b8=5
*_u8(a,uint32(d)+32)=uint8(b8)
goto g
al:dx= *_i64(a,uint32(l)+32)
*_i64(a,uint32(c)+128)=dx
goto am
X:D=b+120
ag=0
ah=16385
*_u16(a,uint32(D)+4)=uint16(ag)
if l0==0{goto l
}
p= *_i32(a,uint32(l0)+20)
if p==0{goto l
}
s=int32(*_u16(a,uint32(p)+84))
if s==0{goto aA
}
E=s<<1
aB:cg=int32(*_u16(a,uint32(E+(p+84))))
if ah==cg{goto l
}
ai=E-2
if ai!=0{E=ai
goto aB
}
if 14<uint32(s){goto l
}
aj=s
aC:ak=1
*_u16(a,uint32(p+aj<<(uint(ak)%32))+86)=uint16(ah)
*_i32(a,uint32(D))=p
al=s+ak
*_u16(a,uint32(p)+84)=uint16(al)
*_u16(a,uint32(D)+4)=uint16(al)
l:ch= *_i32(a,uint32(l0)+948)
ci= *_i32(a,uint32(l0)+936)
cj=m.T0[ci].(func(*base.Module,int32)int32)(m,ch)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
am=b+120
F=int32(*_u16(a,uint32(am)+4))
if F==0{goto m
}
v= *_i32(a,uint32(am))
if v==0{goto m
}
cl= *_i32(a,uint32(v))
if cl!=764702{goto m
}
cm=int32(*_u16(a,uint32(v)+84))
if uint32(cm)<uint32(F){goto m
}
cn=F-1
*_u16(a,uint32(v)+84)=uint16(cn)
m:goto Y
aA:aj=ag
goto aC
Z:an=3
goto aa
U:cr=7
*_u8(a,uint32(d)+32)=uint8(cr)
f=0
goto b
V:ar=6
goto W
T:f=0
goto b
z:cD= *_i32(a,uint32(av)+4)
if cD<=0{goto i
}
cE= *(*int32)(unsafe.Add(a,_consts[118]))
if 0<cE{goto A
}
goto i
B: *_i32(a,uint32(e)+8)=1
goto C
o:dr= *_i32(a,uint32(c)+108)
ds= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[ds].(func(*base.Module,int32))(m,dr)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
aJ=0
*_u16(a,uint32(c)+148)=uint16(aJ)
*_i32(a,uint32(c)+108)=aJ
du= *_i32(a,uint32(c)+104)
dv= *(*int32)(unsafe.Add(a,_consts[120]))
m.T0[dv].(func(*base.Module,int32))(m,du)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
*_i64(a,uint32(c)+100)=0
g=aI
goto c
D:cO=int32(*_u8(a,uint32(aA)+17))
G=cO&1
goto E
F:if aB==0{goto d
}
aC= *_i32(a,uint32(l0)+2064)
if aC!=0{goto aD
}
aE:cT=int32(*_u8(a,uint32(c)+152))
cU= *_i32(a,uint32(cT<<2)+uint32(_consts[119]))
*_i32(a,uint32(b)+32)=cU
Fn24489(m,l0,9070942,b+32)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
goto d
aD:cS= *_i32(a,uint32(aC)+4)
if cS<=0{goto d
}
goto aE
G:cW= *_i32(a,uint32(aD)+4)
if cW<=0{goto d
}
cX= *(*int32)(unsafe.Add(a,_consts[118]))
if 0<cX{goto H
}
goto d
I:c4= *_i32(a,uint32(aE)+4)
if c4<=0{goto f
}
c5= *(*int32)(unsafe.Add(a,_consts[118]))
if 0<c5{goto J
}
goto f
L:aH= *_i32(a,uint32(l0)+16)
do= *_i32(a,uint32(aH)+440)
*_i32(a,uint32(aH)+440)=do|64
goto p
K:aF=Fn24847(m,l0,b+120)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if aF!=0{goto aF
}
dl= *_i32(a,uint32(e)+8)
if dl!=0{goto M
}
goto p
aF:dc=int32(*_u8(a,uint32(l0)+1075))
if dc&64==0{goto h
}
aG= *_i32(a,uint32(l0)+2064)
if aG!=0{goto aG
}
df= *(*int32)(unsafe.Add(a,_consts[118]))
if df<=0{goto h
}
aH:dg=int32(*_u8(a,uint32(c)+152))
dh= *_i32(a,uint32(dg<<2)+uint32(_consts[119]))
*_i32(a,uint32(b))=dh
Fn24498(m,l0,8724179,b)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
h:dj= *_i32(a,uint32(l0)+16)
Fn24300(m,l0,dj,1)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
g=aF
goto c
aG:dd= *_i32(a,uint32(aG)+4)
if dd<=0{goto h
}
de= *(*int32)(unsafe.Add(a,_consts[118]))
if 0<de{goto aH
}
goto h
goto h
}
func Fn25549(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bT,d,bU,bV,bW,v,az,w,I,aA,J,bX,bY,bZ,K,x int32
var b0,aB,aC,aD,aE,aF,aG,aH,b1,b2,y,z,L,aI,N,b3 int32
var b4,b5,O,A,b6,aJ,aK,aL,aM,aN,aO,aP,b7,aQ,aR,P int32
var aS,e,b,h,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj int32
var ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz int32
var aT,cA,cB,cC,cD,cE,cF,cG,aU,cH,cI,cJ,cK,cL,cM,cN int32
var cO,aV,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1,c2 int32
var aW,c3,c4,c5,c6,c7,c8,aX,aY,c9,da,db,aZ,a0,dc,dd int32
var c,a1,a2,a3,Q,B,de,C,df,dg,dh,R,S,a4,a5,T int32
var a6,a7,di,a8,a9,ba,dj,r,bb,dk,l,dl,dm,dn,n,f int32
var bc,j,k,do,dp,bd,dq,dr,U,V,W,be,bf,bg,X,bh int32
var Y,Z,bi,aa,ds,dt,du,ab,ac,ad,bj,bk,bl,ae,bm,af int32
var o,bn,ag,dv,dw,dx,dy,s,ah,dz,ai,dA,dB,dC,aj,ak int32
var al,bo,bp,bq,am,br,an,bs,ao,bt,D,ap,bu,aq,dD,ar int32
var E,dE,bv,bw,dF,dG,dH,dI,bx,by,bz,dJ,dK,g,bA,bB int32
var dL,dM,dN,dO,dP,F,bC,bD,dQ,dR,dS,bE,dT,dU,dV,dW int32
var dX,dY,dZ,d0,d1,d2,bF,d3,d4,d5,bG,d6,d7,d8,d9,ea int32
var eb,ec,bH,ed,p,bI,t,as,u,bJ,at,au,bK,av,bL,ee int32
var ef,bM,aw,G,ax,eg,bN,bO,bP,bQ,bR,eh,ei,ej,ek,el int32
var ay,em,q,bS,i,en,H int32
var eo,ep,eq,er,es,et,eu,ev,ew,ex,ey,ez,eA,eB,eC,eD int64
var eE,eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO,eP,eQ,eR,eS,eT int64
var eU,eV,eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5,e6,e7,e8,e9 int64
var fa,fb,fc,fd,fe,ff,fg,fh,fi,fj,fk,fl,fm,fn,fo,fp int64
var fq,fr,fs,ft,fu,fv int64
bT=m.G0
d=bT-16
m.G0=d
bU=int32(*_u8(a,uint32(l0)+32))
if bU!=0{goto x
}
bV=int32(*_u8(a,uint32(l0)+556))
if bV!=0{goto y
}
z:if l3==0{goto A
}
aQ=l0+36
aR=d|1
P=0
B:aS= *_i32(a,uint32(l0)+16)
e=l2+P*20
b= *_i32(a,uint32(e))
h= *_i32(a,uint32(e)+8)
switch h-2{case 0:goto C
case 1:goto D
case 2:goto E
case 3:goto F
case 4:goto G
case 5:goto H
case 6:goto I
case 7:goto J
case 8:goto K
case 9:goto L
case 10:goto M
case 11:goto N
case 12:goto O
case 13:goto P
case 14:goto Q
case 15:goto R
case 16:goto S
case 17:goto T
default:case 23:goto U
case 25:goto V
}
a:c= -1
b:a1=base.B2i32(c!= -1)
if a1==0{goto W
}
if uint32(c)<=60{goto X
}
r=0
Y:bb=2
switch c-22{case 0:n=r
f=bb
goto g
default:l=r
case 9:goto Z
}
h:dl=int32(*_u8(a,uint32(e)+16))
if dl&1!=0{goto aa
}
switch c-3{case 0,17,24,30,36,37,42,51:n=l
f=1
goto g
default:}
dm= *_i32(a,uint32(e)+12)
dn= *_i32(a,uint32(l0)+24)
n=l
f=base.B2i32(uint32(int32(uint32(dn*3)>>2))<uint32(h+dm+32))
g:bc= *_i32(a,uint32(aQ+n&127<<2))
if bc!=0{goto ab
}
if uint32(c)<=60{goto k
}
g= -1
i:if f!=0{goto l
}
if g!= -1{goto ac
}
bD=Fn25575(m,d,b,h,aS)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto c
}
if bD!=0{i=bD
goto d
}
ad:dR= *_i32(a,uint32(e)+4)
dS= *_i32(a,uint32(e)+12)
bE=Fn25575(m,d+4,dR,dS,aS)
a=m.M
dT=m.ExcPending
if dT!=0{goto c
}
if bE!=0{goto ae
}
dW=0
*_u8(a,uint32(d)+12)=uint8(dW)
*_i32(a,uint32(d)+8)=c
dX=Fn25551(m,l0,d,aQ,n)
a=m.M
dY=m.ExcPending
if dY!=0{goto c
}
dZ= *_i32(a,uint32(d)+4)
Fn25577(m,dZ)
a=m.M
d0=m.ExcPending
if d0!=0{goto c
}
d1= *_i32(a,uint32(d))
Fn25577(m,d1)
a=m.M
d2=m.ExcPending
if d2!=0{goto c
}
if dX==0{goto l
}
i= -523
d:en=1
*_u8(a,uint32(l0)+32)=uint8(en)
H=i
j:m.G0=d+16
return H
x:H= -523
goto j
y:bW=0
*_u8(a,uint32(l0)+556)=uint8(bW)
v= *_i32(a,uint32(l0)+552)
*_i32(a,uint32(l0)+552)= -1
az= *_i32(a,uint32(l0)+24)
if uint32(v)<uint32(az){goto af
}
y=az
ag:if 31<=uint32(y){goto ah
}
b3=y|32
*_u8(a,uint32(d))=uint8(b3)
aO=1
ai:aP=Fn25440(m,l1,d,aO)
a=m.M
b7=m.ExcPending
if b7!=0{goto c
}
if aP!=0{i=aP
goto d
}
goto z
af:if 31<=uint32(v){goto aj
}
bX=v|32
*_u8(a,uint32(d))=uint8(bX)
aG=1
ak:aH=Fn25440(m,l1,d,aG)
a=m.M
b1=m.ExcPending
if b1!=0{goto c
}
if aH!=0{i=aH
goto d
}
b2= *_i32(a,uint32(l0)+24)
y=b2
goto ag
m: *_u8(a,uint32(aD))=uint8(aE)
aG=aF
goto ak
al:bZ=63
*_u8(a,uint32(d))=uint8(bZ)
K=d|1
x=w
am:b0=x|128
*_u8(a,uint32(K))=uint8(b0)
aB=K+1
aC=int32(uint32(x)>>7)
if 16383<uint32(x){K=aB
x=aC
goto am
}
aD=aB
aE=aC
aF=J
goto m
an:bY=63
*_u8(a,uint32(d))=uint8(bY)
aD=d|1
aE=w
aF=2
goto m
aj:w=v-31
if uint32(w)<128{goto an
}
I=w
aA=2
ao:J=aA+1
if 16383<uint32(I){I=int32(uint32(I)>>7)
aA=J
goto ao
}
if uint32(J-2)<15{goto al
}
i= -523
goto d
c:return 0
n: *_u8(a,uint32(aL))=uint8(aM)
aO=aN
goto ai
ap:b5=63
*_u8(a,uint32(d))=uint8(b5)
O=d|1
A=z
aq:b6=A|128
*_u8(a,uint32(O))=uint8(b6)
aJ=O+1
aK=int32(uint32(A)>>7)
if 16383<uint32(A){O=aJ
A=aK
goto aq
}
aL=aJ
aM=aK
aN=N
goto n
ar:b4=63
*_u8(a,uint32(d))=uint8(b4)
aL=d|1
aM=z
aN=2
goto n
ah:z=y-31
if uint32(z)<128{goto ar
}
L=z
aI=2
as:N=aI+1
if 16383<uint32(L){L=int32(uint32(L)>>7)
aI=N
goto as
}
if uint32(N-2)<15{goto ap
}
i= -523
goto d
A:H=0
goto j
at:H=0
goto j
V:dd=int32(*_u8(a,uint32(b)+26))
if dd!=110{goto a
}
fs= *_i64(a,uint32(b))
ft= *_i64(a,uint32(b+8))
fu= *_i64(a,uint32(b+16))
fv=int64(*_u16(a,uint32(b+24)))
if fs^7146495123166290785|(ft^7002372221548392047)|(fu^7598257762395450476|(fv^26983))!=0{goto a
}
c=19
goto b
U:dc=int32(*_u8(a,uint32(b)+24))
if dc!=121{goto a
}
fp= *_i64(a,uint32(b))
fq= *_i64(a,uint32(b+8))
fr= *_i64(a,uint32(b+16))
if fp^8371475252671313011|(fq^8390891584508289394)|(fr^8388361629458592557)!=0{goto a
}
c=55
goto b
T:db=int32(*_u8(a,uint32(b)+18))
switch db-101{case 0:goto au
default:goto a
case 9:goto av
}
S:da=int32(*_u8(a,uint32(b)+17))
if da!=101{goto a
}
fd= *_i64(a,uint32(b))
fe= *_i64(a,uint32(b+8))
ff=int64(*_u8(a,uint32(b+16)))
if fd^8458091574913364592|(fe^7017568593162627188)|(ff^116)!=0{goto a
}
c=47
goto b
R:c9=int32(*_u8(a,uint32(b)+16))
switch c9-101{case 0:goto aw
default:goto a
case 2:goto ax
}
Q:c8=int32(*_u8(a,uint32(b)+15))
switch c8-101{case 0:goto ay
default:goto a
case 2:goto az
case 9:goto aA
}
P:c7=int32(*_u8(a,uint32(b)+14))
switch c7-101{case 0:goto aB
default:goto a
case 2:goto aC
}
O:c6=int32(*_u8(a,uint32(b)+13))
switch c6-104{case 0:goto aD
default:goto a
case 12:goto aE
}
N:c5=int32(*_u8(a,uint32(b)+12))
switch c5-100{case 0:goto aF
case 1:goto aG
default:goto a
case 4:goto aH
case 8:goto aI
case 10:goto aJ
case 15:goto aK
}
M:c4=int32(*_u8(a,uint32(b)+11))
switch c4-101{case 0:goto aL
default:goto a
case 14:goto aM
}
L:c3=int32(*_u8(a,uint32(b)+10))
if c3!=114{goto a
}
ez= *_i64(a,uint32(b))
eA=int64(*_u16(a,uint32(b+8)))
if ez^7377227664244106610|(eA^25972)!=0{goto a
}
c=52
goto b
K:c2=int32(*_u8(a,uint32(b)+9))
switch c2-101{case 0:goto aN
default:goto a
case 9:goto aO
case 15:goto aP
case 20:goto aQ
}
J:c1=int32(*_u8(a,uint32(b)+8))
if c1!=108{goto a
}
eo= *_i64(a,uint32(b))
if eo!=8026381506781016122{goto a
}
c=66
goto b
I:cS=int32(*_u8(a,uint32(b)+7))
switch cS-101{case 0:goto aR
default:goto a
case 3:goto aS
case 9:goto aT
case 20:goto aU
}
H:cD=int32(*_u8(a,uint32(b)+6))
switch cD-100{case 0:goto aV
case 1:goto aW
default:goto a
case 4:goto aX
case 14:goto aY
case 15:goto aZ
}
G:cu=int32(*_u8(a,uint32(b)+5))
switch cu-101{case 0:goto a0
default:goto a
case 13:goto a1
case 15:goto a2
}
F:cq=int32(*_u8(a,uint32(b)+4))
switch cq-101{case 0:goto a3
default:goto a
case 3:goto a4
case 18:goto a5
}
E:cd=int32(*_u8(a,uint32(b)+3))
switch cd-101{case 0:goto a6
default:goto a
case 2:goto a7
case 6:goto a8
case 8:goto a9
case 15:goto ba
case 20:goto bb
}
D:ca=int32(*_u8(a,uint32(b)+2))
switch ca-97{case 0:goto bc
default:goto a
case 4:goto bd
}
C:b8=int32(*_u8(a,uint32(b)+1))
if b8!=101{goto a
}
b9=int32(*_u8(a,uint32(b)))
if b9!=116{goto a
}
c=61
goto b
bd:cc=int32(*_u16(a,uint32(b)))
if cc!=26465{goto a
}
c=20
goto b
bc:cb=int32(*_u16(a,uint32(b)))
if cb!=26998{goto a
}
c=59
goto b
bb:co=int32(*_u16(a,uint32(b)))
cp=int32(*_u8(a,uint32(b+2)))
if co^24950|(cp^114)!=0{goto a
}
c=58
goto b
ba:cm=int32(*_u16(a,uint32(b)))
cn=int32(*_u8(a,uint32(b+2)))
if cm^28520|(cn^115)!=0{goto a
}
c=37
goto b
a9:ck=int32(*_u16(a,uint32(b)))
cl=int32(*_u8(a,uint32(b+2)))
if ck^29286|(cl^111)!=0{goto a
}
c=36
goto b
a8:ci=int32(*_u16(a,uint32(b)))
cj=int32(*_u8(a,uint32(b+2)))
if ci^26988|(cj^110)!=0{goto a
}
c=44
goto b
a7:cg=int32(*_u16(a,uint32(b)))
ch=int32(*_u8(a,uint32(b+2)))
if cg^29797|(ch^97)!=0{goto a
}
c=33
goto b
a6:ce=int32(*_u16(a,uint32(b)))
cf=int32(*_u8(a,uint32(b+2)))
if ce^24932|(cf^116)!=0{goto a
}
c=32
goto b
a5:ct= *_i32(a,uint32(b))
if ct!=1869376609{goto a
}
c=21
goto b
a4:cs= *_i32(a,uint32(b))
if cs!=1952542778{goto a
}
c=3
goto b
a3:cr= *_i32(a,uint32(b))
if cr!=1735287154{goto a
}
c=49
goto b
a2:cz= *_i32(a,uint32(b))
aT=b+4
cA=int32(*_u8(a,uint32(aT)))
if cz^1701012321|(cA^112)==0{goto be
}
cB= *_i32(a,uint32(b))
cC=int32(*_u8(a,uint32(aT)))
if cB^1701869669|(cC^99)!=0{goto a
}
c=34
goto b
a1:cx= *_i32(a,uint32(b))
cy=int32(*_u8(a,uint32(b+4)))
if cx^1987208563|(cy^101)!=0{goto a
}
c=53
goto b
a0:cv= *_i32(a,uint32(b))
cw=int32(*_u8(a,uint32(b+4)))
if cv^1802465123|(cw^105)!=0{goto a
}
c=31
goto b
be:c=18
goto b
aZ:cO= *_i32(a,uint32(b))
aV=b+4
cP=int32(*_u16(a,uint32(aV)))
if cO^1635021626|(cP^30068)==0{goto bf
}
cQ= *_i32(a,uint32(b))
cR=int32(*_u16(a,uint32(aV)))
if cQ^1768978533|(cR^25970)!=0{goto a
}
c=35
goto b
aY:cM= *_i32(a,uint32(b))
cN=int32(*_u16(a,uint32(b+4)))
if cM^1701209458|(cN^25970)!=0{goto a
}
c=50
goto b
aX:cK= *_i32(a,uint32(b))
cL=int32(*_u16(a,uint32(b+4)))
if cK^1919313266|(cL^29541)!=0{goto a
}
c=51
goto b
aW:cG= *_i32(a,uint32(b))
aU=b+4
cH=int32(*_u16(a,uint32(aU)))
if cG^1751348026|(cH^28005)==0{goto bg
}
cI= *_i32(a,uint32(b))
cJ=int32(*_u16(a,uint32(aU)))
if cI^1919381621|(cJ^25697)!=0{goto a
}
c=65
goto b
aV:cE= *_i32(a,uint32(b))
cF=int32(*_u16(a,uint32(b+4)))
if cE^1952804154|(cF^28520)!=0{goto a
}
c=1
goto b
bg:c=5
goto b
bf:c=7
goto b
aU:cZ= *_i32(a,uint32(b))
c0= *_i32(a,uint32(b+3))
if cZ^1869181552|(c0^1953067631)!=0{goto a
}
c=67
goto b
aT:cX= *_i32(a,uint32(b))
cY= *_i32(a,uint32(b+3))
if cX^1633906540|(cY^1869182049)!=0{goto a
}
c=45
goto b
aS:cV= *_i32(a,uint32(b))
cW= *_i32(a,uint32(b+3))
if cV^1831691881|(cW^1668571501)!=0{goto a
}
c=38
goto b
aR:cT= *_i32(a,uint32(b))
cU= *_i32(a,uint32(b+3))
if cT^1915577961|(cU^1735287154)!=0{goto a
}
c=41
goto b
aQ:ex= *_i64(a,uint32(b))
ey=int64(*_u8(a,uint32(b+8)))
if ex^7598258015748579642|(ey^116)!=0{goto a
}
c=0
goto b
aP:ev= *_i64(a,uint32(b))
ew=int64(*_u8(a,uint32(b+8)))
if ev^7306915768252593013|(ew^110)!=0{goto a
}
c=57
goto b
aO:et= *_i64(a,uint32(b))
eu=int64(*_u8(a,uint32(b+8)))
if et^7598807758576447331|(eu^111)!=0{goto a
}
c=62
goto b
aN:ep= *_i64(a,uint32(b))
aW=b+8
eq=int64(*_u8(a,uint32(aW)))
if ep^7596553519254300011|(eq^118)==0{goto bh
}
er= *_i64(a,uint32(b))
es=int64(*_u8(a,uint32(aW)))
if er^7741528756228220275|(es^105)!=0{goto a
}
c=54
goto b
bh:c=63
goto b
aM:eD= *_i64(a,uint32(b))
eE= *_i64(a,uint32(b+3))
if eD^8607064322498650477|(eE^7237954716786714157)!=0{goto a
}
c=46
goto b
aL:eB= *_i64(a,uint32(b))
eC= *_i64(a,uint32(b+3))
if eB^3275364211029340003|(eC^8104636743005660532)!=0{goto a
}
c=30
goto b
aK:eP= *_i64(a,uint32(b))
eQ=int64(*_u32(a,uint32(b+8)))
if eP^8227360120361935713|(eQ^1701277281)!=0{goto a
}
c=17
goto b
aJ:eN= *_i64(a,uint32(b))
eO=int64(*_u32(a,uint32(b+8)))
if eN^8820707168001226081|(eO^1869182049)!=0{goto a
}
c=22
goto b
aI:eL= *_i64(a,uint32(b))
eM=int64(*_u32(a,uint32(b+8)))
if eL^8026308874470646115|(eM^1869771886)!=0{goto a
}
c=23
goto b
aH:eJ= *_i64(a,uint32(b))
eK=int64(*_u32(a,uint32(b+8)))
if eJ^3271142129223427689|(eK^1668571501)!=0{goto a
}
c=40
goto b
aG:eH= *_i64(a,uint32(b))
eI=int64(*_u32(a,uint32(b+8)))
if eH^3275364211029340003|(eI^1735287154)!=0{goto a
}
c=29
goto b
aF:eF= *_i64(a,uint32(b))
eG=int64(*_u32(a,uint32(b+8)))
if eF^7237123168202350956|(eG^1701406313)!=0{goto a
}
c=43
goto b
aE:eT= *_i64(a,uint32(b))
eU= *_i64(a,uint32(b+5))
if eT^7146496209793016673|(eU^7310312382841171316)!=0{goto a
}
c=14
goto b
aD:eR= *_i64(a,uint32(b))
eS= *_i64(a,uint32(b+5))
if eR^3275364211029340003|(eS^8387794212886508654)!=0{goto a
}
c=27
goto b
aC:eX= *_i64(a,uint32(b))
eY= *_i64(a,uint32(b+6))
if eX^7290611397868872545|(eY^7956000646299018541)!=0{goto a
}
c=15
goto b
aB:eV= *_i64(a,uint32(b))
eW= *_i64(a,uint32(b+6))
if eV^7795014556134368097|(eW^7449364345741470765)!=0{goto a
}
c=16
goto b
aA:e5= *_i64(a,uint32(b))
aY=b+7
e6= *_i64(a,uint32(aY))
if e5^3275364211029340003|(e6^8028075772393516077)==0{goto bi
}
e7= *_i64(a,uint32(b))
e8= *_i64(a,uint32(aY))
if e7^8026308960639218288|(e8^8028075781016940143)!=0{goto a
}
c=64
goto b
az:e3= *_i64(a,uint32(b))
e4= *_i64(a,uint32(b+7))
if e3^3275364211029340003|(e4^7956000646299018541)!=0{goto a
}
c=25
goto b
ay:eZ= *_i64(a,uint32(b))
aX=b+7
e0= *_i64(a,uint32(aX))
if eZ^3275364211029340003|(e0^7449364345741470765)==0{goto bj
}
e1= *_i64(a,uint32(b))
e2= *_i64(a,uint32(aX))
if e1^7526769937478023031|(e2^8386093285716682088)!=0{goto a
}
c=60
goto b
bj:c=26
goto b
bi:c=28
goto b
ax:fb= *_i64(a,uint32(b))
fc= *_i64(a,uint32(b+8))
if fb^8243107338930713204|(fc^7956000646299018541)!=0{goto a
}
c=56
goto b
aw:e9= *_i64(a,uint32(b))
fa= *_i64(a,uint32(b+8))
if e9^7379539894159107689|(fa^7164780000596747625)!=0{goto a
}
c=39
goto b
av:fj= *_i64(a,uint32(b))
aZ=b+8
fk= *_i64(a,uint32(aZ))
a0=b+16
fl=int64(*_u16(a,uint32(a0)))
if fj^3275364211029340003|(fk^8388362703419435364)|(fl^28521)==0{goto bk
}
fm= *_i64(a,uint32(b))
fn= *_i64(a,uint32(aZ))
fo=int64(*_u16(a,uint32(a0)))
if fm^8458091574913364592|(fn^8386118574450632820)|(fo^28521)!=0{goto a
}
c=48
goto b
au:fg= *_i64(a,uint32(b))
fh= *_i64(a,uint32(b+8))
fi=int64(*_u16(a,uint32(b+16)))
if fg^7237123447387416169|(fh^7598466905525544553)|(fi^25454)!=0{goto a
}
c=42
goto b
bk:c=24
goto b
W:if h==0{goto bl
}
a2=h&3
if uint32(h)<4{goto bm
}
a3= -2128831035
Q=0
bn:B=Q+b
de=int32(*_u8(a,uint32(B)))
C=16777619
df=int32(*_u8(a,uint32(B+1)))
dg=int32(*_u8(a,uint32(B+2)))
dh=int32(*_u8(a,uint32(B+3)))
R=((((a3^de)*C^df)*C^dg)*C^dh)*C
S=Q+4
if h&-4!=S{a3=R
Q=S
goto bn
}
if a2==0{l=R
goto h
}
a4=R
a5=S
bo:T=a5+b
a6=a2
a7=a4
bp:di=int32(*_u8(a,uint32(T)))
a8=(a7^di)*16777619
a9=1
ba=a6-a9
if ba!=0{T=T+a9
a6=ba
a7=a8
goto bp
}
l=a8
goto h
bl:l= -2128831035
goto h
bm:a4= -2128831035
a5=0
goto bo
X:dj= *_i32(a,uint32(c*76)+uint32(_consts[123]))
r=dj
goto Y
Z:dk= *_i32(a,uint32(e)+12)
if uint32(dk)<20{n=r
f=bb
goto g
}
l=r
goto h
aa:n=l
f=2
goto g
f:if q!=0{i=q
goto d
}
bS=P+1
if bS!=l3{P=bS
goto B
}
goto at
o:ed=m.G0
p=ed-16
m.G0=p
bI=1
t=bH+bI
if f!=0{goto bq
}
as= -64
br:u=as^ -1
if uint32(t)<uint32(u){av=bI
goto p
}
bJ=t-u
if uint32(bJ)<128{av=2
goto p
}
at=bJ
au=0
bs:bK=au+1
if 16383<uint32(at){at=int32(uint32(at)>>7)
au=bK
goto bs
}
if 14<uint32(bK){ay= -523
goto q
}
av=au+3
p:if 3<=uint32(f){goto bt
}
bL=int32(base.Ui32(int32(1048640))>>(uint(f<<3&16777208)%32))&as
if uint32(t)<uint32(u){goto bu
}
ef=bL|u
*_u8(a,uint32(p))=uint8(ef)
bM=p|1
aw=t-u
if 128<=uint32(aw){goto bv
}
bP=aw
bQ=bM
bw: *_u8(a,uint32(bQ))=uint8(bP)
bx:bR=Fn25440(m,l1,p,av)
a=m.M
eh=m.ExcPending
if eh!=0{goto c
}
if bR!=0{ay=bR
goto q
}
ei= *_i32(a,uint32(e)+4)
ej= *_i32(a,uint32(e)+12)
ek=Fn25552(m,l1,ei,ej)
a=m.M
el=m.ExcPending
if el!=0{goto c
}
ay=ek
q:m.G0=p+16
q=ay
goto f
r:bt=ao+1
if 127<=uint32(bt){goto by
}
dF=bt|128
*_u8(a,uint32(d))=uint8(dF)
dG=Fn25440(m,l1,d,1)
a=m.M
dH=m.ExcPending
if dH!=0{goto c
}
q=dG
goto f
k:if f==2{goto bz
}
s=c*76+24612000
ah=c
bA:dz= *_i32(a,uint32(s+68))
if c!=dz{goto bB
}
ai= *_i32(a,uint32(s+36))
dA= *_i32(a,uint32(e)+12)
if ai==dA{goto bC
}
bD:bs=ah+1
if bs!=61{s=s+76
ah=bs
goto bA
}
g=c
goto i
bE:dx= *_i32(a,uint32(l0)+28)
dy= *_i32(a,uint32(ag)+40)
g=dx-dy+60
goto i
bF:dv= *_i32(a,uint32(l0)+28)
dw= *_i32(a,uint32(j)+40)
ao=dv-dw+60
goto r
bG:if ag!=0{goto bE
}
g= -1
goto i
ab:j=bc
k=0
bH:do= *_i32(a,uint32(j)+8)
if c!=do{o=k
goto e
}
if a1==0{goto bI
}
bJ:if f!=2{goto s
}
if k!=0{goto s
}
ag=j
bK:if 61<=uint32(c){goto bG
}
goto k
e:bn= *_i32(a,uint32(j)+36)
if bn!=0{j=bn
k=o
goto bH
}
ag=o
goto bK
bI:dp= *_i32(a,uint32(j)+44)
if n!=dp{o=k
goto e
}
bd= *_i32(a,uint32(j))
dq= *_i32(a,uint32(bd)+12)
if dq!=h{o=k
goto e
}
dr= *_i32(a,uint32(bd)+8)
U=0
if h==U{Y=U
goto t
}
V=dr
W=b
be=h
bL:bf=int32(*_u8(a,uint32(V)))
bg=int32(*_u8(a,uint32(W)))
if bf==bg{goto bM
}
Y=bf-bg
t:if Y!=0{o=k
goto e
}
goto bJ
bM:X=1
bh=be-X
if bh!=0{V=V+X
W=W+X
be=bh
goto bL
}
Y=U
goto t
s:if k!=0{goto bN
}
Z=j
bO:bi= *_i32(a,uint32(j)+4)
aa= *_i32(a,uint32(bi)+12)
ds= *_i32(a,uint32(e)+12)
if aa!=ds{o=Z
goto e
}
dt= *_i32(a,uint32(bi)+8)
du= *_i32(a,uint32(e)+4)
ab=0
if aa==ab{af=ab
goto u
}
ac=dt
ad=du
bj=aa
bP:bk=int32(*_u8(a,uint32(ac)))
bl=int32(*_u8(a,uint32(ad)))
if bk==bl{goto bQ
}
af=bk-bl
u:if af==0{goto bF
}
o=Z
goto e
bN:Z=k
goto bO
bQ:ae=1
bm=bj-ae
if bm!=0{ac=ac+ae
ad=ad+ae
bj=bm
goto bP
}
af=ab
goto u
bz:bH=c
goto o
bB:g=c
goto i
bC:dB= *_i32(a,uint32(s+32))
dC= *_i32(a,uint32(e)+4)
aj=0
if ai==aj{an=aj
goto v
}
ak=dB
al=dC
bo=ai
bR:bp=int32(*_u8(a,uint32(ak)))
bq=int32(*_u8(a,uint32(al)))
if bp==bq{goto bS
}
an=bp-bq
v:if an==0{ao=ah
goto r
}
goto bD
bS:am=1
br=bo-am
if br!=0{ak=ak+am
al=al+am
bo=br
goto bR
}
an=aj
goto v
w: *_u8(a,uint32(bx))=uint8(by)
dJ=Fn25440(m,l1,d,bz)
a=m.M
dK=m.ExcPending
if dK!=0{goto c
}
q=dJ
goto f
bT:dI=255
*_u8(a,uint32(d))=uint8(dI)
bx=aR
by=D
bz=2
goto w
by:D=ao-126
if uint32(D)<128{goto bT
}
ap=D
bu=2
bU:aq=bu+1
if 16383<uint32(ap){ap=int32(uint32(ap)>>7)
bu=aq
goto bU
}
if 14<uint32(aq-2){q= -523
goto f
}
dD=255
*_u8(a,uint32(d))=uint8(dD)
ar=aR
E=D
bV:dE=E|128
*_u8(a,uint32(ar))=uint8(dE)
bv=ar+1
bw=int32(uint32(E)>>7)
if 16383<uint32(E){ar=bv
E=bw
goto bV
}
bx=bv
by=bw
bz=aq
goto w
bW:Fn37790(m,8763358,9132737,645,8515435)
a=m.M
ec=m.ExcPending
if ec!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
bX:Fn37790(m,9512575,9132737,1337,8515566)
a=m.M
eb=m.ExcPending
if eb!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
l:if g!= -1{bH=g
goto o
}
bF=Fn25442(m,l1,int32(base.Ui32(int32(1048640))>>(uint(f<<3)%32))&80)
a=m.M
d3=m.ExcPending
if d3!=0{goto c
}
if bF!=0{i=bF
goto d
}
d4= *_i32(a,uint32(e))
d5= *_i32(a,uint32(e)+8)
bG=Fn25552(m,l1,d4,d5)
a=m.M
d6=m.ExcPending
if d6!=0{goto c
}
if bG!=0{i=bG
goto d
}
d7= *_i32(a,uint32(e)+4)
d8= *_i32(a,uint32(e)+12)
d9=Fn25552(m,l1,d7,d8)
a=m.M
ea=m.ExcPending
if ea!=0{goto c
}
q=d9
goto f
ac:bA= *_i32(a,uint32(l0)+12)
if uint32(bA+61)<=uint32(g){goto bX
}
if 61<=uint32(g){goto bY
}
F=g*76+24612000
bZ: *_i32(a,uint32(d))=F
bC= *_i32(a,uint32(F)+16)
if bC!= -1{goto b0
}
b1:goto ad
bY:bB=g-61
if uint32(bA)<=uint32(bB){goto bW
}
dL= *_i32(a,uint32(l0))
dM= *_i32(a,uint32(l0)+4)
dN= *_i32(a,uint32(l0)+8)
dO= *_i32(a,uint32(dL+dM&(dN+bB)<<2))
dP= *_i32(a,uint32(dO))
F=dP
goto bZ
b0: *_i32(a,uint32(F)+16)=bC+1
goto b1
ae:dU= *_i32(a,uint32(d))
Fn25577(m,dU)
a=m.M
dV=m.ExcPending
if dV!=0{goto c
}
i=bE
goto d
bt:Fn37790(m,9436744,9132737,1061,8886049)
a=m.M
em=m.ExcPending
if em!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
bq:as= -16
goto br
bu:ee=bL|t
*_u8(a,uint32(p))=uint8(ee)
goto bx
bv:G=aw
ax=bM
b2:eg=G|128
*_u8(a,uint32(ax))=uint8(eg)
bN=ax+1
bO=int32(uint32(G)>>7)
if 16383<uint32(G){G=bO
ax=bN
goto b2
}
bP=bO
bQ=bN
goto bw
}
func Fn28525(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,j,k,l,n,o,p,q,r,s,t,u,v,w,x,y float32
var z,A,B,C,D,E,F,G,H,I,J,K,L,N,O,P float32
var Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af float32
var ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av float32
var aw,ax,c,ay,az,aA,aB,aC,aD,aE,d,aF,aG,aH,aI,e float32
var aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY float32
var aZ,a0,f,a1,a2,a3,a4,a5,a6,g,a7,a8,a9,ba,bb,bc float32
var bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs float32
var bt,bu,bv,bw,bx,by,h,bz,bA,bB,bC,i,bD,bE,bF,bG float32
var bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW float32
var bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc float32
var cd,ce,cf,cg,ch,ci float32
var cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy int32
var cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN int32
b=float32(0)
j= *_f32(a,uint32(l0))
cj=l2<<6
k= *_f32(a,uint32(l0+cj))
l=base.F32_add(j,k)
ck=l2<<5
n= *_f32(a,uint32(l0+ck))
cl=l2*96
o= *_f32(a,uint32(l0+cl))
p=base.F32_add(n,o)
q=base.F32_add(l,p)
cm=l2<<4
r= *_f32(a,uint32(l0+cm))
cn=l2*80
s= *_f32(a,uint32(l0+cn))
t=base.F32_add(r,s)
co=l2*48
u= *_f32(a,uint32(l0+co))
cp=l2*112
v= *_f32(a,uint32(l0+cp))
w=base.F32_add(u,v)
x=base.F32_add(t,w)
y=base.F32_add(q,x)
cq=l2<<3
z= *_f32(a,uint32(l0+cq))
cr=l2*72
A= *_f32(a,uint32(l0+cr))
B=base.F32_add(z,A)
cs=l2*40
C= *_f32(a,uint32(l0+cs))
ct=l2*104
D= *_f32(a,uint32(l0+ct))
E=base.F32_add(C,D)
F=base.F32_add(B,E)
cu=l2*24
G= *_f32(a,uint32(l0+cu))
cv=l2*88
H= *_f32(a,uint32(l0+cv))
I=base.F32_add(G,H)
cw=l2*56
J= *_f32(a,uint32(l0+cw))
cx=l2*120
K= *_f32(a,uint32(l0+cx))
L=base.F32_add(J,K)
N=base.F32_add(I,L)
O=base.F32_add(F,N)
P=base.F32_add(y,O)
cy=l2<<2
Q= *_f32(a,uint32(l0+cy))
cz=l2*68
R= *_f32(a,uint32(l0+cz))
S=base.F32_add(Q,R)
cA=l2*36
T= *_f32(a,uint32(l0+cA))
cB=l2*100
U= *_f32(a,uint32(l0+cB))
V=base.F32_add(T,U)
W=base.F32_add(S,V)
cC=l2*20
X= *_f32(a,uint32(l0+cC))
cD=l2*84
Y= *_f32(a,uint32(l0+cD))
Z=base.F32_add(X,Y)
cE=l2*52
aa= *_f32(a,uint32(l0+cE))
cF=l2*116
ab= *_f32(a,uint32(l0+cF))
ac=base.F32_add(aa,ab)
ad=base.F32_add(Z,ac)
ae=base.F32_add(W,ad)
cG=l2*12
af= *_f32(a,uint32(l0+cG))
cH=l2*76
ag= *_f32(a,uint32(l0+cH))
ah=base.F32_add(af,ag)
cI=l2*44
ai= *_f32(a,uint32(l0+cI))
cJ=l2*108
aj= *_f32(a,uint32(l0+cJ))
ak=base.F32_add(ai,aj)
al=base.F32_add(ah,ak)
cK=l2*28
am= *_f32(a,uint32(l0+cK))
cL=l2*92
an= *_f32(a,uint32(l0+cL))
ao=base.F32_add(am,an)
cM=l2*60
ap= *_f32(a,uint32(l0+cM))
cN=l2*124
aq= *_f32(a,uint32(l0+cN))
ar=base.F32_add(ap,aq)
as=base.F32_add(ao,ar)
at=base.F32_add(al,as)
au=base.F32_add(ae,at)
*_f32(a,uint32(l1))=base.F32_add(P,au)
av=base.F32_sub(j,k)
aw=base.F32_sub(r,s)
ax=base.F32_sub(u,v)
c=float32(0.707107)
ay=base.F32_mul(base.F32_sub(aw,ax),c)
az=base.F32_add(av,ay)
aA=base.F32_sub(z,A)
aB=base.F32_sub(G,H)
aC=base.F32_sub(J,K)
aD=base.F32_mul(base.F32_sub(aB,aC),c)
aE=base.F32_add(aA,aD)
d=float32(0.92388)
aF=base.F32_mul(aE,d)
aG=base.F32_sub(C,D)
aH=base.F32_mul(base.F32_add(aB,aC),c)
aI=base.F32_sub(base.F32_sub(b,aG),aH)
e=float32(0.382683)
aJ=base.F32_mul(aI,e)
aK=base.F32_add(az,base.F32_add(aF,aJ))
aL=base.F32_sub(Q,R)
aM=base.F32_sub(X,Y)
aN=base.F32_sub(aa,ab)
aO=base.F32_mul(base.F32_sub(aM,aN),c)
aP=base.F32_add(aL,aO)
aQ=base.F32_sub(af,ag)
aR=base.F32_sub(am,an)
aS=base.F32_sub(ap,aq)
aT=base.F32_mul(base.F32_sub(aR,aS),c)
aU=base.F32_add(aQ,aT)
aV=base.F32_mul(aU,d)
aW=base.F32_sub(ai,aj)
aX=base.F32_mul(base.F32_add(aR,aS),c)
aY=base.F32_sub(base.F32_sub(b,aW),aX)
aZ=base.F32_mul(aY,e)
a0=base.F32_add(aP,base.F32_add(aV,aZ))
f=float32(0.980785)
a1=base.F32_mul(a0,f)
a2=base.F32_sub(T,U)
a3=base.F32_mul(base.F32_add(aM,aN),c)
a4=base.F32_sub(base.F32_sub(b,a2),a3)
a5=base.F32_sub(base.F32_mul(aY,d),base.F32_mul(aU,e))
a6=base.F32_add(a4,a5)
g=float32(0.19509)
a7=base.F32_mul(a6,g)
*_f32(a,uint32(l1+cy))=base.F32_add(aK,base.F32_add(a1,a7))
a8=base.F32_sub(l,p)
a9=base.F32_sub(B,E)
ba=base.F32_sub(I,L)
bb=base.F32_mul(base.F32_sub(a9,ba),c)
bc=base.F32_add(a8,bb)
bd=base.F32_sub(S,V)
be=base.F32_sub(ah,ak)
bf=base.F32_sub(ao,ar)
bg=base.F32_mul(base.F32_sub(be,bf),c)
bh=base.F32_add(bd,bg)
bi=base.F32_mul(bh,d)
bj=base.F32_sub(Z,ac)
bk=base.F32_mul(base.F32_add(be,bf),c)
bl=base.F32_sub(base.F32_sub(b,bj),bk)
bm=base.F32_mul(bl,e)
*_f32(a,uint32(l1+cq))=base.F32_add(bc,base.F32_add(bi,bm))
bn=base.F32_sub(av,ay)
bo=base.F32_sub(aA,aD)
bp=base.F32_mul(bo,e)
bq=base.F32_sub(aG,aH)
br=base.F32_mul(bq,d)
bs=base.F32_add(bn,base.F32_add(bp,br))
bt=base.F32_sub(aL,aO)
bu=base.F32_sub(aQ,aT)
bv=base.F32_mul(bu,e)
bw=base.F32_sub(aW,aX)
bx=base.F32_mul(bw,d)
by=base.F32_add(bt,base.F32_add(bv,bx))
h=float32(0.83147)
bz=base.F32_mul(by,h)
bA=base.F32_sub(a2,a3)
bB=base.F32_sub(base.F32_mul(bw,e),base.F32_mul(bu,d))
bC=base.F32_add(bA,bB)
i=float32(0.55557)
bD=base.F32_mul(bC,i)
*_f32(a,uint32(l1+cG))=base.F32_add(bs,base.F32_add(bz,bD))
bE=base.F32_sub(q,x)
bF=base.F32_sub(W,ad)
bG=base.F32_sub(al,as)
bH=base.F32_mul(base.F32_sub(bF,bG),c)
*_f32(a,uint32(l1+cm))=base.F32_add(bE,bH)
bI=base.F32_add(bn,base.F32_sub(base.F32_sub(b,bp),br))
bJ=base.F32_add(base.F32_sub(b,bA),bB)
bK=base.F32_mul(bJ,h)
bL=base.F32_add(bt,base.F32_sub(base.F32_sub(b,bv),bx))
bM=base.F32_mul(bL,i)
*_f32(a,uint32(l1+cC))=base.F32_add(bI,base.F32_add(bK,bM))
bN=base.F32_sub(a8,bb)
bO=base.F32_sub(bd,bg)
bP=base.F32_mul(bO,e)
bQ=base.F32_sub(bj,bk)
bR=base.F32_mul(bQ,d)
*_f32(a,uint32(l1+cu))=base.F32_add(bN,base.F32_add(bP,bR))
bS=base.F32_add(az,base.F32_sub(base.F32_sub(b,aF),aJ))
bT=base.F32_add(base.F32_sub(b,a4),a5)
bU=base.F32_mul(bT,f)
bV=base.F32_add(aP,base.F32_sub(base.F32_sub(b,aV),aZ))
bW=base.F32_mul(bV,g)
*_f32(a,uint32(l1+cK))=base.F32_add(bS,base.F32_add(bU,bW))
*_f32(a,uint32(l1+ck))=base.F32_sub(y,O)
*_f32(a,uint32(l1+cA))=base.F32_add(bS,base.F32_sub(base.F32_sub(b,bW),bU))
*_f32(a,uint32(l1+cs))=base.F32_add(bN,base.F32_sub(base.F32_sub(b,bP),bR))
*_f32(a,uint32(l1+cI))=base.F32_add(bI,base.F32_sub(base.F32_sub(b,bM),bK))
*_f32(a,uint32(l1+co))=base.F32_sub(bE,bH)
*_f32(a,uint32(l1+cE))=base.F32_add(bs,base.F32_sub(base.F32_sub(b,bz),bD))
*_f32(a,uint32(l1+cw))=base.F32_add(bc,base.F32_sub(base.F32_sub(b,bi),bm))
*_f32(a,uint32(l1+cM))=base.F32_add(aK,base.F32_sub(base.F32_sub(b,a1),a7))
*_f32(a,uint32(l1+cj))=base.F32_sub(P,au)
bX=base.F32_sub(n,o)
bY=base.F32_mul(base.F32_add(aw,ax),c)
bZ=base.F32_sub(base.F32_sub(b,bX),bY)
b0=base.F32_sub(base.F32_mul(aI,d),base.F32_mul(aE,e))
b1=base.F32_add(bZ,b0)
b2=base.F32_sub(base.F32_mul(a6,f),base.F32_mul(a0,g))
*_f32(a,uint32(l1+cz))=base.F32_add(b1,b2)
b3=base.F32_sub(t,w)
b4=base.F32_mul(base.F32_add(a9,ba),c)
b5=base.F32_sub(base.F32_sub(b,b3),b4)
b6=base.F32_sub(base.F32_mul(bl,d),base.F32_mul(bh,e))
*_f32(a,uint32(l1+cr))=base.F32_add(b5,b6)
b7=base.F32_sub(bX,bY)
b8=base.F32_sub(base.F32_mul(bq,e),base.F32_mul(bo,d))
b9=base.F32_add(b7,b8)
ca=base.F32_sub(base.F32_mul(bC,h),base.F32_mul(by,i))
*_f32(a,uint32(l1+cH))=base.F32_add(b9,ca)
cb=base.F32_sub(F,N)
cc=base.F32_mul(base.F32_add(bF,bG),c)
*_f32(a,uint32(l1+cn))=base.F32_sub(base.F32_sub(b,cb),cc)
cd=base.F32_add(base.F32_sub(b,b7),b8)
ce=base.F32_sub(base.F32_mul(bJ,i),base.F32_mul(bL,h))
*_f32(a,uint32(l1+cD))=base.F32_add(cd,ce)
cf=base.F32_sub(b3,b4)
cg=base.F32_sub(base.F32_mul(bQ,e),base.F32_mul(bO,d))
*_f32(a,uint32(l1+cv))=base.F32_add(cf,cg)
ch=base.F32_add(base.F32_sub(b,bZ),b0)
ci=base.F32_sub(base.F32_mul(bT,g),base.F32_mul(bV,f))
*_f32(a,uint32(l1+cL))=base.F32_add(ch,ci)
*_f32(a,uint32(l1+cl))=base.F32_add(base.F32_sub(at,ae),b)
*_f32(a,uint32(l1+cB))=base.F32_add(base.F32_sub(b,ch),ci)
*_f32(a,uint32(l1+ct))=base.F32_add(base.F32_sub(b,cf),cg)
*_f32(a,uint32(l1+cJ))=base.F32_add(base.F32_sub(b,cd),ce)
*_f32(a,uint32(l1+cp))=base.F32_sub(cb,cc)
*_f32(a,uint32(l1+cF))=base.F32_add(base.F32_sub(b,b9),ca)
*_f32(a,uint32(l1+cx))=base.F32_add(base.F32_sub(b,b5),b6)
*_f32(a,uint32(l1+cN))=base.F32_add(base.F32_sub(b,b1),b2)
return
}
func Fn32901(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,bB,b,bC,ak,bD,bE,bF,bG,J,bH,bI,bJ,bK,q,al int32
var bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,am,bY,bZ int32
var b0,b1,an,j,k,l,K,d,e,ao,v,b2,T,ap,aq,U int32
var b3,V,ar,b4,as,at,L,au,b5,b6,av,b7,w,N,W,X int32
var x,aw,ax,ay,b8,az,aA,Y,aB,aC,aD,b9,ca,aE,cb,y int32
var O,Z,aF,aG,aH,aa,cc,aI,cd,P,aJ,ce,cf,aK,aL,aM int32
var cg,ch,ci,aN,cj,ck,cl,cm,ab,aO,cn,co,cp,cq,ac,Q int32
var aP,cr,cs,ct,cu,cv,cw,aQ,cx,aR,cy,z,ad,cz,ae,aS int32
var cA,cB,cC,A,cD,cE,cF,aT,cG,aU,B,af,cH,ag,aV,cI int32
var cJ,cK,f,cL,R,cM,C,cN,cO,cP,aW,cQ,S,cR,r,aX int32
var g,cS,cT,cU,cV,cW,cX,cY,cZ,c0,aY,c1,aZ,a0,c2,D int32
var a1,c3,c4,a2,c5,ah,a3,c6,c7,c8,c9,da,n,a4,db,dc int32
var dd,de,df,dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq,a5,dr int32
var ds,dt,du,a6,dv,a7,a8,dw,dx,dy,dz,dA,E,F,s,a9 int32
var h,dB,dC,dD,dE,dF,dG,dH,dI,dJ,ba,dK,bb,bc,dL,G int32
var bd,dM,dN,be,dO,ai,bf,dP,dQ,dR,dS,dT,o,bg,dU,dV int32
var dW,dX,dY,dZ,d0,d1,d2,d3,d4,d5,d6,d7,d8,d9,bh,ea int32
var eb,ec,ed,bi,ee,bj,bk,ef,eg,eh,ei,ej,t,H,u,bl int32
var i,ek,el,em,en,eo,ep,eq,er,es,bm,et,bn,bo,eu,I int32
var bp,ev,ew,bq,ex,aj,br,ey,ez,eA,eB,eC,p,bs,eD,eE int32
var eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO,eP,eQ,eR,eS,bt,eT int32
var eU,eV,eW,bu,bv,bw,eX,bx,eY,eZ,e0,e1,e2,by,bz,bA int32
var e3,e4,e5,e6,e7 int32
_,_,_,_=b5,b9,ce,cO
c=0
bB=m.G0
b=bB-160
m.G0=b
bC= *_i32(a,uint32(l4))
if c<bC{goto e
}
ak= *_i32(a,uint32(l0)+940)
if 3<uint32(ak){j=c
k=c
l=c
goto b
}
if ak==1{j=c
k=c
l=c
goto b
}
bD= *_i32(a,uint32(l2)+180)
bE= *_i32(a,uint32(l3)+180)
bF=Fn32573(m,bD,bE)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF==0{j=c
k=c
l=c
goto b
}
J=1
bH= *_i32(a,uint32(l2)+184)
bI= *_i32(a,uint32(l3)+184)
bJ=Fn32573(m,bH,bI)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ==0{j=c
k=c
l=J
goto b
}
q= *_i32(a,uint32(l2)+184)
al= *_i32(a,uint32(l0)+940)
switch al{case 0:goto p
default:am=al
case 2:goto q
}
r:if am==3{goto s
}
an=c
t:j=an
k=1
l=J
b:K=0
*_i32(a,uint32(b)+144)=K
*_i32(a,uint32(b)+140)=K
d=l1+4
e=l0+948
ao=int32(*_u16(a,uint32(e)+8))
v=base.I32_extend16_s(ao)
if ao&17!=0{T=K
goto f
}
if v&2!=0{T=l0+958
goto f
}
b2= *_i32(a,uint32(e)+20)
T=b2
f:ap= *_i32(a,uint32(e)+12)
aq=v>>5
if v<0{goto u
}
U=aq
v:if U!=0{goto w
}
x: *_i32(a,uint32(l4))=5
aM=0
y:cg= *_i32(a,uint32(l4))
if 0<cg{goto e
}
ch= *_i32(a,uint32(b)+140)
ci= *_i32(a,uint32(b)+144)
if j==0{goto z
}
ab=K
A:if k==0{goto B
}
ac=ab
C:Q=aM-(ci+ch)
if l==0{goto D
}
if ac==0{f=Q
goto c
}
E:cv= *_i32(a,uint32(l1)+128)
cw= *_i32(a,uint32(l1)+8)
aQ=l1+8
cx=int32(*_u8(a,uint32(l1)+4))
if cx!=0{goto F
}
aR=aQ
G:cy= *_i32(a,uint32(b)+144)
z=int32(*_u16(a,uint32(cv<<1+aR+cy<<1)))
ad=0
if z<ad{ae=ad
goto g
}
if uint32(z)<=255{goto H
}
if 27<uint32(z-8206){ae=ad
goto g
}
ae=base.B2i32(uint32(z-8232)<4294967272)
g:aS=ae
I:if aS==0{goto J
}
A=Q
K:cD= *_i32(a,uint32(l1)+128)
cE= *_i32(a,uint32(l1)+8)
cF=int32(*_u8(a,uint32(l1)+4))
if cF!=0{goto L
}
aT=aQ
M:cG= *_i32(a,uint32(b)+144)
aU=1
B=int32(*_u16(a,uint32(cD<<1+aT+cG<<(uint(aU)%32)+A<<(uint(aU)%32)-2)))
af=0
if B<af{ag=af
goto h
}
if uint32(B)<=255{goto N
}
if 27<uint32(B-8206){ag=af
goto h
}
ag=base.B2i32(uint32(B-8232)<4294967272)
h:aV=ag
O:if aV!=0{f=A
goto c
}
cI= *_i32(a,uint32(b)+144)
cJ=Fn32075(m,d,cI+A,32,0,l4)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
f=cJ+A
c:cL= *_i32(a,uint32(b)+144)
R=Fn32494(m,l2+4,l1+288,d,cL,l4)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
C=b+8
*_i64(a,uint32(C)+124)=20
cN=0
*_u8(a,uint32(C))=uint8(cN)
cO=Fn32494(m,l3+4,l1+352,C,0,l4)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
aW=f+R
cQ= *_i32(a,uint32(b)+144)
S=Fn32080(m,d,aW+cQ,C,l4)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
r= *_i32(a,uint32(l2)+188)
if j!=0{goto P
}
a5= *_i32(a,uint32(b)+144)
dr= *_i32(a,uint32(r))
ds= *_i32(a,uint32(dr)+8)
dt=m.T0[ds].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,r,d,a5,a5+R,l4)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
a6= *_i32(a,uint32(l3)+188)
dv= *_i32(a,uint32(b)+144)
a7=dt+R
a8=dv+(a7+f)
dw= *_i32(a,uint32(b)+140)
dx= *_i32(a,uint32(a6))
dy= *_i32(a,uint32(dx)+8)
dz=m.T0[dy].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,a6,d,a8,a8+(dw+S),l4)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
E=a7
F=dz+S
Q:s= *_i32(a,uint32(l2)+184)
if k!=0{goto R
}
bh= *_i32(a,uint32(b)+144)
ea= *_i32(a,uint32(s))
eb= *_i32(a,uint32(ea)+8)
ec=m.T0[eb].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,s,d,bh,bh+E,l4)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
bi= *_i32(a,uint32(l3)+184)
ee= *_i32(a,uint32(b)+144)
bj=ec+E
bk=ee+(bj+f)
ef= *_i32(a,uint32(b)+140)
eg= *_i32(a,uint32(bi))
eh= *_i32(a,uint32(eg)+8)
ei=m.T0[eh].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,bi,d,bk,bk+(ef+F),l4)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
t=bj
H=ei+F
S:u= *_i32(a,uint32(l2)+180)
if l!=0{goto T
}
bt= *_i32(a,uint32(b)+144)
eT= *_i32(a,uint32(u))
eU= *_i32(a,uint32(eT)+8)
eV=m.T0[eU].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,u,d,bt,bt+t,l4)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
bu= *_i32(a,uint32(l3)+180)
bv=eV+t
bw=bv+f
eX= *_i32(a,uint32(b)+144)
bx=bw+eX
eY= *_i32(a,uint32(b)+140)
eZ= *_i32(a,uint32(bu))
e0= *_i32(a,uint32(eZ)+8)
e1=m.T0[e0].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,bu,d,bx,bx+(eY+H),l4)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
by=bw
bz=bv
bA=e1+H
U:e3= *_i32(a,uint32(b)+144)
Fn32096(m,l1,4098,0,e3,bz,l4)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
e5= *_i32(a,uint32(b)+144)
Fn32096(m,l1,4098,1,by+e5,bA,l4)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
Fn32069(m,C)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
e:m.G0=b+160
return
a:return
d:bX= *_i32(a,uint32(l0)+940)
am=bX
goto r
p:bT= *_i32(a,uint32(q))
bU= *_i32(a,uint32(bT)+16)
bV=m.T0[bU].(func(*base.Module,int32)int32)(m,q)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if 2<=bV{goto d
}
j=c
k=c
l=J
goto b
q:bL= *_i32(a,uint32(q))
bM= *_i32(a,uint32(bL)+24)
bN=m.T0[bM].(func(*base.Module,int32,int32)int32)(m,q,39)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN!=0{goto d
}
bP= *_i32(a,uint32(q))
bQ= *_i32(a,uint32(bP)+24)
bR=m.T0[bQ].(func(*base.Module,int32,int32)int32)(m,q,40)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR!=0{goto d
}
j=c
k=c
l=J
goto b
s:bY= *_i32(a,uint32(l2)+188)
bZ= *_i32(a,uint32(l3)+188)
b0=Fn32573(m,bY,bZ)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
an=b0
goto t
V:V=l0+952
if U!=1{goto W
}
L=65535
X:au=0
b5=Fn32078(m,d,au,V,2,L-254,au,l4)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
av=int32(*_i16(a,uint32(e)+8))
b7= *_i32(a,uint32(e)+12)
w=L-253
N=av
W=b7
X=av>>5
x=L-256
Y:if N<0{goto Z
}
aw=X
aa:if uint32(aw)<=uint32(w){goto ab
}
ax=1
ay=w+ax
b8= *_i32(a,uint32(e)+20)
if N&2!=0{goto ac
}
az=b8
ad:aA=int32(*_u16(a,uint32(w<<(uint(ax)%32)+az)))
if uint32(aA)<256{y=ay
O=x
Z=N
aF=W
aG=X
goto ae
}
Y=ay
aB=aA
af:aC=aB-256
aD=aC+Y
b9=Fn32078(m,d,x,V,Y,aD,0,l4)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
aE=int32(*_i16(a,uint32(e)+8))
cb= *_i32(a,uint32(e)+12)
y=aD+1
O=x+aC
Z=aE
aF=cb
aG=aE>>5
ae:aH=0
if Z<aH{goto ag
}
aa=aG
ah:if aa!=y{goto ai
}
aK=O
aL=aH
aj: *_i32(a,uint32(b+144))=x
*_i32(a,uint32(b+140))=aL
aM=aK
goto y
u:U=ap
goto v
w:b3=int32(*_u16(a,uint32(T)))
if b3==2{goto V
}
goto x
W:ar=2
b4= *_i32(a,uint32(e)+20)
if v&ar!=0{goto ak
}
as=b4
al:at=int32(*_u16(a,uint32(as)+2))
if uint32(at)<256{w=ar
N=v
W=ap
X=aq
x=0
goto Y
}
L=at
goto X
ak:as=l0+958
goto al
Z:aw=W
goto aa
ab:Y=w+1
aB=65535
goto af
ac:az=l0+958
goto ad
ag:aa=aF
goto ah
ai:if uint32(y)<uint32(aa){goto am
}
P=65279
an:aJ=y+1
ce=Fn32078(m,d,O,V,aJ,aJ+P,0,l4)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
aK=O+P
aL=P
goto aj
am:cc= *_i32(a,uint32(e)+20)
if Z&2!=0{goto ao
}
aI=cc
ap:cd=int32(*_u16(a,uint32(y<<1+aI)))
P=cd-256
goto an
ao:aI=l0+958
goto ap
z:aN= *_i32(a,uint32(l2)+188)
cj= *_i32(a,uint32(aN))
ck= *_i32(a,uint32(cj)+16)
cl=m.T0[ck].(func(*base.Module,int32)int32)(m,aN)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
ab=base.B2i32(0<cl)
goto A
B:aO= *_i32(a,uint32(l2)+184)
cn= *_i32(a,uint32(aO))
co= *_i32(a,uint32(cn)+16)
cp=m.T0[co].(func(*base.Module,int32)int32)(m,aO)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
ac=ab|base.B2i32(0<cp)
goto C
D:aP= *_i32(a,uint32(l2)+180)
cr= *_i32(a,uint32(aP))
cs= *_i32(a,uint32(cr)+16)
ct=m.T0[cs].(func(*base.Module,int32)int32)(m,aP)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if ac|base.B2i32(0<ct)!=0{goto E
}
f=Q
goto c
F:aR=cw
goto G
H:cz=int32(*_u8(a,uint32(z)+uint32(_consts[124])))
aS=int32(uint32(cz)>>2)&1
goto I
J:cA= *_i32(a,uint32(b)+144)
cB=Fn32075(m,d,cA,32,0,l4)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
A=cB+Q
goto K
L:aT=cE
goto M
N:cH=int32(*_u8(a,uint32(B)+uint32(_consts[124])))
aV=int32(uint32(cH)>>2)&1
goto O
P:aX= *_i32(a,uint32(l3)+188)
g=b+148
*_i32(a,uint32(g))=0
cS= *_i32(a,uint32(r))
cT= *_i32(a,uint32(cS)+28)
m.T0[cT].(func(*base.Module,int32,int32))(m,r,g)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV= *_i32(a,uint32(g))
if cV==0{n=r
goto i
}
cW= *_i32(a,uint32(g)+8)
cX= *_i32(a,uint32(aX))
cY= *_i32(a,uint32(cX)+28)
m.T0[cY].(func(*base.Module,int32,int32))(m,aX,g)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0= *_i32(a,uint32(g))
if c0==0{n=r
goto i
}
aY=l0+1480
c1= *_i32(a,uint32(g)+8)
aZ=5
a0= *_i32(a,uint32(aY)+48)
if a0<=0{ah=aZ
goto j
}
c2= *_i32(a,uint32(aY))
D=c2
a1=a0
aq:c3= *_i32(a,uint32(D))
if cW==c3{goto ar
}
as:a2=a1-1
if a2!=0{D=D+12
a1=a2
goto aq
}
ah=aZ
j:a3= *_i32(a,uint32(g))
c6= *_i32(a,uint32(g)+4)
c7= *_i32(a,uint32(a3))
c8= *_i32(a,uint32(c7)+8)
c9=m.T0[c8].(func(*base.Module,int32,int32,int32)int32)(m,a3,c6,ah)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
n=c9
i:a4= *_i32(a,uint32(b)+144)
db= *_i32(a,uint32(b)+140)
dc= *_i32(a,uint32(n))
dd= *_i32(a,uint32(dc)+8)
de=m.T0[dd].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,n,d,a4,db+(a4+(S+aW)),l4)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg= *_i32(a,uint32(b)+140)
*_i32(a,uint32(b)+140)=de+dg
dh= *_i32(a,uint32(n))
di= *_i32(a,uint32(dh)+12)
dj=m.T0[di].(func(*base.Module,int32)int32)(m,n)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
dl= *_i32(a,uint32(b)+144)
*_i32(a,uint32(b)+144)=dj+dl
dm= *_i32(a,uint32(n))
dn= *_i32(a,uint32(dm)+12)
do=m.T0[dn].(func(*base.Module,int32)int32)(m,n)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq= *_i32(a,uint32(b)+140)
*_i32(a,uint32(b)+140)=dq-do
E=R
F=S
goto Q
at:c5= *_i32(a,uint32(D+8))
ah=c5
goto j
ar:c4= *_i32(a,uint32(D+4))
if c4==c1{goto at
}
goto as
R:a9= *_i32(a,uint32(l3)+184)
h=b+148
*_i32(a,uint32(h))=0
dB= *_i32(a,uint32(s))
dC= *_i32(a,uint32(dB)+28)
m.T0[dC].(func(*base.Module,int32,int32))(m,s,h)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE= *_i32(a,uint32(h))
if dE==0{o=s
goto k
}
dF= *_i32(a,uint32(h)+8)
dG= *_i32(a,uint32(a9))
dH= *_i32(a,uint32(dG)+28)
m.T0[dH].(func(*base.Module,int32,int32))(m,a9,h)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
dJ= *_i32(a,uint32(h))
if dJ==0{o=s
goto k
}
ba=l0+1480
dK= *_i32(a,uint32(h)+8)
bb=5
bc= *_i32(a,uint32(ba)+48)
if bc<=0{ai=bb
goto l
}
dL= *_i32(a,uint32(ba))
G=dL
bd=bc
au:dM= *_i32(a,uint32(G))
if dF==dM{goto av
}
aw:be=bd-1
if be!=0{G=G+12
bd=be
goto au
}
ai=bb
l:bf= *_i32(a,uint32(h))
dP= *_i32(a,uint32(h)+4)
dQ= *_i32(a,uint32(bf))
dR= *_i32(a,uint32(dQ)+8)
dS=m.T0[dR].(func(*base.Module,int32,int32,int32)int32)(m,bf,dP,ai)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
o=dS
k:bg= *_i32(a,uint32(b)+144)
dU= *_i32(a,uint32(b)+140)
dV= *_i32(a,uint32(o))
dW= *_i32(a,uint32(dV)+8)
dX=m.T0[dW].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,o,d,bg,dU+(bg+(f+F+E)),l4)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
dZ= *_i32(a,uint32(b)+140)
*_i32(a,uint32(b)+140)=dX+dZ
d0= *_i32(a,uint32(o))
d1= *_i32(a,uint32(d0)+12)
d2=m.T0[d1].(func(*base.Module,int32)int32)(m,o)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
d4= *_i32(a,uint32(b)+144)
*_i32(a,uint32(b)+144)=d2+d4
d5= *_i32(a,uint32(o))
d6= *_i32(a,uint32(d5)+12)
d7=m.T0[d6].(func(*base.Module,int32)int32)(m,o)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
d9= *_i32(a,uint32(b)+140)
*_i32(a,uint32(b)+140)=d9-d7
t=E
H=F
goto S
ax:dO= *_i32(a,uint32(G+8))
ai=dO
goto l
av:dN= *_i32(a,uint32(G+4))
if dN==dK{goto ax
}
goto aw
T:bl= *_i32(a,uint32(l3)+180)
i=b+148
*_i32(a,uint32(i))=0
ek= *_i32(a,uint32(u))
el= *_i32(a,uint32(ek)+28)
m.T0[el].(func(*base.Module,int32,int32))(m,u,i)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
en= *_i32(a,uint32(i))
if en==0{p=u
goto m
}
eo= *_i32(a,uint32(i)+8)
ep= *_i32(a,uint32(bl))
eq= *_i32(a,uint32(ep)+28)
m.T0[eq].(func(*base.Module,int32,int32))(m,bl,i)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
es= *_i32(a,uint32(i))
if es==0{p=u
goto m
}
bm=l0+1480
et= *_i32(a,uint32(i)+8)
bn=5
bo= *_i32(a,uint32(bm)+48)
if bo<=0{aj=bn
goto n
}
eu= *_i32(a,uint32(bm))
I=eu
bp=bo
ay:ev= *_i32(a,uint32(I))
if eo==ev{goto az
}
o:bq=bp-1
if bq!=0{I=I+12
bp=bq
goto ay
}
aj=bn
n:br= *_i32(a,uint32(i))
ey= *_i32(a,uint32(i)+4)
ez= *_i32(a,uint32(br))
eA= *_i32(a,uint32(ez)+8)
eB=m.T0[eA].(func(*base.Module,int32,int32,int32)int32)(m,br,ey,aj)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
p=eB
m:bs= *_i32(a,uint32(b)+144)
eD= *_i32(a,uint32(b)+140)
eE= *_i32(a,uint32(p))
eF= *_i32(a,uint32(eE)+8)
eG=m.T0[eF].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,p,d,bs,eD+(bs+(f+H+t)),l4)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
eI= *_i32(a,uint32(b)+140)
*_i32(a,uint32(b)+140)=eG+eI
eJ= *_i32(a,uint32(p))
eK= *_i32(a,uint32(eJ)+12)
eL=m.T0[eK].(func(*base.Module,int32)int32)(m,p)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN= *_i32(a,uint32(b)+144)
*_i32(a,uint32(b)+144)=eL+eN
eO= *_i32(a,uint32(p))
eP= *_i32(a,uint32(eO)+12)
eQ=m.T0[eP].(func(*base.Module,int32)int32)(m,p)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
eS= *_i32(a,uint32(b)+140)
*_i32(a,uint32(b)+140)=eS-eQ
by=f+t
bz=t
bA=H
goto U
aA:ex= *_i32(a,uint32(I+8))
aj=ex
goto n
az:ew= *_i32(a,uint32(I+4))
if ew==et{goto aA
}
goto o
goto o
}
func Fn33568(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,bU,f,bV,F,bW,bX,av,bY,bZ,e,c,b0,k,aw,ax int32
var d,b1,b2,ay,az,b3,b4,aA,aB,b5,G,b6,aC,H,aD,I int32
var aE,b7,aF,J,aG,b8,b9,aH,aI,ca,cb,aJ,aK,cc,K,cd int32
var aL,L,aM,N,aN,aO,O,aP,ce,cf,aQ,aR,cg,ch,aS,aT int32
var ci,P,cj,aU,Q,aV,R,aW,ck,aX,S,aY,cl,cm,aZ,a0 int32
var cn,co,a1,a2,cp,T,cq,a3,U,a4,V,W,cr,a5,X,a6 int32
var cs,ct,cu,cv,cw,cx,a7,a8,cy,cz,a9,ba,cA,Y,cB,Z int32
var bb,bc,aa,bd,cC,cD,cE,cF,cG,cH,cI,cJ,be,cK,bf,bg int32
var ab,ac,cL,cM,bh,cN,bi,bj,ad,i,bk,g,j,cO,t,cP int32
var cQ,cR,cS,cT,l,u,bl,cU,cV,n,bm,v,cW,w,cX,ae int32
var x,af,bn,y,cY,bo,cZ,bp,c0,z,c1,bq,br,c2,c3,bs int32
var bt,c4,ag,c5,bu,ah,bv,h,c6,c7,c8,bw,c9,A,da,db int32
var dc,dd,de,df,dg,dh,di,dj,dk,bx,b,dl,ai,dm,o,by int32
var bz,dn,bA,do,dp,q,bB,aj,bC,ak,B,al,dq,bD,bE,dr int32
var ds,dt,C,bF,du,bG,bH,D,bI,dv,dw,r,bJ,am,dx,an int32
var ao,dy,bK,dz,bL,dA,dB,ap,dC,bM,dD,dE,dF,bN,aq,dG int32
var dH,dI,dJ,dK,dL,dM,dN,dO,E,dP,p,dQ,dR,ar,dS,dT int32
var dU,as,dV,bO int32
var at,bP,au,bQ,bR,bS,dW,bT int64
_,_,_,_,_,_,_,_,_,_=b1,b8,ce,cl,cw,cI,cL,cZ,dG,dJ
s=0
bU=m.G0
f=bU-112
m.G0=f
bV= *_i32(a,uint32(l1))
if bV<=s{goto H
}
bO=s
I:m.G0=f+112
return bO
H:base.MemoryFill(m,f,int32(0),int32(112))
F=Fn33582(m,l0,f,l1)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX= *_i32(a,uint32(l1))
if 0<bX{p=s
goto h
}
av=Fn34278(m,160)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if av!=0{goto J
}
*_i32(a,uint32(l1))=7
p=s
h:Fn35641(m,F)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
dR= *_i32(a,uint32(l1))
if dR<=0{goto K
}
ar=0
if p==ar{as=ar
goto i
}
dS= *_i32(a,uint32(p))
dT= *_i32(a,uint32(dS)+4)
m.T0[dT].(func(*base.Module,int32))(m,p)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
as=ar
i:Fn35641(m,f)
a=m.M
dV=m.ExcPending
if dV==0{bO=as
goto I
}
a:return 0
J:bZ=m.G0
e=bZ-256
m.G0=e
c=Fn32917(m,av,l0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
at=0
*_i64(a,uint32(c)+144)=at
k=0
*_i32(a,uint32(c)+152)=k
*_i32(a,uint32(c)+148)=k
*_u16(a,uint32(c)+140)=uint16(k)
*_i64(a,uint32(c)+132)=at
*_i64(a,uint32(c)+120)=at
*_i32(a,uint32(c)+100)=k
*_i32(a,uint32(c))=25866456
*_u16(a,uint32(c)+128)=uint16(k)
aw= *_i32(a,uint32(l1))
if f!=0{goto L
}
ax=k
M:if ax==0{goto N
}
if 0<aw{goto f
}
d=e+140
base.MemoryFill(m,d,int32(0),int32(112))
b1=Fn35666(m,f,9407497,d,l1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
ay=e+252
az=0
if l1!=0{goto O
}
P:I=0
j: *_i32(a,uint32(c)+76)=I
aE= *_i32(a,uint32(e)+252)
b7=int32(uint32(aE)>>1)
*_u16(a,uint32(c)+68)=uint16(b7)
aF= *_i32(a,uint32(l1))
if aF==2{goto Q
}
if 0<aF{goto k
}
if aE&-32767==0{goto k
}
aG=3
R: *_i32(a,uint32(l1))=aG
k:b8=Fn35666(m,f,8566029,d,l1)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
aH=e+252
aI=0
if l1!=0{goto S
}
T:N=0
l: *_i32(a,uint32(c)+80)=N
aN= *_i32(a,uint32(e)+252)
*_u16(a,uint32(c)+70)=uint16(aN)
aO= *_i32(a,uint32(l1))
if aO==2{goto U
}
if 0<aO{goto m
}
if uint32(aN)<32768{goto m
}
aP=3
V: *_i32(a,uint32(l1))=aP
m:ce=Fn35666(m,f,9407325,d,l1)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
aQ=e+252
aR=0
if l1!=0{goto W
}
X:R=0
n: *_i32(a,uint32(c)+84)=R
aW= *_i32(a,uint32(e)+252)
ck=int32(uint32(aW)>>1)
*_u16(a,uint32(c)+72)=uint16(ck)
aX= *_i32(a,uint32(l1))
if aX==2{goto Y
}
if 0<aX{goto o
}
if aW&-32767==0{goto o
}
aY=3
Z: *_i32(a,uint32(l1))=aY
o:cl=Fn35666(m,f,8541978,d,l1)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
aZ=e+252
a0=0
if l1!=0{goto aa
}
ab:V=0
p: *_i32(a,uint32(c)+92)=V
W= *_i32(a,uint32(e)+252)
cr= *_i32(a,uint32(l1))
if 0<cr{X=1
goto q
}
if uint32(W-2)<=32764{goto ac
}
ad: *_i32(a,uint32(l1))=3
X=1
q:a6=0
*_i32(a,uint32(c)+96)=a6
cs=W<<16>>17
*_u16(a,uint32(c)+88)=uint16(cs)
ct=int32(*_u16(a,uint32(c)+72))
cu=int32(*_u16(a,uint32(c)+70))
cv=int32(*_u16(a,uint32(c)+68))
if a6<base.I32_extend16_s(ct+(cu+cv)){goto ae
}
if X!=0{goto c
}
af:cG=Fn35668(m,f,8941654,e+252,l1)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI=Fn35666(m,f,8437026,d,l1)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
be= -1
if l1==0{ab=be
goto r
}
cK= *_i32(a,uint32(l1))
if 0<cK{ab=be
goto r
}
if d==0{goto ag
}
bf= *_i32(a,uint32(d)+88)
if bf&-268435456!=1879048192{goto ah
}
bg=4
ab=bf<<(uint(bg)%32)>>(uint(bg)%32)
r:ac=ab
s:cL=Fn35666(m,f,8684184,d,l1)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
bh= -1
if l1==0{ad=bh
goto t
}
cN= *_i32(a,uint32(l1))
if 0<cN{ad=bh
goto t
}
if d==0{goto ai
}
bi= *_i32(a,uint32(d)+88)
if bi&-268435456!=1879048192{goto aj
}
bj=4
ad=bi<<(uint(bj)%32)>>(uint(bj)%32)
t:i=ad
u:bk= *_i32(a,uint32(l1))
if bk<=0{goto ak
}
if bk!=2{goto c
}
*_i32(a,uint32(l1))=0
c:dL=Fn34194(m,l0,l1)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
*_i32(a,uint32(c)+116)=dL
Fn35641(m,d)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
dO= *_i32(a,uint32(l1))
if dO<=0{goto al
}
f:E=0
*_u16(a,uint32(c)+72)=uint16(E)
*_i32(a,uint32(c)+116)=E
*_i32(a,uint32(c)+84)=E
*_i32(a,uint32(c)+68)=E
bT=0
*_i64(a,uint32(c)+76)=bT
*_i64(a,uint32(c)+96)=bT
*_i32(a,uint32(c)+92)=25866440
dP=1
*_u16(a,uint32(c)+88)=uint16(dP)
al:m.G0=e+256
p=c
goto h
L:ax=F
goto M
N:if 0<aw{goto f
}
*_i32(a,uint32(l1))=1
goto f
O:b3= *_i32(a,uint32(l1))
if 0<b3{I=az
goto j
}
if d!=0{goto am
}
aD=1
an: *_i32(a,uint32(l1))=aD
goto P
am:b4= *_i32(a,uint32(d)+4)
aA= *_i32(a,uint32(d)+88)
if aA&-268435456== -536870912{goto ao
}
aC=0
H=az
ap:if ay!=0{goto aq
}
ar:if H!=0{I=H
goto j
}
aD=17
goto an
ao:aB=aA&268435455
if aB!=0{goto as
}
G=26272376
at:b6= *_i32(a,uint32(G))
aC=b6
H=G+4
goto ap
as:b5= *_i32(a,uint32(b4+20)+4)
G=b5+aB<<2
goto at
aq: *_i32(a,uint32(ay))=aC
goto ar
Q:J=0
*_u16(a,uint32(c)+68)=uint16(J)
*_i32(a,uint32(c)+76)=J
aG=J
goto R
S:ca= *_i32(a,uint32(l1))
if 0<ca{N=aI
goto l
}
if d!=0{goto au
}
aM=1
av: *_i32(a,uint32(l1))=aM
goto T
au:cb= *_i32(a,uint32(d)+4)
aJ= *_i32(a,uint32(d)+88)
if aJ&-268435456== -536870912{goto aw
}
aL=0
L=aI
ax:if aH!=0{goto ay
}
az:if L!=0{N=L
goto l
}
aM=17
goto av
aw:aK=aJ&268435455
if aK!=0{goto aA
}
K=26272376
aB:cd= *_i32(a,uint32(K))
aL=cd
L=K+4
goto ax
aA:cc= *_i32(a,uint32(cb+20)+4)
K=cc+aK<<2
goto aB
ay: *_i32(a,uint32(aH))=aL
goto az
U:O=0
*_u16(a,uint32(c)+70)=uint16(O)
*_i32(a,uint32(c)+80)=O
aP=O
goto V
W:cg= *_i32(a,uint32(l1))
if 0<cg{R=aR
goto n
}
if d!=0{goto aC
}
aV=1
aD: *_i32(a,uint32(l1))=aV
goto X
aC:ch= *_i32(a,uint32(d)+4)
aS= *_i32(a,uint32(d)+88)
if aS&-268435456== -536870912{goto aE
}
aU=0
Q=aR
aF:if aQ!=0{goto aG
}
aH:if Q!=0{R=Q
goto n
}
aV=17
goto aD
aE:aT=aS&268435455
if aT!=0{goto aI
}
P=26272376
aJ:cj= *_i32(a,uint32(P))
aU=cj
Q=P+4
goto aF
aI:ci= *_i32(a,uint32(ch+20)+4)
P=ci+aT<<2
goto aJ
aG: *_i32(a,uint32(aQ))=aU
goto aH
Y:S=0
*_u16(a,uint32(c)+72)=uint16(S)
*_i32(a,uint32(c)+84)=S
aY=S
goto Z
aa:cn= *_i32(a,uint32(l1))
if 0<cn{V=a0
goto p
}
if d!=0{goto aK
}
a4=1
aL: *_i32(a,uint32(l1))=a4
goto ab
aK:co= *_i32(a,uint32(d)+4)
a1= *_i32(a,uint32(d)+88)
if a1&-268435456== -536870912{goto aM
}
a3=0
U=a0
aN:if aZ!=0{goto aO
}
aP:if U!=0{V=U
goto p
}
a4=17
goto aL
aM:a2=a1&268435455
if a2!=0{goto aQ
}
T=26272376
aR:cq= *_i32(a,uint32(T))
a3=cq
U=T+4
goto aN
aQ:cp= *_i32(a,uint32(co+20)+4)
T=cp+a2<<2
goto aR
aO: *_i32(a,uint32(aZ))=a3
goto aP
ac:a5=0
if W&1==a5{X=a5
goto q
}
goto ad
ae:cw=Fn35666(m,f,8696154,d,l1)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
a7=e+252
a8=0
if l1!=0{goto aS
}
aT:aa=0
v: *_i32(a,uint32(c)+96)=aa
bd= *_i32(a,uint32(l1))
if bd==2{goto aU
}
if 0<bd{goto c
}
cC= *_i32(a,uint32(e)+252)
cD=int32(*_u16(a,uint32(c)+72))
cE=int32(*_u16(a,uint32(c)+70))
cF=int32(*_u16(a,uint32(c)+68))
if cC==base.I32_extend16_s(cD+(cE+cF)){goto af
}
*_i32(a,uint32(l1))=3
goto c
aS:cy= *_i32(a,uint32(l1))
if 0<cy{aa=a8
goto v
}
if d!=0{goto aV
}
bc=1
aW: *_i32(a,uint32(l1))=bc
goto aT
aV:cz= *_i32(a,uint32(d)+4)
a9= *_i32(a,uint32(d)+88)
if a9&-268435456==268435456{goto aX
}
Z=0
bb=a8
aY:if a7!=0{goto aZ
}
a0:if Z!=0{aa=Z
goto v
}
bc=17
goto aW
aX:ba=a9&268435455
if ba!=0{goto a1
}
Y=26272376
a2:cB= *_i32(a,uint32(Y))
Z=Y+4
bb=cB
goto aY
a1:cA= *_i32(a,uint32(cz+20)+4)
Y=cA+ba<<2
goto a2
aZ: *_i32(a,uint32(a7))=bb
goto a0
aU: *_i32(a,uint32(l1))=3
goto c
ag: *_i32(a,uint32(l1))=1
ac= -1
goto s
ah: *_i32(a,uint32(l1))=17
ac= -1
goto s
ai: *_i32(a,uint32(l1))=1
i= -1
goto u
aj: *_i32(a,uint32(l1))=17
i= -1
goto u
ak: *_i32(a,uint32(e)+72)=cG
g=e+76
j= *_i32(a,uint32(e)+252)
cO=8
*_u16(a,uint32(g)+4)=uint16(cO)
*_i32(a,uint32(g))=26254004
t= *_i32(a,uint32(e+72))
if t==0{goto a3
}
if j< -1{goto g
}
if 0&base.B2i32(j== -1)!=0{goto g
}
if j== -1{goto a4
}
cQ=int32(*_u16(a,uint32(t+j<<1)))
if cQ!=0{goto g
}
l=j
u=8
w:if l<=1023{goto a5
}
*_i32(a,uint32(g)+8)=l
bl=u| -32
a6: *_i32(a,uint32(g)+16)=t
*_u16(a,uint32(g)+4)=uint16(bl)
*_i32(a,uint32(g)+12)=l+1
x:cU= *_i32(a,uint32(e)+72)
*_i32(a,uint32(e)+4)=cU
cV=m.G0
n=cV+ -64
m.G0=n
bm=0
v=63
cW=m.G0
w=cW-16
m.G0=w
if n==0{goto a7
}
cX= *_i32(a,uint32(g)+8)
ae=int32(*_i16(a,uint32(g)+4))
if ae<0{goto a8
}
x=ae>>5
a9:if bm<x{goto ba
}
af=x
bb:bn=x-af
if v<bn{goto bc
}
y=bn
bd:if y<=v{goto be
}
bf: *_i32(a,uint32(w)+12)=0
cZ=Fn35781(m,n,v,y,w+12)
a=m.M
a7:m.G0=w+16
bp=Fn35666(m,F,8591579,0,l1)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
z=Fn35666(m,bp,n,bp,l1)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
m.G0=n- -64
bq=e+252
br=0
if l1!=0{goto bg
}
bh:h=0
y:c6= *_i32(a,uint32(l1))
if 0<c6{goto z
}
c7= *_i32(a,uint32(e)+252)
if c7!=11{goto z
}
c8=2
*_u16(a,uint32(e)+12)=uint16(c8)
*_i32(a,uint32(e)+8)=26254004
bw=Fn34278(m,136)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if bw==0{goto bi
}
A=1000
da=int32(*_i8(a,uint32(h)))
db=int32(*_i8(a,uint32(h)+4))
dc=int32(*_i8(a,uint32(h)+8))
dd= *_i32(a,uint32(h)+12)
de= *_i32(a,uint32(h)+16)
df=int32(*_i8(a,uint32(h)+20))
dg=int32(*_i8(a,uint32(h)+24))
dh=int32(*_i8(a,uint32(h)+28))
di= *_i32(a,uint32(h)+32)
dj= *_i32(a,uint32(h)+36)
dk= *_i32(a,uint32(h)+40)
bx=dk*A
b=Fn32917(m,bw,e+8)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
bP=0
*_i64(a,uint32(b)+120)=bP
ai=0
*_u8(a,uint32(b)+116)=uint8(ai)
*_i32(a,uint32(b))=25881952
*_i64(a,uint32(b)+128)=bP
*_i32(a,uint32(b)+96)=ac*A
*_i32(a,uint32(b)+88)=di*A
*_u8(a,uint32(b)+86)=uint8(dh)
*_u8(a,uint32(b)+85)=uint8(dg)
*_u8(a,uint32(b)+84)=uint8(df)
*_i32(a,uint32(b)+76)=de
*_i32(a,uint32(b)+72)=dd*A
*_u8(a,uint32(b)+70)=uint8(dc)
*_u8(a,uint32(b)+69)=uint8(db)
*_u8(a,uint32(b)+68)=uint8(da)
*_i32(a,uint32(b)+112)=bx
*_i32(a,uint32(b)+80)=dj
*_i64(a,uint32(b)+104)=4294967297
*_i32(a,uint32(b)+92)=ai
dm= *_i32(a,uint32(l1))
if ai<dm{goto b
}
o=int32(*_i8(a,uint32(b)+69))
if o!=0{goto bj
}
dq=0
*_u8(a,uint32(b)+100)=uint8(dq)
b:ds= *_i32(a,uint32(l1))
if 0<ds{goto e
}
dt=int32(*_u8(a,uint32(b)+69))
if dt!=0{goto bk
}
bG=0
*_u8(a,uint32(b)+100)=uint8(bG)
bH=int32(*_u8(a,uint32(b)+85))
if bH==bG{goto e
}
D=bH
A:bI=int32(*_u8(a,uint32(b)+84))
if 11<uint32(bI){goto d
}
dv= *_i32(a,uint32(b)+88)
if 86400000<uint32(dv){goto d
}
dw= *_i32(a,uint32(b)+80)
if 2<uint32(dw){goto d
}
r=int32(*_i8(a,uint32(b)+86))
if r==0{goto bl
}
if 0<r{goto bm
}
bJ=0
am=bJ-r
*_u8(a,uint32(b)+86)=uint8(am)
if bJ<base.I32_extend8_s(D){an=am
ao=3
goto B
}
dx=0-D
*_u8(a,uint32(b)+85)=uint8(dx)
an=am
ao=4
B: *_i32(a,uint32(b)+108)=ao
if 7<base.I32_extend8_s(an){goto d
}
if r<=0{goto C
}
dy=int32(*_u8(a,uint32(b)+85))
if 245<=uint32((dy-6)&255){goto e
}
d: *_i32(a,uint32(l1))=1
e:if bx==0{goto bn
}
bo: *_i32(a,uint32(c)+112)=i
*_i32(a,uint32(c)+100)=b
au=base.I64_extend_i32_s(i)-1
bQ=au*365
if 0<i{goto bp
}
ap=0-i
dC=base.I32_div_u_s(ap,int32(400))
bM= -1
dD=base.I32_div_u_s(ap,int32(100))
bR=base.I64_extend_i32_s(1721422-int32(uint32(ap)>>2))+base.I64_extend_i32_s(dC^bM)+bQ
bS=base.I64_extend_i32_s(dD^bM)
bq:if i&3!=0{aq=0
goto D
}
dE=base.I32_rem_s(i,int32(100))
if dE!=0{aq=12
goto D
}
dF=base.I32_rem_s(i,int32(400))
if dF!=0{goto br
}
bN=12
bs:aq=bN
D:dW=int64(*_i16(a,uint32(aq<<1)+uint32(_consts[125])))
*_f64(a,uint32(c)+104)=base.F64_convert_i64_s((dW+(base.I64_extend_i32_s(int32(1))+bR-bS)-2440586)*86400000)
bt:dG=Fn35521(m,e+8)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
bu:Fn35641(m,z)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
dJ=Fn35521(m,g)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
goto c
a3:cP=2
*_u16(a,uint32(g)+4)=uint16(cP)
goto x
a4:if j!= -1{l=j
u=8
goto w
}
cS=Fn35766(m,t)
a=m.M
cT=int32(*_u16(a,uint32(g)+4))
l=cS
u=cT
goto w
g:cR=1
*_u16(a,uint32(g)+4)=uint16(cR)
*_i64(a,uint32(g)+12)=0
goto x
a5:bl=u&31|l<<5
goto a6
a8:x=cX
goto a9
ba:af=bm
goto bb
bc:y=v
goto bd
be:cY= *_i32(a,uint32(g)+16)
if ae&2!=0{goto bv
}
bo=cY
bw:Fn35272(m,af<<1+bo,n,y)
a=m.M
goto bf
bv:bo=e+82
goto bw
bg:c2= *_i32(a,uint32(l1))
if 0<c2{h=br
goto y
}
if z!=0{goto bx
}
bv=1
by: *_i32(a,uint32(l1))=bv
goto bh
bx:c3= *_i32(a,uint32(z)+4)
bs= *_i32(a,uint32(z)+88)
if bs&-268435456== -536870912{goto bz
}
bu=0
ah=br
bA:if bq!=0{goto bB
}
bC:if ah!=0{h=ah
goto y
}
bv=17
goto by
bz:bt=bs&268435455
if bt!=0{goto bD
}
ag=26272376
bE:c5= *_i32(a,uint32(ag))
bu=c5
ah=ag+4
goto bA
bD:c4= *_i32(a,uint32(c3+20)+4)
ag=c4+bt<<2
goto bE
bB: *_i32(a,uint32(bq))=bu
goto bC
z: *_i32(a,uint32(l1))=3
goto bu
bi: *_i32(a,uint32(l1))=7
*_i32(a,uint32(c)+100)=0
goto bt
E:bE=base.I32_extend8_s(bD)
if 0<bE{goto bF
}
bG: *_i32(a,uint32(l1))=1
goto b
bj:by=int32(*_u8(a,uint32(b)+85))
bz=0
*_u8(a,uint32(b)+100)=uint8(base.B2i32(by!=bz))
if by==bz{goto F
}
dn= *_i32(a,uint32(b)+112)
if dn!=0{goto F
}
*_i32(a,uint32(b)+112)=3600000
F:bA=int32(*_u8(a,uint32(b)+68))
if 12<=uint32(bA){goto bH
}
do= *_i32(a,uint32(b)+72)
if uint32(do)<=86400000{goto bI
}
bJ: *_i32(a,uint32(l1))=1
goto b
bH: *_i32(a,uint32(l1))=1
goto b
bK:q=int32(*_i8(a,uint32(b)+70))
if q==0{goto bL
}
if 0<q{goto bM
}
bB=0
aj=bB-q
*_u8(a,uint32(b)+70)=uint8(aj)
if bB<o{ak=aj
B=o
al=3
goto G
}
bC=0-o
*_u8(a,uint32(b)+69)=uint8(bC)
ak=aj
B=bC
al=4
G: *_i32(a,uint32(b)+104)=al
if 8<=base.I32_extend8_s(ak){goto bN
}
if q<=0{bD=B
goto E
}
if 244<uint32((B-6)&255){goto b
}
*_i32(a,uint32(l1))=1
goto b
bI:dp= *_i32(a,uint32(b)+76)
if uint32(dp)<3{goto bK
}
goto bJ
bL: *_i32(a,uint32(b)+104)=1
bD=o
goto E
bM:ak=q
B=o
al=2
goto G
bN: *_i32(a,uint32(l1))=1
goto b
bF:dr=int32(*_i8(a,uint32(bA)+uint32(_consts[126])))
if bE<=dr{goto b
}
goto bG
bk:C=int32(*_u8(a,uint32(b)+85))
bF=0
*_u8(a,uint32(b)+100)=uint8(base.B2i32(C!=bF))
if C==bF{goto e
}
du= *_i32(a,uint32(b)+112)
if du!=0{D=C
goto A
}
*_i32(a,uint32(b)+112)=3600000
D=C
goto A
C:bK=int32(*_i8(a,uint32(b)+85))
if bK<=0{goto d
}
dz=int32(*_i8(a,uint32(bI)+uint32(_consts[126])))
if bK<=dz{goto e
}
goto d
bl: *_i32(a,uint32(b)+108)=1
goto C
bm:an=r
ao=2
goto B
bn: *_i32(a,uint32(l1))=1
goto bo
bp:bL=base.I32_wrap_i64(au)
dA=base.I32_div_u_s(bL,int32(400))
dB=base.I32_div_u_s(bL,int32(100))
bR=base.I64_extend_i32_u(dA)+(bQ+int64(uint64(au)>>2)&1073741823)+1721423
bS=base.I64_extend_i32_u(dB)
goto bq
br:bN=0
goto bs
K:as=p
goto i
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
