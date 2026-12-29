//go:build !arm64 && !amd64

package p126
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p125"
"unsafe"
)
func Fn1054(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var cr,D,q,r,E,F,G,aG,cs,c,ct,d,cu,s,cv,aH int32
var aI,aJ,aK,aL,aM,g,i,aN,cw,cx,cy,aO,H,cz,I,aP int32
var aQ,aR,aS,aT,aU,J,K,aV,cA,aW,aX,aY,t,L,aZ,a0 int32
var a1,a2,a3,h,a4,j,a5,cB,cC,cD,a6,N,cE,O,a7,a8 int32
var a9,ba,bb,P,bc,Q,bd,cF,be,bf,bg,u,R,S,cG,bh int32
var T,U,bi,bj,cH,bk,cI,V,W,bl,X,Y,Z,k,v,aa int32
var cJ,cK,l,n,w,ab,bm,x,bn,ac,ad,bo,cL,bp,bq,br int32
var bs,bt,bu,bv,bw,y,o,z,ae,bx,A,by,af,ag,bz,cM int32
var bA,bB,bC,bD,bE,bF,bG,bH,e,bI,f,bJ,ah,ai,aj,ak int32
var al,cN,bK,am,an,bL,bM,ao,cO,bN,bO,ap,bP,aq,p,bQ int32
var ar,cP,cQ,cR,bR,bS,cS,cT,cU,as,bT,bU,bV,cV,cW,cX int32
var bW,bX,cY,bY,at,au,bZ,b0,av,cZ,b1,b2,aw,c0,ax,b3 int32
var b4,ay,az,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,aA,c1,aB int32
var aC,cf,cg,c2,ch,c3,b,c4,c5,c6,ci,c7,cj,B,ck,aD int32
var c8,cl,c9,da,db,cm,dc,aE,aF,cn,co,cp,C,cq int32
cr=m.G0
D=cr-32
m.G0=D
q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(l1)+4)
if uint32(r)<uint32(q){goto k
}
E=r
l:if uint32(E)<uint32(l2){goto m
}
F=E
n:G=q+r
if uint32(F)<uint32(G){goto o
}
aG=G
p:cs= *_i32(a,uint32(l1))
c=r+cs
ct= *_i32(a,uint32(l0))
d=q+ct
cu= *_i32(a,uint32(l0)+8)
s=d+cu
if 4<uint32(d){goto g
}
if 4<uint32(c){goto g
}
cv= *_i32(a,uint32(l1)+8)
switch d{case 0:t=d
goto b
default:case 4:goto q
}
aH=3
aI=d&aH
if uint32(aH)<=uint32(d-1){goto r
}
aR=0
aS=1
aT=s
s:aU=aR
J=aS
K=aT-1
aV=aI
t:cA=int32(*_i8(a,uint32(K)))
aW=J*cA+aU
aX=1
aY=aV-aX
if aY!=0{aU=aW
J=J*10
K=K-aX
aV=aY
goto t
}
t=aW
b:L=c+cv
switch c{case 0:u=c
goto c
default:case 4:goto u
}
aZ=3
a0=c&aZ
if uint32(aZ)<=uint32(c-1){goto v
}
a9=1
ba=0
bb=L
w:P=a9
bc=ba
Q=bb-1
bd=a0
x:cF=int32(*_i8(a,uint32(Q)))
be=P*cF+bc
bf=1
bg=bd-bf
if bg!=0{P=P*10
bc=be
Q=Q-bf
bd=bg
goto x
}
u=be
c:R=c+d
S=Fn1044(m,R,0)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if R==0{b=S
goto d
}
bh= *_i32(a,uint32(S)+8)
T=t*u
U=bh+R-1
y:bi=10
bj=base.I32_div_u_s(T,bi)
cH=T-bj*bi
*_u8(a,uint32(U))=uint8(cH)
bk=U-1
if uint32(bh)<=uint32(bk){T=bj
U=bk
goto y
}
b=S
d: *_i32(a,uint32(b)+4)=aG
c4= *_i32(a,uint32(l0)+16)
c5= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+16)=base.B2i32(c4!=c5)
c6= *_i32(a,uint32(b))
*_i32(a,uint32(b))=c6-G
ci= *_i32(a,uint32(b)+8)
c7=int32(*_u8(a,uint32(ci)))
if c7!=0{goto e
}
cj= *_i32(a,uint32(b))
if uint32(cj)<2{goto e
}
B=ci+1
ck=cj
z: *_i32(a,uint32(b)+8)=B
aD=ck-1
*_i32(a,uint32(b))=aD
c8=int32(*_u8(a,uint32(B)))
if c8!=0{goto e
}
if 2<=uint32(aD){B=B+1
ck=aD
goto z
}
e:cl=1
c9= *(*int32)(unsafe.Add(a,_consts[0]))
if b==c9{C=cl
goto f
}
da= *_i32(a,uint32(b))
db= *_i32(a,uint32(b)+4)
cm=da+db
if cm==0{C=cl
goto f
}
dc= *_i32(a,uint32(b)+8)
aE=dc
aF=cm-1
A:cn=int32(*_u8(a,uint32(aE)))
co=base.B2i32(cn==0)
if cn!=0{C=co
goto f
}
cp=1
if aF!=0{aE=aE+cp
aF=aF-cp
goto A
}
C=co
f:if C!=0{goto B
}
C:m.G0=D+32
return b
k:E=q
goto l
m:F=l2
goto n
o:aG=F
goto p
g:cI= *_i32(a,uint32(l1)+8)
V=c+d
W=3
bl=V+W
X=2
Y=int32(uint32(bl)>>(uint(X)%32))
Z=c+W
k=int32(uint32(Z)>>(uint(X)%32))
v=int32(uint32(d+W)>>(uint(X)%32))
aa=Y+(k+v)
if 9<=uint32(aa){goto D
}
l=D
E:if d!=0{goto F
}
G:y=v<<2+l
if c!=0{goto H
}
I:e=y+k<<2
if Y==0{goto h
}
bI=bl& -4
if bI==0{goto h
}
base.MemoryFill(m,e,int32(0),bI)
h:f=Y-1
if v!=0{goto J
}
K:if f!=0{goto L
}
M:aw=Fn1044(m,V,0)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
ax= *_i32(a,uint32(aw)+8)
b3=ax+V-1
if f!=0{goto N
}
aA=b3
O:if uint32(ax)<=uint32(aA){goto P
}
Q:if uint32(aa)<9{b=aw
goto d
}
Fn11415(m,l)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
b=aw
goto d
r:aM=0
g=1
i=s
aN=d&4
R:cw=int32(*_i8(a,uint32(i-1)))
cx=int32(*_i8(a,uint32(i-2)))
cy=int32(*_i8(a,uint32(i-3)))
aO=4
H=i-aO
cz=int32(*_i8(a,uint32(H)))
I=g*cw+aM+g*cx*10+g*cy*100+g*cz*1000
aP=g*10000
aQ=aN-aO
if aQ!=0{aM=I
g=aP
i=H
aN=aQ
goto R
}
if aI==0{t=I
goto b
}
aR=I
aS=aP
aT=H
goto s
q:aJ= *_i32(a,uint32(s-4))
aK=983055
aL=int32(uint32(aJ)>>8)&aK+aJ&aK*10
t=aL&255*100+int32(uint32(aL)>>16)
goto b
v:h=1
a4=0
j=L
a5=c&4
S:cB=int32(*_i8(a,uint32(j-1)))
cC=int32(*_i8(a,uint32(j-2)))
cD=int32(*_i8(a,uint32(j-3)))
a6=4
N=j-a6
cE=int32(*_i8(a,uint32(N)))
O=h*cB+a4+h*cC*10+h*cD*100+h*cE*1000
a7=h*10000
a8=a5-a6
if a8!=0{h=a7
a4=O
j=N
a5=a8
goto S
}
if a0==0{u=O
goto c
}
a9=a7
ba=O
bb=N
goto w
u:a1= *_i32(a,uint32(L-4))
a2=983055
a3=int32(uint32(a1)>>8)&a2+a1&a2*10
u=a3&255*100+int32(uint32(a3)>>16)
goto c
a:return 0
D:cJ=Fn11465(m,aa,4,0)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
l=cJ
goto E
F:n=d
w=s-1
ab=0
T:bm=4
if uint32(bm)<=uint32(n){goto U
}
x=n
V:if uint32(n)<=3{goto W
}
bs= *_i32(a,uint32(w-3))
bt=983055
bu=int32(uint32(bs)>>8)&bt+bs&bt*10
bv=bu&255*100+int32(uint32(bu)>>16)
X: *_i32(a,uint32(l+ab<<2))=bv
bw=n-x
if bw!=0{n=bw
w=w-x
ab=ab+1
goto T
}
goto G
U:x=bm
goto V
W:bn=0
ac=1
ad=w
bo=x
Y:cL=int32(*_i8(a,uint32(ad)))
bp=ac*cL+bn
bq=1
br=bo-bq
if br!=0{bn=bp
ac=ac*10
ad=ad-bq
bo=br
goto Y
}
bv=bp
goto X
H:o=c
z=c+cI-1
ae=0
Z:bx=4
if uint32(bx)<=uint32(o){goto aa
}
A=o
ab:if uint32(o)<=3{goto ac
}
bD= *_i32(a,uint32(z-3))
bE=983055
bF=int32(uint32(bD)>>8)&bE+bD&bE*10
bG=bF&255*100+int32(uint32(bF)>>16)
ad: *_i32(a,uint32(y+ae<<2))=bG
bH=o-A
if bH!=0{o=bH
z=z-A
ae=ae+1
goto Z
}
goto I
aa:A=bx
goto ab
ac:by=0
af=1
ag=z
bz=A
ae:cM=int32(*_i8(a,uint32(ag)))
bA=af*cM+by
bB=1
bC=bz-bB
if bC!=0{by=bA
af=af*10
ag=ag-bB
bz=bC
goto ae
}
bG=bA
goto ad
J:bJ=2
ah=0
ai=k<<(uint(bJ)%32)
aj=ah
ak=ah
af:if uint32(aj)<42{ap=aj
goto i
}
al=0
if f==al{ap=al
goto i
}
cN= *_i32(a,uint32(e))
bK=f
am=e
an=cN
ag:bL=10000
bM=base.I32_div_u_s(an,bL)
*_i32(a,uint32(am))=an-bM*bL
ao=am+4
cO= *_i32(a,uint32(ao))
bN=cO+bM
*_i32(a,uint32(ao))=bN
bO=bK-1
if bO!=0{bK=bO
am=ao
an=bN
goto ag
}
ap=al
i:if k==0{goto j
}
bP=ak<<2
aq=l+bP
if k!=1{goto ah
}
bT=0
ai:bU=bT<<2
bV=bU+(e+bP)
cV= *_i32(a,uint32(bV))
cW= *_i32(a,uint32(bU+y))
cX= *_i32(a,uint32(aq))
*_i32(a,uint32(bV))=cV+cW*cX
j:bW=1
bX=ak+bW
if bX!=v{ai=ai+4
aj=ap+bW
ak=bX
goto af
}
goto K
ah:p=y
bQ=0
aj:ar=p+ai
cP= *_i32(a,uint32(ar))
cQ= *_i32(a,uint32(p))
cR= *_i32(a,uint32(aq))
*_i32(a,uint32(ar))=cP+cQ*cR
bR=4
bS=ar+bR
cS= *_i32(a,uint32(bS))
cT= *_i32(a,uint32(p+bR))
cU= *_i32(a,uint32(aq))
*_i32(a,uint32(bS))=cS+cT*cU
as=bQ-2
if ah-int32(uint32(Z)>>(uint(bJ)%32))&1073741822!=as{p=p+8
bQ=as
goto aj
}
if Z&4==0{goto j
}
bT=0-as
goto ai
L:cY= *_i32(a,uint32(e))
bY=f
at=e
au=cY
ak:bZ=10000
b0=base.I32_div_u_s(au,bZ)
*_i32(a,uint32(at))=au-b0*bZ
av=at+4
cZ= *_i32(a,uint32(av))
b1=cZ+b0
*_i32(a,uint32(av))=b1
b2=bY-1
if b2!=0{bY=b2
at=av
au=b1
goto ak
}
goto M
N:b4=f
ay=b3
az=e
al:b5= *_i32(a,uint32(az))
b6=100
b7=base.I32_div_u_s(b5,b6)
b8=int32(*_u8(a,uint32(b5-b7*b6)+uint32(_consts[1])))
b9=4
ca=3855
cb=int32(*_u8(a,uint32(b7)+uint32(_consts[1])))
*_i32(a,uint32(ay-3))=(b8<<(uint(b9)%32)|b8)&ca<<16|(cb<<(uint(b9)%32)|cb)&ca
cc=4
cd=ay-cc
ce=b4-1
if ce!=0{b4=ce
ay=cd
az=az+cc
goto al
}
aA=cd
goto O
P:c1= *_i32(a,uint32(e+f<<2))
aB=aA
aC=c1
am:cf=10
cg=base.I32_div_u_s(aC,cf)
c2=aC-cg*cf
*_u8(a,uint32(aB))=uint8(c2)
ch=aB-1
if uint32(ax)<=uint32(ch){aB=ch
aC=cg
goto am
}
goto Q
B:cq=0
*_i32(a,uint32(b)+4)=cq
*_i32(a,uint32(b)+16)=cq
goto C
}
func Fn2356(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var av,by,c,U,V,i,B,aw,bz,ax,ay,W,j,az,bA,aA int32
var aB,aC,X,bB,bC,bD,aD,aE,bE,C,aF,aG,bF,aH,aI,aJ int32
var bG,Y,Z,aa,aK,aL,bH,bI,bJ,aM,bK,ab,aN,aO,aP,aQ int32
var bL,ac,aR,bM,ad,bN,bO,bP,bQ,k,aS,bR,D,aT,aU,bS int32
var aV,aW,aX,bT,l,bU,n,bV,ae,af,ag,aY,aZ,bW,bX,bY int32
var a0,bZ,ah,a1,a2,a3,a4,b0,ai,a5,b1,aj,b2,b3,b4,b5 int32
var a6,ak,b6,E,b7,b8,o,p,F,q,d,b9,a7,al,am,e int32
var G,r,an,a8,s,a9,ba,bb,H,bc,h,f,t,I,u,bd int32
var ca,be,bf,ao,J,K,ap,bg,bh,aq,bi,ar,cb,g,v,L int32
var bj,bk,N,bl,bm,w,O,P,Q,bn,bo,bp,as,R,x,cc int32
var cd,bq,at,ce,cf,br,cg,bs,ch,ci,bt,cj,bu,bv,bw,ck int32
var cl,cm,au,cn,co,cp,b int32
var S,cq,cr,y,cs,ct,z,A,T,cu,bx float64
var cv,cw,cx int64
av=0
S=float64(0)
by=m.G0
c=by-48
m.G0=c
U= *_i32(a,uint32(l0))
V= *_i32(a,uint32(U)+16)
if V!=0{goto u
}
v:X=0
bB= *(*int32)(unsafe.Add(a,_consts[2]))
if bB!=0{b=X
goto b
}
if l1&268435456!=0{goto w
}
Fn13803(m,l0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if l1&134217728!=0{goto x
}
*_i32(a,uint32(l0)+8)=2
b=X
b:m.G0=c+48
return b
f:if l2==0{goto y
}
aE=46
bE= *_i32(a,uint32(l2))
C=Fn13251(m,bE,8803929,7)
a=m.M
if C==0{k=aE
goto g
}
aF=int32(*_u8(a,uint32(C)+8))
if aF==10{goto z
}
aH=C
aI=aF
A:if aI&255!=6{k=aE
goto g
}
aJ= *_i32(a,uint32(aH))
bG= *_i32(a,uint32(aJ)+16)
if bG!=1{goto B
}
bQ=int32(*_i8(a,uint32(aJ)+20))
k=bQ
g:aS=9490614
bR= *_i32(a,uint32(l2))
D=Fn13251(m,bR,9007463,8)
a=m.M
if D==0{l=aS
goto h
}
aT=int32(*_u8(a,uint32(D)+8))
if aT==10{goto C
}
aV=D
aW=aT
D:if aW&255!=6{l=aS
goto h
}
aX= *_i32(a,uint32(aV))
bT= *_i32(a,uint32(aX)+16)
if bT==0{goto E
}
l=aX+20
h:bU= *_i32(a,uint32(l2))
n=Fn13251(m,bU,8960151,9)
a=m.M
if n==0{y=S
goto i
}
bV=int32(*_u8(a,uint32(n)+8))
if bV!=5{goto F
}
cq= *_f64(a,uint32(n))
y=cq
i:a6=0
ak=base.B2i32(n==a6)
b6= *_i32(a,uint32(l2))
E=Fn13251(m,b6,8960141,9)
a=m.M
if E==a6{goto G
}
b7=int32(*_u8(a,uint32(E)+8))
if b7==5{goto H
}
ct=Fn13654(m,E)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
z=y
A=ct
o=av
p=k
F=l
q=ak
d:d=Fn11462(m,j-B+1)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if j==B{al=W
am=d
goto j
}
a7=int32(*_u8(a,uint32(W)))
switch a7-43{case 0,2:goto I
default:}
al=W
am=d
j:e=az+20
G=am
r=al
an=1
J:a8=0
if uint32(e)<=uint32(r){goto K
}
s=a8
L:a9=G+s
ba=s+r
bb=int32(*_u8(a,uint32(ba)))
if 9<uint32((bb-48)&255){goto M
}
*_u8(a,uint32(a9))=uint8(bb)
H=s+1
bc=r+H
if uint32(bc)<uint32(e){s=H
goto L
}
h=G+H
f=bc
t=H
k:if f==e{goto N
}
I=int32(*_i8(a,uint32(f)))
if p==I{u=f
goto l
}
if I&255|32!=101{goto O
}
u=f
l:if(an|base.B2i32(t==3))&1==0{goto c
}
bd=int32(*_i8(a,uint32(u)))
if p!=bd{g=h
v=u
L=bd
goto m
}
ca=46
*_u8(a,uint32(h))=uint8(ca)
be=1
bf=h+be
ao=u+be
if uint32(ao)<uint32(e){goto P
}
bi=bf
ar=ao
Q:cb=int32(*_u8(a,uint32(ar)))
g=bi
v=ar
L=cb
m:if(L|32)&255!=101{goto R
}
*_u8(a,uint32(g))=uint8(L)
bj=1
bk=g+bj
N=v+bj
if uint32(e)<=uint32(N){w=N
O=bk
goto n
}
bl=int32(*_u8(a,uint32(N)))
switch bl-43{case 0,2:goto S
default:w=N
O=bk
}
n:if uint32(e)<=uint32(w){R=w
x=O
goto e
}
P=w
Q=O
T:bn=int32(*_u8(a,uint32(P)))
if 9<uint32((bn-48)&255){R=P
x=Q
goto e
}
*_u8(a,uint32(Q))=uint8(bn)
bo=1
bp=Q+bo
as=P+bo
if uint32(as)<uint32(e){P=as
Q=bp
goto T
}
R=as
x=bp
e:if R!=e{goto c
}
cc=0
*_u8(a,uint32(x))=uint8(cc)
cd=int32(*_i8(a,uint32(d)))
if 57<cd{goto c
}
bq=x-d
at=0
ce=Fn13637(m,d,bq,c+40,c+32,at,at,at)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
switch ce-4{case 0:goto U
case 1:goto V
default:}
c:Fn11415(m,d)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
au=0
cn= *(*int32)(unsafe.Add(a,_consts[2]))
if cn!=0{b=au
goto b
}
if l1&268435456!=0{goto W
}
Fn13803(m,l0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if l1&134217728!=0{goto X
}
*_i32(a,uint32(l0)+8)=2
b=au
goto b
u:i=U+21
B=0-V
Y:aw=1
bz=int32(*_u8(a,uint32(i-aw)))
ax=bz-9
if aw<<(uint(ax)%32)&8388631!=0{goto Z
}
ay=0
aa:if ay==0{goto ab
}
aB=1
aC=B+aB
if aC!=0{i=i+aB
B=aC
goto Y
}
goto v
Z:ay=base.B2i32(uint32(ax)<=23)
goto aa
ab:W=i-1
j=0
ac:az=j+(U+V)
bA=int32(*_u8(a,uint32(az+19)))
aA=bA-9
if 23<uint32(aA){goto f
}
if int32(1)<<(uint(aA)%32)&8388631==0{goto f
}
j=j-1
goto ac
w:Fn13803(m,l0)
a=m.M
bC=m.ExcPending
if bC==0{*_i32(a,uint32(l0)+8)=1
b= -1
goto b
}
a:return 0
x: *_i32(a,uint32(l0)+8)=1
b=X
goto b
y:aD=1
z=S
A=S
o=aD
p=46
F=9490614
q=aD
goto d
z:aG= *_i32(a,uint32(C))
bF=int32(*_u8(a,uint32(aG)+16))
aH=aG+8
aI=bF
goto A
B:Y=0
Z= *(*int32)(unsafe.Add(a,_consts[3]))
if Z==Y{ac=Y
goto o
}
aa= *_i32(a,uint32(Z)+12)
aK=int32(*_u8(a,uint32(aa)))
if aK==1{aQ=aa
goto p
}
aL= *_i32(a,uint32(Z))
bH=int32(*_u8(a,uint32(aL)+24))
if bH&252==204{goto ad
}
ab=aa
aN=aK
ae:switch aN-1{case 0:aQ=ab
goto p
case 1:goto af
default:ac=Y
}
o:aR=ac
ag: *_i32(a,uint32(c)+16)=aR
Fn13880(m,8840951,c+16)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
ad=0
bN= *(*int32)(unsafe.Add(a,_consts[2]))
if bN!=0{b=ad
goto b
}
if l1&268435456!=0{goto ah
}
Fn13803(m,l0)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if l1&134217728!=0{goto ai
}
*_i32(a,uint32(l0)+8)=2
b=ad
goto b
p:bL= *_i32(a,uint32(aQ)+8)
ac=bL+20
goto o
af:aO= *_i32(a,uint32(ab)+8)
if aO!=0{goto aj
}
aP=8749315
ak:aR=aP
goto ag
ad:bI= *(*int32)(unsafe.Add(a,_consts[4]))
bJ= *_i32(a,uint32(aL)+16)
aM= *_i32(a,uint32(bI+bJ<<2))
bK=int32(*_u8(a,uint32(aM)))
ab=aM
aN=bK
goto ae
aj:aP=aO+20
goto ak
ah:Fn13803(m,l0)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto b
ai: *_i32(a,uint32(l0)+8)=1
b=ad
goto b
F:cr=Fn13654(m,n)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
y=cr
goto i
E:ae=0
af= *(*int32)(unsafe.Add(a,_consts[3]))
if af==ae{ai=ae
goto q
}
ag= *_i32(a,uint32(af)+12)
aY=int32(*_u8(a,uint32(ag)))
if aY==1{a4=ag
goto r
}
aZ= *_i32(a,uint32(af))
bW=int32(*_u8(a,uint32(aZ)+24))
if bW&252==204{goto al
}
ah=ag
a1=aY
am:switch a1-1{case 0:a4=ah
goto r
case 1:goto an
default:ai=ae
}
q:a5=ai
ao: *_i32(a,uint32(c))=a5
Fn13880(m,8395315,c)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
aj=0
b2= *(*int32)(unsafe.Add(a,_consts[2]))
if b2!=0{b=aj
goto b
}
if l1&268435456!=0{goto ap
}
Fn13803(m,l0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if l1&134217728!=0{goto aq
}
*_i32(a,uint32(l0)+8)=2
b=aj
goto b
C:aU= *_i32(a,uint32(D))
bS=int32(*_u8(a,uint32(aU)+16))
aV=aU+8
aW=bS
goto D
r:b0= *_i32(a,uint32(a4)+8)
ai=b0+20
goto q
an:a2= *_i32(a,uint32(ah)+8)
if a2!=0{goto ar
}
a3=8749315
as:a5=a3
goto ao
al:bX= *(*int32)(unsafe.Add(a,_consts[4]))
bY= *_i32(a,uint32(aZ)+16)
a0= *_i32(a,uint32(bX+bY<<2))
bZ=int32(*_u8(a,uint32(a0)))
ah=a0
a1=bZ
goto am
ar:a3=a2+20
goto as
ap:Fn13803(m,l0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto b
aq: *_i32(a,uint32(l0)+8)=1
b=aj
goto b
G:z=y
A=S
o=1
p=k
F=l
q=ak
goto d
H:cs= *_f64(a,uint32(E))
z=y
A=cs
o=av
p=k
F=l
q=ak
goto d
I: *_u8(a,uint32(d))=uint8(a7)
al=i
am=d+1
goto j
s: *_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=bx
Fn11415(m,d)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
b=0
goto b
V:T= *_f64(a,uint32(c)+32)
if bq<2{goto t
}
if base.F64_ne(T,float64(0))!=0{goto t
}
ci=Fn37992(m,d,9363050)
a=m.M
bt=ci+d
cj=int32(*_u8(a,uint32(bt)))
if cj!=0{goto at
}
bu=0
au:if bu!=0{goto c
}
av:bv=0
if q|base.B2i32(base.F64_gt(z,T)==bv)==bv{goto c
}
bw=0
if o|base.B2i32(base.F64_lt(A,T)==bw)==bw{goto c
}
Fn13803(m,l0)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cu= *_f64(a,uint32(c)+32)
bx=cu
goto s
U:if q==0{goto aw
}
ax:if o==0{goto ay
}
az:Fn13803(m,l0)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
cx= *_i64(a,uint32(c)+40)
bx=base.F64_convert_i64_s(cx)
goto s
K:h=G
f=r
t=a8
goto k
M:h=a9
f=ba
t=s
goto k
O:if l1&8192==0{goto c
}
br=Fn37989(m,F,I)
a=m.M
cg=int32(*_u8(a,uint32(br)))
if cg==I&255{goto aA
}
bs=0
aB:if bs==0{goto c
}
if an&1!=0{goto aC
}
if t!=3{goto c
}
aD:G=h
r=f+1
an=0
goto J
N:u=e
goto l
P:J=bf
K=ao
aE:ap=int32(*_u8(a,uint32(K)))
if 9<uint32((ap-48)&255){g=J
v=K
L=ap
goto m
}
*_u8(a,uint32(J))=uint8(ap)
bg=1
bh=J+bg
aq=K+bg
if uint32(aq)<uint32(e){J=bh
K=aq
goto aE
}
bi=bh
ar=aq
goto Q
R:R=v
x=g
goto e
S: *_u8(a,uint32(g)+1)=uint8(bl)
bm=2
w=v+bm
O=g+bm
goto n
aA:bs=br
goto aB
aC:if 4294967293<=uint32(t-4){goto aD
}
goto c
aw:cv= *_i64(a,uint32(c)+40)
if base.F64_gt(z,base.F64_convert_i64_s(cv))!=0{goto c
}
goto ax
ay:cw= *_i64(a,uint32(c)+40)
if base.F64_lt(A,base.F64_convert_i64_s(cw))!=0{goto c
}
goto az
t:if 18437736874454810623<uint64(base.I64_reinterpret_f64(T)<<1){goto c
}
goto av
at:bu=bt
goto au
W:Fn13803(m,l0)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto b
X: *_i32(a,uint32(l0)+8)=1
b=au
goto b
}
func Fn2779(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var fe,b,ff,d,e,a7,fg,fh,fi,a8,a9,fj,ba,bb,fk,fl int32
var fm,bc,f,fn,fo,fp,fq,bd,be,fr,bf,bg,fs,ft,fu,bh int32
var g,fv,fw,G,fx,fy,O,fz,aM,fA,bi,aj,aN,fB,bj,fC int32
var fD,bk,ak,bl,fE,P,Q,bm,fF,aO,bn,bo,fG,bp,fH,bq int32
var br,bs,al,bt,am,bu,bv,bw,bx,by,bz,s,t,bA,bB,bC int32
var bD,bE,bF,bG,bH,fI,fJ,fK,bI,fL,fM,fN,bJ,bK,fO,bL int32
var bM,fP,fQ,fR,bN,h,fS,fT,fU,fV,bO,bP,fW,bQ,bR,fX int32
var fY,fZ,bS,i,f0,f1,H,f2,f3,R,f4,aP,f5,bT,an,aQ int32
var f6,bU,f7,f8,bV,ao,bW,f9,S,T,bX,ga,aR,bY,bZ,gb int32
var b0,gc,b1,b2,b3,ap,b4,aq,b5,b6,b7,b8,b9,ca,u,v int32
var cb,cc,cd,ce,cf,cg,ch,ci,gd,ge,gf,cj,gg,gh,gi,ck int32
var cl,gj,cm,cn,gk,gl,gm,co,j,gn,gp,gq,gr,cp,cq,gs int32
var cr,cs,gt,gu,gv,ct,k,gw,gx,I,gy,gz,U,gA,aS,gB int32
var cu,ar,aT,gC,cv,gD,gE,cw,as,cx,gF,V,W,cy,gG,aU int32
var cz,cA,gH,cB,gI,cC,cD,cE,at,cF,au,cG,cH,cI,cJ,cK int32
var cL,w,x,cM,cN,cO,cP,cQ,cR,cS,cT,gJ,gK,gL,gM,gN int32
var gO,gP,gQ,gR,gS,gT,gU,gV,cU,gW,gX,gY,cV,cW,gZ,cX int32
var cY,g0,g1,g2,cZ,l,g3,g4,g5,g6,c0,c1,g7,c2,c3,g8 int32
var g9,ha,c4,n,hb,hc,J,hd,he,X,hf,aV,hg,c5,av,aW int32
var hh,c6,hi,hj,c7,aw,c8,hk,Y,Z,c9,hl,aX,da,db,hm int32
var dc,hn,dd,de,df,ax,dg,ay,dh,di,dj,dk,dl,dm,y,z int32
var dn,do,dp,dq,dr,ds,dt,du,ho,hp,hq,dv,hr,hs,ht,dw int32
var dx,hu,dy,dz,hv,hw,hx,dA,o,hy,hz,hA,hB,dB,dC,hC int32
var dD,dE,hD,hE,hF,dF,p,hG,hH,K,hI,hJ,aa,hK,aY,hL int32
var dG,az,aZ,hM,dH,hN,hO,dI,aA,dJ,hP,ab,ac,dK,hQ,a0 int32
var dL,dM,hR,dN,hS,dO,dP,dQ,aB,dR,aC,dS,dT,dU,dV,dW int32
var dX,A,B,dY,dZ,d0,d1,d2,d3,d4,d5,hT,hU,hV,d6,hW int32
var hX,hY,d7,d8,hZ,d9,ea,h0,h1,h2,eb,q,h3,h4,h5,h6 int32
var ec,ed,h7,ee,ef,h8,h9,ia,eg,r,ib,ic,L,id,ie,ad int32
var ig,a1,ih,eh,aD,a2,ii,ei,ij,ik,ej,aE,ek,il,ae,af int32
var el,im,a3,em,en,in,eo,io,ep,eq,er,aF,es,aG,et,eu int32
var ev,ew,ex,ey,C,D,ez,eA,eB,eC,eD,eE,eF,eG,ip,iq int32
var ir,N,is,it,ag,iu,a4,iv,eH,aH,a5,iw,eI,ix,iy,eJ int32
var aI,eK,iz,ah,ai,eL,iA,a6,eM,eN,iB,eO,iC,eP,eQ,eR int32
var aJ,eS,aK,eT,eU,eV,eW,eX,eY,E,F,eZ,e0,e1,e2,e3 int32
var e4,e5,e6,iD,iE,iF,c,iG,aL int32
var iH,e7,iI,iJ,iK,iL,iM,iN,iO,iP,iQ,iR,e8,iS,iT,iU int64
var iV,iW,iX,iY,iZ,i0,i1,e9,i2,i3,i4,i5,i6,i7,i8,i9 int64
var ja,jb,fa,jc,jd,je,jf,jg,jh,ji,jj,jk,jl,fb,jm,jn int64
var jo,jp,jq,jr,js,jt,ju,jv,fc,jw,jx,jy,jz,jA,jB,jC int64
var jD,jE,jF,fd,jG,jH,jI,jJ,jK,jL,jM,jN,jO,jP int64
fe=m.G0
b=fe-208
m.G0=b
if l1==l2{goto D
}
d=l2
E:e= -1
switch l0-1{case 0:goto F
case 1:goto G
case 2:goto H
case 3:goto I
case 4:goto J
case 5:goto K
case 6:goto L
default:aL=e
case 8:goto M
case 9:goto N
case 10:goto O
case 11:goto P
case 12:goto Q
}
o:m.G0=b+208
return aL
D:ff= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+192)=ff
iH= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+184)=iH
d=b+184
goto E
b:if d!=b+184{aL=c
goto o
}
if c!=0{aL=c
goto o
}
Fn13803(m,d)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
aL=0
goto o
Q:N= *(*int32)(unsafe.Add(a,_consts[5]))
is= *_i32(a,uint32(N)+24)
it= *_i32(a,uint32(N)+16)
ag=Fn11462(m,(is-int32(uint32(it^-1)>>30)&1)<<4- -64)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
fd=0
*_i64(a,uint32(ag)+8)=fd
*_i64(a,uint32(ag))=fd
a4=ag+16
Fn13598(m,a4,N)
a=m.M
iv=m.ExcPending
if iv!=0{goto a
}
eH=0
*_i32(a,uint32(a4)+24)=eH
aH= *_i32(a,uint32(N)+24)
if aH==eH{goto p
}
a5=ag+48
iw=int32(*_u8(a,uint32(N)+19))
if iw&2==0{goto w
}
eI= *_i32(a,uint32(N)+216)
if eI==0{goto w
}
ix= *(*int32)(unsafe.Add(a,_consts[6]))
iy= *_i32(a,uint32(ix+eI))
eJ=iy
R:aI= *_i32(a,uint32(eJ))
eK=aI+aH<<4
iz=int32(*_u8(a,uint32(N)))
if iz!=1{goto S
}
eR=aH&3
if eR!=0{goto T
}
eX=a5
eY=aI
U:if uint32((aH-1)&268435455)<3{goto p
}
E=eX
F=eY
V:jI= *_i64(a,uint32(F)+8)
*_i64(a,uint32(E)+8)=jI
jJ= *_i64(a,uint32(F))
*_i64(a,uint32(E))=jJ
eZ=24
jK= *_i64(a,uint32(F+eZ))
*_i64(a,uint32(E+eZ))=jK
e0=16
jL= *_i64(a,uint32(F+e0))
*_i64(a,uint32(E+e0))=jL
e1=40
jM= *_i64(a,uint32(F+e1))
*_i64(a,uint32(E+e1))=jM
e2=32
jN= *_i64(a,uint32(F+e2))
*_i64(a,uint32(E+e2))=jN
e3=48
jO= *_i64(a,uint32(F+e3))
*_i64(a,uint32(E+e3))=jO
e4=56
jP= *_i64(a,uint32(F+e4))
*_i64(a,uint32(E+e4))=jP
e5= -64
e6=F-e5
if e6!=eK{E=E-e5
F=e6
goto V
}
p:Fn14160(m,ag)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=a4
iE= *_i32(a,uint32(d))
Fn14176(m,ag,iE-16)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
c=0
goto b
O:d6=1
hW=Fn2785(m,d,b+204,d6,d6)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
if hW==0{goto W
}
h4=Fn2785(m,l3,b+200,2,1)
a=m.M
h5=m.ExcPending
if h5!=0{goto a
}
if h4==0{goto X
}
ic= *_i32(a,uint32(b)+200)
L= *(*int32)(unsafe.Add(a,_consts[5]))
id= *_i32(a,uint32(L)+24)
ie= *_i32(a,uint32(L)+16)
ad=Fn11462(m,(id-int32(uint32(ie^-1)>>30)&1)<<4- -64)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
fc=0
*_i64(a,uint32(ad)+8)=fc
*_i64(a,uint32(ad))=fc
a1=ad+16
Fn13598(m,a1,L)
a=m.M
ih=m.ExcPending
if ih!=0{goto a
}
eh=0
*_i32(a,uint32(a1)+24)=eh
aD= *_i32(a,uint32(L)+24)
if aD==eh{goto q
}
a2=ad+48
ii=int32(*_u8(a,uint32(L)+19))
if ii&2==0{goto x
}
ei= *_i32(a,uint32(L)+216)
if ei==0{goto x
}
ij= *(*int32)(unsafe.Add(a,_consts[6]))
ik= *_i32(a,uint32(ij+ei))
ej=ik
Y:aE= *_i32(a,uint32(ej))
ek=aE+aD<<4
il=int32(*_u8(a,uint32(L)))
if il!=1{goto Z
}
er=aD&3
if er!=0{goto aa
}
ex=a2
ey=aE
ab:if uint32((aD-1)&268435455)<3{goto q
}
C=ex
D=ey
ac:jy= *_i64(a,uint32(D)+8)
*_i64(a,uint32(C)+8)=jy
jz= *_i64(a,uint32(D))
*_i64(a,uint32(C))=jz
ez=24
jA= *_i64(a,uint32(D+ez))
*_i64(a,uint32(C+ez))=jA
eA=16
jB= *_i64(a,uint32(D+eA))
*_i64(a,uint32(C+eA))=jB
eB=40
jC= *_i64(a,uint32(D+eB))
*_i64(a,uint32(C+eB))=jC
eC=32
jD= *_i64(a,uint32(D+eC))
*_i64(a,uint32(C+eC))=jD
eD=48
jE= *_i64(a,uint32(D+eD))
*_i64(a,uint32(C+eD))=jE
eE=56
jF= *_i64(a,uint32(D+eE))
*_i64(a,uint32(C+eE))=jF
eF= -64
eG=D-eF
if eG!=ek{C=C-eF
D=eG
goto ac
}
q:Fn14160(m,ad)
a=m.M
ip=m.ExcPending
if ip!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=a1
iq= *_i32(a,uint32(b)+204)
Fn14182(m,ad,iq,ic)
a=m.M
ir=m.ExcPending
if ir!=0{goto a
}
c=0
goto b
N:dv=1
hr=Fn2785(m,d,b+204,dv,dv)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
if hr==0{goto ad
}
hz=Fn2785(m,l3,b+200,2,1)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
if hz==0{goto ae
}
hH= *_i32(a,uint32(b)+200)
K= *(*int32)(unsafe.Add(a,_consts[5]))
hI= *_i32(a,uint32(K)+24)
hJ= *_i32(a,uint32(K)+16)
aa=Fn11462(m,(hI-int32(uint32(hJ^-1)>>30)&1)<<4- -64)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
fb=0
*_i64(a,uint32(aa)+8)=fb
*_i64(a,uint32(aa))=fb
aY=aa+16
Fn13598(m,aY,K)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
dG=0
*_i32(a,uint32(aY)+24)=dG
az= *_i32(a,uint32(K)+24)
if az==dG{goto r
}
aZ=aa+48
hM=int32(*_u8(a,uint32(K)+19))
if hM&2==0{goto y
}
dH= *_i32(a,uint32(K)+216)
if dH==0{goto y
}
hN= *(*int32)(unsafe.Add(a,_consts[6]))
hO= *_i32(a,uint32(hN+dH))
dI=hO
af:aA= *_i32(a,uint32(dI))
dJ=aA+az<<4
hP=int32(*_u8(a,uint32(K)))
if hP!=1{goto ag
}
dQ=az&3
if dQ!=0{goto ah
}
dW=aZ
dX=aA
ai:if uint32((az-1)&268435455)<3{goto r
}
A=dW
B=dX
aj:jo= *_i64(a,uint32(B)+8)
*_i64(a,uint32(A)+8)=jo
jp= *_i64(a,uint32(B))
*_i64(a,uint32(A))=jp
dY=24
jq= *_i64(a,uint32(B+dY))
*_i64(a,uint32(A+dY))=jq
dZ=16
jr= *_i64(a,uint32(B+dZ))
*_i64(a,uint32(A+dZ))=jr
d0=40
js= *_i64(a,uint32(B+d0))
*_i64(a,uint32(A+d0))=js
d1=32
jt= *_i64(a,uint32(B+d1))
*_i64(a,uint32(A+d1))=jt
d2=48
ju= *_i64(a,uint32(B+d2))
*_i64(a,uint32(A+d2))=ju
d3=56
jv= *_i64(a,uint32(B+d3))
*_i64(a,uint32(A+d3))=jv
d4= -64
d5=B-d4
if d5!=dJ{A=A-d4
B=d5
goto aj
}
r:Fn14160(m,aa)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=aY
hU= *_i32(a,uint32(b)+204)
Fn14180(m,aa,hU,hH)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
c=0
goto b
M:cU=1
gW=Fn2785(m,d,b+204,cU,cU)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
if gW==0{goto ak
}
g4=Fn2785(m,l3,b+200,2,1)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
if g4==0{goto al
}
hc= *_i32(a,uint32(b)+200)
J= *(*int32)(unsafe.Add(a,_consts[5]))
hd= *_i32(a,uint32(J)+24)
he= *_i32(a,uint32(J)+16)
X=Fn11462(m,(hd-int32(uint32(he^-1)>>30)&1)<<4- -64)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
fa=0
*_i64(a,uint32(X)+8)=fa
*_i64(a,uint32(X))=fa
aV=X+16
Fn13598(m,aV,J)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
c5=0
*_i32(a,uint32(aV)+24)=c5
av= *_i32(a,uint32(J)+24)
if av==c5{goto s
}
aW=X+48
hh=int32(*_u8(a,uint32(J)+19))
if hh&2==0{goto z
}
c6= *_i32(a,uint32(J)+216)
if c6==0{goto z
}
hi= *(*int32)(unsafe.Add(a,_consts[6]))
hj= *_i32(a,uint32(hi+c6))
c7=hj
am:aw= *_i32(a,uint32(c7))
c8=aw+av<<4
hk=int32(*_u8(a,uint32(J)))
if hk!=1{goto an
}
df=av&3
if df!=0{goto ao
}
dl=aW
dm=aw
ap:if uint32((av-1)&268435455)<3{goto s
}
y=dl
z=dm
aq:je= *_i64(a,uint32(z)+8)
*_i64(a,uint32(y)+8)=je
jf= *_i64(a,uint32(z))
*_i64(a,uint32(y))=jf
dn=24
jg= *_i64(a,uint32(z+dn))
*_i64(a,uint32(y+dn))=jg
do=16
jh= *_i64(a,uint32(z+do))
*_i64(a,uint32(y+do))=jh
dp=40
ji= *_i64(a,uint32(z+dp))
*_i64(a,uint32(y+dp))=ji
dq=32
jj= *_i64(a,uint32(z+dq))
*_i64(a,uint32(y+dq))=jj
dr=48
jk= *_i64(a,uint32(z+dr))
*_i64(a,uint32(y+dr))=jk
ds=56
jl= *_i64(a,uint32(z+ds))
*_i64(a,uint32(y+ds))=jl
dt= -64
du=z-dt
if du!=c8{y=y-dt
z=du
goto aq
}
s:Fn14160(m,X)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=aV
hp= *_i32(a,uint32(b)+204)
Fn14181(m,X,hp,hc)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
c=0
goto b
L:gU=Fn2786(m,1841,l1,d,l3,7)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
c=gU
goto b
K:gS=Fn2786(m,1840,l1,d,l3,6)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
c=gS
goto b
J:gQ=Fn2787(m,1839,l1,d,l3)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
c=gQ
goto b
I:gO=Fn2787(m,1838,l1,d,l3)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
c=gO
goto b
P:gM=Fn2786(m,1837,l1,d,l3,12)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
c=gM
goto b
H:cj=1
gg=Fn2785(m,d,b+204,cj,cj)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
if gg==0{goto ar
}
gp=Fn2785(m,l3,b+200,2,1)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
if gp==0{goto as
}
gx= *_i32(a,uint32(b)+200)
I= *(*int32)(unsafe.Add(a,_consts[5]))
gy= *_i32(a,uint32(I)+24)
gz= *_i32(a,uint32(I)+16)
U=Fn11462(m,(gy-int32(uint32(gz^-1)>>30)&1)<<4- -64)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
e9=0
*_i64(a,uint32(U)+8)=e9
*_i64(a,uint32(U))=e9
aS=U+16
Fn13598(m,aS,I)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
cu=0
*_i32(a,uint32(aS)+24)=cu
ar= *_i32(a,uint32(I)+24)
if ar==cu{goto t
}
aT=U+48
gC=int32(*_u8(a,uint32(I)+19))
if gC&2==0{goto A
}
cv= *_i32(a,uint32(I)+216)
if cv==0{goto A
}
gD= *(*int32)(unsafe.Add(a,_consts[6]))
gE= *_i32(a,uint32(gD+cv))
cw=gE
at:as= *_i32(a,uint32(cw))
cx=as+ar<<4
gF=int32(*_u8(a,uint32(I)))
if gF!=1{goto au
}
cE=ar&3
if cE!=0{goto av
}
cK=aT
cL=as
aw:if uint32((ar-1)&268435455)<3{goto t
}
w=cK
x=cL
ax:i4= *_i64(a,uint32(x)+8)
*_i64(a,uint32(w)+8)=i4
i5= *_i64(a,uint32(x))
*_i64(a,uint32(w))=i5
cM=24
i6= *_i64(a,uint32(x+cM))
*_i64(a,uint32(w+cM))=i6
cN=16
i7= *_i64(a,uint32(x+cN))
*_i64(a,uint32(w+cN))=i7
cO=40
i8= *_i64(a,uint32(x+cO))
*_i64(a,uint32(w+cO))=i8
cP=32
i9= *_i64(a,uint32(x+cP))
*_i64(a,uint32(w+cP))=i9
cQ=48
ja= *_i64(a,uint32(x+cQ))
*_i64(a,uint32(w+cQ))=ja
cR=56
jb= *_i64(a,uint32(x+cR))
*_i64(a,uint32(w+cR))=jb
cS= -64
cT=x-cS
if cT!=cx{w=w-cS
x=cT
goto ax
}
t:Fn14160(m,U)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=aS
gK= *_i32(a,uint32(b)+204)
Fn14177(m,U,gK,gx)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
c=0
goto b
G:bI=1
fL=Fn2785(m,d,b+204,bI,bI)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
if fL==0{goto ay
}
fT=Fn2785(m,l3,b+200,2,1)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
if fT==0{goto az
}
f1= *_i32(a,uint32(b)+200)
H= *(*int32)(unsafe.Add(a,_consts[5]))
f2= *_i32(a,uint32(H)+24)
f3= *_i32(a,uint32(H)+16)
R=Fn11462(m,(f2-int32(uint32(f3^-1)>>30)&1)<<4- -64)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
e8=0
*_i64(a,uint32(R)+8)=e8
*_i64(a,uint32(R))=e8
aP=R+16
Fn13598(m,aP,H)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
bT=0
*_i32(a,uint32(aP)+24)=bT
an= *_i32(a,uint32(H)+24)
if an==bT{goto u
}
aQ=R+48
f6=int32(*_u8(a,uint32(H)+19))
if f6&2==0{goto B
}
bU= *_i32(a,uint32(H)+216)
if bU==0{goto B
}
f7= *(*int32)(unsafe.Add(a,_consts[6]))
f8= *_i32(a,uint32(f7+bU))
bV=f8
aA:ao= *_i32(a,uint32(bV))
bW=ao+an<<4
f9=int32(*_u8(a,uint32(H)))
if f9!=1{goto aB
}
b3=an&3
if b3!=0{goto aC
}
b9=aQ
ca=ao
aD:if uint32((an-1)&268435455)<3{goto u
}
u=b9
v=ca
aE:iU= *_i64(a,uint32(v)+8)
*_i64(a,uint32(u)+8)=iU
iV= *_i64(a,uint32(v))
*_i64(a,uint32(u))=iV
cb=24
iW= *_i64(a,uint32(v+cb))
*_i64(a,uint32(u+cb))=iW
cc=16
iX= *_i64(a,uint32(v+cc))
*_i64(a,uint32(u+cc))=iX
cd=40
iY= *_i64(a,uint32(v+cd))
*_i64(a,uint32(u+cd))=iY
ce=32
iZ= *_i64(a,uint32(v+ce))
*_i64(a,uint32(u+ce))=iZ
cf=48
i0= *_i64(a,uint32(v+cf))
*_i64(a,uint32(u+cf))=i0
cg=56
i1= *_i64(a,uint32(v+cg))
*_i64(a,uint32(u+cg))=i1
ch= -64
ci=v-ch
if ci!=bW{u=u-ch
v=ci
goto aE
}
u:Fn14160(m,R)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=aP
ge= *_i32(a,uint32(b)+204)
Fn14157(m,R,ge,f1)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
c=0
goto b
F:a7=1
fg=Fn2785(m,d,b+204,a7,a7)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
if fg==0{goto aF
}
fo=Fn2785(m,l3,b+200,2,1)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
if fo==0{goto aG
}
fw= *_i32(a,uint32(b)+200)
G= *(*int32)(unsafe.Add(a,_consts[5]))
fx= *_i32(a,uint32(G)+24)
fy= *_i32(a,uint32(G)+16)
O=Fn11462(m,(fx-int32(uint32(fy^-1)>>30)&1)<<4- -64)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
e7=0
*_i64(a,uint32(O)+8)=e7
*_i64(a,uint32(O))=e7
aM=O+16
Fn13598(m,aM,G)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
bi=0
*_i32(a,uint32(aM)+24)=bi
aj= *_i32(a,uint32(G)+24)
if aj==bi{goto v
}
aN=O+48
fB=int32(*_u8(a,uint32(G)+19))
if fB&2==0{goto C
}
bj= *_i32(a,uint32(G)+216)
if bj==0{goto C
}
fC= *(*int32)(unsafe.Add(a,_consts[6]))
fD= *_i32(a,uint32(fC+bj))
bk=fD
aH:ak= *_i32(a,uint32(bk))
bl=ak+aj<<4
fE=int32(*_u8(a,uint32(G)))
if fE!=1{goto aI
}
bs=aj&3
if bs!=0{goto aJ
}
by=aN
bz=ak
aK:if uint32((aj-1)&268435455)<3{goto v
}
s=by
t=bz
aL:iK= *_i64(a,uint32(t)+8)
*_i64(a,uint32(s)+8)=iK
iL= *_i64(a,uint32(t))
*_i64(a,uint32(s))=iL
bA=24
iM= *_i64(a,uint32(t+bA))
*_i64(a,uint32(s+bA))=iM
bB=16
iN= *_i64(a,uint32(t+bB))
*_i64(a,uint32(s+bB))=iN
bC=40
iO= *_i64(a,uint32(t+bC))
*_i64(a,uint32(s+bC))=iO
bD=32
iP= *_i64(a,uint32(t+bD))
*_i64(a,uint32(s+bD))=iP
bE=48
iQ= *_i64(a,uint32(t+bE))
*_i64(a,uint32(s+bE))=iQ
bF=56
iR= *_i64(a,uint32(t+bF))
*_i64(a,uint32(s+bF))=iR
bG= -64
bH=t-bG
if bH!=bl{s=s-bG
t=bH
goto aL
}
v:Fn14160(m,O)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=aM
fJ= *_i32(a,uint32(b)+204)
Fn14156(m,O,fJ,fw)
a=m.M
fK=m.ExcPending
if fK==0{c=0
goto b
}
a:return 0
aF:fi= *(*int32)(unsafe.Add(a,_consts[2]))
if fi!=0{c=e
goto b
}
a8=int32(*_u8(a,uint32(d)+8))
if a8==10{goto aM
}
ba=d
bb=a8
aN:switch bb&255-2{case 0:goto aO
case 1:goto aP
case 2:goto aQ
case 3:goto aR
case 4:goto aS
case 5:goto aT
case 6:goto aU
case 7:goto aV
case 8,9,13,15:goto aW
case 10:goto aX
case 11:goto aY
case 12:goto aZ
case 14:goto a0
case 16:goto a1
case 17:goto a2
default:bc=8793884
}
a3:f=bc
c: *_i32(a,uint32(b)+16)=f
Fn13878(m,8752148,b+16)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
c=e
goto b
a1:bc=8787396
goto a3
aP:f=8879606
goto c
aO:f=8905609
goto c
aW:base.Wasm_trap_unreachable()
for{}
a2:f=8524527
goto c
a0:f=9023364
goto c
aZ:f=9017202
goto c
aT:f=8423666
goto c
aY:f=8952703
goto c
aX:f=8952984
goto c
aV:f=8987399
goto c
aS:f=8850815
goto c
aR:f=8524692
goto c
aQ:f=8482294
goto c
aU:fk= *_i32(a,uint32(ba))
fl= *_i32(a,uint32(fk)+16)
fm= *_i32(a,uint32(fl)+4)
f=fm+20
goto c
aM:a9= *_i32(a,uint32(d))
fj=int32(*_u8(a,uint32(a9)+16))
ba=a9+8
bb=fj
goto aN
aG:fq= *(*int32)(unsafe.Add(a,_consts[2]))
if fq!=0{c=e
goto b
}
bd=int32(*_u8(a,uint32(l3)+8))
if bd==10{goto a4
}
bf=l3
bg=bd
a5:switch bg&255-2{case 0:goto a6
case 1:goto a7
case 2:goto a8
case 3:goto a9
case 4:goto ba
case 5:goto bb
case 6:goto bc
case 7:goto bd
case 8,9,13,15:goto be
case 10:goto bf
case 11:goto bg
case 12:goto bh
case 14:goto bi
case 16:goto bj
case 17:goto bk
default:bh=8793884
}
bl:g=bh
d: *_i32(a,uint32(b))=g
Fn13878(m,8752148,b)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
c=e
goto b
bj:bh=8787396
goto bl
a7:g=8879606
goto d
a6:g=8905609
goto d
be:base.Wasm_trap_unreachable()
for{}
bk:g=8524527
goto d
bi:g=9023364
goto d
bh:g=9017202
goto d
bb:g=8423666
goto d
bg:g=8952703
goto d
bf:g=8952984
goto d
bd:g=8987399
goto d
ba:g=8850815
goto d
a9:g=8524692
goto d
a8:g=8482294
goto d
bc:fs= *_i32(a,uint32(bf))
ft= *_i32(a,uint32(fs)+16)
fu= *_i32(a,uint32(ft)+4)
g=fu+20
goto d
a4:be= *_i32(a,uint32(l3))
fr=int32(*_u8(a,uint32(be)+16))
bf=be+8
bg=fr
goto a5
C:bk=G+32
goto aH
aI:P=aN
Q=ak
bm:bm=4
fF= *_i32(a,uint32(Q+bm))
aO= *_i32(a,uint32(Q))
bn=8
bo= *_i32(a,uint32(Q+bn))
*_i32(a,uint32(P+bn))=bo
*_i32(a,uint32(P+bm))=fF
*_i32(a,uint32(P))=aO
if bo&65280!=0{goto bn
}
bo:bp=12
fH= *_i32(a,uint32(Q+bp))
*_i32(a,uint32(P+bp))=fH
bq=16
br=Q+bq
if br!=bl{P=P+bq
Q=br
goto bm
}
goto v
bn:fG= *_i32(a,uint32(aO))
*_i32(a,uint32(aO))=fG+1
goto bo
aJ:al=aN
bt=bs
am=ak
bp:iI= *_i64(a,uint32(am)+8)
*_i64(a,uint32(al)+8)=iI
iJ= *_i64(a,uint32(am))
*_i64(a,uint32(al))=iJ
bu=16
bv=al+bu
bw=am+bu
bx=bt-1
if bx!=0{al=bv
bt=bx
am=bw
goto bp
}
by=bv
bz=bw
goto aK
ay:fN= *(*int32)(unsafe.Add(a,_consts[2]))
if fN!=0{c=e
goto b
}
bJ=int32(*_u8(a,uint32(d)+8))
if bJ==10{goto bq
}
bL=d
bM=bJ
br:switch bM&255-2{case 0:goto bs
case 1:goto bt
case 2:goto bu
case 3:goto bv
case 4:goto bw
case 5:goto bx
case 6:goto by
case 7:goto bz
case 8,9,13,15:goto bA
case 10:goto bB
case 11:goto bC
case 12:goto bD
case 14:goto bE
case 16:goto bF
case 17:goto bG
default:bN=8793884
}
bH:h=bN
e: *_i32(a,uint32(b)+48)=h
Fn13878(m,8752148,b+48)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
c=e
goto b
bF:bN=8787396
goto bH
bt:h=8879606
goto e
bs:h=8905609
goto e
bA:base.Wasm_trap_unreachable()
for{}
bG:h=8524527
goto e
bE:h=9023364
goto e
bD:h=9017202
goto e
bx:h=8423666
goto e
bC:h=8952703
goto e
bB:h=8952984
goto e
bz:h=8987399
goto e
bw:h=8850815
goto e
bv:h=8524692
goto e
bu:h=8482294
goto e
by:fP= *_i32(a,uint32(bL))
fQ= *_i32(a,uint32(fP)+16)
fR= *_i32(a,uint32(fQ)+4)
h=fR+20
goto e
bq:bK= *_i32(a,uint32(d))
fO=int32(*_u8(a,uint32(bK)+16))
bL=bK+8
bM=fO
goto br
az:fV= *(*int32)(unsafe.Add(a,_consts[2]))
if fV!=0{c=e
goto b
}
bO=int32(*_u8(a,uint32(l3)+8))
if bO==10{goto bI
}
bQ=l3
bR=bO
bJ:switch bR&255-2{case 0:goto bK
case 1:goto bL
case 2:goto bM
case 3:goto bN
case 4:goto bO
case 5:goto bP
case 6:goto bQ
case 7:goto bR
case 8,9,13,15:goto bS
case 10:goto bT
case 11:goto bU
case 12:goto bV
case 14:goto bW
case 16:goto bX
case 17:goto bY
default:bS=8793884
}
bZ:i=bS
f: *_i32(a,uint32(b)+32)=i
Fn13878(m,8752148,b+32)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
c=e
goto b
bX:bS=8787396
goto bZ
bL:i=8879606
goto f
bK:i=8905609
goto f
bS:base.Wasm_trap_unreachable()
for{}
bY:i=8524527
goto f
bW:i=9023364
goto f
bV:i=9017202
goto f
bP:i=8423666
goto f
bU:i=8952703
goto f
bT:i=8952984
goto f
bR:i=8987399
goto f
bO:i=8850815
goto f
bN:i=8524692
goto f
bM:i=8482294
goto f
bQ:fX= *_i32(a,uint32(bQ))
fY= *_i32(a,uint32(fX)+16)
fZ= *_i32(a,uint32(fY)+4)
i=fZ+20
goto f
bI:bP= *_i32(a,uint32(l3))
fW=int32(*_u8(a,uint32(bP)+16))
bQ=bP+8
bR=fW
goto bJ
B:bV=H+32
goto aA
aB:S=aQ
T=ao
b0:bX=4
ga= *_i32(a,uint32(T+bX))
aR= *_i32(a,uint32(T))
bY=8
bZ= *_i32(a,uint32(T+bY))
*_i32(a,uint32(S+bY))=bZ
*_i32(a,uint32(S+bX))=ga
*_i32(a,uint32(S))=aR
if bZ&65280!=0{goto b1
}
b2:b0=12
gc= *_i32(a,uint32(T+b0))
*_i32(a,uint32(S+b0))=gc
b1=16
b2=T+b1
if b2!=bW{S=S+b1
T=b2
goto b0
}
goto u
b1:gb= *_i32(a,uint32(aR))
*_i32(a,uint32(aR))=gb+1
goto b2
aC:ap=aQ
b4=b3
aq=ao
b3:iS= *_i64(a,uint32(aq)+8)
*_i64(a,uint32(ap)+8)=iS
iT= *_i64(a,uint32(aq))
*_i64(a,uint32(ap))=iT
b5=16
b6=ap+b5
b7=aq+b5
b8=b4-1
if b8!=0{ap=b6
b4=b8
aq=b7
goto b3
}
b9=b6
ca=b7
goto aD
ar:gi= *(*int32)(unsafe.Add(a,_consts[2]))
if gi!=0{c=e
goto b
}
ck=int32(*_u8(a,uint32(d)+8))
if ck==10{goto b4
}
cm=d
cn=ck
b5:switch cn&255-2{case 0:goto b6
case 1:goto b7
case 2:goto b8
case 3:goto b9
case 4:goto ca
case 5:goto cb
case 6:goto cc
case 7:goto cd
case 8,9,13,15:goto ce
case 10:goto cf
case 11:goto cg
case 12:goto ch
case 14:goto ci
case 16:goto cj
case 17:goto ck
default:co=8793884
}
cl:j=co
g: *_i32(a,uint32(b)+80)=j
Fn13878(m,8752148,b+80)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
c=e
goto b
cj:co=8787396
goto cl
b7:j=8879606
goto g
b6:j=8905609
goto g
ce:base.Wasm_trap_unreachable()
for{}
ck:j=8524527
goto g
ci:j=9023364
goto g
ch:j=9017202
goto g
cb:j=8423666
goto g
cg:j=8952703
goto g
cf:j=8952984
goto g
cd:j=8987399
goto g
ca:j=8850815
goto g
b9:j=8524692
goto g
b8:j=8482294
goto g
cc:gk= *_i32(a,uint32(cm))
gl= *_i32(a,uint32(gk)+16)
gm= *_i32(a,uint32(gl)+4)
j=gm+20
goto g
b4:cl= *_i32(a,uint32(d))
gj=int32(*_u8(a,uint32(cl)+16))
cm=cl+8
cn=gj
goto b5
as:gr= *(*int32)(unsafe.Add(a,_consts[2]))
if gr!=0{c=e
goto b
}
cp=int32(*_u8(a,uint32(l3)+8))
if cp==10{goto cm
}
cr=l3
cs=cp
cn:switch cs&255-2{case 0:goto co
case 1:goto cp
case 2:goto cq
case 3:goto cr
case 4:goto cs
case 5:goto ct
case 6:goto cu
case 7:goto cv
case 8,9,13,15:goto cw
case 10:goto cx
case 11:goto cy
case 12:goto cz
case 14:goto cA
case 16:goto cB
case 17:goto cC
default:ct=8793884
}
cD:k=ct
h: *_i32(a,uint32(b)+64)=k
Fn13878(m,8752148,b- -64)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
c=e
goto b
cB:ct=8787396
goto cD
cp:k=8879606
goto h
co:k=8905609
goto h
cw:base.Wasm_trap_unreachable()
for{}
cC:k=8524527
goto h
cA:k=9023364
goto h
cz:k=9017202
goto h
ct:k=8423666
goto h
cy:k=8952703
goto h
cx:k=8952984
goto h
cv:k=8987399
goto h
cs:k=8850815
goto h
cr:k=8524692
goto h
cq:k=8482294
goto h
cu:gt= *_i32(a,uint32(cr))
gu= *_i32(a,uint32(gt)+16)
gv= *_i32(a,uint32(gu)+4)
k=gv+20
goto h
cm:cq= *_i32(a,uint32(l3))
gs=int32(*_u8(a,uint32(cq)+16))
cr=cq+8
cs=gs
goto cn
A:cw=I+32
goto at
au:V=aT
W=as
cE:cy=4
gG= *_i32(a,uint32(W+cy))
aU= *_i32(a,uint32(W))
cz=8
cA= *_i32(a,uint32(W+cz))
*_i32(a,uint32(V+cz))=cA
*_i32(a,uint32(V+cy))=gG
*_i32(a,uint32(V))=aU
if cA&65280!=0{goto cF
}
cG:cB=12
gI= *_i32(a,uint32(W+cB))
*_i32(a,uint32(V+cB))=gI
cC=16
cD=W+cC
if cD!=cx{V=V+cC
W=cD
goto cE
}
goto t
cF:gH= *_i32(a,uint32(aU))
*_i32(a,uint32(aU))=gH+1
goto cG
av:at=aT
cF=cE
au=as
cH:i2= *_i64(a,uint32(au)+8)
*_i64(a,uint32(at)+8)=i2
i3= *_i64(a,uint32(au))
*_i64(a,uint32(at))=i3
cG=16
cH=at+cG
cI=au+cG
cJ=cF-1
if cJ!=0{at=cH
cF=cJ
au=cI
goto cH
}
cK=cH
cL=cI
goto aw
ak:gY= *(*int32)(unsafe.Add(a,_consts[2]))
if gY!=0{c=e
goto b
}
cV=int32(*_u8(a,uint32(d)+8))
if cV==10{goto cI
}
cX=d
cY=cV
cJ:switch cY&255-2{case 0:goto cK
case 1:goto cL
case 2:goto cM
case 3:goto cN
case 4:goto cO
case 5:goto cP
case 6:goto cQ
case 7:goto cR
case 8,9,13,15:goto cS
case 10:goto cT
case 11:goto cU
case 12:goto cV
case 14:goto cW
case 16:goto cX
case 17:goto cY
default:cZ=8793884
}
cZ:l=cZ
i: *_i32(a,uint32(b)+112)=l
Fn13878(m,8752148,b+112)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
c=e
goto b
cX:cZ=8787396
goto cZ
cL:l=8879606
goto i
cK:l=8905609
goto i
cS:base.Wasm_trap_unreachable()
for{}
cY:l=8524527
goto i
cW:l=9023364
goto i
cV:l=9017202
goto i
cP:l=8423666
goto i
cU:l=8952703
goto i
cT:l=8952984
goto i
cR:l=8987399
goto i
cO:l=8850815
goto i
cN:l=8524692
goto i
cM:l=8482294
goto i
cQ:g0= *_i32(a,uint32(cX))
g1= *_i32(a,uint32(g0)+16)
g2= *_i32(a,uint32(g1)+4)
l=g2+20
goto i
cI:cW= *_i32(a,uint32(d))
gZ=int32(*_u8(a,uint32(cW)+16))
cX=cW+8
cY=gZ
goto cJ
al:g6= *(*int32)(unsafe.Add(a,_consts[2]))
if g6!=0{c=e
goto b
}
c0=int32(*_u8(a,uint32(l3)+8))
if c0==10{goto c0
}
c2=l3
c3=c0
c1:switch c3&255-2{case 0:goto c2
case 1:goto c3
case 2:goto c4
case 3:goto c5
case 4:goto c6
case 5:goto c7
case 6:goto c8
case 7:goto c9
case 8,9,13,15:goto da
case 10:goto db
case 11:goto dc
case 12:goto dd
case 14:goto de
case 16:goto df
case 17:goto dg
default:c4=8793884
}
dh:n=c4
j: *_i32(a,uint32(b)+96)=n
Fn13878(m,8752148,b+96)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
c=e
goto b
df:c4=8787396
goto dh
c3:n=8879606
goto j
c2:n=8905609
goto j
da:base.Wasm_trap_unreachable()
for{}
dg:n=8524527
goto j
de:n=9023364
goto j
dd:n=9017202
goto j
c7:n=8423666
goto j
dc:n=8952703
goto j
db:n=8952984
goto j
c9:n=8987399
goto j
c6:n=8850815
goto j
c5:n=8524692
goto j
c4:n=8482294
goto j
c8:g8= *_i32(a,uint32(c2))
g9= *_i32(a,uint32(g8)+16)
ha= *_i32(a,uint32(g9)+4)
n=ha+20
goto j
c0:c1= *_i32(a,uint32(l3))
g7=int32(*_u8(a,uint32(c1)+16))
c2=c1+8
c3=g7
goto c1
z:c7=J+32
goto am
an:Y=aW
Z=aw
di:c9=4
hl= *_i32(a,uint32(Z+c9))
aX= *_i32(a,uint32(Z))
da=8
db= *_i32(a,uint32(Z+da))
*_i32(a,uint32(Y+da))=db
*_i32(a,uint32(Y+c9))=hl
*_i32(a,uint32(Y))=aX
if db&65280!=0{goto dj
}
dk:dc=12
hn= *_i32(a,uint32(Z+dc))
*_i32(a,uint32(Y+dc))=hn
dd=16
de=Z+dd
if de!=c8{Y=Y+dd
Z=de
goto di
}
goto s
dj:hm= *_i32(a,uint32(aX))
*_i32(a,uint32(aX))=hm+1
goto dk
ao:ax=aW
dg=df
ay=aw
dl:jc= *_i64(a,uint32(ay)+8)
*_i64(a,uint32(ax)+8)=jc
jd= *_i64(a,uint32(ay))
*_i64(a,uint32(ax))=jd
dh=16
di=ax+dh
dj=ay+dh
dk=dg-1
if dk!=0{ax=di
dg=dk
ay=dj
goto dl
}
dl=di
dm=dj
goto ap
ad:ht= *(*int32)(unsafe.Add(a,_consts[2]))
if ht!=0{c=e
goto b
}
dw=int32(*_u8(a,uint32(d)+8))
if dw==10{goto dm
}
dy=d
dz=dw
dn:switch dz&255-2{case 0:goto do
case 1:goto dp
case 2:goto dq
case 3:goto dr
case 4:goto ds
case 5:goto dt
case 6:goto du
case 7:goto dv
case 8,9,13,15:goto dw
case 10:goto dx
case 11:goto dy
case 12:goto dz
case 14:goto dA
case 16:goto dB
case 17:goto dC
default:dA=8793884
}
dD:o=dA
k: *_i32(a,uint32(b)+144)=o
Fn13878(m,8752148,b+144)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
c=e
goto b
dB:dA=8787396
goto dD
dp:o=8879606
goto k
do:o=8905609
goto k
dw:base.Wasm_trap_unreachable()
for{}
dC:o=8524527
goto k
dA:o=9023364
goto k
dz:o=9017202
goto k
dt:o=8423666
goto k
dy:o=8952703
goto k
dx:o=8952984
goto k
dv:o=8987399
goto k
ds:o=8850815
goto k
dr:o=8524692
goto k
dq:o=8482294
goto k
du:hv= *_i32(a,uint32(dy))
hw= *_i32(a,uint32(hv)+16)
hx= *_i32(a,uint32(hw)+4)
o=hx+20
goto k
dm:dx= *_i32(a,uint32(d))
hu=int32(*_u8(a,uint32(dx)+16))
dy=dx+8
dz=hu
goto dn
ae:hB= *(*int32)(unsafe.Add(a,_consts[2]))
if hB!=0{c=e
goto b
}
dB=int32(*_u8(a,uint32(l3)+8))
if dB==10{goto dE
}
dD=l3
dE=dB
dF:switch dE&255-2{case 0:goto dG
case 1:goto dH
case 2:goto dI
case 3:goto dJ
case 4:goto dK
case 5:goto dL
case 6:goto dM
case 7:goto dN
case 8,9,13,15:goto dO
case 10:goto dP
case 11:goto dQ
case 12:goto dR
case 14:goto dS
case 16:goto dT
case 17:goto dU
default:dF=8793884
}
dV:p=dF
l: *_i32(a,uint32(b)+128)=p
Fn13878(m,8752148,b+128)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
c=e
goto b
dT:dF=8787396
goto dV
dH:p=8879606
goto l
dG:p=8905609
goto l
dO:base.Wasm_trap_unreachable()
for{}
dU:p=8524527
goto l
dS:p=9023364
goto l
dR:p=9017202
goto l
dL:p=8423666
goto l
dQ:p=8952703
goto l
dP:p=8952984
goto l
dN:p=8987399
goto l
dK:p=8850815
goto l
dJ:p=8524692
goto l
dI:p=8482294
goto l
dM:hD= *_i32(a,uint32(dD))
hE= *_i32(a,uint32(hD)+16)
hF= *_i32(a,uint32(hE)+4)
p=hF+20
goto l
dE:dC= *_i32(a,uint32(l3))
hC=int32(*_u8(a,uint32(dC)+16))
dD=dC+8
dE=hC
goto dF
y:dI=K+32
goto af
ag:ab=aZ
ac=aA
dW:dK=4
hQ= *_i32(a,uint32(ac+dK))
a0= *_i32(a,uint32(ac))
dL=8
dM= *_i32(a,uint32(ac+dL))
*_i32(a,uint32(ab+dL))=dM
*_i32(a,uint32(ab+dK))=hQ
*_i32(a,uint32(ab))=a0
if dM&65280!=0{goto dX
}
dY:dN=12
hS= *_i32(a,uint32(ac+dN))
*_i32(a,uint32(ab+dN))=hS
dO=16
dP=ac+dO
if dP!=dJ{ab=ab+dO
ac=dP
goto dW
}
goto r
dX:hR= *_i32(a,uint32(a0))
*_i32(a,uint32(a0))=hR+1
goto dY
ah:aB=aZ
dR=dQ
aC=aA
dZ:jm= *_i64(a,uint32(aC)+8)
*_i64(a,uint32(aB)+8)=jm
jn= *_i64(a,uint32(aC))
*_i64(a,uint32(aB))=jn
dS=16
dT=aB+dS
dU=aC+dS
dV=dR-1
if dV!=0{aB=dT
dR=dV
aC=dU
goto dZ
}
dW=dT
dX=dU
goto ai
W:hY= *(*int32)(unsafe.Add(a,_consts[2]))
if hY!=0{c=e
goto b
}
d7=int32(*_u8(a,uint32(d)+8))
if d7==10{goto d0
}
d9=d
ea=d7
d1:switch ea&255-2{case 0:goto d2
case 1:goto d3
case 2:goto d4
case 3:goto d5
case 4:goto d6
case 5:goto d7
case 6:goto d8
case 7:goto d9
case 8,9,13,15:goto ea
case 10:goto eb
case 11:goto ec
case 12:goto ed
case 14:goto ee
case 16:goto ef
case 17:goto eg
default:eb=8793884
}
eh:q=eb
m: *_i32(a,uint32(b)+176)=q
Fn13878(m,8752148,b+176)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
c=e
goto b
ef:eb=8787396
goto eh
d3:q=8879606
goto m
d2:q=8905609
goto m
ea:base.Wasm_trap_unreachable()
for{}
eg:q=8524527
goto m
ee:q=9023364
goto m
ed:q=9017202
goto m
d7:q=8423666
goto m
ec:q=8952703
goto m
eb:q=8952984
goto m
d9:q=8987399
goto m
d6:q=8850815
goto m
d5:q=8524692
goto m
d4:q=8482294
goto m
d8:h0= *_i32(a,uint32(d9))
h1= *_i32(a,uint32(h0)+16)
h2= *_i32(a,uint32(h1)+4)
q=h2+20
goto m
d0:d8= *_i32(a,uint32(d))
hZ=int32(*_u8(a,uint32(d8)+16))
d9=d8+8
ea=hZ
goto d1
X:h6= *(*int32)(unsafe.Add(a,_consts[2]))
if h6!=0{c=e
goto b
}
ec=int32(*_u8(a,uint32(l3)+8))
if ec==10{goto ei
}
ee=l3
ef=ec
ej:switch ef&255-2{case 0:goto ek
case 1:goto el
case 2:goto em
case 3:goto en
case 4:goto eo
case 5:goto ep
case 6:goto eq
case 7:goto er
case 8,9,13,15:goto es
case 10:goto et
case 11:goto eu
case 12:goto ev
case 14:goto ew
case 16:goto ex
case 17:goto ey
default:eg=8793884
}
ez:r=eg
n: *_i32(a,uint32(b)+160)=r
Fn13878(m,8752148,b+160)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
c=e
goto b
ex:eg=8787396
goto ez
el:r=8879606
goto n
ek:r=8905609
goto n
es:base.Wasm_trap_unreachable()
for{}
ey:r=8524527
goto n
ew:r=9023364
goto n
ev:r=9017202
goto n
ep:r=8423666
goto n
eu:r=8952703
goto n
et:r=8952984
goto n
er:r=8987399
goto n
eo:r=8850815
goto n
en:r=8524692
goto n
em:r=8482294
goto n
eq:h8= *_i32(a,uint32(ee))
h9= *_i32(a,uint32(h8)+16)
ia= *_i32(a,uint32(h9)+4)
r=ia+20
goto n
ei:ed= *_i32(a,uint32(l3))
h7=int32(*_u8(a,uint32(ed)+16))
ee=ed+8
ef=h7
goto ej
x:ej=L+32
goto Y
Z:ae=a2
af=aE
eA:el=4
im= *_i32(a,uint32(af+el))
a3= *_i32(a,uint32(af))
em=8
en= *_i32(a,uint32(af+em))
*_i32(a,uint32(ae+em))=en
*_i32(a,uint32(ae+el))=im
*_i32(a,uint32(ae))=a3
if en&65280!=0{goto eB
}
eC:eo=12
io= *_i32(a,uint32(af+eo))
*_i32(a,uint32(ae+eo))=io
ep=16
eq=af+ep
if eq!=ek{ae=ae+ep
af=eq
goto eA
}
goto q
eB:in= *_i32(a,uint32(a3))
*_i32(a,uint32(a3))=in+1
goto eC
aa:aF=a2
es=er
aG=aE
eD:jw= *_i64(a,uint32(aG)+8)
*_i64(a,uint32(aF)+8)=jw
jx= *_i64(a,uint32(aG))
*_i64(a,uint32(aF))=jx
et=16
eu=aF+et
ev=aG+et
ew=es-1
if ew!=0{aF=eu
es=ew
aG=ev
goto eD
}
ex=eu
ey=ev
goto ab
w:eJ=N+32
goto R
S:ah=a5
ai=aI
eE:eL=4
iA= *_i32(a,uint32(ai+eL))
a6= *_i32(a,uint32(ai))
eM=8
eN= *_i32(a,uint32(ai+eM))
*_i32(a,uint32(ah+eM))=eN
*_i32(a,uint32(ah+eL))=iA
*_i32(a,uint32(ah))=a6
if eN&65280!=0{goto eF
}
eG:eO=12
iC= *_i32(a,uint32(ai+eO))
*_i32(a,uint32(ah+eO))=iC
eP=16
eQ=ai+eP
if eQ!=eK{ah=ah+eP
ai=eQ
goto eE
}
goto p
eF:iB= *_i32(a,uint32(a6))
*_i32(a,uint32(a6))=iB+1
goto eG
T:aJ=a5
eS=eR
aK=aI
eH:jG= *_i64(a,uint32(aK)+8)
*_i64(a,uint32(aJ)+8)=jG
jH= *_i64(a,uint32(aK))
*_i64(a,uint32(aJ))=jH
eT=16
eU=aJ+eT
eV=aK+eT
eW=eS-1
if eW!=0{aJ=eU
eS=eW
aK=eV
goto eH
}
eX=eU
eY=eV
goto U
}
func Fn3502(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,aD,b,aE,y,Y,aF,L,aG,aH,Z,aa,aI,s,N,aJ int32
var ab,aK,aL,O,aM,ac,aN,aO,ad,o,ae,aP,aQ,aR,af,ag int32
var aS,aT,z,aU,t,aV,aW,aX,p,aY,ah,A,aZ,n,a0,a1 int32
var a2,a3,a4,a5,a6,j,ai,a7,i,u,a8,B,C,D,E,e int32
var f,a9,aj,ak,ba,al,P,bb,k,bc,bd,be,bf,bg,bh,bi int32
var bj,bk,q,bl,am,bm,an,bn,ao,ap,Q,v,w,bo,F,G int32
var H,I,g,h,bp,aq,ar,bq,as,R,br,l,bs,bt,bu,bv int32
var bw,bx,by,bz,bA,r,bB,at,bC,au,bD,av,aw,S,x,c int32
var ax,J,ay,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,az int32
var T,bQ,bR,aA,bS,K,bT,aB,aC,U,V,W,X,bU int32
var bV,bW,bX,bY,bZ,b0,b1,b2 int64
d=0
aD=m.G0
b=aD-48
m.G0=b
*_i64(a,uint32(b)+16)=48
*_i64(a,uint32(b)+8)=1
Fn3096(m,d)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
y= *_i32(a,uint32(l0)+28)
if uint32(y-5)<=4294967291{goto t
}
L=l0+48
aG=int32(*_u8(a,uint32(l0)+56))
if aG==6{goto u
}
Z=1
aa=Fn11520(m,L,Z)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aa!=0{s=aa
goto j
}
U=9
V=L
W=Z
X=4
k:Fn11503(m,U,W,0,X,V)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
b:m.G0=b+48
return
a:return
t:Y=1
Fn11502(m,Y,4)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
U=Y
V=d
W=d
X=0
goto k
j:if y==1{o=d
goto l
}
N=l0- -64
aJ=int32(*_u8(a,uint32(l0)+72))
if aJ==4{goto v
}
ab=2
aK=Fn11526(m,N,b+16,ab)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{aB=N
aC=ab
goto m
}
w:if uint32(y)<3{o=d
goto l
}
O=l0+80
aM=int32(*_u8(a,uint32(l0)+88))
if aM==4{goto x
}
ac=3
aN=Fn11526(m,O,b+8,ac)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{aB=O
aC=ac
goto m
}
y:if y==4{goto z
}
ad=0
A:o=ad
l:ae= *_i32(a,uint32(s)+16)
if ae==0{goto B
}
if 2147483647<=uint32(ae){goto C
}
bX= *_i64(a,uint32(b)+8)
if bX!=1{goto D
}
af=0
if o==af{p=af
goto n
}
ag=Fn13254(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=int32(*_u8(a,uint32(o)+8))
if aT!=10{goto E
}
z= *_i32(a,uint32(o))
aU= *_i32(a,uint32(z)+24)
if aU!=0{goto F
}
t=z+8
G:Fn13804(m,t)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(t)+8)=775
*_i32(a,uint32(t))=ag
p=t
n:aY= *_i32(a,uint32(b)+16)
ah=0
*_i32(a,uint32(b)+44)=ah
bY= *(*int64)(unsafe.Add(a,_consts[7]))
*_i64(a,uint32(b)+32)=bY
bZ= *(*int64)(unsafe.Add(a,_consts[8]))
*_i64(a,uint32(b)+24)=bZ
A=b+44
aZ= *_i32(a,uint32(A))
if aZ<=ah{goto H
}
I:j=0
o:ai= *_i32(a,uint32(b)+44)
*(*int32)(unsafe.Add(a,_consts[9]))=ai
if 0<ai{goto J
}
i=s+20
if l2==0{goto K
}
w=Fn11453(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(w)+16)=1008
*_i64(a,uint32(w))=94489280513
*_i64(a,uint32(w)+8)=0
F= *_i32(a,uint32(s)+16)
G=w+20
H=b+24
I=m.G0
g=I+ -64
m.G0=g
h=b+44
bp= *_i32(a,uint32(h))
if 0<bp{x=d
goto c
}
if H!=0{goto L
}
M: *_i32(a,uint32(h))=1
x=d
c:m.G0=g- -64
c=w
ax=1008
J=x
N:if J<ax{goto O
}
P:Fn32794(m,j)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn11415(m,c)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
u:aH= *_i32(a,uint32(L))
s=aH
goto j
m:U=9
V=aB
W=aC
X=0
goto k
v:bV= *_i64(a,uint32(N))
*_i64(a,uint32(b)+16)=bV
goto w
x:bW= *_i64(a,uint32(O))
*_i64(a,uint32(b)+8)=bW
goto y
z:ad=l0+96
goto A
B:Fn11516(m,1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
C: *_i32(a,uint32(b))=2147483647
Fn11511(m,1,8583433,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
D:Fn11511(m,3,9381260,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
F:aW=Fn11622(m,z,ag)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW== -1{goto b
}
p=z+8
goto n
E:t=o
goto G
H:n=Fn34278(m,12)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if n==0{goto Q
}
*_i32(a,uint32(n))=26275472
a1=Fn34336(m,9381254,0,A)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(n)+8)=aY
*_i32(a,uint32(n)+4)=a1
a3= *_i32(a,uint32(A))
if a3<=0{j=n
goto o
}
a4= *_i32(a,uint32(n))
a5= *_i32(a,uint32(a4)+4)
m.T0[a5].(func(*base.Module,int32))(m,n)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto I
Q: *_i32(a,uint32(A))=7
j=0
goto o
J:Fn3097(m,0,8991537)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
K:u=Fn11450(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(u)+16)=255
*_i64(a,uint32(u))=94489280513
*_i64(a,uint32(u)+8)=0
B= *_i32(a,uint32(s)+16)
C=u+20
D=b+24
E=m.G0
e=E+ -64
m.G0=e
f=b+44
a9= *_i32(a,uint32(f))
if 0<a9{v=d
goto d
}
if D!=0{goto R
}
S: *_i32(a,uint32(f))=1
v=d
d:m.G0=e- -64
c=u
ax=255
J=v
goto N
T:if i==0{goto U
}
if B< -1{goto g
}
V:if C==0{goto g
}
if i==0{goto p
}
if i!=C{goto p
}
g: *_i32(a,uint32(f))=1
v=d
goto d
R:aj=int32(*_i16(a,uint32(D)))
if 15<aj{goto T
}
goto S
p:ak=aj-2
if ak!=0{goto W
}
X:if B<0{goto Y
}
al=B
Z:P=0
bb= *_i32(a,uint32(f))
if P<bb{v=P
goto d
}
k=E+ -48
*_i64(a,uint32(k)+12)=0
*_i32(a,uint32(k)+4)=C
bc=0
*_u8(a,uint32(k)+20)=uint8(bc)
*_i32(a,uint32(k))=25895356
*_i32(a,uint32(k)+8)=255
*_i32(a,uint32(e)+44)=al
*_i32(a,uint32(e)+40)=i
bd=0
*_u16(a,uint32(e)+56)=uint16(bd)
*_i64(a,uint32(e)+48)=0
be=1
*_u8(a,uint32(e)+58)=uint8(be)
bf= *_i32(a,uint32(j))
bg= *_i32(a,uint32(bf)+36)
b0= *_i64(a,uint32(e)+40)
*_i64(a,uint32(e)+8)=b0
m.T0[bg].(func(*base.Module,int32,int32,int32,int32,int32))(m,j,E+-56,k,E+-16,f)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi=int32(*_u8(a,uint32(e)+56))
*_u8(a,uint32(D)+2)=uint8(bi)
bj= *_i32(a,uint32(e)+48)
*_i32(a,uint32(D)+4)=bj
bk= *_i32(a,uint32(f))
if 0<bk{Q=P
goto q
}
q= *_i32(a,uint32(k)+16)
bl=int32(*_u8(a,uint32(k)+20))
if bl!=0{goto aa
}
am=255
if f==0{goto e
}
if q<0{goto e
}
bm= *_i32(a,uint32(f))
if 0<bm{goto e
}
if q<am{goto ab
}
if am==q{goto ac
}
ao=15
ad:ap=ao
ae: *_i32(a,uint32(f))=ap
e:Q=q
q:v=Q
goto d
U:if B==0{goto V
}
goto g
W:base.MemoryFill(m,b+26,int32(0),ak)
goto X
Y:ba=Fn37997(m,i)
a=m.M
al=ba
goto Z
aa: *_i32(a,uint32(f))=15
Q=q
goto q
ab:an=0
*_u8(a,uint32(C+q))=uint8(an)
bn= *_i32(a,uint32(f))
if bn== -124{ap=an
goto ae
}
goto e
ac:ao= -124
goto ad
af:if i==0{goto ag
}
if F< -1{goto h
}
ah:if G==0{goto h
}
if i==0{goto r
}
if i!=G{goto r
}
h: *_i32(a,uint32(h))=1
x=d
goto c
L:aq=int32(*_i16(a,uint32(H)))
if 15<aq{goto af
}
goto M
r:ar=aq-2
if ar!=0{goto ai
}
aj:if F<0{goto ak
}
as=F
al:R=0
br= *_i32(a,uint32(h))
if R<br{x=R
goto c
}
l=I+ -48
*_i64(a,uint32(l)+12)=0
*_i32(a,uint32(l)+4)=G
bs=0
*_u8(a,uint32(l)+20)=uint8(bs)
*_i32(a,uint32(l))=25895356
*_i32(a,uint32(l)+8)=1008
*_i32(a,uint32(g)+44)=as
*_i32(a,uint32(g)+40)=i
bt=0
*_u16(a,uint32(g)+56)=uint16(bt)
*_i64(a,uint32(g)+48)=0
bu=1
*_u8(a,uint32(g)+58)=uint8(bu)
bv= *_i32(a,uint32(j))
bw= *_i32(a,uint32(bv)+40)
b1= *_i64(a,uint32(g)+40)
*_i64(a,uint32(g)+8)=b1
m.T0[bw].(func(*base.Module,int32,int32,int32,int32,int32))(m,j,I+-56,l,I+-16,h)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by=int32(*_u8(a,uint32(g)+56))
*_u8(a,uint32(H)+2)=uint8(by)
bz= *_i32(a,uint32(g)+48)
*_i32(a,uint32(H)+4)=bz
bA= *_i32(a,uint32(h))
if 0<bA{S=R
goto s
}
r= *_i32(a,uint32(l)+16)
bB=int32(*_u8(a,uint32(l)+20))
if bB!=0{goto am
}
at=1008
if h==0{goto f
}
if r<0{goto f
}
bC= *_i32(a,uint32(h))
if 0<bC{goto f
}
if r<at{goto an
}
if at==r{goto ao
}
av=15
ap:aw=av
aq: *_i32(a,uint32(h))=aw
f:S=r
s:x=S
goto c
ag:if F==0{goto ah
}
goto h
ai:base.MemoryFill(m,b+26,int32(0),ar)
goto aj
ak:bq=Fn37997(m,i)
a=m.M
as=bq
goto al
am: *_i32(a,uint32(h))=15
S=r
goto s
an:au=0
*_u8(a,uint32(G+r))=uint8(au)
bD= *_i32(a,uint32(h))
if bD== -124{aw=au
goto aq
}
goto f
ao:av= -124
goto ap
ar:bH=0
*_u8(a,uint32(c+J+20))=uint8(bH)
*_i32(a,uint32(c)+16)=J
if p!=0{goto as
}
at:bO= *_i32(a,uint32(b)+28)
if bO==0{goto au
}
T=2
bQ=int32(*_u8(a,uint32(c)+4))
if bQ&64!=0{K=T
goto i
}
bR= *_i32(a,uint32(c))
aA=bR-1
*_i32(a,uint32(c))=aA
if aA!=0{K=T
goto i
}
Fn11415(m,c)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
K=T
i: *_i32(a,uint32(l1)+8)=K
Fn32794(m,j)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto b
O:ay= *_i32(a,uint32(b)+44)
*(*int32)(unsafe.Add(a,_consts[9]))=ay
if ay<=0{goto ar
}
Fn3097(m,0,8937108)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto P
as:bI=int32(*_u8(a,uint32(c)+4))
if bI&64==0{goto av
}
aw:Fn11554(m,p,8496566,6,c)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL=int32(*_u8(a,uint32(b)+26))
Fn11552(m,p,8485707,23,base.B2i32(bL!=0))
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
b2=int64(*_u32(a,uint32(b)+28))
Fn11550(m,p,8551057,6,b2)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto at
av:bJ= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bJ+1
goto aw
au: *_i32(a,uint32(l1))=c
bP=int32(*_u8(a,uint32(c)+4))
if bP&64!=0{goto ax
}
az=262
ay:K=az
goto i
ax:az=6
goto ay
}
func Fn3512(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,a1,c,a2,ai,aj,a3,I,a4,ak,al,a5,am,a6,u,an int32
var a7,ao,J,K,ap,aq,ar,a8,as,L,a9,at,ba,au,k,bb int32
var bc,bd,n,be,v,N,O,av,P,o,p,Q,bf,bg,aw,ax int32
var ay,w,x,bh,bi,bj,az,bk,q,R,S,aA,T,r,s,U int32
var bl,bm,aB,aC,aD,y,z,bn,bo,bp,aE,aF,bq,aG,br,bs int32
var bt,g,bu,bv,bw,bx,h,d,aH,e,by,bz,bA,bB,bC,A int32
var bD,b,f,bE,aI,bF,bG,V,bH,bI,bJ,bK,B,W,aJ,X int32
var aK,aL,aM,bL,bM,t,bN,bO,bP,Y,Z,bQ,bR,bS,aa,bT int32
var bU,bV,bW,aN,bX,aO,aP,bY,bZ,C,b0,b1,b2,D,aQ,E int32
var b3,b4,b5,ab,b6,b7,b8,b9,F,aR,ac,aS,aT,aU,ca,cb int32
var G,cc,cd,ce,aV,aW,l,cf,cg,ch,ci,cj,ck,cl,cm,cn int32
var j,aX,co,aY,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA int32
var cB,cC,cD,aZ,cE,H,cF,cG,a0,ad,ae,af,ag,cH int32
var ah,cI,cJ,cK int64
_,_=cq,cx
i=0
a1=m.G0
c=a1-32
m.G0=c
*_i32(a,uint32(c)+28)=i
*_i32(a,uint32(c)+24)=i
Fn3096(m,i)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
ai= *_i32(a,uint32(l1)+28)
if uint32(ai-3)<=4294967293{goto A
}
I=l1+48
a4=int32(*_u8(a,uint32(l1)+56))
if a4!=6{goto B
}
am= *_i32(a,uint32(I))
if am!=0{u=am
goto l
}
a6= *_i32(a,16)
ao=0
J=a6
C:if ai==1{k=i
goto e
}
K=l1- -64
ap=int32(*_u8(a,uint32(l1)+72))
if ap!=6{goto D
}
as= *_i32(a,uint32(K))
if as==0{k=i
goto e
}
L=as
E:a9= *_i32(a,uint32(L)+16)
at=L+20
ba=Fn37997(m,at)
a=m.M
if a9==ba{k=at
goto e
}
au=2
F:ad=9
ae=K
af=17
ag=au
m:Fn11503(m,ad,ag,0,af,ae)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
f:m.G0=c+32
return
a:return
A:aj=1
Fn11502(m,aj,2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
ad=aj
ae=i
af=i
ag=i
goto m
n:ad=9
ae=I
af=16
ag=a0
goto m
l:an= *_i32(a,uint32(u)+16)
a7=Fn37997(m,u+20)
a=m.M
if an==a7{ao=u
J=an
goto C
}
a0=1
goto n
B:ak=1
al=Fn11520(m,I,ak)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if al!=0{u=al
goto l
}
a0=ak
goto n
e:if 158<=uint32(J){goto G
}
if J!=0{goto H
}
bc=Fn3107(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
n=bc
I:be=Fn37990(m,l0,8939413)
a=m.M
if be==0{goto b
}
v=0
N=8767749
J:O=0
av=int32(*_u8(a,uint32(n)))
if av==O{w=N
x=O
goto g
}
P=n+1
o=N
p=av
K:Q=int32(*_u8(a,uint32(o)))
if Q==0{goto L
}
if p==Q{goto o
}
bf=Fn37838(m,p)
a=m.M
bg=Fn37838(m,Q)
a=m.M
if bf==bg{goto o
}
w=o
x=p
g:bh=Fn37838(m,x)
a=m.M
bi=int32(*_u8(a,uint32(w)))
bj=Fn37838(m,bi)
a=m.M
if bh-bj!=0{goto M
}
if v&131072!=0{goto b
}
bk=Fn37990(m,l0,8963489)
a=m.M
if bk==0{goto N
}
*_i32(a,uint32(l2)+8)=2
goto f
D:if ap==1{k=i
goto e
}
aq=2
ar=Fn11520(m,K,aq)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if ar!=0{L=ar
goto E
}
au=aq
goto F
G:Fn3101(m,1,8842281)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(l2)+8)=2
goto f
H:n=ao+20
goto I
p:if k==0{goto O
}
h=k
P:d=512
aH=0
Q:e=Fn11463(m,aH,d<<1)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz=Fn37990(m,l0,8963489)
a=m.M
if bz==0{goto R
}
bC=Fn37990(m,l0,8475327)
a=m.M
if bC==0{goto S
}
cf=Fn37990(m,l0,8745670)
a=m.M
if cf==0{goto T
}
ci=Fn37990(m,l0,8495110)
a=m.M
if ci==0{goto U
}
cl=Fn37990(m,l0,8939413)
a=m.M
if cl!=0{j=d
goto d
}
cm=Fn34364(m,g,h,e,d,c+28)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
j=cm
d:aX= *_i32(a,uint32(c)+28)
if 0<aX{goto V
}
W:if d<j{d=j
aH=e
goto Q
}
if k==0{goto X
}
Y:aY=Fn3090(m,e,j,c+28)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if aY!=0{goto Z
}
*_i32(a,uint32(c))=l0
cq=Fn13850(m,c+24,0,9370494,c)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs= *_i32(a,uint32(c)+28)
ct= *_i32(a,uint32(c)+24)
Fn3101(m,cs,ct)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *_i32(a,uint32(c)+24)
Fn11415(m,cv)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
H=2
h: *_i32(a,uint32(l2)+8)=H
if g!=0{goto aa
}
q:if e==0{goto f
}
Fn11415(m,e)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto f
b:bs=Fn11471(m,n)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
g=bs
goto p
ab:w=ax
x=O
goto g
L:w=o
x=p
goto g
o:aw=1
ax=o+aw
ay=int32(*_u8(a,uint32(P)))
if ay!=0{P=P+aw
o=ax
p=ay
goto K
}
goto ab
M:az= *_i32(a,uint32(v)+uint32(_consts[10]))
if az!=0{v=v+4
N=az
goto J
}
goto b
ac:if q&131072!=0{goto b
}
if int64(1)<<(uint(ah)%64)&1196268651021410==0{goto ad
}
aF=21354432
ae:bq= *_i32(a,uint32(aF+q))
aG=Fn11471(m,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if aG!=0{g=aG
goto p
}
goto b
N:q=0
R=8767749
ah=0
af:S=0
aA=int32(*_u8(a,uint32(n)))
if aA==S{y=R
z=S
goto i
}
T=n+1
r=R
s=aA
ag:U=int32(*_u8(a,uint32(r)))
if U==0{goto ah
}
if s==U{goto r
}
bl=Fn37838(m,s)
a=m.M
bm=Fn37838(m,U)
a=m.M
if bl==bm{goto r
}
y=r
z=s
i:bn=Fn37838(m,z)
a=m.M
bo=int32(*_u8(a,uint32(y)))
bp=Fn37838(m,bo)
a=m.M
if bn-bp==0{goto ac
}
aE= *_i32(a,uint32(q)+uint32(_consts[10]))
if aE!=0{q=q+4
R=aE
ah=ah+1
goto af
}
goto b
ai:y=aC
z=S
goto i
ah:y=r
z=s
goto i
r:aB=1
aC=r+aB
aD=int32(*_u8(a,uint32(T)))
if aD!=0{T=T+aB
r=aC
s=aD
goto ag
}
goto ai
ad:aF=21354640
goto ae
O:bu=Fn3107(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=Fn11471(m,bu)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
h=bw
goto P
Z: *_i32(a,uint32(l2))=aY
H=262
goto h
aj: *_i32(a,uint32(c)+16)=l0
cx=Fn13850(m,c+24,0,8618402,c+16)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz= *_i32(a,uint32(c)+28)
cA= *_i32(a,uint32(c)+24)
Fn3101(m,cz,cA)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC= *_i32(a,uint32(c)+24)
Fn11415(m,cC)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
aZ=2
if k!=0{H=aZ
goto h
}
Fn11415(m,h)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
H=aZ
goto h
R:bA=Fn34360(m,g,h,e,d,c+28)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
j=bA
goto d
S:A=0
bD=m.G0
b=bD-96
m.G0=b
f=c+28
bE= *_i32(a,uint32(f))
if A<bE{l=A
goto c
}
aI=0
*_i32(a,uint32(b)+24)=aI
if aI<=d{goto ak
}
al:aV=A
aW=1
am: *_i32(a,uint32(f))=aW
l=aV
c:m.G0=b+96
j=l
goto d
s:if g==0{goto an
}
V=g
ao: *_i32(a,uint32(b)+92)=0
*_i32(a,uint32(b)+28)=V
bH=Fn37997(m,V)
a=m.M
*_i32(a,uint32(b)+32)=bH
cI= *_i64(a,uint32(b)+28)
*_i64(a,uint32(b)+16)=cI
Fn35304(m,b+36,b+16,b+92)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(b)+92)
if 0<bJ{goto ap
}
bK= *_i32(a,uint32(b)+88)
if bK==0{goto aq
}
aM= *_i32(a,uint32(b)+36)
bL=Fn34361(m,8859707,h,25896544,0,aM,aM,e,d,b+24)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
t=bL
t:bN=int32(*_u8(a,uint32(b)+44))
if bN!=0{goto ar
}
as:Y= *_i32(a,uint32(b)+24)
if d!=0{goto u
}
if Y!=15{goto u
}
Z=0
bQ= *_i32(a,uint32(f))
if Z<bQ{D=Z
goto v
}
if g==0{goto at
}
aa=g
au: *_i32(a,uint32(b)+92)=0
*_i32(a,uint32(b)+28)=aa
bT=Fn37997(m,aa)
a=m.M
*_i32(a,uint32(b)+32)=bT
cJ= *_i64(a,uint32(b)+28)
*_i64(a,uint32(b))=cJ
Fn35304(m,b+36,b,b+92)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV= *_i32(a,uint32(b)+92)
if 0<bV{goto av
}
bW= *_i32(a,uint32(b)+88)
if bW==0{goto aw
}
aO=0
aP= *_i32(a,uint32(b)+36)
bY=Fn34361(m,8859707,h,25896564,aO,aP,aP,e,aO,f)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
C=bY
w:b0=int32(*_u8(a,uint32(b)+44))
if b0==0{D=C
goto v
}
b1= *_i32(a,uint32(b)+36)
Fn34280(m,b1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
D=C
v:if t<D{goto ax
}
aQ=t
ay:l=aQ
goto c
ak:if e!=0{goto s
}
if d==0{goto s
}
goto al
an:bF=Fn34392(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
V=bF
goto ao
ap: *_i32(a,uint32(b)+24)=1
t=A
goto t
aq:B=0
W=b+24
if W==B{goto j
}
aJ= *_i32(a,uint32(W))
if 0<aJ{goto j
}
if B<d{goto az
}
if d==B{goto aA
}
aK=15
aB:aL=aK
aC: *_i32(a,uint32(W))=aL
j:t=B
goto t
az:X=0
*_u16(a,uint32(e+X))=uint16(X)
if aJ== -124{aL=X
goto aC
}
goto j
aA:aK= -124
goto aB
ar:bO= *_i32(a,uint32(b)+36)
Fn34280(m,bO)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto as
u:if Y!= -127{aV=t
aW=Y
goto am
}
E=0
b3= *_i32(a,uint32(f))
if E<b3{l=E
goto c
}
if e!=0{goto x
}
if d==0{goto x
}
*_i32(a,uint32(f))=1
l=E
goto c
at:bR=Fn34392(m)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
aa=bR
goto au
av: *_i32(a,uint32(f))=1
C=Z
goto w
aw:aN=0
if f==aN{goto y
}
bX= *_i32(a,uint32(f))
if 0<bX{goto y
}
*_i32(a,uint32(f))= -124
y:C=aN
goto w
ax:aQ=D
goto ay
x:if g==0{goto aD
}
ab=g
aE: *_i32(a,uint32(b)+92)=0
*_i32(a,uint32(b)+28)=ab
b6=Fn37997(m,ab)
a=m.M
*_i32(a,uint32(b)+32)=b6
cK= *_i64(a,uint32(b)+28)
*_i64(a,uint32(b)+8)=cK
Fn35304(m,b+36,b+8,b+92)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *_i32(a,uint32(b)+92)
if 0<b8{goto aF
}
b9= *_i32(a,uint32(b)+88)
if b9==0{goto aG
}
aU= *_i32(a,uint32(b)+36)
ca=Fn34361(m,8859707,h,25896564,0,aU,aU,e,d,f)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
G=ca
z:cc=int32(*_u8(a,uint32(b)+44))
if cc==0{l=G
goto c
}
cd= *_i32(a,uint32(b)+36)
Fn34280(m,cd)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
l=G
goto c
aD:b4=Fn34392(m)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
ab=b4
goto aE
aF: *_i32(a,uint32(f))=1
G=E
goto z
aG:F=0
if f==F{goto k
}
aR= *_i32(a,uint32(f))
if 0<aR{goto k
}
if F<d{goto aH
}
if d==F{goto aI
}
aS=15
aJ:aT=aS
aK: *_i32(a,uint32(f))=aT
k:G=F
goto z
aH:ac=0
*_u16(a,uint32(e+ac))=uint16(ac)
if aR== -124{aT=ac
goto aK
}
goto k
aI:aS= -124
goto aJ
T:cg=Fn34362(m,g,h,e,d,c+28)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
j=cg
goto d
U:cj=Fn34363(m,g,h,e,d,c+28)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
j=cj
goto d
V:if aX!=15{goto aj
}
*_i32(a,uint32(c)+28)=0
goto W
X:Fn11415(m,h)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto Y
aa:Fn11415(m,g)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto q
goto q
}
func Fn4453(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,a5,a6,a7,e,G,af,a8,H,a9,ba,ag,ah,bb,I,J int32
var bc,bd,ai,aj,be,K,ak,L,al,am,an,bf,bg,q,ao,bh int32
var bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx int32
var N,ap,h,i,O,aq,ar,j,P,Q,R,as,at,au,S,T int32
var U,av,aw,ax,ay,by,az,bz,bA,bB,bC,bD,bE,aA,aB,V int32
var W,X,Y,bF,d,y,z,bG,A,Z,bH,aa,n,bI,bJ,bK int32
var aC,v,B,w,aD,aE,aF,b,ab,r,x,aG,s,bL,aH,C int32
var bM,bN,bO,bP,bQ,bR,aI,ac,bS,bT,bU,bV,bW,bX,bY,bZ int32
var aJ,aK,aL,aM,b0,aN,aO,b1,aP,o,f,aQ,D,b2,ad,t int32
var b3,c,aR,u,b4,aS,b5,aT,b6,b7,b8,b9,aU,aV,aW,aX int32
var ca,aY,aZ,cb,a0,p,g,a1,cc,E,F,a2,cd,ce,cf,a3 int32
var cg,ch,ci,k,ae,cj,ck,cl,cm,a4 int32
var cn int64
_,_,_,_=bL,bX,b4,b7
l=0
a5=m.G0
a6=m.G4
if a5-a6<65536{goto Q
}
a7=m.G0
e=a7-848
m.G0=e
G= *_i32(a,uint32(l0)+28)
if uint32(G-4)<=4294967292{goto R
}
H=l0+48
a9=int32(*_u8(a,uint32(l0)+56))
if a9==6{goto S
}
ag=1
ah=Fn11520(m,H,ag)
a=m.M
bb=m.ExcPending
if bb!=0{goto d
}
if ah==0{aA=H
aB=ag
goto B
}
I=ah
T:if G==1{goto U
}
J=l0- -64
bc=int32(*_u8(a,uint32(l0)+72))
if bc==6{goto V
}
ai=2
aj=Fn11520(m,J,ai)
a=m.M
be=m.ExcPending
if be!=0{goto d
}
if aj==0{aA=J
aB=ai
goto B
}
K=aj
W:ak= *_i32(a,uint32(K)+16)
if G!=3{q=l
goto q
}
L=l0+80
al=int32(*_u8(a,uint32(l0)+88))
if al!=6{goto X
}
bg= *_i32(a,uint32(L))
q=bg
q:if ak!=0{goto Y
}
j=l
Z:P=j&int32(uint32(j)>>8)&255
if P!=0{goto aa
}
az=48
if j&az==az{goto ab
}
if j&8192!=0{goto ac
}
if j&4096==0{d=j
y=q
goto l
}
if j&128!=0{goto ad
}
if j&32768==0{d=j
y=q
goto l
}
Fn11511(m,2,8577627,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto d
}
e:m.G0=e+848
return
Q:base.Wasm_trap_unreachable()
for{}
l:z=Fn4414(m,y,3)
a=m.M
bG=m.ExcPending
if bG!=0{goto d
}
if z==0{goto e
}
*_i32(a,uint32(e)+76)=0
*_i32(a,uint32(e)+72)=I+20
A= *_i32(a,uint32(I)+16)
*_i32(a,uint32(e)+68)=A
*_i64(a,uint32(e)+48)=0
cn= *(*int64)(unsafe.Add(a,_consts[11]))
Z=Fn11462(m,A+21)
a=m.M
bH=m.ExcPending
if bH!=0{goto d
}
*_i64(a,uint32(e)+56)=base.I64_rotl(cn,int64(32))
*_i32(a,uint32(e)+64)=Z
aa=Z+20
*_i32(a,uint32(e)+40)=aa
*_i32(a,uint32(e)+44)=aa+A
if A!=0{goto ae
}
k=Z
ae=aa
af: *_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
*_i32(a,uint32(k)+16)=ae-k-20
cj=0
*_u8(a,uint32(ae))=uint8(cj)
if z!=23248256{goto C
}
ck= *_i32(a,uint32(e)+60)
if ck==4{goto C
}
cl= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=cl|512
C: *_i32(a,uint32(l1))=k
cm= *_i32(a,uint32(k)+4)
if cm&64!=0{goto ag
}
a4=262
ah: *_i32(a,uint32(l1)+8)=a4
goto e
r:Fn11503(m,V,X,0,Y,W)
a=m.M
bF=m.ExcPending
if bF!=0{goto d
}
goto e
R:af=1
Fn11502(m,af,3)
a=m.M
a8=m.ExcPending
if a8==0{V=af
W=l
X=l
Y=0
goto r
}
d:return
B:V=9
W=aA
X=aB
Y=4
goto r
S:ba= *_i32(a,uint32(H))
I=ba
goto T
U:d=65552
y=l
goto l
V:bd= *_i32(a,uint32(J))
K=bd
goto W
X:if al==1{q=l
goto q
}
am=3
an=Fn11520(m,L,am)
a=m.M
bf=m.ExcPending
if bf!=0{goto d
}
if an!=0{q=an
goto q
}
V=9
W=L
X=am
Y=5
goto r
ai: *_i32(a,uint32(e)+16)=base.I32_extend8_s(h)
Fn11511(m,2,9575528,e+16)
a=m.M
bE=m.ExcPending
if bE!=0{goto d
}
goto e
Y:ao=K+20
bh=int32(*(*uint8)(unsafe.Add(a,_consts[12])))
bi=int32(*(*uint8)(unsafe.Add(a,_consts[13])))
bj=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
bk=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
bl=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
bm=int32(*(*uint8)(unsafe.Add(a,_consts[17])))
bn=int32(*(*uint8)(unsafe.Add(a,_consts[18])))
bo=int32(*(*uint8)(unsafe.Add(a,_consts[19])))
bp=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
bq=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
br=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
bs=int32(*(*uint8)(unsafe.Add(a,_consts[23])))
bt=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
bu=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
bv=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
bw=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
bx=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
N=ao
ap=l
aj:h=int32(*_u8(a,uint32(N)))
if h==65{O=7
goto D
}
if h!=97{goto ak
}
O=1792
D:aq=O|ap
ar=N+1
if uint32(ar)<uint32(ao+ak){N=ar
ap=aq
goto aj
}
j=aq
goto Z
c:O=int32(1)<<(uint(i)%32)
goto D
al:if h==bi{i=1
goto c
}
if h==bj{i=2
goto c
}
if h==bk{i=3
goto c
}
if h==bl{i=4
goto c
}
if h==bm{i=5
goto c
}
if h==bn{i=6
goto c
}
if h==bo{i=7
goto c
}
if h==bp{i=8
goto c
}
if h==bq{i=9
goto c
}
if h==br{i=10
goto c
}
if h==bs{i=11
goto c
}
if h==bt{i=12
goto c
}
if h==bu{i=13
goto c
}
if h==bv{i=14
goto c
}
if h==bw{i=15
goto c
}
if h!=bx{goto ai
}
i=16
goto c
ak:if h!=bh{goto al
}
i=0
goto c
aa:Q=0
if P&1==Q{goto am
}
S=Q
an:T=int32(*_u8(a,uint32(S)+uint32(_consts[20])))
U=int32(*_u8(a,uint32(S)+uint32(_consts[12])))
switch U-78{case 0,4:goto ao
default:aw=U
}
ap:switch T-110{case 0,4:goto aq
default:ay=T
}
ar: *_i32(a,uint32(e)+4)=base.I32_extend8_s(ay)
*_i32(a,uint32(e))=base.I32_extend8_s(aw)
Fn11511(m,2,8577697,e)
a=m.M
by=m.ExcPending
if by!=0{goto d
}
goto e
am:R=P
as=Q
as:at=1
au=as+at
if R&2==0{R=int32(uint32(R)>>(uint(at)%32))
as=au
goto as
}
S=au
goto an
ao:if j&1!=0{goto at
}
av=U
au:aw=av
goto ap
at:av=65
goto au
aq:if j&256!=0{goto av
}
ax=T
aw:ay=ax
goto ar
av:ax=97
goto aw
ab:Fn11511(m,2,8577734,0)
a=m.M
bz=m.ExcPending
if bz!=0{goto d
}
goto e
ac:if j&128!=0{goto ax
}
if j&32768==0{d=j
y=q
goto l
}
Fn11511(m,2,8577662,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto d
}
goto e
ax:Fn11511(m,2,8577804,0)
a=m.M
bA=m.ExcPending
if bA!=0{goto d
}
goto e
ad:Fn11511(m,2,8577769,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto d
}
goto e
ae:n=0
ay:bI= *_i32(a,uint32(z)+32)
bJ=m.T0[bI].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,e+72,e+68,e+592+n<<2,64-n,e+76)
a=m.M
bK=m.ExcPending
if bK!=0{goto d
}
aC=bJ+n
if aC!=0{goto az
}
a3=n
aA:cg= *_i32(a,uint32(e)+68)
if cg!=0{n=a3
goto ay
}
ch= *_i32(a,uint32(e)+40)
ci= *_i32(a,uint32(e)+64)
k=ci
ae=ch
goto af
az:v=aC-1
if v==0{goto aB
}
B=0
w=e+80
aC:aD=0
*_i32(a,uint32(e)+36)=aD
*_u8(a,uint32(e)+35)=uint8(aD)
aE=e+592
aF=2
b= *_i32(a,uint32(aE+B<<(uint(aF)%32)))
ab=B+1
r= *_i32(a,uint32(aE+ab<<(uint(aF)%32)))
x=e+35
aG=e+36
if b==92{goto h
}
if b==39{goto h
}
if b==34{goto h
}
if 92<uint32(b-33){goto h
}
if d&1==0{goto h
}
f=b+65248
a: *_i32(a,uint32(w))=f
aQ= *_i32(a,uint32(e)+36)
if aQ!=0{goto aD
}
D=w+4
aE:b2=int32(*_u8(a,uint32(e)+35))
if b2!=1{goto aF
}
if ab==v{goto aG
}
ad=B+2
aH:if uint32(ad)<uint32(v){B=ad
w=D
goto aC
}
t=D
aI:b3= *_i32(a,uint32(e)+68)
if b3==0{goto aJ
}
cc= *_i32(a,uint32(e+592+v<<2))
*_i32(a,uint32(e)+592)=cc
E=t
F=1
s:a2=e+80
cd= *_i32(a,uint32(e)+68)
ce= *_i32(a,uint32(z)+36)
m.T0[ce].(func(*base.Module,int32,int32,int32,int32))(m,a2,(E-a2)>>2,e+40,base.B2i32(cd==0))
a=m.M
cf=m.ExcPending
if cf!=0{goto d
}
a3=F
goto aA
aG:E=D
F=0
goto s
aB:t=e+80
goto aI
h:if d&2==0{goto aK
}
if!(25<uint32(b&-33-65)){f=b+65248
goto a
}
aK:if 9<uint32(b-48){goto aL
}
if d&4!=0{f=b+65248
goto a
}
aL:if b!=32{goto aM
}
if d&8!=0{f=12288
goto a
}
aM:if d&48==0{goto t
}
s=b-65377
bL=base.B2i32(62<uint32(s))
if 62<uint32(s){goto E
}
aH=65552
if d&aH!=aH{goto E
}
C=b-65376
if 62<uint32(r-65377){goto m
}
if r==65438{goto aN
}
if r!=65439{goto m
}
if 4<uint32(b-65418){goto m
}
bP=1
*_u8(a,uint32(x))=uint8(bP)
bQ=int32(*_u8(a,uint32(C)+uint32(_consts[29])))
f=bQ+12290
goto a
t:if d&64==0{goto n
}
aJ=65509
if b<=125{goto aO
}
if b!=126{goto aP
}
aQ:f=65507
goto a
E:if 62<uint32(s){goto F
}
aI=65568
if d&aI!=aI{goto F
}
ac=b-65376
if 62<uint32(r-65377){goto o
}
if r==65438{goto aR
}
if r!=65439{goto o
}
if 4<uint32(b-65418){goto o
}
bU=1
*_u8(a,uint32(x))=uint8(bU)
bV=int32(*_u8(a,uint32(ac)+uint32(_consts[30])))
f=bV+12290
goto a
m:bR=int32(*_u8(a,uint32(C)+uint32(_consts[29])))
f=bR|12288
goto a
aN:if base.B2i32(4<uint32(b-65418))&base.B2i32(15<=uint32(b-65398))==0{goto aS
}
if C!=19{goto m
}
bO=1
*_u8(a,uint32(x))=uint8(bO)
f=12532
goto a
aS:bM=1
*_u8(a,uint32(x))=uint8(bM)
bN=int32(*_u8(a,uint32(C)+uint32(_consts[29])))
f=bN+12289
goto a
F:bX=base.B2i32(62<uint32(s))
if 62<uint32(s){goto G
}
if d&16==0{goto G
}
bY=int32(*_u8(a,uint32(b)+uint32(_consts[31])))
f=bY|12288
goto a
o:bW=int32(*_u8(a,uint32(ac)+uint32(_consts[30])))
f=bW|12288
goto a
aR:if base.B2i32(4<uint32(b-65418))&base.B2i32(15<=uint32(b-65398))!=0{goto o
}
bS=1
*_u8(a,uint32(x))=uint8(bS)
bT=int32(*_u8(a,uint32(ac)+uint32(_consts[30])))
f=bT+12289
goto a
G:if 62<uint32(s){goto t
}
if d&32==0{goto t
}
bZ=int32(*_u8(a,uint32(b)+uint32(_consts[32])))
f=bZ|12288
goto a
f:f=o
goto a
n:if d&3840==0{goto u
}
aK=d&256
if b==65340{goto i
}
if b==65287{goto i
}
if b==65282{goto i
}
if 92<uint32(b-65281){goto i
}
if aK==0{goto i
}
f=b-65248
goto a
aT:if b==92{o=aJ
goto f
}
goto n
aU:f=8221
goto a
aV:f=8217
goto a
aO:switch b-34{case 0:goto aU
case 1,2,3,4:goto n
case 5:goto aV
default:goto aT
}
aP:if b==165{o=aJ
goto f
}
if b!=8254{goto n
}
goto aQ
u:if d&12288==0{goto v
}
if 83<uint32(b-12449){goto H
}
if d&4096==0{goto H
}
aL=b<<1
aM=int32(*_u8(a,uint32(aL)+uint32(_consts[33])))
if aM!=0{goto aW
}
aX:b0=int32(*_u8(a,uint32(aL)+uint32(_consts[34])))
f=b0|65280
goto a
i:if d&512==0{goto aY
}
if base.B2i32(25<uint32(b-65345))&base.B2i32(26<=uint32(b-65313))==0{f=b-65248
goto a
}
aY:if 9<uint32(b-65296){goto aZ
}
if d&1024!=0{f=b-65248
goto a
}
aZ:if b!=12288{goto a0
}
if d&2048!=0{f=32
goto a
}
a0:if b!=8722{goto u
}
if aK==0{goto u
}
f=45
goto a
v:if d&32896==0{goto w
}
if d&128==0{goto I
}
if base.B2i32(1<uint32(b-12445))&base.B2i32(83<=uint32(b-12353))!=0{goto I
}
f=b+96
goto a
H:if 82<uint32(b-12353){goto J
}
if d&8192==0{goto J
}
aN=b<<1
aO=int32(*_u8(a,uint32(aN)+uint32(_consts[35])))
if aO!=0{goto a1
}
a2:b1=int32(*_u8(a,uint32(aN)+uint32(_consts[36])))
f=b1|65280
goto a
aW: *_i32(a,uint32(aG))=aM|65280
goto aX
J:switch b-12289{case 0:o=65380
goto f
case 1:goto a3
case 2,3,4,5,6,7,8,9,10:goto v
case 11:goto a4
case 12:goto a5
default:}
switch b-12443{case 0:goto a6
case 1:goto a7
default:}
switch b-12539{case 0:goto a8
case 1:goto a9
default:goto v
}
a1: *_i32(a,uint32(aG))=aO|65280
goto a2
a8:f=65381
goto a
a9:f=65392
goto a
a7:f=65439
goto a
a6:f=65438
goto a
a5:f=65379
goto a
a4:f=65378
goto a
a3:f=65377
goto a
w:if d&16384==0{goto ba
}
aP=92
switch b-65507{case 0:goto K
case 1:goto bb
case 2:o=aP
goto f
default:}
if b==8254{goto K
}
if b==65340{o=aP
goto f
}
bb:switch b&-2-8216{case 0:o=39
goto f
default:case 4:goto bc
}
f=b
goto a
I:if d&32768==0{goto w
}
if base.B2i32(1<uint32(b-12541))&base.B2i32(83<=uint32(b-12449))!=0{goto w
}
f=b-96
goto a
ba:f=b
goto a
bc:o=34
goto f
K:f=126
goto a
aD: *_i32(a,uint32(w)+4)=aQ
D=w+8
goto aE
aF:ad=ab
goto aH
aJ: *_i32(a,uint32(e)+36)=0
c= *_i32(a,uint32(e+592+v<<2))
aR=e+36
if c==92{goto j
}
if c==39{goto j
}
if c==34{goto j
}
if 92<uint32(c-33){goto j
}
if d&1==0{goto j
}
g=c+65248
b: *_i32(a,uint32(t))=g
a1= *_i32(a,uint32(e)+36)
if a1==0{goto bd
}
*_i32(a,uint32(t)+4)=a1
E=t+8
F=n
goto s
j:if d&2==0{goto be
}
if!(25<uint32(c&-33-65)){g=c+65248
goto b
}
be:if 9<uint32(c-48){goto bf
}
if d&4!=0{g=c+65248
goto b
}
bf:if c!=32{goto bg
}
if d&8!=0{g=12288
goto b
}
bg:if d&48==0{goto x
}
u=c-65377
b4=base.B2i32(62<uint32(u))
if 62<uint32(u){goto L
}
aS=65552
if d&aS!=aS{goto L
}
b5=int32(*_u8(a,uint32(c-65376)+uint32(_consts[29])))
g=b5|12288
goto b
x:if d&64==0{goto p
}
aU=65509
if c<=125{goto bh
}
if c!=126{goto bi
}
bj:g=65507
goto b
L:if 62<uint32(u){goto bk
}
aT=65568
if d&aT==aT{b6=int32(*_u8(a,uint32(c-65376)+uint32(_consts[30])))
g=b6|12288
goto b
}
bk:b7=base.B2i32(62<uint32(u))
if 62<uint32(u){goto bl
}
if d&16!=0{b8=int32(*_u8(a,uint32(c)+uint32(_consts[31])))
g=b8|12288
goto b
}
bl:if 62<uint32(u){goto x
}
if d&32==0{goto x
}
b9=int32(*_u8(a,uint32(c)+uint32(_consts[32])))
g=b9|12288
goto b
g:g=p
goto b
p:if d&3840==0{goto y
}
aV=d&256
if c==65340{goto k
}
if c==65287{goto k
}
if c==65282{goto k
}
if 92<uint32(c-65281){goto k
}
if aV==0{goto k
}
g=c-65248
goto b
bm:if c==92{p=aU
goto g
}
goto p
bn:g=8221
goto b
bo:g=8217
goto b
bh:switch c-34{case 0:goto bn
case 1,2,3,4:goto p
case 5:goto bo
default:goto bm
}
bi:if c==165{p=aU
goto g
}
if c!=8254{goto p
}
goto bj
y:if d&12288==0{goto z
}
if 83<uint32(c-12449){goto M
}
if d&4096==0{goto M
}
aW=c<<1
aX=int32(*_u8(a,uint32(aW)+uint32(_consts[33])))
if aX!=0{goto bp
}
bq:ca=int32(*_u8(a,uint32(aW)+uint32(_consts[34])))
g=ca|65280
goto b
k:if d&512==0{goto br
}
if base.B2i32(25<uint32(c-65345))&base.B2i32(26<=uint32(c-65313))==0{g=c-65248
goto b
}
br:if 9<uint32(c-65296){goto bs
}
if d&1024!=0{g=c-65248
goto b
}
bs:if c!=12288{goto bt
}
if d&2048!=0{g=32
goto b
}
bt:if c!=8722{goto y
}
if aV==0{goto y
}
g=45
goto b
z:if d&32896==0{goto A
}
if d&128==0{goto N
}
if base.B2i32(1<uint32(c-12445))&base.B2i32(83<=uint32(c-12353))!=0{goto N
}
g=c+96
goto b
M:if 82<uint32(c-12353){goto O
}
if d&8192==0{goto O
}
aY=c<<1
aZ=int32(*_u8(a,uint32(aY)+uint32(_consts[35])))
if aZ!=0{goto bu
}
bv:cb=int32(*_u8(a,uint32(aY)+uint32(_consts[36])))
g=cb|65280
goto b
bp: *_i32(a,uint32(aR))=aX|65280
goto bq
O:switch c-12289{case 0:p=65380
goto g
case 1:goto bw
case 2,3,4,5,6,7,8,9,10:goto z
case 11:goto bx
case 12:goto by
default:}
switch c-12443{case 0:goto bz
case 1:goto bA
default:}
switch c-12539{case 0:goto bB
case 1:goto bC
default:goto z
}
bu: *_i32(a,uint32(aR))=aZ|65280
goto bv
bB:g=65381
goto b
bC:g=65392
goto b
bA:g=65439
goto b
bz:g=65438
goto b
by:g=65379
goto b
bx:g=65378
goto b
bw:g=65377
goto b
A:if d&16384==0{goto bD
}
a0=92
switch c-65507{case 0:goto P
case 1:goto bE
case 2:p=a0
goto g
default:}
if c==8254{goto P
}
if c==65340{p=a0
goto g
}
bE:switch c&-2-8216{case 0:p=39
goto g
default:case 4:goto bF
}
g=c
goto b
N:if d&32768==0{goto A
}
if base.B2i32(1<uint32(c-12541))&base.B2i32(83<=uint32(c-12449))!=0{goto A
}
g=c-96
goto b
bD:g=c
goto b
bF:p=34
goto g
P:g=126
goto b
bd:E=t+4
F=n
goto s
ag:a4=6
goto ah
}
func Fn4724(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,q,at,au,av,aw,ax,ay,S,cf,cg,az,aA,T,aB,u int32
var aC,aD,aE,aF,aG,aH,aI,v,r,k,l,b,c,aJ,g,aK int32
var h,d,U,aL,aM,aN,aO,aP,aQ,V,ch,ci,aR,aS,w,aT int32
var aU,cj,W,ck,X,aV,aW,cl,x,y,aX,aY,aZ,a0,a1,a2 int32
var Y,cm,cn,a3,a4,a5,a6,Z,a7,a8,a9,ba,bb,bc,bd,be int32
var aa,co,cp,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,ab,cq int32
var cr,bq,br,bs,bt,bu,z,bv,bw,bx,A,by,bz,cs,bA,bB int32
var bC,ac,ad,ct,bD,bE,bF,ae,af,s,n,B,C,cu,cv,cw int32
var cx,bG,ag,ah,ai,bH,bI,bJ,bK,bL,bM,aj,cy,cz,bN,bO int32
var ak,bP,cA,cB,D,E,bQ,bR,bS,bT,bU,bV,al,cC,cD,bW int32
var bX,bY,bZ,am,cE,b0,b1,b2,F,G,H,I,J,an,K,L int32
var N,O,P,Q,ao,t,i,ap,aq,b3,b4,cF,o,b5,R,b6 int32
var b7,b8,b9,ar,cG,cH,ca,cb,as,cc,cI,cd,ce,e,f int32
var j int64
p= *_i32(a,uint32(l2)+4)
q= *_i32(a,uint32(l2))
if uint32(p-q)<uint32(l1){goto g
}
aB=l2+8
u= *_i32(a,uint32(l2)+8)
aC=int32(uint32(u)>>4)
aD=int32(uint32(u)>>1)&7
if l1==0{ao=aD
t=q
i=p
ap=u
aq=aC
b3=aB
goto h
}
aE=aD
aF=q
aG=p
aH=u
aI=aC
v=aB
i:r=l0
k=l1
l=aE
b=aF
c=aG
aJ=aH
g=aI
j:aK=1
h=k-aK
d= *_i32(a,uint32(r))
if aJ&aK!=0{goto k
}
if d==38{goto l
}
if uint32(d-32)<=94{goto m
}
if 1114112<=uint32(d){goto n
}
cE=38
*_u8(a,uint32(b))=uint8(cE)
b0=1
an=r
K=k
L=l
N=b+b0
O=c
P=b0
Q=g
d:if K!=0{r=an
k=K
l=L
b=N
c=O
aJ=P
g=Q
goto j
}
ao=L
t=N
i=O
ap=P
aq=Q
b3=v
h:if l3!=0{goto o
}
cd=1
ce=255
*_i32(a,uint32(b3))=ap&cd|ao&ce<<(uint(cd)%32)|aq&ce<<4
e=t
f=i
a: *_i32(a,uint32(l2)+4)=f
*_i32(a,uint32(l2))=e
return
g:at= *_i32(a,uint32(l2)+24)
au=1
av=p-at-20
aw=int32(uint32(av)>>(uint(au)%32))
if uint32(l1)<uint32(aw){goto p
}
ax=l1
q:ay=ax+av
S=Fn11479(m,at,au,ay,21)
a=m.M
cf=m.ExcPending
if cf!=0{goto b
}
if S==0{e=q
f=p
goto a
}
cg= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=S
az=20
aA=S+az
T= *_i32(a,uint32(l2)+8)
aE=int32(uint32(T)>>1)&7
aF=aA+(q-cg)-az
aG=aA+ay
aH=T
aI=int32(uint32(T)>>4)
v=l2+8
goto i
p:ax=aw
goto q
b:return
c:an=r+4
K=h
L=F
N=G
O=H
P=I
Q=J
goto d
k:if uint32(d-32)<=94{goto r
}
if 1114112<=uint32(d){goto s
}
a7=c-b
if 65536<=uint32(d){goto t
}
if uint32(a7)<=3{goto u
}
bs=b
bt=c
v:bu=16
z=bs
bv=bt
j=base.I64_extend_i32_u(d|g&255<<(uint(bu)%32))
bw=bu
w:bx=bw+l
A=bx&255
if uint32(A)<6{goto x
}
by=6
bz=A-by
cs=base.I32_div_u_s(bz,by)
bA=(cs+1)&3
if bA!=0{goto y
}
ae=A
af=z
z:if uint32(bz)<18{ag=ae
ah=af
goto e
}
s=ae
n=af
A:B=s-24
C=63
cu=int32(*_u8(a,uint32(base.I32_wrap_i64(int64(uint64(j)>>(uint(base.I64_extend_i32_u(B))%64)))&C)+uint32(_consts[37])))
*_u8(a,uint32(n+3))=uint8(cu)
cv=int32(*_u8(a,uint32(base.I32_wrap_i64(int64(uint64(j)>>(uint(base.I64_extend_i32_u(s-18))%64)))&C)+uint32(_consts[37])))
*_u8(a,uint32(n+2))=uint8(cv)
cw=int32(*_u8(a,uint32(base.I32_wrap_i64(int64(uint64(j)>>(uint(base.I64_extend_i32_u(s-12))%64)))&C)+uint32(_consts[37])))
*_u8(a,uint32(n+1))=uint8(cw)
cx=int32(*_u8(a,uint32(base.I32_wrap_i64(int64(uint64(j)>>(uint(base.I64_extend_i32_u(s-6))%64)))&C)+uint32(_consts[37])))
*_u8(a,uint32(n))=uint8(cx)
bG=n+4
if 5<uint32(B){s=B
n=bG
goto A
}
ag=B
ah=bG
e:F=ag
G=ah
H=bv
I=1
J=base.I32_wrap_i64(j)
goto c
r:U=k+2
if uint32(c-b)<uint32(U){goto B
}
w=b
aT=c
C:aU=l&255
if aU!=0{goto D
}
W=w
E:ck=45
*_u8(a,uint32(W))=uint8(ck)
X=0
an=r
K=k
L=X
N=W+1
O=aT
P=X
Q=X
goto d
B:aL= *_i32(a,uint32(l2)+24)
aM=1
aN=c-aL-20
aO=int32(uint32(aN)>>(uint(aM)%32))
if uint32(U)<uint32(aO){goto F
}
aP=U
G:aQ=aP+aN
V=Fn11479(m,aL,aM,aQ,21)
a=m.M
ch=m.ExcPending
if ch!=0{goto b
}
if V==0{e=b
f=c
goto a
}
ci= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=V
aR=20
aS=V+aR
w=aS+(b-ci)-aR
aT=aS+aQ
goto C
F:aP=aO
goto G
D:cj=int32(*_u8(a,uint32(g<<(uint(6-aU)%32)&63)+uint32(_consts[37])))
*_u8(a,uint32(w))=uint8(cj)
W=w+1
goto E
s: *_i32(a,uint32(l2)+4)=c
*_i32(a,uint32(l2))=b
aV=255
aW=1
*_i32(a,uint32(l2)+8)=l&aV<<(uint(aW)%32)|g&aV<<4|aW
Fn4757(m,d,3519,l2)
a=m.M
cl=m.ExcPending
if cl!=0{goto b
}
x= *_i32(a,uint32(l2)+4)
y= *_i32(a,uint32(l2))
if uint32(x-y)<uint32(h){goto H
}
a5=y
a6=x
I:Z= *_i32(a,uint32(v))
F=int32(uint32(Z)>>1)&7
G=a5
H=a6
I=Z
J=int32(uint32(Z)>>4)
goto c
H:aX= *_i32(a,uint32(l2)+24)
aY=1
aZ=x-aX-20
a0=int32(uint32(aZ)>>(uint(aY)%32))
if uint32(h)<uint32(a0){goto J
}
a1=h
K:a2=a1+aZ
Y=Fn11479(m,aX,aY,a2,21)
a=m.M
cm=m.ExcPending
if cm!=0{goto b
}
if Y==0{e=y
f=x
goto a
}
cn= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=Y
a3=20
a4=Y+a3
a5=a4+(y-cn)-a3
a6=a2+a4
goto I
J:a1=a0
goto K
t:if uint32(a7)<=6{goto L
}
bh=b
bi=c
M:z=bh
bv=bi
j=base.I64_extend_i32_u(d&1023)|(base.I64_extend_i32_u((d<<6+62914560)&67043328)|base.I64_extend_i32_u(g)&255<<32)|3623934976
bw=32
goto w
L:a8= *_i32(a,uint32(l2)+24)
a9=1
ba=7
bb=c-a8-20
bc=int32(uint32(bb)>>(uint(a9)%32))
if uint32(bc)<=uint32(ba){goto N
}
bd=bc
O:be=bd+bb
aa=Fn11479(m,a8,a9,be,21)
a=m.M
co=m.ExcPending
if co!=0{goto b
}
if aa==0{e=b
f=c
goto a
}
cp= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aa
bf=20
bg=aa+bf
bh=bg+(b-cp)-bf
bi=be+bg
goto M
N:bd=ba
goto O
u:bj= *_i32(a,uint32(l2)+24)
bk=1
bl=4
bm=c-bj-20
bn=int32(uint32(bm)>>(uint(bk)%32))
if uint32(bn)<=uint32(bl){goto P
}
bo=bn
Q:bp=bo+bm
ab=Fn11479(m,bj,bk,bp,21)
a=m.M
cq=m.ExcPending
if cq!=0{goto b
}
if ab==0{e=b
f=c
goto a
}
cr= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ab
bq=20
br=ab+bq
bs=br+(b-cr)-bq
bt=bp+br
goto v
P:bo=bl
goto Q
x:ag=bx
ah=z
goto e
y:bB=bA
bC=A
ac=z
R:ad=bC-6
ct=int32(*_u8(a,uint32(base.I32_wrap_i64(int64(uint64(j)>>(uint(base.I64_extend_i32_u(ad))%64)))&63)+uint32(_consts[37])))
*_u8(a,uint32(ac))=uint8(ct)
bD=1
bE=ac+bD
bF=bB-bD
if bF!=0{bB=bF
bC=ad
ac=bE
goto R
}
ae=ad
af=bE
goto z
f:F=l
G=b1
H=b2
I=0
J=g
goto c
l:ai=k+1
if uint32(c-b)<uint32(ai){goto S
}
ak=b
bP=c
T:cA=11558
*_u16(a,uint32(ak))=uint16(cA)
b1=ak+2
b2=bP
goto f
S:bH= *_i32(a,uint32(l2)+24)
bI=1
bJ=c-bH-20
bK=int32(uint32(bJ)>>(uint(bI)%32))
if uint32(ai)<uint32(bK){goto U
}
bL=ai
V:bM=bL+bJ
aj=Fn11479(m,bH,bI,bM,21)
a=m.M
cy=m.ExcPending
if cy!=0{goto b
}
if aj==0{e=b
f=c
goto a
}
cz= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aj
bN=20
bO=aj+bN
ak=bO+(b-cz)-bN
bP=bO+bM
goto T
U:bL=bK
goto V
m: *_u8(a,uint32(b))=uint8(d)
b1=b+1
b2=c
goto f
n: *_i32(a,uint32(l2)+4)=c
*_i32(a,uint32(l2))=b
*_i32(a,uint32(l2)+8)=0
Fn4757(m,d,3519,l2)
a=m.M
cB=m.ExcPending
if cB!=0{goto b
}
D= *_i32(a,uint32(l2)+4)
E= *_i32(a,uint32(l2))
if uint32(D-E)<uint32(h){goto W
}
bY=E
bZ=D
X:am= *_i32(a,uint32(v))
F=int32(uint32(am)>>1)&7
G=bY
H=bZ
I=am
J=int32(uint32(am)>>4)
goto c
W:bQ= *_i32(a,uint32(l2)+24)
bR=1
bS=D-bQ-20
bT=int32(uint32(bS)>>(uint(bR)%32))
if uint32(h)<uint32(bT){goto Y
}
bU=h
Z:bV=bU+bS
al=Fn11479(m,bQ,bR,bV,21)
a=m.M
cC=m.ExcPending
if cC!=0{goto b
}
if al==0{e=E
f=D
goto a
}
cD= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=al
bW=20
bX=al+bW
bY=bX+(E-cD)-bW
bZ=bV+bX
goto X
Y:bU=bT
goto Z
o:b4=ao&255
if b4!=0{goto aa
}
o=t
ab:if ap&1==0{e=o
f=i
goto a
}
if o==i{goto ac
}
as=o
cc=i
ad:cI=45
*_u8(a,uint32(as))=uint8(cI)
e=as+1
f=cc
goto a
aa:cF=int32(*_u8(a,uint32(aq<<(uint(6-b4)%32)&63)+uint32(_consts[37])))
*_u8(a,uint32(t))=uint8(cF)
o=t+1
goto ab
ac:b5= *_i32(a,uint32(l2)+24)
R=1
b6=i-b5-20
b7=int32(uint32(b6)>>(uint(R)%32))
if uint32(b7)<=uint32(R){goto ae
}
b8=b7
af:b9=b8+b6
ar=Fn11479(m,b5,R,b9,21)
a=m.M
cG=m.ExcPending
if cG!=0{goto b
}
if ar==0{e=o
f=i
goto a
}
cH= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ar
ca=20
cb=ar+ca
as=cb+(o-cH)-ca
cc=b9+cb
goto ad
ae:b8=R
goto af
}
func Fn5681(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bL,b,f,bM,aj,s,ak,C,bN,h,bO,al,bP,D,bQ,bR int32
var g,bS,bT,am,bU,E,bV,bW,F,bX,an,bY,bZ,G,b0,ao int32
var b1,ap,t,b2,b3,i,b4,b5,b6,b7,b8,u,j,b9,ca,aq int32
var cb,H,ar,I,cc,J,cd,ce,as,cf,at,au,av,cg,ch,K int32
var aw,L,ci,N,cj,ck,ax,cl,O,ay,az,P,cm,aA,v,cn int32
var k,co,cp,cq,cr,cs,w,l,ct,cu,aB,cv,Q,aC,R,cw int32
var S,cx,cy,aD,cz,aE,aF,aG,cA,cB,T,aH,U,cC,V,cD int32
var cE,aI,cF,W,X,aJ,aK,Y,cG,cH,cI,cJ,c,cK,cL,aL int32
var cM,x,cN,n,cO,cP,aM,cQ,cR,o,cS,cT,aN,cU,Z,d int32
var cV,cW,cX,cY,y,p,aa,aO,aP,aQ,cZ,aR,aS,aT,aU,aV int32
var ab,aW,aX,aY,aZ,c0,a0,ac,a1,c1,c2,c3,c4,a2,c5,c6 int32
var z,q,ad,a3,a4,a5,c7,a6,a7,a8,a9,ba,ae,bb,bc,bd int32
var be,c8,bf,af,bg,c9,A,bh,da,db,dc,bi,dd,bj,de,df int32
var dg,bk,dh,di,dj,B,r,ag,bl,bm,bn,dk,bo,bp,bq,br int32
var bs,ah,bt,bu,bv,bw,dl,bx,ai,by,dm,bz,bA,dn,do,dp int32
var bB,dq,bC,bD,dr,ds,dt,bE,du,bF,dv,dw,dx,bG,dy,bH int32
var dz,dA,dB,bI,dC,dD,dE,dF,bJ,dG,dH,dI,bK,dJ,e int32
var dK,dL,dM,dN int64
_,_,_,_,_,_=bV,bY,cd,cj,cx,cD
bL=m.G0
b=bL-96
m.G0=b
*_i32(a,uint32(b)+92)=0
*_i64(a,uint32(b)+80)=0
f=Fn11471(m,l1+20)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
aj=9510092
s=b+92
if f!=0{C=f
goto d
}
ak= *_i32(a,uint32(s))
if ak!=0{C=ak
goto d
}
g=0
c:if g==0{goto m
}
am= *_i32(a,uint32(b)+92)
if am!=0{goto n
}
o: *_i32(a,uint32(b)+92)=g
E=9114399
p:if l3!=0{goto q
}
bY=Fn13743(m,b+80,287,0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
G= *_i32(a,uint32(b)+80)
b0= *_i32(a,uint32(G)+16)
ao=287
base.MemoryCopy(m,G+b0+20,int32(9581577),ao)
*_i32(a,uint32(G)+16)=ao
r:b1= *_i32(a,uint32(b)+92)
ap=Fn37997(m,b1)
a=m.M
t=Fn11465(m,ap,2,1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *_i32(a,uint32(b)+92)
i=Fn36679(m,l0,t,b3,ap,b+76)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5= *_i32(a,uint32(b)+76)
if b5!=0{goto s
}
if i!=0{goto t
}
u:Fn11415(m,t)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
K= *_i32(a,uint32(b)+80)
if K==0{goto v
}
aw= *_i32(a,uint32(K)+16)
L=aw+19
ci= *_i32(a,uint32(b)+84)
if uint32(L)<uint32(ci){O=K
ay=L
az=aw
goto w
}
N=L
x:cj=Fn13743(m,b+80,N,0)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
ax= *_i32(a,uint32(b)+80)
cl= *_i32(a,uint32(ax)+16)
O=ax
ay=N
az=cl
w: *_i32(a,uint32(O)+16)=ay
P=O+az
cm= *(*int32)(unsafe.Add(a,_consts[38]))
*_i32(a,uint32(P)+35)=cm
dK= *(*int64)(unsafe.Add(a,_consts[39]))
*_i64(a,uint32(P)+28)=dK
dL= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(P)+20)=dL
aA=Fn37997(m,E)
a=m.M
v=Fn11465(m,aA,2,1)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
k=Fn36679(m,l0,v,E,aA,b+76)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp= *_i32(a,uint32(b)+76)
if cp!=0{goto y
}
if k!=0{goto z
}
A:Fn11415(m,v)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
T= *_i32(a,uint32(b)+80)
if T==0{goto B
}
aH= *_i32(a,uint32(T)+16)
U=aH+20
cC= *_i32(a,uint32(b)+84)
if uint32(U)<uint32(cC){W=U
X=T
aJ=aH
goto C
}
V=U
D:cD=Fn13743(m,b+80,V,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
aI= *_i32(a,uint32(b)+80)
cF= *_i32(a,uint32(aI)+16)
W=V
X=aI
aJ=cF
C:aK=X+20
Y=aK+aJ
cG= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(Y)+16)=cG
dM= *(*int64)(unsafe.Add(a,_consts[42]))
*_i64(a,uint32(Y)+8)=dM
dN= *(*int64)(unsafe.Add(a,_consts[43]))
*_i64(a,uint32(Y))=dN
*_i32(a,uint32(X)+16)=W
cH=0
*_u8(a,uint32(W+aK))=uint8(cH)
Fn11415(m,f)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ= *_i32(a,uint32(b)+80)
c=Fn36649(m,l0,cJ+20)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if c==0{goto E
}
cL= *_i32(a,uint32(c)+28)
aL=cL
F:if aL==2{goto G
}
H: *_i32(a,uint32(b)+16)=l1
Fn10898(m,0,2,8533121,b+16)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
n= *_i32(a,uint32(b)+80)
if n!=0{goto I
}
J: *_i32(a,uint32(b)+84)=0
Fn36628(m,c)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
e= -1
b:m.G0=b+96
return e
a:return 0
d:bN=Fn38005(m,C,aj)
a=m.M
h=bN+C
bO=int32(*_u8(a,uint32(h)))
if bO==0{goto K
}
bP=Fn37992(m,h,aj)
a=m.M
D=bP+h
bQ=int32(*_u8(a,uint32(D)))
if bQ!=0{goto L
}
*_i32(a,uint32(s))=0
g=h
goto c
K:al=0
*_i32(a,uint32(s))=al
g=al
goto c
L:bR=0
*_u8(a,uint32(D))=uint8(bR)
*_i32(a,uint32(s))=D+1
g=h
goto c
m:Fn11415(m,f)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(b))=l1
Fn11511(m,2,9540057,b)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
e= -1
goto b
n:bU=int32(*_u8(a,uint32(am)))
if bU!=0{E=g
goto p
}
goto o
q:bV=Fn13743(m,b+80,399,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
F= *_i32(a,uint32(b)+80)
bX= *_i32(a,uint32(F)+16)
an=399
base.MemoryCopy(m,F+bX+20,int32(9581865),an)
*_i32(a,uint32(F)+16)=an
goto r
s: *_i32(a,uint32(b)+48)=l1
Fn10898(m,0,2,9064548,b+48)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Fn11415(m,f)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn11415(m,t)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
u= -1
j= *_i32(a,uint32(b)+80)
if j==0{e=u
goto b
}
b9=int32(*_u8(a,uint32(j)+4))
if b9&64!=0{e=u
goto b
}
ca= *_i32(a,uint32(j))
aq=ca-1
*_i32(a,uint32(j))=aq
if aq!=0{e=u
goto b
}
Fn11415(m,j)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
e=u
goto b
t:H= *_i32(a,uint32(b)+80)
if H!=0{goto M
}
J=i
N:cd=Fn13743(m,b+80,J,0)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
as= *_i32(a,uint32(b)+80)
cf= *_i32(a,uint32(as)+16)
at=J
au=as
av=cf
O:if i!=0{goto P
}
Q:cg= *_i32(a,uint32(b)+80)
*_i32(a,uint32(cg)+16)=at
goto u
M:ar= *_i32(a,uint32(H)+16)
I=ar+i
cc= *_i32(a,uint32(b)+84)
if uint32(I)<uint32(cc){at=I
au=H
av=ar
goto O
}
J=I
goto N
P:base.MemoryCopy(m,au+av+20,t,i)
goto Q
v:N=19
goto x
y: *_i32(a,uint32(b)+32)=l1
Fn10898(m,0,2,9064581,b+32)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
Fn11415(m,f)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
Fn11415(m,v)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
w= -1
l= *_i32(a,uint32(b)+80)
if l==0{e=w
goto b
}
ct=int32(*_u8(a,uint32(l)+4))
if ct&64!=0{e=w
goto b
}
cu= *_i32(a,uint32(l))
aB=cu-1
*_i32(a,uint32(l))=aB
if aB!=0{e=w
goto b
}
Fn11415(m,l)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
e=w
goto b
z:Q= *_i32(a,uint32(b)+80)
if Q!=0{goto R
}
S=k
S:cx=Fn13743(m,b+80,S,0)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
aD= *_i32(a,uint32(b)+80)
cz= *_i32(a,uint32(aD)+16)
aE=S
aF=aD
aG=cz
T:if k!=0{goto U
}
V:cA= *_i32(a,uint32(b)+80)
*_i32(a,uint32(cA)+16)=aE
goto A
R:aC= *_i32(a,uint32(Q)+16)
R=aC+k
cw= *_i32(a,uint32(b)+84)
if uint32(R)<uint32(cw){aE=R
aF=Q
aG=aC
goto T
}
S=R
goto S
U:base.MemoryCopy(m,aF+aG+20,v,k)
goto V
B:V=20
goto D
W:o= *_i32(a,uint32(b)+80)
if o!=0{goto X
}
Y:Z=0
*_i32(a,uint32(b)+84)=Z
if Z<x{goto Z
}
aa:Fn36628(m,c)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
e=Z
goto b
E:aL=7
goto F
G:if c==0{goto ab
}
cM= *_i32(a,uint32(c))
x=cM
ac:if x!=0{goto W
}
goto H
ab:x=0
goto ac
I:cO=int32(*_u8(a,uint32(n)+4))
if cO&64!=0{goto e
}
cP= *_i32(a,uint32(n))
aM=cP-1
*_i32(a,uint32(n))=aM
if aM!=0{goto e
}
Fn11415(m,n)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
e: *_i32(a,uint32(b)+80)=0
goto J
X:cS=int32(*_u8(a,uint32(o)+4))
if cS&64!=0{goto f
}
cT= *_i32(a,uint32(o))
aN=cT-1
*_i32(a,uint32(o))=aN
if aN!=0{goto f
}
Fn11415(m,o)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
f: *_i32(a,uint32(b)+80)=0
goto Y
Z:d=0
ad:cV=Fn13254(m)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
*_i32(a,uint32(b)+64)=775
*_i32(a,uint32(b)+56)=cV
cX=Fn36673(m,c,d,1)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
y=cX
g:p=y+1
aa=int32(*_i8(a,uint32(y)))
aO=aa&255
if aO==32{y=p
goto g
}
if 4294967290<uint32(aa-14){y=p
goto g
}
aP=1
switch aO-43{case 0:aQ=aP
goto h
default:case 2:goto ae
}
aR=p-1
aS=aa
aT=aP
af:aU=0
aV=aS-48
if uint32(aV)<=9{goto ag
}
ac=aU
ah:if aT!=0{goto ai
}
a1=ac
aj:Fn11550(m,b+56,8771525,3,base.I64_extend_i32_s(a1))
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2=Fn36673(m,c,d,2)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
Fn11555(m,b+56,8922776,4,c2)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
a2=3
c5=Fn36673(m,c,d,a2)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
z=c5
i:q=z+1
ad=int32(*_i8(a,uint32(z)))
a3=ad&255
if a3==32{z=q
goto i
}
if 4294967290<uint32(ad-14){z=q
goto i
}
a4=1
switch a3-43{case 0:a5=a4
goto j
default:case 2:goto ak
}
a6=q-1
a7=ad
a8=a4
al:a9=0
ba=a7-48
if uint32(ba)<=9{goto am
}
af=a9
an:if a8!=0{goto ao
}
bg=af
ap:Fn11550(m,b+56,8763467,a2,base.I64_extend_i32_s(bg))
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
A=0
bh=Fn36673(m,c,d,4)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
db=int32(*_u8(a,uint32(bh)))
if db==116{goto aq
}
bi=A
ar:Fn11552(m,b+56,8793339,8,bi)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
bj=Fn36673(m,c,d,5)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
df=int32(*_u8(a,uint32(bj)))
if df==116{goto as
}
bk=0
at:Fn11552(m,b+56,8497181,11,bk)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
di=Fn36673(m,c,d,6)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
B=di
k:r=B+1
ag=int32(*_i8(a,uint32(B)))
bl=ag&255
if bl==32{B=r
goto k
}
if 4294967290<uint32(ag-14){B=r
goto k
}
bm=1
switch bl-43{case 0:bn=bm
goto l
default:case 2:goto au
}
bo=r-1
bp=ag
bq=bm
av:br=0
bs=bp-48
if uint32(bs)<=9{goto aw
}
ai=br
ax:if bq!=0{goto ay
}
by=ai
az:Fn11550(m,b+56,8566692,10,base.I64_extend_i32_s(by))
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
bz=7
bA=Fn36673(m,c,d,bz)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
do=int32(*_u8(a,uint32(bA)))
if do==101{goto aA
}
bB=A
aB:Fn11552(m,b+56,8769280,bz,bB)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if l3!=0{goto aC
}
aD:bJ=Fn36673(m,c,d,0)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
dH=Fn37997(m,bJ)
a=m.M
Fn11557(m,l2,bJ,dH,b+56)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
bK=d+1
if x!=bK{d=bK
goto ad
}
goto aa
h:cZ=int32(*_i8(a,uint32(p)))
aR=p
aS=cZ
aT=aQ
goto af
ae:aQ=0
goto h
ag:ab=aR+1
aW=aV
aX=aU
aE:aY=10
aZ=aX*aY-aW
c0=int32(*_i8(a,uint32(ab)))
a0=c0-48
if uint32(a0)<uint32(aY){ab=ab+1
aW=a0
aX=aZ
goto aE
}
ac=aZ
goto ah
ai:a1=0-ac
goto aj
j:c7=int32(*_i8(a,uint32(q)))
a6=q
a7=c7
a8=a5
goto al
ak:a5=0
goto j
am:ae=a6+1
bb=ba
bc=a9
aF:bd=10
be=bc*bd-bb
c8=int32(*_i8(a,uint32(ae)))
bf=c8-48
if uint32(bf)<uint32(bd){ae=ae+1
bb=bf
bc=be
goto aF
}
af=be
goto an
ao:bg=0-af
goto ap
aq:dc=int32(*_u8(a,uint32(bh)+1))
bi=base.B2i32(dc==0)
goto ar
as:dg=int32(*_u8(a,uint32(bj)+1))
bk=base.B2i32(dg==0)
goto at
l:dk=int32(*_i8(a,uint32(r)))
bo=r
bp=dk
bq=bn
goto av
au:bn=0
goto l
aw:ah=bo+1
bt=bs
bu=br
aG:bv=10
bw=bu*bv-bt
dl=int32(*_i8(a,uint32(ah)))
bx=dl-48
if uint32(bx)<uint32(bv){ah=ah+1
bt=bx
bu=bw
goto aG
}
ai=bw
goto ax
ay:by=0-ai
goto az
aA:dp=int32(*_u8(a,uint32(bA)+1))
bB=base.B2i32(dp==0)
goto aB
aC:bC=7
bD=Fn36673(m,c,d,bC)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
ds=int32(*_u8(a,uint32(bD)))
if ds==98{goto aH
}
bE=0
aI:Fn11552(m,b+56,8907961,bC,bE)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
bF=Fn36673(m,c,d,7)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
dw=int32(*_u8(a,uint32(bF)))
if dw==99{goto aJ
}
bG=A
aK:Fn11552(m,b+56,8889569,12,bG)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
bH=Fn36673(m,c,d,7)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
dA=int32(*_u8(a,uint32(bH)))
if dA==112{goto aL
}
bI=A
aM:Fn11552(m,b+56,8706523,9,bI)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
dD=Fn36673(m,c,d,8)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
Fn11555(m,b+56,8715141,11,dD)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
goto aD
aH:dt=int32(*_u8(a,uint32(bD)+1))
bE=base.B2i32(dt==0)
goto aI
aJ:dx=int32(*_u8(a,uint32(bF)+1))
bG=base.B2i32(dx==0)
goto aK
aL:dB=int32(*_u8(a,uint32(bH)+1))
bI=base.B2i32(dB==0)
goto aM
}
func Fn5802(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,R,b,S,j,p,T,q,r,k,U,V,s,t,W,X int32
var Y,Z,aa,u,l,ab,ac,v,ad,ae,af,ag,ah,ai,aj,f int32
var h,w,ak,x,al,y,am,z,an,ao,ap,aq,ar,as,at,au int32
var av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK int32
var aL,A,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,B,C,D,n int32
var i,aW,E,d,aX,aY,aZ,F,a0,a1,G,a2,a3,a4,a5,a6 int32
var a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm int32
var bn,H,I,bo,bp,bq,br,J,bs,bt,K,e,bu,bv,bw,bx int32
var by,bz,bA,bB,bC,bD,bE,bF,bG,L,bH,bI,bJ,bK,bL,bM int32
var bN,N,O,P,bO,bP,bQ,bR,bS,bT,bU,bV,o,Q,bW,bX int32
var bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd int32
var ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct int32
var cu,cv,cw,c int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ad,af,an,au,aF,aQ,a8,bi,bx,bO,bQ,bU,b0,b4,cd,ch
_,_=cj,cr
g=0
R=m.G0
b=R-400
m.G0=b
S=int32(*_u8(a,uint32(l1)+122))
if S&16!=0{c=g
goto b
}
j= *_i32(a,uint32(l1)+48)
p= *_i32(a,uint32(j)+16)
if p==0{goto c
}
T=int32(*_u8(a,uint32(j)+20))
q=base.B2i32(T==47)
r=p-q
if uint32(r)<5{goto c
}
k=j+20+q
U= *_i32(a,uint32(k))
V=int32(*_u8(a,uint32(k+4)))
if U^1634234414|(V^114)!=0{goto c
}
if r==5{c=g
goto b
}
s=int32(*_u8(a,uint32(k)+5))
if s==47{c=g
goto b
}
if s==92{c=g
goto b
}
c:t=Fn11434(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=47
*_u16(a,uint32(t))=uint16(X)
*_i32(a,uint32(b)+244)=t
*_i32(a,uint32(b)+248)=1
Y= *_i32(a,uint32(l1)+48)
Z=Fn13812(m,b+244,Y+20,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{goto j
}
k:l= *_i32(a,uint32(l1)+48)
ab= *(*int32)(unsafe.Add(a,_consts[44]))
if ab!=28{goto e
}
ac= *_i32(a,uint32(l)+16)
if uint32(ac)<51{goto e
}
v=20
*_i32(a,uint32(b)+4)=l2+v
*_i32(a,uint32(b))=l+v
ad=Fn13850(m,l3,4096,8777797,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
l:ah= *_i32(a,uint32(b)+244)
Fn11415(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
c= -1
b:m.G0=b+400
return c
a:return 0
m: *_i32(a,uint32(b)+224)=l2+20
aj= *_i32(a,uint32(b)+244)
f=aj+1
*_i32(a,uint32(b)+228)=f
h= -1
w=Fn13850(m,b+252,0,8609615,b+224)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if 4096<=uint32(w){goto n
}
if w==0{goto o
}
aA= *_i32(a,uint32(b)+252)
aB=Fn10881(m,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto p
}
if l0!=0{goto f
}
aL= *_i32(a,uint32(b)+252)
A=0
aM=Fn11238(m,aL,A,b+256,A)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=0{goto f
}
aO= *_i32(a,uint32(l1)+48)
aP= *_i32(a,uint32(b)+252)
*_i32(a,uint32(b)+196)=aP
*_i32(a,uint32(b)+192)=aO+20
aQ=Fn13850(m,l3,4096,8532447,b+192)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(b)+252)
Fn11415(m,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(b)+244)
Fn11415(m,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
c=h
goto b
j:u= *_i32(a,uint32(b)+248)
if 1<uint32(u){goto m
}
goto k
e: *_i32(a,uint32(b)+16)=l+20
af=Fn13850(m,l3,4096,8647382,b+16)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto l
n:x= *_i32(a,uint32(b)+252)
al=0
*_u8(a,uint32(x)+50)=uint8(al)
y= *_i32(a,uint32(l1)+48)
am= *_i32(a,uint32(y)+16)
*_i32(a,uint32(b)+36)=x
*_i32(a,uint32(b)+32)=y+20
if 50<uint32(am){goto q
}
z=8777719
r:an=Fn13850(m,l3,4096,z,b+32)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(b)+252)
Fn11415(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(b)+244)
Fn11415(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
c=h
goto b
q:z=8777797
goto r
o:at= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(b)+48)=at+20
au=Fn13850(m,l3,4096,8647382,b+48)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(b)+252)
Fn11415(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(b)+244)
Fn11415(m,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
c=h
goto b
p:aD= *_i32(a,uint32(l1)+48)
aE= *_i32(a,uint32(b)+252)
*_i32(a,uint32(b)+212)=aE
*_i32(a,uint32(b)+208)=aD+20
aF=Fn13850(m,l3,4096,8523349,b+208)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(b)+252)
Fn11415(m,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(b)+244)
Fn11415(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c=h
goto b
f:B= *_i32(a,uint32(l2)+16)
C= *_i32(a,uint32(b)+252)
D=u-1
n=0
if D==n{d=n
goto g
}
i=D
s:aW=int32(*_u8(a,uint32(i+(f-1))))
if 47!=aW{goto t
}
d=f+i-1
g:if d!=0{goto u
}
aY=0
*_u8(a,uint32(B+C))=uint8(aY)
v:aZ= *_i32(a,uint32(b)+252)
F=0
a0=Fn11238(m,aZ,F,b+256,F)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0!= -1{goto d
}
G= *_i32(a,uint32(b)+252)
a2=int32(*_u8(a,uint32(l1)+122))
if a2&8!=0{goto w
}
be=Fn11237(m,G,511,1,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be!=0{goto d
}
bg= *_i32(a,uint32(l1)+48)
bh= *_i32(a,uint32(b)+252)
*_i32(a,uint32(b)+68)=bh
*_i32(a,uint32(b)+64)=bg+20
bi=Fn13850(m,l3,4096,9584780,b- -64)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(b)+252)
Fn11415(m,bk)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *_i32(a,uint32(b)+244)
Fn11415(m,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
c= -1
goto b
t:E=i-1
if E!=0{i=E
goto s
}
d=n
goto g
u:aX=0
*_u8(a,uint32(B+C+(d-f)+1))=uint8(aX)
goto v
d:H= *_i32(a,uint32(l2)+16)
I= *_i32(a,uint32(b)+252)
if d!=0{goto x
}
bp=47
*_u8(a,uint32(I+H))=uint8(bp)
y:bq= *_i32(a,uint32(b)+244)
Fn11415(m,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
J= *_i32(a,uint32(b)+252)
bs=int32(*_u8(a,uint32(l1)+122))
if bs&8!=0{goto z
}
K=0
e=Fn11241(m,J,9140521,8,K,K)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if e==0{goto A
}
bB=int32(*_u8(a,uint32(l1)+123))
if bB&1!=0{goto B
}
L=l1+88
C:bH= *_i32(a,uint32(L))
if bH==0{goto D
}
E:bJ=Fn5886(m,l1,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ!=0{goto h
}
F: *_i32(a,uint32(b)+240)=0
bL=Fn5897(m,l1,b+240,1)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL!= -1{goto h
}
bN= *_i32(a,uint32(l1)+48)
N=bN+20
O= *_i32(a,uint32(b)+252)
P= *_i32(a,uint32(b)+240)
if P!=0{goto G
}
*_i32(a,uint32(b)+100)=O
*_i32(a,uint32(b)+96)=N
bQ=Fn13850(m,l3,4096,8657535,b+96)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
H:bS= *_i32(a,uint32(b)+252)
Fn11415(m,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU=Fn11207(m,e,3)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
c= -1
goto b
w:a3= *_i32(a,uint32(l1)+16)
a4=Fn11237(m,G,a3&511,1,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4!=0{goto d
}
a6= *_i32(a,uint32(l1)+48)
a7= *_i32(a,uint32(b)+252)
*_i32(a,uint32(b)+180)=a7
*_i32(a,uint32(b)+176)=a6+20
a8=Fn13850(m,l3,4096,9584780,b+176)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(b)+252)
Fn11415(m,ba)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(b)+244)
Fn11415(m,bc)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
c= -1
goto b
x:bo=47
*_u8(a,uint32(I+H+(d-f)+1))=uint8(bo)
goto y
i:c=0
goto b
z:Fn11415(m,J)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto i
A:bv= *_i32(a,uint32(l1)+48)
bw= *_i32(a,uint32(b)+252)
*_i32(a,uint32(b)+84)=bw
*_i32(a,uint32(b)+80)=bv+20
bx=Fn13850(m,l3,4096,9590957,b+80)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *_i32(a,uint32(b)+252)
Fn11415(m,bz)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
c= -1
goto b
h:o= -1
Q=0
bW=Fn5888(m,l1,Q,Q)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW== -1{goto I
}
b6=Fn5886(m,l1,0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *_i32(a,uint32(l1))
b9=Fn11230(m,b6,e,b8,0)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9!=0{goto J
}
cj=Fn11207(m,e,3)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl= *_i32(a,uint32(b)+252)
cm= *_i32(a,uint32(l1)+16)
cn=Fn14107(m,cl,cm&511)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if cn== -1{goto K
}
cv= *_i32(a,uint32(b)+252)
Fn11415(m,cv)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto i
B:bC= *(*int32)(unsafe.Add(a,_consts[45]))
bD= *_i32(a,uint32(l1)+104)
bE= *_i32(a,uint32(bD)+264)
bF= *_i32(a,uint32(bC+bE*12)+8)
bG= *_i32(a,uint32(l1)+116)
L=bF+bG<<4
goto C
D:bI=int32(*_u8(a,uint32(l1)+17))
if bI&240!=0{goto F
}
goto E
G: *_i32(a,uint32(b)+120)=P
*_i32(a,uint32(b)+116)=O
*_i32(a,uint32(b)+112)=N
bO=Fn13850(m,l3,4096,8623989,b+112)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto H
I:bY= *_i32(a,uint32(l1)+48)
bZ= *_i32(a,uint32(b)+252)
*_i32(a,uint32(b)+132)=bZ
*_i32(a,uint32(b)+128)=bY+20
b0=Fn13850(m,l3,4096,8657601,b+128)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2= *_i32(a,uint32(b)+252)
Fn11415(m,b2)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4=Fn11207(m,e,3)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
c=o
goto b
J:cb= *_i32(a,uint32(l1)+48)
cc= *_i32(a,uint32(b)+252)
*_i32(a,uint32(b)+164)=cc
*_i32(a,uint32(b)+160)=cb+20
cd=Fn13850(m,l3,4096,9058799,b+160)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf= *_i32(a,uint32(b)+252)
Fn11415(m,cf)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch=Fn11207(m,e,3)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
c=o
goto b
K:cp= *_i32(a,uint32(l1)+48)
cq= *_i32(a,uint32(b)+252)
*_i32(a,uint32(b)+148)=cq
*_i32(a,uint32(b)+144)=cp+20
cr=Fn13850(m,l3,4096,9058898,b+144)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct= *_i32(a,uint32(b)+252)
Fn11415(m,ct)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
c=o
goto b
}
func Fn7278(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,o,z,ac,A,bI,B,bJ,bK,ad,bL,ae,e,af,ag,C int32
var bM,bN,bO,ah,bP,ai,aj,ak,bQ,al,f,bR,bS,bT,bU,am int32
var bV,j,k,bW,bX,bY,an,bZ,ao,ap,aq,b0,D,p,b1,b2 int32
var b3,ar,b4,as,at,b5,au,av,E,q,b6,b7,b8,aw,b9,ax int32
var ay,az,aA,F,G,r,ca,cb,cc,aB,cd,aC,aD,ce,aE,H int32
var cf,aF,I,s,cg,ch,ci,aG,cj,aH,aI,aJ,ck,aK,aL,J int32
var K,cl,cm,cn,aM,co,aN,aO,cp,cq,aP,aQ,cr,aR,aS,cs int32
var ct,cu,aT,b,t,L,aU,N,cv,O,cw,cx,aV,cy,aW,P int32
var aX,aY,h,cz,cA,cB,cC,aZ,cD,a0,Q,l,cE,cF,cG,a1 int32
var cH,a2,a3,a4,a5,c,cI,cJ,cK,a6,cL,a7,a8,a9,cM,cN int32
var n,cO,cP,ba,R,u,cQ,cR,cS,bb,cT,bc,bd,be,bf,S int32
var v,cU,cV,cW,bg,cX,bh,bi,bj,cY,cZ,c0,bk,T,w,c1 int32
var c2,c3,bl,c4,bm,bn,bo,c5,bp,U,x,c6,c7,c8,bq,c9 int32
var br,bs,bt,i,da,y,V,bu,W,db,X,dc,dd,bv,de,bw int32
var bx,by,bz,df,dg,dh,bA,di,Y,dj,d,bB,bC,Z,aa,dk int32
var ab,dl,dm,bD,dn,bE,bF,bG,bH,do,dp,dq int32
var dr,ds,dt,du,dv int64
var dw float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bJ,bN,bS,bX,b2,b7,cb,ch,cm,cw,cA,cF,cJ,cR,cV,c2
_,_,_=c7,dc,dl
g= *_i32(a,uint32(l2)+12)
o=Fn37997(m,l3)
a=m.M
z= *_i32(a,uint32(l0))
if z!=0{goto f
}
B=o
g:bJ=Fn13743(m,l0,B,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
ad= *_i32(a,uint32(l0))
bL= *_i32(a,uint32(ad)+16)
ae=ad
e=B
af=bL
h:if o!=0{goto i
}
j:ag= *_i32(a,uint32(l0))
*_i32(a,uint32(ag)+16)=e
C=e+11
bM= *_i32(a,uint32(l0)+4)
if uint32(bM)<=uint32(C){goto k
}
ai=e
aj=ag
l:ak=ai+aj
bQ= *(*int32)(unsafe.Add(a,_consts[46]))
*_i32(a,uint32(ak)+27)=bQ
dr= *(*int64)(unsafe.Add(a,_consts[47]))
*_i64(a,uint32(ak)+20)=dr
al= *_i32(a,uint32(l0))
*_i32(a,uint32(al)+16)=C
if g&7!=0{goto m
}
n:aP=int32(*_u8(a,uint32(l2)+8))
if aP==10{goto o
}
aR=l2
aS=aP
p:switch aS&255-2{case 0,1,16:goto q
case 2:goto r
case 3:goto s
case 4:goto t
case 5:goto u
case 6:goto v
case 7:goto w
case 8,9,13,15:goto x
case 10:goto y
case 11:goto z
case 12:goto A
case 14:goto B
case 17:goto C
default:aT=8793884
}
D:b=aT
b:t=Fn37997(m,b)
a=m.M
L= *_i32(a,uint32(l0))
if L!=0{goto E
}
O=t
F:cw=Fn13743(m,l0,O,0)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
aV= *_i32(a,uint32(l0))
cy= *_i32(a,uint32(aV)+16)
aW=aV
P=O
aX=cy
G:if t!=0{goto H
}
I:aY= *_i32(a,uint32(l0))
*_i32(a,uint32(aY)+16)=P
h=P+1
cz= *_i32(a,uint32(l0)+4)
if uint32(cz)<=uint32(h){goto J
}
aZ=aY
K:cD=32
*_u8(a,uint32(aZ+h+19))=uint8(cD)
a0= *_i32(a,uint32(l0))
*_i32(a,uint32(a0)+16)=h
Q= *_i32(a,uint32(l1)+16)
l=Q+h
cE= *_i32(a,uint32(l0)+4)
if uint32(cE)<=uint32(l){goto L
}
a2=h
a3=a0
M:if Q!=0{goto N
}
O:a5= *_i32(a,uint32(l0))
*_i32(a,uint32(a5)+16)=l
c=l+5
cI= *_i32(a,uint32(l0)+4)
if uint32(cI)<=uint32(c){goto P
}
a7=a5
a8=l
Q:a9=a8+a7
cM=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
*_u8(a,uint32(a9)+24)=uint8(cM)
cN= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(a9)+20)=cN
n= *_i32(a,uint32(l0))
*_i32(a,uint32(n)+16)=c
cO=int32(*_u8(a,uint32(l2)+8))
switch cO-2{case 0:goto R
case 1:goto S
default:case 3:goto T
case 4:goto U
case 5:goto V
}
i=Fn13655(m,l2)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
y= *_i32(a,uint32(i)+16)
V= *_i32(a,uint32(l0))
if V!=0{goto W
}
X=y
X:dc=Fn13743(m,l0,X,0)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
bv= *_i32(a,uint32(l0))
de= *_i32(a,uint32(bv)+16)
bw=bv
bx=X
by=de
Y:if y!=0{goto Z
}
aa:df= *_i32(a,uint32(l0))
*_i32(a,uint32(df)+16)=bx
dg=int32(*_u8(a,uint32(i)+4))
if dg&64!=0{goto d
}
dh= *_i32(a,uint32(i))
bA=dh-1
*_i32(a,uint32(i))=bA
if bA!=0{goto d
}
Fn11415(m,i)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
d:Y= *_i32(a,uint32(l0))
if Y==0{goto ab
}
dj= *_i32(a,uint32(Y)+16)
bC=Y
Z=dj
ac:aa=Z+3
dk= *_i32(a,uint32(l0)+4)
if uint32(aa)<uint32(dk){bE=bC
bF=aa
bG=Z
goto ad
}
ab=aa
ae:dl=Fn13743(m,l0,ab,0)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
bD= *_i32(a,uint32(l0))
dn= *_i32(a,uint32(bD)+16)
bE=bD
bF=ab
bG=dn
ad:bH=bE+bG
do=int32(*(*uint8)(unsafe.Add(a,_consts[50])))
*_u8(a,uint32(bH)+22)=uint8(do)
dp=int32(*(*uint16)(unsafe.Add(a,_consts[51])))
*_u16(a,uint32(bH)+20)=uint16(dp)
dq= *_i32(a,uint32(l0))
*_i32(a,uint32(dq)+16)=bF
return
f:ac= *_i32(a,uint32(z)+16)
A=ac+o
bI= *_i32(a,uint32(l0)+4)
if uint32(A)<uint32(bI){ae=z
e=A
af=ac
goto h
}
B=A
goto g
a:return
i:base.MemoryCopy(m,ae+af+20,l3,o)
goto j
k:bN=Fn13743(m,l0,C,0)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
ah= *_i32(a,uint32(l0))
bP= *_i32(a,uint32(ah)+16)
ai=bP
aj=ah
goto l
m:f=e+12
bR= *_i32(a,uint32(l0)+4)
if uint32(bR)<=uint32(f){goto af
}
am=al
ag:bV=60
*_u8(a,uint32(am+f+19))=uint8(bV)
j= *_i32(a,uint32(l0))
*_i32(a,uint32(j)+16)=f
if g&1!=0{goto ah
}
if g&2==0{goto ai
}
av=j
E=f
aj:q=E+13
b6= *_i32(a,uint32(l0)+4)
if uint32(b6)<=uint32(q){goto ak
}
ax=av
ay=E
al:az=ay+ax
dt= *(*int64)(unsafe.Add(a,_consts[52]))
*_i64(a,uint32(az)+25)=dt
du= *(*int64)(unsafe.Add(a,_consts[53]))
*_i64(a,uint32(az)+20)=du
aA= *_i32(a,uint32(l0))
*_i32(a,uint32(aA)+16)=q
F=q
G=aA
am:if g&4==0{H=G
goto e
}
r=F+2
ca= *_i32(a,uint32(l0)+4)
if uint32(ca)<=uint32(r){goto an
}
aC=G
aD=F
ao:ce=8236
*_u16(a,uint32(aD+aC)+20)=uint16(ce)
aE= *_i32(a,uint32(l0))
*_i32(a,uint32(aE)+16)=r
aF=aE
I=r
ap:s=I+10
cg= *_i32(a,uint32(l0)+4)
if uint32(cg)<=uint32(s){goto aq
}
aH=aF
aI=I
ar:aJ=aI+aH
ck=int32(*(*uint16)(unsafe.Add(a,_consts[54])))
*_u16(a,uint32(aJ)+28)=uint16(ck)
dv= *(*int64)(unsafe.Add(a,_consts[55]))
*_i64(a,uint32(aJ)+20)=dv
aK= *_i32(a,uint32(l0))
*_i32(a,uint32(aK)+16)=s
aL=aK
J=s
as:K=J+2
cl= *_i32(a,uint32(l0)+4)
if uint32(cl)<=uint32(K){goto at
}
aN=aL
aO=J
au:cp=8254
*_u16(a,uint32(aO+aN)+20)=uint16(cp)
cq= *_i32(a,uint32(l0))
*_i32(a,uint32(cq)+16)=K
goto n
af:bS=Fn13743(m,l0,f,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *_i32(a,uint32(l0))
am=bU
goto ag
e:cf= *_i32(a,uint32(H)+16)
aL=H
J=cf
goto as
ai:if g&4!=0{aF=j
I=f
goto ap
}
H=j
goto e
ah:k=e+22
bW= *_i32(a,uint32(l0)+4)
if uint32(bW)<=uint32(k){goto av
}
ao=j
ap=f
aw:aq=ap+ao
b0=int32(*(*uint16)(unsafe.Add(a,_consts[56])))
*_u16(a,uint32(aq)+28)=uint16(b0)
ds= *(*int64)(unsafe.Add(a,_consts[57]))
*_i64(a,uint32(aq)+20)=ds
D= *_i32(a,uint32(l0))
*_i32(a,uint32(D)+16)=k
if g&2==0{F=k
G=D
goto am
}
p=e+24
b1= *_i32(a,uint32(l0)+4)
if uint32(b1)<=uint32(p){goto ax
}
as=D
at=k
ay:b5=8236
*_u16(a,uint32(at+as)+20)=uint16(b5)
au= *_i32(a,uint32(l0))
*_i32(a,uint32(au)+16)=p
av=au
E=p
goto aj
av:bX=Fn13743(m,l0,k,0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
an= *_i32(a,uint32(l0))
bZ= *_i32(a,uint32(an)+16)
ao=an
ap=bZ
goto aw
ax:b2=Fn13743(m,l0,p,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
ar= *_i32(a,uint32(l0))
b4= *_i32(a,uint32(ar)+16)
as=ar
at=b4
goto ay
ak:b7=Fn13743(m,l0,q,0)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
aw= *_i32(a,uint32(l0))
b9= *_i32(a,uint32(aw)+16)
ax=aw
ay=b9
goto al
an:cb=Fn13743(m,l0,r,0)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
aB= *_i32(a,uint32(l0))
cd= *_i32(a,uint32(aB)+16)
aC=aB
aD=cd
goto ao
aq:ch=Fn13743(m,l0,s,0)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
aG= *_i32(a,uint32(l0))
cj= *_i32(a,uint32(aG)+16)
aH=aG
aI=cj
goto ar
at:cm=Fn13743(m,l0,K,0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
aM= *_i32(a,uint32(l0))
co= *_i32(a,uint32(aM)+16)
aN=aM
aO=co
goto au
q:aT=8787396
goto D
x:base.Wasm_trap_unreachable()
for{}
C:b=8524527
goto b
B:b=9023364
goto b
A:b=9017202
goto b
u:b=8423666
goto b
z:b=8952703
goto b
y:b=8952984
goto b
w:b=8987399
goto b
t:b=8850815
goto b
s:b=8524692
goto b
r:b=8482294
goto b
v:cs= *_i32(a,uint32(aR))
ct= *_i32(a,uint32(cs)+16)
cu= *_i32(a,uint32(ct)+4)
b=cu+20
goto b
o:aQ= *_i32(a,uint32(l2))
cr=int32(*_u8(a,uint32(aQ)+16))
aR=aQ+8
aS=cr
goto p
E:aU= *_i32(a,uint32(L)+16)
N=aU+t
cv= *_i32(a,uint32(l0)+4)
if uint32(N)<uint32(cv){aW=L
P=N
aX=aU
goto G
}
O=N
goto F
H:base.MemoryCopy(m,aW+aX+20,b,t)
goto I
J:cA=Fn13743(m,l0,h,0)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC= *_i32(a,uint32(l0))
aZ=cC
goto K
L:cF=Fn13743(m,l0,l,0)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
a1= *_i32(a,uint32(l0))
cH= *_i32(a,uint32(a1)+16)
a2=cH
a3=a1
goto M
N:a4=20
base.MemoryCopy(m,a2+a3+a4,l1+a4,Q)
goto O
P:cJ=Fn13743(m,l0,c,0)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
a6= *_i32(a,uint32(l0))
cL= *_i32(a,uint32(a6)+16)
a7=a6
a8=cL
goto Q
c:bB= *_i32(a,uint32(l0))
*_i32(a,uint32(bB)+16)=d
bC=bB
Z=d
goto ac
S:c5= *(*int32)(unsafe.Add(a,_consts[58]))
bp= *_i32(a,uint32(c5)+244)
U= *_i32(a,uint32(bp)+16)
x=U+c
c6= *_i32(a,uint32(l0)+4)
if uint32(c6)<=uint32(x){goto az
}
br=c
bs=n
aA:if U==0{d=x
goto c
}
bt=20
base.MemoryCopy(m,br+bs+bt,bp+bt,U)
d=x
goto c
R:c0= *(*int32)(unsafe.Add(a,_consts[58]))
bk= *_i32(a,uint32(c0)+240)
T= *_i32(a,uint32(bk)+16)
w=T+c
c1= *_i32(a,uint32(l0)+4)
if uint32(c1)<=uint32(w){goto aB
}
bm=c
bn=n
aC:if T==0{d=w
goto c
}
bo=20
base.MemoryCopy(m,bm+bn+bo,bk+bo,T)
d=w
goto c
T:dw= *_f64(a,uint32(l2))
cY= *(*int32)(unsafe.Add(a,_consts[59]))
Fn13746(m,l0,dw,cY,0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto d
U:bf= *_i32(a,uint32(l2))
S= *_i32(a,uint32(bf)+16)
v=S+c
cU= *_i32(a,uint32(l0)+4)
if uint32(cU)<=uint32(v){goto aD
}
bh=c
bi=n
aE:if S==0{d=v
goto c
}
bj=20
base.MemoryCopy(m,bh+bi+bj,bf+bj,S)
d=v
goto c
V:cP= *(*int32)(unsafe.Add(a,_consts[58]))
ba= *_i32(a,uint32(cP)+208)
R= *_i32(a,uint32(ba)+16)
u=R+c
cQ= *_i32(a,uint32(l0)+4)
if uint32(cQ)<=uint32(u){goto aF
}
bc=c
bd=n
aG:if R==0{d=u
goto c
}
be=20
base.MemoryCopy(m,bc+bd+be,ba+be,R)
d=u
goto c
aF:cR=Fn13743(m,l0,u,0)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
bb= *_i32(a,uint32(l0))
cT= *_i32(a,uint32(bb)+16)
bc=cT
bd=bb
goto aG
aD:cV=Fn13743(m,l0,v,0)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
bg= *_i32(a,uint32(l0))
cX= *_i32(a,uint32(bg)+16)
bh=cX
bi=bg
goto aE
aB:c2=Fn13743(m,l0,w,0)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
bl= *_i32(a,uint32(l0))
c4= *_i32(a,uint32(bl)+16)
bm=c4
bn=bl
goto aC
az:c7=Fn13743(m,l0,x,0)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
bq= *_i32(a,uint32(l0))
c9= *_i32(a,uint32(bq)+16)
br=c9
bs=bq
goto aA
W:bu= *_i32(a,uint32(V)+16)
W=bu+y
db= *_i32(a,uint32(l0)+4)
if uint32(W)<uint32(db){bw=V
bx=W
by=bu
goto Y
}
X=W
goto X
Z:bz=20
base.MemoryCopy(m,bw+by+bz,i+bz,y)
goto aa
ab:ab=3
goto ae
}
func Fn7709(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,k,bn,r,S,bo,T,U,bp,bq,d,o,B,br,bs,V int32
var W,bt,X,C,Y,Z,aa,bu,bv,g,D,bw,l,E,ab,ac int32
var ad,bx,by,n,bz,s,F,bA,ae,af,bB,ag,G,bC,bD,ah int32
var t,u,v,H,I,J,K,bE,e,f,h,i,bF,ai,bG,bH int32
var aj,bI,ak,bJ,al,am,w,bK,an,L,p,ao,bL,bM,ap,bN int32
var aq,bO,ar,as,x,bP,at,N,q,bQ,bR,bS,bT,O,au,bU int32
var av,aw,b,bV,bW,bX,ax,ay,bY,bZ,az,b0,b1,b2,b3,aA int32
var aB,b4,b5,aC,b6,b7,b8,b9,aD,aE,ca,cb,aF,cc,cd,ce int32
var cf,aG,aH,cg,ch,aI,ci,cj,ck,cl,aJ,aK,cm,cn,aL,co int32
var cp,cq,cr,aM,aN,cs,ct,aO,cu,cv,cw,cx,aP,aQ,cy,cz int32
var aR,cA,cB,cC,cD,aS,aT,cE,cF,aU,cG,cH,cI,cJ,aV,aW int32
var cK,cL,P,aX,cM,j,cN,aY,aZ,cO,cP,a0,cQ,cR,a1,a2 int32
var cS,cT,a3,cU,cV,a4,a5,cW,cX,a6,cY,cZ,a7,a8,c0,c1 int32
var a9,c2,c3,ba,bb,c4,c5,bc,c6,c7,bd,be,c8,c9,bf,da int32
var db,bg,bh,dc,dd,Q,de,bi,bj,df,dg,dh,di,dj,bk,bl int32
var dk,dl,y,R,dm,bm,dn,do int32
var z,dp,dq,A,dr,ds int64
c=0
k= *_i32(a,uint32(l0)+28)
if uint32(k-8)<=4294967289{goto q
}
r=l0+48
S=int32(*_u8(a,uint32(l0)+56))
if S!=6{goto r
}
bq= *_i32(a,uint32(r))
d=c
o=bq
d:B=l0- -64
br=int32(*_u8(a,uint32(l0)+72))
if br==6{goto s
}
V=2
W=Fn11520(m,B,V)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if W!=0{X=W
goto h
}
t=B
u=V
v=4
e:H=t
I=u
J=v
K=9
i:Fn11503(m,K,I,0,J,H)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
return
b:if o==0{goto t
}
O=o
au=c
u:bU= *_i32(a,uint32(O)+16)
if bU==0{goto c
}
av=au
aw=O+20
v:b=l0+16
bV= *_i32(a,uint32(b))
bW= *(*int32)(unsafe.Add(a,_consts[60]))
bX= *_i32(a,uint32(bW)+24)
ax=bV+bX<<4
ay=ax+32
bY=int32(*_u8(a,uint32(ax+40)))
if bY==10{goto w
}
az=ay
x:Fn13803(m,az)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(b))
b2= *(*int32)(unsafe.Add(a,_consts[60]))
b3= *_i32(a,uint32(b2)+24)
aA=b1+b3<<4
aB=aA+48
b4=int32(*_u8(a,uint32(aA+56)))
if b4==10{goto y
}
aC=aB
z:Fn13803(m,aC)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7= *_i32(a,uint32(b))
b8= *(*int32)(unsafe.Add(a,_consts[60]))
b9= *_i32(a,uint32(b8)+24)
aD=b7+b9<<4
aE=aD- -64
ca=int32(*_u8(a,uint32(aD+72)))
if ca==10{goto A
}
aF=aE
B:Fn13803(m,aF)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd= *_i32(a,uint32(b))
ce= *(*int32)(unsafe.Add(a,_consts[60]))
cf= *_i32(a,uint32(ce)+24)
aG=cd+cf<<4
aH=aG+80
cg=int32(*_u8(a,uint32(aG+88)))
if cg==10{goto C
}
aI=aH
D:Fn13803(m,aI)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj= *_i32(a,uint32(b))
ck= *(*int32)(unsafe.Add(a,_consts[60]))
cl= *_i32(a,uint32(ck)+24)
aJ=cj+cl<<4
aK=aJ+96
cm=int32(*_u8(a,uint32(aJ+104)))
if cm==10{goto E
}
aL=aK
F:Fn13803(m,aL)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp= *_i32(a,uint32(b))
cq= *(*int32)(unsafe.Add(a,_consts[60]))
cr= *_i32(a,uint32(cq)+24)
aM=cp+cr<<4
aN=aM+112
cs=int32(*_u8(a,uint32(aM+120)))
if cs==10{goto G
}
aO=aN
H:Fn13803(m,aO)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *_i32(a,uint32(b))
cw= *(*int32)(unsafe.Add(a,_consts[60]))
cx= *_i32(a,uint32(cw)+24)
aP=cv+cx<<4
aQ=aP+128
cy=int32(*_u8(a,uint32(aP+136)))
if cy==10{goto I
}
aR=aQ
J:Fn13803(m,aR)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB= *_i32(a,uint32(b))
cC= *(*int32)(unsafe.Add(a,_consts[60]))
cD= *_i32(a,uint32(cC)+24)
aS=cB+cD<<4
aT=aS+144
cE=int32(*_u8(a,uint32(aS+152)))
if cE==10{goto K
}
aU=aT
L:Fn13803(m,aU)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH= *_i32(a,uint32(b))
cI= *(*int32)(unsafe.Add(a,_consts[60]))
cJ= *_i32(a,uint32(cI)+24)
aV=cH+cJ<<4
aW=aV+32
cK=int32(*_u8(a,uint32(aV+40)))
if cK==10{goto M
}
P=aW
N:aX= *(*int32)(unsafe.Add(a,_consts[61]))
*_i32(a,uint32(P))=aX
*_i32(a,uint32(P)+8)=6
cM= *_i32(a,uint32(b))
j= *(*int32)(unsafe.Add(a,_consts[60]))
cN= *_i32(a,uint32(j)+24)
aY=cM+cN<<4
aZ=aY+48
cO=int32(*_u8(a,uint32(aY+56)))
if cO==10{goto O
}
a0=aZ
P: *_i32(a,uint32(a0)+8)=1
cQ= *_i32(a,uint32(b))
cR= *_i32(a,uint32(j)+24)
a1=cQ+cR<<4
a2=a1- -64
cS=int32(*_u8(a,uint32(a1+72)))
if cS==10{goto Q
}
a3=a2
R: *_i32(a,uint32(a3)+8)=1
cU= *_i32(a,uint32(b))
cV= *_i32(a,uint32(j)+24)
a4=cU+cV<<4
a5=a4+80
cW=int32(*_u8(a,uint32(a4+88)))
if cW==10{goto S
}
a6=a5
T: *_i32(a,uint32(a6)+8)=1
cY= *_i32(a,uint32(b))
cZ= *_i32(a,uint32(j)+24)
a7=cY+cZ<<4
a8=a7+96
c0=int32(*_u8(a,uint32(a7+104)))
if c0==10{goto U
}
a9=a8
V: *_i32(a,uint32(a9)+8)=1
c2= *_i32(a,uint32(b))
c3= *_i32(a,uint32(j)+24)
ba=c2+c3<<4
bb=ba+112
c4=int32(*_u8(a,uint32(ba+120)))
if c4==10{goto W
}
bc=bb
X: *_i32(a,uint32(bc)+8)=1
c6= *_i32(a,uint32(b))
c7= *_i32(a,uint32(j)+24)
bd=c6+c7<<4
be=bd+128
c8=int32(*_u8(a,uint32(bd+136)))
if c8==10{goto Y
}
bf=be
Z: *_i32(a,uint32(bf)+8)=1
da= *_i32(a,uint32(b))
db= *_i32(a,uint32(j)+24)
bg=da+db<<4
bh=bg+144
dc=int32(*_u8(a,uint32(bg+152)))
if dc==10{goto aa
}
Q=bh
ab: *_i32(a,uint32(Q)+8)=6
*_i32(a,uint32(Q))=aX
if f!=0{goto ac
}
bj=0
ad:df= *(*int32)(unsafe.Add(a,_consts[62]))
Fn7710(m,b,av,aw,X+20,h,i,bj,df)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if e==0{goto j
}
dh= *_i32(a,uint32(b))
di= *(*int32)(unsafe.Add(a,_consts[60]))
dj= *_i32(a,uint32(di)+24)
bk=dh+dj<<4
bl=bk+128
dk=int32(*_u8(a,uint32(bk+136)))
if dk==10{goto ae
}
y=bl
af:R= *_i32(a,uint32(e))
dm= *_i32(a,uint32(e)+4)
bm= *_i32(a,uint32(e)+8)
*_i32(a,uint32(y)+8)=bm
*_i32(a,uint32(y)+4)=dm
*_i32(a,uint32(y))=R
if bm&65280==0{goto j
}
dn= *_i32(a,uint32(R))
*_i32(a,uint32(R))=dn+1
j:return
q:Fn11502(m,2,7)
a=m.M
bn=m.ExcPending
if bn==0{H=0
I=c
J=c
K=1
goto i
}
a:return
r:switch S-1{case 0:d=c
o=c
goto d
default:case 6:goto ag
}
T=1
U=Fn11520(m,r,T)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if U!=0{d=c
o=U
goto d
}
t=r
u=T
v=27
goto e
ag:bo= *_i32(a,uint32(r))
d=bo
o=c
goto d
h:if k==2{e=c
f=0
h=c
i=c
goto b
}
C=l0+80
Y=int32(*_u8(a,uint32(l0)+88))
if Y!=6{goto ah
}
bv= *_i32(a,uint32(C))
g=bv
k:if uint32(k)<4{goto ai
}
D=0
bw=int32(*_u8(a,uint32(l0)+104))
if bw!=1{goto aj
}
l=D
ak:if k==4{goto al
}
E=l0+112
ab=int32(*_u8(a,uint32(l0)+120))
if ab!=6{goto am
}
by= *_i32(a,uint32(E))
n=by
l:if uint32(k)<6{goto an
}
bz=int32(*_u8(a,uint32(l0)+136))
if bz!=1{goto ao
}
s=0
ap:if k!=7{e=s
f=n
h=g
i=l
goto b
}
F=l0+144
bA=int32(*_u8(a,uint32(l0)+152))
if bA!=6{goto aq
}
ag= *_i32(a,uint32(F))
if ag==0{e=s
f=n
h=g
i=l
goto b
}
G=ag
ar:bC= *_i32(a,uint32(G)+16)
bD=Fn37997(m,G+20)
a=m.M
if bC==bD{e=s
f=n
h=g
i=l
goto b
}
ah=7
as:t=F
u=ah
v=16
goto e
s:bs= *_i32(a,uint32(B))
X=bs
goto h
ah:if Y==1{g=c
goto k
}
Z=3
aa=Fn11520(m,C,Z)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if aa!=0{g=aa
goto k
}
t=C
u=Z
v=5
goto e
ai:e=c
f=0
h=g
i=c
goto b
aj:l=l0+96
goto ak
al:e=c
f=D
h=g
i=l
goto b
am:if ab==1{n=D
goto l
}
ac=5
ad=Fn11520(m,E,ac)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if ad!=0{n=ad
goto l
}
H=E
I=5
J=ac
K=9
goto i
an:e=0
f=n
h=g
i=l
goto b
ao:s=l0+128
goto ap
aq:ae=7
af=Fn11520(m,F,ae)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if af!=0{G=af
goto ar
}
ah=ae
goto as
c:Fn11511(m,1,8984213,0)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
return
t:if d==0{goto at
}
bF= *_i32(a,uint32(d)+24)
if bF!=2{goto c
}
z=0
ai=0
bG=int32(*_u8(a,uint32(d)+8))
if bG&4!=0{goto au
}
ak= *_i32(a,uint32(d)+16)
bJ= *_i32(a,uint32(d)+12)
al= *_i32(a,uint32(ak+(bJ|base.I32_wrap_i64(z))<<2))
if al== -1{L=ai
goto f
}
am=al
av:w=am+ak
dq= *_i64(a,uint32(w)+16)
if dq!=z{goto m
}
bK= *_i32(a,uint32(w)+24)
if bK!=0{goto m
}
p=w
n:A=1
ao=0
bL=int32(*_u8(a,uint32(d)+8))
if bL&4!=0{goto aw
}
aq= *_i32(a,uint32(d)+16)
bO= *_i32(a,uint32(d)+12)
ar= *_i32(a,uint32(aq+(bO|base.I32_wrap_i64(A))<<2))
if ar== -1{N=ao
goto g
}
as=ar
ax:x=as+aq
ds= *_i64(a,uint32(x)+16)
if ds!=A{goto o
}
bP= *_i32(a,uint32(x)+24)
if bP!=0{goto o
}
q=x
p:if p==0{goto c
}
if q==0{goto c
}
bQ=int32(*_u8(a,uint32(p)+8))
if bQ!=6{goto c
}
bR=int32(*_u8(a,uint32(q)+8))
if bR!=6{goto c
}
bS= *_i32(a,uint32(p))
bT= *_i32(a,uint32(q))
O=bT
au=bS+20
goto u
at:av=c
aw=0
goto v
f:p=L
goto n
au:dp=int64(*_u32(a,uint32(d)+20))
if uint64(z)<uint64(dp){goto ay
}
az:p=0
goto n
ay:bH= *_i32(a,uint32(d)+16)
aj=bH+base.I32_wrap_i64(z)<<4
bI=int32(*_u8(a,uint32(aj)+8))
if bI!=0{L=aj
goto f
}
goto az
aA:L=ai
goto f
m:an= *_i32(a,uint32(w)+12)
if an!= -1{am=an
goto av
}
goto aA
g:q=N
goto p
aw:dr=int64(*_u32(a,uint32(d)+20))
if uint64(A)<uint64(dr){goto aB
}
aC:q=0
goto p
aB:bM= *_i32(a,uint32(d)+16)
ap=bM+base.I32_wrap_i64(A)<<4
bN=int32(*_u8(a,uint32(ap)+8))
if bN!=0{N=ap
goto g
}
goto aC
aD:N=ao
goto g
o:at= *_i32(a,uint32(x)+12)
if at!= -1{as=at
goto ax
}
goto aD
w:bZ= *_i32(a,uint32(ay))
az=bZ+8
goto x
y:b5= *_i32(a,uint32(aB))
aC=b5+8
goto z
A:cb= *_i32(a,uint32(aE))
aF=cb+8
goto B
C:ch= *_i32(a,uint32(aH))
aI=ch+8
goto D
E:cn= *_i32(a,uint32(aK))
aL=cn+8
goto F
G:ct= *_i32(a,uint32(aN))
aO=ct+8
goto H
I:cz= *_i32(a,uint32(aQ))
aR=cz+8
goto J
K:cF= *_i32(a,uint32(aT))
aU=cF+8
goto L
M:cL= *_i32(a,uint32(aW))
P=cL+8
goto N
O:cP= *_i32(a,uint32(aZ))
a0=cP+8
goto P
Q:cT= *_i32(a,uint32(a2))
a3=cT+8
goto R
S:cX= *_i32(a,uint32(a5))
a6=cX+8
goto T
U:c1= *_i32(a,uint32(a8))
a9=c1+8
goto V
W:c5= *_i32(a,uint32(bb))
bc=c5+8
goto X
Y:c9= *_i32(a,uint32(be))
bf=c9+8
goto Z
aa:dd= *_i32(a,uint32(bh))
Q=dd+8
goto ab
ac:de= *_i32(a,uint32(f)+16)
if de!=0{goto aE
}
bi=0
aF:bj=bi
goto ad
aE:bi=f
goto aF
ae:dl= *_i32(a,uint32(bl))
y=dl+8
goto af
}
func Fn8350(m*base.Module,l0 int32,l1 int32){a:=m.M
var aB,aC,aD,b,aE,D,aF,aG,u,n,g,o,aH,aI,aJ,aK int32
var E,aL,aM,aN,aO,aP,F,G,aQ,h,v,H,I,c,aR,aS int32
var aT,aU,aV,aW,aX,J,aY,aZ,a0,a1,a2,K,L,N,O,P int32
var a3,a4,p,a5,a6,Q,a7,a8,a9,w,ba,bb,R,x,bc,bd int32
var S,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,T,U,bp,bq int32
var br,bs,bt,bu,bv,V,bw,bx,i,by,bz,bA,W,X,bB,bC int32
var bD,bE,bF,Y,Z,aa,bG,bH,j,bI,bJ,ab,bK,bL,bM,bN int32
var ac,bO,bP,q,bQ,bR,bS,y,bT,bU,ad,bV,bW,bX,bY,bZ int32
var b0,b1,b2,b3,b4,e,f,b5,ae,b6,z,A,af,ag,ah,r int32
var ai,s,aj,b7,b8,b9,ca,ak,al,am,an,cb,ao,cc,cd,ce int32
var B,cf,cg,ch,ap,aq,ci,cj,ar,d,ck,cl,cm,as,at,cn int32
var au,co,av,cp,cq,k,cr,aw,cs,ct,cu,cv,cw,cx,C,ax int32
var ay,cy,cz,l,cA,az,cB,cC,cD,cE,cF,aA,cG,t,cH,cI int32
var cJ,cK,cL,cM int32
var cN,cO int64
_,_,_=bc,bT,b9
aB=m.G0
aC=m.G4
if aB-aC<65536{goto r
}
aD=m.G0
b=aD-48
m.G0=b
aE= *_i32(a,uint32(l0))
if aE==0{goto s
}
aG= *(*int32)(unsafe.Add(a,_consts[2]))
if aG!=0{goto b
}
c:u= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l0)+4)
g=u+n*40
o= *_i32(a,uint32(g))
aH= *_i32(a,uint32(g)+28)
switch aH{case 0:goto t
case 1:N=n
O=u
goto f
case 2:goto u
case 3:goto v
case 4:h=o
v=n
H=u
goto g
default:C=o
ax=n
}
w:if ax<=0{goto b
}
ay= *_i32(a,uint32(l0)+44)
if ay==0{goto h
}
cy= *_i32(a,uint32(l1))
cz= *_i32(a,uint32(l0)+52)
l=0
Fn12023(m,ay,cy,cz,l,l,l,l,l)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
az= *(*int32)(unsafe.Add(a,_consts[2]))
if az==0{goto h
}
cB=int32(*_u8(a,uint32(l0)+12))
if cB&16==0{goto b
}
cC= *_i32(a,uint32(az)+16)
if cC==28091176{goto b
}
cD= *(*int32)(unsafe.Add(a,_consts[2]))
cE= *_i32(a,uint32(cD)+16)
if cE==28091552{goto b
}
Fn11968(m)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
h:aA= *_i32(a,uint32(l0)+4)
if aA<=0{goto i
}
cG= *_i32(a,uint32(l0))
t=cG+aA*40
cH= *_i32(a,uint32(t))
if cH!=C{goto i
}
cO= *_i64(a,uint32(t)+8)
cI= *_i32(a,uint32(t)+16)
*_i32(a,uint32(b)+8)=cI
*_i64(a,uint32(b))=cO
*_i32(a,uint32(t)+16)=0
Fn13803(m,b)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
Fn13460(m,C)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
cL= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=cL-1
i:cM= *(*int32)(unsafe.Add(a,_consts[2]))
if cM==0{goto c
}
b:m.G0=b+48
return
r:base.Wasm_trap_unreachable()
for{}
s:D=0
Fn13876(m,D,9057933,D)
a=m.M
aF=m.ExcPending
if aF==0{goto b
}
a:return
x:cx= *_i32(a,uint32(l0)+4)
C=h
ax=cx
goto w
v:ac= *_i32(a,uint32(l0)+36)
if ac!=0{goto y
}
bR= *_i32(a,uint32(g)+8)
bS= *_i32(a,uint32(g)+24)
y=0
bT=Fn13433(m,bR,bS,g+36,8761118,11,b+16,y,y,y)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
z:ad= *(*int32)(unsafe.Add(a,_consts[2]))
if ad!=0{goto A
}
b3=int32(*_u8(a,uint32(b)+24))
if b3!=8{goto j
}
b4= *_i32(a,uint32(b)+16)
e= *_i32(a,uint32(b4)+16)
if e==0{goto j
}
f= *(*int32)(unsafe.Add(a,_consts[63]))
if e==f{goto k
}
b5=int32(*_u8(a,uint32(f)+16))
if b5&1!=0{goto B
}
ah=e
C:r= *_i32(a,uint32(ah)+8)
ai=base.B2i32(r==f)
if r==f{s=ai
goto d
}
if r!=0{ah=r
goto C
}
s=ai
d:aj=s
D:if aj!=0{goto k
}
j:Fn13803(m,b+16)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *(*int32)(unsafe.Add(a,_consts[64]))
b9=Fn11970(m,b8,8641690,0)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto b
u:Y= *_i32(a,uint32(l0)+8)
Z= *_i32(a,uint32(l0)+48)
if Z!=0{goto E
}
ab=Y
F:if ab!=1{goto l
}
bK= *_i32(a,uint32(l0))
bL= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bK+bL*40)+28)=3
goto b
m:S= *(*int32)(unsafe.Add(a,_consts[2]))
if S!=0{goto G
}
H:bl=int32(*_u8(a,uint32(b)+40))
if bl==0{goto e
}
bm=Fn13668(m,b+32)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn13803(m,b+32)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bm==0{goto e
}
T= *_i32(a,uint32(l0)+16)
if T!= -1{goto I
}
J:bp= *_i32(a,uint32(l0)+8)
switch bp{case 0,2:goto K
case 1:goto L
default:}
e:V= *_i32(a,uint32(l0)+48)
if V!=0{goto M
}
N:bz= *_i32(a,uint32(l0))
bA= *_i32(a,uint32(l0)+4)
W=0
*_i32(a,uint32(bz+bA*40)+28)=W
X= *(*int32)(unsafe.Add(a,_consts[2]))
if X==W{goto b
}
bB=int32(*_u8(a,uint32(l0)+12))
if bB&16==0{goto b
}
bC= *_i32(a,uint32(X)+16)
if bC==28091176{goto b
}
bD= *(*int32)(unsafe.Add(a,_consts[2]))
bE= *_i32(a,uint32(bD)+16)
if bE==28091552{goto b
}
Fn11968(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto b
O:w=O+N*40
ba= *_i32(a,uint32(w)+8)
bb= *_i32(a,uint32(w)+24)
R=32
x=0
bc=Fn13433(m,ba,bb,w+R,8761134,11,b+R,x,x,x)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto m
P:a6= *_i32(a,uint32(c))
Q=a6-1
*_i32(a,uint32(c))=Q
if Q==0{goto Q
}
a8= *_i32(a,uint32(c)+4)
if a8&-1008!=0{goto b
}
Fn13207(m,c)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto b
f:P= *_i32(a,uint32(l0)+32)
if P==0{goto O
}
a3= *_i32(a,uint32(l1))
a4= *_i32(a,uint32(l0)+52)
p=0
Fn12023(m,P,a3,a4,b+32,p,p,p,p)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto m
g:I=v*40
c= *_i32(a,uint32(H+I)+8)
aR= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aR+1
aS= *_i32(a,uint32(h)+64)
aT= *_i32(a,uint32(aS)+4)
aU=m.T0[aT].(func(*base.Module,int32)int32)(m,h)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(l0)+4)
if aW!=v{goto P
}
aX= *_i32(a,uint32(c))
J=aX-1
*_i32(a,uint32(c))=J
aY= *_i32(a,uint32(l0))
aZ= *_i32(a,uint32(aY+I))
if J==0{goto R
}
a1= *_i32(a,uint32(c)+4)
if a1&-1008!=0{goto n
}
Fn13207(m,c)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
n:if h!=aZ{goto b
}
if aU== -1{goto x
}
K= *_i32(a,uint32(l0))
L= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(K+L*40)+28)=1
N=L
O=K
goto f
t:aI= *_i32(a,uint32(o)+64)
aJ= *_i32(a,uint32(aI)+16)
m.T0[aJ].(func(*base.Module,int32))(m,o)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[2]))
if E!=0{goto S
}
T:F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(l0)+4)
aQ= *_i32(a,uint32(F+G*40))
h=aQ
v=G
H=F
goto g
S:aL=int32(*_u8(a,uint32(l0)+12))
if aL&16==0{goto b
}
aM= *_i32(a,uint32(E)+16)
if aM==28091176{goto b
}
aN= *(*int32)(unsafe.Add(a,_consts[2]))
aO= *_i32(a,uint32(aN)+16)
if aO==28091552{goto b
}
Fn11968(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto T
R:Fn13596(m,c)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto n
Q:Fn13596(m,c)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto b
G:be=int32(*_u8(a,uint32(l0)+12))
if be&16==0{goto o
}
bf= *_i32(a,uint32(S)+16)
if bf==28091176{goto o
}
bg= *(*int32)(unsafe.Add(a,_consts[2]))
bh= *_i32(a,uint32(bg)+16)
if base.B2i32(bh==28091552)==0{goto U
}
o:bi= *_i32(a,uint32(l0))
bj= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bi+bj*40)+28)=0
goto b
U:Fn11968(m)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto H
V:bu= *_i32(a,uint32(l0)+8)
if bu!=0{goto e
}
bv= *_i32(a,uint32(l0))
*_i32(a,uint32(bv+U*40)+28)=0
goto c
I:U= *_i32(a,uint32(l0)+4)
if T<=U{goto V
}
goto J
L:bs= *_i32(a,uint32(l0))
bt= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bs+bt*40)+28)=2
goto c
K:bq= *_i32(a,uint32(l0))
br= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bq+br*40)+28)=3
goto c
M:bw= *_i32(a,uint32(l1))
bx= *_i32(a,uint32(l0)+52)
i=0
Fn12023(m,V,bw,bx,i,i,i,i,i)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto N
l:bM= *_i32(a,uint32(l0))
bN= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bM+bN*40)+28)=0
goto b
E:aa=1
if uint32(aa)<uint32(Y-aa){goto l
}
bG= *_i32(a,uint32(l1))
bH= *_i32(a,uint32(l0)+52)
j=0
Fn12023(m,Z,bG,bH,j,j,j,j,j)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(l0)+8)
ab=bJ
goto F
y:bO= *_i32(a,uint32(l1))
bP= *_i32(a,uint32(l0)+52)
q=0
Fn12023(m,ac,bO,bP,b+16,q,q,q,q)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto z
A:bV=int32(*_u8(a,uint32(l0)+12))
if bV&16==0{goto b
}
bW= *_i32(a,uint32(ad)+16)
if bW==28091176{goto b
}
bX= *(*int32)(unsafe.Add(a,_consts[2]))
bY= *_i32(a,uint32(bX)+16)
if bY==28091552{goto b
}
Fn11968(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn13803(m,b+16)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(l0))
b2= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b1+b2*40)+28)=0
goto c
k:ak= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ak+1
al= *_i32(a,uint32(l0))
am=ak*40
an=2
cb= *_i32(a,uint32(l0)+8)
if cb==an{goto W
}
ao=0
X: *_i32(a,uint32(al+am)+28)=ao
cc=Fn11463(m,al,am+80)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*_i32(a,uint32(l0))=cc
ce= *_i32(a,uint32(e)+296)
B=m.T0[ce].(func(*base.Module,int32,int32,int32)int32)(m,e,b+16,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cN= *_i64(a,uint32(b)+16)
cg= *_i32(a,uint32(l0))
ch= *_i32(a,uint32(l0)+4)
ap=40
aq=cg+ch*ap
ci= *_i32(a,uint32(b)+24)
*_i32(a,uint32(aq)+16)=ci
*_i64(a,uint32(aq)+8)=cN
cj= *_i32(a,uint32(l0))
ar= *_i32(a,uint32(l0)+4)
d=cj+ar*ap
*_i32(a,uint32(d)+28)=4
*_i32(a,uint32(d)+24)=e
*_i32(a,uint32(d))=B
if ar<=0{goto p
}
ck= *_i32(a,uint32(d-16))
if ck!=0{goto p
}
cl= *_i32(a,uint32(d-8))
*_i32(a,uint32(d)+32)=cl
cm= *_i32(a,uint32(d-4))
at=cm
Y: *_i32(a,uint32(d)+36)=at
cn= *_i32(a,uint32(B)+64)
au= *_i32(a,uint32(cn)+20)
if au!=0{goto Z
}
q:av= *_i32(a,uint32(l0)+40)
if av==0{goto c
}
cp= *_i32(a,uint32(l1))
cq= *_i32(a,uint32(l0)+52)
k=0
Fn12023(m,av,cp,cq,k,k,k,k,k)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
aw= *(*int32)(unsafe.Add(a,_consts[2]))
if aw==0{goto c
}
cs=int32(*_u8(a,uint32(l0)+12))
if cs&16==0{goto b
}
ct= *_i32(a,uint32(aw)+16)
if ct==28091176{goto b
}
cu= *(*int32)(unsafe.Add(a,_consts[2]))
cv= *_i32(a,uint32(cu)+16)
if cv==28091552{goto b
}
Fn11968(m)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto c
B:ae= *_i32(a,uint32(e)+312)
if ae==0{goto aa
}
b6= *_i32(a,uint32(e)+328)
z=b6
A=ae-1
ab:af= *_i32(a,uint32(z))
ag=base.B2i32(af==f)
if af==f{s=ag
goto d
}
if A!=0{z=z+4
A=A-1
goto ab
}
s=ag
goto d
aa:aj=0
goto D
W:ao=an
goto X
p:as=0
*_i32(a,uint32(d)+32)=as
at=as
goto Y
Z:m.T0[au].(func(*base.Module,int32))(m,B)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto q
goto q
}
func Fn8646(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,bN,b,h,ao,bO,bP,ap,O,bQ,l,bR,aq,ar,bS,as int32
var at,bT,bU,bV,au,c,bW,o,bX,t,P,bY,av,aw,bZ,ax int32
var ay,b0,b1,b2,az,d,b3,aA,aB,b4,b5,y,aC,aD,aE,aF int32
var aG,u,Q,b6,aH,aI,b7,aJ,aK,b8,b9,ca,aL,e,cb,aM int32
var cc,aN,cd,i,D,aO,aP,aQ,E,aR,z,ce,cf,cg,aS,ch int32
var aT,aU,ci,aV,aW,cj,ck,cl,aX,f,cm,R,aY,S,aZ,cn int32
var co,A,a0,a1,a2,cp,cq,j,F,T,cr,U,V,W,a3,a4 int32
var a5,X,a6,Y,G,B,cs,ct,a7,cu,cv,cw,a8,cx,a9,p int32
var q,ba,bb,cy,cz,bc,cA,Z,cB,bd,cC,r,aa,cD,be,bf int32
var cE,bg,bh,cF,cG,cH,bi,g,cI,cJ,bj,cK,bk,cL,cM,bl int32
var cN,ab,ac,bm,cO,cP,C,bn,bo,v,cQ,cR,cS,cT,cU,bp int32
var cV,cW,cX,cY,bq,br,cZ,c0,c1,c2,ad,bs,c3,bt,bu,k int32
var H,bv,c4,c5,bw,I,bx,by,bz,bA,c6,c7,w,n,ae,c8 int32
var bB,af,bC,J,K,bD,c9,da,bE,ag,bF,ah,ai,bG,db,dc int32
var dd,de,s,df,x,aj,dg,ak,dh,bH,di,al,am,dj,dk,bI int32
var dl,bJ,dm int32
var bK,dn,L,do,bL,bM,dp,dq,an,dr int64
_,_,_=cR,cX,dp
N=0
bN=m.G0
b=bN-160
m.G0=b
h= *_i32(a,uint32(l0)+28)
if h==N{goto v
}
bP=int32(*_u8(a,uint32(l0)+27))
if bP&8==0{goto w
}
ap=10
x:O=0
Fn11503(m,ap,h,O,O,O)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
b:m.G0=b+160
return
w:l=l0+48
bR=int32(*_u8(a,uint32(l0)+56))
if bR!=7{goto y
}
o= *_i32(a,uint32(l))
bX= *_i32(a,uint32(o)+24)
switch bX{case 0:goto z
case 1:goto A
default:}
if h!=1{goto B
}
C:cK= *_i32(a,uint32(l0)+52)
bk= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+8)=bk
*_i32(a,uint32(l1)+4)=cK
*_i32(a,uint32(l1))=o
if bk&65280==0{goto b
}
cL= *_i32(a,uint32(o))
*_i32(a,uint32(o))=cL+1
goto b
v:ao=1
Fn11502(m,ao,-1)
a=m.M
bO=m.ExcPending
if bO==0{ap=ao
goto x
}
a:return
y:aq=int32(*_u8(a,uint32(l)+8))
if aq==10{goto D
}
as=l
at=aq
E:switch at&255-2{case 0:goto F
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
default:au=8793884
}
U:c=au
c: *_i32(a,uint32(b)+80)=c
Fn11510(m,1,8752040,b+80)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto b
S:au=8787396
goto U
G:c=8879606
goto c
F:c=8905609
goto c
N:base.Wasm_trap_unreachable()
for{}
T:c=8524527
goto c
R:c=9023364
goto c
Q:c=9017202
goto c
K:c=8423666
goto c
P:c=8952703
goto c
O:c=8952984
goto c
M:c=8987399
goto c
J:c=8850815
goto c
I:c=8524692
goto c
H:c=8482294
goto c
L:bT= *_i32(a,uint32(as))
bU= *_i32(a,uint32(bT)+16)
bV= *_i32(a,uint32(bU)+4)
c=bV+20
goto c
D:ar= *_i32(a,uint32(l))
bS=int32(*_u8(a,uint32(ar)+16))
as=ar+8
at=bS
goto E
A:aB= *_i32(a,uint32(o)+20)
if aB!=0{goto V
}
W:if h!=1{goto X
}
Y: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
z:if h!=1{goto Z
}
aa: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
Z:t=l0- -64
P=1
ab:bY=int32(*_u8(a,uint32(t+8)))
if bY!=7{goto ac
}
aA=P+1
if h!=aA{t=t+16
P=aA
goto ab
}
goto aa
ac:av=int32(*_u8(a,uint32(t)+8))
if av==10{goto ad
}
ax=t
ay=av
ae:switch ay&255-2{case 0:goto af
case 1:goto ag
case 2:goto ah
case 3:goto ai
case 4:goto aj
case 5:goto ak
case 6:goto al
case 7:goto am
case 8,9,13,15:goto an
case 10:goto ao
case 11:goto ap
case 12:goto aq
case 14:goto ar
case 16:goto as
case 17:goto at
default:az=8793884
}
au:d=az
d: *_i32(a,uint32(b)+32)=d
Fn11510(m,P+1,8752040,b+32)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto b
as:az=8787396
goto au
ag:d=8879606
goto d
af:d=8905609
goto d
an:base.Wasm_trap_unreachable()
for{}
at:d=8524527
goto d
ar:d=9023364
goto d
aq:d=9017202
goto d
ak:d=8423666
goto d
ap:d=8952703
goto d
ao:d=8952984
goto d
am:d=8987399
goto d
aj:d=8850815
goto d
ai:d=8524692
goto d
ah:d=8482294
goto d
al:b0= *_i32(a,uint32(ax))
b1= *_i32(a,uint32(b0)+16)
b2= *_i32(a,uint32(b1)+4)
d=b2+20
goto d
ad:aw= *_i32(a,uint32(t))
bZ=int32(*_u8(a,uint32(aw)+16))
ax=aw+8
ay=bZ
goto ae
o:aO=1
if h!=aO{goto av
}
bb=aO
aw:if i==0{goto l
}
cy=int32(*_u8(a,uint32(i)+4))
if cy&64!=0{goto l
}
cz= *_i32(a,uint32(i))
bc=cz-1
*_i32(a,uint32(i))=bc
if bc!=0{goto l
}
Fn11415(m,i)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
l:if bb==0{goto ax
}
Z= *_i32(a,uint32(l0)+48)
cB= *_i32(a,uint32(l0)+52)
bd= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+8)=bd
*_i32(a,uint32(l1)+4)=cB
*_i32(a,uint32(l1))=Z
if bd&65280==0{goto b
}
cC= *_i32(a,uint32(Z))
*_i32(a,uint32(Z))=cC+1
goto b
ay:aN=Fn13655(m,y)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
i=aN
D=aN
goto o
az:cc= *_i32(a,uint32(y))
i=N
D=cc
goto o
V:b4= *_i32(a,uint32(o)+8)
b5= *_i32(a,uint32(o)+16)
y=b5
aC=aB
aA:aD=int32(*_u8(a,uint32(y+8)))
if aD==6{goto az
}
if aD!=0{goto ay
}
aE=aC-1
if aE!=0{y=y+(32-b4<<2&16)
aC=aE
goto aA
}
goto W
X:aF=2
if uint32(h)<=uint32(aF){goto aB
}
aG=h
aC:u=l0- -64
Q=1
aD:b6=int32(*_u8(a,uint32(u+8)))
if b6!=7{goto aE
}
aM=Q+1
if aG!=aM{u=u+16
Q=aM
goto aD
}
goto Y
aB:aG=aF
goto aC
aE:aH=int32(*_u8(a,uint32(u)+8))
if aH==10{goto aF
}
aJ=u
aK=aH
aG:switch aK&255-2{case 0:goto aH
case 1:goto aI
case 2:goto aJ
case 3:goto aK
case 4:goto aL
case 5:goto aM
case 6:goto aN
case 7:goto aO
case 8,9,13,15:goto aP
case 10:goto aQ
case 11:goto aR
case 12:goto aS
case 14:goto aT
case 16:goto aU
case 17:goto aV
default:aL=8793884
}
aW:e=aL
e: *_i32(a,uint32(b)+48)=e
Fn11510(m,Q+1,8752040,b+48)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto b
aU:aL=8787396
goto aW
aI:e=8879606
goto e
aH:e=8905609
goto e
aP:base.Wasm_trap_unreachable()
for{}
aV:e=8524527
goto e
aT:e=9023364
goto e
aS:e=9017202
goto e
aM:e=8423666
goto e
aR:e=8952703
goto e
aQ:e=8952984
goto e
aO:e=8987399
goto e
aL:e=8850815
goto e
aK:e=8524692
goto e
aJ:e=8482294
goto e
aN:b8= *_i32(a,uint32(aJ))
b9= *_i32(a,uint32(b8)+16)
ca= *_i32(a,uint32(b9)+4)
e=ca+20
goto e
aF:aI= *_i32(a,uint32(u))
b7=int32(*_u8(a,uint32(aI)+16))
aJ=aI+8
aK=b7
goto aG
av:aP=2
if uint32(h)<=uint32(aP){goto aX
}
aQ=h
aY:E=1
aR=N
aZ:z=l+E<<4
ce=int32(*_u8(a,uint32(z)+8))
if ce!=7{goto a0
}
if aR!=0{goto a1
}
R=0
aY=1
S= *_i32(a,uint32(z))
aZ= *_i32(a,uint32(S)+20)
if aZ==R{p=aY
q=R
goto h
}
cn= *_i32(a,uint32(S)+8)
co= *_i32(a,uint32(S)+16)
A=co
a0=aZ
a2:a1=int32(*_u8(a,uint32(A+8)))
if a1!=6{goto a3
}
cq= *_i32(a,uint32(A))
j=0
F=cq
a4:if D!=F{goto a5
}
a6:G=1
B=0
if j==B{p=B
q=G
goto h
}
cs=int32(*_u8(a,uint32(j)+4))
if cs&64!=0{p=B
q=G
goto h
}
ct= *_i32(a,uint32(j))
a7=ct-1
*_i32(a,uint32(j))=a7
if a7!=0{p=B
q=G
goto h
}
Fn11415(m,j)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
p=B
q=G
h:ba=E+1
if ba!=aQ{E=ba
aR=q
goto aZ
}
bb=p
goto aw
aX:aQ=aP
goto aY
a0:if i==0{goto m
}
cf=int32(*_u8(a,uint32(i)+4))
if cf&64!=0{goto m
}
cg= *_i32(a,uint32(i))
aS=cg-1
*_i32(a,uint32(i))=aS
if aS!=0{goto m
}
Fn11415(m,i)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
m:aT=int32(*_u8(a,uint32(z)+8))
if aT==10{goto a7
}
aV=z
aW=aT
a8:switch aW&255-2{case 0:goto a9
case 1:goto ba
case 2:goto bb
case 3:goto bc
case 4:goto bd
case 5:goto be
case 6:goto bf
case 7:goto bg
case 8,9,13,15:goto bh
case 10:goto bi
case 11:goto bj
case 12:goto bk
case 14:goto bl
case 16:goto bm
case 17:goto bn
default:aX=8793884
}
bo:f=aX
f: *_i32(a,uint32(b)+64)=f
Fn11510(m,E+1,8752040,b- -64)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto b
bm:aX=8787396
goto bo
ba:f=8879606
goto f
a9:f=8905609
goto f
bh:base.Wasm_trap_unreachable()
for{}
bn:f=8524527
goto f
bl:f=9023364
goto f
bk:f=9017202
goto f
be:f=8423666
goto f
bj:f=8952703
goto f
bi:f=8952984
goto f
bg:f=8987399
goto f
bd:f=8850815
goto f
bc:f=8524692
goto f
bb:f=8482294
goto f
bf:cj= *_i32(a,uint32(aV))
ck= *_i32(a,uint32(cj)+16)
cl= *_i32(a,uint32(ck)+4)
f=cl+20
goto f
a7:aU= *_i32(a,uint32(z))
ci=int32(*_u8(a,uint32(aU)+16))
aV=aU+8
aW=ci
goto a8
a1:p=0
q=1
goto h
bp:p=aY
q=R
goto h
i:a9=a0-1
if a9!=0{A=A+(32-cn<<2&16)
a0=a9
goto a2
}
goto bp
p:if j==0{goto i
}
cv=int32(*_u8(a,uint32(j)+4))
if cv&64!=0{goto i
}
cw= *_i32(a,uint32(j))
a8=cw-1
*_i32(a,uint32(j))=a8
if a8!=0{goto i
}
Fn11415(m,j)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto i
a3:if a1==0{goto i
}
a2=Fn13655(m,A)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
j=a2
F=a2
goto a4
a5:T= *_i32(a,uint32(D)+16)
cr= *_i32(a,uint32(F)+16)
if T!=cr{goto p
}
U=0
if T==U{Y=U
goto q
}
V=D+20
W=F+20
a3=T
bq:a4=int32(*_u8(a,uint32(V)))
a5=int32(*_u8(a,uint32(W)))
if a4==a5{goto br
}
Y=a4-a5
q:if Y!=0{goto p
}
goto a6
br:X=1
a6=a3-X
if a6!=0{V=V+X
W=W+X
a3=a6
goto bq
}
Y=U
goto q
ax: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
bs:if 33554432<=uint64(L){goto bt
}
*_i32(a,uint32(b)+96)=1
bl=0
Fn13253(m,b+104,base.I32_wrap_i64(L),bl,bl)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
ab=1
bu:ac= *_i32(a,uint32(l+ab<<4))
bm= *_i32(a,uint32(ac)+20)
if bm!=0{goto bv
}
bw:br=ab+1
if br!=h{ab=br
goto bu
}
cZ= *_i32(a,uint32(l))
c0= *_i32(a,uint32(cZ)+24)
c1=Fn13257(m,c0)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=c1
ad= *_i32(a,uint32(l))
bs= *_i32(a,uint32(ad)+20)
if bs!=0{goto bx
}
by:Fn13313(m,b+104)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
goto b
B:r=l0- -64
aa=1
bK=0
bz:cD=int32(*_u8(a,uint32(r+8)))
if cD!=7{goto bA
}
cJ= *_i32(a,uint32(r))
dn=int64(*_u32(a,uint32(cJ)+24))
L=bK+dn
bj=aa+1
if h!=bj{r=r+16
aa=bj
bK=L
goto bz
}
if L!=0{goto bs
}
goto C
bA:be=int32(*_u8(a,uint32(r)+8))
if be==10{goto bB
}
bg=r
bh=be
bC:switch bh&255-2{case 0:goto bD
case 1:goto bE
case 2:goto bF
case 3:goto bG
case 4:goto bH
case 5:goto bI
case 6:goto bJ
case 7:goto bK
case 8,9,13,15:goto bL
case 10:goto bM
case 11:goto bN
case 12:goto bO
case 14:goto bP
case 16:goto bQ
case 17:goto bR
default:bi=8793884
}
bS:g=bi
g: *_i32(a,uint32(b)+16)=g
Fn11510(m,aa+1,8752040,b+16)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto b
bQ:bi=8787396
goto bS
bE:g=8879606
goto g
bD:g=8905609
goto g
bL:base.Wasm_trap_unreachable()
for{}
bR:g=8524527
goto g
bP:g=9023364
goto g
bO:g=9017202
goto g
bI:g=8423666
goto g
bN:g=8952703
goto g
bM:g=8952984
goto g
bK:g=8987399
goto g
bH:g=8850815
goto g
bG:g=8524692
goto g
bF:g=8482294
goto g
bJ:cF= *_i32(a,uint32(bg))
cG= *_i32(a,uint32(cF)+16)
cH= *_i32(a,uint32(cG)+4)
g=cH+20
goto g
bB:bf= *_i32(a,uint32(r))
cE=int32(*_u8(a,uint32(bf)+16))
bg=bf+8
bh=cE
goto bC
bt: *_i32(a,uint32(b))=33554432
Fn13876(m,0,8445622,b)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto b
bv:cO= *_i32(a,uint32(ac)+8)
cP= *_i32(a,uint32(ac)+16)
C=cP
bn=bm
bT:bo=int32(*_u8(a,uint32(C+8)))
if bo!=6{goto bU
}
cW= *_i32(a,uint32(C))
cX=Fn13284(m,b+104,cW,b+88)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
j:bq=bn-1
if bq!=0{C=C+(32-cO<<2&16)
bn=bq
goto bT
}
goto bw
bU:if bo==0{goto j
}
v=Fn13655(m,C)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR=Fn13284(m,b+104,v,b+88)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if v==0{goto j
}
cT=int32(*_u8(a,uint32(v)+4))
if cT&64!=0{goto j
}
cU= *_i32(a,uint32(v))
bp=cU-1
*_i32(a,uint32(v))=bp
if bp!=0{goto j
}
Fn11415(m,v)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
goto j
bx:c3= *_i32(a,uint32(ad)+16)
bt=0
bu=bs
k=c3
H=bt
bv=bt
bV:c4=int32(*_u8(a,uint32(ad)+8))
if c4&4!=0{goto bW
}
c5= *_i32(a,uint32(k)+24)
do= *_i64(a,uint32(k)+16)
bw=H
bL=do
I=c5
bx=k+32
bX:by=b+104
bz=int32(*_u8(a,uint32(k)+8))
if bz!=6{goto bY
}
c7= *_i32(a,uint32(k))
w=0
n=c7
bZ:bM= *_i64(a,uint32(n)+8)
if bM==0{goto b0
}
an=bM
b1:ae= *_i32(a,uint32(by)+16)
c8= *_i32(a,uint32(by)+12)
bB= *_i32(a,uint32(ae+(c8|base.I32_wrap_i64(an))<<2))
if bB== -1{goto b2
}
af=bB+ae
bC= *_i32(a,uint32(af)+24)
if bC==n{ah=af
goto r
}
J=af
K=bC
b3:dr= *_i64(a,uint32(J)+16)
if dr!=an{goto n
}
if K==0{goto n
}
bD= *_i32(a,uint32(K)+16)
c9= *_i32(a,uint32(n)+16)
if bD!=c9{goto n
}
da=Fn37983(m,K+20,n+20,bD)
a=m.M
if da==0{ah=J
goto r
}
n:bE= *_i32(a,uint32(J)+12)
if bE== -1{goto b4
}
ag=bE+ae
bF= *_i32(a,uint32(ag)+24)
if bF!=n{J=ag
K=bF
goto b3
}
ah=ag
r:ai=ah
s:if ai==0{goto b5
}
b6:if w==0{goto k
}
dj=int32(*_u8(a,uint32(w)+4))
if dj&64!=0{goto k
}
dk= *_i32(a,uint32(w))
bI=dk-1
*_i32(a,uint32(w))=bI
if bI!=0{goto k
}
Fn11415(m,w)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
k:bJ=bu-1
if bJ!=0{bu=bJ
k=bx
H=bw
bv=I
goto bV
}
goto by
bW:bw=H+1
bL=base.I64_extend_i32_u(H)
I=bv
bx=k+16
goto bX
bY:if bz==0{goto k
}
bA=Fn13655(m,k)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
w=bA
n=bA
goto bZ
b0:dp=Fn13772(m,n)
a=m.M
dq= *_i64(a,uint32(n)+8)
an=dq
goto b1
b2:ai=0
goto s
b4:ai=0
goto s
b5:bG= *_i32(a,uint32(l1))
if I!=0{goto b7
}
dd=Fn13300(m,bG,bL,k)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
s=dd
b8:df=int32(*_u8(a,uint32(s)+9))
if df==0{goto t
}
x= *_i32(a,uint32(s))
aj= *_i32(a,uint32(x))
dg=int32(*_u8(a,uint32(s)+8))
if dg!=10{goto b9
}
if aj!=1{goto ca
}
ak= *_i32(a,uint32(x)+8)
dh= *_i32(a,uint32(x)+12)
bH= *_i32(a,uint32(x)+16)
*_i32(a,uint32(s)+8)=bH
*_i32(a,uint32(s)+4)=dh
*_i32(a,uint32(s))=ak
if bH&65280==0{goto t
}
di= *_i32(a,uint32(ak))
al=di
am=ak
u: *_i32(a,uint32(am))=al+1
t:goto b6
b7:db=Fn13285(m,bG,I,k)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
s=db
goto b8
b9:al=aj
am=x
goto u
ca:al=aj
am=x
goto u
}
func Fn8927(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,a2,b,ae,a3,a4,af,a5,t,a6,a7,i,a8,u,v,w int32
var x,ag,ah,a9,ba,bb,ai,bc,y,aj,ak,al,am,bd,z,an int32
var be,bf,e,bg,bh,A,bi,ao,ap,B,C,aq,bj,ar,bk,as int32
var D,at,E,k,bl,bm,bn,bo,l,c,bp,bq,br,bs,bt,j int32
var bu,n,bv,bw,bx,by,bz,bA,bB,bC,au,bD,F,bE,av,bF int32
var aw,bG,bH,ax,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT int32
var ay,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,G,b5,b6,b7 int32
var b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,az,aA,H int32
var o,aB,I,p,g,aC,aD,J,cl,K,cm,aE,aF,cn,aG,L int32
var aH,aI,N,co,O,P,Q,R,aJ,aK,cp,cq,cr,cs,aL,ct int32
var cu,cv,cw,cx,cy,cz,cA,cB,cC,aM,cD,q,cE,S,r,aN int32
var T,s,h,aO,aP,U,cF,V,cG,aQ,aR,cH,aS,W,aT,aU int32
var X,cI,Y,Z,aa,ab,aV,aW,cJ,cK,aX,cL,cM,cN,ac,cO int32
var cP,aY,cQ,cR,ad,cS,cT,cU,cV,f int32
var aZ,a0,a1 int64
_,_,_,_,_,_,_,_,_=bG,bS,ca,cd,cf,ch,cr,cM,cU
d=0
a2=m.G0
b=a2-640
m.G0=b
ae=8688881
if l3==d{i=d
goto d
}
a3= *_i32(a,uint32(l3)+8)
a4=Fn37997(m,ae)
a=m.M
af=Fn13251(m,a3,ae,a4)
a=m.M
if af==0{i=d
goto d
}
a5= *_i32(a,uint32(af))
t=Fn13251(m,a5,8547686,16)
a=m.M
if t==0{i=d
goto d
}
a6=int32(*_u8(a,uint32(t)+8))
switch a6-1{case 0:i=d
goto d
default:u=d
case 5:goto z
}
A:if u==0{goto B
}
bf=Fn37997(m,l1)
a=m.M
e=Fn9588(m,u,l1,bf)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if e==0{f=d
goto c
}
bh= *_i32(a,uint32(e)+24)
if bh==0{goto C
}
A= *_i32(a,uint32(e))
if A==0{k=d
goto l
}
bi= *_i32(a,uint32(A)+16)
if bi!=4{k=d
goto l
}
ao=A+20
ap=8559527
if ao==ap{goto D
}
B=ao
C=ap
aq=4
E:bj=int32(*_u8(a,uint32(B)))
ar=int32(*_u8(a,uint32(bj)+uint32(_consts[65])))
bk=int32(*_u8(a,uint32(C)))
as=int32(*_u8(a,uint32(bk)+uint32(_consts[65])))
if ar==as{goto F
}
E=ar-as
m:k=base.B2i32(E==0)
l:aZ= *_i64(a,uint32(e)+16)
if aZ==0{goto G
}
a1=aZ
H:bl= *_i32(a,uint32(e)+12)
*_i64(a,uint32(b)+104)=a1
*_i32(a,uint32(b)+96)=bl
bm=Fn13850(m,b+124,0,9010855,b+96)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *_i32(a,uint32(b)+124)
l=0
c=Fn11253(m,bo,bm,8,2,l,l,l3,l,l)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(b)+124)
Fn11415(m,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if c!=0{goto I
}
J:Fn9589(m,e)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
f=d
c:m.G0=b+640
return f
d:a8=Fn9587(m,i)
a=m.M
u=a8
goto A
z:a7= *_i32(a,uint32(t))
i=a7
goto d
B:v=0
w= *(*int32)(unsafe.Add(a,_consts[3]))
if w==v{z=v
goto n
}
x= *_i32(a,uint32(w)+12)
ag=int32(*_u8(a,uint32(x)))
if ag==1{am=x
goto o
}
ah= *_i32(a,uint32(w))
a9=int32(*_u8(a,uint32(ah)+24))
if a9&252==204{goto K
}
y=x
aj=ag
L:switch aj-1{case 0:am=y
goto o
case 1:goto M
default:z=v
}
n:an=z
N: *_i32(a,uint32(b))=an
Fn13880(m,8714730,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
f=d
goto c
o:bd= *_i32(a,uint32(am)+8)
z=bd+20
goto n
M:ak= *_i32(a,uint32(y)+8)
if ak!=0{goto O
}
al=8749315
P:an=al
goto N
K:ba= *(*int32)(unsafe.Add(a,_consts[4]))
bb= *_i32(a,uint32(ah)+16)
ai= *_i32(a,uint32(ba+bb<<2))
bc=int32(*_u8(a,uint32(ai)))
y=ai
aj=bc
goto L
O:al=ak+20
goto P
a:return 0
C:if l5==0{f=d
goto c
}
*_i32(a,uint32(l5))=e
f=d
goto c
D:E=0
goto m
Q:E=0
goto m
F:D=1
at=aq-D
if at!=0{B=B+D
C=C+D
aq=at
goto E
}
goto Q
G:a0=21
*_i64(a,uint32(e)+16)=a0
a1=a0
goto H
b:Fn9589(m,e)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU=Fn11207(m,c,3)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
f=0
goto c
p:H= *_i32(a,uint32(e)+4)
if H!=0{goto R
}
cr=Fn11217(m,c,9834547,16)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
S:aL=0
*_u8(a,uint32(b)+128)=uint8(aL)
ct=Fn11221(m,c,b+128,511,aL)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if ct==0{goto b
}
T:cv=int32(*_u8(a,uint32(b)+128))
if 9<uint32((cv-48)&255){goto g
}
cw=int32(*_u8(a,uint32(b)+129))
if 9<uint32((cw-48)&255){goto g
}
cx=int32(*_u8(a,uint32(b)+130))
if 9<uint32((cx-48)&255){goto g
}
cy=int32(*_u8(a,uint32(b)+131))
if cy==32{goto U
}
g:cz=Fn11221(m,c,b+128,511,0)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if cz!=0{goto T
}
goto b
V:cd=Fn11217(m,c,9836138,8)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf=Fn8929(m,c,b+128)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch=Fn11217(m,c,9835794,8)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj=Fn8929(m,c,b+128)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
az=G
aA=base.B2i32(G!=0)|base.B2i32(uint32(cj-200)<100)
goto p
I:Fn11242(m,c,l3)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if l3==0{goto q
}
bt= *_i32(a,uint32(l3))
if bt==0{goto q
}
j=0
Fn11210(m,l3,2,j,j,j,j,j)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
q:n=0
*_u8(a,uint32(b)+128)=uint8(n)
bv=Fn11221(m,c,b+128,511,n)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv==0{F=n
goto r
}
W:bx=int32(*_u8(a,uint32(b)+128))
if 9<uint32((bx-48)&255){goto h
}
by=int32(*_u8(a,uint32(b)+129))
if 9<uint32((by-48)&255){goto h
}
bz=int32(*_u8(a,uint32(b)+130))
if 9<uint32((bz-48)&255){goto h
}
bA=int32(*_u8(a,uint32(b)+131))
if bA==32{goto X
}
h:bB=Fn11221(m,c,b+128,511,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB!=0{goto W
}
F=n
r:if l3==0{goto b
}
bE= *_i32(a,uint32(l3))
if bE==0{goto b
}
av=0
Fn11210(m,l3,9,2,b+128,F,av,av)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto b
Y:aw=0
if k==aw{az=d
aA=aw
goto p
}
bG=Fn11217(m,c,9835783,10)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
ax=0
*_u8(a,uint32(b)+128)=uint8(ax)
bI=Fn11221(m,c,b+128,511,ax)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI==0{goto s
}
Z:bK=int32(*_u8(a,uint32(b)+128))
if 9<uint32((bK-48)&255){goto i
}
bL=int32(*_u8(a,uint32(b)+129))
if 9<uint32((bL-48)&255){goto i
}
bM=int32(*_u8(a,uint32(b)+130))
if 9<uint32((bM-48)&255){goto i
}
bN=int32(*_u8(a,uint32(b)+131))
if bN==32{goto aa
}
i:bO=Fn11221(m,c,b+128,511,0)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO!=0{goto Z
}
s:bS=Fn11217(m,c,9835819,10)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
ay=0
*_u8(a,uint32(b)+128)=uint8(ay)
bU=Fn11221(m,c,b+128,511,ay)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bU==0{goto t
}
ab:bW=int32(*_u8(a,uint32(b)+128))
if 9<uint32((bW-48)&255){goto j
}
bX=int32(*_u8(a,uint32(b)+129))
if 9<uint32((bX-48)&255){goto j
}
bY=int32(*_u8(a,uint32(b)+130))
if 9<uint32((bY-48)&255){goto j
}
bZ=int32(*_u8(a,uint32(b)+131))
if bZ==32{goto ac
}
j:b0=Fn11221(m,c,b+128,511,0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if b0!=0{goto ab
}
t:Fn11194(m,l0,l3,l2,56,9480418,0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto b
X:au=Fn37981(m,b+128,0,10)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if 4294967195<uint32(au-300){goto Y
}
F=au
goto r
u:b5=Fn11254(m,c,57,0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if 0<=b5{goto ad
}
ae:Fn11194(m,l0,l3,l2,56,8972281,0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca=Fn11207(m,c,3)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto J
aa:bQ=Fn37981(m,b+128,0,10)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ==234{G=d
goto u
}
goto s
ac:b2=Fn37981(m,b+128,0,10)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2==334{G=c
goto u
}
goto t
ad:b7=Fn11255(m,c,1)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if 0<=b7{goto V
}
goto ae
R:o=H+20
aB= *_i32(a,uint32(H)+16)
if aB!=0{goto af
}
N=o
ag:co=0
*_u8(a,uint32(N))=uint8(co)
O=N-o
P= *_i32(a,uint32(e)+4)
*_i32(a,uint32(P)+16)=O
if O==0{goto v
}
Q=P+20
R=Q
ah:aJ=int32(*_u8(a,uint32(R)))
if base.B2i32(aJ==127)|base.B2i32(uint32(aJ)<32)==0{goto ai
}
*_i32(a,uint32(b)+80)=Q
Fn11194(m,l0,l3,l2,66,8615851,b+80)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto b
af:I=aB
p=o
g=o
aj:aC=int32(*_u8(a,uint32(g)))
aD=I-1
if uint32(aD)<2{goto e
}
if aC!=37{goto e
}
J=int32(*_u8(a,uint32(g)+1))
cl=Fn37837(m,J)
a=m.M
if cl==0{goto e
}
K=int32(*_u8(a,uint32(g)+2))
cm=Fn37837(m,K)
a=m.M
if cm==0{goto e
}
aE=6
aF=9
cn=int32(uint32(K)>>(uint(aE)%32))*aF+(K&15|(int32(uint32(J)>>(uint(aE)%32))*aF+J)<<4)
*_u8(a,uint32(p))=uint8(cn)
aG=g+2
L=I-3
ak:aH=1
aI=p+aH
if L!=0{I=L
p=aI
g=aG+aH
goto aj
}
N=aI
goto ag
e: *_u8(a,uint32(p))=uint8(aC)
aG=g
L=aD
goto ak
v: *_i32(a,uint32(b)+64)=P
Fn11224(m,c,9835690,b- -64)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto S
ai:aK=R+1
if uint32(aK)<uint32(Q+O){R=aK
goto ah
}
goto v
U:cB=Fn37981(m,b+128,0,10)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
aM=cB-300
if uint32(aM)<=99{goto al
}
if uint32(aM)<4294967196{goto b
}
k:if l6!=0{goto am
}
an:if l7!=0{goto ao
}
ap:if l4!=0{goto aq
}
ar:if l5!=0{goto as
}
at:f=c
goto c
al:if l3==0{goto w
}
cD= *_i32(a,uint32(l3))
if cD==0{goto w
}
q=0
Fn11210(m,l3,3,q,b+128,q,q,q)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
w:S= *_i32(a,uint32(e)+8)
if S!=0{goto au
}
aX= *(*int32)(unsafe.Add(a,_consts[66]))
if aX!=0{goto av
}
cM=Fn11217(m,c,9834530,16)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
x:ac=Fn8929(m,c,b+128)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if uint32(ac-300)<=4294967195{goto aw
}
if l3==0{goto k
}
cR= *_i32(a,uint32(l3))
if cR==0{goto k
}
ad=0
Fn11210(m,l3,10,ad,b+128,ac,ad,ad)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto k
au:r=S+20
aN= *_i32(a,uint32(S)+16)
if aN!=0{goto ax
}
X=r
ay:cI=0
*_u8(a,uint32(X))=uint8(cI)
Y=X-r
Z= *_i32(a,uint32(e)+8)
*_i32(a,uint32(Z)+16)=Y
if Y==0{goto y
}
aa=Z+20
ab=aa
az:aV=int32(*_u8(a,uint32(ab)))
if base.B2i32(aV==127)|base.B2i32(uint32(aV)<32)==0{goto aA
}
*_i32(a,uint32(b)+48)=aa
Fn11194(m,l0,l3,l2,66,8618845,b+48)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto b
ax:T=aN
s=r
h=r
aB:aO=int32(*_u8(a,uint32(h)))
aP=T-1
if uint32(aP)<2{goto f
}
if aO!=37{goto f
}
U=int32(*_u8(a,uint32(h)+1))
cF=Fn37837(m,U)
a=m.M
if cF==0{goto f
}
V=int32(*_u8(a,uint32(h)+2))
cG=Fn37837(m,V)
a=m.M
if cG==0{goto f
}
aQ=6
aR=9
cH=int32(uint32(V)>>(uint(aQ)%32))*aR+(V&15|(int32(uint32(U)>>(uint(aQ)%32))*aR+U)<<4)
*_u8(a,uint32(s))=uint8(cH)
aS=h+2
W=T-3
aC:aT=1
aU=s+aT
if W!=0{T=W
s=aU
h=aS+aT
goto aB
}
X=aU
goto ay
f: *_u8(a,uint32(s))=uint8(aO)
aS=h
W=aP
goto aC
y: *_i32(a,uint32(b)+32)=Z
Fn11224(m,c,9835668,b+32)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto x
aA:aW=ab+1
if uint32(aW)<uint32(aa+Y){ab=aW
goto az
}
goto y
av: *_i32(a,uint32(b)+16)=aX
Fn11224(m,c,9835668,b+16)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
goto x
aw:if l3==0{goto b
}
cP= *_i32(a,uint32(l3))
if cP==0{goto b
}
aY=0
Fn11210(m,l3,10,2,b+128,ac,aY,aY)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto b
am: *_i32(a,uint32(l6))=k
goto an
ao: *_i32(a,uint32(l7))=aA
goto ap
aq: *_i32(a,uint32(l4))=az
goto ar
as: *_i32(a,uint32(l5))=e
goto at
}
func Fn9657(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,S,aY,T,aZ,y,U,V,W,a0,X,Y,Z,aa,a1,ab int32
var ac,a2,a3,i,a4,b,z,ad,q,j,ae,A,c,B,af,ag int32
var ah,ai,a5,k,aj,ak,al,a6,a7,a8,a9,ba,bb,bc,bd,be int32
var bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,am,br,bs,bt int32
var bu,bv,g,C,d,bw,D,an,h,r,ao,E,ap,s,aq,F int32
var ar,t,G,as,u,H,at,v,au,av,aw,ax,ay,I,w,az int32
var J,aA,K,aB,aC,e,aD,bx,L,by,aE,bz,aF,aG,bA,aH int32
var bB,bC,aI,aJ,aK,N,bD,x,O,bE,bF,l,bG,bH,bI,bJ int32
var bK,bL,bM,bN,aL,bO,bP,bQ,n,aM,aN,bR,bS,P,aO,aP int32
var bT,aQ,bU,bV,bW,o,aR,aS,aT,bX,aU,bY,bZ,b0,b1,b2 int32
var b3,Q,b4,aV,b5,b6,b7,b8,p,aW,b9,ca,R,cb,aX,cc int32
_,_,_,_,_=a8,bo,bG,bK,bU
f=0
S=1
aY= *_i32(a,uint32(l0)+28)
if aY!=S{goto p
}
y=l0+48
U=int32(*_u8(a,uint32(l0)+56))
if U==6{goto q
}
V=1
if U==V{goto f
}
W=Fn11520(m,y,1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if W!=0{i=W
goto g
}
X=y
Y=9
Z=V
aa=5
r:Fn11503(m,Y,Z,0,aa,X)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
return
d:return
h:R= *_i32(a,uint32(l0)+16)
cb= *_i32(a,uint32(l0)+20)
aX= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=aX
*_i32(a,uint32(l1)+4)=cb
*_i32(a,uint32(l1))=R
if aX&65280==0{goto d
}
cc= *_i32(a,uint32(R))
*_i32(a,uint32(R))=cc+1
goto d
g:a4=m.G0
b=a4-96
m.G0=b
z= *_i32(a,uint32(i)+16)
if z==0{p=f
goto b
}
ad=i+20
q=ad+z
j=ad
s:ae=int32(*_u8(a,uint32(j)))
if 13<uint32(ae){c=j
goto i
}
if int32(1)<<(uint(ae)%32)&9728==0{c=j
goto i
}
A=j+1
if uint32(A)<uint32(q){j=A
goto s
}
c=A
i:if uint32(c)<uint32(q){goto t
}
bv=int32(*_u8(a,uint32(c)))
if bv!=91{p=f
goto b
}
g=q
e:C=g-c
d=Fn11462(m,C+1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
D=0
if uint32(g)<=uint32(c){e=D
goto j
}
an=C&3
if uint32(c-g)<=4294967292{goto u
}
ax=c
ay=D
v:I=ax
w=ay
az=an
w:J=int32(*_u8(a,uint32(I)))
if int32(1)<<(uint(J)%32)&9728!=0{goto x
}
aA=0
y:if aA==0{goto z
}
K=w
A:aB=1
aC=az-aB
if aC!=0{I=I+aB
w=K
az=aC
goto w
}
e=K
j:aD=0
*_u8(a,uint32(e+d))=uint8(aD)
bx=m.G0
L=bx-32
m.G0=L
if e==aD{goto B
}
by=int32(*_u8(a,uint32(d)))
if by!=91{x=d
O=e
goto k
}
aE=d+e-1
bz=int32(*_u8(a,uint32(aE)))
if bz!=93{goto C
}
x=d+1
O=e-2
k:bE=Fn4370(m,28081424,x,x+O,b- -64)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
l=bE
c:if L!=28081412{goto l
}
bG=28081432
bH= *(*int32)(unsafe.Add(a,_consts[67]))
bI=Fn3784(m,bH)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[67]))=bI
bK=28081436
bL= *(*int32)(unsafe.Add(a,_consts[68]))
bM=Fn4337(m,bL,1)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[68]))=bM
aL= *(*int32)(unsafe.Add(a,_consts[69]))
if aL==0{goto l
}
bO=Fn4330(m,aL)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[69]))=bO
l:m.G0=L+32
Fn11415(m,d)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if l==0{p=f
goto b
}
n= *(*int32)(unsafe.Add(a,_consts[67]))
if n==0{goto m
}
aM= *_i32(a,uint32(n)+8)
if aM==0{goto D
}
aN=aM-1
*_i32(a,uint32(n)+8)=aN
bR= *_i32(a,uint32(n))
bS= *_i32(a,uint32(n)+12)
P=bR+bS*aN
E:if P==0{goto m
}
aO= *_i32(a,uint32(P)+8)
aP=Fn13254(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*_i32(a,uint32(b)+88)=775
*_i32(a,uint32(b)+80)=aP
aQ=0
*_i32(a,uint32(b)+48)=aQ
if aO!=29{goto F
}
o=aQ
G: *_i32(a,uint32(b)+16)=8455570
if o!=0{goto H
}
aR=9844351
I: *_i32(a,uint32(b)+20)=aR
if o!=0{goto J
}
aS=9844351
K: *_i32(a,uint32(b)+24)=aS
if o!=0{goto L
}
aT=9844351
M: *_i32(a,uint32(b)+28)=aT
bX= *(*int32)(unsafe.Add(a,_consts[70]))
aU=Fn11991(m,bX,0,8605818,b+16)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *_i32(a,uint32(aU)+16)
Fn11631(m,bZ,aU,8551057,6,b+80)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
Fn13803(m,b+80)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
n:p= -1
b:m.G0=b+96
if p== -1{goto d
}
aW= *_i32(a,uint32(l0)+16)
b9= *_i32(a,uint32(aW)+16)
Fn11636(m,b9,aW,8455570,4,i)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto h
f:ac= *_i32(a,uint32(l0)+16)
a2= *_i32(a,uint32(ac)+16)
Fn11632(m,a2,ac,8455570,4)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto h
q:ab= *_i32(a,uint32(y))
if ab!=0{i=ab
goto g
}
goto f
p:T=1
Fn11502(m,T,T)
a=m.M
aZ=m.ExcPending
if aZ==0{X=f
Y=S
Z=f
aa=0
goto r
}
a:return
t:B=0
N:af=int32(*_u8(a,uint32(c+B)))
ag=af-35
if int32(1)<<(uint(ag)%32)&268439553!=0{goto O
}
ah=0
P:if ah!=0{goto o
}
if af==92{goto o
}
ai=B+1
if i+z-c+20!=ai{B=ai
goto N
}
a5=int32(*_u8(a,uint32(c)))
if a5!=91{p=f
goto b
}
k=q
Q:aj=int32(*_u8(a,uint32(k)))
if 13<uint32(aj){g=k
goto e
}
if int32(1)<<(uint(aj)%32)&9728==0{g=k
goto e
}
ak=k-1
if uint32(c)<uint32(ak){k=ak
goto Q
}
g=c
goto e
o:al=Fn13254(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=al
a7= *(*int32)(unsafe.Add(a,_consts[71]))
a8=Fn11547(m,b+80,a7)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *(*int32)(unsafe.Add(a,_consts[71]))
bb= *_i32(a,uint32(b)+80)
Fn11637(m,ba,bb,8450068,7,9844351)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *(*int32)(unsafe.Add(a,_consts[72]))
be=Fn11959(m,bd,8480142)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(b)+72)=776
*_i32(a,uint32(b)+64)=be
bg= *(*int32)(unsafe.Add(a,_consts[71]))
bh= *_i32(a,uint32(b)+80)
bi= *(*int32)(unsafe.Add(a,_consts[58]))
bj= *_i32(a,uint32(bi)+20)
Fn11630(m,bg,bh,bj,b- -64)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *(*int32)(unsafe.Add(a,_consts[71]))
bm= *_i32(a,uint32(b)+80)
Fn11634(m,bl,bm,8911993,7,1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo=Fn13301(m,al,b+80)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(b)+32)=8455570
*_i32(a,uint32(b)+36)=9560758
*_i32(a,uint32(b)+40)=8480142
*_i32(a,uint32(b)+44)=9560404
bq= *(*int32)(unsafe.Add(a,_consts[70]))
am=Fn11991(m,bq,0,8605818,b+32)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(am)+16)
Fn11631(m,bs,am,8551057,6,b+48)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn13803(m,b+48)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto n
O:ah=base.B2i32(uint32(ag)<=28)
goto P
u:h=c
r=D
ao=C& -4
R:E=int32(*_u8(a,uint32(h)))
if int32(1)<<(uint(E)%32)&9728!=0{goto S
}
ap=0
T:if ap==0{goto U
}
s=r
V:aq=1
F=int32(*_u8(a,uint32(h+aq)))
if aq<<(uint(F)%32)&9728!=0{goto W
}
ar=0
X:if ar==0{goto Y
}
t=s
Z:G=int32(*_u8(a,uint32(h+2)))
if int32(1)<<(uint(G)%32)&9728!=0{goto aa
}
as=0
ab:if as==0{goto ac
}
u=t
ad:H=int32(*_u8(a,uint32(h+3)))
if int32(1)<<(uint(H)%32)&9728!=0{goto ae
}
at=0
af:if at==0{goto ag
}
v=u
ah:au=4
av=h+au
aw=ao-au
if aw!=0{h=av
r=v
ao=aw
goto R
}
if an==0{e=v
goto j
}
ax=av
ay=v
goto v
S:ap=base.B2i32(uint32(E)<=13)
goto T
U: *_u8(a,uint32(r+d))=uint8(E)
s=r+1
goto V
W:ar=base.B2i32(uint32(F)<=13)
goto X
Y: *_u8(a,uint32(s+d))=uint8(F)
t=s+1
goto Z
aa:as=base.B2i32(uint32(G)<=13)
goto ab
ac: *_u8(a,uint32(t+d))=uint8(G)
u=t+1
goto ad
ae:at=base.B2i32(uint32(H)<=13)
goto af
ag: *_u8(a,uint32(u+d))=uint8(H)
v=u+1
goto ah
x:aA=base.B2i32(uint32(J)<=13)
goto y
z: *_u8(a,uint32(w+d))=uint8(J)
K=w+1
goto A
B:x=d
O=0
goto k
C:aF= *(*int32)(unsafe.Add(a,_consts[67]))
if aF==0{goto ai
}
aJ=aF
aj:aK=12
N=Fn3744(m,aJ)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if N==0{l=aK
goto c
}
*_i64(a,uint32(N)+4)=38654705664
*_i32(a,uint32(N))=aE
l=aK
goto c
ai:aG=Fn4329(m,1,16)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[67]))=aG
aH=12
bB=Fn3783(m,aG)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB!=0{l=aH
goto c
}
aI= *(*int32)(unsafe.Add(a,_consts[67]))
if aI==0{l=aH
goto c
}
aJ=aI
goto aj
m:b2=Fn13254(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*_i32(a,uint32(b)+88)=775
*_i32(a,uint32(b)+80)=b2
*_i32(a,uint32(b))=8455570
Q=9844351
*_i32(a,uint32(b)+4)=Q
*_i32(a,uint32(b)+8)=Q
*_i32(a,uint32(b)+12)=Q
b4= *(*int32)(unsafe.Add(a,_consts[70]))
aV=Fn11991(m,b4,0,8605818,b)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *_i32(a,uint32(aV)+16)
Fn11631(m,b6,aV,8551057,6,b+80)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn13803(m,b+80)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto n
D:P=0
goto E
F:bU=Fn9701(m,aP,aO,9844351,b+48)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *_i32(a,uint32(b)+48)
o=bW
goto G
H:aR=9560758
goto I
J:aS=o
goto K
L:aT=9560404
goto M
}
func Fn9781(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var at,au,av,b,E,q,aw,ax,ay,az,aA,r,f,F,s,aB int32
var aC,aD,aE,aF,t,c,G,K,aG,aH,H,d,aI,L,N,aJ int32
var O,aK,P,I,aL,aM,aN,aO,aP,Q,aQ,aR,R,aS,S,aT int32
var h,aU,T,aV,i,aW,aX,j,aY,B,aZ,U,V,x,a0,a1 int32
var C,a2,y,k,a3,a4,l,a5,a6,W,X,z,a7,a8,a9,ba int32
var bb,bc,Y,g,bd,Z,be,bf,D,bg,n,bh,aa,bi,ab,ac int32
var u,bj,bk,ad,ae,bl,bm,af,bn,ag,bo,bp,ah,bq,ai,br int32
var aj,bs,ak,bt,al,bu,A,bv,o,bw,am,bx,an,ao,v,by int32
var bz,ap,bA,aq,bB,bC,bD,e,bE,bF,ar,as,p,J,bG,w int32
_,_,_,_=aZ,a6,bi,bx
at=m.G0
au=m.G4
if at-au<65536{goto n
}
av=m.G0
b=av-16
m.G0=b
E=2
if l0==0{w=E
goto f
}
if l1==0{w=E
goto f
}
if l2==0{w=E
goto f
}
if l3==0{goto o
}
q=0
if l3==q{r=q
goto g
}
aw= *_i32(a,uint32(l3))
if aw==0{r=q
goto g
}
ax= *_i32(a,uint32(l3)+4)
if ax==0{r=q
goto g
}
ay= *_i32(a,uint32(l3)+8)
if ay==0{r=q
goto g
}
az= *_i32(a,uint32(l3)+12)
if az==0{r=q
goto g
}
aA= *_i32(a,uint32(l3)+16)
r=base.B2i32(aA!=0)
g:if r==1{f=l3
goto j
}
w=10
f:m.G0=b+16
return w
n:base.Wasm_trap_unreachable()
for{}
j: *_i32(a,uint32(b))=l0
F=2
if b==0{p=F
goto e
}
if l1==0{p=F
goto e
}
if l2==0{p=F
goto e
}
if f==0{goto p
}
s=0
if f==s{t=s
goto h
}
aB= *_i32(a,uint32(f))
if aB==0{t=s
goto h
}
aC= *_i32(a,uint32(f)+4)
if aC==0{t=s
goto h
}
aD= *_i32(a,uint32(f)+8)
if aD==0{t=s
goto h
}
aE= *_i32(a,uint32(f)+12)
if aE==0{t=s
goto h
}
aF= *_i32(a,uint32(f)+16)
t=base.B2i32(aF!=0)
h:if t!=1{p=10
goto e
}
c=f
q: *_i64(a,uint32(b)+4)=0
G=0
*_i32(a,uint32(b)+12)=G
K= *_i32(a,uint32(b))
if K!=0{goto r
}
s:if uint32(l2)<=uint32(l1){p=G
goto e
}
aG=int32(*_u8(a,uint32(l1)))
switch aG-33{case 0,3,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,26,28,31,62,93:goto t
default:case 4:goto u
case 14:goto v
case 32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89:goto w
}
ak=Fn9778(m,b,l1,l2,c)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if ak==0{goto b
}
e=ak
c:if e==l2{p=G
goto e
}
bE= *_i32(a,uint32(b))
Fn9780(m,bE,c)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
ar=1
*_i32(a,uint32(b)+4)=ar
if uint32(e)<uint32(l2){goto x
}
as=l2
y: *_i32(a,uint32(b)+8)=as
p=ar
e:J=p
z:if J==0{goto A
}
Fn9780(m,l0,f)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
w=J
goto f
o:f=27826728
goto j
p:c=27826728
goto q
r:base.MemoryFill(m,K,int32(0),int32(84))
goto s
b:bC= *_i32(a,uint32(b)+8)
if uint32(l2)<uint32(bC){goto B
}
C:bD= *_i32(a,uint32(b+4))
J=bD
goto z
k:Fn9780(m,aq,c)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
*_i64(a,uint32(b)+4)=3
goto b
i:bA= *_i32(a,uint32(b))
aq=bA
goto k
l:bv= *_i32(a,uint32(c)+4)
o=m.T0[bv].(func(*base.Module,int32,int32,int32)int32)(m,c,1,16)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if o==0{goto i
}
am= *(*int32)(unsafe.Add(a,_consts[73]))
bx=base.B2i32(A==l1)
if A==l1{goto D
}
an=A
E: *_i32(a,uint32(o)+4)=an
if A==l1{goto F
}
ao=l1
G: *_i32(a,uint32(o))=ao
v= *_i32(a,uint32(b))
by= *_i32(a,uint32(v)+48)
if by==0{goto H
}
bz= *_i32(a,uint32(v)+52)
*_i32(a,uint32(bz)+8)=o
*_i32(a,uint32(v)+52)=o
I:ap=0
*_i32(a,uint32(v))=ap
if l2==ap{goto b
}
e=l2
goto c
J:al=Fn9774(m,b,d+1,l2,c)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if al==0{goto b
}
e=al
goto c
v:ai=Fn9779(m,b,l1+1,l2,c)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if ai==0{goto b
}
aj=Fn9778(m,b,ai,l2,c)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if aj==0{goto b
}
e=aj
goto c
u:ag=Fn9773(m,b,l1,l2,c)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if ag==0{goto b
}
bp= *_i32(a,uint32(b))
*_i32(a,uint32(bp))=l1
ah=Fn9774(m,b,ag,l2,c)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if ah==0{goto b
}
e=ah
goto c
t:bm= *_i32(a,uint32(b))
*_i32(a,uint32(bm))=l1
af=Fn9774(m,b,l1+1,l2,c)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if af==0{goto b
}
e=af
goto c
w:aH= *_i32(a,uint32(b))
*_i32(a,uint32(aH))=l1
H=l1+1
if uint32(l2)<=uint32(H){A=H
goto l
}
d=H
K:aI=int32(*_u8(a,uint32(d)))
switch aI-33{case 0,3,5,6,7,8,9,11,26,28,31,62,93:goto J
default:case 4:goto L
case 10,12,13,15,16,17,18,19,20,21,22,23,24,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89:goto M
case 14:goto N
case 25:goto O
}
bf= *_i32(a,uint32(b))
D= *_i32(a,uint32(bf))
bg= *_i32(a,uint32(c)+4)
n=m.T0[bg].(func(*base.Module,int32,int32,int32)int32)(m,c,1,16)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if n==0{ad=0
goto P
}
aa= *(*int32)(unsafe.Add(a,_consts[73]))
bi=base.B2i32(d==D)
if d==D{goto Q
}
ab=d
R: *_i32(a,uint32(n)+4)=ab
if d==D{goto S
}
ac=D
T: *_i32(a,uint32(n))=ac
u= *_i32(a,uint32(b))
bj= *_i32(a,uint32(u)+48)
if bj==0{goto U
}
bk= *_i32(a,uint32(u)+52)
*_i32(a,uint32(bk)+8)=n
*_i32(a,uint32(u)+52)=n
V: *_i32(a,uint32(u))=0
ad=1
P:if ad==0{goto i
}
ae=Fn9778(m,b,d,l2,c)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if ae==0{goto b
}
e=ae
goto c
O:h=d+1
if uint32(l2)<=uint32(h){g=l2
goto d
}
aU=int32(*_u8(a,uint32(h)))
switch aU-33{case 0,3,4,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,25,26,28,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:goto W
default:Y=h
case 14:goto X
}
Y:g=Y
d:bd= *_i32(a,uint32(b))
*_i32(a,uint32(bd)+4)=d
if g==0{goto b
}
Z=Fn9778(m,b,g,l2,c)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if Z==0{goto b
}
e=Z
goto c
N:P=d+1
I=Fn9775(m,b,P,l2,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if I==0{goto b
}
aM= *_i32(a,uint32(b))
aN= *_i32(a,uint32(aM))
aO=Fn9776(m,b,aN,d,c)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Q= *_i32(a,uint32(b))
if aO==0{aq=Q
goto k
}
*_i32(a,uint32(Q))=0
aQ=Fn9776(m,b,P,I,c)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{goto i
}
R=Fn9777(m,b,I,l2,c)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if R==0{goto b
}
S=Fn9778(m,b,R,l2,c)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if S==0{goto b
}
e=S
goto c
L:N=Fn9773(m,b,d,l2,c)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if N==0{goto b
}
O=Fn9774(m,b,N,l2,c)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if O==0{goto b
}
e=O
goto c
Z:A=l2
goto l
M:L=d+1
if L!=l2{d=L
goto K
}
goto Z
a:return 0
X:bb=Fn9779(m,b,d+2,l2,c)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Y=bb
goto Y
W:T=Fn9785(m,b,h,l2,c)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if T==0{g=0
goto d
}
i=Fn9775(m,b,T,l2,c)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if i==0{g=0
goto d
}
aX= *_i32(a,uint32(c)+4)
j=m.T0[aX].(func(*base.Module,int32,int32,int32)int32)(m,c,1,16)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if j==0{goto m
}
B= *(*int32)(unsafe.Add(a,_consts[73]))
aZ=base.B2i32(h==i)
if h==i{goto aa
}
U=i
ab: *_i32(a,uint32(j)+4)=U
if h==i{goto ac
}
V=h
ad: *_i32(a,uint32(j))=V
x= *_i32(a,uint32(b))
a0= *_i32(a,uint32(x)+48)
if a0==0{goto ae
}
a1= *_i32(a,uint32(x)+52)
*_i32(a,uint32(a1)+8)=j
*_i32(a,uint32(x)+52)=j
af:if uint32(l2)<=uint32(i){g=l2
goto d
}
C=i
ag:a2=int32(*_u8(a,uint32(C)))
if a2!=47{g=C
goto d
}
y=C+1
k=Fn9775(m,b,y,l2,c)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if k==0{g=0
goto d
}
a4= *_i32(a,uint32(c)+4)
l=m.T0[a4].(func(*base.Module,int32,int32,int32)int32)(m,c,1,16)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if l==0{goto m
}
a6=base.B2i32(y==k)
if y==k{goto ah
}
W=k
ai: *_i32(a,uint32(l)+4)=W
if y==k{goto aj
}
X=y
ak: *_i32(a,uint32(l))=X
z= *_i32(a,uint32(b))
a7= *_i32(a,uint32(z)+48)
if a7==0{goto al
}
a8= *_i32(a,uint32(z)+52)
*_i32(a,uint32(a8)+8)=l
*_i32(a,uint32(z)+52)=l
am:if uint32(k)<uint32(l2){C=k
goto ag
}
g=l2
goto d
m:a9= *_i32(a,uint32(b))
Fn9780(m,a9,c)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i64(a,uint32(b)+4)=3
g=0
goto d
aa:U=B
goto ab
ac:V=B
goto ad
ae: *_i32(a,uint32(x)+52)=j
*_i32(a,uint32(x)+48)=j
goto af
ah:W=B
goto ai
aj:X=B
goto ak
al: *_i32(a,uint32(z)+52)=l
*_i32(a,uint32(z)+48)=l
goto am
Q:ab=aa
goto R
S:ac=aa
goto T
U: *_i32(a,uint32(u)+52)=n
*_i32(a,uint32(u)+48)=n
goto V
D:an=am
goto E
F:ao=am
goto G
H: *_i32(a,uint32(v)+52)=o
*_i32(a,uint32(v)+48)=o
goto I
B: *_i32(a,uint32(b)+8)=l2
goto C
x:as=e
goto y
A:w=0
goto f
}
func Fn13865(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,ad,ae,af,b,x,d,h,ag,l,n,o,ah,y,z,A int32
var ai,e,aj,ak,al,am,an,B,C,D,f,p,E,ao,ap,F int32
var q,i,j,aq,ar,G,r,as,H,g,I,at,J,au,av,K int32
var aw,ax,ay,az,aA,aB,L,aC,aD,aE,aF,aG,aH,aI,aJ,aK int32
var N,aL,aM,aN,aO,O,aP,aQ,s,aR,aS,P,aT,aU,Q,aV int32
var R,S,aW,T,aX,t,u,U,V,W,aY,aZ,v,a0,a1,a2 int32
var a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi int32
var bj,bk,w,X,bl,Y,bm,bn int32
var k,bo,bp,Z,bq,aa,ab,ac,br,bs,bt int64
_,_,_,_,_,_,_,_=ah,aw,ay,aR,aT,aY,a0,a1
c=0
k=0
ad=m.G0
ae=m.G4
if ad-ae<65536{goto n
}
af=m.G0
b=af-112
m.G0=b
x= *(*int32)(unsafe.Add(a,_consts[74]))
if x!=0{goto o
}
d=l0&30719
h=l0&4437
if h==0{goto p
}
l=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
n= *(*int32)(unsafe.Add(a,_consts[76]))
if n!=0{goto q
}
if l&1==0{i=c
j=c
goto e
}
j:e=Fn11435(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(e)+4)=l2
*_i32(a,uint32(e))=d
ak=int32(*_u8(a,uint32(l1)+4))
if ak&64==0{goto r
}
s: *_i32(a,uint32(e)+8)=l1
am=int32(*_u8(a,uint32(l3)+4))
if am&64==0{goto t
}
u: *_i32(a,uint32(e)+12)=l3
B= *(*int32)(unsafe.Add(a,_consts[77]))
C= *(*int32)(unsafe.Add(a,_consts[76]))
D=C+1
f= *(*int32)(unsafe.Add(a,_consts[78]))
if uint32(f)<uint32(D){goto v
}
F=B
q=C
w: *(*int32)(unsafe.Add(a,_consts[76]))=D
*_i32(a,uint32(F+q<<2))=e
if h==0{goto c
}
i=q
j=f
e:aq=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
if aq==1{goto x
}
y:G=0
*(*int32)(unsafe.Add(a,_consts[80]))=G
r= *(*int32)(unsafe.Add(a,_consts[2]))
if r==G{goto k
}
as= *(*int32)(unsafe.Add(a,_consts[81]))
if as==2{goto k
}
if h==0{goto b
}
H= *(*int32)(unsafe.Add(a,_consts[3]))
if H==0{goto f
}
g=H
z:I= *_i32(a,uint32(g)+12)
if I!=0{goto A
}
B:J= *_i32(a,uint32(g)+32)
if J!=0{g=J
goto z
}
f:aw=Fn11966(m,r,2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[2]))=0
b:aE=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if aE==1{goto C
}
D:aG=int32(*(*uint8)(unsafe.Add(a,_consts[83])))
if aG==0{goto l
}
aH= *(*int32)(unsafe.Add(a,_consts[84]))
if aH&d==0{goto l
}
aI= *(*int32)(unsafe.Add(a,_consts[85]))
if aI==0{goto E
}
l:aJ= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[aJ].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,l3)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
g:if d!=4{goto c
}
w= *(*int32)(unsafe.Add(a,_consts[3]))
if w==0{goto d
}
X= *_i32(a,uint32(w)+12)
if X==0{goto d
}
bl=int32(*_u8(a,uint32(X)))
if bl==1{goto d
}
Y= *_i32(a,uint32(w))
bm=int32(*_u8(a,uint32(Y)+24))
if bm!=73{goto d
}
bn= *_i32(a,uint32(Y)+16)
if bn==1{goto c
}
d: *(*int32)(unsafe.Add(a,_consts[87]))=255
c:m.G0=b+112
return
n:base.Wasm_trap_unreachable()
for{}
o: *(*int32)(unsafe.Add(a,_consts[74]))=x+1
goto c
p:ag=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if ag!=0{goto j
}
i=c
j=c
goto e
q:o=0
*(*int32)(unsafe.Add(a,_consts[76]))=o
*(*uint8)(unsafe.Add(a,_consts[75]))=uint8(o)
ah=28089624
y= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=o
z= *(*int32)(unsafe.Add(a,_consts[78]))
A= *(*int32)(unsafe.Add(a,_consts[77]))
Fn13866(m,n,A)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[77]))=A
*(*int32)(unsafe.Add(a,_consts[78]))=z
*(*int32)(unsafe.Add(a,_consts[76]))=n
*(*uint8)(unsafe.Add(a,_consts[75]))=uint8(l)
*(*int32)(unsafe.Add(a,_consts[84]))=y
if l&1!=0{goto j
}
i=y
j=z
goto e
a:return
r:al= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=al+1
goto s
t:an= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=an+1
goto u
v:if f!=0{goto F
}
p=2
G:E=Fn11463(m,B,p<<2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[78]))=p
*(*int32)(unsafe.Add(a,_consts[77]))=E
ap= *(*int32)(unsafe.Add(a,_consts[76]))
F=E
q=ap
goto w
F:p=int32(uint32(f)>>1)+f
goto G
x:Fn13803(m,28089344)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto y
k:if h==0{goto b
}
aA=int32(*(*uint8)(unsafe.Add(a,_consts[88])))
if aA&1==0{goto b
}
aB=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
if aB&1==0{goto b
}
L=0
aC=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
Fn11786(m,28089344,L,aC<<1&2,L)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
H:ay=Fn11966(m,r,2)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(g))=K
*(*int32)(unsafe.Add(a,_consts[2]))=0
goto b
I:au= *_i32(a,uint32(g))
av=int32(*_u8(a,uint32(au)+24))
if av!=149{goto f
}
K= *(*int32)(unsafe.Add(a,_consts[90]))
if K!=0{goto H
}
goto f
A:at=int32(*_u8(a,uint32(I)))
if at!=1{goto I
}
goto B
C:Fn13613(m,d,l1,l2,l3)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto D
E:if base.I32_popcnt(d)!=1{goto h
}
N=base.I32_ctz(d)
if 7<uint32(N){goto h
}
if int32(1)<<(uint(N)%32)&245==0{goto h
}
aL= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[aL].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,l3)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto g
h: *_i32(a,uint32(b)+64)=l3
aN=int32(*_u8(a,uint32(l3)+4))
if aN&64==0{goto J
}
O=6
K: *_i32(a,uint32(b)+56)=4
*_i32(a,uint32(b)+72)=O
*_i64(a,uint32(b)+48)=base.I64_extend_i32_u(d)
if l1==0{s=1
goto m
}
*_i32(a,uint32(b)+80)=l1
aP=int32(*_u8(a,uint32(l1)+4))
if aP&64!=0{s=6
goto m
}
aQ= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=aQ+1
s=262
m:aR=28089640
aS= *(*int32)(unsafe.Add(a,_consts[83]))
*(*int32)(unsafe.Add(a,_consts[83]))=0
*_i32(a,uint32(b)+104)=4
*_i32(a,uint32(b)+88)=s
*_i64(a,uint32(b)+96)=base.I64_extend_i32_u(l2)
*_i32(a,uint32(b)+24)=aS
bo= *(*int64)(unsafe.Add(a,_consts[91]))
*_i64(a,uint32(b)+16)=bo
P=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if P!=1{goto L
}
aT=28088584
aU= *(*int32)(unsafe.Add(a,_consts[93]))
*(*int32)(unsafe.Add(a,_consts[93]))=0
Q= *(*int32)(unsafe.Add(a,_consts[94]))
if Q!=0{goto M
}
R=c
Z=k
N:S= *(*int32)(unsafe.Add(a,_consts[95]))
if S!=0{goto O
}
T=c
aa=k
P:aX=0
*(*uint8)(unsafe.Add(a,_consts[92]))=uint8(aX)
t=S
u=Q
U=aU
V=R
W=T
ab=Z
ac=aa
Q:aY=28090420
aZ=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
v=0
*(*uint8)(unsafe.Add(a,_consts[75]))=uint8(v)
a0=28090424
br= *(*int64)(unsafe.Add(a,_consts[76]))
*(*int64)(unsafe.Add(a,_consts[76]))=0
a1=28090432
a2= *(*int32)(unsafe.Add(a,_consts[77]))
*(*int32)(unsafe.Add(a,_consts[77]))=v
*_i64(a,uint32(b))=br
*_i32(a,uint32(b)+8)=a2
a3=Fn12020(m,v,b+16,b+32,4,b+48)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*(*uint8)(unsafe.Add(a,_consts[75]))=uint8(aZ)
bs= *_i64(a,uint32(b))
*(*int64)(unsafe.Add(a,_consts[76]))=bs
a5= *_i32(a,uint32(b)+8)
*(*int32)(unsafe.Add(a,_consts[77]))=a5
if a3==0{goto R
}
ba= *(*int32)(unsafe.Add(a,_consts[2]))
if ba!=0{goto i
}
bb= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[bb].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,l3)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
i:if P!=0{goto S
}
T:Fn13803(m,b+80)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn13803(m,b- -64)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi=int32(*(*uint8)(unsafe.Add(a,_consts[83])))
if bi==0{goto U
}
Fn13803(m,b+16)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto g
J:aO= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=aO+1
O=262
goto K
L:t=i
u=j
U=0
V=c
W=c
ab=k
ac=k
goto Q
M:bp= *(*int64)(unsafe.Add(a,_consts[96]))
*(*int32)(unsafe.Add(a,_consts[97]))=0
*(*int64)(unsafe.Add(a,_consts[94]))=0
aV= *(*int32)(unsafe.Add(a,_consts[98]))
R=aV
Z=bp
goto N
O:bq= *(*int64)(unsafe.Add(a,_consts[99]))
*(*int32)(unsafe.Add(a,_consts[100]))=0
*(*int64)(unsafe.Add(a,_consts[95]))=0
aW= *(*int32)(unsafe.Add(a,_consts[101]))
T=aW
aa=bq
goto P
R:a6=int32(*_u8(a,uint32(b)+40))
switch a6{case 0:goto i
default:case 2:goto V
}
W:Fn13803(m,b+32)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto i
V:a7= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[a7].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,l3)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto W
S: *(*int32)(unsafe.Add(a,_consts[93]))=U
if u!=0{goto X
}
Y:if t!=0{goto Z
}
aa:bf=1
*(*uint8)(unsafe.Add(a,_consts[92]))=uint8(bf)
goto T
X:Fn13757(m,28088568)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[96]))=ab
*(*int32)(unsafe.Add(a,_consts[94]))=u
*(*int32)(unsafe.Add(a,_consts[98]))=V
goto Y
Z:Fn13757(m,28088900)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[99]))=ac
*(*int32)(unsafe.Add(a,_consts[95]))=t
*(*int32)(unsafe.Add(a,_consts[101]))=W
goto aa
U:bj= *_i32(a,uint32(b)+24)
*(*int32)(unsafe.Add(a,_consts[83]))=bj
bt= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[91]))=bt
goto g
}
func Fn14865(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ag,bm,u,h,c,bn,I,bo,ah,J,v,w,bp,x,o,y int32
var ai,aj,ak,bq,br,al,K,am,bs,an,ao,L,ap,aq,bt,bu int32
var N,O,i,ar,as,at,au,av,aw,P,bv,bw,z,ax,bx,ay int32
var az,A,Q,R,by,bz,p,aA,aB,bA,bB,aC,S,aD,bC,aE int32
var aF,T,aG,aH,aI,bD,bE,bF,q,bG,U,aJ,d,V,aK,aL int32
var e,f,bH,aM,b,g,B,C,bI,aN,D,W,bJ,aO,bK,aP int32
var bL,aQ,bM,aR,bN,aS,bO,aT,aU,aV,aW,aX,aY,aZ,X,r int32
var a0,a1,a2,Y,E,s,a3,a4,a5,Z,a6,a7,a8,a9,j,aa int32
var ab,ac,ba,bP,bQ,bb,bc,F,bd,ad,be,bf,bg,k,t,bR int32
var bS,bh,l,ae,bT,bU,bi,n,G,bj,af int32
var bk,H,bl int64
ag=0
bm=m.G0
u=bm-256
m.G0=u
h= *_i32(a,uint32(l0)+4)
c=l1-h
bn= *_i32(a,uint32(l0)+184)
I= *_i32(a,uint32(l0)+16)
bo= *_i32(a,uint32(l0)+24)
ah= *_i32(a,uint32(l0)+196)
bk= *_i64(a,uint32(l0)+80)
J= *_i32(a,uint32(l0)+36)
v= *_i32(a,uint32(l0)+40)
w= *_i32(a,uint32(l0)+92)
bp= *_i32(a,uint32(l0)+220)
if bp==ag{goto h
}
bF= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+28)=c
q=int32(uint32(base.I32_wrap_i64(bk)^bF*-1640531535)>>(uint(24-J)%32))
i:bG= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=bG+q
U=3
aJ=int32(uint32(q)>>(uint(U)%32))&536870880
d=v+aJ
V=int32(*_u8(a,uint32(d)))
aK=w+aJ<<2
aL=0
e=16843009
f=q&255*e
bH= *_i32(a,uint32(d)+28)
aM=f^bH
b= -2139062144
g=2113665
B=24
C=240
bI= *_i32(a,uint32(d)+24)
aN=bI^f
D=28
W=8
bJ= *_i32(a,uint32(d)+20)
aO=bJ^f
bK= *_i32(a,uint32(d)+16)
aP=bK^f
bL= *_i32(a,uint32(d)+12)
aQ=bL^f
bM= *_i32(a,uint32(d)+8)
aR=bM^f
bN= *_i32(a,uint32(d)+4)
aS=bN^f
bO= *_i32(a,uint32(d))
aT=bO^f
aU=(((int32(uint32((aM|b-e|aM)&b*g)>>(uint(B)%32))&C|int32(uint32((aN|b-e|aN)&b*g)>>(uint(D)%32)))<<(uint(W)%32)|int32(uint32((aO|b-e|aO)&b*g)>>(uint(B)%32))&C|int32(uint32((aP|b-e|aP)&b*g)>>(uint(D)%32)))<<(uint(W)%32)|int32(uint32((aQ|b-e|aQ)&b*g)>>(uint(B)%32))&C|int32(uint32((aR|b-e|aR)&b*g)>>(uint(D)%32)))<<(uint(W)%32)|int32(uint32((aS|b-e|aS)&b*g)>>(uint(B)%32))&C|int32(uint32((aT|b-e|aT)&b*g)>>(uint(D)%32))
if aU== -1{s=aL
goto a
}
aV=int32(1)<<(uint(bn)%32)
if uint32(aV)<uint32(c-I){goto j
}
aW=I
k:if bo!=0{goto l
}
aX=aW
m:aY=5
if uint32(aY)<=uint32(ah){goto n
}
aZ=ah
o:X=int32(1)<<(uint(aZ)%32)
r=aL
H=base.I64_extend_i32_u(base.I32_rotr(aU^-1,V))
p:a0=(base.I32_wrap_i64(base.I64_ctz(H))+V)&31
if a0!=0{goto q
}
Y=X
E=r
r:bl=(H-1)&H
if bl==0{s=E
goto a
}
if Y!=0{X=Y
r=E
H=bl
goto p
}
s=E
a:a3=31
a4=(V-1)&a3
if a4!=0{goto s
}
a5=a3
t:Z=a5+a4
*_u8(a,uint32(d))=uint8(Z)
*_u8(a,uint32(Z+d))=uint8(q)
a6= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=a6+1
*_i32(a,uint32(aK+Z<<2))=a6
if s==0{af=U
goto b
}
a7=4
a8=3
a9=l2-a8
j=U
aa=0
u:ab= *_i32(a,uint32(u+aa<<2))
ac=h+ab
ba=3
bP= *_i32(a,uint32(ac+j-ba))
bQ= *_i32(a,uint32(l1+j-ba))
if bP!=bQ{G=j
goto c
}
if uint32(a9)<=uint32(l1){goto v
}
bb= *_i32(a,uint32(ac))
bc= *_i32(a,uint32(l1))
if bb==bc{goto w
}
n=int32(uint32(base.I32_ctz(bc^bb))>>3)
d:if uint32(n)<=uint32(j){G=j
goto c
}
*_i32(a,uint32(l3))=c+a8-ab
if l1+n==l2{af=n
goto b
}
G=n
c:bj=aa+1
if bj!=s{j=G
aa=bj
goto u
}
af=G
b:m.G0=u+256
return af
h:x=l0+44
o= *_i32(a,uint32(l0)+28)
if uint32(c-o)<385{goto x
}
if uint32(o)<=4294967199{goto y
}
N=v
O=w
z:i=c-32
ar=8
as=1
at=l1+as
au=i+h
av=at-au+as
if uint32(ar)<=uint32(av){goto A
}
aw=av
B:if uint32(au)<=uint32(at){goto C
}
P=0
D:if uint32(i+P)<=uint32(i){A=i
Q=N
R=O
goto e
}
bv= *_i32(a,uint32(l0)+36)
bw= *_i32(a,uint32(l0)+80)
z=i
ax=P
E:bx= *_i32(a,uint32(z+h))
*_i32(a,uint32(x+z&7<<2))=int32(uint32(bx*-1640531535^bw)>>(uint(24-bv)%32))
ay=1
az=ax-ay
if az!=0{z=z+ay
ax=az
goto E
}
A=i
Q=N
R=O
e:if uint32(A)<uint32(c){goto F
}
G: *_i32(a,uint32(l0)+28)=c
aI=x+c&7<<2
bD= *_i32(a,uint32(aI))
bE= *_i32(a,uint32(c+h)+8)
*_i32(a,uint32(aI))=int32(uint32(base.I32_wrap_i64(bk)^bE*-1640531535)>>(uint(24-J)%32))
q=bD
goto i
x:A=o
Q=v
R=w
goto e
y:y=ag
H:ai=o+y
aj=x+ai&7<<2
ak= *_i32(a,uint32(aj))
bq= *_i32(a,uint32(l0)+80)
br= *_i32(a,uint32(y+(o+h+8)))
*_i32(a,uint32(aj))=int32(uint32(bq^br*-1640531535)>>(uint(24-J)%32))
al=int32(uint32(ak)>>3)&536870880
K=v+al
am=31
bs=int32(*_u8(a,uint32(K)))
an=(bs-1)&am
if an!=0{goto I
}
ao=am
J:L=ao+an
*_u8(a,uint32(K))=uint8(L)
*_u8(a,uint32(L+K))=uint8(ak)
ap=2
*_i32(a,uint32(w+al<<(uint(ap)%32)+L<<(uint(ap)%32)))=ai
aq=y+1
if aq!=96{y=aq
goto H
}
bt= *_i32(a,uint32(l0)+92)
bu= *_i32(a,uint32(l0)+40)
N=bu
O=bt
goto z
I:ao=0
goto J
A:aw=ar
goto B
C:P=aw
goto D
F:by= *_i32(a,uint32(l0)+4)
bz= *_i32(a,uint32(l0)+36)
p=A
K:aA=x+p&7<<2
aB= *_i32(a,uint32(aA))
bA= *_i32(a,uint32(l0)+80)
bB= *_i32(a,uint32(p+(by+8)))
*_i32(a,uint32(aA))=int32(uint32(bA^bB*-1640531535)>>(uint(24-bz)%32))
aC=int32(uint32(aB)>>3)&536870880
S=Q+aC
aD=31
bC=int32(*_u8(a,uint32(S)))
aE=(bC-1)&aD
if aE!=0{goto L
}
aF=aD
M:T=aF+aE
*_u8(a,uint32(S))=uint8(T)
*_u8(a,uint32(T+S))=uint8(aB)
aG=2
*_i32(a,uint32(R+aC<<(uint(aG)%32)+T<<(uint(aG)%32)))=p
aH=p+1
if uint32(aH)<uint32(c){p=aH
goto K
}
goto G
L:aF=0
goto M
j:aW=c-aV
goto k
l:aX=I
goto m
n:aZ=aY
goto o
q:a1= *_i32(a,uint32(aK+a0<<2))
if uint32(a1)<uint32(aX){s=r
goto a
}
*_i32(a,uint32(u+r<<2))=a1
a2=1
Y=X-a2
E=r+a2
goto r
s:a5=0
goto t
f:if uint32(l2-1)<=uint32(k){l=k
ae=t
goto g
}
bR=int32(*_u16(a,uint32(t)))
bS=int32(*_u16(a,uint32(k)))
if bR!=bS{l=k
ae=t
goto g
}
bh=2
l=k+bh
ae=t+bh
g:if uint32(l)<uint32(l2){goto N
}
bi=l
O:n=bi-l1
goto d
v:k=l1
t=ac
goto f
w:F=0
P:bd=F+(ab+(h+a7))
ad=F+(l1+a7)
if uint32(a9)<=uint32(ad){k=ad
t=bd
goto f
}
be=F+4
bf= *_i32(a,uint32(bd))
bg= *_i32(a,uint32(ad))
if bf==bg{F=be
goto P
}
n=int32(uint32(base.I32_ctz(bg^bf))>>3)+be
goto d
N:bT=int32(*_u8(a,uint32(ae)))
bU=int32(*_u8(a,uint32(l)))
bi=l+base.B2i32(bT==bU)
goto O
}
func Fn14938(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var aC,ag,bZ,b0,aD,aE,b1,aF,N,b2,b3,O,b4,P,aG,aH int32
var Q,w,b,R,b5,S,aI,x,ah,j,aJ,aK,aL,k,l,p int32
var q,T,ai,aj,ak,al,am,an,b6,aM,aN,g,i,b7,ao,aO int32
var aP,aQ,aR,b8,aS,ap,aT,b9,ca,aU,U,y,cb,z,aV,aW int32
var aX,aq,aY,cc,cd,ce,aZ,a0,cf,A,r,cg,B,a1,a2,c int32
var ch,s,h,n,V,t,C,a3,a4,a5,a6,a7,a8,u,D,a9 int32
var ba,bb,bc,E,ar,bd,be,as,at,bf,ci,au,bg,bh,bi,bj int32
var bk,d,e,cj,bl,ck,bm,cl,bn,cm,bo,cn,bp,co,bq,cp int32
var br,cq,bs,bt,cr,av,cs,ct,cu,o,bu,cv,W,bv,bw,f int32
var cw,aw,bx,by,bz,bA,cx,bB,ax,bC,cy,cz,bD,X,F,cA int32
var G,bE,bF,bG,ay,bH,cB,cC,cD,bI,bJ,cE,H,v,cF,I int32
var bK,bL,cG,cH,bM,cI,cJ,bN,J,Y,Z,cK,aa,az,ab,cL int32
var cM,bO,aA,bP,aB,bQ int32
var ac,cN,cO,cP,cQ,ad,bR,bS,bT,bU,cR,K,cS,cT,cU,cV int64
var cW,cX,cY,cZ,c0,c1,c2,c3,c4,c5,c6,ae,c7,c8,c9,da int64
var af,bV,bW,bX,bY,db,L int64
aC= *_i32(a,uint32(l1)+200)
ag= *_i32(a,uint32(l1)+208)
bZ= *_i32(a,uint32(l1)+16)
b0= *_i32(a,uint32(l1)+12)
if uint32(bZ)<uint32(b0){N=1
goto i
}
aD=0
aE= *_i32(a,uint32(l1)+180)
if aE==aD{N=aD
goto i
}
b1= *_i32(a,uint32(aE)+108)
if b1!=0{goto r
}
aF=2
s:N=aF
i:if uint32(ag-6)<4294967293{goto j
}
if l4!=1{goto j
}
b2= *_i32(a,uint32(N*12+ag<<2)+uint32(_consts[102]))
O=b2
t:b4= *_i32(a,uint32(l1)+208)
if uint32(b4)<=6{goto u
}
*_i32(a,uint32(l1)+212)=l0
bM=m.T0[O].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l2,l3,l5,l6)
a=m.M
cI=m.ExcPending
if cI!=0{goto g
}
cJ= *_i32(a,uint32(l0)+8)
bN=cJ+l6
if bN==0{goto k
}
J= *_i32(a,uint32(l0)+4)
Y= *_i32(a,uint32(l0)+12)
if uint32(Y)<uint32(J){goto v
}
Z=Y
w:if uint32(Y)<=uint32(J){goto x
}
cK= *_i32(a,uint32(l0))
aa=cK+J*12+8
az=J
ab=bN
y:cL= *_i32(a,uint32(aa))
cM= *_i32(a,uint32(aa-4))
bO=cL+cM
if uint32(ab)<uint32(bO){goto z
}
aA=az+1
*_i32(a,uint32(l0)+4)=aA
bP=ab-bO
if bP==0{goto k
}
if Z!=aA{aa=aa+12
az=aA
ab=bP
goto y
}
aB=Z
l:if Y!=aB{bQ=bM
goto m
}
k: *_i32(a,uint32(l0)+8)=0
return bM
r:aF=3
goto s
j:b3= *_i32(a,uint32(N*40+27894880+ag<<2))
O=b3
goto t
m:return bQ
u:P=l5+l6
aG= *_i32(a,uint32(l0)+4)
aH= *_i32(a,uint32(l0)+12)
if uint32(aH)<=uint32(aG){f=l5
goto b
}
if l6==0{f=l5
goto b
}
Q=P-32
w=aG
b=l5
R=aH
A:b5= *_i32(a,uint32(l0))
S=b5+w*12
aI= *_i32(a,uint32(S))
x=P-b
ah= *_i32(a,uint32(S)+8)
j= *_i32(a,uint32(S)+4)
if uint32(ah+j)<=uint32(x){goto B
}
if uint32(j)<uint32(x){goto C
}
aL=0
if x==aL{f=b
goto b
}
k=aL
l=ah
D:if w==R{g=k
i=l
goto a
}
p=S+16
q=w+1
T=x
E:ai=p-12
aj= *_i32(a,uint32(ai))
if uint32(T)<=uint32(aj){goto F
}
*_i32(a,uint32(ai))=0
ak=T-aj
al=p-8
am= *_i32(a,uint32(al))
if uint32(ak)<uint32(am){goto G
}
*_i32(a,uint32(l0)+4)=q
aM=0
*_i32(a,uint32(al))=aM
aN=ak-am
if aN==aM{g=k
i=l
goto a
}
if q!=R{p=p+12
q=q+1
T=aN
goto E
}
g=k
i=l
a:if g==0{f=b
goto b
}
b7= *_i32(a,uint32(l1)+4)
ao=b-b7
aO= *_i32(a,uint32(l1)+28)
if uint32(aO+1024)<uint32(ao){goto H
}
I:b8= *_i32(a,uint32(l1)+208)
switch b8-1{case 0:goto J
case 1:goto K
default:}
n:c=m.T0[O].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l2,l3,b,j)
a=m.M
ch=m.ExcPending
if ch!=0{goto g
}
cS= *_i64(a,uint32(l3))
*_i32(a,uint32(l3))=g
*_i64(a,uint32(l3+4))=cS
s=b+j
h=s-c
n= *_i32(a,uint32(l2)+12)
if uint32(s)<=uint32(Q){goto L
}
if uint32(h)<=uint32(Q){goto M
}
E=h
ar=n
N:if uint32(s)<=uint32(E){goto h
}
bd=s-E
be=bd&7
if be!=0{goto O
}
bj=E
bk=ar
P:if uint32(bd-1)<7{goto h
}
d=bj
e=bk
Q:cj=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(e))=uint8(cj)
bl=1
ck=int32(*_u8(a,uint32(d+bl)))
*_u8(a,uint32(e+bl))=uint8(ck)
bm=2
cl=int32(*_u8(a,uint32(d+bm)))
*_u8(a,uint32(e+bm))=uint8(cl)
bn=3
cm=int32(*_u8(a,uint32(d+bn)))
*_u8(a,uint32(e+bn))=uint8(cm)
bo=4
cn=int32(*_u8(a,uint32(d+bo)))
*_u8(a,uint32(e+bo))=uint8(cn)
bp=5
co=int32(*_u8(a,uint32(d+bp)))
*_u8(a,uint32(e+bp))=uint8(co)
bq=6
cp=int32(*_u8(a,uint32(d+bq)))
*_u8(a,uint32(e+bq))=uint8(cp)
br=7
cq=int32(*_u8(a,uint32(d+br)))
*_u8(a,uint32(e+br))=uint8(cq)
bs=8
bt=d+bs
if bt!=s{d=bt
e=e+bs
goto Q
}
h:cr= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+12)=cr+c
av= *_i32(a,uint32(l2)+4)
if uint32(c)<65536{o=av
goto o
}
*_i32(a,uint32(l2)+36)=1
cs= *_i32(a,uint32(l2))
*_i32(a,uint32(l2)+40)=(av-cs)>>3
o=av
o: *_i32(a,uint32(o))=g+3
*_u16(a,uint32(o)+4)=uint16(c)
bu=i-3
if 65536<=uint32(bu){goto R
}
S: *_u16(a,uint32(o)+6)=uint16(bu)
*_i32(a,uint32(l2)+4)=o+8
W=s+i
bv= *_i32(a,uint32(l0)+4)
bw= *_i32(a,uint32(l0)+12)
if uint32(bw)<=uint32(bv){f=W
goto b
}
if uint32(W)<uint32(P){w=bv
b=W
R=bw
goto A
}
f=W
b:cw= *_i32(a,uint32(l1)+4)
aw=f-cw
bx= *_i32(a,uint32(l1)+28)
if uint32(bx+1024)<uint32(aw){goto T
}
U:cx= *_i32(a,uint32(l1)+208)
switch cx-1{case 0:goto V
case 1:goto W
default:}
p:cG=m.T0[O].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l2,l3,f,P-f)
a=m.M
cH=m.ExcPending
if cH!=0{goto g
}
bQ=cG
goto m
B: *_i32(a,uint32(l0)+4)=w+1
g=aI
i=ah
goto a
C:aJ=x-j
if uint32(aC)<=uint32(aJ){goto X
}
aK=0
Y:k=aK
l=aJ
goto D
X:aK=aI
goto Y
F: *_i32(a,uint32(ai))=aj-T
g=k
i=l
goto a
G:an=am-ak
*_i32(a,uint32(al))=an
if uint32(aC)<=uint32(an){g=k
i=l
goto a
}
if uint32(q)<uint32(R){goto Z
}
aa: *_i32(a,uint32(l0)+4)=q
g=k
i=l
goto a
Z:b6= *_i32(a,uint32(p))
*_i32(a,uint32(p))=b6+an
goto aa
H:aP=512
aQ=ao-aO-1024
if uint32(aP)<=uint32(aQ){goto ab
}
aR=aQ
ac: *_i32(a,uint32(l1)+28)=ao-aR
goto I
ab:aR=aP
goto ac
K:aX=b-8
aq= *_i32(a,uint32(l1)+4)
aY= *_i32(a,uint32(l1)+28)
cc= *_i32(a,uint32(l1)+100)
cd= *_i32(a,uint32(l1)+200)
ce= *_i32(a,uint32(l1)+92)
if uint32(aX)<uint32(aq+aY+2){goto ad
}
aZ= *_i32(a,uint32(l1)+188)
a0=64
cf= *_i32(a,uint32(l1)+192)
ad=base.I64_extend_i32_u(a0-aZ)
A=aY
ae:r=A+aq
switch cd-5{case 0:goto af
case 1:goto ag
case 2:goto ah
case 3:goto ai
default:}
cR= *_i64(a,uint32(r))
cg= *_i32(a,uint32(r))
K=cR
B=int32(uint32(cg*-1640531535)>>(uint(32-aZ)%32))
c:a1=2
*_i32(a,uint32(cc+B<<(uint(a1)%32)))=A
*_i32(a,uint32(ce+base.I32_wrap_i64(int64(uint64(K*-3523014627327384477)>>(uint(base.I64_extend_i32_u(a0-cf))%64)))<<(uint(a1)%32)))=A
a2=A+3
if uint32(aq+a2+2)<=uint32(aX){A=a2
goto ae
}
ad:goto n
J:aS=b-6
ap= *_i32(a,uint32(l1)+4)
aT= *_i32(a,uint32(l1)+28)
b9= *_i32(a,uint32(l1)+200)
ca= *_i32(a,uint32(l1)+92)
if uint32(aS)<=uint32(ap+aT+3){goto aj
}
aU= *_i32(a,uint32(l1)+192)
ac=base.I64_extend_i32_u(64-aU)
U=aT
ak:y=U+ap
switch b9-5{case 0:goto al
case 1:goto am
case 2:goto an
case 3:goto ao
default:}
cb= *_i32(a,uint32(y))
z=int32(uint32(cb*-1640531535)>>(uint(32-aU)%32))
d: *_i32(a,uint32(ca+z<<2))=U
aV=3
aW=U+aV
if uint32(ap+aW+aV)<uint32(aS){U=aW
goto ak
}
aj:goto n
ao:cQ= *_i64(a,uint32(y))
z=base.I32_wrap_i64(int64(uint64(cQ*-3523014627327384477)>>(uint(ac)%64)))
goto d
an:cP= *_i64(a,uint32(y))
z=base.I32_wrap_i64(int64(uint64(cP*-3523014627193167104)>>(uint(ac)%64)))
goto d
am:cO= *_i64(a,uint32(y))
z=base.I32_wrap_i64(int64(uint64(cO*-3523014627193847808)>>(uint(ac)%64)))
goto d
al:cN= *_i64(a,uint32(y))
z=base.I32_wrap_i64(int64(uint64(cN*-3523014627271114752)>>(uint(ac)%64)))
goto d
ai:bU= *_i64(a,uint32(r))
K=bU
B=base.I32_wrap_i64(int64(uint64(bU*-3523014627327384477)>>(uint(ad)%64)))
goto c
af:bT= *_i64(a,uint32(r))
K=bT
B=base.I32_wrap_i64(int64(uint64(bT*-3523014627271114752)>>(uint(ad)%64)))
goto c
ag:bS= *_i64(a,uint32(r))
K=bS
B=base.I32_wrap_i64(int64(uint64(bS*-3523014627193847808)>>(uint(ad)%64)))
goto c
ah:bR= *_i64(a,uint32(r))
K=bR
B=base.I32_wrap_i64(int64(uint64(bR*-3523014627193167104)>>(uint(ad)%64)))
goto c
g:return 0
q:ct= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+12)=ct+c
cu= *_i32(a,uint32(l2)+4)
o=cu
goto o
L:cT= *_i64(a,uint32(h))
cU= *_i64(a,uint32(h)+8)
*_i64(a,uint32(n)+8)=cU
*_i64(a,uint32(n))=cT
if uint32(c)<17{goto q
}
cV= *_i64(a,uint32(h)+16)
V= *_i32(a,uint32(l2)+12)
cW= *_i64(a,uint32(h)+24)
*_i64(a,uint32(V)+24)=cW
*_i64(a,uint32(V)+16)=cV
if uint32(c)<33{goto q
}
t=V+32
C=b+(j-c)+48
ap:a3=16
a4=C-a3
cX= *_i64(a,uint32(a4))
cY= *_i64(a,uint32(a4)+8)
*_i64(a,uint32(t)+8)=cY
*_i64(a,uint32(t))=cX
cZ= *_i64(a,uint32(C))
c0= *_i64(a,uint32(C)+8)
*_i64(a,uint32(t+24))=c0
*_i64(a,uint32(t+a3))=cZ
a5=32
a6=t+a5
if uint32(a6)<uint32(V+c){t=a6
C=C+a5
goto ap
}
goto h
M:c1= *_i64(a,uint32(h))
c2= *_i64(a,uint32(h)+8)
*_i64(a,uint32(n)+8)=c2
*_i64(a,uint32(n))=c1
a7=Q-h
a8=n+a7
if 17<=uint32(a7){goto aq
}
ar:E=Q
ar=a8
goto N
aq:u=n+16
D=b+(j-c)+32
as:a9=16
ba=D-a9
c3= *_i64(a,uint32(ba))
c4= *_i64(a,uint32(ba)+8)
*_i64(a,uint32(u)+8)=c4
*_i64(a,uint32(u))=c3
c5= *_i64(a,uint32(D))
c6= *_i64(a,uint32(D)+8)
*_i64(a,uint32(u+24))=c6
*_i64(a,uint32(u+a9))=c5
bb=32
bc=u+bb
if uint32(bc)<uint32(a8){u=bc
D=D+bb
goto as
}
goto ar
O:as=E
at=ar
bf=be
at:ci=int32(*_u8(a,uint32(as)))
*_u8(a,uint32(at))=uint8(ci)
au=1
bg=at+au
bh=as+au
bi=bf-au
if bi!=0{as=bh
at=bg
bf=bi
goto at
}
bj=bh
bk=bg
goto P
R: *_i32(a,uint32(l2)+36)=2
cv= *_i32(a,uint32(l2))
*_i32(a,uint32(l2)+40)=(o-cv)>>3
goto S
T:by=512
bz=aw-bx-1024
if uint32(by)<=uint32(bz){goto au
}
bA=bz
av: *_i32(a,uint32(l1)+28)=aw-bA
goto U
au:bA=by
goto av
W:bG=f-8
ay= *_i32(a,uint32(l1)+4)
bH= *_i32(a,uint32(l1)+28)
cB= *_i32(a,uint32(l1)+100)
cC= *_i32(a,uint32(l1)+200)
cD= *_i32(a,uint32(l1)+92)
if uint32(bG)<uint32(ay+bH+2){goto aw
}
bI= *_i32(a,uint32(l1)+188)
bJ=64
cE= *_i32(a,uint32(l1)+192)
af=base.I64_extend_i32_u(bJ-bI)
H=bH
ax:v=H+ay
switch cC-5{case 0:goto ay
case 1:goto az
case 2:goto aA
case 3:goto aB
default:}
db= *_i64(a,uint32(v))
cF= *_i32(a,uint32(v))
L=db
I=int32(uint32(cF*-1640531535)>>(uint(32-bI)%32))
e:bK=2
*_i32(a,uint32(cB+I<<(uint(bK)%32)))=H
*_i32(a,uint32(cD+base.I32_wrap_i64(int64(uint64(L*-3523014627327384477)>>(uint(base.I64_extend_i32_u(bJ-cE))%64)))<<(uint(bK)%32)))=H
bL=H+3
if uint32(ay+bL+2)<=uint32(bG){H=bL
goto ax
}
aw:goto p
V:bB=f-6
ax= *_i32(a,uint32(l1)+4)
bC= *_i32(a,uint32(l1)+28)
cy= *_i32(a,uint32(l1)+200)
cz= *_i32(a,uint32(l1)+92)
if uint32(bB)<=uint32(ax+bC+3){goto aC
}
bD= *_i32(a,uint32(l1)+192)
ae=base.I64_extend_i32_u(64-bD)
X=bC
aD:F=X+ax
switch cy-5{case 0:goto aE
case 1:goto aF
case 2:goto aG
case 3:goto aH
default:}
cA= *_i32(a,uint32(F))
G=int32(uint32(cA*-1640531535)>>(uint(32-bD)%32))
f: *_i32(a,uint32(cz+G<<2))=X
bE=3
bF=X+bE
if uint32(ax+bF+bE)<uint32(bB){X=bF
goto aD
}
aC:goto p
aH:da= *_i64(a,uint32(F))
G=base.I32_wrap_i64(int64(uint64(da*-3523014627327384477)>>(uint(ae)%64)))
goto f
aG:c9= *_i64(a,uint32(F))
G=base.I32_wrap_i64(int64(uint64(c9*-3523014627193167104)>>(uint(ae)%64)))
goto f
aF:c8= *_i64(a,uint32(F))
G=base.I32_wrap_i64(int64(uint64(c8*-3523014627193847808)>>(uint(ae)%64)))
goto f
aE:c7= *_i64(a,uint32(F))
G=base.I32_wrap_i64(int64(uint64(c7*-3523014627271114752)>>(uint(ae)%64)))
goto f
aB:bY= *_i64(a,uint32(v))
L=bY
I=base.I32_wrap_i64(int64(uint64(bY*-3523014627327384477)>>(uint(af)%64)))
goto e
ay:bX= *_i64(a,uint32(v))
L=bX
I=base.I32_wrap_i64(int64(uint64(bX*-3523014627271114752)>>(uint(af)%64)))
goto e
az:bW= *_i64(a,uint32(v))
L=bW
I=base.I32_wrap_i64(int64(uint64(bW*-3523014627193847808)>>(uint(af)%64)))
goto e
aA:bV= *_i64(a,uint32(v))
L=bV
I=base.I32_wrap_i64(int64(uint64(bV*-3523014627193167104)>>(uint(af)%64)))
goto e
v:Z=J
goto w
x:aB=Z
goto l
z: *_i32(a,uint32(l0)+8)=ab
aB=az
goto l
}
func Fn15333(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var bd,e,be,H,bf,p,bg,bh,bi,bj,u,bk,v,bl,bm,ai int32
var bn,bo,aj,ak,bp,bq,g,h,c,br,bs,al,bt,bu,am,bv int32
var bw,bx,by,bz,bA,bB,bC,an,ao,bD,bE,bF,bG,w,bH,ap int32
var bI,bJ,bK,bL,b,aq,x,y,ar,n,i,bM,bN,bO,as,I int32
var J,z,at,au,A,K,av,aw,q,L,N,O,ax,ay,P,r int32
var az,aA,aB,aC,aD,aE,Q,R,bP,bQ,B,bR,aF,S,aG,aH int32
var aI,T,U,bS,bT,bU,bV,bW,V,bX,bY,bZ,b0,b1,aJ,aK int32
var b2,b3,b4,b5,b6,aL,b7,j,W,b8,aM,aN,aO,aP,b9,ca int32
var cb,cc,cd,aQ,X,ce,Y,o,cf,cg,aR,Z,s,aS,aT,aU int32
var aV,aW,aX,aa,ab,ch,ci,C,cj,aY,ac,aZ,a0,a1,ad,ae int32
var ck,cl,cm,f,a2,af,ag,a3,cn,a4,D,co,cp,cq,cr,cs int32
var ct,cu,E,cv,F,cw,t,a5,d,G,cx,cy,cz,cA,a6,cB int32
var cC,cD,cE,cF,cG,cH,a7,ah,cI,cJ,cK,cL,cM,cN,cO,cP int32
var cQ,cR,cS,cT,cU,k,cV,a8,a9,cW,cX,ba,cY,bb,cZ,bc int32
var c0,c1,c2,c3,c4 int32
var l int64
_,_=bR,cj
bd=m.G0
e=bd-48
m.G0=e
if l0==0{goto b
}
be= *_i32(a,uint32(l0)+104)
if be==0{goto c
}
H= *_i32(a,uint32(l0)+8)
if H==0{goto m
}
bf= *_i32(a,uint32(H)+48)
if bf!=0{goto c
}
p= *_i32(a,uint32(H)+44)
if p==0{goto m
}
bg= *_i32(a,uint32(p)+36)
if bg!=0{goto c
}
bh= *_i32(a,uint32(p)+40)
if bh!=0{goto c
}
bi= *_i32(a,uint32(p)+44)
if bi!=0{goto c
}
bj= *_i32(a,uint32(p)+48)
if bj!=0{goto c
}
m: *_i64(a,uint32(e)+32)=0
u=0
Fn15275(m,l0,4,522,2,u,u,u,u,9603416,e+32)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i64(a,uint32(l0)+100)=0
c:v=0
if l2==v{g=l1
h=v
goto h
}
if l3!=0{g=l1
h=v
goto h
}
bl= *_i32(a,uint32(l0)+364)
if bl!=0{goto y
}
aj=0
ak=Fn15346(m,l1,l2,aj,aj)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if ak!=0{g=l1
h=ak
goto h
}
Fn15273(m,l0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
b:m.G0=e+48
return
a:return
h:c= *_i32(a,uint32(l0)+372)
if c!=0{goto z
}
bz= *_i32(a,uint32(l0)+364)
if bz!=0{goto A
}
an= *_i32(a,uint32(l0)+8)
if h==0{goto B
}
bF=Fn15379(m,an,0,h)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
w=bF
n:if w!=0{b=w
goto i
}
Fn15273(m,l0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto b
y:bm= *_i32(a,uint32(l0)+296)
ai=Fn15106(m,bm,l2,l1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if ai!=0{g=ai
h=v
goto h
}
Fn15273(m,l0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto b
i:if 0<l4{goto C
}
D: *_i32(a,uint32(l0)+264)= -1
b2= *_i32(a,uint32(l0)+216)
switch b2-1{case 0:goto E
case 1:goto F
default:}
aL= *_i32(a,uint32(l0)+52)
if aL!=0{j=aL
goto j
}
b7= *_i32(a,uint32(l0)+8)
j=b7
j:W= *_i32(a,uint32(j)+16)
if W==0{goto G
}
*_i32(a,uint32(b)+28)=W
*_i32(a,uint32(W)+24)=b
H: *_i32(a,uint32(b)+20)=j
*_i32(a,uint32(j)+16)=b
b8= *_i32(a,uint32(b)+4)
if b8==3{goto o
}
aM= *_i32(a,uint32(l0)+36)
if aM==0{goto o
}
aN=65535
aO= *_i32(a,uint32(aM)+28)
if uint32(aN)<=uint32(aO){goto I
}
aP=aO
J: *_u16(a,uint32(b)+56)=uint16(aP)
o:b9=Fn15194(m,l0,b)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9<0{goto K
}
if l7!=0{goto L
}
X=l6
M:if l3==0{goto f
}
ce= *_i32(a,uint32(b)+36)
if ce!=0{goto f
}
Y=b+36
o=0
cf= *_i32(a,uint32(l0)+312)
if l2==cf{f=o
goto d
}
if l2!=0{goto N
}
a0= *_i32(a,uint32(l0)+484)
a1= *_i32(a,uint32(a0)+20)
if a1==2147483647{f=o
goto d
}
ad=a0
ae=a1
O:ck= *_i32(a,uint32(ad)+24)
if ae<ck{f=o
goto d
}
cl= *_i32(a,uint32(ad))
cm= *_i32(a,uint32(cl+ae*20))
f=cm
d: *_i32(a,uint32(Y))=f
if f!=0{goto f
}
a2=8792038
if l2==a2{goto P
}
if l2==0{goto Q
}
af=l2
ag=a2
R:a3=int32(*_u8(a,uint32(af)))
cn=int32(*_u8(a,uint32(ag)))
if a3!=cn{goto S
}
a4=1
if a3!=0{af=af+a4
ag=ag+a4
goto R
}
D=1
k:if D==0{goto p
}
co=Fn15405(m,b,l2,Y)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if 0<=co{goto p
}
Fn15273(m,l0)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
p:cr= *_i32(a,uint32(Y))
if cr!=0{goto f
}
cs=Fn15353(m,b,0,l2)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if cs==0{goto T
}
if l2!=0{goto U
}
*_i64(a,uint32(e)+16)=0
F=0
Fn15275(m,l0,3,201,1,F,F,F,F,9763045,e+16)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
f:if 0<X{goto V
}
W:cW= *_i32(a,uint32(l0)+104)
if cW==0{goto b
}
cX=int32(*_u8(a,uint32(l0)+136))
if cX&1!=0{goto b
}
ba=l0+108
cY= *_i32(a,uint32(l0)+8)
bb=Fn15534(m,ba,cY)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if 0<bb{goto q
}
bc=0
*_i32(a,uint32(l0)+100)=bc
if bc<=bb{goto q
}
*_i32(a,uint32(l0)+12)=0
q:c0= *_i32(a,uint32(l0)+8)
c1=Fn15530(m,ba,c0)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
c3= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=c1&c3
c4= *_i32(a,uint32(l0)+136)
*_i32(a,uint32(l0)+136)=c4|1
goto b
r:bI= *(*int32)(unsafe.Add(a,_consts[103]))
if bI==0{b=c
goto i
}
bJ= *(*int32)(unsafe.Add(a,_consts[104]))
if bJ==0{b=c
goto i
}
bK= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[bK].(func(*base.Module,int32))(m,c)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
b=c
goto i
s: *_i32(a,uint32(c)+8)=ap
goto r
z:br= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l0)+372)=br
bs= *_i32(a,uint32(l0)+368)
al=1
*_i32(a,uint32(l0)+368)=bs-al
l=0
*_i64(a,uint32(c))=l
*_i64(a,uint32(c)+16)=l
*_i64(a,uint32(c)+40)=l
*_i64(a,uint32(c)+48)=l
*_i32(a,uint32(c)+56)=0
*_i64(a,uint32(c)+32)=l
*_i64(a,uint32(c)+24)=l
*_i64(a,uint32(c)+8)=l
*_i32(a,uint32(c)+4)=al
bt= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(c)+32)=bt
bu= *_i32(a,uint32(l0)+364)
if bu!=0{goto X
}
if h!=0{ap=h
goto s
}
am=Fn15578(m,g)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(c)+8)=am
if am!=0{goto r
}
Fn15273(m,l0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *(*int32)(unsafe.Add(a,_consts[105]))
m.T0[bx].(func(*base.Module,int32))(m,c)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto b
X:ap=g
goto s
A:bA= *_i32(a,uint32(l0)+8)
bB=Fn15379(m,bA,0,g)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
w=bB
goto n
B:ao=0
bD=Fn15378(m,an,ao,g,ao)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
w=bD
goto n
C:aq=l4
x=l5
y=0
Y:ar= *_i32(a,uint32(x+4))
n= *_i32(a,uint32(x))
i=Fn15353(m,0,ar,n)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if i!=0{goto Z
}
Fn15273(m,l0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
aJ=y
aa:aK=aq-1
if aK!=0{aq=aK
x=x+8
y=aJ
goto Y
}
goto D
Z:if y==0{goto ab
}
*_i32(a,uint32(y))=i
ac:if l3==0{goto t
}
if l2!=n{goto t
}
*_i32(a,uint32(b)+36)=i
t:bN= *_i32(a,uint32(l0)+312)
if n==bN{goto e
}
if n!=0{goto ad
}
aH= *_i32(a,uint32(l0)+484)
aI= *_i32(a,uint32(aH)+20)
if aI==2147483647{goto e
}
T=aH
U=aI
ae:bS= *_i32(a,uint32(T)+24)
if U<bS{goto e
}
bT= *_i32(a,uint32(T))
*_i32(a,uint32(bT+U*20))=i
e:bU= *_i32(a,uint32(l0)+32)
if bU!=0{goto g
}
bV= *_i32(a,uint32(l0)+104)
if bV==0{goto g
}
bW= *_i32(a,uint32(l0)+12)
if bW==0{goto g
}
V= *_i32(a,uint32(l0)+8)
if V==0{goto g
}
bX= *_i32(a,uint32(V)+44)
if bX==0{goto g
}
bY=Fn15523(m,l0+108,V,b,l2,i,ar)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=bY&b0
g:aJ=i
goto aa
ab: *_i32(a,uint32(b)+48)=i
goto ac
ad:bO= *_i32(a,uint32(l0)+296)
as= *_i32(a,uint32(bO)+24)
I=base.I32_rotl(as,int32(15))
J=as^15104
z=0
af:at=n+z
au=int32(*_u8(a,uint32(at)))
if au==0{q=I
L=J
goto l
}
A=(J+au)*9
K=base.I32_rotl(A+I,int32(7))*5
if z== -2{q=K
L=A
goto l
}
av=int32(*_u8(a,uint32(at+1)))
if av==0{q=K
L=A
goto l
}
aw=(A+av)*9
I=base.I32_rotl(aw+K,int32(7))*5
J=aw
z=z+2
goto af
ag:P= *_i32(a,uint32(l0)+484)
r= *_i32(a,uint32(P)+4)
if r==0{goto e
}
az= *_i32(a,uint32(P)+12)
aA=(r-1)&ay
aB=az+aA<<3
aC= *_i32(a,uint32(aB))
if aC==0{goto e
}
aD=aA
aE=aC
Q=aB
ah:R= *_i32(a,uint32(Q)+4)
if R==2147483647{goto u
}
if aE!=ay{goto u
}
bP= *_i32(a,uint32(l0)+336)
bQ= *_i32(a,uint32(bP+R<<3))
if bQ==n{T=P
U=R
goto ae
}
u:B=aD+1
bR=base.B2i32(B==r)
if B==r{goto ai
}
aF=B
aj:if B==r{goto ak
}
S=Q+8
al:aG= *_i32(a,uint32(S))
if aG!=0{aD=aF
aE=aG
Q=S
goto ah
}
goto e
am:N=q^L+base.I32_rotl(q,int32(14))
O=N^q+base.I32_rotl(N,int32(26))
ax=O^N+base.I32_rotl(O,int32(5))
ay=ax^O+base.I32_rotl(ax,int32(24))| -2147483648
goto ag
l:goto am
ai:aF=0
goto aj
ak:S=az
goto al
F:b5= *_i32(a,uint32(l0)+8)
b6= *_i32(a,uint32(b5)+48)
j=b6
goto j
E:b3= *_i32(a,uint32(l0)+8)
b4= *_i32(a,uint32(b3)+44)
j=b4
goto j
G: *_i32(a,uint32(j)+12)=b
goto H
I:aP=aN
goto J
K:Fn15401(m,b)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn15359(m,b)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto b
L:cd=int32(*_u8(a,uint32(l0)+276))
if cd&4!=0{goto an
}
aQ=l7
ao:X=l6-aQ
goto M
an:aQ=0
goto ao
N:cg= *_i32(a,uint32(l0)+296)
aR=Fn15100(m,cg,l2)
a=m.M
Z= *_i32(a,uint32(l0)+484)
s= *_i32(a,uint32(Z)+4)
if s==0{f=o
goto d
}
aS= *_i32(a,uint32(Z)+12)
aT=(s-1)&aR
aU=aS+aT<<3
aV= *_i32(a,uint32(aU))
if aV==0{f=o
goto d
}
aW=aT
aX=aV
aa=aU
ap:ab= *_i32(a,uint32(aa)+4)
if ab==2147483647{goto v
}
if aX!=aR{goto v
}
ch= *_i32(a,uint32(l0)+336)
ci= *_i32(a,uint32(ch+ab<<3))
if ci==l2{ad=Z
ae=ab
goto O
}
v:C=aW+1
cj=base.B2i32(C==s)
if C==s{goto aq
}
aY=C
ar:if C==s{goto as
}
ac=aa+8
at:aZ= *_i32(a,uint32(ac))
if aZ!=0{aW=aY
aX=aZ
aa=ac
goto ap
}
f=o
goto d
aq:aY=0
goto ar
as:ac=aS
goto at
P:D=1
goto k
Q:D=0
goto k
S:D=0
goto k
T:Fn15273(m,l0)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto b
U:E=0
*_i32(a,uint32(e)+4)=E
*_i32(a,uint32(e))=l2
Fn15275(m,l0,3,201,1,l2,E,E,E,9763085,e)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto f
V:t=0
a5=X
d=l8
au:G= *_i32(a,uint32(d+4))
if G==0{goto w
}
cx= *_i32(a,uint32(d+8))
if cx!=0{goto w
}
cy= *_i32(a,uint32(l0)+364)
if cy!=0{goto av
}
cH= *_i32(a,uint32(d))
a7=0
ah=Fn15346(m,cH,G,a7,a7)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if ah==0{goto aw
}
cK= *_i32(a,uint32(d+12))
cL= *_i32(a,uint32(d+16))
cM=Fn15334(m,l0,ah,0,cK,cL)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO= *(*int32)(unsafe.Add(a,_consts[105]))
m.T0[cO].(func(*base.Module,int32))(m,ah)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
k=cM
x:if k!=0{goto ax
}
a8=t
ay:a9=a5-1
if a9!=0{t=a8
a5=a9
d=d+20
goto au
}
goto W
w:cQ= *_i32(a,uint32(d))
cR= *_i32(a,uint32(d+12))
cS= *_i32(a,uint32(d+16))
cT=Fn15334(m,l0,cQ,G,cR,cS)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
k=cT
goto x
av:cz= *_i32(a,uint32(l0)+296)
cA= *_i32(a,uint32(d))
a6=Fn15106(m,cz,G,cA)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if a6==0{goto az
}
cD= *_i32(a,uint32(d+12))
cE= *_i32(a,uint32(d+16))
cF=Fn15334(m,l0,a6,0,cD,cE)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
k=cF
goto x
az:Fn15273(m,l0)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto b
aw:Fn15273(m,l0)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto b
ax:if t==0{goto aA
}
*_i32(a,uint32(k)+28)=t
*_i32(a,uint32(t)+24)=k
aB:a8=k
goto ay
aA:cV= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(cV)+44)=k
goto aB
}
func Fn15367(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,bm,bn,bo,k,bp,R,d,bq,A,j,h,e,b,aL,aM int32
var aN,aO,br,bs,bt,bu,I,J,S,s,aP,T,aj,aQ,aR,bv int32
var bw,K,ak,U,al,aS,aT,am,aU,aV,aW,an,B,ao,aX,aY int32
var n,bx,aZ,a0,a1,by,a2,a3,a4,bz,g,bA,bB,bC,bD,bE int32
var a5,bF,bG,ap,p,bH,bI,bJ,L,N,a6,a7,bK,bL,bM,a8 int32
var bN,c,bO,a9,bP,bQ,ba,bb,bR,bS,bT,aq,V,W,X,bU int32
var bV,bc,bd,be,C,D,O,o,l,E,bW,ar,as,at,P,bX int32
var bY,bZ,b0,Y,Z,bf,b1,b2,b3,aa,Q,ab,ac,au,av,aw int32
var ax,ay,t,F,G,u,b4,b5,v,q,bg,b6,b7,az,bh,b8 int32
var b9,aA,aB,ad,ca,f,cb,bi,cc,cd,ce,cf,cg,ch,bj,ci int32
var i,cj,bk,ck,cl,cm,cn,co,aC,aD,aE,aF,aG,cp,H,aH int32
var aI,aJ,bl,cq,cr,cs,w,ct,aK,cu,cv,cw,ae,af,ag,cx int32
var ah,ai int32
var x,y,z int64
_,_=bv,bW
r=0
bm=m.G0
bn=m.G4
if bm-bn<65536{goto H
}
bo=m.G0
k=bo-16
m.G0=k
if l2==0{H=l1
aH=r
aI=r
aJ=k
goto o
}
bp=int32(*_u8(a,uint32(l2)))
if bp==0{H=l1
aH=r
aI=r
aJ=k
goto o
}
R= -1
d=Fn15070(m,50)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if d==0{ah=k
ai=R
goto g
}
if l3!=0{goto I
}
bh= -1
if d==0{aA=bh
goto p
}
b8=int32(*_u8(a,uint32(d)+20))
if b8&3!=0{aA=bh
goto p
}
b9= *_i32(a,uint32(d)+8)
aA=base.B2i32(b9==0)
p:if aA!=0{goto q
}
aB=r
ad=0
J:ca= *(*int32)(unsafe.Add(a,_consts[106]))
f=m.T0[ca].(func(*base.Module,int32)int32)(m,60)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if f==0{w=aB
goto b
}
y=0
*_i64(a,uint32(f)+8)=y
*_i64(a,uint32(f))=y
bi=0
*_i32(a,uint32(f)+56)=bi
*_i64(a,uint32(f)+48)=y
*_i64(a,uint32(f)+40)=y
*_i64(a,uint32(f)+32)=y
*_i64(a,uint32(f)+24)=y
*_i64(a,uint32(f)+16)=y
*_i32(a,uint32(f)+8)=24056016
*_i32(a,uint32(f)+4)=3
cc= *(*int32)(unsafe.Add(a,_consts[103]))
if cc==bi{goto r
}
cd= *(*int32)(unsafe.Add(a,_consts[104]))
if cd==0{goto r
}
ce= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[ce].(func(*base.Module,int32))(m,f)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
r: *_i32(a,uint32(f)+20)=l1
*_i32(a,uint32(f)+32)=l0
cg=Fn15072(m,d)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(f)+40)=cg
if ad==0{aC=f
goto s
}
*_i32(a,uint32(f)+28)=ad
*_i32(a,uint32(ad)+24)=f
aD=l1
aE=f
aF=aB
aG=k
t:Fn15073(m,d)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
H=aD
aH=aE
aI=aF
aJ=aG
o:if H!=0{goto K
}
L:ah=aJ
ai=0
g:m.G0=ah+16
return ai
H:base.Wasm_trap_unreachable()
for{}
h:if ae==0{ah=af
ai=ag
goto g
}
Fn15364(m,ae)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
ah=af
ai=ag
goto g
i:Fn15073(m,d)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *(*int32)(unsafe.Add(a,_consts[105]))
m.T0[cv].(func(*base.Module,int32))(m,n)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
ae=aK
af=k
ag=R
goto h
b:Fn15073(m,d)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
ae=w
af=k
ag=R
goto h
M:Fn15359(m,i)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
Fn15073(m,d)
a=m.M
cs=m.ExcPending
if cs==0{ae=bj
af=k
ag=R
goto h
}
a:return 0
s:aD=l1
aE=aC
aF=aC
aG=k
goto t
q:bj=0
ci= *(*int32)(unsafe.Add(a,_consts[106]))
i=m.T0[ci].(func(*base.Module,int32)int32)(m,60)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if i==0{w=bj
goto b
}
z=0
*_i64(a,uint32(i)+8)=z
*_i64(a,uint32(i))=z
*_i32(a,uint32(i)+56)=0
*_i64(a,uint32(i)+48)=z
*_i64(a,uint32(i)+40)=z
*_i64(a,uint32(i)+32)=z
*_i64(a,uint32(i)+24)=z
*_i64(a,uint32(i)+16)=z
*_i32(a,uint32(i)+8)=24056016
*_i32(a,uint32(i)+4)=3
bk=Fn15578(m,9844351)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i32(a,uint32(i)+40)=bk
if bk==0{goto M
}
cl= *(*int32)(unsafe.Add(a,_consts[103]))
if cl==0{goto u
}
cm= *(*int32)(unsafe.Add(a,_consts[104]))
if cm==0{goto u
}
cn= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[cn].(func(*base.Module,int32))(m,i)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
u: *_i32(a,uint32(i)+20)=l1
*_i32(a,uint32(i)+32)=l0
aC=i
goto s
N:if q!=0{aD=l1
aE=v
aF=q
aG=k
goto t
}
goto q
I:A=l2
j=l3
h=l2
e=r
b=r
v:aL=int32(*_u8(a,uint32(h)))
if aL!=38{goto O
}
if A!=h{goto P
}
Q:if 3<=uint32(j){goto R
}
bv=base.B2i32(j==1)
if j==1{v=e
q=b
goto c
}
bw=int32(*_u8(a,uint32(h)+1))
if bw!=35{goto S
}
if j==2{v=e
q=b
goto c
}
T:K=h+2
ak=0
U=j-3
U:al=int32(*_u8(a,uint32(K)))
if al==59{goto V
}
if 9<uint32((al-48)&255){goto W
}
aS=1114112
aT=ak*10+al-48
if aS<=aT{goto X
}
am=aT
Y:aU=1
aV=U-aU
if aV!= -1{K=K+aU
ak=am
U=aV
goto U
}
C=j+h
D=am
O=0
j:if D==0{aa=O
Q=C
ab=e
ac=b
goto e
}
o=k+6
if 1114111<D{goto Z
}
l=D
aa:E=0
if o==E{Y=E
goto k
}
if l<0{Y=E
goto k
}
if 128<=uint32(l){goto ab
}
*_u8(a,uint32(o))=uint8(l)
Y=1
k:Z=Y
l:bf=k+6
b1=0
*_u8(a,uint32(Z+bf))=uint8(b1)
b2=Fn15084(m,d,bf)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2==0{au=C
av=O
aw=C
ax=e
ay=b
goto w
}
w=b
goto b
c:bg= -1
if d==0{az=bg
goto x
}
b6=int32(*_u8(a,uint32(d)+20))
if b6&3!=0{az=bg
goto x
}
b7= *_i32(a,uint32(d)+8)
az=base.B2i32(b7==0)
x:if az!=0{goto N
}
aB=q
ad=v
goto J
d:if t==F{v=G
q=u
goto c
}
b4=Fn15083(m,d,t,F-t)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4!=0{w=u
goto b
}
v=G
q=u
goto c
ac:t=an
F=ao+1
G=e
u=b
goto d
O:if aL==0{t=A
F=h
G=e
u=b
goto d
}
aM=1
aN=h+aM
aO=j-aM
if aO!=0{j=aO
h=aN
goto v
}
t=A
F=aN
G=e
u=b
goto d
P:br=Fn15083(m,d,A,h-A)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br!=0{w=b
goto b
}
goto Q
w:if av!=0{A=au
j=av
h=aw
e=ax
b=ay
goto v
}
t=au
F=aw
G=ax
u=ay
goto d
e:au=Q
av=aa
aw=Q
ax=ab
ay=ac
goto w
W:aa=U+1
Q=K
ab=e
ac=b
goto e
ad:aa=S+1
Q=I
ab=e
ac=b
goto e
ae:C=I+1
D=J
O=S
goto j
y:aW=1
an=h+aW
B=0
af:ao=h+B
aX=int32(*_u8(a,uint32(ao+1)))
if aX==0{goto ac
}
if aX==59{goto ag
}
aY=B+1
if j-aW!=aY{B=aY
goto af
}
t=an
F=j+h
G=e
u=b
goto d
S:if j==1{v=e
q=b
goto c
}
goto y
R:bt=int32(*_u8(a,uint32(h)+1))
if bt!=35{goto y
}
bu=int32(*_u8(a,uint32(h)+2))
if bu!=120{goto T
}
if j==3{v=e
q=b
goto c
}
I=h+3
J=0
S=j-4
ah:s=int32(*_u8(a,uint32(I)))
if s==59{goto ae
}
aP=48
if uint32((s-aP)&255)<=9{T=s+J<<4-aP
goto z
}
if uint32((s-97)&255)<=5{T=J<<4+s-87
goto z
}
if 5<uint32((s-65)&255){goto ad
}
T=J<<4+s-55
z:if 1114112<=T{goto ai
}
aj=T
aj:aQ=1
aR=S-aQ
if aR!= -1{I=I+aQ
J=aj
S=aR
goto ah
}
C=j+h
D=aj
O=0
goto j
ai:aj=1114112
goto aj
V:C=K+1
D=ak
O=U
goto j
X:am=aS
goto Y
ag:if B!=0{goto ak
}
bc=e
bd=b
al:be=2
aa=j-B-be
Q=ao+be
ab=bc
ac=bd
goto e
ak:n=Fn15577(m,an,B)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if n==0{w=b
goto b
}
if l0==0{goto f
}
aZ= *_i32(a,uint32(l0)+44)
if aZ==0{goto A
}
a0= *_i32(a,uint32(aZ)+48)
if a0==0{goto A
}
a1=Fn15177(m,a0,n)
a=m.M
if a1!=0{g=a1
goto B
}
A:by= *_i32(a,uint32(l0)+40)
if by==1{goto f
}
a2= *_i32(a,uint32(l0)+48)
if a2==0{goto f
}
a3= *_i32(a,uint32(a2)+48)
if a3==0{goto f
}
a4=Fn15177(m,a3,n)
a=m.M
if a4!=0{g=a4
goto B
}
f:bz=Fn15111(m,n)
a=m.M
g=bz
B:if g!=0{goto am
}
an:a5= -1
if d==0{ap=a5
goto C
}
bF=int32(*_u8(a,uint32(d)+20))
if bF&3!=0{ap=a5
goto C
}
bG= *_i32(a,uint32(d)+8)
ap=base.B2i32(bG==0)
C:if ap!=0{goto ao
}
p=Fn15368(m,l0,0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if p==0{aK=b
goto i
}
bI=Fn15072(m,d)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(p)+20)=l1
*_i32(a,uint32(p)+40)=bI
if e==0{goto ap
}
*_i32(a,uint32(p)+28)=e
*_i32(a,uint32(e)+24)=p
L=p
N=b
D:if g==0{goto m
}
a6= *_i32(a,uint32(g)+72)
if a6&1!=0{goto m
}
a7= *_i32(a,uint32(g)+40)
if a7==0{goto m
}
*_i32(a,uint32(g)+72)=a6|8
bK=Fn15367(m,l0,g,a7,-1)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *_i32(a,uint32(g)+72)
a8=bM& -9
*_i32(a,uint32(g)+72)=a8
if bK<0{aK=N
goto i
}
*_i32(a,uint32(g)+72)=a8|1
m:bN= *(*int32)(unsafe.Add(a,_consts[106]))
c=m.T0[bN].(func(*base.Module,int32)int32)(m,60)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if c!=0{goto aq
}
ba=n
bb=27899024
ar:bR= *_i32(a,uint32(bb))
m.T0[bR].(func(*base.Module,int32))(m,ba)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
E:if c==0{w=N
goto b
}
*_i32(a,uint32(c)+16)=g
*_i32(a,uint32(c)+20)=l1
if g!=0{goto as
}
at:aq=0
if L==aq{goto au
}
*_i32(a,uint32(c)+28)=L
*_i32(a,uint32(L)+24)=c
V=aq
W=c
X=N
n:bU= *(*int32)(unsafe.Add(a,_consts[105]))
m.T0[bU].(func(*base.Module,int32))(m,V)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bc=W
bd=X
goto al
am:bA= *_i32(a,uint32(g)+48)
if bA==6{goto av
}
bE=int32(*_u8(a,uint32(g)+72))
if bE&8!=0{V=n
W=e
X=b
goto n
}
goto an
av:bB= *_i32(a,uint32(g)+40)
bC=Fn15084(m,d,bB)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC==0{V=n
W=e
X=b
goto n
}
aK=b
goto i
ao:L=e
N=b
goto D
ap:L=p
N=p
goto D
aq:x=0
*_i64(a,uint32(c)+32)=x
*_i64(a,uint32(c))=x
*_i64(a,uint32(c)+8)=x
a9=0
*_i32(a,uint32(c)+56)=a9
*_i64(a,uint32(c)+48)=x
*_i64(a,uint32(c)+40)=x
*_i64(a,uint32(c)+24)=x
*_i64(a,uint32(c)+16)=x
*_i32(a,uint32(c)+32)=l0
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c)+8)=n
bP= *(*int32)(unsafe.Add(a,_consts[103]))
if bP==a9{goto E
}
bQ= *(*int32)(unsafe.Add(a,_consts[104]))
if bQ==0{goto E
}
ba=c
bb=28160044
goto ar
as: *_i32(a,uint32(c)+12)=g
bT= *_i32(a,uint32(g)+40)
*_i32(a,uint32(c)+40)=bT
goto at
au:V=aq
W=c
X=c
goto n
Z:l=65533
goto aa
ab:bW=base.B2i32(uint32(l)<2048)
if uint32(l)<2048{goto aw
}
if uint32(l)<65536{goto ax
}
if 1114111<uint32(l){Y=E
goto k
}
ar=1
as=240
at=18
P=12
F:bX=as|int32(uint32(l)>>(uint(at)%32))
*_u8(a,uint32(o))=uint8(bX)
bY=int32(uint32(l)>>(uint(P)%32))&63|128
*_u8(a,uint32(o)+1)=uint8(bY)
if uint32(l)<2048{goto ay
}
bZ=int32(uint32(l)>>(uint(P-6)%32))&63|128
*_u8(a,uint32(o)+2)=uint8(bZ)
if ar==0{goto az
}
b0=int32(uint32(l)>>(uint(P-12)%32))&63|128
*_u8(a,uint32(o)+3)=uint8(b0)
Z=k+10-o
goto l
aw:ar=E
as=192
at=6
P=0
goto F
ax:ar=E
as=224
at=12
P=6
goto F
ay:Z=k+8-o
goto l
az:Z=k+9-o
goto l
K:bl= *_i32(a,uint32(H)+12)
if bl!=0{goto aA
}
G: *_i32(a,uint32(H)+16)=aH
*_i32(a,uint32(H)+12)=aI
goto L
aA:Fn15364(m,bl)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto G
goto G
}
func Fn15371(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,r,j,s,t,f,k,u,d,g,v,w,x,y,l int32
var z,A,B,C,b,D,c,E,h,F,G,i,H,I,J,K int32
var L,N,O,P,Q,R,S,T,U,n,V,W,X,Y,e,o int32
var Z int32
_,_,_,_,_=F,I,O,R,T
p=m.G0
q=m.G4
if p-q<65536{goto h
}
r=m.G0
m.G0=r-32
if l1==0{goto i
}
if l2!=0{d=0
g=0
goto e
}
j=1
if l0==0{goto f
}
s= *_i32(a,uint32(l0)+4)
if s==13{f=4
goto g
}
t= *_i32(a,uint32(l0)+60)
if t==0{goto f
}
f=0
g:k= *_i32(a,uint32(l1)+20)
if k==0{d=j
g=f
goto e
}
u= *_i32(a,uint32(k)+4)
d=j
g=f|base.B2i32(u==2)
e:if l1==0{goto j
}
if d!=0{goto d
}
x= *_i32(a,uint32(l1)+4)
if 1<uint32(x-3){goto d
}
y= *_i32(a,uint32(l1)+24)
if y!=0{goto d
}
l= *_i32(a,uint32(l1)+40)
if l==0{goto k
}
B=Fn15578(m,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=B
c:o=e
l:Z=m.G0
m.G0=Z+32
return o
h:base.Wasm_trap_unreachable()
for{}
i:o=0
goto l
f:f=2
goto g
j:v=Fn15578(m,9844351)
a=m.M
w=m.ExcPending
if w==0{e=v
goto c
}
a:return 0
d:b=Fn15070(m,50)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if b!=0{goto m
}
n:e=0
goto c
k:z=Fn15578(m,9844351)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e=z
goto c
m:c=l1
o:E= *_i32(a,uint32(c)+4)
switch E-3{case 0,1:goto p
case 2:goto q
default:}
b:n= *_i32(a,uint32(c)+24)
if n!=0{c=n
goto o
}
V=Fn15072(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn15073(m,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e=V
goto c
r:Fn15073(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto n
q:if d==0{goto s
}
O=Fn15083(m,b,9582293,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(c)+8)
R=Fn15084(m,b,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn15083(m,b,9360477,1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
p:h= *_i32(a,uint32(c)+40)
if h==0{goto b
}
if d==0{goto t
}
i=Fn15537(m,h,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if i==0{goto r
}
I=Fn15084(m,b,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *(*int32)(unsafe.Add(a,_consts[105]))
m.T0[K].(func(*base.Module,int32))(m,i)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
t:F=Fn15084(m,b,h)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
s:Fn15369(m,b,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
goto b
}
func Fn15762(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,D,E,aW,q,t,g,r,e,af,s,u,ag,N,ah,ai int32
var aj,ak,al,am,O,an,ao,ap,aq,F,aX,x,y,z,aY,aZ int32
var P,ar,G,a0,Q,as,at,au,av,a1,aw,R,ax,ay,az,a2 int32
var A,aA,i,a3,aB,aC,S,T,a4,U,V,aD,a5,B,a6,a7 int32
var a8,a9,ba,W,aE,H,aF,bb,X,bc,aG,bd,Y,v,be,w int32
var aH,aI,bf,aJ,Z,I,aa,l,bg,ab,C,bh,ac,J,aK,bi int32
var k,K,n,o,f,bj,bk,bl,bm,p,aL,bn,h,bo,aM,bp int32
var aN,aO,aP,bq,L,br,bs,bt,bu,ad,aQ,bv,bw,j,aR,bx int32
var ae,aS,aT,d,aU,by,bz,aV,b int32
_,_,_=aW,aZ,bi
c=0
if l0==l1{goto i
}
if l0==0{b=c
goto a
}
if l1==0{b=c
goto a
}
D= *_i32(a,uint32(l0)+4)
if D==6{goto i
}
E= *_i32(a,uint32(l1)+4)
if E==6{goto i
}
aW=base.B2i32(uint32(E)<uint32(D))
if uint32(E)<uint32(D){goto r
}
q=l0
s:t= *_i32(a,uint32(q)+4)
if uint32(E)<uint32(D){goto t
}
g=l1
u:r= *_i32(a,uint32(g)+4)
if t==r{goto c
}
if uint32(t-1)<6{goto c
}
if uint32(r-1)<6{goto c
}
if uint32(r)<uint32(t){goto v
}
e=r
w:if uint32(t)<uint32(r){goto x
}
af=r
y:switch af-7{case 0:goto z
default:case 2:goto A
case 4:goto B
case 6:goto C
case 8:goto D
case 93:goto E
case 94,95,96,97,98,100,101,102,104,105,106,108,109,110,111,112,113,114,116,117,118,120,121,122,123,125,126,127,128:b=c
goto a
case 99:goto F
case 103:goto G
case 107:goto H
case 115:goto I
case 119:goto J
case 124:goto K
}
c:switch t-2{case 0:goto L
case 1:goto M
default:case 3:goto N
}
i:b=1
a:return b
r:q=l1
goto s
t:g=l0
goto u
v:e=t
goto w
I:if 125<uint32(e){b=c
goto a
}
goto c
K:if uint32(e)<136{goto c
}
b=c
goto a
J:if uint32(e)<131{goto c
}
b=c
goto a
H:if uint32(e)<122{goto c
}
b=c
goto a
G:if uint32(e)<114{goto c
}
b=c
goto a
F:if uint32(e)<110{goto c
}
b=c
goto a
E:if uint32(e)<106{goto c
}
b=c
goto a
D:if uint32(e-114)<22{b=c
goto a
}
if uint32(e-106)<4{b=c
goto a
}
if e!=14{goto c
}
b=c
goto a
C:switch e-14{case 0,1,86,87,88,89,90,91,92,93,94,95,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121:b=c
goto a
default:goto c
}
B:if uint32(e-114)<22{b=c
goto a
}
if uint32(e-106)<4{b=c
goto a
}
if e!=12{goto c
}
b=c
goto a
A:if uint32(e-106)<30{b=c
goto a
}
if e!=10{goto c
}
b=c
goto a
z:if uint32(e-100)<22{b=c
goto a
}
if uint32(e-126)<5{b=c
goto a
}
if e!=8{goto c
}
b=c
goto a
x:af=t
goto y
b:aU=0
by= *_i32(a,uint32(q)+28)
bz= *_i32(a,uint32(g)+28)
if by==bz{goto O
}
aV=base.B2i32(d==aU)
P:if aV==0{b=aU
goto a
}
goto i
M:if r!=3{goto Q
}
aI= *_i32(a,uint32(q)+52)
if aI<=0{d=c
goto b
}
bf= *_i32(a,uint32(g)+52)
aJ=aI
Z=0
I=bf
R:if 0<I{goto S
}
ae=aJ
aS=I
T:aT=Z+1
if aT<ae{aJ=ae
Z=aT
I=aS
goto R
}
d=0
goto b
L:i= *_i32(a,uint32(q)+32)
if r==2{goto U
}
aB=0
if i<=255{goto V
}
if uint32(i)<55296{goto h
}
if uint32(i-57344)<8190{goto h
}
if uint32(i-65536)<=1048575{goto h
}
w= -1
j:if w<0{goto W
}
aH=w
X:d=aH
goto b
N:s= *_i32(a,uint32(g)+20)
u= *_i32(a,uint32(q)+20)
if l2==0{goto Y
}
if u==0{goto m
}
ag=int32(*_u8(a,uint32(u)))
if ag==0{goto m
}
N=u
ah=ag
Z:if 124==ah{goto aa
}
ai=N+1
aj=int32(*_u8(a,uint32(ai)))
if aj!=0{N=ai
ah=aj
goto Z
}
m:ak=0
ab:al=0
if s==al{goto n
}
am=int32(*_u8(a,uint32(s)))
if am==0{goto n
}
O=s
an=am
ac:if 124==an{goto ad
}
ao=O+1
ap=int32(*_u8(a,uint32(ao)))
if ap!=0{O=ao
an=ap
goto ac
}
n:aq=0
ae:if base.B2i32(ak!=al)==base.B2i32(aq==0){b=c
goto a
}
F=0
if s==u{aA=1
goto af
}
if u==0{A=F
goto k
}
if s==0{A=F
goto k
}
aX=int32(*_u8(a,uint32(s)))
x=s
y=u
z=aX
ag:aY=int32(*_u8(a,uint32(y)))
if aY!=z{goto ah
}
a1=int32(*_u8(a,uint32(x)+1))
aw=y
R=a1
ax=x+1
ai:ay=aw+1
if R!=0{x=ax
y=ay
z=R
goto ag
}
az=ay
aj:a2=int32(*_u8(a,uint32(az)))
A=base.B2i32(a2==0)
k:aA=A
af:d=aA
goto b
Y:d=base.B2i32(s!=u)
goto b
aa:ak=N
goto ab
ad:aq=O
goto ae
ah:aZ=base.B2i32(z==42)
if z==42{goto ak
}
P=x
al:ar=int32(*_u8(a,uint32(P)))
if ar==0{A=F
goto k
}
if z==42{goto am
}
G=y
an:a0=int32(*_u8(a,uint32(G)))
if a0!=42{A=F
goto k
}
Q=P
as=ar
ao:at=124
if as==at{aw=G
R=at
ax=Q
goto ai
}
au=Q+1
av=int32(*_u8(a,uint32(au)))
if av!=0{Q=au
as=av
goto ao
}
az=G+1
goto aj
ak:P=y
goto al
am:G=x
goto an
U:a3= *_i32(a,uint32(g)+32)
d=base.B2i32(i==a3)
goto b
ap:be= *_i32(a,uint32(g)+32)
w=base.B2i32(i==be)
goto j
g:w=v
goto j
h:S= *_i32(a,uint32(g)+4)
if uint32(S-100)<37{goto o
}
switch S-1{case 0,3,4:v= -1
goto g
case 1:goto ap
case 2:goto aq
case 5,6,7,8,9,10,11,12,13,14,15:goto o
default:Y=aB
}
p:v=Y
goto g
V:if 31<i{goto h
}
aC= -1
if 13<uint32(i){v=aC
goto g
}
if int32(1)<<(uint(i)%32)&9728==0{v=aC
goto g
}
goto h
o:X=0
bc= *_i32(a,uint32(g)+20)
aG=Fn15789(m,S,i,X,X,bc)
a=m.M
bd= *_i32(a,uint32(g)+28)
if bd==X{Y=aG
goto p
}
Y=base.B2i32(aG==0)
goto p
aq:T=0
a4= *_i32(a,uint32(g)+52)
if a4<=T{v=T
goto g
}
U=T
V=0
aD=aB
ar:a5= *_i32(a,uint32(g)+56)
B= *_i32(a,uint32(a5+V))
a6= *_i32(a,uint32(B))
a7= *_i32(a,uint32(B)+4)
a8= *_i32(a,uint32(B)+8)
a9= *_i32(a,uint32(B)+12)
ba= *_i32(a,uint32(B)+16)
W=Fn15789(m,a7,i,a8,a9,ba)
a=m.M
switch a6{case 0:goto as
default:case 2:goto at
}
if W==0{H=1
goto l
}
w=0
goto j
au:v=H
goto g
l:aF=aD+1
bb= *_i32(a,uint32(g)+52)
if aF<bb{U=H
V=V+4
aD=aF
goto ar
}
goto au
as:if W!=0{goto av
}
aE=U
aw:H=aE
goto l
at:if W==0{H=U
goto l
}
w=0
goto j
av:aE=1
goto aw
W:aH=1
goto X
Q:d=1
goto b
S:aa=0
l=I
ax:bg= *_i32(a,uint32(q)+56)
ab= *_i32(a,uint32(bg+Z<<2))
C= *_i32(a,uint32(ab)+4)
if C==3{j=l
goto e
}
if C&-2==4{j=l
goto e
}
bh= *_i32(a,uint32(g)+56)
ac= *_i32(a,uint32(bh+aa<<2))
J= *_i32(a,uint32(ac)+4)
aK=3
if uint32(J-aK)<uint32(aK){j=l
goto e
}
bi=base.B2i32(uint32(J)<uint32(C))
if uint32(J)<uint32(C){goto ay
}
k=ac
az:K=1
if uint32(J)<uint32(C){goto aA
}
n=ab
aB:o= *_i32(a,uint32(n)+4)
if o==6{h=K
goto d
}
f= *_i32(a,uint32(k)+4)
if f==6{h=K
goto d
}
if o==1{j=l
goto e
}
if f==1{j=l
goto e
}
if o==f{goto aC
}
if o!=2{goto aD
}
aL= *_i32(a,uint32(k))
bn= *_i32(a,uint32(n))
if bn==0{goto aE
}
if aL!=0{goto q
}
aF:aN=K
aO=0
aG:aP= *_i32(a,uint32(n)+8)
bq= *_i32(a,uint32(n)+12)
if bq<aP{j=l
goto e
}
L=aP
aH:br= *_i32(a,uint32(k)+4)
bs= *_i32(a,uint32(k)+8)
bt= *_i32(a,uint32(k)+12)
bu= *_i32(a,uint32(k)+16)
ad=Fn15789(m,br,L,bs,bt,bu)
a=m.M
if 0<=ad{goto aI
}
aJ:bw= *_i32(a,uint32(g)+52)
j=bw
e:aR=aa+1
if aR<j{aa=aR
l=j
goto ax
}
bx= *_i32(a,uint32(q)+52)
ae=bx
aS=j
goto T
ay:k=ab
goto az
q:aN=0
aO=1
goto aG
d:bo= *_i32(a,uint32(n))
aM=0
bp= *_i32(a,uint32(k))
if base.B2i32(bo==aM)!=base.B2i32(bp==aM){goto aK
}
if h==0{j=l
goto e
}
d=1
goto b
aA:n=ac
goto aB
f:h=0
goto d
aC:if o!=2{h=K
goto d
}
bj= *_i32(a,uint32(n)+12)
bk= *_i32(a,uint32(k)+8)
if bj<bk{goto f
}
bl= *_i32(a,uint32(k)+12)
bm= *_i32(a,uint32(n)+8)
h=base.B2i32(bm<=bl)
goto d
aL:switch o-100{case 0:goto aM
default:case 6:goto aN
case 10:goto aO
case 14:goto aP
case 22:goto aQ
case 26:goto aR
case 31:goto aS
}
if 135<uint32(f){d=p
goto b
}
goto f
aT:if f==16{goto f
}
d=p
goto b
aU:if f==14{goto f
}
d=p
goto b
aV:if f==12{goto f
}
d=p
goto b
aW:if f==10{goto f
}
d=p
goto b
aX:if f==8{goto f
}
d=p
goto b
aD:p=1
if o==136{d=p
goto b
}
if f==136{d=p
goto b
}
if base.B2i32(99<uint32(f))&base.B2i32(100<=uint32(o))!=0{goto aL
}
switch o-7{case 0:goto aX
default:d=p
goto b
case 2:goto aW
case 4:goto aV
case 6:goto aU
case 8:goto aT
}
aE:if aL!=0{goto aF
}
goto q
aS:h=base.B2i32(uint32(f-132)<3)
goto d
aR:h=base.B2i32(uint32(f-127)<4)
goto d
aQ:h=base.B2i32(uint32(f-123)<3)
goto d
aP:h=base.B2i32(uint32(f-115)<7)
goto d
aO:h=base.B2i32(uint32(f-111)<3)
goto d
aN:h=base.B2i32(uint32(f-107)<3)
goto d
aM:h=base.B2i32(uint32(f-101)<5)
goto d
aK:if h!=0{j=l
goto e
}
d=1
goto b
aI:aQ=1
if aN&base.B2i32(ad==0)!=0{d=aQ
goto b
}
if aO&base.B2i32(ad==1)!=0{d=aQ
goto b
}
bv= *_i32(a,uint32(n)+12)
if base.B2i32(bv<=L)==0{L=L+1
goto aH
}
goto aJ
O:aV=d
goto P
}
func Fn15789(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,aQ,ij,f,Z,aJ,jD,k,aR,jE,aS,aT,aU,ik,jF,jG int32
var aV,aW,aX,jH,aY,aZ,a0,il,jI,jJ,a1,a2,aa,a3,d,l int32
var n,jK,o,a4,jL,a5,a6,a7,im,jM,jN,a8,a9,ba,jO,bb int32
var bc,bd,in,jP,jQ,be,bf,ab,bg,jR,p,bh,jS,bi,bj,bk int32
var io,jT,jU,bl,bm,bn,jV,bo,bp,bq,ip,jW,jX,br,bs,ac int32
var bt,aK,iq,ir,jY,q,bu,jZ,bv,bw,bx,is,j0,j1,by,bz int32
var bA,j2,bB,bC,bD,it,j3,j4,bE,bF,ad,bG,aL,j5,r,bH int32
var j6,bI,bJ,bK,iu,j7,j8,bL,bM,bN,j9,bO,bP,bQ,iv,ka int32
var kb,bR,bS,ae,aM,kc,s,bT,kd,bU,bV,bW,iw,ke,kf,bX int32
var bY,bZ,kg,b0,b1,b2,ix,kh,ki,b3,b4,af,aN,kj,t,b5 int32
var kk,b6,b7,b8,iy,kl,km,b9,ca,cb,kn,cc,cd,ce,iz,ko int32
var kp,cf,cg,ag,ch,kq,u,ci,kr,cj,ck,cl,iA,ks,kt,cm int32
var cn,co,ku,cp,cq,cr,iB,kv,kw,cs,ct,ah,cu,kx,v,cv int32
var ky,cw,cx,cy,iC,kz,kA,cz,cA,cB,kB,cC,cD,cE,iD,kC int32
var kD,cF,cG,ai,cH,kE,w,cI,kF,cJ,cK,cL,iE,kG,kH,cM int32
var cN,cO,kI,cP,cQ,cR,iF,kJ,kK,cS,cT,aj,cU,kL,x,cV int32
var kM,cW,cX,cY,iG,kN,kO,cZ,c0,c1,kP,c2,c3,c4,iH,kQ int32
var kR,c5,c6,ak,c7,kS,y,c8,kT,c9,da,db,iI,kU,kV,dc int32
var dd,de,kW,df,dg,dh,iJ,kX,kY,di,dj,al,dk,kZ,z,dl int32
var k0,dm,dn,do,iK,k1,k2,dp,dq,dr,k3,ds,dt,du,iL,k4 int32
var k5,dv,dw,am,dx,k6,A,dy,k7,dz,dA,dB,iM,k8,k9,dC int32
var dD,dE,la,dF,dG,dH,iN,lb,lc,dI,dJ,an,dK,ld,B,dL int32
var le,dM,dN,dO,iO,lf,lg,dP,dQ,dR,lh,dS,dT,dU,iP,li int32
var lj,dV,dW,ao,dX,lk,C,dY,ll,dZ,d0,d1,iQ,lm,ln,d2 int32
var d3,d4,lo,d5,d6,d7,iR,lp,lq,d8,d9,ap,ea,eb,lr,D int32
var ec,ls,ed,ee,ef,iS,lt,lu,eg,eh,ei,lv,ej,ek,el,iT int32
var lw,lx,em,en,aq,eo,ly,E,ep,lz,eq,er,es,iU,lA,lB int32
var et,eu,ev,lC,ew,ex,ey,iV,lD,lE,ez,eA,ar,eB,as,F int32
var lF,G,eC,lG,eD,eE,eF,iW,lH,lI,eG,eH,eI,lJ,eJ,eK int32
var eL,iX,lK,lL,eM,eN,at,eO,lM,H,eP,lN,eQ,eR,eS,iY int32
var lO,lP,eT,eU,eV,lQ,eW,eX,eY,iZ,lR,lS,eZ,e0,au,e1 int32
var i0,i1,i2,lT,I,e2,lU,e3,e4,e5,i3,lV,lW,e6,e7,e8 int32
var lX,e9,fa,fb,i4,lY,lZ,fc,fd,av,fe,l5,J,ff,l6,fg int32
var fh,fi,i5,l7,l8,fj,fk,fl,l9,fm,fn,fo,i6,ma,mb,fp int32
var fq,aw,fr,mc,K,fs,md,ft,fu,fv,i7,me,mf,fw,fx,fy int32
var mg,fz,fA,fB,i8,mh,mi,fC,fD,ax,fE,i9,ja,jb,mj,L int32
var fF,mk,fG,fH,fI,jc,ml,mm,fJ,fK,fL,mn,fM,fN,fO,jd int32
var mo,mp,fP,fQ,ay,fR,mq,N,fS,mr,fT,fU,fV,je,ms,mt int32
var fW,fX,fY,mu,fZ,f0,f1,jf,mv,mw,f2,f3,az,f4,i,g int32
var mx,O,f5,my,f6,f7,f8,jg,mz,mA,f9,ga,gb,mB,gc,gd int32
var ge,jh,mC,mD,gf,gg,aA,gh,mE,P,gi,mF,gj,gk,gl,ji int32
var mG,mH,gm,gn,gp,mI,gq,gr,gs,jj,mJ,mK,gt,gu,aB,gv int32
var mL,Q,gw,mM,gx,gy,gz,jk,mN,mO,gA,gB,gC,mP,gD,gE int32
var gF,jl,mQ,mR,gG,gH,aC,gI,mS,R,gJ,mT,gK,gL,gM,jm int32
var mU,mV,gN,gO,gP,mW,gQ,gR,gS,jn,mX,mY,gT,gU,aD,gV int32
var mZ,S,gW,m0,gX,gY,gZ,jo,m1,m2,g0,g1,g2,m3,g3,g4 int32
var g5,jp,m4,m5,g6,g7,aE,g8,m6,T,g9,m7,ha,hb,hc,jq int32
var m8,m9,hd,he,hf,na,hg,hh,hi,jr,nb,nc,hj,hk,aF,hl int32
var nd,U,hm,ne,hn,ho,hp,js,nf,ng,hq,hr,hs,nh,ht,hu int32
var hv,jt,ni,nj,hw,hx,aG,hy,aO,ju,hz,hA,hB,V,nk,aP int32
var nl,hC,hD,h,hE,nm,hF,hG,hH,jv,nn,no,hI,hJ,hK,np int32
var hL,hM,hN,jw,nq,nr,hO,hP,W,hQ,jx,jy,e,ns,X,hR int32
var nt,hS,hT,hU,jz,nu,nv,hV,hW,hX,nw,hY,hZ,h0,jA,nx int32
var ny,h1,h2,aH,h3,nz,Y,h4,nA,h5,h6,h7,jB,nB,nC,h8 int32
var h9,ia,nD,ib,ic,id,jC,nE,nF,ie,ig,aI,ih,b,c,ii int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=jD,jK,jR,jY,j5,kc,kj,kq,kx,kE,kL,kS,kZ,k6,ld,lk
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=lr,ly,lF,lM,lT,l5,mc,mj,mq,mx,mE,mL,mS,mZ,m6,nd
_,_,_=nl,ns,nz
j=0
switch l0-1{case 0,2,3,4:ii= -1
goto O
case 1:goto aG
case 5:goto aH
case 6:aQ=j
goto P
case 7:goto aI
case 8:f=j
goto Q
case 9:goto aJ
case 10:d=j
goto R
case 11:goto aK
case 12:ir=j
goto S
case 13:goto aL
case 14:goto aM
case 15:aL=j
goto T
default:e=j
case 99:goto aN
case 100:goto aO
case 101:goto aP
case 102:goto aQ
case 103:goto aR
case 104:goto aS
case 105:goto aT
case 106:goto aU
case 107:goto aV
case 108:goto aW
case 109:goto aX
case 110:goto aY
case 111:goto aZ
case 112:goto a0
case 113:goto a1
case 114:goto a2
case 115:goto a3
case 116:goto a4
case 117:goto a5
case 118:goto a6
case 119:goto a7
case 120:goto a8
case 121:goto a9
case 122:goto ba
case 123:goto bb
case 124:goto bc
case 125:goto bd
case 126:goto be
case 127:goto bf
case 128:goto bg
case 129:goto bh
case 130:goto bi
case 131:goto bj
case 132:goto bk
case 133:goto bl
case 135:goto bm
}
b:return e
O:return ii
a:if c==0{ii=b
goto O
}
ii=base.B2i32(b==0)
goto O
U:if l1==95{b=aK
c=d
goto a
}
if 256<=l1{goto bn
}
b=base.B2i32(l1==183)
c=d
goto a
V:if l1==171{e=i9
goto b
}
return base.B2i32(l1==8249)
W:return base.B2i32(l1==1114109)
bo:if int32(1)<<(uint(iq)%32)&8195==0{goto U
}
b=aK
c=d
goto a
bp:switch l1-1048573{case 0,3:e=aO
goto b
default:goto W
}
bm:ju=0
if l4==ju{jy= -1
goto bq
}
hz=127
hA=ju
br:hB=base.I32_div_s(hz+hA,int32(2))
V=hB*20
nk= *_i32(a,uint32(V)+uint32(_consts[107]))
aP=Fn37990(m,l4,nk)
a=m.M
if aP!=0{goto bs
}
h=0
if V+24103444==h{W=h
goto e
}
if uint32(l1)<=65535{goto bt
}
hK= *_i32(a,uint32(V)+uint32(_consts[108]))
if hK==0{W=h
goto e
}
if hK<=0{W=h
goto e
}
np= *_i32(a,uint32(V)+uint32(_consts[109]))
hL=hK-1
hM=h
bu:hN=int32(uint32(hL+hM)>>1)
jw=np+hN<<3
nq= *_i32(a,uint32(jw))
if uint32(l1)<uint32(nq){goto bv
}
nr= *_i32(a,uint32(jw)+4)
if uint32(l1)<=uint32(nr){goto bw
}
hO=hL
hP=hN+1
bx:if hP<=hO{hL=hO
hM=hP
goto bu
}
by:W=0
e:hQ=W
X:jx=hQ
bz:jy=jx
bq:e=jy
goto b
bl:aO=1
if 1048572<l1{goto bp
}
if l1==57344{e=aO
goto b
}
if l1==63743{e=aO
goto b
}
if l1==983040{e=aO
goto b
}
goto W
bk:nd=24103344
U=0
if uint32(l1)<=65535{goto bA
}
hs= *(*int32)(unsafe.Add(a,_consts[110]))
if hs==0{aG=U
goto g
}
if hs<=0{aG=U
goto g
}
nh= *(*int32)(unsafe.Add(a,_consts[111]))
ht=hs-1
hu=U
bB:hv=int32(uint32(ht+hu)>>1)
jt=nh+hv<<3
ni= *_i32(a,uint32(jt))
if uint32(l1)<uint32(ni){goto bC
}
nj= *_i32(a,uint32(jt)+4)
if uint32(l1)<=uint32(nj){goto bD
}
hw=ht
hx=hv+1
bE:if hx<=hw{ht=hw
hu=hx
goto bB
}
bF:aG=0
g:hy=aG
Y:return hy
bj:return base.B2i32(uint32(l1)<32)|base.B2i32(uint32(l1-127)<33)
bi:m6=24092500
T=0
if uint32(l1)<=65535{goto bG
}
hf= *(*int32)(unsafe.Add(a,_consts[112]))
if hf==0{aF=T
goto h
}
if hf<=0{aF=T
goto h
}
na= *(*int32)(unsafe.Add(a,_consts[113]))
hg=hf-1
hh=T
bH:hi=int32(uint32(hg+hh)>>1)
jr=na+hi<<3
nb= *_i32(a,uint32(jr))
if uint32(l1)<uint32(nb){goto bI
}
nc= *_i32(a,uint32(jr)+4)
if uint32(l1)<=uint32(nc){goto bJ
}
hj=hg
hk=hi+1
bK:if hk<=hj{hg=hj
hh=hk
goto bH
}
bL:aF=0
h:hl=aF
Z:return hl
bh:mZ=24102824
S=0
if uint32(l1)<=65535{goto bM
}
g2= *(*int32)(unsafe.Add(a,_consts[114]))
if g2==0{aE=S
goto i
}
if g2<=0{aE=S
goto i
}
m3= *(*int32)(unsafe.Add(a,_consts[115]))
g3=g2-1
g4=S
bN:g5=int32(uint32(g3+g4)>>1)
jp=m3+g5<<3
m4= *_i32(a,uint32(jp))
if uint32(l1)<uint32(m4){goto bO
}
m5= *_i32(a,uint32(jp)+4)
if uint32(l1)<=uint32(m5){goto bP
}
g6=g3
g7=g5+1
bQ:if g7<=g6{g3=g6
g4=g7
goto bN
}
bR:aE=0
i:g8=aE
aa:return g8
bg:mS=24102708
R=0
if uint32(l1)<=65535{goto bS
}
gP= *(*int32)(unsafe.Add(a,_consts[116]))
if gP==0{aD=R
goto j
}
if gP<=0{aD=R
goto j
}
mW= *(*int32)(unsafe.Add(a,_consts[117]))
gQ=gP-1
gR=R
bT:gS=int32(uint32(gQ+gR)>>1)
jn=mW+gS<<3
mX= *_i32(a,uint32(jn))
if uint32(l1)<uint32(mX){goto bU
}
mY= *_i32(a,uint32(jn)+4)
if uint32(l1)<=uint32(mY){goto bV
}
gT=gQ
gU=gS+1
bW:if gU<=gT{gQ=gT
gR=gU
goto bT
}
bX:aD=0
j:gV=aD
ab:return gV
bf:mL=24102640
Q=0
if uint32(l1)<=65535{goto bY
}
gC= *(*int32)(unsafe.Add(a,_consts[118]))
if gC==0{aC=Q
goto k
}
if gC<=0{aC=Q
goto k
}
mP= *(*int32)(unsafe.Add(a,_consts[119]))
gD=gC-1
gE=Q
bZ:gF=int32(uint32(gD+gE)>>1)
jl=mP+gF<<3
mQ= *_i32(a,uint32(jl))
if uint32(l1)<uint32(mQ){goto b0
}
mR= *_i32(a,uint32(jl)+4)
if uint32(l1)<=uint32(mR){goto b1
}
gG=gD
gH=gF+1
b2:if gH<=gG{gD=gG
gE=gH
goto bZ
}
b3:aC=0
k:gI=aC
ac:return gI
be:mE=24102352
P=0
if uint32(l1)<=65535{goto b4
}
gp= *(*int32)(unsafe.Add(a,_consts[120]))
if gp==0{aB=P
goto l
}
if gp<=0{aB=P
goto l
}
mI= *(*int32)(unsafe.Add(a,_consts[121]))
gq=gp-1
gr=P
b5:gs=int32(uint32(gq+gr)>>1)
jj=mI+gs<<3
mJ= *_i32(a,uint32(jj))
if uint32(l1)<uint32(mJ){goto b6
}
mK= *_i32(a,uint32(jj)+4)
if uint32(l1)<=uint32(mK){goto b7
}
gt=gq
gu=gs+1
b8:if gu<=gt{gq=gt
gr=gu
goto b5
}
b9:aB=0
l:gv=aB
ad:return gv
bd:mx=24101632
O=0
if uint32(l1)<=65535{goto ca
}
gb= *(*int32)(unsafe.Add(a,_consts[122]))
if gb==0{aA=O
goto m
}
if gb<=0{aA=O
goto m
}
mB= *(*int32)(unsafe.Add(a,_consts[123]))
gc=gb-1
gd=O
cb:ge=int32(uint32(gc+gd)>>1)
jh=mB+ge<<3
mC= *_i32(a,uint32(jh))
if uint32(l1)<uint32(mC){goto cc
}
mD= *_i32(a,uint32(jh)+4)
if uint32(l1)<=uint32(mD){goto cd
}
gf=gc
gg=ge+1
ce:if gg<=gf{gc=gf
gd=gg
goto cb
}
cf:aA=0
m:gh=aA
ae:return gh
bc:return base.B2i32(l1==8233)
bb:return base.B2i32(l1==8232)
ba:i=1
if l1<=5759{goto cg
}
if l1==5760{g=i
goto c
}
if l1==6158{g=i
goto c
}
ch:if uint32(l1+-8192)<11{g=i
goto c
}
if l1==8239{g=i
goto c
}
if l1==8287{g=i
goto c
}
g=base.B2i32(l1==12288)
c:return g
a9:mq=24092448
N=0
if uint32(l1)<=65535{goto ci
}
fY= *(*int32)(unsafe.Add(a,_consts[124]))
if fY==0{az=N
goto n
}
if fY<=0{az=N
goto n
}
mu= *(*int32)(unsafe.Add(a,_consts[125]))
fZ=fY-1
f0=N
cj:f1=int32(uint32(fZ+f0)>>1)
jf=mu+f1<<3
mv= *_i32(a,uint32(jf))
if uint32(l1)<uint32(mv){goto ck
}
mw= *_i32(a,uint32(jf)+4)
if uint32(l1)<=uint32(mw){goto cl
}
f2=fZ
f3=f1+1
cm:if f3<=f2{fZ=f2
f0=f3
goto cj
}
cn:az=0
n:f4=az
af:return f4
a8:mj=24101308
L=0
if uint32(l1)<=65535{goto co
}
fL= *(*int32)(unsafe.Add(a,_consts[126]))
if fL==0{ay=L
goto o
}
if fL<=0{ay=L
goto o
}
mn= *(*int32)(unsafe.Add(a,_consts[127]))
fM=fL-1
fN=L
cp:fO=int32(uint32(fM+fN)>>1)
jd=mn+fO<<3
mo= *_i32(a,uint32(jd))
if uint32(l1)<uint32(mo){goto cq
}
mp= *_i32(a,uint32(jd)+4)
if uint32(l1)<=uint32(mp){goto cr
}
fP=fM
fQ=fO+1
cs:if fQ<=fP{fM=fP
fN=fQ
goto cp
}
ct:ay=0
o:fR=ay
ag:return fR
a7:jb=1
switch l1-8217{case 0,4:e=jb
goto b
case 1,2,3:goto cu
default:}
if l1==187{e=jb
goto b
}
cu:return base.B2i32(l1==8250)
a6:i9=1
ja=l1-8216
if 7<uint32(ja){goto V
}
if int32(1)<<(uint(ja)%32)&153==0{goto V
}
e=i9
goto b
a5:mc=24101028
K=0
if uint32(l1)<=65535{goto cv
}
fy= *(*int32)(unsafe.Add(a,_consts[128]))
if fy==0{ax=K
goto p
}
if fy<=0{ax=K
goto p
}
mg= *(*int32)(unsafe.Add(a,_consts[129]))
fz=fy-1
fA=K
cw:fB=int32(uint32(fz+fA)>>1)
i8=mg+fB<<3
mh= *_i32(a,uint32(i8))
if uint32(l1)<uint32(mh){goto cx
}
mi= *_i32(a,uint32(i8)+4)
if uint32(l1)<=uint32(mi){goto cy
}
fC=fz
fD=fB+1
cz:if fD<=fC{fz=fC
fA=fD
goto cw
}
cA:ax=0
p:fE=ax
ah:return fE
a4:l5=24100748
J=0
if uint32(l1)<=65535{goto cB
}
fl= *(*int32)(unsafe.Add(a,_consts[130]))
if fl==0{aw=J
goto q
}
if fl<=0{aw=J
goto q
}
l9= *(*int32)(unsafe.Add(a,_consts[131]))
fm=fl-1
fn=J
cC:fo=int32(uint32(fm+fn)>>1)
i6=l9+fo<<3
ma= *_i32(a,uint32(i6))
if uint32(l1)<uint32(ma){goto cD
}
mb= *_i32(a,uint32(i6)+4)
if uint32(l1)<=uint32(mb){goto cE
}
fp=fm
fq=fo+1
cF:if fq<=fp{fm=fp
fn=fq
goto cC
}
cG:aw=0
q:fr=aw
ai:return fr
a3:lT=24100688
I=0
if uint32(l1)<=65535{goto cH
}
e8= *(*int32)(unsafe.Add(a,_consts[132]))
if e8==0{av=I
goto r
}
if e8<=0{av=I
goto r
}
lX= *(*int32)(unsafe.Add(a,_consts[133]))
e9=e8-1
fa=I
cI:fb=int32(uint32(e9+fa)>>1)
i4=lX+fb<<3
lY= *_i32(a,uint32(i4))
if uint32(l1)<uint32(lY){goto cJ
}
lZ= *_i32(a,uint32(i4)+4)
if uint32(l1)<=uint32(lZ){goto cK
}
fc=e9
fd=fb+1
cL:if fd<=fc{e9=fc
fa=fd
goto cI
}
cM:av=0
r:fe=av
aj:return fe
a2:i0=l1-8255
if int32(1)<<(uint(i0)%32)&2097155!=0{goto cN
}
i1=0
cO:if i1!=0{goto d
}
if l1==95{goto d
}
if l1==12539{goto d
}
if uint32(l1-65075)<2{goto d
}
if uint32(l1-65101)<3{goto d
}
if l1==65343{goto d
}
i2=base.B2i32(l1==65381)
cP:return i2
a1:lM=24092080
H=0
if uint32(l1)<=65535{goto cQ
}
eV= *(*int32)(unsafe.Add(a,_consts[134]))
if eV==0{au=H
goto s
}
if eV<=0{au=H
goto s
}
lQ= *(*int32)(unsafe.Add(a,_consts[135]))
eW=eV-1
eX=H
cR:eY=int32(uint32(eW+eX)>>1)
iZ=lQ+eY<<3
lR= *_i32(a,uint32(iZ))
if uint32(l1)<uint32(lR){goto cS
}
lS= *_i32(a,uint32(iZ)+4)
if uint32(l1)<=uint32(lS){goto cT
}
eZ=eW
e0=eY+1
cU:if e0<=eZ{eW=eZ
eX=e0
goto cR
}
cV:au=0
s:e1=au
ak:return e1
a0:lF=24100568
G=0
if uint32(l1)<=65535{goto cW
}
eI= *(*int32)(unsafe.Add(a,_consts[136]))
if eI==0{at=G
goto t
}
if eI<=0{at=G
goto t
}
lJ= *(*int32)(unsafe.Add(a,_consts[137]))
eJ=eI-1
eK=G
cX:eL=int32(uint32(eJ+eK)>>1)
iX=lJ+eL<<3
lK= *_i32(a,uint32(iX))
if uint32(l1)<uint32(lK){goto cY
}
lL= *_i32(a,uint32(iX)+4)
if uint32(l1)<=uint32(lL){goto cZ
}
eM=eJ
eN=eL+1
c0:if eN<=eM{eJ=eM
eK=eN
goto cX
}
c1:at=0
t:eO=at
al:return eO
aZ:as=1
if uint32(l1-5870)<3{F=as
goto f
}
if uint32(l1-12344)<3{F=as
goto f
}
if uint32(l1-12321)<9{F=as
goto f
}
if l1==12295{F=as
goto f
}
if uint32(l1-8544)<36{F=as
goto f
}
F=base.B2i32(l1==66378)
f:return F
aY:ly=24091940
E=0
if uint32(l1)<=65535{goto c2
}
ev= *(*int32)(unsafe.Add(a,_consts[138]))
if ev==0{ar=E
goto u
}
if ev<=0{ar=E
goto u
}
lC= *(*int32)(unsafe.Add(a,_consts[139]))
ew=ev-1
ex=E
c3:ey=int32(uint32(ew+ex)>>1)
iV=lC+ey<<3
lD= *_i32(a,uint32(iV))
if uint32(l1)<uint32(lD){goto c4
}
lE= *_i32(a,uint32(iV)+4)
if uint32(l1)<=uint32(lE){goto c5
}
ez=ew
eA=ey+1
c6:if eA<=ez{ew=ez
ex=eA
goto c3
}
c7:ar=0
u:eB=ar
am:return eB
aX:lr=24100336
D=0
if uint32(l1)<=65535{goto c8
}
ei= *(*int32)(unsafe.Add(a,_consts[140]))
if ei==0{aq=D
goto v
}
if ei<=0{aq=D
goto v
}
lv= *(*int32)(unsafe.Add(a,_consts[141]))
ej=ei-1
ek=D
c9:el=int32(uint32(ej+ek)>>1)
iT=lv+el<<3
lw= *_i32(a,uint32(iT))
if uint32(l1)<uint32(lw){goto da
}
lx= *_i32(a,uint32(iT)+4)
if uint32(l1)<=uint32(lx){goto db
}
em=ej
en=el+1
dc:if en<=em{ej=em
ek=en
goto c9
}
dd:aq=0
v:eo=aq
an:return eo
aW:eb=1
if uint32(l1-1160)<2{e=eb
goto b
}
if l1==1758{e=eb
goto b
}
if uint32(l1-8413)<4{e=eb
goto b
}
return base.B2i32(uint32(l1-8418)<3)
aV:lk=24100072
C=0
if uint32(l1)<=65535{goto de
}
d4= *(*int32)(unsafe.Add(a,_consts[142]))
if d4==0{ap=C
goto w
}
if d4<=0{ap=C
goto w
}
lo= *(*int32)(unsafe.Add(a,_consts[143]))
d5=d4-1
d6=C
df:d7=int32(uint32(d5+d6)>>1)
iR=lo+d7<<3
lp= *_i32(a,uint32(iR))
if uint32(l1)<uint32(lp){goto dg
}
lq= *_i32(a,uint32(iR)+4)
if uint32(l1)<=uint32(lq){goto dh
}
d8=d5
d9=d7+1
di:if d9<=d8{d5=d8
d6=d9
goto df
}
dj:ap=0
w:ea=ap
ao:return ea
aU:ld=24099584
B=0
if uint32(l1)<=65535{goto dk
}
dR= *(*int32)(unsafe.Add(a,_consts[144]))
if dR==0{ao=B
goto x
}
if dR<=0{ao=B
goto x
}
lh= *(*int32)(unsafe.Add(a,_consts[145]))
dS=dR-1
dT=B
dl:dU=int32(uint32(dS+dT)>>1)
iP=lh+dU<<3
li= *_i32(a,uint32(iP))
if uint32(l1)<uint32(li){goto dm
}
lj= *_i32(a,uint32(iP)+4)
if uint32(l1)<=uint32(lj){goto dn
}
dV=dS
dW=dU+1
do:if dW<=dV{dS=dV
dT=dW
goto dl
}
dp:ao=0
x:dX=ao
ap:return dX
aT:k6=24099056
A=0
if uint32(l1)<=65535{goto dq
}
dE= *(*int32)(unsafe.Add(a,_consts[146]))
if dE==0{an=A
goto y
}
if dE<=0{an=A
goto y
}
la= *(*int32)(unsafe.Add(a,_consts[147]))
dF=dE-1
dG=A
dr:dH=int32(uint32(dF+dG)>>1)
iN=la+dH<<3
lb= *_i32(a,uint32(iN))
if uint32(l1)<uint32(lb){goto ds
}
lc= *_i32(a,uint32(iN)+4)
if uint32(l1)<=uint32(lc){goto dt
}
dI=dF
dJ=dH+1
du:if dJ<=dI{dF=dI
dG=dJ
goto dr
}
dv:an=0
y:dK=an
aq:return dK
aS:kZ=24098032
z=0
if uint32(l1)<=65535{goto dw
}
dr= *(*int32)(unsafe.Add(a,_consts[148]))
if dr==0{am=z
goto z
}
if dr<=0{am=z
goto z
}
k3= *(*int32)(unsafe.Add(a,_consts[149]))
ds=dr-1
dt=z
dx:du=int32(uint32(ds+dt)>>1)
iL=k3+du<<3
k4= *_i32(a,uint32(iL))
if uint32(l1)<uint32(k4){goto dy
}
k5= *_i32(a,uint32(iL)+4)
if uint32(l1)<=uint32(k5){goto dz
}
dv=ds
dw=du+1
dA:if dw<=dv{ds=dv
dt=dw
goto dx
}
dB:am=0
z:dx=am
ar:return dx
aR:kS=24097928
y=0
if uint32(l1)<=65535{goto dC
}
de= *(*int32)(unsafe.Add(a,_consts[150]))
if de==0{al=y
goto A
}
if de<=0{al=y
goto A
}
kW= *(*int32)(unsafe.Add(a,_consts[151]))
df=de-1
dg=y
dD:dh=int32(uint32(df+dg)>>1)
iJ=kW+dh<<3
kX= *_i32(a,uint32(iJ))
if uint32(l1)<uint32(kX){goto dE
}
kY= *_i32(a,uint32(iJ)+4)
if uint32(l1)<=uint32(kY){goto dF
}
di=df
dj=dh+1
dG:if dj<=di{df=di
dg=dj
goto dD
}
dH:al=0
A:dk=al
as:return dk
aQ:kL=24097872
x=0
if uint32(l1)<=65535{goto dI
}
c1= *(*int32)(unsafe.Add(a,_consts[152]))
if c1==0{ak=x
goto B
}
if c1<=0{ak=x
goto B
}
kP= *(*int32)(unsafe.Add(a,_consts[153]))
c2=c1-1
c3=x
dJ:c4=int32(uint32(c2+c3)>>1)
iH=kP+c4<<3
kQ= *_i32(a,uint32(iH))
if uint32(l1)<uint32(kQ){goto dK
}
kR= *_i32(a,uint32(iH)+4)
if uint32(l1)<=uint32(kR){goto dL
}
c5=c2
c6=c4+1
dM:if c6<=c5{c2=c5
c3=c6
goto dJ
}
dN:ak=0
B:c7=ak
at:return c7
aP:kE=24096040
w=0
if uint32(l1)<=65535{goto dO
}
cO= *(*int32)(unsafe.Add(a,_consts[154]))
if cO==0{aj=w
goto C
}
if cO<=0{aj=w
goto C
}
kI= *(*int32)(unsafe.Add(a,_consts[155]))
cP=cO-1
cQ=w
dP:cR=int32(uint32(cP+cQ)>>1)
iF=kI+cR<<3
kJ= *_i32(a,uint32(iF))
if uint32(l1)<uint32(kJ){goto dQ
}
kK= *_i32(a,uint32(iF)+4)
if uint32(l1)<=uint32(kK){goto dR
}
cS=cP
cT=cR+1
dS:if cT<=cS{cP=cS
cQ=cT
goto dP
}
dT:aj=0
C:cU=aj
au:return cU
aO:kx=24094208
v=0
if uint32(l1)<=65535{goto dU
}
cB= *(*int32)(unsafe.Add(a,_consts[156]))
if cB==0{ai=v
goto D
}
if cB<=0{ai=v
goto D
}
kB= *(*int32)(unsafe.Add(a,_consts[157]))
cC=cB-1
cD=v
dV:cE=int32(uint32(cC+cD)>>1)
iD=kB+cE<<3
kC= *_i32(a,uint32(iD))
if uint32(l1)<uint32(kC){goto dW
}
kD= *_i32(a,uint32(iD)+4)
if uint32(l1)<=uint32(kD){goto dX
}
cF=cC
cG=cE+1
dY:if cG<=cF{cC=cF
cD=cG
goto dV
}
dZ:ai=0
D:cH=ai
av:return cH
aN:kq=24092664
u=0
if uint32(l1)<=65535{goto d0
}
co= *(*int32)(unsafe.Add(a,_consts[158]))
if co==0{ah=u
goto E
}
if co<=0{ah=u
goto E
}
ku= *(*int32)(unsafe.Add(a,_consts[159]))
cp=co-1
cq=u
d1:cr=int32(uint32(cp+cq)>>1)
iB=ku+cr<<3
kv= *_i32(a,uint32(iB))
if uint32(l1)<uint32(kv){goto d2
}
kw= *_i32(a,uint32(iB)+4)
if uint32(l1)<=uint32(kw){goto d3
}
cs=cp
ct=cr+1
d4:if ct<=cs{cp=cs
cq=ct
goto d1
}
d5:ah=0
E:cu=ah
aw:return cu
T:j5=24092080
r=0
if uint32(l1)<=65535{goto d6
}
bN= *(*int32)(unsafe.Add(a,_consts[134]))
if bN==0{ae=r
goto F
}
if bN<=0{ae=r
goto F
}
j9= *(*int32)(unsafe.Add(a,_consts[135]))
bO=bN-1
bP=r
d7:bQ=int32(uint32(bO+bP)>>1)
iv=j9+bQ<<3
ka= *_i32(a,uint32(iv))
if uint32(l1)<uint32(ka){goto d8
}
kb= *_i32(a,uint32(iv)+4)
if uint32(l1)<=uint32(kb){goto d9
}
bR=bO
bS=bQ+1
ea:if bS<=bR{bO=bR
bP=bS
goto d7
}
eb:ae=0
F:aM=ae
ax:if aM!=0{b=aM
c=aL
goto a
}
kc=24092448
s=0
if uint32(l1)<=65535{goto ec
}
bZ= *(*int32)(unsafe.Add(a,_consts[124]))
if bZ==0{af=s
goto G
}
if bZ<=0{af=s
goto G
}
kg= *(*int32)(unsafe.Add(a,_consts[125]))
b0=bZ-1
b1=s
ed:b2=int32(uint32(b0+b1)>>1)
ix=kg+b2<<3
kh= *_i32(a,uint32(ix))
if uint32(l1)<uint32(kh){goto ee
}
ki= *_i32(a,uint32(ix)+4)
if uint32(l1)<=uint32(ki){goto ef
}
b3=b0
b4=b2+1
eg:if b4<=b3{b0=b3
b1=b4
goto ed
}
eh:af=0
G:aN=af
ay:if aN!=0{b=aN
c=aL
goto a
}
kj=24092500
t=0
if uint32(l1)<=65535{goto ei
}
cb= *(*int32)(unsafe.Add(a,_consts[112]))
if cb==0{ag=t
goto H
}
if cb<=0{ag=t
goto H
}
kn= *(*int32)(unsafe.Add(a,_consts[113]))
cc=cb-1
cd=t
ej:ce=int32(uint32(cc+cd)>>1)
iz=kn+ce<<3
ko= *_i32(a,uint32(iz))
if uint32(l1)<uint32(ko){goto ek
}
kp= *_i32(a,uint32(iz)+4)
if uint32(l1)<=uint32(kp){goto el
}
cf=cc
cg=ce+1
em:if cg<=cf{cc=cf
cd=cg
goto ej
}
en:ag=0
H:ch=ag
az:b=ch
c=aL
goto a
aM:aL=1
goto T
S:jY=24091940
q=0
if uint32(l1)<=65535{goto eo
}
bA= *(*int32)(unsafe.Add(a,_consts[138]))
if bA==0{ad=q
goto I
}
if bA<=0{ad=q
goto I
}
j2= *(*int32)(unsafe.Add(a,_consts[139]))
bB=bA-1
bC=q
ep:bD=int32(uint32(bB+bC)>>1)
it=j2+bD<<3
j3= *_i32(a,uint32(it))
if uint32(l1)<uint32(j3){goto eq
}
j4= *_i32(a,uint32(it)+4)
if uint32(l1)<=uint32(j4){goto er
}
bE=bB
bF=bD+1
es:if bF<=bE{bB=bE
bC=bF
goto ep
}
et:ad=0
I:bG=ad
aA:b=bG
c=ir
goto a
aL:ir=1
goto S
R:if l1<=255{goto eu
}
n=1
jK=24055140
o=0
if uint32(l1)<=65535{goto ev
}
ba= *(*int32)(unsafe.Add(a,_consts[160]))
if ba==0{ab=o
goto J
}
if ba<=0{ab=o
goto J
}
jO= *(*int32)(unsafe.Add(a,_consts[161]))
bb=ba-1
bc=o
ew:bd=int32(uint32(bb+bc)>>1)
in=jO+bd<<3
jP= *_i32(a,uint32(in))
if uint32(l1)<uint32(jP){goto ex
}
jQ= *_i32(a,uint32(in)+4)
if uint32(l1)<=uint32(jQ){goto ey
}
be=bb
bf=bd+1
ez:if bf<=be{bb=be
bc=bf
goto ew
}
eA:ab=0
J:bg=ab
aB:if bg!=0{b=n
c=d
goto a
}
if l1==12295{b=n
c=d
goto a
}
if uint32(l1-19968)<20902{b=n
c=d
goto a
}
if uint32(l1-12321)<9{b=n
c=d
goto a
}
jR=24055624
p=0
if uint32(l1)<=65535{goto eB
}
bn= *(*int32)(unsafe.Add(a,_consts[162]))
if bn==0{ac=p
goto K
}
if bn<=0{ac=p
goto K
}
jV= *(*int32)(unsafe.Add(a,_consts[163]))
bo=bn-1
bp=p
eC:bq=int32(uint32(bo+bp)>>1)
ip=jV+bq<<3
jW= *_i32(a,uint32(ip))
if uint32(l1)<uint32(jW){goto eD
}
jX= *_i32(a,uint32(ip)+4)
if uint32(l1)<=uint32(jX){goto eE
}
br=bo
bs=bq+1
eF:if bs<=br{bo=br
bp=bs
goto eC
}
eG:ac=0
K:bt=ac
aC:if bt!=0{b=n
c=d
goto a
}
aK=n
eH:iq=l1-45
if uint32(iq)<=13{goto bo
}
goto U
aK:d=1
goto R
Q:if l1<=255{goto eI
}
aJ=1
jD=24055140
k=0
if uint32(l1)<=65535{goto eJ
}
aX= *(*int32)(unsafe.Add(a,_consts[160]))
if aX==0{aa=k
goto L
}
if aX<=0{aa=k
goto L
}
jH= *(*int32)(unsafe.Add(a,_consts[161]))
aY=aX-1
aZ=k
eK:a0=int32(uint32(aY+aZ)>>1)
il=jH+a0<<3
jI= *_i32(a,uint32(il))
if uint32(l1)<uint32(jI){goto eL
}
jJ= *_i32(a,uint32(il)+4)
if uint32(l1)<=uint32(jJ){goto eM
}
a1=aY
a2=a0+1
eN:if a2<=a1{aY=a1
aZ=a2
goto eK
}
eO:aa=0
L:a3=aa
aD:if a3!=0{b=aJ
c=f
goto a
}
if l1==12295{b=aJ
c=f
goto a
}
if uint32(l1-19968)<20902{b=aJ
c=f
goto a
}
if uint32(l1-12321)<9{b=aJ
c=f
goto a
}
eP:b=base.B2i32(l1==58)
c=f
goto a
aJ:f=1
goto Q
P:if uint32(l1)<=13{goto eQ
}
eR:b=base.B2i32(l1==32)
c=aQ
goto a
aI:aQ=1
goto P
aG:return base.B2i32(l1<=l3)&base.B2i32(l2<=l1)
aH:return base.B2i32(l1!=10)&base.B2i32(l1!=13)
eQ:ij=1
if ij<<(uint(l1)%32)&9728!=0{b=ij
c=aQ
goto a
}
goto eR
eI:Z=1
if uint32(l1-192)<23{b=Z
c=f
goto a
}
if uint32(l1&-33-65)<26{b=Z
c=f
goto a
}
if l1==95{b=Z
c=f
goto a
}
if 247<l1{b=Z
c=f
goto a
}
if 31<=uint32(l1-216){goto eP
}
b=Z
c=f
goto a
eJ:aR= *(*int32)(unsafe.Add(a,_consts[164]))
if aR==0{aa=k
goto L
}
if aR<=0{aa=k
goto L
}
jE= *(*int32)(unsafe.Add(a,_consts[165]))
aS=aR-1
aT=k
eS:aU=int32(uint32(aS+aT)>>1)
ik=jE+aU<<2
jF=int32(*_u16(a,uint32(ik)))
if l1<jF{goto eT
}
jG=int32(*_u16(a,uint32(ik)+2))
if uint32(l1&65535)<=uint32(jG){goto eU
}
aV=aS
aW=aU+1
eV:if aW<=aV{aS=aV
aT=aW
goto eS
}
goto eO
eT:aV=aU-1
aW=aT
goto eV
eU:a3=1
goto aD
eL:a1=a0-1
a2=aZ
goto eN
eM:a3=1
goto aD
eu:l=1
if uint32(l1-192)<23{b=l
c=d
goto a
}
if uint32(l1&-33-65)<26{b=l
c=d
goto a
}
if uint32(l1-48)<10{b=l
c=d
goto a
}
if 247<l1{b=l
c=d
goto a
}
if 31<=uint32(l1-216){aK=l
goto eH
}
b=l
c=d
goto a
ev:a4= *(*int32)(unsafe.Add(a,_consts[164]))
if a4==0{ab=o
goto J
}
if a4<=0{ab=o
goto J
}
jL= *(*int32)(unsafe.Add(a,_consts[165]))
a5=a4-1
a6=o
eW:a7=int32(uint32(a5+a6)>>1)
im=jL+a7<<2
jM=int32(*_u16(a,uint32(im)))
if l1<jM{goto eX
}
jN=int32(*_u16(a,uint32(im)+2))
if uint32(l1&65535)<=uint32(jN){goto eY
}
a8=a5
a9=a7+1
eZ:if a9<=a8{a5=a8
a6=a9
goto eW
}
goto eA
eX:a8=a7-1
a9=a6
goto eZ
eY:bg=1
goto aB
ex:be=bd-1
bf=bc
goto ez
ey:bg=1
goto aB
eB:bh= *(*int32)(unsafe.Add(a,_consts[166]))
if bh==0{ac=p
goto K
}
if bh<=0{ac=p
goto K
}
jS= *(*int32)(unsafe.Add(a,_consts[167]))
bi=bh-1
bj=p
e0:bk=int32(uint32(bi+bj)>>1)
io=jS+bk<<2
jT=int32(*_u16(a,uint32(io)))
if l1<jT{goto e1
}
jU=int32(*_u16(a,uint32(io)+2))
if uint32(l1&65535)<=uint32(jU){goto e2
}
bl=bi
bm=bk+1
e3:if bm<=bl{bi=bl
bj=bm
goto e0
}
goto eG
e1:bl=bk-1
bm=bj
goto e3
e2:bt=1
goto aC
eD:br=bq-1
bs=bp
goto eF
eE:bt=1
goto aC
eo:bu= *(*int32)(unsafe.Add(a,_consts[168]))
if bu==0{ad=q
goto I
}
if bu<=0{ad=q
goto I
}
jZ= *(*int32)(unsafe.Add(a,_consts[169]))
bv=bu-1
bw=q
e4:bx=int32(uint32(bv+bw)>>1)
is=jZ+bx<<2
j0=int32(*_u16(a,uint32(is)))
if l1<j0{goto e5
}
j1=int32(*_u16(a,uint32(is)+2))
if uint32(l1&65535)<=uint32(j1){goto e6
}
by=bv
bz=bx+1
e7:if bz<=by{bv=by
bw=bz
goto e4
}
goto et
e5:by=bx-1
bz=bw
goto e7
e6:bG=1
goto aA
eq:bE=bD-1
bF=bC
goto es
er:bG=1
goto aA
d6:bH= *(*int32)(unsafe.Add(a,_consts[170]))
if bH==0{ae=r
goto F
}
if bH<=0{ae=r
goto F
}
j6= *(*int32)(unsafe.Add(a,_consts[171]))
bI=bH-1
bJ=r
e8:bK=int32(uint32(bI+bJ)>>1)
iu=j6+bK<<2
j7=int32(*_u16(a,uint32(iu)))
if l1<j7{goto e9
}
j8=int32(*_u16(a,uint32(iu)+2))
if uint32(l1&65535)<=uint32(j8){goto fa
}
bL=bI
bM=bK+1
fb:if bM<=bL{bI=bL
bJ=bM
goto e8
}
goto eb
e9:bL=bK-1
bM=bJ
goto fb
fa:aM=1
goto ax
d8:bR=bQ-1
bS=bP
goto ea
d9:aM=1
goto ax
ec:bT= *(*int32)(unsafe.Add(a,_consts[172]))
if bT==0{af=s
goto G
}
if bT<=0{af=s
goto G
}
kd= *(*int32)(unsafe.Add(a,_consts[173]))
bU=bT-1
bV=s
fc:bW=int32(uint32(bU+bV)>>1)
iw=kd+bW<<2
ke=int32(*_u16(a,uint32(iw)))
if l1<ke{goto fd
}
kf=int32(*_u16(a,uint32(iw)+2))
if uint32(l1&65535)<=uint32(kf){goto fe
}
bX=bU
bY=bW+1
ff:if bY<=bX{bU=bX
bV=bY
goto fc
}
goto eh
fd:bX=bW-1
bY=bV
goto ff
fe:aN=1
goto ay
ee:b3=b2-1
b4=b1
goto eg
ef:aN=1
goto ay
ei:b5= *(*int32)(unsafe.Add(a,_consts[174]))
if b5==0{ag=t
goto H
}
if b5<=0{ag=t
goto H
}
kk= *(*int32)(unsafe.Add(a,_consts[175]))
b6=b5-1
b7=t
fg:b8=int32(uint32(b6+b7)>>1)
iy=kk+b8<<2
kl=int32(*_u16(a,uint32(iy)))
if l1<kl{goto fh
}
km=int32(*_u16(a,uint32(iy)+2))
if uint32(l1&65535)<=uint32(km){goto fi
}
b9=b6
ca=b8+1
fj:if ca<=b9{b6=b9
b7=ca
goto fg
}
goto en
fh:b9=b8-1
ca=b7
goto fj
fi:ch=1
goto az
ek:cf=ce-1
cg=cd
goto em
el:ch=1
goto az
d0:ci= *(*int32)(unsafe.Add(a,_consts[176]))
if ci==0{ah=u
goto E
}
if ci<=0{ah=u
goto E
}
kr= *(*int32)(unsafe.Add(a,_consts[177]))
cj=ci-1
ck=u
fk:cl=int32(uint32(cj+ck)>>1)
iA=kr+cl<<2
ks=int32(*_u16(a,uint32(iA)))
if l1<ks{goto fl
}
kt=int32(*_u16(a,uint32(iA)+2))
if uint32(l1&65535)<=uint32(kt){goto fm
}
cm=cj
cn=cl+1
fn:if cn<=cm{cj=cm
ck=cn
goto fk
}
goto d5
fl:cm=cl-1
cn=ck
goto fn
fm:cu=1
goto aw
d2:cs=cr-1
ct=cq
goto d4
d3:cu=1
goto aw
dU:cv= *(*int32)(unsafe.Add(a,_consts[178]))
if cv==0{ai=v
goto D
}
if cv<=0{ai=v
goto D
}
ky= *(*int32)(unsafe.Add(a,_consts[179]))
cw=cv-1
cx=v
fo:cy=int32(uint32(cw+cx)>>1)
iC=ky+cy<<2
kz=int32(*_u16(a,uint32(iC)))
if l1<kz{goto fp
}
kA=int32(*_u16(a,uint32(iC)+2))
if uint32(l1&65535)<=uint32(kA){goto fq
}
cz=cw
cA=cy+1
fr:if cA<=cz{cw=cz
cx=cA
goto fo
}
goto dZ
fp:cz=cy-1
cA=cx
goto fr
fq:cH=1
goto av
dW:cF=cE-1
cG=cD
goto dY
dX:cH=1
goto av
dO:cI= *(*int32)(unsafe.Add(a,_consts[180]))
if cI==0{aj=w
goto C
}
if cI<=0{aj=w
goto C
}
kF= *(*int32)(unsafe.Add(a,_consts[181]))
cJ=cI-1
cK=w
fs:cL=int32(uint32(cJ+cK)>>1)
iE=kF+cL<<2
kG=int32(*_u16(a,uint32(iE)))
if l1<kG{goto ft
}
kH=int32(*_u16(a,uint32(iE)+2))
if uint32(l1&65535)<=uint32(kH){goto fu
}
cM=cJ
cN=cL+1
fv:if cN<=cM{cJ=cM
cK=cN
goto fs
}
goto dT
ft:cM=cL-1
cN=cK
goto fv
fu:cU=1
goto au
dQ:cS=cR-1
cT=cQ
goto dS
dR:cU=1
goto au
dI:cV= *(*int32)(unsafe.Add(a,_consts[182]))
if cV==0{ak=x
goto B
}
if cV<=0{ak=x
goto B
}
kM= *(*int32)(unsafe.Add(a,_consts[183]))
cW=cV-1
cX=x
fw:cY=int32(uint32(cW+cX)>>1)
iG=kM+cY<<2
kN=int32(*_u16(a,uint32(iG)))
if l1<kN{goto fx
}
kO=int32(*_u16(a,uint32(iG)+2))
if uint32(l1&65535)<=uint32(kO){goto fy
}
cZ=cW
c0=cY+1
fz:if c0<=cZ{cW=cZ
cX=c0
goto fw
}
goto dN
fx:cZ=cY-1
c0=cX
goto fz
fy:c7=1
goto at
dK:c5=c4-1
c6=c3
goto dM
dL:c7=1
goto at
dC:c8= *(*int32)(unsafe.Add(a,_consts[184]))
if c8==0{al=y
goto A
}
if c8<=0{al=y
goto A
}
kT= *(*int32)(unsafe.Add(a,_consts[185]))
c9=c8-1
da=y
fA:db=int32(uint32(c9+da)>>1)
iI=kT+db<<2
kU=int32(*_u16(a,uint32(iI)))
if l1<kU{goto fB
}
kV=int32(*_u16(a,uint32(iI)+2))
if uint32(l1&65535)<=uint32(kV){goto fC
}
dc=c9
dd=db+1
fD:if dd<=dc{c9=dc
da=dd
goto fA
}
goto dH
fB:dc=db-1
dd=da
goto fD
fC:dk=1
goto as
dE:di=dh-1
dj=dg
goto dG
dF:dk=1
goto as
dw:dl= *(*int32)(unsafe.Add(a,_consts[186]))
if dl==0{am=z
goto z
}
if dl<=0{am=z
goto z
}
k0= *(*int32)(unsafe.Add(a,_consts[187]))
dm=dl-1
dn=z
fE:do=int32(uint32(dm+dn)>>1)
iK=k0+do<<2
k1=int32(*_u16(a,uint32(iK)))
if l1<k1{goto fF
}
k2=int32(*_u16(a,uint32(iK)+2))
if uint32(l1&65535)<=uint32(k2){goto fG
}
dp=dm
dq=do+1
fH:if dq<=dp{dm=dp
dn=dq
goto fE
}
goto dB
fF:dp=do-1
dq=dn
goto fH
fG:dx=1
goto ar
dy:dv=du-1
dw=dt
goto dA
dz:dx=1
goto ar
dq:dy= *(*int32)(unsafe.Add(a,_consts[188]))
if dy==0{an=A
goto y
}
if dy<=0{an=A
goto y
}
k7= *(*int32)(unsafe.Add(a,_consts[189]))
dz=dy-1
dA=A
fI:dB=int32(uint32(dz+dA)>>1)
iM=k7+dB<<2
k8=int32(*_u16(a,uint32(iM)))
if l1<k8{goto fJ
}
k9=int32(*_u16(a,uint32(iM)+2))
if uint32(l1&65535)<=uint32(k9){goto fK
}
dC=dz
dD=dB+1
fL:if dD<=dC{dz=dC
dA=dD
goto fI
}
goto dv
fJ:dC=dB-1
dD=dA
goto fL
fK:dK=1
goto aq
ds:dI=dH-1
dJ=dG
goto du
dt:dK=1
goto aq
dk:dL= *(*int32)(unsafe.Add(a,_consts[190]))
if dL==0{ao=B
goto x
}
if dL<=0{ao=B
goto x
}
le= *(*int32)(unsafe.Add(a,_consts[191]))
dM=dL-1
dN=B
fM:dO=int32(uint32(dM+dN)>>1)
iO=le+dO<<2
lf=int32(*_u16(a,uint32(iO)))
if l1<lf{goto fN
}
lg=int32(*_u16(a,uint32(iO)+2))
if uint32(l1&65535)<=uint32(lg){goto fO
}
dP=dM
dQ=dO+1
fP:if dQ<=dP{dM=dP
dN=dQ
goto fM
}
goto dp
fN:dP=dO-1
dQ=dN
goto fP
fO:dX=1
goto ap
dm:dV=dU-1
dW=dT
goto do
dn:dX=1
goto ap
de:dY= *(*int32)(unsafe.Add(a,_consts[192]))
if dY==0{ap=C
goto w
}
if dY<=0{ap=C
goto w
}
ll= *(*int32)(unsafe.Add(a,_consts[193]))
dZ=dY-1
d0=C
fQ:d1=int32(uint32(dZ+d0)>>1)
iQ=ll+d1<<2
lm=int32(*_u16(a,uint32(iQ)))
if l1<lm{goto fR
}
ln=int32(*_u16(a,uint32(iQ)+2))
if uint32(l1&65535)<=uint32(ln){goto fS
}
d2=dZ
d3=d1+1
fT:if d3<=d2{dZ=d2
d0=d3
goto fQ
}
goto dj
fR:d2=d1-1
d3=d0
goto fT
fS:ea=1
goto ao
dg:d8=d7-1
d9=d6
goto di
dh:ea=1
goto ao
c8:ec= *(*int32)(unsafe.Add(a,_consts[194]))
if ec==0{aq=D
goto v
}
if ec<=0{aq=D
goto v
}
ls= *(*int32)(unsafe.Add(a,_consts[195]))
ed=ec-1
ee=D
fU:ef=int32(uint32(ed+ee)>>1)
iS=ls+ef<<2
lt=int32(*_u16(a,uint32(iS)))
if l1<lt{goto fV
}
lu=int32(*_u16(a,uint32(iS)+2))
if uint32(l1&65535)<=uint32(lu){goto fW
}
eg=ed
eh=ef+1
fX:if eh<=eg{ed=eg
ee=eh
goto fU
}
goto dd
fV:eg=ef-1
eh=ee
goto fX
fW:eo=1
goto an
da:em=el-1
en=ek
goto dc
db:eo=1
goto an
c2:ep= *(*int32)(unsafe.Add(a,_consts[168]))
if ep==0{ar=E
goto u
}
if ep<=0{ar=E
goto u
}
lz= *(*int32)(unsafe.Add(a,_consts[169]))
eq=ep-1
er=E
fY:es=int32(uint32(eq+er)>>1)
iU=lz+es<<2
lA=int32(*_u16(a,uint32(iU)))
if l1<lA{goto fZ
}
lB=int32(*_u16(a,uint32(iU)+2))
if uint32(l1&65535)<=uint32(lB){goto f0
}
et=eq
eu=es+1
f1:if eu<=et{eq=et
er=eu
goto fY
}
goto c7
fZ:et=es-1
eu=er
goto f1
f0:eB=1
goto am
c4:ez=ey-1
eA=ex
goto c6
c5:eB=1
goto am
cW:eC= *(*int32)(unsafe.Add(a,_consts[196]))
if eC==0{at=G
goto t
}
if eC<=0{at=G
goto t
}
lG= *(*int32)(unsafe.Add(a,_consts[197]))
eD=eC-1
eE=G
f2:eF=int32(uint32(eD+eE)>>1)
iW=lG+eF<<2
lH=int32(*_u16(a,uint32(iW)))
if l1<lH{goto f3
}
lI=int32(*_u16(a,uint32(iW)+2))
if uint32(l1&65535)<=uint32(lI){goto f4
}
eG=eD
eH=eF+1
f5:if eH<=eG{eD=eG
eE=eH
goto f2
}
goto c1
f3:eG=eF-1
eH=eE
goto f5
f4:eO=1
goto al
cY:eM=eL-1
eN=eK
goto c0
cZ:eO=1
goto al
cQ:eP= *(*int32)(unsafe.Add(a,_consts[170]))
if eP==0{au=H
goto s
}
if eP<=0{au=H
goto s
}
lN= *(*int32)(unsafe.Add(a,_consts[171]))
eQ=eP-1
eR=H
f6:eS=int32(uint32(eQ+eR)>>1)
iY=lN+eS<<2
lO=int32(*_u16(a,uint32(iY)))
if l1<lO{goto f7
}
lP=int32(*_u16(a,uint32(iY)+2))
if uint32(l1&65535)<=uint32(lP){goto f8
}
eT=eQ
eU=eS+1
f9:if eU<=eT{eQ=eT
eR=eU
goto f6
}
goto cV
f7:eT=eS-1
eU=eR
goto f9
f8:e1=1
goto ak
cS:eZ=eY-1
e0=eX
goto cU
cT:e1=1
goto ak
d:i2=1
goto cP
cN:i1=base.B2i32(uint32(i0)<=21)
goto cO
cH:e2= *(*int32)(unsafe.Add(a,_consts[198]))
if e2==0{av=I
goto r
}
if e2<=0{av=I
goto r
}
lU= *(*int32)(unsafe.Add(a,_consts[199]))
e3=e2-1
e4=I
ga:e5=int32(uint32(e3+e4)>>1)
i3=lU+e5<<2
lV=int32(*_u16(a,uint32(i3)))
if l1<lV{goto gb
}
lW=int32(*_u16(a,uint32(i3)+2))
if uint32(l1&65535)<=uint32(lW){goto gc
}
e6=e3
e7=e5+1
gd:if e7<=e6{e3=e6
e4=e7
goto ga
}
goto cM
gb:e6=e5-1
e7=e4
goto gd
gc:fe=1
goto aj
cJ:fc=fb-1
fd=fa
goto cL
cK:fe=1
goto aj
cB:ff= *(*int32)(unsafe.Add(a,_consts[200]))
if ff==0{aw=J
goto q
}
if ff<=0{aw=J
goto q
}
l6= *(*int32)(unsafe.Add(a,_consts[201]))
fg=ff-1
fh=J
ge:fi=int32(uint32(fg+fh)>>1)
i5=l6+fi<<2
l7=int32(*_u16(a,uint32(i5)))
if l1<l7{goto gf
}
l8=int32(*_u16(a,uint32(i5)+2))
if uint32(l1&65535)<=uint32(l8){goto gg
}
fj=fg
fk=fi+1
gh:if fk<=fj{fg=fj
fh=fk
goto ge
}
goto cG
gf:fj=fi-1
fk=fh
goto gh
gg:fr=1
goto ai
cD:fp=fo-1
fq=fn
goto cF
cE:fr=1
goto ai
cv:fs= *(*int32)(unsafe.Add(a,_consts[202]))
if fs==0{ax=K
goto p
}
if fs<=0{ax=K
goto p
}
md= *(*int32)(unsafe.Add(a,_consts[203]))
ft=fs-1
fu=K
gi:fv=int32(uint32(ft+fu)>>1)
i7=md+fv<<2
me=int32(*_u16(a,uint32(i7)))
if l1<me{goto gj
}
mf=int32(*_u16(a,uint32(i7)+2))
if uint32(l1&65535)<=uint32(mf){goto gk
}
fw=ft
fx=fv+1
gl:if fx<=fw{ft=fw
fu=fx
goto gi
}
goto cA
gj:fw=fv-1
fx=fu
goto gl
gk:fE=1
goto ah
cx:fC=fB-1
fD=fA
goto cz
cy:fE=1
goto ah
co:fF= *(*int32)(unsafe.Add(a,_consts[204]))
if fF==0{ay=L
goto o
}
if fF<=0{ay=L
goto o
}
mk= *(*int32)(unsafe.Add(a,_consts[205]))
fG=fF-1
fH=L
gm:fI=int32(uint32(fG+fH)>>1)
jc=mk+fI<<2
ml=int32(*_u16(a,uint32(jc)))
if l1<ml{goto gn
}
mm=int32(*_u16(a,uint32(jc)+2))
if uint32(l1&65535)<=uint32(mm){goto gp
}
fJ=fG
fK=fI+1
gq:if fK<=fJ{fG=fJ
fH=fK
goto gm
}
goto ct
gn:fJ=fI-1
fK=fH
goto gq
gp:fR=1
goto ag
cq:fP=fO-1
fQ=fN
goto cs
cr:fR=1
goto ag
ci:fS= *(*int32)(unsafe.Add(a,_consts[172]))
if fS==0{az=N
goto n
}
if fS<=0{az=N
goto n
}
mr= *(*int32)(unsafe.Add(a,_consts[173]))
fT=fS-1
fU=N
gr:fV=int32(uint32(fT+fU)>>1)
je=mr+fV<<2
ms=int32(*_u16(a,uint32(je)))
if l1<ms{goto gs
}
mt=int32(*_u16(a,uint32(je)+2))
if uint32(l1&65535)<=uint32(mt){goto gt
}
fW=fT
fX=fV+1
gu:if fX<=fW{fT=fW
fU=fX
goto gr
}
goto cn
gs:fW=fV-1
fX=fU
goto gu
gt:f4=1
goto af
ck:f2=f1-1
f3=f0
goto cm
cl:f4=1
goto af
cg:if l1==32{g=i
goto c
}
if l1!=160{goto ch
}
g=i
goto c
ca:f5= *(*int32)(unsafe.Add(a,_consts[206]))
if f5==0{aA=O
goto m
}
if f5<=0{aA=O
goto m
}
my= *(*int32)(unsafe.Add(a,_consts[207]))
f6=f5-1
f7=O
gv:f8=int32(uint32(f6+f7)>>1)
jg=my+f8<<2
mz=int32(*_u16(a,uint32(jg)))
if l1<mz{goto gw
}
mA=int32(*_u16(a,uint32(jg)+2))
if uint32(l1&65535)<=uint32(mA){goto gx
}
f9=f6
ga=f8+1
gy:if ga<=f9{f6=f9
f7=ga
goto gv
}
goto cf
gw:f9=f8-1
ga=f7
goto gy
gx:gh=1
goto ae
cc:gf=ge-1
gg=gd
goto ce
cd:gh=1
goto ae
b4:gi= *(*int32)(unsafe.Add(a,_consts[208]))
if gi==0{aB=P
goto l
}
if gi<=0{aB=P
goto l
}
mF= *(*int32)(unsafe.Add(a,_consts[209]))
gj=gi-1
gk=P
gz:gl=int32(uint32(gj+gk)>>1)
ji=mF+gl<<2
mG=int32(*_u16(a,uint32(ji)))
if l1<mG{goto gA
}
mH=int32(*_u16(a,uint32(ji)+2))
if uint32(l1&65535)<=uint32(mH){goto gB
}
gm=gj
gn=gl+1
gC:if gn<=gm{gj=gm
gk=gn
goto gz
}
goto b9
gA:gm=gl-1
gn=gk
goto gC
gB:gv=1
goto ad
b6:gt=gs-1
gu=gr
goto b8
b7:gv=1
goto ad
bY:gw= *(*int32)(unsafe.Add(a,_consts[210]))
if gw==0{aC=Q
goto k
}
if gw<=0{aC=Q
goto k
}
mM= *(*int32)(unsafe.Add(a,_consts[211]))
gx=gw-1
gy=Q
gD:gz=int32(uint32(gx+gy)>>1)
jk=mM+gz<<2
mN=int32(*_u16(a,uint32(jk)))
if l1<mN{goto gE
}
mO=int32(*_u16(a,uint32(jk)+2))
if uint32(l1&65535)<=uint32(mO){goto gF
}
gA=gx
gB=gz+1
gG:if gB<=gA{gx=gA
gy=gB
goto gD
}
goto b3
gE:gA=gz-1
gB=gy
goto gG
gF:gI=1
goto ac
b0:gG=gF-1
gH=gE
goto b2
b1:gI=1
goto ac
bS:gJ= *(*int32)(unsafe.Add(a,_consts[212]))
if gJ==0{aD=R
goto j
}
if gJ<=0{aD=R
goto j
}
mT= *(*int32)(unsafe.Add(a,_consts[213]))
gK=gJ-1
gL=R
gH:gM=int32(uint32(gK+gL)>>1)
jm=mT+gM<<2
mU=int32(*_u16(a,uint32(jm)))
if l1<mU{goto gI
}
mV=int32(*_u16(a,uint32(jm)+2))
if uint32(l1&65535)<=uint32(mV){goto gJ
}
gN=gK
gO=gM+1
gK:if gO<=gN{gK=gN
gL=gO
goto gH
}
goto bX
gI:gN=gM-1
gO=gL
goto gK
gJ:gV=1
goto ab
bU:gT=gS-1
gU=gR
goto bW
bV:gV=1
goto ab
bM:gW= *(*int32)(unsafe.Add(a,_consts[214]))
if gW==0{aE=S
goto i
}
if gW<=0{aE=S
goto i
}
m0= *(*int32)(unsafe.Add(a,_consts[215]))
gX=gW-1
gY=S
gL:gZ=int32(uint32(gX+gY)>>1)
jo=m0+gZ<<2
m1=int32(*_u16(a,uint32(jo)))
if l1<m1{goto gM
}
m2=int32(*_u16(a,uint32(jo)+2))
if uint32(l1&65535)<=uint32(m2){goto gN
}
g0=gX
g1=gZ+1
gO:if g1<=g0{gX=g0
gY=g1
goto gL
}
goto bR
gM:g0=gZ-1
g1=gY
goto gO
gN:g8=1
goto aa
bO:g6=g5-1
g7=g4
goto bQ
bP:g8=1
goto aa
bG:g9= *(*int32)(unsafe.Add(a,_consts[174]))
if g9==0{aF=T
goto h
}
if g9<=0{aF=T
goto h
}
m7= *(*int32)(unsafe.Add(a,_consts[175]))
ha=g9-1
hb=T
gP:hc=int32(uint32(ha+hb)>>1)
jq=m7+hc<<2
m8=int32(*_u16(a,uint32(jq)))
if l1<m8{goto gQ
}
m9=int32(*_u16(a,uint32(jq)+2))
if uint32(l1&65535)<=uint32(m9){goto gR
}
hd=ha
he=hc+1
gS:if he<=hd{ha=hd
hb=he
goto gP
}
goto bL
gQ:hd=hc-1
he=hb
goto gS
gR:hl=1
goto Z
bI:hj=hi-1
hk=hh
goto bK
bJ:hl=1
goto Z
bA:hm= *(*int32)(unsafe.Add(a,_consts[216]))
if hm==0{aG=U
goto g
}
if hm<=0{aG=U
goto g
}
ne= *(*int32)(unsafe.Add(a,_consts[217]))
hn=hm-1
ho=U
gT:hp=int32(uint32(hn+ho)>>1)
js=ne+hp<<2
nf=int32(*_u16(a,uint32(js)))
if l1<nf{goto gU
}
ng=int32(*_u16(a,uint32(js)+2))
if uint32(l1&65535)<=uint32(ng){goto gV
}
hq=hn
hr=hp+1
gW:if hr<=hq{hn=hq
ho=hr
goto gT
}
goto bF
gU:hq=hp-1
hr=ho
goto gW
gV:hy=1
goto Y
bC:hw=hv-1
hx=hu
goto bE
bD:hy=1
goto Y
bs:nl=base.B2i32(aP<0)
if aP<0{goto gX
}
hC=hB+1
gY:if aP<0{goto gZ
}
hD=hz
g0:if hC<=hD{hz=hD
hA=hC
goto br
}
jx= -1
goto bz
gX:hC=hA
goto gY
gZ:hD=hB-1
goto g0
bt:hE= *_i32(a,uint32(V)+uint32(_consts[218]))
if hE==0{W=h
goto e
}
if hE<=0{W=h
goto e
}
nm= *_i32(a,uint32(V)+uint32(_consts[219]))
hF=hE-1
hG=h
g1:hH=int32(uint32(hF+hG)>>1)
jv=nm+hH<<2
nn=int32(*_u16(a,uint32(jv)))
if l1<nn{goto g2
}
no=int32(*_u16(a,uint32(jv)+2))
if uint32(l1&65535)<=uint32(no){goto g3
}
hI=hF
hJ=hH+1
g4:if hJ<=hI{hF=hI
hG=hJ
goto g1
}
goto by
g2:hI=hH-1
hJ=hG
goto g4
g3:hQ=1
goto X
bv:hO=hN-1
hP=hM
goto bx
bw:hQ=1
goto X
bn:ns=24055548
X=0
if uint32(l1)<=65535{goto g5
}
hX= *(*int32)(unsafe.Add(a,_consts[220]))
if hX==0{aH=X
goto M
}
if hX<=0{aH=X
goto M
}
nw= *(*int32)(unsafe.Add(a,_consts[221]))
hY=hX-1
hZ=X
g6:h0=int32(uint32(hY+hZ)>>1)
jA=nw+h0<<3
nx= *_i32(a,uint32(jA))
if uint32(l1)<uint32(nx){goto g7
}
ny= *_i32(a,uint32(jA)+4)
if uint32(l1)<=uint32(ny){goto g8
}
h1=hY
h2=h0+1
g9:if h2<=h1{hY=h1
hZ=h2
goto g6
}
ha:aH=0
M:h3=aH
aE:if h3!=0{b=aK
c=d
goto a
}
nz=24055688
Y=0
if uint32(l1)<=65535{goto hb
}
ia= *(*int32)(unsafe.Add(a,_consts[222]))
if ia==0{aI=Y
goto N
}
if ia<=0{aI=Y
goto N
}
nD= *(*int32)(unsafe.Add(a,_consts[223]))
ib=ia-1
ic=Y
hc:id=int32(uint32(ib+ic)>>1)
jC=nD+id<<3
nE= *_i32(a,uint32(jC))
if uint32(l1)<uint32(nE){goto hd
}
nF= *_i32(a,uint32(jC)+4)
if uint32(l1)<=uint32(nF){goto he
}
ie=ib
ig=id+1
hf:if ig<=ie{ib=ie
ic=ig
goto hc
}
hg:aI=0
N:ih=aI
aF:b=base.B2i32(ih!=0)
c=d
goto a
g5:hR= *(*int32)(unsafe.Add(a,_consts[224]))
if hR==0{aH=X
goto M
}
if hR<=0{aH=X
goto M
}
nt= *(*int32)(unsafe.Add(a,_consts[225]))
hS=hR-1
hT=X
hh:hU=int32(uint32(hS+hT)>>1)
jz=nt+hU<<2
nu=int32(*_u16(a,uint32(jz)))
if l1<nu{goto hi
}
nv=int32(*_u16(a,uint32(jz)+2))
if uint32(l1&65535)<=uint32(nv){goto hj
}
hV=hS
hW=hU+1
hk:if hW<=hV{hS=hV
hT=hW
goto hh
}
goto ha
hi:hV=hU-1
hW=hT
goto hk
hj:h3=1
goto aE
g7:h1=h0-1
h2=hZ
goto g9
g8:h3=1
goto aE
hb:h4= *(*int32)(unsafe.Add(a,_consts[226]))
if h4==0{aI=Y
goto N
}
if h4<=0{aI=Y
goto N
}
nA= *(*int32)(unsafe.Add(a,_consts[227]))
h5=h4-1
h6=Y
hl:h7=int32(uint32(h5+h6)>>1)
jB=nA+h7<<2
nB=int32(*_u16(a,uint32(jB)))
if l1<nB{goto hm
}
nC=int32(*_u16(a,uint32(jB)+2))
if uint32(l1&65535)<=uint32(nC){goto hn
}
h8=h5
h9=h7+1
ho:if h9<=h8{h5=h8
h6=h9
goto hl
}
goto hg
hm:h8=h7-1
h9=h6
goto ho
hn:ih=1
goto aF
hd:ie=id-1
ig=ic
goto hf
he:ih=1
goto aF
}
func Fn16750(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var A,ax,l,I,s,ay,az,aA,n,aB,t,J,K,i,L,N int32
var aC,u,O,aD,P,aE,Q,aF,R,S,T,v,U,aG,V,aH int32
var W,j,aI,aJ,aK,B,aL,e,g,w,X,aM,aN,o,aO,aP int32
var Y,aQ,aR,aS,h,C,p,d,b,c,D,aT,aU,aV,Z,aW int32
var aX,x,aa,ab,aY,k,E,aZ,ac,ad,ae,F,G,a0,a1,a2 int32
var a3,f,a4,af,a5,a6,a7,ag,a8,a9,ba,ah,bb,ai,aj,ak int32
var bc,bd,be,bf,H,al,y,am,q,an,bg,bh,ao,ap,aq,r int32
var ar,as,at,bi,au,bj,bk,bl,av,aw,bm,z int32
A=0
ax=m.G0
l=ax-16
m.G0=l
*_i32(a,uint32(l3))=A
I= *_i32(a,uint32(l0)+1784)
s=I+68
ay= *_i32(a,uint32(l1)+8)
az= *_i32(a,uint32(l1)+4)
aA= *_i32(a,uint32(l1))
n=l2&128
if n==A{goto g
}
aB= *_i32(a,uint32(l0)+2400)
if aB!=0{goto g
}
t= *_i32(a,uint32(s)+4)
if t==0{goto g
}
J=t&3
K= *_i32(a,uint32(s))
if 4<=uint32(t){goto s
}
T=K
t:v=T+12
U=J
u:aG= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aG& -4
V=U-1
if V!=0{v=v+36
U=V
goto u
}
g:aH= *_i32(a,uint32(I)+72)
W=aH+31
j=Fn18721(m,W,28,9123030,819)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
if j!=0{goto v
}
Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
Fn17929(m,9123030,821,8564478)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
B=0
Fn16899(m,l0,80,524303,B,B)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
z=B
h:m.G0=l+16
return z
s:i=K
L=t& -4
w:N=i+12
aC= *_i32(a,uint32(N))
u= -4
*_i32(a,uint32(N))=aC&u
O=i+48
aD= *_i32(a,uint32(O))
*_i32(a,uint32(O))=aD&u
P=i+84
aE= *_i32(a,uint32(P))
*_i32(a,uint32(P))=aE&u
Q=i+120
aF= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=aF&u
R=i+144
S=L-4
if S!=0{i=R
L=S
goto w
}
if J==0{goto g
}
T=R
goto t
v:e=aA
g=ay
w=A
f:switch g{case 0:goto x
case 1:goto k
default:}
if g&-2==2{goto k
}
X=g-4
aM=int32(*_u8(a,uint32(e)+3))
aN=int32(*_u8(a,uint32(e)+2))
o=aM|aN<<8
if uint32(o)<=uint32(X){goto y
}
k:Fn17928(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
Fn17929(m,9123030,832,8564478)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
Y=0
Fn16899(m,l0,50,110,Y,Y)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
i:Fn18829(m,j,9123030,916)
a=m.M
bm=m.ExcPending
if bm==0{z=0
goto h
}
b:return 0
x:if l5!=0{goto z
}
A: *_i32(a,uint32(l3))=j
aw=1
if l4==0{z=aw
goto h
}
*_i32(a,uint32(l4))=W
z=aw
goto h
y:aR=int32(*_u8(a,uint32(e)))
aS=int32(*_u8(a,uint32(e)+1))
h=X-o
C=e+4
p=C+o
d=aS|aR<<8
if d<=13171{goto B
}
if d<=64999{goto C
}
if d==65000{goto D
}
if d==65037{goto E
}
if d!=65281{goto j
}
b=0
c=24122912
a:D= *_i32(a,uint32(c)+4)
if D&l2==0{goto c
}
aT= *_i32(a,uint32(l0)+12)
aU= *_i32(a,uint32(aT)+116)
aV=int32(*_u8(a,uint32(aU)+40))
if aV&8!=0{goto F
}
if D&2!=0{goto c
}
G:f=j+b*28
H:if f==0{goto l
}
a4= *_i32(a,uint32(f)+12)
if a4==1{goto c
}
if n==0{goto m
}
if d!=41{goto m
}
if h!=0{goto c
}
m:af=base.I32_div_s(f-j,int32(28))
if l2&24704!=0{goto d
}
if 30<uint32(af){goto d
}
if d==18{goto d
}
if d==44{goto d
}
if d==65281{goto d
}
a5=int32(*_u8(a,uint32(af+(l0+2052))))
if a5&2!=0{goto d
}
if base.B2i32(l2&256!=0)&base.B2i32(d==65000)!=0{goto d
}
Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
Fn17929(m,9123030,880,8564478)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
ag=0
Fn16899(m,l0,110,217,ag,ag)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
goto i
d: *_i32(a,uint32(f)+24)=w
*_i32(a,uint32(f)+20)=d
ai=1
*_i32(a,uint32(f)+12)=ai
*_i32(a,uint32(f)+8)=o
*_i32(a,uint32(f)+4)=az
*_i32(a,uint32(f))=C
aj=w+ai
ak= *_i32(a,uint32(l0)+2084)
if ak==0{e=p
g=h
w=aj
goto f
}
bc= *_i32(a,uint32(l0)+32)
bd= *_i32(a,uint32(l0)+60)
be= *_i32(a,uint32(l0)+2088)
m.T0[ak].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,bc,base.B2i32(bd==0),d,C,o,be)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
e=p
g=h
w=aj
goto f
c:Fn17928(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
Fn17929(m,9123030,845,8564478)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
ah=0
Fn16899(m,l0,47,110,ah,ah)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
goto i
l:if n==0{e=p
g=h
goto f
}
if d!=41{e=p
g=h
goto f
}
if h==0{e=p
g=h
goto f
}
goto c
j:Z=0
*_i32(a,uint32(l)+12)=Z
if n==Z{x=int32(uint32(l2^-1)>>7)&2
goto n
}
aW= *_i32(a,uint32(l0)+2400)
if aW==1{goto I
}
J:x=1
n:aa=l+12
ab= *_i32(a,uint32(s)+4)
if ab!=0{goto K
}
L:ae=0
M:F=ae
N:if F==0{goto l
}
G= *_i32(a,uint32(F)+8)
if G&l2==0{goto c
}
a0= *_i32(a,uint32(l0)+12)
a1= *_i32(a,uint32(a0)+116)
a2=int32(*_u8(a,uint32(a1)+40))
if a2&8!=0{goto O
}
if G&2!=0{goto c
}
P:a3= *_i32(a,uint32(l)+12)
f=j+a3*28+868
goto H
Q:b=30
c=24123992
goto a
R:b=29
c=24123956
goto a
E:b=27
c=24123884
goto a
S:b=26
c=24123848
goto a
T:b=25
c=24123812
goto a
U:b=24
c=24123776
goto a
D:b=23
c=24123740
goto a
V:b=22
c=24123704
goto a
W:b=21
c=24123668
goto a
X:b=20
c=24123632
goto a
Y:b=19
c=24123596
goto a
Z:b=18
c=24123560
goto a
aa:b=17
c=24123524
goto a
ab:b=16
c=24123488
goto a
ac:b=15
c=24123452
goto a
ad:b=14
c=24123416
goto a
ae:b=13
c=24123380
goto a
af:b=12
c=24123344
goto a
ag:b=11
c=24123308
goto a
ah:b=10
c=24123272
goto a
ai:b=9
c=24123236
goto a
aj:b=8
c=24123200
goto a
ak:b=7
c=24123164
goto a
al:b=6
c=24123128
goto a
am:b=5
c=24123092
goto a
an:b=4
c=24123056
goto a
ao:b=3
c=24123020
goto a
ap:b=2
c=24122984
goto a
aq:b=1
c=24122948
goto a
B:switch d{case 0:goto aq
case 1:goto ap
default:goto j
case 5:goto ak
case 10:goto am
case 11:goto an
case 12:goto ao
case 13:goto Z
case 14:goto ah
case 16:goto ai
case 18:goto af
case 19:goto ab
case 20:goto aa
case 21:goto R
case 22:goto ag
case 23:goto ae
case 27:goto U
case 35:goto al
case 41:goto Q
case 42:goto T
case 43:goto Y
case 44:goto V
case 45:goto X
case 47:goto S
case 49:goto ac
case 50:goto ad
case 51:goto W
}
C:if d==13172{goto aj
}
if d!=64768{goto j
}
b=28
c=24123920
goto a
F:if D&1==0{goto G
}
goto c
I:aX= *_i32(a,uint32(l0)+2396)
if aX==1{x=0
goto n
}
goto J
K:aY= *_i32(a,uint32(s))
k=aY
E=0
ar:aZ=int32(*_u16(a,uint32(k)))
if d!=aZ{goto o
}
if x==2{goto p
}
ac= *_i32(a,uint32(k+4))
if x==ac{goto p
}
if ac!=2{goto o
}
p:if aa==0{ae=k
goto M
}
*_i32(a,uint32(aa))=E
F=k
goto N
o:ad=E+1
if ab!=ad{k=k+36
E=ad
goto ar
}
goto L
O:if G&1==0{goto P
}
goto c
z:H=l2&2048
al=int32(uint32(H)>>11)
y= -1116
as:am= *_i32(a,uint32(y)+uint32(_consts[228]))
if am==0{goto e
}
q= *_i32(a,uint32(y)+uint32(_consts[229]))
if q&l2==0{goto e
}
an= *_i32(a,uint32(l0)+12)
bg= *_i32(a,uint32(an)+116)
bh= *_i32(a,uint32(bg)+40)
ao=bh&8
if H|ao==0{goto at
}
if q&4==0{r=al
goto q
}
aq=0
if base.B2i32(H!=0)&base.B2i32(ao==aq)==aq{goto e
}
r=al
q:if r!=0{goto au
}
ar=0
av:if ar!=0{goto e
}
as=q&32
at=0
if base.B2i32(as==at)|base.B2i32(n!=at)|r!=1{goto e
}
if as!=0{goto aw
}
ax:if q&64!=0{goto ay
}
r:bk=m.T0[am].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
if bk==0{goto i
}
e:av=y+36
if av!=0{y=av
goto as
}
goto A
at:ap= *_i32(a,uint32(an))
r=base.B2i32(771<ap)&base.B2i32(ap!=65536)
goto q
au:ar=q&16
goto av
aw:bi= *_i32(a,uint32(l0)+60)
au=0
if r|base.B2i32(bi==au)==au{goto e
}
goto ax
ay:bj= *_i32(a,uint32(l0)+952)
if bj!=0{goto e
}
goto r
goto r
}
func Fn17697(m*base.Module,l0 int32)int32{a:=m.M
var r,cR,cS,bi,cT,cU,cV,cW,cX,ai,cY,cZ,c0,bj,c1,aj int32
var e,ak,c2,c3,H,al,am,bk,bl,c4,bm,c5,b,c6,c7,bn int32
var c8,c9,c,da,bo,an,o,db,dc,dd,de,df,B,bp,d,dg int32
var dh,di,dj,bq,br,bs,ao,dk,bt,T,dl,dm,dn,do,dp,dq int32
var w,U,V,bu,bv,bw,bx,C,dr,ds,dt,du,dv,dw,dx,dy int32
var dz,dA,dB,dC,dD,by,dE,dF,dG,bz,g,dH,bA,dI,dJ,ap int32
var aq,ar,dK,bB,dL,as,W,bC,bD,bE,at,bF,bG,au,av,bH int32
var bI,aw,ax,bJ,ay,az,bK,aA,aB,bL,bM,bN,bO,bP,bQ,bR int32
var bS,dM,aC,bT,bU,aD,bV,aE,aF,bW,aG,aH,bX,aI,aJ,bY int32
var bZ,X,dN,dO,b0,p,b1,f,Y,dP,b2,dQ,dR,dS,dT,dU int32
var dV,aK,dW,b3,b4,b5,dX,dY,dZ,Z,d0,aL,d1,d2,q,d3 int32
var d4,d5,d6,b6,d7,d8,d9,ea,eb,ec,ed,ee,ef,aM,aN,aO int32
var eg,b7,eh,aP,aa,b8,b9,ca,aQ,cb,cc,aR,aS,cd,ce,aT int32
var aU,cf,aV,aW,cg,aX,aY,ch,ci,cj,ck,cl,cm,cn,co,ei int32
var aZ,cp,cq,a0,cr,a1,a2,cs,a3,a4,ct,a5,a6,cu,cv,a7 int32
var cw,ej,ek,el,s,em,en,x,eo,a8,t,ep,cx,eq,er,es int32
var et,cy,eu,D,ev,ab,ew,ex,ey,cz,ez,eA,y,z,A,I int32
var u,cA,cB,cC,cD,E,F,a9,ba,v,cE,cF,cG,cH,cI,cJ int32
var cK,cL,cM,h,i,j,k,l,n,cN,J,K,L,N,O,P int32
var Q,R,S,eB,eC,cO,eD,bb,bc,bd,be,bf,bg,bh,eE,G int32
var ac,ad,ae,af,ag,ah,eF,eG,eH,eI,eJ,eK,eL,eM,cP,eN int32
var eO,eP,cQ,eQ int32
r=0
if l0==r{goto w
}
cU= *_i32(a,uint32(l0))
switch cU{case 0:goto x
case 1:goto y
case 2:goto z
default:}
Fn17928(m)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
Fn17929(m,9135555,864,8551898)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
cQ=0
Fn17930(m,16,115,cQ,cQ)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
z:return 0
w:Fn17928(m)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
Fn17929(m,9135555,840,8551898)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
bi=0
Fn17930(m,16,124,bi,bi)
a=m.M
cT=m.ExcPending
if cT==0{return 0
}
a:return 0
y:aj=523
e= *_i32(a,uint32(l0)+4)
ak= *_i32(a,uint32(e)+4)
if ak==0{v=aj
goto c
}
c2= *_i32(a,uint32(ak))
if c2==0{v=aj
goto c
}
c3= *_i32(a,uint32(ak)+4)
if c3==0{v=aj
goto c
}
H=536
al= *_i32(a,uint32(e)+8)
if al==0{v=H
goto c
}
am= *_i32(a,uint32(al))
if am==0{v=H
goto c
}
bk= *_i32(a,uint32(am)+8)
if bk==0{v=H
goto c
}
bl= *_i32(a,uint32(al)+4)
if bl==0{v=H
goto c
}
c4= *_i32(a,uint32(bl)+8)
if c4==0{v=H
goto c
}
bm=0
c5= *_i32(a,uint32(am))
b=Fn17317(m,bk,c5,bm)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if b==0{goto A
}
c7= *_i32(a,uint32(e)+8)
bn= *_i32(a,uint32(c7)+4)
c8= *_i32(a,uint32(bn)+8)
c9= *_i32(a,uint32(bn))
c=Fn17317(m,c8,c9,0)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if c==0{goto B
}
an=103
o=0
db= *_i32(a,uint32(e)+4)
dc= *_i32(a,uint32(db))
dd=Fn19065(m,dc)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
switch dd-406{case 0:goto C
case 1:goto D
default:J=o
K=666
L=o
N=an
O=r
P=r
Q=b
R=c
S=r
}
h:Fn17928(m)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
Fn17929(m,9135555,K,8551957)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
cO=0
Fn17930(m,16,N,cO,cO)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
bb=J
bc=L
bd=O
be=P
bf=Q
bg=R
bh=S
l:Fn17755(m,bb)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
G=0
ac=bc
ad=bd
ae=be
af=bf
ag=bg
ah=bh
i:Fn17755(m,ah)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
Fn17307(m,ac)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
Fn17307(m,af)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
Fn17307(m,ag)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
Fn17756(m,ad)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
Fn17285(m,ae)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
if G==0{goto E
}
*_i32(a,uint32(G)+20)=0
return G
x:cV= *_i32(a,uint32(l0)+4)
cW=Fn19065(m,cV)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
ai=Fn17635(m,cW)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if ai!=0{*_i32(a,uint32(ai)+20)=1
return ai
}
Fn17928(m)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
Fn17929(m,9135555,848,8551898)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
bj=0
Fn17930(m,16,119,bj,bj)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
return 0
b:cN=0
J=h
K=i
L=j
N=k
O=cN
P=cN
Q=l
R=n
S=r
goto h
m:h=cI
i=cJ
j=cM
k=cK
l=cL
n=0
goto b
n:cH=0
cI=cE
cJ=cF
cK=cG
cL=cH
cM=cH
goto m
c:cE=0
cF=v
cG=115
goto n
A:cE=bm
cF=541
cG=524291
goto n
B:bo=0
cI=bo
cJ=546
cK=524291
cL=b
cM=bo
goto m
j:h=o
i=a9
j=0
k=ba
l=b
n=c
goto b
f:h=0
i=E
j=d
k=F
l=b
n=c
goto b
o:cD=0
bb=cA
bc=cB
bd=cD
be=cD
bf=b
bg=c
bh=cC
goto l
d:cA=u
cB=d
cC=0
goto o
p:cA=f
cB=p
cC=0
goto o
g:h=f
i=I
j=p
k=115
l=b
n=c
goto b
e:J=f
K=y
L=p
N=z
O=q
P=0
Q=b
R=A
S=r
goto h
q:y=722
z=122
A=c
goto e
r:em=Fn17762(m,f,q,b,s)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
if em==0{goto F
}
x=Fn17282(m)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if x==0{goto G
}
a8=763
t=Fn17761(m,f)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if t==0{ab=a8
goto k
}
cx=0
eq=Fn17767(m,t,cx,cx)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if eq!=1{ab=a8
goto k
}
es=Fn17762(m,t,q,b,0)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if es==0{ab=a8
goto k
}
cy=Fn17637(m,t,x)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if cy==0{goto H
}
D=Fn17635(m,cy)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
if D!=0{goto I
}
ab=788
k:J=f
K=ab
L=p
N=Y
O=q
P=x
Q=b
R=s
S=t
goto h
J:h=o
i=631
j=d
k=115
l=b
n=c
goto b
s:Y=524304
if f==0{goto K
}
dP= *_i32(a,uint32(e)+8)
b2= *_i32(a,uint32(dP)+8)
if b2!=0{goto L
}
M:Z=699
d0= *_i32(a,uint32(e)+16)
if d0==0{I=Z
goto g
}
aL= *_i32(a,uint32(e)+12)
if aL==0{I=Z
goto g
}
d1= *_i32(a,uint32(aL)+8)
if d1==0{I=Z
goto g
}
d2= *_i32(a,uint32(aL))
if d2==0{I=Z
goto g
}
q=Fn17759(m,f)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if q==0{goto p
}
d4= *_i32(a,uint32(e)+12)
d5= *_i32(a,uint32(d4)+8)
d6=int32(*_u8(a,uint32(d5)))
*_i32(a,uint32(f)+28)=d6&254
b6= *_i32(a,uint32(e)+12)
d7= *_i32(a,uint32(b6)+8)
d8= *_i32(a,uint32(b6))
d9=Fn17794(m,f,q,d7,d8,0)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if d9==0{goto N
}
eb= *_i32(a,uint32(e)+16)
ec=Fn17003(m,eb,b)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
if ec==0{goto O
}
ee= *_i32(a,uint32(b)+12)
if ee!=0{goto q
}
ef= *_i32(a,uint32(b)+4)
if ef==0{goto q
}
aM=0
aN= *_i32(a,uint32(b)+4)
aO=aN-1
eg=int32(*_u8(a,uint32(b)+16))
if eg&4!=0{goto P
}
if aN==0{goto Q
}
ei= *_i32(a,uint32(b))
aZ= *_i32(a,uint32(ei+aO<<2))
cp=0
cq=16
a0=int32(uint32(aZ)>>(uint(cq)%32))
if a0!=0{goto R
}
cr=cp
S:if a0!=0{goto T
}
a1=aZ
U:a2=int32(uint32(a1)>>8)
if a2!=0{goto V
}
cs=0
W:if a2!=0{goto X
}
a3=a1
Y:a4=int32(uint32(a3)>>4)
if a4!=0{goto Z
}
ct=0
aa:if a4!=0{goto ab
}
a5=a3
ac:a6=int32(uint32(a5)>>2)
if a6!=0{goto ad
}
cu=0
ae:if a6!=0{goto af
}
cv=a5
ag:a7=aO<<5|base.B2i32(aZ!=cp)|cr|cs|ct|cu+base.B2i32(1<uint32(cv))
t:if b1+1<a7{goto ah
}
cw= *_i32(a,uint32(e)+20)
if cw==0{goto ai
}
ek=Fn17003(m,cw,c)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
if ek!=0{s=c
goto r
}
y=735
z=524301
A=c
goto e
C:dG= *_i32(a,uint32(e)+4)
bz= *_i32(a,uint32(dG)+4)
if bz==0{goto aj
}
g=Fn17003(m,bz,0)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
if g==0{goto ak
}
bA=653
dI= *_i32(a,uint32(g)+12)
if dI!=0{h=o
i=bA
j=g
k=an
l=b
n=c
goto b
}
dJ= *_i32(a,uint32(g)+4)
if dJ==0{h=o
i=bA
j=g
k=an
l=b
n=c
goto b
}
ap=0
aq= *_i32(a,uint32(g)+4)
ar=aq-1
dK=int32(*_u8(a,uint32(g)+16))
if dK&4!=0{goto al
}
if aq==0{goto am
}
dM= *_i32(a,uint32(g))
aC= *_i32(a,uint32(dM+ar<<2))
bT=0
bU=16
aD=int32(uint32(aC)>>(uint(bU)%32))
if aD!=0{goto an
}
bV=bT
ao:if aD!=0{goto ap
}
aE=aC
aq:aF=int32(uint32(aE)>>8)
if aF!=0{goto ar
}
bW=0
as:if aF!=0{goto at
}
aG=aE
au:aH=int32(uint32(aG)>>4)
if aH!=0{goto av
}
bX=0
aw:if aH!=0{goto ax
}
aI=aG
ay:aJ=int32(uint32(aI)>>2)
if aJ!=0{goto az
}
bY=0
aA:if aJ!=0{goto aB
}
bZ=aI
aC:X=ar<<5|base.B2i32(aC!=bT)|bV|bW|bX|bY+base.B2i32(1<uint32(bZ))
u:if 661<X{goto aD
}
dN=Fn17690(m,g,b,c,0)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
b0=o
p=g
b1=X
f=dN
goto s
D:df= *_i32(a,uint32(e)+4)
B= *_i32(a,uint32(df)+4)
bp= *_i32(a,uint32(B))
if 661<bp{goto aE
}
d=Fn17308(m)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if d==0{goto aF
}
dh= *_i32(a,uint32(B)+4)
di=Fn19065(m,dh)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
switch di-681{case 0:J=o
K=627
L=d
N=126
O=r
P=r
Q=b
R=c
S=r
goto h
case 1:goto aG
case 2:goto aH
default:goto J
}
aE:a9=566
ba=143
goto j
aF:a9=571
ba=524291
goto j
v:dE=Fn17691(m,d,b,c,0)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
b0=by
p=d
b1=bp
f=dE
goto s
aH:w= *_i32(a,uint32(B)+8)
if w==0{goto aI
}
U=132
V=611
bu= *_i32(a,uint32(B))
bv= *_i32(a,uint32(w)+8)
if bu<=bv{E=V
F=U
goto f
}
bw= *_i32(a,uint32(w)+4)
if bv<=bw{E=V
F=U
goto f
}
bx= *_i32(a,uint32(w))
if bw<=bx{E=V
F=U
goto f
}
if bx<=0{E=V
F=U
goto f
}
C=0
dr=Fn17327(m,d,bu)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if dr==0{u=C
goto d
}
dt= *_i32(a,uint32(w))
du=Fn17327(m,d,dt)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
if du==0{u=C
goto d
}
dw= *_i32(a,uint32(w)+4)
dx=Fn17327(m,d,dw)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
if dx==0{u=C
goto d
}
dz= *_i32(a,uint32(w)+8)
dA=Fn17327(m,d,dz)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if dA==0{u=C
goto d
}
dC=Fn17327(m,d,0)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if dC==0{u=C
goto d
}
by=C
goto v
aG:bq= *_i32(a,uint32(B)+8)
if bq==0{goto aJ
}
br=137
bs=589
ao=Fn17001(m,bq)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if ao<=0{E=bs
F=br
goto f
}
bt= *_i32(a,uint32(B))
if bt<=ao{E=bs
F=br
goto f
}
T=0
dl=Fn17327(m,d,bt)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if dl==0{u=T
goto d
}
dn=Fn17327(m,d,ao)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if dn==0{u=T
goto d
}
dp=Fn17327(m,d,0)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if dp==0{u=T
goto d
}
by=T
goto v
aJ:h=0
i=582
j=d
k=115
l=b
n=c
goto b
aI:h=o
i=605
j=d
k=115
l=b
n=c
goto b
aj:a9=643
ba=115
goto j
ak:h=o
i=648
j=0
k=524301
l=b
n=c
goto b
al:bB= *_i32(a,uint32(g)+8)
if 0<bB{goto aK
}
bR=ap
aL:if aq!=0{goto aM
}
bS=0
aN:X=bS
goto u
aK:dL= *_i32(a,uint32(g))
as=dL
W=ar
bC=ap
bD=bB
bE=ap
aO:if W!=0{goto aP
}
at= -1
aQ:bF=0
bG=16
au= *_i32(a,uint32(as))
av=int32(uint32(au)>>(uint(bG)%32))
if av!=0{goto aR
}
bH=bF
aS:bI=0
if av!=0{goto aT
}
aw=au
aU:ax=int32(uint32(aw)>>8)
if ax!=0{goto aV
}
bJ=bI
aW:if ax!=0{goto aX
}
ay=aw
aY:az=int32(uint32(ay)>>4)
if az!=0{goto aZ
}
bK=0
a0:if az!=0{goto a1
}
aA=ay
a2:aB=int32(uint32(aA)>>2)
if aB!=0{goto a3
}
bL=0
a4:if aB!=0{goto a5
}
bM=aA
a6:if W!=0{goto a7
}
bN=bH|base.B2i32(au!=bI)|bJ|bK|bL+base.B2i32(1<uint32(bM))
a8:bO=(at^-1)&32+bC+bN
bP=1
bQ=bD-bP
if bQ!=0{as=as+4
W=W-bP
bC=bO
bD=bQ
bE=at
goto aO
}
bR=bO
goto aL
aP:at=bE
goto aQ
aR:bH=bG
goto aS
aT:aw=av
goto aU
aV:bJ=8
goto aW
aX:ay=ax
goto aY
aZ:bK=4
goto a0
a1:aA=az
goto a2
a3:bL=2
goto a4
a5:bM=aB
goto a6
a7:bN=bF
goto a8
aM:bS=bR
goto aN
am:X=0
goto u
an:bV=bU
goto ao
ap:aE=aD
goto aq
ar:bW=8
goto as
at:aG=aF
goto au
av:bX=4
goto aw
ax:aI=aH
goto ay
az:bY=2
goto aA
aB:bZ=aJ
goto aC
aD:h=o
i=659
j=g
k=143
l=b
n=c
goto b
K:h=b0
i=671
j=p
k=Y
l=b
n=c
goto b
L:dQ= *_i32(a,uint32(b2))
if dQ==0{goto a9
}
dR= *_i32(a,uint32(f)+32)
Fn18829(m,dR,9135555,687)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
dT= *_i32(a,uint32(e)+8)
dU= *_i32(a,uint32(dT)+8)
dV= *_i32(a,uint32(dU))
aK=Fn18826(m,dV,9135555,688)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
*_i32(a,uint32(f)+32)=aK
if aK==0{goto p
}
b3= *_i32(a,uint32(e)+8)
b4= *_i32(a,uint32(b3)+8)
b5= *_i32(a,uint32(b4))
if b5!=0{goto ba
}
bb:dY= *_i32(a,uint32(b3)+8)
dZ= *_i32(a,uint32(dY))
*_i32(a,uint32(f)+36)=dZ
goto M
a9:I=684
goto g
ba:dX= *_i32(a,uint32(b4)+8)
base.MemoryCopy(m,aK,dX,b5)
goto bb
N:y=712
z=Y
A=c
goto e
O:y=718
z=524301
A=c
goto e
P:b7= *_i32(a,uint32(b)+8)
if 0<b7{goto bc
}
cn=aM
bd:if aN!=0{goto be
}
co=0
bf:a7=co
goto t
bc:eh= *_i32(a,uint32(b))
aP=eh
aa=aO
b8=aM
b9=b7
ca=aM
bg:if aa!=0{goto bh
}
aQ= -1
bi:cb=0
cc=16
aR= *_i32(a,uint32(aP))
aS=int32(uint32(aR)>>(uint(cc)%32))
if aS!=0{goto bj
}
cd=cb
bk:ce=0
if aS!=0{goto bl
}
aT=aR
bm:aU=int32(uint32(aT)>>8)
if aU!=0{goto bn
}
cf=ce
bo:if aU!=0{goto bp
}
aV=aT
bq:aW=int32(uint32(aV)>>4)
if aW!=0{goto br
}
cg=0
bs:if aW!=0{goto bt
}
aX=aV
bu:aY=int32(uint32(aX)>>2)
if aY!=0{goto bv
}
ch=0
bw:if aY!=0{goto bx
}
ci=aX
by:if aa!=0{goto bz
}
cj=cd|base.B2i32(aR!=ce)|cf|cg|ch+base.B2i32(1<uint32(ci))
bA:ck=(aQ^-1)&32+b8+cj
cl=1
cm=b9-cl
if cm!=0{aP=aP+4
aa=aa-cl
b8=ck
b9=cm
ca=aQ
goto bg
}
cn=ck
goto bd
bh:aQ=ca
goto bi
bj:cd=cc
goto bk
bl:aT=aS
goto bm
bn:cf=8
goto bo
bp:aV=aU
goto bq
br:cg=4
goto bs
bt:aX=aW
goto bu
bv:ch=2
goto bw
bx:ci=aY
goto by
bz:cj=cb
goto bA
be:co=cn
goto bf
Q:a7=0
goto t
R:cr=cq
goto S
T:a1=a0
goto U
V:cs=8
goto W
X:a3=a2
goto Y
Z:ct=4
goto aa
ab:a5=a4
goto ac
ad:cu=2
goto ae
af:cv=a6
goto ag
ah:y=726
z=122
A=c
goto e
ai:Fn17307(m,c)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
s=0
goto r
F:y=740
z=Y
A=s
goto e
G:y=757
z=524291
A=s
goto e
I:Fn17755(m,f)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
*_i32(a,uint32(D)+20)=0
ex= *_i32(a,uint32(e)+8)
ey= *_i32(a,uint32(ex)+8)
if ey!=0{G=D
ac=p
ad=q
ae=x
af=b
ag=s
ah=t
goto i
}
cz=0
ez=Fn17767(m,D,cz,cz)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
if ez==1{G=D
ac=p
ad=q
ae=x
af=b
ag=s
ah=t
goto i
}
bb=D
bc=p
bd=q
be=x
bf=b
bg=s
bh=t
goto l
H:G=f
ac=p
ad=q
ae=x
af=b
ag=s
ah=t
goto i
E:Fn17928(m)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
Fn17929(m,9135555,856,8551898)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
cP=0
Fn17930(m,16,524304,cP,cP)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
return 0
}
func Fn18649(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,am,an,ao,b,C,ap,aq,D,ar,as,at,au,av,aw,ax int32
var n,ay,az,aA,aB,E,aC,aD,F,aE,o,G,H,I,aF,J int32
var p,K,aG,aH,L,N,aI,aJ,aK,O,aL,aM,aN,aO,aP,aQ int32
var aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,P,a1,a2,a3,a4,q int32
var Q,a5,a6,a7,a8,r,a9,R,ba,bb,bc,bd,s,be,t,bf int32
var e,j,S,T,bg,bh,bi,bj,bk,bl,bm,bn,bo,u,bp,U int32
var bq,br,V,bs,W,bt,v,X,bu,bv,bw,w,bx,by,bz,bA int32
var Y,bB,bC,Z,bD,g,h,bE,bF,bG,bH,bI,bJ,bK,aa,bL int32
var bM,bN,c,ab,ac,bO,ad,bP,ae,bQ,x,bR,bS,bT,y,bU int32
var f,af,bV,bW,bX,bY,ag,bZ,b0,b1,b2,ah,b3,b4,b5,b6 int32
var ai,b7,b8,b9,ca,aj,cb,cc,cd,ce,cf,cg,z,ch,i,ak int32
var ci,cj,ck,cl,cm,cn,k,co,cp,cq,cr,al,cs,ct,cu,cv int32
var cw,A,cx,d,cy,cz,cA,l int32
_,_,_,_,_,_=a3,a5,ba,bF,bM,ct
B=0
am=m.G0
an=m.G4
if am-an<65536{goto m
}
ao=m.G0
b=ao-80
m.G0=b
C=0
*_i32(a,uint32(b)+76)=C
if l0==C{goto n
}
Fn18624(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l0))=l2
if l1!=0{goto o
}
a3=Fn17932(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
q= *_i32(a,uint32(l0)+16)
if q==0{goto e
}
Q= *_i32(a,uint32(l0)+64)
if Q==0{goto p
}
R= *_i32(a,uint32(Q)+48)
if R==0{goto h
}
if q==R{goto h
}
ba=Fn17935(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17928(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn17929(m,9131334,697,8499569)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
s=0
Fn17930(m,6,786691,s,s)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
d=s
b:Fn18624(m,l0)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
*_i32(a,uint32(l0))=0
cz= *_i32(a,uint32(b)+76)
Fn18433(m,cz)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
l=d
f:m.G0=b+80
return l
m:base.Wasm_trap_unreachable()
for{}
n:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9131334,586,8499569)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
D=0
Fn17930(m,6,786690,D,D)
a=m.M
ar=m.ExcPending
if ar==0{l= -1
goto f
}
a:return 0
q:ct=Fn17935(m)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
Fn17928(m)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
Fn17929(m,9131334,705,8499569)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
A=0
Fn17930(m,6,134,A,A)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
d=A
goto b
r:Fn17928(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
Fn17929(m,9131334,602,8499569)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
al=0
Fn17930(m,6,154,al,al)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
d=B
goto b
d:co= *_i32(a,uint32(b)+76)
Fn18433(m,co)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
l=k
goto f
i: *_i32(a,uint32(l0)+20)=c
ac= *_i32(a,uint32(c)+8)
bO= *_i32(a,uint32(c)+20)
ad= *_i32(a,uint32(c)+12)
if ad==0{goto s
}
bP= *_i32(a,uint32(ad)+108)
ae=bP
t:bQ= *_i32(a,uint32(l0)+8)
x=m.T0[bO].(func(*base.Module,int32,int32)int32)(m,ae,bQ)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(l0)+24)=x
if x==0{goto u
}
if l2&(l2-1)!=0{goto v
}
if ac!=0{goto w
}
f=9844351
x:switch base.I32_ctz(l2)-4{case 0:goto y
case 1:goto z
case 2:goto A
default:case 10:goto B
case 11:goto C
}
v:Fn17928(m)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
Fn17929(m,9131334,843,8499569)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
z=0
Fn17930(m,6,134,z,z)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
d=z
goto b
o:at= *_i32(a,uint32(l0)+64)
if at==0{goto r
}
au= *_i32(a,uint32(l1)+12)
av= *_i32(a,uint32(l0)+16)
aw= *_i32(a,uint32(av)+12)
ax= *_i32(a,uint32(l0)+8)
n=Fn18430(m,au,aw,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(b)+76)=n
if n!=0{goto D
}
F=B
E:Fn18433(m,n)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
o=F
F:G=0
if o==G{k=G
goto d
}
H= *_i32(a,uint32(l1)+144)
if H!=0{goto G
}
aM= *_i32(a,uint32(l1)+12)
aN= *_i32(a,uint32(l1))
aO= *_i32(a,uint32(l0)+16)
aP= *_i32(a,uint32(aO)+12)
aQ=Fn18058(m,aM,aN,0,aP)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=0{goto g
}
aS= *_i32(a,uint32(l0)+16)
aT=Fn18429(m,aS,12)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(l1)+12)
aW= *_i32(a,uint32(l1))
aX=Fn18058(m,aV,aW,0,aT)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX!=0{goto g
}
Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn17929(m,9131334,670,8499569)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
P=0
Fn17930(m,6,228,P,P)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
k= -2
goto d
D:az= *_i32(a,uint32(l0)+64)
aA= *_i32(a,uint32(l0)+4)
aB= *_i32(a,uint32(l0)+8)
E=Fn18564(m,az,aA,b+76,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(b)+76)
if aD!=0{o=E
goto F
}
F=E
goto E
g:a2= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=a2+1
c=l1
ab=o
goto i
G:I=m.T0[H].(func(*base.Module)int32)(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
J= *_i32(a,uint32(I))
if J==0{goto j
}
p=I
K=J
H:aG=Fn18628(m,l0,K)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{goto I
}
aI= *_i32(a,uint32(p))
if aI!=0{goto g
}
j:Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17929(m,9131334,643,8499569)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
O=0
Fn17930(m,6,228,O,O)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
k= -2
goto d
I:L=p+4
N= *_i32(a,uint32(L))
if N!=0{p=L
K=N
goto H
}
goto j
J:bM=Fn17933(m)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
c=g
ab=h
goto i
e:bF=Fn17933(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(b)+76)
Fn18433(m,bH)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
*_i32(a,uint32(b)+76)=0
Fn17928(m)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
Fn17929(m,9131334,863,8499569)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
aa=0
Fn17930(m,6,150,aa,aa)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
l= -2
goto f
p:a5=Fn17935(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17928(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn17929(m,9131334,687,8499569)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
r=0
Fn17930(m,6,154,r,r)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
d=r
goto b
h:t=Fn18429(m,q,12)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if t==0{goto q
}
e=0
j=1
K:if e==0{goto k
}
S= *_i32(a,uint32(e)+16)
T=1
*_i32(a,uint32(e)+16)=S-T
if T<S{goto k
}
bg= *_i32(a,uint32(e)+4)
Fn18829(m,bg,9131334,464)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(e)+12)
Fn18963(m,bi)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn18829(m,e,9131334,467)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
k:bl= *_i32(a,uint32(b)+76)
Fn18433(m,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(b)+76)=0
if j==1{goto L
}
br= *_i32(a,uint32(l0)+16)
V= *_i32(a,uint32(br)+20)
bs= *_i32(a,uint32(l0)+8)
W=Fn18053(m,V,12,t,bs,11591,11592,11593)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if W==0{goto e
}
v=W
X=V
M:bu= *_i32(a,uint32(l0)+16)
bv= *_i32(a,uint32(bu)+12)
bw= *_i32(a,uint32(l0)+8)
w=Fn18430(m,X,bv,bw)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(b)+76)=w
if w==0{goto N
}
by= *_i32(a,uint32(l0)+64)
bz= *_i32(a,uint32(l0)+4)
bA= *_i32(a,uint32(l0)+8)
Y=Fn18564(m,by,bz,b+76,bA)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *_i32(a,uint32(b)+76)
if bC!=0{g=v
h=Y
goto l
}
Z=Y
O:Fn18433(m,w)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
g=v
h=Z
l:if uint32(j)<=1{goto P
}
Q:if h!=0{goto J
}
Fn18644(m,g)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto e
L:bn= *_i32(a,uint32(l0)+4)
bo= *_i32(a,uint32(l0)+8)
u=Fn18051(m,bn,12,t,bo,11591,11592,11593)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if u!=0{bq= *_i32(a,uint32(u)+12)
v=u
X=bq
goto M
}
U=0
g=U
h=U
goto l
N:Z=0
goto O
P:if h==0{e=g
j=j+1
goto K
}
goto Q
s:ae=0
goto t
u:Fn17928(m)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
Fn17929(m,9131334,792,8499569)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
y=0
Fn17930(m,6,134,y,y)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
d=y
goto b
c:ak=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,x,ab,0)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ak<=0{goto R
}
cm=Fn18641(m,l0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
k=cm
goto d
w:f=ac
goto x
A:aj= *_i32(a,uint32(c)+64)
if aj!=0{i=aj
goto c
}
Fn17928(m)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn17929(m,9131334,835,8499569)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+68)=f
*_i32(a,uint32(b)+64)=cd
Fn17930(m,6,237,8608150,b- -64)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
d= -2
goto b
C:ai= *_i32(a,uint32(c)+52)
if ai!=0{i=ai
goto c
}
Fn17928(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn17929(m,9131334,826,8499569)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+52)=f
*_i32(a,uint32(b)+48)=b9
Fn17930(m,6,237,8608223,b+48)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
d= -2
goto b
z:ah= *_i32(a,uint32(c)+44)
if ah!=0{i=ah
goto c
}
Fn17928(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn17929(m,9131334,817,8499569)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+36)=f
*_i32(a,uint32(b)+32)=b5
Fn17930(m,6,237,8608094,b+32)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
d= -2
goto b
B:ag= *_i32(a,uint32(c)+32)
if ag!=0{i=ag
goto c
}
Fn17928(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn17929(m,9131334,808,8499569)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+20)=f
*_i32(a,uint32(b)+16)=b1
Fn17930(m,6,237,8608298,b+16)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
d= -2
goto b
y:af= *_i32(a,uint32(c)+24)
if af!=0{i=af
goto c
}
Fn17928(m)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
Fn17929(m,9131334,799,8499569)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=bX
Fn17930(m,6,237,8608207,b)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
d= -2
goto b
R:cj= *_i32(a,uint32(l0)+24)
ck= *_i32(a,uint32(c)+104)
m.T0[ck].(func(*base.Module,int32))(m,cj)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
d=ak
goto b
}
func Fn19191(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,aN,c,aO,aP,ab,aQ,p,aR,O,aS,ac,aT,aU,aV,ad int32
var aW,aX,aY,aZ,P,ae,af,a0,a1,a2,a3,a4,ag,a5,ah,ai int32
var aj,a6,a7,a8,a9,ak,ba,al,bb,bc,bd,am,be,an,bf,ao int32
var ap,aq,q,bg,f,bh,bi,bj,bk,bl,bm,Q,bn,ar,R,C int32
var bo,bp,as,bq,t,br,bs,bt,S,bu,T,bv,bw,D,bx,by int32
var bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,g,h,d,i,o,x int32
var j,bJ,at,y,E,bK,bL,bM,F,bN,bO,au,bP,av,bQ,bR int32
var e,bS,bT,bU,aw,bV,bW,bX,U,bY,G,bZ,b0,b1,b2,b3 int32
var b4,b5,b6,b7,b8,H,b9,ca,cb,cc,ax,ay,cd,ce,cf,cg int32
var ch,ci,cj,ck,cl,az,V,cm,aA,cn,co,cp,cq,cr,cs,aB int32
var z,I,ct,cu,cv,u,J,cw,aC,cx,cy,aD,cz,aE,v,cA int32
var aF,cB,cC,W,cD,cE,cF,K,cG,cH,cI,cJ,cK,cL,cM,cN int32
var aG,cO,aH,X,cP,aI,cQ,cR,w,cS,cT,cU,cV,cW,cX,A int32
var cY,aJ,cZ,c0,c1,c2,c3,c4,c5,c6,Y,c7,aK,c8,c9,aL int32
var da,B,Z,db,dc,aM,dd,L,de,df,aa,r,s,k,l,n int32
var dg,dh,di,dj,dk,N int32
_,_,_,_,_,_,_=bW,b5,ca,cQ,cZ,c8,db
b=0
aN=m.G0
c=aN-112
m.G0=c
*_i32(a,uint32(c)+104)=b
if l0==b{goto t
}
if l0!=0{goto u
}
p=0
v:if p==0{goto w
}
aR= *_i32(a,uint32(p))
O=aR
x:if p==0{goto y
}
aS= *_i32(a,uint32(p)+4)
ac=aS
z:aT= *_i32(a,uint32(l0)+20)
if aT==0{goto A
}
aX= *_i32(a,uint32(l0)+16)
aY=Fn19065(m,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
switch aY-21{case 0:h=b
d=b
i=b
o=b
x=b
j=b
goto e
case 1:goto B
case 2:goto C
case 3:goto D
case 4:goto E
default:}
Fn17928(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn17929(m,9122206,293,8500346)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
am=0
Fn17930(m,33,112,am,am)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
r=b
s=b
d:k=0
l=r
n=s
b:Fn17052(m,l)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
Fn18028(m,n)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
di= *_i32(a,uint32(c)+104)
Fn17223(m,di)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
Fn17223(m,k)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
N=0
i:m.G0=c+112
return N
t:Fn17928(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn17929(m,9122206,237,8500346)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
ab=0
Fn17930(m,33,143,ab,ab)
a=m.M
aQ=m.ExcPending
if aQ==0{N=b
goto i
}
a:return 0
u:p=l0+24
goto v
w:O=0
goto x
y:ac=0
goto z
A:Fn17928(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn17929(m,9122206,255,8500346)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
ad=0
Fn17930(m,33,122,ad,ad)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
N=b
goto i
e:if h==0{goto F
}
bJ= *_i32(a,uint32(h))
at=bJ
G:if 0<at{goto H
}
I:if x!=0{goto J
}
K:if i==0{w=b
goto j
}
e=Fn17197(m,24169956)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if e==0{goto L
}
bW=Fn17205(m,e,129,0,c+12)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
U= *_i32(a,uint32(i)+8)
if i==0{goto M
}
bY= *_i32(a,uint32(i)+12)
G=bY
N:bZ=Fn18073(m,i)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1=Fn19055(m,bZ)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(o))=b1
if 0<G{goto O
}
P:b5=Fn17932(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7=Fn18079(m,i)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
H=Fn18049(m,O,b7,ac)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca=Fn17933(m)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(c)+12)
if H!=0{goto Q
}
ax=i
R:ay=0
cd=Fn18031(m,cc,ax,ay,ay,1)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd<=0{goto S
}
Fn18028(m,H)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg= *_i32(a,uint32(c)+12)
ch=Fn18047(m,cg,c+32)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ch<=0{k=e
l=d
n=b
goto b
}
cj= *_i32(a,uint32(c)+12)
ck=Fn18031(m,cj,0,c+32,c+16,1)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if ck<=0{k=e
l=d
n=b
goto b
}
if G<=0{goto o
}
az= *_i32(a,uint32(o)+4)
if az==0{goto T
}
aA=az
U:cn= *_i32(a,uint32(c)+12)
co=Fn18066(m,cn,aA)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if 0<co{goto o
}
cq= *_i32(a,uint32(o)+4)
Fn17124(m,cq)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
*_i32(a,uint32(o)+4)=0
k=e
l=d
n=b
goto b
p:q= *_i32(a,uint32(ao))
bg=m.G0
f=bg-16
m.G0=f
bh= *_i32(a,uint32(q)+16)
bi=Fn19065(m,bh)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi==21{goto V
}
bk= *_i32(a,uint32(q)+16)
bl=Fn19065(m,bk)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if uint32(bl-21)<6{goto f
}
Q= *_i32(a,uint32(q)+20)
if Q==0{goto f
}
bn= *_i32(a,uint32(Q))
if bn!=4{goto f
}
ar=Q+4
W:R= *_i32(a,uint32(ar))
if R==0{goto f
}
C=Fn17050(m,R)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if C==0{goto q
}
bp=int32(*_u8(a,uint32(R)+12))
if bp&16==0{g=C
goto c
}
as=0
Fn17053(m,C,as,as)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
g=C
c:m.G0=f+16
h=aq
d=g
i=b
o=b
x=ap
j=b
goto e
B:an= *_i32(a,uint32(l0)+20)
bf= *_i32(a,uint32(an)+4)
ao=an+20
ap=b
aq=bf
goto p
E:al= *_i32(a,uint32(l0)+20)
bb= *_i32(a,uint32(al)+4)
ao=al+8
ap=bb
aq=0
goto p
C:ah= *_i32(a,uint32(l0)+20)
ai= *_i32(a,uint32(ah)+8)
aj= *_i32(a,uint32(ai)+12)
if aj!=0{goto X
}
Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9122206,282,8500346)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ak=0
Fn17930(m,33,116,ak,ak)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
r=b
s=b
goto d
D:P= *_i32(a,uint32(l0)+20)
ae= *_i32(a,uint32(P)+20)
af= *_i32(a,uint32(ae)+12)
if af!=0{goto Y
}
Fn17928(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn17929(m,9122206,273,8500346)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
ag=0
Fn17930(m,33,116,ag,ag)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
r=b
s=b
goto d
Y:a0= *_i32(a,uint32(P)+4)
a1= *_i32(a,uint32(P)+24)
a2= *_i32(a,uint32(ae)+4)
h=a0
d=b
i=af
o=a2
x=0
j=a1
goto e
X:a6= *_i32(a,uint32(ah)+4)
a7= *_i32(a,uint32(ai)+4)
h=0
d=b
i=aj
o=a7
x=b
j=a6
goto e
q:g=0
goto c
f:t=0
br= *_i32(a,uint32(q)+16)
bs=Fn19065(m,br)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if uint32(bs-21)<6{g=t
goto c
}
S= *_i32(a,uint32(q)+20)
if S==0{g=t
goto c
}
bu= *_i32(a,uint32(S))
if bu!=16{g=t
goto c
}
T= *_i32(a,uint32(S)+4)
if T==0{g=t
goto c
}
bv= *_i32(a,uint32(T))
if bv<=0{g=t
goto c
}
bw= *_i32(a,uint32(T)+8)
*_i32(a,uint32(f)+12)=bw
D=Fn17054(m,4)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if D==0{g=t
goto c
}
by= *_i32(a,uint32(q)+20)
bz= *_i32(a,uint32(by)+4)
bA= *_i32(a,uint32(bz))
bB=Fn17043(m,f+12,f+8,f+4,f,bA)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB!=32{goto k
}
bD= *_i32(a,uint32(f)+4)
if bD!=16{goto k
}
bE= *_i32(a,uint32(f)+12)
bF= *_i32(a,uint32(f)+8)
bG=Fn17049(m,D,bE,bF)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{goto k
}
g=D
goto c
V:ar=q+20
goto W
k:Fn17052(m,D)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto q
F:at= -1
goto G
H:y=0
Z:E=0
if h==E{F=E
goto l
}
if y<0{F=E
goto l
}
bK= *_i32(a,uint32(h))
if bK<=y{F=E
goto l
}
bL= *_i32(a,uint32(h)+4)
bM= *_i32(a,uint32(bL+y<<2))
F=bM
l:bN=Fn19192(m,c+104,F,p)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN==0{r=d
s=b
goto d
}
au=y+1
if h==0{goto aa
}
bP= *_i32(a,uint32(h))
av=bP
ab:if au<av{y=au
goto Z
}
goto I
aa:av= -1
goto ab
m:r=d
s=aa
goto d
J:bQ=Fn19192(m,c+104,x,p)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ==0{aa=b
goto m
}
goto K
g:Fn18622(m,v)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
Fn18829(m,L,9122206,178)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
k=e
l=d
n=aF
goto b
j:if l1!=0{B=l1
goto h
}
cS= *_i32(a,uint32(l0)+16)
cT=Fn19065(m,cS)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if cT==22{goto ac
}
ad:if d==0{goto r
}
cX= *_i32(a,uint32(d))
if cX<=0{goto r
}
A=Fn17197(m,24127388)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if A==0{aa=w
goto m
}
aJ=0
cZ=Fn17205(m,A,130,aJ,aJ)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
c1= *_i32(a,uint32(d)+8)
c2= *_i32(a,uint32(d))
c3=Fn17210(m,A,c1,c2)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
c5= *_i32(a,uint32(d))
if c3==c5{B=A
goto h
}
Fn17223(m,A)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
r=d
s=w
goto d
L:Fn17928(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn17929(m,9122206,311,8500346)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
aw=0
Fn17930(m,33,524320,aw,aw)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
k=e
l=d
n=b
goto b
M:G=0
goto N
O:b3=Fn19282(m,O,c+16,G,0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3<=0{k=e
l=d
n=b
goto b
}
goto P
Q:ax=H
goto R
S:k=e
l=d
n=H
goto b
o:if j==0{goto ae
}
cs= *_i32(a,uint32(j))
aB=cs
af:if 0<aB{goto ag
}
X=b
ah:Fn18832(m,c+32,U)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
aI= *_i32(a,uint32(c)+104)
if aI==0{goto ai
}
cQ=Fn17220(m,aI,e)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
w=X
goto j
T:V=Fn17099(m,24126376)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
*_i32(a,uint32(o)+4)=V
if V==0{k=e
l=d
n=b
goto b
}
aA=V
goto U
ae:aB= -1
goto af
ag:z=0
aj:I=0
if j==I{u=I
goto n
}
if z<0{u=I
goto n
}
ct= *_i32(a,uint32(j))
if ct<=z{u=I
goto n
}
cu= *_i32(a,uint32(j)+4)
cv= *_i32(a,uint32(cu+z<<2))
u=cv
n:J= *_i32(a,uint32(u)+20)
cw= *_i32(a,uint32(u)+16)
aC=Fn19828(m,cw)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if aC==0{goto s
}
if J==0{goto ak
}
cy= *_i32(a,uint32(J))
aD=cy
al:if J==0{goto am
}
cz= *_i32(a,uint32(J)+4)
aE=cz
an:v=Fn18623(m,aD,aC,aE)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if v==0{goto s
}
aF=0
cB=Fn17948(m,v)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if cB<=0{goto ao
}
W=0
cD=Fn17953(m,v,W,c+108,c+32,U)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD<=0{L=W
goto g
}
cF= *_i32(a,uint32(c)+108)
K=Fn18826(m,cF,9122206,164)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if K==0{L=W
goto g
}
cH=Fn17953(m,v,K,c+108,c+32,U)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if 0<cH{goto ap
}
L=K
goto g
aq:X=aF
goto ah
ap:cJ= *_i32(a,uint32(u)+12)
cK= *_i32(a,uint32(c)+108)
Fn17053(m,cJ,K,cK)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
Fn18622(m,v)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
Fn18829(m,0,9122206,178)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
aG=z+1
if j==0{goto ar
}
cO= *_i32(a,uint32(j))
aH=cO
as:if aG<aH{z=aG
goto aj
}
goto aq
s:k=e
l=d
n=0
goto b
ak:aD=0
goto al
am:aE=0
goto an
ao:L=0
goto g
ar:aH= -1
goto as
ai: *_i32(a,uint32(c)+104)=e
w=X
goto j
h:Z= *_i32(a,uint32(c)+104)
if Z==0{goto at
}
db=Fn17220(m,Z,B)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
aM=Z
au:Fn17052(m,d)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
N=aM
goto i
av:aL=Fn17197(m,24127500)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if aL==0{r=d
s=w
goto d
}
B=aL
goto h
ac:cV=Fn19198(m,l0,2,0)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if cV!=0{goto av
}
goto ad
r:Y=Fn17197(m,24127388)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if Y==0{aa=w
goto m
}
aK=0
c8=Fn17205(m,Y,130,aK,aK)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
B=Y
goto h
at:aM=B
goto au
}
func Fn22759(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var bL,bM,bN,p,ax,ay,N,O,P,Q,az,bO,bP,aA,y,R int32
var S,T,z,d,e,k,b,U,V,aB,A,bQ,aC,bR,bS,aD int32
var B,aE,aF,bT,aG,bU,bV,aH,W,aI,bW,bX,aJ,X,aK,bY int32
var bZ,aL,Y,aM,b0,b1,aN,C,aO,aP,aQ,Z,q,r,aR,b2 int32
var b3,b4,aS,b5,aT,b6,aU,b7,aV,b8,aW,b9,aX,ca,aY,aa int32
var aZ,a0,ab,D,E,l,i,cb,a1,cc,cd,a2,a3,s,a4,w int32
var ac,ce,a5,cf,a6,a7,ad,a8,cg,ch,a9,ae,af,ag,ah,ai int32
var ba,bb,ci,cj,F,aj,ak,al,G,f,g,n,c,am,an,bc int32
var H,ck,bd,be,cl,cm,I,bf,bg,cn,bh,bi,co,ao,bj,cp int32
var bk,ap,bl,cq,bm,aq,bn,cr,bo,J,bp,bq,br,ar,t,u int32
var bs,cs,bt,ct,bu,bv,cu,bw,bx,cv,by,bz,cw,as,bA,bB int32
var at,K,L,o,j,cx,bC,bD,cy,cz,bE,v,bF,x,bG,bH int32
var bI,au,cA,cB,av,bJ,bK,cC,cD,aw,h,cE int32
bL=m.G0
bM=m.G4
if bL-bM<65536{goto j
}
bN=m.G0
m.G0=bN-32
p= *_i32(a,uint32(l5))
if p<0{goto k
}
ax=0
ay=base.B2i32(p!=ax)&base.B2i32(l2!=ax)
if l6!=0{goto l
}
if ay!=0{goto m
}
f=l0
g=l1
n=l2
c=p
f:if(g|l4|f)&3!=0{goto n
}
if uint32(n)<16{K=f
L=g
o=n
j=c
goto g
}
m.T0[l7].(func(*base.Module,int32,int32,int32))(m,l4,l4,l3)
a=m.M
cn=m.ExcPending
if cn!=0{goto b
}
if 15<uint32(c){goto c
}
bh= *_i32(a,uint32(f+c))
bi=l4+c
co= *_i32(a,uint32(bi))
*_i32(a,uint32(g+c))=bh^co
*_i32(a,uint32(bi))=bh
if 11<uint32(c){goto c
}
ao=c+4
bj=ao+l4
cp= *_i32(a,uint32(bj))
bk= *_i32(a,uint32(f+ao))
*_i32(a,uint32(g+ao))=cp^bk
*_i32(a,uint32(bj))=bk
if 7<uint32(c){goto c
}
ap=c|8
bl=ap+l4
cq= *_i32(a,uint32(bl))
bm= *_i32(a,uint32(f+ap))
*_i32(a,uint32(g+ap))=cq^bm
*_i32(a,uint32(bl))=bm
if 3<uint32(c){goto c
}
aq=c+12
bn=l4+aq
cr= *_i32(a,uint32(bn))
bo= *_i32(a,uint32(f+aq))
*_i32(a,uint32(g+aq))=cr^bo
*_i32(a,uint32(bn))=bo
c:J=16
bp=f+J
bq=g+J
br=0
ar=n-J
if uint32(ar)<uint32(J){K=bp
L=bq
o=ar
j=br
goto g
}
t=bp
u=bq
bs=ar
o:m.T0[l7].(func(*base.Module,int32,int32,int32))(m,l4,l4,l3)
a=m.M
cs=m.ExcPending
if cs!=0{goto b
}
bt= *_i32(a,uint32(t))
ct= *_i32(a,uint32(l4))
*_i32(a,uint32(u))=bt^ct
*_i32(a,uint32(l4))=bt
bu=4
bv= *_i32(a,uint32(t+bu))
cu= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(u+bu))=bv^cu
*_i32(a,uint32(l4)+4)=bv
bw=8
bx= *_i32(a,uint32(t+bw))
cv= *_i32(a,uint32(l4)+8)
*_i32(a,uint32(u+bw))=bx^cv
*_i32(a,uint32(l4)+8)=bx
by=12
bz= *_i32(a,uint32(t+by))
cw= *_i32(a,uint32(l4)+12)
*_i32(a,uint32(u+by))=bz^cw
*_i32(a,uint32(l4)+12)=bz
as=16
bA=t+as
bB=u+as
at=bs-as
if 15<uint32(at){t=bA
u=bB
bs=at
goto o
}
K=bA
L=bB
o=at
j=br
g:if o==0{h=j
goto a
}
m.T0[l7].(func(*base.Module,int32,int32,int32))(m,l4,l4,l3)
a=m.M
cx=m.ExcPending
if cx!=0{goto b
}
if o&1!=0{goto p
}
v=j
bF=o
q:if o==1{h=v
goto a
}
x=0
r:bG=x+(L+v)
bH=x+(K+v)
bI=int32(*_u8(a,uint32(bH)))
au=x+(l4+v)
cA=int32(*_u8(a,uint32(au)))
cB=bI^cA
*_u8(a,uint32(bG))=uint8(cB)
*_u8(a,uint32(au))=uint8(bI)
av=1
bJ=int32(*_u8(a,uint32(bH+av)))
bK=au+av
cC=int32(*_u8(a,uint32(bK)))
cD=bJ^cC
*_u8(a,uint32(bG+av))=uint8(cD)
*_u8(a,uint32(bK))=uint8(bJ)
aw=x+2
if bF!=aw{x=aw
goto r
}
h=aw+v
a: *_i32(a,uint32(l5))=h
h:cE=m.G0
m.G0=cE+32
return
j:base.Wasm_trap_unreachable()
for{}
k: *_i32(a,uint32(l5))= -1
goto h
m:af=l0
ag=l1
ah=l2
ai=p
s:ba=int32(*_u8(a,uint32(af)))
bb=l4+ai
ci=int32(*_u8(a,uint32(bb)))
cj=ba^ci
*_u8(a,uint32(ag))=uint8(cj)
*_u8(a,uint32(bb))=uint8(ba)
F=1
aj=ah-F
ak=ag+F
al=af+F
G=(ai+F)&15
if G==0{f=al
g=ak
n=aj
c=G
goto f
}
if ah!=1{af=al
ag=ak
ah=aj
ai=G
goto s
}
f=al
g=ak
n=aj
c=G
goto f
e:if(e|l4|d)&3!=0{goto t
}
if uint32(k)<16{D=d
E=e
l=k
i=b
goto i
}
m.T0[l7].(func(*base.Module,int32,int32,int32))(m,l4,l4,l3)
a=m.M
bT=m.ExcPending
if bT!=0{goto b
}
if 15<uint32(b){goto d
}
aG=l4+b
bU= *_i32(a,uint32(aG))
bV= *_i32(a,uint32(d+b))
aH=bU^bV
*_i32(a,uint32(aG))=aH
*_i32(a,uint32(e+b))=aH
if 11<uint32(b){goto d
}
W=b+4
aI=l4+W
bW= *_i32(a,uint32(aI))
bX= *_i32(a,uint32(d+W))
aJ=bW^bX
*_i32(a,uint32(aI))=aJ
*_i32(a,uint32(e+W))=aJ
if 7<uint32(b){goto d
}
X=b|8
aK=l4+X
bY= *_i32(a,uint32(aK))
bZ= *_i32(a,uint32(d+X))
aL=bY^bZ
*_i32(a,uint32(aK))=aL
*_i32(a,uint32(e+X))=aL
if 3<uint32(b){goto d
}
Y=b+12
aM=l4+Y
b0= *_i32(a,uint32(aM))
b1= *_i32(a,uint32(d+Y))
aN=b0^b1
*_i32(a,uint32(aM))=aN
*_i32(a,uint32(e+Y))=aN
d:C=16
aO=d+C
aP=e+C
aQ=0
Z=k-C
if uint32(Z)<uint32(C){D=aO
E=aP
l=Z
i=aQ
goto i
}
q=aO
r=aP
aR=Z
u:m.T0[l7].(func(*base.Module,int32,int32,int32))(m,l4,l4,l3)
a=m.M
b2=m.ExcPending
if b2!=0{goto b
}
b3= *_i32(a,uint32(l4))
b4= *_i32(a,uint32(q))
aS=b3^b4
*_i32(a,uint32(l4))=aS
*_i32(a,uint32(r))=aS
b5= *_i32(a,uint32(l4)+4)
aT=4
b6= *_i32(a,uint32(q+aT))
aU=b5^b6
*_i32(a,uint32(l4)+4)=aU
*_i32(a,uint32(r+aT))=aU
b7= *_i32(a,uint32(l4)+8)
aV=8
b8= *_i32(a,uint32(q+aV))
aW=b7^b8
*_i32(a,uint32(l4)+8)=aW
*_i32(a,uint32(r+aV))=aW
b9= *_i32(a,uint32(l4)+12)
aX=12
ca= *_i32(a,uint32(q+aX))
aY=b9^ca
*_i32(a,uint32(l4)+12)=aY
*_i32(a,uint32(r+aX))=aY
aa=16
aZ=q+aa
a0=r+aa
ab=aR-aa
if 15<uint32(ab){q=aZ
r=a0
aR=ab
goto u
}
D=aZ
E=a0
l=ab
i=aQ
i:if l==0{h=i
goto a
}
m.T0[l7].(func(*base.Module,int32,int32,int32))(m,l4,l4,l3)
a=m.M
cb=m.ExcPending
if cb!=0{goto b
}
if l&1!=0{goto v
}
s=i
a4=l
w:if l==1{h=s
goto a
}
w=0
x:ac=w+(l4+s)
ce=int32(*_u8(a,uint32(ac)))
a5=w+(D+s)
cf=int32(*_u8(a,uint32(a5)))
a6=ce^cf
*_u8(a,uint32(ac))=uint8(a6)
a7=w+(E+s)
*_u8(a,uint32(a7))=uint8(a6)
ad=1
a8=ac+ad
cg=int32(*_u8(a,uint32(a8)))
ch=int32(*_u8(a,uint32(a5+ad)))
a9=cg^ch
*_u8(a,uint32(a8))=uint8(a9)
*_u8(a,uint32(a7+ad))=uint8(a9)
ae=w+2
if a4!=ae{w=ae
goto x
}
*_i32(a,uint32(l5))=ae+s
goto h
y:N=l0
O=l1
P=l2
Q=p
z:az=l4+Q
bO=int32(*_u8(a,uint32(az)))
bP=int32(*_u8(a,uint32(N)))
aA=bO^bP
*_u8(a,uint32(az))=uint8(aA)
*_u8(a,uint32(O))=uint8(aA)
y=1
R=P-y
S=O+y
T=N+y
z=(Q+y)&15
if z==0{d=T
e=S
k=R
b=z
goto e
}
if P!=1{N=T
O=S
P=R
Q=z
goto z
}
d=T
e=S
k=R
b=z
goto e
l:if ay!=0{goto y
}
d=l0
e=l1
k=l2
b=p
goto e
t:if k==0{h=b
goto a
}
U=d
V=e
aB=k
A=b
A:if A==0{goto B
}
C:aC=l4+A
bR=int32(*_u8(a,uint32(aC)))
bS=int32(*_u8(a,uint32(U)))
aD=bR^bS
*_u8(a,uint32(aC))=uint8(aD)
*_u8(a,uint32(V))=uint8(aD)
B=1
aE=(A+B)&15
aF=aB-B
if aF!=0{U=U+B
V=V+B
aB=aF
A=aE
goto A
}
h=aE
goto a
B:m.T0[l7].(func(*base.Module,int32,int32,int32))(m,l4,l4,l3)
a=m.M
bQ=m.ExcPending
if bQ==0{goto C
}
b:return
v:a1=l4+i
cc=int32(*_u8(a,uint32(a1)))
cd=int32(*_u8(a,uint32(D+i)))
a2=cc^cd
*_u8(a,uint32(a1))=uint8(a2)
*_u8(a,uint32(E+i))=uint8(a2)
a3=1
s=i+a3
a4=l-a3
goto w
n:if n==0{h=c
goto a
}
am=f
an=g
bc=n
H=c
D:if H==0{goto E
}
F:bd=int32(*_u8(a,uint32(am)))
be=l4+H
cl=int32(*_u8(a,uint32(be)))
cm=bd^cl
*_u8(a,uint32(an))=uint8(cm)
*_u8(a,uint32(be))=uint8(bd)
I=1
bf=(H+I)&15
bg=bc-I
if bg!=0{am=am+I
an=an+I
bc=bg
H=bf
goto D
}
h=bf
goto a
E:m.T0[l7].(func(*base.Module,int32,int32,int32))(m,l4,l4,l3)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
goto F
p:bC=int32(*_u8(a,uint32(K+j)))
bD=l4+j
cy=int32(*_u8(a,uint32(bD)))
cz=bC^cy
*_u8(a,uint32(L+j))=uint8(cz)
*_u8(a,uint32(bD))=uint8(bC)
bE=1
v=j+bE
bF=o-bE
goto q
}
func Fn23095(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var I,ay,az,aA,J,K,v,L,N,O,n,o,aB,aC,P,Q int32
var R,S,T,U,V,p,aD,aE,w,x,y,W,aF,aG,X,Y int32
var d,q,h,z,aH,aI,aJ,r,aK,aL,aM,aN,aO,aP,aQ,aR int32
var aS,aT,aU,aV,aW,Z,aa,A,aX,aY,aZ,a0,a1,a2,a3,a4 int32
var a5,a6,ab,s,ac,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh int32
var bi,ad,bj,bk,bl,t,bm,bn,bo,bp,bq,B,br,bs,bt,C int32
var bu,bv,ae,bw,b,bx,i,af,D,ag,by,j,bz,ah,bA,E int32
var bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,ai,bM,aj,ak,al int32
var am,c,k,an,bN,bO,f,ao,l,F,ap,aq,bP,bQ,bR,g int32
var ar,u,G,as,H,at,e,bS int32
var au,av,aw,ax int64
_,_,_,_,_,_,_,_,_=aQ,aS,a1,a3,bb,bd,bs,bF,bH
I=0
ay=m.G0
az=m.G4
if ay-az<65536{goto j
}
aA=m.G0
m.G0=aA-32
J=int32(*_u8(a,uint32(l1)))
if J==0{goto k
}
K=J
v=l1+1
L=I
l:N=(L+K&223)* -1640531535
O=int32(*_u8(a,uint32(v)))
if O!=0{K=O
v=v+1
L=N
goto l
}
n=N
m:o= *_i32(a,uint32(l0)+12)
if o!=0{goto n
}
Q=l0+4
R=l0+8
o:S=28167332
T= *_i32(a,uint32(Q))
if T==0{d=S
goto d
}
U=R
V=T
p:p= *_i32(a,uint32(U))
aD= *_i32(a,uint32(p)+16)
if n!=aD{goto h
}
aE= *_i32(a,uint32(p)+12)
w=aE
x=l1
q:y=int32(*_u8(a,uint32(w)))
W=int32(*_u8(a,uint32(x)))
if y==W{goto r
}
aF=int32(*_u8(a,uint32(y)+uint32(_consts[230])))
aG=int32(*_u8(a,uint32(W)+uint32(_consts[230])))
if aF!=aG{goto h
}
s:X=1
w=w+X
x=x+X
goto q
j:base.Wasm_trap_unreachable()
for{}
b:bS=m.G0
m.G0=bS+32
return e
k:n=I
goto m
n:aB= *_i32(a,uint32(l0))
aC=base.I32_rem_u_s(n,aB)
P=o+aC<<3
Q=P
R=P+4
goto o
d:q= *_i32(a,uint32(d)+8)
if q!=0{goto t
}
if l2!=0{goto u
}
v:as=0
w:e=as
goto b
x:d=S
goto d
h:Y=V-1
if Y!=0{U=p
V=Y
goto p
}
goto x
r:if y!=0{goto s
}
d=p
goto d
e:H= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b))=H
if H!=0{goto y
}
z: *_i32(a,uint32(l0)+8)=b
at=0
*_i32(a,uint32(b)+4)=at
e=at
goto b
t:if l2!=0{*_i32(a,uint32(d)+12)=l1
*_i32(a,uint32(d)+8)=l2
e=q
goto b
}
h= *_i32(a,uint32(d))
z= *_i32(a,uint32(d)+4)
if z!=0{goto A
}
*_i32(a,uint32(l0)+8)=h
B:if h!=0{goto C
}
D:if o!=0{goto E
}
F:aM= *(*int32)(unsafe.Add(a,_consts[231]))
if aM!=0{goto G
}
H:aU= *(*int32)(unsafe.Add(a,_consts[232]))
m.T0[aU].(func(*base.Module,int32))(m,d)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(l0)+4)
Z=aW-1
*_i32(a,uint32(l0)+4)=Z
if Z!=0{as=q
goto w
}
aa= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=0
A= *_i32(a,uint32(l0)+12)
if A!=0{goto I
}
J:ab=0
*_i32(a,uint32(l0))=ab
*_i32(a,uint32(l0)+12)=ab
if aa!=0{goto K
}
L: *_i32(a,uint32(l0)+4)=0
e=q
goto b
A: *_i32(a,uint32(z))=h
goto B
C: *_i32(a,uint32(h)+4)=z
goto D
E:aH= *_i32(a,uint32(d)+16)
aI= *_i32(a,uint32(l0))
aJ=base.I32_rem_u_s(aH,aI)
r=o+aJ<<3
aK= *_i32(a,uint32(r)+4)
if d==aK{goto M
}
N:aL= *_i32(a,uint32(r))
*_i32(a,uint32(r))=aL-1
goto F
M: *_i32(a,uint32(r)+4)=h
goto N
G:aN= *(*int32)(unsafe.Add(a,_consts[233]))
aO=m.T0[aN].(func(*base.Module,int32)int32)(m,d)
a=m.M
aP=m.ExcPending
if aP==0{aQ=28166848
aR= *(*int32)(unsafe.Add(a,_consts[234]))
*(*int32)(unsafe.Add(a,_consts[234]))=aR-aO
aS=28166884
aT= *(*int32)(unsafe.Add(a,_consts[235]))
*(*int32)(unsafe.Add(a,_consts[235]))=aT-1
goto H
}
a:return 0
I:aX= *(*int32)(unsafe.Add(a,_consts[231]))
if aX!=0{goto O
}
P:a5= *(*int32)(unsafe.Add(a,_consts[232]))
m.T0[a5].(func(*base.Module,int32))(m,A)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto J
O:aY= *(*int32)(unsafe.Add(a,_consts[233]))
aZ=m.T0[aY].(func(*base.Module,int32)int32)(m,A)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=28166848
a2= *(*int32)(unsafe.Add(a,_consts[234]))
*(*int32)(unsafe.Add(a,_consts[234]))=a2-aZ
a3=28166884
a4= *(*int32)(unsafe.Add(a,_consts[235]))
*(*int32)(unsafe.Add(a,_consts[235]))=a4-1
goto P
K:s=aa
Q:ac= *_i32(a,uint32(s))
a7= *(*int32)(unsafe.Add(a,_consts[231]))
if a7!=0{goto R
}
S:bf= *(*int32)(unsafe.Add(a,_consts[232]))
m.T0[bf].(func(*base.Module,int32))(m,s)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if ac!=0{s=ac
goto Q
}
goto L
R:a8= *(*int32)(unsafe.Add(a,_consts[233]))
a9=m.T0[a8].(func(*base.Module,int32)int32)(m,s)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=28166848
bc= *(*int32)(unsafe.Add(a,_consts[234]))
*(*int32)(unsafe.Add(a,_consts[234]))=bc-a9
bd=28166884
be= *(*int32)(unsafe.Add(a,_consts[235]))
*(*int32)(unsafe.Add(a,_consts[235]))=be-1
goto S
u:bh= *(*int32)(unsafe.Add(a,_consts[231]))
if bh!=0{goto T
}
bv= *(*int32)(unsafe.Add(a,_consts[236]))
ae=m.T0[bv].(func(*base.Module,int32)int32)(m,20)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if ae!=0{b=ae
goto f
}
e=l2
goto b
f: *_i32(a,uint32(b)+16)=n
*_i32(a,uint32(b)+12)=l1
*_i32(a,uint32(b)+8)=l2
bx= *_i32(a,uint32(l0)+4)
i=bx+1
*_i32(a,uint32(l0)+4)=i
if uint32(i)<5{goto c
}
af= *_i32(a,uint32(l0))
if uint32(i)<=uint32(af<<1){goto c
}
if 1024<uint32(i*24){goto U
}
D=i*3
V:if D==af{goto c
}
ag= *(*int32)(unsafe.Add(a,_consts[237]))
if ag!=0{goto W
}
X:j=Fn22859(m,base.I64_extend_i32_u(D<<3))
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
ah= *(*int32)(unsafe.Add(a,_consts[238]))
if ah!=0{goto Y
}
Z:if j==0{goto c
}
E= *_i32(a,uint32(l0)+12)
if E!=0{goto aa
}
ab: *_i32(a,uint32(l0)+12)=j
bL= *(*int32)(unsafe.Add(a,_consts[233]))
ai=m.T0[bL].(func(*base.Module,int32)int32)(m,j)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
aj=int32(uint32(ai)>>3)
*_i32(a,uint32(l0))=aj
ak=ai& -8
if ak!=0{goto ac
}
ad:al= *_i32(a,uint32(l0)+8)
am=0
*_i32(a,uint32(l0)+8)=am
if al==am{goto c
}
c=al
k=0
ae:an= *_i32(a,uint32(c))
bN= *_i32(a,uint32(c)+16)
bO=base.I32_rem_u_s(bN,aj)
f=j+bO<<3
ao= *_i32(a,uint32(f))
if ao==0{goto af
}
l= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=c
*_i32(a,uint32(f))=ao+1
if l==0{goto i
}
*_i32(a,uint32(c))=l
F= *_i32(a,uint32(l)+4)
*_i32(a,uint32(c)+4)=F
if F!=0{goto ag
}
*_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(l)+4)=c
ah:ap=c
ai:if an!=0{c=an
k=ap
goto ae
}
c:aq= *_i32(a,uint32(l0)+12)
if aq==0{goto e
}
bP= *_i32(a,uint32(b)+16)
bQ= *_i32(a,uint32(l0))
bR=base.I32_rem_u_s(bP,bQ)
g=aq+bR<<3
ar= *_i32(a,uint32(g))
if ar==0{goto aj
}
u= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=b
*_i32(a,uint32(g))=ar+1
if u==0{goto e
}
*_i32(a,uint32(b))=u
G= *_i32(a,uint32(u)+4)
*_i32(a,uint32(b)+4)=G
if G!=0{goto ak
}
*_i32(a,uint32(l0)+8)=b
al: *_i32(a,uint32(u)+4)=b
goto v
T:bi= *(*int32)(unsafe.Add(a,_consts[239]))
ad=m.T0[bi].(func(*base.Module,int32)int32)(m,20)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *(*int32)(unsafe.Add(a,_consts[240]))
if uint32(bk)<=19{goto am
}
an:au= *(*int64)(unsafe.Add(a,_consts[241]))
if au<=0{goto g
}
av=base.I64_extend_i32_s(ad)
aw=int64(*(*uint32)(unsafe.Add(a,_consts[234])))
if au-av<=aw{goto ao
}
*(*int32)(unsafe.Add(a,_consts[242]))=0
g:bl= *(*int32)(unsafe.Add(a,_consts[236]))
t=m.T0[bl].(func(*base.Module,int32)int32)(m,ad)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if t==0{goto ap
}
bn= *(*int32)(unsafe.Add(a,_consts[233]))
bo=m.T0[bn].(func(*base.Module,int32)int32)(m,t)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *(*int32)(unsafe.Add(a,_consts[234]))
B=bo+bq
*(*int32)(unsafe.Add(a,_consts[234]))=B
br= *(*int32)(unsafe.Add(a,_consts[243]))
if uint32(br)<uint32(B){goto aq
}
ar:bs=28166884
bt= *(*int32)(unsafe.Add(a,_consts[235]))
C=bt+1
*(*int32)(unsafe.Add(a,_consts[235]))=C
bu= *(*int32)(unsafe.Add(a,_consts[244]))
if uint32(C)<=uint32(bu){b=t
goto f
}
*(*int32)(unsafe.Add(a,_consts[244]))=C
b=t
goto f
am: *(*int32)(unsafe.Add(a,_consts[240]))=20
goto an
ao: *(*int32)(unsafe.Add(a,_consts[242]))=1
ax= *(*int64)(unsafe.Add(a,_consts[245]))
if ax==0{goto g
}
if aw<ax-av{goto g
}
e=l2
goto b
ap:e=l2
goto b
aq: *(*int32)(unsafe.Add(a,_consts[243]))=B
goto ar
U:D=128
goto V
W:m.T0[ag].(func(*base.Module))(m)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto X
Y:m.T0[ah].(func(*base.Module))(m)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto Z
aa:bB= *(*int32)(unsafe.Add(a,_consts[231]))
if bB!=0{goto as
}
at:bJ= *(*int32)(unsafe.Add(a,_consts[232]))
m.T0[bJ].(func(*base.Module,int32))(m,E)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto ab
as:bC= *(*int32)(unsafe.Add(a,_consts[233]))
bD=m.T0[bC].(func(*base.Module,int32)int32)(m,E)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=28166848
bG= *(*int32)(unsafe.Add(a,_consts[234]))
*(*int32)(unsafe.Add(a,_consts[234]))=bG-bD
bH=28166884
bI= *(*int32)(unsafe.Add(a,_consts[235]))
*(*int32)(unsafe.Add(a,_consts[235]))=bI-1
goto at
ac:base.MemoryFill(m,j,int32(0),ak)
goto ad
i: *_i32(a,uint32(c))=k
if k!=0{goto au
}
av: *_i32(a,uint32(l0)+8)=c
*_i32(a,uint32(c)+4)=0
goto ah
af: *_i32(a,uint32(f)+4)=c
*_i32(a,uint32(f))=1
goto i
ag: *_i32(a,uint32(F))=c
*_i32(a,uint32(l)+4)=c
ap=k
goto ai
au: *_i32(a,uint32(k)+4)=c
goto av
aj: *_i32(a,uint32(g)+4)=b
*_i32(a,uint32(g))=1
goto e
ak: *_i32(a,uint32(G))=b
goto al
y: *_i32(a,uint32(H)+4)=b
goto z
}
func Fn23469(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bd,o,b,be,bf,ab,bg,ac,bh,bi,ad,ae,bj,B,af,C int32
var D,bk,bl,bm,ag,bn,ah,bo,bp,bq,br,bs,bt,E,bu,ai int32
var bv,bw,aj,bx,by,bz,ak,bA,bB,al,bC,bD,bE,bF,bG,p int32
var d,am,q,c,bH,an,F,bI,r,s,t,ao,ap,bJ,aq,ar int32
var as,bK,at,au,bL,l,av,aw,u,bM,G,H,I,ax,bN,bO int32
var ay,v,J,az,bP,bQ,aA,aB,K,aC,aD,aE,L,aF,bR,bS int32
var aG,aH,aI,aJ,aK,aL,aM,w,bT,bU,N,O,P,aN,bV,bW int32
var aO,aP,Q,aQ,aR,n,aS,aT,bX,bY,R,aU,aV,bZ,e,aW int32
var f,aX,S,b0,b1,b2,T,b3,b4,b5,b6,b7,aY,b8,b9,ca int32
var cb,cc,aZ,cd,g,U,ce,a0,cf,cg,ch,x,y,ci,a1,cj int32
var ck,V,a2,a3,cl,h,a4,i,a5,W,cm,cn,co,X,cp,cq int32
var cr,cs,ct,a6,cu,cv,cw,cx,cy,a7,cz,j,Y,cA,a8,cB int32
var cC,cD,z,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ int32
var cR,cS,cT,cU,cV,a9,cW,cX,cY,cZ,c0,ba,c1,k,Z,c2 int32
var aa,c3,c4,c5,A,c6,bb,c7 int32
var bc int64
_,_,_,_,_,_,_=b0,cf,cm,cB,cP,cR,c3
bd=m.G0
o=bd-16
m.G0=o
b= *_i32(a,uint32(l0))
be=int32(*_u8(a,uint32(b)+181))
if be!=0{goto h
}
bf= *_i32(a,uint32(b)+16)
ab= *_i32(a,uint32(bf)+12)
bg=int32(*_u8(a,uint32(ab)+77))
*_u8(a,uint32(b)+84)=uint8(bg)
ac=l0+4
bh= *_i32(a,uint32(b)+24)
bi=int32(*_u8(a,uint32(ab)+78))
if bi&1==0{goto s
}
t:B= *_i32(a,uint32(b)+20)
if 2<=B{goto u
}
v:if bh&1==0{goto w
}
x:bp=int32(*_u8(a,uint32(b)+95))
if bp==0{goto h
}
bq= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=bq|16
h:if l1==0{goto y
}
bw= *_i32(a,uint32(l2)+4)
if bw!=0{goto i
}
aj=Fn23481(m,b,l1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if 0<=aj{goto z
}
bz= *_i32(a,uint32(l2)+4)
if bz!=0{goto i
}
p=l1
d=0
j:am= *_i32(a,uint32(p))
if am==0{goto b
}
q= *_i32(a,uint32(p)+4)
c=Fn22872(m,b,base.I64_extend_i32_u(q)+1)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if c==0{goto b
}
if q!=0{goto A
}
B:an=0
*_u8(a,uint32(c+q))=uint8(an)
F=int32(*_u8(a,uint32(c)))
bI=int32(*_i8(a,uint32(F)+uint32(_consts[246])))
if bI<an{goto C
}
D:at=0
au= *_i32(a,uint32(b)+20)
if at<au{goto E
}
F:n=0
G:if n!=0{goto H
}
y=Fn23040(m,l0,0,c,d)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if y==0{goto c
}
a1= *_i32(a,uint32(y)+60)
if a1==0{goto I
}
cj= *_i32(a,uint32(l0))
ck= *_i32(a,uint32(cj)+16)
V=ck+12
a2= -1
J:a3=a2+1
cl= *_i32(a,uint32(V))
if cl!=a1{V=V+16
a2=a3
goto J
}
h=a3
K:a4= *_i32(a,uint32(l0)+120)
if a4!=0{goto L
}
i=l0
M:a5= *_i32(a,uint32(i)+92)
W=int32(1)<<(uint(h)%32)
if a5&W!=0{goto k
}
*_i32(a,uint32(i)+92)=int32(int64(W)|int64(a5))
if h!=1{goto k
}
cm=Fn22931(m,i)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
k:co= *_i32(a,uint32(i)+88)
*_i32(a,uint32(i)+88)=int32(int64(co)|int64(W))
X= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=X+3
cp= *_i32(a,uint32(y))
Fn23626(m,l0,h,X,cp,8800398)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr= *_i32(a,uint32(l0)+48)
cs= *_i32(a,uint32(l0)+44)
Fn23627(m,l0,y,0,X,cr+1,cs)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
a6= *_i32(a,uint32(l0)+8)
if a6==0{goto N
}
j=a6
O:Y= *_i32(a,uint32(j)+108)
cA= *_i32(a,uint32(j)+112)
if cA<=Y{goto P
}
*_i32(a,uint32(j)+108)=Y+1
cD= *_i32(a,uint32(j)+104)
z=cD+Y*20
*_i32(a,uint32(z)+16)=0
*_i64(a,uint32(z)+8)=0
*_i32(a,uint32(z)+4)=h
*_i32(a,uint32(z))=152
c:cE= *_i32(a,uint32(b)+356)
if uint32(cE)<=uint32(c){goto l
}
cF= *_i32(a,uint32(b)+348)
if uint32(cF)<=uint32(c){goto Q
}
cH= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(cH){goto l
}
cI= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c))=cI
*_i32(a,uint32(b)+336)=c
b:cV=int32(*_u8(a,uint32(b)+96))
if cV!=0{goto d
}
a9= *_i32(a,uint32(l0)+8)
if a9==0{goto R
}
k=a9
S:Z= *_i32(a,uint32(k)+108)
c2= *_i32(a,uint32(k)+112)
if c2<=Z{goto T
}
*_i32(a,uint32(k)+108)=Z+1
c5= *_i32(a,uint32(k)+104)
A=c5+Z*20
bc=0
*_i64(a,uint32(A)+1)=bc
c6=168
*_u8(a,uint32(A))=uint8(c6)
*_i64(a,uint32(A)+9)=bc
*_i32(a,uint32(A)+16)=0
d:m.G0=o+16
return
m: *_i32(a,uint32(l0)+12)=bb
c7= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=c7+1
goto d
s:ad=0
ae=Fn23049(m,b,ad,ac,ad)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if ae!=0{bb=ae
goto m
}
goto t
a:return
u:af=4
C=B<<(uint(af)%32)-af
D=B+1
U:bk= *_i32(a,uint32(b)+16)
bl= *_i32(a,uint32(bk+C))
bm=int32(*_u8(a,uint32(bl)+78))
if bm&1==0{goto V
}
W:ah=D-1
if 2<uint32(ah){C=C-16
D=ah
goto U
}
goto v
V:ag=Fn23049(m,b,D-2,ac,0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if ag!=0{bb=ag
goto m
}
goto W
w:bo= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=bo& -2
goto x
y:br= *_i32(a,uint32(b)+20)
if br<=0{goto b
}
Fn23625(m,l0,0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt= *_i32(a,uint32(b)+20)
if bt<3{goto b
}
E=2
X:Fn23625(m,l0,E)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
ai=E+1
bv= *_i32(a,uint32(b)+20)
if ai<bv{E=ai
goto X
}
goto b
i:ak= *_i32(a,uint32(l0))
bA=int32(*_u8(a,uint32(ak)+181))
if bA!=0{goto Y
}
al=Fn23481(m,ak,l1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if al<0{goto Z
}
bE= *_i32(a,uint32(l2)+4)
if bE==0{goto aa
}
bF= *_i32(a,uint32(b)+16)
bG= *_i32(a,uint32(bF+al<<4))
p=l2
d=bG
goto j
z:Fn23625(m,l0,aj)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto b
Y:Fn22913(m,l0,8907397,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto b
Z: *_i32(a,uint32(o))=l1
Fn22913(m,l0,9198220,o)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto b
aa:p=l2
d=0
goto j
A:base.MemoryCopy(m,c,am,q)
goto B
C:if F==91{goto ab
}
r=F
ac:s=1
t=c
ad:ao=int32(*_u8(a,uint32(c+s)))
if r==ao{goto ae
}
aq=ao
ar=s
af: *_u8(a,uint32(t))=uint8(aq)
as=1
s=ar+as
t=t+as
goto ad
ab:r=93
goto ac
ag:bK=0
*_u8(a,uint32(t))=uint8(bK)
goto D
ae:ap=s+1
bJ=int32(*_u8(a,uint32(c+ap)))
if r!=bJ{goto ag
}
aq=r
ar=ap
goto af
E:bL= *_i32(a,uint32(b)+16)
l=at
ah:av=base.B2i32(uint32(l)<2)
aw=bL+(l^av)<<4
u= *_i32(a,uint32(aw)+12)
if d==0{goto e
}
bM= *_i32(a,uint32(aw))
G=bM
H=d
ai:I=int32(*_u8(a,uint32(G)))
ax=int32(*_u8(a,uint32(H)))
if I==ax{goto aj
}
bN=int32(*_u8(a,uint32(I)+uint32(_consts[230])))
bO=int32(*_u8(a,uint32(ax)+uint32(_consts[230])))
if bN!=bO{goto ak
}
al:ay=1
G=G+ay
H=H+ay
goto ai
f:aR=l+1
if aR!=au{l=aR
goto ah
}
goto F
e:aA=int32(*_u8(a,uint32(c)))
if aA==0{goto am
}
aB=aA
K=c+1
aC=0
an:aD=(aC+aB&223)* -1640531535
aE=int32(*_u8(a,uint32(K)))
if aE!=0{aB=aE
K=K+1
aC=aD
goto an
}
L=aD
ao:aF= *_i32(a,uint32(u)+36)
if aF!=0{goto ap
}
aH=u+28
aI=u+32
aq:aJ=28167332
aK= *_i32(a,uint32(aH))
if aK==0{Q=aJ
goto g
}
aL=aI
aM=aK
ar:w= *_i32(a,uint32(aL))
bT= *_i32(a,uint32(w)+16)
if L!=bT{goto n
}
bU= *_i32(a,uint32(w)+12)
N=bU
O=c
as:P=int32(*_u8(a,uint32(N)))
aN=int32(*_u8(a,uint32(O)))
if P==aN{goto at
}
bV=int32(*_u8(a,uint32(P)+uint32(_consts[230])))
bW=int32(*_u8(a,uint32(aN)+uint32(_consts[230])))
if bV!=bW{goto n
}
au:aO=1
N=N+aO
O=O+aO
goto as
ak:if av!=l{goto f
}
v=0
av:J=int32(*_u8(a,uint32(v)+uint32(_consts[247])))
az=int32(*_u8(a,uint32(v+d)))
if J==az{goto aw
}
bP=int32(*_u8(a,uint32(J)+uint32(_consts[230])))
bQ=int32(*_u8(a,uint32(az)+uint32(_consts[230])))
if bP!=bQ{goto f
}
ax:v=v+1
goto av
aj:if I!=0{goto al
}
goto e
aw:if J!=0{goto ax
}
goto e
am:L=0
goto ao
ap:bR= *_i32(a,uint32(u)+24)
bS=base.I32_rem_u_s(L,bR)
aG=aF+bS<<3
aH=aG
aI=aG+4
goto aq
g:aQ= *_i32(a,uint32(Q)+8)
if aQ!=0{n=aQ
goto G
}
goto f
ay:Q=aJ
goto g
n:aP=aM-1
if aP!=0{aL=w
aM=aP
goto ar
}
goto ay
at:if P!=0{goto au
}
Q=w
goto g
H:aS= *_i32(a,uint32(n)+12)
aT= *_i32(a,uint32(aS)+60)
if aT==0{goto az
}
bX= *_i32(a,uint32(l0))
bY= *_i32(a,uint32(bX)+16)
R=bY+12
aU= -1
aA:aV=aU+1
bZ= *_i32(a,uint32(R))
if bZ!=aT{R=R+16
aU=aV
goto aA
}
e=aV
aB:aW= *_i32(a,uint32(l0)+120)
if aW!=0{goto aC
}
f=l0
aD:aX= *_i32(a,uint32(f)+92)
S=int32(1)<<(uint(e)%32)
if aX&S!=0{goto o
}
*_i32(a,uint32(f)+92)=int32(int64(S)|int64(aX))
if e!=1{goto o
}
b0=Fn22931(m,f)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
o:b2= *_i32(a,uint32(f)+88)
*_i32(a,uint32(f)+88)=int32(int64(b2)|int64(S))
T= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=T+3
b3= *_i32(a,uint32(n))
Fn23626(m,l0,e,T,b3,8431001)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5= *_i32(a,uint32(l0)+48)
b6= *_i32(a,uint32(l0)+44)
Fn23627(m,l0,aS,n,T,b5+1,b6)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
aY= *_i32(a,uint32(l0)+8)
if aY==0{goto aE
}
g=aY
aF:U= *_i32(a,uint32(g)+108)
ce= *_i32(a,uint32(g)+112)
if ce<=U{goto aG
}
*_i32(a,uint32(g)+108)=U+1
ch= *_i32(a,uint32(g)+104)
x=ch+U*20
*_i32(a,uint32(x)+16)=0
*_i64(a,uint32(x)+8)=0
*_i32(a,uint32(x)+4)=e
*_i32(a,uint32(x))=152
goto c
az:e= -32768
goto aB
aC:f=aW
goto aD
aE:b8= *_i32(a,uint32(l0)+120)
if b8!=0{goto p
}
b9= *_i32(a,uint32(l0))
ca=int32(*_u8(a,uint32(b9)+80))
if ca&8!=0{goto p
}
cb=int32(*_u16(a,uint32(l0)+27))
cc=cb|128
*_u16(a,uint32(l0)+27)=uint16(cc)
p:aZ=Fn23043(m,l0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if aZ==0{goto c
}
g=aZ
goto aF
aG:a0=0
cf=Fn23055(m,g,152,e,a0,a0)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
goto c
I:h= -32768
goto K
L:i=a4
goto M
N:cu= *_i32(a,uint32(l0)+120)
if cu!=0{goto q
}
cv= *_i32(a,uint32(l0))
cw=int32(*_u8(a,uint32(cv)+80))
if cw&8!=0{goto q
}
cx=int32(*_u16(a,uint32(l0)+27))
cy=cx|128
*_u16(a,uint32(l0)+27)=uint16(cy)
q:a7=Fn23043(m,l0)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if a7==0{goto c
}
j=a7
goto O
P:a8=0
cB=Fn23055(m,j,152,h,a8,a8)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto c
l:cJ= *_i32(a,uint32(b)+528)
if cJ!=0{goto aH
}
cL= *(*int32)(unsafe.Add(a,_consts[231]))
if cL!=0{goto aI
}
aJ:cT= *(*int32)(unsafe.Add(a,_consts[232]))
m.T0[cT].(func(*base.Module,int32))(m,c)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
goto b
Q:cG= *_i32(a,uint32(b)+344)
*_i32(a,uint32(c))=cG
*_i32(a,uint32(b)+344)=c
goto b
aH:Fn22852(m,b,c)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto b
aI:cM= *(*int32)(unsafe.Add(a,_consts[233]))
cN=m.T0[cM].(func(*base.Module,int32)int32)(m,c)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP=28166848
cQ= *(*int32)(unsafe.Add(a,_consts[234]))
*(*int32)(unsafe.Add(a,_consts[234]))=cQ-cN
cR=28166884
cS= *(*int32)(unsafe.Add(a,_consts[235]))
*(*int32)(unsafe.Add(a,_consts[235]))=cS-1
goto aJ
R:cW= *_i32(a,uint32(l0)+120)
if cW!=0{goto r
}
cX= *_i32(a,uint32(l0))
cY=int32(*_u8(a,uint32(cX)+80))
if cY&8!=0{goto r
}
cZ=int32(*_u16(a,uint32(l0)+27))
c0=cZ|128
*_u16(a,uint32(l0)+27)=uint16(c0)
r:ba=Fn23043(m,l0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if ba==0{goto d
}
k=ba
goto S
T:aa=0
c3=Fn23055(m,k,168,aa,aa,aa)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
goto d
goto d
}
func Fn23619(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var az,aA,aB,c,b,q,e,aC,aD,aE,r,aF,s,aG,t,J int32
var K,L,N,u,v,aH,aI,O,aJ,aK,aL,aM,P,Q,R,S int32
var aN,w,aO,aP,aQ,aR,aS,aT,aU,T,x,U,V,f,aV,aW int32
var W,y,X,z,aX,A,Y,aY,aZ,Z,a0,a1,aa,g,ab,h int32
var ac,a2,ad,ae,a3,af,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd int32
var be,bf,k,ag,ah,bg,bh,bi,bj,bk,bl,bm,ai,bn,bo,bp int32
var bq,aj,br,B,bs,bt,bu,bv,bw,bx,ak,i,by,bz,bA,bB int32
var C,bC,bD,bE,bF,d,l,bG,al,D,am,bH,E,bI,an,bJ int32
var bK,bL,n,ao,ap,aq,o,bM,bN,bO,bP,bQ,ar,as,F,bR int32
var at,bS,bT,bU,p,au,av,aw,bV,G,bW,bX,bY,bZ,j,ax int32
var H,b0,ay,I,b1 int32
_,_,_,_=bD,bJ,bS,bX
az=m.G0
aA=m.G4
if az-aA<65536{goto k
}
aB=m.G0
c=aB-16
m.G0=c
b= *_i32(a,uint32(l0)+8)
q=0
*_i32(a,uint32(c)+12)=q
*_i32(a,uint32(c)+8)=q
if l1==q{goto c
}
if b==0{goto c
}
e=int32(*_u8(a,uint32(l1)))
switch e-19{case 0:goto l
default:ar=l3
case 24,25:goto m
case 26,27:goto n
case 30:goto o
case 31:goto p
case 32,33:goto q
case 34,35,36,37,38,39:g=l3
ab=e
goto f
case 156:goto r
}
s:as= *_i32(a,uint32(l1)+4)
if as&268435457==268435456{goto t
}
if as&536870913==536870912{goto b
}
av=base.B2i32(ar!=0)
aw=Fn23644(m,l0,l1,c+12)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
G= *_i32(a,uint32(b)+108)
bW= *_i32(a,uint32(b)+112)
if bW<=G{goto u
}
*_i32(a,uint32(b)+108)=G+1
bZ= *_i32(a,uint32(b)+104)
j=bZ+G*20
*_i32(a,uint32(j)+16)=0
*_i32(a,uint32(j)+12)=av
*_i32(a,uint32(j)+8)=l2
*_i32(a,uint32(j)+4)=aw
*_i32(a,uint32(j))=16
b:ax= *_i32(a,uint32(c)+12)
if ax==0{goto g
}
H=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(H){goto g
}
b0=H+1
*_u8(a,uint32(l0)+19)=uint8(b0)
*_i32(a,uint32(l0+H<<2)+136)=ax
g:ay= *_i32(a,uint32(c)+8)
if ay==0{goto c
}
I=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(I){goto c
}
b1=I+1
*_u8(a,uint32(l0)+19)=uint8(b1)
*_i32(a,uint32(l0+I<<2)+136)=ay
c:m.G0=c+16
return
k:base.Wasm_trap_unreachable()
for{}
p:al= *_i32(a,uint32(l0)+64)
D=al-1
*_i32(a,uint32(l0)+64)=D
if l3!=0{goto v
}
am=D
w:Fn23649(m,l0,l1,D,am)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
E= *_i32(a,uint32(b)+108)
bI= *_i32(a,uint32(b)+112)
if bI<=E{goto x
}
*_i32(a,uint32(b)+108)=E+1
bL= *_i32(a,uint32(b)+104)
n=bL+E*20
ao=0
*_i32(a,uint32(n)+16)=ao
*_i32(a,uint32(n)+12)=ao
*_i32(a,uint32(n)+8)=l2
*_i64(a,uint32(n))=9
y:ap=0
aq=ap-al
o= *_i32(a,uint32(b)+12)
bM= *_i32(a,uint32(o)+64)
bN= *_i32(a,uint32(o)+68)
if bM+bN<ap{goto z
}
bP= *_i32(a,uint32(o)+72)
bQ= *_i32(a,uint32(b)+108)
*_i32(a,uint32(bP+aq<<2))=bQ
goto b
o:Fn23650(m,l0,l1,l2,15667,l3)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto b
q:br= *_i32(a,uint32(l1)+12)
B=Fn23644(m,l0,br,c+12)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt= *_i32(a,uint32(c)+12)
if bt==0{goto d
}
bu= *_i32(a,uint32(b))
bv=int32(*_u8(a,uint32(bu)+87))
if bv==0{goto A
}
i=28167352
B:by= *_i32(a,uint32(i)+12)
if by!=B{goto d
}
bz=int32(*_u8(a,uint32(i)))
if bz!=96{goto d
}
bA=int32(*_u16(a,uint32(i)+2))
bB=bA|128
*_u16(a,uint32(i)+2)=uint16(bB)
d:C= *_i32(a,uint32(b)+108)
bC= *_i32(a,uint32(b)+112)
if bC<=C{goto C
}
*_i32(a,uint32(b)+108)=C+1
bF= *_i32(a,uint32(b)+104)
d=bF+C*20
l=0
*_i32(a,uint32(d)+16)=l
*_i32(a,uint32(d)+12)=l
*_i32(a,uint32(d)+8)=l2
*_i32(a,uint32(d)+4)=B
*_u16(a,uint32(d)+2)=uint16(l)
*_u8(a,uint32(d))=uint8(e)
*_u8(a,uint32(d)+1)=uint8(l)
goto b
f:h= *_i32(a,uint32(l1)+12)
ac=int32(*_u8(a,uint32(h)))
if ac==176{goto D
}
ad=ac
E:ae=ad&255
if ae!=177{goto F
}
af=h
G:a4= *_i32(a,uint32(af)+20)
a5= *_i32(a,uint32(a4))
if 1<a5{ar=g
goto s
}
H:if g==128{goto h
}
a6= *_i32(a,uint32(l1)+4)
if a6&4194304==0{goto h
}
a7=Fn23646(m,l0,l1,c+4,c,c+12,c+8)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(c)+4)
ba= *_i32(a,uint32(c))
k=a7
ag=a9
ah=ba
I:bg= *_i32(a,uint32(l1)+12)
bh= *_i32(a,uint32(l1)+16)
bi= *_i32(a,uint32(l1)+4)
Fn23645(m,l0,bg,bh,ab,ag,ah,l2,g,int32(uint32(bi)>>10)&1)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if k==0{goto b
}
if g!=0{goto J
}
bn= *_i32(a,uint32(b)+108)
bo= *_i32(a,uint32(b))
bp=int32(*_u8(a,uint32(bo)+87))
if bp!=0{goto K
}
bq= *_i32(a,uint32(b)+104)
aj=bq+k*20
L: *_i32(a,uint32(aj)+8)=bn
goto b
n:if e==45{goto M
}
aa=53
N:g=128
ab=aa
goto f
r:T=int32(*_u8(a,uint32(l1)+2))
x= *_i32(a,uint32(l1)+16)
U= *_i32(a,uint32(x)+4)
if U&532480==0{z=x
goto i
}
V=U
f=x
O:if V&524288!=0{goto P
}
aW=int32(*_u8(a,uint32(f)))
if aW!=114{z=f
goto i
}
W=f+12
Q:y= *_i32(a,uint32(W))
X= *_i32(a,uint32(y)+4)
if X&532480!=0{V=X
f=y
goto O
}
z=y
i:aX=base.B2i32(T&255==46)
if T&255==46{goto R
}
A=0
S:Y= *_i32(a,uint32(l1)+12)
aY= *_i32(a,uint32(z)+8)
aZ=int32(*_u8(a,uint32(aY)+4))
Z=0
if aX^base.B2i32(aZ!=Z)==Z{goto T
}
Fn23555(m,l0,Y,l2,A)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
l:aT= *_i32(a,uint32(l1)+12)
Fn23555(m,l0,aT,l2,l3)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
m:aC=m.G0
aD=m.G4
if aC-aD<65536{goto U
}
aE=m.G0
m.G0=aE-32
r=int32(*_u8(a,uint32(l1)))
if 1<uint32((r-43)&255){u=l1
goto e
}
aF= *_i32(a,uint32(l1)+16)
s=Fn23654(m,aF)
a=m.M
aG= *_i32(a,uint32(l1)+12)
t=Fn23654(m,aG)
a=m.M
J= *_i32(a,uint32(t)+4)
if J&268435457!=268435456{goto V
}
W:if r==44{goto X
}
L=t
Y:v=L
Z:aH=m.G0
m.G0=aH+32
if l1!=v{goto aa
}
O=l1+12
aJ= *_i32(a,uint32(l1)+12)
aK=int32(*_u8(a,uint32(aJ)+6))
if aK&64==0{goto j
}
aL= *_i32(a,uint32(l1)+16)
aM=int32(*_u8(a,uint32(aL)+6))
if aM&64!=0{goto j
}
P=l1+16
Q=O
ab:R= *_i32(a,uint32(Q))
S= *_i32(a,uint32(P))
if e==44{goto ac
}
Fn23619(m,l0,S,l2,l3)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn23619(m,l0,R,l2,l3)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
U:base.Wasm_trap_unreachable()
for{}
e:v=u
goto Z
ad:if base.B2i32(J&536870913!=536870912)&base.B2i32(K&268435457!=268435456)!=0{u=l1
goto e
}
if r==44{goto ae
}
N=s
af:u=N
goto e
V:K= *_i32(a,uint32(s)+4)
if K&536870913!=536870912{goto ad
}
goto W
X:L=s
goto Y
ae:N=t
goto af
aa:Fn23619(m,l0,v,l2,l3)
a=m.M
aI=m.ExcPending
if aI==0{goto b
}
a:return
j:P=O
Q=l1+16
goto ab
ac:aN= *_i32(a,uint32(l0)+64)
w=aN-1
*_i32(a,uint32(l0)+64)=w
Fn23555(m,l0,S,w,l3^16)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn23619(m,l0,R,l2,l3)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn23542(m,b,w)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
P:aV= *_i32(a,uint32(f)+20)
W=aV+8
goto Q
R:A=16
goto S
T:Fn23619(m,l0,Y,l2,A)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
M:aa=54
goto N
D:a2=int32(*_u8(a,uint32(h)+2))
ad=a2
goto E
F:if ae!=139{goto H
}
a3= *_i32(a,uint32(h)+20)
af=a3
goto G
h:bb=Fn23644(m,l0,h,c+12)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(l1)+16)
be=Fn23644(m,l0,bd,c+8)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
k=0
ag=bb
ah=be
goto I
J:bk= *_i32(a,uint32(b))
bl=int32(*_u8(a,uint32(bk)+87))
if bl!=0{goto ag
}
bm= *_i32(a,uint32(b)+104)
ai=bm+k*20
ah: *_i32(a,uint32(ai)+8)=l2
goto b
ag:ai=28167352
goto ah
K:aj=28167352
goto L
A:bw= *_i32(a,uint32(b)+104)
bx= *_i32(a,uint32(b)+108)
ak=20
i=bw+bx*ak-ak
goto B
C:bD=Fn23055(m,b,e,B,l2,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto b
v:am=l2
goto w
x:an=0
bJ=Fn23055(m,b,9,an,l2,an)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto y
z:Fn23618(m,o,b,aq)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto b
t:F= *_i32(a,uint32(b)+108)
bR= *_i32(a,uint32(b)+112)
if!(bR<=F){*_i32(a,uint32(b)+108)=F+1
bU= *_i32(a,uint32(b)+104)
p=bU+F*20
au=0
*_i32(a,uint32(p)+16)=au
*_i32(a,uint32(p)+12)=au
*_i32(a,uint32(p)+8)=l2
*_i64(a,uint32(p))=9
goto b
}
at=0
bS=Fn23055(m,b,9,at,l2,at)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto b
u:bX=Fn23055(m,b,16,aw,l2,av)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto b
goto b
}
func Fn24669(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var O,bG,b,P,A,Q,bH,R,bI,bJ,S,bK,k,bL,bM,T int32
var U,V,B,j,bN,W,C,bO,bP,bQ,o,bR,i,l,D,X int32
var bS,bT,bU,Y,bV,Z,bW,bX,bY,aa,ab,ac,n,bZ,p,b0 int32
var ad,b1,b2,ae,af,b3,ag,b4,b5,ah,b6,b7,ai,aj,q,b8 int32
var b9,ak,ca,al,am,cb,an,cc,ao,cd,ap,ce,r,aq,ar,as int32
var cf,at,au,av,cg,ch,E,aw,ax,ci,F,G,ay,cj,az,H int32
var s,ck,aA,cl,cm,aB,aC,t,cn,co,aD,cp,aE,aF,cq,cr int32
var aG,cs,ct,aH,cu,cv,aI,aJ,u,cw,cx,aK,cy,aL,aM,cz int32
var aN,cA,cB,cC,cD,h,aO,cE,cF,cG,aP,cH,aQ,cI,cJ,aR int32
var aS,cK,g,aT,cL,c,cM,cN,cO,cP,aU,cQ,aV,cR,cS,cT int32
var aW,cU,cV,aX,aY,cW,aZ,cX,cY,a0,cZ,c0,a1,a2,v,c1 int32
var c2,a3,c3,a4,a5,c4,a6,c5,a7,c6,a8,c7,w,a9,ba,bb int32
var c8,bc,bd,be,c9,da,I,bf,bg,db,J,K,bh,dc,bi,L int32
var x,dd,bj,de,df,bk,bl,y,dg,dh,bm,di,bn,bo,dj,dk int32
var bp,dl,dm,bq,dn,do,br,bs,z,dp,dq,bt,dr,bu,bv,ds int32
var bw,dt,du,bx,dv,dw,by,dx,dy,bz,dz,dA,bA,dB,dC,bB int32
var dD,dE,dF,dG,e,d,f,bC,dH,dI,dJ,dK,dL,dM,dN,dO int32
var dP,bD,dQ,dR,bE,bF,dS,N int32
O=0
bG=m.G0
b=bG-96
m.G0=b
if l5!=0{goto q
}
Y=l4-1
if uint32(Y)<=2{goto r
}
Z=O
s: *_i32(a,uint32(b)+92)=0
bW=int32(*_u8(a,uint32(l3)+22))
bX=int32(*_u16(a,uint32(l3)+20))
bY= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(b)+68)=bY
*_i32(a,uint32(b)+76)=bX
aa=bW&4
if aa!=0{goto t
}
ab=9844351
u: *_i32(a,uint32(b)+64)=ab
if aa!=0{goto v
}
ac=9844351
w: *_i32(a,uint32(b)+72)=ac
n=Fn24729(m,8444037,b- -64)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if n==0{goto x
}
p=0
b0=Fn37997(m,n)
a=m.M
ad=Fn24596(m,b+92,9196789,7,p,p,n,b0,p,p)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if ad!=0{h=ad
goto c
}
b2= *_i32(a,uint32(l1)+12)
ae= *_i32(a,uint32(b)+92)
af=0
b3= *_i32(a,uint32(ae)+60)
ag=Fn24574(m,l2,b2,ae+68,af,b3,af,1)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if ag!=0{h=ag
goto c
}
if l4!=1{goto g
}
b5= *_i32(a,uint32(l1)+12)
ah=4
b6= *_i32(a,uint32(b5)+180)
if b6!=0{goto y
}
z:ai=488
A:aj= *_i32(a,uint32(ai+l2))
if aj!=0{goto B
}
C:am=0
D:if am!=0{goto g
}
cb= *_i32(a,uint32(b)+92)
an=Fn24508(m,cb,8455890,n)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if an!=0{h=an
goto c
}
g:ao= *_i32(a,uint32(l2)+268)
if ao!=0{goto E
}
F:r=l2+804
aq=43
ar=0
as= *_i32(a,uint32(r))
cf=int32(*_u8(a,uint32(r)+62))
at=int32(*_u8(a,uint32(cf)+uint32(_consts[248])))
au=at&aq
av= *_i32(a,uint32(as+au<<2))
if av==ar{goto G
}
cg= *_i32(a,uint32(r)+4)
ch= *_i32(a,uint32(r)+8)
E=au
aw=av
ax=ar
H:ci=int32(*_u8(a,uint32(E+cg)))
if ci==aq{H=aw
goto h
}
F=0
G=(E+1)&at
ay= *_i32(a,uint32(as+G<<2))
if ay==F{H=F
goto h
}
cj=int32(*_u8(a,uint32(G+ch)))
az=ax+1
if uint32(az&255)<=uint32(cj){E=G
aw=ay
ax=az
goto H
}
H=F
h:s=H
I:ck= *_i32(a,uint32(l1)+12)
aA=10
cl= *_i32(a,uint32(ck)+180)
if cl!=0{goto J
}
K:aB=488
L:aC= *_i32(a,uint32(aB+l2))
if aC!=0{goto M
}
N:aF=0
O:if aF!=0{goto e
}
if s==0{goto e
}
cq=int32(*_u8(a,uint32(s)))
if cq==0{goto e
}
cr= *_i32(a,uint32(b)+92)
aG=Fn24508(m,cr,8494042,s)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if aG!=0{h=aG
goto c
}
e:if l4!=1{goto i
}
ct= *_i32(a,uint32(l1)+12)
aH=16
cu= *_i32(a,uint32(ct)+180)
if cu!=0{goto P
}
Q:aI=488
R:aJ= *_i32(a,uint32(aI+l2))
if aJ!=0{goto S
}
T:aM=0
U:if aM!=0{goto i
}
cz= *_i32(a,uint32(b)+92)
aN=Fn24508(m,cz,8724331,8878072)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if aN!=0{h=aN
goto c
}
i:cB= *_i32(a,uint32(b)+92)
cC=Fn24670(m,l2,Z,cB)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
h=cC
c:if h==0{goto j
}
aO= *_i32(a,uint32(b)+92)
if aO==0{goto j
}
Fn24597(m,aO)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
*_i32(a,uint32(b)+92)=0
j:cF= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[cF].(func(*base.Module,int32))(m,n)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
aP= *_i32(a,uint32(b)+92)
*_i32(a,uint32(l0))=aP
if h!=0{N=h
goto k
}
if l2==0{goto d
}
cH=int32(*_u8(a,uint32(l2)+1075))
if cH&64==0{goto d
}
aQ= *_i32(a,uint32(l2)+2064)
if aQ!=0{goto V
}
W:cJ= *_i32(a,uint32(aP)+60)
*_i32(a,uint32(b)+52)=cJ
if l4==3{goto X
}
aR=9237363
Y:if l4==2{goto Z
}
aS=aR
aa: *_i32(a,uint32(b)+48)=aS
Fn24489(m,l2,8614376,b+48)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
d:N=0
k:m.G0=b+96
return N
b:if d==0{goto l
}
bC= *_i32(a,uint32(b)+92)
if bC==0{goto l
}
Fn24597(m,bC)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
*_i32(a,uint32(b)+92)=0
l:dI= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[dI].(func(*base.Module,int32))(m,j)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
dK= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[dK].(func(*base.Module,int32))(m,e)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
dM= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[dM].(func(*base.Module,int32))(m,f)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
dO= *_i32(a,uint32(b)+92)
*_i32(a,uint32(l0))=dO
if d!=0{N=d
goto k
}
if l2==0{goto d
}
dP=int32(*_u8(a,uint32(l2)+1075))
if dP&64==0{goto d
}
bD= *_i32(a,uint32(l2)+2064)
if bD!=0{goto ab
}
ac:dR=int32(*_u16(a,uint32(l3)+20))
*_i32(a,uint32(b)+8)=dR
*_i32(a,uint32(b)+4)=l3+23
if l4==3{goto ad
}
bE=9237363
ae:if l4==2{goto af
}
bF=bE
ag: *_i32(a,uint32(b))=bF
Fn24489(m,l2,8444358,b)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
goto d
m:cL=int32(*_u16(a,uint32(l3)+20))
*_i32(a,uint32(b)+20)=cL
*_i32(a,uint32(b)+16)=aT
c=Fn24729(m,9436921,b+16)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if c==0{goto ah
}
if l4==1{goto ai
}
aV=2
if l4&-2!=aV{e=c
d=aV
f=g
goto b
}
cR=Fn37997(m,k)
a=m.M
cS=Fn37997(m,j)
a=m.M
cT=Fn37997(m,c)
a=m.M
aW=Fn24596(m,b+92,9196789,7,k,cR,j,cS,c,cT)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if aW!=0{e=c
d=aW
f=g
goto b
}
aj:cV= *_i32(a,uint32(l1)+12)
aX= *_i32(a,uint32(b)+92)
aY=0
cW= *_i32(a,uint32(aX)+60)
aZ=Fn24574(m,l2,cV,aX+68,aY,cW,aY,1)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if aZ!=0{e=c
d=aZ
f=g
goto b
}
if l4!=1{goto n
}
cY= *_i32(a,uint32(l1)+12)
a0=4
cZ= *_i32(a,uint32(cY)+180)
if cZ!=0{goto ak
}
al:a1=488
am:a2= *_i32(a,uint32(a1+l2))
if a2!=0{goto an
}
ao:a5=0
ap:if a5!=0{goto n
}
c4= *_i32(a,uint32(b)+92)
a6=Fn24508(m,c4,8455890,j)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
if a6!=0{e=c
d=a6
f=g
goto b
}
n:a7= *_i32(a,uint32(l2)+268)
if a7!=0{goto aq
}
ar:w=l2+804
a9=43
ba=0
bb= *_i32(a,uint32(w))
c8=int32(*_u8(a,uint32(w)+62))
bc=int32(*_u8(a,uint32(c8)+uint32(_consts[248])))
bd=bc&a9
be= *_i32(a,uint32(bb+bd<<2))
if be==ba{goto as
}
c9= *_i32(a,uint32(w)+4)
da= *_i32(a,uint32(w)+8)
I=bd
bf=be
bg=ba
at:db=int32(*_u8(a,uint32(I+c9)))
if db==a9{L=bf
goto o
}
J=0
K=(I+1)&bc
bh= *_i32(a,uint32(bb+K<<2))
if bh==J{L=J
goto o
}
dc=int32(*_u8(a,uint32(K+da)))
bi=bg+1
if uint32(bi&255)<=uint32(dc){I=K
bf=bh
bg=bi
goto at
}
L=J
o:x=L
au:if l4==1{goto av
}
dA= *_i32(a,uint32(b)+92)
bA=Fn24508(m,dA,8788080,8694019)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
if bA!=0{e=c
d=bA
f=g
goto b
}
dC= *_i32(a,uint32(b)+92)
bB=Fn24508(m,dC,8788090,9420697)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if bB!=0{e=c
d=bB
f=g
goto b
}
aw:dE= *_i32(a,uint32(b)+92)
dF=Fn24670(m,l2,R,dE)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
e=c
d=dF
f=g
goto b
q:P= *_i32(a,uint32(l1)+12)
A= *_i32(a,uint32(P)+180)
Q=l4-1
if uint32(Q)<=2{goto ax
}
R=O
ay:bI= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b)+92)=0
bJ=int32(*_u8(a,uint32(P)+188))
S=(bJ-2)&255
if uint32(S)<=6{goto az
}
k=8688729
aA:bL=int32(*_u8(a,uint32(A)+22))
bM=int32(*_u16(a,uint32(A)+20))
*_i32(a,uint32(b)+44)=bM
*_i32(a,uint32(b)+36)=bI
T=bL&4
if T!=0{goto aB
}
U=9844351
aC: *_i32(a,uint32(b)+40)=U
if T!=0{goto aD
}
V=9844351
aE: *_i32(a,uint32(b)+32)=V
B=27
j=Fn24729(m,9094518,b+32)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if j==0{goto aF
}
C= *_i32(a,uint32(l3)+4)
bO=int32(*_u8(a,uint32(l3)+22))
if bO&4==0{goto aG
}
bP=Fn37997(m,C)
a=m.M
bQ= *(*int32)(unsafe.Add(a,_consts[250]))
o=m.T0[bQ].(func(*base.Module,int32)int32)(m,bP*3+1)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if o==0{goto aH
}
i=o
l=C
p:D=int32(*_u8(a,uint32(l)))
if D!=58{goto aI
}
bT=65
*_u8(a,uint32(i)+2)=uint8(bT)
bU=13093
*_u16(a,uint32(i))=uint16(bU)
i=i+3
l=l+1
goto p
ax:bH=int32(*_u8(a,uint32(Q)+uint32(_consts[251])))
R=bH
goto ay
az:bK= *_i32(a,uint32(S<<2)+uint32(_consts[252]))
k=bK
goto aA
aB:U=9165802
goto aC
aD:V=9165946
goto aE
a:return 0
aF:W=0
e=W
d=B
f=W
goto b
aG:g=0
aT=C
goto m
aH:e=0
d=B
f=0
goto b
aI:if D==0{bS=0
*_u8(a,uint32(i))=uint8(bS)
g=o
aT=o
goto m
}
*_u8(a,uint32(i))=uint8(D)
X=1
i=i+X
l=l+X
goto p
r:bV=int32(*_u8(a,uint32(Y)+uint32(_consts[251])))
Z=bV
goto s
t:ab=9165946
goto u
v:ac=9165802
goto w
x:h=27
goto c
y:b7=int32(*_u8(a,uint32(l2)+1072))
if b7&64!=0{ai=712
goto A
}
goto z
B:q=aj
aJ:b8= *_i32(a,uint32(q))
b9=Fn25110(m,b8,8455890,ah)
a=m.M
if b9!=0{goto aK
}
aL:al= *_i32(a,uint32(q)+4)
if al!=0{q=al
goto aJ
}
goto C
aK:ak= *_i32(a,uint32(q))
ca=int32(*_u8(a,uint32(ak+ah)))
if ca&254==58{am=ak
goto D
}
goto aL
E:cd= *_i32(a,uint32(b)+92)
ap=Fn24510(m,cd,ao)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if ap!=0{h=ap
goto c
}
goto F
G:s=0
goto I
J:cm=int32(*_u8(a,uint32(l2)+1072))
if cm&64!=0{aB=712
goto L
}
goto K
M:t=aC
aM:cn= *_i32(a,uint32(t))
co=Fn25110(m,cn,8494042,aA)
a=m.M
if co!=0{goto aN
}
aO:aE= *_i32(a,uint32(t)+4)
if aE!=0{t=aE
goto aM
}
goto N
aN:aD= *_i32(a,uint32(t))
cp=int32(*_u8(a,uint32(aD+aA)))
if cp&254==58{aF=aD
goto O
}
goto aO
P:cv=int32(*_u8(a,uint32(l2)+1072))
if cv&64!=0{aI=712
goto R
}
goto Q
S:u=aJ
aP:cw= *_i32(a,uint32(u))
cx=Fn25110(m,cw,8724331,aH)
a=m.M
if cx!=0{goto aQ
}
aR:aL= *_i32(a,uint32(u)+4)
if aL!=0{u=aL
goto aP
}
goto T
aQ:aK= *_i32(a,uint32(u))
cy=int32(*_u8(a,uint32(aK+aH)))
if cy&254==58{aM=aK
goto U
}
goto aR
V:cI= *_i32(a,uint32(aQ)+4)
if cI<=0{goto d
}
goto W
X:aR=9401757
goto Y
Z:aS=9411538
goto aa
ah:e=0
d=B
f=g
goto b
ai:cN=Fn37997(m,k)
a=m.M
cO=Fn37997(m,j)
a=m.M
cP=Fn37997(m,c)
a=m.M
aU=Fn24596(m,b+92,9196094,3,k,cN,j,cO,c,cP)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if aU==0{goto aj
}
e=c
d=aU
f=g
goto b
ak:c0=int32(*_u8(a,uint32(l2)+1072))
if c0&64!=0{a1=712
goto am
}
goto al
an:v=a2
aS:c1= *_i32(a,uint32(v))
c2=Fn25110(m,c1,8455890,a0)
a=m.M
if c2!=0{goto aT
}
aU:a4= *_i32(a,uint32(v)+4)
if a4!=0{v=a4
goto aS
}
goto ao
aT:a3= *_i32(a,uint32(v))
c3=int32(*_u8(a,uint32(a3+a0)))
if c3&254==58{a5=a3
goto ap
}
goto aU
aq:c6= *_i32(a,uint32(b)+92)
a8=Fn24510(m,c6,a7)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if a8!=0{e=c
d=a8
f=g
goto b
}
goto ar
as:x=0
goto au
av:dd= *_i32(a,uint32(l1)+12)
bj=10
de= *_i32(a,uint32(dd)+180)
if de!=0{goto aV
}
aW:bk=488
aX:bl= *_i32(a,uint32(bk+l2))
if bl!=0{goto aY
}
aZ:bo=0
a0:if bo!=0{goto f
}
if x==0{goto f
}
dj=int32(*_u8(a,uint32(x)))
if dj==0{goto f
}
dk= *_i32(a,uint32(b)+92)
bp=Fn24508(m,dk,8494042,x)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if bp!=0{e=c
d=bp
f=g
goto b
}
f:dm= *_i32(a,uint32(l1)+12)
bq=16
dn= *_i32(a,uint32(dm)+180)
if dn!=0{goto a1
}
a2:br=488
a3:bs= *_i32(a,uint32(br+l2))
if bs!=0{goto a4
}
a5:bv=0
a6:if bv==0{goto a7
}
a8:du= *_i32(a,uint32(b)+92)
bx=Fn24508(m,du,8724337,8986640)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
if bx!=0{e=c
d=bx
f=g
goto b
}
dw= *_i32(a,uint32(b)+92)
by=Fn24508(m,dw,8986640,8694019)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
if by!=0{e=c
d=by
f=g
goto b
}
dy= *_i32(a,uint32(b)+92)
bz=Fn24508(m,dy,8788090,9420697)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
if bz==0{goto aw
}
e=c
d=bz
f=g
goto b
aV:df=int32(*_u8(a,uint32(l2)+1072))
if df&64!=0{bk=712
goto aX
}
goto aW
aY:y=bl
a9:dg= *_i32(a,uint32(y))
dh=Fn25110(m,dg,8494042,bj)
a=m.M
if dh!=0{goto ba
}
bb:bn= *_i32(a,uint32(y)+4)
if bn!=0{y=bn
goto a9
}
goto aZ
ba:bm= *_i32(a,uint32(y))
di=int32(*_u8(a,uint32(bm+bj)))
if di&254==58{bo=bm
goto a0
}
goto bb
a1:do=int32(*_u8(a,uint32(l2)+1072))
if do&64!=0{br=712
goto a3
}
goto a2
a4:z=bs
bc:dp= *_i32(a,uint32(z))
dq=Fn25110(m,dp,8724331,bq)
a=m.M
if dq!=0{goto bd
}
be:bu= *_i32(a,uint32(z)+4)
if bu!=0{z=bu
goto bc
}
goto a5
bd:bt= *_i32(a,uint32(z))
dr=int32(*_u8(a,uint32(bt+bq)))
if dr&254==58{bv=bt
goto a6
}
goto be
a7:ds= *_i32(a,uint32(b)+92)
bw=Fn24508(m,ds,8724331,8878072)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if bw!=0{e=c
d=bw
f=g
goto b
}
goto a8
ab:dQ= *_i32(a,uint32(bD)+4)
if dQ<=0{goto d
}
goto ac
ad:bE=9401757
goto ae
af:bF=9411538
goto ag
}
func Fn25178(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,h,d,cl,z,an,f,cm,A,cn,co,cp,cq,ao,cr,cs int32
var ap,ct,b,j,B,t,aq,ar,cu,cv,cw,cx,cy,as,at,cz int32
var cA,au,cB,cC,av,cD,cE,i,o,cF,cG,cH,p,u,q,aw int32
var cI,cJ,ax,ay,az,aA,aB,aC,aD,aE,v,aF,aG,C,aH,cK int32
var cL,cM,aI,cN,cO,cP,k,cQ,cR,aJ,D,E,aK,cS,cT,cU int32
var aL,aM,aN,aO,cV,F,cW,cX,w,aP,cY,aQ,cZ,c0,c1,aR int32
var c2,c3,c4,G,c5,c6,c7,c8,e,c9,da,db,dc,dd,de,df int32
var dg,dh,di,dj,dk,H,dl,dm,aS,dn,aT,aU,do,aV,aW,dp int32
var aX,aY,dq,aZ,a0,a1,r,x,a2,a3,dr,a4,a5,a6,ds,dt int32
var I,a7,a8,du,J,K,a9,dv,ba,L,bb,bc,dw,c,bd,be int32
var bf,dx,bg,bh,bi,dy,dz,N,bj,bk,dA,O,P,bl,dB,bm int32
var Q,bn,bo,bp,bq,dC,br,bs,bt,dD,dE,R,bu,bv,dF,S int32
var T,bw,dG,bx,U,by,bz,bA,bB,dH,bC,bD,bE,dI,dJ,V int32
var bF,bG,dK,W,X,bH,dL,bI,Y,bJ,bK,bL,bM,dM,bN,bO int32
var bP,dN,dO,Z,bQ,bR,dP,aa,ab,bS,dQ,bT,ac,bU,bV,bW int32
var bX,dR,bY,bZ,b0,dS,dT,ad,b1,b2,dU,ae,af,b3,dV,b4 int32
var ag,b5,y,b6,b7,dW,b8,b9,ca,dX,dY,ah,cb,cc,dZ,ai int32
var aj,cd,d0,ce,ak,cf,d1,d2,d3,al,d4,d5,cg,d6,g,d7 int32
var d8,d9,ea,eb,ec,ed,ee,ef,eg int32
var l,ch,ci,am,cj,eh,ck,ei,ej,n int64
s=0
h=m.G0
d=h+ -64
m.G0=d
*_i32(a,uint32(d)+60)=s
*_i32(a,uint32(d)+56)=s
*_i32(a,uint32(d)+52)=s
if l2==s{goto w
}
z=4
x: *_u8(a,uint32(d)+51)=uint8(z)
an=27
f=Fn25198(m)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if f==0{g=an
goto b
}
A=Fn25203(m,f,0,l1,520)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if A==0{goto y
}
if uint32(A)<=32{goto z
}
cg=8707871
A: *_i32(a,uint32(d)+36)=cg
*_i32(a,uint32(d)+32)=l1
Fn24486(m,l0,8632662,h+-32)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
g=5
b:d7= *_i32(a,uint32(d)+52)
d8= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[d8].(func(*base.Module,int32))(m,d7)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
ea= *_i32(a,uint32(d)+60)
eb= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[eb].(func(*base.Module,int32))(m,ea)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
ed= *_i32(a,uint32(d)+56)
ee= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[ee].(func(*base.Module,int32))(m,ed)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
Fn25199(m,f)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
m.G0=d- -64
return g
w:cl=int32(*_u8(a,uint32(l0)+718))
z=cl
goto x
a:return 0
y:co=Fn25201(m,f,1,h+-12,32768)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
switch co{case 0:goto B
default:g=an
goto b
case 10:ap=z
}
C:ct=m.G0
b=ct-112
m.G0=b
j=ap&255
*_u8(a,uint32(b)+111)=uint8(j)
B=0
*_i32(a,uint32(b)+52)=B
*_i32(a,uint32(b)+48)=B
t= *_i32(a,uint32(l3))
if t==B{goto h
}
*_i32(a,uint32(l3))=0
aq= *_i32(a,uint32(t)+12)
if aq!=0{goto D
}
E:cu= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[cu].(func(*base.Module,int32))(m,t)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
h:l=0
*_i64(a,uint32(b)+96)=l
*_i32(a,uint32(b)+104)=0
*_i64(a,uint32(b)+88)=l
*_i64(a,uint32(b)+80)=l
*_i64(a,uint32(b)+72)=l
*_i64(a,uint32(b)+64)=l
*_i64(a,uint32(b)+56)=l
cw=1080
*_u16(a,uint32(b)+100)=uint16(cw)
cx=Fn25201(m,f,1,b+52,32776)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
switch cx{case 0:goto F
default:case 7:e=27
goto c
}
switch j{case 0,1:goto G
case 2,3,8:goto H
case 4:p=24604408
goto d
case 5:goto I
case 6:goto J
case 7:goto K
default:}
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=j
Fn24486(m,l0,9565039,b)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
e=5
c:c9= *_i32(a,uint32(b)+84)
da= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[da].(func(*base.Module,int32))(m,c9)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc= *_i32(a,uint32(b)+88)
dd= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[dd].(func(*base.Module,int32))(m,dc)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
df= *_i32(a,uint32(b)+92)
dg= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[dg].(func(*base.Module,int32))(m,df)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
*_i32(a,uint32(b)+104)=0
n=0
*_i64(a,uint32(b)+96)=n
*_i64(a,uint32(b)+88)=n
*_i64(a,uint32(b)+80)=n
*_i64(a,uint32(b)+72)=n
*_i64(a,uint32(b)+64)=n
*_i64(a,uint32(b)+56)=n
di= *_i32(a,uint32(b)+52)
dj= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[dj].(func(*base.Module,int32))(m,di)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
m.G0=b+112
if e!=0{g=e
goto b
}
H=int32(*_u8(a,uint32(d)+51))
if uint32(H)<=8{goto L
}
*_i32(a,uint32(d)+4)=l1
*_i32(a,uint32(d))=H
Fn24486(m,l0,9565039,d)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
g=5
goto b
B:cq= *_i32(a,uint32(d)+52)
ao=Fn24801(m,l0,cq,h+-13,l1)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if ao!=0{g=ao
goto b
}
cs=int32(*_u8(a,uint32(d)+51))
ap=cs
goto C
D:ar=aq-1
*_i32(a,uint32(t)+12)=ar
if ar!=0{goto h
}
goto E
e:ch= *_i64(a,uint32(q)+16)
if ch==1{goto M
}
if ch!=8589934592{goto N
}
aw=1
O:cI=Fn25201(m,f,6,b+48,2)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if cI==7{goto P
}
ax= *_i32(a,uint32(b)+48)
if ax!=0{goto Q
}
aI=int32(*_u16(a,uint32(l0)+716))
if aI!=0{goto R
}
cN=int32(*_u16(a,uint32(q)+28))
*_u16(a,uint32(b)+100)=uint16(cN)
i:cO=Fn25201(m,f,5,b+84,64)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if cO!=0{goto S
}
k= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+60)=k
cQ=Fn37997(m,k)
a=m.M
*_i32(a,uint32(b)+64)=cQ
if aw==0{goto f
}
cR=8454998
if k==0{goto T
}
aJ=int32(*(*uint8)(unsafe.Add(a,_consts[253])))
if aJ!=0{goto U
}
aO=k
V:cV=int32(*_u8(a,uint32(aO)))
F=base.B2i32(cV==0)
j:if F==0{goto f
}
cW=Fn25201(m,f,7,b+88,64)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if cW!=0{goto W
}
w= *_i32(a,uint32(b)+88)
aP=int32(*_u8(a,uint32(w)))
if aP!=47{goto X
}
cY=int32(*_u8(a,uint32(w)+1))
aQ=cY
Y:if aQ!=0{goto Z
}
ej= *_i64(a,uint32(b)+60)
*_i64(a,uint32(b)+68)=ej
f:c1= *_i32(a,uint32(b)+72)
if c1==0{goto aa
}
ab:c3=Fn25201(m,f,10,b+92,0)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if c3==7{e=27
goto c
}
G= *_i32(a,uint32(b)+92)
if G!=0{goto ac
}
ad: *_u8(a,uint32(h+-13))=uint8(u)
c6=Fn24795(m,b+56,l3)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
e=c6
goto c
d: *_i32(a,uint32(b)+56)=p
u=j
q=p
goto e
J:p=24604440
goto d
g:if 8<uint32(i){u=i
q=o
goto e
}
if int32(1)<<(uint(i)%32)&268==0{u=i
q=o
goto e
}
cF= *(*int32)(unsafe.Add(a,_consts[254]))
cG= *_i32(a,uint32(cF)+8)
if cG&16!=0{u=i
q=o
goto e
}
*_i32(a,uint32(b)+32)=l1
Fn24486(m,l0,9444389,b+32)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
e=4
goto c
F:cA= *_i32(a,uint32(b)+52)
au=Fn24954(m,cA)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
*_i32(a,uint32(b)+56)=au
cC= *_i32(a,uint32(b)+52)
av=Fn24801(m,l0,cC,b+111,l1)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if av!=0{e=av
goto c
}
cE=int32(*_u8(a,uint32(b)+111))
i=cE
o=au
goto g
K:p=24604504
goto d
I:p=24604472
goto d
H:at=24603864
*_i32(a,uint32(b)+56)=at
i=j
o=at
goto g
G:as=24603832
*_i32(a,uint32(b)+56)=as
i=j
o=as
goto g
N: *_i32(a,uint32(b)+16)=l1
Fn24486(m,l0,9565074,b+16)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
e=7
goto c
M:aw=0
goto O
P:e=27
goto c
Q: *_i32(a,uint32(b)+36)=ax
ay=b+36
az=b+40
ci=0
*_i64(a,uint32(az))=ci
aA=8
aB= *_i32(a,uint32(ay))
aC=int32(*_u8(a,uint32(aB)))
if uint32((aC-58)&255)<246{C=aA
goto k
}
aD=int32(*_u8(a,uint32(aC)+uint32(_consts[255])))
if aD==0{C=aA
goto k
}
aE=aD
v=aB+1
am=ci
ae:cj=base.I64_extend_i32_u(aE)&15
eh=base.I64_div_s(65535-cj,int64(10))
if eh<am{goto af
}
ck=am*10+cj
aF=int32(*_u8(a,uint32(v)))
if uint32((aF-58)&255)<246{goto ag
}
aG=int32(*_u8(a,uint32(aF)+uint32(_consts[255])))
if aG!=0{aE=aG
v=v+1
am=ck
goto ae
}
ag: *_i32(a,uint32(ay))=v
*_i64(a,uint32(az))=ck
C=0
k:aH=C
ah:if aH==0{goto ai
}
aj:cK= *_i32(a,uint32(b)+48)
cL= *(*int32)(unsafe.Add(a,_consts[249]))
m.T0[cL].(func(*base.Module,int32))(m,cK)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto i
af:aH=7
goto ah
ai:ei= *_i64(a,uint32(b)+40)
*_u16(a,uint32(b)+100)=uint16(ei)
goto aj
R: *_u16(a,uint32(b)+100)=uint16(aI)
goto i
S:e=27
goto c
T:F=base.B2i32(cR|k==0)
goto j
U:D=8454999
E=k
aK=aJ
ak:cS=int32(*_u8(a,uint32(aK)+uint32(_consts[256])))
cT=int32(*_u8(a,uint32(E)))
cU=int32(*_u8(a,uint32(cT)+uint32(_consts[256])))
if cS!=cU{goto al
}
aL=1
aM=E+aL
aN=int32(*_u8(a,uint32(D)))
if aN!=0{D=D+aL
E=aM
aK=aN
goto ak
}
aO=aM
goto V
al:F=0
goto j
W:e=27
goto c
X:aQ=47-aP
goto Y
Z: *_i32(a,uint32(b)+68)=w
cZ=Fn37997(m,w)
a=m.M
c0=1
*_u8(a,uint32(b)+103)=uint8(c0)
*_i32(a,uint32(b)+72)=cZ
goto f
aa:aR=Fn24794(m,l0,b+56,0)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if aR!=0{e=aR
goto c
}
goto ab
ac: *_i32(a,uint32(b)+76)=G
c5=Fn37997(m,G)
a=m.M
*_i32(a,uint32(b)+80)=c5
goto ad
l:aS=Fn25201(m,f,2,h+-4,64)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
switch aS{case 0,11:goto am
default:}
aT=3
aU=aS-5
if uint32(aU)<=uint32(aT){goto an
}
aV=aT
ao:g=aV
goto b
L:if int32(1)<<(uint(H)%32)&271==0{goto l
}
if l2==0{goto l
}
*_i32(a,uint32(d)+16)=l1
Fn24486(m,l0,9565110,h+-48)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
g=5
goto b
am:aW=Fn25201(m,f,3,h+-8,64)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
switch aW{case 0,12:goto ap
default:}
aX=3
aY=aW-5
if uint32(aY)<=uint32(aX){goto aq
}
aZ=aX
ar:g=aZ
goto b
an:do=int32(*_u8(a,uint32(aU)+uint32(_consts[257])))
aV=do
goto ao
ap:a0= *_i32(a,uint32(d)+60)
a1= *_i32(a,uint32(d)+56)
if a0|a1!=0{goto as
}
if l2!=0{goto m
}
c=l0+804
bd=48
be=0
bf= *_i32(a,uint32(c))
dx=int32(*_u8(a,uint32(c)+62))
bg=int32(*_u8(a,uint32(dx)+uint32(_consts[248])))
bh=bg&bd
bi= *_i32(a,uint32(bf+bh<<2))
if bi==be{goto at
}
dy= *_i32(a,uint32(c)+4)
dz= *_i32(a,uint32(c)+8)
N=bh
bj=bi
bk=be
au:dA=int32(*_u8(a,uint32(N+dy)))
if dA==bd{Q=bj
goto n
}
O=0
P=(N+1)&bg
bl= *_i32(a,uint32(bf+P<<2))
if bl==O{Q=O
goto n
}
dB=int32(*_u8(a,uint32(P+dz)))
bm=bk+1
if uint32(bm&255)<=uint32(dB){N=P
bj=bl
bk=bm
goto au
}
Q=O
n:bn=Q
av:if bn!=0{goto o
}
bo=49
bp=0
bq= *_i32(a,uint32(c))
dC=int32(*_u8(a,uint32(c)+62))
br=int32(*_u8(a,uint32(dC)+uint32(_consts[248])))
bs=br&bo
bt= *_i32(a,uint32(bq+bs<<2))
if bt==bp{goto aw
}
dD= *_i32(a,uint32(c)+4)
dE= *_i32(a,uint32(c)+8)
R=bs
bu=bt
bv=bp
ax:dF=int32(*_u8(a,uint32(R+dD)))
if dF==bo{U=bu
goto p
}
S=0
T=(R+1)&br
bw= *_i32(a,uint32(bq+T<<2))
if bw==S{U=S
goto p
}
dG=int32(*_u8(a,uint32(T+dE)))
bx=bv+1
if uint32(bx&255)<=uint32(dG){R=T
bu=bw
bv=bx
goto ax
}
U=S
p:by=U
ay:if by!=0{goto o
}
bz=25
bA=0
bB= *_i32(a,uint32(c))
dH=int32(*_u8(a,uint32(c)+62))
bC=int32(*_u8(a,uint32(dH)+uint32(_consts[248])))
bD=bC&bz
bE= *_i32(a,uint32(bB+bD<<2))
if bE==bA{goto az
}
dI= *_i32(a,uint32(c)+4)
dJ= *_i32(a,uint32(c)+8)
V=bD
bF=bE
bG=bA
aA:dK=int32(*_u8(a,uint32(V+dI)))
if dK==bz{Y=bF
goto q
}
W=0
X=(V+1)&bC
bH= *_i32(a,uint32(bB+X<<2))
if bH==W{Y=W
goto q
}
dL=int32(*_u8(a,uint32(X+dJ)))
bI=bG+1
if uint32(bI&255)<=uint32(dL){V=X
bF=bH
bG=bI
goto aA
}
Y=W
q:bJ=Y
aB:if bJ==0{goto m
}
o:bK=48
bL=0
bM= *_i32(a,uint32(c))
dM=int32(*_u8(a,uint32(c)+62))
bN=int32(*_u8(a,uint32(dM)+uint32(_consts[248])))
bO=bN&bK
bP= *_i32(a,uint32(bM+bO<<2))
if bP==bL{goto aC
}
dN= *_i32(a,uint32(c)+4)
dO= *_i32(a,uint32(c)+8)
Z=bO
bQ=bP
bR=bL
aD:dP=int32(*_u8(a,uint32(Z+dN)))
if dP==bK{ac=bQ
goto r
}
aa=0
ab=(Z+1)&bN
bS= *_i32(a,uint32(bM+ab<<2))
if bS==aa{ac=aa
goto r
}
dQ=int32(*_u8(a,uint32(ab+dO)))
bT=bR+1
if uint32(bT&255)<=uint32(dQ){Z=ab
bQ=bS
bR=bT
goto aD
}
ac=aa
r:bU=ac
aE:bV=49
bW=0
bX= *_i32(a,uint32(c))
dR=int32(*_u8(a,uint32(c)+62))
bY=int32(*_u8(a,uint32(dR)+uint32(_consts[248])))
bZ=bY&bV
b0= *_i32(a,uint32(bX+bZ<<2))
if b0==bW{goto aF
}
dS= *_i32(a,uint32(c)+4)
dT= *_i32(a,uint32(c)+8)
ad=bZ
b1=b0
b2=bW
aG:dU=int32(*_u8(a,uint32(ad+dS)))
if dU==bV{ag=b1
goto s
}
ae=0
af=(ad+1)&bY
b3= *_i32(a,uint32(bX+af<<2))
if b3==ae{ag=ae
goto s
}
dV=int32(*_u8(a,uint32(af+dT)))
b4=b2+1
if uint32(b4&255)<=uint32(dV){ad=af
b1=b3
b2=b4
goto aG
}
ag=ae
s:b5=ag
aH:y=0
b6=25
b7= *_i32(a,uint32(c))
dW=int32(*_u8(a,uint32(c)+62))
b8=int32(*_u8(a,uint32(dW)+uint32(_consts[248])))
b9=b8&b6
ca= *_i32(a,uint32(b7+b9<<2))
if ca==y{goto aI
}
dX= *_i32(a,uint32(c)+4)
dY= *_i32(a,uint32(c)+8)
ah=b9
cb=ca
cc=y
aJ:dZ=int32(*_u8(a,uint32(ah+dX)))
if dZ==b6{ak=cb
goto t
}
ai=0
aj=(ah+1)&b8
cd= *_i32(a,uint32(b7+aj<<2))
if cd==ai{ak=ai
goto t
}
d0=int32(*_u8(a,uint32(aj+dY)))
ce=cc+1
if uint32(ce&255)<=uint32(d0){ah=aj
cb=cd
cc=ce
goto aJ
}
ak=ai
t:cf=ak
aK:d1=Fn24663(m,bU,b5,y,y,cf,2,l3+4)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
al=d1
u:d4=int32(*_u8(a,uint32(d)+51))
*_u8(a,uint32(l3)+8)=uint8(d4)
g=al
goto b
aq:dq=int32(*_u8(a,uint32(aY)+uint32(_consts[257])))
aZ=dq
goto ar
as:r=0
x=l0+804
a2=25
a3= *_i32(a,uint32(x))
dr=int32(*_u8(a,uint32(x)+62))
a4=int32(*_u8(a,uint32(dr)+uint32(_consts[248])))
a5=a4&a2
a6= *_i32(a,uint32(a3+a5<<2))
if a6==r{goto aL
}
ds= *_i32(a,uint32(x)+4)
dt= *_i32(a,uint32(x)+8)
I=a5
a7=a6
a8=r
aM:du=int32(*_u8(a,uint32(I+ds)))
if du==a2{L=a7
goto v
}
J=0
K=(I+1)&a4
a9= *_i32(a,uint32(a3+K<<2))
if a9==J{L=J
goto v
}
dv=int32(*_u8(a,uint32(K+dt)))
ba=a8+1
if uint32(ba&255)<=uint32(dv){I=K
a7=a9
a8=ba
goto aM
}
L=J
v:bb=L
aN:bc=Fn24663(m,a0,a1,r,r,bb,1,l3+4)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if bc==0{al=r
goto u
}
g=bc
goto b
aL:bb=0
goto aN
m:Fn24664(m,l3+4)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
al=0
goto u
at:bn=0
goto av
aw:by=0
goto ay
az:bJ=0
goto aB
aC:bU=0
goto aE
aF:b5=0
goto aH
aI:cf=0
goto aK
z:d5= *_i32(a,uint32(A<<2)+uint32(_consts[258]))
cg=d5
goto A
}
func Fn26888(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var c4,b,c5,c6,c7,x,bv,bw,bx,k,n,by,bz,bA,y,c int32
var c8,bB,g,bC,c9,bD,z,da,db,bE,dc,dd,bF,bG,bH,bI int32
var A,bJ,bK,bL,bM,B,bN,C,bO,bP,bQ,bR,D,bS,bT,E int32
var bU,bV,de,bW,bX,bY,df,bZ,b0,b1,dg,o,p,F,dh,G int32
var l,q,b2,b3,H,I,b4,di,dj,dk,dl,J,b5,dm,b6,b7 int32
var d,h,r,b8,b9,ca,cb,K,L,cc,cd,N,O,P,ce,cf int32
var cg,ch,s,ci,Q,cj,ck,e,cl,cm,cn,co,i,cp,cq,cr int32
var t,dn,do,cs,dp,dq,ct,R,S,f,cu,cv,cw,cx,u,cy int32
var cz,dr,ds,j,v,cA,T,cB,cC,U,V,W,X,dt,du,cD int32
var cE,Y,Z,aa,ab,ac,ad,dv,cF,dw,ae,af,ag,ah,ai,aj int32
var dx,cG,ak,al,am,an,dy,w,cH,dz,dA,ao,ap,aq,ar,as int32
var at,dB,cI,au,av,aw,ax,dC,cJ,cK,cL,ay,az,aA,aB,dD int32
var dE,cM,cN,aC,aD,aE,aF,aG,aH,dF,cO,dG,aI,aJ,aK,aL int32
var aM,aN,dH,cP,aO,aP,aQ,aR,dI,cQ,aS,dJ,aT,aU,aV,aW int32
var aX,aY,dK,cR,aZ,a0,a1,a2,dL,a3,dM,a4,a5,cS,a6,a7 int32
var a8,a9,ba,bb,dN,cT,bc,dO,bd,cU,be,bf,bg,bh,bi,bj int32
var dP,cV,dQ,cW,bk,cX,bl,bm,bn,bo,dR,dS,cY,bp,cZ,bq int32
var br,bs,bt,dT,dU,dV,bu,dW,c0,dX,dY,c1,dZ,d0,d1,d2 int32
var d3,d4,d5,d6,c2,d7,d8,d9,ea,eb,ec,ed,ee,c3 int32
var ef int64
_=dz
c4=m.G0
b=c4-2672
m.G0=b
c5= *(*int32)(unsafe.Add(a,_consts[259]))
*_i32(a,uint32(b)+8)=c5
ef= *(*int64)(unsafe.Add(a,_consts[260]))
*_i64(a,uint32(b))=ef
c6= *_i32(a,uint32(l0)+484)
m.T0[l6].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,b+16,l2,l4,l7,l5)
a=m.M
c7=m.ExcPending
if c7!=0{goto o
}
x=base.I32_div_s(c6+15,int32(16))
bv=0
if bv<x{goto p
}
bw=bv
q:bx=4
k=l5<<(uint(bx)%32)
n=l0+468
by=x-1
bz=b+1636
bA=b+612
y=b+48
c=0
r:if c!=bw{goto s
}
m.G0=b+2672
return
o:return
p:bw=x
goto q
a:c=c+1
goto r
b:c3=z<<2
if c3==0{goto a
}
base.MemoryFill(m,b,int32(0),c3)
goto a
s: *_i32(a,uint32(b)+580)=base.B2i32(c==0)
if c!=by{goto t
}
g=by<<(uint(bx)%32)
bC=1
u: *_i32(a,uint32(b)+588)=bC
c9= *_i32(a,uint32(l0)+uint32(_consts[261]))
bD=int32(*_u8(a,uint32(c9)+77))
if bD!=0{goto v
}
z=3
w:da= *_i32(a,uint32(l0)+504)
db= *_i32(a,uint32(l0)+512)
bE=2
dc= *_i32(a,uint32(da+db*k<<(uint(bE)%32)+g<<(uint(bE)%32)))
dd=int32(*_u16(a,uint32(dc)+155))
bF=base.I32_extend16_s(dd<<1)
bG= -16777216
if bF<<12&bG==bG{goto b
}
bH=2
bI=bF>>12<<(uint(bH)%32)
A= *_i32(a,uint32(l0+14208+bI))
bJ=3
bK=4
bL=base.I32_div_s(A,bK)
bM=A-bL<<(uint(bH)%32)
if bM==bJ{goto x
}
B=bM
y:if bD!=0{goto z
}
C= *_i32(a,uint32(bI+(l0+14272)))
bO=3
bP=4
bQ=base.I32_div_s(C,bP)
bR=C-bQ<<2
if bR==bO{goto A
}
D=bR
B:bS=bQ
bT=D
E=base.B2i32(uint32(C+bO)<7)&base.B2i32(D==0)
C:if base.B2i32(uint32(A+bJ)<7)&base.B2i32(B==0)&E!=0{goto b
}
bU=0
bV=16
de= *_i32(a,uint32(n)+12)
bW=de-k
if bV<bW{goto D
}
bX=bW
E:bY=16
df= *_i32(a,uint32(n)+16)
bZ=df-g
if bY<bZ{goto F
}
b0=bZ
G:b1=2
dg= *_i32(a,uint32(n)+36)
o=bU
p=bU
F=k<<(uint(b1)%32)
H:if p<bX{goto I
}
*_i32(a,uint32(b)+608)=o
if o==0{goto b
}
b7=0
d=b7
h=l1+24
r=b7
J:if d==z<<2{goto a
}
if d==0{goto c
}
if E==0{goto c
}
*_i32(a,uint32(d+b))=0
K:d=d+4
h=h+1336
r=r+1
goto J
t:c8= *_i32(a,uint32(l0)+484)
bB=c<<4
g=bB
bC=base.B2i32(c8==bB+16)
goto u
v:z=1
goto w
x:B=bK
goto y
z:bN=0
bS=bN
bT=bN
E=1
goto C
A:D=bP
goto B
D:bX=bV
goto E
F:b0=bY
goto G
I:dh=int32(uint32(p)>>1)
G=dg+g<<(uint(b1)%32)
l=o
q=0
L:if b0<=q{goto M
}
b2=2
b3= *_i32(a,uint32(n)+44)
H=b3*F
I=b2
N:if I==0{b6=l
goto d
}
b4=H+G
di= *_i32(a,uint32(b4))
dj=int32(*_u8(a,uint32(di)+132))
if dj==0{goto e
}
dk= *_i32(a,uint32(b4+4))
dl=int32(*_u8(a,uint32(dk)+132))
if dl==0{goto e
}
H=H+b3<<(uint(b2)%32)
I=I-1
goto N
M:o=l
p=p+2
F=F+8
goto H
d:G=G+8
l=b6
q=q+2
goto L
O:J=1
b5=y+l<<(uint(J)%32)
dm=int32(uint32(q)>>(uint(J)%32))
*_u8(a,uint32(b5)+1)=uint8(dm)
*_u8(a,uint32(b5))=uint8(dh)
b6=l+J
goto d
e:goto O
c:if d!=0{goto P
}
b8=B
Q: *_i32(a,uint32(b)+604)=b8
if d!=0{goto R
}
b9=bL
S: *_i32(a,uint32(b)+600)=b9
ca= *_i32(a,uint32(h))
*_i32(a,uint32(b)+564)=ca
cb=4
K= *_i32(a,uint32(h+cb))
*_i32(a,uint32(b)+44)=K
L= *_i32(a,uint32(h+20))
*_i32(a,uint32(b)+2660)=L
cc= *_i32(a,uint32(h-cb))
*_i32(a,uint32(b)+560)=cc
cd=2
N=cd-ca
*_i32(a,uint32(b)+572)=N
O=k<<(uint(N)%32)
*_i32(a,uint32(b)+2668)=O
P=cd-cc
*_i32(a,uint32(b)+568)=P
ce=g<<(uint(P)%32)
*_i32(a,uint32(b)+2664)=ce
cf=0
cg=d+b
ch= *_i32(a,uint32(cg))
if ch!=0{goto T
}
s= -8
U:ci=16
Q= *_i32(a,uint32(l0)+484)
cj=Q-g
if ci<=cj{goto V
}
ck=cj
W:e=ck<<(uint(P)%32)
cl=16
cm= *_i32(a,uint32(l0)+480)
cn=cm-k
if cl<=cn{goto X
}
co=cn
Y:i=co<<(uint(N)%32)
cp=2
cq=int32(int64(i)+int64(cp))
cr=15
t=16
dn=base.I32_div_s(Q+cr,t)
do=base.I32_div_s(cm+cr,t)
cs=b+t+d
if d!=0{goto Z
}
ct=cf
aa:R= *_i32(a,uint32(cs+t))
S= *_i32(a,uint32(cs+4))
f= *_i32(a,uint32(b)+16)
cu=1
cv=f+s<<(uint(cu)%32)+592
cw=144
cx=int32(int64(s)+int64(ce))
u=dn-cu
if c==u{goto ab
}
cy=int32(int64(e)+int64(int32(8)))
ac:cz=cy-s
dr= *_i32(a,uint32(l0)+uint32(_consts[261]))
ds=int32(*_u8(a,uint32(dr)+76))
if ds!=0{goto ad
}
Fn26884(m,cv,cw,K,O,cx,L,i,cz)
a=m.M
ae:j=(Q<<(uint(cp)%32)+12)& -16>>(uint(ct)%32)
v=f+cq*288
cA=v+16
T=do-1
if T<=l5{goto af
}
du= *_i32(a,uint32(b)+2664)
cD=0
if cD<e{goto ag
}
cE=cD
ah:Y=cA
Z=R+du<<1
aa=0
ai:if aa==2{goto aj
}
ab=Z
ac=cE
ad=Y
ak:if ac!=0{goto al
}
Y=Y+288
Z=Z+j<<1
aa=aa+1
goto ai
P:b8=bT
goto Q
R:b9=bS
goto S
T:s=cf
goto U
V:ck=ci
goto W
X:co=cl
goto Y
Z:dp= *_i32(a,uint32(l0)+uint32(_consts[261]))
dq= *_i32(a,uint32(dp)+96)
ct=dq
goto aa
ab:cy=e
goto ac
ad:Fn26885(m,cv,cw,K,O,cx,L,i,cz)
a=m.M
goto ae
f:w=e<<1
cH=v+w+16
dz=base.B2i32(u<=c)
if u<=c{goto g
}
if T<=l5{goto g
}
dA= *_i32(a,uint32(b)+2664)
ao=cH
ap=R+dA<<1+w
aq=0
am:if aq==2{goto h
}
ar=ap
as=8
at=ao
an:if as!=0{goto ao
}
ao=ao+288
ap=ap+j<<1
aq=aq+1
goto am
i:ak=v
al=0
ap:if al==2{goto f
}
am=8
an=ak
aq:if am!=0{goto ar
}
ak=ak+288
al=al+1
goto ap
af:cB=0
if cB<e{goto as
}
cC=cB
at:U=cA
V=0
au:if V==2{goto i
}
W=cC
X=U
av:if W!=0{goto aw
}
U=U+288
V=V+1
goto au
as:cC=e
goto at
aw:dt=16384
*_u16(a,uint32(X))=uint16(dt)
W=W-1
X=X+2
goto av
aj:if c==0{goto i
}
dw= *_i32(a,uint32(b)+2664)
ae=v
af=R+dw<<1-16
ag=0
ax:if ag==2{goto f
}
ah=af
ai=8
aj=ae
ay:if ai!=0{goto az
}
ae=ae+288
af=af+j<<1
ag=ag+1
goto ax
ag:cE=e
goto ah
al:dv=int32(*_u16(a,uint32(ab)))
*_u16(a,uint32(ad))=uint16(dv)
cF=2
ab=ab+cF
ac=ac-1
ad=ad+cF
goto ak
az:dx=int32(*_u16(a,uint32(ah)))
*_u16(a,uint32(aj))=uint16(dx)
cG=2
ah=ah+cG
ai=ai-1
aj=aj+cG
goto ay
ar:dy=16384
*_u16(a,uint32(an))=uint16(dy)
am=am-1
an=an+2
goto aq
h:cJ=f+16
if l5<=0{goto aA
}
dE= *_i32(a,uint32(b)+2664)
cM=0
if cM<e{goto aB
}
cN=cM
aC:aC=cJ
aD=S+dE<<1
aE=0
aD:if aE==2{goto aE
}
aF=aD
aG=cN
aH=aC
aF:if aG!=0{goto aG
}
aC=aC+288
aD=aD+j<<1
aE=aE+1
goto aD
g:au=cH
av=0
aH:if av==2{goto h
}
aw=8
ax=au
aI:if aw!=0{goto aJ
}
au=au+288
av=av+1
goto aH
ao:dB=int32(*_u16(a,uint32(ar)))
*_u16(a,uint32(at))=uint16(dB)
cI=2
ar=ar+cI
as=as-1
at=at+cI
goto an
aJ:dC=16384
*_u16(a,uint32(ax))=uint16(dC)
aw=aw-1
ax=ax+2
goto aI
j:cQ=f+w
aS=cQ+16
if l5<=0{goto k
}
if u<=c{goto k
}
dJ= *_i32(a,uint32(b)+2664)
aT=aS
aU=S+dJ<<1+w
aV=0
aK:if aV==2{goto l
}
aW=aU
aX=8
aY=aT
aL:if aX!=0{goto aM
}
aT=aT+288
aU=aU+j<<1
aV=aV+1
goto aK
m:aO=f
aP=0
aN:if aP==2{goto j
}
aQ=8
aR=aO
aO:if aQ!=0{goto aP
}
aO=aO+288
aP=aP+1
goto aN
aA:cK=0
if cK<e{goto aQ
}
cL=cK
aR:ay=cJ
az=0
aS:if az==2{goto m
}
aA=cL
aB=ay
aT:if aA!=0{goto aU
}
ay=ay+288
az=az+1
goto aS
aQ:cL=e
goto aR
aU:dD=16384
*_u16(a,uint32(aB))=uint16(dD)
aA=aA-1
aB=aB+2
goto aT
aE:if c==0{goto m
}
dG= *_i32(a,uint32(b)+2664)
aI=f
aJ=S+dG<<1-16
aK=0
aV:if aK==2{goto j
}
aL=aJ
aM=8
aN=aI
aW:if aM!=0{goto aX
}
aI=aI+288
aJ=aJ+j<<1
aK=aK+1
goto aV
aB:cN=e
goto aC
aG:dF=int32(*_u16(a,uint32(aF)))
*_u16(a,uint32(aH))=uint16(dF)
cO=2
aF=aF+cO
aG=aG-1
aH=aH+cO
goto aF
aX:dH=int32(*_u16(a,uint32(aL)))
*_u16(a,uint32(aN))=uint16(dH)
cP=2
aL=aL+cP
aM=aM-1
aN=aN+cP
goto aW
aP:dI=16384
*_u16(a,uint32(aR))=uint16(dI)
aQ=aQ-1
aR=aR+2
goto aO
l:if l5==T{goto aY
}
a3=cq
aZ:if ch==0{goto a0
}
dM= *_i32(a,uint32(d+l3))
a4=a3+2
a5=0
if a5<a4{goto a1
}
cS=a5
a2:a6=f
a7=dM
a8=a5
a3:if a8==cS{goto a4
}
a9=a7
ba=8
bb=a6
a5:if ba!=0{goto a6
}
a6=a6+288
a7=a7+16
a8=a8+1
goto a3
k:aZ=aS
a0=0
a7:if a0==2{goto l
}
a1=8
a2=aZ
a8:if a1!=0{goto a9
}
aZ=aZ+288
a0=a0+1
goto a7
aM:dK=int32(*_u16(a,uint32(aW)))
*_u16(a,uint32(aY))=uint16(dK)
cR=2
aW=aW+cR
aX=aX-1
aY=aY+cR
goto aL
a9:dL=16384
*_u16(a,uint32(a2))=uint16(dL)
a1=a1-1
a2=a2+2
goto a8
aY:a3=i
goto aZ
n:dO= *_i32(a,uint32(d+l3))
bd=0
if bd<bc{goto ba
}
cU=bd
bb:be=dO
bf=cQ
bg=bd
bc:if bg==cU{goto bd
}
bh=bf
bi=8
bj=be
be:if bi!=0{goto bf
}
be=be+16
bf=bf+288
bg=bg+1
goto bc
a0:bc=a3+2
goto n
a4:bc=a4
goto n
a1:cS=a4
goto a2
a6:dN=int32(*_u16(a,uint32(a9)))
*_u16(a,uint32(bb))=uint16(dN)
cT=2
a9=a9+cT
ba=ba-1
bb=bb+cT
goto a5
bd:dQ= *_i32(a,uint32(b)+580)
if dQ!=0{goto bg
}
bh:dS= *_i32(a,uint32(b)+588)
if dS!=0{goto bi
}
bj:dU= *_i32(a,uint32(b)+2664)
dV= *_i32(a,uint32(b)+44)
bu= *_i32(a,uint32(b)+2660)
dW= *_i32(a,uint32(b)+2668)
c0=dU+(dV+bu*dW)
dX= *_i32(a,uint32(l0)+uint32(_consts[261]))
dY=int32(*_u8(a,uint32(dX)+76))
if dY!=0{goto bk
}
c2=0
d7= *_i32(a,uint32(b)+16)
d8= *_i32(a,uint32(b)+560)
d9= *_i32(a,uint32(b)+564)
ea= *_i32(a,uint32(b)+608)
eb= *_i32(a,uint32(b)+600)
ec= *_i32(a,uint32(b)+604)
ed= *_i32(a,uint32(b)+592)
ee= *_i32(a,uint32(b)+596)
Fn26880(m,c0,c2,bu,d7+592,d8,d9,bA,c2,bz,r,y,ea,eb,ec,ed,ee)
a=m.M
bl: *_i32(a,uint32(cg))=1
goto K
ba:cU=bc
goto bb
bf:dP=int32(*_u16(a,uint32(bh)))
*_u16(a,uint32(bj))=uint16(dP)
cV=2
bh=bh+cV
bi=bi-1
bj=bj+cV
goto be
bg:cW=int32(int64(i)+int64(int32(4)))
bk=0
if bk<cW{goto bm
}
cX=bk
bn:bl=f
bm=bk
bo:if bm==cX{goto bh
}
bn=8
bo=bl
bp:if bn!=0{goto bq
}
bl=bl+288
bm=bm+1
goto bo
bm:cX=cW
goto bn
bq:dR=16384
*_u16(a,uint32(bo))=uint16(dR)
bn=bn-1
bo=bo+2
goto bp
bi:cY=int32(int64(i)+int64(int32(4)))
bp=0
if bp<cY{goto br
}
cZ=bp
bs:bq=aS
br=bp
bt:if br==cZ{goto bj
}
bs=8
bt=bq
bu:if bs!=0{goto bv
}
bq=bq+288
br=br+1
goto bt
br:cZ=cY
goto bs
bv:dT=16384
*_u16(a,uint32(bt))=uint16(dT)
bs=bs-1
bt=bt+2
goto bu
bk:c1=0
dZ= *_i32(a,uint32(b)+16)
d0= *_i32(a,uint32(b)+560)
d1= *_i32(a,uint32(b)+564)
d2= *_i32(a,uint32(b)+608)
d3= *_i32(a,uint32(b)+600)
d4= *_i32(a,uint32(b)+604)
d5= *_i32(a,uint32(b)+592)
d6= *_i32(a,uint32(b)+596)
Fn26880(m,c1,c0<<1,bu,dZ+592,d0,d1,bA,c1,bz,r,y,d2,d3,d4,d5,d6)
a=m.M
goto bl
}
func Fn30279(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aX,b,aq,aY,aZ,a0,ar,c,as,a1,a2,a3,at,a4,a5,au int32
var a6,v,d,e,w,O,av,a7,a8,f,x,P,aw,a9,ba,g int32
var y,Q,ax,bb,bc,h,z,R,ay,bd,be,i,A,S,az,bf int32
var bg,j,B,T,aA,bh,bi,k,C,U,aB,bj,bk,l,D,V int32
var aC,bl,bm,n,E,W,aD,bn,bo,o,F,X,aE,bp,bq,p int32
var G,Y,aF,br,bs,q,H,Z,aG,bt,bu,r,I,aa,aH,bv int32
var bw,s,J,ab,aI,bx,by,t,K,ac,aJ,bz,bA,ad,bB,ae int32
var af,L,ag,u,ah,ai,aj,aK,aL,aM,aN,ak,aO,al,aP,bC int32
var bD,aQ,bE,bF,aR,aS,aT,am,an,ao,aU,N,bG,aV,bH,bI int32
var bJ,bK,ap,aW int32
aX=m.G0
b=aX-1312
m.G0=b
if 4<=uint32(l2){goto r
}
s:if l1!=0{goto t
}
ar=104
u:c= *_i32(a,uint32(l0+ar+l2<<2))
if c==0{goto v
}
w:at= *_i32(a,uint32(l3))
if at==0{goto x
}
v=at
y:d=int32(*_u8(a,uint32(c)+1))
if d==0{goto z
}
if d==0{e=d
goto b
}
base.MemoryFill(m,b+1040,int32(1),d)
e=d
b:w=int32(*_u8(a,uint32(c)+2))
O=e+w
if 257<=uint32(O){goto A
}
B:if w==0{goto C
}
if w==0{f=O
goto c
}
base.MemoryFill(m,b+1040+e,int32(2),w)
f=O
c:x=int32(*_u8(a,uint32(c)+3))
P=f+x
if 257<=P{goto D
}
E:if x==0{goto F
}
if x==0{g=P
goto d
}
base.MemoryFill(m,b+1040+f,int32(3),x)
g=P
d:y=int32(*_u8(a,uint32(c)+4))
Q=g+y
if 257<=Q{goto G
}
H:if y==0{goto I
}
if y==0{h=Q
goto e
}
base.MemoryFill(m,b+1040+g,int32(4),y)
h=Q
e:z=int32(*_u8(a,uint32(c)+5))
R=h+z
if 257<=R{goto J
}
K:if z==0{goto L
}
if z==0{i=R
goto f
}
base.MemoryFill(m,b+1040+h,int32(5),z)
i=R
f:A=int32(*_u8(a,uint32(c)+6))
S=i+A
if 257<=S{goto M
}
N:if A==0{goto O
}
if A==0{j=S
goto g
}
base.MemoryFill(m,b+1040+i,int32(6),A)
j=S
g:B=int32(*_u8(a,uint32(c)+7))
T=j+B
if 257<=T{goto P
}
Q:if B==0{goto R
}
if B==0{k=T
goto h
}
base.MemoryFill(m,b+1040+j,int32(7),B)
k=T
h:C=int32(*_u8(a,uint32(c)+8))
U=k+C
if 257<=U{goto S
}
T:if C==0{goto U
}
if C==0{l=U
goto i
}
base.MemoryFill(m,b+1040+k,int32(8),C)
l=U
i:D=int32(*_u8(a,uint32(c)+9))
V=l+D
if 257<=V{goto V
}
W:if D==0{goto X
}
if D==0{n=V
goto j
}
base.MemoryFill(m,b+1040+l,int32(9),D)
n=V
j:E=int32(*_u8(a,uint32(c)+10))
W=n+E
if 257<=W{goto Y
}
Z:if E==0{goto aa
}
if E==0{o=W
goto k
}
base.MemoryFill(m,b+1040+n,int32(10),E)
o=W
k:F=int32(*_u8(a,uint32(c)+11))
X=o+F
if 257<=X{goto ab
}
ac:if F==0{goto ad
}
if F==0{p=X
goto l
}
base.MemoryFill(m,b+1040+o,int32(11),F)
p=X
l:G=int32(*_u8(a,uint32(c)+12))
Y=p+G
if 257<=Y{goto ae
}
af:if G==0{goto ag
}
if G==0{q=Y
goto m
}
base.MemoryFill(m,b+1040+p,int32(12),G)
q=Y
m:H=int32(*_u8(a,uint32(c)+13))
Z=q+H
if 257<=Z{goto ah
}
ai:if H==0{goto aj
}
if H==0{r=Z
goto n
}
base.MemoryFill(m,b+1040+q,int32(13),H)
r=Z
n:I=int32(*_u8(a,uint32(c)+14))
aa=r+I
if 257<=aa{goto ak
}
al:if I==0{goto am
}
if I==0{s=aa
goto o
}
base.MemoryFill(m,b+1040+r,int32(14),I)
s=aa
o:J=int32(*_u8(a,uint32(c)+15))
ab=s+J
if 257<=ab{goto an
}
ao:if J==0{goto ap
}
if J==0{t=ab
goto p
}
base.MemoryFill(m,b+1040+s,int32(15),J)
t=ab
p:K=int32(*_u8(a,uint32(c)+16))
ac=t+K
if 257<=ac{goto aq
}
ar:if K!=0{goto as
}
ad=t
at:bB=0
*_u8(a,uint32(b+1040+ad))=uint8(bB)
ae=int32(*_u8(a,uint32(b)+1040))
if ae!=0{goto au
}
av:base.MemoryFill(m,v,int32(0),int32(1280))
if l1!=0{goto aw
}
aS=255
ax:if 0<ad{goto ay
}
az:m.G0=b+1312
return
r:aq= *_i32(a,uint32(l0))
*_i32(a,uint32(aq)+24)=l2
*_i32(a,uint32(aq)+20)=50
aY= *_i32(a,uint32(l0))
aZ= *_i32(a,uint32(aY))
m.T0[aZ].(func(*base.Module,int32))(m,l0)
a=m.M
a0=m.ExcPending
if a0==0{goto s
}
a:return
t:ar=88
goto u
v:as= *_i32(a,uint32(l0))
*_i32(a,uint32(as)+24)=l2
*_i32(a,uint32(as)+20)=50
a1= *_i32(a,uint32(l0))
a2= *_i32(a,uint32(a1))
m.T0[a2].(func(*base.Module,int32))(m,l0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto w
x:a4= *_i32(a,uint32(l0)+4)
a5= *_i32(a,uint32(a4))
au=m.T0[a5].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,1280)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(l3))=au
v=au
goto y
z:e=0
goto b
A:av= *_i32(a,uint32(l0))
*_i32(a,uint32(av)+20)=8
a7= *_i32(a,uint32(av))
m.T0[a7].(func(*base.Module,int32))(m,l0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto B
C:f=e
goto c
D:aw= *_i32(a,uint32(l0))
*_i32(a,uint32(aw)+20)=8
a9= *_i32(a,uint32(aw))
m.T0[a9].(func(*base.Module,int32))(m,l0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto E
F:g=f
goto d
G:ax= *_i32(a,uint32(l0))
*_i32(a,uint32(ax)+20)=8
bb= *_i32(a,uint32(ax))
m.T0[bb].(func(*base.Module,int32))(m,l0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto H
I:h=g
goto e
J:ay= *_i32(a,uint32(l0))
*_i32(a,uint32(ay)+20)=8
bd= *_i32(a,uint32(ay))
m.T0[bd].(func(*base.Module,int32))(m,l0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto K
L:i=h
goto f
M:az= *_i32(a,uint32(l0))
*_i32(a,uint32(az)+20)=8
bf= *_i32(a,uint32(az))
m.T0[bf].(func(*base.Module,int32))(m,l0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto N
O:j=i
goto g
P:aA= *_i32(a,uint32(l0))
*_i32(a,uint32(aA)+20)=8
bh= *_i32(a,uint32(aA))
m.T0[bh].(func(*base.Module,int32))(m,l0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto Q
R:k=j
goto h
S:aB= *_i32(a,uint32(l0))
*_i32(a,uint32(aB)+20)=8
bj= *_i32(a,uint32(aB))
m.T0[bj].(func(*base.Module,int32))(m,l0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto T
U:l=k
goto i
V:aC= *_i32(a,uint32(l0))
*_i32(a,uint32(aC)+20)=8
bl= *_i32(a,uint32(aC))
m.T0[bl].(func(*base.Module,int32))(m,l0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto W
X:n=l
goto j
Y:aD= *_i32(a,uint32(l0))
*_i32(a,uint32(aD)+20)=8
bn= *_i32(a,uint32(aD))
m.T0[bn].(func(*base.Module,int32))(m,l0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto Z
aa:o=n
goto k
ab:aE= *_i32(a,uint32(l0))
*_i32(a,uint32(aE)+20)=8
bp= *_i32(a,uint32(aE))
m.T0[bp].(func(*base.Module,int32))(m,l0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto ac
ad:p=o
goto l
ae:aF= *_i32(a,uint32(l0))
*_i32(a,uint32(aF)+20)=8
br= *_i32(a,uint32(aF))
m.T0[br].(func(*base.Module,int32))(m,l0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto af
ag:q=p
goto m
ah:aG= *_i32(a,uint32(l0))
*_i32(a,uint32(aG)+20)=8
bt= *_i32(a,uint32(aG))
m.T0[bt].(func(*base.Module,int32))(m,l0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto ai
aj:r=q
goto n
ak:aH= *_i32(a,uint32(l0))
*_i32(a,uint32(aH)+20)=8
bv= *_i32(a,uint32(aH))
m.T0[bv].(func(*base.Module,int32))(m,l0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto al
am:s=r
goto o
an:aI= *_i32(a,uint32(l0))
*_i32(a,uint32(aI)+20)=8
bx= *_i32(a,uint32(aI))
m.T0[bx].(func(*base.Module,int32))(m,l0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto ao
ap:t=s
goto p
aq:aJ= *_i32(a,uint32(l0))
*_i32(a,uint32(aJ)+20)=8
bz= *_i32(a,uint32(aJ))
m.T0[bz].(func(*base.Module,int32))(m,l0)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto ar
as:if K!=0{goto aA
}
aB:ad=ac
goto at
aA:base.MemoryFill(m,b+1040+t,int32(16),K)
goto aB
au:af=0
L=0
ag=ae
u=base.I32_extend8_s(ae)
aC:if base.I32_extend8_s(ag)==u{goto aD
}
ak=af
aO=L
al=ag
aE:if int32(1)<<(uint(u)%32)<=ak{goto aF
}
aG:aQ=1
if al&255!=0{af=ak<<(uint(aQ)%32)
L=aO
ag=al
u=u+aQ
goto aC
}
goto av
aD:ah=af
ai=b+L<<2
aj=L
aH: *_i32(a,uint32(ai))=ah
aK=1
aL=ah+aK
aM=aj+aK
aN=int32(*_i8(a,uint32(aj+(b+1040|1))))
if u==aN{ah=aL
ai=ai+4
aj=aM
goto aH
}
ak=aL
aO=aM
al=aN
goto aE
aF:aP= *_i32(a,uint32(l0))
*_i32(a,uint32(aP)+20)=8
bC= *_i32(a,uint32(aP))
m.T0[bC].(func(*base.Module,int32))(m,l0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto aG
aw:bE= *_i32(a,uint32(l0)+332)
bF= *_i32(a,uint32(bE)+20)
if bF!=0{goto aI
}
aR=15
aJ:aS=aR
goto ax
aI:aR=16
goto aJ
ay:aT=v+1024
am=c+17
an=b
ao=b+1040
aU=ac
aK:N=int32(*_u8(a,uint32(am)))
if uint32(N)<=uint32(aS){goto aL
}
q:aV= *_i32(a,uint32(l0))
*_i32(a,uint32(aV)+20)=8
bH= *_i32(a,uint32(aV))
m.T0[bH].(func(*base.Module,int32))(m,l0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
aM:bJ=int32(*_u8(a,uint32(ao)))
*_u8(a,uint32(N+aT))=uint8(bJ)
bK= *_i32(a,uint32(an))
*_i32(a,uint32(v+N<<2))=bK
ap=1
aW=aU-ap
if aW!=0{am=am+ap
an=an+4
ao=ao+ap
aU=aW
goto aK
}
goto az
aL:bG=int32(*_u8(a,uint32(N+aT)))
if bG==0{goto aM
}
goto q
goto q
}
func Fn31008(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,av,aw,ax,b,n,k,ay,o,az,x,aA,R,p,aB,g int32
var l,h,aC,S,aD,aE,T,aF,aG,aH,U,aI,aJ,aK,y,aL int32
var aM,aN,V,e,d,i,j,W,aO,aP,aQ,aR,aS,aT,aU,aV int32
var X,aW,aX,aY,aZ,Y,a0,a1,Z,a2,a3,f,a4,a5,a6,aa int32
var z,a7,a8,ab,A,ac,a9,ad,ba,ae,bb,bc,bd,be,bf,bg int32
var af,ag,ah,ai,aj,ak,B,bh,bi,bj,bk,al,bl,bm,bn,bo int32
var bp,bq,am,br,C,q,r,s,bs,bt,an,D,ao,ap,bu,t int32
var u,aq,bv,ar,bw,bx,by,bz,E,bA,bB,bC,bD,bE,bF,F int32
var bG,as,v,bH,bI,bJ,bK,bL,G,bM,bN,bO,bP,bQ,bR,H int32
var bS,bT,bU,bV,bW,bX,I,bY,bZ,b0,b1,b2,b3,J,b4,b5 int32
var b6,b7,b8,b9,K,ca,cb,cc,cd,ce,cf,at,cg,ch,ci,cj int32
var ck,cl,cm,cn,L,co,cp,cq,cr,cs,ct,N,cu,cv,O,cw int32
var cx,P,cy,cz,cA,cB,cC,cD,Q,cE,cF,cG,cH,cI,cJ,au int32
var cK,cL,c int32
w=0
av=m.G0
aw=m.G4
if av-aw<65536{goto l
}
ax=m.G0
b=ax-16
m.G0=b
n= *_i32(a,uint32(l1)+16)
k= *_i32(a,uint32(l1)+8)
ay= *_i32(a,uint32(l1))
o= *_i32(a,uint32(l0)+492)
az= *_i32(a,uint32(l1)+36)
x=m.T0[az].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if x<0{goto m
}
R=(k-ay)>>3
if x<R{goto n
}
p=R
o:if p==0{goto c
}
aB= *_i32(a,uint32(l1)+12)
if aB!=0{goto c
}
g=l1+248
l=l1+152
h=l1+200
aC= *_i32(a,uint32(l1)+148)
if aC==0{goto p
}
q:aM= *_i32(a,uint32(l1)+28)
m.T0[aM].(func(*base.Module,int32))(m,l1)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
V= *_i32(a,uint32(l1))
if uint32(k)<=uint32(V){goto r
}
e=V
d=w
i=w
j=w
s:W=e+3
if uint32(k)<=uint32(W){goto d
}
aO=int32(*_u8(a,uint32(W)))
switch aO{case 0,9,10,12,13,32,37,40,41,47,60,62,91,93,123,125:goto t
default:}
d:aU= *_i32(a,uint32(l1)+32)
m.T0[aU].(func(*base.Module,int32))(m,l1)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
X= *_i32(a,uint32(l1))
if uint32(k)<=uint32(X){goto u
}
aW= *_i32(a,uint32(l1)+12)
if aW!=0{goto c
}
aX=int32(*_u8(a,uint32(e)))
if aX!=47{q=d
r=i
s=j
goto f
}
if uint32(k)<=uint32(e+2){goto h
}
aY= *_i32(a,uint32(l0)+128)
aZ= *_i32(a,uint32(aY)+52)
Y= *_i32(a,uint32(l1)+8)
a0= *_i32(a,uint32(l1)+28)
m.T0[a0].(func(*base.Module,int32))(m,l1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Z= *_i32(a,uint32(l1))
if uint32(Y)<=uint32(Z){goto g
}
a2=int32(*_u8(a,uint32(Z)))
if 9<uint32((a2-48)&255){goto g
}
a3= *_i32(a,uint32(l1)+36)
f=m.T0[a3].(func(*base.Module,int32)int32)(m,l1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *_i32(a,uint32(l1)+32)
m.T0[a5].(func(*base.Module,int32))(m,l1)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if f<0{goto g
}
aa= *_i32(a,uint32(l1))
z=aa+1
if f<Y-z{goto v
}
g:if aZ!=0{goto c
}
*_i32(a,uint32(l1)+12)=3
c:m.G0=b+16
return
l:base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(l1)+12)=c
goto c
a:return
m:c=3
goto b
n:p=x
goto o
p:S=p+6
aD= *_i32(a,uint32(o))
aE= *_i32(a,uint32(aD))
T=m.T0[aE].(func(*base.Module,int32,int32,int32)int32)(m,h,S,n)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if T!=0{c=T
goto b
}
aG= *_i32(a,uint32(o))
aH= *_i32(a,uint32(aG))
U=m.T0[aH].(func(*base.Module,int32,int32,int32)int32)(m,l,S,n)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if U!=0{c=U
goto b
}
aJ= *_i32(a,uint32(o))
aK= *_i32(a,uint32(aJ))
y=m.T0[aK].(func(*base.Module,int32,int32,int32)int32)(m,g,4,n)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(b)+12)=y
if y!=0{c=y
goto b
}
goto q
r:c=3
goto b
i: *_i32(a,uint32(l1)+148)=t
if aq&255!=0{goto w
}
ch=int32(*(*uint8)(unsafe.Add(a,_consts[262])))
*_u8(a,uint32(b)+8)=uint8(ch)
ci= *(*int32)(unsafe.Add(a,_consts[263]))
*_i32(a,uint32(b)+4)=ci
cj= *_i32(a,uint32(l1)+172)
ck= *_i32(a,uint32(cj))
cl= *_i32(a,uint32(l1)+176)
cm= *_i32(a,uint32(cl))
cn= *_i32(a,uint32(l1)+288)
L=m.T0[cn].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,0,ck,cm)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
*_i32(a,uint32(b)+12)=L
if L!=0{c=L
goto b
}
cp= *_i32(a,uint32(l1)+220)
cq= *_i32(a,uint32(cp))
cr= *_i32(a,uint32(l1)+224)
cs= *_i32(a,uint32(cr))
ct= *_i32(a,uint32(l1)+288)
N=m.T0[ct].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,1,cq,cs)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
*_i32(a,uint32(b)+12)=N
if N!=0{c=N
goto b
}
cv= *_i32(a,uint32(l1)+192)
O=m.T0[cv].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,0,8867835,8)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
*_i32(a,uint32(b)+12)=O
if O!=0{c=O
goto b
}
cx= *_i32(a,uint32(l1)+240)
P=m.T0[cx].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,0,b+4,5)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
*_i32(a,uint32(b)+12)=P
if P!=0{c=P
goto b
}
cz= *_i32(a,uint32(l1)+268)
cA= *_i32(a,uint32(cz))
cB= *_i32(a,uint32(l1)+272)
cC= *_i32(a,uint32(cB))
cD= *_i32(a,uint32(l1)+192)
Q=m.T0[cD].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,t,cA,cC)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
*_i32(a,uint32(b)+12)=Q
if Q!=0{c=Q
goto b
}
cF= *_i32(a,uint32(l1)+268)
cG= *_i32(a,uint32(cF)+4)
cH= *_i32(a,uint32(l1)+272)
cI= *_i32(a,uint32(cH)+4)
cJ= *_i32(a,uint32(l1)+240)
au=m.T0[cJ].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,t,cG,cI)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if au!=0{c=au
goto b
}
cL= *_i32(a,uint32(l1)+148)
*_i32(a,uint32(l1)+148)=cL+1
goto c
e:bu= *_i32(a,uint32(b)+12)
c=bu
goto b
h: *_i32(a,uint32(b)+12)=3
goto e
x:if D!=0{t=D
u=ao
aq=ap
goto i
}
c=3
goto b
j:goto x
t:aP=int32(*_u8(a,uint32(e)))
switch aP-100{case 0:goto y
case 1:default:goto d
}
aS=int32(*_u8(a,uint32(e)+1))
if aS!=110{goto d
}
aT=int32(*_u8(a,uint32(e)+2))
if aT==100{D=d
ao=i
ap=j
goto j
}
goto d
y:aQ=int32(*_u8(a,uint32(e)+1))
if aQ!=101{goto d
}
aR=int32(*_u8(a,uint32(e)+2))
if aR!=102{goto d
}
if d==0{goto d
}
t=d
u=i
aq=j
goto i
u:c=3
goto b
f:bs= *_i32(a,uint32(l1)+28)
m.T0[bs].(func(*base.Module,int32))(m,l1)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
an= *_i32(a,uint32(l1))
if uint32(an)<uint32(k){e=an
d=q
i=r
j=s
goto s
}
D=q
ao=r
ap=s
goto j
v: *_i32(a,uint32(l1))=f+aa+1
a7= *_i32(a,uint32(l1)+12)
if a7!=0{goto c
}
a8= *_i32(a,uint32(l1)+148)
if a8!=0{q=d
r=i
s=j
goto f
}
ab=1
A=e+ab
ac=X-A
a9= *_i32(a,uint32(l1)+192)
ad=m.T0[a9].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,d,A,ac+ab)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(b)+12)=ad
if ad!=0{goto e
}
ae=d<<2
bb= *_i32(a,uint32(l1)+172)
bc= *_i32(a,uint32(ae+bb))
bd=0
*_u8(a,uint32(bc+ac))=uint8(bd)
be=int32(*_u8(a,uint32(A)))
if be==46{goto z
}
ai=i
aj=j
A:ak= *_i32(a,uint32(l0)+172)
if ak<0{goto k
}
if p+5<=d{goto k
}
if uint32(f)<=uint32(ak){goto h
}
B=Fn30839(m,n,z,f,b+12)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(b)+12)
if bi!=0{goto e
}
bj= *_i32(a,uint32(o)+16)
m.T0[bj].(func(*base.Module,int32,int32,int32))(m,B,f,4330)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
al= *_i32(a,uint32(l0)+172)
bl= *_i32(a,uint32(l1)+240)
bm=m.T0[bl].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,d,B+al,f-al)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(b)+12)=bm
Fn30730(m,n,B)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(b)+12)
C=bp
B:if C!=0{goto e
}
q=d+base.B2i32(C==0)
r=ai
s=aj
goto f
z:bf= *_i32(a,uint32(l1)+172)
bg= *_i32(a,uint32(bf+ae))
af=Fn37990(m,8867835,bg)
a=m.M
if af!=0{goto C
}
ag=1
D:if af!=0{goto E
}
ah=d
F:ai=ah
aj=ag
goto A
C:ag=j
goto D
E:ah=i
goto F
k:bq= *_i32(a,uint32(l1)+240)
am=m.T0[bq].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,d,z,f)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(b)+12)=am
C=am
goto B
w:bv= *_i32(a,uint32(l1)+172)
ar= *_i32(a,uint32(bv))
bw=Fn37990(m,8867835,ar)
a=m.M
if bw==0{goto c
}
bx= *_i32(a,uint32(l1)+176)
by= *_i32(a,uint32(bx))
bz= *_i32(a,uint32(l1)+288)
E=m.T0[bz].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,0,ar,by)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(b)+12)=E
if E!=0{c=E
goto b
}
bB= *_i32(a,uint32(l1)+220)
bC= *_i32(a,uint32(bB))
bD= *_i32(a,uint32(l1)+224)
bE= *_i32(a,uint32(bD))
bF= *_i32(a,uint32(l1)+288)
F=m.T0[bF].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,1,bC,bE)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(b)+12)=F
if F!=0{c=F
goto b
}
as=2
v=u<<(uint(as)%32)
bH= *_i32(a,uint32(l1)+172)
bI= *_i32(a,uint32(v+bH))
bJ= *_i32(a,uint32(l1)+176)
bK= *_i32(a,uint32(bJ+v))
bL= *_i32(a,uint32(l1)+288)
G=m.T0[bL].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,as,bI,bK)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(b)+12)=G
if G!=0{c=G
goto b
}
bN= *_i32(a,uint32(l1)+220)
bO= *_i32(a,uint32(bN+v))
bP= *_i32(a,uint32(l1)+224)
bQ= *_i32(a,uint32(bP+v))
bR= *_i32(a,uint32(l1)+288)
H=m.T0[bR].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,3,bO,bQ)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(b)+12)=H
if H!=0{c=H
goto b
}
bT= *_i32(a,uint32(l1)+268)
bU= *_i32(a,uint32(bT))
bV= *_i32(a,uint32(l1)+272)
bW= *_i32(a,uint32(bV))
bX= *_i32(a,uint32(l1)+192)
I=m.T0[bX].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,u,bU,bW)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
*_i32(a,uint32(b)+12)=I
if I!=0{c=I
goto b
}
bZ= *_i32(a,uint32(l1)+268)
b0= *_i32(a,uint32(bZ)+4)
b1= *_i32(a,uint32(l1)+272)
b2= *_i32(a,uint32(b1)+4)
b3= *_i32(a,uint32(l1)+240)
J=m.T0[b3].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,u,b0,b2)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(b)+12)=J
if J!=0{c=J
goto b
}
b5= *_i32(a,uint32(l1)+268)
b6= *_i32(a,uint32(b5)+8)
b7= *_i32(a,uint32(l1)+272)
b8= *_i32(a,uint32(b7)+8)
b9= *_i32(a,uint32(l1)+192)
K=m.T0[b9].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,0,b6,b8)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
*_i32(a,uint32(b)+12)=K
if K!=0{c=K
goto b
}
cb= *_i32(a,uint32(l1)+268)
cc= *_i32(a,uint32(cb)+12)
cd= *_i32(a,uint32(l1)+272)
ce= *_i32(a,uint32(cd)+12)
cf= *_i32(a,uint32(l1)+240)
at=m.T0[cf].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,0,cc,ce)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if at!=0{c=at
goto b
}
goto c
goto c
}
func Fn31435(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ak,al,am,a8,Y,a9,Z,aa,an,d,z,ao,ab,A int64
var K,ap,l,q,b,c,aq,B,ar,r,L,n,e,ba,bb,bc int32
var bd,as,at,au,av,C,aw,N,ax,ay,ac,h,be,bf,az,ad int32
var bg,D,O,ae,bh,bi,af,bj,bk,bl,aA,aB,aC,aD,E,P int32
var aE,aF,aG,ag,i,bm,bn,s,aH,aI,aJ,t,o,u,v,Q int32
var aK,aL,bo,bp,R,aM,bq,br,aN,S,aO,aP,bs,bt,T,bu int32
var bv,aQ,f,g,w,x,bw,bx,by,aR,aS,aT,aU,F,U,aV int32
var aW,aX,ah,j,bz,bA,G,bB,H,ai,aY,bC,bD,I,bE,bF int32
var bG,aZ,a0,a1,a2,J,V,a3,a4,a5,aj,k,bH,bI,y,p int32
var W,X,a6,a7,bJ,bK int32
ak=0
K= *_i32(a,uint32(l0)+44)
ap=8
l=K>>(uint(ap)%32)
q= *_i32(a,uint32(l0)+12)
b=l2>>(uint(ap)%32)
if base.B2i32(q<=l)&base.B2i32(q<=b)!=0{goto a
}
c= *_i32(a,uint32(l0)+4)
if base.B2i32(l<c)&base.B2i32(b<c)!=0{goto a
}
aq=255
B=K&aq
ar=8
r=l1>>(uint(ar)%32)
L= *_i32(a,uint32(l0)+40)
n=L&aq
e=L>>(uint(ar)%32)
if l!=b{goto g
}
if e!=r{goto g
}
ba= *_i32(a,uint32(l0)+28)
p=ba
W=B
X=n
b:a6=255
a7=l2&a6-W
bJ= *_i32(a,uint32(p)+4)
*_i32(a,uint32(p)+4)=a7+bJ
bK= *_i32(a,uint32(p)+8)
*_i32(a,uint32(p)+8)=bK+(X+l1&a6)*a7
a: *_i32(a,uint32(l0)+44)=l2
*_i32(a,uint32(l0)+40)=l1
return
g:if l2==K{goto n
}
ad=l2-K
if l1==L{goto o
}
al=base.I64_extend_i32_s(ad)
aI=l1-L
am=base.I64_extend_i32_s(aI)
if e!=r{goto p
}
Y=ak
q:if l!=b{goto r
}
Z=ak
s:aJ=8
aa=base.I64_extend_i32_s(ad<<(uint(aJ)%32))
an=base.I64_extend_i32_s(aI<<(uint(aJ)%32))
t=l
o=B
u=e
d=am*base.I64_extend_i32_u(B)-al*base.I64_extend_i32_u(n)
v=n
h:z=d-an
if 0<d{goto i
}
if z<=0{goto i
}
Q= *_i32(a,uint32(l0)+28)
aK=base.I32_wrap_i64(int64(uint64(d*Y)>>32))
aL=aK-o
bo= *_i32(a,uint32(Q)+4)
*_i32(a,uint32(Q)+4)=aL+bo
bp= *_i32(a,uint32(Q)+8)
*_i32(a,uint32(Q)+8)=bp+aL*v
f=t
g=u-1
A=d-aa
w=256
x=aK
c:if f<c{goto j
}
if q<=f{goto j
}
bw= *_i32(a,uint32(l0)+8)
if g<bw{goto t
}
j:bx= *_i32(a,uint32(l0)+24)
G=bx
d: *_i32(a,uint32(l0)+28)=G
if g!=r{t=f
o=x
u=g
d=A
v=w
goto h
}
if f!=b{t=f
o=x
u=g
d=A
v=w
goto h
}
p=G
W=x
X=w
goto b
n:if b<c{goto k
}
if q<=b{goto k
}
bb= *_i32(a,uint32(l0)+8)
if r<bb{goto u
}
k:bc= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+28)=bc
goto a
u:bd= *_i32(a,uint32(l0)+36)
as=bd+(b-c)<<2
at= *_i32(a,uint32(as))
au= *_i32(a,uint32(at))
av= *_i32(a,uint32(l0))
if r<av{goto v
}
C=r
w:if au<=C{goto x
}
ac=as
y:h= *_i32(a,uint32(l0)+32)
be= *_i32(a,uint32(l0)+24)
if h==be{goto z
}
*_i32(a,uint32(l0)+32)=h+16
bf= *_i32(a,uint32(ac))
*_i32(a,uint32(h)+12)=bf
*_i32(a,uint32(h))=C
*_i64(a,uint32(h)+4)=0
*_i32(a,uint32(ac))=h
az=h
A: *_i32(a,uint32(l0)+28)=az
goto a
v:C=av-1
goto w
x:aw=au
N=at
B:if aw==C{az=N
goto A
}
ax= *_i32(a,uint32(N)+12)
ay= *_i32(a,uint32(ax))
if ay<=C{aw=ay
N=ax
goto B
}
ac=N+12
goto y
z: *_i32(a,uint32(l0)+16)=98
*_i32(a,uint32(l0)+28)=h
goto a
C:bB= *_i32(a,uint32(l0)+28)
H=bB
ai=256-B
aY=l
D:bC= *_i32(a,uint32(H)+4)
*_i32(a,uint32(H)+4)=bC+ai
bD= *_i32(a,uint32(H)+8)
*_i32(a,uint32(H)+8)=bD+ai*(n<<1)
I=aY+1
if I<c{goto l
}
if q<=I{goto l
}
bE= *_i32(a,uint32(l0)+8)
if e<bE{goto E
}
l:bF= *_i32(a,uint32(l0)+24)
y=bF
e: *_i32(a,uint32(l0)+28)=y
if I!=b{H=y
ai=256
aY=I
goto D
}
p=y
W=0
X=n
goto b
o:if 0<ad{goto C
}
bg= *_i32(a,uint32(l0)+28)
D=bg
O=l
ae=B
F:bh= *_i32(a,uint32(D)+4)
*_i32(a,uint32(D)+4)=bh-ae
bi= *_i32(a,uint32(D)+8)
*_i32(a,uint32(D)+8)=bi+ae*(0-n<<1)
af=O-1
if O<=c{goto m
}
if q<O{goto m
}
bj= *_i32(a,uint32(l0)+8)
if e<bj{goto G
}
m:bk= *_i32(a,uint32(l0)+24)
s=bk
f: *_i32(a,uint32(l0)+28)=s
aH=256
if af!=b{D=s
O=af
ae=aH
goto F
}
p=s
W=aH
X=n
goto b
G:bl= *_i32(a,uint32(l0)+36)
aA=bl+(af-c)<<2
aB= *_i32(a,uint32(aA))
aC= *_i32(a,uint32(aB))
aD= *_i32(a,uint32(l0))
if e<aD{goto H
}
E=e
I:if aC<=E{goto J
}
ag=aA
K:i= *_i32(a,uint32(l0)+32)
bm= *_i32(a,uint32(l0)+24)
if i==bm{goto L
}
*_i32(a,uint32(l0)+32)=i+16
bn= *_i32(a,uint32(ag))
*_i32(a,uint32(i)+12)=bn
*_i32(a,uint32(i))=E
*_i64(a,uint32(i)+4)=0
*_i32(a,uint32(ag))=i
s=i
goto f
H:E=aD-1
goto I
J:P=aB
aE=aC
M:if E==aE{s=P
goto f
}
aF= *_i32(a,uint32(P)+12)
aG= *_i32(a,uint32(aF))
if aG<=E{P=aF
aE=aG
goto M
}
ag=P+12
goto K
L: *_i32(a,uint32(l0)+16)=98
s=i
goto f
p:a8=base.I64_div_s(int64(4294967295),am)
Y=a8
goto q
r:a9=base.I64_div_s(int64(4294967295),al)
Z=a9
goto s
i:ao=z+aa
if 0<z{goto N
}
if!(ao<=0){R= *_i32(a,uint32(l0)+28)
aM=256-o
bq= *_i32(a,uint32(R)+4)
*_i32(a,uint32(R)+4)=aM+bq
br= *_i32(a,uint32(R)+8)
aN=base.I32_wrap_i64(int64(uint64(0-z*Z)>>32))
*_i32(a,uint32(R)+8)=br+(v+aN)*aM
f=t+1
g=u
A=z
w=aN
x=0
goto c
}
N:ab=d+aa
if ab<0{goto O
}
if!(0<ao){S= *_i32(a,uint32(l0)+28)
aO=base.I32_wrap_i64(int64(uint64(ab*Y)>>32))
aP=aO-o
bs= *_i32(a,uint32(S)+4)
*_i32(a,uint32(S)+4)=aP+bs
bt= *_i32(a,uint32(S)+8)
*_i32(a,uint32(S)+8)=bt+aP*(v+256)
f=t
g=u+1
A=ab
w=0
x=aO
goto c
}
O:T= *_i32(a,uint32(l0)+28)
bu= *_i32(a,uint32(T)+4)
*_i32(a,uint32(T)+4)=bu-o
bv= *_i32(a,uint32(T)+8)
aQ=base.I32_wrap_i64(int64(uint64(0-d*Z)>>32))
*_i32(a,uint32(T)+8)=bv-(v+aQ)*o
f=t-1
g=u
A=d+an
w=aQ
x=256
goto c
t:by= *_i32(a,uint32(l0)+36)
aR=by+(f-c)<<2
aS= *_i32(a,uint32(aR))
aT= *_i32(a,uint32(aS))
aU= *_i32(a,uint32(l0))
if g<aU{goto P
}
F=g
Q:if aT<=F{goto R
}
ah=aR
S:j= *_i32(a,uint32(l0)+32)
bz= *_i32(a,uint32(l0)+24)
if j==bz{goto T
}
*_i32(a,uint32(l0)+32)=j+16
bA= *_i32(a,uint32(ah))
*_i32(a,uint32(j)+12)=bA
*_i32(a,uint32(j))=F
*_i64(a,uint32(j)+4)=0
*_i32(a,uint32(ah))=j
G=j
goto d
P:F=aU-1
goto Q
R:U=aS
aV=aT
U:if F==aV{G=U
goto d
}
aW= *_i32(a,uint32(U)+12)
aX= *_i32(a,uint32(aW))
if aX<=F{U=aW
aV=aX
goto U
}
ah=U+12
goto S
T: *_i32(a,uint32(l0)+16)=98
G=j
goto d
E:bG= *_i32(a,uint32(l0)+36)
aZ=bG+(I-c)<<2
a0= *_i32(a,uint32(aZ))
a1= *_i32(a,uint32(a0))
a2= *_i32(a,uint32(l0))
if e<a2{goto V
}
J=e
W:if a1<=J{goto X
}
aj=aZ
Y:k= *_i32(a,uint32(l0)+32)
bH= *_i32(a,uint32(l0)+24)
if k==bH{goto Z
}
*_i32(a,uint32(l0)+32)=k+16
bI= *_i32(a,uint32(aj))
*_i32(a,uint32(k)+12)=bI
*_i32(a,uint32(k))=J
*_i64(a,uint32(k)+4)=0
*_i32(a,uint32(aj))=k
y=k
goto e
V:J=a2-1
goto W
X:V=a0
a3=a1
aa:if J==a3{y=V
goto e
}
a4= *_i32(a,uint32(V)+12)
a5= *_i32(a,uint32(a4))
if a5<=J{V=a4
a3=a5
goto aa
}
aj=V+12
goto Y
Z: *_i32(a,uint32(l0)+16)=98
y=k
goto e
}
func Fn36552(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int64,l8 int32,l9 int64,l10 int32)int32{a:=m.M
var Z,cG,b,aU,cH,cI,cJ,bt,cK,aV,bu,cL,cM,d,cN,cO int32
var bv,cP,cQ,cR,K,cS,r,F,aW,aX,c,cT,aY,bw,G,H int32
var I,bx,cU,cV,aZ,aa,ab,s,cW,a0,cX,a1,cY,a2,by,bz int32
var p,L,N,O,P,a3,cZ,ac,h,c0,ad,c1,ae,c2,af,ag int32
var c3,t,c4,c5,c6,c7,c8,u,c9,da,db,dc,dd,v,de,df int32
var dg,dh,di,w,dj,ah,i,dk,ai,dl,aj,dm,ak,al,dn,do int32
var dp,dq,dr,ds,dt,du,dv,dw,dx,bA,dy,dz,dA,dB,dC,am int32
var dD,an,j,dE,x,ao,dF,ap,aq,dG,e,ar,as,dH,a4,at int32
var dI,dJ,dK,dL,dM,a5,dN,dO,dP,dQ,dR,a6,dS,dT,dU,dV int32
var dW,a7,bB,bC,bD,bE,bF,Q,a8,au,J,dX,dY,a9,av,aw int32
var y,dZ,ba,d0,bb,d1,bc,bG,bH,q,R,S,T,U,bd,d2 int32
var ax,k,d3,ay,d4,az,d5,aA,aB,d6,z,d7,d8,d9,ea,eb int32
var A,ec,ed,ee,ef,eg,B,eh,ei,ej,ek,el,C,em,aC,l int32
var en,aD,eo,aE,ep,aF,aG,eq,er,es,et,eu,ev,ew,ex,ey int32
var ez,eA,bI,eB,eC,eD,eE,eF,aH,eG,aI,n,eH,D,aJ,eI int32
var aK,aL,eJ,f,aM,aN,eK,be,aO,eL,eM,eN,eO,eP,bf,eQ int32
var eR,eS,eT,eU,bg,eV,eW,eX,eY,eZ,bh,V,e0,bJ,bi,e1 int32
var bK,bL,bM,bj,e2,bk,E,e3,bN,e4,e5,e6,bl,W,aP,bO int32
var bP,X,aQ,aR,bQ,bR,e7,e8,e9,fa,bS,fb,bT,fc,bU,bV int32
var bW,fd,bm,bn,bX,bY,bZ,fe,b0,ff,bo,b1,b2,b3,b4,fg int32
var b5,fh,fi,b6,b7,fj,bp,fk,fl,b8,b9,ca,cb,fm,cc,bq int32
var fn,aS,fo,fp,cd,ce,fq,cf,br,fr,fs,cg,ft,fu,fv,ch int32
var fw,fx,fy,ci,fz,fA,fB,cj,fC,fD,fE,ck,cl,fF,bs,fG int32
var cm,cn,co,fH,cp,cq,cr,cs,o,fI,ct,cu,cv,fJ,cw,g int32
var cx,Y int32
var aT,cy,fK,cz,cA,cB,cC,cD,cE,cF int64
Z=0
cG=m.G0
b=cG-640
m.G0=b
*_i32(a,uint32(b)+56)=l4
*_i32(a,uint32(b)+60)=l3
aU=Fn36487(m,l0)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
switch aU{case 0,15,21,22,23,24,25,32,42:goto n
default:Y=aU
}
c:m.G0=b+640
return Y
n:cI=Fn36506(m,l0,b+60,b+56,1)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
switch cI{case 0,15,21,22,23,24,25,32,42:goto o
default:}
if l0==0{goto p
}
bt= *_i32(a,uint32(l0)+540)
if bt==0{goto q
}
cK= *_i32(a,uint32(bt)+20)
aV=cK
e:Y=aV
goto c
a:return 0
o:bu=Fn36478(m,l0,l1,l2)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if l0==0{goto r
}
cM= *_i32(a,uint32(l0)+40)
d=cM+bu*16800
s:cN= *_i32(a,uint32(d)+128)
cO=int32(*_u8(a,uint32(cN)+1))
bv=int32(*_u16(a,uint32(l0)+1))
cP= *_i32(a,uint32(l0)+28)
if cP!=0{goto t
}
bl=l5
W=l6
aP=Z
bO=bv
u:bP=0
X=base.B2i32(cO&4==bP)|base.B2i32(l10!=bP)
aQ=bv&32
aR= *_i32(a,uint32(b)+56)
bQ= *_i32(a,uint32(b)+60)
if bO&2!=0{goto v
}
*_i32(a,uint32(b)+48)=l8
cg=Fn37958(m,b+608,21,8447543,b+48)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
if 21<=uint32(cg){goto w
}
*_i64(a,uint32(b)+32)=l7
ch=Fn37958(m,b+576,22,9012998,b+32)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
if 22<=uint32(ch){goto x
}
*_i64(a,uint32(b)+16)=base.I64_extend_i32_u(W)
ci=Fn37958(m,b+544,21,8442291,b+16)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
if 21<=uint32(ci){goto y
}
if l9==0{ck=Z
goto f
}
*_i64(a,uint32(b))=l9
cj=Fn37958(m,b+512,21,8442291,b)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
if uint32(cj)<21{ck=cj
goto f
}
fD=Fn36458(m,d,17,9373413,9542400,50)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
g=fD
b:if aP!=0{goto z
}
A:Y=g
goto c
p:aV=38
goto e
q:aV=0
goto e
r:d=0
goto s
t:if 4294967294<=uint32(l10-5){goto B
}
K= *_i32(a,uint32(l0+8)+20)
cS=m.G0
r=cS-16
m.G0=r
if K==0{E=Z
goto g
}
F=Fn38024(m,1,12)
a=m.M
if F!=0{goto C
}
D:c=0
h:if c==0{E=Z
goto g
}
if c==0{goto E
}
cT= *_i32(a,uint32(c)+8)
aY=cT
F:bw=int32(uint32(l6)>>4)
if bw!=0{goto G
}
bF=l5
Q=aY
H:a8=l6&15
if a8!=0{goto I
}
J:au=16-a8
if au!=0{goto K
}
L:J=K+4
dX= *_i32(a,uint32(K))
dY= *_i32(a,uint32(J)+12)
a9= *_i32(a,uint32(r)+12)
av=16
aw= -16711936
y=8
dZ= *_i32(a,uint32(J)+8)
ba= *_i32(a,uint32(r)+8)
d0= *_i32(a,uint32(J)+4)
bb= *_i32(a,uint32(r)+4)
d1= *_i32(a,uint32(J))
bc= *_i32(a,uint32(r))
bG=1
bH=dX>>(uint(bG)%32)
q=J
R=dZ^(int32(uint32((ba^base.I32_rotr(ba,av))&aw)>>(uint(y)%32))^base.I32_rotr(ba,y))
S=dY^(int32(uint32((a9^base.I32_rotr(a9,av))&aw)>>(uint(y)%32))^base.I32_rotr(a9,y))
T=d1^(int32(uint32((bc^base.I32_rotr(bc,av))&aw)>>(uint(y)%32))^base.I32_rotr(bc,y))
U=d0^(int32(uint32((bb^base.I32_rotr(bb,av))&aw)>>(uint(y)%32))^base.I32_rotr(bb,y))
bd=bH-bG
M:d2= *_i32(a,uint32(q+28))
ax=14
k=1020
d3= *_i32(a,uint32(int32(uint32(T)>>(uint(ax)%32))&k)+uint32(_consts[264]))
ay=22
d4= *_i32(a,uint32(int32(uint32(S)>>(uint(ay)%32))&k)+uint32(_consts[265]))
az=6
d5= *_i32(a,uint32(int32(uint32(U)>>(uint(az)%32))&k)+uint32(_consts[266]))
aA=255
aB=2
d6= *_i32(a,uint32(R&aA<<(uint(aB)%32))+uint32(_consts[267]))
z=d2^(d3^d4^d5^d6)
d7= *_i32(a,uint32(q+24))
d8= *_i32(a,uint32(U&aA<<(uint(aB)%32))+uint32(_consts[267]))
d9= *_i32(a,uint32(int32(uint32(T)>>(uint(az)%32))&k)+uint32(_consts[266]))
ea= *_i32(a,uint32(int32(uint32(S)>>(uint(ax)%32))&k)+uint32(_consts[264]))
eb= *_i32(a,uint32(int32(uint32(R)>>(uint(ay)%32))&k)+uint32(_consts[265]))
A=d7^(d8^(d9^(ea^eb)))
ec= *_i32(a,uint32(q+20))
ed= *_i32(a,uint32(T&aA<<(uint(aB)%32))+uint32(_consts[267]))
ee= *_i32(a,uint32(int32(uint32(S)>>(uint(az)%32))&k)+uint32(_consts[266]))
ef= *_i32(a,uint32(int32(uint32(R)>>(uint(ax)%32))&k)+uint32(_consts[264]))
eg= *_i32(a,uint32(int32(uint32(U)>>(uint(ay)%32))&k)+uint32(_consts[265]))
B=ec^(ed^(ee^(ef^eg)))
eh= *_i32(a,uint32(q+16))
ei= *_i32(a,uint32(S&aA<<(uint(aB)%32))+uint32(_consts[267]))
ej= *_i32(a,uint32(int32(uint32(R)>>(uint(az)%32))&k)+uint32(_consts[266]))
ek= *_i32(a,uint32(int32(uint32(U)>>(uint(ax)%32))&k)+uint32(_consts[264]))
el= *_i32(a,uint32(int32(uint32(T)>>(uint(ay)%32))&k)+uint32(_consts[265]))
C=eh^(ei^(ej^(ek^el)))
if bd!=0{goto N
}
aH=J+bH<<5
eG= *_i32(a,uint32(aH))
aI=14
n=1020
eH=int32(*_u8(a,uint32(int32(uint32(B)>>(uint(aI)%32))&n)+uint32(_consts[268])))
D=16
aJ=22
eI=int32(*_u8(a,uint32(int32(uint32(C)>>(uint(aJ)%32))&n)+uint32(_consts[269])))
aK=24
aL=6
eJ=int32(*_u8(a,uint32(int32(uint32(A)>>(uint(aL)%32))&n)+uint32(_consts[270])))
f=8
aM=255
aN=2
eK=int32(*_u8(a,uint32(z&aM<<(uint(aN)%32))+uint32(_consts[271])))
be=eG^(eH<<(uint(D)%32)|eI<<(uint(aK)%32)|eJ<<(uint(f)%32)|eK)
aO= -16711936
*_i32(a,uint32(Q))=int32(uint32((be^base.I32_rotr(be,D))&aO)>>(uint(f)%32))^base.I32_rotr(be,f)
eL= *_i32(a,uint32(aH+4))
eM=int32(*_u8(a,uint32(C&aM<<(uint(aN)%32))+uint32(_consts[271])))
eN=int32(*_u8(a,uint32(int32(uint32(A)>>(uint(aI)%32))&n)+uint32(_consts[268])))
eO=int32(*_u8(a,uint32(int32(uint32(B)>>(uint(aJ)%32))&n)+uint32(_consts[269])))
eP=int32(*_u8(a,uint32(int32(uint32(z)>>(uint(aL)%32))&n)+uint32(_consts[270])))
bf=eL^(eM|(eN<<(uint(D)%32)|eO<<(uint(aK)%32)|eP<<(uint(f)%32)))
*_i32(a,uint32(Q)+4)=int32(uint32((bf^base.I32_rotr(bf,D))&aO)>>(uint(f)%32))^base.I32_rotr(bf,f)
eQ= *_i32(a,uint32(aH+f))
eR=int32(*_u8(a,uint32(B&aM<<(uint(aN)%32))+uint32(_consts[271])))
eS=int32(*_u8(a,uint32(int32(uint32(z)>>(uint(aI)%32))&n)+uint32(_consts[268])))
eT=int32(*_u8(a,uint32(int32(uint32(A)>>(uint(aJ)%32))&n)+uint32(_consts[269])))
eU=int32(*_u8(a,uint32(int32(uint32(C)>>(uint(aL)%32))&n)+uint32(_consts[270])))
bg=eQ^(eR|(eS<<(uint(D)%32)|eT<<(uint(aK)%32)|eU<<(uint(f)%32)))
*_i32(a,uint32(Q)+8)=int32(uint32((bg^base.I32_rotr(bg,D))&aO)>>(uint(f)%32))^base.I32_rotr(bg,f)
eV= *_i32(a,uint32(aH+12))
eW=int32(*_u8(a,uint32(A&aM<<(uint(aN)%32))+uint32(_consts[271])))
eX=int32(*_u8(a,uint32(int32(uint32(C)>>(uint(aI)%32))&n)+uint32(_consts[268])))
eY=int32(*_u8(a,uint32(int32(uint32(z)>>(uint(aJ)%32))&n)+uint32(_consts[269])))
eZ=int32(*_u8(a,uint32(int32(uint32(B)>>(uint(aL)%32))&n)+uint32(_consts[270])))
bh=eV^(eW|(eX<<(uint(D)%32)|eY<<(uint(aK)%32)|eZ<<(uint(f)%32)))
*_i32(a,uint32(Q)+12)=int32(uint32((bh^base.I32_rotr(bh,D))&aO)>>(uint(f)%32))^base.I32_rotr(bh,f)
V=l6&-16+16
if c==0{goto d
}
if V==0{goto O
}
bJ= *_i32(a,uint32(c)+4)
bi= *_i32(a,uint32(c)+8)
e1= *_i32(a,uint32(c))
bK=bJ+(bi-e1)
if uint32(V)<=uint32(bK){bk=bi
goto i
}
bL=(V-bK)&-1024+1024
bM=bL+bJ
if uint32(bM)<uint32(V){goto d
}
bj=Fn38025(m,bi,bM)
a=m.M
if bj==0{goto d
}
*_i32(a,uint32(c)+8)=bj
e2= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=e2+bL
bk=bj
i: *_i32(a,uint32(c))=V+bk
d:E=c
g:m.G0=r+16
if E==0{Y=aU
goto c
}
if E==0{goto P
}
e3= *_i32(a,uint32(E)+8)
bN=e3
Q:e4= *_i32(a,uint32(E))
e5= *_i32(a,uint32(E)+8)
e6=int32(*_u16(a,uint32(l0)+1))
bl=bN
W=e4-e5
aP=E
bO=e6
goto u
B:cQ=Fn36456(m,l0,28,9423873,9066783,49)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
Y=cQ
goto c
C:if l6==0{goto R
}
aW=l6&-1024+1024
if uint32(aW)<uint32(l6){goto j
}
aX=Fn38022(m,aW)
a=m.M
if aX==0{goto j
}
*_i32(a,uint32(F)+4)=aW
*_i32(a,uint32(F))=aX
*_i32(a,uint32(F)+8)=aX
c=F
goto h
R:c=F
goto h
j:Fn38023(m,F)
a=m.M
goto D
E:aY=0
goto F
G:G=K+4
H=l5
I=aY
bx=bw
S:cU= *_i32(a,uint32(K))
cV= *_i32(a,uint32(G)+12)
aZ= *_i32(a,uint32(H)+12)
aa=16
ab= -16711936
s=8
cW= *_i32(a,uint32(G)+8)
a0= *_i32(a,uint32(H)+8)
cX= *_i32(a,uint32(G)+4)
a1= *_i32(a,uint32(H)+4)
cY= *_i32(a,uint32(G))
a2= *_i32(a,uint32(H))
by=1
bz=cU>>(uint(by)%32)
p=G
L=cW^(int32(uint32((a0^base.I32_rotr(a0,aa))&ab)>>(uint(s)%32))^base.I32_rotr(a0,s))
N=cV^(int32(uint32((aZ^base.I32_rotr(aZ,aa))&ab)>>(uint(s)%32))^base.I32_rotr(aZ,s))
O=cY^(int32(uint32((a2^base.I32_rotr(a2,aa))&ab)>>(uint(s)%32))^base.I32_rotr(a2,s))
P=cX^(int32(uint32((a1^base.I32_rotr(a1,aa))&ab)>>(uint(s)%32))^base.I32_rotr(a1,s))
a3=bz-by
T:cZ= *_i32(a,uint32(p+28))
ac=14
h=1020
c0= *_i32(a,uint32(int32(uint32(O)>>(uint(ac)%32))&h)+uint32(_consts[264]))
ad=22
c1= *_i32(a,uint32(int32(uint32(N)>>(uint(ad)%32))&h)+uint32(_consts[265]))
ae=6
c2= *_i32(a,uint32(int32(uint32(P)>>(uint(ae)%32))&h)+uint32(_consts[266]))
af=255
ag=2
c3= *_i32(a,uint32(L&af<<(uint(ag)%32))+uint32(_consts[267]))
t=cZ^(c0^c1^c2^c3)
c4= *_i32(a,uint32(p+24))
c5= *_i32(a,uint32(P&af<<(uint(ag)%32))+uint32(_consts[267]))
c6= *_i32(a,uint32(int32(uint32(O)>>(uint(ae)%32))&h)+uint32(_consts[266]))
c7= *_i32(a,uint32(int32(uint32(N)>>(uint(ac)%32))&h)+uint32(_consts[264]))
c8= *_i32(a,uint32(int32(uint32(L)>>(uint(ad)%32))&h)+uint32(_consts[265]))
u=c4^(c5^(c6^(c7^c8)))
c9= *_i32(a,uint32(p+20))
da= *_i32(a,uint32(O&af<<(uint(ag)%32))+uint32(_consts[267]))
db= *_i32(a,uint32(int32(uint32(N)>>(uint(ae)%32))&h)+uint32(_consts[266]))
dc= *_i32(a,uint32(int32(uint32(L)>>(uint(ac)%32))&h)+uint32(_consts[264]))
dd= *_i32(a,uint32(int32(uint32(P)>>(uint(ad)%32))&h)+uint32(_consts[265]))
v=c9^(da^(db^(dc^dd)))
de= *_i32(a,uint32(p+16))
df= *_i32(a,uint32(N&af<<(uint(ag)%32))+uint32(_consts[267]))
dg= *_i32(a,uint32(int32(uint32(L)>>(uint(ae)%32))&h)+uint32(_consts[266]))
dh= *_i32(a,uint32(int32(uint32(P)>>(uint(ac)%32))&h)+uint32(_consts[264]))
di= *_i32(a,uint32(int32(uint32(O)>>(uint(ad)%32))&h)+uint32(_consts[265]))
w=de^(df^(dg^(dh^di)))
if a3!=0{goto U
}
am=G+bz<<5
dD= *_i32(a,uint32(am))
an=14
j=1020
dE=int32(*_u8(a,uint32(int32(uint32(v)>>(uint(an)%32))&j)+uint32(_consts[268])))
x=16
ao=22
dF=int32(*_u8(a,uint32(int32(uint32(w)>>(uint(ao)%32))&j)+uint32(_consts[269])))
ap=24
aq=6
dG=int32(*_u8(a,uint32(int32(uint32(u)>>(uint(aq)%32))&j)+uint32(_consts[270])))
e=8
ar=255
as=2
dH=int32(*_u8(a,uint32(t&ar<<(uint(as)%32))+uint32(_consts[271])))
a4=dD^(dE<<(uint(x)%32)|dF<<(uint(ap)%32)|dG<<(uint(e)%32)|dH)
at= -16711936
*_i32(a,uint32(I))=int32(uint32((a4^base.I32_rotr(a4,x))&at)>>(uint(e)%32))^base.I32_rotr(a4,e)
dI= *_i32(a,uint32(am+4))
dJ=int32(*_u8(a,uint32(w&ar<<(uint(as)%32))+uint32(_consts[271])))
dK=int32(*_u8(a,uint32(int32(uint32(u)>>(uint(an)%32))&j)+uint32(_consts[268])))
dL=int32(*_u8(a,uint32(int32(uint32(v)>>(uint(ao)%32))&j)+uint32(_consts[269])))
dM=int32(*_u8(a,uint32(int32(uint32(t)>>(uint(aq)%32))&j)+uint32(_consts[270])))
a5=dI^(dJ|(dK<<(uint(x)%32)|dL<<(uint(ap)%32)|dM<<(uint(e)%32)))
*_i32(a,uint32(I)+4)=int32(uint32((a5^base.I32_rotr(a5,x))&at)>>(uint(e)%32))^base.I32_rotr(a5,e)
dN= *_i32(a,uint32(am+e))
dO=int32(*_u8(a,uint32(v&ar<<(uint(as)%32))+uint32(_consts[271])))
dP=int32(*_u8(a,uint32(int32(uint32(t)>>(uint(an)%32))&j)+uint32(_consts[268])))
dQ=int32(*_u8(a,uint32(int32(uint32(u)>>(uint(ao)%32))&j)+uint32(_consts[269])))
dR=int32(*_u8(a,uint32(int32(uint32(w)>>(uint(aq)%32))&j)+uint32(_consts[270])))
a6=dN^(dO|(dP<<(uint(x)%32)|dQ<<(uint(ap)%32)|dR<<(uint(e)%32)))
*_i32(a,uint32(I)+8)=int32(uint32((a6^base.I32_rotr(a6,x))&at)>>(uint(e)%32))^base.I32_rotr(a6,e)
dS= *_i32(a,uint32(am+12))
dT=int32(*_u8(a,uint32(u&ar<<(uint(as)%32))+uint32(_consts[271])))
dU=int32(*_u8(a,uint32(int32(uint32(w)>>(uint(an)%32))&j)+uint32(_consts[268])))
dV=int32(*_u8(a,uint32(int32(uint32(t)>>(uint(ao)%32))&j)+uint32(_consts[269])))
dW=int32(*_u8(a,uint32(int32(uint32(v)>>(uint(aq)%32))&j)+uint32(_consts[270])))
a7=dS^(dT|(dU<<(uint(x)%32)|dV<<(uint(ap)%32)|dW<<(uint(e)%32)))
*_i32(a,uint32(I)+12)=int32(uint32((a7^base.I32_rotr(a7,x))&at)>>(uint(e)%32))^base.I32_rotr(a7,e)
bB=16
bC=I+bB
bD=H+bB
bE=bx-1
if bE!=0{H=bD
I=bC
bx=bE
goto S
}
bF=bD
Q=bC
goto H
U:dj= *_i32(a,uint32(p+44))
ah=14
i=1020
dk= *_i32(a,uint32(int32(uint32(w)>>(uint(ah)%32))&i)+uint32(_consts[264]))
ai=22
dl= *_i32(a,uint32(int32(uint32(t)>>(uint(ai)%32))&i)+uint32(_consts[265]))
aj=6
dm= *_i32(a,uint32(int32(uint32(v)>>(uint(aj)%32))&i)+uint32(_consts[266]))
ak=255
al=2
dn= *_i32(a,uint32(u&ak<<(uint(al)%32))+uint32(_consts[267]))
do= *_i32(a,uint32(p+40))
dp= *_i32(a,uint32(v&ak<<(uint(al)%32))+uint32(_consts[267]))
dq= *_i32(a,uint32(int32(uint32(w)>>(uint(aj)%32))&i)+uint32(_consts[266]))
dr= *_i32(a,uint32(int32(uint32(t)>>(uint(ah)%32))&i)+uint32(_consts[264]))
ds= *_i32(a,uint32(int32(uint32(u)>>(uint(ai)%32))&i)+uint32(_consts[265]))
dt= *_i32(a,uint32(p+36))
du= *_i32(a,uint32(w&ak<<(uint(al)%32))+uint32(_consts[267]))
dv= *_i32(a,uint32(int32(uint32(t)>>(uint(aj)%32))&i)+uint32(_consts[266]))
dw= *_i32(a,uint32(int32(uint32(u)>>(uint(ah)%32))&i)+uint32(_consts[264]))
dx= *_i32(a,uint32(int32(uint32(v)>>(uint(ai)%32))&i)+uint32(_consts[265]))
bA=p+32
dy= *_i32(a,uint32(bA))
dz= *_i32(a,uint32(t&ak<<(uint(al)%32))+uint32(_consts[267]))
dA= *_i32(a,uint32(int32(uint32(u)>>(uint(aj)%32))&i)+uint32(_consts[266]))
dB= *_i32(a,uint32(int32(uint32(v)>>(uint(ah)%32))&i)+uint32(_consts[264]))
dC= *_i32(a,uint32(int32(uint32(w)>>(uint(ai)%32))&i)+uint32(_consts[265]))
p=bA
L=do^(dp^(dq^(dr^ds)))
N=dj^(dk^dl^dm^dn)
O=dy^(dz^(dA^(dB^dC)))
P=dt^(du^(dv^(dw^dx)))
a3=a3-1
goto T
I:base.MemoryCopy(m,r,bF,a8)
goto J
K:base.MemoryFill(m,r-au+16,au,au)
goto L
N:em= *_i32(a,uint32(q+44))
aC=14
l=1020
en= *_i32(a,uint32(int32(uint32(C)>>(uint(aC)%32))&l)+uint32(_consts[264]))
aD=22
eo= *_i32(a,uint32(int32(uint32(z)>>(uint(aD)%32))&l)+uint32(_consts[265]))
aE=6
ep= *_i32(a,uint32(int32(uint32(B)>>(uint(aE)%32))&l)+uint32(_consts[266]))
aF=255
aG=2
eq= *_i32(a,uint32(A&aF<<(uint(aG)%32))+uint32(_consts[267]))
er= *_i32(a,uint32(q+40))
es= *_i32(a,uint32(B&aF<<(uint(aG)%32))+uint32(_consts[267]))
et= *_i32(a,uint32(int32(uint32(C)>>(uint(aE)%32))&l)+uint32(_consts[266]))
eu= *_i32(a,uint32(int32(uint32(z)>>(uint(aC)%32))&l)+uint32(_consts[264]))
ev= *_i32(a,uint32(int32(uint32(A)>>(uint(aD)%32))&l)+uint32(_consts[265]))
ew= *_i32(a,uint32(q+36))
ex= *_i32(a,uint32(C&aF<<(uint(aG)%32))+uint32(_consts[267]))
ey= *_i32(a,uint32(int32(uint32(z)>>(uint(aE)%32))&l)+uint32(_consts[266]))
ez= *_i32(a,uint32(int32(uint32(A)>>(uint(aC)%32))&l)+uint32(_consts[264]))
eA= *_i32(a,uint32(int32(uint32(B)>>(uint(aD)%32))&l)+uint32(_consts[265]))
bI=q+32
eB= *_i32(a,uint32(bI))
eC= *_i32(a,uint32(z&aF<<(uint(aG)%32))+uint32(_consts[267]))
eD= *_i32(a,uint32(int32(uint32(A)>>(uint(aE)%32))&l)+uint32(_consts[266]))
eE= *_i32(a,uint32(int32(uint32(B)>>(uint(aC)%32))&l)+uint32(_consts[264]))
eF= *_i32(a,uint32(int32(uint32(C)>>(uint(aD)%32))&l)+uint32(_consts[265]))
q=bI
R=er^(es^(et^(eu^ev)))
S=em^(en^eo^ep^eq)
T=eB^(eC^(eD^(eE^eF)))
U=ew^(ex^(ey^(ez^eA)))
bd=bd-1
goto M
O:e0= *_i32(a,uint32(c)+8)
bk=e0
goto i
P:bN=0
goto Q
v:aT=0
*_i64(a,uint32(b)+440)=aT
*_i64(a,uint32(b)+432)=aT
*_i64(a,uint32(b)+424)=aT
*_i64(a,uint32(b)+416)=aT
bR=b+416
e7= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+28)=e7+1
e8=128
*_u8(a,uint32(bR))=uint8(e8)
e9=int32(*_u16(a,uint32(d)+28))
fa=Fn2321(m,e9)
a=m.M
*_i32(a,uint32(bR)+12)=fa
if aQ!=0{goto V
}
cy=20998532502289
W:fK=int64(uint64(cy)>>(uint(base.I64_extend_i32_u(l10<<3))%64))
*_u8(a,uint32(b)+417)=uint8(fK)
bS= *_i32(a,uint32(l0)+544)
if bS==0{goto X
}
fb= *_i32(a,uint32(bS)+4)
bT=fb
Y:fc=0
*_u8(a,uint32(b)+421)=uint8(fc)
bU=65535
bV=(aR+bT)&bU
bW=8
fd=(bV<<(uint(bW)%32)|int32(uint32(bV)>>(uint(bW)%32)))&bU
*_u16(a,uint32(b)+418)=uint16(fd)
if 2<=uint32(l10-3){goto Z
}
bY=24
aa:bZ= *_i32(a,uint32(l0)+544)
if bZ==0{goto ab
}
fe= *_i32(a,uint32(bZ)+4)
b0=fe
ac:ff=int32(*_u8(a,uint32(b)+420))
bo=b0+(aR+W)+ff
b1=8
*_i32(a,uint32(b)+424)=int32(uint32((bo^base.I32_rotr(bo,int32(16)))&-16711936)>>(uint(b1)%32))^base.I32_rotr(bo,b1)
if l9!=0{goto ad
}
ae: *_i32(a,uint32(b)+76)=bY
*_i64(a,uint32(b)+64)=0
*_i32(a,uint32(b)+72)=b+416
b2= *_i32(a,uint32(l0)+544)
if b2!=0{goto af
}
b3=0
ag: *_i32(a,uint32(b)+80)=b3
b4= *_i32(a,uint32(l0)+544)
if b4==0{goto ah
}
fg= *_i32(a,uint32(b4)+4)
b5=fg
ai: *_i32(a,uint32(b)+100)=W
*_i32(a,uint32(b)+96)=bl
*_i32(a,uint32(b)+92)=aR
*_i32(a,uint32(b)+88)=bQ
*_i32(a,uint32(b)+84)=b5
fh=Fn36455(m,d,b- -64,5,X)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
if fh!=0{goto aj
}
if l10!=0{goto k
}
fk= *_i32(a,uint32(l0)+120)
if fk==0{goto k
}
fl=17
*_u8(a,uint32(b)+417)=uint8(fl)
b8=bu
b9=0
ak:ca=b8+1
cb=0
if l0==cb{goto al
}
fm= *_i32(a,uint32(l0)+36)
cc=fm
am:if cc!=ca{goto an
}
bq=cb
ao:if l0==0{goto ap
}
fn= *_i32(a,uint32(l0)+40)
aS=fn+bq*16800
aq:fo=Fn36455(m,aS,b- -64,5,0)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
switch fo{case 0,15,21,22,23,24,25,32:goto ar
default:}
l:ce=b9+1
fq= *_i32(a,uint32(l0)+120)
if uint32(ce)<uint32(fq){b8=bq
b9=ce
goto ak
}
k:if base.B2i32(aQ==0)|(X^1)!=0{goto as
}
br=0
fr=Fn36535(m,d,br,br,br)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
g=fr
goto b
V:cy=3358916215553
goto W
X:bT=0
goto Y
Z:bm=8
*_u8(a,uint32(b)+420)=uint8(bm)
*_i32(a,uint32(b)+440)=int32(uint32((l8^base.I32_rotr(l8,int32(16)))&-16711936)>>(uint(bm)%32))^base.I32_rotr(l8,bm)
bn=base.I32_wrap_i64(l7)
bX=8
*_i32(a,uint32(b)+444)=int32(uint32((bn^base.I32_rotr(bn,int32(16)))&-16711936)>>(uint(bX)%32))^base.I32_rotr(bn,bX)
bY=32
goto aa
ab:b0=0
goto ac
ad:cz=56
cA=65280
cB=40
cC=16711680
cD=24
cE=4278190080
cF=8
*_i64(a,uint32(b)+432)=l9<<(uint(cz)%64)|l9&cA<<(uint(cB)%64)|(l9&cC<<(uint(cD)%64)|l9&cE<<(uint(cF)%64))|(int64(uint64(l9)>>(uint(cF)%64))&cE|int64(uint64(l9)>>(uint(cD)%64))&cC|(int64(uint64(l9)>>(uint(cB)%64))&cA|int64(uint64(l9)>>(uint(cz)%64))))
goto ae
af:b3=b2+8
goto ag
ah:b5=0
goto ai
aj:b6= *_i32(a,uint32(d)+128)
if b6==0{goto at
}
b7= *_i32(a,uint32(b6)+540)
if b7==0{goto au
}
fj= *_i32(a,uint32(b7)+20)
bp=fj
m:g=bp
goto b
at:bp=38
goto m
au:bp=0
goto m
ar:cd= *_i32(a,uint32(aS)+12)
if cd==0{goto l
}
*_i32(a,uint32(aS)+12)=cd-1
goto l
al:cc=0
goto am
an:bq=ca
goto ao
ap:aS=0
goto aq
as:if X!=0{goto av
}
cf=32
aw:g=cf
goto b
av:cf=0
goto aw
w:fu=Fn36458(m,d,17,9367730,9542400,50)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
g=fu
goto b
x:fx=Fn36458(m,d,17,9367531,9542400,50)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
g=fx
goto b
y:fA=Fn36458(m,d,17,9373607,9542400,50)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
g=fA
goto b
f: *_i64(a,uint32(b)+416)=0
cl=l10-1
if 4<uint32(cl){goto ax
}
fF= *_i32(a,uint32(cl<<2)+uint32(_consts[272]))
bs=fF
ay: *_i32(a,uint32(b)+424)=bs
fG=Fn37997(m,bs)
a=m.M
*_i32(a,uint32(b)+428)=fG
cm= *_i32(a,uint32(l0)+544)
if cm!=0{goto az
}
cn=0
aA: *_i32(a,uint32(b)+432)=cn
co= *_i32(a,uint32(l0)+544)
if co==0{goto aB
}
fH= *_i32(a,uint32(co)+4)
cp=fH
aC:cq=2
*_i32(a,uint32(b)+508)=cq
cr=9836296
*_i32(a,uint32(b)+504)=cr
*_i32(a,uint32(b)+500)=W
*_i32(a,uint32(b)+496)=bl
*_i32(a,uint32(b)+492)=cq
*_i32(a,uint32(b)+488)=cr
if aQ!=0{goto aD
}
cs=8
aE: *_i32(a,uint32(b)+484)=cs
*_i32(a,uint32(b)+480)=8406822
*_i32(a,uint32(b)+476)=ck
*_i32(a,uint32(b)+468)=ci
*_i32(a,uint32(b)+460)=ch
*_i32(a,uint32(b)+452)=cg
*_i32(a,uint32(b)+444)=aR
*_i32(a,uint32(b)+440)=bQ
*_i32(a,uint32(b)+436)=cp
*_i32(a,uint32(b)+472)=b+512
*_i32(a,uint32(b)+464)=b+544
*_i32(a,uint32(b)+456)=b+576
*_i32(a,uint32(b)+448)=b+608
o=Fn36455(m,d,b+416,12,X)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
if aQ==0{goto aF
}
if X==0{goto aG
}
if o!=0{g=o
goto b
}
cv=Fn36535(m,d,b- -64,350,0)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
if cv!=15{goto aH
}
cw=0
aI:g=cw
goto b
ax:bs=9604397
goto ay
az:cn=cm+8
goto aA
aB:cp=0
goto aC
aD:cs=0
goto aE
aF:if 33<=uint32(o){g=o
goto b
}
if base.I32_wrap_i64(int64(base.Ui64(int64(4360011777))>>(uint(base.I64_extend_i32_u(o))%64)))&1!=0{goto aJ
}
ct=o
aK:g=ct
goto b
aJ:ct=0
goto aK
aG:if 33<=uint32(o){g=o
goto b
}
if base.I32_wrap_i64(int64(base.Ui64(int64(4360011777))>>(uint(base.I64_extend_i32_u(o))%64)))&1!=0{goto aL
}
cu=o
aM:g=cu
goto b
aL:cu=32
goto aM
aH:cw=cv
goto aI
z:cx= *_i32(a,uint32(aP)+8)
if cx!=0{goto aN
}
aO:Fn38023(m,aP)
a=m.M
goto A
aN:Fn38023(m,cx)
a=m.M
goto aO
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
