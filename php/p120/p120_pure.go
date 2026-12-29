//go:build !arm64 && !amd64

package p120
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p119"
"unsafe"
)
func Fn2266(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var cq,t,b,aO,c,p,aP,d,U,aQ,f,cr,cs,aR,V,W int32
var aS,ct,X,cu,cv,cw,cx,aT,aU,cy,cz,cA,aV,Y,I,Z int32
var r,u,A,aW,g,aX,cB,aa,l,aY,aZ,a0,v,B,a1,C int32
var a2,cC,cD,a3,J,a4,a5,ab,a6,a7,a8,a9,ba,bb,bc,bd int32
var be,bf,bg,ac,K,L,bh,ad,ae,bi,bj,h,bk,cE,q,af int32
var s,w,D,bl,i,bm,cF,ag,n,bn,bo,bp,x,E,bq,F int32
var br,cG,cH,bs,N,bt,bu,ah,bv,bw,bx,by,bz,bA,bB,bC int32
var bD,bE,bF,ai,O,P,bG,aj,ak,bH,bI,j,bJ,al,bK,cI int32
var cJ,cK,cL,cM,cN,am,bL,an,G,ao,ap,cO,cP,cQ,aq,cR int32
var cS,bM,bN,cT,bO,ar,cU,bP,k,cV,bQ,cW,cX,as,bR,at int32
var H,bS,bT,bU,bV,cY,Q,y,cZ,bW,bX,bY,bZ,o,b0,c0 int32
var b1,au,b2,av,c1,b3,aw,b4,ax,c2,b5,b6,ay,az,c3,b7 int32
var aA,b8,aB,z,c4,b9,ca,R,S,T,c5,c6,cb,c7,c8,cc int32
var c9,da,cd,db,dc,aC,aD,ce,aE,aF,dd,de,aG,cf,cg,ch int32
var aH,ci,df,cj,ck,cl,cm,aI,cn,aJ,dg,co,aK,cp,aL,aM int32
var dh,di,e,dj,dk,aN int32
cq=m.G0
t=cq-16
m.G0=t
b= *_i32(a,uint32(l1)+152)
if b==0{goto x
}
aO= *_i32(a,uint32(l1)+156)
*_i32(a,uint32(l6))=8451051
*_i32(a,uint32(l4))=8707918
if l3!=0{goto y
}
c=t+8
z: *_i32(a,uint32(c))=0
*_i32(a,uint32(l5))=8405495
if l2!=0{goto A
}
p=t+12
B:aP= *_i32(a,uint32(l0)+228)
if uint32(aO)<uint32(aP){goto C
}
d=aP
D:U=d+1
aQ=U<<2
f=Fn11470(m,1,aQ)
a=m.M
cr=m.ExcPending
if cr!=0{goto g
}
*_i32(a,uint32(p))=f
if f==0{goto E
}
aR=0
*_i32(a,uint32(c))=aR
if d==aR{goto f
}
V=0
W=f
F:aS=int32(*_u8(a,uint32(V+b)))
ct=int32(*_u8(a,uint32(aS)+uint32(_consts[0])))
if ct!=1{goto G
}
*_i32(a,uint32(W))=aS
X=V+1
*_i32(a,uint32(c))=X
if X!=d{V=X
W=W+4
goto F
}
if uint32(d)<5{goto f
}
cu=int32(*_u8(a,uint32(b)))
if cu!=43{goto f
}
cv=int32(*_u8(a,uint32(b)+1))
if cv!=47{goto f
}
cw=int32(*_u8(a,uint32(b)+2))
if cw!=118{goto f
}
cx=int32(*_u8(a,uint32(b)+3))
aT=cx-43
if 14<uint32(aT){goto f
}
aU=1
if aU<<(uint(aT)%32)&24593==0{goto f
}
*_i32(a,uint32(l4))=9374004
*_i32(a,uint32(c))=0
*_i32(a,uint32(l5))=9373981
e=aU
a:if p!=t+12{aN=e
goto k
}
dj= *_i32(a,uint32(t)+12)
Fn11415(m,dj)
a=m.M
dk=m.ExcPending
if dk!=0{goto g
}
aN=e
k:m.G0=t+16
return aN
x:aN=0
goto k
y:c=l3
goto z
A:p=l2
goto B
C:d=aO
goto D
g:return 0
E:Fn2273(m,l0,aQ)
a=m.M
cs=m.ExcPending
if cs!=0{goto g
}
e=1
goto a
G:if uint32(d)<4{q=f
goto h
}
cy=int32(*_u8(a,uint32(b)))
if cy!=239{q=f
goto h
}
cz=int32(*_u8(a,uint32(b)+1))
if cz!=187{q=f
goto h
}
cA=int32(*_u8(a,uint32(b)+2))
if cA!=191{q=f
goto h
}
aV=3
Y=b+aV
I=d-aV
Z=0
if f!=0{goto H
}
I:if I==0{goto J
}
r=Z
u=Z
A=Z
K:aW=int32(*_i8(a,uint32(Y+r)))
g=aW&255
if 0<=aW{goto L
}
l= -1
if g&64==0{h=l
goto c
}
aY=int32(*_u8(a,uint32(g)+uint32(_consts[1])))
if aY==241{h=l
goto c
}
aZ=g&32
if aZ==0{goto M
}
if g&16==0{goto N
}
if g&8==0{goto O
}
a0=4
if g&a0==0{v=a0
B=3
goto i
}
if g&2!=0{h=l
goto c
}
v=5
B=1
i:a1=r+1
if uint32(I)<=uint32(a1){ad=u
ae=A
goto l
}
C=int32(*_u8(a,uint32(Y+a1)))
a2=int32(uint32(aY)>>3)&30
cC=int32(*_u8(a,uint32(a2)+uint32(_consts[2])))
if uint32(C)<uint32(cC){h=l
goto c
}
cD=int32(*_u8(a,uint32(a2)+uint32(_consts[3])))
if uint32(cD)<uint32(C){h=l
goto c
}
if 0<=base.I32_extend8_s(C){h=l
goto c
}
if C&64!=0{h=l
goto c
}
a3=C&63|g&B<<6
if aZ!=0{goto P
}
a9=a3
Q:ba=r+v
bb=1
if f==0{ac=ba
K=u
L=bb
goto m
}
bc=a9
bd=ba
be=u
bf=bb
R:bg= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bg+1
*_i32(a,uint32(f+bg<<2))=bc
ac=bd
K=be
L=bf
m:bh=ac+1
if uint32(bh)<uint32(I){r=bh
u=K
A=L
goto K
}
ad=K
ae=L
l:if ae!=0{goto S
}
bi=1
T:if ad!=0{goto U
}
bj=bi
V:h=bj
c:bk=h
W:if 0<bk{goto X
}
cE= *_i32(a,uint32(p))
q=cE
h:af=0
if q!=0{goto Y
}
Z:if d==0{goto aa
}
s=af
w=af
D=af
ab:bl=int32(*_i8(a,uint32(b+s)))
i=bl&255
if 0<=bl{goto ac
}
n= -1
if i&64==0{j=n
goto d
}
bn=int32(*_u8(a,uint32(i)+uint32(_consts[1])))
if bn==241{j=n
goto d
}
bo=i&32
if bo==0{goto ad
}
if i&16==0{goto ae
}
if i&8==0{goto af
}
bp=4
if i&bp==0{x=bp
E=3
goto j
}
if i&2!=0{j=n
goto d
}
x=5
E=1
j:bq=s+1
if uint32(d)<=uint32(bq){aj=w
ak=D
goto n
}
F=int32(*_u8(a,uint32(b+bq)))
br=int32(uint32(bn)>>3)&30
cG=int32(*_u8(a,uint32(br)+uint32(_consts[2])))
if uint32(F)<uint32(cG){j=n
goto d
}
cH=int32(*_u8(a,uint32(br)+uint32(_consts[3])))
if uint32(cH)<uint32(F){j=n
goto d
}
if 0<=base.I32_extend8_s(F){j=n
goto d
}
if F&64!=0{j=n
goto d
}
bs=F&63|i&E<<6
if bo!=0{goto ag
}
by=bs
ah:bz=s+x
bA=1
if q==0{ai=bz
O=w
P=bA
goto o
}
bB=by
bC=bz
bD=w
bE=bA
ai:bF= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bF+1
*_i32(a,uint32(q+bF<<2))=bB
ai=bC
O=bD
P=bE
o:bG=ai+1
if uint32(bG)<uint32(d){s=bG
w=O
D=P
goto ab
}
aj=O
ak=P
n:if ak!=0{goto aj
}
bH=1
ak:if aj!=0{goto al
}
bI=bH
am:j=bI
d:bJ=j
an:if 2<=bJ{goto ao
}
al= *_i32(a,uint32(p))
if uint32(d)<4{goto b
}
bK=int32(*_u8(a,uint32(b)))
if bK!=0{goto ap
}
cL=int32(*_u8(a,uint32(b)+1))
if cL!=0{goto b
}
cM=int32(*_u8(a,uint32(b)+2))
if cM!=254{goto b
}
cN=int32(*_u8(a,uint32(b)+3))
if cN!=255{goto b
}
am=0
aq:bL=0
*_i32(a,uint32(c))=bL
if 8<=uint32(d){goto ar
}
as:if am!=0{goto at
}
*_i32(a,uint32(l4))=8766720
*_i32(a,uint32(l5))=8996261
e=1
goto a
f: *_i32(a,uint32(l4))=9272088
*_i32(a,uint32(l5))=8817551
e=1
goto a
au:Fn2273(m,l0,U)
a=m.M
di=m.ExcPending
if di!=0{goto g
}
e=1
goto a
X: *_i32(a,uint32(l4))=9542206
*_i32(a,uint32(l5))=9370286
e=1
goto a
H: *_i32(a,uint32(c))=0
goto I
J:bk=1
goto W
L:aX=1
cB=int32(*_u8(a,uint32(g)+uint32(_consts[0])))
if cB!=aX{goto av
}
aa=u
aw:if f!=0{bc=g
bd=r
be=aa
bf=A
goto R
}
ac=r
K=aa
L=A
goto m
av:aa=aX
goto aw
M:v=1
B=31
goto i
N:v=2
B=15
goto i
O:v=3
B=7
goto i
P:J=r+2
a4=a3
a5=v-1
ax:if uint32(I)<=uint32(J){ad=u
ae=A
goto l
}
ab=int32(*_i8(a,uint32(Y+J)))
if 0<=ab{h=l
goto c
}
if ab&64!=0{h=l
goto c
}
a6=ab&63|a4<<6
a7=1
a8=a5-a7
if a8!=0{J=J+a7
a4=a6
a5=a8
goto ax
}
a9=a6
goto Q
S:bi=2
goto T
U:bj=0
goto V
Y: *_i32(a,uint32(c))=0
goto Z
aa:bJ=1
goto an
ac:bm=1
cF=int32(*_u8(a,uint32(i)+uint32(_consts[0])))
if cF!=bm{goto ay
}
ag=w
az:if q!=0{bB=i
bC=s
bD=ag
bE=D
goto ai
}
ai=s
O=ag
P=D
goto o
ay:ag=bm
goto az
ad:x=1
E=31
goto j
ae:x=2
E=15
goto j
af:x=3
E=7
goto j
ag:N=s+2
bt=bs
bu=x-1
aA:if uint32(d)<=uint32(N){aj=w
ak=D
goto n
}
ah=int32(*_i8(a,uint32(b+N)))
if 0<=ah{j=n
goto d
}
if ah&64!=0{j=n
goto d
}
bv=ah&63|bt<<6
bw=1
bx=bu-bw
if bx!=0{N=N+bw
bt=bv
bu=bx
goto aA
}
by=bv
goto ah
aj:bH=2
goto ak
al:bI=0
goto am
ao: *_i32(a,uint32(l4))=9370913
*_i32(a,uint32(l5))=9370286
e=1
goto a
b:k=0
if uint32(d)<2{o=k
goto e
}
cV=int32(*_u8(a,uint32(b)))
switch cV-254{case 0:goto aB
case 1:goto aC
default:o=k
}
e:b0=o
aD:switch b0{case 0:goto aE
case 1:goto aF
default:}
*_i32(a,uint32(l4))=8766687
*_i32(a,uint32(l5))=8996208
e=1
goto a
ap:if bK!=255{goto b
}
cI=int32(*_u8(a,uint32(b)+1))
if cI!=254{goto b
}
cJ=int32(*_u8(a,uint32(b)+2))
if cJ!=0{goto b
}
cK=int32(*_u8(a,uint32(b)+3))
if cK!=0{goto b
}
am=1
goto aq
ar:an=0
G=bL
ao=4
aG:if am==0{goto aH
}
aq=G+b
cR=int32(*_u16(a,uint32(aq+4)))
cS=int32(*_u8(a,uint32(aq+6)))
bM=cR|cS<<16
bN=aq+7
aI:cT=int32(*_u8(a,uint32(bN)))
*_i32(a,uint32(c))=an+1
*_i32(a,uint32(al+an<<2))=cT<<24|bM
bO= *_i32(a,uint32(c))
ar= *_i32(a,uint32(al+bO<<2-4))
if ar==65534{goto b
}
if uint32(ar)<=127{goto aJ
}
aK:bP=4
if uint32(G+11)<uint32(d){an=bO
G=G+bP
ao=ao+bP
goto aG
}
goto as
aH:ap=G+b
cO=int32(*_u8(a,uint32(ap+6)))
cP=int32(*_u8(a,uint32(ap+7)))
cQ=int32(*_u8(a,uint32(ap+5)))
bM=cO<<8|cP|cQ<<16
bN=b+ao
goto aI
aJ:cU=int32(*_u8(a,uint32(ar)+uint32(_consts[0])))
if cU!=1{goto b
}
goto aK
at: *_i32(a,uint32(l4))=8766789
*_i32(a,uint32(l5))=8956787
e=1
goto a
aE:c0= *_i32(a,uint32(p))
b1=0
*_i32(a,uint32(c))=b1
if d==b1{goto aL
}
au=b
b2=d
aM:av=int32(*_u8(a,uint32(au)))
if 159<uint32(av){goto p
}
c1=int32(*_u8(a,uint32(av)+uint32(_consts[0])))
if c1==1{goto p
}
ax=0
q:if ax!=0{goto aN
}
c2= *_i32(a,uint32(p))
b5=0
*_i32(a,uint32(c))=b5
if d==b5{aB=1
goto r
}
b6=d
ay=b
aO:az=int32(*_u8(a,uint32(ay)))
if 159<uint32(az){goto s
}
c3=int32(*_u8(a,uint32(az)+uint32(_consts[0])))
if c3&-3==1{goto s
}
aB=0
r:if aB!=0{goto aP
}
z=Fn11462(m,U)
a=m.M
c4=m.ExcPending
if c4!=0{goto g
}
if z==0{goto au
}
b9=d&3
ca=0
if 4<=uint32(d){goto aQ
}
aD=ca
aR:ce=b9
aE=aD+b
aF=aD+z
aS:dd=int32(*_u8(a,uint32(aE)))
de=int32(*_u8(a,uint32(dd)+uint32(_consts[4])))
*_u8(a,uint32(aF))=uint8(de)
aG=1
cf=ce-aG
if cf!=0{ce=cf
aE=aE+aG
aF=aF+aG
goto aS
}
aT:cg=0
*_i32(a,uint32(c))=cg
ch= *_i32(a,uint32(p))
aH=cg
aU:ci=int32(*_u8(a,uint32(aH+z)))
df=int32(*_u8(a,uint32(ci)+uint32(_consts[0])))
if df!=1{goto aV
}
cj= *_i32(a,uint32(c))
ck=1
*_i32(a,uint32(c))=cj+ck
*_i32(a,uint32(ch+cj<<2))=ci
cl=aH+ck
if d!=cl{aH=cl
goto aU
}
*_i32(a,uint32(l4))=9322646
*_i32(a,uint32(l5))=9115349
aM=1
t:Fn11415(m,z)
a=m.M
dh=m.ExcPending
if dh!=0{goto g
}
e=aM
goto a
aF: *_i32(a,uint32(l4))=8766753
*_i32(a,uint32(l5))=8956727
e=1
goto a
u: *_i32(a,uint32(c))=0
if 4<=uint32(d){goto aW
}
aX:o=bR
goto e
aB:cX=int32(*_u8(a,uint32(b)+1))
if cX!=255{b0=0
goto aD
}
as=k
bR=2
goto u
aC:bQ=1
cW=int32(*_u8(a,uint32(b)+1))
if cW==254{as=bQ
bR=bQ
goto u
}
o=k
goto e
aW:at=k
H=3
aY:bS=H-1
if as!=0{goto aZ
}
bT=bS
a0:bU=int32(*_u8(a,uint32(b+bT)))
if as!=0{goto a1
}
bV=H
a2:cY=int32(*_u8(a,uint32(b+bV)))
Q=bU<<8|cY
if 65533<uint32(Q){o=k
goto e
}
if uint32(Q-64976)<32{o=k
goto e
}
if at!=0{goto a3
}
y=Q
a4:if uint32(y)<=127{goto a5
}
a6:bW= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bW+1
*_i32(a,uint32(al+bW<<2))=y
bX=y& -1024
if bX==56320{o=k
goto e
}
if bX==55296{goto a7
}
bY=0
a8:bZ=H+2
if uint32(bZ)<uint32(d){at=bY
H=bZ
goto aY
}
goto aX
aZ:bT=H
goto a0
a1:bV=bS
goto a2
a3:if bU&252!=220{o=k
goto e
}
y=at<<10+Q- -8192
goto a4
a5:cZ=int32(*_u8(a,uint32(y)+uint32(_consts[0])))
if cZ!=1{o=k
goto e
}
goto a6
a7:bY=y-55295
goto a8
aL:ax=1
goto q
a9:ax=1
goto q
p:b3= *_i32(a,uint32(c))
aw=1
*_i32(a,uint32(c))=b3+aw
*_i32(a,uint32(c0+b3<<2))=av
b4=b2-aw
if b4!=0{au=au+aw
b2=b4
goto aM
}
goto a9
aN: *_i32(a,uint32(l4))=9363165
*_i32(a,uint32(l5))=9425708
e=1
goto a
ba:aB=1
goto r
s:b7= *_i32(a,uint32(c))
aA=1
*_i32(a,uint32(c))=b7+aA
*_i32(a,uint32(c2+b7<<2))=az
b8=b6-aA
if b8!=0{b6=b8
ay=ay+aA
goto aO
}
goto ba
aP: *_i32(a,uint32(l4))=9272049
*_i32(a,uint32(l5))=8501798
e=1
goto a
aQ:R=ca
bb:S=R+z
T=R+b
c5=int32(*_u8(a,uint32(T)))
c6=int32(*_u8(a,uint32(c5)+uint32(_consts[4])))
*_u8(a,uint32(S))=uint8(c6)
cb=1
c7=int32(*_u8(a,uint32(T+cb)))
c8=int32(*_u8(a,uint32(c7)+uint32(_consts[4])))
*_u8(a,uint32(S+cb))=uint8(c8)
cc=2
c9=int32(*_u8(a,uint32(T+cc)))
da=int32(*_u8(a,uint32(c9)+uint32(_consts[4])))
*_u8(a,uint32(S+cc))=uint8(da)
cd=3
db=int32(*_u8(a,uint32(T+cd)))
dc=int32(*_u8(a,uint32(db)+uint32(_consts[4])))
*_u8(a,uint32(S+cd))=uint8(dc)
aC=R+4
if d&-4!=aC{R=aC
goto bb
}
if b9==0{goto aT
}
aD=aC
goto aR
aV:cm=0
*_i32(a,uint32(c))=cm
if d==cm{goto bc
}
aI=z
cn=d
bd:aJ=int32(*_u8(a,uint32(aI)))
if 159<uint32(aJ){goto v
}
dg=int32(*_u8(a,uint32(aJ)+uint32(_consts[0])))
if dg==1{goto v
}
aL=0
w:if aL!=0{goto be
}
*_i32(a,uint32(l6))=8405495
aM=0
goto t
bc:aL=1
goto w
bf:aL=1
goto w
v:co= *_i32(a,uint32(c))
aK=1
*_i32(a,uint32(c))=co+aK
*_i32(a,uint32(ch+co<<2))=aJ
cp=cn-aK
if cp!=0{aI=aI+aK
cn=cp
goto bd
}
goto bf
be: *_i32(a,uint32(l4))=9322632
*_i32(a,uint32(l5))=9115349
aM=1
goto t
}
func Fn2364(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var ar,c,S,r,t,u,as,B,at,au,av,aw,C,ax,ay,az int32
var D,aA,aB,aC,g,f,E,F,T,k,G,U,H,aD,V,v int32
var W,l,w,aE,X,I,Y,x,aF,h,n,o,i,p,Z,aa int32
var aG,J,aH,aI,aJ,y,q,K,ab,aK,ac,aL,aM,ad,ae,af int32
var aN,ag,ah,ai,aO,aP,aj,aQ,aR,L,aS,aT,aU,s,j,z int32
var aV,N,ak,aW,aX,O,al,aY,aZ,a0,am,an,a1,a2,ao,a3 int32
var ap,a4,d,e,P,a5,a6,a7,Q,a8,a9,ba,A,bb,bc,bd int32
var b int32
var R,aq int64
ar=m.G0
c=ar-32
m.G0=c
S= *_i32(a,uint32(l0))
r=S+20
t= *_i32(a,uint32(S)+16)
u=Fn37982(m,r,58,t)
a=m.M
if u!=0{goto h
}
as=Fn37982(m,r,46,t)
a=m.M
if as!=0{goto h
}
B=0
at= *(*int32)(unsafe.Add(a,_consts[5]))
if at!=0{b=B
goto a
}
if l1&268435456!=0{goto k
}
Fn13803(m,l0)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
if l1&134217728!=0{goto l
}
*_i32(a,uint32(l0)+8)=2
b=B
a:m.G0=c+32
return b
h:R=0
aw=base.B2i32(l1&2097152==R)
aq=l1&1048576
if base.B2i32(aw==0)&base.B2i32(aq!=R)!=0{goto f
}
if aq==0{goto i
}
if u==0{goto i
}
C=0
ax= *(*int32)(unsafe.Add(a,_consts[5]))
if ax!=0{b=C
goto a
}
if l1&268435456!=0{goto m
}
Fn13803(m,l0)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
if l1&134217728!=0{goto n
}
*_i32(a,uint32(l0)+8)=2
b=C
goto a
k:Fn13803(m,l0)
a=m.M
au=m.ExcPending
if au==0{*_i32(a,uint32(l0)+8)=1
b= -1
goto a
}
c:return 0
l: *_i32(a,uint32(l0)+8)=1
b=B
goto a
f:if u==0{goto o
}
aR=Fn2362(m,r,t,c)
a=m.M
if aR==0{goto p
}
s=0
j= *_i32(a,uint32(c))
if j<=8192{goto q
}
N=0
switch j-8193{case 0:goto r
case 1:d=s
e=N
goto b
default:}
s:if j&-512==64512{goto t
}
if j&-64!=65152{goto u
}
d=1
e=0
b:if l1&536870912!=0{goto v
}
if base.B2i32(l1&8388608==0)|(e^1)==0{goto w
}
A=0
if base.B2i32(l1&4194304==0)|(d^1)!=0{b=A
goto a
}
bb= *(*int32)(unsafe.Add(a,_consts[5]))
if bb!=0{b=A
goto a
}
if l1&268435456!=0{goto x
}
Fn13803(m,l0)
a=m.M
bd=m.ExcPending
if bd!=0{goto c
}
if l1&134217728!=0{goto y
}
*_i32(a,uint32(l0)+8)=2
b=A
goto a
i:if l1&2097152==R{goto f
}
if u!=0{goto f
}
D=0
aA= *(*int32)(unsafe.Add(a,_consts[5]))
if aA!=0{b=D
goto a
}
if l1&268435456!=0{goto z
}
Fn13803(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto c
}
if l1&134217728!=0{goto A
}
*_i32(a,uint32(l0)+8)=2
b=D
goto a
m:Fn13803(m,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto c
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
n: *_i32(a,uint32(l0)+8)=1
b=C
goto a
z:Fn13803(m,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto c
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
A: *_i32(a,uint32(l0)+8)=1
b=D
goto a
g:if q<240{goto B
}
a4= *_i32(a,uint32(c)+4)
if 256<=a4{b=0
goto a
}
d=y
e=0
goto b
o:g=t+r
f=r
E=0
C:if uint32(g)<=uint32(f){goto d
}
F=int32(*_u8(a,uint32(f)))
if uint32((F-58)&255)<246{goto d
}
T=1
k=f+T
G=(F-48)&255
U=0
H=g-f
if H==T{goto D
}
aD=int32(*_u8(a,uint32(k)))
V=(aD-48)&255
if 9<uint32(V){goto E
}
v=G*10+V
if 255<uint32(v){goto d
}
W=2
l=f+W
w=1
if H==W{goto F
}
aE=int32(*_u8(a,uint32(l)))
X=(aE-48)&255
if 9<uint32(X){goto G
}
I=v*10+X
if 255<uint32(I){goto d
}
Y=3
x=f+Y
if H==Y{goto H
}
aF=int32(*_u8(a,uint32(x)))
if uint32((aF-48)&255)<10{goto d
}
h=x
n=x
o=l
i=I
p=w
e:if i|p!=0{goto I
}
Z=0
J:if Z!=0{goto d
}
*_i32(a,uint32(c+E))=i
aa=E+4
if aa!=16{goto K
}
if h==g{goto L
}
d:J=0
aH= *(*int32)(unsafe.Add(a,_consts[5]))
if aH!=0{b=J
goto a
}
if l1&268435456!=0{goto M
}
Fn13803(m,l0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
if l1&134217728!=0{goto N
}
*_i32(a,uint32(l0)+8)=2
b=J
goto a
L:y=1
q= *_i32(a,uint32(c))
if q<=168{goto O
}
switch q-169{case 0:goto P
default:goto g
case 3:goto Q
case 23:goto R
case 29:goto S
case 34:goto T
}
D:h=g
n=k
o=f
i=G
p=U
goto e
E:h=k
n=k
o=f
i=G
p=U
goto e
F:h=g
n=l
o=k
i=v
p=w
goto e
G:h=l
n=l
o=k
i=v
p=w
goto e
H:h=g
n=x
o=l
i=I
p=w
goto e
I:Z=base.B2i32(F==48)
goto J
K:if uint32(g)<=uint32(n){goto d
}
aG=int32(*_u8(a,uint32(h)))
if aG==46{f=o+2
E=aa
goto C
}
goto d
M:Fn13803(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto c
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
N: *_i32(a,uint32(l0)+8)=1
b=J
goto a
T:aP= *_i32(a,uint32(c)+4)
if aP!=0{goto U
}
aj=0
aQ= *_i32(a,uint32(c)+8)
if aQ==113{d=0
e=aj
goto b
}
b=aj
goto a
S:ag= *_i32(a,uint32(c)+4)
if ag&-2==18{goto V
}
if ag!=51{goto W
}
ai=0
aO= *_i32(a,uint32(c)+8)
if aO==100{d=0
e=ai
goto b
}
b=ai
goto a
X:if ae!=0{b=ad
goto a
}
af=0
aN= *_i32(a,uint32(c)+8)
switch aN{case 0,2:d=af
e=af
goto b
default:b=ad
goto a
}
j:d=0
e=1
goto b
R:ad=0
ae= *_i32(a,uint32(c)+4)
if ae!=168{goto X
}
goto j
Q:aM= *_i32(a,uint32(c)+4)
if aM&-16!=16{goto Y
}
d=0
e=1
goto b
P:ac=0
aL= *_i32(a,uint32(c)+4)
if aL==254{d=y
e=ac
goto b
}
b=ac
goto a
Z:ab=0
aK= *_i32(a,uint32(c)+4)
if aK&-64==64{d=ab
e=K
goto b
}
b=ab
goto a
O:K=0
switch q{case 0:d=y
e=K
goto b
case 1,2,3,4,5,6,7,8,9:goto g
case 10:goto j
default:}
if q==100{goto Z
}
if q==127{d=y
e=K
goto b
}
goto g
Y:b=0
goto a
V:ah=0
d=ah
e=ah
goto b
W:b=0
goto a
U:b=0
goto a
p:L=0
aS= *(*int32)(unsafe.Add(a,_consts[5]))
if aS!=0{b=L
goto a
}
if l1&268435456!=0{goto aa
}
Fn13803(m,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto c
}
if l1&134217728!=0{goto ab
}
*_i32(a,uint32(l0)+8)=2
b=L
goto a
aa:Fn13803(m,l0)
a=m.M
aT=m.ExcPending
if aT!=0{goto c
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
ab: *_i32(a,uint32(l0)+8)=1
b=L
goto a
r:ap= *_i32(a,uint32(c)+4)
if ap<512{goto ac
}
if ap==3512{d=s
e=N
goto b
}
b=0
goto a
ad:a2= *_i32(a,uint32(c)+8)
if a2!=0{goto ae
}
ao=0
a3= *_i32(a,uint32(c)+12)
if a3==ao{d=s
e=ao
goto b
}
b=z
goto a
af:ak=0
aW= *_i32(a,uint32(c)+4)
aX= *_i32(a,uint32(c)+8)
if aW|aX!=0{b=ak
goto a
}
O=0
al=1
aY= *_i32(a,uint32(c)+24)
aZ= *_i32(a,uint32(c)+12)
a0= *_i32(a,uint32(c)+16)
am=aZ|a0
an= *_i32(a,uint32(c)+20)
a1= *_i32(a,uint32(c)+28)
if base.B2i32(aY|(am|an)==O)&base.B2i32(uint32(a1)<2)!=0{d=al
e=O
goto b
}
if base.B2i32(am==0)&base.B2i32(an==65535)!=0{d=al
e=O
goto b
}
b=ak
goto a
q:if j==0{goto af
}
z=0
if j==100{b=z
goto a
}
if j!=256{goto s
}
aV= *_i32(a,uint32(c)+4)
if aV==0{goto ad
}
b=z
goto a
ae:b=z
goto a
ac:d=s
e=N
goto b
t:d=s
e=1
goto b
u:b=0
goto a
B:b=0
goto a
v:P=0
a5= *(*int32)(unsafe.Add(a,_consts[5]))
if a5!=0{b=P
goto a
}
if l1&268435456!=0{goto ag
}
Fn13803(m,l0)
a=m.M
a7=m.ExcPending
if a7!=0{goto c
}
if l1&134217728!=0{goto ah
}
*_i32(a,uint32(l0)+8)=2
b=P
goto a
ag:Fn13803(m,l0)
a=m.M
a6=m.ExcPending
if a6!=0{goto c
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
ah: *_i32(a,uint32(l0)+8)=1
b=P
goto a
w:Q=0
a8= *(*int32)(unsafe.Add(a,_consts[5]))
if a8!=0{b=Q
goto a
}
if l1&268435456!=0{goto ai
}
Fn13803(m,l0)
a=m.M
ba=m.ExcPending
if ba!=0{goto c
}
if l1&134217728!=0{goto aj
}
*_i32(a,uint32(l0)+8)=2
b=Q
goto a
ai:Fn13803(m,l0)
a=m.M
a9=m.ExcPending
if a9!=0{goto c
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
aj: *_i32(a,uint32(l0)+8)=1
b=Q
goto a
x:Fn13803(m,l0)
a=m.M
bc=m.ExcPending
if bc!=0{goto c
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
y: *_i32(a,uint32(l0)+8)=1
b=A
goto a
}
func Fn3258(m*base.Module,l0 int32,l1 int32){a:=m.M
var ae,a7,b,k,a8,B,a9,ba,af,ag,bb,l,C,bc,bd,ah int32
var ai,be,n,t,D,bf,aj,bg,bh,E,bi,ak,bj,bk,F,bl int32
var al,bm,bn,G,bo,am,an,bp,ao,u,bq,br,ap,o,bs,bt int32
var bu,p,H,aq,I,ar,as,at,au,J,av,bv,bw,aw,bx,by int32
var bz,bA,ax,bB,bC,bD,K,bE,bF,bG,e,bH,f,bI,ay,bJ int32
var c,bK,az,bL,bM,bN,bO,aA,bP,bQ,bR,bS,aB,bT,aC,bU int32
var aD,bV,v,g,bW,L,bX,aE,aF,aG,h,aH,aI,N,aJ,aK int32
var bY,bZ,aL,b0,aM,O,q,P,r,Q,R,S,b1,b2,aN,b3 int32
var T,U,V,aO,b4,aP,b5,b6,b7,aQ,aR,aS,b8,b9,aT,ca int32
var cb,cc,cd,aU,ce,W,aV,cf,aW,cg,ch,ci,cj,d,ck,cl int32
var w,cm,cn,aX,X,Y,aY,aZ,x,y,z,A,co,s int32
var Z,cp,cq,cr,a0,aa,a1,cs,ct,i,j,ab,ac,cu,cv,cw int64
var cx,cy,a2,cz,cA,a3,cB,a4,a5,ad,a6,cC int64
ae=0
a7=m.G0
b=a7-80
m.G0=b
Z=1
*_i64(a,uint32(b)+72)=Z
*_i64(a,uint32(b)+64)=Z
*_i64(a,uint32(b)+56)=Z
k= *_i32(a,uint32(l0)+28)
if uint32(k-7)<=4294967290{goto m
}
B=l0+48
a9=int32(*_u8(a,uint32(l0)+56))
if a9==6{goto n
}
af=1
ag=Fn11520(m,B,af)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ag==0{aY=B
aZ=af
goto h
}
l=ag
o:C=l0- -64
bc=int32(*_u8(a,uint32(l0)+72))
if bc==6{goto p
}
ah=2
ai=Fn11520(m,C,ah)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if ai==0{aY=C
aZ=ah
goto h
}
n=ai
q:t=9844351
if k==2{o=t
goto c
}
D=l0+80
bf=int32(*_u8(a,uint32(l0)+88))
if bf==4{goto r
}
aj=3
bg=Fn11526(m,D,b+72,aj)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg==0{X=D
Y=aj
goto f
}
s:if uint32(k)<4{o=t
goto c
}
E=l0+96
bi=int32(*_u8(a,uint32(l0)+104))
if bi==4{goto t
}
ak=4
bj=Fn11526(m,E,b- -64,ak)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{X=E
Y=ak
goto f
}
u:if k==4{o=t
goto c
}
F=l0+112
bl=int32(*_u8(a,uint32(l0)+120))
if bl==4{goto v
}
al=5
bm=Fn11526(m,F,b+56,al)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm==0{X=F
Y=al
goto f
}
w:if k!=6{o=t
goto c
}
G=l0+128
bo=int32(*_u8(a,uint32(l0)+136))
if bo!=6{goto x
}
ao= *_i32(a,uint32(G))
if ao!=0{u=ao
goto i
}
ap=0
y:o=ap+20
c:a0= *_i64(a,uint32(b)+72)
if uint64(a0-1073741824)<=18446744072635809792{goto z
}
aa= *_i64(a,uint32(b)+64)
if uint64(aa-1073741824)<=18446744072635809792{goto A
}
a1= *_i64(a,uint32(b)+56)
if uint64(a1-1073741824)<=18446744072635809792{goto B
}
p=0
*_i32(a,uint32(b)+52)=p
*_i32(a,uint32(b)+48)=p
*_i32(a,uint32(b)+44)=p
*_i32(a,uint32(b)+40)=p
*_i32(a,uint32(b)+36)=p
H= *_i32(a,uint32(l)+16)
aq= *_i32(a,uint32(n)+16)
if uint32(aq)<=uint32(H){goto C
}
I=base.B2i32(aa==a0)&base.B2i32(aa==a1)
if I!=0{goto D
}
ar=H
E:if I!=0{goto F
}
as=n
G:if I!=0{goto H
}
at=l
I:au=ar
J=as
av=at
J:Fn3088(m,b+52,b+44,av+20,au,b+36)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *(*int32)(unsafe.Add(a,_consts[6]))
if bw!=0{w=b
goto j
}
aw= *_i32(a,uint32(b)+36)
if 0<aw{goto K
}
by= *_i32(a,uint32(J)+16)
Fn3088(m,b+48,b+40,J+20,by,b+36)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *(*int32)(unsafe.Add(a,_consts[6]))
if bA!=0{d=b
goto b
}
ax= *_i32(a,uint32(b)+36)
if 0<ax{goto L
}
bC= *_i32(a,uint32(b)+52)
bD= *_i32(a,uint32(b)+44)
K=Fn3268(m,bC,bD)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(b)+48)
bG= *_i32(a,uint32(b)+40)
e=Fn3268(m,bF,bG)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if K|e<0{goto M
}
if K==0{goto N
}
if e==0{goto O
}
f=Fn3266(m,b+36)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
ay= *_i32(a,uint32(b)+36)
if 0<ay{goto P
}
c=Fn3266(m,b+36)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
az= *_i32(a,uint32(b)+36)
if 0<az{goto Q
}
bM= *_i32(a,uint32(b)+52)
bN= *_i32(a,uint32(b)+44)
Fn34894(m,f,bM,bN,b+36)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
aA= *_i32(a,uint32(b)+36)
if 0<aA{goto R
}
bQ= *_i32(a,uint32(b)+48)
bR= *_i32(a,uint32(b)+40)
Fn34894(m,c,bQ,bR,b+36)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
aB= *_i32(a,uint32(b)+36)
if 0<aB{goto S
}
aC=Fn33809(m,o,b+36)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
aD= *_i32(a,uint32(b)+36)
if 0<aD{goto T
}
v=e+1
g=Fn11476(m,v,8,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if g==0{goto k
}
L=Fn11476(m,v,8,0)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if L!=0{goto U
}
aW=g
V:Fn11415(m,aW)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
k:Fn32794(m,aC)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
g:Fn32794(m,c)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
W:Fn32794(m,f)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
d=b
b:ck= *_i32(a,uint32(d)+48)
Fn11415(m,ck)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
w=d
j:cm= *_i32(a,uint32(w)+52)
Fn11415(m,cm)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
s=w
d:m.G0=s+80
return
e:Fn11503(m,y,z,0,A,x)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
s=b
goto d
m:Fn11502(m,2,6)
a=m.M
a8=m.ExcPending
if a8==0{x=ae
y=1
z=ae
A=0
goto e
}
a:return
h:x=aY
y=9
z=aZ
A=4
goto e
n:ba= *_i32(a,uint32(B))
l=ba
goto o
p:bd= *_i32(a,uint32(C))
n=bd
goto q
f:x=X
y=9
z=Y
A=0
goto e
l:x=G
y=9
z=aX
A=16
goto e
r:cp= *_i64(a,uint32(D))
*_i64(a,uint32(b)+72)=cp
goto s
t:cq= *_i64(a,uint32(E))
*_i64(a,uint32(b)+64)=cq
goto u
v:cr= *_i64(a,uint32(F))
*_i64(a,uint32(b)+56)=cr
goto w
i:bq= *_i32(a,uint32(u)+16)
br=Fn37997(m,u+20)
a=m.M
if bq==br{ap=u
goto y
}
aX=6
goto l
x:am=6
an=Fn11520(m,G,am)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if an!=0{u=an
goto i
}
aX=am
goto l
z: *_i32(a,uint32(b))=1073741823
Fn11511(m,3,9098334,b)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
s=b
goto d
A: *_i32(a,uint32(b)+16)=1073741823
Fn11511(m,4,9098334,b+16)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
s=b
goto d
B: *_i32(a,uint32(b)+32)=1073741823
Fn11511(m,5,9098334,b+32)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
s=b
goto d
C:au=H
J=n
av=l
goto J
D:ar=aq
goto E
F:as=l
goto G
H:at=n
goto I
K: *(*int32)(unsafe.Add(a,_consts[7]))=aw
Fn3097(m,0,9382815)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
w=b
goto j
L: *(*int32)(unsafe.Add(a,_consts[7]))=ax
Fn3097(m,0,9382815)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
d=b
goto b
M: *_i32(a,uint32(l1)+8)=2
d=b
goto b
N: *_i32(a,uint32(l1)+8)=4
cs= *_i64(a,uint32(b)+72)
*_i64(a,uint32(l1))=cs*base.I64_extend_i32_u(e)
d=b
goto b
O: *_i32(a,uint32(l1)+8)=4
ct= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l1))=ct*base.I64_extend_i32_u(K)
d=b
goto b
P: *(*int32)(unsafe.Add(a,_consts[7]))=ay
Fn3097(m,0,9545388)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto W
Q: *(*int32)(unsafe.Add(a,_consts[7]))=az
Fn3097(m,0,9544944)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto g
R: *(*int32)(unsafe.Add(a,_consts[7]))=aA
Fn3097(m,0,9545339)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto g
S: *(*int32)(unsafe.Add(a,_consts[7]))=aB
Fn3097(m,0,9544895)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto g
T: *(*int32)(unsafe.Add(a,_consts[7]))=aD
Fn3097(m,0,8761668)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto k
U:aE=3
aF=v&aE
i= *_i64(a,uint32(b)+72)
if uint32(aE)<=uint32(e){goto X
}
ab=0
Y:N=g+base.I32_wrap_i64(ab)<<3
aJ=aF
ac=i*ab
Z: *_i64(a,uint32(N))=ac
aK=aJ-1
if aK!=0{N=N+8
aJ=aK
ac=ac+i
goto Z
}
aa:bY=Fn34896(m,f)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
aL=Fn34897(m,f)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if aL== -1{goto ab
}
O=aL
P=L
Q=g
S=bY
aM=O
q=P
r=Q
R=S
ac:cu= *_i64(a,uint32(b)+56)
cv= *_i64(a,uint32(r))
*_i64(a,uint32(q))=cu+cv
b1=Fn34896(m,c)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
aN=Fn34897(m,c)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if aN!= -1{goto ad
}
ae:Fn34898(m,c)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc=Fn34896(m,f)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
aU=Fn34897(m,f)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if aU!= -1{O=aU
P=r
Q=q
S=cc
aM=O
q=P
r=Q
R=S
goto ac
}
W=q
aV=r
af:cC= *_i64(a,uint32(W+e<<3))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=cC
Fn11415(m,aV)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
aW=W
goto V
X:aG=v& -4
h=g
j=0
aH=aG
ag: *_i64(a,uint32(h))=j
*_i64(a,uint32(h+24))=j+i*3
*_i64(a,uint32(h+16))=j+i<<1
*_i64(a,uint32(h+8))=j+i
aI=aH-4
if aI!=0{h=h+32
j=j+i<<2
aH=aI
goto ag
}
if aF==0{goto aa
}
ab=base.I64_extend_i32_u(aG-4)+4
goto Y
ab:W=g
aV=L
goto af
ad:T=b1
U=q
V=r
aO=aN
ah:b4= *_i32(a,uint32(b)+52)
aP=1
b5= *_i32(a,uint32(b)+48)
b6=Fn33179(m,aC,b4+R<<(uint(aP)%32),aM-R,b5+T<<(uint(aP)%32),aO-T)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
cw= *_i64(a,uint32(V))
cx= *_i64(a,uint32(U))
aQ=8
aR=U+aQ
cy= *_i64(a,uint32(b)+72)
a2=cx+cy
cz= *_i64(a,uint32(b)+56)
aS=V+aQ
cA= *_i64(a,uint32(aS))
a3=cz+cA
cB= *_i64(a,uint32(b)+64)
if b6!=0{goto ai
}
a4=0
aj:a5=cw+a4
if a3<a5{goto ak
}
ad=a5
al:if a2<ad{goto am
}
a6=ad
an: *_i64(a,uint32(aR))=a6
b8=Fn34896(m,c)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
aT=Fn34897(m,c)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if aT!= -1{T=b8
U=aR
V=aS
aO=aT
goto ah
}
goto ae
ai:a4=cB
goto aj
ak:ad=a3
goto al
am:a6=a2
goto an
}
func Fn3645(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bd,be,bf,q,bg,b,B,r,bh,C,D,k,X,E,Y,Z int32
var aa,F,bi,ab,ac,ad,bj,i,ae,af,bk,ag,bl,bm,bn,l int32
var bo,bp,bq,br,bs,e,bt,bu,bv,bw,bx,by,bz,s,bA,bB int32
var ah,bC,ai,bD,d,bE,bF,aj,bG,ak,al,am,G,an,bH,ao int32
var bI,ap,aq,t,bJ,ar,bK,bL,bM,as,at,au,j,bN,av,bO int32
var bP,bQ,bR,u,aw,v,H,I,ax,ay,J,az,aA,aB,aC,aD int32
var bS,bT,n,aE,bU,bV,f,bW,aF,bX,bY,K,bZ,aG,L,aH int32
var w,x,N,b0,O,P,Q,aI,aJ,aK,R,aL,S,aM,T,aN int32
var o,aO,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,aP int32
var aQ,ce,aR,aS,p,cf,aT,cg,ch,ci,cj,aU,aV,y,z,aW int32
var aX,ck,cl,cm,cn,aY,co,cp,aZ,cq,a0,cr,cs,ct,a1,a2 int32
var cu,a3,cv,cw,cx,cy,cz,cA,a4,cB,cC,U,cD,cE,a5,cF int32
var h int32
var a6,V,a7,W,A,c,a8,g,cG,cH,a9,ba,cI,cJ,cK,cL int64
var cM,bb,cN,bc int64
_=cy
bd=m.G0
be=m.G4
if bd-be<65536{goto y
}
bf=m.G0
q=bf-16
m.G0=q
bg=int32(*_u8(a,uint32(l1)+8))
if bg==7{goto z
}
ck= *_i32(a,uint32(l2)+16)
if ck==0{goto m
}
cl=int32(*_u8(a,uint32(l2)+20))
if cl!=0{goto m
}
*_i32(a,uint32(l0)+68)=9
cm=int32(*_u8(a,uint32(l2)+4))
if cm&64!=0{goto n
}
cn= *_i32(a,uint32(l2))
aY=cn-1
*_i32(a,uint32(l2))=aY
if aY!=0{goto n
}
Fn11415(m,l2)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
n:cp=int32(*_u8(a,uint32(l3)+9))
if cp==0{goto o
}
aZ= *_i32(a,uint32(l3))
cq= *_i32(a,uint32(aZ))
a0=cq-1
*_i32(a,uint32(aZ))=a0
if a0!=0{goto o
}
cr= *_i32(a,uint32(l3))
Fn13802(m,cr)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
o:ct=int32(*_u8(a,uint32(l1)+9))
if ct==0{goto p
}
a1= -1
a2= *_i32(a,uint32(l1))
cu= *_i32(a,uint32(a2))
a3=cu-1
*_i32(a,uint32(a2))=a3
if a3!=0{h=a1
goto c
}
cv= *_i32(a,uint32(l1))
Fn13802(m,cv)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
h=a1
c:m.G0=q+16
return h
y:base.Wasm_trap_unreachable()
for{}
q:U=0
cD=int32(*_u8(a,uint32(l2)+4))
if cD&64!=0{h=U
goto c
}
cE= *_i32(a,uint32(l2))
a5=cE-1
*_i32(a,uint32(l2))=a5
if a5!=0{h=U
goto c
}
Fn11415(m,l2)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
h=U
goto c
z:b= *_i32(a,uint32(l1))
B=int32(*_i8(a,uint32(l2)+20))
if 57<B{goto f
}
r= *_i32(a,uint32(l2)+16)
if B<=47{goto A
}
B:C=l2+20
D=q+8
k=0
X=int32(*_u8(a,uint32(C)))
E=base.B2i32(X==45)
Y=C+E
a6=int64(*_i8(a,uint32(Y)))
if base.B2i32(1<uint32(r))&base.B2i32(a6==48)!=0{i=k
goto e
}
if 19<r-E{i=k
goto e
}
V=a6-48
*_i64(a,uint32(D))=V
if X==45{goto C
}
Z=1
D:if r!=Z{goto E
}
A=V
F:bj=int32(*_u8(a,uint32(C)))
if bj==45{goto G
}
if A<0{i=k
goto e
}
H:i=1
e:if i==0{goto f
}
c= *_i64(a,uint32(q)+8)
ae= *_i32(a,uint32(b)+8)
if ae&4!=0{goto I
}
if ae&8!=0{goto J
}
bH= *_i32(a,uint32(b)+28)
ao= *_i32(a,uint32(b)+16)
bI= *_i32(a,uint32(b)+12)
ap= *_i32(a,uint32(ao+(bI|base.I32_wrap_i64(c))<<2))
if ap!= -1{goto K
}
L:bK= *_i32(a,uint32(b)+20)
if uint32(bK)<uint32(bH){goto d
}
bL=Fn13288(m,b,1)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL== -1{u= -1
goto g
}
d:as= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=as+1
at= *_i32(a,uint32(b)+16)
au=as<<5
j=at+au
bN= *_i32(a,uint32(b)+12)
av=(bN|base.I32_wrap_i64(c))<<2
bO= *_i32(a,uint32(at+av))
*_i32(a,uint32(j)+12)=bO
bP= *_i32(a,uint32(b)+16)
*_i32(a,uint32(bP+av))=au
cH= *_i64(a,uint32(b)+40)
if cH<=c{goto M
}
N: *_i32(a,uint32(j)+24)=0
*_i64(a,uint32(j)+16)=c
bQ= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=bQ+1
cI= *_i64(a,uint32(l3))
bR= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(j)+8)=bR
*_i64(a,uint32(j))=cI
u=j
g:f=u
b:aW=f
O:aX= -1
if aW==aX{h=aX
goto c
}
goto q
f:cL= *_i64(a,uint32(l2)+8)
if cL==0{goto P
}
Q:aF= *_i32(a,uint32(b)+8)
if aF&12!=0{goto R
}
K= *_i32(a,uint32(b)+16)
bZ= *_i32(a,uint32(b)+12)
bb= *_i64(a,uint32(l2)+8)
aG= *_i32(a,uint32(K+(bZ|base.I32_wrap_i64(bb))<<2))
if aG== -1{goto h
}
L=aG+K
aH= *_i32(a,uint32(L)+24)
if aH==l2{o=L
goto r
}
w=L
x=aH
S:cN= *_i64(a,uint32(w)+16)
if cN!=bb{goto i
}
if x==0{goto i
}
N= *_i32(a,uint32(x)+16)
b0= *_i32(a,uint32(l2)+16)
if N!=b0{goto i
}
O=0
if N==O{S=O
goto s
}
P=x+20
Q=l2+20
aI=N
T:aJ=int32(*_u8(a,uint32(P)))
aK=int32(*_u8(a,uint32(Q)))
if aJ==aK{goto U
}
S=aJ-aK
s:if S==0{o=w
goto r
}
i:aM= *_i32(a,uint32(w)+12)
if aM== -1{goto h
}
T=aM+K
aN= *_i32(a,uint32(T)+24)
if aN!=l2{w=T
x=aN
goto S
}
o=T
r:aO= *_i32(a,uint32(b)+48)
if aO!=0{goto V
}
W:b2= *_i32(a,uint32(l3)+4)
b3= *_i32(a,uint32(l3)+8)
b4= *_i32(a,uint32(l3))
*_i32(a,uint32(o))=b4
aU=b3
aV=b2
y=o
X: *_i32(a,uint32(y)+8)=aU
*_i32(a,uint32(y)+4)=aV
z=y
j:aW=z
goto O
A:if B!=45{goto f
}
bh=int32(*_u8(a,uint32(l2)+21))
if uint32((bh-58)&255)<246{goto f
}
goto B
C:Z=2
goto D
E:aa=E^ -1+r
a7=V
F=Y+1
Y:bi=int32(*_u8(a,uint32(F)))
ab=bi-48
if 9<uint32(ab&255){i=k
goto e
}
W=a7*10+base.I64_extend_i32_u(ab)&255
*_i64(a,uint32(D))=W
ac=1
ad=aa-ac
if ad!=0{aa=ad
a7=W
F=F+ac
goto Y
}
A=W
goto F
G:if A-1<0{i=k
goto e
}
*_i64(a,uint32(D))=0-A
goto H
t:aE= *_i32(a,uint32(b)+48)
if aE!=0{goto Z
}
aa:cK= *_i64(a,uint32(l3))
bV= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(n)+8)=bV
*_i64(a,uint32(n))=cK
f=n
goto b
k:aw= *_i32(a,uint32(b)+16)
v=base.I32_wrap_i64(c)
H=aw+v<<4
I= *_i32(a,uint32(b)+20)
if uint64(c)<=uint64(base.I64_extend_i32_u(I)){goto u
}
if I==v{goto u
}
ax=4
ay=I<<(uint(ax)%32)
J=ay+aw+8
az=v<<(uint(ax)%32)-ay
ab: *_i32(a,uint32(J))=0
aA=16
aB=az-aA
if aB!=0{J=J+aA
az=aB
goto ab
}
u:aC=1
aD=v+aC
*_i32(a,uint32(b)+20)=aD
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(aD)
bS= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=bS+aC
cJ= *_i64(a,uint32(l3))
bT= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(H)+8)=bT
*_i64(a,uint32(H))=cJ
f=H
goto b
I:af= *_i32(a,uint32(b)+20)
if uint64(c)<uint64(base.I64_extend_i32_u(af)){goto ac
}
l= *_i32(a,uint32(b)+28)
a8=base.I64_extend_i32_u(l)
if uint64(c)<uint64(a8){goto k
}
if uint64(a8)<=uint64(int64(uint64(c)>>1)){goto v
}
bo= *_i32(a,uint32(b)+24)
if uint32(bo)<=uint32(int32(uint32(l)>>1)){goto v
}
bp=Fn13260(m,b,1)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp!= -1{goto k
}
u= -1
goto g
ac:bk= *_i32(a,uint32(b)+16)
ag=bk+base.I32_wrap_i64(c)<<4
bl=int32(*_u8(a,uint32(ag)+8))
if bl!=0{n=ag
goto t
}
bm=Fn13267(m,b,1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm!= -1{goto d
}
u= -1
goto g
a:return 0
v:if uint32(l)<=uint32(af){goto ad
}
ae:br=Fn13267(m,b,1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br!= -1{goto d
}
*_i32(a,uint32(b)+28)=l
f= -1
goto b
ad: *_i32(a,uint32(b)+28)=l<<1
goto ae
J:e= *_i32(a,uint32(b)+28)
if uint64(c)<uint64(base.I64_extend_i32_u(e)){goto af
}
bC=int32(*_u8(a,uint32(b)+4))
if bC&128!=0{goto ag
}
if e==8{goto ah
}
aj=Fn11474(m,e*40)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if aj!=0{ak=aj
goto w
}
f= -1
goto b
af:bt=int32(*_u8(a,uint32(b)+4))
if bt&128!=0{goto ai
}
if e==8{goto aj
}
by=Fn11474(m,e<<4|8)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
s=by
x:if s==0{f= -1
goto b
}
bA=20
*_u8(a,uint32(b)+8)=uint8(bA)
bB= *_i32(a,uint32(b)+12)
ah=s-bB<<2
*_i32(a,uint32(b)+16)=ah
*_i64(a,uint32(ah-8))= -1
goto k
ai:bu=Fn11413(m,e<<4|8)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
s=bu
goto x
aj:bw=Fn11474(m,136)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
s=bw
goto x
w:al=0
am=al-e<<1
*_i32(a,uint32(b)+12)=am
*_i32(a,uint32(b)+8)=16
G=e<<3
an=ak+G
*_i32(a,uint32(b)+16)=an
if G==al{goto d
}
base.MemoryFill(m,an+am<<2,int32(255),G)
goto d
ag:ai=Fn11413(m,e*40)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if ai!=0{ak=ai
goto w
}
f= -1
goto b
ah:d=Fn11474(m,320)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if d==0{f= -1
goto b
}
*_i32(a,uint32(b)+12)= -16
bF=16
*_u8(a,uint32(b)+8)=uint8(bF)
g= -1
*_i64(a,uint32(d))=g
*_i64(a,uint32(d)+8)=g
*_i64(a,uint32(d)+16)=g
*_i64(a,uint32(d)+24)=g
*_i64(a,uint32(d)+32)=g
*_i64(a,uint32(d)+40)=g
*_i64(a,uint32(d)+48)=g
*_i64(a,uint32(d)+56)=g
*_i32(a,uint32(b)+16)=d- -64
goto d
K:aq=ap
ak:t=aq+ao
cG= *_i64(a,uint32(t)+16)
if c==cG{goto al
}
am:ar= *_i32(a,uint32(t)+12)
if ar!= -1{aq=ar
goto ak
}
goto L
al:bJ= *_i32(a,uint32(t)+24)
if bJ==0{n=t
goto t
}
goto am
M:a9=c+1
if a9<c{goto an
}
ba=a9
ao: *_i64(a,uint32(b)+40)=ba
goto N
an:ba=9223372036854775807
goto ao
Z:m.T0[aE].(func(*base.Module,int32))(m,n)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto aa
P:bW= *_i32(a,uint32(l2)+16)
cM=Fn13773(m,l2+20,bW)
a=m.M
*_i64(a,uint32(l2)+8)=cM
goto Q
l:cb=int32(*_u8(a,uint32(l2)+4))
if cb&64==0{goto ap
}
aq:aP= *_i32(a,uint32(b)+20)
aQ=1
*_i32(a,uint32(b)+20)=aP+aQ
ce= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=ce+aQ
aR= *_i32(a,uint32(b)+16)
aS=aP<<5
p=aR+aS
cf= *_i32(a,uint32(b)+12)
bc= *_i64(a,uint32(l2)+8)
aT=aR+(cf|base.I32_wrap_i64(bc))<<2
cg= *_i32(a,uint32(aT))
*_i32(a,uint32(p)+12)=cg
*_i32(a,uint32(p)+24)=l2
*_i64(a,uint32(p)+16)=bc
*_i32(a,uint32(aT))=aS
ch= *_i32(a,uint32(l3)+4)
ci= *_i32(a,uint32(l3)+8)
cj= *_i32(a,uint32(l3))
*_i32(a,uint32(p))=cj
aU=ci
aV=ch
y=p
goto X
h:b7= *_i32(a,uint32(b)+20)
b8= *_i32(a,uint32(b)+28)
if uint32(b7)<uint32(b8){goto l
}
b9=Fn13288(m,b,1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9== -1{z= -1
goto j
}
goto l
ar:b5=Fn13267(m,b,1)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5== -1{z= -1
goto j
}
goto h
R:if aF&8==0{goto ar
}
bX=Fn13266(m,b,1)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX!= -1{goto l
}
z= -1
goto j
U:R=1
aL=aI-R
if aL!=0{P=P+R
Q=Q+R
aI=aL
goto T
}
S=O
goto s
V:m.T0[aO].(func(*base.Module,int32))(m,o)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto W
ap:cc= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=cc+1
cd= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=cd& -17
goto aq
p:h= -1
goto c
m:cx= *_i32(a,uint32(l1))
cy=Fn13558(m,cx,l2,l3,0)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA=int32(*_u8(a,uint32(l3)+9))
if cA!=0{goto as
}
at:cC= *(*int32)(unsafe.Add(a,_consts[6]))
if cC==0{goto q
}
goto p
as:a4= *_i32(a,uint32(l3))
cB= *_i32(a,uint32(a4))
*_i32(a,uint32(a4))=cB-1
goto at
}
func Fn3949(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,E,i,a4,F,G,a5,H,I,a6,J,a7,a8,a9,q,K int32
var l,r,L,N,u,ba,v,O,P,bb,Q,bc,bd,be,R,S int32
var bf,bg,T,U,V,W,X,Y,Z,aa,w,x,n,j,ab,bh int32
var b,c,d,e,k,f,ac,bi,ad,ae,af,bj,bk,bl,ag,ah int32
var ai,aj,ak,al,y,am,an,ao,ap,bm,bn,bo,aq,ar,z,as int32
var at,au,av,bp,bq,br,aw,ax,ay,az,aA,A,aB,aC,aD,aE int32
var bs,bt,bu,aF,aG,B,aH,aI,aJ,aK,bv,bw,bx,aL,aM,aN int32
var aO,aP,by,bz,bA,aQ,aR,o,p,g,aS,s,h,aT,aU,aV int32
var aW,aX,bB,aY,bC,bD,bE,bF,aZ,a0,a1,C,bG,a2,a3,D int32
t=0
*_i32(a,uint32(l0)+36)=t
E=1
i= *_i32(a,uint32(l1))
a4=int32(*_u8(a,uint32(l0)+33))
if a4==E{goto k
}
l:q= *_i32(a,uint32(l0)+40)
if q!=0{goto m
}
R=t
S=t
n:W=q
X=R
Y=i
Z=S
aa=0
o:w=aa
x=W
n=X
j=Y
ab=Z
e:if w==0{goto p
}
s=x
h=j
q:if uint32(l2)<=uint32(h){goto r
}
aU=int32(*_i8(a,uint32(h)))
if-64<=aU{goto s
}
bF= *_i32(a,uint32(l0)+24)
aZ=aU&63|bF<<6
*_i32(a,uint32(l0)+24)=aZ
a0=1
a1=h+a0
C=s-a0
if C!=0{s=C
h=a1
goto q
}
*_i32(a,uint32(l0)+12)=n+1
bG= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bG+n<<2))=aZ
a2=C
a3=a1
t:w=0
x=a2
j=a3
goto e
c:return D
k:F=0
*_u8(a,uint32(l0)+33)=uint8(F)
G= *_i32(a,uint32(l0)+16)
if G==F{D=E
goto c
}
a5= *_i32(a,uint32(l0)+8)
H= *_i32(a,uint32(l0)+20)
I= *_i32(a,uint32(l0)+12)
if uint32(a5)<uint32(H+I){goto u
}
J=H<<2
if J!=0{goto v
}
w:a8= *_i32(a,uint32(l0)+12)
a9= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=a8+a9
goto l
u:a6=1
*_u8(a,uint32(l0)+33)=uint8(a6)
return 15
v:a7= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,a7+I<<2,G,J)
goto w
f:W=U
X=l
Y=V
Z=r
aa=1
goto o
x:bf=0
*_u8(a,uint32(l0)+44)=uint8(bf)
bg= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=u&63|bg<<6
T=1
U=q-T
V=i+T
goto f
m:if uint32(l2)<=uint32(i){goto y
}
l= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(l0)+8)
if uint32(r)<=uint32(l){D=15
goto c
}
L=0
*_i32(a,uint32(l0)+40)=L
N=int32(*_u8(a,uint32(l0)+44))
if N==L{U=q
V=i
goto f
}
u=int32(*_u8(a,uint32(i)))
if uint32(N)<=uint32(u){goto z
}
A:v=0
*_i32(a,uint32(l0)+40)=v
*_u8(a,uint32(l0)+44)=uint8(v)
O= *_i32(a,uint32(l0)+16)
if O==v{goto B
}
P= *_i32(a,uint32(l0)+20)
if uint32(r)<uint32(P+l){goto C
}
Q=P<<2
if Q!=0{goto D
}
E:bd= *_i32(a,uint32(l0)+12)
be= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=bd+be
R=l
S=r
goto n
y:K=14
*_i32(a,uint32(l0)+36)=K
D=K
goto c
z:ba=int32(*_u8(a,uint32(l0)+45))
if uint32(u)<=uint32(ba){goto x
}
goto A
B:return 1
C:bb=1
*_u8(a,uint32(l0)+33)=uint8(bb)
*_i32(a,uint32(l1))=i
return 15
D:bc= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bc+l<<2,O,Q)
goto E
F: *_i32(a,uint32(l1))=c
return 15
d:goto F
p:if uint32(j)<uint32(l2){goto G
}
aS=j
H: *_i32(a,uint32(l1))=aS
return 0
G:bh= *_i32(a,uint32(l0)+12)
b=bh
c=j
I:d= *_i32(a,uint32(l0)+8)
if uint32(d)<=uint32(b){goto d
}
e=c+1
k=int32(*_i8(a,uint32(c)))
f=k&255
if 0<=k{goto J
}
if uint32(k)<=4294967263{goto K
}
if uint32(k)<=4294967279{goto L
}
if uint32(k)<=4294967284{goto M
}
aN= *_i32(a,uint32(l0)+16)
if aN==0{goto N
}
aO= *_i32(a,uint32(l0)+20)
if uint32(d)<uint32(aO+b){goto d
}
aP=aO<<2
if aP!=0{goto O
}
P:bz= *_i32(a,uint32(l0)+12)
bA= *_i32(a,uint32(l0)+20)
aQ=bz+bA
*_i32(a,uint32(l0)+12)=aQ
g=aQ
a:if l2!=e{b=g
c=e
goto I
}
aS=l2
goto H
J:ac=b+1
*_i32(a,uint32(l0)+12)=ac
bi= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bi+b<<2))=f
g=ac
goto a
b:w=1
x=o
n=b
j=p
ab=d
goto e
K:if!(uint32(k)<=4294967233){*_i32(a,uint32(l0)+24)=f&31
ah=1
o=ah
p=c+ah
goto b
}
ad= *_i32(a,uint32(l0)+16)
if ad==0{goto Q
}
ae= *_i32(a,uint32(l0)+20)
if uint32(d)<uint32(ae+b){goto d
}
af=ae<<2
if af!=0{goto R
}
S:bk= *_i32(a,uint32(l0)+12)
bl= *_i32(a,uint32(l0)+20)
ag=bk+bl
*_i32(a,uint32(l0)+12)=ag
g=ag
goto a
Q:return 1
R:bj= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bj+b<<2,ad,af)
goto S
g:o=aR
p=c+1
goto b
L: *_i32(a,uint32(l0)+24)=f&15
if l2==e{goto T
}
switch f-224{case 0:goto U
default:aR=2
goto g
case 13:goto V
}
T:switch f-224{case 0:ai=160
aj=191
goto h
default:case 13:goto W
}
X: *_i32(a,uint32(l1))=c+1
ak=14
*_i32(a,uint32(l0)+36)=ak
*_i32(a,uint32(l0)+40)=2
return ak
h: *_u8(a,uint32(l0)+45)=uint8(aj)
*_u8(a,uint32(l0)+44)=uint8(ai)
goto X
W:ai=128
aj=159
goto h
V:ar=int32(*_i8(a,uint32(e)))
if-96<=ar{goto Y
}
*_i32(a,uint32(l0)+24)=ar&31|832
o=1
p=c+2
goto b
U:al=int32(*_u8(a,uint32(e)))
if!(uint32((al- -64)&255)<=223){*_i32(a,uint32(l0)+24)=al&63
o=1
p=c+2
goto b
}
y=0
*_i32(a,uint32(l0)+40)=y
*_u8(a,uint32(l0)+44)=uint8(y)
am= *_i32(a,uint32(l0)+16)
if am==y{goto Z
}
an= *_i32(a,uint32(l0)+20)
if uint32(d)<uint32(an+b){goto aa
}
ap=an<<2
if ap!=0{goto ab
}
ac:bn= *_i32(a,uint32(l0)+12)
bo= *_i32(a,uint32(l0)+20)
aq=bn+bo
*_i32(a,uint32(l0)+12)=aq
g=aq
goto a
Z:return 1
aa:ao=1
*_u8(a,uint32(l0)+33)=uint8(ao)
*_i32(a,uint32(l1))=c+ao
return 15
ab:bm= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bm+b<<2,am,ap)
goto ac
Y:z=0
*_i32(a,uint32(l0)+40)=z
*_u8(a,uint32(l0)+44)=uint8(z)
as= *_i32(a,uint32(l0)+16)
if as==z{goto ad
}
at= *_i32(a,uint32(l0)+20)
if uint32(d)<uint32(at+b){goto ae
}
av=at<<2
if av!=0{goto af
}
ag:bq= *_i32(a,uint32(l0)+12)
br= *_i32(a,uint32(l0)+20)
aw=bq+br
*_i32(a,uint32(l0)+12)=aw
g=aw
goto a
ad:return 1
ae:au=1
*_u8(a,uint32(l0)+33)=uint8(au)
*_i32(a,uint32(l1))=c+au
return 15
af:bp= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bp+b<<2,as,av)
goto ag
M: *_i32(a,uint32(l0)+24)=f&7
if l2==e{goto ah
}
switch f-240{case 0:goto ai
default:aR=3
goto g
case 4:goto aj
}
ah:switch f-240{case 0:ax=144
ay=191
goto i
default:case 4:goto ak
}
al: *_i32(a,uint32(l1))=c+1
az=14
*_i32(a,uint32(l0)+36)=az
*_i32(a,uint32(l0)+40)=3
return az
i: *_u8(a,uint32(l0)+45)=uint8(ay)
*_u8(a,uint32(l0)+44)=uint8(ax)
goto al
ak:ax=128
ay=143
goto i
j:aM=2
o=aM
p=c+aM
goto b
aj:aG=int32(*_i8(a,uint32(e)))
if-112<=aG{goto am
}
*_i32(a,uint32(l0)+24)=aG&15|256
goto j
ai:aA=int32(*_u8(a,uint32(e)))
if!(uint32((aA- -64)&255)<=207){*_i32(a,uint32(l0)+24)=aA&63
goto j
}
A=0
*_i32(a,uint32(l0)+40)=A
*_u8(a,uint32(l0)+44)=uint8(A)
aB= *_i32(a,uint32(l0)+16)
if aB==A{goto an
}
aC= *_i32(a,uint32(l0)+20)
if uint32(d)<uint32(aC+b){goto ao
}
aE=aC<<2
if aE!=0{goto ap
}
aq:bt= *_i32(a,uint32(l0)+12)
bu= *_i32(a,uint32(l0)+20)
aF=bt+bu
*_i32(a,uint32(l0)+12)=aF
g=aF
goto a
an:return 1
ao:aD=1
*_u8(a,uint32(l0)+33)=uint8(aD)
*_i32(a,uint32(l1))=c+aD
return 15
ap:bs= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bs+b<<2,aB,aE)
goto aq
am:B=0
*_i32(a,uint32(l0)+40)=B
*_u8(a,uint32(l0)+44)=uint8(B)
aH= *_i32(a,uint32(l0)+16)
if aH==B{goto ar
}
aI= *_i32(a,uint32(l0)+20)
if uint32(d)<uint32(aI+b){goto as
}
aK=aI<<2
if aK!=0{goto at
}
au:bw= *_i32(a,uint32(l0)+12)
bx= *_i32(a,uint32(l0)+20)
aL=bw+bx
*_i32(a,uint32(l0)+12)=aL
g=aL
goto a
ar:return 1
as:aJ=1
*_u8(a,uint32(l0)+33)=uint8(aJ)
*_i32(a,uint32(l1))=c+aJ
return 15
at:bv= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bv+b<<2,aH,aK)
goto au
N:return 1
O:by= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,by+b<<2,aN,aP)
goto P
r: *_i32(a,uint32(l1))=h
aT=14
*_i32(a,uint32(l0)+36)=aT
*_i32(a,uint32(l0)+40)=s
return aT
s:aV=0
*_i32(a,uint32(l0)+40)=aV
aW= *_i32(a,uint32(l0)+16)
if aW==aV{goto av
}
aX= *_i32(a,uint32(l0)+20)
if uint32(ab)<uint32(aX+n){goto aw
}
aY=aX<<2
if aY!=0{goto ax
}
ay:bD= *_i32(a,uint32(l0)+12)
bE= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=bD+bE
a2=s
a3=h
goto t
av:return 1
aw:bB=1
*_u8(a,uint32(l0)+33)=uint8(bB)
*_i32(a,uint32(l1))=h
return 15
ax:bC= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bC+n<<2,aW,aY)
goto ay
}
func Fn6164(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,ds,f,dt,du,c,dv,dw,dx,dy,dz,dA,dB,e,a8,p int32
var a9,dC,u,dD,dE,ba,bb,dF,b,d,dG,bc,A,bd,dH,be int32
var bf,dI,j,bg,bh,bi,B,C,bj,dJ,bk,dK,bl,D,bm,E int32
var bn,dL,dM,F,bo,bp,G,H,bq,dN,br,dO,bs,I,bt,J int32
var dP,K,bu,bv,L,N,bw,dQ,bx,dR,by,O,bz,P,Q,bA int32
var bB,bC,R,S,bD,dS,bE,dT,bF,T,bG,U,bH,dU,bI,bJ int32
var bK,bL,V,W,bM,dV,bN,dW,bO,X,bP,Y,bQ,dX,dY,Z int32
var bR,bS,aa,ab,bT,dZ,bU,d0,bV,ac,bW,ad,bX,v,bY,ae int32
var af,bZ,d1,b0,d2,b1,ag,b2,ah,ai,aj,b3,b4,b5,ak,al int32
var b6,d3,b7,d4,b8,am,b9,an,ca,d5,cb,cc,cd,ce,ao,ap int32
var cf,d6,cg,d7,ch,aq,ci,ar,cj,d8,ck,d9,cl,cm,as,at int32
var cn,ea,co,eb,cp,au,cq,av,aw,cr,ec,cs,ct,ax,ay,cu int32
var ed,cv,ee,cw,az,cx,aA,cy,ef,eg,q,cz,cA,aB,aC,cB int32
var eh,cC,ei,cD,aD,cE,aE,aF,cF,cG,cH,aG,aH,cI,ej,cJ int32
var ek,cK,aI,cL,aJ,cM,el,aK,aL,cN,cO,aM,aN,cP,em,cQ int32
var en,cR,aO,cS,aP,cT,eo,cU,cV,cW,cX,aQ,aR,cY,ep,cZ int32
var eq,c0,aS,c1,aT,c2,er,es,c3,c4,c5,aU,aV,c6,et,c7 int32
var eu,c8,aW,c9,aX,h,ev,ew,da,db,r,ex,s,ey,ez,eA int32
var eB,i,eC,dc,eD,dd,eE,de,eF,eG,eH,eI,eJ,aY,aZ,a0 int32
var a1,eK,g,k,w,eL,df,eM,dg,eN,eO,eP,dh,a2,eQ,eR int32
var eS,eT,di,eU,eV,eW,x,eX,dj,dk,a3,l,a4,t,dl,a5 int32
var dm,dn,y,z,do,dp,eY,eZ,e0,a6,e1,e2,n,e3,e4,dq int32
var e5,a7,e6,dr,e7 int32
_,_=dw,eV
o=0
ds=m.G0
f=ds-16
m.G0=f
*_i32(a,uint32(f)+8)=o
dt=int32(*_u8(a,uint32(l0)+24))
if dt==8{goto H
}
I:dv= *(*int32)(unsafe.Add(a,_consts[8]))
dw=Fn11970(m,dv,8421528,0)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
J: *_i32(a,uint32(l1)+8)=2
c:m.G0=f+16
return
K:dB=m.G0
e=dB-32
m.G0=e
a8=0
*_i32(a,uint32(e)+24)=a8
*_i64(a,uint32(e)+16)=0
p= *_i32(a,uint32(l0)+28)
if p==a8{goto L
}
u=l0+48
dD=int32(*_u8(a,uint32(l0)+56))
if dD==6{goto M
}
ba=1
bb=Fn11520(m,u,ba)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if bb!=0{b=bb
goto i
}
aY=u
aZ=9
a0=ba
a1=4
j:Fn11503(m,aZ,a0,0,a1,aY)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
g= -1
b:m.G0=e+32
if g== -1{goto N
}
k= *_i32(a,uint32(f)+4)
w= *_i32(a,uint32(f))
eL=int32(*_u8(a,uint32(c)+148))
if eL&2!=0{goto O
}
eQ=Fn6489(m,c,w,k)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
if 0<=eQ{goto k
}
Fn11415(m,w)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
P:dy=Fn6590(m,c)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
if 0<=dy{goto K
}
Fn6055(m,c)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
goto J
H:du= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(du-8))
if c!=0{goto P
}
goto I
a:return
L:a9=1
Fn11502(m,a9,-1)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
aY=o
aZ=a9
a0=o
a1=o
goto j
i:d=p-1
dG=int32(*_u8(a,uint32(l0)+27))
if dG&8!=0{goto Q
}
if d<=0{goto l
}
A=l0+72
bd=d
R:dH=int32(*_u8(a,uint32(A)))
if dH==6{goto S
}
bf=0
Fn10898(m,bf,2,8487502,bf)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
g= -1
goto b
M:dE= *_i32(a,uint32(u))
b=dE
goto i
Q:if d!=0{goto T
}
bc=1
U:aY=u
aZ=10
a0=bc
a1=o
goto j
T:bc=p
goto U
l:j=l0- -64
bg= *_i32(a,uint32(b)+16)
if bg==6{goto V
}
F=bg
W:if F==4{goto X
}
K=F
Y:if K==5{goto Z
}
Z=K
aa:if Z!=4{q=Z
goto f
}
bR=b+20
bS=9261199
if bR==bS{goto ab
}
aa=bR
ab=bS
bT=4
ac:dZ=int32(*_u8(a,uint32(aa)))
bU=int32(*_u8(a,uint32(dZ)+uint32(_consts[9])))
d0=int32(*_u8(a,uint32(ab)))
bV=int32(*_u8(a,uint32(d0)+uint32(_consts[9])))
if bU==bV{goto ad
}
ad=bU-bV
m:if ad==0{goto d
}
bX= *_i32(a,uint32(b)+16)
if bX!=4{q=bX
goto f
}
v=b+20
bY=9183177
if v==bY{goto ae
}
ae=v
af=bY
bZ=4
af:d1=int32(*_u8(a,uint32(ae)))
b0=int32(*_u8(a,uint32(d1)+uint32(_consts[9])))
d2=int32(*_u8(a,uint32(af)))
b1=int32(*_u8(a,uint32(d2)+uint32(_consts[9])))
if b0==b1{goto ag
}
ah=b0-b1
n:if ah==0{goto ah
}
cl= *_i32(a,uint32(b)+16)
if cl!=4{q=cl
goto f
}
cm=9319497
if v==cm{goto ai
}
as=v
at=cm
cn=4
aj:ea=int32(*_u8(a,uint32(as)))
co=int32(*_u8(a,uint32(ea)+uint32(_consts[9])))
eb=int32(*_u8(a,uint32(at)))
cp=int32(*_u8(a,uint32(eb)+uint32(_consts[9])))
if co==cp{goto ak
}
av=co-cp
o:if av==0{goto al
}
eg= *_i32(a,uint32(b)+16)
q=eg
f:if q==7{goto am
}
c3=q
an:if c3!=5{goto p
}
c4=b+20
c5=9207394
if c4==c5{goto ao
}
aU=c4
aV=c5
c6=5
ap:et=int32(*_u8(a,uint32(aU)))
c7=int32(*_u8(a,uint32(et)+uint32(_consts[9])))
eu=int32(*_u8(a,uint32(aV)))
c8=int32(*_u8(a,uint32(eu)+uint32(_consts[9])))
if c7==c8{goto aq
}
aX=c7-c8
q:if aX!=0{goto p
}
h= -559038241
e: *_i32(a,uint32(f+8))=h
d:Fn6483(m,e+16,p,9245591,8)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
Fn6524(m,e+16,b)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
if d<=0{goto r
}
if d!=0{goto ar
}
da=0
as:db=d
r=da
at:ex=int32(*_u8(a,uint32(r+8)))
if ex==6{goto au
}
eA=Fn13655(m,r)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
i=eA
s:Fn6524(m,e+16,i)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
dc= *_i32(a,uint32(i)+4)
if dc&64!=0{goto g
}
eD= *_i32(a,uint32(i))
dd=eD-1
*_i32(a,uint32(i))=dd
if dd!=0{goto g
}
if dc&128!=0{goto av
}
Fn11415(m,i)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
g:de=db-1
if de!=0{db=de
r=r+16
goto at
}
r:eH= *_i32(a,uint32(e)+16)
*_i32(a,uint32(f))=eH
eI= *_i32(a,uint32(e)+20)
*_i32(a,uint32(f+4))=eI
g=0
goto b
S:be=bd-1
if be!=0{A=A+16
bd=be
goto R
}
goto l
p: *_i32(a,uint32(e))=b+20
Fn10898(m,0,2,9566127,e)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
g= -1
goto b
aw:Fn6483(m,e+16,p,9245591,8)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
Fn6524(m,e+16,b)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
goto r
V:bh=b+20
bi=9291830
if bh==bi{goto ax
}
B=bh
C=bi
bj=6
ay:dJ=int32(*_u8(a,uint32(B)))
bk=int32(*_u8(a,uint32(dJ)+uint32(_consts[9])))
dK=int32(*_u8(a,uint32(C)))
bl=int32(*_u8(a,uint32(dK)+uint32(_consts[9])))
if bk==bl{goto az
}
E=bk-bl
t:if E==0{goto aA
}
dM= *_i32(a,uint32(b)+16)
F=dM
goto W
ax:E=0
goto t
aB:E=0
goto t
az:D=1
bm=bj-D
if bm!=0{B=B+D
C=C+D
bj=bm
goto ay
}
goto aB
aA:if 0<d{goto d
}
bn=0
Fn10898(m,bn,2,9050734,bn)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
g= -1
goto b
X:bo=b+20
bp=9238411
if bo==bp{goto aC
}
G=bo
H=bp
bq=4
aD:dN=int32(*_u8(a,uint32(G)))
br=int32(*_u8(a,uint32(dN)+uint32(_consts[9])))
dO=int32(*_u8(a,uint32(H)))
bs=int32(*_u8(a,uint32(dO)+uint32(_consts[9])))
if br==bs{goto aE
}
J=br-bs
u:if J==0{goto aF
}
dP= *_i32(a,uint32(b)+16)
K=dP
goto Y
aC:J=0
goto u
aG:J=0
goto u
aE:I=1
bt=bq-I
if bt!=0{G=G+I
H=H+I
bq=bt
goto aD
}
goto aG
aF:h= -559038242
goto e
Z:bu=b+20
bv=9274479
if bu==bv{goto aH
}
L=bu
N=bv
bw=5
aI:dQ=int32(*_u8(a,uint32(L)))
bx=int32(*_u8(a,uint32(dQ)+uint32(_consts[9])))
dR=int32(*_u8(a,uint32(N)))
by=int32(*_u8(a,uint32(dR)+uint32(_consts[9])))
if bx==by{goto aJ
}
P=bx-by
v:if P==0{goto aK
}
dY= *_i32(a,uint32(b)+16)
Z=dY
goto aa
aH:P=0
goto v
aL:P=0
goto v
aJ:O=1
bz=bw-O
if bz!=0{L=L+O
N=N+O
bw=bz
goto aI
}
goto aL
aK:if d<=0{goto aw
}
Q= *_i32(a,uint32(j))
bA= *_i32(a,uint32(Q)+16)
if bA==4{goto aM
}
bI=Q
bJ=bA
aN:if bJ==5{goto aO
}
aP:bQ=0
Fn10898(m,bQ,2,8487502,bQ)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
g= -1
goto b
aM:bB=Q+20
bC=9321441
if bB==bC{goto aQ
}
R=bB
S=bC
bD=4
aR:dS=int32(*_u8(a,uint32(R)))
bE=int32(*_u8(a,uint32(dS)+uint32(_consts[9])))
dT=int32(*_u8(a,uint32(S)))
bF=int32(*_u8(a,uint32(dT)+uint32(_consts[9])))
if bE==bF{goto aS
}
U=bE-bF
w:if U==0{goto d
}
bH= *_i32(a,uint32(j))
dU= *_i32(a,uint32(bH)+16)
bI=bH
bJ=dU
goto aN
aQ:U=0
goto w
aT:U=0
goto w
aS:T=1
bG=bD-T
if bG!=0{R=R+T
S=S+T
bD=bG
goto aR
}
goto aT
aO:bK=bI+20
bL=9321440
if bK==bL{goto aU
}
V=bK
W=bL
bM=5
aV:dV=int32(*_u8(a,uint32(V)))
bN=int32(*_u8(a,uint32(dV)+uint32(_consts[9])))
dW=int32(*_u8(a,uint32(W)))
bO=int32(*_u8(a,uint32(dW)+uint32(_consts[9])))
if bN==bO{goto aW
}
Y=bN-bO
x:if Y==0{goto d
}
goto aP
aU:Y=0
goto x
aX:Y=0
goto x
aW:X=1
bP=bM-X
if bP!=0{V=V+X
W=W+X
bM=bP
goto aV
}
goto aX
ab:ad=0
goto m
aY:ad=0
goto m
ad:ac=1
bW=bT-ac
if bW!=0{aa=aa+ac
ab=ab+ac
bT=bW
goto ac
}
goto aY
ae:ah=0
goto n
aZ:ah=0
goto n
ag:ag=1
b2=bZ-ag
if b2!=0{ae=ae+ag
af=af+ag
bZ=b2
goto af
}
goto aZ
ah:ai= -559038241
if d<=0{h=ai
goto e
}
aj= *_i32(a,uint32(j))
b3= *_i32(a,uint32(aj)+16)
if b3==11{goto a0
}
cb=aj
cc=b3
a1:if cc==8{goto a2
}
a3:cj=0
Fn10898(m,cj,2,8487502,cj)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
g= -1
goto b
a4:if d!=1{h=ai
goto e
}
ck=0
Fn10898(m,ck,2,9050734,ck)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
g= -1
goto b
a0:b4=aj+20
b5=9300905
if b4==b5{goto a5
}
ak=b4
al=b5
b6=11
a6:d3=int32(*_u8(a,uint32(ak)))
b7=int32(*_u8(a,uint32(d3)+uint32(_consts[9])))
d4=int32(*_u8(a,uint32(al)))
b8=int32(*_u8(a,uint32(d4)+uint32(_consts[9])))
if b7==b8{goto a7
}
an=b7-b8
y:if an==0{goto a4
}
ca= *_i32(a,uint32(j))
d5= *_i32(a,uint32(ca)+16)
cb=ca
cc=d5
goto a1
a5:an=0
goto y
a8:an=0
goto y
a7:am=1
b9=b6-am
if b9!=0{ak=ak+am
al=al+am
b6=b9
goto a6
}
goto a8
a2:cd=cb+20
ce=9307433
if cd==ce{goto a9
}
ao=cd
ap=ce
cf=8
ba:d6=int32(*_u8(a,uint32(ao)))
cg=int32(*_u8(a,uint32(d6)+uint32(_consts[9])))
d7=int32(*_u8(a,uint32(ap)))
ch=int32(*_u8(a,uint32(d7)+uint32(_consts[9])))
if cg==ch{goto bb
}
ar=cg-ch
z:if ar==0{h=ai
goto e
}
goto a3
a9:ar=0
goto z
bc:ar=0
goto z
bb:aq=1
ci=cf-aq
if ci!=0{ao=ao+aq
ap=ap+aq
cf=ci
goto ba
}
goto bc
ai:av=0
goto o
bd:av=0
goto o
ak:au=1
cq=cn-au
if cq!=0{as=as+au
at=at+au
cn=cq
goto aj
}
goto bd
al:if 0<d{goto be
}
bf:cy=0
Fn10898(m,cy,2,9050734,cy)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
g= -1
goto b
be:aw= -559038242
cr= *_i32(a,uint32(j))
ec= *_i32(a,uint32(cr)+16)
if ec!=7{h=aw
goto e
}
cs=cr+20
ct=9308953
if cs==ct{goto bg
}
ax=cs
ay=ct
cu=7
bh:ed=int32(*_u8(a,uint32(ax)))
cv=int32(*_u8(a,uint32(ed)+uint32(_consts[9])))
ee=int32(*_u8(a,uint32(ay)))
cw=int32(*_u8(a,uint32(ee)+uint32(_consts[9])))
if cv==cw{goto bi
}
aA=cv-cw
A:if d!=1{h=aw
goto e
}
if aA!=0{h=aw
goto e
}
goto bf
bg:aA=0
goto A
bj:aA=0
goto A
bi:az=1
cx=cu-az
if cx!=0{ax=ax+az
ay=ay+az
cu=cx
goto bh
}
goto bj
am:cz=b+20
cA=9295365
if cz==cA{goto bk
}
aB=cz
aC=cA
cB=7
bl:eh=int32(*_u8(a,uint32(aB)))
cC=int32(*_u8(a,uint32(eh)+uint32(_consts[9])))
ei=int32(*_u8(a,uint32(aC)))
cD=int32(*_u8(a,uint32(ei)+uint32(_consts[9])))
if cC==cD{goto bm
}
aE=cC-cD
B:if aE==0{goto bn
}
es= *_i32(a,uint32(b)+16)
c3=es
goto an
bk:aE=0
goto B
bo:aE=0
goto B
bm:aD=1
cE=cB-aD
if cE!=0{aB=aB+aD
aC=aC+aD
cB=cE
goto bl
}
goto bo
bn:if d<=0{goto C
}
if d==1{goto d
}
aF= *_i32(a,uint32(l0)+80)
cF= *_i32(a,uint32(aF)+16)
if cF==5{goto bp
}
aK=aF
aL=cF
bq:if aL==6{goto br
}
cU=aK
cV=aL
bs:if cV!=7{goto C
}
cW=cU+20
cX=9308953
if cW==cX{goto bt
}
aQ=cW
aR=cX
cY=7
bu:ep=int32(*_u8(a,uint32(aQ)))
cZ=int32(*_u8(a,uint32(ep)+uint32(_consts[9])))
eq=int32(*_u8(a,uint32(aR)))
c0=int32(*_u8(a,uint32(eq)+uint32(_consts[9])))
if cZ==c0{goto bv
}
aT=cZ-c0
D:if aT==0{goto d
}
C:c2=0
Fn10898(m,c2,2,8487502,c2)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
g= -1
goto b
bp:cG=aF+20
cH=9274479
if cG==cH{goto bw
}
aG=cG
aH=cH
cI=5
bx:ej=int32(*_u8(a,uint32(aG)))
cJ=int32(*_u8(a,uint32(ej)+uint32(_consts[9])))
ek=int32(*_u8(a,uint32(aH)))
cK=int32(*_u8(a,uint32(ek)+uint32(_consts[9])))
if cJ==cK{goto by
}
aJ=cJ-cK
E:if aJ==0{goto d
}
cM= *_i32(a,uint32(l0)+80)
el= *_i32(a,uint32(cM)+16)
aK=cM
aL=el
goto bq
bw:aJ=0
goto E
bz:aJ=0
goto E
by:aI=1
cL=cI-aI
if cL!=0{aG=aG+aI
aH=aH+aI
cI=cL
goto bx
}
goto bz
br:cN=aK+20
cO=9311834
if cN==cO{goto bA
}
aM=cN
aN=cO
cP=6
bB:em=int32(*_u8(a,uint32(aM)))
cQ=int32(*_u8(a,uint32(em)+uint32(_consts[9])))
en=int32(*_u8(a,uint32(aN)))
cR=int32(*_u8(a,uint32(en)+uint32(_consts[9])))
if cQ==cR{goto bC
}
aP=cQ-cR
F:if aP==0{goto d
}
cT= *_i32(a,uint32(l0)+80)
eo= *_i32(a,uint32(cT)+16)
cU=cT
cV=eo
goto bs
bA:aP=0
goto F
bD:aP=0
goto F
bC:aO=1
cS=cP-aO
if cS!=0{aM=aM+aO
aN=aN+aO
cP=cS
goto bB
}
goto bD
bt:aT=0
goto D
bE:aT=0
goto D
bv:aS=1
c1=cY-aS
if c1!=0{aQ=aQ+aS
aR=aR+aS
cY=c1
goto bu
}
goto bE
ao:aX=0
goto q
bF:aX=0
goto q
aq:aW=1
c9=c6-aW
if c9!=0{aU=aU+aW
aV=aV+aW
c6=c9
goto ap
}
goto bF
ar:da=j
goto as
au:s= *_i32(a,uint32(r))
ey=int32(*_u8(a,uint32(s)+4))
if ey&64!=0{i=s
goto s
}
ez= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ez+1
i=s
goto s
av:Fn38023(m,i)
a=m.M
goto g
N: *_i32(a,uint32(l1)+8)=2
goto c
k:Fn11415(m,w)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
di=int32(*_u16(a,uint32(c)+148))
if di==0{goto bG
}
if di&2!=0{goto G
}
x=Fn6501(m,c,f+12)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
if x!=0{goto bH
}
bI: *_i32(a,uint32(l1)+8)=2
goto c
O:df= *_i32(a,uint32(c)+164)
if df!=0{goto bJ
}
bK:Fn13748(m,c+164,k)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
eO= *_i32(a,uint32(c)+164)
eP= *_i32(a,uint32(c)+168)
dh=eO
a2=eP
bL:if k!=0{goto bM
}
bN: *_i32(a,uint32(c)+168)=k+a2
goto k
bJ:eM= *_i32(a,uint32(c)+172)
dg= *_i32(a,uint32(c)+168)
if uint32(k)<uint32(eM-dg){dh=df
a2=dg
goto bL
}
goto bK
bM:base.MemoryCopy(m,dh+a2,w,k)
goto bN
bG:eU= *_i32(a,uint32(f)+8)
eV=Fn6563(m,l0,l1,c,0,eU)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
goto c
G:e0= *_i32(a,uint32(f)+8)
a6=Fn6595(m,c)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
*_i32(a,uint32(a6)+8)=e0
*_i32(a,uint32(a6))=4597
e2=int32(*_u8(a,uint32(c)+200))
*_u8(a,uint32(a6)+4)=uint8(e2)
n= *_i32(a,uint32(l0)+16)
e3=int32(*_u8(a,uint32(l0)+24))
if e3!=10{goto bO
}
a7= *_i32(a,uint32(n)+8)
e6= *_i32(a,uint32(n)+12)
dr= *_i32(a,uint32(n)+16)
*_i32(a,uint32(l1)+8)=dr
*_i32(a,uint32(l1)+4)=e6
*_i32(a,uint32(l1))=a7
if dr&65280==0{goto c
}
e7= *_i32(a,uint32(a7))
*_i32(a,uint32(a7))=e7+1
goto c
bH:dj=9314852
dk=int32(*_u8(a,uint32(x)))
if dk==0{goto bP
}
a3=x+1
l=dj
a4=6
t=dk
bQ:dl=int32(*_u8(a,uint32(l)))
if t!=dl{y=l
z=t
goto h
}
if dl==0{y=l
z=t
goto h
}
if a4==0{y=l
z=t
goto h
}
a5=1
dm=l+a5
dn=int32(*_u8(a,uint32(a3)))
if dn!=0{a3=a3+a5
l=dm
a4=a4-a5
t=dn
goto bQ
}
y=dm
z=0
h:do=y
dp=z
bR:eY=int32(*_u8(a,uint32(do)))
Fn11415(m,x)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
if dp-eY==0{goto G
}
goto bI
bP:do=dj
dp=0
goto bR
bO:e4= *_i32(a,uint32(l0)+20)
dq= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=dq
*_i32(a,uint32(l1)+4)=e4
*_i32(a,uint32(l1))=n
if dq&65280==0{goto c
}
e5= *_i32(a,uint32(n))
*_i32(a,uint32(n))=e5+1
goto c
}
func Fn9175(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var bG,dO,d,bH,bI,aC,j,aD,k,aE,dP,dQ,aF,bJ,bK,bL int32
var U,V,dR,dS,dT,bM,b,bN,bO,aG,l,aH,n,aI,dU,dV int32
var aJ,bP,bQ,bR,W,X,dW,dX,dY,bS,bT,aK,o,aL,p,aM int32
var dZ,d0,aN,bU,bV,bW,Y,Z,d1,d2,d3,bX,d4,d5,d6,d7 int32
var bY,d8,d9,bZ,aO,b0,aP,C,D,aQ,ea,eb,b1,b2,b3,aa int32
var ab,ec,ed,ee,ef,eg,ac,ad,eh,b4,ei,b5,b6,aR,ej,ek int32
var b7,aS,b8,aT,E,F,aU,el,em,b9,ca,cb,ae,af,en,eo int32
var ep,cc,eq,er,cd,aV,ce,aW,G,H,aX,es,et,cf,cg,ch int32
var ag,ah,eu,ev,ew,ex,ci,ey,aY,ez,aZ,eA,eB,eC,cj,eD int32
var eE,eF,ck,a0,cl,a1,I,J,a2,eG,eH,cm,cn,co,ai,aj int32
var eI,eJ,eK,eL,cp,eM,a3,eN,eO,eP,eQ,eR,cq,a4,cr,a5 int32
var K,L,a6,eS,eT,cs,ct,cu,ak,al,eU,eV,eW,a7,eX,eY int32
var eZ,cv,e0,cw,a8,cx,a9,N,O,ba,e1,e2,cy,cz,cA,am int32
var an,e3,e4,e5,bb,e6,e7,e8,cB,e9,cC,cD,bc,q,bd,r int32
var be,fa,fb,bf,cE,cF,cG,ao,ap,fc,fd,fe,ff,fg,fh,fi int32
var fj,cH,fk,cI,fl,fm,fn,cJ,fo,bg,cK,cL,cM,cN,fp,fq int32
var fr,fs,cO,cP,bh,s,bi,t,bj,ft,fu,bk,cQ,cR,cS,aq int32
var ar,fv,fw,fx,cT,cU,fy,cV,cW,cX,fz,cY,bl,cZ,c0,fA int32
var c1,c2,c3,fB,c4,c5,c6,fC,c7,bm,c8,fD,u,fE,bn,bo int32
var fF,fG,i,fH,fI,fJ,c9,da,as,db,bp,fK,P,fL,dc,fM int32
var bq,fN,fO,Q,f,dd,de,br,v,bs,w,bt,fP,fQ,bu,df int32
var dg,dh,at,au,fR,fS,fT,fU,fV,di,dj,bv,x,bw,y,bx int32
var fW,fX,by,dk,dl,dm,av,aw,fY,fZ,f0,f1,f2,f3,f4,bz int32
var dn,ax,bA,f5,R,f6,do,f7,bB,f8,f9,S,ga,gb,gc,gd int32
var ge,gf,dp,gg,gh,gi,dq,gj,z,dr,ds,gk,g,e,dt,gl int32
var gm,gn,bC,gp,T,gq,du,gr,gs,gt,dv,ay,dw,A,gu,h int32
var bD,dx,B,gv,gw,gx,dy,az,dz,dA,dB,gy,gz,dC,bE,dD int32
var gA,aA,gB,dE,dF,dG,dH,dI,bF,gC,gD,gE,dJ,dK,gF,gG int32
var c int32
var dL,dM,aB,dN int64
_,_,_,_,_,_,_=eA,eZ,e8,ge,gh,gB,gG
bG=0
dO=m.G0
d=dO-176
m.G0=d
*_i32(a,uint32(d)+172)=bG
bH=9439232
bI=int32(*_u8(a,uint32(l1)))
if bI!=0{goto N
}
bL=bH
O:U=bL
V=0
f:dR=Fn37838(m,V)
a=m.M
dS=int32(*_u8(a,uint32(U)))
dT=Fn37838(m,dS)
a=m.M
if dR-dT!=0{goto P
}
bM=6
Q:b=l1+bM
bN=8690847
bO=int32(*_u8(a,uint32(b)))
if bO!=0{goto R
}
bR=bN
S:W=bR
X=0
g:dW=Fn37838(m,X)
a=m.M
dX=int32(*_u8(a,uint32(W)))
dY=Fn37838(m,dX)
a=m.M
if dW-dY==0{goto T
}
bZ=8402641
aO=0
b0=int32(*_u8(a,uint32(b)))
if b0==aO{aa=bZ
ab=aO
goto h
}
aP=b+1
C=bZ
D=b0
U:aQ=int32(*_u8(a,uint32(C)))
if aQ==0{goto V
}
if D==aQ{goto v
}
ea=Fn37838(m,D)
a=m.M
eb=Fn37838(m,aQ)
a=m.M
if ea==eb{goto v
}
aa=C
ab=D
h:ec=Fn37838(m,ab)
a=m.M
ed=int32(*_u8(a,uint32(aa)))
ee=Fn37838(m,ed)
a=m.M
if ec-ee==0{goto W
}
b7=8452211
aS=0
b8=int32(*_u8(a,uint32(b)))
if b8==aS{ae=b7
af=aS
goto i
}
aT=b+1
E=b7
F=b8
X:aU=int32(*_u8(a,uint32(E)))
if aU==0{goto Y
}
if F==aU{goto w
}
el=Fn37838(m,F)
a=m.M
em=Fn37838(m,aU)
a=m.M
if el==em{goto w
}
ae=E
af=F
i:en=Fn37838(m,af)
a=m.M
eo=int32(*_u8(a,uint32(ae)))
ep=Fn37838(m,eo)
a=m.M
if en-ep==0{goto Z
}
cd=8452663
aV=0
ce=int32(*_u8(a,uint32(b)))
if ce==aV{ag=cd
ah=aV
goto j
}
aW=b+1
G=cd
H=ce
aa:aX=int32(*_u8(a,uint32(G)))
if aX==0{goto ab
}
if H==aX{goto x
}
es=Fn37838(m,H)
a=m.M
et=Fn37838(m,aX)
a=m.M
if es==et{goto x
}
ag=G
ah=H
j:eu=Fn37838(m,ah)
a=m.M
ev=int32(*_u8(a,uint32(ag)))
ew=Fn37838(m,ev)
a=m.M
if eu-ew==0{goto ac
}
ck=8748159
a0=0
cl=int32(*_u8(a,uint32(b)))
if cl==a0{ai=ck
aj=a0
goto k
}
a1=b+1
I=ck
J=cl
ad:a2=int32(*_u8(a,uint32(I)))
if a2==0{goto ae
}
if J==a2{goto y
}
eG=Fn37838(m,J)
a=m.M
eH=Fn37838(m,a2)
a=m.M
if eG==eH{goto y
}
ai=I
aj=J
k:eI=Fn37838(m,aj)
a=m.M
eJ=int32(*_u8(a,uint32(ai)))
eK=Fn37838(m,eJ)
a=m.M
if eI-eK==0{goto af
}
cq=8453718
a4=0
cr=int32(*_u8(a,uint32(b)))
if cr==a4{ak=cq
al=a4
goto l
}
a5=b+1
K=cq
L=cr
ag:a6=int32(*_u8(a,uint32(K)))
if a6==0{goto ah
}
if L==a6{goto z
}
eS=Fn37838(m,L)
a=m.M
eT=Fn37838(m,a6)
a=m.M
if eS==eT{goto z
}
ak=K
al=L
l:eU=Fn37838(m,al)
a=m.M
eV=int32(*_u8(a,uint32(ak)))
eW=Fn37838(m,eV)
a=m.M
if eU-eW==0{goto ai
}
cw=8636954
a8=0
cx=int32(*_u8(a,uint32(b)))
if cx==a8{am=cw
an=a8
goto m
}
a9=b+1
N=cw
O=cx
aj:ba=int32(*_u8(a,uint32(N)))
if ba==0{goto ak
}
if O==ba{goto A
}
e1=Fn37838(m,O)
a=m.M
e2=Fn37838(m,ba)
a=m.M
if e1==e2{goto A
}
am=N
an=O
m:e3=Fn37838(m,an)
a=m.M
e4=int32(*_u8(a,uint32(am)))
e5=Fn37838(m,e4)
a=m.M
if e3-e5==0{goto al
}
cC=9437566
cD=int32(*_u8(a,uint32(b)))
if cD!=0{goto am
}
cG=cC
an:ao=cG
ap=0
n:fc=Fn37838(m,ap)
a=m.M
fd=int32(*_u8(a,uint32(ao)))
fe=Fn37838(m,fd)
a=m.M
if fc-fe==0{goto ao
}
cO=9437209
cP=int32(*_u8(a,uint32(b)))
if cP!=0{goto ap
}
cS=cO
aq:aq=cS
ar=0
o:fv=Fn37838(m,ar)
a=m.M
fw=int32(*_u8(a,uint32(aq)))
fx=Fn37838(m,fw)
a=m.M
if fv-fx==0{goto ar
}
dq=0
Fn11192(m,l0,l5,l3,2,1,61,9070400,dq)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
c=dq
b:m.G0=d+176
return c
N:aC=l1+1
j=bH
aD=5
k=bI
as:aE=int32(*_u8(a,uint32(j)))
if aE==0{U=j
V=k
goto f
}
if aD==0{U=j
V=k
goto f
}
if k!=aE{goto at
}
au:aF=1
bJ=j+aF
bK=int32(*_u8(a,uint32(aC)))
if bK!=0{aC=aC+aF
j=bJ
aD=aD-aF
k=bK
goto as
}
bL=bJ
goto O
at:dP=Fn37838(m,k)
a=m.M
dQ=Fn37838(m,aE)
a=m.M
if dP!=dQ{U=j
V=k
goto f
}
goto au
P:bM=bG
goto Q
R:aG=b+1
l=bN
aH=3
n=bO
av:aI=int32(*_u8(a,uint32(l)))
if aI==0{W=l
X=n
goto g
}
if aH==0{W=l
X=n
goto g
}
if n!=aI{goto aw
}
ax:aJ=1
bP=l+aJ
bQ=int32(*_u8(a,uint32(aG)))
if bQ!=0{aG=aG+aJ
l=bP
aH=aH-aJ
n=bQ
goto av
}
bR=bP
goto S
aw:dU=Fn37838(m,n)
a=m.M
dV=Fn37838(m,aI)
a=m.M
if dU!=dV{W=l
X=n
goto g
}
goto ax
T:bS=9360516
bT=int32(*_u8(a,uint32(b+4)))
if bT!=0{goto ay
}
bW=bS
az:Y=bW
Z=0
p:d1=Fn37838(m,Z)
a=m.M
d2=int32(*_u8(a,uint32(Y)))
d3=Fn37838(m,d2)
a=m.M
if d1-d3!=0{dM=2097152
goto B
}
bX=0
dL=Fn37979(m,b+15,bX,10)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if 0<=dL{dM=dL
goto B
}
Fn11511(m,2,9434711,0)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
c=bX
goto b
B:d6=Fn37988(m,l2,97)
a=m.M
if d6!=0{goto aA
}
d7=Fn38002(m,l2,9510917)
a=m.M
bY=base.B2i32(d7==0)
aB:d8=Fn11157(m,bY,base.I32_wrap_i64(dM))
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
c=d8
goto b
ay:aK=b+5
o=bS
aL=10
p=bT
aC:aM=int32(*_u8(a,uint32(o)))
if aM==0{Y=o
Z=p
goto p
}
if aL==0{Y=o
Z=p
goto p
}
if p!=aM{goto aD
}
aE:aN=1
bU=o+aN
bV=int32(*_u8(a,uint32(aK)))
if bV!=0{aK=aK+aN
o=bU
aL=aL-aN
p=bV
goto aC
}
bW=bU
goto az
aD:dZ=Fn37838(m,p)
a=m.M
d0=Fn37838(m,aM)
a=m.M
if dZ!=d0{Y=o
Z=p
goto p
}
goto aE
a:return 0
aA:bY=4
goto aB
aF:aa=b2
ab=aO
goto h
V:aa=C
ab=D
goto h
v:b1=1
b2=C+b1
b3=int32(*_u8(a,uint32(aP)))
if b3!=0{aP=aP+b1
C=b2
D=b3
goto U
}
goto aF
W:ef=Fn37988(m,l2,97)
a=m.M
if ef!=0{goto aG
}
eg=Fn38002(m,l2,9510917)
a=m.M
ac=base.B2i32(eg==0)
aH:ad=Fn11435(m)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
*_i32(a,uint32(ad)+8)=ac
b4=0
*_i32(a,uint32(ad)+4)=b4
ei= *(*int32)(unsafe.Add(a,_consts[10]))
*_i32(a,uint32(ad))=ei
if ac==4{goto aI
}
b5=9140521
aJ:if ac==1{goto aK
}
b6=b5
aL:aR=Fn11205(m,23672860,ad,b4,b6)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek= *_i32(a,uint32(aR)+100)
*_i32(a,uint32(aR)+100)=ek|2
c=aR
goto b
aG:ac=4
goto aH
aI:b5=9140529
goto aJ
aK:b6=9137603
goto aL
aM:ae=ca
af=aS
goto i
Y:ae=E
af=F
goto i
w:b9=1
ca=E+b9
cb=int32(*_u8(a,uint32(aT)))
if cb!=0{aT=aT+b9
E=ca
F=cb
goto X
}
goto aM
Z:cc=0
eq=Fn11205(m,23613308,cc,cc,9136329)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
c=eq
goto b
aN:ag=cg
ah=aV
goto j
ab:ag=G
ah=H
goto j
x:cf=1
cg=G+cf
ch=int32(*_u8(a,uint32(aW)))
if ch!=0{aW=aW+cf
G=cg
H=ch
goto aa
}
goto aN
ac:if l3&128==0{goto C
}
ex=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if ex&1!=0{goto C
}
ci=0
Fn11192(m,l0,l5,l3,2,1,15,8729719,ci)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
c=ci
goto b
C:aY=Fn11470(m,1,16)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
aZ= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(aY))=aZ
if aZ!=0{goto aO
}
eC= *(*int32)(unsafe.Add(a,_consts[13]))
cj=Fn11156(m,eC)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[12]))=cj
*_i32(a,uint32(aY))=cj
aP:eE=Fn11205(m,23613344,aY,0,9137603)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
c=eE
goto b
aO:eA=Fn11225(m,aZ,0,0)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
goto aP
c:c=0
goto b
e:dt=d+24
base.MemoryFill(m,dt,int32(0),int32(144))
gl=Fn14066(m,g,dt)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
if gl!=0{goto q
}
gn= *_i32(a,uint32(d)+48)
if gn&61440!=49152{goto q
}
bC=Fn10950(m,g)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
if bC==0{goto q
}
*_i32(a,uint32(bC))=23673656
c=bC
goto b
d:dr=0
ds=Fn14065(m,z)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
if ds== -1{c=dr
goto b
}
g=ds
e=dr
goto e
aQ:ai=cn
aj=a0
goto k
ae:ai=I
aj=J
goto k
y:cm=1
cn=I+cm
co=int32(*_u8(a,uint32(a1)))
if co!=0{a1=a1+cm
I=cn
J=co
goto ad
}
goto aQ
af:if l3&128==0{goto D
}
eL=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if eL&1!=0{goto D
}
cp=0
Fn11192(m,l0,l5,l3,2,1,15,8729719,cp)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
c=cp
goto b
D:a3=0
eN= *(*int32)(unsafe.Add(a,_consts[14]))
eO=Fn37990(m,eN,8816925)
a=m.M
if eO!=0{z=a3
goto d
}
eP=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if eP!=0{z=a3
goto d
}
eQ=1
*(*uint8)(unsafe.Add(a,_consts[15]))=uint8(eQ)
eR= *(*int32)(unsafe.Add(a,_consts[16]))
g=a3
e=eR
goto e
aR:ak=ct
al=a4
goto l
ah:ak=K
al=L
goto l
z:cs=1
ct=K+cs
cu=int32(*_u8(a,uint32(a5)))
if cu!=0{a5=a5+cs
K=ct
L=cu
goto ag
}
goto aR
ai:a7=1
eX= *(*int32)(unsafe.Add(a,_consts[14]))
eY=Fn37990(m,eX,8816925)
a=m.M
if eY!=0{z=a7
goto d
}
eZ=28010708
cv= *(*int32)(unsafe.Add(a,_consts[17]))
*(*int32)(unsafe.Add(a,_consts[17]))=cv+1
if cv!=0{z=a7
goto d
}
*(*int32)(unsafe.Add(a,_consts[17]))=1
e0= *(*int32)(unsafe.Add(a,_consts[18]))
g=a7
e=e0
goto e
aS:am=cz
an=a8
goto m
ak:am=N
an=O
goto m
A:cy=1
cz=N+cy
cA=int32(*_u8(a,uint32(a9)))
if cA!=0{a9=a9+cy
N=cz
O=cA
goto aj
}
goto aS
al:bb=2
e6= *(*int32)(unsafe.Add(a,_consts[14]))
e7=Fn37990(m,e6,8816925)
a=m.M
if e7!=0{z=bb
goto d
}
e8=28010712
cB= *(*int32)(unsafe.Add(a,_consts[19]))
*(*int32)(unsafe.Add(a,_consts[19]))=cB+1
if cB!=0{z=bb
goto d
}
*(*int32)(unsafe.Add(a,_consts[19]))=1
e9= *(*int32)(unsafe.Add(a,_consts[20]))
g=bb
e=e9
goto e
am:bc=b+1
q=cC
bd=2
r=cD
aT:be=int32(*_u8(a,uint32(q)))
if be==0{ao=q
ap=r
goto n
}
if bd==0{ao=q
ap=r
goto n
}
if r!=be{goto aU
}
aV:bf=1
cE=q+bf
cF=int32(*_u8(a,uint32(bc)))
if cF!=0{bc=bc+bf
q=cE
bd=bd-bf
r=cF
goto aT
}
cG=cE
goto an
aU:fa=Fn37838(m,r)
a=m.M
fb=Fn37838(m,be)
a=m.M
if fa!=fb{ao=q
ap=r
goto n
}
goto aV
ao:ff= *(*int32)(unsafe.Add(a,_consts[14]))
fg=Fn37990(m,ff,8816925)
a=m.M
if fg!=0{goto aW
}
if l3&128==0{goto E
}
fi=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if fi&1!=0{goto E
}
Fn11192(m,l0,l5,l3,2,1,15,8729719,0)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
goto c
aW:Fn11192(m,l0,l5,l3,2,1,15,9239950,0)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
goto c
E:cH=b+3
aB=Fn37979(m,cH,d+24,10)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
cI= *_i32(a,uint32(d)+24)
if cH!=cI{goto aX
}
aY:Fn11194(m,l0,l5,l3,61,9342625,0)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
goto c
aZ:if base.B2i32(aB<1024)&base.B2i32(0<=aB)==0{goto a0
}
cJ=Fn14065(m,base.I32_wrap_i64(aB))
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
if cJ== -1{goto a1
}
g=cJ
e=0
goto e
aX:fl=int32(*_u8(a,uint32(cI)))
if fl==0{goto aZ
}
goto aY
a0: *_i32(a,uint32(d)+16)=1024
Fn11194(m,l0,l5,l3,64,9099501,d+16)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
goto c
a1:bg= *(*int32)(unsafe.Add(a,_consts[21]))
cK= *(*int32)(unsafe.Add(a,_consts[22]))
if cK==0{goto a2
}
cM=cK
a3:if uint32(bg)<=76{goto a4
}
cN=0
a5:fp=int32(*_u16(a,uint32(cN<<1)+uint32(_consts[23])))
fq= *_i32(a,uint32(cM)+20)
fr=Fn37851(m,fp+26781896,fq)
a=m.M
*_i32(a,uint32(d)+12)=fr
*_i32(a,uint32(d)+8)=bg
*_i64(a,uint32(d))=aB
Fn11194(m,l0,l5,l3,23,8631695,d)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
goto c
a2:cL=28255024
*(*int32)(unsafe.Add(a,_consts[22]))=cL
cM=cL
goto a3
a4:cN=bg
goto a5
ap:bh=b+1
s=cO
bi=6
t=cP
a6:bj=int32(*_u8(a,uint32(s)))
if bj==0{aq=s
ar=t
goto o
}
if bi==0{aq=s
ar=t
goto o
}
if t!=bj{goto a7
}
a8:bk=1
cQ=s+bk
cR=int32(*_u8(a,uint32(bh)))
if cR!=0{bh=bh+bk
s=cQ
bi=bi-bk
t=cR
goto a6
}
cS=cQ
goto aq
a7:ft=Fn37838(m,t)
a=m.M
fu=Fn37838(m,bj)
a=m.M
if ft!=fu{aq=s
ar=t
goto o
}
goto a8
ar:cT=114
cU=Fn37989(m,l2,cT)
a=m.M
fy=int32(*_u8(a,uint32(cU)))
if fy==cT{goto a9
}
cV=0
ba:if cV!=0{goto F
}
cW=43
cX=Fn37989(m,l2,cW)
a=m.M
fz=int32(*_u8(a,uint32(cX)))
if fz==cW{goto bb
}
cY=0
bc:if cY!=0{goto F
}
bl=0
bd:cZ=119
c0=Fn37989(m,l2,cZ)
a=m.M
fA=int32(*_u8(a,uint32(c0)))
if fA==cZ{goto be
}
c1=0
bf:if c1!=0{goto G
}
c2=43
c3=Fn37989(m,l2,c2)
a=m.M
fB=int32(*_u8(a,uint32(c3)))
if fB==c2{goto bg
}
c4=0
bh:if c4!=0{goto G
}
c5=97
c6=Fn37989(m,l2,c5)
a=m.M
fC=int32(*_u8(a,uint32(c6)))
if fC==c5{goto bi
}
c7=0
bj:if c7==0{bm=bl
goto bk
}
G:bm=bl|2
bk:c8=b+6
fD=Fn37997(m,c8)
a=m.M
u=Fn11472(m,c8,fD)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
bn=Fn38006(m,u,9358755)
a=m.M
if bn==0{goto bl
}
i=Fn11241(m,bn+10,l2,l3,l4,l5)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
if i==0{goto bm
}
fJ=0
*_u8(a,uint32(bn))=uint8(fJ)
c9=u+1
da=9440401
as=d+172
if c9!=0{bp=c9
goto H
}
db= *_i32(a,uint32(as))
if db!=0{bp=db
goto H
}
Q=0
r:if Q!=0{goto bn
}
bo:Fn11415(m,u)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
gb= *(*int32)(unsafe.Add(a,_consts[5]))
if gb!=0{goto I
}
c=i
goto b
F:bl=1
goto bd
a9:cV=cU
goto ba
bb:cY=cX
goto bc
be:c1=c0
goto bf
bg:c4=c3
goto bh
bi:c7=c6
goto bj
bl:bo=0
Fn13876(m,bo,9070148,bo)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
Fn11415(m,u)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
c=bo
goto b
bm:Fn11415(m,u)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
goto c
bp:dp=0
Fn11194(m,l0,l5,l3,20,8551838,dp)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
gh=Fn11207(m,i,3)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
c=dp
goto b
I:ge=Fn11207(m,i,3)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
goto c
bq:Fn11415(m,u)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
gd= *(*int32)(unsafe.Add(a,_consts[5]))
if gd==0{goto bp
}
goto I
H:fK=Fn38005(m,bp,da)
a=m.M
P=fK+bp
fL=int32(*_u8(a,uint32(P)))
if fL==0{goto br
}
fM=Fn37992(m,P,da)
a=m.M
bq=fM+P
fN=int32(*_u8(a,uint32(bq)))
if fN!=0{goto bs
}
*_i32(a,uint32(as))=0
Q=P
goto r
br:dc=0
*_i32(a,uint32(as))=dc
Q=dc
goto r
bs:fO=0
*_u8(a,uint32(bq))=uint8(fO)
*_i32(a,uint32(as))=bq+1
Q=P
goto r
bn:f=Q
bt:dd=9358836
de=int32(*_u8(a,uint32(f)))
if de!=0{goto bu
}
dh=dd
bv:at=dh
au=0
s:fR=Fn37838(m,au)
a=m.M
fS=int32(*_u8(a,uint32(at)))
fT=Fn37838(m,fS)
a=m.M
if fR-fT==0{goto bw
}
di=9358690
dj=int32(*_u8(a,uint32(f)))
if dj!=0{goto bx
}
dm=di
by:av=dm
aw=0
t:fY=Fn37838(m,aw)
a=m.M
fZ=int32(*_u8(a,uint32(av)))
f0=Fn37838(m,fZ)
a=m.M
if fY-f0==0{goto bz
}
f3=Fn9176(m,i,f,bm&1,bm&2,l5)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
bz=f3
J:if bz== -1{goto bq
}
dn=9440401
ax=d+172
bA= *_i32(a,uint32(ax))
if bA!=0{goto bA
}
S=0
u:if S!=0{f=S
goto bt
}
goto bo
bu:br=f+1
v=dd
bs=4
w=de
bB:bt=int32(*_u8(a,uint32(v)))
if bt==0{at=v
au=w
goto s
}
if bs==0{at=v
au=w
goto s
}
if w!=bt{goto bC
}
bD:bu=1
df=v+bu
dg=int32(*_u8(a,uint32(br)))
if dg!=0{br=br+bu
v=df
bs=bs-bu
w=dg
goto bB
}
dh=df
goto bv
bC:fP=Fn37838(m,w)
a=m.M
fQ=Fn37838(m,bt)
a=m.M
if fP!=fQ{at=v
au=w
goto s
}
goto bD
bw:fU=Fn9176(m,i,f+5,1,0,l5)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
bz=fU
goto J
bx:bv=f+1
x=di
bw=5
y=dj
bE:bx=int32(*_u8(a,uint32(x)))
if bx==0{av=x
aw=y
goto t
}
if bw==0{av=x
aw=y
goto t
}
if y!=bx{goto bF
}
bG:by=1
dk=x+by
dl=int32(*_u8(a,uint32(bv)))
if dl!=0{bv=bv+by
x=dk
bw=bw-by
y=dl
goto bE
}
dm=dk
goto by
bF:fW=Fn37838(m,y)
a=m.M
fX=Fn37838(m,bx)
a=m.M
if fW!=fX{av=x
aw=y
goto t
}
goto bG
bz:f1=Fn9176(m,i,f+6,0,1,l5)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
bz=f1
goto J
bA:f5=Fn38005(m,bA,dn)
a=m.M
R=f5+bA
f6=int32(*_u8(a,uint32(R)))
if f6==0{goto bH
}
f7=Fn37992(m,R,dn)
a=m.M
bB=f7+R
f8=int32(*_u8(a,uint32(bB)))
if f8!=0{goto bI
}
*_i32(a,uint32(ax))=0
S=R
goto u
bH:do=0
*_i32(a,uint32(ax))=do
S=do
goto u
bI:f9=0
*_u8(a,uint32(bB))=uint8(f9)
*_i32(a,uint32(ax))=bB+1
S=R
goto u
q:if e!=0{goto bJ
}
dJ=0
dK=Fn11161(m,g,l2,dJ,dJ)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
if dK!=0{c=dK
goto b
}
gG=Fn14042(m,g)
a=m.M
goto c
bJ:T=Fn11447(m)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
du=0
base.MemoryFill(m,T+16,du,int32(152))
*_i32(a,uint32(T))=e
*_i64(a,uint32(T)+8)=34359738400
gr= *_i32(a,uint32(e)+68)
if gr<du{goto bK
}
gt=Fn37920(m,e)
a=m.M
dv= *_i32(a,uint32(e)+56)
if gt==0{ay=dv
goto K
}
Fn37921(m,e)
a=m.M
ay=dv
K:if ay<0{goto bL
}
dw=ay
bM: *_i32(a,uint32(T)+4)=dw
A=Fn11205(m,27830688,T,0,l2)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
if A!=0{goto bN
}
bO:c=A
goto b
bK:gs= *_i32(a,uint32(e)+56)
ay=gs
goto K
bL: *(*int32)(unsafe.Add(a,_consts[21]))=8
dw= -1
goto bM
bN:h= *_i32(a,uint32(A)+4)
bD= *_i32(a,uint32(h)+8)
dx= *_i32(a,uint32(h)+4)
if dx<0{bF=bD
goto L
}
if bD&4==0{goto bP
}
dD=bD
bQ:gA= *_i32(a,uint32(h)+48)
aA=gA&61440
gB=base.B2i32(aA==4096)
if aA==4096{goto bR
}
dE=0
bS:dF=0
if aA!=8192{goto bT
}
dG=dF
bU:if aA==4096{goto bV
}
dH=dG
bW:dI=dD&-35|dE|dH
*_i32(a,uint32(h)+8)=dI
bF=dI
L:if bF&32==0{goto bX
}
gD=Fn37949(m,e)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
dN=base.I64_extend_i32_s(gD)
bY: *_i64(a,uint32(A)+120)=dN
goto bO
bP:B= *_i32(a,uint32(h))
if B!=0{goto bZ
}
dA=dx
b0:dB=Fn14066(m,dA,h+24)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
gz= *_i32(a,uint32(h)+8)
if dB!=0{goto b1
}
dC=4
b2:bE=gz&-5|dC
*_i32(a,uint32(h)+8)=bE
if dB!=0{bF=bE
goto L
}
dD=bE
goto bQ
bZ:gv= *_i32(a,uint32(B)+68)
if gv<0{goto b3
}
gx=Fn37920(m,B)
a=m.M
dy= *_i32(a,uint32(B)+56)
if gx==0{az=dy
goto M
}
Fn37921(m,B)
a=m.M
az=dy
M:if az<0{goto b4
}
dz=az
b5:dA=dz
goto b0
b3:gw= *_i32(a,uint32(B)+56)
az=gw
goto M
b4: *(*int32)(unsafe.Add(a,_consts[21]))=8
dz= -1
goto b5
b1:dC=0
goto b2
bR:dE=2
goto bS
bT:dG=32
goto bU
bV:dH=dF
goto bW
bX:gC= *_i32(a,uint32(A)+100)
*_i32(a,uint32(A)+100)=gC|1
dN= -1
goto bY
}
func Fn9261(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,bE,h,O,aB,bF,ac,bG,bH,aC,aD,bI,i,ad,aE,ae int32
var bJ,aF,bK,bL,af,bM,bN,aG,aH,bO,ag,P,Q,aI,aJ,aK int32
var aL,aM,bP,b,e,p,f,bQ,bR,aN,bS,x,bT,aO,aP,R int32
var bU,aQ,ah,ai,aj,aR,aS,ak,I,bV,aT,aU,aV,J,bW,aW int32
var bX,al,S,aX,aY,K,aZ,j,a0,g,am,an,a1,a2,T,bY int32
var bZ,y,b0,b1,z,b2,b3,a3,a4,b4,b5,a5,a6,k,a7,q int32
var a8,ao,a9,b6,ba,bb,ap,A,aq,L,bc,ar,bd,be,U,V int32
var bf,bg,b7,bh,as,bi,at,bj,bk,au,bl,bm,av,bn,bo,bp int32
var l,B,bq,aw,br,n,r,bs,b8,b9,ca,C,cb,cc,s,cd int32
var bt,ce,cf,ax,bu,bv,W,X,Y,Z,cg int32
var aa,ch,ay,bw,t,D,u,bx,by,E,F,bz,ci,c,d,bA int64
var v,cj,ck,cl,cm,bB,N,az,bC,aA,G,o,H,ab,bD int64
w=0
aa=0
bE=m.G0
h=bE-16
m.G0=h
*_i64(a,uint32(h)+8)=75
O= *_i32(a,uint32(l0)+28)
if uint32(O-5)<=4294967291{goto p
}
ac=l0+48
bG=int32(*_u8(a,uint32(l0)+56))
if bG==6{goto q
}
aC=1
aD=Fn11520(m,ac,aC)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if aD==0{bu=aC
bv=ac
goto i
}
i=aD
r:ad=1
aE=9843598
if O==ad{b=ad
e=aE
p=w
goto c
}
ae=l0- -64
bJ=int32(*_u8(a,uint32(l0)+72))
if bJ==4{goto s
}
aF=2
bK=Fn11526(m,ae,h+8,aF)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK!=0{goto j
}
W=9
X=0
Y=aF
Z=ae
f:Fn11503(m,W,Y,0,X,Z)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
b:m.G0=h+16
return
p:aB=1
Fn11502(m,aB,4)
a=m.M
bF=m.ExcPending
if bF==0{W=aB
X=0
Y=w
Z=w
goto f
}
a:return
i:W=9
X=4
Y=bu
Z=bv
goto f
q:bH= *_i32(a,uint32(ac))
i=bH
goto r
c:f= *_i32(a,uint32(i)+16)
if f==0{goto t
}
if b==0{goto u
}
aN=0
ay= *_i64(a,uint32(h)+8)
if base.B2i32(p==aN)|base.B2i32(ay!=0)==aN{goto v
}
if base.B2i32(b!=1)|p==0{goto w
}
if 0<ay{goto x
}
aV=b+1
J=Fn11476(m,f,aV,24)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if J==0{goto b
}
*_i64(a,uint32(J))=94489280513
aW=f*aV
*_i32(a,uint32(J)+16)=aW
*_i64(a,uint32(J)+8)=0
bX= *_i32(a,uint32(i)+16)
al=J
S=bX
aX=f
aY=aW
y:if S==0{goto z
}
K=i+20
aZ=1
j=al
a0=S
g=0
am=aX
c=0
d=aa
bA=base.I64_extend_i32_u(S)
an=aY+aZ
v=aa
A:if am==0{goto B
}
k=j
a7=a0
q=am
a8=an
C:ao=K+base.I32_wrap_i64(c)
a9=int32(*_u8(a,uint32(ao)))
b6=int32(*_u8(a,uint32(e)))
if a9!=b6{goto g
}
if base.I64_extend_i32_u(a7)<c+base.I64_extend_i32_u(b){goto g
}
if b==0{goto D
}
ba=int32(*_u8(a,uint32(ao)))
if ba==0{goto E
}
bb=1
ap=ao+bb
A=e
aq=b-bb
L=ba
F:bc=int32(*_u8(a,uint32(A)))
if L!=bc{U=A
V=L
goto h
}
if bc==0{U=A
V=L
goto h
}
if aq==0{U=A
V=L
goto h
}
ar=1
bd=A+ar
be=int32(*_u8(a,uint32(ap)))
if be!=0{ap=ap+ar
A=bd
aq=aq-ar
L=be
goto F
}
U=bd
V=0
h:bf=U
bg=V
G:b7=int32(*_u8(a,uint32(bf)))
bh=bg-b7
H:if bh!=0{goto g
}
as=b+base.I32_wrap_i64(c-d)
if as!=0{goto I
}
J:bB=c+base.I64_extend_i32_u(b-aZ)
bo=as+g
bp=q-1
bC=bB
aA=bB+1
K:l=bo
B=bp
G=bC
o=aA
H=aA
d:ab=G+1
bq= *_i32(a,uint32(i)+16)
bD=base.I64_extend_i32_u(bq)
if ab<bD{j=k
a0=bq
g=l
am=B
c=ab
d=o
bA=bD
an=a8
v=H
goto A
}
if ab==o{n=k
r=l
goto k
}
aw=base.I32_wrap_i64(ab-o)
if aw!=0{goto L
}
M:n=k
r=aw+l
k:bs=n+20
b8=0
*_u8(a,uint32(bs+r))=uint8(b8)
b9=int32(*_u8(a,uint32(n)+4))
if b9&64!=0{goto l
}
ca= *_i32(a,uint32(n))
if ca!=1{goto l
}
C=Fn11479(m,n,1,r,24)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if C==0{goto b
}
*_i64(a,uint32(C)+8)=0
*_i32(a,uint32(C)+16)=r
cc= *_i32(a,uint32(C)+4)
*_i32(a,uint32(C)+4)=cc& -513
ax=C
m: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=ax
goto b
j:if uint32(O)<3{b=ad
e=aE
p=w
goto c
}
af=l0+80
bM=int32(*_u8(a,uint32(l0)+88))
if bM==6{goto N
}
aG=3
aH=Fn11520(m,af,aG)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if aH==0{bu=aG
bv=af
goto i
}
ag=aH
O:P=ag+20
Q= *_i32(a,uint32(ag)+16)
if O!=4{b=Q
e=P
p=w
goto c
}
aI=int32(*_u8(a,uint32(l0)+104))
if aI==3{goto P
}
aJ=2
if aI==aJ{b=Q
e=P
p=w
goto c
}
aK=4
aL=l0+96
aM=Fn11523(m,aL,aK)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if aM==2{goto Q
}
b=Q
e=P
p=base.B2i32(aM!=0)
goto c
s:ch= *_i64(a,uint32(ae))
*_i64(a,uint32(h)+8)=ch
goto j
N:bN= *_i32(a,uint32(af))
ag=bN
goto O
P:b=Q
e=P
p=1
goto c
Q:W=9
X=aJ
Y=aK
Z=aL
goto f
t: *_i32(a,uint32(l1)+8)=6
bQ= *(*int32)(unsafe.Add(a,_consts[10]))
*_i32(a,uint32(l1))=bQ
goto b
u:Fn11516(m,3)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto b
v:Fn11511(m,4,9434227,0)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto b
w:x=Fn11476(m,f,1,24)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if x==0{goto b
}
aO=20
aP=i+aO
*_i32(a,uint32(x)+16)=f
*_i64(a,uint32(x)+8)=0
*_i64(a,uint32(x))=94489280513
R=x+aO
if f!=0{goto R
}
S:bU=0
*_u8(a,uint32(f+R))=uint8(bU)
aQ= *_i32(a,uint32(i)+16)
if aQ!=0{goto T
}
U: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=x
goto b
R:base.MemoryCopy(m,R,aP,f)
goto S
T:bw= *_i64(a,uint32(h)+8)
ah=int32(*_u8(a,uint32(e)))
ai=aP
aj=R
t=0
D=aa
u=aa
V:aR=int32(*_u8(a,uint32(ai)))
if ah==aR{goto W
}
by=t-D
if aR==32{goto X
}
if by<bw{E=D
F=u
goto e
}
if D==u{E=D
F=u
goto e
}
*_u8(a,uint32(R+base.I32_wrap_i64(u)))=uint8(ah)
E=u+1
F=u
e:aS=1
bz=t+1
if uint64(bz)<uint64(base.I64_extend_i32_u(aQ)){ai=ai+aS
aj=aj+aS
t=bz
D=E
u=F
goto V
}
goto U
W:bx=t+1
E=bx
F=bx
goto e
X:if by<bw{E=D
F=t
goto e
}
*_u8(a,uint32(aj))=uint8(ah)
E=t+1
F=t
goto e
x:ci=base.I64_div_u_s(base.I64_extend_i32_u(f),ay)
ak=base.I32_wrap_i64(ci)+1
I=Fn11476(m,ak,b,(f+28)&-8)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if I==0{goto b
}
*_i64(a,uint32(I))=94489280513
aT=b*ak
*_i32(a,uint32(I)+16)=aT+f
*_i64(a,uint32(I)+8)=0
aU= *_i32(a,uint32(i)+16)
al=I
S=aU
aX=ak
aY=aU+aT
goto y
z:n=al
r=0
goto k
B:cj= *_i64(a,uint32(h)+8)
ck=base.I64_div_s(bA-c+1,cj)
a1=1
a2=an+(base.I32_wrap_i64(ck)+a1)*b
T=a2+a1
bY=int32(*_u8(a,uint32(j)+4))
if bY&64!=0{goto n
}
bZ= *_i32(a,uint32(j))
if bZ!=1{goto n
}
y=Fn11479(m,j,1,T,24)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if y==0{goto b
}
*_i64(a,uint32(y)+8)=0
*_i32(a,uint32(y)+16)=T
b1= *_i32(a,uint32(y)+4)
*_i32(a,uint32(y)+4)=b1& -513
a5=y
Y:a6= *_i32(a,uint32(i)+16)
cl= *_i64(a,uint32(h)+8)
cm=base.I64_div_s(base.I64_extend_i32_u(a6)-c,cl)
k=a5
a7=a6
q=base.I32_wrap_i64(cm)+1
a8=T
goto C
n:z=Fn11474(m,(a2+29)&-8)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if z==0{goto b
}
*_i32(a,uint32(z)+16)=T
*_i64(a,uint32(z))=94489280513
*_i64(a,uint32(z)+8)=0
b3= *_i32(a,uint32(j)+16)
a3=b3+1
if a3!=0{goto Z
}
aa:b4=int32(*_u8(a,uint32(j)+4))
if b4&64==0{goto ab
}
ac:a5=z
goto Y
Z:a4=20
base.MemoryCopy(m,z+a4,j+a4,a3)
goto aa
ab:b5= *_i32(a,uint32(j))
*_i32(a,uint32(j))=b5-1
goto ac
g:N=c-d
az= *_i64(a,uint32(h)+8)
if a9==32{goto ad
}
if p&base.B2i32(az<=N)==0{goto o
}
if d<v{goto o
}
bk=k+20
au=base.I32_wrap_i64(N)
if au!=0{goto ae
}
af:bl=au+g
if b!=0{goto ag
}
ah:l=b+bl
B=q-1
G=c
o=c
H=c
goto d
D:bh=0
goto H
E:bf=e
bg=0
goto G
I:base.MemoryCopy(m,k+g+20,K+base.I32_wrap_i64(d),as)
goto J
ad:if N<az{goto ai
}
bi=k+20
at=base.I32_wrap_i64(N)
if at!=0{goto aj
}
ak:bj=at+g
if b!=0{goto al
}
am:l=b+bj
B=q-1
G=c
o=c+1
H=c
goto d
ai:l=g
B=q
G=c
o=d
H=c
goto d
aj:base.MemoryCopy(m,g+bi,K+base.I32_wrap_i64(d),at)
goto ak
al:base.MemoryCopy(m,bj+bi,e,b)
goto am
o:if N<az{l=g
B=q
G=c
o=d
H=v
goto d
}
if v<=d{l=g
B=q
G=c
o=d
H=v
goto d
}
bm=k+20
av=base.I32_wrap_i64(v-d)
if av!=0{goto an
}
ao:bn=av+g
if b!=0{goto ap
}
aq:bo=b+bn
bp=q-1
bC=c
aA=v+1
goto K
ae:base.MemoryCopy(m,g+bk,K+base.I32_wrap_i64(d),au)
goto af
ag:base.MemoryCopy(m,bl+bk,e,b)
goto ah
an:base.MemoryCopy(m,g+bm,K+base.I32_wrap_i64(d),av)
goto ao
ap:base.MemoryCopy(m,bn+bm,e,b)
goto aq
L:br=20
base.MemoryCopy(m,k+l+br,i+base.I32_wrap_i64(o)+br,aw)
goto M
l:s=Fn11474(m,(r+28)&-8)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if s==0{goto b
}
*_i32(a,uint32(s)+16)=r
*_i64(a,uint32(s)+8)=0
*_i64(a,uint32(s))=94489280513
bt=r+1
if bt!=0{goto ar
}
as:ce=int32(*_u8(a,uint32(n)+4))
if ce&64!=0{ax=s
goto m
}
cf= *_i32(a,uint32(n))
*_i32(a,uint32(n))=cf-1
ax=s
goto m
ar:base.MemoryCopy(m,s+20,bs,bt)
goto as
}
func Fn9837(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var s,bY,bZ,b0,aN,d,aO,b1,b2,b3,b4,b5,b6,R,b7,b8 int32
var n,b9,ca,aP,cb,c,b,aQ,cc,cd,ce,cf,cg,ch,S,ci int32
var cj,f,k,ck,T,cl,aR,U,V,W,aS,aT,aU,X,aV,Y int32
var cm,cn,Z,aa,co,aW,ab,ac,ad,aX,aY,aZ,ae,a0,af,o int32
var cp,cq,a1,cr,cs,a2,ct,a3,cu,w,a4,cv,a5,cw,t,cx int32
var cy,cz,cA,x,cB,cC,cD,cE,e,cF,a6,cG,cH,cI,cJ,ag int32
var cK,l,cL,a7,ah,a8,cM,cN,a9,cO,cP,ba,cQ,ai,cR,aj int32
var bb,cS,cT,bc,cU,bd,cV,cW,cX,be,cY,bf,p,bg,cZ,c0 int32
var bh,ak,bi,al,c1,bj,bk,bl,c2,c3,E,c4,c5,bm,c6,bn int32
var c7,bo,am,F,c8,bp,c9,bq,da,br,an,G,g,y,ao,ap int32
var db,dc,bs,H,dd,bt,bu,aq,ar,de,df,dg,dh,di,dj,dk int32
var dl,dm,dn,as,h,z,at,au,do,dp,bv,I,dq,bw,bx,av int32
var aw,dr,ds,dt,du,dv,ax,by,bz,bA,D,i,bB,A,ay,az int32
var dw,dx,bC,J,dy,bD,bE,aA,aB,dz,dA,dB,dC,j,B,aC int32
var aD,dD,dE,bF,K,dF,bG,bH,aE,aF,dG,dH,dI,dJ,dK,dL int32
var dM,dN,C,dO,u,bI,dP,L,q,bJ,aG,bK,dQ,bL,dR,dS int32
var dT,dU,dV,dW,dX,dY,bM,dZ,d0,v,bN,d1,N,r,bO,aH int32
var bP,d2,d3,d4,bQ,d5,bR,d6,aI,aJ,d7,d8,d9,ea,eb,ec int32
var ed,ee,ef,eg,eh,ei,O,P,bS,aK,ej,bT,Q,aL,ek,aM int32
var el,bU,em,en,eo,ep int32
var bV,eq,er,es,et,eu,bW,bX,ev,ew int64
_,_,_,_,_,_=dR,dT,dV,ec,eg,ei
s=0
bY=m.G0
bZ=m.G4
if bY-bZ<65536{goto J
}
b0=m.G0
m.G0=b0-32
aN= *(*int32)(unsafe.Add(a,_consts[24]))
if aN&4!=0{goto K
}
aP=aN
L:if aP&1!=0{goto M
}
en= *(*int32)(unsafe.Add(a,_consts[25]))
m.T0[en].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,l3)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
N:ep=m.G0
m.G0=ep+32
return
J:base.Wasm_trap_unreachable()
for{}
K:d=l0&30719
aO=8647186
if d<=127{goto O
}
if 2047<d{goto P
}
if d<=511{goto Q
}
if d==512{goto l
}
if d!=1024{goto e
}
R:b1=Fn37993(m,8993159)
a=m.M
n=b1
b:Fn10056(m,l1,l2,d,n,l3+20)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
Fn38023(m,n)
a=m.M
ca= *(*int32)(unsafe.Add(a,_consts[24]))
aP=ca
goto L
e:b8=Fn37993(m,8646096)
a=m.M
n=b8
goto b
m:b7=Fn37993(m,R)
a=m.M
n=b7
goto b
S:R=8835703
goto m
T:b6=Fn37993(m,8599061)
a=m.M
n=b6
goto b
U:b5=Fn37993(m,8648264)
a=m.M
n=b5
goto b
l:b4=Fn37993(m,8852598)
a=m.M
n=b4
goto b
P:if d<=8191{goto V
}
if base.B2i32(d!=8192)&base.B2i32(d!=16384)!=0{goto e
}
b3=Fn37993(m,9045584)
a=m.M
n=b3
goto b
O:switch d{case 0:goto S
case 1,16,64:R=aO
goto m
case 2,32:goto l
default:goto e
case 4:goto U
case 8:goto R
}
Q:if d==128{goto l
}
if d==256{R=aO
goto m
}
goto e
V:if d==2048{goto T
}
if d!=4096{goto e
}
b2=Fn37993(m,8647126)
a=m.M
n=b2
goto b
a:return
M:cb=m.G0
c=cb-48
m.G0=c
b=l0&30719
aQ=8647186
if b<=127{goto W
}
if 2047<b{goto X
}
if b<=511{goto Y
}
if b==512{goto n
}
if b!=1024{goto f
}
Z:cc=Fn37993(m,8993159)
a=m.M
f=cc
c:k= *(*int32)(unsafe.Add(a,_consts[26]))
ck=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
if ck!=1{o=s
goto d
}
if k==0{o=s
goto d
}
if l3!=k{goto aa
}
ab:cm=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if cm!=0{goto y
}
cn= *(*int32)(unsafe.Add(a,_consts[29]))
if cn!=l2{o=s
goto d
}
Z= *(*int32)(unsafe.Add(a,_consts[30]))
if Z==l1{goto y
}
aa= *_i32(a,uint32(Z)+16)
co= *_i32(a,uint32(l1)+16)
if aa!=co{o=s
goto d
}
aW=20
ab=0
if aa==ab{af=ab
goto z
}
ac=Z+aW
ad=l1+aW
aX=aa
ac:aY=int32(*_u8(a,uint32(ac)))
aZ=int32(*_u8(a,uint32(ad)))
if aY==aZ{goto ad
}
af=aY-aZ
z:if af!=0{o=s
goto d
}
y:o=1
d:cp= *(*int32)(unsafe.Add(a,_consts[31]))
if cp!=1{goto A
}
cq= *(*int32)(unsafe.Add(a,_consts[32]))
if base.I32_popcnt(b)!=1{goto B
}
a1=base.I32_ctz(b)
if 14<uint32(a1){goto B
}
if int32(1)<<(uint(a1)%32)&27997!=0{goto A
}
B:cr= *(*int32)(unsafe.Add(a,_consts[5]))
if cr==0{goto ae
}
af:Fn38023(m,f)
a=m.M
g:m.G0=c+48
goto N
f:cj=Fn37993(m,8646096)
a=m.M
f=cj
goto c
o:ci=Fn37993(m,S)
a=m.M
f=ci
goto c
ag:S=8835703
goto o
ah:ch=Fn37993(m,8599061)
a=m.M
f=ch
goto c
ai:cg=Fn37993(m,8648264)
a=m.M
f=cg
goto c
n:cf=Fn37993(m,8852598)
a=m.M
f=cf
goto c
X:if b<=8191{goto aj
}
if base.B2i32(b!=8192)&base.B2i32(b!=16384)!=0{goto f
}
ce=Fn37993(m,9045584)
a=m.M
f=ce
goto c
W:switch b{case 0:goto ag
case 1,16,64:S=aQ
goto o
case 2,32:goto n
default:goto f
case 4:goto ai
case 8:goto Z
}
Y:if b==128{goto n
}
if b==256{S=aQ
goto o
}
goto f
aj:if b==2048{goto ah
}
if b!=4096{goto f
}
cd=Fn37993(m,8647126)
a=m.M
f=cd
goto c
aa:T= *_i32(a,uint32(k)+16)
cl= *_i32(a,uint32(l3)+16)
if T!=cl{o=s
goto d
}
aR=20
U=0
if T==U{Y=U
goto C
}
V=k+aR
W=l3+aR
aS=T
ak:aT=int32(*_u8(a,uint32(V)))
aU=int32(*_u8(a,uint32(W)))
if aT==aU{goto al
}
Y=aT-aU
C:if Y!=0{o=s
goto d
}
goto ab
al:X=1
aV=aS-X
if aV!=0{V=V+X
W=W+X
aS=aV
goto ak
}
Y=U
goto C
ad:ae=1
a0=aX-ae
if a0!=0{ac=ac+ae
ad=ad+ae
aX=a0
goto ac
}
af=ab
goto z
am:ef= *(*int32)(unsafe.Add(a,_consts[33]))
eg=Fn11480(m,ef)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
ei=28089748
O= *(*int32)(unsafe.Add(a,_consts[34]))
if O==0{goto p
}
P= *(*int32)(unsafe.Add(a,_consts[35]))
if uint32(P)<2{goto p
}
bS=O+4
if P&1==0{goto an
}
bT=bS
ao:if P&1073741823==2{goto p
}
Q=bT
ap:aL= *_i32(a,uint32(Q))
if aL&1==0{goto aq
}
ar:aM= *_i32(a,uint32(Q+4))
if aM&1==0{goto as
}
at:bU=Q+8
if bU!=O+P<<2{Q=bU
goto ap
}
p:Fn13860(m)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
au:Fn37793(m,-2)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
A:if o==0{goto av
}
e=l1
aw:bV=base.I64_extend_i32_u(b)
eq= *(*int64)(unsafe.Add(a,_consts[36]))
er=int64(*(*uint32)(unsafe.Add(a,_consts[37])))
if bV&(eq|er)==0{goto h
}
cF=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if cF!=1{goto i
}
a6=20
Fn10152(m,f,l3+a6,e+a6,l2)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if cH!=1{goto i
}
cI=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if cI==1{goto ax
}
ay:ag=Fn10163(m,0)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if ag==0{goto i
}
l=Fn38022(m,8)
a=m.M
*_i64(a,uint32(l))=0
Fn9870(m,9843598,ag,l,-1)
a=m.M
cL= *_i32(a,uint32(l))
if 0<cL{goto az
}
aA:ai=0
cR= *_i32(a,uint32(l))
if ai<cR{goto aB
}
aC:bd= *_i32(a,uint32(l)+4)
if bd!=0{goto aD
}
aE:Fn38023(m,l)
a=m.M
Fn38023(m,ag)
a=m.M
Fn10894(m,9608164,5)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
i:cW=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
cX=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
be=0
if(cW|base.B2i32(cX!=be))&1==be{goto D
}
cY=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if cY&1!=0{goto D
}
bf=20
p=l3+bf
bg=e+bf
if b!=1{goto E
}
cZ=Fn38000(m,p,9604375,9)
a=m.M
if cZ!=0{goto aF
}
c0=Fn37988(m,p,10)
a=m.M
if c0!=0{goto aG
}
aH:c1=Fn37997(m,p)
a=m.M
bj=c1+p
aI:bk=bj-p
bl=1
c2=Fn38024(m,bk+bl,bl)
a=m.M
c3=Fn38001(m,c2,p,bk)
a=m.M
E=c3
aJ:if E==0{goto E
}
c4= *(*int32)(unsafe.Add(a,_consts[44]))
*_i32(a,uint32(c)+40)=c4
es= *(*int64)(unsafe.Add(a,_consts[45]))
*_i64(a,uint32(c)+32)=es
et= *(*int64)(unsafe.Add(a,_consts[46]))
*_i64(a,uint32(c)+24)=et
c5= *(*int32)(unsafe.Add(a,_consts[47]))
bm=Fn13251(m,c5,8847392,20)
a=m.M
if bm!=0{goto aK
}
am=0
aL:if am!=0{goto aM
}
F=0
aN:c8= *(*int32)(unsafe.Add(a,_consts[47]))
bp=Fn13251(m,c8,8847372,19)
a=m.M
if bp!=0{goto aO
}
an=0
aP:if an!=0{goto aQ
}
G=0
aR:if F!=0{goto aS
}
aT:di=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
Fn10153(m,c+24,di,8715274)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
Fn10154(m,c+24,dk,f,E,bg,l2)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
Fn10156(m,c+24,dm)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
as= *(*int32)(unsafe.Add(a,_consts[49]))
if as!=0{goto aU
}
aV:dv=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
if dv!=0{D=23640176
goto j
}
eu= *(*int64)(unsafe.Add(a,_consts[50]))
bW=1
bX=eu-bW
if uint64(bX)<=uint64(bW){goto aW
}
aX:D=23640368
j:i=c+24
bB= *_i32(a,uint32(D)+28)
A=Fn37997(m,bB)
a=m.M
ay= *_i32(a,uint32(i)+4)
if ay==0{goto q
}
az= *_i32(a,uint32(i))
if az==0{goto q
}
if uint32(ay-1)<uint32(A+az){goto q
}
dw= *_i32(a,uint32(i)+8)
aA=dw
aB=az
F:if A!=0{goto aY
}
aZ:dz= *_i32(a,uint32(i)+8)
dA= *_i32(a,uint32(i))
dB=0
*_u8(a,uint32(dz+dA+A))=uint8(dB)
dC= *_i32(a,uint32(i))
*_i32(a,uint32(i))=dC+A
if G!=0{goto a0
}
a1:Fn38023(m,E)
a=m.M
dK= *_i32(a,uint32(c)+32)
C=dK
a2:dO=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if dO!=1{goto k
}
if b==1{goto k
}
if b==64{goto k
}
if b==256{goto k
}
u= *(*int32)(unsafe.Add(a,_consts[52]))
bI= *_i32(a,uint32(u)+4)
if bI==0{goto a3
}
L=bI
a4:q=Fn38022(m,12)
a=m.M
*_i32(a,uint32(q))=C
bJ= *_i32(a,uint32(u)+12)
if bJ==0{goto a5
}
*_i32(a,uint32(q)+4)=L
aG= *_i32(a,uint32(L)+8)
*_i32(a,uint32(q)+8)=aG
if aG!=0{goto a6
}
bK=u
a7: *_i32(a,uint32(bK)+4)=q
*_i32(a,uint32(L)+8)=q
a8: *_i32(a,uint32(u)+12)=bJ+1
h:d2=int32(*_u8(a,uint32(e)+4))
if d2&64==0{goto a9
}
ba:Fn10056(m,e,l2,b,f,l3+20)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
bQ= *_i32(a,uint32(e)+4)
if bQ&64!=0{goto r
}
d5= *_i32(a,uint32(e))
bR=d5-1
*_i32(a,uint32(e))=bR
if bR!=0{goto r
}
if bQ&128!=0{goto bb
}
Fn11415(m,e)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
r:Fn38023(m,f)
a=m.M
ew= *(*int64)(unsafe.Add(a,_consts[53]))
if bV&ew&1546==0{goto bc
}
aI=256
bd:if base.I32_popcnt(aI)!=1{goto g
}
aJ=base.I32_ctz(aI)
if 12<uint32(aJ){goto g
}
if int32(1)<<(uint(aJ)%32)&4421==0{goto be
}
bf: *(*int32)(unsafe.Add(a,_consts[54]))=255
d8=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if d8==0{goto g
}
d9=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
if d9!=0{goto s
}
ea=int32(*(*uint8)(unsafe.Add(a,_consts[56])))
if ea&1!=0{goto s
}
eb= *(*int32)(unsafe.Add(a,_consts[57]))
if eb!=200{goto s
}
*_i32(a,uint32(c)+28)=34
*_i32(a,uint32(c)+24)=8650023
*_i64(a,uint32(c)+32)=0
ec=Fn11073(m,0,c+24)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
s:if l0&32768==0{goto am
}
goto g
ae:Fn11992(m,cq,l3,b)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto af
av:if k!=0{goto bg
}
bh:w= *(*int32)(unsafe.Add(a,_consts[30]))
if w!=0{goto bi
}
bj:if l1==0{goto bk
}
x=l1
bl: *(*int32)(unsafe.Add(a,_consts[58]))=b
cB=int32(*_u8(a,uint32(l3)+4))
if cB&64==0{goto bm
}
bn: *(*int32)(unsafe.Add(a,_consts[26]))=l3
cD=int32(*_u8(a,uint32(x)+4))
if cD&64==0{goto bo
}
bp: *(*int32)(unsafe.Add(a,_consts[29]))=l2
*(*int32)(unsafe.Add(a,_consts[30]))=x
e=x
goto aw
bg:a2= *_i32(a,uint32(k)+4)
if a2&64!=0{goto t
}
ct= *_i32(a,uint32(k))
a3=ct-1
*_i32(a,uint32(k))=a3
if a3!=0{goto t
}
if a2&128!=0{goto bq
}
Fn11415(m,k)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
t: *(*int32)(unsafe.Add(a,_consts[26]))=0
goto bh
bq:Fn38023(m,k)
a=m.M
goto t
bi:a4= *_i32(a,uint32(w)+4)
if a4&64!=0{goto u
}
cv= *_i32(a,uint32(w))
a5=cv-1
*_i32(a,uint32(w))=a5
if a5!=0{goto u
}
if a4&128!=0{goto br
}
Fn11415(m,w)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
u: *(*int32)(unsafe.Add(a,_consts[30]))=0
goto bj
br:Fn38023(m,w)
a=m.M
goto u
bk:t=Fn11437(m)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
*_i32(a,uint32(t)+16)=7
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=94489280513
cy=0
*_u8(a,uint32(t)+27)=uint8(cy)
cz= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(t)+20)=cz
cA= *(*int32)(unsafe.Add(a,_consts[60]))
*_i32(a,uint32(t)+23)=cA
x=t
goto bl
bm:cC= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=cC+1
goto bn
bo:cE= *_i32(a,uint32(x))
*_i32(a,uint32(x))=cE+1
goto bp
ax:cJ=int32(*(*uint8)(unsafe.Add(a,_consts[61])))
if cJ&1!=0{goto i
}
goto ay
az:a7=0
ah=a7
a8=a7
bs:cM= *_i32(a,uint32(l)+4)
cN= *_i32(a,uint32(cM+ah))
*_i32(a,uint32(c)+16)=cN
a9=Fn9949(m,8620280,c+16)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
Fn10894(m,a9,5)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
Fn38023(m,a9)
a=m.M
ba=a8+1
cQ= *_i32(a,uint32(l))
if ba<cQ{ah=ah+4
a8=ba
goto bs
}
goto aA
aB:aj=ai
bb=ai
bt:cS= *_i32(a,uint32(l)+4)
cT= *_i32(a,uint32(cS+aj))
Fn38023(m,cT)
a=m.M
bc=bb+1
cU= *_i32(a,uint32(l))
if bc<cU{aj=aj+4
bb=bc
goto bt
}
goto aC
aD:Fn38023(m,bd)
a=m.M
goto aE
D:dX=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if dX!=1{goto h
}
dY=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
bM=20
dZ=Fn10158(m,dY,b,l3+bM,e+bM,l2,1)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[52]))
bN= *_i32(a,uint32(v)+4)
if bN==0{goto bu
}
N=bN
bv:r=Fn38022(m,12)
a=m.M
*_i32(a,uint32(r))=dZ
bO= *_i32(a,uint32(v)+12)
if bO==0{goto bw
}
*_i32(a,uint32(r)+4)=N
aH= *_i32(a,uint32(N)+8)
*_i32(a,uint32(r)+8)=aH
if aH!=0{goto bx
}
bP=v
by: *_i32(a,uint32(bP)+4)=r
*_i32(a,uint32(N)+8)=r
bz: *_i32(a,uint32(v)+12)=bO+1
goto h
E:dL=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
dM=Fn10158(m,dL,b,p,bg,l2,1)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
C=dM
goto a2
aF:E=0
goto aJ
aG:bh=Fn38006(m,p,9605497)
a=m.M
if bh!=0{goto bA
}
al=0
bB:if al!=0{bj=al
goto aI
}
goto aH
bA:ak=bh
bC:bi=Fn38006(m,ak+1,9605497)
a=m.M
if bi!=0{ak=bi
goto bC
}
al=ak
goto bB
aK:c6= *_i32(a,uint32(bm))
bn= *_i32(a,uint32(c6+20))
c7= *(*int32)(unsafe.Add(a,_consts[10]))
if bn!=0{goto bD
}
bo=c7
bE:am=bo
goto aL
bD:bo=bn
goto bE
aM:F=am+20
goto aN
aO:c9= *_i32(a,uint32(bp))
bq= *_i32(a,uint32(c9+20))
da= *(*int32)(unsafe.Add(a,_consts[10]))
if bq!=0{goto bF
}
br=da
bG:an=br
goto aP
bF:br=bq
goto bG
aQ:G=an+20
goto aR
aS:g=c+24
y=Fn37997(m,F)
a=m.M
ao= *_i32(a,uint32(g)+4)
if ao==0{goto v
}
ap= *_i32(a,uint32(g))
if ap==0{goto v
}
if uint32(ao-1)<uint32(y+ap){goto v
}
db= *_i32(a,uint32(g)+8)
aq=db
ar=ap
G:if y!=0{goto bH
}
bI:de= *_i32(a,uint32(g)+8)
df= *_i32(a,uint32(g))
dg=0
*_u8(a,uint32(de+df+y))=uint8(dg)
dh= *_i32(a,uint32(g))
*_i32(a,uint32(g))=dh+y
goto aT
v:dc= *_i32(a,uint32(g)+8)
bs=y+1024
H=Fn38025(m,dc,ao+bs)
a=m.M
*_i32(a,uint32(g)+8)=H
dd= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=dd+bs
bt= *_i32(a,uint32(g))
if bt!=0{aq=H
ar=bt
goto G
}
bu=0
*_u8(a,uint32(H))=uint8(bu)
aq=H
ar=bu
goto G
bH:base.MemoryCopy(m,aq+ar,F,y)
goto bI
aU:h=c+24
z=Fn37997(m,as)
a=m.M
at= *_i32(a,uint32(h)+4)
if at==0{goto w
}
au= *_i32(a,uint32(h))
if au==0{goto w
}
if uint32(at-1)<uint32(z+au){goto w
}
do= *_i32(a,uint32(h)+8)
av=do
aw=au
H:if z!=0{goto bJ
}
bK:dr= *_i32(a,uint32(h)+8)
ds= *_i32(a,uint32(h))
dt=0
*_u8(a,uint32(dr+ds+z))=uint8(dt)
du= *_i32(a,uint32(h))
*_i32(a,uint32(h))=du+z
goto aV
w:dp= *_i32(a,uint32(h)+8)
bv=z+1024
I=Fn38025(m,dp,at+bv)
a=m.M
*_i32(a,uint32(h)+8)=I
dq= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=dq+bv
bw= *_i32(a,uint32(h))
if bw!=0{av=I
aw=bw
goto H
}
bx=0
*_u8(a,uint32(I))=uint8(bx)
av=I
aw=bx
goto H
bJ:base.MemoryCopy(m,av+aw,as,z)
goto bK
aW:ax=23640272
if base.I32_wrap_i64(bX)==1{D=ax
goto j
}
by= *(*int32)(unsafe.Add(a,_consts[62]))
if by== -1{goto bL
}
bA=by
bM:if bA!=0{D=ax
goto j
}
ev= *(*int64)(unsafe.Add(a,_consts[50]))
if ev==2{D=ax
goto j
}
goto aX
bL:bz=Fn14071(m,1)
a=m.M
*(*int32)(unsafe.Add(a,_consts[62]))=bz
bA=bz
goto bM
q:dx= *_i32(a,uint32(i)+8)
bC=A+1024
J=Fn38025(m,dx,ay+bC)
a=m.M
*_i32(a,uint32(i)+8)=J
dy= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=dy+bC
bD= *_i32(a,uint32(i))
if bD!=0{aA=J
aB=bD
goto F
}
bE=0
*_u8(a,uint32(J))=uint8(bE)
aA=J
aB=bE
goto F
aY:base.MemoryCopy(m,aA+aB,bB,A)
goto aZ
a0:j=c+24
B=Fn37997(m,G)
a=m.M
aC= *_i32(a,uint32(j)+4)
if aC==0{goto x
}
aD= *_i32(a,uint32(j))
if aD==0{goto x
}
if uint32(aC-1)<uint32(B+aD){goto x
}
dD= *_i32(a,uint32(j)+8)
aE=dD
aF=aD
I:if B!=0{goto bN
}
bO:dG= *_i32(a,uint32(j)+8)
dH= *_i32(a,uint32(j))
dI=0
*_u8(a,uint32(dG+dH+B))=uint8(dI)
dJ= *_i32(a,uint32(j))
*_i32(a,uint32(j))=dJ+B
goto a1
x:dE= *_i32(a,uint32(j)+8)
bF=B+1024
K=Fn38025(m,dE,aC+bF)
a=m.M
*_i32(a,uint32(j)+8)=K
dF= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=dF+bF
bG= *_i32(a,uint32(j))
if bG!=0{aE=K
aF=bG
goto I
}
bH=0
*_u8(a,uint32(K))=uint8(bH)
aE=K
aF=bH
goto I
bN:base.MemoryCopy(m,aE+aF,G,B)
goto bO
k:dQ=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
if dQ==2{goto bP
}
*_i32(a,uint32(c))=C
dV=Fn10895(m,8635152,c)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
Fn38023(m,C)
a=m.M
goto h
a3:dP= *_i32(a,uint32(u)+4)
L=dP
goto a4
a5: *_i64(a,uint32(q)+4)=0
*_i32(a,uint32(u))=q
*_i32(a,uint32(u)+4)=q
goto a8
a6:bK=aG
goto a7
bP:bL= *(*int32)(unsafe.Add(a,_consts[20]))
dR=Fn37943(m,C,bL)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
dT=Fn37926(m,bL)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
Fn38023(m,C)
a=m.M
goto h
bu:d1= *_i32(a,uint32(v)+4)
N=d1
goto bv
bw: *_i64(a,uint32(r)+4)=0
*_i32(a,uint32(v))=r
*_i32(a,uint32(v)+4)=r
goto bz
bx:bP=aH
goto by
a9:d3= *_i32(a,uint32(e))
*_i32(a,uint32(e))=d3+1
goto ba
bb:Fn38023(m,e)
a=m.M
goto r
bc:aI=b
goto bd
be:if aJ!=4{goto g
}
d7=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if d7==0{goto au
}
goto bf
an:aK= *_i32(a,uint32(bS))
if aK&1==0{goto bQ
}
bR:bT=O+8
goto ao
bQ:ej= *_i32(a,uint32(aK)+4)
*_i32(a,uint32(aK)+4)=ej|256
goto bR
aq:ek= *_i32(a,uint32(aL)+4)
*_i32(a,uint32(aL)+4)=ek|256
goto ar
as:el= *_i32(a,uint32(aM)+4)
*_i32(a,uint32(aM)+4)=el|256
goto at
}
func Fn9966(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,aZ,a0,a1,q,ae,a2,o,b,U,n,p,l,h,k,A int32
var V,a3,r,af,ag,ah,W,a4,X,a5,B,a6,a7,v,Y,a8 int32
var ai,a9,aj,ba,C,ak,bb,bc,al,bd,be,bf,bg,bh,bi,D int32
var bj,bk,w,Z,bl,am,bm,an,bn,E,ao,bo,bp,ap,bq,br int32
var bs,bt,bu,bv,aq,ar,as,aa,bw,at,au,F,x,bx,av,aw int32
var ab,by,ax,ay,az,aA,bz,bA,G,s,bB,aB,bC,aC,bD,H int32
var aD,bE,bF,aE,bG,bH,bI,bJ,bK,bL,bM,aF,aG,bN,bO,bP int32
var I,y,bQ,aH,bR,aI,bS,J,K,L,aJ,N,aK,bT,bU,aL int32
var bV,bW,bX,bY,bZ,b0,aM,b1,aN,z,b2,b3,aO,aP,ac,b4 int32
var b5,b6,b7,b8,b9,aQ,aR,aS,aT,ca,cb,O,t,cc,aU,cd int32
var aV,ce,P,aW,cf,cg,aX,ch,ci,cj,ck,cl,cm,cn,aY,Q int32
var R,S,T,c,d,i,e,f,g,j,ad,co,cp,cq,cr int32
_,_,_=bw,bx,by
u=0
aZ=m.G0
a0=m.G4
if aZ-a0<65536{goto o
}
a1=m.G0
m.G0=a1-32
q= *_i32(a,uint32(l1)+8)
ae=0
*_i32(a,uint32(l0)+8)=ae
a2= *_i32(a,uint32(l1))
if a2==ae{goto j
}
o=u
b=u
U=u
n=u
p=u
l=u
h=u
k=u
p:switch U{case 0:goto q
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
default:c=o
d=b
i=U
e=n
f=l
g=h
j=k
}
a:ad=p+1
co= *_i32(a,uint32(l1))
if ad!=co{o=c
b=d
U=i
n=e
p=ad
l=f
h=g
k=j
goto p
}
if c!=0{goto F
}
k:if d==0{goto j
}
Fn11415(m,d)
a=m.M
cq=m.ExcPending
if cq!=0{goto b
}
j:cr=m.G0
m.G0=cr+32
return
o:base.Wasm_trap_unreachable()
for{}
c:c=0
d=Q
i=R
e=S
f=l
g=h
j=T
goto a
E:cn=int32(*_u8(a,uint32(p+q)))
if cn==125{goto G
}
aY=14
H:c=o
d=b
i=aY
e=n
f=l
g=h
j=k
goto a
D:c=o
d=b
i=12
e=n
f=l
g=h
j=k
goto a
C:aS=p+q
aT=int32(*_u8(a,uint32(aS)))
if aT==92{goto I
}
if k&255!=aT{goto J
}
Fn9967(m,l0,o,aS-o,l,b,n,h)
a=m.M
ca=m.ExcPending
if ca!=0{goto b
}
if b!=0{goto K
}
L:O=14
t=0
cc=int32(*_u8(a,uint32(l0)+8))
switch cc-8{case 0:P=l0
goto e
default:c=t
d=t
i=O
e=t
f=l
g=h
j=t
goto a
case 2:goto M
case 4:goto N
}
B:aQ=p+q
aR=int32(*_u8(a,uint32(aQ)))
switch aR-34{case 0,5:goto O
default:c=o
d=b
i=11
e=n
f=l
g=h
j=k
goto a
}
x:aM=p+q
b1=int32(*_u8(a,uint32(aM)))
if b1!=58{goto P
}
aN= *(*int32)(unsafe.Add(a,_consts[63]))
z=1
b2=int32(*_u8(a,uint32(o)))
if b2!=58{goto Q
}
b3=int32(*_u8(a,uint32(o)+1))
if b3!=58{goto R
}
if aN==0{goto S
}
aO= *_i32(a,uint32(aN))
if aO==0{goto T
}
aP=1
ac=Fn12035(m,aO,aP)
a=m.M
b4=m.ExcPending
if b4!=0{goto b
}
b5= *_i32(a,uint32(ac)+4)
b6=Fn11471(m,b5+20)
a=m.M
b7=m.ExcPending
if b7!=0{goto b
}
b8= *_i32(a,uint32(ac)+4)
b9=Fn37997(m,b8+20)
a=m.M
c=aM+aP
d=b6
i=z
e=b9
f=4
g=ac
j=k
goto a
f:aK= *_i32(a,uint32(N))
bT= *_i32(a,uint32(aK)+20)
bU= *_i32(a,uint32(bT)+68)
aL=m.T0[bU].(func(*base.Module,int32)int32)(m,aK)
a=m.M
bV=m.ExcPending
if bV!=0{goto b
}
bW= *_i32(a,uint32(aL)+16)
bX= *_i32(a,uint32(N))
bY= *_i32(a,uint32(bX)+16)
bZ=Fn11471(m,aL+20)
a=m.M
b0=m.ExcPending
if b0!=0{goto b
}
c=y
d=bZ
i=I
e=bW
f=l
g=bY
j=k
goto a
U:N=aI+8
goto f
d:aJ=0
c=aJ
d=aJ
i=J
e=K
f=l
g=L
j=k
goto a
w:aG=p+q
bN=int32(*_u8(a,uint32(aG)))
if bN!=93{goto V
}
Fn9967(m,l0,o,aG-o,l,b,n,h)
a=m.M
bO=m.ExcPending
if bO!=0{goto b
}
if b!=0{goto W
}
X:I=1
y=0
bQ=int32(*_u8(a,uint32(l0)+8))
switch bQ-8{case 0:N=l0
goto f
default:c=y
d=y
i=I
e=y
f=l
g=h
j=k
goto a
case 2:goto Y
case 4:goto Z
}
v:bM=int32(*_u8(a,uint32(p+q)))
if bM==93{goto aa
}
aF=5
ab:c=o
d=b
i=aF
e=n
f=l
g=h
j=k
goto a
A:c=o
d=b
i=4
e=n
f=l
g=h
j=k
goto a
u:az=p+q
aA=int32(*_u8(a,uint32(az)))
if aA==92{goto ac
}
if k&255!=aA{goto ad
}
Fn9967(m,l0,o,az-o,l,b,n,h)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
if b!=0{goto ae
}
af:G=5
s=0
bB=int32(*_u8(a,uint32(l0)+8))
switch bB-8{case 0:H=l0
goto g
default:c=s
d=s
i=G
e=s
f=l
g=h
j=s
goto a
case 2:goto ag
case 4:goto ah
}
z:ab=int32(*_u8(a,uint32(p+q)))
by=base.B2i32(uint32((ab-48)&255)<10)
if uint32((ab-48)&255)<10{goto ai
}
ax=9
aj:if uint32((ab-48)&255)<10{goto ak
}
ay=l
al:c=o
d=b
i=ax
e=n
f=ay
g=h
j=k
goto a
t:F=p+q
x=int32(*_u8(a,uint32(F)))
switch x-34{case 0,5:goto am
default:}
if uint32((x-48)&255)<10{goto an
}
bx=base.B2i32(x==45)
if x==45{goto ao
}
av=3
ap:if x==45{goto aq
}
aw=o
ar:c=aw
d=b
i=av
e=n
f=l
g=h
j=k
goto a
y:as=p+q
aa=int32(*_u8(a,uint32(as)))
bw=base.B2i32(aa==58)
if aa==58{goto as
}
at=as
at:if aa==58{goto au
}
au=1
av:c=at
d=b
i=au
e=n
f=l
g=h
j=k
goto a
s:aq=p+q
ar=int32(*_u8(a,uint32(aq)))
if ar==62{goto aw
}
if ar==123{goto ax
}
c=aq
d=b
i=1
e=n
f=l
g=h
j=k
goto a
l:ag=1
ah=af&255
switch ah-45{case 0:goto ay
case 1,2,3,4,5,6,7,8,9,10,11,12:c=r
d=b
i=ag
e=n
f=l
g=h
j=k
goto a
case 13:goto az
default:}
if ah!=91{c=r
d=b
i=ag
e=n
f=l
g=h
j=k
goto a
}
W=3
if r==0{goto aA
}
Fn9967(m,l0,r,p+q-r,l,b,n,h)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
X=0
if b==X{goto aB
}
Fn11415(m,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
J=W
K=0
L=X
goto d
r:a3=int32(*_u8(a,uint32(p+q)))
r=o
af=a3
goto l
q:A=p+q
V=int32(*_u8(a,uint32(A)))
if V==36{c=A+1
d=b
i=0
e=n
f=l
g=h
j=k
goto a
}
if V!=58{r=A
af=V
goto l
}
c=A
d=b
i=7
e=n
f=l
g=h
j=k
goto a
az:D=8
if r==0{goto aC
}
Fn9967(m,l0,r,p+q-r,l,b,n,h)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
if b!=0{goto aD
}
aE:w=0
Z=5
bl=int32(*_u8(a,uint32(l0)+8))
switch bl-8{case 0:E=l0
goto h
default:c=w
d=w
i=D
e=w
f=Z
g=h
j=k
goto a
case 2:goto aF
case 4:goto aG
}
ay:B=2
if r==0{goto aH
}
Fn9967(m,l0,r,p+q-r,l,b,n,h)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
if b!=0{goto aI
}
aJ:v=0
Y=3
a8=int32(*_u8(a,uint32(l0)+8))
switch a8-8{case 0:C=l0
goto i
default:c=v
d=v
i=B
e=v
f=Y
g=v
j=k
goto a
case 2:goto aK
case 4:goto aL
}
aA:c=0
d=b
i=W
e=n
f=l
g=h
j=k
goto a
b:return
aB:J=W
K=0
L=X
goto d
aH:c=0
d=b
i=B
e=n
f=3
g=h
j=k
goto a
aI:Fn11415(m,b)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
goto aJ
i:ak= *_i32(a,uint32(C))
bb= *_i32(a,uint32(ak)+20)
bc= *_i32(a,uint32(bb)+68)
al=m.T0[bc].(func(*base.Module,int32)int32)(m,ak)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
be= *_i32(a,uint32(al)+16)
bf= *_i32(a,uint32(C))
bg= *_i32(a,uint32(bf)+16)
bh=Fn11471(m,al+20)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
c=0
d=bh
i=B
e=be
f=Y
g=bg
j=k
goto a
aM:C=aj+8
goto i
m:c=0
d=v
i=B
e=v
f=Y
g=v
j=k
goto a
aK:aj= *_i32(a,uint32(l0))
ba=int32(*_u8(a,uint32(aj)+16))
if ba==8{goto aM
}
goto m
aL:ai= *_i32(a,uint32(l0))
a9=int32(*_u8(a,uint32(ai)+8))
if a9!=8{goto m
}
C=ai
goto i
aC:c=0
d=b
i=D
e=n
f=5
g=h
j=k
goto a
aD:Fn11415(m,b)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
goto aE
h:ao= *_i32(a,uint32(E))
bo= *_i32(a,uint32(ao)+20)
bp= *_i32(a,uint32(bo)+68)
ap=m.T0[bp].(func(*base.Module,int32)int32)(m,ao)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
br= *_i32(a,uint32(ap)+16)
bs= *_i32(a,uint32(E))
bt= *_i32(a,uint32(bs)+16)
bu=Fn11471(m,ap+20)
a=m.M
bv=m.ExcPending
if bv!=0{goto b
}
c=w
d=bu
i=D
e=br
f=Z
g=bt
j=k
goto a
aN:E=an+8
goto h
n:c=w
d=0
i=D
e=w
f=Z
g=h
j=k
goto a
aF:an= *_i32(a,uint32(l0))
bn=int32(*_u8(a,uint32(an)+16))
if bn==8{goto aN
}
goto n
aG:am= *_i32(a,uint32(l0))
bm=int32(*_u8(a,uint32(am)+8))
if bm!=8{goto n
}
E=am
goto h
aw:c=o
d=b
i=2
e=n
f=l
g=h
j=k
goto a
ax:c=o
d=b
i=11
e=n
f=l
g=h
j=k
goto a
as:at=o
goto at
au:au=8
goto av
am:c=F+1
d=b
i=4
e=n
f=2
g=h
j=x
goto a
an:c=F
d=b
i=6
e=0
f=1
g=h
j=k
goto a
ao:av=9
goto ap
aq:aw=F
goto ar
ai:ax=6
goto aj
ak:ay=1
goto al
ac:c=o
d=b
i=10
e=n
f=l
g=h
j=k
goto a
ad:c=o
d=b
i=4
e=n
f=l
g=h
j=k
goto a
ae:Fn11415(m,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto b
}
goto af
g:aD= *_i32(a,uint32(H))
bE= *_i32(a,uint32(aD)+20)
bF= *_i32(a,uint32(bE)+68)
aE=m.T0[bF].(func(*base.Module,int32)int32)(m,aD)
a=m.M
bG=m.ExcPending
if bG!=0{goto b
}
bH= *_i32(a,uint32(aE)+16)
bI= *_i32(a,uint32(H))
bJ= *_i32(a,uint32(bI)+16)
bK=Fn11471(m,aE+20)
a=m.M
bL=m.ExcPending
if bL!=0{goto b
}
c=0
d=bK
i=G
e=bH
f=l
g=bJ
j=s
goto a
ag:aC= *_i32(a,uint32(l0))
bD=int32(*_u8(a,uint32(aC)+16))
if bD!=8{Q=s
R=G
S=s
T=s
goto c
}
H=aC+8
goto g
ah:aB= *_i32(a,uint32(l0))
bC=int32(*_u8(a,uint32(aB)+8))
if bC==8{H=aB
goto g
}
Q=s
R=G
S=s
T=s
goto c
aa:aF=1
goto ab
V:c=o
d=b
i=6
e=n
f=l
g=h
j=k
goto a
W:Fn11415(m,b)
a=m.M
bP=m.ExcPending
if bP!=0{goto b
}
goto X
Y:aI= *_i32(a,uint32(l0))
bS=int32(*_u8(a,uint32(aI)+16))
if bS==8{goto U
}
J=I
K=y
L=h
goto d
Z:aH= *_i32(a,uint32(l0))
bR=int32(*_u8(a,uint32(aH)+8))
if bR!=8{J=I
K=y
L=h
goto d
}
N=aH
goto f
P:c=o
d=b
i=7
e=n
f=l
g=h
j=k
goto a
Q:c=0
d=b
i=z
e=n
f=l
g=h
j=k
goto a
R:c=0
d=b
i=z
e=n
f=l
g=h
j=k
goto a
S:c=0
d=b
i=z
e=n
f=l
g=h
j=k
goto a
T:c=0
d=b
i=z
e=n
f=l
g=h
j=k
goto a
O:c=aQ+1
d=b
i=12
e=n
f=6
g=h
j=aR
goto a
I:c=o
d=b
i=13
e=n
f=l
g=h
j=k
goto a
J:c=o
d=b
i=12
e=n
f=l
g=h
j=k
goto a
K:Fn11415(m,b)
a=m.M
cb=m.ExcPending
if cb!=0{goto b
}
goto L
e:aW= *_i32(a,uint32(P))
cf= *_i32(a,uint32(aW)+20)
cg= *_i32(a,uint32(cf)+68)
aX=m.T0[cg].(func(*base.Module,int32)int32)(m,aW)
a=m.M
ch=m.ExcPending
if ch!=0{goto b
}
ci= *_i32(a,uint32(aX)+16)
cj= *_i32(a,uint32(P))
ck= *_i32(a,uint32(cj)+16)
cl=Fn11471(m,aX+20)
a=m.M
cm=m.ExcPending
if cm!=0{goto b
}
c=0
d=cl
i=O
e=ci
f=l
g=ck
j=t
goto a
M:aV= *_i32(a,uint32(l0))
ce=int32(*_u8(a,uint32(aV)+16))
if ce!=8{Q=t
R=O
S=t
T=t
goto c
}
P=aV+8
goto e
N:aU= *_i32(a,uint32(l0))
cd=int32(*_u8(a,uint32(aU)+8))
if cd!=8{Q=t
R=O
S=t
T=t
goto c
}
P=aU
goto e
G:aY=1
goto H
F:Fn9967(m,l0,c,q-c+ad,f,d,e,g)
a=m.M
cp=m.ExcPending
if cp!=0{goto b
}
goto k
goto k
}
func Fn10222(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,au,A,B,av,aw,ax,e,ay,az,C,D,aA,aB,aC,f int32
var aD,E,F,aE,aF,aG,g,aH,aI,G,H,aJ,aK,aL,h,aM int32
var I,J,aN,aO,aP,i,aQ,aR,K,L,aS,aT,aU,j,aV,N int32
var O,aW,aX,aY,k,aZ,a0,P,Q,a1,a2,a3,l,a4,R,S int32
var a5,a6,a7,n,a8,a9,T,U,ba,bb,bc,o,bd,V,W,be int32
var bf,bg,p,bh,bi,X,Y,bj,bk,bl,q,bm,Z,aa,bn,bo int32
var bp,r,bq,br,ab,ac,bs,bt,bu,s,bv,ad,ae,bw,bx,by int32
var t,bz,bA,af,ag,bB,bC,bD,u,bE,ah,ai,bF,bG,bH,v int32
var bI,bJ,aj,ak,bK,bL,bM,w,bN,al,am,bO,bP,bQ,x,bR int32
var bS,an,ao,bT,bU,bV,y,bW,ap,aq,bX,bY,bZ,z,b0,b1 int32
var ar,b2,b3,b4,c,b5,b6,b7,b8,b9,as,ca,cb,cc,d,cd int32
var ce,cf,cg,at,ch,ci,cj int32
b=28090392
au= *(*int32)(unsafe.Add(a,_consts[64]))
*(*int32)(unsafe.Add(a,_consts[65]))=au
A= *_i32(a,uint32(l0-280))
if A!=0{goto l
}
m:az= *_i32(a,uint32(l0-276))
if az==0{goto b
}
C= *_i32(a,uint32(l0-264))
if C!=0{goto n
}
o:E= *_i32(a,uint32(l0-260))
if E==0{goto b
}
F= *(*int32)(unsafe.Add(a,_consts[65]))
aE= *(*int32)(unsafe.Add(a,_consts[66]))
if F==aE{goto p
}
g=F
q: *_i32(a,uint32(g)+8)=776
*_i32(a,uint32(g))=E
aH= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=aH+16
b:aI= *_i32(a,uint32(l0-256))
if aI==0{goto c
}
G= *_i32(a,uint32(l0-244))
if G!=0{goto r
}
s:I= *_i32(a,uint32(l0-240))
if I==0{goto c
}
J= *(*int32)(unsafe.Add(a,_consts[65]))
aN= *(*int32)(unsafe.Add(a,_consts[66]))
if J==aN{goto t
}
i=J
u: *_i32(a,uint32(i)+8)=776
*_i32(a,uint32(i))=I
aQ= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=aQ+16
c:aR= *_i32(a,uint32(l0-236))
if aR==0{goto d
}
K= *_i32(a,uint32(l0-224))
if K!=0{goto v
}
w:N= *_i32(a,uint32(l0-220))
if N==0{goto d
}
O= *(*int32)(unsafe.Add(a,_consts[65]))
aW= *(*int32)(unsafe.Add(a,_consts[66]))
if O==aW{goto x
}
k=O
y: *_i32(a,uint32(k)+8)=776
*_i32(a,uint32(k))=N
aZ= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=aZ+16
d:a0= *_i32(a,uint32(l0-216))
if a0==0{goto e
}
P= *_i32(a,uint32(l0-204))
if P!=0{goto z
}
A:R= *_i32(a,uint32(l0-200))
if R==0{goto e
}
S= *(*int32)(unsafe.Add(a,_consts[65]))
a5= *(*int32)(unsafe.Add(a,_consts[66]))
if S==a5{goto B
}
n=S
C: *_i32(a,uint32(n)+8)=776
*_i32(a,uint32(n))=R
a8= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=a8+16
e:a9= *_i32(a,uint32(l0-196))
if a9==0{goto f
}
T= *_i32(a,uint32(l0-184))
if T!=0{goto D
}
E:V= *_i32(a,uint32(l0-180))
if V==0{goto f
}
W= *(*int32)(unsafe.Add(a,_consts[65]))
be= *(*int32)(unsafe.Add(a,_consts[66]))
if W==be{goto F
}
p=W
G: *_i32(a,uint32(p)+8)=776
*_i32(a,uint32(p))=V
bh= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=bh+16
f:bi= *_i32(a,uint32(l0-176))
if bi==0{goto g
}
X= *_i32(a,uint32(l0-164))
if X!=0{goto H
}
I:Z= *_i32(a,uint32(l0-160))
if Z==0{goto g
}
aa= *(*int32)(unsafe.Add(a,_consts[65]))
bn= *(*int32)(unsafe.Add(a,_consts[66]))
if aa==bn{goto J
}
r=aa
K: *_i32(a,uint32(r)+8)=776
*_i32(a,uint32(r))=Z
bq= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=bq+16
g:br= *_i32(a,uint32(l0-156))
if br==0{goto h
}
ab= *_i32(a,uint32(l0-144))
if ab!=0{goto L
}
M:ad= *_i32(a,uint32(l0-140))
if ad==0{goto h
}
ae= *(*int32)(unsafe.Add(a,_consts[65]))
bw= *(*int32)(unsafe.Add(a,_consts[66]))
if ae==bw{goto N
}
t=ae
O: *_i32(a,uint32(t)+8)=776
*_i32(a,uint32(t))=ad
bz= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=bz+16
h:bA= *_i32(a,uint32(l0-136))
if bA==0{goto i
}
af= *_i32(a,uint32(l0-124))
if af!=0{goto P
}
Q:ah= *_i32(a,uint32(l0-120))
if ah==0{goto i
}
ai= *(*int32)(unsafe.Add(a,_consts[65]))
bF= *(*int32)(unsafe.Add(a,_consts[66]))
if ai==bF{goto R
}
v=ai
S: *_i32(a,uint32(v)+8)=776
*_i32(a,uint32(v))=ah
bI= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=bI+16
i:bJ= *_i32(a,uint32(l0-116))
if bJ==0{goto j
}
aj= *_i32(a,uint32(l0-104))
if aj!=0{goto T
}
U:al= *_i32(a,uint32(l0-100))
if al==0{goto j
}
am= *(*int32)(unsafe.Add(a,_consts[65]))
bO= *(*int32)(unsafe.Add(a,_consts[66]))
if am==bO{goto V
}
x=am
W: *_i32(a,uint32(x)+8)=776
*_i32(a,uint32(x))=al
bR= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=bR+16
j:bS= *_i32(a,uint32(l0-96))
if bS==0{goto k
}
an= *_i32(a,uint32(l0-84))
if an!=0{goto X
}
Y:ap= *_i32(a,uint32(l0-80))
if ap==0{goto k
}
aq= *(*int32)(unsafe.Add(a,_consts[65]))
bX= *(*int32)(unsafe.Add(a,_consts[66]))
if aq==bX{goto Z
}
z=aq
aa: *_i32(a,uint32(z)+8)=776
*_i32(a,uint32(z))=ap
b0= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=b0+16
k:b1=int32(*_u8(a,uint32(l0-63)))
if b1!=0{goto ab
}
ac:b9=int32(*_u8(a,uint32(l0-47)))
if b9!=0{goto ad
}
ae:at= *(*int32)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(l1))=at
ch= *(*int32)(unsafe.Add(a,_consts[65]))
*_i32(a,uint32(l2))=(ch-at)>>4
ci=Fn13540(m,l0)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
return ci
l:B= *(*int32)(unsafe.Add(a,_consts[65]))
av= *(*int32)(unsafe.Add(a,_consts[66]))
if B==av{goto af
}
e=B
ag: *_i32(a,uint32(e)+8)=776
*_i32(a,uint32(e))=A
ay= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=ay+16
goto m
af:Fn13218(m,b)
a=m.M
aw=m.ExcPending
if aw==0{ax= *(*int32)(unsafe.Add(a,_consts[65]))
e=ax
goto ag
}
a:return 0
n:D= *(*int32)(unsafe.Add(a,_consts[65]))
aA= *(*int32)(unsafe.Add(a,_consts[66]))
if D==aA{goto ah
}
f=D
ai: *_i32(a,uint32(f)+8)=776
*_i32(a,uint32(f))=C
aD= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=aD+16
goto o
ah:Fn13218(m,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *(*int32)(unsafe.Add(a,_consts[65]))
f=aC
goto ai
p:Fn13218(m,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *(*int32)(unsafe.Add(a,_consts[65]))
g=aG
goto q
r:H= *(*int32)(unsafe.Add(a,_consts[65]))
aJ= *(*int32)(unsafe.Add(a,_consts[66]))
if H==aJ{goto aj
}
h=H
ak: *_i32(a,uint32(h)+8)=776
*_i32(a,uint32(h))=G
aM= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=aM+16
goto s
aj:Fn13218(m,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *(*int32)(unsafe.Add(a,_consts[65]))
h=aL
goto ak
t:Fn13218(m,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *(*int32)(unsafe.Add(a,_consts[65]))
i=aP
goto u
v:L= *(*int32)(unsafe.Add(a,_consts[65]))
aS= *(*int32)(unsafe.Add(a,_consts[66]))
if L==aS{goto al
}
j=L
am: *_i32(a,uint32(j)+8)=776
*_i32(a,uint32(j))=K
aV= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=aV+16
goto w
al:Fn13218(m,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *(*int32)(unsafe.Add(a,_consts[65]))
j=aU
goto am
x:Fn13218(m,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *(*int32)(unsafe.Add(a,_consts[65]))
k=aY
goto y
z:Q= *(*int32)(unsafe.Add(a,_consts[65]))
a1= *(*int32)(unsafe.Add(a,_consts[66]))
if Q==a1{goto an
}
l=Q
ao: *_i32(a,uint32(l)+8)=776
*_i32(a,uint32(l))=P
a4= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=a4+16
goto A
an:Fn13218(m,b)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *(*int32)(unsafe.Add(a,_consts[65]))
l=a3
goto ao
B:Fn13218(m,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *(*int32)(unsafe.Add(a,_consts[65]))
n=a7
goto C
D:U= *(*int32)(unsafe.Add(a,_consts[65]))
ba= *(*int32)(unsafe.Add(a,_consts[66]))
if U==ba{goto ap
}
o=U
aq: *_i32(a,uint32(o)+8)=776
*_i32(a,uint32(o))=T
bd= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=bd+16
goto E
ap:Fn13218(m,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *(*int32)(unsafe.Add(a,_consts[65]))
o=bc
goto aq
F:Fn13218(m,b)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *(*int32)(unsafe.Add(a,_consts[65]))
p=bg
goto G
H:Y= *(*int32)(unsafe.Add(a,_consts[65]))
bj= *(*int32)(unsafe.Add(a,_consts[66]))
if Y==bj{goto ar
}
q=Y
as: *_i32(a,uint32(q)+8)=776
*_i32(a,uint32(q))=X
bm= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=bm+16
goto I
ar:Fn13218(m,b)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *(*int32)(unsafe.Add(a,_consts[65]))
q=bl
goto as
J:Fn13218(m,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *(*int32)(unsafe.Add(a,_consts[65]))
r=bp
goto K
L:ac= *(*int32)(unsafe.Add(a,_consts[65]))
bs= *(*int32)(unsafe.Add(a,_consts[66]))
if ac==bs{goto at
}
s=ac
au: *_i32(a,uint32(s)+8)=776
*_i32(a,uint32(s))=ab
bv= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=bv+16
goto M
at:Fn13218(m,b)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *(*int32)(unsafe.Add(a,_consts[65]))
s=bu
goto au
N:Fn13218(m,b)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *(*int32)(unsafe.Add(a,_consts[65]))
t=by
goto O
P:ag= *(*int32)(unsafe.Add(a,_consts[65]))
bB= *(*int32)(unsafe.Add(a,_consts[66]))
if ag==bB{goto av
}
u=ag
aw: *_i32(a,uint32(u)+8)=776
*_i32(a,uint32(u))=af
bE= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=bE+16
goto Q
av:Fn13218(m,b)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *(*int32)(unsafe.Add(a,_consts[65]))
u=bD
goto aw
R:Fn13218(m,b)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *(*int32)(unsafe.Add(a,_consts[65]))
v=bH
goto S
T:ak= *(*int32)(unsafe.Add(a,_consts[65]))
bK= *(*int32)(unsafe.Add(a,_consts[66]))
if ak==bK{goto ax
}
w=ak
ay: *_i32(a,uint32(w)+8)=776
*_i32(a,uint32(w))=aj
bN= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=bN+16
goto U
ax:Fn13218(m,b)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *(*int32)(unsafe.Add(a,_consts[65]))
w=bM
goto ay
V:Fn13218(m,b)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *(*int32)(unsafe.Add(a,_consts[65]))
x=bQ
goto W
X:ao= *(*int32)(unsafe.Add(a,_consts[65]))
bT= *(*int32)(unsafe.Add(a,_consts[66]))
if ao==bT{goto az
}
y=ao
aA: *_i32(a,uint32(y)+8)=776
*_i32(a,uint32(y))=an
bW= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=bW+16
goto Y
az:Fn13218(m,b)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV= *(*int32)(unsafe.Add(a,_consts[65]))
y=bV
goto aA
Z:Fn13218(m,b)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *(*int32)(unsafe.Add(a,_consts[65]))
z=bZ
goto aa
ab:ar= *(*int32)(unsafe.Add(a,_consts[65]))
b2= *(*int32)(unsafe.Add(a,_consts[66]))
if ar==b2{goto aB
}
c=ar
aC:b5= *_i32(a,uint32(l0-68))
b6= *_i32(a,uint32(l0-72))
b7= *_i32(a,uint32(l0+-64))
*_i32(a,uint32(c)+8)=b7
*_i32(a,uint32(c)+4)=b5
*_i32(a,uint32(c))=b6
b8= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=b8+16
goto ac
aB:Fn13218(m,b)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *(*int32)(unsafe.Add(a,_consts[65]))
c=b4
goto aC
ad:as= *(*int32)(unsafe.Add(a,_consts[65]))
ca= *(*int32)(unsafe.Add(a,_consts[66]))
if as==ca{goto aD
}
d=as
aE:cd= *_i32(a,uint32(l0-52))
ce= *_i32(a,uint32(l0-56))
cf= *_i32(a,uint32(l0-48))
*_i32(a,uint32(d)+8)=cf
*_i32(a,uint32(d)+4)=cd
*_i32(a,uint32(d))=ce
cg= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=cg+16
goto ae
aD:Fn13218(m,b)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *(*int32)(unsafe.Add(a,_consts[65]))
d=cc
goto aE
}
func Fn11463(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var a9,ba,bb,b,bc,bd,be,bf,ac,bg,bh,bi,bj,d,bk,ad int32
var f,s,ae,t,u,af,g,bl,D,ag,E,ah,ai,bm,F,aj int32
var ak,al,am,v,G,bn,an,bo,H,ao,ap,bp,I,w,aq,J int32
var ar,as,bq,K,at,au,av,x,L,br,aw,bs,N,ax,ay,bt int32
var e,az,y,aA,l,bu,O,aB,bv,n,z,aC,aD,aE,o,P int32
var A,aF,aG,aH,aI,aJ,Q,k,aK,i,j,R,aL,S,B,T int32
var aM,aN,bw,U,bx,aO,aP,aQ,aR,p,V,C,aS,aT,aU,W int32
var aV,by,bz,bA,bB,bC,h,aW,bD,bE,X,bF,Y,aX,q,aY int32
var bG,aZ,a0,bH,Z,bI,a1,r,a2,bJ,a3,bK,c,bL int32
var bM,bN,a4,bO,a5,bP,aa,bQ,bR,bS,bT,bU,a6,a7,bV,a8 int64
var ab,bW int64
a9=m.G0
ba=m.G4
if a9-ba<65536{goto j
}
bb=m.G0
m.G0=bb-32
b= *(*int32)(unsafe.Add(a,_consts[67]))
bc= *_i32(a,uint32(b))
if bc!=0{goto k
}
ac=l0&2097151
if ac==0{goto l
}
d=l0& -2097152
bk= *_i32(a,uint32(d))
if b==bk{goto m
}
Fn11412(m,9034478)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:base.Wasm_trap_unreachable()
for{}
b:bL=m.G0
m.G0=bL+32
return c
k:bd= *_i32(a,uint32(b)+224)
be=m.T0[bd].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
bf=m.ExcPending
if bf==0{c=be
goto b
}
a:return 0
l:if l0==0{goto n
}
bi=Fn11429(m,b,l0,l1,l1)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
c=bi
goto b
n:bg=Fn11423(m,b,l1)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
c=bg
goto b
e:if f!=0{goto o
}
p:bI= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=bI-g
a1=al+u<<2
r= *_i32(a,uint32(a1))
if r!=l0{goto q
}
Fn11412(m,9530259)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:if g!=0{goto r
}
s:bF= *_i32(a,uint32(b)+8)
Y=bF-g
*_i32(a,uint32(b)+8)=Y
aX=au+u<<2
q= *_i32(a,uint32(aX))
if q!=l0{goto t
}
Fn11412(m,9530259)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:if uint32(h)<uint32(l1){goto u
}
aW=l1
v:bD=Fn11430(m,b,l0,f,aW)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
c=bD
goto b
w:Fn11412(m,9034478)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
x:Fn11412(m,9034478)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
y:Fn11412(m,9034478)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
z:Fn11412(m,9034478)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
m:ad=8
if uint32(l1)<=uint32(ad){goto A
}
f=l1
B:s=int32(uint32(ac)>>12)
ae=d|s<<2
t= *_i32(a,uint32(ae)+432)
if t<0{goto C
}
if uint32(t)<=1073741823{goto x
}
if l0&4095!=0{goto w
}
e=t<<12&4190208
if 2089983<uint32(l1-3073){h=e
goto c
}
az=f+4095
y=az&4190208
if y==e{goto d
}
aA=ae+432
l=int32(uint32(az)>>12)
if uint32(y)<uint32(e){goto D
}
Q=s+l
if 512<uint32(Q){h=e
goto c
}
k=d+368
aK=int32(uint32(e)>>12)
i=aK+s
j=int32(uint32(i)>>6)
R=l-aK
if R==1{goto E
}
aL=i&63
S=Q-1
B=int32(uint32(S)>>6)
if B!=j{goto F
}
bU= *_i64(a,uint32(k+j<<3))
a6= -1
a7=bU&(a6<<(uint(base.I64_extend_i32_u(aL))%64)&int64(uint64(a6)>>(uint(base.I64_extend_i32_u(S^-1))%64)))
G:if a7!=0{h=e
goto c
}
H:bw= *_i32(a,uint32(b)+8)
U=bw+(y-e)
*_i32(a,uint32(b)+8)=U
bx= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=bx-R
aO= *_i32(a,uint32(b)+12)
if uint32(U)<uint32(aO){goto I
}
aP=U
J: *_i32(a,uint32(b)+12)=aP
if R==1{goto K
}
aQ=i&63
aR=6
p=int32(uint32(i)>>(uint(aR)%32))
V=Q-1
C=int32(uint32(V)>>(uint(aR)%32))
if p!=C{goto L
}
a8= -1
W=p
ab=a8<<(uint(base.I64_extend_i32_u(aQ))%64)&int64(uint64(a8)>>(uint(base.I64_extend_i32_u(V^-1))%64))
g: *_i32(a,uint32(aA))=l|1073741824
aV=k+W<<3
bW= *_i64(a,uint32(aV))
*_i64(a,uint32(aV))=bW|ab
d:c=l0
goto b
A:f=ad
goto B
C:u=t&31
af=u<<2
g= *_i32(a,uint32(af)+uint32(_consts[68]))
if uint32(f)<=uint32(g){goto M
}
if 3072<uint32(l1){h=g
goto c
}
I=f-1
w= *_i32(a,uint32(b)+12)
if uint32(l1)<=64{goto N
}
aq=base.I32_clz(I)
J=int32(uint32(I)>>(uint(29-aq)%32))-aq<<2+104
O:ar=J<<2
as= *_i32(a,uint32(ar)+uint32(_consts[68]))
bq= *_i32(a,uint32(b)+8)
K=as+bq
*_i32(a,uint32(b)+8)=K
if uint32(K)<uint32(w){goto P
}
at=K
Q: *_i32(a,uint32(b)+12)=at
au=b+20
av=au+ar
x= *_i32(a,uint32(av))
if x!=0{goto R
}
ay=Fn11424(m,b,J)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if ay!=0{X=ay
goto f
}
c=0
goto b
M:if u==0{goto d
}
bl= *_i32(a,uint32(af)+uint32(_consts[69]))
if uint32(bl)<uint32(f){goto d
}
D=f-1
if uint32(l1)<=64{goto S
}
ag=base.I32_clz(D)
E=int32(uint32(D)>>(uint(29-ag)%32))-ag<<2+104
T:ah=E<<2
ai= *_i32(a,uint32(ah)+uint32(_consts[68]))
bm= *_i32(a,uint32(b)+8)
F=ai+bm
*_i32(a,uint32(b)+8)=F
aj= *_i32(a,uint32(b)+12)
if uint32(F)<uint32(aj){goto U
}
ak=F
V: *_i32(a,uint32(b)+12)=ak
al=b+20
am=al+ah
v= *_i32(a,uint32(am))
if v!=0{goto W
}
ap=Fn11424(m,b,E)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if ap!=0{Z=ap
goto e
}
c=0
goto b
S:E=int32(uint32(D)>>3)
goto T
U:ak=aj
goto V
W:G= *_i32(a,uint32(v))
if G!=0{goto X
}
Y: *_i32(a,uint32(am))=G
Z=v
goto e
X:bn= *_i32(a,uint32(b)+16)
an=v+ai-4
bo= *_i32(a,uint32(an))
H=bn^(bo^an)
ao=8
if G!=int32(uint32((H^base.I32_rotr(H,int32(16)))&-16711936)>>(uint(ao)%32))^base.I32_rotr(H,ao){goto z
}
goto Y
N:J=int32(uint32(I)>>3)
goto O
P:at=w
goto Q
R:L= *_i32(a,uint32(x))
if L!=0{goto Z
}
aa: *_i32(a,uint32(av))=L
X=x
goto f
Z:br= *_i32(a,uint32(b)+16)
aw=x+as-4
bs= *_i32(a,uint32(aw))
N=br^(bs^aw)
ax=8
if L!=int32(uint32((N^base.I32_rotr(N,int32(16)))&-16711936)>>(uint(ax)%32))^base.I32_rotr(N,ax){goto y
}
goto aa
D: *_i32(a,uint32(aA))=l|1073741824
bu= *_i32(a,uint32(b)+8)
O=e-y
*_i32(a,uint32(b)+8)=bu-O
aB=int32(uint32(O)>>12)
bv= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=aB+bv
n=s+l
z=d+368
if O==4096{goto ab
}
aD=n&63
aE=6
o=int32(uint32(n)>>(uint(aE)%32))
P=n+aB-1
A=int32(uint32(P)>>(uint(aE)%32))
if o!=A{goto ac
}
aJ=z+o<<3
bP= *_i64(a,uint32(aJ))
aa= -1
*_i64(a,uint32(aJ))=bP&(aa<<(uint(base.I64_extend_i32_u(aD))%64)&int64(uint64(aa)>>(uint(base.I64_extend_i32_u(P^-1))%64))^aa)
c=l0
goto b
ab:aC=z+int32(uint32(n)>>3)&262136
bM= *_i64(a,uint32(aC))
*_i64(a,uint32(aC))=bM&base.I64_rotl(int64(-2),base.I64_extend_i32_u(n))
c=l0
goto b
ac:aF=o<<3
aG=z+aF
bN= *_i64(a,uint32(aG))
a4= -1
*_i64(a,uint32(aG))=bN&(a4<<(uint(base.I64_extend_i32_u(aD))%64)^a4)
if o+1==A{goto h
}
aH=(A+(o^ -1))<<3
if aH==0{goto h
}
base.MemoryFill(m,d+aF+376,int32(0),aH)
h:aI=z+A<<3
bO= *_i64(a,uint32(aI))
a5= -1
*_i64(a,uint32(aI))=bO&(int64(uint64(a5)>>(uint(base.I64_extend_i32_u(P^-1))%64))^a5)
c=l0
goto b
E:bQ= *_i64(a,uint32(k+j<<3))
if base.I32_wrap_i64(int64(uint64(bQ)>>(uint(base.I64_extend_i32_u(i))%64)))&1==0{goto H
}
h=e
goto c
F:bR= *_i64(a,uint32(k+j<<3))
if int64(uint64(bR)>>(uint(base.I64_extend_i32_u(aL))%64))!=0{h=e
goto c
}
if B!=j+1{goto ad
}
ae:bT= *_i64(a,uint32(k+B<<3))
a7=bT&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(S^-1))%64))
goto G
ad:T=j<<3+d+376
aM=j-B+1
af:bS= *_i64(a,uint32(T))
if bS!=0{h=e
goto c
}
aN=aM+1
if aN!=0{T=T+8
aM=aN
goto af
}
goto ae
I:aP=aO
goto J
K:W=int32(uint32(i)>>6)
ab=int64(1)<<(uint(base.I64_extend_i32_u(i))%64)
goto g
L:aS=p<<3
aT=k+aS
bV= *_i64(a,uint32(aT))
*_i64(a,uint32(aT))=bV|int64(-1)<<(uint(base.I64_extend_i32_u(aQ))%64)
if p+1==C{goto i
}
aU=(C+(p^ -1))<<3
if aU==0{goto i
}
base.MemoryFill(m,d+aS+376,int32(255),aU)
i:W=C
ab=int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(V^-1))%64))
goto g
u:aW=h
goto v
r:base.MemoryCopy(m,X,l0,g)
goto s
t: *_i32(a,uint32(l0))=q
aY=l0+g-4
bG= *_i32(a,uint32(b)+16)
aZ=8
*_i32(a,uint32(aY))=bG^(aY^(int32(uint32((q^base.I32_rotr(q,int32(16)))&-16711936)>>(uint(aZ)%32))^base.I32_rotr(q,aZ)))
if uint32(Y)<uint32(w){goto ag
}
a0=Y
ah: *_i32(a,uint32(b)+12)=a0
*_i32(a,uint32(aX))=l0
c=X
goto b
ag:a0=w
goto ah
o:base.MemoryCopy(m,Z,l0,f)
goto p
q: *_i32(a,uint32(l0))=r
a2=l0+g-4
bJ= *_i32(a,uint32(b)+16)
a3=8
*_i32(a,uint32(a2))=bJ^(a2^(int32(uint32((r^base.I32_rotr(r,int32(16)))&-16711936)>>(uint(a3)%32))^base.I32_rotr(r,a3)))
*_i32(a,uint32(a1))=l0
c=Z
goto b
}
func Fn11464(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bb,bc,bd,b,be,bf,bg,bh,ae,bi,bj,bk,bl,d,bm,af int32
var f,s,ag,t,u,ah,g,bn,D,ai,E,aj,ak,bo,F,al int32
var am,an,ao,v,G,bp,ap,bq,H,aq,ar,br,I,w,as,J int32
var at,au,bs,K,av,aw,ax,x,L,bt,ay,bu,N,az,aA,bv int32
var e,aB,y,aC,l,bw,O,aD,bx,n,z,aE,aF,aG,o,P int32
var A,aH,aI,aJ,aK,aL,Q,k,aM,i,j,R,aN,S,B,T int32
var aO,aP,by,U,bz,aQ,aR,aS,aT,p,V,C,aU,aV,aW,W int32
var aX,bA,bB,bC,bD,bE,h,aY,bF,bG,X,Y,bH,Z,aZ,q int32
var a0,bI,a1,a2,bJ,aa,ab,bK,a3,r,a4,bL,a5,bM,c,bN int32
var bO,bP,a6,bQ,a7,bR,ac,bS,bT,bU,bV,bW,a8,a9,bX,ba int64
var ad,bY int64
bb=m.G0
bc=m.G4
if bb-bc<65536{goto j
}
bd=m.G0
m.G0=bd-32
b= *(*int32)(unsafe.Add(a,_consts[67]))
be= *_i32(a,uint32(b))
if be!=0{goto k
}
ae=l0&2097151
if ae==0{goto l
}
d=l0& -2097152
bm= *_i32(a,uint32(d))
if b==bm{goto m
}
Fn11412(m,9034478)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:base.Wasm_trap_unreachable()
for{}
b:bN=m.G0
m.G0=bN+32
return c
k:bf= *_i32(a,uint32(b)+224)
bg=m.T0[bf].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
bh=m.ExcPending
if bh==0{c=bg
goto b
}
a:return 0
l:if l0==0{goto n
}
bk=Fn11429(m,b,l0,l1,l2)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
c=bk
goto b
n:bi=Fn11423(m,b,l1)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
c=bi
goto b
e:if uint32(f)<uint32(l2){goto o
}
ab=l2
p:if ab!=0{goto q
}
r:bK= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=bK-g
a3=an+u<<2
r= *_i32(a,uint32(a3))
if r!=l0{goto s
}
Fn11412(m,9530259)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:if uint32(g)<uint32(l2){goto t
}
Y=l2
u:if Y!=0{goto v
}
w:bH= *_i32(a,uint32(b)+8)
Z=bH-g
*_i32(a,uint32(b)+8)=Z
aZ=aw+u<<2
q= *_i32(a,uint32(aZ))
if q!=l0{goto x
}
Fn11412(m,9530259)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:if uint32(h)<uint32(l2){goto y
}
aY=l2
z:bF=Fn11430(m,b,l0,f,aY)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
c=bF
goto b
A:Fn11412(m,9034478)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
B:Fn11412(m,9034478)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
C:Fn11412(m,9034478)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
D:Fn11412(m,9034478)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
m:af=8
if uint32(l1)<=uint32(af){goto E
}
f=l1
F:s=int32(uint32(ae)>>12)
ag=d|s<<2
t= *_i32(a,uint32(ag)+432)
if t<0{goto G
}
if uint32(t)<=1073741823{goto B
}
if l0&4095!=0{goto A
}
e=t<<12&4190208
if 2089983<uint32(l1-3073){h=e
goto c
}
aB=f+4095
y=aB&4190208
if y==e{goto d
}
aC=ag+432
l=int32(uint32(aB)>>12)
if uint32(y)<uint32(e){goto H
}
Q=s+l
if 512<uint32(Q){h=e
goto c
}
k=d+368
aM=int32(uint32(e)>>12)
i=aM+s
j=int32(uint32(i)>>6)
R=l-aM
if R==1{goto I
}
aN=i&63
S=Q-1
B=int32(uint32(S)>>6)
if B!=j{goto J
}
bW= *_i64(a,uint32(k+j<<3))
a8= -1
a9=bW&(a8<<(uint(base.I64_extend_i32_u(aN))%64)&int64(uint64(a8)>>(uint(base.I64_extend_i32_u(S^-1))%64)))
K:if a9!=0{h=e
goto c
}
L:by= *_i32(a,uint32(b)+8)
U=by+(y-e)
*_i32(a,uint32(b)+8)=U
bz= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=bz-R
aQ= *_i32(a,uint32(b)+12)
if uint32(U)<uint32(aQ){goto M
}
aR=U
N: *_i32(a,uint32(b)+12)=aR
if R==1{goto O
}
aS=i&63
aT=6
p=int32(uint32(i)>>(uint(aT)%32))
V=Q-1
C=int32(uint32(V)>>(uint(aT)%32))
if p!=C{goto P
}
ba= -1
W=p
ad=ba<<(uint(base.I64_extend_i32_u(aS))%64)&int64(uint64(ba)>>(uint(base.I64_extend_i32_u(V^-1))%64))
g: *_i32(a,uint32(aC))=l|1073741824
aX=k+W<<3
bY= *_i64(a,uint32(aX))
*_i64(a,uint32(aX))=bY|ad
d:c=l0
goto b
E:f=af
goto F
G:u=t&31
ah=u<<2
g= *_i32(a,uint32(ah)+uint32(_consts[68]))
if uint32(f)<=uint32(g){goto Q
}
if 3072<uint32(l1){h=g
goto c
}
I=f-1
w= *_i32(a,uint32(b)+12)
if uint32(l1)<=64{goto R
}
as=base.I32_clz(I)
J=int32(uint32(I)>>(uint(29-as)%32))-as<<2+104
S:at=J<<2
au= *_i32(a,uint32(at)+uint32(_consts[68]))
bs= *_i32(a,uint32(b)+8)
K=au+bs
*_i32(a,uint32(b)+8)=K
if uint32(K)<uint32(w){goto T
}
av=K
U: *_i32(a,uint32(b)+12)=av
aw=b+20
ax=aw+at
x= *_i32(a,uint32(ax))
if x!=0{goto V
}
aA=Fn11424(m,b,J)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if aA!=0{X=aA
goto f
}
c=0
goto b
Q:if u==0{goto d
}
bn= *_i32(a,uint32(ah)+uint32(_consts[69]))
if uint32(bn)<uint32(f){goto d
}
D=f-1
if uint32(l1)<=64{goto W
}
ai=base.I32_clz(D)
E=int32(uint32(D)>>(uint(29-ai)%32))-ai<<2+104
X:aj=E<<2
ak= *_i32(a,uint32(aj)+uint32(_consts[68]))
bo= *_i32(a,uint32(b)+8)
F=ak+bo
*_i32(a,uint32(b)+8)=F
al= *_i32(a,uint32(b)+12)
if uint32(F)<uint32(al){goto Y
}
am=F
Z: *_i32(a,uint32(b)+12)=am
an=b+20
ao=an+aj
v= *_i32(a,uint32(ao))
if v!=0{goto aa
}
ar=Fn11424(m,b,E)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if ar!=0{aa=ar
goto e
}
c=0
goto b
W:E=int32(uint32(D)>>3)
goto X
Y:am=al
goto Z
aa:G= *_i32(a,uint32(v))
if G!=0{goto ab
}
ac: *_i32(a,uint32(ao))=G
aa=v
goto e
ab:bp= *_i32(a,uint32(b)+16)
ap=v+ak-4
bq= *_i32(a,uint32(ap))
H=bp^(bq^ap)
aq=8
if G!=int32(uint32((H^base.I32_rotr(H,int32(16)))&-16711936)>>(uint(aq)%32))^base.I32_rotr(H,aq){goto D
}
goto ac
R:J=int32(uint32(I)>>3)
goto S
T:av=w
goto U
V:L= *_i32(a,uint32(x))
if L!=0{goto ad
}
ae: *_i32(a,uint32(ax))=L
X=x
goto f
ad:bt= *_i32(a,uint32(b)+16)
ay=x+au-4
bu= *_i32(a,uint32(ay))
N=bt^(bu^ay)
az=8
if L!=int32(uint32((N^base.I32_rotr(N,int32(16)))&-16711936)>>(uint(az)%32))^base.I32_rotr(N,az){goto C
}
goto ae
H: *_i32(a,uint32(aC))=l|1073741824
bw= *_i32(a,uint32(b)+8)
O=e-y
*_i32(a,uint32(b)+8)=bw-O
aD=int32(uint32(O)>>12)
bx= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=aD+bx
n=s+l
z=d+368
if O==4096{goto af
}
aF=n&63
aG=6
o=int32(uint32(n)>>(uint(aG)%32))
P=n+aD-1
A=int32(uint32(P)>>(uint(aG)%32))
if o!=A{goto ag
}
aL=z+o<<3
bR= *_i64(a,uint32(aL))
ac= -1
*_i64(a,uint32(aL))=bR&(ac<<(uint(base.I64_extend_i32_u(aF))%64)&int64(uint64(ac)>>(uint(base.I64_extend_i32_u(P^-1))%64))^ac)
c=l0
goto b
af:aE=z+int32(uint32(n)>>3)&262136
bO= *_i64(a,uint32(aE))
*_i64(a,uint32(aE))=bO&base.I64_rotl(int64(-2),base.I64_extend_i32_u(n))
c=l0
goto b
ag:aH=o<<3
aI=z+aH
bP= *_i64(a,uint32(aI))
a6= -1
*_i64(a,uint32(aI))=bP&(a6<<(uint(base.I64_extend_i32_u(aF))%64)^a6)
if o+1==A{goto h
}
aJ=(A+(o^ -1))<<3
if aJ==0{goto h
}
base.MemoryFill(m,aH+d+376,int32(0),aJ)
h:aK=z+A<<3
bQ= *_i64(a,uint32(aK))
a7= -1
*_i64(a,uint32(aK))=bQ&(int64(uint64(a7)>>(uint(base.I64_extend_i32_u(P^-1))%64))^a7)
c=l0
goto b
I:bS= *_i64(a,uint32(k+j<<3))
if base.I32_wrap_i64(int64(uint64(bS)>>(uint(base.I64_extend_i32_u(i))%64)))&1==0{goto L
}
h=e
goto c
J:bT= *_i64(a,uint32(k+j<<3))
if int64(uint64(bT)>>(uint(base.I64_extend_i32_u(aN))%64))!=0{h=e
goto c
}
if B!=j+1{goto ah
}
ai:bV= *_i64(a,uint32(k+B<<3))
a9=bV&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(S^-1))%64))
goto K
ah:T=j<<3+d+376
aO=j-B+1
aj:bU= *_i64(a,uint32(T))
if bU!=0{h=e
goto c
}
aP=aO+1
if aP!=0{T=T+8
aO=aP
goto aj
}
goto ai
M:aR=aQ
goto N
O:W=int32(uint32(i)>>6)
ad=int64(1)<<(uint(base.I64_extend_i32_u(i))%64)
goto g
P:aU=p<<3
aV=k+aU
bX= *_i64(a,uint32(aV))
*_i64(a,uint32(aV))=bX|int64(-1)<<(uint(base.I64_extend_i32_u(aS))%64)
if p+1==C{goto i
}
aW=(C+(p^ -1))<<3
if aW==0{goto i
}
base.MemoryFill(m,aU+d+376,int32(255),aW)
i:W=C
ad=int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(V^-1))%64))
goto g
y:aY=h
goto z
t:Y=g
goto u
v:base.MemoryCopy(m,X,l0,Y)
goto w
x: *_i32(a,uint32(l0))=q
a0=l0+g-4
bI= *_i32(a,uint32(b)+16)
a1=8
*_i32(a,uint32(a0))=bI^(a0^(int32(uint32((q^base.I32_rotr(q,int32(16)))&-16711936)>>(uint(a1)%32))^base.I32_rotr(q,a1)))
if uint32(Z)<uint32(w){goto ak
}
a2=Z
al: *_i32(a,uint32(b)+12)=a2
*_i32(a,uint32(aZ))=l0
c=X
goto b
ak:a2=w
goto al
o:ab=f
goto p
q:base.MemoryCopy(m,aa,l0,ab)
goto r
s: *_i32(a,uint32(l0))=r
a4=l0+g-4
bL= *_i32(a,uint32(b)+16)
a5=8
*_i32(a,uint32(a4))=bL^(a4^(int32(uint32((r^base.I32_rotr(r,int32(16)))&-16711936)>>(uint(a5)%32))^base.I32_rotr(r,a5)))
*_i32(a,uint32(a3))=l0
c=aa
goto b
}
func Fn14740(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var u,b,F,cb,v,cc,cd,ce,cf,ar,cg,r,ch,ci,cj,ck int32
var J,cl,k,cm,K,cn,co,as,w,cp,s,cq,at,cr,au,cs int32
var ct,cu,G,cv,cw,av,cx,cy,cz,cA,cB,cC,aw,cD,cE,cF int32
var H,cG,cH,ax,cI,cJ,cK,cL,cM,cN,ay,cO,cP,cQ,cR,n int32
var cS,az,cT,cU,cV,cW,cX,cY,t,o,cZ,aA,c0,f,aB,i int32
var e,c1,aC,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de int32
var aD,df,dg,dh,di,dj,L,aE,c,d,x,dk,dl,aF,dm,aG int32
var dn,do,dp,aH,dq,dr,ds,dt,du,dv,aI,aJ,dw,dx,l,aK int32
var dy,dz,dA,dB,dC,dD,aL,dE,aM,dF,dG,dH,dI,dJ,dK,aN int32
var aO,aP,aQ,N,aR,aS,dL,j,g,h,dM,aT,dN,aU,aV,dO int32
var dP,dQ,dR,p,q,dS,dT,dU,dV,dW,y,dX,aW,O,aX,P int32
var Q,R,aY,S,T,aZ,a0,U,a1,a2,a3,a4,V,a5,a6,W int32
var dY,z,dZ,a7,X,a8,Y,Z,aa,a9,ab,ac,ba,bb,ad,bc int32
var bd,be,bf,ae,bg,bh,af,ag,d0,bi,I,bj,bk,bl,d1,d2 int32
var d3,bm,bn,bo,bp,ah,bq,d4,ai,d5,d6,br,bs,d7,d8,bt int32
var bu,bv,bw,d9,ea,eb,bx,by,bz,bA,aj,bB,ec,ak,ed,ee int32
var bC,bD,ef,eg,bE,bF,bG,bH,eh,ei,ej,bI,bJ,bK,bL,al int32
var bM,ek,am,el,em,bN,bO,en,eo,bP,bQ,bR,bS,ep,eq,er int32
var bT,bU,bV,bW,an,bX,es,ao,et,eu,bY,bZ,ev,ew,b0,b1 int32
var ap,A,aq,b2,b3,ex,b4,B,b5,C,ey,b6,b7,b8,b9,D int32
var E,ez,eA,eB,eC,ca,eD,eE int32
u=0
*_i32(a,uint32(l4))=34
b= *_i32(a,uint32(l0)+68)
F= *_i32(a,uint32(l0)+248)
x:cb= *_i32(a,uint32(l0)+uint32(_consts[70]))
v=Fn14467(m,cb)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if v== -1{goto y
}
if uint32(v)<=127{goto z
}
A:ar=v-34
if 27<uint32(ar){goto h
}
if int32(1)<<(uint(ar)%32)&134217761==0{goto h
}
B:cg= *_i32(a,uint32(l0)+uint32(_consts[70]))
r=Fn14467(m,cg)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if r== -1{goto C
}
if uint32(r)<=127{goto D
}
E:switch r-34{case 0,5:t=r
goto F
default:case 26:goto G
}
H:cX= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,r,cX)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
t=0
F:o= *_i32(a,uint32(b)+92)
cZ= *_i32(a,uint32(l0)+uint32(_consts[70]))
aA=Fn14467(m,cZ)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if aA!= -1{goto I
}
aU=u
aV=u
J:dO= *_i32(a,uint32(b)+60)
Fn14611(m,l0,dO,0,643)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
dQ= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,-1,dQ)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
p=aU
q=aV
d:if F!=0{goto e
}
if uint32(q)<11{goto e
}
if p==0{goto e
}
dS=Fn14634(m,l0,l1)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if dS!=0{goto e
}
dU=Fn14632(m,l0,l1)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if dU!=0{goto K
}
L:dY= *_i32(a,uint32(b)+84)
z=dY+o
dZ=9605680
a7=5
if z==0{goto M
}
X=int32(*_u8(a,uint32(z)))
a8=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if X==a8{goto N
}
bc=a7
bd=a8
be=X
O:if bc==0{goto P
}
if base.I32_extend8_s(bd)<base.I32_extend8_s(be){goto Q
}
bf= -1
R:ae=bf
j:af=ae
k:if af==0{goto e
}
ag=0
Fn14607(m,l0,ag,ag,637,ag)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
e:bi= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=o
I=bi-o
if t==0{goto S
}
T:if F!=0{goto f
}
if I<=0{goto f
}
bk=8498094
bl=int32(*_i8(a,uint32(l1)))
d1=Fn14713(m,bl)
a=m.M
d2=int32(*(*int8)(unsafe.Add(a,_consts[72])))
d3=Fn14713(m,d2)
a=m.M
if d1==d3{goto U
}
br=l1
bs=bk
V:d7=int32(*_i8(a,uint32(br)))
d8=int32(*_i8(a,uint32(bs)))
if d8<d7{goto W
}
bt= -1
X:bu=bt
Y:if bu==0{goto f
}
bv=8941779
bw=int32(*_i8(a,uint32(l1)))
d9=Fn14713(m,bw)
a=m.M
ea=int32(*(*int8)(unsafe.Add(a,_consts[73])))
eb=Fn14713(m,ea)
a=m.M
if d9==eb{goto Z
}
bC=l1
bD=bv
aa:ef=int32(*_i8(a,uint32(bC)))
eg=int32(*_i8(a,uint32(bD)))
if eg<ef{goto ab
}
bE= -1
ac:bF=bE
ad:if bF==0{goto f
}
bG=8884994
bH=int32(*_i8(a,uint32(l1)))
eh=Fn14713(m,bH)
a=m.M
ei=int32(*(*int8)(unsafe.Add(a,_consts[74])))
ej=Fn14713(m,ei)
a=m.M
if eh==ej{goto ae
}
bN=l1
bO=bG
af:en=int32(*_i8(a,uint32(bN)))
eo=int32(*_i8(a,uint32(bO)))
if eo<en{goto ag
}
bP= -1
ah:bQ=bP
ai:if bQ==0{goto f
}
bR=8474633
bS=int32(*_i8(a,uint32(l1)))
ep=Fn14713(m,bS)
a=m.M
eq=int32(*(*int8)(unsafe.Add(a,_consts[75])))
er=Fn14713(m,eq)
a=m.M
if ep==er{goto aj
}
bY=l1
bZ=bR
ak:ev=int32(*_i8(a,uint32(bY)))
ew=int32(*_i8(a,uint32(bZ)))
if ew<ev{goto al
}
b0= -1
am:b1=b0
an:if b1==0{goto f
}
ap= *_i32(a,uint32(b)+84)
A=I
aq=bi+ap-1
ao:b2=int32(*_i8(a,uint32(aq)))
if b2<0{goto l
}
if A==0{goto l
}
b3=1
ex= *_i32(a,uint32(b2<<2)+uint32(_consts[76]))
if ex&8!=0{A=A-b3
aq=aq-b3
goto ao
}
l:b4=int32(*_i8(a,uint32(ap+o)))
if b4<0{goto ap
}
B=A
b5=b4
C=o
aq:ey=int32(*_u8(a,uint32(b5&255<<2)+uint32(_consts[76])))
if ey&8==0{goto ar
}
if B<=0{goto as
}
b6=1
b7=B-b6
b8=C+b6
b9=int32(*_i8(a,uint32(C+(ap+1))))
if 0<=b9{B=b7
b5=b9
C=b8
goto aq
}
D=b7
E=b8
g:ez= *_i32(a,uint32(l0)+uint32(_consts[77]))
eA= *_i32(a,uint32(b)+84)
eB=Fn14439(m,ez,eA+E,D)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
ca=eB
at: *_i32(a,uint32(l4))=t
return ca
h:eD= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,v,eD)
a=m.M
eE=m.ExcPending
if eE==0{return 0
}
a:return 0
y:cd= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,-1,cd)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto h
z:cf=int32(*_u8(a,uint32(v<<2)+uint32(_consts[76])))
if cf&8!=0{goto x
}
goto A
C:ci= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,-1,ci)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto H
D:ck=int32(*_u8(a,uint32(r<<2)+uint32(_consts[76])))
if ck&8!=0{goto B
}
goto E
G:J= *_i32(a,uint32(b)+92)
Fn14717(m,b,60)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
k= *_i32(a,uint32(l0)+68)
cm= *_i32(a,uint32(l0)+uint32(_consts[70]))
K=Fn14467(m,cm)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
Fn14717(m,k,K)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
as=K-37
w=34
i:cp= *_i32(a,uint32(l0)+uint32(_consts[70]))
s=Fn14467(m,cp)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if s== -1{n=w
goto c
}
if s==62{goto au
}
if int32(1)<<(uint(as)%32)&201326593!=0{goto av
}
au=1
aw:if au==0{goto m
}
if 127<uint32(s){goto m
}
cs=int32(*_u8(a,uint32(s<<2)+uint32(_consts[76])))
if cs&8!=0{n=w
goto c
}
m:Fn14717(m,k,s)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
switch s-34{case 0:goto n
default:goto i
case 5:goto o
}
c: *_i32(a,uint32(l4))=n
cS= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=J
az=cS-J
if az<=0{goto ax
}
cT= *_i32(a,uint32(l0)+uint32(_consts[77]))
cU= *_i32(a,uint32(b)+84)
cV=Fn14439(m,cT,cU+J,az)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
return cV
p:cQ= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,62,cQ)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
n=w
goto c
ay:cM= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,62,cM)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
ay=0
cO= *_i32(a,uint32(k)+60)
Fn14611(m,l0,cO,ay,649)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
n=ay
goto c
az:ax=0
cI= *_i32(a,uint32(k)+60)
Fn14611(m,l0,cI,ax,643)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,-1,cK)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
n=ax
goto c
au:at=K-37
if 27<uint32(at){goto p
}
if int32(1)<<(uint(at)%32)&201326593==0{goto p
}
Fn14717(m,k,62)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
n=w
goto c
av:au=base.B2i32(27<uint32(as))
goto aw
o:cF= *_i32(a,uint32(l0)+uint32(_consts[70]))
H=Fn14467(m,cF)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if H==62{goto ay
}
if H!= -1{goto aA
}
goto az
n:cu= *_i32(a,uint32(l0)+uint32(_consts[70]))
G=Fn14467(m,cu)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if G==62{goto aB
}
if G!= -1{goto aC
}
av=0
cx= *_i32(a,uint32(k)+60)
Fn14611(m,l0,cx,av,643)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,-1,cz)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
n=av
goto c
aB:cB= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,62,cB)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
aw=0
cD= *_i32(a,uint32(k)+60)
Fn14611(m,l0,cD,aw,649)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
n=aw
goto c
aC:Fn14717(m,k,G)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if G==34{w=39
goto i
}
goto n
aA:Fn14717(m,k,H)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if H==39{goto i
}
goto o
ax:return 0
I:f=aA
aB=u
i=u
e=u
aD:if t==0{goto aE
}
if f==t{p=i
q=e
goto d
}
switch f-60{case 0,2:goto aF
case 1:L=e
goto q
default:}
if f!=10{L=e
goto q
}
aF:L=e+1
q:if f==62{goto aG
}
aE=i
aH:c=aE
d=L
r:if f!=92{goto aI
}
dp= *_i32(a,uint32(l0)+uint32(_consts[70]))
aH=Fn14467(m,dp)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if aH==10{l=10
goto s
}
dr= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,aH,dr)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
l=92
s:aK=l<<2
dy=int32(*_u8(a,uint32(aK)+uint32(_consts[76])))
if dy&8!=0{goto aJ
}
if l2==0{goto aK
}
dK= *_i32(a,uint32(aK)+uint32(_consts[76]))
aN=c
aO=d
aP=dK
aQ=l
aL:N=aQ+int32(uint32(aP)>>1)&32
aR=aN
aS=aO
aM:Fn14717(m,b,N)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
j=N
g=aR
h=aS
b:dM= *_i32(a,uint32(l0)+uint32(_consts[70]))
aT=Fn14467(m,dM)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if aT!= -1{f=aT
aB=j
i=g
e=h
goto aD
}
aU=g
aV=h
goto J
aN:dw= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,62,dw)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
p=i
q=e
goto d
t:du= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,aD,du)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
aI= *(*int32)(unsafe.Add(a,_consts[78]))
if aI&8!=0{p=i
q=e
goto d
}
aJ=47
if l2!=0{aN=i
aO=e
aP=aI
aQ=aJ
goto aL
}
N=aJ
aR=i
aS=e
goto aM
aE:switch f-34{case 0,5:goto aO
default:c=i
d=e
goto r
case 13:case 26:goto aP
case 28:goto aN
}
de= *_i32(a,uint32(l0)+uint32(_consts[70]))
aD=Fn14467(m,de)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if aD!=62{goto t
}
dg=Fn14632(m,l0,l1)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if dg!=0{goto t
}
*_i32(a,uint32(l3))=1
di= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,62,di)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
p=i
q=e
goto d
aP:c8= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,60,c8)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
da= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,62,da)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc= *_i32(a,uint32(b)+60)
Fn14611(m,l0,dc,0,649)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
p=i
q=e
goto d
aO:c1= *_i32(a,uint32(l0)+uint32(_consts[70]))
aC=Fn14467(m,c1)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if aC!=62{goto aQ
}
Fn14717(m,b,f)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,62,c6)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
p=i
q=e
goto d
aQ:c3= *_i32(a,uint32(l0)+uint32(_consts[70]))
Fn14469(m,aC,c3)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
c=i
d=e
goto r
aG:aE=1
goto aH
aR:if uint32(f)<=127{l=f
goto s
}
Fn14717(m,b,f)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
j=f
g=c
h=d
goto b
aI:if f!=38{goto aR
}
x=38
Fn14717(m,b,x)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
Fn14736(m,l0,0)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if F!=0{j=x
g=c
h=d
goto b
}
aF= *_i32(a,uint32(b)+92)
if aF==0{j=x
g=c
h=d
goto b
}
dm= *_i32(a,uint32(b)+84)
aG=dm+aF-1
dn=int32(*_u8(a,uint32(aG)))
if dn!=10{j=x
g=c
h=d
goto b
}
do=32
*_u8(a,uint32(aG))=uint8(do)
j=x
g=c
h=d
goto b
aJ:if t==0{p=c
q=d
goto d
}
if F!=0{goto aS
}
if l!=10{goto u
}
dA=Fn14632(m,l0,l1)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if dA==0{goto u
}
dC= *_i32(a,uint32(b)+60)
Fn14611(m,l0,dC,0,614)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
j=10
g=c
h=d
goto b
aS:Fn14717(m,b,l)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
j=l
g=c
h=d
goto b
u:if aB!=32{goto aT
}
aM=32
dF=Fn14632(m,l0,l1)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
if dF==0{j=aM
g=c
h=d
goto b
}
dH= *_i32(a,uint32(b)+60)
Fn14611(m,l0,dH,0,656)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
j=aM
g=c
h=d
goto b
aT:aL=32
Fn14717(m,b,aL)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
j=aL
g=c
h=d
goto b
aK:Fn14717(m,b,l)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
j=l
g=c
h=d
goto b
K:dW= *_i32(a,uint32(b)+84)
y=dW+o
dX=9360642
aW=11
if y==0{goto aU
}
O=int32(*_u8(a,uint32(y)))
aX=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
if O==aX{goto aV
}
a1=aW
a2=aX
a3=O
aW:if a1==0{goto aX
}
if base.I32_extend8_s(a2)<base.I32_extend8_s(a3){goto aY
}
a4= -1
aZ:V=a4
v:W=V
w:if W==0{goto e
}
goto L
aU:if y!=0{goto a0
}
a5= -1
a1:if y!=dX{goto a2
}
a6=0
a3:W=a6
goto w
aV:P=y+1
Q=9360643
R=aW
aY=O
a4:S=0
if aY==S{V=S
goto v
}
if R==0{V=S
goto v
}
T=1
aZ=R-T
a0=int32(*_u8(a,uint32(Q)))
U=int32(*_u8(a,uint32(P)))
if a0==U{P=P+T
Q=Q+T
R=aZ
aY=U
goto a4
}
a1=aZ
a2=a0
a3=U
goto aW
aX:W=0
goto w
aY:a4=1
goto aZ
a0:a5=1
goto a1
a2:a6=a5
goto a3
M:if z!=0{goto a5
}
bg= -1
a6:if z!=dZ{goto a7
}
bh=0
a8:af=bh
goto k
N:Y=z+1
Z=9605681
aa=a7
a9=X
a9:ab=0
if a9==ab{ae=ab
goto j
}
if aa==0{ae=ab
goto j
}
ac=1
ba=aa-ac
bb=int32(*_u8(a,uint32(Z)))
ad=int32(*_u8(a,uint32(Y)))
if bb==ad{Y=Y+ac
Z=Z+ac
aa=ba
a9=ad
goto a9
}
bc=ba
bd=bb
be=ad
goto O
P:af=0
goto k
Q:bf=1
goto R
a5:bg=1
goto a6
a7:bh=bg
goto a8
S:bj=0
if I<=bj{ca=bj
goto at
}
goto T
f:D=I
E=o
goto g
U:bm=l1
bn=bk
bo=bl
ba:if bo&255==0{goto bb
}
bp=1
ah=bm+bp
bq=int32(*_i8(a,uint32(ah)))
d4=Fn14713(m,bq)
a=m.M
ai=bn+bp
d5=int32(*_i8(a,uint32(ai)))
d6=Fn14713(m,d5)
a=m.M
if d4==d6{bm=ah
bn=ai
bo=bq
goto ba
}
br=ah
bs=ai
goto V
bb:bu=0
goto Y
W:bt=1
goto X
Z:bx=l1
by=bv
bz=bw
bc:if bz&255==0{goto bd
}
bA=1
aj=bx+bA
bB=int32(*_i8(a,uint32(aj)))
ec=Fn14713(m,bB)
a=m.M
ak=by+bA
ed=int32(*_i8(a,uint32(ak)))
ee=Fn14713(m,ed)
a=m.M
if ec==ee{bx=aj
by=ak
bz=bB
goto bc
}
bC=aj
bD=ak
goto aa
bd:bF=0
goto ad
ab:bE=1
goto ac
ae:bI=l1
bJ=bG
bK=bH
be:if bK&255==0{goto bf
}
bL=1
al=bI+bL
bM=int32(*_i8(a,uint32(al)))
ek=Fn14713(m,bM)
a=m.M
am=bJ+bL
el=int32(*_i8(a,uint32(am)))
em=Fn14713(m,el)
a=m.M
if ek==em{bI=al
bJ=am
bK=bM
goto be
}
bN=al
bO=am
goto af
bf:bQ=0
goto ai
ag:bP=1
goto ah
aj:bT=l1
bU=bR
bV=bS
bg:if bV&255==0{goto bh
}
bW=1
an=bT+bW
bX=int32(*_i8(a,uint32(an)))
es=Fn14713(m,bX)
a=m.M
ao=bU+bW
et=int32(*_i8(a,uint32(ao)))
eu=Fn14713(m,et)
a=m.M
if es==eu{bT=an
bU=ao
bV=bX
goto bg
}
bY=an
bZ=ao
goto ak
bh:b1=0
goto an
al:b0=1
goto am
ap:D=A
E=o
goto g
ar:D=B
E=C
goto g
as:D=B
E=C
goto g
}
func Fn14745(m*base.Module)int32{a:=m.M
var ah,ai,aj,ak,al,am,b,an,ao,ap,s,aq,ar,as,at,au int32
var av,H,aw,ax,ay,az,i,aA,aB,aC,aD,aE,aF,aG,aH,d int32
var aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX int32
var aY,aZ,j,I,t,J,a0,K,a1,L,a2,a3,N,k,O,u int32
var P,a4,Q,a5,R,a6,a7,S,a8,a9,c,ba,bb,bc,bd,be int32
var bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu int32
var bv,T,bw,bx,e,by,v,bz,l,U,w,f,bA,bB,bC,V int32
var bD,W,bE,bF,bG,n,o,X,x,bH,y,Y,z,A,bI,Z int32
var bJ,aa,g,ab,bK,bL,p,q,ac,B,bM,C,ad,D,E,bN int32
var ae,bO,af,h,ag,bP,bQ,bR,bS,bT int32
var r,F,G int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ao,aq,as,au,aw,ay,aA,aC,aE,aG,aI,aK,aM,aO,aQ,aS
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aU,aW,aY,a8,ba,bc,be,bg,bi,bk,bm,bo,bq,bs,bu,bP
ah=m.G0
ai=m.G4
if ah-ai<65536{goto e
}
aj=m.G0
m.G0=aj-32
ak=27832196
al= *(*int32)(unsafe.Add(a,_consts[80]))
am= *_i32(a,uint32(al))
b=m.T0[am].(func(*base.Module,int32,int32)int32)(m,ak,6984)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
base.MemoryFill(m,b,int32(0),int32(6984))
*_i32(a,uint32(b)+uint32(_consts[77]))=27832196
ao=28159428
ap= *(*int32)(unsafe.Add(a,_consts[81]))
s=24
*(*int32)(unsafe.Add(a,_consts[81]))=ap|s
aq=28159416
ar= *(*int32)(unsafe.Add(a,_consts[82]))
*(*int32)(unsafe.Add(a,_consts[82]))=ar|s
as=28159424
at= *(*int32)(unsafe.Add(a,_consts[83]))
*(*int32)(unsafe.Add(a,_consts[83]))=at|s
au=28159504
av= *(*int32)(unsafe.Add(a,_consts[84]))
H=8
*(*int32)(unsafe.Add(a,_consts[84]))=av|H
aw=28159412
ax= *(*int32)(unsafe.Add(a,_consts[85]))
*(*int32)(unsafe.Add(a,_consts[85]))=ax|H
ay=28159556
az= *(*int32)(unsafe.Add(a,_consts[86]))
i=4
*(*int32)(unsafe.Add(a,_consts[86]))=az|i
aA=28159560
aB= *(*int32)(unsafe.Add(a,_consts[87]))
*(*int32)(unsafe.Add(a,_consts[87]))=aB|i
aC=28159608
aD= *(*int32)(unsafe.Add(a,_consts[88]))
*(*int32)(unsafe.Add(a,_consts[88]))=aD|i
aE=28159756
aF= *(*int32)(unsafe.Add(a,_consts[89]))
*(*int32)(unsafe.Add(a,_consts[89]))=aF|i
aG=28159568
aH= *(*int32)(unsafe.Add(a,_consts[90]))
d=133
*(*int32)(unsafe.Add(a,_consts[90]))=aH|d
aI=28159572
aJ= *(*int32)(unsafe.Add(a,_consts[91]))
*(*int32)(unsafe.Add(a,_consts[91]))=aJ|d
aK=28159576
aL= *(*int32)(unsafe.Add(a,_consts[92]))
*(*int32)(unsafe.Add(a,_consts[92]))=aL|d
aM=28159580
aN= *(*int32)(unsafe.Add(a,_consts[93]))
*(*int32)(unsafe.Add(a,_consts[93]))=aN|d
aO=28159584
aP= *(*int32)(unsafe.Add(a,_consts[94]))
*(*int32)(unsafe.Add(a,_consts[94]))=aP|d
aQ=28159588
aR= *(*int32)(unsafe.Add(a,_consts[95]))
*(*int32)(unsafe.Add(a,_consts[95]))=aR|d
aS=28159592
aT= *(*int32)(unsafe.Add(a,_consts[96]))
*(*int32)(unsafe.Add(a,_consts[96]))=aT|d
aU=28159596
aV= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[97]))=aV|d
aW=28159600
aX= *(*int32)(unsafe.Add(a,_consts[98]))
*(*int32)(unsafe.Add(a,_consts[98]))=aX|d
aY=28159604
aZ= *(*int32)(unsafe.Add(a,_consts[99]))
*(*int32)(unsafe.Add(a,_consts[99]))=aZ|d
j= -26
I=97
f:t=2
J=I&255<<(uint(t)%32)
a0= *_i32(a,uint32(J)+uint32(_consts[76]))
K=38
*_i32(a,uint32(J)+uint32(_consts[76]))=a0|K
a1=int32(*_u8(a,uint32(j)+uint32(_consts[100])))
L=a1<<(uint(t)%32)
a2= *_i32(a,uint32(L)+uint32(_consts[76]))
*_i32(a,uint32(L)+uint32(_consts[76]))=a2|K
a3=int32(*_u8(a,uint32(j)+uint32(_consts[101])))
N=j+t
if N!=0{j=N
I=a3
goto f
}
k= -26
O=65
g:u=2
P=O&255<<(uint(u)%32)
a4= *_i32(a,uint32(P)+uint32(_consts[76]))
Q=70
*_i32(a,uint32(P)+uint32(_consts[76]))=a4|Q
a5=int32(*_u8(a,uint32(k)+uint32(_consts[102])))
R=a5<<(uint(u)%32)
a6= *_i32(a,uint32(R)+uint32(_consts[76]))
*_i32(a,uint32(R)+uint32(_consts[76]))=a6|Q
a7=int32(*_u8(a,uint32(k)+uint32(_consts[103])))
S=k+u
if S!=0{k=S
O=a7
goto g
}
a8=28159764
a9= *(*int32)(unsafe.Add(a,_consts[104]))
c=128
*(*int32)(unsafe.Add(a,_consts[104]))=a9|c
ba=28159768
bb= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=bb|c
bc=28159772
bd= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=bd|c
be=28159776
bf= *(*int32)(unsafe.Add(a,_consts[107]))
*(*int32)(unsafe.Add(a,_consts[107]))=bf|c
bg=28159780
bh= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=bh|c
bi=28159784
bj= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=bj|c
bk=28159636
bl= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[110]))=bl|c
bm=28159640
bn= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=bn|c
bo=28159644
bp= *(*int32)(unsafe.Add(a,_consts[112]))
*(*int32)(unsafe.Add(a,_consts[112]))=bp|c
bq=28159648
br= *(*int32)(unsafe.Add(a,_consts[113]))
*(*int32)(unsafe.Add(a,_consts[113]))=br|c
bs=28159652
bt= *(*int32)(unsafe.Add(a,_consts[114]))
*(*int32)(unsafe.Add(a,_consts[114]))=bt|c
bu=28159656
bv= *(*int32)(unsafe.Add(a,_consts[115]))
*(*int32)(unsafe.Add(a,_consts[115]))=bv|c
base.MemoryFill(m,b+924,int32(0),int32(720))
T= *_i32(a,uint32(b)+uint32(_consts[77]))
bw= *_i32(a,uint32(T))
bx= *_i32(a,uint32(bw))
e=m.T0[bx].(func(*base.Module,int32,int32)int32)(m,T,32)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
r=0
*_i64(a,uint32(e)+24)=r
*_i64(a,uint32(e)+16)=r
*_i64(a,uint32(e)+8)=r
*_i64(a,uint32(e))=r
v=0
*_i32(a,uint32(e)+24)=v
*_i32(a,uint32(e)+16)=8
*_i32(a,uint32(e)+8)=65536
*_i32(a,uint32(b)+924)=e
base.MemoryFill(m,b+1644,v,int32(4812))
bz=m.G0
l=bz-16
m.G0=l
U=72
base.MemoryFill(m,b+U,v,int32(852))
w=U
f=24002304
h:bA= *_i32(a,uint32(f+12))
if bA==0{goto i
}
bC= *_i32(a,uint32(f+16))
V=bC
j: *_i32(a,uint32(l)+12)=V
Fn14592(m,b,f,w+b,l+12)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
W=w+4
if W!=488{w=W
f=f+32
goto h
}
Fn14576(m,b)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
m.G0=l+16
F=0
*_i64(a,uint32(b)+uint32(_consts[116]))=F
*_i64(a,uint32(b)+uint32(_consts[117]))=F
*_i64(a,uint32(b)+uint32(_consts[118]))=F
G= -1
*_i64(a,uint32(b)+uint32(_consts[119]))=G
*_i64(a,uint32(b)+uint32(_consts[120]))=G
*_i64(a,uint32(b)+uint32(_consts[121]))=G
bF= *_i32(a,uint32(b)+uint32(_consts[77]))
*_i32(a,uint32(b)+uint32(_consts[122]))=bF
bG= *(*int32)(unsafe.Add(a,_consts[123]))
if bG!=0{goto d
}
n=9221016
o=0
Fn37763(m)
a=m.M
X=Fn37989(m,n,61)
a=m.M
if n==X{goto k
}
x=X-n
bH=int32(*_u8(a,uint32(x)+uint32(_consts[124])))
if bH!=0{g=o
goto b
}
y= *(*int32)(unsafe.Add(a,_consts[125]))
if y==0{g=o
goto b
}
Y= *_i32(a,uint32(y))
if Y==0{g=o
goto b
}
z=Y
A=y+4
l:bI=Fn38000(m,n,z,x)
a=m.M
if bI==0{goto m
}
n:aa= *_i32(a,uint32(A))
if aa!=0{z=aa
A=A+4
goto l
}
g=o
b:ab=g
o:bK=Fn14775(m,ab)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK!=0{goto d
}
p=9283010
q=0
Fn37763(m)
a=m.M
ac=Fn37989(m,p,61)
a=m.M
if p==ac{goto p
}
B=ac-p
bM=int32(*_u8(a,uint32(B)+uint32(_consts[126])))
if bM!=0{h=q
goto c
}
C= *(*int32)(unsafe.Add(a,_consts[125]))
if C==0{h=q
goto c
}
ad= *_i32(a,uint32(C))
if ad==0{h=q
goto c
}
D=ad
E=C+4
q:bN=Fn38000(m,p,D,B)
a=m.M
if bN==0{goto r
}
s:af= *_i32(a,uint32(E))
if af!=0{D=af
E=E+4
goto q
}
h=q
c:ag=h
t:bP=Fn14775(m,ag)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
d:bR= *(*int32)(unsafe.Add(a,_consts[127]))
if bR==0{goto u
}
v: *_i32(a,uint32(b)+uint32(_consts[128]))=27832200
bT=m.G0
m.G0=bT+32
return b
e:base.Wasm_trap_unreachable()
for{}
a:return 0
i:bB= *_i32(a,uint32(f+28))
V=bB
goto j
k:ab=0
goto o
w:g=Z+1
goto b
m:Z=z+x
bJ=int32(*_u8(a,uint32(Z)))
if bJ==61{goto w
}
goto n
p:ag=0
goto t
x:h=ae+1
goto c
r:ae=D+B
bO=int32(*_u8(a,uint32(ae)))
if bO==61{goto x
}
goto s
u:bS= *(*int32)(unsafe.Add(a,_consts[20]))
*(*int32)(unsafe.Add(a,_consts[127]))=bS
goto v
}
func Fn14796(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var I,hl,r,bO,dx,dy,bP,l,hm,dz,dA,dB,J,aF,aG,hn int32
var ho,hp,dC,dD,bQ,bR,bS,dE,bT,dF,bU,dG,bV,aH,dH,hq int32
var hr,hs,ht,bW,bX,hu,hv,dI,w,i,e,bY,aI,dJ,bZ,hw int32
var dK,hx,dL,dM,dN,b0,dO,b1,aJ,hy,dP,aK,b2,K,dQ,dR int32
var dS,dT,dU,b3,b4,b5,aL,b6,dV,dW,b7,b8,dX,dY,b9,dZ int32
var d0,d1,ca,d,d2,hz,d3,d4,cb,d5,cc,cd,ce,b,j,cf int32
var d6,n,d7,d8,d9,ea,eb,cg,ch,ab,aM,aN,ci,aO,aP,hA int32
var ec,cj,ed,ac,aQ,hB,ee,ef,ad,aR,ck,eg,eh,ei,ej,ek int32
var cl,aS,L,aT,el,aU,hC,hD,hE,s,x,em,aV,cm,hF,cn int32
var ae,aW,aX,en,aY,hG,eo,ep,af,ag,eq,hH,er,es,ah,ai int32
var co,aZ,cp,a0,et,hI,eu,ev,a1,aj,cq,ew,ak,ex,ey,N int32
var O,ez,al,P,a2,a3,a4,a5,hJ,am,hK,an,hL,ao,hM,cr int32
var eA,eB,eC,a6,cs,ct,eD,eE,cu,eF,ap,cv,eG,a7,hN,eH int32
var cw,eI,eJ,eK,eL,hO,hP,a8,cx,eM,eN,eO,hQ,cy,eP,a9 int32
var eQ,cz,hR,hS,eR,hT,ba,bb,eS,bc,y,cA,eT,Q,hU,eU int32
var aq,eV,cB,bd,eW,o,ar,be,eX,R,z,S,T,cC,cD,hV int32
var eY,p,cE,eZ,bf,e0,e1,e2,e3,bg,cF,as,cG,e4,cH,e5 int32
var e6,e7,e8,e9,fa,at,cI,bh,cJ,bi,U,cK,fb,A,fc,fd int32
var fe,ff,cL,cM,fg,fh,fi,fj,cN,fk,fl,cO,fm,bj,bk,bl int32
var fn,fo,bm,bn,bo,V,hW,fp,B,C,t,k,cP,au,f,fq int32
var fr,av,q,fs,u,ft,aw,fu,hX,fv,fw,ax,bp,cQ,cR,fx int32
var fy,fz,hY,hZ,W,fA,fB,fC,h0,fD,bq,D,br,cS,fE,fF int32
var bs,fG,ay,fH,cT,fI,cU,cV,fJ,fK,bt,az,cW,fL,fM,fN int32
var cX,fO,v,fP,fQ,fR,cY,fS,fT,fU,fV,bu,cZ,fW,h1,h2 int32
var fX,fY,c0,bv,fZ,h3,E,f0,f1,h4,f2,h5,f3,f4,h6,h7 int32
var c1,c2,h8,bw,f5,f6,h9,ia,f7,f8,f9,c3,F,X,ga,c4 int32
var gb,bx,gc,c5,gd,c6,aA,aB,ib,ge,h,aC,c7,aD,gf,Y int32
var by,bz,ic,gg,gh,gi,id,bA,gj,ie,c8,gk,ig,gl,c9,ih int32
var gm,ii,ij,gn,gp,Z,ik,da,bB,gq,gr,gs,db,gt,gu,il int32
var gv,gw,gx,gy,im,in,bC,bD,dc,bE,dd,bF,gz,gA,gB,gC int32
var de,aE,bG,df,bH,gD,io,dg,gE,ip,iq,gF,ir,is,gG,dh int32
var gH,it,iu,di,iv,gI,gJ,dj,dk,gK,dl,gL,gM,bI,gN,gO int32
var dm,gP,dn,gQ,gR,gS,gT,do,gU,dp,gV,gW,dq,gX,dr,gY int32
var gZ,g0,g1,ds,G,g2,aa,g3,g4,dt,iw,bJ,g5,g6,g7,bK int32
var du,g8,bL,ix,dv,iy,iz,iA,iB,iC,g9,ha,hb,dw,hc,iD int32
var iE,iF,c int32
var iG,H,hd,bM,iH,he,hf,iI,bN,hg,iJ,hh,hi,hj,hk,g int64
_,_,_,_,_,_,_,_=hB,hJ,hK,hL,hM,hN,hU,ib
I=0
hl=m.G0
r=hl-16
m.G0=r
bO=(I-l5)&3
dx=l6-bO
if uint32(dx)<=uint32(l6){goto D
}
dy=I
E:if uint32(dy)<748{goto F
}
if 255<uint32(l3){goto G
}
bP=l5+bO
if uint32(bO)<=uint32(l6){goto H
}
l=0
I:hm=0
*_u8(a,uint32(l)+480)=uint8(hm)
dz=1
if uint32(l4+dz)<2{goto j
}
dA=3
dB=l4&dA
if uint32(dA)<=uint32(l4-1){goto J
}
bQ=dz
K:bR=bQ+l+480
bS=l4-bQ+1
dE=dB
L: *_u8(a,uint32(bR))=uint8(bS)
bT=1
dF=dE-bT
if dF!=0{bR=bR+bT
bS=bS-bT
dE=dF
goto L
}
j:if l3==0{goto k
}
bU=l+480
dG=0
if l3!=1{goto M
}
bX=dG
N:hu=int32(*_u8(a,uint32(l2+4+bX<<2)))
hv=int32(*_u8(a,uint32(bU+hu)))
*_u8(a,uint32(bP+493+bX))=uint8(hv)
k:if l1==0{c= -70
goto a
}
*_i32(a,uint32(r)+12)=12
dI=(0-l)&3
if dI!=0{goto O
}
w=l+493
if uint32(l3)<2{goto c
}
i=dI+l
e=i+400
bY=r+12
aI= *_i32(a,uint32(bY))
dJ=aI<<2+4
if dJ!=0{goto P
}
Q:if l3!=0{goto R
}
d1=0
*_i32(a,uint32(bY))=d1
ca=d1
S:if ca==l3{goto c
}
if ca==1{goto c
}
d=i+452
d2=6
hz= *_i32(a,uint32(r)+12)
d3=32-base.I32_clz(l3)
d4=33-base.I32_clz(hz)
if uint32(d3)<uint32(d4){goto T
}
cb=d4
U:d5=29-base.I32_clz(l3-1)
if uint32(d5)<uint32(d2){goto V
}
cc=d2
W:if uint32(cc)<uint32(cb){goto X
}
cd=cc
Y:if uint32(cd)<=5{goto Z
}
ce=cd
aa:if 12<=uint32(ce){goto ab
}
b=ce
ac:j= *_i32(a,uint32(r)+12)
cf=0
d6= -1
if b!=0{goto ad
}
n=11
ae:if uint32(n)<5{ba=d6
goto e
}
if 12<uint32(n){goto af
}
d7=32-base.I32_clz(l3)
d8=33-base.I32_clz(j)
if uint32(d7)<uint32(d8){goto ag
}
d9=d8
ah:if uint32(n)<uint32(d9){ba=d6
goto e
}
ea=1
eb=int32(uint32(l3)>>(uint(n)%32))
iG=base.I64_div_u_s(int64(4611686018427387904),base.I64_extend_i32_u(l3))
H=base.I64_extend_i32_u(62-n)
cg=int32(1)<<(uint(n)%32)
ch=e
ab=d
aM=cg
aN=cf
ci=cf
aO=cf
ai:aP= *_i32(a,uint32(ch))
if aP==l3{ba=0
goto e
}
if aP==0{goto aj
}
if uint32(aP)<=uint32(eb){goto ak
}
hd=iG*base.I64_extend_i32_u(aP)
bM=int64(uint64(hd)>>(uint(H)%64))
if 7<uint64(bM){goto al
}
ec=base.I32_wrap_i64(bM)
iH=int64(*_u32(a,uint32(ec<<2)+uint32(_consts[129])))
cj=base.B2i32(uint64(iH<<(uint(H-20)%64))<uint64(hd-bM<<(uint(H)%64)))+ec
am: *_u16(a,uint32(ab))=uint16(cj)
ed=65535
ac=cj&ed
aQ=aO&ed
hB=base.B2i32(uint32(aQ)<uint32(ac))
if uint32(aQ)<uint32(ac){goto an
}
ee=aQ
ao:if uint32(aQ)<uint32(ac){goto ap
}
ef=aN
aq:ad=aM-ac
aR=ef
ck=ee
l:eg=ci+1
if uint32(eg)<=uint32(j){ch=ch+4
ab=ab+2
aM=ad
aN=aR
ci=eg
aO=ck
goto ai
}
eh=1
ei=d+aR<<(uint(eh)%32)
ej=int32(*_i16(a,uint32(ei)))
if ej>>(uint(eh)%32)<=0-ad{goto ar
}
hT=ej+ad
*_u16(a,uint32(ei))=uint16(hT)
d:ba=n
e:bb=ba
m:if 4294967176<uint32(bb){c=bb
goto a
}
eS=1
bc=l0+eS
y=l1-eS
cA= *_i32(a,uint32(r)+12)
if 12<uint32(b){goto as
}
if uint32(b)<5{goto at
}
eT=3
if cA!=0{goto au
}
Q=512
av:hU=base.B2i32(uint32(Q)<=uint32(y))
eU=0
aq=cA+1
if aq==eU{B= -1
goto b
}
eV=bc+y
cB=eV-2
bd=1
eW=bd<<(uint(b)%32)
o=eU
ar=int32(int64(eW)|int64(bd))
be=b+bd
eX=bd
R=b-5
z=4
S=bc
T=eW
aw:if eX&1!=0{goto ax
}
if uint32(aq)<=uint32(o){p=o
goto n
}
cC=d+o<<1
cD=o
ay:hV=int32(*_u16(a,uint32(cC)))
if hV!=0{p=cD
goto n
}
eY=cD+1
if aq!=eY{cC=cC+2
cD=eY
goto ay
}
bm=ar
bn=R
bo=z
V=S
f:hW=base.I32_div_s(bo+7,int32(8))
if bm!=1{B= -1
goto b
}
if uint32(Q)<=uint32(y){goto o
}
if uint32(V)<=uint32(eV-2){goto o
}
B= -70
b:C=B
p:if 4294967176<uint32(C){goto az
}
t= *_i32(a,uint32(r)+12)
k=i+236
cP=t+2
hk=1
if uint64(base.I64_extend_i32_u(int32(164)))<uint64((base.I64_extend_i32_u(cP)+hk<<(uint(base.I64_extend_i32_u(b))%64))<<(uint(hk)%64)&-4+8){goto aA
}
au=1
f=au<<(uint(b)%32)
fq=3
fr=int32(uint32(f)>>(uint(au)%32))
av=int32(uint32(f)>>(uint(fq)%32))+fr+fq
q=f-au
fs=k+t<<(uint(au)%32)
u=fs+4
*_u16(a,uint32(i)+2)=uint16(t)
*_u16(a,uint32(i))=uint16(b)
ft=0
*_u16(a,uint32(k))=uint16(ft)
aw=t+au
if aw==ft{goto aB
}
fv=2
if uint32(cP)<=uint32(fv){goto aC
}
fw=cP
aD:ax=k
bp=q
cQ=d
cR=0
aE:fx=int32(*_u16(a,uint32(ax)))
fy=int32(*_u16(a,uint32(cQ)))
if fy==65535{goto aF
}
hZ=fy+fx
*_u16(a,uint32(ax+2))=uint16(hZ)
W=bp
aG:fA=2
fB=cR+1
if fw-1!=fB{ax=ax+fA
bp=W
cQ=cQ+fA
cR=fB
goto aE
}
fC=1
h0=int32(int64(f)+int64(fC))
*_u16(a,uint32(k+aw<<(uint(fC)%32)))=uint16(h0)
if W!=q{goto aH
}
fJ=k+int32(int64(f)+int64(t<<1))
fK=0
bt=fK
g=0
az=fK
aI: *_i64(a,uint32(az+int32(int64(f)+int64(u))))=g
cW=int32(*_i16(a,uint32(d+bt<<1)))
if cW<9{goto q
}
fL=cW-9
fM=int32(uint32(fL)>>3)+1
fN=fM&7
if 56<=uint32(fL){goto aJ
}
fR=8
aK:cY=fJ+4+(fR+az)
fS=fN
aL: *_i64(a,uint32(cY))=g
fT=fS-1
if fT!=0{cY=cY+8
fS=fT
goto aL
}
q:if t!=bt{bt=bt+1
g=g+72340172838076673
az=az+cW
goto aI
}
aM:fU=1
fV=0
bu=fV
cZ=fV
aN:fW=cZ+(k+int32(int64(f)+int64(t<<(uint(fU)%32))))
h1=int32(*_u8(a,uint32(fW+4)))
*_u8(a,uint32(u+bu&q))=uint8(h1)
h2=int32(*_u8(a,uint32(fW+5)))
*_u8(a,uint32(u+(bu+av)&q))=uint8(h2)
fX=cZ+2
if uint32(fX)<uint32(f){bu=(bu+av<<(uint(fU)%32))&q
cZ=fX
goto aN
}
aO:if b!=0{goto aP
}
fY=1
aQ:c0=i+4
if q==0{goto aR
}
bv=0
aS:fZ=bv+fs
h3=int32(*_u8(a,uint32(fZ+4)))
E=1
f0=k+h3<<(uint(E)%32)
f1=int32(*_u16(a,uint32(f0)))
h4=f1+E
*_u16(a,uint32(f0))=uint16(h4)
f2=int32(int64(bv)+int64(f))
*_u16(a,uint32(c0+f1<<(uint(E)%32)))=uint16(f2)
h5=int32(*_u8(a,uint32(fZ+5)))
f3=k+h5<<(uint(E)%32)
f4=int32(*_u16(a,uint32(f3)))
h6=f4+E
*_u16(a,uint32(f3))=uint16(h6)
h7=f2+E
*_u16(a,uint32(c0+f4<<(uint(E)%32)))=uint16(h7)
c1=bv+2
if f&-2!=c1{bv=c1
goto aS
}
if b!=0{goto aT
}
c2=c1
aU:h8=int32(*_u8(a,uint32(c2+u)))
bw=1
f5=k+h8<<(uint(bw)%32)
f6=int32(*_u16(a,uint32(f5)))
h9=f6+bw
*_u16(a,uint32(f5))=uint16(h9)
ia=c2+bw
*_u16(a,uint32(c0+f6<<(uint(bw)%32)))=uint16(ia)
aT:f7=1
if uint32(aw)<=uint32(f7){goto aV
}
f8=aw
aW:f9=b<<16-f
c3=d
F=fY<<2+i+8
X=0
ga=f8
aX:c4=int32(*_u16(a,uint32(c3)))
switch c4{case 0:goto aY
case 1:goto aZ
default:}
if c4!=65535{goto a0
}
aZ: *_i32(a,uint32(F))=f9
gb=1
*_i32(a,uint32(F-4))=X-gb
c5=X+gb
r:gd=ga-1
if gd!=0{c3=c3+2
F=F+8
X=c5
ga=gd
goto aX
}
c6=0
a1:if 4294967176<uint32(c6){c=c6
goto a
}
aA=bc+C
aB=y-C
ib=base.B2i32(uint32(l3+int32(uint32(l3)>>7)+8)<=uint32(aB))
if uint32(l3)<3{G=I
goto g
}
if uint32(aB)<5{G=I
goto g
}
ge=4
h=aA+aB-ge
aC=i+ge
c7=1
aD=int32(*_u16(a,uint32(i)))
if aD!=0{goto a2
}
gf=c7
a3:Y=aC+gf<<2
by=l3+w
bz=1
ic=int32(*_u8(a,uint32(by-bz)))
gg=Y+ic<<3
gh= *_i32(a,uint32(gg)+4)
gi=gh+32768
id= *_i32(a,uint32(gg))
bA=int32(*_u16(a,uint32(aC+(gi&-65536-gh)>>(uint(int32(uint32(gi)>>16))%32)<<(uint(bz)%32)+id<<(uint(bz)%32))))
if l3&bz!=0{goto a4
}
gu=by-2
il=int32(*_u8(a,uint32(gu)))
gv=Y+il<<3
gw= *_i32(a,uint32(gv)+4)
gx=gw+32768
gy=1
im= *_i32(a,uint32(gv))
in=int32(*_u16(a,uint32(aC+(gx&-65536-gw)>>(uint(int32(uint32(gx)>>16))%32)<<(uint(gy)%32)+im<<(uint(gy)%32))))
bC=aA
bD=gu
dc=bA
bE=I
dd=in
bF=0
s:gz=65535
gA=dd&gz
gB=dc&gz
if uint32(w)<uint32(bD){goto a5
}
dm=bC
gP=gB
dn=bF
gQ=gA
gR=bE
a6:gS= *_i32(a,uint32(aD<<2)+uint32(_consts[130]))
gT=int32(int64(gS&gP<<(uint(dn)%32))|int64(gR))
*_i32(a,uint32(dm))=gT
do=dn+aD
gU=dm+int32(uint32(do)>>3)
if uint32(h)<uint32(gU){goto a7
}
dp=gU
a8:gV=do&7
gW=int32(int64(int32(uint32(gT)>>(uint(do&131064)%32)))|int64(gS&gQ<<(uint(gV)%32)))
*_i32(a,uint32(dp))=gW
dq=gV+aD
gX=dp+int32(uint32(dq)>>3)
if uint32(h)<uint32(gX){goto a9
}
dr=gX
ba:gY=1
gZ=dq&7
*_i32(a,uint32(dr))=int32(int64(int32(uint32(gW)>>(uint(dq&131064)%32)))|int64(gY<<(uint(gZ)%32)))
g0=gZ+gY
g1=dr+int32(uint32(g0)>>3)
if uint32(h)<uint32(g1){goto bb
}
ds=g1
bc:if uint32(h)<=uint32(ds){G=I
goto g
}
G=base.B2i32(g0&7!=0)-aA+ds
g:if 4294967177<=uint32(G){goto bd
}
g2=G+C
if G!=0{goto be
}
aa=0
bf:if 4294967176<uint32(aa){c=g2
goto a
}
if uint32(aa)<2{goto c
}
if uint32(int32(uint32(l3)>>1))<=uint32(aa){goto c
}
*_u8(a,uint32(l0))=uint8(aa)
c=aa+1
a:m.G0=r+16
return c
D:dy=dx
goto E
F:c= -1
goto a
G:c= -46
goto a
H:l=bP
goto I
J:J=l4
aF=0
bg:aG=aF+l
hn=J-3
*_u8(a,uint32(aG+484))=uint8(hn)
ho=J-2
*_u8(a,uint32(aG+483))=uint8(ho)
hp=J-1
*_u8(a,uint32(aG+482))=uint8(hp)
*_u8(a,uint32(aG+481))=uint8(J)
dC=4
dD=aF+dC
if l4&-4!=dD{J=J-dC
aF=dD
goto bg
}
if dB==0{goto j
}
bQ=aF+5
goto K
M:bV=dG
aH=l2+8
bh:dH=bV+bP
hq=int32(*_u8(a,uint32(aH-4)))
hr=int32(*_u8(a,uint32(bU+hq)))
*_u8(a,uint32(dH+493))=uint8(hr)
hs=int32(*_u8(a,uint32(aH)))
ht=int32(*_u8(a,uint32(bU+hs)))
*_u8(a,uint32(dH+494))=uint8(ht)
bW=bV+2
if l3&254!=bW{bV=bW
aH=aH+8
goto bh
}
if l3&1==0{goto k
}
bX=bW
goto N
O:c= -1
goto a
c:if 128<uint32(l3){goto bi
}
g3=1
g4=int32(uint32(l3+g3)>>(uint(g3)%32))
if uint32(l1)<=uint32(g4){c= -70
goto a
}
dt=g4+1
iw=l3+127
*_u8(a,uint32(l0))=uint8(iw)
bJ=0
*_u8(a,uint32(l3+w))=uint8(bJ)
if l3==bJ{c=dt
goto a
}
g5=1
g6=l3-g5
g7=int32(uint32(g6)>>(uint(g5)%32))
if g7!=0{goto bj
}
dw=bJ
bk:hc=dw+w
iD=int32(*_u8(a,uint32(hc)))
iE=int32(*_u8(a,uint32(hc)+1))
iF=iD<<4+iE
*_u8(a,uint32(l0+int32(uint32(dw)>>1))+1)=uint8(iF)
c=dt
goto a
P:base.MemoryFill(m,e,int32(0),dJ)
goto Q
R:bZ=w
bl:hw=int32(*_u8(a,uint32(bZ)))
dK=e+hw<<2
hx= *_i32(a,uint32(dK))
dL=1
*_i32(a,uint32(dK))=hx+dL
dM=bZ+dL
if uint32(dM)<uint32(w+l3){bZ=dM
goto bl
}
dN=2
b0=e+aI<<(uint(dN)%32)
dO=aI+dN
b1=aI+1
bm:aJ=dO-1
hy= *_i32(a,uint32(b0))
if hy==0{b0=b0-4
dO=aJ
b1=b1+3
goto bm
}
dP=aJ-1
*_i32(a,uint32(bY))=dP
aK=0
if 3<=uint32(dP){goto bn
}
dV=aK
dW=aK
bo:b7=dV
b8=e+dW<<2
dX=b1&3
bp:dY= *_i32(a,uint32(b8))
if uint32(b7)<uint32(dY){goto bq
}
b9=b7
br:dZ=dX-1
if dZ!=0{b7=b9
b8=b8+4
dX=dZ
goto bp
}
d0=b9
bs:ca=d0
goto S
bn:b2=aK
K=e
dQ=aK
bt:dR= *_i32(a,uint32(K+12))
dS= *_i32(a,uint32(K+8))
dT= *_i32(a,uint32(K+4))
dU= *_i32(a,uint32(K))
if uint32(b2)<uint32(dU){goto bu
}
b3=b2
bv:if uint32(b3)<uint32(dT){goto bw
}
b4=b3
bx:if uint32(b4)<uint32(dS){goto by
}
b5=b4
bz:if uint32(b5)<uint32(dR){goto bA
}
aL=b5
bB:b6=dQ+4
if aJ&-4!=b6{b2=aL
K=K+16
dQ=b6
goto bt
}
if aJ&3==0{d0=aL
goto bs
}
dV=aL
dW=b6
goto bo
bu:b3=dU
goto bv
bw:b4=dT
goto bx
by:b5=dS
goto bz
bA:aL=dR
goto bB
bq:b9=dY
goto br
T:cb=d3
goto U
V:cc=d5
goto W
X:cd=cb
goto Y
Z:ce=5
goto aa
ab:b=12
goto ac
ad:n=b
goto ae
af:bb= -44
goto m
ag:d9=d7
goto ah
aj:hA=0
*_u16(a,uint32(ab))=uint16(hA)
ad=aM
aR=aN
ck=aO
goto l
ak: *_u16(a,uint32(ab))=uint16(ea)
ad=aM-1
aR=aN
ck=aO
goto l
al:cj=base.I32_wrap_i64(bM)
goto am
an:ee=ac
goto ao
ap:ef=ci
goto aq
ar:ek=int32(uint32(l3*3)>>(uint(n+1)%32))
cl=e
aS=l3
L=d
aT=0
el= -1
bC:aU= *_i32(a,uint32(cl))
if aU==0{goto bD
}
if uint32(aU)<=uint32(eb){goto bE
}
if uint32(aU)<=uint32(ek){goto bF
}
hE=65534
*_u16(a,uint32(L))=uint16(hE)
s=aS
x=aT
t:em=el+1
if j!=em{cl=cl+4
aS=s
L=L+2
aT=x
el=em
goto bC
}
aV=cg-x
if aV==0{goto d
}
cm=j+1
hF=base.I32_div_u_s(s,aV)
if uint32(ek)<uint32(hF){goto bG
}
cq=s
ew=x
ak=aV
bH:if ew==cm{goto bI
}
if cq==0{goto bJ
}
he= -1
hf=he<<(uint(H-1)%64)^he
iI=base.I64_div_u_s(hf+base.I64_extend_i32_u(ak)<<(uint(H)%64),base.I64_extend_i32_u(cq))
a9=d
eQ=0
cz=e
bN=hf
bK:hR=int32(*_u16(a,uint32(a9)))
if hR==65534{goto bL
}
hj=bN
bM:eR=eQ+1
if uint32(eR)<=uint32(j){a9=a9+2
eQ=eR
cz=cz+4
bN=hj
goto bK
}
goto d
bD:hC=0
*_u16(a,uint32(L))=uint16(hC)
s=aS
x=aT
goto t
u:s=aS-aU
x=aT+1
goto t
bE: *_u16(a,uint32(L))=uint16(ea)
goto u
bF:hD=1
*_u16(a,uint32(L))=uint16(hD)
goto u
bG:cn=base.I32_div_u_s(s*3,aV<<1)
if j==0{goto bN
}
ae=d
aW=s
aX=e
en=0
aY=x
bO:hG=int32(*_u16(a,uint32(ae)))
if hG!=65534{af=aW
ag=aY
goto v
}
eo= *_i32(a,uint32(aX))
if uint32(cn)<uint32(eo){af=aW
ag=aY
goto v
}
ep=1
*_u16(a,uint32(ae))=uint16(ep)
af=aW-eo
ag=aY+ep
v:eq=ae+2
hH=int32(*_u16(a,uint32(eq)))
if hH!=65534{ah=af
ai=ag
goto w
}
er= *_i32(a,uint32(aX+4))
if uint32(cn)<uint32(er){ah=af
ai=ag
goto w
}
es=1
*_u16(a,uint32(eq))=uint16(es)
ah=af-er
ai=ag+es
w:co=en+2
if(j+1)&-2!=co{ae=ae+4
aW=ah
aX=aX+8
en=co
aY=ai
goto bO
}
if j&1!=0{a1=ah
aj=ai
goto h
}
aZ=ah
cp=co
a0=ai
bP:et=d+cp<<1
hI=int32(*_u16(a,uint32(et)))
if hI!=65534{a1=aZ
aj=a0
goto h
}
eu= *_i32(a,uint32(e+cp<<2))
if uint32(cn)<uint32(eu){a1=aZ
aj=a0
goto h
}
ev=1
*_u16(a,uint32(et))=uint16(ev)
a1=aZ-eu
aj=a0+ev
h:cq=a1
ew=aj
ak=cg-aj
goto bH
bN:aZ=s
cp=0
a0=x
goto bP
bI:ex=3
ey=cm&ex
N=0
if uint32(ex)<=uint32(j){goto bQ
}
ct=N
eD=N
eE=N
bR:cu=ct
eF=eD
ap=eE
cv=e+ct<<2
eG=ey
bS:a7= *_i32(a,uint32(cv))
hN=base.B2i32(uint32(ap)<uint32(a7))
if uint32(ap)<uint32(a7){goto bT
}
eH=ap
bU:if uint32(ap)<uint32(a7){goto bV
}
cw=eF
bW:eI=1
eJ=eG-eI
if eJ!=0{cu=cu+eI
eF=cw
ap=eH
cv=cv+4
eG=eJ
goto bS
}
eK=cw
bX:eL=d+eK<<1
hO=int32(*_u16(a,uint32(eL)))
hP=hO+ak
*_u16(a,uint32(eL))=uint16(hP)
goto d
bQ:O=N
ez=N
al=N
P=e
bY:a2= *_i32(a,uint32(P+12))
a3= *_i32(a,uint32(P+8))
a4= *_i32(a,uint32(P+4))
a5= *_i32(a,uint32(P))
hJ=base.B2i32(uint32(al)<uint32(a5))
if uint32(al)<uint32(a5){goto bZ
}
am=al
b0:hK=base.B2i32(uint32(am)<uint32(a4))
if uint32(am)<uint32(a4){goto b1
}
an=am
b2:hL=base.B2i32(uint32(an)<uint32(a3))
if uint32(an)<uint32(a3){goto b3
}
ao=an
b4:hM=base.B2i32(uint32(ao)<uint32(a2))
if uint32(ao)<uint32(a2){goto b5
}
cr=ao
b6:if uint32(al)<uint32(a5){goto b7
}
eA=ez
b8:if uint32(am)<uint32(a4){goto b9
}
eB=eA
ca:if uint32(an)<uint32(a3){goto cb
}
eC=eB
cc:if uint32(ao)<uint32(a2){goto cd
}
a6=eC
ce:cs=O+4
if cs!=cm&-4{O=cs
ez=a6
al=cr
P=P+16
goto bY
}
if ey==0{eK=a6
goto bX
}
ct=cs
eD=a6
eE=cr
goto bR
bZ:am=a5
goto b0
b1:an=a4
goto b2
b3:ao=a3
goto b4
b5:cr=a2
goto b6
b7:eA=O
goto b8
b9:eB=O+1
goto ca
cb:eC=O+2
goto cc
cd:a6=O+3
goto ce
bT:eH=a7
goto bU
bV:cw=cu
goto bW
bJ:if ak==0{goto d
}
a8=0
cx=ak
cf:eM=d+a8<<1
eN=int32(*_i16(a,uint32(eM)))
if 0<eN{goto cg
}
cy=cx
ch:if a8!=j{goto ci
}
eP=0
cj:if cy!=0{a8=eP
cx=cy
goto cf
}
goto d
cg:eO=1
hQ=eN+eO
*_u16(a,uint32(eM))=uint16(hQ)
cy=cx-eO
goto ch
ci:eP=a8+1
goto cj
bL:hg=int64(uint64(bN)>>(uint(H)%64))
iJ=int64(*_u32(a,uint32(cz)))
hh=iI*iJ+bN
hi=int64(uint64(hh)>>(uint(H)%64))
if hg!=hi{hS=base.I32_wrap_i64(hi)-base.I32_wrap_i64(hg)
*_u16(a,uint32(a9))=uint16(hS)
hj=hh
goto bM
}
bb= -1
goto m
as:C= -44
goto p
at:C= -1
goto p
au:Q=int32(uint32(b*(cA+1)+6)>>(uint(eT)%32))+eT
goto av
x:B=fp
goto b
i:cK=int32(*_i16(a,uint32(d+bh<<1)))
fb=cK>>31
A=ar+(fb-(fb^cK))
if A<=0{fp= -1
goto x
}
fc=1
fd=ar^ -1+T<<(uint(fc)%32)
fe=cK+fc
if T<=fe{goto ck
}
ff=0
cl:cL=ff+fe
cM=be+bi-base.B2i32(cL<fd)
if A<T{goto cm
}
fk=be
fl=T
cn:cO=int32(int64(cJ)+int64(cL<<(uint(bi)%32)))
if cM<17{goto co
}
if uint32(Q)<=uint32(y){goto y
}
if uint32(U)<=uint32(cB){goto y
}
B= -70
goto b
ax:bh=o
cJ=R
bi=z
U=S
goto i
n:if p==aq{goto cp
}
if uint32(p)<uint32(o+24){goto cq
}
cE=o
eZ=R
bf=S
cr:if uint32(Q)<=uint32(y){goto z
}
if uint32(bf)<=uint32(cB){goto z
}
B= -70
goto b
cp:bm=ar
bn=R
bo=z
V=S
goto f
A:if uint32(bg+3)<=uint32(p){goto cs
}
e9=bg
fa=cF
at=z
ct:cI=int32(int64((p-e9)<<(uint(at)%32))+int64(fa))
if at<15{goto cu
}
if uint32(Q)<=uint32(y){goto B
}
if uint32(as)<=uint32(cB){goto B
}
B= -70
goto b
cq:bg=o
cF=R
as=S
goto A
cv:bg=e3
cF=e2
as=e1
goto A
z:e0=int32(int64(eZ)+int64(int32(65535)<<(uint(z)%32)))
*_u16(a,uint32(bf))=uint16(e0)
e1=bf+2
e2=int32(uint32(e0)>>16)
e3=cE+24
if uint32(cE+48)<=uint32(p){cE=e3
eZ=e2
bf=e1
goto cr
}
goto cv
cs:cG=bg
e4=cF
cH=z
cw:e5=3
e6=int32(int64(e5<<(uint(cH)%32))+int64(e4))
e7=cG+e5
e8=cH+2
if uint32(cG+6)<=uint32(p){cG=e7
e4=e6
cH=e8
goto cw
}
e9=e7
fa=e6
at=e8
goto ct
cu:bh=p
cJ=cI
bi=at+2
U=as
goto i
B: *_u16(a,uint32(as))=uint16(cI)
bh=p
cJ=int32(uint32(cI)>>16)
bi=at-14
U=as+2
goto i
ck:ff=fd
goto cl
cm:fg=be
fh=T
cx:fi=1
fj=fg-fi
cN=fh>>(uint(fi)%32)
if A<cN{fg=fj
fh=cN
goto cx
}
fk=fj
fl=cN
goto cn
co:bj=cO
bk=U
bl=cM
cy:fn=bh+1
if uint32(aq)<=uint32(fn){bm=A
bn=bj
bo=bl
V=bk
goto f
}
fo=1
if A!=fo{o=fn
ar=A
be=fk
eX=base.B2i32(cL!=fo)
R=bj
z=bl
S=bk
T=fl
goto aw
}
bm=A
bn=bj
bo=bl
V=bk
goto f
y: *_u16(a,uint32(U))=uint16(cO)
fm=16
bj=int32(uint32(cO)>>(uint(fm)%32))
bk=U+2
bl=cM-fm
goto cy
o: *_u16(a,uint32(V))=uint16(bn)
fp=V+hW-bc
goto x
az:c=C
goto a
aA:c6= -44
goto a1
aB:fu=1
hX=int32(int64(f)+int64(fu))
*_u16(a,uint32(k+aw<<(uint(fu)%32)))=uint16(hX)
goto aM
aC:fw=fv
goto aD
aF:fz=1
hY=fx+fz
*_u16(a,uint32(ax+2))=uint16(hY)
*_u8(a,uint32(bp+u))=uint8(cR)
W=bp-fz
goto aG
aH:fD=0
bq=fD
D=fD
cz:br=int32(*_i16(a,uint32(d+D<<1)))
if br<=0{cV=bq
goto C
}
if br!=1{goto cA
}
cT=bq
cB: *_u8(a,uint32(cT+u))=uint8(D)
fI=cT
cC:cU=(fI+av)&q
if uint32(W)<uint32(cU){fI=cU
goto cC
}
cV=cU
C:if t!=D{bq=cV
D=D+1
goto cz
}
goto aO
cA:cS=bq
fE=0
cD: *_u8(a,uint32(cS+u))=uint8(D)
fF=cS
cE:bs=(fF+av)&q
if uint32(W)<uint32(bs){fF=bs
goto cE
}
*_u8(a,uint32(bs+u))=uint8(D)
fG=bs
cF:ay=(fG+av)&q
if uint32(W)<uint32(ay){fG=ay
goto cF
}
fH=fE+2
if fH!=br&32766{cS=ay
fE=fH
goto cD
}
if br&1==0{cV=ay
goto C
}
cT=ay
goto cB
aJ:cX=0
fO=fM&1073741816
cG:v=cX+(az+fJ)
*_i64(a,uint32(v+68))=g
*_i64(a,uint32(v+60))=g
*_i64(a,uint32(v+52))=g
*_i64(a,uint32(v+44))=g
*_i64(a,uint32(v+36))=g
*_i64(a,uint32(v+28))=g
*_i64(a,uint32(v+20))=g
*_i64(a,uint32(v+12))=g
fP=cX- -64
fQ=fO-8
if fQ!=0{cX=fP
fO=fQ
goto cG
}
if fN==0{goto q
}
fR=fP+8
goto aK
aP:fY=fr
goto aQ
aR:c2=0
goto aU
aV:f8=f7
goto aW
a0:bx=base.I32_extend16_s(c4)
*_i32(a,uint32(F-4))=X-bx
gc=b-31+base.I32_clz(bx-1)
*_i32(a,uint32(F))=gc<<16-bx<<(uint(gc)%32)
c5=X+bx
goto r
aY: *_i32(a,uint32(F))=f9+65536
c5=X
goto r
a2:gf=c7<<(uint(aD-c7)%32)
goto a3
a4:gj=2
ie=int32(*_u8(a,uint32(by-gj)))
c8=3
gk=Y+ie<<(uint(c8)%32)
ig= *_i32(a,uint32(gk))
gl= *_i32(a,uint32(gk)+4)
c9=by-c8
ih=int32(*_u8(a,uint32(c9)))
gm=Y+ih<<(uint(c8)%32)
ii= *_i32(a,uint32(gm))
ij= *_i32(a,uint32(gm)+4)
gn=ij+bA
gp=16
Z=int32(uint32(gn)>>(uint(gp)%32))
ik= *_i32(a,uint32(Z<<(uint(gj)%32))+uint32(_consts[130]))
da=ik&bA
*_i32(a,uint32(aA))=da
bB=1
gq=int32(*_u16(a,uint32(aC+int32(uint32(bA)>>(uint(Z)%32))<<(uint(bB)%32)+ii<<(uint(bB)%32))))
gr=gl+32768
gs=int32(*_u16(a,uint32(aC+(gr&-65536-gl)>>(uint(int32(uint32(gr)>>(uint(gp)%32)))%32)<<(uint(bB)%32)+ig<<(uint(bB)%32))))
db=aA+int32(uint32(gn)>>19)
if uint32(l3+int32(uint32(l3)>>7)+8)<=uint32(aB){goto cH
}
if uint32(h)<uint32(db){goto cI
}
gt=db
cJ:bC=gt
bD=c9
dc=gs
bE=int32(uint32(da)>>(uint(Z&65528)%32))
dd=gq
bF=Z&7
goto s
cH:bC=db
bD=c9
dc=gs
bE=int32(uint32(da)>>(uint(Z&65528)%32))
dd=gq
bF=Z&7
goto s
cI:gt=h
goto cJ
a5:gC=i+4
de=bC
aE=bD-2
bG=gB
df=bF
bH=gA
gD=bE
cK:io=int32(*_u8(a,uint32(aE+1)))
dg=3
gE=Y+io<<(uint(dg)%32)
ip= *_i32(a,uint32(gE))
iq=int32(*_u8(a,uint32(aE)))
gF=Y+iq<<(uint(dg)%32)
ir= *_i32(a,uint32(gF))
is= *_i32(a,uint32(gE)+4)
gG=16
dh=int32(uint32(is+bG)>>(uint(gG)%32))
gH=2
it= *_i32(a,uint32(dh<<(uint(gH)%32))+uint32(_consts[130]))
iu= *_i32(a,uint32(gF)+4)
di=int32(uint32(iu+bH)>>(uint(gG)%32))
iv= *_i32(a,uint32(di<<(uint(gH)%32))+uint32(_consts[130]))
gI=dh+df
gJ=int32(int64(int32(int64(it&bG<<(uint(df)%32))|int64(gD)))|int64(iv&bH<<(uint(gI)%32)))
*_i32(a,uint32(de))=gJ
dj=gI+di
dk=de+int32(uint32(dj)>>(uint(dg)%32))
if uint32(h)<uint32(dk){goto cL
}
gK=dk
cM:if uint32(l3+int32(uint32(l3)>>7)+8)<=uint32(aB){goto cN
}
dl=gK
cO:gL=int32(uint32(gJ)>>(uint(dj&-8)%32))
gM=dj&7
bI=1
gN=int32(*_u16(a,uint32(gC+int32(uint32(bH)>>(uint(di)%32))<<(uint(bI)%32)+ir<<(uint(bI)%32))))
gO=int32(*_u16(a,uint32(gC+int32(uint32(bG)>>(uint(dh)%32))<<(uint(bI)%32)+ip<<(uint(bI)%32))))
if uint32(w)<uint32(aE){de=dl
aE=aE-2
bG=gO
df=gM
bH=gN
gD=gL
goto cK
}
dm=dl
gP=gO
dn=gM
gQ=gN
gR=gL
goto a6
cL:gK=h
goto cM
cN:dl=dk
goto cO
a7:dp=h
goto a8
a9:dr=h
goto ba
bb:ds=h
goto bc
bd:c=G
goto a
be:aa=g2
goto bf
bi:c= -1
goto a
bj:bK=l0+2
du=bJ
g8=(g7+1)& -2
cP:bL=du+l
ix=int32(*_u8(a,uint32(bL+493)))
dv=4
iy=int32(*_u8(a,uint32(bL+494)))
iz=ix<<(uint(dv)%32)+iy
*_u8(a,uint32(bK-1))=uint8(iz)
iA=int32(*_u8(a,uint32(bL+496)))
iB=int32(*_u8(a,uint32(bL+495)))
iC=iA+iB<<(uint(dv)%32)
*_u8(a,uint32(bK))=uint8(iC)
g9=2
ha=du+dv
hb=g8-g9
if hb!=0{bK=bK+g9
du=ha
g8=hb
goto cP
}
if g6&2!=0{c=dt
goto a
}
dw=ha
goto bk
}
func Fn14953(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var am,bY,T,U,an,I,ao,bZ,aG,aH,e,b,ap,b0,aI,aJ int32
var b1,V,b2,b3,b4,b5,aK,aL,aM,aN,aq,aO,aP,b6,aQ,aR int32
var aS,aT,J,b7,n,f,o,b8,b9,K,ca,cb,aU,aV,aW,aX int32
var W,aY,ar,aZ,a0,a1,p,L,cc,cd,a2,q,as,ce,cf,a3 int32
var at,N,a4,au,r,s,O,t,a5,X,cg,u,av,v,P,a6 int32
var a7,Y,ch,a8,a9,ba,bb,g,Z,ci,aa,w,bc,cj,ck,bd int32
var cl,be,ab,bf,bg,bh,bi,bj,bk,x,bl,bm,bn,bo,bp,Q int32
var y,cm,cn,bq,aw,z,co,cp,br,h,bs,A,R,bt,bu,ax int32
var ay,bv,bw,az,bx,by,bz,bA,bB,B,c,ac,ad,bC,C,ae int32
var aA,af,bD,D,bE,ag,bF,bG,ah,bH,aB,bI,bJ,bK,S,E int32
var cq,cr,bL,aC,F,cs,ct,bM,aD,d,bN,ai,aE,G,H,bO int32
var aF,cu,cv,bP,aj,bQ,ak,bR,bS,bT,bU,i,j,k,l,bV int32
var bW,bX,al int32
am=0
bY=m.G0
T=bY-16
m.G0=T
U= *_i32(a,uint32(l1)+4)
an= *_i32(a,uint32(l1)+28)
if uint32(l3)<uint32(U+an){al=am
goto d
}
I=l3-U
if uint32(I)<=uint32(an){goto o
}
ao=an
p:bZ=Fn14939(m,l1,ao+U,l4,I,3,0)
a=m.M
aG=bZ+ao
if uint32(aG)<uint32(I){ao=aG
goto p
}
aH= *_i32(a,uint32(l1)+4)
e=aH
b=l3-aH
q: *_i32(a,uint32(l1)+28)=I
ap= *_i32(a,uint32(l1)+16)
b0= *_i32(a,uint32(l1)+184)
aI=int32(1)<<(uint(b0)%32)
if uint32(aI)<uint32(b-ap){goto r
}
aJ=ap
s:b1= *_i32(a,uint32(l1)+24)
if b1!=0{goto t
}
V=aJ
u:b2= *_i32(a,uint32(l1)+188)
b3= *_i32(a,uint32(l1)+92)
b4= *_i32(a,uint32(l3))
b5= *_i32(a,uint32(l1)+192)
aK=b3+int32(uint32(b4*-1640531535)>>(uint(32-b5)%32))<<2
aL= *_i32(a,uint32(aK))
aM=4095
aN= *_i32(a,uint32(l1)+204)
if uint32(aM)<=uint32(aN){goto v
}
aq=aN
w:aO=l7-1
aP= *_i32(a,uint32(l1)+100)
b6= *_i32(a,uint32(l1)+196)
if 4294967292<uint32(l6){goto x
}
aQ=l3+7
aR=1
aS=3
aT=l4-aS
J=l3+aS
b7= *_i32(a,uint32(l1)+12)
n=l6
f=am
o=aO
y:if n==3{goto z
}
b9= *_i32(a,uint32(l5+n<<2))
K=b9
A:if uint32(b-b7)<=uint32(K-1){r=f
s=o
goto c
}
if uint32(b-K)<uint32(V){r=f
s=o
goto c
}
ca= *_i32(a,uint32(l3-K))
cb= *_i32(a,uint32(l3))
if(ca^cb)&16777215!=0{r=f
s=o
goto c
}
aU=0-K
aV=J+aU
if uint32(aT)<=uint32(J){goto B
}
aW= *_i32(a,uint32(aV))
aX= *_i32(a,uint32(J))
if aW==aX{goto C
}
at=int32(uint32(base.I32_ctz(aW^aX))>>3)
f:N=at+3
if uint32(N)<=uint32(o){r=f
s=o
goto c
}
a4=l0+f<<3
*_i32(a,uint32(a4)+4)=N
*_i32(a,uint32(a4))=n+(aR-l6)
au=f+1
if uint32(aq)<uint32(N){al=au
goto d
}
if l3+N==l4{al=au
goto d
}
r=au
s=N
c:if n!=l6+2{n=n+1
f=r
o=s
goto y
}
O=r
t=s
D:a5=1
if uint32(V)<=uint32(a5){goto E
}
X=V
F:if 2<uint32(t){A=O
R=t
goto b
}
cg= *_i32(a,uint32(l1)+32)
u=32-cg
av= *_i32(a,uint32(l3))
v= *_i32(a,uint32(l1)+96)
P= *_i32(a,uint32(l2))
if uint32(b)<=uint32(P){goto g
}
a6=(b-P)&3
if a6!=0{goto G
}
bb=P
H:if 4294967292<uint32(P-b){goto g
}
g=bb
I:Z=g+e
ci= *_i32(a,uint32(Z))
aa=900185344
w=2
*_i32(a,uint32(v+int32(uint32(ci*aa)>>(uint(u)%32))<<(uint(w)%32)))=g
bc=1
cj= *_i32(a,uint32(Z+bc))
*_i32(a,uint32(v+int32(uint32(cj*aa)>>(uint(u)%32))<<(uint(w)%32)))=g+bc
ck= *_i32(a,uint32(Z+w))
*_i32(a,uint32(v+int32(uint32(ck*aa)>>(uint(u)%32))<<(uint(w)%32)))=g+w
bd=3
cl= *_i32(a,uint32(Z+bd))
*_i32(a,uint32(v+int32(uint32(cl*aa)>>(uint(u)%32))<<(uint(w)%32)))=g+bd
be=g+4
if uint32(be)<uint32(b){g=be
goto I
}
g: *_i32(a,uint32(l2))=b
ab= *_i32(a,uint32(v+int32(uint32(av*900185344)>>(uint(u)%32))<<2))
if uint32(ab)<uint32(X){A=O
R=t
goto b
}
bf=b-ab
if 262143<uint32(bf){A=O
R=t
goto b
}
bg=ab+e
bh=l4-3
if uint32(bh)<=uint32(l3){goto J
}
bi= *_i32(a,uint32(bg))
if bi!=av{goto K
}
bj=4
bk=ab+e
x=0
L:bl=x+(l3+bj)
if uint32(bh)<=uint32(bl){goto M
}
bm=x+4
bn= *_i32(a,uint32(bk+bj+x))
bo= *_i32(a,uint32(bl))
if bn==bo{x=bm
goto L
}
h=int32(uint32(base.I32_ctz(bn^bo))>>3)+bm
h:if uint32(h)<3{A=O
R=t
goto b
}
*_i32(a,uint32(l0)+4)=h
*_i32(a,uint32(l0))=bf+3
if uint32(h)<=uint32(aq){goto N
}
O:bs=1
bW=bs
bX=b+bs
P: *_i32(a,uint32(l1)+28)=bX
al=bW
d:m.G0=T+16
return al
o:e=U
b=I
goto q
r:aJ=b-aI
goto s
t:V=ap
goto u
v:aq=aM
goto w
x:O=am
t=aO
goto D
z:b8= *_i32(a,uint32(l5))
K=b8-1
goto A
i:if uint32(l4-aR)<=uint32(p){q=p
as=L
goto j
}
cc=int32(*_u16(a,uint32(L)))
cd=int32(*_u16(a,uint32(p)))
if cc!=cd{q=p
as=L
goto j
}
a2=2
q=p+a2
as=L+a2
j:if uint32(q)<uint32(l4){goto Q
}
a3=q
R:at=a3-J
goto f
B:p=J
L=aV
goto i
C:W=0
S:aY=W+(aU+aQ)
ar=W+aQ
if uint32(aT)<=uint32(ar){p=ar
L=aY
goto i
}
aZ=W+4
a0= *_i32(a,uint32(aY))
a1= *_i32(a,uint32(ar))
if a0==a1{W=aZ
goto S
}
at=int32(uint32(base.I32_ctz(a1^a0))>>3)+aZ
goto f
Q:ce=int32(*_u8(a,uint32(as)))
cf=int32(*_u8(a,uint32(q)))
a3=q+base.B2i32(ce==cf)
goto R
E:X=a5
goto F
b:bt=b+9
bu= -1
ax=int32(int64(bu<<(uint(b2-1)%32))^int64(bu))
ay=aP+b&ax<<3
bv=ay+4
*_i32(a,uint32(aK))=b
if uint32(aL)<uint32(X){i=ay
j=A
k=bt
l=bv
goto a
}
bw=b-ax
if uint32(bw)<=uint32(b){goto T
}
az=0
U:bx=1
by=4
bz=3
bA=l4-bz
bB=0
B=ay
c=aL
ac=A
ad=bt
bC=bx<<(uint(b6)%32)
C=bv
ae=bB
aA=R
af=bB
V:bD=c+e
if uint32(ae)<uint32(af){goto W
}
D=af
X:bE=bD+D
ag=l3+D
if uint32(bA)<=uint32(ag){goto Y
}
bF= *_i32(a,uint32(bE))
bG= *_i32(a,uint32(ag))
if bF==bG{goto Z
}
aD=int32(uint32(base.I32_ctz(bF^bG))>>3)
k:d=aD+D
if uint32(aA)<uint32(d){goto aa
}
G=ac
H=ad
bO=aA
ab:aF=aP+c&ax<<3
cu=int32(*_u8(a,uint32(d+bD)))
cv=int32(*_u8(a,uint32(l3+d)))
if uint32(cu)<uint32(cv){goto ac
}
*_i32(a,uint32(C))=c
if uint32(az)<uint32(c){goto ad
}
i=B
j=G
k=H
l=T+12
a:bV=0
*_i32(a,uint32(l))=bV
*_i32(a,uint32(i))=bV
bW=j
bX=k-8
goto P
G:a7=a6
Y=P
ae:ch= *_i32(a,uint32(Y+e))
*_i32(a,uint32(v+int32(uint32(ch*900185344)>>(uint(u)%32))<<2))=Y
a8=1
a9=Y+a8
ba=a7-a8
if ba!=0{a7=ba
Y=a9
goto ae
}
bb=a9
goto H
K:h=int32(uint32(base.I32_ctz(av^bi))>>3)
goto h
e:if uint32(z)<uint32(l4){goto af
}
br=z
ag:h=br-l3
goto h
J:Q=bg
y=l3
ah:if uint32(l4-1)<=uint32(y){aw=Q
z=y
goto e
}
cm=int32(*_u16(a,uint32(Q)))
cn=int32(*_u16(a,uint32(y)))
if cm!=cn{aw=Q
z=y
goto e
}
bq=2
aw=Q+bq
z=y+bq
goto e
M:bp=4
Q=x+bk+bp
y=l3+x+bp
goto ah
af:co=int32(*_u8(a,uint32(aw)))
cp=int32(*_u8(a,uint32(z)))
br=z+base.B2i32(co==cp)
goto ag
N:if l3+h!=l4{A=1
R=h
goto b
}
goto O
T:az=bw
goto U
ai:i=aj
j=G
k=H
l=ak
goto a
W:D=ae
goto X
l:if uint32(l4-bx)<=uint32(E){aC=S
F=E
goto m
}
cq=int32(*_u16(a,uint32(S)))
cr=int32(*_u16(a,uint32(E)))
if cq!=cr{aC=S
F=E
goto m
}
bL=2
aC=S+bL
F=E+bL
m:if uint32(F)<uint32(l4){goto aj
}
bM=F
ak:aD=bM-ag
goto k
Y:S=bE
E=ag
goto l
Z:ah=0
al:bH=ah+(e+by+(D+c))
aB=ah+(l3+by+D)
if uint32(bA)<=uint32(aB){S=bH
E=aB
goto l
}
bI=ah+4
bJ= *_i32(a,uint32(bH))
bK= *_i32(a,uint32(aB))
if bJ==bK{ah=bI
goto al
}
aD=int32(uint32(base.I32_ctz(bJ^bK))>>3)+bI
goto k
aj:cs=int32(*_u8(a,uint32(aC)))
ct=int32(*_u8(a,uint32(F)))
bM=F+base.B2i32(cs==ct)
goto ak
aa:bN=l0+ac<<3
*_i32(a,uint32(bN)+4)=d
*_i32(a,uint32(bN))=b+bz-c
if uint32(ad-c)<uint32(d){goto am
}
ai=ad
an:aE=ac+1
if 4096<uint32(d){i=B
j=aE
k=ai
l=C
goto a
}
if l3+d==l4{i=B
j=aE
k=ai
l=C
goto a
}
G=aE
H=ai
bO=d
goto ab
am:ai=d+c
goto an
n:bT=bC-1
if bT==0{i=aj
j=G
k=H
l=ak
goto a
}
bU= *_i32(a,uint32(bQ))
if uint32(X)<=uint32(bU){B=aj
c=bU
ac=G
ad=H
bC=bT
C=ak
ae=bR
aA=bO
af=bS
goto V
}
goto ai
ao:bP=aF+4
aj=bP
bQ=bP
ak=C
bR=d
bS=af
goto n
ac: *_i32(a,uint32(B))=c
if uint32(az)<uint32(c){goto ao
}
i=T+12
j=G
k=H
l=C
goto a
ad:aj=B
bQ=aF
ak=aF
bR=ae
bS=d
goto n
}
func Fn15688(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var a2,a3,cc,as,a4,f,d,c,e,q,O,g,h,j,k,b int32
var n,at,cd,a5,ce,cf,ag,cg,ch,au,ci,cj,ck,cl,cm,av int32
var cn,co,aw,a6,ax,a7,cp,cq,a8,a9,cr,ay,cs,ct,cu,cv int32
var cw,az,cx,K,H,i,l,ba,bb,bc,cy,bd,cz,be,ah,bf int32
var ai,aA,aB,bg,bh,cA,aj,L,aC,aD,ak,aE,aF,C,S,bi int32
var T,bj,cB,cC,aG,aH,bk,cD,bl,U,aI,aJ,bm,cE,bn,V int32
var aK,aL,bo,cF,bp,W,bq,br,bs,cG,bt,al,cH,X,bu,cI int32
var bv,Y,cJ,bw,aM,cK,cL,aN,cM,cN,aO,bx,by,bz,cO,am int32
var bA,B,o,p,an,cP,bB,bC,bD,bE,I,J,D,E,bF,F int32
var N,bG,bH,ao,P,G,Z,bI,aP,bJ,aQ,aR,bK,cQ,bL,aa int32
var bM,cR,cS,aS,aT,bN,cT,bO,ab,aU,aV,bP,cU,bQ,ac,bR int32
var aW,bS,ap,cV,ad,bT,cW,bU,ae,cX,bV,aX,cY,cZ,aY,c0 int32
var c1,aZ,bW,bX,bY,bZ,c2,b0,a0,Q,R,aq,c3,c4,r,s int32
var t,u,v,w,x,y,z,A,b1,b2,b3,b4,a1,b5,b6,b7 int32
var b8,b9,ca,af,cb,ar int32
a2=0
a3= -1
if l0==a2{ar=a3
goto g
}
cc= *_i32(a,uint32(l0)+8)
if cc<0{ar=a3
goto g
}
as=0
a4=base.B2i32(l2==as)
f=l0
d=l1
c=l2
e=l3
q=as
O=a2
g=a4
h=base.B2i32(l3==2)
j=a4&(base.B2i32(l1==as)&base.B2i32(l3==1))
k=base.B2i32(4294967293<uint32(l3-3))
s:b=f
B:n= *_i32(a,uint32(b)+4)
if j!=0{goto C
}
cq= *_i32(a,uint32(n)+4)
if cq!=0{goto D
}
a8= *_i32(a,uint32(b)+24)
if a8&1==0{goto E
}
a9= *_i32(a,uint32(b))
if a9!=0{b=a9
goto B
}
return q
g:return ar
F:ar=af
goto g
h:cb= *_i32(a,uint32(f))
if cb!=0{f=cb
q=af
goto s
}
goto F
t:af=q
goto h
u:ca= *_i32(a,uint32(b4))
if ca!=0{f=ca
d=b1
c=b2
e=b3
q=a1
O=b5
g=b6
h=b7
j=b8
k=b9
goto s
}
ar=a1
goto g
D:ct= *_i32(a,uint32(b)+28)
if ct!= -1{goto G
}
if k!=0{goto v
}
cv=int32(*_u8(a,uint32(n)+17))
if cv&64!=0{goto v
}
cw= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=cw+1
r=d
s=c
t=e
u=b
v=q
w=O
x=g
y=h
z=j
A=k
a:b1=r
b2=s
b3=t
b4=u
a1=v
b5=w
b6=x
b7=y
b8=z
b9=A
goto u
E:if h!=0{ay=q
goto w
}
if a8&6!=0{goto H
}
I:ay=1
w:cs= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=cs+1
b1=d
b2=c
b3=e
b4=b
a1=ay
b5=O
b6=g
b7=h
b8=j
b9=k
goto u
C: *_i32(a,uint32(f)+28)= -1
at=0
*_i32(a,uint32(f)+16)=at
*_i32(a,uint32(f)+8)=at
cd=int32(*_u8(a,uint32(n)+17))
if cd&128==at{goto t
}
a5=1
ce= *_i32(a,uint32(n)+4)
switch ce{case 0:af=a5
goto h
case 1:goto J
default:}
cf= *_i32(a,uint32(n)+12)
au=cf
x:ci=int32(*_u8(a,uint32(au)))
if ci&4==0{goto t
}
cj= *_i32(a,uint32(f)+12)
if 0<cj{goto K
}
cl= *_i32(a,uint32(f)+20)
cm= *(*int32)(unsafe.Add(a,_consts[131]))
av=m.T0[cm].(func(*base.Module,int32,int32)int32)(m,cl,32)
a=m.M
cn=m.ExcPending
if cn!=0{goto o
}
if av==0{goto L
}
*_i32(a,uint32(f)+12)=4
*_i32(a,uint32(f)+20)=av
co= *_i32(a,uint32(f)+8)
aw=av
a6=co<<3
M:ax=0
*_i32(a,uint32(aw+a6))=ax
a7= *_i32(a,uint32(f)+8)
*_i32(a,uint32(f)+8)=a7+1
*_i32(a,uint32(aw+a7<<3+4))=ax
cp= *_i32(a,uint32(f)+8)
if ax<cp{af=q
goto h
}
return-1
J:ag= *_i32(a,uint32(n)+12)
cg= *_i32(a,uint32(ag)+12)
if cg!=100{au=ag
goto x
}
ch=int32(*_u8(a,uint32(ag)))
if ch&1!=0{af=a5
goto h
}
au=ag
goto x
K:ck= *_i32(a,uint32(f)+20)
aw=ck
a6=0
goto M
o:return 0
L:return-1
H:cr= *_i32(a,uint32(b)+16)
if cr!=0{ay=q
goto w
}
goto I
G:cu= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=cu+1
r=d
s=c
t=e
u=b
v=q
w=O
x=g
y=h
z=j
A=k
goto a
v:az= *_i32(a,uint32(b)+8)
if 0<az{goto N
}
F=q
N=O
O:bG= *_i32(a,uint32(b)+16)
bH=bG+1
*_i32(a,uint32(b)+16)=bH
ao= *_i32(a,uint32(n)+12)
P= *_i32(a,uint32(ao))
if P&4!=0{r=d
s=c
t=e
u=b
v=F
w=N
x=g
y=h
z=j
A=k
goto a
}
G= *_i32(a,uint32(ao)+8)
Z= *_i32(a,uint32(ao)+4)
bI= *_i32(a,uint32(ao)+12)
aP= *_i32(a,uint32(b)+24)
if aP&7==0{goto p
}
if bG==0{goto P
}
if P&1!=0{goto p
}
if bH!=2{r=d
s=c
t=e
u=b
v=F
w=N
x=g
y=h
z=j
A=k
goto a
}
if aP&6==0{r=d
s=c
t=e
u=b
v=F
w=N
x=g
y=h
z=j
A=k
goto a
}
p:if bI!=e{goto Q
}
if e==100{goto e
}
if Z==0{goto R
}
if d==0{goto f
}
bM=0
if g^base.B2i32(G!=bM)==bM{goto f
}
cR=int32(*_u8(a,uint32(Z)))
cS=int32(*_u8(a,uint32(d)))
if cR!=cS{goto f
}
if Z==d{goto S
}
if Z==0{goto T
}
if d==0{goto U
}
aS=Z
aT=d
V:bN=int32(*_u8(a,uint32(aS)))
cT=int32(*_u8(a,uint32(aT)))
if bN!=cT{goto W
}
bO=1
if bN!=0{aS=aS+bO
aT=aT+bO
goto V
}
ab=1
i:if ab==0{goto f
}
if c==G{goto e
}
if G==c{goto X
}
if G==0{goto Y
}
if c==0{goto Z
}
aU=G
aV=c
aa:bP=int32(*_u8(a,uint32(aU)))
cU=int32(*_u8(a,uint32(aV)))
if bP!=cU{goto ab
}
bQ=1
if bP!=0{aU=aU+bQ
aV=aV+bQ
goto aa
}
ac=1
j:if ac!=0{goto e
}
f:bR=P&2
ac:Q=F
R=bR
aq=1
q:c3=int32(*_u8(a,uint32(n)+18))
if c3&1!=0{r=d
s=c
t=e
u=b
v=Q
w=R
x=g
y=h
z=j
A=k
goto a
}
if base.B2i32(R==0)&(aq^-1)!=0{goto ad
}
c4= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+28)=c4
r=d
s=c
t=e
u=b
v=Q
w=R
x=g
y=h
z=j
A=k
goto a
N:cx= *_i32(a,uint32(n)+16)
K=0
H=cx
i=q
l=O
ae:ba= *_i32(a,uint32(b)+20)
bb=H&65536
if bb==0{goto af
}
be=ba+K<<3
ah= *_i32(a,uint32(be))
if ah<0{I=K
J=H
D=i
E=l
goto c
}
bf= *_i32(a,uint32(be)+4)
ai= *_i32(a,uint32(b)+16)
if ai<bf{I=K
J=H
D=i
E=l
goto c
}
aA= *_i32(a,uint32(n)+12)
aB= *_i32(a,uint32(aA+ah<<4))
if ai<=bf{aj=ah
L=K
aC=aA
aD=ai
ak=aB
goto r
}
if aB&1!=0{aj=ah
L=K
aC=aA
aD=ai
ak=aB
goto r
}
I=K
J=H
D=i
E=l
c:bF=I+1
if bF<az{K=bF
H=J
i=D
l=E
goto ae
}
F=D
N=E
goto O
r:aE=aC+aj<<4
aF= *_i32(a,uint32(aE)+12)
if e!=aF{goto ag
}
if e==100{goto d
}
C= *_i32(a,uint32(aE)+8)
S= *_i32(a,uint32(aE)+4)
if S==0{goto ah
}
T=1
if d==0{B=T
o=l
p=i
goto b
}
bj=0
if g^base.B2i32(C!=bj)==bj{B=T
o=l
p=i
goto b
}
cB=int32(*_u8(a,uint32(S)))
cC=int32(*_u8(a,uint32(d)))
if cB!=cC{B=T
o=l
p=i
goto b
}
if S==d{goto ai
}
if S==0{goto aj
}
if d==0{goto ak
}
aG=S
aH=d
al:bk=int32(*_u8(a,uint32(aG)))
cD=int32(*_u8(a,uint32(aH)))
if bk!=cD{goto am
}
bl=1
if bk!=0{aG=aG+bl
aH=aH+bl
goto al
}
U=1
k:if U==0{B=T
o=l
p=i
goto b
}
if c==C{goto d
}
if C==c{goto an
}
if C==0{goto ao
}
if c==0{goto ap
}
aI=C
aJ=c
aq:bm=int32(*_u8(a,uint32(aI)))
cE=int32(*_u8(a,uint32(aJ)))
if bm!=cE{goto ar
}
bn=1
if bm!=0{aI=aI+bn
aJ=aJ+bn
goto aq
}
V=1
l:if V!=0{goto d
}
B=T
o=l
p=i
b:an= *_i32(a,uint32(n)+16)
if an&65536!=0{goto as
}
if B|base.B2i32(o!=0)!=1{goto at
}
cP= *_i32(a,uint32(b)+16)
bB=an
bC=p
bD=o
bE=cP
au: *_i32(a,uint32(b)+28)=bE+1
I=L
J=bB
D=bC
E=bD
goto c
av:bg= *_i32(a,uint32(n)+12)
bh= *_i32(a,uint32(bd-8))
cA= *_i32(a,uint32(bg+bh<<4))
aj=bh
L=az
aC=bg
aD=bc
ak=cA
goto r
af:bc= *_i32(a,uint32(b)+16)
cy= *_i32(a,uint32(b)+8)
bd=ba+cy<<3
cz= *_i32(a,uint32(bd-4))
if bc<=cz{goto av
}
return-1
d:bq=ak&2
if bq!=0{goto aw
}
br=1
bs=aj+br
cG= *_i32(a,uint32(b)+16)
bt=cG+br
al= *_i32(a,uint32(b)+8)
if 0<al{goto ax
}
ay:Y= *_i32(a,uint32(b)+12)
if al<Y{goto az
}
if Y<=0{goto aA
}
if 268435455<uint32(Y){goto aB
}
bw=1
aM=int32(uint32(Y+bw)>>(uint(bw)%32))+Y
aC:cK= *_i32(a,uint32(b)+20)
cL= *(*int32)(unsafe.Add(a,_consts[131]))
aN=m.T0[cL].(func(*base.Module,int32,int32)int32)(m,cK,aM<<3)
a=m.M
cM=m.ExcPending
if cM!=0{goto o
}
if aN==0{goto aD
}
*_i32(a,uint32(b)+12)=aM
*_i32(a,uint32(b)+20)=aN
cN= *_i32(a,uint32(b)+8)
aO=aN
bx=cN
aE:by=3
*_i32(a,uint32(aO+bx<<(uint(by)%32)))=bs
bz= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=bz+1
*_i32(a,uint32(aO+bz<<(uint(by)%32)+4))=bt
cO= *_i32(a,uint32(b)+8)
if 0<cO{goto y
}
return-1
ag:if aF==100{goto d
}
if aF!=2{I=L
J=H
D=i
E=l
goto c
}
if bb==0{bB=H
bC=i
bD=l
bE=aD
goto au
}
I=L
J=H
D=i
E=l
goto c
aF:if C==c{goto aG
}
if C==0{goto aH
}
if c==0{goto aI
}
aK=C
aL=c
aJ:bo=int32(*_u8(a,uint32(aK)))
cF=int32(*_u8(a,uint32(aL)))
if bo!=cF{goto aK
}
bp=1
if bo!=0{aK=aK+bp
aL=aL+bp
goto aJ
}
W=1
m:if W!=0{goto d
}
B=bi
o=l
p=i
goto b
ah:if C==0{goto d
}
bi=1
if c!=0{goto aF
}
B=bi
o=l
p=i
goto b
ai:U=1
goto k
aj:U=0
goto k
ak:U=0
goto k
am:U=0
goto k
an:V=1
goto l
ao:V=0
goto l
ap:V=0
goto l
ar:V=0
goto l
aG:W=1
goto m
aH:W=0
goto m
aI:W=0
goto m
aK:W=0
goto m
aw:B=0
o=bq
p=1
goto b
y:am=0
bA=1
if i==bA{B=am
o=am
p=bA
goto b
}
B=am
o=am
p=int32(uint32(ak)>>5)&1
goto b
ax:cH= *_i32(a,uint32(b)+20)
X=cH
bu=al
aL:cI= *_i32(a,uint32(X))
if cI<0{goto aM
}
bv=bu-1
if bv!=0{X=X+8
bu=bv
goto aL
}
goto ay
aM: *_i32(a,uint32(X))=bs
*_i32(a,uint32(X+4))=bt
goto y
az:cJ= *_i32(a,uint32(b)+20)
aO=cJ
bx=al
goto aE
aA:aM=4
goto aC
aB:return-1
aD:return-1
as:I=L
J=an
D=p
E=o
goto c
at:I=L
J=an
D=p
E=0
goto c
P:if aP&6==0{goto p
}
r=d
s=c
t=e
u=b
v=F
w=N
x=g
y=h
z=j
A=k
goto a
z:if aW!=0{goto aN
}
bS= *_i32(a,uint32(b)+16)
ap= *_i32(a,uint32(b)+8)
if 0<ap{goto aO
}
aP:ae= *_i32(a,uint32(b)+12)
if ap<ae{goto aQ
}
if ae<=0{goto aR
}
if 268435455<uint32(ae){goto aS
}
bV=1
aX=int32(uint32(ae+bV)>>(uint(bV)%32))+ae
aT:cY= *_i32(a,uint32(b)+20)
cZ= *(*int32)(unsafe.Add(a,_consts[131]))
aY=m.T0[cZ].(func(*base.Module,int32,int32)int32)(m,cY,aX<<3)
a=m.M
c0=m.ExcPending
if c0!=0{goto o
}
if aY==0{goto aU
}
*_i32(a,uint32(b)+12)=aX
*_i32(a,uint32(b)+20)=aY
c1= *_i32(a,uint32(b)+8)
aZ=aY
bW=c1
aV:bX=3
bY=1
*_i32(a,uint32(aZ+bW<<(uint(bX)%32)))=bY
bZ= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=bZ+bY
*_i32(a,uint32(aZ+bZ<<(uint(bX)%32)+4))=bS
c2= *_i32(a,uint32(b)+8)
if 0<c2{goto A
}
return-1
e:aW=P&2
goto z
Q:if h!=0{r=d
s=c
t=e
u=b
v=F
w=N
x=g
y=h
z=j
A=k
goto a
}
if bI!=100{r=d
s=c
t=e
u=b
v=F
w=N
x=g
y=h
z=j
A=k
goto a
}
goto e
R:if G==0{goto e
}
if c==0{goto f
}
bJ=P&2
if G==c{goto aW
}
if G==0{goto aX
}
if c==0{goto aY
}
aQ=G
aR=c
aZ:bK=int32(*_u8(a,uint32(aQ)))
cQ=int32(*_u8(a,uint32(aR)))
if bK!=cQ{goto a0
}
bL=1
if bK!=0{aQ=aQ+bL
aR=aR+bL
goto aZ
}
aa=1
n:if aa!=0{aW=bJ
goto z
}
bR=bJ
goto ac
aW:aa=1
goto n
aX:aa=0
goto n
aY:aa=0
goto n
a0:aa=0
goto n
S:ab=1
goto i
T:ab=0
goto i
U:ab=0
goto i
W:ab=0
goto i
X:ac=1
goto j
Y:ac=0
goto j
Z:ac=0
goto j
ab:ac=0
goto j
aN:Q=1
R=aW
aq=0
goto q
A:b0=1
a0=0
if F==b0{Q=b0
R=a0
aq=a0
goto q
}
Q=int32(uint32(P)>>5)&1
R=a0
aq=0
goto q
aO:cV= *_i32(a,uint32(b)+20)
ad=cV
bT=ap
a1:cW= *_i32(a,uint32(ad))
if cW<0{goto a2
}
bU=bT-1
if bU!=0{ad=ad+8
bT=bU
goto a1
}
goto aP
a2: *_i32(a,uint32(ad))=1
*_i32(a,uint32(ad+4))=bS
goto A
aQ:cX= *_i32(a,uint32(b)+20)
aZ=cX
bW=ap
goto aV
aR:aX=4
goto aT
aS:return-1
aU:return-1
ad:r=d
s=c
t=e
u=b
v=Q
w=0
x=g
y=h
z=j
A=k
goto a
}
func Fn16273(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,bt,bu,b,bv,bw,bx,by,bz,bA,ai,bB,bC,bD,E,bE int32
var aj,F,bF,bG,bH,bI,c,ak,bJ,bK,bL,bM,G,al,am,an int32
var H,ao,bN,bO,bP,bQ,bR,d,bS,bT,f,g,e,k,ap,bU int32
var bV,bW,bX,bY,bZ,b0,aq,ar,as,b1,i,h,at,I,b2,au int32
var b3,av,J,K,aw,b4,ax,l,ay,L,N,az,b5,aA,n,O int32
var b6,b7,aB,P,Q,aC,b8,aD,o,aE,aF,b9,ca,aG,cb,cc int32
var cd,ce,cf,cg,aH,R,S,aI,ch,aJ,p,T,U,q,ci,aK int32
var V,W,aL,aM,aN,aO,cj,ck,cl,cm,cn,co,cp,cq,cr,cs int32
var ct,cu,cv,cw,cx,cy,j,cz,aP,cA,cB,cC,cD,cE,cF,aQ int32
var cG,cH,cI,cJ,cK,aR,aS,X,cL,aT,cM,r,s,aU,aV,aW int32
var cN,aX,aY,cO,t,cP,cQ,Y,cR,aZ,a0,a1,cS,cT,a2,cU int32
var cV,Z,cW,a3,cX,a4,cY,a5,cZ,a6,c0,u,v,a7,a8,a9 int32
var c1,ba,bb,c2,aa,ab,w,x,bc,bd,be,c3,bf,bg,c4,y int32
var z,ac,c5,ad,c6,c7,c8,c9,ae,da,A,B,bh,bi,bj,db int32
var bk,bl,dc,C,dd,de,df,af,bm,dg,ag,bn,dh,bo,bp,di int32
var dj,bq,dk,dl,br,dm,dn,bs,do,dp,dq,ah int32
var dr int64
D=0
Fn15344(m)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if l0==0{ah=D
goto f
}
if l1==0{ah=D
goto f
}
Fn15149(m,l1+136)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
b=Fn16181(m,l0,l1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if b==0{goto E
}
bz= *_i32(a,uint32(b)+28)
if bz==0{goto F
}
G:bD= *_i32(a,uint32(b))
E=bD
H:bE=int32(*_u8(a,uint32(E)))
switch bE-9{case 0,1,4,23:goto I
default:case 38:goto J
}
F=Fn16237(m,b)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if F==0{goto K
}
bH= *_i32(a,uint32(b))
bI=int32(*_u8(a,uint32(bH)))
if bI!=40{a2=F
goto o
}
c=F
L: *_i32(a,uint32(b)+8)=0
ak= *_i32(a,uint32(b))
bJ=int32(*_u8(a,uint32(ak)))
if bJ!=40{goto M
}
G=ak+1
*_i32(a,uint32(b))=G
if G==0{goto N
}
al=Fn37997(m,G)
a=m.M
am=0
if am<al{goto O
}
an=am
P:H=an
Q:if H!=0{goto g
}
ao= *_i32(a,uint32(b))
if ao==0{goto g
}
bN=int32(*_u8(a,uint32(ao)))
if bN==0{goto g
}
Fn16138(m,b)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[bP].(func(*base.Module,int32))(m,c)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
b:aR= *_i32(a,uint32(b)+8)
if aR!=0{goto R
}
aS=0
S:if aS!=0{goto c
}
X= *_i32(a,uint32(b)+16)
if X==0{goto p
}
cL= *_i32(a,uint32(X))
if cL!=1{goto h
}
aT= *_i32(a,uint32(X)+4)
if aT==0{goto h
}
cM= *_i32(a,uint32(aT))
if 0<cM{goto c
}
h:r=0
if b==r{t=r
goto q
}
s= *_i32(a,uint32(b)+20)
if s<=0{t=r
goto q
}
aU=1
aV=s-aU
*_i32(a,uint32(b)+20)=aV
aW= *_i32(a,uint32(b)+28)
if s!=aU{goto T
}
aX=r
U: *_i32(a,uint32(b)+16)=aX
aY=aW+aV<<2
cO= *_i32(a,uint32(aY))
*_i32(a,uint32(aY))=0
t=cO
q:if t==0{goto p
}
Fn16142(m,t)
a=m.M
cP=m.ExcPending
if cP==0{goto h
}
a:return 0
f:return ah
E:if l1!=0{goto V
}
W:return 0
V:bw= *_i32(a,uint32(l1)+132)
bx= *_i32(a,uint32(l1)+128)
Fn15147(m,bw,0,bx,12,l1+136)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto W
c:a4=0
cY= *_i32(a,uint32(l1)+140)
if cY!=0{af=a4
goto r
}
a5= *_i32(a,uint32(b)+16)
if a5==0{goto s
}
cZ= *_i32(a,uint32(a5))
if cZ==1{goto s
}
a6=0
Fn16274(m,b,1902,9728217,a6)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
ab=a6
X:w=0
if b==w{y=w
goto t
}
x= *_i32(a,uint32(b)+20)
if x<=0{y=w
goto t
}
bc=1
bd=x-bc
*_i32(a,uint32(b)+20)=bd
be= *_i32(a,uint32(b)+28)
if x!=bc{goto Y
}
bf=w
Z: *_i32(a,uint32(b)+16)=bf
bg=be+bd<<2
c4= *_i32(a,uint32(bg))
*_i32(a,uint32(bg))=0
y=c4
t:if y==0{goto u
}
z=y
ac=0
aa:c5= *_i32(a,uint32(z))
if c5!=1{goto i
}
ad= *_i32(a,uint32(z)+4)
if ad==0{goto i
}
c6= *_i32(a,uint32(ad))
if c6!=1{goto i
}
c7= *_i32(a,uint32(ad)+8)
c8= *_i32(a,uint32(c7))
c9= *_i32(a,uint32(l1))
if c8==c9{ae=ac
goto ab
}
i:ae=ac+1
ab:Fn16142(m,z)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
A=0
if b==A{C=A
goto v
}
B= *_i32(a,uint32(b)+20)
if B<=0{C=A
goto v
}
bh=1
bi=B-bh
*_i32(a,uint32(b)+20)=bi
bj= *_i32(a,uint32(b)+28)
if B!=bh{goto ac
}
bk=A
ad: *_i32(a,uint32(b)+16)=bk
bl=bj+bi<<2
dc= *_i32(a,uint32(bl))
*_i32(a,uint32(bl))=0
C=dc
v:if C!=0{z=C
ac=ae
goto aa
}
if ae==0{goto u
}
Fn16274(m,b,1903,9754818,0)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
u:de= *_i32(a,uint32(l1)+140)
if de==0{goto ae
}
Fn16142(m,ab)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
af=a4
r:if b!=0{goto af
}
ag:ah=af
goto f
F:bA= *(*int32)(unsafe.Add(a,_consts[133]))
ai=m.T0[bA].(func(*base.Module,int32)int32)(m,40)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
*_i32(a,uint32(b)+28)=ai
if ai!=0{*_i32(a,uint32(b)+24)=10
*_i64(a,uint32(b)+16)=0
goto G
}
Fn16138(m,b)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto c
o:Fn16275(m,b,a2)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV= *_i32(a,uint32(b))
Z=cV
ah:cW=int32(*_u8(a,uint32(Z)))
switch cW{case 0:goto c
default:case 9,10,13,32:goto ai
}
Fn16139(m,b,7)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto c
J:Fn16206(m,b)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
a2=D
goto o
I:aj=E+1
*_i32(a,uint32(b))=aj
E=aj
goto H
K:Fn16139(m,b,7)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto c
M:bK= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[bK].(func(*base.Module,int32))(m,c)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn16139(m,b,7)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto b
g:bR= *(*int32)(unsafe.Add(a,_consts[133]))
d=m.T0[bR].(func(*base.Module,int32)int32)(m,H+1)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if d!=0{goto aj
}
Fn16138(m,b)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[cl].(func(*base.Module,int32))(m,c)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto b
N:H=0
goto Q
O:an=al
goto P
e:cH= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[cH].(func(*base.Module,int32))(m,d)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[cJ].(func(*base.Module,int32))(m,c)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto b
w:Fn16275(m,b,aQ)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
*_i32(a,uint32(b))=aF
*_i32(a,uint32(b)+4)=aE
goto e
x:if aL!=61{goto ak
}
j=V
al: *_i32(a,uint32(b))=j
cz=int32(*_u8(a,uint32(j)))
aP=cz-9
if 23<uint32(aP){goto y
}
if int32(1)<<(uint(aP)%32)&8388627==0{goto y
}
j=j+1
goto al
am: *_i32(a,uint32(b))=U
*_i32(a,uint32(b)+4)=T
cn= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[cn].(func(*base.Module,int32))(m,d)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[cp].(func(*base.Module,int32))(m,c)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
Fn16139(m,b,16)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto b
aj:bT= *_i32(a,uint32(b))
f=bT
g=d
e=1
z:k=int32(*_u8(a,uint32(f)))
switch k-40{case 0:goto an
case 1:goto ao
default:}
if k==94{goto ap
}
if k!=0{i=k
h=e
goto d
}
ap=0
*_u8(a,uint32(g))=uint8(ap)
if e==ap{goto j
}
bU= *_i32(a,uint32(b))
bV=int32(*_u8(a,uint32(bU)))
if bV!=0{goto j
}
bW= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[bW].(func(*base.Module,int32))(m,c)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[bY].(func(*base.Module,int32))(m,d)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn16139(m,b,16)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto b
j:av=8657226
if c==av{goto aq
}
if c==0{goto ar
}
J=c
K=av
as:aw=int32(*_u8(a,uint32(J)))
b4=int32(*_u8(a,uint32(K)))
if aw!=b4{goto at
}
ax=1
if aw!=0{J=J+ax
K=K+ax
goto as
}
l=1
k:if l==0{goto au
}
av:dr= *_i64(a,uint32(b))
*_i32(a,uint32(b))=d
*_i32(a,uint32(b)+4)=d
O= *_i32(a,uint32(b)+12)
*_i64(a,uint32(O)+68)=4294967297
b6= *_i32(a,uint32(O))
*_i32(a,uint32(O)+4)=b6
Fn16248(m,b)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_i64(a,uint32(b))=dr
goto e
aw: *_i32(a,uint32(b))=f+1
b3=0
*_u8(a,uint32(g))=uint8(b3)
goto j
d: *_u8(a,uint32(g))=uint8(i)
at=g+1
I= *_i32(a,uint32(b))
b2=int32(*_u8(a,uint32(I)))
if b2==0{f=I
g=at
e=h
goto z
}
au=I+1
*_i32(a,uint32(b))=au
f=au
g=at
e=h
goto z
ap:ar=int32(*_u8(a,uint32(f)+1))
if uint32(ar-40)<2{goto A
}
if ar==94{goto A
}
i=94
h=e
goto d
an:i=40
h=e+1
goto d
ao:aq=e-1
if aq==0{goto aw
}
i=41
h=aq
goto d
A:as=f+1
*_i32(a,uint32(b))=as
b1=int32(*_u8(a,uint32(as)))
i=b1
h=e
goto d
ax:aB=8492641
if c==aB{goto ay
}
if c==0{goto az
}
P=c
Q=aB
aA:aC=int32(*_u8(a,uint32(P)))
b8=int32(*_u8(a,uint32(Q)))
if aC!=b8{goto aB
}
aD=1
if aC!=0{P=P+aD
Q=Q+aD
goto aA
}
o=1
l:if o!=0{goto aC
}
aH=8565601
if c==aH{goto aD
}
if c==0{goto aE
}
R=c
S=aH
aF:aI=int32(*_u8(a,uint32(R)))
ch=int32(*_u8(a,uint32(S)))
if aI!=ch{goto aG
}
aJ=1
if aI!=0{R=R+aJ
S=S+aJ
goto aF
}
p=1
m:if p!=0{goto aH
}
Fn16274(m,b,1900,9827179,c)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto e
aq:l=1
goto k
ar:l=0
goto k
at:l=0
goto k
au:ay=9418160
if c==ay{goto aI
}
if c==0{goto aJ
}
L=c
N=ay
aK:az=int32(*_u8(a,uint32(L)))
b5=int32(*_u8(a,uint32(N)))
if az!=b5{goto aL
}
aA=1
if az!=0{L=L+aA
N=N+aA
goto aK
}
n=1
n:if n==0{goto ax
}
goto av
aI:n=1
goto n
aJ:n=0
goto n
aL:n=0
goto n
ay:o=1
goto l
az:o=0
goto l
aB:o=0
goto l
aC:aE= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=d
aF= *_i32(a,uint32(b))
*_i32(a,uint32(b))=d
b9=int32(*_u8(a,uint32(d)))
if b9==47{goto aM
}
aG=Fn16237(m,b)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if aG!=0{aQ=aG
goto w
}
*_i32(a,uint32(b))=aF
*_i32(a,uint32(b)+4)=aE
cc= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[cc].(func(*base.Module,int32))(m,d)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[ce].(func(*base.Module,int32))(m,c)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
Fn16139(m,b,7)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
goto b
aM:Fn16206(m,b)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
aQ=0
goto w
aD:p=1
goto m
aE:p=0
goto m
aG:p=0
goto m
aH:T= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=d
U= *_i32(a,uint32(b))
*_i32(a,uint32(b))=d
q=Fn16236(m,b)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if q==0{goto am
}
aK= *_i32(a,uint32(b))
V=aK+1
W=aK
aN:aL=int32(*_u8(a,uint32(W)))
aM=aL-9
if 23<uint32(aM){goto x
}
if int32(1)<<(uint(aM)%32)&8388627==0{goto x
}
aN=1
aO=W+aN
*_i32(a,uint32(b))=aO
V=V+aN
W=aO
goto aN
ak: *_i32(a,uint32(b))=U
*_i32(a,uint32(b)+4)=T
cs= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[cs].(func(*base.Module,int32))(m,q)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[cu].(func(*base.Module,int32))(m,d)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[cw].(func(*base.Module,int32))(m,c)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
Fn16139(m,b,16)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto b
aO:cA= *_i32(a,uint32(b)+12)
cB=Fn16171(m,cA,q,j)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if cB<0{goto aP
}
aQ: *_i32(a,uint32(b))=U
*_i32(a,uint32(b)+4)=T
cE= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[cE].(func(*base.Module,int32))(m,q)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto e
y:goto aO
aP:Fn16138(m,b)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto aQ
R:aS=base.B2i32(aR!=1900)
goto S
p:cQ= *_i32(a,uint32(b))
Y=cQ
aR:cR=int32(*_u8(a,uint32(Y)))
aZ=cR-9
if 23<uint32(aZ){goto B
}
if int32(1)<<(uint(aZ)%32)&8388627==0{goto B
}
a0=Y+1
*_i32(a,uint32(b))=a0
Y=a0
goto aR
T:cN= *_i32(a,uint32(aW+s<<2-8))
aX=cN
goto U
aS:a1=Fn16237(m,b)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if a1!=0{c=a1
goto L
}
goto c
B:goto aS
ai:a3=Z+1
*_i32(a,uint32(b))=a3
Z=a3
goto ah
s:u=0
if b==u{aa=u
goto C
}
v= *_i32(a,uint32(b)+20)
if v<=0{aa=u
goto C
}
a7=1
a8=v-a7
*_i32(a,uint32(b)+20)=a8
a9= *_i32(a,uint32(b)+28)
if v!=a7{goto aT
}
ba=u
aU: *_i32(a,uint32(b)+16)=ba
bb=a9+a8<<2
c2= *_i32(a,uint32(bb))
*_i32(a,uint32(bb))=0
aa=c2
C:ab=aa
goto X
aT:c1= *_i32(a,uint32(a9+v<<2-8))
ba=c1
goto aU
Y:c3= *_i32(a,uint32(be+x<<2-8))
bf=c3
goto Z
ac:db= *_i32(a,uint32(bj+B<<2-8))
bk=db
goto ad
ae:af=ab
goto r
af:bm= *_i32(a,uint32(b)+28)
if bm!=0{goto aV
}
aW:bs= *_i32(a,uint32(b)+32)
if bs!=0{goto aX
}
D:dp= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[dp].(func(*base.Module,int32))(m,b)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
goto ag
aV:dg= *_i32(a,uint32(b)+20)
if 0<dg{goto aY
}
br=bm
aZ:dm= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[dm].(func(*base.Module,int32))(m,br)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
goto aW
aY:ag=0
bn=0
a0:dh= *_i32(a,uint32(b)+28)
bo= *_i32(a,uint32(dh+ag))
bp= *_i32(a,uint32(b)+12)
if bp!=0{goto a1
}
Fn16142(m,bo)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
a2:bq=bn+1
dk= *_i32(a,uint32(b)+20)
if bq<dk{ag=ag+4
bn=bq
goto a0
}
dl= *_i32(a,uint32(b)+28)
br=dl
goto aZ
a1:Fn16146(m,bp,bo)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
goto a2
aX:Fn16141(m,bs)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto D
goto D
}
func Fn16603(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,ch,c,f,g,i,j,k,ci,aN,u,cj,ck,cl,cm,aO int32
var V,cn,aP,W,aQ,r,co,aR,v,cp,cq,cr,cs,aS,X,ct int32
var aT,Y,aU,aV,w,cu,cv,cw,cx,aW,Z,cy,aX,aa,aY,aZ int32
var x,cz,y,cA,ab,cB,cC,ac,a0,a1,cD,cE,cF,cG,cH,cI int32
var D,E,F,ad,a2,a3,a4,ae,a5,a6,a7,G,n,d,s,t int32
var a8,cJ,cK,a9,cL,cM,ba,cN,cO,bb,cP,cQ,af,z,cR,A int32
var bc,cS,cT,H,ag,cU,ah,cV,bd,be,cW,bf,cX,cY,I,ai int32
var cZ,aj,c0,bg,bh,c1,bi,bj,c2,c3,bk,J,ak,c4,al,c5 int32
var bl,bm,c6,bn,K,am,c7,an,c8,bo,bp,c9,bq,L,ao,da int32
var ap,db,br,bs,dc,bt,N,aq,dd,ar,de,bu,bv,df,bw,O int32
var as,dg,at,dh,bx,by,di,bz,P,au,dj,av,dk,bA,bB,dl int32
var bC,Q,aw,dm,ax,dn,bD,bE,do,bF,o,bG,dp,p,bH,bI int32
var dq,ay,bJ,dr,bK,bL,R,ds,az,dt,aA,du,aB,S,q,h int32
var bM,e,B,T,aC,bN,dv,dw,dx,bO,aD,aE,bP,dy,bQ,dz int32
var bR,bS,bT,bU,bV,bW,bX,aF,bY,dA,dB,bZ,aG,b0,U,dC int32
var dD,dE,b1,b2,dF,aH,b3,dG,aI,b4,dH,b5,aJ,dI,b6,b7 int32
var b8,aK,dJ,aL,dK,b9,ca,dL,aM,cb,dM,cc,C,dN,dO,cd int32
var dP,ce,cf,dQ,dR,dS,cg,dT,b int32
l=0
ch=m.G0
c=ch+ -64
m.G0=c
if l1<=l{goto f
}
if l0==0{goto f
}
if l2==0{goto f
}
f=l0
g=l1
i=l
j=l
k=l
v:ci=int32(*_i8(a,uint32(f)))
aN=Fn37982(m,24120072,ci,6)
a=m.M
if aN!=0{aQ=aN
goto j
}
u=0
w:cj=int32(*_i8(a,uint32(u)+uint32(_consts[134])))
ck=Fn18778(m,cj)
a=m.M
cl=int32(*_i8(a,uint32(f+u)))
cm=Fn18778(m,cl)
a=m.M
aO=ck-cm
if aO!=0{W=aO
goto k
}
V=0
cn=int32(*_u8(a,uint32(u)+uint32(_consts[134])))
if cn==V{W=V
goto k
}
aP=u+1
if uint32(aP)<1{u=aP
goto w
}
W=V
k:if W==0{aQ=9320218
goto j
}
G=f
n=g
d=i
s=j
t=k
g:a8= *_i32(a,uint32(l2)+8)
cJ= *_i32(a,uint32(l2)+4)
if a8==cJ{goto x
}
y:ba= *_i32(a,uint32(l2)+32)
cN= *_i32(a,uint32(l2)+28)
if ba==cN{goto z
}
A:if 63<n{goto B
}
if n!=0{goto C
}
D:af=0
*_u8(a,uint32(n+c))=uint8(af)
z= *_i32(a,uint32(l2))
cR= *_i32(a,uint32(z)+980)
if cR==af{goto l
}
A=16
bc=af
E:cS= *_i32(a,uint32(z)+976)
cT= *_i32(a,uint32(cS+A-16))
H=cT
ag=c
F:cU=int32(*_i8(a,uint32(H)))
ah=Fn18778(m,cU)
a=m.M
cV=int32(*_i8(a,uint32(ag)))
bd=Fn18778(m,cV)
a=m.M
if ah!=bd{bf=bd
goto G
}
be=1
cW=int32(*_u8(a,uint32(H)))
if cW!=0{H=H+be
ag=ag+be
goto F
}
bf=ah
G:if ah-bf==0{goto m
}
cX= *_i32(a,uint32(z)+976)
cY= *_i32(a,uint32(cX+A-12))
I=cY
ai=c
H:cZ=int32(*_i8(a,uint32(I)))
aj=Fn18778(m,cZ)
a=m.M
c0=int32(*_i8(a,uint32(ai)))
bg=Fn18778(m,c0)
a=m.M
if aj!=bg{bi=bg
goto I
}
bh=1
c1=int32(*_u8(a,uint32(I)))
if c1!=0{I=I+bh
ai=ai+bh
goto H
}
bi=aj
I:if aj-bi==0{goto m
}
bj=bc+1
c2= *_i32(a,uint32(z)+980)
if uint32(bj)<uint32(c2){A=A+40
bc=bj
goto E
}
l:J=c
ak=9332413
J:c4=int32(*_i8(a,uint32(J)))
al=Fn18778(m,c4)
a=m.M
c5=int32(*_i8(a,uint32(ak)))
bl=Fn18778(m,c5)
a=m.M
if al!=bl{bn=bl
goto K
}
bm=1
c6=int32(*_u8(a,uint32(J)))
if c6!=0{J=J+bm
ak=ak+bm
goto J
}
bn=al
K:if al-bn==0{o=24120096
goto c
}
K=c
am=9326888
L:c7=int32(*_i8(a,uint32(K)))
an=Fn18778(m,c7)
a=m.M
c8=int32(*_i8(a,uint32(am)))
bo=Fn18778(m,c8)
a=m.M
if an!=bo{bq=bo
goto M
}
bp=1
c9=int32(*_u8(a,uint32(K)))
if c9!=0{K=K+bp
am=am+bp
goto L
}
bq=an
M:if an-bq==0{o=24120104
goto c
}
L=c
ao=9324388
N:da=int32(*_i8(a,uint32(L)))
ap=Fn18778(m,da)
a=m.M
db=int32(*_i8(a,uint32(ao)))
br=Fn18778(m,db)
a=m.M
if ap!=br{bt=br
goto O
}
bs=1
dc=int32(*_u8(a,uint32(L)))
if dc!=0{L=L+bs
ao=ao+bs
goto N
}
bt=ap
O:if ap-bt==0{o=24120112
goto c
}
N=c
aq=9320127
P:dd=int32(*_i8(a,uint32(N)))
ar=Fn18778(m,dd)
a=m.M
de=int32(*_i8(a,uint32(aq)))
bu=Fn18778(m,de)
a=m.M
if ar!=bu{bw=bu
goto Q
}
bv=1
df=int32(*_u8(a,uint32(N)))
if df!=0{N=N+bv
aq=aq+bv
goto P
}
bw=ar
Q:if ar-bw==0{o=24120120
goto c
}
O=c
as=9332444
R:dg=int32(*_i8(a,uint32(O)))
at=Fn18778(m,dg)
a=m.M
dh=int32(*_i8(a,uint32(as)))
bx=Fn18778(m,dh)
a=m.M
if at!=bx{bz=bx
goto S
}
by=1
di=int32(*_u8(a,uint32(O)))
if di!=0{O=O+by
as=as+by
goto R
}
bz=at
S:if at-bz==0{o=24120128
goto c
}
P=c
au=9326908
T:dj=int32(*_i8(a,uint32(P)))
av=Fn18778(m,dj)
a=m.M
dk=int32(*_i8(a,uint32(au)))
bA=Fn18778(m,dk)
a=m.M
if av!=bA{bC=bA
goto U
}
bB=1
dl=int32(*_u8(a,uint32(P)))
if dl!=0{P=P+bB
au=au+bB
goto T
}
bC=av
U:if av-bC==0{o=24120136
goto c
}
Q=c
aw=9324506
V:dm=int32(*_i8(a,uint32(Q)))
ax=Fn18778(m,dm)
a=m.M
dn=int32(*_i8(a,uint32(aw)))
bD=Fn18778(m,dn)
a=m.M
if ax!=bD{bF=bD
goto W
}
bE=1
do=int32(*_u8(a,uint32(Q)))
if do!=0{Q=Q+bE
aw=aw+bE
goto V
}
bF=ax
W:if ax-bF!=0{goto X
}
o=24120144
c:bG=int32(*_u16(a,uint32(o)+4))
if bG!=0{p=bG
goto n
}
X:if t==0{goto Y
}
if s!=0{goto Z
}
dp= *_i32(a,uint32(l2)+40)
if dp!=0{goto aa
}
*_i32(a,uint32(l2)+40)=1
b=d
a:m.G0=c- -64
return b
f:Fn17928(m)
a=m.M
dR=m.ExcPending
if dR!=0{goto b
}
Fn17929(m,9134275,1320,9140168)
a=m.M
dS=m.ExcPending
if dS!=0{goto b
}
cg=0
Fn17930(m,20,414,cg,cg)
a=m.M
dT=m.ExcPending
if dT!=0{goto b
}
b=l
goto a
ab:if ae==0{b=r
goto a
}
G=a4
n=ae
d=a5
s=a6
t=a7
goto g
j:r= -1
co=int32(*_u8(a,uint32(aQ)))
switch co-42{case 0:goto ac
default:case 3:goto ad
case 5,16:b=r
goto a
case 21:goto ae
}
switch g-7{case 0:goto af
default:case 8:goto ag
}
a4=f
ae=g
a5=i
a6=j
a7=k
ah:goto ab
h:ad=1
a2=g-ad
a3=f+ad
if ad<g{f=a3
g=a2
i=D
j=E
k=F
goto v
}
a4=a3
ae=a2
a5=D
a6=E
a7=F
goto ah
o:if i|j!=0{b=r
goto a
}
x= *_i32(a,uint32(aZ)+4)
cz=Fn37997(m,x)
a=m.M
y=Fn18826(m,cz+2,9134275,1383)
a=m.M
cA=m.ExcPending
if cA!=0{goto b
}
if y==0{goto ai
}
ab=0
if k==ab{ac=ab
goto p
}
cB=int32(*_u8(a,uint32(x)))
if cB==42{ac=ab
goto p
}
cC=42
*_u8(a,uint32(y))=uint8(cC)
ac=1
p:a0=y+ac
a1=Fn37997(m,x)
a=m.M
if a1!=0{goto aj
}
ak:cD=Fn37997(m,x)
a=m.M
cE=0
*_u8(a,uint32(cD+a0))=uint8(cE)
cF= *_i32(a,uint32(l2)+48)
*_i64(a,uint32(l2)+44)=4294967297
cG=Fn17613(m,y,47,1,10657,l2)
a=m.M
cH=m.ExcPending
if cH!=0{goto b
}
*_i32(a,uint32(l2)+48)=cF
*_i32(a,uint32(l2)+44)=0
Fn18829(m,y,9134275,1408)
a=m.M
cI=m.ExcPending
if cI!=0{goto b
}
b=cG
goto a
ag:aV=0
if g==aV{goto al
}
w=aV
am:cu=int32(*_i8(a,uint32(w)+uint32(_consts[135])))
cv=Fn18778(m,cu)
a=m.M
cw=int32(*_i8(a,uint32(f+w)))
cx=Fn18778(m,cw)
a=m.M
aW=cv-cx
if aW!=0{aa=aW
goto q
}
Z=0
cy=int32(*_u8(a,uint32(w)+uint32(_consts[135])))
if cy==Z{aa=Z
goto q
}
aX=w+1
if uint32(aX)<uint32(g){w=aX
goto am
}
aa=Z
q:aY=aa
an:if aY!=0{goto ao
}
aZ=24120088
goto o
af:aR=0
if g==aR{goto ap
}
v=aR
aq:cp=int32(*_i8(a,uint32(v)+uint32(_consts[136])))
cq=Fn18778(m,cp)
a=m.M
cr=int32(*_i8(a,uint32(f+v)))
cs=Fn18778(m,cr)
a=m.M
aS=cq-cs
if aS!=0{Y=aS
goto r
}
X=0
ct=int32(*_u8(a,uint32(v)+uint32(_consts[136])))
if ct==X{Y=X
goto r
}
aT=v+1
if uint32(aT)<uint32(g){v=aT
goto aq
}
Y=X
r:aU=Y
ar:if aU!=0{goto as
}
aZ=24120080
goto o
ae:if i!=0{b=r
goto a
}
D=1
E=j
F=k
goto h
ad:if j!=0{b=r
goto a
}
D=i
E=1
F=k
goto h
ac:if k!=0{b=r
goto a
}
D=i
E=j
F=1
goto h
ap:aU=0
goto ar
as:G=f
n=7
d=i
s=j
t=k
goto g
al:aY=0
goto an
ao:G=f
n=15
d=i
s=j
t=k
goto g
b:return 0
ai:b=0
goto a
aj:base.MemoryCopy(m,a0,x,a1)
goto ak
x:cK= *_i32(a,uint32(l2)+12)
a9=Fn18723(m,cK,a8+32,2,9134275,1430)
a=m.M
cL=m.ExcPending
if cL!=0{goto b
}
if a9!=0{*_i32(a,uint32(l2)+12)=a9
cM= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=cM+32
goto y
}
b=0
goto a
z:cO= *_i32(a,uint32(l2)+36)
bb=Fn18723(m,cO,ba+32,2,9134275,1442)
a=m.M
cP=m.ExcPending
if cP!=0{goto b
}
if bb!=0{*_i32(a,uint32(l2)+36)=bb
cQ= *_i32(a,uint32(l2)+28)
*_i32(a,uint32(l2)+28)=cQ+32
goto A
}
b=0
goto a
B:b= -1
goto a
C:base.MemoryCopy(m,c,G,n)
goto D
n:bH= *_i32(a,uint32(l2))
bI= *_i32(a,uint32(bH)+980)
if bI==0{goto s
}
dq= *_i32(a,uint32(bH)+976)
ay=dq+16
bJ=bI
at:dr=int32(*_u16(a,uint32(ay)))
if p!=dr{goto au
}
if s!=0{goto av
}
bL= *_i32(a,uint32(l2)+12)
R= *_i32(a,uint32(l2)+8)
if R==0{goto i
}
aM=bL
cb=R
aw:dM=int32(*_u16(a,uint32(aM)))
if p!=dM{goto ax
}
b=1
goto a
ay:c3= *_i32(a,uint32(z)+976)
bk=int32(*_u16(a,uint32(c3+A)))
if bk!=0{p=bk
goto n
}
goto l
m:goto ay
Y:b=d
goto a
Z:b=d
goto a
aa:b=d
goto a
i:C=1
*_i32(a,uint32(l2)+8)=R+C
*_u16(a,uint32(bL+R<<(uint(C)%32)))=uint16(p)
dN= *_i32(a,uint32(l2)+24)
dO= *_i32(a,uint32(l2)+20)
cd=dN+dO<<2
dP= *_i32(a,uint32(cd))
*_i32(a,uint32(cd))=dP+C
if t==0{b=C
goto a
}
*_i32(a,uint32(l2)+40)= -1
ce= *_i32(a,uint32(l2)+32)
cf=1
*_i32(a,uint32(l2)+32)=ce+cf
dQ= *_i32(a,uint32(l2)+36)
*_u16(a,uint32(dQ+ce<<(uint(cf)%32)))=uint16(p)
b=C
goto a
av:az= *_i32(a,uint32(l2)+8)
if az==0{goto az
}
dt= *_i32(a,uint32(l2)+12)
aA= *_i32(a,uint32(l2)+24)
du= *_i32(a,uint32(aA))
aB=0
S=aB
q=aB
h=aB
bM=du
e=l
B=l
T=l
aA:aC=S+dt
bN=int32(*_u16(a,uint32(aC)))
if p!=bN{goto aB
}
aF=1
*_i32(a,uint32(l2)+8)=az-aF
bY=aA+e<<2
dA= *_i32(a,uint32(bY))
*_i32(a,uint32(bY))=dA-aF
dB= *_i32(a,uint32(l2)+8)
bZ=(dB-q)<<(uint(aF)%32)
if bZ!=0{goto aC
}
aD:aG= *_i32(a,uint32(l2)+32)
if uint32(aG)<=uint32(h){goto d
}
b0= *_i32(a,uint32(l2)+36)
U=b0+h<<1
dC=int32(*_u16(a,uint32(U)))
if dC!=p{goto d
}
if uint32(B)<uint32(T){goto e
}
dD= *_i32(a,uint32(l2)+20)
if uint32(dD)<=uint32(e){goto e
}
dE= *_i32(a,uint32(l2)+24)
b1= *_i32(a,uint32(dE+e<<2))
if b1==0{goto e
}
b2=b1+B
if uint32(b2)<=uint32(q){goto aE
}
aH= *_i32(a,uint32(l2)+12)
b3=h+1
if uint32(aG)<=uint32(b3){aJ=aH
goto t
}
dG=int32(*_u16(a,uint32(b0+b3<<1)))
aI=S+aH
b4=b2
aF:dH=int32(*_u16(a,uint32(aI)))
if dH==dG{goto e
}
b5=b4-1
if q!=b5{aI=aI+2
b4=b5
goto aF
}
aJ=aH
t:dI=int32(*_u16(a,uint32(aJ+B<<1)))
*_u16(a,uint32(U))=uint16(dI)
d:aK=1
dJ= *_i32(a,uint32(l2)+24)
aL=dJ+e<<2
dK= *_i32(a,uint32(aL))
if dK!=0{b=aK
goto a
}
b9= *_i32(a,uint32(l2)+20)
if uint32(b9)<=uint32(e){b=aK
goto a
}
ca=(b9-e)<<2
if ca!=0{goto aG
}
aH:dL= *_i32(a,uint32(l2)+20)
*_i32(a,uint32(l2)+20)=dL-1
b=aK
goto a
s:if t==0{goto aI
}
if s!=0{goto aJ
}
ds= *_i32(a,uint32(l2)+40)
if ds!=0{goto aK
}
*_i32(a,uint32(l2)+40)=1
b=d
goto a
au:bK=bJ-1
if bK!=0{ay=ay+40
bJ=bK
goto at
}
goto s
aI:b=d
goto a
aJ:b=d
goto a
aK:b=d
goto a
az:b=1
goto a
aB:dv= *_i32(a,uint32(l2)+32)
if uint32(dv)<=uint32(h){aD=h
aE=T
goto u
}
dw= *_i32(a,uint32(l2)+36)
dx=int32(*_u16(a,uint32(dw+h<<1)))
if bN!=dx{aD=h
aE=T
goto u
}
bO=1
aD=h+bO
aE=q+bO
u:bP=bM-1
if bP==0{goto aL
}
bT=bP
bU=e
bV=B
aM:bW=1
bX=q+bW
if az!=bX{S=S+2
q=bX
h=aD
bM=bT
e=bU
B=bV
T=aE
goto aA
}
b=bW
goto a
aL:dy= *_i32(a,uint32(l2)+20)
if uint32(e)<uint32(dy){goto aN
}
bR=e
bS=0
aO:bT=bS
bU=bR
bV=q+1
goto aM
aN:bQ=e+1
dz= *_i32(a,uint32(aA+bQ<<2))
bR=bQ
bS=dz
goto aO
aC:base.MemoryCopy(m,aC,aC+2,bZ)
goto aD
e:b6=1
b7=aG-b6
*_i32(a,uint32(l2)+32)=b7
b8=(b7-h)<<(uint(b6)%32)
if b8==0{goto d
}
base.MemoryCopy(m,U,U+2,b8)
goto d
aE:dF= *_i32(a,uint32(l2)+12)
aJ=dF
goto t
aG:base.MemoryCopy(m,aL,aL+4,ca)
goto aH
ax:cc=cb-1
if cc!=0{aM=aM+2
cb=cc
goto aw
}
goto i
goto i
}
func Fn16814(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,aL,d,u,v,aM,w,U,aN,aO,aP,aQ,V,aR,W,X int32
var aS,Y,x,Z,aa,aT,aU,y,aV,aW,ab,aX,e,aY,aZ,a0 int32
var a1,z,a2,A,ac,ad,a3,q,l,a4,a5,ae,r,a6,a7,af int32
var ag,i,j,k,a8,n,f,h,o,ah,ai,a9,ba,aj,bb,p int32
var bc,bd,B,be,bf,bg,bh,C,bi,ak,bj,bk,bl,al,bm,s int32
var am,bn,bo,bp,bq,br,bs,bt,bu,D,bv,bw,bx,by,bz,bA int32
var an,g,bB,bC,bD,E,bE,ao,bF,bG,bH,bI,bJ,bK,ap,bL int32
var F,bM,bN,bO,bP,bQ,bR,bS,bT,G,bU,bV,bW,bX,t,bY int32
var bZ,b0,b1,b2,b3,b4,b5,H,b6,b7,b8,I,b9,ca,cb,cc int32
var cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,J,co,cp,cq,aq int32
var cr,cs,ct,cu,cv,cw,cx,cy,K,cz,cA,cB,cC,cD,cE,cF int32
var cG,cH,cI,L,cJ,cK,cL,cM,ar,cN,as,cO,cP,cQ,cR,cS int32
var cT,cU,cV,cW,cX,cY,at,cZ,au,N,av,O,c0,c1,aw,ax int32
var ay,c2,c3,P,c4,Q,az,aA,aB,R,c5,c6,c7,c8,S,aC int32
var c9,aD,T,da,db,dc,dd,de,aE,aF,df,dg,aG,dh,di,b int32
var aH,dj,aI,aJ,dk,aK,dl int64
c=0
aL=m.G0
d=aL-16
m.G0=d
*_i32(a,uint32(d)+4)=c
*_i32(a,uint32(l0)+2256)=c
*_i32(a,uint32(d))=c
u=2
v= *_i32(a,uint32(l0)+1896)
aM= *_i32(a,uint32(v))
if aM!=772{b=u
goto b
}
w= *_i32(a,uint32(l0)+4)
U= *_i32(a,uint32(v)+744)
if U==0{goto q
}
r:aO= *_i32(a,uint32(l0)+1856)
if aO==1{goto s
}
Y=v
x=c
Z=U
t:if Z==0{goto h
}
aa= *_i32(a,uint32(Y)+716)
if aa==0{goto u
}
aW= *_i32(a,uint32(aa)+52)
ab=aW&255
if uint32(ab)<=14{goto v
}
e=0
w:if e==0{goto h
}
aY= *_i32(a,uint32(l0)+1856)
if aY!=1{goto i
}
if e==x{goto i
}
i=e
j=c
k=c
d:a8= *_i32(a,uint32(l0)+1900)
if a8==0{b=u
goto b
}
n=i
f=1
h=j
o=k
f:ah= *_i32(a,uint32(l0)+1900)
if ah==0{goto x
}
a9= *_i32(a,uint32(ah)+716)
ba= *_i32(a,uint32(a9)+52)
aj=ba&255
if uint32(aj)<=14{goto y
}
p=0
z:if p==0{goto A
}
bf= *_i32(a,uint32(l0)+1856)
if bf!=1{goto j
}
if x==p{goto j
}
Fn17928(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn17929(m,9121362,1406,8805596)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
C=0
Fn16899(m,l0,80,219,C,C)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
b=C
b:m.G0=d+16
return b
q:aN= *_i32(a,uint32(l0)+1900)
if aN==0{b=u
goto b
}
goto r
h:i=0
j=c
k=c
goto d
s:aP= *_i32(a,uint32(l0)+4)
aQ=Fn16340(m,l0)
a=m.M
V=aQ&255
if uint32(V)<=14{goto B
}
W=0
C:X= *_i32(a,uint32(l0)+1896)
aS= *_i32(a,uint32(X)+744)
Y=X
x=W
Z=aS
goto t
B:aR= *_i32(a,uint32(aP+V<<2)+840)
W=aR
goto C
u:Fn17928(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn17929(m,9121362,1294,8805596)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
y=0
Fn16899(m,l0,80,786691,y,y)
a=m.M
aV=m.ExcPending
if aV==0{b=y
goto b
}
a:return 0
v:aX= *_i32(a,uint32(w+ab<<2)+840)
e=aX
goto w
i:aZ= *_i32(a,uint32(l0)+2284)
if aZ!=0{goto D
}
E:aH=Fn19039(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
z= *_i32(a,uint32(l0)+1896)
a2= *_i32(a,uint32(z)+748)
dj= *_i64(a,uint32(z)+696)
aI=aH-dj
if uint64(aI)<=uint64(aH){goto F
}
aJ=0
G:dk=base.I64_div_u_s(aJ,int64(1000000000))
A=base.I32_wrap_i64(dk)
ac=A-base.B2i32(A!=0)
if uint32(a2)<uint32(ac){goto H
}
aK=base.I64_extend_i32_u(ac)*1000
ad=base.I32_wrap_i64(aK)
if 2<=uint32(A){goto I
}
J:a3= *_i32(a,uint32(z)+752)
q=a3+ad
l=Fn18082(m,e)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if l<=0{i=e
j=l
k=q
goto d
}
a5= *_i32(a,uint32(l0)+2256)
ae=a5+1
*_i32(a,uint32(l0)+2256)=ae
r=0
a6= *_i32(a,uint32(l0)+2284)
if a6==r{n=e
f=r
h=l
o=q
goto f
}
a7= *_i32(a,uint32(l0)+2396)
if a7!=1{n=e
f=r
h=l
o=q
goto f
}
*_i32(a,uint32(l0)+2420)=ae
n=e
f=r
h=l
o=q
goto f
K:af= *_i32(a,uint32(l0)+2420)
*_i32(a,uint32(l0)+2256)=af
ag=0
if ag<af{n=e
f=ag
h=c
o=c
goto f
}
i=e
j=c
k=c
goto d
D:a0= *_i32(a,uint32(l0)+2396)
if a0==0{goto K
}
goto E
F:aJ=aI
goto G
H:i=e
j=0
k=c
goto d
I:if base.I32_wrap_i64(int64(uint64(aK)>>32))!=0{i=e
j=0
k=ad
goto d
}
goto J
k:bn=Fn18870(m,l1,41,2)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{goto l
}
bp=Fn18859(m,l1,2)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp==0{goto l
}
br=Fn18859(m,l1,2)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br!=0{goto L
}
l:Fn17928(m)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn17929(m,9121362,1421,8805596)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
D=0
Fn16899(m,l0,80,786691,D,D)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
b=D
goto b
x:ai=0
s=ai
am=ai
goto k
y:bb= *_i32(a,uint32(w+aj<<2)+840)
p=bb
goto z
A:Fn17928(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn17929(m,9121362,1397,8805596)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
B=0
Fn16899(m,l0,80,219,B,B)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
b=B
goto b
j:ak=Fn18082(m,p)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if 0<ak{s=ak
am=p
goto k
}
Fn17928(m)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn17929(m,9121362,1412,8805596)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
al=0
Fn16899(m,l0,80,219,al,al)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
b=0
goto b
L:bw= *_i32(a,uint32(l0)+2284)
if bw==0{goto m
}
bx= *_i32(a,uint32(l0)+2396)
if bx!=0{goto m
}
by= *_i32(a,uint32(l0)+1908)
bz= *_i32(a,uint32(l0)+1896)
bA= *_i32(a,uint32(bz)+744)
an=by+(bA+(s+h))+4
g=Fn18826(m,an,9121362,1441)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if g==0{goto M
}
ao=0
bF= *_i32(a,uint32(w))
bG=Fn19282(m,bF,g,an,ao)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG<=0{goto N
}
F=g+4
if f==0{goto O
}
t=F
P:bY= *_i32(a,uint32(l0)+1900)
if bY!=0{goto Q
}
I=t
R:b9=Fn18860(m,l1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9==0{goto e
}
cb=Fn18859(m,l1,2)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb==0{goto e
}
if f==0{goto S
}
T:cf= *_i32(a,uint32(l0)+1900)
if cf!=0{goto U
}
V:ci=Fn18860(m,l1)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if ci==0{goto e
}
ck=Fn18860(m,l1)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if ck!=0{goto W
}
e:Fn17928(m)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
Fn17929(m,9121362,1483,8805596)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
J=0
Fn16899(m,l0,80,786691,J,J)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
Fn18829(m,g,9121362,1484)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
b=J
goto b
g:b=1
goto b
m:if f!=0{goto n
}
aq= *_i32(a,uint32(l0)+1896)
cr= *_i32(a,uint32(aq)+740)
cs= *_i32(a,uint32(aq)+744)
ct=Fn18873(m,l1,cr,cs,2)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if ct!=0{goto X
}
Y:Fn17928(m)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
Fn17929(m,9121362,1495,8805596)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
K=0
Fn16899(m,l0,80,786691,K,K)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
b=K
goto b
M:Fn17928(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn17929(m,9121362,1443,8805596)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
E=0
Fn16899(m,l0,80,786691,E,E)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
b=E
goto b
N:Fn18829(m,g,9121362,1448)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Fn17928(m)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
Fn17929(m,9121362,1449,8805596)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
ap=0
Fn16899(m,l0,80,786691,ap,ap)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
b=ao
goto b
O:dl=int64(*_u32(a,uint32(g)))
bM= *_i32(a,uint32(l0)+1896)
bN= *_i32(a,uint32(bM)+744)
bO=Fn18873(m,l1,F,bN,2)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO!=0{goto Z
}
aa:Fn17928(m)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
Fn17929(m,9121362,1460,8805596)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
G=0
Fn16899(m,l0,80,786691,G,G)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn18829(m,g,9121362,1461)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
b=G
goto b
ab:bW= *_i32(a,uint32(l0)+1896)
bX= *_i32(a,uint32(bW)+744)
t=F+bX
goto P
Z:bQ=Fn18870(m,l1,dl,4)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ!=0{goto ab
}
goto aa
Q:bZ= *_i32(a,uint32(l0)+1908)
b0=Fn18873(m,l1,t,bZ,2)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if b0!=0{goto ac
}
ad:Fn17928(m)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn17929(m,9121362,1469,8805596)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
H=0
Fn16899(m,l0,80,786691,H,H)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Fn18829(m,g,9121362,1470)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b=H
goto b
ae:b8= *_i32(a,uint32(l0)+1908)
I=t+b8
goto R
ac:b2=Fn18870(m,l1,0,4)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2!=0{goto ae
}
goto ad
W:Fn18829(m,g,9121362,1487)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto g
S:cd=Fn18873(m,l1,I,h,1)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd==0{goto e
}
goto T
U:cg=Fn18873(m,l1,I,s,1)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if cg==0{goto e
}
goto V
n:cA= *_i32(a,uint32(l0)+1900)
if cA!=0{goto af
}
ag:cL=Fn18860(m,l1)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL==0{goto c
}
ar=d+12
if ar==0{goto ah
}
cN= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(ar))=cN
as=1
ai:if as==0{goto c
}
cO=Fn18859(m,l1,2)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if cO==0{goto c
}
if f==0{goto aj
}
ak:cS= *_i32(a,uint32(l0)+1900)
if cS!=0{goto al
}
am:cV=Fn18860(m,l1)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if cV==0{goto c
}
cX=Fn18860(m,l1)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX==0{goto c
}
at=d+8
if at==0{goto an
}
cZ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(at))=cZ
au=1
ao:if au==0{goto c
}
N=0
av= *_i32(a,uint32(l1)+20)
if av==N{ay=N
goto ap
}
O=av
aq:c0=Fn18858(m,l1,O,0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if c0==0{ax=N
goto ar
}
aw= *_i32(a,uint32(O))
if aw!=0{O=aw
goto aq
}
ax=1
ar:ay=ax
ap:if ay!=0{goto as
}
c:Fn17928(m)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
Fn17929(m,9121362,1525,8805596)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
P=0
Fn16899(m,l0,80,786691,P,P)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
b=P
goto b
X:cv=Fn18870(m,l1,base.I64_extend_i32_u(o),4)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if cv!=0{goto n
}
goto Y
af:cB= *_i32(a,uint32(l0)+1904)
cC= *_i32(a,uint32(l0)+1908)
cD=Fn18873(m,l1,cB,cC,2)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD!=0{goto at
}
au:Fn17928(m)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
Fn17929(m,9121362,1504,8805596)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
L=0
Fn16899(m,l0,80,786691,L,L)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
b=L
goto b
av:cK= *_i32(a,uint32(l0)+2256)
*_i32(a,uint32(l0)+2256)=cK+1
goto ag
at:cF=Fn18870(m,l1,0,4)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if cF!=0{goto av
}
goto au
as:Q=0
az= *_i32(a,uint32(l1)+4)
if az==Q{goto aw
}
R=az
ax:c5=int32(*_u8(a,uint32(l1)+24))
if c5&1!=0{goto ay
}
c8= *_i32(a,uint32(l1)+8)
S=R+c8
o:aC=S
az:c9= *_i32(a,uint32(d)+8)
aD=aC-c9
if f==0{goto aA
}
p:aE= *_i32(a,uint32(l0)+1900)
if aE==0{goto g
}
aF=0
df= *_i32(a,uint32(d)+12)
dg= *_i32(a,uint32(d))
aG=1
dh=Fn16754(m,l0,am,aD,df,aF,dg,aE,aG,aG)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if dh!=1{b=aF
goto b
}
goto g
ah:as=0
goto ai
aj:cQ=Fn18857(m,l1,h,d+4,1)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if cQ==0{goto c
}
goto ak
al:cT=Fn18857(m,l1,s,d,1)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if cT==0{goto c
}
goto am
an:au=0
goto ao
aw:aA= *_i32(a,uint32(l1))
if aA==0{S=Q
goto o
}
aB= *_i32(a,uint32(aA)+4)
if aB==0{S=Q
goto o
}
R=aB
goto ax
ay:c6= *_i32(a,uint32(l1)+16)
c7= *_i32(a,uint32(l1)+8)
aC=R+c6-c7
goto az
aA:T=0
da= *_i32(a,uint32(d)+12)
db= *_i32(a,uint32(d)+4)
dc= *_i32(a,uint32(l0)+1896)
dd=Fn16754(m,l0,n,aD,da,T,db,dc,1,T)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if dd!=1{b=T
goto b
}
goto p
goto p
}
func Fn20180(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bK,bL,bM,b,e,bN,Q,bO,bP,bQ,bR,ay,c,R,az,S int32
var T,U,V,W,bS,bT,aA,j,aB,X,aC,aD,Y,aE,aF,aG int32
var aH,bU,bV,z,k,A,f,aI,aJ,Z,aK,B,aL,bW,l,aM int32
var bX,bY,aa,aN,aO,ab,C,n,o,ac,D,aP,bZ,E,aQ,b0 int32
var b1,ad,p,ae,aR,aS,b2,b3,aT,af,aU,aV,g,aW,aX,b4 int32
var aY,b5,aZ,a0,a1,b6,b7,a2,F,a3,G,ag,b8,b9,a4,q int32
var a5,a6,ca,cb,ah,cc,cd,ce,cf,a7,d,ai,a8,aj,ak,al int32
var am,an,a9,cg,ch,r,ba,bb,ao,bc,ap,bd,be,bf,bg,ci int32
var cj,H,s,I,h,bh,bi,J,bj,aq,bk,ck,cl,cm,t,bl int32
var ar,bm,bn,as,u,v,K,at,L,cn,co,bo,cp,N,bp,au int32
var w,av,bq,br,cq,cr,bs,aw,bt,bu,i,bv,bw,bx,by,bz int32
var cs,ct,bA,bB,cu,cv,O,bC,P,ax,bD,cw,cx,x,bE,bF int32
var cy,cz,y,cA int32
var cB,bG,cC,cD,bH,cE,bI,cF,cG,bJ int64
bK=m.G0
bL=m.G4
if bK-bL<65536{goto h
}
bM=m.G0
m.G0=bM-32
b=l0+208
e= *_i32(a,uint32(l0)+640)
bN=int32(*_u8(a,uint32(l0)+52))
if bN&1!=0{goto i
}
if e!=0{goto j
}
cy=Fn20177(m,b,l1,l3,l2)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy==0{goto b
}
y=0
c:cA=m.G0
m.G0=cA+32
return y
h:base.Wasm_trap_unreachable()
for{}
b:y=1
goto c
i:if e!=0{goto k
}
ca=Fn20176(m,b,l1,l3,l2)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ca==0{goto b
}
y=0
goto c
k:cB= *_i64(a,uint32(b)+56)
bG=cB+base.I64_extend_i32_u(l2)
if uint64(bG)<=68719476704{goto l
}
a6= -1
m:if a6==0{goto b
}
y=0
goto c
l:Q= *_i32(a,uint32(b)+376)
*_i64(a,uint32(b)+56)=bG
bO= *_i32(a,uint32(b)+368)
if bO==0{goto n
}
if l2==0{goto o
}
*_i32(a,uint32(b)+368)=0
cC= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+388)=cC
cD= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+380)=cD
bH=0
*_i64(a,uint32(b)+64)=bH
*_i64(a,uint32(b)+72)=bH
c=16
p:R= *_i32(a,uint32(b)+12)
az=c&15
if az!=0{goto q
}
if uint32(l2)<16{z=l1
k=l2
A=l3
f=c
goto f
}
if c==0{z=l1
k=l2
A=l3
f=c
goto f
}
aE=l1
aF=l2
aG=l3
aH=c
r:bU= *_i32(a,uint32(b)+356)
m.T0[bU].(func(*base.Module,int32,int32,int32,int32))(m,b- -64,l0+304,l0+588,aH)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
z=aE
k=aF
A=aG
f=0
f:aI=8
aJ=int32(uint32((R^base.I32_rotr(R,int32(16)))&-16711936)>>(uint(aI)%32))^base.I32_rotr(R,aI)
if 3072<=uint32(k){goto s
}
C=z
n=k
o=A
ac=aJ
t:D=n&4080
if D!=0{goto u
}
ad=C
p=n
ae=o
aR=ac
v:if p==0{q=f
goto d
}
aS=l0+224
b2= *_i32(a,uint32(b)+372)
m.T0[b2].(func(*base.Module,int32,int32,int32))(m,b,aS,Q)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
aT=1
af=aR+aT
aU=8
*_i32(a,uint32(b)+12)=int32(uint32((af^base.I32_rotr(af,int32(16)))&-16711936)>>(uint(aU)%32))^base.I32_rotr(af,aU)
aV=0
if p!=aT{goto w
}
G=aV
ag=f
x:b8=int32(*_u8(a,uint32(G+aS)))
b9=int32(*_u8(a,uint32(ad+G)))
a4=b8^b9
*_u8(a,uint32(ae+G))=uint8(a4)
*_u8(a,uint32(l0+588+ag))=uint8(a4)
q=ag+1
d: *_i32(a,uint32(b)+364)=q
a5=0
y:a6=a5
goto m
n:bP= *_i32(a,uint32(b)+364)
c=bP
goto p
o:bQ= *_i32(a,uint32(b)+360)
m.T0[bQ].(func(*base.Module,int32,int32))(m,b- -64,l0+304)
a=m.M
bR=m.ExcPending
if bR==0{ay=0
*_i32(a,uint32(b)+368)=ay
a5=ay
goto y
}
a:return 0
q:if l2==0{q=c
goto d
}
S=l2
T=l1
U=l3
V=az
W=c
z:bS=int32(*_u8(a,uint32(V+(l0+224))))
bT=int32(*_u8(a,uint32(T)))
aA=bS^bT
*_u8(a,uint32(U))=uint8(aA)
*_u8(a,uint32(W+(l0+588)))=uint8(aA)
j=1
aB=S-j
X=W+j
aC=U+j
aD=T+j
Y=(V+j)&15
if Y==0{goto A
}
if S!=1{S=aB
T=aD
U=aC
V=Y
W=X
goto z
}
A:if Y==0{aE=aD
aF=aB
aG=aC
aH=X
goto r
}
q=X
goto d
s:Z=z
aK=k
B=A
aL=aJ
B:m.T0[e].(func(*base.Module,int32,int32,int32,int32,int32))(m,Z,B,192,Q,b)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
l=aL+192
aM=8
*_i32(a,uint32(b)+12)=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(aM)%32))^base.I32_rotr(l,aM)
bX= *_i32(a,uint32(b)+356)
m.T0[bX].(func(*base.Module,int32,int32,int32,int32))(m,b- -64,l0+304,B,3072)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
aa=3072
aN=Z+aa
aO=B+aa
ab=aK-aa
if 3071<uint32(ab){Z=aN
aK=ab
B=aO
aL=l
goto B
}
C=aN
n=ab
o=aO
ac=l
goto t
u:aP=int32(uint32(n)>>4)
m.T0[e].(func(*base.Module,int32,int32,int32,int32,int32))(m,C,o,aP,Q,b)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
E=ac+aP
aQ=8
*_i32(a,uint32(b)+12)=int32(uint32((E^base.I32_rotr(E,int32(16)))&-16711936)>>(uint(aQ)%32))^base.I32_rotr(E,aQ)
b0= *_i32(a,uint32(b)+356)
m.T0[b0].(func(*base.Module,int32,int32,int32,int32))(m,b- -64,l0+304,o,D)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
ad=D+C
p=n&15
ae=D+o
aR=E
goto v
w:g=aV
C:aW=ae+g
aX=b+g
b4=int32(*_u8(a,uint32(aX+16)))
aY=ad+g
b5=int32(*_u8(a,uint32(aY)))
aZ=b4^b5
*_u8(a,uint32(aW))=uint8(aZ)
a0=g+(b+f)
*_u8(a,uint32(a0+380))=uint8(aZ)
a1=1
b6=int32(*_u8(a,uint32(aX+17)))
b7=int32(*_u8(a,uint32(aY+a1)))
a2=b6^b7
*_u8(a,uint32(aW+a1))=uint8(a2)
*_u8(a,uint32(a0+381))=uint8(a2)
F=g+2
if p&-2!=F{g=F
goto C
}
a3=F+f
if p&1==0{q=a3
goto d
}
G=F
ag=a3
goto x
j:cE= *_i64(a,uint32(b)+56)
bI=cE+base.I64_extend_i32_u(l2)
if uint64(bI)<=68719476704{goto D
}
bF= -1
E:if bF==0{goto b
}
y=0
goto c
D:ah= *_i32(a,uint32(b)+376)
*_i64(a,uint32(b)+56)=bI
cc= *_i32(a,uint32(b)+368)
if cc==0{goto F
}
if l2==0{goto G
}
*_i32(a,uint32(b)+368)=0
cF= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+388)=cF
cG= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+380)=cG
bJ=0
*_i64(a,uint32(b)+64)=bJ
*_i64(a,uint32(b)+72)=bJ
d=16
H:ai= *_i32(a,uint32(b)+12)
a8=d&15
if a8!=0{goto I
}
if uint32(l2)<16{H=l1
s=l2
I=l3
h=d
goto g
}
if d==0{H=l1
s=l2
I=l3
h=d
goto g
}
bd=l1
be=l2
bf=l3
bg=d
J:ci= *_i32(a,uint32(b)+356)
m.T0[ci].(func(*base.Module,int32,int32,int32,int32))(m,b- -64,l0+304,l0+588,bg)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
H=bd
s=be
I=bf
h=0
g:bh=8
bi=int32(uint32((ai^base.I32_rotr(ai,int32(16)))&-16711936)>>(uint(bh)%32))^base.I32_rotr(ai,bh)
if 3072<=uint32(s){goto K
}
u=H
v=s
K=I
at=bi
L:L=v&4080
if L!=0{goto M
}
au=u
w=v
av=K
bq=at
N:if w==0{x=h
goto e
}
br=l0+224
cq= *_i32(a,uint32(b)+372)
m.T0[cq].(func(*base.Module,int32,int32,int32))(m,b,br,ah)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
bs=1
aw=bq+bs
bt=8
*_i32(a,uint32(b)+12)=int32(uint32((aw^base.I32_rotr(aw,int32(16)))&-16711936)>>(uint(bt)%32))^base.I32_rotr(aw,bt)
bu=0
if w!=bs{goto O
}
P=bu
ax=h
P:bD=int32(*_u8(a,uint32(au+P)))
*_u8(a,uint32(l0+588+ax))=uint8(bD)
cw=int32(*_u8(a,uint32(P+br)))
cx=bD^cw
*_u8(a,uint32(av+P))=uint8(cx)
x=ax+1
e: *_i32(a,uint32(b)+364)=x
bE=0
Q:bF=bE
goto E
F:cd= *_i32(a,uint32(b)+364)
d=cd
goto H
G:ce= *_i32(a,uint32(b)+360)
m.T0[ce].(func(*base.Module,int32,int32))(m,b- -64,l0+304)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
a7=0
*_i32(a,uint32(b)+368)=a7
bE=a7
goto Q
I:if l2==0{x=d
goto e
}
aj=l2
ak=l1
al=l3
am=a8
an=d
R:a9=int32(*_u8(a,uint32(ak)))
*_u8(a,uint32(an+(l0+588)))=uint8(a9)
cg=int32(*_u8(a,uint32(am+(l0+224))))
ch=a9^cg
*_u8(a,uint32(al))=uint8(ch)
r=1
ba=aj-r
bb=al+r
ao=an+r
bc=ak+r
ap=(am+r)&15
if ap==0{goto S
}
if aj!=1{aj=ba
ak=bc
al=bb
am=ap
an=ao
goto R
}
S:if ap==0{bd=bc
be=ba
bf=bb
bg=ao
goto J
}
x=ao
goto e
K:J=H
bj=s
aq=I
bk=bi
T:ck= *_i32(a,uint32(b)+356)
m.T0[ck].(func(*base.Module,int32,int32,int32,int32))(m,b- -64,l0+304,J,3072)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
m.T0[e].(func(*base.Module,int32,int32,int32,int32,int32))(m,J,aq,192,ah,b)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
t=bk+192
bl=8
*_i32(a,uint32(b)+12)=int32(uint32((t^base.I32_rotr(t,int32(16)))&-16711936)>>(uint(bl)%32))^base.I32_rotr(t,bl)
ar=3072
bm=J+ar
bn=aq+ar
as=bj-ar
if 3071<uint32(as){J=bm
bj=as
aq=bn
bk=t
goto T
}
u=bm
v=as
K=bn
at=t
goto L
M:cn= *_i32(a,uint32(b)+356)
m.T0[cn].(func(*base.Module,int32,int32,int32,int32))(m,b- -64,l0+304,u,L)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
bo=int32(uint32(v)>>4)
m.T0[e].(func(*base.Module,int32,int32,int32,int32,int32))(m,u,K,bo,ah,b)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
N=at+bo
bp=8
*_i32(a,uint32(b)+12)=int32(uint32((N^base.I32_rotr(N,int32(16)))&-16711936)>>(uint(bp)%32))^base.I32_rotr(N,bp)
au=L+u
w=v&15
av=L+K
bq=N
goto N
O:i=bu
U:bv=i+(b+h)
bw=au+i
bx=int32(*_u8(a,uint32(bw)))
*_u8(a,uint32(bv+380))=uint8(bx)
by=av+i
bz=b+i
cs=int32(*_u8(a,uint32(bz+16)))
ct=bx^cs
*_u8(a,uint32(by))=uint8(ct)
bA=1
bB=int32(*_u8(a,uint32(bw+bA)))
*_u8(a,uint32(bv+381))=uint8(bB)
cu=int32(*_u8(a,uint32(bz+17)))
cv=bB^cu
*_u8(a,uint32(by+bA))=uint8(cv)
O=i+2
if w&-2!=O{i=O
goto U
}
bC=O+h
if w&1==0{x=bC
goto e
}
P=O
ax=bC
goto P
}
func Fn23472(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,o,f,e,b,W,p,q,aU,aV,aW,X,aX,aY,Y,z int32
var aZ,a0,a1,a2,a3,d,a4,Z,aa,A,ab,ac,a5,g,ad,a6 int32
var ae,a7,a8,B,a9,ba,bb,bc,bd,be,bf,bg,c,h,bh,bi int32
var bj,bk,af,C,bl,bm,bn,ag,bo,i,D,bp,E,bq,br,bs int32
var r,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH int32
var bI,bJ,bK,bL,bM,bN,bO,bP,j,bQ,s,bR,ah,bS,bT,bU int32
var t,ai,F,bV,bW,bX,bY,aj,bZ,G,b0,b1,b2,b3,k,ak int32
var b4,H,al,am,I,an,ao,ap,J,K,aq,ar,b5,b6,as,at int32
var au,av,aw,ax,ay,u,b7,b8,L,N,O,az,b9,ca,aA,aB int32
var P,Q,R,cb,cc,cd,v,aC,S,l,ce,cf,T,U,w,V int32
var aD,aE,aF,cg,aG,x,aH,ch,ci,aI,aJ,aK,aL,aM,cj,ck int32
var cl,cm,cn,co,aN,cp,cq,cr,cs,ct,cu,aO,cv,aP,cw,aQ int32
var aR,n,cx,aS int32
var aT int64
_,_,_,_,_=bm,bq,bJ,bL,b1
y=0
o=m.G0
f=o+ -64
m.G0=f
e= *_i32(a,uint32(l0)+248)
if e==y{goto b
}
b= *_i32(a,uint32(l0))
W= *_i32(a,uint32(l0)+264)
if W!=0{goto k
}
l:X=0
*_i32(a,uint32(l0)+264)=X
aX= *_i32(a,uint32(e)+44)
if aX<=X{goto b
}
aY=int32(*_u8(a,uint32(b)+181))
if aY==0{goto m
}
b4= *_i32(a,uint32(e)+48)
H= *_i32(a,uint32(b4))
al=int32(*_u8(a,uint32(H)))
if al==0{goto n
}
am=al
I=H+1
an=y
o:ao=(an+am&223)* -1640531535
ap=int32(*_u8(a,uint32(I)))
if ap!=0{am=ap
I=I+1
an=ao
goto o
}
J=ao
p:K= *_i32(a,uint32(e))
aq= *_i32(a,uint32(e)+60)
ar= *_i32(a,uint32(b)+400)
if ar!=0{goto q
}
at=b+392
au=b+396
r:av=28167332
aw= *_i32(a,uint32(at))
if aw==0{P=av
goto f
}
ax=au
ay=aw
s:u= *_i32(a,uint32(ax))
b7= *_i32(a,uint32(u)+16)
if J!=b7{goto g
}
b8= *_i32(a,uint32(u)+12)
L=b8
N=H
t:O=int32(*_u8(a,uint32(L)))
az=int32(*_u8(a,uint32(N)))
if O==az{goto u
}
b9=int32(*_u8(a,uint32(O)+uint32(_consts[137])))
ca=int32(*_u8(a,uint32(az)+uint32(_consts[137])))
if b9!=ca{goto g
}
v:aA=1
L=L+aA
N=N+aA
goto t
b:m.G0=f- -64
return
k:p= *_i32(a,uint32(l0)+268)
q=Fn22872(m,b,base.I64_extend_i32_s(p)+1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if q!=0{goto w
}
x:Fn23051(m,l0,e,q)
a=m.M
aW=m.ExcPending
if aW==0{goto l
}
a:return
w:if p!=0{goto y
}
z:aV=0
*_u8(a,uint32(p+q))=uint8(aV)
goto x
y:base.MemoryCopy(m,q,W,p)
goto z
m:Y= *_i32(a,uint32(l0)+120)
if Y!=0{goto A
}
z=l0
B:aZ=int32(*_u16(a,uint32(z)+27))
a0=aZ|2
*_u16(a,uint32(z)+27)=uint16(a0)
if l1!=0{goto C
}
D: *_i32(a,uint32(f)+48)=l0+172
d=Fn23042(m,b,9198303,o+-16)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Z= *_i32(a,uint32(b)+16)
aa= *_i32(a,uint32(e)+60)
if aa==0{goto E
}
A=Z+12
ab= -1
F:ac=ab+1
a5= *_i32(a,uint32(A))
if a5!=aa{A=A+16
ab=ac
goto F
}
g=ac
G:ad=g<<4
a6= *_i32(a,uint32(Z+ad))
ae= *_i32(a,uint32(e))
a7= *_i32(a,uint32(l0)+192)
*_i32(a,uint32(o+-32))=a7
*_i32(a,uint32(f)+28)=d
*_i32(a,uint32(f)+24)=ae
*_i32(a,uint32(f)+20)=ae
*_i32(a,uint32(f)+16)=a6
Fn23496(m,l0,9095741,o+-48)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
B= *_i32(a,uint32(l0)+8)
if B==0{goto H
}
c=B
h=B
I:bh= *_i32(a,uint32(l0))
bi= *_i32(a,uint32(bh)+16)
bj= *_i32(a,uint32(bi+ad)+12)
bk= *_i32(a,uint32(bj))
af=bk+1
C= *_i32(a,uint32(h)+108)
bl= *_i32(a,uint32(h)+112)
if bl<=C{goto J
}
ag=1
*_i32(a,uint32(h)+108)=C+ag
bo= *_i32(a,uint32(h)+104)
i=bo+C*20
*_i32(a,uint32(i)+16)=0
*_i32(a,uint32(i)+12)=af
*_i32(a,uint32(i)+8)=ag
*_i32(a,uint32(i)+4)=g
*_i32(a,uint32(i))=102
K:D= *_i32(a,uint32(c)+108)
bp= *_i32(a,uint32(c)+112)
if bp<=D{goto L
}
*_i32(a,uint32(c)+108)=D+1
bs= *_i32(a,uint32(c)+104)
r=bs+D*20
aT=0
*_i64(a,uint32(r)+1)=aT
bt=168
*_u8(a,uint32(r))=uint8(bt)
*_i64(a,uint32(r)+9)=aT
*_i32(a,uint32(r)+16)=0
M:bu= *_i32(a,uint32(e))
*_i32(a,uint32(f)+4)=d
*_i32(a,uint32(f))=bu
bv=Fn23042(m,b,9236137,f)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Fn23498(m,c,g,bv,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if d==0{goto e
}
by= *_i32(a,uint32(b)+356)
if uint32(by)<=uint32(d){goto h
}
bz= *_i32(a,uint32(b)+348)
if uint32(bz)<=uint32(d){goto N
}
bB= *_i32(a,uint32(b)+352)
if uint32(d)<uint32(bB){goto h
}
bC= *_i32(a,uint32(b)+336)
*_i32(a,uint32(d))=bC
*_i32(a,uint32(b)+336)=d
e:bP= *_i32(a,uint32(l0)+48)
j=bP+1
*_i32(a,uint32(l0)+48)=j
bQ= *_i32(a,uint32(e))
s= *_i32(a,uint32(c)+108)
bR= *_i32(a,uint32(c)+112)
if bR<=s{goto O
}
*_i32(a,uint32(c)+108)=s+1
bU= *_i32(a,uint32(c)+104)
t=bU+s*20
ai=0
*_i32(a,uint32(t)+16)=ai
*_i32(a,uint32(t)+12)=ai
*_i32(a,uint32(t)+8)=j
*_i64(a,uint32(t))=118
F=s
P:bV= *_i32(a,uint32(c))
bW=int32(*_u8(a,uint32(bV)+87))
if bW==0{goto Q
}
R:G= *_i32(a,uint32(c)+108)
b0= *_i32(a,uint32(c)+112)
if b0<=G{goto S
}
*_i32(a,uint32(c)+108)=G+1
b3= *_i32(a,uint32(c)+104)
k=b3+G*20
ak=0
*_i32(a,uint32(k)+16)=ak
*_i32(a,uint32(k)+12)=ak
*_i32(a,uint32(k)+8)=j
*_i32(a,uint32(k)+4)=g
*_i32(a,uint32(k))=173
goto b
A:z=Y
goto B
C:a1= *_i32(a,uint32(l1)+4)
a2= *_i32(a,uint32(l1))
a3= *_i32(a,uint32(l0)+172)
*_i32(a,uint32(l0)+176)=a1+(a2-a3)
goto D
E:g= -32768
goto G
H:a9= *_i32(a,uint32(l0)+120)
if a9!=0{goto i
}
ba= *_i32(a,uint32(l0))
bb=int32(*_u8(a,uint32(ba)+80))
if bb&8!=0{goto i
}
bc=int32(*_u16(a,uint32(l0)+27))
bd=bc|128
*_u16(a,uint32(l0)+27)=uint16(bd)
i:be=Fn23043(m,l0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(l0)+8)
c=be
h=bg
goto I
J:bm=Fn23055(m,h,102,g,1,af)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto K
L:E=0
bq=Fn23055(m,c,168,E,E,E)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto M
h:bD= *_i32(a,uint32(b)+528)
if bD!=0{goto T
}
bF= *(*int32)(unsafe.Add(a,_consts[138]))
if bF!=0{goto U
}
V:bN= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[bN].(func(*base.Module,int32))(m,d)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto e
N:bA= *_i32(a,uint32(b)+344)
*_i32(a,uint32(d))=bA
*_i32(a,uint32(b)+344)=d
goto e
T:Fn22852(m,b,d)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto e
U:bG= *(*int32)(unsafe.Add(a,_consts[140]))
bH=m.T0[bG].(func(*base.Module,int32)int32)(m,d)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=28166848
bK= *(*int32)(unsafe.Add(a,_consts[141]))
*(*int32)(unsafe.Add(a,_consts[141]))=bK-bH
bL=28166884
bM= *(*int32)(unsafe.Add(a,_consts[142]))
*(*int32)(unsafe.Add(a,_consts[142]))=bM-1
goto V
O:ah=0
bS=Fn23055(m,c,118,ah,j,ah)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
F=bS
goto P
Q:bX= *_i32(a,uint32(c)+104)
if F<0{goto W
}
aj=F
X:Fn23046(m,c,bX+aj*20,bQ,0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto R
W:bY= *_i32(a,uint32(c)+108)
aj=bY-1
goto X
S:b1=Fn23055(m,c,173,g,j,0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
goto b
n:J=y
goto p
q:b5= *_i32(a,uint32(b)+388)
b6=base.I32_rem_u_s(J,b5)
as=ar+b6<<3
at=as
au=as+4
goto r
f:Q= *_i32(a,uint32(P)+8)
if Q==0{goto d
}
R= *_i32(a,uint32(Q))
if R==0{goto d
}
cb= *_i32(a,uint32(R))
if cb<3{goto d
}
cc= *_i32(a,uint32(R)+92)
if cc==0{goto d
}
if K!=0{goto Y
}
v=0
Z:aC= *_i32(a,uint32(aq)+16)
if aC==0{goto d
}
S=aC
aa:l= *_i32(a,uint32(S)+8)
ce=int32(*_u8(a,uint32(l)+43))
if ce!=0{goto c
}
cf=int32(*_u8(a,uint32(l)+29))
if cf&16!=0{goto c
}
T= *_i32(a,uint32(e))
U= *_i32(a,uint32(l))
if U!=0{goto ab
}
if T!=0{goto ac
}
aK=0
ad:aL=aK
ae:if aL!=0{goto c
}
j:aM=U+v
cj=int32(*_u8(a,uint32(aM)))
if cj!=95{goto c
}
ck= *_i32(a,uint32(Q))
cl= *_i32(a,uint32(ck)+92)
cm=m.T0[cl].(func(*base.Module,int32)int32)(m,aM+1)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if cm==0{goto c
}
co= *_i32(a,uint32(l)+28)
*_i32(a,uint32(l)+28)=co|4096
c:aN= *_i32(a,uint32(S))
if aN!=0{S=aN
goto aa
}
d:cp=Fn23095(m,aq+8,K,e)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if cp!=0{goto af
}
*_i32(a,uint32(l0)+248)=0
goto b
ag:P=av
goto f
g:aB=ay-1
if aB!=0{ax=u
ay=aB
goto s
}
goto ag
u:if O!=0{goto v
}
P=u
goto f
Y:cd=Fn37997(m,K)
a=m.M
v=cd&1073741823
goto Z
ab:if T==0{goto c
}
if v==0{goto j
}
w=T
V=U
aD=v+1
ah:aE=int32(*_u8(a,uint32(V)))
if aE!=0{goto ai
}
ch=int32(*_u8(a,uint32(w)))
ci=int32(*_u8(a,uint32(ch)+uint32(_consts[137])))
aI=0
aJ=ci
aj:aL=aI-aJ&255
goto ae
ai:aF=int32(*_u8(a,uint32(aE)+uint32(_consts[137])))
cg=int32(*_u8(a,uint32(w)))
aG=int32(*_u8(a,uint32(cg)+uint32(_consts[137])))
if aF!=aG{aI=aF
aJ=aG
goto aj
}
x=1
aH=aD-x
if uint32(x)<uint32(aH){w=w+x
V=V+x
aD=aH
goto ah
}
goto j
ac:aK= -1
goto ad
af:cr=int32(*_u8(a,uint32(b)+87))
if cr!=0{goto b
}
cs=int32(*_u8(a,uint32(b)+88))
if cs!=0{goto b
}
ct=1
*_u8(a,uint32(b)+87)=uint8(ct)
cu= *_i32(a,uint32(b)+200)
if 0<cu{goto ak
}
al:aO=0
*_u16(a,uint32(b)+308)=uint16(aO)
cv= *_i32(a,uint32(b)+304)
*_i32(a,uint32(b)+304)=cv+1
aP= *_i32(a,uint32(b)+268)
if aP==aO{goto b
}
Fn22913(m,aP,8402340,0)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
aQ= *_i32(a,uint32(b)+268)
*_i32(a,uint32(aQ)+12)=7
aR= *_i32(a,uint32(aQ)+168)
if aR==0{goto b
}
n=aR
am: *_i32(a,uint32(n)+12)=7
cx= *_i32(a,uint32(n)+40)
*_i32(a,uint32(n)+40)=cx+1
aS= *_i32(a,uint32(n)+168)
if aS!=0{n=aS
goto am
}
goto b
ak: *_i32(a,uint32(b)+296)=1
goto al
}
func Fn23920(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var G,e,b,ah,d,ai,H,x,I,B,y,C,J,aj,ak,al int32
var am,n,an,ao,ap,c,aq,ar,as,at,au,av,K,aw,ax,ay int32
var z,L,az,aA,aB,aC,aD,r,s,aE,aF,N,O,aG,aH,aI int32
var o,aJ,aK,aL,aM,P,aN,aO,aP,f,g,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,t,a8,a9 int32
var h,ba,bb,Q,R,bc,bd,be,bf,S,T,bg,bh,bi,bj,p int32
var u,U,bk,bl,bm,bn,v,V,W,bo,bp,bq,X,br,Y,bs int32
var bt,bu,Z,bv,bw,bx,aa,by,ab,bz,bA,bB,i,bC,bD,ac int32
var bE,bF,bG,bH,q,w,ad,bI,bJ,bK,bL,D,bM,bN,bO,bP int32
var bQ,bR,ae,bS,bT,bU,bV,bW,bX,A,bY,bZ,j,b0,E,af int32
var b1,b2,ag,b3,b4 int32
var k,l,b5,b6,b7 int64
var b8,b9,F float64
_,_,_,_=ax,aO,a1,a3
G=l3
e=m.G0
b=e+ -64
m.G0=b
ah= *_i32(a,uint32(l2))
d=Fn23915(m,l0,ah,base.B2i32(l1!=1))
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if d==0{goto d
}
if 3<=uint32(l1){goto y
}
z:Fn23916(m,l0,d)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
Fn23411(m,d)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
d:m.G0=b- -64
return
a:return
j:Fn23411(m,d)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn23388(m,l0,n,ag)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto d
y:H=1
x=l2+8
I=H
B=0
A:y= *_i32(a,uint32(x-4))
C=int32(*_u16(a,uint32(y)+16))
if int64(1)<<(uint(base.I64_extend_i32_u(C))%64)&-6148914691236517206!=0{E=B
goto i
}
J=514
if C&J!=J{goto k
}
aj=int32(*_u8(a,uint32(y)+18))
if aj!=1{goto k
}
ak= *_i32(a,uint32(y)+8)
n=ak
B:if n!=0{goto C
}
D:Fn22993(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn23411(m,d)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto d
i:af=I+2
if uint32(af)<uint32(l1-H){x=x+8
I=af
B=E
goto A
}
goto z
C:ap=int32(*_u8(a,uint32(n)))
if ap!=36{ag=B
goto j
}
c= *_i32(a,uint32(x))
aq=int32(*_u16(a,uint32(c)+16))
k=0
*_i64(a,uint32(b)+32)=k
*_i64(a,uint32(b)+40)=k
*_i64(a,uint32(b)+48)=k
*_i64(a,uint32(b)+56)=k
*_i64(a,uint32(b)+24)=k
*_i64(a,uint32(b)+8)=k
*_i64(a,uint32(b)+16)=k
ar= *_i32(a,uint32(l0))
as= *_i32(a,uint32(ar)+20)
*_i32(a,uint32(b)+24)=as
at=int32(*_u8(a,uint32(aq&63)+uint32(_consts[143])))
switch at-1{case 0:goto E
case 1:goto F
case 2:goto G
case 3:goto H
default:}
*_i32(a,uint32(b)+12)=1
*_i32(a,uint32(b)+8)=28167372
I:bR=int32(*_u8(a,uint32(n)+1))
if bR==0{goto J
}
*_u8(a,uint32(d)+39)=uint8(G)
bW= *_i32(a,uint32(b)+12)
*_i32(a,uint32(d)+44)=bW
bX= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+52)=bX
A=0
*_i32(a,uint32(d)+40)=A
*_u16(a,uint32(d)+32)=uint16(A)
bY=Fn23378(m,d,A,n+1,A)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
j=bY
l:Fn23377(m,e+-56)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if j== -2{E=j
goto i
}
if 4294967290<uint32(j){ag=j
goto j
}
E=j
goto i
k:if C&1!=0{goto D
}
al=Fn22866(m,y,1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
n=al
goto B
c:Fn23377(m,e+-56)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn23411(m,d)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto d
b:bN=int32(*_u8(a,uint32(b)+43))
if bN==0{goto I
}
Fn22993(m,l0)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto c
E:i=int32(*_u16(a,uint32(c)+16))
if i&2==0{goto m
}
bC=int32(*_u8(a,uint32(c)+18))
if bC!=1{goto m
}
bD= *_i32(a,uint32(c)+12)
q=i
w=bD
e:ad=514
if q&ad!=ad{goto n
}
bI=int32(*_u8(a,uint32(c)+18))
if bI!=1{goto n
}
bJ= *_i32(a,uint32(c)+8)
D=bJ
K:if D==0{goto c
}
Fn23391(m,e+-56,3,base.I64_extend_i32_s(w),D)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto b
F:t=int32(*_u16(a,uint32(c)+16))
if t&8!=0{goto L
}
if t&36!=0{h=t
goto o
}
if t&18==0{h=t
goto o
}
b9=Fn22865(m,c)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
F=b9
M:if base.F64_ne(F,F)!=0{goto N
}
a9=int32(*_u16(a,uint32(c)+16))
h=a9
o:if h&2==0{goto p
}
ba=int32(*_u8(a,uint32(c)+18))
if ba!=1{goto p
}
bb= *_i32(a,uint32(c)+12)
p=h
u=bb
f:U=514
if p&U!=U{goto q
}
bk=int32(*_u8(a,uint32(c)+18))
if bk!=1{goto q
}
bl= *_i32(a,uint32(c)+8)
v=bl
O:if v==0{goto c
}
V=int32(*_u8(a,uint32(v)))
if V!=45{goto P
}
bu=int32(*_u8(a,uint32(v)+1))
if bu!=73{goto r
}
b7=int64(*_u32(a,uint32(b)+16))
Z= *_i32(a,uint32(b)+12)
if uint64(b7)<uint64(base.I64_extend_i32_u(Z)+15){goto Q
}
bw= *_i32(a,uint32(b)+8)
bx=101
*_u8(a,uint32(bw+Z))=uint8(bx)
aa= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=aa+7
by= *_i32(a,uint32(b)+8)
ab=aa+by
bz=int32(*(*uint16)(unsafe.Add(a,_consts[144])))
*_u16(a,uint32(ab+5))=uint16(bz)
bA= *(*int32)(unsafe.Add(a,_consts[145]))
*_i32(a,uint32(ab+1))=bA
goto b
G:z=int32(*_u16(a,uint32(c)+16))
L=514
if z&L!=L{goto s
}
az=int32(*_u8(a,uint32(c)+18))
if az!=1{goto s
}
aA= *_i32(a,uint32(c)+8)
r=z
s=aA
t:if r&2==0{goto u
}
aE=int32(*_u8(a,uint32(c)+18))
if aE!=1{goto u
}
aF= *_i32(a,uint32(c)+12)
o=aF
g:if s==0{goto c
}
aJ=int32(*_u8(a,uint32(c)+17))
if aJ&8==0{goto v
}
aK=int32(*_u8(a,uint32(c)+19))
if aK!=74{goto v
}
*_i32(a,uint32(b)+28)=o
*_i32(a,uint32(b)+20)=s
aL=Fn23387(m,e+-56,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{goto b
}
P=1
*_i32(a,uint32(l0)+20)=P
aN= *_i32(a,uint32(l0))
aO=Fn22917(m,aN,9243949,-1,P,-1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
f= *_i32(a,uint32(b)+8)
if f==0{goto h
}
g= *_i32(a,uint32(b)+24)
if g==0{goto w
}
aQ= *_i32(a,uint32(g)+356)
if uint32(aQ)<=uint32(f){goto x
}
aR= *_i32(a,uint32(g)+348)
if uint32(aR)<=uint32(f){goto R
}
aT= *_i32(a,uint32(g)+352)
if uint32(f)<uint32(aT){goto x
}
aU= *_i32(a,uint32(g)+336)
*_i32(a,uint32(f))=aU
*_i32(a,uint32(g)+336)=f
h:l=0
*_i64(a,uint32(b)+56)=l
*_i64(a,uint32(b)+48)=l
*_i64(a,uint32(b)+40)=l
*_i64(a,uint32(b)+32)=l
*_i64(a,uint32(b)+24)=l
*_i64(a,uint32(b)+16)=l
*_i64(a,uint32(b)+8)=l
goto c
H:au=Fn23374(m,c,e+-56)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{goto b
}
K=1
*_i32(a,uint32(l0)+20)=K
aw= *_i32(a,uint32(l0))
ax=Fn22917(m,aw,8580672,-1,K,-1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto c
s:if z&1!=0{r=z
s=0
goto t
}
aB=Fn22866(m,c,1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=int32(*_u16(a,uint32(c)+16))
r=aD
s=aB
goto t
u:N=r&65535
if r&16!=0{goto S
}
if N&1!=0{o=0
goto g
}
aH=Fn22983(m,c,1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
o=aH
goto g
S:O= *_i32(a,uint32(c)+12)
if N&1024==0{o=O
goto g
}
aG= *_i32(a,uint32(c))
o=aG+O
goto g
v:Fn23391(m,e+-56,10,base.I64_extend_i32_s(o),s)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto b
w:aX= *(*int32)(unsafe.Add(a,_consts[138]))
if aX!=0{goto T
}
U:a5= *(*int32)(unsafe.Add(a,_consts[139]))
m.T0[a5].(func(*base.Module,int32))(m,f)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto h
x:aV= *_i32(a,uint32(g)+528)
if aV==0{goto w
}
Fn22852(m,g,f)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto h
R:aS= *_i32(a,uint32(g)+344)
*_i32(a,uint32(f))=aS
*_i32(a,uint32(g)+344)=f
goto h
T:aY= *(*int32)(unsafe.Add(a,_consts[140]))
aZ=m.T0[aY].(func(*base.Module,int32)int32)(m,f)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=28166848
a2= *(*int32)(unsafe.Add(a,_consts[141]))
*(*int32)(unsafe.Add(a,_consts[141]))=a2-aZ
a3=28166884
a4= *(*int32)(unsafe.Add(a,_consts[142]))
*(*int32)(unsafe.Add(a,_consts[142]))=a4-1
goto U
p:S=h&65535
if h&16!=0{goto V
}
if S&1!=0{p=h
u=0
goto f
}
bh=Fn22983(m,c,1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj=int32(*_u16(a,uint32(c)+16))
p=bj
u=bh
goto f
N:b5=int64(*_u32(a,uint32(b)+16))
Q= *_i32(a,uint32(b)+12)
if uint64(b5)<uint64(base.I64_extend_i32_u(Q)+9){goto W
}
bd= *_i32(a,uint32(b)+8)
be=0
*_u8(a,uint32(bd+Q))=uint8(be)
bf= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=bf+1
goto b
L:b8= *_f64(a,uint32(c))
F=b8
goto M
W:R=0
Fn23397(m,e+-56,R,0,R)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
V:T= *_i32(a,uint32(c)+12)
if S&1024==0{p=h
u=T
goto f
}
bg= *_i32(a,uint32(c))
p=h
u=bg+T
goto f
q:if p&1!=0{goto c
}
bm=Fn22866(m,c,1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
v=bm
goto O
r:Fn23391(m,e+-56,5,base.I64_extend_i32_s(u),v)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto b
P:if V!=73{goto r
}
b6=int64(*_u32(a,uint32(b)+16))
W= *_i32(a,uint32(b)+12)
if!(uint64(b6)<uint64(base.I64_extend_i32_u(W)+14)){bp= *_i32(a,uint32(b)+8)
bq=85
*_u8(a,uint32(bp+W))=uint8(bq)
X= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=X+6
br= *_i32(a,uint32(b)+8)
Y=X+br
bs=int32(*(*uint8)(unsafe.Add(a,_consts[146])))
*_u8(a,uint32(Y+5))=uint8(bs)
bt= *(*int32)(unsafe.Add(a,_consts[147]))
*_i32(a,uint32(Y+1))=bt
goto b
}
Fn23397(m,e+-56,5,5,9362842)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto b
Q:Fn23397(m,e+-56,5,6,9362841)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto b
m:if i&16!=0{goto X
}
if i&1!=0{q=i
w=0
goto e
}
bF=Fn22983(m,c,1)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=int32(*_u16(a,uint32(c)+16))
q=bH
w=bF
goto e
X:ac= *_i32(a,uint32(c)+12)
if i&1024==0{q=i
w=ac
goto e
}
bE= *_i32(a,uint32(c))
q=i
w=bE+ac
goto e
n:if q&1!=0{goto c
}
bK=Fn22866(m,c,1)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
D=bK
goto K
J:ae=0
switch G-2{case 0,2:default:j=ae
goto l
}
bS= *_i32(a,uint32(d)+4)
bT= *_i32(a,uint32(b)+8)
bU= *_i32(a,uint32(b)+12)
Fn23389(m,d,0,bS,bT,bU)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
j=ae
goto l
}
func Fn24848(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,an,ao,ap,c,r,aq,ar,b,as,K,at,au,av,L,aw int32
var ax,ay,az,h,aA,aB,aC,aD,s,aE,aF,aG,A,N,O,l int32
var o,B,aH,P,Q,R,S,aI,aJ,aK,aL,T,C,t,aM,aN int32
var aO,aP,aQ,aR,U,aS,aT,aU,u,aV,aW,aX,aY,aZ,a0,a1 int32
var a2,V,a3,W,X,a4,a5,Y,Z,a6,aa,a7,a8,g,a9,v int32
var ba,w,bb,bc,ab,bd,be,bf,bg,bh,bi,bj,i,bk,bl,bm int32
var bn,bo,bp,bq,br,bs,ac,bt,bu,n,bv,ad,bw,bx,by,bz int32
var bA,bB,bC,bD,e,bE,bF,bG,D,E,bH,bI,bJ,bK,bL,bM int32
var bN,bO,bP,bQ,bR,ae,bS,bT,bU,bV,bW,bX,x,bY,bZ,j int32
var af,b0,b1,b2,b3,b4,b5,d,b6,b7,ag,ah,F,y,ai,b8 int32
var aj,b9,G,ak,ca,cb,cc,al,p,f,cd,am,ce,cf,cg,ch int32
var ci,cj,k int32
var ck,cl,cm,cn,z,H,I,J,co,cp,cq,cr int64
_=aK
q=0
an=m.G0
ao=m.G4
if an-ao<65536{goto x
}
ap=m.G0
c=ap-160
m.G0=c
r=Fn24524(m,l0,8398581)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l0)+16)
b=Fn25192(m,ar,8746198)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if r==0{k=q
goto d
}
if b==0{k=q
goto d
}
switch l1{case 0,9,10,12,13,17,18,19,23,25,30,36,63,78:goto y
default:}
z:at=int32(*_u8(a,uint32(b)+155))
au=at&235|16
*_u8(a,uint32(b)+155)=uint8(au)
av=int32(*_u8(a,uint32(l0)+1075))
if av&64==0{goto j
}
L= *_i32(a,uint32(l0)+2064)
if L!=0{goto A
}
ay= *(*int32)(unsafe.Add(a,_consts[148]))
if ay<=0{goto j
}
B:Fn24498(m,l0,8984332,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
j:h= *_i32(a,uint32(l0)+16)
if h==0{goto e
}
switch int32(1){case 0:goto C
case 1:goto D
case 2:goto E
default:}
e:s=l1
F:aE=int32(*_u8(a,uint32(l0)+2164))
if aE&128!=0{goto G
}
H:if s==0{goto I
}
i= *_i32(a,uint32(l0)+16)
bk=int32(*_u8(a,uint32(b)+155))
bl=bk&251
*_u8(a,uint32(b)+155)=uint8(bl)
if i==0{goto f
}
switch int32(1){case 0:goto J
case 1:goto K
case 2:goto L
default:}
f:bq= *_i32(a,uint32(b)+112)
br= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[br].(func(*base.Module,int32))(m,bq)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
ac=0
*_i32(a,uint32(b)+112)=ac
bt= *_i32(a,uint32(l0)+16)
bu= *_i32(a,uint32(bt+4)+192)
if base.B2i32(bu!=ac)==0{d=s
goto b
}
n=s
k:bv=int32(*_u8(a,uint32(l0)+1075))
if bv&64==0{goto l
}
ad= *_i32(a,uint32(l0)+2064)
if ad!=0{goto M
}
by= *(*int32)(unsafe.Add(a,_consts[148]))
if by<=0{goto l
}
N:bz=int32(*_u8(a,uint32(b)+152))
bA= *_i32(a,uint32(bz<<2)+uint32(_consts[150]))
*_i32(a,uint32(c)+96)=bA
Fn24498(m,l0,8724179,c+96)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
l:bC= *_i32(a,uint32(l0)+16)
Fn24300(m,l0,bC,1)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if n!=0{d=n
goto b
}
O:e= *_i32(a,uint32(l0)+16)
bE= *_i32(a,uint32(r)+8)
if bE!=0{goto c
}
bF=int32(*_u8(a,uint32(b)+155))
if bF&4==0{goto c
}
if l2!=0{goto c
}
bG=int32(*_u8(a,uint32(b)+80))
if bG&2==0{goto c
}
D=l0+1096
Fn25425(m,D)
a=m.M
cl= *_i64(a,uint32(D)+8)
*_i64(a,uint32(b)+24)=cl
cm= *_i64(a,uint32(D))
*_i64(a,uint32(b)+16)=cm
E=Fn24849(m,l0,c+148,c+156)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(c)+148)
if bI!=0{goto t
}
if E!=28{goto t
}
Fn24486(m,l0,9090345,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK=int32(*_u8(a,uint32(b)+155))
bL=bK&251
*_u8(a,uint32(b)+155)=uint8(bL)
if e==0{goto g
}
switch int32(1){case 0:goto P
case 1:goto Q
case 2:goto R
default:}
g:d=28
b: *_i32(a,uint32(r)+8)=0
b6=int32(*_u8(a,uint32(b)+155))
b7=b6&253
*_u8(a,uint32(b)+155)=uint8(b7)
if l2!=0{f=d
goto m
}
if l1!=0{f=d
goto m
}
if d!=0{f=d
goto m
}
ag= *_i32(a,uint32(l0)+772)
if ag==0{goto S
}
ah=b+16
F=ag
T:y= *_i32(a,uint32(F))
if y==0{goto p
}
ai=int32(*_u8(a,uint32(y)))
b8=base.B2i32(ai==42)
*_i32(a,uint32(c)+32)=y+b8
aj=Fn24833(m,l0,b,8635152,c+32)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if aj!=0{p=aj
goto q
}
G=l0+1096
Fn25425(m,G)
a=m.M
cq= *_i64(a,uint32(G)+8)
*_i64(a,uint32(ah)+8)=cq
cr= *_i64(a,uint32(G))
*_i64(a,uint32(ah))=cr
ak=Fn24849(m,l0,c+148,c+156)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if ak!=0{p=ak
goto q
}
if ai==42{goto p
}
cb= *_i32(a,uint32(c)+156)
if cb<400{goto p
}
*_i32(a,uint32(c)+16)=y
Fn24486(m,l0,8628605,c+16)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
p=21
q:if l0==0{k=p
goto d
}
f=p
m:cd=int32(*_u8(a,uint32(l0)+1075))
if cd&64==0{k=f
goto d
}
am= *_i32(a,uint32(l0)+2064)
if am!=0{goto U
}
cg= *(*int32)(unsafe.Add(a,_consts[148]))
if cg<=0{k=f
goto d
}
V:ch=int32(*_u8(a,uint32(b)+152))
*_i32(a,uint32(c)+4)=f
ci= *_i32(a,uint32(ch<<2)+uint32(_consts[150]))
*_i32(a,uint32(c))=ci
Fn24498(m,l0,9092234,c)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
k=f
d:m.G0=c+160
return k
x:base.Wasm_trap_unreachable()
for{}
a:return 0
y:K=0
if l2==K{s=K
goto F
}
goto z
A:aw= *_i32(a,uint32(L)+4)
if aw<=0{goto j
}
ax= *(*int32)(unsafe.Add(a,_consts[148]))
if 0<ax{goto B
}
goto j
E:aC=Fn24323(m,h)
a=m.M
if aC!=0{goto e
}
aD= *_i32(a,uint32(h)+440)
*_i32(a,uint32(h)+440)=aD|4
goto e
D:aB= *_i32(a,uint32(h)+440)
*_i32(a,uint32(h)+440)=aB|4
goto e
C:aA= *_i32(a,uint32(h)+440)
*_i32(a,uint32(h)+440)=aA& -5
goto e
G:aF= *_i32(a,uint32(l0)+936)
if aF==0{goto u
}
aG= *_i32(a,uint32(b)+100)
if aG==0{goto u
}
A=c+148
N=0
O=16385
*_u16(a,uint32(A)+4)=uint16(N)
if l0==0{goto n
}
l= *_i32(a,uint32(l0)+20)
if l==0{goto n
}
o=int32(*_u16(a,uint32(l)+84))
if o==0{goto W
}
B=o<<1
X:aH=int32(*_u16(a,uint32(B+(l+84))))
if O==aH{goto n
}
P=B-2
if P!=0{B=P
goto X
}
if 14<uint32(o){goto n
}
Q=o
Y:R=1
*_u16(a,uint32(l+Q<<(uint(R)%32))+86)=uint16(O)
*_i32(a,uint32(A))=l
S=o+R
*_u16(a,uint32(l)+84)=uint16(S)
*_u16(a,uint32(A)+4)=uint16(S)
n:aI= *_i32(a,uint32(l0)+948)
aJ= *_i32(a,uint32(l0)+936)
aK=m.T0[aJ].(func(*base.Module,int32)int32)(m,aI)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
T=c+148
C=int32(*_u16(a,uint32(T)+4))
if C==0{goto o
}
t= *_i32(a,uint32(T))
if t==0{goto o
}
aM= *_i32(a,uint32(t))
if aM!=764702{goto o
}
aN=int32(*_u16(a,uint32(t)+84))
if uint32(aN)<uint32(C){goto o
}
aO=C-1
*_u16(a,uint32(t)+84)=uint16(aO)
o:aP= *_i32(a,uint32(b)+108)
aQ= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[aQ].(func(*base.Module,int32))(m,aP)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
U=0
*_u16(a,uint32(b)+148)=uint16(U)
*_i32(a,uint32(b)+108)=U
aS= *_i32(a,uint32(b)+104)
aT= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[aT].(func(*base.Module,int32))(m,aS)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i64(a,uint32(b)+100)=0
u: *_i64(a,uint32(b)+128)= -1
goto H
W:Q=N
goto Y
I:u= *_i32(a,uint32(b)+104)
if u==0{goto v
}
aV=int32(*_u8(a,uint32(l0)+1061))
if aV==2{goto Z
}
aa:aX=Fn37997(m,u)
a=m.M
aY= *_i32(a,uint32(b)+112)
aZ= *(*int32)(unsafe.Add(a,_consts[149]))
m.T0[aZ].(func(*base.Module,int32))(m,aY)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=int32(*_u8(a,uint32(b)+155))
if a1&16!=0{goto ab
}
a2=int32(*_u8(a,uint32(l0)+1061))
if a2!=2{goto ac
}
X=q
ad:a4=Fn25405(m,u,X)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Y=a4
ae: *_i32(a,uint32(b)+112)=Y
v:Z= *_i32(a,uint32(b)+112)
if Z==0{goto r
}
a6=int32(*_u8(a,uint32(l0)+1075))
if a6&64==0{goto r
}
aa= *_i32(a,uint32(l0)+2064)
if aa!=0{goto af
}
ag: *_i32(a,uint32(c)+144)=Z
Fn24489(m,l0,9584743,c+144)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
r:g= *_i32(a,uint32(l0)+16)
a9= *_i32(a,uint32(g+4)+192)
if base.B2i32(a9!=0)==0{goto O
}
v=0
ba=int32(*_u8(a,uint32(b)+155))
if ba&2==v{n=v
goto k
}
ck= *_i64(a,uint32(l0)+128)
if ck<=0{n=v
goto k
}
*_i32(a,uint32(c)+128)=9228854
w=Fn24833(m,l0,b,8635152,c+128)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if w==0{n=v
goto k
}
if uint32(w)<=101{goto ah
}
ab=8646096
ai: *_i32(a,uint32(c)+112)=ab
Fn24486(m,l0,8628372,c+112)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=int32(*_u8(a,uint32(b)+155))
bf=be&251
*_u8(a,uint32(b)+155)=uint8(bf)
if g==0{goto h
}
switch int32(1){case 0:goto aj
case 1:goto ak
case 2:goto al
default:}
h:n=w
goto k
Z:aW=int32(*_u8(a,uint32(u)))
if aW==47{goto v
}
goto aa
ab:Y=q
goto ae
ac:V= *_i32(a,uint32(b)+100)
if V!=0{goto am
}
W=0
an:X=aX-W
goto ad
am:a3=Fn37997(m,V)
a=m.M
W=a3
goto an
af:a7= *_i32(a,uint32(aa)+4)
if a7<=0{goto r
}
goto ag
ah:bc= *_i32(a,uint32(w<<2)+uint32(_consts[151]))
ab=bc
goto ai
al:bi=Fn24323(m,g)
a=m.M
if bi!=0{goto h
}
bj= *_i32(a,uint32(g)+440)
*_i32(a,uint32(g)+440)=bj|4
goto h
ak:bh= *_i32(a,uint32(g)+440)
*_i32(a,uint32(g)+440)=bh|4
goto h
aj:bg= *_i32(a,uint32(g)+440)
*_i32(a,uint32(g)+440)=bg& -5
goto h
L:bo=Fn24323(m,i)
a=m.M
if bo!=0{goto f
}
bp= *_i32(a,uint32(i)+440)
*_i32(a,uint32(i)+440)=bp|4
goto f
K:bn= *_i32(a,uint32(i)+440)
*_i32(a,uint32(i)+440)=bn|4
goto f
J:bm= *_i32(a,uint32(i)+440)
*_i32(a,uint32(i)+440)=bm& -5
goto f
M:bw= *_i32(a,uint32(ad)+4)
if bw<=0{goto l
}
bx= *(*int32)(unsafe.Add(a,_consts[148]))
if 0<bx{goto N
}
goto l
c:j=0
if l2!=0{d=j
goto b
}
af= *_i32(a,uint32(l0)+2164)
if af&65536!=0{goto ao
}
I= *_i64(a,uint32(l0)+120)
if I== -1{goto s
}
J= *_i64(a,uint32(l0)+136)
if I==J{goto s
}
co= *_i64(a,uint32(l0)+128)
if co==J{goto s
}
*_i64(a,uint32(c)+48)=J
Fn24486(m,l0,8583300,c+48)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
d=18
goto b
t:if E!=0{d=E
goto b
}
bQ=int32(*_u8(a,uint32(b)+155))
if bQ&2!=0{goto ap
}
x= *_i32(a,uint32(c)+156)
if x==226{goto c
}
if x==250{goto c
}
if x==552{goto aq
}
*_i32(a,uint32(c)+80)=x
Fn24486(m,l0,9096712,c+80)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
d=18
goto b
R:bO=Fn24323(m,e)
a=m.M
if bO!=0{goto g
}
bP= *_i32(a,uint32(e)+440)
*_i32(a,uint32(e)+440)=bP|4
goto g
Q:bN= *_i32(a,uint32(e)+440)
*_i32(a,uint32(e)+440)=bN|4
goto g
P:bM= *_i32(a,uint32(e)+440)
*_i32(a,uint32(e)+440)=bM& -5
goto g
ap:cn= *_i64(a,uint32(l0)+128)
if cn<=0{goto c
}
bR=int32(*_u8(a,uint32(l0)+1075))
if bR&64==0{goto w
}
ae= *_i32(a,uint32(l0)+2064)
if ae!=0{goto ar
}
as:Fn24489(m,l0,8723733,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
w:if e==0{goto i
}
switch int32(1){case 0:goto at
case 1:goto au
case 2:goto av
default:}
i:goto c
ar:bS= *_i32(a,uint32(ae)+4)
if bS<=0{goto w
}
goto as
av:bW=Fn24323(m,e)
a=m.M
if bW!=0{goto i
}
bX= *_i32(a,uint32(e)+440)
*_i32(a,uint32(e)+440)=bX|4
goto i
au:bV= *_i32(a,uint32(e)+440)
*_i32(a,uint32(e)+440)=bV|4
goto i
at:bU= *_i32(a,uint32(e)+440)
*_i32(a,uint32(e)+440)=bU& -5
goto i
aq:Fn24486(m,l0,8734387,0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
d=70
goto b
ao:b0= *_i32(a,uint32(r)+8)
if b0!=0{d=j
goto b
}
z= *_i64(a,uint32(l0)+1928)
if z== -1{d=j
goto b
}
H= *_i64(a,uint32(l0)+144)
b1= *_i32(a,uint32(l0)+1072)
if b1&256|af&8192==0{goto aw
}
if z<=H{d=j
goto b
}
ax: *_i64(a,uint32(c)+72)=z
*_i64(a,uint32(c)+64)=H
Fn24486(m,l0,9518080,c- -64)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
d=18
goto b
aw:if z!=H{goto ax
}
d=j
goto b
s:b4=int32(*_u8(a,uint32(b)+155))
if b4&2!=0{d=j
goto b
}
if I<=0{d=j
goto b
}
cp= *_i64(a,uint32(l0)+136)
if cp!=0{d=j
goto b
}
Fn24486(m,l0,9026753,0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
d=19
goto b
S:f=0
goto m
ay:p=0
goto q
p:al= *_i32(a,uint32(F)+4)
if al!=0{F=al
goto T
}
goto ay
U:ce= *_i32(a,uint32(am)+4)
if ce<=0{k=f
goto d
}
cf= *(*int32)(unsafe.Add(a,_consts[148]))
if 0<cf{goto V
}
k=f
goto d
}
func Fn29069(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,c3,p,c4,c5,c6,c7,c8,a5,c9,da,db,dc,dd,de,D int32
var E,df,a6,dg,a7,dh,Z,di,q,dj,dk,aa,dl,a8,a9,e int32
var ab,F,ba,bb,r,bc,dm,bd,dn,do,dp,dq,be,bf,bg,bh int32
var bi,bj,bk,bl,dr,ds,dt,du,dv,dw,dx,dy,ac,bm,dz,bn int32
var dA,dB,ad,dC,dD,bo,dE,dF,dG,bp,dH,dI,bq,dJ,br,dK int32
var bs,ae,af,bt,bu,ag,dL,dM,dN,dO,s,dP,dQ,ah,dR,ai int32
var dS,bv,dT,bw,dU,dV,dW,bx,c,aj,dX,dY,dZ,d0,d1,by int32
var bz,G,ak,bA,d2,al,am,an,d3,d4,bB,d5,d6,d7,ao,bC int32
var d8,ap,aq,ar,d9,ea,eb,bD,ec,t,as,ed,ee,bE,ef,at int32
var au,av,eg,eh,ei,ej,ek,bF,el,em,en,eo,aw,bG,ax,bH int32
var i,ep,H,ay,eq,I,az,bI,bJ,er,es,bK,bL,et,eu,bM int32
var bN,ev,ew,ex,ey,j,ez,eA,eB,J,bO,aA,aB,bP,aC,bQ int32
var K,bR,bS,bT,aD,bU,k,aE,bV,bW,L,bX,eC,bY,eD,bZ int32
var b0,eE,aF,b1,eF,eG,eH,b2,aG,eI,eJ,eK,eL,u,eM,eN int32
var eO,eP,eQ,eR,eS,N,eT,eU,eV,eW,eX,eY,eZ,v,e0,e1 int32
var e2,b3,e3,e4,e5,O,aH,e6,e7,e8,e9,aI,P,fa,fb,fc int32
var fd,fe,ff,fg,fh,fi,fj,b4,fk,b5,w,aJ,x,b6,b7,fl int32
var b,b8,aK,y,aL,aM,Q,R,b9,ca,fm,cb,cc,cd,ce,fn int32
var cf,aN,aO,cg,aP,ch,aQ,ci,l,S,aR,cj,ck,cl,cm,cn int32
var co,cp,T,fo,aS,n,fp,cq,z,fq,cr,aT,cs,ct,cu,cv int32
var fr,fs,aU,o,ft,cw,A,fu,cx,aV,cy,cz,cA,cB,fv,fw int32
var B,aW,fx,fy,fz,fA,aX,fB,fC,U,fD,fE,fF,f,g,cC int32
var cD,fG,cE,cF,cG,cH,fH,cI,aY,aZ,cJ,a0 int32
var V,cK,cL,cM,cN,cO,cP,a1,cQ,h,W,cR,X,a2,cS,cT int64
var cU,a3,a4,Y,cV,cW,C,cX,cY,fI,cZ,fJ,fK int64
var fL,c0,c1,c2 float64
d= *_i32(a,uint32(l0)+uint32(_consts[152]))
c3=int32(*_u8(a,uint32(d)+77))
p=l0+243744
c4= *_i32(a,uint32(l0)+uint32(_consts[153]))
if c4==l1{goto H
}
I:c6=int32(*_u8(a,uint32(d)+76))
c7= *_i32(a,uint32(d)+96)
c8= *_i32(a,uint32(d)+100)
a5=Fn29067(m,l0,c6,c7,c8)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if a5!=0{goto J
}
K:if l1<=0{goto d
}
if l2<=0{goto d
}
*_i32(a,uint32(l0)+uint32(_consts[154]))=l2
*_i32(a,uint32(l0)+uint32(_consts[153]))=l1
dc= *_i32(a,uint32(l0)+uint32(_consts[155]))
if l1<=dc{goto L
}
M:Fn26218(m,p)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
D=0
N:if D==12{goto O
}
E=l0+239092+D
df= *_i32(a,uint32(E))
Fn26114(m,df)
a=m.M
a6=E+12
dg= *_i32(a,uint32(a6))
Fn26114(m,dg)
a=m.M
a7=E+24
dh= *_i32(a,uint32(a7))
Fn26114(m,dh)
a=m.M
Z=0
*_i32(a,uint32(a7))=Z
*_i32(a,uint32(a6))=Z
*_i32(a,uint32(E))=Z
D=D+4
goto N
o:bt=1
bu= *_i32(a,uint32(l0)+uint32(_consts[156]))
if uint32(bt)<uint32(bu){s=bt
goto c
}
ag=0
if bu!=0{s=ag
goto c
}
dL=int32(*_u8(a,uint32(l0)+uint32(_consts[157])))
if dL!=0{s=ag
goto c
}
dM= *_i32(a,uint32(l0))
dN= *_i32(a,uint32(dM)+uint32(_consts[158]))
if dN==0{s=ag
goto c
}
dO=int32(*_u8(a,uint32(l0)+uint32(_consts[159])))
s=base.B2i32(dO!=1)
c:if s!=0{goto P
}
Q:c= *_i32(a,uint32(l0)+uint32(_consts[160]))
aj= *_i32(a,uint32(c)+76)
if aj==0{goto p
}
dX= *_i32(a,uint32(c)+256)
dY= *_i32(a,uint32(l0)+uint32(_consts[161]))
if dX!=dY{goto p
}
dZ= *_i32(a,uint32(c)+260)
d0= *_i32(a,uint32(l0)+uint32(_consts[162]))
if dZ==d0{goto q
}
p:if aj!=0{goto R
}
S:by= *_i32(a,uint32(l0)+uint32(_consts[161]))
*_i32(a,uint32(c)+256)=by
bz= *_i32(a,uint32(l0)+uint32(_consts[162]))
*_i32(a,uint32(c)+260)=bz
G=1
ak=(bz+G)>>(uint(G)%32)*((by+G)>>(uint(G)%32))
bA=8
if ak!=0{goto T
}
U:al=ak*bA
am=Fn26112(m,al)
a=m.M
if am==0{goto r
}
if al!=0{goto V
}
W:an=am
X: *_i32(a,uint32(c)+76)=an
if an==0{goto Y
}
Z:bB= *_i32(a,uint32(c)+80)
if bB!=0{goto aa
}
ab:d6= *_i32(a,uint32(l0)+uint32(_consts[162]))
d7= *_i32(a,uint32(l0)+uint32(_consts[161]))
ao=d6*d7
bC=1
if ao!=0{goto ac
}
ad:ap=ao*bC
aq=Fn26112(m,ap)
a=m.M
if aq==0{goto s
}
if ap!=0{goto ae
}
af:ar=aq
ag: *_i32(a,uint32(c)+80)=ar
if ar!=0{goto q
}
d9= *_i32(a,uint32(l0)+uint32(_consts[163]))
Fn26098(m,d9,2,8695073,0)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
q:eb= *_i32(a,uint32(l0)+uint32(_consts[161]))
bD=1
ec= *_i32(a,uint32(l0)+uint32(_consts[164]))
t=(eb>>(uint(bD)%32)+16)*(ec>>(uint(bD)%32))
as= *_i32(a,uint32(l0)+uint32(_consts[165]))
if as!=0{goto ah
}
ai:if as!=0{goto aj
}
ak:bE=8
if t!=0{goto al
}
am:at=t*bE
au=Fn26112(m,at)
a=m.M
if au==0{goto t
}
if at!=0{goto an
}
ao:av=au
ap: *_i32(a,uint32(l0)+uint32(_consts[165]))=av
if av==0{goto aq
}
ar: *_i32(a,uint32(l0)+uint32(_consts[166]))=t
as:fI= *_i64(a,uint32(l0)+uint32(_consts[153]))
*_i64(a,uint32(c)+264)=fI
ei= *_i32(a,uint32(l0)+uint32(_consts[167]))
ej= *_i32(a,uint32(l0)+uint32(_consts[152]))
ek=int32(*_u8(a,uint32(ej)+77))
if ek!=0{goto at
}
bF=3
au:if ei<bF{goto u
}
el= *_i32(a,uint32(l0)+uint32(_consts[168]))
em= *_i32(a,uint32(l0)+uint32(_consts[162]))
if el<em{goto u
}
en= *_i32(a,uint32(l0)+uint32(_consts[169]))
eo= *_i32(a,uint32(l0)+uint32(_consts[170]))
if eo<=en{goto e
}
u:aw=0
bG= *_i32(a,uint32(l0)+uint32(_consts[167]))
if aw<bG{goto av
}
ax=aw
aw:bH=l0+259656
i=aw
ax:ep= *_i32(a,uint32(l0)+uint32(_consts[169]))
if ep<=i{goto ay
}
I=bH
az=ax
az:if az==0{goto v
}
bI= *_i32(a,uint32(I))
if bI==0{goto v
}
bJ=i<<2
er= *_i32(a,uint32(bI+bJ))
Fn26114(m,er)
a=m.M
es= *_i32(a,uint32(I))
*_i32(a,uint32(es+bJ))=0
I=I+4
az=az-1
goto az
H:c5= *_i32(a,uint32(l0)+uint32(_consts[154]))
if l2==c5{goto o
}
goto I
a:return
J:da= *_i32(a,uint32(l0)+uint32(_consts[163]))
Fn26098(m,da,a5,9064372,0)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
goto K
d:bp= *_i32(a,uint32(l0)+uint32(_consts[153]))
dH=int32(*_u8(a,uint32(l0)+uint32(_consts[171])))
if dH==1{goto aA
}
bq=0
aB: *_u8(a,uint32(l0)+uint32(_consts[172]))=uint8(bq)
dJ= *_i32(a,uint32(l0)+uint32(_consts[154]))
br=0
*_i32(a,uint32(l0)+uint32(_consts[173]))=br
*_i32(a,uint32(l0)+uint32(_consts[174]))=br
*_i64(a,uint32(l0)+uint32(_consts[175]))=0
*_i64(a,uint32(l0)+uint32(_consts[176]))=386547056640
V=base.I64_extend_i32_s(dJ)*base.I64_extend_i32_s(bp)
dK=base.B2i32(921599<V)
*_i32(a,uint32(l0)+uint32(_consts[177]))=dK
if 921599<V{goto aC
}
if V<230400{af=90
goto aD
}
ae=115
aE: *_i32(a,uint32(l0)+uint32(_consts[178]))=ae
af=ae
aD: *_i32(a,uint32(l0)+uint32(_consts[179]))=15
*_i32(a,uint32(l0)+uint32(_consts[180]))=int32(uint32(af)>>1)+af
goto o
w:dr=int32(*_u8(a,uint32(l0)+uint32(_consts[181])))
ds=Fn26220(m,p,bk,bl,dr)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if ds!=0{goto aF
}
aG:dw= *_i32(a,uint32(l0)+uint32(_consts[156]))
if dw==1{goto x
}
dx=int32(*_u8(a,uint32(l0)+uint32(_consts[157])))
if dx==1{goto x
}
dy=int32(*_u8(a,uint32(l0)+uint32(_consts[182])))
ac=int32(*_u8(a,uint32(dy)+uint32(_consts[183])))
bm=ac-1
dz= *_i32(a,uint32(l0)+uint32(_consts[162]))
bn=base.I32_div_s(bm+dz,ac)
dA= *_i32(a,uint32(l0)+uint32(_consts[161]))
dB=base.I32_div_s(bm+dA,ac)
ad=bn*dB
dC= *_i32(a,uint32(l0)+uint32(_consts[184]))
if dC<ad{goto aH
}
aI: *_i32(a,uint32(l0)+uint32(_consts[185]))=bn
x:Fn28615(m,l0)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
goto d
L:dd= *_i32(a,uint32(l0)+uint32(_consts[186]))
if l2<=dd{bk=l1
bl=l2
goto w
}
goto M
O:di= *_i32(a,uint32(l0)+uint32(_consts[187]))
Fn26114(m,di)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[187]))=0
q= *_i32(a,uint32(l0)+uint32(_consts[188]))
dj= *_i32(a,uint32(l0)+uint32(_consts[152]))
dk=int32(*_u8(a,uint32(dj)+77))
if dk!=0{goto aJ
}
aa=3
aK:if q==0{goto y
}
dl= *_i32(a,uint32(q)+312)
Fn26114(m,dl)
a=m.M
a8=0
if a8<aa{goto aL
}
a9=a8
aM:e=q+252
ab=a9
aN:if ab==0{goto aO
}
r=0
*_i32(a,uint32(e))=r
*_i32(a,uint32(e+24))=r
*_i32(a,uint32(e+12))=r
bc=e+36
dm= *_i32(a,uint32(bc))
Fn26114(m,dm)
a=m.M
*_i32(a,uint32(bc))=r
bd=e+48
dn= *_i32(a,uint32(bd))
Fn26114(m,dn)
a=m.M
*_i32(a,uint32(bd))=r
e=e+4
ab=ab-1
goto aN
aJ:aa=1
goto aK
aP: *_i32(a,uint32(l0)+uint32(_consts[188]))=0
Fn29048(m,l0)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
Fn29049(m,l0)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq=0
*_u8(a,uint32(l0)+uint32(_consts[189]))=uint8(dq)
be= *_i32(a,uint32(l0)+uint32(_consts[190]))
bf= *_i32(a,uint32(l0)+uint32(_consts[153]))
if be!=0{goto aQ
}
bg=bf
aR: *_i32(a,uint32(l0)+uint32(_consts[155]))=bg
bh= *_i32(a,uint32(l0)+uint32(_consts[191]))
bi= *_i32(a,uint32(l0)+uint32(_consts[154]))
if bh!=0{goto aS
}
bj=bi
aT: *_i32(a,uint32(l0)+uint32(_consts[186]))=bj
bk=bf
bl=bi
goto w
y:goto aP
aL:a9=aa
goto aM
aO:F=244
aU:if F==252{goto aV
}
ba=q+F
bb= *_i32(a,uint32(ba))
if bb!=0{goto aW
}
aX:F=F+4
goto aU
aV:Fn26114(m,q)
a=m.M
goto y
aW:Fn26114(m,bb)
a=m.M
*_i32(a,uint32(ba))=0
goto aX
aQ:bg=be
goto aR
aS:bj=bh
goto aT
aF:du= *_i32(a,uint32(l0)+uint32(_consts[163]))
Fn26098(m,du,2,8556429,0)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
goto aG
aH:dD= *_i32(a,uint32(l0)+uint32(_consts[192]))
Fn26114(m,dD)
a=m.M
*_i64(a,uint32(l0)+uint32(_consts[192]))=0
bo=Fn26111(m,8,ad*84)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[192]))=bo
if bo==0{goto aY
}
aZ: *_i32(a,uint32(l0)+uint32(_consts[184]))=ad
goto aI
aY:dE= *_i32(a,uint32(l0)+uint32(_consts[163]))
Fn26098(m,dE,2,8907859,0)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
goto aZ
aA:dI= *_i32(a,uint32(l0)+uint32(_consts[193]))
bq=base.B2i32(bp==dI)
goto aB
aC:if 2073599<V{goto a0
}
bs=140
a1:ae=bs
goto aE
a0:bs=200
goto a1
P:dP= *_i32(a,uint32(l0)+uint32(_consts[153]))
dQ= *_i32(a,uint32(l0)+uint32(_consts[154]))
ah= *_i32(a,uint32(l0)+uint32(_consts[194]))
dR= *_i32(a,uint32(l0)+uint32(_consts[195]))
switch dR{case 0,2:goto a2
default:bx=ah
}
a3:Fn29505(m,l0,bx,dP,dQ)
a=m.M
goto Q
a2:cK=base.I64_extend_i32_s(ah)
ai= *_i32(a,uint32(l0))
dS= *_i32(a,uint32(ai)+uint32(_consts[196]))
bv= *_i32(a,uint32(dS)+12)
if bv!=0{goto a4
}
c0=float64(0)
a5:dT= *_i32(a,uint32(l0)+uint32(_consts[197]))
c1=base.F64_sub(c0,base.F64_convert_i32_u(dT))
if base.F64_ge(c1,float64(16))!=0{goto a6
}
c2=c1
a7:bw=base.I32_trunc_sat_f64_s(c2)
if 0<bw{goto a8
}
h=cK
a9:dV=Fn29501(m,l0)
a=m.M
if dV!=0{C=h
goto f
}
W= *_i64(a,uint32(ai)+uint32(_consts[198]))
if W==0{C=h
goto f
}
dW= *_i32(a,uint32(l0)+uint32(_consts[199]))
if dW!=0{C=h
goto f
}
*_i32(a,uint32(l0)+uint32(_consts[200]))=1
cR=int64(*_i32(a,uint32(l0)+uint32(_consts[201])))
if cR<h{goto ba
}
X=cR
bb:if W<X{goto bc
}
a2=X
bd:cS=8
cT=base.I64_div_s(X,cS)
cU=base.I64_div_s(W,cS)
if cU<cT{goto be
}
a3=cU
bf:if a2<a3{goto bg
}
a4=a3
bh:if 2147483647<=a4{goto bi
}
Y=a4
bj: *_u32(a,uint32(l0)+uint32(_consts[202]))=uint32(Y)
cV=0
if cV<Y{goto bk
}
cW=cV
bl:C=cW+h
f:cX=2147483647
if cX<=C{goto bm
}
cY=C
bn:bx=base.I32_wrap_i64(cY)
goto a3
a4:fL= *_f64(a,uint32(bv)+184)
c0=fL
goto a5
a6:c2=float64(16)
goto a7
a8:cL= *_i64(a,uint32(ai)+uint32(_consts[203]))
cM=base.I64_div_s(cL,base.I64_extend_i32_u(bw))
cN=cM>>63
cO=cM^cN-cN
dU=base.I32_div_s(ah,int32(2))
cP=base.I64_extend_i32_s(dU)
if cO<cP{goto bo
}
a1=cP
bp:if cL<0{goto bq
}
cQ=a1
br:h=cQ+cK
goto a9
bo:a1=cO
goto bp
bq:cQ=0-a1
goto br
ba:X=h
goto bb
bc:a2=W
goto bd
be:a3=cT
goto bf
bg:a4=a2
goto bh
bi:Y=2147483647
goto bj
bk:cW=Y
goto bl
bm:cY=cX
goto bn
R:d1= *_i32(a,uint32(aj-4))
Fn38023(m,d1)
a=m.M
goto S
r:an=0
goto X
T:d2=base.I32_div_u_s(int32(2147418101),ak)
if uint32(d2)<uint32(bA){goto r
}
goto U
V:base.MemoryFill(m,am,int32(0),al)
goto W
Y:d3= *_i32(a,uint32(l0)+uint32(_consts[163]))
Fn26098(m,d3,2,8529575,0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto Z
aa:d5= *_i32(a,uint32(bB-4))
Fn38023(m,d5)
a=m.M
goto ab
s:ar=0
goto ag
ac:d8=base.I32_div_u_s(int32(2147418101),ao)
if uint32(d8)<uint32(bC){goto s
}
goto ad
ae:base.MemoryFill(m,aq,int32(0),ap)
goto af
ah:ed= *_i32(a,uint32(l0)+uint32(_consts[166]))
if t<=ed{goto as
}
goto ai
aj:ee= *_i32(a,uint32(as-4))
Fn38023(m,ee)
a=m.M
goto ak
t:av=0
goto ap
al:ef=base.I32_div_u_s(int32(2147418101),t)
if uint32(ef)<uint32(bE){goto t
}
goto am
an:base.MemoryFill(m,au,int32(0),at)
goto ao
aq:eg= *_i32(a,uint32(l0)+uint32(_consts[163]))
Fn26098(m,eg,2,8529544,0)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
goto ar
e:eH=int32(*_u8(a,uint32(l0)+uint32(_consts[204])))
if eH!=0{u=288
goto g
}
b2= *_i32(a,uint32(l0)+uint32(_consts[205]))
if b2!=0{goto bs
}
aG=64
bt:if b2!=0{u=aG
goto g
}
eI= *_i32(a,uint32(l0)+uint32(_consts[206]))
if eI==0{u=aG
goto g
}
eJ= *_i32(a,uint32(l0)+uint32(_consts[152]))
eK=int32(*_u8(a,uint32(eJ)+28))
eL=int32(*_u8(a,uint32(eK)+uint32(_consts[207])))
u=eL+32
g: *_i32(a,uint32(l0)+uint32(_consts[208]))=u
eM= *_i32(a,uint32(l0)+uint32(_consts[160]))
eN= *_i32(a,uint32(l0)+uint32(_consts[153]))
eO= *_i32(a,uint32(l0)+uint32(_consts[154]))
eP= *_i32(a,uint32(d)+96)
eQ= *_i32(a,uint32(d)+100)
eR=int32(*_u8(a,uint32(d)+76))
eS= *_i32(a,uint32(l0)+uint32(_consts[209]))
N=0
eT=int32(*_u8(a,uint32(l0)+uint32(_consts[210])))
eU=Fn26183(m,eM+1228,eN,eO,eP,eQ,eR,u,eS,N,N,N,eT,N)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
if eU!=0{goto bu
}
bv:eY= *_i32(a,uint32(l0)+uint32(_consts[156]))
if eY==1{goto h
}
eZ=int32(*_u8(a,uint32(l0)+uint32(_consts[157])))
if eZ==1{goto h
}
v= *_i32(a,uint32(l0))
e0=int32(*_u8(a,uint32(l0)+uint32(_consts[211])))
e1= *_i32(a,uint32(v+e0<<2)+uint32(_consts[212]))
if e1<=0{goto bw
}
h:if c3!=0{goto bx
}
O=3
by:aH=0
e6= *_i32(a,uint32(l0)+uint32(_consts[152]))
e7=int32(*_u8(a,uint32(e6)+68))
if e7==aH{aI=aH
goto z
}
e8=int32(*_u8(a,uint32(l0)+uint32(_consts[172])))
if e8!=0{aI=aH
goto z
}
e9= *_i32(a,uint32(l0)+uint32(_consts[213]))
aI=base.B2i32(e9==0)
z:if aI==0{goto i
}
P=0
bz:if P==O*44{goto bA
}
*_i32(a,uint32(l0+P)+uint32(_consts[214]))=0
P=P+44
goto bz
at:bF=1
goto au
bB:j= *_i32(a,uint32(l0)+uint32(_consts[170]))
ez= *_i32(a,uint32(l0)+uint32(_consts[162]))
eA= *_i32(a,uint32(l0)+uint32(_consts[152]))
eB=int32(*_u8(a,uint32(eA)+77))
if eB!=0{goto bC
}
J=3
bD:bO=0
*_i32(a,uint32(l0)+uint32(_consts[169]))=j
*_i32(a,uint32(l0)+uint32(_consts[167]))=J
aA=(ez+31)& -32
*_i32(a,uint32(l0)+uint32(_consts[168]))=aA
if bO<J{goto bE
}
aB=bO
bF:bP=l0+259656
aC=bP
bQ=aB+1
bG:K=Fn26113(m,j,4)
a=m.M
bR=bQ-1
if bR==0{goto bH
}
*_i32(a,uint32(aC))=K
if K!=0{aC=aC+4
bQ=bR
goto bG
}
b1=1
bI:if b1==0{goto e
}
eF= *_i32(a,uint32(l0)+uint32(_consts[163]))
Fn26098(m,eF,2,8556429,0)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
goto e
av:ax=bG
goto aw
bJ:ex= *_i32(a,uint32(l0)+uint32(_consts[215]))
Fn26114(m,ex)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[215]))=0
ey= *_i32(a,uint32(l0)+uint32(_consts[216]))
Fn26114(m,ey)
a=m.M
cZ=0
*_i64(a,uint32(l0)+uint32(_consts[169]))=cZ
*_i64(a,uint32(l0)+uint32(_consts[216]))=cZ
goto bB
ay:H=bH
ay=ax
bK:if ay==0{goto bJ
}
eq= *_i32(a,uint32(H))
Fn26114(m,eq)
a=m.M
*_i32(a,uint32(H))=0
H=H+4
ay=ay-1
goto bK
bL:bK= *_i32(a,uint32(l0)+uint32(_consts[215]))
if bK!=0{goto bM
}
bN:bM= *_i32(a,uint32(l0)+uint32(_consts[216]))
if bM!=0{goto bO
}
bP:i=i+1
goto ax
v:goto bL
bM:bL=i<<2
et= *_i32(a,uint32(bK+bL))
Fn26114(m,et)
a=m.M
eu= *_i32(a,uint32(l0)+uint32(_consts[215]))
*_i32(a,uint32(eu+bL))=0
goto bN
bO:bN=i<<2
ev= *_i32(a,uint32(bM+bN))
Fn26114(m,ev)
a=m.M
ew= *_i32(a,uint32(l0)+uint32(_consts[216]))
*_i32(a,uint32(ew+bN))=0
goto bP
bC:J=1
goto bD
bE:aB=J
goto bF
bH: *_i32(a,uint32(l0)+uint32(_consts[215]))=K
bS=1
if K==0{aF=bS
goto A
}
bT=Fn26113(m,j,4)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[216]))=bT
if bT==0{aF=bS
goto A
}
aD=0
if aD<j{goto bQ
}
bU=aD
bR:k=aD
bS:if k==bU{goto j
}
aE=bP
bV=aB+1
bT:bW=1
L=Fn26113(m,aA,bW)
a=m.M
bX=bV-bW
if bX==0{goto bU
}
eC= *_i32(a,uint32(aE))
*_i32(a,uint32(eC+k<<2))=L
if L!=0{aE=aE+4
bV=bX
goto bT
}
j:aF=base.B2i32(k<j)
A:b1=aF
goto bI
bQ:bU=j
goto bR
bU:bY=k<<2
eD= *_i32(a,uint32(l0)+uint32(_consts[215]))
*_i32(a,uint32(bY+eD))=L
if L==0{goto j
}
bZ=1
b0=Fn26113(m,aA,bZ)
a=m.M
eE= *_i32(a,uint32(l0)+uint32(_consts[216]))
*_i32(a,uint32(eE+bY))=b0
if b0!=0{k=k+bZ
goto bS
}
goto j
bs:aG=288
goto bt
bu:eW= *_i32(a,uint32(l0)+uint32(_consts[163]))
Fn26098(m,eW,2,8670781,0)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
goto bv
bw:e2= *_i32(a,uint32(v)+uint32(_consts[217]))
if 1<e2{goto bV
}
b3=69652
bW:e3= *_i32(a,uint32(v+b3))
Fn26212(m,l0+243744,v+69680,l0+589656,e3,1)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
e5= *_i32(a,uint32(v)+uint32(_consts[218]))
*_i32(a,uint32(l0)+uint32(_consts[219]))=e5
goto h
bV:b3=69620
goto bW
bx:O=1
goto by
i:Fn29068(m,l0)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
b5=l0+244012
w=1
aJ=l0+243964
x=0
bX:if w!=8{goto bY
}
aW=0
fx= *_i32(a,uint32(l0)+uint32(_consts[156]))
if fx!=0{goto bZ
}
fy= *_i32(a,uint32(l0))
fz= *_i32(a,uint32(fy)+uint32(_consts[158]))
if fz==0{goto b0
}
fA=int32(*_u8(a,uint32(l0)+uint32(_consts[159])))
aX=base.B2i32(fA==1)
B:if aX==0{U=aW
goto k
}
fB= *_i32(a,uint32(l0)+uint32(_consts[195]))
if fB!=1{U=aW
goto k
}
fC= *_i32(a,uint32(l0)+uint32(_consts[220]))
if fC<=0{U=aW
goto k
}
fK= *_i64(a,uint32(l0)+uint32(_consts[221]))
U=base.B2i32(fK==0)
k:fD=int32(*_u8(a,uint32(l0)+uint32(_consts[222])))
if fD&253==0{goto l
}
if x!=0{goto l
}
if U!=0{goto l
}
fE= *_i32(a,uint32(l0)+uint32(_consts[163]))
Fn26098(m,fE,7,8872164,0)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
l:f= *_i32(a,uint32(l0)+uint32(_consts[153]))
g= *_i32(a,uint32(l0)+uint32(_consts[154]))
cC= -1
if f<<1<f{goto m
}
if g<<1<g{goto m
}
if f<<4<f{goto m
}
if g<<4<g{aY= -1
aZ=cC
goto C
}
cD=2
fG=base.I32_div_s(g,cD)
cE=14
cF=base.I32_div_s(fG+g<<(uint(cE)%32),g)
cG=8
cH=4
*_i32(a,uint32(l0)+uint32(_consts[223]))=(cF+cG)>>(uint(cH)%32)
fH=base.I32_div_s(f,cD)
cI=base.I32_div_s(fH+f<<(uint(cE)%32),f)
*_i32(a,uint32(l0)+uint32(_consts[224]))=(cI+cG)>>(uint(cH)%32)
aY=cF
aZ=cI
C: *_i32(a,uint32(l0)+uint32(_consts[225]))=aY
*_i32(a,uint32(l0)+uint32(_consts[226]))=aZ
cJ= *_i32(a,uint32(l0)+uint32(_consts[227]))
if cJ!= -1{goto b1
}
a0=0
b2: *_i32(a,uint32(l0)+uint32(_consts[228]))=a0
*_i32(a,uint32(l0)+uint32(_consts[229]))=a0
return
bA:fa=int32(*_u8(a,uint32(l0)+uint32(_consts[230])))
Fn26215(m,p,(fa^-1)&1)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
fc= *_i32(a,uint32(l0))
fd= *_i32(a,uint32(fc)+uint32(_consts[231]))
if fd<=1{goto i
}
fe= *_i32(a,uint32(l0)+uint32(_consts[232]))
if fe==0{goto D
}
ff= *_i32(a,uint32(l0))
fg=int32(*_u8(a,uint32(l0)+uint32(_consts[211])))
fh= *_i32(a,uint32(ff+fg<<2)+uint32(_consts[212]))
if 0<fh{goto D
}
fi= *_i32(a,uint32(l0)+uint32(_consts[233]))
fj= *_i32(a,uint32(l0)+uint32(_consts[234]))
b4=392
fJ= *_i64(a,uint32(l0)+uint32(_consts[235]))
*_i64(a,uint32(fi+fj*b4-b4))=fJ
D:goto i
bY:b6=0
if 7<uint32((w-1)&255){b=b6
goto E
}
b7= *_i32(a,uint32(p+w<<2+216))
if b7== -1{b=b6
goto E
}
fl= *_i32(a,uint32(p+b7<<2+396))
b=fl
E:if b==0{B=x
goto b
}
b8= *_i32(a,uint32(aJ))
aK=b5+b8<<4
if b8!= -1{goto b3
}
y=0
b4:aL= *_i32(a,uint32(b)+1244)
aM= *_i32(a,uint32(b)+1252)
Q= *_i32(a,uint32(l0)+uint32(_consts[153]))
R= *_i32(a,uint32(l0)+uint32(_consts[154]))
b9= -1
if Q<<1<aL{goto n
}
if R<<1<aM{goto n
}
if aL<<4<Q{goto n
}
if aM<<4<R{aN= -1
aO=b9
goto F
}
ca=2
fm=base.I32_div_s(R,ca)
cb=14
cc=base.I32_div_s(fm+aM<<(uint(cb)%32),R)
cd=8
ce=4
*_i32(a,uint32(y)+12)=(cc+cd)>>(uint(ce)%32)
fn=base.I32_div_s(Q,ca)
cf=base.I32_div_s(fn+aL<<(uint(cb)%32),Q)
*_i32(a,uint32(y)+8)=(cf+cd)>>(uint(ce)%32)
aN=cc
aO=cf
F: *_i32(a,uint32(y)+4)=aN
*_i32(a,uint32(y))=aO
cg= *_i32(a,uint32(aK))
if cg== -1{B=x
goto b
}
aP= *_i32(a,uint32(aK)+4)
ch= -1
aQ=x|base.B2i32(aP!=ch)
if aP==ch{B=aQ
goto b
}
ci=16384
if base.B2i32(cg==ci)&base.B2i32(aP==ci)!=0{B=aQ
goto b
}
l=b+1228
S=0
if S<O{goto b5
}
aR=S
b6:cj=b+1260
ck=b+1268
cl=b+1244
cm=b+1252
cn=b+1236
co= *_i32(a,uint32(l)+96)
cp= *_i32(a,uint32(l)+92)
T= *_i32(a,uint32(l)+84)
fo=int32(*_u8(a,uint32(l)+140))
if fo&8!=0{goto b7
}
aU=ck
o=S
b8:if o==aR{goto G
}
ft= *_i32(a,uint32(aU))
cw=0
A=base.B2i32(o!=cw)<<2
fu= *_i32(a,uint32(cj+A))
cx= *_i32(a,uint32(A+cl))
aV= *_i32(a,uint32(A+cm))
if o!=0{goto b9
}
cy=cw
ca:cz=T>>(uint(cy)%32)
if o!=0{goto cb
}
cA=0
cc:cB=T>>(uint(cA)%32)
fv= *_i32(a,uint32(A+cn))
fw= *_i32(a,uint32(l+A))
Fn26131(m,ft,fu,cx,aV,cz,cB,cz+fv-aV,cB+fw-cx,0,aV)
a=m.M
aU=aU+4
o=o+1
goto b8
b:w=w+1
aJ=aJ+4
x=B
goto bX
b3:y=aK
goto b4
n:aN= -1
aO=b9
goto F
cd:B=aQ
goto b
b5:aR=O
goto b6
G:goto cd
b7:aS=ck
n=S
ce:if n==aR{goto G
}
fp= *_i32(a,uint32(aS))
cq=0
z=base.B2i32(n!=cq)<<2
fq= *_i32(a,uint32(cj+z))
cr= *_i32(a,uint32(z+cl))
aT= *_i32(a,uint32(z+cm))
if n!=0{goto cf
}
cs=cq
cg:ct=T>>(uint(cs)%32)
if n!=0{goto ch
}
cu=0
ci:cv=T>>(uint(cu)%32)
fr= *_i32(a,uint32(z+cn))
fs= *_i32(a,uint32(l+z))
Fn26130(m,fp,fq,cr,aT,ct,cv,ct+fr-aT,cv+fs-cr,0,aT)
a=m.M
aS=aS+4
n=n+1
goto ce
cf:cs=co
goto cg
ch:cu=cp
goto ci
b9:cy=co
goto ca
cb:cA=cp
goto cc
bZ:aX=0
goto B
b0:aX=1
goto B
m:aY= -1
aZ=cC
goto C
b1:a0=b5+cJ<<4
goto b2
}
func Fn29466(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aI,b,f,Q,aJ,aK,aL,q,aM,R,x,S,aN,aO,aP,T int32
var U,aQ,aR,aS,aT,V,aU,aV,aW,aX,aY,aZ,W,a0,a1,a2 int32
var a3,a4,a5,X,y,a6,a7,z,Y,Z,A,aa,a8,ab,r,a9 int32
var ba,bb,ac,g,bc,bd,be,bf,bg,bh,s,bi,ad,ae,af,ag int32
var ah,ai,aj,ak,t,al,am,k,bj,bk,bl,bm,bn,an,bo,bp int32
var bq,br,ao,bs,bt,bu,bv,bw,bx,by,l,bz,bA,bB,bC,B int32
var bD,n,C,bE,c,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP int32
var bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,ap int32
var o,D,b5,aq,b6,b7,ar,b8,as,b9,ca,cb,at,cc,cd,u int32
var E,h,au,ce,av,d,e,v,aw,p,ax,F,G,ay,az,H int32
var aA,aB,I,J,cf,K,L,N,O,aC,w,aD,cg int32
var ch,ci,aE,aF,cj,ck,i,aG,cl,cm,cn,co,cp,cq,P,j int64
var aH,cr int64
aI=m.G0
b=aI-80
m.G0=b
f= *_i32(a,uint32(l1)+uint32(_consts[152]))
Q=int32(*_u8(a,uint32(f)+77))
aJ=int32(*_u8(a,uint32(l1)+uint32(_consts[159])))
if aJ!=2{goto v
}
w:aL= *_i32(a,uint32(l1)+uint32(_consts[237]))
q=aL
x: *_i32(a,uint32(l1)+uint32(_consts[238]))=q
aM=int32(*_u8(a,uint32(l1)+uint32(_consts[239])))
if aM==1{goto y
}
z:aN= *_i32(a,uint32(l1)+uint32(_consts[240]))
if aN!=1{goto h
}
aO=int32(*_u8(a,uint32(l1)+uint32(_consts[241])))
if aO!=3{goto h
}
aP= *_i32(a,uint32(l1)+uint32(_consts[242]))
if aP==0{goto h
}
T= *_i32(a,uint32(l1)+uint32(_consts[243]))
U= *_i32(a,uint32(l1)+uint32(_consts[244]))
aQ= *_i32(a,uint32(l1)+uint32(_consts[245]))
if aQ!=0{goto A
}
B:aT= *_i32(a,uint32(l1)+uint32(_consts[246]))
if aT<31{goto e
}
V= *_i32(a,uint32(U))
if V<=0{goto e
}
aU= *_i32(a,uint32(U)+112)
aV=base.I32_div_u_s(int32(300),V)
if aU<=aV{goto e
}
ch= *_i64(a,uint32(l1)+uint32(_consts[247]))
if 999<uint64(ch){goto e
}
aW= *_i32(a,uint32(l1)+uint32(_consts[248]))
if T<aW>>3*7{goto i
}
e:aX= *_i32(a,uint32(l1)+uint32(_consts[242]))
if aX<2{goto j
}
aY= *_i32(a,uint32(l1)+uint32(_consts[249]))
if aY!=0{goto j
}
ci= *_i64(a,uint32(l1)+uint32(_consts[247]))
if 49999<uint64(ci){goto j
}
aZ= *_i32(a,uint32(l1)+uint32(_consts[248]))
if T<aZ{goto i
}
j:W=0
C:if W!=0{goto k
}
h:a0= *_i32(a,uint32(l1)+uint32(_consts[250]))
switch a0{case 0:goto k
default:case 2:goto D
}
E:if l2==4{goto F
}
if 3<=uint32(l2){goto G
}
aF=0
*_i64(a,uint32(b)+72)=aF
*_i64(a,uint32(b)+64)=aF
br=int32(*_u8(a,uint32(l1)+uint32(_consts[222])))
if br&253!=0{goto H
}
I:bs= *_i32(a,uint32(l1)+uint32(_consts[153]))
bt= *_i32(a,uint32(l1)+uint32(_consts[154]))
bu= *_i32(a,uint32(f)+96)
bv= *_i32(a,uint32(f)+100)
bw=int32(*_u8(a,uint32(f)+76))
bx= *_i32(a,uint32(l1)+uint32(_consts[208]))
by= *_i32(a,uint32(l1)+uint32(_consts[209]))
l=0
bz=Fn26183(m,l1+261992,bs,bt,bu,bv,bw,bx,by,l,l,l,l,l)
a=m.M
bA=m.ExcPending
if bA!=0{goto c
}
if bz!=0{goto J
}
K:if Q!=0{goto L
}
B=3
M:i=0
*_i64(a,uint32(b)+48)=i
*_i64(a,uint32(b)+40)=i
*_i64(a,uint32(b)+32)=i
*_i64(a,uint32(b)+16)=i
*_i64(a,uint32(b)+8)=i
*_i64(a,uint32(b))=i
bD= *_i32(a,uint32(l1)+uint32(_consts[251]))
if bD<=0{goto n
}
n=0
C=b+32
N:if n==B{goto n
}
bE= *_i32(a,uint32(l1)+uint32(_consts[160]))
c=bE+1228
bF= *_i32(a,uint32(l1)+uint32(_consts[152]))
bG=int32(*_u8(a,uint32(bF)+76))
aG=0
if bG!=0{goto O
}
switch n{case 0:goto P
case 1:goto Q
case 2:goto R
default:P=aG
}
o:j=P
d: *_i64(a,uint32(C))=j
n=n+1
C=C+8
goto N
v:aK= *_i32(a,uint32(l1)+uint32(_consts[236]))
if aK&-2!=10{q=0
goto x
}
goto w
y:R= *_i32(a,uint32(l1)+uint32(_consts[243]))
if R<113{goto S
}
x=base.B2i32(R<161)
T:if q<x{goto U
}
S=x
V: *_i32(a,uint32(l1)+uint32(_consts[238]))=S
goto z
S:x=7
goto T
U:S=q
goto V
a:m.G0=b+80
return
k: *_i64(a,uint32(l1)+uint32(_consts[252]))=0
goto a
i:W=1
goto C
A:aR= *_i32(a,uint32(l1)+uint32(_consts[253]))
aS= *_i32(a,uint32(l1)+uint32(_consts[254]))
if aS<aR{goto i
}
goto B
D:a1= *_i32(a,uint32(l1))
a2= *_i32(a,uint32(a1)+uint32(_consts[255]))
if a2==0{goto E
}
goto k
F: *_i64(a,uint32(l1)+uint32(_consts[252]))=0
goto a
G:a3= *_i32(a,uint32(l1)+uint32(_consts[156]))
if 2<=uint32(a3){goto W
}
y=63
X:a6= *_i32(a,uint32(l1)+uint32(_consts[243]))
a7= *_i32(a,uint32(f)+72)
switch a7-8{case 0:z=25074960
goto l
default:ab=65535
case 2:goto Y
case 4:goto Z
}
aa:r=base.I32_extend16_s(ab)
if 0<r{g=12034
goto p
}
a9= *_i32(a,uint32(l1)+uint32(_consts[256]))
if a9==0{g=6017
goto p
}
ba= *_i32(a,uint32(l1)+uint32(_consts[154]))
bb= *_i32(a,uint32(l1)+uint32(_consts[153]))
if 101376<ba*bb{goto ab
}
ac=6017
ac:g=ac
p:bc= *_i32(a,uint32(l1)+uint32(_consts[257]))
if bc<2{goto f
}
bd= *_i32(a,uint32(l1)+uint32(_consts[258]))
if bd!=0{goto f
}
be= *_i32(a,uint32(l1)+uint32(_consts[154]))
bf= *_i32(a,uint32(l1)+uint32(_consts[153]))
if 101376<be*bf{goto f
}
bg= *_i32(a,uint32(l1)+uint32(_consts[256]))
if bg==0{goto f
}
aE= *_i64(a,uint32(l1)+uint32(_consts[247]))
if 100001<=uint64(aE){goto ad
}
if uint64(aE)<50001{s=g
goto m
}
s=int32(uint32(g)>>1)*3
m:bi= *_i32(a,uint32(f)+72)
switch bi-8{case 0:goto ae
default:goto a
case 2:af=20
ag=4584920
goto q
case 4:goto af
}
W:a4= *_i32(a,uint32(l1))
a5= *_i32(a,uint32(a4)+uint32(_consts[259]))
if 8<uint32(a5){goto ag
}
X=63
ah:y=X
goto X
ag:X=47
goto ah
l:Y=a6+0
Z=0
if Z<Y{goto ai
}
A=Z
aj:if 255<=A{goto ak
}
aa=A
al:a8=int32(*_u16(a,uint32(z+aa<<1)))
ab=a8
goto aa
Z:z=25075984
goto l
Y:z=25075472
goto l
ai:A=Y
goto aj
ak:aa=255
goto al
ab:ac=12034
goto ac
f:bh= *_i32(a,uint32(l1)+uint32(_consts[260]))
s=g<<(uint(base.B2i32(bh!=0))%32)
goto m
ad:s=g<<1
goto m
r:if uint32(t)<uint32(y){goto am
}
al=y
an:am=0
if am<=t{goto ao
}
k=am
ap: *_i32(a,uint32(l1)+uint32(_consts[261]))=k
*_i32(a,uint32(l1)+uint32(_consts[262]))=k
*_i32(a,uint32(l1)+uint32(_consts[263]))=k
*_i32(a,uint32(l1)+uint32(_consts[252]))=k
bj= *_i32(a,uint32(l1)+uint32(_consts[250]))
if bj!=3{goto a
}
if ak&253==0{goto a
}
bk= *_i32(a,uint32(l1)+uint32(_consts[249]))
if bk!=0{goto a
}
bl= *_i32(a,uint32(l1)+uint32(_consts[240]))
if bl==1{goto aq
}
bm= *_i32(a,uint32(l1)+uint32(_consts[264]))
bn= *_i32(a,uint32(l1)+uint32(_consts[154]))
an=2
bo= *_i32(a,uint32(l1)+uint32(_consts[153]))
bp=base.I32_div_s(bm*100,bn>>(uint(an)%32)*(bo>>(uint(an)%32)))
if 6<bp{goto a
}
bq= *_i32(a,uint32(l1)+uint32(_consts[246]))
if bq<6{goto a
}
*_i64(a,uint32(l1)+uint32(_consts[252]))=0
goto a
q:ah=(r*20723+ag)>>(uint(af)%32)
ai=int32(*_u8(a,uint32(l1)+uint32(_consts[222])))
if ai!=0{goto ar
}
aj=ah-4
as:ak=ai
t=aj
goto r
af:af=22
ag=18339678
goto q
ae:ad=int32(*_u8(a,uint32(l1)+uint32(_consts[222])))
if ad!=0{goto at
}
ae=r*17563-290502
au:ak=ad
t=ae>>18
goto r
at:ae=r*s+781779
goto au
ar:aj=ah
goto as
am:al=t
goto an
ao:k=al
goto ap
aq: *_i64(a,uint32(l1)+uint32(_consts[252]))=0
goto a
H:ao= *_i32(a,uint32(l1))
cj= *_i64(a,uint32(ao)+212)
*_i64(a,uint32(b)+64)=cj
ck= *_i64(a,uint32(ao)+220)
*_i64(a,uint32(b)+72)=ck
goto I
c:return
J:bB= *_i32(a,uint32(l1)+uint32(_consts[163]))
Fn26098(m,bB,2,8670744,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto c
}
goto K
L:B=1
goto M
n:ap=2
o=base.B2i32(l2==ap)
D=Fn29467(m,l0,l1,o,b- -64,0,ap,b)
a=m.M
b5=m.ExcPending
if b5!=0{goto c
}
*_i32(a,uint32(l1)+uint32(_consts[252]))=D
*_i32(a,uint32(l1)+uint32(_consts[263]))=D
if l2!=1{goto av
}
as=D
aw:if Q!=0{goto ax
}
ca=Fn29467(m,l0,l1,o,b- -64,1,0,b|8)
a=m.M
cb=m.ExcPending
if cb!=0{goto c
}
*_i32(a,uint32(l1)+uint32(_consts[262]))=ca
at=Fn29467(m,l0,l1,o,b- -64,2,0,b+16)
a=m.M
cc=m.ExcPending
if cc!=0{goto c
}
*_i32(a,uint32(l1)+uint32(_consts[261]))=at
cd= *_i32(a,uint32(l1)+uint32(_consts[263]))
u=cd
E=at
ay: *_i32(a,uint32(l1)+uint32(_consts[265]))=u
*_i32(a,uint32(l1)+uint32(_consts[266]))=E
h= *_i32(a,uint32(l1)+uint32(_consts[252]))
*_i32(a,uint32(l1)+uint32(_consts[267]))=h
au= *_i32(a,uint32(l1)+uint32(_consts[262]))
*_i32(a,uint32(l1)+uint32(_consts[268]))=au
ce= *_i32(a,uint32(l1)+uint32(_consts[269]))
if ce<=0{goto b
}
av=63
d=av
e=av
v=0
az:if v==28{goto aA
}
ax= *_i32(a,uint32(v+(l1+243964)))
if ax== -1{I=d
J=e
goto s
}
F= *_i32(a,uint32(l1+244140+ax<<2))
if F==0{I=d
J=e
goto s
}
G= *_i32(a,uint32(F)+uint32(_consts[270]))
if e<G{goto aB
}
ay=G
aC:if G== -1{goto aD
}
az=ay
aE:H= *_i32(a,uint32(F)+uint32(_consts[271]))
if d<H{goto aF
}
aA=H
aG:if H== -1{goto aH
}
aB=aA
aI:I=aB
J=az
s:d=I
e=J
v=v+4
goto az
O:switch n{case 0:goto aJ
case 1:goto aK
case 2:default:P=aG
goto o
}
bN= *_i32(a,uint32(l0)+48)
bO= *_i32(a,uint32(l0)+36)
bP= *_i32(a,uint32(c)+48)
bQ= *_i32(a,uint32(c)+36)
bR= *_i32(a,uint32(l0)+20)
bS= *_i32(a,uint32(l0)+28)
cn=Fn28588(m,bN,bO,bP,bQ,bR,bS)
a=m.M
j=cn
goto d
aK:bH= *_i32(a,uint32(l0)+44)
bI= *_i32(a,uint32(l0)+36)
bJ= *_i32(a,uint32(c)+44)
bK= *_i32(a,uint32(c)+36)
bL= *_i32(a,uint32(l0)+20)
bM= *_i32(a,uint32(l0)+28)
cm=Fn28588(m,bH,bI,bJ,bK,bL,bM)
a=m.M
j=cm
goto d
aJ:cl=Fn28590(m,l0,c)
a=m.M
j=cl
goto d
R:bZ= *_i32(a,uint32(l0)+48)
b0= *_i32(a,uint32(l0)+36)
b1= *_i32(a,uint32(c)+48)
b2= *_i32(a,uint32(c)+36)
b3= *_i32(a,uint32(l0)+20)
b4= *_i32(a,uint32(l0)+28)
cq=Fn28580(m,bZ,b0,b1,b2,b3,b4)
a=m.M
P=cq
goto o
Q:bT= *_i32(a,uint32(l0)+44)
bU= *_i32(a,uint32(l0)+36)
bV= *_i32(a,uint32(c)+44)
bW= *_i32(a,uint32(c)+36)
bX= *_i32(a,uint32(l0)+20)
bY= *_i32(a,uint32(l0)+28)
cp=Fn28580(m,bT,bU,bV,bW,bX,bY)
a=m.M
j=cp
goto d
P:co=Fn28581(m,l0,c)
a=m.M
j=co
goto d
av:aq=0
b6=Fn29467(m,l0,l1,o,b- -64,aq,aq,b)
a=m.M
b7=m.ExcPending
if b7!=0{goto c
}
*_i32(a,uint32(l1)+uint32(_consts[252]))=b6
ar=Fn29467(m,l0,l1,o,b- -64,0,1,b)
a=m.M
b8=m.ExcPending
if b8!=0{goto c
}
*_i32(a,uint32(l1)+uint32(_consts[263]))=ar
as=ar
goto aw
ax:b9= *_i32(a,uint32(l1)+uint32(_consts[261]))
u=as
E=b9
goto ay
g:aD= *_i32(a,uint32(l1)+uint32(_consts[160]))
*_i32(a,uint32(aD)+uint32(_consts[271]))=w
cg= *_i32(a,uint32(l1)+uint32(_consts[263]))
*_i32(a,uint32(aD)+uint32(_consts[270]))=cg
goto a
t:w=0
goto g
u: *_i64(a,uint32(l1)+uint32(_consts[252]))=0
goto t
b:if h==0{goto t
}
if u==0{w=h
goto g
}
cf= *_i32(a,uint32(l1)+uint32(_consts[251]))
if cf<=0{w=h
goto g
}
K=1
L=b+32
N=b
O=B
aL:if O!=0{goto aM
}
if K&1==0{w=h
goto g
}
goto u
aA:aw= *_i32(a,uint32(l1)+uint32(_consts[272]))
if uint32(aw)<=1{goto b
}
if 3<uint32(aw){goto aN
}
p=8
aO:if p<=h{goto b
}
if p<=u{goto b
}
if p<=au{goto b
}
if p<=E{goto b
}
if d!=0{goto b
}
if e==0{goto u
}
goto b
aN:p=16
goto aO
aB:ay=e
goto aC
aD:az=e
goto aE
aF:aA=d
goto aG
aH:aB=d
goto aI
aM:aH= *_i64(a,uint32(L))
cr= *_i64(a,uint32(N))
aC=8
K=K&base.F64_lt(base.F64_div(base.F64_mul(base.F64_convert_i64_s(aH-cr),float64(100)),base.F64_convert_i64_s(aH)),float64(2))
L=L+aC
N=N+aC
O=O-1
goto aL
}
func Fn29940(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var bR,c,b,bS,bT,bU,bV,N,aG,aH,aI,n,o,O,aJ,aK int32
var aL,f,aM,g,aN,aO,P,aP,Q,R,aQ,aR,aS,aT,S,T int32
var aU,aV,aW,p,aX,aY,U,V,bW,aZ,a0,q,h,a1,W,a2 int32
var X,a3,a4,a5,Y,r,Z,a6,a7,s,bX,aa,bY,bZ,b0,a8 int32
var ab,a9,b1,ac,ba,bb,ad,t,ae,bc,af,b2,bd,be,bf,d int32
var u,v,bg,w,ag,ah,b3,b4,b5,b6,bh,ai,bi,x,bj,i int32
var aj,b7,b8,b9,ca,bk,bl,bm,ak,bn,e,bo,bp,bq,al,am int32
var y,j,an,z,ao,ap,aq,br,ar,as,bs,A,B,bt,k,cb int32
var at,C,cc,cd,au,D,bu,ce,av,bv,bw,E,aw,bx,by,cf int32
var bz,bA,cg,bB,bC,bD,ch,ci,F,G,ax,ay,az,bE,aA,aB int32
var bF,H,I,bG,l,cj,aC,J,ck,cl,aD,K,bH,cm,aE,bI int32
var bJ,L,aF,bK,bL,cn,bM,bN,co,bO,bP,bQ,cp,cq int32
_=bX
bR=m.G0
c=bR-16
m.G0=c
b= *_i32(a,uint32(l0)+8)
bS= *_i32(a,uint32(l0))
switch bS{case 0:goto e
case 1:goto f
case 2:goto g
case 3:goto h
default:}
a:m.G0=c+16
return
h:e= *_i32(a,uint32(l0)+4)
if l3!=l4{goto c
}
if e<=0{goto c
}
bo=l2-l1
bp=2
bq=1
al=int32(uint32(int32(int64(b)+int64(bq<<(uint(e)%32)))-bq)>>(uint(e)%32))*bo<<(uint(bp)%32)
am=l4+b*bo<<(uint(bp)%32)-al
if al!=0{goto i
}
j:y= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(l0)+8)
an= *_i32(a,uint32(l0)+4)
if an!=0{goto k
}
ch= *(*int32)(unsafe.Add(a,_consts[273]))
m.T0[ch].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,am,y,l4,l1,l2,j)
a=m.M
ci=m.ExcPending
if ci!=0{goto b
}
goto a
f:if l2<=l1{goto a
}
ba=0
bb=1
ad= *_i32(a,uint32(l0)+4)
t=bb<<(uint(ad)%32)
ae=b&(ba-t)
bc=b-ae
af=2
b2= *_i32(a,uint32(l0)+16)
bd=t-bb
be=int32(uint32(bd+b)>>(uint(ad)%32))
bf=l1
d=l3
u=l4
v=b2+be*(l1>>(uint(ad)%32))<<(uint(af)%32)
l:bg=0
*_u8(a,uint32(c)+14)=uint8(bg)
*_u16(a,uint32(c)+12)=uint16(bg)
if ae<=ba{goto m
}
w=0
ag=v
n:ah= *_i32(a,uint32(ag))
*_u8(a,uint32(c)+12)=uint8(ah)
b3=int32(uint32(ah)>>16)
*_u8(a,uint32(c)+14)=uint8(b3)
b4=int32(uint32(ah)>>8)
*_u8(a,uint32(c)+13)=uint8(b4)
b5= *(*int32)(unsafe.Add(a,_consts[274]))
m.T0[b5].(func(*base.Module,int32,int32,int32,int32))(m,c+12,d+w,t,u+w)
a=m.M
b6=m.ExcPending
if b6!=0{goto b
}
bh=ag+4
ai=w+t<<(uint(af)%32)
bi=d+ai
if uint32(bi)<uint32(d+ae<<(uint(af)%32)){w=ai
ag=bh
goto n
}
x=u+ai
bj=bh
i=bi
o:if uint32(d+b<<2)<=uint32(i){goto p
}
aj= *_i32(a,uint32(bj))
*_u8(a,uint32(c)+12)=uint8(aj)
b7=int32(uint32(aj)>>16)
*_u8(a,uint32(c)+14)=uint8(b7)
b8=int32(uint32(aj)>>8)
*_u8(a,uint32(c)+13)=uint8(b8)
b9= *(*int32)(unsafe.Add(a,_consts[274]))
m.T0[b9].(func(*base.Module,int32,int32,int32,int32))(m,c+12,i,bc,x)
a=m.M
ca=m.ExcPending
if ca!=0{goto b
}
bk=bc<<2
bl=x+bk
bm=bk+i
q:ak=bf+1
if ak&bd!=0{goto r
}
bn=be
s:if ak!=l2{bf=ak
d=bm
u=bl
v=v+bn<<2
goto l
}
goto a
e:if l1!=0{goto t
}
bV= *_i32(a,uint32(l3))
N=bV-16777216
*_i32(a,uint32(l4))=N
if b<2{goto d
}
if b!=2{goto u
}
R=N
aQ=0
v:aR=aQ<<2
aS=4
aT= *_i32(a,uint32(l3+aS+aR))
S= -16711936
T=16711935
*_i32(a,uint32(aR+(l4+aS)))=(aT&S+R&S)&S|(aT&T+R&T)&T
d:aU=b<<2
aV=l3+aU
aW=l4+aU
p=1
w:if p<l2{goto x
}
y:b1= *_i32(a,uint32(l0)+12)
if l2==b1{goto a
}
ac=b<<2
if ac==0{goto a
}
base.MemoryCopy(m,l4-ac,l4+b*(l2+(l1^-1))<<2,ac)
goto a
g:bT= *(*int32)(unsafe.Add(a,_consts[275]))
m.T0[bT].(func(*base.Module,int32,int32,int32))(m,l3,b*(l2-l1),l4)
a=m.M
bU=m.ExcPending
if bU==0{goto a
}
b:return
t:aV=l3
aW=l4
p=l1
goto w
u:aG=1
aH=b-aG
aI=8
n=l4+aI
o=l3+aI
O=N
aJ=0
z:aK=4
aL= *_i32(a,uint32(o-aK))
f= -16711936
aM=(aL&f+O&f)&f
g=16711935
aN=(aL&g+O&g)&g
*_i32(a,uint32(n-aK))=aM|aN
aO= *_i32(a,uint32(o))
P=(aO&f+aM)&f|(aO&g+aN)&g
*_i32(a,uint32(n))=P
aP=8
Q=aJ+2
if aH&-2!=Q{n=n+aP
o=o+aP
O=P
aJ=Q
goto z
}
if aH&aG==0{goto d
}
R=P
aQ=Q
goto v
x:aX=0
aY=1
U= *_i32(a,uint32(l0)+4)
V=aY<<(uint(U)%32)
bW= *_i32(a,uint32(l0)+16)
aZ=V-aY
a0=int32(uint32(aZ+b)>>(uint(U)%32))
q=aV
h=aW
a1=p
W=bW+a0*(p>>(uint(U)%32))<<2
A:a2= *_i32(a,uint32(q))
X= -16711936
a3=2
a4=(aX-b)<<(uint(a3)%32)
a5= *_i32(a,uint32(h+a4))
Y=16711935
*_i32(a,uint32(h))=(a2&X+a5&X)&X|(a2&Y+a5&Y)&Y
if a3<=b{goto B
}
C:a8=b<<2
ab=a1+1
if ab&aZ!=0{goto D
}
a9=a0
E:if l2!=ab{q=q+a8
h=h+a8
a1=ab
W=W+a9<<2
goto A
}
goto y
B:r=1
Z=W
F:a6=r<<2
a7=a6+h
s=int32(int64(r&(aX-V))+int64(V))
bX=base.B2i32(s<b)
if s<b{goto G
}
aa=b
H:bY= *_i32(a,uint32(Z))
bZ= *_i32(a,uint32(int32(uint32(bY)>>6)&60)+uint32(_consts[276]))
m.T0[bZ].(func(*base.Module,int32,int32,int32,int32))(m,q+a6,a7+a4,aa-r,a7)
a=m.M
b0=m.ExcPending
if b0!=0{goto b
}
if s<b{r=aa
Z=Z+4
goto F
}
goto C
G:aa=s
goto H
D:a9=0
goto E
m:x=u
bj=v
i=d
goto o
p:bl=x
bm=i
goto q
r:bn=0
goto s
c:F= *_i32(a,uint32(l0)+16)
if e!=0{goto I
}
cp= *(*int32)(unsafe.Add(a,_consts[273]))
m.T0[cp].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,l3,F,l4,l1,l2,b)
a=m.M
cq=m.ExcPending
if cq!=0{goto b
}
goto a
i:base.MemoryCopy(m,am,l4,al)
goto j
k:if l2<=l1{goto a
}
if j<=0{goto a
}
z= -1
ao=int32(base.Ui32(int32(8))>>(uint(an)%32))
ap=int32(int64(z<<(uint(ao)%32))^int64(z))
aq=int32(int64(z<<(uint(an)%32))^int64(z))
br=l1
ar=am
as=l4
J:bs=0
if j==1{goto K
}
A=ar
B=as
bt=bs
k=0
L:if k&aq!=0{goto M
}
cb=int32(*_u8(a,uint32(A)+1))
at=cb
C=A+4
N:cc= *_i32(a,uint32(y+at&ap<<2))
*_i32(a,uint32(B))=cc
if(k+1)&aq!=0{goto O
}
cd=int32(*_u8(a,uint32(C)+1))
au=cd
D=C+4
P:bu=2
ce= *_i32(a,uint32(y+au&ap<<(uint(bu)%32)))
*_i32(a,uint32(B+4))=ce
av=B+8
bv=int32(uint32(au)>>(uint(ao)%32))
bw=k+bu
if bw!=j&2147483646{A=D
B=av
bt=bv
k=bw
goto L
}
if j&1==0{bB=D
bC=av
goto Q
}
E=D
aw=av
bx=bv
by=k+2
R:if by&aq==0{goto S
}
bz=E
bA=bx
T:cg= *_i32(a,uint32(y+bA&ap<<2))
*_i32(a,uint32(aw))=cg
bB=bz
bC=aw+4
Q:bD=br+1
if bD!=l2{br=bD
ar=bB
as=bC
goto J
}
goto a
K:E=ar
aw=as
bx=bs
by=0
goto R
M:at=bt
C=A
goto N
O:au=int32(uint32(at)>>(uint(ao)%32))
D=C
goto P
S:cf=int32(*_u8(a,uint32(E)+1))
bz=E+4
bA=cf
goto T
I:if l2<=l1{goto a
}
if b<=0{goto a
}
G= -1
ax=int32(base.Ui32(int32(8))>>(uint(e)%32))
ay=int32(int64(G<<(uint(ax)%32))^int64(G))
az=int32(int64(G<<(uint(e)%32))^int64(G))
bE=l1
aA=l3
aB=l4
U:bF=0
if b==1{goto V
}
H=aA
I=aB
bG=bF
l=0
W:if l&az!=0{goto X
}
cj=int32(*_u8(a,uint32(H)+1))
aC=cj
J=H+4
Y:ck= *_i32(a,uint32(F+aC&ay<<2))
*_i32(a,uint32(I))=ck
if(l+1)&az!=0{goto Z
}
cl=int32(*_u8(a,uint32(J)+1))
aD=cl
K=J+4
aa:bH=2
cm= *_i32(a,uint32(F+aD&ay<<(uint(bH)%32)))
*_i32(a,uint32(I+4))=cm
aE=I+8
bI=int32(uint32(aD)>>(uint(ax)%32))
bJ=l+bH
if bJ!=b&2147483646{H=K
I=aE
bG=bI
l=bJ
goto W
}
if b&1==0{bO=K
bP=aE
goto ab
}
L=K
aF=aE
bK=bI
bL=l+2
ac:if bL&az==0{goto ad
}
bM=L
bN=bK
ae:co= *_i32(a,uint32(F+bN&ay<<2))
*_i32(a,uint32(aF))=co
bO=bM
bP=aF+4
ab:bQ=bE+1
if bQ!=l2{bE=bQ
aA=bO
aB=bP
goto U
}
goto a
V:L=aA
aF=aB
bK=bF
bL=0
goto ac
X:aC=bG
J=H
goto Y
Z:aD=int32(uint32(aC)>>(uint(ax)%32))
K=J
goto aa
ad:cn=int32(*_u8(a,uint32(L)+1))
bM=L+4
bN=cn
goto ae
}
func Fn30721(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,aU,aV,aW,g,aX,G,aY,aZ,a0,a1,H,a2,a3,a4,I int32
var t,o,J,a5,a6,a7,a8,i,u,a9,ba,bb,bc,K,L,bd int32
var be,N,bf,bg,O,p,bh,k,v,bi,q,P,w,Q,bj,x int32
var bk,y,bl,bm,R,z,bn,S,bo,bp,d,T,bq,br,U,bs int32
var bt,V,bu,bv,W,bw,bx,X,by,bz,Y,bA,bB,Z,bC,bD int32
var aa,bE,bF,ab,bG,bH,ac,bI,bJ,ad,bK,bL,ae,bM,bN,af int32
var bO,bP,ag,bQ,bR,ah,bS,bT,b,c,ai,bU,aj,ak,bV,A int32
var al,B,am,bW,bX,an,ao,ap,C,aq,bY,ar,bZ,as,at,r int32
var b0,au,av,b1,b2,l,n,D,b3,b4,aw,b5,b6,b7,b8,b9 int32
var ca,cb,cc,ax,e,cd,ce,ay,cf,cg,az,ch,ci,aA,cj,ck int32
var aB,cl,cm,aC,cn,co,aD,cp,cq,aE,cr,cs,aF,ct,cu,aG int32
var cv,cw,aH,cx,cy,aI,cz,cA,aJ,cB,cC,aK,cD,cE,h,f int32
var E,aL,cF,cG,aM,aN,aO,s,cH,aP,aQ,aR,cI,aS,cJ,cK int32
var aT,cL int32
var j int64
F=0
aU=m.G0
aV=m.G4
if aU-aV<65536{goto j
}
aW=m.G0
m.G0=aW-32
g= *_i32(a,uint32(l0)+444)
aX= *_i32(a,uint32(l0)+276)
if aX!=0{goto k
}
l:bf= *_i32(a,uint32(g)+28)
if bf== -1{goto e
}
bg= *_i32(a,uint32(l0)+356)
if bg<=0{goto e
}
O=g+32
p=F
m:if l1!=0{goto n
}
k=0
o:v=2
bi= *_i32(a,uint32(l0+360+p<<(uint(v)%32)))
q=bi<<(uint(v)%32)
P= *_i32(a,uint32(l0+332+q))
w= *_i32(a,uint32(P)+20)
Q=g+68+w<<(uint(v)%32)
bj= *_i32(a,uint32(Q))
x=q+(g+48)
bk= *_i32(a,uint32(x))
y=bj+bk
bl=Fn30722(m,l0,y)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{goto p
}
R=0
z=Fn30722(m,l0,y+1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
S=y+z+2
bo=Fn30722(m,l0,S)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo==0{b=R
c=S
goto b
}
d= *_i32(a,uint32(Q))
T=d+20
bq=Fn30722(m,l0,T)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq==0{goto q
}
U=d+21
bs=Fn30722(m,l0,U)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{goto r
}
V=d+22
bu=Fn30722(m,l0,V)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu==0{goto s
}
W=d+23
bw=Fn30722(m,l0,W)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw==0{goto t
}
X=d+24
by=Fn30722(m,l0,X)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by==0{goto u
}
Y=d+25
bA=Fn30722(m,l0,Y)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA==0{goto v
}
Z=d+26
bC=Fn30722(m,l0,Z)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC==0{goto w
}
aa=d+27
bE=Fn30722(m,l0,aa)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE==0{goto x
}
ab=d+28
bG=Fn30722(m,l0,ab)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{goto y
}
ac=d+29
bI=Fn30722(m,l0,ac)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI==0{goto z
}
ad=d+30
bK=Fn30722(m,l0,ad)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK==0{goto A
}
ae=d+31
bM=Fn30722(m,l0,ae)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM==0{goto B
}
af=d+32
bO=Fn30722(m,l0,af)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO==0{goto C
}
ag=d+33
bQ=Fn30722(m,l0,ag)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ==0{goto D
}
ah=d+34
bS=Fn30722(m,l0,ah)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS!=0{goto d
}
b=16384
c=ah
b:ai=1
bU=int32(*_u8(a,uint32(w+(l0+228))))
if b<ai<<(uint(bU)%32)>>(uint(ai)%32){A=R
goto f
}
aj=z<<2
ak=1
bV=int32(*_u8(a,uint32(w+(l0+244))))
if ak<<(uint(bV)%32)>>(uint(ak)%32)<b{goto E
}
A=aj+4
f: *_i32(a,uint32(x))=A
al=int32(uint32(b)>>1)
if al!=0{goto F
}
C=b
G:aq=q+O
bY= *_i32(a,uint32(aq))
if z!=0{goto H
}
ar=C+1
I: *_i32(a,uint32(aq))=(bY+ar)&65535
J:if k!=0{goto K
}
L:as= *_i32(a,uint32(P)+24)
at=g+132+as<<2
r=1
M:b0= *_i32(a,uint32(at))
au=3
av=b0+r*au
b1=Fn30722(m,l0,av-au)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1==0{goto N
}
O:aR=p+1
cI= *_i32(a,uint32(l0)+356)
if aR<cI{p=aR
goto m
}
e:aT=1
P:cL=m.G0
m.G0=cL+32
return aT
j:base.Wasm_trap_unreachable()
for{}
k:G= *_i32(a,uint32(g)+64)
if G!=0{goto Q
}
aY= *_i32(a,uint32(l0)+440)
aZ= *_i32(a,uint32(aY)+8)
a0=m.T0[aZ].(func(*base.Module,int32)int32)(m,l0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{goto R
}
S:a4= *_i32(a,uint32(l0)+328)
if 0<a4{goto T
}
U: *_i32(a,uint32(g)+28)= -16
*_i64(a,uint32(g)+20)=0
be= *_i32(a,uint32(l0)+276)
N=be
V: *_i32(a,uint32(g)+64)=N-1
goto l
Q:N=G
goto V
a:return 0
R:H= *_i32(a,uint32(l0))
*_i32(a,uint32(H)+20)=24
a2= *_i32(a,uint32(H))
m.T0[a2].(func(*base.Module,int32))(m,l0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto S
T:I=F
t=l0+332
o=g+48
W:J= *_i32(a,uint32(t))
a5= *_i32(a,uint32(l0)+220)
if a5!=0{goto X
}
Y:a8= *_i32(a,uint32(J)+20)
i= *_i32(a,uint32(g+68+a8<<2))
j=0
*_i64(a,uint32(i)+56)=j
*_i64(a,uint32(i)+48)=j
*_i64(a,uint32(i)+40)=j
*_i64(a,uint32(i)+32)=j
*_i64(a,uint32(i)+24)=j
*_i64(a,uint32(i)+16)=j
*_i64(a,uint32(i)+8)=j
*_i64(a,uint32(i))=j
u=0
*_i32(a,uint32(o))=u
*_i32(a,uint32(o-16))=u
a9= *_i32(a,uint32(l0)+220)
if a9==u{goto g
}
ba= *_i32(a,uint32(l0)+400)
if ba==0{goto h
}
g:bb= *_i32(a,uint32(J)+24)
bc= *_i32(a,uint32(g+132+bb<<2))
base.MemoryFill(m,bc,int32(0),int32(256))
h:K=4
L=I+1
bd= *_i32(a,uint32(l0)+328)
if L<bd{I=L
t=t+K
o=o+K
goto W
}
goto U
X:a6= *_i32(a,uint32(l0)+400)
if a6!=0{goto g
}
a7= *_i32(a,uint32(l0)+408)
if a7!=0{goto h
}
goto Y
d:aS= *_i32(a,uint32(l0))
*_i32(a,uint32(aS)+20)=126
cJ= *_i32(a,uint32(aS)+4)
m.T0[cJ].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
*_i32(a,uint32(g)+28)= -1
aT=1
goto P
n:bh= *_i32(a,uint32(l1+p<<2))
k=bh
goto o
p: *_i32(a,uint32(x))=0
goto J
q:b=1
c=T
goto b
r:b=2
c=U
goto b
s:b=4
c=V
goto b
t:b=8
c=W
goto b
u:b=16
c=X
goto b
v:b=32
c=Y
goto b
w:b=64
c=Z
goto b
x:b=128
c=aa
goto b
y:b=256
c=ab
goto b
z:b=512
c=ac
goto b
A:b=1024
c=ad
goto b
B:b=2048
c=ae
goto b
C:b=4096
c=af
goto b
D:b=8192
c=ag
goto b
E:A=aj+12
goto f
F:B=al
am=b
Z:bW=Fn30722(m,l0,c+14)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW!=0{goto aa
}
an=0
ab:ao=an|am
ap=int32(uint32(B)>>1)
if ap!=0{B=ap
am=ao
goto Z
}
C=ao
goto G
aa:an=B
goto ab
H:ar=C^ -1
goto I
K:bZ= *_i32(a,uint32(q+O))
*_u16(a,uint32(k))=uint16(bZ)
goto L
N:l=av-1
n=r
D=r<<2+25722816
ac:b3=Fn30722(m,l0,l-1)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3==0{goto ad
}
b5=Fn30722(m,l0,g+196)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7=Fn30722(m,l0,l)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7==0{goto ae
}
b9=Fn30722(m,l0,l)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9==0{goto af
}
cb= *_i32(a,uint32(at))
cc=int32(*_u8(a,uint32(l0+260+as)))
if cc<n{goto ag
}
ax=189
ah:e=cb+ax
cd=Fn30722(m,l0,e)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd==0{h=e
f=2
goto c
}
ay=e+1
cf=Fn30722(m,l0,ay)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf==0{goto ai
}
az=e+2
ch=Fn30722(m,l0,az)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ch==0{goto aj
}
aA=e+3
cj=Fn30722(m,l0,aA)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if cj==0{goto ak
}
aB=e+4
cl=Fn30722(m,l0,aB)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if cl==0{goto al
}
aC=e+5
cn=Fn30722(m,l0,aC)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if cn==0{goto am
}
aD=e+6
cp=Fn30722(m,l0,aD)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if cp==0{goto an
}
aE=e+7
cr=Fn30722(m,l0,aE)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if cr==0{goto ao
}
aF=e+8
ct=Fn30722(m,l0,aF)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if ct==0{goto ap
}
aG=e+9
cv=Fn30722(m,l0,aG)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if cv==0{goto aq
}
aH=e+10
cx=Fn30722(m,l0,aH)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx==0{goto ar
}
aI=e+11
cz=Fn30722(m,l0,aI)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if cz==0{goto as
}
aJ=e+12
cB=Fn30722(m,l0,aJ)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if cB==0{goto at
}
aK=e+13
cD=Fn30722(m,l0,aK)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD!=0{goto d
}
h=aK
f=16384
c:E=int32(uint32(f)>>1)
aL=f
au:cF=Fn30722(m,l0,h+14)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if cF!=0{goto av
}
aM=0
aw:aN=aM|aL
aO=int32(uint32(E)>>1)
if aO!=0{E=aO
aL=aN
goto au
}
s=aN
i:if k!=0{goto ax
}
ay:if n<63{r=n+1
goto M
}
goto O
ad:aw=n+1
if aw!=64{l=l+3
n=aw
D=D+4
goto ac
}
goto d
ae:s=0
goto i
af:s=1
goto i
ag:ax=217
goto ah
ai:h=ay
f=4
goto c
aj:h=az
f=8
goto c
ak:h=aA
f=16
goto c
al:h=aB
f=32
goto c
am:h=aC
f=64
goto c
an:h=aD
f=128
goto c
ao:h=aE
f=256
goto c
ap:h=aF
f=512
goto c
aq:h=aG
f=1024
goto c
ar:h=aH
f=2048
goto c
as:h=aI
f=4096
goto c
at:h=aJ
f=8192
goto c
av:aM=E
goto aw
ax:cH= *_i32(a,uint32(D))
aP=1
if b5!=0{goto az
}
aQ=s+aP
aA: *_u16(a,uint32(k+cH<<(uint(aP)%32)))=uint16(aQ)
goto ay
az:aQ=s^ -1
goto aA
}
func Fn31361(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ck,gn,cl,cm,gp,cn,aD,gq,bw,gr,gs,co,cp,cq,cr,ad int32
var cs,H,aE,I,ct,gt,gu,cu,bx,cv,aF,cw,J,cx,aG,K int32
var gv,cy,cz,cA,cB,by,cC,cD,ae,bz,cE,cF,gw,cG,cH,gx int32
var cI,aH,gy,bA,gz,gA,cJ,cK,cL,cM,af,cN,L,aI,N,cO int32
var gB,gC,cP,bB,cQ,aJ,cR,O,cS,aK,P,gD,cT,cU,cV,cW int32
var bC,cX,cY,ag,bD,cZ,c0,e,C,c1,aL,f,c2,aM,c3,c4 int32
var v,Q,c5,c6,w,c7,c8,c9,gE,gF,gG,da,gH,ah,db,dc int32
var gI,gJ,aN,dd,aO,de,aP,df,b,gK,bE,dg,dh,bF,di,dj int32
var aQ,aR,ai,dk,dl,dm,dn,do,dp,aS,dq,dr,ds,aT,gL,aj int32
var gM,bG,dt,aU,bH,du,dv,dw,dx,dy,dz,dA,ak,dB,dC,dD int32
var dE,dF,q,dG,dH,i,dI,dJ,dK,gN,gO,dL,al,dM,aV,g int32
var D,E,am,R,A,an,bI,h,dN,gP,gQ,dO,gR,dP,gS,gT int32
var aW,dQ,aX,dR,aY,dS,c,gU,bJ,dT,dU,bK,dV,dW,aZ,a0 int32
var ao,dX,dY,dZ,d0,d1,d2,a1,d3,d4,d5,a2,gV,ap,gW,bL int32
var d6,a3,bM,d7,d8,d9,ea,eb,ec,ed,aq,ee,ef,eg,eh,ei int32
var r,ej,ek,j,el,em,en,gX,gY,eo,gZ,g0,a4,ep,a5,eq int32
var a6,er,d,g1,bN,es,et,bO,eu,ev,a7,a8,ar,ew,ex,ey int32
var ez,eA,eB,a9,eC,eD,eE,ba,g2,as,g3,bP,eF,bb,bQ,eG int32
var eH,eI,eJ,eK,eL,eM,at,eN,eO,eP,eQ,eR,s,eS,eT,k int32
var eU,eV,eW,g4,g5,eX,eY,o,g6,bR,g7,g8,t,au,av,g9 int32
var S,ha,bS,bT,x,T,bc,l,eZ,e0,bU,e1,e2,bd,e3,e4 int32
var be,e5,e6,e7,e8,bf,e9,bV,fa,fb,fc,bW,bX,fd,hb,fe int32
var ff,y,hc,bY,hd,he,fg,fh,u,aw,ax,hf,U,hg,bZ,b0 int32
var z,V,bg,n,fi,fj,b1,fk,fl,bh,fm,fn,bi,fo,fp,fq int32
var fr,bj,fs,b2,ft,fu,fv,fw,b3,fx,hh,fy,fz,fA,hi,fB int32
var hj,hk,hl,hm,F,W,X,Y,Z,fC,b4,ay,fD,b5,fE,fF int32
var az,hn,bk,ho,G,aA,hp,hq,hr,hs,ht,hu,fG,hv,b6,hw int32
var hx,hy,fH,hz,hA,hB,aa,bl,fI,fJ,b7,fK,hC,hD,hE,hF int32
var bm,fL,B,b8,hG,p,hH,hI,ab,b9,hJ,hK,hL,hM,hN,hO int32
var hP,fM,fN,hQ,hR,fO,ca,hS,fP,cb,bn,bo,hT,cc,cd,fQ int32
var ce,fR,fS,bp,fT,fU,cf,fV,cg,ch,fW,fX,ac,bq,br,hU int32
var hV,fY,aB,hW,hX,fZ,hY,hZ,bs,h0,f0,aC,h1,h2,f1,h3 int32
var f2,f3,f4,f5,h4,h5,ci,bt,cj,f6,f7,f8,f9,ga,gb,bu int32
var gc,gd,ge,gf,gg,gh,gi,bv,gj,gk,gl,gm,h6,h7 int64
_,_,_,_,_,_,_,_,_,_,_=gv,gD,gL,gM,gV,gW,g2,g3,hb,hh,hT
ck=Fn31362(m,l1,l2)
a=m.M
gn=m.ExcPending
if gn!=0{goto h
}
if ck!=0{bu=ck
goto i
}
cl= *_i32(a,uint32(l1)+2748)
if cl&1!=0{goto P
}
cm=Fn31363(m,l1,0)
a=m.M
gp=m.ExcPending
if gp!=0{goto h
}
if cm!=0{bu=cm
goto i
}
cn=l1+52
aD= *_i32(a,uint32(l1+0)+72)
if aD!=0{goto Q
}
bw=0
R:gc=int64(*_i32(a,uint32(l3+0)+48))
gr= *_i32(a,uint32(l3)+44)
gs=base.I32_div_u_s(gr,int32(40))
if uint32(aD)<uint32(bw){goto S
}
T:gw= *_i32(a,uint32(l1)+2748)
cG=gw
U:if cG&2==0{goto V
}
W:e=0
C=1
X:c1= *_i32(a,uint32(l1)+2748)
if C!=0{goto Y
}
if c1&2!=0{goto Z
}
aa:aL=l1+52+e*1348
f= *_i32(a,uint32(aL)+20)
if f==0{goto ab
}
c2= *_i32(a,uint32(aL)+12)
aM=f+c2*44
if c2!=0{goto ac
}
c3=aM
ad:c4=0
b4=c4
ay=c3
fD=c4
ae:if C==0{goto f
}
b5=ay-f
if b5==264{goto af
}
if b5!=528{goto f
}
fE=220
fF=396
az=f+44
ag:hn= *_i32(a,uint32(az)+24)
if hn!=az+44{goto f
}
bk=fE+f
ho= *_i32(a,uint32(bk)+24)
if ho!=bk+44{goto f
}
G=fF+f
aA= *_i32(a,uint32(G)+24)
if aA!=G+44{goto f
}
hp= *_i32(a,uint32(bk)+4)
hq= *_i32(a,uint32(az)+4)
hr= *_i32(a,uint32(G)+4)
if 14<uint32(hp<<1-(hq+hr)+7){goto f
}
hs= *_i32(a,uint32(G)+8)
ht= *_i32(a,uint32(bk)+8)
hu= *_i32(a,uint32(az)+8)
fG=ht<<1-hu
*_i32(a,uint32(G)+8)=fG
hv= *_i32(a,uint32(aA)+8)
b6=hs-fG
*_i32(a,uint32(aA)+8)=hv-b6
if b5==528{goto ah
}
ai:hy=int32(*_u8(a,uint32(G)+12))
fH=4
hz=hy|fH
*_u8(a,uint32(G)+12)=uint8(hz)
hA=int32(*_u8(a,uint32(aA)+12))
hB=hA|fH
*_u8(a,uint32(aA)+12)=uint8(hB)
f:if base.B2i32(b4==0)|(fD^1)!=0{goto l
}
aa=f
bl=b4
aj:fI=aa+12
fJ=int32(*_u8(a,uint32(fI)))
if fJ&4!=0{bm=bl
goto m
}
b7= *_i32(a,uint32(aa+28))
if b7==0{bm=bl
goto m
}
fK=4
hC=fJ|fK
*_u8(a,uint32(fI))=uint8(hC)
hD= *_i32(a,uint32(aa+fK))
hE= *_i32(a,uint32(b7)+8)
hF= *_i32(a,uint32(b7)+4)
*_i32(a,uint32(aa+8))=hD+hE-hF
bm=bl-1
m:fL=aa+44
if uint32(fL)<uint32(ay){aa=fL
bl=bm
goto aj
}
if bm==0{goto l
}
B=f
b8=f-44
ak:hG=int32(*_u8(a,uint32(B)+12))
if hG&4!=0{goto n
}
p=b8
al:hH=base.B2i32(uint32(p)<uint32(f))
if hH==0{goto am
}
an:ab=B
ao:b9=ab+44
if uint32(ay)<=uint32(b9){goto ap
}
hJ=int32(*_u8(a,uint32(ab+56)))
if hJ&4==0{ab=b9
goto ao
}
if uint32(f)<=uint32(p){goto aq
}
hK= *_i32(a,uint32(B)+4)
hL= *_i32(a,uint32(ab+52))
hM= *_i32(a,uint32(ab+48))
bp=hK+hL-hM
j: *_i32(a,uint32(B)+8)=bp
n:fT=44
fU=B+fT
if uint32(fU)<uint32(ay){B=fU
b8=b8+fT
goto ak
}
l:cf= *_i32(a,uint32(aL)+20)
if cf==0{goto o
}
fV= *_i32(a,uint32(aL)+12)
if fV==0{goto o
}
if C!=0{goto ar
}
cg=8
as:if C!=0{goto at
}
ch=20
au:fW= *_i32(a,uint32(l1)+2752)
if C!=0{goto av
}
fX=int32(uint32(fW&2)>>1)
aw:ac=cf
ax:bq= *_i32(a,uint32(ac)+36)
if fX&1!=0{goto ay
}
hY= *_i32(a,uint32(ac)+8)
hZ= *_i32(a,uint32(ac)+4)
bs=bq
az:h0= *_i32(a,uint32(bs)+40)
f0=bs+36
aA:aC= *_i32(a,uint32(f0))
h1=int32(*_u16(a,uint32(aC)))
h2=h1|cg
*_u16(a,uint32(aC))=uint16(h2)
f1=aC+ch
h3= *_i32(a,uint32(f1))
*_i32(a,uint32(f1))=hY-hZ+h3
if aC!=h0{f0=aC+32
goto aA
}
f2= *_i32(a,uint32(bs)+16)
if f2!=bq{bs=f2
goto az
}
aB:f3=ac+44
if uint32(f3)<uint32(cf+fV*44){ac=f3
goto ax
}
o:Fn31367(m,l1,e)
a=m.M
Fn31368(m,l1,e)
a=m.M
aC:if C!=0{e=1
C=0
goto X
}
Z:f4= *_i32(a,uint32(l1)+24)
if f4<=0{goto aD
}
f5= *_i32(a,uint32(l1)+28)
h4= *_i32(a,uint32(l2)+4)
h5= *_i32(a,uint32(l2)+8)
ci=h4
bt=f5
cj=h5
aE:h7= *_i64(a,uint32(bt+16))
*_i64(a,uint32(ci))=h7
f6=0
f7=2
f8=int32(*_u16(a,uint32(bt)))
if f8&f7!=0{goto aF
}
f9=1
aG:if f8&1!=0{goto aH
}
ga=f9
aI: *_u8(a,uint32(cj))=uint8(ga)
gb=bt+40
if uint32(gb)<uint32(f5+f4*40){ci=ci+8
bt=gb
cj=cj+1
goto aE
}
bu=f6
i:return bu
h:return 0
P:cG=cl
goto U
Q:gq= *_i32(a,uint32(cn)+12)
bw=aD+gq*44
goto R
S:co=32
gd=base.I64_extend_i32_u(gs)*gc
cp=base.I32_wrap_i64(int64(uint64(gd+gd>>63+32768)>>16))
if co<=cp{goto aJ
}
cq=cp
aK:cr= *_i32(a,uint32(l3+48)+216)
ad=aD
aL:if cr==0{goto p
}
cs=cr
H=l3+268
aE=0
I=cq
aM:ct= *_i32(a,uint32(H+24))
if ct&1==0{ae=aE
bz=I
goto q
}
gt= *_i32(a,uint32(cn)+24)
gu=int32(*_i8(a,uint32(ad)+13))
if base.B2i32(ct&2==0)^base.B2i32(gt==gu)!=0{ae=aE
bz=I
goto q
}
cu=H+12
bx=int32(*_i16(a,uint32(ad)))
cv= *_i32(a,uint32(H))
aF=bx-cv
cw=31
J=aF>>(uint(cw)%32)
cx= *_i32(a,uint32(cu))
aG=bx-cx
K=aG>>(uint(cw)%32)
gv=base.B2i32(uint32(aG^K-K)<uint32(aF^J-J))
if uint32(aG^K-K)<uint32(aF^J-J){goto aN
}
cy=H
aO:if uint32(aG^K-K)<uint32(aF^J-J){goto aP
}
cz=cv
aQ:cA=bx-cz
cB=cA>>31
ge=base.I64_extend_i32_u(cA^cB-cB)*gc
by=base.I32_wrap_i64(int64(uint64(ge+ge>>63+32768)>>16))
if by<I{goto aR
}
cC=aE
aS:if I<by{goto aT
}
cD=by
aU:ae=cC
bz=cD
q:cE=cs-1
if cE!=0{cs=cE
H=H+28
aE=ae
I=bz
goto aM
}
if ae==0{goto p
}
*_i32(a,uint32(ad)+20)=ae
p:cF=ad+44
if uint32(cF)<uint32(bw){ad=cF
goto aL
}
goto T
aJ:cq=co
goto aK
aN:cy=cu
goto aO
aP:cz=cx
goto aQ
aR:cC=cy
goto aS
aT:cD=I
goto aU
V:cH=Fn31363(m,l1,1)
a=m.M
gx=m.ExcPending
if gx!=0{goto h
}
if cH!=0{bu=cH
goto i
}
cI=l1+1400
aH= *_i32(a,uint32(l1+1348)+72)
if aH!=0{goto aV
}
bA=0
aW:gf=int64(*_i32(a,uint32(l3+452)+48))
gz= *_i32(a,uint32(l3)+44)
gA=base.I32_div_u_s(gz,int32(40))
if uint32(aH)<uint32(bA){goto aX
}
aY:goto W
aV:gy= *_i32(a,uint32(cI)+12)
bA=aH+gy*44
goto aW
aX:cJ=32
gg=base.I64_extend_i32_u(gA)*gf
cK=base.I32_wrap_i64(int64(uint64(gg+gg>>63+32768)>>16))
if cJ<=cK{goto aZ
}
cL=cK
a0:cM= *_i32(a,uint32(l3+500)+216)
af=aH
a1:if cM==0{goto r
}
cN=cM
L=l3+720
aI=0
N=cL
a2:cO= *_i32(a,uint32(L+24))
if cO&1==0{ag=aI
bD=N
goto s
}
gB= *_i32(a,uint32(cI)+24)
gC=int32(*_i8(a,uint32(af)+13))
if base.B2i32(cO&2==0)^base.B2i32(gB==gC)!=0{ag=aI
bD=N
goto s
}
cP=L+12
bB=int32(*_i16(a,uint32(af)))
cQ= *_i32(a,uint32(L))
aJ=bB-cQ
cR=31
O=aJ>>(uint(cR)%32)
cS= *_i32(a,uint32(cP))
aK=bB-cS
P=aK>>(uint(cR)%32)
gD=base.B2i32(uint32(aK^P-P)<uint32(aJ^O-O))
if uint32(aK^P-P)<uint32(aJ^O-O){goto a3
}
cT=L
a4:if uint32(aK^P-P)<uint32(aJ^O-O){goto a5
}
cU=cQ
a6:cV=bB-cU
cW=cV>>31
gh=base.I64_extend_i32_u(cV^cW-cW)*gf
bC=base.I32_wrap_i64(int64(uint64(gh+gh>>63+32768)>>16))
if bC<N{goto a7
}
cX=aI
a8:if N<bC{goto a9
}
cY=bC
ba:ag=cX
bD=cY
s:cZ=cN-1
if cZ!=0{cN=cZ
L=L+28
aI=ag
N=bD
goto a2
}
if ag==0{goto r
}
*_i32(a,uint32(af)+20)=ag
r:c0=af+44
if uint32(c0)<uint32(bA){af=c0
goto a1
}
goto aY
aZ:cL=cJ
goto a0
a3:cT=cP
goto a4
a5:cU=cS
goto a6
a7:cX=cT
goto a8
a9:cY=N
goto ba
Y:if c1&1==0{goto aa
}
goto aC
ac:v=f
Q=0
bb:c5=v+12
c6=int32(*_u8(a,uint32(c5)))
if c6&4!=0{al=Q
goto k
}
w= *_i32(a,uint32(v+24))
c7= *_i32(a,uint32(v+20))
if c7==0{goto bc
}
gG=c6|4
*_u8(a,uint32(c5))=uint8(gG)
da= *_i32(a,uint32(c7)+8)
*_i32(a,uint32(v+8))=da
if w==0{goto t
}
gH= *_i32(a,uint32(w)+20)
if gH!=0{goto t
}
ah=w
db=v
dc=da
bd:gI= *_i32(a,uint32(ah)+4)
gJ= *_i32(a,uint32(db)+4)
aN=gI-gJ
dd=0
aO= *_i32(a,uint32(l1)+2752)
if aO&4!=0{goto be
}
dK=aN
bf:gN=int32(*_u8(a,uint32(ah)+12))
gO=gN|4
*_u8(a,uint32(ah)+12)=uint8(gO)
*_i32(a,uint32(ah)+8)=dK+dc
t:if Q!=0{goto bg
}
dL=v
bh:al=dL
k:dM=v+44
if uint32(dM)<uint32(aM){v=dM
Q=al
goto bb
}
aV=0
g=f
D=aV
E=al
am=aV
R=aV
A=aV
bi:an=g+12
bI=int32(*_u8(a,uint32(an)))
if bI&4!=0{F=D
W=E
X=am
Y=R
Z=A
goto g
}
h= *_i32(a,uint32(g+24))
if h==0{goto bj
}
if am&255==0{goto u
}
dN=R- -64
gP= *_i32(a,uint32(g+8))
if dN<=gP{goto bk
}
bl:dO=1
F=D+dO
W=E
X=dO
Y=R
Z=A
g:fC=g+44
if uint32(fC)<uint32(aM){g=fC
D=F
E=W
am=X
R=Y
A=Z
goto bi
}
b4=F
ay=aM
fD=1
goto ae
ab:c3=0
goto ad
bc:if w==0{al=Q
goto k
}
c8= *_i32(a,uint32(w)+20)
if c8==0{al=Q
goto k
}
c9= *_i32(a,uint32(c8)+8)
*_i32(a,uint32(w)+8)=c9
gE=int32(*_u8(a,uint32(w)+12))
gF=gE|4
*_u8(a,uint32(w)+12)=uint8(gF)
ah=v
db=w
dc=c9
goto bd
be:de= *_i32(a,uint32(l1)+2756)
aP=de+e*452+48
df=aN>>31
b=aN^df-df
if e!=0{goto bm
}
if aO&1!=0{goto v
}
bn:gK= *_i32(a,uint32(aP)+8)
if gK==0{goto w
}
bE= *_i32(a,uint32(aP)+16)
if 78<uint32(b-bE+39){goto w
}
dg=48
if bE<=dg{goto bo
}
dh=bE
bp:i=dh
a:dI=0
if aN<dI{goto bq
}
dJ=i
br:dK=dJ
goto bf
v:aQ= *_i32(a,uint32(aP)+8)
if aQ!=0{goto bs
}
dC=(b+32)&2147483584
dD=b
bt:if b<dC|48{goto bu
}
dE=b
bv:q=dE
bw:if e!=0{goto bx
}
if aO&8!=0{goto by
}
if q<=47{goto bz
}
if uint32(q)<=127{goto bA
}
i=(q+32)&2147483584
goto a
bm:if aO&2==0{goto bn
}
goto v
w:if uint32(b)<=53{goto bB
}
if 191<uint32(b){i=b
goto a
}
bF=b&63
if uint32(bF)<10{i=b
goto a
}
di=b&192
if uint32(bF)<=21{goto bC
}
if uint32(bF-42)<12{goto bD
}
dj=b
bE:i=dj
goto a
bo:dh=dg
goto bp
bB:i=int32(uint32(54-b)>>1)+b
goto a
bC:i=di|10
goto a
bD:dj=di|54
goto bE
bF:if dB-48<b{goto bG
}
dF=b
bH:q=dF
goto bw
x:dB=(ak+32)& -64
if b<ak{goto bF
}
dC=dB
dD=ak
goto bt
y:dx= *_i32(a,uint32(aP+dw*12)+16)
dy=b-dx
dz=dy>>31
if uint32(dy^dz-dz)<uint32(du){goto bI
}
dA=dv
bJ:ak=dA
goto x
bK:aR=e*452+de+76
ai=98
dk=b
dl=dd
bL:dm= *_i32(a,uint32(aR))
dn=b-dm
do=31
dp=dn>>(uint(do)%32)
aS=dn^dp-dp
dq= *_i32(a,uint32(aR-12))
dr=b-dq
ds=dr>>(uint(do)%32)
aT=dr^ds-ds
gL=base.B2i32(uint32(aT)<uint32(ai))
if uint32(aT)<uint32(ai){goto bM
}
aj=ai
bN:gM=base.B2i32(uint32(aS)<uint32(aj))
if uint32(aS)<uint32(aj){goto bO
}
bG=aj
bP:if uint32(aT)<uint32(ai){goto bQ
}
dt=dk
bR:if uint32(aS)<uint32(aj){goto bS
}
aU=dt
bT:bH=dl+2
if aQ&-2!=bH{aR=aR+24
ai=bG
dk=aU
dl=bH
goto bL
}
if aQ&1==0{ak=aU
goto x
}
du=bG
dv=aU
dw=bH
goto y
bs:if aQ!=1{goto bK
}
du=98
dv=b
dw=dd
goto y
bM:aj=aT
goto bN
bO:bG=aS
goto bP
bQ:dt=dq
goto bR
bS:aU=dm
goto bT
bI:dA=dx
goto bJ
bu:dE=dD
goto bv
bG:dF=ak
goto bH
bx:dG=64
if q<dG{i=dG
goto a
}
i=(q+16)&2147483584
goto a
by:dH=64
if q<dH{i=dH
goto a
}
i=(q+32)&2147483584
goto a
bz:i=q>>1+32
goto a
bA:i=(q+22)&192
goto a
bq:dJ=dI-i
goto br
bg:dL=Q
goto bh
bj:F=D+1
W=E
X=am
Y=R
Z=A
goto g
u:gR= *_i32(a,uint32(h)+20)
if gR!=0{goto bU
}
if uint32(h)<uint32(g){goto bV
}
eY=0
if base.B2i32(E!=eY)|e==eY{goto bW
}
y=0
hc= *_i32(a,uint32(l1)+2752)
bY=hc&4
if bY!=0{u=64
goto z
}
hd=int32(*_u8(a,uint32(g)+12))
if hd&1==0{goto A
}
he=int32(*_u8(a,uint32(h)+12))
if he&1==0{goto A
}
if e!=0{goto bX
}
fg=49
bY:u=fg
z:aw= *_i32(a,uint32(g)+4)
ax= *_i32(a,uint32(h)+4)
hf=base.I32_div_s(aw+ax,int32(2))
U=Fn31365(m,l1,e,ax-aw)
a=m.M
hg=base.I32_div_s(U,int32(-2))
bZ=hf+A+hg
b0=bZ&63
if b0==0{n=y
goto d
}
z=(U+bZ)&63
if z==0{n=y
goto d
}
V=64-b0
if U<=u{goto bZ
}
if bY==0{goto b0
}
b1:bg=U&63
if 31<uint32(bg){goto b2
}
if uint32(V)<=uint32(bg){n=y
goto d
}
if uint32(bg)<uint32(z){b1=bg
goto B
}
n=y
d:fi= -14
if n<=fi{goto b3
}
fj=n
b4:fu=fj
fv=n
b5:if bY!=0{goto b6
}
fw=fu
b7:b3=fw+bZ
fx=U+b3
hh=base.B2i32(aw<ax)
if aw<ax{goto b8
}
fy=fx
b9: *_i32(a,uint32(g)+8)=fy
if aw<ax{goto ca
}
fz=b3
cb: *_i32(a,uint32(h)+8)=fz
fA=A
cc:hi=int32(*_u8(a,uint32(an)))
fB=4
hj=hi|fB
*_u8(a,uint32(an))=uint8(hj)
hk=int32(*_u8(a,uint32(h)+12))
hl=hk|fB
*_u8(a,uint32(h)+12)=uint8(hl)
hm= *_i32(a,uint32(h)+8)
F=D
W=g
X=1
Y=hm
Z=fA
goto g
bk:gQ= *_i32(a,uint32(h)+8)
if dN<=gQ{goto u
}
goto bl
bU:dP=4
gS= *_i32(a,uint32(g+dP))
gT= *_i32(a,uint32(h)+4)
aW=gS-gT
dQ=0
aX= *_i32(a,uint32(l1)+2752)
if aX&dP!=0{goto cd
}
en=aW
ce:gX=bI|4
*_u8(a,uint32(an))=uint8(gX)
gY= *_i32(a,uint32(h)+8)
*_i32(a,uint32(g+8))=en+gY
F=D
W=E
X=am
Y=R
Z=A
goto g
cd:dR= *_i32(a,uint32(l1)+2756)
aY=dR+e*452+48
dS=aW>>31
c=aW^dS-dS
if e!=0{goto cf
}
if aX&1!=0{goto C
}
cg:gU= *_i32(a,uint32(aY)+8)
if gU==0{goto D
}
bJ= *_i32(a,uint32(aY)+16)
if 78<uint32(c-bJ+39){goto D
}
dT=48
if bJ<=dT{goto ch
}
dU=bJ
ci:j=dU
b:el=0
if aW<el{goto cj
}
em=j
ck:en=em
goto ce
C:aZ= *_i32(a,uint32(aY)+8)
if aZ!=0{goto cl
}
ef=(c+32)&2147483584
eg=c
cm:if c<ef|48{goto cn
}
eh=c
co:r=eh
cp:if e!=0{goto cq
}
if aX&8!=0{goto cr
}
if r<=47{goto cs
}
if uint32(r)<=127{goto ct
}
j=(r+32)&2147483584
goto b
cf:if aX&2==0{goto cg
}
goto C
D:if uint32(c)<=53{goto cu
}
if 191<uint32(c){j=c
goto b
}
bK=c&63
if uint32(bK)<10{j=c
goto b
}
dV=c&192
if uint32(bK)<=21{goto cv
}
if uint32(bK-42)<12{goto cw
}
dW=c
cx:j=dW
goto b
ch:dU=dT
goto ci
cu:j=int32(uint32(54-c)>>1)+c
goto b
cv:j=dV|10
goto b
cw:dW=dV|54
goto cx
cy:if ee-48<c{goto cz
}
ei=c
cA:r=ei
goto cp
E:ee=(aq+32)& -64
if c<aq{goto cy
}
ef=ee
eg=aq
goto cm
F:ea= *_i32(a,uint32(aY+d9*12)+16)
eb=c-ea
ec=eb>>31
if uint32(eb^ec-ec)<uint32(d7){goto cB
}
ed=d8
cC:aq=ed
goto E
cD:a0=e*452+dR+76
ao=98
dX=c
dY=dQ
cE:dZ= *_i32(a,uint32(a0))
d0=c-dZ
d1=31
d2=d0>>(uint(d1)%32)
a1=d0^d2-d2
d3= *_i32(a,uint32(a0-12))
d4=c-d3
d5=d4>>(uint(d1)%32)
a2=d4^d5-d5
gV=base.B2i32(uint32(a2)<uint32(ao))
if uint32(a2)<uint32(ao){goto cF
}
ap=ao
cG:gW=base.B2i32(uint32(a1)<uint32(ap))
if uint32(a1)<uint32(ap){goto cH
}
bL=ap
cI:if uint32(a2)<uint32(ao){goto cJ
}
d6=dX
cK:if uint32(a1)<uint32(ap){goto cL
}
a3=d6
cM:bM=dY+2
if aZ&-2!=bM{a0=a0+24
ao=bL
dX=a3
dY=bM
goto cE
}
if aZ&1==0{aq=a3
goto E
}
d7=bL
d8=a3
d9=bM
goto F
cl:if aZ!=1{goto cD
}
d7=98
d8=c
d9=dQ
goto F
cF:ap=a2
goto cG
cH:bL=a1
goto cI
cJ:d6=d3
goto cK
cL:a3=dZ
goto cM
cB:ed=ea
goto cC
cn:eh=eg
goto co
cz:ei=aq
goto cA
cq:ej=64
if r<ej{j=ej
goto b
}
j=(r+16)&2147483584
goto b
cr:ek=64
if r<ek{j=ek
goto b
}
j=(r+32)&2147483584
goto b
cs:j=r>>1+32
goto b
ct:j=(r+22)&192
goto b
cj:em=el-j
goto ck
bV:eo=4
gZ= *_i32(a,uint32(g+eo))
g0= *_i32(a,uint32(h)+4)
a4=gZ-g0
ep=0
a5= *_i32(a,uint32(l1)+2752)
if a5&eo!=0{goto cN
}
eW=a4
cO:g4=bI|4
*_u8(a,uint32(an))=uint8(g4)
g5= *_i32(a,uint32(h)+8)
eX=eW+g5
*_i32(a,uint32(g+8))=eX
F=D
W=E
X=1
Y=eX
Z=A
goto g
cN:eq= *_i32(a,uint32(l1)+2756)
a6=eq+e*452+48
er=a4>>31
d=a4^er-er
if e!=0{goto cP
}
if a5&1!=0{goto G
}
cQ:g1= *_i32(a,uint32(a6)+8)
if g1==0{goto H
}
bN= *_i32(a,uint32(a6)+16)
if 78<uint32(d-bN+39){goto H
}
es=48
if bN<=es{goto cR
}
et=bN
cS:k=et
c:eU=0
if a4<eU{goto cT
}
eV=k
cU:eW=eV
goto cO
G:a7= *_i32(a,uint32(a6)+8)
if a7!=0{goto cV
}
eO=(d+32)&2147483584
eP=d
cW:if d<eO|48{goto cX
}
eQ=d
cY:s=eQ
cZ:if e!=0{goto c0
}
if a5&8!=0{goto c1
}
if s<=47{goto c2
}
if uint32(s)<=127{goto c3
}
k=(s+32)&2147483584
goto c
cP:if a5&2==0{goto cQ
}
goto G
H:if uint32(d)<=53{goto c4
}
if 191<uint32(d){k=d
goto c
}
bO=d&63
if uint32(bO)<10{k=d
goto c
}
eu=d&192
if uint32(bO)<=21{goto c5
}
if uint32(bO-42)<12{goto c6
}
ev=d
c7:k=ev
goto c
cR:et=es
goto cS
c4:k=int32(uint32(54-d)>>1)+d
goto c
c5:k=eu|10
goto c
c6:ev=eu|54
goto c7
c8:if eN-48<d{goto c9
}
eR=d
da:s=eR
goto cZ
I:eN=(at+32)& -64
if d<at{goto c8
}
eO=eN
eP=at
goto cW
J:eJ= *_i32(a,uint32(a6+eI*12)+16)
eK=d-eJ
eL=eK>>31
if uint32(eK^eL-eL)<uint32(eG){goto db
}
eM=eH
dc:at=eM
goto I
dd:a8=e*452+eq+76
ar=98
ew=d
ex=ep
de:ey= *_i32(a,uint32(a8))
ez=d-ey
eA=31
eB=ez>>(uint(eA)%32)
a9=ez^eB-eB
eC= *_i32(a,uint32(a8-12))
eD=d-eC
eE=eD>>(uint(eA)%32)
ba=eD^eE-eE
g2=base.B2i32(uint32(ba)<uint32(ar))
if uint32(ba)<uint32(ar){goto df
}
as=ar
dg:g3=base.B2i32(uint32(a9)<uint32(as))
if uint32(a9)<uint32(as){goto dh
}
bP=as
di:if uint32(ba)<uint32(ar){goto dj
}
eF=ew
dk:if uint32(a9)<uint32(as){goto dl
}
bb=eF
dm:bQ=ex+2
if a7&-2!=bQ{a8=a8+24
ar=bP
ew=bb
ex=bQ
goto de
}
if a7&1==0{at=bb
goto I
}
eG=bP
eH=bb
eI=bQ
goto J
cV:if a7!=1{goto dd
}
eG=98
eH=d
eI=ep
goto J
df:as=ba
goto dg
dh:bP=a9
goto di
dj:eF=eC
goto dk
dl:bb=ey
goto dm
db:eM=eJ
goto dc
cX:eQ=eP
goto cY
c9:eR=at
goto da
c0:eS=64
if s<eS{k=eS
goto c
}
k=(s+16)&2147483584
goto c
c1:eT=64
if s<eT{k=eT
goto c
}
k=(s+32)&2147483584
goto c
c2:k=s>>1+32
goto c
c3:k=(s+22)&192
goto c
cT:eV=eU-k
goto cU
bW:o=0
g6= *_i32(a,uint32(l1)+2752)
bR=g6&4
if bR!=0{t=64
goto K
}
g7=int32(*_u8(a,uint32(g)+12))
if g7&1==0{goto L
}
g8=int32(*_u8(a,uint32(h)+12))
if g8&1==0{goto L
}
t=49
K:au= *_i32(a,uint32(g)+4)
av= *_i32(a,uint32(h)+4)
g9=base.I32_div_s(au+av,int32(2))
S=Fn31365(m,l1,o,av-au)
a=m.M
ha=base.I32_div_s(S,int32(-2))
bS=g9+o+ha
bT=bS&63
if bT==0{l=o
goto e
}
x=(S+bS)&63
if x==0{l=o
goto e
}
T=64-bT
if S<=t{goto dn
}
if bR==0{goto do
}
dp:bc=S&63
if 31<uint32(bc){goto dq
}
if uint32(T)<=uint32(bc){l=o
goto e
}
if uint32(bc)<uint32(x){bU=bc
goto M
}
l=o
e:eZ= -14
if l<=eZ{goto dr
}
e0=l
ds:fb=e0
fc=l
dt:if bR!=0{goto du
}
bW=fb
dv:bX=bW+bS
fd=S+bX
hb=base.B2i32(au<av)
if au<av{goto dw
}
fe=fd
dx: *_i32(a,uint32(g)+8)=fe
if au<av{goto dy
}
ff=bX
dz: *_i32(a,uint32(h)+8)=ff
fA=bW
goto cc
L:t=59
goto K
N:e9= -14
if bf<=e9{goto dA
}
bV=bf
dB:if 14<=bV{goto dC
}
fa=bV
dD:fb=fa
fc=bf
goto dt
M:e1=t-x
e2=x-bU
if e1<e2{goto dE
}
bd=0-e2
dF:e3=T-bU
e4=t-T
if e3<e4{goto dG
}
be=0-e4
dH:e5=31
e6=be>>(uint(e5)%32)
e7=bd>>(uint(e5)%32)
if uint32(bd^e7-e7)<uint32(be^e6-e6){goto dI
}
e8=be
dJ:bf=e8
goto N
dq:bU=64-t
goto M
dn:if S<=x{l=o
goto e
}
if uint32(T)<=uint32(x){bf=T
goto N
}
l=0-x
goto e
do:if uint32(t)<=uint32(bT){l=o
goto e
}
if uint32(t)<=uint32(T){l=o
goto e
}
if uint32(t)<=uint32(x){l=o
goto e
}
if uint32(t)<=uint32(64-x){l=o
goto e
}
goto dp
dr:e0=eZ
goto ds
dE:bd=e1
goto dF
dG:be=e3
goto dH
dI:e8=bd
goto dJ
dA:bV=e9
goto dB
dC:fa=14
goto dD
du:bW=fc
goto dv
dw:fe=bX
goto dx
dy:ff=fd
goto dz
A:if e!=0{goto dK
}
fh=59
dL:u=fh
goto z
bX:fg=55
goto bY
dK:fh=61
goto dL
O:fs= -14
if bj<=fs{goto dM
}
b2=bj
dN:if 14<=b2{goto dO
}
ft=b2
dP:fu=ft
fv=bj
goto b5
B:fk=u-z
fl=z-b1
if fk<fl{goto dQ
}
bh=0-fl
dR:fm=V-b1
fn=u-V
if fm<fn{goto dS
}
bi=0-fn
dT:fo=31
fp=bi>>(uint(fo)%32)
fq=bh>>(uint(fo)%32)
if uint32(bh^fq-fq)<uint32(bi^fp-fp){goto dU
}
fr=bi
dV:bj=fr
goto O
b2:b1=64-u
goto B
bZ:if U<=z{n=y
goto d
}
if uint32(V)<=uint32(z){bj=V
goto O
}
n=0-z
goto d
b0:if uint32(u)<=uint32(b0){n=y
goto d
}
if uint32(u)<=uint32(V){n=y
goto d
}
if uint32(u)<=uint32(z){n=y
goto d
}
if uint32(u)<=uint32(64-z){n=y
goto d
}
goto b1
b3:fj=fi
goto b4
dQ:bh=fk
goto dR
dS:bi=fm
goto dT
dU:fr=bh
goto dV
dM:b2=fs
goto dN
dO:ft=14
goto dP
b6:fw=fv
goto b7
b8:fy=b3
goto b9
ca:fz=fx
goto cb
af:fE=88
fF=176
az=f
goto ag
ah:hw= *_i32(a,uint32(f)+360)
*_i32(a,uint32(f)+360)=hw-b6
hx= *_i32(a,uint32(f)+492)
*_i32(a,uint32(f)+492)=hx-b6
goto ai
am:hI=int32(*_u8(a,uint32(p+12)))
if hI&4==0{p=p-44
goto al
}
goto an
aq:fM=int32(*_u16(a,uint32(b9)))
fN=int32(*_u16(a,uint32(p)))
if fM==fN{goto dW
}
hR=int32(*_i16(a,uint32(B)))
fO=base.I32_extend16_s(fN)
ca=hR-fO
hS= *_i32(a,uint32(ab+52))
fP= *_i32(a,uint32(p+8))
cb=hS-fP
bn=base.I32_extend16_s(fM)-fO
bo=0
gi=base.I64_extend_i32_s(bn)
hT=base.B2i32(bn<bo)
if bn<bo{goto dX
}
bv=gi
dY:if bv==0{goto dZ
}
gj=base.I64_extend_i32_s(cb)
if cb<0{goto d0
}
gk=gj
d1:gl=base.I64_extend_i32_s(ca)
if ca<0{goto d2
}
gm=gl
d3:h6=base.I64_div_u_s(gk*gm+int64(uint64(bv)>>1),bv)
cc=base.I32_wrap_i64(h6)
d4:cd=0
fQ=ca>>31|1
if cb<cd{goto d5
}
ce=fQ
d6:if bn<bo{goto d7
}
fR=ce
d8:if fR<0{goto d9
}
fS=cc
ea:bp=fS+fP
goto j
ap:if uint32(p)<uint32(f){goto n
}
hN= *_i32(a,uint32(B)+4)
hO= *_i32(a,uint32(p+8))
hP= *_i32(a,uint32(p+4))
bp=hN+hO-hP
goto j
dW:hQ= *_i32(a,uint32(p+8))
bp=hQ
goto j
dX:bv=0-gi
goto dY
dZ:cc=2147483647
goto d4
d0:gk=0-gj
goto d1
d2:gm=0-gl
goto d3
d5:ce=cd-fQ
goto d6
d7:fR=cd-ce
goto d8
d9:fS=bo-cc
goto ea
ar:cg=4
goto as
at:ch=16
goto au
av:fX=fW
goto aw
ay:br=bq
eb:hU= *_i32(a,uint32(ac)+8)
hV= *_i32(a,uint32(br)+40)
fY=br+36
ec:aB= *_i32(a,uint32(fY))
*_i32(a,uint32(aB+ch))=hU
hW=int32(*_u16(a,uint32(aB)))
hX=hW|cg
*_u16(a,uint32(aB))=uint16(hX)
if aB!=hV{fY=aB+32
goto ec
}
fZ= *_i32(a,uint32(br)+16)
if fZ!=bq{br=fZ
goto eb
}
goto aB
aD:return 0
aF:f9=f7
goto aG
aH:ga=f6
goto aI
}
func Fn31410(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var fw,T,b,fx,bS,fy,H,bT,bU,a2,a3,a4,bV,fz,bW,bX int32
var bY,bZ,b0,b1,e,f,b2,fA,b3,fB,fC,fD,b4,fE,fF,fG int32
var fH,b5,an,fI,I,b6,b7,a5,a6,b8,a7,fJ,b9,ca,cb,cc int32
var cd,ce,g,h,cf,fK,cg,fL,fM,fN,ch,fO,fP,fQ,fR,ci int32
var J,cj,ck,c,x,y,cl,U,cm,p,q,cn,V,co,fS,cp int32
var ao,K,a8,cq,ap,cr,W,cs,aq,ar,ct,a9,cu,cv,cw,X int32
var z,A,cx,cy,as,B,cz,cA,at,l,fT,au,L,cB,Y,av int32
var cC,aw,cD,ba,cE,cF,cG,Z,N,cH,O,bb,r,cI,fU,fV int32
var cJ,cK,fW,bc,bd,ax,be,bf,s,cL,fX,fY,cM,cN,bg,fZ int32
var bh,ay,bi,f0,cO,cP,az,aa,cQ,cR,cS,aA,cT,f1,cU,cV int32
var cW,cX,cY,cZ,c0,f2,c1,c2,aB,ab,c3,c4,c5,aC,c6,f3 int32
var c7,c8,c9,da,db,dc,dd,de,df,d,aD,C,D,dg,ac,dh int32
var t,u,di,ad,dj,f4,dk,aE,P,bj,dl,aF,dm,ae,dn,aG int32
var aH,do,bk,dp,dq,dr,af,E,F,ds,dt,aI,G,du,dv,aJ int32
var n,f5,aK,Q,dw,ag,aL,dx,aM,dy,bl,dz,dA,dB,ah,R int32
var dC,S,bm,v,dD,f6,f7,dE,dF,f8,bn,bo,aN,bp,bq,w int32
var dG,f9,ga,dH,dI,br,gb,bs,aO,bt,gc,dJ,dK,aP,ai,dL int32
var dM,dN,aQ,dO,gd,dP,dQ,dR,dS,dT,dU,dV,ge,dW,dX,aR int32
var aj,dY,dZ,d0,aS,d1,gf,d2,d3,d4,d5,d6,d7,d8,bu,bv int32
var d9,ea,eb,o,ec,ed,gg,gh,ee,gi,gj,ef,gk,eg,gl,eh int32
var gm,gn,ei,ej,bw,bx,by,aT,ek,el,em,en,eo,aU,ep,gp int32
var gq,eq,er,bz,es,ak,bA,bB,et,eu,ev,ew,i,ex,ey,gr int32
var gs,ez,gt,gu,eA,gv,gw,eB,gx,gy,eC,eD,bC,bD,bE,aV int32
var eE,eF,eG,eH,eI,aW,eJ,gz,gA,eK,eL,bF,eM,al,bG,bH int32
var eN,eO,eP,eQ,j,eR,eS,gB,gC,eT,gD,gE,eU,gF,gG,eV int32
var gH,gI,eW,eX,bI,bJ,bK,aX,eY,eZ,e0,e1,e2,aY,e3,gJ int32
var gK,e4,e5,bL,e6,am,bM,bN,e7,e8,e9,fa,k,fb,fc,gL int32
var gM,fd,gN,gO,fe,gP,gQ,ff,gR,gS,fg,fh,bO,bP,bQ,aZ int32
var fi,fj,fk,fl,fm,a0,fn,gT,gU,fo,fp,bR,fq,a1,fr,gV int32
var gW,fs,gX,gY,gZ,ft int32
var fu,fv int64
_,_,_,_=f1,f3,gd,gf
fw=m.G0
T=fw-16
m.G0=T
b=Fn30775(m,l0,2496,T+12)
a=m.M
fx=m.ExcPending
if fx!=0{goto w
}
bS= *_i32(a,uint32(T)+12)
if bS==0{goto x
}
ft=bS
y: *_i32(a,uint32(l2))=b
m.G0=T+16
return ft
w:return 0
x: *_i32(a,uint32(b))=l0
fy=int32(*_u16(a,uint32(l1)+120))
*_i32(a,uint32(b)+212)=fy
H=int32(*_u8(a,uint32(l1)+124))
if H==0{goto i
}
bT=b+224
bU=l1+128
a2=H&7
if a2==0{goto z
}
a3=bT
a4=bU
bV=a2
A:fz=int32(*_i16(a,uint32(a4)))
*_i32(a,uint32(a3))=fz
bW=a4+2
bX=a3+12
bY=bV-1
if bY!=0{a3=bX
a4=bW
bV=bY
goto A
}
bZ=bX
b0=bW
b1=H-a2
B:if uint32(H)<8{goto i
}
e=bZ
f=b0
b2=b1
C:fA=int32(*_i16(a,uint32(f)))
*_i32(a,uint32(e))=fA
b3=12
fB=int32(*_i16(a,uint32(f+2)))
*_i32(a,uint32(e+b3))=fB
fC=int32(*_i16(a,uint32(f+4)))
*_i32(a,uint32(e+24))=fC
fD=int32(*_i16(a,uint32(f+6)))
*_i32(a,uint32(e+36))=fD
b4=8
fE=int32(*_i16(a,uint32(f+b4)))
*_i32(a,uint32(e+48))=fE
fF=int32(*_i16(a,uint32(f+10)))
*_i32(a,uint32(e+60))=fF
fG=int32(*_i16(a,uint32(f+b3)))
*_i32(a,uint32(e+72))=fG
fH=int32(*_i16(a,uint32(f+14)))
*_i32(a,uint32(e+84))=fH
b5=b2-b4
if b5!=0{e=e+96
f=f+16
b2=b5
goto C
}
i:an=1
*_i32(a,uint32(b)+208)=H+an
fI=int32(*_u16(a,uint32(l1)+122))
*_i32(a,uint32(b)+8)=fI
I=int32(*_u8(a,uint32(l1)+125))
if I==0{goto j
}
b6=b+20
b7=l1+154
a5=I&7
if a5==0{goto D
}
a6=b6
b8=a5
a7=b7
E:fJ=int32(*_i16(a,uint32(a7)))
*_i32(a,uint32(a6))=fJ
b9=a7+2
ca=a6+12
cb=b8-1
if cb!=0{a6=ca
b8=cb
a7=b9
goto E
}
cc=ca
cd=b9
ce=I-a5
F:if uint32(I)<8{goto j
}
g=cc
h=cd
cf=ce
G:fK=int32(*_i16(a,uint32(h)))
*_i32(a,uint32(g))=fK
cg=12
fL=int32(*_i16(a,uint32(h+2)))
*_i32(a,uint32(g+cg))=fL
fM=int32(*_i16(a,uint32(h+4)))
*_i32(a,uint32(g+24))=fM
fN=int32(*_i16(a,uint32(h+6)))
*_i32(a,uint32(g+36))=fN
ch=8
fO=int32(*_i16(a,uint32(h+ch)))
*_i32(a,uint32(g+48))=fO
fP=int32(*_i16(a,uint32(h+10)))
*_i32(a,uint32(g+60))=fP
fQ=int32(*_i16(a,uint32(h+cg)))
*_i32(a,uint32(g+72))=fQ
fR=int32(*_i16(a,uint32(h+14)))
*_i32(a,uint32(g+84))=fR
ci=cf-ch
if ci!=0{g=g+96
h=h+16
cf=ci
goto G
}
j: *_i32(a,uint32(b)+4)=I+1
J=0
cj=int32(*_u8(a,uint32(l1)+8))
ck=int32(*_u8(a,uint32(l1)+9))
c= *_i32(a,uint32(l1)+116)
x=b+412
*_i32(a,uint32(x))=0
y=b+928
*_i32(a,uint32(y))=0
if 2<=uint32(cj){goto H
}
as=J
B=J
I: *_i32(a,uint32(x))=B
*_i32(a,uint32(y))=as
if 2<=uint32(ck){goto J
}
O=as
K: *_i32(a,uint32(x))=B
*_i32(a,uint32(y))=O
if B==0{goto k
}
bb=B
r=b+448
L:cI=r-32
switch bb{case 0:goto k
case 1:goto M
default:}
cJ=r-28
cK= *_i32(a,uint32(cJ))
fW= *_i32(a,uint32(r))
bc= *_i32(a,uint32(cI))
bd=fW-bc
if cK<=bd{goto N
}
*_i32(a,uint32(cJ))=bd
ax=bc
be=bd
l: *_i32(a,uint32(r-24))=ax+be
*_i32(a,uint32(r-20))=ax
bb=bb-1
r=r+32
goto L
z:bZ=bT
b0=bU
b1=H
goto B
D:cc=b6
cd=b7
ce=I
goto F
O:de=int32(*_u8(a,uint32(l1)+10))
df=int32(*_u8(a,uint32(l1)+11))
d= *_i32(a,uint32(l1)+116)
aD=0
C=b+1444
*_i32(a,uint32(C))=0
D=b+1960
*_i32(a,uint32(D))=0
if 2<=uint32(de){goto P
}
aI=aD
G=aD
Q: *_i32(a,uint32(C))=G
*_i32(a,uint32(D))=aI
if 2<=uint32(df){goto R
}
S=aI
S: *_i32(a,uint32(C))=G
*_i32(a,uint32(D))=S
if G==0{goto m
}
bm=G
v=b+1480
T:dD=v-32
switch bm{case 0:goto m
case 1:goto U
default:}
dE=v-28
dF= *_i32(a,uint32(dE))
f8= *_i32(a,uint32(v))
bn= *_i32(a,uint32(dD))
bo=f8-bn
if dF<=bo{goto V
}
*_i32(a,uint32(dE))=bo
aN=bn
bp=bo
n: *_i32(a,uint32(v-24))=aN+bp
*_i32(a,uint32(v-20))=aN
bm=bm-1
v=v+32
goto T
H:cl=cj
U=l1+12
cm=0
p=J
q=J
W:cn=U+2
V=cm&1
if V!=0{goto X
}
co=U
Y:fS=int32(*_i16(a,uint32(co)))
if V!=0{goto Z
}
cp=cn
aa:ao=int32(*_i16(a,uint32(cp)))
K=fS-ao
if V!=0{goto ab
}
a8=y
ac:cq=a8+4
if V!=0{goto ad
}
ap=p
ae:if ap==0{X=cq
goto e
}
cr=ap<<5
W=a8+36
cs=ap
aq=cr
af:ar=W-32
ct= *_i32(a,uint32(ar))
if ao<ct{goto ag
}
if ao==ct{goto ah
}
cv=32
cw=cs-1
if cw!=0{W=W+cv
cs=cw
aq=aq-cv
goto af
}
X=cq+cr
e: *_i32(a,uint32(X)+4)=K
*_i32(a,uint32(X))=ao
if V!=0{goto ai
}
z=p+1
A=q
a:cx=1
cy=cl-2
if uint32(cx)<uint32(cy){cl=cy
U=U+4
cm=cx
p=z
q=A
goto W
}
as=z
B=A
goto I
X:co=cn
goto Y
Z:cp=U
goto aa
ab:a8=x
goto ac
ad:ap=q
goto ae
ag:if aq==0{X=ar
goto e
}
base.MemoryCopy(m,W,ar,aq)
X=ar
goto e
ah:a9=W-28
cu= *_i32(a,uint32(a9))
if K<0{goto aj
}
if K<=cu{z=p
A=q
goto a
}
*_i32(a,uint32(a9))=K
z=p
A=q
goto a
aj:if cu<=K{z=p
A=q
goto a
}
*_i32(a,uint32(a9))=K
z=p
A=q
goto a
ai:z=p
A=q+1
goto a
J:cz=b+932
cA=ck
at=l1+40
l=as
ak:fT=int32(*_i16(a,uint32(at)))
au=int32(*_i16(a,uint32(at)+2))
L=fT-au
if l==0{Z=cz
goto f
}
cB=l<<5
Y=b+964
av=cB
cC=0
al:aw=Y-32
cD= *_i32(a,uint32(aw))
if au<cD{goto am
}
if au==cD{goto an
}
cF=32
cG=cC+1
if l!=cG{Y=Y+cF
av=av-cF
cC=cG
goto al
}
Z=cz+cB
f: *_i32(a,uint32(Z)+4)=L
*_i32(a,uint32(Z))=au
N=l+1
c:cH=cA-2
if 1<uint32(cH){cA=cH
at=at+4
l=N
goto ak
}
O=N
goto K
am:if av==0{Z=aw
goto f
}
base.MemoryCopy(m,Y,aw,av)
Z=aw
goto f
an:ba=Y-28
cE= *_i32(a,uint32(ba))
if L<0{goto ao
}
if L<=cE{N=l
goto c
}
*_i32(a,uint32(ba))=L
N=l
goto c
ao:if cE<=L{N=l
goto c
}
*_i32(a,uint32(ba))=L
N=l
goto c
k:if O==0{goto o
}
bf=O
s=b+964
ap:cL=s-32
switch bf{case 0:goto o
case 1:goto aq
default:}
cM=s-28
cN= *_i32(a,uint32(cM))
bg= *_i32(a,uint32(cL))
fZ= *_i32(a,uint32(s))
bh=bg-fZ
if bh<=cN{goto ar
}
*_i32(a,uint32(cM))=bh
ay=bg
bi=bh
p: *_i32(a,uint32(s-20))=ay+bi
*_i32(a,uint32(s-24))=ay
bf=bf-1
s=s+32
goto ap
M:fU= *_i32(a,uint32(r-28))
fV= *_i32(a,uint32(cI))
ax=fV
be=fU
goto l
N:ax=bc
be=cK
goto l
o:if B!=0{goto as
}
at:if O!=0{goto au
}
av:goto O
aq:fX= *_i32(a,uint32(s-28))
fY= *_i32(a,uint32(cL))
ay=fY
bi=fX
goto p
ar:ay=bg
bi=cN
goto p
as:f0= *_i32(a,uint32(x)+16)
*_i32(a,uint32(x)+16)=f0-c
cO= *_i32(a,uint32(x)+12)
cP=B-1
if cP!=0{goto aw
}
cZ=cO
c0=b+416
ax: *_i32(a,uint32(c0)+8)=cZ+c
goto at
aw:az=cO
aa=b+456
cQ=cP
ay:cR=aa+4
cS= *_i32(a,uint32(cR))
aA=base.I32_div_s(cS-az,int32(2))
cT=aA+az
f1=base.B2i32(aA<c)
if aA<c{goto az
}
cU=az+c
aA: *_i32(a,uint32(aa-32))=cU
if aA<c{goto aB
}
cV=cS-c
aC: *_i32(a,uint32(cR))=cV
cW= *_i32(a,uint32(aa))
cX=aa+32
cY=cQ-1
if cY!=0{az=cW
aa=cX
cQ=cY
goto ay
}
cZ=cW
c0=cX-40
goto ax
az:cU=cT
goto aA
aB:cV=cT
goto aC
au:f2= *_i32(a,uint32(y)+16)
*_i32(a,uint32(y)+16)=f2-c
c1= *_i32(a,uint32(y)+12)
c2=O-1
if c2!=0{goto aD
}
dc=c1
dd=b+932
aE: *_i32(a,uint32(dd)+8)=dc+c
goto av
aD:aB=c1
ab=b+972
c3=c2
aF:c4=ab+4
c5= *_i32(a,uint32(c4))
aC=base.I32_div_s(c5-aB,int32(2))
c6=aC+aB
f3=base.B2i32(aC<c)
if aC<c{goto aG
}
c7=aB+c
aH: *_i32(a,uint32(ab-32))=c7
if aC<c{goto aI
}
c8=c5-c
aJ: *_i32(a,uint32(c4))=c8
c9= *_i32(a,uint32(ab))
da=ab+32
db=c3-1
if db!=0{aB=c9
ab=da
c3=db
goto aF
}
dc=c9
dd=da-40
goto aE
aG:c7=c6
goto aH
aI:c8=c6
goto aJ
aK:bu=int32(*_u8(a,uint32(l1)+8))
if bu==0{ak=an
goto q
}
bv=1
d9=int32(uint32(bu-bv)>>(uint(bv)%32))+bv
ea=d9&3
if 7<=uint32(bu){goto aL
}
em=an
en=J
aM:eo=em
aU=en<<1+l1+12
ep=ea
aN:gp=int32(*_u16(a,uint32(aU+2)))
gq=int32(*_u16(a,uint32(aU)))
eq=base.I32_extend16_s(gp-gq)
er=base.I32_extend16_s(eo)
if er<eq{goto aO
}
bz=er
aP:es=ep-1
if es!=0{eo=bz
aU=aU+4
ep=es
goto aN
}
ak=bz
q:bA=int32(*_u8(a,uint32(l1)+9))
if bA==0{al=ak
goto r
}
bB=1
et=int32(uint32(bA-bB)>>(uint(bB)%32))+bB
eu=et&3
ev=0
if 7<=uint32(bA){goto aQ
}
eG=ak
eH=ev
aR:eI=eG
aW=eH<<1+l1+40
eJ=eu
aS:gz=int32(*_u16(a,uint32(aW+2)))
gA=int32(*_u16(a,uint32(aW)))
eK=base.I32_extend16_s(gz-gA)
eL=base.I32_extend16_s(eI)
if eL<eK{goto aT
}
bF=eL
aU:eM=eJ-1
if eM!=0{eI=bF
aW=aW+4
eJ=eM
goto aS
}
al=bF
r:bG=int32(*_u8(a,uint32(l1)+10))
if bG==0{am=al
goto s
}
bH=1
eN=int32(uint32(bG-bH)>>(uint(bH)%32))+bH
eO=eN&3
eP=0
if 7<=uint32(bG){goto aV
}
e0=al
e1=eP
aW:e2=e0
aY=e1<<1+l1+60
e3=eO
aX:gJ=int32(*_u16(a,uint32(aY+2)))
gK=int32(*_u16(a,uint32(aY)))
e4=base.I32_extend16_s(gJ-gK)
e5=base.I32_extend16_s(e2)
if e5<e4{goto aY
}
bL=e5
aZ:e6=e3-1
if e6!=0{e2=bL
aY=aY+4
e3=e6
goto aX
}
am=bL
s:bM=int32(*_u8(a,uint32(l1)+11))
if bM==0{a1=am
goto t
}
bN=1
e7=int32(uint32(bM-bN)>>(uint(bN)%32))+bN
e8=e7&3
e9=0
if 7<=uint32(bM){goto a0
}
fk=am
fl=e9
a1:fm=fk
a0=fl<<1+l1+88
fn=e8
a2:gT=int32(*_u16(a,uint32(a0+2)))
gU=int32(*_u16(a,uint32(a0)))
fo=base.I32_extend16_s(gT-gU)
fp=base.I32_extend16_s(fm)
if fp<fo{goto a3
}
bR=fp
a4:fq=fn-1
if fq!=0{fm=bR
a0=a0+4
fn=fq
goto a2
}
a1=bR
t:fr= *_i32(a,uint32(l1)+108)
fu=base.I64_extend_i32_s(fr)*base.I64_extend_i32_s(a1)
if base.I32_wrap_i64(int64(uint64(fu+fu>>63+32768)>>16))<=999{goto a5
}
gW=base.I32_div_u_s(int32(4194304),a1)
fs=gW
a6: *_i32(a,uint32(b)+2476)=fs
fv=0
*_i64(a,uint32(b)+404)=fv
*_i64(a,uint32(b)+200)=fv
gX= *_i32(a,uint32(l1)+112)
*_i32(a,uint32(b)+2480)=gX
gY= *_i32(a,uint32(l1)+116)
*_i32(a,uint32(b)+2488)=gY
gZ= *_i32(a,uint32(T)+12)
ft=gZ
goto y
P:dg=de
ac=l1+60
dh=0
t=aD
u=aD
a7:di=ac+2
ad=dh&1
if ad!=0{goto a8
}
dj=ac
a9:f4=int32(*_i16(a,uint32(dj)))
if ad!=0{goto ba
}
dk=di
bb:aE=int32(*_i16(a,uint32(dk)))
P=f4-aE
if ad!=0{goto bc
}
bj=D
bd:dl=bj+4
if ad!=0{goto be
}
aF=t
bf:if aF==0{af=dl
goto g
}
dm=aF<<5
ae=bj+36
dn=aF
aG=dm
bg:aH=ae-32
do= *_i32(a,uint32(aH))
if aE<do{goto bh
}
if aE==do{goto bi
}
dq=32
dr=dn-1
if dr!=0{ae=ae+dq
dn=dr
aG=aG-dq
goto bg
}
af=dl+dm
g: *_i32(a,uint32(af)+4)=P
*_i32(a,uint32(af))=aE
if ad!=0{goto bj
}
E=t+1
F=u
b:ds=1
dt=dg-2
if uint32(ds)<uint32(dt){dg=dt
ac=ac+4
dh=ds
t=E
u=F
goto a7
}
aI=E
G=F
goto Q
a8:dj=di
goto a9
ba:dk=ac
goto bb
bc:bj=C
goto bd
be:aF=u
goto bf
bh:if aG==0{af=aH
goto g
}
base.MemoryCopy(m,ae,aH,aG)
af=aH
goto g
bi:bk=ae-28
dp= *_i32(a,uint32(bk))
if P<0{goto bk
}
if P<=dp{E=t
F=u
goto b
}
*_i32(a,uint32(bk))=P
E=t
F=u
goto b
bk:if dp<=P{E=t
F=u
goto b
}
*_i32(a,uint32(bk))=P
E=t
F=u
goto b
bj:E=t
F=u+1
goto b
R:du=b+1964
dv=df
aJ=l1+88
n=aI
bl:f5=int32(*_i16(a,uint32(aJ)))
aK=int32(*_i16(a,uint32(aJ)+2))
Q=f5-aK
if n==0{ah=du
goto h
}
dw=n<<5
ag=b+1996
aL=dw
dx=0
bm:aM=ag-32
dy= *_i32(a,uint32(aM))
if aK<dy{goto bn
}
if aK==dy{goto bo
}
dA=32
dB=dx+1
if n!=dB{ag=ag+dA
aL=aL-dA
dx=dB
goto bm
}
ah=du+dw
h: *_i32(a,uint32(ah)+4)=Q
*_i32(a,uint32(ah))=aK
R=n+1
d:dC=dv-2
if 1<uint32(dC){dv=dC
aJ=aJ+4
n=R
goto bl
}
S=R
goto S
bn:if aL==0{ah=aM
goto h
}
base.MemoryCopy(m,ag,aM,aL)
ah=aM
goto h
bo:bl=ag-28
dz= *_i32(a,uint32(bl))
if Q<0{goto bp
}
if Q<=dz{R=n
goto d
}
*_i32(a,uint32(bl))=Q
R=n
goto d
bp:if dz<=Q{R=n
goto d
}
*_i32(a,uint32(bl))=Q
R=n
goto d
m:if S==0{goto u
}
bq=S
w=b+1996
bq:dG=w-32
switch bq{case 0:goto u
case 1:goto br
default:}
dH=w-28
dI= *_i32(a,uint32(dH))
br= *_i32(a,uint32(dG))
gb= *_i32(a,uint32(w))
bs=br-gb
if bs<=dI{goto bs
}
*_i32(a,uint32(dH))=bs
aO=br
bt=bs
v: *_i32(a,uint32(w-20))=aO+bt
*_i32(a,uint32(w-24))=aO
bq=bq-1
w=w+32
goto bq
U:f6= *_i32(a,uint32(v-28))
f7= *_i32(a,uint32(dD))
aN=f7
bp=f6
goto n
V:aN=bn
bp=dF
goto n
u:if G!=0{goto bt
}
bu:if S!=0{goto bv
}
bw:goto aK
br:f9= *_i32(a,uint32(w-28))
ga= *_i32(a,uint32(dG))
aO=ga
bt=f9
goto v
bs:aO=br
bt=dI
goto v
bt:gc= *_i32(a,uint32(C)+16)
*_i32(a,uint32(C)+16)=gc-d
dJ= *_i32(a,uint32(C)+12)
dK=G-1
if dK!=0{goto bx
}
dU=dJ
dV=b+1448
by: *_i32(a,uint32(dV)+8)=dU+d
goto bu
bx:aP=dJ
ai=b+1488
dL=dK
bz:dM=ai+4
dN= *_i32(a,uint32(dM))
aQ=base.I32_div_s(dN-aP,int32(2))
dO=aQ+aP
gd=base.B2i32(aQ<d)
if aQ<d{goto bA
}
dP=aP+d
bB: *_i32(a,uint32(ai-32))=dP
if aQ<d{goto bC
}
dQ=dN-d
bD: *_i32(a,uint32(dM))=dQ
dR= *_i32(a,uint32(ai))
dS=ai+32
dT=dL-1
if dT!=0{aP=dR
ai=dS
dL=dT
goto bz
}
dU=dR
dV=dS-40
goto by
bA:dP=dO
goto bB
bC:dQ=dO
goto bD
bv:ge= *_i32(a,uint32(D)+16)
*_i32(a,uint32(D)+16)=ge-d
dW= *_i32(a,uint32(D)+12)
dX=S-1
if dX!=0{goto bE
}
d7=dW
d8=b+1964
bF: *_i32(a,uint32(d8)+8)=d7+d
goto bw
bE:aR=dW
aj=b+2004
dY=dX
bG:dZ=aj+4
d0= *_i32(a,uint32(dZ))
aS=base.I32_div_s(d0-aR,int32(2))
d1=aS+aR
gf=base.B2i32(aS<d)
if aS<d{goto bH
}
d2=aR+d
bI: *_i32(a,uint32(aj-32))=d2
if aS<d{goto bJ
}
d3=d0-d
bK: *_i32(a,uint32(dZ))=d3
d4= *_i32(a,uint32(aj))
d5=aj+32
d6=dY-1
if d6!=0{aR=d4
aj=d5
dY=d6
goto bG
}
d7=d4
d8=d5-40
goto bF
bH:d2=d1
goto bI
bJ:d3=d1
goto bK
aL:eb=an
o=l1
ec=J
ed=d9& -4
bL:gg=int32(*_u16(a,uint32(o+26)))
gh=int32(*_u16(a,uint32(o+24)))
ee=base.I32_extend16_s(gg-gh)
gi=int32(*_u16(a,uint32(o+22)))
gj=int32(*_u16(a,uint32(o+20)))
ef=base.I32_extend16_s(gi-gj)
gk=int32(*_u16(a,uint32(o+18)))
eg=o+16
gl=int32(*_u16(a,uint32(eg)))
eh=base.I32_extend16_s(gk-gl)
gm=int32(*_u16(a,uint32(o+14)))
gn=int32(*_u16(a,uint32(o+12)))
ei=base.I32_extend16_s(gm-gn)
ej=base.I32_extend16_s(eb)
if ej<ei{goto bM
}
bw=ej
bN:if bw<eh{goto bO
}
bx=bw
bP:if bx<ef{goto bQ
}
by=bx
bR:if by<ee{goto bS
}
aT=by
bT:ek=ec+8
el=ed-4
if el!=0{eb=aT
o=eg
ec=ek
ed=el
goto bL
}
if ea==0{ak=aT
goto q
}
em=aT
en=ek
goto aM
bM:bw=ei
goto bN
bO:bx=eh
goto bP
bQ:by=ef
goto bR
bS:aT=ee
goto bT
aO:bz=eq
goto aP
aQ:ew=ak
i=l1
ex=ev
ey=et& -4
bU:gr=int32(*_u16(a,uint32(i+54)))
gs=int32(*_u16(a,uint32(i+52)))
ez=base.I32_extend16_s(gr-gs)
gt=int32(*_u16(a,uint32(i+50)))
gu=int32(*_u16(a,uint32(i+48)))
eA=base.I32_extend16_s(gt-gu)
gv=int32(*_u16(a,uint32(i+46)))
gw=int32(*_u16(a,uint32(i+44)))
eB=base.I32_extend16_s(gv-gw)
gx=int32(*_u16(a,uint32(i+42)))
gy=int32(*_u16(a,uint32(i+40)))
eC=base.I32_extend16_s(gx-gy)
eD=base.I32_extend16_s(ew)
if eD<eC{goto bV
}
bC=eD
bW:if bC<eB{goto bX
}
bD=bC
bY:if bD<eA{goto bZ
}
bE=bD
b0:if bE<ez{goto b1
}
aV=bE
b2:eE=ex+8
eF=ey-4
if eF!=0{ew=aV
i=i+16
ex=eE
ey=eF
goto bU
}
if eu==0{al=aV
goto r
}
eG=aV
eH=eE
goto aR
bV:bC=eC
goto bW
bX:bD=eB
goto bY
bZ:bE=eA
goto b0
b1:aV=ez
goto b2
aT:bF=eK
goto aU
aV:eQ=al
j=l1
eR=eP
eS=eN& -4
b3:gB=int32(*_u16(a,uint32(j+74)))
gC=int32(*_u16(a,uint32(j+72)))
eT=base.I32_extend16_s(gB-gC)
gD=int32(*_u16(a,uint32(j+70)))
gE=int32(*_u16(a,uint32(j+68)))
eU=base.I32_extend16_s(gD-gE)
gF=int32(*_u16(a,uint32(j+66)))
gG=int32(*_u16(a,uint32(j- -64)))
eV=base.I32_extend16_s(gF-gG)
gH=int32(*_u16(a,uint32(j+62)))
gI=int32(*_u16(a,uint32(j+60)))
eW=base.I32_extend16_s(gH-gI)
eX=base.I32_extend16_s(eQ)
if eX<eW{goto b4
}
bI=eX
b5:if bI<eV{goto b6
}
bJ=bI
b7:if bJ<eU{goto b8
}
bK=bJ
b9:if bK<eT{goto ca
}
aX=bK
cb:eY=eR+8
eZ=eS-4
if eZ!=0{eQ=aX
j=j+16
eR=eY
eS=eZ
goto b3
}
if eO==0{am=aX
goto s
}
e0=aX
e1=eY
goto aW
b4:bI=eW
goto b5
b6:bJ=eV
goto b7
b8:bK=eU
goto b9
ca:aX=eT
goto cb
aY:bL=e4
goto aZ
a0:fa=am
k=l1
fb=e9
fc=e7& -4
cc:gL=int32(*_u16(a,uint32(k+102)))
gM=int32(*_u16(a,uint32(k+100)))
fd=base.I32_extend16_s(gL-gM)
gN=int32(*_u16(a,uint32(k+98)))
gO=int32(*_u16(a,uint32(k+96)))
fe=base.I32_extend16_s(gN-gO)
gP=int32(*_u16(a,uint32(k+94)))
gQ=int32(*_u16(a,uint32(k+92)))
ff=base.I32_extend16_s(gP-gQ)
gR=int32(*_u16(a,uint32(k+90)))
gS=int32(*_u16(a,uint32(k+88)))
fg=base.I32_extend16_s(gR-gS)
fh=base.I32_extend16_s(fa)
if fh<fg{goto cd
}
bO=fh
ce:if bO<ff{goto cf
}
bP=bO
cg:if bP<fe{goto ch
}
bQ=bP
ci:if bQ<fd{goto cj
}
aZ=bQ
ck:fi=fb+8
fj=fc-4
if fj!=0{fa=aZ
k=k+16
fb=fi
fc=fj
goto cc
}
if e8==0{a1=aZ
goto t
}
fk=aZ
fl=fi
goto a1
cd:bO=fg
goto ce
cf:bP=ff
goto cg
ch:bQ=fe
goto ci
cj:aZ=fd
goto ck
a3:bR=fo
goto a4
a5:gV=base.I32_div_s(fr<<3,int32(125))
fs=gV
goto a6
}
func Fn31701(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ds,dt,du,b,dv,a2,dw,dx,dy,dz,a3,a4,a5,dA,a6,dB int32
var dC,dD,dE,dF,dG,dH,dI,dJ,P,dK,dL,dM,dN,dO,dP,dQ int32
var dR,dS,dT,dU,dV,a7,dW,a8,a9,dX,dY,Q,dZ,d0,d1,d2 int32
var d3,d4,d5,d6,d7,d8,R,d9,ea,eb,ec,ed,u,ba,bb,bc int32
var ee,ef,o,eg,c,eh,bd,be,ei,bf,ej,ek,el,em,en,bg int32
var bh,eo,ep,eq,er,es,et,eu,ev,ew,ex,ey,ez,eA,eB,v int32
var eC,bi,bj,S,T,bk,U,V,bl,W,bm,eD,bn,bo,bp,bq int32
var X,br,eE,eF,eG,eH,eI,eJ,eK,w,eL,bs,bt,Y,Z,bu int32
var aa,ab,bv,ac,bw,eM,bx,by,bz,bA,ad,bB,eN,eO,eP,eQ int32
var eR,eS,eT,eU,bC,ae,bD,bE,bF,bG,af,x,bH,bI,bJ,ag int32
var y,bK,bL,ah,bM,bN,z,eV,bO,bP,eW,eX,ai,eY,eZ,e0 int32
var e1,bQ,aj,bR,bS,ak,bT,bU,bV,bW,al,A,bX,bY,bZ,am int32
var B,b0,b1,an,b2,b3,C,e2,b4,b5,e3,e4,ao,e5,e6,e7 int32
var e8,e9,fa,fb,b6,b7,b8,fc,fd,b9,ap,ca,cb,cc,cd,aq int32
var D,ce,cf,cg,ar,E,ch,ci,as,cj,ck,F,fe,cl,cm,ff int32
var fg,at,fh,fi,cn,co,fj,fk,cp,d,fl,fm,fn,fo,fp,fq int32
var fr int32
var fs,cq,cr,cs,au,ct,ft,cu,cv,cw,cx,cy,p,av,h,cz int64
var cA,cB,cC,aw,cD,cE,cF,ax,ay,az,cG,cH,aA,aB,G,aC int64
var cI,aD,cJ,q,aE,i,cK,cL,cM,cN,aF,cO,cP,cQ,aG,aH int64
var aI,cR,cS,aJ,aK,H,aL,cT,aM,cU,r,aN,j,cV,cW,cX int64
var cY,aO,cZ,c0,c1,aP,aQ,aR,c2,c3,aS,aT,I,aU,c4,aV int64
var c5 int64
var fu,J,c6,c7,aW,fv,aX,c8,fw,k,s,c9,da,e,db,K float64
var dc,dd,aY,de,df,l,L,dg,dh,f,di,N,dj,dk,aZ,dl float64
var a0,dm,n,t,dn,do,g,dp,O,dq,dr,a1 float64
ds=m.G0
dt=m.G4
if ds-dt<65536{goto z
}
du=m.G0
b=du-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
if l2==0{goto b
}
dv= *_i32(a,uint32(l3))
if 0<dv{goto b
}
a2=int32(*_u8(a,uint32(l0)+140))
if a2&1==0{goto A
}
a6=a2
B:if a6&2==0{goto C
}
D:if 24<=uint32(l1){goto E
}
switch l1{case 0,5,9,12,13,14,21:goto F
case 1,17:goto G
case 2,23:goto H
case 3:goto I
case 4:goto J
case 6:goto K
case 7,18:goto L
case 8:goto M
case 10,11:goto N
default:case 19:goto O
case 20:goto P
}
*_i32(a,uint32(l3))=1
b:m.G0=b+16
return
z:base.Wasm_trap_unreachable()
for{}
A:dw= *_i32(a,uint32(l0))
dx= *_i32(a,uint32(dw)+124)
m.T0[dx].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
dz= *_i32(a,uint32(l3))
if 0<dz{goto b
}
a3=int32(*_u8(a,uint32(l0)+140))
if a3&20==4{goto Q
}
a4= -12
R:a5=a4&a3|1
*_u8(a,uint32(l0)+140)=uint8(a5)
dA= *_i32(a,uint32(l3))
if 0<dA{goto b
}
a6=a5
goto B
a:return
Q:a4= -10
goto R
C:dB= *_i32(a,uint32(l0))
dC= *_i32(a,uint32(dB)+128)
m.T0[dC].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE= *_i32(a,uint32(l3))
if 0<dE{goto b
}
dF=int32(*_u8(a,uint32(l0)+140))
dG=dF|6
*_u8(a,uint32(l0)+140)=uint8(dG)
dH= *_i32(a,uint32(l3))
if 0<dH{goto b
}
goto D
E: *_i32(a,uint32(l3))=1
goto b
c:Fn31688(m,l0,l1,d)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
fm= *_i32(a,uint32(l0))
fn= *_i32(a,uint32(fm)+204)
m.T0[fn].(func(*base.Module,int32,int32,int32))(m,l0,2,l3)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
fp= *_i32(a,uint32(l0))
fq= *_i32(a,uint32(fp)+204)
m.T0[fq].(func(*base.Module,int32,int32,int32))(m,l0,5,l3)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
goto b
k:cp=1
*_i32(a,uint32(b)+8)=cp
d=cp
goto c
S: *_i32(a,uint32(l3))=1
goto b
P:cn= *_i32(a,uint32(l0)+84)
co=l2+cn
*_i32(a,uint32(b+12))=co
if base.B2i32(cn<0)^base.B2i32(co<l2)!=0{goto T
}
fj= *_i32(a,uint32(b)+12)
Fn31688(m,l0,20,fj)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
goto b
M:e7= *_i32(a,uint32(l0)+24)
e8= *_i32(a,uint32(l0))
e9= *_i32(a,uint32(e8)+88)
fa=m.T0[e9].(func(*base.Module,int32,int32,int32)int32)(m,l0,5,l3)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
dl= *_f64(a,uint32(l0)+128)
b6=1
b7=7
b8=base.I32_div_s(e7-b6,b7)
a0=float64(6.048e+08)
dm=base.F64_sub(dl,base.F64_mul(base.F64_convert_i32_s(b8),a0))
n=base.F64_sub(base.F64_add(base.F64_mul(base.F64_convert_i32_s(l2),a0),dl),dm)
fc= *_i32(a,uint32(l0)+24)
fd=base.I32_div_s(fa-fc,b7)
t=base.F64_mul(base.F64_convert_i32_s(b8+fd+b6),a0)
r=base.I64_reinterpret_f64(t)
aN=r<<1
if aN==0{goto l
}
if base.F64_ne(t,t)!=0{goto l
}
j=base.I64_reinterpret_f64(n)
b9=2047
ap=base.I32_wrap_i64(int64(uint64(j)>>52))&b9
if ap!=b9{goto U
}
l:dn=base.F64_mul(n,t)
g=base.F64_div(dn,dn)
d:if base.F64_lt(g,float64(0))!=0{goto V
}
dp=g
W:O=base.F64_add(dm,dp)
fe= *_i32(a,uint32(l3))
if fe<=0{goto X
}
e:goto b
L:de= *_f64(a,uint32(l0)+128)
e0= *_i32(a,uint32(l0+l1<<2)+4)
if l1==7{goto Y
}
bQ=1
Z:aj=e0-bQ
if aj<0{goto aa
}
bR=aj
ab:df=base.F64_add(de,base.F64_mul(base.F64_convert_i32_s(bR),float64(-8.64e+07)))
l=base.F64_sub(base.F64_add(base.F64_mul(base.F64_convert_i32_s(l2),float64(8.64e+07)),de),df)
L=float64(6.048e+08)
q=base.I64_reinterpret_f64(L)
aE=q<<1
if aE==0{goto m
}
if base.F64_ne(L,L)!=0{goto m
}
i=base.I64_reinterpret_f64(l)
bS=2047
ak=base.I32_wrap_i64(int64(uint64(i)>>52))&bS
if ak!=bS{goto ac
}
m:dg=base.F64_mul(l,L)
f=base.F64_div(dg,dg)
f:if base.F64_lt(f,float64(0))!=0{goto ad
}
di=f
ae:N=base.F64_add(di,df)
e2= *_i32(a,uint32(l3))
if e2<=0{goto af
}
g:goto b
K:fv= *_f64(a,uint32(l0)+128)
eQ= *_i32(a,uint32(l0)+28)
eR= *_i32(a,uint32(l0))
eS= *_i32(a,uint32(eR)+88)
eT=m.T0[eS].(func(*base.Module,int32,int32,int32)int32)(m,l0,6,l3)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
aX=float64(8.64e+07)
c8=base.F64_sub(fv,base.F64_mul(base.F64_convert_i32_s(eQ-1),aX))
fw= *_f64(a,uint32(l0)+128)
k=base.F64_sub(base.F64_add(base.F64_mul(base.F64_convert_i32_s(l2),aX),fw),c8)
s=base.F64_mul(base.F64_convert_i32_s(eT),aX)
p=base.I64_reinterpret_f64(s)
av=p<<1
if av==0{goto n
}
if base.F64_ne(s,s)!=0{goto n
}
h=base.I64_reinterpret_f64(k)
bC=2047
ae=base.I32_wrap_i64(int64(uint64(h)>>52))&bC
if ae!=bC{goto ag
}
n:c9=base.F64_mul(k,s)
e=base.F64_div(c9,c9)
h:if base.F64_lt(e,float64(0))!=0{goto ah
}
db=e
ai:K=base.F64_add(c8,db)
eV= *_i32(a,uint32(l3))
if eV<=0{goto aj
}
i:goto b
I:eF=int32(*_u16(a,uint32(l0)+141))
eG= *_i32(a,uint32(l0)+32)
eH= *_i32(a,uint32(l0)+28)
eI=int32(*_u8(a,uint32(l0)+143))
eJ= *_i32(a,uint32(l0))
eK= *_i32(a,uint32(eJ)+88)
w=m.T0[eK].(func(*base.Module,int32,int32,int32)int32)(m,l0,6,l3)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
bs=7
bt=w+bs
Y=eG-int32(uint32(eF)>>3)&15
if Y<0{goto ak
}
Z=Y
al:bu=7
aa=base.I32_rem_s(Z-eH+1,bu)
if aa<0{goto am
}
ab=aa
an:if uint32(ab^7)<uint32(eI){goto ao
}
bv=1
ap:ac=bv-ab
bw= *_i32(a,uint32(l0)+28)
eM=base.I32_rem_s(w-bw+Z,int32(7))
bx=ac+eM
if bt==bx{goto aq
}
by=1
bz=bt-bx
cy=base.I64_rem_s(base.I64_extend_i32_s(0-ac)+base.I64_extend_i32_s(bw)+base.I64_extend_i32_s(l2)*7,base.I64_extend_i32_s(bz))
bA=ac+base.I32_wrap_i64(cy)+base.I32_wrap_i64(cy>>63)&bz
if bA<=by{goto ar
}
ad=bA
as:if ad<w{goto at
}
bB=w
au:Fn31688(m,l0,6,bB)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
Fn31694(m,l0,2)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
Fn31694(m,l0,23)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
goto b
J:ew=int32(*_u16(a,uint32(l0)+141))
ex= *_i32(a,uint32(l0)+32)
ey= *_i32(a,uint32(l0)+24)
ez=int32(*_u8(a,uint32(l0)+143))
eA= *_i32(a,uint32(l0))
eB= *_i32(a,uint32(eA)+88)
v=m.T0[eB].(func(*base.Module,int32,int32,int32)int32)(m,l0,5,l3)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
bi=7
bj=v+bi
S=ex-int32(uint32(ew)>>3)&15
if S<0{goto av
}
T=S
aw:bk=7
U=base.I32_rem_s(T-ey+1,bk)
if U<0{goto ax
}
V=U
ay:if uint32(V^7)<uint32(ez){goto az
}
bl=1
aA:W=bl-V
bm= *_i32(a,uint32(l0)+24)
eD=base.I32_rem_s(v-bm+T,int32(7))
bn=W+eD
if bj==bn{goto aB
}
bo=1
bp=bj-bn
cx=base.I64_rem_s(base.I64_extend_i32_s(0-W)+base.I64_extend_i32_s(bm)+base.I64_extend_i32_s(l2)*7,base.I64_extend_i32_s(bp))
bq=W+base.I32_wrap_i64(cx)+base.I32_wrap_i64(cx>>63)&bp
if bq<=bo{goto aC
}
X=bq
aD:if X<v{goto aE
}
br=v
aF:Fn31688(m,l0,5,br)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
goto b
O:bg= *_i32(a,uint32(l0)+80)
bh=l2+bg
*_i32(a,uint32(b+12))=bh
if base.B2i32(bg<0)^base.B2i32(bh<l2)!=0{goto aG
}
eo= *_i32(a,uint32(b)+12)
Fn31688(m,l0,19,eo)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
eq= *_i32(a,uint32(l0))
er= *_i32(a,uint32(eq)+204)
m.T0[er].(func(*base.Module,int32,int32,int32))(m,l0,2,l3)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
et= *_i32(a,uint32(l0))
eu= *_i32(a,uint32(et)+204)
m.T0[eu].(func(*base.Module,int32,int32,int32))(m,l0,5,l3)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
goto b
G:R= *_i32(a,uint32(l0)+4)
if R!=0{u=l2
goto o
}
d9= *_i32(a,uint32(l0))
ea= *_i32(a,uint32(d9)+132)
eb=m.T0[ea].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if eb==0{u=l2
goto o
}
cw=base.I64_extend_i32_s(int32(-1))*base.I64_extend_i32_s(l2)
*_u32(a,uint32(b+12))=uint32(cw)
if uint64(cw-2147483648)<18446744069414584320{goto S
}
ed= *_i32(a,uint32(b)+12)
u=ed
o:ba= *_i32(a,uint32(l0+4+l1<<2))
bb=u+ba
*_i32(a,uint32(b+8))=bb
if base.B2i32(ba<0)^base.B2i32(bb<u)!=0{goto aH
}
if R<=0{goto aI
}
aJ:ee= *_i32(a,uint32(l0))
ef= *_i32(a,uint32(ee)+88)
o=m.T0[ef].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l3)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
c= *_i32(a,uint32(b)+8)
if o<=32767{goto aK
}
if 0<c{d=c
goto c
}
goto k
H:d1= *_i32(a,uint32(l0))
d2= *_i32(a,uint32(d1)+88)
d3=m.T0[d2].(func(*base.Module,int32,int32,int32)int32)(m,l0,2,l3)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
ft=int64(*_i32(a,uint32(l0)+12))
cu=base.I64_extend_i32_s(d3+1)
cv=base.I64_rem_s(ft+base.I64_extend_i32_s(l2),cu)
Fn31688(m,l0,2,base.I32_wrap_i64(cv>>63&cu+cv))
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
d6= *_i32(a,uint32(l0))
d7= *_i32(a,uint32(d6)+204)
m.T0[d7].(func(*base.Module,int32,int32,int32))(m,l0,5,l3)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
goto b
N:fu=Fn31681(m,l0,l3)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
cs=int64(*_i32(a,uint32(l0+l1<<2)+4))
dS= *_i32(a,uint32(l0))
dT= *_i32(a,uint32(dS)+64)
dU=m.T0[dT].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
a7=dU+1
au=base.I64_rem_s(cs+base.I64_extend_i32_s(l2),base.I64_extend_i32_s(a7))
if au<0{goto aL
}
ct=au
aM:J=base.F64_add(fu,base.F64_convert_i64_s((ct-cs)*3600000))
dW= *_i32(a,uint32(l3))
if dW<=0{goto aN
}
j:goto b
F:dI= *_i32(a,uint32(l0))
dJ= *_i32(a,uint32(dI)+84)
P=m.T0[dJ].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l3)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
dL= *_i32(a,uint32(l0))
dM= *_i32(a,uint32(dL)+88)
dN=m.T0[dM].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l3)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
dP= *_i32(a,uint32(l3))
if 0<dP{goto b
}
fs=int64(*_i32(a,uint32(l0+l1<<2)+4))
cq=base.I64_extend_i32_s(dN-P+1)
cr=base.I64_rem_s(base.I64_extend_i32_s(l2)+(fs-base.I64_extend_i32_s(P)),cq)
Fn31688(m,l0,l1,P+base.I32_wrap_i64(cr>>63&cq+cr))
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
goto b
aL:ct=base.I64_extend_i32_s(a7+base.I32_wrap_i64(au))
goto aM
aO: *_i32(a,uint32(l3))=1
goto j
aN:c6=float64(1.838821689216e+17)
if base.F64_gt(J,c6)!=0{goto aP
}
c7=float64(-1.84303902528e+17)
if base.F64_lt(J,c7)!=0{goto aQ
}
dX=Fn34592(m,J)
a=m.M
if dX!=0{goto aO
}
dY=int32(*_u8(a,uint32(l0)+140))
aW=J
Q=dY
p: *_f64(a,uint32(l0)+128)=aW
dZ=Q&240|9
*_u8(a,uint32(l0)+140)=uint8(dZ)
base.MemoryFill(m,l0+4,int32(0),int32(120))
d0=2
*_u8(a,uint32(l0)+124)=uint8(d0)
goto j
aP:a8=int32(*_u8(a,uint32(l0)+140))
if a8&16!=0{aW=c6
Q=a8
goto p
}
*_i32(a,uint32(l3))=1
goto j
aQ:a9=int32(*_u8(a,uint32(l0)+140))
if a9&16!=0{aW=c7
Q=a9
goto p
}
*_i32(a,uint32(l3))=1
goto j
aH: *_i32(a,uint32(l3))=1
goto b
aR:if R!=0{d=bc
goto c
}
ej= *_i32(a,uint32(l0))
ek= *_i32(a,uint32(ej)+132)
el=m.T0[ek].(func(*base.Module,int32)int32)(m,l0)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if el!=0{goto k
}
en= *_i32(a,uint32(b)+8)
d=en
goto c
aI:bc= *_i32(a,uint32(b)+8)
if bc<=0{goto aR
}
goto aJ
aK:if c<=0{goto aS
}
if c<=o{d=c
goto c
}
be=1
ei=base.I32_rem_s(c-be,o)
bf=ei+be
*_i32(a,uint32(b)+8)=bf
d=bf
goto c
aS:eh=base.I32_rem_s(c,o)
bd=eh+o
*_i32(a,uint32(b)+8)=bd
d=bd
goto c
aG: *_i32(a,uint32(l3))=1
goto b
av:T=S+bi
goto aw
ax:V=U+bk
goto ay
az:bl=8
goto aA
aB: *_i32(a,uint32(l3))=5
goto b
aC:X=bo
goto aD
aE:br=X
goto aF
ak:Z=Y+bs
goto al
am:ab=aa+bu
goto an
ao:bv=8
goto ap
aq: *_i32(a,uint32(l3))=5
goto b
ar:ad=by
goto as
at:bB=ad
goto au
ag:cz=h<<1
if uint64(cz)<=uint64(av){goto aT
}
bD=base.I32_wrap_i64(int64(uint64(p)>>52))&2047
if ae==0{goto aU
}
x=ae
aw=h&4503599627370495|4503599627370496
aV:if bD==0{goto aW
}
y=bD
ax=p&4503599627370495|4503599627370496
aX:if y<x{goto aY
}
aA=aw
ah=x
aZ:aB=aA-ax
if aB<0{G=aA
goto q
}
if aB!=0{G=aB
goto q
}
e=base.F64_mul(k,float64(0))
goto h
aT:if av==cz{goto a0
}
da=k
a1:e=da
goto h
a0:da=base.F64_mul(k,float64(0))
goto a1
aU:bE=0
cA=h<<12
if 0<=cA{goto a2
}
af=bE
a3:x=af
aw=h<<(uint(base.I64_extend_i32_u(1-af))%64)
goto aV
a2:cB=cA
bF=bE
a4:bG=bF-1
cC=cB<<1
if 0<=cC{cB=cC
bF=bG
goto a4
}
af=bG
goto a3
aW:bH=0
cD=p<<12
if 0<=cD{goto a5
}
ag=bH
a6:y=ag
ax=p<<(uint(base.I64_extend_i32_u(1-ag))%64)
goto aX
a5:cE=cD
bI=bH
a7:bJ=bI-1
cF=cE<<1
if 0<=cF{cE=cF
bI=bJ
goto a7
}
ag=bJ
goto a6
aY:ay=aw
bK=x
a8:az=ay-ax
if az<0{cG=ay
goto r
}
if az!=0{cG=az
goto r
}
e=base.F64_mul(k,float64(0))
goto h
a9:aA=cH
ah=y
goto aZ
r:cH=cG<<1
bL=bK-1
if y<bL{ay=cH
bK=bL
goto a8
}
goto a9
q:if uint64(G)<=4503599627370495{goto ba
}
aD=G
z=ah
bb:if 0<z{goto bc
}
cJ=int64(uint64(aD)>>(uint(base.I64_extend_i32_u(1-z))%64))
bd:e=base.F64_reinterpret_i64(cJ|h&int64(-9223372036854775807-1))
goto h
ba:aC=G
bM=ah
be:bN=bM-1
cI=aC<<1
if uint64(aC)<2251799813685248{aC=cI
bM=bN
goto be
}
aD=cI
z=bN
goto bb
bc:cJ=aD-4503599627370496|base.I64_extend_i32_u(z)<<52
goto bd
ah:db=base.F64_add(e,s)
goto ai
bf: *_i32(a,uint32(l3))=1
goto i
aj:dc=float64(1.838821689216e+17)
if base.F64_gt(K,dc)!=0{goto bg
}
dd=float64(-1.84303902528e+17)
if base.F64_lt(K,dd)!=0{goto bh
}
eW=Fn34592(m,K)
a=m.M
if eW!=0{goto bf
}
eX=int32(*_u8(a,uint32(l0)+140))
aY=K
ai=eX
s: *_f64(a,uint32(l0)+128)=aY
eY=ai&240|9
*_u8(a,uint32(l0)+140)=uint8(eY)
base.MemoryFill(m,l0+4,int32(0),int32(120))
eZ=2
*_u8(a,uint32(l0)+124)=uint8(eZ)
goto i
bg:bO=int32(*_u8(a,uint32(l0)+140))
if bO&16!=0{aY=dc
ai=bO
goto s
}
*_i32(a,uint32(l3))=1
goto i
bh:bP=int32(*_u8(a,uint32(l0)+140))
if bP&16!=0{aY=dd
ai=bP
goto s
}
*_i32(a,uint32(l3))=1
goto i
Y:e1=int32(*_u16(a,uint32(l0)+141))
bQ=int32(uint32(e1)>>3)&15
goto Z
aa:bR=aj+7
goto ab
ac:cK=i<<1
if uint64(cK)<=uint64(aE){goto bi
}
bT=base.I32_wrap_i64(int64(uint64(q)>>52))&2047
if ak==0{goto bj
}
A=ak
aF=i&4503599627370495|4503599627370496
bk:if bT==0{goto bl
}
B=bT
aG=q&4503599627370495|4503599627370496
bm:if B<A{goto bn
}
aJ=aF
an=A
bo:aK=aJ-aG
if aK<0{H=aJ
goto t
}
if aK!=0{H=aK
goto t
}
f=base.F64_mul(l,float64(0))
goto f
bi:if aE==cK{goto bp
}
dh=l
bq:f=dh
goto f
bp:dh=base.F64_mul(l,float64(0))
goto bq
bj:bU=0
cL=i<<12
if 0<=cL{goto br
}
al=bU
bs:A=al
aF=i<<(uint(base.I64_extend_i32_u(1-al))%64)
goto bk
br:cM=cL
bV=bU
bt:bW=bV-1
cN=cM<<1
if 0<=cN{cM=cN
bV=bW
goto bt
}
al=bW
goto bs
bl:bX=0
cO=q<<12
if 0<=cO{goto bu
}
am=bX
bv:B=am
aG=q<<(uint(base.I64_extend_i32_u(1-am))%64)
goto bm
bu:cP=cO
bY=bX
bw:bZ=bY-1
cQ=cP<<1
if 0<=cQ{cP=cQ
bY=bZ
goto bw
}
am=bZ
goto bv
bn:aH=aF
b0=A
bx:aI=aH-aG
if aI<0{cR=aH
goto u
}
if aI!=0{cR=aI
goto u
}
f=base.F64_mul(l,float64(0))
goto f
by:aJ=cS
an=B
goto bo
u:cS=cR<<1
b1=b0-1
if B<b1{aH=cS
b0=b1
goto bx
}
goto by
t:if uint64(H)<=4503599627370495{goto bz
}
aM=H
C=an
bA:if 0<C{goto bB
}
cU=int64(uint64(aM)>>(uint(base.I64_extend_i32_u(1-C))%64))
bC:f=base.F64_reinterpret_i64(cU|i&int64(-9223372036854775807-1))
goto f
bz:aL=H
b2=an
bD:b3=b2-1
cT=aL<<1
if uint64(aL)<2251799813685248{aL=cT
b2=b3
goto bD
}
aM=cT
C=b3
goto bA
bB:cU=aM-4503599627370496|base.I64_extend_i32_u(C)<<52
goto bC
ad:di=base.F64_add(f,float64(6.048e+08))
goto ae
bE: *_i32(a,uint32(l3))=1
goto g
af:dj=float64(1.838821689216e+17)
if base.F64_gt(N,dj)!=0{goto bF
}
dk=float64(-1.84303902528e+17)
if base.F64_lt(N,dk)!=0{goto bG
}
e3=Fn34592(m,N)
a=m.M
if e3!=0{goto bE
}
e4=int32(*_u8(a,uint32(l0)+140))
aZ=N
ao=e4
v: *_f64(a,uint32(l0)+128)=aZ
e5=ao&240|9
*_u8(a,uint32(l0)+140)=uint8(e5)
base.MemoryFill(m,l0+4,int32(0),int32(120))
e6=2
*_u8(a,uint32(l0)+124)=uint8(e6)
goto g
bF:b4=int32(*_u8(a,uint32(l0)+140))
if b4&16!=0{aZ=dj
ao=b4
goto v
}
*_i32(a,uint32(l3))=1
goto g
bG:b5=int32(*_u8(a,uint32(l0)+140))
if b5&16!=0{aZ=dk
ao=b5
goto v
}
*_i32(a,uint32(l3))=1
goto g
U:cV=j<<1
if uint64(cV)<=uint64(aN){goto bH
}
ca=base.I32_wrap_i64(int64(uint64(r)>>52))&2047
if ap==0{goto bI
}
D=ap
aO=j&4503599627370495|4503599627370496
bJ:if ca==0{goto bK
}
E=ca
aP=r&4503599627370495|4503599627370496
bL:if E<D{goto bM
}
aS=aO
as=D
bN:aT=aS-aP
if aT<0{I=aS
goto w
}
if aT!=0{I=aT
goto w
}
g=base.F64_mul(n,float64(0))
goto d
bH:if aN==cV{goto bO
}
do=n
bP:g=do
goto d
bO:do=base.F64_mul(n,float64(0))
goto bP
bI:cb=0
cW=j<<12
if 0<=cW{goto bQ
}
aq=cb
bR:D=aq
aO=j<<(uint(base.I64_extend_i32_u(1-aq))%64)
goto bJ
bQ:cX=cW
cc=cb
bS:cd=cc-1
cY=cX<<1
if 0<=cY{cX=cY
cc=cd
goto bS
}
aq=cd
goto bR
bK:ce=0
cZ=r<<12
if 0<=cZ{goto bT
}
ar=ce
bU:E=ar
aP=r<<(uint(base.I64_extend_i32_u(1-ar))%64)
goto bL
bT:c0=cZ
cf=ce
bV:cg=cf-1
c1=c0<<1
if 0<=c1{c0=c1
cf=cg
goto bV
}
ar=cg
goto bU
bM:aQ=aO
ch=D
bW:aR=aQ-aP
if aR<0{c2=aQ
goto x
}
if aR!=0{c2=aR
goto x
}
g=base.F64_mul(n,float64(0))
goto d
bX:aS=c3
as=E
goto bN
x:c3=c2<<1
ci=ch-1
if E<ci{aQ=c3
ch=ci
goto bW
}
goto bX
w:if uint64(I)<=4503599627370495{goto bY
}
aV=I
F=as
bZ:if 0<F{goto b0
}
c5=int64(uint64(aV)>>(uint(base.I64_extend_i32_u(1-F))%64))
b1:g=base.F64_reinterpret_i64(c5|j&int64(-9223372036854775807-1))
goto d
bY:aU=I
cj=as
b2:ck=cj-1
c4=aU<<1
if uint64(aU)<2251799813685248{aU=c4
cj=ck
goto b2
}
aV=c4
F=ck
goto bZ
b0:c5=aV-4503599627370496|base.I64_extend_i32_u(F)<<52
goto b1
V:dp=base.F64_add(g,t)
goto W
b3: *_i32(a,uint32(l3))=1
goto e
X:dq=float64(1.838821689216e+17)
if base.F64_gt(O,dq)!=0{goto b4
}
dr=float64(-1.84303902528e+17)
if base.F64_lt(O,dr)!=0{goto b5
}
ff=Fn34592(m,O)
a=m.M
if ff!=0{goto b3
}
fg=int32(*_u8(a,uint32(l0)+140))
a1=O
at=fg
y: *_f64(a,uint32(l0)+128)=a1
fh=at&240|9
*_u8(a,uint32(l0)+140)=uint8(fh)
base.MemoryFill(m,l0+4,int32(0),int32(120))
fi=2
*_u8(a,uint32(l0)+124)=uint8(fi)
goto e
b4:cl=int32(*_u8(a,uint32(l0)+140))
if cl&16!=0{a1=dq
at=cl
goto y
}
*_i32(a,uint32(l3))=1
goto e
b5:cm=int32(*_u8(a,uint32(l0)+140))
if cm&16!=0{a1=dr
at=cm
goto y
}
*_i32(a,uint32(l3))=1
goto e
T: *_i32(a,uint32(l3))=1
goto b
}
func Fn32526(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ap,aq,ar,y,as,at,au,av,b,aw,i,L,j,ax,n,N int32
var s,O,ay,P,Q,R,c,g,h,S,az,aA,z,o,t,k int32
var A,e,B,T,aB,aC,aD,aE,aF,U,C,aG,aH,V,aI,aJ int32
var W,X,aK,aL,D,aM,aN,Y,E,aO,aP,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,Z,a5,aa,ab,a6,a7 int32
var ac,ad,F,a8,a9,ba,bb,bc,bd,be,bf,G,H,bg,d,bh int32
var ae,u,bi,f,I,v,bj,af,bk,bl,bm,bn,bo,bp,bq,br int32
var w,x,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,ag int32
var bF,bG,bH,bI,bJ,bK,bL,bM,p,bN,l,bO,ah,bP,bQ,bR int32
var bS,bT,ai,bU,bV,bW,bX,aj,ak,J,bY,bZ,al,b0,b1,K int32
var b2 int32
var q,am,an,b3,b4,ao,r,b5,b6,b7,b8 int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aK,aM,aQ,aY,a0,a2,a6,ba,bi,bk,bs,bu,bx,bz,bB,bD
_,_,_,_,_=bP,bS,bU,bW,bY
ap=m.G0
aq=m.G4
if ap-aq<65536{goto i
}
ar=m.G0
m.G0=ar-32
y= *_i32(a,uint32(l0)+12)
if y!=0{goto j
}
k:av=m.G0
b=av-352
m.G0=b
aw= *_i32(a,uint32(l2)+396)
if aw==0{goto l
}
i= *_i32(a,uint32(l0)+16)
if 67108863<uint32(i){goto m
}
L=i<<6|4
n:j=Fn34278(m,L)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if j!=0{goto o
}
b1= *_i32(a,uint32(l3))
if b1<=0{goto p
}
q:K=l2+204
d:m.G0=b+352
*_i32(a,uint32(l2)+180)=K
b2=m.G0
m.G0=b2+32
return
i:base.Wasm_trap_unreachable()
for{}
j:as= *_i32(a,uint32(y))
at= *_i32(a,uint32(as)+8)
m.T0[at].(func(*base.Module,int32,int32,int32,int32))(m,y,l1,l2,l3)
a=m.M
au=m.ExcPending
if au==0{goto k
}
a:return
l: *_i32(a,uint32(l3))=16
K=l2+204
goto d
m:L= -1
goto n
o: *_i32(a,uint32(j))=i
n=j+4
if i==0{goto e
}
N=i&7
if N!=0{goto r
}
R=n
s:if uint32((i-1)&67108863)<7{goto e
}
c=R
t:g=2
*_u16(a,uint32(c+452))=uint16(g)
h=26254004
*_i32(a,uint32(c+448))=h
*_u16(a,uint32(c+388))=uint16(g)
*_i32(a,uint32(c+384))=h
*_u16(a,uint32(c+324))=uint16(g)
*_i32(a,uint32(c+320))=h
*_u16(a,uint32(c+260))=uint16(g)
*_i32(a,uint32(c+256))=h
*_u16(a,uint32(c+196))=uint16(g)
*_i32(a,uint32(c+192))=h
*_u16(a,uint32(c+132))=uint16(g)
*_i32(a,uint32(c+128))=h
*_u16(a,uint32(c+68))=uint16(g)
*_i32(a,uint32(c- -64))=h
*_u16(a,uint32(c+4))=uint16(g)
*_i32(a,uint32(c))=h
S=c+512
if S!=n+i<<6{c=S
goto t
}
e:az= *_i32(a,uint32(l3))
if az<=0{goto u
}
aj=l2+204
v:ak= *_i32(a,uint32(j))
if ak!=0{goto w
}
x:Fn33742(m,j)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
K=aj
goto d
r:s=n
O=N
y:ay=2
*_u16(a,uint32(s+4))=uint16(ay)
*_i32(a,uint32(s))=26254004
P=s- -64
Q=O-1
if Q!=0{s=P
O=Q
goto y
}
R=P
goto s
u:aA= *_i32(a,uint32(l2)+396)
if 0<aA{goto z
}
A:bG=2
*_u16(a,uint32(b)+292)=uint16(bG)
*_i32(a,uint32(b)+288)=26254004
bH= *_i32(a,uint32(l0)+264)
bI= *_i32(a,uint32(l0)+16)
Fn32267(m,bH,n,bI,b+288,l3)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK=2
*_u16(a,uint32(b)+144)=uint16(bK)
*_i32(a,uint32(b)+140)=26254004
Fn34828(m,b+136,b+288,0,1,l3)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *_i32(a,uint32(l3))
if 0<bM{goto B
}
p=b+28
*_i32(a,uint32(p)+8)=5
*_i32(a,uint32(p)+4)=2
*_i32(a,uint32(p))=l0+4
bN= *_i32(a,uint32(p)+8)
*_i32(a,uint32(b)+8)=bN
b5= *_i64(a,uint32(p))
*_i64(a,uint32(b))=b5
l=Fn32577(m,b+40,b+136,0,b)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
ah=l+4
bP=Fn35529(m,l2+244,ah)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i32(a,uint32(l))=25857368
bR= *_i32(a,uint32(l)+92)
*_i32(a,uint32(l2)+332)=bR
b6= *_i64(a,uint32(l)+84)
*_i64(a,uint32(l2)+324)=b6
b7= *_i64(a,uint32(l)+76)
*_i64(a,uint32(l2)+316)=b7
b8= *_i64(a,uint32(l)+68)
*_i64(a,uint32(l2)+308)=b8
bS=Fn35521(m,ah)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
ai=l2+240
C:bU=Fn34827(m,b+136)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW=Fn35521(m,b+288)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
aj=ai
goto v
z:z=0
o=z
t=n
k=z
A=z
D:e=b+288
q=0
*_i64(a,uint32(e)+8)=q
B=0
*_u8(a,uint32(e)+4)=uint8(B)
*_u16(a,uint32(e)+16)=uint16(B)
*_i64(a,uint32(e)+24)=q
*_i64(a,uint32(e)+32)=q
*_i64(a,uint32(e)+40)=q
*_i64(a,uint32(e)+48)=q
*_u16(a,uint32(e)+56)=uint16(B)
*_i32(a,uint32(e))=25855028
T= *_i32(a,uint32(l2)+352)
if o!=0{goto E
}
aC= *_i32(a,uint32(l2)+392)
if o==aC{goto b
}
b3= *_i64(a,uint32(T))
ao=b3
F:Fn32409(m,e,ao)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Z= *_i32(a,uint32(l0)+8)
if Z==0{goto G
}
Fn33117(m,b+40,Z,e)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
aa=Fn33534(m,b+40)
a=m.M
if aa<0{goto H
}
ab=aa
I:a6=Fn35521(m,b+40)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
ac=ab
J:ad= *_i32(a,uint32(l0)+20)
F=Fn35514(m,b+136,ad+ac<<6+k)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=int32(*_u8(a,uint32(b)+140))
if a9&1==0{goto f
}
ba=Fn35527(m,F,ad+k+320)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc=int32(*_u8(a,uint32(b)+140))
if bc&1==0{goto f
}
*_i32(a,uint32(l3))=5
f:bd=2
*_u16(a,uint32(b)+48)=uint16(bd)
*_i32(a,uint32(b)+44)=26254004
Fn34828(m,b+40,F,0,1,l3)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf=2
*_u16(a,uint32(b)+228)=uint16(bf)
*_i32(a,uint32(b)+224)=26254004
*_i32(a,uint32(b)+216)=26254056
*_i32(a,uint32(b)+220)=b+224
G=b+204
H=0
bg= *_i32(a,uint32(l3))
if H<bg{w=H
x=1
goto c
}
d=Fn34278(m,368)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if d==0{goto K
}
u=0
*_i32(a,uint32(d))=25842336
bi=Fn32068(m,d+4)
a=m.M
*_i32(a,uint32(d)+280)=u
*_u8(a,uint32(d)+148)=uint8(u)
*_i32(a,uint32(d)+144)=8
*_i32(a,uint32(d)+140)=d+152
*_u8(a,uint32(d)+136)=uint8(u)
*_i32(a,uint32(d))=25858020
f=d+288
r=0
*_i64(a,uint32(f)+8)=r
I=0
*_u8(a,uint32(f)+4)=uint8(I)
*_u16(a,uint32(f)+16)=uint16(I)
*_i64(a,uint32(f)+24)=r
*_i64(a,uint32(f)+32)=r
*_i64(a,uint32(f)+40)=r
*_i64(a,uint32(f)+48)=r
*_u16(a,uint32(f)+56)=uint16(I)
*_i32(a,uint32(f))=25855028
v=d+352
bj=17
*_u8(a,uint32(v)+10)=uint8(bj)
af=0
*_u16(a,uint32(v)+8)=uint16(af)
*_i32(a,uint32(v)+4)=af
*_i32(a,uint32(v))=25849780
*_i32(a,uint32(d)+364)=9844351
bk=Fn32396(m,f,e)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn32450(m,l0+24,d,l3)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(l3))
if bn<=0{w=d
x=u
goto c
}
bo= *_i32(a,uint32(d))
bp= *_i32(a,uint32(bo)+4)
m.T0[bp].(func(*base.Module,int32))(m,d)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(l3))
w=0
x=br
c: *_i32(a,uint32(G)+8)=x
*_i32(a,uint32(G)+4)=w
*_i32(a,uint32(G))=25857988
bs=Fn32257(m,b+204,b+216,l3)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu=Fn32621(m,b+204)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Fn34829(m,b+40,b+224,t,l3)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx=Fn35521(m,b+224)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz=Fn34827(m,b+40)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=Fn35521(m,F)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
L:bD=Fn32393(m,e)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
ag=o+1
bF= *_i32(a,uint32(l2)+396)
if ag<bF{o=ag
t=t- -64
k=k+768
A=A+8
goto D
}
goto A
b:U= *_i32(a,uint32(l0)+8)
C=Fn32395(m,b+136,l1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn32696(m,l2+96,C,l3)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
V=5
if U==0{D=V
goto g
}
aI= *_i32(a,uint32(l3))
if 0<aI{D=V
goto g
}
Fn33117(m,b+40,U,C)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
W=Fn33534(m,b+40)
a=m.M
if W<0{goto M
}
X=W
N:aK=Fn35521(m,b+40)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
D=X
g:aM=Fn32393(m,C)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Y= *_i32(a,uint32(l0)+20)
E=Fn35514(m,b+136,Y+D<<6+k)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=int32(*_u8(a,uint32(b)+140))
if aP&1==0{goto h
}
aQ=Fn35527(m,E,Y+k+320)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=int32(*_u8(a,uint32(b)+140))
if aS&1==0{goto h
}
*_i32(a,uint32(l3))=5
h:aT=2
*_u16(a,uint32(b)+48)=uint16(aT)
*_i32(a,uint32(b)+44)=26254004
Fn34828(m,b+40,E,0,1,l3)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(b)+208)=3
*_i32(a,uint32(b)+204)=25856446
aV=2
*_u16(a,uint32(b)+228)=uint16(aV)
*_i32(a,uint32(b)+224)=26254004
b4= *_i64(a,uint32(b)+204)
*_i64(a,uint32(b)+16)=b4
Fn35561(m,b+224,b+16)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn34829(m,b+40,b+224,t,l3)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY=Fn35521(m,b+224)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=Fn34827(m,b+40)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=Fn35521(m,E)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto L
O:aD=int32(*_u8(a,uint32(l1)+16))
if aD&1==0{goto b
}
aE=int32(*_u8(a,uint32(l1)+16))
aF=aE^1
*_u8(a,uint32(l1)+16)=uint8(aF)
goto b
E:aB= *_i32(a,uint32(l2)+392)
if o==aB{goto O
}
am= *_i64(a,uint32(T+A))
an=am>>63
ao=am^an-an
goto F
M:X=5
goto N
G:ac=5
goto J
H:ab=5
goto I
K:ae=7
*_i32(a,uint32(l3))=ae
w=H
x=ae
goto c
B:ai=l2+204
goto C
w:J=ak<<6
P:bY=Fn35521(m,J+(j-60))
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
al=J+ -64
if al!=0{J=al
goto P
}
goto x
p: *_i32(a,uint32(l3))=7
goto q
}
func Fn33231(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var dy,c,dz,dA,bJ,dB,bK,bL,dC,aB,aC,dD,aD,i,bM,t int32
var b,P,d,dE,u,dF,bN,dG,dH,dI,dJ,dK,dL,v,dM,bO int32
var dN,dO,dP,bP,dQ,dR,dS,bQ,dT,dU,w,dV,dW,l,dX,dY int32
var dZ,d0,d1,d2,bR,aE,d3,d4,n,d5,d6,bS,bT,aF,d7,Q int32
var d8,d9,ea,eb,ec,ed,bU,ee,bV,ef,bW,aG,eg,aH,bX,eh int32
var bY,ei,ej,bZ,ek,el,em,en,eo,ep,eq,b0,b1,er,b2,es int32
var b3,aI,et,aJ,b4,eu,b5,ev,R,b6,b7,ew,b8,b9,ex,ca int32
var S,aK,cb,cc,aL,j,cd,o,ey,x,ez,ce,aM,cf,eA,f int32
var eB,y,eC,cg,aN,T,eD,z,ch,ci,aO,U,V,W,X,cj int32
var ck,Y,Z,aP,aa,cl,aQ,eE,aR,ab,aS,aT,A,ac,aU,aV int32
var ad,cm,cn,co,aW,aX,aY,aZ,a0,B,cp,cq,cr,cs,eF,ct int32
var cu,eG,eH,eI,eJ,eK,eL,eM,a1,a2,eN,cv,a3,cw,ae,cx int32
var cy,cz,eO,cA,cB,eP,cC,af,a4,cD,cE,a5,cF,p,eQ,C int32
var eR,cG,a6,cH,eS,g,eT,D,eU,cI,a7,ag,eV,E,cJ,cK int32
var a8,ah,ai,aj,ak,cL,cM,al,am,a9,an,cN,ba,eW,bb,ao int32
var bc,bd,F,ap,be,bf,aq,cO,cP,cQ,bg,bh,bi,bj,bk,G int32
var cR,cS,cT,cU,eX,cV,ar,cW,eY,eZ,e0,e1,e2,e3,cX,e4 int32
var e5,bl,q,e6,e7,e8,e9,cY,fa,fb,fc,cZ,fd,fe,H,as int32
var c0,ff,fg,fh,fi,c1,at,c2,fj,fk,fl,fm,I,c3,fn,fo int32
var c4,bm,bn,fp,fq,fr,au,fs,ft,av,fu,fv,fw,fx,fy,fz int32
var fA,fB,c5,bo,fC,fD,fE,bp,c6,bq,br,fF,fG,fH,aw,c7 int32
var k,fI,e,fJ,c8,c9,fK,fL,da,fM,db,dc,fN,fO,dd,fP int32
var de,df,fQ,fR,fS,fT,fU,fV,J,ax,K,fW,dg,r,fX,fY int32
var fZ,f0,f1,f2,bs,f3,f4,f5,h,bt,dh,bu,f6,ay,f7,bv int32
var bw,f8,L,di,bx,dj,f9,by,az,bz,dk,dl,dm,s,ga,dn int32
var bA,gb,N,gc,bB,bC,do,dp,bD,dq,bE,dr,ds,dt,du,dv int32
var O,bF,aA,gd,ge,bG,gf,gg,gh,bH,dw,gi,gj,gk,gl,gm int32
var gn,gp,bI,gq,gr,gs,gt,dx,gu,gv,gw,gx int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ec,ep,eK,e2,e4,fv,fA,fQ,fY,gi,gk,gn,gq,gs,gu,gw
dy=m.G0
c=dy-208
m.G0=c
dz= *_i32(a,uint32(l4))
if 0<dz{goto c
}
dA=int32(*_u16(a,uint32(l2)+4))
if uint32(dA)<=31{goto R
}
bJ= *_i32(a,uint32(l0)+16)
if bJ!=0{goto S
}
T: *_i32(a,uint32(l4))=27
c:m.G0=c+208
return
R: *_i32(a,uint32(l4))=1
goto c
U:bK=1
bL=0
dC= *_i32(a,uint32(l2)+8)
aB=int32(*_i16(a,uint32(l2)+4))
if aB<bL{goto V
}
aC=aB>>5
W:if uint32(aC)<=uint32(bL){t=65535
goto d
}
dD= *_i32(a,uint32(l2)+16)
if aB&2!=0{goto X
}
aD=dD
Y:i=int32(*_u16(a,uint32(aD+0)))
if i&63488!=55296{t=i
goto d
}
if i&1024==0{goto Z
}
t=i
d:b=t
aa:if uint32(b)<65536{goto ab
}
P=2
ac:d= *_i32(a,uint32(l0)+16)
dE= *_i32(a,uint32(d)+4)
if dE!=0{goto ad
}
bO= *_i32(a,uint32(d)+8)
if bO!=0{goto ae
}
if 1114112<=uint32(b){goto af
}
l= *_i32(a,uint32(d)+52)
dX= *_i32(a,uint32(l)+uint32(_consts[277]))
if dX<=b{goto ag
}
d1= *_i32(a,uint32(l)+uint32(_consts[278]))
if b&2096128==55296{goto ah
}
d2= *_i32(a,uint32(l+int32(uint32(b)>>9)&8388604))
bR=d2+int32(uint32(b)>>5)&63
ai:aE=2
d3= *_i32(a,uint32(l+bR<<(uint(aE)%32)+2176))
d4= *_i32(a,uint32(d1+d3<<(uint(aE)%32)+b&31<<(uint(aE)%32)))
n=d4
e:d5=int32(*_u16(a,uint32(l1)+4))
if uint32(d5)<=31{goto aj
}
aF=bK
ak:d7=int32(*_u8(a,uint32(l0)+609))
if d7!=0{goto al
}
am:if n==192{goto an
}
I=n
ao:c3=I&207
if aF!=0{goto ap
}
if c3==199{goto aq
}
ar:fn= *_i32(a,uint32(l0)+16)
Fn35851(m,fn,b,l3,l4)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
u:gm=1
*_u8(a,uint32(l0)+608)=uint8(gm)
goto c
S:dB= *_i32(a,uint32(bJ)+52)
if base.B2i32(dB==0)==0{goto U
}
goto T
V:aC=dC
goto W
X:aD=l2+6
goto Y
Z:if 1==aC{t=i
goto d
}
bM=int32(*_u16(a,uint32(aD+2)))
if bM&64512!=56320{t=i
goto d
}
b=i<<10+bM-56613888
goto aa
ab:P=bK
goto ac
ad:u= *_i32(a,uint32(d))
if uint32(b)<=55295{goto as
}
if uint32(b)<=65535{goto at
}
if 1114112<=uint32(b){goto au
}
dI= *_i32(a,uint32(d)+32)
if dI<=b{goto av
}
dK=int32(*_u16(a,uint32(u+int32(uint32(b)>>10)&4194302)+uint32(_consts[279])))
dL=int32(*_u16(a,uint32(u+int32(uint32(b)>>4)&126+dK<<1)))
v=b&31+dL<<2
f:dM=int32(*_u16(a,uint32(u+v<<1)))
n=dM
goto e
as:dF=int32(*_u16(a,uint32(u+int32(uint32(b)>>4)&268435454)))
v=b&31+dF<<2
goto f
at:if uint32(b)<56320{goto aw
}
bN=0
ax:dG=int32(*_u16(a,uint32(u+bN+int32(uint32(b)>>4)&268435454)))
v=b&31+dG<<2
goto f
aw:bN=640
goto ax
au:dH= *_i32(a,uint32(d)+12)
v=dH+128
goto f
av:dJ= *_i32(a,uint32(d)+36)
v=dJ
goto f
ae:if uint32(b)<=55295{goto ay
}
if uint32(b)<=65535{goto az
}
if 1114111<uint32(b){w=128
goto g
}
dR= *_i32(a,uint32(d)+32)
if dR<=b{goto aA
}
bQ= *_i32(a,uint32(d))
dT=int32(*_u16(a,uint32(bQ+int32(uint32(b)>>10)&4194302)+uint32(_consts[279])))
dU=int32(*_u16(a,uint32(bQ+int32(uint32(b)>>4)&126+dT<<1)))
w=b&31+dU<<2
g:dV= *_i32(a,uint32(bO+w<<2))
n=dV
goto e
ay:dN= *_i32(a,uint32(d))
dO=int32(*_u16(a,uint32(dN+int32(uint32(b)>>4)&268435454)))
w=b&31+dO<<2
goto g
az:dP= *_i32(a,uint32(d))
if uint32(b)<56320{goto aB
}
bP=0
aC:dQ=int32(*_u16(a,uint32(dP+bP+int32(uint32(b)>>4)&268435454)))
w=b&31+dQ<<2
goto g
aB:bP=640
goto aC
aA:dS= *_i32(a,uint32(d)+36)
w=dS
goto g
af:dW= *_i32(a,uint32(d)+28)
n=dW
goto e
ag:dY= *_i32(a,uint32(l)+uint32(_consts[278]))
dZ= *_i32(a,uint32(l)+uint32(_consts[280]))
d0= *_i32(a,uint32(dY+dZ<<2-16))
n=d0
goto e
ah:bR=int32(uint32(b)>>5)+320
goto ai
aj:d6= *_i32(a,uint32(l2)+8)
bS=int32(*_i16(a,uint32(l2)+4))
if bS<0{goto aD
}
bT=bS>>5
aE:aF=base.B2i32(P<bT)
goto ak
aD:bT=d6
goto aE
h:gu=Fn35521(m,e)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
gw=Fn35521(m,k)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
goto c
v: *_i32(a,uint32(l4))=dx
goto h
b:gs=Fn35521(m,c+144)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
goto c
n: *_i32(a,uint32(l4))=bI
gq=Fn35521(m,c)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
goto b
aF: *_i32(a,uint32(l4))=16
goto b
w: *_i32(a,uint32(l4))=16
gn=Fn35521(m,c)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
goto b
al:Q=Fn34497(m,l4)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
*_i32(a,uint32(c)+144)=26254004
d9=2
*_u16(a,uint32(c)+148)=uint16(d9)
ea= *_i32(a,uint32(Q))
eb= *_i32(a,uint32(ea)+12)
ec=m.T0[eb].(func(*base.Module,int32,int32,int32,int32)int32)(m,Q,l2,c+144,l4)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
bU=int32(*_u16(a,uint32(l2)+4))
if bU&1!=0{goto aG
}
bV=int32(*_u16(a,uint32(c)+148))
if bV&1!=0{goto b
}
ef= *_i32(a,uint32(l2)+8)
bW=base.I32_extend16_s(bU)
if bW<0{goto aH
}
aG=bW>>5
aI:eg= *_i32(a,uint32(c)+152)
aH=base.I32_extend16_s(bV)
if aH<0{goto aJ
}
bX=aH>>5
aK:if aG!=bX{goto b
}
eh= *_i32(a,uint32(c)+160)
if aH&2!=0{goto aL
}
bY=eh
aM:ei= *_i32(a,uint32(l2)+16)
ej=int32(*_u16(a,uint32(l2)+4))
if ej&2!=0{goto aN
}
bZ=ei
aO:ek=Fn37983(m,bZ,bY,aG<<1)
a=m.M
if base.B2i32(ek==0)==0{goto b
}
aP:el=int32(*_u16(a,uint32(l1)+4))
if 32<=uint32(el){goto aQ
}
aR:eM= *_i32(a,uint32(l2)+8)
a1=int32(*_i16(a,uint32(l2)+4))
if a1<0{goto aS
}
a2=a1>>5
aT:if a2<=P{goto x
}
eN= *_i32(a,uint32(l2)+16)
if a1&2!=0{goto aU
}
cv=eN
aV:a3=cv
cw=a2
aW:ae=int32(*_u16(a,uint32(a3)))
if uint32((ae+21504)&65535)<11172{goto i
}
if uint32((ae-4519)&65535)<28{goto i
}
if uint32((ae-4352)&65535)<19{goto i
}
if uint32((ae-4449)&65535)<=20{goto i
}
cx=cw-1
if cx!=0{a3=a3+2
cw=cx
goto aW
}
cy=0
cz=2147483647
eO= *_i32(a,uint32(l2)+16)
cA=int32(*_u16(a,uint32(l2)+4))
if cA&2!=0{goto aX
}
cB=eO
aY:eP= *_i32(a,uint32(l2)+8)
cC=base.I32_extend16_s(cA)
if cC<0{goto aZ
}
af=cC>>5
a0:if cy<af{goto a1
}
a4=af
a2:cD=af-a4
if cz<cD{goto a3
}
cE=cD
a4:a5=Fn35775(m,cB+a4<<1,cE)
a=m.M
cF=32
p=0
eQ=m.G0
C=eQ-16
m.G0=C
*_i32(a,uint32(C)+12)=p
eR= *_i32(a,uint32(l4))
if eR<=p{goto a5
}
cV=p
a6:m.G0=C+16
if a5!=cV{goto aF
}
if a5<3{goto x
}
ar=c|4
cW=a5-2
a7:eY= *_i32(a,uint32(ar))
eZ=Fn34501(m,eY)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
if eZ==0{goto a8
}
a9:cX=cW-1
if cX!=0{ar=ar+4
cW=cX
goto a7
}
x:e4=Fn35521(m,c+144)
a=m.M
e5=m.ExcPending
if e5==0{goto am
}
a:return
aG:ee=int32(*_u16(a,uint32(c)+148))
if ee&1!=0{goto aP
}
goto b
aH:aG=ef
goto aI
aJ:bX=eg
goto aK
aL:bY=c+150
goto aM
aN:bZ=l2+6
goto aO
aQ: *_i32(a,uint32(c))=26254004
em=2
*_u16(a,uint32(c)+4)=uint16(em)
en= *_i32(a,uint32(Q))
eo= *_i32(a,uint32(en)+12)
ep=m.T0[eo].(func(*base.Module,int32,int32,int32,int32)int32)(m,Q,l1,c,l4)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
b0=0
b1=int32(*_u16(a,uint32(l1)+4))
if b1&1!=0{goto ba
}
b2=int32(*_u16(a,uint32(c)+4))
if b2&1!=0{R=b0
goto o
}
es= *_i32(a,uint32(l1)+8)
b3=base.I32_extend16_s(b1)
if b3<0{goto bb
}
aI=b3>>5
bc:et= *_i32(a,uint32(c)+8)
aJ=base.I32_extend16_s(b2)
if aJ<0{goto bd
}
b4=aJ>>5
be:if aI!=b4{R=b0
goto o
}
eu= *_i32(a,uint32(c)+16)
if aJ&2!=0{goto bf
}
b5=eu
bg:ev=Fn35533(m,l1,b5,aI)
a=m.M
R=base.B2i32(ev!=0)
o:if(R^-1)&1!=0{goto w
}
b6=0
b7=2147483647
ew= *_i32(a,uint32(l1)+16)
b8=int32(*_u16(a,uint32(l1)+4))
if b8&2!=0{goto bh
}
b9=ew
bi:ex= *_i32(a,uint32(l1)+8)
ca=base.I32_extend16_s(b8)
if ca<0{goto bj
}
S=ca>>5
bk:if b6<S{goto bl
}
aK=S
bm:cb=S-aK
if b7<cb{goto bn
}
cc=cb
bo:aL=Fn35775(m,b9+aK<<1,cc)
a=m.M
if 2<aL{goto w
}
j=c+128
cd=4
o=0
ey=m.G0
x=ey-16
m.G0=x
*_i32(a,uint32(x)+12)=o
ez= *_i32(a,uint32(l4))
if ez<=o{goto bp
}
ct=o
bq:m.G0=x+16
if ct!=aL{bI=27
goto n
}
cu=16
eG= *_i32(a,uint32(c)+128)
eH=Fn34501(m,eG)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
if eH!=0{bI=cu
goto n
}
if aL==2{goto br
}
bs:eK=Fn35521(m,c)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
goto aR
ba:er=int32(*_u16(a,uint32(c)+4))
R=er
goto o
bb:aI=es
goto bc
bd:b4=et
goto be
bf:b5=c+6
goto bg
bh:b9=l1+6
goto bi
bj:S=ex
goto bk
bl:aK=b6
goto bm
bn:cc=b7
goto bo
bp:ce=int32(*_u16(a,uint32(l1)+4))
aM=base.I32_extend16_s(ce)
cf=x+12
if ce&17!=0{f=0
goto y
}
if aM&2!=0{f=l1+6
goto y
}
eA= *_i32(a,uint32(l1)+16)
f=eA
y:eB= *_i32(a,uint32(l1)+8)
if aM<0{goto bt
}
y=aM>>5
bu:eC= *_i32(a,uint32(l4))
if eC<=0{goto bv
}
z:eF= *_i32(a,uint32(x)+12)
ct=eF
goto bq
bt:y=eB
goto bu
bv:if y< -1{goto p
}
cg=0
if base.B2i32(f==cg)&base.B2i32(y!=cg)!=0{goto p
}
if base.B2i32(j==0)&1!=0{goto p
}
if j!=0{goto bw
}
aN=0
bx:if y<0{goto by
}
if f!=0{goto bz
}
ck=0
bA:aR=j
ab=ck
aS=f
aT=o
bB:if uint32(ab)<=uint32(aS){aZ=aR
a0=aT
goto A
}
A=aR
ac=aS
aU=aT
bC:aV=ac+2
ad=int32(*_u16(a,uint32(ac)))
if ad&63488==55296{goto bD
}
cn=ad
bE:co=cn
aW=aV
bF:if uint32(A)<uint32(aN){goto bG
}
aX=A
aY=aU+1
bH:if uint32(aW)<uint32(ab){A=aX
ac=aW
aU=aY
goto bC
}
aZ=aX
a0=aY
A:B=(aZ-j)>>2+a0
if cf!=0{goto bI
}
bJ:if l4==0{goto j
}
if B<0{goto j
}
cp= *_i32(a,uint32(l4))
if 0<cp{goto j
}
if B<cd{goto bK
}
if cd==B{goto bL
}
cr=15
bM:cs=cr
bN: *_i32(a,uint32(l4))=cs
j:goto z
p: *_i32(a,uint32(l4))=1
goto z
bw:aN=c+144
goto bx
q:if aP!=0{aZ=Y
a0=aa
goto A
}
cl=Z
bO:aQ=cl+2
eE=int32(*_u16(a,uint32(aQ)))
if eE!=0{cl=aQ
goto bO
}
aR=Y
ab=aQ
aS=Z
aT=aa
goto bB
B:Y=j
Z=f
aP=eD
aa=o
goto q
by:T=int32(*_u16(a,uint32(f)))
eD=base.B2i32(T==0)
if T==0{goto B
}
if T&63488==55296{goto B
}
z=j
ch=T
ci=f
aO=o
bP:if uint32(z)<uint32(aN){goto bQ
}
U=z
V=aO+1
bR:W=ci+2
X=int32(*_u16(a,uint32(W)))
cj=base.B2i32(X==0)
if X==0{Y=U
Z=W
aP=cj
aa=V
goto q
}
if X&63488!=55296{z=U
ch=X
ci=W
aO=V
goto bP
}
Y=U
Z=W
aP=cj
aa=V
goto q
bQ: *_i32(a,uint32(z))=ch
U=z+4
V=aO
goto bR
bz:ck=f+y<<1
goto bA
bD:if ad&1024!=0{goto C
}
if uint32(ab)<=uint32(aV){goto C
}
cm=int32(*_u16(a,uint32(aV)))
if cm&64512==56320{co=ad<<10+cm-56613888
aW=ac+4
goto bF
}
C:cn=65533
goto bE
bG: *_i32(a,uint32(A))=co
aX=A+4
aY=aU
goto bH
bI: *_i32(a,uint32(cf))=B
goto bJ
bK:cq=0
*_i32(a,uint32(j+B<<2))=cq
if cp== -124{cs=cq
goto bN
}
goto j
bL:cr= -124
goto bM
br:eJ= *_i32(a,uint32(c)+132)
if 1<uint32(eJ-12441){bI=cu
goto n
}
goto bs
aS:a2=eM
goto aT
aU:cv=l2+6
goto aV
bS: *_i32(a,uint32(l4))=16
goto b
i:goto bS
aX:cB=l2+6
goto aY
aZ:af=eP
goto a0
a1:a4=cy
goto a2
a3:cE=cz
goto a4
a5:cG=int32(*_u16(a,uint32(l2)+4))
a6=base.I32_extend16_s(cG)
cH=C+12
if cG&17!=0{g=0
goto D
}
if a6&2!=0{g=l2+6
goto D
}
eS= *_i32(a,uint32(l2)+16)
g=eS
D:eT= *_i32(a,uint32(l2)+8)
if a6<0{goto bT
}
D=a6>>5
bU:eU= *_i32(a,uint32(l4))
if eU<=0{goto bV
}
E:eX= *_i32(a,uint32(C)+12)
cV=eX
goto a6
bT:D=eT
goto bU
bV:if D< -1{goto r
}
cI=0
if base.B2i32(g==cI)&base.B2i32(D!=cI)!=0{goto r
}
if base.B2i32(c==0)&1!=0{goto r
}
if c!=0{goto bW
}
a7=0
bX:if D<0{goto bY
}
if g!=0{goto bZ
}
cM=0
b0:bb=c
ao=cM
bc=g
bd=p
b1:if uint32(ao)<=uint32(bc){bj=bb
bk=bd
goto F
}
F=bb
ap=bc
be=bd
b2:bf=ap+2
aq=int32(*_u16(a,uint32(ap)))
if aq&63488==55296{goto b3
}
cP=aq
b4:cQ=cP
bg=bf
b5:if uint32(F)<uint32(a7){goto b6
}
bh=F
bi=be+1
b7:if uint32(bg)<uint32(ao){F=bh
ap=bg
be=bi
goto b2
}
bj=bh
bk=bi
F:G=(bj-c)>>2+bk
if cH!=0{goto b8
}
b9:if l4==0{goto k
}
if G<0{goto k
}
cR= *_i32(a,uint32(l4))
if 0<cR{goto k
}
if G<cF{goto ca
}
if cF==G{goto cb
}
cT=15
cc:cU=cT
cd: *_i32(a,uint32(l4))=cU
k:goto E
r: *_i32(a,uint32(l4))=1
goto E
bW:a7=c+128
goto bX
s:if a9!=0{bj=al
bk=an
goto F
}
cN=am
ce:ba=cN+2
eW=int32(*_u16(a,uint32(ba)))
if eW!=0{cN=ba
goto ce
}
bb=al
ao=ba
bc=am
bd=an
goto b1
G:al=c
am=g
a9=eV
an=p
goto s
bY:ag=int32(*_u16(a,uint32(g)))
eV=base.B2i32(ag==0)
if ag==0{goto G
}
if ag&63488==55296{goto G
}
E=c
cJ=ag
cK=g
a8=p
cf:if uint32(E)<uint32(a7){goto cg
}
ah=E
ai=a8+1
ch:aj=cK+2
ak=int32(*_u16(a,uint32(aj)))
cL=base.B2i32(ak==0)
if ak==0{al=ah
am=aj
a9=cL
an=ai
goto s
}
if ak&63488!=55296{E=ah
cJ=ak
cK=aj
a8=ai
goto cf
}
al=ah
am=aj
a9=cL
an=ai
goto s
cg: *_i32(a,uint32(E))=cJ
ah=E+4
ai=a8
goto ch
bZ:cM=g+D<<1
goto b0
b3:if aq&1024!=0{goto H
}
if uint32(ao)<=uint32(bf){goto H
}
cO=int32(*_u16(a,uint32(bf)))
if cO&64512==56320{cQ=aq<<10+cO-56613888
bg=ap+4
goto b5
}
H:cP=65533
goto b4
b6: *_i32(a,uint32(F))=cQ
bh=F+4
bi=be
goto b7
b8: *_i32(a,uint32(cH))=G
goto b9
ca:cS=0
*_i32(a,uint32(c+G<<2))=cS
if cR== -124{cU=cS
goto cd
}
goto k
cb:cT= -124
goto cc
a8:e1= *_i32(a,uint32(ar))
e2=Fn35407(m,l0+456,e1)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
goto a9
ap:if c3!=199{goto ci
}
c6=l0+60
bq=int32(uint32(I)>>13)
br=0
if bq<br{aw=br
goto I
}
fF= *_i32(a,uint32(c6)+4)
if fF<=bq{aw=br
goto I
}
fG= *_i32(a,uint32(c6)+12)
fH= *_i32(a,uint32(fG+bq<<2))
aw=fH
I: *_i32(a,uint32(aw)+76)=1
c7=aw
cj:k=Fn35517(m,c,l2,P)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
e=c+144
fJ=int32(*_u16(a,uint32(l1)+8))
c8=int32(*_i16(a,uint32(l1)+4))
if c8<0{goto ck
}
c9=int32(uint32(c8)>>5)
cl:fK=c9&65535
*_u16(a,uint32(e)+6)=uint16(fK)
fL=34
*_u16(a,uint32(e)+4)=uint16(fL)
*_i32(a,uint32(e))=26254004
da=0
fM= *_i32(a,uint32(l1)+8)
db=int32(*_i16(a,uint32(l1)+4))
if db<da{goto cm
}
dc=db>>5
cn:fN=Fn35560(m,e,l1,da,dc)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
dd=0
fP= *_i32(a,uint32(k)+8)
de=int32(*_i16(a,uint32(k)+4))
if de<dd{goto co
}
df=de>>5
cp:fQ=Fn35560(m,fN,k,dd,df)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
fS=int32(*_u8(a,uint32(l0)+609))
if fS==0{goto t
}
fT=int32(*_u16(a,uint32(k)+4))
if uint32(fT)<32{goto t
}
fU=int32(*_u16(a,uint32(l1)+4))
if uint32(fU)<=31{goto t
}
dx=16
goto v
aq:c4=l0+60
bm=int32(uint32(I)>>13)
bn=0
if bm<bn{au=bn
goto J
}
fp= *_i32(a,uint32(c4)+4)
if fp<=bm{au=bn
goto J
}
fq= *_i32(a,uint32(c4)+12)
fr= *_i32(a,uint32(fq+bm<<2))
au=fr
J: *_i32(a,uint32(au)+68)=l3
*_i32(a,uint32(au)+76)=1
goto u
an:bl= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(bl))
e6= *_i32(a,uint32(q)+8)
if uint32(b)<=55295{goto cq
}
if uint32(b)<=65535{goto cr
}
if 1114111<uint32(b){H=128
goto l
}
fb= *_i32(a,uint32(q)+32)
if fb<=b{goto cs
}
cZ= *_i32(a,uint32(q))
fd=int32(*_u16(a,uint32(cZ+int32(uint32(b)>>10)&4194302)+uint32(_consts[279])))
fe=int32(*_u16(a,uint32(cZ+int32(uint32(b)>>4)&126+fd<<1)))
H=b&31+fe<<2
l:as= *_i32(a,uint32(e6+H<<2))
c0=192
if as&c0!=c0{goto ct
}
switch as&15-10{case 0:goto cu
case 1:goto cv
default:case 3:c1= -1
goto cw
}
ct:c1=as
cw:at=c1
K:if(aF^-1)&base.B2i32(at&206!=200)!=0{goto ar
}
c2=Fn33232(m,l0,b,at,1,l4)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
fk= *_i32(a,uint32(l0)+16)
Fn35851(m,fk,b,c2,l4)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
fm= *_i32(a,uint32(l4))
if 0<fm{goto c
}
I=c2
goto ao
cq:e7= *_i32(a,uint32(q))
e8=int32(*_u16(a,uint32(e7+int32(uint32(b)>>4)&268435454)))
H=b&31+e8<<2
goto l
cr:e9= *_i32(a,uint32(q))
if uint32(b)<56320{goto cx
}
cY=0
cy:fa=int32(*_u16(a,uint32(e9+cY+int32(uint32(b)>>4)&268435454)))
H=b&31+fa<<2
goto l
cx:cY=640
goto cy
cs:fc= *_i32(a,uint32(q)+36)
H=fc
goto l
cv:fh= *_i32(a,uint32(bl)+4)
fi= *_i32(a,uint32(fh))
at=fi
goto K
cu:ff= *_i32(a,uint32(bl)+4)
fg= *_i32(a,uint32(ff+int32(uint32(as)>>11)&2097148))
at=fg
goto K
ci:fs=0
*_u16(a,uint32(c)+6)=uint16(fs)
ft=34
*_u16(a,uint32(c)+4)=uint16(ft)
*_i32(a,uint32(c))=26254004
av=Fn33230(m,l0,c,I,l4)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
fv=Fn35521(m,c)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
fx= *_i32(a,uint32(l4))
if 0<fx{goto c
}
fy= *_i32(a,uint32(l0)+16)
Fn35851(m,fy,b,av<<13|199,l4)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
fA=Fn35407(m,l0+84,b)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
c5=l0+60
bo=0
if av<bo{bp=bo
goto L
}
fC= *_i32(a,uint32(c5)+4)
if fC<=av{bp=bo
goto L
}
fD= *_i32(a,uint32(c5)+12)
fE= *_i32(a,uint32(fD+av<<2))
bp=fE
L:c7=bp
goto cj
ck:c9=fJ
goto cl
cm:dc=fM
goto cn
co:df=fP
goto cp
t:Fn35441(m,l0+304,k)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
J=l0+60
ax=c7
cz:K= *_i32(a,uint32(ax)+84)
if K<0{goto cA
}
bs=0
if K<bs{h=bs
goto M
}
f3= *_i32(a,uint32(J)+4)
if f3<=K{h=bs
goto M
}
f4= *_i32(a,uint32(J)+12)
f5= *_i32(a,uint32(f4+K<<2))
h=f5
M:bt=int32(*_i16(a,uint32(e)+4))
dh=int32(*_u16(a,uint32(h)+8))
if dh&1!=0{goto cB
}
bu=0
f6= *_i32(a,uint32(e)+8)
if bt<bu{goto cC
}
ay=bt>>5
cD:f7= *_i32(a,uint32(h)+20)
bv=base.I32_extend16_s(dh)
if bv&2!=0{goto cE
}
bw=f7
cF:f8= *_i32(a,uint32(h)+12)
if bv<0{goto cG
}
L=bv>>5
cH:di=0
if di<L{goto cI
}
bx=di
cJ:dj=int32(*_u16(a,uint32(e)+4))
if dj&1!=0{O=255
goto m
}
f9= *_i32(a,uint32(e)+8)
by=base.I32_extend16_s(dj)
if by<0{goto cK
}
az=by>>5
cL:if bu<az{goto cM
}
bz=az
cN:dk=az-bz
if ay<dk{goto cO
}
dl=dk
cP:dm=0
if dm<=ay{goto cQ
}
s=dm
cR:if bw==0{goto cS
}
ga= *_i32(a,uint32(e)+16)
dn=L&(L>>31)<<1
bA=bw+dn
if bx<0{goto cT
}
N=bx
cU:gc=base.B2i32(s<N)
bB=base.B2i32(N<s)-gc
if s<N{goto cV
}
bC=N
cW:if bC<=0{O=bB
goto m
}
if by&2!=0{goto cX
}
do=ga
cY:dp=bz<<1+do
if dp==bA{O=bB
goto m
}
bD=dp
dq=bC+1
bE=bA
cZ:dr=int32(*_u16(a,uint32(bD)))
ds=int32(*_u16(a,uint32(bE)))
if dr==ds{goto c0
}
O=int32(uint32(dr-ds)>>15)|1
m:bF=base.I32_extend8_s(O)
c1:if 0<=bF{dw=bF
goto N
}
aA=Fn33230(m,l0,e,l3,l4)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
ge= *_i32(a,uint32(l4))
if 0<ge{goto h
}
*_i32(a,uint32(ax)+84)=aA
bG=0
if aA<bG{bH=bG
goto O
}
gf= *_i32(a,uint32(J)+4)
if gf<=aA{bH=bG
goto O
}
gg= *_i32(a,uint32(J)+12)
gh= *_i32(a,uint32(gg+aA<<2))
bH=gh
O: *_i32(a,uint32(bH)+84)=K
P:gi=Fn35521(m,e)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
gk=Fn35521(m,k)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
goto u
c2: *_i32(a,uint32(h)+68)=l3
goto P
cA:fW= *_i32(a,uint32(l4))
if 0<fW{goto h
}
dg= *_i32(a,uint32(l0)+64)
if 524287<dg{goto c3
}
r=Fn34278(m,88)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
if r!=0{goto c4
}
f0= *_i32(a,uint32(l4))
if 0<f0{goto Q
}
*_i32(a,uint32(l4))=7
Q:Fn35879(m,J,r,l4)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
f2= *_i32(a,uint32(l4))
if 0<f2{goto h
}
*_i32(a,uint32(ax)+84)=dg
goto P
c3:dx=15
goto v
c4:fY=Fn35514(m,r+4,e)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
*_i64(a,uint32(r)+80)= -1
*_i64(a,uint32(r)+72)=4294967297
*_i32(a,uint32(r)+68)=l3
goto Q
N:if dw!=0{ax=h
goto cz
}
goto c2
cB:dw=(bt^ -1)&1
goto N
cC:ay=f6
goto cD
cE:bw=h+10
goto cF
cG:L=f8
goto cH
cI:bx=L
goto cJ
cK:az=f9
goto cL
cM:bz=bu
goto cN
cO:dl=ay
goto cP
cQ:s=dl
goto cR
cS:bF=base.I32_extend8_s(base.B2i32(s!=0))
goto c1
cT:gb=Fn35766(m,bA+dn)
a=m.M
N=gb
goto cU
cV:bC=s
goto cW
cX:do=c+150
goto cY
c0:dt=2
du=1
dv=dq-du
if du<dv{bD=bD+dt
dq=dv
bE=bE+dt
goto cZ
}
O=bB
goto m
}
func Fn35221(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var z,a7,b,a8,aj,ak,Q,g,R,j,al,S,am,an,A,B int32
var ao,ap,a9,aq,ar,T,h,U,k,as,V,at,au,C,D,av int32
var aw,ba,W,f,e,E,F,ax,bb,bc,bd,be,bf,bg,G,ay int32
var az,bh,aA,bi,aB,aC,l,X,bj,bk,bl,bm,bn,n,bo,bp int32
var bq,br,bs,aD,aE,bt,H,o,Y,bu,bv,bw,bx,by,I,aF int32
var bz,bA,bB,bC,bD,bE,bF,bG,aG,J,aH,bH,bI,bJ,bK,bL int32
var p,bM,bN,bO,bP,bQ,K,bR,bS,bT,bU,bV,bW,bX,bY,bZ int32
var b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,q int32
var cf,cg,ch,ci,cj,ck,cl,r,cm,cn,co,cp,cq,cr,L,aI int32
var cs,ct,cu,cv,cw,s,cx,cy,cz,cA,cB,N,aJ,cC,cD,cE int32
var cF,cG,t,cH,cI,cJ,cK,cL,cM,aK,Z,cN,cO,cP,cQ,cR int32
var cS,cT,cU,cV,cW,cX,aa,cY,d,cZ,i,O,aL,ab,c0,ac int32
var aM,ad,ae,c1,aN,c2,aO,u,af,c3,aP,v,P,c4,c5,c6 int32
var c7,c8,c9,da,aQ,db,dc,dd,ag,de,aR,aS,df,aT,dg,w int32
var aU,dh,aV,di,aW,dj,dk,x,dl,aX,dm,aY,dn,aZ,do,dp int32
var y,dq,a0,dr,a1,ds,dt,a2,du,a3,dv,ah,dw,ai,dx,a4 int32
var a5,a6,c,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=be,bm,br,bx,bC,bE,bK,bP,bT,bX,b5,cb,ci,cp,cA,cK
_=c7
z=0
a7=m.G0
b=a7-336
m.G0=b
*_i32(a,uint32(b)+332)=z
if l0==z{goto c
}
a8=Fn37990(m,l0,9328231)
a=m.M
if a8==0{goto c
}
aj=9510151
ak=int32(*_u8(a,uint32(l0)))
if ak==0{goto q
}
Q=l0+1
g=aj
R=8
j=ak
r:al=int32(*_u8(a,uint32(g)))
if j!=al{A=g
B=j
goto g
}
if al==0{A=g
B=j
goto g
}
if R==0{A=g
B=j
goto g
}
S=1
am=g+S
an=int32(*_u8(a,uint32(Q)))
if an!=0{Q=Q+S
g=am
R=R-S
j=an
goto r
}
A=am
B=0
g:ao=A
ap=B
s:a9=int32(*_u8(a,uint32(ao)))
if ap-a9==0{goto c
}
aq=9510326
ar=int32(*_u8(a,uint32(l0)))
if ar==0{goto t
}
T=l0+1
h=aq
U=7
k=ar
u:as=int32(*_u8(a,uint32(h)))
if k!=as{C=h
D=k
goto h
}
if as==0{C=h
D=k
goto h
}
if U==0{C=h
D=k
goto h
}
V=1
at=h+V
au=int32(*_u8(a,uint32(T)))
if au!=0{T=T+V
h=at
U=U-V
k=au
goto u
}
C=at
D=0
h:av=C
aw=D
v:ba=int32(*_u8(a,uint32(av)))
if aw-ba==0{goto c
}
W=1
f=0
w:e=0
*_i32(a,uint32(b)+328)=e
E=40
*_i32(a,uint32(b)+280)=E
*_u16(a,uint32(b)+284)=uint16(e)
*_i32(a,uint32(b)+276)=b+285
*_i32(a,uint32(b)+272)=e
*_i32(a,uint32(b)+224)=E
*_i32(a,uint32(b)+220)=b+229
*_u16(a,uint32(b)+228)=uint16(e)
*_i32(a,uint32(b)+216)=e
*_i32(a,uint32(b)+168)=E
*_i32(a,uint32(b)+164)=b+173
*_u16(a,uint32(b)+172)=uint16(e)
*_i32(a,uint32(b)+160)=e
*_i32(a,uint32(b)+112)=E
*_i32(a,uint32(b)+108)=b+117
*_u16(a,uint32(b)+116)=uint16(e)
if l0==e{goto x
}
bg=Fn37997(m,l0)
a=m.M
G=Fn37984(m,l0,47,bg+1)
a=m.M
ay=47
az=Fn37989(m,l0,ay)
a=m.M
bh=int32(*_u8(a,uint32(az)))
if bh==ay{goto y
}
aA=0
z:if l0!=0{goto A
}
aB=0
B:aC=0
if base.B2i32(G==aA)&base.B2i32(aB==aC)==aC{goto C
}
aD=45
aE=Fn37989(m,l0,aD)
a=m.M
bt=int32(*_u8(a,uint32(aE)))
if bt==aD{goto D
}
H=0
E:if H!=0{goto F
}
if W==0{goto G
}
p=b+52
*_i32(a,uint32(p))=l0
if l0==0{goto H
}
bM=Fn37997(m,l0)
a=m.M
*_i32(a,uint32(p)+4)=bM
I:bN= *_i32(a,uint32(p))
bO= *_i32(a,uint32(p)+4)
bP=Fn34270(m,b+164,bN,bO,l5)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
d:K=l0
l:bR= *_i32(a,uint32(b)+164)
bS= *_i32(a,uint32(b)+216)
bT=Fn34270(m,b+276,bR,bS,l5)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV= *_i32(a,uint32(b)+164)
bW= *_i32(a,uint32(b)+216)
bX=Fn34270(m,b+220,bV,bW,l5)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *_i32(a,uint32(b)+328)
b0= *_i32(a,uint32(b)+160)
if b0!=0{goto J
}
K:cd=Fn34273(m,b+276,47,l5)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
q=b+44
*_i32(a,uint32(q))=l2
if l2==0{goto L
}
cf=Fn37997(m,l2)
a=m.M
*_i32(a,uint32(q)+4)=cf
M:cg= *_i32(a,uint32(q))
ch= *_i32(a,uint32(q)+4)
ci=Fn34270(m,cd,cg,ch,l5)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck=Fn34273(m,b+220,47,l5)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
r=b+36
*_i32(a,uint32(r))=l2
if l2==0{goto N
}
cm=Fn37997(m,l2)
a=m.M
*_i32(a,uint32(r)+4)=cm
O:cn= *_i32(a,uint32(r))
co= *_i32(a,uint32(r)+4)
cp=Fn34270(m,ck,cn,co,l5)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if l1==0{goto m
}
cr=int32(*_u8(a,uint32(l1)))
if cr==0{goto m
}
L=b+28
aI=9510092
*_i32(a,uint32(L))=aI
cs=Fn37997(m,aI)
a=m.M
*_i32(a,uint32(L)+4)=cs
ct= *_i32(a,uint32(L))
cu= *_i32(a,uint32(L)+4)
cv=Fn34270(m,b+276,ct,cu,l5)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
s=b+20
*_i32(a,uint32(s))=l1
if l1==0{goto P
}
cx=Fn37997(m,l1)
a=m.M
*_i32(a,uint32(s)+4)=cx
Q:cy= *_i32(a,uint32(s))
cz= *_i32(a,uint32(s)+4)
cA=Fn34270(m,cv,cy,cz,l5)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
N=b+12
aJ=9510092
*_i32(a,uint32(N))=aJ
cC=Fn37997(m,aJ)
a=m.M
*_i32(a,uint32(N)+4)=cC
cD= *_i32(a,uint32(N))
cE= *_i32(a,uint32(N)+4)
cF=Fn34270(m,b+220,cD,cE,l5)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
t=b+4
*_i32(a,uint32(t))=l1
if l1==0{goto R
}
cH=Fn37997(m,l1)
a=m.M
*_i32(a,uint32(t)+4)=cH
S:cI= *_i32(a,uint32(t))
cJ= *_i32(a,uint32(t)+4)
cK=Fn34270(m,cF,cI,cJ,l5)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
m:cM= *_i32(a,uint32(b)+220)
aK=cM+bZ+1
Z=Fn34599(m)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if f==0{goto e
}
cO=Fn37990(m,l1,8587966)
a=m.M
if cO!=0{goto e
}
cP=Fn37990(m,l2,9393026)
a=m.M
if cP==0{goto i
}
cQ=Fn37990(m,l2,8588619)
a=m.M
if cQ==0{goto i
}
cR=Fn37990(m,l2,8588741)
a=m.M
if cR==0{goto i
}
cS=Fn37990(m,l2,8588754)
a=m.M
if cS!=0{goto e
}
i:cT= *_i32(a,uint32(l5))
if 0<cT{goto j
}
cU= *(*int32)(unsafe.Add(a,_consts[281]))
if cU==2{goto n
}
cV=Fn35370(m,28250096)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if cV==0{goto n
}
cX=m.G0
aa=cX-16
m.G0=aa
Fn34999(m,24,22435)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
d=Fn34278(m,56)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if d==0{goto T
}
i=0
*_i32(a,uint32(d)+52)=i
*_i32(a,uint32(d)+4)=40
*_u16(a,uint32(d)+8)=uint16(i)
*(*int32)(unsafe.Add(a,_consts[282]))=d
*_i32(a,uint32(d))=d+9
O=9229013
Fn37763(m)
a=m.M
aL=Fn37989(m,O,61)
a=m.M
if O==aL{goto U
}
ab=aL-O
c0=int32(*_u8(a,uint32(ab)+uint32(_consts[283])))
if c0!=0{u=i
goto f
}
ac= *(*int32)(unsafe.Add(a,_consts[125]))
if ac==0{u=i
goto f
}
aM= *_i32(a,uint32(ac))
if aM==0{u=i
goto f
}
ad=aM
ae=ac+4
V:c1=Fn38000(m,O,ad,ab)
a=m.M
if c1==0{goto W
}
X:aO= *_i32(a,uint32(ae))
if aO!=0{ad=aO
ae=ae+4
goto V
}
u=i
f:af=u
Y:c3= *_i32(a,uint32(l5))
if 0<c3{goto o
}
aP=0
*_u8(a,uint32(d)+9)=uint8(aP)
*_i32(a,uint32(d)+52)=aP
v=aa+8
if af!=0{goto Z
}
P=9844351
aa: *_i32(a,uint32(v))=P
if P==0{goto ab
}
c4=Fn37997(m,P)
a=m.M
*_i32(a,uint32(v)+4)=c4
ac:c5= *_i32(a,uint32(v))
c6= *_i32(a,uint32(v)+4)
c7=Fn34270(m,d,c5,c6,l5)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
o:m.G0=aa+16
c9= *_i32(a,uint32(l5))
*(*int32)(unsafe.Add(a,_consts[284]))=c9
Fn35371(m,28250096)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
ad:db= *_i32(a,uint32(l5))
if 0<db{goto j
}
dc= *(*int32)(unsafe.Add(a,_consts[282]))
dd= *_i32(a,uint32(dc))
ag=dd
ae:de=int32(*_u8(a,uint32(ag)))
if de==0{goto e
}
aR=9844351
aS=Fn35222(m,aR,ag,aK,aR,l1,l2,l3,l4,b+332,l5)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if aS!=0{c=aS
goto b
}
aT=0
dg= *_i32(a,uint32(l5))
if aT<dg{c=aT
goto b
}
e:if K!=0{goto af
}
w=8805122
ag:aU= *(*int32)(unsafe.Add(a,_consts[285]))
if aU==2{goto ah
}
x=aU
ai:if x&-3!=0{y=x
goto k
}
if Z!=0{goto aj
}
if f!=0{y=x
goto k
}
ak:dm= *_i32(a,uint32(b)+164)
aY=Fn35222(m,dm,Z,aK,w,l1,l2,l3,l4,b+332,l5)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if aY!=0{c=aY
goto b
}
aZ=0
do= *_i32(a,uint32(l5))
if aZ<do{c=aZ
goto b
}
dp= *(*int32)(unsafe.Add(a,_consts[285]))
y=dp
k:if uint32(y)<=1{goto al
}
a2=y
am:if a2==3{goto an
}
ai=0
dx= *_i32(a,uint32(l5))
if ai<dx{c=ai
goto b
}
a4=ai
ao:a5= *_i32(a,uint32(b)+332)
if a5<=0{goto ap
}
a6=a5
aq: *_i32(a,uint32(l5))=a6
c=a4
b:dy=int32(*_u8(a,uint32(b)+116))
if dy!=0{goto ar
}
as:dB=int32(*_u8(a,uint32(b)+172))
if dB!=0{goto at
}
au:dE=int32(*_u8(a,uint32(b)+228))
if dE!=0{goto av
}
aw:dH=int32(*_u8(a,uint32(b)+284))
if dH!=0{goto ax
}
p:m.G0=b+336
return c
c:W=z
f=1
goto w
q:ao=aj
ap=0
goto s
t:av=aq
aw=0
goto v
x:F=b+100
ax=8805122
*_i32(a,uint32(F))=ax
bb=Fn37997(m,ax)
a=m.M
*_i32(a,uint32(F)+4)=bb
bc= *_i32(a,uint32(F))
bd= *_i32(a,uint32(F)+4)
be=Fn34270(m,b+164,bc,bd,l5)
a=m.M
bf=m.ExcPending
if bf==0{K=z
goto l
}
a:return 0
y:aA=az
goto z
A:bi=int32(*_u8(a,uint32(l0)))
aB=base.B2i32(bi==47)
goto B
C:if G!=0{goto ay
}
n=b+84
*_i32(a,uint32(n))=l0
if l0==0{goto az
}
bo=Fn37997(m,l0)
a=m.M
*_i32(a,uint32(n)+4)=bo
aA:bp= *_i32(a,uint32(n))
bq= *_i32(a,uint32(n)+4)
br=Fn34270(m,b+164,bp,bq,l5)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto d
ay:l=b+92
X=G+1
*_i32(a,uint32(l))=X
if X==0{goto aB
}
bj=Fn37997(m,X)
a=m.M
*_i32(a,uint32(l)+4)=bj
aC:bk= *_i32(a,uint32(l))
bl= *_i32(a,uint32(l)+4)
bm=Fn34270(m,b+164,bk,bl,l5)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto d
aB: *_i32(a,uint32(l)+4)=0
goto aC
az: *_i32(a,uint32(n)+4)=0
goto aA
D:H=aE
goto E
F:o=b+76
Y=H+1
*_i32(a,uint32(o))=Y
if Y==0{goto aD
}
bu=Fn37997(m,Y)
a=m.M
*_i32(a,uint32(o)+4)=bu
aE:bv= *_i32(a,uint32(o))
bw= *_i32(a,uint32(o)+4)
bx=Fn34270(m,b+108,bv,bw,l5)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if W==0{goto aF
}
bE=Fn34270(m,b+164,l0,H-l0,l5)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(b)+164)
if G!=0{goto aG
}
aG=bG
aH:K=aG
goto l
aD: *_i32(a,uint32(o)+4)=0
goto aE
aF:I=b+68
aF=8805122
*_i32(a,uint32(I))=aF
bz=Fn37997(m,aF)
a=m.M
*_i32(a,uint32(I)+4)=bz
bA= *_i32(a,uint32(I))
bB= *_i32(a,uint32(I)+4)
bC=Fn34270(m,b+164,bA,bB,l5)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto d
aG:aG=l0
goto aH
G:J=b+60
aH=8805122
*_i32(a,uint32(J))=aH
bH=Fn37997(m,aH)
a=m.M
*_i32(a,uint32(J)+4)=bH
bI= *_i32(a,uint32(J))
bJ= *_i32(a,uint32(J)+4)
bK=Fn34270(m,b+164,bI,bJ,l5)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto d
H: *_i32(a,uint32(p)+4)=0
goto I
J:b1=Fn34273(m,b+276,47,l5)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *_i32(a,uint32(b)+108)
b4= *_i32(a,uint32(b)+160)
b5=Fn34270(m,b1,b3,b4,l5)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7=Fn34273(m,b+220,47,l5)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9= *_i32(a,uint32(b)+108)
ca= *_i32(a,uint32(b)+160)
cb=Fn34270(m,b7,b9,ca,l5)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto K
L: *_i32(a,uint32(q)+4)=0
goto M
N: *_i32(a,uint32(r)+4)=0
goto O
P: *_i32(a,uint32(s)+4)=0
goto Q
R: *_i32(a,uint32(t)+4)=0
goto S
j:ag=9844351
goto ae
n:aQ= *(*int32)(unsafe.Add(a,_consts[284]))
if aQ<=0{goto ad
}
*_i32(a,uint32(l5))=aQ
goto j
T: *_i32(a,uint32(l5))=7
*(*int32)(unsafe.Add(a,_consts[282]))=0
goto o
U:af=0
goto Y
aI:u=aN+1
goto f
W:aN=ad+ab
c2=int32(*_u8(a,uint32(aN)))
if c2==61{goto aI
}
goto X
Z:P=af
goto aa
ab: *_i32(a,uint32(v)+4)=0
goto ac
af:w=K
goto ag
ah:dh= *_i32(a,uint32(b)+276)
aV=Fn35223(m,f,dh,w,l1,l2,l3,l4,b+332,l5)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if aV!=0{c=aV
goto b
}
aW=0
dj= *_i32(a,uint32(l5))
if aW<dj{c=aW
goto b
}
dk= *(*int32)(unsafe.Add(a,_consts[285]))
x=dk
goto ai
aj:dl=int32(*_u8(a,uint32(Z)))
aX=0
if f&base.B2i32(dl==aX)==aX{goto ak
}
y=x
goto k
al:dq= *_i32(a,uint32(b)+276)
a0=Fn35223(m,f,dq,w,l1,l2,l3,l4,b+332,l5)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if a0!=0{c=a0
goto b
}
a1=0
ds= *_i32(a,uint32(l5))
if a1<ds{c=a1
goto b
}
dt= *(*int32)(unsafe.Add(a,_consts[285]))
a2=dt
goto am
an:du= *_i32(a,uint32(b)+276)
a3=Fn35223(m,f,du,w,l1,l2,l3,l4,b+332,l5)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
if a3!=0{c=a3
goto b
}
ah=0
dw= *_i32(a,uint32(l5))
if dw<=ah{a4=ah
goto ao
}
c=ah
goto b
ap:a6=4
goto aq
ar:dz= *_i32(a,uint32(b)+108)
Fn34280(m,dz)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
goto as
at:dC= *_i32(a,uint32(b)+164)
Fn34280(m,dC)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
goto au
av:dF= *_i32(a,uint32(b)+220)
Fn34280(m,dF)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
goto aw
ax:dI= *_i32(a,uint32(b)+276)
Fn34280(m,dI)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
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
