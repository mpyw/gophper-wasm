//go:build !arm64 && !amd64

package p138
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p137"
"unsafe"
)
func Fn458(m*base.Module,l0 int32)int32{a:=m.M
var bz,aa,ab,aL,bA,G,aM,aN,H,bB,bC,ac,I,bD,J,K int32
var L,aO,bE,aP,aQ,ad,l,ae,n,af,bF,bG,ag,aR,aS,aT int32
var N,O,bH,bI,bJ,o,ah,p,z,bK,aU,aV,c,P,ai,bL int32
var aW,b,aj,ak,aX,bM,aY,Q,al,am,aZ,an,a0,a1,ao,q int32
var R,a2,bN,a3,a4,S,ap,aq,a5,ar,a6,a7,as,a8,at,au int32
var a9,A,bO,ba,bb,bc,d,T,bP,av,B,bd,r,bQ,s,bR int32
var U,be,bS,bf,bg,t,u,g,bT,aw,bU,C,bh,bV,bi,bj int32
var bW,j,bX,V,bk,ax,D,ay,az,aA,bl,bm,e,aB,v,aC int32
var bY,bZ,b0,bn,aD,h,f,b1,W,bo,b2,bp,bq,b3,w,i int32
var E,br,bs,aE,x,aF,y,aG,b4,b5,aH,bt,bu,bv,X,Y int32
var b6,b7,b8,aI,aJ,bw,Z,F,b9,aK,k,bx,by int32
bz=int32(*_u8(a,uint32(l0)+72))
if bz!=7{goto b
}
aa= *_i32(a,uint32(l0)+64)
ab= *_i32(a,uint32(aa)+20)
if ab==0{goto b
}
aL= *_i32(a,uint32(aa)+8)
bA= *_i32(a,uint32(aa)+16)
G=bA+(32-aL<<2&16)*ab
aM=ab
x:if aL&4!=0{goto y
}
H=G-32
bB=int32(*_u8(a,uint32(G-24)))
if bB!=12{goto z
}
bC= *_i32(a,uint32(H))
ac=H
I=bC
o:bD=int32(*_u8(a,uint32(I)+8))
if bD!=6{goto e
}
J= *_i32(a,uint32(I))
K=J+20
L= *_i32(a,uint32(J)+16)
aO=Fn37982(m,K,58,L)
a=m.M
if aO==0{goto b
}
bE=Fn37982(m,K,32,L)
a=m.M
if uint32(bE)<uint32(aO){goto b
}
if uint32(L)<13{goto e
}
aP=9361734
aQ=int32(*_u8(a,uint32(K)))
if aQ!=0{goto A
}
aT=aP
B:N=aT
O=0
f:bH=Fn37838(m,O)
a=m.M
bI=int32(*_u8(a,uint32(N)))
bJ=Fn37838(m,bI)
a=m.M
if bH-bJ!=0{goto e
}
o=0
ah=J+33
p=K+L
if uint32(p)<=uint32(ah){c=ah
goto g
}
z=ah
C:bK=int32(*_u8(a,uint32(z)))
aU=bK-9
if 23<uint32(aU){c=z
goto g
}
if int32(1)<<(uint(aU)%32)&8388627==0{c=z
goto g
}
aV=z+1
if aV!=p{z=aV
goto C
}
c=p
g:if uint32(p)<=uint32(c){b=p
goto h
}
P=p
D:ai=P-1
bL=int32(*_u8(a,uint32(ai)))
aW=bL-9
if 23<uint32(aW){b=P
goto h
}
if int32(1)<<(uint(aW)%32)&8388627==0{b=P
goto h
}
if uint32(c)<uint32(ai){P=ai
goto D
}
b=c
h:if uint32(b)<=uint32(c){goto E
}
aj=b-c
ak=0
F:aX=ak+c
bM=int32(*_u8(a,uint32(aX)))
if bM==47{Q=aX
goto G
}
aY=ak+1
if aj!=aY{ak=aY
goto F
}
Q=c+aj
G:al=Q-c
if al==0{goto H
}
am=c
aZ=al
I:an=int32(*_u8(a,uint32(am)))
switch an-33{case 0,2,3,4,5,6,9,10,12,13,61,62,63,91,93:goto i
default:}
if uint32((an-48)&255)<10{goto i
}
if uint32((an&223-65)&255)<=25{goto i
}
ao=1
p:if uint32(b)<=uint32(Q){k=o
goto a
}
if ao!=0{k=o
goto a
}
q=c+al+1
if uint32(b)<=uint32(q){S=q
goto q
}
R=q
a2=Q^ -1+b
J:bN=int32(*_u8(a,uint32(R)))
if bN==59{S=R
goto q
}
a3=1
a4=a2-a3
if a4!=0{R=R+a3
a2=a4
goto J
}
S=c+aj
q:ap=S-q
if ap==0{goto K
}
aq=q
a5=ap
L:ar=int32(*_u8(a,uint32(aq)))
switch ar-33{case 0,2,3,4,5,6,9,10,12,13,61,62,63,91,93:goto j
default:}
if uint32((ar-48)&255)<10{goto j
}
if uint32((ar&223-65)&255)<=25{goto j
}
as=1
r:if uint32(b)<=uint32(S){k=o
goto a
}
if as!=0{k=o
goto a
}
a8=b-1
at=ap+q
M:au=at+1
if uint32(b)<=uint32(au){d=au
goto k
}
a9=a8-at
A=au
N:bO=int32(*_u8(a,uint32(A)))
ba=bO-9
if 23<uint32(ba){d=A
goto k
}
if int32(1)<<(uint(ba)%32)&8388627==0{d=A
goto k
}
bb=1
bc=a9-bb
if bc!=0{a9=bc
A=A+bb
goto N
}
d=b
k:if uint32(b)<=uint32(d){B=d
goto s
}
T=d
O:bP=int32(*_u8(a,uint32(T)))
switch bP-59{case 0,2:B=T
goto s
default:}
av=T+1
if uint32(av)<uint32(b){T=av
goto O
}
B=av
s:bd=B-d
r=d+bd
if uint32(b)<=uint32(r){k=o
goto a
}
bQ=int32(*_u8(a,uint32(r)))
if bQ!=59{goto P
}
aK=r
Q:if uint32(aK)<uint32(b){at=aK
goto M
}
k=o
a:bx=k
R:return bx
b:return 0
e:by=aM-1
if by!=0{G=ac
aM=by
goto x
}
goto b
y:aN=G-16
ac=aN
I=aN
goto o
z:ac=H
I=H
goto o
A:ad=J+21
l=aP
ae=12
n=aQ
S:af=int32(*_u8(a,uint32(l)))
if af==0{N=l
O=n
goto f
}
if ae==0{N=l
O=n
goto f
}
if n!=af{goto T
}
U:ag=1
aR=l+ag
aS=int32(*_u8(a,uint32(ad)))
if aS!=0{ad=ad+ag
l=aR
ae=ae-ag
n=aS
goto S
}
aT=aR
goto B
T:bF=Fn37838(m,n)
a=m.M
bG=Fn37838(m,af)
a=m.M
if bF!=bG{N=l
O=n
goto f
}
goto U
E:bx=0
goto R
H:ao=1
goto p
V:ao=0
goto p
i:a0=1
a1=aZ-a0
if a1!=0{am=am+a0
aZ=a1
goto I
}
goto V
K:as=1
goto r
W:as=0
goto r
j:a6=1
a7=a5-a6
if a7!=0{aq=aq+a6
a5=a7
goto L
}
goto W
P:s=r+1
bR=int32(*_u8(a,uint32(r)+1))
if bR!=34{goto X
}
j=Fn11462(m,(b+28-s)&-8)
a=m.M
bX=m.ExcPending
if bX!=0{goto l
}
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
V=j+20
bk=0
ax=r+2
if uint32(b)<=uint32(ax){h=ax
f=bk
goto c
}
D=ax
ay=bk
Y:az=0
Z:aA=D+az
bl=int32(*_u8(a,uint32(aA)))
if bl==34{e=aA
goto t
}
if bl==92{e=aA
goto t
}
bm=az+1
if b-D!=bm{az=bm
goto Z
}
e=b
t:aB=e-D
if aB!=0{goto aa
}
ab:v=aB+ay
if uint32(b)<=uint32(e){goto ac
}
aC=e+1
bY=int32(*_u8(a,uint32(e)))
if bY!=92{h=aC
f=v
goto c
}
if uint32(b)<=uint32(aC){goto ad
}
b0=int32(*_u8(a,uint32(e)+1))
*_u8(a,uint32(v+V))=uint8(b0)
bn=v+1
aD=e+2
if uint32(aD)<uint32(b){D=aD
ay=bn
goto Y
}
h=aD
f=bn
c: *_i32(a,uint32(j)+16)=f
b1=0
*_u8(a,uint32(f+V))=uint8(b1)
if uint32(b)<=uint32(h){w=h
i=j
E=f
goto m
}
W=h
bo=b-h
ae:b2=int32(*_u8(a,uint32(W)))
if b2==59{w=W
i=j
E=f
goto m
}
bp=1
bq=bo-bp
if bq!=0{W=W+bp
bo=bq
goto ae
}
w=b
i=j
E=f
m:if bd!=7{Z=w
F=i
goto d
}
br=8506380
bs=int32(*_u8(a,uint32(d)))
if bs!=0{goto af
}
bv=br
ag:X=bv
Y=0
n:b6=Fn37838(m,Y)
a=m.M
b7=int32(*_u8(a,uint32(X)))
b8=Fn37838(m,b7)
a=m.M
if b6-b8!=0{Z=w
F=i
goto d
}
if E!=0{goto ah
}
ai:k=i
goto a
d: *_i32(a,uint32(F))=0
Fn11415(m,F)
a=m.M
b9=m.ExcPending
if b9!=0{goto l
}
aK=Z
goto Q
u:b3=0
*_u8(a,uint32(bh+21))=uint8(b3)
w=t
i=g
E=C+1
goto m
X:if uint32(b)<=uint32(s){t=s
goto v
}
U=s
be=a8-B
aj:bS=int32(*_u8(a,uint32(U)))
if bS==59{t=U
goto v
}
bf=1
bg=be-bf
if bg!=0{U=U+bf
be=bg
goto aj
}
t=b
v:u=t-s
g=Fn11462(m,(u+28)&-8)
a=m.M
bT=m.ExcPending
if bT!=0{goto l
}
*_i32(a,uint32(g)+16)=u
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
aw=g+20
if u!=0{goto ak
}
al:bU=0
*_u8(a,uint32(u+aw))=uint8(bU)
if u!=0{goto am
}
an:bW=0
*_u8(a,uint32(aw))=uint8(bW)
Z=t
F=g
goto d
l:return 0
ak:base.MemoryCopy(m,aw,s,u)
goto al
am:C=t-B-2
ao:bh=C+g
bV=int32(*_u8(a,uint32(bh+20)))
bi=bV-9
if 23<uint32(bi){goto u
}
if int32(1)<<(uint(bi)%32)&8388627==0{goto u
}
*_i32(a,uint32(g)+16)=C
bj=C-1
if bj!= -1{C=bj
goto ao
}
goto an
aa:base.MemoryCopy(m,ay+V,D,aB)
goto ab
ac:h=e
f=v
goto c
ad:bZ=92
*_u8(a,uint32(v+V))=uint8(bZ)
h=aC
f=v+1
goto c
af:aE=d+1
x=br
aF=6
y=bs
ap:aG=int32(*_u8(a,uint32(x)))
if aG==0{X=x
Y=y
goto n
}
if aF==0{X=x
Y=y
goto n
}
if y!=aG{goto aq
}
ar:aH=1
bt=x+aH
bu=int32(*_u8(a,uint32(aE)))
if bu!=0{aE=aE+aH
x=bt
aF=aF-aH
y=bu
goto ap
}
bv=bt
goto ag
aq:b4=Fn37838(m,y)
a=m.M
b5=Fn37838(m,aG)
a=m.M
if b4!=b5{X=x
Y=y
goto n
}
goto ar
ah:aI=0
as:aJ=int32(*_u8(a,uint32(aI+i+20)))
if aJ!=9{goto at
}
w:bw=aI+1
if E!=bw{aI=bw
goto as
}
goto ai
at:if base.B2i32(aJ!=127)&base.B2i32(31<uint32(aJ))==0{Z=w
F=i
goto d
}
goto w
goto w
}
func Fn980(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,bV,b,at,au,E,r,bW,av,bX,aa,ab,aw,ax,ay,F int32
var az,G,aA,bY,bZ,aB,aC,b0,b1,b2,j,k,aD,aE,H,s int32
var b3,aF,b4,ac,ad,aG,aH,aI,I,aJ,J,aK,b5,b6,aL,aM int32
var b7,b8,b9,l,n,aN,ca,cb,cc,cd,aO,aP,ce,cf,cg,ch int32
var aQ,ci,aR,cj,ck,aS,cl,cm,cn,co,c,d,cp,t,u,y int32
var o,cq,aT,aU,aV,cr,cs,ct,aW,cu,ae,af,aX,aY,aZ,K int32
var z,ag,cv,cw,a0,cx,L,a1,cy,A,p,cz,a2,a3,a4,cA int32
var cB,cC,a5,cD,ah,ai,a6,a7,a8,N,B,aj,cE,cF,a9,cG int32
var O,ba,cH,C,cI,q,cJ,bb,bc,bd,cK,cL,cM,be,cN,ak int32
var al,bf,bg,bh,P,D,am,cO,cP,bi,cQ,Q,bj,cR,R,cS int32
var cT,cU,cV,cW,cX,an,cY,cZ,c0,c1,c2,S,ao,c3,c4,bk int32
var c5,T,bl,c6,bm,c7,c8,U,ap,c9,da,bn,db,V,bo,dc int32
var bp,dd,de,bq,br,df,dg,dh,di,dj,dk,h,dl,dm,v,dn int32
var aq,do,bs,W,ar,dp,bt,dq,dr,bu,X,bv,ds,w,x,bw int32
var dt,as,bx,by,du,bz,dv,bA,bB,bC,Y,bD,Z,bE,bF,bG int32
var bH,bI,bJ,e,f,bK,bL,bM,bN,bO,bP,bQ,bR,dw,dx,dy int32
var dz,bS,dA,dB,i int32
var bT,dC,dD,dE,dF,bU,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP int64
_,_=cW,c1
g=0
bV=m.G0
b=bV-48
m.G0=b
if base.B2i32(l0!=12)&base.B2i32(5<=uint32(l0-1))!=0{i= -1
goto c
}
bT=0
*_i64(a,uint32(b)+40)=bT
*_i64(a,uint32(b)+32)=bT
at=int32(*_u8(a,uint32(l2)+8))
if at==8{goto v
}
aB=at
w:aC= -1
switch aB&255-1{case 0:i=aC
goto c
default:case 3:goto x
case 5:goto y
}
b1=Fn11526(m,l2,b+40,1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1==0{i=aC
goto c
}
j=0
k=g
e:aD=int32(*_u8(a,uint32(l3)+8))
if aD==8{goto z
}
aL=aD
A:aM= -1
switch aL&255-1{case 0:i=aM
goto c
default:case 3:goto B
case 5:goto C
}
b8=Fn11526(m,l3,b+32,1)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8==0{i=aM
goto c
}
l=0
n=g
f:aN=0
*_i32(a,uint32(b)+28)=aN
*_i32(a,uint32(b)+24)=aN
if j!=0{goto D
}
if k==0{goto E
}
aO=20
aP=k+aO
ce= *_i32(a,uint32(k)+16)
cf=Fn1060(m,b+28,aP,aP+ce,0,b+aO,1)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf!=0{goto q
}
Fn13880(m,8680642,0)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
d:dy=int32(*_u8(a,uint32(l2)+8))
if dy!=8{goto F
}
r:bS= -1
dA=int32(*_u8(a,uint32(l3)+8))
if dA==8{i=bS
goto c
}
Fn1045(m,b+24)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
i=bS
c:m.G0=b+48
return i
v:au= *_i32(a,uint32(l2))
E= *_i32(a,uint32(au)+16)
r= *(*int32)(unsafe.Add(a,_consts[0]))
if E==r{j=au
k=g
goto e
}
bW=int32(*_u8(a,uint32(r)+16))
if bW&1!=0{goto G
}
ay=E
H:F= *_i32(a,uint32(ay)+8)
az=base.B2i32(F==r)
if F==r{G=az
goto g
}
if F!=0{ay=F
goto H
}
G=az
g:aA=G
I:if aA!=0{goto J
}
bZ=int32(*_u8(a,uint32(l2)+8))
aB=bZ
goto w
G:av= *_i32(a,uint32(E)+312)
if av==0{goto K
}
bX= *_i32(a,uint32(E)+328)
aa=bX
ab=av-1
L:aw= *_i32(a,uint32(aa))
ax=base.B2i32(aw==r)
if aw==r{G=ax
goto g
}
if ab!=0{aa=aa+4
ab=ab-1
goto L
}
G=ax
goto g
K:aA=0
goto I
J:bY= *_i32(a,uint32(l2))
j=bY
k=g
goto e
y:b0= *_i32(a,uint32(l2))
j=0
k=b0
goto e
x:dC= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+40)=dC
j=0
k=g
goto e
a:return 0
z:aE= *_i32(a,uint32(l3))
H= *_i32(a,uint32(aE)+16)
s= *(*int32)(unsafe.Add(a,_consts[0]))
if H==s{l=aE
n=g
goto f
}
b3=int32(*_u8(a,uint32(s)+16))
if b3&1!=0{goto M
}
aI=H
N:I= *_i32(a,uint32(aI)+8)
aJ=base.B2i32(I==s)
if I==s{J=aJ
goto h
}
if I!=0{aI=I
goto N
}
J=aJ
h:aK=J
O:if aK!=0{goto P
}
b6=int32(*_u8(a,uint32(l3)+8))
aL=b6
goto A
M:aF= *_i32(a,uint32(H)+312)
if aF==0{goto Q
}
b4= *_i32(a,uint32(H)+328)
ac=b4
ad=aF-1
R:aG= *_i32(a,uint32(ac))
aH=base.B2i32(aG==s)
if aG==s{J=aH
goto h
}
if ad!=0{ac=ac+4
ad=ad-1
goto R
}
J=aH
goto h
Q:aK=0
goto O
P:b5= *_i32(a,uint32(l3))
l=b5
n=g
goto f
C:b7= *_i32(a,uint32(l3))
l=0
n=b7
goto f
B:dD= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+32)=dD
l=0
n=g
goto f
q:if l!=0{goto S
}
if n==0{goto T
}
aS=n+20
cl= *_i32(a,uint32(n)+16)
cm=Fn1060(m,b+24,aS,aS+cl,0,b+16,1)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if cm==0{goto U
}
co= *_i32(a,uint32(b)+16)
c=co
s:d= *_i32(a,uint32(b)+20)
if d|c<0{goto V
}
*_i32(a,uint32(b)+12)=0
t= *_i32(a,uint32(b)+24)
u= *_i32(a,uint32(b)+28)
switch l0-2{case 0:goto W
case 1:goto X
case 2:goto Y
case 3:goto Z
case 4,5,6,7,8,9:goto aa
case 10:goto ab
default:}
if uint32(c)<uint32(d){goto ac
}
y=c
ad: *_i32(a,uint32(b)+8)=y
o=Fn1030(m,u,t,y)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
aT= *_i32(a,uint32(o)+4)
if uint32(y)<uint32(aT){goto ae
}
aU=aT
af: *_i32(a,uint32(o)+4)=aU
*_i32(a,uint32(b)+12)=o
aV=1
cr= *(*int32)(unsafe.Add(a,_consts[1]))
if o==cr{K=aV
goto i
}
cs= *_i32(a,uint32(o))
ct= *_i32(a,uint32(o)+4)
aW=cs+ct
if aW==0{K=aV
goto i
}
cu= *_i32(a,uint32(o)+8)
ae=cu
af=aW-1
ag:aX=int32(*_u8(a,uint32(ae)))
aY=base.B2i32(aX==0)
if aX!=0{K=aY
goto i
}
aZ=1
if af!=0{ae=ae+aZ
af=af-aZ
goto ag
}
K=aY
i:z= *_i32(a,uint32(b)+12)
if K!=0{goto ah
}
ai:ag= *_i32(a,uint32(z)+4)
if ag==0{goto b
}
cv= *_i32(a,uint32(z)+8)
cw= *_i32(a,uint32(z))
a0=cv+cw
cx=int32(*_u8(a,uint32(a0+ag-1)))
if cx!=0{goto b
}
L=ag-1
aj: *_i32(a,uint32(z)+4)=L
a1=L-1
cy=int32(*_u8(a,uint32(a1+a0)))
if cy!=0{goto b
}
if L!=0{L=a1
goto aj
}
b:df=int32(*_u8(a,uint32(l2)+8))
if df!=8{goto ak
}
al:dh=int32(*_u8(a,uint32(l3)+8))
if dh!=8{goto am
}
an:dj= *_i32(a,uint32(b)+12)
dk= *_i32(a,uint32(b)+8)
h= *(*int32)(unsafe.Add(a,_consts[0]))
dl= *_i32(a,uint32(h)+24)
dm= *_i32(a,uint32(h)+16)
v=Fn11462(m,(dl-int32(uint32(dm^-1)>>30)&1)<<4- -64)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
bU=0
*_i64(a,uint32(v)+8)=bU
*_i64(a,uint32(v))=bU
aq=v+16
Fn13598(m,aq,h)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
bs=0
*_i32(a,uint32(aq)+24)=bs
W= *_i32(a,uint32(h)+24)
if W==bs{goto j
}
ar=v+48
dp=int32(*_u8(a,uint32(h)+19))
if dp&2==0{goto t
}
bt= *_i32(a,uint32(h)+216)
if bt==0{goto t
}
dq= *(*int32)(unsafe.Add(a,_consts[2]))
dr= *_i32(a,uint32(dq+bt))
bu=dr
ao:X= *_i32(a,uint32(bu))
bv=X+W<<4
ds=int32(*_u8(a,uint32(h)))
if ds!=1{goto ap
}
bC=W&3
if bC!=0{goto aq
}
bI=ar
bJ=X
ar:if uint32((W-1)&268435455)<3{goto j
}
e=bI
f=bJ
as:dI= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=dI
dJ= *_i64(a,uint32(f))
*_i64(a,uint32(e))=dJ
bK=24
dK= *_i64(a,uint32(f+bK))
*_i64(a,uint32(e+bK))=dK
bL=16
dL= *_i64(a,uint32(f+bL))
*_i64(a,uint32(e+bL))=dL
bM=40
dM= *_i64(a,uint32(f+bM))
*_i64(a,uint32(e+bM))=dM
bN=32
dN= *_i64(a,uint32(f+bN))
*_i64(a,uint32(e+bN))=dN
bO=48
dO= *_i64(a,uint32(f+bO))
*_i64(a,uint32(e+bO))=dO
bP=56
dP= *_i64(a,uint32(f+bP))
*_i64(a,uint32(e+bP))=dP
bQ= -64
bR=f-bQ
if bR!=bv{e=e-bQ
f=bR
goto as
}
j: *_i32(a,uint32(v)+4)=dk
*_i32(a,uint32(v)+8)=dj
if l1==l2{goto at
}
au: *_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=aq
i=0
goto c
u: *_i32(a,uint32(b)+20)=aQ
goto q
D:ca= *_i32(a,uint32(j-8))
*_i32(a,uint32(b)+28)=ca
cb= *_i32(a,uint32(j-12))
aQ=cb
goto u
E:dE= *_i64(a,uint32(b)+40)
cc=Fn1042(m,dE)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*_i32(a,uint32(b)+28)=cc
aQ=0
goto u
U:Fn13880(m,8680584,0)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
goto d
S:ci= *_i32(a,uint32(l-8))
*_i32(a,uint32(b)+24)=ci
aR= *_i32(a,uint32(l-12))
*_i32(a,uint32(b)+16)=aR
c=aR
goto s
T:dF= *_i64(a,uint32(b)+32)
cj=Fn1042(m,dF)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+24)=cj
c=0
goto s
V: *_i32(a,uint32(b))=2147483647
Fn13880(m,9102044,b)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto d
av:U= *_i32(a,uint32(b)+12)
ap= *_i32(a,uint32(U)+4)
if ap==0{goto k
}
c9= *_i32(a,uint32(U)+8)
da= *_i32(a,uint32(U))
bn=c9+da
db=int32(*_u8(a,uint32(bn+ap-1)))
if db!=0{goto k
}
V=ap-1
aw: *_i32(a,uint32(U)+4)=V
bo=V-1
dc=int32(*_u8(a,uint32(bo+bn)))
if dc!=0{goto k
}
if V!=0{V=bo
goto aw
}
k:bp=10
dd= *_i32(a,uint32(b)+12)
de= *_i32(a,uint32(dd)+4)
bq=R-de
if uint32(bp)<=uint32(bq){goto ax
}
br=bq
ay: *_i32(a,uint32(b)+8)=R-br
goto b
aa:base.Wasm_trap_unreachable()
for{}
ab:bm=1
c7=Fn1013(m,u,t,b+12,d,b+8,bm,bm)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
if c7!= -1{goto b
}
goto d
Z:if uint32(c)<uint32(d){goto az
}
an=c
aA: *_i32(a,uint32(b)+8)=an
cY=Fn1038(m,u,t,b+12,an)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if cY==0{goto aB
}
S= *_i32(a,uint32(b)+12)
ao= *_i32(a,uint32(S)+4)
if ao==0{goto l
}
c3= *_i32(a,uint32(S)+8)
c4= *_i32(a,uint32(S))
bk=c3+c4
c5=int32(*_u8(a,uint32(bk+ao-1)))
if c5!=0{goto l
}
T=ao-1
aC: *_i32(a,uint32(S)+4)=T
bl=T-1
c6=int32(*_u8(a,uint32(bl+bk)))
if c6!=0{goto l
}
if T!=0{T=bl
goto aC
}
l:goto b
Y:R=d+10
if R<0{goto aD
}
cT=Fn1036(m,u,t,b+12,R)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if cT!=0{goto av
}
cV= *(*int32)(unsafe.Add(a,_consts[3]))
cW=Fn11991(m,cV,0,8698491,0)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto d
X:C=c+d
*_i32(a,uint32(b)+8)=C
if C<0{goto aE
}
q=Fn1054(m,u,t,C)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
bb= *_i32(a,uint32(q)+4)
if uint32(C)<uint32(bb){goto aF
}
bc=bb
aG: *_i32(a,uint32(q)+4)=bc
*_i32(a,uint32(b)+12)=q
bd=1
cK= *(*int32)(unsafe.Add(a,_consts[1]))
if q==cK{P=bd
goto m
}
cL= *_i32(a,uint32(q))
cM= *_i32(a,uint32(q)+4)
be=cL+cM
if be==0{P=bd
goto m
}
cN= *_i32(a,uint32(q)+8)
ak=cN
al=be-1
aH:bf=int32(*_u8(a,uint32(ak)))
bg=base.B2i32(bf==0)
if bf!=0{P=bg
goto m
}
bh=1
if al!=0{ak=ak+bh
al=al-bh
goto aH
}
P=bg
m:D= *_i32(a,uint32(b)+12)
if P!=0{goto aI
}
aJ:am= *_i32(a,uint32(D)+4)
if am==0{goto n
}
cO= *_i32(a,uint32(D)+8)
cP= *_i32(a,uint32(D))
bi=cO+cP
cQ=int32(*_u8(a,uint32(bi+am-1)))
if cQ!=0{goto n
}
Q=am-1
aK: *_i32(a,uint32(D)+4)=Q
bj=Q-1
cR=int32(*_u8(a,uint32(bj+bi)))
if cR!=0{goto n
}
if Q!=0{Q=bj
goto aK
}
n:goto b
W:if uint32(c)<uint32(d){goto aL
}
A=c
aM: *_i32(a,uint32(b)+8)=A
p=Fn1061(m,u,t,A)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
a2= *_i32(a,uint32(p)+4)
if uint32(A)<uint32(a2){goto aN
}
a3=a2
aO: *_i32(a,uint32(p)+4)=a3
*_i32(a,uint32(b)+12)=p
a4=1
cA= *(*int32)(unsafe.Add(a,_consts[1]))
if p==cA{N=a4
goto o
}
cB= *_i32(a,uint32(p))
cC= *_i32(a,uint32(p)+4)
a5=cB+cC
if a5==0{N=a4
goto o
}
cD= *_i32(a,uint32(p)+8)
ah=cD
ai=a5-1
aP:a6=int32(*_u8(a,uint32(ah)))
a7=base.B2i32(a6==0)
if a6!=0{N=a7
goto o
}
a8=1
if ai!=0{ah=ah+a8
ai=ai-a8
goto aP
}
N=a7
o:B= *_i32(a,uint32(b)+12)
if N!=0{goto aQ
}
aR:aj= *_i32(a,uint32(B)+4)
if aj==0{goto p
}
cE= *_i32(a,uint32(B)+8)
cF= *_i32(a,uint32(B))
a9=cE+cF
cG=int32(*_u8(a,uint32(a9+aj-1)))
if cG!=0{goto p
}
O=aj-1
aS: *_i32(a,uint32(B)+4)=O
ba=O-1
cH=int32(*_u8(a,uint32(ba+a9)))
if cH!=0{goto p
}
if O!=0{O=ba
goto aS
}
p:goto b
ac:y=d
goto ad
ae:aU=y
goto af
ah: *_i32(a,uint32(z)+16)=0
goto ai
aL:A=d
goto aM
aN:a3=A
goto aO
aQ: *_i32(a,uint32(B)+16)=0
goto aR
aE:Fn13880(m,8959521,0)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto d
aF:bc=C
goto aG
aI: *_i32(a,uint32(D)+16)=0
goto aJ
aD:Fn13880(m,8959521,0)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto d
az:an=d
goto aA
aB:c0= *(*int32)(unsafe.Add(a,_consts[3]))
c1=Fn11991(m,c0,0,8698476,0)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
goto d
ax:br=bp
goto ay
ak:Fn1045(m,b+28)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto al
am:Fn1045(m,b+24)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
goto an
t:bu=h+32
goto ao
ap:w=ar
x=X
aT:bw=4
dt= *_i32(a,uint32(x+bw))
as= *_i32(a,uint32(x))
bx=8
by= *_i32(a,uint32(x+bx))
*_i32(a,uint32(w+bx))=by
*_i32(a,uint32(w+bw))=dt
*_i32(a,uint32(w))=as
if by&65280!=0{goto aU
}
aV:bz=12
dv= *_i32(a,uint32(x+bz))
*_i32(a,uint32(w+bz))=dv
bA=16
bB=x+bA
if bB!=bv{w=w+bA
x=bB
goto aT
}
goto j
aU:du= *_i32(a,uint32(as))
*_i32(a,uint32(as))=du+1
goto aV
aq:Y=ar
bD=bC
Z=X
aW:dG= *_i64(a,uint32(Z)+8)
*_i64(a,uint32(Y)+8)=dG
dH= *_i64(a,uint32(Z))
*_i64(a,uint32(Y))=dH
bE=16
bF=Y+bE
bG=Z+bE
bH=bD-1
if bH!=0{Y=bF
bD=bH
Z=bG
goto aW
}
bI=bF
bJ=bG
goto ar
at:Fn13803(m,l1)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
goto au
F:Fn1045(m,b+28)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
goto r
goto r
}
func Fn1524(m*base.Module,l0 int32,l1 int32){a:=m.M
var V,b,W,X,Y,Z,l,aa,ab,ac,ad,ae,v,w,h,af int32
var x,y,z,n,A,ag,d,ah,o,ai,B,C,D,E,aj,c int32
var ak,al,am,p,F,i,G,j,an,ao,ap,H,I,aq,ar,as int32
var at,q,au,r,av,s,aw,ax,ay,az,aA,aB,J,aC,aD,aE int32
var aF,aG,aH,aI,t,K,L,f,aJ,aK,aL,N,k,aM,aN,aO int32
var aP,aQ,aR,O,aS,P,aT,aU,Q,aV,u,aW,R,aX,aY,aZ int32
var a0,a1,a2,a3 int32
var S,T,e,g,U int64
_,_,_=aE,aG,a1
V=m.G0
b=V-20720
m.G0=b
*_i32(a,uint32(b)+uint32(_consts[4]))=0
*_i64(a,uint32(b)+uint32(_consts[5]))=0
W= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+32))=b+20700
*_i32(a,uint32(b)+16)=b+20712
*_i32(a,uint32(b)+20)=b+20704
*_i32(a,uint32(b)+24)=b+20688
*_i32(a,uint32(b)+28)=b+20708
X=Fn11538(m,W,9600531,b+16)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X== -1{goto b
}
S= *_i64(a,uint32(b)+uint32(_consts[5]))
if S&-2147557409!=0{goto i
}
l=0
*_i32(a,uint32(b)+uint32(_consts[6]))=l
*_i32(a,uint32(b)+uint32(_consts[7]))=8396631
*_i32(a,uint32(b)+uint32(_consts[8]))=l
*_i64(a,uint32(b)+uint32(_consts[9]))=4294967297
aa=int32(uint32(base.I32_wrap_i64(S))>>13)&1
*_u8(a,uint32(b)+uint32(_consts[10]))=uint8(aa)
*_i32(a,uint32(b)+uint32(_consts[11]))=l
T=0
*_i64(a,uint32(b)+uint32(_consts[12]))=T
*_i64(a,uint32(b)+uint32(_consts[13]))=T
ab=int32(*_u8(a,uint32(b)+uint32(_consts[5])))
if ab&32!=0{goto d
}
ac= *(*int32)(unsafe.Add(a,_consts[14]))
if base.B2i32(ac==179)==0{goto j
}
k: *_i32(a,uint32(b)+uint32(_consts[15]))=834
*_i32(a,uint32(b)+uint32(_consts[13]))=833
d: *_i32(a,uint32(b)+uint32(_consts[11]))=b+20652
v=0
*_i32(a,uint32(b)+uint32(_consts[16]))=v
*_i32(a,uint32(b)+uint32(_consts[17]))=v
w= *_i32(a,uint32(b)+uint32(_consts[18]))
*_i32(a,uint32(b)+uint32(_consts[19]))=w
h=21380264
*_i32(a,uint32(b)+136)=h
*_i32(a,uint32(b)+132)=h
af=1
*_u8(a,uint32(b)+44)=uint8(af)
e=0
*_i64(a,uint32(b)+68)=e
*_i64(a,uint32(b)+60)=e
x=4096
*_i32(a,uint32(b)+56)=x
*_i64(a,uint32(b)+88)=e
*_i32(a,uint32(b)+48)=h
*_i64(a,uint32(b)+96)=e
*_i64(a,uint32(b)+104)=e
*_i64(a,uint32(b)+112)=e
*_i64(a,uint32(b)+120)=e
*_i32(a,uint32(b)+128)=0
*_i32(a,uint32(b)+84)=x
*_i32(a,uint32(b)+76)=h
*_i32(a,uint32(b)+52)=b+140
*_i32(a,uint32(b)+68)=3
*_i32(a,uint32(b)+64)=8388691
*_i32(a,uint32(b)+80)=b+4236
*_i32(a,uint32(b)+96)=1
*_i32(a,uint32(b)+92)=b+20716
y= *_i32(a,uint32(b)+uint32(_consts[4]))
if y!=0{goto l
}
Fn1527(m,b+20620,b+20704,b+44,b+20652)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
m:c=Fn4138(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if c==0{goto c
}
al=Fn4139(m,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{goto c
}
p= *_i32(a,uint32(c)+108)
F= *_i32(a,uint32(b)+uint32(_consts[20]))
if F!=0{goto n
}
o:aq=Fn1529(m,b+20632,c,p,b+44,b+20628,b+20624)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{goto c
}
as=Fn4140(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{goto c
}
q=Fn1795(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
U= *_i64(a,uint32(b)+uint32(_consts[5]))
r=Fn1549(m,c,b+40,base.I32_wrap_i64(int64(uint64(U&65536)>>16)),base.B2i32(U&2147483648==0),q)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
s= *_i32(a,uint32(p)+4)
aw=int32(*_u8(a,uint32(s)+43))
*_u8(a,uint32(b)+uint32(_consts[12]))=uint8(aw)
ax=int32(*_u16(a,uint32(s)+44))
*_u16(a,uint32(b)+uint32(_consts[21]))=uint16(ax)
ay= *_i32(a,uint32(s)+4)
az= *_i32(a,uint32(ay)+52)
*_i32(a,uint32(b)+uint32(_consts[22]))=az
if r!=0{goto p
}
aG=Fn4137(m,c)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=int32(*_u8(a,uint32(b)+uint32(_consts[23])))
if aI&32==0{goto e
}
t=0
K= *_i32(a,uint32(b)+40)
L= *_i32(a,uint32(K)+12)
if L==t{k=t
goto f
}
f=L
q:aJ= *_i32(a,uint32(f)+4)
if aJ!=1{goto g
}
aK= *_i32(a,uint32(f)+8)
aL=Fn37990(m,aK,8792282)
a=m.M
if aL!=0{goto g
}
k=f
f:aM=int32(*_u8(a,uint32(b)+uint32(_consts[21])))
if aM==0{goto r
}
s:aO=int32(*_u8(a,uint32(b)+uint32(_consts[24])))
if aO==0{goto t
}
u:aQ=int32(*_u8(a,uint32(b)+uint32(_consts[12])))
if aQ!=0{goto e
}
Fn1530(m,K,8792282)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
e:O= *_i32(a,uint32(b)+136)
if O!=0{goto v
}
P=9370927
w:aT=Fn15578(m,P)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Q= *_i32(a,uint32(b)+40)
*_i32(a,uint32(Q)+60)=aT
aV= *(*int32)(unsafe.Add(a,_consts[25]))
u=Fn1769(m,l1,aV,Q)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
R= *_i32(a,uint32(u)+4)
*_i32(a,uint32(R)+16)=10420576
aX=2
*_u8(a,uint32(R)+24)=uint8(aX)
aY= *_i32(a,uint32(u)+4)
aZ=int32(*_u8(a,uint32(b)+uint32(_consts[22])))
*_u8(a,uint32(aY+25))=uint8(aZ)
a0= *_i32(a,uint32(u)+4)
*_i32(a,uint32(a0)+12)=q
b:m.G0=b+20720
return
a:return
i:Fn11511(m,2,9541029,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
j:ad= *(*int32)(unsafe.Add(a,_consts[26]))
ae= *(*int32)(unsafe.Add(a,_consts[27]))
if(ad|ae)&2==0{goto d
}
goto k
l:z= *_i32(a,uint32(b)+uint32(_consts[28]))
n=0
if z==n{d=n
goto h
}
A=Fn3787(m,21380656,y,z)
a=m.M
if A==0{d=n
goto h
}
ag= *_i32(a,uint32(A)+4)
d=ag
h:if d==0{goto x
}
g=0
*_i64(a,uint32(b)+88)=g
*_i64(a,uint32(b)+96)=g
*_i32(a,uint32(b)+136)=d
*_i64(a,uint32(b)+104)=g
*_i64(a,uint32(b)+112)=g
*_i64(a,uint32(b)+120)=g
*_i32(a,uint32(b)+84)=4096
*_i32(a,uint32(b)+76)=d
*_i32(a,uint32(b)+92)=10399032
*_i32(a,uint32(b)+96)=1
o= *_i32(a,uint32(b)+132)
ai=base.B2i32(d==o)
*_u8(a,uint32(b)+44)=uint8(ai)
B=0
*_i32(a,uint32(b)+128)=B
if d==o{goto y
}
C=B
z: *_i32(a,uint32(b)+uint32(_consts[29]))=C
D=b+4236
*_i32(a,uint32(b)+80)=D
if d==o{goto A
}
E=D
B: *_i32(a,uint32(b)+uint32(_consts[30]))=E
goto m
x:Fn11511(m,3,8856353,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
y:C=w
goto z
A:E=0
goto B
c:a1=Fn4137(m,c)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn1428(m,11,1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
n:i=F
C:G=4096
if uint32(G)<=uint32(i){goto D
}
j=i
E: *_i32(a,uint32(b)+uint32(_consts[20]))=i-j
an= *_i32(a,uint32(b)+uint32(_consts[19]))
ao=Fn1528(m,b+20632,c,p,b+20620,an+j,b+44,b+20628,b+20624)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto c
}
H= *_i32(a,uint32(b)+uint32(_consts[29]))
if H!=0{goto F
}
G:I= *_i32(a,uint32(b)+uint32(_consts[20]))
if I!=0{i=I
goto C
}
goto o
D:j=G
goto E
F: *_i32(a,uint32(b)+uint32(_consts[29]))=H+j
goto G
p:Fn1798(m,q)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if uint32(r)<=4{goto H
}
J=8646069
I: *_i32(a,uint32(b))=J
aC= *_i32(a,uint32(b)+uint32(_consts[7]))
*_i32(a,uint32(b)+4)=aC
Fn423(m,0,8615949,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=Fn4137(m,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
H:aB= *_i32(a,uint32(r<<2)+uint32(_consts[31]))
J=aB
goto I
J:k=t
goto f
g:N= *_i32(a,uint32(f)+24)
if N!=0{f=N
goto q
}
goto J
r:Fn1530(m,k,9090332)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto s
t:Fn1530(m,k,8419902)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto u
v:aS= *_i32(a,uint32(O)+20)
P=aS
goto w
}
func Fn1622(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var a9,e,ba,ah,ai,bb,bc,B,aj,ak,bd,be,bf,bg,al,am int32
var bh,bi,bj,bk,an,ao,bl,bm,bn,d,c,f,C,ap,aq,ar int32
var l,as,bo,bp,at,bq,br,bs,bt,D,au,E,bu,bv,bw,h int32
var av,bx,F,by,bz,aw,n,bA,ax,ay,bB,az,o,bC,bD,bE int32
var aA,p,bF,bG,aB,bH,bI,bJ,bK,aC,bL,bM,bN,bO,G,aD int32
var q,bP,aE,aF,H,bQ,aG,aH,r,bR,aI,aJ,s,bS,t,bT int32
var u,bU,aK,bV,bW,b,I,bX,bY,J,bZ,aL,v,K,b0,b1 int32
var aM,L,N,b2,b3,aN,aO,O,aP,i,P,b4,b5,Q,b6,aQ int32
var w,R,b7,b8,aR,S,T,b9,ca,aS,aT,U,aU,x,cb,aV int32
var V,aW,W,aX,cc,j,X,cd,ce,Y,cf,aY,y,Z,cg,ch int32
var aZ,aa,ab,ci,cj,a0,a1,ac,a2,ck,ad,ae,cl,g,k,z int32
var a3,cm,cn,af,a4,A,co,a5,cp,a6,a7,cq,cr,cs,ct,cu int32
var ag,cv,a8,cw int32
_,_=bV,cq
a9=m.G0
e=a9-80
m.G0=e
ba= *_i32(a,uint32(l0)+28)
if l2&1!=0{goto y
}
ah=27972584
z:ai= *_i32(a,uint32(ah))
*_i32(a,uint32(e)+52)=ai
*_i32(a,uint32(e)+60)=ai
*_i32(a,uint32(e)+48)=e+76
*_i32(a,uint32(e)+56)=e+72
bb=Fn11538(m,ba,9241041,e+48)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb== -1{goto b
}
B= *_i32(a,uint32(l0)+16)
aj=B-16
ak= *_i32(a,uint32(aj))
if ak==0{goto A
}
bg= *_i32(a,uint32(e)+76)
al= *_i32(a,uint32(bg))
am= *_i32(a,uint32(al-16))
if am==0{goto B
}
bk= *_i32(a,uint32(e)+72)
an= *_i32(a,uint32(bk))
ao= *_i32(a,uint32(an-16))
if ao==0{goto C
}
d= *_i32(a,uint32(ak))
c= *_i32(a,uint32(am))
f= *_i32(a,uint32(ao))
C=B-12
ap= *_i32(a,uint32(C))
if ap!=0{goto D
}
E:ar=10401464
F:l=int32(*_u8(a,uint32(ar)+9))
as= *_i32(a,uint32(c)+32)
if as==0{goto i
}
bo= *_i32(a,uint32(d)+32)
if as==bo{goto i
}
Fn1428(m,4,l)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=e+80
return
y:ah=27972648
goto z
a:return
A:bd= *_i32(a,uint32(B)+16)
be= *_i32(a,uint32(bd)+4)
*_i32(a,uint32(e))=be
Fn13876(m,0,9202913,e)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto b
B:bh= *_i32(a,uint32(al)+16)
bi= *_i32(a,uint32(bh)+4)
*_i32(a,uint32(e)+16)=bi
Fn13876(m,0,9202913,e+16)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto b
C:bl= *_i32(a,uint32(an)+16)
bm= *_i32(a,uint32(bl)+4)
*_i32(a,uint32(e)+32)=bm
Fn13876(m,0,9202913,e+32)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto b
D:aq= *_i32(a,uint32(ap)+4)
if aq!=0{ar=aq
goto F
}
goto E
i:if l2&1!=0{goto G
}
aB= *_i32(a,uint32(d)+4)
if(base.B2i32(14<uint32(aB))|int32(base.Ui32(int32(10855))>>(uint(aB)%32)))&1==0{goto H
}
bH= *_i32(a,uint32(d)+12)
if bH==0{goto I
}
bI=Fn1619(m,d,c,l,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI==0{goto J
}
bK= *_i32(a,uint32(f)+4)
aC=2
bL= *_i32(a,uint32(c)+4)
if base.B2i32(bK==aC)^base.B2i32(bL!=aC)==0{goto K
}
bN= *_i32(a,uint32(f)+20)
if bN==d{goto d
}
Fn1428(m,8,l)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
d:bU= *_i32(a,uint32(c)+32)
if bU!=0{goto c
}
aK= *_i32(a,uint32(d)+32)
if aK==0{goto c
}
bV=Fn15390(m,c,aK)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
b= *_i32(a,uint32(C))
if b==0{goto c
}
I=Fn1729(m,c)
a=m.M
if I!=0{goto L
}
M:J=1
bZ= *_i32(a,uint32(c)+4)
if bZ!=J{O=J
goto j
}
aL= *_i32(a,uint32(c)+44)
if aL==0{O=J
goto j
}
v=aL
N:K=Fn1729(m,v)
a=m.M
if K==0{goto k
}
b0= *_i32(a,uint32(K)+4)
if b0!=0{goto k
}
*_i32(a,uint32(K)+4)=b
b1= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=b1+1
k:aM= *_i32(a,uint32(v)+12)
if aM!=0{goto O
}
P:aO= *_i32(a,uint32(v)+24)
if aO!=0{v=aO
goto N
}
O=1
j:aP=O
Q:if aP==0{goto c
}
i= *_i32(a,uint32(c)+12)
if i==0{goto c
}
P=Fn1729(m,i)
a=m.M
if P!=0{goto R
}
S:Q=1
b6= *_i32(a,uint32(i)+4)
if b6!=Q{U=Q
goto l
}
aQ= *_i32(a,uint32(i)+44)
if aQ==0{U=Q
goto l
}
w=aQ
T:R=Fn1729(m,w)
a=m.M
if R==0{goto m
}
b7= *_i32(a,uint32(R)+4)
if b7!=0{goto m
}
*_i32(a,uint32(R)+4)=b
b8= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=b8+1
m:aR= *_i32(a,uint32(w)+12)
if aR!=0{goto U
}
V:aT= *_i32(a,uint32(w)+24)
if aT!=0{w=aT
goto T
}
U=1
l:aU=U
W:if aU==0{goto c
}
x=i
X:cb= *_i32(a,uint32(x)+4)
if cb==1{goto Y
}
Z:V=x
aa:aW= *_i32(a,uint32(V)+24)
if aW!=0{j=aW
goto n
}
W= *_i32(a,uint32(V)+20)
if W==c{goto c
}
if W!=0{V=W
goto aa
}
aX=0
Fn13876(m,aX,9479599,aX)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
c:ck= *_i32(a,uint32(c)+4)
if ck==11{goto ab
}
if c==f{goto e
}
af= *_i32(a,uint32(d)+32)
if af==0{goto ac
}
a4= *_i32(a,uint32(af)+12)
if a4!=0{goto ad
}
ae:cp= *_i32(a,uint32(af)+44)
a6=cp
af:a7=a6
ag:cq=Fn15402(m,f,c)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if l2&1==0{goto ah
}
o:if a7!=f{goto e
}
cu= *_i32(a,uint32(d)+32)
*_i32(a,uint32(cu)+44)=c
e:ag= *_i32(a,uint32(C))
if ag==0{goto p
}
cv= *_i32(a,uint32(ag)+8)
a8=cv+1
if a8==0{goto p
}
*_i32(a,uint32(ag)+8)=a8
p:Fn1735(m,f,l1,aj)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto b
ai:G=1
aD= *_i32(a,uint32(c)+12)
if aD==0{u=G
goto g
}
q=aD
aj:bP= *_i32(a,uint32(q)+4)
switch bP-1{case 0:goto ak
default:case 2,3:goto q
}
aE= *_i32(a,uint32(q)+24)
if aE!=0{q=aE
goto aj
}
u=G
g:if u==0{goto b
}
goto d
G:at= *_i32(a,uint32(d)+4)
if(base.B2i32(13<uint32(at))|int32(base.Ui32(int32(5629))>>(uint(at)%32)))&1!=0{goto al
}
if d==0{goto h
}
if c==0{goto h
}
br= *_i32(a,uint32(c)+32)
bs= *_i32(a,uint32(d)+32)
if br!=bs{goto h
}
bt= *_i32(a,uint32(c)+4)
if bt==9{goto am
}
D=d
an:if D==c{goto ao
}
au= *_i32(a,uint32(D)+20)
if au!=0{D=au
goto an
}
h:E=0
r:if E!=0{goto ap
}
bv= *_i32(a,uint32(f)+20)
if d!=bv{goto aq
}
h= *_i32(a,uint32(c)+4)
if int32(1)<<(uint(h)%32)&18842!=0{goto ar
}
av=0
as:if av==0{goto at
}
F= *_i32(a,uint32(d)+4)
switch F-9{case 0,4:goto au
default:}
av:if h==14{goto aw
}
if F!=13{goto d
}
ax:switch h-1{case 0:goto ay
default:goto d
case 10:goto ai
case 13:goto az
}
al:Fn1428(m,3,1)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto b
am:E= -1
goto r
ao:E= -1
goto r
ap:Fn1428(m,3,1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto b
aq:Fn1428(m,8,1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto b
ar:av=base.B2i32(uint32(h)<=14)
goto as
at:Fn1428(m,3,1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto b
au:if uint32(h-3)<=1{goto aA
}
switch F-9{case 0,4:goto ax
default:goto av
}
aA:Fn1427(m,3,8488361,1)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto b
aw:Fn1427(m,3,8488228,1)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto b
az:bE= *_i32(a,uint32(d)+44)
if f==bE{goto aB
}
aC:Fn1427(m,3,8488121,1)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto b
ay:if d==0{goto s
}
aw= *_i32(a,uint32(d)+12)
if aw==0{goto s
}
n=aw
aD:bA= *_i32(a,uint32(n)+4)
if bA==1{goto aE
}
ax= *_i32(a,uint32(n)+24)
if ax!=0{n=ax
goto aD
}
s:ay=0
aF:if ay!=f{goto aG
}
az=f
aH:o= *_i32(a,uint32(az)+24)
if o!=0{goto aI
}
aJ:if base.B2i32(o!=0)==0{goto d
}
Fn1427(m,3,8488121,1)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto b
aE:ay=n
goto aF
aG:Fn1427(m,3,8488174,1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto b
aI:bC= *_i32(a,uint32(o)+4)
if bC!=14{az=o
goto aH
}
goto aJ
aB:aA=f
aK:p= *_i32(a,uint32(aA)+28)
if p!=0{goto aL
}
aM:if base.B2i32(p!=0)==0{goto d
}
goto aC
aL:bF= *_i32(a,uint32(p)+4)
if bF!=1{aA=p
goto aK
}
goto aM
H: *_i32(a,uint32(l1)+8)=2
goto b
I: *_i32(a,uint32(l1)+8)=2
goto b
J: *_i32(a,uint32(l1)+8)=2
goto b
K:Fn1428(m,3,l)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f:Fn1427(m,3,t,1)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
u=0
goto g
q:t=8488361
goto f
ak:aF= *_i32(a,uint32(q)+24)
if aF!=0{goto aN
}
aO:aH= *_i32(a,uint32(d)+12)
if aH==0{goto aP
}
r=aH
aQ:if r!=f{goto aR
}
aS:aI= *_i32(a,uint32(r)+24)
if aI!=0{r=aI
goto aQ
}
aP:aJ=f
aT:s= *_i32(a,uint32(aJ)+24)
if s!=0{goto aU
}
aV:if base.B2i32(s!=0)==0{u=G
goto g
}
t=8488121
goto f
aW:t=8488174
goto f
aN:H=aF
aX:bQ= *_i32(a,uint32(H)+4)
switch bQ-1{case 0:goto aW
default:case 2,3:goto q
}
aG= *_i32(a,uint32(H)+24)
if aG!=0{H=aG
goto aX
}
goto aO
aY:t=8488174
goto f
aR:bR= *_i32(a,uint32(r)+4)
if bR==1{goto aY
}
goto aS
aU:bS= *_i32(a,uint32(s)+4)
if bS!=14{aJ=s
goto aT
}
goto aV
L:bX= *_i32(a,uint32(I)+4)
if bX==0{*_i32(a,uint32(I)+4)=b
bY= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=bY+1
goto M
}
aP=0
goto Q
O:L=aM
aZ:N=Fn1729(m,L)
a=m.M
if N==0{goto t
}
b2= *_i32(a,uint32(N)+4)
if b2!=0{goto t
}
*_i32(a,uint32(N)+4)=b
b3= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=b3+1
t:aN= *_i32(a,uint32(L)+24)
if aN!=0{L=aN
goto aZ
}
goto P
R:b4= *_i32(a,uint32(P)+4)
if b4==0{*_i32(a,uint32(P)+4)=b
b5= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=b5+1
goto S
}
aU=0
goto W
U:S=aR
a0:T=Fn1729(m,S)
a=m.M
if T==0{goto u
}
b9= *_i32(a,uint32(T)+4)
if b9!=0{goto u
}
*_i32(a,uint32(T)+4)=b
ca= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=ca+1
u:aS= *_i32(a,uint32(S)+24)
if aS!=0{S=aS
goto a0
}
goto V
n:X=Fn1729(m,j)
a=m.M
if X!=0{goto a1
}
a2:Y=1
cf= *_i32(a,uint32(j)+4)
if cf!=Y{ac=Y
goto v
}
aY= *_i32(a,uint32(j)+44)
if aY==0{ac=Y
goto v
}
y=aY
a3:Z=Fn1729(m,y)
a=m.M
if Z==0{goto w
}
cg= *_i32(a,uint32(Z)+4)
if cg!=0{goto w
}
*_i32(a,uint32(Z)+4)=b
ch= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=ch+1
w:aZ= *_i32(a,uint32(y)+12)
if aZ!=0{goto a4
}
a5:a1= *_i32(a,uint32(y)+24)
if a1!=0{y=a1
goto a3
}
ac=1
v:a2=ac
a6:if a2!=0{x=j
goto X
}
goto c
Y:aV= *_i32(a,uint32(x)+12)
if aV!=0{j=aV
goto n
}
goto Z
a1:cd= *_i32(a,uint32(X)+4)
if cd==0{*_i32(a,uint32(X)+4)=b
ce= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=ce+1
goto a2
}
a2=0
goto a6
a4:aa=aZ
a7:ab=Fn1729(m,aa)
a=m.M
if ab==0{goto x
}
ci= *_i32(a,uint32(ab)+4)
if ci!=0{goto x
}
*_i32(a,uint32(ab)+4)=b
cj= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=cj+1
x:a0= *_i32(a,uint32(aa)+24)
if a0!=0{aa=a0
goto a7
}
goto a5
ab:ad= *_i32(a,uint32(f)+24)
ae= *_i32(a,uint32(f)+28)
Fn15401(m,f)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
g= *_i32(a,uint32(c)+12)
if g==0{goto e
}
k= *_i32(a,uint32(c)+16)
if ae==0{goto a8
}
*_i32(a,uint32(ae)+24)=g
a9: *_i32(a,uint32(g)+28)=ae
if ad==0{goto ba
}
*_i32(a,uint32(ad)+28)=k
*_i32(a,uint32(k)+24)=ad
bb:z=g
bc: *_i32(a,uint32(z)+20)=d
if z==k{goto bd
}
a3= *_i32(a,uint32(z)+24)
if a3!=0{z=a3
goto bc
}
bd: *_i64(a,uint32(c)+12)=0
if l2&1!=0{goto e
}
cm= *_i32(a,uint32(d)+32)
Fn1776(m,cm,g,k)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
goto e
a8: *_i32(a,uint32(d)+12)=g
goto a9
ba: *_i32(a,uint32(d)+16)=k
goto bb
ac:a7=0
goto ag
ad:A=a4
be:co= *_i32(a,uint32(A)+4)
if co==14{a6=A
goto af
}
a5= *_i32(a,uint32(A)+24)
if a5!=0{A=a5
goto be
}
goto ae
ah:cs= *_i32(a,uint32(d)+32)
Fn1775(m,cs,c)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto o
goto o
}
func Fn2489(m*base.Module,l0 int32,l1 int32){a:=m.M
var av,aw,ax,f,ay,az,aA,aB,aC,aD,g,aE,h,aF,aG,aH int32
var aI,S,aJ,i,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,j int32
var aV,z,A,aW,B,p,T,C,U,q,V,r,W,aX,aY,s int32
var X,aZ,a0,Y,Z,aa,ab,ac,ad,ae,a1,af,ag,t,ah,D int32
var E,ai,F,a2,b,G,d,H,a3,aj,I,J,a4,ak,a5,a6 int32
var a7,a8,a9,ba,al,bb,bc,bd,be,bf,am,u,K,bg,c,L int32
var e,N,bh,an,O,P,bi,Q,bj,bk,bl,bm,bn,bo,ao,bp int32
var bq,br,bs,bt,ap,v,w,bu,aq,bv,bw,ar,R,bx,by,bz int32
var bA int32
var as,x,at,k,l,y,au,n,o int64
av=m.G0
aw=m.G4
if av-aw<65536{goto g
}
ax=m.G0
f=ax-48
m.G0=f
*_i64(a,uint32(f)+32)= -1
ay= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(f)+28)=0
az= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(f)+4)=az
*_i32(a,uint32(f)+12)=f+32
*_i32(a,uint32(f)+8)=f+28
*_i32(a,uint32(f))=f+44
aA=Fn11538(m,ay,8805145,f)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA== -1{goto c
}
aC= *_i32(a,uint32(f)+44)
aD= *_i32(a,uint32(aC))
g= *_i32(a,uint32(aD-8))
aE= *_i32(a,uint32(f)+28)
h=Fn2485(m,aE)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if h==0{goto h
}
as= *_i64(a,uint32(f)+32)
if as<= -2{goto i
}
S=base.I32_wrap_i64(as)
aJ=m.G0
i=aJ-16
m.G0=i
if g==0{goto b
}
aK= *_i32(a,uint32(g)+uint32(_consts[33]))
if aK==0{goto j
}
aM= *_i32(a,uint32(g)+4)
aN=Fn2686(m,aM,4)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN!=0{goto b
}
aP= *_i32(a,uint32(g)+4)
aQ= *_i32(a,uint32(g)+8)
aR=Fn2686(m,aP<<2,aQ)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR!=0{goto b
}
aT= *_i32(a,uint32(g)+4)
aU= *_i32(a,uint32(g)+8)
j=Fn11474(m,aT*aU<<2)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if j==0{goto b
}
if S== -1{goto k
}
z=S
l:A= *_i32(a,uint32(g)+8)
if 0<A{goto m
}
D=A
n:E= *_i32(a,uint32(g)+4)
ai=E<<2
if 101<=z{goto o
}
K=0
bg=m.G0
c=bg-304
m.G0=c
L=i+12
if L==K{v=K
goto d
}
e=c+16
if e!=0{goto p
}
an=0
q:if an==0{v=K
goto d
}
O=c+132
P=0
base.MemoryFill(m,O,P,int32(172))
*_i32(a,uint32(c)+204)=18957
bi= *_i32(a,uint32(O)+92)
if bi==P{goto r
}
s: *_i32(a,uint32(c)+204)=18958
*_i32(a,uint32(c)+144)=D
*_i32(a,uint32(c)+140)=E
Q=0
*_i32(a,uint32(c)+132)=Q
*_i32(a,uint32(c)+16)=Q
*_i32(a,uint32(c)+8)=Q
*_i64(a,uint32(c))=0
*_i32(a,uint32(c)+208)=c
bj=Fn30003(m,c+132,j,ai)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj!=0{goto t
}
br= *_i32(a,uint32(c)+288)
Fn38023(m,br)
a=m.M
bs= *_i32(a,uint32(c)+292)
Fn38023(m,bs)
a=m.M
o=0
*_i64(a,uint32(c)+184)=o
*_i64(a,uint32(c)+288)=o
*_i64(a,uint32(c)+148)=o
*_i64(a,uint32(c)+156)=o
*_i64(a,uint32(c)+164)=o
*_i32(a,uint32(c)+172)=0
u:bt= *_i32(a,uint32(c))
Fn38023(m,bt)
a=m.M
ap=0
*_i32(a,uint32(L))=ap
v=ap
d:m.G0=c+304
w=v
v:if w==0{goto w
}
bu= *_i32(a,uint32(i)+12)
aq=Fn2654(m,bu,w,h)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *_i32(a,uint32(i)+12)
Fn38023(m,bw)
a=m.M
ar=9742687
if aq<0{R=ar
goto f
}
if w==aq{goto x
}
R=ar
f:Fn2708(m,R,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
x:Fn11415(m,j)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
b:m.G0=i+16
bz= *_i32(a,uint32(h)+24)
m.T0[bz].(func(*base.Module,int32))(m,h)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
c:m.G0=f+48
return
g:base.Wasm_trap_unreachable()
for{}
a:return
h: *_i32(a,uint32(l1)+8)=2
goto c
i:Fn11511(m,3,9425809,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(h)+24)
m.T0[aH].(func(*base.Module,int32))(m,h)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto c
j:Fn2708(m,8694254,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
k:z=80
goto l
m:aW= *_i32(a,uint32(g)+4)
B=aW
p=j
T=A
C=0
y:if 0<B{goto z
}
af=B
ag=p
t=T
A:ah=C+1
if ah<t{B=af
p=ag
T=t
C=ah
goto y
}
D=t
goto n
z:U=0
q=U
V=U
B:r=p+q
W=2
aX= *_i32(a,uint32(g)+uint32(_consts[34]))
aY= *_i32(a,uint32(aX+C<<(uint(W)%32)))
s= *_i32(a,uint32(aY+q))
*_u8(a,uint32(r+W))=uint8(s)
X=1
aZ=int32(uint32(s)>>8)
*_u8(a,uint32(r+X))=uint8(aZ)
a0=int32(uint32(s)>>16)
*_u8(a,uint32(r))=uint8(a0)
Y=int32(uint32(s)>>24)
Z=127
aa=Y&Z
if aa!=Z{goto C
}
ab=0
D: *_u8(a,uint32(r+3))=uint8(ab)
ac=q+4
ad=V+1
ae= *_i32(a,uint32(g)+4)
if ad<ae{q=ac
V=ad
goto B
}
a1= *_i32(a,uint32(g)+8)
af=ae
ag=p+ac
t=a1
goto A
C:ab=int32(uint32(aa)>>6)|Y<<(uint(X)%32)^ -1
goto D
o:F=0
a2=m.G0
b=a2-304
m.G0=b
G=i+12
if G==F{u=F
goto e
}
d=b+16
if d!=0{goto E
}
aj=0
F:if aj==0{u=F
goto e
}
I=b+132
J=0
base.MemoryFill(m,I,J,int32(172))
*_i32(a,uint32(b)+204)=18957
a4= *_i32(a,uint32(I)+92)
if a4==J{goto G
}
H: *_i32(a,uint32(b)+204)=18958
*_i32(a,uint32(b)+144)=D
*_i32(a,uint32(b)+140)=E
ak=1
*_i32(a,uint32(b)+132)=ak
*_i32(a,uint32(b)+16)=ak
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
*_i32(a,uint32(b)+208)=b
a5=Fn30003(m,b+132,j,ai)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5!=0{goto I
}
bd= *_i32(a,uint32(b)+288)
Fn38023(m,bd)
a=m.M
be= *_i32(a,uint32(b)+292)
Fn38023(m,be)
a=m.M
l=0
*_i64(a,uint32(b)+184)=l
*_i64(a,uint32(b)+288)=l
*_i64(a,uint32(b)+148)=l
*_i64(a,uint32(b)+156)=l
*_i64(a,uint32(b)+164)=l
*_i32(a,uint32(b)+172)=0
J:bf= *_i32(a,uint32(b))
Fn38023(m,bf)
a=m.M
am=0
*_i32(a,uint32(G))=am
u=am
e:m.G0=b+304
w=u
goto v
E:x=0
*_i64(a,uint32(d)+16)=x
*_f32(a,uint32(d)+4)=float32(70)
*_i64(a,uint32(d)+32)=60
*_i64(a,uint32(d)+8)=4
at=429496729600
*_i64(a,uint32(d)+108)=at
*_i64(a,uint32(d)+24)=214748364804
*_i64(a,uint32(d)+64)=x
*_i64(a,uint32(d)+72)=x
*_i64(a,uint32(d)+40)=1
*_i64(a,uint32(d)+56)=4294967396
*_i64(a,uint32(d)+48)=4294967297
H=0
*_i32(a,uint32(d))=H
*_i32(a,uint32(d)+96)=H
*_i64(a,uint32(d)+88)=at
*_i64(a,uint32(d)+80)=x
*_i32(a,uint32(d)+104)=H
a3=Fn30000(m,d)
a=m.M
aj=a3
goto F
G: *_i32(a,uint32(I)+92)=J
goto H
I:a7=Fn30146(m,b+16,b+132)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(b)+288)
Fn38023(m,a9)
a=m.M
ba= *_i32(a,uint32(b)+292)
Fn38023(m,ba)
a=m.M
k=0
*_i64(a,uint32(b)+184)=k
*_i64(a,uint32(b)+288)=k
*_i64(a,uint32(b)+148)=k
*_i64(a,uint32(b)+156)=k
*_i64(a,uint32(b)+164)=k
al=0
*_i32(a,uint32(b)+172)=al
if a7==al{goto J
}
bb= *_i32(a,uint32(b))
*_i32(a,uint32(G))=bb
bc= *_i32(a,uint32(b)+4)
u=bc
goto e
p:y=0
*_i64(a,uint32(e)+16)=y
*_f32(a,uint32(e)+4)=base.F32_convert_i32_s(z)
*_i64(a,uint32(e)+32)=60
*_i64(a,uint32(e)+8)=4
au=429496729600
*_i64(a,uint32(e)+108)=au
*_i64(a,uint32(e)+24)=214748364804
*_i64(a,uint32(e)+64)=y
*_i64(a,uint32(e)+72)=y
*_i64(a,uint32(e)+40)=1
*_i64(a,uint32(e)+56)=4294967396
*_i64(a,uint32(e)+48)=4294967297
N=0
*_i32(a,uint32(e))=N
*_i32(a,uint32(e)+96)=N
*_i64(a,uint32(e)+88)=au
*_i64(a,uint32(e)+80)=y
*_i32(a,uint32(e)+104)=N
bh=Fn30000(m,e)
a=m.M
an=bh
goto q
r: *_i32(a,uint32(O)+92)=P
goto s
t:bl=Fn30146(m,c+16,c+132)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(c)+288)
Fn38023(m,bn)
a=m.M
bo= *_i32(a,uint32(c)+292)
Fn38023(m,bo)
a=m.M
n=0
*_i64(a,uint32(c)+184)=n
*_i64(a,uint32(c)+288)=n
*_i64(a,uint32(c)+148)=n
*_i64(a,uint32(c)+156)=n
*_i64(a,uint32(c)+164)=n
ao=0
*_i32(a,uint32(c)+172)=ao
if bl==ao{goto u
}
bp= *_i32(a,uint32(c))
*_i32(a,uint32(L))=bp
bq= *_i32(a,uint32(c)+4)
v=bq
goto d
w:R=9062302
goto f
}
func Fn2508(m*base.Module,l0 int32,l1 int32){a:=m.M
var ac,G,ad,l,ae,n,c,af,ag,o,ah,H,ai,u,v,I int32
var J,K,p,L,q,N,aj,w,ak,al,am,x,an,ao,ap,y int32
var aq,ar,as,at,au,av,aw,ax,b,ay,O,az,P,z,d,e int32
var r,aA,aB,aC,aD,aE,aF,Q,aG,aH,aI,aJ,aK,j,k,A int32
var R,S,T,U,aL,B,V,W,X,f,Y,aM,Z,aN,aa,aO int32
var ab int32
var aP,C,s,aQ,D,t,g,h,aR,E,aS,aT,i,aU,F,aV float64
var aW float64
ac= *_i32(a,uint32(l0)+28)
if ac!=3{goto h
}
n=l0+48
c= *(*int32)(unsafe.Add(a,_consts[32]))
af=int32(*_u8(a,uint32(l0)+56))
if af==8{goto i
}
w=c
j:if w==0{goto k
}
al= *_i32(a,uint32(w)+4)
Fn11503(m,3,1,al+20,0,n)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
return
h:G=3
Fn11502(m,G,G)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
l=0
Fn11503(m,1,l,l,l,l)
a=m.M
ae=m.ExcPending
if ae==0{return
}
a:return
c:x=l0- -64
an=int32(*_u8(a,uint32(l0)+72))
if an==5{goto l
}
C=Fn11529(m,x,2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if base.F64_eq(C,C)!=0{s=C
goto e
}
Fn11503(m,9,2,0,20,x)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
return
i:if c==0{goto c
}
ag= *_i32(a,uint32(n))
o= *_i32(a,uint32(ag)+16)
if o==c{goto c
}
ah=int32(*_u8(a,uint32(c)+16))
if ah&1!=0{goto m
}
K=o
n:p= *_i32(a,uint32(K)+8)
L=base.B2i32(p==c)
if p==c{q=L
goto d
}
if p!=0{K=p
goto n
}
q=L
d:N=q
o:if N!=0{goto c
}
aj= *(*int32)(unsafe.Add(a,_consts[32]))
w=aj
goto j
m:H= *_i32(a,uint32(o)+312)
if H==0{goto p
}
ai= *_i32(a,uint32(o)+328)
u=ai
v=H-1
q:I= *_i32(a,uint32(u))
J=base.B2i32(I==c)
if I==c{q=J
goto d
}
if v!=0{u=u+4
v=v-1
goto q
}
q=J
goto d
p:N=0
goto o
k:Fn11503(m,9,1,0,18,n)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
return
e:y=l0+80
aq=int32(*_u8(a,uint32(l0)+88))
if aq==5{goto r
}
D=Fn11529(m,y,3)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if base.F64_eq(D,D)!=0{t=D
goto f
}
Fn11503(m,9,3,0,20,y)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
return
l:aP= *_f64(a,uint32(x))
s=aP
goto e
f:if base.F64_le(s,float64(0))!=0{goto s
}
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(s)<<1){goto t
}
if base.F64_le(t,float64(0))!=0{goto u
}
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(t)<<1){goto v
}
g=base.F64_div(s,t)
ax= *_i32(a,uint32(n))
b= *_i32(a,uint32(ax-8))
ay= *_i32(a,uint32(b)+uint32(_consts[33]))
if ay!=0{goto w
}
X= *_i32(a,uint32(b)+12)
if 0<X{goto x
}
g: *_i32(a,uint32(l1)+8)=3
return
r:aQ= *_f64(a,uint32(y))
t=aQ
goto f
s:Fn11511(m,2,9435437,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
return
t:Fn11511(m,2,8890024,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
return
u:Fn11511(m,3,9435437,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
return
v:Fn11511(m,3,8890024,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
return
w:O= *_i32(a,uint32(b)+8)
if 0<O{goto y
}
z: *_i32(a,uint32(l1)+8)=3
return
y:az= *_i32(a,uint32(b)+4)
P=O
z=az
d=0
A:if 0<z{goto B
}
B=P
V=z
C:W=d+1
if W<B{P=B
z=V
d=W
goto A
}
goto z
B:e=0
D:r=0
aA= *_i32(a,uint32(b)+uint32(_consts[35]))
if d<aA{j=r
goto b
}
aB= *_i32(a,uint32(b)+uint32(_consts[36]))
if aB<d{j=r
goto b
}
aC= *_i32(a,uint32(b)+uint32(_consts[37]))
if e<aC{j=r
goto b
}
aD= *_i32(a,uint32(b)+uint32(_consts[38]))
if aD<e{j=r
goto b
}
aE= *_i32(a,uint32(b)+uint32(_consts[33]))
if aE!=0{goto E
}
aI= *_i32(a,uint32(b))
aJ= *_i32(a,uint32(aI+d<<2))
aK=int32(*_u8(a,uint32(aJ+e)))
j=aK
b:k=j
F:A=255
h=float64(255)
aR=Fn37887(m,base.F64_div(base.F64_convert_i32_u(k&A),h),g)
a=m.M
E=float64(0.5)
R=16
aS=Fn37887(m,base.F64_div(base.F64_convert_i32_u(int32(uint32(k)>>(uint(R)%32))&A),h),g)
a=m.M
S=8
aT=Fn37887(m,base.F64_div(base.F64_convert_i32_u(int32(uint32(k)>>(uint(S)%32))&A),h),g)
a=m.M
Fn2721(m,b,e,d,k&2130706432+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aR,h),E))+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aS,h),E))<<(uint(R)%32)+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aT,h),E))<<(uint(S)%32))
a=m.M
T=e+1
U= *_i32(a,uint32(b)+4)
if T<U{e=T
goto D
}
aL= *_i32(a,uint32(b)+8)
B=aL
V=U
goto C
E:aF= *_i32(a,uint32(b)+uint32(_consts[34]))
Q=2
aG= *_i32(a,uint32(aF+d<<(uint(Q)%32)))
aH= *_i32(a,uint32(aG+e<<(uint(Q)%32)))
k=aH
goto F
x:f=b+2064
Y=0
G:aM= *_i32(a,uint32(f))
i=float64(255)
aU=Fn37887(m,base.F64_div(base.F64_convert_i32_s(aM),i),g)
a=m.M
F=float64(0.5)
*_i32(a,uint32(f))=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aU,i),F))
Z=f-2048
aN= *_i32(a,uint32(Z))
aV=Fn37887(m,base.F64_div(base.F64_convert_i32_s(aN),i),g)
a=m.M
*_i32(a,uint32(Z))=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aV,i),F))
aa=f-1024
aO= *_i32(a,uint32(aa))
aW=Fn37887(m,base.F64_div(base.F64_convert_i32_s(aO),i),g)
a=m.M
*_i32(a,uint32(aa))=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aW,i),F))
ab=Y+1
if ab<X{f=f+4
Y=ab
goto G
}
goto g
goto g
}
func Fn2823(m*base.Module,l0 int32,l1 int32){a:=m.M
var dP,d,dQ,bX,dR,bY,y,dS,dT,bZ,dU,b0,b1,dV,b2,b3 int32
var dW,dX,dY,b4,c,dZ,ao,ap,b5,d0,q,d1,b,b6,aq,d2 int32
var d3,b7,d4,ar,X,b8,as,at,d5,b9,Y,ca,cb,au,cc,cd int32
var d6,ce,cf,G,av,cg,ch,d7,ci,d8,d9,ea,Z,eb,ec,aw int32
var ax,aa,ay,ed,ab,e,H,ac,cj,ck,cl,cm,cn,co,ad,cp int32
var cq,cr,ae,ee,az,aA,ef,cs,ct,eg,eh,af,aB,cu,aC,cv int32
var I,cw,f,cx,z,r,aD,aE,cy,aF,aG,cz,ag,aH,cA,aI int32
var aJ,cB,ah,cC,aK,cD,aL,aM,cE,s,aN,J,cF,cG,cH,ei int32
var cI,cJ,cK,ej,cL,aO,ek,aP,k,el,l,cM,em,en,cN,cO int32
var aQ,cP,cQ,t,n,cR,A,u,aR,aS,cS,aT,aU,cT,ai,aV int32
var cU,aW,aX,cV,aj,cW,aY,cX,aZ,a0,cY,v,a1,a2,cZ,c0 int32
var c1,ak,c2,c3,c4,c5,eo,a3,c6,K,c7,ep,eq,er,es,et int32
var al,c8,g,c9,B,w,a4,a5,da,a6,a7,db,am,a8,dc,a9 int32
var ba,dd,an,de,bb,df,bc,bd,dg,x,be,C,L,N,eu,bf int32
var bg,bh,ev,dh,di int32
var ew,o,dj,dk,ex,ey,dl,dm,ez,dn,do,eA,bi,dp,eB,dq int64
var eC,dr,ds,eD,dt,du,D,h,bj,dv,bk,eE,O,bl,bm,bn int64
var dw,bo,eF,P,bp,bq,br,dx,bs,eG,Q,bt,bu,E,i,bv int64
var dy,bw,eH,R,bx,by,bz,dz,bA,eI,S,bB,bC,bD,dA,bE int64
var eJ,T,bF,bG,p,dB,dC,eK,eL,dD,dE,eM,dF,dG,eN,bH int64
var dH,eO,dI,eP,dJ,dK,dL,bI,bJ,eQ,bK,F,j,bL,dM,bM int64
var eR,U,bN,bO,bP,dN,bQ,eS,V,bR,bS,bT,dO,bU,eT,W int64
var bV,bW int64
dP=m.G0
d=dP-16
m.G0=d
dQ= *_i32(a,uint32(l0)+28)
if dQ!=1{goto C
}
y=l0+48
dS=Fn2785(m,y,d+12,1,0)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if dS!=0{goto D
}
bZ=1
dU= *(*int32)(unsafe.Add(a,_consts[39]))
if dU!=0{ao=y
ap=bZ
goto t
}
b0=int32(*_u8(a,uint32(y)+8))
if b0==10{goto E
}
b2=y
b3=b0
F:switch b3&255-2{case 0:goto G
case 1:goto H
case 2:goto I
case 3:goto J
case 4:goto K
case 5:goto L
case 6:goto M
case 7:goto N
case 8,9,13,15:goto O
case 10:goto P
case 11:goto Q
case 12:goto R
case 14:goto S
case 16:goto T
case 17:goto U
default:b4=8793884
}
V:c=b4
b: *_i32(a,uint32(d))=c
Fn11510(m,1,8752155,d)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
ao=y
ap=bZ
t:b5=0
Fn11503(m,1,ap,b5,b5,ao)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
di=d
W:m.G0=di+16
return
D:q= *_i32(a,uint32(d)+12)
d1=m.G0
b=d1-48
m.G0=b
b6=1
aq= *_i32(a,uint32(q))
switch aq{case 0:bf=b
bg=b6
bh=d
goto g
case 1:goto X
default:}
if 76695843<=aq{goto h
}
Y:b7=Fn31610(m,b,aq)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if b7!=0{goto Z
}
ar=0
X= *_i32(a,uint32(q))
if X==ar{goto aa
}
b8= *_i32(a,uint32(q)+12)
if X<=0{Y=ar
goto u
}
as=b8
at=ar
ab:d5= *_i32(a,uint32(as))
if d5!=0{Y=at
goto u
}
b9=at+1
if X!=b9{as=as+4
at=b9
goto ab
}
Y=X
u:ca=Y*28
cb= *_i32(a,uint32(b8+Y<<2))
if cb&1==0{goto ac
}
cf=ca
ad:G=cf
ae:ew=int64(*_i32(a,uint32(q)))
if uint64(ew*28)<=uint64(base.I64_extend_i32_u(G)){goto af
}
ci=Fn31603(m,q,G,b,0)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
if ci==0{goto v
}
if ci!= -2{goto h
}
Fn14149(m,9722699)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
C:bX=1
Fn11502(m,bX,bX)
a=m.M
dR=m.ExcPending
if dR==0{bY=0
ao=bY
ap=bY
goto t
}
a:return
T:b4=8787396
goto V
H:c=8879606
goto b
G:c=8905609
goto b
O:base.Wasm_trap_unreachable()
for{}
U:c=8524527
goto b
S:c=9023364
goto b
R:c=9017202
goto b
L:c=8423666
goto b
Q:c=8952703
goto b
P:c=8952984
goto b
N:c=8987399
goto b
K:c=8850815
goto b
J:c=8524692
goto b
I:c=8482294
goto b
M:dW= *_i32(a,uint32(b2))
dX= *_i32(a,uint32(dW)+16)
dY= *_i32(a,uint32(dX)+4)
c=dY+20
goto b
E:b1= *_i32(a,uint32(y))
dV=int32(*_u8(a,uint32(b1)+16))
b2=b1+8
b3=dV
goto F
ag:if bg!=0{goto ah
}
dh=2
ai: *_i32(a,uint32(l1)+8)=dh
di=bh
goto W
h:Fn14151(m)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:m.G0=bf+48
goto ag
X:d2= *_i32(a,uint32(q)+12)
d3= *_i32(a,uint32(d2))
if d3!=1{goto Y
}
bf=b
bg=b6
bh=d
goto g
v:Z=0
*_i32(a,uint32(b)+8)=Z
if G==1{C=b
L=Z
N=d
goto f
}
eb= *_i32(a,uint32(b)+12)
ec= *_i32(a,uint32(b))
aw=ec
ax=3
aa=G
ay=eb
aj:if aw==1{goto ak
}
al:o=base.I64_extend_i32_u(ax)
ab=0
e=aw
H=ay
am:if 0<e{goto an
}
ao:ae= *_i32(a,uint32(b))
if 0<ae{goto ap
}
if ae!=0{goto w
}
aq: *_i32(a,uint32(b)+8)=0
w:eg= *_i32(a,uint32(b)+12)
eh= *_i32(a,uint32(b))
ab=ab+1
e=eh
H=eg
goto am
ar:Fn14149(m,9722699)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
Z:if b7== -2{goto ar
}
goto h
aa:G=0
goto ae
ac:au=cb
cc=ca
as:cd=au&15
d6= *_i32(a,uint32(cd<<2)+uint32(_consts[40]))
ce=d6+cc
if cd==0{au=int32(uint32(au)>>4)
cc=ce
goto as
}
cf=ce
goto ad
af:av=0
*_i32(a,uint32(b))=av
*_i32(a,uint32(b)+8)=av
cg= *_i32(a,uint32(b)+4)
if cg<=av{goto x
}
ch=cg<<2
if ch==0{goto x
}
d7= *_i32(a,uint32(b)+12)
base.MemoryFill(m,d7,int32(0),ch)
x:goto v
f:Fn31597(m,C)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
bf=C
bg=L
bh=N
goto g
at:switch J{case 0:goto au
case 1:C=b
L=Z
N=d
goto f
default:cL=J
aO=J
}
av:ek= *_i32(a,uint32(q)+8)
if ek==1{goto aw
}
aP=2
ax:if uint32(aO)<uint32(aP){C=b
L=Z
N=d
goto f
}
k=aP
ay:el=base.I32_rem_u_s(cL,k)
if el!=0{al=0
goto y
}
l= *_i32(a,uint32(b))
if l==1{goto az
}
aA:if uint32(k)<=9999{goto aB
}
aC:Fn14153(m,b+32,b+16)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
Fn14193(m,b+32,b+16,b,base.I64_extend_i32_u(k))
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
er= *_i32(a,uint32(b)+16)
Fn31597(m,b+32)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
Fn31597(m,b+16)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
al=base.B2i32(er==0)
y:c8=k
aD:g=c8+1
if uint32(g)<2{goto i
}
c9=1
if base.B2i32(g&c9==0)&base.B2i32(g!=2)!=0{goto i
}
if g==2{x=c9
goto c
}
B=g-1
F=base.I64_extend_i32_u(B)
j=base.I64_extend_i32_u(g)
w=base.I32_ctz(B)
a4=int32(uint32(B)>>(uint(w)%32))
bL=1
a5=a4
dM=2
aE:bM=base.I64_rem_u_s(dM,j)
if a5&1!=0{goto aF
}
U=bL
aG:da=int32(uint32(a5)>>1)
if da!=0{bL=U
a5=da
dM=bM*bM
goto aE
}
a6=base.B2i32(B==base.I32_wrap_i64(U))|base.B2i32(U==1)
if uint32(w)<2{am=a6
goto j
}
if a6!=0{am=a6
goto j
}
bN=U
a7=2
aH:bO=base.I64_rem_u_s(bN*bN,j)
db=base.B2i32(bO==F)
if uint32(w)<=uint32(a7){am=db
goto j
}
if bO!=F{bN=bO
a7=a7+1
goto aH
}
am=db
j:if am==0{goto i
}
if g==7{goto aI
}
bP=1
a8=a4
dN=7
aJ:bQ=base.I64_rem_u_s(dN,j)
if a8&1!=0{goto aK
}
V=bP
aL:dc=int32(uint32(a8)>>1)
if dc!=0{bP=V
a8=dc
dN=bQ*bQ
goto aJ
}
a9=base.B2i32(B==base.I32_wrap_i64(V))|base.B2i32(V==1)
if uint32(w)<2{an=a9
goto k
}
if a9!=0{an=a9
goto k
}
bR=V
ba=2
aM:bS=base.I64_rem_u_s(bR*bR,j)
dd=base.B2i32(bS==F)
if uint32(w)<=uint32(ba){an=dd
goto k
}
if bS!=F{bR=bS
ba=ba+1
goto aM
}
an=dd
k:de=0
if an==de{x=de
goto c
}
if g==61{goto aN
}
bT=1
dO=61
bb=a4
aO:bU=base.I64_rem_u_s(dO,j)
if bb&1!=0{goto aP
}
W=bT
aQ:df=int32(uint32(bb)>>1)
if df!=0{bT=W
dO=bU*bU
bb=df
goto aO
}
bc=base.B2i32(B==base.I32_wrap_i64(W))|base.B2i32(W==1)
if uint32(w)<2{x=bc
goto c
}
if bc!=0{x=bc
goto c
}
bd=2
bV=W
aR:bW=base.I64_rem_u_s(bV*bV,j)
dg=base.B2i32(bW==F)
if uint32(w)<=uint32(bd){x=dg
goto c
}
if bW!=F{bd=bd+1
bV=bW
goto aR
}
x=dg
c:be=x
z:if be==0{c8=g
goto aD
}
if(base.B2i32(uint32(aO)<uint32(g))|al)&1==0{k=g
goto ay
}
C=b
L=al
N=d
goto f
l:goto at
ak:ed= *_i32(a,uint32(ay))
if ed==1{J=aa
goto l
}
goto al
aS:if ab!=0{goto aT
}
I=aa
aU:cw=ax
aV:f=cw+1
if uint32(f)<2{goto m
}
cx=1
if base.B2i32(f&cx==0)&base.B2i32(f!=2)!=0{goto m
}
if f==2{s=cx
goto d
}
z=f-1
D=base.I64_extend_i32_u(z)
h=base.I64_extend_i32_u(f)
r=base.I32_ctz(z)
aD=int32(uint32(z)>>(uint(r)%32))
bj=1
aE=aD
dv=2
aW:bk=base.I64_rem_u_s(dv,h)
if aE&1!=0{goto aX
}
O=bj
aY:cy=int32(uint32(aE)>>1)
if cy!=0{bj=O
aE=cy
dv=bk*bk
goto aW
}
aF=base.B2i32(z==base.I32_wrap_i64(O))|base.B2i32(O==1)
if uint32(r)<2{ag=aF
goto n
}
if aF!=0{ag=aF
goto n
}
bl=O
aG=2
aZ:bm=base.I64_rem_u_s(bl*bl,h)
cz=base.B2i32(bm==D)
if uint32(r)<=uint32(aG){ag=cz
goto n
}
if bm!=D{bl=bm
aG=aG+1
goto aZ
}
ag=cz
n:if ag==0{goto m
}
if f==7{goto a0
}
bn=1
aH=aD
dw=7
a1:bo=base.I64_rem_u_s(dw,h)
if aH&1!=0{goto a2
}
P=bn
a3:cA=int32(uint32(aH)>>1)
if cA!=0{bn=P
aH=cA
dw=bo*bo
goto a1
}
aI=base.B2i32(z==base.I32_wrap_i64(P))|base.B2i32(P==1)
if uint32(r)<2{ah=aI
goto o
}
if aI!=0{ah=aI
goto o
}
bp=P
aJ=2
a4:bq=base.I64_rem_u_s(bp*bp,h)
cB=base.B2i32(bq==D)
if uint32(r)<=uint32(aJ){ah=cB
goto o
}
if bq!=D{bp=bq
aJ=aJ+1
goto a4
}
ah=cB
o:cC=0
if ah==cC{s=cC
goto d
}
if f==61{goto a5
}
br=1
dx=61
aK=aD
a6:bs=base.I64_rem_u_s(dx,h)
if aK&1!=0{goto a7
}
Q=br
a8:cD=int32(uint32(aK)>>1)
if cD!=0{br=Q
dx=bs*bs
aK=cD
goto a6
}
aL=base.B2i32(z==base.I32_wrap_i64(Q))|base.B2i32(Q==1)
if uint32(r)<2{s=aL
goto d
}
if aL!=0{s=aL
goto d
}
aM=2
bt=Q
a9:bu=base.I64_rem_u_s(bt*bt,h)
cE=base.B2i32(bu==D)
if uint32(r)<=uint32(aM){s=cE
goto d
}
if bu!=D{aM=aM+1
bt=bu
goto a9
}
s=cE
d:aN=s
A:if aN==0{cw=f
goto aV
}
if 999<uint32(f){J=I
goto l
}
if I!=1{aw=e
ax=f
aa=I
ay=H
goto aj
}
J=I
goto l
an:dj=0
if e!=1{goto ba
}
dp=dj
co=e
bb:eB=int64(*_u32(a,uint32(H+co<<2-4)))
dq=eB|dp<<28
eC=base.I64_div_u_s(dq,o)
dr=dq-eC&4294967295*o
bc:if base.I32_wrap_i64(dr)!=0{goto aS
}
ds=0
ad=H+e<<2-4
cp=e+1
bd:eD=int64(*_u32(a,uint32(ad)))
dt=eD|ds<<28
du=base.I64_div_u_s(dt,o)
*_u32(a,uint32(ad))=uint32(du)
cq=1
cr=cp-cq
if uint32(cq)<uint32(cr){ds=dt-du&4294967295*o
ad=ad-4
cp=cr
goto bd
}
goto ao
ba:dk=dj
ac=H+e<<2-8
cj=e
ck=e&2147483646
be:ex=int64(*_u32(a,uint32(ac)))
ey=int64(*_u32(a,uint32(ac+4)))
dl=28
dm=ey|dk<<(uint(dl)%64)
ez=base.I64_div_u_s(dm,o)
dn=4294967295
do=ex|(dm-ez&dn*o)<<(uint(dl)%64)
eA=base.I64_div_u_s(do,o)
bi=do-eA&dn*o
cl=2
cm=cj-cl
cn=ck-cl
if cn!=0{dk=bi
ac=ac-8
cj=cm
ck=cn
goto be
}
if e&1==0{dr=bi
goto bc
}
dp=bi
co=cm
goto bb
ap:ee= *_i32(a,uint32(b)+12)
az=ee+ae<<2-4
aA=ae+1
bf:ef= *_i32(a,uint32(az))
if ef!=0{goto w
}
*_i32(a,uint32(b))=aA-2
cs=1
ct=aA-cs
if cs<ct{az=az-4
aA=ct
goto bf
}
goto aq
aT:aB=ab
aC=aa
af=aB
cu=aC
bg:cv=base.I32_rem_u_s(cu,af)
if cv!=0{aB=cv
aC=af
af=aB
cu=aC
goto bg
}
I=af
goto aU
m:s=0
goto d
aX:eE=base.I64_rem_u_s(bj*bk,h)
O=eE
goto aY
a0:aN=1
goto A
a2:eF=base.I64_rem_u_s(bn*bo,h)
P=eF
goto a3
a5:aN=1
goto A
a7:eG=base.I64_rem_u_s(br*bs,h)
Q=eG
goto a8
au:cF= *_i32(a,uint32(b))
if cF==0{goto bh
}
cG=cF-1
cH=cG*28
ei= *_i32(a,uint32(b)+12)
cI= *_i32(a,uint32(ei+cG<<2))
if cI!=0{goto bi
}
cJ=cH
bj:cK=cJ
bk:ej=base.I32_div_u_s(cK,int32(9))
cL=0
aO=ej+1
goto av
bh:cK=0
goto bk
bi:cJ=cH-base.I32_clz(cI)+32
goto bj
aw:aP=3
goto ax
az:cM=1
em= *_i32(a,uint32(b)+12)
en= *_i32(a,uint32(em))
if en==cM{C=b
L=cM
N=d
goto f
}
goto aA
aB:cN=1
cO= *_i32(a,uint32(b)+12)
aQ=0
cP=cN
bl:cQ=cP-1
bm:t=cQ+k
n=t+1
if uint32(n)<2{goto p
}
cR=1
if base.B2i32(n&cR==0)&base.B2i32(n!=2)!=0{goto p
}
if n==2{v=cR
goto e
}
A=n-1
E=base.I64_extend_i32_u(A)
i=base.I64_extend_i32_u(n)
u=base.I32_ctz(A)
aR=int32(uint32(A)>>(uint(u)%32))
bv=1
aS=aR
dy=2
bn:bw=base.I64_rem_u_s(dy,i)
if aS&1!=0{goto bo
}
R=bv
bp:cS=int32(uint32(aS)>>1)
if cS!=0{bv=R
aS=cS
dy=bw*bw
goto bn
}
aT=base.B2i32(A==base.I32_wrap_i64(R))|base.B2i32(R==1)
if uint32(u)<2{ai=aT
goto q
}
if aT!=0{ai=aT
goto q
}
bx=R
aU=2
bq:by=base.I64_rem_u_s(bx*bx,i)
cT=base.B2i32(by==E)
if uint32(u)<=uint32(aU){ai=cT
goto q
}
if by!=E{bx=by
aU=aU+1
goto bq
}
ai=cT
q:if ai==0{goto p
}
if n==7{goto br
}
bz=1
aV=aR
dz=7
bs:bA=base.I64_rem_u_s(dz,i)
if aV&1!=0{goto bt
}
S=bz
bu:cU=int32(uint32(aV)>>1)
if cU!=0{bz=S
aV=cU
dz=bA*bA
goto bs
}
aW=base.B2i32(A==base.I32_wrap_i64(S))|base.B2i32(S==1)
if uint32(u)<2{aj=aW
goto r
}
if aW!=0{aj=aW
goto r
}
bB=S
aX=2
bv:bC=base.I64_rem_u_s(bB*bB,i)
cV=base.B2i32(bC==E)
if uint32(u)<=uint32(aX){aj=cV
goto r
}
if bC!=E{bB=bC
aX=aX+1
goto bv
}
aj=cV
r:cW=0
if aj==cW{v=cW
goto e
}
if n==61{goto bw
}
bD=1
dA=61
aY=aR
bx:bE=base.I64_rem_u_s(dA,i)
if aY&1!=0{goto by
}
T=bD
bz:cX=int32(uint32(aY)>>1)
if cX!=0{bD=T
dA=bE*bE
aY=cX
goto bx
}
aZ=base.B2i32(A==base.I32_wrap_i64(T))|base.B2i32(T==1)
if uint32(u)<2{v=aZ
goto e
}
if aZ!=0{v=aZ
goto e
}
a0=2
bF=T
bA:bG=base.I64_rem_u_s(bF*bF,i)
cY=base.B2i32(bG==E)
if uint32(u)<=uint32(a0){v=cY
goto e
}
if bG!=E{a0=a0+1
bF=bG
goto bA
}
v=cY
e:a1=v
B:if a1==0{cQ=t
goto bm
}
a2=1
cZ=t+a2
if l<=0{K=a2
goto s
}
p=base.I64_extend_i32_u(cZ)
dB=0
if l!=1{goto bB
}
c5=l
dH=dB
bC:eO=int64(*_u32(a,uint32(cO+c5<<2-4)))
dI=eO|dH<<28
eP=base.I64_div_u_s(dI,p)
dJ=dI-eP&4294967295*p
bD:dK=dJ&4294967295
if dK==0{K=a2
goto s
}
if uint32(t)<uint32(k){goto bE
}
eo=base.I32_div_u_s(t,k)
dL=dK
a3=eo
bI=base.I64_extend_i32_u(base.B2i32(t!=0))
bF:bJ=base.I64_rem_u_s(dL,p)
if a3&1!=0{goto bG
}
bK=bI
bH:c6=int32(uint32(a3)>>1)
if c6!=0{dL=bJ*bJ
a3=c6
bI=bK
goto bF
}
K=base.B2i32(bK==1)
s:if uint32(aQ)<=1{goto bI
}
bJ:c7=0
if K==c7{al=c7
goto y
}
goto aC
p:v=0
goto e
bo:eH=base.I64_rem_u_s(bv*bw,i)
R=eH
goto bp
br:a1=1
goto B
bt:eI=base.I64_rem_u_s(bz*bA,i)
S=eI
goto bu
bw:a1=1
goto B
by:eJ=base.I64_rem_u_s(bD*bE,i)
T=eJ
goto bz
bB:c0=l&2147483646
c1=l
dC=dB
ak=cO+l<<2-8
bK:eK=int64(*_u32(a,uint32(ak)))
eL=int64(*_u32(a,uint32(ak+4)))
dD=28
dE=eL|dC<<(uint(dD)%64)
eM=base.I64_div_u_s(dE,p)
dF=4294967295
dG=eK|(dE-eM&dF*p)<<(uint(dD)%64)
eN=base.I64_div_u_s(dG,p)
bH=dG-eN&dF*p
c2=2
c3=c1-c2
c4=c0-c2
if c4!=0{c0=c4
c1=c3
dC=bH
ak=ak-8
goto bK
}
if l&cN==0{dJ=bH
goto bD
}
c5=c3
dH=bH
goto bC
bE:K=base.B2i32(t!=0)
goto s
bG:eQ=base.I64_rem_u_s(bJ*bI,p)
bK=eQ
goto bH
bI:if K!=0{aQ=aQ+1
cP=cZ
goto bl
}
goto bJ
i:x=0
goto c
aF:eR=base.I64_rem_u_s(bL*bM,j)
U=eR
goto aG
aI:be=1
goto z
aK:eS=base.I64_rem_u_s(bP*bQ,j)
V=eS
goto aL
aN:be=1
goto z
aP:eT=base.I64_rem_u_s(bT*bU,j)
W=eT
goto aQ
ah:dh=3
goto ai
}
func Fn3373(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,a1,b,a2,a3,a4,a5,h,V,W,a6,x,X,Y,y,z int32
var Z,aa,a7,ab,ac,ad,ae,af,ag,ah,d,e,ai,aj,a8,ak int32
var al,a9,am,an,ba,ao,ap,bb,aq,ar,A,bc,f,D,E,F int32
var bd,G,as,l,be,at,bf,au,av,B,aw,H,bg,ax,ay,bh int32
var bi,i,j,I,J,az,aA,aB,bj,aC,aD,n,q,r,bk,aE int32
var bl,aF,bm,bn,bo,aG,bp,aH,bq,br,bs,bt,bu,bv,bw,bx int32
var aI,s,by,bz,t,c,bA,bB,bC,aJ,u,bD,bE,aK,aL,bF int32
var bG,K,bH,bI,bJ,bK,aM,bL,o,p,L,N,aN,O,P,aO int32
var aP,aQ,aR,bM,bN,bO,bP,bQ,bR,aS,bS,bT,bU,bV,bW,bX int32
var bY,bZ,aT,b0,b1,b2,b3,b4,b5,b6,b7,b8,g,b9,ca,cb int32
var aU,cc,v,cd,ce,cf,aV,aW,w,cg,aX,ch,Q,R,S,T int32
var ci int32
var cj,ck,cl,cm,cn,co,cp,aY,cq,cr,cs,ct,cu,cv int64
var C,aZ,a0,U float64
_,_,_=bt,bD,bJ
k=0
a1=m.G0
b=a1-192
m.G0=b
*_i32(a,uint32(b)+44)=k
Fn3096(m,k)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if l2==0{goto k
}
a3= *_i32(a,uint32(l0)+28)
if uint32(a3)<3{goto k
}
Fn13870(m,8192,9088678,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *(*int32)(unsafe.Add(a,_consts[39]))
if a5!=0{goto b
}
k:h= *_i32(a,uint32(l0)+28)
if uint32(h)<=6{goto r
}
s:Fn13879(m,8536350,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
b:m.G0=b+192
return
a:return
t:f= *_i32(a,uint32(l0)+28)
if f<=0{goto l
}
D=f<<4+b+88
E=k
F=f
u:bd=int32(*_u8(a,uint32(D)))
if bd==1{goto v
}
l=E+f
if l==4{goto w
}
if 2<uint32(l){goto x
}
l:if 7<=uint32(f){goto y
}
if f==0{goto z
}
B=l0+48
aw=int32(*_u8(a,uint32(l0)+56))
if aw!=8{goto A
}
bi= *_i32(a,uint32(B))
i=bi
j=k
g:I=0
if f==1{n=I
q=i
r=j
goto e
}
J=l0- -64
az=int32(*_u8(a,uint32(l0)+72))
if az!=6{goto B
}
aC= *_i32(a,uint32(J))
if aC==0{n=I
q=i
r=j
goto e
}
aD=aC
C:n=aD+20
q=i
r=j
e:bk= *_i32(a,uint32(l1))
aE=bk-8
bl= *_i32(a,uint32(aE))
if bl==0{goto D
}
E:aX=0
Fn13876(m,aX,9036998,aX)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto b
r:V=b+96
W= *(*int32)(unsafe.Add(a,_consts[41]))
a6= *_i32(a,uint32(W)+28)
if uint32(a6)<uint32(h){A= -1
goto h
}
x=0
if h==x{A=x
goto h
}
X=W+48
Y=h&3
if Y==0{goto F
}
y=V
z=X
Z=Y
G:cj= *_i64(a,uint32(z))
aa=8
a7= *_i32(a,uint32(z+aa))
*_i32(a,uint32(y+aa))=a7
*_i64(a,uint32(y))=cj
ab=16
ac=z+ab
ad=y+ab
ae=Z-1
if ae!=0{y=ad
z=ac
Z=ae
goto G
}
af=ad
ag=ac
ah=h& -4
H:if uint32(h)<4{A=x
goto h
}
d=af
e=ag
ai=ah
I:ck= *_i64(a,uint32(e))
aj=8
a8= *_i32(a,uint32(e+aj))
*_i32(a,uint32(d+aj))=a8
*_i64(a,uint32(d))=ck
ak=16
cl= *_i64(a,uint32(e+ak))
al=24
a9= *_i32(a,uint32(e+al))
*_i32(a,uint32(d+al))=a9
*_i64(a,uint32(d+ak))=cl
am=32
cm= *_i64(a,uint32(e+am))
an=40
ba= *_i32(a,uint32(e+an))
*_i32(a,uint32(d+an))=ba
*_i64(a,uint32(d+am))=cm
ao=48
cn= *_i64(a,uint32(e+ao))
ap=56
bb= *_i32(a,uint32(e+ap))
*_i32(a,uint32(d+ap))=bb
*_i64(a,uint32(d+ao))=cn
aq= -64
ar=ai-4
if ar!=0{d=d-aq
e=e-aq
ai=ar
goto I
}
A=x
h:if A!= -1{goto t
}
goto s
F:af=V
ag=X
ah=h
goto H
i:Fn11503(m,S,R,0,T,Q)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
goto b
c: *_i64(a,uint32(b))=9223372034707292160
Fn11511(m,w,9101494,b)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
goto b
J:w=p+1
goto c
m: *_i32(a,uint32(aV))=aW
goto b
K:w=p+2
goto c
j:if v==0{goto b
}
cd= *_i32(a,uint32(v))
ce= *_i32(a,uint32(cd)+4)
m.T0[ce].(func(*base.Module,int32))(m,v)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto b
n:Fn13803(m,l1)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
v=aU
goto j
o:switch l-3{case 0:goto L
default:case 2:goto M
}
aT=Fn34278(m,256)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if aT==0{g=0
goto d
}
b1= *_i32(a,uint32(b)+48)
b2= *_i32(a,uint32(b)+56)
b3= *_i32(a,uint32(b)+64)
b4= *_i32(a,uint32(b)+72)
b5= *_i32(a,uint32(b)+80)
b6= *_i32(a,uint32(b)+88)
b7=Fn32115(m,aT,b1,b2,b3,b4,b5,b6,b+44)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
g=b7
d:b9= *_i32(a,uint32(b)+44)
ca=Fn3374(m,g,b9)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ca!=0{aV=aG
aW=g
goto m
}
if l2!=0{v=g
goto j
}
aU=g
goto n
p:aN=3
O=b+48+N<<(uint(aN)%32)
P=N+1
aO=F&aN
N:cv= *_i64(a,uint32(O))
if uint64(cv-2147483648)<18446744069414584320{w=P
goto c
}
aP=1
aQ=aO-aP
if aQ!=0{O=O+8
P=P+aP
aO=aQ
goto N
}
goto o
O:o=b+48
p=2
P:cr= *_i64(a,uint32(o))
if uint64(cr-2147483648)<18446744069414584320{goto Q
}
cs= *_i64(a,uint32(o+8))
if uint64(cs-2147483648)<18446744069414584320{w=p
goto c
}
ct= *_i64(a,uint32(o+16))
if uint64(ct-2147483648)<18446744069414584320{goto J
}
cu= *_i64(a,uint32(o+24))
if uint64(cu-2147483648)<18446744069414584320{goto K
}
L=p+4
if 0-l&-4+L!=2{o=o+32
p=L
goto P
}
if l&3==0{goto o
}
N=L-2
goto p
D:aH=Fn3284(m,q,r,0,1)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if aH==0{goto R
}
if n==0{goto S
}
aI=n
T:s=Fn34278(m,256)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if s!=0{goto U
}
V:aM= *_i32(a,uint32(b)+44)
if aM<=0{aV=aE
aW=s
goto m
}
Fn3101(m,aM,8956494)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if l2==0{aU=s
goto n
}
v=s
goto j
x: *_i32(a,uint32(b+36))=b+88
*_i32(a,uint32(b+32))=b+80
*_i32(a,uint32(b)+28)=b+72
*_i32(a,uint32(b)+24)=b- -64
aF=b+48
*_i32(a,uint32(b)+20)=aF|8
*_i32(a,uint32(b)+16)=aF
bm=Fn11538(m,f,8794490,b+16)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm== -1{goto b
}
bo= *_i32(a,uint32(l1))
aG=bo-8
bp= *_i32(a,uint32(aG))
if bp!=0{goto E
}
if l-3!=0{goto O
}
N=0
goto p
v:G=1
as=E-G
if G<f+as+G{D=D-16
E=as
F=F+3
goto u
}
goto l
w:Fn13879(m,9519109,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
y:at=0
Fn11502(m,at,6)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
au=0
Q=at
R=au
S=1
T=au
goto i
z:av=0
n=av
q=av
r=k
goto e
A:H=0
switch aw-1{case 0:i=H
j=k
goto g
default:case 5:goto W
}
ax=1
ay=Fn11520(m,B,ax)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if ay!=0{i=H
j=ay
goto g
}
Q=B
R=ax
S=9
T=35
goto i
W:bg= *_i32(a,uint32(B))
i=H
j=bg
goto g
B:if az==1{n=I
q=i
r=j
goto e
}
aA=2
aB=Fn11520(m,J,aA)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if aB!=0{aD=aB
goto C
}
Q=J
R=aA
S=9
T=5
goto i
R:br= *(*int32)(unsafe.Add(a,_consts[39]))
if br==0{goto X
}
Y:if l2!=0{goto b
}
Fn13803(m,l1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
X:bs= *(*int32)(unsafe.Add(a,_consts[42]))
bt=Fn11970(m,bs,9059657,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto Y
S:bw=Fn3107(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
aI=bw
goto T
U:Fn34412(m,b+48,aI)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
t=b+44
c=Fn31666(m,s,aH,b+48,t)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=1
*_u16(a,uint32(c)+248)=uint16(bB)
*_i64(a,uint32(c)+240)=6794640561433
*_i64(a,uint32(c)+232)= -4420782155791597568
*_i32(a,uint32(c))=25842684
bC=m.G0
aJ=16
u=bC-aJ
m.G0=u
bD=Fn37732(m,u)
a=m.M
co= *_i64(a,uint32(u))
cp= *_i64(a,uint32(u)+8)
m.G0=u+aJ
aY=1000
cq=base.I64_div_s(cp,aY)
C=base.F64_convert_i64_s(co*aY+cq)
bE= *_i32(a,uint32(t))
if bE<=0{goto Z
}
f:bJ=Fn34397(m,b+48)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto V
aa: *_i32(a,uint32(t))=1
goto f
Z:aZ=float64(1.838821689216e+17)
if base.F64_gt(C,aZ)!=0{goto ab
}
a0=float64(-1.84303902528e+17)
if base.F64_lt(C,a0)!=0{goto ac
}
bF=Fn34592(m,C)
a=m.M
if bF!=0{goto aa
}
bG=int32(*_u8(a,uint32(c)+140))
U=C
K=bG
q: *_f64(a,uint32(c)+128)=U
bH=K&240|9
*_u8(a,uint32(c)+140)=uint8(bH)
base.MemoryFill(m,c+4,int32(0),int32(120))
bI=2
*_u8(a,uint32(c)+124)=uint8(bI)
goto f
ab:aK=int32(*_u8(a,uint32(c)+140))
if aK&16!=0{U=aZ
K=aK
goto q
}
*_i32(a,uint32(t))=1
goto f
ac:aL=int32(*_u8(a,uint32(c)+140))
if aL&16!=0{U=a0
K=aL
goto q
}
*_i32(a,uint32(t))=1
goto f
Q:w=p-1
goto c
M:aS=Fn34278(m,256)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if aS==0{g=0
goto d
}
bT= *_i32(a,uint32(b)+48)
bU= *_i32(a,uint32(b)+56)
bV= *_i32(a,uint32(b)+64)
bW= *_i32(a,uint32(b)+72)
bX= *_i32(a,uint32(b)+80)
bY=Fn32114(m,aS,bT,bU,bV,bW,bX,b+44)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
g=bY
goto d
L:aR=Fn34278(m,256)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if aR==0{g=0
goto d
}
bN= *_i32(a,uint32(b)+48)
bO= *_i32(a,uint32(b)+56)
bP= *_i32(a,uint32(b)+64)
bQ=Fn32113(m,aR,bN,bO,bP,b+44)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
g=bQ
goto d
}
func Fn3561(m*base.Module,l0 int32,l1 int32){a:=m.M
var W,X,Y,Z,aa,ab,i,ac,o,ad,w,ae,x,b,af,ag int32
var ah,ai,f,aj,ak,e,al,y,z,am,an,ao,A,ap,B,C int32
var aq,ar,as,at,au,av,aw,ax,p,ay,az,aA,aB,D,aC,aD int32
var aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,E,F,aP,g,aQ int32
var aR,j,aS,aT,aU,G,aV,aW,H,aX,aY,aZ,a0,a1,a2,I int32
var q,a3,a4,c,a5,k,a6,r,s,a7,d,a8,a9,ba,bb,bc int32
var bd,J,K,L,N,be,bf,bg,bh,O,bi,bj,P,bk,bl,Q int32
var bm,bn,bo,t,bp,R,bq,br,bs,bt,h,bu,bv,bw,bx,by int32
var S,bz,l,n,bA,T,bB,bC,bD,U,bE int32
var u,v,V int64
_,_,_,_,_,_,_=at,aw,aF,aI,aT,aX,bw
W=m.G0
X=m.G4
if W-X<65536{goto o
}
Y=m.G0
m.G0=Y-32
Fn3096(m,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0)+28)
if aa!=0{goto p
}
i= *_i32(a,uint32(l0)+16)
Fn3096(m,i-16)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
o=i-8
ad= *_i32(a,uint32(o))
if ad!=0{goto q
}
x=0
b=i-12
af= *_i32(a,uint32(b))
if x<af{h=x
goto c
}
ag= *(*int32)(unsafe.Add(a,_consts[43]))
if ag==2{goto f
}
ah=Fn35370(m,28249392)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{goto f
}
f=Fn34278(m,152)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if f!=0{goto r
}
s: *(*int32)(unsafe.Add(a,_consts[44]))=f
e=Fn34278(m,152)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if e==0{goto t
}
v=0
*_i64(a,uint32(e)+24)=v
ap=0
*_u8(a,uint32(e)+20)=uint8(ap)
*_i64(a,uint32(e)+12)=4294967321
*_i64(a,uint32(e)+32)=v
*_i64(a,uint32(e)+40)=v
*_i64(a,uint32(e)+48)=4785074604081152
*_i32(a,uint32(e)+8)=e+52
*_i32(a,uint32(e)+4)=26253776
*_i32(a,uint32(e))=26253720
*(*int32)(unsafe.Add(a,_consts[45]))=e
B= *(*int32)(unsafe.Add(a,_consts[44]))
if B!=0{goto u
}
*_i32(a,uint32(b))=7
C=e
v:aq=Fn35414(m,C)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn33742(m,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
g: *(*int32)(unsafe.Add(a,_consts[45]))=0
h:aN= *_i32(a,uint32(b))
*(*int32)(unsafe.Add(a,_consts[46]))=aN
Fn35371(m,28249392)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
w:F=0
aP= *_i32(a,uint32(b))
if F<aP{h=F
goto c
}
g=Fn34278(m,28)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if g==0{goto x
}
*_i64(a,uint32(g)+20)=3458764513820540928
*_i64(a,uint32(g)+12)=0
*_i32(a,uint32(g))=25889172
*_i64(a,uint32(g)+4)=281471625854447
aR= *_i32(a,uint32(b))
if 0<aR{goto i
}
j=Fn34278(m,152)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if j!=0{goto y
}
z: *_i32(a,uint32(g)+16)=j
G=Fn34289(m,9844351)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(g)+20)=G
aW= *_i32(a,uint32(g)+16)
if G!=0{goto A
}
H=0
B:if H==0{goto C
}
aX=Fn35455(m,j)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
i:aZ= *_i32(a,uint32(b))
if 0<aZ{goto d
}
a0= *(*int32)(unsafe.Add(a,_consts[47]))
if a0==2{goto j
}
a1=Fn35370(m,28249408)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1==0{goto j
}
I=0
q=Fn35224(m,I,8442830,8592887,21955,I,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(b))
if 0<a4{goto e
}
c=Fn34278(m,32)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if c!=0{goto D
}
P=0
*(*int32)(unsafe.Add(a,_consts[48]))=P
bk= *_i32(a,uint32(b))
if P<bk{goto k
}
*_i32(a,uint32(b))=7
e:bm= *_i32(a,uint32(b))
*(*int32)(unsafe.Add(a,_consts[49]))=bm
Fn35371(m,28249408)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
E:bo= *_i32(a,uint32(b))
if 0<bo{goto d
}
t= *(*int32)(unsafe.Add(a,_consts[48]))
bp= *_i32(a,uint32(t)+16)
*_i32(a,uint32(t)+16)=bp+1
R=t
F: *_i32(a,uint32(g)+12)=R
bq= *_i32(a,uint32(b))
if 0<bq{goto G
}
h=g
c: *_i32(a,uint32(o))=h
bu= *_i32(a,uint32(b))
if 0<bu{goto H
}
S=h
I:bz=m.G0
l=bz-16
m.G0=l
*_i32(a,uint32(l)+12)=0
n=Fn33911(m,S,l+12)
a=m.M
if n!=0{goto J
}
K:m.G0=l+16
T=Fn34278(m,168)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if T==0{goto L
}
bC=Fn33915(m,T)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
U=bC
M: *_i32(a,uint32(i-4))=U
l:bE=m.G0
m.G0=bE+32
return
o:base.Wasm_trap_unreachable()
for{}
a:return
p:Fn11501(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto l
q:w=0
Fn13876(m,w,9036955,w)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto l
f:E= *(*int32)(unsafe.Add(a,_consts[46]))
if E<=0{goto w
}
*_i32(a,uint32(b))=E
h=0
goto c
r:u=0
*_i64(a,uint32(f)+24)=u
ak=0
*_u8(a,uint32(f)+20)=uint8(ak)
*_i64(a,uint32(f)+12)=4294967321
*_i64(a,uint32(f)+32)=u
*_i64(a,uint32(f)+40)=u
*_i64(a,uint32(f)+48)=4785074604081152
*_i32(a,uint32(f)+8)=f+52
*_i32(a,uint32(f)+4)=26253776
*_i32(a,uint32(f))=26253720
goto s
u:at=Fn35488(m,B,28673,10,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *(*int32)(unsafe.Add(a,_consts[45]))
aw=Fn35488(m,av,28673,11,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[44]))
ay= *_i32(a,uint32(b))
if 0<ay{goto N
}
aF=Fn35455(m,p)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *(*int32)(unsafe.Add(a,_consts[45]))
aI=Fn35455(m,aH)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=Fn34497(m,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[50]))=aK
Fn33793(m,3,21954)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto h
t: *_i32(a,uint32(b))=7
y=0
*(*int32)(unsafe.Add(a,_consts[45]))=y
z= *(*int32)(unsafe.Add(a,_consts[44]))
if z==y{goto g
}
am=Fn35414(m,z)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn33742(m,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[44]))=0
A= *(*int32)(unsafe.Add(a,_consts[45]))
if A!=0{C=A
goto v
}
goto g
N:if p!=0{goto O
}
P: *(*int32)(unsafe.Add(a,_consts[44]))=0
D= *(*int32)(unsafe.Add(a,_consts[45]))
if D!=0{goto Q
}
R: *(*int32)(unsafe.Add(a,_consts[45]))=0
goto h
O:az=Fn35414(m,p)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn33742(m,az)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto P
Q:aC=Fn35414(m,D)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn33742(m,aC)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto R
x: *_i32(a,uint32(b))=7
h=0
goto c
y:aT=Fn35403(m,j,0,1114111)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto z
A:H=aW
goto B
C: *_i32(a,uint32(b))=7
goto i
d:R=0
goto F
k: *(*int32)(unsafe.Add(a,_consts[48]))=0
goto e
j:Q= *(*int32)(unsafe.Add(a,_consts[49]))
if Q<=0{goto E
}
*_i32(a,uint32(b))=Q
goto d
S:Fn33793(m,4,21956)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto e
D: *_i32(a,uint32(c)+16)=1
V=0
*_i64(a,uint32(c)+8)=V
k=0
*_u8(a,uint32(c)+4)=uint8(k)
*_i32(a,uint32(c))=k
*_i32(a,uint32(c)+28)=k
*_i64(a,uint32(c)+20)=V
a6= *_i32(a,uint32(b))
if k<a6{goto m
}
*_i32(a,uint32(c)+8)=q
r=0
if q==r{d=r
goto n
}
s= *_i32(a,uint32(q)+4)
if s==0{d=r
goto n
}
a7=Fn35210(m,s)
a=m.M
d=a7+s
n: *_i32(a,uint32(c))=d
a8= *_i32(a,uint32(b))
if 0<a8{goto b
}
if d==0{goto b
}
a9= *_i32(a,uint32(d))
if a9!=944111087{goto b
}
ba=int32(*_u8(a,uint32(d)+4))
if ba!=2{goto b
}
bb=int32(*_u8(a,uint32(d)+5))
if bb!=0{goto b
}
bc=int32(*_u8(a,uint32(d)+6))
if bc!=0{goto b
}
bd=int32(*_u8(a,uint32(d)+7))
if bd==0{goto T
}
b: *_i64(a,uint32(c)+20)=0
*_i32(a,uint32(b))=3
N=0
U: *_i32(a,uint32(c)+28)=N
m: *(*int32)(unsafe.Add(a,_consts[48]))=c
be= *_i32(a,uint32(b))
if be<=0{goto S
}
bf=int32(*_u8(a,uint32(c)+4))
if bf!=0{goto V
}
W: *_i32(a,uint32(c))=0
O= *_i32(a,uint32(c)+8)
if O!=0{goto X
}
Y:Fn33742(m,c)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto k
T: *_i32(a,uint32(c)+28)=0
*_i64(a,uint32(c)+20)=0
J= *_i32(a,uint32(d)+12)
if J!=0{goto Z
}
aa:K= *_i32(a,uint32(d)+20)
if K!=0{goto ab
}
ac:L= *_i32(a,uint32(d)+28)
if L==0{goto m
}
N=d+L
goto U
Z: *_i32(a,uint32(c)+20)=d+J
goto aa
ab: *_i32(a,uint32(c)+24)=d+K
goto ac
V:bg= *_i32(a,uint32(c))
Fn34280(m,bg)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto W
X:Fn35230(m,O)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto Y
G:br= *_i32(a,uint32(g))
bs= *_i32(a,uint32(br)+4)
m.T0[bs].(func(*base.Module,int32))(m,g)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
h=0
goto c
H:bv= *(*int32)(unsafe.Add(a,_consts[42]))
bw=Fn11970(m,bv,8664736,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(o))
S=by
goto I
J: *_i32(a,uint32(n)+24)=805306368
bA= *_i32(a,uint32(n)+8)
*_i32(a,uint32(n)+8)=bA|16
goto K
L: *_i32(a,uint32(b))=7
U=0
goto M
}
func Fn4249(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aI,W,aJ,aK,aL,b,aM,X,y,Y,e,z,Z,l,aN,aa int32
var aO,ab,A,ac,aP,c,aQ,ad,aR,B,aS,ae,aT,aU,aV,aW int32
var af,C,ag,ah,f,D,ai,n,aX,aj,aY,E,ak,o,d,p int32
var g,h,F,al,q,aZ,am,a0,G,an,i,H,ao,r,a1,ap int32
var a2,I,aq,ar,s,as,J,a3,at,au,a4,av,a5,aw,a6,a7 int32
var a8,ax,K,ay,j,L,az,t,a9,aA,ba,aB,N,u,aC,O int32
var aD,v,bb,w,bc,bd,be,bf,P,Q,bg,R,S,aE,T,k int32
var U,aF,x,bh,aG,bi,V,aH int32
_=a3
aI= *_i32(a,uint32(l0)+32)
W= *_i32(a,uint32(aI)+28)
aJ= *_i32(a,uint32(W)+8)
if aJ!=0{goto b
}
aK=int32(*_u8(a,uint32(l0)+128))
if aK!=0{goto b
}
*_i32(a,uint32(W)+8)=l1
aL= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=aL
b: *_i32(a,uint32(l0)+76)=l1
if l1==l2{goto d
}
b=l1
e:aM=int32(*_u8(a,uint32(b)))
switch aM{case 0:goto f
default:P=b
case 13:goto g
case 38:goto h
case 39:goto i
}
c:Q=P+1
if Q!=l2{b=Q
goto e
}
bg= *_i32(a,uint32(l0)+76)
R=Q
S=bg
j:aE= *_i32(a,uint32(l0)+72)
T= *_i32(a,uint32(l0)+68)
k=R-S
if uint32(aE)<uint32(T+k){goto k
}
V=T
aH=S
l:if k!=0{goto m
}
n: *_i32(a,uint32(l0)+68)=k+V
return R
o: *_i32(a,uint32(l0)+124)=2
return l2
p: *_i32(a,uint32(l0)+124)=2
return l2
q: *_i32(a,uint32(l0)+124)=2
return l2
r: *_i32(a,uint32(l0)+124)=2
return l2
s: *_i32(a,uint32(l0)+124)=2
return l2
t: *_i32(a,uint32(l0)+124)=2
return l2
u: *_i32(a,uint32(l0)+124)=2
return l2
d:R=l1
S=l1
goto j
f:a4=int32(*_u8(a,uint32(l0)+128))
if a4==1{goto v
}
ax= *_i32(a,uint32(l0)+72)
K= *_i32(a,uint32(l0)+68)
ay= *_i32(a,uint32(l0)+76)
j=b-ay
if uint32(ax)<uint32(K+j){goto w
}
aB=ay
N=K
x:if j!=0{goto y
}
z: *_i32(a,uint32(l0)+76)=b+1
u=j+N
*_i32(a,uint32(l0)+68)=u
aC= *_i32(a,uint32(l0)+72)
if uint32(aC)<uint32(u+3){goto A
}
w=u
B:bc=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
*_u8(a,uint32(w)+2)=uint8(bc)
bd=int32(*(*uint16)(unsafe.Add(a,_consts[52])))
*_u16(a,uint32(w))=uint16(bd)
*_i32(a,uint32(l0)+68)=w+3
be= *_i32(a,uint32(l0)+44)
Fn3912(m,be,b,45)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
P=b
goto c
g:o= *_i32(a,uint32(l0)+72)
d= *_i32(a,uint32(l0)+68)
p= *_i32(a,uint32(l0)+76)
g=b+1
if uint32(l2)<=uint32(g){goto C
}
i=g-p
if uint32(o)<uint32(d+i){goto D
}
I=d
aq=p
E:if i!=0{goto F
}
G:ar=I+i
*_i32(a,uint32(l0)+68)=ar
s=10
*_u8(a,uint32(ar-1))=uint8(s)
as=b+2
*_i32(a,uint32(l0)+76)=as
J=int32(*_u8(a,uint32(b)+1))
a3=base.B2i32(J==s)
if J==s{goto H
}
at=g
I: *_i32(a,uint32(l0)+76)=at
if J==s{goto J
}
au=b
K:P=au
goto c
h:af= *_i32(a,uint32(l0)+72)
C= *_i32(a,uint32(l0)+68)
ag=b+1
ah= *_i32(a,uint32(l0)+76)
f=ag-ah
if uint32(af)<uint32(C+f){goto L
}
E=C
ak=ah
M:if f!=0{goto N
}
O: *_i32(a,uint32(l0)+4)=3162
*_i32(a,uint32(l0))=3178
*_i32(a,uint32(l0)+68)=f+E
return ag
i:X= *_i32(a,uint32(l0)+72)
y= *_i32(a,uint32(l0)+68)
Y= *_i32(a,uint32(l0)+76)
e=b-Y
if uint32(X)<uint32(y+e){goto P
}
ab=Y
A=y
Q:if e!=0{goto R
}
S:ac=e+A
*_i32(a,uint32(l0)+68)=ac
aP= *_i32(a,uint32(l0)+32)
c= *_i32(a,uint32(aP)+28)
*_i32(a,uint32(c)+12)=b
aQ= *_i32(a,uint32(l0)+64)
ad=ac-aQ
*_i32(a,uint32(c)+24)=ad
aR= *_i32(a,uint32(l0)+24)
B=Fn3779(m,aR,ad+1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(c)+20)=B
if B==0{goto T
}
ae= *_i32(a,uint32(c)+24)
if ae!=0{goto U
}
V:aU= *_i32(a,uint32(c)+20)
aV= *_i32(a,uint32(c)+24)
aW=0
*_u8(a,uint32(aU+aV))=uint8(aW)
*_i32(a,uint32(l0))=3177
return b+1
P:z= *_i32(a,uint32(l0)+64)
Z=e+X-z+4096
l=Fn4328(m,z,Z)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(l0)+64)=l
if l==0{goto u
}
*_i32(a,uint32(l0)+72)=l+Z
aa=l+(y-z)
*_i32(a,uint32(l0)+68)=aa
aO= *_i32(a,uint32(l0)+76)
ab=aO
A=aa
goto Q
a:return 0
R:base.MemoryCopy(m,A,ab,e)
goto S
T: *_i32(a,uint32(l0)+124)=2
return l2
U:aT= *_i32(a,uint32(l0)+64)
base.MemoryCopy(m,B,aT,ae)
goto V
L:D= *_i32(a,uint32(l0)+64)
ai=f+af-D+4096
n=Fn4328(m,D,ai)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(l0)+64)=n
if n==0{goto t
}
*_i32(a,uint32(l0)+72)=n+ai
aj=n+(C-D)
*_i32(a,uint32(l0)+68)=aj
aY= *_i32(a,uint32(l0)+76)
E=aj
ak=aY
goto M
N:base.MemoryCopy(m,E,ak,f)
goto O
C:h=b-p
if uint32(o)<uint32(d+h){goto W
}
G=d
an=p
X:if h!=0{goto Y
}
Z: *_i32(a,uint32(l0)+4)=3162
*_i32(a,uint32(l0))=3097
*_i32(a,uint32(l0)+68)=h+G
return g
W:F= *_i32(a,uint32(l0)+64)
al=h+o-F+4096
q=Fn4328(m,F,al)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(l0)+64)=q
if q==0{goto s
}
*_i32(a,uint32(l0)+72)=q+al
am=q+(d-F)
*_i32(a,uint32(l0)+68)=am
a0= *_i32(a,uint32(l0)+76)
G=am
an=a0
goto X
Y:base.MemoryCopy(m,G,an,h)
goto Z
D:H= *_i32(a,uint32(l0)+64)
ao=i+o-H+4096
r=Fn4328(m,H,ao)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(l0)+64)=r
if r==0{goto r
}
*_i32(a,uint32(l0)+72)=r+ao
ap=r+(d-H)
*_i32(a,uint32(l0)+68)=ap
a2= *_i32(a,uint32(l0)+76)
I=ap
aq=a2
goto E
F:base.MemoryCopy(m,I,aq,i)
goto G
H:at=as
goto I
J:au=g
goto K
v:av= *_i32(a,uint32(l0)+80)
a5= *_i32(a,uint32(l0)+32)
aw= *_i32(a,uint32(a5)+28)
a6= *_i32(a,uint32(aw)+8)
if a6!=0{goto aa
}
ab:a7= *_i32(a,uint32(l0)+44)
Fn3912(m,a7,av,16)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
return l2
aa: *_i32(a,uint32(aw)+12)=av
goto ab
w:L= *_i32(a,uint32(l0)+64)
az=j+ax-L+4096
t=Fn4328(m,L,az)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(l0)+64)=t
if t==0{goto q
}
*_i32(a,uint32(l0)+72)=t+az
aA=t+(K-L)
*_i32(a,uint32(l0)+68)=aA
ba= *_i32(a,uint32(l0)+76)
aB=ba
N=aA
goto x
y:base.MemoryCopy(m,N,aB,j)
goto z
A:O= *_i32(a,uint32(l0)+64)
aD=aC-O+4099
v=Fn4328(m,O,aD)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(l0)+64)=v
if v==0{goto p
}
*_i32(a,uint32(l0)+72)=v+aD
w=v+(u-O)
goto B
k:U= *_i32(a,uint32(l0)+64)
aF=k+aE-U+4096
x=Fn4328(m,U,aF)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(l0)+64)=x
if x==0{goto o
}
*_i32(a,uint32(l0)+72)=x+aF
aG=x+(T-U)
*_i32(a,uint32(l0)+68)=aG
bi= *_i32(a,uint32(l0)+76)
V=aG
aH=bi
goto l
m:base.MemoryCopy(m,V,aH,k)
goto n
}
func Fn4541(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var u,P,l,d,c,s,j,o,v,ag,w,ah,k,Q,g,p int32
var h,x,y,z,R,S,A,B,C,T,D,E,U,F,V,G int32
var H,ai,W,q,b,X,aj,I,Y,J,K,Z,L,aa,N,O int32
var ak,ab,ac,ad,ae,af,al,am,n,i,e,f,r,t int32
u= *_i32(a,uint32(l0))
P= *_i32(a,uint32(l1))
l=u+P
if P==0{goto j
}
if uint32(l3)<2{goto j
}
d=u
c=l2
l:s=d+1
j=int32(*_i8(a,uint32(d)))
if j<0{n=s
goto c
}
if j==27{goto m
}
k=j&255
if j==127{goto g
}
if uint32(j)<33{goto g
}
Q= *_i32(a,uint32(l4))
if Q==0{goto g
}
if s==l{goto h
}
g=d+2
p=int32(*_u8(a,uint32(d)+1))
if uint32((p-127)&255)<=161{n=g
goto c
}
switch Q-2{case 0:goto n
case 1:goto o
default:}
ac=k*94+p-3102
if uint32(ac)<=7840{goto p
}
k:ae= -1
q: *_i32(a,uint32(c))=ae
i=g
b:e=i
f=c+4
d:if uint32(l)<=uint32(e){r=e
t=f
goto i
}
if uint32(f)<uint32(l2+l3<<2-4){d=e
c=f
goto l
}
r=e
t=f
i: *_i32(a,uint32(l0))=r
*_i32(a,uint32(l1))=l-r
return(t-l2)>>2
j:r=u
t=l2
goto i
r: *_i32(a,uint32(c))= -1
r=l
t=c+4
goto i
h:goto r
c: *_i32(a,uint32(c))= -1
i=n
goto b
s:n=d+2
goto c
m:if l-s<2{goto h
}
o=d+3
v=int32(*_u8(a,uint32(d)+2))
ag=int32(*_u8(a,uint32(d)+1))
switch ag-36{case 0:goto t
default:goto s
case 4:}
if v!=66{n=o
goto c
}
*_i32(a,uint32(l4))=0
e=o
f=c
goto d
t:if v!=40{goto u
}
if o==l{goto h
}
w=d+4
ah=int32(*_u8(a,uint32(d)+3))
switch ah-80{case 0:goto v
case 1:goto w
default:n=w
goto c
}
u:if v!=66{n=o
goto c
}
*_i32(a,uint32(l4))=1
e=o
f=c
goto d
v: *_i32(a,uint32(l4))=3
e=w
f=c
goto d
w: *_i32(a,uint32(l4))=2
e=w
f=c
goto d
g: *_i32(a,uint32(c))=k
i=s
goto b
x:af=z<<1& -4
al=int32(*_u16(a,uint32(af)+uint32(_consts[53])))
*_i32(a,uint32(c))=al
am=int32(*_u16(a,uint32(af)+uint32(_consts[54])))
*_i32(a,uint32(c)+4)=am
e=g
f=c+8
goto d
o:q=k-33
if base.B2i32(q!=1)&base.B2i32(uint32(j)<38)!=0{goto f
}
if k&124==44{goto f
}
if 109<uint32(j){goto f
}
if q==7{goto f
}
*_i32(a,uint32(c))= -1
i=g
goto b
n:h=k<<8|p
if uint32(h-9335)<5{goto e
}
if uint32(h-9591)<8{goto e
}
if h==9848{goto e
}
if h==11076{goto e
}
if h&32632==11080{goto e
}
if 1<uint32(h-11109){goto y
}
e:x=0
y=24
z:z=x+y
R=int32(uint32(z)>>1)
S=int32(*_u16(a,uint32(z&-2)+uint32(_consts[55])))
if uint32(h)<uint32(S){goto A
}
if uint32(h)<=uint32(S){goto x
}
A=R+1
B=y
B:if A<=B{x=A
y=B
goto z
}
y:C=k*94+p-3135
T=int32(*_u16(a,uint32(C<<1)+uint32(_consts[56])))
if T!=0{goto C
}
D=0
E=302
D:U=D+E
F=int32(uint32(U)>>1)
V=int32(*_u16(a,uint32(U&-2)+uint32(_consts[57])))
if C<V{goto E
}
if uint32(C)<=uint32(V){goto F
}
G=F+1
H=E
G:if G<=H{D=G
E=H
goto D
}
*_i32(a,uint32(c))= -1
i=g
goto b
A:A=x
B=R-1
goto B
C:W=T
H: *_i32(a,uint32(c))=W
i=g
goto b
F:ai=int32(*_u16(a,uint32(F<<1)+uint32(_consts[58])))
W=ai|131072
goto H
E:G=D
H=F-1
goto G
f:switch q{case 0,7:b=base.B2i32(q!=0)
goto a
default:case 2,3,4:goto I
case 11:goto J
case 12:goto K
case 13:goto L
case 14:goto M
case 77:goto N
case 78:goto O
case 79:goto P
case 80:goto Q
case 81:goto R
case 82:goto S
case 83:goto T
case 84:goto U
case 85:goto V
case 86:goto W
case 87:goto X
case 88:goto Y
case 89:goto Z
case 90:goto aa
case 91:goto ab
case 92:goto ac
case 93:goto ad
}
b=26
a:X=1
aj=int32(*_u16(a,uint32(b<<(uint(X)%32))+uint32(_consts[59])))
I=(b+k-aj)*94+(p-33)+5734
Y=int32(*_u16(a,uint32(I<<(uint(X)%32))+uint32(_consts[56])))
if Y!=0{goto ae
}
J=0
K=302
af:Z=J+K
L=int32(uint32(Z)>>1)
aa=int32(*_u16(a,uint32(Z&-2)+uint32(_consts[57])))
if uint32(I)<uint32(aa){goto ag
}
if uint32(I)<=uint32(aa){goto ah
}
N=L+1
O=K
ai:if N<=O{J=N
K=O
goto af
}
*_i32(a,uint32(c))= -1
i=g
goto b
I:b=q
goto a
ad:b=25
goto a
ac:b=24
goto a
ab:b=23
goto a
aa:b=22
goto a
Z:b=21
goto a
Y:b=20
goto a
X:b=19
goto a
W:b=18
goto a
V:b=17
goto a
U:b=16
goto a
T:b=15
goto a
S:b=14
goto a
R:b=13
goto a
Q:b=12
goto a
P:b=11
goto a
O:b=10
goto a
N:b=9
goto a
M:b=8
goto a
L:b=7
goto a
K:b=6
goto a
J:b=5
goto a
ae:ab=Y
aj: *_i32(a,uint32(c))=ab
i=g
goto b
ah:ak=int32(*_u16(a,uint32(L<<1)+uint32(_consts[58])))
ab=ak|131072
goto aj
ag:N=J
O=L-1
goto ai
p:ad=int32(*_u16(a,uint32(ac<<1)+uint32(_consts[60])))
if ad!=0{ae=ad
goto q
}
goto k
goto k
}
func Fn4717(m*base.Module,l0 int32,l1 int32)int32{e:=m.M
var a,g,c,U,f,d,H,V,I,W,X,Y,w,q,Z,x int32
var r,aa,y,ab,J,D,ac,h,ad,K,ae,L,N,z,O,s int32
var af,A,ag,P,E,ah,i,ai,Q,as,at,aj,t,p,F,j int32
var ak,R,au,av,al,u,B,am,an,C,n,ao,ap,aq,v,ar int32
var S,T,k,o,l,G,b int32
a=0
if l1==a{goto s
}
g=l0+l1
c=l0
U=a
f=a
t:d=int32(*(*uint8)(unsafe.Add(e,uint32(c))))
if U&1==0{goto u
}
I=c+1
W=d-65
if uint32(W&255)<26{w=W
goto e
}
if uint32((d-97)&255)<=25{goto v
}
if uint32((d-48)&255)<=9{goto w
}
switch d-43{case 0:w=62
goto e
default:case 2:goto p
case 4:goto x
}
if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(d))%64)))&base.B2i32(uint32(d)<64)!=0{goto p
}
switch d-33{case 0,1,2,3,4,5,9,26,27,28,29,31,58,60,61,62,63,90,91,92:X=1
goto y
default:}
X=0
y:Y=0
if((X^-1)&base.B2i32(d!=Y)|f)&1==Y{k=I
o=0
l=f
goto b
}
b=a
a:return b&1
k:b=G^1
goto a
s:G=a
goto k
z:G=l
goto k
b:if uint32(k)<uint32(g){c=k
U=o
f=l
goto t
}
goto z
q:if v==g{goto A
}
S=1
T=int32(*(*uint8)(unsafe.Add(e,uint32(v))))
if uint32((T-48)&255)<10{k=v
o=S
l=f
goto b
}
if uint32((T&223-65)&255)<26{k=v
o=S
l=f
goto b
}
switch T-43{case 0,4:k=v
o=S
l=f
goto b
default:b=a
goto a
case 2:goto B
}
p:aq=0
if f&1!=0{b=a
goto a
}
k=I
o=aq
l=aq
goto b
c:if uint32(g)<=uint32(H){G=f
goto k
}
C=H
C:n=int32(*(*uint8)(unsafe.Add(e,uint32(C))))
if n==43{goto D
}
if uint32((n-47)&255)<11{goto d
}
if uint32(n&223-65)<26{goto d
}
if n==0{goto d
}
if n==45{goto d
}
if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(n))%64)))&base.B2i32(uint32(n)<64)!=0{goto d
}
switch n-33{case 0,1,2,3,4,5,9,26,27,28,29,31,58,60,61,62,63,90,91,92:ao=1
goto E
default:}
ao=0
E:if n==0{goto d
}
if ao!=0{goto d
}
b=a
goto a
u:H=c+1
if d==43{goto F
}
if uint32((d-47)&255)<11{goto c
}
if uint32(d&223-65)<26{goto c
}
if d==0{goto c
}
if d==45{goto c
}
if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(d))%64)))&base.B2i32(uint32(d)<64)!=0{goto c
}
switch d-33{case 0,1,2,3,4,5,9,26,27,28,29,31,58,60,61,62,63,90,91,92:V=1
goto G
default:}
V=0
G:if d==0{goto c
}
if V!=0{goto c
}
b=a
goto a
F:v=H
ar=c
goto q
e:if I==g{b=a
goto a
}
q=int32(*(*uint8)(unsafe.Add(e,uint32(c)+1)))
Z=q-65
if uint32(Z&255)<26{x=Z
goto f
}
if uint32((q-97)&255)<=25{goto H
}
if uint32((q-48)&255)<=9{goto I
}
switch q-43{case 0:x=62
goto f
default:b=a
goto a
case 4:goto J
}
v:w=d-71
goto e
w:w=d+4
goto e
x:w=63
goto e
f:if c+2==g{b=a
goto a
}
r=int32(*(*uint8)(unsafe.Add(e,uint32(c)+2)))
aa=r-65
if uint32(aa&255)<26{y=aa
goto g
}
if uint32((r-97)&255)<=25{goto K
}
if uint32((r-48)&255)<=9{goto L
}
switch r-43{case 0:y=62
goto g
default:b=a
goto a
case 4:goto M
}
H:x=q-71
goto f
I:x=q+4
goto f
J:x=63
goto f
g:ab=x<<4&1024|w<<10
if f&1==base.B2i32(ab&64512!=56320){b=a
goto a
}
J=y&255
D=(f^1)&base.B2i32(ab&65535==55296)
if g==c+3{goto N
}
ac=c+4
h=int32(*(*uint8)(unsafe.Add(e,uint32(c)+3)))
ad=h-65
if uint32(ad&255)<26{z=ad
goto h
}
if uint32((h-97)&255)<=25{goto O
}
if uint32((h-48)&255)<=9{goto P
}
K=0
switch h-43{case 0:z=62
goto h
default:case 2:L=K
goto r
case 4:goto Q
}
if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(h))%64)))&base.B2i32(uint32(h)<64)!=0{L=K
goto r
}
switch h-33{case 0,1,2,3,4,5,9,26,27,28,29,31,58,60,61,62,63,90,91,92:ae=1
goto R
default:}
ae=0
R:L=(ae^1)&base.B2i32(h!=0)
r:N=0
if D|(base.B2i32(J&3!=N)|L)==N{k=ac
o=N
l=K
goto b
}
b=a
goto a
K:y=r-71
goto g
L:y=r+4
goto g
M:y=63
goto g
N:b=base.B2i32(J&3==0)&(D^1)
goto a
h:if ac==g{b=a
goto a
}
O=int32(*(*uint8)(unsafe.Add(e,uint32(c)+4)))
if uint32((O-48)&255)<10{goto o
}
if uint32((O&223-65)&255)<26{goto o
}
switch O-43{case 0,4:goto o
default:b=a
goto a
}
O:z=h-71
goto h
P:z=h+4
goto h
Q:z=63
goto h
o:if c+5==g{b=a
goto a
}
s=int32(*(*uint8)(unsafe.Add(e,uint32(c)+5)))
af=s-65
if uint32(af&255)<26{A=af
goto l
}
if uint32((s-97)&255)<=25{goto S
}
if uint32((s-48)&255)<=9{goto T
}
switch s-43{case 0:A=62
default:b=a
goto a
case 4:goto U
}
l:ag=(z<<8|J<<14)&64512
if D==base.B2i32(ag!=56320){b=a
goto a
}
P=A&255
E=(D^1)&base.B2i32(ag==55296)
if g==c+6{goto V
}
ah=c+7
i=int32(*(*uint8)(unsafe.Add(e,uint32(c)+6)))
ai=i-65
if uint32(ai&255)<26{t=ai
goto i
}
if uint32((i-97)&255)<=25{goto W
}
if uint32((i-48)&255)<=9{goto X
}
switch i-43{case 0:t=62
goto i
default:case 2:goto Y
case 4:goto Z
}
Q=253
as=Fn4712(m,i)
e=m.M
if as!=0{t=Q
goto i
}
at=Fn4713(m,i)
e=m.M
if i==0{t=Q
goto i
}
if at!=0{t=Q
goto i
}
if 0<=base.I32_extend8_s(i){goto aa
}
aj= -1
ab:t=aj
i:p=t&255
m:if 252<=uint32(p){goto ac
}
if ah==g{b=a
goto a
}
j=int32(*(*uint8)(unsafe.Add(e,uint32(c)+7)))
ak=j-65
if uint32(ak&255)<26{u=ak
goto j
}
if uint32((j-97)&255)<=25{goto ad
}
if uint32((j-48)&255)<=9{goto ae
}
switch j-43{case 0:u=62
goto j
default:case 2:goto af
case 4:goto ag
}
R=253
au=Fn4712(m,j)
e=m.M
if au!=0{u=R
goto j
}
av=Fn4713(m,j)
e=m.M
if j==0{u=R
goto j
}
if av!=0{u=R
goto j
}
if 0<=base.I32_extend8_s(j){goto ah
}
al= -1
ai:u=al
j:B=u&255
n:if 251<uint32(B){b=a
goto a
}
am=(p<<6|P<<12)&64512
if E==base.B2i32(am!=56320){b=a
goto a
}
an=1
k=c+8
o=an
l=(E^an)&base.B2i32(am==55296)
goto b
S:A=s-71
goto l
T:A=s+4
goto l
U:A=63
goto l
V:b=base.B2i32(P&15==0)&(E^1)
goto a
W:p=(i-71)&255
goto m
X:p=(i+4)&255
goto m
Y:p=252
goto m
Z:p=63
goto m
aa:aj= -2
goto ab
ac:F=0
if E|(base.B2i32(P&15!=F)|base.B2i32(253<uint32(p)))==F{k=ah
o=F
l=F
goto b
}
b=a
goto a
ad:B=(j-71)&255
goto n
ae:B=(j+4)&255
goto n
af:B=252
goto n
ag:B=63
goto n
ah:al= -2
goto ai
aj:G=f
goto k
D:v=C+1
ar=C
goto q
d:ap=C+1
if uint32(ap)<uint32(g){C=ap
goto C
}
goto aj
A:b=f^1
goto a
B:k=ar+2
o=0
l=f
goto b
}
func Fn5214(m*base.Module,l0 int32){a:=m.M
var bm,g,bn,V,bo,i,j,bp,b,c,bq,s,br,h,W,bs int32
var t,bt,bu,k,e,u,bv,X,Y,bw,bx,Z,by,aa,ab,bz int32
var bA,ac,ad,bB,ae,v,af,bC,bD,bE,bF,ag,l,ah,bG,ai int32
var bH,aj,bI,w,bJ,ak,bK,n,al,am,bL,x,y,an,bM,ao int32
var ap,bN,aq,bO,ar,as,bP,z,A,at,bQ,au,av,f,aw,bR int32
var ax,bS,ay,bT,az,bU,aA,bV,d,B,bW,aB,C,aC,o,p int32
var aD,bX,bY,aE,D,aF,E,q,bZ,aG,b0,aH,b1,aI,b2,aJ int32
var b3,aK,b4,b5,aL,r,aM,b6,aN,b7,aO,b8,aP,b9,aQ,aR int32
var ca,aS,cb,aT,cc,aU,cd,aV,aW,ce,F,aX,aY,cf,G,aZ int32
var a0,cg,H,a1,a2,ch,I,a3,a4,ci,J,a5,a6,cj,K,a7 int32
var a8,ck,L,a9,ba,cl,N,bb,bc,cm,O,bd,be,cn,P,bf int32
var bg,co,Q,bh,bi,cp,R,bj,bk,cq,S int32
var T,bl,cr,cs,U,ct int64
_=cr
bm=int32(*_u8(a,uint32(l0)+16))
if bm&8==0{goto b
}
g= *_i32(a,uint32(l0)+8)
if g==0{goto c
}
bn=int32(*_u8(a,uint32(g)))
if bn!=2{j=g
goto d
}
V=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(g),int64(61)))
a=m.M
if V==0{goto w
}
bo= *_i32(a,uint32(V))
i=bo
x:if i==0{j=g
goto d
}
*_i32(a,uint32(l0)+8)=i
j=i
d:bp= *_i32(a,uint32(j)+28)
b=bp-1
c=j
y:bq= *_i32(a,uint32(c)+36)
if bq==0{goto c
}
s= *_i32(a,uint32(c)+8)
if s!=0{goto z
}
h=0
A:if b<h{goto B
}
if(b+h)&1==0{goto C
}
k=b
D:if b!=h{goto E
}
ad=k
F:bB= *_i32(a,uint32(c)+8)
ae=ad
v=bB
G:if v!=0{b=ae
c=v
goto y
}
c:af= *_i32(a,uint32(l0)+312)
if af==0{goto e
}
bC= *_i32(a,uint32(l0)+328)
bD=Fn5220(m,bC,af<<2)
a=m.M
bE=m.ExcPending
if bE!=0{goto H
}
*_i32(a,uint32(l0)+328)=bD
bF= *_i32(a,uint32(l0)+312)
if bF==0{goto e
}
ag=0
l=ag
ah=ag
I:bG= *_i32(a,uint32(l0)+328)
ai= *_i32(a,uint32(bG+l))
bH=int32(*_u8(a,uint32(ai)))
if bH!=2{goto f
}
aj=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(ai),int64(61)))
a=m.M
if aj==0{goto J
}
bI= *_i32(a,uint32(aj))
w=bI
K:if w==0{goto f
}
bJ= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(bJ+l))=w
f:ak=ah+1
bK= *_i32(a,uint32(l0)+312)
if uint32(ak)<uint32(bK){l=l+4
ah=ak
goto I
}
e:n= *_i32(a,uint32(l0)+284)
if n==0{goto g
}
T=0
*_i64(a,uint32(n)+16)=T
*_i64(a,uint32(n)+8)=T
*_i64(a,uint32(n))=T
al= *(*int32)(unsafe.Add(a,_consts[61]))
am= *_i32(a,uint32(l0)+312)
if am==0{goto L
}
bL= *_i32(a,uint32(l0)+328)
x=bL
y=am-1
M:an= *_i32(a,uint32(x))
bM=base.B2i32(an==al)
if an==al{goto N
}
if y!=0{x=x+4
y=y-1
goto M
}
N:ao=bM
O:if ao!=0{goto P
}
Q:ar= *(*int32)(unsafe.Add(a,_consts[62]))
as= *_i32(a,uint32(l0)+312)
if as==0{goto R
}
bP= *_i32(a,uint32(l0)+328)
z=bP
A=as-1
S:at= *_i32(a,uint32(z))
bQ=base.B2i32(at==ar)
if at==ar{goto T
}
if A!=0{z=z+4
A=A-1
goto S
}
T:au=bQ
U:if au==0{goto g
}
av=0
f=l0+48
aw=Fn13251(m,f,9006018,6)
a=m.M
if aw!=0{goto V
}
ax=av
W:bS= *_i32(a,uint32(l0)+284)
*_i32(a,uint32(bS)+20)=ax
ay=Fn13251(m,f,9019611,5)
a=m.M
if ay!=0{goto X
}
az=av
Y:bU= *_i32(a,uint32(l0)+284)
*_i32(a,uint32(bU)+4)=az
aA=0
bV= *(*int32)(unsafe.Add(a,_consts[63]))
d= *_i32(a,uint32(bV)+96)
bl= *_i64(a,uint32(d)+8)
if bl==0{goto Z
}
U=bl
aa:B= *_i32(a,uint32(f)+16)
bW= *_i32(a,uint32(f)+12)
aB= *_i32(a,uint32(B+(bW|base.I32_wrap_i64(U))<<2))
if aB== -1{goto ab
}
C=aB+B
aC= *_i32(a,uint32(C)+24)
if aC==d{E=C
goto h
}
o=C
p=aC
ac:ct= *_i64(a,uint32(o)+16)
if ct!=U{goto a
}
if p==0{goto a
}
aD= *_i32(a,uint32(p)+16)
bX= *_i32(a,uint32(d)+16)
if aD!=bX{goto a
}
bY=Fn37983(m,p+20,d+20,aD)
a=m.M
if bY==0{E=o
goto h
}
a:aE= *_i32(a,uint32(o)+12)
if aE== -1{goto ad
}
D=aE+B
aF= *_i32(a,uint32(D)+24)
if aF!=d{o=D
p=aF
goto ac
}
E=D
h:q=E
i:if q!=0{goto ae
}
aG=aA
af:b0= *_i32(a,uint32(l0)+284)
*_i32(a,uint32(b0)+12)=aG
aH=Fn13251(m,f,8485641,7)
a=m.M
if aH!=0{goto ag
}
aI=aA
ah:b2= *_i32(a,uint32(l0)+284)
*_i32(a,uint32(b2)+8)=aI
aJ=Fn13251(m,f,8451282,4)
a=m.M
if aJ!=0{goto ai
}
aK=0
aj:b4= *_i32(a,uint32(l0)+284)
*_i32(a,uint32(b4)+16)=aK
g:b5= *_i32(a,uint32(l0)+288)
if b5==0{goto b
}
aL=0
r=l0+48
aM=Fn13251(m,r,8514874,9)
a=m.M
if aM!=0{goto ak
}
aN=aL
al:b7= *_i32(a,uint32(l0)+288)
*_i32(a,uint32(b7))=aN
aO=Fn13251(m,r,8531966,12)
a=m.M
if aO!=0{goto am
}
aP=aL
an:b9= *_i32(a,uint32(l0)+288)
*_i32(a,uint32(b9)+4)=aP
aQ=0
aR=Fn13251(m,r,8506144,9)
a=m.M
if aR!=0{goto ao
}
aS=aQ
ap:cb= *_i32(a,uint32(l0)+288)
*_i32(a,uint32(cb)+8)=aS
aT=Fn13251(m,r,8506434,11)
a=m.M
if aT!=0{goto aq
}
aU=aQ
ar:cd= *_i32(a,uint32(l0)+288)
*_i32(a,uint32(cd)+12)=aU
b:aV= *_i32(a,uint32(l0)+228)
if aV==0{goto j
}
aW=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(aV),int64(61)))
a=m.M
if aW==0{goto as
}
ce= *_i32(a,uint32(aW))
F=ce
at:if F==0{goto j
}
*_i32(a,uint32(l0)+228)=F
j:aX= *_i32(a,uint32(l0)+232)
if aX==0{goto k
}
aY=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(aX),int64(61)))
a=m.M
if aY==0{goto au
}
cf= *_i32(a,uint32(aY))
G=cf
av:if G==0{goto k
}
*_i32(a,uint32(l0)+232)=G
k:aZ= *_i32(a,uint32(l0)+236)
if aZ==0{goto l
}
a0=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(aZ),int64(61)))
a=m.M
if a0==0{goto aw
}
cg= *_i32(a,uint32(a0))
H=cg
ax:if H==0{goto l
}
*_i32(a,uint32(l0)+236)=H
l:a1= *_i32(a,uint32(l0)+240)
if a1==0{goto m
}
a2=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(a1),int64(61)))
a=m.M
if a2==0{goto ay
}
ch= *_i32(a,uint32(a2))
I=ch
az:if I==0{goto m
}
*_i32(a,uint32(l0)+240)=I
m:a3= *_i32(a,uint32(l0)+244)
if a3==0{goto n
}
a4=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(a3),int64(61)))
a=m.M
if a4==0{goto aA
}
ci= *_i32(a,uint32(a4))
J=ci
aB:if J==0{goto n
}
*_i32(a,uint32(l0)+244)=J
n:a5= *_i32(a,uint32(l0)+256)
if a5==0{goto o
}
a6=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(a5),int64(61)))
a=m.M
if a6==0{goto aC
}
cj= *_i32(a,uint32(a6))
K=cj
aD:if K==0{goto o
}
*_i32(a,uint32(l0)+256)=K
o:a7= *_i32(a,uint32(l0)+272)
if a7==0{goto p
}
a8=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(a7),int64(61)))
a=m.M
if a8==0{goto aE
}
ck= *_i32(a,uint32(a8))
L=ck
aF:if L==0{goto p
}
*_i32(a,uint32(l0)+272)=L
p:a9= *_i32(a,uint32(l0)+276)
if a9==0{goto q
}
ba=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(a9),int64(61)))
a=m.M
if ba==0{goto aG
}
cl= *_i32(a,uint32(ba))
N=cl
aH:if N==0{goto q
}
*_i32(a,uint32(l0)+276)=N
q:bb= *_i32(a,uint32(l0)+252)
if bb==0{goto r
}
bc=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(bb),int64(61)))
a=m.M
if bc==0{goto aI
}
cm= *_i32(a,uint32(bc))
O=cm
aJ:if O==0{goto r
}
*_i32(a,uint32(l0)+252)=O
r:bd= *_i32(a,uint32(l0)+248)
if bd==0{goto s
}
be=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(bd),int64(61)))
a=m.M
if be==0{goto aK
}
cn= *_i32(a,uint32(be))
P=cn
aL:if P==0{goto s
}
*_i32(a,uint32(l0)+248)=P
s:bf= *_i32(a,uint32(l0)+264)
if bf==0{goto t
}
bg=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(bf),int64(61)))
a=m.M
if bg==0{goto aM
}
co= *_i32(a,uint32(bg))
Q=co
aN:if Q==0{goto t
}
*_i32(a,uint32(l0)+264)=Q
t:bh= *_i32(a,uint32(l0)+260)
if bh==0{goto u
}
bi=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(bh),int64(61)))
a=m.M
if bi==0{goto aO
}
cp= *_i32(a,uint32(bi))
R=cp
aP:if R==0{goto u
}
*_i32(a,uint32(l0)+260)=R
u:bj= *_i32(a,uint32(l0)+268)
if bj==0{goto v
}
bk=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(bj),int64(61)))
a=m.M
if bk==0{goto aQ
}
cq= *_i32(a,uint32(bk))
S=cq
aR:if S==0{goto v
}
*_i32(a,uint32(l0)+268)=S
v:return
w:i=0
goto x
z:br= *_i32(a,uint32(s)+28)
h=br
goto A
B:ae=b
v=s
goto G
C:W=b<<4
bs= *_i32(a,uint32(l0)+36)
t=W+bs
bt=int32(*_u8(a,uint32(t)+8))
if bt==12{goto aS
}
aT:k=b-1
goto D
aS:bu= *_i32(a,uint32(c)+36)
*_i32(a,uint32(t)+8)=12
*_i32(a,uint32(t))=W+bu
goto aT
E:e=k<<4-16
u=k
aU:bv= *_i32(a,uint32(l0)+36)
X=bv+e
Y=X+24
bw=int32(*_u8(a,uint32(Y)))
if bw==12{goto aV
}
aW:by= *_i32(a,uint32(l0)+36)
aa=by+e
ab=aa+8
bz=int32(*_u8(a,uint32(ab)))
if bz==12{goto aX
}
aY:ac=u-2
if h<u-1{e=e-32
u=ac
goto aU
}
ad=ac
goto F
aV:bx= *_i32(a,uint32(c)+36)
*_i32(a,uint32(Y))=12
Z=16
*_i32(a,uint32(X+Z))=e+bx+Z
goto aW
aX:bA= *_i32(a,uint32(c)+36)
*_i32(a,uint32(ab))=12
*_i32(a,uint32(aa))=e+bA
goto aY
H:return
J:w=0
goto K
L:ao=0
goto O
P:ap=Fn13251(m,l0+48,8640295,11)
a=m.M
if ap!=0{goto aZ
}
aq=0
a0:bO= *_i32(a,uint32(l0)+284)
*_i32(a,uint32(bO))=aq
goto Q
aZ:bN= *_i32(a,uint32(ap))
aq=bN
goto a0
R:au=0
goto U
V:bR= *_i32(a,uint32(aw))
ax=bR
goto W
X:bT= *_i32(a,uint32(ay))
az=bT
goto Y
Z:cr=Fn13772(m,d)
a=m.M
cs= *_i64(a,uint32(d)+8)
U=cs
goto aa
ab:q=0
goto i
ad:q=0
goto i
ae:bZ= *_i32(a,uint32(q))
aG=bZ
goto af
ag:b1= *_i32(a,uint32(aH))
aI=b1
goto ah
ai:b3= *_i32(a,uint32(aJ))
aK=b3
goto aj
ak:b6= *_i32(a,uint32(aM))
aN=b6
goto al
am:b8= *_i32(a,uint32(aO))
aP=b8
goto an
ao:ca= *_i32(a,uint32(aR))
aS=ca
goto ap
aq:cc= *_i32(a,uint32(aT))
aU=cc
goto ar
as:F=0
goto at
au:G=0
goto av
aw:H=0
goto ax
ay:I=0
goto az
aA:J=0
goto aB
aC:K=0
goto aD
aE:L=0
goto aF
aG:N=0
goto aH
aI:O=0
goto aJ
aK:P=0
goto aL
aM:Q=0
goto aN
aO:R=0
goto aP
aQ:S=0
goto aR
}
func Fn5894(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var a6,b,a7,ad,a8,ae,af,F,a9,ba,ag,G,bb,bc,ah,H int32
var bd,be,k,I,J,i,g,K,bf,bg,bh,d,e,bi,ai,aj int32
var ak,bj,al,am,bk,bl,an,ao,ap,v,w,bm,aq,ar,q,L int32
var bn,bo,bp,bq,br,as,at,x,au,av,aw,l,n,bs,ax,ay int32
var bt,j,N,bu,bv,bw,bx,h,by,O,az,aA,y,bz,aB,aC int32
var aD,aE,aF,bA,bB,bC,aG,P,bD,bE,bF,bG,bH,bI,r,bJ int32
var bK,bL,bM,s,t,bN,aH,bO,bP,bQ,aI,bR,aJ,bS,z,aK int32
var bT,f,Q,R,aL,S,p,T,u,aM,U,aN,aO,A,B,aP int32
var aQ,bU,aR,V,bV,aS,W,aT,C,D,aU,bW,bX,aV,X,aW int32
var Y,E,Z,bY,bZ,aX,aY,b0,aa,b1,b2,b3,b4,b5,b6,o int32
var b7,b8,b9,ca,cb,cc,aZ,a0,cd,ce,cf,cg,ch,a1,ci,cj int32
var ck,cl,cm,cn,co,ab,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy int32
var cz,cA,cB,cC,cD,a2,cE,cF,cG,cH,cI,cJ,a3,a4,cK,cL int32
var cM,c int32
var a5,cN,cO,ac,cP int64
_,_,_,_,_,_,_,_,_,_,_,_,_=bb,bd,bm,bw,bB,bE,bY,b1,cg,cl,cw,cG,cN
a6=m.G0
b=a6-336
m.G0=b
*_i32(a,uint32(b)+328)=l2
*_i32(a,uint32(b)+332)=l1
if l2!=0{goto x
}
ad=0
y:if l4!=0{goto z
}
A:if l2==0{goto p
}
if l5==0{goto p
}
a8=int32(*_u8(a,uint32(l1)))
ae=base.B2i32(a8==47)
af=l2-ae
if uint32(af)<5{goto q
}
F=l1+ae
a9= *_i32(a,uint32(F))
ba=int32(*_u8(a,uint32(F+4)))
if a9^1634234414|(ba^114)!=0{goto q
}
if af==5{goto g
}
ag=int32(*_u8(a,uint32(F)+5))
if ag==47{goto g
}
if ag==92{goto g
}
k=base.B2i32(l3!=0)
h:I=b+332
J=b+328
i=b+324
g= *_i32(a,uint32(I))
K= *_i32(a,uint32(J))
switch K-1{case 0:goto B
case 1:goto C
default:}
i:d=g
d:e=int32(*_u8(a,uint32(d)))
if uint32(e)<=91{goto D
}
if 236<uint32(e){goto E
}
if 193<uint32(e){goto F
}
if e==92{goto G
}
if base.I32_extend8_s(e)<0{goto c
}
j:d=d+1
goto d
x:a7=int32(*_u8(a,uint32(l1+l2-1)))
ad=base.B2i32(a7==47)
goto y
z: *_i32(a,uint32(l4))=0
goto A
a:m.G0=b+336
return c
q:k=base.B2i32(l3!=0)
goto h
p:ah=base.B2i32(l3!=0)
if l2!=0{k=ah
goto h
}
if l3!=0{k=ah
goto h
}
H=0
if l4==H{c=H
goto a
}
*_i32(a,uint32(b)+160)=l1
bd=Fn13850(m,l4,4096,8395624,b+160)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
c=H
goto a
g:G=0
if l4==G{c=G
goto a
}
bb=Fn13850(m,l4,4096,8503598,0)
a=m.M
bc=m.ExcPending
if bc==0{c=G
goto a
}
b:return 0
e:if 2<=uint32(j){goto H
}
h=0
by=int32(*_u8(a,uint32(l0)+48))
if by&8!=0{c=h
goto a
}
O= *_i32(a,uint32(b)+328)
if ad!=0{goto I
}
aA=O
J:y=l0+40
bz= *_i32(a,uint32(b)+332)
aB=Fn13251(m,y,bz,aA)
a=m.M
if aB!=0{goto K
}
if k==0{goto r
}
bG= *_i32(a,uint32(b)+332)
bH= *_i32(a,uint32(b)+328)
bI=Fn13251(m,l0+96,bG,bH)
a=m.M
if bI==0{goto r
}
r=Fn11470(m,1,128)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
bK=int32(*_u16(a,uint32(r)+122))
bL=bK|40
*_u16(a,uint32(r)+122)=uint16(bL)
bM= *_i32(a,uint32(b)+332)
s= *_i32(a,uint32(b)+328)
t=Fn11462(m,(s+28)&-8)
a=m.M
bN=m.ExcPending
if bN!=0{goto b
}
*_i32(a,uint32(t)+16)=s
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=94489280513
aH=t+20
if s!=0{goto L
}
M: *_i32(a,uint32(r)+104)=l0
*_i32(a,uint32(r)+48)=t
bO=0
*_u8(a,uint32(s+aH))=uint8(bO)
c=r
goto a
C:bg=int32(*_u8(a,uint32(g)))
if bg!=46{goto i
}
bh=int32(*_u8(a,uint32(g)+1))
if bh!=46{goto i
}
*_i32(a,uint32(i))=8989741
j=3
goto e
B:bf=int32(*_u8(a,uint32(g)))
if bf!=46{goto i
}
*_i32(a,uint32(i))=8989713
j=4
goto e
N: *_i32(a,uint32(i))=8660619
j=7
goto e
c:goto N
s:ay=ax+d
bt=int32(*_i8(a,uint32(ay)+1))
if-64<=bt{goto c
}
d=ay+2
goto d
k:bs=int32(*_i8(a,uint32(d)+2))
if-64<=bs{goto c
}
ax=2
goto s
l:ax=1
goto s
f: *_i32(a,uint32(i))=n
j=l
goto e
O:as=4
at=8989713
x=int32(*_u8(a,uint32(d)+2))
if x==0{l=as
n=at
goto f
}
if uint32(x)<46{d=q
goto d
}
if x!=46{goto P
}
au=3
av=8989741
aw=int32(*_u8(a,uint32(d)+3))
if aw==47{l=au
n=av
goto f
}
if aw!=0{d=q
goto d
}
l=au
n=av
goto f
Q:br=int32(*_i8(a,uint32(d)+1))
if-64<=br{goto c
}
goto k
R:bq=int32(*_u8(a,uint32(d)+1))
if 48<=uint32((bq+112)&255){goto c
}
goto k
S:bp=int32(*_i8(a,uint32(d)+1))
if-96<=bp{goto c
}
goto l
t:bo=int32(*_i8(a,uint32(d)+1))
if-64<=bo{goto c
}
goto l
T:bn=int32(*_i8(a,uint32(d)+1))
if-64<=bn{goto c
}
d=d+2
goto d
U:q=d+1
L=int32(*_u8(a,uint32(d)+1))
if uint32(L)<46{d=q
goto d
}
if L==46{goto O
}
if 48<=uint32(L){d=q
goto d
}
*_i32(a,uint32(i))=8829350
j=2
goto e
V:bl=int32(*_u8(a,uint32(g)))
if bl==47{goto W
}
v=g
w=K
X:bm=base.B2i32(v^-1+(d+1)==w)
if v^-1+(d+1)==w{goto Y
}
aq=8660619
Z: *_i32(a,uint32(i))=aq
if v^-1+(d+1)==w{goto aa
}
ar=7
ab:j=ar
goto e
E:if uint32(e)<=240{goto ac
}
if uint32(e)<244{goto Q
}
al=7
am=8660619
if e!=244{l=al
n=am
goto f
}
bk=int32(*_i8(a,uint32(d)+1))
if-112<=bk{l=al
n=am
goto f
}
goto k
F:if uint32(e)<224{goto T
}
if e!=224{goto t
}
bj=int32(*_u8(a,uint32(d)+1))
if bj&224!=160{goto c
}
goto l
D:if uint32(e)<=41{goto ad
}
if uint32(e)<=47{goto ae
}
if e!=63{goto j
}
bi=int32(*_u8(a,uint32(g)))
if bi==47{goto af
}
aj=g
ag: *_i32(a,uint32(J))=aj^ -1+(d+1)
ak=0
*_i32(a,uint32(i))=ak
j=ak
goto e
ad:if uint32(e)<=12{goto ah
}
if uint32(e)<26{goto c
}
goto j
ah:if e==0{goto V
}
goto c
ae:switch e-42{case 0:l=6
n=8682449
goto f
default:goto j
case 5:goto U
}
af:ai=g+1
*_i32(a,uint32(I))=ai
aj=ai
goto ag
G: *_i32(a,uint32(i))=8829299
j=5
goto e
ac:switch e-237{case 0:goto S
default:goto t
case 3:goto R
}
W:an=1
ao=K-an
*_i32(a,uint32(J))=ao
ap=g+an
*_i32(a,uint32(I))=ap
v=ap
w=ao
goto X
Y:aq=0
goto Z
aa:ar=1
goto ab
P:if 48<=uint32(x){d=q
goto d
}
l=as
n=at
goto f
H:N=0
if l4==N{c=N
goto a
}
bu= *_i32(a,uint32(b)+332)
*_i32(a,uint32(b))=bu
bv= *_i32(a,uint32(b)+324)
*_i32(a,uint32(b)+4)=bv
bw=Fn13850(m,l4,4096,8611992,b)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
c=N
goto a
I:if uint32(O)<2{c=h
goto a
}
az=O-1
*_i32(a,uint32(b)+328)=az
aA=az
goto J
K:aC= *_i32(a,uint32(aB))
aD=int32(*_u16(a,uint32(aC)+122))
if aD&4!=0{c=h
goto a
}
aE=0
aF=base.B2i32(aD&8==aE)
if k|aF==aE{goto ai
}
aG=base.B2i32(l3==2)&aF
if aG!=0{goto aj
}
P=aC
ak:if l4==0{c=P
goto a
}
if aG==0{c=P
goto a
}
bD= *_i32(a,uint32(b)+332)
*_i32(a,uint32(b)+128)=bD
bE=Fn13850(m,l4,4096,8400905,b+128)
a=m.M
bF=m.ExcPending
if bF!=0{goto b
}
c=0
goto a
ai:if l4==0{c=h
goto a
}
bA= *_i32(a,uint32(b)+332)
*_i32(a,uint32(b)+144)=bA
bB=Fn13850(m,l4,4096,8401015,b+144)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
c=h
goto a
aj:P=0
goto ak
r:bP=int32(*_u8(a,uint32(l0)+160))
if bP&8!=0{c=h
goto a
}
bQ= *_i32(a,uint32(l0)+176)
if bQ==0{c=h
goto a
}
aI= *_i32(a,uint32(l0)+172)
if aI==0{c=h
goto a
}
bR= *_i32(a,uint32(l0)+168)
aJ= *_i32(a,uint32(b)+332)
bS= *_i32(a,uint32(b)+328)
z=bR+24
aK=aI<<5
al:bT=int32(*_u8(a,uint32(z-16)))
if bT==0{goto m
}
f= *_i32(a,uint32(z))
Q= *_i32(a,uint32(f)+16)
if uint32(bS)<=uint32(Q){goto m
}
R=f+20
if Q==0{goto am
}
aL=int32(*_u8(a,uint32(R)))
if aL==0{goto an
}
S=f+21
p=aJ
T=Q-1
u=aL
ao:aM=int32(*_u8(a,uint32(p)))
if u!=aM{A=p
B=u
goto n
}
if aM==0{A=p
B=u
goto n
}
if T==0{A=p
B=u
goto n
}
U=1
aN=p+U
aO=int32(*_u8(a,uint32(S)))
if aO!=0{S=S+U
p=aN
T=T-U
u=aO
goto ao
}
A=aN
B=0
n:aP=A
aQ=B
ap:bU=int32(*_u8(a,uint32(aP)))
aR=aQ-bU
aq:if aR!=0{goto m
}
a5= *_i64(a,uint32(f)+8)
if a5==0{goto ar
}
ac=a5
as:V= *_i32(a,uint32(y)+16)
bV= *_i32(a,uint32(y)+12)
aS= *_i32(a,uint32(V+(bV|base.I32_wrap_i64(ac))<<2))
if aS== -1{goto at
}
W=aS+V
aT= *_i32(a,uint32(W)+24)
if aT==f{Y=W
goto u
}
C=W
D=aT
au:cP= *_i64(a,uint32(C)+16)
if cP!=ac{goto o
}
if D==0{goto o
}
aU= *_i32(a,uint32(D)+16)
bW= *_i32(a,uint32(f)+16)
if aU!=bW{goto o
}
bX=Fn37983(m,D+20,f+20,aU)
a=m.M
if bX==0{Y=C
goto u
}
o:aV= *_i32(a,uint32(C)+12)
if aV== -1{goto av
}
X=aV+V
aW= *_i32(a,uint32(X)+24)
if aW!=f{C=X
D=aW
goto au
}
Y=X
u:E=Y
v:if E==0{goto aw
}
aX= *_i32(a,uint32(E))
aY= *_i32(a,uint32(aX)+100)
if aY!=0{goto ax
}
ay:aa=0
if l4==aa{c=aa
goto a
}
*_i32(a,uint32(b)+32)=R
b1=Fn13850(m,l4,4096,8827818,b+32)
a=m.M
b2=m.ExcPending
if b2!=0{goto b
}
c=aa
goto a
L:base.MemoryCopy(m,aH,bM,s)
goto M
az:cK= *_i32(a,uint32(a2))
cL= *_i32(a,uint32(b)+320)
Fn11415(m,cL)
a=m.M
cM=m.ExcPending
if cM!=0{goto b
}
c=cK
goto a
m:a3=32
a4=aK-a3
if a4!=0{z=z+a3
aK=a4
goto al
}
c=h
goto a
am:aR=0
goto aq
an:aP=aJ
aQ=0
goto ap
ar:cN=Fn13772(m,f)
a=m.M
cO= *_i64(a,uint32(f)+8)
ac=cO
goto as
at:E=0
goto v
av:E=0
goto v
aw:Z=0
if l4==Z{c=Z
goto a
}
*_i32(a,uint32(b)+16)=R
bY=Fn13850(m,l4,4096,8464989,b+16)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto b
}
c=Z
goto a
aA:b3= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+112)=aY
b4= *_i32(a,uint32(b)+332)
*_i32(a,uint32(b)+116)=b3+b4
b5=Fn13850(m,b+320,4096,8606821,b+112)
a=m.M
b6=m.ExcPending
if b6!=0{goto b
}
o=0
b7= *_i32(a,uint32(b)+320)
b8=Fn11238(m,b7,o,b+176,o)
a=m.M
b9=m.ExcPending
if b9!=0{goto b
}
if b8!=0{goto aB
}
cc= *_i32(a,uint32(b)+200)
aZ=cc&16384
a0=0
if k|base.B2i32(aZ==a0)==a0{goto aC
}
a1=0
if k^1|base.B2i32(aZ!=a1)==a1{goto aD
}
cn= *_i32(a,uint32(b)+332)
co= *_i32(a,uint32(b)+328)
ab=Fn11472(m,cn,co)
a=m.M
cp=m.ExcPending
if cp!=0{goto b
}
cq= *_i32(a,uint32(b)+320)
cr= *_i32(a,uint32(b)+328)
cs=Fn5890(m,l0,cq,b5,ab,cr)
a=m.M
ct=m.ExcPending
if ct!=0{goto b
}
if cs!=0{goto aE
}
Fn11415(m,ab)
a=m.M
cB=m.ExcPending
if cB!=0{goto b
}
cC= *_i32(a,uint32(b)+332)
cD= *_i32(a,uint32(b)+328)
a2=Fn13251(m,y,cC,cD)
a=m.M
if a2!=0{goto az
}
if l4!=0{goto aF
}
w:cI= *_i32(a,uint32(b)+320)
Fn11415(m,cI)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto b
}
c=0
goto a
ax:b0=int32(*_u8(a,uint32(aX)+122))
if b0&16!=0{goto aA
}
goto ay
aB:ca= *_i32(a,uint32(b)+320)
Fn11415(m,ca)
a=m.M
cb=m.ExcPending
if cb!=0{goto b
}
c=o
goto a
aC:cd= *_i32(a,uint32(b)+320)
Fn11415(m,cd)
a=m.M
ce=m.ExcPending
if ce!=0{goto b
}
if l4==0{c=o
goto a
}
cf= *_i32(a,uint32(b)+332)
*_i32(a,uint32(b)+96)=cf
cg=Fn13850(m,l4,4096,8401015,b+96)
a=m.M
ch=m.ExcPending
if ch!=0{goto b
}
c=o
goto a
aD:ci= *_i32(a,uint32(b)+320)
Fn11415(m,ci)
a=m.M
cj=m.ExcPending
if cj!=0{goto b
}
if l4==0{c=o
goto a
}
ck= *_i32(a,uint32(b)+332)
*_i32(a,uint32(b)+48)=ck
cl=Fn13850(m,l4,4096,8400905,b+48)
a=m.M
cm=m.ExcPending
if cm!=0{goto b
}
c=o
goto a
aE:if l4!=0{goto aG
}
aH:Fn11415(m,ab)
a=m.M
cy=m.ExcPending
if cy!=0{goto b
}
cz= *_i32(a,uint32(b)+320)
Fn11415(m,cz)
a=m.M
cA=m.ExcPending
if cA!=0{goto b
}
c=0
goto a
aG:cu= *_i32(a,uint32(b)+332)
*_i32(a,uint32(b)+80)=cu
cv= *_i32(a,uint32(b)+320)
*_i32(a,uint32(b)+84)=cv
cw=Fn13850(m,l4,4096,9034842,b+80)
a=m.M
cx=m.ExcPending
if cx!=0{goto b
}
goto aH
aF:cE= *_i32(a,uint32(b)+332)
*_i32(a,uint32(b)+64)=cE
cF= *_i32(a,uint32(b)+320)
*_i32(a,uint32(b)+68)=cF
cG=Fn13850(m,l4,4096,9034753,b- -64)
a=m.M
cH=m.ExcPending
if cH!=0{goto b
}
goto w
goto w
}
func Fn6161(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,aW,g,aX,aY,d,aZ,a0,a1,a2,a3,a4,a5,b,B,a6 int32
var X,a7,a8,Y,C,Z,aa,a9,ba,j,ab,o,ac,h,bb,bc int32
var k,ad,ae,bd,l,af,v,ag,D,E,ah,be,ai,bf,aj,F int32
var ak,G,bg,s,bh,bi,bj,bk,al,am,H,I,an,bl,ao,bm int32
var ap,J,aq,K,bn,bo,bp,L,ar,as,N,O,at,bq,au,br int32
var av,P,aw,Q,bs,bt,c,f,ax,ay,az,bu,t,aA,bv,aB int32
var bw,bx,aC,aD,aE,by,bz,bA,bB,bC,aF,bD,aG,bE,bF,aH int32
var bG,bH,bI,bJ,bK,bL,bM,n,p,w,bN,aI,bO,aJ,bP,bQ int32
var bR,R,aK,bS,bT,bU,bV,aL,bW,bX,bY,x,bZ,aM,aN,S int32
var q,T,u,aO,U,aP,aQ,y,z,aR,aS,b0,b1,b2,V,b3 int32
var b4,r,b5,b6,aT,b7,W,b8,aU,b9 int32
var aV,i,ca,cb,e,cc,cd,ce,cf int64
_,_=a0,bX
A=0
aW=m.G0
g=aW-16
m.G0=g
*_i32(a,uint32(g)+8)=A
aX=int32(*_u8(a,uint32(l0)+24))
if aX==8{goto m
}
n:aZ= *(*int32)(unsafe.Add(a,_consts[64]))
a0=Fn11970(m,aZ,8421528,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
o: *_i32(a,uint32(l1)+8)=2
c:m.G0=g+16
return
p:a5=m.G0
b=a5-48
m.G0=b
B=0
*_i32(a,uint32(b)+40)=B
aV=0
*_i64(a,uint32(b)+32)=aV
*_u8(a,uint32(b)+31)=uint8(B)
*_i64(a,uint32(b)+16)=aV
*_i32(a,uint32(b)+12)=B
a6= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+31
*_i32(a,uint32(b)+8)=b+16
X= -1
a7=Fn11538(m,a6,8800423,b)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7== -1{n=X
goto d
}
Y= *_i32(a,uint32(b)+12)
if Y!=0{goto q
}
bF=int32(*_u8(a,uint32(b)+31))
cd= *_i64(a,uint32(b)+16)
if 0<cd{goto r
}
aH=0
s:Fn6483(m,b+32,bF|aH,9230409,8)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
e:bH=int32(*_u8(a,uint32(b)+31))
if bH==1{goto t
}
u:ce= *_i64(a,uint32(b)+16)
if 0<ce{goto v
}
w:bL= *_i32(a,uint32(b)+32)
*_i32(a,uint32(g))=bL
bM= *_i32(a,uint32(b)+36)
*_i32(a,uint32(g+4))=bM
n=0
d:m.G0=b+48
if n== -1{goto x
}
p= *_i32(a,uint32(g)+4)
w= *_i32(a,uint32(g))
bN=int32(*_u8(a,uint32(d)+148))
if bN&2!=0{goto y
}
bS=Fn6489(m,d,w,p)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if 0<=bS{goto g
}
Fn11415(m,w)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
z:a2=Fn6590(m,d)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if 0<=a2{goto p
}
Fn6055(m,d)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto o
m:aY= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(aY-8))
if d!=0{goto z
}
goto n
a:return
q:C= *_i32(a,uint32(Y))
Z= *_i32(a,uint32(C)+20)
if Z==0{goto A
}
ba= *_i32(a,uint32(C)+16)
j=A
ab=0
o=ba
ac=Z
i=0
h=A
B:bb=int32(*_u8(a,uint32(C)+8))
if bb&4!=0{goto C
}
bc= *_i32(a,uint32(o)+24)
k=bc
ad=o+32
D:ae=int32(*_u8(a,uint32(o)+8))
if ae==0{c=j
e=i
f=h
goto b
}
if k==0{c=j
e=i
f=h
goto b
}
if ae==10{goto E
}
l=o
F:af= *_i32(a,uint32(k)+16)
if af!=4{L=af
goto h
}
v=k+20
ag=8455570
if v==ag{goto G
}
D=v
E=ag
ah=4
H:be=int32(*_u8(a,uint32(D)))
ai=int32(*_u8(a,uint32(be)+uint32(_consts[65])))
bf=int32(*_u8(a,uint32(E)))
aj=int32(*_u8(a,uint32(bf)+uint32(_consts[65])))
if ai==aj{goto I
}
G=ai-aj
i:if G==0{goto J
}
al= *_i32(a,uint32(k)+16)
if al!=4{L=al
goto h
}
am=8468567
if v==am{goto K
}
H=v
I=am
an=4
L:bl=int32(*_u8(a,uint32(H)))
ao=int32(*_u8(a,uint32(bl)+uint32(_consts[65])))
bm=int32(*_u8(a,uint32(I)))
ap=int32(*_u8(a,uint32(bm)+uint32(_consts[65])))
if ao==ap{goto M
}
K=ao-ap
j:if K==0{goto N
}
bp= *_i32(a,uint32(k)+16)
L=bp
h:if L!=5{c=j
e=i
f=h
goto b
}
ar=k+20
as=8987871
if ar==as{goto O
}
N=ar
O=as
at=5
P:bq=int32(*_u8(a,uint32(N)))
au=int32(*_u8(a,uint32(bq)+uint32(_consts[65])))
br=int32(*_u8(a,uint32(O)))
av=int32(*_u8(a,uint32(br)+uint32(_consts[65])))
if au==av{goto Q
}
Q=au-av
k:if Q!=0{c=j
e=i
f=h
goto b
}
bs=Fn13668(m,l)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
c=j
e=i
f=bs
b:ax=ac-1
if ax!=0{j=c
ab=k
o=ad
ac=ax
i=e
h=f
goto B
}
if e!=0{goto R
}
ay=0
S:if ay==0{goto T
}
bx=int32(*_u8(a,uint32(b)+31))
aC=f&1
if aC!=0{goto U
}
aD=3
V:cc= *_i64(a,uint32(b)+16)
if 0<cc{goto W
}
aE=0
X:Fn6483(m,b+32,bx+aD+aE,9230409,8)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Fn6484(m,b+32,9240821,2)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn6524(m,b+32,c)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn6520(m,b+32,base.I32_wrap_i64(e))
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if aC!=0{goto Y
}
Z:aF= *_i32(a,uint32(c)+4)
if aF&64!=0{goto e
}
bD= *_i32(a,uint32(c))
aG=bD-1
*_i32(a,uint32(c))=aG
if aG!=0{goto e
}
if aF&128!=0{goto aa
}
Fn11415(m,c)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto e
A:aa=0
Fn10898(m,aa,2,9602704,aa)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
n=X
goto d
C:k=ab
ad=o+16
goto D
E:bd= *_i32(a,uint32(o))
l=bd+8
goto F
G:G=0
goto i
ab:G=0
goto i
I:F=1
ak=ah-F
if ak!=0{D=D+F
E=E+F
ah=ak
goto H
}
goto ab
J:bg=int32(*_u8(a,uint32(l)+8))
if bg==6{goto ac
}
bj=Fn13655(m,l)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
c=bj
e=i
f=h
goto b
ac:s= *_i32(a,uint32(l))
bh=int32(*_u8(a,uint32(s)+4))
if bh&64!=0{c=s
e=i
f=h
goto b
}
bi= *_i32(a,uint32(s))
*_i32(a,uint32(s))=bi+1
c=s
e=i
f=h
goto b
K:K=0
goto j
ad:K=0
goto j
M:J=1
aq=an-J
if aq!=0{H=H+J
I=I+J
an=aq
goto L
}
goto ad
N:bn=int32(*_u8(a,uint32(l)+8))
if bn==4{goto ae
}
cb=Fn13641(m,l,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
c=j
e=cb
f=h
goto b
ae:ca= *_i64(a,uint32(l))
c=j
e=ca
f=h
goto b
O:Q=0
goto k
af:Q=0
goto k
Q:P=1
aw=at-P
if aw!=0{N=N+P
O=O+P
at=aw
goto P
}
goto af
R:ay=c
goto S
T:az=0
Fn10898(m,az,2,9602704,az)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
t= -1
if c==0{n=t
goto d
}
aA= *_i32(a,uint32(c)+4)
if aA&64!=0{n=t
goto d
}
bv= *_i32(a,uint32(c))
aB=bv-1
*_i32(a,uint32(c))=aB
if aB!=0{n=t
goto d
}
if aA&128!=0{goto ag
}
Fn11415(m,c)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
n=t
goto d
ag:Fn38023(m,c)
a=m.M
n=t
goto d
U:aD=4
goto V
W:aE=2
goto X
Y:Fn6484(m,b+32,9307754,5)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto Z
aa:Fn38023(m,c)
a=m.M
goto e
r:aH=2
goto s
t:Fn6484(m,b+32,9185006,5)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto u
v:Fn6484(m,b+32,9181671,7)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
cf= *_i64(a,uint32(b)+16)
Fn6521(m,b+32,cf)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto w
x: *_i32(a,uint32(l1)+8)=2
goto c
g:Fn11415(m,w)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
aL=int32(*_u16(a,uint32(d)+148))
if aL==0{goto ah
}
if aL&2!=0{goto l
}
x=Fn6501(m,d,g+12)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if x!=0{goto ai
}
aj: *_i32(a,uint32(l1)+8)=2
goto c
y:aI= *_i32(a,uint32(d)+164)
if aI!=0{goto ak
}
al:Fn13748(m,d+164,p)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *_i32(a,uint32(d)+164)
bR= *_i32(a,uint32(d)+168)
R=bR
aK=bQ
am:if p!=0{goto an
}
ao: *_i32(a,uint32(d)+168)=p+R
goto g
ak:bO= *_i32(a,uint32(d)+172)
aJ= *_i32(a,uint32(d)+168)
if uint32(p)<uint32(bO-aJ){R=aJ
aK=aI
goto am
}
goto al
an:base.MemoryCopy(m,R+aK,w,p)
goto ao
ah:bW= *_i32(a,uint32(g)+8)
bX=Fn6531(m,l0,l1,d,0,bW)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto c
l:b2= *_i32(a,uint32(g)+8)
V=Fn6595(m,d)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*_i32(a,uint32(V)+8)=b2
*_i32(a,uint32(V))=4577
b4=int32(*_u8(a,uint32(d)+200))
*_u8(a,uint32(V)+4)=uint8(b4)
r= *_i32(a,uint32(l0)+16)
b5=int32(*_u8(a,uint32(l0)+24))
if b5!=10{goto ap
}
W= *_i32(a,uint32(r)+8)
b8= *_i32(a,uint32(r)+12)
aU= *_i32(a,uint32(r)+16)
*_i32(a,uint32(l1)+8)=aU
*_i32(a,uint32(l1)+4)=b8
*_i32(a,uint32(l1))=W
if aU&65280==0{goto c
}
b9= *_i32(a,uint32(W))
*_i32(a,uint32(W))=b9+1
goto c
ai:aM=9314852
aN=int32(*_u8(a,uint32(x)))
if aN==0{goto aq
}
S=x+1
q=aM
T=6
u=aN
ar:aO=int32(*_u8(a,uint32(q)))
if u!=aO{y=q
z=u
goto f
}
if aO==0{y=q
z=u
goto f
}
if T==0{y=q
z=u
goto f
}
U=1
aP=q+U
aQ=int32(*_u8(a,uint32(S)))
if aQ!=0{S=S+U
q=aP
T=T-U
u=aQ
goto ar
}
y=aP
z=0
f:aR=y
aS=z
as:b0=int32(*_u8(a,uint32(aR)))
Fn11415(m,x)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if aS-b0==0{goto l
}
goto aj
aq:aR=aM
aS=0
goto as
ap:b6= *_i32(a,uint32(l0)+20)
aT= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=aT
*_i32(a,uint32(l1)+4)=b6
*_i32(a,uint32(l1))=r
if aT&65280==0{goto c
}
b7= *_i32(a,uint32(r))
*_i32(a,uint32(r))=b7+1
goto c
}
func Fn6264(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,bq,e,br,bs,b,bt,bu,bv,bw,bx,by,w,bz,d,x int32
var ak,bA,y,bB,bC,al,am,bD,an,ao,ap,aq,bE,c,ar,as int32
var at,z,A,au,bF,av,bG,aw,B,ax,C,ay,bH,D,az,aA int32
var E,F,aB,bI,aC,bJ,aD,G,aE,H,bK,I,aF,aG,J,K int32
var aH,bL,aI,bM,aJ,L,aK,N,O,bN,aL,bO,k,bP,bQ,g int32
var p,aM,aN,P,bR,Q,aO,aP,R,S,aQ,bS,aR,bT,aS,T int32
var aT,U,bU,aU,aV,aW,V,W,aX,bV,aY,bW,aZ,X,a0,Y int32
var a1,bX,a2,bY,bZ,Z,a3,a4,a5,b0,a6,a7,f,aa,l,ab int32
var ac,ad,b1,b2,b3,a8,b4,a9,b5,ba,b6,b7,bb,q,b8,b9 int32
var bc,ca,cb,n,h,r,cc,bd,cd,be,ce,cf,cg,ae,bf,ch int32
var ci,cj,ck,bg,cl,cm,cn,s,co,bh,bi,af,i,ag,o,bj int32
var ah,bk,bl,t,u,bm,bn,cp,cq,cr,ai,cs,ct,j,cu,cv int32
var bo,cw,aj,cx,bp,cy int32
_,_=bu,cm
v=0
bq=m.G0
e=bq-16
m.G0=e
*_i32(a,uint32(e)+8)=v
br=int32(*_u8(a,uint32(l0)+24))
if br==8{goto s
}
t:bt= *(*int32)(unsafe.Add(a,_consts[64]))
bu=Fn11970(m,bt,8421528,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
u: *_i32(a,uint32(l1)+8)=2
b:m.G0=e+16
return
v:w=e+8
bz=m.G0
d=bz-32
m.G0=d
*_i32(a,uint32(d)+24)=0
*_i64(a,uint32(d)+16)=0
x= *_i32(a,uint32(l0)+28)
if uint32(x-3)<=4294967293{goto w
}
y=l0+48
bB=int32(*_u8(a,uint32(l0)+56))
if bB==6{goto x
}
al=1
am=Fn11520(m,y,al)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if am!=0{c=am
goto g
}
an=9
ao=y
ap=al
aq=4
y:Fn11503(m,an,ap,0,aq,ao)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
n= -1
d:m.G0=d+32
if n== -1{goto z
}
h= *_i32(a,uint32(e)+4)
r= *_i32(a,uint32(e))
cc=int32(*_u8(a,uint32(b)+148))
if cc&2!=0{goto A
}
ch=Fn6489(m,b,r,h)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if 0<=ch{goto h
}
Fn11415(m,r)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
B:bw=Fn6590(m,b)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if 0<=bw{goto v
}
Fn6055(m,b)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto u
s:bs= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(bs-8))
if b!=0{goto B
}
goto t
a:return
g:ar= *_i32(a,uint32(c)+16)
if ar==6{goto C
}
D=ar
D:if D==8{goto E
}
I=D
F:if I!=13{Q=I
goto i
}
aF=c+20
aG=9214111
if aF==aG{goto G
}
J=aF
K=aG
aH=13
H:bL=int32(*_u8(a,uint32(J)))
aI=int32(*_u8(a,uint32(bL)+uint32(_consts[65])))
bM=int32(*_u8(a,uint32(K)))
aJ=int32(*_u8(a,uint32(bM)+uint32(_consts[65])))
if aI==aJ{goto I
}
N=aI-aJ
j:if N!=0{goto J
}
K:O= -559038242
if x==1{goto L
}
bN=int32(*_u8(a,uint32(l0)+72))
if bN!=6{goto M
}
k= *_i32(a,uint32(l0)+64)
bP=int32(*_u8(a,uint32(k)+4))
if bP&64!=0{g=k
p=O
goto e
}
bQ= *_i32(a,uint32(k))
*_i32(a,uint32(k))=bQ+1
g=k
p=O
e: *_i32(a,uint32(w))=p
aM=1
if g!=0{goto N
}
aN=aM
O:P=0
f=g
aa=aN
l=P
ab=P
ac=aM
ad=base.B2i32(g==P)
k:Fn6483(m,d+16,aa+ab,9325210,6)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
Fn6524(m,d+16,c)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if ad==0{goto P
}
if ac!=0{goto c
}
ba= *_i32(a,uint32(l)+20)
if ba==0{goto c
}
b6= *_i32(a,uint32(l)+8)
b7= *_i32(a,uint32(l)+16)
bb=ba
q=b7
Q:b8=int32(*_u8(a,uint32(q+8)))
if b8!=0{goto R
}
S:bc=bb-1
if bc!=0{bb=bc
q=q+(32-b6<<2&16)
goto Q
}
c:ca= *_i32(a,uint32(d)+16)
*_i32(a,uint32(e))=ca
cb= *_i32(a,uint32(d)+20)
*_i32(a,uint32(e+4))=cb
n=0
goto d
w:ak=1
Fn11502(m,ak,2)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
an=ak
ao=v
ap=v
aq=0
goto y
x:bC= *_i32(a,uint32(y))
c=bC
goto g
i:if Q==6{goto T
}
aU=Q
U:if aU!=11{goto l
}
aV=c+20
aW=9325193
if aV==aW{goto V
}
V=aV
W=aW
aX=11
W:bV=int32(*_u8(a,uint32(V)))
aY=int32(*_u8(a,uint32(bV)+uint32(_consts[65])))
bW=int32(*_u8(a,uint32(W)))
aZ=int32(*_u8(a,uint32(bW)+uint32(_consts[65])))
if aY==aZ{goto X
}
Y=aY-aZ
m:if Y!=0{goto l
}
Y:a1=1
if x==a1{goto Z
}
bX=int32(*_u8(a,uint32(l0)+72))
if bX==7{goto aa
}
a2=0
Fn10898(m,a2,2,8881887,a2)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
n= -1
goto d
J:bR= *_i32(a,uint32(c)+16)
Q=bR
goto i
C:as=c+20
at=9197641
if as==at{goto ab
}
z=as
A=at
au=6
ac:bF=int32(*_u8(a,uint32(z)))
av=int32(*_u8(a,uint32(bF)+uint32(_consts[65])))
bG=int32(*_u8(a,uint32(A)))
aw=int32(*_u8(a,uint32(bG)+uint32(_consts[65])))
if av==aw{goto ad
}
C=av-aw
n:if C==0{goto ae
}
bH= *_i32(a,uint32(c)+16)
D=bH
goto D
ab:C=0
goto n
af:C=0
goto n
ad:B=1
ax=au-B
if ax!=0{z=z+B
A=A+B
au=ax
goto ac
}
goto af
ae:ay=0
g=ay
p=ay
goto e
E:az=c+20
aA=9214116
if az==aA{goto ag
}
E=az
F=aA
aB=8
ah:bI=int32(*_u8(a,uint32(E)))
aC=int32(*_u8(a,uint32(bI)+uint32(_consts[65])))
bJ=int32(*_u8(a,uint32(F)))
aD=int32(*_u8(a,uint32(bJ)+uint32(_consts[65])))
if aC==aD{goto ai
}
H=aC-aD
o:if H==0{goto K
}
bK= *_i32(a,uint32(c)+16)
I=bK
goto F
ag:H=0
goto o
aj:H=0
goto o
ai:G=1
aE=aB-G
if aE!=0{E=E+G
F=F+G
aB=aE
goto ah
}
goto aj
G:N=0
goto j
ak:N=0
goto j
I:L=1
aK=aH-L
if aK!=0{J=J+L
K=K+L
aH=aK
goto H
}
goto ak
L:g=0
p=O
goto e
M:aL=0
Fn10898(m,aL,2,8882505,aL)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
n= -1
goto d
N:aN=2
goto O
al:b0= *_i32(a,uint32(Z)+24)
a6=0
a7=1
f=a6
aa=a7
l=Z
ab=b0
ac=a6
ad=a7
goto k
p:a4=1
a5=0
f=a5
aa=a4
l=a3
ab=a5
ac=a1
ad=a4
goto k
aa:Z= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(w))= -559038241
if Z!=0{goto al
}
a3=0
goto p
l: *_i32(a,uint32(d))=c+20
Fn10898(m,0,2,9566269,d)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
n= -1
goto d
T:aO=c+20
aP=9325198
if aO==aP{goto am
}
R=aO
S=aP
aQ=6
an:bS=int32(*_u8(a,uint32(R)))
aR=int32(*_u8(a,uint32(bS)+uint32(_consts[65])))
bT=int32(*_u8(a,uint32(S)))
aS=int32(*_u8(a,uint32(bT)+uint32(_consts[65])))
if aR==aS{goto ao
}
U=aR-aS
q:if U==0{goto Y
}
bU= *_i32(a,uint32(c)+16)
aU=bU
goto U
am:U=0
goto q
ap:U=0
goto q
ao:T=1
aT=aQ-T
if aT!=0{R=R+T
S=S+T
aQ=aT
goto an
}
goto ap
V:Y=0
goto m
aq:Y=0
goto m
X:X=1
a0=aX-X
if a0!=0{V=V+X
W=W+X
aX=a0
goto W
}
goto aq
Z: *_i32(a,uint32(w))= -559038241
a3=0
goto p
P:Fn6524(m,d+16,f)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
a8= *_i32(a,uint32(f)+4)
if a8&64!=0{goto c
}
b4= *_i32(a,uint32(f))
a9=b4-1
*_i32(a,uint32(f))=a9
if a9!=0{goto c
}
if a8&128!=0{goto ar
}
Fn11415(m,f)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto c
ar:Fn38023(m,f)
a=m.M
goto c
R:Fn6527(m,d+16,q,b,0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto S
z: *_i32(a,uint32(l1)+8)=2
goto b
h:Fn11415(m,r)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
bg=int32(*_u16(a,uint32(b)+148))
if bg==0{goto as
}
if bg&2!=0{goto r
}
s=Fn6501(m,b,e+12)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if s!=0{goto at
}
au: *_i32(a,uint32(l1)+8)=2
goto b
A:bd= *_i32(a,uint32(b)+164)
if bd!=0{goto av
}
aw:Fn13748(m,b+164,h)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf= *_i32(a,uint32(b)+164)
cg= *_i32(a,uint32(b)+168)
ae=cg
bf=cf
ax:if h!=0{goto ay
}
az: *_i32(a,uint32(b)+168)=h+ae
goto h
av:cd= *_i32(a,uint32(b)+172)
be= *_i32(a,uint32(b)+168)
if uint32(h)<uint32(cd-be){ae=be
bf=bd
goto ax
}
goto aw
ay:base.MemoryCopy(m,ae+bf,r,h)
goto az
as:cl= *_i32(a,uint32(e)+8)
cm=Fn6505(m,l0,l1,b,0,cl)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
goto b
r:cr= *_i32(a,uint32(e)+8)
ai=Fn6595(m,b)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
*_i32(a,uint32(ai)+8)=cr
*_i32(a,uint32(ai))=4614
ct=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(ai)+4)=uint8(ct)
j= *_i32(a,uint32(l0)+16)
cu=int32(*_u8(a,uint32(l0)+24))
if cu!=10{goto aA
}
aj= *_i32(a,uint32(j)+8)
cx= *_i32(a,uint32(j)+12)
bp= *_i32(a,uint32(j)+16)
*_i32(a,uint32(l1)+8)=bp
*_i32(a,uint32(l1)+4)=cx
*_i32(a,uint32(l1))=aj
if bp&65280==0{goto b
}
cy= *_i32(a,uint32(aj))
*_i32(a,uint32(aj))=cy+1
goto b
at:bh=9314852
bi=int32(*_u8(a,uint32(s)))
if bi==0{goto aB
}
af=s+1
i=bh
ag=6
o=bi
aC:bj=int32(*_u8(a,uint32(i)))
if o!=bj{t=i
u=o
goto f
}
if bj==0{t=i
u=o
goto f
}
if ag==0{t=i
u=o
goto f
}
ah=1
bk=i+ah
bl=int32(*_u8(a,uint32(af)))
if bl!=0{af=af+ah
i=bk
ag=ag-ah
o=bl
goto aC
}
t=bk
u=0
f:bm=t
bn=u
aD:cp=int32(*_u8(a,uint32(bm)))
Fn11415(m,s)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if bn-cp==0{goto r
}
goto au
aB:bm=bh
bn=0
goto aD
aA:cv= *_i32(a,uint32(l0)+20)
bo= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=bo
*_i32(a,uint32(l1)+4)=cv
*_i32(a,uint32(l1))=j
if bo&65280==0{goto b
}
cw= *_i32(a,uint32(j))
*_i32(a,uint32(j))=cw+1
goto b
}
func Fn7479(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,l,i,al,K,am,ba,bb,bc,an,bd,be,v,L,N,bf int32
var bg,bh,ao,ap,aq,bi,ar,bj,bk,bl,bm,bn,as,at,au,av int32
var w,bo,aw,ax,bp,ay,az,O,x,aA,aB,bq,br,bs,bt,y int32
var bu,bv,n,e,aC,o,j,bw,bx,aD,aE,z,aF,aG,aH,f int32
var g,A,B,P,by,bz,bA,bB,k,p,q,bC,bD,aI,Q,bE int32
var bF,aJ,bG,R,bH,aK,aL,bI,bJ,aM,C,S,bK,T,U,V int32
var aN,bL,aO,r,D,bM,W,aP,bN,aQ,X,E,Y,Z,aR,bO int32
var aS,s,aT,aU,aV,aa,bP,aW,ab,aX,ac,bQ,bR,aY,bS,bT int32
var h,aZ,a0,ad,bU,F,bV,t,ae,bW,bX,bY,bZ,b0,b1,a1 int32
var af,a2,b2,G,H,c,b3,b4,b5,a3,a4,b6,b7,a5,I,b8 int32
var ag,b9,a6,ah,J,ai,aj,a7,ca,a8,u,cb,a9,cc,cd,ak int32
var d int32
b=l0-72
l=l0-44
i= *_i32(a,uint32(l))
if l2==18{goto x
}
v= *_i32(a,uint32(b))
if i!=0{goto y
}
if v==0{goto z
}
az=v
A:O=0
x= *_i32(a,uint32(az))
if x==O{z=O
goto d
}
aA= *_i32(a,uint32(x)+12)
if aA!=0{goto B
}
y=1
bu= *_i32(a,uint32(x)+4)
if uint32(y)<uint32(bu-7){f=O
g=y
A=y
B=y
goto m
}
bv= *_i32(a,uint32(x)+40)
n=0
e=bv
s:if e==0{goto C
}
o=Fn37997(m,e)
a=m.M
j=Fn11476(m,o,1,24)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if j==0{goto D
}
*_i32(a,uint32(j)+16)=o
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
aD=j+20
if o!=0{goto E
}
F: *_i32(a,uint32(l1))=j
aE=0
*_u8(a,uint32(o+aD))=uint8(aE)
f=e
g=n
A=aE
B=262
m: *_i32(a,uint32(l1)+8)=B
switch l2-4{case 0:goto G
case 1:goto H
case 2:goto I
default:k=f
p=g
q= -1
case 15:goto J
}
e:if p==0{goto t
}
if k==0{goto t
}
bC= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[bC].(func(*base.Module,int32))(m,k)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
t:return q
n:aI= *_i32(a,uint32(b))
if aI==0{goto f
}
Q= *_i32(a,uint32(aI))
if Q==0{goto f
}
bE= *_i32(a,uint32(l))
if bE==1{goto K
}
R=Q
L:bH= *_i32(a,uint32(R)+4)
if bH==17{goto g
}
aK= *_i32(a,uint32(R)+44)
aL=l0-56
bI= *_i32(a,uint32(aL))
if bI!=0{goto M
}
aM=0
N:if aK==0{goto g
}
C=aK
O:if aM!=0{goto P
}
Q:D= *_i32(a,uint32(C)+36)
bM= *_i32(a,uint32(l0-48))
W= *_i32(a,uint32(l0-52))
if W==0{goto R
}
if D==0{goto o
}
S:if bM!=0{goto T
}
aQ=8
U:X= *_i32(a,uint32(D+aQ))
if W!=0{goto V
}
E=0
W:if X==E{goto X
}
if X==0{goto Y
}
if E==0{goto Z
}
Y=X
Z=E
aa:aR=int32(*_u8(a,uint32(Y)))
bO=int32(*_u8(a,uint32(Z)))
if aR!=bO{goto ab
}
aS=1
if aR!=0{Y=Y+aS
Z=Z+aS
goto aa
}
s=1
h:if s==0{goto o
}
d=3
b: *_i32(a,uint32(l1)+8)=d
return 0
x:if i==0{goto n
}
al= *_i32(a,uint32(b))
if al!=0{goto ac
}
ad:am=0
Fn13876(m,am,9022258,am)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto n
ae:if uint32(i)<=3{goto af
}
an=K
ag:bd=Fn7461(m,b,an,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd==0{goto n
}
*_i32(a,uint32(l1)+8)=3
return 0
ac:K= *_i32(a,uint32(al))
if K!=0{goto ae
}
goto ad
a:return 0
af:bb=int32(*_u8(a,uint32(i)+uint32(_consts[67])))
bc= *_i32(a,uint32(K+bb))
an=bc
goto ag
u:aH=1
f=aF
g=aH
A=aG
B=aH
goto m
d:aF=z
aG=1
goto u
y:if v!=0{goto ah
}
ai:N=0
Fn13876(m,N,9022258,N)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
z=N
goto d
aj:if uint32(i)<=3{goto ak
}
ao=L
al:ap=0
aq=Fn7461(m,b,ao,ap)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if aq==0{z=ap
goto d
}
ar=1
bj= *_i32(a,uint32(l0-68))
bk= *_i32(a,uint32(bj))
bl= *_i32(a,uint32(aq)+12)
bm=Fn15371(m,bk,bl,ar)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
n=ar
e=bm
goto s
ah:L= *_i32(a,uint32(v))
if L!=0{goto aj
}
goto ai
ak:bg=int32(*_u8(a,uint32(i)+uint32(_consts[67])))
bh= *_i32(a,uint32(L+bg))
ao=bh
goto al
z:as= *_i32(a,uint32(l0-68))
if as==0{goto am
}
at=0
au= *_i32(a,uint32(as))
if au==at{goto v
}
av= *_i32(a,uint32(au)+12)
if av==0{goto v
}
w=av
an:bo= *_i32(a,uint32(w)+4)
if bo==1{goto ao
}
aw= *_i32(a,uint32(w)+24)
if aw!=0{w=aw
goto an
}
v:ax=0
ap:Fn443(m,b,ax,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
ay= *_i32(a,uint32(b))
if ay==0{z=at
goto d
}
az=ay
goto A
am:aF=0
aG=1
goto u
ao:ax=w
goto ap
B:aB=1
bq= *_i32(a,uint32(l0-68))
br= *_i32(a,uint32(bq))
bs=Fn15371(m,br,aA,aB)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
n=aB
e=bs
goto s
C:aC=1
f=0
g=n
A=aC
B=aC
goto m
D: *_i32(a,uint32(l1)+8)=6
bx= *(*int32)(unsafe.Add(a,_consts[68]))
*_i32(a,uint32(l1))=bx
k=e
p=n
q= -1
goto e
E:base.MemoryCopy(m,aD,e,o)
goto F
p:k=f
p=g
q=0
goto e
J:Fn13636(m,l1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto p
H:Fn13642(m,l1)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto p
G:Fn13640(m,l1)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto p
I:P=0
if A==P{k=f
p=g
q=P
goto e
}
Fn13646(m,l1)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
k=f
p=g
q=P
goto e
i:d=2
goto b
j:c=H
aq:b3= *_i32(a,uint32(c)+12)
if b3!=0{goto w
}
b4= *_i32(a,uint32(c)+28)
if b4!=0{goto w
}
b5= *_i32(a,uint32(c)+24)
if b5==0{goto ar
}
w:a3= *_i32(a,uint32(c)+4)
if a3==3{goto c
}
a5=a3
as:if a5!=1{goto q
}
I= *_i32(a,uint32(c)+36)
b8= *_i32(a,uint32(l0-48))
ag= *_i32(a,uint32(l0-52))
if ag==0{goto at
}
if I==0{goto c
}
au:if b8!=0{goto av
}
a6=8
aw:ah= *_i32(a,uint32(I+a6))
if ag!=0{goto ax
}
J=0
ay:if ah==J{goto az
}
if ah==0{goto aA
}
if J==0{goto aB
}
ai=ah
aj=J
aC:a7=int32(*_u8(a,uint32(ai)))
ca=int32(*_u8(a,uint32(aj)))
if a7!=ca{goto aD
}
a8=1
if a7!=0{ai=ai+a8
aj=aj+a8
goto aC
}
u=1
k:if u==0{goto c
}
q:cb= *_i32(a,uint32(c)+8)
if cb==0{goto c
}
d=ad
goto b
r:G=F
H=t
goto j
f:a2=0
Fn13876(m,a2,9022258,a2)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
goto i
g:aU= *_i32(a,uint32(b))
if aU!=0{goto aE
}
aF:aa=0
Fn13876(m,aa,9022258,aa)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
aW=aa
aG:ab= *_i32(a,uint32(l))
if ab!=0{goto aH
}
h=aW
aI:aZ=2
if h==0{d=aZ
goto b
}
a0= *_i32(a,uint32(l))
if a0==3{d=aZ
goto b
}
ad=3
bU= *_i32(a,uint32(h)+4)
if bU==2{d=ad
goto b
}
F=0
switch a0{case 0:goto aJ
default:case 2:G=F
H=h
goto j
}
t= *_i32(a,uint32(h)+12)
if t==0{goto i
}
ae= *_i32(a,uint32(h)+20)
if ae==0{goto r
}
bW= *_i32(a,uint32(t)+24)
if bW!=0{goto r
}
bX= *_i32(a,uint32(t)+12)
if bX!=0{goto r
}
bY= *_i32(a,uint32(ae)+12)
bZ= *_i32(a,uint32(ae)+16)
if bY==bZ{G=F
H=t
goto j
}
b0=Fn7463(m,b)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
a1=1
af=b0
aK:if af==0{goto i
}
G=a1
H=af
goto j
K:bF= *_i32(a,uint32(Q)+12)
aJ=Fn7461(m,b,bF,0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if aJ==0{goto g
}
R=aJ
goto L
M:bJ= *_i32(a,uint32(l))
aM=base.B2i32(bJ==3)
goto N
o:aT= *_i32(a,uint32(C)+24)
if aT!=0{C=aT
goto O
}
goto g
P:S= *_i32(a,uint32(C)+8)
bK= *_i32(a,uint32(aL))
T=bK+20
if S==T{goto aL
}
if S==0{goto aM
}
if T==0{goto aN
}
U=S
V=T
aO:aN=int32(*_u8(a,uint32(U)))
bL=int32(*_u8(a,uint32(V)))
if aN!=bL{goto aP
}
aO=1
if aN!=0{U=U+aO
V=V+aO
goto aO
}
r=1
l:if r==0{goto o
}
goto Q
aL:r=1
goto l
aM:r=0
goto l
aN:r=0
goto l
aP:r=0
goto l
R:aP=3
if D==0{d=aP
goto b
}
bN= *_i32(a,uint32(D)+12)
if bN!=0{goto S
}
d=aP
goto b
T:aQ=12
goto U
V:E=W+20
goto W
X:s=1
goto h
Y:s=0
goto h
Z:s=0
goto h
ab:s=0
goto h
aE:aV= *_i32(a,uint32(aU))
if aV!=0{aW=aV
goto aG
}
goto aF
aH:aX= *_i32(a,uint32(b))
if aX==0{goto f
}
ac= *_i32(a,uint32(aX))
if ac==0{goto f
}
if uint32(ab)<=3{goto aQ
}
aY=ac
aR:bS=Fn7461(m,b,aY,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
h=bS
goto aI
aQ:bQ=int32(*_u8(a,uint32(ab)+uint32(_consts[67])))
bR= *_i32(a,uint32(ac+bQ))
aY=bR
goto aR
aJ:bV= *_i32(a,uint32(h)+12)
a1=F
af=bV
goto aK
c:a9= *_i32(a,uint32(c)+24)
if G!=0{goto aS
}
ak=a9
aT:if ak!=0{c=ak
goto aq
}
goto i
ar:a4= *_i32(a,uint32(c)+4)
if a4!=3{a5=a4
goto as
}
b6= *_i32(a,uint32(c)+40)
b7=int32(*_u8(a,uint32(b6)))
if b7==0{goto c
}
d=ad
goto b
at:if I==0{goto q
}
b9= *_i32(a,uint32(I)+12)
if b9!=0{goto au
}
goto q
av:a6=12
goto aw
ax:J=ag+20
goto ay
az:u=1
goto k
aA:u=0
goto k
aB:u=0
goto k
aD:u=0
goto k
aS:cc=Fn7461(m,b,a9,0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ak=cc
goto aT
}
func Fn7643(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var F,aN,b,o,G,H,I,aO,J,p,K,g,q,aP,L,aQ int32
var N,O,r,P,aR,aS,Q,c,aT,R,s,S,T,aU,aV,aW int32
var aX,aY,aZ,U,l,V,W,X,Y,a0,Z,t,aa,h,ab,u int32
var a1,ac,a2,ad,v,ae,i,af,w,a3,ag,a4,ah,d,ai,a5 int32
var a6,a7,a8,aj,ak,al,am,a9,ba,bb,bc,bd,be,x,an,bf int32
var bg,ao,e,bh,ap,y,aq,ar,bi,bj,bk,bl,bm,bn,as,n int32
var at,au,av,aw,bo,ax,z,ay,j,az,A,bp,aA,bq,aB,B int32
var aC,k,aD,C,br,aE,bs,aF,f,aG,bt,bu,bv,bw,aH,aI int32
var aJ,aK,bx,by,bz,bA,bB,bC,aL,aM int32
var D,E int64
_,_,_,_=aU,aX,bi,bl
F=0
aN=m.G0
b=aN-16
m.G0=b
o= *_i32(a,uint32(l3))
G=int32(*_i8(a,uint32(o)))
*_i32(a,uint32(l0)+4)=G
H=1
I=o+H
*_i32(a,uint32(l3))=I
if G==H{goto b
}
p=I
K=F
c: *_i32(a,uint32(l0)+8)=K
g= *_i32(a,uint32(p))
*_i32(a,uint32(l3))=p+4
if g!=2147483647{goto d
}
N=F
e: *_i32(a,uint32(l0))=N
O= *_i32(a,uint32(l3))
r= *_i32(a,uint32(O))
*_i32(a,uint32(l3))=O+4
if r!=0{goto f
}
g:m.G0=b+16
return
b:aO=int32(*_i8(a,uint32(o)+1))
J=o+2
*_i32(a,uint32(l3))=J
p=J
K=aO
goto c
d:q=Fn11462(m,g+1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
L= *_i32(a,uint32(l3))
if g!=0{goto h
}
i:aQ=0
*_u8(a,uint32(g+q))=uint8(aQ)
*_i32(a,uint32(l3))=g+L
N=q
goto e
a:return
h:base.MemoryCopy(m,q,L,g)
goto i
f:P=Fn11440(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(l0)+12)=P
Fn13253(m,P,r,5794,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Q=r
j:c=Fn11437(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(c)+24)=0
D=0
*_i64(a,uint32(c)+16)=D
*_i64(a,uint32(c)+8)=D
*_i64(a,uint32(c))=D
R= *_i32(a,uint32(l3))
s= *_i32(a,uint32(R))
S=R+4
*_i32(a,uint32(l3))=S
T= *_i32(a,uint32(l0)+12)
if s==2147483647{goto k
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=c
aX=Fn13291(m,T,S,s,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(l3))
U=aZ+s
*_i32(a,uint32(l3))=U
l=U
l:V=int32(*_i8(a,uint32(l)))
W=1
X=l+W
*_i32(a,uint32(l3))=X
*_i32(a,uint32(c)+8)=V
Y=0
if V==W{goto m
}
t=X
aa=Y
n: *_i32(a,uint32(c)+12)=aa
h= *_i32(a,uint32(t))
ab=t+4
*_i32(a,uint32(l3))=ab
if h!=2147483647{goto o
}
v=ab
ae=Y
p: *_i32(a,uint32(c))=ae
i= *_i32(a,uint32(v))
af=v+4
*_i32(a,uint32(l3))=af
if i!=2147483647{goto q
}
d=af
ai=0
r: *_i32(a,uint32(c)+4)=ai
a5=int32(*_u8(a,uint32(d)+3))
a6=int32(*_u8(a,uint32(d)+2))
a7=int32(*_u8(a,uint32(d)+1))
a8=int32(*_u8(a,uint32(d)))
*_i32(a,uint32(l3))=d+4
aj=10
ak=2
al=18
am=26
a9= *_i32(a,uint32(l1+a7<<(uint(aj)%32)+a8<<(uint(ak)%32)+a6<<(uint(al)%32)+a5<<(uint(am)%32)))
*_i32(a,uint32(c)+20)=a9
ba=int32(*_u8(a,uint32(d)+7))
bb=int32(*_u8(a,uint32(d)+6))
bc=int32(*_u8(a,uint32(d)+5))
bd=int32(*_u8(a,uint32(d)+4))
*_i32(a,uint32(l3))=d+8
be= *_i32(a,uint32(l2+bc<<(uint(aj)%32)+bd<<(uint(ak)%32)+bb<<(uint(al)%32)+ba<<(uint(am)%32)))
*_i32(a,uint32(c)+16)=be
x= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l3))=d+12
if x!=0{goto s
}
t:aM=Q-1
if aM!=0{Q=aM
goto j
}
goto g
k: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=c
aU=Fn13301(m,T,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(l3))
l=aW
goto l
m:a0=int32(*_i8(a,uint32(l)+1))
Z=l+2
*_i32(a,uint32(l3))=Z
t=Z
aa=a0
goto n
o:u=Fn11462(m,h+1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
ac= *_i32(a,uint32(l3))
if h!=0{goto u
}
v:a2=0
*_u8(a,uint32(h+u))=uint8(a2)
ad=h+ac
*_i32(a,uint32(l3))=ad
v=ad
ae=u
goto p
u:base.MemoryCopy(m,u,ac,h)
goto v
q:w=Fn11462(m,i+1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
ag= *_i32(a,uint32(l3))
if i!=0{goto w
}
x:a4=0
*_u8(a,uint32(w+i))=uint8(a4)
ah=ag+i
*_i32(a,uint32(l3))=ah
d=ah
ai=w
goto r
w:base.MemoryCopy(m,w,ag,i)
goto x
s:an=Fn11440(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(c)+24)=an
Fn13253(m,an,x,5794,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
ao=x
y:e=Fn11437(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(e)+24)=0
E=0
*_i64(a,uint32(e)+16)=E
*_i64(a,uint32(e)+8)=E
*_i64(a,uint32(e))=E
ap= *_i32(a,uint32(l3))
y= *_i32(a,uint32(ap))
aq=ap+4
*_i32(a,uint32(l3))=aq
ar= *_i32(a,uint32(c)+24)
if y==2147483647{goto z
}
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=e
bl=Fn13291(m,ar,aq,y,b)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(l3))
as=bn+y
*_i32(a,uint32(l3))=as
n=as
A:at=int32(*_i8(a,uint32(n)))
au=1
av=n+au
*_i32(a,uint32(l3))=av
*_i32(a,uint32(e)+8)=at
aw=0
if at==au{goto B
}
z=av
ay=aw
C: *_i32(a,uint32(e)+12)=ay
j= *_i32(a,uint32(z))
az=z+4
*_i32(a,uint32(l3))=az
if j!=2147483647{goto D
}
B=az
aC=aw
E: *_i32(a,uint32(e))=aC
k= *_i32(a,uint32(B))
aD=B+4
*_i32(a,uint32(l3))=aD
if k!=2147483647{goto F
}
f=aD
aG=0
G: *_i32(a,uint32(e)+4)=aG
bt=int32(*_u8(a,uint32(f)+3))
bu=int32(*_u8(a,uint32(f)+2))
bv=int32(*_u8(a,uint32(f)+1))
bw=int32(*_u8(a,uint32(f)))
*_i32(a,uint32(l3))=f+4
aH=10
aI=2
aJ=18
aK=26
bx= *_i32(a,uint32(l1+bv<<(uint(aH)%32)+bw<<(uint(aI)%32)+bu<<(uint(aJ)%32)+bt<<(uint(aK)%32)))
*_i32(a,uint32(e)+20)=bx
by=int32(*_u8(a,uint32(f)+7))
bz=int32(*_u8(a,uint32(f)+6))
bA=int32(*_u8(a,uint32(f)+5))
bB=int32(*_u8(a,uint32(f)+4))
*_i32(a,uint32(l3))=f+8
bC= *_i32(a,uint32(l2+bA<<(uint(aH)%32)+bB<<(uint(aI)%32)+bz<<(uint(aJ)%32)+by<<(uint(aK)%32)))
*_i32(a,uint32(e)+16)=bC
aL=ao-1
if aL!=0{ao=aL
goto y
}
goto t
z: *_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=e
bi=Fn13301(m,ar,b)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(l3))
n=bk
goto A
B:bo=int32(*_i8(a,uint32(n)+1))
ax=n+2
*_i32(a,uint32(l3))=ax
z=ax
ay=bo
goto C
D:A=Fn11462(m,j+1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
aA= *_i32(a,uint32(l3))
if j!=0{goto H
}
I:bq=0
*_u8(a,uint32(j+A))=uint8(bq)
aB=j+aA
*_i32(a,uint32(l3))=aB
B=aB
aC=A
goto E
H:base.MemoryCopy(m,A,aA,j)
goto I
F:C=Fn11462(m,k+1)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
aE= *_i32(a,uint32(l3))
if k!=0{goto J
}
K:bs=0
*_u8(a,uint32(k+C))=uint8(bs)
aF=aE+k
*_i32(a,uint32(l3))=aF
f=aF
aG=C
goto G
J:base.MemoryCopy(m,C,aE,k)
goto K
}
func Fn9535(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,aS,c,i,X,aT,F,aU,Y,Z,aV,aa,G,aW,aX,ab int32
var aY,O,aZ,a0,ac,ad,a1,w,H,ae,a2,af,ag,a3,a4,j int32
var k,P,ah,ai,aj,a5,ak,Q,a6,I,J,K,L,a7,al,N int32
var am,a8,an,ao,a9,ba,g,h,ap,R,aq,ar,as,bb,at,S int32
var bc,l,n,au,av,aw,ax,ay,az,bd,x,y,z,aA,aB,aC int32
var aD,be,o,p,q,r,s,aE,T,bf,aF,bg,bh,bi,bj,U int32
var d,A,B,C,t,e,bk,f,bl,bm,bn,bo,bp,bq,aG,br int32
var bs,bt,bu,bv,D,bw,aH,bx,by,bz,bA,bB,bC,bD,bE,V int32
var u,aI,aJ,bF,bG,bH,bI,bJ,bK,bL,W,bM,aK,bN,aL,aM int32
var v,bO,E,bP,aN,bQ,bR,bS,bT,aO,bU,bV,bW,bX int32
var aP,aQ,aR int64
_,_,_=bi,bs,bu
b=0
aS=m.G0
c=aS-96
m.G0=c
i= *_i32(a,uint32(l0)+28)
if l2!=0{goto t
}
if uint32(i-4)<=4294967292{goto u
}
O=l0+48
aZ=int32(*_u8(a,uint32(l0)+56))
if aZ==6{goto v
}
ac=1
ad=Fn11520(m,O,ac)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if ad!=0{w=ad
goto l
}
I=9
J=O
K=4
L=ac
f:Fn11503(m,I,L,0,K,J)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
g:m.G0=c+96
return
c:e=Fn14745(m)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
f=Fn11436(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
aP=0
*_i64(a,uint32(f)+12)=aP
*_i64(a,uint32(f)+4)=aP
*_i32(a,uint32(f))=27832196
bm=Fn14755(m,e,f)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm!=0{goto w
}
x:bs=Fn14754(m,e,30,1)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu=Fn14754(m,e,49,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[69]))
if D==0{goto e
}
bw=int32(*_u8(a,uint32(D)))
if bw==0{goto e
}
aH=Fn14747(m,e,D)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if aH<0{goto y
}
if aH==0{goto e
}
*_i32(a,uint32(c)+48)=D
Fn10898(m,0,8,9592476,c+48)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
e:bA=Fn9527(m,e,B,C)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA==0{goto z
}
A: *_i32(a,uint32(l1)+8)=2
m:if d==0{goto h
}
V=c+76
aQ=0
*_i64(a,uint32(V)+12)=aQ
*_i64(a,uint32(V)+4)=aQ
*_i32(a,uint32(V))=27832196
u=c+76
aI= *_i32(a,uint32(d)+16)
*_i32(a,uint32(u)+12)=aI
*_i32(a,uint32(u)+4)=d+20
aJ=0
*_i32(a,uint32(u)+16)=aJ
*_i32(a,uint32(u)+8)=aI
bF= *_i32(a,uint32(u))
if bF==aJ{goto B
}
C:bG=Fn14756(m,e,c+76)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG<0{goto D
}
bK=Fn14758(m,e)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if 0<=bK{goto E
}
*_i32(a,uint32(l1)+8)=2
h:if l2==0{goto i
}
bS=int32(*_u8(a,uint32(d)+4))
if bS&64!=0{goto i
}
bT= *_i32(a,uint32(d))
aO=bT-1
*_i32(a,uint32(d))=aO
if aO!=0{goto i
}
Fn11415(m,d)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
i:Fn14434(m,f)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
Fn11415(m,f)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Fn14746(m,e)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto g
b:aE=0
T=Fn11241(m,al+20,9137603,o,aE,aE)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if T!=0{goto F
}
G: *_i32(a,uint32(l1)+8)=2
goto g
H:o=base.B2i32(az!=0)
p=n
q=g
r=h
s=l
goto b
n:Fn11503(m,aA,aC,0,aD,aB)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto g
d:aA=9
aB=x
aC=y
aD=z
goto n
o:if i==1{goto I
}
N=l0- -64
am=int32(*_u8(a,uint32(l0)+72))
if am!=6{goto J
}
ba= *_i32(a,uint32(N))
g=ba
h=b
j:if uint32(i)<3{goto K
}
R=l0+80
aq=int32(*_u8(a,uint32(l0)+88))
if aq!=6{goto L
}
at= *_i32(a,uint32(R))
if at!=0{S=at
goto p
}
l=b
n=0
q:au=0
if i!=4{o=au
p=n
q=g
r=h
s=l
goto b
}
av=int32(*_u8(a,uint32(l0)+104))
if av==3{goto M
}
aw=2
if av==aw{o=au
p=n
q=g
r=h
s=l
goto b
}
ax=4
ay=l0+96
az=Fn11523(m,ay,ax)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if az!=2{goto H
}
x=ay
y=ax
z=aw
goto d
t:if uint32(i-5)<=4294967291{goto N
}
F=l0+48
aU=int32(*_u8(a,uint32(l0)+56))
if aU!=6{goto O
}
aa= *_i32(a,uint32(F))
if aa!=0{G=aa
goto r
}
al=0
goto o
N:X=1
Fn11502(m,X,4)
a=m.M
aT=m.ExcPending
if aT==0{aA=X
aB=b
aC=b
aD=b
goto n
}
a:return
r:aW= *_i32(a,uint32(G)+16)
aX=Fn37997(m,G+20)
a=m.M
if aW==aX{al=G
goto o
}
x=F
y=1
z=16
goto d
O:Y=1
Z=Fn11520(m,F,Y)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if Z!=0{G=Z
goto r
}
x=F
y=Y
z=16
goto d
u:ab=1
Fn11502(m,ab,3)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
I=ab
J=b
K=0
L=b
goto f
l:if i==1{goto P
}
H=l0- -64
ae=int32(*_u8(a,uint32(l0)+72))
if ae!=6{goto Q
}
a4= *_i32(a,uint32(H))
j=a4
k=b
k:if i!=3{goto s
}
P=l0+80
ah=int32(*_u8(a,uint32(l0)+88))
if ah!=6{goto R
}
ak= *_i32(a,uint32(P))
if ak==0{goto s
}
Q=ak
S:a6= *_i32(a,uint32(Q)+16)
d=w
A=a6
B=j
C=k
t=Q+20
goto c
v:a0= *_i32(a,uint32(O))
w=a0
goto l
P:d=w
A=0
B=b
C=b
t=b
goto c
Q:switch ae-1{case 0:j=b
k=b
goto k
default:case 6:goto T
}
af=2
ag=Fn11520(m,H,af)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if ag!=0{j=ag
k=b
goto k
}
I=9
J=H
K=27
L=af
goto f
T:a2= *_i32(a,uint32(H))
j=b
k=a2
goto k
s:d=w
A=0
B=j
C=k
t=b
goto c
R:if ah==1{goto U
}
ai=3
aj=Fn11520(m,P,ai)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if aj!=0{Q=aj
goto S
}
I=9
J=P
K=5
L=ai
goto f
U:d=w
A=0
B=j
C=k
t=b
goto c
I:o=0
p=b
q=b
r=b
s=b
goto b
J:switch am-1{case 0:g=b
h=b
goto j
default:case 6:goto V
}
an=2
ao=Fn11520(m,N,an)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if ao!=0{g=ao
h=b
goto j
}
x=N
y=an
z=27
goto d
V:a8= *_i32(a,uint32(N))
g=b
h=a8
goto j
K:ap=0
o=ap
p=ap
q=g
r=h
s=b
goto b
p:bc= *_i32(a,uint32(S)+16)
l=S+20
n=bc
goto q
L:if aq==1{l=b
n=0
goto q
}
ar=3
as=Fn11520(m,R,ar)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if as!=0{S=as
goto p
}
x=R
y=ar
z=5
goto d
M:o=1
p=n
q=g
r=h
s=l
goto b
F:aF=Fn11229(m,T,-1)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *(*int32)(unsafe.Add(a,_consts[68]))
bi=Fn11207(m,T,3)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if aF!=0{goto W
}
U=bh
X:if U!=0{d=U
A=p
B=q
C=r
t=s
goto c
}
goto G
W:U=aF
goto X
w:Fn14434(m,f)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn11415(m,f)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Fn14746(m,e)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
aG=0
Fn10898(m,aG,1,8670345,aG)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto x
y: *_i32(a,uint32(c)+32)=D
Fn10898(m,0,2,9592541,c+32)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto e
z:if A==0{goto m
}
bC=Fn14748(m,e,t)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if 0<=bC{goto m
}
*_i32(a,uint32(c)+16)=t
Fn10898(m,0,2,9591010,c+16)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto A
B: *_i32(a,uint32(u))=27832196
goto C
D:bI= *_i32(a,uint32(f)+4)
*_i32(a,uint32(c))=bI
Fn10898(m,0,2,8635152,c)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto h
E:W=c+56
aR=0
*_i64(a,uint32(W)+12)=aR
*_i64(a,uint32(W)+4)=aR
*_i32(a,uint32(W))=27832196
Fn14757(m,e,c+56)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
aK= *_i32(a,uint32(c)+64)
if aK!=0{goto Y
}
v=0
Z:bO= *_i32(a,uint32(c)+60)
E=Fn11462(m,(v+28)&-8)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(E)+16)=v
*_i64(a,uint32(E)+8)=0
*_i64(a,uint32(E))=94489280513
aN=E+20
if v!=0{goto aa
}
ab: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=E
bQ=0
*_u8(a,uint32(v+aN))=uint8(bQ)
Fn14434(m,c+56)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto h
Y:bN= *_i32(a,uint32(c)+60)
aL=0
*_u8(a,uint32(bN+aK-1))=uint8(aL)
aM= *_i32(a,uint32(c)+64)
v=aM-base.B2i32(aM!=aL)
goto Z
aa:base.MemoryCopy(m,aN,bO,v)
goto ab
}
func Fn10545(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var Q,aX,aY,aZ,b,j,a0,a1,a2,a3,a4,a5,a6,R,a7,r int32
var s,l,S,al,T,am,z,an,U,V,A,ao,W,ap,B,aq int32
var f,d,g,t,a8,C,D,X,Y,ar,Z,as,at,aa,u,v int32
var w,n,o,p,E,F,au,av,ab,aw,ax,ay,G,H,a9,ba int32
var ac,az,aA,bb,bc,bd,be,bf,bg,bh,bi,bj,aB,bk,bl,bm int32
var bn,bo,bp,bq,br,bs,aC,bt,c,bu,bv,ad,bw,ae,bx,by int32
var bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO int32
var bP,bQ,bR,aD,bS,bT,bU,bV,bW,bX,aE,bY,bZ,b0,b1,b2 int32
var I,b3,aF,b4,b5,aG,b6,aH,aI,af,b7,h,b8,b9,aJ,ca int32
var J,cb,cc,cd,aK,ce,aL,cf,x,cg,ch,i,q,ci,cj,aM int32
var k,ag,aN,K,ah,L,ai,ck,cl,aO,cm,cn,aP,aQ,co,cp int32
var cq,aR,aj,ak,aS,cr,cs,ct,cu,aT,N,cv,cw,aU,cx,cy int32
var cz,cA,aV,cB,cC,cD,cE,cF,y,cG,cH,cI,cJ,cK,cL,cM int32
var cN,cO,cP,cQ,O,cR,P,cS,cT,cU,cV,cW,cX,cY,cZ,aW int32
var c0,c1,c2,c3,c4,c5,e int32
_,_,_,_,_,_,_=ba,br,b1,cc,cg,cU,cY
Q=0
aX=m.G0
aY=m.G4
if aX-aY<65536{goto n
}
aZ=m.G0
b=aZ-576
m.G0=b
j=0
if l5==j{e=j
goto b
}
a0= *_i32(a,uint32(l1)+8)
a1= *_i32(a,uint32(a0)+68)
m.T0[a1].(func(*base.Module,int32))(m,b+12)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(b)+20)
a4= *_i32(a,uint32(a3))
a5=m.T0[a4].(func(*base.Module,int32,int32)int32)(m,l1,b+12)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5==1{e=j
goto b
}
R=int32(*_u8(a,uint32(b)+24))
switch R-3{case 0:e=j
goto b
case 1:goto o
default:}
switch R-254{case 0:goto p
case 1:goto q
default:}
*_i32(a,uint32(b))=R
cY=Fn13850(m,b+8,0,8821616,b)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
aW= *_i32(a,uint32(l1)+136)
c0= *_i32(a,uint32(b)+8)
c1= *_i32(a,uint32(aW)+556)
c2= *_i32(a,uint32(c1)+4)
m.T0[c2].(func(*base.Module,int32,int32,int32,int32))(m,aW,2054,9431854,c0)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4= *_i32(a,uint32(b)+8)
Fn11415(m,c4)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
e=j
b:m.G0=b+576
return e
n:base.Wasm_trap_unreachable()
for{}
a:return 0
o:bj= *_i32(a,uint32(l1)+4)
aB= *_i32(a,uint32(bj))
bk=int32(*_u8(a,uint32(aB)+4))
if bk==0{goto r
}
s: *_i32(a,uint32(b)+28)=l4
*_i32(a,uint32(b)+32)=l5+1
bp= *_i32(a,uint32(b)+20)
bq= *_i32(a,uint32(bp)+4)
br=m.T0[bq].(func(*base.Module,int32,int32)int32)(m,l1,b+12)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
e=j
goto b
p:bf= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l6))=bf
bg= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l7))=bg
bh= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l8))=bh
bi= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l9))=bi
e=1
goto b
q:a7=int32(*_u8(a,uint32(b)+565))
if a7!=0{goto t
}
u:ac= *_i32(a,uint32(l1)+136)
az= *_i32(a,uint32(ac)+556)
aA= *_i32(a,uint32(b)+572)
if aA!=0{goto v
}
bd= *_i32(a,uint32(az))
m.T0[bd].(func(*base.Module,int32))(m,ac)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
e=1
goto b
t:r= *_i32(a,uint32(l1)+136)
s=r+513
l=b+565
S=5
if(s^l)&3!=0{goto w
}
if l&3==0{goto x
}
al=int32(*_u8(a,uint32(l)))
*_u8(a,uint32(s))=uint8(al)
if al==0{goto y
}
T=r+514
am=4
z=b+566
if z&3==0{f=T
d=z
g=am
t=1
goto d
}
an=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(T))=uint8(an)
if an==0{n=T
o=z
p=am
goto c
}
U=r+515
V=3
A=b+567
if A&V==0{f=U
d=A
g=V
t=1
goto d
}
ao=int32(*_u8(a,uint32(A)))
*_u8(a,uint32(U))=uint8(ao)
if ao==0{n=U
o=A
p=V
goto c
}
W=r+516
ap=2
B=b+568
if B&3==0{f=W
d=B
g=ap
t=1
goto d
}
aq=int32(*_u8(a,uint32(B)))
*_u8(a,uint32(W))=uint8(aq)
if aq==0{n=W
o=B
p=ap
goto c
}
f=r+517
d=b+569
g=1
t=1
d:if t==0{G=f
H=d
goto f
}
a8=int32(*_u8(a,uint32(d)))
if a8==0{u=f
v=d
w=g
goto g
}
if uint32(g)<4{u=f
v=d
w=g
goto g
}
C=f
D=d
X=g
z:Y= *_i32(a,uint32(D))
ar= -2139062144
if(16843008-Y|Y)&ar!=ar{n=C
o=D
p=X
goto c
}
*_i32(a,uint32(C))=Y
Z=4
as=C+Z
at=D+Z
aa=X-Z
if 3<uint32(aa){C=as
D=at
X=aa
goto z
}
u=as
v=at
w=aa
g:if w==0{G=u
H=v
goto f
}
n=u
o=v
p=w
c:E=n
F=o
au=p
A:av=int32(*_u8(a,uint32(F)))
*_u8(a,uint32(E))=uint8(av)
if av==0{G=E
H=F
goto f
}
ab=1
aw=E+ab
ax=F+ab
ay=au-ab
if ay!=0{E=aw
F=ax
au=ay
goto A
}
G=aw
H=ax
f:a9=0
*_u8(a,uint32(G))=uint8(a9)
ba=Fn37997(m,H)
a=m.M
goto u
w:u=s
v=l
w=S
goto g
x:f=s
d=l
g=S
t=1
goto d
y:n=s
o=l
p=S
goto c
v:bb= *_i32(a,uint32(az)+4)
m.T0[bb].(func(*base.Module,int32,int32,int32,int32))(m,ac,aA,9431854,b+52)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
e=1
goto b
B:aC=b+28
bt=m.G0
c=bt-608
m.G0=c
bu= *_i32(a,uint32(l1))
bv= *_i32(a,uint32(bu)+8)
ad= *_i32(a,uint32(bv)+16)
if ad!=0{goto C
}
D:ae= *(*int32)(unsafe.Add(a,_consts[70]))
if ae!=0{goto E
}
F:by= *_i32(a,uint32(l1)+8)
bz= *_i32(a,uint32(by)+68)
m.T0[bz].(func(*base.Module,int32))(m,c+44)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *_i32(a,uint32(l1)+8)
bC= *_i32(a,uint32(bB)+64)
m.T0[bC].(func(*base.Module,int32))(m,c+24)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=1
*_u8(a,uint32(c)+58)=uint8(bE)
bF= *_i32(a,uint32(c)+52)
bG= *_i32(a,uint32(bF)+4)
bH=m.T0[bG].(func(*base.Module,int32,int32)int32)(m,l1,c+44)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH==0{goto G
}
bO= *_i32(a,uint32(c)+32)
bP= *_i32(a,uint32(bO))
bQ=m.T0[bP].(func(*base.Module,int32,int32)int32)(m,l1,c+24)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ!=1{goto H
}
I:bS=Fn14000(m)
a=m.M
*_i32(a,uint32(c)+16)=bS
Fn13870(m,2,9094216,c+16)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *_i32(a,uint32(l1)+704)
bV= *_i32(a,uint32(bU)+4)
m.T0[bV].(func(*base.Module,int32,int32))(m,l1+700,6)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
I=Q
j:b3= *_i32(a,uint32(c)+52)
aF= *_i32(a,uint32(b3)+8)
if aF!=0{goto J
}
K:b5= *_i32(a,uint32(c)+32)
aG= *_i32(a,uint32(b5)+8)
if aG==0{i=I
goto k
}
m.T0[aG].(func(*base.Module,int32))(m,c+24)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
i=I
k:if i==0{goto L
}
q=l5+1
if 32769<=uint32(q){goto M
}
aM=c-(l5+16)&-16
m.G0=aM
k=aM
N:if l5!=0{goto O
}
P:ag=0
*_u8(a,uint32(l5+k))=uint8(ag)
aN=1
if uint32(q)<=uint32(aN){goto Q
}
K=q
R:if K!=1{goto S
}
ak=ag
T:aS=ak+k
cr=int32(*_u8(a,uint32(aS)))
cs=base.I32_rem_u_s(ak,int32(20))
ct=int32(*_u8(a,uint32(l2+cs)))
cu=cr^ct
*_u8(a,uint32(aS))=uint8(cu)
U:aT=0
N=Fn18600(m,i)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if N<=0{goto V
}
*_i32(a,uint32(c)+44)=N
if uint32(N)<=uint32(l5+41){goto W
}
cE=Fn11462(m,N)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*_i32(a,uint32(aC))=cE
y=Fn18625(m,i)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if y==0{goto h
}
cH=Fn17948(m,y)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH<=0{goto h
}
cJ=Fn19386(m,y,4)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if cJ<=0{goto h
}
cL= *_i32(a,uint32(aC))
cM=Fn17953(m,y,cL,c+44,k,q)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if 0<cM{goto X
}
h: *_i32(a,uint32(c)+44)=0
X:Fn18622(m,y)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
Fn18570(m,i)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ= *_i32(a,uint32(c)+44)
O=cQ
l:if uint32(q)<32769{P=O
goto i
}
Fn11415(m,k)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
P=O
i:m.G0=c+608
*_i32(a,uint32(b)+32)=P
cS= *_i32(a,uint32(b)+20)
cT= *_i32(a,uint32(cS)+4)
cU=m.T0[cT].(func(*base.Module,int32,int32)int32)(m,l1,b+12)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW= *_i32(a,uint32(b)+28)
Fn11415(m,cW)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
e=j
goto b
r:bl= *_i32(a,uint32(aB))
bm= *_i32(a,uint32(bl))
bn= *_i32(a,uint32(bm)+16)
bo=Fn37990(m,bn,8511246)
a=m.M
if bo!=0{goto B
}
goto s
m:aI=0
af=Fn11241(m,aH,9137603,8,aI,aI)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if af==0{P=0
goto i
}
h=Fn11229(m,af,-1)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if h==0{x=Q
goto e
}
b9= *_i32(a,uint32(h)+16)
aJ=Fn17258(m,h+20,b9)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
J=Fn19135(m,aJ)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc=Fn17198(m,aJ)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
aK= *_i32(a,uint32(h)+4)
if aK&64!=0{x=J
goto e
}
ce= *_i32(a,uint32(h))
aL=ce-1
*_i32(a,uint32(h))=aL
if aL!=0{x=J
goto e
}
if aK&128!=0{goto Y
}
Fn11415(m,h)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
x=J
e:cg=Fn11207(m,af,3)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
i=x
goto k
C:bw=int32(*_u8(a,uint32(ad)))
if bw!=0{aH=ad
goto m
}
goto D
E:bx=int32(*_u8(a,uint32(ae)))
if bx!=0{aH=ae
goto m
}
goto F
G:bJ=Fn14000(m)
a=m.M
*_i32(a,uint32(c))=bJ
Fn13870(m,2,9094257,c)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(l1)+704)
bM= *_i32(a,uint32(bL)+4)
m.T0[bM].(func(*base.Module,int32,int32))(m,l1+700,6)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
I=Q
goto j
Z:bX= *_i32(a,uint32(c)+40)
aE=Fn17258(m,aD,bX)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ=Fn19135(m,aE)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1=Fn17198(m,aE)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
I=bZ
goto j
H:aD= *_i32(a,uint32(c)+36)
if aD!=0{goto Z
}
goto I
J:m.T0[aF].(func(*base.Module,int32))(m,c+44)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto K
Y:Fn38023(m,h)
a=m.M
x=J
goto e
L:P=0
goto i
M:ci=Fn11462(m,q)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
k=ci
goto N
O:base.MemoryCopy(m,k,l4,l5)
goto P
Q:K=aN
goto R
S:ah=l2
L=ag
aa:ai=L+k
ck=int32(*_u8(a,uint32(ai)))
cl=base.I32_div_u_s(L,int32(20))
aO=ah+cl*-20
cm=int32(*_u8(a,uint32(aO)))
cn=ck^cm
*_u8(a,uint32(ai))=uint8(cn)
aP=1
aQ=ai+aP
co=int32(*_u8(a,uint32(aQ)))
cp=int32(*_u8(a,uint32(aO+aP)))
cq=co^cp
*_u8(a,uint32(aQ))=uint8(cq)
aR=2
aj=L+aR
if K&-2!=aj{ah=ah+aR
L=aj
goto aa
}
if K&1==0{goto U
}
ak=aj
goto T
V:Fn18570(m,i)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
aU= *_i32(a,uint32(l1)+136)
cx= *_i32(a,uint32(aU)+556)
cy= *_i32(a,uint32(cx)+4)
m.T0[cy].(func(*base.Module,int32,int32,int32,int32))(m,aU,2000,9431854,8870827)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
O=aT
goto l
W:Fn18570(m,i)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
aV= *_i32(a,uint32(l1)+136)
cB= *_i32(a,uint32(aV)+556)
cC= *_i32(a,uint32(cB)+4)
m.T0[cC].(func(*base.Module,int32,int32,int32,int32))(m,aV,2000,9431854,8841610)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
O=aT
goto l
}
func Fn11269(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var V,b,h,i,W,p,X,Y,Z,aa,ab,ac,A,ad,k,ae int32
var af,ag,ah,q,B,ai,aj,ak,r,C,D,al,E,F,am,an int32
var ao,G,d,ap,aq,j,ar,as,at,au,av,aw,ax,ay,H,az int32
var s,aA,aB,aC,aD,t,aE,e,aF,I,aG,u,aH,aI,aJ,aK int32
var aL,aM,aN,aO,aP,J,aQ,l,aR,aS,aT,aU,v,K,aV,aW int32
var aX,w,L,N,aY,O,P,aZ,a0,a1,Q,f,a2,a3,x,g int32
var a4,a5,a6,a7,a8,a9,ba,bb,R,bc,y,bd,be,bf,bg,bh int32
var bi,bj,bk,S,T,c int32
var bl,n,o,bm,bn,bo,U,bp,bq,br,z,bs,bt int64
V=m.G0
b=V-160
m.G0=b
h= *_i32(a,uint32(l0)+4)
switch l1-1{case 0,1,2,3:goto k
default:c= -2
case 5:goto l
case 9:goto m
case 11:goto n
}
b:m.G0=b+160
return c
o:if v!=3{goto p
}
T=0
q:c=T
goto b
r:if q==3{goto s
}
S=0
t:c=S
goto b
k: *_i32(a,uint32(b)+152)=1
x=4
*_i32(a,uint32(b)+136)=x
*_i32(a,uint32(b)+120)=x
*_i64(a,uint32(b)+128)=base.I64_extend_i32_s(l2)
*_i64(a,uint32(b)+112)=base.I64_extend_i32_u(l1)
if l1==x{goto u
}
if l1&-2!=2{goto v
}
if l3==0{z=1024
goto f
}
br=int64(*_i32(a,uint32(l3)))
z=br
f: *_i32(a,uint32(b)+152)=4
*_i64(a,uint32(b)+144)=z
v:g=Fn11438(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(g)+16)=17
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
a5=0
*_u8(a,uint32(g)+37)=uint8(a5)
bs= *(*int64)(unsafe.Add(a,_consts[71]))
*_i64(a,uint32(g)+20)=bs
bt= *(*int64)(unsafe.Add(a,_consts[72]))
*_i64(a,uint32(g)+28)=bt
a6=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
*_u8(a,uint32(g)+36)=uint8(a6)
a7= *_i32(a,uint32(h)+8)
a8=Fn12025(m,a7,g,b+96,3,b+112)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=int32(*_u8(a,uint32(g)+4))
if ba&64!=0{goto g
}
bb= *_i32(a,uint32(g))
R=bb-1
*_i32(a,uint32(g))=R
if R!=0{goto g
}
Fn11415(m,g)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
g:y= -1
if a8==y{goto w
}
bh=int32(*_u8(a,uint32(b)+104))
if bh==0{c=y
goto b
}
bi=Fn13668(m,b+96)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn13803(m,b+96)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
c=bi-1
goto b
m:e=Fn11438(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(e)+16)=15
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
I=0
*_u8(a,uint32(e)+35)=uint8(I)
bn= *(*int64)(unsafe.Add(a,_consts[74]))
*_i64(a,uint32(e)+20)=bn
bo= *(*int64)(unsafe.Add(a,_consts[75]))
*_i64(a,uint32(e)+27)=bo
if l2==I{goto x
}
U= *_i64(a,uint32(l3))
if U<0{goto y
}
*_i32(a,uint32(b)+104)=4
*_i64(a,uint32(b)+96)=U
aL= *_i32(a,uint32(h)+8)
aM=Fn12025(m,aL,e,b+112,1,b+96)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=int32(*_u8(a,uint32(e)+4))
if aO&64!=0{goto h
}
aP= *_i32(a,uint32(e))
J=aP-1
*_i32(a,uint32(e))=J
if J!=0{goto h
}
Fn11415(m,e)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
h:l= -1
if aM==l{goto z
}
v=int32(*_u8(a,uint32(b)+120))
K=2
if uint32(v-K)<uint32(K){goto o
}
if v==0{c=l
goto b
}
aV= *_i32(a,uint32(h))
aW= *_i32(a,uint32(aV)+12)
aX= *_i32(a,uint32(aW)+4)
w=b+112
L=int32(*_u8(a,uint32(w)+8))
if L==10{goto A
}
O=w
P=L
B:switch P&255-2{case 0:goto C
case 1:goto D
case 2:goto E
case 3:goto F
case 4:goto G
case 5:goto H
case 6:goto I
case 7:goto J
case 8,9,13,15:goto K
case 10:goto L
case 11:goto M
case 12:goto N
case 14:goto O
case 16:goto P
case 17:goto Q
default:Q=8793884
}
R:f=Q
c: *_i32(a,uint32(b)+68)=f
*_i32(a,uint32(b)+64)=aX+20
Fn11193(m,l0,0,2,1,77,8755684,b- -64)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn13803(m,b+112)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
c=l
goto b
l:n=base.I64_extend_i32_u(l2&4)
switch l2&-5-1{case 0:goto S
case 1:goto T
default:o=n
case 7:goto U
}
e: *_i32(a,uint32(b)+104)=4
*_i64(a,uint32(b)+96)=o
j=Fn11437(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(j)+16)=11
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
as=0
*_u8(a,uint32(j)+31)=uint8(as)
bm= *(*int64)(unsafe.Add(a,_consts[76]))
*_i64(a,uint32(j)+20)=bm
at= *(*int32)(unsafe.Add(a,_consts[77]))
*_i32(a,uint32(j)+27)=at
au= *_i32(a,uint32(h)+8)
av=Fn12025(m,au,j,b+112,1,b+96)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=int32(*_u8(a,uint32(j)+4))
if ax&64!=0{goto i
}
ay= *_i32(a,uint32(j))
H=ay-1
*_i32(a,uint32(j))=H
if H!=0{goto i
}
Fn11415(m,j)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
i:s= -1
if av==s{goto V
}
t=int32(*_u8(a,uint32(b)+120))
if t==0{c=s
goto b
}
if t&254==2{goto W
}
Fn13803(m,b+112)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
c= -2
goto b
n:i=Fn11437(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(i)+16)=10
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
p=0
*_u8(a,uint32(i)+30)=uint8(p)
bl= *(*int64)(unsafe.Add(a,_consts[78]))
*_i64(a,uint32(i)+20)=bl
X=int32(*(*uint16)(unsafe.Add(a,_consts[79])))
*_u16(a,uint32(i)+28)=uint16(X)
Y= *_i32(a,uint32(h)+8)
Z=Fn12025(m,Y,i,b+112,p,p)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=int32(*_u8(a,uint32(i)+4))
if ab&64!=0{goto j
}
ac= *_i32(a,uint32(i))
A=ac-1
*_i32(a,uint32(i))=A
if A!=0{goto j
}
Fn11415(m,i)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
j:k= -1
if Z==k{goto X
}
q=int32(*_u8(a,uint32(b)+120))
B=2
if uint32(q-B)<uint32(B){goto r
}
if q==0{c=k
goto b
}
ai= *_i32(a,uint32(h))
aj= *_i32(a,uint32(ai)+12)
ak= *_i32(a,uint32(aj)+4)
r=b+112
C=int32(*_u8(a,uint32(r)+8))
if C==10{goto Y
}
E=r
F=C
Z:switch F&255-2{case 0:goto aa
case 1:goto ab
case 2:goto ac
case 3:goto ad
case 4:goto ae
case 5:goto af
case 6:goto ag
case 7:goto ah
case 8,9,13,15:goto ai
case 10:goto aj
case 11:goto ak
case 12:goto al
case 14:goto am
case 16:goto an
case 17:goto ao
default:G=8793884
}
ap:d=G
d: *_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=ak+20
Fn11193(m,l0,0,2,1,77,8755632,b+16)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn13803(m,b+112)
a=m.M
aq=m.ExcPending
if aq==0{c=k
goto b
}
a:return 0
X:ae= *_i32(a,uint32(h))
af= *_i32(a,uint32(ae)+12)
ag= *_i32(a,uint32(af)+4)
*_i32(a,uint32(b))=ag+20
Fn11193(m,l0,0,2,1,39,9284954,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c=k
goto b
an:G=8787396
goto ap
ab:d=8879606
goto d
aa:d=8905609
goto d
ai:base.Wasm_trap_unreachable()
for{}
ao:d=8524527
goto d
am:d=9023364
goto d
al:d=9017202
goto d
af:d=8423666
goto d
ak:d=8952703
goto d
aj:d=8952984
goto d
ah:d=8987399
goto d
ae:d=8850815
goto d
ad:d=8524692
goto d
ac:d=8482294
goto d
ag:am= *_i32(a,uint32(E))
an= *_i32(a,uint32(am)+16)
ao= *_i32(a,uint32(an)+4)
d=ao+20
goto d
Y:D= *_i32(a,uint32(r))
al=int32(*_u8(a,uint32(D)+16))
E=D+8
F=al
goto Z
U:o=n|3
goto e
T:o=n|2
goto e
S:o=n|1
goto e
V:if l2==0{goto aq
}
aA= *_i32(a,uint32(h))
aB= *_i32(a,uint32(aA)+12)
aC= *_i32(a,uint32(aB)+4)
*_i32(a,uint32(b)+32)=aC+20
Fn11193(m,l0,0,2,1,39,9602411,b+32)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c=s
goto b
aq:c=0
goto b
W:c=base.B2i32(t==2)
goto b
x: *_i32(a,uint32(b)+120)=262
*_i32(a,uint32(b)+112)=e
aG= *_i32(a,uint32(h)+8)
u=0
aH=Fn11607(m,b+112,aG,2,u,u,u)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn13803(m,b+112)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
c=aH-1
goto b
y: *_i32(a,uint32(e))=0
Fn11415(m,e)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c= -1
goto b
z:aR= *_i32(a,uint32(h))
aS= *_i32(a,uint32(aR)+12)
aT= *_i32(a,uint32(aS)+4)
*_i32(a,uint32(b)+48)=aT+20
Fn11193(m,l0,0,2,1,39,9602484,b+48)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
c=l
goto b
P:Q=8787396
goto R
D:f=8879606
goto c
C:f=8905609
goto c
K:base.Wasm_trap_unreachable()
for{}
Q:f=8524527
goto c
O:f=9023364
goto c
N:f=9017202
goto c
H:f=8423666
goto c
M:f=8952703
goto c
L:f=8952984
goto c
J:f=8987399
goto c
G:f=8850815
goto c
F:f=8524692
goto c
E:f=8482294
goto c
I:aZ= *_i32(a,uint32(O))
a0= *_i32(a,uint32(aZ)+16)
a1= *_i32(a,uint32(a0)+4)
f=a1+20
goto c
A:N= *_i32(a,uint32(w))
aY=int32(*_u8(a,uint32(N)+16))
O=N+8
P=aY
goto B
u:bp= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+128)=bp
bq= *_i64(a,uint32(l3)+8)
z=bq
goto f
w:bd= *_i32(a,uint32(h))
be= *_i32(a,uint32(bd)+12)
bf= *_i32(a,uint32(be)+4)
*_i32(a,uint32(b)+80)=bf+20
Fn11193(m,l0,0,2,1,39,9602302,b+80)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
c=y
goto b
s:S= -1
goto t
p:T= -1
goto q
}
func Fn13467(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var S,aO,b,e,y,T,U,aP,n,f,o,aQ,V,aR,W,aS int32
var aT,X,aU,aV,Y,aW,Z,z,p,aX,q,aa,A,aY,aZ,B int32
var C,ab,ac,a0,ad,a1,ae,a2,a3,r,d,af,ag,s,t,u int32
var ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,D,E,F,G,as int32
var at,au,H,av,a4,g,h,a5,aw,a6,a7,I,J,ax,ay,az int32
var i,a8,aA,v,w,aB,aC,aD,j,k,l,x,a9,K,ba,bb int32
var L,N,aE,aF,aG,aH,aI,aJ,aK,aL,O,P,bc,bd,Q,R int32
var aM,aN,c int32
_,_,_,_=aY,a6,ba,bc
S=0
aO=m.G0
b=aO-192
m.G0=b
e=Fn37997(m,l1)
a=m.M
y=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
if l0!=0{goto m
}
n:if y&1!=0{goto o
}
U=y
p:aP=U|1
*(*uint8)(unsafe.Add(a,_consts[80]))=uint8(aP)
n= *(*int32)(unsafe.Add(a,_consts[81]))
f= *(*int32)(unsafe.Add(a,_consts[82]))
o=int32(*_u8(a,uint32(f)))
if o!=0{goto c
}
if n!=1{goto c
}
aQ=Fn37990(m,l1,9595067)
a=m.M
if aQ!=0{goto c
}
V=11
if l0==0{c=V
goto a
}
*_i32(a,uint32(l0)+8)=6646889
*_i64(a,uint32(l0))=7358994418594246245
c=V
a:m.G0=b+192
return c
e:if n!=1{goto f
}
a5=Fn37990(m,l1,9594500)
a=m.M
if a5!=0{goto f
}
aw=14
if l0==0{c=aw
goto a
}
*_i32(a,uint32(b))=o
a6=Fn37958(m,b- -64,120,9173646,b)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
I=l0
J=b- -64
q:ax=int32(*_u8(a,uint32(J)))
*_u8(a,uint32(I))=uint8(ax)
ay=1
if ax!=0{I=I+ay
J=J+ay
goto q
}
c=aw
goto a
o:a0=Fn37990(m,l1,9598433)
a=m.M
if a0==0{goto r
}
a1=Fn37990(m,l1,9594599)
a=m.M
if a1==0{goto s
}
if uint32(e)<2{r=l1
d=e
goto g
}
a3=int32(*_u8(a,uint32(l1)))
if a3!=34{r=l1
d=e
goto g
}
r=l1+1
d=e-2
g:if l0==0{c=d
goto a
}
if d==0{goto h
}
af=d&3
ag=0
if 4<=uint32(d){goto t
}
E=ag
u:F=r+E
G=l0+E
as=af
v:at=int32(*_u8(a,uint32(F)))
if at==39{goto w
}
au=at
x: *_u8(a,uint32(G))=uint8(au)
H=1
av=as-H
if av!=0{F=F+H
G=G+H
as=av
goto v
}
h:a4=0
*_u8(a,uint32(l0+d))=uint8(a4)
c=d
goto a
m:T=2
if uint32(y&255)<uint32(T){U=T
goto p
}
goto n
c:aR=Fn37990(m,l1,9598433)
a=m.M
if aR==0{goto y
}
aT=Fn37990(m,l1,9594599)
a=m.M
if aT==0{goto z
}
aV=Fn37990(m,l1,9581275)
a=m.M
if aV==0{goto A
}
if uint32(e)<2{goto B
}
Z=int32(*_u8(a,uint32(l1)))
if Z!=34{goto C
}
z=e-2
p=l1+1
D:if z==0{goto E
}
aX=int32(*_u8(a,uint32(p)))
q=z
aa=aX
A=p
F:if aa&255!=39{g=q
h=A
goto e
}
if l0!=0{goto G
}
H:c=q+6
goto a
y:W=9
if l0==0{c=W
goto a
}
aS=34
*_u16(a,uint32(l0)+8)=uint16(aS)
*_i64(a,uint32(l0))=6638904459217563508
c=W
goto a
z:X=9
if l0==0{c=X
goto a
}
aU=34
*_u16(a,uint32(l0)+8)=uint16(aU)
*_i64(a,uint32(l0))=2747794381169454964
c=X
goto a
A:Y=17
if l0==0{c=Y
goto a
}
aW=107
*_u16(a,uint32(l0)+16)=uint16(aW)
*_i64(a,uint32(l0)+8)=8241988778973228917
*_i64(a,uint32(l0))=8155286016420573028
c=Y
goto a
B:z=e
p=l1
goto D
C:q=e
aa=Z
A=l1
goto F
E:g=0
h=p
goto e
G: *_i32(a,uint32(b)+52)=A+1
*_i32(a,uint32(b)+48)=q-2
aY=Fn37958(m,b- -64,120,9584270,b+48)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
B=l0
C=b- -64
I:ab=int32(*_u8(a,uint32(C)))
*_u8(a,uint32(B))=uint8(ab)
ac=1
if ab!=0{B=B+ac
C=C+ac
goto I
}
goto H
b:return 0
r:ad=3
if l0==0{c=ad
goto a
}
*_i32(a,uint32(l0))=2251810
c=ad
goto a
s:ae=9
if l0==0{c=ae
goto a
}
a2=34
*_u16(a,uint32(l0)+8)=uint16(a2)
*_i64(a,uint32(l0))=2747794381169454964
c=ae
goto a
t:s=ag
J:t=l0+s
u=r+s
ah=int32(*_u8(a,uint32(u)))
if ah==39{goto K
}
ai=ah
L: *_u8(a,uint32(t))=uint8(ai)
aj=1
ak=int32(*_u8(a,uint32(u+aj)))
if ak==39{goto M
}
al=ak
N: *_u8(a,uint32(t+aj))=uint8(al)
am=2
an=int32(*_u8(a,uint32(u+am)))
if an==39{goto O
}
ao=an
P: *_u8(a,uint32(t+am))=uint8(ao)
ap=3
aq=int32(*_u8(a,uint32(u+ap)))
if aq==39{goto Q
}
ar=aq
R: *_u8(a,uint32(t+ap))=uint8(ar)
D=s+4
if d&-4!=D{s=D
goto J
}
if af==0{goto h
}
E=D
goto u
K:ai=34
goto L
M:al=34
goto N
O:ao=34
goto P
Q:ar=34
goto R
w:au=34
goto x
f:az=Fn37982(m,f,10,n)
a=m.M
if az!=0{goto S
}
i=n
T:if i==0{aG=g
aH=f
aI=h
aJ=S
goto i
}
a8=Fn37990(m,l1,9594876)
a=m.M
if a8==0{goto U
}
switch o-34{case 0,5:v=h
w=g
goto d
default:j=i
k=g
l=f
x=h
}
j:a9=int32(*_u8(a,uint32(j+l-1)))
switch a9-34{case 0,5:goto V
default:K=j
}
W:if uint32(K)<34{goto X
}
if l0!=0{goto Y
}
Z:c=k+36
goto a
k:if l0!=0{goto aa
}
l:c=O+P+3
goto a
i:aK=aI
aL=aH
O=aG
P=aJ
goto k
S:i=az-f
goto T
d:aB=1
aC=f+aB
aD=i-aB
if aD==0{aK=v
aL=aC
O=w
P=S
goto k
}
j=aD
k=w
l=aC
x=v
goto j
ab:v=8849362
w=aA
goto d
U:aA=20
switch o-34{case 0:v=8849383
w=aA
goto d
default:j=i
k=g
l=f
x=h
goto j
case 5:goto ab
}
V:K=j-1
goto W
X:aG=k
aH=l
aI=x
aJ=K
goto i
Y: *_i32(a,uint32(b)+44)=l
*_i32(a,uint32(b)+40)=30
*_i32(a,uint32(b)+36)=x
*_i32(a,uint32(b)+32)=k
ba=Fn37958(m,b- -64,120,9597458,b+32)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
L=l0
N=b- -64
ac:aE=int32(*_u8(a,uint32(N)))
*_u8(a,uint32(L))=uint8(aE)
aF=1
if aE!=0{L=L+aF
N=N+aF
goto ac
}
goto Z
aa: *_i32(a,uint32(b)+28)=aL
*_i32(a,uint32(b)+24)=P
*_i32(a,uint32(b)+20)=aK
*_i32(a,uint32(b)+16)=O
bc=Fn37958(m,b- -64,120,9584182,b+16)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
Q=l0
R=b- -64
ad:aM=int32(*_u8(a,uint32(R)))
*_u8(a,uint32(Q))=uint8(aM)
aN=1
if aM!=0{Q=Q+aN
R=R+aN
goto ad
}
goto l
goto l
}
func Fn13919(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ay,b,Q,az,x,aA,d,aB,aC,aD,l,R,aE,aF,e,aG int32
var aH,aI,aJ,aK,aL,S,T,U,aM,y,aN,z,aO,aP,V,A int32
var aQ,B,C,aR,f,aS,aT,aU,aV,W,aW,aX,g,aY,aZ,a0 int32
var a1,a2,a3,X,Y,Z,a4,D,a5,E,a6,a7,aa,F,a8,G int32
var H,a9,h,ba,bb,bc,bd,ab,be,n,bf,c,bg,bh,bi,bj int32
var bk,bl,bm,ac,bn,I,bo,J,bp,bq,ad,K,br,L,N,i int32
var bs,bt,bu,bv,ae,bw,bx,j,by,bz,bA,bB,bC,bD,bE,af int32
var bF,bG,O,o,ag,bH,P,bI,k,bJ,bK,bL,p,ah,bM,bN int32
var q,bO,bP,bQ,bR,ai,bS,bT,bU int32
var aj,r,ak,al,s,am,an,ao,t,ap,aq,u,ar,as,at,v int64
var au,av,w,aw,ax int64
_,_,_,_,_,_,_,_,_,_=aC,aI,aU,a0,bc,bi,bu,bA,bK,bQ
ay=m.G0
b=ay-32
m.G0=b
Q= *_i32(a,uint32(l0))
if Q==0{goto l
}
az= *_i32(a,uint32(Q)+16)
x=az+4
aA= *_i32(a,uint32(l0)+4)
if uint32(x)<uint32(aA){l=x
goto c
}
d=x
m:if l3!=0{goto n
}
aC=Fn13743(m,l0,d,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
l=d
c:R= *_i32(a,uint32(l0))
aE= *_i32(a,uint32(R)+16)
*_i32(a,uint32(R+aE)+20)=1347703880
aF= *_i32(a,uint32(l0))
*_i32(a,uint32(aF)+16)=l
e=l+1
aG= *_i32(a,uint32(l0)+4)
if uint32(e)<uint32(aG){goto d
}
if l3!=0{goto o
}
aI=Fn13743(m,l0,e,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
d:aK= *_i32(a,uint32(l0))
aL=47
*_u8(a,uint32(aK+e+19))=uint8(aL)
S= *_i32(a,uint32(l0))
*_i32(a,uint32(S)+16)=e
T=base.I32_div_s(l1,int32(100))
aj=base.I64_extend_i32_s(T)
U=b+31
if l1<= -100{goto p
}
aP=0
*_u8(a,uint32(b)+31)=uint8(aP)
V=U
s=aj
q:A=V-1
am=10
an=base.I64_div_u_s(s,am)
aQ=base.I32_wrap_i64(s-an*am)|48
*_u8(a,uint32(A))=uint8(aQ)
if 9<uint64(s){V=A
s=an
goto q
}
B=A
r:C=U-B
aR= *_i32(a,uint32(S)+16)
f=C+aR
aS= *_i32(a,uint32(l0)+4)
if uint32(f)<uint32(aS){goto e
}
if l3!=0{goto s
}
aU=Fn13743(m,l0,f,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
e:if C!=0{goto t
}
u:aX= *_i32(a,uint32(l0))
*_i32(a,uint32(aX)+16)=f
g=f+1
aY= *_i32(a,uint32(l0)+4)
if uint32(g)<uint32(aY){goto f
}
if l3!=0{goto v
}
a0=Fn13743(m,l0,g,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
f:a2= *_i32(a,uint32(l0))
a3=46
*_u8(a,uint32(a2+g+19))=uint8(a3)
X= *_i32(a,uint32(l0))
*_i32(a,uint32(X)+16)=g
Y=l1-T*100
ao=base.I64_extend_i32_s(Y)
Z=b+31
if Y<0{goto w
}
a7=0
*_u8(a,uint32(b)+31)=uint8(a7)
aa=Z
u=ao
x:F=aa-1
ar=10
as=base.I64_div_u_s(u,ar)
a8=base.I32_wrap_i64(u-as*ar)|48
*_u8(a,uint32(F))=uint8(a8)
if 9<uint64(u){aa=F
u=as
goto x
}
G=F
y:H=Z-G
a9= *_i32(a,uint32(X)+16)
h=H+a9
ba= *_i32(a,uint32(l0)+4)
if uint32(h)<uint32(ba){goto g
}
if l3!=0{goto z
}
bc=Fn13743(m,l0,h,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
g:if H!=0{goto A
}
B:if l2!=0{goto C
}
n=200
D:bf= *_i32(a,uint32(l0))
*_i32(a,uint32(bf)+16)=h
c=h+1
bg= *_i32(a,uint32(l0)+4)
if uint32(c)<uint32(bg){goto h
}
if l3!=0{goto E
}
bi=Fn13743(m,l0,c,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
h:bk= *_i32(a,uint32(l0))
bl=32
*_u8(a,uint32(bk+c+19))=uint8(bl)
bm= *_i32(a,uint32(l0))
*_i32(a,uint32(bm)+16)=c
ac=b+31
at=base.I64_extend_i32_s(n)
if n<0{goto F
}
bq=0
*_u8(a,uint32(b)+31)=uint8(bq)
ad=ac
w=at
G:K=ad-1
aw=10
ax=base.I64_div_u_s(w,aw)
br=base.I32_wrap_i64(w-ax*aw)|48
*_u8(a,uint32(K))=uint8(br)
if 9<uint64(w){ad=K
w=ax
goto G
}
L=K
H:N=ac-L
i=N+c
bs= *_i32(a,uint32(l0)+4)
if uint32(i)<uint32(bs){goto i
}
if l3!=0{goto I
}
bu=Fn13743(m,l0,i,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
i:if N!=0{goto J
}
K:bx= *_i32(a,uint32(l0))
*_i32(a,uint32(bx)+16)=i
j=i+1
by= *_i32(a,uint32(l0)+4)
if uint32(j)<uint32(by){goto j
}
if l3!=0{goto L
}
bA=Fn13743(m,l0,j,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
j:bC= *_i32(a,uint32(l0))
bD=32
*_u8(a,uint32(bC+j+19))=uint8(bD)
bE= *_i32(a,uint32(l0))
*_i32(a,uint32(bE)+16)=j
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=n
af=Fn37970(m,b,23776160,48,8,10022)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if af!=0{goto M
}
O=8986021
N:o=Fn37997(m,O)
a=m.M
ag= *_i32(a,uint32(l0))
if ag!=0{goto O
}
k=o
P:if l3!=0{goto Q
}
bK=Fn13743(m,l0,k,0)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
p=k
k:if o!=0{goto R
}
S:bN= *_i32(a,uint32(l0))
*_i32(a,uint32(bN)+16)=p
q=p+2
bO= *_i32(a,uint32(l0)+4)
if uint32(q)<uint32(bO){goto b
}
if l3!=0{goto T
}
bQ=Fn13743(m,l0,q,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
b:ai= *_i32(a,uint32(l0))
bS= *_i32(a,uint32(ai)+16)
bT=2573
*_u16(a,uint32(ai+bS)+20)=uint16(bT)
bU= *_i32(a,uint32(l0))
*_i32(a,uint32(bU)+16)=q
m.G0=b+32
return
l:d=4
goto m
n:Fn13744(m,l0,d)
a=m.M
aB=m.ExcPending
if aB==0{l=d
goto c
}
a:return
o:Fn13744(m,l0,e)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto d
p:aM=0
*_u8(a,uint32(b)+31)=uint8(aM)
y=b+30
r=0-aj
U:ak=10
al=base.I64_div_u_s(r,ak)
aN=base.I32_wrap_i64(r-al*ak)|48
*_u8(a,uint32(y))=uint8(aN)
z=y-1
if 9<uint64(r){y=z
r=al
goto U
}
aO=45
*_u8(a,uint32(z))=uint8(aO)
B=z
goto r
s:Fn13744(m,l0,f)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto e
t:W= *_i32(a,uint32(l0))
aW= *_i32(a,uint32(W)+16)
base.MemoryCopy(m,W+aW+20,B,C)
goto u
v:Fn13744(m,l0,g)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto f
w:a4=0
*_u8(a,uint32(b)+31)=uint8(a4)
D=b+30
t=0-ao
V:ap=10
aq=base.I64_div_u_s(t,ap)
a5=base.I32_wrap_i64(t-aq*ap)|48
*_u8(a,uint32(D))=uint8(a5)
E=D-1
if 9<uint64(t){D=E
t=aq
goto V
}
a6=45
*_u8(a,uint32(E))=uint8(a6)
G=E
goto y
z:Fn13744(m,l0,h)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto g
A:ab= *_i32(a,uint32(l0))
be= *_i32(a,uint32(ab)+16)
base.MemoryCopy(m,ab+be+20,G,H)
goto B
C:n=l2
goto D
E:Fn13744(m,l0,c)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto h
F:bn=0
*_u8(a,uint32(b)+31)=uint8(bn)
I=b+30
v=0-at
W:au=10
av=base.I64_div_u_s(v,au)
bo=base.I32_wrap_i64(v-av*au)|48
*_u8(a,uint32(I))=uint8(bo)
J=I-1
if 9<uint64(v){I=J
v=av
goto W
}
bp=45
*_u8(a,uint32(J))=uint8(bp)
L=J
goto H
I:Fn13744(m,l0,i)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto i
J:ae= *_i32(a,uint32(l0))
bw= *_i32(a,uint32(ae)+16)
base.MemoryCopy(m,ae+bw+20,L,N)
goto K
L:Fn13744(m,l0,j)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto j
M:bG= *_i32(a,uint32(af)+4)
O=bG
goto N
O:bH= *_i32(a,uint32(ag)+16)
P=bH+o
bI= *_i32(a,uint32(l0)+4)
if uint32(P)<uint32(bI){p=P
goto k
}
k=P
goto P
Q:Fn13744(m,l0,k)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
p=k
goto k
R:ah= *_i32(a,uint32(l0))
bM= *_i32(a,uint32(ah)+16)
base.MemoryCopy(m,ah+bM+20,O,o)
goto S
T:Fn13744(m,l0,q)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto b
goto b
}
func Fn16812(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var an,ao,ap,b,g,z,aq,ar,A,as,at,au,av,aw,ax,ay int32
var az,aA,aB,k,aC,aD,aE,aF,B,aG,C,D,E,aH,aI,l int32
var aJ,aK,aL,aM,n,aN,F,G,H,d,aO,aP,aQ,I,aR,aS int32
var J,aT,aU,K,aV,L,aW,aX,aY,N,aZ,i,a0,O,a1,a2 int32
var a3,a4,P,a5,a6,a7,a8,a9,Q,ba,bb,bc,bd,R,be,S int32
var bf,bg,T,bh,bi,U,bj,V,bk,o,bl,f,bm,W,X,bn int32
var bo,bp,p,bq,Y,Z,br,bs,q,bt,aa,r,s,ab,ac,e int32
var t,bu,ad,h,j,ae,af,bv,ag,bw,ah,bx,by,u,v,w int32
var ai,bz,bA,aj,ak,al,bB,bC,x,bD,bE,bF,bG,bH,bI,bJ int32
var bK,bL,y,bM,bN,bO,am,bP,c int32
an=m.G0
ao=m.G4
if an-ao<65536{goto n
}
ap=m.G0
b=ap-816
m.G0=b
g=0
*_i32(a,uint32(b)+540)=g
*_i32(a,uint32(b)+536)=g
*_i32(a,uint32(b)+532)=g
z= *_i32(a,uint32(l0)+32)
aq= *_i32(a,uint32(l0)+2284)
if aq==g{goto e
}
ar= *_i32(a,uint32(l0)+2396)
if ar!=0{goto e
}
A=2
as= *_i32(a,uint32(l0)+2232)
if as!=1{c=A
goto b
}
at= *_i32(a,uint32(l0)+2236)
if at!=1{c=A
goto b
}
au=Fn18870(m,l1,42,2)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto f
}
aw=Fn18859(m,l1,2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==0{goto f
}
ay=Fn18860(m,l1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{c=1
goto b
}
f:Fn17928(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn17929(m,9121362,1014,9142897)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
k=0
Fn16899(m,l0,80,786691,k,k)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
c=k
b:m.G0=b+816
return c
n:base.Wasm_trap_unreachable()
for{}
e:aD= *_i32(a,uint32(l0)+1856)
if aD==1{goto o
}
D=g
p:E= *_i32(a,uint32(l0)+1984)
if E==0{goto g
}
aH=m.T0[E].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,z,D,b+540,b+536,b+532)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
l= *_i32(a,uint32(b)+532)
if aH!=0{goto q
}
r:Fn16556(m,l)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn17928(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn17929(m,9121362,1031,9142897)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
n=0
Fn16899(m,l0,80,219,n,n)
a=m.M
aN=m.ExcPending
if aN==0{c=n
goto b
}
a:return 0
o:aE= *_i32(a,uint32(l0)+4)
aF=Fn16340(m,l0)
a=m.M
B=aF&255
if uint32(B)<=14{goto s
}
C=0
t:D=C
goto p
s:aG= *_i32(a,uint32(aE+B<<2)+840)
C=aG
goto t
c:a8= *_i32(a,uint32(l0)+1900)
Fn16556(m,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Q= *_i32(a,uint32(b)+532)
*_i32(a,uint32(l0)+1900)=Q
if Q!=0{goto u
}
v:U=2
bj= *_i32(a,uint32(l0)+168)
if bj!=U{goto h
}
V= *_i32(a,uint32(l0)+1896)
bk= *_i32(a,uint32(V)+756)
if bk!=0{f=V
goto i
}
o= *_i32(a,uint32(b)+532)
if o==0{goto h
}
bl= *_i32(a,uint32(o)+756)
if bl!=0{f=o
goto i
}
h: *_i32(a,uint32(l0)+uint32(_consts[83]))=0
c=U
goto b
g:F= *_i32(a,uint32(l0)+1972)
if F==0{goto c
}
G=b+544
H=0
base.MemoryFill(m,G,H,int32(257))
d=m.T0[F].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,z,H,G,256,b+16,512)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if 513<=uint32(d){goto w
}
if d==0{goto c
}
aS=275
*_u16(a,uint32(b)+14)=uint16(aS)
J=Fn37997(m,b+544)
a=m.M
*_i32(a,uint32(b)+536)=J
if 257<=uint32(J){goto x
}
*_i32(a,uint32(b)+540)=b+544
L=Fn16405(m,l0,b+14)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if L==0{goto y
}
i=Fn16555(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(b)+532)=i
if i==0{goto j
}
if uint32(d)<=512{goto z
}
O=0
A:if O==0{goto j
}
a1= *_i32(a,uint32(b)+532)
*_i32(a,uint32(a1)+716)=L
a2= *_i32(a,uint32(b)+532)
*_i32(a,uint32(a2))=772
Fn18832(m,b+16,d)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto c
q:if l==0{goto g
}
aJ= *_i32(a,uint32(l))
if aJ==772{goto c
}
goto r
w:Fn17928(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn17929(m,9121362,1046,9142897)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
I=0
Fn16899(m,l0,40,786691,I,I)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
c=0
goto b
x:Fn17928(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn17929(m,9121362,1054,9142897)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
K=0
Fn16899(m,l0,80,786691,K,K)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
c=0
goto b
y:Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17929(m,9121362,1066,9142897)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
N=0
Fn16899(m,l0,80,786691,N,N)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
c=0
goto b
j:Fn17928(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn17929(m,9121362,1075,9142897)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
P=0
Fn16899(m,l0,80,786691,P,P)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn18832(m,b+16,d)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
c=0
goto b
z:if d!=0{goto B
}
C: *_i32(a,uint32(i)+4)=d
O=1
goto A
B:base.MemoryCopy(m,i+72,b+16,d)
goto C
u:ba= *_i32(a,uint32(l0)+1904)
Fn18829(m,ba,9121362,1087)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(b)+540)
bd= *_i32(a,uint32(b)+536)
R=Fn18843(m,bc,bd,9121362,1088)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(l0)+1904)=R
if R!=0{bi= *_i32(a,uint32(b)+536)
*_i32(a,uint32(l0)+1908)=bi
goto v
}
S=0
*_i32(a,uint32(l0)+1908)=S
Fn17928(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn17929(m,9121362,1091,9142897)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
T=0
Fn16899(m,l0,80,786691,T,T)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
c=S
goto b
i:bm= *_i32(a,uint32(f)+756)
*_i32(a,uint32(l0)+uint32(_consts[83]))=bm
W= *_i32(a,uint32(f)+736)
if W==0{goto k
}
X= *_i32(a,uint32(l0)+2092)
if X!=0{goto D
}
E:Fn17928(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn17929(m,9121362,1111,9142897)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
p=0
Fn16899(m,l0,80,231,p,p)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
c=p
goto b
k:Y= *_i32(a,uint32(f)+760)
Z= *_i32(a,uint32(l0)+2208)
if Z==0{goto F
}
if Y==0{goto d
}
aa=0
r= *_i32(a,uint32(l0)+2212)
if r<aa{goto G
}
if r==0{goto l
}
s=Z
ab=r
H:ac=ab-1
e=int32(*_u8(a,uint32(s)))
if uint32(ac)<uint32(e){goto l
}
t=s+1
bu= *_i32(a,uint32(f)+764)
if e==bu{goto I
}
J:al=ac-e
if al!=0{s=e+t
ab=al
goto H
}
l:Fn17928(m)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
Fn17929(m,9121362,1142,9142897)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
x=0
Fn16899(m,l0,80,222,x,x)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
c=x
goto b
D:bn=Fn37990(m,X,W)
a=m.M
if bn==0{goto k
}
goto E
G:Fn17928(m)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
Fn17929(m,9121362,1130,9142897)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
am=0
Fn16899(m,l0,80,786691,am,am)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
c=aa
goto b
d:bE=Fn18870(m,l1,42,2)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE==0{goto m
}
bG=Fn18859(m,l1,2)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{goto m
}
bI=Fn18860(m,l1)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI!=0{goto K
}
m:Fn17928(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn17929(m,9121362,1150,9142897)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
y=0
Fn16899(m,l0,80,786691,y,y)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
c=y
goto b
F:if Y==0{goto d
}
Fn17928(m)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn17929(m,9121362,1117,9142897)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
q=0
Fn16899(m,l0,80,222,q,q)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
c=q
goto b
I:ad= *_i32(a,uint32(f)+760)
h=0
if e==h{goto L
}
if e!=1{goto M
}
w=h
ai=h
N:bz=int32(*_u8(a,uint32(t+w)))
bA=int32(*_u8(a,uint32(ad+w)))
aj=ai|(bz^bA)
O:ak=aj
P:if ak==0{goto d
}
goto J
L:ak=0
goto P
M:j=h
ae=h
Q:af=t+j
bv=int32(*_u8(a,uint32(af)))
ag=ad+j
bw=int32(*_u8(a,uint32(ag)))
ah=1
bx=int32(*_u8(a,uint32(af+ah)))
by=int32(*_u8(a,uint32(ag+ah)))
u=ae|(bv^bw)|(bx^by)
v=j+2
if e&-2!=v{j=v
ae=u
goto Q
}
if e&1==0{aj=u
goto O
}
w=v
ai=u
goto N
K: *_i64(a,uint32(l0)+2232)=4294967297
c=1
goto b
}
func Fn16980(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ap,aq,ar,b,J,as,at,K,L,au,o,av,aw,ax,N,ay int32
var az,aA,aB,p,aC,aD,aE,aF,aG,O,P,q,aH,aI,r,aJ int32
var Q,R,s,t,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,u int32
var aV,aW,S,T,aX,aY,U,V,h,d,aZ,a0,a1,a2,a3,W int32
var a4,a5,a6,e,a7,a8,a9,X,ba,v,w,bb,bc,bd,be,bf int32
var bg,bh,bi,bj,i,bk,bl,bm,Y,bn,bo,j,bp,bq,br,bs int32
var bt,k,bu,bv,bw,bx,Z,aa,by,ab,x,ac,ad,ae,y,bz int32
var bA,bB,bC,z,af,ag,f,bD,bE,bF,bG,bH,bI,ah,bJ,bK int32
var bL,bM,bN,A,ai,aj,ak,B,bO,bP,bQ,bR,C,al,g,bS int32
var bT,bU,l,bV,bW,bX,bY,bZ,b0,b1,b2,b3,am,b4,b5,D int32
var b6,E,b7,b8,an,b9,n,ca,F,cb,cc,G,cd,c int32
var ce,H,cf,I,ao,cg int64
_,_=bX,b2
ap=m.G0
aq=m.G4
if ap-aq<65536{goto q
}
ar=m.G0
b=ar-8208
m.G0=b
J= *_i32(a,uint32(l0)+12)
as= *_i32(a,uint32(J)+116)
at=int32(*_u8(a,uint32(as)+40))
if at&8!=0{goto e
}
K= *_i32(a,uint32(J))
if K<772{goto e
}
if K==65536{goto e
}
o=1
H=771
k:av=Fn18870(m,l1,H,2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{goto r
}
s:Fn17928(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn17929(m,9123781,2611,8699857)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
p=0
Fn16899(m,l0,80,786691,p,p)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
c=p
b:m.G0=b+8208
return c
q:base.Wasm_trap_unreachable()
for{}
t:aD= *_i32(a,uint32(l0)+4)
aE=int32(*_u8(a,uint32(aD)+40))
if aE&2!=0{goto l
}
aF= *_i32(a,uint32(l0)+952)
if aF!=0{goto l
}
aG= *_i32(a,uint32(l0)+1896)
*_i32(a,uint32(aG)+584)=0
l:if o!=0{goto u
}
P= *_i32(a,uint32(l0)+1896)
q= *_i32(a,uint32(P)+584)
if uint32(q)<33{goto v
}
w:Fn17928(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17929(m,9123781,2646,8699857)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
r=0
Fn16899(m,l0,80,786691,r,r)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
c=r
goto b
e:L=1
au= *_i32(a,uint32(l0)+1856)
if au==L{o=L
H=771
goto k
}
ce=int64(*_i32(a,uint32(l0)+36))
o=0
H=ce
goto k
a:return 0
r:ax= *_i32(a,uint32(l0)+1856)
if ax==1{goto x
}
N=l0+228
y:ay=Fn18872(m,l1,N,32)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{goto t
}
goto s
x:N=24124128
goto y
f:aK=Fn18873(m,l1,t,s,1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{goto m
}
aM= *_i32(a,uint32(l0)+608)
aN= *_i32(a,uint32(l0)+12)
aO= *_i32(a,uint32(aN)+96)
aP=m.T0[aO].(func(*base.Module,int32,int32,int32)int32)(m,aM,l1,b+8204)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{goto m
}
aR=Fn18870(m,l1,I,1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR!=0{goto z
}
m:Fn17928(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn17929(m,9123781,2664,8699857)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
u=0
Fn16899(m,l0,80,786691,u,u)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
c=u
goto b
v:Q=P+588
R= *_i32(a,uint32(l0)+684)
if R==0{s=q
t=Q
I=0
goto f
}
cf=int64(*_i32(a,uint32(R)))
s=q
t=Q
I=cf
goto f
u:O= *_i32(a,uint32(l0)+1948)
if 32<uint32(O){goto w
}
s=O
t=l0+1916
I=0
goto f
z:aW= *_i32(a,uint32(l0)+1856)
if aW==1{h=2048
goto g
}
S=256
T= *_i32(a,uint32(l0)+12)
aX= *_i32(a,uint32(T)+116)
aY=int32(*_u8(a,uint32(aX)+40))
if aY&8!=0{h=S
goto g
}
U= *_i32(a,uint32(T))
if U<772{h=S
goto g
}
if U==65536{goto A
}
V=512
B:h=V
g:d=0
aZ=Fn16753(m,l0,l1,h,d,d)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{c=d
goto b
}
a1= *_i32(a,uint32(l0)+1856)
if a1==1{goto C
}
br=int32(*_u8(a,uint32(l0)+1952))
if br&1!=0{k=d
goto h
}
bs=Fn16317(m,l0,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{c=d
goto b
}
k=d
h:bu=int32(*_u16(a,uint32(l0)+2408))
if bu!=65037{goto c
}
bv= *_i32(a,uint32(l0)+2416)
if bv!=1{goto D
}
E: *_i64(a,uint32(b))=0
Z=0
*_i32(a,uint32(b)+uint32(_consts[84]))=Z
aa= *_i32(a,uint32(l0)+1856)
if b+8200==Z{goto F
}
by= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+uint32(_consts[84]))=by
ab=1
G:if ab!=1{goto H
}
x=0
ac= *_i32(a,uint32(l1)+4)
if ac==x{goto I
}
y=ac
J:bz=int32(*_u8(a,uint32(l1)+24))
if bz&1!=0{goto K
}
bC= *_i32(a,uint32(l1)+8)
z=y+bC
n:af=z
L:ag= *_i32(a,uint32(b)+uint32(_consts[84]))
f=af-ag
bD=int32(uint32(ag+16777212)>>16)
*_u8(a,uint32(f)+1)=uint8(bD)
bE= *_i32(a,uint32(b)+uint32(_consts[84]))
bF=int32(uint32(bE+65532)>>8)
*_u8(a,uint32(f)+2)=uint8(bF)
bG=int32(*_u8(a,uint32(b)+uint32(_consts[84])))
bH=bG-4
*_u8(a,uint32(f)+3)=uint8(bH)
bI= *_i32(a,uint32(b)+uint32(_consts[84]))
ah=base.B2i32(aa==1)
bJ=Fn16424(m,l0,f,bI,ah)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ!=1{goto M
}
bL= *_i32(a,uint32(b)+uint32(_consts[84]))
bM=Fn16420(m,l0,ah,b,bL)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM!=1{goto N
}
ao= *_i64(a,uint32(b))
*_i64(a,uint32(l0)+252)=ao
if aa!=1{goto O
}
A=0
ai= *_i32(a,uint32(l1)+4)
if ai==A{goto P
}
B=ai
Q:bO=int32(*_u8(a,uint32(l1)+24))
if bO&1!=0{goto R
}
bR= *_i32(a,uint32(l1)+8)
C=B+bR
o:al=C
S:cg= *_i64(a,uint32(b))
*_i64(a,uint32(al-8))=cg
c:g=1
bS= *_i32(a,uint32(l0)+2400)
if bS!=g{c=g
goto b
}
bT= *_i32(a,uint32(l0)+2304)
if bT==0{c=g
goto b
}
bU= *_i32(a,uint32(l0)+1856)
if bU==1{c=g
goto b
}
l=Fn17197(m,24127388)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if l!=0{goto T
}
am=2818
U:Fn17928(m)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn17929(m,9123781,am,8699857)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
D=0
Fn16899(m,l0,80,786691,D,D)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
c=D
goto b
A:V=256
goto B
i:Fn17928(m)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn17929(m,9123781,F,8699857)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
G=0
Fn16899(m,l0,80,786691,G,G)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
c=G
goto b
d:Fn17985(m,e)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
F=n
goto i
C:a2= *_i32(a,uint32(l0)+1896)
Fn16556(m,a2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
W=0
*_i32(a,uint32(l0)+952)=W
*_i32(a,uint32(l0)+1896)=W
a4= *_i32(a,uint32(l0)+2416)
if a4!=1{goto V
}
W:a6= *_i32(a,uint32(l0)+2320)
if a6==0{goto p
}
e=Fn17984(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if e==0{goto X
}
a8= *_i32(a,uint32(l0)+4)
a9=Fn16340(m,l0)
a=m.M
X=a9&255
if uint32(X)<=14{goto Y
}
v=0
Z:if v==0{goto aa
}
w=2730
bb=Fn17991(m,e,v)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb<=0{n=w
goto d
}
bd= *_i32(a,uint32(l0)+2320)
be= *_i32(a,uint32(l0)+2324)
bf=Fn17992(m,e,bd,be)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf<=0{n=w
goto d
}
bh=Fn17994(m,e,b,b+8200)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh<=0{n=w
goto d
}
Fn17985(m,e)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
i=0
bk=Fn16418(m,l0,i,i)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk!=1{goto ab
}
bm= *_i32(a,uint32(b)+uint32(_consts[84]))
Y=0
bn=Fn16965(m,l0,b,bm,Y,Y)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn!=0{k=i
goto h
}
c=i
goto b
p:j=0
bp=Fn16965(m,l0,j,j,j,j)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp!=0{k=d
goto h
}
c=d
goto b
V:a5= *_i32(a,uint32(l0)+2424)
if a5!=1{goto p
}
goto W
X:F=2715
goto i
Y:ba= *_i32(a,uint32(a8+X<<2)+840)
v=ba
goto Z
aa:n=2721
goto d
ab:F=2738
goto i
j:Fn17928(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn17929(m,9123781,E,8699857)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
an=0
Fn16899(m,l0,80,786691,an,an)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
c=k
goto b
D:bw= *_i32(a,uint32(l0)+2284)
if bw==0{goto c
}
bx= *_i32(a,uint32(l0)+2424)
if bx!=1{goto c
}
goto E
F:ab=0
goto G
H:E=2778
goto j
I:ad= *_i32(a,uint32(l1))
if ad==0{z=x
goto n
}
ae= *_i32(a,uint32(ad)+4)
if ae==0{z=x
goto n
}
y=ae
goto J
K:bA= *_i32(a,uint32(l1)+16)
bB= *_i32(a,uint32(l1)+8)
af=y+bA-bB
goto L
M:E=2787
goto j
N:E=2791
goto j
O: *_i64(a,uint32(f)+30)=ao
goto c
P:aj= *_i32(a,uint32(l1))
if aj==0{C=A
goto o
}
ak= *_i32(a,uint32(aj)+4)
if ak==0{C=A
goto o
}
B=ak
goto Q
R:bP= *_i32(a,uint32(l1)+16)
bQ= *_i32(a,uint32(l1)+8)
al=B+bP-bQ
goto S
T:base.MemoryFill(m,b,int32(0),int32(8193))
Fn16419(m,l,l0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX=Fn17207(m,l,b,8192)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *_i32(a,uint32(l0)+2304)
b0=m.T0[bZ].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2=Fn17198(m,l)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b0==1{c=g
goto b
}
am=2828
goto U
}
func Fn17017(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var ao,c,A,ap,aq,B,ar,d,q,as,at,C,au,av,aw,D int32
var ax,ay,az,E,aA,aB,aC,F,aD,h,G,n,H,k,I,J int32
var K,L,N,x,y,O,P,Q,R,S,r,s,o,e,T,U int32
var V,aE,aF,W,aG,aH,aI,X,aJ,f,aK,aL,aM,aN,aO,aP int32
var aQ,aR,aS,aT,Y,aU,t,p,Z,aa,ab,l,g,i,ac,aV int32
var z,aW,aX,aY,ad,aZ,j,a0,a1,a2,a3,a4,ae,a5,a6,a7 int32
var af,a8,ag,a9,ah,ba,bb,ai,bc,aj,bd,ak,be,bf,bg,al int32
var bh,u,v,w,bi,am,bj,an,bk,bl,bm,b int32
_=bl
ao=m.G0
c=ao-32
m.G0=c
*_i32(a,uint32(c)+24)=l4
if l2!= -1{d=l2
goto j
}
A=Fn37997(m,l1)
a=m.M
if uint32(A)<2147483647{d=A
goto j
}
Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9123863,60,8405919)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
B=0
Fn17930(m,13,151,B,B)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
b= -1
b:m.G0=c+32
return b
j:if l4==0{goto m
}
n:q= -1
if d<0{goto o
}
if d==2147483647{goto p
}
switch l3-4096{case 0:goto q
case 1:f=d
goto d
case 2:goto r
default:case 4:goto s
}
Fn17928(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17929(m,9123863,109,8405919)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
X=0
Fn17930(m,13,160,X,X)
a=m.M
aJ=m.ExcPending
if aJ==0{b=q
goto b
}
a:return 0
m: *_i32(a,uint32(c)+24)=10246
goto n
o:Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9123863,68,8405919)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
C=0
Fn17930(m,13,524550,C,C)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b=q
goto b
p:Fn17928(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17929(m,9123863,71,8405919)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
D=0
Fn17930(m,13,151,D,D)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
b=q
goto b
d:if l5<=0{goto k
}
if l5<=f{goto k
}
Fn17928(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn17929(m,9123863,114,8405919)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(c))=l5
Fn17930(m,13,152,9016119,c)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
b= -1
goto b
t:f=int32(uint32(d)>>1)
goto d
q:if d==0{goto u
}
h=l1
G=0
n=d
v:if n<=0{goto w
}
H=int32(*_i8(a,uint32(h)))
k=H&255
if 0<=H{r=k
s=1
goto h
}
if k&224==192{goto x
}
if k&240==224{goto y
}
if k&248!=240{goto z
}
if uint32(n)<4{goto A
}
y= -3
O=int32(*_u8(a,uint32(h)+1))
if O&192!=128{o=y
goto e
}
P=int32(*_i8(a,uint32(h)+2))
if-65<P{o=y
goto e
}
Q=int32(*_i8(a,uint32(h)+3))
if-65<Q{o=y
goto e
}
R=O<<12&258048|k<<18&1835008
if uint32(R-1114112)<4293918720{goto B
}
S=63
r=Q&S|P&S<<6|R
s=4
h: *_i32(a,uint32(c+28))=r
o=s
e:e=o
c:if e<0{goto i
}
T= *_i32(a,uint32(c)+28)
if 1114111<uint32(T){goto i
}
if T&2095104==55296{goto i
}
U=G+1
V=n-e
if V!=0{h=h+e
G=U
n=V
goto v
}
f=U
goto d
s:if d&3!=0{goto C
}
f=int32(uint32(d)>>2)
goto d
r:if d&1==0{goto t
}
Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9123863,80,8405919)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
E=0
Fn17930(m,13,129,E,E)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b=q
goto b
C:Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9123863,88,8405919)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
F=0
Fn17930(m,13,133,F,F)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
b=q
goto b
u:f=0
goto d
D:Fn17928(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn17929(m,9123863,99,8405919)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
W=0
Fn17930(m,13,134,W,W)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
b= -1
goto b
i:goto D
w:e=0
goto c
x:if n==1{goto E
}
I=int32(*_u8(a,uint32(h)+1))
if I&192!=128{goto F
}
J=k<<6&1984
if uint32(J)<128{goto G
}
r=I&63|J
s=2
goto h
E:e= -1
goto c
F:e= -3
goto c
G:e= -4
goto c
y:if uint32(n)<3{goto H
}
K= -3
L=int32(*_u8(a,uint32(h)+1))
if L&192!=128{o=K
goto e
}
N=int32(*_i8(a,uint32(h)+2))
if-65<N{o=K
goto e
}
x=L<<6&4032|k<<12&61440
if uint32(x)<2048{goto I
}
if x&63488!=55296{goto J
}
e= -2
goto c
H:e= -1
goto c
I:e= -4
goto c
J:r=x|N&63
s=3
goto h
z:e= -2
goto c
A:e= -1
goto c
B:e= -4
goto c
k:if l6<=0{goto l
}
if f<=l6{goto l
}
Fn17928(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn17929(m,9123863,120,8405919)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(c)+16)=l6
Fn17930(m,13,151,9016107,c+16)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
b= -1
goto b
l:aQ=Fn17019(m,l1,d,l3,10919,c+24)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ<0{goto K
}
t=4097
p= *_i32(a,uint32(c)+24)
if p&1!=0{l=t
g=18
goto f
}
if p&2!=0{l=t
g=19
goto f
}
if p&16!=0{l=t
g=22
goto f
}
if p&4!=0{l=t
g=20
goto f
}
if p&2048!=0{goto L
}
Z=p&256
if Z!=0{goto M
}
aa=4096
N:if Z!=0{goto O
}
ab=12
P:l=aa
g=ab
f:if l0==0{b=g
goto b
}
i= *_i32(a,uint32(l0))
if i!=0{goto Q
}
z=Fn17054(m,g)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if z==0{goto R
}
*_i32(a,uint32(l0))=z
j=z
S:if l3==l{goto T
}
switch l-4097{case 0:goto U
case 1:goto V
case 2:goto W
case 3:goto X
default:}
*_i32(a,uint32(c)+28)=0
be=Fn17019(m,l1,d,l3,10922,c+28)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if 0<=be{goto Y
}
al= -1
if i!=0{b=al
goto b
}
Fn17052(m,j)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(l0))=0
b=al
goto b
K:Fn17928(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn17929(m,9123863,127,8405919)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Y=0
Fn17930(m,13,124,Y,Y)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
b= -1
goto b
L:l=4098
g=30
goto f
M:aa=4100
goto N
O:ab=28
goto P
Q:ac=0
Fn17053(m,i,ac,ac)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(i)+4)=g
j=i
goto S
R:Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17929(m,9123863,165,8405919)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
ad=0
Fn17930(m,13,524301,ad,ad)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
b= -1
goto b
T:a0=Fn17049(m,j,l1,d)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0!=0{b=g
goto b
}
if i==0{goto Z
}
aa:Fn17928(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn17929(m,9123863,177,8405919)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
ae=0
Fn17930(m,13,524301,ae,ae)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
b= -1
goto b
Z:Fn17052(m,j)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(l0))=0
goto aa
g:w=Fn18826(m,u+1,9123863,229)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(c)+20)=w
if w==0{goto ab
}
*_i32(a,uint32(j)+8)=w
an= *_i32(a,uint32(c)+28)
*_i32(a,uint32(j))=an
bk=0
*_u8(a,uint32(an+w))=uint8(bk)
bl=Fn17019(m,l1,d,l3,v,c+20)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
b=g
goto b
U: *_i32(a,uint32(c)+28)=f
u=f
v=10924
goto g
W:base.Wasm_trap_unreachable()
for{}
X:if 536870912<=f{goto ac
}
ak=f<<2
*_i32(a,uint32(c)+28)=ak
u=ak
v=10921
goto g
V:if!(1073741824<=f){ah=f<<1
*_i32(a,uint32(c)+28)=ah
u=ah
v=10920
goto g
}
Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17929(m,9123863,192,8405919)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
af=0
Fn17930(m,13,151,af,af)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
ag= -1
if i!=0{b=ag
goto b
}
Fn17052(m,j)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(l0))=0
b=ag
goto b
ac:Fn17928(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn17929(m,9123863,205,8405919)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
ai=0
Fn17930(m,13,151,ai,ai)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
aj= -1
if i!=0{b=aj
goto b
}
Fn17052(m,j)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(l0))=0
b=aj
goto b
Y:bg= *_i32(a,uint32(c)+28)
u=bg
v=10923
goto g
ab:am= -1
if i!=0{b=am
goto b
}
Fn17052(m,j)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(l0))=0
b=am
goto b
}
func Fn18431(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,J,w,K,b,L,x,N,C,D,O,P,Q,R,S,E int32
var c,e,t,f,d,g,h,i,j,T,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV int32
var k,l,n,o,p,q,r,s,aW,aX,aY,aZ,a0,a1,a2,a3 int32
var a4,F,G,a5,a6,a7,a8,a9,ba,y,bb,H,bc,bd,be,bf int32
var bg,z,bh,I,A,bi,bj,bk,bl,B,v int32
_=bj
u=0
J=m.G0
w=J-16
m.G0=w
K= *_i32(a,uint32(l1)+8)
b=Fn18827(m,136,9128906,34)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if b==0{v=u
goto d
}
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b)+24)=1
x=Fn18744(m,l1)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
*_i32(a,uint32(b)+12)=x
if x==0{goto h
}
S= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+16)=S
E=0
c=E
e=E
t=K
f=u
d=u
g=u
h=u
i=u
j=u
i:T= *_i32(a,uint32(t))
switch T{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
case 5:goto o
case 6:goto p
case 7:goto q
case 8:goto r
default:k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
case 10:goto s
case 11:goto t
case 12:goto u
case 13:goto v
case 14:goto w
case 15:goto x
case 16:goto y
case 17:goto z
case 20:goto A
case 21:goto B
case 22:goto C
case 23:goto D
case 40:goto E
case 41:goto F
case 42:goto G
case 43:goto H
case 44:goto I
case 45:goto J
case 46:goto K
}
a:c=k
e=l
t=t+8
f=n
d=o
g=p
h=q
i=r
j=s
goto i
d:m.G0=w+16
return v
b:return 0
h:C= *_i32(a,uint32(b)+24)
D=1
*_i32(a,uint32(b)+24)=C-D
if D<C{v=u
goto d
}
Fn18829(m,0,9128906,312)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P= *_i32(a,uint32(b)+20)
Fn18963(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
Fn18829(m,b,9128906,315)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
v=u
goto d
j:aW= *_i32(a,uint32(b)+36)
if aW==0{goto c
}
aX= *_i32(a,uint32(b)+28)
if aX!=0{goto e
}
aY= *_i32(a,uint32(b)+32)
if aY!=0{goto e
}
aZ= *_i32(a,uint32(b)+80)
if aZ!=0{goto e
}
a0= *_i32(a,uint32(b)+88)
if a0==0{goto c
}
e:a1= *_i32(a,uint32(b)+96)
if a1==0{goto c
}
if h&-3!=0{goto c
}
if g&-3!=0{goto c
}
if i&-3!=0{goto c
}
if j&-3!=0{goto c
}
if e&-3!=0{goto c
}
if f&-3!=0{goto c
}
a2= *_i32(a,uint32(b)+80)
if a2==0{goto f
}
a3= *_i32(a,uint32(b)+56)
if a3==0{goto c
}
a4= *_i32(a,uint32(b)+84)
if a4!=0{goto f
}
c:F= *_i32(a,uint32(b)+24)
G=1
*_i32(a,uint32(b)+24)=F-G
if F<=G{goto L
}
M:Fn17928(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
Fn17929(m,9128906,257,8775411)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
y=0
Fn17930(m,6,193,y,y)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
v=y
goto d
K:aU= *_i32(a,uint32(b)+128)
if aU!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
aV= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+128)=aV
k=c
l=e
n=f+base.B2i32(d==0)
o=d+1
p=g
q=h
r=i
s=j
goto a
H:aS= *_i32(a,uint32(b)+124)
if aS!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
aT= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+124)=aT
k=c
l=e
n=f+base.B2i32(d==0)
o=d+1
p=g
q=h
r=i
s=j
goto a
G:aQ= *_i32(a,uint32(b)+120)
if aQ!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
aR= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+120)=aR
k=c
l=e
n=f+1
o=d
p=g
q=h
r=i
s=j
goto a
J:aO= *_i32(a,uint32(b)+116)
if aO!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
aP= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+116)=aP
k=c+1
l=e+base.B2i32(c==0)
n=f
o=d
p=g
q=h
r=i
s=j
goto a
F:aM= *_i32(a,uint32(b)+112)
if aM!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
aN= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+112)=aN
k=c+1
l=e+base.B2i32(c==0)
n=f
o=d
p=g
q=h
r=i
s=j
goto a
E:aK= *_i32(a,uint32(b)+108)
if aK!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
aL= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+108)=aL
k=c
l=e+1
n=f
o=d
p=g
q=h
r=i
s=j
goto a
D:aI= *_i32(a,uint32(b)+104)
if aI!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
aJ= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+104)=aJ
k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
C:aG= *_i32(a,uint32(b)+100)
if aG!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
aH= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+100)=aH
k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
I:aE= *_i32(a,uint32(b)+132)
if aE!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
aF= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+132)=aF
k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
B:aC= *_i32(a,uint32(b)+96)
if aC!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
aD= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+96)=aD
k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
A:aA= *_i32(a,uint32(b)+92)
if aA!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
aB= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+92)=aB
k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
w:ay= *_i32(a,uint32(b)+52)
if ay!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
az= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+52)=az
k=c
l=e
n=f
o=d
p=g+1
q=h
r=i
s=j
goto a
v:aw= *_i32(a,uint32(b)+48)
if aw!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
ax= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+48)=ax
k=c
l=e
n=f
o=d
p=g+1
q=h
r=i
s=j
goto a
u:au= *_i32(a,uint32(b)+44)
if au!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
av= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+44)=av
k=c
l=e
n=f
o=d
p=g
q=h+1
r=i
s=j
goto a
t:as= *_i32(a,uint32(b)+40)
if as!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
at= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+40)=at
k=c
l=e
n=f
o=d
p=g
q=h+1
r=i
s=j
goto a
r:aq= *_i32(a,uint32(b)+88)
if aq!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
ar= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+88)=ar
k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
s:ao= *_i32(a,uint32(b)+36)
if ao!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
ap= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+36)=ap
k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
q:am= *_i32(a,uint32(b)+84)
if am!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
an= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+84)=an
k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
p:ak= *_i32(a,uint32(b)+80)
if ak!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
al= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+80)=al
k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
y:ai= *_i32(a,uint32(b)+68)
if ai!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
aj= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+68)=aj
k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j+1
goto a
x:ag= *_i32(a,uint32(b)+64)
if ag!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
ah= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+64)=ah
k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j+1
goto a
o:ae= *_i32(a,uint32(b)+76)
if ae!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
af= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+76)=af
k=c
l=e
n=f
o=d
p=g
q=h
r=i+1
s=j
goto a
n:ac= *_i32(a,uint32(b)+72)
if ac!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
ad= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+72)=ad
k=c
l=e
n=f
o=d
p=g
q=h
r=i+1
s=j
goto a
m:aa= *_i32(a,uint32(b)+60)
if aa!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
ab= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+60)=ab
k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
l:Y= *_i32(a,uint32(b)+56)
if Y!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
Z= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+56)=Z
k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
z:W= *_i32(a,uint32(b)+32)
if W!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
X= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+32)=X
k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
k:U= *_i32(a,uint32(b)+28)
if U!=0{k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
}
V= *_i32(a,uint32(t+4))
*_i32(a,uint32(b)+28)=V
k=c
l=e
n=f
o=d
p=g
q=h
r=i
s=j
goto a
f: *_i32(a,uint32(b)+20)=l2
H=0
if l2==H{B=H
goto g
}
bc=Fn18966(m,l2)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
if bc==0{goto N
}
I= *_i32(a,uint32(b)+20)
A=0
*_i32(a,uint32(w)+12)=A
if I==A{B=A
goto g
}
bi= *_i32(a,uint32(b)+4)
bj=Fn18059(m,I,bi,11521,w+12)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
bl= *_i32(a,uint32(w)+12)
B=bl
g: *_i32(a,uint32(b)+8)=B
v=b
goto d
L:Fn18829(m,x,9128906,312)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
a6= *_i32(a,uint32(b)+20)
Fn18963(m,a6)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
Fn18829(m,b,9128906,315)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
goto M
N:Fn18433(m,b)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
Fn17928(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
Fn17929(m,9128906,263,8775411)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
z=0
Fn17930(m,6,134,z,z)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
v=z
goto d
}
func Fn19068(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ap,aq,J,ar,as,at,au,av,aw,ax,K,ay,q,az,L,aA int32
var aB,aC,N,aD,aE,aF,aG,aH,O,aI,aJ,d,e,aK,b,aL int32
var aM,u,c,aN,f,aO,aP,aQ,aR,P,aS,aT,Q,aU,aV,R int32
var aW,aX,aY,aZ,a0,a1,S,a2,a3,h,a4,T,a5,a6,r,i int32
var a7,U,a8,a9,s,j,ba,V,bb,bc,v,bd,W,be,bf,g int32
var bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,o,X,bq,k,w,br int32
var bs,bt,x,y,z,Y,Z,aa,A,ab,B,C,ac,D,ad,ae int32
var bu,E,af,F,ag,ah,bv,l,ai,bw,bx,by,bz,bA,bB,bC int32
var bD,bE,bF,t,bG,bH,bI,bJ,aj,bK,G,ak,al,bL,bM,bN int32
var am,an,bO,bP,H,bQ,I,n,bR,bS,bT,bU,bV,bW,bX,bY int32
var p,bZ int32
var ao int64
_,_,_,_,_,_,_=aM,aX,bh,bm,bx,bC,bM
if l0!=0{goto e
}
if l1!=0{goto e
}
if l2!=0{goto e
}
Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9122570,707,8895363)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
J=0
Fn17930(m,8,524550,J,J)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
return 0
e:if l1!=0{goto t
}
u:if l2==0{goto h
}
au=Fn19061(m,l2)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto h
}
v:Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9122570,714,8895363)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
K=0
Fn17930(m,8,102,K,K)
a=m.M
ay=m.ExcPending
if ay==0{return 0
}
a:return 0
h:if l0!=0{goto w
}
L=Fn17015(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if L!=0{d=L
goto i
}
Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9122570,727,8895363)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
N=0
Fn17930(m,8,524301,N,N)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
return 0
t:as=Fn19060(m,l1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{goto v
}
goto u
i: *_i32(a,uint32(d)+4)=l2
*_i32(a,uint32(d))=l1
e=0
*_i32(a,uint32(d)+8)=e
aK=m.G0
b=aK-32
m.G0=b
*_i32(a,uint32(b)+28)=d
ao=0
*_i64(a,uint32(b)+8)=ao
*_i64(a,uint32(b))=ao
aL= *_i32(a,uint32(d)+8)
if aL!=0{p=e
goto d
}
aM=27910800
u= *(*int32)(unsafe.Add(a,_consts[85]))
*(*int32)(unsafe.Add(a,_consts[85]))=u+1
if u<1502{p=e
goto d
}
c=Fn19072(m,d)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if c==0{p=e
goto d
}
*_i32(a,uint32(c)+8)=u
f=Fn18826(m,8,9122570,796)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(b)+12)=f
if f==0{n=e
goto b
}
aP= *_i32(a,uint32(c)+12)
if aP==0{goto j
}
aQ= *_i32(a,uint32(b)+28)
aR= *_i32(a,uint32(aQ)+16)
if aR==0{goto j
}
P=Fn18826(m,8,9122570,799)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(b))=P
if P==0{n=e
goto b
}
j:aT= *_i32(a,uint32(c))
if aT!=0{goto x
}
y:aV= *_i32(a,uint32(c)+4)
if aV!=0{goto z
}
A:aX=Fn18804(m,64)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn19032(m,28164096,11739)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{goto f
}
a1= *(*int32)(unsafe.Add(a,_consts[86]))
if a1==0{goto f
}
S=0
a2= *(*int32)(unsafe.Add(a,_consts[87]))
a3= *_i32(a,uint32(a2))
if base.B2i32(a3==1)==0{goto f
}
h= *_i32(a,uint32(b))
if h==0{r=S
goto k
}
*_i32(a,uint32(h)+4)=c
*_i32(a,uint32(h))=0
a4= *(*int32)(unsafe.Add(a,_consts[88]))
T=Fn18716(m,a4,h)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if T==0{r=S
goto k
}
a6= *_i32(a,uint32(T)+4)
r=a6
k:i= *_i32(a,uint32(b)+4)
if i==0{s=r
goto l
}
*_i32(a,uint32(i)+4)=c
*_i32(a,uint32(i))=1
a7= *(*int32)(unsafe.Add(a,_consts[88]))
U=Fn18716(m,a7,i)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if U==0{s=r
goto l
}
a9= *_i32(a,uint32(U)+4)
s=a9
l:j= *_i32(a,uint32(b)+8)
if j==0{v=s
goto m
}
*_i32(a,uint32(j)+4)=c
*_i32(a,uint32(j))=2
ba= *(*int32)(unsafe.Add(a,_consts[88]))
V=Fn18716(m,ba,j)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if V==0{v=s
goto m
}
bc= *_i32(a,uint32(V)+4)
v=bc
m: *_i32(a,uint32(f)+4)=c
*_i32(a,uint32(f))=3
bd= *(*int32)(unsafe.Add(a,_consts[88]))
W=Fn18716(m,bd,f)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if W!=0{goto B
}
g=v
C:if g==0{goto D
}
o= *_i32(a,uint32(b)+28)
X= *_i32(a,uint32(o)+8)
bq= *_i32(a,uint32(g)+8)
if X!=bq{I=0
goto n
}
k=0
w= *_i32(a,uint32(o)+12)
br= *_i32(a,uint32(g)+12)
if w!=br{l=k
goto c
}
bs= *_i32(a,uint32(o)+16)
bt= *_i32(a,uint32(g)+16)
x=0
if w==x{B=x
goto o
}
y=bs
z=bt
Y=w
E:Z=int32(*_u8(a,uint32(y)))
aa=int32(*_u8(a,uint32(z)))
if Z==aa{goto F
}
B=Z-aa
o:if B!=0{l=k
goto c
}
C= *_i32(a,uint32(o))
ac=0
D= *_i32(a,uint32(g))
if base.B2i32(C==ac)==base.B2i32(D!=ac){l=k
goto c
}
if C!=0{goto G
}
ad=9844351
H:if D!=0{goto I
}
ae=9844351
J:bu=Fn37990(m,ad,ae)
a=m.M
if bu!=0{l=k
goto c
}
E= *_i32(a,uint32(o)+4)
af=0
F= *_i32(a,uint32(g)+4)
if base.B2i32(E==af)==base.B2i32(F!=af){l=k
goto c
}
if E!=0{goto K
}
ag=9844351
L:if F!=0{goto M
}
ah=9844351
N:bv=Fn37990(m,ag,ah)
a=m.M
l=base.B2i32(bv==0)
c:if l!=0{goto O
}
ai=k
P:I=ai
n:n=I
b:bR= *_i32(a,uint32(b))
Fn18829(m,bR,9122570,858)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(b)+4)
Fn18829(m,bT,9122570,858)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV= *_i32(a,uint32(b)+8)
Fn18829(m,bV,9122570,858)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Fn18829(m,f,9122570,858)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn17014(m,c)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
p=n
d:m.G0=b+32
*_i64(a,uint32(d))=0
Fn17014(m,d)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
return p
Q:aE=Fn19065(m,q)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{d=q
goto i
}
Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9122570,735,8895363)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
O=0
Fn17930(m,8,102,O,O)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn17014(m,q)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
return 0
w:q=Fn19059(m,l0,1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if q!=0{goto Q
}
return 0
x:Q=Fn18826(m,8,9122570,801)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(b)+4)=Q
if Q==0{n=e
goto b
}
goto y
z:R=Fn18826(m,8,9122570,803)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(b)+8)=R
if R==0{n=e
goto b
}
goto A
p:Fn17928(m)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
Fn17929(m,9122570,845,8520262)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
H=0
Fn17930(m,8,524303,H,H)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
I=H
goto n
R:G=t<<2|b-4
ak=t+1
S:al= *_i32(a,uint32(G))
if al!=0{goto T
}
q:am=1
an=ak-am
if uint32(am)<uint32(an){G=G-4
ak=an
goto S
}
goto p
f:Fn17928(m)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Fn17929(m,9122570,807,8520262)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
aj=0
Fn17930(m,8,786704,aj,aj)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
n=e
goto b
U:bG= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bG& -14
bH= *_i32(a,uint32(c)+8)
p=bH
goto d
g:goto R
B:bf= *_i32(a,uint32(W)+4)
g=bf
goto C
r:if j==0{goto s
}
bw= *(*int32)(unsafe.Add(a,_consts[88]))
bx=Fn18714(m,bw,j)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *(*int32)(unsafe.Add(a,_consts[88]))
bA= *_i32(a,uint32(bz)+56)
if bA==0{goto s
}
t=2
goto g
D:if h!=0{goto V
}
W:if i==0{goto r
}
bl= *(*int32)(unsafe.Add(a,_consts[88]))
bm=Fn18714(m,bl,i)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *(*int32)(unsafe.Add(a,_consts[88]))
bp= *_i32(a,uint32(bo)+56)
if bp==0{goto r
}
t=1
goto g
V:bg= *(*int32)(unsafe.Add(a,_consts[88]))
bh=Fn18714(m,bg,h)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *(*int32)(unsafe.Add(a,_consts[88]))
bk= *_i32(a,uint32(bj)+56)
if bk!=0{goto p
}
goto W
F:A=1
ab=Y-A
if ab!=0{y=y+A
z=z+A
Y=ab
goto E
}
B=x
goto o
G:ad=C
goto H
I:ae=D
goto J
K:ag=E
goto L
M:ah=F
goto N
O:ai=X
goto P
s:bB= *(*int32)(unsafe.Add(a,_consts[88]))
bC=Fn18714(m,bB,f)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *(*int32)(unsafe.Add(a,_consts[88]))
bF= *_i32(a,uint32(bE)+56)
if bF==0{goto U
}
t=3
goto g
T:bL= *(*int32)(unsafe.Add(a,_consts[88]))
bM=Fn18715(m,bL,al)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto q
goto q
}
func Fn20086(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,T,b,J,K,A,x,l,n,o,p,q,r,s,t,u int32
var v,U,V,W,X,Y,Z,L,aa,ab,ac,ad,ae,af,ag,ah int32
var ai,aj,ak,al,am,an,ao,ap,aq,w,c,d,e,f,g,h int32
var i,j,k,N,O,F,ar,as,at,au,av,aw,ax,P,ay,az int32
var aA,aB,aC,C,aD,aE,aF,aG,D,Q,G,aH,aI,R,aJ,aK int32
var E,H,aL,aM,aN,aO,aP,aQ,aR,aS,S,aT,I,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,B,a9,ba,bb int32
var z int32
y=0
T=m.G0
b=T-336
m.G0=b
base.MemoryFill(m,b+16,y,int32(256))
*_i32(a,uint32(b)+12)=y
if l0==y{z=y
goto c
}
J=1
if l1==0{z=J
goto c
}
K= *_i32(a,uint32(l1))
if K==0{z=J
goto c
}
A=l1
x=K
l=0
n=y
o=y
p=y
q=y
r=y
s=y
t=y
u=y
v=y
i:U=int32(*_u8(a,uint32(x)))
switch U-100{case 0:goto j
default:w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
case 5:goto k
case 9:goto l
case 11:goto m
case 12:goto n
case 16:goto o
}
a:N=A+20
O= *_i32(a,uint32(N))
if O!=0{A=N
x=O
l=w
n=c
o=d
p=e
q=f
r=g
s=h
t=i
u=j
v=k
goto i
}
if w==0{goto h
}
if e!=0{goto p
}
q:if c!=0{goto r
}
s:if g!=0{goto t
}
u:if i!=0{goto v
}
w:if j!=0{goto x
}
y:if k!=0{goto z
}
A:if f==0{goto h
}
a6=Fn18900(m,f,b+8)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
if a6==0{goto e
}
a8= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+40)=a8
h:z=1
c:m.G0=b+336
return z
e:z=0
goto c
d:Fn17928(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
Fn17929(m,9112321,B,8673827)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
*_i32(a,uint32(b))=x
Fn17930(m,57,252,9040380,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
goto e
o:al=int32(*_u8(a,uint32(x)+1))
if al!=108{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
am=int32(*_u8(a,uint32(x)+2))
if am!=115{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
an=int32(*_u8(a,uint32(x)+3))
if an!=45{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
ao=int32(*_u8(a,uint32(x)+4))
switch ao-99{case 0:goto B
default:w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
case 11:goto C
}
n:ak=Fn37990(m,8970432,x+1)
a=m.M
if ak!=0{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
if n!=0{goto D
}
w=l+1
c=A
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
m:aj=Fn37990(m,8799926,x+1)
a=m.M
if aj!=0{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
if t!=0{goto E
}
w=l+1
c=n
d=o
e=p
f=q
g=r
h=s
i=A
j=u
k=v
goto a
l:ac=int32(*_u8(a,uint32(x)+1))
if ac!=103{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
ad=int32(*_u8(a,uint32(x)+2))
if ad!=102{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
ae=int32(*_u8(a,uint32(x)+3))
if ae!=49{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
af=int32(*_u8(a,uint32(x)+4))
if af!=45{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
ag=int32(*_u8(a,uint32(x)+5))
switch ag-100{case 0:goto F
default:w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
case 12:goto G
}
k:ab=Fn37990(m,8724734,x+1)
a=m.M
if ab!=0{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
if q!=0{goto H
}
w=l+1
c=n
d=o
e=p
f=A
g=r
h=s
i=t
j=u
k=v
goto a
j:V=int32(*_u8(a,uint32(x)+1))
if V!=105{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
W=int32(*_u8(a,uint32(x)+2))
if W!=103{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
X=int32(*_u8(a,uint32(x)+3))
if X!=101{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
Y=int32(*_u8(a,uint32(x)+4))
if Y!=115{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
Z=int32(*_u8(a,uint32(x)+5))
if Z!=116{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
L=int32(*_u8(a,uint32(x)+6))
if L!=0{goto I
}
if p!=0{goto J
}
w=l+1
c=n
d=o
e=A
f=q
g=r
h=s
i=t
j=u
k=v
goto a
I:if L!=45{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
aa=Fn37990(m,8559551,x+7)
a=m.M
if aa!=0{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
if o==0{w=l+1
c=n
d=A
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
B=256
goto d
J:B=266
goto d
H:B=283
goto d
G:ai=Fn37990(m,8594314,x+6)
a=m.M
if ai!=0{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
if s!=0{goto K
}
w=l+1
c=n
d=o
e=p
f=q
g=r
h=A
i=t
j=u
k=v
goto a
F:ah=Fn37990(m,8464904,x+6)
a=m.M
if ah!=0{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
if r==0{w=l+1
c=n
d=o
e=p
f=q
g=A
h=s
i=t
j=u
k=v
goto a
}
B=329
goto d
K:B=341
goto d
E:B=358
goto d
D:B=370
goto d
C:aq=Fn37990(m,8740872,x+5)
a=m.M
if aq!=0{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
if v!=0{goto L
}
w=l+1
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=A
goto a
B:ap=Fn37990(m,8740792,x+5)
a=m.M
if ap!=0{w=l
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=u
k=v
goto a
}
if u==0{w=l+1
c=n
d=o
e=p
f=q
g=r
h=s
i=t
j=A
k=v
goto a
}
B=412
goto d
L:B=424
goto d
p: *_i32(a,uint32(b)+12)=b+272
F=0
ar=Fn18912(m,e,b+12,50)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if ar==0{z=F
goto c
}
if d!=0{goto M
}
N:av= *_i32(a,uint32(l0)+16)
Fn17981(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
ax= *_i32(a,uint32(l0))
P=Fn18003(m,ax,b+272,b+16)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
*_i32(a,uint32(l0)+16)=P
if P==0{z=F
goto c
}
goto q
b:return 0
M: *_i32(a,uint32(b)+12)=b+16
at=Fn18912(m,d,b+12,256)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if at==0{z=F
goto c
}
goto N
r: *_i32(a,uint32(b)+8)=0
az= *_i32(a,uint32(c)+4)
if az!=4{goto O
}
C= *_i32(a,uint32(c)+8)
if C==0{goto e
}
aD=Fn37990(m,C,9417523)
a=m.M
if aD==0{D=24390096
goto f
}
aE=Fn37990(m,C,8926596)
a=m.M
if aE==0{D=24390104
goto f
}
aF=Fn37990(m,C,8693970)
a=m.M
if aF==0{D=24390112
goto f
}
aG=Fn37990(m,C,8695574)
a=m.M
if aG!=0{goto P
}
D=24390120
f:Q= *_i32(a,uint32(D))
*_i32(a,uint32(b)+8)=Q
G=Q
Q:switch G-4{case 0:goto R
default:E=G
case 2:goto e
}
g: *_i32(a,uint32(l0)+8)=E
goto s
O:aA=Fn18895(m,c,b+8)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if aA==0{goto e
}
aC= *_i32(a,uint32(b)+8)
G=aC
goto Q
P:E=0
goto g
R:aH= *_i32(a,uint32(l0)+16)
if aH!=0{goto S
}
aI= *_i32(a,uint32(l0))
R=Fn18003(m,aI,9420218,b+16)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
*_i32(a,uint32(l0)+16)=R
if R==0{goto e
}
aK= *_i32(a,uint32(b)+8)
E=aK
goto g
S:E=4
goto g
t: *_i32(a,uint32(b)+12)=b+272
H=0
aL=Fn18912(m,g,b+12,50)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
if aL==0{z=H
goto c
}
if h!=0{goto T
}
*_i32(a,uint32(b)+12)=0
U:aP= *_i32(a,uint32(l0)+20)
Fn17981(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
aR= *_i32(a,uint32(l0))
aS= *_i32(a,uint32(b)+12)
S=Fn18003(m,aR,b+272,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
*_i32(a,uint32(l0)+20)=S
if S==0{z=H
goto c
}
goto u
T: *_i32(a,uint32(b)+12)=b+16
aN=Fn18912(m,h,b+12,256)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
if aN!=0{goto U
}
z=H
goto c
v:I=0
*_i32(a,uint32(b)+8)=I
aU=Fn18914(m,i,b+8,I,b+4)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
if aU==0{z=I
goto c
}
aW= *_i32(a,uint32(l0)+24)
Fn18829(m,aW,9133150,552)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
aY= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+24)=aY
aZ= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l0)+28)=aZ
goto w
x:a0=Fn18900(m,j,b+8)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
if a0==0{goto e
}
a2= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+32)=a2
goto y
z:a3=Fn18900(m,k,b+8)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if a3==0{goto e
}
a5= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+36)=a5
goto A
}
func Fn23093(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,A,aV,aW,aX,aY,p,B,C,V,W,X,Y,D,Z,aa int32
var aZ,a0,ab,ac,ad,ae,af,ag,ah,q,a1,a2,E,F,G,ai int32
var a3,a4,aj,ak,H,al,am,g,an,j,r,a5,ao,I,ap,s int32
var aq,ar,c,a6,h,J,as,at,a7,k,a8,a9,au,t,ba,K int32
var L,N,av,aw,l,i,u,bb,ax,O,ay,v,az,aA,d,bc int32
var P,Q,aB,bd,be,aC,aD,w,R,aE,aF,S,bf,bg,bh,bi int32
var b,x,aG,aH,T,aI,bj,aJ,aK,bk,aL,aM,bl,bm,bn,bo int32
var bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,n,bD int32
var bE,bF,bG,aN,bH,aO,bI,aP,aQ,o,bJ,aR,U,y,aS,z int32
var bK,e,aT,bL int32
var aU int64
_,_,_,_=a6,bc,bx,bz
f=l2
A=0
aV=m.G0
aW=m.G4
if aV-aW<65536{goto r
}
aX=m.G0
m.G0=aX-32
if l1!=0{goto s
}
p=A
t:B=int32(*_u8(a,uint32(l1)))
if B!=0{goto u
}
D=A
v:Z=l0+416
aa= *_i32(a,uint32(l0)+428)
if aa!=0{goto w
}
ac=l0+420
ad=l0+424
x:ae=28167332
af= *_i32(a,uint32(ac))
if af==0{H=ae
goto e
}
ag=ad
ah=af
y:q= *_i32(a,uint32(ag))
a1= *_i32(a,uint32(q)+16)
if D!=a1{goto j
}
a2= *_i32(a,uint32(q)+12)
E=a2
F=l1
z:G=int32(*_u8(a,uint32(E)))
ai=int32(*_u8(a,uint32(F)))
if G==ai{goto A
}
a3=int32(*_u8(a,uint32(G)+uint32(_consts[89])))
a4=int32(*_u8(a,uint32(ai)+uint32(_consts[89])))
if a3!=a4{goto j
}
B:aj=1
E=E+aj
F=F+aj
goto z
r:base.Wasm_trap_unreachable()
for{}
k:bL=m.G0
m.G0=bL+32
return aT
s:aY=Fn37997(m,l1)
a=m.M
p=aY&1073741823
goto t
u:C=l1+1
V=B
W=A
C:X=(W+V&223)* -1640531535
Y=int32(*_u8(a,uint32(C)))
if Y!=0{C=C+1
V=Y
W=X
goto C
}
D=X
goto v
w:aZ= *_i32(a,uint32(Z))
a0=base.I32_rem_u_s(D,aZ)
ab=aa+a0<<3
ac=ab
ad=ab+4
goto x
e:al= *_i32(a,uint32(H)+8)
if al!=0{goto D
}
if l4!=0{goto l
}
k=0
m:a8=int32(*_u8(a,uint32(B)+uint32(_consts[89])))
a9=base.I32_rem_u_s(p+a8,int32(23))
au= *_i32(a,uint32(a9<<2)+uint32(_consts[90]))
if au==0{goto E
}
t=au
F:ba= *_i32(a,uint32(t)+32)
K=ba
L=l1
G:N=int32(*_u8(a,uint32(K)))
av=int32(*_u8(a,uint32(L)))
if N==av{goto H
}
bd=int32(*_u8(a,uint32(N)+uint32(_consts[89])))
be=int32(*_u8(a,uint32(av)+uint32(_consts[89])))
if bd!=be{goto I
}
J:aC=1
K=K+aC
L=L+aC
goto G
K:H=ae
goto e
j:ak=ah-1
if ak!=0{ag=q
ah=ak
goto y
}
goto K
A:if G!=0{goto B
}
H=q
goto e
a:aT=e
goto k
f:aT=0
goto k
n:if aS!=0{e=z
goto a
}
bK= *_i32(a,uint32(z)+16)
if bK!=0{e=z
goto a
}
goto f
g:if y==0{goto f
}
aS=U
z=y
goto n
l:S=p+41
aU=base.I64_extend_i32_u(S)
if l0!=0{goto L
}
bh=Fn22859(m,aU)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
b=bh
M:if b==0{goto f
}
if S!=0{goto N
}
O: *_i32(a,uint32(b)+4)=l3
*_u16(a,uint32(b))=uint16(f)
x=b+40
*_i32(a,uint32(b)+32)=x
aG=p+1
if aG!=0{goto P
}
Q:aH=int32(*_u8(a,uint32(b)+40))
if aH!=0{goto R
}
aL=x
S:aM=Fn23095(m,Z,aL,b)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
if b==aM{goto T
}
*_i32(a,uint32(b)+12)=aM
e=b
goto a
h:aE=0
aF=base.B2i32(l4!=aE)
if l4==aE{U=aF
y=w
goto g
}
if 5<R{U=aF
y=w
goto g
}
goto l
U:at=0
a7=int32(*_u8(a,uint32(l0)+24))
if a7&2==at{aS=at
z=h
goto n
}
k=h
goto m
D:am=0
g=al
an=am
j=am
V:r=int32(*_i16(a,uint32(g)))
if f==r{s=4
goto o
}
if base.B2i32(f!= -2)==0{goto W
}
I=0
if I<=r{c=I
goto c
}
ap=1
if 4294967293<uint32(r){s=ap
goto o
}
if f< -2-r{c=I
goto c
}
s=ap
o:aq= *_i32(a,uint32(g)+4)
if l3==aq&3{goto X
}
ar=1
c=int32(uint32(l3&aq)>>(uint(ar)%32))&ar+s
c:a6=base.B2i32(uint32(j)<uint32(c))
if uint32(j)<uint32(c){goto Y
}
h=an
Z:if uint32(j)<uint32(c){goto aa
}
J=j
ab:as= *_i32(a,uint32(g)+12)
if as!=0{g=as
an=h
j=J
goto V
}
if l4!=0{w=h
R=J
goto h
}
if h!=0{goto U
}
k=0
goto m
W:a5= *_i32(a,uint32(g)+16)
if a5!=0{goto ac
}
ao=0
ad:c=ao
goto c
ac:ao=6
goto ad
X:c=s|2
goto c
Y:h=g
goto Z
aa:J=c
goto ab
E:U=0
y=k
goto g
ae:w=k
R=0
goto h
I:aD= *_i32(a,uint32(t)+36)
if aD!=0{t=aD
goto F
}
goto ae
H:if N!=0{goto J
}
aw=k
l=0
i=t
af:u=int32(*_i16(a,uint32(i)))
if f==u{v=4
goto p
}
if base.B2i32(f!= -2)==0{goto ag
}
O=0
if O<=u{d=O
goto d
}
ay=1
if 4294967293<uint32(u){v=ay
goto p
}
if f< -2-u{d=O
goto d
}
v=ay
p:az= *_i32(a,uint32(i)+4)
if l3==az&3{goto ah
}
aA=1
d=int32(uint32(l3&az)>>(uint(aA)%32))&aA+v
d:bc=base.B2i32(uint32(l)<uint32(d))
if uint32(l)<uint32(d){goto ai
}
P=aw
aj:if uint32(l)<uint32(d){goto ak
}
Q=l
al:aB= *_i32(a,uint32(i)+12)
if aB!=0{aw=P
l=Q
i=aB
goto af
}
w=P
R=Q
goto h
ag:bb= *_i32(a,uint32(i)+16)
if bb!=0{goto am
}
ax=0
an:d=ax
goto d
am:ax=6
goto an
ah:d=v|2
goto d
ai:P=i
goto aj
ak:Q=d
goto al
L:bf=Fn22872(m,l0,aU)
a=m.M
bg=m.ExcPending
if bg==0{b=bf
goto M
}
b:return 0
N:base.MemoryFill(m,b,int32(0),S)
goto O
P:base.MemoryCopy(m,x,l1,aG)
goto Q
R:T=x
aI=aH
ao:bj=int32(*_u8(a,uint32(aI&255)+uint32(_consts[89])))
*_u8(a,uint32(T))=uint8(bj)
aJ=T+1
aK=int32(*_u8(a,uint32(aJ)))
if aK!=0{T=aJ
aI=aK
goto ao
}
bk= *_i32(a,uint32(b)+32)
aL=bk
goto S
T:bm= *_i32(a,uint32(l0)+356)
if uint32(bm)<=uint32(b){goto q
}
bn= *_i32(a,uint32(l0)+348)
if uint32(bn)<=uint32(b){goto ap
}
bp= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(bp){goto q
}
bq= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=bq
*_i32(a,uint32(l0)+336)=b
i:n=0
bD=int32(*_u8(a,uint32(l0)+87))
if bD!=0{e=n
goto a
}
bE=int32(*_u8(a,uint32(l0)+88))
if bE!=0{e=n
goto a
}
bF=1
*_u8(a,uint32(l0)+87)=uint8(bF)
bG= *_i32(a,uint32(l0)+200)
if 0<bG{goto aq
}
ar:aN=0
*_u16(a,uint32(l0)+308)=uint16(aN)
bH= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=bH+1
aO= *_i32(a,uint32(l0)+268)
if aO==aN{e=n
goto a
}
Fn22913(m,aO,8402340,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
aP= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(aP)+12)=7
aQ= *_i32(a,uint32(aP)+168)
if aQ==0{e=n
goto a
}
o=aQ
as: *_i32(a,uint32(o)+12)=7
bJ= *_i32(a,uint32(o)+40)
*_i32(a,uint32(o)+40)=bJ+1
aR= *_i32(a,uint32(o)+168)
if aR!=0{o=aR
goto as
}
e=n
goto a
q:br= *_i32(a,uint32(l0)+528)
if br!=0{goto at
}
bt= *(*int32)(unsafe.Add(a,_consts[91]))
if bt!=0{goto au
}
av:bB= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[bB].(func(*base.Module,int32))(m,b)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
goto i
ap:bo= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=bo
*_i32(a,uint32(l0)+344)=b
goto i
at:Fn22852(m,l0,b)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
goto i
au:bu= *(*int32)(unsafe.Add(a,_consts[93]))
bv=m.T0[bu].(func(*base.Module,int32)int32)(m,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
bx=28166848
by= *(*int32)(unsafe.Add(a,_consts[94]))
*(*int32)(unsafe.Add(a,_consts[94]))=by-bv
bz=28166884
bA= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=bA-1
goto av
aq: *_i32(a,uint32(l0)+296)=1
goto ar
}
func Fn23720(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,h,A,Y,Z,aa,ab,ac,ad,ae,b,c,af,ag,ah,ai int32
var B,t,aj,C,ak,al,am,o,D,E,u,an,F,ao,ap,aq int32
var p,G,H,v,ar,as,at,au,i,I,J,av,aw,ax,K,ay int32
var az,L,aA,j,q,w,aB,aC,aD,aE,k,N,d,f,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW int32
var aX,aY,aZ,O,a0,P,Q,x,a1,a2,a3,a4,l,R,S,y int32
var a5,T,a6,a7,a8,r,U,V,z,a9,ba,bb,bc,n,e,g int32
var bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs int32
var bt,bu,bv,bw,bx,W,by,X int32
_,_,_,_,_,_,_,_,_,_,_=ak,ao,as,aC,aS,aU,a2,a6,ba,bq,bs
s= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0))
A= *_i32(a,uint32(h)+8)
if A==0{goto f
}
b=A
g:if s!=0{goto h
}
i:return
f:Y= *_i32(a,uint32(h)+120)
if Y!=0{goto e
}
Z= *_i32(a,uint32(h))
aa=int32(*_u8(a,uint32(Z)+80))
if aa&8!=0{goto e
}
ab=int32(*_u16(a,uint32(h)+27))
ac=ab|128
*_u16(a,uint32(h)+27)=uint16(ac)
e:ad=Fn23043(m,h)
a=m.M
ae=m.ExcPending
if ae==0{b=ad
goto g
}
a:return
h:c=s
j:af= *_i32(a,uint32(s)+88)
if af!=0{goto d
}
ag= *_i32(a,uint32(c)+44)
ah=int32(*_u8(a,uint32(ag)+5))
if ah&16==0{goto d
}
ai=int32(*_u8(a,uint32(c)+17))
if ai==91{goto d
}
B= *_i32(a,uint32(c)+56)
t= *_i32(a,uint32(b)+108)
aj= *_i32(a,uint32(b)+112)
if aj<=t{goto k
}
*_i32(a,uint32(b)+108)=t+1
am= *_i32(a,uint32(b)+104)
o=am+t*20
D=0
*_i32(a,uint32(o)+16)=D
*_i32(a,uint32(o)+12)=D
*_i32(a,uint32(o)+8)=B
*_i64(a,uint32(o))=77
l:E= *_i32(a,uint32(c)+60)
u= *_i32(a,uint32(b)+108)
an= *_i32(a,uint32(b)+112)
if an<=u{goto m
}
*_i32(a,uint32(b)+108)=u+1
aq= *_i32(a,uint32(b)+104)
p=aq+u*20
*_i32(a,uint32(p)+16)=0
*_i64(a,uint32(p)+8)=0
*_i32(a,uint32(p)+4)=E
*_i32(a,uint32(p))=32
n:G= *_i32(a,uint32(c)+56)
H= *_i32(a,uint32(c)+60)
v= *_i32(a,uint32(b)+108)
ar= *_i32(a,uint32(b)+112)
if ar<=v{goto o
}
*_i32(a,uint32(b)+108)=v+1
au= *_i32(a,uint32(b)+104)
i=au+v*20
I=0
*_i32(a,uint32(i)+16)=I
*_i32(a,uint32(i)+12)=G
*_i32(a,uint32(i)+8)=I
*_i32(a,uint32(i)+4)=H
*_i32(a,uint32(i))=96
p:J= *_i32(a,uint32(b)+108)
av= *_i32(a,uint32(b))
aw=int32(*_u8(a,uint32(av)+87))
if aw!=0{goto q
}
ax= *_i32(a,uint32(b)+104)
K=ax+J*20-40
r: *_i32(a,uint32(K)+8)=J
b:X= *_i32(a,uint32(c)+36)
if X!=0{c=X
goto j
}
goto i
d:ay= *_i32(a,uint32(c)+64)
if ay!=0{goto b
}
az= *_i32(a,uint32(c)+72)
L= *_i32(a,uint32(az)+20)
if L!=0{goto s
}
j=0
t:q= *_i32(a,uint32(c)+52)
if l1!=0{goto u
}
V= *_i32(a,uint32(c)+56)
z= *_i32(a,uint32(b)+108)
a9= *_i32(a,uint32(b)+112)
if a9<=z{goto v
}
*_i32(a,uint32(b)+108)=z+1
bc= *_i32(a,uint32(b)+104)
n=bc+z*20
*_i32(a,uint32(n)+16)=0
*_i32(a,uint32(n)+12)=V
*_i32(a,uint32(n)+8)=j
*_i32(a,uint32(n)+4)=q
*_i32(a,uint32(n))=166
w:e= *_i32(a,uint32(c)+44)
g= *_i32(a,uint32(b))
bd=int32(*_u8(a,uint32(g)+87))
if bd!=0{goto x
}
bw= *_i32(a,uint32(b)+104)
bx= *_i32(a,uint32(b)+108)
W=bw+bx*20
*_i32(a,uint32(W-4))=e
by=248
*_u8(a,uint32(W-19))=uint8(by)
goto b
k:C=0
ak=Fn23055(m,b,77,C,B,C)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto l
m:F=0
ao=Fn23055(m,b,32,E,F,F)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto n
o:as=Fn23055(m,b,96,H,0,G)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto p
q:K=28167352
goto r
s:aA= *_i32(a,uint32(L))
j=aA
goto t
u:w= *_i32(a,uint32(b)+108)
aB= *_i32(a,uint32(b)+112)
if aB<=w{goto y
}
*_i32(a,uint32(b)+108)=w+1
aE= *_i32(a,uint32(b)+104)
k=aE+w*20
N=0
*_i32(a,uint32(k)+16)=N
*_i32(a,uint32(k)+12)=N
*_i32(a,uint32(k)+8)=j
*_i32(a,uint32(k)+4)=q
*_i32(a,uint32(k))=167
z:d= *_i32(a,uint32(c)+44)
f= *_i32(a,uint32(b))
aF=int32(*_u8(a,uint32(f)+87))
if aF!=0{goto A
}
aY= *_i32(a,uint32(b)+104)
aZ= *_i32(a,uint32(b)+108)
O=aY+aZ*20
*_i32(a,uint32(O-4))=d
a0=248
*_u8(a,uint32(O-19))=uint8(a0)
c:P= *_i32(a,uint32(c)+56)
Q= *_i32(a,uint32(c)+52)
x= *_i32(a,uint32(b)+108)
a1= *_i32(a,uint32(b)+112)
if a1<=x{goto B
}
*_i32(a,uint32(b)+108)=x+1
a4= *_i32(a,uint32(b)+104)
l=a4+x*20
R=0
*_i32(a,uint32(l)+16)=R
*_i32(a,uint32(l)+12)=R
*_i32(a,uint32(l)+8)=P
*_i32(a,uint32(l)+4)=Q
*_i32(a,uint32(l))=82
C:S= *_i32(a,uint32(c)+52)
y= *_i32(a,uint32(b)+108)
a5= *_i32(a,uint32(b)+112)
if a5<=y{goto D
}
*_i32(a,uint32(b)+108)=y+1
a8= *_i32(a,uint32(b)+104)
r=a8+y*20
U=0
*_i32(a,uint32(r)+16)=U
*_i32(a,uint32(r)+12)=U
*_i32(a,uint32(r)+8)=S
*_i64(a,uint32(r))=77
goto b
y:aC=Fn23055(m,b,167,q,j,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto z
A:aG=int32(*_u8(a,uint32(d)+4))
if aG&16==0{goto c
}
aH= *_i32(a,uint32(f)+356)
if uint32(aH)<=uint32(d){goto E
}
aI= *_i32(a,uint32(f)+348)
if uint32(aI)<=uint32(d){goto F
}
aK= *_i32(a,uint32(f)+352)
if!(uint32(d)<uint32(aK)){aL= *_i32(a,uint32(f)+336)
*_i32(a,uint32(d))=aL
*_i32(a,uint32(f)+336)=d
goto c
}
E:aM= *_i32(a,uint32(f)+528)
if aM!=0{goto G
}
aO= *(*int32)(unsafe.Add(a,_consts[91]))
if aO!=0{goto H
}
I:aW= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[aW].(func(*base.Module,int32))(m,d)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto c
F:aJ= *_i32(a,uint32(f)+344)
*_i32(a,uint32(d))=aJ
*_i32(a,uint32(f)+344)=d
goto c
G:Fn22852(m,f,d)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto c
H:aP= *(*int32)(unsafe.Add(a,_consts[93]))
aQ=m.T0[aP].(func(*base.Module,int32)int32)(m,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=28166848
aT= *(*int32)(unsafe.Add(a,_consts[94]))
*(*int32)(unsafe.Add(a,_consts[94]))=aT-aQ
aU=28166884
aV= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=aV-1
goto I
B:a2=Fn23055(m,b,82,Q,P,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto C
D:T=0
a6=Fn23055(m,b,77,T,S,T)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto b
v:ba=Fn23055(m,b,166,q,j,V)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto w
x:be=int32(*_u8(a,uint32(e)+4))
if be&16==0{goto b
}
bf= *_i32(a,uint32(g)+356)
if uint32(bf)<=uint32(e){goto J
}
bg= *_i32(a,uint32(g)+348)
if uint32(bg)<=uint32(e){goto K
}
bi= *_i32(a,uint32(g)+352)
if!(uint32(e)<uint32(bi)){bj= *_i32(a,uint32(g)+336)
*_i32(a,uint32(e))=bj
*_i32(a,uint32(g)+336)=e
goto b
}
J:bk= *_i32(a,uint32(g)+528)
if bk!=0{goto L
}
bm= *(*int32)(unsafe.Add(a,_consts[91]))
if bm!=0{goto M
}
N:bu= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[bu].(func(*base.Module,int32))(m,e)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto b
K:bh= *_i32(a,uint32(g)+344)
*_i32(a,uint32(e))=bh
*_i32(a,uint32(g)+344)=e
goto b
L:Fn22852(m,g,e)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto b
M:bn= *(*int32)(unsafe.Add(a,_consts[93]))
bo=m.T0[bn].(func(*base.Module,int32)int32)(m,e)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=28166848
br= *(*int32)(unsafe.Add(a,_consts[94]))
*(*int32)(unsafe.Add(a,_consts[94]))=br-bo
bs=28166884
bt= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=bt-1
goto N
}
func Fn24983(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ac,a9,ba,bb,j,ad,b,c,e,B,ae,bc,v,bd,af,i int32
var C,w,ag,be,ah,ai,aj,D,ak,al,E,k,F,o,am,G int32
var an,ao,x,y,ap,aq,bf,ar,bg,bh,bi,H,as,I,bj,at int32
var au,bk,bl,bm,J,bn,K,bo,av,bp,bq,br,bs,bt,bu,bv int32
var bw,aw,ax,bx,ay,by,bz,bA,bB,L,bC,bD,bE,bF,N,O int32
var P,Q,bG,bH,az,aA,bI,aB,aC,bJ,R,aD,aE,l,p,S int32
var bK,aF,aG,aH,aI,aJ,bL,aK,T,z,bM,bN,bO,aL,bP,bQ int32
var bR,bS,q,bT,bU,bV,bW,U,aM,bX,aN,aO,bY,V,aP,aQ int32
var n,r,W,bZ,aR,aS,aT,aU,aV,b0,aW,X,A,b1,b2,b3 int32
var Y,b4,b5,b6,b7,b8,aX,aY,b9,s,t,f,g,h,Z,u int32
var ca,cb,cc,cd,d int32
var aZ,ce,aa,a0,a1,a2,a3,a4,cf,ab,a5,a6,a7,a8 int64
ac=0
a9=m.G0
ba=m.G4
if a9-ba<65536{goto p
}
bb=m.G0
j=bb-16
m.G0=j
ad=0
*_i32(a,uint32(l4))=ad
if l3==ad{Z=l2
u=ac
goto j
}
b=l2
c=l3
e=ac
q:B=1
ae= *_i32(a,uint32(l0)+188)
if ae==0{v=B
goto k
}
bc=int32(*_u8(a,uint32(l1)+28))
if bc&1!=0{v=B
goto k
}
aZ= *_i64(a,uint32(l0)+120)
if aZ<0{v=B
goto k
}
ce= *_i64(a,uint32(l0)+136)
v=base.B2i32(aZ<=ce)
k:bd= *_i32(a,uint32(l1)+24)
switch bd{case 0:goto r
case 1:goto s
case 2:goto t
case 3:goto u
default:d=56
}
b:m.G0=j+16
return d
p:base.Wasm_trap_unreachable()
for{}
j:if u==0{goto v
}
ca= *_i32(a,uint32(l0)+188)
if ca==0{goto w
}
cb=int32(*_u8(a,uint32(l1)+28))
if cb&1!=0{goto x
}
ab= *_i64(a,uint32(l0)+120)
if ab<0{goto y
}
a5= *_i64(a,uint32(l0)+136)
if ab<=a5{d=0
goto b
}
a6=ab-a5
a7=base.I64_extend_i32_u(u)
if a6<a7{goto z
}
a8=a7
A:cc=Fn25019(m,l0,1,Z-u,base.I32_wrap_i64(a8))
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
d=cc
goto b
B:Z=f
u=h
goto j
c:if g!=0{b=f
c=g
e=h
goto q
}
goto B
d:f=s
g=t
h=e
goto c
C: *_i32(a,uint32(l1)+24)=3
s=P
t=O
goto d
n:Fn25153(m,l1)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i32(a,uint32(l1)+24)=0
s=aX
t=aY
goto d
u:bR= *_i32(a,uint32(l1)+20)
bS= *_i32(a,uint32(l1)+4)
q=bR-bS
if uint32(q)<=uint32(c){goto D
}
b6=Fn25394(m,l1,b,c)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6!=0{goto E
}
b8= *_i32(a,uint32(l4))
*_i32(a,uint32(l4))=b8+c
s=b+c
t=0
goto d
t:bC= *_i32(a,uint32(l1)+4)
bD=Fn25394(m,l1,b,1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD!=0{goto F
}
bF= *_i32(a,uint32(l4))
N=1
*_i32(a,uint32(l4))=bF+N
O=c-N
P=b+N
if bC==2{s=P
t=O
goto d
}
Q= *_i32(a,uint32(l1))
bG=int32(*_u8(a,uint32(Q)+2))
bH=int32(*_u8(a,uint32(Q)+3))
az=bG<<8|bH
*_i32(a,uint32(l1)+20)=az+4
if az!=0{goto C
}
aA= *_i32(a,uint32(l0)+344)
if aA!=0{goto G
}
bI= *_i32(a,uint32(l0)+336)
aB=bI
aC=292
H:bJ= *_i32(a,uint32(aC+l0))
R=j+8
aD=0
aE=16398
*_u16(a,uint32(R)+4)=uint16(aD)
if l0==0{goto f
}
l= *_i32(a,uint32(l0)+20)
if l==0{goto f
}
p=int32(*_u16(a,uint32(l)+84))
if p==0{goto I
}
S=p<<1
J:bK=int32(*_u16(a,uint32(S+(l+84))))
if aE==bK{goto f
}
aF=S-2
if aF!=0{S=aF
goto J
}
if 14<uint32(p){goto f
}
aG=p
K:aH=1
*_u16(a,uint32(l+aG<<(uint(aH)%32))+86)=uint16(aE)
*_i32(a,uint32(R))=l
aI=p+aH
*_u16(a,uint32(l)+84)=uint16(aI)
*_u16(a,uint32(R)+4)=uint16(aI)
f:aJ=m.T0[aB].(func(*base.Module,int32,int32,int32,int32)int32)(m,Q,1,4,bJ)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
aK=j+8
T=int32(*_u16(a,uint32(aK)+4))
if T==0{goto g
}
z= *_i32(a,uint32(aK))
if z==0{goto g
}
bM= *_i32(a,uint32(z))
if bM!=764702{goto g
}
bN=int32(*_u16(a,uint32(z)+84))
if uint32(bN)<uint32(T){goto g
}
bO=T-1
*_u16(a,uint32(z)+84)=uint16(bO)
g:if aJ==4{aX=P
aY=O
goto n
}
if aJ!=268435457{goto L
}
aL=9237376
M:Fn24486(m,l0,aL,0)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn25153(m,l1)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i32(a,uint32(l1)+24)=0
d=23
goto b
s:K=int32(*_u8(a,uint32(b)))
bo=int32(*_u8(a,uint32(l0+2112+int32(uint32(K)>>3))))
if int32(uint32(bo)>>(uint(K&7)%32))&1==0{goto N
}
*_i32(a,uint32(l1)+16)=K
bz=Fn25394(m,l1,b,1)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz!=0{goto O
}
*_i32(a,uint32(l1)+24)=2
bB= *_i32(a,uint32(l4))
L=1
*_i32(a,uint32(l4))=bB+L
s=b+L
t=c-L
goto d
r:af=0
i=af
C=af
P:w=b+i
ag=int32(*_u8(a,uint32(w)))
if ag==36{goto Q
}
if v^1|base.B2i32(ag!=82)!=0{goto l
}
be=int32(*_u8(a,uint32(l0)+1058))
if be==11{goto l
}
ah=9437753
ai=5
aj=c+C
if uint32(ai)<=uint32(aj){goto R
}
D=aj
S:if D==0{goto T
}
ak=int32(*_u8(a,uint32(w)))
if ak==0{goto U
}
al=1
E=w+al
k=ah
F=D-al
o=ak
V:am=int32(*_u8(a,uint32(k)))
if o!=am{x=k
y=o
goto m
}
if am==0{x=k
y=o
goto m
}
if F==0{x=k
y=o
goto m
}
G=1
an=k+G
ao=int32(*_u8(a,uint32(E)))
if ao!=0{E=E+G
k=an
F=F-G
o=ao
goto V
}
x=an
y=0
m:ap=x
aq=y
W:bf=int32(*_u8(a,uint32(ap)))
ar=aq-bf
X:if ar!=0{goto l
}
*_i32(a,uint32(l1)+24)=0
bg=int32(*_u8(a,uint32(l1)+28))
bh=bg|1
*_u8(a,uint32(l1)+28)=uint8(bh)
Z=w
u=i+e
goto j
Q:I=b+i
if 0-e==i{goto e
}
if ae==0{goto e
}
bj=int32(*_u8(a,uint32(l1)+28))
if bj&1!=0{goto e
}
aa= *_i64(a,uint32(l0)+120)
if aa<0{goto e
}
a0= *_i64(a,uint32(l0)+136)
if aa<=a0{goto e
}
at=i+e
a1=aa-a0
a2=base.I64_extend_i32_u(at)
if a1<a2{goto Y
}
a3=a2
Z:au=Fn25019(m,l0,1,I-at,base.I32_wrap_i64(a3))
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if au!=0{d=au
goto b
}
e:bl=Fn25394(m,l1,I,1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl!=0{goto aa
}
J=1
*_i32(a,uint32(l1)+24)=J
bn= *_i32(a,uint32(l4))
*_i32(a,uint32(l4))=bn+J
f=I+J
g=i^ -1+c
h=0
goto c
ab:f=b+c
g=0
h=c+e
goto c
l:bi= *_i32(a,uint32(l4))
H=1
*_i32(a,uint32(l4))=bi+H
as=i+H
if c!=as{i=as
C=C-H
goto P
}
goto ab
R:D=ai
goto S
T:ar=0
goto X
U:ap=ah
aq=0
goto W
Y:a3=a1
goto Z
a:return 0
aa:d=27
goto b
N:av=0
*_i32(a,uint32(l1)+24)=av
bp= *_i32(a,uint32(l4))
if bp==av{goto ac
}
ay=1
ad:Fn25153(m,l1)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
f=b
g=c
h=ay
goto c
ac:bq= *_i32(a,uint32(l1))
br= *_i32(a,uint32(l0)+188)
if br==0{goto ae
}
bt=int32(*_u8(a,uint32(l1)+28))
if bt&1!=0{goto af
}
a4= *_i64(a,uint32(l0)+120)
if a4<0{goto ag
}
cf= *_i64(a,uint32(l0)+136)
if a4<=cf{goto ah
}
aw=1
ax=Fn25019(m,l0,aw,bq,aw)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if ax!=0{d=ax
goto b
}
ay=e
goto ad
ae:Fn25153(m,l1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
f=b
g=c
h=e
goto c
af:Fn25153(m,l1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
f=b
g=c
h=e
goto c
ag:Fn25153(m,l1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
f=b
g=c
h=e
goto c
ah:Fn25153(m,l1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
f=b
g=c
h=e
goto c
O:d=27
goto b
F:d=27
goto b
G:aB=aA
aC=928
goto H
I:aG=aD
goto K
L:aL=9147689
goto M
ai:aX=b+q
aY=c-q
goto n
D:bT=Fn25394(m,l1,b,q)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT!=0{goto aj
}
bV= *_i32(a,uint32(l4))
*_i32(a,uint32(l4))=bV+q
bW= *_i32(a,uint32(l1))
U= *_i32(a,uint32(l1)+20)
if U==0{Y=9448235
goto o
}
aM= *_i32(a,uint32(l0)+344)
if aM==0{goto ak
}
aN=928
aO=aM
al:bY= *_i32(a,uint32(l0+aN))
V=j+8
aP=0
aQ=16398
*_u16(a,uint32(V)+4)=uint16(aP)
if l0==0{goto h
}
n= *_i32(a,uint32(l0)+20)
if n==0{goto h
}
r=int32(*_u16(a,uint32(n)+84))
if r==0{goto am
}
W=r<<1
an:bZ=int32(*_u16(a,uint32(W+(n+84))))
if aQ==bZ{goto h
}
aR=W-2
if aR!=0{W=aR
goto an
}
if 14<uint32(r){goto h
}
aS=r
ao:aT=1
*_u16(a,uint32(n+aS<<(uint(aT)%32))+86)=uint16(aQ)
*_i32(a,uint32(V))=n
aU=r+aT
*_u16(a,uint32(n)+84)=uint16(aU)
*_u16(a,uint32(V)+4)=uint16(aU)
h:aV=m.T0[aO].(func(*base.Module,int32,int32,int32,int32)int32)(m,bW,1,U,bY)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
aW=j+8
X=int32(*_u16(a,uint32(aW)+4))
if X==0{goto i
}
A= *_i32(a,uint32(aW))
if A==0{goto i
}
b1= *_i32(a,uint32(A))
if b1!=764702{goto i
}
b2=int32(*_u16(a,uint32(A)+84))
if uint32(b2)<uint32(X){goto i
}
b3=X-1
*_u16(a,uint32(A)+84)=uint16(b3)
i:if aV==268435457{Y=9237376
goto o
}
if U==aV{goto ai
}
Y=9147689
o:Fn24486(m,l0,Y,0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn25153(m,l1)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
*_i32(a,uint32(l1)+24)=0
d=23
goto b
aj:d=27
goto b
ak:bX= *_i32(a,uint32(l0)+336)
aN=292
aO=bX
goto al
am:aS=aP
goto ao
E:d=27
goto b
v:d=0
goto b
w:d=0
goto b
x:d=0
goto b
y:d=0
goto b
z:a8=a6
goto A
}
func Fn27019(m*base.Module,l0 int32){a:=m.M
var q,r,cg,s,t,ch,b0,u,v,ci,w,x,cj,y,z,ck int32
var A,B,cl,C,D,cm,E,F,cn,G,H,co,I,J,cp,K int32
var L,cq,N,O,cr,P,Q,cs,b1,R,S,ct,T,U,cu,b2 int32
var V,W,cv,X,Y,cw,Z,aa,cx,ab,ac,cy,ad,ae,cz,af int32
var ag,cA,ah,ai,cB,aj,ak,cC,al,am,cD,an,ao,cE,ap,aq int32
var cF,ar,as,cG,l,at,au,av,cH,aw,ax,cI,ay,az,cJ,aA int32
var aB,cK,aC,aD,cL,aE,aF,cM,aG,aH,cN,b3,aI,aJ,cO,aK int32
var aL,cP,b4,aM,aN,cQ,b5,aO,aP,cR,aQ,aR,cS,aS,aT,cT int32
var aU,aV,cU,b6,n,b,b7,d,e,b8,b9,h,ca,o,c,cb int32
var f,g,cc,cd,i,aW,aX,cV,aY,aZ,cW,a0,a1,cX,a2,a3 int32
var cY,a4,a5,cZ,a6,a7,c0,a8,a9,c1,ba,bb,c2,bc,bd,c3 int32
var be,bf,c4,bg,bh,c5,j,k,bi,bj,c6,bk,bl,c7,bm,bn int32
var c8,bo,bp,c9,bq,br,da,bs,bt,db,bu,bv,dc,bw,bx,dd int32
var by,bz,de,p,bA,bB,df,bC,bD,dg,bE,bF,dh,bG,bH,di int32
var ce,cf,bI,bJ,dj,bK,bL,dk,bM,bN,dl,bO,bP,dm,bQ,bR int32
var dn,bS,bT,do,bU,bV,dp,bW,bX,dq,bY,bZ,dr int32
q=65
r=l0+4
for{if q!=0{cg=0
*_u16(a,uint32(r))=uint16(cg)
q=q-1
r=r+6
continue
}
break
break
}
s=90
t=l0+394
for{if s!=0{ch=0
*_u16(a,uint32(t))=uint16(ch)
s=s-1
t=t+6
continue
}
break
break
}
b0=6
u=b0
v=l0+934
for{if u!=0{ci=0
*_u16(a,uint32(v))=uint16(ci)
u=u-1
v=v+b0
continue
}
break
break
}
w=4
x=l0+976
for{if w!=0{cj=0
*_u16(a,uint32(x))=uint16(cj)
w=w-1
x=x+12
continue
}
break
break
}
y=4
z=l0+1026
for{if y!=0{ck=0
*_u16(a,uint32(z))=uint16(ck)
y=y-1
z=z+14
continue
}
break
break
}
A=4
B=l0+1084
for{if A!=0{cl=0
*_u16(a,uint32(B))=uint16(cl)
A=A-1
B=B+16
continue
}
break
break
}
C=4
D=l0+1150
for{if C!=0{cm=0
*_u16(a,uint32(D))=uint16(cm)
C=C-1
D=D+18
continue
}
break
break
}
E=4
F=l0+1224
for{if E!=0{cn=0
*_u16(a,uint32(F))=uint16(cn)
E=E-1
F=F+20
continue
}
break
break
}
G=4
H=l0+1306
for{if G!=0{co=0
*_u16(a,uint32(H))=uint16(co)
G=G-1
H=H+22
continue
}
break
break
}
I=4
J=l0+1396
for{if I!=0{cp=0
*_u16(a,uint32(J))=uint16(cp)
I=I-1
J=J+24
continue
}
break
break
}
K=40
L=l0+1476
for{if K!=0{cq=0
*_u16(a,uint32(L))=uint16(cq)
K=K-1
L=L+8
continue
}
break
break
}
N=420
O=l0+1798
for{if N!=0{cr=0
*_u16(a,uint32(O))=uint16(cr)
N=N-1
O=O+10
continue
}
break
break
}
P=210
Q=l0+5998
for{if P!=0{cs=0
*_u16(a,uint32(Q))=uint16(cs)
P=P-1
Q=Q+10
continue
}
break
break
}
b1=6
R=b1
S=l0+8094
for{if R!=0{ct=0
*_u16(a,uint32(S))=uint16(ct)
R=R-1
S=S+b1
continue
}
break
break
}
T=2
U=l0+8130
for{if T!=0{cu=0
*_u16(a,uint32(U))=uint16(cu)
T=T-1
U=U+6
continue
}
break
break
}
b2=6
V=b2
W=l0+8142
for{if V!=0{cv=0
*_u16(a,uint32(W))=uint16(cv)
V=V-1
W=W+b2
continue
}
break
break
}
X=3
Y=l0+8178
for{if X!=0{cw=0
*_u16(a,uint32(Y))=uint16(cw)
X=X-1
Y=Y+6
continue
}
break
break
}
Z=8
aa=l0- -8192+16
for{if Z!=0{cx=0
*_u16(a,uint32(aa))=uint16(cx)
Z=Z-1
aa=aa+18
continue
}
break
break
}
ab=22
ac=l0+8340
for{if ab!=0{cy=0
*_u16(a,uint32(ac))=uint16(cy)
ab=ab-1
ac=ac+6
continue
}
break
break
}
ad=22
ae=l0+8500
for{if ad!=0{cz=0
*_u16(a,uint32(ae))=uint16(cz)
ad=ad-1
ae=ae+34
continue
}
break
break
}
af=4
ag=l0+9220
for{if af!=0{cA=0
*_u16(a,uint32(ag))=uint16(cA)
af=af-1
ag=ag+6
continue
}
break
break
}
ah=22
ai=l0+9244
for{if ah!=0{cB=0
*_u16(a,uint32(ai))=uint16(cB)
ah=ah-1
ai=ai+6
continue
}
break
break
}
aj=4
ak=l0+9380
for{if aj!=0{cC=0
*_u16(a,uint32(ak))=uint16(cC)
aj=aj-1
ak=ak+10
continue
}
break
break
}
al=22
am=l0+9418
for{if al!=0{cD=0
*_u16(a,uint32(am))=uint16(cD)
al=al-1
am=am+8
continue
}
break
break
}
an=22
ao=l0+9592
for{if an!=0{cE=0
*_u16(a,uint32(ao))=uint16(cE)
an=an-1
ao=ao+6
continue
}
break
break
}
ap=7
aq=l0+9734
for{if ap!=0{cF=0
*_u16(a,uint32(aq))=uint16(cF)
ap=ap-1
aq=aq+16
continue
}
break
break
}
ar=7
as=l0+9846
for{if ar!=0{cG=0
*_u16(a,uint32(as))=uint16(cG)
ar=ar-1
as=as+16
continue
}
break
break
}
l= -630
at=0
for{if l==0{break
}
ce=l0+l
cf=at+2
bI=5
bJ=ce+10574+cf<<1
for{if bI!=0{dj=0
*_u16(a,uint32(bJ))=uint16(dj)
bI=bI-1
bJ=bJ+18
continue
}
break
break
}
bK=5
bL=ce+11204+cf<<1
for{if bK!=0{dk=0
*_u16(a,uint32(bL))=uint16(dk)
bK=bK-1
bL=bL+18
continue
}
break
break
}
l=l+90
at=at+1
continue
break
}
au=21
av=l0+11208
for{if au!=0{cH=0
*_u16(a,uint32(av))=uint16(cH)
au=au-1
av=av+6
continue
}
break
break
}
aw=2
ax=l0+11334
for{if aw!=0{cI=0
*_u16(a,uint32(ax))=uint16(cI)
aw=aw-1
ax=ax+6
continue
}
break
break
}
ay=5
az=l0+11346
for{if ay!=0{cJ=0
*_u16(a,uint32(az))=uint16(cJ)
ay=ay-1
az=az+6
continue
}
break
break
}
aA=18
aB=l0+11376
for{if aA!=0{cK=0
*_u16(a,uint32(aB))=uint16(cK)
aA=aA-1
aB=aB+6
continue
}
break
break
}
aC=5
aD=l0+11484
for{if aC!=0{cL=0
*_u16(a,uint32(aD))=uint16(cL)
aC=aC-1
aD=aD+6
continue
}
break
break
}
aE=9
aF=l0+11514
for{if aE!=0{cM=0
*_u16(a,uint32(aF))=uint16(cM)
aE=aE-1
aF=aF+6
continue
}
break
break
}
aG=9
aH=l0+11568
for{if aG!=0{cN=0
*_u16(a,uint32(aH))=uint16(cN)
aG=aG-1
aH=aH+6
continue
}
break
break
}
b3=6
aI=b3
aJ=l0+11622
for{if aI!=0{cO=0
*_u16(a,uint32(aJ))=uint16(cO)
aI=aI-1
aJ=aJ+b3
continue
}
break
break
}
aK=21
aL=l0+11658
for{if aK!=0{cP=0
*_u16(a,uint32(aL))=uint16(cP)
aK=aK-1
aL=aL+6
continue
}
break
break
}
b4=6
aM=b4
aN=l0+11784
for{if aM!=0{cQ=0
*_u16(a,uint32(aN))=uint16(cQ)
aM=aM-1
aN=aN+b4
continue
}
break
break
}
b5=6
aO=b5
aP=l0+11820
for{if aO!=0{cR=0
*_u16(a,uint32(aP))=uint16(cR)
aO=aO-1
aP=aP+b5
continue
}
break
break
}
aQ=3
aR=l0+11856
for{if aQ!=0{cS=0
*_u16(a,uint32(aR))=uint16(cS)
aQ=aQ-1
aR=aR+6
continue
}
break
break
}
aS=3
aT=l0+11874
for{if aS!=0{cT=0
*_u16(a,uint32(aT))=uint16(cT)
aS=aS-1
aT=aT+6
continue
}
break
break
}
aU=4
aV=l0+11892
for{if aU!=0{cU=0
*_u16(a,uint32(aV))=uint16(cU)
aU=aU-1
aV=aV+6
continue
}
break
break
}
b6=l0+11912
Fn27020(m,b6,1,5,4)
a=m.M
n=0
for{if n==276{break
}
b=b6+n
b7=10
d=1
Fn27020(m,b+b7,d,12,11)
a=m.M
e=2
b8=5
b9=4
Fn27020(m,b+34,e,b8,b9)
a=m.M
Fn27020(m,b+54,d,b8,b9)
a=m.M
h=3
Fn27020(m,b- -64,d,h,e)
a=m.M
Fn27020(m,b+70,d,h,e)
a=m.M
Fn27020(m,b+76,d,h,e)
a=m.M
Fn27020(m,b+82,d,h,e)
a=m.M
Fn27020(m,b+88,b7,h,e)
a=m.M
n=n+138
continue
break
}
ca=l0+12198
Fn27020(m,ca,1,5,4)
a=m.M
o=0
for{if o==276{break
}
c=ca+o
cb=10
f=1
Fn27020(m,c+cb,f,12,11)
a=m.M
g=2
cc=5
cd=4
Fn27020(m,c+34,g,cc,cd)
a=m.M
Fn27020(m,c+54,f,cc,cd)
a=m.M
i=3
Fn27020(m,c- -64,f,i,g)
a=m.M
Fn27020(m,c+70,f,i,g)
a=m.M
Fn27020(m,c+76,f,i,g)
a=m.M
Fn27020(m,c+82,f,i,g)
a=m.M
Fn27020(m,c+88,cb,i,g)
a=m.M
o=o+138
continue
break
}
aW=1
aX=l0+12488
for{if aW!=0{cV=0
*_u16(a,uint32(aX))=uint16(cV)
aW=aW-1
aX=aX+6
continue
}
break
break
}
aY=3
aZ=l0+12494
for{if aY!=0{cW=0
*_u16(a,uint32(aZ))=uint16(cW)
aY=aY-1
aZ=aZ+6
continue
}
break
break
}
a0=3
a1=l0+12524
for{if a0!=0{cX=0
*_u16(a,uint32(a1))=uint16(cX)
a0=a0-1
a1=a1+18
continue
}
break
break
}
a2=22
a3=l0+12566
for{if a2!=0{cY=0
*_u16(a,uint32(a3))=uint16(cY)
a2=a2-1
a3=a3+6
continue
}
break
break
}
a4=1
a5=l0+12704
for{if a4!=0{cZ=0
*_u16(a,uint32(a5))=uint16(cZ)
a4=a4-1
a5=a5+12
continue
}
break
break
}
a6=1
a7=l0+12712
for{if a6!=0{c0=0
*_u16(a,uint32(a7))=uint16(c0)
a6=a6-1
a7=a7+8
continue
}
break
break
}
a8=1
a9=l0+12718
for{if a8!=0{c1=0
*_u16(a,uint32(a9))=uint16(c1)
a8=a8-1
a9=a9+6
continue
}
break
break
}
ba=1
bb=l0+12724
for{if ba!=0{c2=0
*_u16(a,uint32(bb))=uint16(c2)
ba=ba-1
bb=bb+6
continue
}
break
break
}
bc=4
bd=l0+12752
for{if bc!=0{c3=0
*_u16(a,uint32(bd))=uint16(c3)
bc=bc-1
bd=bd+28
continue
}
break
break
}
be=13
bf=l0+12864
for{if be!=0{c4=0
*_u16(a,uint32(bf))=uint16(c4)
be=be-1
bf=bf+30
continue
}
break
break
}
bg=13
bh=l0+13256
for{if bg!=0{c5=0
*_u16(a,uint32(bh))=uint16(c5)
bg=bg-1
bh=bh+30
continue
}
break
break
}
j=0
k=l0+13618
for{if j==20{break
}
if uint32(j)<=3{bC=1
bD=k+8
for{if bC!=0{dg=0
*_u16(a,uint32(bD))=uint16(dg)
bC=bC-1
bD=bD+22
continue
}
break
break
}
}else{if uint32(j)<=15{bE=1
bF=k+20
for{if bE!=0{dh=0
*_u16(a,uint32(bF))=uint16(dh)
bE=bE-1
bF=bF+22
continue
}
break
break
}
}else{bG=1
bH=k+16
for{if bG!=0{di=0
*_u16(a,uint32(bH))=uint16(di)
bG=bG-1
bH=bH+22
continue
}
break
break
}
}
}
j=j+1
k=k+22
continue
break
}
bi=16
bj=l0+14064
for{if bi!=0{c6=0
*_u16(a,uint32(bj))=uint16(c6)
bi=bi-1
bj=bj+8
continue
}
break
break
}
bk=25
bl=l0+14212
for{if bk!=0{c7=0
*_u16(a,uint32(bl))=uint16(c7)
bk=bk-1
bl=bl+28
continue
}
break
break
}
bm=8
bn=l0+14900
for{if bm!=0{c8=0
*_u16(a,uint32(bn))=uint16(c8)
bm=bm-1
bn=bn+16
continue
}
break
break
}
bo=3
bp=l0+15018
for{if bo!=0{c9=0
*_u16(a,uint32(bp))=uint16(c9)
bo=bo-1
bp=bp+8
continue
}
break
break
}
bq=3
br=l0+15044
for{if bq!=0{da=0
*_u16(a,uint32(br))=uint16(da)
bq=bq-1
br=br+8
continue
}
break
break
}
bs=3
bt=l0+15068
for{if bs!=0{db=0
*_u16(a,uint32(bt))=uint16(db)
bs=bs-1
bt=bt+8
continue
}
break
break
}
bu=3
bv=l0+15092
for{if bu!=0{dc=0
*_u16(a,uint32(bv))=uint16(dc)
bu=bu-1
bv=bv+8
continue
}
break
break
}
bw=1
bx=l0+15118
for{if bw!=0{dd=0
*_u16(a,uint32(bx))=uint16(dd)
bw=bw-1
bx=bx+10
continue
}
break
break
}
by=1
bz=l0+15168
for{if by!=0{de=0
*_u16(a,uint32(bz))=uint16(de)
by=by-1
bz=bz+10
continue
}
break
break
}
p=0
for{if p==40{break
}
bA=1
bB=p+(l0+15120)+8
for{if bA!=0{df=0
*_u16(a,uint32(bB))=uint16(df)
bA=bA-1
bB=bB+10
continue
}
break
break
}
p=p+10
continue
break
}
bM=52
bN=l0+16952
for{if bM!=0{dl=0
*_u16(a,uint32(bN))=uint16(dl)
bM=bM-1
bN=bN+34
continue
}
break
break
}
bO=52
bP=l0+18716
for{if bO!=0{dm=0
*_u16(a,uint32(bP))=uint16(dm)
bO=bO-1
bP=bP+34
continue
}
break
break
}
bQ=4
bR=l0+20642
for{if bQ!=0{dn=0
*_u16(a,uint32(bR))=uint16(dn)
bQ=bQ-1
bR=bR+34
continue
}
break
break
}
bS=4
bT=l0+20770
for{if bS!=0{do=0
*_u16(a,uint32(bT))=uint16(do)
bS=bS-1
bT=bT+34
continue
}
break
break
}
bU=4
bV=l0+20886
for{if bU!=0{dp=0
*_u16(a,uint32(bV))=uint16(dp)
bU=bU-1
bV=bV+34
continue
}
break
break
}
bW=1
bX=l0+21034
for{if bW!=0{dq=0
*_u16(a,uint32(bX))=uint16(dq)
bW=bW-1
bX=bX+18
continue
}
break
break
}
bY=6
bZ=l0+21068
for{if bY!=0{dr=0
*_u16(a,uint32(bZ))=uint16(dr)
bY=bY-1
bZ=bZ+34
continue
}
break
break
}
return
}
func Fn29483(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32)int64{a:=m.M
var b,p,q,av,r,s,aw,t,u,bB,bC,ax,v,w,x,ay int64
var y,z,bD,bE,az,A,B,aA,C,D,aB,h,aC int64
var bF,c,E,bG,bH,bI,aD,aE,bJ,F,G,aF,aG,H,I,aH int32
var bK,aI,aJ,aK,aL,aM,aN,aO,bL,bM,J,K,L,N,O,aP int32
var i,P,j,aQ,bN,bO,aR,aS,bP,aT,aU,aV,aW,Q,aX,aY int32
var aZ,a0,bQ,R,S,T,U,V,W,k,a1,bR,bS,a2,a3,a4 int32
var a5,a6,a7,X,Y,Z,aa,l,n,a8,a9,bT,ba,bb,bc,bd int32
var ab,ac,ad,ae,af,d,bU,bV,be,bf,bg,bW,bh,bi,bj,bk int32
var bl,ag,ah,ai,e,aj,bm,bn,bo,ak,al,am,an,ao,f,bX int32
var bY,bp,bq,br,bZ,ap,bs,bt,bu,bv,aq,ar,as,at,au,bw int32
var o,g,b0,b1,bx,by,bz,bA,b2,b3,b4 int32
b=0
bF=m.G0
c=bF-16
m.G0=c
E=c+8
bG= *_i32(a,uint32(l12))
if bG==0{goto e
}
bI= *_i32(a,uint32(l12)+4)
aD= *_i32(a,uint32(l11))
*_i32(a,uint32(E))=aD
aE=0
if bI==aE{F=aE
goto c
}
bJ= *_i32(a,uint32(l11)+4)
F=128-(aD+bJ)
c: *_i32(a,uint32(E)+4)=F
if l6!=0{goto f
}
n=c+8
a8=0
a9= *_i32(a,uint32(l12)+4)
bT= *_i32(a,uint32(l12))
if a8<bT{goto g
}
bh=0
if a9<=bh{goto h
}
aj=0
if aj<l2{goto i
}
bm=aj
j:bn=0
if bn<l1{goto k
}
bo=bn
l:ak=l0
al=l4
am=aj
an=l9
A=b
m:if am==bm{h=A
goto a
}
ao=an
f=0
B=A
n:if bo!=f{goto o
}
ak=ak+l3
al=al+l5
am=am+1
an=l10<<2+an
A=B
goto m
e: *_i32(a,uint32(E))=0
bH= *_i32(a,uint32(l11)+4)
F=128-bH
goto c
d:m.G0=c+16
return aC
f:G=c+8
aF=0
aG=1
H=l4<<(uint(aG)%32)
I=l0<<(uint(aG)%32)
aH= *_i32(a,uint32(l12)+4)
bK= *_i32(a,uint32(l12))
if aF<bK{goto p
}
aT=0
if aH<=aT{goto q
}
aU=l9
aV=l10
aW=4
r:Q=0
if Q<l2{goto s
}
aX=Q
t:aY=0
if aY<l1{goto u
}
aZ=aY
v:a0=1
bQ= *_i32(a,uint32(G+aW))
R=I
S=H
T=aU
r=b
U=Q
w:if aX==U{v=r
goto b
}
V=aZ
W=T
k=0
s=r
x:if V!=0{goto y
}
R=R+l3<<(uint(a0)%32)
S=S+l5<<(uint(a0)%32)
T=T+aV<<2
r=s
U=U+1
goto w
b:aC=v
goto d
q:a3=0
if a3<l2{goto z
}
a4=a3
A:a5=0
if a5<l1{goto B
}
a6=a5
C:a7=1
X=I
Y=H
Z=aT
t=b
D:if Z==a4{v=t
goto b
}
aa=a6
l=0
u=t
E:if aa!=0{goto F
}
X=X+l3<<(uint(a7)%32)
Y=Y+l5<<(uint(a7)%32)
Z=Z+1
t=u
goto D
p:aI=0
if aH<=aI{aU=l7
aV=l8
aW=aI
goto r
}
aJ=0
if aJ<l2{goto G
}
aK=aJ
H:aL=0
if aL<l1{goto I
}
aM=aL
J:aN=2
aO=1
bL= *_i32(a,uint32(G)+4)
bM= *_i32(a,uint32(G))
J=I
K=H
L=aF
N=l7
O=l9
p=b
K:if L==aK{v=p
goto b
}
aP=0
i=aP
P=aM
j=aP
q=p
L:if P!=0{goto M
}
J=J+l3<<(uint(aO)%32)
K=K+l5<<(uint(aO)%32)
L=L+1
N=N+l8<<(uint(aN)%32)
O=O+l10<<(uint(aN)%32)
p=q
goto K
G:aK=l2
goto H
I:aM=l1
goto J
M:aQ=int32(*_u16(a,uint32(i+K)))
bN=int32(*_u16(a,uint32(J+i)))
bO= *_i32(a,uint32(N+j))
aR=4
aS=aQ<<(uint(aR)%32)
bP= *_i32(a,uint32(O+j))
av=base.I64_extend_i32_s(aQ-bN+((bO-aS)*bM+(bP-aS)*bL+1024)>>11)
i=i+2
P=P-1
j=j+aR
q=q+av*av
goto L
s:aX=l2
goto t
u:aZ=l1
goto v
y:a1=int32(*_u16(a,uint32(S+k)))
bR=int32(*_u16(a,uint32(R+k)))
bS= *_i32(a,uint32(W))
a2=4
aw=base.I64_extend_i32_s(a1-bR+((bS-a1<<(uint(a2)%32))*bQ+1024)>>11)
V=V-1
W=W+a2
k=k+2
s=s+aw*aw
goto x
z:a4=l2
goto A
B:a6=l1
goto C
F:bB=int64(*_u16(a,uint32(Y+l)))
bC=int64(*_u16(a,uint32(X+l)))
ax=bB-bC
aa=aa-1
l=l+2
u=u+ax*ax
goto E
a:aC=h
goto d
N:ap=0
if ap<l2{goto O
}
bs=ap
P:bt=0
if bt<l1{goto Q
}
bu=bt
R:bv=2
aq=l0
ar=l4
as=ap
at=l7
au=l9
C=b
S:if as==bs{h=C
goto a
}
bw=0
o=bw
g=bw
D=C
T:if bu!=g{goto U
}
aq=aq+l3
ar=ar+l5
as=as+1
at=at+l8<<(uint(bv)%32)
au=au+l10<<(uint(bv)%32)
C=D
goto S
g:if 0<a9{goto N
}
ba=0
if ba<l2{goto V
}
bb=ba
W:bc=0
if bc<l1{goto X
}
bd=bc
Y:ab=l0
ac=l4
ad=l7
ae=a8
w=b
Z:if bb==ae{h=w
goto a
}
af=ad
d=0
x=w
aa:if bd!=d{goto ab
}
ab=ab+l3
ac=ac+l5
ad=l8<<2+ad
ae=ae+1
w=x
goto Z
V:bb=l2
goto W
X:bd=l1
goto Y
ab:bU= *_i32(a,uint32(n))
bV= *_i32(a,uint32(af))
be=int32(*_u8(a,uint32(ac+d)))
bf=4
bg=11
bW=int32(*_u8(a,uint32(ab+d)))
ay=base.I64_extend_i32_s((bU*(bV-be<<(uint(bf)%32))+be<<(uint(bg)%32)+1024)>>(uint(bg)%32)-bW)
af=af+bf
d=d+1
x=x+ay*ay
goto aa
h:bi=0
if bi<l2{goto ac
}
bj=bi
ad:bk=0
if bk<l1{goto ae
}
bl=bk
af:ag=l0
ah=l4
ai=bh
y=b
ag:if ai==bj{h=y
goto a
}
e=0
z=y
ah:if bl!=e{goto ai
}
ag=ag+l3
ah=ah+l5
ai=ai+1
y=z
goto ag
ac:bj=l2
goto ad
ae:bl=l1
goto af
ai:bD=int64(*_u8(a,uint32(ah+e)))
bE=int64(*_u8(a,uint32(ag+e)))
az=bD-bE
e=e+1
z=z+az*az
goto ah
i:bm=l2
goto j
k:bo=l1
goto l
o:bX= *_i32(a,uint32(n)+4)
bY= *_i32(a,uint32(ao))
bp=int32(*_u8(a,uint32(al+f)))
bq=4
br=11
bZ=int32(*_u8(a,uint32(ak+f)))
aA=base.I64_extend_i32_s((bX*(bY-bp<<(uint(bq)%32))+bp<<(uint(br)%32)+1024)>>(uint(br)%32)-bZ)
ao=ao+bq
f=f+1
B=B+aA*aA
goto n
O:bs=l2
goto P
Q:bu=l1
goto R
U:b0= *_i32(a,uint32(n))
b1= *_i32(a,uint32(o+at))
bx=int32(*_u8(a,uint32(ar+g)))
by=4
bz=bx<<(uint(by)%32)
bA=11
b2= *_i32(a,uint32(n)+4)
b3= *_i32(a,uint32(o+au))
b4=int32(*_u8(a,uint32(aq+g)))
aB=base.I64_extend_i32_s((b0*(b1-bz)+bx<<(uint(bA)%32)+b2*(b3-bz)+1024)>>(uint(bA)%32)-b4)
o=o+by
g=g+1
D=D+aB*aB
goto T
}
func Fn31452(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var bI,h,bJ,aF,b,r,ab,f,g,aG,aH,bK,aI,aJ,aK,aL int32
var C,aM,aN,aO,aP,aQ,aR,aS,s,D,e,E,t,ac,ad,ae int32
var bL,bM,aT,bN,bO,aU,aV,bP,aW,aX,aY,af,F,bQ,u,k int32
var bR,ag,G,aZ,a0,a1,v,a2,H,a3,a4,bS,a5,a6,a7,bT int32
var bU,ah,ai,bV,I,a8,bW,o,J,bX,bY,K,a9,aj,bZ,b0 int32
var ak,ba,b1,L,al,bb,am,bc,an,b2,bd,be,bf,b3,ao,ap int32
var aq,p,q,ar,w,b4,N,bg,as,b5,O,b6,bh,b7,c,i int32
var l,P,x,at,au,bi,av,aw,bj,bk,Q,bl,bm,bn,bo,bp int32
var b8,b9,ca,bq,br,R,S,ax,ay,T,y,cb,z,bs,cc,U int32
var bt,az,cd,V,ce,bu,cf,d,j,n,W,A,aA,aB,bv,aC int32
var aD,bw,bx,X,by,bz,bA,bB,bC,cg,ch,ci,bD,bE,Y,Z int32
var aE,cj,aa,bF,ck,bG,B,cl,cm,cn,bH int32
_=bK
bI=m.G0
h=bI-528
m.G0=h
*_i32(a,uint32(h)+12)=l2
*_i32(a,uint32(h)+8)=l1
*_i32(a,uint32(h)+4)=l4
*_i32(a,uint32(h))=l3
bJ= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(h)+16)=bJ
aF= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(h)+20)=aF
b=h
r=l2
ab=l3
f=l4
g=aF
m:aG= *_i32(a,uint32(l0)+4)
aH=0-aG
bK=base.B2i32(g<f)
if g<f{goto n
}
aI=f
o:if aH&aI<=r{goto p
}
q: *_i32(a,uint32(b)+36)=g
aK= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+32)=aK
aL=r+g
C=1
*_i32(a,uint32(b)+28)=aL>>(uint(C)%32)
aM=r+f
*_i32(a,uint32(b)+12)=aM>>(uint(C)%32)
aN= *_i32(a,uint32(b)+8)
aO=aN+ab
*_i32(a,uint32(b)+8)=aO>>(uint(C)%32)
aP=aN+aK
*_i32(a,uint32(b)+24)=aP>>(uint(C)%32)
aQ=2
*_i32(a,uint32(b)+20)=(aM+aL)>>(uint(aQ)%32)
aR=(aP+aO)>>(uint(aQ)%32)
*_i32(a,uint32(b)+16)=aR
bG=aR
B=b+16
r:cl= *_i32(a,uint32(B)+4)
cm= *_i32(a,uint32(B)+12)
cn= *_i32(a,uint32(B)+20)
b=B
r=cm
ab=bG
f=cl
g=cn
goto m
e:m.G0=h+528
return bH
b:bH=1
goto e
s: *_i32(a,uint32(b)+4)=T
*_i32(a,uint32(l0)+36)=98
goto b
t: *_i32(a,uint32(l0)+36)=98
goto b
u:if f==g{goto a
}
aS= *_i32(a,uint32(l0)+80)
if g<f{goto v
}
s=2
w:if aS!=s{goto x
}
y:p= *_i32(a,uint32(l0)+56)
q= *_i32(a,uint32(l0)+52)
if g<f{goto z
}
ay=0
T= *_i32(a,uint32(b)+4)
y=ay-T
*_i32(a,uint32(b)+4)=y
cb= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=ay-cb
z= *_i32(a,uint32(b)+20)
bs=ay-z
*_i32(a,uint32(b)+20)=bs
if p<T{aa=y
goto c
}
if z<q{aa=y
goto c
}
if T<q{goto A
}
cc= *_i32(a,uint32(l0)+4)
U=(0-cc)&y
B:if p<z{goto C
}
bt= *_i32(a,uint32(l0)+4)
az=(bt+(z^ -1))&(0-bt)
D:if bs==az{goto E
}
V=az
F:if U<V{aa=y
goto c
}
ce= *_i32(a,uint32(l0)+28)
bu= *_i32(a,uint32(l0)+32)
cf= *_i32(a,uint32(l0))
if uint32(ce)<=uint32(bu+int32(uint32(U-V)>>(uint(cf)%32))<<2+4){goto s
}
d=b
j=V
n=bu
G:W= *_i32(a,uint32(d))
A= *_i32(a,uint32(d)+4)
if j<A{goto H
}
if A==j{goto I
}
bD=j
bE=n
J:Y=bD
Z=bE
aE=d-16
f:if Y<=U{d=aE
j=Y
n=Z
goto G
}
*_i32(a,uint32(l0)+32)=Z
cj= *_i32(a,uint32(b)+4)
aa=cj
c: *_i32(a,uint32(b)+4)=0-aa
a: *_i32(a,uint32(l0)+48)=f
*_i32(a,uint32(l0)+44)=ab
if b==h{bH=0
goto e
}
bF=b-16
ck= *_i32(a,uint32(bF))
bG=ck
B=bF
goto r
n:aI=g
goto o
p:if f<g{goto K
}
aJ=f
L:if r<=(aJ+aG-1)&aH{goto u
}
goto q
K:aJ=g
goto L
v:s=1
goto w
x:if aS!=0{goto M
}
N:ai= *_i32(a,uint32(l0)+68)
if ai!=0{goto O
}
P:I= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+68)=I
a8=I+28
*_i32(a,uint32(l0)+32)=a8
bW= *_i32(a,uint32(l0)+28)
if uint32(bW)<=uint32(a8){goto Q
}
*_i32(a,uint32(I)+12)=0
o=I
R:J=int32(*_u8(a,uint32(l0)+40))
*_u16(a,uint32(o)+20)=uint16(J)
if s==1{goto S
}
b0= *_i32(a,uint32(l0)+8)
ak= *_i32(a,uint32(l0)+48)
ba= *_i32(a,uint32(l0)+4)
if b0<=ak&(ba-1){goto T
}
U:L=ak&(0-ba)
al=ak
g:bb= *_i32(a,uint32(l0)+56)
if L<bb{goto V
}
am=bb
W:bc= *_i32(a,uint32(l0)+52)
if bc<am{goto X
}
an=bc
Y:b2= *_i32(a,uint32(l0))
*_i32(a,uint32(o)+16)=an>>(uint(b2)%32)
bd=0
be=80
if an!=al{ao=s
ap=be
aq=bd
goto h
}
bf= *_i32(a,uint32(l0)+32)
b3= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(bf))=b3
*_i32(a,uint32(l0)+32)=bf+4
ao=s
ap=be
aq=bd
h: *_i32(a,uint32(l0+ap))=ao
if aq!=0{goto b
}
goto y
M:D= *_i32(a,uint32(l0)+32)
e= *_i32(a,uint32(l0)+68)
E=e+28
t=(D-E)>>2
if t<0{goto Z
}
if E!=D{goto aa
}
ab:ah=0
i:if ah!=0{goto b
}
goto N
Z: *_i32(a,uint32(l0)+36)=99
ah=1
goto i
ac: *_i32(a,uint32(l0)+36)=98
ah=1
goto i
aa: *_i32(a,uint32(e)+12)=t
ac= *_i32(a,uint32(l0)+4)
ad= *_i32(a,uint32(l0)+48)
ae=int32(*_u16(a,uint32(e)+20))
if ae&8!=0{goto ad
}
bN= *_i32(a,uint32(l0)+8)
if bN<=(ad+ac-1)&(0-ac)-ad{goto ae
}
af:aU=1
aV=t-aU
*_i32(a,uint32(e)+8)=aV
bP= *_i32(a,uint32(e)+16)
aW=bP+aU
aX=aW-t
*_i32(a,uint32(e)+16)=aX
aY=E+aV<<2
af=aW
F=aX
ag:bQ= *_i32(a,uint32(aY))
*_i32(a,uint32(e)+24)=bQ
u= *_i32(a,uint32(l0)+28)
k= *_i32(a,uint32(l0)+64)
if k!=0{goto ah
}
ai: *_i32(a,uint32(u+k<<2))=af
aj:if k==0{goto ak
}
ag=k<<2+u-4
G=k
al:aZ= *_i32(a,uint32(ag))
if aZ<=F{goto am
}
a0=G-1
if a0!=0{ag=ag-4
G=a0
goto al
}
v= -1
d:a2=u-4
*_i32(a,uint32(l0)+28)=a2
if uint32(a2)<=uint32(D){goto ac
}
H=u+v<<2
a3=v+1
a4=F
an:bS= *_i32(a,uint32(H))
*_i32(a,uint32(H))=a4
a5=a3-1
if 0<=a5{H=H-4
a3=a5
a4=bS
goto an
}
*_i32(a,uint32(l0)+64)=k+1
ao:a6= *_i32(a,uint32(l0)+76)
if a6==0{goto ap
}
a7=a6
aq: *_i32(a,uint32(e))=D
*_i32(a,uint32(e)+4)=a7
bT=int32(*_u16(a,uint32(l0)+60))
bU=bT+1
*_u16(a,uint32(l0)+60)=uint16(bU)
goto ab
ad:bL= *_i32(a,uint32(l0)+8)
if bL<=(ac-1)&ad{goto ar
}
as: *_i32(a,uint32(e)+8)=0
aT= *_i32(a,uint32(e)+16)
aY=E
af=aT+t
F=aT
goto ag
ar:bM=ae|16
*_u16(a,uint32(e)+20)=uint16(bM)
goto as
ae:bO=ae|32
*_u16(a,uint32(e)+20)=uint16(bO)
goto af
ah:bR= *_i32(a,uint32(u+k<<2))
if af<=bR{goto aj
}
goto ai
ak:v= -1
goto d
am:a1=G-1
if G<=0{v=a1
goto d
}
if F<=aZ{goto ao
}
v=a1
goto d
ap: *_i32(a,uint32(l0)+76)=e
a7=e
goto aq
O:bV= *_i32(a,uint32(ai)+12)
if bV==0{o=ai
goto R
}
goto P
Q:ao=98
ap=36
aq=1
goto h
S:bX=J|8
*_u16(a,uint32(o)+20)=uint16(bX)
bY= *_i32(a,uint32(l0)+8)
K= *_i32(a,uint32(l0)+48)
a9= *_i32(a,uint32(l0)+4)
aj=(K+a9-1)&(0-a9)
if aj-K<bY{L=aj
al=K
goto g
}
bZ=J|40
*_u16(a,uint32(o)+20)=uint16(bZ)
L=aj
al=K
goto g
T:b1=J|16
*_u16(a,uint32(o)+20)=uint16(b1)
goto U
V:am=L
goto W
X:an=am
goto Y
z:ar= *_i32(a,uint32(b)+4)
if ar<q{goto a
}
w= *_i32(a,uint32(b)+20)
if p<w{goto a
}
if ar<=p{goto at
}
N=p
au:if q<=w{goto av
}
as=q
aw:if w==as{goto ax
}
O=as
ay:if N<O{goto a
}
b6= *_i32(a,uint32(l0)+28)
bh= *_i32(a,uint32(l0)+32)
b7= *_i32(a,uint32(l0))
if uint32(b6)<=uint32(bh+int32(uint32(N-O)>>(uint(b7)%32))<<2+4){goto t
}
c=b
i=O
l=bh
az:P= *_i32(a,uint32(c))
x= *_i32(a,uint32(c)+4)
if i<x{goto aA
}
if x==i{goto aB
}
bq=i
br=l
aC:R=bq
S=br
ax=c-16
j:if R<=N{c=ax
i=R
l=S
goto az
}
*_i32(a,uint32(l0)+32)=S
goto a
at:b4= *_i32(a,uint32(l0)+4)
N=ar&(0-b4)
goto au
av:bg= *_i32(a,uint32(l0)+4)
as=(w+bg-1)&(0-bg)
goto aw
ax:b5= *_i32(a,uint32(l0)+4)
O=b5+w
goto ay
aA:at= *_i32(a,uint32(c)+16)
au= *_i32(a,uint32(c)+20)
bi=x-au
av= *_i32(a,uint32(l0)+16)
if av<bi{goto k
}
aw=P-at
if av<aw{goto k
}
if 0-aw<=av{goto aD
}
k: *_i32(a,uint32(c)+32)=at
*_i32(a,uint32(c)+36)=au
bj= *_i32(a,uint32(c)+8)
bk=bj+P
Q=1
*_i32(a,uint32(c)+8)=bk>>(uint(Q)%32)
bl=at+bj
*_i32(a,uint32(c)+24)=bl>>(uint(Q)%32)
bm= *_i32(a,uint32(c)+12)
bn=bm+x
*_i32(a,uint32(c)+12)=bn>>(uint(Q)%32)
bo=bm+au
*_i32(a,uint32(c)+28)=bo>>(uint(Q)%32)
bp=2
*_i32(a,uint32(c)+16)=(bk+bl)>>(uint(bp)%32)
*_i32(a,uint32(c)+20)=(bn+bo)>>(uint(bp)%32)
R=i
S=l
ax=c+16
goto j
aD:b8=base.I32_div_s(aw*(x-i),bi)
*_i32(a,uint32(l))=P-b8
b9= *_i32(a,uint32(l0)+4)
R=b9+i
S=l+4
ax=c-16
goto j
aB: *_i32(a,uint32(l))=P
ca= *_i32(a,uint32(l0)+4)
bq=ca+i
br=l+4
goto aC
A:U=0-q
goto B
C:az=0-p
goto D
E:cd= *_i32(a,uint32(l0)+4)
V=cd-z
goto F
H:aA= *_i32(a,uint32(d)+16)
aB= *_i32(a,uint32(d)+20)
bv=A-aB
aC= *_i32(a,uint32(l0)+16)
if aC<bv{goto l
}
aD=W-aA
if aC<aD{goto l
}
if 0-aD<=aC{goto aE
}
l: *_i32(a,uint32(d)+32)=aA
*_i32(a,uint32(d)+36)=aB
bw= *_i32(a,uint32(d)+8)
bx=bw+W
X=1
*_i32(a,uint32(d)+8)=bx>>(uint(X)%32)
by=aA+bw
*_i32(a,uint32(d)+24)=by>>(uint(X)%32)
bz= *_i32(a,uint32(d)+12)
bA=bz+A
*_i32(a,uint32(d)+12)=bA>>(uint(X)%32)
bB=bz+aB
*_i32(a,uint32(d)+28)=bB>>(uint(X)%32)
bC=2
*_i32(a,uint32(d)+16)=(bx+by)>>(uint(bC)%32)
*_i32(a,uint32(d)+20)=(bA+bB)>>(uint(bC)%32)
Y=j
Z=n
aE=d+16
goto f
aE:cg=base.I32_div_s(aD*(A-j),bv)
*_i32(a,uint32(n))=W-cg
ch= *_i32(a,uint32(l0)+4)
Y=ch+j
Z=n+4
aE=d-16
goto f
I: *_i32(a,uint32(n))=W
ci= *_i32(a,uint32(l0)+4)
bD=ci+j
bE=n+4
goto J
}
func Fn31913(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var K,L,N,O,p,P,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,ay,y,az,f,b,z,aA,c int32
var aB,q,r,aC,aD,g,d,aE,A,aF,aG,h,e,aH,B,aI int32
var aJ,aK,aL,aM,i,s,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,a3,a4,C,a5,j,t,a6,D,a7,a8 int32
var a9,ba,bb,bc,k,u,bd,be,E,bf,l,v,bg,F,bh,G int32
var bi,n,w,bj,H,bk,I,bl,o,x,bm,J,bn,bo int32
K=m.G0
L=m.G4
if K-L<65536{goto o
}
N=m.G0
m.G0=N-32
O= *_i32(a,uint32(l3))
if 0<O{goto a
}
p= *_i32(a,uint32(l0)+112)
if p==0{goto p
}
switch l1{case 0:goto q
case 1:goto r
case 2:goto s
case 3:goto t
case 4:goto u
case 5:goto v
case 6:goto w
case 7:goto x
case 8:goto y
case 9:goto z
case 10:goto A
case 11:goto B
case 12:goto C
case 13:goto D
case 14:goto E
case 15:goto F
case 16:goto G
case 17:goto H
case 18:goto I
case 19:goto J
case 20:goto K
case 21:goto L
case 22:goto M
case 23:goto N
default:}
switch l1-4096{case 0:goto O
case 1:goto P
case 2:goto Q
case 3:goto R
case 4:goto S
default:}
C: *_i32(a,uint32(l3))=16
a:bo=m.G0
m.G0=bo+32
return l0
o:base.Wasm_trap_unreachable()
for{}
p: *_i32(a,uint32(l3))=7
goto a
O:I=base.I32_extend8_s(l2)
bl=m.G0
o=bl-16
m.G0=o
x= *_i32(a,uint32(l0)+112)
if x==0{goto d
}
bm=int32(*_u8(a,uint32(x)+56))
if bm==I&255{goto d
}
J=0
*_u8(a,uint32(x)+56)=uint8(base.B2i32(I!=J))
*_i32(a,uint32(o)+12)=J
Fn31908(m,l0,o+12)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
d:m.G0=o+16
goto a
S:G=base.I32_extend8_s(l2)
bi=m.G0
n=bi-16
m.G0=n
w= *_i32(a,uint32(l0)+112)
if w==0{goto e
}
bj=int32(*_u8(a,uint32(w)+740))
if bj==G&255{goto e
}
H=0
*_u8(a,uint32(w)+740)=uint8(base.B2i32(G!=H))
*_i32(a,uint32(n)+12)=H
Fn31908(m,l0,n+12)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
e:m.G0=n+16
goto a
R:E=base.I32_extend8_s(l2)
bf=m.G0
l=bf-16
m.G0=l
v= *_i32(a,uint32(l0)+112)
if v==0{goto f
}
bg=int32(*_u8(a,uint32(v)+444))
if bg==E&255{goto f
}
F=0
*_u8(a,uint32(v)+444)=uint8(base.B2i32(E!=F))
*_i32(a,uint32(l)+12)=F
Fn31908(m,l0,l+12)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
f:m.G0=l+16
goto a
M:bc=m.G0
k=bc-16
m.G0=k
u= *_i32(a,uint32(l0)+112)
if u==0{goto g
}
bd= *_i32(a,uint32(u)+96)
if l2==bd{goto g
}
*_i32(a,uint32(u)+96)=l2
*_i32(a,uint32(k)+12)=0
Fn31908(m,l0,k+12)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
g:m.G0=k+16
goto a
N:Fn31914(m,l0,l2,l3)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
goto a
Q:a8= *_i32(a,uint32(l0))
a9= *_i32(a,uint32(a8)+268)
m.T0[a9].(func(*base.Module,int32,int32))(m,l0,base.I32_extend8_s(l2))
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
goto a
P:C=base.I32_extend8_s(l2)
a5=m.G0
j=a5-16
m.G0=j
t= *_i32(a,uint32(l0)+112)
if t==0{goto h
}
a6=int32(*_u8(a,uint32(t)+456))
if a6==C&255{goto h
}
D=0
*_u8(a,uint32(t)+456)=uint8(base.B2i32(C!=D))
*_i32(a,uint32(j)+12)=D
Fn31908(m,l0,j+12)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
h:m.G0=j+16
goto a
K:a4= *_i32(a,uint32(p)+460)
if l2==a4{goto a
}
*_i32(a,uint32(p)+460)=l2
goto a
F:a1= *_i32(a,uint32(l0))
a2= *_i32(a,uint32(a1)+260)
m.T0[a2].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
goto a
E:aY= *_i32(a,uint32(l0))
aZ= *_i32(a,uint32(aY)+228)
m.T0[aZ].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
goto a
D:aV= *_i32(a,uint32(l0))
aW= *_i32(a,uint32(aV)+212)
m.T0[aW].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
goto a
B:aS= *_i32(a,uint32(l0))
aT= *_i32(a,uint32(aS)+140)
m.T0[aT].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
goto a
A:aP= *_i32(a,uint32(l0))
aQ= *_i32(a,uint32(aP)+256)
m.T0[aQ].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
goto a
L:aM=m.G0
i=aM-16
m.G0=i
s= *_i32(a,uint32(l0)+112)
if s==0{goto i
}
aN= *_i32(a,uint32(s)+112)
if l2==aN{goto i
}
*_i32(a,uint32(s)+112)=l2
*_i32(a,uint32(i)+12)=0
Fn31908(m,l0,i+12)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
i:m.G0=i+16
goto a
z:aJ= *_i32(a,uint32(l0))
aK= *_i32(a,uint32(aJ)+196)
m.T0[aK].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
goto a
H:aG=m.G0
h=aG-16
m.G0=h
e= *_i32(a,uint32(l0)+112)
if e==0{goto j
}
aH= *_i32(a,uint32(e)+104)
if l2==aH{goto j
}
B= *_i32(a,uint32(e)+84)
if B<0{goto k
}
if l2<=B{goto k
}
*_i32(a,uint32(e)+84)=l2
k: *_i32(a,uint32(e)+104)=l2
*_i32(a,uint32(h)+12)=0
Fn31908(m,l0,h+12)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
j:m.G0=h+16
goto a
I:aD=m.G0
g=aD-16
m.G0=g
d= *_i32(a,uint32(l0)+112)
if d==0{goto l
}
aE= *_i32(a,uint32(d)+84)
if l2==aE{goto l
}
A= *_i32(a,uint32(d)+104)
if A<0{goto m
}
if A<=l2{goto m
}
*_i32(a,uint32(d)+104)=l2
m: *_i32(a,uint32(d)+84)=l2
*_i32(a,uint32(g)+12)=0
Fn31908(m,l0,g+12)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
l:m.G0=g+16
goto a
G:y=0
az=m.G0
f=az-16
m.G0=f
b= *_i32(a,uint32(l0)+112)
if b==y{goto c
}
z= *_i32(a,uint32(b)+104)
if l2!=y{goto T
}
c= -1
if z!=c{q=c
r=c
goto n
}
aB= *_i32(a,uint32(b)+84)
if aB== -1{goto c
}
q=c
r=c
n: *_i32(a,uint32(b)+84)=r
*_i32(a,uint32(b)+104)=q
*_i32(a,uint32(f)+12)=0
Fn31908(m,l0,f+12)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
c:m.G0=f+16
goto a
y:at= *_i32(a,uint32(l0))
au= *_i32(a,uint32(at)+120)
m.T0[au].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
aw= *_i32(a,uint32(l0))
ax= *_i32(a,uint32(aw)+116)
m.T0[ax].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
goto a
x:aq= *_i32(a,uint32(l0))
ar= *_i32(a,uint32(aq)+120)
m.T0[ar].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
goto a
w:an= *_i32(a,uint32(l0))
ao= *_i32(a,uint32(an)+116)
m.T0[ao].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
goto a
v:ah= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(ah)+112)
m.T0[ai].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
ak= *_i32(a,uint32(l0))
al= *_i32(a,uint32(ak)+108)
m.T0[al].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
goto a
u:ae= *_i32(a,uint32(l0))
af= *_i32(a,uint32(ae)+112)
m.T0[af].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
goto a
t:ab= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(ab)+108)
m.T0[ac].(func(*base.Module,int32,int32))(m,l0,l2)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
goto a
s:Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(Y)+264)
m.T0[Z].(func(*base.Module,int32,int32))(m,l0,base.B2i32(l2!=0))
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
goto a
r:V= *_i32(a,uint32(l0))
W= *_i32(a,uint32(V)+104)
m.T0[W].(func(*base.Module,int32,int32))(m,l0,base.B2i32(l2!=0))
a=m.M
X=m.ExcPending
if X!=0{goto b
}
goto a
q:S= *_i32(a,uint32(l0))
T= *_i32(a,uint32(S)+92)
m.T0[T].(func(*base.Module,int32,int32))(m,l0,base.B2i32(l2!=0))
a=m.M
U=m.ExcPending
if U!=0{goto b
}
goto a
J:P= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(P)+96)
m.T0[Q].(func(*base.Module,int32,int32))(m,l0,base.B2i32(l2!=0))
a=m.M
R=m.ExcPending
if R==0{goto a
}
b:return 0
T:if z!= -1{goto c
}
aA= *_i32(a,uint32(b)+84)
if aA!= -1{goto c
}
q=1
r=6
goto n
}
func Fn32004(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var z,aY,b,aZ,i,u,a0,a1,a2,a3,a4,V,a5,W,a6,a7 int32
var a8,a9,ba,bb,X,Y,bc,Z,q,c,bd,be,r,d,bf,A int32
var s,bg,bh,bi,aa,bj,ab,ac,bk,bl,bm,bn,bo,bp,B,bq int32
var C,D,br,ad,E,k,ae,bs,bt,F,af,bu,ag,bv,ah,G int32
var bw,H,bx,I,J,by,ai,K,l,aj,bz,bA,L,ak,bB,al int32
var bC,am,N,bD,bE,O,an,bF,ao,v,j,e,bG,ap,bH,bI int32
var bJ,bK,P,aq,ar,bL,as,at,bM,bN,au,av,bO,aw,bP,bQ int32
var ax,ay,w,az,aA,Q,aB,n,x,o,aC,aD,R,S,bR,aE int32
var bS,T,aF,aG,bT,aH,p,t,aI,g,h,aJ,aK,aL,aM,aN int32
var aO,aP,f,aQ,aR,bU,bV,aS,aT,aU,bW,aV,aW,bX,bY,y int32
var bZ,b0,U,aX,b1 int32
_,_,_,_,_,_,_,_,_,_,_,_,_=a6,a8,bk,bm,bD,bJ,bM,bP,bR,bS,bU,bX,bZ
z=0
aY=m.G0
b=aY-144
m.G0=b
aZ=2
*_u16(a,uint32(l0)+4)=uint16(aZ)
*_i32(a,uint32(l0))=26254004
i= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(i)+3204)=z
*_i32(a,uint32(b)+12)=z
u=z
m:a0= *_i32(a,uint32(i))
a1= *_i32(a,uint32(a0)+8)
a2=m.T0[a1].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,l2,u,b+12)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==1{goto n
}
o:X=0
*_i32(a,uint32(b)+76)=X
Y= *_i32(a,uint32(l1)+40)
bc= *_i32(a,uint32(Y)+3204)
if X<bc{goto p
}
q:m.G0=b+144
return
a:return
n:a4= *_i32(a,uint32(b)+12)
V=Fn35519(m,b+80,l2,u,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
W= *_i32(a,uint32(i)+3204)
*_i32(a,uint32(i)+3204)=W+1
a6=Fn35529(m,i+4+W<<6,V)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8=Fn35521(m,V)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(b)+12)
bb= *_i32(a,uint32(i)+3204)
if bb<50{u=ba+u
goto m
}
goto o
p:Z=Y
q=0
r:c=Fn35514(m,b+80,Z+q<<6+4)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(b)+88)
r=int32(*_i16(a,uint32(b)+84))
if r<0{goto s
}
d=r>>5
t:if d!=0{goto u
}
bp= *_i32(a,uint32(l1)+40)
B=0
bq= *_i32(a,uint32(c)+8)
C=int32(*_i16(a,uint32(c)+4))
if C<B{goto v
}
D=C>>5
w:if 0<D{goto x
}
y:G=1
h:if G!=0{goto i
}
c:bJ=Fn35560(m,l0,c,0,d)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
y=q
e:bZ=Fn35521(m,c)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
U=y+1
*_i32(a,uint32(b)+76)=U
aX= *_i32(a,uint32(l1)+40)
b1= *_i32(a,uint32(aX)+3204)
if U<b1{Z=aX
q=U
goto r
}
goto q
z:P= *_i32(a,uint32(j+4))
aq=e&2147483646
if aq!=64{goto j
}
if l4&1==0{goto j
}
ar=0
bL= *_i32(a,uint32(l1)+uint32(_consts[96]))
as=int32(*_i16(a,uint32(l1)+uint32(_consts[97])))
if as<ar{goto A
}
at=as>>5
B:bM=Fn35560(m,c,l1+4408,ar,at)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
au= *_i32(a,uint32(l1)+44)
av=int32(*_i8(a,uint32(au)+102))
if av<=0{goto d
}
bO=int32(*_i8(a,uint32(au)+86))
aw=av
C: *_u16(a,uint32(b)+12)=uint16(bO)
bP=Fn35502(m,c,b+12,0,1)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
ax=aw-1
if ax!=0{aw=ax
goto C
}
d:aU=0
bW= *_i32(a,uint32(b)+88)
aV=int32(*_i16(a,uint32(b)+84))
if aV<aU{goto D
}
aW=aV>>5
E:bX=Fn35560(m,l0,c,aU,aW)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
y=q
goto e
F:if 2<=d{goto G
}
H:v=0
I:if v==86{goto c
}
j=v<<4+25839264
e=v
J:bG=int32(*_u16(a,uint32(j)))
if s!=bG{goto K
}
bH=int32(*_u16(a,uint32(j+16)))
if bH==s{goto L
}
M:if 0<=e{goto z
}
goto c
i:bD=Fn35560(m,l0,c,0,d)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
y=q
goto e
N:bw= *_i32(a,uint32(l1)+40)
H=0
bx= *_i32(a,uint32(c)+8)
I=int32(*_i16(a,uint32(c)+4))
if I<H{goto O
}
J=I>>5
P:if 0<J{goto Q
}
R:N=1
k:if N==0{goto F
}
goto i
s:d=be
goto t
u:bf= *_i32(a,uint32(b)+96)
if r&2!=0{goto S
}
A=bf
T:s=int32(*_u16(a,uint32(A)))
if s!=39{goto N
}
bg=2
*_u16(a,uint32(b)+16)=uint16(bg)
*_i32(a,uint32(b)+12)=26254004
bh= *_i32(a,uint32(l1)+40)
Fn31996(m,bh,b+12,b+76)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
aa=0
bj= *_i32(a,uint32(b)+20)
ab=int32(*_i16(a,uint32(b)+16))
if ab<aa{goto U
}
ac=ab>>5
V:bk=Fn35560(m,l0,b+12,aa,ac)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm=Fn35521(m,b+12)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *_i32(a,uint32(b)+76)
y=bo
goto e
S:A=b+86
goto T
U:ac=bj
goto V
v:D=bq
goto w
x:br= *_i32(a,uint32(c)+16)
if C&2!=0{goto W
}
ad=br
X:E=ad
k=bp+20
ae=D
Y:bs=int32(*_u16(a,uint32(E)))
switch bs-32{case 0,2,7,12,13,26,60:goto Z
default:}
bt= *_i32(a,uint32(k-8))
F=int32(*_i16(a,uint32(k-12)))
if F<0{goto aa
}
af=F>>5
ab:if af==0{G=B
goto h
}
bu= *_i32(a,uint32(k))
if F&2!=0{goto ac
}
ag=bu
ad:bv=int32(*_u16(a,uint32(ag)))
if bv!=46{G=B
goto h
}
Z:ah=ae-1
if ah!=0{E=E+2
k=k- -64
ae=ah
goto Y
}
goto y
W:ad=c+6
goto X
aa:af=bt
goto ab
ac:ag=k-10
goto ad
O:J=bx
goto P
Q:by= *_i32(a,uint32(c)+16)
if I&2!=0{goto ae
}
ai=by
af:K=ai
l=bw+20
aj=J
ag:bz=int32(*_u16(a,uint32(K)))
switch bz-32{case 0,2,7,12,13,26,60:goto ah
default:}
bA= *_i32(a,uint32(l-8))
L=int32(*_i16(a,uint32(l-12)))
if L<0{goto ai
}
ak=L>>5
aj:if ak==0{N=H
goto k
}
bB= *_i32(a,uint32(l))
if L&2!=0{goto ak
}
al=bB
al:bC=int32(*_u16(a,uint32(al)))
if bC!=46{N=H
goto k
}
ah:am=aj-1
if am!=0{K=K+2
l=l- -64
aj=am
goto ag
}
goto R
ae:ai=c+6
goto af
ai:ak=bA
goto aj
ak:al=l-10
goto al
G:O=A+2
an=d-1
am:bF=int32(*_u16(a,uint32(O)))
if s!=bF{goto c
}
ao=an-1
if ao!=0{O=O+2
an=ao
goto am
}
goto H
K:ap=e+1
if ap!=86{j=j+16
e=ap
goto J
}
goto c
L:bI=int32(*_i16(a,uint32(j+26)))
if bI<=d{v=e+1
goto I
}
goto M
j:ay= *_i32(a,uint32(l1)+44)
w= *_i32(a,uint32(ay+P<<2+8))
if w==0{goto d
}
az=3
aA=P+ay
Q=int32(*_i8(a,uint32(aA+88)))
if Q<=az{goto an
}
aB=Q
ao:n=int32(*_i8(a,uint32(aA+72)))
x=n&255
if x==69{goto ap
}
o=Q
aq:aC=e-56
aD=base.B2i32(e==63)|base.B2i32(uint32(aC)<7)|base.B2i32(aq==64)
if aD!=0{goto ar
}
R=o
as:if aD!=0{p=R
goto f
}
if l3==0{p=R
goto f
}
switch x-99{case 0,2:p=o
goto f
default:}
S=int32(*_i16(a,uint32(j+8)))
bR=base.B2i32(S<=0)
if S<=0{goto at
}
aE=o
au:bS=base.B2i32(0<w)
if 0<w{goto av
}
T=o
aw:if S<=0{goto ax
}
aF=d
ay:if 0<w{goto az
}
aG=aF
aA:bT=int32(*_i8(a,uint32(P+(l3+84))))
if o!=bT{goto aB
}
aH=d
aC:p=aH
f:if 4294967288<uint32(e-63){goto g
}
if 4294967286<uint32(e-27){goto g
}
if 4294967281<uint32(e-43){goto g
}
if uint32(e-10)<4294967289{goto aD
}
if n==89{t=n
goto l
}
g:t=s
l:if t&65535==69{goto aE
}
aI=t
aF:if p<3{goto aG
}
g=t
aH:if 6<uint32(aC){goto aI
}
h=int32(*_u16(a,uint32(l1)+uint32(_consts[98])))
if h==0{goto aJ
}
if l4&2!=0{goto aK
}
if n&65535==h{goto aL
}
if n==104{goto aM
}
aN:switch x-72{case 0:goto aO
case 1,2:f=g
goto b
case 3:goto aP
default:}
if x==107{goto aQ
}
f=g
b:if r&1!=0{goto aR
}
aQ=r&30
aS: *_u16(a,uint32(b)+84)=uint16(aQ)
if p<=0{goto d
}
aR=p+1
aT: *_u16(a,uint32(b)+12)=uint16(f)
bU=Fn35502(m,c,b+12,0,1)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
aS=1
aT=aR-aS
if uint32(aS)<uint32(aT){aR=aT
goto aT
}
goto d
A:at=bL
goto B
an:aB=az
goto ao
ap:o=aB
goto aq
ar:R=d
goto as
at:aE=d
goto au
av:T=aE
goto aw
ax:aF=T
goto ay
az:aG=T
goto aA
aB:aH=aG
goto aC
aD:t=n
goto l
aE:aI=101
goto aF
aG:g=aI
goto aH
aI:f=g
goto b
aJ:f=g
goto b
aK:f=h
goto b
aL:f=h
goto b
aM:aJ=75
if h==aJ{f=aJ
goto b
}
goto aN
aP:aO=104
if h==aO{goto aU
}
aP=g
aV:f=aP
goto b
aQ:aM=72
if h==aM{goto aW
}
aN=g
aX:f=aN
goto b
aO:aK=107
if h==aK{goto aY
}
aL=g
aZ:f=aL
goto b
aY:aL=aK
goto aZ
aW:aN=aM
goto aX
aU:aP=aO
goto aV
aR:aQ=2
goto aS
D:aW=bW
goto E
}
func Fn33620(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,aN,b,aO,e,aP,B,C,X,aQ,Y,Z,aa,ab,ac,D int32
var p,aR,c,ad,aS,aT,E,u,aU,ae,F,G,o,aV,H,af int32
var ag,aW,ah,aX,ai,aj,I,ak,J,al,aY,v,am,an,q,ao int32
var K,aZ,L,ap,a0,aq,ar,N,as,a1,at,f,g,h,r,au int32
var av,O,w,a2,d,a3,aw,ax,P,a4,ay,Q,R,s,az,a5 int32
var aA,S,aB,x,aC,aD,t,aE,aF,aG,a6,aH,y,T,z,i int32
var j,k,l,aI,aJ,aK,a7,aL,U,V,a8,a9,aM,A int32
var ba,W int64
n=0
aN=m.G0
b=aN-32
m.G0=b
if l2!=0{goto k
}
l:e= *_i32(a,uint32(l1)+4)
aP= *_i32(a,uint32(l0)+8)
B=int32(*_i16(a,uint32(l0)+4))
if B<0{goto m
}
C=B>>5
n:if C<=e{goto o
}
if uint32(C)<=uint32(e){goto p
}
X=1
aQ= *_i32(a,uint32(l0)+16)
if B&2!=0{goto q
}
Y=aQ
r:Z=int32(*_u16(a,uint32(e<<(uint(X)%32)+Y)))
if Z&65503==90{goto s
}
switch Z-43{case 0:aa=X
goto f
default:case 2:goto t
}
p: *_i32(a,uint32(l1)+8)=e
A=n
d:m.G0=b+32
return A
k:aO=0
*_u8(a,uint32(l2))=uint8(aO)
goto l
m:C=aP
goto n
o: *_i32(a,uint32(l1)+8)=e
A=n
goto d
f:ab= -1
*_i32(a,uint32(b)+28)=ab
ac=e+1
*_i32(a,uint32(b)+24)=ac
*_i32(a,uint32(b)+20)=25935596
D=b+20
p= *_i32(a,uint32(D)+4)
aR=m.G0
c=aR-32
ad=0
*_i32(a,uint32(c)+24)=ad
*_i64(a,uint32(c)+16)=0
aS= *(*int32)(unsafe.Add(a,_consts[99]))
*_i32(a,uint32(c)+8)=aS
ba= *(*int64)(unsafe.Add(a,_consts[100]))
*_i64(a,uint32(c))=ba
aT= *_i32(a,uint32(l0)+8)
E=int32(*_i16(a,uint32(l0)+4))
if E<ad{goto u
}
u=E>>5
v:if u<=p{f=n
g=ab
h=n
goto a
}
aU= *_i32(a,uint32(l0)+16)
if E&2!=0{goto w
}
ae=aU
x:F=p<<1+ae
G=p
o=n
y:if uint32(G)<uint32(u){goto z
}
H=65535
A:af=H&65535
if af==58{goto B
}
ai=o<<2
aj=c+ai
I= *_i32(a,uint32(aj))
if I== -1{goto c
}
ak=48
if 10<=uint32((H-ak)&65535){goto C
}
J=af-ak
D:if J<0{goto c
}
*_i32(a,uint32(aj))=I+1
al=c+16+ai
aY= *_i32(a,uint32(al))
*_i32(a,uint32(al))=aY*10+J
v=o+base.B2i32(0<I)
g:am=G+1
if u<=am{goto c
}
an=2
if v<=an{F=F+an
G=am
o=v
goto y
}
c:q= *_i32(a,uint32(c))
if q==0{goto E
}
K= *_i32(a,uint32(c)+16)
if 24<=K{goto F
}
L=K*3600000
ap=0
a0= *_i32(a,uint32(c)+4)
if a0!=2{f=q
g=ap
h=L
goto a
}
aq= *_i32(a,uint32(c)+20)
if 59<aq{f=q
g=ap
h=L
goto a
}
ar=q+3
N=aq*60000+L
as=1
a1= *_i32(a,uint32(c)+8)
if a1!=2{goto G
}
at= *_i32(a,uint32(c)+24)
if 59<at{goto H
}
f=q+6
g=2
h=at*1000+N
a:if g<0{goto I
}
*_i32(a,uint32(D)+4)=f+p
r=h
J:au= *_i32(a,uint32(b)+28)
if au== -1{goto K
}
if au== -1{V=r
goto e
}
*_i32(a,uint32(l1)+8)=e
aM=0
L:A=aM
goto d
t:aa= -1
goto f
q:Y=l0+6
goto r
s: *_i32(a,uint32(l1)+4)=e+1
A=n
goto d
u:u=aT
goto v
w:ae=l0+6
goto x
z:aV=int32(*_u16(a,uint32(F)))
H=aV
goto A
B:if o==0{goto M
}
ah=c+o<<2
aX= *_i32(a,uint32(ah))
if aX!= -1{goto c
}
*_i32(a,uint32(ah))=0
v=o
goto g
M:ag=0
aW= *_i32(a,uint32(c))
if aW!=0{v=ag
goto g
}
f=0
g= -1
h=ag
goto a
C:J= -1
goto D
E:ao=0
f=ao
g= -1
h=ao
goto a
F:aZ=base.I32_div_u_s(K,int32(10))
f=1
g=0
h=aZ*3600000
goto a
G:f=ar
g=as
h=N
goto a
H:f=ar
g=as
h=N
goto a
I: *_i32(a,uint32(D)+8)=p
r=0
goto J
e:a8= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+4)=a8
if l2!=0{goto N
}
O:aM=V*aa
goto L
K:av= *_i32(a,uint32(b)+24)
if 3<av-e{V=r
goto e
}
*_i32(a,uint32(b)+12)=ac
*_i32(a,uint32(b)+8)=25935596
*_i32(a,uint32(b)+16)= -1
O=b+8
w= *_i32(a,uint32(O)+4)
a2=m.G0
d=a2-32
W=0
*_i64(a,uint32(d)+16)=W
*_i64(a,uint32(d)+8)=W
*_i64(a,uint32(d))=W
a3= *_i32(a,uint32(l0)+8)
aw=int32(*_u16(a,uint32(l0)+4))
ax=base.I32_extend16_s(aw)
if ax<0{goto P
}
P=ax>>5
Q:a4= *_i32(a,uint32(l0)+16)
if aw&2!=0{goto R
}
ay=a4
S:Q=w<<1+ay
R=d
s=0
T:az=s+w
if base.B2i32(P<=az)|base.B2i32(uint32(P)<=uint32(az))!=0{x=s
goto h
}
a5=int32(*_u16(a,uint32(Q)))
aA=a5-48
if 10<=uint32(aA&65535){goto U
}
S=aA
V:if S<0{x=s
goto h
}
*_i32(a,uint32(R))=S
aB=s+1
if aB!=6{Q=Q+2
R=R+4
s=aB
goto T
}
x=6
h:if 0<x{goto W
}
X: *_i32(a,uint32(O)+8)=w
aK=0
Y:a7= *_i32(a,uint32(b)+16)
if a7!= -1{U=r
goto i
}
aL= *_i32(a,uint32(b)+12)
if aL<=av{U=r
goto i
}
*_i32(a,uint32(b)+24)=aL
U=aK
i:V=U
goto e
P:P=a3
goto Q
R:ay=l0+6
goto S
U:S= -1
goto V
Z: *_i32(a,uint32(O)+4)=z+w
aJ=60
aK=((j*aJ+k)*aJ+l)*1000
goto Y
W:aC= *_i32(a,uint32(d)+16)
aD= *_i32(a,uint32(d)+12)
t=10
aE= *_i32(a,uint32(d)+8)
aF= *_i32(a,uint32(d)+4)
aG=aE+aF*t
a6= *_i32(a,uint32(d)+20)
aH=aE*t+aD
y= *_i32(a,uint32(d))
T=y*t+aF
z=x
aa:i=0
switch z-1{case 0:goto ab
case 1:goto ac
case 2:goto ad
case 3:goto ae
case 4:goto af
case 5:goto ag
default:j=i
k=i
l=i
}
b:if 23<j{goto j
}
if 59<k{goto j
}
if l<60{goto Z
}
j:aI=z-1
if 0<aI{z=aI
goto aa
}
goto X
ag:j=T
k=aH
l=a6+aC*t
goto b
af:j=y
k=aG
l=aC+aD*t
goto b
ae:j=T
k=aH
l=i
goto b
ad:j=y
k=aG
l=i
goto b
ac:j=T
k=i
l=i
goto b
ab:j=y
k=i
l=i
goto b
N:a9=1
*_u8(a,uint32(l2))=uint8(a9)
goto O
}
func Fn33654(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var d,aL,g,aM,b,aN,aO,aP,V,W,X,aQ,aR,f,aS,aT int32
var aU,aV,Y,aW,Z,x,y,j,z,aX,aa,aY,o,aZ,a0,a1 int32
var a2,ab,ac,ad,a3,a4,a5,a6,a7,ae,a8,A,a9,B,af,ag int32
var ah,C,D,E,ai,aj,ba,ak,al,am,an,r,F,ao,bb,bc int32
var bd,be,bf,ap,aq,bg,bh,ar,bi,bj,bk,bl,p,q,bm,c int32
var bn,as,bo,bp,at,bq,br,k,bs,au,av,bt,G,bu,bv,bw int32
var bx,by,bz,bA,bB,bC,aw,i,bD,bE,bF,bG,ax,bH,ay,bI int32
var bJ,bK,bL,az,bM,bN,bO,bP,bQ,bR,bS,aA,bT,bU,bV,bW int32
var bX,s,aB,aC,H,bY,bZ,b0,b1,l,I,b2,b3,b4,h,b5 int32
var aD,t,e,n,J,b6,K,b7,b8,b9,u,ca,aE,aF,L,cb int32
var cc,cd,v,ce,aG,aH,N,cf,cg,ch,w,ci,aI,cj,ck,cl int32
var O,P,aJ,cm,cn,co,Q,R,cp,S,aK,cq,cr,T,cs,ct int32
var U int32
_,_,_,_,_,_=a5,bg,bi,bk,cq,cs
d=0
aL= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(aL))
aM=m.G0
b=aM-144
m.G0=b
*_i32(a,uint32(l5))=d
Fn35503(m,l4)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l6))
if 0<aO{U=d
goto f
}
if l3==0{goto p
}
V= *_i32(a,uint32(g)+40)
W=l3<<30>>31&3
if l3&4!=0{goto q
}
X=W
r:aQ= *_i32(a,uint32(V))
aR= *_i32(a,uint32(aQ)+60)
f=m.T0[aR].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,V,l1,l2,X,l6)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(l6))
if 0<aT{U=d
goto f
}
aU=2
*_u16(a,uint32(b)+84)=uint16(aU)
*_i32(a,uint32(b)+80)=26254004
if f==0{p=d
q=d
goto c
}
aV=2
*_u16(a,uint32(b)+20)=uint16(aV)
*_i32(a,uint32(b)+16)=26254004
Y= *_i32(a,uint32(f)+4)
if Y==0{goto s
}
aW= *_i32(a,uint32(Y)+4)
Z=aW
t:if Z<=0{goto u
}
x=d
y=d
j=0
z=d
v:aX= *_i32(a,uint32(f)+4)
aa=Fn35883(m,aX,j)
a=m.M
if aa==0{goto w
}
aY= *_i32(a,uint32(aa)+68)
o=aY
x:if x<o{goto y
}
ag=x
ah=z
z:C=ag
D=y
E=ah
A:ai=j+1
aj= *_i32(a,uint32(f)+4)
if aj==0{goto B
}
ba= *_i32(a,uint32(aj)+4)
ak=ba
C:if ai<ak{x=C
y=D
j=ai
z=E
goto v
}
al=C
am=D
an=E
D:r=al
F=an
ao=base.B2i32(am&255!=0)
E:bb= *_i32(a,uint32(f))
bc= *_i32(a,uint32(bb)+4)
m.T0[bc].(func(*base.Module,int32))(m,f)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(l6))
if be<=0{goto F
}
ar=d
G:bi=Fn35521(m,b+16)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
T=ar
g:cs=Fn35521(m,b+80)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
U=T
f:m.G0=b+144
return U
a:return 0
c:bm=m.G0
c=bm-16
m.G0=c
*_i64(a,uint32(c)+8)=0
*_i32(a,uint32(c)+4)=l3
*_i32(a,uint32(c))=25886052
Fn35368(m,28248980)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
as=g+200
Fn33690(m,as,l1,l2,c,l6)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *(*int32)(unsafe.Add(a,_consts[101]))
Fn37808(m,bp)
a=m.M
at=0
bq= *_i32(a,uint32(l6))
if at<bq{l=at
goto b
}
br= *_i32(a,uint32(c)+12)
k= *_i32(a,uint32(c)+8)
*_i64(a,uint32(c)+8)=0
if k!=0{goto H
}
I:Fn35368(m,28248980)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC=int32(*_u8(a,uint32(g)+232))
if bC!=0{goto d
}
aw=0
i=Fn33578(m,1,aw,aw,l6)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(l6))
if bE<=0{goto J
}
if i==0{goto d
}
e:bN= *_i32(a,uint32(i))
bO= *_i32(a,uint32(bN)+4)
m.T0[bO].(func(*base.Module,int32))(m,i)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *_i32(a,uint32(l6))
if 0<bQ{goto d
}
bR=1
*_u8(a,uint32(g)+232)=uint8(bR)
d:bS= *(*int32)(unsafe.Add(a,_consts[101]))
Fn37808(m,bS)
a=m.M
aA=0
bT= *_i32(a,uint32(l6))
if aA<bT{l=aA
goto b
}
Fn35368(m,28248980)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn33690(m,as,l1,l2,c,l6)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *(*int32)(unsafe.Add(a,_consts[101]))
Fn37808(m,bW)
a=m.M
bX= *_i32(a,uint32(c)+12)
s= *_i32(a,uint32(c)+8)
*_i64(a,uint32(c)+8)=0
aB=0
if aB<bX{goto K
}
aC=aB
L:if aC==0{goto M
}
H=Fn34278(m,4)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if H!=0{goto N
}
*_i32(a,uint32(l6))=7
bZ= *_i32(a,uint32(s))
b0= *_i32(a,uint32(bZ)+4)
m.T0[b0].(func(*base.Module,int32))(m,s)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
O:l=0
b: *_i32(a,uint32(c))=25886052
I= *_i32(a,uint32(c)+8)
if I==0{h=l
goto h
}
b2= *_i32(a,uint32(I))
b3= *_i32(a,uint32(b2)+4)
m.T0[b3].(func(*base.Module,int32))(m,I)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
h=l
h:m.G0=c+16
b5= *_i32(a,uint32(l6))
if 0<b5{T=d
goto g
}
if h!=0{goto P
}
S=p
aK=q
Q:if 0<S{goto R
}
i:T=S
goto g
p:aP=2
*_u16(a,uint32(b)+84)=uint16(aP)
*_i32(a,uint32(b)+80)=26254004
p=d
q=d
goto c
q:X=W|24
goto r
s:Z=0
goto t
u:r=d
F=d
ao=0
goto E
w:o=0
goto x
y:aZ=Fn33682(m,f,j,b+80)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ!=0{goto j
}
a1=Fn33683(m,f,j,b+16)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1==0{goto j
}
ab= *_i32(a,uint32(g)+40)
ac= *_i32(a,uint32(g)+236)
if ac!=0{goto S
}
ad=9844351
T:a3= *_i32(a,uint32(ab))
a4= *_i32(a,uint32(a3)+32)
a5=m.T0[a4].(func(*base.Module,int32,int32,int32,int32)int32)(m,ab,b+16,ad,b+80)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
j:a7= *_i32(a,uint32(f)+4)
ae=Fn35883(m,a7,j)
a=m.M
if ae==0{goto U
}
a8= *_i32(a,uint32(ae))
A=a8
V:a9= *_i32(a,uint32(l6))
if 0<a9{goto W
}
if base.I32_popcnt(A)!=1{goto X
}
B=1
switch base.I32_ctz(A)-B{case 0,3:C=o
D=B
E=B
goto A
case 1,4:goto Y
default:}
X:af=0
Z:ag=o
ah=af
goto z
S:ad=ac
goto T
U:A=0
goto V
W:al=o
am=y
an=z
goto D
Y:af=2
goto Z
B:ak=0
goto C
aa:bk=Fn35521(m,b+16)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
p=r
q=F
goto c
F:bf= *_i32(a,uint32(l1)+8)
ap=int32(*_i16(a,uint32(l1)+4))
if ap<0{goto ab
}
aq=ap>>5
ac:if(base.B2i32(r!=aq-l2)|ao)&1!=0{goto aa
}
bg=Fn35515(m,l4,b+80,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(l5))=F
ar=r
goto G
ab:aq=bf
goto ac
H:bs= *_i32(a,uint32(l1)+8)
au=int32(*_i16(a,uint32(l1)+4))
if au<0{goto ad
}
av=au>>5
ae:if br!=av-l2{goto af
}
ag:G=Fn34278(m,4)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if G!=0{goto ah
}
*_i32(a,uint32(l6))=7
bv= *_i32(a,uint32(k))
bw= *_i32(a,uint32(bv)+4)
m.T0[bw].(func(*base.Module,int32))(m,k)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto O
ai:by= *_i32(a,uint32(k))
bz= *_i32(a,uint32(by)+4)
m.T0[bz].(func(*base.Module,int32))(m,k)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto I
ad:av=bs
goto ae
af:bt=int32(*_u8(a,uint32(g)+232))
if bt==0{goto ai
}
goto ag
ah: *_i32(a,uint32(G))=k
l=G
goto b
J:bF= *_i32(a,uint32(i))
bG= *_i32(a,uint32(bF)+28)
ax=m.T0[bG].(func(*base.Module,int32,int32)int32)(m,i,l6)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if ax==0{goto e
}
ay=ax
aj:bI= *_i32(a,uint32(l6))
if 0<bI{goto e
}
Fn33639(m,g,ay)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(i))
bL= *_i32(a,uint32(bK)+28)
az=m.T0[bL].(func(*base.Module,int32,int32)int32)(m,i,l6)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if az!=0{ay=az
goto aj
}
goto e
K:aC=s
goto L
M: *_i32(a,uint32(c))=25886052
h=0
goto h
N: *_i32(a,uint32(H))=s
l=H
goto b
P:aD= *_i32(a,uint32(h))
if aD==0{Q=p
R=q
goto k
}
t=p
e=0
n=aD
J=q
ak:b6= *_i32(a,uint32(n)+4)
if e<b6{goto al
}
cm= *_i32(a,uint32(n))
cn= *_i32(a,uint32(cm)+4)
m.T0[cn].(func(*base.Module,int32))(m,n)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
Q=t
R=J
k:Fn33742(m,h)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
S=Q
aK=R
goto Q
al:K=0
if e<K{u=K
goto l
}
b7= *_i32(a,uint32(n)+4)
if b7<=e{u=K
goto l
}
b8= *_i32(a,uint32(n)+12)
b9= *_i32(a,uint32(b8+e<<2))
u=b9
l:if u!=0{goto am
}
aE= -1
an:if t<=aE{goto ao
}
O=t
P=J
ap:aJ= *_i32(a,uint32(h))
if aJ!=0{t=O
e=e+1
n=aJ
J=P
goto ak
}
Q=O
R=P
goto k
am:ca= *_i32(a,uint32(u)+4)
aE=ca
goto an
ao:aF= *_i32(a,uint32(h))
L=0
if e<L{v=L
goto m
}
cb= *_i32(a,uint32(aF)+4)
if cb<=e{v=L
goto m
}
cc= *_i32(a,uint32(aF)+12)
cd= *_i32(a,uint32(cc+e<<2))
v=cd
m:if v!=0{goto aq
}
aG= -1
ar:aH= *_i32(a,uint32(h))
N=0
if e<N{w=N
goto n
}
cf= *_i32(a,uint32(aH)+4)
if cf<=e{w=N
goto n
}
cg= *_i32(a,uint32(aH)+12)
ch= *_i32(a,uint32(cg+e<<2))
w=ch
n:if w==0{goto o
}
ci= *_i32(a,uint32(w))
aI= *_i32(a,uint32(ci)+4)
if aI==0{goto o
}
*_i32(a,uint32(b)+16)=aI
Fn35513(m,b+80,1,b+16,-1)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+12)=ck
as:O=aG
P=0
goto ap
aq:ce= *_i32(a,uint32(v)+4)
aG=ce
goto ar
o:Fn35503(m,b+80)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto as
R: *_i32(a,uint32(l5))=aK
cq=Fn35515(m,l4,b+80,0)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto i
goto i
}
func Fn33959(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var cx,W,b,aG,a0,X,P,a1,a2,a3,A,Y,Z,j,a4,a5 int32
var a6,cy,a7,aa,r,a8,cz,cA,a9,ba,cB,bb,aH,ab,c,ac int32
var bc,cC,aI,ad,bd,B,Q,ae,af,k,be,bf,bg,cD,bh,ag int32
var s,bi,cE,cF,bj,bk,cG,bl,aJ,C,bm,ah,bn,cH,bo,R int32
var cI,aK,cJ,l,cK,ai,cL,d,aj,bp,bq,ak,br,D,al,am int32
var n,bs,bt,bu,cM,bv,an,t,bw,cN,cO,bx,by,cP,bz,aL int32
var ao,e,aM,f,cQ,cR,bA,E,cS,cT,cU,cV,cW,cX,cY,ap int32
var S,cZ,aN,c0,F,c1,c2,bB,G,c3,c4,H,c5,c6,c7,c8 int32
var c9,da,aq,db,u,bC,bD,dc,dd,de,df,bE,bF,bG,bH,bI int32
var dg,T,aO,v,aP,dh,di,bJ,bK,aQ,bL,ar,bM,I,as,at int32
var o,bN,bO,bP,dj,bQ,au,w,bR,dk,dl,bS,bT,dm,bU,aR int32
var av,g,h,dn,do,bV,J,dp,dq,dr,ds,dt,du,dv,aw,U int32
var dw,aS,dx,K,dy,dz,bW,L,dA,dB,N,dC,dD,dE,dF,dG int32
var dH,ax,dI,x,bX,bY,dJ,dK,dL,dM,bZ,b0,b1,b2,b3,dN int32
var V,ay,dO,dP,b4,dQ,b5,b6,dR,dS,dT,dU,dV,dW,b7,b8 int32
var az,b9,aT,ca,dX,dY,cb,cc,dZ,cd,aA,ce,O,aB,aC,p int32
var cf,cg,ch,d0,ci,aD,y,cj,d1,d2,ck,cl,d3,cm,aU,aE int32
var cn,aV,aF,d4,aW,aX,d5,aY,co,q,cp,cq,cr,z,aZ,cs int32
var d6,ct,d7,cu,cv,cw,i int32
_,_,_=dh,dO,dX
cx=m.G0
W=cx-16
m.G0=W
b=l0+380
n:aG= *_i32(a,uint32(l0)+388)
switch aG-1{case 0:goto N
case 1:goto O
default:}
if 3<=aG{goto P
}
if aG!=0{goto B
}
ct= *_i32(a,uint32(l0)+380)
*_i32(a,uint32(l0)+396)=ct
d7= *_i32(a,uint32(l0)+392)
if ct==d7{goto Q
}
cu=2
R: *_i32(a,uint32(l0)+388)=cu
goto n
S:m.G0=W+16
return i
a:goto S
C: *_i32(a,uint32(l0)+388)=cw
goto n
O:cc= *_i32(a,uint32(l0)+380)
dZ= *_i32(a,uint32(l0)+392)
if cc==dZ{cw=1
goto C
}
cd=cc-1
*_i32(a,uint32(l0)+380)=cd
aA= *_i32(a,uint32(l0)+376)
ce=int32(*_i8(a,uint32(aA+cd)))
O=ce&255
if 0<=ce{i=O
goto a
}
if O&192!=128{goto b
}
aB= *_i32(a,uint32(b))
if aB<=0{goto b
}
aC=aB-1
p=int32(*_u8(a,uint32(aA+aC)))
if uint32((p+62)&255)<=50{goto T
}
if aC<=0{goto b
}
if-65<base.I32_extend8_s(p){goto b
}
ci=O&63
aD=aB-2
y=int32(*_u8(a,uint32(aA+aD)))
if uint32((y+32)&255)<=20{goto U
}
if aD<=0{goto b
}
if-65<base.I32_extend8_s(y){goto b
}
ck=aB-3
cl=int32(*_u8(a,uint32(aA+ck)))
if 4<uint32((cl+16)&255){goto b
}
d3=int32(*_u8(a,uint32(int32(uint32(y)>>4))+uint32(_consts[102])))
cm=cl&7
if int32(uint32(d3)>>(uint(cm)%32))&1==0{goto b
}
*_i32(a,uint32(b))=ck
aU=y<<12&258048|cm<<18|(p<<6&4032|ci)
D:aE=aU
o:i=aE
goto a
N:a0= -1
X= *_i32(a,uint32(b))
if X==0{i=a0
goto a
}
P= *_i32(a,uint32(l0)+376)
a1=int32(*_i8(a,uint32(P+X-1)))
if 0<=a1{goto V
}
a2=X-1
*_i32(a,uint32(b))=a2
a3=int32(*_i8(a,uint32(P+a2)))
A=a3&255
if a3<0{goto W
}
c=A
X:if c<65536{goto Y
}
ac=(int32(uint32(c)>>10)+55232)&65535
Z:if ac<768{goto aa
}
bc=int32(*_u8(a,uint32(int32(uint32(ac)>>5))+uint32(_consts[103])))
if bc==0{goto ab
}
cC= *_i32(a,uint32(bc<<2)+uint32(_consts[104]))
if int32(uint32(cC)>>(uint(ac)%32))&1==0{goto ac
}
if c&2096897==3841{goto E
}
aI= *_i32(a,uint32(b))
if aI==0{goto ad
}
ad= *_i32(a,uint32(l0)+376)
bd=int32(*_i8(a,uint32(ad+aI-1)))
if 0<=bd{goto ae
}
*_i32(a,uint32(W)+12)=aI-1
B=W+12
Q=bd&255
if Q&192!=128{goto c
}
ae= *_i32(a,uint32(B))
if ae<=0{goto c
}
af=ae-1
k=int32(*_u8(a,uint32(ad+af)))
if uint32((k+62)&255)<=50{goto af
}
if af<=0{goto c
}
if-65<base.I32_extend8_s(k){goto c
}
bh=Q&63
ag=ae-2
s=int32(*_u8(a,uint32(ad+ag)))
if uint32((s+32)&255)<=20{goto ag
}
if ag<=0{goto c
}
if-65<base.I32_extend8_s(s){goto c
}
bj=ae-3
bk=int32(*_u8(a,uint32(ad+bj)))
if 4<uint32((bk+16)&255){goto c
}
cG=int32(*_u8(a,uint32(int32(uint32(s)>>4))+uint32(_consts[102])))
bl=bk&7
if int32(uint32(cG)>>(uint(bl)%32))&1==0{goto c
}
*_i32(a,uint32(B))=bj
aJ=s<<12&258048|bl<<18|(k<<6&4032|bh)
F:C=aJ
p:bm=65535
if bm<C{goto ah
}
ah=C
ai:if 192<=ah{goto aj
}
ak:i=c
goto a
V: *_i32(a,uint32(b))=X-1
i=a1
goto a
W:if A&192!=128{goto d
}
Y= *_i32(a,uint32(b))
if Y<=0{goto d
}
Z=Y-1
j=int32(*_u8(a,uint32(P+Z)))
if uint32((j+62)&255)<=50{goto al
}
if Z<=0{goto d
}
if-65<base.I32_extend8_s(j){goto d
}
a7=A&63
aa=Y-2
r=int32(*_u8(a,uint32(P+aa)))
if uint32((r+32)&255)<=20{goto am
}
if aa<=0{goto d
}
if-65<base.I32_extend8_s(r){goto d
}
a9=Y-3
ba=int32(*_u8(a,uint32(P+a9)))
if 4<uint32((ba+16)&255){goto d
}
cB=int32(*_u8(a,uint32(int32(uint32(r)>>4))+uint32(_consts[102])))
bb=ba&7
if int32(uint32(cB)>>(uint(bb)%32))&1==0{goto d
}
*_i32(a,uint32(b))=a9
aH=r<<12&258048|bb<<18|(j<<6&4032|a7)
G:ab=aH
q:c=ab
goto X
an:aH=65533
goto G
d:goto an
al:if uint32(j)<=223{goto ao
}
if uint32(j)<=239{goto ap
}
a5=j&7
a6=int32(uint32(A)>>4)&11+26275337
aq:cy=int32(*_u8(a,uint32(a6)))
if int32(uint32(cy)>>(uint(a5)%32))&1==0{goto d
}
*_i32(a,uint32(b))=Z
ab=65533
goto q
ao: *_i32(a,uint32(b))=Z
ab=A&63|j<<6-12288
goto q
ap:a4=5
a5=int32(uint32(A)>>(uint(a4)%32))&a4
a6=j&15+9432376
goto aq
am:if uint32(r)<=239{goto ar
}
cA=int32(*_u8(a,uint32(int32(uint32(j)>>4))+uint32(_consts[102])))
if int32(uint32(cA)>>(uint(r&7)%32))&1==0{goto d
}
*_i32(a,uint32(b))=aa
ab=65533
goto q
ar:a8=r&15
cz=int32(*_u8(a,uint32(a8)+uint32(_consts[105])))
if int32(uint32(cz)>>(uint(int32(uint32(j)>>5))%32))&1==0{goto d
}
*_i32(a,uint32(b))=aa
aH=j<<6&4032|a8<<12|a7
goto G
Y:ac=c
goto Z
aa:i=c
goto a
ab:i=c
goto a
ac:i=c
goto a
h:cI= *_i32(a,uint32(l0)+380)
*_i32(a,uint32(l0)+380)=R+cI
aK=0
cJ=m.G0
l=cJ+ -64
m.G0=l
cK= *_i32(a,uint32(l1))
if cK<=aK{goto as
}
cb=aK
at:m.G0=l- -64
if cb!=0{goto n
}
i=a0
goto a
E:if uint32(c)<55296{R=3
goto h
}
if uint32(c-1114112)<4293910528{R=0
goto h
}
if uint32(c)<65536{goto au
}
bo=4
av:R=bo
goto h
ad:i=c
goto a
ae:i=c
goto a
aw:cH= *_i32(a,uint32(bn<<2)+uint32(_consts[106]))
if int32(uint32(cH)>>(uint(ah)%32))&1==0{goto ax
}
if uint32(c)<128{R=1
goto h
}
if 2048<=uint32(c){goto E
}
R=2
goto h
ay:aJ=65533
goto F
c:goto ay
af:if uint32(k)<=223{goto az
}
if uint32(k)<=239{goto aA
}
bf=k&7
bg=int32(uint32(Q)>>4)&11+26275337
aB:cD=int32(*_u8(a,uint32(bg)))
if int32(uint32(cD)>>(uint(bf)%32))&1==0{goto c
}
*_i32(a,uint32(B))=af
C=65533
goto p
az: *_i32(a,uint32(B))=af
C=Q&63|k<<6-12288
goto p
aA:be=5
bf=int32(uint32(Q)>>(uint(be)%32))&be
bg=k&15+9432376
goto aB
ag:if uint32(s)<=239{goto aC
}
cF=int32(*_u8(a,uint32(int32(uint32(k)>>4))+uint32(_consts[102])))
if int32(uint32(cF)>>(uint(s&7)%32))&1==0{goto c
}
*_i32(a,uint32(B))=ag
C=65533
goto p
aC:bi=s&15
cE=int32(*_u8(a,uint32(bi)+uint32(_consts[105])))
if int32(uint32(cE)>>(uint(int32(uint32(k)>>5))%32))&1==0{goto c
}
*_i32(a,uint32(B))=ag
aJ=k<<6&4032|bi<<12|bh
goto F
ah:ah=(int32(uint32(C)>>10)+55232)&bm
goto ai
aj:bn=int32(*_u8(a,uint32(int32(uint32(ah)>>5))+uint32(_consts[107])))
if bn!=0{goto aw
}
goto ak
ax:i=c
goto a
au:bo=3
goto av
as:ai= *_i32(a,uint32(l0)+380)
cL=2
*_u16(a,uint32(l)+4)=uint16(cL)
*_i32(a,uint32(l))=26254004
d=l0+380
aj=ai
bp=aK
aD:bq=aj-1
*_i32(a,uint32(l0)+380)=bq
ak= *_i32(a,uint32(l0)+376)
br=int32(*_i8(a,uint32(ak+bq)))
D=br&255
if br<0{goto aE
}
e=D
aF:aM=0
f= *_i32(a,uint32(l0)+400)
cQ=int32(*_u16(a,uint32(f)+4))
if e<cQ{v=aM
goto r
}
if uint32(e)<=65535{goto aG
}
aH:if e&-1024!=55296{goto aI
}
aN=1
c0=int32(*_u16(a,uint32(f)+22))
if uint32(aN)<uint32(c0){u=aN
goto l
}
F=aN
aJ:c1=int32(*_u16(a,uint32(f)+30))
if uint32(c1)<=uint32(F){T=0
goto i
}
c2=int32(*_u16(a,uint32(f)+26))
if uint32(c2)<=uint32(F){u=F
goto l
}
bB=F&6
if 3<=uint32(bB){goto aK
}
aO=int32(uint32(bB)>>1)
H:v=aO
r:aP=v&255
if base.B2i32(aP==0)&base.B2i32(aj!=ai)!=0{aT=aj
goto s
}
dh=Fn35532(m,l,e)
a=m.M
di=m.ExcPending
if di!=0{goto j
}
if aP==0{goto I
}
bJ=bp&255
if uint32(bJ)<uint32(aP){goto aL
}
bK=0
aM:if bK==0{goto aN
}
if uint32(v)<256{goto t
}
J:aQ= *_i32(a,uint32(d))
if aQ==0{goto t
}
bL=aQ-1
*_i32(a,uint32(l0)+380)=bL
ar= *_i32(a,uint32(l0)+376)
bM=int32(*_i8(a,uint32(ar+bL)))
I=bM&255
if bM<0{goto aO
}
g=I
aP:h= *_i32(a,uint32(l0)+400)
dn=int32(*_u16(a,uint32(h)+4))
if g<dn{goto u
}
if uint32(g)<=65535{goto aQ
}
aR:if g&-1024!=55296{goto aS
}
aS=1
dx=int32(*_u16(a,uint32(h)+22))
if uint32(aS)<uint32(dx){x=aS
goto m
}
K=aS
aT:dy=int32(*_u16(a,uint32(h)+30))
if uint32(dy)<=uint32(K){V=0
goto k
}
dz=int32(*_u16(a,uint32(h)+26))
if uint32(dz)<=uint32(K){x=K
goto m
}
bW=K&6
if 3<=uint32(bW){goto aU
}
ay=int32(uint32(bW)>>1)
K:if ay!=0{goto aV
}
u: *_i32(a,uint32(d))=aQ
t:b4=0
dQ= *_i32(a,uint32(l)+8)
b5=int32(*_i16(a,uint32(l)+4))
if b5<b4{goto aW
}
b6=b5>>5
aX:Fn35564(m,l,b6)
a=m.M
dR=m.ExcPending
if dR!=0{goto j
}
dS= *_i32(a,uint32(l0)+400)
Fn34559(m,dS,l,l0+404,l1)
a=m.M
dT=m.ExcPending
if dT!=0{goto j
}
dU= *_i32(a,uint32(l1))
if 0<dU{ca=b4
goto aY
}
*_i32(a,uint32(l0)+396)=ai
*_i32(a,uint32(l0)+388)=3
dV= *_i32(a,uint32(l0)+380)
*_i32(a,uint32(l0)+392)=dV
dW= *_i32(a,uint32(l0)+412)
b7=int32(*_i16(a,uint32(l0)+408))
if b7<0{goto aZ
}
b8=b7>>5
a0: *_i32(a,uint32(l0)+380)=b8
a1:ca=1
aY:dX=Fn35521(m,l)
a=m.M
dY=m.ExcPending
if dY!=0{goto j
}
cb=ca
goto at
a2: *_i32(a,uint32(l0)+388)=2
*_i32(a,uint32(l0)+380)=ai
*_i32(a,uint32(l0)+392)=aT
goto a1
aE:if D&192!=128{goto e
}
al= *_i32(a,uint32(d))
if al<=0{goto e
}
am=al-1
n=int32(*_u8(a,uint32(ak+am)))
if uint32((n+62)&255)<=50{goto a3
}
if am<=0{goto e
}
if-65<base.I32_extend8_s(n){goto e
}
bv=D&63
an=al-2
t=int32(*_u8(a,uint32(ak+an)))
if uint32((t+32)&255)<=20{goto a4
}
if an<=0{goto e
}
if-65<base.I32_extend8_s(t){goto e
}
bx=al-3
by=int32(*_u8(a,uint32(ak+bx)))
if 4<uint32((by+16)&255){goto e
}
cP=int32(*_u8(a,uint32(int32(uint32(t)>>4))+uint32(_consts[102])))
bz=by&7
if int32(uint32(cP)>>(uint(bz)%32))&1==0{goto e
}
*_i32(a,uint32(d))=bx
aL=t<<12&258048|bz<<18|(n<<6&4032|bv)
L:ao=aL
v:e=ao
goto aF
a5:aL=65533
goto L
e:goto a5
a3:if uint32(n)<=223{goto a6
}
if uint32(n)<=239{goto a7
}
bt=n&7
bu=int32(uint32(D)>>4)&11+26275337
a8:cM=int32(*_u8(a,uint32(bu)))
if int32(uint32(cM)>>(uint(bt)%32))&1==0{goto e
}
*_i32(a,uint32(d))=am
ao=65533
goto v
a6: *_i32(a,uint32(d))=am
ao=D&63|n<<6-12288
goto v
a7:bs=5
bt=int32(uint32(D)>>(uint(bs)%32))&bs
bu=n&15+9432376
goto a8
a4:if uint32(t)<=239{goto a9
}
cO=int32(*_u8(a,uint32(int32(uint32(n)>>4))+uint32(_consts[102])))
if int32(uint32(cO)>>(uint(t&7)%32))&1==0{goto e
}
*_i32(a,uint32(d))=an
ao=65533
goto v
a9:bw=t&15
cN=int32(*_u8(a,uint32(bw)+uint32(_consts[105])))
if int32(uint32(cN)>>(uint(int32(uint32(n)>>5))%32))&1==0{goto e
}
*_i32(a,uint32(d))=an
aL=n<<6&4032|bw<<12|bv
goto L
aG:cR= *_i32(a,uint32(f)+40)
bA=int32(*_u8(a,uint32(cR+int32(uint32(e)>>8))))
if bA==0{v=aM
goto r
}
if int32(1)<<(uint(int32(uint32(e)>>5)&7)%32)&bA==0{v=aM
goto r
}
goto aH
i:aO=T
goto H
l:bC=0
bD=u&65535
dc=int32(*_u16(a,uint32(f)+10))
if uint32(bD)<=uint32(dc){T=bC
goto i
}
dd=int32(*_u16(a,uint32(f)+12))
if bD==dd|1{T=bC
goto i
}
de= *_i32(a,uint32(f)+36)
df=int32(*_u16(a,uint32(f)+22))
bE=int32(*_u16(a,uint32(f)+26))
if uint32(u&65535)<uint32(bE){goto ba
}
bF=df+(u-bE)
bb:bG=de+bF&65534
bH=int32(*_u16(a,uint32(bG)))
bI=int32(uint32(bH)>>8)
if bH&128==0{T=bI
goto i
}
dg=int32(*_u8(a,uint32(bG-1)))
T=dg<<8|bI
goto i
aI:E= *_i32(a,uint32(f)+32)
cS= *_i32(a,uint32(E)+4)
if uint32(e)<=65535{goto bc
}
if uint32(e)<=1114111{goto bd
}
cY= *_i32(a,uint32(E)+12)
ap=cY-1
w:S=int32(*_u16(a,uint32(cS+ap<<1)))
cZ=int32(*_u16(a,uint32(f)+22))
if uint32(S)<uint32(cZ){u=S
goto l
}
if uint32(S)<64512{F=S
goto aJ
}
aO=int32(uint32(S)>>1)&255*257
goto H
bc:cT= *_i32(a,uint32(E))
cU=int32(*_u16(a,uint32(cT+int32(uint32(e)>>5)&134217726)))
ap=cU+e&63
goto w
bd:cV= *_i32(a,uint32(E)+16)
if!(cV<=e){cX=Fn35190(m,E,e)
a=m.M
ap=cX
goto w
}
cW= *_i32(a,uint32(E)+12)
ap=cW-2
goto w
aK:G= *_i32(a,uint32(f)+32)
c3= *_i32(a,uint32(G)+4)
c4=int32(*_u16(a,uint32(f)+24))
H=e+int32(uint32(F)>>3)-c4
if uint32(H)<=65535{goto be
}
if uint32(H)<=1114111{goto bf
}
da= *_i32(a,uint32(G)+12)
aq=da-1
x:db=int32(*_u16(a,uint32(c3+aq<<1)))
u=db
goto l
be:c5= *_i32(a,uint32(G))
c6=int32(*_u16(a,uint32(c5+int32(uint32(H)>>5)&134217726)))
aq=c6+H&63
goto x
bf:c7= *_i32(a,uint32(G)+16)
if!(c7<=H){c9=Fn35190(m,G,H)
a=m.M
aq=c9
goto x
}
c8= *_i32(a,uint32(G)+12)
aq=c8-2
goto x
ba:bF=u
goto bb
s:goto a2
j:return 0
I:az= *_i32(a,uint32(d))
b9=int32(uint32(v)>>8)
if b9==0{aT=az
goto s
}
if az!=0{aj=az
bp=b9
goto aD
}
aT=az
goto s
aL:bK=bJ
goto aM
aN:switch v-33154{case 0,2:goto J
default:goto I
}
bg:goto t
aO:if I&192!=128{goto f
}
as= *_i32(a,uint32(d))
if as<=0{goto f
}
at=as-1
o=int32(*_u8(a,uint32(ar+at)))
if uint32((o+62)&255)<=50{goto bh
}
if at<=0{goto f
}
if-65<base.I32_extend8_s(o){goto f
}
bQ=I&63
au=as-2
w=int32(*_u8(a,uint32(ar+au)))
if uint32((w+32)&255)<=20{goto bi
}
if au<=0{goto f
}
if-65<base.I32_extend8_s(w){goto f
}
bS=as-3
bT=int32(*_u8(a,uint32(ar+bS)))
if 4<uint32((bT+16)&255){goto f
}
dm=int32(*_u8(a,uint32(int32(uint32(w)>>4))+uint32(_consts[102])))
bU=bT&7
if int32(uint32(dm)>>(uint(bU)%32))&1==0{goto f
}
*_i32(a,uint32(d))=bS
aR=w<<12&258048|bU<<18|(o<<6&4032|bQ)
M:av=aR
y:g=av
goto aP
bj:aR=65533
goto M
f:goto bj
bh:if uint32(o)<=223{goto bk
}
if uint32(o)<=239{goto bl
}
bO=o&7
bP=int32(uint32(I)>>4)&11+26275337
bm:dj=int32(*_u8(a,uint32(bP)))
if int32(uint32(dj)>>(uint(bO)%32))&1==0{goto f
}
*_i32(a,uint32(d))=at
av=65533
goto y
bk: *_i32(a,uint32(d))=at
av=I&63|o<<6-12288
goto y
bl:bN=5
bO=int32(uint32(I)>>(uint(bN)%32))&bN
bP=o&15+9432376
goto bm
bi:if uint32(w)<=239{goto bn
}
dl=int32(*_u8(a,uint32(int32(uint32(o)>>4))+uint32(_consts[102])))
if int32(uint32(dl)>>(uint(w&7)%32))&1==0{goto f
}
*_i32(a,uint32(d))=au
av=65533
goto y
bn:bR=w&15
dk=int32(*_u8(a,uint32(bR)+uint32(_consts[105])))
if int32(uint32(dk)>>(uint(int32(uint32(o)>>5))%32))&1==0{goto f
}
*_i32(a,uint32(d))=au
aR=o<<6&4032|bR<<12|bQ
goto M
aV:dO=Fn35532(m,l,g)
a=m.M
dP=m.ExcPending
if dP!=0{goto j
}
if 255<uint32(ay){goto J
}
goto bg
aQ:do= *_i32(a,uint32(h)+40)
bV=int32(*_u8(a,uint32(do+int32(uint32(g)>>8))))
if bV==0{goto u
}
if int32(1)<<(uint(int32(uint32(g)>>5)&7)%32)&bV==0{goto u
}
goto aR
k:ay=V
goto K
m:bX=0
bY=x&65535
dJ=int32(*_u16(a,uint32(h)+10))
if uint32(bY)<=uint32(dJ){V=bX
goto k
}
dK=int32(*_u16(a,uint32(h)+12))
if bY==dK|1{V=bX
goto k
}
dL= *_i32(a,uint32(h)+36)
dM=int32(*_u16(a,uint32(h)+22))
bZ=int32(*_u16(a,uint32(h)+26))
if uint32(x&65535)<uint32(bZ){goto bo
}
b0=dM+(x-bZ)
bp:b1=dL+b0&65534
b2=int32(*_u16(a,uint32(b1)))
b3=int32(uint32(b2)>>8)
if b2&128==0{V=b3
goto k
}
dN=int32(*_u8(a,uint32(b1-1)))
V=dN<<8|b3
goto k
aS:J= *_i32(a,uint32(h)+32)
dp= *_i32(a,uint32(J)+4)
if uint32(g)<=65535{goto bq
}
if uint32(g)<=1114111{goto br
}
dv= *_i32(a,uint32(J)+12)
aw=dv-1
z:U=int32(*_u16(a,uint32(dp+aw<<1)))
dw=int32(*_u16(a,uint32(h)+22))
if uint32(U)<uint32(dw){x=U
goto m
}
if uint32(U)<64512{K=U
goto aT
}
ay=int32(uint32(U)>>1)&255*257
goto K
bq:dq= *_i32(a,uint32(J))
dr=int32(*_u16(a,uint32(dq+int32(uint32(g)>>5)&134217726)))
aw=dr+g&63
goto z
br:ds= *_i32(a,uint32(J)+16)
if!(ds<=g){du=Fn35190(m,J,g)
a=m.M
aw=du
goto z
}
dt= *_i32(a,uint32(J)+12)
aw=dt-2
goto z
aU:L= *_i32(a,uint32(h)+32)
dA= *_i32(a,uint32(L)+4)
dB=int32(*_u16(a,uint32(h)+24))
N=g+int32(uint32(K)>>3)-dB
if uint32(N)<=65535{goto bs
}
if uint32(N)<=1114111{goto bt
}
dH= *_i32(a,uint32(L)+12)
ax=dH-1
A:dI=int32(*_u16(a,uint32(dA+ax<<1)))
x=dI
goto m
bs:dC= *_i32(a,uint32(L))
dD=int32(*_u16(a,uint32(dC+int32(uint32(N)>>5)&134217726)))
ax=dD+N&63
goto A
bt:dE= *_i32(a,uint32(L)+16)
if!(dE<=N){dG=Fn35190(m,L,N)
a=m.M
ax=dG
goto A
}
dF= *_i32(a,uint32(L)+12)
ax=dF-2
goto A
bo:b0=x
goto bp
aW:b6=dQ
goto aX
aZ:b8=dW
goto a0
bu:aU=65533
goto D
b:goto bu
T:if uint32(p)<=223{goto bv
}
if uint32(p)<=239{goto bw
}
cg=p&7
ch=int32(uint32(O)>>4)&11+26275337
bx:d0=int32(*_u8(a,uint32(ch)))
if int32(uint32(d0)>>(uint(cg)%32))&1==0{goto b
}
*_i32(a,uint32(b))=aC
aE=65533
goto o
bv: *_i32(a,uint32(b))=aC
aE=O&63|p<<6-12288
goto o
bw:cf=5
cg=int32(uint32(O)>>(uint(cf)%32))&cf
ch=p&15+9432376
goto bx
U:if uint32(y)<=239{goto by
}
d2=int32(*_u8(a,uint32(int32(uint32(p)>>4))+uint32(_consts[102])))
if int32(uint32(d2)>>(uint(y&7)%32))&1==0{goto b
}
*_i32(a,uint32(b))=aD
aE=65533
goto o
by:cj=y&15
d1=int32(*_u8(a,uint32(cj)+uint32(_consts[105])))
if int32(uint32(d1)>>(uint(int32(uint32(p)>>5))%32))&1==0{goto b
}
*_i32(a,uint32(b))=aD
aU=p<<6&4032|cj<<12|ci
goto D
B:cv= *_i32(a,uint32(l0)+392)
*_i32(a,uint32(l0)+396)=cv
*_i32(a,uint32(l0)+380)=cv
cw=1
goto C
P:cn= *_i32(a,uint32(b))
if cn==0{goto B
}
aV=l0+404
aF=cn-1
d4= *_i32(a,uint32(aV)+8)
aW=int32(*_i16(a,uint32(aV)+4))
if aW<0{goto bz
}
aX=aW>>5
bA:if uint32(aX)<=uint32(aF){z=65535
goto g
}
d5= *_i32(a,uint32(aV)+16)
if aW&2!=0{goto bB
}
aY=d5
bC:co=aY+aF<<1
q=int32(*_u16(a,uint32(co)))
if q&63488!=55296{z=q
goto g
}
if q&1024==0{goto bD
}
if aF<=0{z=q
goto g
}
cr=int32(*_u16(a,uint32(co-2)))
if cr&64512!=55296{z=q
goto g
}
z=q+cr<<10-56613888
g:aZ=z
bE:if uint32(aZ)<65536{goto bF
}
cs= -2
bG:d6= *_i32(a,uint32(l0)+380)
*_i32(a,uint32(l0)+380)=cs+d6
i=aZ
goto a
bz:aX=d4
goto bA
bB:aY=l0+410
goto bC
bD:cp=aF+1
if cp==aX{z=q
goto g
}
cq=int32(*_u16(a,uint32(aY+cp<<1)))
if cq&64512!=56320{z=q
goto g
}
aZ=q<<10+cq-56613888
goto bE
bF:cs= -1
goto bG
Q:cu=1
goto R
}
func Fn35171(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ai,aj,b,aZ,i,a0,p,H,a1,a2,ak,a3,x,a4,I,q int32
var a5,a6,al,am,a7,an,ao,t,a8,u,h,ap,J,K,aq,L int32
var y,r,l,k,N,ar,a9,d,O,as,ba,P,at,Q,au,c int32
var av,aw,ax,v,R,S,T,ay,az,U,V,W,X,bb,z,Y int32
var aA,aB,bc,bd,A,aC,Z,aD,n,aE,be,bf,bg,B,aF,aG int32
var C,bh,o,s,j,aa,aH,aI,aJ,bi,bj,aK,bk,aL,ab,w int32
var D,aM,ac,bl,bm,bn,E,aN,aO,ad,aP,aQ,aR,aS,ae,aT int32
var bo,aU,aV,bp,aW,af,aX,ag,F,G,aY,e,f,g,ah int32
_=bb
ai=0
aj= -9
b= *_i32(a,uint32(l0)+4)
aZ=int32(*_i8(a,uint32(b)+254))
if ai<aZ{ah=aj
goto e
}
i= *_i32(a,uint32(b)+24)
a0=int32(*_u8(a,uint32(i)+201))
if a0&2!=0{ah=aj
goto e
}
p= *_i32(a,uint32(l0)+12)
H= *_i32(a,uint32(l0)+8)
a1=int32(*_u8(a,uint32(i)+28))
if a1==1{goto p
}
a6=int32(*_u8(a,uint32(b)+28))
if a6&16!=0{goto q
}
al=36
r:am=int32(*_u8(a,uint32(b)+48))
if am==0{goto s
}
an=am
t:ao=i+28
t= *_i32(a,uint32(i+al))
a8= *_i32(a,uint32(b)+44)
u= *_i32(a,uint32(i)+44)
h=H
ap=a8
J=an
K= -1
u:if uint32(p)<=uint32(h){o=J
s=K
j=ai
goto b
}
aq=p-h
L=J
y=ap
r=0
l=K
v:k=r+h
N=k+1
ar=L&255
a9=int32(*_u8(a,uint32(k)))
d= *_i32(a,uint32(t+ar<<10+a9<<2))
if 0<=d{goto w
}
*_i32(a,uint32(b)+48)=ar
au=int32(uint32(d)>>24)
c=au&127
av=int32(uint32(d)>>20)&15
switch av{case 0:goto x
default:case 4:goto y
case 5:goto z
}
if d&13631488==1048576{goto A
}
switch av-2{case 0:goto B
default:h=N
ap=0
J=c
K=l
goto u
case 4:C=l
goto d
case 5:goto C
case 6:goto D
}
e:return ah
p:if uint32(p)<=uint32(H){goto f
}
a2=int32(*_u8(a,uint32(b)+28))
if a2&16!=0{goto E
}
ak=36
F:a3= *_i32(a,uint32(i+ak))
x=H
G:a4=int32(*_u8(a,uint32(x)))
I=x+1
*_i32(a,uint32(l0)+8)=I
q= *_i32(a,uint32(a3+a4<<2))
if q<= -2146435073{goto H
}
if q&13631488==1048576{goto I
}
switch int32(uint32(q)>>20)&15-2{case 0:goto J
default:case 4:goto K
case 5:goto f
}
if!(uint32(p)<=uint32(I)){x=I
goto G
}
f: *_i32(a,uint32(l1))=8
return 65535
E:ak=40
goto F
K:a5= *_i32(a,uint32(l1))
if 0<a5{goto f
}
*_i32(a,uint32(l0)+8)=x
return-9
J:return q&65535
H:return q&65535
I:return q&1048575+65536
q:al=40
goto r
s:a7=int32(*_u8(a,uint32(i)+29))
an=a7
goto t
a: *_i32(a,uint32(b)+44)=0
*_i32(a,uint32(l0)+8)=f
*_i32(a,uint32(b)+48)=g&255
ah=e
goto e
b:aa=j+h
if 0<=s{goto L
}
aH= *_i32(a,uint32(l1))
if 0<aH{goto g
}
if aa!=p{goto g
}
if j==0{goto g
}
*_u8(a,uint32(b)+36)=uint8(j)
aI=base.I32_extend8_s(j)
if aI!=0{goto M
}
N: *_i32(a,uint32(l1))=11
j:aY=65535
O:e=aY
f=aa
g=o
goto a
d:bh= *_i32(a,uint32(l1))
if 0<bh{goto P
}
*_i32(a,uint32(b)+44)=0
*_i32(a,uint32(l0)+8)=h
*_i32(a,uint32(b)+48)=au&127
return-9
k: *_i32(a,uint32(l1))=12
o=aG
s=l
j=r+1
goto b
C:aG=c
goto k
l: *_i32(a,uint32(l1))=12
e=65535
f=k+1
g=c
goto a
Q:if n!=65535{C=n
goto d
}
goto l
R:o=O
s=B
j=aq
goto b
h:aF=r+1
if aq!=aF{L=O
y=as
r=aF
l=B
goto v
}
goto R
w:O=int32(uint32(d)>>24)
as=d&16777215+y
if uint32(p)<=uint32(N){B=l
goto h
}
ba=int32(*_u8(a,uint32(N)))
P= *_i32(a,uint32(t+O<<10+ba<<2))
if P&-2131755008!= -2143289344{B=l
goto h
}
at=1
Q=int32(*_u16(a,uint32(u+as<<(uint(at)%32)+P&65535<<(uint(at)%32))))
if 65533<uint32(Q){B=Q
goto h
}
e=Q
f=k+2
g=int32(uint32(P)>>24)&127
goto a
z:aC=1
Z=k+aC
aD=d&65535+y
n=int32(*_u16(a,uint32(u+aD<<(uint(aC)%32))))
if uint32(n)<55296{goto S
}
aE=aD+1
if uint32(n)<=57343{goto T
}
if n&65534!=57344{goto Q
}
bf=int32(*_u16(a,uint32(u+aE<<1)))
e=bf
f=Z
g=c
goto a
y:aw=1
ax=r+aw
v=d&65535+y
R=int32(*_u16(a,uint32(u+v<<(uint(aw)%32))))
if uint32(R)<65534{goto U
}
if R!=65534{goto l
}
S=65534
T= *_i32(a,uint32(ao)+4)
if T==0{A=S
goto m
}
ay= *_i32(a,uint32(ao)+20)
az=0
if T!=1{goto V
}
aA=az
W:aB=ay+aA<<3
bc= *_i32(a,uint32(aB))
if v!=bc{A=S
goto m
}
bd= *_i32(a,uint32(aB)+4)
A=bd
m:if A==65534{C=S
goto d
}
o=c
s=A
j=ax
goto b
x:e=d&65535
f=k+1
g=c
goto a
U:e=R
f=ax+h
g=c
goto a
V:U=az
V=T
X:W=int32(uint32(U+V)>>1)
X= *_i32(a,uint32(ay+W<<3))
bb=base.B2i32(uint32(v)<uint32(X))
if uint32(v)<uint32(X){goto Y
}
z=W
Z:if uint32(v)<uint32(X){goto aa
}
Y=V
ab:if uint32(z)<uint32(Y-1){U=z
V=Y
goto X
}
aA=z
goto W
Y:z=U
goto Z
aa:Y=W
goto ab
S:e=n
f=Z
g=c
goto a
T:be=int32(*_u16(a,uint32(u+aE<<1)))
e=be+n<<10&1047552+9216
f=Z
g=c
goto a
A:e=d&1048575+65536
f=k+1
g=c
goto a
B:e=d&65535
f=k+1
g=c
goto a
D:bg=int32(*_u8(a,uint32(i)+29))
if bg!=0{aG=L
goto k
}
C=l
goto d
P:o=c
s=C
j=r+1
goto b
L:aY=s
goto O
g:aJ=1
if 0<aH{goto ac
}
*_i32(a,uint32(l1))=8
goto j
M:base.MemoryCopy(m,b+37,h,aI)
goto N
ac:bi=int32(*_u8(a,uint32(i)+29))
bj=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(b)+37)=uint8(bj)
aK=h+1
switch j{case 0:F=aK
G=aJ
goto i
case 1:goto ad
default:}
aL=255
ab=b+38
w=aK
D=aJ
ae:aM=int32(*_u8(a,uint32(w)))
ac= *_i32(a,uint32(t+o&aL<<10+aM<<2))
if 0<=ac{goto af
}
aW=int32(uint32(ac)>>20)&15
if aW==7{goto n
}
if base.B2i32(bi&aL!=0)&base.B2i32(aW==8)==0{F=w
G=D
goto i
}
n: *_u8(a,uint32(ab))=uint8(aM)
af=1
aX=D+af
ag=w+af
if uint32(ag)<uint32(aa){ab=ab+af
w=ag
D=aX
goto ae
}
F=ag
G=aX
i: *_u8(a,uint32(b)+36)=uint8(G)
e=65535
f=F
g=o
goto a
ad:bk=1
*_u8(a,uint32(b)+36)=uint8(bk)
goto j
af:bl=m.G0
bm=m.G4
if bl-bm<65536{goto ag
}
bn=m.G0
m.G0=bn-32
E=t+int32(uint32(ac)>>24)<<10
aN= *_i32(a,uint32(E)+644)
if base.B2i32(aN<0)&base.B2i32(aN&15728640!=7340032)!=0{goto c
}
aO= *_i32(a,uint32(E)+260)
if base.B2i32(aO<0)&base.B2i32(aO&15728640!=7340032)!=0{goto c
}
ad=0
ah:aP=ad+E
aQ= *_i32(a,uint32(aP))
if base.B2i32(aQ<0)&base.B2i32(aQ&15728640!=7340032)!=0{goto c
}
aR= *_i32(a,uint32(aP+4))
if base.B2i32(aR<0)&base.B2i32(aR&15728640!=7340032)!=0{goto c
}
aS=ad+8
if aS!=1024{ad=aS
goto ah
}
ae=0
ai:aT= *_i32(a,uint32(ae+E))
if 0<=aT{goto aj
}
o:aU=ae+4
if aU!=1024{ae=aU
goto ai
}
aV=0
ak:bp=m.G0
m.G0=bp+32
if aV==0{goto n
}
F=w
G=D
goto i
ag:base.Wasm_trap_unreachable()
for{}
c:aV=1
goto ak
aj:bo=Fn35160(m,t,int32(uint32(aT)>>24))
a=m.M
if bo!=0{goto c
}
goto o
goto o
}
func Fn35857(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var bw,r,D,bx,by,bz,bA,ay,bB,n,bC,az,S,E,aA,aB int32
var T,aC,U,aD,V,W,bD,bE,bF,bG,bH,bI,bJ,bK,aE,bL int32
var aF,X,bM,Y,bN,Z,bO,aG,aa,h,c,b,F,G,aH,H int32
var aI,aJ,bP,bQ,aK,bR,bS,aL,bT,ab,aM,s,bU,I,bV,d int32
var bW,bX,ac,t,bY,aN,bZ,aO,aP,b0,b1,b2,aQ,u,f,e int32
var i,aR,v,aS,aT,J,aU,b3,ad,K,b4,aV,w,b5,x,L int32
var b6,ae,af,aW,N,aX,b7,aY,b8,b9,ca,aZ,ag,a0,a1,a2 int32
var a3,ah,a4,a5,ai,cb,a6,a7,aj,cc,ak,al,am,a8,an,g int32
var a9,ao,ba,O,cd,bb,y,ce,z,P,cf,ap,aq,bc,Q,bd int32
var cg,ch,be,bf,ci,o,cj,bg,ar,R,bh,bi,as,bj,at,bk int32
var au,av,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,bl,cv,bm int32
var bn,cw,cx,bo,cy,bp,cz,bq,br,cA,cB,j,cC,aw,bs,cD int32
var bt,cE,cF,cG,cH,bu,cI,k,A,p,l,q,B,C,ax,bv int32
var cJ,cK,cL,cM int32
_,_,_,_,_,_,_,_,_,_,_=bz,bD,bH,bJ,ck,co,cq,ct,cw,cA,cJ
bw=m.G0
r=bw+ -64
m.G0=r
D= *_i32(a,uint32(l0)+4)
if l3==0{goto t
}
ay=2147483647
bB=m.G0
n=bB-16
m.G0=n
bC= *_i32(a,uint32(l1)+8)
az=int32(*_u16(a,uint32(l1)+4))
S=base.I32_extend16_s(az)
if S<0{goto u
}
E=S>>5
v:if l3<E{goto w
}
aA=E
x:aB=0
if aB<=l3{goto y
}
T=aB
z:if az&17==0{goto A
}
B:V= -2
W=l1+6
g: *_i32(a,uint32(n)+12)=W+T<<1
bD=Fn35510(m,r,0,n+12,V)
a=m.M
bE= *_i32(a,uint32(n)+12)
*_i32(a,uint32(n)+8)=bE
m.G0=n+16
bF= *_i32(a,uint32(D))
bG= *_i32(a,uint32(bF)+20)
bH=m.T0[bG].(func(*base.Module,int32,int32,int32,int32)int32)(m,D,l6,r,l8)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=Fn35521(m,r)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
C:aE=0
bL= *_i32(a,uint32(l8))
if aE<bL{goto d
}
aF=int32(*_u16(a,uint32(l6)+4))
X=base.I32_extend16_s(aF)
if aF&17!=0{Y=aE
goto h
}
if X&2!=0{goto D
}
bM= *_i32(a,uint32(l6)+16)
Y=bM
h:bN= *_i32(a,uint32(l6)+8)
if X<0{goto E
}
Z=X>>5
F:if Z<=l2{goto G
}
bO= *_i32(a,uint32(l0)+8)
if l5!=0{goto H
}
aG=32
I:aa=l6+6
h=Y
c=l2
b=l2
F=Z
G=base.B2i32(bO&aG==0)
J:aH=h+b<<1
H=int32(*_u16(a,uint32(aH)))
if l4!=0{goto i
}
if H&65535!=46{goto i
}
aI=b-c
aJ=Fn35866(m,l0,l6,c,aI,l5,l7,l8)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *_i32(a,uint32(l7)+4)
aK=0
*_i32(a,uint32(l7)+4)=aK
bR= *_i32(a,uint32(l7))
*_i32(a,uint32(l7))=bQ|bR
bS= *_i32(a,uint32(l8))
if aK<bS{goto d
}
aL=int32(*_u16(a,uint32(l6)+4))
if aL&17!=0{ab=0
goto j
}
if aL&2!=0{ab=aa
goto j
}
bT= *_i32(a,uint32(l6)+16)
ab=bT
j:aM=c+aJ+1
A=ab
p=aM
l=aM
q=F-aI+aJ
B=G
e:if l<q{h=A
c=p
b=l
F=q
G=B
goto J
}
C=p
ax=l
K:if ax<=C{goto L
}
bv=0
M:if bv!=0{goto d
}
cJ=Fn35866(m,l0,l6,C,ax-C,l5,l7,l8)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
cL= *_i32(a,uint32(l7))
cM= *_i32(a,uint32(l7)+4)
*_i32(a,uint32(l7))=cL|cM
d:m.G0=r- -64
return l6
t:bx= *_i32(a,uint32(D))
by= *_i32(a,uint32(bx)+12)
bz=m.T0[by].(func(*base.Module,int32,int32,int32,int32)int32)(m,D,l1,l6,l8)
a=m.M
bA=m.ExcPending
if bA==0{goto C
}
a:return 0
u:E=bC
goto v
w:aA=l3
goto x
y:T=aA
goto z
A:aC=E-T
if ay<aC{goto N
}
U=aC
O:if S&2!=0{goto P
}
aD= *_i32(a,uint32(l1)+16)
if aD!=0{V=U
W=aD
goto g
}
goto B
N:U=ay
goto O
P:V=U
W=l1+6
goto g
D:Y=l6+6
goto h
E:Z=bN
goto F
G:C=l2
ax=l2
goto K
H:aG=16
goto I
i:s=H&65535
if uint32(s)<223{k=h
goto b
}
if 8205<uint32(s){goto k
}
if 8203<uint32(s){goto l
}
if s==962{goto l
}
if s!=223{goto k
}
l:bU=1
*_u8(a,uint32(l7)+8)=uint8(bU)
if G==0{k=h
goto b
}
I=0
bV=m.G0
d=bV-128
m.G0=d
bW= *_i32(a,uint32(l8))
if I<bW{j=I
goto c
}
bX= *_i32(a,uint32(l6)+8)
ac=int32(*_i16(a,uint32(l6)+4))
if ac<0{goto Q
}
t=ac>>5
R:if uint32(b)<uint32(t){goto S
}
aO=I
T:aP=Fn35525(m,l6,aO+t)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if aP==0{goto U
}
b1= *_i32(a,uint32(l6)+12)
b2=int32(*_u8(a,uint32(l6)+4))
if b2&2!=0{goto V
}
aQ=b1
W:u=b
f=b
e=t
i=aP
aR=I
v=aQ
X:aS=1
aT=u+aS
J=int32(*_u16(a,uint32(i+u<<(uint(aS)%32))))
if 2<=uint32(J-8204){goto Y
}
a6=1
ak=f
al=e-a6
am=a6
m:a8=aT
an=ak
g=al
a9=i
ao=am
ba=v
Z:if an<g{u=a8
f=an
e=g
i=a9
aR=ao
v=ba
goto X
}
if g< -1{goto n
}
O=int32(*_u16(a,uint32(l6)+4))
if O&16==0{goto n
}
cd= *_i32(a,uint32(l6)+12)
bb=O&2
if bb!=0{goto aa
}
y=cd
ab:if g== -1{goto ac
}
if g<y{goto ad
}
bc=y
ae:Q=bc
af:if Q<=1023{goto ag
}
*_i32(a,uint32(l6)+8)=Q
bd=O| -32
ah:cg=bd&65519
*_u16(a,uint32(l6)+4)=uint16(cg)
n:if ao==0{j=g
goto c
}
ch=2
*_u16(a,uint32(d)+68)=uint16(ch)
*_i32(a,uint32(d)+64)=26254004
be= *_i32(a,uint32(l0)+4)
bf=2147483647
ci=m.G0
o=ci-16
m.G0=o
cj= *_i32(a,uint32(l6)+8)
bg=int32(*_u16(a,uint32(l6)+4))
ar=base.I32_extend16_s(bg)
if ar<0{goto ai
}
R=ar>>5
aj:if c<R{goto ak
}
bh=R
al:bi=0
if bi<=c{goto am
}
as=bi
an:if bg&17==0{goto ao
}
ap:au= -2
av=l6+6
o: *_i32(a,uint32(o)+12)=av+as<<1
ck=Fn35510(m,d,0,o+12,au)
a=m.M
cl= *_i32(a,uint32(o)+12)
*_i32(a,uint32(o)+8)=cl
m.G0=o+16
cm= *_i32(a,uint32(be))
cn= *_i32(a,uint32(cm)+12)
co=m.T0[cn].(func(*base.Module,int32,int32,int32,int32)int32)(m,be,d,d- -64,l8)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq=Fn35521(m,d)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs= *_i32(a,uint32(l8))
if 0<cs{goto aq
}
bl=0
cv= *_i32(a,uint32(d)+72)
bm=int32(*_i16(a,uint32(d)+68))
if bm<bl{goto ar
}
bn=bm>>5
as:cw=Fn35558(m,l6,c,2147483647,d- -64,bl,bn)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
bo=int32(*_u16(a,uint32(l6)+4))
if bo&1!=0{goto at
}
bp=bo
au:cz= *_i32(a,uint32(l6)+8)
bq=base.I32_extend16_s(bp)
if bq<0{goto av
}
br=bq>>5
aw:cA=Fn35521(m,d- -64)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
j=br
c:m.G0=d+128
cC= *_i32(a,uint32(l8))
if 0<cC{goto d
}
aw=0
bs=int32(*_u16(a,uint32(l6)+4))
if bs&17!=0{goto ax
}
if bs&2!=0{goto ay
}
cD= *_i32(a,uint32(l6)+16)
A=cD
p=c
l=b
q=j
B=aw
goto e
b:A=k
p=c
l=b+1
q=F
B=G
goto e
k:if H&63488!=55296{k=h
goto b
}
if H&1024==0{goto az
}
if c==b{goto f
}
cF=int32(*_u16(a,uint32(aH-2)))
if cF&64512==55296{k=h
goto b
}
f:cG= *_i32(a,uint32(l7)+4)
*_i32(a,uint32(l7)+4)=cG|128
Fn35556(m,l6,b,65533)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
bu=int32(*_u16(a,uint32(l6)+4))
if bu&17!=0{k=0
goto b
}
if bu&2!=0{k=aa
goto b
}
cI= *_i32(a,uint32(l6)+16)
k=cI
goto b
Q:t=bX
goto R
S:bY= *_i32(a,uint32(l6)+16)
if ac&2!=0{goto aA
}
aN=bY
aB:bZ=int32(*_u16(a,uint32(b<<1+aN)))
aO=base.B2i32(bZ==223)
goto T
aA:aN=l6+6
goto aB
U: *_i32(a,uint32(l8))=7
j=t
goto c
V:aQ=29
goto W
aC:aj=1
cc=963
*_u16(a,uint32(i+f<<(uint(aj)%32)))=uint16(cc)
ak=f+aj
al=e
am=aj
goto m
aD: *_i32(a,uint32(l8))=7
j=e
goto c
aE:a7=1
*_u16(a,uint32(i+f<<(uint(a7)%32)))=uint16(J)
ak=f+a7
al=e
am=aR
goto m
Y:if J==962{goto aC
}
if J!=223{goto aE
}
aU=1
b3=115
*_u16(a,uint32(i+f<<(uint(aU)%32)))=uint16(b3)
ad=f+aU
if u!=f{goto aF
}
if e==v{goto aG
}
ag=i
a0=v
aH:a1=ag+ad<<1
a2=e-ad
if a2<=0{goto p
}
a3=a2<<1
if a3==0{goto p
}
base.MemoryCopy(m,a1+2,a1,a3)
p:ah=ag
a4=a0
a5=u+2
aI:ai=1
cb=115
*_u16(a,uint32(ah+ad<<(uint(ai)%32)))=uint16(cb)
a8=a5
an=f+2
g=e+ai
a9=ah
ao=ai
ba=a4
goto Z
aF:ah=i
a4=v
a5=aT
goto aI
aG:if e< -1{goto q
}
K=int32(*_u16(a,uint32(l6)+4))
if K&16==0{goto q
}
b4= *_i32(a,uint32(l6)+12)
aV=K&2
if aV!=0{goto aJ
}
w=b4
aK:if e== -1{goto aL
}
if e<w{goto aM
}
aW=w
aN:N=aW
aO:if N<=1023{goto aP
}
*_i32(a,uint32(l6)+8)=N
aX=K| -32
aQ:b7=aX&65519
*_u16(a,uint32(l6)+4)=uint16(b7)
q:aY=Fn35525(m,l6,e+1)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if aY==0{goto aD
}
b9= *_i32(a,uint32(l6)+12)
ca=int32(*_u8(a,uint32(l6)+4))
if ca&2!=0{goto aR
}
aZ=b9
aS:ag=aY
a0=aZ
goto aH
aJ:w=29
goto aK
aL:b5= *_i32(a,uint32(l6)+16)
if aV!=0{goto aT
}
x=b5
aU:if w<=0{af=x
goto r
}
L=x
aV:b6=int32(*_u16(a,uint32(L)))
if b6==0{af=L
goto r
}
ae=L+2
if uint32(ae)<uint32(x+w<<1){L=ae
goto aV
}
af=ae
r:N=(af-x)>>1
goto aO
aT:x=l6+6
goto aU
aM:aW=e
goto aN
aP:aX=K&31|N<<5
goto aQ
aR:aZ=29
goto aS
aa:y=29
goto ab
ac:ce= *_i32(a,uint32(l6)+16)
if bb!=0{goto aW
}
z=ce
aX:if y<=0{aq=z
goto s
}
P=z
aY:cf=int32(*_u16(a,uint32(P)))
if cf==0{aq=P
goto s
}
ap=P+2
if uint32(ap)<uint32(z+y<<1){P=ap
goto aY
}
aq=ap
s:Q=(aq-z)>>1
goto af
aW:z=l6+6
goto aX
ad:bc=g
goto ae
ag:bd=O&31|Q<<5
goto ah
ai:R=cj
goto aj
ak:bh=c
goto al
am:as=bh
goto an
ao:bj=R-as
if bf<bj{goto aZ
}
at=bj
a0:if ar&2!=0{goto a1
}
bk= *_i32(a,uint32(l6)+16)
if bk!=0{au=at
av=bk
goto o
}
goto ap
aZ:at=bf
goto a0
a1:au=at
av=l6+6
goto o
aq:ct=Fn35521(m,d- -64)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
j=g
goto c
ar:bn=cv
goto as
at: *_i32(a,uint32(l8))=7
cy=int32(*_u16(a,uint32(l6)+4))
bp=cy
goto au
av:br=cz
goto aw
ax:A=0
p=c
l=b
q=j
B=aw
goto e
ay:A=aa
p=c
l=b
q=j
B=aw
goto e
az:bt=b+1
if bt==F{goto f
}
cE=int32(*_u16(a,uint32(h+bt<<1)))
if cE&64512!=56320{goto f
}
k=h
goto b
L:bv=C
goto M
}
func Fn35862(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var s,ab,ac,ad,b,ae,e,t,C,af,ag,ah,ai,aj,ak,al int32
var i,am,an,d,c,u,D,j,ao,ap,E,F,aq,ar,as,at int32
var au,av,v,G,H,f,w,aw,I,ax,ay,az,aA,aB,J,K int32
var aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,L,aN,aO,aP,aQ int32
var aR,aS,aT,aU,x,y,N,O,z,aV,aW,aX,aY,aZ,a0,h int32
var a1,P,a2,k,o,Q,a3,p,q,a4,R,a5,S,a6,a7,a8 int32
var a9,T,ba,U,g,l,V,n,W,X,r,Y,Z,A,B,bb int32
var bc int32
var aa,bd,be int64
_,_,_,_,_,_,_=ax,az,aO,aQ,aX,aZ,bb
s=0
ab=m.G0
ac=m.G4
if ab-ac<65536{goto o
}
ad=m.G0
b=ad-448
m.G0=b
ae= *_i32(a,uint32(l6))
if 0<ae{goto g
}
e= *_i32(a,uint32(l1)+4)
t= *_i32(a,uint32(l1))
if t!=0{goto i
}
if e==0{goto i
}
*_i32(a,uint32(l6))=1
g:m.G0=b+448
return
o:base.Wasm_trap_unreachable()
for{}
i:C=0
*_u16(a,uint32(l5)+8)=uint16(C)
*_i64(a,uint32(l5))=0
af=1
*_u8(a,uint32(l5)+10)=uint8(af)
if e==C{goto p
}
aj=2
*_u16(a,uint32(b)+388)=uint16(aj)
*_i32(a,uint32(b)+384)=26254004
if e<=256{goto q
}
aa= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+32)=aa
*_i64(a,uint32(b)+24)=aa
Fn35523(m,b+128,b+24)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
I=0
ax=Fn35857(m,l0,b+128,I,I,l2,l3,b+384,l5,l6)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn35521(m,b+128)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
h=s
r:Fn35547(m,b+384,l4)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if l2!=0{goto b
}
if l3==0{goto b
}
P=0
a2= *_i32(a,uint32(b)+392)
k=int32(*_i16(a,uint32(b)+388))
if k<P{goto s
}
o=k>>5
t:Q=o+h
if Q<254{goto b
}
if k&17!=0{p=P
goto j
}
if k&2!=0{goto u
}
a3= *_i32(a,uint32(b)+400)
p=a3
j:q=p
v:if uint32(q)<uint32(p+o<<1){goto w
}
if Q!=254{goto k
}
if 253<h{goto b
}
R=253-h
if uint32(o)<=uint32(R){goto k
}
a5= *_i32(a,uint32(b)+400)
if k&2!=0{goto x
}
S=a5
y:a6=int32(*_u16(a,uint32(R<<1+S)))
if a6==46{goto b
}
k:a7= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=a7|4
b:a8=int32(*_u8(a,uint32(l5)+9))
if a8==0{goto c
}
a9= *_i32(a,uint32(l6))
if 0<a9{goto c
}
T= *_i32(a,uint32(l5))
if T&1984!=0{goto c
}
ba=int32(*_u8(a,uint32(l5)+10))
if ba!=0{goto z
}
A: *_i32(a,uint32(l5))=T|2048
c:bb=Fn35521(m,b+384)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto g
p: *_i32(a,uint32(l5))=1
ag= *_i32(a,uint32(l4))
ah= *_i32(a,uint32(ag)+16)
m.T0[ah].(func(*base.Module,int32))(m,l4)
a=m.M
ai=m.ExcPending
if ai==0{goto g
}
a:return
d:aL= *_i32(a,uint32(l5))
aM= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5))=aL|aM
L=d-c
*_i32(a,uint32(b)+56)=L
*_i32(a,uint32(b)+52)=c+i
bd= *_i64(a,uint32(b)+52)
*_i64(a,uint32(b)+16)=bd
Fn35523(m,b+60,b+16)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=Fn35529(m,b+384,b+60)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=Fn35521(m,b+60)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(l4))
aT= *_i32(a,uint32(aS)+8)
m.T0[aT].(func(*base.Module,int32,int32,int32))(m,l4,i,c)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
x=b+44
y= *_i32(a,uint32(l1)+4)
if c<y{goto B
}
N=y
C:O=0
if O<=c{goto D
}
z=O
E: *_i32(a,uint32(x)+4)=y-z
aV= *_i32(a,uint32(l1))
*_i32(a,uint32(x))=aV+z
be= *_i64(a,uint32(x))
*_i64(a,uint32(b)+8)=be
Fn35523(m,b+60,b+8)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=Fn35857(m,l0,b+60,0,L,l2,l3,b+384,l5,l6)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn35521(m,b+60)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
h=c
goto r
F:if l3==0{goto e
}
if 64<=e-f{goto G
}
H:if l2!=0{goto e
}
J=w-1
if uint32(J)<253{goto e
}
K=253
if base.B2i32(uint32(J)<=uint32(K))&base.B2i32(K<f)!=0{goto e
}
aC= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=aC|4
e:aD= *_i32(a,uint32(l5))
aE= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5))=aD|aE
aF= *_i32(a,uint32(l4))
aG= *_i32(a,uint32(aF)+8)
m.T0[aG].(func(*base.Module,int32,int32,int32))(m,l4,i,e)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(l4))
aJ= *_i32(a,uint32(aI)+16)
m.T0[aJ].(func(*base.Module,int32))(m,l4)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto c
q:ak= *_i32(a,uint32(l4))
al= *_i32(a,uint32(ak)+12)
i=m.T0[al].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l4,e,e+20,b+128,256,b+124)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l0)+8)
d=s
c=s
I:u=d+t
D=int32(*_u8(a,uint32(u)))
j=base.I32_extend8_s(D)
if j<0{goto d
}
if uint32(j-65)<=25{goto J
}
ap=int32(*_i8(a,uint32(j)+uint32(_consts[108])))
E=0
if an&2!=0{goto K
}
F=E
L:if F!=0{goto d
}
*_u8(a,uint32(d+i))=uint8(j)
switch D-45{case 0:goto M
case 1:goto N
default:f=c
}
f:w=d+1
if w!=e{d=w
c=f
goto I
}
goto F
J:ao=j|32
*_u8(a,uint32(d+i))=uint8(ao)
f=c
goto f
K:F=base.B2i32(ap<E)
goto L
N:if l2!=0{goto d
}
au= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=0
av= *_i32(a,uint32(l5))
v=au|base.B2i32(d==c)
if 63<d-c{goto O
}
G=v
P:if l3!=0{goto Q
}
H=v
R: *_i32(a,uint32(l5))=av|H
f=d+1
goto f
M:if c+3==d{goto S
}
T:if d==c{goto U
}
V:if d!=e-1{goto W
}
X:at= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=at|16
f=c
goto f
S:aq=int32(*_u8(a,uint32(u-1)))
if aq==45{goto d
}
goto T
U:ar= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=ar|8
goto V
W:as=int32(*_u8(a,uint32(u+1)))
if as!=46{f=c
goto f
}
goto X
O:G=v|2
goto P
Q:H=G
goto R
G:aB= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=aB|2
goto H
B:N=c
goto C
D:z=N
goto E
s:o=a2
goto t
u:p=b+390
goto j
w:a4=int32(*_u16(a,uint32(q)))
if uint32(a4)<=127{q=q+2
goto v
}
goto b
x:S=b+390
goto y
z:if h<=0{goto c
}
U=0
g=U
l=U
Y:V=g+t
n=int32(*_i8(a,uint32(V)))
if n==46{goto Z
}
if g==l{goto aa
}
if 32<n{r=l
goto h
}
X=0
if 27<n{A=X
goto l
}
if uint32((n-9)&255)<5{A=X
goto l
}
r=l
h:Y=1
Z=g+Y
if h!=Z{g=Z
l=r
goto Y
}
A=Y
l:B=A
m:if B!=0{goto c
}
goto A
Z:if g<=l{goto n
}
W=int32(*_u8(a,uint32(V-1)))
if uint32((W-48)&255)<10{goto n
}
if!(uint32((W&-33-65)&255)<=25){B=0
goto m
}
n:r=g+1
goto h
aa:if uint32((n&223-65)&255)<26{r=g
goto h
}
B=0
goto m
}
func Fn36267(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var bh,b,bi,bj,bk,bl,bm,W,X,c,d,bn,bo,bp,bq,p int32
var br,bs,Y,y,z,Z,bt,A,aa,ab,ac,B,C,ad,g,h int32
var ae,bu,af,bv,ag,bw,ah,bx,ai,by,aj,bz,ak,bA,al,bB int32
var r,am,an,ao,s,D,E,bC,bD,bE,t,bF,ap,F,G,aq int32
var bG,H,ar,as,at,I,au,i,j,bH,av,bI,aw,bJ,ax,bK int32
var ay,bL,az,bM,aA,bN,aB,aC,bO,aD,aE,u,aF,aG,J,bP int32
var aH,K,v,bQ,q,bR,aI,L,N,aJ,bS,O,aK,aL,aM,P int32
var Q,aN,k,l,aO,bT,aP,bU,aQ,bV,aR,bW,aS,bX,aT,bY int32
var aU,bZ,aV,b0,w,aW,aX,aY,b1,b2,b3,b4,b5,b6,b7,b8 int32
var b9,ca,cb,cc,R,x,cd,aZ,S,T,a0,ce,U,a1,a2,a3 int32
var V,a4,n,o,cf,a5,cg,a6,ch,a7,ci,a8,cj,a9,ck,ba int32
var cl,bb,bc,cm,bd,be,cn,bf,e,f,bg,co int32
_,_=bD,cb
bh=m.G0
b=bh-32
m.G0=b
*_i32(a,uint32(b)+20)=l5
bi=Fn37964(m,l0,256,l4,l5)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi+(l3-l2)<<2+4<256{goto e
}
f:m.G0=b+32
return
a:return
e:bk=Fn37997(m,l0)
a=m.M
*_i32(a,uint32(bk+l0))=3088442
bl=Fn36244(m,27952672,l0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
W=bl+l0
if uint32(l2)<uint32(l3){goto g
}
bg=W
h:co=47
*_u16(a,uint32(bg))=uint16(co)
goto f
g:X=b+25
c=W
d=l2
i:bn= *_i32(a,uint32(l1))
bo=m.T0[bn].(func(*base.Module,int32)int32)(m,d)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo!=1{goto j
}
J=int32(*_u8(a,uint32(d)))
if J!=47{goto k
}
b1=92
*_u8(a,uint32(c))=uint8(b1)
b2=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(c)+1)=uint8(b2)
bf=c+2
l:e=bf
f=d+1
b:if uint32(f)<uint32(l3){c=e
d=f
goto i
}
bg=e
goto h
j:bq= *_i32(a,uint32(l1))
p=m.T0[bq].(func(*base.Module,int32)int32)(m,d)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(l1)+12)
if bs!=1{goto m
}
if p<=0{e=c
f=d
goto b
}
Y=p&7
if Y==0{goto n
}
y=c
z=d
Z=Y
o:bt=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(y))=uint8(bt)
A=1
aa=y+A
ab=z+A
ac=Z-A
if ac!=0{y=aa
z=ab
Z=ac
goto o
}
B=aa
C=ab
ad=p& -8
p:if uint32(p)<8{e=B
f=C
goto b
}
g=B
h=C
ae=ad+8
q:bu=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(g))=uint8(bu)
af=1
bv=int32(*_u8(a,uint32(h+af)))
*_u8(a,uint32(g+af))=uint8(bv)
ag=2
bw=int32(*_u8(a,uint32(h+ag)))
*_u8(a,uint32(g+ag))=uint8(bw)
ah=3
bx=int32(*_u8(a,uint32(h+ah)))
*_u8(a,uint32(g+ah))=uint8(bx)
ai=4
by=int32(*_u8(a,uint32(h+ai)))
*_u8(a,uint32(g+ai))=uint8(by)
aj=5
bz=int32(*_u8(a,uint32(h+aj)))
*_u8(a,uint32(g+aj))=uint8(bz)
ak=6
bA=int32(*_u8(a,uint32(h+ak)))
*_u8(a,uint32(g+ak))=uint8(bA)
al=7
bB=int32(*_u8(a,uint32(h+al)))
*_u8(a,uint32(g+al))=uint8(bB)
r=8
am=g+r
an=h+r
ao=ae-r
if r<ao{g=am
h=an
ae=ao
goto q
}
e=am
f=an
goto b
r:s=c
D=d
E=p
s:bC=int32(*_u8(a,uint32(D)))
*_i32(a,uint32(b)+16)=bC
bD=Fn37958(m,b+26,5,8432143,b+16)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
t=Fn36244(m,27952672,b+26)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if t<=0{u=s
goto c
}
ap=t&7
if ap==0{goto t
}
F=s
G=b+26
aq=ap
u:bG=int32(*_u8(a,uint32(G)))
*_u8(a,uint32(F))=uint8(bG)
H=1
ar=F+H
as=G+H
at=aq-H
if at!=0{F=ar
G=as
aq=at
goto u
}
I=ar
au=as
v:if uint32(t)<8{u=I
goto c
}
i=I
j=au
w:bH=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(i))=uint8(bH)
av=1
bI=int32(*_u8(a,uint32(j+av)))
*_u8(a,uint32(i+av))=uint8(bI)
aw=2
bJ=int32(*_u8(a,uint32(j+aw)))
*_u8(a,uint32(i+aw))=uint8(bJ)
ax=3
bK=int32(*_u8(a,uint32(j+ax)))
*_u8(a,uint32(i+ax))=uint8(bK)
ay=4
bL=int32(*_u8(a,uint32(j+ay)))
*_u8(a,uint32(i+ay))=uint8(bL)
az=5
bM=int32(*_u8(a,uint32(j+az)))
*_u8(a,uint32(i+az))=uint8(bM)
aA=6
bN=int32(*_u8(a,uint32(j+aA)))
*_u8(a,uint32(i+aA))=uint8(bN)
aB=7
aC=j+aB
bO=int32(*_u8(a,uint32(aC)))
*_u8(a,uint32(i+aB))=uint8(bO)
aD=8
aE=i+aD
if t+X!=aC{i=aE
j=j+aD
goto w
}
u=aE
c:aF=1
aG=D+aF
if 2<=uint32(E){s=u
D=aG
E=E-aF
goto s
}
e=u
f=aG
goto b
m:if 0<p{goto r
}
e=c
f=d
goto b
n:B=c
C=d
ad=p
goto p
t:I=s
au=b+26
goto v
x:b3= *_i32(a,uint32(l1)+48)
b4=m.T0[b3].(func(*base.Module,int32,int32)int32)(m,J,7)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4!=0{goto d
}
b6=int32(*_u8(a,uint32(d)))
b7= *_i32(a,uint32(l1)+48)
b8=m.T0[b7].(func(*base.Module,int32,int32)int32)(m,b6,9)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8!=0{goto d
}
ca=int32(*_u8(a,uint32(d)))
*_i32(a,uint32(b))=ca
cb=Fn37958(m,b+26,5,8432143,b)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
R=d+1
x=Fn36244(m,27952672,b+26)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if x<=0{e=c
f=R
goto b
}
aZ=x&7
if aZ==0{goto y
}
S=c
T=b+26
a0=aZ
z:ce=int32(*_u8(a,uint32(T)))
*_u8(a,uint32(S))=uint8(ce)
U=1
a1=S+U
a2=T+U
a3=a0-U
if a3!=0{S=a1
T=a2
a0=a3
goto z
}
V=a1
a4=a2
A:if uint32(x)<8{e=V
f=R
goto b
}
n=V
o=a4
B:cf=int32(*_u8(a,uint32(o)))
*_u8(a,uint32(n))=uint8(cf)
a5=1
cg=int32(*_u8(a,uint32(o+a5)))
*_u8(a,uint32(n+a5))=uint8(cg)
a6=2
ch=int32(*_u8(a,uint32(o+a6)))
*_u8(a,uint32(n+a6))=uint8(ch)
a7=3
ci=int32(*_u8(a,uint32(o+a7)))
*_u8(a,uint32(n+a7))=uint8(ci)
a8=4
cj=int32(*_u8(a,uint32(o+a8)))
*_u8(a,uint32(n+a8))=uint8(cj)
a9=5
ck=int32(*_u8(a,uint32(o+a9)))
*_u8(a,uint32(n+a9))=uint8(ck)
ba=6
cl=int32(*_u8(a,uint32(o+ba)))
*_u8(a,uint32(n+ba))=uint8(cl)
bb=7
bc=o+bb
cm=int32(*_u8(a,uint32(bc)))
*_u8(a,uint32(n+bb))=uint8(cm)
bd=8
be=n+bd
if x+X!=bc{n=be
o=o+bd
goto B
}
e=be
f=R
goto b
k:if J!=92{goto x
}
bP=92
*_u8(a,uint32(c))=uint8(bP)
aH=1
K=c+aH
v=d+aH
bQ= *_i32(a,uint32(l1))
q=m.T0[bQ].(func(*base.Module,int32)int32)(m,v)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if q<=0{e=K
f=v
goto b
}
aI=q&7
if aI==0{goto C
}
L=K
N=v
aJ=aI
D:bS=int32(*_u8(a,uint32(N)))
*_u8(a,uint32(L))=uint8(bS)
O=1
aK=L+O
aL=N+O
aM=aJ-O
if aM!=0{L=aK
N=aL
aJ=aM
goto D
}
P=aK
Q=aL
aN=q& -8
E:if uint32(q)<8{e=P
f=Q
goto b
}
k=P
l=Q
aO=aN+8
F:bT=int32(*_u8(a,uint32(l)))
*_u8(a,uint32(k))=uint8(bT)
aP=1
bU=int32(*_u8(a,uint32(l+aP)))
*_u8(a,uint32(k+aP))=uint8(bU)
aQ=2
bV=int32(*_u8(a,uint32(l+aQ)))
*_u8(a,uint32(k+aQ))=uint8(bV)
aR=3
bW=int32(*_u8(a,uint32(l+aR)))
*_u8(a,uint32(k+aR))=uint8(bW)
aS=4
bX=int32(*_u8(a,uint32(l+aS)))
*_u8(a,uint32(k+aS))=uint8(bX)
aT=5
bY=int32(*_u8(a,uint32(l+aT)))
*_u8(a,uint32(k+aT))=uint8(bY)
aU=6
bZ=int32(*_u8(a,uint32(l+aU)))
*_u8(a,uint32(k+aU))=uint8(bZ)
aV=7
b0=int32(*_u8(a,uint32(l+aV)))
*_u8(a,uint32(k+aV))=uint8(b0)
w=8
aW=k+w
aX=l+w
aY=aO-w
if w<aY{k=aW
l=aX
aO=aY
goto F
}
e=aW
f=aX
goto b
C:P=K
Q=v
aN=q
goto E
d:cn=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(c))=uint8(cn)
bf=c+1
goto l
y:V=c
a4=b+26
goto A
}
func Fn36990(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var gr,b,da,A,db,dc,bU,dd,bV,de,df,dg,dh,bW,bX,bY int32
var di,B,dj,dk,bZ,dl,b0,dm,dn,do,dp,b1,b2,dq,C,dr int32
var ds,b3,dt,b4,du,dv,dw,dx,b5,b6,dy,a8,dz,a9,dA,b7 int32
var dB,ba,dC,b8,dD,bb,dE,dF,dG,dH,dI,b9,ca,cb,cc,cd int32
var ce,cf,cg,ch,ci,dJ,dK,gs,gt,gu,gv,gw,gx,gy,gz,gA int32
var gB,dL,dM,dN,dO,dP,dQ,dR,dS,dT,cj,bc,c,d,ad,bd int32
var gC,ck,gD,be,ae,dU,gE,bf,gF,af,gG,ag,cl,gH,dV,gI int32
var dW,gJ,dX,ah,gK,cm,gL,cn,gM,dY,ai,co,gN,gO,gP,aj int32
var gQ,gR,gS,ak,gT,gU,gV,al,gW,dZ,gX,gY,am,gZ,g0,g1 int32
var bg,g2,g3,g4,g5,d0,g6,j,cp,bh,g7,g8,g9,ha,hb,hc int32
var hd,he,hf,hg,hh,hi,d1,hj,d2,d3,cq,d4,d5,d6,cr,d7 int32
var d8,d9,cs,ea,ct,eb,ec,cu,bi,e,f,an,bj,hk,cv,hl int32
var bk,ao,ed,hm,bl,hn,ap,ho,aq,cw,hp,ee,hq,ef,hr,eg int32
var ar,hs,cx,ht,cy,hu,eh,as,cz,hv,hw,hx,at,hy,hz,hA int32
var au,hB,hC,hD,av,hE,ei,hF,hG,aw,hH,hI,hJ,bm,hK,hL int32
var hM,hN,ej,hO,k,cA,bn,hP,hQ,hR,hS,hT,hU,hV,hW,hX int32
var hY,hZ,h0,ek,h1,el,em,en,cB,eo,ep,eq,cC,er,es,et int32
var cD,eu,cE,ev,ew,cF,bo,g,h,ax,bp,h2,cG,h3,bq,ay int32
var ex,h4,br,h5,az,h6,aA,cH,h7,ey,h8,ez,h9,eA,aB,ia int32
var cI,ib,cJ,ic,eB,aC,cK,id,ie,ig,aD,ih,ii,ij,aE,ik int32
var il,im,aF,in,eC,io,ip,aG,iq,ir,is,bs,it,iu,iv,iw int32
var eD,ix,l,cL,bt,iy,iz,iA,iB,iC,iD,iE,iF,iG,iH,iI int32
var iJ,eE,iK,cM,bu,eF,cN,bv,eG,eH,bw,eI,cO,bx,eJ,eK int32
var by,eL,cP,bz,eM,bA,eN,bB,eO,eP,iL,iM,iN,iO,iP,iQ int32
var iR,iS,iT,bC,n,eQ,iU,bD,bE,bF,bG,bH,bI,bJ,bK,bL int32
var W,eR,eS,eT,eU,eV,eW,eX,eY,cQ,cR,o,p,aH,cS,iV int32
var eZ,iW,cT,aI,iX,cU,iY,bM,iZ,aJ,e0,i0,i1,i2,aK,i3 int32
var e1,i4,e2,i5,aL,e3,i6,i7,i8,aM,i9,ja,jb,aN,jc,jd int32
var je,aO,jf,jg,jh,aP,ji,jj,jk,bN,jl,jm,jn,jo,i,jp int32
var q int32
var D,cV,E,X,Y,r,J,s,K,bO,t,cW,bP,aQ,aR,cX int64
var e4,L,e5,N,e6,aS,e7,aT,e8,e9,aU,jq,fa,cY,cZ,fb int64
var fc,fd,fe,ff,fg,fh,jr,fi,fj,aV,js,fk,fl,jt,fm,fn int64
var fo,ju,fp,fq,fr,jv,jw,fs,ft,jx,fu,fv,jy,jz,F,c0 int64
var G,Z,aa,u,O,v,P,bQ,w,c1,bR,aW,aX,c2,fw,Q int64
var fx,R,fy,aY,fz,aZ,fA,fB,a0,jA,fC,c3,c4,fD,fE,fF int64
var fG,fH,fI,fJ,jB,fK,fL,a1,jC,fM,fN,jD,fO,fP,fQ,jE int64
var fR,fS,fT,jF,jG,fU,fV,jH,fW,fX,jI,jJ,H,c5,I,ab int64
var ac,x,S,y,T,bS,z,c6,bT,a2,a3,c7,fY,U,fZ,V int64
var f0,a4,f1,a5,f2,f3,a6,jK,f4,c8,c9,f5,f6,f7,f8,f9 int64
var ga,gb,jL,gc,gd,a7,jM,ge,gf,jN,gg,gh,gi,jO,gj,gk int64
var gl,jP,jQ,gm,gn,jR,gp,gq,jS,jT int64
gr=m.G0
b=gr-320
m.G0=b
da= *_i32(a,uint32(l2+12))
A=1
D=base.I64_extend_i32_s(da<<(uint(A)%32))
cV=base.I64_extend_i32_s(da)
db= *_i32(a,uint32(l2+16))
E=base.I64_extend_i32_s(db)
dc= *_i32(a,uint32(l2+8))
X=base.I64_extend_i32_s(dc<<(uint(A)%32))
bU= *_i32(a,uint32(l2+20))
Y=base.I64_extend_i32_s(bU<<(uint(A)%32))
dd= *_i32(a,uint32(l2+4))
r=base.I64_extend_i32_s(dd<<(uint(A)%32))
bV= *_i32(a,uint32(l2+24))
J=base.I64_extend_i32_s(bV)
de= *_i32(a,uint32(l2))
s=base.I64_extend_i32_s(de<<(uint(A)%32))
df= *_i32(a,uint32(l2+32))
dg=19
K=base.I64_extend_i32_s(df*dg)
bO=base.I64_extend_i32_s(df)
dh= *_i32(a,uint32(l2+36))
bW=38
t=base.I64_extend_i32_s(dh*bW)
bX= *_i32(a,uint32(l2+28))
cW=base.I64_extend_i32_s(bX<<(uint(A)%32))
bP=base.I64_extend_i32_s(bU)
aQ=base.I64_extend_i32_s(dc)
aR=base.I64_extend_i32_s(bX*bW)
cX=base.I64_extend_i32_s(bX)
e4=r*D+aQ*aQ+s*E+aR*cX+K*base.I64_extend_i32_s(bV<<(uint(A)%32))+t*Y
L=33554432
e5=e4+L
N=26
e6=r*E+X*cV+bP*s+K*cW+t*J+e5>>(uint(N)%64)
aS=16777216
e7=e6+aS
aT=25
e8=D*cV+E*X+Y*r+J*s+K*bO+t*cW+e7>>(uint(aT)%64)
e9=e8+L
aU=4227858432
jq=e8-e9&aU
*_u32(a,uint32(b+264))=uint32(jq)
fa=base.I64_extend_i32_s(dd)
cY=base.I64_extend_i32_s(bV*dg)
cZ=base.I64_extend_i32_s(db<<(uint(A)%32))
fb=base.I64_extend_i32_s(de)
fc=base.I64_extend_i32_s(bU*bW)*bP+fb*fb+cY*cZ+D*aR+K*X+r*t
fd=fc+L
fe=Y*cY+s*fa+E*aR+K*D+t*aQ+fd>>(uint(N)%64)
ff=fe+aS
fg=s*aQ+r*fa+cY*J+Y*aR+K*cZ+t*D+ff>>(uint(aT)%64)
fh=fg+L
jr=fg-fh&aU
*_u32(a,uint32(b+248))=uint32(jr)
fi=X*bP+E*D+r*J+s*cX+t*bO+e9>>(uint(N)%64)
fj=fi+aS
aV=4261412864
js=fi-fj&aV
*_u32(a,uint32(b+268))=uint32(js)
fk=s*cV+r*aQ+J*aR+K*Y+t*E+fh>>(uint(N)%64)
fl=fk+aS
jt=fk-fl&aV
*_u32(a,uint32(b+252))=uint32(jt)
fm=base.I64_extend_i32_s(dh)
fn=J*X+E*E+D*Y+r*cW+s*bO+t*fm+fj>>(uint(aT)%64)
fo=fn+L
ju=fn-fo&aU
*_u32(a,uint32(b+272))=uint32(ju)
fp= -67108864
fq=e4-e5&fp+fl>>(uint(aT)%64)
fr=fq+L
jv=e6-e7&aV+int64(uint64(fr)>>(uint(N)%64))
*_u32(a,uint32(b+260))=uint32(jv)
jw=fq-fr&aU
*_u32(a,uint32(b+256))=uint32(jw)
fs=D*J+bP*cZ+X*cX+r*bO+s*fm+fo>>(uint(N)%64)
ft=fs+aS
jx=fs-ft&aV
*_u32(a,uint32(b+276))=uint32(jx)
fu=fc-fd&fp+ft>>(uint(aT)%64)*19
fv=fu+L
jy=fe-ff&aV+int64(uint64(fv)>>(uint(N)%64))
*_u32(a,uint32(b+244))=uint32(jy)
jz=fu-fv&aU
*_u32(a,uint32(b+240))=uint32(jz)
bY=b+240
Fn36970(m,bY,bY,l2)
a=m.M
di= *_i32(a,uint32(b+252))
B=1
F=base.I64_extend_i32_s(di<<(uint(B)%32))
c0=base.I64_extend_i32_s(di)
dj= *_i32(a,uint32(b+256))
G=base.I64_extend_i32_s(dj)
dk= *_i32(a,uint32(b+248))
Z=base.I64_extend_i32_s(dk<<(uint(B)%32))
bZ= *_i32(a,uint32(b+260))
aa=base.I64_extend_i32_s(bZ<<(uint(B)%32))
dl= *_i32(a,uint32(b+244))
u=base.I64_extend_i32_s(dl<<(uint(B)%32))
b0= *_i32(a,uint32(b+264))
O=base.I64_extend_i32_s(b0)
dm= *_i32(a,uint32(bY))
v=base.I64_extend_i32_s(dm<<(uint(B)%32))
dn= *_i32(a,uint32(b+272))
do=19
P=base.I64_extend_i32_s(dn*do)
bQ=base.I64_extend_i32_s(dn)
dp= *_i32(a,uint32(b+276))
b1=38
w=base.I64_extend_i32_s(dp*b1)
b2= *_i32(a,uint32(b+268))
c1=base.I64_extend_i32_s(b2<<(uint(B)%32))
bR=base.I64_extend_i32_s(bZ)
aW=base.I64_extend_i32_s(dk)
aX=base.I64_extend_i32_s(b2*b1)
c2=base.I64_extend_i32_s(b2)
fw=u*F+aW*aW+v*G+aX*c2+P*base.I64_extend_i32_s(b0<<(uint(B)%32))+w*aa
Q=33554432
fx=fw+Q
R=26
fy=u*G+Z*c0+bR*v+P*c1+w*O+fx>>(uint(R)%64)
aY=16777216
fz=fy+aY
aZ=25
fA=F*c0+G*Z+aa*u+O*v+P*bQ+w*c1+fz>>(uint(aZ)%64)
fB=fA+Q
a0=4227858432
jA=fA-fB&a0
*_u32(a,uint32(l0+24))=uint32(jA)
fC=base.I64_extend_i32_s(dl)
c3=base.I64_extend_i32_s(b0*do)
c4=base.I64_extend_i32_s(dj<<(uint(B)%32))
fD=base.I64_extend_i32_s(dm)
fE=base.I64_extend_i32_s(bZ*b1)*bR+fD*fD+c3*c4+F*aX+P*Z+u*w
fF=fE+Q
fG=aa*c3+v*fC+G*aX+P*F+w*aW+fF>>(uint(R)%64)
fH=fG+aY
fI=v*aW+u*fC+c3*O+aa*aX+P*c4+w*F+fH>>(uint(aZ)%64)
fJ=fI+Q
jB=fI-fJ&a0
*_u32(a,uint32(l0+8))=uint32(jB)
fK=Z*bR+G*F+u*O+v*c2+w*bQ+fB>>(uint(R)%64)
fL=fK+aY
a1=4261412864
jC=fK-fL&a1
*_u32(a,uint32(l0+28))=uint32(jC)
fM=v*c0+u*aW+O*aX+P*aa+w*G+fJ>>(uint(R)%64)
fN=fM+aY
jD=fM-fN&a1
*_u32(a,uint32(l0+12))=uint32(jD)
fO=base.I64_extend_i32_s(dp)
fP=O*Z+G*G+F*aa+u*c1+v*bQ+w*fO+fL>>(uint(aZ)%64)
fQ=fP+Q
jE=fP-fQ&a0
*_u32(a,uint32(l0+32))=uint32(jE)
fR= -67108864
fS=fw-fx&fR+fN>>(uint(aZ)%64)
fT=fS+Q
jF=fy-fz&a1+int64(uint64(fT)>>(uint(R)%64))
*_u32(a,uint32(l0+20))=uint32(jF)
jG=fS-fT&a0
*_u32(a,uint32(l0+16))=uint32(jG)
fU=F*O+bR*c4+Z*c2+u*bQ+v*fO+fQ>>(uint(R)%64)
fV=fU+aY
jH=fU-fV&a1
*_u32(a,uint32(l0+36))=uint32(jH)
fW=fE-fF&fR+fV>>(uint(aZ)%64)*19
fX=fW+Q
jI=fG-fH&a1+int64(uint64(fX)>>(uint(R)%64))
*_u32(a,uint32(l0+4))=uint32(jI)
jJ=fW-fX&a0
*_u32(a,uint32(l0))=uint32(jJ)
Fn36970(m,l0,l0,l2)
a=m.M
Fn36970(m,l0,l0,l1)
a=m.M
Fn36972(m,l0,l0)
a=m.M
Fn36970(m,l0,l0,b+240)
a=m.M
Fn36970(m,l0,l0,l1)
a=m.M
dq= *_i32(a,uint32(l0+12))
C=1
H=base.I64_extend_i32_s(dq<<(uint(C)%32))
c5=base.I64_extend_i32_s(dq)
dr= *_i32(a,uint32(l0+16))
I=base.I64_extend_i32_s(dr)
ds= *_i32(a,uint32(l0+8))
ab=base.I64_extend_i32_s(ds<<(uint(C)%32))
b3= *_i32(a,uint32(l0+20))
ac=base.I64_extend_i32_s(b3<<(uint(C)%32))
dt= *_i32(a,uint32(l0+4))
x=base.I64_extend_i32_s(dt<<(uint(C)%32))
b4= *_i32(a,uint32(l0+24))
S=base.I64_extend_i32_s(b4)
du= *_i32(a,uint32(l0))
y=base.I64_extend_i32_s(du<<(uint(C)%32))
dv= *_i32(a,uint32(l0+32))
dw=19
T=base.I64_extend_i32_s(dv*dw)
bS=base.I64_extend_i32_s(dv)
dx= *_i32(a,uint32(l0+36))
b5=38
z=base.I64_extend_i32_s(dx*b5)
b6= *_i32(a,uint32(l0+28))
c6=base.I64_extend_i32_s(b6<<(uint(C)%32))
bT=base.I64_extend_i32_s(b3)
a2=base.I64_extend_i32_s(ds)
a3=base.I64_extend_i32_s(b6*b5)
c7=base.I64_extend_i32_s(b6)
fY=x*H+a2*a2+y*I+a3*c7+T*base.I64_extend_i32_s(b4<<(uint(C)%32))+z*ac
U=33554432
fZ=fY+U
V=26
f0=x*I+ab*c5+bT*y+T*c6+z*S+fZ>>(uint(V)%64)
a4=16777216
f1=f0+a4
a5=25
f2=H*c5+I*ab+ac*x+S*y+T*bS+z*c6+f1>>(uint(a5)%64)
f3=f2+U
a6=4227858432
jK=f2-f3&a6
*_u32(a,uint32(b+216))=uint32(jK)
f4=base.I64_extend_i32_s(dt)
c8=base.I64_extend_i32_s(b4*dw)
c9=base.I64_extend_i32_s(dr<<(uint(C)%32))
f5=base.I64_extend_i32_s(du)
f6=base.I64_extend_i32_s(b3*b5)*bT+f5*f5+c8*c9+H*a3+T*ab+x*z
f7=f6+U
f8=ac*c8+y*f4+I*a3+T*H+z*a2+f7>>(uint(V)%64)
f9=f8+a4
ga=y*a2+x*f4+c8*S+ac*a3+T*c9+z*H+f9>>(uint(a5)%64)
gb=ga+U
jL=ga-gb&a6
*_u32(a,uint32(b+200))=uint32(jL)
gc=ab*bT+I*H+x*S+y*c7+z*bS+f3>>(uint(V)%64)
gd=gc+a4
a7=4261412864
jM=gc-gd&a7
*_u32(a,uint32(b+220))=uint32(jM)
ge=y*c5+x*a2+S*a3+T*ac+z*I+gb>>(uint(V)%64)
gf=ge+a4
jN=ge-gf&a7
*_u32(a,uint32(b+204))=uint32(jN)
gg=base.I64_extend_i32_s(dx)
gh=S*ab+I*I+H*ac+x*c6+y*bS+z*gg+gd>>(uint(a5)%64)
gi=gh+U
jO=gh-gi&a6
*_u32(a,uint32(b+224))=uint32(jO)
gj= -67108864
gk=fY-fZ&gj+gf>>(uint(a5)%64)
gl=gk+U
jP=f0-f1&a7+int64(uint64(gl)>>(uint(V)%64))
*_u32(a,uint32(b+212))=uint32(jP)
jQ=gk-gl&a6
*_u32(a,uint32(b+208))=uint32(jQ)
gm=H*S+bT*c9+ab*c7+x*bS+y*gg+gi>>(uint(V)%64)
gn=gm+a4
jR=gm-gn&a7
*_u32(a,uint32(b+228))=uint32(jR)
gp=f6-f7&gj+gn>>(uint(a5)%64)*19
gq=gp+U
jS=f8-f9&a7+int64(uint64(gq)>>(uint(V)%64))
*_u32(a,uint32(b+196))=uint32(jS)
jT=gp-gq&a6
*_u32(a,uint32(b+192))=uint32(jT)
dy=b+192
Fn36970(m,dy,dy,l2)
a=m.M
a8=4
dz= *_i32(a,uint32(l1+a8))
a9=8
dA= *_i32(a,uint32(l1+a9))
b7=12
dB= *_i32(a,uint32(l1+b7))
ba=16
dC= *_i32(a,uint32(l1+ba))
b8=20
dD= *_i32(a,uint32(l1+b8))
bb=24
dE= *_i32(a,uint32(l1+bb))
dF=28
dG= *_i32(a,uint32(l1+dF))
dH= *_i32(a,uint32(l1+32))
dI= *_i32(a,uint32(l1))
b9= *_i32(a,uint32(b)+192)
ca= *_i32(a,uint32(b)+196)
cb= *_i32(a,uint32(b)+200)
cc= *_i32(a,uint32(b)+204)
cd= *_i32(a,uint32(b)+208)
ce= *_i32(a,uint32(b)+212)
cf= *_i32(a,uint32(b)+216)
cg= *_i32(a,uint32(b)+220)
ch= *_i32(a,uint32(b)+224)
ci= *_i32(a,uint32(b)+228)
dJ= *_i32(a,uint32(l1+36))
*_i32(a,uint32(b)+180)=ci-dJ
*_i32(a,uint32(b)+176)=ch-dH
*_i32(a,uint32(b)+172)=cg-dG
*_i32(a,uint32(b)+168)=cf-dE
*_i32(a,uint32(b)+164)=ce-dD
*_i32(a,uint32(b)+160)=cd-dC
*_i32(a,uint32(b)+156)=cc-dB
*_i32(a,uint32(b)+152)=cb-dA
*_i32(a,uint32(b)+148)=ca-dz
*_i32(a,uint32(b)+144)=b9-dI
*_i32(a,uint32(b)+132)=ci+dJ
*_i32(a,uint32(b)+128)=ch+dH
*_i32(a,uint32(b)+124)=cg+dG
*_i32(a,uint32(b)+120)=cf+dE
*_i32(a,uint32(b)+116)=ce+dD
*_i32(a,uint32(b)+112)=cd+dC
*_i32(a,uint32(b)+108)=cc+dB
*_i32(a,uint32(b)+104)=cb+dA
*_i32(a,uint32(b)+100)=dz+ca
*_i32(a,uint32(b)+96)=b9+dI
dK=26719056
Fn36970(m,b+48,l1,dK)
a=m.M
gs= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+84)=ci+gs
gt= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+80)=ch+gt
gu= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=cg+gu
gv= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=cf+gv
gw= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+68)=ce+gw
gx= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+64)=cd+gx
gy= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=cc+gy
gz= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=cb+gz
gA= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=ca+gA
gB= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=b9+gB
dL= *_i32(a,uint32(b+176))
dM= *_i32(a,uint32(b+172))
dN= *_i32(a,uint32(b+168))
dO= *_i32(a,uint32(b+164))
dP= *_i32(a,uint32(b+160))
dQ= *_i32(a,uint32(b+156))
dR= *_i32(a,uint32(b+152))
dS= *_i32(a,uint32(b+148))
dT= *_i32(a,uint32(b+144))
cj= *_i32(a,uint32(b+180))
bc=19
c=25
d=26
ad=((dL+(dM+(dN+(dO+(dP+(dQ+(dR+(dS+(dT+int32(uint32(cj*bc+16777216)>>(uint(c)%32)))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32)+cj)>>(uint(c)%32)*bc+dT
*_u8(a,uint32(b))=uint8(ad)
bd=2
gC=int32(uint32(ad)>>(uint(ba)%32))
*_u8(a,uint32(b+bd))=uint8(gC)
ck=1
gD=int32(uint32(ad)>>(uint(a9)%32))
*_u8(a,uint32(b+ck))=uint8(gD)
be=5
ae=dS+ad>>(uint(d)%32)
dU=14
gE=int32(uint32(ae)>>(uint(dU)%32))
*_u8(a,uint32(b+be))=uint8(gE)
bf=6
gF=int32(uint32(ae)>>(uint(bf)%32))
*_u8(a,uint32(b+a8))=uint8(gF)
af=3
gG=int32(uint32(ad)>>(uint(bb)%32))&af|ae<<(uint(bd)%32)
*_u8(a,uint32(b+af))=uint8(gG)
ag=dR+ae>>(uint(c)%32)
cl=13
gH=int32(uint32(ag)>>(uint(cl)%32))
*_u8(a,uint32(b+a9))=uint8(gH)
dV=7
gI=int32(uint32(ag)>>(uint(be)%32))
*_u8(a,uint32(b+dV))=uint8(gI)
dW=22
gJ=ag<<(uint(af)%32)|int32(uint32(ae&29360128)>>(uint(dW)%32))
*_u8(a,uint32(b+bf))=uint8(gJ)
dX=11
ah=dQ+ag>>(uint(d)%32)
gK=int32(uint32(ah)>>(uint(dX)%32))
*_u8(a,uint32(b+dX))=uint8(gK)
cm=10
gL=int32(uint32(ah)>>(uint(af)%32))
*_u8(a,uint32(b+cm))=uint8(gL)
cn=21
gM=ah<<(uint(be)%32)|int32(uint32(ag&65011712)>>(uint(cn)%32))
*_u8(a,uint32(b+9))=uint8(gM)
dY=15
ai=dP+ah>>(uint(c)%32)
co=18
gN=int32(uint32(ai)>>(uint(co)%32))
*_u8(a,uint32(b+dY))=uint8(gN)
gO=int32(uint32(ai)>>(uint(cm)%32))
*_u8(a,uint32(b+dU))=uint8(gO)
gP=int32(uint32(ai)>>(uint(bd)%32))
*_u8(a,uint32(b+cl))=uint8(gP)
aj=dO+ai>>(uint(d)%32)
*_u8(a,uint32(b+ba))=uint8(aj)
gQ=ai<<(uint(bf)%32)|int32(uint32(ah&33030144)>>(uint(bc)%32))
*_u8(a,uint32(b+b7))=uint8(gQ)
gR=int32(uint32(aj)>>(uint(ba)%32))
*_u8(a,uint32(b+co))=uint8(gR)
gS=int32(uint32(aj)>>(uint(a9)%32))
*_u8(a,uint32(b+17))=uint8(gS)
ak=dN+aj>>(uint(c)%32)
gT=int32(uint32(ak)>>(uint(dY)%32))
*_u8(a,uint32(b+cn))=uint8(gT)
gU=int32(uint32(ak)>>(uint(dV)%32))
*_u8(a,uint32(b+b8))=uint8(gU)
gV=int32(uint32(aj)>>(uint(bb)%32))&ck|ak<<(uint(ck)%32)
*_u8(a,uint32(b+bc))=uint8(gV)
al=dM+ak>>(uint(d)%32)
gW=int32(uint32(al)>>(uint(cl)%32))
*_u8(a,uint32(b+bb))=uint8(gW)
dZ=23
gX=int32(uint32(al)>>(uint(be)%32))
*_u8(a,uint32(b+dZ))=uint8(gX)
gY=al<<(uint(af)%32)|int32(uint32(ak&58720256)>>(uint(dZ)%32))
*_u8(a,uint32(b+dW))=uint8(gY)
am=dL+al>>(uint(c)%32)
gZ=int32(uint32(am)>>(uint(b7)%32))
*_u8(a,uint32(b+27))=uint8(gZ)
g0=int32(uint32(am)>>(uint(a8)%32))
*_u8(a,uint32(b+d))=uint8(g0)
g1=am<<(uint(a8)%32)|int32(uint32(al&31457280)>>(uint(cn)%32))
*_u8(a,uint32(b+c))=uint8(g1)
bg=cj+am>>(uint(d)%32)
g2=int32(uint32(bg)>>(uint(cm)%32))
*_u8(a,uint32(b+30))=uint8(g2)
g3=int32(uint32(bg)>>(uint(bd)%32))
*_u8(a,uint32(b+29))=uint8(g3)
g4=int32(uint32(bg&33292288)>>(uint(co)%32))
*_u8(a,uint32(b+31))=uint8(g4)
g5=bg<<(uint(bf)%32)|int32(uint32(am&66060288)>>(uint(b8)%32))
*_u8(a,uint32(b+dF))=uint8(g5)
d0=0
g6=m.G0
j=g6-16
*_u8(a,uint32(j)+15)=uint8(d0)
cp=d0
for{bh=b+cp
g7=int32(*_u8(a,uint32(bh)))
g8=int32(*_u8(a,uint32(j)+15))
g9=g7|g8
*_u8(a,uint32(j)+15)=uint8(g9)
ha=int32(*_u8(a,uint32(bh+1)))
hb=int32(*_u8(a,uint32(j)+15))
hc=ha|hb
*_u8(a,uint32(j)+15)=uint8(hc)
hd=int32(*_u8(a,uint32(bh+2)))
he=int32(*_u8(a,uint32(j)+15))
hf=hd|he
*_u8(a,uint32(j)+15)=uint8(hf)
hg=int32(*_u8(a,uint32(bh+3)))
hh=int32(*_u8(a,uint32(j)+15))
hi=hg|hh
*_u8(a,uint32(j)+15)=uint8(hi)
d1=cp+4
if 32!=d1{cp=d1
continue
}
break
break
}
hj=int32(*_u8(a,uint32(j)+15))
d2= *_i32(a,uint32(b+128))
d3= *_i32(a,uint32(b+124))
cq=24
d4= *_i32(a,uint32(b+120))
d5=20
d6= *_i32(a,uint32(b+116))
cr=16
d7= *_i32(a,uint32(b+112))
d8=12
d9= *_i32(a,uint32(b+108))
cs=8
ea= *_i32(a,uint32(b+104))
ct=4
eb= *_i32(a,uint32(b+100))
ec= *_i32(a,uint32(b+96))
cu= *_i32(a,uint32(b+132))
bi=19
e=25
f=26
an=((d2+(d3+(d4+(d6+(d7+(d9+(ea+(eb+(ec+int32(uint32(cu*bi+16777216)>>(uint(e)%32)))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32)+cu)>>(uint(e)%32)*bi+ec
*_u8(a,uint32(b))=uint8(an)
bj=2
hk=int32(uint32(an)>>(uint(cr)%32))
*_u8(a,uint32(b+bj))=uint8(hk)
cv=1
hl=int32(uint32(an)>>(uint(cs)%32))
*_u8(a,uint32(b+cv))=uint8(hl)
bk=5
ao=eb+an>>(uint(f)%32)
ed=14
hm=int32(uint32(ao)>>(uint(ed)%32))
*_u8(a,uint32(b+bk))=uint8(hm)
bl=6
hn=int32(uint32(ao)>>(uint(bl)%32))
*_u8(a,uint32(b+ct))=uint8(hn)
ap=3
ho=int32(uint32(an)>>(uint(cq)%32))&ap|ao<<(uint(bj)%32)
*_u8(a,uint32(b+ap))=uint8(ho)
aq=ea+ao>>(uint(e)%32)
cw=13
hp=int32(uint32(aq)>>(uint(cw)%32))
*_u8(a,uint32(b+cs))=uint8(hp)
ee=7
hq=int32(uint32(aq)>>(uint(bk)%32))
*_u8(a,uint32(b+ee))=uint8(hq)
ef=22
hr=aq<<(uint(ap)%32)|int32(uint32(ao&29360128)>>(uint(ef)%32))
*_u8(a,uint32(b+bl))=uint8(hr)
eg=11
ar=d9+aq>>(uint(f)%32)
hs=int32(uint32(ar)>>(uint(eg)%32))
*_u8(a,uint32(b+eg))=uint8(hs)
cx=10
ht=int32(uint32(ar)>>(uint(ap)%32))
*_u8(a,uint32(b+cx))=uint8(ht)
cy=21
hu=ar<<(uint(bk)%32)|int32(uint32(aq&65011712)>>(uint(cy)%32))
*_u8(a,uint32(b+9))=uint8(hu)
eh=15
as=d7+ar>>(uint(e)%32)
cz=18
hv=int32(uint32(as)>>(uint(cz)%32))
*_u8(a,uint32(b+eh))=uint8(hv)
hw=int32(uint32(as)>>(uint(cx)%32))
*_u8(a,uint32(b+ed))=uint8(hw)
hx=int32(uint32(as)>>(uint(bj)%32))
*_u8(a,uint32(b+cw))=uint8(hx)
at=d6+as>>(uint(f)%32)
*_u8(a,uint32(b+cr))=uint8(at)
hy=as<<(uint(bl)%32)|int32(uint32(ar&33030144)>>(uint(bi)%32))
*_u8(a,uint32(b+d8))=uint8(hy)
hz=int32(uint32(at)>>(uint(cr)%32))
*_u8(a,uint32(b+cz))=uint8(hz)
hA=int32(uint32(at)>>(uint(cs)%32))
*_u8(a,uint32(b+17))=uint8(hA)
au=d4+at>>(uint(e)%32)
hB=int32(uint32(au)>>(uint(eh)%32))
*_u8(a,uint32(b+cy))=uint8(hB)
hC=int32(uint32(au)>>(uint(ee)%32))
*_u8(a,uint32(b+d5))=uint8(hC)
hD=int32(uint32(at)>>(uint(cq)%32))&cv|au<<(uint(cv)%32)
*_u8(a,uint32(b+bi))=uint8(hD)
av=d3+au>>(uint(f)%32)
hE=int32(uint32(av)>>(uint(cw)%32))
*_u8(a,uint32(b+cq))=uint8(hE)
ei=23
hF=int32(uint32(av)>>(uint(bk)%32))
*_u8(a,uint32(b+ei))=uint8(hF)
hG=av<<(uint(ap)%32)|int32(uint32(au&58720256)>>(uint(ei)%32))
*_u8(a,uint32(b+ef))=uint8(hG)
aw=d2+av>>(uint(e)%32)
hH=int32(uint32(aw)>>(uint(d8)%32))
*_u8(a,uint32(b+27))=uint8(hH)
hI=int32(uint32(aw)>>(uint(ct)%32))
*_u8(a,uint32(b+f))=uint8(hI)
hJ=aw<<(uint(ct)%32)|int32(uint32(av&31457280)>>(uint(cy)%32))
*_u8(a,uint32(b+e))=uint8(hJ)
bm=cu+aw>>(uint(f)%32)
hK=int32(uint32(bm)>>(uint(cx)%32))
*_u8(a,uint32(b+30))=uint8(hK)
hL=int32(uint32(bm)>>(uint(bj)%32))
*_u8(a,uint32(b+29))=uint8(hL)
hM=int32(uint32(bm&33292288)>>(uint(cz)%32))
*_u8(a,uint32(b+31))=uint8(hM)
hN=bm<<(uint(bl)%32)|int32(uint32(aw&66060288)>>(uint(d5)%32))
*_u8(a,uint32(b+28))=uint8(hN)
ej=0
hO=m.G0
k=hO-16
*_u8(a,uint32(k)+15)=uint8(ej)
cA=ej
for{bn=b+cA
hP=int32(*_u8(a,uint32(bn)))
hQ=int32(*_u8(a,uint32(k)+15))
hR=hP|hQ
*_u8(a,uint32(k)+15)=uint8(hR)
hS=int32(*_u8(a,uint32(bn+1)))
hT=int32(*_u8(a,uint32(k)+15))
hU=hS|hT
*_u8(a,uint32(k)+15)=uint8(hU)
hV=int32(*_u8(a,uint32(bn+2)))
hW=int32(*_u8(a,uint32(k)+15))
hX=hV|hW
*_u8(a,uint32(k)+15)=uint8(hX)
hY=int32(*_u8(a,uint32(bn+3)))
hZ=int32(*_u8(a,uint32(k)+15))
h0=hY|hZ
*_u8(a,uint32(k)+15)=uint8(h0)
ek=cA+4
if 32!=ek{cA=ek
continue
}
break
break
}
h1=int32(*_u8(a,uint32(k)+15))
el=int32(uint32(h1-1)>>31)
em= *_i32(a,uint32(b+80))
en= *_i32(a,uint32(b+76))
cB=24
eo= *_i32(a,uint32(b+72))
ep=20
eq= *_i32(a,uint32(b+68))
cC=16
er= *_i32(a,uint32(b+64))
es=12
et= *_i32(a,uint32(b+60))
cD=8
eu= *_i32(a,uint32(b+56))
cE=4
ev= *_i32(a,uint32(b+52))
ew= *_i32(a,uint32(b+48))
cF= *_i32(a,uint32(b+84))
bo=19
g=25
h=26
ax=((em+(en+(eo+(eq+(er+(et+(eu+(ev+(ew+int32(uint32(cF*bo+16777216)>>(uint(g)%32)))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32)+cF)>>(uint(g)%32)*bo+ew
*_u8(a,uint32(b))=uint8(ax)
bp=2
h2=int32(uint32(ax)>>(uint(cC)%32))
*_u8(a,uint32(b+bp))=uint8(h2)
cG=1
h3=int32(uint32(ax)>>(uint(cD)%32))
*_u8(a,uint32(b+cG))=uint8(h3)
bq=5
ay=ev+ax>>(uint(h)%32)
ex=14
h4=int32(uint32(ay)>>(uint(ex)%32))
*_u8(a,uint32(b+bq))=uint8(h4)
br=6
h5=int32(uint32(ay)>>(uint(br)%32))
*_u8(a,uint32(b+cE))=uint8(h5)
az=3
h6=int32(uint32(ax)>>(uint(cB)%32))&az|ay<<(uint(bp)%32)
*_u8(a,uint32(b+az))=uint8(h6)
aA=eu+ay>>(uint(g)%32)
cH=13
h7=int32(uint32(aA)>>(uint(cH)%32))
*_u8(a,uint32(b+cD))=uint8(h7)
ey=7
h8=int32(uint32(aA)>>(uint(bq)%32))
*_u8(a,uint32(b+ey))=uint8(h8)
ez=22
h9=aA<<(uint(az)%32)|int32(uint32(ay&29360128)>>(uint(ez)%32))
*_u8(a,uint32(b+br))=uint8(h9)
eA=11
aB=et+aA>>(uint(h)%32)
ia=int32(uint32(aB)>>(uint(eA)%32))
*_u8(a,uint32(b+eA))=uint8(ia)
cI=10
ib=int32(uint32(aB)>>(uint(az)%32))
*_u8(a,uint32(b+cI))=uint8(ib)
cJ=21
ic=aB<<(uint(bq)%32)|int32(uint32(aA&65011712)>>(uint(cJ)%32))
*_u8(a,uint32(b+9))=uint8(ic)
eB=15
aC=er+aB>>(uint(g)%32)
cK=18
id=int32(uint32(aC)>>(uint(cK)%32))
*_u8(a,uint32(b+eB))=uint8(id)
ie=int32(uint32(aC)>>(uint(cI)%32))
*_u8(a,uint32(b+ex))=uint8(ie)
ig=int32(uint32(aC)>>(uint(bp)%32))
*_u8(a,uint32(b+cH))=uint8(ig)
aD=eq+aC>>(uint(h)%32)
*_u8(a,uint32(b+cC))=uint8(aD)
ih=aC<<(uint(br)%32)|int32(uint32(aB&33030144)>>(uint(bo)%32))
*_u8(a,uint32(b+es))=uint8(ih)
ii=int32(uint32(aD)>>(uint(cC)%32))
*_u8(a,uint32(b+cK))=uint8(ii)
ij=int32(uint32(aD)>>(uint(cD)%32))
*_u8(a,uint32(b+17))=uint8(ij)
aE=eo+aD>>(uint(g)%32)
ik=int32(uint32(aE)>>(uint(eB)%32))
*_u8(a,uint32(b+cJ))=uint8(ik)
il=int32(uint32(aE)>>(uint(ey)%32))
*_u8(a,uint32(b+ep))=uint8(il)
im=int32(uint32(aD)>>(uint(cB)%32))&cG|aE<<(uint(cG)%32)
*_u8(a,uint32(b+bo))=uint8(im)
aF=en+aE>>(uint(h)%32)
in=int32(uint32(aF)>>(uint(cH)%32))
*_u8(a,uint32(b+cB))=uint8(in)
eC=23
io=int32(uint32(aF)>>(uint(bq)%32))
*_u8(a,uint32(b+eC))=uint8(io)
ip=aF<<(uint(az)%32)|int32(uint32(aE&58720256)>>(uint(eC)%32))
*_u8(a,uint32(b+ez))=uint8(ip)
aG=em+aF>>(uint(g)%32)
iq=int32(uint32(aG)>>(uint(es)%32))
*_u8(a,uint32(b+27))=uint8(iq)
ir=int32(uint32(aG)>>(uint(cE)%32))
*_u8(a,uint32(b+h))=uint8(ir)
is=aG<<(uint(cE)%32)|int32(uint32(aF&31457280)>>(uint(cJ)%32))
*_u8(a,uint32(b+g))=uint8(is)
bs=cF+aG>>(uint(h)%32)
it=int32(uint32(bs)>>(uint(cI)%32))
*_u8(a,uint32(b+30))=uint8(it)
iu=int32(uint32(bs)>>(uint(bp)%32))
*_u8(a,uint32(b+29))=uint8(iu)
iv=int32(uint32(bs&33292288)>>(uint(cK)%32))
*_u8(a,uint32(b+31))=uint8(iv)
iw=bs<<(uint(br)%32)|int32(uint32(aG&66060288)>>(uint(ep)%32))
*_u8(a,uint32(b+28))=uint8(iw)
eD=0
ix=m.G0
l=ix-16
*_u8(a,uint32(l)+15)=uint8(eD)
cL=eD
for{bt=b+cL
iy=int32(*_u8(a,uint32(bt)))
iz=int32(*_u8(a,uint32(l)+15))
iA=iy|iz
*_u8(a,uint32(l)+15)=uint8(iA)
iB=int32(*_u8(a,uint32(bt+1)))
iC=int32(*_u8(a,uint32(l)+15))
iD=iB|iC
*_u8(a,uint32(l)+15)=uint8(iD)
iE=int32(*_u8(a,uint32(bt+2)))
iF=int32(*_u8(a,uint32(l)+15))
iG=iE|iF
*_u8(a,uint32(l)+15)=uint8(iG)
iH=int32(*_u8(a,uint32(bt+3)))
iI=int32(*_u8(a,uint32(l)+15))
iJ=iH|iI
*_u8(a,uint32(l)+15)=uint8(iJ)
eE=cL+4
if 32!=eE{cL=eE
continue
}
break
break
}
iK=int32(*_u8(a,uint32(l)+15))
Fn36970(m,b,l0,dK)
a=m.M
cM=4
bu=l0+cM
eF= *_i32(a,uint32(bu))
cN=8
bv=l0+cN
eG= *_i32(a,uint32(bv))
eH=12
bw=l0+eH
eI= *_i32(a,uint32(bw))
cO=16
bx=l0+cO
eJ= *_i32(a,uint32(bx))
eK=20
by=l0+eK
eL= *_i32(a,uint32(by))
cP=24
bz=l0+cP
eM= *_i32(a,uint32(bz))
bA=l0+28
eN= *_i32(a,uint32(bA))
bB=l0+32
eO= *_i32(a,uint32(bB))
eP= *_i32(a,uint32(l0))
iL= *_i32(a,uint32(b))
iM= *_i32(a,uint32(b)+4)
iN= *_i32(a,uint32(b)+8)
iO= *_i32(a,uint32(b)+12)
iP= *_i32(a,uint32(b)+16)
iQ= *_i32(a,uint32(b)+20)
iR= *_i32(a,uint32(b)+24)
iS= *_i32(a,uint32(b)+28)
iT= *_i32(a,uint32(b)+32)
bC=l0+36
n=0-(int32(uint32(iK-1)>>31)|el)
eQ= *_i32(a,uint32(bC))
iU= *_i32(a,uint32(b)+36)
bD=n&(eQ^iU)^eQ
*_i32(a,uint32(bC))=bD
bE=eO^(eO^iT)&n
*_i32(a,uint32(bB))=bE
bF=eN^(eN^iS)&n
*_i32(a,uint32(bA))=bF
bG=eM^(eM^iR)&n
*_i32(a,uint32(bz))=bG
bH=eL^(eL^iQ)&n
*_i32(a,uint32(by))=bH
bI=eJ^(eJ^iP)&n
*_i32(a,uint32(bx))=bI
bJ=eI^(eI^iO)&n
*_i32(a,uint32(bw))=bJ
bK=eG^(eG^iN)&n
*_i32(a,uint32(bv))=bK
bL=eF^(eF^iM)&n
*_i32(a,uint32(bu))=bL
W=eP^(eP^iL)&n
*_i32(a,uint32(l0))=W
eR= *_i32(a,uint32(bB))
eS= *_i32(a,uint32(bA))
eT= *_i32(a,uint32(bz))
eU= *_i32(a,uint32(by))
eV= *_i32(a,uint32(bx))
eW= *_i32(a,uint32(bw))
eX= *_i32(a,uint32(bv))
eY= *_i32(a,uint32(bu))
cQ= *_i32(a,uint32(bC))
cR=19
o=25
p=26
aH=((eR+(eS+(eT+(eU+(eV+(eW+(eX+(eY+(W+int32(uint32(cQ*cR+16777216)>>(uint(o)%32)))>>(uint(p)%32))>>(uint(o)%32))>>(uint(p)%32))>>(uint(o)%32))>>(uint(p)%32))>>(uint(o)%32))>>(uint(p)%32))>>(uint(o)%32))>>(uint(p)%32)+cQ)>>(uint(o)%32)*cR+W
*_u8(a,uint32(b+288))=uint8(aH)
cS=2
iV=int32(uint32(aH)>>(uint(cO)%32))
*_u8(a,uint32(b+290))=uint8(iV)
eZ=1
iW=int32(uint32(aH)>>(uint(cN)%32))
*_u8(a,uint32(b+289))=uint8(iW)
cT=5
aI=eY+aH>>(uint(p)%32)
iX=int32(uint32(aI)>>14)
*_u8(a,uint32(b+293))=uint8(iX)
cU=6
iY=int32(uint32(aI)>>(uint(cU)%32))
*_u8(a,uint32(b+292))=uint8(iY)
bM=3
iZ=int32(uint32(aH)>>(uint(cP)%32))&bM|aI<<(uint(cS)%32)
*_u8(a,uint32(b+291))=uint8(iZ)
aJ=eX+aI>>(uint(o)%32)
e0=13
i0=int32(uint32(aJ)>>(uint(e0)%32))
*_u8(a,uint32(b+296))=uint8(i0)
i1=int32(uint32(aJ)>>(uint(cT)%32))
*_u8(a,uint32(b+295))=uint8(i1)
i2=aJ<<(uint(bM)%32)|int32(uint32(aI&29360128)>>22)
*_u8(a,uint32(b+294))=uint8(i2)
aK=eW+aJ>>(uint(p)%32)
i3=int32(uint32(aK)>>11)
*_u8(a,uint32(b+299))=uint8(i3)
e1=10
i4=int32(uint32(aK)>>(uint(bM)%32))
*_u8(a,uint32(b+298))=uint8(i4)
e2=21
i5=aK<<(uint(cT)%32)|int32(uint32(aJ&65011712)>>(uint(e2)%32))
*_u8(a,uint32(b+297))=uint8(i5)
aL=eV+aK>>(uint(o)%32)
e3=18
i6=int32(uint32(aL)>>(uint(e3)%32))
*_u8(a,uint32(b+303))=uint8(i6)
i7=int32(uint32(aL)>>(uint(e1)%32))
*_u8(a,uint32(b+302))=uint8(i7)
i8=int32(uint32(aL)>>(uint(cS)%32))
*_u8(a,uint32(b+301))=uint8(i8)
aM=eU+aL>>(uint(p)%32)
*_u8(a,uint32(b+304))=uint8(aM)
i9=aL<<(uint(cU)%32)|int32(uint32(aK&33030144)>>(uint(cR)%32))
*_u8(a,uint32(b+300))=uint8(i9)
ja=int32(uint32(aM)>>(uint(cO)%32))
*_u8(a,uint32(b+306))=uint8(ja)
jb=int32(uint32(aM)>>(uint(cN)%32))
*_u8(a,uint32(b+305))=uint8(jb)
aN=eT+aM>>(uint(o)%32)
jc=int32(uint32(aN)>>15)
*_u8(a,uint32(b+309))=uint8(jc)
jd=int32(uint32(aN)>>7)
*_u8(a,uint32(b+308))=uint8(jd)
je=int32(uint32(aM)>>(uint(cP)%32))&eZ|aN<<(uint(eZ)%32)
*_u8(a,uint32(b+307))=uint8(je)
aO=eS+aN>>(uint(p)%32)
jf=int32(uint32(aO)>>(uint(e0)%32))
*_u8(a,uint32(b+312))=uint8(jf)
jg=int32(uint32(aO)>>(uint(cT)%32))
*_u8(a,uint32(b+311))=uint8(jg)
jh=aO<<(uint(bM)%32)|int32(uint32(aN&58720256)>>23)
*_u8(a,uint32(b+310))=uint8(jh)
aP=eR+aO>>(uint(o)%32)
ji=int32(uint32(aP)>>(uint(eH)%32))
*_u8(a,uint32(b+315))=uint8(ji)
jj=int32(uint32(aP)>>(uint(cM)%32))
*_u8(a,uint32(b+314))=uint8(jj)
jk=aP<<(uint(cM)%32)|int32(uint32(aO&31457280)>>(uint(e2)%32))
*_u8(a,uint32(b+313))=uint8(jk)
bN=cQ+aP>>(uint(p)%32)
jl=int32(uint32(bN)>>(uint(e1)%32))
*_u8(a,uint32(b+318))=uint8(jl)
jm=int32(uint32(bN)>>(uint(cS)%32))
*_u8(a,uint32(b+317))=uint8(jm)
jn=int32(uint32(bN&33292288)>>(uint(e3)%32))
*_u8(a,uint32(b+319))=uint8(jn)
jo=bN<<(uint(cU)%32)|int32(uint32(aP&66060288)>>(uint(eK)%32))
*_u8(a,uint32(b+316))=uint8(jo)
i=0
jp=int32(*_u8(a,uint32(b)+288))
q=i-jp&1
*_i32(a,uint32(bC))=q&(bD^(i-bD))^bD
*_i32(a,uint32(bB))=(bE^(i-bE))&q^bE
*_i32(a,uint32(bA))=(bF^(i-bF))&q^bF
*_i32(a,uint32(bz))=(bG^(i-bG))&q^bG
*_i32(a,uint32(by))=(bH^(i-bH))&q^bH
*_i32(a,uint32(bx))=(bI^(i-bI))&q^bI
*_i32(a,uint32(bw))=(bJ^(i-bJ))&q^bJ
*_i32(a,uint32(bv))=(bK^(i-bK))&q^bK
*_i32(a,uint32(bu))=(bL^(i-bL))&q^bL
*_i32(a,uint32(l0))=(W^(i-W))&q^W
m.G0=b+320
return el|int32(uint32(hj-1)>>31)
}
func Fn37009(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64){a:=m.M
var bw,d,J,K,bx,by,L,N,O,P,Q,R,S,T,U,V int32
var W,X,p,q,k,l,Y,n,bz,Z,c,b,r,s,t,u int32
var v,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,e int32
var ao,ap,f,aq,ar,g,as,at,h,au,av,aw,ax,ay,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ int32
var w,x,y,aR,aS,aT,aU,aV,aW,aX,aY,z,A,B,aZ,a0 int32
var a1,a2,a3,a4,a5,C,D,E,a6,a7,a8,a9,ba,bb,F,G int32
var H,bc,bd,be,bA,bf,bB,bg,bC,bh,bD,bi,bE,bj,bF,bk int32
var bG,bl,bH,bm,bI,bn,bJ,bo,bK,bp,bL,bq,bM,br,bN,bs int32
var bO,bP,I,bt,o,bQ,bu,bv int32
var j,i int64
bw=m.G0
d=bw+ -64
J= *_i32(a,uint32(l0+60))
K= *_i32(a,uint32(l0+56))
bx= *_i32(a,uint32(l0+52))
by= *_i32(a,uint32(l0+48))
L= *_i32(a,uint32(l0+44))
N= *_i32(a,uint32(l0+40))
O= *_i32(a,uint32(l0+36))
P= *_i32(a,uint32(l0+32))
Q= *_i32(a,uint32(l0+28))
R= *_i32(a,uint32(l0+24))
S= *_i32(a,uint32(l0+20))
T= *_i32(a,uint32(l0+16))
U= *_i32(a,uint32(l0+12))
V= *_i32(a,uint32(l0+8))
W= *_i32(a,uint32(l0+4))
X= *_i32(a,uint32(l0))
p=l1
q=l2
j=l3
k=bx
l=by
Y=0
for{if 63<uint64(j){c=p
b=q
r=Y
}else{i=0
*_i64(a,uint32(d)+56)=i
*_i64(a,uint32(d)+48)=i
*_i64(a,uint32(d)+40)=i
*_i64(a,uint32(d)+32)=i
*_i64(a,uint32(d)+24)=i
*_i64(a,uint32(d)+16)=i
*_i64(a,uint32(d)+8)=i
*_i64(a,uint32(d))=i
n=0
for{bz=int32(*_u8(a,uint32(p+n)))
*_u8(a,uint32(n+d))=uint8(bz)
Z=n+1
if uint64(base.I64_extend_i32_u(Z))<uint64(j){n=Z
continue
}
break
break
}
c=d
b=d
r=q
}
s=S
t=T
u=R
v=Q
aa=X
ab=W
ac=V
ad=P
ae=N
af=J
ag=k
ah=l
ai=L
aj=U
ak=O
al=K
am= -20
for{an=t+aa
e=16
ao=base.I32_rotl(an^ah,e)
ap=ao+ad
f=12
aq=base.I32_rotl(ap^t,f)
ar=aq+an
g=8
as=base.I32_rotl(ar^ao,g)
at=as+ap
h=7
au=base.I32_rotl(at^aq,h)
av=v+aj
aw=base.I32_rotl(av^af,e)
ax=aw+ai
ay=base.I32_rotl(ax^v,f)
az=ay+av
aA=au+az
aB=u+ac
aC=base.I32_rotl(aB^al,e)
aD=aC+ae
aE=base.I32_rotl(aD^u,f)
aF=aE+aB
aG=base.I32_rotl(aF^aC,g)
aH=base.I32_rotl(aA^aG,e)
aI=s+ab
aJ=base.I32_rotl(aI^ag,e)
aK=aJ+ak
aL=base.I32_rotl(aK^s,f)
aM=aL+aI
aN=base.I32_rotl(aM^aJ,g)
aO=aN+aK
aP=aH+aO
aQ=base.I32_rotl(aP^au,f)
w=aQ+aA
x=base.I32_rotl(w^aH,g)
y=x+aP
aR=base.I32_rotl(y^aQ,h)
aS=base.I32_rotl(aw^az,g)
aT=aS+ax
aU=base.I32_rotl(aT^ay,h)
aV=aU+aF
aW=base.I32_rotl(aV^aN,e)
aX=aW+at
aY=base.I32_rotl(aX^aU,f)
z=aY+aV
A=base.I32_rotl(z^aW,g)
B=A+aX
aZ=base.I32_rotl(B^aY,h)
a0=aD+aG
a1=base.I32_rotl(a0^aE,h)
a2=a1+aM
a3=base.I32_rotl(a2^as,e)
a4=a3+aT
a5=base.I32_rotl(a4^a1,f)
C=a5+a2
D=base.I32_rotl(C^a3,g)
E=D+a4
a6=base.I32_rotl(E^a5,h)
a7=base.I32_rotl(aL^aO,h)
a8=a7+ar
a9=base.I32_rotl(a8^aS,e)
ba=a9+a0
bb=base.I32_rotl(ba^a7,f)
F=bb+a8
G=base.I32_rotl(F^a9,g)
H=G+ba
bc=base.I32_rotl(H^bb,h)
bd=am+2
if bd!=0{s=bc
t=aR
u=a6
v=aZ
aa=F
ab=C
ac=z
ad=B
ae=H
af=G
ag=A
ah=D
ai=E
aj=w
ak=y
al=x
am=bd
continue
}
break
break
}
be=4
bA= *_i32(a,uint32(c+be))
bf=8
bB= *_i32(a,uint32(c+bf))
bg=12
bC= *_i32(a,uint32(c+bg))
bh=16
bD= *_i32(a,uint32(c+bh))
bi=20
bE= *_i32(a,uint32(c+bi))
bj=24
bF= *_i32(a,uint32(c+bj))
bk=28
bG= *_i32(a,uint32(c+bk))
bl=32
bH= *_i32(a,uint32(c+bl))
bm=36
bI= *_i32(a,uint32(c+bm))
bn=40
bJ= *_i32(a,uint32(c+bn))
bo=44
bK= *_i32(a,uint32(c+bo))
bp=48
bL= *_i32(a,uint32(c+bp))
bq=52
bM= *_i32(a,uint32(c+bq))
br=56
bN= *_i32(a,uint32(c+br))
bs=60
bO= *_i32(a,uint32(c+bs))
bP= *_i32(a,uint32(c))
*_i32(a,uint32(b))=bP^(F+X)
*_i32(a,uint32(b+bs))=bO^(G+J)
*_i32(a,uint32(b+br))=bN^(x+K)
*_i32(a,uint32(b+bq))=bM^(A+k)
*_i32(a,uint32(b+bp))=bL^(D+l)
*_i32(a,uint32(b+bo))=bK^(E+L)
*_i32(a,uint32(b+bn))=bJ^(H+N)
*_i32(a,uint32(b+bm))=bI^(y+O)
*_i32(a,uint32(b+bl))=bH^(B+P)
*_i32(a,uint32(b+bk))=bG^(aZ+Q)
*_i32(a,uint32(b+bj))=bF^(a6+R)
*_i32(a,uint32(b+bi))=bE^(bc+S)
*_i32(a,uint32(b+bh))=bD^(aR+T)
*_i32(a,uint32(b+bg))=bC^(w+U)
*_i32(a,uint32(b+bf))=bB^(z+V)
*_i32(a,uint32(b+be))=bA^(C+W)
I=l+1
bt=k+base.B2i32(I==0)
if uint64(j)<=64{break
}
bv= -64
p=c-bv
q=b-bv
j=j+ -64
k=bt
l=I
Y=r
continue
break
}
if uint64(j)<=63{o=0
for{bQ=int32(*_u8(a,uint32(o+b)))
*_u8(a,uint32(o+r))=uint8(bQ)
bu=o+1
if uint32(bu)<uint32(base.I32_wrap_i64(j)){o=bu
continue
}
break
break
}
}else{}
*_i32(a,uint32(l0+52))=bt
*_i32(a,uint32(l0+48))=I
return
}
func Fn37779(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,aP,i,w,x,Z,aQ,aa,ab,ac,l,n,aR,ad,ae,af int32
var o,p,J,y,z,ag,ah,aS,ai,aj,ak,A,B,al,am,an int32
var c,ao,g,K,ap,L,aq,aT,ar,aU,q,as,j,at,r,C int32
var N,O,au,e,P,av,s,f,Q,aV,t,aw,D,k,E,R int32
var ax,ay,h,az,aA,aB,b,aC,aW,aX,aY,aZ,F,aD,a0,a1 int32
var a2,a3,a4,a5,a6,a7,aE,G,aF,aG,u,aH,S,a8,aI,T int32
var a9,aJ,U,V,aK,aL,aM,W,ba,aN,aO,H int32
var bb,I,X,Y,v,bc,bd int64
d=0
if l2==d{goto e
}
bb= *_i64(a,uint32(l2))
if 0<=bb{goto i
}
j: *(*int32)(unsafe.Add(a,_consts[109]))=28
return-1
e:if l1==0{goto f
}
if l1!=1{goto k
}
y=d
z=d
ag=d
l:ah=l0+ag<<3
aS= *_i32(a,uint32(ah))
if aS<0{A=y
B=z
goto c
}
ai=int32(*_u16(a,uint32(ah)+4))
if ai==0{A=y
B=z
goto c
}
aj=ai&65023
ak=0
A=base.B2i32(aj==ak)|y
B=base.B2i32(aj!=ak)|z
c:al=1
if base.B2i32(B&al==0)&(A&al)!=0{goto m
}
am=l1&7
an=0
if 8<=uint32(l1){goto n
}
ap=an
o:L=ap<<3+l0+6
aq=am
p:aT=0
*_u16(a,uint32(L))=uint16(aT)
ar=aq-1
if ar!=0{L=L+8
aq=ar
goto p
}
f:aU=m.G0
q=aU-16
m.G0=q
as=1
j=q-(l1<<(uint(as)%32)|as)*48
m.G0=j
if l1!=0{goto q
}
D=d
r:if l2!=0{goto s
}
E=D
t:R=j-E<<5
m.G0=R
ax=Fn37752(m,j,R,E,q+12)
a=m.M
if ax==0{goto u
}
if E!=0{goto v
}
aO=58
w: *(*int32)(unsafe.Add(a,_consts[109]))=aO
x:H= -1
d:m.G0=q+16
return H
i:aP= *_i32(a,uint32(l2)+8)
if uint32(aP)<1000000000{goto e
}
goto j
m: *(*int32)(unsafe.Add(a,_consts[109]))=52
return-1
k:i=l0
w=d
x=d
Z=d
y:aQ= *_i32(a,uint32(i))
if aQ<0{l=w
n=x
goto g
}
aa=int32(*_u16(a,uint32(i+4)))
if aa==0{l=w
n=x
goto g
}
ab=aa&65023
ac=0
l=base.B2i32(ab==ac)|w
n=base.B2i32(ab!=ac)|x
g:aR= *_i32(a,uint32(i+8))
if aR<0{o=l
p=n
goto h
}
ad=int32(*_u16(a,uint32(i+12)))
if ad==0{o=l
p=n
goto h
}
ae=ad&65023
af=0
o=base.B2i32(ae==af)|l
p=base.B2i32(ae!=af)|n
h:J=Z+2
if l1&-2!=J{i=i+16
w=o
x=p
Z=J
goto y
}
if l1&1==0{A=o
B=p
goto c
}
y=o
z=p
ag=J
goto l
n:c=l0
ao=an
z:g=0
*_u16(a,uint32(c+62))=uint16(g)
*_u16(a,uint32(c+54))=uint16(g)
*_u16(a,uint32(c+46))=uint16(g)
*_u16(a,uint32(c+38))=uint16(g)
*_u16(a,uint32(c+30))=uint16(g)
*_u16(a,uint32(c+22))=uint16(g)
*_u16(a,uint32(c+14))=uint16(g)
*_u16(a,uint32(c+6))=uint16(g)
K=ao+8
if l1&-8!=K{c=c- -64
ao=K
goto z
}
if am==0{goto f
}
ap=K
goto o
q:at=l1
r=d
C=l0
I=base.I64_extend_i32_u(l0)
A:N= *_i32(a,uint32(C))
if N<0{t=r
goto b
}
O=int32(*_u16(a,uint32(C+4)))
au=O&1
if au!=0{goto B
}
s=r
C:if O&2!=0{goto D
}
if O&65023==0{t=s
goto b
}
if au!=0{t=s
goto b
}
*(*int32)(unsafe.Add(a,_consts[109]))=52
goto x
E:D=t
goto r
b:aw=at-1
if aw!=0{at=aw
r=t
C=C+8
I=I+8
goto A
}
goto E
B:e=j+r*48
P=0
*_i32(a,uint32(e)+9)=P
av=1
*_u8(a,uint32(e)+8)=uint8(av)
*_i64(a,uint32(e))=I
*_i32(a,uint32(e)+12)=P
X=0
*_i64(a,uint32(e)+20)=X
*_i32(a,uint32(e)+16)=N
*_i64(a,uint32(e)+28)=X
*_i64(a,uint32(e)+36)=X
*_i32(a,uint32(e)+44)=P
s=r+av
goto C
D:f=j+s*48
Q=0
*_i32(a,uint32(f)+9)=Q
aV=2
*_u8(a,uint32(f)+8)=uint8(aV)
*_i64(a,uint32(f))=I
*_i32(a,uint32(f)+12)=Q
Y=0
*_i64(a,uint32(f)+20)=Y
*_i32(a,uint32(f)+16)=N
*_i64(a,uint32(f)+28)=Y
*_i64(a,uint32(f)+36)=Y
*_i32(a,uint32(f)+44)=Q
t=s+1
goto b
s:k=j+D*48
v=0
*_i64(a,uint32(k))=v
*_i64(a,uint32(k)+8)=v
*_i64(a,uint32(k)+16)=v
*_i64(a,uint32(k)+32)=v
*_i64(a,uint32(k)+40)=v
bc=int64(*_i32(a,uint32(l2)+8))
bd= *_i64(a,uint32(l2))
*_i64(a,uint32(k)+24)=bc+bd*1000000000
E=D+1
goto t
u:ay= *_i32(a,uint32(q)+12)
if ay!=0{goto F
}
G:if l1==0{goto H
}
G=0
if l1!=1{goto I
}
aK=G
aL=G
J:aM=l0+aK<<3
W=int32(*_u16(a,uint32(aM)+6))
if W&8192!=0{goto K
}
aN=W
L:H=aL+base.B2i32(aN!=0)
goto d
F:h=R
az=ay
M:aA=int32(*_u8(a,uint32(h+10)))
aB=1
if uint32(aB)<uint32((aA-aB)&255){goto a
}
b= *_i32(a,uint32(h))
aC=int32(*_u16(a,uint32(h+8)))
switch aC{case 0:goto N
case 1,2,3,4,5,6,7:goto O
case 8:goto P
default:}
if aC==64{goto Q
}
O:aY=int32(*_u16(a,uint32(b)+6))
aZ=aY|4096
*_u16(a,uint32(b)+6)=uint16(aZ)
a:aE=az-1
if aE!=0{h=h+32
az=aE
goto M
}
goto G
Q:a6=int32(*_u16(a,uint32(b)+6))
a7=a6|8192
*_u16(a,uint32(b)+6)=uint16(a7)
goto a
N:F=int32(*_u16(a,uint32(b)+6))
if aA&255==1{goto R
}
a3=F|2
*_u16(a,uint32(b)+6)=uint16(a3)
a4=int32(*_u8(a,uint32(h+24)))
if a4&1==0{goto a
}
a5=F|8194
*_u16(a,uint32(b)+6)=uint16(a5)
goto a
P:aW=int32(*_u16(a,uint32(b)+6))
aX=aW|16384
*_u16(a,uint32(b)+6)=uint16(aX)
goto a
R:aD=1
a0=F|aD
*_u16(a,uint32(b)+6)=uint16(a0)
a1=int32(*_u8(a,uint32(h+24)))
if a1&aD==0{goto a
}
a2=F|8193
*_u16(a,uint32(b)+6)=uint16(a2)
goto a
H:H=0
goto d
I:aF=G
aG=G
u=l0+14
S:aH=u-8
S=int32(*_u16(a,uint32(aH)))
if S&8192!=0{goto T
}
aI=S
U:T=int32(*_u16(a,uint32(u)))
if T&8192!=0{goto V
}
aJ=T
W:U=aG+base.B2i32(aI!=0)+base.B2i32(aJ!=0)
V=aF+2
if l1&-2!=V{aF=V
aG=U
u=u+16
goto S
}
if l1&1==0{H=U
goto d
}
aK=V
aL=U
goto J
T:a8=S&65533
*_u16(a,uint32(aH))=uint16(a8)
aI=1
goto U
V:a9=T&65533
*_u16(a,uint32(u))=uint16(a9)
aJ=1
goto W
K:ba=W&65533
*_u16(a,uint32(aM)+6)=uint16(ba)
aN=1
goto L
v:aO=ax
goto w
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
