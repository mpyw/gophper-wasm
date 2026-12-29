//go:build !arm64 && !amd64

package p182
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p181"
"unsafe"
)
func Fn951(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var T,U,V,c,u,W,i,j,X,Y,v,w,x,Z,aa,y int32
var ab,ac,e,z,ad,ae,A,af,B,ag,C,D,h,ah,E,k int32
var l,ai,aj,ak,F,al,am,an,n,d,ao,ap,o,aq,G,f int32
var ar,H,I,J,K,as,p,at,L,au,N,q,O,P,av,r int32
var aw,ax,Q,ay,az,aA,aB,aC,s,R,S,aD,aE,aF,aG,aH int32
var t,aI,b int32
var aJ,g,aK,aL int64
_=ai
T=m.G0
U=m.G4
if T-U<65536{goto f
}
V=m.G0
c=V-32
m.G0=c
u=int32(*_u8(a,uint32(l1)+8))
if uint32(u)<6{goto g
}
W=int32(*_u8(a,uint32(l0)+9))
if W==1{goto h
}
ac=int32(*_u8(a,uint32(l0)+8))
if ac==1{goto i
}
F=u
j:switch F&255-7{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
default:}
al= *_i32(a,uint32(l0)+4)
am= *_i32(a,uint32(l1))
an= *_i32(a,uint32(am)+16)
*_i32(a,uint32(l0)+4)=al+(an+28)&-8
b=1
a:m.G0=c+32
return b
f:base.Wasm_trap_unreachable()
for{}
g:b=1
goto a
h:i=0
*_i32(a,uint32(c)+16)=i
*_i32(a,uint32(c)+12)=i
j= *_i32(a,uint32(l0))
if j==i{goto o
}
X= *_i32(a,uint32(j)+12)
Y= *_i32(a,uint32(j)+4)
v=X
w=Y
p:x=m.T0[w].(func(*base.Module,int32,int32,int32,int32)int32)(m,c+16,c+12,l1,v)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if x!=0{goto q
}
r:b=base.B2i32(x!=0)
goto a
o:v=0
w=506
goto p
b:return 0
q:aa= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l0)+12)=aa
y= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+16)=y
ab= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ab+(y+28)&-8
goto r
s:b=1
goto a
m:t=0
Fn10898(m,t,2,8958511,t)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
b=t
goto a
l:aH=1
*_u8(a,uint32(l0)+9)=uint8(aH)
b=0
goto a
n:aD= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aD+32
aE= *_i32(a,uint32(l1))
aF=Fn951(m,l0,aE+8)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
b=aF
goto a
k:n=1
d= *_i32(a,uint32(l1))
ao= *_i32(a,uint32(d)+24)
if ao==0{b=n
goto a
}
ap= *_i32(a,uint32(l0)+4)
o=ap+56
*_i32(a,uint32(l0)+4)=o
aq= *_i32(a,uint32(d)+12)
G=aq<<2
f= *_i32(a,uint32(d)+20)
ar=int32(*_u8(a,uint32(d)+8))
if ar&4!=0{goto t
}
*_i32(a,uint32(l0)+4)=(f<<5-G+4)&-8+o
if f==0{b=n
goto a
}
N=0
q=N
O=N
P=f
u:av= *_i32(a,uint32(d)+16)
r=av+q
aw=int32(*_u8(a,uint32(r+8)))
switch aw{case 0:s=P
goto v
default:case 12:goto w
}
Q= *_i32(a,uint32(r+24))
if Q!=0{goto x
}
y:aA=Fn951(m,l0,r)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if aA==0{goto z
}
aC= *_i32(a,uint32(d)+20)
s=aC
v:R=1
S=O+R
if uint32(S)<uint32(s){q=q+32
O=S
P=s
goto u
}
b=R
goto a
i:e=l0+32
aJ=int64(*_u32(a,uint32(l1)))
g=base.I64_rotl(aJ,int64(61))
z=0
ad=int32(*_u8(a,uint32(e)+8))
if ad&4!=0{goto A
}
B= *_i32(a,uint32(e)+16)
ag= *_i32(a,uint32(e)+12)
C= *_i32(a,uint32(B+(ag|base.I32_wrap_i64(g))<<2))
if C== -1{k=z
goto c
}
D=C
B:h=D+B
aL= *_i64(a,uint32(h)+16)
if aL!=g{goto d
}
ah= *_i32(a,uint32(h)+24)
if ah!=0{goto d
}
l=h
e:if l!=0{goto s
}
*_i32(a,uint32(c)+24)=1
ai=Fn13300(m,e,g,c+16)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
ak=int32(*_u8(a,uint32(l1)+8))
F=ak
goto j
c:l=k
goto e
A:aK=int64(*_u32(a,uint32(e)+20))
if uint64(g)<uint64(aK){goto C
}
D:l=0
goto e
C:ae= *_i32(a,uint32(e)+16)
A=ae+base.I32_wrap_i64(g)<<4
af=int32(*_u8(a,uint32(A)+8))
if af!=0{k=A
goto c
}
goto D
E:k=z
goto c
d:E= *_i32(a,uint32(h)+12)
if E!= -1{D=E
goto B
}
goto E
t:H=4
*_i32(a,uint32(l0)+4)=(f<<(uint(H)%32)-G+H)&-8+o
if f==0{b=n
goto a
}
I= -16
J=0
F:K=I+16
as= *_i32(a,uint32(d)+16)
p=Fn951(m,l0,K+as)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if p==0{b=p
goto a
}
L=J+1
au= *_i32(a,uint32(d)+20)
if uint32(L)<uint32(au){I=K
J=L
goto F
}
b=p
goto a
w:ax=1
*_u8(a,uint32(l0)+9)=uint8(ax)
b=0
goto a
x:ay= *_i32(a,uint32(l0)+4)
az= *_i32(a,uint32(Q)+16)
*_i32(a,uint32(l0)+4)=ay+(az+28)&-8
goto y
z:b=0
goto a
}
func Fn1060(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var bv,ai,aj,H,ak,al,I,l,J,am,K,an,L,c,e,N int32
var ao,w,bw,ap,O,x,bx,y,z,aq,A,r,by,ar,P,as int32
var at,n,b,d,au,av,aw,Q,bz,bA,B,bB,ax,R,C,bC int32
var ay,az,aA,S,s,aB,T,U,aC,bD,bE,V,aD,aE,aF,aG int32
var aH,f,g,bF,o,bG,aI,bH,bI,aJ,bJ,bK,aK,bL,bM,aL int32
var bN,bO,aM,bP,bQ,aN,bR,bS,aO,bT,bU,aP,aQ,t,W,D int32
var bV,aR,aS,aT,E,u,aU,X,Y,aV,bW,bX,Z,aW,aX,aY int32
var aa,aZ,h,i,bY,p,bZ,a0,b0,b1,a1,b2,b3,a2,b4,b5 int32
var a3,b6,b7,a4,b8,b9,a5,ca,cb,a6,cc,cd,a7,a8,a9,F int32
var ab,G,ce,ba,bb,bc,ac,v,bd,ad,ae,be,cf,cg,af,bf int32
var bg,bh,bi,bj,j,k,ch,q,ci,bk,cj,ck,bl,cl,cm,bm int32
var cn,co,bn,cp,cq,bo,cr,cs,bp,ct,cu,bq,cv,cw,br,bs int32
var ag,cx,bt,ah,cy,bu int32
bv=int32(*_u8(a,uint32(l1)))
switch bv-43{case 0,2:goto h
default:ai=l1
}
i:aj=ai-1
H=aj
ak=aj
j:al=1
I=ak+al
l=H+al
J=int32(*_u8(a,uint32(l)))
if J==48{H=l
ak=I
goto j
}
if uint32((J-48)&255)<=9{goto k
}
L=J
c=l
l:if base.B2i32(L&255!=46)&base.B2i32(l2!=c)!=0{goto c
}
if L&255==46{goto m
}
if l4!=0{goto n
}
o:as=0
at=0
p:n=0
b=as
d=at
a:if I!=n+c{goto q
}
ag= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(l0))=ag
cx= *_i32(a,uint32(ag)+12)
bt=1
*_i32(a,uint32(ag)+12)=cx+bt
return bt
h:ai=l1+1
goto i
k:am=l
r:K=am+1
an=int32(*_u8(a,uint32(K)))
if uint32((an-48)&255)<10{am=K
goto r
}
L=an
c=K
goto l
d:return bu
c:ah= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(l0))=ah
cy= *_i32(a,uint32(ah)+12)
*_i32(a,uint32(ah)+12)=cy+1
bu=0
goto d
m:e=c+1
if l2!=e{goto s
}
O=0
if l4==O{goto t
}
*_i32(a,uint32(l4))=0
n=O
b=e
d=e
goto a
b:z=y-1
aq=y+c
if l5!=0{goto u
}
if uint32(z)<=uint32(l3){goto v
}
A=l3-z+y
if l3==0{goto w
}
if 2<=A{goto x
}
y:if 0<A{goto z
}
P=A
A:n=P-1
b=P+c
d=e
goto a
B:x=w
C:bx=int32(*_u8(a,uint32(c-1+x)))
if bx==48{goto D
}
y=x
goto b
s:N=0
E:ao=1
w=N+ao
bw=int32(*_u8(a,uint32(c+N+ao)))
if uint32((bw-48)&255)<10{N=w
goto E
}
if w+c!=l2{goto c
}
if l4!=0{goto F
}
G:ap=1
if uint32(w)<2{y=ap
goto b
}
goto B
F: *_i32(a,uint32(l4))=w-1
goto G
t:n=O
b=e
d=e
goto a
D:if base.B2i32(x<3)==0{x=x-1
goto C
}
y=ap
goto b
u:n=z
b=aq
d=e
goto a
v:n=z
b=aq
d=e
goto a
w:as=c+A
at=e
goto p
H:n=r
b=c+(r+1)
d=e
goto a
x:r=l3
I:by=int32(*_u8(a,uint32(r+c)))
if by!=48{goto H
}
ar=1
if 2<r+ar{r=r-ar
goto I
}
goto y
z:P=1
goto A
n: *_i32(a,uint32(l4))=0
goto o
q:au=1
av=c-I
if l==c{goto J
}
aw=av
K:Q=Fn1044(m,aw,n)
a=m.M
bz=m.ExcPending
if bz!=0{goto L
}
*_i32(a,uint32(l0))=Q
bA=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(Q)+16)=base.B2i32(bA==45)
B= *_i32(a,uint32(Q)+8)
if l==c{goto M
}
t=l+av
if uint32(H+5)<=uint32(t){goto N
}
E=B
u=l
O:if uint32(t)<=uint32(u){F=E
goto e
}
aU=(t-u)&7
if aU==0{goto P
}
X=E
Y=u
aV=aU
Q:bW=int32(*_u8(a,uint32(Y)))
bX=bW^48
*_u8(a,uint32(X))=uint8(bX)
Z=1
aW=Y+Z
aX=X+Z
aY=aV-Z
if aY!=0{X=aX
Y=aW
aV=aY
goto Q
}
aa=aX
aZ=aW
R:if 4294967288<uint32(u-t){F=aa
goto e
}
h=aa
i=aZ
S:bY=int32(*_u8(a,uint32(i)))
p=48
bZ=bY^p
*_u8(a,uint32(h))=uint8(bZ)
a0=1
b0=int32(*_u8(a,uint32(i+a0)))
b1=b0^p
*_u8(a,uint32(h+a0))=uint8(b1)
a1=2
b2=int32(*_u8(a,uint32(i+a1)))
b3=b2^p
*_u8(a,uint32(h+a1))=uint8(b3)
a2=3
b4=int32(*_u8(a,uint32(i+a2)))
b5=b4^p
*_u8(a,uint32(h+a2))=uint8(b5)
a3=4
b6=int32(*_u8(a,uint32(i+a3)))
b7=b6^p
*_u8(a,uint32(h+a3))=uint8(b7)
a4=5
b8=int32(*_u8(a,uint32(i+a4)))
b9=b8^p
*_u8(a,uint32(h+a4))=uint8(b9)
a5=6
ca=int32(*_u8(a,uint32(i+a5)))
cb=ca^p
*_u8(a,uint32(h+a5))=uint8(cb)
a6=7
cc=int32(*_u8(a,uint32(i+a6)))
cd=cc^p
*_u8(a,uint32(h+a6))=uint8(cd)
a7=8
a8=h+a7
a9=i+a7
if a9!=t{h=a8
i=a9
goto S
}
F=a8
e:if n==0{bu=au
goto d
}
if uint32(d+4)<=uint32(b){goto T
}
ac=F
v=d
U:if uint32(b)<=uint32(v){goto f
}
bd=(b-v)&7
if bd==0{goto V
}
ad=ac
ae=v
be=bd
W:cf=int32(*_u8(a,uint32(ae)))
cg=cf^48
*_u8(a,uint32(ad))=uint8(cg)
af=1
bf=ae+af
bg=ad+af
bh=be-af
if bh!=0{ad=bg
ae=bf
be=bh
goto W
}
bi=bg
bj=bf
X:if 4294967288<uint32(v-b){goto f
}
j=bi
k=bj
Y:ch=int32(*_u8(a,uint32(k)))
q=48
ci=ch^q
*_u8(a,uint32(j))=uint8(ci)
bk=1
cj=int32(*_u8(a,uint32(k+bk)))
ck=cj^q
*_u8(a,uint32(j+bk))=uint8(ck)
bl=2
cl=int32(*_u8(a,uint32(k+bl)))
cm=cl^q
*_u8(a,uint32(j+bl))=uint8(cm)
bm=3
cn=int32(*_u8(a,uint32(k+bm)))
co=cn^q
*_u8(a,uint32(j+bm))=uint8(co)
bn=4
cp=int32(*_u8(a,uint32(k+bn)))
cq=cp^q
*_u8(a,uint32(j+bn))=uint8(cq)
bo=5
cr=int32(*_u8(a,uint32(k+bo)))
cs=cr^q
*_u8(a,uint32(j+bo))=uint8(cs)
bp=6
ct=int32(*_u8(a,uint32(k+bp)))
cu=ct^q
*_u8(a,uint32(j+bp))=uint8(cu)
bq=7
cv=int32(*_u8(a,uint32(k+bq)))
cw=cv^q
*_u8(a,uint32(j+bq))=uint8(cw)
br=8
bs=k+br
if bs!=b{j=j+br
k=bs
goto Y
}
f:return 1
J:aw=au
goto K
L:return 0
M:bB=0
*_u8(a,uint32(B))=uint8(bB)
ax=B+1
if uint32(d+4)<=uint32(b){goto Z
}
S=ax
s=d
aa:if uint32(b)<=uint32(s){goto g
}
aB=(b-s)&7
if aB==0{goto ab
}
T=S
U=s
aC=aB
ac:bD=int32(*_u8(a,uint32(U)))
bE=bD^48
*_u8(a,uint32(T))=uint8(bE)
V=1
aD=U+V
aE=T+V
aF=aC-V
if aF!=0{T=aE
U=aD
aC=aF
goto ac
}
aG=aE
aH=aD
ad:if 4294967288<uint32(s-b){goto g
}
f=aG
g=aH
ae:bF=int32(*_u8(a,uint32(g)))
o=48
bG=bF^o
*_u8(a,uint32(f))=uint8(bG)
aI=1
bH=int32(*_u8(a,uint32(g+aI)))
bI=bH^o
*_u8(a,uint32(f+aI))=uint8(bI)
aJ=2
bJ=int32(*_u8(a,uint32(g+aJ)))
bK=bJ^o
*_u8(a,uint32(f+aJ))=uint8(bK)
aK=3
bL=int32(*_u8(a,uint32(g+aK)))
bM=bL^o
*_u8(a,uint32(f+aK))=uint8(bM)
aL=4
bN=int32(*_u8(a,uint32(g+aL)))
bO=bN^o
*_u8(a,uint32(f+aL))=uint8(bO)
aM=5
bP=int32(*_u8(a,uint32(g+aM)))
bQ=bP^o
*_u8(a,uint32(f+aM))=uint8(bQ)
aN=6
bR=int32(*_u8(a,uint32(g+aN)))
bS=bR^o
*_u8(a,uint32(f+aN))=uint8(bS)
aO=7
bT=int32(*_u8(a,uint32(g+aO)))
bU=bT^o
*_u8(a,uint32(f+aO))=uint8(bU)
aP=8
aQ=g+aP
if aQ!=b{f=f+aP
g=aQ
goto ae
}
g:return 1
Z:R=ax
C=d
af:bC= *_i32(a,uint32(C))
*_i32(a,uint32(R))=bC^808464432
ay=4
az=C+ay
aA=R+ay
if uint32(C+8)<=uint32(b){R=aA
C=az
goto af
}
S=aA
s=az
goto aa
ab:aG=S
aH=s
goto ad
N:W=B
D=l
ag:bV= *_i32(a,uint32(D))
*_i32(a,uint32(W))=bV^808464432
aR=4
aS=D+aR
aT=W+aR
if uint32(D+8)<=uint32(t){W=aT
D=aS
goto ag
}
E=aT
u=aS
goto O
P:aa=E
aZ=u
goto R
T:ab=F
G=d
ah:ce= *_i32(a,uint32(G))
*_i32(a,uint32(ab))=ce^808464432
ba=4
bb=G+ba
bc=ab+ba
if uint32(G+8)<=uint32(b){ab=bc
G=bb
goto ah
}
ac=bc
v=bb
goto U
V:bi=ac
bj=v
goto X
}
func Fn3036(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aE,b,aF,aG,aH,ab,aI,ac,d,ad,ae,n,e,o,f,p int32
var aJ,aK,q,af,ag,ah,j,k,aL,aM,aN,ai,aj,aO,r,ak int32
var aP,al,am,g,h,an,ao,s,aQ,t,aR,u,aS,v,ap,w int32
var aT,aq,l,aU,x,aV,y,aW,z,ar,A,aX,B,aY,C,aZ int32
var D,E,F,a0,a1,a2,as,G,a3,H,a4,I,a5,J,at,a6 int32
var a7,au,av,a8,a9,aw,c,ba,bb,bc,bd,ax,be,bf,K,bg int32
var L,bh,N,bi,O,ay,P,bj,Q,bk,R,bl,S,az,bm,bn int32
var T,bo,U,bp,V,bq,W,aA,X,br,Y,bs,Z,bt,aa,aB int32
var bu,i,bv,bw,bx,by,bz,aC,aD int32
aE=m.G0
b=aE-48
m.G0=b
aF=int32(*_u8(a,uint32(l1)))
if aF&1==0{goto a
}
aG=int32(*(*uint8)(unsafe.Add(a,_consts[1])))
aH= *(*int32)(unsafe.Add(a,_consts[2]))
if aH!=0{goto q
}
ab=0
r:aI= *(*int32)(unsafe.Add(a,_consts[3]))
if aI!=0{goto s
}
ac=0
t:if(aG|ab|ac)&8!=0{aD= -1
goto u
}
d= *(*int32)(unsafe.Add(a,_consts[4]))
if d==0{goto f
}
ad=9436952
ae=int32(*_u8(a,uint32(d)))
if ae!=0{goto v
}
ah=ad
w:j=ah
k=0
d:aL=Fn37838(m,k)
a=m.M
aM=int32(*_u8(a,uint32(j)))
aN=Fn37838(m,aM)
a=m.M
if aL-aN!=0{goto f
}
ai=59
aj=Fn37989(m,d,ai)
a=m.M
aO=int32(*_u8(a,uint32(aj)))
if aO==ai{goto x
}
r=0
y:if r!=0{goto z
}
ak=0
A:g=d
h=ak
B:an= *_i32(a,uint32(l1))
if an&9!=1{goto C
}
ao=0
D:if ao!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[5]))
if s!=0{goto E
}
F:t= *(*int32)(unsafe.Add(a,_consts[6]))
if t!=0{goto G
}
H:u= *(*int32)(unsafe.Add(a,_consts[7]))
if u!=0{goto I
}
J:v=9370927
g:ap=v
K:w=Fn38006(m,ap,9440391)
a=m.M
if w!=0{goto L
}
if h==0{goto M
}
as=h
N:G= *(*int32)(unsafe.Add(a,_consts[5]))
if G!=0{goto O
}
P:H= *(*int32)(unsafe.Add(a,_consts[6]))
if H!=0{goto Q
}
R:I= *(*int32)(unsafe.Add(a,_consts[7]))
if I!=0{goto S
}
T:J=9370927
h:at=J
U: *_i32(a,uint32(b)+8)=at
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=as
a6=Fn13850(m,b+44,0,8607300,b)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
au=a6
V:av= *_i32(a,uint32(b)+44)
if av==0{goto a
}
a8=Fn11072(m,av,au,0,1)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
if a8!=0{goto a
}
aw=0
*(*uint8)(unsafe.Add(a,_consts[8]))=uint8(aw)
c= *(*int32)(unsafe.Add(a,_consts[3]))
if c==aw{goto a
}
switch int32(3){case 0:goto W
case 1:goto X
case 2:goto Y
case 3:goto Z
case 4:goto aa
default:}
a:ax= *_i32(a,uint32(l1)+12)
if ax==0{goto e
}
be= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=be|1
bf= *_i32(a,uint32(l1)+4)
K= *(*int32)(unsafe.Add(a,_consts[5]))
if K!=0{goto ab
}
ac:L= *(*int32)(unsafe.Add(a,_consts[6]))
if L!=0{goto ad
}
ae:N= *(*int32)(unsafe.Add(a,_consts[7]))
if N!=0{goto af
}
ag:O=9370927
i:ay=O
ah:P= *(*int32)(unsafe.Add(a,_consts[9]))
if P!=0{goto ai
}
aj:Q= *(*int32)(unsafe.Add(a,_consts[10]))
if Q!=0{goto ak
}
al:R= *(*int32)(unsafe.Add(a,_consts[7]))
if R!=0{goto am
}
an:S=9370927
j:az=S
ao:bm=Fn3037(m,bf,ax,b+40,ay,az)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
T= *(*int32)(unsafe.Add(a,_consts[5]))
if T!=0{goto ap
}
aq:U= *(*int32)(unsafe.Add(a,_consts[6]))
if U!=0{goto ar
}
as:V= *(*int32)(unsafe.Add(a,_consts[7]))
if V!=0{goto at
}
au:W=9370927
k:aA=W
av:X= *(*int32)(unsafe.Add(a,_consts[9]))
if X!=0{goto aw
}
ax:Y= *(*int32)(unsafe.Add(a,_consts[10]))
if Y!=0{goto ay
}
az:Z= *(*int32)(unsafe.Add(a,_consts[7]))
if Z!=0{goto aA
}
aB:aa=9370927
l:aB=aa
aC:Fn3040(m,bm,aA,aB)
a=m.M
bu=m.ExcPending
if bu!=0{goto b
}
i= *_i32(a,uint32(b)+40)
if i!=0{goto aD
}
aC=0
*_i32(a,uint32(l1)+28)=aC
*_i32(a,uint32(l1)+20)=aC
e:aD=0
u:m.G0=b+48
return aD
q:ab=16
goto r
s:ac=32
goto t
f:aP=int32(*(*uint8)(unsafe.Add(a,_consts[8])))
if aP==0{goto a
}
al= *(*int32)(unsafe.Add(a,_consts[11]))
if al!=0{goto aE
}
am=8792238
aF:g=am
h=0
goto B
v:n=d+1
e=ad
o=4
f=ae
aG:p=int32(*_u8(a,uint32(e)))
if p==0{j=e
k=f
goto d
}
if o==0{j=e
k=f
goto d
}
if f!=p{goto aH
}
aI:q=1
af=e+q
ag=int32(*_u8(a,uint32(n)))
if ag!=0{n=n+q
e=af
o=o-q
f=ag
goto aG
}
ah=af
goto w
aH:aJ=Fn37838(m,f)
a=m.M
aK=Fn37838(m,p)
a=m.M
if aJ!=aK{j=e
k=f
goto d
}
goto aI
x:r=aj
goto y
z:ak=r-d
goto A
aE:am=al
goto aF
C:ao=an&2
goto D
E:aQ=int32(*_u8(a,uint32(s)))
if aQ!=0{ap=s
goto K
}
goto F
G:aR=int32(*_u8(a,uint32(t)))
if aR!=0{v=t
goto g
}
goto H
I:aS=int32(*_u8(a,uint32(u)))
if aS!=0{v=u
goto g
}
goto J
L:if h==0{goto aJ
}
aq=h
aK:l= *(*int32)(unsafe.Add(a,_consts[5]))
if l==0{goto m
}
aU=int32(*_u8(a,uint32(l)))
if aU==0{goto m
}
E=l
F=w-l
n: *_i32(a,uint32(b)+28)=E
*_i32(a,uint32(b)+24)=F
*_i32(a,uint32(b)+20)=g
*_i32(a,uint32(b)+16)=aq
a0=Fn13850(m,b+44,0,8604553,b+16)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
au=a0
goto V
aJ:aT=Fn37997(m,g)
a=m.M
aq=aT
goto aK
m:x= *(*int32)(unsafe.Add(a,_consts[6]))
if x!=0{goto aL
}
aM:y= *(*int32)(unsafe.Add(a,_consts[7]))
if y!=0{goto aN
}
aO:z=9370927
o:ar=w-z
A= *(*int32)(unsafe.Add(a,_consts[5]))
if A!=0{goto aP
}
aQ:B= *(*int32)(unsafe.Add(a,_consts[6]))
if B!=0{goto aR
}
aS:C= *(*int32)(unsafe.Add(a,_consts[7]))
if C!=0{goto aT
}
aU:D=9370927
p:E=D
F=ar
goto n
aL:aV=int32(*_u8(a,uint32(x)))
if aV!=0{z=x
goto o
}
goto aM
aN:aW=int32(*_u8(a,uint32(y)))
if aW!=0{z=y
goto o
}
goto aO
aP:aX=int32(*_u8(a,uint32(A)))
if aX!=0{E=A
F=ar
goto n
}
goto aQ
aR:aY=int32(*_u8(a,uint32(B)))
if aY!=0{D=B
goto p
}
goto aS
aT:aZ=int32(*_u8(a,uint32(C)))
if aZ!=0{D=C
goto p
}
goto aU
b:return 0
M:a2=Fn37997(m,g)
a=m.M
as=a2
goto N
O:a3=int32(*_u8(a,uint32(G)))
if a3!=0{at=G
goto U
}
goto P
Q:a4=int32(*_u8(a,uint32(H)))
if a4!=0{J=H
goto h
}
goto R
S:a5=int32(*_u8(a,uint32(I)))
if a5!=0{J=I
goto h
}
goto T
c:goto a
aa:bd= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=bd|8192
goto c
Z:bc= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=bc& -81
goto c
Y:bb= *_i32(a,uint32(c)+8)
*_i32(a,0)=bb
goto c
X:ba= *_i32(a,uint32(c)+4)
*_i32(a,0)=ba
goto c
W: *_i32(a,0)=c+32
goto c
ab:bg=int32(*_u8(a,uint32(K)))
if bg!=0{ay=K
goto ah
}
goto ac
ad:bh=int32(*_u8(a,uint32(L)))
if bh!=0{O=L
goto i
}
goto ae
af:bi=int32(*_u8(a,uint32(N)))
if bi!=0{O=N
goto i
}
goto ag
ai:bj=int32(*_u8(a,uint32(P)))
if bj!=0{az=P
goto ao
}
goto aj
ak:bk=int32(*_u8(a,uint32(Q)))
if bk!=0{S=Q
goto j
}
goto al
am:bl=int32(*_u8(a,uint32(R)))
if bl!=0{S=R
goto j
}
goto an
ap:bo=int32(*_u8(a,uint32(T)))
if bo!=0{aA=T
goto av
}
goto aq
ar:bp=int32(*_u8(a,uint32(U)))
if bp!=0{W=U
goto k
}
goto as
at:bq=int32(*_u8(a,uint32(V)))
if bq!=0{W=V
goto k
}
goto au
aw:br=int32(*_u8(a,uint32(X)))
if br!=0{aB=X
goto aC
}
goto ax
ay:bs=int32(*_u8(a,uint32(Y)))
if bs!=0{aa=Y
goto l
}
goto az
aA:bt=int32(*_u8(a,uint32(Z)))
if bt!=0{aa=Z
goto l
}
goto aB
aD:bv= *_i32(a,uint32(i)+16)
bw=Fn11472(m,i+20,bv)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
*_i32(a,uint32(l1)+20)=bw
by= *_i32(a,uint32(i)+16)
*_i32(a,uint32(l1)+28)=by
Fn11415(m,i)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
goto e
goto e
}
func Fn3383(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,v,w,c,l,x,y,z,A,n,o,B,C,D,e,p int32
var E,b,q,F,f,h,G,H,d,I,g,J,K,L,N,O int32
var P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae int32
var af,ag,ah,ai,aj,ak,al,am,an,i,ao,ap,aq,ar,as,j int32
var at,au,k,av,aw,ax,ay,r,az,aA,aB int32
var aC,aD,s int64
var aE,aF,t float64
_=ar
u=m.G0
v=m.G4
if u-v<65536{goto f
}
w=m.G0
c=w-32
m.G0=c
l=0
*_i32(a,uint32(c)+16)=l
Fn3096(m,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+28)
z=int32(*_u8(a,uint32(l0)+24))
A= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(c)+4)=A
n=16
*_i32(a,uint32(c))=c+n
*_i32(a,uint32(c)+8)=c+24
*_i32(a,uint32(c)+12)=c+20
if z==8{goto g
}
o=0
h:B=Fn11539(m,y,o,8746799,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B== -1{goto c
}
D= *_i32(a,uint32(c)+16)
e= *_i32(a,uint32(D))
p=e-16
Fn3096(m,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b= *_i32(a,uint32(e-8))
if b==0{goto i
}
f= *_i32(a,uint32(c)+24)
if uint32(f)<=19{goto j
}
*_i32(a,uint32(e-12))=16
d:r=e-12
az= *_i32(a,uint32(r))
*(*int32)(unsafe.Add(a,_consts[13]))=az
aA= *_i32(a,uint32(r))
if 0<aA{goto k
}
*_i32(a,uint32(l1)+8)=3
c:m.G0=c+32
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:o=l0+n
goto h
i:q=0
Fn13876(m,q,8656183,q)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto c
j:if f!=12{goto l
}
j= *_i32(a,uint32(c)+20)
at=int32(*_u8(a,uint32(j)+8))
if at==5{goto m
}
aF=Fn13654(m,j)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
t=aF
n:if b==0{goto e
}
k=Fn15043(m,b,25862280,25838992,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if k==0{goto e
}
aw= *_i32(a,uint32(k))
ax= *_i32(a,uint32(aw)+204)
m.T0[ax].(func(*base.Module,int32,float64))(m,k,t)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
e:goto d
l:h= *_i32(a,uint32(c)+20)
G=int32(*_u8(a,uint32(h)+8))
if G==4{goto o
}
aD=Fn13641(m,h,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
s=aD
p:d=base.I32_wrap_i64(s)
I=m.G0
g=I-16
m.G0=g
switch f-3{case 0:goto q
case 1:goto r
case 2:goto s
case 3:goto t
case 4:goto u
case 5:goto v
default:case 8:goto w
case 16:goto x
}
if b==0{goto b
}
i=Fn15043(m,b,25862280,25838992,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if i==0{goto b
}
*_i32(a,uint32(g)+12)=0
ap= *_i32(a,uint32(i))
aq= *_i32(a,uint32(ap)+148)
ar=m.T0[aq].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,f,d,g+12)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b:m.G0=g+16
goto d
o:aC= *_i64(a,uint32(h))
s=aC
goto p
w:al= *_i32(a,uint32(b))
am= *_i32(a,uint32(al)+140)
m.T0[am].(func(*base.Module,int32,int32))(m,b,d)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
v:af= *_i32(a,uint32(b))
ag= *_i32(a,uint32(af)+120)
m.T0[ag].(func(*base.Module,int32,int32))(m,b,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(b))
aj= *_i32(a,uint32(ai)+116)
m.T0[aj].(func(*base.Module,int32,int32))(m,b,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
u:ac= *_i32(a,uint32(b))
ad= *_i32(a,uint32(ac)+120)
m.T0[ad].(func(*base.Module,int32,int32))(m,b,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
t:Z= *_i32(a,uint32(b))
aa= *_i32(a,uint32(Z)+116)
m.T0[aa].(func(*base.Module,int32,int32))(m,b,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
s:T= *_i32(a,uint32(b))
U= *_i32(a,uint32(T)+112)
m.T0[U].(func(*base.Module,int32,int32))(m,b,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b))
X= *_i32(a,uint32(W)+108)
m.T0[X].(func(*base.Module,int32,int32))(m,b,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
r:Q= *_i32(a,uint32(b))
R= *_i32(a,uint32(Q)+112)
m.T0[R].(func(*base.Module,int32,int32))(m,b,d)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
q:N= *_i32(a,uint32(b))
O= *_i32(a,uint32(N)+108)
m.T0[O].(func(*base.Module,int32,int32))(m,b,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
x:J= *_i32(a,uint32(b))
K= *_i32(a,uint32(J)+96)
m.T0[K].(func(*base.Module,int32,int32))(m,b,base.B2i32(d!=0))
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
m:aE= *_f64(a,uint32(j))
t=aE
goto n
k:Fn3104(m,p,8884060)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
}
func Fn3384(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,A,B,b,l,C,D,E,F,n,o,G,H,I,f,p int32
var J,q,K,r,L,s,N,O,d,P,Q,R,S,t,g,h int32
var u,T,i,U,v,w,V,j,W,e,X,c,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int32
var as,at,au,k,av,aw,ax,ay,az,aA,aB,x,aC,y,aD,aE int32
_,_,_=P,ay,aD
z=m.G0
A=m.G4
if z-A<65536{goto e
}
B=m.G0
b=B-112
m.G0=b
l=0
*_i32(a,uint32(b)+92)=l
Fn3096(m,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0)+28)
E=int32(*_u8(a,uint32(l0)+24))
F= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(b)+4)=F
n=16
*_i32(a,uint32(b+n))=b+96
*_i32(a,uint32(b))=b+92
*_i32(a,uint32(b)+8)=b+104
*_i32(a,uint32(b)+12)=b+100
if E==8{goto f
}
o=0
g:G=Fn11539(m,D,o,8572096,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G== -1{goto c
}
I= *_i32(a,uint32(b)+92)
f= *_i32(a,uint32(I))
p=f-16
Fn3096(m,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
q=f-8
K= *_i32(a,uint32(q))
if K==0{goto h
}
s=2
*_u16(a,uint32(b)+32)=uint16(s)
*_i32(a,uint32(b)+28)=26254004
N= *_i32(a,uint32(b)+100)
O= *_i32(a,uint32(b)+96)
d=f-12
P=Fn3115(m,b+28,N,O,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(d))
*(*int32)(unsafe.Add(a,_consts[13]))=R
S= *_i32(a,uint32(d))
if 0<S{goto i
}
t=int32(*_u16(a,uint32(b)+32))
g=base.I32_extend16_s(t)
h= *_i32(a,uint32(q))
u= *_i32(a,uint32(b)+104)
if t&17!=0{i=0
goto d
}
if g&2!=0{goto j
}
T= *_i32(a,uint32(b)+44)
i=T
d:U= *_i32(a,uint32(b)+36)
if g<0{goto k
}
v=g>>5
l:w=0
V=m.G0
j=V+ -64
m.G0=j
W= *_i32(a,uint32(d))
if W<=w{goto m
}
n:m.G0=j- -64
aA= *_i32(a,uint32(d))
*(*int32)(unsafe.Add(a,_consts[13]))=aA
aB= *_i32(a,uint32(d))
if aB<=0{goto o
}
x=8887048
p:Fn3104(m,p,x)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
y=s
q: *_i32(a,uint32(l1)+8)=y
aD=Fn35521(m,b+28)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
c:m.G0=b+112
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:o=l0+n
goto g
h:r=0
Fn13876(m,r,8656183,r)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto c
o:y=3
goto q
i:x=9382971
goto p
j:i=b+34
goto d
k:v=U
goto l
m:e=Fn35508(m,j,i,v)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if h!=0{goto r
}
k=w
s:if u==6{goto t
}
*_i32(a,uint32(d))=16
b:ay=Fn35521(m,e)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto n
r:c=Fn15043(m,h,25862280,25838992,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if c!=0{goto u
}
at=Fn15043(m,h,25862280,25880016,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
k=at
goto s
u:switch u{case 0:goto v
case 1:goto w
case 2:goto x
case 3:goto y
case 4:goto z
case 5:goto A
default:}
*_i32(a,uint32(d))=16
goto b
A:ao=Fn35554(m,e)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(c))
ar= *_i32(a,uint32(aq)+124)
m.T0[ar].(func(*base.Module,int32,int32,int32))(m,c,ao,d)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
z:al= *_i32(a,uint32(c))
am= *_i32(a,uint32(al)+220)
m.T0[am].(func(*base.Module,int32,int32))(m,c,e)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
y:ai= *_i32(a,uint32(c))
aj= *_i32(a,uint32(ai)+192)
m.T0[aj].(func(*base.Module,int32,int32))(m,c,e)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
x:af= *_i32(a,uint32(c))
ag= *_i32(a,uint32(af)+184)
m.T0[ag].(func(*base.Module,int32,int32))(m,c,e)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
w:ac= *_i32(a,uint32(c))
ad= *_i32(a,uint32(ac)+188)
m.T0[ad].(func(*base.Module,int32,int32))(m,c,e)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
v:Z= *_i32(a,uint32(c))
aa= *_i32(a,uint32(Z)+180)
m.T0[aa].(func(*base.Module,int32,int32))(m,c,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
t:av= *_i32(a,uint32(k))
aw= *_i32(a,uint32(av)+188)
m.T0[aw].(func(*base.Module,int32,int32,int32))(m,k,e,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
goto b
}
func Fn3531(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,J,q,K,i,L,r,s,N,t,O,e,u,P,v int32
var w,x,y,z,A,Q,B,C,R,S,f,T,b,c,D,U int32
var V,j,W,k,X,Y,Z,E,aa,F,ab,d,l,ac,ad,ae int32
var af,g,ag,ah,ai,n,aj,ak,al,am,G,an,ao,H,h,ap int32
var aq,ar,as,at,au,I int32
var av,aw int64
o=0
p=1
J= *_i32(a,uint32(l0)+28)
if J!=p{goto i
}
i=l0+48
L=int32(*_u8(a,uint32(l0)+56))
if L!=6{goto j
}
t= *_i32(a,uint32(i))
if t!=0{e=t
goto c
}
O= *_i32(a,16)
B=0
C=O
k:if C!=0{goto l
}
R=Fn3107(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f=R
m:T=m.G0
b=T-224
m.G0=b
c=0
*_i32(a,uint32(b)+212)=c
*_i32(a,uint32(b)+208)=c
D=40
*_i32(a,uint32(b)+160)=D
*_i32(a,uint32(b)+156)=b+165
*_u16(a,uint32(b)+164)=uint16(c)
*_i32(a,uint32(b)+152)=c
*_i32(a,uint32(b)+104)=D
*_i32(a,uint32(b)+100)=b+109
*_u16(a,uint32(b)+108)=uint16(c)
if f==c{goto n
}
j=f
o: *_i32(a,uint32(b)+92)=j
W=Fn37997(m,j)
a=m.M
*_i32(a,uint32(b)+96)=W
av= *_i64(a,uint32(b)+92)
*_i64(a,uint32(b)+16)=av
k=0
Fn35307(m,b+16,b+156,b+100,k,k,k,b+212)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(b)+212)
if Y<=0{goto p
}
q:E= *_i32(a,uint32(b)+208)
if E==0{goto d
}
aa= *_i32(a,uint32(b)+156)
F=Fn38006(m,25897920,aa)
a=m.M
if F==0{goto d
}
ab=int32(*_u8(a,uint32(E+F)))
switch ab-43{case 0:goto r
default:case 2:h=0
goto b
}
d:d=0
*_i32(a,uint32(b)+212)=d
*_i32(a,uint32(b)+88)=d
*_i32(a,uint32(b)+40)=40
*_i32(a,uint32(b)+36)=b+45
*_u16(a,uint32(b)+44)=uint16(d)
l=b+216
*_i32(a,uint32(l)+4)=b+36
*_i32(a,uint32(l))=25895284
Fn34442(m,f,l,b+212)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(b)+212)
if 0<ad{n=d
goto e
}
ae= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+32)=ae
af= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+28)=af
aw= *_i64(a,uint32(b)+28)
*_i64(a,uint32(b)+8)=aw
g=0
Fn35307(m,b+8,g,b+100,g,g,g,b+212)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(b)+212)
if 0<ah{n=d
goto e
}
ai= *_i32(a,uint32(b)+152)
n=base.B2i32(ai!=0)
e:aj=int32(*_u8(a,uint32(b)+44))
if aj!=0{goto s
}
t:if n!=0{goto f
}
h=0
b:ap=int32(*_u8(a,uint32(b)+108))
if ap!=0{goto u
}
v:as=int32(*_u8(a,uint32(b)+164))
if as!=0{goto w
}
x:m.G0=b+224
if h!=0{goto y
}
I=2
z: *_i32(a,uint32(l1)+8)=I
return
g:Fn11503(m,x,z,0,A,y)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
i:q=1
Fn11502(m,q,q)
a=m.M
K=m.ExcPending
if K==0{x=p
y=o
z=o
A=0
goto g
}
a:return
h:x=w
y=i
z=v
A=16
goto g
c:u= *_i32(a,uint32(e)+16)
P=Fn37997(m,e+20)
a=m.M
if u==P{B=e
C=u
goto k
}
v=1
w=9
goto h
j:r=1
s=Fn11520(m,i,r)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if s!=0{e=s
goto c
}
v=r
w=9
goto h
l:f=B+20
goto m
n:U=Fn34392(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
j=U
goto o
f:am= *_i32(a,uint32(b)+100)
G=Fn34588(m,4106,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if uint32(G)<=211{goto A
}
H=0
B:h=H
goto b
p:Z= *_i32(a,uint32(b)+152)
if Z!=0{goto f
}
goto q
r:h=1
goto b
s:ak= *_i32(a,uint32(b)+36)
Fn34280(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto t
A:ao=int32(*_u8(a,uint32(G<<2)+uint32(_consts[14])))
H=ao&1
goto B
u:aq= *_i32(a,uint32(b)+100)
Fn34280(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto v
w:at= *_i32(a,uint32(b)+156)
Fn34280(m,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto x
y:I=3
goto z
}
func Fn3877(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b,ab,e,q,f,B,r,C,g,ac,D,E,ad,F,G int32
var H,ae,I,af,J,h,s,i,K,t,L,j,ag,N,O,ah int32
var P,Q,ai,k,u,R,v,w,x,l,d,S,y,T,n,aj int32
var U,V,ak,W,o,X,z,Y,p,al,Z,aa,am,A,an int32
c=l2
b=l2
d:ab=int32(*_u8(a,uint32(b)))
switch ab-9{case 0,1,23:u=c
R=b
goto c
default:w=c
x=b
case 3:goto e
case 4:goto f
}
g: *_i32(a,uint32(l1)+56)=10
l= *_i32(a,uint32(l0)+36)
d=x-w
if 0<d{goto h
}
o=l
i:X= *_i32(a,uint32(l0)+40)
if uint32(X)<=uint32(o){goto j
}
aa=o
k:am=0
*_u8(a,uint32(aa))=uint8(am)
A= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1)+12)=A
an= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=A
*_i32(a,uint32(l1)+16)=an-A
return x
l: *_i32(a,uint32(l0)+52)=2
return 0
m: *_i32(a,uint32(l0)+52)=2
return 0
n: *_i32(a,uint32(l0)+52)=2
return 0
o: *_i32(a,uint32(l0)+52)=2
return 0
c:v=R+1
if uint32(v)<uint32(l3){c=u
b=v
goto d
}
w=u
x=v
goto g
b:u=k+1
R=k
goto c
e:h= *_i32(a,uint32(l0)+36)
s=b-c
if 0<=s{goto p
}
Q=h
q:ai=10
*_u8(a,uint32(Q-1))=uint8(ai)
k=b
goto b
f:e= *_i32(a,uint32(l0)+36)
q=b-c
if 0<=q{goto r
}
G=e
s:H=1
ae=10
*_u8(a,uint32(G-H))=uint8(ae)
I=b+H
if uint32(l3)<=uint32(I){k=b
goto b
}
af=int32(*_u8(a,uint32(b)+1))
if af==10{goto t
}
J=b
u:k=J
goto b
r:f=q+1
B= *_i32(a,uint32(l0)+40)
if uint32(B-e)<=uint32(f){goto v
}
E=e
w:if f!=0{goto x
}
y:ad= *_i32(a,uint32(l0)+36)
F=ad+f
*_i32(a,uint32(l0)+36)=F
G=F
goto s
v:r= *_i32(a,uint32(l0)+32)
C=q+(B-r)+1025
g=Fn4328(m,r,C)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if g==0{goto o
}
*_i32(a,uint32(l0)+32)=g
*_i32(a,uint32(l0)+40)=g+C
D=g+(e-r)
*_i32(a,uint32(l0)+36)=D
E=D
goto w
a:return 0
x:base.MemoryCopy(m,E,c,f)
goto y
t:J=I
goto u
p:i=s+1
K= *_i32(a,uint32(l0)+40)
if uint32(K-h)<=uint32(i){goto z
}
O=h
A:if i!=0{goto B
}
C:ah= *_i32(a,uint32(l0)+36)
P=ah+i
*_i32(a,uint32(l0)+36)=P
Q=P
goto q
z:t= *_i32(a,uint32(l0)+32)
L=s+(K-t)+1025
j=Fn4328(m,t,L)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if j==0{goto n
}
*_i32(a,uint32(l0)+32)=j
*_i32(a,uint32(l0)+40)=j+L
N=j+(h-t)
*_i32(a,uint32(l0)+36)=N
O=N
goto A
B:base.MemoryCopy(m,O,c,i)
goto C
h:S= *_i32(a,uint32(l0)+40)
if uint32(S-l)<=uint32(d){goto D
}
V=l
E:if d!=0{goto F
}
G:ak= *_i32(a,uint32(l0)+36)
W=ak+d
*_i32(a,uint32(l0)+36)=W
o=W
goto i
D:y= *_i32(a,uint32(l0)+32)
T=d+(S-y)+1024
n=Fn4328(m,y,T)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if n==0{goto m
}
*_i32(a,uint32(l0)+32)=n
*_i32(a,uint32(l0)+40)=n+T
U=n+(l-y)
*_i32(a,uint32(l0)+36)=U
V=U
goto E
F:base.MemoryCopy(m,V,w,d)
goto G
j:z= *_i32(a,uint32(l0)+32)
Y=X-z+1024
p=Fn4328(m,z,Y)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if p==0{goto l
}
*_i32(a,uint32(l0)+32)=p
*_i32(a,uint32(l0)+40)=p+Y
Z=p+(o-z)
*_i32(a,uint32(l0)+36)=Z
aa=Z
goto k
}
func Fn4391(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,r,s,aa,ab,t,l,u,ac,J,d,e,K,v,w,L int32
var N,ad,O,P,Q,n,x,y,z,ae,R,A,p,h,i,B int32
var af,b,S,T,ag,C,ah,f,g,U,D,ai,aj,V,ak,W int32
var X,Y,o,E,F,G,al,Z,H,q,j,k,I,am int32
c=l1
k:r=int32(*_u8(a,uint32(c)))
if uint32(r-9)<5{goto f
}
s=base.I32_extend8_s(r)
switch r{case 0:goto l
default:case 32:goto f
case 34,39:goto m
}
b=0
S=s
n:switch S&255{case 0,9,10,11,12,13,32:goto o
default:}
T=1
ag=int32(*_u8(a,uint32(c+b+T)))
b=b+T
S=ag
goto n
m:t=c+1
l=Fn37997(m,t)
a=m.M
u=Fn11462(m,l+2)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
if l==0{B=u
goto g
}
J=s&255
d=0
e=u
p:K=d+t
v=int32(*_u8(a,uint32(K)))
if v==J{B=e
goto g
}
if v!=92{goto h
}
w=int32(*_u8(a,uint32(K+1)))
if w!=92{goto q
}
r: *_u8(a,uint32(e))=uint8(w)
h=d+2
i=e+1
a:if uint32(h)<uint32(l){d=h
e=i
goto p
}
B=i
g:af=0
*_u8(a,uint32(B))=uint8(af)
return u
l:aa=Fn11471(m,9844351)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
return aa
f:c=c+1
goto k
c:return 0
h:if l0!=0{goto s
}
t:n=1
d:if n==0{h=d
i=e
goto a
}
if uint32(l)<=uint32(d){h=d
i=e
goto a
}
x=d
y=n-1
z=e
u:ae=int32(*_u8(a,uint32(x+t)))
*_u8(a,uint32(z))=uint8(ae)
R=1
A=z+R
p=x+R
if y==0{h=p
i=A
goto a
}
if uint32(p)<uint32(l){x=p
y=y-1
z=A
goto u
}
h=p
i=A
goto a
q:L=0
if base.B2i32(w==J)&base.B2i32(s!=L)==L{goto h
}
goto r
s:N= *_i32(a,uint32(l0)+16)
if N!=0{goto v
}
O=2
P= *_i32(a,uint32(l0)+20)
if P&O!=0{n=O
goto d
}
Q=4
if P&Q!=0{n=Q
goto d
}
goto t
v:ad=int32(*_u8(a,uint32(N+v)))
n=ad
goto d
o:C=Fn11462(m,b+2)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
if b==0{I=C
goto i
}
f=0
g=C
w:U=c+f
D=int32(*_u8(a,uint32(U)))
if D!=92{goto x
}
ai=int32(*_u8(a,uint32(U+1)))
if ai!=92{goto j
}
aj=92
*_u8(a,uint32(g))=uint8(aj)
j=f+2
k=g+1
b:if uint32(j)<uint32(b){f=j
g=k
goto w
}
I=k
i:am=0
*_u8(a,uint32(I))=uint8(am)
return C
j:if l0!=0{goto y
}
z:o=1
e:if uint32(b)<=uint32(f){j=f
k=g
goto b
}
if o==0{j=f
k=g
goto b
}
E=f
F=o-1
G=g
A:al=int32(*_u8(a,uint32(c+E)))
*_u8(a,uint32(G))=uint8(al)
Z=1
H=G+Z
q=E+Z
if F==0{j=q
k=H
goto b
}
if uint32(q)<uint32(b){E=q
F=F-1
G=H
goto A
}
j=q
k=H
goto b
x:if D==0{I=g
goto i
}
goto j
y:V= *_i32(a,uint32(l0)+16)
if V!=0{goto B
}
W=2
X= *_i32(a,uint32(l0)+20)
if X&W!=0{o=W
goto e
}
Y=4
if X&Y!=0{o=Y
goto e
}
goto z
B:ak=int32(*_u8(a,uint32(D+V)))
o=ak
goto e
}
func Fn4463(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,an,g,h,b,c,G,ao,q,H,I,J,K,L,N,r int32
var ap,aq,O,P,s,t,f,Q,i,R,ar,l,S,T,as,u int32
var v,at,U,au,av,V,W,w,d,X,j,Y,x,Z,aa,ab int32
var ac,ad,ae,y,aw,ax,af,ag,z,A,e,B,n,C,ay,az int32
var aA,aB,D,ah,ai,aj,aC,ak,al,am,aD,aE,aF,o,p,aG int32
var E,F int32
k= *_i32(a,uint32(l0))
an= *_i32(a,uint32(l0)+24)
g=an+20
h=k-g
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1))
if l2!=0{goto f
}
x=h*3
if uint32(b-c)<uint32(x){goto g
}
z=c
A=b
h:if uint32(k)<=uint32(g){o=z
p=A
goto a
}
e=z
B=g
i:n=int32(*_u8(a,uint32(B)))
C=base.I32_extend8_s(n)
if C<0{goto b
}
if C==61{goto b
}
ay=int32(*_u8(a,uint32(n)+uint32(_consts[16])))
if ay==0{goto j
}
b:az=61
*_u8(a,uint32(e))=uint8(az)
aA=int32(*_u8(a,uint32(n&15)+uint32(_consts[17])))
*_u8(a,uint32(e)+2)=uint8(aA)
aB=int32(*_u8(a,uint32(int32(uint32(n)>>4))+uint32(_consts[17])))
*_u8(a,uint32(e)+1)=uint8(aB)
D=e+3
k:ah=B+1
if ah!=k{e=D
B=ah
goto i
}
o=D
p=A
a:aG= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0))=aG+20
E=o
F=p
c: *_i32(a,uint32(l1)+4)=F
*_i32(a,uint32(l1))=E
return
d:aD=61
*_u8(a,uint32(d)+3)=uint8(aD)
*_u8(a,uint32(d)+2)=uint8(am)
aE=int32(*_u8(a,uint32(al)+uint32(_consts[15])))
*_u8(a,uint32(d)+1)=uint8(aE)
aF=int32(*_u8(a,uint32(int32(uint32(ak)>>2))+uint32(_consts[15])))
*_u8(a,uint32(d))=uint8(aF)
o=d+4
p=t
goto a
l:ai=int32(*_u8(a,uint32(j)+1))
aj=int32(*_u8(a,uint32(j)))
aC=int32(*_u8(a,uint32(ai<<2&60)+uint32(_consts[15])))
ak=aj
al=int32(uint32(ai|aj<<8)>>4)&63
am=aC
goto d
f:G=2
ao=base.I32_div_s(h+G,int32(3))
q=ao<<(uint(G)%32)
if uint32(b-c)<uint32(q){goto m
}
s=c
t=b
n:if 3<=h{goto o
}
d=s
X=h
j=g
p:if j==k{o=d
p=t
goto a
}
if X!=1{goto l
}
Y=int32(*_u8(a,uint32(j)))
ak=Y
al=Y<<4&48
am=61
goto d
m:H= *_i32(a,uint32(l1)+24)
I=1
J=b-H-20
K=int32(uint32(J)>>(uint(I)%32))
if uint32(q)<uint32(K){goto q
}
L=q
r:N=L+J
r=Fn11479(m,H,I,N,21)
a=m.M
ap=m.ExcPending
if ap!=0{goto e
}
if r==0{E=c
F=b
goto c
}
aq= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l1)+24)=r
O=20
P=r+O
s=P+(c-aq)-O
t=P+N
goto n
q:L=K
goto r
e:return
o:f=s
Q=h
i=g
s:R=1
ar=int32(*_u8(a,uint32(i+R)))
l=2
S=int32(*_u8(a,uint32(i+l)))
T=int32(*_u8(a,uint32(i)))
as=int32(*_u8(a,uint32(int32(uint32(T)>>(uint(l)%32)))+uint32(_consts[15])))
*_u8(a,uint32(f))=uint8(as)
u=3
v=63
at=int32(*_u8(a,uint32(S&v)+uint32(_consts[15])))
*_u8(a,uint32(f+u))=uint8(at)
U=ar<<8
au=int32(*_u8(a,uint32(int32(uint32(S|U)>>6)&v)+uint32(_consts[15])))
*_u8(a,uint32(f+l))=uint8(au)
av=int32(*_u8(a,uint32(int32(uint32(U|T<<16)>>12)&v)+uint32(_consts[15])))
*_u8(a,uint32(f+R))=uint8(av)
V=f+4
W=i+u
w=Q-u
if l<w{f=V
Q=w
i=W
goto s
}
d=V
X=w
j=W
goto p
g:Z= *_i32(a,uint32(l1)+24)
aa=1
ab=b-Z-20
ac=int32(uint32(ab)>>(uint(aa)%32))
if uint32(x)<uint32(ac){goto t
}
ad=x
u:ae=ad+ab
y=Fn11479(m,Z,aa,ae,21)
a=m.M
aw=m.ExcPending
if aw!=0{goto e
}
if y==0{E=c
F=b
goto c
}
ax= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l1)+24)=y
af=20
ag=y+af
z=ag+(c-ax)-af
A=ag+ae
goto h
t:ad=ac
goto u
j: *_u8(a,uint32(e))=uint8(C)
D=e+1
goto k
}
func Fn4581(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,o,p,z,A,B,C,D,E,s,ad,ae,F,G,t,u int32
var v,H,b,d,h,c,j,e,af,ag,w,q,r,I,J,K int32
var L,N,O,x,ah,ai,P,Q,R,aj,ak,S,T,U,V,W int32
var X,y,al,am,Y,Z,i,aa,an,ab,ao,ap,aq,f,g,ac int32
var k,l int32
n=l1<<1
o= *_i32(a,uint32(l2)+4)
p= *_i32(a,uint32(l2))
if uint32(o-p)<uint32(n){goto e
}
t=p
u=o
f:if l1==0{k=t
l=u
goto b
}
v=l0
H=l1
b=t
d=u
h=n+2
g:c= *_i32(a,uint32(v))
if uint32(c)<=969{goto h
}
if uint32(c+-8192)<=1602{j=c<<2+23025056
goto c
}
if uint32(c-12032)<=1237{j=c<<2+23016112
goto c
}
if uint32(c-19712)<=21157{j=c<<2+22990352
goto c
}
if 485<uint32(c-65024){goto i
}
j=c<<2+22893744
c:e= *_i32(a,uint32(j))
if e!=0{goto j
}
i:if c==0{goto k
}
*_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=b
Fn4757(m,c,3354,l2)
a=m.M
ag=m.ExcPending
if ag!=0{goto d
}
w=h-4
q= *_i32(a,uint32(l2)+4)
r= *_i32(a,uint32(l2))
if uint32(w)<=uint32(q-r){f=r
g=q
goto a
}
I= *_i32(a,uint32(l2)+24)
J=1
K=q-I-20
L=int32(uint32(K)>>(uint(J)%32))
if uint32(w)<uint32(L){goto l
}
N=w
m:O=N+K
x=Fn11479(m,I,J,O,21)
a=m.M
ah=m.ExcPending
if ah!=0{goto d
}
if x==0{k=r
l=q
goto b
}
ai= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=x
P=20
Q=x+P
f=Q+(r-ai)-P
g=Q+O
a:ac=H-1
if ac!=0{v=v+4
H=ac
b=f
d=g
h=h-2
goto g
}
k=f
l=g
b: *_i32(a,uint32(l2)+4)=l
*_i32(a,uint32(l2))=k
return
e:z= *_i32(a,uint32(l2)+24)
A=1
B=o-z-20
C=int32(uint32(B)>>(uint(A)%32))
if uint32(n)<uint32(C){goto n
}
D=n
o:E=D+B
s=Fn11479(m,z,A,E,21)
a=m.M
ad=m.ExcPending
if ad!=0{goto d
}
if s==0{k=p
l=o
goto b
}
ae= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=s
F=20
G=s+F
t=G+(p-ae)-F
u=G+E
goto f
n:D=C
goto o
d:return
j:if uint32(e)<=131071{goto p
}
if uint32(d-b)<uint32(h){goto q
}
i=b
aa=d
r:an=142
*_u8(a,uint32(i))=uint8(an)
ab=128
ao=e|ab
*_u8(a,uint32(i)+3)=uint8(ao)
ap=int32(uint32(e)>>16)-96
*_u8(a,uint32(i)+1)=uint8(ap)
aq=int32(uint32(e)>>8)|ab
*_u8(a,uint32(i)+2)=uint8(aq)
f=i+4
g=aa
goto a
h:j=c<<2+23053936
goto c
k:af=0
*_u8(a,uint32(b))=uint8(af)
f=b+1
g=d
goto a
l:N=L
goto m
p:if!(uint32(e)<=127){R=128
aj=e|R
*_u8(a,uint32(b)+1)=uint8(aj)
ak=int32(uint32(e)>>8)|R
*_u8(a,uint32(b))=uint8(ak)
f=b+2
g=d
goto a
}
*_u8(a,uint32(b))=uint8(e)
f=b+1
g=d
goto a
q:S= *_i32(a,uint32(l2)+24)
T=1
U=d-S-20
V=int32(uint32(U)>>(uint(T)%32))
if uint32(h)<uint32(V){goto s
}
W=h
t:X=W+U
y=Fn11479(m,S,T,X,21)
a=m.M
al=m.ExcPending
if al!=0{goto d
}
if y==0{k=b
l=d
goto b
}
am= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=y
Y=20
Z=y+Y
i=Z+(b-am)-Y
aa=Z+X
goto r
s:W=V
goto t
}
func Fn5704(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ae,af,ag,b,c,ah,ai,j,k,aj,ak,C,D,l,n,E int32
var al,F,am,G,o,H,p,an,ao,ap,aq,ar,as,at,I,au int32
var J,d,av,K,aw,ax,ay,az,aA,f,q,g,aB,L,r,s int32
var t,N,O,P,u,Q,v,aC,aD,aE,aF,R,w,e,S,T int32
var U,aG,aH,aI,aJ,V,aK,h,W,aL,X,aM,x,y,z,Y int32
var Z,aa,A,ab,B,ac,ad,aN,aO,aP,aQ,i int32
ae=m.G0
af=m.G4
if ae-af<65536{goto l
}
ag=m.G0
b=ag-96
m.G0=b
c=Fn5868(m,l0,l5,l1,l2,l3)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if c==0{goto m
}
j= *_i32(a,uint32(c)+12)
k= *_i32(a,uint32(c))
if k!=0{goto n
}
if j==0{goto c
}
o:ap= *_i32(a,uint32(c)+20)
if ap!=0{goto c
}
*_i32(a,uint32(b)+36)=j
*_i32(a,uint32(b)+32)=l1
Fn11194(m,l0,l5,l3,19,9524045,b+32)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
b:Fn9400(m,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
d:i=0
e:m.G0=b+96
return i
l:base.Wasm_trap_unreachable()
for{}
f:aO=Fn5705(m,w,e,R)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn9400(m,c)
a=m.M
aQ=m.ExcPending
if aQ==0{i=aO
goto e
}
a:return 0
m: *_i32(a,uint32(b))=l1
Fn11194(m,l0,l5,l3,61,8707660,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto d
p:Fn5844(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
I= *_i32(a,uint32(c)+12)
au= *_i32(a,uint32(I)+16)
J=0
d=Fn5892(m,I+20,au,J,J,b+92)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if d==0{goto q
}
f= *_i32(a,uint32(c)+20)
q= *(*int32)(unsafe.Add(a,_consts[18]))
if f!=q{goto r
}
s:Fn9400(m,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn5705(m,9440401,1,d+40)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
i=aD
goto e
c:Fn9400(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+16)=l1
Fn11194(m,l0,l5,l3,61,9437149,b+16)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto d
n:if j==0{goto c
}
aj= *_i32(a,uint32(c)+20)
if aj==0{goto o
}
ak= *_i32(a,uint32(k)+16)
if ak==4{goto t
}
u:Fn9400(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(b)+80)=l1
Fn11194(m,l0,l5,l3,44,9590585,b+80)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto d
t:C=k+20
D=8683553
if C==D{goto v
}
l=C
n=D
E=4
w:al=int32(*_u8(a,uint32(l)))
F=int32(*_u8(a,uint32(al)+uint32(_consts[19])))
am=int32(*_u8(a,uint32(n)))
G=int32(*_u8(a,uint32(am)+uint32(_consts[19])))
if F==G{goto x
}
p=F-G
g:if p==0{goto p
}
goto u
v:p=0
goto g
y:p=0
goto g
x:o=1
H=E-o
if H!=0{l=l+o
n=n+o
E=H
goto w
}
goto y
q:K= *_i32(a,uint32(b)+92)
if K!=0{goto z
}
az= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+48)=az
Fn11194(m,l0,l5,l3,16,8707685,b+48)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
z: *_i32(a,uint32(b)+64)=K
Fn11194(m,l0,l5,l3,16,8635152,b- -64)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(b)+92)
Fn11415(m,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
h:aF=int32(*_u8(a,uint32(d)+48))
if aF&8!=0{goto b
}
R=d+40
w=f+21
e=g-1
S=Fn13251(m,R,w,e)
a=m.M
if S!=0{goto A
}
V= *_i32(a,uint32(d)+60)
if V==0{goto b
}
aK= *_i32(a,uint32(d)+56)
h=aK+24
W=V<<5
B:aL=int32(*_u8(a,uint32(h-16)))
if aL==0{goto i
}
X= *_i32(a,uint32(h))
aM= *_i32(a,uint32(X)+16)
if uint32(aM)<uint32(e){goto i
}
x=0
if e==x{B=x
goto j
}
y=X+20
z=w
Y=e
C:Z=int32(*_u8(a,uint32(y)))
aa=int32(*_u8(a,uint32(z)))
if Z==aa{goto D
}
B=Z-aa
j:if B==0{goto f
}
i:ac=32
ad=W-ac
if ad!=0{h=h+ac
W=ad
goto B
}
goto b
r:g= *_i32(a,uint32(f)+16)
aB= *_i32(a,uint32(q)+16)
if g!=aB{goto h
}
L=20
r=0
if g==r{v=r
goto k
}
s=f+L
t=q+L
N=g
E:O=int32(*_u8(a,uint32(s)))
P=int32(*_u8(a,uint32(t)))
if O==P{goto F
}
v=O-P
k:if v!=0{goto h
}
goto s
F:u=1
Q=N-u
if Q!=0{s=s+u
t=t+u
N=Q
goto E
}
v=r
goto k
A:T= *_i32(a,uint32(S))
U=int32(*_u16(a,uint32(T)+122))
if U&8==0{goto b
}
if U&16==0{goto f
}
aG= *_i32(a,uint32(T)+100)
aH=Fn11239(m,aG,l3,l5)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn9400(m,c)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
i=aH
goto e
D:A=1
ab=Y-A
if ab!=0{y=y+A
z=z+A
Y=ab
goto C
}
B=x
goto j
}
func Fn6271(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,c,O,P,b,Q,R,S,T,U,V,W,d,w,n,x int32
var X,Y,y,o,Z,aa,ab,ac,ad,p,e,i,ae,z,af,A int32
var ag,ah,ai,q,B,aj,ak,al,am,C,an,ao,ap,j,aq,D int32
var E,r,f,s,h,F,t,G,H,k,l,I,J,ar,as,at int32
var u,au,av,g,aw,ax,K,ay,v,az,L,aA int32
_,_=R,ao
N=m.G0
c=N-16
m.G0=c
*_i32(a,uint32(c)+8)=0
O=int32(*_u8(a,uint32(l0)+24))
if O==8{goto g
}
h:Q= *(*int32)(unsafe.Add(a,_consts[20]))
R=Fn11970(m,Q,8421528,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
i: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
j:W=m.G0
d=W-16
m.G0=d
w=0
*_i32(a,uint32(d)+8)=w
*_i64(a,uint32(d))=0
n= *_i32(a,uint32(l0)+28)
if n==w{goto k
}
Y=int32(*_u8(a,uint32(l0)+27))
if Y&8==0{goto l
}
y=10
m:o=0
Fn11503(m,y,n,o,o,o)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
p= -1
d:m.G0=d+16
if p== -1{goto n
}
e= *_i32(a,uint32(c)+4)
i= *_i32(a,uint32(c))
ae=int32(*_u8(a,uint32(b)+148))
if ae&2!=0{goto o
}
aj=Fn6489(m,b,i,e)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if 0<=aj{goto e
}
Fn11415(m,i)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
p:T=Fn6590(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if 0<=T{goto j
}
Fn6055(m,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto i
g:P= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(P-8))
if b!=0{goto p
}
goto h
a:return
l:aa=Fn6351(m,d,n,l0+48)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{p= -1
goto d
}
ac= *_i32(a,uint32(d))
*_i32(a,uint32(c))=ac
ad= *_i32(a,uint32(d)+4)
*_i32(a,uint32(c+4))=ad
p=0
goto d
k:x=1
Fn11502(m,x,-1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
y=x
goto m
n: *_i32(a,uint32(l1)+8)=2
goto b
e:Fn11415(m,i)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
C=int32(*_u16(a,uint32(b)+148))
if C==0{goto q
}
if C&2!=0{goto f
}
j=Fn6501(m,b,c+12)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if j!=0{goto r
}
s: *_i32(a,uint32(l1)+8)=2
goto b
o:z= *_i32(a,uint32(b)+164)
if z!=0{goto t
}
u:Fn13748(m,b+164,e)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(b)+164)
ai= *_i32(a,uint32(b)+168)
q=ai
B=ah
v:if e!=0{goto w
}
x: *_i32(a,uint32(b)+168)=e+q
goto e
t:af= *_i32(a,uint32(b)+172)
A= *_i32(a,uint32(b)+168)
if uint32(e)<uint32(af-A){q=A
B=z
goto v
}
goto u
w:base.MemoryCopy(m,q+B,i,e)
goto x
q:an= *_i32(a,uint32(c)+8)
ao=Fn6508(m,l0,l1,b,0,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
f:at= *_i32(a,uint32(c)+8)
u=Fn6595(m,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(u)+8)=at
*_i32(a,uint32(u))=4582
av=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(u)+4)=uint8(av)
g= *_i32(a,uint32(l0)+16)
aw=int32(*_u8(a,uint32(l0)+24))
if aw!=10{goto y
}
v= *_i32(a,uint32(g)+8)
az= *_i32(a,uint32(g)+12)
L= *_i32(a,uint32(g)+16)
*_i32(a,uint32(l1)+8)=L
*_i32(a,uint32(l1)+4)=az
*_i32(a,uint32(l1))=v
if L&65280==0{goto b
}
aA= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aA+1
goto b
r:D=9314852
E=int32(*_u8(a,uint32(j)))
if E==0{goto z
}
r=j+1
f=D
s=6
h=E
A:F=int32(*_u8(a,uint32(f)))
if h!=F{k=f
l=h
goto c
}
if F==0{k=f
l=h
goto c
}
if s==0{k=f
l=h
goto c
}
t=1
G=f+t
H=int32(*_u8(a,uint32(r)))
if H!=0{r=r+t
f=G
s=s-t
h=H
goto A
}
k=G
l=0
c:I=k
J=l
B:ar=int32(*_u8(a,uint32(I)))
Fn11415(m,j)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if J-ar==0{goto f
}
goto s
z:I=D
J=0
goto B
y:ax= *_i32(a,uint32(l0)+20)
K= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=K
*_i32(a,uint32(l1)+4)=ax
*_i32(a,uint32(l1))=g
if K&65280==0{goto b
}
ay= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ay+1
goto b
}
func Fn6377(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var bc,b,h,bd,be,bf,bg,bh,bi,d,G,al,H,am,I,p int32
var q,J,bj,bk,an,ao,ap,v,w,bl,bm,bn,x,r,bo,bp int32
var K,L,bq,aq,br,N,O,bs,ar,P,s,t,j,bt,as,bu int32
var Q,R,bv,at,bw,S,T,bx,au,y,av,k,l,aw,by,bz int32
var i,bA,ax,bB,ay,bC,bD,az,bE,bF,c,e,U,z,bG,aA int32
var n,aB,f,bH,aC,aD,A,aE,V,W,bI,bJ,aF,B,aG,bK int32
var X,aH,aI,aJ,aK,Y,bL,aL,bM,aM,C,aN,Z,aa,bN,bO int32
var aO,D,aP,bP,ab,aQ,aR,aS,aT,ac,bQ,aU,bR,aV,aW,ad int32
var aX,ae,af,bS,aY,E,aZ,a0,ag,bT,bU,ah,a1,a2,ai,bV int32
var a3,bW,g,bX,u,a4,bY,bZ,a5,b0,a6,b1,a7,F,b2,b3 int32
var b4,a8,b5,a9,b6,ba,b7,b8,aj,ak,b9,ca,cb,o int32
var cc,cd,bb int64
var ce float64
_=b9
bc=m.G0
b=bc-32
m.G0=b
*_i32(a,uint32(b)+24)=0
*_i64(a,uint32(b)+16)=0
h=Fn11470(m,1,80)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=h+56
*_i32(a,uint32(b)+4)=h+8
*_i32(a,uint32(b))=b+28
bf=Fn11538(m,be,8868563,b)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf== -1{goto p
}
bi= *_i32(a,uint32(b)+28)
d= *_i32(a,uint32(bi))
*_i32(a,uint32(h))=l2
G= *_i32(a,uint32(d)+24)
*_i32(a,uint32(h)+4)=G
if G==0{goto g
}
al=8996132
H=0
am=int32(*_u8(a,uint32(l2)))
if am==H{v=al
w=H
goto h
}
I=l2+1
p=al
q=am
q:J=int32(*_u8(a,uint32(p)))
if J==0{goto r
}
if q==J{goto j
}
bj=Fn37838(m,q)
a=m.M
bk=Fn37838(m,J)
a=m.M
if bj==bk{goto j
}
v=p
w=q
h:bl=Fn37838(m,w)
a=m.M
bm=int32(*_u8(a,uint32(v)))
bn=Fn37838(m,bm)
a=m.M
if bl-bn!=0{goto s
}
x=d+32
r= *_i32(a,uint32(d)+20)
bo=int32(*_u8(a,uint32(d)+8))
if bo&4!=0{goto t
}
if r!=0{goto u
}
*_i32(a,uint32(x))=0
k:s=0
t= *_i32(a,uint32(d)+20)
j= *_i32(a,uint32(x))
bt= *_i32(a,uint32(d)+8)
as=bt&4
if as!=0{goto v
}
if uint32(t)<=uint32(j){k=s
goto c
}
bw= *_i32(a,uint32(d)+16)
S=j
T=bw+j<<5+8
w:bx=int32(*_u8(a,uint32(T)))
if bx!=0{y=S
goto l
}
au=S+1
if t!=au{S=au
T=T+32
goto w
}
k=s
c:l=k
x:if l==0{goto y
}
bz=m.G0
i=bz-288
m.G0=i
bA=int32(*_u8(a,uint32(l)+8))
switch bA-4{case 0:goto z
case 1:goto A
case 2:goto B
case 3:c=5
e=8423907
goto d
case 4:goto C
default:}
c=0
e=9844351
d:U=0
if c<=U{n=U
goto m
}
z=U
D:bG=int32(*_u8(a,uint32(e+z)))
if bG==123{n=z
goto m
}
aA=z+1
if c!=aA{z=aA
goto D
}
E:if c<=0{goto F
}
aD=0
if c!=1{goto G
}
aK=e
Y=aD
H:bL=int32(*_u8(a,uint32(aK)))
aL=8
bM=int32(*_u16(a,uint32((bL^int32(uint32(Y&65280)>>(uint(aL)%32)))<<1)+uint32(_consts[21])))
g=bM^Y<<(uint(aL)%32)
b:m.G0=i+288
bX= *_i32(a,uint32(h)+4)
u=g&16383
a4=bX
I:bY=Fn37997(m,l2)
a=m.M
Fn6483(m,b+16,a4,l2,bY)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
a5= *_i32(a,uint32(d)+20)
if a5!=0{goto J
}
K:b7= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l3))=b7
b8= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l4))=b8
*_i32(a,uint32(l6))=h
if u!=16384{goto L
}
ak=0
if l5==ak{o=ak
goto e
}
b9=28255512
cd= *(*int64)(unsafe.Add(a,_consts[22]))
bb=cd*6364136223846793005+1
*(*int64)(unsafe.Add(a,_consts[22]))=bb
ca=base.I32_rem_s(base.I32_wrap_i64(int64(uint64(bb)>>33)),int32(16383))
*_u16(a,uint32(l5))=uint16(ca)
o=ak
e:m.G0=b+32
return o
a:return 0
p:Fn11415(m,h)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
o= -1
goto e
g:Fn11415(m,h)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
o= -1
goto e
M:v=ao
w=H
goto h
r:v=p
w=q
goto h
j:an=1
ao=p+an
ap=int32(*_u8(a,uint32(I)))
if ap!=0{I=I+an
p=ao
q=ap
goto q
}
goto M
s:u=16384
a4=G
goto I
i: *_i32(a,uint32(x))=P
goto k
n:P=r
goto i
u:br= *_i32(a,uint32(d)+16)
N=0
O=br+8
N:bs=int32(*_u8(a,uint32(O)))
if bs!=0{P=N
goto i
}
ar=N+1
if r!=ar{N=ar
O=O+32
goto N
}
goto n
O:bp= *_i32(a,uint32(d)+16)
K=0
L=bp+8
P:bq=int32(*_u8(a,uint32(L)))
if bq!=0{P=K
goto i
}
aq=K+1
if r!=aq{K=aq
L=L+16
goto P
}
goto n
t:if r!=0{goto O
}
*_i32(a,uint32(x))=0
goto k
l:if uint32(t)<=uint32(y){k=s
goto c
}
av= *_i32(a,uint32(d)+16)
if as!=0{goto Q
}
k=av+y<<5
goto c
v:if uint32(t)<=uint32(j){k=s
goto c
}
bu= *_i32(a,uint32(d)+16)
Q=j
R=bu+j<<4+8
R:bv=int32(*_u8(a,uint32(R)))
if bv!=0{y=Q
goto l
}
at=Q+1
if t!=at{Q=at
R=R+16
goto R
}
k=s
goto c
Q:l=av+y<<4
goto x
y:aw=0
Fn10898(m,aw,2,8648449,aw)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto g
C:c=6
e=8522968
goto d
A:ce= *_f64(a,uint32(l))
*_f64(a,uint32(i)+16)=ce
az=i+32
bE=Fn11088(m,az,255,8869252,i+16)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
c=bE
e=az
goto d
z:cc= *_i64(a,uint32(l))
*_i64(a,uint32(i))=cc
ay=i+32
bC=Fn11088(m,ay,255,9012999,i)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
c=bC
e=ay
goto d
B:ax= *_i32(a,uint32(l))
bB= *_i32(a,uint32(ax)+16)
c=bB
e=ax+20
goto d
S:if f<=0{goto T
}
aV=e+n
aW=0
if f!=1{goto U
}
a2=aV
ai=aW
V:bV=int32(*_u8(a,uint32(a2)+1))
a3=8
bW=int32(*_u16(a,uint32((bV^int32(uint32(ai&65280)>>(uint(a3)%32)))<<1)+uint32(_consts[21])))
g=bW^ai<<(uint(a3)%32)
goto b
f:if c<=0{goto W
}
aM=0
if c!=1{goto X
}
aT=e
ac=aM
Y:bQ=int32(*_u8(a,uint32(aT)))
aU=8
bR=int32(*_u16(a,uint32((bQ^int32(uint32(ac&65280)>>(uint(aU)%32)))<<1)+uint32(_consts[21])))
g=bR^ac<<(uint(aU)%32)
goto b
Z:if n^-1+c==f{goto f
}
if f!=0{goto S
}
goto f
m:if c==n{goto E
}
aB=n+1
if c<=aB{goto f
}
f=0
aa:bH=int32(*_u8(a,uint32(f+(e+aB))))
if bH==125{goto Z
}
aC=f+1
if n^-1+c!=aC{f=aC
goto aa
}
goto f
F:g=0
goto b
G:A=e
aE=c&2147483646
V=aD
ab:W=1
bI=int32(*_u8(a,uint32(A+W)))
bJ=int32(*_u8(a,uint32(A)))
aF=65280
B=8
aG=int32(*_u16(a,uint32((bJ^int32(uint32(V&aF)>>(uint(B)%32)))<<(uint(W)%32))+uint32(_consts[21])))
bK=int32(*_u16(a,uint32((bI^int32(uint32((aG^V<<(uint(B)%32))&aF)>>(uint(B)%32)))<<(uint(W)%32))+uint32(_consts[21])))
X=bK^aG<<(uint(B)%32)
aH=2
aI=A+aH
aJ=aE-aH
if aJ!=0{A=aI
aE=aJ
V=X
goto ab
}
if c&1==0{g=X
goto b
}
aK=aI
Y=X
goto H
W:g=0
goto b
X:C=e
aN=c&2147483646
Z=aM
ac:aa=1
bN=int32(*_u8(a,uint32(C+aa)))
bO=int32(*_u8(a,uint32(C)))
aO=65280
D=8
aP=int32(*_u16(a,uint32((bO^int32(uint32(Z&aO)>>(uint(D)%32)))<<(uint(aa)%32))+uint32(_consts[21])))
bP=int32(*_u16(a,uint32((bN^int32(uint32((aP^Z<<(uint(D)%32))&aO)>>(uint(D)%32)))<<(uint(aa)%32))+uint32(_consts[21])))
ab=bP^aP<<(uint(D)%32)
aQ=2
aR=C+aQ
aS=aN-aQ
if aS!=0{C=aR
aN=aS
Z=ab
goto ac
}
if c&1==0{g=ab
goto b
}
aT=aR
ac=ab
goto Y
T:g=0
goto b
U:ad=aV
aX=f&2147483646
ae=aW
ad:af=1
bS=int32(*_u8(a,uint32(ad+af)))
aY=65280
E=8
aZ=int32(*_u16(a,uint32((bS^int32(uint32(ae&aY)>>(uint(E)%32)))<<(uint(af)%32))+uint32(_consts[21])))
a0=2
ag=ad+a0
bT=int32(*_u8(a,uint32(ag)))
bU=int32(*_u16(a,uint32((int32(uint32((aZ^ae<<(uint(E)%32))&aY)>>(uint(E)%32))^bT)<<(uint(af)%32))+uint32(_consts[21])))
ah=bU^aZ<<(uint(E)%32)
a1=aX-a0
if a1!=0{ad=ag
aX=a1
ae=ah
goto ad
}
if f&1==0{g=ah
goto b
}
a2=ag
ai=ah
goto V
J:b0= *_i32(a,uint32(d)+8)
if l5!=0{goto ae
}
a6=0
af:b1= *_i32(a,uint32(d)+16)
a7=a5
F=b1
ag:b2=int32(*_u8(a,uint32(F+8)))
if b2==0{goto o
}
Fn6527(m,b+16,F,l1,a6)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4=int32(*_i16(a,uint32(b)+14))
if base.B2i32(l5==0)|base.B2i32(u&65535==16384)|base.B2i32(b4==u)!=0{goto o
}
a8=0
Fn10898(m,a8,2,8476571,a8)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
a9= *_i32(a,uint32(b)+16)
if a9!=0{goto ah
}
ai: *_i64(a,uint32(b)+20)=0
goto g
ae:a6=b+14
goto af
o:ba=a7-1
if ba!=0{a7=ba
F=F+(32-b0<<2&16)
goto ag
}
goto K
ah:Fn11415(m,a9)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
*_i32(a,uint32(b)+16)=0
goto ai
L:aj=0
if l5==aj{o=aj
goto e
}
*_u16(a,uint32(l5))=uint16(u)
o=aj
goto e
}
func Fn6393(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,S,d,T,p,U,i,V,W,q,r,X,s,j,Y,Z int32
var t,u,aa,v,k,ab,w,ac,b,ad,c,ae,af,x,ag,ah int32
var y,ai,z,aj,A,ak,g,B,al,C,am,an,ao,ap,aq,ar int32
var l,D,as,E,at,h,F,au,G,H,av,I,J,K,L,N int32
var O,P,Q,R,aw,e int32
var ax,n,f float64
o=0
S=m.G0
d=S-48
m.G0=d
T= *_i32(a,uint32(l0)+28)
if T!=3{goto j
}
i=l0+48
V=int32(*_u8(a,uint32(l0)+56))
if V==6{goto k
}
q=1
r=Fn11520(m,i,q)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if r==0{I=i
J=q
goto e
}
s=r
l:j=l0- -64
Y=int32(*_u8(a,uint32(l0)+72))
if Y==6{goto m
}
t=2
u=Fn11520(m,j,t)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if u==0{I=j
J=t
goto e
}
v=u
n:k=l0+80
ab=int32(*_u8(a,uint32(l0)+88))
if ab==5{goto o
}
w=3
n=Fn11529(m,k,w)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if base.F64_eq(n,n)!=0{f=n
goto f
}
K=k
L=w
N=20
p:O=N
P=K
Q=L
R=9
q:Fn11503(m,R,Q,0,O,P)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
e= -1
b:m.G0=d+48
return e
j:p=3
Fn11502(m,p,p)
a=m.M
U=m.ExcPending
if U==0{O=0
P=o
Q=o
R=1
goto q
}
a:return 0
e:K=I
L=J
N=4
goto p
k:W= *_i32(a,uint32(i))
s=W
goto l
m:Z= *_i32(a,uint32(j))
v=Z
goto n
f:b=Fn6599(m,l1,s)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c=Fn6599(m,l1,v)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if l4==0{goto g
}
af= *_i32(a,uint32(b)+16)
x=Fn6962(m,b+20,af)
a=m.M
*_u16(a,uint32(l4))=uint16(x)
ag= *_i32(a,uint32(c)+16)
ah=Fn6962(m,c+20,ag)
a=m.M
if ah==base.I32_extend16_s(x){goto g
}
y=0
Fn10898(m,y,2,8476434,y)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
z= *_i32(a,uint32(b)+4)
if z&64!=0{goto c
}
aj= *_i32(a,uint32(b))
A=aj-1
*_i32(a,uint32(b))=A
if A!=0{goto c
}
if z&128!=0{goto r
}
Fn11415(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c:g= -1
B= *_i32(a,uint32(c)+4)
if B&64!=0{e=g
goto b
}
al= *_i32(a,uint32(c))
C=al-1
*_i32(a,uint32(c))=C
if C!=0{e=g
goto b
}
if B&128==0{H=g
goto h
}
Fn38023(m,c)
a=m.M
e=g
goto b
o:ax= *_f64(a,uint32(k))
f=ax
goto f
h:Fn11415(m,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
e=H
goto b
g:if base.F64_lt(f,float64(0))!=0{goto s
}
if base.F64_lt(base.F64_abs(base.F64_sub(f,base.F64_convert_i64_s(base.I64_trunc_sat_f64_s(f)))),float64(0.0001))!=0{goto t
}
*_f64(a,uint32(d)+40)=f
*_i32(a,uint32(d)+36)=c
*_i32(a,uint32(d)+32)=b
aq=Fn6514(m,l1,l4,l2,9274384,8868566,d+32)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
l=aq
i: *_i32(a,uint32(l3))=l
D= *_i32(a,uint32(b)+4)
if D&64!=0{goto d
}
as= *_i32(a,uint32(b))
E=as-1
*_i32(a,uint32(b))=E
if E!=0{goto d
}
if D&128!=0{goto u
}
Fn11415(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d:h=0
F= *_i32(a,uint32(c)+4)
if F&64!=0{e=h
goto b
}
au= *_i32(a,uint32(c))
G=au-1
*_i32(a,uint32(c))=G
if G!=0{e=h
goto b
}
if F&128==0{H=h
goto h
}
Fn38023(m,c)
a=m.M
e=h
goto b
r:Fn38023(m,b)
a=m.M
goto c
s: *_i32(a,uint32(d)+4)=c
*_i32(a,uint32(d))=b
am=Fn6514(m,l1,l4,l2,9274385,9208792,d)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
l=am
goto i
t: *_i32(a,uint32(d)+20)=c
*_i32(a,uint32(d)+16)=b
*_i32(a,uint32(d)+24)=base.I32_trunc_sat_f64_s(f)
ao=Fn6514(m,l1,l4,l2,9274384,9090594,d+16)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
l=ao
goto i
u:Fn38023(m,b)
a=m.M
goto d
}
func Fn6702(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aU,b,al,aV,n,aW,aX,aY,c,am,aZ,A,v,a0,a1,B int32
var C,a2,an,a3,D,E,a4,ao,F,w,a5,a6,ap,d,o,a7 int32
var aq,a8,G,H,a9,ar,ba,I,J,bb,as,g,at,bc,bd,K int32
var L,be,au,N,O,bf,av,p,bg,bh,bi,bj,bk,bl,bm,bn int32
var bo,bp,bq,br,aw,i,j,bs,ax,bt,P,Q,bu,ay,az,bv int32
var R,S,bw,aA,q,bx,T,by,bz,aB,x,aC,U,V,bA,bB int32
var bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR int32
var aD,aE,e,r,bS,aF,bT,W,X,bU,aG,bV,Y,Z,bW,aH int32
var h,aI,bX,bY,aa,ab,bZ,aJ,ac,ad,b0,aK,s,k,l,b1 int32
var aL,b2,ae,af,b3,aM,aN,b4,ag,ah,b5,aO,t,b6,ai,b7 int32
var b8,aP,y,aQ,aR,b9,ca,cb,cc,cd,z,ce,cf,u,cg,ch int32
var aS,ci,aj,cj,aT,ck,f int32
var ak int64
_,_=bx,b6
aU=m.G0
b=aU-112
m.G0=b
al= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+56)=0
ak=0
*_i64(a,uint32(b)+48)=ak
*_i64(a,uint32(b)+40)=ak
*_i64(a,uint32(b)+32)=ak
aV= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+20
n= -1
aW=Fn11538(m,aV,9154951,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW== -1{f=n
goto b
}
aY= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(aY))
am= *_i32(a,uint32(c)+24)
if am==0{f=n
goto b
}
aZ=0
*_u16(a,uint32(al-83304))=uint16(aZ)
*_i32(a,uint32(b)+28)=l3
*_i32(a,uint32(b)+24)=l2
A=b+16
v= *_i32(a,uint32(c)+20)
a0=int32(*_u8(a,uint32(c)+8))
if a0&4!=0{goto r
}
if v!=0{goto s
}
*_i32(a,uint32(A))=0
l:w=al-83320
a5=Fn6703(m,w,c,b+16,b+60)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5== -1{f=n
goto b
}
ap=b+16
d= *_i32(a,uint32(c)+20)
o= *_i32(a,uint32(ap))
a7= *_i32(a,uint32(c)+8)
aq=a7&4
if aq!=0{goto t
}
if uint32(d)<=uint32(o){goto c
}
ba= *_i32(a,uint32(c)+16)
I=o
J=ba+o<<5+8
u:bb=int32(*_u8(a,uint32(J)))
if bb!=0{g=I
goto m
}
as=I+1
if d!=as{I=as
J=J+32
goto u
}
c:bg= *_i32(a,uint32(b)+84)
bh= *_i32(a,uint32(b)+88)
Fn6964(m,b+24,bg,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(b)+100)
bk= *_i32(a,uint32(b)+104)
Fn6964(m,b+24,bj,bk)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *_i32(a,uint32(b)+92)
if bm!=0{goto v
}
w:bp= *_i32(a,uint32(b)+108)
if bp!=0{goto x
}
y:aw=int32(*_u16(a,uint32(b)+96))
i= *_i32(a,uint32(c)+20)
j= *_i32(a,uint32(b+16))
bs= *_i32(a,uint32(c)+8)
ax=bs&4
if ax==0{goto z
}
az=3
if uint32(i)<=uint32(j){x=az
goto g
}
bv= *_i32(a,uint32(c)+16)
R=j
S=bv+j<<4+8
A:bw=int32(*_u8(a,uint32(S)))
if bw!=0{q=R
goto i
}
aA=R+1
if i!=aA{R=aA
S=S+16
goto A
}
x=az
g:aC=x
B:if aC!=3{goto C
}
aR=aw
D:b9= *_i32(a,uint32(b)+32)
if b9<=0{goto n
}
ca=Fn6700(m,l0,l1,w,base.I32_extend16_s(aR),b+24,l4,1,l5)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if 0<=ca{goto n
}
Fn6963(m,b+24)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
f=n
b:m.G0=b+112
return f
a:return 0
j: *_i32(a,uint32(A))=F
goto l
o:F=v
goto j
s:a3= *_i32(a,uint32(c)+16)
D=0
E=a3+8
E:a4=int32(*_u8(a,uint32(E)))
if a4!=0{F=D
goto j
}
ao=D+1
if v!=ao{D=ao
E=E+32
goto E
}
goto o
F:a1= *_i32(a,uint32(c)+16)
B=0
C=a1+8
G:a2=int32(*_u8(a,uint32(C)))
if a2!=0{F=B
goto j
}
an=B+1
if v!=an{B=an
C=C+16
goto G
}
goto o
r:if v!=0{goto F
}
*_i32(a,uint32(A))=0
goto l
m:if uint32(d)<=uint32(g){goto c
}
at=d-1
if aq!=0{goto H
}
if g==at{p=d
goto d
}
bd= *_i32(a,uint32(c)+16)
N=bd+g<<5+40
O=g+1
I:bf=int32(*_u8(a,uint32(N)))
if bf==0{goto J
}
p=O
d: *_i32(a,uint32(ap))=p
goto c
t:if uint32(d)<=uint32(o){goto c
}
a8= *_i32(a,uint32(c)+16)
G=o
H=a8+o<<4+8
K:a9=int32(*_u8(a,uint32(H)))
if a9!=0{g=G
goto m
}
ar=G+1
if d!=ar{G=ar
H=H+16
goto K
}
goto c
L:K=bc+g<<4+24
L=g+1
M:be=int32(*_u8(a,uint32(K)))
if be==0{goto N
}
p=L
goto d
H:if g==at{p=d
goto d
}
bc= *_i32(a,uint32(c)+16)
goto L
N:au=L+1
if au!=d{K=K+16
L=au
goto M
}
p=d
goto d
J:av=O+1
if av!=d{N=N+32
O=av
goto I
}
p=d
goto d
v:bn= *_i32(a,uint32(b)+84)
Fn11415(m,bn)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto w
x:bq= *_i32(a,uint32(b)+100)
Fn11415(m,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto y
i:bx=base.B2i32(uint32(i)<=uint32(q))
if uint32(i)<=uint32(q){goto O
}
T=2
P:if ax!=0{x=T
goto g
}
if uint32(i)<=uint32(q){x=T
goto g
}
by= *_i32(a,uint32(c)+16)
bz= *_i32(a,uint32(by+q<<5)+24)
if bz!=0{goto Q
}
aB=2
R:x=aB
goto g
z:if uint32(i)<=uint32(j){q=j
goto i
}
bt= *_i32(a,uint32(c)+16)
P=j
Q=bt+j<<5+8
S:bu=int32(*_u8(a,uint32(Q)))
if bu!=0{q=P
goto i
}
ay=P+1
if i!=ay{P=ay
Q=Q+32
goto S
}
aC=3
goto B
O:T=3
goto P
Q:aB=1
goto R
C:U=am-1
V=aw
T:bA=Fn6703(m,w,c,b+16,b+60)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA== -1{f=n
goto b
}
bC=int32(*_u16(a,uint32(b)+96))
if bC==V&65535{goto p
}
bD=Fn6700(m,l0,l1,w,base.I32_extend16_s(V),b+24,l4,base.B2i32(U==0),l5)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if 0<=bD{goto p
}
Fn6963(m,b+24)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
f=n
goto b
U:aR=aD
goto D
p:bG= *_i32(a,uint32(b)+84)
bH= *_i32(a,uint32(b)+88)
Fn6964(m,b+24,bG,bH)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(b)+100)
bK= *_i32(a,uint32(b)+104)
Fn6964(m,b+24,bJ,bK)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *_i32(a,uint32(b)+92)
if bM!=0{goto V
}
W:bP= *_i32(a,uint32(b)+108)
if bP!=0{goto X
}
Y:aD=int32(*_u16(a,uint32(b)+96))
aE=b+16
e= *_i32(a,uint32(c)+20)
r= *_i32(a,uint32(aE))
bS= *_i32(a,uint32(c)+8)
aF=bS&4
if aF!=0{goto Z
}
if uint32(e)<=uint32(r){goto e
}
bV= *_i32(a,uint32(c)+16)
Y=r
Z=bV+r<<5+8
aa:bW=int32(*_u8(a,uint32(Z)))
if bW!=0{h=Y
goto q
}
aH=Y+1
if e!=aH{Y=aH
Z=Z+32
goto aa
}
e:k= *_i32(a,uint32(c)+20)
l= *_i32(a,uint32(b+16))
b1= *_i32(a,uint32(c)+8)
aL=b1&4
if aL==0{goto ab
}
aN=3
if uint32(k)<=uint32(l){y=aN
goto h
}
b4= *_i32(a,uint32(c)+16)
ag=l
ah=b4+l<<4+8
ac:b5=int32(*_u8(a,uint32(ah)))
if b5!=0{t=ag
goto k
}
aO=ag+1
if k!=aO{ag=aO
ah=ah+16
goto ac
}
y=aN
h:aQ=y
ad:if aQ!=3{U=U-1
V=aD
goto T
}
goto U
V:bN= *_i32(a,uint32(b)+84)
Fn11415(m,bN)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto W
X:bQ= *_i32(a,uint32(b)+100)
Fn11415(m,bQ)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto Y
q:if uint32(e)<=uint32(h){goto e
}
aI=e-1
if aF!=0{goto ae
}
if h==aI{s=e
goto f
}
bY= *_i32(a,uint32(c)+16)
ac=bY+h<<5+40
ad=h+1
af:b0=int32(*_u8(a,uint32(ac)))
if b0==0{goto ag
}
s=ad
f: *_i32(a,uint32(aE))=s
goto e
Z:if uint32(e)<=uint32(r){goto e
}
bT= *_i32(a,uint32(c)+16)
W=r
X=bT+r<<4+8
ah:bU=int32(*_u8(a,uint32(X)))
if bU!=0{h=W
goto q
}
aG=W+1
if e!=aG{W=aG
X=X+16
goto ah
}
goto e
ai:aa=bX+h<<4+24
ab=h+1
aj:bZ=int32(*_u8(a,uint32(aa)))
if bZ==0{goto ak
}
s=ab
goto f
ae:if h==aI{s=e
goto f
}
bX= *_i32(a,uint32(c)+16)
goto ai
ak:aJ=ab+1
if aJ!=e{aa=aa+16
ab=aJ
goto aj
}
s=e
goto f
ag:aK=ad+1
if aK!=e{ac=ac+32
ad=aK
goto af
}
s=e
goto f
k:b6=base.B2i32(uint32(k)<=uint32(t))
if uint32(k)<=uint32(t){goto al
}
ai=2
am:if aL!=0{y=ai
goto h
}
if uint32(k)<=uint32(t){y=ai
goto h
}
b7= *_i32(a,uint32(c)+16)
b8= *_i32(a,uint32(b7+t<<5)+24)
if b8!=0{goto an
}
aP=2
ao:y=aP
goto h
ab:if uint32(k)<=uint32(l){t=l
goto k
}
b2= *_i32(a,uint32(c)+16)
ae=l
af=b2+l<<5+8
ap:b3=int32(*_u8(a,uint32(af)))
if b3!=0{t=ae
goto k
}
aM=ae+1
if k!=aM{ae=aM
af=af+32
goto ap
}
aQ=3
goto ad
al:ai=3
goto am
an:aP=1
goto ao
n:Fn6963(m,b+24)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
z=0
ce= *_i32(a,uint32(w))
cf=int32(*_u16(a,uint32(ce)+148))
if cf!=1{f=z
goto b
}
u= *_i32(a,uint32(l0)+16)
cg=int32(*_u8(a,uint32(l0)+24))
if cg!=10{goto aq
}
aj= *_i32(a,uint32(u)+8)
cj= *_i32(a,uint32(u)+12)
aT= *_i32(a,uint32(u)+16)
*_i32(a,uint32(l1)+8)=aT
*_i32(a,uint32(l1)+4)=cj
*_i32(a,uint32(l1))=aj
if aT&65280==0{f=z
goto b
}
ck= *_i32(a,uint32(aj))
*_i32(a,uint32(aj))=ck+1
f=z
goto b
aq:ch= *_i32(a,uint32(l0)+20)
aS= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=aS
*_i32(a,uint32(l1)+4)=ch
*_i32(a,uint32(l1))=u
if aS&65280==0{f=z
goto b
}
ci= *_i32(a,uint32(u))
*_i32(a,uint32(u))=ci+1
f=z
goto b
}
func Fn6887(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,aw,b,I,g,ax,ay,az,aA,aB,aC,aD,aE,J,aF,aG int32
var aH,aI,r,aJ,f,c,s,j,aK,K,h,L,d,aL,N,O int32
var k,P,t,u,aM,aN,Q,l,R,aO,v,S,T,U,V,w int32
var aP,W,aQ,X,n,Y,x,y,aR,aS,Z,o,aa,aT,z,ab int32
var ac,ad,ae,A,aU,af,aV,ag,ah,B,ai,C,D,aW,aj,p int32
var ak,al,E,aX,aY,F,am,an,G,aZ,ao,a0,e,ap,a1,a2 int32
var a3,aq,a4,a5,ar,a6,as,a7,a8,a9,ba,bb,bc,bd,be,bf int32
var bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv int32
var bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ int32
var at,q,bK,H,au,bL,av,bM int64
_,_,_=aA,bj,bs
i=0
aw=m.G0
b=aw-80
m.G0=b
I= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+72)=i
*_i32(a,uint32(b)+68)=i
*_i32(a,uint32(b)+64)=i
*_i32(a,uint32(b)+60)=i
*_i64(a,uint32(b)+48)=0
g=I-83320
ax= *_i32(a,uint32(g))
ay=int32(*_u16(a,uint32(ax)+148))
if ay==1{goto i
}
aC= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+20))=b+48
*_i32(a,uint32(b+16))=b+60
*_i32(a,uint32(b)+12)=b+72
*_i32(a,uint32(b)+8)=b+56
*_i32(a,uint32(b)+4)=b- -64
*_i32(a,uint32(b))=b+68
aD=Fn11538(m,aC,8805159,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD== -1{goto j
}
J=1
*_u16(a,uint32(I-83304))=uint16(J)
aF= *_i32(a,uint32(b)+56)
at=Fn6612(m,aF,b+47)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i64(a,uint32(b)+32)=at
aH=int32(*_u8(a,uint32(b)+47))
if aH==1{goto k
}
aI= *_i32(a,uint32(g))
r=Fn6516(m,aI,b+68,b- -64)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
f= *_i32(a,uint32(b)+68)
c= *_i32(a,uint32(b)+64)
s=0
if c<=s{h=s
goto e
}
j=s
l:aK=int32(*_u8(a,uint32(f+j)))
if aK==123{h=j
goto e
}
K=j+1
if c!=K{j=K
goto l
}
m:if c<=0{goto n
}
O=0
if c!=1{goto o
}
V=f
w=O
p:aP=int32(*_u8(a,uint32(V)))
W=8
aQ=int32(*_u16(a,uint32((aP^int32(uint32(w&65280)>>(uint(W)%32)))<<1)+uint32(_consts[21])))
e=aQ^w<<(uint(W)%32)
b:ap= *_i32(a,uint32(g))
a1=int32(*_u8(a,uint32(ap)+180))
if a1&2!=0{goto q
}
aq=J
r:q=at
s:a4=int32(*_u8(a,uint32(l1)+8))
if a4==7{goto t
}
au=q
u:a9= *_i32(a,uint32(b)+68)
ba= *_i32(a,uint32(b)+64)
bb= *_i32(a,uint32(b)+72)
bc= *_i32(a,uint32(b)+60)
bL= *_i64(a,uint32(b)+48)
bd=Fn6364(m,b+76,l2,a9,ba,au,bb,bc,bL)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(b)+76)
bg=Fn6974(m,g,base.I32_extend16_s(e&16383),bf,bd)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg== -1{goto v
}
bp=Fn7005(m,l1,g,l2,b+32)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp== -1{goto w
}
by= *_i32(a,uint32(l1))
bz= *_i32(a,uint32(by)+24)
bA= *_i32(a,uint32(b)+76)
Fn11415(m,bA)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *_i32(a,uint32(g))
bD= *_i32(a,uint32(bC)+180)
if bD&1==0{goto f
}
av= *_i64(a,uint32(b)+32)
if av==0{goto f
}
if bz==0{q=av
goto s
}
f:if aq==0{goto x
}
y:if r!=0{goto z
}
g:bI= *_i32(a,uint32(b)+56)
bM= *_i64(a,uint32(b)+32)
Fn6611(m,bI,bM)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
c:m.G0=b+80
return
i:az= *(*int32)(unsafe.Add(a,_consts[23]))
aA=Fn11970(m,az,9601673,0)
a=m.M
aB=m.ExcPending
if aB==0{*_i32(a,uint32(l1)+8)=2
goto c
}
a:return
j: *_i32(a,uint32(l1)+8)=2
goto c
k: *_i32(a,uint32(l1)+8)=2
goto c
A:if d<=0{goto B
}
ag=f+h
ah=0
if d!=1{goto C
}
an=ag
G=ah
D:aZ=int32(*_u8(a,uint32(an)+1))
ao=8
a0=int32(*_u16(a,uint32((aZ^int32(uint32(G&65280)>>(uint(ao)%32)))<<1)+uint32(_consts[21])))
e=a0^G<<(uint(ao)%32)
goto b
d:if c<=0{goto E
}
X=0
if c!=1{goto F
}
ae=f
A=X
G:aU=int32(*_u8(a,uint32(ae)))
af=8
aV=int32(*_u16(a,uint32((aU^int32(uint32(A&65280)>>(uint(af)%32)))<<1)+uint32(_consts[21])))
e=aV^A<<(uint(af)%32)
goto b
H:if h^-1+c==d{goto d
}
if d!=0{goto A
}
goto d
e:if c==h{goto m
}
L=h+1
if c<=L{goto d
}
d=0
I:aL=int32(*_u8(a,uint32(d+(f+L))))
if aL==125{goto H
}
N=d+1
if h^-1+c!=N{d=N
goto I
}
goto d
n:e=0
goto b
o:k=f
P=c&2147483646
t=O
J:u=1
aM=int32(*_u8(a,uint32(k+u)))
aN=int32(*_u8(a,uint32(k)))
Q=65280
l=8
R=int32(*_u16(a,uint32((aN^int32(uint32(t&Q)>>(uint(l)%32)))<<(uint(u)%32))+uint32(_consts[21])))
aO=int32(*_u16(a,uint32((aM^int32(uint32((R^t<<(uint(l)%32))&Q)>>(uint(l)%32)))<<(uint(u)%32))+uint32(_consts[21])))
v=aO^R<<(uint(l)%32)
S=2
T=k+S
U=P-S
if U!=0{k=T
P=U
t=v
goto J
}
if c&1==0{e=v
goto b
}
V=T
w=v
goto p
E:e=0
goto b
F:n=f
Y=c&2147483646
x=X
K:y=1
aR=int32(*_u8(a,uint32(n+y)))
aS=int32(*_u8(a,uint32(n)))
Z=65280
o=8
aa=int32(*_u16(a,uint32((aS^int32(uint32(x&Z)>>(uint(o)%32)))<<(uint(y)%32))+uint32(_consts[21])))
aT=int32(*_u16(a,uint32((aR^int32(uint32((aa^x<<(uint(o)%32))&Z)>>(uint(o)%32)))<<(uint(y)%32))+uint32(_consts[21])))
z=aT^aa<<(uint(o)%32)
ab=2
ac=n+ab
ad=Y-ab
if ad!=0{n=ac
Y=ad
x=z
goto K
}
if c&1==0{e=z
goto b
}
ae=ac
A=z
goto G
B:e=0
goto b
C:B=ag
ai=d&2147483646
C=ah
L:D=1
aW=int32(*_u8(a,uint32(B+D)))
aj=65280
p=8
ak=int32(*_u16(a,uint32((aW^int32(uint32(C&aj)>>(uint(p)%32)))<<(uint(D)%32))+uint32(_consts[21])))
al=2
E=B+al
aX=int32(*_u8(a,uint32(E)))
aY=int32(*_u16(a,uint32((int32(uint32((ak^C<<(uint(p)%32))&aj)>>(uint(p)%32))^aX)<<(uint(D)%32))+uint32(_consts[21])))
F=aY^ak<<(uint(p)%32)
am=ai-al
if am!=0{B=E
ai=am
C=F
goto L
}
if d&1==0{e=F
goto b
}
an=E
G=F
goto D
q:a2=Fn6516(m,ap,b+72,b+60)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
aq=base.B2i32(a2==0)
goto r
t:a5=int32(*_u8(a,uint32(l1)+9))
if a5==0{H=q
goto h
}
ar= *_i32(a,uint32(l1))
a6= *_i32(a,uint32(ar))
as=a6-1
*_i32(a,uint32(ar))=as
if as!=0{H=q
goto h
}
a7= *_i32(a,uint32(l1))
Fn13802(m,a7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
bK= *_i64(a,uint32(b)+32)
H=bK
h: *_i32(a,uint32(l1)+8)=1
au=H
goto u
v:bi= *(*int32)(unsafe.Add(a,_consts[23]))
bj=Fn11970(m,bi,9008122,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if r!=0{goto M
}
N:bn= *_i32(a,uint32(b)+76)
Fn11415(m,bn)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
M:bl= *_i32(a,uint32(b)+68)
Fn11415(m,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto N
w:br= *(*int32)(unsafe.Add(a,_consts[23]))
bs=Fn11970(m,br,8904775,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if r!=0{goto O
}
P:bw= *_i32(a,uint32(b)+76)
Fn11415(m,bw)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
O:bu= *_i32(a,uint32(b)+68)
Fn11415(m,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto P
x:bE= *_i32(a,uint32(b)+72)
Fn11415(m,bE)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto y
z:bG= *_i32(a,uint32(b)+68)
Fn11415(m,bG)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto g
goto g
}
func Fn7955(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,b,L,N,O,P,Q,R,S,T,U,h,k,V,w,x int32
var y,W,X,Y,l,c,Z,n,d,aa,z,o,p,A,ab,ac int32
var q,B,C,D,f,ad,e,r,E,ae,F,i,G,s,j,t int32
var af,ag,u,H,ah,ai,aj,I,v,ak,al,am,an,ao,ap,aq int32
var J int32
var g int64
_,_=X,an
K=m.G0
b=K-48
m.G0=b
L= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+32
*_i32(a,uint32(b)+4)=b+24
*_i32(a,uint32(b))=b+44
N=Fn11538(m,L,8785246,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N== -1{goto d
}
g= *_i64(a,uint32(b)+32)
if g<=0{goto e
}
if 4294967296<=uint64(g){goto f
}
h= *_i32(a,uint32(b)+24)
k=base.I32_wrap_i64(g)
if g&(g-1)==0{goto g
}
V=base.I32_rem_u_s(h,k)
w=V
h:x= -1
y=k+(w^x)
if uint32(h^x)<=uint32(y){goto i
}
l=h+y
c=Fn11462(m,(l+29)&-8)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
n=l+1
*_i32(a,uint32(c)+16)=n
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d= *_i32(a,uint32(b)+24)
if d!=0{goto j
}
k:D=c+20
f= *_i32(a,uint32(b)+32)
ad=m.G0
e=ad-16
m.G0=e
if f==0{goto l
}
r=f-1
if f&r==0{goto m
}
ae=base.I32_rem_u_s(d,f)
F=d^ -1
i=r-ae
n:if uint32(F)<=uint32(i){goto o
}
G=i+d
if uint32(n)<=uint32(G){goto p
}
s=0
*_u8(a,uint32(e)+15)=uint8(s)
j=G+D
t=s
q:af=int32(*_u8(a,uint32(j)))
ag=int32(*_u8(a,uint32(e)+15))
u=1
H=int32(uint32(i^t-u)>>24)
ah=af&ag|H&128
*_u8(a,uint32(j))=uint8(ah)
ai=int32(*_u8(a,uint32(e)+15))
aj=ai|H
*_u8(a,uint32(e)+15)=uint8(aj)
I=t+u
if f!=I{j=j-u
t=I
goto q
}
v=s
c:m.G0=e+16
if v!=0{goto r
}
ap=0
*_u8(a,uint32(D+n))=uint8(ap)
*_i32(a,uint32(l1))=c
aq= *_i32(a,uint32(c)+4)
if aq&64!=0{goto s
}
J=262
t: *_i32(a,uint32(l1)+8)=J
b:m.G0=b+48
return
a:return
d:P= *(*int32)(unsafe.Add(a,_consts[24]))
Fn7880(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
e:R= *(*int32)(unsafe.Add(a,_consts[25]))
Fn11514(m,R,2,9435437,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
f:T= *(*int32)(unsafe.Add(a,_consts[25]))
Fn11514(m,T,2,8959646,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
g:w=h&(k-1)
goto h
i:W= *(*int32)(unsafe.Add(a,_consts[25]))
X=Fn11970(m,W,8959432,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
j: *_i32(a,uint32(b)+28)=1
aa= *_i32(a,uint32(b)+44)
z=0
o=z
p=z
A=d
u:ab=int32(*_u8(a,uint32(o+aa)))
*_u8(a,uint32(p+(c+20)))=uint8(ab)
ac= *_i32(a,uint32(b)+28)
q=A-ac
B=int32(uint32(0-(int32(uint32(q)>>16)|q&65535))>>31)
*_i32(a,uint32(b)+28)=B
C=p+1
if uint32(C)<=uint32(l){o=B+o
p=C
A=q
goto u
}
goto k
o:Fn37036(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l:v= -1
goto c
m:E=d^ -1
F=E
i=r&E
goto n
p:v= -1
goto c
r:Fn11415(m,c)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *(*int32)(unsafe.Add(a,_consts[25]))
an=Fn11970(m,am,8647430,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
s:J=6
goto t
}
func Fn8071(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,b,e,L,N,O,P,t,u,Q,R,v,S,T,U,V int32
var w,W,X,j,Y,k,Z,l,aa,ab,ac,i,x,ad,y,n int32
var ae,o,z,p,af,q,ag,ah,A,ai,B,C,D,aj,ak,al int32
var am,an,E,ao,ap,r,aq,ar,as,s,at,au,c,d,av,aw int32
var ax,f,ay,az,g,aA,F,G,H,I,aB,aC,aD,h,aE,J int32
var aF int64
_,_,_=Q,aa,ag
K=m.G0
b=K-48
m.G0=b
e= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(b))=0
L= *_i32(a,uint32(l0)+28)
if L!=0{goto e
}
O=Fn9457(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+12)=O
t=e-32
aF=int64(*_u32(a,uint32(t)))
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=aF&16842751
u=2
Q=Fn13743(m,b,u,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
v= *_i32(a,uint32(b))
S= *_i32(a,uint32(v)+16)
T=14968
*_u16(a,uint32(v+S)+20)=uint16(T)
U= *_i32(a,uint32(b))
*_i32(a,uint32(U)+16)=2
Fn9452(m,b,b+16,b+12)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
w=1
W=int32(*_u8(a,uint32(t)+3))
if W&w==0{goto f
}
n= *_i32(a,uint32(b))
if n==0{q=u
goto g
}
ae= *_i32(a,uint32(n)+16)
o=ae
z=n
h:p=o+2
af= *_i32(a,uint32(b)+4)
if uint32(p)<uint32(af){B=o
C=p
D=z
goto i
}
q=p
g:ag=Fn13743(m,b,q,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
A= *_i32(a,uint32(b))
ai= *_i32(a,uint32(A)+16)
B=ai
C=q
D=A
i:aj=14957
*_u16(a,uint32(B+D)+20)=uint16(aj)
ak= *_i32(a,uint32(b))
*_i32(a,uint32(ak)+16)=C
al= *_i32(a,uint32(e)+12)
if 1073741824<=uint32(al){goto j
}
E= *_i32(a,uint32(e)+24)
if E!=0{r=E
goto c
}
ao=Fn13538(m,e)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
r=ao
c: *_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=r
Fn9452(m,b,b+32,b+12)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(b)+12)
Fn9459(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
s= *_i32(a,uint32(b))
if s!=0{goto k
}
aD= *(*int32)(unsafe.Add(a,_consts[26]))
h=aD
b: *_i32(a,uint32(l1))=h
aE= *_i32(a,uint32(h)+4)
if aE&64!=0{goto l
}
J=262
m: *_i32(a,uint32(l1)+8)=J
n:m.G0=b+48
return
e:Fn11501(m)
a=m.M
N=m.ExcPending
if N==0{goto n
}
a:return
f:Fn9452(m,b,e-56,b+12)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
j= *_i32(a,uint32(b))
if j!=0{goto o
}
l=w
p:aa=Fn13743(m,b,l,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b))
i=l
x=ac
q:ad=59
*_u8(a,uint32(i+x+19))=uint8(ad)
y= *_i32(a,uint32(b))
*_i32(a,uint32(y)+16)=i
o=i
z=y
goto h
o:Y= *_i32(a,uint32(j)+16)
k=Y+1
Z= *_i32(a,uint32(b)+4)
if uint32(k)<uint32(Z){i=k
x=j
goto q
}
l=k
goto p
j:am=Fn13497(m,e)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
r=am
goto c
k:at= *_i32(a,uint32(s)+16)
au=0
*_u8(a,uint32(s+at)+20)=uint8(au)
c= *_i32(a,uint32(b))
d= *_i32(a,uint32(c)+16)
av= *_i32(a,uint32(b)+4)
if uint32(av)<=uint32(d){goto r
}
aw=int32(*_u8(a,uint32(c)+4))
if aw&64!=0{goto d
}
ax= *_i32(a,uint32(c))
if ax!=1{goto d
}
f=Fn11467(m,c,1,d,24)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f)+16)=d
az= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=az& -513
*_i32(a,uint32(b)+4)=d
h=f
goto b
r:h=c
goto b
d:g=Fn11462(m,(d+28)&-8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(g)+16)=d
*_i64(a,uint32(g))=94489280513
*_i64(a,uint32(g)+8)=0
F= *_i32(a,uint32(c)+16)
if uint32(d)<uint32(F){goto s
}
G=F
t:H=G+1
if H!=0{goto u
}
v:aB=int32(*_u8(a,uint32(c)+4))
if aB&64==0{goto w
}
x: *_i32(a,uint32(b)+4)=d
h=g
goto b
s:G=d
goto t
u:I=20
base.MemoryCopy(m,g+I,c+I,H)
goto v
w:aC= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aC-1
goto x
l:J=6
goto m
}
func Fn8618(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,G,ah,H,j,I,ai,J,K,L,N,O,P,aj,k,ak int32
var al,Q,am,l,R,an,b,r,S,s,ao,T,ap,U,t,n int32
var d,aq,V,ar,e,u,as,at,au,W,X,h,av,aw,o,ax int32
var i,Y,Z,ay,az,p,f,aA,v,aB,aC,aD,aE,aF,aG,c int32
var aH,g,w,aI,x,aJ,aa,aK,y,z,ab,A,B,C,D,aL int32
var ac,q,ad,ae,af,aM,E,aN,ag int64
F= *_i32(a,uint32(l0)+28)
if uint32(F-3)<=4294967293{goto k
}
j=l0+48
I=9
ai=int32(*_u8(a,uint32(l0)+56))
if ai!=7{goto l
}
J=1
if F==J{goto c
}
K=int32(*_u8(a,uint32(l0)+72))
if K==3{k=J
goto d
}
L=2
if K==L{goto c
}
N=2
O=l0- -64
P=Fn11523(m,O,N)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if P==2{A=O
B=N
C=I
D=L
goto b
}
k=base.B2i32(P!=0)
d:ak= *_i32(a,uint32(j))
al= *_i32(a,uint32(ak)+24)
Q=Fn13257(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=Q
l= *_i32(a,uint32(j))
R= *_i32(a,uint32(l)+8)
if k!=0{goto e
}
if R&4==0{goto e
}
Fn13263(m,Q)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
b= *_i32(a,uint32(l1))
r= *_i32(a,uint32(b)+20)
S= *_i32(a,uint32(j))
s= *_i32(a,uint32(S)+20)
if s==0{h=r
goto f
}
ao= *_i32(a,uint32(b)+16)
T=4
ap= *_i32(a,uint32(S)+16)
U=ap+s<<(uint(T)%32)
t=r
n=ao+r<<(uint(T)%32)
ac=base.I64_extend_i32_u(s)
m:d=U-16
q=1-ac
n:aq=int32(*_u8(a,uint32(d+8)))
switch aq{case 0:goto o
default:case 10:goto p
}
e=d
g:u= *_i32(a,uint32(e))
as=int32(*_u8(a,uint32(e)+9))
if as!=0{goto q
}
W=u
r:af=0
aM= *_i64(a,uint32(e)+4)
*_i64(a,uint32(n)+4)=aM
*_i32(a,uint32(n))=W
X=t+1
if q!=af{U=d
t=X
n=n+16
ac=af-q
goto m
}
h=X
f: *_i32(a,uint32(b)+32)=0
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(h)
av= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=h
aw= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=aw+(h-av)
return
b:Fn11503(m,C,B,0,D,A)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
return
k:G=1
Fn11502(m,G,2)
a=m.M
ah=m.ExcPending
if ah==0{H=0
A=H
B=H
C=G
D=0
goto b
}
a:return
l:A=j
B=1
C=I
D=6
goto b
c:k=0
goto d
e:o= *_i32(a,uint32(l)+20)
if o!=0{goto s
}
t:return
p:V= *_i32(a,uint32(d))
ar= *_i32(a,uint32(V))
if ar!=1{e=d
goto g
}
e=V+8
goto g
o:ad=1
ae=q+ad
if ae!=ad{d=d-16
q=ae
goto n
}
h=t
goto f
q:at= *_i32(a,uint32(u))
*_i32(a,uint32(u))=at+1
au= *_i32(a,uint32(e))
W=au
goto r
s:ax= *_i32(a,uint32(l)+16)
i=ax+o*(32-R<<2&16)
Y=o
Z=0
E=base.I64_extend_i32_u(o)-1
u:ay=int32(*_u8(a,uint32(l)+8))
if ay&4!=0{goto v
}
az= *_i32(a,uint32(i-8))
aN= *_i64(a,uint32(i-16))
p=az
ag=aN
f=i-32
w:aA=int32(*_u8(a,uint32(f)+8))
if aA!=0{goto x
}
y:ab=Y-1
if ab!=0{i=f
Y=ab
Z=p
E=E-1
goto u
}
goto t
v:p=Z
ag=E
f=i-16
goto w
x:v= *_i32(a,uint32(l1))
if p!=0{goto z
}
if k!=0{goto A
}
aF=Fn13302(m,v,f)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
c=aF
h:aH=int32(*_u8(a,uint32(c)+9))
if aH==0{goto i
}
g= *_i32(a,uint32(c))
w= *_i32(a,uint32(g))
aI=int32(*_u8(a,uint32(c)+8))
if aI!=10{goto B
}
if w!=1{goto C
}
x= *_i32(a,uint32(g)+8)
aJ= *_i32(a,uint32(g)+12)
aa= *_i32(a,uint32(g)+16)
*_i32(a,uint32(c)+8)=aa
*_i32(a,uint32(c)+4)=aJ
*_i32(a,uint32(c))=x
if aa&65280==0{goto i
}
aK= *_i32(a,uint32(x))
y=aK
z=x
j: *_i32(a,uint32(z))=y+1
i:goto y
z:aB=Fn13285(m,v,p,f)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
c=aB
goto h
A:aD=Fn13300(m,v,ag,f)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
c=aD
goto h
B:y=w
z=g
goto j
C:y=w
z=g
goto j
}
func Fn8643(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var q,ap,aq,ar,b,r,as,at,au,av,D,E,s,t,F,aw int32
var u,g,ax,G,H,ay,I,J,az,aA,aB,K,c,aC,L,aD int32
var aE,aF,v,N,aG,O,j,P,d,aH,aI,e,Q,R,aJ,S int32
var aK,T,f,U,w,V,aL,W,x,aM,X,y,Y,k,l,Z int32
var aN,aO,aa,z,ab,A,n,aP,aQ,ac,aR,aS,ad,aT,aU,aV int32
var aW,B,ae,aX,i,af,aY,aZ,ag,a0,ah,a1,ai,aj,o,a2 int32
var ak,C,p,a3,a4,al,a5,a6,am,a7,a8,a9,ba,an int32
var bb,h,ao,bc,bd,be int64
_,_=aV,a9
q=0
ap=m.G0
aq=m.G4
if ap-aq<65536{goto k
}
ar=m.G0
b=ar-48
m.G0=b
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+44)=r
if l2==1{goto l
}
*_i32(a,uint32(b)+36)=b+44
*_i32(a,uint32(b)+32)=b+40
au=Fn11538(m,r,9510954,b+32)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
if au== -1{goto d
}
D=0
if l2!=0{goto m
}
E=6628
n:s=base.B2i32(l2!=D)
t=E
o:F= *_i32(a,uint32(b)+44)
if F!=0{goto p
}
q:aD=Fn13254(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aD
aF= *_i32(a,uint32(b)+40)
v= *_i32(a,uint32(aF))
N= *_i32(a,uint32(v)+20)
if N==0{goto d
}
aG= *_i32(a,uint32(v)+16)
O=q
j=q
P=N
d=aG
r:aH=int32(*_u8(a,uint32(v)+8))
if aH&4!=0{goto s
}
aI= *_i32(a,uint32(d)+24)
bb= *_i64(a,uint32(d)+16)
e=aI
Q=j
h=bb
R=d+32
t:aJ=int32(*_u8(a,uint32(d)+8))
switch aJ{case 0:goto c
default:f=d
case 10:goto u
}
v:U= *_i32(a,uint32(b)+44)
if e!=0{goto w
}
if 2<=uint32(U){goto x
}
y:a6=int32(*_u8(a,uint32(f)+9))
if a6!=0{goto z
}
A:a8= *_i32(a,uint32(l1))
a9=Fn13300(m,a8,h,f)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
c:an=P-1
if an!=0{O=e
j=Q
P=an
d=R
goto r
}
d:m.G0=b+48
return
k:base.Wasm_trap_unreachable()
for{}
l: *_i32(a,uint32(b)+28)=28000840
*_i32(a,uint32(b)+24)=28000792
*_i32(a,uint32(b)+20)=b+44
*_i32(a,uint32(b)+16)=b+40
as=Fn11538(m,r,8869200,b+16)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if as== -1{goto d
}
s=q
t=6627
goto o
b:return
m:E=D
goto n
p:aw= *_i32(a,uint32(b)+40)
u=0
g=aw
B:ax=int32(*_u8(a,uint32(g+8)))
if ax!=7{goto C
}
L=u+1
if F!=L{u=L
g=g+16
goto B
}
goto q
C:G=int32(*_u8(a,uint32(g)+8))
if G==10{goto D
}
I=g
J=G
E:switch J&255-2{case 0:goto F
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
default:K=8793884
}
U:c=K
a: *_i32(a,uint32(b))=c
Fn11510(m,u+1,8752040,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
goto d
S:K=8787396
goto U
G:c=8879606
goto a
F:c=8905609
goto a
N:base.Wasm_trap_unreachable()
for{}
T:c=8524527
goto a
R:c=9023364
goto a
Q:c=9017202
goto a
K:c=8423666
goto a
P:c=8952703
goto a
O:c=8952984
goto a
M:c=8987399
goto a
J:c=8850815
goto a
I:c=8524692
goto a
H:c=8482294
goto a
L:az= *_i32(a,uint32(I))
aA= *_i32(a,uint32(az)+16)
aB= *_i32(a,uint32(aA)+4)
c=aB+20
goto a
D:H= *_i32(a,uint32(g))
ay=int32(*_u8(a,uint32(H)+16))
I=H+8
J=ay
goto E
s:e=O
Q=j+1
h=base.I64_extend_i32_u(j)
R=d+16
goto t
u:S= *_i32(a,uint32(d))
aK= *_i32(a,uint32(S))
if aK==1{goto V
}
T=d
W:f=T
goto v
V:T=S+8
goto W
w:if 2<=uint32(U){goto X
}
Y:aS=int32(*_u8(a,uint32(f)+9))
if aS!=0{goto Z
}
aa:aU= *_i32(a,uint32(l1))
aV=Fn13285(m,aU,e,f)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
goto c
X:w=16
V=1
ab:aL= *_i32(a,uint32(b)+40)
W= *_i32(a,uint32(aL+w))
x= *_i32(a,uint32(W)+16)
aM= *_i32(a,uint32(W)+12)
ao= *_i64(a,uint32(e)+8)
X= *_i32(a,uint32(x+(aM|base.I32_wrap_i64(ao))<<2))
if X== -1{goto ac
}
y=X+x
Y= *_i32(a,uint32(y)+24)
if Y==e{A=y
goto g
}
k=y
l=Y
ad:bc= *_i64(a,uint32(k)+16)
if bc!=ao{goto e
}
if l==0{goto e
}
Z= *_i32(a,uint32(l)+16)
aN= *_i32(a,uint32(e)+16)
if Z!=aN{goto e
}
aO=Fn37983(m,l+20,e+20,Z)
a=m.M
if aO==0{A=k
goto g
}
e:aa= *_i32(a,uint32(k)+12)
if aa== -1{goto ae
}
z=aa+x
ab= *_i32(a,uint32(z)+24)
if ab!=e{k=z
l=ab
goto ad
}
A=z
g:n=A
h:if n!=0{goto af
}
ag:ac=V+1
aR= *_i32(a,uint32(b)+44)
if uint32(ac)<uint32(aR){w=w+16
V=ac
goto ab
}
goto Y
ac:n=0
goto h
ae:n=0
goto h
af:if s!=0{goto c
}
aP=m.T0[t].(func(*base.Module,int32,int32)int32)(m,f,n)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
if aP==0{goto c
}
goto ag
Z:ad= *_i32(a,uint32(f))
aT= *_i32(a,uint32(ad))
*_i32(a,uint32(ad))=aT+1
goto aa
x:B=16
ae=1
ah:aX= *_i32(a,uint32(b)+40)
i= *_i32(a,uint32(aX+B))
af=0
aY=int32(*_u8(a,uint32(i)+8))
if aY&4!=0{goto ai
}
ah= *_i32(a,uint32(i)+16)
a1= *_i32(a,uint32(i)+12)
ai= *_i32(a,uint32(ah+(a1|base.I32_wrap_i64(h))<<2))
if ai== -1{C=af
goto f
}
aj=ai
aj:o=aj+ah
be= *_i64(a,uint32(o)+16)
if be!=h{goto i
}
a2= *_i32(a,uint32(o)+24)
if a2!=0{goto i
}
p=o
j:if p!=0{goto ak
}
al:al=ae+1
a5= *_i32(a,uint32(b)+44)
if uint32(al)<uint32(a5){B=B+16
ae=al
goto ah
}
goto y
f:p=C
goto j
ai:bd=int64(*_u32(a,uint32(i)+20))
if uint64(h)<uint64(bd){goto am
}
an:p=0
goto j
am:aZ= *_i32(a,uint32(i)+16)
ag=aZ+base.I32_wrap_i64(h)<<4
a0=int32(*_u8(a,uint32(ag)+8))
if a0!=0{C=ag
goto f
}
goto an
ao:C=af
goto f
i:ak= *_i32(a,uint32(o)+12)
if ak!= -1{aj=ak
goto aj
}
goto ao
ak:if s!=0{goto c
}
a3=m.T0[t].(func(*base.Module,int32,int32)int32)(m,f,p)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if a3==0{goto c
}
goto al
z:am= *_i32(a,uint32(f))
a7= *_i32(a,uint32(am))
*_i32(a,uint32(am))=a7+1
goto A
}
func Fn8785(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Z,b,aa,w,f,g,x,ab,y,e,c,ac,h,n,i,ad int32
var ae,z,af,o,ag,A,p,B,j,k,C,ah,ai,D,q,E int32
var r,s,F,aj,G,ak,al,H,am,I,an,J,t,K,ao,L int32
var d,N,O,ap,P,Q,aq,ar,as,R,at,au,av,aw,ax,S int32
var ay,az,u,T,U,V,aA,W,aB,aC,aD,aE,X,aF,aG,aH int32
var aI,aJ,aK,aL,aM,l int32
var Y,aN,aO,v,aP int64
_,_,_,_,_,_=af,aw,ay,aB,aD,aN
Z=m.G0
b=Z-192
m.G0=b
if l1==1{goto i
}
ao= *(*int32)(unsafe.Add(a,_consts[27]))
L=0
d=ao
j:N=47
O=Fn37989(m,l0,N)
a=m.M
ap=int32(*_u8(a,uint32(O)))
if ap==N{goto k
}
P=0
l:if P!=0{goto m
}
R= -1
if d==0{l=R
goto b
}
at=int32(*_u8(a,uint32(d)))
if at==0{l=R
goto b
}
au=Fn37997(m,d)
a=m.M
av=int32(*_u8(a,uint32(au+d-1)))
if av==47{goto n
}
*_i32(a,uint32(b)+184)=l0
*_i32(a,uint32(b)+180)=47
*_i32(a,uint32(b)+176)=d
S=0
ay=Fn13850(m,b+188,S,8607028,b+176)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
u=S
e:T=2
if l1==T{goto o
}
U=32
p:V=Fn11471(m,9075999)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
W= *_i32(a,uint32(b)+188)
if u!=0{goto q
}
*_i32(a,uint32(b)+152)=l0
*_i32(a,uint32(b)+148)=47
*_i32(a,uint32(b)+144)=d
aD=Fn13850(m,b+188,0,8698059,b+144)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
f:X=Fn11471(m,9075999)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(b+16))=X
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+4)=W
*_i32(a,uint32(b)+8)=V
aG= *_i32(a,uint32(b)+188)
*_i32(a,uint32(b)+12)=aG
Fn10898(m,0,U,9549249,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn11415(m,W)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn11415(m,V)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(b)+188)
Fn11415(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn11415(m,X)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
r:l= -1
b:m.G0=b+192
return l
i:aa=Fn37997(m,l0)
a=m.M
w=Fn37984(m,l0,47,aa+1)
a=m.M
if w!=0{goto s
}
f=l0
t:g=Fn37997(m,f)
a=m.M
if 4<=uint32(g){goto u
}
e=g
v:c=Fn11462(m,(e+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
if e!=0{goto w
}
x:n=0
*_u8(a,uint32(e+h))=uint8(n)
if e!=0{goto y
}
z:af=28088176
Y= *_i64(a,uint32(c)+8)
if Y==0{goto A
}
v=Y
B:o= *(*int32)(unsafe.Add(a,_consts[28]))
ag= *(*int32)(unsafe.Add(a,_consts[29]))
A= *_i32(a,uint32(o+(ag|base.I32_wrap_i64(v))<<2))
if A== -1{goto C
}
p=A+o
B= *_i32(a,uint32(p)+24)
if B==c{r=p
goto g
}
j=p
k=B
D:aP= *_i64(a,uint32(j)+16)
if aP!=v{goto c
}
if k==0{goto c
}
C= *_i32(a,uint32(k)+16)
ah= *_i32(a,uint32(c)+16)
if C!=ah{goto c
}
ai=Fn37983(m,k+20,c+20,C)
a=m.M
if ai==0{r=j
goto g
}
c:D= *_i32(a,uint32(j)+12)
if D== -1{goto E
}
q=D+o
E= *_i32(a,uint32(q)+24)
if E!=c{j=q
k=E
goto D
}
r=q
g:s=r
h:F= *_i32(a,uint32(c)+4)
if F&64!=0{goto d
}
aj= *_i32(a,uint32(c))
G=aj-1
*_i32(a,uint32(c))=G
if G!=0{goto d
}
if F&128!=0{goto F
}
Fn11415(m,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d:if s!=0{l=n
goto b
}
al= *(*int32)(unsafe.Add(a,_consts[30]))
H=Fn13251(m,al,8651755,13)
a=m.M
if H!=0{goto G
}
t=0
H:if t!=0{goto I
}
K=0
J:L=n
d=K
goto j
s:f=w+1
goto t
u:x=g-3
ab=Fn37990(m,x+f,8698065)
a=m.M
if ab!=0{goto K
}
y=x
L:e=y
goto v
K:y=g
goto L
a:return 0
w:base.MemoryCopy(m,h,f,e)
goto x
y:i=h
M:ad=int32(*_u8(a,uint32(i)))
ae=int32(*_u8(a,uint32(ad)+uint32(_consts[19])))
*_u8(a,uint32(i))=uint8(ae)
z=i+1
if uint32(z)<uint32(h+e){i=z
goto M
}
goto z
A:aN=Fn13772(m,c)
a=m.M
aO= *_i64(a,uint32(c)+8)
v=aO
goto B
C:s=0
goto h
E:s=0
goto h
F:Fn38023(m,c)
a=m.M
goto d
G:am= *_i32(a,uint32(H))
I= *_i32(a,uint32(am+20))
an= *(*int32)(unsafe.Add(a,_consts[26]))
if I!=0{goto N
}
J=an
O:t=J
goto H
N:J=I
goto O
I:K=t+20
goto J
k:P=O
goto l
m:if l1==2{goto P
}
ar=Fn11471(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+188)=ar
u=L
goto e
P:Q=0
Fn10898(m,Q,2,8934761,Q)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto r
n: *_i32(a,uint32(b)+164)=l0
*_i32(a,uint32(b)+160)=d
aw=Fn13850(m,b+188,0,8606821,b+160)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
u=1
goto e
o:U=T
goto p
q: *_i32(a,uint32(b)+132)=l0
*_i32(a,uint32(b)+128)=d
aB=Fn13850(m,b+188,0,8698051,b+128)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto f
goto f
}
func Fn9255(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,R,i,w,x,S,o,T,U,y,z,V,b,p,W,A int32
var B,X,C,D,E,F,G,H,Y,I,q,r,J,e,K,Z int32
var j,aa,L,ab,ac,k,ad,ae,s,af,f,l,t,u,N,O int32
var ag,d,c,n,ah,ai,aj,g,ak,P,al,h,am,Q int32
v=0
R=m.G0
i=R-256
m.G0=i
w= *_i32(a,uint32(l0)+28)
if uint32(w-3)<=4294967293{goto g
}
o=l0+48
T=int32(*_u8(a,uint32(l0)+56))
if T==6{goto h
}
y=1
z=Fn11520(m,o,y)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if z==0{C=o
D=y
goto i
}
b=z
j:if w==1{goto d
}
p=l0- -64
W=int32(*_u8(a,uint32(l0)+72))
if W==6{goto k
}
A=2
B=Fn11520(m,p,A)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if B!=0{q=B
goto e
}
C=p
D=A
i:E=9
F=C
G=D
H=4
l:Fn11503(m,E,G,0,H,F)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
m:m.G0=i+256
return
a:n=c-20
if n==d{goto n
}
if c==20{goto o
}
g=Fn11462(m,c&-8+8)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
*_i32(a,uint32(g)+16)=n
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
if n!=0{goto p
}
q:al=0
*_u8(a,uint32(g+c))=uint8(al)
h=g
c: *_i32(a,uint32(l1))=h
am= *_i32(a,uint32(h)+4)
if am&64!=0{goto r
}
Q=262
s: *_i32(a,uint32(l1)+8)=Q
goto m
t:d=f
c=l+20
goto a
u:ag= *_i32(a,uint32(b)+16)
d=ag
c=s+20
goto a
d:f= *_i32(a,uint32(b)+16)
if f==0{goto v
}
l=f
t=f+20
w:u=int32(*_u8(a,uint32(l+(b+19))))
if 32<uint32(u){d=f
c=t
goto a
}
if u&59==9{goto f
}
switch u{case 0,10,11,12,32:goto f
default:goto t
}
e:r=20
J=q+r
e= *_i32(a,uint32(b)+16)
K= *_i32(a,uint32(q)+16)
if K==1{goto x
}
Fn9251(m,J,K,i)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if e==0{goto y
}
k=e
z:ad=int32(*_u8(a,uint32(k+(b+19))))
ae=int32(*_u8(a,uint32(i+ad)))
if ae!=0{goto A
}
af= *_i32(a,uint32(b)+16)
d=af
c=k+20
goto a
k:I= *_i32(a,uint32(p))
if I==0{goto d
}
q=I
goto e
g:x=1
Fn11502(m,x,2)
a=m.M
S=m.ExcPending
if S==0{E=x
F=v
G=v
H=0
goto l
}
b:return
h:U= *_i32(a,uint32(o))
b=U
goto j
x:if e==0{d=e
c=r
goto a
}
Z=int32(*_u8(a,uint32(J)))
j=e
B:aa=int32(*_u8(a,uint32(j+(b+19))))
if Z!=aa{d=e
c=j+20
goto a
}
L=j-1
if L!=0{j=L
goto B
}
d=e
c=r
goto a
y:ac= *_i32(a,uint32(b)+16)
d=ac
c=e+20
goto a
A:s=k-1
if s!=0{k=s
goto z
}
goto u
v:d=0
c=20
goto a
C:d=f
c=20
goto a
f:N=1
O=l-N
if O!=0{l=O
t=t-N
goto w
}
goto C
n:ah=int32(*_u8(a,uint32(b)+4))
if ah&64==0{ai= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ai+1
h=b
goto c
}
h=b
goto c
o:aj= *(*int32)(unsafe.Add(a,_consts[26]))
h=aj
goto c
p:P=20
base.MemoryCopy(m,g+P,b+P,n)
goto q
r:Q=6
goto s
}
func Fn9283(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aB,b,u,aC,B,aD,aE,aF,X,aG,Y,Z,aH,aI,v,o int32
var w,aJ,C,aK,aL,aM,aa,aN,ab,aO,aP,x,j,ac,p,h int32
var e,c,aQ,aR,D,ad,ae,af,aS,ag,aT,E,q,aU,F,G int32
var H,ah,ai,aj,I,ak,J,al,K,aV,d,am,f,L,g,an int32
var ao,ap,k,N,y,aW,l,aq,aX,aY,ar,aZ,as,O,P,Q int32
var R,at,a0,S,au,T,i,r,a1,a2,av,aw,a3,a4,ax,n int32
var U,a5,z,V,s,t,a6,ay,a7,A,az,aA,a8,W,a9 int32
aB=m.G0
b=aB-32
m.G0=b
u= *_i32(a,uint32(l1))
aC=int32(*_u8(a,uint32(l1)+8))
if aC==6{v=l1
o=u
goto d
}
*_i32(a,uint32(b)+16)=u
B= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=B
aD= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+20)=aD
if B&65280!=0{goto j
}
X=B
k:if X&255==6{goto l
}
Y=b+16
Z=Fn11532(m,Y,1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if Z!=0{v=Y
o=Z
goto d
}
Fn11508(m,1,4,b+16)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
az=b+16
aA=l2
m:Fn13803(m,az)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
W=aA
n:if W==b{goto o
}
f:m.G0=b+32
return
d:w= *_i32(a,uint32(l2))
aJ=int32(*_u8(a,uint32(l2)+8))
if aJ==6{x=l2
j=w
goto e
}
*_i32(a,uint32(b))=w
C= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=C
aK= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+4)=aK
if C&65280!=0{goto p
}
aa=C
q:if aa&255==6{goto r
}
ab=Fn11532(m,b,2)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if ab!=0{x=b
j=ab
goto e
}
Fn11508(m,2,4,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
A=b
g:if v!=b+16{W=A
goto n
}
az=v
aA=A
goto m
j:aE= *_i32(a,uint32(u))
*_i32(a,uint32(u))=aE+1
aF=int32(*_u8(a,uint32(b)+24))
X=aF
goto k
l:aG= *_i32(a,uint32(b)+16)
v=b+16
o=aG
goto d
a:return
e:ac=20
p=j+ac
h= *_i32(a,uint32(o)+16)
e=o+ac
c= *_i32(a,uint32(j)+16)
switch c{case 0:z=e
V=h
goto h
case 1:goto s
default:}
if uint32(h)<uint32(c){goto b
}
D=h+e
if base.B2i32(1023<uint32(h))&base.B2i32(9<=uint32(c))==0{goto t
}
K=0
aV=m.G0
d=aV-1024
m.G0=d
am=c-1
if uint32(D-e)<=uint32(am){goto u
}
f=c+1
L= -1024
v:g=d+L
*_i32(a,uint32(g+1052))=f
*_i32(a,uint32(g+1048))=f
*_i32(a,uint32(g+1044))=f
*_i32(a,uint32(g+1040))=f
*_i32(a,uint32(g+1036))=f
*_i32(a,uint32(g+1032))=f
*_i32(a,uint32(g+1028))=f
*_i32(a,uint32(g+1024))=f
an=L+32
if an!=0{L=an
goto v
}
ao=3
ap=c&ao
if uint32(ao)<=uint32(am){goto w
}
P=K
x:Q=c-P
R=p+P
at=ap
y:a0=int32(*_u8(a,uint32(R)))
*_i32(a,uint32(d+a0<<2))=Q
S=1
au=at-S
if au!=0{Q=Q-S
R=R+S
at=au
goto y
}
z:T=D-c
if uint32(T)<uint32(e){goto A
}
i=e
B:r=0
C:a1=int32(*_u8(a,uint32(p+r)))
a2=int32(*_u8(a,uint32(i+r)))
if a1!=a2{goto D
}
av=r+1
if c!=av{r=av
goto C
}
n=i
c:m.G0=d+1024
U=n
E:if U==0{goto b
}
a5= *_i32(a,uint32(o)+16)
z=U
V=a5
h:s=e-z+V
t=Fn11462(m,(s+28)&-8)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(t)+16)=s
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=94489280513
ay=t+20
if s!=0{goto F
}
G: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=t
a7=0
*_u8(a,uint32(s+ay))=uint8(a7)
A=x
goto g
p:aL= *_i32(a,uint32(w))
*_i32(a,uint32(w))=aL+1
aM=int32(*_u8(a,uint32(b)+8))
aa=aM
goto q
r:aN= *_i32(a,uint32(b))
x=b
j=aN
goto e
b: *_i32(a,uint32(l0)+8)=2
A=x
goto g
s:aQ=int32(*_i8(a,uint32(p)))
aR=Fn37982(m,e,aQ,h)
a=m.M
U=aR
goto E
t:if h-c<0{goto b
}
ad=c-2
ae=D-c
af=1
aS=int32(*_i8(a,uint32(j)+20))
ag=c-af
aT=int32(*_u8(a,uint32(p+ag)))
E=e
H:q=Fn37982(m,E,aS,ae+af-E)
a=m.M
if q==0{goto b
}
aU=int32(*_u8(a,uint32(q+ag)))
if aU==aT{goto I
}
J:al=q+1
if uint32(al)<=uint32(ae){E=al
goto H
}
goto b
I:F=0
if ad==F{J=F
goto i
}
G=j+21
H=q+1
ah=ad
K:ai=int32(*_u8(a,uint32(G)))
aj=int32(*_u8(a,uint32(H)))
if ai==aj{goto L
}
J=ai-aj
i:if J==0{z=q
V=h
goto h
}
goto J
L:I=1
ak=ah-I
if ak!=0{G=G+I
H=H+I
ah=ak
goto K
}
J=F
goto i
u:n=K
goto c
w:k=c
N=K
M:y=p+N
aW=int32(*_u8(a,uint32(y)))
l=2
*_i32(a,uint32(d+aW<<(uint(l)%32)))=k
aq=1
aX=int32(*_u8(a,uint32(y+aq)))
*_i32(a,uint32(d+aX<<(uint(l)%32)))=k-aq
aY=int32(*_u8(a,uint32(y+l)))
*_i32(a,uint32(d+aY<<(uint(l)%32)))=k-l
ar=3
aZ=int32(*_u8(a,uint32(y+ar)))
*_i32(a,uint32(d+aZ<<(uint(l)%32)))=k-ar
as=4
O=N+as
if c&-4!=O{k=k-as
N=O
goto M
}
if ap==0{goto z
}
P=O
goto x
A:n=0
goto c
N:n=aw
goto c
D:if c==r{goto O
}
aw=0
if i==T{n=aw
goto c
}
a3=int32(*_u8(a,uint32(i+c)))
a4= *_i32(a,uint32(d+a3<<2))
ax=i+a4
if uint32(ax)<=uint32(T){i=ax
goto B
}
goto N
O:n=i
goto c
F:base.MemoryCopy(m,ay,z,s)
goto G
o:Fn13803(m,W)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto f
goto f
}
func Fn9507(m*base.Module,l0 int32,l1 int32){a:=m.M
var P,c,Q,R,S,T,U,V,l,W,A,X,Y,Z,aa,ab int32
var ac,ad,f,B,ae,af,C,ag,s,ah,n,ai,b,D,t,u int32
var v,g,E,o,F,p,w,aj,h,ak,i,al,am,G,an,H int32
var I,ao int32
var j,J,e,ap,aq,ar,K,x,k,q,y,as,at,z,d,r int64
var au,L,av,N,aw,ax,O,ay,az int64
P=m.G0
c=P-48
m.G0=c
*_i64(a,uint32(c)+24)=0
Q= *_i32(a,uint32(l0)+28)
R= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(c)+4)=R
*_i32(a,uint32(c))=c+44
*_i32(a,uint32(c)+8)=c+32
*_i32(a,uint32(c)+12)=c+40
S=Fn11538(m,Q,8391713,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto c
}
U= *_i32(a,uint32(c)+44)
V= *_i32(a,uint32(U))
l=V-8
W= *_i32(a,uint32(l))
if W==0{goto g
}
Y=Fn9457(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(c)+20)=Y
aa= *_i32(a,uint32(c)+40)
Fn9452(m,c+24,aa,c+20)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(c)+20)
Fn9459(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f= *_i32(a,uint32(c)+24)
B= *_i32(a,uint32(l))
if B==0{goto h
}
if f==0{goto c
}
Fn14141(m,B)
a=m.M
n= *_i32(a,uint32(c)+24)
ai= *_i32(a,uint32(n)+16)
j=base.I64_extend_i32_u((ai+31)&-8)+8
b= *_i32(a,uint32(l))
J= *_i64(a,uint32(c)+32)
Fn14139(m,b,0,40)
a=m.M
e= -1
ap= *_i64(a,uint32(b)+8)
if uint64(ap)<40{d=e
goto b
}
aq= *_i64(a,uint32(b)+16)
ar=Fn14138(m,b)
a=m.M
if uint64(ar)<uint64(aq){d=e
goto b
}
K= *_i64(a,uint32(b)+16)
x= *_i64(a,uint32(b)+8)
if uint64(K)<=uint64(x){d=e
goto b
}
if uint64(K-x)<32{d=e
goto b
}
k=x
i:D=base.I32_wrap_i64(k)
Fn14139(m,b,D,24)
a=m.M
t=b+D
q= *_i64(a,uint32(t)+16)
if uint64(q)<32{d=e
goto b
}
y= *_i64(a,uint32(b)+16)
if uint64(y-k)<uint64(q){d=e
goto b
}
as= *_i64(a,uint32(t)+8)
if uint64(q-24)<uint64(as){d=e
goto b
}
at= *_i64(a,uint32(t))
if J!=at{goto j
}
d=k
b:if 0<d{goto k
}
l:o=0
av= *_i64(a,uint32(b)+24)
if uint64(av)<uint64(j){h=o
goto d
}
N= *_i64(a,uint32(b)+16)
if uint64(N)<40{h=o
goto d
}
aw= *_i64(a,uint32(b-8))
if uint64(aw)<uint64(N){h=o
goto d
}
ax= *_i64(a,uint32(b-8))
O= *_i64(a,uint32(b)+16)
if uint64(ax-O)<uint64(j){h=o
goto d
}
F=base.I32_wrap_i64(O)
p=b+F
*_i64(a,uint32(p))=J
*_i64(a,uint32(p)+16)=j
w= *_i32(a,uint32(n)+16)
*_i64(a,uint32(p)+8)=base.I64_extend_i32_u(w)
if w!=0{goto m
}
n:aj= *_i32(a,uint32(n)+16)
Fn14140(m,b,F,aj+24)
a=m.M
ay= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=ay+j
az= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+24)=az-j
Fn14140(m,b,0,40)
a=m.M
h=1
d:ak= *_i32(a,uint32(l))
Fn14142(m,ak)
a=m.M
i= *_i32(a,uint32(c)+24)
if i!=0{goto o
}
p:H=0
*_i32(a,uint32(c)+28)=H
if h==H{goto q
}
*_i32(a,uint32(l1)+8)=3
c:m.G0=c+48
return
a:return
g:A=0
Fn13876(m,A,9023170,A)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto c
h:if f!=0{goto r
}
s:s=0
*_i32(a,uint32(c)+28)=s
Fn13876(m,s,8721162,s)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto c
r:ae=int32(*_u8(a,uint32(f)+4))
if ae&64!=0{goto e
}
af= *_i32(a,uint32(f))
C=af-1
*_i32(a,uint32(f))=C
if C!=0{goto e
}
Fn11415(m,f)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e: *_i32(a,uint32(c)+24)=0
goto s
j:z=k+q
if uint64(y)<=uint64(z){d=e
goto b
}
if uint64(y-z)<32{d=e
goto b
}
k=z
goto i
k:u=base.I32_wrap_i64(d)
v=b+u
r= *_i64(a,uint32(v)+16)
au= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+24)=r+au
L= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=L-r
g=base.I32_wrap_i64(L-(r+d))
if g!=0{goto t
}
u:Fn14140(m,b,0,40)
a=m.M
goto l
t:E=base.I32_wrap_i64(r)
Fn14139(m,b,E+u,g)
a=m.M
if g!=0{goto v
}
w:Fn14140(m,b,u,g)
a=m.M
goto u
v:base.MemoryCopy(m,v,v+E,g)
goto w
m:base.MemoryCopy(m,p+24,n+20,w)
goto n
o:al=int32(*_u8(a,uint32(i)+4))
if al&64!=0{goto f
}
am= *_i32(a,uint32(i))
G=am-1
*_i32(a,uint32(i))=G
if G!=0{goto f
}
Fn11415(m,i)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
f: *_i32(a,uint32(c)+24)=0
goto p
q:I=0
Fn10898(m,I,2,8505209,I)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
}
func Fn9551(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,ab,f,q,ac,r,x,y,z,ad,A,s,ae,af,t,B int32
var u,C,ag,D,E,ah,ai,d,e,F,v,G,H,I,J,aj int32
var K,L,h,N,O,P,Q,R,S,ak,i,j,k,l,al,n int32
var g,o,p,T,U,V,w,am,W,an,ao,ap,aq,c,X,ar int32
var as,Y,at,au,av,aw,ax,ay,Z,az,aA,aB,aC,aa,aD int32
var aE,aF int64
_,_=ap,az
b=0
ab=m.G0
f=ab-16
m.G0=f
q= *_i32(a,uint32(l0)+28)
if 5<=uint32(q){goto h
}
if q==0{goto b
}
r=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x!=6{goto i
}
A= *_i32(a,uint32(r))
if A==0{t=b
goto e
}
s=A
j:ae= *_i32(a,uint32(s)+16)
af=Fn37997(m,s+20)
a=m.M
if ae==af{t=s
goto e
}
i=r
j=17
k=1
l=9
d:Fn11503(m,l,k,0,j,i)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
b:m.G0=f+16
return
c:if t==0{goto b
}
T= *_i32(a,uint32(l0)+16)
U=t+20
V=0
w=Fn11241(m,U,9137603,g,V,V)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if w!=0{goto k
}
l: *_i32(a,uint32(f))=U
if g!=0{goto m
}
X=9844351
n: *_i32(a,uint32(f)+4)=X
ar= *(*int32)(unsafe.Add(a,_consts[32]))
Fn13876(m,ar,8605347,f)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
o:n=h
g=base.B2i32(S!=0)
o=d
p=e
goto c
h:Fn11502(m,0,4)
a=m.M
ac=m.ExcPending
if ac==0{i=b
j=b
k=b
l=1
goto d
}
a:return
e:if q==1{goto p
}
u=l0- -64
C=int32(*_u8(a,uint32(l0)+72))
if C!=6{goto q
}
ai= *_i32(a,uint32(u))
d=ai
e=b
f:if uint32(q)<3{goto r
}
v=l0+80
G=0
H=int32(*_u8(a,uint32(l0)+88))
if H!=6{goto s
}
K= *_i32(a,uint32(v))
if K==0{h=G
goto g
}
L=K
t:h=L+20
g:N=0
if q!=4{n=h
g=N
o=d
p=e
goto c
}
O=int32(*_u8(a,uint32(l0)+104))
if O==3{goto u
}
P=2
if O==P{n=h
g=N
o=d
p=e
goto c
}
Q=4
R=l0+96
S=Fn11523(m,R,Q)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if S!=2{goto o
}
i=R
j=P
k=Q
l=9
goto d
i:y=1
if x==y{t=b
goto e
}
z=Fn11520(m,r,1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if z!=0{s=z
goto j
}
i=r
j=17
k=y
l=9
goto d
p:B=0
n=B
g=B
o=b
p=b
goto c
q:switch C-1{case 0:d=b
e=b
goto f
default:case 6:goto v
}
D=2
E=Fn11520(m,u,D)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if E!=0{d=E
e=b
goto f
}
i=u
j=27
k=D
l=9
goto d
v:ag= *_i32(a,uint32(u))
d=b
e=ag
goto f
r:F=0
n=F
g=F
o=d
p=e
goto c
s:if H==1{h=G
goto g
}
I=3
J=Fn11520(m,v,I)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if J!=0{L=J
goto t
}
i=v
j=5
k=I
l=9
goto d
u:n=h
g=1
o=d
p=e
goto c
w:Y=f+8
if Y!=0{goto x
}
y: *(*int32)(unsafe.Add(a,_consts[33]))=0
*(*int32)(unsafe.Add(a,_consts[34]))=1
at= *_i32(a,uint32(T-4))
au= *_i32(a,uint32(at))
av=Fn9527(m,au,o,p)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
aF= *_i64(a,uint32(f+8))
*(*int64)(unsafe.Add(a,_consts[33]))=base.I64_rotl(aF,int64(32))
if av!=0{goto z
}
az=Fn9528(m,T-16,c,n)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=int32(*_u8(a,uint32(c)+4))
if aB&64!=0{goto b
}
aC= *_i32(a,uint32(c))
aa=aC-1
*_i32(a,uint32(c))=aa
if aa!=0{goto b
}
A:Fn11415(m,c)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
k:W=Fn11229(m,w,-1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *(*int32)(unsafe.Add(a,_consts[26]))
ap=Fn11207(m,w,3)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if W!=0{goto B
}
c=ao
C:if c!=0{goto w
}
goto l
B:c=W
goto C
m:X=9527026
goto n
x:aE= *(*int64)(unsafe.Add(a,_consts[33]))
*_i64(a,uint32(Y))=base.I64_rotl(aE,int64(32))
goto y
z:ax=int32(*_u8(a,uint32(c)+4))
if ax&64!=0{goto b
}
ay= *_i32(a,uint32(c))
Z=ay-1
*_i32(a,uint32(c))=Z
if Z==0{goto A
}
goto b
goto b
}
func Fn9840(m*base.Module,l0 int32,l1 int32){a:=m.M
var aB,c,b,aC,aD,f,aE,aF,K,n,h,u,L,v,aG,N int32
var O,P,aH,aI,aJ,aK,aL,aM,w,o,Q,aN,R,x,i,S int32
var aO,aP,aQ,T,aR,aS,aT,U,aU,aV,aW,aX,aY,V,aZ,W int32
var a0,a1,X,j,Y,a2,a3,a4,a5,Z,p,k,y,aa,z,a6 int32
var ab,ac,ad,a7,a8,a9,ba,bb,bc,A,q,ae,bd,af,B,l int32
var ag,be,bf,bg,ah,bh,bi,bj,ai,bk,bl,d,bm,aj,ak,C int32
var bn,D,bo,bp,al,am,an,ao,ap,E,e,bq,br,bs,bt,bu int32
var aq,F,ar,G,H,bv,as,bw,g,bx,by,at,au,r,I,bz int32
var av,s,bA,bB,bC,bD,bE,aw,bF,bG,J,t,bH,bI,bJ,ax int32
var bK,ay,bL,az,bM int32
var aA,bN int64
_,_=a4,bH
aB=m.G0
c=aB-32
m.G0=c
*_i32(a,uint32(c)+16)=l1
b=Fn13852(m,0,8390370,c+16)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l0)+20)
if aD!=3{goto d
}
*_i32(a,uint32(c))=l0
f=Fn13852(m,0,8390370,c)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *(*int32)(unsafe.Add(a,_consts[35]))
K=0
*_i32(a,uint32(c)+28)=K
n= *(*int32)(unsafe.Add(a,_consts[36]))
h=f+20
u= *_i32(a,uint32(f)+16)
if h!=0{goto l
}
aK= *_i32(a,uint32(n))
aL= *_i32(a,uint32(n)+12)
aM=base.I32_rem_u_s(int32(-1237862857),aL)
w=0
o=K
Q=aK+aM<<2
m:aN= *_i32(a,uint32(Q))
R= *_i32(a,uint32(aN))
if R==0{goto i
}
x=R
n:i= *_i32(a,uint32(x))
S= *_i32(a,uint32(i)+12)
if h==0{goto o
}
if S==1{goto b
}
aP= *_i32(a,uint32(i)+8)
if w!=aP{goto b
}
aQ=int32(*_u8(a,uint32(o)))
T= *_i32(a,uint32(i)+4)
aR=int32(*_u8(a,uint32(T)))
if aQ!=aR{goto b
}
aS=Fn37983(m,o,T,w)
a=m.M
if aS!=0{goto b
}
p:aT= *_i32(a,uint32(i))
*_i32(a,uint32(c+28))=aT
i:aU= *_i32(a,uint32(c)+28)
aV= *_i32(a,uint32(aU))
if aV==aF{goto q
}
r:aW= *(*int32)(unsafe.Add(a,_consts[36]))
aX= *_i32(a,uint32(f)+16)
Fn9888(m,aW,h,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
V= *_i32(a,uint32(f)+4)
if V&64!=0{goto d
}
aZ= *_i32(a,uint32(f))
W=aZ-1
*_i32(a,uint32(f))=W
if W!=0{goto d
}
if V&128!=0{goto s
}
Fn11415(m,f)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
d:a1= *_i32(a,uint32(l1)+20)
if a1==0{goto t
}
Z=0
*_i32(a,uint32(c)+28)=Z
p= *(*int32)(unsafe.Add(a,_consts[36]))
k=b+20
y= *_i32(a,uint32(b)+16)
if k!=0{goto u
}
ba= *_i32(a,uint32(p))
bb= *_i32(a,uint32(p)+12)
bc=base.I32_rem_u_s(int32(-1237862857),bb)
A=0
q=Z
ae=ba+bc<<2
v:bd= *_i32(a,uint32(ae))
af= *_i32(a,uint32(bd))
if af==0{goto j
}
B=af
w:l= *_i32(a,uint32(B))
ag= *_i32(a,uint32(l)+12)
if k==0{goto x
}
if ag==1{goto c
}
bf= *_i32(a,uint32(l)+8)
if A!=bf{goto c
}
bg=int32(*_u8(a,uint32(q)))
ah= *_i32(a,uint32(l)+4)
bh=int32(*_u8(a,uint32(ah)))
if bg!=bh{goto c
}
bi=Fn37983(m,q,ah,A)
a=m.M
if bi!=0{goto c
}
y:bj= *_i32(a,uint32(l))
*_i32(a,uint32(c+28))=bj
j:bk= *_i32(a,uint32(c)+28)
bl= *_i32(a,uint32(bk))
d=bl
z: *(*int32)(unsafe.Add(a,_consts[37]))=d
bm= *_i32(a,uint32(l1)+20)
if bm==0{goto A
}
B:ay= *_i32(a,uint32(b)+4)
if ay&64!=0{goto f
}
bL= *_i32(a,uint32(b))
az=bL-1
*_i32(a,uint32(b))=az
if az!=0{goto f
}
if ay&128!=0{goto C
}
Fn11415(m,b)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
f:m.G0=c+32
return
a:return
l:if u==0{goto D
}
L=5381
v=h
E:aG=int32(*_i8(a,uint32(v)))
N=aG^L*33
O=v+1
if uint32(O)<uint32(h+u){L=N
v=O
goto E
}
P=N
F:aH= *_i32(a,uint32(n))
aI= *_i32(a,uint32(n)+12)
aJ=base.I32_rem_u_s(P,aI)
w=u
o=h
Q=aH+aJ<<2
goto m
D:P=5381
goto F
b:U= *_i32(a,uint32(x)+8)
if U!=0{x=U
goto n
}
goto i
o:if S==0{goto b
}
aO= *_i32(a,uint32(i)+4)
if aO==o{goto p
}
goto b
q: *(*int32)(unsafe.Add(a,_consts[35]))=0
goto r
s:Fn38023(m,f)
a=m.M
goto d
t:X=20
j=Fn38022(m,X)
a=m.M
*_i32(a,uint32(j)+16)=7664
*_i64(a,uint32(j))=0
*_i64(a,uint32(j)+8)=160
Y=Fn38022(m,4)
a=m.M
*_i32(a,uint32(Y))=j
a2= *(*int32)(unsafe.Add(a,_consts[36]))
a3= *_i32(a,uint32(b)+16)
a4=Fn9887(m,a2,b+X,a3,Y)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
d=j
goto z
u:if y==0{goto G
}
aa=5381
z=k
H:a6=int32(*_i8(a,uint32(z)))
ab=a6^aa*33
ac=z+1
if uint32(ac)<uint32(k+y){aa=ab
z=ac
goto H
}
ad=ab
I:a7= *_i32(a,uint32(p))
a8= *_i32(a,uint32(p)+12)
a9=base.I32_rem_u_s(ad,a8)
A=y
q=k
ae=a7+a9<<2
goto v
G:ad=5381
goto I
c:ai= *_i32(a,uint32(B)+8)
if ai!=0{B=ai
goto w
}
goto j
x:if ag==0{goto c
}
be= *_i32(a,uint32(l)+4)
if be==q{goto y
}
goto c
A:aj= *_i32(a,uint32(d)+4)
ak=aj+1
C= *_i32(a,uint32(d))
if uint32(ak)<=uint32(C){goto J
}
if C!=0{goto K
}
D=32
L: *_i32(a,uint32(d))=D
bo= *_i32(a,uint32(d)+12)
bp= *_i32(a,uint32(d)+8)
al=Fn38025(m,bo,bp*D)
a=m.M
*_i32(a,uint32(d)+12)=al
am= *_i32(a,uint32(d)+4)
an=am
ao=am+1
ap=al
M: *_i32(a,uint32(d)+4)=ao
E= *_i32(a,uint32(d)+8)
e=ap+E*an
if E!=0{goto N
}
O: *_i32(a,uint32(e)+16)=22
*_i64(a,uint32(e))=0
bq= *(*int32)(unsafe.Add(a,_consts[37]))
br=int32(*_u16(a,uint32(bq)+4))
bs=br<<1
*_u16(a,uint32(e)+28)=uint16(bs)
bt=int32(*_u8(a,uint32(b)+4))
if bt&64==0{goto P
}
Q: *_i32(a,uint32(e)+8)=b
aq= *(*int32)(unsafe.Add(a,_consts[38]))
if aq!=0{g=aq
goto g
}
F=0
ar= *(*int32)(unsafe.Add(a,_consts[39]))
if ar==F{g=F
goto g
}
G=ar
R:H= *_i32(a,uint32(G)+12)
if H!=0{goto S
}
T:as= *_i32(a,uint32(G)+32)
if as!=0{G=as
goto R
}
g=F
g:bx=int32(*_u8(a,uint32(g)+4))
if bx&64==0{goto U
}
V: *_i32(a,uint32(e)+72)=g
at=0
aA= *(*int64)(unsafe.Add(a,_consts[40]))
if aA== -1{goto W
}
t=base.I32_wrap_i64(aA)
h: *_i32(a,uint32(e)+68)=t
bH=28081820
bI= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(e)+80)=bI
bJ= *(*int32)(unsafe.Add(a,_consts[42]))
ax= *_i32(a,uint32(bJ+8))
*(*int32)(unsafe.Add(a,_consts[41]))=ax
*_i32(a,uint32(e)+76)=ax
bN=Fn9959(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
*_i64(a,uint32(e)+88)=bN
goto B
J:bn= *_i32(a,uint32(d)+12)
an=aj
ao=ak
ap=bn
goto M
K:D=int32(uint32(C*3)>>1)
goto L
N:base.MemoryFill(m,e,int32(0),E)
goto O
P:bu= *_i32(a,uint32(b))
*_i32(a,uint32(b))=bu+1
goto Q
X:bw= *_i32(a,uint32(H)+104)
g=bw
goto g
S:bv=int32(*_u8(a,uint32(H)))
if bv!=1{goto X
}
goto T
U:by= *_i32(a,uint32(g))
*_i32(a,uint32(g))=by+1
goto V
W:au= *(*int32)(unsafe.Add(a,_consts[39]))
if au==0{J=at
goto k
}
r=au
Y:I= *_i32(a,uint32(r)+12)
if I!=0{goto Z
}
aa:av= *_i32(a,uint32(r)+32)
if av!=0{r=av
goto Y
}
J=at
k:t=J
goto h
ab:s= *_i32(a,uint32(r))
if s==0{goto ac
}
bC= *(*int32)(unsafe.Add(a,_consts[24]))
if bC==0{goto e
}
bD=int32(*_u8(a,uint32(s)+24))
if bD!=149{goto e
}
bE= *_i32(a,uint32(s)+20)
if bE!=0{goto e
}
aw= *(*int32)(unsafe.Add(a,_consts[43]))
if aw==0{goto e
}
bF= *_i32(a,uint32(aw)+20)
t=bF
goto h
Z:bz=int32(*_u8(a,uint32(I)))
if bz!=1{goto ab
}
goto aa
ac:bA= *_i32(a,uint32(I)+68)
bB= *_i32(a,uint32(bA)+20)
t=bB
goto h
e:bG= *_i32(a,uint32(s)+20)
J=bG
goto k
C:Fn38023(m,b)
a=m.M
goto f
}
func Fn10162(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,U,V,W,X,t,u,Y,v,w,x,y,z,A,B,C int32
var Z,e,i,aa,D,j,f,ab,E,ac,p,q,F,G,H,k int32
var I,l,J,ad,c,ae,af,ag,ah,ai,aj,ak,al,d,n,am int32
var K,an,ao,ap,aq,L,ar,as,at,N,au,r,O,av,g,h int32
var aw,ax,s,P,Q,o,R,ay,az,S,T,aA,aB int32
var aC int64
b=0
U=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if U&1==b{goto g
}
t= *_i32(a,uint32(l0)+28)
if 2<=uint32(t){goto h
}
if t==0{g=b
h=b
goto d
}
w=l0+48
x=7
y=int32(*_u8(a,uint32(l0)+56))
if y==x{goto i
}
if y==1{g=b
h=b
goto d
}
z=9
A=w
B=x
C=1
j:Fn11503(m,z,C,0,B,A)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return
g:Fn13870(m,2,9572076,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn13254(m)
a=m.M
X=m.ExcPending
if X==0{*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=W
return
}
a:return
c:return
d:aw=Fn13254(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l1))=aw
*_i32(a,uint32(l1)+8)=775
s= *(*int32)(unsafe.Add(a,_consts[37]))
if s==0{goto c
}
P= *_i32(a,uint32(s)+4)
if P==0{goto c
}
if P==1{goto c
}
Q= *_i32(a,uint32(s)+12)
if Q==0{goto c
}
o=Q
R=0
k:ay= *_i32(a,uint32(o+208))
Fn10160(m,l1,o,ay,h,g)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
S=1
T=R+S
aA= *(*int32)(unsafe.Add(a,_consts[37]))
aB= *_i32(a,uint32(aA)+4)
if uint32(T)<uint32(aB-S){o=o+160
R=T
goto k
}
goto c
i:e= *_i32(a,uint32(w))
if e==0{g=b
h=b
goto d
}
i=Fn13251(m,e,8715221,14)
a=m.M
if i==0{goto e
}
aa=int32(*_u8(a,uint32(i)+8))
if aa!=8{goto e
}
D= *_i32(a,uint32(i))
j= *_i32(a,uint32(D)+16)
f= *(*int32)(unsafe.Add(a,_consts[45]))
if j!=f{goto l
}
c=D
m:ae= *(*int32)(unsafe.Add(a,_consts[46]))
if c==ae{d=b
goto b
}
af= *(*int32)(unsafe.Add(a,_consts[47]))
if af==c{goto n
}
ag= *(*int32)(unsafe.Add(a,_consts[48]))
if ag==c{goto o
}
ah= *(*int32)(unsafe.Add(a,_consts[49]))
if ah==c{goto p
}
ai= *(*int32)(unsafe.Add(a,_consts[50]))
if ai==c{goto q
}
aj= *(*int32)(unsafe.Add(a,_consts[51]))
if aj==c{goto r
}
ak= *(*int32)(unsafe.Add(a,_consts[52]))
if ak==c{goto s
}
al= *(*int32)(unsafe.Add(a,_consts[53]))
if c!=al{goto t
}
d=7
b:n=d<<4
am=int32(*_u8(a,uint32(n)+uint32(_consts[54])))
if am!=0{goto u
}
v:ao= *_i32(a,uint32(n)+uint32(_consts[55]))
aC= *_i64(a,uint32(n)+uint32(_consts[56]))
*_i64(a,uint32(l1))=aC
L=ao
w: *_i32(a,uint32(l1)+8)=L
ar=Fn13251(m,e,8557979,10)
a=m.M
if ar==0{goto x
}
y:Fn13870(m,2,8714628,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
return
h:u=1
Fn11502(m,0,u)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
v=0
z=u
A=v
B=b
C=v
goto j
e:N=Fn13251(m,e,8557979,10)
a=m.M
if N!=0{goto z
}
r=b
A:O=Fn13251(m,e,8579861,16)
a=m.M
if O==0{g=0
h=r
goto d
}
av=int32(*_u8(a,uint32(O)+8))
g=base.B2i32(av==3)
h=r
goto d
l:ab=int32(*_u8(a,uint32(f)+16))
if ab&1!=0{goto B
}
H=j
C:k= *_i32(a,uint32(H)+8)
I=base.B2i32(k==f)
if k==f{l=I
goto f
}
if k!=0{H=k
goto C
}
l=I
f:J=l
D:if J==0{goto e
}
ad= *_i32(a,uint32(i))
c=ad
goto m
B:E= *_i32(a,uint32(j)+312)
if E==0{goto E
}
ac= *_i32(a,uint32(j)+328)
p=ac
q=E-1
F:F= *_i32(a,uint32(p))
G=base.B2i32(F==f)
if F==f{l=G
goto f
}
if q!=0{p=p+4
q=q-1
goto F
}
l=G
goto f
E:J=0
goto D
t:ap=Fn13254(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(l1))=ap
L=775
goto w
n:d=1
goto b
o:d=2
goto b
p:d=3
goto b
q:d=4
goto b
r:d=5
goto b
s:d=6
goto b
u:K= *_i32(a,uint32(n)+uint32(_consts[56]))
an= *_i32(a,uint32(K))
*_i32(a,uint32(K))=an+1
goto v
x:as=Fn13251(m,e,8579861,16)
a=m.M
if as==0{goto c
}
goto y
z:au=int32(*_u8(a,uint32(N)+8))
r=base.B2i32(au==3)
goto A
}
func Fn11368(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var O,o,p,c,q,r,P,Q,R,s,S,t,d,T,u,U int32
var V,v,w,x,y,W,e,b,f,z,g,A,h,B,X,i int32
var C,j,D,E,F,Y,Z,k,G,l,H,I,n,J,aa,ab int32
var K,L,N int32
var ac,ad,ae,af,ag,ah,ai,aj,ak int64
O= *_i32(a,uint32(l1)+40)
o=O+l3<<5
p= *_i32(a,uint32(o)+20)
if p==0{goto b
}
c=p
c:q= *_i32(a,uint32(c)+60)
r=l2+int32(uint32(q)>>3)&536870904
ac= *_i64(a,uint32(r))
*_i64(a,uint32(r))=ac|int64(1)<<(uint(base.I64_extend_i32_u(q))%64)
P= *_i32(a,uint32(c)+4)
if P<0{goto d
}
V= *_i32(a,uint32(c)+72)
v=V
e:w= *_i32(a,uint32(v))
if w!=0{c=w
goto c
}
b:x= *_i32(a,uint32(o)+12)
if 0<=x{goto f
}
g:return
d:Q= *_i32(a,uint32(l1)+8)
R= *_i32(a,uint32(c)+64)
s= *_i32(a,uint32(Q+R*56)+20)
if s==0{goto b
}
S= *_i32(a,uint32(c)+80)
t=s
d=0
h:T= *_i32(a,uint32(S+d))
if l3==T{U= *_i32(a,uint32(c)+72)
v=U+d
goto e
}
u=t-1
if u!=0{t=u
d=d+4
goto h
}
goto b
f:y= *_i32(a,uint32(l0)+68)
W= *_i32(a,uint32(l1)+36)
e=x
i:b=W+e*36
f= *_i32(a,uint32(b)+20)
if 0<=f{goto j
}
k:g= *_i32(a,uint32(b)+12)
if 0<=g{goto l
}
m:h= *_i32(a,uint32(b)+16)
if 0<=h{goto n
}
o:X=int32(*_u8(a,uint32(y+e*28)+24))
if X==137{goto p
}
F=e+1
Y= *_i32(a,uint32(l0)+64)
if uint32(Y)<=uint32(F){goto a
}
Z=int32(*_u8(a,uint32(y+F*28)+24))
if Z!=137{goto a
}
k= *_i32(a,uint32(b)+56)
if 0<=k{goto q
}
r:l= *_i32(a,uint32(b)+48)
if 0<=l{goto s
}
t:I= *_i32(a,uint32(b)+52)
if I<0{goto a
}
n=I
u:J=l2+int32(uint32(n)>>3)&536870904
ak= *_i64(a,uint32(J))
*_i64(a,uint32(J))=ak|int64(1)<<(uint(base.I64_extend_i32_u(n))%64)
a:aa= *_i32(a,uint32(b))
if l3!=aa{goto v
}
L=24
w:N= *_i32(a,uint32(L+b))
if 0<=N{e=N
goto i
}
goto g
j:z=l2+int32(uint32(f)>>3)&536870904
ad= *_i64(a,uint32(z))
*_i64(a,uint32(z))=ad|int64(1)<<(uint(base.I64_extend_i32_u(f))%64)
goto k
l:A=l2+int32(uint32(g)>>3)&536870904
ae= *_i64(a,uint32(A))
*_i64(a,uint32(A))=ae|int64(1)<<(uint(base.I64_extend_i32_u(g))%64)
goto m
n:B=l2+int32(uint32(h)>>3)&536870904
af= *_i64(a,uint32(B))
*_i64(a,uint32(B))=af|int64(1)<<(uint(base.I64_extend_i32_u(h))%64)
goto o
p:i= *_i32(a,uint32(b-16))
if 0<=i{goto x
}
y:j= *_i32(a,uint32(b-24))
if 0<=j{goto z
}
A:E= *_i32(a,uint32(b-20))
if 0<=E{n=E
goto u
}
goto a
x:C=l2+int32(uint32(i)>>3)&536870904
ag= *_i64(a,uint32(C))
*_i64(a,uint32(C))=ag|int64(1)<<(uint(base.I64_extend_i32_u(i))%64)
goto y
z:D=l2+int32(uint32(j)>>3)&536870904
ah= *_i64(a,uint32(D))
*_i64(a,uint32(D))=ah|int64(1)<<(uint(base.I64_extend_i32_u(j))%64)
goto A
q:G=l2+int32(uint32(k)>>3)&536870904
ai= *_i64(a,uint32(G))
*_i64(a,uint32(G))=ai|int64(1)<<(uint(base.I64_extend_i32_u(k))%64)
goto r
s:H=l2+int32(uint32(l)>>3)&536870904
aj= *_i64(a,uint32(H))
*_i64(a,uint32(H))=aj|int64(1)<<(uint(base.I64_extend_i32_u(l))%64)
goto t
v:ab= *_i32(a,uint32(b)+4)
if ab==l3{goto B
}
K=32
C:L=K
goto w
B:K=28
goto C
}
func Fn11376(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,ac,ad,r,ae,af,ag,ah,C,ai,aj,ak,j,al,D,k int32
var E,am,s,an,F,ao,G,H,t,ap,g,I,aq,J,ar,as int32
var f,d,at,e,u,l,v,K,L,au,w,N,av,O,aw,n int32
var ax,P,ay,Q,R,az,aA,h,aB,aC,S,aD,aE,T,aF,aG int32
var aH,U,x,aI,V,y,W,o,p,X,aJ,aK,Y,z,Z,A int32
var q,aL,aa,aM,i,aN,aO,aP,b int32
var aQ,aR,aS,aT,aU,aV,aW,aX,ab,aY,aZ,B,a0 int64
_=aY
c= -1
ac= *_i32(a,uint32(l1)+16)
switch ac-7{case 0:goto i
case 1:goto j
default:b=c
case 4:goto k
case 8:goto l
case 9:goto m
}
a:return b
i:aq= *_i32(a,uint32(l1)+20)
J=l1+23
ar= *_i32(a,uint32(J))
if aq^1852991844|(ar^1701667182)==0{goto n
}
aG= *_i32(a,uint32(l1)+20)
aH= *_i32(a,uint32(J))
if aG^1600745065|(aH^1952802655)!=0{b=c
goto a
}
U= *(*int32)(unsafe.Add(a,_consts[30]))
ab= *_i64(a,uint32(l2)+8)
if ab==0{goto o
}
B=ab
p:x= *_i32(a,uint32(U)+16)
aI= *_i32(a,uint32(U)+12)
V= *_i32(a,uint32(x+(aI|base.I32_wrap_i64(B))<<2))
if V== -1{goto q
}
y=V+x
W= *_i32(a,uint32(y)+24)
if W==l2{A=y
goto f
}
o=y
p=W
r:a0= *_i64(a,uint32(o)+16)
if a0!=B{goto e
}
if p==0{goto e
}
X= *_i32(a,uint32(p)+16)
aJ= *_i32(a,uint32(l2)+16)
if X!=aJ{goto e
}
aK=Fn37983(m,p+20,l2+20,X)
a=m.M
if aK==0{A=o
goto f
}
e:Y= *_i32(a,uint32(o)+12)
if Y== -1{goto s
}
z=Y+x
Z= *_i32(a,uint32(z)+24)
if Z!=l2{o=z
p=Z
goto r
}
A=z
f:q=A
g:if q==0{goto t
}
aa= *_i32(a,uint32(q))
aM=int32(*_u8(a,uint32(aa)+36))
if aM!=4{b=c
goto a
}
i= *_i32(a,uint32(aa)+20)
if i!=0{goto u
}
*_i32(a,uint32(l0)+8)=6
aP= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(l0))=aP
b=0
goto a
j:aW= *_i64(a,uint32(l1)+20)
if aW!=8389750308618530659{b=c
goto a
}
j=0
al= *(*int32)(unsafe.Add(a,_consts[57]))
D=Fn13325(m,al,l2)
a=m.M
if D!=0{goto v
}
H= *_i32(a,uint32(l2)+16)
if H&-2!=4{g=j
goto b
}
t=Fn11934(m,l2+20,H)
a=m.M
if t==0{g=j
goto b
}
aX= *_i64(a,uint32(t))
ap= *_i32(a,uint32(t)+8)
*_i32(a,uint32(l0)+8)=ap
*_i64(a,uint32(l0))=aX
g=1
b:I=g
w:return I-1
m:aU= *_i64(a,uint32(l1)+20)
aV= *_i64(a,uint32(l1+28))
if aU^8028074728750348389|(aV^7234298746084548462)!=0{b=c
goto a
}
C=Fn13252(m,28088176,l2)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
if C==0{goto x
}
ak=int32(*_u8(a,uint32(C)+76))
if ak!=1{b=c
goto a
}
*_i32(a,uint32(l0)+8)=3
return 0
h:ad= *(*int32)(unsafe.Add(a,_consts[58]))
r=Fn13252(m,ad,l2)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
if r==0{b=c
goto a
}
af=int32(*_u8(a,uint32(r)))
if af!=1{b=c
goto a
}
ag= *_i32(a,uint32(r)+60)
ah=int32(*_u8(a,uint32(ag)+76))
if ah!=1{b=c
goto a
}
*_i32(a,uint32(l0)+8)=3
return 0
k:aS= *_i64(a,uint32(l1)+20)
aT= *_i64(a,uint32(l1+23))
if aS^7020105084698588009|(aT^7308324465885864291)!=0{b=c
goto a
}
goto h
l:aQ= *_i64(a,uint32(l1)+20)
aR= *_i64(a,uint32(l1+27))
if aQ^7957695015192261990|(aR^8319401308488818542)==0{goto h
}
b=c
goto a
c:return 0
x:aj=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if aj!=0{b=c
goto a
}
*_i32(a,uint32(l0)+8)=2
return 0
v:k= *_i32(a,uint32(D))
E= *_i32(a,uint32(k)+12)
if E&5!=1{g=j
goto b
}
if E&2!=0{goto y
}
z:s= *_i32(a,uint32(k))
an= *_i32(a,uint32(k)+4)
F= *_i32(a,uint32(k)+8)
*_i32(a,uint32(l0)+8)=F
*_i32(a,uint32(l0)+4)=an
*_i32(a,uint32(l0))=s
if F&65280==0{g=1
goto b
}
ao= *_i32(a,uint32(s))
G=1
*_i32(a,uint32(s))=ao+G
I=G
goto w
y:am=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if am&16!=0{g=j
goto b
}
goto z
n:as=int32(*_u8(a,uint32(l2)+20))
if as!=47{b=c
goto a
}
f= *_i32(a,uint32(l2)+16)
d=Fn11462(m,(f+28)&-8)
a=m.M
at=m.ExcPending
if at!=0{goto c
}
*_i32(a,uint32(d)+16)=f
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
e=d+20
if f!=0{goto A
}
B:u=0
*_u8(a,uint32(f+e))=uint8(u)
if f==u{goto C
}
l=e+f
v=u
D:K=v+(l-1)
if uint32(K)<uint32(e){goto E
}
L=v-1
au=int32(*_u8(a,uint32(K)))
if au==47{v=L
goto D
}
w=L
F:N=w+(l-1)
if uint32(N)<uint32(e){goto G
}
O=w-1
aw=int32(*_u8(a,uint32(N)))
if aw!=47{w=O
goto F
}
n=O
H:ax=int32(*_u8(a,uint32(n+l)))
if ax!=47{goto I
}
P=n-1
if uint32(e)<=uint32(l+P){n=P
goto H
}
ay=47
*_u16(a,uint32(e))=uint16(ay)
h=1
d: *_i32(a,uint32(d)+16)=h
aB=int32(*_u8(a,uint32(d)+20))
if aB==47{goto J
}
aD=int32(*_u8(a,uint32(d)+4))
if aD&64!=0{b=c
goto a
}
aE= *_i32(a,uint32(d))
T=aE-1
*_i32(a,uint32(d))=T
if T!=0{b=c
goto a
}
Fn11415(m,d)
a=m.M
aF=m.ExcPending
if aF!=0{goto c
}
return-1
A:base.MemoryCopy(m,e,l2+20,f)
goto B
C:h=0
goto d
E:aA=47
*_u16(a,uint32(e))=uint16(aA)
h=1
goto d
G:av=46
*_u16(a,uint32(e))=uint16(av)
h=1
goto d
I:Q=f+n
R=1
az=0
*_u8(a,uint32(Q+e+R))=uint8(az)
h=Q+R
goto d
J: *_i32(a,uint32(l0))=d
aC= *_i32(a,uint32(d)+4)
if aC&64!=0{goto K
}
S=262
L: *_i32(a,uint32(l0)+8)=S
return 0
K:S=6
goto L
o:aY=Fn13772(m,l2)
a=m.M
aZ= *_i64(a,uint32(l2)+8)
B=aZ
goto p
q:q=0
goto g
s:q=0
goto g
t:aL=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if aL!=0{b=c
goto a
}
*_i32(a,uint32(l0)+8)=2
return 0
u: *_i32(a,uint32(l0))=i
aN=int32(*_u8(a,uint32(i)+4))
if aN&64==0{aO= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aO+1
*_i32(a,uint32(l0)+8)=262
return 0
}
*_i32(a,uint32(l0)+8)=6
return 0
}
func Fn11684(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var A,B,Y,c,g,C,b,e,D,h,i,f,E,j,F,d int32
var G,k,Z,l,aa,ab,H,ac,I,J,K,ad,L,n,ae,o int32
var af,ag,N,ah,O,P,Q,ai,aj,ak,al,p,R,q,am,r int32
var an,ao,S,ap,T,U,V,aq,ar,as,s,at,t,au,u,av int32
var aw,ax,v,W,ay,az,aA,w,aB,x,aC,y,aD,aE,aF,z int32
var X,aG,aH int32
_,_,_,_,_=aa,af,an,av,aD
A=0
B=int32(*_u16(a,uint32(l1)))
if B!=256{goto e
}
Fn11674(m,l0,l1,0,l2)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
return
d:s= *_i32(a,uint32(l0))
if s==0{goto f
}
at= *_i32(a,uint32(s)+16)
t=at+1
au= *_i32(a,uint32(l0)+4)
if uint32(t)<uint32(au){v=t
W=s
goto g
}
u=t
h:av=Fn13743(m,l0,u,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(l0))
v=u
W=ax
g:ay=123
*_u8(a,uint32(v+W+19))=uint8(ay)
az= *_i32(a,uint32(l0))
*_i32(a,uint32(az)+16)=v
Fn11687(m,l0,l1,0,l2)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
w= *_i32(a,uint32(l0))
if w==0{goto i
}
aB= *_i32(a,uint32(w)+16)
x=aB+1
aC= *_i32(a,uint32(l0)+4)
if uint32(x)<uint32(aC){z=x
X=w
goto j
}
y=x
k:aD=Fn13743(m,l0,y,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l0))
z=y
X=aF
j:aG=125
*_u8(a,uint32(z+X+19))=uint8(aG)
aH= *_i32(a,uint32(l0))
*_i32(a,uint32(aH)+16)=z
return
e:if B!=64{goto d
}
Y=int32(*_u8(a,uint32(l1)+16))
if Y!=6{goto d
}
c= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l1)+8)
C=g+20
b= *_i32(a,uint32(g)+16)
if b==0{d=A
goto b
}
e=int32(*_u8(a,uint32(C)))
if e==95{goto c
}
if 126<uint32(e){goto c
}
if 229<uint32((e-91)&255){goto c
}
if uint32((e-123)&255)<230{d=A
goto b
}
c:D=1
if b==D{d=D
goto b
}
h=g+21
i=b-2
l:f=int32(*_u8(a,uint32(h)))
E=255
j=base.B2i32(f==95)|base.B2i32(126<uint32(f))|base.B2i32(uint32((f-48)&E)<10)|base.B2i32(uint32((f&223-65)&E)<26)
if j==0{d=j
goto b
}
F=1
if i!=0{h=h+F
i=i-F
goto l
}
d=j
b:if d!=0{goto m
}
if c==0{goto n
}
L= *_i32(a,uint32(c)+16)
n=L+2
ae= *_i32(a,uint32(l0)+4)
if uint32(n)<uint32(ae){O=n
P=c
Q=L
goto o
}
o=n
p:af=Fn13743(m,l0,o,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
N= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(N)+16)
O=o
P=N
Q=ah
o:ai=10107
*_u16(a,uint32(P+Q)+20)=uint16(ai)
aj= *_i32(a,uint32(l0))
*_i32(a,uint32(aj)+16)=O
ak= *_i32(a,uint32(l1)+8)
Fn11695(m,l0,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
p= *_i32(a,uint32(l0))
if p==0{goto q
}
R= *_i32(a,uint32(p)+16)
q=R+2
am= *_i32(a,uint32(l0)+4)
if uint32(q)<uint32(am){T=p
U=q
V=R
goto r
}
r=q
s:an=Fn13743(m,l0,r,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
S= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(S)+16)
T=S
U=r
V=ap
r:aq=32039
*_u16(a,uint32(T+V)+20)=uint16(aq)
ar= *_i32(a,uint32(l0))
*_i32(a,uint32(ar)+16)=U
return
m:if c!=0{goto t
}
l=b
u:aa=Fn13743(m,l0,l,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
H= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(H)+16)
I=l
J=H
K=ac
v:if b!=0{goto w
}
x:ad= *_i32(a,uint32(l0))
*_i32(a,uint32(ad)+16)=I
return
t:G= *_i32(a,uint32(c)+16)
k=G+b
Z= *_i32(a,uint32(l0)+4)
if uint32(k)<uint32(Z){I=k
J=c
K=G
goto v
}
l=k
goto u
a:return
w:base.MemoryCopy(m,J+K+20,C,b)
goto x
n:o=2
goto p
q:r=2
goto s
f:u=1
goto h
i:y=1
goto k
}
func Fn11962(m*base.Module,l0 int32,l1 int32){a:=m.M
var au,b,D,E,av,F,aw,ax,f,g,c,ay,G,az,q,r int32
var H,I,J,h,K,i,L,N,aA,O,aB,aC,s,aD,P,Q int32
var aE,R,S,t,u,aF,aG,T,aH,aI,j,d,aJ,U,aK,v int32
var w,V,W,X,k,Y,l,Z,aa,aL,aM,ab,ac,aN,aO,x int32
var aP,ad,ae,aQ,af,ag,ah,n,e,aR,ai,aS,y,z,aj,ak int32
var al,o,am,p,an,ao,aT,aU,A,ap,aV,aW,B,aX,aq,ar int32
var aY,C,as,aZ,a0,a1,a2,a3,a4,a5,at,a6,a7,a8 int32
au=m.G0
b=au-48
m.G0=b
if l0==0{goto a
}
if l1==0{goto a
}
if l0==l1{goto c
}
D= *_i32(a,uint32(l0)+16)
if D==28091176{goto c
}
if D==28091552{goto c
}
E= *_i32(a,uint32(l1)+16)
if E==28091176{goto c
}
if E!=28091552{goto h
}
c:av= *_i32(a,uint32(l1))
F=av-1
*_i32(a,uint32(l1))=F
if F==0{goto i
}
ax= *_i32(a,uint32(l1)+4)
if ax&-1008==0{goto d
}
a:m.G0=b+48
return
d:Fn13207(m,l1)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
goto a
h: *_i32(a,uint32(b)+40)=776
*_i32(a,uint32(b)+32)=l1
*_i32(a,uint32(b)+24)=l0
f=b+24
j:g= *_i32(a,uint32(l1)+16)
c= *(*int32)(unsafe.Add(a,_consts[32]))
if g!=c{goto k
}
O=c
l:aB= *(*int32)(unsafe.Add(a,_consts[61]))
aC= *_i32(a,uint32(aB)+104)
s=Fn11639(m,O,l1,aC,1,b+8)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
P=int32(*_u8(a,uint32(s)+8))
if P==10{goto m
}
R=s
S=P
n:if S&255==8{goto o
}
p:ah= *_i32(a,uint32(f))
n= *_i32(a,uint32(ah)+16)
e= *(*int32)(unsafe.Add(a,_consts[32]))
if n!=e{goto q
}
A=e
ap=ah
r:aV= *(*int32)(unsafe.Add(a,_consts[61]))
aW= *_i32(a,uint32(aV)+104)
B=Fn11639(m,A,ap,aW,1,b+8)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
aq=int32(*_u8(a,uint32(B)+8))
if aq==10{goto s
}
C=B
as=aq
t:if as&255==1{goto u
}
a4= *_i32(a,uint32(C))
if a4!=l1{f=C
goto j
}
a5= *_i32(a,uint32(l1))
at=a5-1
*_i32(a,uint32(l1))=at
if at==0{goto v
}
a7= *_i32(a,uint32(l1)+4)
if a7&-1008!=0{goto a
}
goto d
i:Fn13596(m,l1)
a=m.M
aw=m.ExcPending
if aw==0{goto a
}
b:return
k:ay=int32(*_u8(a,uint32(c)+16))
if ay&1!=0{goto w
}
J=g
x:h= *_i32(a,uint32(J)+8)
K=base.B2i32(h==c)
if h==c{i=K
goto e
}
if h!=0{J=h
goto x
}
i=K
e:L=i
y:if L&1!=0{goto z
}
N=28091152
A:aA= *_i32(a,uint32(N))
O=aA
goto l
w:G= *_i32(a,uint32(g)+312)
if G==0{goto B
}
az= *_i32(a,uint32(g)+328)
q=az
r=G-1
C:H= *_i32(a,uint32(q))
I=base.B2i32(H==c)
if H==c{i=I
goto e
}
if r!=0{q=q+4
r=r-1
goto C
}
i=I
goto e
B:L=0
goto y
z:N=28091028
goto A
m:Q= *_i32(a,uint32(s))
aE=int32(*_u8(a,uint32(Q)+16))
R=Q+8
S=aE
goto n
o:t=R
D:u= *_i32(a,uint32(t))
aF= *_i32(a,uint32(f))
if u==aF{goto E
}
j= *_i32(a,uint32(u)+16)
d= *(*int32)(unsafe.Add(a,_consts[32]))
if j!=d{goto F
}
ab=u
ac=d
G:aN= *(*int32)(unsafe.Add(a,_consts[61]))
aO= *_i32(a,uint32(aN)+104)
x=Fn11639(m,ac,ab,aO,1,b+8)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
ad=int32(*_u8(a,uint32(x)+8))
if ad==10{goto H
}
af=x
ag=ad
I:if ag&255==8{t=af
goto D
}
goto p
E:aG= *_i32(a,uint32(l1))
T=aG-1
*_i32(a,uint32(l1))=T
if T==0{goto J
}
aI= *_i32(a,uint32(l1)+4)
if aI&-1008==0{goto d
}
goto a
J:Fn13596(m,l1)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
goto a
F:aJ=int32(*_u8(a,uint32(d)+16))
if aJ&1!=0{goto K
}
X=j
L:k= *_i32(a,uint32(X)+8)
Y=base.B2i32(k==d)
if k==d{l=Y
goto f
}
if k!=0{X=k
goto L
}
l=Y
f:Z=l
M:if Z&1!=0{goto N
}
aa=28091152
O:aL= *_i32(a,uint32(aa))
aM= *_i32(a,uint32(t))
ab=aM
ac=aL
goto G
K:U= *_i32(a,uint32(j)+312)
if U==0{goto P
}
aK= *_i32(a,uint32(j)+328)
v=aK
w=U-1
Q:V= *_i32(a,uint32(v))
W=base.B2i32(V==d)
if V==d{l=W
goto f
}
if w!=0{v=v+4
w=w-1
goto Q
}
l=W
goto f
P:Z=0
goto M
N:aa=28091028
goto O
H:ae= *_i32(a,uint32(x))
aQ=int32(*_u8(a,uint32(ae)+16))
af=ae+8
ag=aQ
goto I
q:aR=int32(*_u8(a,uint32(e)+16))
if aR&1!=0{goto R
}
al=n
S:o= *_i32(a,uint32(al)+8)
am=base.B2i32(o==e)
if o==e{p=am
goto g
}
if o!=0{al=o
goto S
}
p=am
g:an=p
T:if an&1!=0{goto U
}
ao=28091152
V:aT= *_i32(a,uint32(ao))
aU= *_i32(a,uint32(f))
A=aT
ap=aU
goto r
R:ai= *_i32(a,uint32(n)+312)
if ai==0{goto W
}
aS= *_i32(a,uint32(n)+328)
y=aS
z=ai-1
X:aj= *_i32(a,uint32(y))
ak=base.B2i32(aj==e)
if aj==e{p=ak
goto g
}
if z!=0{y=y+4
z=z-1
goto X
}
p=ak
goto g
W:an=0
goto T
U:ao=28091028
goto V
s:ar= *_i32(a,uint32(B))
aY=int32(*_u8(a,uint32(ar)+16))
C=ar+8
as=aY
goto t
u:aZ= *_i32(a,uint32(f))
a0= *(*int32)(unsafe.Add(a,_consts[61]))
a1= *_i32(a,uint32(a0)+104)
Fn11630(m,A,aZ,a1,b+32)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
a3= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=a3-1
goto a
v:Fn13596(m,l1)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
goto a
goto a
}
func Fn12355(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,E,F,G,i,k,r,s,t,f,d,H,u,I,J,K int32
var L,c,l,N,O,P,Q,b,R,S,T,U,V,v,W,X int32
var g,e,Y,Z,j,w,x,aa,ab,h,ac,ad,ae,af,ag,n int32
var ah,ai,o,y,aj,ak,al,p,am,z,an,A,ao,ap,aq,ar int32
var q,as,B,at,C,au,av,aw,ax,ay,az int32
_=ae
D=m.G0
E=m.G4
if D-E<65536{goto i
}
F=m.G0
m.G0=F-32
*_i32(a,uint32(l0))=l1
G= *_i32(a,uint32(l1)+4)
i=l0+G
k=int32(*_u8(a,uint32(i)+8))
if k!=7{goto j
}
f=i
k:d= *_i32(a,uint32(f))
H= *_i32(a,uint32(d))
if uint32(H)<2{goto l
}
u=Fn13279(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(f)+8)=775
*_i32(a,uint32(f))=u
J=int32(*_u8(a,uint32(d)+4))
if J&64!=0{g=u
goto c
}
K= *_i32(a,uint32(d))
*_i32(a,uint32(d))=K-1
L= *_i32(a,uint32(f))
g=L
c:e=Fn13301(m,g,28089048)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if e==0{goto m
}
j= *_i32(a,uint32(l1)+32)
w=int32(*_u8(a,uint32(l1)+53))
if w&6!=0{goto n
}
switch w-1{case 0:goto o
default:h=0
case 7:goto p
}
d:ac= *_i32(a,uint32(l1)+16)
ad= *_i32(a,uint32(ac<<2)+uint32(_consts[62]))
ae=m.T0[ad].(func(*base.Module,int32,int32,int32)int32)(m,e,e,h)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=int32(*_u8(a,uint32(l1)+27))
if ag==0{goto g
}
n= *_i32(a,uint32(e))
ah= *_i32(a,uint32(e)+4)
ai= *_i32(a,uint32(l1)+12)
o=l0+ai
y= *_i32(a,uint32(e)+8)
*_i32(a,uint32(o)+8)=y
*_i32(a,uint32(o)+4)=ah
*_i32(a,uint32(o))=n
if y&65280==0{goto g
}
aj= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aj+1
g:ak=int32(*_u8(a,uint32(l1)+53))
if ak&6==0{goto b
}
al= *_i32(a,uint32(l1)+32)
p=l0+al
am=int32(*_u8(a,uint32(p)+9))
if am==0{goto b
}
z= *_i32(a,uint32(p))
an= *_i32(a,uint32(z))
A=an-1
*_i32(a,uint32(z))=A
if A!=0{goto b
}
ao= *_i32(a,uint32(p))
Fn13802(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
b:ay= *_i32(a,uint32(l0))
az=m.G0
m.G0=az+32
return ay+56
i:base.Wasm_trap_unreachable()
for{}
e:aq=int32(*_u8(a,uint32(l1)+53))
if aq&6==0{goto f
}
ar= *_i32(a,uint32(l1)+32)
q=l0+ar
as=int32(*_u8(a,uint32(q)+9))
if as==0{goto f
}
B= *_i32(a,uint32(q))
at= *_i32(a,uint32(B))
C=at-1
*_i32(a,uint32(B))=C
if C!=0{goto f
}
au= *_i32(a,uint32(q))
Fn13802(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
f:aw=int32(*_u8(a,uint32(l1)+27))
if aw==0{goto b
}
ax= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ax)+8)=1
goto b
h:if l==8{goto q
}
if uint32(l)<=2{goto r
}
Fn12347(m,c,0,l1,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto e
j:if k!=10{c=i
l=k
goto h
}
r= *_i32(a,uint32(i))
s=r+8
t=int32(*_u8(a,uint32(r)+16))
if t!=7{c=s
l=t
goto h
}
f=s
goto k
l:g=d
goto c
a:return 0
q:N= *_i32(a,uint32(c))
Fn12346(m,N,0,l1,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
r:P= *_i32(a,uint32(c)+8)
if P==0{goto s
}
t:b=Fn13254(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(c))=b
S=int32(*_u8(a,uint32(c)+8))
*_i32(a,uint32(c)+8)=775
if S!=2{g=b
goto c
}
T= *_i32(a,uint32(b))
*_i32(a,uint32(b))=T+1
Fn13870(m,8192,9041323,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b))
v=V-1
*_i32(a,uint32(b))=v
if v!=0{g=b
goto c
}
Fn13315(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto e
s:Fn12084(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto t
m:Fn12079(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto e
n:h=l0+j
goto d
p:x=l0+j
aa=int32(*_u8(a,uint32(x)+8))
if aa!=0{h=x
goto d
}
Fn12090(m,j,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
h=28089048
goto d
o:h=j
goto d
}
func Fn12465(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,e,ae,g,af,w,ag,ah,ai,aj,ak,h,al,x,am int32
var y,an,ao,ap,z,i,f,aq,ar,A,as,B,at,au,av,aw int32
var C,j,k,l,D,c,E,F,G,H,ax,I,ay,J,K,az int32
var L,aA,n,aB,aC,aD,aE,o,p,N,O,P,q,Q,R,S int32
var T,aF,U,aG,V,W,r,X,aH,d,aI,Y,s,Z,t,b int32
var aa,aJ,aK,aL,ab,aM,ac,ad,aN,aO int32
u=0
*_i32(a,uint32(l0))=l1
v= *_i32(a,uint32(l1)+4)
e=l0+v
ae= *_i32(a,uint32(l1)+8)
g=l0+ae
af=int32(*_u8(a,uint32(g)+8))
if af==6{goto e
}
ah=Fn13655(m,g)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(e+aj<<2))=ah
ak= *_i32(a,uint32(l1)+8)
h=l0+ak
al=int32(*_u8(a,uint32(h)+9))
if al==0{goto b
}
x= *_i32(a,uint32(h))
am= *_i32(a,uint32(x))
y=am-1
*_i32(a,uint32(x))=y
if y!=0{goto b
}
an= *_i32(a,uint32(h))
Fn13802(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
b:ap= *(*int32)(unsafe.Add(a,_consts[24]))
if ap!=0{goto f
}
aw= *_i32(a,uint32(l1)+16)
C=aw
g:j=1
k=C+j
if uint32(k)<=uint32(j){goto h
}
l=k
i:D=l&3
if uint32(k)<4{goto j
}
c=e
E=0
F=512
G=u
k:H= *_i32(a,uint32(c+12))
ax= *_i32(a,uint32(H)+16)
I= *_i32(a,uint32(c+8))
ay= *_i32(a,uint32(I)+16)
J=4
K= *_i32(a,uint32(c+J))
az= *_i32(a,uint32(K)+16)
L= *_i32(a,uint32(c))
aA= *_i32(a,uint32(L)+16)
n=ax+(ay+(az+(aA+E)))
aB= *_i32(a,uint32(H)+4)
aC= *_i32(a,uint32(I)+4)
aD= *_i32(a,uint32(K)+4)
aE= *_i32(a,uint32(L)+4)
o=aB&(aC&(aD&(F&aE)))
p=G+J
if l&-4!=p{c=c+16
E=n
F=o
G=p
goto k
}
if D==0{r=n
X=o
goto l
}
N=n
O=o
P=p
m:q=l0+(v+P<<2)
Q=N
R=O
S=D
n:T= *_i32(a,uint32(q))
aF= *_i32(a,uint32(T)+16)
U=aF+Q
aG= *_i32(a,uint32(T)+4)
V=R&aG
W=S-1
if W!=0{q=q+4
Q=U
R=V
S=W
goto n
}
r=U
X=V
l:aH= *_i32(a,uint32(l1)+12)
d=Fn11462(m,(r+28)&-8)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(d)+16)=r
*_i64(a,uint32(d)+8)=0
*_i32(a,uint32(d))=1
Y=l0+aH
*_i32(a,uint32(Y)+8)=262
*_i32(a,uint32(Y))=d
*_i32(a,uint32(d)+4)=X|22
s=d+20
Z=0
t=e
o:b= *_i32(a,uint32(t))
aa= *_i32(a,uint32(b)+16)
if aa!=0{goto p
}
q:aJ= *_i32(a,uint32(b)+16)
aK=int32(*_u8(a,uint32(b)+4))
if aK&64!=0{goto c
}
aL= *_i32(a,uint32(b))
ab=aL-1
*_i32(a,uint32(b))=ab
if ab!=0{goto c
}
Fn11415(m,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
c:ac=s+aJ
ad=Z+1
aN= *_i32(a,uint32(l1)+16)
if uint32(ad)<=uint32(aN){s=ac
Z=ad
t=t+4
goto o
}
aO=0
*_u8(a,uint32(ac))=uint8(aO)
return l1+28
e:w= *_i32(a,uint32(l1)+16)
ag= *_i32(a,uint32(g))
*_i32(a,uint32(e+w<<2))=ag
C=w
goto g
a:return 0
f:z=0
i=e
r:f= *_i32(a,uint32(i))
aq=int32(*_u8(a,uint32(f)+4))
if aq&64!=0{goto d
}
ar= *_i32(a,uint32(f))
A=ar-1
*_i32(a,uint32(f))=A
if A!=0{goto d
}
Fn11415(m,f)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d:B=z+1
at= *_i32(a,uint32(l1)+16)
if uint32(B)<=uint32(at){z=B
i=i+4
goto r
}
au= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+au)+8)=0
av= *_i32(a,uint32(l0))
return av
h:l=j
goto i
j:N=0
O=512
P=u
goto m
p:base.MemoryCopy(m,s,b+20,aa)
goto q
}
func Fn12633(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,S,T,U,V,W,b,p,X,j,A,B,Y,C,c,Z int32
var e,aa,q,f,ab,d,D,E,ac,r,ad,ae,af,ag,ah,s int32
var ai,t,aj,F,ak,al,am,an,ao,ap,g,G,aq,H,ar,u int32
var i,v,as,I,w,J,k,l,K,at,au,L,x,N,y,n int32
var O,av,aw,z,ax,ay,az,h,aA,aB,o,aC,aD,aE,aF,aG int32
var P,aH,aI int32
var Q,aJ,aK int64
R=m.G0
S=m.G4
if R-S<65536{goto j
}
T=m.G0
m.G0=T-32
*_i32(a,uint32(l0))=l1
U= *_i32(a,uint32(l1)+16)
V= *_i32(a,uint32(l0)+40)
W= *_i32(a,uint32(l1)+12)
b=l0+W
p= *_i32(a,uint32(l1)+8)
X= *_i32(a,uint32(l1)+4)
j=l0+X
A=int32(*_u8(a,uint32(j)+8))
if A!=8{goto k
}
C=j
l:c= *_i32(a,uint32(C))
Z= *_i32(a,uint32(c)+16)
e=U+V
aa= *_i32(a,uint32(e))
if Z!=aa{goto m
}
q= *_i32(a,uint32(e)+4)
if q<16{goto n
}
f=q+c
ab=int32(*_u8(a,uint32(f)+8))
if ab==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=f
d= *_i32(a,uint32(e)+8)
if d==0{goto a
}
D= *_i32(a,uint32(d)+4)
if D&7296==0{goto a
}
if D&128==0{goto o
}
p:ai=int32(*_u8(a,uint32(f)+8))
if ai!=8{goto q
}
t= *_i32(a,uint32(f))
aj= *_i32(a,uint32(f)+4)
F= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=F
*_i32(a,uint32(b)+4)=aj
*_i32(a,uint32(b))=t
if F&65280==0{goto a
}
ak= *_i32(a,uint32(t))
*_i32(a,uint32(t))=ak+1
a:aH= *_i32(a,uint32(l0))
aI=m.G0
m.G0=aI+32
return aH+28
j:base.Wasm_trap_unreachable()
for{}
c:O= *_i32(a,uint32(p))
av= *_i32(a,uint32(c)+20)
aw= *_i32(a,uint32(av)+36)
z=m.T0[aw].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,O,2,e)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
if z==0{goto r
}
aG=int32(*_u8(a,uint32(z)+8))
if aG!=15{P=z
goto f
}
*_i32(a,uint32(b)+8)=15
goto a
m: *_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=0
goto c
n:if 0<q{goto c
}
g= *_i32(a,uint32(c)+24)
if g==0{goto c
}
G= *_i32(a,uint32(g))
if 2<=uint32(G){goto s
}
u=g
t:i= *_i32(a,uint32(p))
v= *_i32(a,uint32(u)+16)
as= *_i32(a,uint32(u)+12)
Q= *_i64(a,uint32(i)+8)
I= *_i32(a,uint32(v+(as|base.I32_wrap_i64(Q))<<2))
if I== -1{goto u
}
w=I+v
J= *_i32(a,uint32(w)+24)
if J==i{y=w
goto g
}
k=w
l=J
v:aJ= *_i64(a,uint32(k)+16)
if aJ!=Q{goto d
}
if l==0{goto d
}
K= *_i32(a,uint32(l)+16)
at= *_i32(a,uint32(i)+16)
if K!=at{goto d
}
au=Fn37983(m,l+20,i+20,K)
a=m.M
if au==0{y=k
goto g
}
d:L= *_i32(a,uint32(k)+12)
if L== -1{goto w
}
x=L+v
N= *_i32(a,uint32(x)+24)
if N!=i{k=x
l=N
goto v
}
y=x
g:n=y
h:if n==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=n
goto a
q:an=int32(*_u8(a,uint32(d)+4))
if an&128!=0{goto x
}
Fn12056(m,d,8411317)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
y: *_i32(a,uint32(b)+8)=15
goto a
e:Fn12307(m,j,p,l1,l0)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
*_i32(a,uint32(b)+8)=15
goto a
z:Fn12084(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
goto e
k:switch A{case 0:goto z
default:goto e
case 10:}
B= *_i32(a,uint32(j))
Y=int32(*_u8(a,uint32(B)+16))
if Y!=8{goto e
}
C=B+8
goto l
o:E= *(*int32)(unsafe.Add(a,_consts[63]))
if E==0{goto A
}
r=E
B:ad= *_i32(a,uint32(d)+20)
if r==ad{goto C
}
ae=int32(*_u8(a,uint32(d)+5))
if ae&8==0{goto D
}
af= *_i32(a,uint32(d)+32)
ag= *_i32(a,uint32(af)+20)
ah=Fn13547(m,ag,r)
a=m.M
s=ah
i:if s!=0{goto a
}
goto p
A:ac=Fn12017(m)
a=m.M
r=ac
goto B
C:s=1
goto i
D:s=0
goto i
b:return 0
x:Fn12054(m,d)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
goto y
s:aq=int32(*_u8(a,uint32(g)+4))
if aq&64==0{goto E
}
F:H=Fn13279(m,g)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
*_i32(a,uint32(c)+24)=H
u=H
goto t
E: *_i32(a,uint32(g))=G-1
goto F
u:n=0
goto h
w:n=0
goto h
f: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=P
goto a
r:ay= *_i32(a,uint32(c)+20)
az= *_i32(a,uint32(ay)+20)
h=m.T0[az].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,O,2,e,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
if b==h{goto G
}
aF= *(*int32)(unsafe.Add(a,_consts[24]))
if aF==0{P=h
goto f
}
*_i32(a,uint32(b)+8)=15
goto a
G:aB=int32(*_u8(a,uint32(h)+8))
if aB!=10{goto a
}
o= *_i32(a,uint32(h))
aC= *_i32(a,uint32(o))
if aC!=1{goto a
}
aK= *_i64(a,uint32(o)+8)
aD= *_i32(a,uint32(o)+16)
*_i32(a,uint32(h)+8)=aD
*_i64(a,uint32(h))=aK
Fn11458(m,o)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
goto a
goto a
}
func Fn12925(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,B,C,D,E,F,G,e,o,H,I,J,c,p,K,L int32
var g,N,q,O,r,P,Q,d,R,S,s,T,h,U,t,V int32
var u,W,X,f,i,Y,v,Z,aa,j,ab,w,ac,x,ad,ae int32
var k,l,af,n,ag,ah,y,ai,aj,z int32
var ak,al,A,am int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
B=int32(*_u8(a,uint32(b)+204))
if B&2!=0{goto e
}
Fn13803(m,b+56)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn13803(m,b+72)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l1)+4)
e=l0+G
o=int32(*_u8(a,uint32(e)+8))
H= *_i32(a,uint32(l0)+12)
I=int32(*_u8(a,uint32(H)+5))
if I&16!=0{goto f
}
f= *_i32(a,uint32(e))
if o&255==10{goto g
}
al= *_i64(a,uint32(e)+4)
*_i64(a,uint32(b)+60)=al
*_i32(a,uint32(b)+56)=f
b:k= *_i32(a,uint32(l1)+8)
l= *_i32(a,uint32(k))
af= *_i32(a,uint32(k)+4)
n= *_i32(a,uint32(k)+8)
*_i32(a,uint32(b)+80)=n
*_i32(a,uint32(b)+76)=af
*_i32(a,uint32(b)+72)=l
if n&65280!=0{goto h
}
y=n
i:if y&255!=4{goto c
}
A= *_i64(a,uint32(b)+72)
am= *_i64(a,uint32(b)+112)
if A<=am{goto c
}
*_i64(a,uint32(b)+112)=A
c:ai=int32(*_u8(a,uint32(l1)+27))
if ai!=0{goto j
}
*_i32(a,uint32(b)+104)=0
k: *_i32(a,uint32(l0))=l1
return 1
e:C=Fn12917(m,l0,l1)
a=m.M
D=m.ExcPending
if D==0{return C
}
a:return 0
f:if o&255==12{goto l
}
c=e
m:p=int32(*_u8(a,uint32(c)+8))
K= *_i32(a,uint32(l1)+16)
if K==1{goto n
}
if p&255!=10{goto o
}
p:r= *_i32(a,uint32(c))
P= *_i32(a,uint32(r))
*_i32(a,uint32(r))=P+1
Q= *_i32(a,uint32(c))
s=Q
q: *_i32(a,uint32(b)+64)=778
*_i32(a,uint32(b)+56)=s
d:T= *_i32(a,uint32(l1)+4)
h=l0+T
U=int32(*_u8(a,uint32(h)+9))
if U==0{goto b
}
t= *_i32(a,uint32(h))
V= *_i32(a,uint32(t))
u=V-1
*_i32(a,uint32(t))=u
if u!=0{goto b
}
W= *_i32(a,uint32(h))
Fn13802(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
l:J= *_i32(a,uint32(e))
c=J
goto m
o:d=Fn11437(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i64(a,uint32(d))=111669149698
ak= *_i64(a,uint32(c))
S= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+24)=0
*_i32(a,uint32(d)+16)=S
*_i64(a,uint32(d)+8)=ak
*_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=d
s=d
goto q
n:if p&255==10{goto p
}
Fn13870(m,8,8990232,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
g= *_i32(a,uint32(c))
N= *_i32(a,uint32(c)+4)
q= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+64)=q
*_i32(a,uint32(b)+60)=N
*_i32(a,uint32(b)+56)=g
if q&65280==0{goto d
}
O= *_i32(a,uint32(g))
*_i32(a,uint32(g))=O+1
goto d
g:i= *_i32(a,uint32(f)+8)
Y= *_i32(a,uint32(f)+12)
v= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+64)=v
*_i32(a,uint32(b)+60)=Y
*_i32(a,uint32(b)+56)=i
if v&65280!=0{goto r
}
s:aa= *_i32(a,uint32(l1)+4)
j=l0+aa
ab=int32(*_u8(a,uint32(j)+9))
if ab==0{goto b
}
w= *_i32(a,uint32(j))
ac= *_i32(a,uint32(w))
x=ac-1
*_i32(a,uint32(w))=x
if x!=0{goto b
}
ad= *_i32(a,uint32(j))
Fn13802(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
r:Z= *_i32(a,uint32(i))
*_i32(a,uint32(i))=Z+1
goto s
h:ag= *_i32(a,uint32(l))
*_i32(a,uint32(l))=ag+1
ah=int32(*_u8(a,uint32(b)+80))
y=ah
goto i
j:aj= *_i32(a,uint32(l1)+12)
z=l0+aj
*_i32(a,uint32(b)+104)=z
*_i32(a,uint32(z)+8)=1
goto k
}
func Fn13640(m*base.Module,l0 int32){a:=m.M
var u,v,e,b,k,w,x,y,z,A,f,B,C,D,l,E int32
var F,G,H,n,I,J,K,L,N,O,P,Q,R,S,o,T int32
var d,p,U,V,g,h,W,q,X int32
var Y,i,Z,aa,r,ab int64
var c,s,j,t float64
u=m.G0
v=m.G4
if u-v<65536{goto e
}
e=m.G0
b=e+ -64
m.G0=b
c:k=int32(*_u8(a,uint32(l0)+8))
if k!=10{goto f
}
d= *_i32(a,uint32(l0))
p= *_i32(a,uint32(d))
if p==1{goto g
}
*_i32(a,uint32(d))=p-1
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+8)
W= *_i32(a,uint32(g)+12)
q= *_i32(a,uint32(g)+16)
*_i32(a,uint32(l0)+8)=q
*_i32(a,uint32(l0)+4)=W
*_i32(a,uint32(l0))=h
if q&65280==0{goto c
}
X= *_i32(a,uint32(h))
*_i32(a,uint32(h))=X+1
goto c
e:base.Wasm_trap_unreachable()
for{}
b:m.G0=b- -64
return
h: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=0
goto b
f:switch k-3{case 0:goto i
case 1:goto b
case 2:goto j
case 3:goto k
case 4:goto l
case 5:case 6:goto m
default:goto h
}
*_i32(a,uint32(b)+56)=0
n= *_i32(a,uint32(l0))
I= *_i32(a,uint32(n)+20)
J= *_i32(a,uint32(I)+72)
K=m.T0[J].(func(*base.Module,int32,int32,int32)int32)(m,n,e+-16,4)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K== -1{goto n
}
o:Fn13803(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
o=4
*_i32(a,uint32(l0)+8)=o
aa= *_i64(a,uint32(b)+48)
T=int32(*_u8(a,uint32(b)+56))
if T!=o{goto p
}
r=aa
q: *_i64(a,uint32(l0))=r
goto b
l:F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F)+24)
Fn13803(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=base.I64_extend_i32_u(base.B2i32(G!=0))
goto b
k:f= *_i32(a,uint32(l0))
Z=Fn13641(m,l0,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=Z
C=int32(*_u8(a,uint32(f)+4))
if C&64!=0{goto b
}
D= *_i32(a,uint32(f))
l=D-1
*_i32(a,uint32(f))=l
if l!=0{goto b
}
Fn11415(m,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
j:c= *_f64(a,uint32(l0))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(c)<<1){goto r
}
if base.F64_lt(c,float64(-9.223372036854776e+18))|base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto s
}
i=base.I64_trunc_sat_f64_s(c)
d:Fn13803(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=i
goto b
m:w= *_i32(a,uint32(l0))
Y= *_i64(a,uint32(w)+8)
Fn13803(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=Y
goto b
i: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=1
goto b
a:return
r: *_f64(a,uint32(b)+8)=c
*_i32(a,uint32(b))= -1
Fn13870(m,2,9049688,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=0
goto d
s: *_i32(a,uint32(b)+16)= -1
*_f64(a,uint32(b)+24)=c
Fn13870(m,2,9049688,e+-48)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
s=float64(1.8446744073709552e+19)
j=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),s)),c)
if base.F64_lt(j,float64(0))!=0{goto t
}
t=j
u:i=base.I64_trunc_sat_f64_u(t)
goto d
t:t=base.F64_add(j,s)
goto u
n:N= *_i32(a,uint32(l0))
O= *_i32(a,uint32(N)+16)
P= *_i32(a,uint32(O)+4)
Q= *(*int32)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(b)+36)=Q
*_i32(a,uint32(b)+32)=P
Fn13870(m,2,8614725,e+-32)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto o
p:r=1
goto q
g:ab= *_i64(a,uint32(d)+8)
U= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l0)+8)=U
*_i64(a,uint32(l0))=ab
Fn11458(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto c
goto c
}
func Fn13641(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var i,u,v,f,l,g,w,n,x,c int64
var y,z,A,b,d,o,B,C,D,E,j,F,G,p,q,H int32
var I,J,K,L,r,N,O,P,Q,R,S,T,U,V,W,X int32
var e,s,k,t,h float64
i=0
y=m.G0
z=m.G4
if y-z<65536{goto e
}
A=m.G0
b=A-96
m.G0=b
d=l0
f:o=int32(*_u8(a,uint32(d)+8))
if o!=10{goto g
}
X= *_i32(a,uint32(d))
d=X+8
goto f
e:base.Wasm_trap_unreachable()
for{}
a:m.G0=b+96
return c
h:x= *_i64(a,uint32(b)+72)
c=x
goto a
i:c=1
goto a
j:c=i
goto a
g:switch o-3{case 0:goto i
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
case 5:goto o
case 6:goto p
default:}
goto j
o: *_i32(a,uint32(b)+80)=0
r= *_i32(a,uint32(d))
N= *_i32(a,uint32(r)+20)
O= *_i32(a,uint32(N)+72)
P=m.T0[O].(func(*base.Module,int32,int32,int32)int32)(m,r,b+72,4)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if P== -1{goto q
}
r:w= *_i64(a,uint32(b)+72)
W=int32(*_u8(a,uint32(b)+80))
if W!=4{goto s
}
n=w
t:c=n
goto a
n:K= *_i32(a,uint32(d))
L= *_i32(a,uint32(K)+24)
c=base.I64_extend_i32_u(base.B2i32(L!=0))
goto a
m:j= *_i32(a,uint32(d))
F=int32(*_i8(a,uint32(j)+20))
if 57<F{c=i
goto a
}
G= *_i32(a,uint32(j)+16)
p=0
q=Fn13637(m,j+20,G,b+72,b+88,1,p,p)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if q==4{goto h
}
if q==0{c=i
goto a
}
h= *_f64(a,uint32(b)+88)
if 18437736874454810623<uint64(base.I64_reinterpret_f64(h)<<1){g=0
goto c
}
if base.F64_gt(h,float64(0))!=0{goto u
}
l=int64(-9223372036854775807-1)
v:if base.F64_lt(h,float64(-9.223372036854776e+18))|base.F64_ge(h,float64(9.223372036854776e+18))!=0{g=l
goto c
}
g=base.I64_trunc_sat_f64_s(h)
c:if l1==0{c=g
goto a
}
if base.F64_eq(h,base.F64_convert_i64_s(g))!=0{c=g
goto a
}
I= *_i32(a,uint32(d))
*_i32(a,uint32(b)+48)=I
Fn13870(m,8192,8745327,b+48)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
c=g
goto a
l:e= *_f64(a,uint32(d))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(e)<<1){goto w
}
if base.F64_lt(e,float64(-9.223372036854776e+18))|base.F64_ge(e,float64(9.223372036854776e+18))!=0{goto x
}
f=base.I64_trunc_sat_f64_s(e)
d:if l1==0{c=f
goto a
}
if base.F64_eq(e,base.F64_convert_i64_s(f))!=0{c=f
goto a
}
*_f64(a,uint32(b)+8)=e
*_i32(a,uint32(b))= -1
Fn13870(m,8192,8745268,b)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
c=f
goto a
k:v= *_i64(a,uint32(d))
c=v
goto a
p:B= *_i32(a,uint32(d))
u= *_i64(a,uint32(B)+8)
c=u
goto a
w: *_f64(a,uint32(b)+24)=e
*_i32(a,uint32(b)+16)= -1
Fn13870(m,2,9049688,b+16)
a=m.M
C=m.ExcPending
if C==0{f=0
goto d
}
b:return 0
x: *_i32(a,uint32(b)+32)= -1
*_f64(a,uint32(b)+40)=e
Fn13870(m,2,9049688,b+32)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
s=float64(1.8446744073709552e+19)
k=base.F64_copysign(base.F64_sub(e,base.F64_mul(base.F64_trunc(base.F64_mul(e,float64(5.421010862427522e-20))),s)),e)
if base.F64_lt(k,float64(0))!=0{goto y
}
t=k
z:f=base.I64_trunc_sat_f64_u(t)
goto d
y:t=base.F64_add(k,s)
goto z
u:l=9223372036854775807
goto v
q:R= *_i32(a,uint32(d))
S= *_i32(a,uint32(R)+16)
T= *_i32(a,uint32(S)+4)
U= *(*int32)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(b)+68)=U
*_i32(a,uint32(b)+64)=T
Fn13870(m,2,8614725,b- -64)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
goto r
s:n=1
goto t
}
func Fn13671(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,E,F,j,e,b,G,H,I,J,K,o,p,l,L,N int32
var h,O,q,P,i,r,Q,R,S,s,t,T,U,u,v,V int32
var W,X,Y,w,Z,aa,x,y,ab,z,A,ac,ad,ae,B,c int32
var af,f int32
var ag,k int64
var d,C,n,D float64
g=0
E=m.G0
F=m.G4
if E-F<65536{goto g
}
j=m.G0
e=j+ -64
m.G0=e
b=l1
h:G=int32(*_u8(a,uint32(b)+8))
switch G-4{case 0:goto i
case 1:goto j
case 2:goto k
default:case 4:goto l
case 6:goto m
}
e:if l0!=b{goto n
}
o:x=int32(*_u8(a,uint32(b)+8))
if x==10{goto p
}
z=b
A=x
q:switch A&255-2{case 0:goto r
case 1:goto s
case 2:goto t
case 3:goto u
case 4:goto v
case 5:goto w
case 6:goto x
case 7:goto y
case 8,9,13,15:goto z
case 10:goto A
case 11:goto B
case 12:goto C
case 14:goto D
case 16:goto E
case 17:goto F
default:B=8793884
}
G:c=B
a: *_i32(a,uint32(e))=c
Fn13878(m,8615527,e)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
f= -1
b:m.G0=e- -64
return f
g:base.Wasm_trap_unreachable()
for{}
l:X= *_i32(a,uint32(b))
Y= *_i32(a,uint32(X)+20)
w= *_i32(a,uint32(Y)+92)
if w==0{goto e
}
Z=m.T0[w].(func(*base.Module,int32,int32,int32,int32)int32)(m,13,l0,b,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
if Z==0{f=g
goto b
}
goto e
m:W= *_i32(a,uint32(b))
b=W+8
goto h
k:p= *_i32(a,uint32(b))
l= *_i32(a,uint32(p)+16)
if l==1{goto H
}
h=Fn11462(m,(l+28)&-8)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
*_i32(a,uint32(h)+16)=l
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
*_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=h
q= *_i32(a,uint32(b))
P= *_i32(a,uint32(q)+16)
if P!=0{goto I
}
u=g
v=h
J:V=0
*_u8(a,uint32(v+u)+20)=uint8(V)
f=g
goto b
j:d= *_f64(a,uint32(b))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(d)<<1){goto K
}
if base.F64_lt(d,float64(-9.223372036854776e+18))|base.F64_ge(d,float64(9.223372036854776e+18))!=0{goto L
}
k=base.I64_trunc_sat_f64_s(d)
f:if base.F64_lt(d,float64(-9.223372036854776e+18))!=0{goto d
}
if base.F64_ge(d,float64(9.223372036854776e+18))!=0{goto d
}
if base.F64_eq(d,base.F64_convert_i64_s(k))!=0{goto d
}
*_f64(a,uint32(e)+24)=d
*_i32(a,uint32(e)+16)= -1
Fn13870(m,8192,8745268,j+-48)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
d:K= *(*int32)(unsafe.Add(a,_consts[24]))
if K!=0{goto M
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=k^ -1
f=g
goto b
i:ag= *_i64(a,uint32(b))
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=ag^ -1
f=g
goto b
K: *_f64(a,uint32(e)+40)=d
*_i32(a,uint32(e)+32)= -1
Fn13870(m,2,9049688,j+-32)
a=m.M
H=m.ExcPending
if H==0{k=0
goto f
}
c:return 0
L: *_i32(a,uint32(e)+48)= -1
*_f64(a,uint32(e)+56)=d
Fn13870(m,2,9049688,j+-16)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
C=float64(1.8446744073709552e+19)
n=base.F64_copysign(base.F64_sub(d,base.F64_mul(base.F64_trunc(base.F64_mul(d,float64(5.421010862427522e-20))),C)),d)
if base.F64_lt(n,float64(0))!=0{goto N
}
D=n
O:k=base.I64_trunc_sat_f64_u(D)
goto f
N:D=base.F64_add(n,C)
goto O
M:o= -1
if l0==b{f=o
goto b
}
*_i32(a,uint32(l0)+8)=0
f=o
goto b
H:L=int32(*_u8(a,uint32(p)+20))
N= *_i32(a,uint32((L^255)<<2)+uint32(_consts[65]))
*_i32(a,uint32(l0)+8)=6
*_i32(a,uint32(l0))=N
f=g
goto b
I:i=20
r=q
P:Q= *_i32(a,uint32(l0))
R=int32(*_u8(a,uint32(i+r)))
S=R^ -1
*_u8(a,uint32(Q+i))=uint8(S)
s=i+1
t= *_i32(a,uint32(b))
T= *_i32(a,uint32(t)+16)
if uint32(i-19)<uint32(T){i=s
r=t
goto P
}
U= *_i32(a,uint32(l0))
u=s-20
v=U
goto J
n: *_i32(a,uint32(l0)+8)=0
goto o
E:B=8787396
goto G
s:c=8879606
goto a
r:c=8905609
goto a
z:base.Wasm_trap_unreachable()
for{}
F:c=8524527
goto a
D:c=9023364
goto a
C:c=9017202
goto a
w:c=8423666
goto a
B:c=8952703
goto a
A:c=8952984
goto a
y:c=8987399
goto a
v:c=8850815
goto a
u:c=8524692
goto a
t:c=8482294
goto a
x:ac= *_i32(a,uint32(z))
ad= *_i32(a,uint32(ac)+16)
ae= *_i32(a,uint32(ad)+4)
c=ae+20
goto a
p:y= *_i32(a,uint32(b))
ab=int32(*_u8(a,uint32(y)+16))
z=y+8
A=ab
goto q
}
func Fn13970(m*base.Module,l0 int32,l1 int32){a:=m.M
var P,g,Q,R,S,T,U,V,W,X,u,C,v,o,k,p int32
var D,E,Y,q,l,r,Z,aa,ab,ac,d,f,c,ad,ae,af int32
var ag,ah,s,ai,aj,ak,al,w,h,am,b,e,i,F,an,ao int32
var G,H,I,x,J,K,ap,y,z,A,B,aq,j,n,L,t int32
var ar int32
var N,O,as,at,au,av int64
P=m.G0
g=P-128
m.G0=g
Q= *_i32(a,uint32(l0)+28)
if Q!=0{goto j
}
S=Fn13254(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=S
U=Fn13957(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto k
}
u= *(*int32)(unsafe.Add(a,_consts[66]))
if u==0{goto b
}
C= *_i32(a,uint32(u))
if C==0{goto l
}
v=C
o=u
k=g
p=128
m:D=61
E=Fn37989(m,v,D)
a=m.M
Y=int32(*_u8(a,uint32(E)))
if Y==D{goto n
}
q=0
o:if q==0{j=k
n=p
goto d
}
l=q-v
N=base.I64_extend_i32_s(l)
if uint64(N)<uint64(base.I64_extend_i32_u(p)){d=k
f=p
goto g
}
r=l- -64
if k==g{goto p
}
ab=Fn11463(m,k,r)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d=ab
f=r
g:c= *_i32(a,uint32(o))
if uint32(l)<6{goto c
}
ad=int32(*_u8(a,uint32(c)))
if ad!=72{goto c
}
ae=int32(*_u8(a,uint32(c)+1))
if ae!=84{goto c
}
af=int32(*_u8(a,uint32(c)+2))
if af!=84{goto c
}
ag=int32(*_u8(a,uint32(c)+3))
if ag!=80{goto c
}
ah=int32(*_u8(a,uint32(c)+4))
if ah!=95{goto c
}
O=N-5
if uint64(O)<uint64(base.I64_extend_i32_u(f)){w=f
h=d
goto h
}
s=l+59
if d==g{goto q
}
ak=Fn11463(m,d,s)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
w=s
h=ak
h:am=int32(*_u8(a,uint32(c)+5))
*_u8(a,uint32(h))=uint8(am)
b=h+1
e=c+6
e:i=int32(*_u8(a,uint32(e)))
if i!=95{goto r
}
ao=45
*_u8(a,uint32(b))=uint8(ao)
G=1
H=e+G
I=b+G
x=int32(*_u8(a,uint32(e)+1))
if x==0{b=I
e=H
goto e
}
if x==61{b=I
e=H
goto e
}
*_u8(a,uint32(b)+1)=uint8(x)
J=2
b=b+J
e=e+J
goto e
b:m.G0=g+128
return
j:Fn11501(m)
a=m.M
R=m.ExcPending
if R==0{goto b
}
a:return
k:W= *(*int32)(unsafe.Add(a,_consts[67]))
Fn13968(m,W,10056,l1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
i:if t==g{goto b
}
if t==0{goto b
}
Fn11415(m,t)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
l:t=g
goto i
s:t=j
goto i
d:L= *_i32(a,uint32(o)+4)
if L!=0{v=L
o=o+4
k=j
p=n
goto m
}
goto s
n:q=E
goto o
p:Z=Fn11462(m,r)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
d=Z
f=r
goto g
f:Fn11555(m,l1,A,B,q+1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
j=y
n=z
goto d
c:switch l-12{case 0:goto t
default:j=d
n=f
goto d
case 2:goto u
}
q:ai=Fn11462(m,s)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
w=s
h=ai
goto h
v:K=e+1
if uint32((i-65)&255)<=25{goto w
}
*_u8(a,uint32(b))=uint8(i)
b=b+1
e=K
goto e
r:if i!=61{goto x
}
F=0
y:if F!=0{goto v
}
an=0
*_u8(a,uint32(b))=uint8(an)
y=h
z=w
A=h
B=base.I32_wrap_i64(O)
goto f
x:F=i
goto y
w:ap=i|32
*_u8(a,uint32(b))=uint8(ap)
b=b+1
e=K
goto e
u:au= *_i64(a,uint32(c))
av= *_i64(a,uint32(c+6))
if au^6869201391320977219|(av^5211869070270160724)!=0{j=d
n=f
goto d
}
y=d
z=f
A=8826541
B=14
goto f
t:as= *_i64(a,uint32(c))
at=int64(*_u32(a,uint32(c+8)))
if as^6869201391320977219|(at^1162893652)!=0{j=d
n=f
goto d
}
y=d
z=f
A=8924402
B=12
goto f
}
func Fn14284(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,b,c,q,r,e,s,I,t,u,f,g,J,K,L,h int32
var v,w,N,x,i,y,z,O,P,Q,R,S,T,A,U,B int32
var V,d,j,k,W,l,n,X,C,o,Y,Z,D,aa,E,p int32
var F,ab,ac,G,ad,ae,af,ag,ah,ai,aj,ak,al,am,an int32
_=I
H=m.G0
b=H-16
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[68]))
if c==0{goto c
}
q= *_i32(a,uint32(c))
if q==0{goto c
}
r=q
e=c+4
f:Fn38023(m,r)
a=m.M
s= *_i32(a,uint32(e))
if s!=0{r=s
e=e+4
goto f
}
c:Fn38023(m,c)
a=m.M
*(*int32)(unsafe.Add(a,_consts[69]))=l1
*(*int32)(unsafe.Add(a,_consts[68]))=l0
I=28158600
t=0
*(*int32)(unsafe.Add(a,_consts[70]))=t
if l1<=t{goto g
}
u=l1
f=l0+4
h:g= *_i32(a,uint32(f))
J=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if J==1{goto i
}
h=0
j:if h!=0{goto k
}
v=g
l:w=Fn14282(m,v,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[70]))
if x<w{goto m
}
i=x
n: *(*int32)(unsafe.Add(a,_consts[70]))=i
y=u-1
if y!=0{u=y
f=f+4
goto h
}
z=i+2
o: *(*int32)(unsafe.Add(a,_consts[70]))=z
O=int32(*(*uint8)(unsafe.Add(a,_consts[72])))
if O!=0{goto d
}
P=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
if P&1==0{goto d
}
Q=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if Q&1==0{goto p
}
d:R=0
*(*uint8)(unsafe.Add(a,_consts[74]))=uint8(R)
Fn14240(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
p:T=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if T!=1{goto b
}
A= *(*int32)(unsafe.Add(a,_consts[76]))
U= *(*int32)(unsafe.Add(a,_consts[77]))
if A<U{goto b
}
B=1
*(*uint8)(unsafe.Add(a,_consts[73]))=uint8(B)
V= *(*int32)(unsafe.Add(a,_consts[78]))
d=A-V+B
j=0
k= *(*int32)(unsafe.Add(a,_consts[79]))
if k==j{o=j
goto e
}
W= *(*int32)(unsafe.Add(a,_consts[80]))
l=W
n=j
q:X= *_i32(a,uint32(l))
if d<=X{o=n
goto e
}
C=n+1
if k!=C{l=l+20
n=C
goto q
}
o=k
e:Fn14242(m,9269939)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[81]))=d
*(*int32)(unsafe.Add(a,_consts[82]))=d
Z= *(*int32)(unsafe.Add(a,_consts[76]))
D=Z+1
aa= *(*int32)(unsafe.Add(a,_consts[78]))
E=aa+d
if D<E{goto r
}
p=E
s: *(*int32)(unsafe.Add(a,_consts[77]))=p
F=0
*(*uint8)(unsafe.Add(a,_consts[83]))=uint8(F)
*(*int32)(unsafe.Add(a,_consts[84]))=F
Fn14244(m,28158292,o,p)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *(*int32)(unsafe.Add(a,_consts[77]))
G= *(*int32)(unsafe.Add(a,_consts[76]))
if ac!=G+1{goto b
}
ad= *(*int32)(unsafe.Add(a,_consts[85]))
Fn14245(m,G,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b:af=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if af==1{goto t
}
u:Fn14242(m,9843598)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=0
*(*uint8)(unsafe.Add(a,_consts[73]))=uint8(ak)
if 99<l1{goto v
}
am= *(*int32)(unsafe.Add(a,_consts[78]))
*(*int32)(unsafe.Add(a,_consts[86]))=am-1
*(*int32)(unsafe.Add(a,_consts[87]))=0
Fn14265(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
w:m.G0=b+16
return
g:z=2
goto o
i:K=Fn37997(m,g)
a=m.M
L=Fn37984(m,g,47,K+1)
a=m.M
h=L
goto j
k:v=h+1
goto l
a:return
m:i=w
goto n
r:p=D
goto s
t:ag= *(*int32)(unsafe.Add(a,_consts[76]))
ah= *(*int32)(unsafe.Add(a,_consts[85]))
Fn14245(m,ag,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto u
v: *_i32(a,uint32(b))=l1
Fn14243(m,9525957,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[88]))=8
goto w
}
func Fn14558(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var E,aj,ak,al,am,F,an,b,c,d,q,ao,G,ap,aq,ar int32
var H,as,I,at,au,av,aw,r,s,J,t,u,K,L,v,N int32
var O,P,Q,R,ax,S,n,T,ay,U,j,az,w,V,aA,x int32
var i,W,o,aB,y,k,aC,aD,aE,z,aF,aG,A,l,aH,aI int32
var X,aJ,aK,aL,Y,B,Z,aa,ab,ac,ad,ae,aM,g,h,C int32
var p,D,af,ag,aN,ah,aO,aP,aQ,aR,aS,e,f,ai,aT,aU int32
E=0
aj=m.G0
ak=m.G4
if aj-ak<65536{goto r
}
al=m.G0
m.G0=al-32
am= *_i32(a,uint32(l0)+68)
F=Fn14735(m,l0,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if F==0{goto g
}
b=F
c=E
d=E
s:q= *_i32(a,uint32(b)+28)
ao= *_i32(a,uint32(l1)+28)
if q==ao{goto t
}
if q==0{goto l
}
aq= *_i32(a,uint32(q))
if aq!=48{goto l
}
ar= *_i32(a,uint32(b)+44)
H=ar
u:if H==5{goto h
}
l:if b==0{goto v
}
as= *_i32(a,uint32(b)+44)
I=base.B2i32(as==4)
w:if I!=0{goto x
}
aw= *_i32(a,uint32(b)+44)
if aw!=3{goto i
}
r= *_i32(a,uint32(b)+32)
if r==0{goto i
}
s=int32(*_u8(a,uint32(r)))
J=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if s==J{goto y
}
O=s
P=J
z:if base.I32_extend8_s(P)<base.I32_extend8_s(O){goto A
}
Q= -1
B:R=Q
C:if R!=0{goto i
}
Fn14607(m,l0,l1,b,638,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if l0==0{goto j
}
S= *_i32(a,uint32(l0)+12)
if S==0{goto j
}
n=S
D:T= *_i32(a,uint32(n)+28)
if T==0{goto m
}
ay= *_i32(a,uint32(T))
if ay!=48{goto m
}
j=n
E:az= *_i32(a,uint32(j)+4)
*_i32(a,uint32(b)+4)=az
*_i32(a,uint32(j)+4)=b
*_i32(a,uint32(b)+8)=j
w= *_i32(a,uint32(j))
*_i32(a,uint32(b))=w
V= *_i32(a,uint32(b)+4)
if V!=0{goto F
}
G:aA= *_i32(a,uint32(w)+12)
if aA!=j{e=c
f=d
goto b
}
*_i32(a,uint32(w)+12)=b
e=c
f=d
b:ai=Fn14735(m,l0,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if ai!=0{b=ai
c=e
d=f
goto s
}
g:aU=m.G0
m.G0=aU+32
return
r:base.Wasm_trap_unreachable()
for{}
a:return
h:Fn14607(m,l0,l1,b,565,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn14716(m,l0,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
e=c
f=d
goto b
t:G= *_i32(a,uint32(b)+44)
if G!=6{H=G
goto u
}
Fn14716(m,l0,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l1)+56)=1
goto g
c:aQ= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(aQ)+12)=1
goto g
v:I=0
goto w
x:at= *_i32(a,uint32(l0)+308)
if at!=0{goto c
}
au= *_i32(a,uint32(l0)+96)
if au==1{goto c
}
Fn14607(m,l0,l1,b,638,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto c
i:x= *_i32(a,uint32(b)+44)
if 13<uint32(x){goto e
}
if int32(1)<<(uint(x)%32)&7948==0{goto H
}
*_i32(a,uint32(b))=l1
y= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=y
if y==0{goto n
}
*_i32(a,uint32(y)+8)=b
o: *_i32(a,uint32(l1)+16)=b
I:l=1
d:if l!=0{e=c
f=d
goto b
}
aH= *_i32(a,uint32(b)+44)
if aH==1{goto J
}
X= *_i32(a,uint32(b)+28)
if X==0{goto h
}
aJ=int32(*_u8(a,uint32(X)+16))
if aJ&4==0{goto K
}
if b==0{goto L
}
Y= *_i32(a,uint32(b)+44)
if Y==5{goto M
}
B=base.B2i32(Y==7)
p:if B==0{goto h
}
Z= *_i32(a,uint32(b)+28)
if Z==0{g=c
h=d
goto f
}
aa= *_i32(a,uint32(Z))
if aa!=9{goto N
}
ac=d+1
if d<=0{g=c
h=ac
goto f
}
ad=c
ae=ac
O:Fn14607(m,l0,l1,b,639,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
g=ad
h=ae
f: *_i32(a,uint32(b))=l1
C= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=C
if C!=0{goto P
}
*_i32(a,uint32(l1)+12)=b
Q: *_i32(a,uint32(l1)+16)=b
p= *_i32(a,uint32(b)+28)
if p==0{e=g
f=h
goto b
}
D= *_i32(a,uint32(l0)+68)
af= *_i32(a,uint32(p)+16)
if af&1!=0{goto R
}
if af&16!=0{goto k
}
*_i32(a,uint32(D)+16)=0
k:ah= *_i32(a,uint32(p)+20)
if ah==0{e=g
f=h
goto b
}
aO= *_i32(a,uint32(b)+44)
if aO==7{e=g
f=h
goto b
}
*_i32(a,uint32(D)+72)=b
m.T0[ah].(func(*base.Module,int32,int32,int32))(m,l0,b,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
e=g
f=h
goto b
y:t=r+1
u=8515741
K=s
S:if K==0{goto T
}
L=int32(*_u8(a,uint32(u)))
v=int32(*_u8(a,uint32(t)))
N=1
if v==L{t=t+N
u=u+N
K=v
goto S
}
O=v
P=L
goto z
T:R=0
goto C
A:Q=1
goto B
j:j=0
goto E
m:U= *_i32(a,uint32(n)+8)
if U!=0{n=U
goto D
}
goto j
F: *_i32(a,uint32(V)+8)=b
goto G
q: *_i32(a,uint32(b))=i
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=o
*_i32(a,uint32(i)+12)=b
goto I
U: *_i32(a,uint32(i)+16)=b
goto q
n: *_i32(a,uint32(l1)+12)=b
goto o
e:k=0
aC= *_i32(a,uint32(b)+28)
if aC==k{l=k
goto d
}
aD=Fn14580(m,b)
a=m.M
if aD==0{l=k
goto d
}
aE=Fn14583(m,b)
a=m.M
if aE==0{l=k
goto d
}
z= *_i32(a,uint32(b)+28)
if z!=0{goto V
}
W:aG=int32(*_u8(a,uint32(z)+9))
if aG&224==0{l=k
goto d
}
*_i32(a,uint32(b))=l1
A= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=A
if A==0{goto n
}
*_i32(a,uint32(A)+8)=b
goto o
H:if x!=13{goto e
}
i=l1
X:if i==0{goto e
}
W= *_i32(a,uint32(i))
if W!=0{i=W
goto X
}
o= *_i32(a,uint32(i)+12)
if o==0{goto U
}
aB= *_i32(a,uint32(o)+44)
if aB==13{goto e
}
*_i32(a,uint32(o)+4)=b
goto q
V:aF= *_i32(a,uint32(z))
if aF!=0{l=k
goto d
}
goto W
J:Fn14559(m,l0,l1,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
e=c
f=d
goto b
K:aK= *_i32(a,uint32(am)+28)
if aK==0{goto c
}
Fn14607(m,l0,l1,b,638,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto c
L:B=0
goto p
M:B=1
goto p
N:if aa!=114{g=c
h=d
goto f
}
ab=c+1
if 0<c{ad=ab
ae=d
goto O
}
g=ab
h=d
goto f
P: *_i32(a,uint32(C)+8)=b
goto Q
R:ag=0
*_i32(a,uint32(D)+8)=ag
aN= *_i32(a,uint32(p)+20)
if aN==ag{e=g
f=h
goto b
}
goto k
goto k
}
func Fn16210(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,D,E,d,F,l,G,q,H,I,r,s,t,J,u,v int32
var p,w,x,i,f,K,L,y,N,b,O,n,P,Q,R,S int32
var z,j,g,T,U,A,V,c,W,o,X,Y,Z,e,aa,ab int32
var ac int32
var h,k int64
var B float64
C=m.G0
D=m.G4
if C-D<65536{goto f
}
E=m.G0
d=E-48
m.G0=d
if l0==0{goto c
}
if l1!=1{goto g
}
l= *_i32(a,uint32(l0)+20)
if l<=0{goto h
}
q= *_i32(a,uint32(l0)+16)
if q==0{goto i
}
H= *_i32(a,uint32(q))
switch H-1{case 0,8:goto j
default:}
i: *_i32(a,uint32(d)+16)=8922361
Fn16140(m,l0,11,9742251,d+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c:m.G0=d+48
return
f:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(d)+32)=8536904
Fn16140(m,l0,12,9742251,d+32)
a=m.M
F=m.ExcPending
if F==0{goto c
}
a:return
h: *_i32(a,uint32(d))=8648501
Fn16140(m,l0,23,9742251,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto c
j:r=1
s=l-r
*_i32(a,uint32(l0)+20)=s
t= *_i32(a,uint32(l0)+28)
if l!=r{goto k
}
u=0
l: *_i32(a,uint32(l0)+16)=u
v=t+s<<2
p= *_i32(a,uint32(v))
*_i32(a,uint32(v))=0
if p!=0{goto m
}
n:x= *_i32(a,uint32(l0)+12)
if x==0{goto d
}
i= *_i32(a,uint32(x)+200)
if i==0{goto d
}
f= *_i32(a,uint32(i)+4)
if f==0{goto d
}
*_i64(a,uint32(f)+16)=0
*_i32(a,uint32(f))=3
K= *_i32(a,uint32(f)+24)
*_i32(a,uint32(i)+4)=K
*_i32(a,uint32(f)+24)=0
L= *_i32(a,uint32(i)+16)
*_i32(a,uint32(i)+16)=L-1
e=f
b:Fn16145(m,l0,e)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l0)+12)
Fn16146(m,ab,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
k:J= *_i32(a,uint32(t+l<<2-8))
u=J
goto l
o:S= *_i32(a,uint32(w))
B=base.F64_convert_i32_s(S)
z= *_i32(a,uint32(l0)+12)
if z==0{goto e
}
j= *_i32(a,uint32(z)+200)
if j==0{goto e
}
g= *_i32(a,uint32(j)+4)
if g==0{goto e
}
*_f64(a,uint32(g)+16)=B
*_i32(a,uint32(g))=3
T= *_i32(a,uint32(g)+24)
*_i32(a,uint32(j)+4)=T
*_i32(a,uint32(g)+24)=0
U= *_i32(a,uint32(j)+16)
*_i32(a,uint32(j)+16)=U-1
e=g
goto b
m:w= *_i32(a,uint32(p)+4)
if w!=0{goto o
}
goto n
d:y=0
N= *(*int32)(unsafe.Add(a,_consts[90]))
b=m.T0[N].(func(*base.Module,int32)int32)(m,48)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if b!=0{goto p
}
*_i32(a,uint32(l0)+8)=15
n= *_i32(a,uint32(l0)+12)
if n==0{e=y
goto b
}
P= *_i32(a,uint32(n)+132)
Q= *_i32(a,uint32(n)+128)
Fn15147(m,P,0,Q,12,n+136)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e=y
goto b
p:h=0
*_i64(a,uint32(b))=h
*_i64(a,uint32(b)+40)=h
*_i64(a,uint32(b)+32)=h
*_i64(a,uint32(b)+24)=h
*_i64(a,uint32(b)+16)=h
*_i64(a,uint32(b)+8)=h
*_i32(a,uint32(b))=3
e=b
goto b
e:A=0
V= *(*int32)(unsafe.Add(a,_consts[90]))
c=m.T0[V].(func(*base.Module,int32)int32)(m,48)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if c!=0{goto q
}
*_i32(a,uint32(l0)+8)=15
o= *_i32(a,uint32(l0)+12)
if o==0{e=A
goto b
}
X= *_i32(a,uint32(o)+132)
Y= *_i32(a,uint32(o)+128)
Fn15147(m,X,0,Y,12,o+136)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
e=A
goto b
q:k=0
*_i64(a,uint32(c))=k
*_i64(a,uint32(c)+40)=k
*_i64(a,uint32(c)+32)=k
*_i64(a,uint32(c)+24)=k
*_i64(a,uint32(c)+8)=k
*_f64(a,uint32(c)+16)=B
*_i32(a,uint32(c))=3
e=c
goto b
}
func Fn17557(m*base.Module,l0 int32)int32{a:=m.M
var e,H,b,c,f,I,J,K,L,N,O,P,k,h,l,n int32
var o,p,q,r,s,t,u,i,v,w,x,Q,R,S,T,d int32
var U,V,W,X,y,z,Y,Z,A,aa,ab,ac,ad,ae,B,af int32
var ag,ah,C,ai,D,aj,ak,al,am,an,E,ao,ap,aq,ar,as int32
var F,at,G,au,av,aw,ax,ay,az,aA,j,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,aL,aM,aN,g int32
_,_,_=af,aE,aM
e=0
H=m.G0
b=H-144
m.G0=b
c= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b)+60)=e
*_i32(a,uint32(b)+56)=e
f= *_i32(a,uint32(l0)+44)
I= *_i32(a,uint32(l0)+8)
J= *_i32(a,uint32(I))
K=Fn19064(m,b,50,J,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K<=0{g=e
goto c
}
N= *_i32(a,uint32(l0)+32)
O=Fn18591(m,N,b- -64,80)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=2{goto e
}
k=1431192645
h= *_i32(a,uint32(b)+64)
l=8
n=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(l)%32))^base.I32_rotr(h,l)
if n==k{goto f
}
s=k
t=n
g:if uint32(t)<uint32(s){goto h
}
u=1
i:i=u
j:if i!=0{goto k
}
v=0
l:w=v
x=base.B2i32(i!=0)
m:Q= *_i32(a,uint32(l0)+48)
if Q!=0{goto d
}
R= *_i32(a,uint32(l0)+12)
S=Fn19807(m,R,52,-1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if 0<=S{goto d
}
d=Fn19912(m,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if d==0{goto n
}
V= *_i32(a,uint32(d)+4)
W=Fn17545(m,l0,52,V,d,-1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<W{goto o
}
y=809
z=524334
p:Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9132289,y,8931539)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
A=0
Fn17930(m,46,z,A,A)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17489(m,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b:aK= *_i32(a,uint32(b)+56)
Fn18829(m,aK,9132289,1269)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=Fn17982(m,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
g=0
c:m.G0=b+144
return g
a:return 0
e:w=b
x=1
goto m
f:o=17920
p=int32(*_u16(a,uint32(b)+68))
q=8
r=(p<<(uint(q)%32)|int32(uint32(p)>>(uint(q)%32)))&65535
if r==o{i=0
goto j
}
s=o
t=r
goto g
h:u= -1
goto i
k:v=b
goto l
d:ad=Fn17547(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto b
}
B= *_i32(a,uint32(l0)+40)
if B!=0{goto q
}
af=Fn17982(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if f==0{goto r
}
ah= *_i32(a,uint32(f))
C=ah
s:if f==0{goto t
}
ai= *_i32(a,uint32(f)+4)
D=ai
u:aj= *_i32(a,uint32(l0)+32)
ak=Fn18447(m,c,b+60,w,C,D,aj,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak<=0{goto b
}
am= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=am|1024
an= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l0)+40)=an
v:if x==0{goto w
}
as= *_i32(a,uint32(l0)+12)
F=Fn17089(m,as,b+56,24145124)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if F<0{goto b
}
G= *_i32(a,uint32(b)+56)
if G==0{goto b
}
au=Fn18452(m,c,G,F)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au<=0{goto b
}
aw=Fn18454(m,c,0,b- -64)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw<=0{goto b
}
ay= *_i32(a,uint32(b)+56)
Fn18829(m,ay,9132289,1255)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b)+64)
j=Fn18826(m,aA,9132289,1256)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(b)+56)=j
if j==0{goto b
}
aC=Fn18454(m,c,j,b- -64)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC<=0{goto b
}
aE=Fn17982(m,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(l0)+20)
aH= *_i32(a,uint32(b)+56)
aI= *_i32(a,uint32(b)+64)
Fn17053(m,aG,aH,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
g=1
goto c
o:Fn17489(m,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto d
n:y=802
z=524299
goto p
q: *_i32(a,uint32(b)+60)=B
goto v
r:C=0
goto s
t:D=0
goto u
w:E=0
ao= *_i32(a,uint32(l0)+20)
ap= *_i32(a,uint32(l0)+12)
aq=Fn17550(m,24145124,E,E,ao,ap,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if 0<aq{g=1
goto c
}
goto b
goto b
}
func Fn17689(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,C,D,E,F,G,H,I,J,K,L,N,O,P,Q,R int32
var r,S,T,h,U,e,V,b,W,X,Y,s,Z,aa,ab,ac int32
var ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as int32
var at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI int32
var aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY int32
var aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be int32
var bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu int32
var bv,c,t,bw,u,i,bx,f,v,g,j,k,w,x,by,bz int32
var l,n,o,y,bA,bB,p,bC,bD,z,A,B,q,bE int32
d=0
C=m.G0
D=m.G4
if C-D<65536{goto g
}
E=m.G0
m.G0=E-32
F= *_i32(a,uint32(l1)+16)
G= *_i32(a,uint32(F)+4)
if G==0{goto h
}
J= *_i32(a,uint32(l2)+16)
K= *_i32(a,uint32(J)+4)
if K==0{goto i
}
Fn17286(m,l4)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
h=Fn17288(m,l4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
e=Fn17288(m,l4)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b=Fn17288(m,l4)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if b==0{goto j
}
aa= *_i32(a,uint32(l1)+16)
ab= *_i32(a,uint32(l2)+16)
ac= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(ac)+128)
ae=m.T0[ad].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,h,aa,ab,l4)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{c=d
goto b
}
ag= *_i32(a,uint32(l3)+8)
ah= *_i32(a,uint32(l1)+16)
ai= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(ai)+128)
ak=m.T0[aj].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,ag,ah,l4)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{c=d
goto b
}
am= *_i32(a,uint32(l1)+8)
an=Fn17652(m,e,am,e)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{c=d
goto b
}
ap= *_i32(a,uint32(l3)+8)
aq= *_i32(a,uint32(l2)+16)
ar= *_i32(a,uint32(l0))
as= *_i32(a,uint32(ar)+128)
at=m.T0[as].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,b,ap,aq,l4)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{c=d
goto b
}
av= *_i32(a,uint32(l1)+16)
aw= *_i32(a,uint32(l1)+8)
ax= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(ax)+128)
az=m.T0[ay].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,av,aw,b,l4)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{c=d
goto b
}
aB= *_i32(a,uint32(l2)+8)
aC=Fn17652(m,b,b,aB)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==0{c=d
goto b
}
aE= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(aE)+128)
aG=m.T0[aF].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,e,b,l4)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{c=d
goto b
}
aI= *_i32(a,uint32(l3)+8)
aJ= *_i32(a,uint32(l0))
aK= *_i32(a,uint32(aJ)+132)
aL=m.T0[aK].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,aI,l4)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{c=d
goto b
}
aN= *_i32(a,uint32(l3)+12)
aO=Fn17652(m,b,aN,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{c=d
goto b
}
aQ= *_i32(a,uint32(l0))
aR= *_i32(a,uint32(aQ)+128)
aS=m.T0[aR].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,b,b,h,l4)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{c=d
goto b
}
aU=Fn17652(m,e,b,e)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{c=d
goto b
}
aW= *_i32(a,uint32(l3)+8)
aX= *_i32(a,uint32(l0))
aY= *_i32(a,uint32(aX)+128)
aZ=m.T0[aY].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,b,aW,h,l4)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{c=d
goto b
}
a1= *_i32(a,uint32(l0))
a2= *_i32(a,uint32(a1)+140)
a3=m.T0[a2].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,b,l4)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3==0{c=d
goto b
}
a5= *_i32(a,uint32(l0))
a6= *_i32(a,uint32(a5)+128)
a7=m.T0[a6].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,e,b,l4)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7==0{c=d
goto b
}
a9= *_i32(a,uint32(l1)+8)
ba= *_i32(a,uint32(l1)+16)
bb= *_i32(a,uint32(l0))
bc= *_i32(a,uint32(bb)+128)
bd=m.T0[bc].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,a9,ba,b,l4)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd==0{c=d
goto b
}
bf= *_i32(a,uint32(l3)+8)
bg= *_i32(a,uint32(l1)+8)
bh=Fn17652(m,b,bf,bg)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh==0{c=d
goto b
}
bj= *_i32(a,uint32(l0))
bk= *_i32(a,uint32(bj)+128)
bl=m.T0[bk].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,b,b,e,l4)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{c=d
goto b
}
bn= *_i32(a,uint32(l1)+12)
bo= *_i32(a,uint32(l3)+12)
bp=Fn17652(m,bn,bo,b)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp==0{c=d
goto b
}
br= *_i32(a,uint32(l1)+16)
bs=Fn17316(m,br,1)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{c=d
goto b
}
*_i32(a,uint32(l1)+20)=1
bu= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(bu)+12)=0
bv= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(bv)+12)=0
c=1
b:if l4!=0{goto k
}
c:B=c
l:q=B
d:bE=m.G0
m.G0=bE+32
return q
g:base.Wasm_trap_unreachable()
for{}
h:H=Fn17773(m,l0,l1)
a=m.M
I=m.ExcPending
if I==0{q=H
goto d
}
a:return 0
i:L=Fn17760(m,l1,l3)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto m
}
n:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9127586,813,8454704)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
r=0
Fn17930(m,16,524304,r,r)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
q=0
goto d
m:O=Fn17780(m,l0,l1,l4)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{B=1
goto l
}
goto n
j:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9127586,824,8454704)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
s=0
Fn17930(m,16,524291,s,s)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c=d
goto b
k:t= *_i32(a,uint32(l4)+36)
if t!=0{goto o
}
bw= *_i32(a,uint32(l4)+24)
u=bw-1
*_i32(a,uint32(l4)+24)=u
i= *_i32(a,uint32(l4)+32)
bx= *_i32(a,uint32(l4)+20)
f= *_i32(a,uint32(bx+u<<2))
if uint32(i)<=uint32(f){goto e
}
v= *_i32(a,uint32(l4)+12)
g=i-f
*_i32(a,uint32(l4)+12)=v-g
j=1
k=(v-j)&15
if g&j==0{l=g
n=k
goto f
}
w=1
x=g-w
if k!=0{l=x
n=k-w
goto f
}
by= *_i32(a,uint32(l4)+4)
bz= *_i32(a,uint32(by)+320)
*_i32(a,uint32(l4)+4)=bz
l=x
n=15
f:if i==f+j{goto e
}
o=n
y=l
p:if o==0{goto q
}
p=o-1
r:if p!=0{goto s
}
bC= *_i32(a,uint32(l4)+4)
bD= *_i32(a,uint32(bC)+320)
*_i32(a,uint32(l4)+4)=bD
z=15
t:A=y-2
if A!=0{o=z
y=A
goto p
}
e: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=f
goto c
o: *_i32(a,uint32(l4)+36)=t-1
goto c
q:bA= *_i32(a,uint32(l4)+4)
bB= *_i32(a,uint32(bA)+320)
*_i32(a,uint32(l4)+4)=bB
p=15
goto r
s:z=p-1
goto t
}
func Fn17758(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,G,H,l,I,J,K,n,L,N,O,P,o,Q,R,S int32
var T,U,V,p,q,d,W,r,f,s,g,X,Y,t,u,Z int32
var aa,ab,c,v,h,ac,ad,w,x,ae,af,y,z,A,B,ag int32
var ah,ai,aj,C,ak,al,am,an,ao,ap,aq,ar,as,D,at,au int32
var av,i,aw,e,ax,ay,E,j,az,aA,aB,aC,k,b,aD int32
var aE int64
F=m.G0
G=m.G4
if F-G<65536{goto f
}
H=m.G0
m.G0=H-32
l= *_i32(a,uint32(l0))
I= *_i32(a,uint32(l)+20)
if I==0{goto g
}
N= *_i32(a,uint32(l1))
if N!=l{goto h
}
if l0==l1{goto i
}
R= *_i32(a,uint32(l1)+104)
*_i32(a,uint32(l0)+104)=R
S= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=S
T= *_i32(a,uint32(l0)+96)
if T==6{goto j
}
k:p=0
*_i32(a,uint32(l0)+100)=p
q= *_i32(a,uint32(l1)+96)
*_i32(a,uint32(l0)+96)=q
switch q{case 0:r=p
goto c
default:case 6:goto l
}
m:f= *_i32(a,uint32(l0)+92)
s= *_i32(a,uint32(l1)+92)
if s!=0{goto n
}
Fn17373(m,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l0)+92)=0
o:c= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(l1)+4)
if v!=0{goto p
}
if c!=0{goto q
}
r: *_i32(a,uint32(l0)+4)=0
s:ai= *_i32(a,uint32(l1))
aj=int32(*_u8(a,uint32(ai)))
if aj&2==0{goto t
}
u:aE= *_i64(a,uint32(l1)+20)
*_i64(a,uint32(l0)+20)=aE
as= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0)+28)=as
D= *_i32(a,uint32(l0)+32)
at= *_i32(a,uint32(l1)+32)
if at!=0{goto v
}
Fn18829(m,D,9134136,263)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
E=0
*_i32(a,uint32(l0)+32)=E
j=E
d: *_i32(a,uint32(l0)+36)=j
az= *_i32(a,uint32(l0))
aA= *_i32(a,uint32(az)+20)
aB=m.T0[aA].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
k=aB
e:b=k
b:aD=m.G0
m.G0=aD+32
return b
f:base.Wasm_trap_unreachable()
for{}
g:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9134136,165,8406069)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
n=0
Fn17930(m,16,786689,n,n)
a=m.M
L=m.ExcPending
if L==0{b=0
goto b
}
a:return 0
h:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9134136,169,8406069)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
o=0
Fn17930(m,16,101,o,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b=0
goto b
i:b=1
goto b
j:U= *_i32(a,uint32(l0)+100)
Fn17789(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto k
c: *_i32(a,uint32(l0)+100)=r
goto m
l:d= *_i32(a,uint32(l1)+100)
if d!=0{goto w
}
x:r=d
goto c
w:W= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+24)=W+1
goto x
n:if f==0{goto y
}
t=f
u=s
z:Z=Fn17375(m,t,u)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{goto o
}
b=0
goto b
y:g=Fn17372(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l0)+92)=g
if g!=0{Y= *_i32(a,uint32(l1)+92)
t=g
u=Y
goto z
}
b=0
goto b
p:if c==0{goto A
}
w=c
x=v
B:ae=Fn17760(m,w,x)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{goto s
}
b=0
goto b
A:h=Fn17759(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l0)+4)=h
if h!=0{ad= *_i32(a,uint32(l1)+4)
w=h
x=ad
goto B
}
b=0
goto b
q:y= *_i32(a,uint32(c))
z= *_i32(a,uint32(y)+52)
if z==0{goto C
}
B=z
D:m.T0[B].(func(*base.Module,int32))(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
E:Fn18831(m,c,24,9134136,793)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto r
C:A= *_i32(a,uint32(y)+48)
if A==0{goto E
}
B=A
goto D
t:C=0
ak= *_i32(a,uint32(l0)+8)
al= *_i32(a,uint32(l1)+8)
am=Fn17312(m,ak,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{k=C
goto e
}
ao= *_i32(a,uint32(l0)+12)
ap= *_i32(a,uint32(l1)+12)
aq=Fn17312(m,ao,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{k=C
goto e
}
goto u
v:Fn18829(m,D,9134136,256)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(l1)+36)
i=Fn18826(m,av,9134136,257)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l0)+32)=i
if i==0{goto F
}
e= *_i32(a,uint32(l1)+36)
if e==0{j=e
goto d
}
ax= *_i32(a,uint32(l1)+32)
base.MemoryCopy(m,i,ax,e)
j=e
goto d
F:b=0
goto b
}
func Fn17882(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,r,s,g,b,t,h,u,i,j,v,w,x,y,z,A int32
var B,k,C,l,n,D,E,F,G,H,I,J,c,K,L,N int32
var O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad int32
var ae,f,af,ag,o,p,ah,ai,aj,ak,al,am,an,ao,ap,q int32
var aq,ar,as,at,e int32
d=0
r= *_i32(a,uint32(l1)+8)
if l2==d{goto e
}
s= *_i32(a,uint32(l2)+40)
g=s
f:b=Fn18827(m,60,9128999,42)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if b==0{e=d
goto c
}
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b)+20)=1
h=Fn18744(m,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+8)=h
if h==0{goto g
}
*_i32(a,uint32(b)+12)=l1
B= *_i32(a,uint32(l1)+4)
k=Fn19236(m,g,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+16)=k
if k==0{goto h
}
c=r
i:K= *_i32(a,uint32(c))
switch K{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
case 5:goto o
case 6:goto p
default:case 10:goto q
case 11:goto r
case 20:goto s
}
b:c=c+8
goto i
e:g=0
goto f
c:return e
a:return 0
g:i= *_i32(a,uint32(b)+20)
j=1
*_i32(a,uint32(b)+20)=i-j
if j<i{e=d
goto c
}
Fn18829(m,0,9128999,70)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+16)
Fn19245(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b))
Fn18963(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn18829(m,b,9128999,74)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
h:l= *_i32(a,uint32(b)+20)
n=1
*_i32(a,uint32(b)+20)=l-n
if n<l{e=d
goto c
}
D= *_i32(a,uint32(b)+8)
Fn18829(m,D,9128999,70)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+16)
Fn19245(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b))
Fn18963(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn18829(m,b,9128999,74)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return 0
j:ae= *_i32(a,uint32(b)+24)
f=0
af= *_i32(a,uint32(b)+28)
if base.B2i32(ae==f)^base.B2i32(af==f)==f{goto t
}
u:o= *_i32(a,uint32(b)+20)
p=1
*_i32(a,uint32(b)+20)=o-p
if o<=p{goto v
}
w:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9128999,280,8775514)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
q=0
Fn17930(m,60,786696,q,q)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
return 0
s:ac= *_i32(a,uint32(b)+56)
if ac!=0{goto b
}
ad= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+56)=ad
goto b
r:aa= *_i32(a,uint32(b)+52)
if aa!=0{goto b
}
ab= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+52)=ab
goto b
q:Y= *_i32(a,uint32(b)+48)
if Y!=0{goto b
}
Z= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+48)=Z
goto b
p:W= *_i32(a,uint32(b)+44)
if W!=0{goto b
}
X= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+44)=X
goto b
o:U= *_i32(a,uint32(b)+40)
if U!=0{goto b
}
V= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+40)=V
goto b
n:S= *_i32(a,uint32(b)+36)
if S!=0{goto b
}
T= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+36)=T
goto b
m:Q= *_i32(a,uint32(b)+32)
if Q!=0{goto b
}
R= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+32)=R
goto b
l:O= *_i32(a,uint32(b)+28)
if O!=0{goto b
}
P= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+28)=P
goto b
k:L= *_i32(a,uint32(b)+24)
if L!=0{goto b
}
N= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+24)=N
goto b
x:if l2==0{goto d
}
ar=Fn18966(m,l2)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto d
}
Fn17881(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
return 0
t:ag= *_i32(a,uint32(b)+52)
if ag!=0{goto x
}
goto u
v:ah= *_i32(a,uint32(b)+8)
Fn18829(m,ah,9128999,70)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+16)
Fn19245(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(b))
Fn18963(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn18829(m,b,9128999,74)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto w
d: *_i32(a,uint32(b))=l2
e=b
goto c
}
func Fn18314(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var S,z,c,f,T,U,q,V,W,X,Y,Z,A,aa,g,ab int64
var ac,r,ad,ae,af,ag,ah,B,ai,h,aj,ak,s,al,am,an int64
var ao,ap,C,aq,i,ar,as,t,at,au,av,aw,ax,D,ay,j int64
var az,aA,u,aB,aC,aD,aE,aF,E,aG,k,aH,aI,v,aJ,aK int64
var aL,aM,aN,aO,aP,aQ,w,aR,l,F,bu,aS,G,aT,aU,aV int64
var aW,aX,H,bv,aY,I,J,aZ,n,a0,a1,x,a2,a3,a4,a5 int64
var a6,K,a7,o,a8,a9,y,ba,bb,bc,bd,be,bf,bw,d,bg int64
var p,L,e,bh,bx,bi,N,by,bj,O,P,bz,bk,bl,Q,R int64
var bm int64
var bA,b,bn,bo,bp,bq,br,bs,bt int32
S=0
bA=m.G0
b=bA-128
m.G0=b
z= *_i64(a,uint32(l1))
c=base.I64_extend_i32_u(l2)
f=32
T=int64(uint64(c)>>(uint(f)%64))
U=int64(uint64(z)>>(uint(f)%64))
q=4294967295
V=c&q
W=z&q
X=V*W
Y=int64(uint64(X)>>(uint(f)%64))+V*U
Z=W*T+Y&q
*_i64(a,uint32(b)+8)=z*S+S*c+T*U+int64(uint64(Y)>>(uint(f)%64))+int64(uint64(Z)>>(uint(f)%64))
*_i64(a,uint32(b))=X&q|Z<<(uint(f)%64)
bn=b+16
A= *_i64(a,uint32(l1)+32)
aa=0
g=32
ab=int64(uint64(c)>>(uint(g)%64))
ac=int64(uint64(A)>>(uint(g)%64))
r=4294967295
ad=c&r
ae=A&r
af=ad*ae
ag=int64(uint64(af)>>(uint(g)%64))+ad*ac
ah=ae*ab+ag&r
*_i64(a,uint32(bn)+8)=A*aa+aa*c+ab*ac+int64(uint64(ag)>>(uint(g)%64))+int64(uint64(ah)>>(uint(g)%64))
*_i64(a,uint32(bn))=af&r|ah<<(uint(g)%64)
bo=b+32
B= *_i64(a,uint32(l1)+8)
ai=0
h=32
aj=int64(uint64(c)>>(uint(h)%64))
ak=int64(uint64(B)>>(uint(h)%64))
s=4294967295
al=c&s
am=B&s
an=al*am
ao=int64(uint64(an)>>(uint(h)%64))+al*ak
ap=am*aj+ao&s
*_i64(a,uint32(bo)+8)=B*ai+ai*c+aj*ak+int64(uint64(ao)>>(uint(h)%64))+int64(uint64(ap)>>(uint(h)%64))
*_i64(a,uint32(bo))=an&s|ap<<(uint(h)%64)
bp=b+48
C= *_i64(a,uint32(l1)+40)
aq=0
i=32
ar=int64(uint64(c)>>(uint(i)%64))
as=int64(uint64(C)>>(uint(i)%64))
t=4294967295
at=c&t
au=C&t
av=at*au
aw=int64(uint64(av)>>(uint(i)%64))+at*as
ax=au*ar+aw&t
*_i64(a,uint32(bp)+8)=C*aq+aq*c+ar*as+int64(uint64(aw)>>(uint(i)%64))+int64(uint64(ax)>>(uint(i)%64))
*_i64(a,uint32(bp))=av&t|ax<<(uint(i)%64)
bq=b- -64
D= *_i64(a,uint32(l1)+16)
ay=0
j=32
az=int64(uint64(c)>>(uint(j)%64))
aA=int64(uint64(D)>>(uint(j)%64))
u=4294967295
aB=c&u
aC=D&u
aD=aB*aC
aE=int64(uint64(aD)>>(uint(j)%64))+aB*aA
aF=aC*az+aE&u
*_i64(a,uint32(bq)+8)=D*ay+ay*c+az*aA+int64(uint64(aE)>>(uint(j)%64))+int64(uint64(aF)>>(uint(j)%64))
*_i64(a,uint32(bq))=aD&u|aF<<(uint(j)%64)
br=b+80
E= *_i64(a,uint32(l1)+48)
aG=0
k=32
aH=int64(uint64(c)>>(uint(k)%64))
aI=int64(uint64(E)>>(uint(k)%64))
v=4294967295
aJ=c&v
aK=E&v
aL=aJ*aK
aM=int64(uint64(aL)>>(uint(k)%64))+aJ*aI
aN=aK*aH+aM&v
*_i64(a,uint32(br)+8)=E*aG+aG*c+aH*aI+int64(uint64(aM)>>(uint(k)%64))+int64(uint64(aN)>>(uint(k)%64))
*_i64(a,uint32(br))=aL&v|aN<<(uint(k)%64)
aO= *_i64(a,uint32(b)+80)
aP= *_i64(a,uint32(b)+48)
aQ= *_i64(a,uint32(b)+24)
w=8
aR= *_i64(a,uint32(b)+16)
l=56
F=aP+(aQ<<(uint(w)%64)|int64(uint64(aR)>>(uint(l)%64)))
bu= *_i64(a,uint32(b)+56)
aS=base.I64_extend_i32_u(base.B2i32(uint64(F)<uint64(aP)))+(bu+int64(uint64(aQ)>>(uint(l)%64)))
G=aO+(int64(uint64(F)>>(uint(l)%64))|aS<<(uint(w)%64))
aT=72057594037927935
*_i64(a,uint32(l0)+48)=G&aT
aU= *_i64(a,uint32(b)+64)
aV= *_i64(a,uint32(b)+32)
aW= *_i64(a,uint32(b)+8)
aX= *_i64(a,uint32(b))
H=aV+(aW<<(uint(w)%64)|int64(uint64(aX)>>(uint(l)%64)))
bv= *_i64(a,uint32(b)+40)
aY=base.I64_extend_i32_u(base.B2i32(uint64(H)<uint64(aV)))+(bv+int64(uint64(aW)>>(uint(l)%64)))
I=aU+(int64(uint64(H)>>(uint(l)%64))|aY<<(uint(w)%64))
*_i64(a,uint32(l0)+16)=I&aT
bs=b+96
J= *_i64(a,uint32(l1)+24)
aZ=0
n=32
a0=int64(uint64(c)>>(uint(n)%64))
a1=int64(uint64(J)>>(uint(n)%64))
x=4294967295
a2=c&x
a3=J&x
a4=a2*a3
a5=int64(uint64(a4)>>(uint(n)%64))+a2*a1
a6=a3*a0+a5&x
*_i64(a,uint32(bs)+8)=J*aZ+aZ*c+a0*a1+int64(uint64(a5)>>(uint(n)%64))+int64(uint64(a6)>>(uint(n)%64))
*_i64(a,uint32(bs))=a4&x|a6<<(uint(n)%64)
bt=b+112
K= *_i64(a,uint32(l1)+56)
a7=0
o=32
a8=int64(uint64(c)>>(uint(o)%64))
a9=int64(uint64(K)>>(uint(o)%64))
y=4294967295
ba=c&y
bb=K&y
bc=ba*bb
bd=int64(uint64(bc)>>(uint(o)%64))+ba*a9
be=bb*a8+bd&y
*_i64(a,uint32(bt)+8)=K*a7+a7*c+a8*a9+int64(uint64(bd)>>(uint(o)%64))+int64(uint64(be)>>(uint(o)%64))
*_i64(a,uint32(bt))=bc&y|be<<(uint(o)%64)
bf= *_i64(a,uint32(b)+112)
bw= *_i64(a,uint32(b)+88)
d=56
bg=base.I64_extend_i32_u(base.B2i32(uint64(G)<uint64(aO)))+(bw+int64(uint64(aS)>>(uint(d)%64)))
p=8
L=bf+(bg<<(uint(p)%64)|int64(uint64(G)>>(uint(d)%64)))
e=72057594037927935
*_i64(a,uint32(l0)+56)=L&e
bh= *_i64(a,uint32(b)+96)
bx= *_i64(a,uint32(b)+72)
bi=base.I64_extend_i32_u(base.B2i32(uint64(I)<uint64(aU)))+(bx+int64(uint64(aY)>>(uint(d)%64)))
N=bh+(bi<<(uint(p)%64)|int64(uint64(I)>>(uint(d)%64)))
*_i64(a,uint32(l0)+24)=N&e
by= *_i64(a,uint32(b)+120)
bj=base.I64_extend_i32_u(base.B2i32(uint64(L)<uint64(bf)))+(by+int64(uint64(bg)>>(uint(d)%64)))
O=bj<<(uint(p)%64)|int64(uint64(L)>>(uint(d)%64))
P=O+aX&e
*_i64(a,uint32(l0))=P&e
bz= *_i64(a,uint32(b)+104)
bk=base.I64_extend_i32_u(base.B2i32(uint64(N)<uint64(bh)))+(bz+int64(uint64(bi)>>(uint(d)%64)))
bl=bk<<(uint(p)%64)|int64(uint64(N)>>(uint(d)%64))
Q=bl+O
R=Q+aR&e
*_i64(a,uint32(l0)+32)=R&e
bm=int64(uint64(bj)>>(uint(d)%64))
*_i64(a,uint32(l0)+8)=H&e+((bm+base.I64_extend_i32_u(base.B2i32(uint64(P)<uint64(O))))<<(uint(p)%64)|int64(uint64(P)>>(uint(d)%64)))
*_i64(a,uint32(l0)+40)=F&e+((base.I64_extend_i32_u(base.B2i32(uint64(R)<uint64(Q)))+(base.I64_extend_i32_u(base.B2i32(uint64(Q)<uint64(bl)))+(int64(uint64(bk)>>(uint(d)%64))+bm)))<<(uint(p)%64)|int64(uint64(R)>>(uint(d)%64)))
m.G0=b+128
return
}
func Fn18564(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,Q,R,S,c,T,U,B,V,W,C,o,X,D,r,E int32
var Y,s,F,b,g,t,Z,aa,ab,ac,ad,ae,af,ag,G,ah int32
var H,u,ai,p,aj,I,v,ak,al,am,an,J,j,ao,ap,aq int32
var ar,as,at,au,w,av,aw,ax,K,i,ay,az,aA,aB,aC,aD int32
var aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,L,aQ,N,x int32
var aR,q,aS,O,y,aT,aU,aV,aW,P,k,aX,aY,aZ,a0,a1 int32
var a2,a3,a4,a5,a6,a7,a8,f,d,e,z,A,a9,l int32
var n int64
h=0
Q=m.G0
R=m.G4
if Q-R<65536{goto k
}
S=m.G0
c=S-48
m.G0=c
if l0==0{l=h
goto c
}
T= *_i32(a,uint32(l0)+12)
if T==0{goto l
}
B= *_i32(a,uint32(l0)+8)
V= *_i32(a,uint32(B)+144)
if V==0{l=h
goto c
}
W= *_i32(a,uint32(B)+148)
if W==0{l=h
goto c
}
m:if l2!=0{goto n
}
o:o=Fn18623(m,l1,l0,l3)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if o==0{goto p
}
r= *_i32(a,uint32(o)+16)
E=0
*_i32(a,uint32(o)+16)=E
Fn18622(m,o)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
s=0
if r==s{f=E
d=s
e=h
goto b
}
F=s
b=r
g=r
q:t=l0+12
Z= *_i32(a,uint32(t))
if Z!=0{goto r
}
a7=Fn18421(m,l0,b,135)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
f=b
d=a7
e=g
b:if l2==0{A=e
goto d
}
if d!=0{goto s
}
z=0
t:if z==0{A=e
goto d
}
*_i32(a,uint32(l2))=z
A=0
d:Fn18433(m,A)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
l=d
c:m.G0=c+48
return l
k:base.Wasm_trap_unreachable()
for{}
l:U= *_i32(a,uint32(l0)+52)
if U!=0{goto m
}
l=h
goto c
n:C= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=0
if C!=0{F=h
b=C
g=h
goto q
}
goto o
a:return 0
p:D=0
f=D
d=D
e=h
goto b
r:n=0
*_i64(a,uint32(c)+32)=n
*_i64(a,uint32(c)+24)=n
*_i64(a,uint32(c)+16)=n
*_i64(a,uint32(c)+8)=n
*_i64(a,uint32(c))=n
aa= *_i32(a,uint32(l0)+8)
ab= *_i32(a,uint32(aa)+144)
ac=m.T0[ab].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0)+64)
if ac==ae{goto u
}
v:aq= *_i32(a,uint32(l0))
ar=Fn19057(m,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=Fn18436(m,b,ar)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto w
}
w=0
av= *_i32(a,uint32(b)+20)
aw= *_i32(a,uint32(av)+20)
ax=Fn37990(m,aw,8497425)
a=m.M
if ax!=0{goto x
}
*_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=4
*_i32(a,uint32(c)+8)=t
*_i32(a,uint32(c)+4)=7
*_i32(a,uint32(c))=8520368
K=c
y:i=Fn18438(m,b,K)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if i==0{f=b
d=w
e=g
goto b
}
az= *_i32(a,uint32(t))
if i==az{goto e
}
aA= *_i32(a,uint32(b)+108)
aB= *_i32(a,uint32(l0)+8)
aC= *_i32(a,uint32(aB)+148)
aD=m.T0[aC].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,i,aA,l1,l3)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=0{goto e
}
Fn18439(m,b,i)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
f=b
d=w
e=g
goto b
u:af= *_i32(a,uint32(l0)+24)
ag= *_i32(a,uint32(af))
if base.B2i32(ag==1)==0{f=b
d=F
e=g
goto b
}
G=0
ah= *_i32(a,uint32(l0)+60)
H=Fn19452(m,ah)
a=m.M
if G<H{goto z
}
A:j=0
f:if j==0{goto B
}
ao= *_i32(a,uint32(j))
if ao!=0{ap= *_i32(a,uint32(j)+4)
f=b
d=ap
e=g
goto b
}
B:goto v
z:u=G
C:ai= *_i32(a,uint32(l0)+60)
p=Fn19453(m,ai,u)
a=m.M
aj= *_i32(a,uint32(p)+8)
I=135
if aj&I!=I{goto g
}
v= *_i32(a,uint32(p))
if b==v{j=p
goto f
}
ak= *_i32(a,uint32(b)+4)
al= *_i32(a,uint32(v)+4)
if ak!=al{goto g
}
am= *_i32(a,uint32(b)+20)
an= *_i32(a,uint32(v)+20)
if am==an{j=p
goto f
}
g:J=u+1
if H!=J{u=J
goto C
}
goto A
w:f=b
d=0
e=g
goto b
x:K=0
goto y
e:aG= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=aG+1
aH= *_i32(a,uint32(l0)+24)
aI= *_i32(a,uint32(aH))
if aI==1{goto D
}
E:f=b
d=i
e=g
goto b
D:aJ= *_i32(a,uint32(l0)+8)
aK= *_i32(a,uint32(aJ)+144)
aL=m.T0[aK].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(l0)+64)
if aL!=aN{goto F
}
G:Fn18433(m,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
L=0
aQ= *_i32(a,uint32(l0)+60)
N=Fn19452(m,aQ)
a=m.M
if L<N{goto H
}
I:k=0
h:if k==0{goto i
}
aX= *_i32(a,uint32(k))
if aX==0{goto i
}
aY= *_i32(a,uint32(k)+4)
Fn18439(m,b,i)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
f=b
d=aY
e=g
goto b
F:Fn18422(m,l0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto G
i:a0=Fn18423(m,l0,b,i,135)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{goto J
}
a3= *_i32(a,uint32(l0)+8)
a4= *_i32(a,uint32(a3)+144)
a5=m.T0[a4].(func(*base.Module,int32)int32)(m,l0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(l0)+64)=a5
goto E
H:x=L
K:aR= *_i32(a,uint32(l0)+60)
q=Fn19453(m,aR,x)
a=m.M
aS= *_i32(a,uint32(q)+8)
O=135
if aS&O!=O{goto j
}
y= *_i32(a,uint32(q))
if b==y{k=q
goto h
}
aT= *_i32(a,uint32(b)+4)
aU= *_i32(a,uint32(y)+4)
if aT!=aU{goto j
}
aV= *_i32(a,uint32(b)+20)
aW= *_i32(a,uint32(y)+20)
if aV==aW{k=q
goto h
}
j:P=x+1
if N!=P{x=P
goto K
}
goto I
J:Fn18439(m,b,i)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
f=b
d=w
e=g
goto b
s:z=f
goto t
}
func Fn18677(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,d,A,B,o,C,i,D,E,e,F,G,p,H,j,I int32
var J,k,f,K,L,q,N,l,O,P,g,Q,R,r,S,T int32
var U,V,W,X,Y,Z,aa,ab,ac,s,n,ad,ae,af,ag,t int32
var u,v,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,w,as,at int32
var au,av,x,y,z int32
var b,aw,c,ax int64
h=0
d= *_i32(a,uint32(l1))
if d==h{i=h
goto c
}
A= *_i32(a,uint32(d)+16)
if A&2==0{goto d
}
B= *_i32(a,uint32(d)+16)
if B&1!=0{goto d
}
i=d
c:D= *_i32(a,uint32(l0))
Fn17305(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0))=i
e= *_i32(a,uint32(l1)+8)
if e==0{j=h
goto e
}
F= *_i32(a,uint32(e)+16)
if F&2==0{goto f
}
G= *_i32(a,uint32(e)+16)
if G&1!=0{goto f
}
j=e
e:I= *_i32(a,uint32(l0)+8)
Fn17305(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+8)=j
k=0
f= *_i32(a,uint32(l1)+4)
if f==k{l=k
goto g
}
K= *_i32(a,uint32(f)+16)
if K&2==0{goto h
}
L= *_i32(a,uint32(f)+16)
if L&1!=0{goto h
}
l=f
g:O= *_i32(a,uint32(l0)+4)
Fn17305(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l0)+4)=l
g= *_i32(a,uint32(l1)+12)
if g==0{n=k
goto i
}
Q= *_i32(a,uint32(g)+16)
if Q&2==0{goto j
}
R= *_i32(a,uint32(g)+16)
if R&1!=0{goto j
}
n=g
i:ad= *_i32(a,uint32(l0)+12)
Fn17305(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l0)+12)=n
aw= *_i64(a,uint32(l1)+44)
*_i64(a,uint32(l0)+44)=aw
af= *_i32(a,uint32(l0)+16)
Fn18829(m,af,9123177,192)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
t= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+20)=t
u= *_i32(a,uint32(l1)+16)
if u==0{goto l
}
v=Fn18843(m,u,t,9123177,195)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l0)+16)=v
if v!=0{goto k
}
ai= *_i32(a,uint32(l0))
Fn17307(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l0)+4)
Fn17307(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l0)+8)
Fn17307(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l0)+12)
Fn17307(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0)+16)
Fn18829(m,aq,9123177,41)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
c=0
*_i64(a,uint32(l0)+32)=c
*_i64(a,uint32(l0)+24)=c
*_i64(a,uint32(l0)+48)=c
*_i64(a,uint32(l0)+40)=c
*_i64(a,uint32(l0)+16)=c
*_i64(a,uint32(l0)+8)=c
*_i64(a,uint32(l0))=c
w= -1
*_i32(a,uint32(l0)+32)=w
*_i32(a,uint32(l0)+24)=w
m:x=3
y=40
z=0
n: *_i32(a,uint32(l0+y))=x
return z
k:ax= *_i64(a,uint32(l1)+28)
*_i64(a,uint32(l0)+28)=ax
as= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l0)+40)=as
at= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+24)=at
au= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l0)+36)=au
av= *_i32(a,uint32(l1)+52)
x=av
y=52
z=1
goto n
l: *_i32(a,uint32(l0)+16)=0
goto k
b:T= *_i32(a,uint32(l0))
Fn17307(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l0)+4)
Fn17307(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l0)+8)
Fn17307(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l0)+12)
Fn17307(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l0)+16)
Fn18829(m,ab,9123177,41)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b=0
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+48)=b
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
s= -1
*_i32(a,uint32(l0)+32)=s
*_i32(a,uint32(l0)+24)=s
goto m
d:o=Fn17311(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if o==0{goto b
}
i=o
goto c
a:return 0
f:p=Fn17311(m,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if p==0{goto b
}
j=p
goto e
h:q=Fn17311(m,f)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if q==0{goto b
}
l=q
goto g
j:r=Fn17311(m,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if r!=0{n=r
goto i
}
goto b
goto b
}
func Fn19351(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var O,P,b,Q,j,k,R,l,n,S,o,p,T,q,r,U int32
var s,t,V,u,v,W,w,x,X,y,z,Y,Z,aa,ab,A int32
var ac,g,c,ad,e,f,ae,af,ag,ah,i,h,ai,aj,ak,d int32
var B,C,al,D,E,am,F,G,an,H,ao,ap,aq,ar,as,I int32
var J,at,au,K,av,L,aw,ax,N,ay,az,aA int32
var aB,aC,aD,aE int64
_=ag
O= *_i32(a,uint32(l0)+12)
if O!=24343592{goto c
}
P= *_i32(a,uint32(l0)+4)
b=Fn19368(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if b==0{goto c
}
if l1&3==0{goto f
}
j= *_i32(a,uint32(l0)+16)
if j!=0{goto i
}
j:l= *_i32(a,uint32(l0)+20)
if l==0{goto f
}
n=Fn17311(m,l)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+20)=n
if n==0{goto b
}
f:if l1&1!=0{goto k
}
aq= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+8)=aq
ar= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(b)+88)=ar
as= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+64)=as
aD= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(b)+56)=aD
aE= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(b)+48)=aE
g:I= *_i32(a,uint32(l0)+68)
if I==0{goto d
}
J=Fn17136(m,24342612,I)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(b)+68)=J
au= *_i32(a,uint32(l0)+68)
K= *_i32(a,uint32(au)+4)
if K==0{goto d
}
av= *_i32(a,uint32(J)+4)
if av!=0{goto d
}
L=Fn17149(m,K)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(b)+68)
*_i32(a,uint32(ax)+16)=L
if L==0{goto b
}
d:N=76
ay=Fn18787(m,9,b+N,l0+N)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{goto b
}
return b
c:return 0
a:return 0
b:Fn19369(m,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto c
i:k=Fn17311(m,j)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+16)=k
if k==0{goto b
}
goto j
k:o= *_i32(a,uint32(l0)+24)
if o!=0{goto l
}
m:q= *_i32(a,uint32(l0)+28)
if q!=0{goto n
}
o:s= *_i32(a,uint32(l0)+32)
if s!=0{goto p
}
q:u= *_i32(a,uint32(l0)+36)
if u!=0{goto r
}
s:w= *_i32(a,uint32(l0)+40)
if w!=0{goto t
}
u:y= *_i32(a,uint32(l0)+44)
if y!=0{goto v
}
w:Z= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+8)=Z
aa= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(b)+88)=aa
ab= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+64)=ab
aB= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(b)+56)=aB
aC= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(b)+48)=aC
A= *_i32(a,uint32(l0)+72)
if A==0{goto x
}
ac= *_i32(a,uint32(A))
g=ac
y:if g<=0{goto g
}
c=Fn19436(m,g)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if c!=0{goto z
}
A:if c!=0{goto B
}
C: *_i32(a,uint32(b)+72)=c
if c==0{goto b
}
e=0
D:f=Fn18827(m,20,9132442,524)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if f==0{goto b
}
af= *_i32(a,uint32(b)+72)
ag=Fn19448(m,af,f)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
i= *_i32(a,uint32(l0)+72)
h=0
if i==h{d=h
goto e
}
if e<0{d=h
goto e
}
ai= *_i32(a,uint32(i))
if ai<=e{d=h
goto e
}
aj= *_i32(a,uint32(i)+4)
ak= *_i32(a,uint32(aj+e<<2))
d=ak
e:B= *_i32(a,uint32(d))
if B!=0{goto E
}
F:D= *_i32(a,uint32(d)+4)
if D!=0{goto G
}
H:F= *_i32(a,uint32(d)+8)
if F!=0{goto I
}
h:H=e+1
if g!=H{e=H
goto D
}
ao=Fn19394(m,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto b
}
goto g
l:p=Fn17311(m,o)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+24)=p
if p==0{goto b
}
goto m
n:r=Fn17311(m,q)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+28)=r
if r==0{goto b
}
goto o
p:t=Fn17311(m,s)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+32)=t
if t==0{goto b
}
goto q
r:v=Fn17311(m,u)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+36)=v
if v==0{goto b
}
goto s
t:x=Fn17311(m,w)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(b)+40)=x
if x==0{goto b
}
goto u
v:z=Fn17311(m,y)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+44)=z
if z==0{goto b
}
goto w
x:g= -1
goto y
z: *_i32(a,uint32(c)+20)=11897
goto A
B: *_i32(a,uint32(c)+24)=11898
goto C
E:C=Fn17311(m,B)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(f))=C
if C==0{goto b
}
goto F
G:E=Fn17311(m,D)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(f)+4)=E
if E==0{goto b
}
goto H
I:G=Fn17311(m,F)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(f)+8)=G
if G==0{goto b
}
goto h
goto h
}
func Fn19858(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,b,e,k,l,c,n,E,o,p,q,r,F,G,H,I int32
var J,K,L,N,O,s,t,P,Q,R,S,T,u,v,U,w int32
var V,W,j,X,Y,Z,aa,x,ab,ac,y,ad,ae,z,d,af int32
var ag,ah,ai,aj,ak,al,am,f,an,ao,ap,aq,A,ar,g,i int32
var B,as,at,au,av,aw,ax,h int32
var C,ay int64
D=m.G0
b=D-48
m.G0=b
e= *_i32(a,uint32(l1)+4)
k= *_i32(a,uint32(l1))
if k==2{goto j
}
l=40
k:c= *_i32(a,uint32(e+l))
if c==0{goto l
}
switch k-1{case 0:goto m
case 1:goto n
default:}
o:G= *_i32(a,uint32(l0)+80)
H= *_i32(a,uint32(G))
if base.B2i32(H==1)==0{goto p
}
s= *_i32(a,uint32(l0)+4)
if s!=0{goto q
}
an= *_i32(a,uint32(l0)+8)
ao=Fn19862(m,an,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!=0{goto g
}
aq= *_i32(a,uint32(l0)+8)
A=Fn19448(m,aq,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
g=base.B2i32(A!=0)
i=A
c:if i!=0{h=g
goto b
}
B=g
r:as= *_i32(a,uint32(l1))
switch as-1{case 0:goto s
case 1:goto t
default:}
d:Fn18829(m,l1,9120737,686)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
h=B
b:m.G0=b+48
return h
j:l=12
goto k
l:n=0
*_i32(a,uint32(l1))=n
Fn18829(m,l1,9120737,686)
a=m.M
E=m.ExcPending
if E==0{h=n
goto b
}
a:return 0
h:if q!=0{goto o
}
r=0
*_i32(a,uint32(l1))=r
Fn18829(m,l1,9120737,686)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
h=r
goto b
n:p= *_i32(a,uint32(e)+68)
*_i32(a,uint32(e)+68)=p+1
q=base.B2i32(0<p)
goto h
m:o= *_i32(a,uint32(e)+112)
*_i32(a,uint32(e)+112)=o+1
q=base.B2i32(0<o)
goto h
p:I= *_i32(a,uint32(l1))
switch I-1{case 0:goto u
case 1:goto v
default:}
i:Fn18829(m,l1,9120737,686)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
h=0
goto b
v:L= *_i32(a,uint32(l1)+4)
Fn19968(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto i
u:J= *_i32(a,uint32(l1)+4)
Fn20024(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto i
g:B=1
goto r
q:t= *_i32(a,uint32(c)+12)
if t!=0{goto w
}
x:Q=Fn19981(m,c,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q<0{goto e
}
S= *_i32(a,uint32(l0)+4)
T= *_i32(a,uint32(c)+12)
u=S
v=T
y: *_i32(a,uint32(b)+40)=v
*_i64(a,uint32(b)+28)=34359738376
*_i32(a,uint32(b)+36)=b+40
U= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+44)=U
w=Fn18760(m,u,b+28)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+8)=w
if w==0{goto e
}
W= *_i32(a,uint32(b+8))
j= *_i32(a,uint32(W))
if j==0{goto e
}
X=Fn19862(m,j,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto g
}
Z=Fn19448(m,j,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
x=base.B2i32(Z!=0)
g=x
i=x
goto c
e:C=0
*_i64(a,uint32(b)+20)=C
*_i64(a,uint32(b)+12)=C
ab= *_i32(a,uint32(c)+12)
if ab!=0{goto z
}
A:y=0
ad=Fn19981(m,c,y)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad<0{f=y
goto f
}
B:z=0
d=Fn19438(m,12217)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if d!=0{goto C
}
D:if d==0{f=z
goto f
}
ag=Fn19448(m,d,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{goto E
}
*_i64(a,uint32(b)+28)=34359738376
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+36)=b+40
ay= *_i64(a,uint32(c)+12)
*_i64(a,uint32(b)+40)=ay
aj= *_i32(a,uint32(l0)+4)
ak=Fn18756(m,aj,b+28,b+8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==1{f=1
goto f
}
Fn19439(m,d)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
f=0
f:g=f
i=f
goto c
w:P= *_i32(a,uint32(c)+4)
if P==0{u=s
v=t
goto y
}
goto x
z:ac= *_i32(a,uint32(c)+4)
if ac==0{goto B
}
goto A
C: *_i32(a,uint32(d)+20)=12218
goto D
E:Fn19439(m,d)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
g=z
i=0
goto c
t:av= *_i32(a,uint32(l1)+4)
Fn19968(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto d
s:at= *_i32(a,uint32(l1)+4)
Fn20024(m,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto d
goto d
}
func Fn19902(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,az,c,b,K,aA,L,aB,N,aC,ah,aD,O,r,j,g int32
var P,h,s,Q,k,t,R,u,aE,aF,aG,d,S,aH,aI,aJ int32
var aK,v,l,n,T,aL,aM,aN,aO,aP,aQ,U,ai,aj,ak,V int32
var W,aR,aS,al,aT,am,an,aU,aV,X,aW,aX,aY,Y,aZ,w int32
var ao,Z,i,aa,o,a0,ap,aq,a1,a2,x,y,e,z,A,p int32
var ab,a3,a4,ac,ad,ae,ar,as,at,af,au,ag,av,a5,aw,a6 int32
var a7,B,C,q,D,E,F,G,ax,H,I,J,a8,ay int32
f=0
az=m.G0
c=az-96
m.G0=c
b= *_i32(a,uint32(l0)+136)
*_i32(a,uint32(c)+12)=f
if l2!=0{goto j
}
K=10
k:aA= *_i32(a,uint32(l0)+80)
if l2<aA{goto l
}
L=K&3
m:aB= *_i32(a,uint32(b)+24)
if aB<0{goto n
}
N=L&12
o:aC= *_i32(a,uint32(b)+20)
if N&aC==0{H=f
goto b
}
ah= *_i32(a,uint32(b)+4)
if ah==0{goto p
}
aD= *_i32(a,uint32(ah))
O=aD
q:if O<=0{H=f
goto b
}
r=256
j=0
g=r
P=r
h=f
s=r
Q=r
k=f
t=f
r:R= *_i32(a,uint32(b)+4)
u=0
if R==u{d=u
goto d
}
if j<0{d=u
goto d
}
aE= *_i32(a,uint32(R))
if aE<=j{d=u
goto d
}
aF= *_i32(a,uint32(R)+4)
aG= *_i32(a,uint32(aF+j<<2))
d=aG
d:S=int32(*_u8(a,uint32(d)))
if int32(uint32(N)>>(uint(S)%32))&1==0{B=g
C=P
q=h
D=s
E=Q
F=k
G=t
goto c
}
if S!=s{goto s
}
v=P
l=s
n=Q
t:T=int32(*_u8(a,uint32(d)+1))
if T!=g{goto u
}
X=int32(*_u8(a,uint32(d)+2))
if X==0{goto v
}
aW= *_i32(a,uint32(b))
aX= *_i32(a,uint32(aW)+4)
aY=int32(*_u8(a,uint32(aX+X)))
if uint32(aY)<uint32(n){B=g
C=v
q=h
D=l
E=n
F=k
G=t
goto c
}
Y=X
w:if Y==v{x=g
y=v
e=h
z=n
A=k
p=t
goto f
}
aZ= *_i32(a,uint32(b))
w=Y
ao=aZ
Z=g
i=h
aa=n
o=k
x: *_i32(a,uint32(c)+12)=o
a0= *_i32(a,uint32(ao))
ap= *_i32(a,uint32(a0+w<<2))
if ap==0{goto y
}
aq=c+16
a1=Fn18001(m,i,o,aq,c+12,ap)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1==0{goto z
}
x=Z
y=w
e=i
z=aa
A=o
p=aq
f:ab= *_i32(a,uint32(c)+12)
a3= *_i32(a,uint32(d)+8)
if ab!=a3{B=x
C=y
q=e
D=l
E=z
F=A
G=p
goto c
}
a4= *_i32(a,uint32(d)+4)
ac=0
if ab==ac{ag=ac
goto g
}
ad=p
ae=a4
ar=ab
A:as=int32(*_u8(a,uint32(ad)))
at=int32(*_u8(a,uint32(ae)))
if as==at{goto B
}
ag=as-at
g:if ag!=0{B=x
C=y
q=e
D=l
E=z
F=A
G=p
goto c
}
av=int32(base.Ui32(int32(12))>>(uint(l)%32))&1
if av==0{goto C
}
D:aw= *_i32(a,uint32(l1)+112)
*_i32(a,uint32(l1)+112)=aw+1
if base.B2i32(0<aw)==0{goto E
}
a6= *_i32(a,uint32(b)+16)
Fn20024(m,a6)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(b)+24)=l2
*_i32(a,uint32(b)+16)=l1
*_i32(a,uint32(b)+12)=d
I=av
J=e
e:Fn18829(m,J,9118514,3480)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
ay=I
F:m.G0=c+96
return ay
z:I= -1
J=i
goto e
b:I=0
J=H
goto e
j:K=5
goto k
l:L=K
goto m
n:N=L
goto o
p:O= -1
goto q
G:H=q
goto b
c:ax=j+1
if O!=ax{j=ax
g=B
P=C
h=q
s=D
Q=E
k=F
t=G
goto r
}
goto G
s:aH= *_i32(a,uint32(b))
aI= *_i32(a,uint32(aH)+4)
aJ=int32(*_u8(a,uint32(d)+2))
aK=int32(*_u8(a,uint32(aI+aJ)))
v=256
l=S
n=aK
goto t
u:Fn18829(m,h,9118514,3415)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(c)+92)=0
switch T{case 0:goto H
case 1:goto I
default:V=133
W=3323
}
h:Fn17928(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn17929(m,9118514,W,9091312)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
al=0
Fn17930(m,11,V,al,al)
a=m.M
aT=m.ExcPending
if aT==0{ay= -1
goto F
}
a:return 0
J:am=int32(*_u8(a,uint32(d)+2))
an= *_i32(a,uint32(b))
aU= *_i32(a,uint32(an)+4)
aV=int32(*_u8(a,uint32(am+aU)))
w=am
ao=an
Z=T
i=ak
aa=aV
o=U
goto x
i:ai=524301
aj=3328
if U<0{V=ai
W=aj
goto h
}
ak= *_i32(a,uint32(c)+92)
if ak!=0{goto J
}
V=ai
W=aj
goto h
I:aO= *_i32(a,uint32(l1)+44)
aP=Fn19997(m,aO,c+92)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
U=aP
goto i
H:aM=Fn20023(m,l1,c+92)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
U=aM
goto i
v:Y=0
goto w
y:x=Z
y=w
e=i
z=aa
A=o
p=i
goto f
B:af=1
au=ar-af
if au!=0{ad=ad+af
ae=ae+af
ar=au
goto A
}
ag=ac
goto g
C:a5= *_i32(a,uint32(b)+24)
if 0<=a5{H=e
goto b
}
goto D
E:I= -1
J=e
goto e
}
func Fn20650(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ag,b,ah,j,k,v,w,x,c,l,y,ai,d,i,z,A int32
var e,n,f,B,g,h,C,D,o,E,F,G,H,p,I,J int32
var K,L,q,N,O,P,Q,r,R,S,T,U,s,V,W,X int32
var Y,t,Z,aa,ab,ac,u,ad,ae,af int32
ag=m.G0
b=ag-16
ah= *_i32(a,uint32(l1)+8)
j=ah
k=0
a:if uint32(j)<4{goto b
}
v=4
w=j-v
*_i32(a,uint32(l1)+8)=w
x= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=x+v
c= *_i32(a,uint32(x))
l=c& -2004318072
y=0
*_i32(a,uint32(b)+12)=base.B2i32((int32(uint32(l)>>1)|int32(uint32(l)>>2)|int32(uint32(l)>>3))&c!=y)
ai= *_i32(a,uint32(b)+12)
if ai!=0{af=y
goto c
}
d=4
i=15
z=c&i
A=d-z
e=31
n=A>>(uint(e)%32)
*_i32(a,uint32(b)+12)=n
f= -1
B=n^f
*_i32(a,uint32(b)+12)=B
g=l0+k
h=8380421
*_i32(a,uint32(g))=B&A|n&(h-z)
C=int32(uint32(c)>>(uint(d)%32))&i
D=d-C
o=D>>(uint(e)%32)
*_i32(a,uint32(b)+12)=o
E=o^f
*_i32(a,uint32(b)+12)=E
*_i32(a,uint32(g+d))=E&D|o&(h-C)
F=8
G=int32(uint32(c)>>(uint(F)%32))&i
H=d-G
p=H>>(uint(e)%32)
*_i32(a,uint32(b)+12)=p
I=p^f
*_i32(a,uint32(b)+12)=I
*_i32(a,uint32(g+F))=I&H|p&(h-G)
J=12
K=int32(uint32(c)>>(uint(J)%32))&i
L=d-K
q=L>>(uint(e)%32)
*_i32(a,uint32(b)+12)=q
N=q^f
*_i32(a,uint32(b)+12)=N
*_i32(a,uint32(g+J))=N&L|q&(h-K)
O=16
P=int32(uint32(c)>>(uint(O)%32))&i
Q=d-P
r=Q>>(uint(e)%32)
*_i32(a,uint32(b)+12)=r
R=r^f
*_i32(a,uint32(b)+12)=R
*_i32(a,uint32(g+O))=R&Q|r&(h-P)
S=20
T=int32(uint32(c)>>(uint(S)%32))&i
U=d-T
s=U>>(uint(e)%32)
*_i32(a,uint32(b)+12)=s
V=s^f
*_i32(a,uint32(b)+12)=V
*_i32(a,uint32(g+S))=V&U|s&(h-T)
W=24
X=int32(uint32(c)>>(uint(W)%32))&i
Y=d-X
t=Y>>(uint(e)%32)
*_i32(a,uint32(b)+12)=t
Z=t^f
*_i32(a,uint32(b)+12)=Z
*_i32(a,uint32(g+W))=Z&Y|t&(h-X)
aa=28
ab=int32(uint32(c)>>(uint(aa)%32))
ac=d-ab
u=ac>>(uint(e)%32)
*_i32(a,uint32(b)+12)=u
ad=u^f
*_i32(a,uint32(b)+12)=ad
*_i32(a,uint32(g+aa))=ad&ac|u&(h-ab)
ae=k+32
if ae!=1024{j=w
k=ae
goto a
}
af=1
c:return af
b:return 0
}
func Fn20651(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ac,b,ad,j,k,v,w,l,ae,x,af,c,y,z,ag,d int32
var i,A,B,e,n,f,C,g,h,D,E,o,F,G,H,p int32
var I,J,K,q,L,N,O,P,r,Q,R,S,s,T,U,V int32
var t,W,X,Y,u,Z,aa,ab int32
ac=m.G0
b=ac-16
ad= *_i32(a,uint32(l1)+8)
j=ad
k=0
a:if uint32(j)<3{goto b
}
v=3
w=j-v
*_i32(a,uint32(l1)+8)=w
l= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=l+v
ae=int32(*_u16(a,uint32(l)))
x=2
af=int32(*_u8(a,uint32(l+x)))
c=ae|af<<16
y=c&9586980
z=0
*_i32(a,uint32(b)+12)=base.B2i32((int32(uint32(y)>>1)|int32(uint32(y)>>(uint(x)%32)))&c!=z)
ag= *_i32(a,uint32(b)+12)
if ag!=0{ab=z
goto c
}
d=2
i=7
A=c&i
B=d-A
e=31
n=B>>(uint(e)%32)
*_i32(a,uint32(b)+12)=n
f= -1
C=n^f
*_i32(a,uint32(b)+12)=C
g=l0+k
h=8380419
*_i32(a,uint32(g))=C&B|n&(h-A)
D=int32(uint32(c)>>3)&i
E=d-D
o=E>>(uint(e)%32)
*_i32(a,uint32(b)+12)=o
F=o^f
*_i32(a,uint32(b)+12)=F
*_i32(a,uint32(g+4))=F&E|o&(h-D)
G=int32(uint32(c)>>6)&i
H=d-G
p=H>>(uint(e)%32)
*_i32(a,uint32(b)+12)=p
I=p^f
*_i32(a,uint32(b)+12)=I
*_i32(a,uint32(g+8))=I&H|p&(h-G)
J=int32(uint32(c)>>9)&i
K=d-J
q=K>>(uint(e)%32)
*_i32(a,uint32(b)+12)=q
L=q^f
*_i32(a,uint32(b)+12)=L
N=12
*_i32(a,uint32(g+N))=L&K|q&(h-J)
O=int32(uint32(c)>>(uint(N)%32))&i
P=d-O
r=P>>(uint(e)%32)
*_i32(a,uint32(b)+12)=r
Q=r^f
*_i32(a,uint32(b)+12)=Q
*_i32(a,uint32(g+16))=Q&P|r&(h-O)
R=int32(uint32(c)>>15)&i
S=d-R
s=S>>(uint(e)%32)
*_i32(a,uint32(b)+12)=s
T=s^f
*_i32(a,uint32(b)+12)=T
*_i32(a,uint32(g+20))=T&S|s&(h-R)
U=int32(uint32(c)>>18)&i
V=d-U
t=V>>(uint(e)%32)
*_i32(a,uint32(b)+12)=t
W=t^f
*_i32(a,uint32(b)+12)=W
*_i32(a,uint32(g+24))=W&V|t&(h-U)
X=int32(uint32(c)>>21)
Y=d-X
u=Y>>(uint(e)%32)
*_i32(a,uint32(b)+12)=u
Z=u^f
*_i32(a,uint32(b)+12)=Z
*_i32(a,uint32(g+28))=Z&Y|u&(h-X)
aa=k+32
if aa!=1024{j=w
k=aa
goto a
}
ab=1
c:return ab
b:return 0
}
func Fn21030(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,x,b,h,y,i,z,A,B,c,C,D,E,j,F,G int32
var H,I,J,k,K,l,L,N,O,P,Q,R,S,T,U,V int32
var W,X,Y,Z,aa,ab,ac,ad,ae,n,af,ag,o,f,ah,p int32
var ai,aj,ak,q,r,al,am,an,ao,ap,aq,s,ar,d,as,at int32
var t,u,au,av,aw,ax,ay,v,az,aA,aB,aC,aD,aE,aF,aG int32
var w,aH,aI,aJ,aK,aL,aM,aN,g int32
e=0
x=m.G0
b=x-96
m.G0=b
h= *_i32(a,uint32(l2))
if h==e{goto f
}
y= *_i32(a,uint32(h)+4)
i=y
g: *_i32(a,uint32(b)+92)=0
z= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+88)=z
A= *_i32(a,uint32(l2)+260)
B= *_i32(a,uint32(A))
c=Fn20895(m,i,l2+4,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if c==0{g=e
goto c
}
D= *_i32(a,uint32(c)+144)
E= *_i32(a,uint32(D)+12)
j=E<<1+18
if j!=l1{goto h
}
k=Fn18827(m,8,9118978,718)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+92)=k
if k==0{goto d
}
l=0
L=Fn17079(m,b+92,b+88,l1,24453228,l,l)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto i
}
T= *_i32(a,uint32(b)+92)
U= *_i32(a,uint32(T)+4)
V=int32(*_u8(a,uint32(U)+12))
if V&7==0{goto j
}
k:Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9118978,733,9170890)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(c)+144)
ab= *_i32(a,uint32(aa))
*_i32(a,uint32(b)+48)=ab
Fn17930(m,57,141,8857325,b+48)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b:v= *_i32(a,uint32(b)+92)
if v==0{goto d
}
az= *_i32(a,uint32(v))
Fn17014(m,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(b)+92)
aC= *_i32(a,uint32(aB)+4)
Fn17052(m,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(b)+92)
Fn18829(m,aE,9118978,756)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
d:Fn20896(m,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
g=e
c:m.G0=b+96
return g
f:i=0
goto g
a:return 0
l:w= *_i32(a,uint32(b)+92)
if w!=0{goto m
}
e:g=c
goto c
h:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9118978,711,9170890)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l2)+260)
I= *_i32(a,uint32(H))
*_i32(a,uint32(b)+72)=j
*_i32(a,uint32(b)+68)=l1
*_i32(a,uint32(b)+64)=I
Fn17930(m,57,141,9016265,b- -64)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
i:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9118978,725,9170890)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(c)+144)
R= *_i32(a,uint32(Q))
*_i32(a,uint32(b))=R
Fn17930(m,57,141,8857325,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
n:ad= *_i32(a,uint32(l2)+260)
ae= *_i32(a,uint32(ad)+12)
n=Fn19055(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b)+92)
o= *_i32(a,uint32(ag))
f= *_i32(a,uint32(n)+12)
ah= *_i32(a,uint32(o)+12)
p=f-ah
if p!=0{goto o
}
if f==0{goto p
}
ai= *_i32(a,uint32(n)+16)
aj= *_i32(a,uint32(o)+16)
ak=Fn37983(m,ai,aj,f)
a=m.M
q=ak
q:r=q
r:if r!=0{goto s
}
aq= *_i32(a,uint32(b)+92)
s= *_i32(a,uint32(aq)+4)
ar= *_i32(a,uint32(s)+8)
d= *_i32(a,uint32(s))
as= *_i32(a,uint32(c)+144)
at= *_i32(a,uint32(as)+12)
if d==at<<1{goto t
}
u=0
u:if u!=0{goto l
}
Fn17928(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn17929(m,9118978,746,9170890)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(c)+144)
ax= *_i32(a,uint32(aw))
*_i32(a,uint32(b)+16)=ax
Fn17930(m,57,141,9145229,b+16)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
j:W= *_i32(a,uint32(b)+88)
X= *_i32(a,uint32(l0))
if W==X+l1{goto n
}
goto k
o:q=p
goto q
p:r=0
goto r
s:Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9118978,739,9170890)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(c)+144)
ao= *_i32(a,uint32(an))
*_i32(a,uint32(b)+32)=ao
Fn17930(m,57,141,8416512,b+32)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
t:t=d+c
*_i32(a,uint32(c)+128)=t
if d!=0{goto v
}
w: *_i32(a,uint32(c)+140)=0
u=1
goto u
v:base.MemoryCopy(m,t,ar,d)
goto w
m:aH= *_i32(a,uint32(w))
Fn17014(m,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(b)+92)
aK= *_i32(a,uint32(aJ)+4)
Fn17052(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(b)+92)
Fn18829(m,aM,9118978,756)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto e
goto e
}
func Fn22138(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var n,D,E,F,d,b,G,H,c,o,e,p,I,q,f,r int32
var J,s,g,t,K,u,h,v,L,w,i,x,N,y,j,z int32
var O,A,k,B,P,Q,R,S,T,U,V,W,X,C,Y,Z int32
var l int32
n=0
D=m.G0
E=m.G4
if D-E<65536{goto e
}
F=m.G0
d=F-16
m.G0=d
b=Fn18827(m,168,9130260,805)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if b==0{l=n
goto b
}
*_i32(a,uint32(b)+20)=l8
*_i32(a,uint32(b)+16)=l7
*_i32(a,uint32(b)+12)=l6
*_i32(a,uint32(b)+8)=l5
*_i32(a,uint32(b)+4)=l0
H=Fn14000(m)
a=m.M
*_i32(a,uint32(b)+24)=l1
*_i32(a,uint32(b)+56)=H
if l2==0{goto c
}
c= *_i32(a,uint32(l2))
if c==0{goto c
}
o=c
e=l2+4
f:if o!=8{goto g
}
I= *_i32(a,uint32(e))
*_i32(a,uint32(b)+28)=I
h:q=c
f=l2+4
i:if q!=9{goto j
}
J= *_i32(a,uint32(f))
*_i32(a,uint32(b)+32)=J
k:s=c
g=l2+4
l:if s!=10{goto m
}
K= *_i32(a,uint32(g))
*_i32(a,uint32(b)+36)=K
n:u=c
h=l2+4
o:if u!=15{goto p
}
L= *_i32(a,uint32(h))
*_i32(a,uint32(b)+40)=L
q:w=c
i=l2+4
r:if w!=7{goto s
}
N= *_i32(a,uint32(i))
*_i32(a,uint32(b)+44)=N
t:y=c
j=l2+4
u:if y!=18{goto v
}
O= *_i32(a,uint32(j))
*_i32(a,uint32(b)+48)=O
w:A=c
k=l2+4
x:if A!=19{goto y
}
P= *_i32(a,uint32(k))
*_i32(a,uint32(b)+52)=P
c: *_i32(a,uint32(b)+120)=1
*_i64(a,uint32(b)+92)=6442450943
*_i64(a,uint32(b)+84)=9223372034707292159
*_i32(a,uint32(b)+76)=2147483647
*_i64(a,uint32(b)+112)=3600
*_i32(a,uint32(b)+100)=256
Q=m.T0[l3].(func(*base.Module,int32)int32)(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto d
}
if l1==0{goto z
}
S=Fn22135(m,b,d+12)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto d
}
U= *_i32(a,uint32(b)+64)
V= *_i32(a,uint32(d)+12)
if uint32(U)<=uint32(V){goto A
}
Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9130260,854,8436298)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
C=0
Fn17930(m,57,194,C,C)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d:m.T0[l4].(func(*base.Module,int32))(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
l=n
b:m.G0=d+16
return l
e:base.Wasm_trap_unreachable()
for{}
a:return 0
g:p= *_i32(a,uint32(e+4))
if p!=0{o=p
e=e+8
goto f
}
goto h
j:r= *_i32(a,uint32(f+4))
if r!=0{q=r
f=f+8
goto i
}
goto k
m:t= *_i32(a,uint32(g+4))
if t!=0{s=t
g=g+8
goto l
}
goto n
p:v= *_i32(a,uint32(h+4))
if v!=0{u=v
h=h+8
goto o
}
goto q
s:x= *_i32(a,uint32(i+4))
if x!=0{w=x
i=i+8
goto r
}
goto t
v:z= *_i32(a,uint32(j+4))
if z!=0{y=z
j=j+8
goto u
}
goto w
y:B= *_i32(a,uint32(k+4))
if B!=0{A=B
k=k+8
goto x
}
goto c
z:l=b
goto b
A:l=b
goto b
}
func Fn22435(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,U,V,W,q,s,X,Y,t,Z,u,aa,ab,v,ac,ad int32
var ae,af,ag,ah,w,r,d,ai,aj,x,ak,l,al,n,am,g int32
var e,an,h,f,ao,i,ap,aq,ar,as,at,au,y,z,j,A int32
var B,C,o,D,E,F,av,aw,ax,ay,az,G,H,k,I,J int32
var K,p,L,N,O,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK int32
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,P,aW,aX,Q,aY int32
var R,S,aZ,a0,a1,a2,T,a3,b int32
var a4,a5,a6,a7 int64
c=0
U=m.G0
V=m.G4
if U-V<65536{goto f
}
W=m.G0
q=W-16
m.G0=q
if l0==0{b=c
goto b
}
if l1==0{goto g
}
u= *_i32(a,uint32(l1)+84)
*_i32(a,uint32(l1)+84)=u+1
if base.B2i32(0<u)==0{b=c
goto b
}
aa= *_i32(a,uint32(l0)+8)
Fn19369(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l0)+8)=l1
v=l1
h:ac=Fn20075(m,v,l4,q+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{b=c
goto b
}
*_i32(a,uint32(l0)+12)=l4
*_i64(a,uint32(l0)+148)= -4
ae=int32(*_u8(a,uint32(l0)+16))
af=ae|56
*_u8(a,uint32(l0)+16)=uint8(af)
ag= *_i32(a,uint32(l0)+8)
ah= *_i32(a,uint32(ag)+88)
w=ah&61440
if w!=4096{goto i
}
*_i32(a,uint32(l0)+84)=6
r= *_i32(a,uint32(l0)+8)
d=r+48
if d==0{goto j
}
ai= *_i32(a,uint32(r+64))
aj= *(*int32)(unsafe.Add(a,_consts[91]))
a4= *_i64(a,uint32(d))
a5= *(*int64)(unsafe.Add(a,_consts[92]))
a6= *_i64(a,uint32(r+56))
a7= *(*int64)(unsafe.Add(a,_consts[93]))
x=base.B2i32(base.I64_extend_i32_u(ai^aj)|(a4^a5|(a6^a7))==0)
k:if x!=0{goto e
}
if d==0{goto l
}
ak= *_i32(a,uint32(d))
l=ak
m:if d==0{goto n
}
al= *_i32(a,uint32(d)+8)
n=al
o:if d==0{goto p
}
am= *_i32(a,uint32(d)+12)
g=am
q:switch l-672{case 0:goto r
case 1:goto s
case 2:goto t
case 3:goto u
default:}
switch l-1094{case 0:goto v
case 1:goto w
default:}
if l==64{e=24343680
goto c
}
h=0
x:switch n-672{case 0:goto y
case 1:goto z
case 2:goto A
case 3:goto B
default:}
switch n-1094{case 0:goto C
case 1:goto D
default:}
if n==64{f=24343680
goto d
}
i=0
E:if h==0{goto F
}
if i==0{goto G
}
y=l0+32
z=49
j=0
H:A=y+j
B=h+j
C=int32(*_u8(a,uint32(B)))
if C==0{goto I
}
*_u8(a,uint32(A))=uint8(C)
o=j+1
if z!=o{j=o
goto H
}
D=y+o
E=h+o
F=z
J:av=0
*_u8(a,uint32(D))=uint8(av)
aw=Fn37997(m,E)
a=m.M
if 50<=uint32(aw+F){goto K
}
G=l0+96
H=49
k=0
L:I=G+k
J=i+k
K=int32(*_u8(a,uint32(J)))
if K==0{goto M
}
*_u8(a,uint32(I))=uint8(K)
p=k+1
if H!=p{k=p
goto L
}
L=G+p
N=i+p
O=H
N:aA=0
*_u8(a,uint32(L))=uint8(aA)
aB=Fn37997(m,N)
a=m.M
if 50<=uint32(aB+O){goto O
}
*_i32(a,uint32(l0)+148)=g
aF= *_i32(a,uint32(l0)+4)
aG=Fn22456(m,l0,i,aF)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{b=c
goto b
}
aI= *_i32(a,uint32(l0)+4)
aJ=Fn22457(m,l0,h,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{b=c
goto b
}
aL= *_i32(a,uint32(l0)+84)
if aL==6{goto P
}
R=1
Q:S=R
R:if S==0{b=c
goto b
}
e:aZ=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,l0,l3)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
b=base.B2i32(aZ!=0)
b:m.G0=q+16
return b
f:base.Wasm_trap_unreachable()
for{}
g:s= *_i32(a,uint32(l0)+8)
if s!=0{v=s
goto h
}
Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9129927,526,8498698)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
t=0
Fn17930(m,57,114,t,t)
a=m.M
Z=m.ExcPending
if Z==0{b=c
goto b
}
a:return 0
S:Fn17928(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17929(m,9129927,605,8498698)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
T=0
Fn17930(m,57,178,T,T)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
b=c
goto b
i:if w!=0{goto S
}
*_i32(a,uint32(l0)+84)=1
goto e
j:x=1
goto k
l:l=64
goto m
n:n=64
goto o
p:g=20
goto q
c:an= *_i32(a,uint32(e)+4)
h=an
goto x
w:e=24343728
goto c
v:e=24343720
goto c
t:e=24343712
goto c
s:e=24343704
goto c
r:e=24343696
goto c
u:e=24343688
goto c
d:ao= *_i32(a,uint32(f)+4)
i=ao
goto E
D:f=24343728
goto d
C:f=24343720
goto d
A:f=24343712
goto d
z:f=24343704
goto d
y:f=24343696
goto d
B:f=24343688
goto d
F:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9129927,569,8498698)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17930(m,57,122,8776422,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
b=c
goto b
G:Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9129927,574,8498698)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17930(m,57,122,8776459,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b=c
goto b
I:D=A
E=B
F=j
goto J
K:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9129927,582,8498698)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17930(m,57,122,8842240,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
b=c
goto b
M:L=I
N=J
O=k
goto N
O:Fn17928(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn17929(m,9129927,589,8498698)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17930(m,57,122,8842235,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
b=c
goto b
P:aM= *_i32(a,uint32(l0)+8)
aN= *_i32(a,uint32(aM)+16)
aO=Fn17304(m,aN)
a=m.M
aP=base.I32_div_s(aO+7,int32(8))
aQ= *_i32(a,uint32(l0)+20)
aR=Fn18082(m,aQ)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(l0)+8)
aU= *_i32(a,uint32(aT)+16)
aV=Fn17304(m,aU)
a=m.M
P=0
if g<P{goto T
}
if!(aP-aR-base.B2i32(aV&7==1)<g){*_i32(a,uint32(l0)+152)=g
S=1
goto R
}
T:Fn17928(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn17929(m,9129927,224,8552073)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Q=0
Fn17930(m,57,112,Q,Q)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
R=P
goto Q
}
func Fn23235(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,K,c,p,L,N,q,O,P,Q,d,r,R,s,t,S int32
var T,U,u,V,v,W,e,f,h,w,X,x,Y,y,z,i int32
var g,A,j,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,k int32
var l,B,al,C,D,am,an,ao,ap,n,E,aq,ar,as,F,at int32
var G,H,au,av,aw,I,ax,o,ay,az,aA,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,J int32
var aS int64
_,_,_,_,_,_,_,_,_,_=T,ad,af,ao,ar,av,aC,aE,aM,aO
b=0
K=m.G0
c=K-16
m.G0=c
if l0==b{goto e
}
if l4==0{e=b
goto b
}
p= *_i32(a,uint32(l0)+4)
L= *_i32(a,uint32(p))
N= *_i32(a,uint32(L)+28)
q=m.T0[N].(func(*base.Module,int32,int32)int32)(m,p,4)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if q!=0{f=b
h=q
goto c
}
P=int32(*_u8(a,uint32(l0)+43))
if P==0{goto f
}
g:d=0
r=Fn23097(m,l0,l1,d,d,d,l2,l3,l4,d,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if r!=0{f=b
h=r
goto c
}
*_i32(a,uint32(c)+12)= -1
s= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(s))
if t==0{goto h
}
S= *_i32(a,uint32(t)+40)
T=m.T0[S].(func(*base.Module,int32,int32,int32)int32)(m,s,10,c+12)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
u=1
V= *_i32(a,uint32(c)+12)
if V!=u{e=u
goto b
}
v=0
aS= *_i64(a,uint32(l0)+16)
if aS<0{e=v
goto b
}
Fn23209(m,l0,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e=v
b:f=e
h=0
c:w=int32(*_u8(a,uint32(l0)+43))
if w!=2{goto i
}
j:x= *_i32(a,uint32(l0)+24)
if 0<x{goto k
}
C=w
l:if C&255==2{goto m
}
n:D= *_i32(a,uint32(l0)+4)
am= *_i32(a,uint32(D))
an= *_i32(a,uint32(am)+64)
ao=m.T0[an].(func(*base.Module,int32,int32)int32)(m,D,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
m:n= *_i32(a,uint32(l0)+8)
E= *_i32(a,uint32(n))
if E!=0{goto o
}
p:if f==0{goto d
}
F= *(*int32)(unsafe.Add(a,_consts[94]))
if F!=0{goto q
}
r:G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(G)+28)
if H!=0{goto s
}
t:I= *(*int32)(unsafe.Add(a,_consts[95]))
if I==0{goto d
}
m.T0[I].(func(*base.Module))(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
d:o= *_i32(a,uint32(l0)+32)
if o!=0{goto u
}
v:aI= *(*int32)(unsafe.Add(a,_consts[96]))
if aI!=0{goto w
}
x:aQ= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[aQ].(func(*base.Module,int32))(m,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
J=h
y:m.G0=c+16
return J
e:J=b
goto y
a:return 0
f:Q=1
*_u8(a,uint32(l0)+43)=uint8(Q)
goto g
h:e=1
goto b
i:X=int32(*_u8(a,uint32(l0)+50))
if X==0{goto n
}
goto j
k:Y= *_i32(a,uint32(l0)+32)
y=0
z=y
i=Y
g=y
A=x
z:j= *_i32(a,uint32(i+g))
if j!=0{goto A
}
k=i
l=A
B: *_i32(a,uint32(k+g))=0
B=z+1
if B<l{z=B
i=k
g=g+4
A=l
goto z
}
al=int32(*_u8(a,uint32(l0)+43))
C=al
goto l
A:Z= *(*int32)(unsafe.Add(a,_consts[96]))
if Z!=0{goto C
}
D:ah= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[ah].(func(*base.Module,int32))(m,j)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l0)+24)
ak= *_i32(a,uint32(l0)+32)
k=ak
l=aj
goto B
C:aa= *(*int32)(unsafe.Add(a,_consts[98]))
ab=m.T0[aa].(func(*base.Module,int32)int32)(m,j)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=28166848
ae= *(*int32)(unsafe.Add(a,_consts[99]))
*(*int32)(unsafe.Add(a,_consts[99]))=ae-ab
af=28166884
ag= *(*int32)(unsafe.Add(a,_consts[100]))
*(*int32)(unsafe.Add(a,_consts[100]))=ag-1
goto D
o:aq= *_i32(a,uint32(E)+4)
ar=m.T0[aq].(func(*base.Module,int32)int32)(m,n)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(n))=0
goto p
q:m.T0[F].(func(*base.Module))(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto r
s:au= *_i32(a,uint32(l0)+108)
av=m.T0[H].(func(*base.Module,int32,int32,int32)int32)(m,G,au,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto t
u:ay= *(*int32)(unsafe.Add(a,_consts[96]))
if ay!=0{goto E
}
F:aG= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[aG].(func(*base.Module,int32))(m,o)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto v
E:az= *(*int32)(unsafe.Add(a,_consts[98]))
aA=m.T0[az].(func(*base.Module,int32)int32)(m,o)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=28166848
aD= *(*int32)(unsafe.Add(a,_consts[99]))
*(*int32)(unsafe.Add(a,_consts[99]))=aD-aA
aE=28166884
aF= *(*int32)(unsafe.Add(a,_consts[100]))
*(*int32)(unsafe.Add(a,_consts[100]))=aF-1
goto F
w:aJ= *(*int32)(unsafe.Add(a,_consts[98]))
aK=m.T0[aJ].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=28166848
aN= *(*int32)(unsafe.Add(a,_consts[99]))
*(*int32)(unsafe.Add(a,_consts[99]))=aN-aK
aO=28166884
aP= *(*int32)(unsafe.Add(a,_consts[100]))
*(*int32)(unsafe.Add(a,_consts[100]))=aP-1
goto x
}
func Fn23465(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,x,b,o,y,z,A,B,C,p,D,c,E,i,F,G int32
var H,q,I,J,K,j,e,r,L,N,s,O,t,P,Q,R int32
var k,S,T,U,V,W,X,Y,l,Z,f,n,aa,ab,ac,ad int32
var g,u,v,w,ae,af,ag,ah,ai,aj,ak,al int32
var d int64
_,_=Q,ab
h=0
x=m.G0
b=x-144
m.G0=b
o= *_i32(a,uint32(l0)+8)
if o==h{goto f
}
c=o
g:E= *_i32(a,uint32(l0)+40)
if E!=0{goto b
}
if l1!=0{goto h
}
e=h
i:if l2==0{f=h
goto c
}
d=0
*_i64(a,uint32(b)+88)=d
*_i64(a,uint32(b)+96)=d
*_i64(a,uint32(b)+104)=d
r=0
*_i32(a,uint32(b)+112)=r
*_i32(a,uint32(b)+80)=l0
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+56)=d
*_i64(a,uint32(b)+64)=d
*_i64(a,uint32(b)+72)=d
*_i32(a,uint32(b)+84)=b+24
L= *_i32(a,uint32(l0)+228)
N= *_i32(a,uint32(l2)+24)
s=L+N
*_i32(a,uint32(l0)+228)=s
*_i32(a,uint32(b)+104)=65536
*_i32(a,uint32(b)+128)=r
*_i32(a,uint32(b)+124)=15643
*_i32(a,uint32(b)+120)=15644
*_i32(a,uint32(b)+116)=l0
O= *_i32(a,uint32(l0))
t= *_i32(a,uint32(O)+132)
*_i32(a,uint32(b)+140)=b+80
if t<s{goto j
}
Q=Fn23462(m,b+116,l2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
k= *_i32(a,uint32(b)+116)
S= *_i32(a,uint32(k)+228)
T= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(k)+228)=S-T
U= *_i32(a,uint32(l2)+4)
V= *_i32(a,uint32(b)+104)
*_i32(a,uint32(l2)+4)=U|V&32784
W= *_i32(a,uint32(b)+100)
if W<=0{goto k
}
l:f=0
c:n= *_i32(a,uint32(c)+108)
aa= *_i32(a,uint32(c)+112)
if aa<=n{goto m
}
*_i32(a,uint32(c)+108)=n+1
ad= *_i32(a,uint32(c)+104)
g=ad+n*20
u=0
*_i32(a,uint32(g)+16)=u
*_i32(a,uint32(g)+12)=u
*_i32(a,uint32(g)+8)=f
*_i32(a,uint32(g)+4)=e
*_i32(a,uint32(g))=5
n:v=1
w=v<<(uint(e)%32)
ae= *_i32(a,uint32(c)+156)
*_i32(a,uint32(c)+156)=int32(int64(w)|int64(ae))
if e==v{goto b
}
af= *_i32(a,uint32(c))
ag= *_i32(a,uint32(af)+16)
ah= *_i32(a,uint32(ag+e<<4)+4)
ai=int32(*_u8(a,uint32(ah)+9))
if ai==0{goto b
}
aj= *_i32(a,uint32(c)+160)
*_i32(a,uint32(c)+160)=int32(int64(aj)|int64(w))
b:if l2!=0{goto o
}
d:m.G0=b+144
return
f:y= *_i32(a,uint32(l0)+120)
if y!=0{goto e
}
z= *_i32(a,uint32(l0))
A=int32(*_u8(a,uint32(z)+80))
if A&8!=0{goto e
}
B=int32(*_u16(a,uint32(l0)+27))
C=B|128
*_u16(a,uint32(l0)+27)=uint16(C)
e:p=Fn23043(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if p==0{goto b
}
c=p
goto g
a:return
h:i= *_i32(a,uint32(l0))
F= *_i32(a,uint32(l1)+4)
if F!=0{goto p
}
K=int32(*_u8(a,uint32(i)+180))
j=K
q:if j==1{goto b
}
e=j
goto i
p:G=int32(*_u8(a,uint32(i)+181))
if G!=0{goto r
}
q=Fn23481(m,i,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if 0<=q{j=q
goto q
}
*_i32(a,uint32(b)+16)=l1
Fn22913(m,l0,9198220,b+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
r:Fn22913(m,l0,8907397,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
j: *_i32(a,uint32(b))=t
Fn22913(m,l0,9538071,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
f=0
goto c
s:Y= *_i32(a,uint32(l0)+48)
l=Y+1
*_i32(a,uint32(l0)+48)=l
Fn23480(m,l0,l2,l)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
f=l
goto c
k:X= *_i32(a,uint32(k)+40)
if X<=0{goto s
}
goto l
m:ab=Fn23055(m,c,5,e,f,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto n
o:ak= *_i32(a,uint32(l0))
Fn22853(m,ak,l2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto d
goto d
}
func Fn23556(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,G,d,H,I,u,J,j,v,c,K,k,L,N,O,f int32
var P,Q,b,w,R,S,g,T,U,V,x,h,W,X,y,Y int32
var Z,aa,z,ab,ac,ad,A,ae,af,ag,ah,ai,aj,ak,B,l int32
var al,am,an,ao,n,ap,aq,ar,o,as,p,q,e,at,i,r int32
var s,au,C,av,aw,ax,D,ay,az,E,aA,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,F,aL int32
_,_=L,aG
t=0
G=m.G0
d=G-32
m.G0=d
H= *_i32(a,uint32(l1)+28)
I= *_i32(a,uint32(l1)+40)
u=H+I
if u==t{goto b
}
J= *_i32(a,uint32(l0)+40)
if J!=0{goto b
}
j= *_i32(a,uint32(l1)+16)
v=u+j-1
c= *_i32(a,uint32(l0)+8)
K= *_i32(a,uint32(c)+112)
k= *_i32(a,uint32(c)+108)
if K<=k{goto f
}
*_i32(a,uint32(c)+108)=k+1
O= *_i32(a,uint32(c)+104)
f=O+k*20
*_i32(a,uint32(f)+16)=0
*_i32(a,uint32(f)+12)=v
*_i32(a,uint32(f)+8)=j
*_i64(a,uint32(f))=77
g:P= *_i32(a,uint32(l1)+40)
if P<=0{goto b
}
Q= *_i32(a,uint32(l1)+36)
b=Q
w=t
h:R= *_i32(a,uint32(b)+8)
if R<0{goto c
}
S= *_i32(a,uint32(b))
g= *_i32(a,uint32(S)+20)
if g!=0{goto i
}
j:Fn22913(m,l0,8487315,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+8)= -1
c:aj= *_i32(a,uint32(b)+16)
if 0<=aj{goto k
}
l:F=w+1
aL= *_i32(a,uint32(l1)+40)
if F<aL{b=b+24
w=F
goto h
}
b:m.G0=d+32
return
f:L=Fn23055(m,c,77,0,j,v)
a=m.M
N=m.ExcPending
if N==0{goto g
}
a:return
m:V= *_i32(a,uint32(l0))
x=1
h=Fn23568(m,V,x,x)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if h!=0{goto n
}
o:ad= *_i32(a,uint32(b)+8)
A=0
ae=Fn23478(m,c,120,ad,A,A,h,-9)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(b)+12)=ae
ag= *_i32(a,uint32(b)+4)
ah= *_i32(a,uint32(ag)+32)
*_i32(a,uint32(d)+16)=ah
Fn23537(m,l0,0,9539870,d+16)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto c
i:T= *_i32(a,uint32(g))
if T==1{goto m
}
goto j
n:X= *_i32(a,uint32(g)+8)
y=Fn23081(m,l0,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if y!=0{goto p
}
Z= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(Z)+8)
z=aa
q: *_i32(a,uint32(h)+20)=z
ab= *_i32(a,uint32(h)+16)
ac=int32(*_u8(a,uint32(g)+16))
*_u8(a,uint32(ab))=uint8(ac)
goto o
p:z=y
goto q
k:ak=int32(*_u8(a,uint32(b)+21))
B=base.B2i32(ak==0)
l= *_i32(a,uint32(b))
al= *_i32(a,uint32(l)+12)
am=int32(*_u8(a,uint32(b)+20))
if am!=0{goto r
}
n=B
s:ap=int32(*_u8(a,uint32(b)+22))
if ap!=0{goto t
}
o=n
u:as= *_i32(a,uint32(l0))
p= *_i32(a,uint32(al)+20)
q= *_i32(a,uint32(p))
e=Fn23568(m,as,q,o+1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if q<=0{goto d
}
if e==0{goto d
}
i=p+8
r=e+20
s=0
v:au= *_i32(a,uint32(i))
C=Fn23081(m,l0,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if C!=0{goto w
}
aw= *_i32(a,uint32(l0))
ax= *_i32(a,uint32(aw)+8)
D=ax
x: *_i32(a,uint32(r))=D
ay= *_i32(a,uint32(e)+16)
az=int32(*_u8(a,uint32(i+8)))
*_u8(a,uint32(ay+s))=uint8(az)
E=s+1
if q!=E{i=i+16
r=r+4
s=E
goto v
}
d:aA=int32(*_u8(a,uint32(b)+21))
if aA!=0{goto e
}
aB= *_i32(a,uint32(l0)+40)
if aB!=0{goto e
}
aC=int32(*_u16(a,uint32(e)+6))
aD=aC+1
*_u16(a,uint32(e)+6)=uint16(aD)
e:aE= *_i32(a,uint32(b)+16)
aF= *_i32(a,uint32(p))
aG=Fn23478(m,c,120,aE,aF+o,0,e,-9)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(b)+4)
aJ= *_i32(a,uint32(aI)+32)
*_i32(a,uint32(d))=aJ
Fn23537(m,l0,0,9539167,d)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto l
r:an= *_i32(a,uint32(l)+20)
ao= *_i32(a,uint32(an))
n=ao+B
goto s
t:aq= *_i32(a,uint32(l)+20)
ar= *_i32(a,uint32(aq))
o=ar+n
goto u
w:D=C
goto x
}
func Fn24122(m*base.Module,l0 int32,l1 int32){a:=m.M
var al,p,l,G,q,H,am,an,ao,w,I,ap,aq,ar,J,as int32
var x,r,g,h,f,i,y,j,K,k,L,N,s,at,O,t int32
var b,z,au,A,av,aw,ax,P,Q,B,c,R,S,T,d,C int32
var U,V,W,D,X,n,Y,u,Z,E,aa,ab,F,v,ac,ad int32
var ae,af,ag,ah,ay,ai,e,az,aj,aA,aB,aC int32
var aD,aE,ak,o,aF,aG,aH int64
al=m.G0
p=al-16
m.G0=p
aD= *_i64(a,uint32(l1)+88)
*_i64(a,uint32(l0))=aD
l= *_i32(a,uint32(l0)+44)
G= *_i32(a,uint32(l1)+12)
aE=int64(*_i32(a,uint32(G)+8))
ak= *_i64(a,uint32(l1)+24)
q= *_i32(a,uint32(l1)+96)
if ak+base.I64_extend_i32_s(q)<=aE{goto h
}
*_i32(a,uint32(l0)+36)=0
aB= *_i32(a,uint32(l0)+28)
Fn24141(m,aB,l1,l,l0+32)
a=m.M
aC=m.ExcPending
if aC!=0{goto d
}
aH= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+8)=aH
b:m.G0=p+16
return
h: *_i32(a,uint32(l0)+36)=0
H= *_i32(a,uint32(l0)+28)
am= *_i32(a,uint32(H)+44)
if am!=0{goto b
}
an= *_i32(a,uint32(G))
ao= *_i32(a,uint32(l))
if ao<2{goto e
}
w= *_i32(a,uint32(l0)+40)
if uint32(q)<=uint32(w){goto e
}
if w!=0{goto i
}
I=64
j:o=base.I64_extend_i32_s(I)
k:if uint64(o)<uint64(base.I64_extend_i32_u(q)){o=o<<1
goto k
}
ap= *_i32(a,uint32(l0)+32)
aq=Fn22857(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto d
}
if aq!=0{goto f
}
J=Fn22861(m,ap,o)
a=m.M
as=m.ExcPending
if as!=0{goto d
}
if J==0{goto f
}
*_i32(a,uint32(l0)+32)=J
*_u32(a,uint32(l0)+40)=uint32(o)
e:x=an+base.I32_wrap_i64(ak)
r=x+q
g=x
h=0
f=x
i=0
c:y=l+4+h<<2
j=h
l:K= *_i32(a,uint32(y))
if i<=K{goto m
}
aj=j+1
aA= *_i32(a,uint32(l))
if aj!=aA{y=y+4
j=aj
goto l
}
aG= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+8)=aG
goto b
f: *_i32(a,uint32(H)+44)=7
goto b
i:I=w
goto j
d:return
m:if uint32(r)<=uint32(g){b=g
z=0
goto g
}
k=g
n:L=int32(*_u8(a,uint32(k)))
N=base.B2i32(L==1)
if L==1{b=k
z=N
goto g
}
if uint32(k)<uint32(r){goto o
}
t=k
p:if uint32(t)<uint32(r){k=t
goto n
}
b=t
z=N
g:if i==K{goto q
}
r:if z==0{goto s
}
P=b+2
Q=int32(*_i8(a,uint32(b)+1))
B=Q&255
if 0<=Q{g=P
h=j
f=b
i=B
goto c
}
c=b+1
R=int32(*_i8(a,uint32(P)))
S=R&255
if 0<=R{goto t
}
T=int32(*_i8(a,uint32(b)+3))
if 0<=T{goto u
}
d=p+8
C=int32(*_i8(a,uint32(c)))
if 0<=C{goto v
}
U=255
V=C&U
W=int32(*_i8(a,uint32(c)+1))
D=W&U
if 0<=W{goto w
}
X=int32(*_i8(a,uint32(c)+2))
n=(X&127|V<<14)&2080895
if 0<=X{goto x
}
Y=int32(*_i8(a,uint32(c)+3))
u=(D<<14|Y&127)&2080895
if 0<=Y{goto y
}
Z=int32(*_u8(a,uint32(c)+4))
E=Z|n<<14
aa=base.I32_extend8_s(Z)
if 0<=aa{goto z
}
ab=int32(*_i8(a,uint32(c)+5))
F=ab&255|u<<14
v=u|n<<7
if 0<=ab{goto A
}
ac=int32(*_i8(a,uint32(c)+6))
ad=ac&255|E<<14
if 0<=ac{goto B
}
af=int32(*_i8(a,uint32(c)+7))
ag=af&255|F<<14
ah=ad&2080895
if 0<=af{goto C
}
ay=int32(*_u8(a,uint32(c)+8))
ai=15
*_i64(a,uint32(d))=base.I64_extend_i32_u(ag<<8&532709120|(ay|ah<<(uint(ai)%32)))|base.I64_extend_i32_u(int32(uint32(aa)>>3)&ai|v<<4)<<32
e=9
a:az= *_i32(a,uint32(p)+8)
g=e+c
h=j
f=b
i=az&2147483647
goto c
o:s=k
D:at=int32(*_i8(a,uint32(s)))
if at<0{goto E
}
F:t=s+1
goto p
E:O=s+1
if uint32(O)<uint32(r){s=O
goto D
}
goto F
q:au= *_i32(a,uint32(l))
if au==1{goto G
}
A=b-f
if A!=0{goto H
}
I:ax= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=ax+A
goto r
G: *_i32(a,uint32(l0)+8)=f
*_i32(a,uint32(l0)+12)=b-f
goto b
H:av= *_i32(a,uint32(l0)+32)
aw= *_i32(a,uint32(l0)+36)
base.MemoryCopy(m,av+aw,f,A)
goto I
s:aF= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+8)=aF
goto b
t:g=b+3
h=j
f=b
i=B<<7&16256|S
goto c
u:g=b+4
h=j
f=b
i=S<<7&16256|B<<14&2080768|T
goto c
v: *_i64(a,uint32(d))=base.I64_extend_i32_u(C)&255
e=1
goto a
w: *_i64(a,uint32(d))=base.I64_extend_i32_u(V<<7&16256|D)
e=2
goto a
x: *_i64(a,uint32(d))=base.I64_extend_i32_u(n|D<<7&16256)
e=3
goto a
y: *_i64(a,uint32(d))=base.I64_extend_i32_u(u|n<<7)
e=4
goto a
z: *_i64(a,uint32(d))=base.I64_extend_i32_u(E|u<<7)|base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
e=5
goto a
A: *_i64(a,uint32(d))=base.I64_extend_i32_u(F|E<<7&266354560)|base.I64_extend_i32_u(int32(uint32(v)>>18))<<32
e=6
goto a
B:ae=7
*_i64(a,uint32(d))=base.I64_extend_i32_u(ad&-266354561|F<<(uint(ae)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(v)>>11))<<32
e=ae
goto a
C: *_i64(a,uint32(d))=base.I64_extend_i32_u(ag&-266354561|ah<<7)|base.I64_extend_i32_u(int32(uint32(v)>>4))<<32
e=8
goto a
}
func Fn24361(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,b,q,r,f,s,h,t,e,u,v,i,w,x,y,z int32
var A,c,B,C,D,E,g,F,j,G,H,I,J,K,L,N int32
var O,k,P,Q,R,S,T,U,V,l,W,X,n,Y,Z,aa int32
var ab,ac,ad,o,ae,af,d int32
p=m.G0
b=p-336
m.G0=b
q=int32(*_u8(a,uint32(l0)+17))
if q&1!=0{goto i
}
f= *_i32(a,uint32(l0)+8)
s=0
*_u8(a,uint32(l2))=uint8(s)
h=7
t= *_i32(a,uint32(f)+160)
if t!= -1{d=h
goto b
}
e=Fn24351(m,l0,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if e!=0{goto j
}
A=int32(*_u8(a,uint32(f)+316))
if A!=5{goto c
}
c= *_i32(a,uint32(l0)+8)
B= *_i32(a,uint32(c)+160)
C= *_i32(a,uint32(c)+28)
D=Fn14018(m,B,c+32,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto k
}
K=int32(*_u8(a,uint32(c)+317))
L=K|8
*_u8(a,uint32(c)+317)=uint8(L)
Fn24352(m,l0,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if l1==0{goto c
}
O=int32(*_u8(a,uint32(l1)+1075))
if O&64==0{goto d
}
k= *_i32(a,uint32(l1)+2064)
if k!=0{goto l
}
m:Q= *_i32(a,uint32(l0))
R= *_i32(a,uint32(Q)+8)
if R<=0{goto d
}
S=int32(*_u8(a,uint32(c)+316))
T= *_i32(a,uint32(c)+160)
U=int32(*_u16(a,uint32(c)+258))
V=int32(*_u16(a,uint32(c)+256))
*_i32(a,uint32(b+52))=V
*_i32(a,uint32(b+48))=c+164
*_i32(a,uint32(b)+44)=U
*_i32(a,uint32(b)+40)=c+210
*_i32(a,uint32(b)+36)=T
if S==5{goto n
}
l=9240204
o: *_i32(a,uint32(b)+32)=l
Fn24491(m,l1,l0,9160991,b+32)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d:X=int32(*_u8(a,uint32(l1)+1075))
if X&64==0{goto c
}
n= *_i32(a,uint32(l1)+2064)
if n!=0{goto p
}
f:Z= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(Z)+8)
if aa<=0{goto c
}
ab= *_i32(a,uint32(f)+160)
ac=int32(*_u16(a,uint32(f)+258))
*_i32(a,uint32(b)+24)=ac
*_i32(a,uint32(b)+20)=f+210
*_i32(a,uint32(b)+16)=ab
Fn24491(m,l1,l0,9534248,b+16)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c:o=1
*_u8(a,uint32(l2))=uint8(o)
ae=int32(*_u8(a,uint32(l0)+17))
af=ae|o
*_u8(a,uint32(l0)+17)=uint8(af)
q:d=0
b:m.G0=b+336
return d
i:r=1
*_u8(a,uint32(l2))=uint8(r)
goto q
a:return 0
j:if l1==0{goto r
}
v=int32(*_u8(a,uint32(l1)+1075))
if v&64==0{goto s
}
i= *_i32(a,uint32(l1)+2064)
if i==0{goto g
}
w= *_i32(a,uint32(i)+4)
if 0<w{goto g
}
d=e
goto b
r:d=e
goto b
s:d=e
goto b
g:x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(x)+8)
if y<=0{goto t
}
*_i32(a,uint32(b)+64)=e
Fn24491(m,l1,l0,9103546,b- -64)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
d=e
goto b
t:d=e
goto b
h:if l1==0{goto c
}
goto d
k:g= *(*int32)(unsafe.Add(a,_consts[101]))
if g==6{goto h
}
if g==26{goto h
}
if l1==0{goto e
}
F=int32(*_u8(a,uint32(l1)+1075))
if F&64==0{goto e
}
j= *_i32(a,uint32(l1)+2064)
if j!=0{goto u
}
v:H=Fn25408(m,g,b+80,256)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+4)=H
*_i32(a,uint32(b))=c+164
Fn24489(m,l1,8622999,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e: *_i32(a,uint32(l1)+1620)=g
d=h
goto b
u:G= *_i32(a,uint32(j)+4)
if G<=0{goto e
}
goto v
l:P= *_i32(a,uint32(k)+4)
if P<=0{goto d
}
goto m
n:l=9321680
goto o
p:Y= *_i32(a,uint32(n)+4)
if Y<=0{goto c
}
goto f
goto f
}
func Fn24436(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,ah,b,N,ai,aj,ak,j,al,q,r,O,P,am,an,s int32
var e,f,ao,ap,Q,t,aq,c,ar,k,as,R,at,au,av,aw int32
var ax,S,l,T,ay,az,aA,aB,aC,n,aD,U,aE,aF,g,u int32
var v,V,W,w,X,aG,h,x,Y,y,z,A,B,Z,aH,aI int32
var aJ,aa,C,D,o,ab,E,F,G,aK,aL,aM,i,aN,ac,aO int32
var H,ad,ae,aP,I,J,aQ,aR,p,aS,aT,aU,aV,d,aW,aX int32
var aY,af,K,aZ,ag int32
_,_=aB,aU
L=0
ah=m.G0
b=ah-176
m.G0=b
N= *_i32(a,uint32(l0)+2060)
if N!=0{goto j
}
ag=L
k:m.G0=b+176
return ag
j:Fn24447(m,l0,2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l0)+1080)
if aj==0{goto l
}
m:am= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=am|4096
an= *(*int32)(unsafe.Add(a,_consts[102]))
s=N
n:e= *_i32(a,uint32(s))
f= *_i32(a,uint32(l0)+1080)
ao=int32(*_u8(a,uint32(f)+1024))
ap=ao&252|int32(uint32(l1)>>5)&2
*_u8(a,uint32(f)+1024)=uint8(ap)
Q=0
if e==Q{d=Q
goto b
}
t=int32(*_u8(a,uint32(e)))
if t==0{d=t
goto b
}
if t!=45{goto e
}
aq=int32(*_u8(a,uint32(e)+1))
if aq!=0{goto e
}
u=0
v=an
o:V=0
if v==V{d=V
goto b
}
W=0
*_u8(a,uint32(b)+31)=uint8(W)
w=b+32
*_i32(a,uint32(w)+12)=5000
*_i32(a,uint32(w)+8)=W
*_i64(a,uint32(w))=0
p:X=Fn24430(m,b+32,v,b+31)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if X!=0{p=X
goto f
}
h= *_i32(a,uint32(b+32))
*_i32(a,uint32(b)+24)=h
x=9361872
Y=11
if h==0{goto q
}
y=int32(*_u8(a,uint32(h)))
if y==0{goto r
}
z=h+1
A=x
B=Y
Z=y
s:aH=int32(*_u8(a,uint32(Z)+uint32(_consts[103])))
aI=int32(*_u8(a,uint32(A)))
aJ=int32(*_u8(a,uint32(aI)+uint32(_consts[103])))
if aH!=aJ{goto t
}
aa=1
C=A+aa
D=B-aa
o=int32(*_u8(a,uint32(z)))
if o==0{E=C
F=o
G=D
goto g
}
ab=1
if B!=ab{z=z+ab
A=C
B=D
Z=o
goto s
}
E=C
F=o
G=D
g:if G==0{goto u
}
aK=int32(*_u8(a,uint32(F)+uint32(_consts[103])))
aL=int32(*_u8(a,uint32(E)))
aM=int32(*_u8(a,uint32(aL)+uint32(_consts[103])))
i=base.B2i32(aK==aM)
d:if i!=0{goto v
}
w:aP= *_i32(a,uint32(b)+24)
I=0
J=Fn24432(m,l0,f,aP,I,I,base.B2i32(i!=I)|(l1&8|6))
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if J!=0{p=J
goto f
}
aR=int32(*_u8(a,uint32(b)+31))
if aR&1==0{goto p
}
p=J
f:Fn25153(m,b+32)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn24433(m,f)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if u==0{d=p
goto b
}
aU=Fn37923(m,u)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
d=p
b:aW= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=aW|4096
aX=int32(*_u8(a,uint32(f)+1024))
aY=aX|1
*_u8(a,uint32(f)+1024)=uint8(aY)
if d!=0{K=d
goto h
}
af= *_i32(a,uint32(s)+4)
if af!=0{s=af
goto n
}
K=0
h:Fn24449(m,l0,2)
a=m.M
aZ=m.ExcPending
if aZ==0{ag=K
goto k
}
a:return 0
x: *_i32(a,uint32(l0)+1080)=0
K=27
goto h
l:ak= *(*int32)(unsafe.Add(a,_consts[104]))
j=m.T0[ak].(func(*base.Module,int32,int32)int32)(m,1,1032)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if j==0{goto x
}
q=L
y:r=q+j
O=0
*_i32(a,uint32(r)+8)=O
*_i32(a,uint32(r)+12)=O
*_i64(a,uint32(r))=0
P=q+16
if P!=1008{q=P
goto y
}
*_i32(a,uint32(l0)+1080)=j
*_i64(a,uint32(j)+1008)=9223372036854775807
goto m
e:c=Fn37934(m,e,9137603)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if c==0{goto z
}
av= *_i32(a,uint32(c)+68)
if av<0{goto A
}
ax=Fn37920(m,c)
a=m.M
S= *_i32(a,uint32(c)+56)
if ax==0{l=S
goto i
}
Fn37921(m,c)
a=m.M
l=S
i:if l<0{goto B
}
T=l
C:ay=Fn14066(m,T,b+32)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay== -1{g=c
goto c
}
aA= *_i32(a,uint32(b)+56)
if aA&61440!=16384{g=c
goto c
}
aB=Fn37923(m,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
n=0
aD=int32(*_u8(a,uint32(l0)+1075))
if aD&64==n{g=n
goto c
}
U= *_i32(a,uint32(l0)+2064)
if U!=0{goto D
}
E: *_i32(a,uint32(b)+16)=e
Fn24489(m,l0,9593712,b+16)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
g=n
c:u=g
v=g
goto o
z:k=0
as=int32(*_u8(a,uint32(l0)+1075))
if as&64==k{d=k
goto b
}
R= *_i32(a,uint32(l0)+2064)
if R!=0{goto F
}
G: *_i32(a,uint32(b))=e
Fn24489(m,l0,9592623,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
d=k
goto b
F:at= *_i32(a,uint32(R)+4)
if at<=0{d=k
goto b
}
goto G
A:aw= *_i32(a,uint32(c)+56)
l=aw
goto i
B: *(*int32)(unsafe.Add(a,_consts[101]))=8
T= -1
goto C
D:aE= *_i32(a,uint32(U)+4)
if aE<=0{g=n
goto c
}
goto E
q:i=base.B2i32(h|x==0)&1
goto d
r:E=x
F=y
G=Y
goto g
t:i=0
goto d
u:i=1
goto d
v:aN= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=aN+11
ac=b+24
aO= *_i32(a,uint32(ac))
H=aO
H:ad=int32(*_u8(a,uint32(H)))
if base.B2i32(ad!=32)&base.B2i32(ad!=9)!=0{goto w
}
ae=H+1
*_i32(a,uint32(ac))=ae
H=ae
goto H
}
func Fn24861(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,c,b,x,y,h,z,i,j,k,l,A,n,B,C,D int32
var E,g,F,G,o,H,I,J,d,K,L,N,O,p,P,q int32
var Q,R,S,T,U,r,s,V,t,W,X,Y,Z,aa,ab,ac int32
var ad,u,ae,af,ag,ah,v,w,ai,aj,ak,e int32
f=m.G0
c=f+ -64
m.G0=c
b=Fn25192(m,l1,8746198)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if b==0{goto h
}
y=int32(*_u8(a,uint32(b)+155))
h=y|64
*_u8(a,uint32(b)+155)=uint8(h)
if l2==0{goto i
}
j=h
j:k=j&251
*_u8(a,uint32(b)+155)=uint8(k)
l=k
k:if l&4==0{goto l
}
if l0==0{goto e
}
A=int32(*_u8(a,uint32(l0)+1075))
if A&64==0{goto e
}
n= *_i32(a,uint32(l0)+2064)
if n!=0{goto m
}
D= *(*int32)(unsafe.Add(a,_consts[105]))
if D<=0{goto e
}
n:Fn24498(m,l0,8737332,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e: *_i32(a,uint32(c)+48)=9191912
g=Fn24833(m,l0,b,8635152,f+-16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if g!=0{goto o
}
if l0==0{goto c
}
s=int32(*_u8(a,uint32(b)+152))
if s==36{goto c
}
V=int32(*_u8(a,uint32(l0)+1075))
if V&64==0{goto c
}
t= *_i32(a,uint32(l0)+2064)
if t!=0{goto p
}
Y= *(*int32)(unsafe.Add(a,_consts[105]))
if Y<=0{goto c
}
q: *_i32(a,uint32(c)+4)=9191912
Z= *_i32(a,uint32(s<<2)+uint32(_consts[106]))
*_i32(a,uint32(c))=Z
Fn24498(m,l0,9158798,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c:ab=36
*_u8(a,uint32(b)+152)=uint8(ab)
r:if l0==0{goto b
}
ac=int32(*_u8(a,uint32(b)+155))
if ac&64==0{goto b
}
ad=int32(*_u8(a,uint32(l0)+1075))
if ad&64==0{goto b
}
u= *_i32(a,uint32(l0)+2064)
if u!=0{goto s
}
ag= *(*int32)(unsafe.Add(a,_consts[105]))
if ag<=0{goto b
}
t:Fn24498(m,l0,8903789,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b:v=0
w=1
ai=Fn24830(m,l0,b,w,w)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{e=v
goto g
}
ak=int32(*_u8(a,uint32(b)+152))
if ak!=0{goto r
}
e=v
g:m.G0=c- -64
return e
a:return 0
h:e=2
goto g
i:z= *_i32(a,uint32(b)+8)
i=int32(*_u8(a,uint32(b)+155))
if base.B2i32(z!=0)==0{l=i
goto k
}
j=i
goto j
l:e=0
goto g
m:B= *_i32(a,uint32(n)+4)
if B<=0{goto e
}
C= *(*int32)(unsafe.Add(a,_consts[105]))
if 0<C{goto n
}
goto e
o:if uint32(g)<=101{goto u
}
o=8646096
v: *_i32(a,uint32(c)+32)=o
Fn24486(m,l0,8628339,f+-32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=int32(*_u8(a,uint32(b)+155))
J=I&251
*_u8(a,uint32(b)+155)=uint8(J)
d= *_i32(a,uint32(l0)+16)
if d==0{goto f
}
switch int32(1){case 0:goto w
case 1:goto x
case 2:goto y
default:}
f:if l0==0{goto d
}
p=int32(*_u8(a,uint32(b)+152))
if p==0{goto d
}
P=int32(*_u8(a,uint32(l0)+1075))
if P&64==0{goto d
}
q= *_i32(a,uint32(l0)+2064)
if q!=0{goto z
}
S= *(*int32)(unsafe.Add(a,_consts[105]))
if S<=0{goto d
}
A: *_i32(a,uint32(c)+20)=9237888
T= *_i32(a,uint32(p<<2)+uint32(_consts[106]))
*_i32(a,uint32(c)+16)=T
Fn24498(m,l0,9158798,f+-48)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d:r=0
*_u8(a,uint32(b)+152)=uint8(r)
e=r
goto g
u:G= *_i32(a,uint32(g<<2)+uint32(_consts[107]))
o=G
goto v
y:N=Fn24323(m,d)
a=m.M
if N!=0{goto f
}
O= *_i32(a,uint32(d)+440)
*_i32(a,uint32(d)+440)=O|4
goto f
x:L= *_i32(a,uint32(d)+440)
*_i32(a,uint32(d)+440)=L|4
goto f
w:K= *_i32(a,uint32(d)+440)
*_i32(a,uint32(d)+440)=K& -5
goto f
z:Q= *_i32(a,uint32(q)+4)
if Q<=0{goto d
}
R= *(*int32)(unsafe.Add(a,_consts[105]))
if 0<R{goto A
}
goto d
p:W= *_i32(a,uint32(t)+4)
if W<=0{goto c
}
X= *(*int32)(unsafe.Add(a,_consts[105]))
if 0<X{goto q
}
goto c
s:ae= *_i32(a,uint32(u)+4)
if ae<=0{goto b
}
af= *(*int32)(unsafe.Add(a,_consts[105]))
if 0<af{goto t
}
goto b
goto b
}
func Fn24879(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,N,O,b,s,t,P,Q,R,S,T,U,d,V,u,W int32
var X,v,Y,Z,aa,i,l,ab,ac,ad,ae,af,w,x,ag,f int32
var ah,ai,j,g,y,aj,ak,z,al,n,A,B,am,C,an,c int32
var ao,ap,aq,ar,as,k,o,D,at,p,E,F,au,G,av,h int32
var aw,H,ax,I,ay,e int32
var q,J,r,K int64
L=m.G0
N=m.G4
if L-N<65536{goto g
}
O=m.G0
b=O-32
m.G0=b
s= *_i32(a,uint32(l0)+1956)
t= *_i32(a,uint32(l0)+1952)
*_i32(a,uint32(b)+24)=0
P=1
*_u8(a,uint32(l1))=uint8(P)
if s!=0{goto h
}
S= *(*int32)(unsafe.Add(a,_consts[108]))
T=m.T0[S].(func(*base.Module,int32)int32)(m,t)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d=T
i:if d==0{goto j
}
V=Fn37997(m,d)
a=m.M
if uint32(V)<=2{goto k
}
v=Fn24527(m,d+2,0,b+24,b+20,4)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *(*int32)(unsafe.Add(a,_consts[109]))
m.T0[Z].(func(*base.Module,int32))(m,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if v!=0{e=v
goto c
}
i= *_i32(a,uint32(b)+24)
l= *_i32(a,uint32(b)+20)
ab=Fn37982(m,i,13,l)
a=m.M
if ab==0{goto l
}
m:ad= *(*int32)(unsafe.Add(a,_consts[109]))
m.T0[ad].(func(*base.Module,int32))(m,i)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn24486(m,l0,9024814,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
e=3
c:m.G0=b+32
return e
g:base.Wasm_trap_unreachable()
for{}
h: *_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=t
Q=Fn24729(m,8607221,b)
a=m.M
R=m.ExcPending
if R==0{d=Q
goto i
}
a:return 0
j:e=27
goto c
e:ag=m.G0
f=ag-16
m.G0=f
ah= *_i32(a,uint32(l0)+16)
ai= *_i32(a,uint32(ah)+216)
j=w
g=x
n:if g==0{goto o
}
y=Fn25145(m,l0,j,g,0,f+12)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if y!=0{c=y
goto b
}
ak= *_i32(a,uint32(f)+12)
z=Fn25019(m,l0,4,j,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if z!=0{c=z
goto b
}
n= *_i32(a,uint32(f)+12)
if uint32(g)<uint32(n){goto p
}
A=g-n
if A==0{goto q
}
B=28
am=Fn24802(m,l0)
a=m.M
q=Fn24396(m,l0,am)
a=m.M
if q<0{c=B
goto b
}
if q==0{goto r
}
J=q
s:C=Fn24986(m,-1,ai,J)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if C<0{goto t
}
if C!=0{j=j+n
g=A
goto n
}
c=B
b:m.G0=f+16
ao= *_i32(a,uint32(b)+24)
ap= *(*int32)(unsafe.Add(a,_consts[109]))
m.T0[ap].(func(*base.Module,int32))(m,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if c!=0{h=c
goto d
}
ar= *_i32(a,uint32(l0)+16)
as= *_i32(a,uint32(ar)+216)
k=2
o=9836296
u:D=Fn25145(m,l0,o,k,0,b+28)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if D!=0{h=D
goto d
}
p= *_i32(a,uint32(b)+28)
if uint32(k)<uint32(p){goto f
}
E=k-p
if E==0{goto f
}
F=28
au=Fn24802(m,l0)
a=m.M
r=Fn24396(m,l0,au)
a=m.M
if r<0{h=F
goto d
}
if r==0{goto v
}
K=r
w:G=Fn24986(m,-1,as,K)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if G<0{goto x
}
if G!=0{k=E
o=o+p
goto u
}
h=F
d:Fn24486(m,l0,8462290,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
e=h
goto c
k:u=0
*_i32(a,uint32(b)+20)=u
W= *(*int32)(unsafe.Add(a,_consts[109]))
m.T0[W].(func(*base.Module,int32))(m,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
w=9844351
x=u
goto e
l:ac=Fn37982(m,i,10,l)
a=m.M
if ac==0{w=i
x=l
goto e
}
goto m
o:c=0
goto b
p:c=0
goto b
q:c=0
goto b
r:J=9223372036854775807
goto s
t:c=55
goto b
f:H=Fn25019(m,l0,4,9836296,2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if H!=0{e=H
goto c
}
I=0
Fn25142(m,l0,I,-1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
e=I
goto c
v:K=9223372036854775807
goto w
x:h=55
goto d
}
func Fn25301(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,K,b,f,h,L,N,s,t,g,O,d,P,u,v,i int32
var Q,R,S,w,x,y,T,U,z,j,V,W,X,A,B,C int32
var Y,Z,D,aa,ab,ac,n,c,ad,ae,E,af,ag,ah,ai,F int32
var aj,o,ak,p,al,am,an,ao,ap,G,aq,ar,as,k,at,au int32
var q,av,aw,ax,ay,az,H,I,aA,l,aB,aC,e,aD,J,aE int32
var aF,aG,aH,aI,aJ int32
_,_,_,_,_=al,an,aq,av,ax
r=0
K=m.G0
b=K-320
m.G0=b
*_i32(a,uint32(l4))=r
f= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(f)+32)
Fn17914(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(f)+120)=0
N= *_i32(a,uint32(h)+4)
s=2147483647
if uint32(s)<=uint32(l3){goto n
}
t=l3
o:g=Fn16457(m,N,l2,t)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if 0<g{goto p
}
d= *_i32(a,uint32(h)+4)
if d!=0{goto q
}
c=base.B2i32(g<=0)
b:switch c{case 0:goto c
default:case 2:H=1
goto i
case 3:goto r
case 6:goto s
}
F=81
aj= *_i32(a,uint32(h)+12)
if aj==F{l=F
goto e
}
o=Fn17917(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if g|o!=0{goto t
}
if c!=5{goto c
}
k= *_i32(a,uint32(h)+12)
if k==81{l=k
goto e
}
if k!=0{e=k
goto d
}
at=int32(*_u8(a,uint32(f)+124))
if at&1!=0{goto u
}
q= *(*int32)(unsafe.Add(a,_consts[101]))
if q!=0{goto v
}
ax=Fn24725(m,b- -64,256,8406351,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
w: *_i32(a,uint32(b)+52)=q
*_i32(a,uint32(b)+48)=b- -64
Fn24486(m,l1,9098958,b+48)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
e=56
d:if l1==0{goto f
}
aD=int32(*_u8(a,uint32(l1)+1075))
if aD&64==0{goto f
}
J= *_i32(a,uint32(l1)+2064)
if J!=0{goto x
}
j:aF= *_i32(a,uint32(l0))
aG= *_i32(a,uint32(aF)+8)
if aG<=0{goto f
}
aH=int32(*_u8(a,uint32(f)+124))
aI= *_i32(a,uint32(l4))
*_i32(a,uint32(b)+8)=aI
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=l3
*_i32(a,uint32(b)+12)=int32(uint32(aH)>>2)&1
Fn24491(m,l1,l0,9534076,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
f:m.G0=b+320
return e
a:return 0
n:t=s
goto o
p: *_i32(a,uint32(l4))=g
e=r
goto d
e:aB=int32(*_u8(a,uint32(f)+124))
aC=aB&251
*_u8(a,uint32(f)+124)=uint8(aC)
e=l
goto d
c:I=0
aA= *_i32(a,uint32(l4))
if aA!=0{e=I
goto d
}
l=I
goto e
i: *_i32(a,uint32(f)+120)=H
l=81
goto e
r:H=2
goto i
s:if l1==0{goto c
}
ad=int32(*_u8(a,uint32(l0)+16))
if ad!=0{goto c
}
ae=int32(*_u8(a,uint32(l1)+1075))
if ae&64==0{goto c
}
E= *_i32(a,uint32(l1)+2064)
if E!=0{goto y
}
z:ag= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(ag)+8)
if ah<=0{goto c
}
Fn24491(m,l1,l0,8410257,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto c
q:if 0<g{n=0
goto g
}
P= *_i32(a,uint32(d))
if P!=0{goto A
}
u= *_i32(a,uint32(d)+124)
switch u-1{case 0:n=u
goto g
case 1:goto h
default:}
v= *_i32(a,uint32(d)+52)
if v==3{goto B
}
z=v
C:if z==2{goto D
}
E:Z= *_i32(a,uint32(d)+52)
D=Z-4
if uint32(D)<5{goto F
}
k:aa=int32(*_u8(a,uint32(d)+72))
if aa&2==0{goto h
}
ab= *_i32(a,uint32(d)+304)
if ab!=0{goto h
}
c=6
goto b
g:c=n
goto b
A:c=1
goto b
F:ac=int32(*_u8(a,uint32(D)+uint32(_consts[110])))
n=ac
goto g
h:c=5
goto b
B:i= *_i32(a,uint32(d)+40)
Q=Fn17203(m,i,1)
a=m.M
if Q!=0{goto G
}
R=Fn17203(m,i,2)
a=m.M
if R!=0{goto H
}
S=Fn17203(m,i,4)
a=m.M
if S!=0{goto I
}
T= *_i32(a,uint32(d))
if T!=0{goto k
}
U= *_i32(a,uint32(d)+52)
z=U
goto C
G:c=2
goto b
H:c=3
goto b
I:w= *_i32(a,uint32(i)+32)
if w==3{goto J
}
x=5
K:if w==2{goto L
}
y=x
M:c=y
goto b
J:x=8
goto K
L:y=7
goto M
D:j= *_i32(a,uint32(d)+44)
V=Fn17203(m,j,2)
a=m.M
if V!=0{goto N
}
W=Fn17203(m,j,1)
a=m.M
if W!=0{goto O
}
X=Fn17203(m,j,4)
a=m.M
if X!=0{goto P
}
Y= *_i32(a,uint32(d))
if Y!=0{goto k
}
goto E
N:c=3
goto b
O:c=2
goto b
P:A= *_i32(a,uint32(j)+32)
if A==3{goto Q
}
B=5
R:if A==2{goto S
}
C=B
T:c=C
goto b
Q:B=8
goto R
S:C=7
goto T
y:af= *_i32(a,uint32(E)+4)
if af<=0{goto c
}
goto z
t:p= *(*int32)(unsafe.Add(a,_consts[101]))
if o!=0{goto U
}
if c!=5{goto l
}
if p==0{goto l
}
an=Fn25408(m,p,b- -64,256)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
m: *_i32(a,uint32(b)+20)=p
*_i32(a,uint32(b)+16)=b- -64
Fn24486(m,l1,9098958,b+16)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
e=56
goto d
U:al=Fn25277(m,o,b- -64,256)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto m
l:if uint32(c)<=11{goto V
}
G=8707908
W: *_i32(a,uint32(b)+32)=G
aq=Fn24725(m,b- -64,256,8635152,b+32)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto m
V:ap= *_i32(a,uint32(c<<2)+uint32(_consts[111]))
G=ap
goto W
u:Fn24486(m,l1,8406351,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
e=56
goto d
v:av=Fn25408(m,q,b- -64,256)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto w
x:aE= *_i32(a,uint32(J)+4)
if aE<=0{goto f
}
goto j
goto j
}
func Fn25890(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,U,e,y,z,n,A,V,W,X,o,Y,b,h,B,C int32
var D,i,Z,k,aa,E,F,G,ab,p,H,ac,f,g,c,I int32
var q,ad,J,ae,K,d,l,af,ag,r,L,ah,s,ai,N,aj int32
var t,ak,O,al,P,u,am,j,Q,v,an,R,S,w,T,ao int32
var ap,aq int32
_,_=aa,an
x=0
if l2==x{goto b
}
if l0==0{goto b
}
if l1==0{goto b
}
U= *_i32(a,uint32(l1)+92)
e= *_i32(a,uint32(l1)+88)
if U-e<=0{goto f
}
o=x
g:Y= *_i32(a,uint32(l1)+96)
b=l2
h=e
B=1
h:C=b+4
D= *_i32(a,uint32(C))
if D==0{w=h
goto c
}
i= *_i32(a,uint32(b))
if uint32(i-3)<=4294967291{goto i
}
k=Fn37997(m,D)
a=m.M
aa=base.B2i32(i<=0)
if i<=0{goto j
}
F=0
G= *_i32(a,uint32(b+20))
if G!=0{goto k
}
p=F
l:H= *_i32(a,uint32(b+24))
if H==0{f=p
g=F
goto d
}
ac=Fn37997(m,H)
a=m.M
f=p
g=ac
d:c=Y+h*28
I=b+8
q= *_i32(a,uint32(I))
if q!=0{goto m
}
n:if i<=0{goto o
}
J=1
p:K=J
d=0
q: *_i32(a,uint32(c))=K
l=Fn25827(m,l0,f+k+g+d+4)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(c)+4)=l
if l==0{goto r
}
if k!=0{goto s
}
t:r=l+k
L=0
*_u8(a,uint32(r))=uint8(L)
ah= *_i32(a,uint32(b))
if L<ah{goto u
}
*_i64(a,uint32(c)+20)=0
P=r
v:u=P+1
*_i32(a,uint32(c)+8)=u
if d==0{goto e
}
if d==0{goto e
}
am= *_i32(a,uint32(I))
base.MemoryCopy(m,u,am,d)
e:j=0
*_u8(a,uint32(u+d))=uint8(j)
Q=h+1
*_i32(a,uint32(l1)+88)=Q
v= *_i32(a,uint32(c))
an=base.B2i32(j<v)
if j<v{goto w
}
R=j
x: *_i32(a,uint32(c)+16)=R
if j<v{goto y
}
S=d
z: *_i32(a,uint32(c)+12)=S
w=Q
c:T=B-1
if T!=0{b=b+28
h=w
B=T
goto h
}
Fn25824(m,l0,o)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
b:return 0
r:Fn25817(m,l0,8402256)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn25824(m,l0,o)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
return 1
f:if e^2147483647!=0{goto A
}
B:Fn25817(m,l0,8572486)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return 1
C: *_i32(a,uint32(l1)+96)=A
*_i32(a,uint32(l1)+92)=n
X= *_i32(a,uint32(l1)+200)
*_i32(a,uint32(l1)+200)=X|16384
o=y
goto g
A:y= *_i32(a,uint32(l1)+96)
z=e+1
if 2147483639<=z{goto D
}
n=z&-8+8
E:A=Fn25828(m,l0,y,e,n-e,28)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if A!=0{goto C
}
goto B
D:n=2147483647
goto E
a:return 0
i:Fn25817(m,l0,8961186)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
w=h
goto c
j:E=0
f=E
g=E
goto d
k:ab=Fn37997(m,G)
a=m.M
p=ab
goto l
F:ae=Fn37997(m,q)
a=m.M
K=i
d=ae
goto q
m:ad=int32(*_u8(a,uint32(q)))
if ad!=0{goto F
}
goto n
o:J= -1
goto p
s:ag= *_i32(a,uint32(C))
base.MemoryCopy(m,l,ag,k)
goto t
u:s=r+1
*_i32(a,uint32(c)+20)=s
if f!=0{goto G
}
H:N=s+f
aj=0
*_u8(a,uint32(N))=uint8(aj)
t=N+1
*_i32(a,uint32(c)+24)=t
if g!=0{goto I
}
J:O=t+g
al=0
*_u8(a,uint32(O))=uint8(al)
P=O
goto v
G:ai= *_i32(a,uint32(b+20))
base.MemoryCopy(m,s,ai,f)
goto H
I:ak= *_i32(a,uint32(b+24))
base.MemoryCopy(m,t,ak,g)
goto J
w:R=d
goto x
y:S=0
goto z
}
func Fn27132(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var b,aG,aH,aI,aJ,c,L,N,aK,O,P,Q,aL,R,aM,d int32
var e,S,aN,t,aO,aP,f,u,T,U,V,aQ,g,aR,h,aS int32
var aT,aU,aV,W,aW,aX,X,aY,aZ,v,w,Y,x,y,Z,aa int32
var a0,a1,a2,a3,a4,a5,ab,ac,ad,z,A,a6,ae,af,B,ag int32
var i,ah,ai,a7,aj,ak,al,C,j,k,am,an,a8,a9,l,ao int32
var ap,ba,bb,aq,bc,n,bd,o,ar,as,at,be,p,bf,q,bg int32
var bh,bi,bj,au,bk,bl,av,bm,bn,D,E,aw,F,G,ax,ay int32
var az,aA,aB,bo,r,bp,s,bq,br,bs,bt,aC,bu,bv,aD,bw int32
var bx,H,I,aE,J,K,aF,by int32
b=l2
aG=m.G0
aH=m.G4
if aG-aH<65536{goto c
}
aI=m.G0
m.G0=aI-32
aJ= *_i32(a,uint32(l0)+uint32(_consts[112]))
c=int32(*_u8(a,uint32(l1)))
L=int32(*_u8(a,uint32(c)+uint32(_consts[113])))
N= *_i32(a,uint32(l0)+4092)
if N<0{goto d
}
O=L
e:P=int32(*_u8(a,uint32(c)+uint32(_consts[114])))
Q= *_i32(a,uint32(l0)+4084)
if Q<0{goto f
}
R=P
g:if O>>2<=l4{goto a
}
if R>>2<=l5{goto a
}
aM=int32(*_u8(a,uint32(c)+uint32(_consts[115])))
d=int32(*_u8(a,uint32(aM)+uint32(_consts[116])))
e=2
S=d<<(uint(e)%32)
aN= *_i32(a,uint32(S)+uint32(_consts[117]))
t=aN-e
aO=int32(*_u8(a,uint32(c)+uint32(_consts[118])))
aP= *_i32(a,uint32(S)+uint32(_consts[119]))
f=aP-e
u=aO-f
if l3==e{goto h
}
if b!=0{goto i
}
ag=0
j:i=aJ+ag*6
ah=i+11654
ai=Fn27039(m,l6+8,ah,2)
a=m.M
a7=int32(*_u8(a,uint32(l6)+32))
if a7!=0{goto k
}
l:if ai!=0{goto m
}
ar=2
as=d<<(uint(ar)%32)
at=b<<(uint(ar)%32)
be= *_i32(a,uint32(at)+uint32(_consts[120]))
p=0
n:if p<be{goto o
}
*_u8(a,uint32(l1)+133)=uint8(b)
bi= *_i32(a,uint32(l0)+uint32(_consts[121]))
bj= *_i32(a,uint32(l0)+uint32(_consts[122]))
au=b<<2
bk= *_i32(a,uint32(au)+uint32(_consts[123]))
bl= *_i32(a,uint32(au)+uint32(_consts[124]))
av=int32(*_u8(a,uint32(b)+uint32(_consts[125])))
bm=int32(*_u8(a,uint32(av)+uint32(_consts[126])))
bn=int32(*_u8(a,uint32(av)+uint32(_consts[127])))
D=bj+l4
E=bn
p:if E!=0{goto q
}
F=bi+l5
G=bm
r:if G!=0{goto s
}
a:by=m.G0
m.G0=by+32
return
c:base.Wasm_trap_unreachable()
for{}
d:aK= *_i32(a,uint32(l0+24))
O=N>>(uint(aK+3)%32)+L
goto e
f:aL= *_i32(a,uint32(l0+20))
R=Q>>(uint(aL+3)%32)+P
goto g
t:ay=0
az=2
aA=d<<(uint(az)%32)
aB=b<<(uint(az)%32)
bo= *_i32(a,uint32(aB)+uint32(_consts[120]))
r=ay
u:if r<bo{goto v
}
*_u8(a,uint32(l1)+133)=uint8(l)
bs= *_i32(a,uint32(l0)+uint32(_consts[121]))
bt= *_i32(a,uint32(l0)+uint32(_consts[122]))
aC=l<<2
bu= *_i32(a,uint32(aC)+uint32(_consts[123]))
bv= *_i32(a,uint32(aC)+uint32(_consts[124]))
aD=int32(*_u8(a,uint32(b)+uint32(_consts[125])))
bw=int32(*_u8(a,uint32(aD)+uint32(_consts[126])))
bx=int32(*_u8(a,uint32(aD)+uint32(_consts[127])))
H=bt+l4
I=bx
w:if I!=0{goto x
}
J=bs+l5
K=bw
y:if K!=0{goto z
}
goto a
h:T=2
U=d<<(uint(T)%32)
V=b<<(uint(T)%32)
aQ= *_i32(a,uint32(V)+uint32(_consts[120]))
g=0
A:if g<aQ{goto B
}
*_u8(a,uint32(l1)+133)=uint8(b)
aU= *_i32(a,uint32(l0)+uint32(_consts[121]))
aV= *_i32(a,uint32(l0)+uint32(_consts[122]))
W=b<<2
aW= *_i32(a,uint32(W)+uint32(_consts[123]))
aX= *_i32(a,uint32(W)+uint32(_consts[124]))
X=int32(*_u8(a,uint32(b)+uint32(_consts[125])))
aY=int32(*_u8(a,uint32(X)+uint32(_consts[126])))
aZ=int32(*_u8(a,uint32(X)+uint32(_consts[127])))
v=aV+l4
w=aZ
C:if w!=0{goto D
}
x=aU+l5
y=aY
E:if y!=0{goto F
}
goto a
B:aR= *_i32(a,uint32(V)+uint32(_consts[128]))
h=0
G:if!(aR<=h){*_u8(a,uint32(int32(int64(l1+134)+int64((l4+g)>>(uint(t)%32)<<(uint(u)%32)))+(h+l5)>>(uint(f)%32)))=uint8(b)
aT= *_i32(a,uint32(U)+uint32(_consts[128]))
h=aT+h
goto G
}
aS= *_i32(a,uint32(U)+uint32(_consts[120]))
g=aS+g
goto A
D: *_u8(a,uint32(v))=uint8(aW)
Y=1
v=v+Y
w=w-Y
goto C
F: *_u8(a,uint32(x))=uint8(aX)
Z=1
x=x+Z
y=y-Z
goto E
i:aa=b<<2
a0=int32(*_u8(a,uint32(aa)+uint32(_consts[123])))
a1= *_i32(a,uint32(l0)+uint32(_consts[122]))
a2=int32(*_u8(a,uint32(a1+l4)))
a3=int32(*_u8(a,uint32(aa)+uint32(_consts[124])))
a4= *_i32(a,uint32(l0)+uint32(_consts[121]))
a5=int32(*_u8(a,uint32(a4+l5)))
ab=63
ac=int32(*_u8(a,uint32(c)+uint32(_consts[114])))
ad=int32(*_u8(a,uint32(c)+uint32(_consts[113])))
if uint32(ad)<uint32(ac){goto H
}
z=ad
I:if base.I32_popcnt(z)!=1{B=ab
goto b
}
A=base.I32_ctz(z)-3
if 4<uint32(A){B=ab
goto b
}
a6=int32(*_u8(a,uint32(b)+uint32(_consts[129])))
ae=3
af=base.I32_wrap_i64(int64(base.Ui64(int64(17247175169))>>(uint(base.I64_extend_i32_u(A<<(uint(ae)%32)))%64)))
B=((base.B2i32(A!=0)&base.B2i32(a6!=af&7)-af<<1)*ae+24)&255
b:ag=base.B2i32(uint32(a2)<uint32(a0))+base.B2i32(uint32(a5)<uint32(a3))+B
goto j
H:z=ac
goto I
k:aj=4
ak=int32(*_u16(a,uint32(i)+uint32(_consts[130])))
al=int32(uint32(ak)>>(uint(aj)%32))+aj
C=0
j=ah
J:k=int32(*_u16(a,uint32(j)))
if C<base.I32_extend8_s(ai){goto K
}
am=k-int32(uint32(k)>>(uint(al)%32))
L: *_u16(a,uint32(j))=uint16(am)
an=C+1
if 1!=an{C=an
j=j+2
goto J
}
a8=int32(*_u16(a,uint32(i)+uint32(_consts[130])))
a9=a8+base.B2i32(uint32(ak)<32)
*_u16(a,uint32(i)+uint32(_consts[130]))=uint16(a9)
goto l
K:am=k+(32768-k)>>(uint(al)%32)
goto L
m:l=int32(*_u8(a,uint32(b)+uint32(_consts[116])))
if int32(1)<<(uint(b)%32)&99!=0{goto t
}
ao=2
ap=l<<(uint(ao)%32)
ba= *_i32(a,uint32(ap)+uint32(_consts[120]))
bb= *_i32(a,uint32(ap)+uint32(_consts[128]))
aq=b<<(uint(ao)%32)
bc= *_i32(a,uint32(aq)+uint32(_consts[120]))
n=0
M:if bc<=n{goto a
}
bd= *_i32(a,uint32(aq)+uint32(_consts[128]))
o=0
N:if!(bd<=o){Fn27132(m,l0,l1,l,l3+1,l4+n,o+l5,l6)
a=m.M
o=o+bb
goto N
}
n=n+ba
goto M
o:bf= *_i32(a,uint32(at)+uint32(_consts[128]))
q=0
O:if!(bf<=q){*_u8(a,uint32(int32(int64(l1+134)+int64((l4+p)>>(uint(t)%32)<<(uint(u)%32)))+(q+l5)>>(uint(f)%32)))=uint8(b)
bh= *_i32(a,uint32(as)+uint32(_consts[128]))
q=bh+q
goto O
}
bg= *_i32(a,uint32(as)+uint32(_consts[120]))
p=bg+p
goto n
q: *_u8(a,uint32(D))=uint8(bk)
aw=1
D=D+aw
E=E-aw
goto p
s: *_u8(a,uint32(F))=uint8(bl)
ax=1
F=F+ax
G=G-ax
goto r
v:bp= *_i32(a,uint32(aB)+uint32(_consts[128]))
s=0
P:if!(bp<=s){*_u8(a,uint32(int32(int64(l1+134)+int64((l4+r)>>(uint(t)%32)<<(uint(u)%32)))+(s+l5)>>(uint(f)%32)))=uint8(ay)
br= *_i32(a,uint32(aA)+uint32(_consts[128]))
s=br+s
goto P
}
bq= *_i32(a,uint32(aA)+uint32(_consts[120]))
r=bq+r
goto u
x: *_u8(a,uint32(H))=uint8(bu)
aE=1
H=H+aE
I=I-aE
goto w
z: *_u8(a,uint32(J))=uint8(bv)
aF=1
J=J+aF
K=K-aF
goto y
}
func Fn30018(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var g,d,e,A,B,C,D,E,F,G,H,I,J,K,n,o int32
var h,i,p,j,k,f,b,l,c,L,N,O,q,P,Q,r int32
var R,S,s,T,U,t,V,W,u,X,Y,v int32
var w,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,x,y,aj,ak,al float64
var am,an,ao,ap,aq,ar,as,at,au,z float64
_,_=A,L
g=3
w=float64(0)
for{d=32
e=16
A=28239624
B= *(*int32)(unsafe.Add(a,_consts[131]))
Z=m.T0[B].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,l0,d,l1,d,3,g,e,e)
a=m.M
C= *(*int32)(unsafe.Add(a,_consts[131]))
aa=m.T0[C].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,l0,d,l1,d,4,g,e,e)
a=m.M
D= *(*int32)(unsafe.Add(a,_consts[131]))
ab=m.T0[D].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,l0,d,l1,d,5,g,e,e)
a=m.M
E= *(*int32)(unsafe.Add(a,_consts[131]))
ac=m.T0[E].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,l0,d,l1,d,6,g,e,e)
a=m.M
F= *(*int32)(unsafe.Add(a,_consts[131]))
ad=m.T0[F].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,l0,d,l1,d,7,g,e,e)
a=m.M
G= *(*int32)(unsafe.Add(a,_consts[131]))
ae=m.T0[G].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,l0,d,l1,d,8,g,e,e)
a=m.M
H= *(*int32)(unsafe.Add(a,_consts[131]))
af=m.T0[H].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,l0,d,l1,d,9,g,e,e)
a=m.M
I= *(*int32)(unsafe.Add(a,_consts[131]))
ag=m.T0[I].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,l0,d,l1,d,10,g,e,e)
a=m.M
J= *(*int32)(unsafe.Add(a,_consts[131]))
ah=m.T0[J].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,l0,d,l1,d,11,g,e,e)
a=m.M
K= *(*int32)(unsafe.Add(a,_consts[131]))
ai=m.T0[K].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,l0,d,l1,d,12,g,e,e)
a=m.M
x=base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(w,Z),aa),ab),ac),ad),ae),af),ag),ah),ai)
n=g+1
if n!=13{g=n
w=x
continue
}
break
break
}
o=24
h=l1+o
i=l0+o
p=16
j=l1+p
k=l0+p
f=1
y=x
for{b=32
l=1
c=8
L=28239624
N= *(*int32)(unsafe.Add(a,_consts[131]))
aj=m.T0[N].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,k,b,j,b,f,l,c,c)
a=m.M
O= *(*int32)(unsafe.Add(a,_consts[131]))
ak=m.T0[O].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,i,b,h,b,f,l,c,c)
a=m.M
q=2
P= *(*int32)(unsafe.Add(a,_consts[131]))
al=m.T0[P].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,k,b,j,b,f,q,c,c)
a=m.M
Q= *(*int32)(unsafe.Add(a,_consts[131]))
am=m.T0[Q].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,i,b,h,b,f,q,c,c)
a=m.M
r=3
R= *(*int32)(unsafe.Add(a,_consts[131]))
an=m.T0[R].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,k,b,j,b,f,r,c,c)
a=m.M
S= *(*int32)(unsafe.Add(a,_consts[131]))
ao=m.T0[S].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,i,b,h,b,f,r,c,c)
a=m.M
s=4
T= *(*int32)(unsafe.Add(a,_consts[131]))
ap=m.T0[T].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,k,b,j,b,f,s,c,c)
a=m.M
U= *(*int32)(unsafe.Add(a,_consts[131]))
aq=m.T0[U].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,i,b,h,b,f,s,c,c)
a=m.M
t=5
V= *(*int32)(unsafe.Add(a,_consts[131]))
ar=m.T0[V].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,k,b,j,b,f,t,c,c)
a=m.M
W= *(*int32)(unsafe.Add(a,_consts[131]))
as=m.T0[W].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,i,b,h,b,f,t,c,c)
a=m.M
u=6
X= *(*int32)(unsafe.Add(a,_consts[131]))
at=m.T0[X].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,k,b,j,b,f,u,c,c)
a=m.M
Y= *(*int32)(unsafe.Add(a,_consts[131]))
au=m.T0[Y].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)float64)(m,i,b,h,b,f,u,c,c)
a=m.M
z=base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_add(y,aj),ak),al),am),an),ao),ap),aq),ar),as),at),au)
v=f+l
if v!=7{f=v
y=z
continue
}
break
break
}
return z
}
func Fn30135(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var a5,c,ah,a6,B,C,D,h,ai,s,a7,aj,t,ak,a8,f int32
var a9,ba,al,bb,bc,bd,E,be,bf,bg,bh,bi,bj,e,F,bk int32
var am,an,bl,bm,g,bn,bo,bp,j,bq,k,br,d,ao,u,v int32
var ap,bs,aq,ar,G,as,at,au,l,bt,bu,bv,bw,av,bx,aw int32
var ax,by,H,ay,az,bz,I,bA,n,bB,bC,bD,bE,aA,o,bF int32
var aB,aC,i,aD,aE,aF,aG,aH,b,J,aI,K,L,N,bG,bH int32
var aJ,O,bI,aK,aL,P,bJ,aM,Q,R,w,S,bK,bL,bM,aN int32
var aO,bN,aP,T,bO,aQ,aR,U,bP,aS,V,W,x,X,bQ,bR int32
var bS,aT,aU,bT,aV,Y,Z,p,bU,bV,aW,bW,aa int32
var ab,q,y,aX,r,ac,ad,z,aY,ae,A,af,aZ,a0,a1,ag int64
var a2,a3,a4 float32
_=a8
a5=m.G0
c=a5-320
m.G0=c
ah= *_i32(a,uint32(l4<<2)+uint32(_consts[132]))
if ah==0{goto o
}
m.T0[ah].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,l1,l2,l1,l7)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
B=l7
p:C=l1*l2
D=0
if l3==D{goto q
}
h=c+8
ab=0
*_i64(a,uint32(h)+16)=ab
*_i64(a,uint32(h)+8)=ab
*_i64(a,uint32(h))=ab
ai=int32(uint32(C)>>3)&-1024+1024
s=Fn30193(m,1,ai)
a=m.M
if s==0{goto r
}
a7= *_i32(a,uint32(h)+8)
Fn38023(m,a7)
a=m.M
*_i32(a,uint32(h)+16)=s+ai
*_i32(a,uint32(h)+12)=s
*_i32(a,uint32(h)+8)=s
aj=1
s:if aj==0{goto a
}
t=c+32
if t!=0{goto t
}
u: *_i32(a,uint32(c)+44)=l2
*_i32(a,uint32(c)+40)=l1
*_i32(a,uint32(c)+32)=1
*_i32(a,uint32(c)+120)=l8+36
f=c+32
if f==0{goto v
}
a9= *_i32(a,uint32(f)+156)
Fn38023(m,a9)
a=m.M
ba= *_i32(a,uint32(f)+160)
Fn38023(m,ba)
a=m.M
q=0
*_i64(a,uint32(f)+52)=q
*_i64(a,uint32(f)+156)=q
*_i64(a,uint32(f)+16)=q
*_i64(a,uint32(f)+24)=q
*_i64(a,uint32(f)+32)=q
al=0
*_i32(a,uint32(f)+40)=al
bb= *_i32(a,uint32(f))
if bb==al{goto w
}
bd=Fn30008(m,f)
a=m.M
E=bd
c:if E==0{goto a
}
be= *_i32(a,uint32(c)+40)
bf= *_i32(a,uint32(c)+44)
bg= *_i32(a,uint32(c)+84)
bh= *_i32(a,uint32(c)+88)
bi= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[bi].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,B,l1,be,bf,bg,bh)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
e=c+204
if e!=0{goto x
}
am=0
y:if am==0{goto a
}
an=1
*_i32(a,uint32(c)+300)=an
*_i32(a,uint32(c)+204)=an
*_i32(a,uint32(c)+212)=l6
a2=base.F32_mul(base.F32_convert_i32_s(l6),float32(8))
if l6==6{goto z
}
a3=a2
A:if l5!=0{goto B
}
a4=a3
C: *_f32(a,uint32(c)+208)=a4
bl=Fn30126(m,c+204,c+32,c+8)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
g=c+32
if g!=0{goto D
}
E:if bl!=0{goto F
}
G:j=c+8
if j!=0{goto H
}
a:k=c+8
if k!=0{goto I
}
J:z=0
*_i64(a,uint32(l8)+28)=z
*_i64(a,uint32(l8)+20)=z
*_i64(a,uint32(l8)+12)=z
*_i64(a,uint32(l8)+4)=z
aa=0
d:m.G0=c+320
return aa
o:B=l0
goto p
b:return 0
e:aG=aD|l4<<2
if l5!=0{goto K
}
aH=aG
L: *_u8(a,uint32(c)+32)=uint8(aH)
b=l8+4
J=i+1
aZ=0
*_i64(a,uint32(b)+16)=aZ
*_i64(a,uint32(b)+8)= -34359738368
*_i64(a,uint32(b))=254
*_i64(a,uint32(b)+24)=aZ
if J!=0{goto M
}
N:aJ=1
O:if aJ==0{Z=D
goto f
}
O=1
bI= *_i32(a,uint32(b)+12)
if bI== -8{goto P
}
aP=0
Q:T=aP
g:if T==0{Z=D
goto f
}
bO= *_i32(a,uint32(b)+12)
if bO== -8{goto R
}
aV=0
S:Y=aV
h:Z=base.B2i32(Y!=0)
f:if aE==0{goto T
}
U:if Z!=0{goto V
}
aW=0
W:bW= *_i32(a,uint32(l8)+24)
*_i32(a,uint32(l8))=bW
aa=aW
goto d
i:i=C
aD=aC
aE=aB
aF=B
goto e
q:aB=1
aC=0
goto i
X:d=c+8
ao= *_i32(a,uint32(d)+12)
u= *_i32(a,uint32(d)+8)
v=ao-u
ap= *_i32(a,uint32(d)+4)
aY=base.I64_extend_i32_u(v)+base.I64_extend_i32_u((ap+7)>>3)
if 4294967296<=uint64(aY){goto Y
}
aq= *_i32(a,uint32(d)+16)
ar=aq-u
G=base.I32_wrap_i64(aY)
if base.B2i32(u!=aq)&base.B2i32(uint32(G)<=uint32(ar))!=0{goto Z
}
as=int32(uint32(ar*3)>>1)
if uint32(G)<uint32(as){goto aa
}
at=G
ab:au=at&-1024+1024
l=Fn30193(m,1,au)
a=m.M
if l==0{goto ac
}
if u==ao{goto j
}
if v==0{goto j
}
bu= *_i32(a,uint32(d)+8)
base.MemoryCopy(m,l,bu,v)
j:bv= *_i32(a,uint32(d)+8)
Fn38023(m,bv)
a=m.M
*_i32(a,uint32(d)+16)=l+au
*_i32(a,uint32(d)+12)=l+v
*_i32(a,uint32(d)+8)=l
bw= *_i32(a,uint32(d)+4)
av=bw
ad:if 0<av{goto ae
}
af: *_i32(a,uint32(d)+4)=0
bz= *_i32(a,uint32(d)+8)
I=bz
k:bA= *_i32(a,uint32(c)+28)
if bA!=0{goto ag
}
bC= *_i32(a,uint32(c)+20)
bD= *_i32(a,uint32(c)+16)
bE= *_i32(a,uint32(c)+12)
aA=bC-bD+(bE+7)>>3
if uint32(aA)<=uint32(C){goto ah
}
o=c+8
if o!=0{goto ai
}
aj:aB=1
aC=0
goto i
r: *_i32(a,uint32(h)+20)=1
aj=0
goto s
t:ak=0
base.MemoryFill(m,t,ak,int32(172))
*_i32(a,uint32(t)+72)=18957
a8=Fn30144(m,t,ak)
a=m.M
goto u
v:E=1
goto c
w:bc=Fn30009(m,f)
a=m.M
E=bc
goto c
x:y=0
*_i64(a,uint32(e)+16)=y
*_f32(a,uint32(e)+4)=float32(75)
*_i64(a,uint32(e)+32)=60
*_i64(a,uint32(e)+8)=4
aX=429496729600
*_i64(a,uint32(e)+108)=aX
*_i64(a,uint32(e)+24)=214748364804
*_i64(a,uint32(e)+64)=y
*_i64(a,uint32(e)+72)=y
*_i64(a,uint32(e)+40)=1
*_i64(a,uint32(e)+56)=4294967396
*_i64(a,uint32(e)+48)=4294967297
F=0
*_i32(a,uint32(e))=F
*_i32(a,uint32(e)+96)=F
*_i64(a,uint32(e)+88)=aX
*_i64(a,uint32(e)+80)=y
*_i32(a,uint32(e)+104)=F
bk=Fn30000(m,e)
a=m.M
am=bk
goto y
z:a3=float32(100)
goto A
B:a4=a2
goto C
D:bn= *_i32(a,uint32(g)+156)
Fn38023(m,bn)
a=m.M
bo= *_i32(a,uint32(g)+160)
Fn38023(m,bo)
a=m.M
r=0
*_i64(a,uint32(g)+52)=r
*_i64(a,uint32(g)+156)=r
*_i64(a,uint32(g)+16)=r
*_i64(a,uint32(g)+24)=r
*_i64(a,uint32(g)+32)=r
*_i32(a,uint32(g)+40)=0
goto E
F:bp= *_i32(a,uint32(c)+28)
if bp==0{goto X
}
goto G
H:bq= *_i32(a,uint32(j)+8)
Fn38023(m,bq)
a=m.M
ac=0
*_i64(a,uint32(j)+16)=ac
*_i64(a,uint32(j)+8)=ac
*_i64(a,uint32(j))=ac
goto a
I:br= *_i32(a,uint32(k)+8)
Fn38023(m,br)
a=m.M
ad=0
*_i64(a,uint32(k)+16)=ad
*_i64(a,uint32(k)+8)=ad
*_i64(a,uint32(k))=ad
goto J
Y: *_i32(a,uint32(d)+20)=1
bs= *_i32(a,uint32(d)+8)
I=bs
goto k
Z:av=ap
goto ad
aa:at=as
goto ab
ac: *_i32(a,uint32(d)+20)=1
bt= *_i32(a,uint32(d)+8)
I=bt
goto k
ae:bx= *_i32(a,uint32(d))
aw=bx
ak:ax= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+12)=ax+1
*_u8(a,uint32(ax))=uint8(aw)
by= *_i32(a,uint32(d))
H=8
ay=int32(uint32(by)>>(uint(H)%32))
*_i32(a,uint32(d))=ay
az= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=az-H
if H<az{aw=ay
goto ak
}
goto af
ag:n=c+8
if n!=0{goto al
}
am:A=0
*_i64(a,uint32(l8)+28)=A
*_i64(a,uint32(l8)+20)=A
*_i64(a,uint32(l8)+12)=A
*_i64(a,uint32(l8)+4)=A
aa=0
goto d
al:bB= *_i32(a,uint32(n)+8)
Fn38023(m,bB)
a=m.M
ae=0
*_i64(a,uint32(n)+16)=ae
*_i64(a,uint32(n)+8)=ae
*_i64(a,uint32(n))=ae
goto am
ah:i=aA
aD=1
aE=0
aF=I
goto e
ai:bF= *_i32(a,uint32(o)+8)
Fn38023(m,bF)
a=m.M
af=0
*_i64(a,uint32(o)+16)=af
*_i64(a,uint32(o)+8)=af
*_i64(a,uint32(o))=af
goto aj
K:aH=aG|16
goto L
M:aI=1024
if uint32(J)<=uint32(aI){goto an
}
K=J
ao:L=Fn30193(m,1,K)
a=m.M
if L==0{goto ap
}
N= *_i32(a,uint32(b)+20)
if N==0{goto l
}
if N==0{goto l
}
bG= *_i32(a,uint32(l8+20))
base.MemoryCopy(m,L,bG,N)
l:bH= *_i32(a,uint32(b)+16)
Fn38023(m,bH)
a=m.M
*_i32(a,uint32(b)+24)=K
*_i32(a,uint32(b)+16)=L
goto N
an:K=aI
goto ao
ap: *_i32(a,uint32(b)+28)=1
aJ=0
goto O
P:aK= *_i32(a,uint32(b)+20)
a0=base.I64_extend_i32_u(aK)+base.I64_extend_i32_u(O)
if 4294967296<=uint64(a0){goto aq
}
aL= *_i32(a,uint32(b)+24)
P=base.I32_wrap_i64(a0)
if uint32(P)<=uint32(aL){goto ar
}
aM=aL<<1
if uint32(P)<uint32(aM){goto as
}
Q=P
at:if uint32(Q)<=1024{goto au
}
R=Q
av:w=Fn30193(m,1,R)
a=m.M
if w==0{goto aw
}
S= *_i32(a,uint32(b)+20)
if S==0{goto m
}
if S==0{goto m
}
bK= *_i32(a,uint32(b)+16)
base.MemoryCopy(m,w,bK,S)
m:bL= *_i32(a,uint32(b)+16)
Fn38023(m,bL)
a=m.M
*_i32(a,uint32(b)+24)=R
*_i32(a,uint32(b)+16)=w
bM= *_i32(a,uint32(b)+20)
aN=bM
aO=w
ax:base.MemoryCopy(m,aN+aO,c+32,O)
bN= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=bN+O
aP=1
goto Q
aq: *_i32(a,uint32(b)+28)=1
T=0
goto g
ar:bJ= *_i32(a,uint32(b)+16)
aN=aK
aO=bJ
goto ax
as:Q=aM
goto at
au:R=1024
goto av
aw: *_i32(a,uint32(b)+28)=1
T=0
goto g
R:aQ= *_i32(a,uint32(b)+20)
a1=base.I64_extend_i32_u(aQ)+base.I64_extend_i32_u(i)
if 4294967296<=uint64(a1){goto ay
}
aR= *_i32(a,uint32(b)+24)
U=base.I32_wrap_i64(a1)
if uint32(U)<=uint32(aR){goto az
}
aS=aR<<1
if uint32(U)<uint32(aS){goto aA
}
V=U
aB:if uint32(V)<=1024{goto aC
}
W=V
aD:x=Fn30193(m,1,W)
a=m.M
if x==0{goto aE
}
X= *_i32(a,uint32(b)+20)
if X==0{goto n
}
if X==0{goto n
}
bQ= *_i32(a,uint32(b)+16)
base.MemoryCopy(m,x,bQ,X)
n:bR= *_i32(a,uint32(b)+16)
Fn38023(m,bR)
a=m.M
*_i32(a,uint32(b)+24)=W
*_i32(a,uint32(b)+16)=x
bS= *_i32(a,uint32(b)+20)
aT=bS
aU=x
aF:if i!=0{goto aG
}
aH:bT= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=bT+i
aV=1
goto S
ay: *_i32(a,uint32(b)+28)=1
Y=0
goto h
az:bP= *_i32(a,uint32(b)+16)
aT=aQ
aU=bP
goto aF
aA:V=aS
goto aB
aC:W=1024
goto aD
aE: *_i32(a,uint32(b)+28)=1
Y=0
goto h
aG:base.MemoryCopy(m,aT+aU,aF,i)
goto aH
T:p=c+8
if p!=0{goto aI
}
aJ:goto U
aI:bU= *_i32(a,uint32(p)+8)
Fn38023(m,bU)
a=m.M
ag=0
*_i64(a,uint32(p)+16)=ag
*_i64(a,uint32(p)+8)=ag
*_i64(a,uint32(p))=ag
goto aJ
V:bV= *_i32(a,uint32(l8)+32)
aW=base.B2i32(bV==0)
goto W
}
func Fn30543(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var A,ap,B,aq,C,ar,D,E,F,G,H,c,f,I,J,K int32
var L,N,O,g,h,i,j,s,t,P,as,d,Q,at,au,R int32
var av,k,u,aw,ax,l,ay,az,n,aA,e,v,aB,b,o,aC int32
var p,q,aD,aE,aF,w,aG,aH,aI,x,aJ,aK,aL,aM,aN,S int32
var T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,aO,ag,ah int32
var aP,aQ,ai,aR,aj,y,aS,r,ak,aT,al,aU,am,an,aV,ao int32
var aW,aX,z,aY,aZ,a0,a1 int32
A=l2<<2
ap= *_i32(a,uint32(l1)+8)
B= *_i32(a,uint32(A+ap))
aq= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(aq+A))
ar= *_i32(a,uint32(l1))
D=ar+l2<<3
E= *_i32(a,uint32(D)+4)
F= *_i32(a,uint32(D))
G= *_i32(a,uint32(l3)+4)
H= *_i32(a,uint32(l3))
c= *_i32(a,uint32(l0)+324)
f= *_i32(a,uint32(l0)+452)
I= *_i32(a,uint32(f)+52)
J= *_i32(a,uint32(f)+48)
K= *_i32(a,uint32(f)+44)
L= *_i32(a,uint32(f)+40)
N= *_i32(a,uint32(l0)+112)
O=int32(uint32(N)>>1)
if O!=0{g=E
h=F
i=H
j=G
s=B
t=C
P=O
for{as=int32(*_u8(a,uint32(s)))
d=2
Q=as<<(uint(d)%32)
at= *_i32(a,uint32(J+Q))
au=int32(*_u8(a,uint32(t)))
R=au<<(uint(d)%32)
av= *_i32(a,uint32(I+R))
k=c+(at+av)>>16
u=int32(*_u8(a,uint32(h)))
aw=int32(*_u8(a,uint32(k+u)))
ax= *_i32(a,uint32(R+K))
l=c+ax
ay=int32(*_u8(a,uint32(l+u)))
az= *_i32(a,uint32(Q+L))
n=c+az
aA=int32(*_u8(a,uint32(n+u)))
e=1
v=int32(*_u8(a,uint32(h+e)))
aB=int32(*_u8(a,uint32(k+v)))
b=3
o=2016
aC=int32(*_u8(a,uint32(v+n)))
p=8
q=63488
aD=int32(*_u8(a,uint32(l+v)))
aE=aB<<(uint(b)%32)&o|aC<<(uint(p)%32)&q|int32(uint32(aD)>>(uint(b)%32))
*_u16(a,uint32(i+d))=uint16(aE)
aF=aw<<(uint(b)%32)&o|aA<<(uint(p)%32)&q|int32(uint32(ay)>>(uint(b)%32))
*_u16(a,uint32(i))=uint16(aF)
w=int32(*_u8(a,uint32(g)))
aG=int32(*_u8(a,uint32(k+w)))
aH=int32(*_u8(a,uint32(l+w)))
aI=int32(*_u8(a,uint32(w+n)))
x=int32(*_u8(a,uint32(g+e)))
aJ=int32(*_u8(a,uint32(k+x)))
aK=int32(*_u8(a,uint32(x+n)))
aL=int32(*_u8(a,uint32(l+x)))
aM=aJ<<(uint(b)%32)&o|aK<<(uint(p)%32)&q|int32(uint32(aL)>>(uint(b)%32))
*_u16(a,uint32(j+d))=uint16(aM)
aN=aG<<(uint(b)%32)&o|aI<<(uint(p)%32)&q|int32(uint32(aH)>>(uint(b)%32))
*_u16(a,uint32(j))=uint16(aN)
S=g+d
T=4
U=i+T
V=h+d
W=j+T
X=s+e
Y=t+e
Z=P-e
if Z!=0{g=S
h=V
i=U
j=W
s=X
t=Y
P=Z
continue
}
break
break
}
aa=S
ab=V
ac=U
ad=W
ae=X
af=Y
}else{aa=E
ab=F
ac=H
ad=G
ae=B
af=C
}
if N&1!=0{aO=int32(*_u8(a,uint32(ae)))
ag=2
ah=aO<<(uint(ag)%32)
aP= *_i32(a,uint32(J+ah))
aQ=int32(*_u8(a,uint32(af)))
ai=aQ<<(uint(ag)%32)
aR= *_i32(a,uint32(I+ai))
aj=c+(aP+aR)>>16
y=int32(*_u8(a,uint32(ab)))
aS=int32(*_u8(a,uint32(aj+y)))
r=3
ak=2016
aT= *_i32(a,uint32(ah+L))
al=c+aT
aU=int32(*_u8(a,uint32(al+y)))
am=8
an=63488
aV= *_i32(a,uint32(ai+K))
ao=c+aV
aW=int32(*_u8(a,uint32(ao+y)))
aX=aS<<(uint(r)%32)&ak|aU<<(uint(am)%32)&an|int32(uint32(aW)>>(uint(r)%32))
*_u16(a,uint32(ac))=uint16(aX)
z=int32(*_u8(a,uint32(aa)))
aY=int32(*_u8(a,uint32(aj+z)))
aZ=int32(*_u8(a,uint32(al+z)))
a0=int32(*_u8(a,uint32(z+ao)))
a1=aY<<(uint(r)%32)&ak|aZ<<(uint(am)%32)&an|int32(uint32(a0)>>(uint(r)%32))
*_u16(a,uint32(ad))=uint16(a1)
}else{}
return
}
func Fn30566(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var D,al,E,am,F,an,G,H,I,s,t,d,h,J,K,L int32
var N,O,P,i,j,k,u,v,Q,ao,e,l,ap,b,R,aq int32
var c,n,ar,w,as,at,S,au,o,av,aw,p,ax,T,ay,x int32
var az,U,aA,V,aB,f,aC,y,aD,aE,aF,aG,z,aH,aI,aJ int32
var W,X,A,Y,Z,aa,ab,ac,q,r,ad,ae,aK,aL,af,ag int32
var aM,g,ah,aN,B,aO,aP,ai,aQ,aj,aR,aS,ak,aT,aU,C int32
var aV,aW,aX int32
D=l2<<2
al= *_i32(a,uint32(l1)+8)
E= *_i32(a,uint32(D+al))
am= *_i32(a,uint32(l1)+4)
F= *_i32(a,uint32(am+D))
an= *_i32(a,uint32(l1))
G=an+l2<<3
H= *_i32(a,uint32(G)+4)
I= *_i32(a,uint32(G))
s= *_i32(a,uint32(l3)+4)
t= *_i32(a,uint32(l3))
d= *_i32(a,uint32(l0)+324)
h= *_i32(a,uint32(l0)+452)
J= *_i32(a,uint32(h)+52)
K= *_i32(a,uint32(h)+48)
L= *_i32(a,uint32(h)+44)
N= *_i32(a,uint32(h)+40)
O= *_i32(a,uint32(l0)+112)
P=int32(uint32(O)>>1)
if P!=0{i=0
j=H
k=I
u=E
v=F
Q=P
for{ao=int32(*_i16(a,uint32(v)))
e=i+t
l=4
ap=int32(*_i16(a,uint32(u)))
b=2
R=ap<<(uint(b)%32)
aq= *_i32(a,uint32(N+R))
c=1
n=d+aq<<(uint(c)%32)
ar=int32(*_i16(a,uint32(k)))
w=ar<<(uint(c)%32)
as=int32(*_u16(a,uint32(n+w)))
*_u16(a,uint32(e+l))=uint16(as)
at= *_i32(a,uint32(R+K))
S=ao<<(uint(b)%32)
au= *_i32(a,uint32(J+S))
o=d+(at+au)>>16<<(uint(c)%32)
av=int32(*_u16(a,uint32(o+w)))
*_u16(a,uint32(e+b))=uint16(av)
aw= *_i32(a,uint32(S+L))
p=d+aw<<(uint(c)%32)
ax=int32(*_u16(a,uint32(p+w)))
*_u16(a,uint32(e))=uint16(ax)
T=10
ay=int32(*_i16(a,uint32(k+b)))
x=ay<<(uint(c)%32)
az=int32(*_u16(a,uint32(n+x)))
*_u16(a,uint32(e+T))=uint16(az)
U=8
aA=int32(*_u16(a,uint32(x+o)))
*_u16(a,uint32(e+U))=uint16(aA)
V=6
aB=int32(*_u16(a,uint32(x+p)))
*_u16(a,uint32(e+V))=uint16(aB)
f=i+s
aC=int32(*_i16(a,uint32(j)))
y=aC<<(uint(c)%32)
aD=int32(*_u16(a,uint32(n+y)))
*_u16(a,uint32(f+l))=uint16(aD)
aE=int32(*_u16(a,uint32(y+o)))
*_u16(a,uint32(f+b))=uint16(aE)
aF=int32(*_u16(a,uint32(y+p)))
*_u16(a,uint32(f))=uint16(aF)
aG=int32(*_i16(a,uint32(j+b)))
z=aG<<(uint(c)%32)
aH=int32(*_u16(a,uint32(n+z)))
*_u16(a,uint32(f+T))=uint16(aH)
aI=int32(*_u16(a,uint32(z+o)))
*_u16(a,uint32(f+U))=uint16(aI)
aJ=int32(*_u16(a,uint32(z+p)))
*_u16(a,uint32(f+V))=uint16(aJ)
W=j+l
X=k+l
A=i+12
Y=u+b
Z=v+b
aa=Q-c
if aa!=0{i=A
j=W
k=X
u=Y
v=Z
Q=aa
continue
}
break
break
}
ab=W
ac=X
q=A+s
r=A+t
ad=Y
ae=Z
}else{ab=H
ac=I
q=s
r=t
ad=E
ae=F
}
if O&1!=0{aK=int32(*_i16(a,uint32(ae)))
aL=int32(*_i16(a,uint32(ad)))
af=2
ag=aL<<(uint(af)%32)
aM= *_i32(a,uint32(N+ag))
g=1
ah=d+aM<<(uint(g)%32)
aN=int32(*_i16(a,uint32(ac)))
B=aN<<(uint(g)%32)
aO=int32(*_u16(a,uint32(ah+B)))
*_u16(a,uint32(r)+4)=uint16(aO)
aP= *_i32(a,uint32(ag+K))
ai=aK<<(uint(af)%32)
aQ= *_i32(a,uint32(J+ai))
aj=d+(aP+aQ)>>16<<(uint(g)%32)
aR=int32(*_u16(a,uint32(aj+B)))
*_u16(a,uint32(r)+2)=uint16(aR)
aS= *_i32(a,uint32(ai+L))
ak=d+aS<<(uint(g)%32)
aT=int32(*_u16(a,uint32(ak+B)))
*_u16(a,uint32(r))=uint16(aT)
aU=int32(*_i16(a,uint32(ab)))
C=aU<<(uint(g)%32)
aV=int32(*_u16(a,uint32(ah+C)))
*_u16(a,uint32(q)+4)=uint16(aV)
aW=int32(*_u16(a,uint32(C+aj)))
*_u16(a,uint32(q)+2)=uint16(aW)
aX=int32(*_u16(a,uint32(C+ak)))
*_u16(a,uint32(q))=uint16(aX)
}else{}
return
}
func Fn30885(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,j,f,Z,g,C,aa,ab,c,k,ac,ad,ae,D,l int32
var E,af,F,n,o,s,p,t,G,H,ag,h,ah,I,J,K int32
var q,ai,aj,ak,L,r,N,al,u,O,v,w,x,d,P,Q int32
var R,am,an,S,T,ao,ap,y,U,V,aq,z,A,B,W,X int32
var ar,Y,e int32
_=ah
i= -1
b= *_i32(a,uint32(l0)+24)
if b==0{e=i
goto b
}
j= *_i32(a,uint32(l0)+48)
if uint32(b)<uint32(j){e=i
goto b
}
f=b+4
Z= *_i32(a,uint32(l0)+52)
g=j+Z
if uint32(g)<uint32(f){e=i
goto b
}
C=b+2
aa=int32(*_u8(a,uint32(b)+1))
ab=int32(*_u8(a,uint32(b)))
c=aa|ab<<8
switch c-1{case 0,2:goto c
default:}
switch c-2{case 0,2:goto d
default:e=i
}
b:return e
e:B=d+q<<1
W=int32(*_u8(a,uint32(B)+1))
X=int32(*_u8(a,uint32(B)))
if c==2{goto f
}
ar=int32(*_u8(a,uint32(B)+2))
Y=ar|(W<<8|X<<16)
g:e=Y+(l1-y)
goto b
a:return-1
c:if c==1{goto h
}
k=3
i:if uint32(g)<uint32(C+k){goto a
}
if c==1{goto j
}
ad=int32(*_u8(a,uint32(b)+3))
ae=int32(*_u8(a,uint32(b)+2))
D=f
l=b+5
E=ad<<8|ae<<16
k:if uint32(l)<uint32(j){goto a
}
af=int32(*_u8(a,uint32(D)))
F=E|af
if uint32(g)<uint32(l+F*k){goto a
}
n=F
o=0
l:if uint32(n)<=uint32(o){goto a
}
s=1
p=int32(uint32(n+o)>>(uint(s)%32))
t=l+p*k
G=int32(*_u8(a,uint32(t)+1))
H=int32(*_u8(a,uint32(t)))
if c==s{goto m
}
ag=int32(*_u8(a,uint32(t)+2))
h=ag|(G<<8|H<<16)
n:ah=base.B2i32(uint32(h)<uint32(l1))
if uint32(h)<uint32(l1){goto o
}
I=o
p:if uint32(h)<uint32(l1){goto q
}
J=p
r:if l1!=h{n=J
o=I
goto l
}
e=p
goto b
h:k=2
goto i
j:ac=int32(*_u8(a,uint32(b)+2))
D=b+3
l=f
E=ac<<8
goto k
m:h=H<<8|G
goto n
o:I=p+s
goto p
q:J=n
goto r
d:K=2
if c==K{goto s
}
q=3
t:if uint32(g)<uint32(C+q){goto a
}
if c==2{goto u
}
aj=int32(*_u8(a,uint32(b)+3))
ak=int32(*_u8(a,uint32(b)+2))
L=f
r=b+5
N=aj<<8|ak<<16
v:if uint32(r)<uint32(j){goto a
}
al=int32(*_u8(a,uint32(L)))
u=N|al
O=q*3
if uint32(g)<uint32(r+u*O){goto a
}
if u==0{goto a
}
v=0
w=u
w:x=int32(uint32(v+w)>>1)
d=r+x*O
P=int32(*_u8(a,uint32(d)+1))
Q=int32(*_u8(a,uint32(d)))
if base.B2i32(c!=2)==0{goto x
}
an=int32(*_u8(a,uint32(d)+2))
S=8
T=16
ao=int32(*_u8(a,uint32(d)+4))
ap=int32(*_u8(a,uint32(d)+3))
y=an|(P<<(uint(S)%32)|Q<<(uint(T)%32))
U=5
V=ao<<(uint(S)%32)|ap<<(uint(T)%32)
y:if uint32(l1)<uint32(y){goto z
}
aq=int32(*_u8(a,uint32(d+U)))
if uint32(l1)<=uint32(V|aq){goto e
}
z=x+1
A=w
A:if uint32(z)<uint32(A){v=z
w=A
goto w
}
goto a
s:q=K
goto t
u:ai=int32(*_u8(a,uint32(b)+2))
L=b+3
r=f
N=ai<<8
goto v
x:R=8
am=int32(*_u8(a,uint32(d)+2))
y=Q<<(uint(R)%32)|P
U=3
V=am<<(uint(R)%32)
goto y
z:z=v
A=x
goto A
f:Y=X<<8|W
goto g
}
func Fn31653(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var G,H,I,j,J,f,K,c,L,p,N,O,P,Q,R,S int32
var T,U,q,r,s,t,V,W,X,Y,e,u,v,w,k,x int32
var Z,l,g,aa,ab,ac,n,ad,ae,af,ag,ah,ai,b,aj,y int32
var z,A,ak,al,am,an,ao,ap,aq,ar,as,at,B,C,D,au int32
var av,aw,E,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ int32
var aK,aL,h,aM,aN,i,aO,d,aP,aQ,aR,aS,aT,o,F,aU int32
var aV int64
_,_,_,_,_,_,_=ab,au,aE,aG,aI,aK,aM
G=m.G0
H=m.G4
if G-H<65536{goto j
}
I=m.G0
m.G0=I-32
j=0
J= *_i32(a,uint32(l2))
if j<J{o=j
goto e
}
f=l0+12
K=m.G0
c=K-288
m.G0=c
L= *_i32(a,uint32(l2))
if L<=0{goto k
}
i=0
l:m.G0=c+288
aO= *_i32(a,uint32(l2))
if 0<aO{o=j
goto e
}
d=Fn34278(m,20)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if d==0{goto m
}
*_i32(a,uint32(d)+12)=0
*_i64(a,uint32(d)+4)=0
*_i32(a,uint32(d)+16)=i
*_i32(a,uint32(d))=25829388
aT= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=aT+1
o=d
e:F=o
n:aU=m.G0
m.G0=aU+32
return F
j:base.Wasm_trap_unreachable()
for{}
k:p=Fn34399(m,c+252)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[134]))
if O!=0{goto o
}
T=int32(*_u8(a,uint32(f)+4))
switch T{case 0:s=9844351
goto f
case 1:goto p
case 2:goto q
default:}
base.Wasm_trap_unreachable()
for{}
a:return 0
b:aM=Fn34397(m,p)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
i=h
goto l
g:u=0
v= *_i32(a,uint32(l2))
if v<=u{goto r
}
w=u
s:if w==0{goto t
}
x=Fn15043(m,e,26254212,26254172,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if x==0{h=e
goto b
}
l=0
g=Fn34401(m,c+216,9844351,l,l,l)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn34462(m,x,g)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
n=Fn34399(m,c+180)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(e))
af= *_i32(a,uint32(ae)+4)
m.T0[af].(func(*base.Module,int32))(m,e)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn31654(m,l2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
b=Fn34793(m,ah,g,-1,n,l2)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
y=0
z= *_i32(a,uint32(l2))
if z<=y{goto u
}
A=y
v:if A==0{goto w
}
ak=Fn15043(m,b,25829636,26254172,-2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{goto x
}
ap= *_i32(a,uint32(b))
aq= *_i32(a,uint32(ap)+92)
ar=m.T0[aq].(func(*base.Module,int32)int32)(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn31657(m,b,f,ar,l2)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
B=c+16
C=0
D=157
base.MemoryFill(m,B,C,D)
*_i32(a,uint32(c)+12)=C
au=Fn34420(m,g,25829667,B,D,c+12)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(c)+12)
if 0<aw{goto c
}
aV= *_i64(a,uint32(c)+16)
if aV!=13845283292017513{goto c
}
E=int32(*_u16(a,uint32(b)+141))
if E&120!=16{goto y
}
z:aA=int32(*_u8(a,uint32(b)+143))
if aA==4{goto c
}
aB=4
*_u8(a,uint32(b)+143)=uint8(aB)
aC=int32(*_u8(a,uint32(b)+140))
aD=aC&253
*_u8(a,uint32(b)+140)=uint8(aD)
c:aE=Fn34397(m,n)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG=Fn34397(m,g)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
h=b
goto b
o:P=Fn31654(m,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn34793(m,P,f,-1,p,l2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e=R
goto g
h:V=Fn31655(m,t)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn31656(m,V,f,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
e=X
goto g
f:t=s
goto h
p:s=l0+31
goto f
q:U= *_i32(a,uint32(f)+28)
q= *_i32(a,uint32(U)+4)
if q!=0{goto A
}
r=9844351
B:t=r
goto h
A:r=q
goto B
r:w=e
goto s
t:k=0
if k<v{h=k
goto b
}
*_i32(a,uint32(l2))=5
h=k
goto b
d:aI=Fn34397(m,n)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=Fn34397(m,g)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
h=0
goto b
u:A=b
goto v
w:if 0<z{goto d
}
*_i32(a,uint32(l2))=5
goto d
x: *_i32(a,uint32(l2))=2
am= *_i32(a,uint32(b))
an= *_i32(a,uint32(am)+4)
m.T0[an].(func(*base.Module,int32))(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto d
y:ax=E&65415|16
*_u16(a,uint32(b)+141)=uint16(ax)
ay=int32(*_u8(a,uint32(b)+140))
az=ay&253
*_u8(a,uint32(b)+140)=uint8(az)
goto z
m:if i!=0{goto C
}
i: *_i32(a,uint32(l2))=7
F=0
goto n
C:aQ= *_i32(a,uint32(i))
aR= *_i32(a,uint32(aQ)+4)
m.T0[aR].(func(*base.Module,int32))(m,i)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto i
goto i
}
func Fn32076(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var U,c,o,V,W,X,g,A,B,d,e,p,b,C,q,h int32
var Y,r,i,Z,s,D,E,t,F,u,v,G,H,I,J,aa int32
var ab,ac,ad,ae,af,ag,K,L,N,j,O,w,ah,x,y,P int32
var Q,ai,k,R,aj,z,S,T,l,f,n int32
U=m.G0
c=U-16
m.G0=c
o=int32(*_u8(a,uint32(l0)))
V= *_i32(a,uint32(l0)+8)
W= *_i32(a,uint32(l0)+84)
X= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l0)+124)
A= *_i32(a,uint32(l0)+128)
B=A+l2
*_i32(a,uint32(c+12))=B
if base.B2i32(l2<0)^base.B2i32(B<A)!=0{goto i
}
if o!=0{goto j
}
d=l0+84
k:if o!=0{goto l
}
e=l0+4
m:if o!=0{goto n
}
p=40
o:b= *_i32(a,uint32(c)+12)
if p<b{goto p
}
K=p-b
L=e+K&-2
N=1
j=int32(uint32(K)>>(uint(N)%32))
O= *_i32(a,uint32(l0)+128)
w=O<<(uint(N)%32)
if w!=0{goto q
}
x=O
r:y=(x-l1)<<1
if y!=0{goto s
}
k=x
t:R=j+d
if k!=0{goto u
}
z=0
v:if z==l1{l=b
f=j
goto b
}
S=z-l1
if S==0{l=b
f=j
goto b
}
T=l1+R
base.MemoryCopy(m,T+l2,T,S)
l=b
f=j
b: *_i32(a,uint32(l0)+128)=l
*_i32(a,uint32(l0)+124)=f
n=l1+f
c:m.G0=c+16
return n
i: *_i32(a,uint32(l3))=31
n= -1
goto c
j:d=W
goto k
l:e=X
goto m
n:p=V
goto o
p:if 1073741824<=b{goto w
}
C=2
q=base.I32_div_s(b,C)
h=Fn34278(m,b<<(uint(C)%32))
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
r=b<<1
i=Fn34278(m,r)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if h==0{goto d
}
if i==0{goto d
}
s=1
D=e+g<<(uint(s)%32)
E=h+q<<(uint(s)%32)
t=l1<<(uint(s)%32)
if t==0{goto e
}
if t==0{goto e
}
base.MemoryCopy(m,E,D,t)
e:F= *_i32(a,uint32(l0)+128)
u=F-l1
v=u<<1
if v==0{goto f
}
if v==0{goto f
}
G=1
H=l1<<(uint(G)%32)
base.MemoryCopy(m,E+H+l2<<(uint(G)%32),D+H,v)
f:I=d+g
J=i+q
if l1==0{goto g
}
if l1==0{goto g
}
base.MemoryCopy(m,J,I,l1)
g:if l1==F{goto h
}
if u==0{goto h
}
base.MemoryCopy(m,l1+J+l2,l1+I,u)
h:aa=int32(*_u8(a,uint32(l0)))
if aa==1{goto x
}
y: *_i32(a,uint32(l0)+88)=r
*_i32(a,uint32(l0)+84)=i
*_i32(a,uint32(l0)+8)=r
*_i32(a,uint32(l0)+4)=h
ad=1
*_u8(a,uint32(l0))=uint8(ad)
ae= *_i32(a,uint32(c)+12)
l=ae
f=q
goto b
w: *_i32(a,uint32(l3))=31
n= -1
goto c
a:return 0
d:Fn34280(m,h)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn34280(m,i)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l3))=7
n= -1
goto c
x:Fn34280(m,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn34280(m,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto y
q:if w!=0{goto z
}
A:ah= *_i32(a,uint32(l0)+128)
x=ah
goto r
z:base.MemoryCopy(m,L,e+g<<1,w)
goto A
s:if y!=0{goto B
}
C:ai= *_i32(a,uint32(l0)+128)
k=ai
goto t
B:P=1
Q=L+l1<<(uint(P)%32)
base.MemoryCopy(m,Q+l2<<(uint(P)%32),Q,y)
goto C
u:if k!=0{goto D
}
E:aj= *_i32(a,uint32(l0)+128)
z=aj
goto v
D:base.MemoryCopy(m,R,d+g,k)
goto E
}
func Fn32341(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var as,c,p,at,P,Q,au,d,R,S,e,q,av,r,aw,y int32
var h,s,ax,z,i,t,ay,T,j,u,k,b,v,az,A,aA int32
var aB,aC,aD,l,B,U,aE,C,V,aF,aG,aH,aI,W,X,f int32
var D,E,F,Y,aJ,Z,G,aK,aa,w,ab,aL,H,x,I,ac int32
var ad,ae,g,aM,af,ag,aN,n,aO,J,K,ah,ai,L,aj,N int32
var ak,al,am,an,ao,o,ap,aq,O,aP,aQ,ar int32
_,_=aH,aP
as=m.G0
c=as-128
m.G0=c
p=int32(*_u16(a,uint32(l0)+4))
if 32<=uint32(p){goto m
}
ar=0
n:m.G0=c+128
return ar
m:at= *_i32(a,uint32(l0)+8)
P=base.I32_extend16_s(p)
if P<0{goto o
}
Q=P>>5
p: *_i32(a,uint32(c)+124)=Q
if p&17!=0{d=0
goto f
}
if p&2!=0{d=l0+6
goto f
}
au= *_i32(a,uint32(l0)+16)
d=au
f:R=0
S=c+124
e= *_i32(a,uint32(S))
if e<=R{k=d
goto a
}
q=int32(*_u16(a,uint32(d)))
if 256<=uint32(q){goto q
}
av=int32(*_u8(a,uint32(q)+uint32(_consts[135])))
if av&4!=0{goto e
}
g:r=int32(*_u16(a,uint32(d+e<<1-2)))
if 256<=uint32(r){goto r
}
aw=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
if aw&4==0{k=d
goto a
}
e:y=d
h=R
s:s=int32(*_u16(a,uint32(y)))
if 256<=uint32(s){goto t
}
ax=int32(*_u8(a,uint32(s)+uint32(_consts[135])))
if ax&4!=0{goto h
}
i:z=e<<1+d-2
i=e
u:t=int32(*_u16(a,uint32(z)))
if 256<=uint32(t){goto v
}
ay=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
if ay&4==0{j=h
u=i
goto b
}
w:z=z-2
i=i-1
goto u
o:Q=at
goto p
a: *_i32(a,uint32(c)+56)=k
b=c+60
v= *_i32(a,uint32(c)+124)
az=8
*_u16(a,uint32(b)+4)=uint16(az)
*_i32(a,uint32(b))=26254004
A= *_i32(a,uint32(c+56))
if A==0{goto x
}
if v< -1{goto j
}
if 1&base.B2i32(v== -1)!=0{goto j
}
if v!= -1{l=v
B=8
goto y
}
aC=Fn35766(m,A)
a=m.M
aD=int32(*_u16(a,uint32(b)+4))
l=aC
B=aD
y:if l<=1023{goto z
}
*_i32(a,uint32(b)+8)=l
U=B| -32
A: *_i32(a,uint32(b)+16)=A
*_u16(a,uint32(b)+4)=uint16(U)
*_i32(a,uint32(b)+12)=l+0
k:aE= *_i32(a,uint32(c)+56)
*_i32(a,uint32(c)+16)=aE
C=0
V=Fn34401(m,c+20,9844351,C,C,C)
a=m.M
aF=m.ExcPending
if aF!=0{goto c
}
Fn35578(m,b,V)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
aH=Fn34397(m,V)
a=m.M
aI=m.ExcPending
if aI!=0{goto c
}
W= -1
X= *_i32(a,uint32(l1))
if X==0{O=W
goto l
}
f=X
D=l1+4
E=0
B:F=0
C:Y=F+2
aJ=int32(*_u16(a,uint32(f+F)))
if aJ!=0{F=Y
goto C
}
Z=(Y-2)>>1
G=0
aK= *_i32(a,uint32(b)+8)
aa=int32(*_i16(a,uint32(b)+4))
if aa<G{goto D
}
w=aa>>5
E:ab=int32(*_u16(a,uint32(b)+4))
if ab&1!=0{o=255
goto d
}
aL= *_i32(a,uint32(b)+8)
H=base.I32_extend16_s(ab)
if H<0{goto F
}
x=H>>5
G:if G<x{goto H
}
I=x
I:ac=x-I
if w<ac{goto J
}
ad=ac
K:ae=0
if ae<=w{goto L
}
g=ae
M:if f==0{goto N
}
aM= *_i32(a,uint32(b)+16)
af=0
ag=f+af
if Z<af{goto O
}
n=Z
P:aO=base.B2i32(g<n)
J=base.B2i32(n<g)-aO
if g<n{goto Q
}
K=n
R:if K<=0{o=J
goto d
}
if H&2!=0{goto S
}
ah=aM
T:ai=I<<1+ah
if ai==ag{o=J
goto d
}
L=ai
aj=K+1
N=ag
U:ak=int32(*_u16(a,uint32(L)))
al=int32(*_u16(a,uint32(N)))
if ak==al{goto V
}
o=int32(uint32(ak-al)>>15)|1
d:ap=base.I32_extend8_s(o)
W: *_i32(a,uint32(c)+12)=f
if ap==0{goto X
}
aq= *_i32(a,uint32(D))
if aq!=0{f=aq
D=D+4
E=E+1
goto B
}
O=W
l:aP=Fn35521(m,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto c
}
ar=O
goto n
q:if uint32((q-8234)&65535)<65508{goto g
}
if uint32((q-8208)&65535)<24{goto g
}
goto e
r:if uint32((r-8234)&65535)<65508{k=d
goto a
}
if 24<=uint32((r-8208)&65535){goto e
}
k=d
goto a
b: *_i32(a,uint32(S))=u-j
k=d+j<<1
goto a
Y:j=e
u=e
goto b
h:T=h+1
if e!=T{y=y+2
h=T
goto s
}
goto Y
t:if uint32((s-8234)&65535)<65508{goto i
}
if uint32((s-8208)&65535)<24{goto i
}
goto h
v:if uint32((t-8234)&65535)<65508{j=h
u=i
goto b
}
if uint32((t-8208)&65535)<24{j=h
u=i
goto b
}
goto w
x:aA=2
*_u16(a,uint32(b)+4)=uint16(aA)
goto k
j:aB=1
*_u16(a,uint32(b)+4)=uint16(aB)
*_i64(a,uint32(b)+12)=0
goto k
z:U=B&31|l<<5
goto A
c:return 0
D:w=aK
goto E
F:x=aL
goto G
H:I=G
goto I
J:ad=w
goto K
L:g=ad
goto M
N:ap=base.I32_extend8_s(base.B2i32(g!=0))
goto W
O:aN=Fn35766(m,f+0)
a=m.M
n=aN
goto P
Q:K=g
goto R
S:ah=c+66
goto T
V:am=2
an=1
ao=aj-an
if an<ao{L=L+am
aj=ao
N=N+am
goto U
}
o=J
goto d
X:O=E
goto l
}
func Fn33209(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int64,l4 int32){a:=m.M
var p,j,U,V,W,D,q,E,X,d,Y,Z,aa,F,r,G int32
var ab,e,ac,ad,ae,af,s,ag,f,t,H,u,I,b,k,v int32
var w,x,g,J,ah,ai,h,y,K,z,L,c,l,A,B,C int32
var i,N,aj int32
var n,O,P,Q,o,R,S,T int64
p=l0+7192
j= *_i32(a,uint32(l0)+uint32(_consts[136]))
if-1<=j{goto f
}
g:V=Fn35909(m,p,j+1,l4)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
D= *_i32(a,uint32(l0)+uint32(_consts[136]))
if V==0{d=D
goto h
}
q=D
i:E=q+1
*_i32(a,uint32(l0)+uint32(_consts[136]))=E
X= *_i32(a,uint32(l0)+uint32(_consts[137]))
*_i64(a,uint32(X+q<<3))=base.I64_extend_i32_s(l1)
d=E
h:if-1<=d{goto j
}
k:Z=Fn35909(m,p,d+1,l4)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
F= *_i32(a,uint32(l0)+uint32(_consts[136]))
if Z==0{e=F
goto l
}
r=F
m:G=r+1
*_i32(a,uint32(l0)+uint32(_consts[136]))=G
ab= *_i32(a,uint32(l0)+uint32(_consts[137]))
*_i64(a,uint32(ab+r<<3))=l2
e=G
l:if-1<=e{goto n
}
o:ad=Fn35909(m,p,e+1,l4)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto p
}
af= *_i32(a,uint32(l0)+uint32(_consts[136]))
s=af
q: *_i32(a,uint32(l0)+uint32(_consts[136]))=s+1
ag= *_i32(a,uint32(l0)+uint32(_consts[137]))
*_i64(a,uint32(ag+s<<3))=l3
p:f= *_i32(a,uint32(l4))
if l2&-4294967296==4294967296{h=f
goto b
}
if l2==0{h=f
goto b
}
if 0<f{h=f
goto b
}
n=l2& -49153
t= *_i32(a,uint32(l0)+uint32(_consts[138]))
if t!=0{goto r
}
J= -1
s:Fn35908(m,l0+7212,n,J^-1,l4)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l4))
h=ai
b:if l3&-4294967296==4294967296{goto c
}
if l3==0{goto c
}
if 0<h{goto c
}
o=l3& -49153
y= *_i32(a,uint32(l0)+uint32(_consts[138]))
if y!=0{goto t
}
N= -1
u:Fn35908(m,l0+7212,o,N^-1,l4)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c:return
f:U= *_i32(a,uint32(l0)+uint32(_consts[139]))
if j<U{q=j
goto i
}
goto g
a:return
j:Y= *_i32(a,uint32(l0)+uint32(_consts[139]))
if d<Y{r=d
goto m
}
goto k
n:ac= *_i32(a,uint32(l0)+uint32(_consts[139]))
if e<ac{s=e
goto q
}
goto o
r:H= *_i32(a,uint32(l0)+uint32(_consts[140]))
u=base.I32_div_s(t,int32(2))
O= *_i64(a,uint32(H+u<<3))
if n==O{g=u
goto d
}
I=t
b=u
k=0
P=O
v:if uint64(n)<uint64(P){goto w
}
if b==k{goto x
}
v=I
w=b
y:x=base.I32_div_s(v+w,int32(2))
Q= *_i64(a,uint32(H+x<<3))
if n!=Q{I=v
b=x
k=w
P=Q
goto v
}
g=x
d:if 0<=g{h=f
goto b
}
J=g
goto s
x:g= -2-b
goto d
w:if b==k{g=b^ -1
goto d
}
v=b
w=k
goto y
t:K= *_i32(a,uint32(l0)+uint32(_consts[140]))
z=base.I32_div_s(y,int32(2))
R= *_i64(a,uint32(K+z<<3))
if o==R{i=z
goto e
}
L=y
c=z
l=0
S=R
z:if uint64(o)<uint64(S){goto A
}
if c==l{goto B
}
A=L
B=c
C:C=base.I32_div_s(A+B,int32(2))
T= *_i64(a,uint32(K+C<<3))
if o!=T{L=A
c=C
l=B
S=T
goto z
}
i=C
e:if 0<=i{goto c
}
N=i
goto u
B:i= -2-c
goto e
A:if c==l{i=c^ -1
goto e
}
A=c
B=l
goto C
}
func Fn33672(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ad,o,ae,af,f,ag,ah,z,ai,aj,ak,al,am,an,ao,ap int32
var A,B,C,p,aq,g,ar,b,as,at,au,d,D,av,q,aw int32
var ax,e,ay,az,E,aA,c,aB,aC,F,h,aD,aE,aF,aG,G int32
var i,j,aH,aI,aJ,aK,aL,aM,aN,H,k,aO,l,aP,I,aQ int32
var J,n,aR,K,L,N,O,P,aS,Q,r,w,aT,R,s,x int32
var S,aU,aV,aW,T,U,V,W,X,aX,Y,t,y,aY,Z,u int32
var aZ,a0 int32
var v,a1,a2,aa,a3,a4,a5,ab,a6,a7,a8,ac,a9 int64
var ba float64
_,_,_,_,_,_=at,az,aD,aO,aP,aR
ad= *_i32(a,uint32(l1))
if 0<ad{goto e
}
o=Fn34278(m,8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if o!=0{goto l
}
a0= *_i32(a,uint32(l1))
if 0<a0{goto e
}
*_i32(a,uint32(l1))=7
e:return 0
a:return 0
l:af=m.G0
f=af-16
m.G0=f
*_i32(a,uint32(o))=25886316
Fn35368(m,28249056)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=int32(*(*uint8)(unsafe.Add(a,_consts[141])))
if ah==0{goto m
}
n:an= *_i32(a,uint32(l1))
if 0<an{goto d
}
ao=int32(*_u8(a,uint32(l0)+4))
switch ao{case 0:C=9844351
goto f
case 1:goto o
case 2:goto p
default:}
base.Wasm_trap_unreachable()
for{}
d:aZ= *(*int32)(unsafe.Add(a,_consts[142]))
Fn37808(m,aZ)
a=m.M
m.G0=f+16
return o
m:z=Fn35240(m,20633,20634,0,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[143]))=z
aj= *_i32(a,uint32(l1))
if 0<aj{goto d
}
*_i32(a,uint32(z)+16)=21775
ak= *(*int32)(unsafe.Add(a,_consts[143]))
*_i32(a,uint32(ak)+20)=21793
al=1
*(*uint8)(unsafe.Add(a,_consts[141]))=uint8(al)
Fn33793(m,18,21794)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto n
g:aq= *(*int32)(unsafe.Add(a,_consts[143]))
g=Fn35250(m,aq,p)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if g==0{goto q
}
aM= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=aM+1
aN=m.G0
H=16
k=aN-H
m.G0=k
aO=Fn37732(m,k)
a=m.M
a4= *_i64(a,uint32(k))
a5= *_i64(a,uint32(k)+8)
m.G0=k+H
ab=1000
a6=base.I64_div_s(a5,ab)
*_f64(a,uint32(g)+8)=base.F64_convert_i64_s(a4*ab+a6)
l=g
b:aP=28249052
I= *(*int32)(unsafe.Add(a,_consts[144]))
*(*int32)(unsafe.Add(a,_consts[144]))=I+1
if 99<=I{goto r
}
s: *_i32(a,uint32(o)+4)=l
goto d
f:p=C
goto g
o:C=l0+19
goto f
p:ap= *_i32(a,uint32(l0)+28)
A= *_i32(a,uint32(ap)+4)
if A!=0{goto t
}
B=9844351
u:p=B
goto g
t:B=A
goto u
q:b=Fn34278(m,88)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if b!=0{goto v
}
*_i32(a,uint32(l1))=7
l=0
goto b
c:aH= *_i32(a,uint32(b))
aI= *_i32(a,uint32(aH)+4)
m.T0[aI].(func(*base.Module,int32))(m,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if j!=0{goto w
}
x:if i==0{goto y
}
Fn34280(m,i)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
l=0
goto b
h: *_i32(a,uint32(l1))=7
i=0
j=G
goto c
v: *_i32(a,uint32(b))=25886648
at=Fn34402(m,b+4,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
v=0
*_i64(a,uint32(b)+46)=v
*_i64(a,uint32(b)+40)=v
d=b+56
*_i64(a,uint32(d)+8)=v
D=1
*_u8(a,uint32(d)+4)=uint8(D)
*_i64(a,uint32(d)+16)=v
*_i32(a,uint32(d)+28)=21814
*_u8(a,uint32(d)+24)=uint8(D)
*_i32(a,uint32(d))=25886556
Fn33701(m,b,l0,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
q=0
aw= *_i32(a,uint32(l1))
if q<aw{i=q
j=q
goto c
}
ax=Fn37997(m,p)
a=m.M
e=Fn34278(m,ax+1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if e==0{G=q
goto h
}
az=Fn37985(m,e,p)
a=m.M
E=0
aA= *_i32(a,uint32(l1))
if E<aA{i=E
j=e
goto c
}
c=Fn34278(m,16)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if c==0{G=e
goto h
}
*_i32(a,uint32(c)+4)=2
*_i32(a,uint32(c))=b
aC=m.G0
F=16
h=aC-F
m.G0=h
aD=Fn37732(m,h)
a=m.M
a1= *_i64(a,uint32(h))
a2= *_i64(a,uint32(h)+8)
m.G0=h+F
aa=1000
a3=base.I64_div_s(a2,aa)
*_f64(a,uint32(c)+8)=base.F64_convert_i64_s(a1*aa+a3)
aE= *(*int32)(unsafe.Add(a,_consts[143]))
Fn35252(m,aE,e,c,l1)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(l1))
if 0<aG{i=c
j=e
goto c
}
l=c
goto b
w:Fn34280(m,j)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto x
y:l=0
goto b
r: *_i32(a,uint32(f)+12)= -1
aQ=m.G0
J=16
n=aQ-J
m.G0=n
aR=Fn37732(m,n)
a=m.M
a7= *_i64(a,uint32(n))
a8= *_i64(a,uint32(n)+8)
m.G0=n+J
ac=1000
a9=base.I64_div_s(a8,ac)
K= *(*int32)(unsafe.Add(a,_consts[143]))
L=f+12
N= *_i32(a,uint32(L))
O=N+1
P= *_i32(a,uint32(K)+28)
if P<=O{goto z
}
aS= *_i32(a,uint32(K))
Q=12
r=aS+N*Q+Q
w=O
A:aT= *_i32(a,uint32(r))
if 0<=aT{goto B
}
R=w+1
if R<P{r=r+12
w=R
goto A
}
s=0
i:if s!=0{goto C
}
D: *(*int32)(unsafe.Add(a,_consts[144]))=0
goto s
z:s=0
goto i
B: *_i32(a,uint32(L))=w
s=r
goto i
C:x=s
E:S= *_i32(a,uint32(x)+4)
aU= *_i32(a,uint32(S)+4)
if 0<aU{goto j
}
ba= *_f64(a,uint32(S)+8)
if base.F64_gt(base.F64_sub(base.F64_convert_i64_s(a7*ac+a9),ba),float64(180000))==0{goto j
}
aV= *(*int32)(unsafe.Add(a,_consts[143]))
Fn35261(m,aV,x)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
j:T= *(*int32)(unsafe.Add(a,_consts[143]))
U=f+12
V= *_i32(a,uint32(U))
W=V+1
X= *_i32(a,uint32(T)+28)
if X<=W{goto F
}
aX= *_i32(a,uint32(T))
Y=12
t=aX+V*Y+Y
y=W
G:aY= *_i32(a,uint32(t))
if 0<=aY{goto H
}
Z=y+1
if Z<X{t=t+12
y=Z
goto G
}
u=0
k:if u!=0{x=u
goto E
}
goto D
F:u=0
goto k
H: *_i32(a,uint32(U))=y
u=t
goto k
}
func Fn34624(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var u,v,w,c,x,d,y,z,A,B,C,D,E,p,F,b int32
var G,H,I,J,K,L,N,O,P,Q,R,S,T,U,j,V int32
var e,k,l,n,W,X,h,Y,Z,aa,ab,q,ac,ad,ae,af int32
var ag,ah,ai,aj,ak,r,i,al,am,an,ao,s,ap,aq,ar,as int32
var at,o,au,f,av,aw,ax,ay,az,g,aA,aB,aC,aD,aE,aF int32
var aG,t,aH,aI,aJ,aK int32
_,_=H,R
u=m.G0
v=m.G4
if u-v<65536{goto e
}
w=m.G0
c=w-48
m.G0=c
x= *_i32(a,uint32(l6))
if 0<x{goto c
}
d=l3-l2
if 0<=d{goto f
}
g:z=Fn35902(m,l4,d,l6)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto c
}
h:if 0<=d{goto i
}
j:C=Fn35902(m,l5,d,l6)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto c
}
k:E= *_i32(a,uint32(l6))
if 0<E{goto c
}
p=Fn34399(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b=Fn34211(m,p,l6)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn34397(m,p)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l6))
if J<=0{goto l
}
if b==0{goto c
}
b:aI= *_i32(a,uint32(b))
aJ= *_i32(a,uint32(aI)+4)
m.T0[aJ].(func(*base.Module,int32))(m,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c:m.G0=c+48
return
e:base.Wasm_trap_unreachable()
for{}
f:y= *_i32(a,uint32(l4)+8)
if d<=y{goto h
}
goto g
a:return
i:B= *_i32(a,uint32(l5)+8)
if d<=B{goto k
}
goto j
l:K= *_i32(a,uint32(b))
L= *_i32(a,uint32(K)+32)
m.T0[L].(func(*base.Module,int32,int32,int32))(m,b,l1,l6)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l6))
if 0<O{goto b
}
if l2!=0{goto m
}
n:T= *_i32(a,uint32(b))
U= *_i32(a,uint32(T)+52)
j=m.T0[U].(func(*base.Module,int32)int32)(m,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if j== -1{goto o
}
if l3<=j{goto p
}
k=j
n=l2
e=k
l=n
q:if l2<e{goto r
}
s:as= *_i32(a,uint32(b))
at= *_i32(a,uint32(as)+52)
o=m.T0[at].(func(*base.Module,int32)int32)(m,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if o== -1{f=e
goto d
}
if o<l3{k=o
n=e
e=k
l=n
goto q
}
f=e
d:if l3<=f{goto b
}
av= *_i32(a,uint32(l6))
if 0<av{goto b
}
Fn35797(m,l1,base.I64_extend_i32_s(f),base.I64_extend_i32_s(l3),c,l6)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(l6))
if 0<ax{goto b
}
Fn33044(m,l4,f,l6)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=m.G0
g=az-16
m.G0=g
aA=0
*_u8(a,uint32(g)+15)=uint8(aA)
aB= *_i32(a,uint32(l0)+4)
aC=Fn35251(m,aB,c,g+15)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=int32(*_u8(a,uint32(g)+15))
if aE==0{goto t
}
t=aC
u:m.G0=g+16
Fn33044(m,l5,t,l6)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
m:P= *_i32(a,uint32(b))
Q= *_i32(a,uint32(P)+64)
R=m.T0[Q].(func(*base.Module,int32,int32)int32)(m,b,l2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto n
o:f=l2
goto d
p:f=l2
goto d
r:Fn35797(m,l1,base.I64_extend_i32_s(l),base.I64_extend_i32_s(e),c,l6)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l6))
if 0<X{goto b
}
h= *_i32(a,uint32(l4)+4)
if-1<=h{goto v
}
w:Z=Fn35902(m,l4,h+1,l6)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{goto x
}
ab= *_i32(a,uint32(l4)+4)
q=ab
y:ac= *_i32(a,uint32(l4)+16)
*_i32(a,uint32(ac+q<<2))=l
ad= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l4)+4)=ad+1
x:ae=0
*_u8(a,uint32(c)+47)=uint8(ae)
af= *_i32(a,uint32(l0)+4)
ag=Fn35251(m,af,c,c+47)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=int32(*_u8(a,uint32(c)+47))
if ai==0{goto z
}
r=ag
A:i= *_i32(a,uint32(l5)+4)
if-1<=i{goto B
}
C:am=Fn35902(m,l5,i+1,l6)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{goto D
}
ao= *_i32(a,uint32(l5)+4)
s=ao
E:ap= *_i32(a,uint32(l5)+16)
*_i32(a,uint32(ap+s<<2))=r
aq= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=aq+1
D:ar= *_i32(a,uint32(l6))
if 0<ar{goto b
}
goto s
v:Y= *_i32(a,uint32(l4)+8)
if h<Y{q=h
goto y
}
goto w
z:aj= *_i32(a,uint32(l0)+4)
ak= *_i32(a,uint32(aj)+24)
r=ak
goto A
B:al= *_i32(a,uint32(l5)+8)
if i<al{s=i
goto E
}
goto C
t:aF= *_i32(a,uint32(l0)+4)
aG= *_i32(a,uint32(aF)+24)
t=aG
goto u
}
func Fn34635(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var E,bf,b,U,bg,av,bh,g,n,i,h,w,F,j,bi,V int32
var W,aw,X,c,ax,bj,G,bk,bl,bm,Y,Z,aa,ay,p,x int32
var az,aA,aB,d,bn,aC,H,aD,bo,bp,bq,ab,ac,aE,aF,aG int32
var aH,br,aI,q,aJ,bs,aK,aL,aM,I,J,r,bt,ad,ae,aN int32
var af,e,aO,bu,K,bv,bw,bx,ag,ah,ai,aP,s,y,aQ,aR int32
var aS,f,by,aT,L,aU,bz,bA,bB,aj,ak,aV,aW,aX,aY,bC int32
var aZ,t,a0,bD,a1,a2,a3,N,al,am,bE,a4,a5,a6,a7,an int32
var O,k,z,A,l,ao,ap,a8,bF,aq,P,bG,ar,as,bH,a9 int32
var ba,bb,bc,B,u,Q,bI,bd,o,R,at,S,bJ,bK,bL,bM int32
var bN,bO,v,au,T,be,bP,C,D,bQ,bR int32
var bS,bT int64
_=bQ
E=0
bf=m.G0
b=bf-32
m.G0=b
*_i32(a,uint32(b)+28)= -1
*_i32(a,uint32(b)+16)=E
U= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+24)=U
*_i32(a,uint32(b)+20)=U
*_i32(a,uint32(b)+12)=U
bS=Fn35792(m,l1)
a=m.M
bg=m.ExcPending
if bg!=0{goto d
}
av=Fn35789(m,l1)
a=m.M
bh=m.ExcPending
if bh!=0{goto d
}
if av<0{C=E
D=E
goto e
}
g=av
n=1
i=E
x:if n==1{goto y
}
k=b+16
z= *_i32(a,uint32(k)+8)
if z==0{goto z
}
A=z+2
l=int32(*_u16(a,uint32(z)))
ao= *_i32(a,uint32(k)+12)
if 0<=ao{goto A
}
if uint32(l)<48{goto B
}
if uint32(l)<64{goto C
}
if base.I32_extend16_s(l)<0{goto f
}
aq=l&63
if uint32(l)<16448{P=A
goto m
}
if 32704<=uint32(l){goto D
}
P=z+4
m:if 47<uint32(aq){ar=P
as=aq
goto n
}
bG=Fn34938(m,k,P,aq,g)
a=m.M
u=bG
a:Q=u
E:bT=Fn35792(m,l1)
a=m.M
bI=m.ExcPending
if bI!=0{goto d
}
bd=base.I32_wrap_i64(bT)-base.I32_wrap_i64(bS)
if 2<=Q{goto F
}
if Q==0{C=i
D=n
goto e
}
T=i
G:if l2<=bd{C=T
D=n
goto e
}
be=Fn35789(m,l1)
a=m.M
bP=m.ExcPending
if bP!=0{goto d
}
if 0<=be{g=be
n=n+1
i=T
goto x
}
C=T
D=n
e:if l7!=0{goto H
}
I:bQ=Fn32234(m,b+16)
a=m.M
bR=m.ExcPending
if bR==0{m.G0=b+32
return C
}
d:return 0
y: *_i32(a,uint32(b)+28)= -1
h=b+16
w= *_i32(a,uint32(b)+20)
F=w+2
j=int32(*_u16(a,uint32(w)))
if uint32(j)<48{goto J
}
if uint32(j)<64{goto K
}
if base.I32_extend16_s(j)<0{goto o
}
J=j&63
if uint32(j)<16448{r=F
goto p
}
if 32704<=uint32(j){goto L
}
r=w+4
p:if 47<uint32(J){al=r
am=J
goto q
}
if J!=0{goto M
}
bt=int32(*_u16(a,uint32(r)))
ad=bt
ae=r+2
N:aN=ad+1
if 5<=ad{goto O
}
aQ=aN
aR=ae
P:aS=aQ+1
f=aR
Q:by=int32(*_u16(a,uint32(f)))
if by==g{goto R
}
bC=int32(*_u16(a,uint32(f)+2))
aZ=bC&32767
if uint32(aZ)<16384{t=f+4
goto r
}
if aZ!=32767{t=f+6
goto r
}
t=f+8
r:a0=aS-1
if 2<a0{aS=a0
f=t
goto Q
}
bD=int32(*_u16(a,uint32(t)))
if bD==g{goto S
}
a2=0
*_i32(a,uint32(h)+8)=a2
a3=a2
T:N=a3
g:O=N
h:Q=O
goto E
J:if j!=0{goto U
}
bi=int32(*_u16(a,uint32(F)))
V=bi
W=w+4
V:aw=V+1
if 5<=V{goto W
}
az=aw
aA=W
X:aB=az+1
d=aA
Y:bn=int32(*_u16(a,uint32(d)))
if bn==g{goto Z
}
br=int32(*_u16(a,uint32(d)+2))
aI=br&32767
if uint32(aI)<16384{q=d+4
goto s
}
if aI!=32767{q=d+6
goto s
}
q=d+8
s:aJ=aB-1
if 2<aJ{aB=aJ
d=q
goto Y
}
bs=int32(*_u16(a,uint32(q)))
if bs==g{goto aa
}
aL=0
*_i32(a,uint32(h)+8)=aL
aM=aL
ab:I=aM
i:O=I
goto h
U:V=j
W=F
goto V
W:X=aw
c=W
ac:ax=int32(uint32(X)>>1)
bj=int32(*_u16(a,uint32(c)))
if g<bj{goto ad
}
aa=X-ax
ay=int32(*_u16(a,uint32(c)+2))
if uint32(ay)<64512{goto ae
}
if ay==65535{goto af
}
p=aa
x=c+6
j:if 5<p{X=p
c=x
goto ac
}
az=p
aA=x
goto X
ad:G=int32(*_u16(a,uint32(c)+2))
if uint32(G)<64512{Y=G
Z=c+4
goto t
}
if G==65535{goto ag
}
bm=int32(*_u16(a,uint32(c)+4))
Y=bm|G<<16+67108864
Z=c+6
t:p=ax
x=Z+Y<<1
goto j
ag:bk=int32(*_u16(a,uint32(c)+6))
bl=int32(*_u16(a,uint32(c)+4))
Y=bk|bl<<16
Z=c+8
goto t
ae:p=aa
x=c+4
goto j
af:p=aa
x=c+8
goto j
Z:aC=d+2
H=int32(*_i16(a,uint32(aC)))
if H<0{goto ah
}
aD=H&65535
if uint32(H)<16384{ab=aD
ac=d+4
goto u
}
if H!=32767{goto ai
}
bp=int32(*_u16(a,uint32(d)+6))
bq=int32(*_u16(a,uint32(d)+4))
ab=bp|bq<<16
ac=d+8
u:aE=1
aF=ac+ab<<(uint(aE)%32)
aG=int32(*_u16(a,uint32(aF)))
if 64<=uint32(aG){goto aj
}
aH=aE
ak: *_i32(a,uint32(h)+8)=aF
I=aH
goto i
ah: *_i32(a,uint32(h)+8)=aC
I=2
goto i
ai:bo=int32(*_u16(a,uint32(d)+4))
ab=bo|aD<<16-1073741824
ac=d+6
goto u
aj:aH=int32(uint32(aG)>>15)^3
goto ak
aa: *_i32(a,uint32(h)+8)=q+2
aK=int32(*_u16(a,uint32(q)+2))
if uint32(aK)<64{aM=1
goto ab
}
I=int32(uint32(aK)>>15)^3
goto i
k:O=an
goto h
o:a7=0
*_i32(a,uint32(h)+8)=a7
an=a7
goto k
q:bE=int32(*_u16(a,uint32(al)))
if g!=bE{goto o
}
a4=al+2
*_i32(a,uint32(h)+8)=a4
*_i32(a,uint32(h)+12)=am-49
a5=1
if am!=48{an=a5
goto k
}
a6=int32(*_u16(a,uint32(a4)))
if uint32(a6)<64{an=a5
goto k
}
O=int32(uint32(a6)>>15)^3
goto h
K:al=F
am=j
goto q
L:r=w+6
goto p
M:ad=J
ae=r
goto N
O:af=aN
e=ae
al:aO=int32(uint32(af)>>1)
bu=int32(*_u16(a,uint32(e)))
if g<bu{goto am
}
ai=af-aO
aP=int32(*_u16(a,uint32(e)+2))
if uint32(aP)<64512{goto an
}
if aP==65535{goto ao
}
s=ai
y=e+6
l:if 5<s{af=s
e=y
goto al
}
aQ=s
aR=y
goto P
am:K=int32(*_u16(a,uint32(e)+2))
if uint32(K)<64512{ag=K
ah=e+4
goto v
}
if K==65535{goto ap
}
bx=int32(*_u16(a,uint32(e)+4))
ag=bx|K<<16+67108864
ah=e+6
v:s=aO
y=ah+ag<<1
goto l
ap:bv=int32(*_u16(a,uint32(e)+6))
bw=int32(*_u16(a,uint32(e)+4))
ag=bv|bw<<16
ah=e+8
goto v
an:s=ai
y=e+4
goto l
ao:s=ai
y=e+8
goto l
R:aT=f+2
L=int32(*_i16(a,uint32(aT)))
if L<0{goto aq
}
aU=L&65535
if uint32(L)<16384{aj=aU
ak=f+4
goto w
}
if L!=32767{goto ar
}
bA=int32(*_u16(a,uint32(f)+6))
bB=int32(*_u16(a,uint32(f)+4))
aj=bA|bB<<16
ak=f+8
w:aV=1
aW=ak+aj<<(uint(aV)%32)
aX=int32(*_u16(a,uint32(aW)))
if 64<=uint32(aX){goto as
}
aY=aV
at: *_i32(a,uint32(h)+8)=aW
N=aY
goto g
aq: *_i32(a,uint32(h)+8)=aT
N=2
goto g
ar:bz=int32(*_u16(a,uint32(f)+4))
aj=bz|aU<<16-1073741824
ak=f+6
goto w
as:aY=int32(uint32(aX)>>15)^3
goto at
S: *_i32(a,uint32(h)+8)=t+2
a1=int32(*_u16(a,uint32(t)+2))
if uint32(a1)<64{a3=1
goto T
}
N=int32(uint32(a1)>>15)^3
goto g
z:u=0
goto a
b:u=B
goto a
f:bc=0
*_i32(a,uint32(k)+8)=bc
B=bc
goto b
A:if g!=l{goto f
}
*_i32(a,uint32(k)+8)=A
ap=1
*_i32(a,uint32(k)+12)=ao-ap
if ao!=0{B=ap
goto b
}
a8=int32(*_u16(a,uint32(A)))
if uint32(a8)<64{B=ap
goto b
}
u=int32(uint32(a8)>>15)^3
goto a
B:bF=Fn34938(m,k,A,l,g)
a=m.M
u=bF
goto a
n:bH=int32(*_u16(a,uint32(ar)))
if g!=bH{goto f
}
a9=ar+2
*_i32(a,uint32(k)+8)=a9
*_i32(a,uint32(k)+12)=as-49
ba=1
if as!=48{B=ba
goto b
}
bb=int32(*_u16(a,uint32(a9)))
if uint32(bb)<64{B=ba
goto b
}
u=int32(uint32(bb)>>15)^3
goto a
C:ar=A
as=l
goto n
D:P=z+6
goto m
F:if i<l3{goto au
}
au=i
av:if Q!=2{T=au
goto G
}
C=au
D=n
goto e
au:if l6!=0{goto aw
}
ax:if l4!=0{goto ay
}
az:if l5!=0{goto aA
}
aB:au=i+1
goto av
aw:o= *_i32(a,uint32(b)+24)
R=int32(*_i16(a,uint32(o)))
at=R&65535
if R<0{goto aC
}
if uint32(R)<=16447{goto aD
}
if uint32(R)<=32703{goto aE
}
bN=int32(*_u16(a,uint32(o)+4))
bO=int32(*_u16(a,uint32(o)+2))
v=bN|bO<<16
c: *_i32(a,uint32(l6+i<<2))=v
goto ax
aC:S=at&32767
if uint32(S)<16384{v=S
goto c
}
if S==32767{bK=int32(*_u16(a,uint32(o)+4))
bL=int32(*_u16(a,uint32(o)+2))
v=bK|bL<<16
goto c
}
bJ=int32(*_u16(a,uint32(o)+2))
v=bJ|S<<16-1073741824
goto c
aD:v=int32(uint32(at)>>6)-1
goto c
aE:bM=int32(*_u16(a,uint32(o)+2))
v=bM|at<<10&33488896-16842752
goto c
ay: *_i32(a,uint32(l4+i<<2))=bd
goto az
aA: *_i32(a,uint32(l5+i<<2))=n
goto aB
H: *_i32(a,uint32(l7))=D
goto I
}
func Fn35199(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,V,b,W,C,X,Y,q,Z,aa,ab,f,ac,D,g,h int32
var E,i,ad,F,j,ae,G,r,H,af,I,k,s,t,ag,c int32
var ah,J,u,K,ai,v,L,aj,w,N,ak,x,y,al,am,an int32
var ao,l,O,ap,aq,ar,as,at,d,z,au,av,aw,ax,ay,az int32
var P,aA,aB,Q,R,aC,aD,aE,S,aF,aG,aH,aI,aJ,aK,T int32
var n,aL,A,U,aM,B,aN,o,aO,aP,aQ,p int32
var aR int64
_,_,_,_,_=an,as,ax,aF,aH
e=0
V=m.G0
b=V-176
m.G0=b
W= *_i32(a,uint32(l4))
if e<W{p=e
goto b
}
if 5<=uint32(l2){goto g
}
C=0
*_i32(a,uint32(b)+172)=C
if l1==C{goto h
}
q=l1
i: *_i32(a,uint32(b)+108)=q
Z=Fn37997(m,q)
a=m.M
*_i32(a,uint32(b)+112)=Z
aR= *_i64(a,uint32(b)+108)
*_i64(a,uint32(b))=aR
Fn35315(m,b+116,b,b+172)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b)+172)
if 0<ab{goto j
}
f=int32(*_u16(a,uint32(l0)))
if uint32(f)<=127{goto k
}
l:D=0
m: *_u8(a,uint32(b+104))=uint8(D)
g=l0+2
h=b+105
E=4
n:i=int32(*_u16(a,uint32(g)))
if uint32(i)<=127{goto o
}
p:F=0
q: *_u8(a,uint32(h))=uint8(F)
j=int32(*_u16(a,uint32(g+2)))
if uint32(j)<=127{goto r
}
s:G=0
t: *_u8(a,uint32(h+1))=uint8(G)
r=2
H=E-r
if r<H{g=g+4
h=h+r
E=H
goto n
}
af=0
*_u8(a,uint32(b)+107)=uint8(af)
I=b+104
if I!=0{goto u
}
v: *_i32(a,uint32(b)+172)=0
ag= *_i32(a,uint32(b)+116)
c=Fn35658(m,8636814,ag,b+172)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if base.B2i32(l2!=4)&base.B2i32(l2&6!=2)==0{goto w
}
S=l2
x:aF=Fn35666(m,c,26244195,c,b+172)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn35660(m,c,b+104,c,b+172)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=Fn35656(m,c,S,l3,b+172)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
T=aJ
y:n= *_i32(a,uint32(b)+172)
if 0<n{goto c
}
switch n+128{case 0:goto z
case 1:goto d
default:}
c:if 0<n{goto A
}
B=T
B:if c==0{o=B
goto e
}
Fn35641(m,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
o=B
e:aO=int32(*_u8(a,uint32(b)+124))
if aO==0{p=o
goto b
}
aP= *_i32(a,uint32(b)+116)
Fn34280(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
p=o
b:m.G0=b+176
return p
g: *_i32(a,uint32(l4))=1
p=e
goto b
h:X=Fn34392(m)
a=m.M
Y=m.ExcPending
if Y==0{q=X
goto i
}
a:return 0
j: *_i32(a,uint32(l4))=1
o=e
goto e
k:ac= *_i32(a,uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[145]))
if int32(uint32(ac)>>(uint(f)%32))&1!=0{D=f
goto m
}
goto l
o:ad= *_i32(a,uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[145]))
if int32(uint32(ad)>>(uint(i)%32))&1!=0{F=i
goto q
}
goto p
r:ae= *_i32(a,uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[145]))
if int32(uint32(ae)>>(uint(j)%32))&1!=0{G=j
goto t
}
goto s
u:k=I
C:s=int32(*_u8(a,uint32(k)))
if uint32((s-97)&255)<26{goto D
}
t=s
E: *_u8(a,uint32(k))=uint8(t)
if t&255!=0{k=k+1
goto C
}
goto v
D:t=s-32
goto E
w:J=0
*_i32(a,uint32(b)+100)=J
*_i32(a,uint32(b)+52)=40
*_u16(a,uint32(b)+56)=uint16(J)
*_i32(a,uint32(b)+48)=b+57
switch l2-3{case 0:goto F
case 1:goto G
default:}
u=b+40
K=26244112
*_i32(a,uint32(u))=K
ai=Fn37997(m,K)
a=m.M
*_i32(a,uint32(u)+4)=ai
x=b+44
y=u
f:al= *_i32(a,uint32(y))
am= *_i32(a,uint32(x))
an=Fn34270(m,b+48,al,am,b+172)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
l=b+16
O=9440401
*_i32(a,uint32(l))=O
ap=Fn37997(m,O)
a=m.M
*_i32(a,uint32(l)+4)=ap
aq= *_i32(a,uint32(l))
ar= *_i32(a,uint32(l)+4)
as=Fn34270(m,b+48,aq,ar,b+172)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d=b+8
z=b+104
*_i32(a,uint32(d))=z
if z==0{goto H
}
au=Fn37997(m,z)
a=m.M
*_i32(a,uint32(d)+4)=au
I:av= *_i32(a,uint32(d))
aw= *_i32(a,uint32(d)+4)
ax=Fn34270(m,b+48,av,aw,b+172)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(b)+48)
P=Fn35659(m,c,az,l3,b+172)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(b)+172)
if aB==2{goto J
}
R=l2
K:aC=int32(*_u8(a,uint32(b)+56))
if aC!=0{goto L
}
M:if P!=0{T=P
goto y
}
S=R
goto x
G:w=b+24
N=26244176
*_i32(a,uint32(w))=N
ak=Fn37997(m,N)
a=m.M
*_i32(a,uint32(w)+4)=ak
x=b+28
y=w
goto f
F:v=b+32
L=26244144
*_i32(a,uint32(v))=L
aj=Fn37997(m,L)
a=m.M
*_i32(a,uint32(v)+4)=aj
x=b+36
y=v
goto f
H: *_i32(a,uint32(d)+4)=0
goto I
J: *_i32(a,uint32(l4))= -128
Q=0
*_i32(a,uint32(b)+172)=Q
R=Q
goto K
L:aD= *_i32(a,uint32(b)+48)
Fn34280(m,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto M
d: *_i32(a,uint32(l4))=n
goto c
z:aL= *_i32(a,uint32(l4))
if aL== -127{goto c
}
goto d
A:A=0
N:U=A+2
aM=int32(*_u16(a,uint32(l0+A)))
if aM!=0{A=U
goto N
}
*_i32(a,uint32(l4))= -127
*_i32(a,uint32(l3))=(U-2)>>1
B=l0
goto B
}
func Fn35242(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,M,N,O,P,Q,R,S,T,U,V,W,X int32
var Y,Z,aa,ab,ac,ad,a,ae,af int32
if l3<8{goto b
}
if uint32(l3)<14{goto c
}
if uint32(l3)<32{goto d
}
if uint32(l3)<62{goto e
}
if uint32(l3)<128{goto f
}
if uint32(l3)<252{goto g
}
if uint32(l3)<510{goto h
}
if uint32(l3)<1022{goto i
}
if uint32(l3)<2040{goto j
}
if uint32(l3)<4094{goto k
}
if uint32(l3)<8192{goto l
}
if uint32(l3)<16382{goto m
}
if uint32(l3)<32750{goto n
}
if uint32(l3)<65522{goto o
}
if uint32(l3)<131072{goto p
}
if uint32(l3)<262140{goto q
}
if uint32(l3)<524288{goto r
}
if uint32(l3)<1048574{goto s
}
if uint32(l3)<2097144{goto t
}
if uint32(l3)<4194302{goto u
}
if uint32(l3)<8388594{goto v
}
if uint32(l3)<16777214{goto w
}
if uint32(l3)<33554394{goto x
}
if uint32(l3)<67108860{goto y
}
if uint32(l3)<134217690{goto z
}
if uint32(l3)<268435400{goto A
}
if uint32(l3)<536870910{goto B
}
if 1073741789<uint32(l3){goto C
}
a=27
D:ae=Fn35241(m,l0,l1,l2,a,l4)
af=m.ExcPending
if af!=0{goto a
}
return ae
b:b=Fn35241(m,l0,l1,l2,0,l4)
c=m.ExcPending
if c==0{return b
}
a:return 0
c:d=Fn35241(m,l0,l1,l2,1,l4)
e=m.ExcPending
if e!=0{goto a
}
return d
d:f=Fn35241(m,l0,l1,l2,2,l4)
g=m.ExcPending
if g!=0{goto a
}
return f
e:h=Fn35241(m,l0,l1,l2,3,l4)
i=m.ExcPending
if i!=0{goto a
}
return h
f:j=Fn35241(m,l0,l1,l2,4,l4)
k=m.ExcPending
if k!=0{goto a
}
return j
g:l=Fn35241(m,l0,l1,l2,5,l4)
n=m.ExcPending
if n!=0{goto a
}
return l
h:o=Fn35241(m,l0,l1,l2,6,l4)
p=m.ExcPending
if p!=0{goto a
}
return o
i:q=Fn35241(m,l0,l1,l2,7,l4)
r=m.ExcPending
if r!=0{goto a
}
return q
j:s=Fn35241(m,l0,l1,l2,8,l4)
t=m.ExcPending
if t!=0{goto a
}
return s
k:u=Fn35241(m,l0,l1,l2,9,l4)
v=m.ExcPending
if v!=0{goto a
}
return u
l:w=Fn35241(m,l0,l1,l2,10,l4)
x=m.ExcPending
if x!=0{goto a
}
return w
m:y=Fn35241(m,l0,l1,l2,11,l4)
z=m.ExcPending
if z!=0{goto a
}
return y
n:A=Fn35241(m,l0,l1,l2,12,l4)
B=m.ExcPending
if B!=0{goto a
}
return A
o:C=Fn35241(m,l0,l1,l2,13,l4)
D=m.ExcPending
if D!=0{goto a
}
return C
p:E=Fn35241(m,l0,l1,l2,14,l4)
F=m.ExcPending
if F!=0{goto a
}
return E
q:G=Fn35241(m,l0,l1,l2,15,l4)
H=m.ExcPending
if H!=0{goto a
}
return G
r:I=Fn35241(m,l0,l1,l2,16,l4)
J=m.ExcPending
if J!=0{goto a
}
return I
s:K=Fn35241(m,l0,l1,l2,17,l4)
L=m.ExcPending
if L!=0{goto a
}
return K
t:M=Fn35241(m,l0,l1,l2,18,l4)
N=m.ExcPending
if N!=0{goto a
}
return M
u:O=Fn35241(m,l0,l1,l2,19,l4)
P=m.ExcPending
if P!=0{goto a
}
return O
v:Q=Fn35241(m,l0,l1,l2,20,l4)
R=m.ExcPending
if R!=0{goto a
}
return Q
w:S=Fn35241(m,l0,l1,l2,21,l4)
T=m.ExcPending
if T!=0{goto a
}
return S
x:U=Fn35241(m,l0,l1,l2,22,l4)
V=m.ExcPending
if V!=0{goto a
}
return U
y:W=Fn35241(m,l0,l1,l2,23,l4)
X=m.ExcPending
if X!=0{goto a
}
return W
z:Y=Fn35241(m,l0,l1,l2,24,l4)
Z=m.ExcPending
if Z!=0{goto a
}
return Y
A:aa=Fn35241(m,l0,l1,l2,25,l4)
ab=m.ExcPending
if ab!=0{goto a
}
return aa
B:ac=Fn35241(m,l0,l1,l2,26,l4)
ad=m.ExcPending
if ad!=0{goto a
}
return ac
C:a=28
goto D
}
func Fn35710(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,f,d,G,H,g,I,J,K,i,j,L,k,ac,l,h int32
var N,n,o,p,ad,ae,O,q,P,Q,r,s,R,S,t,af int32
var ag,u,v,T,w,x,y,U,ah,V,W,X,z,Y,A,B int32
var e,C,ai,D,Z,E,F,aa,aj,b,ab int32
c= -1
if l3==0{b=c
goto b
}
f= *_i32(a,uint32(l3))
if f==0{b=c
goto b
}
d=l1&268435455
switch int32(uint32(l1)>>28)-2{case 0:goto c
default:b=c
case 2:goto d
case 3:goto e
}
b:return b
a:ab= -1
*_i32(a,uint32(l2))=ab
return ab
d:if d==0{b=c
goto b
}
W= *_i32(a,uint32(l0)+4)
X=W+d<<2
z= *_i32(a,uint32(X))
if z<=0{goto a
}
Y=X+4
A=z
B=0
f:e=int32(uint32(A+B)>>1)
C= *_i32(a,uint32(Y+e<<2))
if 0<=C{goto g
}
ai= *_i32(a,uint32(l0)+12)
D=ai+C&2147483647
h:Z=Fn37990(m,f,D)
a=m.M
if Z<0{goto i
}
if Z==0{goto j
}
E=A
F=e+1
k:if F<E{A=E
B=F
goto f
}
goto a
e:ae= *_i32(a,uint32(l0)+8)
O=ae+d<<1
q=int32(*_u16(a,uint32(O)))
if q==0{goto a
}
P=0
Q= *_i32(a,uint32(l0)+20)
r=q
s=P
l:R=r+s
S=O+2+R&-2
t=int32(*_u16(a,uint32(S)))
if t<Q{goto m
}
ag= *_i32(a,uint32(l0)+12)
u=ag+t+(P-Q)
n:v=int32(uint32(R)>>1)
T=Fn37990(m,f,u)
a=m.M
if T<0{goto o
}
if T==0{goto p
}
w=r
x=v+1
q:if w<=x{goto a
}
r=w
s=x
goto l
c:if d==0{b=c
goto b
}
G= *_i32(a,uint32(l0)+4)
H=G+d<<2
g=int32(*_u16(a,uint32(H)))
if g==0{goto a
}
I=H+2
J=0
K= *_i32(a,uint32(l0)+20)
i=g
j=J
r:L=i+j
k=int32(*_u16(a,uint32(I+L&-2)))
if k<K{goto s
}
ac= *_i32(a,uint32(l0)+12)
l=ac+k+(J-K)
t:h=int32(uint32(L)>>1)
N=Fn37990(m,f,l)
a=m.M
if N<0{goto u
}
if N==0{goto v
}
n=i
o=h+1
w:if o<n{i=n
j=o
goto r
}
goto a
v: *_i32(a,uint32(l2))=h
*_i32(a,uint32(l3))=l
p=1
ad= *_i32(a,uint32(I+g<<(uint(p)%32)+(g^-1)&p<<(uint(p)%32)+h<<2))
return ad
s:l=k+G
goto t
u:n=h
o=j
goto w
p: *_i32(a,uint32(l2))=v
*_i32(a,uint32(l3))=u
y=int32(*_u16(a,uint32(S+q<<1)))
U= *_i32(a,uint32(l0)+32)
if U<=y{goto x
}
V=y
y:return V|1610612736
m:af= *_i32(a,uint32(l0)+4)
u=af+t
goto n
o:w=v
x=s
goto q
x:ah= *_i32(a,uint32(l0)+28)
V=ah+(y-U)
goto y
j: *_i32(a,uint32(l2))=e
*_i32(a,uint32(l3))=D
aa=2
aj= *_i32(a,uint32(Y+z<<(uint(aa)%32)+e<<(uint(aa)%32)))
b=aj
goto b
g:D=C+W
goto h
i:E=e
F=B
goto k
}
func Fn36012(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,Z,x,y,z,aa,ab,A,B,c,g,ac,C,ad,ae,af int64
var D,k,l,n,E,F,G,h,i,o,H,I,ag int64
var ah,b,ai,J,d,aj,ak,K,al,L,N,am,an,ao,p,O int32
var ap,q,aq,ar,as,at,P,Q,au,e,av,R,aw,ax,S,ay int32
var az,T,aA,U,aB,f,aC,V,aD,aE,aF,aG,W,aH,r,aI int32
var aJ,X,aK,s,t,aL,aM,aN,u,Y,v,j int32
_,_,_,_,_,_,_,_,_=aj,al,an,aq,as,av,aC,aI,aM
w=0
ah=m.G0
b=ah-80
m.G0=b
*_i32(a,uint32(b)+44)= -1
if l1==0{goto e
}
if l2==0{goto f
}
J=l2
g:d= *_i32(a,uint32(l1))
aj=28252964
ak= *(*int32)(unsafe.Add(a,_consts[146]))
K=1
*(*int32)(unsafe.Add(a,_consts[146]))=ak+K
al=27933624
L= *(*int32)(unsafe.Add(a,_consts[147]))
*(*int32)(unsafe.Add(a,_consts[147]))=L+K
N= *_i32(a,uint32(J)+8)
if L==0{goto h
}
i:if N!=0{goto j
}
p=8454998
k:O= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(O)+176)
q=ap&16
Z= *_i64(a,uint32(O)+88)
if 0<=Z{goto l
}
A=w
B=w
m: *_i32(a,uint32(l0)+4)=0
R=Fn36009(m,l0,l1,p)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if 0<R{goto n
}
s=R
o:if q!=0{u=s
goto c
}
t=s
p:aL= *_i32(a,uint32(l0))
ag= *_i64(a,uint32(aL)+88)
if ag<0{u=t
goto c
}
aM=Fn36101(m,d,4,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
u=t
c:if 0<=u{goto q
}
Y= *_i32(a,uint32(l0)+4)
if Y!=0{j=Y
goto b
}
v= -11
r: *_i32(a,uint32(l0)+4)=v
j=v
b:m.G0=b+80
return j
e:j= -9
goto b
f:ai= *_i32(a,uint32(l1)+36)
J=ai
goto g
h:am= *(*int32)(unsafe.Add(a,_consts[148]))
an=m.T0[am].(func(*base.Module)int32)(m)
a=m.M
ao=m.ExcPending
if ao==0{goto i
}
a:return 0
j:p=N
goto k
l:if q==0{goto s
}
t:as=Fn36101(m,d,1,b+44)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
P= *_i32(a,uint32(l0))
x= *_i64(a,uint32(P)+88)
*_i64(a,uint32(b)+48)=x
y= *_i64(a,uint32(P)+96)
*_i64(a,uint32(b)+56)=y
Q=b- -64
au=m.G0
e=au-16
m.G0=e
*_i64(a,uint32(e)+8)=0
z=1000000000
av=Fn37745(m,0,z,e+8)
a=m.M
aa= *_i64(a,uint32(e)+8)
ab=base.I64_div_u_s(aa,z)
if Q!=0{goto u
}
v:m.G0=e+16
*_i64(a,uint32(b)+72)=0
A=x
B=y
goto m
s:aq=Fn36101(m,d,4,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto t
u: *_i64(a,uint32(Q))=ab
goto v
n:if q!=0{v= -18
goto r
}
c=A
g=B
w:ax= *_i32(a,uint32(l0))
ac= *_i64(a,uint32(ax)+88)
if 0<=ac{goto x
}
H=c
I=g
y:X=Fn36009(m,l0,l1,p)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if 0<X{c=H
g=I
goto w
}
s=X
goto o
x:S=int32(*_u8(a,uint32(d)+20))
ay=base.B2i32(S&3==2)
az=int32(*(*uint8)(unsafe.Add(a,_consts[149])))
if az&1!=0{goto z
}
A:U=b+24
aB=m.G0
f=aB-16
m.G0=f
*_i64(a,uint32(f)+8)=0
C=1000000000
aC=Fn37745(m,0,C,f+8)
a=m.M
ad= *_i64(a,uint32(f)+8)
ae=base.I64_div_u_s(ad,C)
if U!=0{goto B
}
C:m.G0=f+16
af= *_i64(a,uint32(b)+64)
D= *_i64(a,uint32(b)+24)
k=0
*_i64(a,uint32(b)+32)=k
V= -1
l= *_i64(a,uint32(b)+72)
aD=base.B2i32(k<l)
n=D-af-base.I64_extend_i32_u(aD)
if c<n{r=V
goto d
}
if k<l{goto D
}
E=0
E:F=E-l
if base.B2i32(c==n)&base.B2i32(g<F)!=0{r=V
goto d
}
*_i64(a,uint32(b)+64)=D
G=0
*_i64(a,uint32(b)+72)=G
h=g-F
if h<G{goto F
}
i=h
G: *_i64(a,uint32(b)+56)=i
o=c-n+h>>63
*_i64(a,uint32(b)+48)=o
aE=int32(*(*uint8)(unsafe.Add(a,_consts[149])))
if aE&1!=0{goto H
}
I:aG= *_i32(a,uint32(b)+44)
W=Fn35979(m,l0,aG,b+48,ay)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if 0<=W{goto J
}
r=W
d: *_i32(a,uint32(l0)+4)= -5
t=r
goto p
z:if S&3==2{goto K
}
T=9090271
L: *_i32(a,uint32(b)+16)=T
Fn36001(m,1,9735916,b+16)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto A
K:T=8889968
goto L
B: *_i64(a,uint32(U))=ae
goto C
J:aI=Fn36101(m,d,4,1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
H=o
I=i
goto y
D:E=1000000
goto E
F:i=h+1000000
goto G
H: *_u32(a,uint32(b)+8)=uint32(i)
*_u32(a,uint32(b)+4)=uint32(o)
*_i32(a,uint32(b))=l0
Fn36001(m,1,9744074,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto I
q:j=0
goto b
}
func Fn36142(m*base.Module,l0 int32)int32{a:=m.M
var e,b,Q,v,w,x,y,R,z,A,B,C,S,f,c,T int32
var U,V,D,E,F,G,H,I,h,W,X,k,Y,J,g,Z int32
var aa,ab,ac,ad,K,ae,af,ag,ah,ai,aj,l,n,L,i,N int32
var o,j,O,p,ak,q,r,P,s,t,u,d,al int32
var am,an,ao,ap,aq,ar,as int64
e= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(l0)+12)
Q= *_i32(a,uint32(l0)+24)
if Q!=0{goto k
}
switch e{case 0:goto l
case 1:goto m
default:}
g:f= -1
e:c= *_i32(a,uint32(b)+16)
T= *_i32(a,uint32(b)+24)
if T!=0{goto n
}
switch c{case 0:D=3
E=4
goto i
case 1:goto o
default:}
d:W= *_i32(a,uint32(l0)+20)
if e!=W{goto f
}
X= *_i32(a,uint32(b)+20)
if c!=X{goto f
}
k=0
if e==k{g=k
goto j
}
if c==0{g=k
goto j
}
Y=base.I32_div_s(int32(2147483647),c)
if Y<=e{goto p
}
J=c*e
q:g=J
j:if 0<=g{goto r
}
return-201
k:switch e{case 0:goto s
case 1:default:goto g
}
R= *_i32(a,uint32(l0)+20)
if R!= -1{goto g
}
f=2
goto e
s:v= -1
w= *_i32(a,uint32(l0)+20)
if w==v{goto t
}
x=v
u:if w!=1{goto v
}
y=0
w:f=y
goto e
t:x=1
goto u
v:y=x
goto w
m:S= *_i32(a,uint32(l0)+20)
if S!= -1{goto g
}
f=5
goto e
l:z= -1
A= *_i32(a,uint32(l0)+20)
if A==z{goto x
}
B=z
y:if A==1{goto z
}
C=B
A:f=C
goto e
x:B=4
goto y
z:C=3
goto A
f:return 0
c: *_i32(a,uint32(b)+12)=0
af=m.G0
ag=m.G4
if af-ag<65536{goto B
}
ah=m.G0
m.G0=ah-32
if b==0{goto a
}
ai= *_i32(a,uint32(b))
switch ai{case 0:goto C
case 1:goto D
default:case 3:goto E
case 4:goto F
case 5:goto G
case 6:goto H
case 7,8:goto I
}
a:al=m.G0
m.G0=al+32
Fn38023(m,b)
a=m.M
goto f
r: *_i32(a,uint32(l0)+16)=g
*_i32(a,uint32(l0)+20)=g
ae= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+12)=ae
goto c
J:Z= *_i32(a,uint32(h*24+f<<2)+uint32(_consts[150]))
switch Z-1{case 0:goto K
case 1:goto L
case 2:goto M
case 3:goto N
case 4:goto O
case 5:goto P
default:goto f
}
h:if f<0{goto d
}
if 0<=h{goto J
}
goto d
i:F= -1
G= *_i32(a,uint32(b)+20)
if G!=F{goto Q
}
H=E
R:if G==1{goto S
}
I=H
T:h=I
goto h
n:switch c{case 0:D=c
E=1
goto i
case 1:default:goto d
}
U= *_i32(a,uint32(b)+20)
if U!= -1{goto d
}
h=2
goto h
o:V= *_i32(a,uint32(b)+20)
if V!= -1{goto d
}
h=5
goto h
Q:H=F
goto R
S:I=D
goto T
p:J= -1
goto q
P:K=0
*_i32(a,uint32(l0)+24)=K
*_i64(a,uint32(l0)+16)=4294967296
*_i32(a,uint32(b)+24)=1
*_i64(a,uint32(b)+16)= -4294967295
return K
O:ad= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+24)=0
*_i64(a,uint32(l0)+16)=4294967296
*_i32(a,uint32(l0)+12)=ad
goto c
N:ac= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+24)=0
*_i64(a,uint32(l0)+16)= -4294967296
*_i32(a,uint32(l0)+12)=ac
goto c
M:ab= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+24)=1
*_i64(a,uint32(l0)+16)= -4294967295
*_i32(a,uint32(l0)+12)=ab
goto c
L:aa= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+24)=1
*_i64(a,uint32(l0)+16)= -4294967296
*_i32(a,uint32(l0)+12)=aa
goto c
K:am= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l0)+48)=am
an= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l0)+40)=an
ao= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l0)+32)=ao
ap= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+24)=ap
aq= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+16)=aq
ar= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+8)=ar
as= *_i64(a,uint32(b))
*_i64(a,uint32(l0))=as
goto c
B:base.Wasm_trap_unreachable()
for{}
b:Fn38023(m,d)
a=m.M
goto a
H:t= *_i32(a,uint32(b)+12)
if t!=0{goto U
}
V:u= *_i32(a,uint32(b)+32)
if u==0{goto a
}
Fn36136(m,u)
a=m.M
d=u
goto b
F:s= *_i32(a,uint32(b)+12)
if s==0{goto a
}
Fn36136(m,s)
a=m.M
d=s
goto b
E:P= *_i32(a,uint32(b)+40)
if P==0{goto a
}
d=P
goto b
G:p= *_i32(a,uint32(b)+12)
if p!=0{goto W
}
X:ak= *_i32(a,uint32(b)+16)
if ak!=3{goto a
}
q= *_i32(a,uint32(b)+20)
if q!=0{goto Y
}
Z:r= *_i32(a,uint32(b)+24)
if r==0{goto a
}
Fn36136(m,r)
a=m.M
d=r
goto b
D:j= *_i32(a,uint32(b)+48)
if j==0{goto a
}
O= *_i32(a,uint32(j))
if O==0{d=j
goto b
}
Fn38023(m,O)
a=m.M
d=j
goto b
I:n= *_i32(a,uint32(b)+12)
if n!=0{goto aa
}
ab:L= *_i32(a,uint32(b)+16)
if L==0{goto a
}
i=L
ac:N= *_i32(a,uint32(i)+16)
o= *_i32(a,uint32(i)+12)
if o!=0{goto ad
}
ae:Fn38023(m,i)
a=m.M
if N!=0{i=N
goto ac
}
goto a
C:aj= *_i32(a,uint32(b)+48)
if aj==0{goto a
}
l= *_i32(a,uint32(b)+12)
if l==0{goto a
}
if l!=b+24{d=l
goto b
}
goto a
aa:Fn36136(m,n)
a=m.M
Fn38023(m,n)
a=m.M
goto ab
ad:Fn36136(m,o)
a=m.M
Fn38023(m,o)
a=m.M
goto ae
W:Fn36136(m,p)
a=m.M
Fn38023(m,p)
a=m.M
goto X
Y:Fn36136(m,q)
a=m.M
Fn38023(m,q)
a=m.M
goto Z
U:Fn36136(m,t)
a=m.M
Fn38023(m,t)
a=m.M
goto V
}
func Fn36237(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Q,u,R,E,b,S,T,U,V,o,k,W,v,X,w,c int32
var Y,Z,aa,ab,ac,F,p,g,ad,q,x,ae,af,G,j,ag int32
var y,ah,ai,z,aj,A,d,ak,al,am,an,H,ao,r,ap,B int32
var s,C,aq,ar,I,l,as,J,t,K,at,n,L,au,N,av int32
var D,aw,e int32
var h,f,O,P,i int64
Q= *_i32(a,uint32(l0)+40)
u= *_i32(a,uint32(Q)+40)
R= *_i32(a,uint32(u)+28)
E= *_i32(a,uint32(l0)+8)
b=R+E<<6+ -64
S= *_i32(a,uint32(b))
T= *_i32(a,uint32(u)+24)
if S!=T{goto f
}
o=E
g:k= -30
if o<=0{e=k
goto a
}
W= *_i32(a,uint32(l0)+40)
v= *_i32(a,uint32(W)+40)
X= *_i32(a,uint32(v)+28)
w=X+o<<6
c=w+ -64
Y= *_i32(a,uint32(c))
Z= *_i32(a,uint32(v)+24)
if Y!=Z{goto h
}
O= *_i64(a,uint32(w-56))
ac= *_i32(a,uint32(w-60))
if ac!=0{goto i
}
F=0
j:p=o
g=F
P=O& -4294967296
k:ad= *_i32(a,uint32(l0)+12)
q=0
if p<=q{j=q
goto c
}
x= *_i32(a,uint32(ad)+388)
if x==0{j=q
goto c
}
ae= *_i32(a,uint32(x)+12)
if ae<p{j=q
goto c
}
af= *_i32(a,uint32(x)+20)
G=92
j=af+p*G-G
c:if j==0{e=k
goto a
}
ag= *_i32(a,uint32(j)+4)
if ag!=1{e=k
goto a
}
y= *_i32(a,uint32(j)+60)
ah= *_i32(a,uint32(j)+44)
if ah!=16{r=y
goto e
}
if y<=0{e=k
goto a
}
ai= *_i32(a,uint32(l0)+40)
z= *_i32(a,uint32(ai)+40)
aj= *_i32(a,uint32(z)+28)
A=aj+y<<6
d=A+ -64
ak= *_i32(a,uint32(d))
al= *_i32(a,uint32(z)+24)
if ak==al{goto l
}
i=0
*_i64(a,uint32(d)+56)=i
*_i64(a,uint32(d)+48)=i
*_i64(a,uint32(d)+40)=i
*_i64(a,uint32(d)+32)=i
*_i64(a,uint32(d)+24)=i
*_i64(a,uint32(d)+16)=i
*_i64(a,uint32(d)+8)=i
*_i64(a,uint32(d))=i
ao= *_i32(a,uint32(z)+24)
*_i32(a,uint32(d))=ao
r=0
e:ap= *_i32(a,uint32(l0)+12)
B= *_i32(a,uint32(l0)+8)
s=0
if B<=s{l=s
goto d
}
C= *_i32(a,uint32(ap)+388)
if C==0{l=s
goto d
}
aq= *_i32(a,uint32(C)+12)
if aq<B{l=s
goto d
}
ar= *_i32(a,uint32(C)+20)
I=92
l=ar+B*I-I
d:if l==0{e=k
goto a
}
as= *_i32(a,uint32(l)+4)
if as!=1{e=k
goto a
}
J= -232
t= *_i32(a,uint32(l)+68)
K=t-60
if 28<uint32(K){e=J
goto a
}
if int32(1)<<(uint(K)%32)&268435461==0{e=J
goto a
}
at= *_i32(a,uint32(l0))
if at==2{goto m
}
if t==60{n=g
goto b
}
if r<=g{goto n
}
n=g+1
b:L= *_i32(a,uint32(l0)+8)
if L<=0{e= -30
goto a
}
au= *_i32(a,uint32(l0)+40)
N= *_i32(a,uint32(au)+40)
av= *_i32(a,uint32(N)+28)
D=av+L<<6
*_i64(a,uint32(D-56))=P|base.I64_extend_i32_u(n)
*_i32(a,uint32(D-60))=1
aw= *_i32(a,uint32(N)+24)
*_i32(a,uint32(D+-64))=aw
e=0
a:return e
f:h=0
*_i64(a,uint32(b)+56)=h
*_i64(a,uint32(b)+48)=h
*_i64(a,uint32(b)+40)=h
*_i64(a,uint32(b)+32)=h
*_i64(a,uint32(b)+24)=h
*_i64(a,uint32(b)+16)=h
*_i64(a,uint32(b)+8)=h
*_i64(a,uint32(b))=h
U= *_i32(a,uint32(u)+24)
*_i32(a,uint32(b))=U
V= *_i32(a,uint32(l0)+8)
o=V
goto g
h:f=0
*_i64(a,uint32(c)+56)=f
*_i64(a,uint32(c)+48)=f
*_i64(a,uint32(c)+40)=f
*_i64(a,uint32(c)+32)=f
*_i64(a,uint32(c)+24)=f
*_i64(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=f
*_i64(a,uint32(c))=f
aa= *_i32(a,uint32(v)+24)
*_i32(a,uint32(c))=aa
ab= *_i32(a,uint32(l0)+8)
p=ab
g=0
P=f
goto k
i:F=base.I32_wrap_i64(O)
goto j
l:am= *_i32(a,uint32(A-56))
an= *_i32(a,uint32(A-60))
if an!=0{goto o
}
H=0
p:r=H
goto e
o:H=am
goto p
m:if t==88{n=g-1
goto b
}
if t!=60{n=g
goto b
}
if!(r<=g){n=g+1
goto b
}
return 1
n:return 1
}
func Fn36893(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,aK,t,aL,u,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,v int32
var f,w,x,y,z,A,g,h,i,B,C,D,E,F,G,H int32
var I,b,J,K,c,L,N,d,O,P,e,Q,R,S,T,U int32
var V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
var al,am,j,k,an,ao,ap,aq,ar,as,at,au,l,n,av,aw int32
var ax,ay,az,aA,aB,o,p,aC,aD,aE,aF,aG,aH,q,r,aI int32
var aJ int32
s=12
aK= *_i32(a,uint32(l1+s))
t=8
aL= *_i32(a,uint32(l1+t))
u=4
aM= *_i32(a,uint32(l1+u))
aN= *_i32(a,uint32(l2+28))
aO= *_i32(a,uint32(l2+24))
aP= *_i32(a,uint32(l2+20))
aQ= *_i32(a,uint32(l2+16))
aR= *_i32(a,uint32(l2+s))
aS= *_i32(a,uint32(l2+t))
aT= *_i32(a,uint32(l2+u))
aU= *_i32(a,uint32(l1))
aV= *_i32(a,uint32(l2))
v=aU
f=aV
w=857760878
x=1634760805
y=2036477234
z=aK
A=aM
g=aR
h=aS
i=aT
B=aN
C=aO
D=aQ
E=1797285236
F=aL
G=aP
H=10
for{I=f+x
b=16
J=base.I32_rotl(v^I,b)
K=J+D
c=12
L=base.I32_rotl(K^f,c)
N=L+I
d=8
O=base.I32_rotl(N^J,d)
P=O+K
e=7
Q=base.I32_rotl(P^L,e)
R=g+E
S=base.I32_rotl(z^R,b)
T=S+B
U=base.I32_rotl(T^g,c)
V=U+R
W=Q+V
X=y+h
Y=base.I32_rotl(F^X,b)
Z=Y+C
aa=base.I32_rotl(Z^h,c)
ab=aa+X
ac=base.I32_rotl(ab^Y,d)
ad=base.I32_rotl(W^ac,b)
ae=w+i
af=base.I32_rotl(A^ae,b)
ag=af+G
ah=base.I32_rotl(ag^i,c)
ai=ah+ae
aj=base.I32_rotl(ai^af,d)
ak=aj+ag
al=ad+ak
am=base.I32_rotl(al^Q,c)
j=am+W
k=base.I32_rotl(j^ad,d)
an=k+al
ao=base.I32_rotl(S^V,d)
ap=ao+T
aq=base.I32_rotl(ap^U,e)
ar=aq+ab
as=base.I32_rotl(ar^aj,b)
at=as+P
au=base.I32_rotl(at^aq,c)
l=au+ar
n=base.I32_rotl(l^as,d)
av=n+at
aw=Z+ac
ax=base.I32_rotl(aw^aa,e)
ay=ax+ai
az=base.I32_rotl(ay^O,b)
aA=az+ap
aB=base.I32_rotl(aA^ax,c)
o=aB+ay
p=base.I32_rotl(o^az,d)
aC=p+aA
aD=base.I32_rotl(ah^ak,e)
aE=aD+N
aF=base.I32_rotl(aE^ao,b)
aG=aF+aw
aH=base.I32_rotl(aG^aD,c)
q=aH+aE
r=base.I32_rotl(q^aF,d)
aI=r+aG
aJ=H-1
if aJ!=0{v=p
f=base.I32_rotl(an^am,e)
w=o
x=q
y=l
z=r
A=n
g=base.I32_rotl(av^au,e)
h=base.I32_rotl(aC^aB,e)
i=base.I32_rotl(aI^aH,e)
B=aC
C=aI
D=av
E=j
F=k
G=an
H=aJ
continue
}
break
break
}
*_i32(a,uint32(l0))=q
*_i32(a,uint32(l0+28))=r
*_i32(a,uint32(l0+24))=k
*_i32(a,uint32(l0+20))=n
*_i32(a,uint32(l0+16))=p
*_i32(a,uint32(l0+12))=j
*_i32(a,uint32(l0+8))=l
*_i32(a,uint32(l0+4))=o
return
}
func Fn36957(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,a0,b,aa,ab,ac,ad,ae,af,ag,z,k,A,n,ah,B int32
var ai,aj,q,r,ak,al,a1,am,an,C,l,D,o,ao,E,ap int32
var aq,s,t,ar,as,a2,g,a3,a4,a5,F,G,at,H,au,av int32
var aw,u,I,J,a6,a7,K,h,L,N,ax,O,ay,az,aA,aB int32
var v,aC,d,aD,a8,a9,ba,bb,P,i,Q,R,aE,S,aF,aG int32
var aH,aI,w,aJ,e,bc,bd,be,bf,T,j,U,V,aK,W,aL int32
var aM,aN,aO,x,aP,f,aQ,bg,bh,aR,bi,bj,bk,bl,aS,bm int32
var bn,aT,bo,bp,bq,br,bs,bt,bu,bv,bw,aU,bx,aV,by,bz int32
var bA,bB,X,aW,Y,bC,aX,aY,Z,c,bD,aZ,p int32
y=0
a0=m.G0
b=a0-16
m.G0=b
aa=l0+20
ab= *_i32(a,uint32(aa))
*_i32(a,uint32(aa))=y
ac=l0+4
ad= *_i32(a,uint32(ac))
*_i32(a,uint32(ac))=y
ae= -26
switch l2-1{case 0:goto n
case 1:goto o
default:p=ae
}
f:m.G0=b+16
return p
a:p= -32
goto f
i:a3=int32(*_u8(a,uint32(g)))
if a3!=36{goto a
}
a4=int32(*_u8(a,uint32(g)+1))
if a4!=118{goto a
}
a5=int32(*_u8(a,uint32(g)+2))
if a5!=61{goto a
}
F=int32(*_u8(a,uint32(g+3)))
if uint32((F-58)&255)<246{goto a
}
G=0
at=F
H=y
p:if 429496729<uint32(G){goto a
}
au=at&255-48
av=G*10
if uint32(av^-1)<uint32(au){goto a
}
aw=av+au
u=H+1
I=int32(*_u8(a,uint32(g+H+4)))
if 245<uint32((I-58)&255){G=aw
at=I
H=u
goto p
}
if u==0{goto a
}
if base.B2i32(F==48)&base.B2i32(u!=1)!=0{goto a
}
if aw!=19{p=ae
goto f
}
if I&255!=36{goto a
}
J=g+u
a6=int32(*_u8(a,uint32(J+4)))
if a6!=109{goto a
}
a7=int32(*_u8(a,uint32(J+5)))
if a7!=61{goto a
}
K=J+6
h=0
L=int32(*_u8(a,uint32(K)))
if uint32((L-58)&255)<246{d=h
goto c
}
N=h
ax=L
O=h
q:if 429496729<uint32(O){d=h
goto c
}
ay=ax&255-48
az=O*10
if uint32(az^-1)<uint32(ay){d=h
goto c
}
aA=ay+az
aB=1
v=N+aB
aC=int32(*_u8(a,uint32(K+N+aB)))
if 245<uint32((aC-58)&255){N=v
ax=aC
O=aA
goto q
}
if v==0{d=h
goto c
}
if base.B2i32(L==48)&base.B2i32(v!=1)!=0{d=h
goto c
}
*_i32(a,uint32(b+12))=aA
d=K+v
c:if d==0{goto a
}
aD=44
a8= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0+aD))=a8
a9=int32(*_u8(a,uint32(d)))
if a9!=aD{goto a
}
ba=int32(*_u8(a,uint32(d)+1))
if ba!=116{goto a
}
bb=int32(*_u8(a,uint32(d)+2))
if bb!=61{goto a
}
P=d+3
i=0
Q=int32(*_u8(a,uint32(P)))
if uint32((Q-58)&255)<246{e=i
goto d
}
R=i
aE=Q
S=i
r:if 429496729<uint32(S){e=i
goto d
}
aF=aE&255-48
aG=S*10
if uint32(aG^-1)<uint32(aF){e=i
goto d
}
aH=aF+aG
aI=1
w=R+aI
aJ=int32(*_u8(a,uint32(P+R+aI)))
if 245<uint32((aJ-58)&255){R=w
aE=aJ
S=aH
goto r
}
if w==0{e=i
goto d
}
if base.B2i32(Q==48)&base.B2i32(w!=1)!=0{e=i
goto d
}
*_i32(a,uint32(b+12))=aH
e=P+w
d:if e==0{goto a
}
bc= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0+40))=bc
bd=int32(*_u8(a,uint32(e)))
if bd!=44{goto a
}
be=int32(*_u8(a,uint32(e)+1))
if be!=112{goto a
}
bf=int32(*_u8(a,uint32(e)+2))
if bf!=61{goto a
}
T=e+3
j=0
U=int32(*_u8(a,uint32(T)))
if uint32((U-58)&255)<246{f=j
goto e
}
V=j
aK=U
W=j
s:if 429496729<uint32(W){f=j
goto e
}
aL=aK&255-48
aM=W*10
if uint32(aM^-1)<uint32(aL){f=j
goto e
}
aN=aL+aM
aO=1
x=V+aO
aP=int32(*_u8(a,uint32(T+V+aO)))
if 245<uint32((aP-58)&255){V=x
aK=aP
W=aN
goto s
}
if x==0{f=j
goto e
}
if base.B2i32(U==48)&base.B2i32(x!=1)!=0{f=j
goto e
}
*_i32(a,uint32(b+12))=aN
f=T+x
e:if f==0{goto a
}
aQ= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0+48))=aQ
*_i32(a,uint32(l0+52))=aQ
bg=int32(*_u8(a,uint32(f)))
if bg!=36{goto a
}
*_i32(a,uint32(b)+12)=ab
bh= *_i32(a,uint32(l0+16))
aR=f+1
bi=Fn37997(m,aR)
a=m.M
bj=Fn37032(m,bh,ab,aR,bi,0,b+12,b+8,3)
a=m.M
bk=m.ExcPending
if bk!=0{goto j
}
if bj!=0{goto a
}
bl= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0+20))=bl
aS= *_i32(a,uint32(b)+8)
bm=int32(*_u8(a,uint32(aS)))
if bm!=36{goto a
}
*_i32(a,uint32(b)+12)=ad
bn= *_i32(a,uint32(l0))
aT=aS+1
bo=Fn37997(m,aT)
a=m.M
bp=Fn37032(m,bn,ad,aT,bo,0,b+12,b+8,3)
a=m.M
bq=m.ExcPending
if bq!=0{goto j
}
if bp!=0{goto a
}
br= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0+4))=br
bs= *_i32(a,uint32(b)+8)
if l0==0{goto t
}
bt= *_i32(a,uint32(l0))
if bt==0{goto u
}
bu= *_i32(a,uint32(l0+4))
if uint32(bu)<16{goto v
}
bv= *_i32(a,uint32(l0+8))
if bv!=0{goto k
}
bw= *_i32(a,uint32(l0+12))
if bw==0{goto k
}
c= -18
b:if c!=0{p=c
goto f
}
bD=int32(*_u8(a,uint32(bs)))
if bD!=0{goto w
}
aZ=0
x:p=aZ
goto f
n:am=8821379
an=int32(*_u8(a,uint32(l1)))
if an==0{goto y
}
C=l1+1
l=am
D=7
o=an
z:ao=int32(*_u8(a,uint32(l)))
if o!=ao{s=l
t=o
goto g
}
if ao==0{s=l
t=o
goto g
}
if D==0{s=l
t=o
goto g
}
E=1
ap=l+E
aq=int32(*_u8(a,uint32(C)))
if aq!=0{C=C+E
l=ap
D=D-E
o=aq
goto z
}
s=ap
t=0
g:ar=s
as=t
A:a2=int32(*_u8(a,uint32(ar)))
if as-a2!=0{goto a
}
g=l1+8
goto i
o:af=9021123
ag=int32(*_u8(a,uint32(l1)))
if ag==0{goto B
}
z=l1+1
k=af
A=8
n=ag
C:ah=int32(*_u8(a,uint32(k)))
if n!=ah{q=k
r=n
goto h
}
if ah==0{q=k
r=n
goto h
}
if A==0{q=k
r=n
goto h
}
B=1
ai=k+B
aj=int32(*_u8(a,uint32(z)))
if aj!=0{z=z+B
k=ai
A=A-B
n=aj
goto C
}
q=ai
r=0
h:ak=q
al=r
D:a1=int32(*_u8(a,uint32(ak)))
if al-a1!=0{goto a
}
g=l1+9
goto i
B:ak=af
al=0
goto D
y:ar=am
as=0
goto A
j:return 0
t:c= -25
goto b
u:c= -1
goto b
v:c= -2
goto b
k:aU= *_i32(a,uint32(l0+20))
bx= *_i32(a,uint32(l0+16))
if bx==0{goto E
}
if uint32(aU)<8{goto F
}
by= *_i32(a,uint32(l0+24))
if by!=0{goto l
}
bz= *_i32(a,uint32(l0+28))
if bz==0{goto l
}
c= -20
goto b
E:if aU!=0{goto G
}
aV= -6
H:c=aV
goto b
G:aV= -19
goto H
F:c= -6
goto b
l:bA= *_i32(a,uint32(l0+32))
if bA!=0{goto I
}
bB= *_i32(a,uint32(l0+36))
if bB!=0{c= -21
goto b
}
I:X= *_i32(a,uint32(l0+48))
if X==0{goto J
}
if 16777215<uint32(X){goto K
}
aW= -14
Y= *_i32(a,uint32(l0+44))
if uint32(Y)<8{Z=aW
goto m
}
if 2097152<uint32(Y){goto L
}
if uint32(Y)<uint32(X<<3){Z=aW
goto m
}
bC= *_i32(a,uint32(l0+40))
if bC==0{goto M
}
aX= *_i32(a,uint32(l0+52))
if aX==0{goto N
}
if 16777215<uint32(aX){goto O
}
aY=0
P:Z=aY
m:c=Z
goto b
J:c= -16
goto b
K:c= -17
goto b
L:c= -15
goto b
M:c= -12
goto b
N:c= -28
goto b
O:aY= -29
goto P
w:aZ= -32
goto x
}
func Fn37138(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,Z,i,aa,E,F,ab,ac,c,G,b,g,d,f,H,t int32
var ad,ae,af,I,u,ag,h,v,x,y,z,J,K,ah,ai,aj int32
var o,ak,al,A,am,B,L,N,an,j,k,ao,O,ap,P,aq int32
var ar,as,at,C,Q,R,au,av,aw,ax,S,T,U,V,W,ay int32
var X,az,aA,aB,Y,p,l,q,r,s,aC,aD,aE,w,aF,aG int32
var D,aH,aI,n int32
e=0
if l0==e{n=e
goto b
}
if l1==0{n=e
goto b
}
if l2==0{n=e
goto b
}
Z= *_i32(a,uint32(l1)+4)
if Z!=1{n=e
goto b
}
i=Fn37095(m,l1,l2,l3)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if i==0{n=e
goto b
}
E=0
if i==E{D=E
goto f
}
F=int32(*_u8(a,uint32(i)))
if F!=0{goto i
}
ab=Fn15577(m,9844351,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
D=ab
f:aH= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[aH].(func(*base.Module,int32))(m,i)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
n=D
b:return n
a:return 0
i:c=i
G=F
b=i
g=e
d=e
f=e
j:H=G&255
switch H-123{case 0:goto k
case 1:goto l
case 2:goto m
default:}
if H==0{goto n
}
l:p=c
l=b+1
q=g
r=d
s=f
c:aC=int32(*_u8(a,uint32(l)))
c=p
G=aC
b=l
g=q
d=r
f=s
goto j
d:if d!=0{goto o
}
g:D=w
goto f
n:if c==b{w=g
goto d
}
aD=Fn15590(m,g,c,b-c)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
w=aD
goto d
m:W=b+1
ay=int32(*_u8(a,uint32(b)+1))
if ay!=125{goto p
}
aA=Fn15590(m,g,c,W-c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Y=b+2
p=Y
l=Y
q=aA
r=d
s=f
goto c
k:t=b+1
ad=int32(*_u8(a,uint32(b)+1))
if ad==123{goto q
}
u=Fn15590(m,g,c,b-c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
h=t
h:v=int32(*_u8(a,uint32(h)))
switch v-34{case 0,5:goto r
case 1,2,3,4:goto s
default:}
if v==0{goto t
}
if v==125{goto u
}
s:h=h+1
goto h
q:ae=Fn15590(m,g,c,t-c)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
I=b+2
p=I
l=I
q=ae
r=d
s=f
goto c
u:o=Fn15577(m,t,h-t)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if o==0{w=u
goto d
}
al=int32(*_u8(a,uint32(o)))
if al==123{goto v
}
if l1==0{j=d
k=f
goto e
}
if d!=0{j=d
k=f
goto e
}
A=Fn15432(m,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if A==0{goto w
}
B=A
L= -1
x:N=L+1
an= *_i32(a,uint32(B))
if an!=0{B=B+4
L=N
goto x
}
j=A
k=N
e:ao= *_i32(a,uint32(l0)+88)
O=Fn16239(m,ao,o)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
P=Fn37136(m,l0,O,k,j)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn16141(m,O)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[as].(func(*base.Module,int32))(m,o)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if P==0{S=u
T=j
U=k
goto y
}
C=P
Q=j
R=k
z:au=Fn15592(m,u,C)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[aw].(func(*base.Module,int32))(m,C)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
S=au
T=Q
U=R
y:V=h+1
p=V
l=V
q=S
r=T
s=U
goto c
t:K=0
Fn37099(m,l0,K,l1,9825868,K)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn15590(m,u,b,h-b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
w=ai
goto d
r:x=h+1
A:y=x+1
z=int32(*_u8(a,uint32(x)))
if z==0{goto B
}
if v!=z{x=y
goto A
}
B:if z!=0{goto C
}
J=y-1
D:h=J
goto h
C:J=y
goto D
v:C=o
Q=d
R=f
goto z
w:j=0
k=f
goto e
p:X=0
Fn37099(m,l0,X,l1,9825819,X)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
p=c
l=W
q=g
r=d
s=f
goto c
o:aF= *(*int32)(unsafe.Add(a,_consts[151]))
m.T0[aF].(func(*base.Module,int32))(m,d)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto g
goto g
}
func Fn37335(m*base.Module)int32{a:=m.M
var L,b,N,c,O,P,Q,R,j,k,u,o,S,p,v,q int32
var r,T,w,U,x,g,s,y,V,W,X,l,Y,z,Z,h int32
var aa,i,A,ab,ac,ad,ae,af,ag,ah,ai,t,aj,ak,al,B int32
var am,C,d,an,ao,ap,e,f,D,E,aq,ar,as,at,F,G int32
var au,av,aw,ax,H,I,ay,az,aA,aB,aC,aD int32
var n,aE,J,aF,aG,K,aH,aI int64
_=aa
L=m.G0
b=L-112
m.G0=b
N= *(*int32)(unsafe.Add(a,_consts[90]))
c=m.T0[N].(func(*base.Module,int32)int32)(m,32)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
if c==0{goto f
}
n=0
*_i64(a,uint32(c)+8)=n
*_i64(a,uint32(c))=n
*_i64(a,uint32(c)+24)=n
*_i64(a,uint32(c)+16)=n
*_i32(a,uint32(c)+8)=17
*_i32(a,uint32(c))=15
j=9277147
k=0
Fn37763(m)
a=m.M
u=Fn37989(m,j,61)
a=m.M
if j==u{goto g
}
o=u-j
S=int32(*_u8(a,uint32(o)+uint32(_consts[152])))
if S!=0{g=k
goto b
}
p= *(*int32)(unsafe.Add(a,_consts[66]))
if p==0{g=k
goto b
}
v= *_i32(a,uint32(p))
if v==0{g=k
goto b
}
q=v
r=p+4
h:T=Fn38000(m,j,q,o)
a=m.M
if T==0{goto i
}
j:x= *_i32(a,uint32(r))
if x!=0{q=x
r=r+4
goto h
}
g=k
b:s=g
k:if s==0{goto d
}
y=0
*(*int32)(unsafe.Add(a,_consts[101]))=y
V=Fn37981(m,s,y,10)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
*_i64(a,uint32(b)+8)=base.I64_extend_i32_s(V)
X= *(*int32)(unsafe.Add(a,_consts[101]))
if X!=0{goto d
}
l=b- -64
aE= *_i64(a,uint32(b+8))
Y=Fn37813(m,aE,l)
a=m.M
if Y<0{goto l
}
*_i32(a,uint32(l)+40)=26783640
*_i64(a,uint32(l)+32)=0
z=l
m:if z!=0{goto e
}
d:Z=m.G0
h=Z-16
m.G0=h
*_i64(a,uint32(h)+8)=0
J=1000000000
aa=Fn37745(m,0,J,h+8)
a=m.M
aF= *_i64(a,uint32(h)+8)
aG=base.I64_div_u_s(aF,J)
m.G0=h+16
*_i64(a,uint32(b)+8)=aG
i=b- -64
K= *_i64(a,uint32(b+8))
if 18310926899920143615<=uint64(K-67908586878892801){goto n
}
o: *(*int32)(unsafe.Add(a,_consts[101]))=61
e:ac= *_i32(a,uint32(b)+84)
*_i32(a,uint32(c)+4)=ac+1900
ad= *_i32(a,uint32(b)+64)
*_f64(a,uint32(c)+16)=base.F64_convert_i32_s(ad)
ae= *_i32(a,uint32(b)+68)
af= *_i32(a,uint32(b)+72)
ag= *_i32(a,uint32(b)+76)
ah= *_i32(a,uint32(c)+8)
ai= *_i32(a,uint32(b)+80)
*_i32(a,uint32(c)+8)=ae<<14&1032192|(af<<9&15872|(ag<<4&496|(ah&-1048576|(ai+1)&15)))
t=b+16
aI= *_i64(a,uint32(b+8))
aj=Fn37813(m,aI,t)
a=m.M
if aj<0{goto p
}
*_i32(a,uint32(t)+40)=26783640
*_i64(a,uint32(t)+32)=0
q:ak= *_i32(a,uint32(b)+16)
al= *_i32(a,uint32(b)+20)
B=60
am= *_i32(a,uint32(b)+24)
C=3600
d=ak+(al*B+am*C)
an= *_i32(a,uint32(b)+64)
ao= *_i32(a,uint32(b)+68)
ap= *_i32(a,uint32(b)+72)
e=an+(ao*B+ap*C)
f=int32(*_u16(a,uint32(c)+24))
D= *_i32(a,uint32(b)+84)
E= *_i32(a,uint32(b)+36)
if D<E{goto r
}
if E<D{goto s
}
F= *_i32(a,uint32(b)+80)
G= *_i32(a,uint32(b)+32)
if F<G{goto t
}
if G<F{goto u
}
H= *_i32(a,uint32(b)+76)
I= *_i32(a,uint32(b)+28)
if H<I{goto v
}
if I<H{goto w
}
aC=base.I32_div_s(e-d,int32(60))
aD=aC<<1&8190|f&57344
*_u16(a,uint32(c)+24)=uint16(aD)
a:m.G0=b+112
return c
c:return 0
f:P= *(*int32)(unsafe.Add(a,_consts[153]))
Q= *(*int32)(unsafe.Add(a,_consts[154]))
m.T0[Q].(func(*base.Module,int32,int32,int32))(m,P,9722535,0)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
goto a
g:s=0
goto k
x:g=w+1
goto b
i:w=q+o
U=int32(*_u8(a,uint32(w)))
if U==61{goto x
}
goto j
l: *(*int32)(unsafe.Add(a,_consts[101]))=61
z=0
goto m
n:A=0
Fn37816(m,i+32,i+36,A,i+40)
a=m.M
aH=int64(*_i32(a,uint32(i)+36))
ab=Fn37813(m,K+aH,i)
a=m.M
if A<=ab{goto e
}
goto o
p: *(*int32)(unsafe.Add(a,_consts[101]))=61
goto q
r:aq=base.I32_div_s(e-d-86400,int32(60))
ar=aq<<1&8190|f&57344
*_u16(a,uint32(c)+24)=uint16(ar)
goto a
s:as=base.I32_div_s(e-d+86400,int32(60))
at=as<<1&8190|f&57344
*_u16(a,uint32(c)+24)=uint16(at)
goto a
t:au=base.I32_div_s(e-d-86400,int32(60))
av=au<<1&8190|f&57344
*_u16(a,uint32(c)+24)=uint16(av)
goto a
u:aw=base.I32_div_s(e-d+86400,int32(60))
ax=aw<<1&8190|f&57344
*_u16(a,uint32(c)+24)=uint16(ax)
goto a
v:ay=base.I32_div_s(e-d-86400,int32(60))
az=ay<<1&8190|f&57344
*_u16(a,uint32(c)+24)=uint16(az)
goto a
w:aA=base.I32_div_s(e-d+86400,int32(60))
aB=aA<<1&8190|f&57344
*_u16(a,uint32(c)+24)=uint16(aB)
goto a
}
func Fn37565(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var K,L,N,f,r,c,O,b,P,s,Q,o,R,S,T,U int32
var t,V,W,p,u,X,i,v,w,g,x,Y,j,Z,y,z int32
var A,k,l,aa,B,q,ab,C,ac,D,E,ad,ae,af,F,G int32
var n,H,h,ag,ah,ai,aj,ak,al,am,an,e int32
var d,ao,I,J int64
K=m.G0
L=m.G4
if K-L<65536{goto j
}
N=m.G0
f=N-48
m.G0=f
r= *_i32(a,uint32(l0))
if r==0{goto k
}
b=r
l:ao= *_i64(a,uint32(l2))
P= *_i32(a,uint32(l2)+12)
s=m.T0[l3].(func(*base.Module,int32,int32,int64,int32,int32)int32)(m,b,l1,ao,P,f+12)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if s!=0{e=s
goto b
}
o=b+20
R=Fn37564(m,o,l1,f+12)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto m
}
T= *_i32(a,uint32(o))
if T!=0{goto d
}
U= *_i32(a,uint32(b)+24)
t=Fn37541(m,U+4,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+20)=t
if t!=0{goto d
}
e=5
b:m.G0=f+48
return e
j:base.Wasm_trap_unreachable()
for{}
k:c=Fn37541(m,160,l1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if c==0{goto n
}
*_i32(a,uint32(l0)+44)=23674
*_i32(a,uint32(l0)+40)=23675
*_i32(a,uint32(l0)+24)=23676
*_i32(a,uint32(l0)+20)=23677
*_i32(a,uint32(l0))=c
d=0
*_i64(a,uint32(c)+104)=d
*_i64(a,uint32(c)+68)=d
*_i64(a,uint32(c)+120)= -1
*_i64(a,uint32(c))=d
*_i64(a,uint32(c)+8)=d
*_i64(a,uint32(c)+16)=d
*_i32(a,uint32(c)+24)=0
*_i64(a,uint32(c)+128)=d
*_i64(a,uint32(c)+112)=d
*_i64(a,uint32(c)+136)=d
*_i64(a,uint32(c)+144)=d
*_i64(a,uint32(c)+152)=d
b=c
goto l
a:return 0
n:e=5
goto b
m:e=8
goto b
d:I=0
*_i64(a,uint32(b)+40)=I
*_i64(a,uint32(b)+48)=I
*_i32(a,uint32(b)+56)=0
W= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+36)=W
p=5
u= *_i32(a,uint32(b)+104)
if 1073741823<uint32(u){e=p
goto b
}
X= *_i32(a,uint32(b)+108)
if 1073741823<uint32(X){e=p
goto b
}
i=u<<2
v= *_i32(a,uint32(b)+68)
if v==0{goto o
}
if i==0{goto e
}
base.MemoryFill(m,v,int32(0),i)
e:F=0
*_i32(a,uint32(b)+76)=F
G= *_i32(a,uint32(f)+40)
if G==F{goto f
}
n= *_i32(a,uint32(f)+44)
if n==0{goto f
}
H= *_i32(a,uint32(b)+24)
if uint32(n)<uint32(H){goto p
}
h=H
q: *_i32(a,uint32(b)+52)=h
if h!=0{goto r
}
s:ah= *_i32(a,uint32(b)+20)
ai= *_i32(a,uint32(b)+52)
*_i32(a,uint32(ah+ai))=0
*_i32(a,uint32(b)+100)=1
aj= *_i32(a,uint32(b)+52)
ak= *_i32(a,uint32(b)+64)
m.T0[ak].(func(*base.Module,int32,int32))(m,o,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
f: *_i32(a,uint32(b)+100)=0
am=Fn37544(m,b+112,l1,l2+16)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
e=am
goto b
o:w=1
if uint32(i)<=uint32(w){goto t
}
g=i
u:if l1==0{goto g
}
x= *_i32(a,uint32(l1))
if x==0{goto g
}
Y= *_i32(a,uint32(l1)+8)
j=m.T0[x].(func(*base.Module,int32,int32,int32)int32)(m,Y,1,g)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if j==0{q=0
goto h
}
if g==0{B=j
goto i
}
base.MemoryFill(m,j,int32(0),g)
q=j
h: *_i32(a,uint32(b)+68)=q
ab= *_i32(a,uint32(b)+108)
C=Fn37541(m,ab<<2,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b)+72)=C
D= *_i32(a,uint32(b)+68)
if C!=0{goto v
}
E=0
w:if E!=0{goto e
}
Fn37542(m,D,l1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b)+68)=0
ae= *_i32(a,uint32(b)+72)
Fn37542(m,ae,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(b)+72)=0
e=p
goto b
t:g=w
goto u
i:q=B
goto h
g:y=1
J=base.I64_extend_i32_u(y)*base.I64_extend_i32_u(g)
z=base.I32_wrap_i64(J)
if uint32(y|g)<65536{k=z
goto x
}
if base.I32_wrap_i64(int64(uint64(J)>>32))!=0{goto y
}
A=z
z:k=A
x:l=Fn38022(m,k)
a=m.M
if l==0{goto c
}
aa=int32(*_u8(a,uint32(l-4)))
if aa&3==0{goto c
}
if k==0{goto c
}
base.MemoryFill(m,l,int32(0),k)
c:B=l
goto i
y:A= -1
goto z
v:E=D
goto w
p:h=n
goto q
r:ag= *_i32(a,uint32(b)+20)
base.MemoryCopy(m,ag,n+G-h,h)
goto s
}
func Fn37856(m*base.Module,l0 float64)float64{var d int64
var e int32
var h,c,i,b,j,k,l,a,g,f,n,o float64
d=base.I64_reinterpret_f64(l0)
e=base.I32_wrap_i64(int64(uint64(d)>>32))&2147483647
if 1072693248<=uint32(e){goto a
}
if uint32(e)<=1071644671{goto b
}
if d<0{goto c
}
l=float64(1)
a=base.F64_mul(base.F64_sub(l,l0),float64(0.5))
g=base.F64_sqrt(a)
f=base.F64_reinterpret_i64(base.I64_reinterpret_f64(g)& -4294967296)
n=base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,float64(3.479331075960212e-05)),float64(0.0007915349942898145))),float64(-0.04005553450067941))),float64(0.20121253213486293))),float64(-0.3255658186224009))),float64(0.16666666666666666))),base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,float64(0.07703815055590194)),float64(-0.6882839716054533))),float64(2.0209457602335057))),float64(-2.403394911734414))),l)),g),base.F64_div(base.F64_sub(a,base.F64_mul(f,f)),base.F64_add(g,f))),f)
o=base.F64_add(n,n)
d:return o
a:if base.I32_wrap_i64(d)|(e-1072693248)!=0{return base.F64_div(float64(0),base.F64_sub(l0,l0))
}
if 0<=d{goto e
}
h=float64(3.141592653589793)
f:return h
e:h=float64(0)
goto f
b:if uint32(e)<1012924417{o=float64(1.5707963267948966)
goto d
}
c=base.F64_mul(l0,l0)
return base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17),base.F64_mul(l0,base.F64_div(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(3.479331075960212e-05)),float64(0.0007915349942898145))),float64(-0.04005553450067941))),float64(0.20121253213486293))),float64(-0.3255658186224009))),float64(0.16666666666666666))),base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(0.07703815055590194)),float64(-0.6882839716054533))),float64(2.0209457602335057))),float64(-2.403394911734414))),float64(1))))),l0),float64(1.5707963267948966))
c:i=float64(1)
b=base.F64_mul(base.F64_add(l0,i),float64(0.5))
j=base.F64_sqrt(b)
k=base.F64_sub(float64(1.5707963267948966),base.F64_add(j,base.F64_add(base.F64_mul(j,base.F64_div(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,float64(3.479331075960212e-05)),float64(0.0007915349942898145))),float64(-0.04005553450067941))),float64(0.20121253213486293))),float64(-0.3255658186224009))),float64(0.16666666666666666))),base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,float64(0.07703815055590194)),float64(-0.6882839716054533))),float64(2.0209457602335057))),float64(-2.403394911734414))),i))),float64(-6.123233995736766e-17))))
return base.F64_add(k,k)
}
func Fn37876(m*base.Module,l0 float64)float64{var h int64
var e,n,i,b int32
var o,f,g,p,a,j,q,c,r,s,t,d,u,v,k,w float64
var x,y,l float64
h=base.I64_reinterpret_f64(l0)
e=base.I32_wrap_i64(int64(uint64(h)>>32))&2147483647
if 1078159482<=uint32(e){goto d
}
if uint32(e)<1071001155{goto e
}
if 1072734897<uint32(e){goto a
}
if 0<=h{goto f
}
i= -1
f=float64(-1.9082149292705877e-10)
g=base.F64_add(l0,float64(0.6931471803691238))
b:p=base.F64_sub(g,f)
a=p
b=i
j=base.F64_sub(base.F64_sub(g,p),f)
g:q=base.F64_mul(a,float64(0.5))
c=base.F64_mul(a,q)
r=base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(-2.0109921818362437e-07)),float64(4.008217827329362e-06))),float64(-7.93650757867488e-05))),float64(0.0015873015872548146))),float64(-0.03333333333333313))),float64(1))
s=base.F64_sub(float64(3),base.F64_mul(r,q))
t=base.F64_mul(c,base.F64_div(base.F64_sub(r,s),base.F64_sub(float64(6),base.F64_mul(a,s))))
if b==0{goto h
}
d=base.F64_sub(base.F64_sub(base.F64_mul(a,base.F64_sub(t,j)),j),c)
switch b+1{case 0:goto i
default:case 2:goto j
}
v=base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023)<<52)
if 57<=uint32(b){goto k
}
x=base.F64_reinterpret_i64(base.I64_extend_i32_u(b^1023)<<52)
if uint32(b)<=19{goto l
}
y=base.F64_add(base.F64_sub(a,base.F64_add(d,x)),float64(1))
m:l=base.F64_mul(y,v)
c:return l
e:if uint32(e)<1016070144{l=l0
goto c
}
a=l0
b=0
j=float64(0)
goto g
a:n=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0,float64(1.4426950408889634)),base.F64_copysign(float64(0.5),l0)))
o=base.F64_convert_i32_s(n)
i=n
f=base.F64_mul(o,float64(1.9082149292705877e-10))
g=base.F64_add(l0,base.F64_mul(o,float64(-0.6931471803691238)))
goto b
d:if base.F64_ne(l0,l0)!=0{l=l0
goto c
}
if h<0{goto n
}
if base.F64_gt(l0,float64(709.782712893384))==0{goto a
}
return base.F64_mul(l0,float64(8.98846567431158e+307))
n:return float64(-1)
f:i=1
f=float64(1.9082149292705877e-10)
g=base.F64_add(l0,float64(-0.6931471803691238))
goto b
h:return base.F64_sub(a,base.F64_sub(base.F64_mul(a,t),c))
j:if base.F64_lt(a,float64(-0.25))!=0{goto o
}
u=base.F64_sub(a,d)
return base.F64_add(base.F64_add(u,u),float64(1))
i:return base.F64_add(base.F64_mul(base.F64_sub(a,d),float64(0.5)),float64(-0.5))
o:return base.F64_mul(base.F64_sub(d,base.F64_add(a,float64(0.5))),float64(-2))
k:k=base.F64_add(base.F64_sub(a,d),float64(1))
if b==1024{goto p
}
w=base.F64_mul(k,v)
q:return base.F64_add(w,float64(-1))
p:w=base.F64_mul(base.F64_add(k,k),float64(8.98846567431158e+307))
goto q
l:y=base.F64_add(base.F64_sub(float64(1),x),base.F64_sub(a,d))
goto m
}
func Fn37988(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,p,C,d,q,e,r,s,f,t,c,i,u,j,v,w int32
var x,k,l,y,n,z,h,A,b,g,D,B int32
o=l1&255
if o!=0{goto e
}
C=Fn37997(m,l0)
a=m.M
g=C+l0
c:D=int32(*_u8(a,uint32(g)))
if D==l1&255{goto f
}
B=0
g:return B
a:g=b
goto c
b:i= *_i32(a,uint32(c))
u= -2139062144
if(16843008-i|i)&u!=u{n=c
goto d
}
j=c
v=i
h:w=v^o*16843009
x= -2139062144
if(16843008-w|w)&x!=x{n=j
goto d
}
k=j+4
l= *_i32(a,uint32(k))
y= -2139062144
if(16843008-l|l)&y==y{j=k
v=l
goto h
}
n=k
d:z=n-1
i:h=z+1
A=int32(*_u8(a,uint32(h)))
if A==0{b=h
goto a
}
if A!=l1&255{z=h
goto i
}
b=h
goto a
j:d=l0+1
if d&3==0{goto k
}
q=int32(*_u8(a,uint32(d)))
if q==0{b=d
goto a
}
if q==l1&255{b=d
goto a
}
e=l0+2
if e&3==0{goto l
}
r=int32(*_u8(a,uint32(e)))
if r==0{b=e
goto a
}
if r==l1&255{b=e
goto a
}
s=3
f=l0+s
if f&s==0{goto m
}
t=int32(*_u8(a,uint32(f)))
if t==0{b=f
goto a
}
if t==l1&255{b=f
goto a
}
c=l0+4
goto b
e:if l0&3==0{c=l0
goto b
}
p=int32(*_u8(a,uint32(l0)))
if p==0{goto n
}
if p!=l1&255{goto j
}
g=l0
goto c
n:g=l0
goto c
k:c=d
goto b
l:c=e
goto b
m:c=f
goto b
f:B=g
goto g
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
