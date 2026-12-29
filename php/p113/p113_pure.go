//go:build !arm64 && !amd64

package p113
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p112"
"unsafe"
)
func Fn548(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,aX,b,aY,aZ,a0,a1,a2,a3,s,e,a4,a5,f,a6,ab int32
var a7,a8,d,a9,ba,bb,k,bc,N,bd,l,be,O,ac,ad,ae int32
var bf,bg,F,t,af,bh,ag,ah,P,bi,bj,bk,bl,bm,bn,bo int32
var ai,aj,c,bp,bq,br,ak,bs,bt,bu,al,bv,am,an,bw,n int32
var ao,bx,G,by,bz,ap,bA,bB,Q,aq,bC,R,h,bD,bE,bF int32
var ar,bG,g,bH,bI,as,bJ,bK,bL,S,T,bM,at,H,au,bN int32
var bO,u,av,bP,aw,bQ,bR,ax,bS,ay,bT,bU,az,I,U,V int32
var bV,bW,bX,bY,o,bZ,b0,b1,aA,b2,b3,b4,b5,b6,b7,b8 int32
var b9,W,aB,i,j,ca,cb,v,cc,cd,ce,cf,cg,ch,ci,X int32
var cj,ck,aC,cl,cm,aD,cn,aE,aF,co,p,aG,cp,J,cq,cr int32
var aH,cs,ct,cu,q,cv,w,cw,x,cx,aI,cy,cz,cA,cB,cC int32
var y,z,cD,aJ,cE,cF,Y,aK,cG,cH,K,cI,A,cJ,cK,cL int32
var aL,r,L,aM,cM,cN,cO,cP,cQ,cR,cS,cT,cU,aN,aO,aP int32
var cV,B,cW,C,cX,aQ,cY,cZ,c0,D,c1,aR,c2,c3,c4,c5 int32
var c6,Z,aa,aS,aT,c7,aU,c8,aV,aW,c9,da,db,dc int32
_,_,_=bq,bE,bH
E=0
aX=m.G0
b=aX-112
m.G0=b
*_i32(a,uint32(b)+96)=E
aY= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+44))=b+96
*_i32(a,uint32(b+40))=b+48
*_i32(a,uint32(b+36))=b+52
*_i32(a,uint32(b+32))=b+108
*_i32(a,uint32(b)+28)=b+100
*_i32(a,uint32(b)+24)=b+104
*_i32(a,uint32(b)+20)=b+56
*_i32(a,uint32(b)+16)=b+60
aZ=Fn11538(m,aY,8391114,b+16)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ== -1{goto c
}
a1= *_i32(a,uint32(b)+56)
if a1<0{goto l
}
a3= *_i32(a,uint32(b)+108)
s= *_i32(a,uint32(a3))
if s!=0{goto m
}
n:Fn11516(m,4)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
c:m.G0=b+112
return
a:return
l:Fn11511(m,1,8841695,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto c
o:a5= *_i32(a,uint32(b)+52)
f=Fn593(m,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if f==0{goto p
}
if f==0{goto q
}
a8= *_i32(a,uint32(f)+12)
d=a8
r:a9= *_i32(a,uint32(b)+96)
if a9!=0{goto g
}
if d<=0{goto g
}
Fn595(m,f)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn11511(m,6,8776058,0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto c
m:e= *_i32(a,uint32(s)+24)
if e!=0{goto o
}
goto n
p:ab=0
Fn10898(m,ab,2,8776033,ab)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
q:d=0
goto r
g:k=Fn11465(m,e,4,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
N=Fn11465(m,e,4,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
l=Fn11465(m,e,4,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
O=e<<2
ac=0
ad=base.B2i32(O==ac)
if ad==ac{goto s
}
t:if ad==0{goto u
}
v:ae= *_i32(a,uint32(s)+20)
if ae!=0{goto w
}
x:c=Fn18029(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if c!=0{goto y
}
z:Fn18030(m,c)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
al=Fn17917(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if al!=0{goto A
}
B: *_i32(a,uint32(l1)+8)=2
e:if 0<e{goto C
}
D:Fn11415(m,l)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
Fn11415(m,N)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
Fn11415(m,k)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
Fn595(m,f)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
goto c
s:base.MemoryFill(m,l,int32(0),O)
goto t
u:base.MemoryFill(m,k,int32(0),O)
goto v
w:bf= *_i32(a,uint32(s)+8)
bg= *_i32(a,uint32(s)+16)
F=bg
t=0
af=ae
E:bh=int32(*_u8(a,uint32(F+8)))
if bh!=0{goto F
}
ai=t
G:aj=af-1
if aj!=0{F=F+(32-bf<<2&16)
t=ai
af=aj
goto E
}
goto x
F:ag=t<<2
ah=0
P=Fn577(m,F,1,ah,ah,4)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(k+ag))=P
if P==0{goto H
}
bl=Fn18600(m,P)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=Fn11462(m,bl+1)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(ag+l))=bn
ai=t+1
goto G
H:bj= *(*int32)(unsafe.Add(a,_consts[0]))
if bj==0{goto I
}
J: *_i32(a,uint32(l1)+8)=2
goto e
I: *_i32(a,uint32(b))=t+1
Fn10898(m,0,2,9516617,b)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto J
K:bB= *_i32(a,uint32(b)+56)
Q=0
if c==Q{R=Q
goto h
}
aq= *_i32(a,uint32(c))
if aq==0{R=Q
goto h
}
bC= *_i32(a,uint32(aq)+4)
R=bC
h:h=Fn11462(m,bB+R)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=Fn18027(m,c)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
ar=b- -64
bG=m.G0
g=bG-80
m.G0=g
if f!=0{goto L
}
M:if c==0{goto N
}
bL= *_i32(a,uint32(c))
S=bL
O:if S==0{H=E
goto i
}
T= *_i32(a,uint32(S)+36)
if T==0{H=E
goto i
}
if T==0{goto P
}
bM= *_i32(a,uint32(T)+40)
at=bM
Q:H=at
i:au=1
if k==0{v=au
goto d
}
if e<=0{v=au
goto d
}
bN=Fn18047(m,c,g+16)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN<=0{goto R
}
u=0
av=Fn18070(m,c)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if av<0{i=u
j=u
goto b
}
aw=0
bQ=Fn19278(m,H,ar,av,aw)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ<=0{i=u
j=aw
goto b
}
ax=Fn18078(m,c)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if ax<0{i=u
j=0
goto b
}
ay=0
bT=Fn18041(m,c,ay,g+16,ar)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT==0{i=u
j=ay
goto b
}
az=e
I=k
U=l
V=N
S:bV= *_i32(a,uint32(I))
bW=Fn18600(m,bV)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
*_i32(a,uint32(g)+12)=bW
bY= *_i32(a,uint32(I))
o=Fn18623(m,H,bY,0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if o==0{goto T
}
b3=Fn17948(m,o)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if 0<b3{goto U
}
V:i=o
j=0
b:Fn18622(m,i)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
Fn18832(m,g+16,64)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
v=j
d:m.G0=g+80
if v<=0{goto j
}
cc= *_i32(a,uint32(b)+60)
cd= *_i32(a,uint32(b)+56)
ce=Fn18036(m,c,h,b+92,cc,cd)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce==0{goto j
}
cg= *_i32(a,uint32(b)+92)
ch=Fn18039(m,c,h+cg,b+88)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ch!=0{goto W
}
aC=0
X:if aC!=0{goto Y
}
j:Fn11415(m,h)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
Fn18030(m,c)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
aD=Fn17917(m)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if aD!=0{goto Z
}
aa: *_i32(a,uint32(l1)+8)=2
goto e
y:if f!=0{goto ab
}
ac:ak=0
bs=Fn18031(m,c,f,ak,ak,1)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs!=0{goto K
}
goto z
ab:bq=Fn18027(m,c)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto ac
A:am= *(*int32)(unsafe.Add(a,_consts[1]))
if am==0{goto ad
}
n=am
ae:ao=al
af:bx= *_i32(a,uint32(n)+64)
G=base.I32_rem_s(bx+1,int32(16))
*_i32(a,uint32(n)+64)=G
by= *_i32(a,uint32(n)+68)
if by==G{goto ag
}
ah: *_i32(a,uint32(n+G<<2))=ao
ap=Fn17917(m)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if ap!=0{ao=ap
goto af
}
goto B
ad:an=Fn11492(m,1,72)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=an
n=an
goto ae
ag:bz=base.I32_rem_s(base.I32_extend8_s(G+1),int32(16))
*_i32(a,uint32(n)+68)=bz
goto ah
L:bH=Fn18027(m,c)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
as=0
bJ=Fn18041(m,c,f,as,as)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ==0{v=E
goto d
}
goto M
N:S=0
goto O
P:at=0
goto Q
R:v=0
goto d
ai:i=0
j=e
goto b
T:Fn17928(m)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
Fn17929(m,9127977,62,8500320)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
aA=0
Fn17930(m,6,524294,aA,aA)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
i=o
j=0
goto b
aj:b8= *_i32(a,uint32(g)+12)
*_i32(a,uint32(V))=b8
Fn18622(m,o)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
W=4
aB=az-1
if aB!=0{az=aB
I=I+W
U=U+W
V=V+W
goto S
}
goto ai
U:b5= *_i32(a,uint32(U))
b6=Fn17953(m,o,b5,g+12,g+16,ax)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if 0<b6{goto aj
}
goto V
Y:ct= *_i32(a,uint32(b)+88)
cu= *_i32(a,uint32(b)+92)
q=ct+cu
if 0<q{goto ak
}
Fn11415(m,h)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=4
c4= *_i32(a,uint32(b)+88)
c5= *_i32(a,uint32(b)+92)
*_i64(a,uint32(l1))=base.I64_extend_i32_s(c4+c5)
al:Fn18030(m,c)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
goto e
W:X=0
cj=Fn18041(m,c,X,X,X)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
aC=cj
goto X
Z:aE= *(*int32)(unsafe.Add(a,_consts[1]))
if aE==0{goto am
}
p=aE
an:aG=aD
ao:cp= *_i32(a,uint32(p)+64)
J=base.I32_rem_s(cp+1,int32(16))
*_i32(a,uint32(p)+64)=J
cq= *_i32(a,uint32(p)+68)
if cq==J{goto ap
}
aq: *_i32(a,uint32(p+J<<2))=aG
aH=Fn17917(m)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if aH!=0{aG=aH
goto ao
}
goto aa
am:aF=Fn11492(m,1,72)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=aF
p=aF
goto an
ap:cr=base.I32_rem_s(base.I32_extend8_s(J+1),int32(16))
*_i32(a,uint32(p)+68)=cr
goto aq
ar: *_i32(a,uint32(b)+100)=0
goto al
ak:cv= *_i32(a,uint32(b)+104)
w= *_i32(a,uint32(cv))
cw= *_i32(a,uint32(w)+24)
if cw!=0{goto as
}
Fn13804(m,w+8)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB= *_i32(a,uint32(b)+88)
cC= *_i32(a,uint32(b)+92)
y=cB+cC
z=Fn11462(m,(y+28)&-8)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
*_i32(a,uint32(z)+16)=y
*_i64(a,uint32(z)+8)=0
*_i64(a,uint32(z))=94489280513
aJ=z+20
if y!=0{goto at
}
au:cE=0
*_u8(a,uint32(y+aJ))=uint8(cE)
*_i32(a,uint32(w)+16)=262
*_i32(a,uint32(w)+8)=z
av:Fn11415(m,h)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
Y= *_i32(a,uint32(b)+100)
aK=Fn13254(m)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH=int32(*_u8(a,uint32(Y)+8))
if cH==10{goto aw
}
A=Y
ax:Fn13804(m,A)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
*_i32(a,uint32(A)+8)=775
*_i32(a,uint32(A))=aK
aL=A
ay: *_i32(a,uint32(b)+100)=aL
if 0<e{goto az
}
aA:aP= *_i32(a,uint32(b)+96)
if aP==0{goto f
}
cV=0
*_u8(a,uint32(b- -64+d))=uint8(cV)
B= *_i32(a,uint32(aP))
cW= *_i32(a,uint32(B)+24)
if cW!=0{goto aB
}
Fn13804(m,B+8)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
D=Fn11462(m,(d+28)&-8)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
*_i32(a,uint32(D)+16)=d
*_i64(a,uint32(D)+8)=0
*_i64(a,uint32(D))=94489280513
aR=D+20
if d!=0{goto aC
}
aD:c2=0
*_u8(a,uint32(aR+d))=uint8(c2)
*_i32(a,uint32(B)+16)=262
*_i32(a,uint32(B)+8)=D
goto f
as:x=Fn11462(m,(q+28)&-8)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
*_i32(a,uint32(x)+16)=q
*_i64(a,uint32(x)+8)=0
*_i64(a,uint32(x))=94489280513
aI=x+20
if q!=0{goto aE
}
aF:cy=0
*_u8(a,uint32(q+aI))=uint8(cy)
Fn11619(m,w,x)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
goto av
aE:base.MemoryCopy(m,aI,h,q)
goto aF
at:base.MemoryCopy(m,aJ,h,y)
goto au
aG:cK=Fn11622(m,K,aK)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if cK== -1{goto ar
}
aL=K+8
goto ay
aw:K= *_i32(a,uint32(Y))
cI= *_i32(a,uint32(K)+24)
if cI!=0{goto aG
}
A=K+8
goto ax
az:r=l
L=N
aM=e
aH:cM= *_i32(a,uint32(r))
cN= *_i32(a,uint32(L))
cO=0
*_u8(a,uint32(cM+cN))=uint8(cO)
cP= *_i32(a,uint32(b)+100)
cQ= *_i32(a,uint32(r))
cR= *_i32(a,uint32(L))
Fn11572(m,cP,cQ,cR)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
cT= *_i32(a,uint32(r))
Fn11415(m,cT)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
*_i32(a,uint32(r))=0
aN=4
aO=aM-1
if aO!=0{r=r+aN
L=L+aN
aM=aO
goto aH
}
goto aA
aB:C=Fn11462(m,(d+28)&-8)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
*_i32(a,uint32(C)+16)=d
*_i64(a,uint32(C)+8)=0
*_i64(a,uint32(C))=94489280513
aQ=C+20
if d!=0{goto aI
}
aJ:cY=0
*_u8(a,uint32(aQ+d))=uint8(cY)
Fn11619(m,B,C)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto f
aI:base.MemoryCopy(m,aQ,b- -64,d)
goto aJ
aC:base.MemoryCopy(m,aR,b- -64,d)
goto aD
C:Z=k
aa=l
aS=e
aK:aT= *_i32(a,uint32(Z))
if aT!=0{goto aL
}
aM:aU= *_i32(a,uint32(aa))
if aU!=0{goto aN
}
k:aV=4
aW=aS-1
if aW!=0{Z=Z+aV
aa=aa+aV
aS=aW
goto aK
}
goto D
aL:Fn18570(m,aT)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
goto aM
aN:Fn11415(m,aU)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto k
goto k
}
func Fn955(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,z,A,c,b,B,C,D,E,k,F,o,G,p,H,f int32
var q,I,J,r,K,s,L,t,u,h,N,v,l,i,O,w int32
var d,g,e,P,x,Q,R,S,T,U,V,W,X,Y,n,Z int32
var j,aa,ab,ac int64
_,_=D,S
y=m.G0
z=m.G4
if y-z<65536{goto f
}
A=m.G0
c=A-16
m.G0=c
b=Fn11437(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=int32(*_u8(a,uint32(l0)))
if C==1{goto g
}
h: *_i32(a,uint32(b)+24)=0
*_i64(a,uint32(b))=111669149697
k= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+16)=k
F= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+12)=F
o= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=o
if uint32(k&255)<6{goto b
}
G= *_i32(a,uint32(l0)+64)
p=G+o
*_i32(a,uint32(b)+8)=p
H=int32(*_u8(a,uint32(l0)))
if H==1{goto i
}
w=k
j:d= *_i32(a,uint32(b)+8)
switch w&255-7{case 0:goto k
case 1,2:goto l
case 3:goto m
default:}
g= *_i32(a,uint32(d)+16)
e=Fn11462(m,(g+28)&-8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(e)+16)=g
*_i64(a,uint32(e))=94489280513
x=e+20
if g!=0{goto n
}
o:Q=0
*_u8(a,uint32(g+x))=uint8(Q)
ac= *_i64(a,uint32(d)+8)
*_i64(a,uint32(e)+8)=ac
R=int32(*_u8(a,uint32(l0)))
if R==1{goto p
}
q: *_i32(a,uint32(b)+8)=e
b:m.G0=c+16
return b
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g: *_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=b
D=Fn13300(m,l0+8,base.I64_rotl(base.I64_extend_i32_u(l1),int64(61)),c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto h
r:n= *_i32(a,uint32(i))
*_i32(a,uint32(b)+8)=n
Z= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Z+1
goto b
i:f=l0+8
j=base.I64_rotl(base.I64_extend_i32_u(p),int64(61))
q=0
I=int32(*_u8(a,uint32(f)+8))
if I&4!=0{goto s
}
s= *_i32(a,uint32(f)+16)
L= *_i32(a,uint32(f)+12)
t= *_i32(a,uint32(s+(L|base.I32_wrap_i64(j))<<2))
if t== -1{l=q
goto c
}
u=t
t:h=u+s
ab= *_i64(a,uint32(h)+16)
if ab!=j{goto d
}
N= *_i32(a,uint32(h)+24)
if N!=0{goto d
}
i=h
e:if i!=0{goto r
}
O=int32(*_u8(a,uint32(b)+16))
w=O
goto j
c:i=l
goto e
s:aa=int64(*_u32(a,uint32(f)+20))
if uint64(j)<uint64(aa){goto u
}
v:i=0
goto e
u:J= *_i32(a,uint32(f)+16)
r=J+base.I32_wrap_i64(j)<<4
K=int32(*_u8(a,uint32(r)+8))
if K!=0{l=r
goto c
}
goto v
w:l=q
goto c
d:v= *_i32(a,uint32(h)+12)
if v!= -1{u=v
goto t
}
goto w
l:base.Wasm_trap_unreachable()
for{}
k:W= *_i32(a,uint32(l0)+64)
if W==d{goto x
}
X=Fn956(m,l0,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+8)=X
goto b
m:U=Fn955(m,l0,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+8)=U
goto b
n:base.MemoryCopy(m,x,d+20,g)
goto o
p: *_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=e
S=Fn13300(m,l0+8,base.I64_rotl(base.I64_extend_i32_u(d),int64(61)),c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto q
x: *_i32(a,uint32(b)+16)=7
*_i32(a,uint32(b)+8)=23707240
goto b
}
func Fn956(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aV,aW,aX,c,b,aY,aZ,a0,a1,a2,Y,Z,a3,aa,a4,a5 int32
var ab,g,y,z,ac,a6,ad,ae,k,A,f,N,af,a7,a8,ag int32
var a9,ah,ba,bb,ai,bc,aj,bd,ak,al,B,be,am,O,C,bf int32
var an,h,s,l,bg,ao,bh,bi,bj,bk,bl,bm,bn,bo,bp,P int32
var bq,ap,aq,Q,ar,n,o,d,R,as,br,bs,at,bt,au,bu int32
var bv,av,bw,aw,bx,ax,ay,D,by,az,S,E,bz,aA,i,t int32
var p,bA,aB,bB,bC,bD,bE,bF,bG,bH,bI,bJ,T,bK,aC,aD int32
var q,F,e,u,bL,aE,aF,bM,G,bN,v,w,bO,aG,bP,U int32
var V,aH,bQ,bR,aI,bS,aJ,bT,bU,aK,bV,aL,bW,aM,aN,H int32
var bX,aO,W,I,bY,aP,j,x,r,bZ,aQ,b0,b1,b2,b3,b4 int32
var b5,b6,b7,b8,X,b9,aR int32
var ca,aS,cb,cc,cd,ce,cf,aT,cg,J,ch,ci,cj,ck,cl,aU int64
var cm,K,cn,co,cp,cq,cr,cs,L,ct,cu,cv int64
_,_,_,_=a0,bj,bD,b2
aV=m.G0
aW=m.G4
if aV-aW<65536{goto q
}
aX=m.G0
c=aX-16
m.G0=c
b=Fn11440(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=int32(*_u8(a,uint32(l0)))
if aZ==1{goto r
}
s:ca= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=ca
aS= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=aS
cb= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+24)=cb
cc= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(b)+48)=cc
cd= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(b)+40)=cd
ce= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+32)=ce
cf= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=cf
*_i32(a,uint32(b)+4)=7
a2= *_i32(a,uint32(b)+28)
Y=4
if base.I32_wrap_i64(aS)&Y!=0{goto t
}
Z=5
u:a3= *_i32(a,uint32(b)+12)
aa=Fn11462(m,a2<<(uint(Z)%32)-a3<<2)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *_i32(a,uint32(b)+12)
ab=a5<<2
g=aa-ab
*_i32(a,uint32(b)+16)=g
y= *_i32(a,uint32(l1)+16)
z= *_i32(a,uint32(l0)+64)
ac=0-ab
if ac!=0{goto v
}
w:ad= *_i32(a,uint32(b)+8)
if ad&4!=0{goto x
}
Q= *_i32(a,uint32(b)+20)
ar=g+Q<<5
if ad&16!=0{goto y
}
if Q==0{goto c
}
q=l0+8
F=0
z:e=F+g
u=F+(z+y)
bL=int32(*_u8(a,uint32(u+8)))
if bL==0{goto A
}
cq= *_i64(a,uint32(u)+8)
*_i64(a,uint32(e)+8)=cq
cr= *_i64(a,uint32(u))
*_i64(a,uint32(e))=cr
aE=16
cs= *_i64(a,uint32(u+aE))
*_i64(a,uint32(e+aE))=cs
aF= *_i32(a,uint32(u+24))
if aF==0{goto B
}
bM= *_i32(a,uint32(l0)+64)
G=bM+aF
bN=int32(*_u8(a,uint32(G)+4))
if bN&64!=0{goto C
}
v= *_i32(a,uint32(G)+16)
w=Fn11462(m,(v+28)&-8)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i32(a,uint32(w)+16)=v
*_i64(a,uint32(w)+8)=0
*_i64(a,uint32(w))=94489280513
aG=w+20
if v!=0{goto D
}
E:bP=0
*_u8(a,uint32(v+aG))=uint8(bP)
U=w
j: *_i32(a,uint32(e+24))=U
V=e+8
aH=int32(*_u8(a,uint32(V)))
if uint32(aH)<6{goto b
}
bQ= *_i32(a,uint32(l0)+64)
bR= *_i32(a,uint32(e))
aI=bQ+bR
*_i32(a,uint32(e))=aI
bS=int32(*_u8(a,uint32(l0)))
if bS==1{goto F
}
aP=aH
G:j= *_i32(a,uint32(e))
switch aP&255-7{case 0:goto H
case 1,2:goto f
case 3:goto I
default:}
x= *_i32(a,uint32(j)+16)
r=Fn11462(m,(x+28)&-8)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(r)+16)=x
*_i64(a,uint32(r))=94489280513
aQ=r+20
if x!=0{goto J
}
K:b0=0
*_u8(a,uint32(x+aQ))=uint8(b0)
cv= *_i64(a,uint32(j)+8)
*_i64(a,uint32(r)+8)=cv
b1=int32(*_u8(a,uint32(l0)))
if b1==1{goto L
}
M: *_i32(a,uint32(e))=r
b:aR=F+32
if uint32(g+aR)<uint32(ar){F=aR
goto z
}
c:m.G0=c+16
return b
q:base.Wasm_trap_unreachable()
for{}
a:return 0
r: *_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=b
a0=Fn13300(m,l0+8,base.I64_rotl(base.I64_extend_i32_u(l1),int64(61)),c)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto s
t:Z=Y
goto u
v:a6= *_i32(a,uint32(l1)+12)
base.MemoryCopy(m,aa,y+a6<<2+z,ac)
goto w
f:base.Wasm_trap_unreachable()
for{}
x:ae= *_i32(a,uint32(b)+20)
if ae==0{goto c
}
k=l0+8
A=z+y
f=g
N:N=f+8
aT= *_i64(a,uint32(A)+8)
*_i64(a,uint32(N))=aT
cg= *_i64(a,uint32(A))
*_i64(a,uint32(f))=cg
af=base.I32_wrap_i64(aT)
if uint32(af&255)<6{goto d
}
a7= *_i32(a,uint32(l0)+64)
a8= *_i32(a,uint32(f))
ag=a7+a8
*_i32(a,uint32(f))=ag
a9=int32(*_u8(a,uint32(l0)))
if a9==1{goto O
}
an=af
P:h= *_i32(a,uint32(f))
switch an&255-7{case 0:goto Q
case 1,2:goto f
case 3:goto R
default:}
s= *_i32(a,uint32(h)+16)
l=Fn11462(m,(s+28)&-8)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(l)+16)=s
*_i64(a,uint32(l))=94489280513
ao=l+20
if s!=0{goto S
}
T:bh=0
*_u8(a,uint32(s+ao))=uint8(bh)
cj= *_i64(a,uint32(h)+8)
*_i64(a,uint32(l)+8)=cj
bi=int32(*_u8(a,uint32(l0)))
if bi==1{goto U
}
V: *_i32(a,uint32(f))=l
d:ap=16
aq=f+ap
if uint32(aq)<uint32(g+ae<<4){A=A+ap
f=aq
goto N
}
goto c
W:P= *_i32(a,uint32(C))
*_i32(a,uint32(f))=P
bq= *_i32(a,uint32(P))
*_i32(a,uint32(P))=bq+1
goto d
O:J=base.I64_rotl(base.I64_extend_i32_u(ag),int64(61))
ah=0
ba=int32(*_u8(a,uint32(k)+8))
if ba&4!=0{goto X
}
aj= *_i32(a,uint32(k)+16)
bd= *_i32(a,uint32(k)+12)
ak= *_i32(a,uint32(aj+(bd|base.I32_wrap_i64(J))<<2))
if ak== -1{O=ah
goto g
}
al=ak
Y:B=al+aj
ci= *_i64(a,uint32(B)+16)
if ci!=J{goto k
}
be= *_i32(a,uint32(B)+24)
if be!=0{goto k
}
C=B
l:if C!=0{goto W
}
bf=int32(*_u8(a,uint32(N)))
an=bf
goto P
g:C=O
goto l
X:ch=int64(*_u32(a,uint32(k)+20))
if uint64(J)<uint64(ch){goto Z
}
aa:C=0
goto l
Z:bb= *_i32(a,uint32(k)+16)
ai=bb+base.I32_wrap_i64(J)<<4
bc=int32(*_u8(a,uint32(ai)+8))
if bc!=0{O=ai
goto g
}
goto aa
ab:O=ah
goto g
k:am= *_i32(a,uint32(B)+12)
if am!= -1{al=am
goto Y
}
goto ab
Q:bn= *_i32(a,uint32(l0)+64)
if bn==h{goto ac
}
bo=Fn956(m,l0,h)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(f))=bo
goto d
R:bl=Fn955(m,l0,h)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(f))=bl
goto d
S:base.MemoryCopy(m,ao,h+20,s)
goto T
U: *_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=l
bj=Fn13300(m,k,base.I64_rotl(base.I64_extend_i32_u(h),int64(61)),c)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto V
ac: *_i32(a,uint32(f))=23707240
*_i32(a,uint32(N))=7
goto d
y:if Q==0{goto c
}
n=l0+8
o=z+y
d=g
ad:ck= *_i64(a,uint32(o)+24)
*_i64(a,uint32(d)+24)=ck
cl= *_i64(a,uint32(o)+16)
*_i64(a,uint32(d)+16)=cl
R=d+8
aU= *_i64(a,uint32(o)+8)
*_i64(a,uint32(R))=aU
cm= *_i64(a,uint32(o))
*_i64(a,uint32(d))=cm
as=base.I32_wrap_i64(aU)
if uint32(as&255)<6{goto e
}
br= *_i32(a,uint32(l0)+64)
bs= *_i32(a,uint32(d))
at=br+bs
*_i32(a,uint32(d))=at
bt=int32(*_u8(a,uint32(l0)))
if bt==1{goto ae
}
aA=as
af:i= *_i32(a,uint32(d))
switch aA&255-7{case 0:goto ag
case 1,2:goto f
case 3:goto ah
default:}
t= *_i32(a,uint32(i)+16)
p=Fn11462(m,(t+28)&-8)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(p)+16)=t
*_i64(a,uint32(p))=94489280513
aB=p+20
if t!=0{goto ai
}
aj:bB=0
*_u8(a,uint32(t+aB))=uint8(bB)
cp= *_i64(a,uint32(i)+8)
*_i64(a,uint32(p)+8)=cp
bC=int32(*_u8(a,uint32(l0)))
if bC==1{goto ak
}
al: *_i32(a,uint32(d))=p
e:aC=32
aD=d+aC
if uint32(aD)<uint32(ar){o=o+aC
d=aD
goto ad
}
goto c
am:T= *_i32(a,uint32(E))
*_i32(a,uint32(d))=T
bK= *_i32(a,uint32(T))
*_i32(a,uint32(T))=bK+1
goto e
ae:K=base.I64_rotl(base.I64_extend_i32_u(at),int64(61))
au=0
bu=int32(*_u8(a,uint32(n)+8))
if bu&4!=0{goto an
}
aw= *_i32(a,uint32(n)+16)
bx= *_i32(a,uint32(n)+12)
ax= *_i32(a,uint32(aw+(bx|base.I32_wrap_i64(K))<<2))
if ax== -1{S=au
goto h
}
ay=ax
ao:D=ay+aw
co= *_i64(a,uint32(D)+16)
if co!=K{goto m
}
by= *_i32(a,uint32(D)+24)
if by!=0{goto m
}
E=D
n:if E!=0{goto am
}
bz=int32(*_u8(a,uint32(R)))
aA=bz
goto af
h:E=S
goto n
an:cn=int64(*_u32(a,uint32(n)+20))
if uint64(K)<uint64(cn){goto ap
}
aq:E=0
goto n
ap:bv= *_i32(a,uint32(n)+16)
av=bv+base.I32_wrap_i64(K)<<4
bw=int32(*_u8(a,uint32(av)+8))
if bw!=0{S=av
goto h
}
goto aq
ar:S=au
goto h
m:az= *_i32(a,uint32(D)+12)
if az!= -1{ay=az
goto ao
}
goto ar
ag:bH= *_i32(a,uint32(l0)+64)
if bH==i{goto as
}
bI=Fn956(m,l0,i)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(d))=bI
goto e
ah:bF=Fn955(m,l0,i)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(d))=bF
goto e
ai:base.MemoryCopy(m,aB,i+20,t)
goto aj
ak: *_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=p
bD=Fn13300(m,n,base.I64_rotl(base.I64_extend_i32_u(i),int64(61)),c)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto al
as: *_i32(a,uint32(d))=23707240
*_i32(a,uint32(R))=7
goto e
A: *_i32(a,uint32(e+8))=0
goto b
B:U=0
goto j
C:U=G
goto j
D:base.MemoryCopy(m,aG,G+20,v)
goto E
at:X= *_i32(a,uint32(I))
*_i32(a,uint32(e))=X
b9= *_i32(a,uint32(X))
*_i32(a,uint32(X))=b9+1
goto b
F:L=base.I64_rotl(base.I64_extend_i32_u(aI),int64(61))
aJ=0
bT=int32(*_u8(a,uint32(q)+8))
if bT&4!=0{goto au
}
aL= *_i32(a,uint32(q)+16)
bW= *_i32(a,uint32(q)+12)
aM= *_i32(a,uint32(aL+(bW|base.I32_wrap_i64(L))<<2))
if aM== -1{W=aJ
goto i
}
aN=aM
av:H=aN+aL
cu= *_i64(a,uint32(H)+16)
if cu!=L{goto o
}
bX= *_i32(a,uint32(H)+24)
if bX!=0{goto o
}
I=H
p:if I!=0{goto at
}
bY=int32(*_u8(a,uint32(V)))
aP=bY
goto G
i:I=W
goto p
au:ct=int64(*_u32(a,uint32(q)+20))
if uint64(L)<uint64(ct){goto aw
}
ax:I=0
goto p
aw:bU= *_i32(a,uint32(q)+16)
aK=bU+base.I32_wrap_i64(L)<<4
bV=int32(*_u8(a,uint32(aK)+8))
if bV!=0{W=aK
goto i
}
goto ax
ay:W=aJ
goto i
o:aO= *_i32(a,uint32(H)+12)
if aO!= -1{aN=aO
goto av
}
goto ay
H:b6= *_i32(a,uint32(l0)+64)
if b6==j{goto az
}
b7=Fn956(m,l0,j)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(e))=b7
goto b
I:b4=Fn955(m,l0,j)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
*_i32(a,uint32(e))=b4
goto b
J:base.MemoryCopy(m,aQ,j+20,x)
goto K
L: *_i32(a,uint32(c)+8)=13
*_i32(a,uint32(c))=r
b2=Fn13300(m,q,base.I64_rotl(base.I64_extend_i32_u(j),int64(61)),c)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto M
az: *_i32(a,uint32(e))=23707240
*_i32(a,uint32(V))=7
goto b
}
func Fn1139(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,aI,aJ,J,aK,aL,aM,c,aN,aO,aP,aQ,K,L,d,aR int32
var N,O,aS,aT,aU,i,aV,P,Q,aW,aX,aY,j,aZ,k,a0 int32
var R,a1,a2,a3,l,a4,a5,e,a6,S,T,a7,a8,a9,n,ba int32
var U,V,bb,bc,bd,o,be,p,bf,W,bg,bh,bi,q,bj,bk int32
var X,f,bl,Y,Z,bm,bn,bo,r,bp,aa,ab,bq,br,bs,s int32
var bt,t,bu,ac,bv,bw,bx,u,by,bz,bA,ad,ae,bB,bC,bD int32
var v,bE,af,ag,bF,bG,bH,w,bI,bJ,ah,ai,bK,bL,bM,x int32
var bN,aj,ak,bO,bP,bQ,y,bR,bS,al,am,bT,bU,bV,z,bW int32
var an,ao,bX,bY,bZ,A,b0,b1,ap,aq,b2,b3,b4,B,b5,ar int32
var as,b6,b7,b8,C,b9,ca,at,au,cb,cc,cd,D,ce,av,aw int32
var cf,cg,ch,E,ci,cj,ax,ay,ck,cl,cm,F,cn,az,aA,co int32
var cp,cq,G,cr,cs,aB,aC,ct,cu,cv,H,cw,aD,aE,cx,cy int32
var cz,I,cA,cB,aF,cC,cD,cE,g,cF,cG,cH,cI,cJ,aG,cK int32
var cL,cM,h,cN,cO,cP,cQ,aH,cR int32
var cS,cT,cU int64
b=28090392
aI= *(*int32)(unsafe.Add(a,_consts[2]))
*(*int32)(unsafe.Add(a,_consts[3]))=aI
aJ=int32(*_u8(a,uint32(l0-31)))
if aJ!=0{goto o
}
p:K=l0-496
L=l0-488
d= *_i32(a,uint32(L))
if d==0{goto b
}
aR= *_i32(a,uint32(d))
if aR==0{goto c
}
N= *_i32(a,uint32(d)+12)
if N!=0{goto q
}
r:P= *_i32(a,uint32(d)+16)
if P==0{goto c
}
Q= *(*int32)(unsafe.Add(a,_consts[3]))
aW= *(*int32)(unsafe.Add(a,_consts[4]))
if Q==aW{goto s
}
j=Q
t: *_i32(a,uint32(j)+8)=776
*_i32(a,uint32(j))=P
aZ= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=aZ+16
c:k= *_i32(a,uint32(L))
a0=int32(*_u8(a,uint32(k)+41))
if a0==0{goto b
}
R= *(*int32)(unsafe.Add(a,_consts[3]))
a1= *(*int32)(unsafe.Add(a,_consts[4]))
if R==a1{goto u
}
l=R
v:cS= *_i64(a,uint32(k)+32)
a4= *_i32(a,uint32(k)+40)
*_i32(a,uint32(l)+8)=a4
*_i64(a,uint32(l))=cS
a5= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=a5+16
b:e= *_i32(a,uint32(K))
if e==0{goto d
}
a6= *_i32(a,uint32(e))
if a6==0{goto e
}
S= *_i32(a,uint32(e)+12)
if S!=0{goto w
}
x:U= *_i32(a,uint32(e)+16)
if U==0{goto e
}
V= *(*int32)(unsafe.Add(a,_consts[3]))
bb= *(*int32)(unsafe.Add(a,_consts[4]))
if V==bb{goto y
}
o=V
z: *_i32(a,uint32(o)+8)=776
*_i32(a,uint32(o))=U
be= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=be+16
e:p= *_i32(a,uint32(K))
bf=int32(*_u8(a,uint32(p)+49))
if bf==0{goto d
}
W= *(*int32)(unsafe.Add(a,_consts[3]))
bg= *(*int32)(unsafe.Add(a,_consts[4]))
if W==bg{goto A
}
q=W
B:cT= *_i64(a,uint32(p)+40)
bj= *_i32(a,uint32(p)+48)
*_i32(a,uint32(q)+8)=bj
*_i64(a,uint32(q))=cT
bk= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=bk+16
d:X=l0-492
f= *_i32(a,uint32(X))
if f==0{goto f
}
bl= *_i32(a,uint32(f))
if bl==0{goto g
}
Y= *_i32(a,uint32(f)+12)
if Y!=0{goto C
}
D:aa= *_i32(a,uint32(f)+16)
if aa==0{goto g
}
ab= *(*int32)(unsafe.Add(a,_consts[3]))
bq= *(*int32)(unsafe.Add(a,_consts[4]))
if ab==bq{goto E
}
s=ab
F: *_i32(a,uint32(s)+8)=776
*_i32(a,uint32(s))=aa
bt= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=bt+16
g:t= *_i32(a,uint32(X))
bu=int32(*_u8(a,uint32(t)+49))
if bu==0{goto f
}
ac= *(*int32)(unsafe.Add(a,_consts[3]))
bv= *(*int32)(unsafe.Add(a,_consts[4]))
if ac==bv{goto G
}
u=ac
H:cU= *_i64(a,uint32(t)+40)
by= *_i32(a,uint32(t)+48)
*_i32(a,uint32(u)+8)=by
*_i64(a,uint32(u))=cU
bz= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=bz+16
f:bA= *_i32(a,uint32(l0-464))
if bA==0{goto h
}
ad= *_i32(a,uint32(l0-452))
if ad!=0{goto I
}
J:af= *_i32(a,uint32(l0-448))
if af==0{goto h
}
ag= *(*int32)(unsafe.Add(a,_consts[3]))
bF= *(*int32)(unsafe.Add(a,_consts[4]))
if ag==bF{goto K
}
w=ag
L: *_i32(a,uint32(w)+8)=776
*_i32(a,uint32(w))=af
bI= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=bI+16
h:bJ= *_i32(a,uint32(l0-444))
if bJ==0{goto i
}
ah= *_i32(a,uint32(l0-432))
if ah!=0{goto M
}
N:aj= *_i32(a,uint32(l0-428))
if aj==0{goto i
}
ak= *(*int32)(unsafe.Add(a,_consts[3]))
bO= *(*int32)(unsafe.Add(a,_consts[4]))
if ak==bO{goto O
}
y=ak
P: *_i32(a,uint32(y)+8)=776
*_i32(a,uint32(y))=aj
bR= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=bR+16
i:bS= *_i32(a,uint32(l0-424))
if bS==0{goto j
}
al= *_i32(a,uint32(l0-412))
if al!=0{goto Q
}
R:an= *_i32(a,uint32(l0-408))
if an==0{goto j
}
ao= *(*int32)(unsafe.Add(a,_consts[3]))
bX= *(*int32)(unsafe.Add(a,_consts[4]))
if ao==bX{goto S
}
A=ao
T: *_i32(a,uint32(A)+8)=776
*_i32(a,uint32(A))=an
b0= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=b0+16
j:b1= *_i32(a,uint32(l0-404))
if b1==0{goto k
}
ap= *_i32(a,uint32(l0-392))
if ap!=0{goto U
}
V:ar= *_i32(a,uint32(l0-388))
if ar==0{goto k
}
as= *(*int32)(unsafe.Add(a,_consts[3]))
b6= *(*int32)(unsafe.Add(a,_consts[4]))
if as==b6{goto W
}
C=as
X: *_i32(a,uint32(C)+8)=776
*_i32(a,uint32(C))=ar
b9= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=b9+16
k:ca= *_i32(a,uint32(l0-384))
if ca==0{goto l
}
at= *_i32(a,uint32(l0-372))
if at!=0{goto Y
}
Z:av= *_i32(a,uint32(l0-368))
if av==0{goto l
}
aw= *(*int32)(unsafe.Add(a,_consts[3]))
cf= *(*int32)(unsafe.Add(a,_consts[4]))
if aw==cf{goto aa
}
E=aw
ab: *_i32(a,uint32(E)+8)=776
*_i32(a,uint32(E))=av
ci= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=ci+16
l:cj= *_i32(a,uint32(l0-364))
if cj==0{goto m
}
ax= *_i32(a,uint32(l0-352))
if ax!=0{goto ac
}
ad:az= *_i32(a,uint32(l0-348))
if az==0{goto m
}
aA= *(*int32)(unsafe.Add(a,_consts[3]))
co= *(*int32)(unsafe.Add(a,_consts[4]))
if aA==co{goto ae
}
G=aA
af: *_i32(a,uint32(G)+8)=776
*_i32(a,uint32(G))=az
cr= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=cr+16
m:cs= *_i32(a,uint32(l0-344))
if cs==0{goto n
}
aB= *_i32(a,uint32(l0-332))
if aB!=0{goto ag
}
ah:aD= *_i32(a,uint32(l0-328))
if aD==0{goto n
}
aE= *(*int32)(unsafe.Add(a,_consts[3]))
cx= *(*int32)(unsafe.Add(a,_consts[4]))
if aE==cx{goto ai
}
I=aE
aj: *_i32(a,uint32(I)+8)=776
*_i32(a,uint32(I))=aD
cA= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=cA+16
n:cB=int32(*_u8(a,uint32(l0-471)))
if cB!=0{goto ak
}
al:cJ=int32(*_u8(a,uint32(l0-15)))
if cJ!=0{goto am
}
an:aH= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(l1))=aH
cR= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(l2))=(cR-aH)>>4
return 0
o:J= *(*int32)(unsafe.Add(a,_consts[3]))
aK= *(*int32)(unsafe.Add(a,_consts[4]))
if J==aK{goto ao
}
c=J
ap:aN= *_i32(a,uint32(l0-36))
aO= *_i32(a,uint32(l0-40))
aP= *_i32(a,uint32(l0-32))
*_i32(a,uint32(c)+8)=aP
*_i32(a,uint32(c)+4)=aN
*_i32(a,uint32(c))=aO
aQ= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=aQ+16
goto p
ao:Fn13218(m,b)
a=m.M
aL=m.ExcPending
if aL==0{aM= *(*int32)(unsafe.Add(a,_consts[3]))
c=aM
goto ap
}
a:return 0
q:O= *(*int32)(unsafe.Add(a,_consts[3]))
aS= *(*int32)(unsafe.Add(a,_consts[4]))
if O==aS{goto aq
}
i=O
ar: *_i32(a,uint32(i)+8)=776
*_i32(a,uint32(i))=N
aV= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=aV+16
goto r
aq:Fn13218(m,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *(*int32)(unsafe.Add(a,_consts[3]))
i=aU
goto ar
s:Fn13218(m,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *(*int32)(unsafe.Add(a,_consts[3]))
j=aY
goto t
u:Fn13218(m,b)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *(*int32)(unsafe.Add(a,_consts[3]))
l=a3
goto v
w:T= *(*int32)(unsafe.Add(a,_consts[3]))
a7= *(*int32)(unsafe.Add(a,_consts[4]))
if T==a7{goto as
}
n=T
at: *_i32(a,uint32(n)+8)=776
*_i32(a,uint32(n))=S
ba= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=ba+16
goto x
as:Fn13218(m,b)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *(*int32)(unsafe.Add(a,_consts[3]))
n=a9
goto at
y:Fn13218(m,b)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *(*int32)(unsafe.Add(a,_consts[3]))
o=bd
goto z
A:Fn13218(m,b)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *(*int32)(unsafe.Add(a,_consts[3]))
q=bi
goto B
C:Z= *(*int32)(unsafe.Add(a,_consts[3]))
bm= *(*int32)(unsafe.Add(a,_consts[4]))
if Z==bm{goto au
}
r=Z
av: *_i32(a,uint32(r)+8)=776
*_i32(a,uint32(r))=Y
bp= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=bp+16
goto D
au:Fn13218(m,b)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *(*int32)(unsafe.Add(a,_consts[3]))
r=bo
goto av
E:Fn13218(m,b)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *(*int32)(unsafe.Add(a,_consts[3]))
s=bs
goto F
G:Fn13218(m,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *(*int32)(unsafe.Add(a,_consts[3]))
u=bx
goto H
I:ae= *(*int32)(unsafe.Add(a,_consts[3]))
bB= *(*int32)(unsafe.Add(a,_consts[4]))
if ae==bB{goto aw
}
v=ae
ax: *_i32(a,uint32(v)+8)=776
*_i32(a,uint32(v))=ad
bE= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=bE+16
goto J
aw:Fn13218(m,b)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *(*int32)(unsafe.Add(a,_consts[3]))
v=bD
goto ax
K:Fn13218(m,b)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *(*int32)(unsafe.Add(a,_consts[3]))
w=bH
goto L
M:ai= *(*int32)(unsafe.Add(a,_consts[3]))
bK= *(*int32)(unsafe.Add(a,_consts[4]))
if ai==bK{goto ay
}
x=ai
az: *_i32(a,uint32(x)+8)=776
*_i32(a,uint32(x))=ah
bN= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=bN+16
goto N
ay:Fn13218(m,b)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *(*int32)(unsafe.Add(a,_consts[3]))
x=bM
goto az
O:Fn13218(m,b)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *(*int32)(unsafe.Add(a,_consts[3]))
y=bQ
goto P
Q:am= *(*int32)(unsafe.Add(a,_consts[3]))
bT= *(*int32)(unsafe.Add(a,_consts[4]))
if am==bT{goto aA
}
z=am
aB: *_i32(a,uint32(z)+8)=776
*_i32(a,uint32(z))=al
bW= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=bW+16
goto R
aA:Fn13218(m,b)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV= *(*int32)(unsafe.Add(a,_consts[3]))
z=bV
goto aB
S:Fn13218(m,b)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *(*int32)(unsafe.Add(a,_consts[3]))
A=bZ
goto T
U:aq= *(*int32)(unsafe.Add(a,_consts[3]))
b2= *(*int32)(unsafe.Add(a,_consts[4]))
if aq==b2{goto aC
}
B=aq
aD: *_i32(a,uint32(B)+8)=776
*_i32(a,uint32(B))=ap
b5= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=b5+16
goto V
aC:Fn13218(m,b)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *(*int32)(unsafe.Add(a,_consts[3]))
B=b4
goto aD
W:Fn13218(m,b)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *(*int32)(unsafe.Add(a,_consts[3]))
C=b8
goto X
Y:au= *(*int32)(unsafe.Add(a,_consts[3]))
cb= *(*int32)(unsafe.Add(a,_consts[4]))
if au==cb{goto aE
}
D=au
aF: *_i32(a,uint32(D)+8)=776
*_i32(a,uint32(D))=at
ce= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=ce+16
goto Z
aE:Fn13218(m,b)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd= *(*int32)(unsafe.Add(a,_consts[3]))
D=cd
goto aF
aa:Fn13218(m,b)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *(*int32)(unsafe.Add(a,_consts[3]))
E=ch
goto ab
ac:ay= *(*int32)(unsafe.Add(a,_consts[3]))
ck= *(*int32)(unsafe.Add(a,_consts[4]))
if ay==ck{goto aG
}
F=ay
aH: *_i32(a,uint32(F)+8)=776
*_i32(a,uint32(F))=ax
cn= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=cn+16
goto ad
aG:Fn13218(m,b)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm= *(*int32)(unsafe.Add(a,_consts[3]))
F=cm
goto aH
ae:Fn13218(m,b)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *(*int32)(unsafe.Add(a,_consts[3]))
G=cq
goto af
ag:aC= *(*int32)(unsafe.Add(a,_consts[3]))
ct= *(*int32)(unsafe.Add(a,_consts[4]))
if aC==ct{goto aI
}
H=aC
aJ: *_i32(a,uint32(H)+8)=776
*_i32(a,uint32(H))=aB
cw= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=cw+16
goto ah
aI:Fn13218(m,b)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *(*int32)(unsafe.Add(a,_consts[3]))
H=cv
goto aJ
ai:Fn13218(m,b)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz= *(*int32)(unsafe.Add(a,_consts[3]))
I=cz
goto aj
ak:aF= *(*int32)(unsafe.Add(a,_consts[3]))
cC= *(*int32)(unsafe.Add(a,_consts[4]))
if aF==cC{goto aK
}
g=aF
aL:cF= *_i32(a,uint32(l0-476))
cG= *_i32(a,uint32(l0-480))
cH= *_i32(a,uint32(l0-472))
*_i32(a,uint32(g)+8)=cH
*_i32(a,uint32(g)+4)=cF
*_i32(a,uint32(g))=cG
cI= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=cI+16
goto al
aK:Fn13218(m,b)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE= *(*int32)(unsafe.Add(a,_consts[3]))
g=cE
goto aL
am:aG= *(*int32)(unsafe.Add(a,_consts[3]))
cK= *(*int32)(unsafe.Add(a,_consts[4]))
if aG==cK{goto aM
}
h=aG
aN:cN= *_i32(a,uint32(l0-20))
cO= *_i32(a,uint32(l0-24))
cP= *_i32(a,uint32(l0-16))
*_i32(a,uint32(h)+8)=cP
*_i32(a,uint32(h)+4)=cN
*_i32(a,uint32(h))=cO
cQ= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=cQ+16
goto an
aM:Fn13218(m,b)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM= *(*int32)(unsafe.Add(a,_consts[3]))
h=cM
goto aN
}
func Fn2200(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,p,x,k,y,z,A,B,C,D,b,E,F,G,l int32
var H,I,n,J,q,K,L,N,O,P,o,Q,r,R,S,T int32
var U,V,W,X,Y,s,Z,c,aa,ab,ac,g,ad,ae,af,ag int32
var ah,ai,aj,ak,al,am,an,d,ao,ap,aq,h,ar,as,at,au int32
var av,aw,ax,ay,az,aA,aB,e,aC,aD,aE,i,aF,aG,aH,aI int32
var aJ,aK,aL,aM,aN,aO,aP,f,aQ,aR,aS,j,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1 int32
var t,u int64
_,_=N,T
v=m.G0
w=m.G4
if v-w<65536{goto b
}
p=0
base.MemoryFill(m,int32(27975176),p,int32(72))
x=m.G0
k=x-384
m.G0=k
base.MemoryFill(m,k+8,p,int32(376))
y= *(*int32)(unsafe.Add(a,_consts[5]))
z=m.T0[y].(func(*base.Module,int32,int32,int32)int32)(m,8419048,6,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(k)+368)=26961152
*_i32(a,uint32(k)+288)=23768808
*_i32(a,uint32(k)+12)=z
B=Fn11600(m,k+8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[6]))=B
m.G0=k+384
D=m.G0
b=D-640
m.G0=b
base.MemoryCopy(m,b- -64,int32(10428224),int32(192))
base.MemoryFill(m,b+264,int32(0),int32(376))
E= *(*int32)(unsafe.Add(a,_consts[5]))
F=m.T0[E].(func(*base.Module,int32,int32,int32)int32)(m,8652569,7,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+544)=23768808
*_i32(a,uint32(b)+268)=F
*_i32(a,uint32(b)+624)=b- -64
l=Fn11599(m,b+264)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[7]))=l
*_i32(a,uint32(l)+308)=1456
*_i32(a,uint32(l)+304)=1457
*_i32(a,uint32(l)+292)=1458
I= *_i32(a,uint32(l)+16)
*_i32(a,uint32(l)+16)=I|65568
*_i32(a,uint32(b)+56)=0
n=Fn11413(m,24)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(n)+16)=3
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=644245094401
q=0
*_u8(a,uint32(n)+23)=uint8(q)
K=int32(*(*uint8)(unsafe.Add(a,_consts[8])))
*_u8(a,uint32(n)+22)=uint8(K)
L=int32(*(*uint16)(unsafe.Add(a,_consts[9])))
*_u16(a,uint32(n)+20)=uint16(L)
t=4389456576512
*_i64(a,uint32(b)+40)=t
*_i64(a,uint32(b)+24)=t
N=Fn11611(m,l,n,b+48,129,q,b+24)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[7]))
o=Fn11413(m,32)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(o)+16)=5
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=644245094401
r=0
*_u8(a,uint32(o)+25)=uint8(r)
R=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
*_u8(a,uint32(o)+24)=uint8(R)
S= *(*int32)(unsafe.Add(a,_consts[11]))
*_i32(a,uint32(o)+20)=S
u=4389456576512
*_i64(a,uint32(b)+32)=u
*_i64(a,uint32(b)+16)=u
T=Fn11611(m,P,o,b+48,129,r,b+16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(b))=V
W= *(*int32)(unsafe.Add(a,_consts[7]))
Fn11598(m,W,1,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=27974944
base.MemoryCopy(m,Y,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[13]))=1313
*(*int32)(unsafe.Add(a,_consts[14]))=1287
*(*int32)(unsafe.Add(a,_consts[15]))=1314
*(*int32)(unsafe.Add(a,_consts[16]))=1315
s=0
*(*int32)(unsafe.Add(a,_consts[17]))=s
m.G0=b+640
Z=m.G0
c=Z-1744
m.G0=c
base.MemoryCopy(m,c+16,int32(10421792),int32(1344))
base.MemoryFill(m,c+1368,s,int32(376))
aa= *(*int32)(unsafe.Add(a,_consts[5]))
ab=m.T0[aa].(func(*base.Module,int32,int32,int32)int32)(m,8686317,6,1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(c)+1648)=23768808
*_i32(a,uint32(c)+1372)=ab
*_i32(a,uint32(c)+1728)=c+16
g=Fn11599(m,c+1368)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[18]))=g
*_i32(a,uint32(g)+308)=1321
*_i32(a,uint32(g)+304)=1322
*_i32(a,uint32(g)+296)=1323
*_i32(a,uint32(g)+292)=1324
ae= *_i32(a,uint32(g)+16)
*_i32(a,uint32(g)+16)=ae|32
Fn11628(m,g,9167230,12,8)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(c))=ag
ah= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(c)+4)=ah
ai= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(c)+8)=ai
aj= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(c)+12)=aj
ak= *(*int32)(unsafe.Add(a,_consts[18]))
Fn11598(m,ak,4,c)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=27974632
base.MemoryCopy(m,am,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[22]))=1284
*(*int32)(unsafe.Add(a,_consts[23]))=8
*(*int32)(unsafe.Add(a,_consts[24]))=1285
*(*int32)(unsafe.Add(a,_consts[25]))=1286
*(*int32)(unsafe.Add(a,_consts[26]))=1287
*(*int32)(unsafe.Add(a,_consts[27]))=1288
*(*int32)(unsafe.Add(a,_consts[28]))=1289
*(*int32)(unsafe.Add(a,_consts[29]))=1290
*(*int32)(unsafe.Add(a,_consts[30]))=1291
*(*int32)(unsafe.Add(a,_consts[31]))=1292
*(*int32)(unsafe.Add(a,_consts[32]))=1293
*(*int32)(unsafe.Add(a,_consts[33]))=1294
m.G0=c+1744
an=m.G0
d=an-1872
m.G0=d
base.MemoryCopy(m,d+16,int32(10426624),int32(1472))
base.MemoryFill(m,d+1496,int32(0),int32(376))
ao= *(*int32)(unsafe.Add(a,_consts[5]))
ap=m.T0[ao].(func(*base.Module,int32,int32,int32)int32)(m,8696215,6,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(d)+1776)=23768808
*_i32(a,uint32(d)+1500)=ap
*_i32(a,uint32(d)+1856)=d+16
h=Fn11599(m,d+1496)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[34]))=h
*_i32(a,uint32(h)+308)=1407
*_i32(a,uint32(h)+304)=1408
*_i32(a,uint32(h)+296)=1409
*_i32(a,uint32(h)+292)=1410
as= *_i32(a,uint32(h)+16)
*_i32(a,uint32(h)+16)=as|32
Fn11628(m,h,9167230,12,8)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(d))=au
av= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(d)+4)=av
aw= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(d)+8)=aw
ax= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(d)+12)=ax
ay= *(*int32)(unsafe.Add(a,_consts[34]))
Fn11598(m,ay,4,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA=27974840
base.MemoryCopy(m,aA,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[35]))=1304
*(*int32)(unsafe.Add(a,_consts[36]))=1284
*(*int32)(unsafe.Add(a,_consts[37]))=8
*(*int32)(unsafe.Add(a,_consts[38]))=1305
*(*int32)(unsafe.Add(a,_consts[39]))=1306
*(*int32)(unsafe.Add(a,_consts[40]))=1307
*(*int32)(unsafe.Add(a,_consts[41]))=1308
*(*int32)(unsafe.Add(a,_consts[42]))=1287
*(*int32)(unsafe.Add(a,_consts[43]))=1309
*(*int32)(unsafe.Add(a,_consts[44]))=1310
*(*int32)(unsafe.Add(a,_consts[45]))=1311
*(*int32)(unsafe.Add(a,_consts[46]))=1312
m.G0=d+1872
aB=m.G0
e=aB-1616
m.G0=e
base.MemoryCopy(m,e+16,int32(10424144),int32(1216))
base.MemoryFill(m,e+1240,int32(0),int32(376))
aC= *(*int32)(unsafe.Add(a,_consts[5]))
aD=m.T0[aC].(func(*base.Module,int32,int32,int32)int32)(m,8517192,6,1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(e)+1520)=23768808
*_i32(a,uint32(e)+1244)=aD
*_i32(a,uint32(e)+1600)=e+16
i=Fn11599(m,e+1240)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[47]))=i
*_i32(a,uint32(i)+308)=1366
*_i32(a,uint32(i)+304)=1367
*_i32(a,uint32(i)+296)=1368
*_i32(a,uint32(i)+292)=1369
aG= *_i32(a,uint32(i)+16)
*_i32(a,uint32(i)+16)=aG|32
Fn11628(m,i,9167230,12,8)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(e))=aI
aJ= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(e)+4)=aJ
aK= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(e)+8)=aK
aL= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(e)+12)=aL
aM= *(*int32)(unsafe.Add(a,_consts[47]))
Fn11598(m,aM,4,e)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=27974736
base.MemoryCopy(m,aO,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[48]))=1287
*(*int32)(unsafe.Add(a,_consts[49]))=8
*(*int32)(unsafe.Add(a,_consts[50]))=1295
*(*int32)(unsafe.Add(a,_consts[51]))=1296
*(*int32)(unsafe.Add(a,_consts[52]))=1297
*(*int32)(unsafe.Add(a,_consts[53]))=1298
*(*int32)(unsafe.Add(a,_consts[54]))=1299
*(*int32)(unsafe.Add(a,_consts[55]))=1300
*(*int32)(unsafe.Add(a,_consts[56]))=1301
*(*int32)(unsafe.Add(a,_consts[57]))=1302
*(*int32)(unsafe.Add(a,_consts[58]))=1303
m.G0=e+1616
aP=m.G0
f=aP-912
m.G0=f
base.MemoryCopy(m,f+16,int32(10428736),int32(512))
base.MemoryFill(m,f+536,int32(0),int32(376))
aQ= *(*int32)(unsafe.Add(a,_consts[5]))
aR=m.T0[aQ].(func(*base.Module,int32,int32,int32)int32)(m,8695678,7,1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(f)+816)=23768808
*_i32(a,uint32(f)+540)=aR
*_i32(a,uint32(f)+896)=f+16
j=Fn11599(m,f+536)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[59]))=j
*_i32(a,uint32(j)+308)=1464
*_i32(a,uint32(j)+304)=1465
*_i32(a,uint32(j)+296)=1466
*_i32(a,uint32(j)+292)=1467
aU= *_i32(a,uint32(j)+16)
*_i32(a,uint32(j)+16)=aU|32
Fn11628(m,j,9167230,12,8)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(f))=aW
aX= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(f)+4)=aX
aY= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(f)+8)=aY
aZ= *(*int32)(unsafe.Add(a,_consts[59]))
Fn11598(m,aZ,3,f)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=27975048
base.MemoryCopy(m,a1,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[60]))=1284
*(*int32)(unsafe.Add(a,_consts[61]))=80
*(*int32)(unsafe.Add(a,_consts[62]))=1316
*(*int32)(unsafe.Add(a,_consts[63]))=1317
*(*int32)(unsafe.Add(a,_consts[64]))=1287
*(*int32)(unsafe.Add(a,_consts[65]))=1318
*(*int32)(unsafe.Add(a,_consts[66]))=1319
*(*int32)(unsafe.Add(a,_consts[67]))=1320
m.G0=f+912
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn2431(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,v,b,w,x,y,f,e,z,g,h,i,A,B,C int32
var j,k,D,E,F,G,H,I,J,K,L,N,O,P,Q,R int32
var S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah int32
var ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax int32
var ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN int32
var aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3 int32
var a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj int32
var bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz int32
var bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP int32
var bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5 int32
var b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl int32
var cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA,cB int32
var cC,cD,cE,cF,cG,cH,cI,cJ,cK,l,cL,cM,n,cN,o,d int32
var cO,p,q,cP,r,cQ,c,cR,s,cS,cT,cU int32
var cV,cW,cX,cY int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=G,I,K,N,P,R,T,V,X,Z,ab,ad,af,ah,aj,al
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=an,ap,ar,at,av,ax,az,aB,aD,aF,aH,aJ,aL,aN,aP,aR
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aT,aV,aX,aZ,a1,a3,a5,a7,a9,bb,bd,bf,bh,bj,bl,bn
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bp,br,bt,bv,bx,bz,bB,bD,bF,bH,bJ,bL,bN,bP,bR,bT
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bV,bX,bZ,b1,b3,b5,b7,b9,cb,cd,cf,ch,cj,cl,cn,cp
_,_,_,_,_,_,_,_,_=cr,ct,cv,cx,cz,cB,cD,cF,cH
t=m.G0
u=m.G4
if t-u<65536{goto b
}
v=m.G0
b=v-384
m.G0=b
base.MemoryFill(m,b+8,int32(0),int32(376))
w= *(*int32)(unsafe.Add(a,_consts[5]))
x=m.T0[w].(func(*base.Module,int32,int32,int32)int32)(m,8966714,7,1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=0
*_i32(a,uint32(b)+368)=f
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=x
e=Fn11597(m,b+8,f,536879136)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[68]))=e
*_i32(a,uint32(e)+292)=1594
g=27976124
*_i32(a,uint32(e)+280)=g
base.MemoryCopy(m,g,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[69]))=207
*(*int32)(unsafe.Add(a,_consts[70]))=1595
*(*int32)(unsafe.Add(a,_consts[71]))=1596
h=8
*(*int32)(unsafe.Add(a,_consts[72]))=h
i=0
*(*int32)(unsafe.Add(a,_consts[73]))=i
base.MemoryFill(m,b+h,i,int32(376))
A= *(*int32)(unsafe.Add(a,_consts[5]))
B=m.T0[A].(func(*base.Module,int32,int32,int32)int32)(m,8478925,6,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=0
*_i32(a,uint32(b)+368)=j
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=B
k=Fn11597(m,b+8,j,536879136)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[74]))=k
*_i32(a,uint32(k)+292)=1597
E=27976228
base.MemoryCopy(m,E,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[75]))=1598
*(*int32)(unsafe.Add(a,_consts[76]))=1599
*(*int32)(unsafe.Add(a,_consts[77]))=8
*(*int32)(unsafe.Add(a,_consts[78]))=0
*(*int32)(unsafe.Add(a,_consts[79]))=1600
Fn13406(m,21252528,l1,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn11936(m,9285499,8,256,1,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn11936(m,9285523,7,1,1,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn11936(m,9277929,7,2,1,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=Fn11936(m,9283345,8,2,1,l1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn11936(m,9278207,7,4,1,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn11936(m,9238562,8,8,1,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn11936(m,9253624,7,16,1,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn11936(m,9240306,8,32,1,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn11936(m,9238540,7,64,1,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn11936(m,9331921,7,128,1,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn11936(m,9208081,17,101,1,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn11936(m,9317421,15,-5,1,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn11936(m,9317380,16,-2,1,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn11936(m,9318088,17,-3,1,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=Fn11936(m,9318106,23,-4,1,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn11936(m,9188409,21,-6,1,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn11936(m,9318345,15,0,1,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=Fn11936(m,9304436,11,0,1,l1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn11936(m,9310666,13,1,1,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=Fn11936(m,9261211,14,2,1,l1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=Fn11936(m,9318265,13,4,1,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn11936(m,9178227,11,1,1,l1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn11936(m,9316346,18,2,1,l1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=Fn11936(m,9264326,19,1,1,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn11936(m,9265750,17,2,1,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF=Fn11936(m,9272923,13,3,1,l1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn11936(m,9308784,18,0,1,l1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=Fn11936(m,9311853,21,1,1,l1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=Fn11936(m,9265165,17,2,1,l1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=Fn11936(m,9173147,18,3,1,l1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=Fn11936(m,9169024,19,4,1,l1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=Fn11936(m,9191235,16,0,1,l1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=Fn11936(m,9188431,20,1,1,l1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=Fn11936(m,9269062,14,2,1,l1)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=Fn11936(m,9291715,14,3,1,l1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn11936(m,9221152,14,4,1,l1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=Fn11936(m,9312371,18,5,1,l1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=Fn11936(m,9261247,8,1,1,l1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=Fn11936(m,9263178,10,2,1,l1)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7=Fn11936(m,9314583,18,3,1,l1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=Fn11936(m,9322719,11,4,1,l1)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=Fn11936(m,9314602,17,5,1,l1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd=Fn11936(m,9251924,12,6,1,l1)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf=Fn11936(m,9174015,7,7,1,l1)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=Fn11936(m,9298541,11,8,1,l1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj=Fn11936(m,9253730,14,9,1,l1)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=Fn11936(m,9251992,12,10,1,l1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=Fn11936(m,9322697,21,11,1,l1)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=Fn11936(m,9291691,11,12,1,l1)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br=Fn11936(m,9281674,11,13,1,l1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt=Fn11936(m,9281526,11,14,1,l1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv=Fn11936(m,9261234,12,15,1,l1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx=Fn11936(m,9229871,9,17,1,l1)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz=Fn11936(m,9321963,13,18,1,l1)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=Fn11936(m,9321599,8,19,1,l1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD=Fn11936(m,9223458,21,16,1,l1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=Fn11936(m,9389729,13,21,1,l1)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=Fn11936(m,9303104,12,20,1,l1)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=Fn11936(m,9292189,20,0,1,l1)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL=Fn11936(m,9304146,16,1,1,l1)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN=Fn11936(m,9292034,17,2,1,l1)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP=Fn11936(m,9264298,27,3,1,l1)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR=Fn11936(m,9265724,25,4,1,l1)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT=Fn11936(m,9317688,10,1,1,l1)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=Fn11936(m,9292678,17,0,1,l1)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX=Fn11936(m,9304163,20,1,1,l1)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ=Fn11936(m,9208035,21,2,1,l1)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1=Fn11936(m,9183876,19,3,1,l1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3=Fn11936(m,9288045,19,4,1,l1)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5=Fn11936(m,9196344,21,5,1,l1)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7=Fn11936(m,9223492,24,7,1,l1)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9=Fn11936(m,9223517,25,8,1,l1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb=Fn11936(m,9207626,17,6,1,l1)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd=Fn11936(m,9263718,23,9,1,l1)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf=Fn11936(m,9272837,17,10,1,l1)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch=Fn11936(m,9292517,19,11,1,l1)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj=Fn11936(m,9230983,18,12,1,l1)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl=Fn11939(m,9247848,10,9433035,1,l1)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn=Fn11936(m,9247503,16,2,1,l1)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp=Fn11936(m,9247439,16,4,1,l1)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr=Fn11936(m,9247800,18,0,1,l1)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct=Fn11939(m,9248022,16,9844351,1,l1)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv=Fn11936(m,9231227,13,0,1,l1)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx=Fn11936(m,9297846,15,8,1,l1)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz=Fn11936(m,9325156,14,16,1,l1)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB=Fn11936(m,9236686,13,32,1,l1)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD=Fn11936(m,9277464,14,64,1,l1)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
cF=Fn11936(m,9273795,16,128,1,l1)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH=Fn11936(m,9209403,15,248,1,l1)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ= *(*int32)(unsafe.Add(a,_consts[80]))
cK=Fn13251(m,cJ,8406138,12)
a=m.M
l= *_i32(a,uint32(cK))
cL= *(*int32)(unsafe.Add(a,_consts[81]))
cM= *_i32(a,uint32(cL)+336)
n=2
cN=int32(*_u8(a,uint32(l)))
o=0
d=Fn11708(m,l+32,cM,n,base.B2i32(cN!=n),o,o)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[81]))
q= *_i32(a,uint32(p)+376)
*_i32(a,uint32(d)+40)=q
cP= *_i32(a,uint32(q)+4)
if cP&64!=0{goto c
}
r=262
d: *_i32(a,uint32(d)+48)=r
cQ= *_i32(a,uint32(p)+340)
*_i32(a,uint32(d)+32)=cQ
c=Fn11413(m,56)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
*_i32(a,uint32(c)+16)=33
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=644245094401
s=0
*_u8(a,uint32(c)+53)=uint8(s)
cV= *(*int64)(unsafe.Add(a,_consts[82]))
*_i64(a,uint32(c)+20)=cV
cW= *(*int64)(unsafe.Add(a,_consts[83]))
*_i64(a,uint32(c)+28)=cW
cX= *(*int64)(unsafe.Add(a,_consts[84]))
*_i64(a,uint32(c)+36)=cX
cY= *(*int64)(unsafe.Add(a,_consts[85]))
*_i64(a,uint32(c)+44)=cY
cS=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
*_u8(a,uint32(c)+52)=uint8(cS)
*_i32(a,uint32(d)+64)=c
*_i32(a,uint32(d)+72)=262
cT= *(*int32)(unsafe.Add(a,_consts[81]))
cU= *_i32(a,uint32(cT)+112)
*_i32(a,uint32(d)+56)=cU
m.G0=b+384
return s
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:r=6
goto d
}
func Fn4362(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var bE,j,ak,bF,F,bG,al,am,bH,an,bI,ao,ap,G,bJ,aq int32
var bK,bL,u,ar,bM,as,at,bN,au,bO,av,aw,H,bP,ax,bQ int32
var bR,g,q,v,w,bS,bT,bU,ay,bV,bW,bX,az,r,I,J int32
var aA,aB,K,aC,bY,aD,bZ,aE,aF,aG,aH,x,L,aI,N,aJ int32
var aK,O,b0,b1,b2,b3,b4,aL,b5,b6,b7,b8,b9,ca,cb,aM int32
var aN,aO,cc,aP,cd,ce,aQ,cf,cg,ch,c,aR,ci,P,Q,aS int32
var aT,cj,ck,R,aU,cl,cm,s,aV,aW,cn,S,i,l,y,aX int32
var co,aY,aZ,cp,a0,cq,a1,a2,T,cr,a3,U,k,z,A,V int32
var B,cs,W,X,a4,h,a5,f,ct,a6,Y,cu,cv,Z,a7,C int32
var aa,ab,cw,a8,cx,e,t,D,E,cy,a9,ba,cz,n,o,ac int32
var bb,bc,cA,cB,bd,be,cC,bf,cD,bg,bh,ad,cE,p,ae,bi int32
var bj,bk,af,ag,bl,bm,bn,bo,bp,bq,cF,br,cG,bs,bt,ah int32
var cH,d,cI,cJ,cK,bu,cL,b int32
var bv,bw,ai,bx,by,bz,aj,cM,bA,bB,cN,bC,bD int64
_,_=cl,ct
bE=m.G0
j=bE-16
m.G0=j
ak=base.B2i32(uint32(l2)<=uint32(l1))
if uint32(l2)<=uint32(l1){goto k
}
bF=int32(*_u8(a,uint32(l1)))
if bF!=91{goto k
}
F=l2-1
bG=int32(*_u8(a,uint32(F)))
if bG!=93{goto y
}
aq=4
*_i32(a,uint32(l3))=aq
bK=Fn4370(m,l0,l1+1,F,l3+aq)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
b=bK
b:m.G0=j+16
return b
k:if l5&1!=0{goto z
}
g=l3+4
q=l2-l1
v=q+1
w= *_i32(a,uint32(l3)+4)
if l5&2!=0{goto A
}
if w==0{goto B
}
b4= *_i32(a,uint32(l3)+8)
aL=b4+v
b5= *_i32(a,uint32(w-4))
if uint32(aL)<=uint32(b5){goto g
}
b6=Fn3791(m,g,l4,aL)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6!=0{goto g
}
b=2
goto b
y:al= *_i32(a,uint32(l0)+8)
if al!=0{ap=al
goto l
}
am=Fn4329(m,1,16)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
*_i32(a,uint32(l0)+8)=am
an=Fn3783(m,am)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if an!=0{b=an
goto b
}
ao= *_i32(a,uint32(l0)+8)
if ao!=0{ap=ao
goto l
}
b=2
goto b
l:G=Fn3744(m,ap)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if G==0{goto C
}
*_i64(a,uint32(G)+4)=38654705664
*_i32(a,uint32(G))=F
b=12
goto b
a:return 0
C:b=2
goto b
h:b=0
goto b
D:cK= *_i32(a,uint32(l3))
bu=1
if uint32(cK-bu)<=uint32(bu){goto E
}
m: *_i32(a,uint32(l3))=5
goto h
z:if l1==l2{goto D
}
if ak==0{goto F
}
G: *_i32(a,uint32(l3))=2
bQ=Fn4359(m,l1,l2,l3+4,l4,22464464,1,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
b=bQ
goto b
F:u=l1
H:ar=int32(*_i8(a,uint32(u)))
if ar<0{goto n
}
bM=int32(*_u8(a,uint32(ar)+uint32(_consts[87])))
if bM==255{goto n
}
as= *_i32(a,uint32(l0)+8)
if as!=0{aw=as
goto o
}
at=Fn4329(m,1,16)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*_i32(a,uint32(l0)+8)=at
au=Fn3783(m,at)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if au!=0{b=au
goto b
}
av= *_i32(a,uint32(l0)+8)
if av!=0{aw=av
goto o
}
b=2
goto b
n:ax=u+1
if ax!=l2{u=ax
goto H
}
goto G
o:H=Fn3744(m,aw)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if H!=0{*_i64(a,uint32(H)+4)=12884901888
*_i32(a,uint32(H))=u
b=12
goto b
}
b=2
goto b
i:S= *_i32(a,uint32(l3)+8)
if S==0{b=12
goto b
}
i= *_i32(a,uint32(g))
l=i+S
y=i
I:aX=int32(*_i8(a,uint32(y)))
if aX<0{goto p
}
co=int32(*_u8(a,uint32(aX)+uint32(_consts[88])))
if co==255{goto p
}
aY= *_i32(a,uint32(l0)+8)
if aY!=0{a2=aY
goto q
}
aZ=Fn4329(m,1,16)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
*_i32(a,uint32(l0)+8)=aZ
a0=Fn3783(m,aZ)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if a0!=0{b=a0
goto b
}
a1= *_i32(a,uint32(l0)+8)
if a1!=0{a2=a1
goto q
}
b=2
goto b
J:Fn3794(m,g,l4,l1,q)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
goto i
r:if aM&4==0{goto i
}
aN= *_i32(a,uint32(l0)+12)
if aN==0{goto K
}
aQ=aN
L: *_i32(a,uint32(j)+4)=l4
*_i32(a,uint32(j)+8)=g
cf= *_i32(a,uint32(l3)+4)
cg= *_i32(a,uint32(l3)+8)
ch=m.G0
c=ch-4112
m.G0=c
*_i32(a,uint32(c)+uint32(_consts[89]))=24
*_i32(a,uint32(c)+uint32(_consts[90]))=c+4096
*_i32(a,uint32(c)+uint32(_consts[91]))=c
*_i32(a,uint32(c)+uint32(_consts[92]))=c
aR=Fn4338(m,aQ,cf,cg,3212,c)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if aR==0{goto M
}
R=aR
N:aU= *_i32(a,uint32(c)+uint32(_consts[91]))
if c!=aU{goto O
}
P:m.G0=c+4112
s= *_i32(a,uint32(l0)+12)
aV=0
*_i32(a,uint32(s)+8)=aV
*_u16(a,uint32(s)+32)=uint16(aV)
aW= *_i32(a,uint32(s)+12)
*_i32(a,uint32(s)+24)=aW
*_i32(a,uint32(s)+20)=aW
if R!=0{b=R
goto b
}
goto i
A:if w==0{goto Q
}
bU= *_i32(a,uint32(l3)+8)
ay=bU+v
bV= *_i32(a,uint32(w-4))
if uint32(ay)<=uint32(bV){goto s
}
bW=Fn3791(m,g,l4,ay)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW==0{b=2
goto b
}
s:az= *_i32(a,uint32(g))
if ak==0{goto R
}
aK=l5
O=az
S:b0=0
*_u8(a,uint32(O))=uint8(b0)
b1= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(l3)+8)=O-b1
aM=aK
goto r
Q:bS=Fn3788(m,g,l4,v)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS!=0{goto s
}
b=2
goto b
R:r=l1
I=l5
J=az
T:aA=r+1
aB=int32(*_u8(a,uint32(r)))
if aB!=37{x=aB
goto e
}
K=37
aC=r+3
if uint32(l2)<uint32(aC){x=K
goto e
}
bY=int32(*_u8(a,uint32(aA)))
aD=int32(*_u8(a,uint32(bY)+uint32(_consts[93])))
if aD==255{x=K
goto e
}
bZ=int32(*_u8(a,uint32(r)+2))
aE=int32(*_u8(a,uint32(bZ)+uint32(_consts[93])))
if aE==255{x=K
goto e
}
aF=4
aG=base.I32_extend8_s(aE|aD<<(uint(aF)%32))
if aG<0{goto U
}
aH=I
V:L=aH
aI=aG
N=aC
W: *_u8(a,uint32(J))=uint8(aI)
aJ=J+1
if uint32(N)<uint32(l2){r=N
I=L
J=aJ
goto T
}
aK=L
O=aJ
goto S
e:L=I
aI=x
N=aA
goto W
U:aH=aF
goto V
g:if l5==0{goto J
}
*_i32(a,uint32(l3)+8)=q
if q!=0{goto X
}
Y:b9= *_i32(a,uint32(l3)+4)
ca= *_i32(a,uint32(l3)+8)
cb=0
*_u8(a,uint32(b9+ca))=uint8(cb)
aM=l5
goto r
B:b2=Fn3788(m,g,l4,v)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2!=0{goto g
}
b=2
goto b
X:b8= *_i32(a,uint32(l3)+4)
base.MemoryCopy(m,b8,l1,q)
goto Y
K:aO=Fn4327(m,40)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(l0)+12)=aO
aP=Fn4335(m,aO)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if aP!=0{b=aP
goto b
}
ce= *_i32(a,uint32(l0)+12)
aQ=ce
goto L
M:P= *_i32(a,uint32(c)+uint32(_consts[92]))
Q= *_i32(a,uint32(c)+uint32(_consts[91]))
if uint32(Q)<uint32(P){goto Z
}
aT=P
aa:cj=Fn4383(m,Q,aT-Q,j+4)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
R=cj
goto N
Z:aS=P-1
*_i32(a,uint32(c)+uint32(_consts[92]))=aS
aT=aS
goto aa
O:cl=Fn4330(m,aU)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto P
ab:U=1
k=S+i-U
z=l
A=U
V=U
ac:B=int32(*_u8(a,uint32(k)))
cs=int32(*_u8(a,uint32(B)+uint32(_consts[93])))
if cs==255{goto ad
}
ae:W=z
X=base.B2i32(uint32((B-48)&255)<10)&A
a4=V
af:if uint32(i)<uint32(k){k=k-1
z=W
A=X
V=a4
goto ac
}
h=W
a5=X
f=i
ag:ct=base.B2i32(f==h)
if f==h{goto t
}
if a5&1!=0{goto t
}
if uint32(h)<=uint32(f){goto d
}
a6=21366928
bv=10
Y=f+1
if uint32(h)<=uint32(Y){goto ah
}
cu=int32(*_u8(a,uint32(f)))
if cu!=48{goto ai
}
cv=int32(*_u8(a,uint32(Y)))
if cv|32!=120{goto aj
}
Z=f+2
bw=16
a7=21367184
ak:if uint32(h)<=uint32(Z){goto f
}
C=Z
aa=a7
ai=bw
u:if uint32(h)<=uint32(C){goto f
}
ab=C
bx=0
al:cw=int32(*_u8(a,uint32(ab)))
by=int64(*_u8(a,uint32(aa+cw)))
if by==255{goto d
}
bz=ai*bx+by
if 4294967295<uint64(bz){goto f
}
a8=ab+1
if uint32(a8)<uint32(h){ab=a8
bx=bz
goto al
}
f:cx=m.G0
e=cx-48
m.G0=e
if uint32(l)<=uint32(i){goto am
}
*_i64(a,uint32(e))=0
*_i32(a,uint32(e)+44)= -1
t=i
D=0
E=i
an:cy=int32(*_u8(a,uint32(t)))
if cy==46{goto ao
}
n=D
o=E
ap:ac=t+1
if ac!=l{t=ac
D=n
E=o
goto an
}
if uint32(o)<uint32(l){goto aq
}
cB=int32(*_u8(a,uint32(ac-1)))
if cB!=46{p=n
goto j
}
bd= *_i32(a,uint32(l0)+8)
if bd!=0{bh=bd
goto v
}
be=Fn4329(m,1,16)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
*_i32(a,uint32(l0)+8)=be
bf=Fn3783(m,be)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if bf!=0{d=bf
goto c
}
bg= *_i32(a,uint32(l0)+8)
if bg!=0{bh=bg
goto v
}
d=2
c:m.G0=e+48
Fn3790(m,g,l4)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if d!=0{b=d
goto b
}
cJ= *_i32(a,uint32(j)+12)
*_i32(a,uint32(l3)+4)=cJ
*_i32(a,uint32(l3))=3
goto h
p:a3=y+1
if uint32(a3)<uint32(l){y=a3
goto I
}
goto ab
q:T=Fn3744(m,a2)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if T!=0{*_i64(a,uint32(T)+4)=8589934592
*_i32(a,uint32(T))=y
b=12
goto b
}
b=2
goto b
d: *_i32(a,uint32(l3))=1
goto h
t:if f==h{goto d
}
goto f
ar:h=z
a5=A
f=k+1
goto ag
ad:if B==46{goto as
}
if B&223!=88{goto d
}
goto ae
as:if k+1!=z{goto ar
}
if V&1!=0{W=k
X=A
a4=0
goto af
}
goto d
ah:C=f
aa=a6
ai=bv
goto u
ai:C=f
aa=a6
ai=bv
goto u
aj:Z=Y
bw=8
a7=22465264
goto ak
am:d=1
goto c
w:bp= *_i32(a,uint32(l0)+8)
if bp!=0{bt=bp
goto x
}
bq=Fn4329(m,1,16)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*_i32(a,uint32(l0)+8)=bq
br=Fn3783(m,bq)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if br!=0{d=br
goto c
}
bs= *_i32(a,uint32(l0)+8)
if bs!=0{bt=bs
goto x
}
d=2
goto c
ao:if D==4{bo=E
goto w
}
a9=D+1
ba=Fn4384(m,l0,E,t,e,e+44,a9)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if ba!=0{d=ba
goto c
}
n=a9
o=t+1
goto ap
j:ae=13
bi= *_i32(a,uint32(e)+44)
if base.B2i32(bi!= -1)&base.B2i32(bi!=p)!=0{d=ae
goto c
}
bj=3
aj= *_i64(a,uint32(e+p<<(uint(bj)%32)))
cM= *_i64(a,uint32((5-p)<<(uint(bj)%32))+uint32(_consts[94]))
if uint64(cM)<=uint64(aj){d=ae
goto c
}
bk=p-1
if bk!=0{goto at
}
bD=aj
au: *_u32(a,uint32(j+12))=uint32(bD)
d=0
goto c
aq:if n==4{bo=o
goto w
}
bb=n+1
bc=Fn4384(m,l0,o,l,e,e+44,bb)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if bc==0{p=bb
goto j
}
d=bc
goto c
v:ad=Fn3744(m,bh)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if ad!=0{*_i64(a,uint32(ad)+4)=17179869184
*_i32(a,uint32(ad))=o
p=n
goto j
}
d=2
goto c
at:af=e|8
ag=22465544
bl=1
bA=aj
av:bB= *_i64(a,uint32(af))
if 255<uint64(bB){d=ae
goto c
}
bm=8
cN= *_i64(a,uint32(ag))
bC=cN*bB+bA
bn=bl+1
if uint32(bn)<=uint32(bk){af=af+bm
ag=ag-bm
bl=bn
bA=bC
goto av
}
bD=bC
goto au
x:ah=Fn3744(m,bt)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if ah!=0{*_i64(a,uint32(ah)+4)=21474836480
*_i32(a,uint32(ah))=bo
d=12
goto c
}
d=2
goto c
E:Fn3790(m,l3+4,l4)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
goto m
goto m
}
func Fn4549(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var s,t,ah,ai,aj,ak,al,am,I,bZ,b0,an,ao,ap,aq,J int32
var k,b,c,l,d,ar,b1,w,x,K,as,at,au,av,y,z int32
var b2,b3,aw,p,q,b4,b5,b6,b7,ax,b8,A,B,ay,az,aA int32
var aB,aC,aD,L,b9,ca,aE,aF,N,cb,O,aG,aH,aI,aJ,aK int32
var aL,P,cc,cd,aM,aN,C,aO,ce,cf,Q,aP,r,aQ,aR,aS int32
var aT,aU,aV,aW,g,cg,R,aX,aY,aZ,a0,a1,a2,S,ch,ci int32
var a3,a4,D,a5,cj,ck,T,a6,cl,h,a7,cm,U,a8,a9,ba int32
var bb,bc,bd,V,cn,co,be,bf,E,bg,cp,cq,W,bh,bi,bj int32
var bk,bl,bm,X,cr,cs,bn,bo,u,Y,ct,cu,bp,cv,Z,bq int32
var br,bs,bt,bu,bv,aa,cw,cx,bw,bx,ab,by,ac,bz,bA,bB int32
var bC,bD,bE,ad,cy,cz,bF,bG,v,ae,cA,cB,cC,F,G,bH int32
var bI,bJ,bK,bL,bM,af,cD,cE,bN,bO,i,j,n,o,cF,bP int32
var bQ,bR,bS,bT,bU,bV,ag,cG,cH,bW,bX,H,bY,cI,cJ,e int32
var f int32
s= *_i32(a,uint32(l2)+4)
t= *_i32(a,uint32(l2))
if uint32(s-t)<uint32(l1){goto n
}
if l1==0{n=t
o=s
goto o
}
ap=t
aq=s
p:J=l0
k=l1
b=ap
c=aq
q:l=k-1
d= *_i32(a,uint32(J))
if uint32(d)<=1119{goto r
}
if uint32(d+-8192)<=4351{w=d<<1+22589024
goto g
}
if uint32(d-19968)<=20991{w=d<<1+22574176
goto g
}
ar= *(*int32)(unsafe.Add(a,_consts[95]))
if uint32(d)<uint32(ar){goto j
}
b1= *(*int32)(unsafe.Add(a,_consts[96]))
if uint32(b1)<=uint32(d){goto j
}
w=(d-ar)<<1+22656096
g:x=int32(*_u16(a,uint32(w)))
if x!=0{goto s
}
t:if d<=65292{goto u
}
switch d-65504{case 0:goto v
case 1:goto w
case 2:goto x
default:}
if d!=65293{goto y
}
h=8541
c:a7=c-b
cm= *_i32(a,uint32(l2)+8)
if cm!=128{goto z
}
W=k+1
if uint32(W)<=uint32(a7){u=b
Y=c
goto k
}
bh= *_i32(a,uint32(l2)+24)
bi=1
bj=c-bh-20
bk=int32(uint32(bj)>>(uint(bi)%32))
if uint32(W)<uint32(bk){goto A
}
bl=W
B:bm=bl+bj
X=Fn11479(m,bh,bi,bm,21)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if X==0{e=b
f=c
goto b
}
cs= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=X
bn=20
bo=X+bn
u=bo+(b-cs)-bn
Y=bo+bm
k:ct=h&127
*_u8(a,uint32(u)+1)=uint8(ct)
cu=int32(uint32(h)>>8)
*_u8(a,uint32(u))=uint8(cu)
i=u+2
j=Y
d:if l!=0{J=J+4
k=l
b=i
c=j
goto q
}
n=i
o=j
o:if l3==0{e=n
f=o
goto b
}
cF= *_i32(a,uint32(l2)+8)
if cF==0{e=n
f=o
goto b
}
if uint32(o-n)<=2{goto C
}
H=n
bY=o
D:cI=66
*_u8(a,uint32(H)+2)=uint8(cI)
cJ=10267
*_u16(a,uint32(H))=uint16(cJ)
e=H+3
f=bY
b: *_i32(a,uint32(l2)+4)=f
*_i32(a,uint32(l2))=e
return
n:ah= *_i32(a,uint32(l2)+24)
ai=1
aj=s-ah-20
ak=int32(uint32(aj)>>(uint(ai)%32))
if uint32(l1)<uint32(ak){goto E
}
al=l1
F:am=al+aj
I=Fn11479(m,ah,ai,am,21)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if I==0{e=t
f=s
goto b
}
b0= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=I
an=20
ao=I+an
ap=ao+(t-b0)-an
aq=ao+am
goto p
E:al=ak
goto F
a:return
G:if uint32(g)<=37502{goto H
}
*_i32(a,uint32(l2)+4)=c
*_i32(a,uint32(l2))=b
Fn4757(m,d,3340,l2)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
F= *_i32(a,uint32(l2)+4)
G= *_i32(a,uint32(l2))
if uint32(l)<=uint32(F-G){i=G
j=F
goto d
}
bH= *_i32(a,uint32(l2)+24)
bI=1
bJ=F-bH-20
bK=int32(uint32(bJ)>>(uint(bI)%32))
if uint32(l)<uint32(bK){goto I
}
bL=l
J:bM=bL+bJ
af=Fn11479(m,bH,bI,bM,21)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if af==0{e=G
f=F
goto b
}
cE= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=af
bN=20
bO=af+bN
i=bO+(G-cE)-bN
j=bO+bM
goto d
e:if uint32(g-161)<=62{goto K
}
if 32382<uint32(g){goto G
}
h=g
goto c
L:h=8514
goto c
l:g=aW+11553
goto e
f:if 20<uint32(r){goto M
}
aQ=8634
N:if 27<uint32(r){goto O
}
aR=aQ
P:aS=r+aR
aT=65535
aU=94
aV=base.I32_div_u_s(aS&aT,aU)
g=aV<<8+(aS-aV*aU+33)&aT+8448
goto e
Q:r=p-2
goto f
R:r=p-1
goto f
h:cb= *_i32(a,uint32(l2)+8)
if cb!=0{goto S
}
Q=b
aP=c
T: *_u8(a,uint32(Q))=uint8(N)
i=Q+1
j=aP
goto d
i:y=1
z=22656560
U:b2=int32(*_u16(a,uint32(z)))
if b2==d{goto V
}
b3=int32(*_u16(a,uint32(z+2)))
if d==b3{aW=y
goto l
}
aw=y+2
if aw!=95{y=aw
z=z+4
goto U
}
p=3
q=22657840
W:b4=int32(*_u16(a,uint32(q)))
if b4==d{goto X
}
b5=int32(*_u16(a,uint32(q+2)))
if d==b5{goto Q
}
b6=int32(*_u16(a,uint32(q+4)))
if d==b6{goto R
}
b7=int32(*_u16(a,uint32(q+6)))
if d==b7{r=p
goto f
}
ax=p+4
if ax!=391{p=ax
q=q+8
goto W
}
*_i32(a,uint32(l2)+4)=c
*_i32(a,uint32(l2))=b
Fn4757(m,d,3340,l2)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
A= *_i32(a,uint32(l2)+4)
B= *_i32(a,uint32(l2))
if uint32(l)<=uint32(A-B){i=B
j=A
goto d
}
ay= *_i32(a,uint32(l2)+24)
az=1
aA=A-ay-20
aB=int32(uint32(aA)>>(uint(az)%32))
if uint32(l)<uint32(aB){goto Y
}
aC=l
Z:aD=aC+aA
L=Fn11479(m,ay,az,aD,21)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if L==0{e=B
f=A
goto b
}
ca= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=L
aE=20
aF=L+aE
i=aF+(B-ca)-aE
j=aF+aD
goto d
s:av=x&65535
if 41377<=uint32(av){goto aa
}
if 127<uint32(av){g=x
goto e
}
N=x
goto h
j:K=d-57344
if 1879<uint32(K){goto t
}
as=65535
at=94
au=base.I32_div_u_s(K&as,at)
g=(au<<8|(K-au*at)+32545)&as
goto e
r:w=d<<1+22603168
goto g
aa:if d!=0{goto i
}
N=0
goto h
ab:if d==8741{goto L
}
goto i
u:if d==0{goto ac
}
if d!=165{goto ab
}
h=8559
goto c
ac:N=0
goto h
x:h=8780
goto c
w:h=8562
goto c
v:h=8561
goto c
y:if d!=65340{goto i
}
h=8512
goto c
V:aW=y-1
goto l
X:r=p-3
goto f
Y:aC=aB
goto Z
S:O=k+3
if uint32(c-b)<uint32(O){goto ad
}
C=b
aO=c
ae:ce=66
*_u8(a,uint32(C)+2)=uint8(ce)
cf=10267
*_u16(a,uint32(C))=uint16(cf)
*_i32(a,uint32(l2)+8)=0
Q=C+3
aP=aO
goto T
ad:aG= *_i32(a,uint32(l2)+24)
aH=1
aI=c-aG-20
aJ=int32(uint32(aI)>>(uint(aH)%32))
if uint32(O)<uint32(aJ){goto af
}
aK=O
ag:aL=aK+aI
P=Fn11479(m,aG,aH,aL,21)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if P==0{e=b
f=c
goto b
}
cd= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=P
aM=20
aN=P+aM
C=aN+(b-cd)-aM
aO=aN+aL
goto ae
af:aK=aJ
goto ag
M:aQ=8624
goto N
O:aR=8244
goto P
K:cg= *_i32(a,uint32(l2)+8)
if cg!=32{goto ah
}
T=b
a6=c
ai:cl=g&127
*_u8(a,uint32(T))=uint8(cl)
i=T+1
j=a6
goto d
ah:R=k+3
if uint32(c-b)<uint32(R){goto aj
}
D=b
a5=c
ak:cj=73
*_u8(a,uint32(D)+2)=uint8(cj)
ck=10267
*_u16(a,uint32(D))=uint16(ck)
*_i32(a,uint32(l2)+8)=32
T=D+3
a6=a5
goto ai
aj:aX= *_i32(a,uint32(l2)+24)
aY=1
aZ=c-aX-20
a0=int32(uint32(aZ)>>(uint(aY)%32))
if uint32(R)<uint32(a0){goto al
}
a1=R
am:a2=a1+aZ
S=Fn11479(m,aX,aY,a2,21)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if S==0{e=b
f=c
goto b
}
ci= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=S
a3=20
a4=S+a3
D=a4+(b-ci)-a3
a5=a4+a2
goto ak
al:a1=a0
goto am
z:U=k+4
if uint32(a7)<uint32(U){goto an
}
E=b
bg=c
ao:cp=66
*_u8(a,uint32(E)+2)=uint8(cp)
cq=9243
*_u16(a,uint32(E))=uint16(cq)
*_i32(a,uint32(l2)+8)=128
u=E+3
Y=bg
goto k
an:a8= *_i32(a,uint32(l2)+24)
a9=1
ba=c-a8-20
bb=int32(uint32(ba)>>(uint(a9)%32))
if uint32(U)<uint32(bb){goto ap
}
bc=U
aq:bd=bc+ba
V=Fn11479(m,a8,a9,bd,21)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if V==0{e=b
f=c
goto b
}
co= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=V
be=20
bf=V+be
E=bf+(b-co)-be
bg=bf+bd
goto ao
ap:bc=bb
goto aq
A:bl=bk
goto B
H:bp=c-b
cv= *_i32(a,uint32(l2)+8)
if cv!=160{goto ar
}
ac=k+1
if uint32(ac)<=uint32(bp){v=b
ae=c
goto m
}
bz= *_i32(a,uint32(l2)+24)
bA=1
bB=c-bz-20
bC=int32(uint32(bB)>>(uint(bA)%32))
if uint32(ac)<uint32(bC){goto as
}
bD=ac
at:bE=bD+bB
ad=Fn11479(m,bz,bA,bE,21)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if ad==0{e=b
f=c
goto b
}
cz= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ad
bF=20
bG=ad+bF
v=bG+(b-cz)-bF
ae=bG+bE
m:cA=g&127
*_u8(a,uint32(v)+1)=uint8(cA)
cB=int32(uint32(g)>>8)-94
*_u8(a,uint32(v))=uint8(cB)
i=v+2
j=ae
goto d
ar:Z=k+5
if uint32(bp)<uint32(Z){goto au
}
ab=b
by=c
av: *_i32(a,uint32(ab))=1059595291
*_i32(a,uint32(l2)+8)=160
v=ab+4
ae=by
goto m
au:bq= *_i32(a,uint32(l2)+24)
br=1
bs=c-bq-20
bt=int32(uint32(bs)>>(uint(br)%32))
if uint32(Z)<uint32(bt){goto aw
}
bu=Z
ax:bv=bu+bs
aa=Fn11479(m,bq,br,bv,21)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if aa==0{e=b
f=c
goto b
}
cx= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aa
bw=20
bx=aa+bw
ab=bx+(b-cx)-bw
by=bx+bv
goto av
aw:bu=bt
goto ax
as:bD=bC
goto at
I:bL=bK
goto J
C:bP= *_i32(a,uint32(l2)+24)
bQ=1
bR=3
bS=o-bP-20
bT=int32(uint32(bS)>>(uint(bQ)%32))
if uint32(bT)<=uint32(bR){goto ay
}
bU=bT
az:bV=bU+bS
ag=Fn11479(m,bP,bQ,bV,21)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if ag==0{e=n
f=o
goto b
}
cH= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ag
bW=20
bX=ag+bW
H=bX+(n-cH)-bW
bY=bX+bV
goto D
ay:bU=bR
goto az
}
func Fn4953(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,aF,p,g,D,h,aG,E,aH,aI,aJ int64
var aK,aL,aM,c,q,aN,aO,aP,F,aQ,aR,aS,i,r,aT,aU int32
var aV,aW,aX,aY,aZ,d,a0,a1,a2,a3,b,a4,a5,G,a6,a7 int32
var j,a8,a9,ba,H,bb,bc,bd,be,bf,I,bg,bh,bi,bj,bk int32
var J,bl,bm,bn,bo,bp,K,bq,br,bs,bt,bu,bv,bw,bx,by int32
var bz,bA,bB,bC,L,bD,bE,bF,bG,N,bH,bI,bJ,bK,O,bL int32
var bM,bN,bO,P,bP,bQ,bR,bS,bT,s,bU,t,Q,bV,bW,bX int32
var bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd int32
var ce,cf,cg,ch,e,k,ci,u,cj,v,R,ck,S,T,U,cl int32
var f,V,cm,cn,W,X,Y,co,Z,cp,cq,cr,cs,ct,cu,aa int32
var cv,ab,cw,cx,ac,cy,ad,cz,ae,cA,cB,cC,cD,cE,cF,af int32
var cG,ag,cH,cI,ah,cJ,w,ai,cK,cL,l,n,aj,ak,cM,cN int32
var x,cO,al,am,an,cP,cQ,cR,cS,y,cT,z,ao,cU,cV,cW int32
var cX,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,ap int32
var dc,dd,de,df,dg,aq,dh,di,dj,dk,ar,dl,dm,dn,do,as int32
var dp,dq,dr,ds,at,dt,du,dv,dw,dx,dy,dz,au,dA,dB,dC int32
var dD,dE,A,dF,B,av,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP int32
var dQ,dR,dS,dT,dU,dV,dW,dX,aw,dY,dZ,d0,d1,d2,d3,d4 int32
var ax,d5,d6,d7,d8,d9,ay,ea,eb,az,ec,ed,aA,ee,ef,eg int32
var eh,aB,ei,ej,ek,el,aC,em,en,eo,ep,aD,eq,er,es,et int32
var eu,ev,C,ew,ex,aE,ey,ez int32
_,_,_,_,_=b0,cr,cC,cZ,dL
o=0
aK=m.G0
aL=m.G4
if aK-aL<65536{goto k
}
aM=m.G0
c=aM-672
m.G0=c
q=0
*_i32(a,uint32(c)+108)=q
*_i32(a,uint32(c)+96)=q
aN= *_i32(a,uint32(l0)+28)
aO=int32(*_u8(a,uint32(l0)+24))
aP= *(*int32)(unsafe.Add(a,_consts[97]))
*_i32(a,uint32(c)+68)=aP
*_i32(a,uint32(c+80))=c+96
*_i32(a,uint32(c)+64)=c+100
*_i32(a,uint32(c)+72)=c+108
*_i32(a,uint32(c)+76)=c+104
if aO==8{goto l
}
F=q
m:aQ=Fn11539(m,aN,F,9600763,c- -64)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ== -1{goto b
}
aS= *_i32(a,uint32(c)+100)
i= *_i32(a,uint32(aS))
r= *_i32(a,uint32(i-8))
if r==0{goto n
}
aW= *_i32(a,uint32(r)+8)
if uint32(aW)<=1{goto o
}
d= *_i32(a,uint32(r))
a0= *_i32(a,uint32(d))
if a0==0{goto p
}
b=Fn11470(m,1,8)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *_i32(a,uint32(d))
G= *_i32(a,uint32(a5))
a6= *_i32(a,uint32(G)+864)
a7= *_i32(a,uint32(a6)+40)
j=m.T0[a7].(func(*base.Module,int32)int32)(m,G)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(b))=j
if j==0{goto q
}
bw= *_i32(a,uint32(c)+108)
bx= *_i32(a,uint32(c)+104)
by= *_i32(a,uint32(j)+4)
bz= *_i32(a,uint32(by))
bA=m.T0[bz].(func(*base.Module,int32,int32,int32)int32)(m,j,bw,bx)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA==1{goto r
}
cd= *_i32(a,uint32(c)+104)
if cd==0{goto e
}
ce=int32(*(*uint8)(unsafe.Add(a,_consts[98])))
if ce&4==0{goto e
}
cf= *_i32(a,uint32(c)+108)
cg=Fn11471(m,cf)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(b)+4)=cg
e:e= *_i32(a,uint32(c)+96)
if e==0{goto f
}
k= *_i32(a,uint32(e)+24)
if k==0{goto c
}
ci=int32(*_u8(a,uint32(e)+8))
if ci&4!=0{goto s
}
U= *_i32(a,uint32(e)+20)
if U==0{goto c
}
cl= *_i32(a,uint32(e)+16)
f=cl+24
V=U<<5
h=o
t:cm=int32(*_u8(a,uint32(f-16)))
if cm!=0{goto u
}
E=h
v:W=32
X=V-W
if X!=0{f=f+W
V=X
h=E
goto t
}
c:ab= *_i32(a,uint32(b))
cw= *_i32(a,uint32(ab)+4)
cx= *_i32(a,uint32(cw)+96)
ac=m.T0[cx].(func(*base.Module,int32)int32)(m,ab)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if ac!=k{goto w
}
ag= *_i32(a,uint32(b))
cH= *_i32(a,uint32(ag)+4)
cI= *_i32(a,uint32(cH)+128)
ah=m.T0[cI].(func(*base.Module,int32)int32)(m,ag)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
w= *_i32(a,uint32(c)+96)
ai= *_i32(a,uint32(w)+20)
if ai!=0{goto x
}
y:an= *_i32(a,uint32(b))
cP= *_i32(a,uint32(an)+4)
cQ= *_i32(a,uint32(cP)+56)
cR=m.T0[cQ].(func(*base.Module,int32,int32)int32)(m,an,ah)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if cR==0{goto f
}
y= *_i32(a,uint32(b))
cT= *_i32(a,uint32(y))
z= *_i32(a,uint32(cT)+88)
base.MemoryCopy(m,c+112,z,int32(560))
ao=0
*_i32(a,uint32(z)+532)=ao
*_i64(a,uint32(z)+524)=0
cU= *_i32(a,uint32(d))
cV= *_i32(a,uint32(cU))
cW= *_i32(a,uint32(cV)+88)
aI= *_i64(a,uint32(cW)+8)
cX= *_i32(a,uint32(y)+4)
cY= *_i32(a,uint32(cX)+48)
cZ=m.T0[cY].(func(*base.Module,int32,int32)int32)(m,y,ao)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
*_i32(a,uint32(b))=0
Fn5106(m,b)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2= *_i32(a,uint32(d))
c3= *_i32(a,uint32(c2))
c4= *_i32(a,uint32(c3)+136)
Fn13518(m,c4+524)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6= *_i32(a,uint32(d))
c7= *_i32(a,uint32(c6))
c8= *_i32(a,uint32(c7)+136)
base.MemoryCopy(m,c8,c+112,int32(560))
c9= *_i32(a,uint32(d))
da= *_i32(a,uint32(c9))
db= *_i32(a,uint32(da)+88)
*_i64(a,uint32(db)+8)=aI
*_i32(a,uint32(l1)+8)=2
b:m.G0=c+672
return
k:base.Wasm_trap_unreachable()
for{}
l:F=l0+16
goto m
a:return
n:aT= *_i32(a,uint32(i)+16)
aU= *_i32(a,uint32(aT)+4)
*_i32(a,uint32(c))=aU
Fn13876(m,0,9048228,c)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
o:aX= *_i32(a,uint32(i)+16)
aY= *_i32(a,uint32(aX)+4)
*_i32(a,uint32(c)+16)=aY
Fn13876(m,0,9022407,c+16)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
p:a1= *_i32(a,uint32(i)+16)
a2= *_i32(a,uint32(a1)+4)
*_i32(a,uint32(c)+32)=a2
Fn13876(m,0,9022407,c+32)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
q:a9=int32(*(*uint8)(unsafe.Add(a,_consts[98])))
if a9&1==0{goto g
}
ba= *_i32(a,uint32(d))
H= *_i32(a,uint32(ba))
bb= *_i32(a,uint32(H)+864)
bc= *_i32(a,uint32(bb)+68)
bd=m.T0[bc].(func(*base.Module,int32)int32)(m,H)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd==0{goto g
}
bf= *_i32(a,uint32(d))
I= *_i32(a,uint32(bf))
bg= *_i32(a,uint32(I)+864)
bh= *_i32(a,uint32(bg)+76)
bi=m.T0[bh].(func(*base.Module,int32)int32)(m,I)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(d))
J= *_i32(a,uint32(bk))
bl= *_i32(a,uint32(J)+864)
bm= *_i32(a,uint32(bl)+68)
bn=m.T0[bm].(func(*base.Module,int32)int32)(m,J)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(d))
K= *_i32(a,uint32(bp))
bq= *_i32(a,uint32(K)+864)
br= *_i32(a,uint32(bq)+72)
bs=m.T0[br].(func(*base.Module,int32)int32)(m,K)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn5089(m,bi,bn,bs)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
g:Fn11415(m,b)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
r:bC=int32(*(*uint8)(unsafe.Add(a,_consts[98])))
if bC&1==0{goto h
}
L= *_i32(a,uint32(b))
bD= *_i32(a,uint32(L)+4)
bE= *_i32(a,uint32(bD)+108)
bF=m.T0[bE].(func(*base.Module,int32)int32)(m,L)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF==0{goto h
}
N= *_i32(a,uint32(b))
bH= *_i32(a,uint32(N)+4)
bI= *_i32(a,uint32(bH)+116)
bJ=m.T0[bI].(func(*base.Module,int32)int32)(m,N)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
O= *_i32(a,uint32(b))
bL= *_i32(a,uint32(O)+4)
bM= *_i32(a,uint32(bL)+108)
bN=m.T0[bM].(func(*base.Module,int32)int32)(m,O)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
P= *_i32(a,uint32(b))
bP= *_i32(a,uint32(P)+4)
bQ= *_i32(a,uint32(bP)+112)
bR=m.T0[bQ].(func(*base.Module,int32)int32)(m,P)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
Fn5089(m,bJ,bN,bR)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
h:s= *_i32(a,uint32(b))
bU= *_i32(a,uint32(s))
t= *_i32(a,uint32(bU)+88)
base.MemoryCopy(m,c+112,t,int32(560))
Q=0
*_i32(a,uint32(t)+532)=Q
*_i64(a,uint32(t)+524)=0
bV= *_i32(a,uint32(d))
bW= *_i32(a,uint32(bV))
bX= *_i32(a,uint32(bW)+88)
aF= *_i64(a,uint32(bX)+8)
bY= *_i32(a,uint32(s)+4)
bZ= *_i32(a,uint32(bY)+48)
b0=m.T0[bZ].(func(*base.Module,int32,int32)int32)(m,s,Q)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*_i32(a,uint32(b))=0
Fn5106(m,b)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *_i32(a,uint32(d))
b4= *_i32(a,uint32(b3))
b5= *_i32(a,uint32(b4)+136)
Fn13518(m,b5+524)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7= *_i32(a,uint32(d))
b8= *_i32(a,uint32(b7))
b9= *_i32(a,uint32(b8)+136)
base.MemoryCopy(m,b9,c+112,int32(560))
ca= *_i32(a,uint32(d))
cb= *_i32(a,uint32(ca))
cc= *_i32(a,uint32(cb)+88)
*_i64(a,uint32(cc)+8)=aF
*_i32(a,uint32(l1)+8)=2
goto b
f:ap= *_i32(a,uint32(b))
dc= *_i32(a,uint32(ap)+4)
dd= *_i32(a,uint32(dc)+8)
de=m.T0[dd].(func(*base.Module,int32)int32)(m,ap)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if de!=0{goto z
}
aw= *_i32(a,uint32(b))
dY= *_i32(a,uint32(aw)+4)
dZ= *_i32(a,uint32(dY)+100)
d0=m.T0[dZ].(func(*base.Module,int32)int32)(m,aw)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if d0==0{goto A
}
d3=int32(*(*uint8)(unsafe.Add(a,_consts[98])))
if d3&4!=0{goto B
}
C:ay= *_i32(a,uint32(b))
ea= *_i32(a,uint32(ay)+4)
eb= *_i32(a,uint32(ea)+20)
az=m.T0[eb].(func(*base.Module,int32)int32)(m,ay)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if az==0{goto D
}
C=Fn11470(m,1,12)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
*_i32(a,uint32(C)+8)=2
*_i32(a,uint32(C))=az
ex= *(*int32)(unsafe.Add(a,_consts[99]))
aE=Fn5112(m,ex)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=aE
*_i32(a,uint32(aE-8))=C
Fn4952(m,b,d)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
goto b
d:Y= *_i32(a,uint32(b)+4)
if Y!=0{goto E
}
F:Z= *_i32(a,uint32(b))
cp= *_i32(a,uint32(Z)+4)
cq= *_i32(a,uint32(cp)+48)
cr=m.T0[cq].(func(*base.Module,int32,int32)int32)(m,Z,0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
*_i32(a,uint32(b))=0
Fn11415(m,b)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu=int32(*_u8(a,uint32(l0)+24))
if cu==8{goto G
}
aa=3
H:Fn11511(m,aa,8422077,0)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto b
s:u= *_i32(a,uint32(e)+20)
if u==k{goto c
}
if u==0{goto c
}
cj= *_i32(a,uint32(e)+16)
v=cj+8
R=u<<4
p=o
g=o
I:ck=int32(*_u8(a,uint32(v)))
if ck!=0{goto J
}
D=g
K:S=16
T=R-S
if T!=0{v=v+S
R=T
p=p+1
g=D
goto I
}
goto c
J:if p!=g{goto d
}
D=g+1
goto K
u:cn= *_i32(a,uint32(f))
if cn!=0{goto d
}
aG= *_i64(a,uint32(f-8))
if aG!=h{goto d
}
E=h+1
goto v
E:Fn11415(m,Y)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
*_i32(a,uint32(b)+4)=0
goto F
G:aa=2
goto H
w:ad= *_i32(a,uint32(b)+4)
if ad!=0{goto L
}
M:ae= *_i32(a,uint32(b))
cA= *_i32(a,uint32(ae)+4)
cB= *_i32(a,uint32(cA)+48)
cC=m.T0[cB].(func(*base.Module,int32,int32)int32)(m,ae,0)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
*_i32(a,uint32(b))=0
Fn11415(m,b)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
cF=int32(*_u8(a,uint32(l0)+24))
*_i32(a,uint32(c)+52)=k
*_i32(a,uint32(c)+48)=ac
if cF==8{goto N
}
af=3
O:Fn11511(m,af,8484196,c+48)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto b
L:Fn11415(m,ad)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
*_i32(a,uint32(b)+4)=0
goto M
N:af=2
goto O
x:cK= *_i32(a,uint32(w)+8)
cL= *_i32(a,uint32(w)+16)
l=cL
n=0
aj=ai
P:ak=l+8
cM=int32(*_u8(a,uint32(ak)))
if cM!=0{goto Q
}
al=n
R:am=aj-1
if am!=0{l=l+(32-cK<<2&16)
n=al
aj=am
goto P
}
goto y
Q:cN= *_i32(a,uint32(ak))
aH= *_i64(a,uint32(l))
x=ah+n*24
cO=253
*_u8(a,uint32(x)+16)=uint8(cO)
*_i32(a,uint32(x)+8)=cN
*_i64(a,uint32(x))=aH
al=n+1
goto R
z:dg=int32(*(*uint8)(unsafe.Add(a,_consts[98])))
if dg&1==0{goto i
}
aq= *_i32(a,uint32(b))
dh= *_i32(a,uint32(aq)+4)
di= *_i32(a,uint32(dh)+108)
dj=m.T0[di].(func(*base.Module,int32)int32)(m,aq)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if dj==0{goto i
}
ar= *_i32(a,uint32(b))
dl= *_i32(a,uint32(ar)+4)
dm= *_i32(a,uint32(dl)+116)
dn=m.T0[dm].(func(*base.Module,int32)int32)(m,ar)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
as= *_i32(a,uint32(b))
dp= *_i32(a,uint32(as)+4)
dq= *_i32(a,uint32(dp)+108)
dr=m.T0[dq].(func(*base.Module,int32)int32)(m,as)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
at= *_i32(a,uint32(b))
dt= *_i32(a,uint32(at)+4)
du= *_i32(a,uint32(dt)+112)
dv=m.T0[du].(func(*base.Module,int32)int32)(m,at)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
Fn5089(m,dn,dr,dv)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
i:dy=int32(*(*uint8)(unsafe.Add(a,_consts[98])))
if dy&4!=0{goto S
}
T:A= *_i32(a,uint32(b))
dF= *_i32(a,uint32(A))
B= *_i32(a,uint32(dF)+88)
base.MemoryCopy(m,c+112,B,int32(560))
av=0
*_i32(a,uint32(B)+532)=av
*_i64(a,uint32(B)+524)=0
dG= *_i32(a,uint32(d))
dH= *_i32(a,uint32(dG))
dI= *_i32(a,uint32(dH)+88)
aJ= *_i64(a,uint32(dI)+8)
dJ= *_i32(a,uint32(A)+4)
dK= *_i32(a,uint32(dJ)+48)
dL=m.T0[dK].(func(*base.Module,int32,int32)int32)(m,A,av)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
*_i32(a,uint32(b))=0
Fn5106(m,b)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
dO= *_i32(a,uint32(d))
dP= *_i32(a,uint32(dO))
dQ= *_i32(a,uint32(dP)+136)
Fn13518(m,dQ+524)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
dS= *_i32(a,uint32(d))
dT= *_i32(a,uint32(dS))
dU= *_i32(a,uint32(dT)+136)
base.MemoryCopy(m,dU,c+112,int32(560))
dV= *_i32(a,uint32(d))
dW= *_i32(a,uint32(dV))
dX= *_i32(a,uint32(dW)+88)
*_i64(a,uint32(dX)+8)=aJ
*_i32(a,uint32(l1)+8)=2
goto b
S:dz= *_i32(a,uint32(b)+4)
au= *_i32(a,uint32(b))
dA= *_i32(a,uint32(au)+4)
dB= *_i32(a,uint32(dA)+144)
dC=m.T0[dB].(func(*base.Module,int32)int32)(m,au)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
Fn5090(m,dz,dC)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
goto T
A:Fn4952(m,b,d)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
B:d4= *_i32(a,uint32(b)+4)
ax= *_i32(a,uint32(b))
d5= *_i32(a,uint32(ax)+4)
d6= *_i32(a,uint32(d5)+144)
d7=m.T0[d6].(func(*base.Module,int32)int32)(m,ax)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
Fn5090(m,d4,d7)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
goto C
D:ed=int32(*(*uint8)(unsafe.Add(a,_consts[98])))
if ed&1==0{goto j
}
aA= *_i32(a,uint32(b))
ee= *_i32(a,uint32(aA)+4)
ef= *_i32(a,uint32(ee)+108)
eg=m.T0[ef].(func(*base.Module,int32)int32)(m,aA)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
if eg==0{goto j
}
aB= *_i32(a,uint32(b))
ei= *_i32(a,uint32(aB)+4)
ej= *_i32(a,uint32(ei)+116)
ek=m.T0[ej].(func(*base.Module,int32)int32)(m,aB)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
aC= *_i32(a,uint32(b))
em= *_i32(a,uint32(aC)+4)
en= *_i32(a,uint32(em)+108)
eo=m.T0[en].(func(*base.Module,int32)int32)(m,aC)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
aD= *_i32(a,uint32(b))
eq= *_i32(a,uint32(aD)+4)
er= *_i32(a,uint32(eq)+112)
es=m.T0[er].(func(*base.Module,int32)int32)(m,aD)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
Fn5089(m,ek,eo,es)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
j:Fn4952(m,b,d)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn5043(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,bN,bO,f,c,an,bP,bQ,bR,bS,bT,L,ao,bU,bV,bW int32
var bX,bY,bZ,N,b0,b1,ap,b2,b3,b4,e,d,O,P,r,b5 int32
var b,aq,b6,s,ar,as,Q,F,at,b7,b8,au,b9,t,av,R int32
var ca,aw,ax,G,H,I,ay,cb,cc,az,cd,aA,S,aB,aC,aD int32
var aE,aF,aG,aH,aI,T,aJ,k,u,ce,aK,cf,cg,aL,ch,ci int32
var cj,l,U,aM,V,ck,aN,aO,v,w,aP,aQ,n,x,aR,aS int32
var W,aT,o,y,cl,aU,cm,cn,aV,co,cp,cq,p,X,aW,Y int32
var cr,aX,aY,z,A,aZ,a0,a1,B,a2,cs,a3,ct,cu,a4,a5 int32
var a6,a7,a8,a9,cv,Z,ba,bb,bc,bd,cw,cx,cy,cz,be,bf int32
var h,aa,bg,J,cA,bh,cB,cC,bi,cD,cE,cF,bj,bk,ab,cG int32
var bl,cH,bm,bn,bo,bp,ac,bq,br,i,ad,bs,K,cI,bt,cJ int32
var cK,bu,cL,cM,cN,bv,bw,ae,cO,bx,cP,by,bz,bA,bB,af int32
var C,ag,bC,bD,bE,cQ,ah,bF,cR,cS,D,bG,E,cT,cU,cV int32
var cW,cX,cY,j,cZ,c0,q,ai,c1,aj,c2,bH,c3,ak,al,am int32
var bI,c4,bJ,c5,bK,c6,bL,c7,c8,c9 int32
var bM,da,db,dc int64
g=0
bN=m.G0
bO=m.G4
if bN-bO<65536{goto v
}
f=m.G0
c=f+ -64
m.G0=c
an=0
*_i32(a,uint32(c)+48)=an
*_i32(a,uint32(c)+40)=an
bM=0
*_i64(a,uint32(c)+32)=bM
*_i64(a,uint32(c)+24)=bM
bP= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(f+-48))=f+ -40
*_i32(a,uint32(c)+12)=f+ -32
*_i32(a,uint32(c)+8)=f+ -12
*_i32(a,uint32(c)+4)=f+ -8
*_i32(a,uint32(c))=f+ -4
bQ=Fn11538(m,bP,8784350,c)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ== -1{goto b
}
da= *_i64(a,uint32(c)+32)
if da<0{goto w
}
db= *_i64(a,uint32(c)+24)
if db<0{goto x
}
L= *_i32(a,uint32(c)+60)
ao= *_i32(a,uint32(c)+56)
if L|ao==0{goto y
}
if L!=0{goto z
}
N=ao
A:if N==0{e=g
goto j
}
b0=Fn5044(m,N,f+-20)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
ap= *_i32(a,uint32(c)+44)
if b0!= -1{e=ap
goto j
}
Fn11415(m,ap)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *_i32(a,uint32(c)+48)
Fn11415(m,b3)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b:m.G0=c- -64
return
v:base.Wasm_trap_unreachable()
for{}
a:return
w:Fn11511(m,4,9434711,0)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto b
x:Fn11511(m,5,9434711,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto b
y:Fn13880(m,9047242,0)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto b
z:bV=Fn5044(m,L,f+-16)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV!= -1{bZ= *_i32(a,uint32(c)+56)
N=bZ
goto A
}
bX= *_i32(a,uint32(c)+48)
Fn11415(m,bX)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto b
j:d= *_i32(a,uint32(c)+48)
O=f+ -24
P= *_i32(a,uint32(c)+32)
r= *_i32(a,uint32(c)+24)
b5=m.G0
b=b5-12336
m.G0=b
if r|P<0{goto B
}
s=0
*_i32(a,uint32(b)+uint32(_consts[100]))=s
*_i32(a,uint32(b)+uint32(_consts[101]))=s
*_i32(a,uint32(b)+12)=s
if d==s{n=g
x=s
goto f
}
ar= *_i32(a,uint32(d))
if ar!=0{goto C
}
aQ=0
*_i32(a,uint32(O))=aQ
n=g
x=aQ
f:if e!=0{goto D
}
B=n
a2=x
E:if a2==0{goto F
}
if 1024<=B{goto G
}
if 1000000<=r{goto H
}
a6=P
a7=r
I: *_i64(a,uint32(b)+uint32(_consts[102]))=base.I64_extend_i32_u(a7)
*_i64(a,uint32(b)+uint32(_consts[103]))=base.I64_extend_i32_u(a6)
a8=1
a9=Fn14049(m,B+a8,b+8212,b+4112,b+12,b+12312)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if a9== -1{goto J
}
if d!=0{goto K
}
L:if e!=0{goto M
}
N: *_i32(a,uint32(f+-44))=a9
C=0
e:m.G0=b+12336
ag= *_i32(a,uint32(c)+52)
bC= *_i32(a,uint32(c)+40)
bD= *_i32(a,uint32(c)+60)
bE=Fn13254(m)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if bD==0{goto g
}
if bC==0{goto g
}
ah= *_i32(a,uint32(bD))
bF= *_i32(a,uint32(ah)+20)
if bF==0{goto g
}
cR= *_i32(a,uint32(ah)+8)
cS= *_i32(a,uint32(ah)+16)
D=cS
bG=bF
E=bC
O:cT=int32(*_u8(a,uint32(D+8)))
if cT==0{am=E
goto k
}
cU= *_i32(a,uint32(D))
cV= *_i32(a,uint32(cU-8))
cW= *_i32(a,uint32(cV))
cX= *_i32(a,uint32(cW))
cY= *_i32(a,uint32(E))
if cX!=cY{am=E
goto k
}
j=Fn13301(m,bE,D)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if j!=0{goto P
}
Q:am=E+4
k:bI=bG-1
if bI!=0{D=D+(32-cR<<2&16)
bG=bI
E=am
goto O
}
g:Fn13803(m,ag)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
*_i32(a,uint32(ag))=bE
*_i32(a,uint32(ag)+8)=775
bJ= *_i32(a,uint32(c)+60)
if bJ!=0{goto R
}
S:bK= *_i32(a,uint32(c)+56)
if bK!=0{goto T
}
U:bL= *_i32(a,uint32(c)+40)
if bL!=0{goto V
}
W:if d!=0{goto X
}
Y:if e!=0{goto Z
}
aa:if C==0{goto ab
}
*_i32(a,uint32(l1)+8)=2
goto b
B:aq=0
Fn10898(m,aq,2,9115898,aq)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
C=1
goto e
C:as=ar
Q=d+4
F=g
ac:at= *_i32(a,uint32(as))
b7= *_i32(a,uint32(at)+704)
b8= *_i32(a,uint32(b7))
au=m.T0[b8].(func(*base.Module,int32)int32)(m,at+700)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if 6<uint32(au){t=F
goto l
}
if int32(1)<<(uint(au)%32)&67==0{t=F
goto l
}
t=F+1
l:av= *_i32(a,uint32(Q))
if av!=0{as=av
Q=Q+4
F=t
goto ac
}
if t!=0{goto ad
}
aF=g
ae: *_i32(a,uint32(O))=aF
aG=0
aH= *_i32(a,uint32(d))
if aH==aG{n=g
x=aG
goto f
}
aI=b+8216
T=d
aJ=aH
k=g
u=0
af:ce= *_i32(a,uint32(aJ))
aK= *_i32(a,uint32(ce)+4)
cf= *_i32(a,uint32(aK))
cg= *_i32(a,uint32(cf)+80)
aL=m.T0[cg].(func(*base.Module,int32)int32)(m,aK)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if aL==0{v=k
w=u
goto h
}
ci=Fn11115(m,aL,536870915,b+12312,1)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if ci!=0{v=k
w=u
goto h
}
l= *_i32(a,uint32(b)+uint32(_consts[103]))
if l<0{v=k
w=u
goto h
}
if 1023<uint32(l){goto m
}
U= *_i32(a,uint32(b)+uint32(_consts[101]))
aM=aI+U<<2
if U!=0{goto ag
}
ah: *_i32(a,uint32(aM))=l
*_i32(a,uint32(b)+uint32(_consts[101]))=U+1
m:if k<l{goto ai
}
aO=k
aj:v=aO
w=u+1
h:aP= *_i32(a,uint32(T)+4)
if aP!=0{T=T+4
aJ=aP
k=v
u=w
goto af
}
n=v
x=base.B2i32(w!=0)
goto f
ad:R=Fn11470(m,t+1,4)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
aw= *_i32(a,uint32(d))
if aw!=0{goto ak
}
aE=R
al: *_i32(a,uint32(aE))=0
aF=R
goto ae
ak:ax=aw
G=d
H=R
I=d
am:ay= *_i32(a,uint32(ax))
cb= *_i32(a,uint32(ay)+704)
cc= *_i32(a,uint32(cb))
az=m.T0[cc].(func(*base.Module,int32)int32)(m,ay+700)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
aA= *_i32(a,uint32(G))
if 6<uint32(az){goto n
}
if int32(1)<<(uint(az)%32)&67==0{goto n
}
*_i32(a,uint32(H))=aA
*_i32(a,uint32(G))=0
S=H+4
aB=I
an:aC=G+4
aD= *_i32(a,uint32(aC))
if aD!=0{ax=aD
G=aC
H=S
I=aB
goto am
}
aE=S
goto al
n: *_i32(a,uint32(I))=aA
S=H
aB=I+4
goto an
ag:V=aI
ao:ck= *_i32(a,uint32(V))
if ck==l{goto m
}
aN=V+4
if uint32(aN)<uint32(aM){V=aN
goto ao
}
goto ah
ai:aO=l
goto aj
D:aR= *_i32(a,uint32(e))
if aR!=0{goto ap
}
a0=n
a1=0
aq:B=a0
a2=a1+x
goto E
ap:aS=b+16
W=e
aT=aR
o=n
y=0
ar:cl= *_i32(a,uint32(aT))
aU= *_i32(a,uint32(cl)+4)
cm= *_i32(a,uint32(aU))
cn= *_i32(a,uint32(cm)+80)
aV=m.T0[cn].(func(*base.Module,int32)int32)(m,aU)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if aV==0{z=o
A=y
goto i
}
cp=Fn11115(m,aV,536870915,b+12312,1)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if cp!=0{z=o
A=y
goto i
}
p= *_i32(a,uint32(b)+uint32(_consts[103]))
if p<0{z=o
A=y
goto i
}
if 1023<uint32(p){goto o
}
X= *_i32(a,uint32(b)+12)
aW=aS+X<<2
if X!=0{goto as
}
at: *_i32(a,uint32(aW))=p
*_i32(a,uint32(b)+12)=X+1
o:if o<p{goto au
}
aY=o
av:z=aY
A=y+1
i:aZ= *_i32(a,uint32(W)+4)
if aZ!=0{W=W+4
aT=aZ
o=z
y=A
goto ar
}
a0=z
a1=base.B2i32(A!=0)
goto aq
as:Y=aS
aw:cr= *_i32(a,uint32(Y))
if cr==p{goto o
}
aX=Y+4
if uint32(aX)<uint32(aW){Y=aX
goto aw
}
goto at
au:aY=p
goto av
F:cs= *_i32(a,uint32(O))
if cs!=0{goto ax
}
a3=9047242
ay:Fn10898(m,0,2,a3,0)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
C=1
goto e
ax:a3=8684049
goto ay
G:Fn10952(m,B)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
C=1
goto e
H:a4=1000000
a5=base.I32_div_u_s(r,a4)
a6=a5+P
a7=r-a5*a4
goto I
J:Z= *(*int32)(unsafe.Add(a,_consts[104]))
ba= *(*int32)(unsafe.Add(a,_consts[105]))
if ba==0{goto az
}
bc=ba
aA:if uint32(Z)<=76{goto aB
}
bd=0
aC:cw=int32(*_u16(a,uint32(bd<<1)+uint32(_consts[106])))
cx= *_i32(a,uint32(bc)+20)
cy=Fn37851(m,cw+26781896,cx)
a=m.M
*_i32(a,uint32(b)+8)=B
*_i32(a,uint32(b)+4)=cy
*_i32(a,uint32(b))=Z
Fn10898(m,0,2,9534166,b)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
C=a8
goto e
az:bb=28255024
*(*int32)(unsafe.Add(a,_consts[105]))=bb
bc=bb
goto aA
aB:bd=Z
goto aC
K:be= *_i32(a,uint32(d))
if be==0{ac=d
goto p
}
bf=b+8216
h=d
aa=be
bg=0
J=d
q:cA= *_i32(a,uint32(aa))
bh= *_i32(a,uint32(cA)+4)
cB= *_i32(a,uint32(bh))
cC= *_i32(a,uint32(cB)+80)
bi=m.T0[cC].(func(*base.Module,int32)int32)(m,bh)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if bi==0{goto c
}
cE=Fn11115(m,bi,536870915,b+12332,1)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if cE!=0{goto c
}
bj= *_i32(a,uint32(b)+uint32(_consts[107]))
if 1023<uint32(bj){goto c
}
bk= *_i32(a,uint32(b)+uint32(_consts[101]))
if bk==0{goto c
}
ab=bf
aD:cG= *_i32(a,uint32(ab))
if bj!=cG{goto aE
}
if bg&1!=0{goto aF
}
aG:bm=4
bn=J+bm
bo= *_i32(a,uint32(h)+4)
if bo!=0{h=h+bm
aa=bo
J=bn
goto q
}
ac=bn
p: *_i32(a,uint32(ac))=0
goto L
aH:ac=J
goto p
c:bp= *_i32(a,uint32(h)+4)
if bp!=0{h=h+4
aa=bp
bg=1
goto q
}
goto aH
aE:bl=ab+4
if uint32(bl)<uint32(bf+bk<<2){ab=bl
goto aD
}
goto c
aF:cH= *_i32(a,uint32(h))
*_i32(a,uint32(J))=cH
goto aG
M:bq= *_i32(a,uint32(e))
if bq==0{af=e
goto r
}
br=b+16
i=e
ad=bq
bs=0
K=e
s:cI= *_i32(a,uint32(ad))
bt= *_i32(a,uint32(cI)+4)
cJ= *_i32(a,uint32(bt))
cK= *_i32(a,uint32(cJ)+80)
bu=m.T0[cK].(func(*base.Module,int32)int32)(m,bt)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if bu==0{goto d
}
cM=Fn11115(m,bu,536870915,b+12332,1)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if cM!=0{goto d
}
bv= *_i32(a,uint32(b)+uint32(_consts[107]))
if 1023<uint32(bv){goto d
}
bw= *_i32(a,uint32(b)+12)
if bw==0{goto d
}
ae=br
aI:cO= *_i32(a,uint32(ae))
if bv!=cO{goto aJ
}
if bs&1!=0{goto aK
}
aL:by=4
bz=K+by
bA= *_i32(a,uint32(i)+4)
if bA!=0{i=i+by
ad=bA
K=bz
goto s
}
af=bz
r: *_i32(a,uint32(af))=0
goto N
aM:af=K
goto r
d:bB= *_i32(a,uint32(i)+4)
if bB!=0{i=i+4
ad=bB
bs=1
goto s
}
goto aM
aJ:bx=ae+4
if uint32(bx)<uint32(br+bw<<2){ae=bx
goto aI
}
goto d
aK:cP= *_i32(a,uint32(i))
*_i32(a,uint32(K))=cP
goto aL
P:c0=int32(*_u8(a,uint32(j)+9))
if c0==0{goto t
}
q= *_i32(a,uint32(j))
ai= *_i32(a,uint32(q))
c1=int32(*_u8(a,uint32(j)+8))
if c1!=10{goto aN
}
if ai!=1{goto aO
}
aj= *_i32(a,uint32(q)+8)
c2= *_i32(a,uint32(q)+12)
bH= *_i32(a,uint32(q)+16)
*_i32(a,uint32(j)+8)=bH
*_i32(a,uint32(j)+4)=c2
*_i32(a,uint32(j))=aj
if bH&65280==0{goto t
}
c3= *_i32(a,uint32(aj))
ak=c3
al=aj
u: *_i32(a,uint32(al))=ak+1
t:goto Q
aN:ak=ai
al=q
goto u
aO:ak=ai
al=q
goto u
R:Fn5045(m,d,bJ)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
goto S
T:Fn5045(m,e,bK)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
goto U
V:Fn11415(m,bL)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
goto W
X:Fn11415(m,d)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto Y
Z:Fn11415(m,e)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto aa
ab: *_i32(a,uint32(l1)+8)=4
dc=int64(*_i32(a,uint32(c)+20))
*_i64(a,uint32(l1))=dc
goto b
}
func Fn7638(m*base.Module,l0 int32,l1 int32){a:=m.M
var cf,c,cg,i,aM,aN,aO,ch,ac,ci,g,aP,aQ,aR,cj,ad int32
var ck,j,cl,aS,cm,aT,cn,co,aU,d,cp,aV,cq,aW,cr,cs int32
var aX,e,ct,aY,cu,ae,cv,cw,cx,aZ,s,cy,a0,cz,af,cA int32
var cB,cC,a1,n,ag,ah,ai,aj,a2,a3,a4,ak,a5,al,S,cD int32
var cE,cF,T,cG,cH,cI,cJ,cK,am,cL,a6,a7,cM,cN,a8,cO int32
var cP,cQ,k,cR,D,cS,cT,an,a9,cU,cV,E,ba,t,cW,bb int32
var ao,bc,F,cX,cY,cZ,bd,c0,be,bf,c1,bg,bh,bi,ap,aq int32
var c2,bj,ar,bk,c3,c4,bl,c5,as,bm,bn,bo,bp,bq,u,br int32
var at,c6,h,o,c7,c8,c9,G,da,db,v,dc,bs,bt,bu,bv int32
var dd,de,df,b,f,dg,p,bw,H,dh,bx,di,by,w,bz,I int32
var dj,dk,bA,q,bB,J,dl,dm,bC,K,au,av,L,bD,dn,bE int32
var do,bF,dp,bG,dq,aw,l,x,N,r,y,bH,bI,ax,z,ay int32
var O,bJ,az,bK,bL,U,V,bM,bN,dr,bO,bP,aA,A,aB,P int32
var bQ,aC,bR,bS,W,X,bT,bU,ds,bV,bW,aD,B,aE,Q,bX int32
var aF,bY,bZ,Y,Z,b0,b1,dt,du,b2,aG,aa,dv,dw,R,b3 int32
var b4,ab,aH,b5,b6,dx,aI,C,aJ,b7,dy,b8,dz,b9,dA,ca int32
var dB,aK,dC,cb,dD,dE,dF,dG,cc,cd,ce,dH,dI,dJ int32
var aL int64
_,_=cY,c3
cf=m.G0
c=cf-32
m.G0=c
cg= *_i32(a,uint32(l0))
i= *_i32(a,uint32(cg)+84)
aM=Fn38006(m,i,9439340)
a=m.M
if aM==0{goto b
}
aN=47
aO=Fn37989(m,aM+3,aN)
a=m.M
ch=int32(*_u8(a,uint32(aO)))
if ch==aN{goto y
}
ac=0
z:if ac!=0{goto A
}
ci=Fn37997(m,i)
a=m.M
g=ci
B:aP=Fn38006(m,l1,9439340)
a=m.M
if aP==0{goto b
}
aQ=47
aR=Fn37989(m,aP+3,aQ)
a=m.M
cj=int32(*_u8(a,uint32(aR)))
if cj==aQ{goto C
}
ad=0
D:if ad!=0{goto E
}
ck=Fn37997(m,l1)
a=m.M
j=ck
F:if g==j{goto G
}
if uint32(g)<12{d=g
goto f
}
cl=int32(*_u8(a,uint32(i)+4))
if cl!=58{d=g
goto f
}
aS=g-3
cm=int32(*_u8(a,uint32(i+aS)))
if cm!=58{d=g
goto f
}
aT=i+g
cn=int32(*_u8(a,uint32(aT-2)))
if cn!=56{d=g
goto f
}
co=int32(*_u8(a,uint32(aT-1)))
if co==48{goto H
}
aU=g
I:d=aU
f:if uint32(j)<12{e=j
goto g
}
cp=int32(*_u8(a,uint32(l1)+4))
if cp!=58{e=j
goto g
}
aV=j-3
cq=int32(*_u8(a,uint32(l1+aV)))
if cq!=58{e=j
goto g
}
aW=l1+j
cr=int32(*_u8(a,uint32(aW-2)))
if cr!=56{e=j
goto g
}
cs=int32(*_u8(a,uint32(aW-1)))
if cs==48{goto J
}
aX=j
K:e=aX
g:if uint32(d)<14{s=d
goto d
}
ct=int32(*_u8(a,uint32(i)+4))
if ct!=115{s=d
goto d
}
aY=d-4
cu=int32(*_u8(a,uint32(i+aY)))
if cu!=58{s=d
goto d
}
ae=i+d
cv=int32(*_u8(a,uint32(ae-3)))
if cv!=52{s=d
goto d
}
cw=int32(*_u8(a,uint32(ae-2)))
if cw!=52{s=d
goto d
}
cx=int32(*_u8(a,uint32(ae-1)))
if cx==51{goto L
}
aZ=d
M:s=aZ
d:if uint32(e)<14{n=e
goto e
}
cy=int32(*_u8(a,uint32(l1)+4))
if cy!=115{n=e
goto e
}
a0=e-4
cz=int32(*_u8(a,uint32(l1+a0)))
if cz!=58{n=e
goto e
}
af=l1+e
cA=int32(*_u8(a,uint32(af-3)))
if cA!=52{n=e
goto e
}
cB=int32(*_u8(a,uint32(af-2)))
if cB!=52{n=e
goto e
}
cC=int32(*_u8(a,uint32(af-1)))
if cC==51{goto N
}
a1=e
O:n=a1
e:if n!=s{goto P
}
ag=n
Q:ah=0
if ag==ah{al=ah
goto p
}
ai=i
aj=l1
a2=ag
R:a3=int32(*_u8(a,uint32(ai)))
a4=int32(*_u8(a,uint32(aj)))
if a3==a4{goto S
}
al=a3-a4
p:if al==0{goto b
}
P:S=c+16
if S!=0{goto T
}
U:T=c+16
if T!=0{goto V
}
W:cJ=int32(*_u8(a,uint32(c)+24))
if cJ==0{goto b
}
cK= *(*int32)(unsafe.Add(a,_consts[108]))
am=Fn13505(m,c+16,8450230,cK)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
*_i32(a,uint32(l0)+352)=am
if am==0{goto b
}
a6=8688729
a7=8678763
cM= *_i32(a,uint32(am)+8)
cN=Fn37997(m,a6)
a=m.M
a8=Fn13251(m,cM,a6,cN)
a=m.M
if a8==0{goto X
}
cO= *_i32(a,uint32(a8))
cP=Fn37997(m,a7)
a=m.M
cQ=Fn13251(m,cO,a7,cP)
a=m.M
k=cQ
Y:if k==0{goto b
}
cR=int32(*_u8(a,uint32(k)+8))
switch cR-6{case 0:goto Z
case 1:goto aa
default:}
b:m.G0=c+32
return
y:ac=aO
goto z
A:g=ac-i
goto B
C:ad=aR
goto D
E:j=ad-l1
goto F
G:ag=g
goto Q
H:aU=aS
goto I
J:aX=aV
goto K
L:aZ=aY
goto M
N:a1=a0
goto O
S:ak=1
a5=a2-ak
if a5!=0{ai=ai+ak
aj=aj+ak
a2=a5
goto R
}
al=ah
goto p
T:cD= *(*int32)(unsafe.Add(a,_consts[109]))
*_i32(a,uint32(S)+8)=cD
cE= *(*int32)(unsafe.Add(a,_consts[110]))
*_i32(a,uint32(S)+4)=cE
cF= *(*int32)(unsafe.Add(a,_consts[111]))
*_i32(a,uint32(S))=cF
goto U
V:cG= *_i32(a,uint32(T))
cH= *_i32(a,uint32(T)+4)
cI= *_i32(a,uint32(T)+8)
*(*int32)(unsafe.Add(a,_consts[109]))=cI
*(*int32)(unsafe.Add(a,_consts[110]))=cH
*(*int32)(unsafe.Add(a,_consts[111]))=cG
goto W
a:return
X:k=0
goto Y
c:f=Fn13712(m,b,0)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
p=f+20
bw=Fn38006(m,p,9361335)
a=m.M
if bw==0{goto q
}
H=bw
ab:dh=int32(*_u8(a,uint32(H)))
if dh==0{goto q
}
bx=1
if H==p{w=bx
goto r
}
di=int32(*_u8(a,uint32(H-1)))
if di==10{w=bx
goto r
}
by=Fn38006(m,H+1,9361335)
a=m.M
if by!=0{H=by
goto ab
}
q:w=0
r:bz=Fn38006(m,p,9361329)
a=m.M
if bz==0{q=w
goto h
}
I=bz
ac:dj=int32(*_u8(a,uint32(I)))
if dj==0{q=w
goto h
}
if I!=p{goto ad
}
ae:q=w|2
h:bB=Fn38006(m,p,9361864)
a=m.M
if bB==0{K=q
goto i
}
J=bB
af:dl=int32(*_u8(a,uint32(J)))
if dl==0{K=q
goto i
}
if J!=p{goto ag
}
ah:K=q|4
i:aL= *_i64(a,uint32(l0)+376)
if aL&1==0{goto ai
}
au=K&6
aj:if aL&2==0{goto ak
}
av=au&5
al:if aL&4==0{goto am
}
L=av&3
an:if L==0{goto ao
}
aw=0
l=b+20
x=aw
N=aw
r=aw
ap:y=x+p
if L&1!=0{goto aq
}
ar:if L&2!=0{goto as
}
at:if L&4==0{goto s
}
bV=9361864
bW=int32(*_u8(a,uint32(y)))
if bW==0{goto au
}
aD=y+1
B=bV
aE=6
Q=bW
av:bX=int32(*_u8(a,uint32(B)))
if Q!=bX{Y=B
Z=Q
goto j
}
if bX==0{Y=B
Z=Q
goto j
}
if aE==0{Y=B
Z=Q
goto j
}
aF=1
bY=B+aF
bZ=int32(*_u8(a,uint32(aD)))
if bZ!=0{aD=aD+aF
B=bY
aE=aE-aF
Q=bZ
goto av
}
Y=bY
Z=0
j:b0=Y
b1=Z
aw:dt=int32(*_u8(a,uint32(b0)))
if b1-dt!=0{goto s
}
t:du= *_i32(a,uint32(b)+16)
b2=Fn37982(m,l,10,du-x)
a=m.M
if b2==0{C=N
aJ=r
goto u
}
aH=b2-l+1
b5=N
b6=r
ax:l=l+aH
x=aH+x
N=b5
r=b6
goto ap
aa: *_i64(a,uint32(c))=0
an= *_i32(a,uint32(k))
a9= *_i32(a,uint32(an)+20)
if a9==0{goto v
}
cU= *_i32(a,uint32(an)+8)
cV= *_i32(a,uint32(an)+16)
E=cV
ba=a9
t=0
ay:cW=int32(*_u8(a,uint32(E+8)))
if cW!=6{u=t
goto w
}
bb= *_i32(a,uint32(E))
ao= *_i32(a,uint32(bb)+16)
if ao==0{u=t
goto w
}
if t==0{goto az
}
bc= *_i32(a,uint32(t)+16)
F=bc+2
cX= *_i32(a,uint32(c)+4)
if uint32(cX)<=uint32(F){goto aA
}
be=t
bf=bc
aB:c1=2573
*_u16(a,uint32(bf+be)+20)=uint16(c1)
bg= *_i32(a,uint32(c))
*_i32(a,uint32(bg)+16)=F
bh= *_i32(a,uint32(E))
bi=bh+20
ap= *_i32(a,uint32(bh)+16)
aq=F+ap
c2= *_i32(a,uint32(c)+4)
if uint32(aq)<uint32(c2){as=ap
bm=F
bn=bg
bo=aq
bp=bi
goto aC
}
bj=ap
ar=aq
bk=bi
aD:c3=Fn13743(m,c,ar,0)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
bl= *_i32(a,uint32(c))
c5= *_i32(a,uint32(bl)+16)
as=bj
bm=c5
bn=bl
bo=ar
bp=bk
aC:if as!=0{goto aE
}
aF:bq= *_i32(a,uint32(c))
*_i32(a,uint32(bq)+16)=bo
u=bq
w:br=ba-1
if br!=0{E=E+(32-cU<<2&16)
ba=br
t=u
goto ay
}
if u==0{goto v
}
at=0
c6= *_i32(a,uint32(u)+16)
*_u8(a,uint32(u+c6)+20)=uint8(at)
h= *_i32(a,uint32(c))
if h==at{b=at
goto c
}
o= *_i32(a,uint32(h)+16)
c7= *_i32(a,uint32(c)+4)
if uint32(c7)<=uint32(o){goto aG
}
c8=int32(*_u8(a,uint32(h)+4))
if c8&64!=0{goto x
}
c9= *_i32(a,uint32(h))
if c9!=1{goto x
}
G=Fn11467(m,h,1,o,24)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
*_i64(a,uint32(G)+8)=0
*_i32(a,uint32(G)+16)=o
db= *_i32(a,uint32(G)+4)
*_i32(a,uint32(G)+4)=db& -513
b=G
goto c
Z:D= *_i32(a,uint32(k))
cS=int32(*_u8(a,uint32(D)+4))
if cS&64!=0{b=D
goto c
}
cT= *_i32(a,uint32(D))
*_i32(a,uint32(D))=cT+1
b=D
goto c
v:df= *(*int32)(unsafe.Add(a,_consts[112]))
b=df
goto c
az:bj=ao
ar=ao
bk=bb+20
goto aD
aA:cY=Fn13743(m,c,F,0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
bd= *_i32(a,uint32(c))
c0= *_i32(a,uint32(bd)+16)
be=bd
bf=c0
goto aB
aE:base.MemoryCopy(m,bm+bn+20,bp,as)
goto aF
aG:b=h
goto c
x:v=Fn11462(m,(o+28)&-8)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
*_i32(a,uint32(v)+16)=o
*_i64(a,uint32(v))=94489280513
*_i64(a,uint32(v)+8)=0
bs= *_i32(a,uint32(h)+16)
if uint32(o)<uint32(bs){goto aH
}
bt=bs
aI:bu=bt+1
if bu!=0{goto aJ
}
aK:dd=int32(*_u8(a,uint32(h)+4))
if dd&64!=0{b=v
goto c
}
de= *_i32(a,uint32(h))
*_i32(a,uint32(h))=de-1
b=v
goto c
aH:bt=o
goto aI
aJ:bv=20
base.MemoryCopy(m,v+bv,h+bv,bu)
goto aK
aL:q=w
goto h
aM:bA=Fn38006(m,I+1,9361329)
a=m.M
if bA!=0{I=bA
goto ac
}
goto aL
ad:dk=int32(*_u8(a,uint32(I-1)))
if dk!=10{goto aM
}
goto ae
aN:K=q
goto i
aO:bC=Fn38006(m,J+1,9361864)
a=m.M
if bC!=0{J=bC
goto af
}
goto aN
ag:dm=int32(*_u8(a,uint32(J-1)))
if dm!=10{goto aO
}
goto ah
ai:au=K
goto aj
ak:av=au
goto al
am:L=av
goto an
ao:bD= *_i32(a,uint32(f)+4)
if bD&64!=0{goto k
}
dn= *_i32(a,uint32(f))
bE=dn-1
*_i32(a,uint32(f))=bE
if bE!=0{goto k
}
if bD&128!=0{goto aP
}
Fn11415(m,f)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
k:bF= *_i32(a,uint32(b)+4)
if bF&64!=0{goto b
}
dp= *_i32(a,uint32(b))
bG=dp-1
*_i32(a,uint32(b))=bG
if bG!=0{goto b
}
if bF&128!=0{goto aQ
}
Fn11415(m,b)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
goto b
aP:Fn38023(m,f)
a=m.M
goto k
aQ:Fn38023(m,b)
a=m.M
goto b
u:b7= *_i32(a,uint32(f)+4)
if b7&64!=0{goto l
}
dy= *_i32(a,uint32(f))
b8=dy-1
*_i32(a,uint32(f))=b8
if b8!=0{goto l
}
if b7&128!=0{goto aR
}
Fn11415(m,f)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
l:b9= *_i32(a,uint32(b)+4)
if b9&64!=0{goto m
}
dA= *_i32(a,uint32(b))
ca=dA-1
*_i32(a,uint32(b))=ca
if ca!=0{goto m
}
if b9&128!=0{goto aS
}
Fn11415(m,b)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
m:aK= *_i32(a,uint32(k))
dC= *_i32(a,uint32(k)+4)
cb= *_i32(a,uint32(k)+8)
*_i32(a,uint32(l0)+368)=cb
*_i32(a,uint32(l0)+364)=dC
*_i32(a,uint32(l0)+360)=aK
if cb&65280!=0{goto aT
}
aU:if C==0{goto aV
}
*_i32(a,uint32(C)+16)=aJ
dF=0
*_u8(a,uint32(C+aJ)+20)=uint8(dF)
dG=int32(*_u8(a,uint32(C)+4))
if dG&64!=0{goto aW
}
cc=262
aX:cd=C
ce=cc
aY: *_i32(a,uint32(c)+8)=ce
*_i32(a,uint32(c))=cd
dH= *_i32(a,uint32(l0)+352)
Fn11245(m,dH,8688729,8678763,c)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
Fn13803(m,c)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
goto b
aZ:dx= *_i32(a,uint32(f)+16)
aI=dx-x
if aI!=0{goto a0
}
a1:C=R
aJ=aI+r
goto u
s:aG= *_i32(a,uint32(b)+16)
if N!=0{goto a2
}
aa=Fn11462(m,(aG+28)&-8)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
*_i32(a,uint32(aa)+16)=aG
*_i64(a,uint32(aa))=94489280513
*_i64(a,uint32(aa)+8)=0
dw= *_i32(a,uint32(b)+16)
R=aa
b3=dw
a3:b4=Fn37982(m,l,10,b3-x)
a=m.M
if b4==0{goto aZ
}
ab=b4-l+1
if ab!=0{goto a4
}
a5:aH=ab
b5=R
b6=ab+r
goto ax
aq:bH=9361335
bI=int32(*_u8(a,uint32(y)))
if bI==0{goto a6
}
ax=y+1
z=bH
ay=13
O=bI
a7:bJ=int32(*_u8(a,uint32(z)))
if O!=bJ{U=z
V=O
goto n
}
if bJ==0{U=z
V=O
goto n
}
if ay==0{U=z
V=O
goto n
}
az=1
bK=z+az
bL=int32(*_u8(a,uint32(ax)))
if bL!=0{ax=ax+az
z=bK
ay=ay-az
O=bL
goto a7
}
U=bK
V=0
n:bM=U
bN=V
a8:dr=int32(*_u8(a,uint32(bM)))
if bN-dr==0{goto t
}
goto ar
a6:bM=bH
bN=0
goto a8
as:bO=9361329
bP=int32(*_u8(a,uint32(y)))
if bP==0{goto a9
}
aA=y+1
A=bO
aB=19
P=bP
ba:bQ=int32(*_u8(a,uint32(A)))
if P!=bQ{W=A
X=P
goto o
}
if bQ==0{W=A
X=P
goto o
}
if aB==0{W=A
X=P
goto o
}
aC=1
bR=A+aC
bS=int32(*_u8(a,uint32(aA)))
if bS!=0{aA=aA+aC
A=bR
aB=aB-aC
P=bS
goto ba
}
W=bR
X=0
o:bT=W
bU=X
bb:ds=int32(*_u8(a,uint32(bT)))
if bU-ds==0{goto t
}
goto at
a9:bT=bO
bU=0
goto bb
au:b0=bV
b1=0
goto aw
a2:R=N
b3=aG
goto a3
a4:base.MemoryCopy(m,R+r+20,l,ab)
goto a5
a0:base.MemoryCopy(m,R+r+20,l,aI)
goto a1
aR:Fn38023(m,f)
a=m.M
goto l
aS:Fn38023(m,b)
a=m.M
goto m
aT:dD= *_i32(a,uint32(aK))
*_i32(a,uint32(aK))=dD+1
goto aU
aV:dE= *(*int32)(unsafe.Add(a,_consts[112]))
cd=dE
ce=6
goto aY
aW:cc=6
goto aX
}
func Fn7742(m*base.Module,l0 int32,l1 int32){a:=m.M
var cJ,b,cK,cL,R,cM,aR,z,f,cN,aS,cO,S,T,aT,aU int32
var aV,A,aW,B,aX,cP,aY,U,cQ,cR,aZ,a0,C,cS,o,c int32
var cT,V,p,cU,cV,W,X,cW,a1,cX,Y,Z,cY,a2,aa,g int32
var q,r,h,cZ,a3,c0,ab,ac,c1,a4,c2,ad,ae,c3,a5,D int32
var a6,i,a7,c4,a8,af,E,ag,a9,ah,c5,ai,c6,c7,ba,c8 int32
var aj,bb,bc,bd,F,c9,da,db,dc,be,dd,ak,bf,al,de,am int32
var df,dg,bg,dh,bh,bi,bj,bk,di,dj,bl,dk,bm,dl,dm,an int32
var ao,bn,dn,do,j,G,H,bo,dp,bp,bq,ap,dq,aq,dr,ds int32
var br,dt,bs,bt,bu,du,bv,d,bw,ar,I,bx,as,dv,at,dw int32
var dx,by,dy,bz,au,bA,bB,av,dz,aw,dA,dB,bC,dC,bD,bE int32
var bF,bG,dD,dE,s,bH,t,dF,dG,dH,bI,dI,bJ,bK,dJ,bL int32
var bM,ax,ay,dK,dL,dM,bN,dN,bO,bP,bQ,u,bR,bS,dO,bT int32
var az,aA,dP,aB,dQ,dR,bU,dS,bV,bW,bX,dT,bY,dU,dV,bZ int32
var dW,b0,dX,dY,k,b1,b2,aC,J,dZ,d0,d1,b3,d2,b4,b5 int32
var b6,l,d3,d4,d5,d6,b7,d7,K,L,b8,d8,d9,n,N,O int32
var b9,ea,ca,cb,aD,eb,aE,ec,ed,cc,ee,cd,ce,cf,ef,cg int32
var e,ch,aF,P,ci,aG,eg,aH,eh,ei,cj,ej,ck,aI,cl,cm int32
var aJ,ek,aK,el,em,cn,en,co,cp,cq,cr,eo,ep,v,cs,w int32
var eq,er,es,ct,et,cu,cv,eu,cw,cx,aL,aM,ev,ew,ex,cy int32
var ey,cz,cA,cB,x,cC,cD,ez,aN,aO,aP,eA,aQ,eB,eC,eD int32
var cE,Q,eE,cF,eF,cG,eG,eH,y,eI,eJ,cH,eK,cI int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=c6,da,df,di,dr,dw,dA,dG,dL,dQ,dU,d0,d4,ec,eh,el
_,_,_=er,ew,eB
cJ=m.G0
b=cJ-16
m.G0=b
cK= *_i32(a,uint32(l0)+28)
if cK!=0{goto r
}
R= *_i32(a,uint32(l0)+16)
cM=int32(*_u8(a,uint32(R)+136))
if cM!=8{goto b
}
aR= *_i32(a,uint32(R)+128)
z= *_i32(a,uint32(aR)+16)
f= *(*int32)(unsafe.Add(a,_consts[113]))
if z!=f{goto s
}
aY=aR
t:U= *_i32(a,uint32(aY-8))
if U==0{goto b
}
*_i64(a,uint32(b)+8)=0
cQ=Fn13254(m)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=cQ
aZ= *_i32(a,uint32(U)+20)
if aZ==0{goto b
}
a0= *_i32(a,uint32(U)+16)
C=a0
u:cS=int32(*_u8(a,uint32(C)+8))
if cS!=0{goto v
}
w:cI=C+32
if cI!=a0+aZ<<5{C=cI
goto u
}
b:m.G0=b+16
return
r:Fn11501(m)
a=m.M
cL=m.ExcPending
if cL==0{goto b
}
a:return
s:cN=int32(*_u8(a,uint32(f)+16))
if cN&1!=0{goto x
}
aV=z
y:A= *_i32(a,uint32(aV)+8)
aW=base.B2i32(A==f)
if A==f{B=aW
goto d
}
if A!=0{aV=A
goto y
}
B=aW
d:aX=B
z:if aX==0{goto b
}
cP= *_i32(a,uint32(R)+128)
aY=cP
goto t
x:aS= *_i32(a,uint32(z)+312)
if aS==0{goto A
}
cO= *_i32(a,uint32(z)+328)
S=cO
T=aS-1
B:aT= *_i32(a,uint32(S))
aU=base.B2i32(aT==f)
if aT==f{B=aU
goto d
}
if T!=0{S=S+4
T=T-1
goto B
}
B=aU
goto d
A:aX=0
goto z
v:o= *_i32(a,uint32(C))
c= *_i32(a,uint32(o)+16)
if c==0{goto g
}
cT= *_i32(a,uint32(c)+24)
switch cT{case 0:goto g
case 1:goto C
default:}
bk=5
di=Fn13743(m,b+8,bk,0)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
bl= *_i32(a,uint32(b)+8)
dk= *_i32(a,uint32(bl)+16)
bm=bl+dk
dl=int32(*(*uint8)(unsafe.Add(a,_consts[114])))
*_u8(a,uint32(bm)+24)=uint8(dl)
dm= *(*int32)(unsafe.Add(a,_consts[115]))
*_i32(a,uint32(bm)+20)=dm
an= *_i32(a,uint32(b)+8)
*_i32(a,uint32(an)+16)=5
ao= *_i32(a,uint32(o)+16)
bn= *_i32(a,uint32(ao)+20)
if bn!=0{goto D
}
bT=an
az=bk
E:aA=az+2
dP= *_i32(a,uint32(b)+12)
if uint32(aA)<uint32(dP){bV=bT
bW=aA
bX=az
goto F
}
aB=aA
G:dQ=Fn13743(m,b+8,aB,0)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
bU= *_i32(a,uint32(b)+8)
dS= *_i32(a,uint32(bU)+16)
bV=bU
bW=aB
bX=dS
F:dT=8233
*_u16(a,uint32(bV+bX)+20)=uint16(dT)
k=bW
e:b1= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b1)+16)=k
b2= *_i32(a,uint32(o))
aC=Fn37997(m,b2)
a=m.M
J=aC+k
dZ= *_i32(a,uint32(b)+12)
if uint32(dZ)<=uint32(J){goto H
}
b4=k
b5=b1
I:if aC!=0{goto J
}
K:b6= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b6)+16)=J
l=J+1
d3= *_i32(a,uint32(b)+12)
if uint32(d3)<=uint32(l){goto L
}
b7=b6
M:d7=40
*_u8(a,uint32(l+b7+19))=uint8(d7)
K= *_i32(a,uint32(b)+8)
*_i32(a,uint32(K)+16)=l
L= *_i32(a,uint32(o)+12)
if L==0{aN=K
aO=l
goto h
}
b8= *_i32(a,uint32(L)+20)
if b8==0{aN=K
aO=l
goto h
}
d8= *_i32(a,uint32(L)+8)
d9= *_i32(a,uint32(L)+16)
n=K
N=d9
O=0
b9=b8
N:ea=int32(*_u8(a,uint32(N+8)))
if ea!=0{goto O
}
x=n
cC=O
P:cD=b9-1
if cD!=0{n=x
N=N+(32-d8<<2&16)
O=cC
b9=cD
goto N
}
if x==0{goto Q
}
ez= *_i32(a,uint32(x)+16)
aN=x
aO=ez
h:aP=aO+1
eA= *_i32(a,uint32(b)+12)
if uint32(aP)<uint32(eA){cE=aN
Q=aP
goto R
}
aQ=aP
S:eB=Fn13743(m,b+8,aQ,0)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
eD= *_i32(a,uint32(b)+8)
cE=eD
Q=aQ
R:eE=41
*_u8(a,uint32(cE+Q+19))=uint8(eE)
cF= *_i32(a,uint32(b)+8)
eF=0
*_u8(a,uint32(cF+Q)+20)=uint8(eF)
*_i32(a,uint32(cF)+16)=Q
cG= *_i32(a,uint32(b)+8)
eG= *_i32(a,uint32(cG)+16)
Fn11572(m,l1,cG+20,eG)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
y= *_i32(a,uint32(b)+8)
if y!=0{goto T
}
U: *_i32(a,uint32(b)+12)=0
goto w
g:bY=5
dU=Fn13743(m,b+8,bY,0)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
bZ= *_i32(a,uint32(b)+8)
dW= *_i32(a,uint32(bZ)+16)
b0=bZ+dW
dX= *(*int32)(unsafe.Add(a,_consts[116]))
*_i32(a,uint32(b0)+20)=dX
dY=int32(*(*uint8)(unsafe.Add(a,_consts[117])))
*_u8(a,uint32(b0)+24)=uint8(dY)
k=bY
goto e
C:V=c+32
p= *_i32(a,uint32(c)+20)
cU=int32(*_u8(a,uint32(c)+8))
if cU&4!=0{goto V
}
if p!=0{goto W
}
*_i32(a,uint32(V))=0
i:g= *_i32(a,uint32(o)+16)
q=0
r= *_i32(a,uint32(g)+20)
h= *_i32(a,uint32(g+32))
cZ= *_i32(a,uint32(g)+8)
a3=cZ&4
if a3!=0{goto X
}
if uint32(r)<=uint32(h){i=q
goto c
}
c2= *_i32(a,uint32(g)+16)
ad=h
ae=c2+h<<5+8
Y:c3=int32(*_u8(a,uint32(ae)))
if c3!=0{D=ad
goto j
}
a5=ad+1
if r!=a5{ad=a5
ae=ae+32
goto Y
}
i=q
c:a7=i
Z:c4= *_i32(a,uint32(a7))
a8= *_i32(a,uint32(c4)+8)
if a8==0{goto k
}
af= *_i32(a,uint32(a8)+4)
if af==0{goto k
}
E=Fn37997(m,af)
a=m.M
ag= *_i32(a,uint32(b)+8)
if ag!=0{goto aa
}
ai=E
ab:c6=Fn13743(m,b+8,ai,0)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
ba= *_i32(a,uint32(b)+8)
c8= *_i32(a,uint32(ba)+16)
aj=ai
bb=ba
bc=c8
ac:if E!=0{goto ad
}
ae:bd= *_i32(a,uint32(b)+8)
*_i32(a,uint32(bd)+16)=aj
F=aj+1
c9= *_i32(a,uint32(b)+12)
if uint32(c9)<=uint32(F){goto af
}
be=bd
ag:dd=32
*_u8(a,uint32(F+be+19))=uint8(dd)
k=F
goto e
f: *_i32(a,uint32(V))=aa
goto i
l:aa=p
goto f
W:cX= *_i32(a,uint32(c)+16)
Y=0
Z=cX+8
ah:cY=int32(*_u8(a,uint32(Z)))
if cY!=0{aa=Y
goto f
}
a2=Y+1
if p!=a2{Y=a2
Z=Z+32
goto ah
}
goto l
ai:cV= *_i32(a,uint32(c)+16)
W=0
X=cV+8
aj:cW=int32(*_u8(a,uint32(X)))
if cW!=0{aa=W
goto f
}
a1=W+1
if p!=a1{W=a1
X=X+16
goto aj
}
goto l
V:if p!=0{goto ai
}
*_i32(a,uint32(V))=0
goto i
k:ak= *_i32(a,uint32(b)+8)
if ak==0{goto ak
}
bf= *_i32(a,uint32(ak)+16)
al=bf+8
de= *_i32(a,uint32(b)+12)
if uint32(al)<uint32(de){bh=ak
bi=al
bj=bf
goto al
}
am=al
am:df=Fn13743(m,b+8,am,0)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
bg= *_i32(a,uint32(b)+8)
dh= *_i32(a,uint32(bg)+16)
bh=bg
bi=am
bj=dh
al: *_i64(a,uint32(bh+bj)+20)=2327894055524716117
k=bi
goto e
j:if uint32(r)<=uint32(D){i=q
goto c
}
a6= *_i32(a,uint32(g)+16)
if a3!=0{goto an
}
i=a6+D<<5
goto c
X:if uint32(r)<=uint32(h){i=q
goto c
}
c0= *_i32(a,uint32(g)+16)
ab=h
ac=c0+h<<4+8
ao:c1=int32(*_u8(a,uint32(ac)))
if c1!=0{D=ab
goto j
}
a4=ab+1
if r!=a4{ab=a4
ac=ac+16
goto ao
}
i=q
goto c
an:a7=a6+D<<4
goto Z
aa:a9= *_i32(a,uint32(ag)+16)
ah=a9+E
c5= *_i32(a,uint32(b)+12)
if uint32(ah)<uint32(c5){aj=ah
bb=ag
bc=a9
goto ac
}
ai=ah
goto ab
ad:base.MemoryCopy(m,bb+bc+20,af,E)
goto ae
af:da=Fn13743(m,b+8,F,0)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc= *_i32(a,uint32(b)+8)
be=dc
goto ag
ak:am=8
goto am
D:dn= *_i32(a,uint32(ao)+8)
do= *_i32(a,uint32(ao)+16)
j=an
G=do
H=0
bo=bn
ap:dp=int32(*_u8(a,uint32(G+8)))
if dp!=0{goto aq
}
u=j
bR=H
ar:bS=bo-1
if bS!=0{j=u
G=G+(32-dn<<2&16)
H=bR
bo=bS
goto ap
}
if u==0{goto as
}
dO= *_i32(a,uint32(u)+16)
bT=u
az=dO
goto E
aq:bp= *_i32(a,uint32(G))
if 0<H{goto at
}
d=j
au:bw= *_i32(a,uint32(bp)+8)
if bw==0{goto m
}
ar= *_i32(a,uint32(bw)+4)
if ar==0{goto m
}
I=Fn37997(m,ar)
a=m.M
if d!=0{goto av
}
at=I
aw:dw=Fn13743(m,b+8,at,0)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
by= *_i32(a,uint32(b)+8)
dy= *_i32(a,uint32(by)+16)
bz=by
au=at
bA=dy
ax:if I==0{s=au
goto n
}
base.MemoryCopy(m,bz+bA+20,ar,I)
s=au
n:bH= *_i32(a,uint32(b)+8)
*_i32(a,uint32(bH)+16)=s
t=s+2
dF= *_i32(a,uint32(b)+12)
if uint32(dF)<=uint32(t){goto ay
}
bJ=bH
bK=s
az:dJ=9248
*_u16(a,uint32(bK+bJ)+20)=uint16(dJ)
bL= *_i32(a,uint32(b)+8)
*_i32(a,uint32(bL)+16)=t
bM= *_i32(a,uint32(bp)+12)
ax=Fn37997(m,bM)
a=m.M
ay=ax+t
dK= *_i32(a,uint32(b)+12)
if uint32(dK)<=uint32(ay){goto aA
}
bO=t
bP=bL
aB:if ax!=0{goto aC
}
aD:bQ= *_i32(a,uint32(b)+8)
*_i32(a,uint32(bQ)+16)=ay
u=bQ
bR=H+1
goto ar
at:if j==0{goto aE
}
bq= *_i32(a,uint32(j)+16)
ap=bq+2
dq= *_i32(a,uint32(b)+12)
if uint32(ap)<uint32(dq){bs=j
bt=ap
bu=bq
goto aF
}
aq=ap
aG:dr=Fn13743(m,b+8,aq,0)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
br= *_i32(a,uint32(b)+8)
dt= *_i32(a,uint32(br)+16)
bs=br
bt=aq
bu=dt
aF:du=8236
*_u16(a,uint32(bs+bu)+20)=uint16(du)
bv= *_i32(a,uint32(b)+8)
*_i32(a,uint32(bv)+16)=bt
d=bv
goto au
aE:aq=2
goto aG
m:if d==0{goto aH
}
bB= *_i32(a,uint32(d)+16)
av=bB+7
dz= *_i32(a,uint32(b)+12)
if uint32(av)<uint32(dz){bD=d
bE=av
bF=bB
goto aI
}
aw=av
aJ:dA=Fn13743(m,b+8,aw,0)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
bC= *_i32(a,uint32(b)+8)
dC= *_i32(a,uint32(bC)+16)
bD=bC
bE=aw
bF=dC
aI:bG=bD+bF
dD= *(*int32)(unsafe.Add(a,_consts[118]))
*_i32(a,uint32(bG)+23)=dD
dE= *(*int32)(unsafe.Add(a,_consts[119]))
*_i32(a,uint32(bG)+20)=dE
s=bE
goto n
av:bx= *_i32(a,uint32(d)+16)
as=bx+I
dv= *_i32(a,uint32(b)+12)
if uint32(as)<uint32(dv){bz=d
au=as
bA=bx
goto ax
}
at=as
goto aw
aH:aw=7
goto aJ
ay:dG=Fn13743(m,b+8,t,0)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
bI= *_i32(a,uint32(b)+8)
dI= *_i32(a,uint32(bI)+16)
bJ=bI
bK=dI
goto az
aA:dL=Fn13743(m,b+8,ay,0)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
bN= *_i32(a,uint32(b)+8)
dN= *_i32(a,uint32(bN)+16)
bO=dN
bP=bN
goto aB
aC:base.MemoryCopy(m,bO+bP+20,bM,ax)
goto aD
as:aB=2
goto G
H:d0=Fn13743(m,b+8,J,0)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
b3= *_i32(a,uint32(b)+8)
d2= *_i32(a,uint32(b3)+16)
b4=d2
b5=b3
goto I
J:base.MemoryCopy(m,b4+b5+20,b2,aC)
goto K
L:d4=Fn13743(m,b+8,l,0)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
d6= *_i32(a,uint32(b)+8)
b7=d6
goto M
O:ca= *_i32(a,uint32(N))
if 0<O{goto aK
}
e=n
aL:ch= *_i32(a,uint32(ca)+8)
if ch==0{goto o
}
aF= *_i32(a,uint32(ch)+4)
if aF==0{goto o
}
P=Fn37997(m,aF)
a=m.M
if e!=0{goto aM
}
aH=P
aN:eh=Fn13743(m,b+8,aH,0)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
cj= *_i32(a,uint32(b)+8)
ej= *_i32(a,uint32(cj)+16)
ck=cj
aI=aH
cl=ej
aO:if P==0{v=aI
goto p
}
base.MemoryCopy(m,ck+cl+20,aF,P)
v=aI
p:cs= *_i32(a,uint32(b)+8)
*_i32(a,uint32(cs)+16)=v
w=v+2
eq= *_i32(a,uint32(b)+12)
if uint32(eq)<=uint32(w){goto aP
}
cu=cs
cv=v
aQ:eu=9248
*_u16(a,uint32(cv+cu)+20)=uint16(eu)
cw= *_i32(a,uint32(b)+8)
*_i32(a,uint32(cw)+16)=w
cx= *_i32(a,uint32(ca)+12)
aL=Fn37997(m,cx)
a=m.M
aM=aL+w
ev= *_i32(a,uint32(b)+12)
if uint32(ev)<=uint32(aM){goto aR
}
cz=w
cA=cw
aS:if aL!=0{goto aT
}
aU:cB= *_i32(a,uint32(b)+8)
*_i32(a,uint32(cB)+16)=aM
x=cB
cC=O+1
goto P
aK:if n==0{goto aV
}
cb= *_i32(a,uint32(n)+16)
aD=cb+2
eb= *_i32(a,uint32(b)+12)
if uint32(aD)<uint32(eb){cd=n
ce=aD
cf=cb
goto aW
}
aE=aD
aX:ec=Fn13743(m,b+8,aE,0)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
cc= *_i32(a,uint32(b)+8)
ee= *_i32(a,uint32(cc)+16)
cd=cc
ce=aE
cf=ee
aW:ef=8236
*_u16(a,uint32(cd+cf)+20)=uint16(ef)
cg= *_i32(a,uint32(b)+8)
*_i32(a,uint32(cg)+16)=ce
e=cg
goto aL
aV:aE=2
goto aX
o:if e==0{goto aY
}
cm= *_i32(a,uint32(e)+16)
aJ=cm+7
ek= *_i32(a,uint32(b)+12)
if uint32(aJ)<uint32(ek){co=e
cp=aJ
cq=cm
goto aZ
}
aK=aJ
a0:el=Fn13743(m,b+8,aK,0)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
cn= *_i32(a,uint32(b)+8)
en= *_i32(a,uint32(cn)+16)
co=cn
cp=aK
cq=en
aZ:cr=co+cq
eo= *(*int32)(unsafe.Add(a,_consts[118]))
*_i32(a,uint32(cr)+23)=eo
ep= *(*int32)(unsafe.Add(a,_consts[119]))
*_i32(a,uint32(cr)+20)=ep
v=cp
goto p
aM:ci= *_i32(a,uint32(e)+16)
aG=ci+P
eg= *_i32(a,uint32(b)+12)
if uint32(aG)<uint32(eg){ck=e
aI=aG
cl=ci
goto aO
}
aH=aG
goto aN
aY:aK=7
goto a0
aP:er=Fn13743(m,b+8,w,0)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
ct= *_i32(a,uint32(b)+8)
et= *_i32(a,uint32(ct)+16)
cu=ct
cv=et
goto aQ
aR:ew=Fn13743(m,b+8,aM,0)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
cy= *_i32(a,uint32(b)+8)
ey= *_i32(a,uint32(cy)+16)
cz=ey
cA=cy
goto aS
aT:base.MemoryCopy(m,cz+cA+20,cx,aL)
goto aU
Q:aQ=1
goto S
T:eI=int32(*_u8(a,uint32(y)+4))
if eI&64!=0{goto q
}
eJ= *_i32(a,uint32(y))
cH=eJ-1
*_i32(a,uint32(y))=cH
if cH!=0{goto q
}
Fn11415(m,y)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
q: *_i32(a,uint32(b)+8)=0
goto U
}
func Fn7867(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b5,b,b6,b7,b8,b9,ca,cb,j,ay,cc,ba,cd,ce,n int32
var cf,cg,ch,v,Y,ci,d,cj,bb,bc,bd,ck,az,o,cl,cm int32
var be,cn,co,bf,bg,bh,cp,aA,Z,N,cq,cr,aB,bi,aC,bj int32
var w,bk,p,aa,x,bl,ab,cs,ac,ad,ct,aD,bm,bn,ae,aE int32
var cu,q,g,k,aF,bo,O,P,bp,bq,br,bs,af,e,cv,aG int32
var aH,bt,bu,bv,Q,f,cw,bw,cx,h,E,ag,bx,F,G,cy int32
var aI,cz,by,cA,aJ,bz,y,ah,bA,z,cB,bB,bC,bD,cC,aK int32
var l,cD,H,bE,ai,cE,bF,r,aL,cF,cG,cH,aj,cI,bG,I int32
var A,J,aM,aN,cJ,cK,cL,cM,bH,bI,ak,R,bJ,cN,cO,cP int32
var al,bK,bL,aO,bM,cQ,aP,aQ,bN,bO,bP,bQ,bR,aR,aS,cR int32
var cS,bS,am,S,an,K,bT,bU,cT,cU,bV,ao,cV,cW,cX,T int32
var U,V,W,aT,aU,ap,aq,aV,aW,aX,aY,aZ,cY,cZ,a0,B int32
var a1,bW,L,c0,bX,bY,c1,c2,c3,a2,bZ,ar,as,at,au,a3 int32
var a4,av,a5,aw,a6,s,i,t,C,D,u,a7,c4,c5,a8,b0 int32
var c6,ax,c7,X int32
var a9,c8,b1,b2,c9,b3,b4 int64
_,_,_,_,_=cN,cO,cV,c1,c2
c=0
b5=m.G0
b=b5-96
m.G0=b
a9=0
*_i64(a,uint32(b)+80)=a9
*_i64(a,uint32(b)+64)=a9
*_i64(a,uint32(b)+56)=a9
b6= *_i32(a,uint32(l0)+28)
b7= *(*int32)(unsafe.Add(a,_consts[120]))
*_i32(a,uint32(b)+36)=b7
*_i32(a,uint32(b)+44)=b+80
*_i32(a,uint32(b)+40)=b+88
*_i32(a,uint32(b)+32)=b+92
b8=Fn11538(m,b6,8784370,b+32)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8== -1{X=b
goto f
}
c8= *_i64(a,uint32(b)+80)
if uint64(c8-2147483648)<=18446744069414584319{goto z
}
cb= *_i32(a,uint32(b)+92)
j= *_i32(a,uint32(cb))
ay=j-32
cc= *_i32(a,uint32(ay))
if cc<0{goto A
}
ce= *_i32(a,uint32(b)+88)
n=Fn7845(m,ce,ay,5951,28,8681479,b+76,b+56)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg= *_i32(a,uint32(b)+56)
if cg!=0{goto B
}
v= *_i32(a,uint32(ay))
Y= *_i32(a,uint32(b)+80)
ci=m.G0
d=ci-512
m.G0=d
if v<0{goto C
}
cj= *(*int32)(unsafe.Add(a,_consts[121]))
if cj<=v{goto D
}
bb= *(*int32)(unsafe.Add(a,_consts[122]))
if bb==0{goto E
}
bc=bb+v*20
bd= *_i32(a,uint32(bc))
if 0<=bd{az=bd
goto p
}
ck=int32(*_u8(a,uint32(bc)+8))
if ck!=1{az=v
goto p
}
*(*int32)(unsafe.Add(a,_consts[104]))=8
az= -1
p:o=az
h:if o<0{goto F
}
cl= *(*int32)(unsafe.Add(a,_consts[123]))
if cl<=o{goto q
}
cm= *(*int32)(unsafe.Add(a,_consts[124]))
be=cm+o*12
cn=int32(*_u8(a,uint32(be)))
if cn!=1{goto q
}
co=int32(*_u8(a,uint32(be)+2))
if co!=1{goto G
}
q: *(*int32)(unsafe.Add(a,_consts[104]))=57
s=l1
i=b
t= -1
C=d
D=j
c:m.G0=C+512
if t!= -1{goto H
}
u= *(*int32)(unsafe.Add(a,_consts[104]))
*(*int32)(unsafe.Add(a,_consts[125]))=u
*_i32(a,uint32(D-24))=u
a7=2
if u==6{ax=a7
goto i
}
if u==26{ax=a7
goto i
}
if u<= -10001{goto I
}
c5=Fn37789(m,u)
a=m.M
a8=c5
J:if a8!=0{goto K
}
b0=9844351
L: *_i32(a,uint32(i)+24)=b0
*_i32(a,uint32(i)+20)=u
*_i32(a,uint32(i)+16)=8836027
Fn10898(m,0,2,8631619,i+16)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
ax=a7
i: *_i32(a,uint32(s)+8)=ax
Fn7815(m,i+76)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
X=i
f:m.G0=X+96
return
a:return
z: *_i64(a,uint32(b))=9223372034707292160
Fn11511(m,3,9101494,b)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
X=b
goto f
A:ba=0
Fn11514(m,ba,1,9049039,ba)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
X=b
goto f
B:Fn7814(m,b+56)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
X=b
goto f
C:o=v
goto h
D:o=v
goto h
E:o=v
goto h
F:s=l1
i=b
t= -1
C=d
D=j
goto c
G:bf= *_i32(a,uint32(n))
if bf==0{aA=c
goto j
}
bg= *_i32(a,uint32(n)+4)
if bg==0{aA=c
goto j
}
bh=Fn14019(m,bf,bg,d)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if 0<=bh{aA=bh
goto j
}
s=l1
i=b
t= -1
C=d
D=j
goto c
j:Z= *_i32(a,uint32(n)+8)
N= *_i32(a,uint32(n)+12)
if N!=1{goto M
}
cq= *_i32(a,uint32(Z)+4)
cr= *_i32(a,uint32(Z))
q=cq
g=cr
k=c
d:aF= *_i32(a,uint32(n)+16)
if aF==0{goto N
}
O=0
P= *_i32(a,uint32(n)+20)
if uint32(P)<12{am=O
S=O
an=c
K=c
goto k
}
if 536870911<uint32(P){goto O
}
bp=2
bq=(P+3)&1073741820
b1=base.I64_extend_i32_u(bp)*base.I64_extend_i32_u(bq)
br=base.I32_wrap_i64(b1)
if uint32(bp|bq)<65536{af=br
goto P
}
if base.I32_wrap_i64(int64(uint64(b1)>>32))!=0{goto Q
}
bs=br
R:af=bs
P:e=Fn38022(m,af)
a=m.M
if e==0{goto l
}
cv=int32(*_u8(a,uint32(e-4)))
if cv&3==0{goto l
}
if af==0{goto l
}
base.MemoryFill(m,e,int32(0),af)
l:aG=0
aH=int32(uint32(P)>>2)
bt=4
if aH==aG{Q=aG
goto r
}
b2=base.I64_extend_i32_u(aH)*base.I64_extend_i32_u(bt)
bu=base.I32_wrap_i64(b2)
if uint32(aH|bt)<65536{Q=bu
goto r
}
if base.I32_wrap_i64(int64(uint64(b2)>>32))!=0{goto S
}
bv=bu
T:Q=bv
r:f=Fn38022(m,Q)
a=m.M
if f==0{goto m
}
cw=int32(*_u8(a,uint32(f-4)))
if cw&3==0{goto m
}
if Q==0{goto m
}
base.MemoryFill(m,f,int32(0),Q)
m:if f!=0{goto U
}
bw=aG
V:if bw==0{goto W
}
h=aF
E=O
ag=c
X:bx=28
F= *_i32(a,uint32(h))
if uint32(F)<12{T=bx
U=E
V=f
W=e
goto e
}
if uint32(P+aF-h)<uint32(F){T=bx
U=E
V=f
W=e
goto e
}
G=ag+e
cy= *_i32(a,uint32(h)+8)
*_i32(a,uint32(G)+8)=cy
c9= *_i64(a,uint32(h))
*_i64(a,uint32(G))=c9
aI=F-12
cz= *_i32(a,uint32(h)+4)
if cz!=2147483647{goto s
}
by=1
*_i32(a,uint32(G)+4)=by
cA= *_i32(a,uint32(h)+8)
if cA!=by{goto s
}
aJ=int32(uint32(aI)>>2)
if aJ!=0{goto Y
}
aP=F
aQ=E
Z:bN=12
bO=aJ<<3+bN
*_i32(a,uint32(G))=bO
bP=bO+ag
if uint32(bN)<=uint32(aP){bR=aP
aR=aQ
aS=bP
goto t
}
am=aQ
S=f
an=bP
K=e
k:bT=2147483647
if uint32(bT)<=uint32(q){goto aa
}
bU=q
ab:cT= *(*int32)(unsafe.Add(a,_consts[124]))
cU=int32(*_u8(a,uint32(cT+o*12)+1))
bV=1
ao=m.Gophper.Sock_sendmsg(m,o,g,bU,cU<<6&64|(Y<<7&256|(Y<<(uint(bV)%32)&2|(int32(uint32(Y)>>4)&bV|Y&-20))),d,aA,K,an)
a=m.M
if 0<=ao{goto ac
}
if ao== -27{goto ad
}
ae: *(*int32)(unsafe.Add(a,_consts[104]))=0-ao
aT=l1
aU=b
ap=am
aq=S
aV=g
aW=d
aX=K
aY=j
aZ=k
u:cY= *(*int32)(unsafe.Add(a,_consts[104]))
if 0<ap{goto af
}
ag:ar=aT
as=aU
at=cY
au= -1
a3=aq
a4=aV
av=aW
a5=aX
aw=aY
a6=aZ
v:Fn38023(m,a3)
a=m.M
Fn38023(m,a5)
a=m.M
*(*int32)(unsafe.Add(a,_consts[104]))=at
if a6==0{s=ar
i=as
t=au
C=av
D=aw
goto c
}
Fn38023(m,a4)
a=m.M
*(*int32)(unsafe.Add(a,_consts[104]))=at
s=ar
i=as
t=au
C=av
D=aw
goto c
e: *(*int32)(unsafe.Add(a,_consts[104]))=T
aT=l1
aU=b
ap=U
aq=V
aV=g
aW=d
aX=W
aY=j
aZ=k
goto u
ac:cX= *(*int32)(unsafe.Add(a,_consts[104]))
ar=l1
as=b
at=cX
au=ao
a3=S
a4=g
av=d
a5=K
aw=j
a6=k
goto v
ah: *(*int32)(unsafe.Add(a,_consts[104]))=28
s=l1
i=b
t= -1
C=d
D=j
goto c
ai:aB=Z+4
bi=N
aC=0
aj:bj= *_i32(a,uint32(aB))
if uint32(aC^2147483647)<uint32(bj){goto ah
}
w=aC+bj
bk=bi-1
if bk!=0{aB=aB+8
bi=bk
aC=w
goto aj
}
if w==0{goto ak
}
p=Fn38022(m,w)
a=m.M
if p==0{goto al
}
aa=0
x=Z
bl=N&2147483646
am:ab= *_i32(a,uint32(x+4))
if ab!=0{goto an
}
ac=aa
ao:ad= *_i32(a,uint32(x+12))
if ad!=0{goto ap
}
aD=ac
aq:bm=x+16
bn=bl-2
if bn!=0{aa=aD
x=bm
bl=bn
goto am
}
ae=1
if N&1==0{q=w
g=p
k=ae
goto d
}
aE= *_i32(a,uint32(x+20))
if aE==0{q=w
g=p
k=ae
goto d
}
if aE==0{q=w
g=p
k=ae
goto d
}
cu= *_i32(a,uint32(bm))
base.MemoryCopy(m,aD+p,cu,aE)
q=w
g=p
k=ae
goto d
M:if 0<N{goto ai
}
q=0
g=c
k=c
goto d
ak:q=0
g=c
k=c
goto d
al:s=l1
i=b
t= -1
C=d
D=j
goto c
an:if ab!=0{goto ar
}
as:ac=aa+ab
goto ao
ar:cs= *_i32(a,uint32(x))
base.MemoryCopy(m,aa+p,cs,ab)
goto as
ap:if ad!=0{goto at
}
au:aD=ac+ad
goto aq
at:ct= *_i32(a,uint32(x+8))
base.MemoryCopy(m,ac+p,ct,ad)
goto au
N:bo=0
am=bo
S=bo
an=c
K=c
goto k
O:T=42
U=O
V=O
W=c
goto e
Q:bs= -1
goto R
S:bv= -1
goto T
U:bw=e
goto V
W:cx= *(*int32)(unsafe.Add(a,_consts[104]))
ar=l1
as=b
at=cx
au= -1
a3=f
a4=g
av=d
a5=e
aw=j
a6=k
goto v
av:am=aR
S=f
an=aS
K=e
goto k
t:cR= *_i32(a,uint32(n)+16)
cS= *_i32(a,uint32(n)+20)
bS=(bR+3)& -4
if uint32(bS+12)<uint32(cR+cS-h){h=h+bS
E=aR
ag=aS
goto X
}
goto av
s:if aI!=0{goto aw
}
ax:bR=F
aR=E
aS=(F+3)&-4+ag
goto t
Y:bz=12
y=E
ah=0
ay:bA=8
z= *_i32(a,uint32(h+bz+ah<<2))
if z<0{goto az
}
cB= *(*int32)(unsafe.Add(a,_consts[121]))
if cB<=z{goto aA
}
bB= *(*int32)(unsafe.Add(a,_consts[122]))
if bB==0{goto aB
}
bC=bB+z*20
bD= *_i32(a,uint32(bC))
if 0<=bD{aK=bD
goto w
}
cC=int32(*_u8(a,uint32(bC)+8))
if cC!=1{aK=z
goto w
}
*(*int32)(unsafe.Add(a,_consts[104]))=8
aK= -1
w:l=aK
n:if l<0{T=bA
U=y
V=f
W=e
goto e
}
cD=m.G0
H=cD-32
m.G0=H
switch int32(2){case 0:r=3
goto b
case 1:goto aC
case 2:goto aD
case 3:goto aE
default:case 6,7,8:goto aF
}
*(*int32)(unsafe.Add(a,_consts[104]))=28
o:r= -1
b:m.G0=H+32
if r<0{T=bA
U=y
V=f
W=e
goto e
}
aL=G+bz+ah<<3
*_i32(a,uint32(aL)+4)= -1
*_i32(a,uint32(aL))=l
cF= *(*int32)(unsafe.Add(a,_consts[123]))
if l<cF{goto aG
}
aH:aj=Fn14065(m,l)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if aj<0{aT=l1
aU=b
ap=y
aq=f
aV=g
aW=d
aX=e
aY=j
aZ=k
goto u
}
bG= *(*int32)(unsafe.Add(a,_consts[126]))
if bG!=256{al=bG
goto x
}
I= *(*int32)(unsafe.Add(a,_consts[127]))
A= -1024
J=3
aM=0
aI:aN=aM<<2
cJ= *_i32(a,uint32(A)+uint32(_consts[128]))
if cJ==I{goto aJ
}
cK= *_i32(a,uint32(A)+uint32(_consts[129]))
if cK==I{goto aK
}
cL= *_i32(a,uint32(A)+uint32(_consts[130]))
if cL==I{goto aL
}
cM= *_i32(a,uint32(A)+uint32(_consts[131]))
if cM==I{ak=J
R=A+28119948
goto g
}
bH=4
bI=A+16
if bI!=0{A=bI
J=J+bH
aM=aM+bH
goto aI
}
al=256
x: *_i32(a,uint32(aL)+4)=aj
bK=1
*(*int32)(unsafe.Add(a,_consts[126]))=al+bK
bL=2
*_i32(a,uint32(al<<(uint(bL)%32))+uint32(_consts[127]))=aj
*_i32(a,uint32(f+y<<(uint(bL)%32)))=aj
aO=y+bK
aM:bM=ah+1
if bM!=aJ{y=aO
ah=bM
goto ay
}
cQ= *_i32(a,uint32(h))
aP=cQ
aQ=aO
goto Z
az:l=z
goto n
aA:l=z
goto n
aB:l=z
goto n
aF: *(*int32)(unsafe.Add(a,_consts[104]))=58
goto o
aE: *_i32(a,uint32(H)+8)=4
cE= *_i32(a,0)
bF=Fn37747(m,l,cE&4095)
a=m.M
if bF==0{goto aN
}
*(*int32)(unsafe.Add(a,_consts[104]))=bF
goto o
aD:bE=Fn37746(m,l,H+8)
a=m.M
if bE!=0{goto aO
}
b3= *_i64(a,uint32(H)+16)
b4=b3&64
ai=int32(*_u16(a,uint32(H)+10))
if b3&16386!=0{goto aP
}
if b4!=0{goto aQ
}
r=ai|134217728
goto b
aC:r=0
goto b
aO: *(*int32)(unsafe.Add(a,_consts[104]))=bE
goto o
aP:if b4==0{r=ai|67108864
goto b
}
r=ai|335544320
goto b
aQ:r=ai|268435456
goto b
aN:r=0
goto b
aG:cG= *(*int32)(unsafe.Add(a,_consts[124]))
cH=int32(*_u8(a,uint32(cG+l*12)))
if cH!=0{aO=y
goto aM
}
goto aH
g: *(*int32)(unsafe.Add(a,_consts[126]))=255
bJ=1020-ak<<2
if bJ!=0{goto aR
}
aS:cN=m.Gophper.Sock_close(m,I)
a=m.M
cO=Fn14042(m,I)
a=m.M
cP= *(*int32)(unsafe.Add(a,_consts[126]))
al=cP
goto x
aL:ak=J-1
R=aN+28118920
goto g
aK:ak=J-2
R=aN+28118916
goto g
aJ:ak=J-3
R=aN+28118912
goto g
aR:base.MemoryCopy(m,R,R+4,bJ)
goto aS
aw:bQ=12
base.MemoryCopy(m,G+bQ,h+bQ,aI)
goto ax
aa:bU=bT
goto ab
ad:cV=Fn14117(m)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
goto ae
af:cZ= *(*int32)(unsafe.Add(a,_consts[126]))
a0=0
B=cZ
aT:if B<=0{a2=B
goto y
}
a1= *_i32(a,uint32(aq+a0<<2))
bW=B
L=0
aU:c0= *_i32(a,uint32(L)+uint32(_consts[127]))
if a1!=c0{goto aV
}
*(*int32)(unsafe.Add(a,_consts[126]))=B-1
bY=B<<2-L-4
if bY!=0{goto aW
}
aX:c1=m.Gophper.Sock_close(m,a1)
a=m.M
c2=Fn14042(m,a1)
a=m.M
c3= *(*int32)(unsafe.Add(a,_consts[126]))
a2=c3
y:bZ=a0+1
if bZ!=ap{a0=bZ
B=a2
goto aT
}
goto ag
aV:bX=bW-1
if bX!=0{bW=bX
L=L+4
goto aU
}
a2=B
goto y
aW:base.MemoryCopy(m,L+28118912,L+28118916,bY)
goto aX
H: *_i64(a,uint32(s))=base.I64_extend_i32_s(t)
ax=4
goto i
I:c4=Fn14059(m,-10000-u)
a=m.M
a8=c4
goto J
K:b0=a8
goto L
}
func Fn7968(m*base.Module,l0 int32,l1 int32){b:=m.M
var J,e,K,L,N,O,P,Q,R,S,f,T,x,a,h,U int32
var c,p,q,g,i,j,k,l,n,r,y,s,t,u,z,A int32
var B,v,C,D,E,F,G,H,V,d,w,o,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,I,ai,aj,ak,al,am,an int32
_=al
J=m.G0
e=J-16
m.G0=e
K= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(e)+4))=e+8
*(*int32)(unsafe.Add(b,uint32(e)))=e+12
L=Fn11538(m,K,8635180,e)
b=m.M
N=m.ExcPending
if N!=0{goto a
}
if L== -1{goto c
}
Q= *(*int32)(unsafe.Add(b,uint32(e)+8))
if Q!=32{goto d
}
f=Fn11440(m)
b=m.M
T=m.ExcPending
if T!=0{goto a
}
x=32
*(*int32)(unsafe.Add(b,uint32(f)+16))=x
*(*int64)(unsafe.Add(b,uint32(f)+8))=0
*(*int64)(unsafe.Add(b,uint32(f)))=94489280513
a=f+20
h= *(*int32)(unsafe.Add(b,uint32(e)+12))
U=m.G0
c=U-736
m.G0=c
p=c+704
Fn36986(m,p,h,h)
b=m.M
q=c+224
Fn36986(m,q,h,p)
b=m.M
g=c+672
Fn36986(m,g,h,q)
b=m.M
i=c+640
Fn36986(m,i,g,g)
b=m.M
j=c+416
Fn36986(m,j,p,i)
b=m.M
k=c+320
Fn36986(m,k,h,j)
b=m.M
l=c+608
Fn36986(m,l,i,i)
b=m.M
n=c+288
Fn36986(m,n,k,k)
b=m.M
r=c+576
Fn36986(m,r,j,n)
b=m.M
y=c+448
Fn36986(m,y,l,n)
b=m.M
s=c+544
Fn36986(m,s,r,r)
b=m.M
t=c+384
Fn36986(m,t,l,s)
b=m.M
u=c+352
Fn36986(m,u,q,t)
b=m.M
z=c+192
Fn36986(m,z,l,u)
b=m.M
A=c+160
Fn36986(m,A,g,z)
b=m.M
Fn36986(m,c+96,g,A)
b=m.M
B=c+512
Fn36986(m,B,s,u)
b=m.M
v=c+480
Fn36986(m,v,g,B)
b=m.M
C=c+256
Fn36986(m,C,y,v)
b=m.M
Fn36986(m,c+128,n,C)
b=m.M
D=c- -64
Fn36986(m,D,t,v)
b=m.M
E=c+x
Fn36986(m,E,g,D)
b=m.M
Fn36986(m,c,j,E)
b=m.M
Fn36986(m,a,k,c)
b=m.M
F=126
e:Fn36986(m,a,a,a)
b=m.M
G=F-1
if G!=0{F=G
goto e
}
Fn36986(m,a,a,c+352)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,c+704)
b=m.M
Fn36986(m,a,a,c)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,c+160)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,c)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,c+256)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,c- -64)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,c+96)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,c+320)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,c+512)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,c+192)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,c+480)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,c)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,c+128)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,a)
b=m.M
Fn36986(m,a,a,c+32)
b=m.M
m.G0=c+736
H=0
V=m.G0
d=V-16
*(*uint8)(unsafe.Add(b,uint32(d)+15))=uint8(H)
w=H
f:o=h+w
W=int32(*(*uint8)(unsafe.Add(b,uint32(o))))
X=int32(*(*uint8)(unsafe.Add(b,uint32(d)+15)))
Y=W|X
*(*uint8)(unsafe.Add(b,uint32(d)+15))=uint8(Y)
Z=int32(*(*uint8)(unsafe.Add(b,uint32(o+1))))
aa=int32(*(*uint8)(unsafe.Add(b,uint32(d)+15)))
ab=Z|aa
*(*uint8)(unsafe.Add(b,uint32(d)+15))=uint8(ab)
ac=int32(*(*uint8)(unsafe.Add(b,uint32(o+2))))
ad=int32(*(*uint8)(unsafe.Add(b,uint32(d)+15)))
ae=ac|ad
*(*uint8)(unsafe.Add(b,uint32(d)+15))=uint8(ae)
af=int32(*(*uint8)(unsafe.Add(b,uint32(o+3))))
ag=int32(*(*uint8)(unsafe.Add(b,uint32(d)+15)))
ah=af|ag
*(*uint8)(unsafe.Add(b,uint32(d)+15))=uint8(ah)
I=w+4
if 32!=I{w=I
goto f
}
ai=int32(*(*uint8)(unsafe.Add(b,uint32(d)+15)))
if int32(uint32(ai-1)>>31)!=0{goto g
}
*(*int32)(unsafe.Add(b,uint32(l1)+8))=262
*(*int32)(unsafe.Add(b,uint32(l1)))=f
an=0
*(*uint8)(unsafe.Add(b,uint32(f)+52))=uint8(an)
b:m.G0=e+16
return
a:return
c:O= *(*int32)(unsafe.Add(b,_consts[0]))
Fn7880(m,O)
b=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
d:R= *(*int32)(unsafe.Add(b,_consts[132]))
Fn11514(m,R,1,8839874,0)
b=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
g:Fn11415(m,f)
b=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *(*int32)(unsafe.Add(b,_consts[132]))
al=Fn11970(m,ak,8647430,0)
b=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
goto b
}
func Fn10024(m*base.Module,l0 int32){a:=m.M
var l,do,dp,dq,c,dr,bg,ds,dt,du,bh,dv,dw,C,dx,dy int32
var dz,P,D,dA,dB,d,aq,j,dC,bi,bj,bk,bl,E,Q,dD int32
var ar,dE,as,dF,at,dG,h,dH,o,R,dI,au,av,bm,S,dJ int32
var bn,dK,dL,bo,aw,n,dM,dN,p,T,dO,ax,bp,bq,br,bs int32
var ay,bt,U,dP,bu,dQ,dR,bv,bw,bx,F,q,V,dS,az,by int32
var bz,bA,bB,aA,bC,W,dT,bD,dU,dV,dW,bE,bF,dX,dY,k int32
var b,dZ,aB,G,d0,bG,aC,r,d1,d2,d3,bH,bI,bJ,bK,H int32
var X,d4,bL,bM,aD,Y,bN,bO,d5,d6,I,Z,d7,bP,bQ,aE int32
var aa,bR,bS,d8,d9,bT,ea,eb,ec,ed,bU,J,bV,aF,bW,ab int32
var bX,bY,bZ,ee,ef,K,b0,s,b1,eg,b2,eh,t,b3,ei,b4 int32
var ej,u,b5,ek,b6,el,b7,em,en,aG,v,eo,ep,eq,b8,ac int32
var b9,er,ca,aH,cb,es,L,cc,et,w,ad,eu,aI,cd,ce,cf int32
var cg,aJ,ch,ae,ev,ci,ew,ex,af,cj,ey,ez,aK,ck,eA,cl int32
var eB,cm,x,y,ag,eC,aL,cn,co,cp,cq,aM,cr,ah,eD,cs int32
var eE,eF,ai,ct,eG,eH,aN,cu,eI,cv,eJ,cw,cx,eK,cy,eL int32
var e,aO,aP,aQ,aR,eM,eN,eO,cz,cA,cB,aj,aS,eP,cC,ak int32
var cD,cE,eQ,eR,eS,cF,cG,al,aT,eT,aU,cH,aV,eU,cI,cJ int32
var cK,cL,aW,eV,cM,cN,cO,eW,cP,eX,f,cQ,eY,z,aX,eZ int32
var e0,e1,cR,cS,cT,e2,cU,aY,A,cV,cW,aZ,e3,cX,e4,a0 int32
var cY,e5,cZ,c0,a1,e6,a2,c1,e7,e8,e9,fa,g,c2,B,a3 int32
var a4,fb,fc,c3,am,fd,c4,c5,a5,a6,fe,ff,fg,fh,c6,fi int32
var fj,fk,fl,c7,c8,c9,fm,fn,fo,fp,fq,da,fr,fs,N,an int32
var i,a7,db,a8,ft,dc,dd,de,fu,fv,fw,fx,fy,fz,a9,ao int32
var df,ba,fA,dg,bb,O,dh,fB,fC,fD,di,fE,fF,fG,dj,bc int32
var ap,fH,bd,be,fI,fJ,fK,fL,fM,fN,dk,bf,dl,fO,fP,fQ int32
var dm,fR int32
var dn,fS,fT int64
_,_,_=e9,fo,fK
l=0
do=m.G0
dp=m.G4
if do-dp<65536{goto M
}
dq=m.G0
c=dq-1056
m.G0=c
dr=int32(*_u8(a,uint32(l0)+4))
if dr&64!=0{goto d
}
bg=l0+132
ds= *(*int32)(unsafe.Add(a,_consts[133]))
dt= *_i32(a,uint32(bg+ds<<2))
if dt!=0{goto d
}
du= *(*int32)(unsafe.Add(a,_consts[134]))
bh=bg+du<<2
dv= *_i32(a,uint32(bh))
if dv!=0{goto d
}
*_i32(a,uint32(bh))=1
dw= *_i32(a,uint32(l0)+104)
C=Fn10025(m,dw)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
dy=int32(*(*uint8)(unsafe.Add(a,_consts[135])))
if dy!=1{k=l
b=l
goto m
}
dz=int32(*_u8(a,uint32(l0)+7))
if dz&2==0{k=l
b=l
goto m
}
P= *_i32(a,uint32(l0)+64)
D=Fn38024(m,1,12)
a=m.M
if P!=0{goto N
}
O: *_i32(a,uint32(D))=P
dB=int32(*(*uint8)(unsafe.Add(a,_consts[136])))
if dB==1{goto P
}
h=l
Q:dH= *_i32(a,uint32(l0)+64)
if dH!=0{goto R
}
F= -1
S:if h!=0{goto T
}
U:k=D
b=h
m:dZ= *_i32(a,uint32(l0)+64)
if dZ!=0{goto V
}
W:if k!=0{goto X
}
Y:if b!=0{goto Z
}
aa:fN= *_i32(a,uint32(l0)+120)
if fN==0{goto d
}
dk=0
bf=dk
dl=dk
ab:fO= *_i32(a,uint32(l0)+128)
fP= *_i32(a,uint32(fO+bf))
Fn10024(m,fP)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
dm=dl+1
fR= *_i32(a,uint32(l0)+120)
if uint32(dm)<uint32(fR){bf=bf+4
dl=dm
goto ab
}
d:m.G0=c+1056
return
M:base.Wasm_trap_unreachable()
for{}
a:return
N:dA=Fn38024(m,1,int32(uint32(P)>>3)+base.B2i32(P&7!=0))
a=m.M
*_i32(a,uint32(D)+4)=dA
goto O
P:d= *_i32(a,uint32(l0)+64)
aq=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(40)))
j=Fn38022(m,aq)
a=m.M
if j==0{goto j
}
dC=int32(*_u8(a,uint32(j-4)))
if dC&3==0{goto j
}
if aq==0{goto j
}
base.MemoryFill(m,j,int32(0),aq)
j: *_i32(a,uint32(j))=d
bi=272
bj=0
if d==bj{E=bj
goto n
}
dn=base.I64_extend_i32_u(d)*base.I64_extend_i32_u(bi)
bk=base.I32_wrap_i64(dn)
if uint32(d|bi)<65536{E=bk
goto n
}
if base.I32_wrap_i64(int64(uint64(dn)>>32))!=0{goto ac
}
bl=bk
ad:E=bl
n:Q=Fn38022(m,E)
a=m.M
if Q==0{goto k
}
dD=int32(*_u8(a,uint32(Q-4)))
if dD&3==0{goto k
}
if E==0{goto k
}
base.MemoryFill(m,Q,int32(0),E)
k: *_i32(a,uint32(j)+16)=Q
ar=Fn38024(m,1,12)
a=m.M
if d!=0{goto ae
}
af: *_i32(a,uint32(ar))=d
*_i32(a,uint32(j)+4)=ar
as=Fn38024(m,1,12)
a=m.M
if d!=0{goto ag
}
ah: *_i32(a,uint32(as))=d
*_i32(a,uint32(j)+8)=as
at=Fn38024(m,1,12)
a=m.M
if d!=0{goto ai
}
aj: *_i32(a,uint32(at))=d
*_i32(a,uint32(j)+12)=at
h=j
goto Q
ac:bl= -1
goto ad
ae:dE=Fn38024(m,1,int32(uint32(d)>>3)+base.B2i32(d&7!=0))
a=m.M
*_i32(a,uint32(ar)+4)=dE
goto af
ag:dF=Fn38024(m,1,int32(uint32(d)>>3)+base.B2i32(d&7!=0))
a=m.M
*_i32(a,uint32(as)+4)=dF
goto ah
ai:dG=Fn38024(m,1,int32(uint32(d)>>3)+base.B2i32(d&7!=0))
a=m.M
*_i32(a,uint32(at)+4)=dG
goto aj
R:Fn10043(m,l0,0,D,h)
a=m.M
if h!=0{goto ak
}
al:bo= *_i32(a,uint32(l0)+64)
if 2<=uint32(bo){goto am
}
bx=bo
an:F=bx-1
goto S
ak:o= *_i32(a,uint32(h)+4)
R= *_i32(a,uint32(o))
if 0<uint32(R){goto o
}
dI=int32(*_u8(a,uint32(o)+8))
if dI==0{goto o
}
au=1
av=int32(uint32(R)>>3)+base.B2i32(R&7!=0)
if au!=av{goto ao
}
ap: *_i32(a,uint32(o))=au
o:dJ= *_i32(a,uint32(o)+4)
bn=dJ+0
dK=int32(*_u8(a,uint32(bn)))
dL=dK|1
*_u8(a,uint32(bn))=uint8(dL)
goto al
ao:bm=Fn38024(m,1,au)
a=m.M
S= *_i32(a,uint32(o)+4)
if R!=0{goto aq
}
if S==0{goto p
}
q:Fn38023(m,S)
a=m.M
p: *_i32(a,uint32(o)+4)=bm
goto ap
aq:if S==0{goto p
}
if av==0{goto q
}
base.MemoryCopy(m,bm,S,av)
goto q
am:aw=52
n=1
ar:dM= *_i32(a,uint32(l0)+68)
dN=int32(*_u8(a,uint32(dM+aw)))
if dN!=107{goto r
}
Fn10043(m,l0,n,D,h)
a=m.M
if h==0{goto r
}
p= *_i32(a,uint32(h)+4)
T= *_i32(a,uint32(p))
if uint32(n)<uint32(T){goto s
}
dO=int32(*_u8(a,uint32(p)+8))
if dO==0{goto s
}
ax=n+1
bp=3
bq=7
br=0
bs=int32(uint32(ax)>>(uint(bp)%32))+base.B2i32(ax&bq!=br)
ay=int32(uint32(T)>>(uint(bp)%32))+base.B2i32(T&bq!=br)
if bs!=ay{goto as
}
at: *_i32(a,uint32(p))=ax
s:dP= *_i32(a,uint32(p)+4)
bu=dP+int32(uint32(n)>>3)
dQ=int32(*_u8(a,uint32(bu)))
dR=int32(int64(dQ)|int64(int32(1)<<(uint(n&7)%32)))
*_u8(a,uint32(bu))=uint8(dR)
r:bv=n+1
bw= *_i32(a,uint32(l0)+64)
if uint32(bv)<uint32(bw){aw=aw+28
n=bv
goto ar
}
bx=bw
goto an
as:bt=Fn38024(m,1,bs)
a=m.M
U= *_i32(a,uint32(p)+4)
if T!=0{goto au
}
if U==0{goto t
}
u:Fn38023(m,U)
a=m.M
t: *_i32(a,uint32(p)+4)=bt
goto at
au:if U==0{goto t
}
if ay==0{goto u
}
base.MemoryCopy(m,bt,U,ay)
goto u
T:q= *_i32(a,uint32(h)+12)
V= *_i32(a,uint32(q))
if uint32(F)<uint32(V){goto v
}
dS=int32(*_u8(a,uint32(q)+8))
if dS==0{goto v
}
az=F+1
by=3
bz=7
bA=0
bB=int32(uint32(az)>>(uint(by)%32))+base.B2i32(az&bz!=bA)
aA=int32(uint32(V)>>(uint(by)%32))+base.B2i32(V&bz!=bA)
if bB!=aA{goto av
}
aw: *_i32(a,uint32(q))=az
v:dT= *_i32(a,uint32(q)+4)
bD=dT+int32(uint32(F)>>3)
dU=int32(*_u8(a,uint32(bD)))
dV=int32(int64(dU)|int64(int32(1)<<(uint(F&7)%32)))
*_u8(a,uint32(bD))=uint8(dV)
dW= *_i32(a,uint32(h)+16)
bE= *_i32(a,uint32(l0)+64)
bF=272
dX= *_i32(a,uint32(l0)+68)
dY= *_i32(a,uint32(dX+bE*28-8))
*_i32(a,uint32(dW+bE*bF-bF))=dY
goto U
av:bC=Fn38024(m,1,bB)
a=m.M
W= *_i32(a,uint32(q)+4)
if V!=0{goto ax
}
if W==0{goto w
}
x:Fn38023(m,W)
a=m.M
w: *_i32(a,uint32(q)+4)=bC
goto aw
ax:if W==0{goto w
}
if aA==0{goto x
}
base.MemoryCopy(m,bC,W,aA)
goto x
V:aB=24
G=l
ay:d0= *_i32(a,uint32(l0)+68)
bG=d0+aB
aC=int32(*_u8(a,uint32(bG)))
r= *_i32(a,uint32(bG-4))
if k!=0{goto az
}
bI=1
aA:switch aC-63{case 0,1,7,41,42:goto e
case 2,3,4,5,6,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40:goto aB
default:}
bJ=aC-137
if int32(1)<<(uint(bJ)%32)&167772161!=0{goto aC
}
bK=0
aD:if bK!=0{goto e
}
if aC==0{goto e
}
aB:H= *_i32(a,uint32(C)+4)
X= *_i32(a,uint32(H))
if uint32(r)<uint32(X){goto aE
}
bL=1
bM=r+bL
aD=Fn38024(m,bL,bM)
a=m.M
Y= *_i32(a,uint32(H)+4)
if X!=0{goto aF
}
if Y==0{goto y
}
z:Fn38023(m,Y)
a=m.M
y: *_i32(a,uint32(H))=bM
*_i32(a,uint32(H)+4)=aD
bN=aD
aG:bO=r+bN
d5=int32(*_u8(a,uint32(bO)))
d6=d5|2
*_u8(a,uint32(bO))=uint8(d6)
if bI!=0{goto e
}
I= *_i32(a,uint32(C)+4)
Z= *_i32(a,uint32(I))
if uint32(r)<uint32(Z){goto aH
}
bP=1
bQ=r+bP
aE=Fn38024(m,bP,bQ)
a=m.M
aa= *_i32(a,uint32(I)+4)
if Z!=0{goto aI
}
if aa==0{goto A
}
B:Fn38023(m,aa)
a=m.M
A: *_i32(a,uint32(I))=bQ
*_i32(a,uint32(I)+4)=aE
bR=aE
aJ:bS=r+bR
d8=int32(*_u8(a,uint32(bS)))
d9=d8|4
*_u8(a,uint32(bS))=uint8(d9)
e:bT=G+1
ea= *_i32(a,uint32(l0)+64)
if uint32(bT)<uint32(ea){aB=aB+28
G=bT
goto ay
}
goto W
az:d1= *_i32(a,uint32(k))
if uint32(G)<uint32(d1){goto aK
}
bH=0
aL:bI=base.B2i32(bH==0)
goto aA
aK:d2= *_i32(a,uint32(k)+4)
d3=int32(*_u8(a,uint32(d2+int32(uint32(G)>>3))))
bH=d3&(int32(1)<<(uint(G&7)%32))
goto aL
aC:bK=base.B2i32(uint32(bJ)<=27)
goto aD
aE:d4= *_i32(a,uint32(H)+4)
bN=d4
goto aG
aF:if Y==0{goto y
}
if X==0{goto z
}
base.MemoryCopy(m,aD,Y,X)
goto z
aH:d7= *_i32(a,uint32(I)+4)
bR=d7
goto aJ
aI:if aa==0{goto A
}
if Z==0{goto B
}
base.MemoryCopy(m,aE,aa,Z)
goto B
X:eb= *_i32(a,uint32(k)+4)
Fn38023(m,eb)
a=m.M
Fn38023(m,k)
a=m.M
goto Y
Z:Fn10026(m,c+8,l0)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
ed= *_i32(a,uint32(c)+24)
switch ed-1{case 0:goto aM
default:case 2:goto aN
}
C:ef=63
*_u8(a,uint32(c)+32)=uint8(ef)
K=1
f:b0=0
*_u8(a,uint32(c+32+K))=uint8(b0)
s= *_i32(a,uint32(c)+8)
if s==b0{goto g
}
b1= *_i32(a,uint32(s)+4)
if b1&64!=0{goto g
}
eg= *_i32(a,uint32(s))
b2=eg-1
*_i32(a,uint32(s))=b2
if b2!=0{goto g
}
if b1&128!=0{goto aO
}
Fn11415(m,s)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
g:t= *_i32(a,uint32(c)+12)
if t==0{goto h
}
b3= *_i32(a,uint32(t)+4)
if b3&64!=0{goto h
}
ei= *_i32(a,uint32(t))
b4=ei-1
*_i32(a,uint32(t))=b4
if b4!=0{goto h
}
if b3&128!=0{goto aP
}
Fn11415(m,t)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
h:u= *_i32(a,uint32(c)+16)
if u==0{goto i
}
b5= *_i32(a,uint32(u)+4)
if b5&64!=0{goto i
}
ek= *_i32(a,uint32(u))
b6=ek-1
*_i32(a,uint32(u))=b6
if b6!=0{goto i
}
if b5&128!=0{goto aQ
}
Fn11415(m,u)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
i:b7= *_i32(a,uint32(b)+4)
em= *_i32(a,uint32(b7))
if em!=0{goto aR
}
aS:cy= *_i32(a,uint32(b)+8)
eL= *_i32(a,uint32(cy))
if eL!=0{goto aT
}
aU:cP=0
eX=m.G0
f=eX-48
m.G0=f
cQ= *_i32(a,uint32(b)+4)
eY= *_i32(a,uint32(cQ))
if eY!=0{goto aV
}
aW:cU=128
aY=0
A=Fn38022(m,20)
a=m.M
*_i32(a,uint32(A)+16)=aY
*_i32(a,uint32(A)+8)=aY
*_i32(a,uint32(A)+4)=aY
*_i32(a,uint32(A)+12)=cU
cV=Fn38022(m,512)
a=m.M
*_i32(a,uint32(A))=cV
cW=cU
aZ=cV
aX:e3=Fn9921(m,7674)
a=m.M
*_i32(a,uint32(aZ))=e3
cX=cW-1
if cX!=0{cW=cX
aZ=aZ+4
goto aX
}
*_i32(a,uint32(b)+36)=A
e4= *_i32(a,uint32(b)+24)
if e4!=0{goto aY
}
aZ:m.G0=f+48
fs=m.G0
N=fs-16
m.G0=N
an= *_i32(a,uint32(C)+8)
i=c+32
a7=Fn37997(m,i)
a=m.M
if i!=0{goto a0
}
fx= *_i32(a,uint32(an))
fy= *_i32(a,uint32(an)+12)
fz=base.I32_rem_u_s(int32(-1237862857),fy)
a9=0
ao=0
df=fx+fz<<2
a1:ba=0
fA= *_i32(a,uint32(df))
dg= *_i32(a,uint32(fA))
if dg==ba{bc=ba
goto D
}
bb=dg
a2:O= *_i32(a,uint32(bb))
dh= *_i32(a,uint32(O)+12)
if i==0{goto a3
}
if dh==1{goto c
}
fC= *_i32(a,uint32(O)+8)
if a9!=fC{goto c
}
fD=int32(*_u8(a,uint32(ao)))
di= *_i32(a,uint32(O)+4)
fE=int32(*_u8(a,uint32(di)))
if fD!=fE{goto c
}
fF=Fn37983(m,ao,di,a9)
a=m.M
if fF!=0{goto c
}
a4:fG= *_i32(a,uint32(O))
*_i32(a,uint32(N+12))=fG
bc=1
D:if bc==0{goto a5
}
a6:if b!=0{goto a7
}
a8:fM= *_i32(a,uint32(N)+12)
*_i32(a,uint32(fM)+4)=b
m.G0=N+16
goto aa
aN:bV= *_i32(a,uint32(c)+16)
aF= *_i32(a,uint32(bV)+16)
bW= *_i32(a,uint32(c)+8)
ab= *_i32(a,uint32(bW)+16)
bX=aF+ab
if uint32(bX-1022)<4294966271{goto C
}
if ab!=0{goto a9
}
ba:bY=bX+2
bZ=c+32+ab
ee=15917
*_u16(a,uint32(bZ))=uint16(ee)
if aF==0{K=bY
goto f
}
base.MemoryCopy(m,bZ+2,bV+20,aF)
K=bY
goto f
aM:bU= *_i32(a,uint32(c)+16)
J= *_i32(a,uint32(bU)+16)
if uint32(J-1024)<4294966271{goto C
}
if J==0{K=J
goto f
}
base.MemoryCopy(m,c+32,bU+20,J)
K=J
goto f
a9:base.MemoryCopy(m,c+32,bW+20,ab)
goto ba
aO:Fn38023(m,s)
a=m.M
goto g
aP:Fn38023(m,t)
a=m.M
goto h
aQ:Fn38023(m,u)
a=m.M
goto i
aR:en= *_i32(a,uint32(l0)+68)
aG=b7
v=0
bb:eo= *_i32(a,uint32(aG))
if uint32(v)<uint32(eo){goto bc
}
b8=0
bd:if b8==0{goto b
}
ac= *_i32(a,uint32(l0)+68)
b9=ac+v*28
er=int32(*_u8(a,uint32(b9)+24))
if er!=107{goto b
}
ca= *_i32(a,uint32(b9)+8)
if ca== -1{goto b
}
aH=28
cb=base.I32_div_u_s(ca-en,aH)
es=int32(*_u8(a,uint32(ac+cb*aH)+24))
L=cb+base.B2i32(es==109)
cc=L*aH
et=int32(*_u8(a,uint32(ac+cc)+24))
if et!=107{goto b
}
w= *_i32(a,uint32(b)+4)
ad= *_i32(a,uint32(w))
if uint32(L)<uint32(ad){goto E
}
eu=int32(*_u8(a,uint32(w)+8))
if eu==0{goto E
}
aI=L+1
cd=3
ce=7
cf=0
cg=int32(uint32(aI)>>(uint(cd)%32))+base.B2i32(aI&ce!=cf)
aJ=int32(uint32(ad)>>(uint(cd)%32))+base.B2i32(ad&ce!=cf)
if cg!=aJ{goto be
}
bf: *_i32(a,uint32(w))=aI
E:ev= *_i32(a,uint32(w)+4)
ci=ev+int32(uint32(L)>>3)
ew=int32(*_u8(a,uint32(ci)))
ex=ew&base.I32_rotl(int32(-2),L&7)
*_u8(a,uint32(ci))=uint8(ex)
af= *_i32(a,uint32(l0)+68)
cj=af+cc
ey=int32(*_u8(a,uint32(cj)+16))
if ey&1!=0{goto b
}
ez= *_i32(a,uint32(cj)+8)
aK=28
ck=base.I32_div_u_s(ez-ac,aK)
eA=int32(*_u8(a,uint32(af+ck*aK)+24))
cl=ck+base.B2i32(eA==109)
eB=int32(*_u8(a,uint32(af+cl*aK)+24))
if eB!=107{goto b
}
cm=af
x=cl
bg:y= *_i32(a,uint32(b)+4)
ag= *_i32(a,uint32(y))
if uint32(x)<uint32(ag){goto F
}
eC=int32(*_u8(a,uint32(y)+8))
if eC==0{goto F
}
aL=x+1
cn=3
co=7
cp=0
cq=int32(uint32(aL)>>(uint(cn)%32))+base.B2i32(aL&co!=cp)
aM=int32(uint32(ag)>>(uint(cn)%32))+base.B2i32(ag&co!=cp)
if cq!=aM{goto bh
}
bi: *_i32(a,uint32(y))=aL
F:eD= *_i32(a,uint32(y)+4)
cs=eD+int32(uint32(x)>>3)
eE=int32(*_u8(a,uint32(cs)))
eF=eE&base.I32_rotl(int32(-2),x&7)
*_u8(a,uint32(cs))=uint8(eF)
ai= *_i32(a,uint32(l0)+68)
ct=ai+x*28
eG=int32(*_u8(a,uint32(ct)+16))
if eG&1!=0{goto b
}
eH= *_i32(a,uint32(ct)+8)
aN=28
cu=base.I32_div_u_s(eH-cm,aN)
eI=int32(*_u8(a,uint32(ai+cu*aN)+24))
cv=cu+base.B2i32(eI==109)
eJ=int32(*_u8(a,uint32(ai+cv*aN)+24))
if eJ==107{cm=ai
x=cv
goto bg
}
b:cw=v+1
cx= *_i32(a,uint32(b)+4)
eK= *_i32(a,uint32(cx))
if uint32(cw)<uint32(eK){aG=cx
v=cw
goto bb
}
goto aS
bc:ep= *_i32(a,uint32(aG)+4)
eq=int32(*_u8(a,uint32(ep+int32(uint32(v)>>3))))
b8=eq&(int32(1)<<(uint(v&7)%32))
goto bd
be:ch=Fn38024(m,1,cg)
a=m.M
ae= *_i32(a,uint32(w)+4)
if ad!=0{goto bj
}
if ae==0{goto G
}
H:Fn38023(m,ae)
a=m.M
G: *_i32(a,uint32(w)+4)=ch
goto bf
bj:if ae==0{goto G
}
if aJ==0{goto H
}
base.MemoryCopy(m,ch,ae,aJ)
goto H
bh:cr=Fn38024(m,1,cq)
a=m.M
ah= *_i32(a,uint32(y)+4)
if ag!=0{goto bk
}
if ah==0{goto I
}
J:Fn38023(m,ah)
a=m.M
I: *_i32(a,uint32(y)+4)=cr
goto bi
bk:if ah==0{goto I
}
if aM==0{goto J
}
base.MemoryCopy(m,cr,ah,aM)
goto J
aT:e=0
aO= -1
aP=cy
aQ=16
aR=l
bl:eM= *_i32(a,uint32(aP))
if uint32(e)<uint32(eM){goto bm
}
cz=0
bn:if cz!=0{goto bo
}
ak=aO
cD=aR
bp:cE= *_i32(a,uint32(b)+12)
eQ= *_i32(a,uint32(cE))
if uint32(e)<uint32(eQ){goto bq
}
cF=0
br:if cF!=0{goto bs
}
cM=cD
bt:cN=e+1
cO= *_i32(a,uint32(b)+8)
eW= *_i32(a,uint32(cO))
if uint32(cN)<uint32(eW){e=cN
aO=ak
aP=cO
aQ=aQ+272
aR=cM
goto bl
}
goto aU
bm:eN= *_i32(a,uint32(aP)+4)
eO=int32(*_u8(a,uint32(eN+int32(uint32(e)>>3))))
cz=eO&(int32(1)<<(uint(e&7)%32))
goto bn
bo:if aR!=0{goto bu
}
cC=1
bv:ak=e
cD=cC
goto bp
bu:cA= *_i32(a,uint32(b)+16)
cB=272
aj=cA+aO*cB
*_i32(a,uint32(aj)+16)=e
aS=1
*_i32(a,uint32(aj)+12)=aS
*_i32(a,uint32(aj)+8)=e-aS
eP= *_i32(a,uint32(cA+e*cB))
*_i32(a,uint32(aj)+4)=eP
cC=aS
goto bv
bq:eR= *_i32(a,uint32(cE)+4)
eS=int32(*_u8(a,uint32(eR+int32(uint32(e)>>3))))
cF=eS&(int32(1)<<(uint(e&7)%32))
goto br
bs:cG=0
al= *_i32(a,uint32(b)+16)
aT=al+e*272
eT= *_i32(a,uint32(aT)+12)
if eT!=0{goto bw
}
cL=cG
bx:aW=al+ak*272
*_i32(a,uint32(aW)+8)=e
*_i32(a,uint32(aW)+12)=cL
eV= *_i32(a,uint32(aT))
*_i32(a,uint32(aW)+4)=eV
cM=cG
goto bt
bw:aU=al+ak*272+16
cH=0
aV=aQ+al
by:eU= *_i32(a,uint32(aV))
*_i32(a,uint32(aU))=eU
cI=4
cJ=cH+1
cK= *_i32(a,uint32(aT)+12)
if uint32(cJ)<uint32(cK){aU=aU+cI
cH=cJ
aV=aV+cI
goto by
}
cL=cK
goto bx
aV:z=cP
aX=cQ
bz:eZ= *_i32(a,uint32(aX))
if uint32(z)<uint32(eZ){goto bA
}
cR=0
bB:if cR!=0{goto bC
}
bD:cS=z+1
cT= *_i32(a,uint32(b)+4)
e2= *_i32(a,uint32(cT))
if uint32(cS)<uint32(e2){z=cS
aX=cT
goto bz
}
goto aW
bA:e0= *_i32(a,uint32(aX)+4)
e1=int32(*_u8(a,uint32(e0+int32(uint32(z)>>3))))
cR=e1&(int32(1)<<(uint(z&7)%32))
goto bB
bC:Fn10017(m,z,b,0)
a=m.M
goto bD
aY:a0=cP
bE:cY=0
e5= *(*int32)(unsafe.Add(a,_consts[137]))
*_i32(a,uint32(f)+24)=e5
fS= *(*int64)(unsafe.Add(a,_consts[138]))
*_i64(a,uint32(f)+16)=fS
fT= *(*int64)(unsafe.Add(a,_consts[139]))
*_i64(a,uint32(f)+8)=fT
cZ= *_i32(a,uint32(b)+32)
c0=a0<<2
a1= *_i32(a,uint32(cZ+c0))
e6= *_i32(a,uint32(a1))
if e6!=0{goto bF
}
c7=cY
c8=cZ
c9=0
bG:fm= *_i32(a,uint32(b)+36)
fn= *_i32(a,uint32(c8+c0))
fo=Fn9887(m,fm,c9,c7,fn)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
fq= *_i32(a,uint32(f)+16)
Fn38023(m,fq)
a=m.M
da=a0+1
fr= *_i32(a,uint32(b)+24)
if uint32(da)<uint32(fr){a0=da
goto bE
}
goto aZ
bF:a2=cY
c1=0
bH:e7= *_i32(a,uint32(a1)+8)
e8= *_i32(a,uint32(e7+a2))
*_i32(a,uint32(f))=e8
e9=Fn11088(m,f+32,15,9360595,f)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
g=f+8
c2=f+32
B=Fn37997(m,c2)
a=m.M
a3= *_i32(a,uint32(g)+4)
if a3==0{goto l
}
a4= *_i32(a,uint32(g))
if a4==0{goto l
}
if uint32(a3-1)<uint32(B+a4){goto l
}
fb= *_i32(a,uint32(g)+8)
a5=fb
a6=a4
K:if B!=0{goto bI
}
bJ:fe= *_i32(a,uint32(g)+8)
ff= *_i32(a,uint32(g))
fg=0
*_u8(a,uint32(fe+ff+B))=uint8(fg)
fh= *_i32(a,uint32(g))
*_i32(a,uint32(g))=fh+B
c6=c1+1
fi= *_i32(a,uint32(a1))
if uint32(c6)<uint32(fi){a2=a2+4
c1=c6
goto bH
}
fj= *_i32(a,uint32(b)+32)
fk= *_i32(a,uint32(f)+8)
fl= *_i32(a,uint32(f)+16)
c7=fk
c8=fj
c9=fl
goto bG
l:fc= *_i32(a,uint32(g)+8)
c3=B+1024
am=Fn38025(m,fc,a3+c3)
a=m.M
*_i32(a,uint32(g)+8)=am
fd= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=fd+c3
c4= *_i32(a,uint32(g))
if c4!=0{a5=am
a6=c4
goto K
}
c5=0
*_u8(a,uint32(am))=uint8(c5)
a5=am
a6=c5
goto K
bI:base.MemoryCopy(m,a5+a6,c2,B)
goto bJ
a0:if a7==0{goto bK
}
db=5381
a8=i
bL:ft=int32(*_i8(a,uint32(a8)))
dc=ft^db*33
dd=a8+1
if uint32(dd)<uint32(i+a7){db=dc
a8=dd
goto bL
}
de=dc
bM:fu= *_i32(a,uint32(an))
fv= *_i32(a,uint32(an)+12)
fw=base.I32_rem_u_s(de,fv)
a9=a7
ao=i
df=fu+fw<<2
goto a1
bK:de=5381
goto bM
bN:bc=ba
goto D
c:dj= *_i32(a,uint32(bb)+8)
if dj!=0{bb=dj
goto a2
}
goto bN
a3:if dh==0{goto c
}
fB= *_i32(a,uint32(O)+4)
if fB==ao{goto a4
}
goto c
a5:ap=Fn38022(m,8)
a=m.M
fH=Fn37997(m,i)
a=m.M
bd=fH+1
be=Fn38022(m,bd)
a=m.M
if be==0{goto L
}
if bd==0{goto L
}
base.MemoryCopy(m,be,i,bd)
L: *_i32(a,uint32(ap)+4)=0
*_i32(a,uint32(ap))=be
*_i32(a,uint32(N)+12)=ap
fI= *_i32(a,uint32(C)+8)
fJ=Fn37997(m,i)
a=m.M
fK=Fn9887(m,fI,i,fJ,ap)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
goto a6
a7: *_i32(a,uint32(C)+20)=1
goto a8
}
func Fn10045(m*base.Module){a:=m.M
var S,aY,b,c,aZ,T,z,U,a0,V,a1,f,a2,a3,e,a4 int32
var a5,a6,d,a7,W,a8,a9,X,ba,Y,bb,Z,o,bc,aa,bd int32
var ab,be,ac,p,bf,ad,bg,ae,bh,af,q,ag,bi,ah,bj,ai int32
var bk,aj,bl,ak,bm,al,bn,bo,bp,am,bq,br,an,bs,bt,bu int32
var ao,r,bv,s,ap,t,aq,A,bw,ar,u,bx,as,at,by,bz int32
var B,au,av,aw,C,bA,bB,ax,ay,D,bC,az,bD,bE,bF,bG int32
var i,bH,bI,bJ,bK,bL,v,aA,E,bM,aB,w,bN,aC,aD,bO int32
var bP,aE,aF,F,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1 int32
var b2,b3,b4,b5,b6,g,b7,G,b8,aG,H,aH,b9,aI,h,I int32
var J,ca,K,x,aJ,L,aK,N,y,O,cb,j,cc,cd,ce,l int32
var aL,cf,P,cg,Q,aM,ch,ci,aN,cj,aO,aP,R,ck,cl,cm int32
var cn,co,cp,cq,cr,cs,ct,cu,aQ,aR,cv,n,cw,cx,aS,cy int32
var cz,cA,cB,cC,cD,aT,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN int32
var cO,k,aU,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1 int32
var c2,c3,c4,c5,c6,aV,aW int32
var c7,c8,c9,da,db,dc,dd,de,df,dg,dh,di,dj,dk,dl,aX int64
var dm int64
S=0
aY=m.G0
b=aY-336
m.G0=b
c=Fn38022(m,20)
a=m.M
*_u8(a,uint32(c)+16)=uint8(S)
*_i64(a,uint32(c)+8)=4294967296
*_i64(a,uint32(c))=0
*(*int32)(unsafe.Add(a,_consts[140]))=27827236
aZ= *(*int32)(unsafe.Add(a,_consts[141]))
T=S
z=aZ
m:U= *_i32(a,uint32(z)+8)
a0=Fn37990(m,U,8835703)
a=m.M
V=base.B2i32(a0==0)|T
a1=Fn37990(m,U,8958481)
a=m.M
if a1!=0{goto b
}
f=Fn11438(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(f)+16)=14
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
a3=0
*_u8(a,uint32(f)+34)=uint8(a3)
c7= *(*int64)(unsafe.Add(a,_consts[142]))
*_i64(a,uint32(f)+20)=c7
c8= *(*int64)(unsafe.Add(a,_consts[143]))
*_i64(a,uint32(f)+26)=c8
e=Fn11438(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(e)+16)=18
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
a5=0
*_u8(a,uint32(e)+38)=uint8(a5)
c9= *(*int64)(unsafe.Add(a,_consts[144]))
*_i64(a,uint32(e)+20)=c9
da= *(*int64)(unsafe.Add(a,_consts[145]))
*_i64(a,uint32(e)+28)=da
a6=int32(*(*uint16)(unsafe.Add(a,_consts[146])))
*_u16(a,uint32(e)+36)=uint16(a6)
d=Fn11439(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(d)+16)=26
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
W=0
*_u8(a,uint32(d)+46)=uint8(W)
db= *(*int64)(unsafe.Add(a,_consts[147]))
*_i64(a,uint32(d)+20)=db
dc= *(*int64)(unsafe.Add(a,_consts[148]))
*_i64(a,uint32(d)+28)=dc
dd= *(*int64)(unsafe.Add(a,_consts[149]))
*_i64(a,uint32(d)+36)=dd
a8=int32(*(*uint16)(unsafe.Add(a,_consts[150])))
*_u16(a,uint32(d)+44)=uint16(a8)
a9= *(*int32)(unsafe.Add(a,_consts[151]))
X=Fn13325(m,a9,f)
a=m.M
if X==W{goto n
}
ba= *_i32(a,uint32(X))
Y= *_i32(a,uint32(ba)+20)
bb= *(*int32)(unsafe.Add(a,_consts[112]))
if Y!=0{goto o
}
Z=bb
p:o=Z
q:bc= *(*int32)(unsafe.Add(a,_consts[151]))
aa=Fn13325(m,bc,e)
a=m.M
if aa==0{goto r
}
bd= *_i32(a,uint32(aa))
ab= *_i32(a,uint32(bd)+20)
be= *(*int32)(unsafe.Add(a,_consts[112]))
if ab!=0{goto s
}
ac=be
t:p=ac
u:bf= *(*int32)(unsafe.Add(a,_consts[151]))
ad=Fn13325(m,bf,d)
a=m.M
if ad==0{goto v
}
bg= *_i32(a,uint32(ad))
ae= *_i32(a,uint32(bg)+20)
bh= *(*int32)(unsafe.Add(a,_consts[112]))
if ae!=0{goto w
}
af=bh
x:q=af
y:ag= *_i32(a,uint32(f)+4)
if ag&64!=0{goto f
}
bi= *_i32(a,uint32(f))
ah=bi-1
*_i32(a,uint32(f))=ah
if ah!=0{goto f
}
if ag&128!=0{goto z
}
Fn11415(m,f)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
f:ai= *_i32(a,uint32(e)+4)
if ai&64!=0{goto g
}
bk= *_i32(a,uint32(e))
aj=bk-1
*_i32(a,uint32(e))=aj
if aj!=0{goto g
}
if ai&128!=0{goto A
}
Fn11415(m,e)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
g:ak= *_i32(a,uint32(d)+4)
if ak&64!=0{goto h
}
bm= *_i32(a,uint32(d))
al=bm-1
*_i32(a,uint32(d))=al
if al!=0{goto h
}
if ak&128!=0{goto B
}
Fn11415(m,d)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
h:if o==0{goto b
}
bo= *_i32(a,uint32(o)+16)
if bo==1{goto C
}
am=0
D:if am!=0{goto b
}
if p==0{goto b
}
bq= *_i32(a,uint32(p)+16)
if bq==1{goto E
}
an=0
F:if an!=0{goto b
}
if q==0{goto b
}
bs= *_i32(a,uint32(q)+16)
if bs==1{goto G
}
H:if V&1==0{goto i
}
Fn9927(m,2,3,9304704,8958419,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
i:r= *(*int32)(unsafe.Add(a,_consts[152]))
bv=int32(*_u8(a,uint32(r)))
if bv!=0{goto I
}
i= *(*int32)(unsafe.Add(a,_consts[153]))
if i==0{goto c
}
bH=Fn37997(m,i)
a=m.M
if bH!=36{goto c
}
bI=int32(*_u8(a,uint32(i)+8))
if bI!=45{goto c
}
bJ=int32(*_u8(a,uint32(i)+13))
if bJ!=45{goto c
}
bK=int32(*_u8(a,uint32(i)+18))
if bK!=45{goto c
}
bL=int32(*_u8(a,uint32(i)+23))
if bL!=45{goto c
}
v=i
aA=36
E= -1
J:bM=int32(*_u8(a,uint32(v)))
aB=255
w=2
bN= *_i32(a,uint32((bM^E)&aB<<(uint(w)%32))+uint32(_consts[154]))
aC=8
aD=bN^int32(uint32(E)>>(uint(aC)%32))
bO=int32(*_u8(a,uint32(v+1)))
bP= *_i32(a,uint32((aD^bO)&aB<<(uint(w)%32))+uint32(_consts[154]))
aE=bP^int32(uint32(aD)>>(uint(aC)%32))
aF=aA-w
if aF!=0{v=v+w
aA=aF
E=aE
goto J
}
*_i32(a,uint32(b)+288)=(aE^-1)&15+97
F=Fn9949(m,8774712,b+288)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i32(a,uint32(b)+276)=9020
*_i32(a,uint32(b)+272)=F
Fn9927(m,2,7,0,9476391,b+272)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *(*int32)(unsafe.Add(a,_consts[155]))
bT=Fn10050(m,F,9020,bS)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[156]))=bT
Fn38023(m,F)
a=m.M
k=3
d: *(*int32)(unsafe.Add(a,_consts[157]))=k
aU= *(*int32)(unsafe.Add(a,_consts[156]))
if 0<=aU{goto K
}
switch aU+3{case 0:goto L
case 1:goto M
case 2:goto N
default:}
e:c4=int32(*(*uint8)(unsafe.Add(a,_consts[158])))
if c4&2==0{goto O
}
P:c6= *_i32(a,uint32(c)+12)
aV=c6-1
*_i32(a,uint32(c)+12)=aV
if aV==0{goto Q
}
R:m.G0=b+336
return
b:ao= *_i32(a,uint32(z))
if ao!=0{T=V
z=ao
goto m
}
goto i
a:return
n:o=0
goto q
o:Z=Y
goto p
r:p=0
goto u
s:ac=ab
goto t
v:q=0
goto y
w:af=ae
goto x
z:Fn38023(m,f)
a=m.M
goto f
A:Fn38023(m,e)
a=m.M
goto g
B:Fn38023(m,d)
a=m.M
goto h
C:bp=int32(*_u8(a,uint32(o)+20))
am=base.B2i32(bp==48)
goto D
E:br=int32(*_u8(a,uint32(p)+20))
an=base.B2i32(br==48)
goto F
G:bt=int32(*_u8(a,uint32(q)+20))
if bt==48{goto b
}
goto H
I:s=Fn37997(m,r)
a=m.M
if s==0{goto S
}
ap= -1
if s!=1{goto T
}
aw=r
C=ap
U:bA=int32(*_u8(a,uint32(aw)))
bB= *_i32(a,uint32((bA^C)&255<<2)+uint32(_consts[154]))
ax=bB^int32(uint32(C)>>8)
V:ay=ax^ -1
W: *_i32(a,uint32(b)+320)=ay&15+97
D=Fn9949(m,8774712,b+320)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(b)+308)=9020
*_i32(a,uint32(b)+304)=D
az=2
Fn9927(m,az,7,0,9476391,b+304)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *(*int32)(unsafe.Add(a,_consts[155]))
bF=Fn10050(m,D,9020,bE)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[156]))=bF
Fn38023(m,D)
a=m.M
k=az
goto d
S:ay=0
goto W
T:t=r
aq=s& -2
A=ap
X:bw=int32(*_u8(a,uint32(t)))
ar=255
u=2
bx= *_i32(a,uint32((bw^A)&ar<<(uint(u)%32))+uint32(_consts[154]))
as=8
at=bx^int32(uint32(A)>>(uint(as)%32))
by=int32(*_u8(a,uint32(t+1)))
bz= *_i32(a,uint32((at^by)&ar<<(uint(u)%32))+uint32(_consts[154]))
B=bz^int32(uint32(at)>>(uint(as)%32))
au=t+u
av=aq-u
if av!=0{t=au
aq=av
A=B
goto X
}
if s&1==0{ax=B
goto V
}
aw=au
C=B
goto U
c:bV=int32(*(*uint8)(unsafe.Add(a,_consts[159])))
if bV==0{goto Y
}
b5= *(*int32)(unsafe.Add(a,_consts[160]))
*_i32(a,uint32(b)+224)=b5
Fn9927(m,2,7,0,9509345,b+224)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
g=Fn38022(m,8)
a=m.M
*_i64(a,uint32(g))=0
b7= *(*int32)(unsafe.Add(a,_consts[160]))
Fn9870(m,9510910,b7,g,-1)
a=m.M
G=1
b8= *_i32(a,uint32(g))
if b8<=0{goto j
}
aG=0
H=aG
aH=aG
Z:b9= *_i32(a,uint32(g)+4)
aI= *_i32(a,uint32(b9+H))
h=aI
I=0-aI
aa:J=int32(*_u8(a,uint32(h)))
if uint32(J-9)<5{goto k
}
if J==32{goto k
}
if J==0{goto ab
}
K=Fn37997(m,h)
a=m.M
if K<2{goto ac
}
x=h+K-1
ad:aJ=int32(*_u8(a,uint32(x)))
if base.B2i32(5<=uint32(aJ-9))&base.B2i32(aJ!=32)!=0{goto ae
}
L=x-1
if uint32(h)<uint32(L){x=L
goto ad
}
N=L+1
l:y=N+I
O=Fn38022(m,y+1)
a=m.M
if y!=0{goto af
}
ag:cb=0
*_u8(a,uint32(O+y))=uint8(cb)
j=O
ah: *_i32(a,uint32(b)+208)=j
Fn9927(m,2,7,0,9509182,b+208)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd= *(*int32)(unsafe.Add(a,_consts[161]))
ce=Fn37997(m,j)
a=m.M
l=Fn13251(m,cd,j,ce)
a=m.M
if l!=0{goto ai
}
Fn38023(m,j)
a=m.M
aL=aH+1
cf= *_i32(a,uint32(g))
if aL<cf{H=H+4
aH=aL
goto Z
}
j:cm= *(*int32)(unsafe.Add(a,_consts[162]))
*_i32(a,uint32(b)+96)=cm
dg= *(*int64)(unsafe.Add(a,_consts[163]))
*_i64(a,uint32(b)+104)=dg
Fn9948(m,c,9515462,b+96)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co= *(*int32)(unsafe.Add(a,_consts[162]))
*_i32(a,uint32(b)+80)=co
dh= *(*int64)(unsafe.Add(a,_consts[163]))
*_u32(a,uint32(b)+84)=uint32(dh)
Fn9927(m,2,3,9234898,9476178,b+80)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *(*int32)(unsafe.Add(a,_consts[162]))
cr= *(*int32)(unsafe.Add(a,_consts[163]))
cs= *(*int32)(unsafe.Add(a,_consts[155]))
ct=Fn10050(m,cq,cr,cs)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[156]))=ct
k=G
goto d
Y:bW= *(*int32)(unsafe.Add(a,_consts[162]))
*_i32(a,uint32(b)+256)=bW
de= *(*int64)(unsafe.Add(a,_consts[163]))
*_i64(a,uint32(b)+264)=de
Fn9948(m,c,9515404,b+256)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *(*int32)(unsafe.Add(a,_consts[162]))
*_i32(a,uint32(b)+240)=bY
df= *(*int64)(unsafe.Add(a,_consts[163]))
*_u32(a,uint32(b)+244)=uint32(df)
Fn9927(m,2,7,0,9476391,b+240)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *(*int32)(unsafe.Add(a,_consts[162]))
b1= *(*int32)(unsafe.Add(a,_consts[163]))
b2= *(*int32)(unsafe.Add(a,_consts[155]))
b3=Fn10050(m,b0,b1,b2)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[156]))=b3
k=1
goto d
aj:aQ=44
aR=Fn37989(m,R,aQ)
a=m.M
cv=int32(*_u8(a,uint32(aR)))
if cv==aQ{goto ak
}
n=0
al:if n!=0{goto am
}
aS=aP
an: *_i32(a,uint32(b+176))=j
*_i32(a,uint32(b)+160)=aS+20
di= *(*int64)(unsafe.Add(a,_consts[163]))
*_i64(a,uint32(b)+168)=di
Fn9948(m,c,9523799,b+160)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz= *_i32(a,uint32(l))
dj= *(*int64)(unsafe.Add(a,_consts[163]))
*_u32(a,uint32(b)+148)=uint32(dj)
*_i32(a,uint32(b)+144)=cz+20
Fn9927(m,2,7,0,9476112,b+144)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
Fn38023(m,j)
a=m.M
cB= *_i32(a,uint32(l))
cC= *(*int32)(unsafe.Add(a,_consts[163]))
cD= *(*int32)(unsafe.Add(a,_consts[155]))
aT=Fn10050(m,cB+20,cC,cD)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[156]))=aT
if aT<0{goto ao
}
ap:if n==0{k=G
goto d
}
cO=44
*_u8(a,uint32(n))=uint8(cO)
k=G
goto d
ai:P=0
cg= *_i32(a,uint32(g))
if P<cg{goto aq
}
ar:aO= *_i32(a,uint32(g)+4)
if aO!=0{goto as
}
at:Fn38023(m,g)
a=m.M
aP= *_i32(a,uint32(l))
R=aP+20
ck=Fn38006(m,R,9439340)
a=m.M
if ck==0{goto aj
}
*_i32(a,uint32(b)+192)=R
Fn9927(m,2,3,9234935,9509287,b+192)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto j
ae:N=x+1
goto l
k:aK=1
h=h+aK
I=I-aK
goto aa
ab:ca=Fn37993(m,9844351)
a=m.M
j=ca
goto ah
ac:N=h+K
goto l
af:base.MemoryCopy(m,O,h,y)
goto ag
aq:Q=P
aM=P
au:ch= *_i32(a,uint32(g)+4)
ci= *_i32(a,uint32(ch+Q))
Fn38023(m,ci)
a=m.M
aN=aM+1
cj= *_i32(a,uint32(g))
if aN<cj{Q=Q+4
aM=aN
goto au
}
goto ar
as:Fn38023(m,aO)
a=m.M
goto at
ak:n=aR
goto al
am:cw=0
*_u8(a,uint32(n))=uint8(cw)
cx= *_i32(a,uint32(l))
aS=cx
goto an
ao:cF= *(*int32)(unsafe.Add(a,_consts[162]))
*_i32(a,uint32(b)+128)=cF
dk= *(*int64)(unsafe.Add(a,_consts[163]))
*_i64(a,uint32(b)+136)=dk
Fn9948(m,c,9515460,b+128)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH= *(*int32)(unsafe.Add(a,_consts[162]))
*_i32(a,uint32(b)+112)=cH
dl= *(*int64)(unsafe.Add(a,_consts[163]))
*_u32(a,uint32(b)+116)=uint32(dl)
Fn9927(m,2,3,9248622,9476278,b+112)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ= *(*int32)(unsafe.Add(a,_consts[162]))
cK= *(*int32)(unsafe.Add(a,_consts[163]))
cL= *(*int32)(unsafe.Add(a,_consts[155]))
cM=Fn10050(m,cJ,cK,cL)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[156]))=cM
goto ap
K:cP= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+16)=cP
Fn9927(m,2,7,0,9453248,b+16)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[164]))=0
cR=0
*(*uint8)(unsafe.Add(a,_consts[165]))=uint8(cR)
cS= *(*int32)(unsafe.Add(a,_consts[140]))
cT= *_i32(a,uint32(cS))
cU=m.T0[cT].(func(*base.Module,int32,int32)int32)(m,28082012,2)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if cU!=0{Fn12034(m)
a=m.M
aX=0
*(*int64)(unsafe.Add(a,_consts[166]))=aX
Fn12033(m,aX)
a=m.M
goto e
}
cW= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b))=cW
Fn9927(m,2,1,9192541,9453792,b)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto e
L:c2= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+64)=c2
Fn9927(m,2,1,9253549,9477514,b- -64)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
goto e
M:c0= *_i32(a,uint32(c)+8)
dm= *(*int64)(unsafe.Add(a,_consts[155]))
*_i64(a,uint32(b)+48)=dm
*_i32(a,uint32(b)+56)=c0
Fn9927(m,2,1,9181671,9453723,b+48)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto e
N:cY= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+32)=cY
Fn9927(m,2,1,9248620,9453673,b+32)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto e
O:c5=int32(*(*uint8)(unsafe.Add(a,_consts[165])))
*(*uint8)(unsafe.Add(a,_consts[167]))=uint8(c5)
goto P
Q:aW= *_i32(a,uint32(c)+8)
if aW!=0{goto av
}
aw:Fn38023(m,c)
a=m.M
goto R
av:Fn38023(m,aW)
a=m.M
goto aw
}
func Fn13304(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,n,e,F,o,p,G,H int64
var q,g,I,J,K,L,N,O,d,P,Q,R,S,T,U,V int32
var h,W,X,r,Y,s,Z,c,aa,ab,t,ac,u,v,w,i int32
var x,ad,ae,af,ag,y,z,A,f,ah,B,ai,aj,ak,al,j int32
var C,D,E,am,an,k,ao int32
l= *_i64(a,uint32(l0)+40)
if l!=int64(-9223372036854775807-1){goto h
}
b=0
i:q= *_i32(a,uint32(l0)+8)
if q&4!=0{goto j
}
if q&8!=0{goto k
}
ad= *_i32(a,uint32(l0)+20)
ae= *_i32(a,uint32(l0)+28)
if uint32(ad)<uint32(ae){goto b
}
af=Fn13288(m,l0,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af== -1{j= -1
goto d
}
b:y= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=y+1
z= *_i32(a,uint32(l0)+16)
A=y<<5
f=z+A
ah= *_i32(a,uint32(l0)+12)
B=(ah|base.I32_wrap_i64(b))<<2
ai= *_i32(a,uint32(z+B))
*_i32(a,uint32(f)+12)=ai
aj= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aj+B))=A
F= *_i64(a,uint32(l0)+40)
if F<=b{goto l
}
m: *_i32(a,uint32(f)+24)=0
*_i64(a,uint32(f)+16)=b
ak= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=ak+1
G= *_i64(a,uint32(l1))
al= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(f)+8)=al
*_i64(a,uint32(f))=G
j=f
d:return j
h:b=l
goto i
c:C=base.I32_wrap_i64(b)
D=1
E=C+D
*_i32(a,uint32(l0)+20)=E
am= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=am+D
*_i64(a,uint32(l0)+40)=base.I64_extend_i32_u(E)
H= *_i64(a,uint32(l1))
an= *_i32(a,uint32(l0)+16)
k=an+C<<4
ao= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(k)+8)=ao
*_i64(a,uint32(k))=H
return k
j:g= *_i32(a,uint32(l0)+28)
n=base.I64_extend_i32_u(g)
if uint64(b)<uint64(n){goto c
}
if uint64(n)<=uint64(int64(uint64(b)>>1)){goto e
}
I= *_i32(a,uint32(l0)+24)
if uint32(I)<=uint32(int32(uint32(g)>>1)){goto e
}
J=Fn13260(m,l0,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!= -1{goto c
}
j= -1
goto d
e:L= *_i32(a,uint32(l0)+20)
if uint32(g)<=uint32(L){goto n
}
o:N=Fn13267(m,l0,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!= -1{goto b
}
*_i32(a,uint32(l0)+28)=g
return-1
a:return 0
n: *_i32(a,uint32(l0)+28)=g<<1
goto o
k:d= *_i32(a,uint32(l0)+28)
if uint64(b)<uint64(base.I64_extend_i32_u(d)){goto p
}
Y=int32(*_u8(a,uint32(l0)+4))
if Y&128!=0{goto q
}
if d==8{goto r
}
t=Fn11474(m,d*40)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if t!=0{u=t
goto f
}
return-1
p:P=int32(*_u8(a,uint32(l0)+4))
if P&128!=0{goto s
}
if d==8{goto t
}
U=Fn11474(m,d<<4|8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
h=U
g:if h==0{goto u
}
W=20
*_u8(a,uint32(l0)+8)=uint8(W)
X= *_i32(a,uint32(l0)+12)
r=h-X<<2
*_i32(a,uint32(l0)+16)=r
*_i64(a,uint32(r-8))= -1
goto c
s:Q=Fn11413(m,d<<4|8)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h=Q
goto g
t:S=Fn11474(m,136)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
h=S
goto g
u:return-1
f:v=0
w=v-d<<1
*_i32(a,uint32(l0)+12)=w
*_i32(a,uint32(l0)+8)=16
i=d<<3
x=u+i
*_i32(a,uint32(l0)+16)=x
if i==v{goto b
}
base.MemoryFill(m,x+w<<2,int32(255),i)
goto b
q:s=Fn11413(m,d*40)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if s!=0{u=s
goto f
}
return-1
r:c=Fn11474(m,320)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if c!=0{*_i32(a,uint32(l0)+12)= -16
ab=16
*_u8(a,uint32(l0)+8)=uint8(ab)
e= -1
*_i64(a,uint32(c))=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+48)=e
*_i64(a,uint32(c)+56)=e
*_i32(a,uint32(l0)+16)=c- -64
goto b
}
return-1
l:o=b+1
if o<b{goto v
}
p=o
w: *_i64(a,uint32(l0)+40)=p
goto m
v:p=9223372036854775807
goto w
}
func Fn14736(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,b4,b,aE,u,b5,b6,aF,aG,c,aH,i,p,O,b7,d int32
var b8,b9,ca,cb,cc,aI,cd,aJ,ce,aK,cf,aL,cg,aM,ag,ch int32
var ci,cj,aN,ck,cl,cm,cn,aO,ah,aP,ai,aj,aQ,aR,ak,aS int32
var aT,aU,aV,aW,co,cp,cq,aX,al,P,cr,cs,ct,v,am,aY int32
var aZ,a0,a1,a2,a3,an,w,k,Q,x,a4,cu,R,cv,a5,a6 int32
var y,z,a7,cw,a8,S,cx,cy,a9,ba,cz,q,ao,ap,cA,h int32
var T,U,bb,cB,bc,bd,be,cC,cD,cE,cF,V,cG,cH,bf,bg int32
var bh,bi,A,W,cI,aq,bj,ar,as,bk,bl,at,bm,bn,bo,bp int32
var bq,br,bs,bt,cJ,cK,X,cL,cM,bu,cN,B,au,bv,bw,bx int32
var cO,cP,by,cQ,C,r,D,E,e,F,Y,cR,f,cS,bz,bA int32
var cT,cU,bB,cV,g,s,bC,bD,bE,Z,bF,cW,j,l,bG,cX int32
var cY,cZ,bH,c0,av,bI,c1,c2,aw,bJ,bK,c3,c4,ax,bL,c5 int32
var c6,c7,o,t,ay,c8,c9,da,bM,db,dc,bN,dd,de,df,bO int32
var dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds,aa,bP,dt int32
var du,dv,dw,G,dx,ab,dy,dz,dA,dB,dC,dD,dE,dF,bQ,az int32
var ac,dG,dH,dI,H,aA,bR,bS,bT,bU,bV,bW,aB,I,n,ad int32
var J,bX,dJ,ae,dK,bY,bZ,K,L,b0,dL,b1,af,dM,dN,dO int32
var dP,dQ,dR,dS,aC,b2,aD,dT,dU,dV,dW,dX,dY,dZ,b3,d0 int32
var d1,d2,d3 int32
_,_=cv,dK
N=0
b4=m.G0
b=b4-32
m.G0=b
aE= *_i32(a,uint32(l0)+328)
u= *_i32(a,uint32(l0)+484)
*_i32(a,uint32(b)+20)=N
b5= *_i32(a,uint32(l0)+uint32(_consts[168]))
b6= *_i32(a,uint32(b5)+288)
aF=1
aG=b6-aF
c= *_i32(a,uint32(l0)+68)
aH= *_i32(a,uint32(c)+92)
i=aH-aF
p=N
i:O=p
N:b7= *_i32(a,uint32(l0)+uint32(_consts[168]))
d=Fn14467(m,b7)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if d== -1{goto r
}
if d==59{goto O
}
if O!=0{goto s
}
if d!=35{goto s
}
b9= *_i32(a,uint32(l0)+296)
if b9==0{goto t
}
ca= *_i32(a,uint32(l0)+208)
if ca&-2==12{goto t
}
Fn14717(m,c,35)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
p=1
goto i
b:m.G0=b+32
return
t:d2= *_i32(a,uint32(l0)+uint32(_consts[168]))
Fn14469(m,35,d2)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
goto b
u:ck= *_i32(a,uint32(c)+84)
cl= *_i32(a,uint32(c)+92)
cm=0
*_u8(a,uint32(ck+cl))=uint8(cm)
cn= *_i32(a,uint32(c)+84)
aO=cn+i
ah=int32(*_u8(a,uint32(aO)))
aP=int32(*(*uint8)(unsafe.Add(a,_consts[169])))
if ah==aP{goto P
}
aT=ah
aU=aP
Q:if base.I32_extend8_s(aU)<base.I32_extend8_s(aT){goto R
}
aV= -1
S:aW=aV
T:if aW!=0{goto c
}
co= *_i32(a,uint32(l0)+472)
if co!=0{goto c
}
cp= *_i32(a,uint32(c)+28)
if cp!=0{goto c
}
cq= *_i32(a,uint32(l0)+464)
if cq!=0{goto c
}
aX= *_i32(a,uint32(l0)+128)
al= *_i32(a,uint32(l0)+68)
P= *_i32(a,uint32(al)+36)
cr= *_i32(a,uint32(l0)+472)
if cr!=0{goto v
}
cs= *_i32(a,uint32(al)+28)
if cs!=0{goto v
}
v=0
U:am=0
aY=base.B2i32(P&8188!=am)|base.B2i32(uint32(aX-3)<2)
if aY!=0{goto V
}
aZ=base.B2i32(aX&-3==am)
W:if P==0{goto X
}
if base.B2i32(P!=393216)|v!=0{goto Y
}
a8=131072
Z:S=a8
j:if S==131072{goto c
}
cx= *_i32(a,uint32(c)+84)
Fn14613(m,l0,549,cx+i,39)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
c:if l1!=4{goto w
}
if d!=59{goto w
}
*_i32(a,uint32(b)+20)=393216
*_i32(a,uint32(b)+24)=255
aa=0
k:bP= *_i32(a,uint32(b)+24)
if bP&-32==128{goto x
}
dt=base.B2i32(d==59)
if d==59{goto y
}
if uint32(bP)<256{goto y
}
x: *_i32(a,uint32(c)+4)=aG
du= *_i32(a,uint32(l0)+uint32(_consts[168]))
dv= *_i32(a,uint32(du)+292)
*_i32(a,uint32(c))=dv
dw= *_i32(a,uint32(c)+92)
if uint32(aH)<uint32(dw){goto aa
}
bQ= *_i32(a,uint32(l0)+128)
az= *_i32(a,uint32(l0)+68)
ac= *_i32(a,uint32(az)+36)
dG= *_i32(a,uint32(l0)+472)
if dG!=0{goto z
}
dH= *_i32(a,uint32(az)+28)
if dH!=0{goto z
}
H=0
ab:aA=0
bR=base.B2i32(ac&8188!=aA)|base.B2i32(uint32(bQ-3)<2)
if bR!=0{goto ac
}
bS=base.B2i32(bQ&-3==aA)
ad:if ac==0{goto ae
}
if base.B2i32(ac!=393216)|H!=0{goto af
}
b1=131072
ag:af=b1
l:if af==131072{goto b
}
dM= *_i32(a,uint32(c)+84)
dN= *_i32(a,uint32(b)+24)
Fn14613(m,l0,642,dM+i,dN)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto b
O:aN=0
goto u
r:aN=1
goto u
ah:ci= *_i32(a,uint32(l0)+uint32(_consts[168]))
Fn14469(m,d,ci)
a=m.M
cj=m.ExcPending
if cj==0{goto r
}
a:return
s:if O!=1{goto A
}
if p!=1{goto A
}
if d==120{goto ai
}
aI=0
if base.B2i32(u==aI)&base.B2i32(d==88)==aI{goto B
}
Fn14717(m,c,d)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
p=2
goto i
m:if ag!=0{goto aj
}
goto ah
ak:if uint32(d)<=127{goto al
}
aM=0
am:ag=aM
goto m
B:if uint32(d)<=127{goto an
}
aL=0
ao:ag=aL
goto m
A:switch p-1{case 0:goto B
case 1:goto ak
default:}
if uint32(d)<=127{goto ap
}
aK=0
aq:ag=aK
goto m
ai:Fn14717(m,c,d)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
p=2
goto i
ap:aJ=2
ce= *_i32(a,uint32(d<<(uint(aJ)%32))+uint32(_consts[170]))
aK=int32(uint32(ce)>>(uint(aJ)%32))&1
goto aq
an:cf= *_i32(a,uint32(d<<2)+uint32(_consts[170]))
aL=cf&1
goto ao
al:cg= *_i32(a,uint32(d<<2)+uint32(_consts[170]))
aM=int32(uint32(cg)>>7)&1
goto am
aj:Fn14717(m,c,d)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
O=O+1
goto N
P:ai=aO+1
aj=8560205
aQ=ah
ar:if aQ==0{goto as
}
aR=int32(*_u8(a,uint32(aj)))
ak=int32(*_u8(a,uint32(ai)))
aS=1
if ak==aR{ai=ai+aS
aj=aj+aS
aQ=ak
goto ar
}
aT=ak
aU=aR
goto Q
as:aW=0
goto T
R:aV=1
goto S
v:ct= *_i32(a,uint32(l0)+204)
v=base.B2i32(ct==0)
goto U
V:aZ=am
goto W
X:a0=131072
if v!=0{goto at
}
a1=a0
au:if P!=0{goto av
}
a2=a1
aw:S=a2
goto j
at:a1=262144
goto au
av:a2=a0
goto aw
Y:a3= *_i32(a,uint32(al)+32)
if aZ&v==0{goto ax
}
if a3&393216==262144{S=262144
goto j
}
ax:an=0
w=an
k=an
Q=24027152
x=an
ay:if int32(1)<<(uint(w)%32)&659455!=0{goto az
}
a4=0
aA:if a4!=0{y=k
z=x
goto n
}
if aY&base.B2i32(uint32(w-17)<4294967285)!=0{y=k
z=x
goto n
}
cu= *_i32(a,uint32(Q+4))
if cu&a3==0{y=k
z=x
goto n
}
R= *_i32(a,uint32(Q))
cv=base.B2i32(uint32(k-1)<uint32(R))
if uint32(k-1)<uint32(R){goto aB
}
a5=w
aC:if uint32(k-1)<uint32(R){goto aD
}
a6=R
aE:y=a6
z=a5
n:a7=w+1
if a7!=19{w=a7
k=y
Q=Q+28
x=z
goto ay
}
if y==0{goto aF
}
cw= *_i32(a,uint32(z*28)+uint32(_consts[171]))
a8=cw
goto Z
az:a4=v
goto aA
aB:a5=x
goto aC
aD:a6=k
goto aE
aF:S=0
goto j
y:if dt==0{goto aG
}
aH:if aa!=0{goto aI
}
C:Fn14717(m,c,59)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
D:b3= *_i32(a,uint32(l0)+68)
d0= *_i32(a,uint32(b3)+32)
d1= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b3)+32)=d0&(d1|57344)
goto b
w:a9=0
ba=base.B2i32(aE==a9)
cz= *_i32(a,uint32(c)+84)
q=cz+i
ao=b+24
ap=b+20
cA=m.G0
h=cA-32
m.G0=h
T=int32(*_u8(a,uint32(q)+1))
if T==a9{goto d
}
if T!=35{goto aJ
}
*_i32(a,uint32(h)+28)=0
be=int32(*_u8(a,uint32(q)+2))
if be!=120{goto aK
}
aL: *_i32(a,uint32(h))=h+28
cC=Fn37960(m,q+3,8433090,h)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
V=cC
aM:cG= *_i32(a,uint32(h)+28)
cH=base.B2i32(V==1)
if V==1{goto aN
}
bf=0
aO: *_i32(a,uint32(ao))=bf
if u!=0{goto aP
}
bg=57344
aQ:if V==1{goto aR
}
bh=bg
aS: *_i32(a,uint32(ap))=bh
X=cH
E:m.G0=h+32
if aE!=0{goto F
}
if X==0{goto F
}
cL= *_i32(a,uint32(b)+24)
if base.B2i32(cL&-1024==55296)==0{goto aT
}
cM= *_i32(a,uint32(l0)+uint32(_consts[168]))
bu=Fn14467(m,cM)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if bu!=38{goto aU
}
B= *_i32(a,uint32(l0)+68)
au= *_i32(a,uint32(b)+24)
bv=0
*_i32(a,uint32(b)+28)=bv
if B==bv{goto e
}
bw=32
bx= *_i32(a,uint32(B)+124)
cO= *_i32(a,uint32(bx))
cP= *_i32(a,uint32(cO)+4)
by=m.T0[cP].(func(*base.Module,int32,int32,int32)int32)(m,bx,0,bw)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if by==0{goto e
}
C=by
r=N
D=bw
E=N
f:e=E
F=C
Y=D
aV:cR= *_i32(a,uint32(l0)+uint32(_consts[168]))
f=Fn14467(m,cR)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if f== -1{goto aW
}
if f==59{goto aX
}
if uint32(e+2)<=uint32(Y){g=F
s=Y
goto G
}
bz= *_i32(a,uint32(B)+124)
bA=Y<<1
cT= *_i32(a,uint32(bz))
cU= *_i32(a,uint32(cT)+4)
bB=m.T0[cU].(func(*base.Module,int32,int32,int32)int32)(m,bz,F,bA)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if bB!=0{g=bB
s=bA
goto G
}
j=0
l=e
g:if f!=59{o=j
t=l
goto h
}
bG=0
*_u8(a,uint32(j+l))=uint8(bG)
if r==bG{av=j
bI=l
goto H
}
*_i32(a,uint32(b)+16)=b+28
cX=Fn37960(m,j+2,8433090,b+16)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
aw=j
bJ=l
bK=cX
aY:if bK!=1{goto I
}
c3= *_i32(a,uint32(b)+28)
if base.B2i32(c3&-1024==56320)==0{goto I
}
c4= *_i32(a,uint32(b)+28)
ax=c4+au<<10-56613888
*_i32(a,uint32(b)+28)=ax
bL=65534
if base.B2i32(ax&bL!=bL)&base.B2i32(65535<uint32(ax))==0{goto aZ
}
c5= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+24)=c5
a0:bN= *_i32(a,uint32(B)+124)
dd= *_i32(a,uint32(bN))
de= *_i32(a,uint32(dd)+8)
m.T0[de].(func(*base.Module,int32,int32))(m,bN,aw)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
F:if X!=0{aa=ba
goto k
}
goto x
a1:cJ= *_i32(a,uint32(A))
*_i32(a,uint32(ao))=cJ
cK= *_i32(a,uint32(A-4))
*_i32(a,uint32(ap))=cK
X=1
goto E
d:bs=0
*_i32(a,uint32(ao))=bs
if u!=0{goto a2
}
bt=57344
a3: *_i32(a,uint32(ap))=bt
X=bs
goto E
a4:bi= *_i32(a,uint32(U))
if bi==0{goto d
}
A=U+8
W=bi
a5:cI=int32(*_u8(a,uint32(W)))
if T!=cI{goto d
}
aq=int32(*_u8(a,uint32(q+1)))
bj=int32(*_u8(a,uint32(W)))
if aq==bj{goto a6
}
bn=aq
bo=bj
a7:if base.I32_extend8_s(bo)<base.I32_extend8_s(bn){goto a8
}
bp= -1
a9:bq=bp
ba:if bq==0{goto a1
}
br= *_i32(a,uint32(A+4))
if br!=0{A=A+12
W=br
goto a5
}
goto d
aJ:U=23818000
bb=8860603
bb:cB=int32(*_u8(a,uint32(bb)))
if T==cB{goto a4
}
bc=U+12
bd= *_i32(a,uint32(bc))
if bd!=0{U=bc
bb=bd
goto bb
}
goto d
J: *_i32(a,uint32(h)+16)=h+28
cE=Fn37960(m,q+2,8447544,h+16)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
V=cE
goto aM
aK:if u!=0{goto J
}
if be!=88{goto J
}
goto aL
aN:bf=cG
goto aO
aP:bg=65536
goto aQ
aR:bh=401407
goto aS
a6:ar=q+2
as=W+1
bk=aq
bc:if bk==0{goto bd
}
bl=int32(*_u8(a,uint32(as)))
at=int32(*_u8(a,uint32(ar)))
bm=1
if at==bl{ar=ar+bm
as=as+bm
bk=at
goto bc
}
bn=at
bo=bl
goto a7
bd:bq=0
goto ba
a8:bp=1
goto a9
a2:bt=65536
goto a3
o:aa=1
goto k
aT:dq= *_i32(a,uint32(b)+24)
if base.B2i32(dq&-1024==56320)==0{aa=ba
goto k
}
dr= *_i32(a,uint32(b)+24)
Fn14613(m,l0,558,dr,0)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
*_i32(a,uint32(b)+24)=65533
goto o
aU:dm= *_i32(a,uint32(l0)+uint32(_consts[168]))
Fn14469(m,bu,dm)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
do= *_i32(a,uint32(b)+24)
Fn14613(m,l0,560,do,0)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
*_i32(a,uint32(b)+24)=65533
goto o
e:Fn14613(m,l0,560,au,0)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk= *_i32(a,uint32(l0)+uint32(_consts[168]))
Fn14469(m,38,dk)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
goto o
p:bO= *_i32(a,uint32(B)+124)
dg= *_i32(a,uint32(bO))
dh= *_i32(a,uint32(dg)+8)
m.T0[dh].(func(*base.Module,int32,int32))(m,bO,o)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
goto e
K:if o==0{goto e
}
goto p
aZ: *_i32(a,uint32(b)+24)=65533
db= *_i32(a,uint32(b)+28)
Fn14613(m,l0,559,au,db)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
goto a0
h:if o==0{goto K
}
if t==0{goto K
}
if t-1<0{goto p
}
ay=t
be:c8=int32(*_i8(a,uint32(o-1+ay)))
c9= *_i32(a,uint32(l0)+uint32(_consts[168]))
Fn14469(m,c8,c9)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
bM=ay-1
if bM!=0{ay=bM
goto be
}
goto p
L:o=g
t=e+1
goto h
I:c6= *_i32(a,uint32(l0)+uint32(_consts[168]))
Fn14469(m,59,c6)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
o=aw
t=bJ
goto h
H: *_i32(a,uint32(b))=b+28
c1=Fn37960(m,av+1,9106399,b)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
aw=av
bJ=bI
bK=c1
goto aY
bf:bH=e+1
if f!=59{o=g
t=bH
goto h
}
c0=0
*_u8(a,uint32(bC+1))=uint8(c0)
av=g
bI=bH
goto H
bg:if 127<uint32(f){goto L
}
cZ=int32(*_u8(a,uint32(f<<2)+uint32(_consts[170])))
if cZ&1!=0{C=g
r=0
D=s
E=Z
goto f
}
goto bf
bh:bE=1
Z=e+bE
if e==bE{goto bi
}
bj:if r==0{goto bg
}
if 127<uint32(f){goto L
}
cW=int32(*_u8(a,uint32(f<<2)+uint32(_consts[170])))
if cW&128!=0{C=g
r=1
D=s
E=Z
goto f
}
j=g
l=e+1
goto g
aW:j=F
l=e
goto g
aX:j=F
l=e
goto g
G:bC=e+g
*_u8(a,uint32(bC))=uint8(f)
if e!=0{goto bh
}
bD=1
if f==35{e=e+bD
F=g
Y=s
goto aV
}
j=g
l=bD
goto g
bi:bF=1
if f==120{C=g
r=bF
D=s
E=Z
goto f
}
if base.B2i32(u==0)&base.B2i32(f==88)!=0{C=g
r=bF
D=s
E=Z
goto f
}
goto bj
aa:G= *_i32(a,uint32(b)+24)
if G&-32==128{goto bk
}
dD= *_i32(a,uint32(c)+84)
Fn14613(m,l0,653,dD+i,G)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if aN!=0{goto b
}
Fn14717(m,c,59)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
goto b
bk:if G&-32==128{goto bl
}
ab=G
bm:if d!=59{goto bn
}
bo:dA= *_i32(a,uint32(b)+24)
Fn14613(m,l0,585,dA,base.B2i32(ab==0))
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
*_i32(a,uint32(c)+92)=i
if ab==0{goto b
}
Fn14717(m,c,ab)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
goto b
bl:dx= *_i32(a,uint32(G<<2)+uint32(_consts[172]))
ab=dx
goto bm
bn:dy= *_i32(a,uint32(c)+84)
Fn14613(m,l0,607,dy+i,d)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
goto bo
z:dI= *_i32(a,uint32(l0)+204)
H=base.B2i32(dI==0)
goto ab
ac:bS=aA
goto ad
ae:bT=131072
if H!=0{goto bp
}
bU=bT
bq:if ac!=0{goto br
}
bV=bU
bs:af=bV
goto l
bp:bU=262144
goto bq
br:bV=bT
goto bs
af:bW= *_i32(a,uint32(az)+32)
if bS&H==0{goto bt
}
if bW&393216==262144{af=262144
goto l
}
bt:aB=0
I=aB
n=aB
ad=24027152
J=aB
bu:if int32(1)<<(uint(I)%32)&659455!=0{goto bv
}
bX=0
bw:if bX!=0{K=n
L=J
goto q
}
if bR&base.B2i32(uint32(I-17)<4294967285)!=0{K=n
L=J
goto q
}
dJ= *_i32(a,uint32(ad+4))
if dJ&bW==0{K=n
L=J
goto q
}
ae= *_i32(a,uint32(ad))
dK=base.B2i32(uint32(n-1)<uint32(ae))
if uint32(n-1)<uint32(ae){goto bx
}
bY=I
by:if uint32(n-1)<uint32(ae){goto bz
}
bZ=ae
bA:K=bZ
L=bY
q:b0=I+1
if b0!=19{I=b0
n=K
ad=ad+28
J=L
goto bu
}
if K==0{goto bB
}
dL= *_i32(a,uint32(L*28)+uint32(_consts[171]))
b1=dL
goto ag
bv:bX=H
goto bw
bx:bY=J
goto by
bz:bZ=n
goto bA
bB:af=0
goto l
aG: *_i32(a,uint32(c)+4)=aG
dP= *_i32(a,uint32(l0)+uint32(_consts[168]))
dQ= *_i32(a,uint32(dP)+292)
*_i32(a,uint32(c))=dQ
dR= *_i32(a,uint32(c)+84)
Fn14613(m,l0,608,dR+i,d)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
goto aH
aI: *_i32(a,uint32(c)+92)=i
aC= *_i32(a,uint32(b)+24)
if l1!=2{aD=aC
goto M
}
if aC!=160{aD=aC
goto M
}
b2=32
*_i32(a,uint32(b)+24)=b2
aD=b2
M:Fn14717(m,c,aD)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
dU= *_i32(a,uint32(b)+24)
if dU!=38{goto D
}
dV= *_i32(a,uint32(l0)+348)
if dV!=0{goto D
}
Fn14717(m,c,97)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
Fn14717(m,c,109)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
Fn14717(m,c,112)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
goto C
goto C
}
func Fn14779(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var R,bG,bH,bI,c,ax,bJ,bK,b,bL,ay,S,az,T,aA,aB int32
var bM,C,bN,bO,w,k,aC,aD,bP,U,aE,bQ,bR,u,bS,aF int32
var f,aG,l,V,aH,aI,W,aJ,r,h,aK,aL,bT,D,x,X int32
var aM,aN,Y,E,Z,aO,aa,aP,aQ,ab,F,aR,aS,d,bU,bV int32
var bW,aT,y,aU,e,s,g,aV,aW,aX,aY,ac,G,aZ,ad,a0 int32
var a1,ae,H,a2,af,a3,ag,ah,I,a4,ai,a5,a6,a7,i,j int32
var n,v,bX,aj,J,K,ak,a8,al,a9,ba,am,L,N,an,bb int32
var bc,bd,ao,O,ap,be,aq,bf,bg,ar,o,t,bY,bZ,bh,b0 int32
var b1,b2,P,p,b3,b4,b5,bi,b6,b7,b8,Q,b9,ca,cb,cc int32
var bj,cd,ce,bk,cf,bl,cg,ch,bm,ci,cj,bn,ck,bo,cl,cm int32
var bp,cn,co,cp,cq,bq,cr,cs,ct,cu,cv,br,cw,cx,cy,cz int32
var cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP int32
var cQ,cR,cS,cT,cU,cV,cW,cX,cY,bs,cZ,c0,bt,c1,c2,c3 int32
var c4,bu,bv,bw,c5,as,c6,bx,c7,c8,by,c9,da,db,dc,dd int32
var de,q,df,dg,dh,bz,di,dj,dk,z,at,au,dl,bA,dm,A int32
var dn,do,av,aw,dp,bB,dq,B,dr,ds,bC,bD,dt,du,dv,dw int32
var dx,dy,dz,bE,dA,dB,dC,dD,dE,dF,dG,dH,bF,dI,dJ,dK int32
var dL float64
_=c5
R=0
bG=m.G0
bH=m.G4
if bG-bH<65536{goto y
}
bI=m.G0
c=bI-176
m.G0=c
*_i32(a,uint32(c)+172)=l6
ax= *_i32(a,uint32(l0)+uint32(_consts[173]))
bJ= *_i32(a,uint32(ax))
bK= *_i32(a,uint32(bJ))
b=m.T0[bK].(func(*base.Module,int32,int32)int32)(m,ax,84)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
ay=0
*_i32(a,uint32(b)+28)=ay
*_i32(a,uint32(b)+20)=l5
*_i32(a,uint32(b)+16)=l4
*_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=l0
S= *_i32(a,uint32(l0)+uint32(_consts[174]))
if S==ay{goto e
}
az= *_i32(a,uint32(S))
if az==0{goto e
}
T=S+4
aA=az
z:if l2!=aA{goto A
}
*_i32(a,uint32(b)+28)=1
e:bM= *_i32(a,uint32(c)+172)
*_i32(a,uint32(c)+168)=bM
C=Fn14768(m,l2)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*_i32(a,uint32(b)+32)=0
bO= *_i32(a,uint32(c)+168)
w=C
k=R
m:aC=int32(*_u8(a,uint32(w)))
if aC!=0{goto B
}
U=0
if k==U{P=U
goto f
}
aE= *_i32(a,uint32(l0)+uint32(_consts[173]))
bQ= *_i32(a,uint32(aE))
bR= *_i32(a,uint32(bQ))
u=m.T0[bR].(func(*base.Module,int32,int32)int32)(m,aE,k*48)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if u!=0{goto C
}
*_i32(a,uint32(b)+32)= -1
P=U
f: *_i32(a,uint32(b)+36)=P
p=0
D:b3= *_i32(a,uint32(p)+uint32(_consts[175]))
if b3==l2{goto E
}
b4= *_i32(a,uint32(p)+uint32(_consts[176]))
if b4==l2{goto F
}
b5= *_i32(a,uint32(p)+uint32(_consts[177]))
if b5==l2{goto G
}
bi=p+24
if bi!=2328{p=bi
goto D
}
Q=9317212
g: *_i32(a,uint32(b)+40)=Q
b9=Fn14768(m,l2)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
*_i32(a,uint32(b)+44)=b9
cb=Fn14774(m,l2)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(b)+48)=cb
bj= *_i32(a,uint32(l0)+uint32(_consts[173]))
cd= *_i32(a,uint32(bj))
ce= *_i32(a,uint32(cd))
bk=m.T0[ce].(func(*base.Module,int32,int32)int32)(m,bj,2048)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i32(a,uint32(b)+52)=bk
bl= *_i32(a,uint32(c)+172)
*_i32(a,uint32(c)+168)=bl
cg= *_i32(a,uint32(b)+44)
Fn14449(m,bk,cg,bl)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
bm= *_i32(a,uint32(l0)+uint32(_consts[173]))
ci= *_i32(a,uint32(bm))
cj= *_i32(a,uint32(ci))
bn=m.T0[cj].(func(*base.Module,int32,int32)int32)(m,bm,2048)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i32(a,uint32(b)+56)=bn
bo= *_i32(a,uint32(c)+172)
*_i32(a,uint32(c)+168)=bo
cl= *_i32(a,uint32(b)+48)
Fn14449(m,bn,cl,bo)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
bp= *_i32(a,uint32(l0)+uint32(_consts[173]))
cn= *_i32(a,uint32(bp))
co= *_i32(a,uint32(cn))
cp=m.T0[co].(func(*base.Module,int32,int32)int32)(m,bp,2048)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*_i32(a,uint32(b)+60)=cp
bq= *_i32(a,uint32(l0)+uint32(_consts[173]))
cr= *_i32(a,uint32(bq))
cs= *_i32(a,uint32(cr))
ct=m.T0[cs].(func(*base.Module,int32,int32)int32)(m,bq,2048)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
*_i32(a,uint32(b)+64)=ct
cv= *_i32(a,uint32(l0)+148)
if cv==0{goto n
}
br= *_i32(a,uint32(l0)+152)
if br==0{goto n
}
cw= *_i32(a,uint32(b)+60)
*_i32(a,uint32(c)+152)=l4
*_i32(a,uint32(c)+148)=l3
*_i32(a,uint32(c)+144)=br
Fn14450(m,cw,2048,9614464,c+144)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy= *_i32(a,uint32(b)+64)
cz= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(c)+136)=l4
*_i32(a,uint32(c)+132)=l3
*_i32(a,uint32(c)+128)=cz
Fn14450(m,cy,2048,9614464,c+128)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
o:cV=Fn14768(m,l5)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
*_i32(a,uint32(b)+68)=cV
cX=Fn14774(m,l5)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
*_i32(a,uint32(b)+72)=cX
bs= *_i32(a,uint32(l0)+uint32(_consts[173]))
cZ= *_i32(a,uint32(bs))
c0= *_i32(a,uint32(cZ))
bt=m.T0[c0].(func(*base.Module,int32,int32)int32)(m,bs,2048)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
*_i32(a,uint32(b)+76)=bt
c2= *_i32(a,uint32(b)+60)
c3= *_i32(a,uint32(b)+68)
c4= *_i32(a,uint32(b)+52)
*_i32(a,uint32(c)+56)=c4
*_i32(a,uint32(c)+52)=c3
*_i32(a,uint32(c)+48)=c2
bu=8605567
if 0<l4{goto H
}
bv=bu
I:if l3<=0{goto J
}
bw=bv
K:c5=base.B2i32(356<uint32(l5))
if 356<uint32(l5){goto L
}
as=bw
M:Fn14450(m,bt,2048,as,c+48)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
bx= *_i32(a,uint32(l0)+uint32(_consts[173]))
c7= *_i32(a,uint32(bx))
c8= *_i32(a,uint32(c7))
by=m.T0[c8].(func(*base.Module,int32,int32)int32)(m,bx,2048)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
*_i32(a,uint32(b)+80)=by
da= *_i32(a,uint32(b)+64)
db= *_i32(a,uint32(b)+72)
dc= *_i32(a,uint32(b)+56)
*_i32(a,uint32(c)+40)=dc
*_i32(a,uint32(c)+36)=db
*_i32(a,uint32(c)+32)=da
Fn14450(m,by,2048,as,c+32)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if 356<uint32(l5){goto h
}
de= *_i32(a,uint32(l0)+292)
if de!=1{goto h
}
q=0
N:df= *_i32(a,uint32(q)+uint32(_consts[175]))
if df==l2{goto O
}
dg= *_i32(a,uint32(q)+uint32(_consts[176]))
if dg==l2{goto P
}
dh= *_i32(a,uint32(q)+uint32(_consts[177]))
if dh==l2{goto Q
}
bz=q+24
if bz!=2328{q=bz
goto N
}
z=9317212
i:at= *_i32(a,uint32(b)+76)
au=0
if at==au{A=au
goto p
}
dl=int32(*_u8(a,uint32(at)))
if dl==0{A=au
goto p
}
bA=1
dm=Fn37997(m,at+bA)
a=m.M
A=dm+bA
p:if uint32(A)<=2047{goto R
}
S:av= *_i32(a,uint32(b)+80)
aw=0
if av==aw{B=aw
goto q
}
dp=int32(*_u8(a,uint32(av)))
if dp==0{B=aw
goto q
}
bB=1
dq=Fn37997(m,av+bB)
a=m.M
B=dq+bB
q:if 2047<uint32(B){goto h
}
dr= *_i32(a,uint32(b)+80)
*_i32(a,uint32(c))=z
Fn14450(m,B+dr,2048-B,9522060,c)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
h: *_i32(a,uint32(b)+24)=1
bC= *_i32(a,uint32(b)+20)
if 356<uint32(bC){goto j
}
bD= *_i32(a,uint32(l0)+uint32(_consts[178]))
if bD!=0{goto T
}
U:dz= *_i32(a,uint32(l0)+uint32(_consts[179]))
if dz==0{goto j
}
bE= *_i32(a,uint32(c)+172)
*_i32(a,uint32(c)+168)=bE
dA= *_i32(a,uint32(b)+24)
dB= *_i32(a,uint32(b)+20)
dC= *_i32(a,uint32(b)+12)
dD= *_i32(a,uint32(b)+16)
dE= *_i32(a,uint32(b)+40)
dF= *_i32(a,uint32(l0)+uint32(_consts[179]))
dG=m.T0[dF].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,dB,dC,dD,dE,bE)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
*_i32(a,uint32(b)+24)=dA&dG
j:bF= *_i32(a,uint32(l0)+uint32(_consts[180]))
if bF!=0{goto V
}
W:m.G0=c+176
return b
y:base.Wasm_trap_unreachable()
for{}
a:return 0
A:aB= *_i32(a,uint32(T))
if aB!=0{T=T+4
aA=aB
goto z
}
goto e
B:aD=w+1
if aC!=37{w=aD
goto m
}
bP=int32(*_u8(a,uint32(aD)))
w=w+2
k=k+base.B2i32(bP!=37)
goto m
C:aF=k&7
if 8<=uint32(k){goto X
}
aH=R
Y:aI=aF
W=u+aH*48
Z: *_i32(a,uint32(W))=20
aJ=aI-1
if aJ!=0{aI=aJ
W=W+48
goto Z
}
aa:r=C
h=bO
aK= -1
k:aL=int32(*_u8(a,uint32(r)))
if aL!=37{goto ab
}
D=int32(*_u8(a,uint32(r)+1))
x=r+2
if D==37{r=x
goto k
}
if D==42{goto l
}
if uint32((D-48)&255)<=9{goto ac
}
Y=D
E=x
ad:if Y&255!=46{ab=Y
F=E
goto r
}
Z=int32(*_u8(a,uint32(E)))
if Z==42{goto l
}
aO=E+1
if 9<uint32((Z-48)&255){ab=Z
F=aO
goto r
}
aa=aO
ae:aP=aa+1
aQ=int32(*_u8(a,uint32(aa)))
if uint32((aQ-48)&255)<10{aa=aP
goto ae
}
ab=aQ
F=aP
r:aR=1
aS=aK+aR
d=u+aS*48
*_i32(a,uint32(d))=aR
switch ab&255-69{case 0,1,2,32,33,34:goto af
default:case 19,30,42,48,51:goto ag
case 31,36:goto ah
case 46:goto ai
}
*_i32(a,uint32(d))=20
*_i32(a,uint32(b)+32)= -1
y=h
d:aU=x+(-2-C)
*_i32(a,uint32(d)+4)=aU
e=F-x+2
*_i32(a,uint32(d)+8)=e
if 20<e{goto l
}
s=d+12
g=C+aU
if(s^g)&3!=0{goto aj
}
aV=0
aW=base.B2i32(e!=aV)
if g&3==aV{goto ak
}
if e==0{goto al
}
aX=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(s))=uint8(aX)
if aX==0{goto am
}
aY=1
ac=d+13
G=e-aY
aZ=0
ad=g+aY
if ad&3==aZ{goto s
}
if G==0{goto s
}
a0=int32(*_u8(a,uint32(ad)))
*_u8(a,uint32(ac))=uint8(a0)
if a0==0{o=G
t=ac
goto b
}
a1=2
ae=d+14
H=e-a1
a2=0
af=g+a1
if af&3==a2{goto t
}
if H==0{goto t
}
a3=int32(*_u8(a,uint32(af)))
*_u8(a,uint32(ae))=uint8(a3)
if a3==0{o=H
t=ae
goto b
}
ag=3
ah=d+15
I=e-ag
a4=0
ai=g+ag
if ai&ag==a4{goto u
}
if I==0{goto u
}
a5=int32(*_u8(a,uint32(ai)))
*_u8(a,uint32(ah))=uint8(a5)
if a5==0{o=I
t=ah
goto b
}
a6=4
a7=e-a6
i=a7
j=d+16
n=g+a6
v=base.B2i32(a7!=0)
c:if v==0{ar=j
goto v
}
bX=int32(*_u8(a,uint32(n)))
if bX==0{goto an
}
if uint32(i)<4{L=i
N=j
an=n
goto w
}
aj=i
J=j
K=n
ao:ak= *_i32(a,uint32(K))
a8= -2139062144
if(16843008-ak|ak)&a8!=a8{bb=aj
bc=J
bd=K
goto ap
}
*_i32(a,uint32(J))=ak
al=4
a9=J+al
ba=K+al
am=aj-al
if 3<uint32(am){aj=am
J=a9
K=ba
goto ao
}
L=am
N=a9
an=ba
w:if L==0{ar=N
goto v
}
bb=L
bc=N
bd=an
ap:ao=bb
O=bc
ap=bd
aq:be=int32(*_u8(a,uint32(ap)))
*_u8(a,uint32(O))=uint8(be)
if be==0{goto ar
}
aq=1
bf=O+aq
bg=ao-aq
if bg!=0{ao=bg
O=bf
ap=ap+aq
goto aq
}
ar=bf
v:o=0
t=ar
b:if o!=0{goto as
}
at:bY=0
*_u8(a,uint32(s+e))=uint8(bY)
bZ= *_i32(a,uint32(d))
if bZ!=20{r=F
h=y
aK=aS
goto k
}
l: *_i32(a,uint32(b)+32)= -1
au:bh= *_i32(a,uint32(l0)+uint32(_consts[173]))
b0= *_i32(a,uint32(bh))
b1= *_i32(a,uint32(b0)+8)
m.T0[b1].(func(*base.Module,int32,int32))(m,bh,u)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
P=0
goto f
X:f=u
aG=R
av:l=20
*_i32(a,uint32(f))=l
*_i32(a,uint32(f+336))=l
*_i32(a,uint32(f+288))=l
*_i32(a,uint32(f+240))=l
*_i32(a,uint32(f+192))=l
*_i32(a,uint32(f+144))=l
*_i32(a,uint32(f+96))=l
*_i32(a,uint32(f+48))=l
V=aG+8
if k&2147483640!=V{f=f+384
aG=V
goto av
}
if aF==0{goto aa
}
aH=V
goto Y
ab:if aL!=0{r=r+1
goto k
}
bT= *_i32(a,uint32(b)+32)
if bT<0{goto au
}
*_i32(a,uint32(b)+32)=k
P=u
goto f
ac:X=x
aw:aM=X+1
aN=int32(*_u8(a,uint32(X)))
if uint32((aN-48)&255)<10{X=aM
goto aw
}
Y=aN
E=aM
goto ad
af: *_i32(a,uint32(d))=3
aT=(h+7)& -8
dL= *_f64(a,uint32(aT))
*_f64(a,uint32(d)+40)=dL
y=aT+8
goto d
ai: *_i32(a,uint32(d))=2
bW= *_i32(a,uint32(h))
*_i32(a,uint32(d)+40)=bW
y=h+4
goto d
ah: *_i32(a,uint32(d))=0
bV= *_i32(a,uint32(h))
*_i32(a,uint32(d)+40)=bV
y=h+4
goto d
ag:bU= *_i32(a,uint32(h))
*_i32(a,uint32(d)+40)=bU
y=h+4
goto d
aj:L=e
N=s
an=g
goto w
ak:i=e
j=s
n=g
v=aW
goto c
al:i=e
j=s
n=g
v=aW
goto c
am:o=e
t=s
goto b
s:i=G
j=ac
n=ad
v=base.B2i32(G!=aZ)
goto c
t:i=H
j=ae
n=af
v=base.B2i32(H!=a2)
goto c
u:i=I
j=ah
n=ai
v=base.B2i32(I!=a4)
goto c
an:o=i
t=j
goto b
ar:o=ao
t=O
goto b
as:base.MemoryFill(m,t,int32(0),o)
goto at
E:b8= *_i32(a,uint32(p)+uint32(_consts[181]))
Q=b8
goto g
F:b7= *_i32(a,uint32(p)+uint32(_consts[182]))
Q=b7
goto g
G:b6= *_i32(a,uint32(p)+uint32(_consts[183]))
Q=b6
goto g
n:cB= *_i32(a,uint32(l0)+368)
if cB==0{goto x
}
cC= *_i32(a,uint32(l0)+152)
if cC==0{goto x
}
cD= *_i32(a,uint32(b)+60)
cE=Fn14768(m,502)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(c)+120)=l4
*_i32(a,uint32(c)+116)=l3
*_i32(a,uint32(c)+112)=cG
Fn14450(m,cD,2048,cE,c+112)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI= *_i32(a,uint32(b)+64)
cJ=Fn14774(m,502)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
cL= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(c)+104)=l4
*_i32(a,uint32(c)+100)=l3
*_i32(a,uint32(c)+96)=cL
Fn14450(m,cI,2048,cJ,c+96)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto o
x:cN= *_i32(a,uint32(b)+60)
cO=Fn14768(m,501)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
*_i32(a,uint32(c)+84)=l4
*_i32(a,uint32(c)+80)=l3
Fn14450(m,cN,2048,cO,c+80)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR= *_i32(a,uint32(b)+64)
cS=Fn14774(m,501)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
*_i32(a,uint32(c)+68)=l4
*_i32(a,uint32(c)+64)=l3
Fn14450(m,cR,2048,cS,c- -64)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
goto o
H:bv=8606163
goto I
J:bw=bu
goto K
L:as=8605460
goto M
O:dk= *_i32(a,uint32(q)+uint32(_consts[181]))
z=dk
goto i
P:dj= *_i32(a,uint32(q)+uint32(_consts[182]))
z=dj
goto i
Q:di= *_i32(a,uint32(q)+uint32(_consts[183]))
z=di
goto i
R:dn= *_i32(a,uint32(b)+76)
*_i32(a,uint32(c)+16)=z
Fn14450(m,A+dn,2048-A,9522060,c+16)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto S
T:dt= *_i32(a,uint32(b)+12)
du= *_i32(a,uint32(b)+16)
dv= *_i32(a,uint32(b)+80)
dw=m.T0[bD].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,bC,dt,du,dv)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
*_i32(a,uint32(b)+24)=dw&1
dy= *_i32(a,uint32(b)+20)
if 356<uint32(dy){goto j
}
goto U
V:dI= *_i32(a,uint32(b)+24)
dJ=m.T0[bF].(func(*base.Module,int32)int32)(m,b)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
*_i32(a,uint32(b)+24)=dI&dJ
goto W
}
func Fn14801(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,a5,b,c,B,a6,cV,C,a7,a8,a9,ba,j,D,E,q int32
var cW,F,G,bb,cX,H,bc,bd,be,bf,bg,I,J,K,L,N int32
var bh,bi,O,r,cY,bj,P,cZ,Q,bk,bl,bm,bn,R,bo,c0 int32
var bp,bq,c1,S,br,T,bs,bt,bu,U,bv,bw,bx,by,c2,V int32
var bz,bA,k,W,X,s,c3,Y,Z,bB,c4,aa,bC,bD,bE,ab int32
var ac,ad,ae,af,bF,bG,ag,t,c5,u,ah,c6,ai,bH,bI,bJ int32
var bK,bL,bM,bN,bO,aj,c7,bP,c8,ak,bQ,al,bR,bS,bT,bU int32
var bV,bW,bX,c9,am,bY,bZ,l,an,ao,v,da,ap,aq,b0,db int32
var ar,b1,b2,b3,as,at,au,av,aw,b4,b5,ax,w,dc,x,ay int32
var dd,az,b6,b7,b8,b9,ca,cb,cc,aA,de,cd,df,aB,ce,aC int32
var cf,cg,ch,ci,cj,ck,n,cl,aD,cm,cn,co,cp,o,dg,aE int32
var dh,aF,aG,cq,aH,cr,cs,ct,cu,cv,di,aI,aJ,aK,cw,p int32
var aL,aM,y,dj,cx,dk,z,aN,dl,aO,cy,cz,dm,aP,cA,cB int32
var cC,aQ,aR,aS,aT,aU,cD,cE,A,i,dn,h,aV,do,aW,aX int32
var dp,aY,cF,cG,cH,cI,cJ,cK,dq,cL,dr,aZ,ds,a0,cM,a1 int32
var cN,cO,cP,cQ,cR,a2,d,f,g,cS,cT,cU,a3,a4 int32
e=0
if uint32(l1)<8{a4=e
goto b
}
a5=4
b=l4+a5
c=l0+l1-a5
B=int32(*_u8(a,uint32(l4)))
if base.B2i32(uint32(int32(uint32(B*l3)>>3)+8)<=uint32(l1))&base.B2i32(uint32(B)<12)==0{goto c
}
switch B-8{case 0,1,2:goto d
case 3:goto e
default:}
n=base.I32_rem_s(l3,int32(3))
if n<=0{goto f
}
cl=0
if n!=1{goto g
}
ct=l3
cu=cl
cv=e
h:di=int32(*_u8(a,uint32(ct+l2-1)))
aI= *_i32(a,uint32(b+di<<2))
aJ=int32(uint32(cu)>>(uint(aI)%32))|aI&-256
aK=aI+cv
i:cw=aK&255
*_i32(a,uint32(l0))=int32(uint32(aJ)>>(uint(32-cw)%32))
p=l3-n
aL=aJ
aM=aK&7
y=l0+int32(uint32(cw)>>3)
j:dj=base.I32_rem_s(p,int32(6))
if dj!=0{goto k
}
aQ=y
aR=p
aS=aL
aT=aM
l:if aR<=0{d=aQ
f=aS
g=aT
goto a
}
aU=aQ
cD=aS
cE=aT
A=aR-6
m:i=l2+A
dn=int32(*_u8(a,uint32(i+5)))
h=2
aV= *_i32(a,uint32(b+dn<<(uint(h)%32)))
do=int32(*_u8(a,uint32(i+4)))
aW= *_i32(a,uint32(b+do<<(uint(h)%32)))
aX=3
dp=int32(*_u8(a,uint32(i+aX)))
aY= *_i32(a,uint32(b+dp<<(uint(h)%32)))
cF=int32(uint32(int32(uint32(int32(uint32(cD)>>(uint(aV)%32))|aV)>>(uint(aW)%32))|aW)>>(uint(aY)%32))|aY
cG=32
cH=aY+(aW+(cE+aV))
cI=255
cJ=cH&cI
*_i32(a,uint32(aU))=int32(uint32(cF)>>(uint(cG-cJ)%32))
cK=aU+int32(uint32(cJ)>>(uint(aX)%32))
dq=int32(*_u8(a,uint32(i+h)))
cL= *_i32(a,uint32(b+dq<<(uint(h)%32)))
dr=int32(*_u8(a,uint32(i+1)))
aZ= *_i32(a,uint32(b+dr<<(uint(h)%32)))
ds=int32(*_u8(a,uint32(i)))
a0= *_i32(a,uint32(b+ds<<(uint(h)%32)))
cM=a0+(aZ+cL)
a1=int32(uint32(int32(uint32(cL)>>(uint(aZ)%32))|aZ)>>(uint(a0)%32))|int32(uint32(cF)>>(uint(cM)%32))|a0
cN=7
cO=cM+cH&cN
cP=cO&cI
*_i32(a,uint32(cK))=int32(uint32(a1)>>(uint(cG-cP)%32))
cQ=cO&cN
cR=cK+int32(uint32(cP)>>(uint(aX)%32))
a2=6
if uint32(a2)<uint32(A+a2){aU=cR
cD=a1
cE=cQ
A=A-a2
goto m
}
d=cR
f=a1
g=cQ
a:cS=g-2147483647
cT=cS&15
*_i32(a,uint32(d))=int32(uint32(int32(uint32(f)>>1)|-2147483648)>>(uint(32-cT)%32))
cU=d+int32(uint32(cT)>>3)
if uint32(c)<uint32(cU){goto n
}
a3=cU
o:if uint32(c)<=uint32(a3){a4=e
goto b
}
a4=base.B2i32(cS&7!=0)-l0+a3
b:return a4
c:if l3&-2147483647!=1{goto p
}
a6=l3-1
cV=int32(*_u8(a,uint32(l2+a6)))
C= *_i32(a,uint32(b+cV<<2))
a7=C& -256
a8=C&255
*_i32(a,uint32(l0))=int32(uint32(a7)>>(uint(32-a8)%32))
a9=l0+int32(uint32(a8)>>3)
if uint32(c)<uint32(a9){goto q
}
ba=a9
r:j=a6
D=a7
E=C&7
q=ba
s:if j&3!=0{goto t
}
I=q
J=j
K=D
L=E
u:if J<=0{d=I
f=K
g=L
goto a
}
N=I
bh=K
bi=L
O=J+4
v:r=l2+O
cY=int32(*_u8(a,uint32(r-5)))
bj=2
P= *_i32(a,uint32(b+cY<<(uint(bj)%32)))
cZ=int32(*_u8(a,uint32(r-6)))
Q= *_i32(a,uint32(b+cZ<<(uint(bj)%32)))
bk=int32(uint32(int32(uint32(bh)>>(uint(P)%32))|P)>>(uint(Q)%32))|Q&-256
bl=Q+(bi+P)
bm=bl&255
*_i32(a,uint32(N))=int32(uint32(bk)>>(uint(32-bm)%32))
bn=N+int32(uint32(bm)>>3)
if uint32(c)<uint32(bn){goto w
}
R=bn
x:bo=7
c0=int32(*_u8(a,uint32(r-bo)))
bp=2
bq= *_i32(a,uint32(b+c0<<(uint(bp)%32)))
c1=int32(*_u8(a,uint32(r-8)))
S= *_i32(a,uint32(b+c1<<(uint(bp)%32)))
br=S+bq
T=int32(uint32(bq)>>(uint(S)%32))|S&-256|int32(uint32(bk)>>(uint(br)%32))
bs=br+bl&bo
bt=bs&255
*_i32(a,uint32(R))=int32(uint32(T)>>(uint(32-bt)%32))
bu=R+int32(uint32(bt)>>3)
if uint32(c)<uint32(bu){goto y
}
U=bu
z:bv=bs&7
bw=4
bx=O-bw
if uint32(bw)<uint32(bx){N=U
bh=T
bi=bv
O=bx
goto v
}
d=U
f=T
g=bv
goto a
p:j=l3
D=0
E=e
q=l0
goto s
q:ba=c
goto r
t:cW=int32(*_u8(a,uint32(l2+j-1)))
F=2
G= *_i32(a,uint32(b+cW<<(uint(F)%32)))
bb=j-F
cX=int32(*_u8(a,uint32(l2+bb)))
H= *_i32(a,uint32(b+cX<<(uint(F)%32)))
bc=int32(uint32(int32(uint32(D)>>(uint(G)%32))|G)>>(uint(H)%32))|H&-256
bd=H+(E+G)
be=bd&255
*_i32(a,uint32(q))=int32(uint32(bc)>>(uint(32-be)%32))
bf=q+int32(uint32(be)>>3)
if uint32(c)<uint32(bf){goto A
}
bg=bf
B:I=bg
J=bb
K=bc
L=bd&7
goto u
A:bg=c
goto B
w:R=c
goto x
y:U=c
goto z
d:if l3&-2147483647!=1{goto C
}
bX=l3-1
c9=int32(*_u8(a,uint32(l2+bX)))
am= *_i32(a,uint32(b+c9<<2))
bY=am& -256
bZ=am&255
*_i32(a,uint32(l0))=int32(uint32(bY)>>(uint(32-bZ)%32))
l=bX
an=bY
ao=am&7
v=l0+int32(uint32(bZ)>>3)
D:if l&3!=0{goto E
}
as=v
at=l
au=an
av=ao
F:if at<=0{d=as
f=au
g=av
goto a
}
aw=as
b4=au
b5=av
ax=at+4
G:w=l2+ax
dc=int32(*_u8(a,uint32(w-5)))
x=2
ay= *_i32(a,uint32(b+dc<<(uint(x)%32)))
dd=int32(*_u8(a,uint32(w-6)))
az= *_i32(a,uint32(b+dd<<(uint(x)%32)))
b6=int32(uint32(int32(uint32(b4)>>(uint(ay)%32))|ay)>>(uint(az)%32))|az
b7=32
b8=az+(b5+ay)
b9=255
ca=b8&b9
*_i32(a,uint32(aw))=int32(uint32(b6)>>(uint(b7-ca)%32))
cb=3
cc=aw+int32(uint32(ca)>>(uint(cb)%32))
aA=7
de=int32(*_u8(a,uint32(w-aA)))
cd= *_i32(a,uint32(b+de<<(uint(x)%32)))
df=int32(*_u8(a,uint32(w-8)))
aB= *_i32(a,uint32(b+df<<(uint(x)%32)))
ce=aB+cd
aC=int32(uint32(cd)>>(uint(aB)%32))|int32(uint32(b6)>>(uint(ce)%32))|aB
cf=ce+b8&aA
cg=cf&b9
*_i32(a,uint32(cc))=int32(uint32(aC)>>(uint(b7-cg)%32))
ch=cf&aA
ci=cc+int32(uint32(cg)>>(uint(cb)%32))
cj=4
ck=ax-cj
if uint32(cj)<uint32(ck){aw=ci
b4=aC
b5=ch
ax=ck
goto G
}
d=ci
f=aC
g=ch
goto a
e:if l3&-2147483647!=1{goto H
}
by=l3-1
c2=int32(*_u8(a,uint32(l2+by)))
V= *_i32(a,uint32(b+c2<<2))
bz=V& -256
bA=V&255
*_i32(a,uint32(l0))=int32(uint32(bz)>>(uint(32-bA)%32))
k=by
W=bz
X=V&7
s=l0+int32(uint32(bA)>>3)
I:if k&3!=0{goto J
}
ab=s
ac=k
ad=W
ae=X
K:if ac<=0{d=ab
f=ad
g=ae
goto a
}
af=ab
bF=ad
bG=ae
ag=ac+4
L:t=l2+ag
c5=int32(*_u8(a,uint32(t-5)))
u=2
ah= *_i32(a,uint32(b+c5<<(uint(u)%32)))
c6=int32(*_u8(a,uint32(t-6)))
ai= *_i32(a,uint32(b+c6<<(uint(u)%32)))
bH= -256
bI=int32(uint32(int32(uint32(bF)>>(uint(ah)%32))|ah)>>(uint(ai)%32))|ai&bH
bJ=32
bK=ai+(bG+ah)
bL=255
bM=bK&bL
*_i32(a,uint32(af))=int32(uint32(bI)>>(uint(bJ-bM)%32))
bN=3
bO=af+int32(uint32(bM)>>(uint(bN)%32))
aj=7
c7=int32(*_u8(a,uint32(t-aj)))
bP= *_i32(a,uint32(b+c7<<(uint(u)%32)))
c8=int32(*_u8(a,uint32(t-8)))
ak= *_i32(a,uint32(b+c8<<(uint(u)%32)))
bQ=ak+bP
al=int32(uint32(bP)>>(uint(ak)%32))|ak&bH|int32(uint32(bI)>>(uint(bQ)%32))
bR=bQ+bK&aj
bS=bR&bL
*_i32(a,uint32(bO))=int32(uint32(al)>>(uint(bJ-bS)%32))
bT=bR&aj
bU=bO+int32(uint32(bS)>>(uint(bN)%32))
bV=4
bW=ag-bV
if uint32(bV)<uint32(bW){af=bU
bF=al
bG=bT
ag=bW
goto L
}
d=bU
f=al
g=bT
goto a
H:k=l3
W=0
X=e
s=l0
goto I
J:c3=int32(*_u8(a,uint32(l2+k-1)))
Y=2
Z= *_i32(a,uint32(b+c3<<(uint(Y)%32)))
bB=k-Y
c4=int32(*_u8(a,uint32(l2+bB)))
aa= *_i32(a,uint32(b+c4<<(uint(Y)%32)))
bC=int32(uint32(int32(uint32(W)>>(uint(Z)%32))|Z)>>(uint(aa)%32))|aa&-256
bD=aa+(X+Z)
bE=bD&255
*_i32(a,uint32(s))=int32(uint32(bC)>>(uint(32-bE)%32))
ab=s+int32(uint32(bE)>>3)
ac=bB
ad=bC
ae=bD&7
goto K
C:l=l3
an=0
ao=e
v=l0
goto D
E:da=int32(*_u8(a,uint32(l2+l-1)))
ap=2
aq= *_i32(a,uint32(b+da<<(uint(ap)%32)))
b0=l-ap
db=int32(*_u8(a,uint32(l2+b0)))
ar= *_i32(a,uint32(b+db<<(uint(ap)%32)))
b1=int32(uint32(int32(uint32(an)>>(uint(aq)%32))|aq)>>(uint(ar)%32))|ar
b2=ar+(ao+aq)
b3=b2&255
*_i32(a,uint32(v))=int32(uint32(b1)>>(uint(32-b3)%32))
as=v+int32(uint32(b3)>>3)
at=b0
au=b1
av=b2&7
goto F
f:p=l3
aL=0
aM=e
y=l0
goto j
g:aD=l3
cm=cl
cn=e
co=n&2147483646
M:cp=aD+l2
o=2
dg=int32(*_u8(a,uint32(cp-o)))
aE= *_i32(a,uint32(b+dg<<(uint(o)%32)))
dh=int32(*_u8(a,uint32(cp-1)))
aF= *_i32(a,uint32(b+dh<<(uint(o)%32)))
aG=aE+(aF+cn)
cq= -256
aH=aE&cq|int32(uint32(aF&cq|int32(uint32(cm)>>(uint(aF)%32)))>>(uint(aE)%32))
cr=aD-o
cs=co-o
if cs!=0{aD=cr
cm=aH
cn=aG
co=cs
goto M
}
if n&1==0{aJ=aH
aK=aG
goto i
}
ct=cr
cu=aH
cv=aG
goto h
k:cx=l2+p
dk=int32(*_u8(a,uint32(cx-1)))
z=2
aN= *_i32(a,uint32(b+dk<<(uint(z)%32)))
dl=int32(*_u8(a,uint32(cx-z)))
aO= *_i32(a,uint32(b+dl<<(uint(z)%32)))
cy=3
cz=p-cy
dm=int32(*_u8(a,uint32(l2+cz)))
aP= *_i32(a,uint32(b+dm<<(uint(z)%32)))
cA=int32(uint32(int32(uint32(int32(uint32(aL)>>(uint(aN)%32))|aN)>>(uint(aO)%32))|aO)>>(uint(aP)%32))|aP
cB=aP+(aO+(aM+aN))
cC=cB&255
*_i32(a,uint32(y))=int32(uint32(cA)>>(uint(32-cC)%32))
aQ=y+int32(uint32(cC)>>(uint(cy)%32))
aR=cz
aS=cA
aT=cB&7
goto l
n:a3=c
goto o
}
func Fn14874(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var cH,i,c,b,cI,an,cJ,cK,aP,j,cL,aQ,ao,cM,cN,aR int32
var aS,aT,ap,O,P,cO,Q,x,R,aU,aV,aW,cP,cQ,aX,aq int32
var aY,cR,aZ,a0,ar,a1,a2,cS,cT,as,at,k,a3,a4,a5,a6 int32
var a7,a8,au,cU,cV,S,a9,cW,ba,bb,T,av,aw,cX,cY,y int32
var bc,bd,cZ,c0,be,ax,bf,c1,bg,bh,ay,bi,bj,bk,c2,c3 int32
var z,bl,bm,bn,c4,bo,g,U,bp,A,V,c5,bq,d,W,br int32
var bs,c6,bt,bu,c7,bv,c8,bw,bx,by,bz,bA,bB,bC,bD,B int32
var X,bE,bF,bG,Y,C,D,E,F,bH,bI,bJ,az,bK,bL,aA int32
var bM,aB,l,aC,aD,bN,c9,da,bO,bP,Z,bQ,aE,bR,bS,bT int32
var n,G,db,dc,bU,o,aF,dd,de,bV,p,aa,bW,q,H,ab int32
var df,bX,e,ac,bY,bZ,dg,b0,b1,dh,b2,di,b3,b4,ad,aG int32
var b5,dj,b6,b7,aH,b8,I,aI,b9,ca,cb,ae,aJ,af,f,dk int32
var aK,cc,ag,cd,aL,dl,J,ce,ah,cf,cg,ch,r,ci,cj,ck int32
var cl,cm,K,s,dm,dn,cn,aM,t,do,dp,co,h,ai,cp,cq int32
var cr,cs,ct,u,cu,cv,cw,cx,cy,L,v,dq,dr,cz,aN,w int32
var ds,dt,cA,aO,cB,aj,ak,cC,N,cD int32
var cE,al,cF,am,cG int64
cH=m.G0
i=cH-256
m.G0=i
c= *_i32(a,uint32(l0)+4)
b=l1-c
cI= *_i32(a,uint32(l0)+184)
an= *_i32(a,uint32(l0)+16)
cJ= *_i32(a,uint32(l0)+24)
cK= *_i32(a,uint32(l1))
aP=cK* -1640531535
j= *_i32(a,uint32(l0)+180)
cL= *_i32(a,uint32(j)+36)
aQ=int32(uint32(aP)>>(uint(24-cL)%32))
ao=4
cM= *_i32(a,uint32(j)+40)
cN= *_i32(a,uint32(j)+92)
aR= *_i32(a,uint32(l0)+12)
aS= *_i32(a,uint32(l0)+196)
if uint32(ao)<=uint32(aS){goto p
}
aT=aS
q:cE= *_i64(a,uint32(l0)+80)
ap= *_i32(a,uint32(l0)+36)
O= *_i32(a,uint32(l0)+40)
P= *_i32(a,uint32(l0)+92)
cO= *_i32(a,uint32(l0)+220)
if cO==0{goto r
}
*_i32(a,uint32(l0)+28)=b
z=int32(uint32(aP^base.I32_wrap_i64(cE))>>(uint(24-ap)%32))
s:bl=268435440
bm=int32(uint32(aQ)>>(uint(ao)%32))&bl
bn=int32(1)<<(uint(aT)%32)
c4= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=c4+z
bo=int32(uint32(z)>>4)&bl
g=O+bo
U=int32(*_u8(a,uint32(g)))
bp=P+bo<<2
A=16843009
V=z&255*A
c5= *_i32(a,uint32(g)+12)
bq=V^c5
d= -2139062144
W=2113665
br=24
bs=240
c6= *_i32(a,uint32(g)+8)
bt=c6^V
bu=28
c7= *_i32(a,uint32(g)+4)
bv=c7^V
c8= *_i32(a,uint32(g))
bw=c8^V
bx=(int32(uint32((bq|d-A|bq)&d*W)>>(uint(br)%32))&bs|int32(uint32((bt|d-A|bt)&d*W)>>(uint(bu)%32)))<<8|int32(uint32((bv|d-A|bv)&d*W)>>(uint(br)%32))&bs|int32(uint32((bw|d-A|bw)&d*W)>>(uint(bu)%32))
if bx==65535{goto t
}
by=int32(1)<<(uint(cI)%32)
if uint32(by)<uint32(b-an){goto u
}
bz=an
v:if cJ!=0{goto w
}
bA=bz
x:bB=0
bC=bx^ -1
bD=15
B=bB
X=bn
al=base.I64_extend_i32_u(int32(int64(int32(uint32(bC&65535)>>(uint(U&bD)%32)))|int64(bC<<(uint((bB-U)&bD)%32))))&65535
y:bE=(base.I32_wrap_i64(base.I64_ctz(al))+U)&15
if bE!=0{goto z
}
Y=B
C=X
A:cF=(al-1)&al
if cF==0{D=Y
E=C
goto b
}
if C!=0{B=Y
X=C
al=cF
goto y
}
D=Y
E=C
b:F=bm+cM
bH=15
bI=(U-1)&bH
if bI!=0{goto B
}
bJ=bH
C:az=bJ+bI
*_u8(a,uint32(g))=uint8(az)
*_u8(a,uint32(az+g))=uint8(z)
bK= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bK+1
*_i32(a,uint32(bp+az<<2))=bK
if D==0{goto D
}
bL=4
aA=3
bM=l2-aA
aB=0
l=aA
E:aC= *_i32(a,uint32(i+aB<<2))
aD=c+aC
bN=3
c9= *_i32(a,uint32(aD+l-bN))
da= *_i32(a,uint32(l1+l-bN))
if c9!=da{aa=l
goto d
}
if uint32(bM)<=uint32(l1){goto F
}
bO= *_i32(a,uint32(aD))
bP= *_i32(a,uint32(l1))
if bO==bP{goto G
}
p=int32(uint32(base.I32_ctz(bP^bO))>>3)
e:if uint32(p)<=uint32(l){aa=l
goto d
}
*_i32(a,uint32(l3))=b+aA-aC
if l1+p==l2{q=p
goto f
}
aa=p
d:bW=aB+1
if bW!=D{aB=bW
l=aa
goto E
}
q=aa
f:H=16843009
ab=aQ&255*H
df= *_i32(a,uint32(F)+12)
bX=ab^df
e= -2139062144
ac=2113665
bY=24
bZ=240
dg= *_i32(a,uint32(F)+8)
b0=dg^ab
b1=28
dh= *_i32(a,uint32(F)+4)
b2=dh^ab
di= *_i32(a,uint32(F))
b3=di^ab
b4=(int32(uint32((bX|e-H|bX)&e*ac)>>(uint(bY)%32))&bZ|int32(uint32((b0|e-H|b0)&e*ac)>>(uint(b1)%32)))<<8|int32(uint32((b2|e-H|b2)&e*ac)>>(uint(bY)%32))&bZ|int32(uint32((b3|e-H|b3)&e*ac)>>(uint(b1)%32))
if b4==65535{N=q
goto a
}
if E==0{N=q
goto a
}
ad=c+aR
aG= *_i32(a,uint32(j))
b5= *_i32(a,uint32(j)+4)
dj= *_i32(a,uint32(j)+12)
b6=0
b7=b4^ -1
aH=int32(*_u8(a,uint32(F)))
b8=15
I=b6
aI=E
am=base.I64_extend_i32_u(int32(int64(int32(uint32(b7&65535)>>(uint(aH&b8)%32)))|int64(b7<<(uint((b6-aH)&b8)%32))))&65535
H:b9=(base.I32_wrap_i64(base.I64_ctz(am))+aH)&15
if b9!=0{goto I
}
ae=I
aJ=aI
J:cG=(am-1)&am
if cG==0{af=ae
goto g
}
if aJ!=0{I=ae
aI=aJ
am=cG
goto H
}
af=ae
g:if af==0{N=q
goto a
}
f=l1+4
dk= *_i32(a,uint32(l1))
aK=i
cc=af
ag=q
K:cd= *_i32(a,uint32(aK))
aL=b5+cd
dl= *_i32(a,uint32(aL))
if dl!=dk{ak=ag
goto h
}
J=aL+4
ce=f+(aG-J)
if uint32(ce)<uint32(l2){goto L
}
ah=l2
M:cf=ah-3
if uint32(f)<uint32(cf){goto N
}
K=J
s=f
O:if uint32(ah-1)<=uint32(s){aM=K
t=s
goto i
}
dm=int32(*_u16(a,uint32(K)))
dn=int32(*_u16(a,uint32(s)))
if dm!=dn{aM=K
t=s
goto i
}
cn=2
aM=K+cn
t=s+cn
i:if uint32(t)<uint32(ah){goto P
}
co=t
Q:h=co-f
j:if aG==h+J{goto R
}
cB=h
S:aj=cB+4
if uint32(aj)<=uint32(ag){ak=ag
goto h
}
*_i32(a,uint32(l3))=aG+b+3-(cd+(b5+aR))
if l1+aj==l2{N=aj
goto a
}
ak=aj
h:cC=cc-1
if cC!=0{aK=aK+4
cc=cC
ag=ak
goto K
}
N=ak
a:m.G0=i+256
return N
p:aT=ao
goto q
r:Q=l0+44
x= *_i32(a,uint32(l0)+28)
if uint32(b-x)<385{goto T
}
if uint32(x)<=4294967199{goto U
}
as=O
at=P
V:k=b-32
a3=8
a4=1
a5=l1+a4
a6=k+c
a7=a5-a6+a4
if uint32(a3)<=uint32(a7){goto W
}
a8=a7
X:if uint32(a6)<=uint32(a5){goto Y
}
au=0
Z:if uint32(k+au)<=uint32(k){T=k
av=as
aw=at
goto k
}
cU= *_i32(a,uint32(l0)+36)
cV= *_i32(a,uint32(l0)+80)
S=k
a9=au
aa:cW= *_i32(a,uint32(S+c))
*_i32(a,uint32(Q+S&7<<2))=int32(uint32(cW*-1640531535^cV)>>(uint(24-cU)%32))
ba=1
bb=a9-ba
if bb!=0{S=S+ba
a9=bb
goto aa
}
T=k
av=as
aw=at
k:if uint32(T)<uint32(b){goto ab
}
ac: *_i32(a,uint32(l0)+28)=b
bk=Q+b&7<<2
c2= *_i32(a,uint32(bk))
c3= *_i32(a,uint32(b+c)+8)
*_i32(a,uint32(bk))=int32(uint32(base.I32_wrap_i64(cE)^c3*-1640531535)>>(uint(24-ap)%32))
z=c2
goto s
T:T=x
av=O
aw=P
goto k
U:R=0
ad:aU=x+R
aV=Q+aU&7<<2
aW= *_i32(a,uint32(aV))
cP= *_i32(a,uint32(l0)+80)
cQ= *_i32(a,uint32(R+(x+c+8)))
*_i32(a,uint32(aV))=int32(uint32(cP^cQ*-1640531535)>>(uint(24-ap)%32))
aX=int32(uint32(aW)>>4)&268435440
aq=O+aX
aY=15
cR=int32(*_u8(a,uint32(aq)))
aZ=(cR-1)&aY
if aZ!=0{goto ae
}
a0=aY
af:ar=a0+aZ
*_u8(a,uint32(aq))=uint8(ar)
*_u8(a,uint32(aq+ar))=uint8(aW)
a1=2
*_i32(a,uint32(P+aX<<(uint(a1)%32)+ar<<(uint(a1)%32)))=aU
a2=R+1
if a2!=96{R=a2
goto ad
}
cS= *_i32(a,uint32(l0)+92)
cT= *_i32(a,uint32(l0)+40)
as=cT
at=cS
goto V
ae:a0=0
goto af
W:a8=a3
goto X
Y:au=a8
goto Z
ab:cX= *_i32(a,uint32(l0)+4)
cY= *_i32(a,uint32(l0)+36)
y=T
ag:bc=Q+y&7<<2
bd= *_i32(a,uint32(bc))
cZ= *_i32(a,uint32(l0)+80)
c0= *_i32(a,uint32(y+(cX+8)))
*_i32(a,uint32(bc))=int32(uint32(cZ^c0*-1640531535)>>(uint(24-cY)%32))
be=int32(uint32(bd)>>4)&268435440
ax=av+be
bf=15
c1=int32(*_u8(a,uint32(ax)))
bg=(c1-1)&bf
if bg!=0{goto ah
}
bh=bf
ai:ay=bh+bg
*_u8(a,uint32(ax))=uint8(ay)
*_u8(a,uint32(ay+ax))=uint8(bd)
bi=2
*_i32(a,uint32(aw+be<<(uint(bi)%32)+ay<<(uint(bi)%32)))=y
bj=y+1
if uint32(bj)<uint32(b){y=bj
goto ag
}
goto ac
ah:bh=0
goto ai
t:D=0
E=bn
goto b
u:bz=b-by
goto v
w:bA=an
goto x
z:bF= *_i32(a,uint32(bp+bE<<2))
if uint32(bF)<uint32(bA){D=B
E=X
goto b
}
*_i32(a,uint32(i+B<<2))=bF
bG=1
Y=B+bG
C=X-bG
goto A
B:bJ=0
goto C
D:q=3
goto f
l:if uint32(l2-1)<=uint32(n){o=n
aF=G
goto m
}
db=int32(*_u16(a,uint32(G)))
dc=int32(*_u16(a,uint32(n)))
if db!=dc{o=n
aF=G
goto m
}
bU=2
o=n+bU
aF=G+bU
m:if uint32(o)<uint32(l2){goto aj
}
bV=o
ak:p=bV-l1
goto e
F:n=l1
G=aD
goto l
G:Z=0
al:bQ=Z+(aC+(c+bL))
aE=Z+(l1+bL)
if uint32(bM)<=uint32(aE){n=aE
G=bQ
goto l
}
bR=Z+4
bS= *_i32(a,uint32(bQ))
bT= *_i32(a,uint32(aE))
if bS==bT{Z=bR
goto al
}
p=int32(uint32(base.I32_ctz(bT^bS))>>3)+bR
goto e
aj:dd=int32(*_u8(a,uint32(aF)))
de=int32(*_u8(a,uint32(o)))
bV=o+base.B2i32(dd==de)
goto ak
I:ca= *_i32(a,uint32(cN+bm<<2+b9<<2))
if uint32(ca)<uint32(dj){af=I
goto g
}
*_i32(a,uint32(i+I<<2))=ca
cb=1
ae=I+cb
aJ=aI-cb
goto J
am:h=int32(uint32(base.I32_ctz(cg^ch))>>3)
goto j
L:ah=ce
goto M
N:cg= *_i32(a,uint32(J))
ch= *_i32(a,uint32(f))
if cg!=ch{goto am
}
cD=8
r=0
an:ci=r+(l1+cD)
if uint32(cf)<=uint32(ci){goto ao
}
cj=r+4
ck= *_i32(a,uint32(r+(aL+cD)))
cl= *_i32(a,uint32(ci))
if ck==cl{r=cj
goto an
}
h=int32(uint32(base.I32_ctz(cl^ck))>>3)+cj
goto j
ao:cm=4
K=J+r+cm
s=f+r+cm
goto O
P:do=int32(*_u8(a,uint32(aM)))
dp=int32(*_u8(a,uint32(t)))
co=t+base.B2i32(do==dp)
goto Q
R:ai=f+h
cp=l2-3
if uint32(cp)<=uint32(ai){goto ap
}
cq= *_i32(a,uint32(ad))
cr= *_i32(a,uint32(ai))
if cq!=cr{goto aq
}
cs=4
ct=f+h
u=0
ar:cu=ct+cs+u
if uint32(cp)<=uint32(cu){goto as
}
cv=u+4
cw= *_i32(a,uint32(u+(ad+cs)))
cx= *_i32(a,uint32(cu))
if cw==cx{u=cv
goto ar
}
aO=int32(uint32(base.I32_ctz(cw^cx))>>3)+cv
n:cB=aO+h
goto S
aq:aO=int32(uint32(base.I32_ctz(cq^cr))>>3)
goto n
c:if uint32(w)<uint32(l2){goto at
}
cA=w
au:aO=cA-ai
goto n
o:if uint32(l2-1)<=uint32(v){aN=L
w=v
goto c
}
dq=int32(*_u16(a,uint32(L)))
dr=int32(*_u16(a,uint32(v)))
if dq!=dr{aN=L
w=v
goto c
}
cz=2
aN=L+cz
w=v+cz
goto c
ap:L=ad
v=ai
goto o
as:cy=4
L=ad+u+cy
v=ct+u+cy
goto o
at:ds=int32(*_u8(a,uint32(aN)))
dt=int32(*_u8(a,uint32(w)))
cA=w+base.B2i32(ds==dt)
goto au
}
func Fn14887(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var dk,W,c,b,dl,ay,dm,X,az,D,dn,a5,a6,aA,Y,Z int32
var do,aa,E,ab,a7,a8,a9,ba,aB,bb,dp,bc,bd,aC,be,bf int32
var dq,dr,aD,aE,k,bg,bh,bi,bj,bk,bl,aF,ds,ac,bm,bn int32
var bo,ad,aG,aH,dt,du,F,bp,bq,br,aI,bs,dv,bt,bu,aJ int32
var bv,bw,bx,dw,G,by,bz,bA,dx,bB,h,ae,bC,H,af,dy int32
var bD,d,ag,bE,bF,dz,bG,bH,dA,bI,dB,bJ,bK,bL,bM,bN int32
var bO,bP,bQ,I,ah,bR,bS,bT,ai,J,K,aj,bU,bV,bW,bX int32
var aK,bY,bZ,b0,b1,b2,l,aL,aM,aN,b3,dC,dD,b4,b5,ak int32
var b6,aO,b7,b8,b9,n,L,dE,dF,ca,o,aP,dG,dH,cb,p int32
var al,cc,am,e,N,aQ,cd,dI,ce,cf,dJ,an,f,aR,aS,aT int32
var cg,O,aU,aV,dK,dL,P,ch,ao,ci,cj,ck,q,cl,cm,cn int32
var co,cp,Q,r,dM,dN,cq,aW,s,dO,dP,cr,i,ap,cs,ct int32
var cu,cv,cw,t,cx,cy,cz,cA,cB,R,u,dQ,dR,cC,aX,v int32
var dS,dT,cD,aY,cE,aq,ar,cF,aZ,cG,cH,cI,w,cJ,cK,cL int32
var cM,cN,g,dU,cO,a0,as,cP,a1,dV,S,cQ,at,cR,cS,cT int32
var x,cU,cV,cW,cX,cY,T,y,dW,dX,cZ,a2,z,dY,dZ,c0 int32
var j,au,c1,c2,c3,c4,c5,A,c6,c7,c8,c9,da,U,B,d0 int32
var d1,db,a3,C,d2,d3,dc,a4,dd,av,aw,de,V,df,dg int32
var d4,dh,di,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,ax,dj int64
dk=m.G0
W=dk-256
m.G0=W
c= *_i32(a,uint32(l0)+4)
b=l1-c
dl= *_i32(a,uint32(l0)+184)
ay= *_i32(a,uint32(l0)+16)
dm= *_i32(a,uint32(l0)+24)
X= *_i32(a,uint32(l0)+196)
az=4
d4= *_i64(a,uint32(l1))
dh=d4* -3523014627271114752
D= *_i32(a,uint32(l0)+180)
dn= *_i32(a,uint32(D)+192)
a5= *_i32(a,uint32(l0)+12)
if uint32(az)<=uint32(X){goto u
}
a6=X
v:di= *_i64(a,uint32(l0)+80)
aA= *_i32(a,uint32(l0)+36)
Y= *_i32(a,uint32(l0)+40)
Z= *_i32(a,uint32(l0)+92)
do= *_i32(a,uint32(l0)+220)
if do==0{goto w
}
*_i32(a,uint32(l0)+28)=b
G=base.I32_wrap_i64(int64(uint64(dh^di)>>(uint(base.I64_extend_i32_u(56-aA))%64)))
x:by=4
bz=1
bA=bz<<(uint(a6)%32)
dx= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=dx+G
bB=int32(uint32(G)>>(uint(by)%32))&268435440
h=Y+bB
ae=int32(*_u8(a,uint32(h)))
bC=Z+bB<<2
H=16843009
af=G&255*H
dy= *_i32(a,uint32(h)+12)
bD=af^dy
d= -2139062144
ag=2113665
bE=24
bF=240
dz= *_i32(a,uint32(h)+8)
bG=dz^af
bH=28
dA= *_i32(a,uint32(h)+4)
bI=dA^af
dB= *_i32(a,uint32(h))
bJ=dB^af
bK=(int32(uint32((bD|d-H|bD)&d*ag)>>(uint(bE)%32))&bF|int32(uint32((bG|d-H|bG)&d*ag)>>(uint(bH)%32)))<<8|int32(uint32((bI|d-H|bI)&d*ag)>>(uint(bE)%32))&bF|int32(uint32((bJ|d-H|bJ)&d*ag)>>(uint(bH)%32))
if bK==65535{goto y
}
bL=int32(1)<<(uint(dl)%32)
if uint32(bL)<uint32(b-ay){goto z
}
bM=ay
A:if dm!=0{goto B
}
bN=bM
C:bO=0
bP=bK^ -1
bQ=15
I=bO
ah=bA
ax=base.I64_extend_i32_u(int32(int64(int32(uint32(bP&65535)>>(uint(ae&bQ)%32)))|int64(bP<<(uint((bO-ae)&bQ)%32))))&65535
D:bR=(base.I32_wrap_i64(base.I64_ctz(ax))+ae)&15
if bR!=0{goto E
}
ai=I
J=ah
F:dj=(ax-1)&ax
if dj==0{K=ai
aj=J
goto b
}
if J!=0{I=ai
ah=J
ax=dj
goto D
}
K=ai
aj=J
b:if uint32(by)<uint32(X){goto G
}
bU=0
H:bV=15
bW=(ae-1)&bV
if bW!=0{goto I
}
bX=bV
J:aK=bX+bW
*_u8(a,uint32(h))=uint8(aK)
*_u8(a,uint32(aK+h))=uint8(G)
bY= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bY+1
*_i32(a,uint32(bC+aK<<2))=bY
bZ=3
if K==0{am=bZ
goto e
}
b0=4
b1=3
b2=l2-b1
l=bZ
aL=0
K:aM= *_i32(a,uint32(W+aL<<2))
aN=c+aM
b3=3
dC= *_i32(a,uint32(aN+l-b3))
dD= *_i32(a,uint32(l1+l-b3))
if dC!=dD{al=l
goto f
}
if uint32(b2)<=uint32(l1){goto L
}
b4= *_i32(a,uint32(aN))
b5= *_i32(a,uint32(l1))
if b4==b5{goto M
}
p=int32(uint32(base.I32_ctz(b5^b4))>>3)
g:if uint32(p)<=uint32(l){al=l
goto f
}
*_i32(a,uint32(l3))=b+b1-aM
if l1+p==l2{am=p
goto e
}
al=p
f:cc=aL+1
if cc!=K{l=al
aL=cc
goto K
}
am=al
e:e=c+a5
N= *_i32(a,uint32(D))
aQ= *_i32(a,uint32(D)+4)
cd=N-(a5+aQ)
dI= *_i32(a,uint32(D)+92)
ce=dI+base.I32_wrap_i64(int64(uint64(dh)>>(uint(base.I64_extend_i32_u(66-dn))%64)))<<2<<2
cf= *_i32(a,uint32(ce)+12)
dJ= *_i32(a,uint32(D)+100)
an=aj+bU
if an==0{goto N
}
f=l1+4
aR=3
if uint32(aR)<=uint32(an){goto O
}
aS=an
P:aT=ce
cg=aS
O=am
Q:aU= *_i32(a,uint32(aT))
if aU==0{goto R
}
aV=aU+aQ
dK= *_i32(a,uint32(aV))
dL= *_i32(a,uint32(l1))
if dK!=dL{ar=O
goto h
}
P=aV+4
ch=f+(N-P)
if uint32(ch)<uint32(l2){goto S
}
ao=l2
T:ci=ao-3
if uint32(f)<uint32(ci){goto U
}
Q=P
r=f
V:if uint32(ao-1)<=uint32(r){aW=Q
s=r
goto i
}
dM=int32(*_u16(a,uint32(Q)))
dN=int32(*_u16(a,uint32(r)))
if dM!=dN{aW=Q
s=r
goto i
}
cq=2
aW=Q+cq
s=r+cq
i:if uint32(s)<uint32(ao){goto W
}
cr=s
X:i=cr-f
j:if N==i+P{goto Y
}
cE=i
Z:aq=cE+4
if uint32(aq)<=uint32(O){ar=O
goto h
}
*_i32(a,uint32(l3))=b+cd+aR-aU
if l1+aq==l2{V=aq
goto a
}
ar=aq
h:cF=cg-1
if cF!=0{aT=aT+4
cg=cF
O=ar
goto Q
}
aZ=ar
cG=aS
aa:cH=an-cG
cI=cf&255
if uint32(cH)<uint32(cI){goto ab
}
w=cI
ac:if w==0{V=aZ
goto a
}
cJ=w&3
if 4<=uint32(w){goto ad
}
ae:cM=cJ
af:cN=cM-1
if cN!=0{cM=cN
goto af
}
ag:g=l1+4
dU= *_i32(a,uint32(l1))
cO=w
a0=dJ+int32(uint32(cf)>>8)<<2
as=aZ
ah:cP= *_i32(a,uint32(a0))
a1=aQ+cP
dV= *_i32(a,uint32(a1))
if dV!=dU{aw=as
goto k
}
S=a1+4
cQ=g+(N-S)
if uint32(cQ)<uint32(l2){goto ai
}
at=l2
aj:cR=at-3
if uint32(g)<uint32(cR){goto ak
}
T=S
y=g
al:if uint32(at-1)<=uint32(y){a2=T
z=y
goto l
}
dW=int32(*_u16(a,uint32(T)))
dX=int32(*_u16(a,uint32(y)))
if dW!=dX{a2=T
z=y
goto l
}
cZ=2
a2=T+cZ
z=y+cZ
l:if uint32(z)<uint32(at){goto am
}
c0=z
an:j=c0-g
m:if N==j+S{goto ao
}
dd=j
ap:av=dd+4
if uint32(av)<=uint32(as){aw=as
goto k
}
*_i32(a,uint32(l3))=b+cd+3-cP
if l1+av==l2{V=av
goto a
}
aw=av
k:de=cO-1
if de!=0{cO=de
a0=a0+4
as=aw
goto ah
}
V=aw
a:m.G0=W+256
return V
u:a6=az
goto v
w:aa=l0+44
E= *_i32(a,uint32(l0)+28)
if uint32(b-E)<385{goto aq
}
if uint32(E)<=4294967199{goto ar
}
aD=Y
aE=Z
as:k=b-32
bg=8
bh=1
bi=l1+bh
bj=k+c
bk=bi-bj+bh
if uint32(bg)<=uint32(bk){goto at
}
bl=bk
au:if uint32(bj)<=uint32(bi){goto av
}
aF=0
aw:if uint32(k+aF)<=uint32(k){ad=k
aG=aD
aH=aE
goto n
}
ds= *_i32(a,uint32(l0)+36)
d8= *_i64(a,uint32(l0)+80)
ac=k
bm=aF
ax:d9= *_i64(a,uint32(ac+c))
ea=int64(uint64(d9*-3523014627271114752^d8)>>(uint(base.I64_extend_i32_u(56-ds))%64))
*_u32(a,uint32(aa+ac&7<<2))=uint32(ea)
bn=1
bo=bm-bn
if bo!=0{ac=ac+bn
bm=bo
goto ax
}
ad=k
aG=aD
aH=aE
n:if uint32(ad)<uint32(b){goto ay
}
az: *_i32(a,uint32(l0)+28)=b
bx=aa+b&7<<2
dw= *_i32(a,uint32(bx))
ee= *_i64(a,uint32(b+c)+8)
ef=int64(uint64(ee*-3523014627271114752^di)>>(uint(base.I64_extend_i32_u(56-aA))%64))
*_u32(a,uint32(bx))=uint32(ef)
G=dw
goto x
aq:ad=E
aG=Y
aH=Z
goto n
ar:ab=0
aA:a7=E+ab
a8=aa+a7&7<<2
a9= *_i32(a,uint32(a8))
d5= *_i64(a,uint32(l0)+80)
d6= *_i64(a,uint32(ab+(E+c+8)))
d7=int64(uint64(d5^d6*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-aA))%64))
*_u32(a,uint32(a8))=uint32(d7)
ba=int32(uint32(a9)>>4)&268435440
aB=Y+ba
bb=15
dp=int32(*_u8(a,uint32(aB)))
bc=(dp-1)&bb
if bc!=0{goto aB
}
bd=bb
aC:aC=bd+bc
*_u8(a,uint32(aB))=uint8(aC)
*_u8(a,uint32(aC+aB))=uint8(a9)
be=2
*_i32(a,uint32(Z+ba<<(uint(be)%32)+aC<<(uint(be)%32)))=a7
bf=ab+1
if bf!=96{ab=bf
goto aA
}
dq= *_i32(a,uint32(l0)+92)
dr= *_i32(a,uint32(l0)+40)
aD=dr
aE=dq
goto as
aB:bd=0
goto aC
at:bl=bg
goto au
av:aF=bl
goto aw
ay:dt= *_i32(a,uint32(l0)+4)
du= *_i32(a,uint32(l0)+36)
F=ad
aD:bp=aa+F&7<<2
bq= *_i32(a,uint32(bp))
eb= *_i64(a,uint32(l0)+80)
ec= *_i64(a,uint32(F+(dt+8)))
ed=int64(uint64(eb^ec*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-du))%64))
*_u32(a,uint32(bp))=uint32(ed)
br=int32(uint32(bq)>>4)&268435440
aI=aG+br
bs=15
dv=int32(*_u8(a,uint32(aI)))
bt=(dv-1)&bs
if bt!=0{goto aE
}
bu=bs
aF:aJ=bu+bt
*_u8(a,uint32(aI))=uint8(aJ)
*_u8(a,uint32(aI+aJ))=uint8(bq)
bv=2
*_i32(a,uint32(aH+br<<(uint(bv)%32)+aJ<<(uint(bv)%32)))=F
bw=F+1
if uint32(bw)<uint32(b){F=bw
goto aD
}
goto az
aE:bu=0
goto aF
y:K=0
aj=bA
goto b
z:bM=b-bL
goto A
B:bN=ay
goto C
E:bS= *_i32(a,uint32(bC+bR<<2))
if uint32(bS)<uint32(bN){K=I
aj=ah
goto b
}
*_i32(a,uint32(W+I<<2))=bS
bT=1
ai=I+bT
J=ah-bT
goto F
G:bU=bz<<(uint(X-az)%32)
goto H
I:bX=0
goto J
o:if uint32(l2-1)<=uint32(n){o=n
aP=L
goto p
}
dE=int32(*_u16(a,uint32(L)))
dF=int32(*_u16(a,uint32(n)))
if dE!=dF{o=n
aP=L
goto p
}
ca=2
o=n+ca
aP=L+ca
p:if uint32(o)<uint32(l2){goto aG
}
cb=o
aH:p=cb-l1
goto g
L:n=l1
L=aN
goto o
M:ak=0
aI:b6=ak+(aM+(c+b0))
aO=ak+(l1+b0)
if uint32(b2)<=uint32(aO){n=aO
L=b6
goto o
}
b7=ak+4
b8= *_i32(a,uint32(b6))
b9= *_i32(a,uint32(aO))
if b8==b9{ak=b7
goto aI
}
p=int32(uint32(base.I32_ctz(b9^b8))>>3)+b7
goto g
aG:dG=int32(*_u8(a,uint32(aP)))
dH=int32(*_u8(a,uint32(o)))
cb=o+base.B2i32(dG==dH)
goto aH
N:aZ=am
cG=0
goto aa
O:aS=aR
goto P
R:V=O
goto a
aJ:i=int32(uint32(base.I32_ctz(cj^ck))>>3)
goto j
S:ao=ch
goto T
U:cj= *_i32(a,uint32(P))
ck= *_i32(a,uint32(f))
if cj!=ck{goto aJ
}
df=8
q=0
aK:cl=q+(l1+df)
if uint32(ci)<=uint32(cl){goto aL
}
cm=q+4
cn= *_i32(a,uint32(q+(aV+df)))
co= *_i32(a,uint32(cl))
if cn==co{q=cm
goto aK
}
i=int32(uint32(base.I32_ctz(co^cn))>>3)+cm
goto j
aL:cp=4
Q=P+q+cp
r=f+q+cp
goto V
W:dO=int32(*_u8(a,uint32(aW)))
dP=int32(*_u8(a,uint32(s)))
cr=s+base.B2i32(dO==dP)
goto X
Y:ap=f+i
cs=l2-3
if uint32(cs)<=uint32(ap){goto aM
}
ct= *_i32(a,uint32(e))
cu= *_i32(a,uint32(ap))
if ct!=cu{goto aN
}
cv=4
cw=f+i
t=0
aO:cx=cw+cv+t
if uint32(cs)<=uint32(cx){goto aP
}
cy=t+4
cz= *_i32(a,uint32(t+(e+cv)))
cA= *_i32(a,uint32(cx))
if cz==cA{t=cy
goto aO
}
aY=int32(uint32(base.I32_ctz(cz^cA))>>3)+cy
q:cE=aY+i
goto Z
aN:aY=int32(uint32(base.I32_ctz(ct^cu))>>3)
goto q
c:if uint32(v)<uint32(l2){goto aQ
}
cD=v
aR:aY=cD-ap
goto q
r:if uint32(l2-1)<=uint32(u){aX=R
v=u
goto c
}
dQ=int32(*_u16(a,uint32(R)))
dR=int32(*_u16(a,uint32(u)))
if dQ!=dR{aX=R
v=u
goto c
}
cC=2
aX=R+cC
v=u+cC
goto c
aM:R=e
u=ap
goto r
aP:cB=4
R=e+t+cB
u=cw+t+cB
goto r
aQ:dS=int32(*_u8(a,uint32(aX)))
dT=int32(*_u8(a,uint32(v)))
cD=v+base.B2i32(dS==dT)
goto aR
ab:w=cH
goto ac
ad:cK=0
aS:cL=cK+4
if w&252!=cL{cK=cL
goto aS
}
if cJ==0{goto ag
}
goto ae
aT:j=int32(uint32(base.I32_ctz(cS^cT))>>3)
goto m
ai:at=cQ
goto aj
ak:cS= *_i32(a,uint32(S))
cT= *_i32(a,uint32(g))
if cS!=cT{goto aT
}
dg=8
x=0
aU:cU=x+(l1+dg)
if uint32(cR)<=uint32(cU){goto aV
}
cV=x+4
cW= *_i32(a,uint32(x+(a1+dg)))
cX= *_i32(a,uint32(cU))
if cW==cX{x=cV
goto aU
}
j=int32(uint32(base.I32_ctz(cX^cW))>>3)+cV
goto m
aV:cY=4
T=S+x+cY
y=g+x+cY
goto al
am:dY=int32(*_u8(a,uint32(a2)))
dZ=int32(*_u8(a,uint32(z)))
c0=z+base.B2i32(dY==dZ)
goto an
ao:au=g+j
c1=l2-3
if uint32(c1)<=uint32(au){goto aW
}
c2= *_i32(a,uint32(e))
c3= *_i32(a,uint32(au))
if c2!=c3{goto aX
}
c4=4
c5=g+j
A=0
aY:c6=c5+c4+A
if uint32(c1)<=uint32(c6){goto aZ
}
c7=A+4
c8= *_i32(a,uint32(A+(e+c4)))
c9= *_i32(a,uint32(c6))
if c8==c9{A=c7
goto aY
}
a4=int32(uint32(base.I32_ctz(c8^c9))>>3)+c7
s:dd=a4+j
goto ap
aX:a4=int32(uint32(base.I32_ctz(c2^c3))>>3)
goto s
d:if uint32(C)<uint32(l2){goto a0
}
dc=C
a1:a4=dc-au
goto s
t:if uint32(l2-1)<=uint32(B){a3=U
C=B
goto d
}
d0=int32(*_u16(a,uint32(U)))
d1=int32(*_u16(a,uint32(B)))
if d0!=d1{a3=U
C=B
goto d
}
db=2
a3=U+db
C=B+db
goto d
aW:U=e
B=au
goto t
aZ:da=4
U=e+A+da
B=c5+A+da
goto t
a0:d2=int32(*_u8(a,uint32(a3)))
d3=int32(*_u8(a,uint32(C)))
dc=C+base.B2i32(d2==d3)
goto a1
}
func Fn14890(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var dk,W,c,b,dl,ay,dm,X,az,D,dn,a5,a6,aA,Y,Z int32
var do,aa,E,ab,a7,a8,a9,ba,aB,bb,dp,bc,bd,aC,be,bf int32
var dq,dr,aD,aE,k,bg,bh,bi,bj,bk,bl,aF,ds,ac,bm,bn int32
var bo,ad,aG,aH,dt,du,F,bp,bq,br,aI,bs,dv,bt,bu,aJ int32
var bv,bw,bx,dw,G,by,bz,bA,dx,bB,h,ae,bC,H,af,dy int32
var bD,d,ag,bE,bF,dz,bG,bH,dA,bI,dB,bJ,bK,bL,bM,bN int32
var bO,bP,bQ,I,ah,bR,bS,bT,ai,J,K,aj,bU,bV,bW,bX int32
var aK,bY,bZ,b0,b1,b2,l,aL,aM,aN,b3,dC,dD,b4,b5,ak int32
var b6,aO,b7,b8,b9,n,L,dE,dF,ca,o,aP,dG,dH,cb,p int32
var al,cc,am,e,N,aQ,cd,dI,ce,cf,dJ,an,f,aR,aS,aT int32
var cg,O,aU,aV,dK,dL,P,ch,ao,ci,cj,ck,q,cl,cm,cn int32
var co,cp,Q,r,dM,dN,cq,aW,s,dO,dP,cr,i,ap,cs,ct int32
var cu,cv,cw,t,cx,cy,cz,cA,cB,R,u,dQ,dR,cC,aX,v int32
var dS,dT,cD,aY,cE,aq,ar,cF,aZ,cG,cH,cI,w,cJ,cK,cL int32
var cM,cN,g,dU,cO,a0,as,cP,a1,dV,S,cQ,at,cR,cS,cT int32
var x,cU,cV,cW,cX,cY,T,y,dW,dX,cZ,a2,z,dY,dZ,c0 int32
var j,au,c1,c2,c3,c4,c5,A,c6,c7,c8,c9,da,U,B,d0 int32
var d1,db,a3,C,d2,d3,dc,a4,dd,av,aw,de,V,df,dg int32
var d4,dh,di,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,ax,dj int64
dk=m.G0
W=dk-256
m.G0=W
c= *_i32(a,uint32(l0)+4)
b=l1-c
dl= *_i32(a,uint32(l0)+184)
ay= *_i32(a,uint32(l0)+16)
dm= *_i32(a,uint32(l0)+24)
X= *_i32(a,uint32(l0)+196)
az=4
d4= *_i64(a,uint32(l1))
dh=d4* -3523014627193847808
D= *_i32(a,uint32(l0)+180)
dn= *_i32(a,uint32(D)+192)
a5= *_i32(a,uint32(l0)+12)
if uint32(az)<=uint32(X){goto u
}
a6=X
v:di= *_i64(a,uint32(l0)+80)
aA= *_i32(a,uint32(l0)+36)
Y= *_i32(a,uint32(l0)+40)
Z= *_i32(a,uint32(l0)+92)
do= *_i32(a,uint32(l0)+220)
if do==0{goto w
}
*_i32(a,uint32(l0)+28)=b
G=base.I32_wrap_i64(int64(uint64(dh^di)>>(uint(base.I64_extend_i32_u(56-aA))%64)))
x:by=4
bz=1
bA=bz<<(uint(a6)%32)
dx= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=dx+G
bB=int32(uint32(G)>>(uint(by)%32))&268435440
h=Y+bB
ae=int32(*_u8(a,uint32(h)))
bC=Z+bB<<2
H=16843009
af=G&255*H
dy= *_i32(a,uint32(h)+12)
bD=af^dy
d= -2139062144
ag=2113665
bE=24
bF=240
dz= *_i32(a,uint32(h)+8)
bG=dz^af
bH=28
dA= *_i32(a,uint32(h)+4)
bI=dA^af
dB= *_i32(a,uint32(h))
bJ=dB^af
bK=(int32(uint32((bD|d-H|bD)&d*ag)>>(uint(bE)%32))&bF|int32(uint32((bG|d-H|bG)&d*ag)>>(uint(bH)%32)))<<8|int32(uint32((bI|d-H|bI)&d*ag)>>(uint(bE)%32))&bF|int32(uint32((bJ|d-H|bJ)&d*ag)>>(uint(bH)%32))
if bK==65535{goto y
}
bL=int32(1)<<(uint(dl)%32)
if uint32(bL)<uint32(b-ay){goto z
}
bM=ay
A:if dm!=0{goto B
}
bN=bM
C:bO=0
bP=bK^ -1
bQ=15
I=bO
ah=bA
ax=base.I64_extend_i32_u(int32(int64(int32(uint32(bP&65535)>>(uint(ae&bQ)%32)))|int64(bP<<(uint((bO-ae)&bQ)%32))))&65535
D:bR=(base.I32_wrap_i64(base.I64_ctz(ax))+ae)&15
if bR!=0{goto E
}
ai=I
J=ah
F:dj=(ax-1)&ax
if dj==0{K=ai
aj=J
goto b
}
if J!=0{I=ai
ah=J
ax=dj
goto D
}
K=ai
aj=J
b:if uint32(by)<uint32(X){goto G
}
bU=0
H:bV=15
bW=(ae-1)&bV
if bW!=0{goto I
}
bX=bV
J:aK=bX+bW
*_u8(a,uint32(h))=uint8(aK)
*_u8(a,uint32(aK+h))=uint8(G)
bY= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bY+1
*_i32(a,uint32(bC+aK<<2))=bY
bZ=3
if K==0{am=bZ
goto e
}
b0=4
b1=3
b2=l2-b1
l=bZ
aL=0
K:aM= *_i32(a,uint32(W+aL<<2))
aN=c+aM
b3=3
dC= *_i32(a,uint32(aN+l-b3))
dD= *_i32(a,uint32(l1+l-b3))
if dC!=dD{al=l
goto f
}
if uint32(b2)<=uint32(l1){goto L
}
b4= *_i32(a,uint32(aN))
b5= *_i32(a,uint32(l1))
if b4==b5{goto M
}
p=int32(uint32(base.I32_ctz(b5^b4))>>3)
g:if uint32(p)<=uint32(l){al=l
goto f
}
*_i32(a,uint32(l3))=b+b1-aM
if l1+p==l2{am=p
goto e
}
al=p
f:cc=aL+1
if cc!=K{l=al
aL=cc
goto K
}
am=al
e:e=c+a5
N= *_i32(a,uint32(D))
aQ= *_i32(a,uint32(D)+4)
cd=N-(a5+aQ)
dI= *_i32(a,uint32(D)+92)
ce=dI+base.I32_wrap_i64(int64(uint64(dh)>>(uint(base.I64_extend_i32_u(66-dn))%64)))<<2<<2
cf= *_i32(a,uint32(ce)+12)
dJ= *_i32(a,uint32(D)+100)
an=aj+bU
if an==0{goto N
}
f=l1+4
aR=3
if uint32(aR)<=uint32(an){goto O
}
aS=an
P:aT=ce
cg=aS
O=am
Q:aU= *_i32(a,uint32(aT))
if aU==0{goto R
}
aV=aU+aQ
dK= *_i32(a,uint32(aV))
dL= *_i32(a,uint32(l1))
if dK!=dL{ar=O
goto h
}
P=aV+4
ch=f+(N-P)
if uint32(ch)<uint32(l2){goto S
}
ao=l2
T:ci=ao-3
if uint32(f)<uint32(ci){goto U
}
Q=P
r=f
V:if uint32(ao-1)<=uint32(r){aW=Q
s=r
goto i
}
dM=int32(*_u16(a,uint32(Q)))
dN=int32(*_u16(a,uint32(r)))
if dM!=dN{aW=Q
s=r
goto i
}
cq=2
aW=Q+cq
s=r+cq
i:if uint32(s)<uint32(ao){goto W
}
cr=s
X:i=cr-f
j:if N==i+P{goto Y
}
cE=i
Z:aq=cE+4
if uint32(aq)<=uint32(O){ar=O
goto h
}
*_i32(a,uint32(l3))=b+cd+aR-aU
if l1+aq==l2{V=aq
goto a
}
ar=aq
h:cF=cg-1
if cF!=0{aT=aT+4
cg=cF
O=ar
goto Q
}
aZ=ar
cG=aS
aa:cH=an-cG
cI=cf&255
if uint32(cH)<uint32(cI){goto ab
}
w=cI
ac:if w==0{V=aZ
goto a
}
cJ=w&3
if 4<=uint32(w){goto ad
}
ae:cM=cJ
af:cN=cM-1
if cN!=0{cM=cN
goto af
}
ag:g=l1+4
dU= *_i32(a,uint32(l1))
cO=w
a0=dJ+int32(uint32(cf)>>8)<<2
as=aZ
ah:cP= *_i32(a,uint32(a0))
a1=aQ+cP
dV= *_i32(a,uint32(a1))
if dV!=dU{aw=as
goto k
}
S=a1+4
cQ=g+(N-S)
if uint32(cQ)<uint32(l2){goto ai
}
at=l2
aj:cR=at-3
if uint32(g)<uint32(cR){goto ak
}
T=S
y=g
al:if uint32(at-1)<=uint32(y){a2=T
z=y
goto l
}
dW=int32(*_u16(a,uint32(T)))
dX=int32(*_u16(a,uint32(y)))
if dW!=dX{a2=T
z=y
goto l
}
cZ=2
a2=T+cZ
z=y+cZ
l:if uint32(z)<uint32(at){goto am
}
c0=z
an:j=c0-g
m:if N==j+S{goto ao
}
dd=j
ap:av=dd+4
if uint32(av)<=uint32(as){aw=as
goto k
}
*_i32(a,uint32(l3))=b+cd+3-cP
if l1+av==l2{V=av
goto a
}
aw=av
k:de=cO-1
if de!=0{cO=de
a0=a0+4
as=aw
goto ah
}
V=aw
a:m.G0=W+256
return V
u:a6=az
goto v
w:aa=l0+44
E= *_i32(a,uint32(l0)+28)
if uint32(b-E)<385{goto aq
}
if uint32(E)<=4294967199{goto ar
}
aD=Y
aE=Z
as:k=b-32
bg=8
bh=1
bi=l1+bh
bj=k+c
bk=bi-bj+bh
if uint32(bg)<=uint32(bk){goto at
}
bl=bk
au:if uint32(bj)<=uint32(bi){goto av
}
aF=0
aw:if uint32(k+aF)<=uint32(k){ad=k
aG=aD
aH=aE
goto n
}
ds= *_i32(a,uint32(l0)+36)
d8= *_i64(a,uint32(l0)+80)
ac=k
bm=aF
ax:d9= *_i64(a,uint32(ac+c))
ea=int64(uint64(d9*-3523014627193847808^d8)>>(uint(base.I64_extend_i32_u(56-ds))%64))
*_u32(a,uint32(aa+ac&7<<2))=uint32(ea)
bn=1
bo=bm-bn
if bo!=0{ac=ac+bn
bm=bo
goto ax
}
ad=k
aG=aD
aH=aE
n:if uint32(ad)<uint32(b){goto ay
}
az: *_i32(a,uint32(l0)+28)=b
bx=aa+b&7<<2
dw= *_i32(a,uint32(bx))
ee= *_i64(a,uint32(b+c)+8)
ef=int64(uint64(ee*-3523014627193847808^di)>>(uint(base.I64_extend_i32_u(56-aA))%64))
*_u32(a,uint32(bx))=uint32(ef)
G=dw
goto x
aq:ad=E
aG=Y
aH=Z
goto n
ar:ab=0
aA:a7=E+ab
a8=aa+a7&7<<2
a9= *_i32(a,uint32(a8))
d5= *_i64(a,uint32(l0)+80)
d6= *_i64(a,uint32(ab+(E+c+8)))
d7=int64(uint64(d5^d6*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-aA))%64))
*_u32(a,uint32(a8))=uint32(d7)
ba=int32(uint32(a9)>>4)&268435440
aB=Y+ba
bb=15
dp=int32(*_u8(a,uint32(aB)))
bc=(dp-1)&bb
if bc!=0{goto aB
}
bd=bb
aC:aC=bd+bc
*_u8(a,uint32(aB))=uint8(aC)
*_u8(a,uint32(aC+aB))=uint8(a9)
be=2
*_i32(a,uint32(Z+ba<<(uint(be)%32)+aC<<(uint(be)%32)))=a7
bf=ab+1
if bf!=96{ab=bf
goto aA
}
dq= *_i32(a,uint32(l0)+92)
dr= *_i32(a,uint32(l0)+40)
aD=dr
aE=dq
goto as
aB:bd=0
goto aC
at:bl=bg
goto au
av:aF=bl
goto aw
ay:dt= *_i32(a,uint32(l0)+4)
du= *_i32(a,uint32(l0)+36)
F=ad
aD:bp=aa+F&7<<2
bq= *_i32(a,uint32(bp))
eb= *_i64(a,uint32(l0)+80)
ec= *_i64(a,uint32(F+(dt+8)))
ed=int64(uint64(eb^ec*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-du))%64))
*_u32(a,uint32(bp))=uint32(ed)
br=int32(uint32(bq)>>4)&268435440
aI=aG+br
bs=15
dv=int32(*_u8(a,uint32(aI)))
bt=(dv-1)&bs
if bt!=0{goto aE
}
bu=bs
aF:aJ=bu+bt
*_u8(a,uint32(aI))=uint8(aJ)
*_u8(a,uint32(aI+aJ))=uint8(bq)
bv=2
*_i32(a,uint32(aH+br<<(uint(bv)%32)+aJ<<(uint(bv)%32)))=F
bw=F+1
if uint32(bw)<uint32(b){F=bw
goto aD
}
goto az
aE:bu=0
goto aF
y:K=0
aj=bA
goto b
z:bM=b-bL
goto A
B:bN=ay
goto C
E:bS= *_i32(a,uint32(bC+bR<<2))
if uint32(bS)<uint32(bN){K=I
aj=ah
goto b
}
*_i32(a,uint32(W+I<<2))=bS
bT=1
ai=I+bT
J=ah-bT
goto F
G:bU=bz<<(uint(X-az)%32)
goto H
I:bX=0
goto J
o:if uint32(l2-1)<=uint32(n){o=n
aP=L
goto p
}
dE=int32(*_u16(a,uint32(L)))
dF=int32(*_u16(a,uint32(n)))
if dE!=dF{o=n
aP=L
goto p
}
ca=2
o=n+ca
aP=L+ca
p:if uint32(o)<uint32(l2){goto aG
}
cb=o
aH:p=cb-l1
goto g
L:n=l1
L=aN
goto o
M:ak=0
aI:b6=ak+(aM+(c+b0))
aO=ak+(l1+b0)
if uint32(b2)<=uint32(aO){n=aO
L=b6
goto o
}
b7=ak+4
b8= *_i32(a,uint32(b6))
b9= *_i32(a,uint32(aO))
if b8==b9{ak=b7
goto aI
}
p=int32(uint32(base.I32_ctz(b9^b8))>>3)+b7
goto g
aG:dG=int32(*_u8(a,uint32(aP)))
dH=int32(*_u8(a,uint32(o)))
cb=o+base.B2i32(dG==dH)
goto aH
N:aZ=am
cG=0
goto aa
O:aS=aR
goto P
R:V=O
goto a
aJ:i=int32(uint32(base.I32_ctz(cj^ck))>>3)
goto j
S:ao=ch
goto T
U:cj= *_i32(a,uint32(P))
ck= *_i32(a,uint32(f))
if cj!=ck{goto aJ
}
df=8
q=0
aK:cl=q+(l1+df)
if uint32(ci)<=uint32(cl){goto aL
}
cm=q+4
cn= *_i32(a,uint32(q+(aV+df)))
co= *_i32(a,uint32(cl))
if cn==co{q=cm
goto aK
}
i=int32(uint32(base.I32_ctz(co^cn))>>3)+cm
goto j
aL:cp=4
Q=P+q+cp
r=f+q+cp
goto V
W:dO=int32(*_u8(a,uint32(aW)))
dP=int32(*_u8(a,uint32(s)))
cr=s+base.B2i32(dO==dP)
goto X
Y:ap=f+i
cs=l2-3
if uint32(cs)<=uint32(ap){goto aM
}
ct= *_i32(a,uint32(e))
cu= *_i32(a,uint32(ap))
if ct!=cu{goto aN
}
cv=4
cw=f+i
t=0
aO:cx=cw+cv+t
if uint32(cs)<=uint32(cx){goto aP
}
cy=t+4
cz= *_i32(a,uint32(t+(e+cv)))
cA= *_i32(a,uint32(cx))
if cz==cA{t=cy
goto aO
}
aY=int32(uint32(base.I32_ctz(cz^cA))>>3)+cy
q:cE=aY+i
goto Z
aN:aY=int32(uint32(base.I32_ctz(ct^cu))>>3)
goto q
c:if uint32(v)<uint32(l2){goto aQ
}
cD=v
aR:aY=cD-ap
goto q
r:if uint32(l2-1)<=uint32(u){aX=R
v=u
goto c
}
dQ=int32(*_u16(a,uint32(R)))
dR=int32(*_u16(a,uint32(u)))
if dQ!=dR{aX=R
v=u
goto c
}
cC=2
aX=R+cC
v=u+cC
goto c
aM:R=e
u=ap
goto r
aP:cB=4
R=e+t+cB
u=cw+t+cB
goto r
aQ:dS=int32(*_u8(a,uint32(aX)))
dT=int32(*_u8(a,uint32(v)))
cD=v+base.B2i32(dS==dT)
goto aR
ab:w=cH
goto ac
ad:cK=0
aS:cL=cK+4
if w&252!=cL{cK=cL
goto aS
}
if cJ==0{goto ag
}
goto ae
aT:j=int32(uint32(base.I32_ctz(cS^cT))>>3)
goto m
ai:at=cQ
goto aj
ak:cS= *_i32(a,uint32(S))
cT= *_i32(a,uint32(g))
if cS!=cT{goto aT
}
dg=8
x=0
aU:cU=x+(l1+dg)
if uint32(cR)<=uint32(cU){goto aV
}
cV=x+4
cW= *_i32(a,uint32(x+(a1+dg)))
cX= *_i32(a,uint32(cU))
if cW==cX{x=cV
goto aU
}
j=int32(uint32(base.I32_ctz(cX^cW))>>3)+cV
goto m
aV:cY=4
T=S+x+cY
y=g+x+cY
goto al
am:dY=int32(*_u8(a,uint32(a2)))
dZ=int32(*_u8(a,uint32(z)))
c0=z+base.B2i32(dY==dZ)
goto an
ao:au=g+j
c1=l2-3
if uint32(c1)<=uint32(au){goto aW
}
c2= *_i32(a,uint32(e))
c3= *_i32(a,uint32(au))
if c2!=c3{goto aX
}
c4=4
c5=g+j
A=0
aY:c6=c5+c4+A
if uint32(c1)<=uint32(c6){goto aZ
}
c7=A+4
c8= *_i32(a,uint32(A+(e+c4)))
c9= *_i32(a,uint32(c6))
if c8==c9{A=c7
goto aY
}
a4=int32(uint32(base.I32_ctz(c8^c9))>>3)+c7
s:dd=a4+j
goto ap
aX:a4=int32(uint32(base.I32_ctz(c2^c3))>>3)
goto s
d:if uint32(C)<uint32(l2){goto a0
}
dc=C
a1:a4=dc-au
goto s
t:if uint32(l2-1)<=uint32(B){a3=U
C=B
goto d
}
d0=int32(*_u16(a,uint32(U)))
d1=int32(*_u16(a,uint32(B)))
if d0!=d1{a3=U
C=B
goto d
}
db=2
a3=U+db
C=B+db
goto d
aW:U=e
B=au
goto t
aZ:da=4
U=e+A+da
B=c5+A+da
goto t
a0:d2=int32(*_u8(a,uint32(a3)))
d3=int32(*_u8(a,uint32(C)))
dc=C+base.B2i32(d2==d3)
goto a1
}
func Fn14927(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var dV,g,bE,bF,b,i,e,f,bG,J,dW,aX,al,am,aY,dX int32
var K,bH,bI,bJ,bK,c,d,l,aZ,bL,bM,a0,bN,aF,a1,bO int32
var dY,bP,an,dZ,d0,bQ,a2,d1,q,ao,a3,bR,aG,bS,bT,bU int32
var L,bV,bW,bX,bY,bZ,ap,N,d2,d3,b0,a4,O,d4,d5,b1 int32
var z,aH,b2,b3,b4,b5,b6,P,b7,b8,b9,ca,cb,aq,Q,d6 int32
var d7,cc,a5,R,d8,d9,cd,a6,ce,r,ea,eb,ec,A,ed,aI int32
var a7,ee,a8,cf,s,t,u,B,a9,S,cg,ba,ch,ef,ci,eg int32
var aJ,eh,bb,ei,cj,v,ck,ar,bc,cl,aK,cm,cn,co,T,cp int32
var cq,cr,cs,ct,as,U,ej,ek,cu,bd,V,el,em,cv,C,aL int32
var cw,cx,cy,cz,cA,W,cB,cC,cD,cE,cF,at,X,en,eo,cG int32
var be,Y,ep,eq,cH,bf,bg,cI,cJ,n,o,w,er,es,et,Z int32
var bh,cK,cL,cM,D,E,p,cN,aM,eu,bi,bj,au,aN,bk,ev int32
var ew,cO,cP,cQ,aO,aP,bl,x,bm,bn,F,G,aQ,av,aa,cR int32
var cS,cT,cU,cV,cW,aw,ab,cX,cY,cZ,c0,ac,bo,c1,bp,bq int32
var c2,ex,br,c3,c4,c5,c6,c7,j,k,ey,c8,ez,c9,eA,da int32
var eB,db,eC,dc,eD,dd,eE,de,eF,df,dg,eG,bs,eH,dh,eI int32
var eJ,H,di,eK,dj,aR,eL,h,bt,dk,bu,ad,bv,aS,bw,aT int32
var bx,dl,eM,dm,ax,eN,eO,dn,by,eP,do,y,ay,bz,dp,aU int32
var dq,dr,ds,ae,dt,du,dv,dw,dx,az,af,eQ,eR,dy,bA,ag int32
var eS,eT,dz,I,aV,dA,dB,dC,dD,dE,ah,dF,dG,dH,dI,dJ int32
var aA,ai,eU,eV,dK,bB,aj,eW,eX,dL,bC,bD,dM,eY,ak,dN int32
var eZ,dO,e0,dP,aW,aB,aC,aD,aE,dQ,dR,dS,dT,dU int32
var e1,e2,e3,e4,e5,e6,e7,e8,e9,fa,fb,fc,fd,fe,ff,fg int64
_,_,_,_,_=d0,ed,eh,eu,eO
dV=m.G0
g=dV-16
m.G0=g
bE= *_i32(a,uint32(l2)+4)
bF= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
b=l3+l4
i= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l0)+12)
f=i+e
bG=base.B2i32(l3==f)
if bG<l4-8{goto A
}
dQ=l3
dR=bF
dS=bE
B: *_i32(a,uint32(l2)+4)=dS
*_i32(a,uint32(l2))=dR
m.G0=g+16
return b-dQ
A:J= *_i32(a,uint32(l0)+8)
dW= *_i32(a,uint32(l0)+16)
aX=e+J
al=b-8
am=b-32
aY=1
dX= *_i32(a,uint32(l0)+184)
K=aY<<(uint(dX)%32)
bH=4
bI= *_i32(a,uint32(l0)+200)
if uint32(bI)<=uint32(bH){goto C
}
bJ=bI
D:bK=bJ-4
c=l3
d=l3+bG
l=bF
aZ=bE
E:bL=1
bM=d+bL
a0=0
bN=d-i
aF=bN+bL
a1= *_i32(a,uint32(l0)+16)
if uint32(K)<uint32(aF-a1){goto F
}
bO=a1
G:dY= *_i32(a,uint32(l0)+24)
if dY!=0{goto H
}
bP=bO
I:if uint32(aF-bP)<uint32(l){r=a0
goto b
}
an=aF-l
if 4294967292<uint32(an-e){r=a0
goto b
}
dZ= *_i32(a,uint32(bM))
d0=base.B2i32(uint32(an)<uint32(e))
if uint32(an)<uint32(e){goto J
}
bQ=i
K:a2=bQ+an
d1= *_i32(a,uint32(a2))
if dZ!=d1{r=a0
goto b
}
q=d+5
ao=a2+4
if uint32(an)<uint32(e){goto L
}
a3=b
M:bR=q+(a3-ao)
if uint32(bR)<uint32(b){goto N
}
aG=b
O:bS=aG-3
if uint32(q)<uint32(bS){goto P
}
ap=ao
N=q
Q:if uint32(aG-1)<=uint32(N){a4=ap
O=N
goto l
}
d2=int32(*_u16(a,uint32(ap)))
d3=int32(*_u16(a,uint32(N)))
if d2!=d3{a4=ap
O=N
goto l
}
b0=2
a4=ap+b0
O=N+b0
l:if uint32(O)<uint32(aG){goto R
}
b1=O
S:z=b1-q
m:if a3==z+ao{goto T
}
ce=z
U:r=ce+4
b: *_i32(a,uint32(g)+12)=999999999
switch bK{case 0:goto V
case 1:goto W
default:}
ec=Fn14916(m,l0,d,b,g+12)
a=m.M
A=ec
n:ed=base.B2i32(uint32(r)<uint32(A))
if uint32(r)<uint32(A){goto X
}
aI=r
Y:if 4<=uint32(aI){goto Z
}
dh=d-c
*_i32(a,uint32(l0)+220)=base.B2i32(2303<uint32(dh))
aB=c
aC=d+int32(uint32(dh)>>8)+1
aD=l
aE=aZ
c:if uint32(aC)<uint32(al){c=aB
d=aC
l=aD
aZ=aE
goto E
}
dQ=aB
dR=aD
dS=aE
goto B
C:bJ=bH
goto D
F:bO=aF-K
goto G
H:bP=a1
goto I
J:bQ=J
goto K
L:a3=aX
goto M
aa:z=int32(uint32(base.I32_ctz(bT^bU))>>3)
goto m
N:aG=bR
goto O
P:bT= *_i32(a,uint32(ao))
bU= *_i32(a,uint32(q))
if bT!=bU{goto aa
}
L=0
ab:bV=L+(d+9)
if uint32(bS)<=uint32(bV){goto ac
}
bW=L+4
bX= *_i32(a,uint32(L+(a2+8)))
bY= *_i32(a,uint32(bV))
if bX==bY{L=bW
goto ab
}
z=int32(uint32(base.I32_ctz(bY^bX))>>3)+bW
goto m
ac:bZ=4
ap=ao+L+bZ
N=q+L+bZ
goto Q
R:d4=int32(*_u8(a,uint32(a4)))
d5=int32(*_u8(a,uint32(O)))
b1=O+base.B2i32(d4==d5)
goto S
T:aH=q+z
b2=b-3
if uint32(b2)<=uint32(aH){goto ad
}
b3= *_i32(a,uint32(f))
b4= *_i32(a,uint32(aH))
if b3!=b4{goto ae
}
b5=4
b6=q+z
P=0
af:b7=b6+b5+P
if uint32(b2)<=uint32(b7){goto ag
}
b8=P+4
b9= *_i32(a,uint32(P+(f+b5)))
ca= *_i32(a,uint32(b7))
if b9==ca{P=b8
goto af
}
a6=int32(uint32(base.I32_ctz(b9^ca))>>3)+b8
o:ce=a6+z
goto U
ae:a6=int32(uint32(base.I32_ctz(b3^b4))>>3)
goto o
d:if uint32(R)<uint32(b){goto ah
}
cd=R
ai:a6=cd-aH
goto o
p:if uint32(b-1)<=uint32(Q){a5=aq
R=Q
goto d
}
d6=int32(*_u16(a,uint32(aq)))
d7=int32(*_u16(a,uint32(Q)))
if d6!=d7{a5=aq
R=Q
goto d
}
cc=2
a5=aq+cc
R=Q+cc
goto d
ad:aq=f
Q=aH
goto p
ag:cb=4
aq=f+P+cb
Q=b6+P+cb
goto p
ah:d8=int32(*_u8(a,uint32(a5)))
d9=int32(*_u8(a,uint32(R)))
cd=R+base.B2i32(d8==d9)
goto ai
e: *_i32(a,uint32(H))=E
*_u16(a,uint32(H)+4)=uint16(F)
di=bl-3
if 65536<=uint32(di){goto aj
}
ak: *_u16(a,uint32(H)+6)=uint16(di)
dj=H+8
*_i32(a,uint32(l1)+4)=dj
aR=bl+x
eL= *_i32(a,uint32(l0)+220)
if eL!=0{goto al
}
am:if uint32(al)<uint32(aR){goto an
}
bt=aR
bu=dj
bv=bn
bw=bm
h=bt
dk=bu
ad=bv
aS=bw
ao:aT=h-i
bx= *_i32(a,uint32(l0)+16)
if uint32(K)<uint32(aT-bx){goto ap
}
dl=bx
aq:eM= *_i32(a,uint32(l0)+24)
if eM!=0{goto ar
}
dm=dl
as:if uint32(aT-dm)<uint32(ad){goto f
}
ax=aT-ad
if 4294967292<uint32(ax-e){goto f
}
eN= *_i32(a,uint32(h))
eO=base.B2i32(uint32(ax)<uint32(e))
if uint32(ax)<uint32(e){goto at
}
dn=i
au:by=dn+ax
eP= *_i32(a,uint32(by))
if eN!=eP{goto f
}
do=4
y=h+do
ay=by+do
if uint32(ax)<uint32(e){goto av
}
bz=b
aw:dp=y+(bz-ay)
if uint32(dp)<uint32(b){goto ax
}
aU=b
ay:dq=aU-3
if uint32(y)<uint32(dq){goto az
}
az=ay
af=y
aA:if uint32(aU-1)<=uint32(af){bA=az
ag=af
goto q
}
eQ=int32(*_u16(a,uint32(az)))
eR=int32(*_u16(a,uint32(af)))
if eQ!=eR{bA=az
ag=af
goto q
}
dy=2
bA=az+dy
ag=af+dy
q:if uint32(ag)<uint32(aU){goto aB
}
dz=ag
aC:I=dz-y
r:if bz==I+ay{goto aD
}
bD=I
aE:if uint32(h)<=uint32(am){goto aF
}
ak=dk
aG:dN=1
*_i32(a,uint32(ak))=dN
eZ=0
*_u16(a,uint32(ak)+4)=uint16(eZ)
dO=bD+dN
if 65536<=uint32(dO){goto aH
}
aI: *_u16(a,uint32(ak)+6)=uint16(dO)
dP=ak+8
*_i32(a,uint32(l1)+4)=dP
aW=h+bD+4
if uint32(aW)<=uint32(al){bt=aW
bu=dP
bv=aS
bw=ad
h=bt
dk=bu
ad=bv
aS=bw
goto ao
}
aB=aW
aC=aW
aD=ad
aE=aS
goto c
s:eI= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=eI+F
eJ= *_i32(a,uint32(l1)+4)
H=eJ
goto e
W:eb=Fn14915(m,l0,d,b,g+12)
a=m.M
A=eb
goto n
V:ea=Fn14914(m,l0,d,b,g+12)
a=m.M
A=ea
goto n
X:aI=A
goto Y
Z:if uint32(r)<uint32(A){goto aJ
}
a7=bM
aK:ee= *_i32(a,uint32(g)+12)
if uint32(r)<uint32(A){goto aL
}
a8=1
aM:if uint32(al)<=uint32(d){D=aI
E=a8
p=a7
goto g
}
cf=d+(0-i)-l
s=0
t=aI
u=a8
B=a7
aN:a9=d+s
S=a9+1
if u==0{goto aO
}
cg=s+bN
ba= *_i32(a,uint32(l0)+16)
if uint32(K)<uint32(cg-ba+1){goto aP
}
ch=ba
aQ:ef= *_i32(a,uint32(l0)+24)
if ef!=0{goto aR
}
ci=ch
aS:if uint32(cg-ci+1)<uint32(l){n=t
o=u
w=B
goto a
}
if 4294967292<uint32(s+(d+(aY-f)-l)){n=t
o=u
w=B
goto a
}
eg= *_i32(a,uint32(S))
aJ=s+cf
eh=base.B2i32(uint32(aJ+1)<uint32(e))
if uint32(aJ+1)<uint32(e){goto aT
}
bb=i
aU:ei= *_i32(a,uint32(aJ+bb+1))
if eg!=ei{n=t
o=u
w=B
goto a
}
cj=5
v=a9+cj
ck=bb+cf+s
ar=ck+cj
if uint32(aJ+1)<uint32(e){goto aV
}
bc=b
aW:cl=v+(bc-ar)
if uint32(cl)<uint32(b){goto aX
}
aK=b
aY:cm=aK-3
if uint32(v)<uint32(cm){goto aZ
}
as=ar
U=v
a0:if uint32(aK-1)<=uint32(U){bd=as
V=U
goto t
}
ej=int32(*_u16(a,uint32(as)))
ek=int32(*_u16(a,uint32(U)))
if ej!=ek{bd=as
V=U
goto t
}
cu=2
bd=as+cu
V=U+cu
t:if uint32(V)<uint32(aK){goto a1
}
cv=V
a2:C=cv-v
u:if bc==C+ar{goto a3
}
bg=C
a4:if 4294967291<uint32(bg){n=t
o=u
w=B
goto a
}
cI=3
cJ=bg+4
if cJ*cI<=base.I32_clz(u)+t*cI-30{n=t
o=u
w=B
goto a
}
n=cJ
o=1
w=S
a: *_i32(a,uint32(g)+8)=999999999
switch bK{case 0:goto a5
case 1:goto a6
default:}
et=Fn14916(m,l0,S,b,g+8)
a=m.M
Z=et
v:if uint32(Z)<4{D=n
E=o
p=w
goto g
}
bh= *_i32(a,uint32(g)+8)
cK=2
if base.I32_clz(bh)+Z<<(uint(cK)%32)-31<=base.I32_clz(o)+n<<(uint(cK)%32)-27{D=n
E=o
p=w
goto g
}
cL=s+1
cM=d+cL
if uint32(cM)<uint32(al){s=cL
t=Z
u=bh
B=S
goto aN
}
D=Z
E=bh
p=cM
g:if uint32(E)<4{goto a7
}
if uint32(p)<=uint32(c){aO=D
aP=p
goto h
}
cN=p-(E+i)
aM=cN+3
eu=base.B2i32(uint32(aM)<uint32(e))
if uint32(aM)<uint32(e){goto a8
}
bi=i
a9:if uint32(aM)<uint32(e){goto ba
}
bj=f
bb:if uint32(bi+aM)<=uint32(bj){aO=D
aP=p
goto h
}
au=p-1
aN=cN+bi+2
bk=D
bc:ev=int32(*_u8(a,uint32(au)))
ew=int32(*_u8(a,uint32(aN)))
if ev!=ew{goto bd
}
cO=1
cP=au-cO
cQ=bk+cO
if uint32(c)<uint32(au){goto be
}
bf:aO=cQ
aP=cP+1
h:bl=aO
x=aP
bm=E-3
bn=l
bg:F=x-c
G= *_i32(a,uint32(l1)+12)
if uint32(x)<=uint32(am){goto bh
}
if uint32(c)<=uint32(am){goto bi
}
ac=c
bo=G
bj:if uint32(x)<=uint32(ac){goto i
}
c1=(x-ac)&7
if c1==0{goto bk
}
bp=ac
bq=bo
c2=c1
bl:ex=int32(*_u8(a,uint32(bp)))
*_u8(a,uint32(bq))=uint8(ex)
br=1
c3=bq+br
c4=bp+br
c5=c2-br
if c5!=0{bp=c4
bq=c3
c2=c5
goto bl
}
c6=c4
c7=c3
bm:if 4294967288<uint32(ac-x){goto i
}
j=c6
k=c7
bn:ey=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(k))=uint8(ey)
c8=1
ez=int32(*_u8(a,uint32(j+c8)))
*_u8(a,uint32(k+c8))=uint8(ez)
c9=2
eA=int32(*_u8(a,uint32(j+c9)))
*_u8(a,uint32(k+c9))=uint8(eA)
da=3
eB=int32(*_u8(a,uint32(j+da)))
*_u8(a,uint32(k+da))=uint8(eB)
db=4
eC=int32(*_u8(a,uint32(j+db)))
*_u8(a,uint32(k+db))=uint8(eC)
dc=5
eD=int32(*_u8(a,uint32(j+dc)))
*_u8(a,uint32(k+dc))=uint8(eD)
dd=6
eE=int32(*_u8(a,uint32(j+dd)))
*_u8(a,uint32(k+dd))=uint8(eE)
de=7
eF=int32(*_u8(a,uint32(j+de)))
*_u8(a,uint32(k+de))=uint8(eF)
df=8
dg=j+df
if dg!=x{j=dg
k=k+df
goto bn
}
i:eG= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=eG+F
bs= *_i32(a,uint32(l1)+4)
if uint32(F)<65536{H=bs
goto e
}
*_i32(a,uint32(l1)+36)=1
eH= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(bs-eH)>>3
H=bs
goto e
aJ:a7=d
goto aK
aL:a8=ee
goto aM
aO:n=t
o=0
w=B
goto a
aP:ch=s+(d+(aY-int32(int64(K)+int64(i))))
goto aQ
aR:ci=ba
goto aS
aT:bb=J
goto aU
aV:bc=aX
goto aW
bo:C=int32(uint32(base.I32_ctz(cn^co))>>3)
goto u
aX:aK=cl
goto aY
aZ:cn= *_i32(a,uint32(ar))
co= *_i32(a,uint32(v))
if cn!=co{goto bo
}
dT=9
T=0
bp:cp=T+(a9+dT)
if uint32(cm)<=uint32(cp){goto bq
}
cq=T+4
cr= *_i32(a,uint32(T+(ck+dT)))
cs= *_i32(a,uint32(cp))
if cr==cs{T=cq
goto bp
}
C=int32(uint32(base.I32_ctz(cs^cr))>>3)+cq
goto u
bq:ct=4
as=ar+T+ct
U=v+T+ct
goto a0
a1:el=int32(*_u8(a,uint32(bd)))
em=int32(*_u8(a,uint32(V)))
cv=V+base.B2i32(el==em)
goto a2
a3:aL=v+C
cw=b-3
if uint32(cw)<=uint32(aL){goto br
}
cx= *_i32(a,uint32(f))
cy= *_i32(a,uint32(aL))
if cx!=cy{goto bs
}
cz=4
cA=v+C
W=0
bt:cB=cA+cz+W
if uint32(cw)<=uint32(cB){goto bu
}
cC=W+4
cD= *_i32(a,uint32(W+(f+cz)))
cE= *_i32(a,uint32(cB))
if cD==cE{W=cC
goto bt
}
bf=int32(uint32(base.I32_ctz(cD^cE))>>3)+cC
w:bg=bf+C
goto a4
bs:bf=int32(uint32(base.I32_ctz(cx^cy))>>3)
goto w
j:if uint32(Y)<uint32(b){goto bv
}
cH=Y
bw:bf=cH-aL
goto w
x:if uint32(b-1)<=uint32(X){be=at
Y=X
goto j
}
en=int32(*_u16(a,uint32(at)))
eo=int32(*_u16(a,uint32(X)))
if en!=eo{be=at
Y=X
goto j
}
cG=2
be=at+cG
Y=X+cG
goto j
br:at=f
X=aL
goto x
bu:cF=4
at=f+W+cF
X=cA+W+cF
goto x
bv:ep=int32(*_u8(a,uint32(be)))
eq=int32(*_u8(a,uint32(Y)))
cH=Y+base.B2i32(ep==eq)
goto bw
a6:es=Fn14915(m,l0,S,b,g+8)
a=m.M
Z=es
goto v
a5:er=Fn14914(m,l0,S,b,g+8)
a=m.M
Z=er
goto v
a7:bl=D
x=p
bm=l
bn=aZ
goto bg
a8:bi=J
goto a9
ba:bj=J+dW
goto bb
bd:aO=bk
aP=au+1
goto h
be:if uint32(bj)<uint32(aN){au=cP
aN=aN-1
bk=cQ
goto bc
}
goto bf
bh:e1= *_i64(a,uint32(c))
e2= *_i64(a,uint32(c)+8)
*_i64(a,uint32(G)+8)=e2
*_i64(a,uint32(G))=e1
if uint32(F)<17{goto s
}
e3= *_i64(a,uint32(c)+16)
aQ= *_i32(a,uint32(l1)+12)
e4= *_i64(a,uint32(c)+24)
*_i64(a,uint32(aQ)+24)=e4
*_i64(a,uint32(aQ)+16)=e3
if uint32(F)<33{goto s
}
av=c+48
aa=aQ+32
bx:cR=16
cS=av-cR
e5= *_i64(a,uint32(cS))
e6= *_i64(a,uint32(cS)+8)
*_i64(a,uint32(aa)+8)=e6
*_i64(a,uint32(aa))=e5
e7= *_i64(a,uint32(av))
e8= *_i64(a,uint32(av)+8)
*_i64(a,uint32(aa+24))=e8
*_i64(a,uint32(aa+cR))=e7
cT=32
cU=aa+cT
if uint32(cU)<uint32(aQ+F){av=av+cT
aa=cU
goto bx
}
goto i
bi:e9= *_i64(a,uint32(c))
fa= *_i64(a,uint32(c)+8)
*_i64(a,uint32(G)+8)=fa
*_i64(a,uint32(G))=e9
cV=am-c
cW=G+cV
if 17<=uint32(cV){goto by
}
bz:ac=am
bo=cW
goto bj
by:aw=c+32
ab=G+16
bA:cX=16
cY=aw-cX
fb= *_i64(a,uint32(cY))
fc= *_i64(a,uint32(cY)+8)
*_i64(a,uint32(ab)+8)=fc
*_i64(a,uint32(ab))=fb
fd= *_i64(a,uint32(aw))
fe= *_i64(a,uint32(aw)+8)
*_i64(a,uint32(ab+24))=fe
*_i64(a,uint32(ab+cX))=fd
cZ=32
c0=ab+cZ
if uint32(c0)<uint32(cW){aw=aw+cZ
ab=c0
goto bA
}
goto bz
bk:c6=ac
c7=bo
goto bm
aj: *_i32(a,uint32(l1)+36)=2
eK= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(H-eK)>>3
goto ak
al: *_i32(a,uint32(l0)+220)=0
goto am
an:aB=aR
aC=aR
aD=bm
aE=bn
goto c
bB:aB=h
aC=h
aD=aS
aE=ad
goto c
f:goto bB
ap:dl=aT-K
goto aq
ar:dm=bx
goto as
at:dn=J
goto au
av:bz=aX
goto aw
bC:I=int32(uint32(base.I32_ctz(dr^ds))>>3)
goto r
ax:aU=dp
goto ay
az:dr= *_i32(a,uint32(ay))
ds= *_i32(a,uint32(y))
if dr!=ds{goto bC
}
dU=8
ae=0
bD:dt=ae+(h+dU)
if uint32(dq)<=uint32(dt){goto bE
}
du=ae+4
dv= *_i32(a,uint32(ae+(by+dU)))
dw= *_i32(a,uint32(dt))
if dv==dw{ae=du
goto bD
}
I=int32(uint32(base.I32_ctz(dw^dv))>>3)+du
goto r
bE:dx=4
az=ay+ae+dx
af=y+ae+dx
goto aA
aB:eS=int32(*_u8(a,uint32(bA)))
eT=int32(*_u8(a,uint32(ag)))
dz=ag+base.B2i32(eS==eT)
goto aC
aD:aV=y+I
dA=b-3
if uint32(dA)<=uint32(aV){goto bF
}
dB= *_i32(a,uint32(f))
dC= *_i32(a,uint32(aV))
if dB!=dC{goto bG
}
dD=4
dE=y+I
ah=0
bH:dF=dE+dD+ah
if uint32(dA)<=uint32(dF){goto bI
}
dG=ah+4
dH= *_i32(a,uint32(ah+(f+dD)))
dI= *_i32(a,uint32(dF))
if dH==dI{ah=dG
goto bH
}
bC=int32(uint32(base.I32_ctz(dH^dI))>>3)+dG
y:bD=bC+I
goto aE
bG:bC=int32(uint32(base.I32_ctz(dB^dC))>>3)
goto y
k:if uint32(aj)<uint32(b){goto bJ
}
dL=aj
bK:bC=dL-aV
goto y
z:if uint32(b-1)<=uint32(ai){bB=aA
aj=ai
goto k
}
eU=int32(*_u16(a,uint32(aA)))
eV=int32(*_u16(a,uint32(ai)))
if eU!=eV{bB=aA
aj=ai
goto k
}
dK=2
bB=aA+dK
aj=ai+dK
goto k
bF:aA=f
ai=aV
goto z
bI:dJ=4
aA=f+ah+dJ
ai=dE+ah+dJ
goto z
bJ:eW=int32(*_u8(a,uint32(bB)))
eX=int32(*_u8(a,uint32(aj)))
dL=aj+base.B2i32(eW==eX)
goto bK
aF:ff= *_i64(a,uint32(h))
dM= *_i32(a,uint32(l1)+12)
fg= *_i64(a,uint32(h)+8)
*_i64(a,uint32(dM)+8)=fg
*_i64(a,uint32(dM))=ff
eY= *_i32(a,uint32(l1)+4)
ak=eY
goto aG
aH: *_i32(a,uint32(l1)+36)=2
e0= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(ak-e0)>>3
goto aI
}
func Fn15012(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aw,q,b,ax,r,ay,z,b5,n,az,b6,b7,b8,aA,b9,ca int32
var aB,cb,aC,cc,cd,ce,aD,cf,cg,Q,aE,R,aF,ch,S,aG int32
var ci,cj,aH,aI,aJ,ck,g,h,cl,cm,cn,co,cp,cq,cr,cs int32
var ct,cu,cv,cw,cx,cy,T,U,aK,aL,aM,V,f,d,i,W int32
var X,Y,cz,aN,A,aO,u,Z,aP,k,aQ,e,B,aR,aS,aT int32
var aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9 int32
var ba,bb,bc,bd,be,bf,bg,bh,bi,bj,C,bk,bl,bm,bn,bo int32
var bp,bq,br,bs,bt,bu,bv,cA,D,E,bw,aa,bx,by,cB,bz int32
var F,bA,bB,cC,cD,ab,ac,bC,ad,bD,bE,cE,j,s,G,H int32
var I,J,bF,bG,cF,ae,bH,bI,bJ,v,bK,K,af,bL,ag,w int32
var o,L,bM,N,bN,cG,cH,ah,ai,aj,ak,al,x,bO,bP,bQ int32
var t,am,bR,cI,bS,p,O,bT,cJ,cK,l,an,y,bU,bV,ao int32
var bW,ap,cL,bX,bY,bZ,aq,b0,ar,b1,as,b2,at,au,b3,cM int32
var av,cN,cO,cP,b4,c int32
var P int64
aw=0
q=m.G0
b=q+ -64
P=0
*_i64(a,uint32(b)+32)=P
*_i64(a,uint32(b)+40)=P
*_i64(a,uint32(b)+48)=P
*_i64(a,uint32(b)+56)=P
if l2!=0{goto h
}
ck= *_i32(a,uint32(l4))
g=ck
i:h=0
cl=int32(*_u16(a,uint32(b)+60))
if cl!=0{goto j
}
cm=int32(*_u16(a,uint32(b)+58))
if cm!=0{goto k
}
cn=int32(*_u16(a,uint32(b)+56))
if cn!=0{goto l
}
co=int32(*_u16(a,uint32(b)+54))
if co!=0{goto m
}
cp=int32(*_u16(a,uint32(b)+52))
if cp!=0{goto n
}
cq=int32(*_u16(a,uint32(b)+50))
if cq!=0{goto o
}
cr=int32(*_u16(a,uint32(b)+48))
if cr!=0{goto p
}
cs=int32(*_u16(a,uint32(b)+46))
if cs!=0{goto q
}
ct=int32(*_u16(a,uint32(b)+44))
if ct!=0{goto r
}
cu=int32(*_u16(a,uint32(b)+42))
if cu!=0{goto s
}
cv=int32(*_u16(a,uint32(b)+40))
if cv!=0{goto t
}
cw=int32(*_u16(a,uint32(b)+38))
if cw!=0{goto u
}
cx=int32(*_u16(a,uint32(b)+36))
if cx!=0{goto v
}
cy=int32(*_u16(a,uint32(b)+34))
if cy!=0{goto w
}
U= *_i32(a,uint32(l3))
aK=4
*_i32(a,uint32(l3))=U+aK
aL=320
*_u16(a,uint32(U))=uint16(aL)
aM=0
*_u16(a,uint32(U)+2)=uint16(aM)
V= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=V+aK
*_u16(a,uint32(V)+2)=uint16(aM)
*_u16(a,uint32(V))=uint16(aL)
b4=1
x: *_i32(a,uint32(l4))=b4
c=0
a:return c
e:e= -1
B=int32(*_u16(a,uint32(b)+34))
if 2<uint32(B){c=e
goto a
}
aR=int32(*_u16(a,uint32(b)+36))
aS=(4-B<<1)&65534-aR
if aS<0{c=e
goto a
}
aT=int32(*_u16(a,uint32(b)+38))
aU=aS<<1-aT
if aU<0{c=e
goto a
}
aV=int32(*_u16(a,uint32(b)+40))
aW=aU<<1-aV
if aW<0{c=e
goto a
}
aX=int32(*_u16(a,uint32(b)+42))
aY=aW<<1-aX
if aY<0{c=e
goto a
}
aZ=int32(*_u16(a,uint32(b)+44))
a0=aY<<1-aZ
if a0<0{c=e
goto a
}
a1=int32(*_u16(a,uint32(b)+46))
a2=a0<<1-a1
if a2<0{c=e
goto a
}
a3=int32(*_u16(a,uint32(b)+48))
a4=a2<<1-a3
if a4<0{c=e
goto a
}
a5=int32(*_u16(a,uint32(b)+50))
a6=a4<<1-a5
if a6<0{c=e
goto a
}
a7=int32(*_u16(a,uint32(b)+52))
a8=a6<<1-a7
if a8<0{c=e
goto a
}
a9=int32(*_u16(a,uint32(b)+54))
ba=a8<<1-a9
if ba<0{c=e
goto a
}
bb=int32(*_u16(a,uint32(b)+56))
bc=ba<<1-bb
if bc<0{c=e
goto a
}
bd=int32(*_u16(a,uint32(b)+58))
be=bc<<1-bd
if be<0{c=e
goto a
}
bf=int32(*_u16(a,uint32(b)+60))
bg=be<<1-bf
if bg<0{c=e
goto a
}
bh=bg<<1
if uint32(bh)<uint32(Z){c=e
goto a
}
bi=0
if base.B2i32(l0==bi)|aQ!=0{goto y
}
bj=bi
z:if bj!=0{c=e
goto a
}
C=0
*_u16(a,uint32(b)+2)=uint16(C)
*_u16(a,uint32(b)+4)=uint16(B)
bk=B+aR
*_u16(a,uint32(b)+6)=uint16(bk)
bl=bk+aT
*_u16(a,uint32(b)+8)=uint16(bl)
bm=bl+aV
*_u16(a,uint32(b)+10)=uint16(bm)
bn=bm+aX
*_u16(a,uint32(b)+12)=uint16(bn)
bo=bn+aZ
*_u16(a,uint32(b)+14)=uint16(bo)
bp=bo+a1
*_u16(a,uint32(b)+16)=uint16(bp)
bq=bp+a3
*_u16(a,uint32(b)+18)=uint16(bq)
br=bq+a5
*_u16(a,uint32(b)+20)=uint16(br)
bs=br+a7
*_u16(a,uint32(b)+22)=uint16(bs)
bt=bs+a9
*_u16(a,uint32(b)+24)=uint16(bt)
bu=bt+bb
*_u16(a,uint32(b)+26)=uint16(bu)
bv=bu+bd
*_u16(a,uint32(b)+28)=uint16(bv)
cA=bv+bf
*_u16(a,uint32(b)+30)=uint16(cA)
if l2==C{goto c
}
if l2!=1{goto A
}
ac=C
B:bC=int32(*_u16(a,uint32(l1+ac<<1)))
if bC==0{goto c
}
ad=1
bD=b+bC<<(uint(ad)%32)
bE=int32(*_u16(a,uint32(bD)))
cE=bE+ad
*_u16(a,uint32(bD))=uint16(cE)
*_u16(a,uint32(l5+bE<<(uint(ad)%32)))=uint16(ac)
c:j=0
switch l0{case 0:goto C
case 1:goto D
case 2:goto E
default:s=j
G=j
H=j
I=j
J=j
}
d:bF=1
bG=bF<<(uint(k)%32)
cF= *_i32(a,uint32(l3))
ae=0
bH=ae
bI=aP
bJ=k
v=ae
bK=ae
K=cF
af=bG
bL= -1
F:ag=int32(1)<<(uint(bJ)%32)
w=bH
o=bI
L=bK
f:bM=1
N=int32(*_u16(a,uint32(l5+L<<(uint(bM)%32))))
if uint32(N+bM)<uint32(s){ah=N
ai=0
goto g
}
if uint32(N)<uint32(s){goto G
}
bN=(N-s)<<1
cG=int32(*_u16(a,uint32(G+bN)))
cH=int32(*_u8(a,uint32(bN+H)))
ah=cG
ai=cH
g:aj=2
ak=o-v
al=int32(-1)<<(uint(ak)%32)
x=K+(int32(uint32(w)>>(uint(v)%32))<<(uint(aj)%32)+int32(int64(ag)+int64(al))<<(uint(aj)%32))
bO=ag
H: *_u8(a,uint32(x))=uint8(ai)
*_u16(a,uint32(x+2))=uint16(ah)
*_u8(a,uint32(x+1))=uint8(ak)
bP=int32(int64(al)+int64(bO))
if bP!=0{x=x+al<<(uint(aj)%32)
bO=bP
goto H
}
bQ=1
t=bQ<<(uint(o-bQ)%32)
I:if t&w!=0{t=int32(uint32(t)>>1)
goto I
}
am=1
bR=q+ -32+o<<(uint(am)%32)
cI=int32(*_u16(a,uint32(bR)))
bS=cI-am
*_u16(a,uint32(bR))=uint16(bS)
if t!=0{goto J
}
p=0
K:O=L+1
if bS&65535==0{goto L
}
l=o
M:if uint32(l)<=uint32(k){w=p
o=l
L=O
goto f
}
an=p&(bG-bF)
if an==bL{w=p
o=l
L=O
goto f
}
if v!=0{goto N
}
y=k
O:bU=l-y
bV=int32(1)<<(uint(bU)%32)
if uint32(l)<uint32(u){goto P
}
b0=bV
ar=bU
Q:b1=1
as=b0+af
if I&base.B2i32(852<uint32(as))!=0{c=b1
goto a
}
if J&base.B2i32(592<uint32(as))!=0{c=b1
goto a
}
b2= *_i32(a,uint32(l3))
at=2
au=b2+an<<(uint(at)%32)
*_u8(a,uint32(au)+1)=uint8(k)
*_u8(a,uint32(au))=uint8(ar)
b3=K+ag<<(uint(at)%32)
cM=int32(uint32(b3-b2)>>(uint(at)%32))
*_u16(a,uint32(au)+2)=uint16(cM)
bH=p
bI=l
bJ=ar
v=y
bK=O
K=b3
af=as
bL=an
goto F
b:if uint32(f)<uint32(d){goto R
}
W=d
S:X=q+ -32|2
Y=1
T:cz=int32(*_u16(a,uint32(X)))
if cz!=0{A=Y
goto U
}
aN=Y+1
if d!=aN{X=X+2
Y=aN
goto T
}
A=d
U:if uint32(A)<uint32(W){goto V
}
aO=A
W:u=d
Z=i
aP=A
k=aO
aQ=1
goto e
h:ax=l2&3
if 4<=uint32(l2){goto X
}
aE=aw
Y:R=l1+aE<<1
aF=ax
Z:ch=int32(*_u16(a,uint32(R)))
S=1
aG=q+ -32+ch<<(uint(S)%32)
ci=int32(*_u16(a,uint32(aG)))
cj=ci+S
*_u16(a,uint32(aG))=uint16(cj)
aH=aF-S
if aH!=0{R=R+2
aF=aH
goto Z
}
aa:aI= *_i32(a,uint32(l4))
aJ=int32(*_u16(a,uint32(b)+62))
if aJ==0{g=aI
goto i
}
f=aI
d=15
i=aJ
goto b
X:r=l1
ay=aw
ab:z=q+ -32
b5=int32(*_u16(a,uint32(r)))
n=1
az=z+b5<<(uint(n)%32)
b6=int32(*_u16(a,uint32(az)))
b7=b6+n
*_u16(a,uint32(az))=uint16(b7)
b8=int32(*_u16(a,uint32(r+2)))
aA=z+b8<<(uint(n)%32)
b9=int32(*_u16(a,uint32(aA)))
ca=b9+n
*_u16(a,uint32(aA))=uint16(ca)
aB=4
cb=int32(*_u16(a,uint32(r+aB)))
aC=z+cb<<(uint(n)%32)
cc=int32(*_u16(a,uint32(aC)))
cd=cc+n
*_u16(a,uint32(aC))=uint16(cd)
ce=int32(*_u16(a,uint32(r+6)))
aD=z+ce<<(uint(n)%32)
cf=int32(*_u16(a,uint32(aD)))
cg=cf+n
*_u16(a,uint32(aD))=uint16(cg)
Q=ay+aB
if l2&-4!=Q{r=r+8
ay=Q
goto ab
}
if ax==0{goto aa
}
aE=Q
goto Y
j:f=g
d=14
i=h
goto b
k:f=g
d=13
i=h
goto b
l:f=g
d=12
i=h
goto b
m:f=g
d=11
i=h
goto b
n:f=g
d=10
i=h
goto b
o:f=g
d=9
i=h
goto b
p:f=g
d=8
i=h
goto b
q:f=g
d=7
i=h
goto b
r:f=g
d=6
i=h
goto b
s:f=g
d=5
i=h
goto b
t:f=g
d=4
i=h
goto b
u:f=g
d=3
i=h
goto b
v:f=g
d=2
i=h
goto b
w:T=1
u=T
Z=h
aP=T
k=T
aQ=0
goto e
R:W=f
goto S
V:aO=W
goto W
y:bj=base.B2i32(bh!=Z)
goto z
A:D=l1
E=C
ac:bw=int32(*_u16(a,uint32(D)))
if bw!=0{goto ad
}
ae:bz=int32(*_u16(a,uint32(D+2)))
if bz!=0{goto af
}
ag:ab=E+2
if l2&-2!=ab{D=D+4
E=ab
goto ac
}
if l2&1==0{goto c
}
ac=ab
goto B
ad:aa=1
bx=b+bw<<(uint(aa)%32)
by=int32(*_u16(a,uint32(bx)))
cB=by+aa
*_u16(a,uint32(bx))=uint16(cB)
*_u16(a,uint32(l5+by<<(uint(aa)%32)))=uint16(E)
goto ae
af:F=1
bA=b+bz<<(uint(F)%32)
bB=int32(*_u16(a,uint32(bA)))
cC=bB+F
*_u16(a,uint32(bA))=uint16(cC)
cD=E+F
*_u16(a,uint32(l5+bB<<(uint(F)%32)))=uint16(cD)
goto ag
E:if 9<uint32(k){c=1
goto a
}
s=j
G=24045312
H=24045376
I=j
J=1
goto d
D:if 9<uint32(k){c=1
goto a
}
s=257
G=24045184
H=24045248
I=1
J=j
goto d
C:s=20
G=j
H=j
I=j
J=j
goto d
ah:if p!=0{goto ai
}
aj:cP= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=cP+af<<2
b4=k
goto x
G:ah=0
ai=96
goto g
J:p=(t-am)&w+t
goto K
L:if u==o{goto ah
}
bT=1
cJ=int32(*_u16(a,uint32(l5+O<<(uint(bT)%32))))
cK=int32(*_u16(a,uint32(l1+cJ<<(uint(bT)%32))))
l=cK
goto M
N:y=v
goto O
P:ao=l
bW=bV
ap=q+ -32+l<<1
ak:cL=int32(*_u16(a,uint32(ap)))
bX=bW-cL
if 0<bX{goto al
}
aq=ao-y
am:b0=int32(1)<<(uint(aq)%32)
ar=aq
goto Q
al:bY=1
bZ=ao+bY
if uint32(bZ)<uint32(u){ao=bZ
bW=bX<<(uint(bY)%32)
ap=ap+2
goto ak
}
aq=u-y
goto am
ai:av=K+p<<2
cN=0
*_u16(a,uint32(av)+2)=uint16(cN)
*_u8(a,uint32(av)+1)=uint8(ak)
cO=64
*_u8(a,uint32(av))=uint8(cO)
goto aj
}
func Fn20566(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,a0,a1,a2,T,ax,d,c,p,q,r,s,t,u,v,y int32
var z,A,B,w,x,C,D,E,F,G,a3,a4,Y,a5,ay,az int32
var a6,Z,a7,a8,a9,aA,aB,aC,ba,aa,bb,bc,bd,be,bf,R int32
var bg,bh,bi,H,I,J,K,L,N,O,f,g,h,i,P,Q int32
var j,k,l,n,o,aD,aE,bj,bk,bl,bm,bn,ab,bo,bp,bq int32
var br,bs,bt,ac,bu,aF,aG,bv,bw,bx,by,ad,bz,bA,U,bB int32
var bC,aH,bD,bE,bF,bG,bH,aI,bI,bJ,bK,bL,ae,bM,bN,bO int32
var bP,bQ,af,bR,bS,V,bT,bU,aJ,bV,bW,bX,bY,bZ,aK,b0 int32
var b1,b2,b3,ag,b4,b5,b6,b7,b8,ah,b9,ca,cb,cc,cd,ce int32
var ai,cf,cg,aL,ch,ci,aj,cj,ck,aM,cl,cm,ak,cn,aN,co int32
var cp,cq,cr,al,cs,W,aO,ct,aP,aQ,cu,aR,am,cv,cw,cx int32
var cy,cz,an,X,ao,cA,S,aS,cB,ap,aT,cC,aq,aU,cD,ar int32
var aV,cE,as,aW,cF,at,aX,cG,au,aY,cH,av,aZ,cI,cJ,aw int32
var cK,cL,cM,b int32
e=0
a0=m.G0
a1=m.G4
if a0-a1<65536{goto u
}
a2=m.G0
T=a2-16
m.G0=T
if l0==0{b=e
goto b
}
if l1==0{goto g
}
ax= *_i32(a,uint32(l1))
if ax==0{goto g
}
d=l1
c=ax
p=e
q=e
r=e
s=e
t=e
u=e
v=e
y=e
z=e
A=e
B=e
w=e
x=e
C=e
D=e
E=e
F=e
G=e
v:a3=int32(*_u8(a,uint32(c)))
switch a3-105{case 0:goto w
default:H=p
I=q
J=r
K=s
L=t
N=u
O=v
f=y
g=z
h=A
i=B
P=w
Q=x
j=C
k=D
l=E
n=F
o=G
case 2:goto x
case 11:goto y
case 12:goto z
}
c:aD=d+20
aE= *_i32(a,uint32(aD))
if aE!=0{d=aD
c=aE
p=H
q=I
r=J
s=K
t=L
u=N
v=O
y=f
z=g
A=h
B=i
w=P
x=Q
C=j
D=k
E=l
F=n
G=o
goto v
}
if k==0{goto h
}
bj= *_i32(a,uint32(l0)+8)
bk=Fn18902(m,k,bj)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk!=0{goto h
}
Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn17929(m,9126649,172,8568827)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
ab=0
Fn17930(m,57,104,ab,ab)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
b=ab
b:m.G0=T+16
return b
u:base.Wasm_trap_unreachable()
for{}
g:b=1
goto b
d:H=p
I=q
J=r
K=s
L=t
N=u
O=v
f=y
g=z
h=A
i=B
P=w
Q=x
j=C
k=D
l=E
n=F
o=G
goto c
e:Fn17928(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn17929(m,9110789,R,8674511)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(T))=c
Fn17930(m,57,252,9040380,T)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
b=0
goto b
z:bf=Fn37990(m,8438283,c+1)
a=m.M
if bf!=0{goto d
}
if q==0{H=p
I=d
J=r
K=s
L=t
N=u
O=v
f=y
g=z
h=A
i=d
P=w
Q=x
j=C
k=D
l=E
n=F
o=G
goto c
}
R=194
goto e
y:a8=int32(*_u8(a,uint32(c)+1))
switch a8-97{case 0:goto A
default:H=p
I=q
J=r
K=s
L=t
N=u
O=v
f=y
g=z
h=A
i=B
P=w
Q=x
j=C
k=D
l=E
n=F
o=G
goto c
case 11:goto B
}
x:a7=Fn37990(m,8762351,c+1)
a=m.M
if a7!=0{goto d
}
if u==0{H=p
I=q
J=r
K=s
L=t
N=d
O=v
f=y
g=z
h=A
i=B
P=w
Q=x
j=C
k=D
l=d
n=F
o=G
goto c
}
R=117
goto e
w:a4=int32(*_u8(a,uint32(c)+1))
if a4!=118{goto d
}
Y=int32(*_u8(a,uint32(c)+2))
if Y!=0{goto C
}
if v==0{H=p
I=q
J=r
K=s
L=t
N=u
O=d
f=d
g=z
h=A
i=B
P=w
Q=x
j=C
k=D
l=E
n=F
o=G
goto c
}
R=105
goto e
C:if Y!=108{goto D
}
ay=int32(*_u8(a,uint32(c)+3))
if ay!=101{goto E
}
az=int32(*_u8(a,uint32(c)+4))
if az!=110{goto F
}
a6=int32(*_u8(a,uint32(c)+5))
Z=a6
i:if Z!=0{goto d
}
if x==0{H=p
I=q
J=r
K=s
L=t
N=u
O=v
f=y
g=z
h=A
i=B
P=w
Q=d
j=C
k=d
l=E
n=F
o=G
goto c
}
R=96
goto e
D:if Y!=45{goto d
}
a5=Fn37990(m,9039564,c+3)
a=m.M
if a5!=0{goto d
}
if p==0{H=d
I=q
J=r
K=s
L=t
N=u
O=v
f=y
g=z
h=A
i=B
P=w
Q=x
j=d
k=D
l=E
n=F
o=G
goto c
}
R=85
goto e
E:Z=101-ay
goto i
F:Z=110-az
goto i
B:bb=int32(*_u8(a,uint32(c)+2))
if bb!=115{goto d
}
bc=int32(*_u8(a,uint32(c)+3))
switch bc-97{case 0:goto G
default:H=p
I=q
J=r
K=s
L=t
N=u
O=v
f=y
g=z
h=A
i=B
P=w
Q=x
j=C
k=D
l=E
n=F
o=G
goto c
case 8:goto H
}
A:a9=int32(*_u8(a,uint32(c)+2))
if a9!=103{goto d
}
aA=int32(*_u8(a,uint32(c)+3))
if aA!=0{goto I
}
if t==0{H=p
I=q
J=r
K=s
L=d
N=u
O=v
f=y
g=d
h=A
i=B
P=w
Q=x
j=C
k=D
l=E
n=F
o=G
goto c
}
R=149
goto e
I:if aA!=108{goto d
}
aB=int32(*_u8(a,uint32(c)+4))
if aB!=101{goto J
}
aC=int32(*_u8(a,uint32(c)+5))
if aC!=110{goto K
}
ba=int32(*_u8(a,uint32(c)+6))
aa=ba
j:if aa!=0{goto d
}
if w==0{H=p
I=q
J=r
K=s
L=t
N=u
O=v
f=y
g=z
h=A
i=B
P=d
Q=x
j=C
k=D
l=E
n=d
o=G
goto c
}
R=140
goto e
J:aa=101-aB
goto j
K:aa=110-aC
goto j
H:be=Fn37990(m,8764915,c+4)
a=m.M
if be!=0{goto d
}
if r==0{H=p
I=q
J=d
K=s
L=t
N=u
O=v
f=y
g=z
h=d
i=B
P=w
Q=x
j=C
k=D
l=E
n=F
o=G
goto c
}
R=180
goto e
G:bd=Fn37990(m,9077081,c+4)
a=m.M
if bd!=0{goto d
}
if s==0{H=p
I=q
J=r
K=d
L=t
N=u
O=v
f=y
g=z
h=A
i=B
P=w
Q=x
j=C
k=D
l=E
n=F
o=d
goto c
}
R=169
goto e
a:return 0
h:if l==0{goto k
}
bp= *_i32(a,uint32(l0)+4)
bq=Fn18902(m,l,bp)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq!=0{goto k
}
Fn17928(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn17929(m,9126649,177,8568827)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
ac=0
Fn17930(m,57,104,ac,ac)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
b=ac
goto b
k:if n==0{goto l
}
aF= *_i32(a,uint32(l0)+12)
if aF== -1{goto L
}
aG=aF
M:bv=Fn18902(m,n,aG)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv!=0{goto l
}
Fn17928(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn17929(m,9126649,185,8568827)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
ad=0
Fn17930(m,57,104,ad,ad)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
b=ad
goto b
l:if f==0{goto m
}
bA= *_i32(a,uint32(l0)+48)
if bA==0{goto N
}
O:aI= *_i32(a,uint32(l0)+8)
bI= *_i32(a,uint32(f)+8)
if bI==0{goto n
}
bJ= *_i32(a,uint32(f)+12)
if uint32(aI)<=uint32(bJ){goto n
}
Fn17928(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn17929(m,9126649,198,8568827)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
ae=0
Fn17930(m,57,109,ae,ae)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
b=ae
goto b
L:aG=16
goto M
m:if i==0{goto o
}
bS= *_i32(a,uint32(l0)+48)
if bS==0{goto P
}
Q:aK= *_i32(a,uint32(l0)+8)
b0= *_i32(a,uint32(i)+8)
if b0==0{goto p
}
b1= *_i32(a,uint32(i)+12)
if uint32(aK)<=uint32(b1){goto p
}
Fn17928(m)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
Fn17929(m,9126649,210,8568827)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
ag=0
Fn17930(m,57,109,ag,ag)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b=ag
goto b
N:U=0
bB= *_i32(a,uint32(l0)+20)
if bB!= -1{b=U
goto b
}
bC=int32(*_u8(a,uint32(l0)+52))
if bC&1==0{b=U
goto b
}
aH= *_i32(a,uint32(l0)+8)
if aH<12{b=U
goto b
}
bD= *_i32(a,uint32(l0)+200)
bE=Fn19282(m,bD,l0+53,aH,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE<=0{b=U
goto b
}
*_i32(a,uint32(l0)+48)=1
bG=int32(*_u8(a,uint32(l0)+52))
bH=bG|8
*_u8(a,uint32(l0)+52)=uint8(bH)
goto O
n:bN=Fn18932(m,f,l0+53,aI)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN!=0{goto m
}
Fn17928(m)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn17929(m,9126649,202,8568827)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
af=0
Fn17930(m,57,104,af,af)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
b=af
goto b
o:if o==0{goto q
}
ca= *_i32(a,uint32(l0)+16)
cb=Fn18902(m,o,ca)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb!=0{goto q
}
Fn17928(m)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
Fn17929(m,9126649,220,8568827)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
ai=0
Fn17930(m,57,104,ai,ai)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
b=ai
goto b
P:V=0
bT= *_i32(a,uint32(l0)+20)
if bT!= -1{b=V
goto b
}
bU=int32(*_u8(a,uint32(l0)+52))
if bU&1==0{b=V
goto b
}
aJ= *_i32(a,uint32(l0)+8)
if aJ<12{b=V
goto b
}
bV= *_i32(a,uint32(l0)+200)
bW=Fn19282(m,bV,l0+53,aJ,0)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW<=0{b=V
goto b
}
*_i32(a,uint32(l0)+48)=1
bY=int32(*_u8(a,uint32(l0)+52))
bZ=bY|8
*_u8(a,uint32(l0)+52)=uint8(bZ)
goto Q
p:b5=Fn18932(m,i,l0+53,aK)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5!=0{goto o
}
Fn17928(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn17929(m,9126649,214,8568827)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
ah=0
Fn17930(m,57,104,ah,ah)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
b=ah
goto b
q:if g==0{goto r
}
cg=int32(*_u8(a,uint32(l0)+52))
if cg&1!=0{goto R
}
S:Fn17928(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
Fn17929(m,9126649,226,8568827)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
aj=0
Fn17930(m,57,110,aj,aj)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
b=aj
goto b
r:if h!=0{goto T
}
U:if j==0{goto g
}
cK=int32(*_u8(a,uint32(l0)+52))
cL=Fn18902(m,j,int32(uint32(cK)>>3)&1)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL!=0{goto g
}
b=0
goto b
V:ck= *_i32(a,uint32(g)+8)
if ck==0{aN=aL
goto s
}
aM= *_i32(a,uint32(g)+12)
if 4294967279<uint32(aM-17){aN=aM
goto s
}
Fn17928(m)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
Fn17929(m,9126649,235,8568827)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
ak=0
Fn17930(m,57,110,ak,ak)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
b=ak
goto b
R:aL= *_i32(a,uint32(l0)+12)
if aL!= -1{goto V
}
goto S
s:co=Fn18917(m,g,l0+181,aN)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if co!=0{goto r
}
Fn17928(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
Fn17929(m,9126649,241,8568827)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
al=0
Fn17930(m,57,104,al,al)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
b=al
goto b
T:W=0
aO= *_i32(a,uint32(h)+8)
if aO==W{b=W
goto b
}
ct= *_i32(a,uint32(h)+4)
if ct!=5{b=W
goto b
}
aP= *_i32(a,uint32(h)+12)
aQ=0
cu=int32(*_u8(a,uint32(l0)+52))
aR=20
if cu&aR!=aR{aw=aQ
goto t
}
am=l0+53
cv= *_i32(a,uint32(l0)+8)
cw= *_i32(a,uint32(l0)+204)
cx= *_i32(a,uint32(cw)+4)
cy=m.T0[cx].(func(*base.Module,int32,int32,int32)int32)(m,l0,am,cv)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy==0{aw=aQ
goto t
}
an= *_i32(a,uint32(l0)+8)
if uint32(aP-1)<uint32(an){goto W
}
X=an
X:if X!=0{goto Y
}
Z:ao=1
cA= *_i32(a,uint32(l0)+8)
S=am+cA
aS=S-ao
cB=int32(*_u8(a,uint32(aS)))
ap=cB+ao
*_u8(a,uint32(aS))=uint8(ap)
if ap&255==ap{goto f
}
aT=S-2
cC=int32(*_u8(a,uint32(aT)))
aq=cC+1
*_u8(a,uint32(aT))=uint8(aq)
if aq&255==aq{goto f
}
aU=S-3
cD=int32(*_u8(a,uint32(aU)))
ar=cD+1
*_u8(a,uint32(aU))=uint8(ar)
if ar&255==ar{goto f
}
aV=S-4
cE=int32(*_u8(a,uint32(aV)))
as=cE+1
*_u8(a,uint32(aV))=uint8(as)
if as&255==as{goto f
}
aW=S-5
cF=int32(*_u8(a,uint32(aW)))
at=cF+1
*_u8(a,uint32(aW))=uint8(at)
if at&255==at{goto f
}
aX=S-6
cG=int32(*_u8(a,uint32(aX)))
au=cG+1
*_u8(a,uint32(aX))=uint8(au)
if au&255==au{goto f
}
aY=S-7
cH=int32(*_u8(a,uint32(aY)))
av=cH+1
*_u8(a,uint32(aY))=uint8(av)
if av&255==av{goto f
}
aZ=S-8
cI=int32(*_u8(a,uint32(aZ)))
cJ=cI+1
*_u8(a,uint32(aZ))=uint8(cJ)
f: *_i32(a,uint32(l0)+48)=2
aw=ao
t:if aw==0{b=W
goto b
}
goto U
W:X=aP
goto X
Y:base.MemoryCopy(m,aO,am+an-X,X)
goto Z
}
func Fn23073(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var p,ar,as,at,b,H,au,av,aw,ax,ay,I,az,J,aA,aB int32
var K,aC,w,L,j,q,aD,aE,aF,aG,N,k,aH,aI,aJ,O int32
var P,Q,x,R,aK,aL,aM,d,aN,aO,aP,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,bf,l,bg,y,bh,r,s,bi,bj,z,bk,bl int32
var bm,S,bn,bo,c,bp,A,T,U,i,V,W,B,bq,br,bs int32
var bt,bu,X,bv,Y,bw,Z,aa,n,bx,ab,by,C,ac,bz,bA int32
var bB,D,ad,E,bC,ae,af,bD,bE,ag,bF,bG,bH,ah,ai,F int32
var aj,bI,ak,bJ,bK,bL,G,al,bM,bN,bO,bP,bQ,bR,am,bS int32
var t,bT,bU,bV,bW,h,an,bX,f,bY,bZ,b0,b1,b2,b3,b4 int32
var b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,u,v,ci int32
var cj,ck,g,ao,e,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv int32
var cw,cx,cy,cz,cA,cB,cC,ap,cD,aq,cE,o,cF int32
_,_,_,_,_,_,_,_,_,_=aP,a3,a5,bc,bQ,bU,b9,cb,cx,cz
p=l3
ar=m.G0
as=m.G4
if ar-as<65536{goto u
}
at=m.G0
b=at-304
m.G0=b
H=0
base.MemoryFill(m,b+24,H,int32(132))
base.MemoryFill(m,b+228,H,int32(76))
*_i32(a,uint32(b)+20)=l0
au= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(b)+188)=au
*_i32(a,uint32(l0)+268)=b+20
if l4!=0{goto v
}
w:ax=int32(*_u8(a,uint32(l0)+87))
if ax!=0{goto x
}
if p&1!=0{goto y
}
z: *_u8(a,uint32(b)+42)=uint8(p)
aB=int32(*_u8(a,uint32(l0)+95))
if aB!=0{goto k
}
K= *_i32(a,uint32(l0)+20)
if K<=0{goto k
}
aC= *_i32(a,uint32(l0)+16)
w=0
A:L=aC+w<<4
j= *_i32(a,uint32(L)+4)
if j==0{goto g
}
q= *_i32(a,uint32(j)+4)
aD= *_i32(a,uint32(j))
*_i32(a,uint32(q)+4)=aD
aE=int32(*_u8(a,uint32(j)+9))
if aE==0{goto g
}
aF= *_i32(a,uint32(q)+80)
if j!=aF{goto B
}
C:N= *_i32(a,uint32(q)+76)
if N==0{goto g
}
k=N
D:aH= *_i32(a,uint32(k))
if aH==j{goto l
}
aI= *_i32(a,uint32(k)+4)
if aI!=1{goto l
}
aJ=int32(*_u8(a,uint32(k)+8))
if aJ!=1{goto m
}
l:O= *_i32(a,uint32(k)+12)
if O!=0{k=O
goto D
}
g:P=w+1
if P!=K{w=P
goto A
}
k:Q= *_i32(a,uint32(l0)+412)
if Q!=0{goto E
}
F:if l2<0{goto n
}
if l2!=0{goto G
}
H:aM= *_i32(a,uint32(l0)+124)
if l2<=aM{goto I
}
Fn22926(m,l0,18,8841198,0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=Fn22912(m,l0,18)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
o=ba
e:Fn22932(m,b+20)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
m.G0=b+304
return o
u:base.Wasm_trap_unreachable()
for{}
v: *_i32(a,uint32(b)+260)=l4
av=int32(*_u8(a,uint32(l4)+152))
aw=int32(uint32(av)>>2)&3
*_u8(a,uint32(b)+239)=uint8(aw)
goto w
x:Fn22913(m,b+20,8402340,0)
a=m.M
ay=m.ExcPending
if ay==0{I=7
*_i32(a,uint32(l0)+64)=I
o=I
goto e
}
a:return 0
y:az=0
*_u16(a,uint32(l0)+308)=uint16(az)
J=1
*_u8(a,uint32(b)+41)=uint8(J)
aA= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=aA+J
goto z
m:cD= *_i32(a,uint32(L))
*_i32(a,uint32(b)+16)=cD
aq=262
Fn22926(m,l0,aq,8630284,b+16)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
o=aq
goto e
B:aG=int32(*_u8(a,uint32(q)+24))
if aG&64!=0{goto m
}
goto C
E: *_i32(a,uint32(l0)+412)=0
x=Q
J:R= *_i32(a,uint32(x)+24)
Fn22950(m,x)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if R!=0{x=R
goto J
}
goto F
c:if l6!=0{goto K
}
L:bf=int32(*_u8(a,uint32(l0)+181))
if bf!=0{goto o
}
l= *_i32(a,uint32(b)+28)
if l==0{goto o
}
bg= *_i32(a,uint32(b)+264)
*_u8(a,uint32(l)+150)=uint8(p)
y=0
if y<=base.I32_extend8_s(p){goto M
}
N:if l1==0{z=y
goto p
}
bh= *_i32(a,uint32(l))
r=bg-l1
s=Fn22872(m,bh,base.I64_extend_i32_s(r)+1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if s==0{z=y
goto p
}
if r!=0{goto O
}
P:bj=0
*_u8(a,uint32(s+r))=uint8(bj)
z=s
p: *_i32(a,uint32(l)+200)=z
o:bk=int32(*_u8(a,uint32(l0)+87))
if bk!=0{goto Q
}
S= *_i32(a,uint32(b)+32)
if S==0{goto q
}
if S==101{goto q
}
bn=int32(*_u8(a,uint32(b)+48))
if bn&1==0{goto d
}
bo=int32(*_u8(a,uint32(l0)+181))
if bo!=0{goto d
}
c= *_i32(a,uint32(b)+20)
bp= *_i32(a,uint32(c)+20)
if bp<=0{goto d
}
A=0
R:T= *_i32(a,uint32(c)+16)
U=A<<4
i= *_i32(a,uint32(T+U)+4)
if i==0{goto h
}
V=int32(*_u8(a,uint32(i)+8))
if V==0{goto S
}
C=T
T:ac= *_i32(a,uint32(i)+4)
bz= *_i32(a,uint32(i))
*_i32(a,uint32(ac)+4)=bz
bA= *_i32(a,uint32(ac)+12)
bB= *_i32(a,uint32(bA)+56)
D= *_i32(a,uint32(bB+40))
ad=8
E= *_i32(a,uint32(U+C)+12)
bC= *_i32(a,uint32(E))
if int32(uint32((D^base.I32_rotr(D,int32(16)))&-16711936)>>(uint(ad)%32))^base.I32_rotr(D,ad)==bC{goto i
}
ae=int32(*_u16(a,uint32(E)+78))
if ae&1!=0{goto U
}
V:af=8
bD=ae|af
*_u16(a,uint32(E)+78)=uint16(bD)
bE= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=bE& -17
ag= *_i32(a,uint32(C)+28)
bF=int32(*_u16(a,uint32(ag)+78))
bG=bF|af
*_u16(a,uint32(ag)+78)=uint16(bG)
bH= *_i32(a,uint32(c)+56)
if bH!=0{goto i
}
ah= *_i32(a,uint32(c)+20)
if ah<=0{goto i
}
ai=ah
F=12
aj=0
W:bI= *_i32(a,uint32(c)+16)
ak= *_i32(a,uint32(bI+F))
bJ=int32(*_u8(a,uint32(ak)+78))
if bJ&8!=0{goto X
}
G=ai
Y:al=aj+1
if al<G{ai=G
F=F+16
aj=al
goto W
}
i:if V!=0{goto h
}
bM= *_i32(a,uint32(i)+4)
bN= *_i32(a,uint32(i))
*_i32(a,uint32(bM)+4)=bN
bO=Fn22948(m,i,0)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO!=0{goto h
}
bQ=Fn22947(m,i,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
h:am=A+1
bS= *_i32(a,uint32(c)+20)
if am<bS{A=am
goto R
}
d:t= *_i32(a,uint32(b)+28)
if t!=0{goto Z
}
aa:h= *_i32(a,uint32(b)+32)
an= *_i32(a,uint32(b)+24)
if an!=0{goto ab
}
*_i32(a,uint32(l0)+64)=h
if h==0{goto ac
}
ad:Fn22921(m,l0,h)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
g=h
b:ao= *_i32(a,uint32(b)+148)
if ao==0{o=g
goto e
}
e=ao
ae:cl= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+148)=cl
cm= *_i32(a,uint32(l0)+356)
if uint32(cm)<=uint32(e){goto r
}
cn= *_i32(a,uint32(l0)+348)
if uint32(cn)<=uint32(e){goto af
}
cp= *_i32(a,uint32(l0)+352)
if uint32(e)<uint32(cp){goto r
}
cq= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(e))=cq
*_i32(a,uint32(l0)+336)=e
j:ap= *_i32(a,uint32(b)+148)
if ap!=0{e=ap
goto ae
}
o=g
goto e
n:bc=Fn23076(m,b+20,l1)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto c
G:aL=int32(*_u8(a,uint32(l1+l2-1)))
if aL==0{goto n
}
goto H
I:if l1==0{goto s
}
d=Fn22872(m,l0,base.I64_extend_i32_u(l2+1))
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if d==0{goto s
}
if l2!=0{goto ag
}
ah:aO=0
*_u8(a,uint32(l2+d))=uint8(aO)
aP=Fn23076(m,b+20,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(b)+264)
*_i32(a,uint32(b)+264)=l1+(aR-d)
aS= *_i32(a,uint32(l0)+356)
if uint32(aS)<=uint32(d){goto t
}
aT= *_i32(a,uint32(l0)+348)
if uint32(aT)<=uint32(d){goto ai
}
aV= *_i32(a,uint32(l0)+352)
if uint32(d)<uint32(aV){goto t
}
aW= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(d))=aW
*_i32(a,uint32(l0)+336)=d
goto c
s: *_i32(a,uint32(b)+264)=l1+l2
goto c
ag:base.MemoryCopy(m,d,l1,l2)
goto ah
t:aX= *_i32(a,uint32(l0)+528)
if aX!=0{goto aj
}
aZ= *(*int32)(unsafe.Add(a,_consts[184]))
if aZ!=0{goto ak
}
al:a7= *(*int32)(unsafe.Add(a,_consts[185]))
m.T0[a7].(func(*base.Module,int32))(m,d)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto c
ai:aU= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(d))=aU
*_i32(a,uint32(l0)+344)=d
goto c
aj:Fn22852(m,l0,d)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto c
ak:a0= *(*int32)(unsafe.Add(a,_consts[186]))
a1=m.T0[a0].(func(*base.Module,int32)int32)(m,d)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=28166848
a4= *(*int32)(unsafe.Add(a,_consts[187]))
*(*int32)(unsafe.Add(a,_consts[187]))=a4-a1
a5=28166884
a6= *(*int32)(unsafe.Add(a,_consts[188]))
*(*int32)(unsafe.Add(a,_consts[188]))=a6-1
goto al
K:be= *_i32(a,uint32(b)+264)
*_i32(a,uint32(l6))=be
goto L
M: *_i32(a,uint32(l)+220)=0
goto N
O:base.MemoryCopy(m,s,l1,r)
goto P
q:ch= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l5))=ch
*_i64(a,uint32(l0)+64)= -4294967296
u=0
v= *_i32(a,uint32(l0)+292)
if v==u{g=u
goto b
}
ci=int32(*_u8(a,uint32(v)+17))
if ci&144!=0{goto am
}
ck=1
*_u16(a,uint32(v)+16)=uint16(ck)
g=u
goto b
Q: *_i32(a,uint32(b)+32)=7
bl=int32(*_u16(a,uint32(b)+47))
bm=bl&65279
*_u16(a,uint32(b)+47)=uint16(bm)
goto d
S:W=0
B=Fn22934(m,i,W,W)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if B==0{by= *_i32(a,uint32(c)+16)
C=by
goto T
}
if base.B2i32(B!=7)&base.B2i32(B!=3082)!=0{goto d
}
br=int32(*_u8(a,uint32(c)+87))
if br!=0{goto f
}
bs=int32(*_u8(a,uint32(c)+88))
if bs!=0{goto f
}
bt=1
*_u8(a,uint32(c)+87)=uint8(bt)
bu= *_i32(a,uint32(c)+200)
if 0<bu{goto an
}
ao:X=0
*_u16(a,uint32(c)+308)=uint16(X)
bv= *_i32(a,uint32(c)+304)
*_i32(a,uint32(c)+304)=bv+1
Y= *_i32(a,uint32(c)+268)
if Y==X{goto f
}
Fn22913(m,Y,8402340,0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Z= *_i32(a,uint32(c)+268)
*_i32(a,uint32(Z)+12)=7
aa= *_i32(a,uint32(Z)+168)
if aa==0{goto f
}
n=aa
ap: *_i32(a,uint32(n)+12)=7
bx= *_i32(a,uint32(n)+40)
*_i32(a,uint32(n)+40)=bx+1
ab= *_i32(a,uint32(n)+168)
if ab!=0{n=ab
goto ap
}
f: *_i32(a,uint32(b)+32)=7
goto d
an: *_i32(a,uint32(c)+296)=1
goto ao
U: *_i32(a,uint32(b)+32)=17
goto V
X:Fn22949(m,ak)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(c)+20)
G=bL
goto Y
Z:bT=int32(*_u8(a,uint32(t)+151))
if bT!=0{goto aq
}
ar:Fn22850(m,t)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto aa
aq:bU=Fn22911(m,t)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto ar
ab: *_i32(a,uint32(b))=an
Fn22926(m,l0,h,8635152,b)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
f= *_i32(a,uint32(b)+24)
if f==0{g=h
goto b
}
bY= *_i32(a,uint32(l0)+356)
if uint32(bY)<=uint32(f){goto as
}
bZ= *_i32(a,uint32(l0)+348)
if uint32(bZ)<=uint32(f){goto at
}
b1= *_i32(a,uint32(l0)+352)
if!(uint32(f)<uint32(b1)){b2= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(f))=b2
*_i32(a,uint32(l0)+336)=f
g=h
goto b
}
as:b3= *_i32(a,uint32(l0)+528)
if b3!=0{goto au
}
b5= *(*int32)(unsafe.Add(a,_consts[184]))
if b5!=0{goto av
}
aw:cd= *(*int32)(unsafe.Add(a,_consts[185]))
m.T0[cd].(func(*base.Module,int32))(m,f)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
g=h
goto b
at:b0= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(f))=b0
*_i32(a,uint32(l0)+344)=f
g=h
goto b
au:Fn22852(m,l0,f)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
g=h
goto b
av:b6= *(*int32)(unsafe.Add(a,_consts[186]))
b7=m.T0[b6].(func(*base.Module,int32)int32)(m,f)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9=28166848
ca= *(*int32)(unsafe.Add(a,_consts[187]))
*(*int32)(unsafe.Add(a,_consts[187]))=ca-b7
cb=28166884
cc= *(*int32)(unsafe.Add(a,_consts[188]))
*(*int32)(unsafe.Add(a,_consts[188]))=cc-1
goto aw
ax: *_i32(a,uint32(l0)+68)= -1
g=0
goto b
ac:cf= *_i32(a,uint32(l0)+292)
if cf==0{goto ax
}
goto ad
am:Fn22918(m,v)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
g=u
goto b
r:cr= *_i32(a,uint32(l0)+528)
if cr!=0{goto ay
}
ct= *(*int32)(unsafe.Add(a,_consts[184]))
if ct!=0{goto az
}
aA:cB= *(*int32)(unsafe.Add(a,_consts[185]))
m.T0[cB].(func(*base.Module,int32))(m,e)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto j
af:co= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(e))=co
*_i32(a,uint32(l0)+344)=e
goto j
ay:Fn22852(m,l0,e)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto j
az:cu= *(*int32)(unsafe.Add(a,_consts[186]))
cv=m.T0[cu].(func(*base.Module,int32)int32)(m,e)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx=28166848
cy= *(*int32)(unsafe.Add(a,_consts[187]))
*(*int32)(unsafe.Add(a,_consts[187]))=cy-cv
cz=28166884
cA= *(*int32)(unsafe.Add(a,_consts[188]))
*(*int32)(unsafe.Add(a,_consts[188]))=cA-1
goto aA
}
func Fn23822(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bd,be,bf,w,aH,aI,bg,bh,bi,bj,B,p,C,bk,bl,aJ int32
var bm,bn,bo,h,bp,bq,e,br,U,q,x,D,aK,aL,bs,V int32
var W,y,l,n,b,o,bt,bu,X,bv,Y,bw,Z,bx,E,F int32
var G,aM,aN,aO,aP,H,aa,r,ab,by,bz,aQ,aR,bA,bB,bC int32
var ac,bD,ad,bE,ae,bF,af,bG,ag,bH,ah,bI,s,t,u,ai int32
var aj,aS,aT,aU,aV,ak,al,z,I,f,J,bJ,bK,aW,aX,bL int32
var bM,bN,am,an,bO,bP,aY,bQ,bR,ao,bS,ap,bT,aq,bU,ar int32
var bV,K,L,N,aZ,a0,a1,a2,O,as,v,at,bW,bX,a3,a4 int32
var bY,bZ,b0,au,b1,av,b2,aw,b3,ax,b4,ay,b5,az,b6,aA int32
var b7,aB,b8,i,j,k,P,a5,Q,a6,a7,aC,aD,aE,A,R int32
var g,S,b9,ca,a8,a9,cb,cc,cd,aF,aG,ce,cf,ba,cg,ch int32
var c,d,bb,T,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct int32
var bc,cu,cv,cw,cx,cy int32
_,_,_=co,cq,cv
bd=m.G0
be=m.G4
if bd-be<65536{goto k
}
bf=m.G0
m.G0=bf-32
w= *_i32(a,uint32(l2))
if w==0{goto d
}
aH=int32(*_u16(a,uint32(w)+16))
aI=514
if aH&aI!=aI{goto f
}
bg=int32(*_u8(a,uint32(w)+18))
if bg!=1{goto f
}
bh= *_i32(a,uint32(w)+8)
B=bh
l:if B==0{goto d
}
p= *_i32(a,uint32(l2))
C=int32(*_u16(a,uint32(p)+16))
if C&2==0{goto g
}
bk=int32(*_u8(a,uint32(p)+18))
if bk!=1{goto g
}
bl= *_i32(a,uint32(p)+12)
h=bl
e:bp=Fn22857(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto c
}
if bp!=0{goto h
}
e=Fn22859(m,base.I64_extend_i32_s(h+1))
a=m.M
br=m.ExcPending
if br!=0{goto c
}
if e==0{goto h
}
U=0
if h<=U{T=U
goto i
}
q=U
x=0
m:D=x+B
aK=92
aL=Fn37989(m,D,aK)
a=m.M
bs=int32(*_u8(a,uint32(aL)))
if bs==aK{goto n
}
V=0
o:if V==0{goto p
}
y=V-D
if 0<y{goto q
}
l=q
n=x
r:b=n+B
o=int32(*_u8(a,uint32(b)+1))
if o==92{goto s
}
bu=int32(*_u8(a,uint32(o)+uint32(_consts[189])))
if bu&8!=0{goto t
}
if o!=117{goto u
}
ao=int32(*_u8(a,uint32(b)+2))
bS=int32(*_u8(a,uint32(ao)+uint32(_consts[189])))
if bS&8==0{goto a
}
ap=int32(*_u8(a,uint32(b)+3))
bT=int32(*_u8(a,uint32(ap)+uint32(_consts[189])))
if bT&8==0{goto a
}
aq=int32(*_u8(a,uint32(b)+4))
bU=int32(*_u8(a,uint32(aq)+uint32(_consts[189])))
if bU&8==0{goto a
}
ar=int32(*_u8(a,uint32(b)+5))
bV=int32(*_u8(a,uint32(ar)+uint32(_consts[189])))
if bV&8==0{goto a
}
K=1
L=7
N=9
aZ=4
a0=15
a1=int32(uint32(base.I32_extend8_s(ao<<(uint(K)%32)))>>(uint(L)%32))&N+ao
a2=((int32(uint32(base.I32_extend8_s(ap<<(uint(K)%32)))>>(uint(L)%32))&N+ap)&a0|a1<<(uint(aZ)%32))&255
O=(int32(uint32(base.I32_extend8_s(aq<<(uint(K)%32)))>>(uint(L)%32))&N+aq)<<(uint(aZ)%32)&240|a2<<8
as=O|(int32(uint32(base.I32_extend8_s(ar<<(uint(K)%32)))>>(uint(L)%32))&N+ar)&a0
v=l+e
at=n+6
if uint32(O)<=127{goto v
}
if uint32(a2)<=7{goto w
}
a3=63
a4=128
bY=as&a3|a4
*_u8(a,uint32(v)+2)=uint8(bY)
bZ=a1&15|224
*_u8(a,uint32(v))=uint8(bZ)
b0=int32(uint32(O)>>6)&a3|a4
*_u8(a,uint32(v)+1)=uint8(b0)
c=at
d=3
b:bb=d+l
if c<h{q=bb
x=c
goto m
}
T=bb
i:ci=0
*_u8(a,uint32(T+e))=uint8(ci)
Fn23000(m,l0,e,base.I64_extend_i32_s(T),15565,16)
a=m.M
cj=m.ExcPending
if cj!=0{goto c
}
j:cy=m.G0
m.G0=cy+32
return
k:base.Wasm_trap_unreachable()
for{}
h:Fn22993(m,l0)
a=m.M
cx=m.ExcPending
if cx!=0{goto c
}
goto j
d:goto j
f:if aH&1!=0{goto d
}
bi=Fn22866(m,w,1)
a=m.M
bj=m.ExcPending
if bj==0{B=bi
goto l
}
c:return
g:if C&16!=0{goto x
}
if C&1!=0{h=0
goto e
}
bn=Fn22983(m,p,1)
a=m.M
bo=m.ExcPending
if bo!=0{goto c
}
h=bn
goto e
x:aJ= *_i32(a,uint32(p)+12)
if C&1024==0{h=aJ
goto e
}
bm= *_i32(a,uint32(p))
h=bm+aJ
goto e
a:ck= *(*int32)(unsafe.Add(a,_consts[184]))
if ck!=0{goto y
}
z:cs= *(*int32)(unsafe.Add(a,_consts[185]))
m.T0[cs].(func(*base.Module,int32))(m,e)
a=m.M
ct=m.ExcPending
if ct!=0{goto c
}
bc=1
*_i32(a,uint32(l0)+20)=bc
cu= *_i32(a,uint32(l0))
cv=Fn22917(m,cu,8925756,-1,bc,-1)
a=m.M
cw=m.ExcPending
if cw!=0{goto c
}
goto d
n:V=aL
goto o
p:W=h-x
if W!=0{goto A
}
B:T=q+W
goto i
A:base.MemoryCopy(m,q+e,D,W)
goto B
q:if y!=0{goto C
}
D:l=y+q
n=y+x
goto r
C:base.MemoryCopy(m,q+e,D,y)
goto D
s:bt=92
*_u8(a,uint32(l+e))=uint8(bt)
c=n+2
d=1
goto b
t:X=int32(*_u8(a,uint32(b)+2))
bv=int32(*_u8(a,uint32(X)+uint32(_consts[189])))
if bv&8==0{goto a
}
Y=int32(*_u8(a,uint32(b)+3))
bw=int32(*_u8(a,uint32(Y)+uint32(_consts[189])))
if bw&8==0{goto a
}
Z=int32(*_u8(a,uint32(b)+4))
bx=int32(*_u8(a,uint32(Z)+uint32(_consts[189])))
if bx&8==0{goto a
}
E=1
F=7
G=9
aM=4
aN=15
aO=int32(uint32(base.I32_extend8_s(o<<(uint(E)%32)))>>(uint(F)%32))&G+o
aP=((int32(uint32(base.I32_extend8_s(X<<(uint(E)%32)))>>(uint(F)%32))&G+X)&aN|aO<<(uint(aM)%32))&255
H=(int32(uint32(base.I32_extend8_s(Y<<(uint(E)%32)))>>(uint(F)%32))&G+Y)<<(uint(aM)%32)&240|aP<<8
aa=H|(int32(uint32(base.I32_extend8_s(Z<<(uint(E)%32)))>>(uint(F)%32))&G+Z)&aN
r=l+e
ab=n+5
if uint32(H)<=127{goto E
}
if uint32(aP)<=7{goto F
}
aQ=63
aR=128
bA=aa&aQ|aR
*_u8(a,uint32(r)+2)=uint8(bA)
bB=aO&15|224
*_u8(a,uint32(r))=uint8(bB)
bC=int32(uint32(H)>>6)&aQ|aR
*_u8(a,uint32(r)+1)=uint8(bC)
c=ab
d=3
goto b
E: *_u8(a,uint32(r))=uint8(aa)
c=ab
d=1
goto b
F:by=aa&63|128
*_u8(a,uint32(r)+1)=uint8(by)
bz=int32(uint32(H)>>6)|192
*_u8(a,uint32(r))=uint8(bz)
c=ab
d=2
goto b
G:au=int32(*_u8(a,uint32(b)+2))
b1=int32(*_u8(a,uint32(au)+uint32(_consts[189])))
if b1&8==0{goto a
}
av=int32(*_u8(a,uint32(b)+3))
b2=int32(*_u8(a,uint32(av)+uint32(_consts[189])))
if b2&8==0{goto a
}
aw=int32(*_u8(a,uint32(b)+4))
b3=int32(*_u8(a,uint32(aw)+uint32(_consts[189])))
if b3&8==0{goto a
}
ax=int32(*_u8(a,uint32(b)+5))
b4=int32(*_u8(a,uint32(ax)+uint32(_consts[189])))
if b4&8==0{goto a
}
ay=int32(*_u8(a,uint32(b)+6))
b5=int32(*_u8(a,uint32(ay)+uint32(_consts[189])))
if b5&8==0{goto a
}
az=int32(*_u8(a,uint32(b)+7))
b6=int32(*_u8(a,uint32(az)+uint32(_consts[189])))
if b6&8==0{goto a
}
aA=int32(*_u8(a,uint32(b)+8))
b7=int32(*_u8(a,uint32(aA)+uint32(_consts[189])))
if b7&8==0{goto a
}
aB=int32(*_u8(a,uint32(b)+9))
b8=int32(*_u8(a,uint32(aB)+uint32(_consts[189])))
if b8&8==0{goto a
}
i=1
j=7
k=9
P=4
a5=240
Q=15
a6=int32(uint32(base.I32_extend8_s(ay<<(uint(i)%32)))>>(uint(j)%32))&k+ay
a7=255
aC=8
aD=(int32(uint32(base.I32_extend8_s(ax<<(uint(i)%32)))>>(uint(j)%32))&k+ax)&Q|((int32(uint32(base.I32_extend8_s(aw<<(uint(i)%32)))>>(uint(j)%32))&k+aw)<<(uint(P)%32)&a5|((int32(uint32(base.I32_extend8_s(av<<(uint(i)%32)))>>(uint(j)%32))&k+av)&Q|(int32(uint32(base.I32_extend8_s(au<<(uint(i)%32)))>>(uint(j)%32))&k+au)<<(uint(P)%32))&a7<<(uint(aC)%32))
aE=((int32(uint32(base.I32_extend8_s(az<<(uint(i)%32)))>>(uint(j)%32))&k+az)&Q|a6<<(uint(P)%32))&a7|aD<<(uint(aC)%32)
A=(int32(uint32(base.I32_extend8_s(aA<<(uint(i)%32)))>>(uint(j)%32))&k+aA)<<(uint(P)%32)&a5|aE<<(uint(aC)%32)
R=A|(int32(uint32(base.I32_extend8_s(aB<<(uint(i)%32)))>>(uint(j)%32))&k+aB)&Q
g=l+e
S=n+10
if uint32(A)<=127{goto H
}
if uint32(aE)<=7{goto I
}
if aD==0{goto J
}
aF=63
aG=128
ce=R&aF|aG
*_u8(a,uint32(g)+3)=uint8(ce)
cf=int32(uint32(A)>>6)&aF|aG
*_u8(a,uint32(g)+2)=uint8(cf)
ba=4
cg=int32(uint32(aE)>>(uint(ba)%32))&aF|aG
*_u8(a,uint32(g)+1)=uint8(cg)
ch=int32(uint32(aD)>>2)&7|240
*_u8(a,uint32(g))=uint8(ch)
c=S
d=ba
goto b
u:if o==85{goto G
}
if o!=43{goto a
}
ac=int32(*_u8(a,uint32(b)+2))
bD=int32(*_u8(a,uint32(ac)+uint32(_consts[189])))
if bD&8==0{goto a
}
ad=int32(*_u8(a,uint32(b)+3))
bE=int32(*_u8(a,uint32(ad)+uint32(_consts[189])))
if bE&8==0{goto a
}
ae=int32(*_u8(a,uint32(b)+4))
bF=int32(*_u8(a,uint32(ae)+uint32(_consts[189])))
if bF&8==0{goto a
}
af=int32(*_u8(a,uint32(b)+5))
bG=int32(*_u8(a,uint32(af)+uint32(_consts[189])))
if bG&8==0{goto a
}
ag=int32(*_u8(a,uint32(b)+6))
bH=int32(*_u8(a,uint32(ag)+uint32(_consts[189])))
if bH&8==0{goto a
}
ah=int32(*_u8(a,uint32(b)+7))
bI=int32(*_u8(a,uint32(ah)+uint32(_consts[189])))
if bI&8==0{goto a
}
s=1
t=7
u=9
ai=4
aj=15
aS=int32(uint32(base.I32_extend8_s(ae<<(uint(s)%32)))>>(uint(t)%32))&u+ae
aT=255
aU=(int32(uint32(base.I32_extend8_s(ad<<(uint(s)%32)))>>(uint(t)%32))&u+ad)&aj|(int32(uint32(base.I32_extend8_s(ac<<(uint(s)%32)))>>(uint(t)%32))&u+ac)<<(uint(ai)%32)
aV=aU&aT
ak=8
al=((int32(uint32(base.I32_extend8_s(af<<(uint(s)%32)))>>(uint(t)%32))&u+af)&aj|aS<<(uint(ai)%32))&aT|aV<<(uint(ak)%32)
z=(int32(uint32(base.I32_extend8_s(ag<<(uint(s)%32)))>>(uint(t)%32))&u+ag)<<(uint(ai)%32)&240|al<<(uint(ak)%32)
I=z|(int32(uint32(base.I32_extend8_s(ah<<(uint(s)%32)))>>(uint(t)%32))&u+ah)&aj
f=l+e
J=n+ak
if uint32(z)<=127{goto K
}
if uint32(al)<=7{goto L
}
if aV==0{goto M
}
am=63
an=128
bO=I&am|an
*_u8(a,uint32(f)+3)=uint8(bO)
bP=int32(uint32(z)>>6)&am|an
*_u8(a,uint32(f)+2)=uint8(bP)
aY=4
bQ=int32(uint32(al)>>(uint(aY)%32))&am|an
*_u8(a,uint32(f)+1)=uint8(bQ)
bR=int32(uint32(aU)>>2)&7|240
*_u8(a,uint32(f))=uint8(bR)
c=J
d=aY
goto b
K: *_u8(a,uint32(f))=uint8(I)
c=J
d=1
goto b
L:bJ=I&63|128
*_u8(a,uint32(f)+1)=uint8(bJ)
bK=int32(uint32(z)>>6)|192
*_u8(a,uint32(f))=uint8(bK)
c=J
d=2
goto b
M:aW=63
aX=128
bL=I&aW|aX
*_u8(a,uint32(f)+2)=uint8(bL)
bM=aS&15|224
*_u8(a,uint32(f))=uint8(bM)
bN=int32(uint32(z)>>6)&aW|aX
*_u8(a,uint32(f)+1)=uint8(bN)
c=J
d=3
goto b
v: *_u8(a,uint32(v))=uint8(as)
c=at
d=1
goto b
w:bW=as&63|128
*_u8(a,uint32(v)+1)=uint8(bW)
bX=int32(uint32(O)>>6)|192
*_u8(a,uint32(v))=uint8(bX)
c=at
d=2
goto b
H: *_u8(a,uint32(g))=uint8(R)
c=S
d=1
goto b
I:b9=R&63|128
*_u8(a,uint32(g)+1)=uint8(b9)
ca=int32(uint32(A)>>6)|192
*_u8(a,uint32(g))=uint8(ca)
c=S
d=2
goto b
J:a8=63
a9=128
cb=R&a8|a9
*_u8(a,uint32(g)+2)=uint8(cb)
cc=a6&15|224
*_u8(a,uint32(g))=uint8(cc)
cd=int32(uint32(A)>>6)&a8|a9
*_u8(a,uint32(g)+1)=uint8(cd)
c=S
d=3
goto b
y:cl= *(*int32)(unsafe.Add(a,_consts[186]))
cm=m.T0[cl].(func(*base.Module,int32)int32)(m,e)
a=m.M
cn=m.ExcPending
if cn!=0{goto c
}
co=28166848
cp= *(*int32)(unsafe.Add(a,_consts[187]))
*(*int32)(unsafe.Add(a,_consts[187]))=cp-cm
cq=28166884
cr= *(*int32)(unsafe.Add(a,_consts[188]))
*(*int32)(unsafe.Add(a,_consts[188]))=cr-1
goto z
}
func Fn25188(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,ci,S,cj,ck,aY,cl,af,aZ,al,cm,cn,co,a0,cp,p int32
var a1,q,r,cq,cr,a2,a3,a4,a5,a6,a7,cs,ct,a8,cu,cv int32
var cw,cx,k,am,s,a9,ba,t,cy,cz,u,cA,cB,bb,bc,bd int32
var be,bf,bg,cC,cD,bh,cE,cF,cG,cH,l,an,bi,cI,cJ,cK int32
var bj,bk,bl,cL,ag,cM,bm,cN,cO,cP,ao,cQ,cR,cS,cT,cU int32
var cV,cW,cX,cY,ap,bn,bo,aq,cZ,ar,as,bp,T,c0,bq,c1 int32
var c2,c3,c4,c,c5,d,c6,c7,c8,c9,da,db,dc,dd,de,df int32
var dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du,dv int32
var dw,dx,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL int32
var dM,dN,dO,dP,dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1 int32
var d2,d3,d4,br,d5,ah,d6,d7,d8,z,A,v,d9,ea,bs,bt int32
var bu,bv,bw,bx,eb,ec,by,ed,ee,ef,eg,n,at,B,C,U int32
var eh,ei,ej,ek,el,em,en,eo,ep,eq,er,es,et,eu,ev,D int32
var bz,au,ew,ex,E,F,w,ey,ez,bA,bB,bC,bD,bE,bF,eA int32
var eB,bG,eC,eD,eE,eF,o,av,G,H,V,eG,eH,eI,eJ,eK int32
var eL,eM,eN,eO,eP,eQ,eR,eS,eT,eU,I,bH,eV,bI,eW,e int32
var eX,f,eY,eZ,e0,e1,e2,e3,e4,e5,e6,e7,e8,e9,fa,fb int32
var fc,fd,fe,ff,fg,fh,fi,fj,fk,fl,fm,fn,fo,fp,fq,fr int32
var fs,ft,fu,fv,fw,fx,fy,fz,fA,fB,fC,fD,fE,fF,fG,fH int32
var fI,fJ,fK,fL,fM,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW,bJ int32
var bK,fX,fY,fZ,f0,f1,g,f2,h,f3,f4,f5,f6,f7,f8,f9 int32
var ga,gb,gc,gd,ge,gf,gg,gh,gi,gj,gk,gl,gm,gn,gp,gq int32
var gr,gs,gt,gu,gv,gw,gx,gy,gz,gA,gB,gC,gD,gE,gF,gG int32
var gH,gI,gJ,gK,gL,gM,gN,gO,gP,gQ,gR,gS,gT,gU,gV,gW int32
var gX,gY,gZ,g0,g1,g2,bL,bM,aa,aw,J,g3,g4,g5,g6,g7 int32
var g8,bN,g9,bO,ha,hb,hc,ax,hd,ai,bP,he,hf,K,bQ,ay int32
var hg,x,hh,L,N,hi,hj,hk,hl,hm,hn,ho,hp,hq,hr,hs int32
var ht,hu,hv,hw,O,bR,hx,hy,hz,P,Q,W,hA,hB,hC,hD int32
var hE,hF,hG,hH,hI,hJ,hK,hL,hM,hN,hO,R,bS,az,hP,hQ int32
var hR,hS,hT,hU,hV,aA,aB,hW,aC,hX,aD,hY,aE,aF,hZ,bT int32
var aG,aH,h0,bU,ab,ac,h1,ad,h2,aI,aJ,bV,aK,aL,bW,bX int32
var bY,aM,bZ,aN,aO,aP,b0,aQ,aR,b1,b2,b3,aS,b4,aT,h3 int32
var h4,h5,h6,X,b5,h7,h8,Y,b6,h9,ia,ib,ic,ae,aj,id int32
var b7,ie,ig,ih,ii,ak,ij,ik,il,y,im,b8,in,io,ip,iq int32
var b9,ir,is,j,ca,cb,cc,it,iu,iv,aU,cd,iw,ix,ce,iy int32
var iz,iA,aV,Z,iB,iC,cf,iD,iE,iF,iG,cg,iH,b int32
var iI,iJ,iK,iL,iM,ch,iN,iO,iP,aW,aX,iQ,iR int64
i=0
ci=m.G0
S=ci-32
m.G0=S
cj= *_i32(a,uint32(l0)+440)
if cj&1048581!=0{b=i
goto a
}
ck= *_i32(a,uint32(l1)+4)
aY=int32(*_u8(a,uint32(ck)+1069))
if aY!=0{goto P
}
Q:af= *_i32(a,uint32(l1)+8)
aZ=int32(*_u16(a,uint32(af)+454))
al= *_i32(a,uint32(af)+436)
if al|aZ&65535==0{goto x
}
cm=int32(*_u16(a,uint32(l0)+454))
if cm!=aZ&65535{b=i
goto a
}
cn=int32(*_u16(a,uint32(l0)+452))
co=int32(*_u16(a,uint32(af)+452))
if cn!=co{b=i
goto a
}
if al==0{goto x
}
a0= *_i32(a,uint32(l0)+436)
if a0==0{b=i
goto a
}
cp=Fn37990(m,a0,al)
a=m.M
if cp!=0{b=i
goto a
}
x:p= *_i32(a,uint32(af)+16)
a1=0
q= *_i32(a,uint32(l0)+16)
if base.B2i32(p==a1)==base.B2i32(q!=a1){b=i
goto a
}
r=0
if p==q{goto R
}
if p==0{k=r
goto g
}
if q==0{k=r
goto g
}
cq=int32(*_u16(a,uint32(p)+20))
cr=int32(*_u16(a,uint32(q)+20))
if cq!=cr{k=r
goto g
}
a2=int32(*_u8(a,uint32(p)+22))
a3=1
a4=a2&a3
a5=int32(*_u8(a,uint32(q)+22))
if a4!=a5&a3{k=r
goto g
}
if(a2^a5)&6!=0{k=r
goto g
}
a6= *_i32(a,uint32(q)+4)
a7= *_i32(a,uint32(p)+4)
if a4==0{goto S
}
ct=Fn37990(m,a7,a6)
a=m.M
if ct!=0{k=r
goto g
}
T:a8= *_i32(a,uint32(p)+16)
cu= *_i32(a,uint32(q)+16)
if a8!=cu{k=r
goto g
}
if a8!=0{goto U
}
cv= *_i32(a,uint32(p)+8)
cw= *_i32(a,uint32(q)+8)
cx=Fn25109(m,cv,cw)
a=m.M
k=base.B2i32(cx!=0)
g:am=k
y:if am==0{b=i
goto a
}
s= *_i32(a,uint32(l0)+12)
a9= *_i32(a,uint32(s))
ba= *_i32(a,uint32(l1)+8)
t= *_i32(a,uint32(ba)+12)
cy= *_i32(a,uint32(t))
if a9!=cy{goto V
}
W:u=0
if t==s{goto X
}
if t==0{l=u
goto h
}
if s==0{l=u
goto h
}
cA=int32(*_u16(a,uint32(t)+20))
cB=int32(*_u16(a,uint32(s)+20))
if cA!=cB{l=u
goto h
}
bb=int32(*_u8(a,uint32(t)+22))
bc=1
bd=bb&bc
be=int32(*_u8(a,uint32(s)+22))
if bd!=be&bc{l=u
goto h
}
if(bb^be)&6!=0{l=u
goto h
}
bf= *_i32(a,uint32(s)+4)
bg= *_i32(a,uint32(t)+4)
if bd==0{goto Y
}
cD=Fn37990(m,bg,bf)
a=m.M
if cD!=0{l=u
goto h
}
Z:bh= *_i32(a,uint32(t)+16)
cE= *_i32(a,uint32(s)+16)
if bh!=cE{l=u
goto h
}
if bh!=0{goto aa
}
cF= *_i32(a,uint32(t)+8)
cG= *_i32(a,uint32(s)+8)
cH=Fn25109(m,cF,cG)
a=m.M
l=base.B2i32(cH!=0)
h:an=l
z:if an==0{b=i
goto a
}
bi= *_i32(a,uint32(l0+0)+192)
if bi!=0{goto ab
}
cJ= *_i32(a,uint32(l0)+36)
cK=int32(*_u8(a,uint32(cJ)+24))
bj=int32(uint32(cK&16)>>4)
ac:if bj!=0{goto ad
}
ae:bl=int32(*_u16(a,uint32(l1)+32))
if bl&1==0{b=i
goto a
}
cL=bl|512
*_u16(a,uint32(l1)+32)=uint16(cL)
ag= *_i32(a,uint32(l1)+4)
if ag==0{b=i
goto a
}
cM=int32(*_u8(a,uint32(ag)+1075))
if cM&64==0{b=i
goto a
}
bm= *_i32(a,uint32(ag)+2064)
if bm!=0{goto af
}
ag:iK= *_i64(a,uint32(l0))
*_i64(a,uint32(S)+16)=iK
Fn24489(m,ag,8900750,S+16)
a=m.M
cO=m.ExcPending
if cO!=0{goto e
}
b=i
a:m.G0=S+32
return b
P:cl=int32(*_u8(a,uint32(l0)+459))
if aY!=cl{b=i
goto a
}
goto Q
R:am=1
goto y
S:cs=Fn25109(m,a7,a6)
a=m.M
if cs!=0{goto T
}
k=r
goto g
U:am=1
goto y
V:iI= *_i64(a,uint32(a9)+16)
cz= *_i32(a,uint32(ba)+36)
iJ= *_i64(a,uint32(cz)+8)
if iI!=iJ{b=i
goto a
}
goto W
X:an=1
goto z
Y:cC=Fn25109(m,bg,bf)
a=m.M
if cC!=0{goto Z
}
l=u
goto h
aa:an=1
goto z
ah:cP= *_i32(a,uint32(l0)+444)
if cP==0{goto A
}
ao=int32(*_u16(a,uint32(l1)+32))
if bk&16384==0{goto ai
}
cR=ao|2048
*_u16(a,uint32(l1)+32)=uint16(cR)
if ao&1==0{b=i
goto a
}
cS= *_i32(a,uint32(l0)+444)
if cS==0{goto A
}
cT= *_i32(a,uint32(l0)+8)
cU= *_i32(a,uint32(l1)+4)
cV= *_i32(a,uint32(cU)+20)
if cT!=cV{b=i
goto a
}
A:cW= *_i32(a,uint32(l1)+8)
cX= *_i32(a,uint32(cW)+36)
cY= *_i32(a,uint32(cX)+24)
ap=0
if l0==ap{T=ap
goto r
}
bn=0
bo= *_i32(a,uint32(l0+bn)+192)
if bo==bn{T=ap
goto r
}
aq=bo
aj:cZ= *_i32(a,uint32(aq))
ar= *_i32(a,uint32(cZ)+4)
as=base.B2i32(ar&10==2)
if ar&10==2{T=as
goto r
}
if ar&1!=0{T=as
goto r
}
bp= *_i32(a,uint32(aq)+4)
if bp!=0{aq=bp
goto aj
}
T=as
r:if cY&1!=0{goto ak
}
if T!=0{goto al
}
c3=int32(*_u8(a,uint32(l1)+32))
if c3&64==0{goto t
}
b=0
goto a
ab:cI=int32(*_u8(a,uint32(bi)+17))
bj=cI&1
goto ac
ad:bk= *_i32(a,uint32(l0)+440)
if bk&8192==0{goto ah
}
goto ae
af:cN= *_i32(a,uint32(bm)+4)
if cN<=0{b=i
goto a
}
goto ag
e:return 0
ai:cQ=ao|1024
*_u16(a,uint32(l1)+32)=uint16(cQ)
b=i
goto a
t:d5= *_i32(a,uint32(l0)+440)
ah= *_i32(a,uint32(l1)+8)
d6= *_i32(a,uint32(ah)+440)
if(d5^d6)&2!=0{goto am
}
d7=int32(*_u8(a,uint32(ah)+176))
d8=int32(*_u8(a,uint32(l0)+176))
if d7!=d8{goto an
}
z= *_i32(a,uint32(ah)+168)
A= *_i32(a,uint32(l0)+168)
v=0
if z==A{goto ao
}
if z==0{n=v
goto i
}
if A==0{n=v
goto i
}
d9=int32(*_u16(a,uint32(z)+20))
ea=int32(*_u16(a,uint32(A)+20))
if d9!=ea{n=v
goto i
}
bs=int32(*_u8(a,uint32(z)+22))
bt=1
bu=bs&bt
bv=int32(*_u8(a,uint32(A)+22))
if bu!=bv&bt{n=v
goto i
}
if(bs^bv)&6!=0{n=v
goto i
}
bw= *_i32(a,uint32(A)+4)
bx= *_i32(a,uint32(z)+4)
if bu==0{goto ap
}
ec=Fn37990(m,bx,bw)
a=m.M
if ec!=0{n=v
goto i
}
aq:by= *_i32(a,uint32(z)+16)
ed= *_i32(a,uint32(A)+16)
if by!=ed{n=v
goto i
}
if by!=0{goto ar
}
ee= *_i32(a,uint32(z)+8)
ef= *_i32(a,uint32(A)+8)
eg=Fn25109(m,ee,ef)
a=m.M
n=base.B2i32(eg!=0)
i:at=n
B:if at==0{goto as
}
B= *_i32(a,uint32(ah)+172)
C= *_i32(a,uint32(l0)+172)
U=0
if B==C{goto at
}
if B==0{D=U
goto l
}
if C==0{D=U
goto l
}
eh= *_i32(a,uint32(B))
ei= *_i32(a,uint32(C))
ej=Fn25108(m,eh,ei)
a=m.M
if ej!=0{D=U
goto l
}
ek= *_i32(a,uint32(B)+4)
el= *_i32(a,uint32(C)+4)
em=Fn25108(m,ek,el)
a=m.M
if em!=0{D=U
goto l
}
en= *_i32(a,uint32(B)+8)
eo= *_i32(a,uint32(C)+8)
ep=Fn25108(m,en,eo)
a=m.M
if ep!=0{D=U
goto l
}
eq= *_i32(a,uint32(B)+12)
er= *_i32(a,uint32(C)+12)
es=Fn25108(m,eq,er)
a=m.M
if es!=0{D=U
goto l
}
et= *_i32(a,uint32(B)+16)
eu= *_i32(a,uint32(C)+16)
ev=Fn25108(m,et,eu)
a=m.M
D=base.B2i32(ev==0)
l:bz=D
au:if bz==0{goto av
}
au= *_i32(a,uint32(l1)+8)
ew=int32(*_u8(a,uint32(au)+188))
ex=int32(*_u8(a,uint32(l0)+188))
if ew!=ex{goto aw
}
E= *_i32(a,uint32(au)+180)
F= *_i32(a,uint32(l0)+180)
w=0
if E==F{goto ax
}
if E==0{o=w
goto j
}
if F==0{o=w
goto j
}
ey=int32(*_u16(a,uint32(E)+20))
ez=int32(*_u16(a,uint32(F)+20))
if ey!=ez{o=w
goto j
}
bA=int32(*_u8(a,uint32(E)+22))
bB=1
bC=bA&bB
bD=int32(*_u8(a,uint32(F)+22))
if bC!=bD&bB{o=w
goto j
}
if(bA^bD)&6!=0{o=w
goto j
}
bE= *_i32(a,uint32(F)+4)
bF= *_i32(a,uint32(E)+4)
if bC==0{goto ay
}
eB=Fn37990(m,bF,bE)
a=m.M
if eB!=0{o=w
goto j
}
az:bG= *_i32(a,uint32(E)+16)
eC= *_i32(a,uint32(F)+16)
if bG!=eC{o=w
goto j
}
if bG!=0{goto aA
}
eD= *_i32(a,uint32(E)+8)
eE= *_i32(a,uint32(F)+8)
eF=Fn25109(m,eD,eE)
a=m.M
o=base.B2i32(eF!=0)
j:av=o
C:if av==0{goto aB
}
G= *_i32(a,uint32(au)+184)
H= *_i32(a,uint32(l0)+184)
V=0
if G==H{goto aC
}
if G==0{I=V
goto m
}
if H==0{I=V
goto m
}
eG= *_i32(a,uint32(G))
eH= *_i32(a,uint32(H))
eI=Fn25108(m,eG,eH)
a=m.M
if eI!=0{I=V
goto m
}
eJ= *_i32(a,uint32(G)+4)
eK= *_i32(a,uint32(H)+4)
eL=Fn25108(m,eJ,eK)
a=m.M
if eL!=0{I=V
goto m
}
eM= *_i32(a,uint32(G)+8)
eN= *_i32(a,uint32(H)+8)
eO=Fn25108(m,eM,eN)
a=m.M
if eO!=0{I=V
goto m
}
eP= *_i32(a,uint32(G)+12)
eQ= *_i32(a,uint32(H)+12)
eR=Fn25108(m,eP,eQ)
a=m.M
if eR!=0{I=V
goto m
}
eS= *_i32(a,uint32(G)+16)
eT= *_i32(a,uint32(H)+16)
eU=Fn25108(m,eS,eT)
a=m.M
I=base.B2i32(eU==0)
m:bH=I
aD:if bH==0{goto aE
}
eV= *_i32(a,uint32(l1)+8)
bI=int32(*_u8(a,uint32(eV)+188))
if 8<uint32(bI){goto u
}
if int32(1)<<(uint(bI)%32)&268==0{goto u
}
eW= *_i32(a,uint32(l1)+4)
e=eW+616
eX=int32(*_u8(a,uint32(e)+77))
f=l0+352
eY=int32(*_u8(a,uint32(f)+77))
if eX!=eY{goto b
}
eZ= *_i32(a,uint32(e)+72)
e0= *_i32(a,uint32(f)+72)
if eZ!=e0{goto b
}
e1=int32(*_u8(a,uint32(e)+76))
e2=int32(*_u8(a,uint32(f)+76))
if e1!=e2{goto b
}
e3=int32(*_u8(a,uint32(f)+78))
e4=int32(*_u8(a,uint32(e)+78))
if(e3^e4)&15!=0{goto b
}
e5= *_i32(a,uint32(e)+52)
e6= *_i32(a,uint32(f)+52)
e7=Fn25343(m,e5,e6)
a=m.M
if e7==0{goto b
}
e8= *_i32(a,uint32(e)+56)
e9= *_i32(a,uint32(f)+56)
fa=Fn25343(m,e8,e9)
a=m.M
if fa==0{goto b
}
fb= *_i32(a,uint32(e)+60)
fc= *_i32(a,uint32(f)+60)
fd=Fn25343(m,fb,fc)
a=m.M
if fd==0{goto b
}
fe= *_i32(a,uint32(e)+64)
ff= *_i32(a,uint32(f)+64)
fg=Fn25343(m,fe,ff)
a=m.M
if fg==0{goto b
}
fh= *_i32(a,uint32(e))
fi= *_i32(a,uint32(f))
fj=Fn25107(m,fh,fi)
a=m.M
if fj==0{goto b
}
fk= *_i32(a,uint32(e)+4)
fl= *_i32(a,uint32(f)+4)
fm=Fn25107(m,fk,fl)
a=m.M
if fm==0{goto b
}
fn= *_i32(a,uint32(e)+8)
fo= *_i32(a,uint32(f)+8)
fp=Fn25107(m,fn,fo)
a=m.M
if fp==0{goto b
}
fq= *_i32(a,uint32(e)+12)
fr= *_i32(a,uint32(f)+12)
fs=Fn25107(m,fq,fr)
a=m.M
if fs==0{goto b
}
ft= *_i32(a,uint32(e)+16)
fu= *_i32(a,uint32(f)+16)
fv=Fn25109(m,ft,fu)
a=m.M
if fv==0{goto b
}
fw= *_i32(a,uint32(e)+20)
fx= *_i32(a,uint32(f)+20)
fy=Fn25109(m,fw,fx)
a=m.M
if fy==0{goto b
}
fz= *_i32(a,uint32(e)+68)
fA= *_i32(a,uint32(f)+68)
fB=Fn25109(m,fz,fA)
a=m.M
if fB==0{goto b
}
fC= *_i32(a,uint32(e)+24)
fD= *_i32(a,uint32(f)+24)
fE=Fn25109(m,fC,fD)
a=m.M
if fE==0{goto b
}
fF= *_i32(a,uint32(e)+32)
fG= *_i32(a,uint32(f)+32)
fH=Fn25107(m,fF,fG)
a=m.M
if fH==0{goto b
}
fI= *_i32(a,uint32(e)+28)
fJ= *_i32(a,uint32(f)+28)
fK=Fn25107(m,fI,fJ)
a=m.M
if fK==0{goto b
}
fL= *_i32(a,uint32(e)+36)
fM= *_i32(a,uint32(f)+36)
fN=Fn25109(m,fL,fM)
a=m.M
if fN==0{goto b
}
fO= *_i32(a,uint32(e)+40)
fP= *_i32(a,uint32(f)+40)
fQ=Fn25107(m,fO,fP)
a=m.M
if fQ==0{goto b
}
fR= *_i32(a,uint32(e)+44)
fS= *_i32(a,uint32(f)+44)
fT=Fn25109(m,fR,fS)
a=m.M
if fT==0{goto b
}
fU= *_i32(a,uint32(e)+48)
fV= *_i32(a,uint32(f)+48)
fW=Fn25108(m,fU,fV)
a=m.M
if fW!=0{goto b
}
bJ=1
aF:if bJ!=0{goto u
}
b=0
goto a
ak:if T!=0{goto t
}
b=0
goto a
aG:c4= *_i32(a,uint32(l1)+4)
c=c4+520
c5=int32(*_u8(a,uint32(c)+77))
d=l0+272
c6=int32(*_u8(a,uint32(d)+77))
if c5!=c6{goto c
}
c7= *_i32(a,uint32(c)+72)
c8= *_i32(a,uint32(d)+72)
if c7!=c8{goto c
}
c9=int32(*_u8(a,uint32(c)+76))
da=int32(*_u8(a,uint32(d)+76))
if c9!=da{goto c
}
db=int32(*_u8(a,uint32(d)+78))
dc=int32(*_u8(a,uint32(c)+78))
if(db^dc)&15!=0{goto c
}
dd= *_i32(a,uint32(c)+52)
de= *_i32(a,uint32(d)+52)
df=Fn25343(m,dd,de)
a=m.M
if df==0{goto c
}
dg= *_i32(a,uint32(c)+56)
dh= *_i32(a,uint32(d)+56)
di=Fn25343(m,dg,dh)
a=m.M
if di==0{goto c
}
dj= *_i32(a,uint32(c)+60)
dk= *_i32(a,uint32(d)+60)
dl=Fn25343(m,dj,dk)
a=m.M
if dl==0{goto c
}
dm= *_i32(a,uint32(c)+64)
dn= *_i32(a,uint32(d)+64)
do=Fn25343(m,dm,dn)
a=m.M
if do==0{goto c
}
dp= *_i32(a,uint32(c))
dq= *_i32(a,uint32(d))
dr=Fn25107(m,dp,dq)
a=m.M
if dr==0{goto c
}
ds= *_i32(a,uint32(c)+4)
dt= *_i32(a,uint32(d)+4)
du=Fn25107(m,ds,dt)
a=m.M
if du==0{goto c
}
dv= *_i32(a,uint32(c)+8)
dw= *_i32(a,uint32(d)+8)
dx=Fn25107(m,dv,dw)
a=m.M
if dx==0{goto c
}
dy= *_i32(a,uint32(c)+12)
dz= *_i32(a,uint32(d)+12)
dA=Fn25107(m,dy,dz)
a=m.M
if dA==0{goto c
}
dB= *_i32(a,uint32(c)+16)
dC= *_i32(a,uint32(d)+16)
dD=Fn25109(m,dB,dC)
a=m.M
if dD==0{goto c
}
dE= *_i32(a,uint32(c)+20)
dF= *_i32(a,uint32(d)+20)
dG=Fn25109(m,dE,dF)
a=m.M
if dG==0{goto c
}
dH= *_i32(a,uint32(c)+68)
dI= *_i32(a,uint32(d)+68)
dJ=Fn25109(m,dH,dI)
a=m.M
if dJ==0{goto c
}
dK= *_i32(a,uint32(c)+24)
dL= *_i32(a,uint32(d)+24)
dM=Fn25109(m,dK,dL)
a=m.M
if dM==0{goto c
}
dN= *_i32(a,uint32(c)+32)
dO= *_i32(a,uint32(d)+32)
dP=Fn25107(m,dN,dO)
a=m.M
if dP==0{goto c
}
dQ= *_i32(a,uint32(c)+28)
dR= *_i32(a,uint32(d)+28)
dS=Fn25107(m,dQ,dR)
a=m.M
if dS==0{goto c
}
dT= *_i32(a,uint32(c)+36)
dU= *_i32(a,uint32(d)+36)
dV=Fn25109(m,dT,dU)
a=m.M
if dV==0{goto c
}
dW= *_i32(a,uint32(c)+40)
dX= *_i32(a,uint32(d)+40)
dY=Fn25107(m,dW,dX)
a=m.M
if dY==0{goto c
}
dZ= *_i32(a,uint32(c)+44)
d0= *_i32(a,uint32(d)+44)
d1=Fn25109(m,dZ,d0)
a=m.M
if d1==0{goto c
}
d2= *_i32(a,uint32(c)+48)
d3= *_i32(a,uint32(d)+48)
d4=Fn25108(m,d2,d3)
a=m.M
if d4!=0{goto c
}
br=1
aH:if br==0{b=0
goto a
}
goto t
al:c0= *_i32(a,uint32(l1)+8)
bq= *_i32(a,uint32(c0)+36)
c1=int32(*_u8(a,uint32(bq)+25))
if c1&128==0{goto aI
}
c2= *_i32(a,uint32(l0)+36)
iL= *_i64(a,uint32(c2)+16)
iM= *_i64(a,uint32(bq)+8)
if iL==iM{goto aG
}
b=0
goto a
aI:b=0
goto a
c:br=0
goto aH
am:b=0
goto a
an:b=0
goto a
ao:at=1
goto B
ap:eb=Fn25109(m,bx,bw)
a=m.M
if eb!=0{goto aq
}
n=v
goto i
ar:at=1
goto B
as:b=0
goto a
at:bz=1
goto au
av:b=0
goto a
aw:b=0
goto a
ax:av=1
goto C
ay:eA=Fn25109(m,bF,bE)
a=m.M
if eA!=0{goto az
}
o=w
goto j
aA:av=1
goto C
aB:b=0
goto a
aC:bH=1
goto aD
aE:b=0
goto a
u:bK=0
fX= *_i32(a,uint32(l1)+8)
fY= *_i32(a,uint32(fX)+36)
fZ=int32(*_u8(a,uint32(fY)+24))
if fZ&1==bK{goto aJ
}
aK:f1= *_i32(a,uint32(l1)+4)
g=f1+520
f2=int32(*_u8(a,uint32(g)+77))
h=l0+272
f3=int32(*_u8(a,uint32(h)+77))
if f2!=f3{goto d
}
f4= *_i32(a,uint32(g)+72)
f5= *_i32(a,uint32(h)+72)
if f4!=f5{goto d
}
f6=int32(*_u8(a,uint32(g)+76))
f7=int32(*_u8(a,uint32(h)+76))
if f6!=f7{goto d
}
f8=int32(*_u8(a,uint32(h)+78))
f9=int32(*_u8(a,uint32(g)+78))
if(f8^f9)&15!=0{goto d
}
ga= *_i32(a,uint32(g)+52)
gb= *_i32(a,uint32(h)+52)
gc=Fn25343(m,ga,gb)
a=m.M
if gc==0{goto d
}
gd= *_i32(a,uint32(g)+56)
ge= *_i32(a,uint32(h)+56)
gf=Fn25343(m,gd,ge)
a=m.M
if gf==0{goto d
}
gg= *_i32(a,uint32(g)+60)
gh= *_i32(a,uint32(h)+60)
gi=Fn25343(m,gg,gh)
a=m.M
if gi==0{goto d
}
gj= *_i32(a,uint32(g)+64)
gk= *_i32(a,uint32(h)+64)
gl=Fn25343(m,gj,gk)
a=m.M
if gl==0{goto d
}
gm= *_i32(a,uint32(g))
gn= *_i32(a,uint32(h))
gp=Fn25107(m,gm,gn)
a=m.M
if gp==0{goto d
}
gq= *_i32(a,uint32(g)+4)
gr= *_i32(a,uint32(h)+4)
gs=Fn25107(m,gq,gr)
a=m.M
if gs==0{goto d
}
gt= *_i32(a,uint32(g)+8)
gu= *_i32(a,uint32(h)+8)
gv=Fn25107(m,gt,gu)
a=m.M
if gv==0{goto d
}
gw= *_i32(a,uint32(g)+12)
gx= *_i32(a,uint32(h)+12)
gy=Fn25107(m,gw,gx)
a=m.M
if gy==0{goto d
}
gz= *_i32(a,uint32(g)+16)
gA= *_i32(a,uint32(h)+16)
gB=Fn25109(m,gz,gA)
a=m.M
if gB==0{goto d
}
gC= *_i32(a,uint32(g)+20)
gD= *_i32(a,uint32(h)+20)
gE=Fn25109(m,gC,gD)
a=m.M
if gE==0{goto d
}
gF= *_i32(a,uint32(g)+68)
gG= *_i32(a,uint32(h)+68)
gH=Fn25109(m,gF,gG)
a=m.M
if gH==0{goto d
}
gI= *_i32(a,uint32(g)+24)
gJ= *_i32(a,uint32(h)+24)
gK=Fn25109(m,gI,gJ)
a=m.M
if gK==0{goto d
}
gL= *_i32(a,uint32(g)+32)
gM= *_i32(a,uint32(h)+32)
gN=Fn25107(m,gL,gM)
a=m.M
if gN==0{goto d
}
gO= *_i32(a,uint32(g)+28)
gP= *_i32(a,uint32(h)+28)
gQ=Fn25107(m,gO,gP)
a=m.M
if gQ==0{goto d
}
gR= *_i32(a,uint32(g)+36)
gS= *_i32(a,uint32(h)+36)
gT=Fn25109(m,gR,gS)
a=m.M
if gT==0{goto d
}
gU= *_i32(a,uint32(g)+40)
gV= *_i32(a,uint32(h)+40)
gW=Fn25107(m,gU,gV)
a=m.M
if gW==0{goto d
}
gX= *_i32(a,uint32(g)+44)
gY= *_i32(a,uint32(h)+44)
gZ=Fn25109(m,gX,gY)
a=m.M
if gZ==0{goto d
}
g0= *_i32(a,uint32(g)+48)
g1= *_i32(a,uint32(h)+48)
g2=Fn25108(m,g0,g1)
a=m.M
if g2!=0{goto d
}
bL=1
aL:if bL==0{bM=bK
goto aM
}
aN:bM=1
aM:if bM==0{goto aO
}
aa=1
aw=int32(*_u16(a,uint32(l1)+32))
if aw&aa==0{K=aa
goto n
}
J= *_i32(a,uint32(l1)+4)
g3=int32(*_u8(a,uint32(J)+2106))
if g3&6==0{K=aa
goto n
}
g4= *_i32(a,uint32(l1)+8)
g5= *_i32(a,uint32(g4)+36)
g6=int32(*_u8(a,uint32(g5)+8))
if g6&1==0{K=aa
goto n
}
g7=int32(*_u8(a,uint32(l0)+460))
if g7!=0{K=aa
goto n
}
g8= *_i32(a,uint32(J)+1072)
bN=g8&1073741824
g9=int32(*_u8(a,uint32(J)+1077))
if g9&16!=0{goto aP
}
ai=0
if bN==ai{K=ai
goto n
}
bP= *_i32(a,uint32(J)+2064)
if bP!=0{goto aQ
}
aR:Fn24489(m,J,9046038,0)
a=m.M
hf=m.ExcPending
if hf!=0{goto e
}
K=ai
n:bQ=K
aS:if bQ==0{goto aT
}
ay=1
hg=int32(*_u8(a,uint32(l1)+32))
if hg&128!=0{b=ay
goto a
}
x=0
hh= *_i32(a,uint32(l1)+8)
L= *_i32(a,uint32(hh)+28)
N= *_i32(a,uint32(l0)+28)
if L==N{goto aU
}
if L==0{O=x
goto o
}
if N==0{O=x
goto o
}
hi= *_i32(a,uint32(L))
hj= *_i32(a,uint32(N))
hk=Fn25108(m,hi,hj)
a=m.M
if hk!=0{O=x
goto o
}
hl= *_i32(a,uint32(L)+4)
hm= *_i32(a,uint32(N)+4)
hn=Fn25108(m,hl,hm)
a=m.M
if hn!=0{O=x
goto o
}
ho= *_i32(a,uint32(L)+8)
hp= *_i32(a,uint32(N)+8)
hq=Fn25108(m,ho,hp)
a=m.M
if hq!=0{O=x
goto o
}
hr= *_i32(a,uint32(L)+12)
hs= *_i32(a,uint32(N)+12)
ht=Fn25108(m,hr,hs)
a=m.M
if ht!=0{O=x
goto o
}
hu= *_i32(a,uint32(L)+16)
hv= *_i32(a,uint32(N)+16)
hw=Fn25108(m,hu,hv)
a=m.M
O=base.B2i32(hw==0)
o:bR=O
aV:if bR==0{goto aW
}
aX:az=1
D:if az==0{goto aY
}
hP= *_i32(a,uint32(l1)+8)
hQ= *_i32(a,uint32(hP)+36)
hR= *_i32(a,uint32(hQ)+8)
if hR&-1073741821==0{goto v
}
hS= *_i32(a,uint32(l1)+4)
hT=Fn24328(m,hS,l0)
a=m.M
hU=m.ExcPending
if hU!=0{goto e
}
hV= *_i32(a,uint32(l1)+4)
aA=int32(*_u8(a,uint32(hV)+2106))
switch hT-20{case 0:goto aZ
default:case 10:goto a0
}
if aA&1==0{goto k
}
v:aB= *_i32(a,uint32(l1)+8)
hW= *_i32(a,uint32(aB)+36)
ch= *_i64(a,uint32(hW)+16)
if ch&48!=0{goto a1
}
if ch&12==0{goto w
}
ab=0
ac=Fn25192(m,aB,8746198)
a=m.M
h1=m.ExcPending
if h1!=0{goto e
}
ad=Fn25192(m,l0,8746198)
a=m.M
h2=m.ExcPending
if h2!=0{goto e
}
if ac==0{X=ab
goto q
}
if ad==0{X=ab
goto q
}
aI= *_i32(a,uint32(ac)+88)
aJ= *_i32(a,uint32(ad)+88)
bV=0
if aI==bV{goto E
}
if aJ==0{goto E
}
aK=aI
aL=aJ
bW=bV
a2:bX=int32(*_u8(a,uint32(aL)))
bY=int32(*_u8(a,uint32(aK)))
aM=bW|base.I32_extend8_s(bX^bY)
if bY==0{aN=aM
goto F
}
bZ=1
if bX!=0{aK=aK+bZ
aL=aL+bZ
bW=aM
goto a2
}
aN=aM
F:if aN!=0{X=ab
goto q
}
aO= *_i32(a,uint32(ac)+92)
aP= *_i32(a,uint32(ad)+92)
b0=0
if aO==b0{goto G
}
if aP==0{goto G
}
aQ=aO
aR=aP
b1=b0
a3:b2=int32(*_u8(a,uint32(aR)))
b3=int32(*_u8(a,uint32(aQ)))
aS=b1|base.I32_extend8_s(b2^b3)
if b3==0{aT=aS
goto H
}
b4=1
if b2!=0{aQ=aQ+b4
aR=aR+b4
b1=aS
goto a3
}
aT=aS
H:if aT!=0{X=ab
goto q
}
h3=int32(*_u8(a,uint32(ac)+154))
h4=int32(*_u8(a,uint32(ad)+154))
if h3!=h4{X=ab
goto q
}
h5=int32(*_u8(a,uint32(ac)+153))
h6=int32(*_u8(a,uint32(ad)+153))
X=base.B2i32(uint32(h5)<=uint32(h6))
q:if X!=0{goto w
}
k:b5=0
a4:if b5==0{goto a5
}
h7=int32(*_u8(a,uint32(l1)+33))
if h7&1!=0{b=ay
goto a
}
h8=m.G0
Y=h8-32
m.G0=Y
b6= *_i32(a,uint32(l0)+444)
if b6==0{goto s
}
h9=int32(*_u8(a,uint32(l1)+32))
if h9&1==0{goto s
}
ia= *_i32(a,uint32(l1)+4)
ib= *_i32(a,uint32(ia)+20)
ic= *_i32(a,uint32(ib)+12)
if uint32(ic)<=uint32(b6){goto a6
}
ii= *_i32(a,uint32(l0)+444)
ak=0
ij= *_i32(a,uint32(l1)+4)
ik=Fn24338(m,ij,l0)
a=m.M
il=m.ExcPending
if il!=0{goto e
}
y= *_i32(a,uint32(l1)+4)
if uint32(ik)<=uint32(ii){goto a7
}
if y==0{goto s
}
iq=int32(*_u8(a,uint32(y)+1075))
if iq&64==0{goto s
}
b9= *_i32(a,uint32(y)+2064)
if b9!=0{goto a8
}
a9:Fn24489(m,y,9003596,0)
a=m.M
is=m.ExcPending
if is!=0{goto e
}
s:j=1
f:m.G0=Y+32
if j==0{goto ba
}
ca= *_i32(a,uint32(l1)+4)
iN= *_i64(a,uint32(ca)+440)
if iN<=0{ce=ca
goto I
}
cb=l1+16
cc=l0+104
iO= *_i64(a,uint32(cb))
iP= *_i64(a,uint32(cc))
aW=iO-iP
if 9223372036854774<aW{goto bb
}
if aW< -9223372036854774{goto bc
}
it= *_i32(a,uint32(cb)+8)
iu= *_i32(a,uint32(cc)+8)
iv=base.I32_div_s(it-iu,int32(1000))
aX=base.I64_extend_i32_s(iv)+aW*1000
J:aU= *_i32(a,uint32(l1)+4)
iQ= *_i64(a,uint32(aU)+440)
if aX<=iQ{ce=aU
goto I
}
cd=0
iw= *_i32(a,uint32(l0)+444)
if iw!=0{b=cd
goto a
}
Fn24421(m,aU,l0,0)
a=m.M
ix=m.ExcPending
if ix!=0{goto e
}
b=cd
goto a
b:bJ=0
goto aF
aJ:f0=int32(*_u8(a,uint32(l1)+32))
if f0&32==0{goto aN
}
goto aK
d:bL=0
goto aL
aO:b=0
goto a
aP:if bN==0{ax=aw
goto K
}
bO= *_i32(a,uint32(J)+2064)
if bO!=0{goto bd
}
be:Fn24489(m,J,8502113,0)
a=m.M
hb=m.ExcPending
if hb!=0{goto e
}
hc=int32(*_u16(a,uint32(l1)+32))
ax=hc
K: *_i32(a,uint32(l1))=0
hd=ax|128
*_u16(a,uint32(l1)+32)=uint16(hd)
bQ=1
goto aS
bd:ha= *_i32(a,uint32(bO)+4)
if ha<=0{ax=aw
goto K
}
goto be
aQ:he= *_i32(a,uint32(bP)+4)
if he<=0{K=ai
goto n
}
goto aR
aT:b=0
goto a
aU:bR=1
goto aV
aW:hx= *_i32(a,uint32(l1)+8)
hy= *_i32(a,uint32(hx)+28)
if hy!=0{az=x
goto D
}
hz= *_i32(a,uint32(l1)+4)
P= *_i32(a,uint32(hz)+2092)
Q= *_i32(a,uint32(l0)+28)
W=0
if P==Q{goto bf
}
if P==0{R=W
goto p
}
if Q==0{R=W
goto p
}
hA= *_i32(a,uint32(P))
hB= *_i32(a,uint32(Q))
hC=Fn25108(m,hA,hB)
a=m.M
if hC!=0{R=W
goto p
}
hD= *_i32(a,uint32(P)+4)
hE= *_i32(a,uint32(Q)+4)
hF=Fn25108(m,hD,hE)
a=m.M
if hF!=0{R=W
goto p
}
hG= *_i32(a,uint32(P)+8)
hH= *_i32(a,uint32(Q)+8)
hI=Fn25108(m,hG,hH)
a=m.M
if hI!=0{R=W
goto p
}
hJ= *_i32(a,uint32(P)+12)
hK= *_i32(a,uint32(Q)+12)
hL=Fn25108(m,hJ,hK)
a=m.M
if hL!=0{R=W
goto p
}
hM= *_i32(a,uint32(P)+16)
hN= *_i32(a,uint32(Q)+16)
hO=Fn25108(m,hM,hN)
a=m.M
R=base.B2i32(hO==0)
p:bS=R
bg:if bS==0{az=x
goto D
}
goto aX
bf:bS=1
goto bg
aY:b=0
goto a
w:b5=1
goto a4
aZ:if aA&2!=0{goto v
}
goto k
a0:if aA&4!=0{goto v
}
goto k
a1:aC=Fn24535(m,aB+44,8746260,20)
a=m.M
hX=m.ExcPending
if hX!=0{goto e
}
aD=Fn24535(m,l0+44,8746260,20)
a=m.M
hY=m.ExcPending
if hY!=0{goto e
}
if aC==0{goto k
}
if aD==0{goto k
}
aE= *_i32(a,uint32(aC)+12)
aF= *_i32(a,uint32(aD)+12)
if aE==0{goto L
}
if aF==0{goto L
}
hZ=Fn37990(m,aE,aF)
a=m.M
bT=base.B2i32(hZ==0)
bh:if bT==0{goto k
}
aG= *_i32(a,uint32(aC)+8)
aH= *_i32(a,uint32(aD)+8)
if aG==0{goto M
}
if aH==0{goto M
}
h0=Fn37990(m,aG,aH)
a=m.M
bU=base.B2i32(h0==0)
bi:if bU==0{goto k
}
goto w
L:bT=base.B2i32(aE|aF==0)
goto bh
M:bU=base.B2i32(aG|aH==0)
goto bi
E:aN=base.B2i32(aI|aJ!=0)
goto F
G:aT=base.B2i32(aO|aP!=0)
goto H
a5:b=0
goto a
a6:ae=0
aj= *_i32(a,uint32(l1)+4)
if aj==ae{j=ae
goto f
}
id=int32(*_u8(a,uint32(aj)+1075))
if id&64==0{j=ae
goto f
}
b7= *_i32(a,uint32(aj)+2064)
if b7!=0{goto bj
}
bk:ig= *_i32(a,uint32(l0)+444)
*_i32(a,uint32(Y)+16)=ig
Fn24489(m,aj,9514560,Y+16)
a=m.M
ih=m.ExcPending
if ih!=0{goto e
}
j=ae
goto f
bj:ie= *_i32(a,uint32(b7)+4)
if ie<=0{j=ae
goto f
}
goto bk
a7:if y==0{j=ak
goto f
}
im=int32(*_u8(a,uint32(y)+1075))
if im&64==0{j=ak
goto f
}
b8= *_i32(a,uint32(y)+2064)
if b8!=0{goto bl
}
bm:io= *_i32(a,uint32(l0)+444)
*_i32(a,uint32(Y))=io
Fn24489(m,y,9514572,Y)
a=m.M
ip=m.ExcPending
if ip!=0{goto e
}
j=ak
goto f
bl:in= *_i32(a,uint32(b8)+4)
if in<=0{j=ak
goto f
}
goto bm
a8:ir= *_i32(a,uint32(b9)+4)
if ir<=0{j=1
goto f
}
goto a9
ba:b=0
goto a
I:iy= *_i32(a,uint32(l0)+444)
if iy!=0{goto N
}
iz=Fn24427(m,l0,ce,l1+16)
a=m.M
iA=m.ExcPending
if iA!=0{goto e
}
if iz!=0{goto N
}
aV=0
Z= *_i32(a,uint32(l1)+4)
if Z!=0{goto bn
}
cg=0
bo:Fn24421(m,cg,l0,0)
a=m.M
iH=m.ExcPending
if iH!=0{goto e
}
b=aV
goto a
bb:aX=9223372036854775807
goto J
bc:aX=int64(-9223372036854775807-1)
goto J
N: *_i32(a,uint32(l1))=l0
b=ay
goto a
bn:iB=int32(*_u8(a,uint32(Z)+1075))
if iB&64==0{goto bp
}
cf= *_i32(a,uint32(Z)+2064)
if cf==0{goto O
}
iD= *_i32(a,uint32(cf)+4)
if 0<iD{goto O
}
Fn24421(m,Z,l0,0)
a=m.M
iE=m.ExcPending
if iE!=0{goto e
}
b=aV
goto a
bp:Fn24421(m,Z,l0,0)
a=m.M
iC=m.ExcPending
if iC!=0{goto e
}
b=aV
goto a
O:iR= *_i64(a,uint32(l0))
*_i64(a,uint32(S))=iR
Fn24489(m,Z,8844430,S)
a=m.M
iF=m.ExcPending
if iF!=0{goto e
}
iG= *_i32(a,uint32(l1)+4)
cg=iG
goto bo
}
func Fn30132(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aG,jW,b,eq,jX,be,aH,jY,k,er,bf,bg,cb,p,es,et int32
var eu,ev,ew,ex,jZ,j0,cc,q,r,cd,s,ce,bh,cf,ey,ez int32
var eA,aI,j1,cg,j2,j3,eB,bi,ch,eC,eD,eE,eF,eG,eH,ci int32
var eI,l,aJ,h,cj,t,eJ,eK,eL,eM,eN,eO,j4,j5,ck,u int32
var v,cl,w,cm,bj,cn,eP,eQ,eR,aK,j6,co,j7,j8,eS,bk int32
var cp,eT,eU,eV,eW,eX,eY,cq,eZ,aL,bl,cr,x,e0,e1,e2 int32
var e3,e4,e5,j9,ka,cs,y,z,ct,A,cu,bm,cv,e6,e7,e8 int32
var aM,kb,cw,kc,kd,e9,bn,cx,fa,fb,fc,fd,fe,ff,cy,fg int32
var B,bo,cz,C,fh,fi,fj,fk,fl,fm,ke,kf,cA,D,E,cB int32
var F,cC,bp,cD,fn,fo,fp,aN,kg,cE,kh,ki,fq,bq,cF,fr int32
var fs,ft,fu,fv,fw,cG,fx,G,cH,H,fy,fz,fA,fB,fC,fD int32
var kj,kk,cI,I,J,cJ,K,cK,br,cL,fE,fF,fG,aO,kl,cM int32
var km,kn,fH,bs,cN,fI,fJ,fK,fL,fM,fN,cO,fO,bt,cP,L int32
var fP,fQ,fR,fS,fT,fU,ko,kp,cQ,N,O,cR,P,cS,bu,cT int32
var fV,fW,fX,aP,kq,cU,kr,ks,fY,bv,cV,fZ,f0,f1,f2,f3 int32
var f4,cW,f5,aQ,f6,bw,cX,Q,f7,f8,f9,ga,gb,gc,kt,ku int32
var cY,R,S,cZ,T,c0,bx,c1,gd,ge,gf,aR,kv,c2,kw,kx int32
var gg,by,c3,gh,gi,gj,gk,gl,gm,c4,gn,gp,bz,aS,i,U int32
var gq,e,c5,aT,bA,ky,gr,aU,n,kz,V,g,kA,kB,kC,kD int32
var gs,gt,kE,kF,W,bB,kG,bC,X,kH,kI,gu,gv,gw,kJ,bD int32
var c6,gx,gy,gz,c,j,gA,c7,gB,gC,bE,gD,gE,kK,gF,gG int32
var bF,gH,c8,c9,Y,aV,gI,f,da,gJ,Z,gK,bG,kL,aW,gL int32
var kM,bH,kN,gM,kO,gN,kP,gO,kQ,kR,gP,kS,db,gQ,dc,gR int32
var kT,gS,gT,kU,gU,gV,kV,kW,kX,kY,kZ,k0,k1,k2,k3,k4 int32
var k5,k6,k7,k8,k9,la,gW,d,aX,bI,dd,aa,gX,gY,gZ,g0 int32
var g1,g2,lb,lc,de,ab,ac,df,ad,dg,bJ,dh,g3,g4,g5,aY int32
var ld,di,le,lf,g6,bK,dj,g7,g8,g9,ha,hb,hc,dk,hd,dl int32
var lg,bL,bM,dm,ae,he,hf,hg,hh,hi,hj,lh,li,dn,af,ag int32
var do,ah,dp,bN,dq,hk,hl,hm,aZ,lj,dr,lk,ll,hn,bO,ds int32
var ho,hp,hq,hr,hs,ht,dt,hu,hv,hw,lm,du,dv,hx,ln,hy int32
var hz,hA,hB,dw,dx,lo,hC,lp,hD,lq,a0,bP,dy,bQ,lr,dz int32
var bR,hE,dA,dB,a1,hF,a2,a3,dC,ai,hG,hH,hI,hJ,hK,hL int32
var ls,lt,dD,aj,ak,dE,al,dF,bS,dG,hM,hN,hO,a4,lu,dH int32
var lv,lw,hP,bT,dI,hQ,hR,hS,hT,hU,hV,dJ,hW,hX,bU,bV int32
var dK,am,hY,hZ,h0,h1,h2,h3,lx,ly,dL,an,ao,dM,ap,dN int32
var bW,dO,h4,h5,h6,a5,lz,dP,lA,lB,h7,bX,dQ,h8,h9,ia int32
var ib,ic,id,dR,ie,a6,ig,bY,bZ,dS,aq,ih,ii,ij,ik,il int32
var im,lC,lD,dT,ar,as,dU,at,dV,b0,dW,in,io,ip,a7,lE int32
var dX,lF,lG,iq,b1,dY,ir,is,it,iu,iv,iw,dZ,ix,a8,d0 int32
var au,iy,iz,iA,iB,iC,iD,lH,lI,d1,av,aw,d2,ax,d3,b2 int32
var d4,iE,iF,iG,a9,lJ,d5,lK,lL,iH,b3,d6,iI,iJ,iK,iL int32
var iM,iN,d7,iO,d8,b4,iP,iQ,b5,lM,d9,b6,lN,ba,ea,ay int32
var iR,iS,iT,iU,iV,iW,lO,lP,eb,az,aA,ec,aB,ed,b7,ee int32
var iX,iY,iZ,bb,lQ,ef,lR,lS,i0,b8,eg,i1,i2,i3,i4,i5 int32
var i6,eh,i7,i8,bc,ei,aC,i9,ja,jb,jc,jd,je,lT,lU,ej int32
var aD,aE,ek,aF,el,b9,em,jf,jg,jh,bd,lV,en,lW,lX,ji int32
var ca,eo,jj,jk,jl,jm,jn,jo,ep,jp,jq int32
var jr,js,jt,ju,jv,jw,jx,jy,jz,jA,jB,jC,o,jD,jE,jF int64
var jG,jH,jI,jJ,jK,jL,jM,jN,jO,jP,jQ,jR,jS,jT,jU,jV int64
aG=0
jW=m.G0
b=jW-224
m.G0=b
*_i64(a,uint32(b)+8)=0
eq= *_i32(a,uint32(l3))
if aG<eq{goto ay
}
az:bf=1
bg=4
cb= *_i32(a,uint32(l0))
p= *_i32(a,uint32(l0)+4)
if 32<=p+bg{goto aA
}
if p<16{eG=bf
eH=bg
ci=p
eI=cb
goto u
}
eu=bf
ev=bg
ew=p
ex=cb
aB:jZ= *_i32(a,uint32(l0)+16)
j0= *_i32(a,uint32(l0)+12)
cc=ew
q=j0
r=jZ
cd=ex
aC:if uint32(q+2)<=uint32(r){bi=q
ch=r
goto d
}
s= *_i32(a,uint32(l0)+8)
ce=r-s
jr=base.I64_extend_i32_s(ce)+32768
if 4294967295<uint64(jr){cg=s
goto v
}
bh=q-s
js=jr+base.I64_extend_i32_u(bh)
if 4294967295<uint64(js){cg=s
goto v
}
cf=base.I32_wrap_i64(js)
if base.B2i32(s!=r)&base.B2i32(uint32(cf)<=uint32(ce))!=0{bi=q
ch=r
goto d
}
ey=int32(uint32(ce*3)>>1)
if uint32(cf)<uint32(ey){goto aD
}
ez=cf
aE:eA=ez&-1024+1024
aI=Fn30193(m,1,eA)
a=m.M
if aI!=0{goto aF
}
j1= *_i32(a,uint32(l0)+8)
cg=j1
v: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=cg
b:m.G0=b+224
return
aG:if 2<k{goto e
}
l= *_i32(a,uint32(b)+8)
if 255<l{goto e
}
aJ= *_i32(a,uint32(b)+12)
if 255<aJ{goto e
}
h=1
cj= *_i32(a,uint32(l0))
t= *_i32(a,uint32(l0)+4)
if 32<=t+h{goto aH
}
if t<16{eX=h
eY=h
cq=t
eZ=cj
goto w
}
eL=h
eM=h
eN=t
eO=cj
aI:j4= *_i32(a,uint32(l0)+16)
j5= *_i32(a,uint32(l0)+12)
ck=eN
u=j5
v=j4
cl=eO
aJ:if uint32(u+2)<=uint32(v){bk=u
cp=v
goto f
}
w= *_i32(a,uint32(l0)+8)
cm=v-w
jt=base.I64_extend_i32_s(cm)+32768
if 4294967295<uint64(jt){co=w
goto x
}
bj=u-w
ju=jt+base.I64_extend_i32_u(bj)
if 4294967295<uint64(ju){co=w
goto x
}
cn=base.I32_wrap_i64(ju)
if base.B2i32(w!=v)&base.B2i32(uint32(cn)<=uint32(cm))!=0{bk=u
cp=v
goto f
}
eP=int32(uint32(cm*3)>>1)
if uint32(cn)<uint32(eP){goto aK
}
eQ=cn
aL:eR=eQ&-1024+1024
aK=Fn30193(m,1,eR)
a=m.M
if aK!=0{goto aM
}
j6= *_i32(a,uint32(l0)+8)
co=j6
x: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=co
aN:aL=1
bl=k-aL
cr= *_i32(a,uint32(l0))
x= *_i32(a,uint32(l0)+4)
if 32<=x+aL{goto aO
}
if x<16{fe=bl
ff=aL
cy=x
fg=cr
goto y
}
e2=bl
e3=aL
e4=x
e5=cr
aP:j9= *_i32(a,uint32(l0)+16)
ka= *_i32(a,uint32(l0)+12)
cs=e4
y=ka
z=j9
ct=e5
aQ:if uint32(y+2)<=uint32(z){bn=y
cx=z
goto g
}
A= *_i32(a,uint32(l0)+8)
cu=z-A
jv=base.I64_extend_i32_s(cu)+32768
if 4294967295<uint64(jv){cw=A
goto z
}
bm=y-A
jw=jv+base.I64_extend_i32_u(bm)
if 4294967295<uint64(jw){cw=A
goto z
}
cv=base.I32_wrap_i64(jw)
if base.B2i32(A!=z)&base.B2i32(uint32(cv)<=uint32(cu))!=0{bn=y
cx=z
goto g
}
e6=int32(uint32(cu*3)>>1)
if uint32(cv)<uint32(e6){goto aR
}
e7=cv
aS:e8=e7&-1024+1024
aM=Fn30193(m,1,e8)
a=m.M
if aM!=0{goto aT
}
kb= *_i32(a,uint32(l0)+8)
cw=kb
z: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=cw
aU:B=1
bo=base.B2i32(B<l)
cz= *_i32(a,uint32(l0))
C= *_i32(a,uint32(l0)+4)
if 32<=C+B{goto aV
}
if C<16{fv=bo
fw=B
cG=C
fx=cz
goto A
}
fj=bo
fk=B
fl=C
fm=cz
aW:ke= *_i32(a,uint32(l0)+16)
kf= *_i32(a,uint32(l0)+12)
cA=fl
D=kf
E=ke
cB=fm
aX:if uint32(D+2)<=uint32(E){bq=D
cF=E
goto h
}
F= *_i32(a,uint32(l0)+8)
cC=E-F
jx=base.I64_extend_i32_s(cC)+32768
if 4294967295<uint64(jx){cE=F
goto B
}
bp=D-F
jy=jx+base.I64_extend_i32_u(bp)
if 4294967295<uint64(jy){cE=F
goto B
}
cD=base.I32_wrap_i64(jy)
if base.B2i32(F!=E)&base.B2i32(uint32(cD)<=uint32(cC))!=0{bq=D
cF=E
goto h
}
fn=int32(uint32(cC*3)>>1)
if uint32(cD)<uint32(fn){goto aY
}
fo=cD
aZ:fp=fo&-1024+1024
aN=Fn30193(m,1,fp)
a=m.M
if aN!=0{goto a0
}
kg= *_i32(a,uint32(l0)+8)
cE=kg
B: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=cE
a1:if B<l{goto a2
}
G=1
a3:if 0<G{goto a4
}
C:if k!=2{goto b
}
bt=8
cP= *_i32(a,uint32(l0))
L= *_i32(a,uint32(l0)+4)
if 32<=L+bt{goto a5
}
if L<16{f3=aJ
f4=bt
cW=L
f5=cP
goto D
}
fR=aJ
fS=bt
fT=L
fU=cP
a6:ko= *_i32(a,uint32(l0)+16)
kp= *_i32(a,uint32(l0)+12)
cQ=fT
N=kp
O=ko
cR=fU
a7:if uint32(N+2)<=uint32(O){bv=N
cV=O
goto i
}
P= *_i32(a,uint32(l0)+8)
cS=O-P
jB=base.I64_extend_i32_s(cS)+32768
if 4294967295<uint64(jB){cU=P
goto E
}
bu=N-P
jC=jB+base.I64_extend_i32_u(bu)
if 4294967295<uint64(jC){cU=P
goto E
}
cT=base.I32_wrap_i64(jC)
if base.B2i32(P!=O)&base.B2i32(uint32(cT)<=uint32(cS))!=0{bv=N
cV=O
goto i
}
fV=int32(uint32(cS*3)>>1)
if uint32(cT)<uint32(fV){goto a8
}
fW=cT
a9:fX=fW&-1024+1024
aP=Fn30193(m,1,fX)
a=m.M
if aP!=0{goto ba
}
kq= *_i32(a,uint32(l0)+8)
cU=kq
E: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=cU
bb:goto b
ay:jX= *_i32(a,uint32(l3)+4)
be=aG
aH=aG
bc:jY=int32(*_u8(a,uint32(be+jX)))
if jY!=0{goto bd
}
k=aH
be:er=be+1
if base.B2i32(k<3)&base.B2i32(er<eq)!=0{be=er
aH=k
goto bc
}
if k!=0{goto aG
}
goto az
bd:if aH<=1{goto bf
}
bg:k=aH+1
goto be
bf: *_i32(a,uint32(b+8+aH<<2))=be
goto bg
u: *_i32(a,uint32(l0)+4)=eH+ci
*_i32(a,uint32(l0))=int32(int64(eG<<(uint(ci)%32))|int64(eI))
goto b
aA:es=32
et=es-p
eu=int32(uint32(bf)>>(uint(et)%32))
ev=bg-et
ew=es
ex=int32(int64(bf<<(uint(p)%32))|int64(cb))
goto aB
bh:eG=eu
eH=ev
ci=eE
eI=eF
goto u
d: *_u16(a,uint32(bi))=uint16(cd)
eC=bi+2
*_i32(a,uint32(l0)+12)=eC
eD=16
eE=cc-eD
eF=int32(uint32(cd)>>(uint(eD)%32))
if 31<cc{cc=eE
q=eC
r=ch
cd=eF
goto aC
}
goto bh
aF:if s==q{goto F
}
if bh==0{goto F
}
j2= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,aI,j2,bh)
F:j3= *_i32(a,uint32(l0)+8)
Fn38023(m,j3)
a=m.M
eB=eA+aI
*_i32(a,uint32(l0)+16)=eB
*_i32(a,uint32(l0)+8)=aI
bi=aI+bh
ch=eB
goto d
aD:ez=ey
goto aE
e:aQ=0
*_i32(a,uint32(b)+207)=aQ
o=0
*_i64(a,uint32(b)+200)=o
*_i64(a,uint32(b)+192)=o
*_i64(a,uint32(b)+174)=o
*_i64(a,uint32(b)+168)=o
*_i64(a,uint32(b)+160)=o
*_i64(a,uint32(b)+152)=o
*_i64(a,uint32(b)+144)=o
f6=19
*_i32(a,uint32(b)+132)=f6
*_i32(a,uint32(b)+140)=b+144
*_i32(a,uint32(b)+136)=b+192
bw=1
cX= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(l0)+4)
if 32<=Q+bw{goto bi
}
if Q<16{gl=aQ
gm=bw
c4=Q
gn=cX
goto G
}
f9=aQ
ga=bw
gb=Q
gc=cX
bj:kt= *_i32(a,uint32(l0)+16)
ku= *_i32(a,uint32(l0)+12)
cY=gb
R=ku
S=kt
cZ=gc
bk:if uint32(R+2)<=uint32(S){by=R
c3=S
goto j
}
T= *_i32(a,uint32(l0)+8)
c0=S-T
jD=base.I64_extend_i32_s(c0)+32768
if 4294967295<uint64(jD){c2=T
goto H
}
bx=R-T
jE=jD+base.I64_extend_i32_u(bx)
if 4294967295<uint64(jE){c2=T
goto H
}
c1=base.I32_wrap_i64(jE)
if base.B2i32(T!=S)&base.B2i32(uint32(c1)<=uint32(c0))!=0{by=R
c3=S
goto j
}
gd=int32(uint32(c0*3)>>1)
if uint32(c1)<uint32(gd){goto bl
}
ge=c1
bm:gf=ge&-1024+1024
aR=Fn30193(m,1,gf)
a=m.M
if aR!=0{goto bn
}
kv= *_i32(a,uint32(l0)+8)
c2=kv
H: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=c2
bo:gp=0
bz= *_i32(a,uint32(l3))
if gp<bz{goto bp
}
gI=l2
bq:f=(gI-l2)>>1
da=0
base.MemoryFill(m,b+48,da,int32(76))
*_i32(a,uint32(b)+31)=da
jF=0
*_i64(a,uint32(b)+24)=jF
*_i64(a,uint32(b)+16)=jF
if f<=da{goto I
}
gJ=f&3
if 4<=uint32(f){goto br
}
gQ=aG
bs:dc=l2+gQ<<1
gR=gJ
bt:kT=int32(*_u8(a,uint32(dc)))
gS=2
gT=b+48+kT<<(uint(gS)%32)
kU= *_i32(a,uint32(gT))
gU=1
*_i32(a,uint32(gT))=kU+gU
gV=gR-gU
if gV!=0{dc=dc+gS
gR=gV
goto bt
}
I:Fn30175(m,b+48,7,b+16,l1,b+132)
a=m.M
kV=m.ExcPending
if kV!=0{goto bu
}
kW=int32(*_u8(a,uint32(b)+207))
if kW!=0{d=f6
goto a
}
kX=int32(*_u8(a,uint32(b)+206))
if kX!=0{goto bv
}
kY=int32(*_u8(a,uint32(b)+205))
if kY!=0{goto bw
}
kZ=int32(*_u8(a,uint32(b)+204))
if kZ!=0{goto bx
}
k0=int32(*_u8(a,uint32(b)+203))
if k0!=0{goto by
}
k1=int32(*_u8(a,uint32(b)+202))
if k1!=0{goto bz
}
k2=int32(*_u8(a,uint32(b)+201))
if k2!=0{goto bA
}
k3=int32(*_u8(a,uint32(b)+200))
if k3!=0{goto bB
}
k4=int32(*_u8(a,uint32(b)+199))
if k4!=0{goto bC
}
k5=int32(*_u8(a,uint32(b)+198))
if k5!=0{goto bD
}
k6=int32(*_u8(a,uint32(b)+208))
if k6!=0{goto bE
}
k7=int32(*_u8(a,uint32(b)+197))
if k7!=0{goto bF
}
k8=int32(*_u8(a,uint32(b)+196))
if k8!=0{goto bG
}
k9=int32(*_u8(a,uint32(b)+195))
if k9!=0{goto bH
}
la=int32(*_u8(a,uint32(b)+194))
if la!=0{goto bI
}
gW=4
bJ:d=gW
a:aX=4
bI=d-aX
dd= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(l0)+4)
if 32<=aa+aX{goto bK
}
if aa<16{hb=bI
hc=aX
dk=aa
hd=dd
goto J
}
gZ=bI
g0=aX
g1=aa
g2=dd
bL:lb= *_i32(a,uint32(l0)+16)
lc= *_i32(a,uint32(l0)+12)
de=g1
ab=lc
ac=lb
df=g2
bM:if uint32(ab+2)<=uint32(ac){bK=ab
dj=ac
goto k
}
ad= *_i32(a,uint32(l0)+8)
dg=ac-ad
jG=base.I64_extend_i32_s(dg)+32768
if 4294967295<uint64(jG){di=ad
goto K
}
bJ=ab-ad
jH=jG+base.I64_extend_i32_u(bJ)
if 4294967295<uint64(jH){di=ad
goto K
}
dh=base.I32_wrap_i64(jH)
if base.B2i32(ad!=ac)&base.B2i32(uint32(dh)<=uint32(dg))!=0{bK=ab
dj=ac
goto k
}
g3=int32(uint32(dg*3)>>1)
if uint32(dh)<uint32(g3){goto bN
}
g4=dh
bO:g5=g4&-1024+1024
aY=Fn30193(m,1,g5)
a=m.M
if aY!=0{goto bP
}
ld= *_i32(a,uint32(l0)+8)
di=ld
K: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=di
bQ:dl=0
bR:lg=int32(*_u8(a,uint32(dl)+uint32(_consts[190])))
bL=int32(*_u8(a,uint32(lg+(b+192))))
bM=3
dm= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(l0)+4)
if 32<=ae+bM{goto bS
}
if ae<16{hs=bL
ht=bM
dt=ae
hu=dm
goto L
}
hg=bL
hh=bM
hi=ae
hj=dm
bT:lh= *_i32(a,uint32(l0)+16)
li= *_i32(a,uint32(l0)+12)
dn=hi
af=li
ag=lh
do=hj
bU:if uint32(af+2)<=uint32(ag){bO=af
ds=ag
goto l
}
ah= *_i32(a,uint32(l0)+8)
dp=ag-ah
jI=base.I64_extend_i32_s(dp)+32768
if 4294967295<uint64(jI){dr=ah
goto M
}
bN=af-ah
jJ=jI+base.I64_extend_i32_u(bN)
if 4294967295<uint64(jJ){dr=ah
goto M
}
dq=base.I32_wrap_i64(jJ)
if base.B2i32(ah!=ag)&base.B2i32(uint32(dq)<=uint32(dp))!=0{bO=af
ds=ag
goto l
}
hk=int32(uint32(dp*3)>>1)
if uint32(dq)<uint32(hk){goto bV
}
hl=dq
bW:hm=hl&-1024+1024
aZ=Fn30193(m,1,hm)
a=m.M
if aZ!=0{goto bX
}
lj= *_i32(a,uint32(l0)+8)
dr=lj
M: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=dr
bY:hv=dl+1
if d!=hv{dl=hv
goto bR
}
hw= *_i32(a,uint32(b)+132)
if hw<=0{goto N
}
lm= *_i32(a,uint32(b)+136)
du=lm
dv=0
hx=hw
bZ:ln=int32(*_u8(a,uint32(du)))
if ln==0{goto b0
}
if dv!=0{goto N
}
hy=1
b1:hz=1
hA=hx-hz
if hA!=0{du=du+hz
dv=hy
hx=hA
goto bZ
}
hB=0
dw=hB
dx=hB
b2:lo= *_i32(a,uint32(b)+136)
hC=0
*_u8(a,uint32(lo+dx))=uint8(hC)
lp= *_i32(a,uint32(b)+140)
*_u16(a,uint32(lp+dw))=uint16(hC)
hD=dx+1
lq= *_i32(a,uint32(b)+132)
if hD<lq{dw=dw+2
dx=hD
goto b2
}
N:if f<=0{goto b3
}
a0=f
bP=0
dy=f<<1+l2-2
b4:bQ=int32(*_u8(a,uint32(dy)))
if 18<uint32(bQ){dA=a0
dB=bP
goto O
}
if int32(1)<<(uint(bQ)%32)&393217==0{dA=a0
dB=bP
goto O
}
lr=int32(*_u8(a,uint32(b+192+bQ)))
dz=bP+lr
switch bQ-17{case 0:goto b5
case 1:goto b6
default:bR=dz
}
P:hE=1
if uint32(hE)<uint32(a0){a0=a0-hE
bP=bR
dy=dy-2
goto b4
}
dA=0
dB=bR
O:a1=dA
hF=base.B2i32(12<dB)
b7:a2=1
a3=hF&base.B2i32(a2<a1)
dC= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(l0)+4)
if 32<=ai+a2{goto b8
}
if ai<16{hU=a3
hV=a2
dJ=ai
hW=dC
goto Q
}
hI=a3
hJ=a2
hK=ai
hL=dC
b9:ls= *_i32(a,uint32(l0)+16)
lt= *_i32(a,uint32(l0)+12)
dD=hK
aj=lt
ak=ls
dE=hL
ca:if uint32(aj+2)<=uint32(ak){bT=aj
dI=ak
goto m
}
al= *_i32(a,uint32(l0)+8)
dF=ak-al
jK=base.I64_extend_i32_s(dF)+32768
if 4294967295<uint64(jK){dH=al
goto R
}
bS=aj-al
jL=jK+base.I64_extend_i32_u(bS)
if 4294967295<uint64(jL){dH=al
goto R
}
dG=base.I32_wrap_i64(jL)
if base.B2i32(al!=ak)&base.B2i32(uint32(dG)<=uint32(dF))!=0{bT=aj
dI=ak
goto m
}
hM=int32(uint32(dF*3)>>1)
if uint32(dG)<uint32(hM){goto cb
}
hN=dG
cc:hO=hN&-1024+1024
a4=Fn30193(m,1,hO)
a=m.M
if a4!=0{goto cd
}
lu= *_i32(a,uint32(l0)+8)
dH=lu
R: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=dH
ce:if a3==1{goto cf
}
if f<=0{goto b
}
d8=f
S:b4=l2
iP=d8
cg:iQ=1
b5=int32(*_u8(a,uint32(b4+iQ)))
lM= *_i32(a,uint32(b)+140)
d9=int32(*_u8(a,uint32(b4)))
b6=int32(*_u16(a,uint32(lM+d9<<(uint(iQ)%32))))
lN= *_i32(a,uint32(b)+136)
ba=int32(*_u8(a,uint32(lN+d9)))
if 0<ba{goto ch
}
T:i8=(d9-16)&255
if uint32(i8)<=2{goto ci
}
cj:jq=iP-1
if jq!=0{b4=b4+2
iP=jq
goto cg
}
goto b
w: *_i32(a,uint32(l0)+4)=eY+cq
*_i32(a,uint32(l0))=int32(int64(eX<<(uint(cq)%32))|int64(eZ))
goto aN
aH:eJ=32
eK=eJ-t
eL=int32(uint32(h)>>(uint(eK)%32))
eM=h-eK
eN=eJ
eO=int32(int64(h<<(uint(t)%32))|int64(cj))
goto aI
ck:eX=eL
eY=eM
cq=eV
eZ=eW
goto w
f: *_u16(a,uint32(bk))=uint16(cl)
eT=bk+2
*_i32(a,uint32(l0)+12)=eT
eU=16
eV=ck-eU
eW=int32(uint32(cl)>>(uint(eU)%32))
if 31<ck{ck=eV
u=eT
v=cp
cl=eW
goto aJ
}
goto ck
aM:if w==u{goto U
}
if bj==0{goto U
}
j7= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,aK,j7,bj)
U:j8= *_i32(a,uint32(l0)+8)
Fn38023(m,j8)
a=m.M
eS=eR+aK
*_i32(a,uint32(l0)+16)=eS
*_i32(a,uint32(l0)+8)=aK
bk=aK+bj
cp=eS
goto f
aK:eQ=eP
goto aL
y: *_i32(a,uint32(l0)+4)=ff+cy
*_i32(a,uint32(l0))=int32(int64(fe<<(uint(cy)%32))|int64(fg))
goto aU
aO:e0=32
e1=e0-x
e2=int32(uint32(bl)>>(uint(e1)%32))
e3=aL-e1
e4=e0
e5=int32(int64(bl<<(uint(x)%32))|int64(cr))
goto aP
cl:fe=e2
ff=e3
cy=fc
fg=fd
goto y
g: *_u16(a,uint32(bn))=uint16(ct)
fa=bn+2
*_i32(a,uint32(l0)+12)=fa
fb=16
fc=cs-fb
fd=int32(uint32(ct)>>(uint(fb)%32))
if 31<cs{cs=fc
y=fa
z=cx
ct=fd
goto aQ
}
goto cl
aT:if A==y{goto V
}
if bm==0{goto V
}
kc= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,aM,kc,bm)
V:kd= *_i32(a,uint32(l0)+8)
Fn38023(m,kd)
a=m.M
e9=e8+aM
*_i32(a,uint32(l0)+16)=e9
*_i32(a,uint32(l0)+8)=aM
bn=aM+bm
cx=e9
goto g
aR:e7=e6
goto aS
A: *_i32(a,uint32(l0)+4)=fw+cG
*_i32(a,uint32(l0))=int32(int64(fv<<(uint(cG)%32))|int64(fx))
goto a1
aV:fh=32
fi=fh-C
fj=int32(uint32(bo)>>(uint(fi)%32))
fk=B-fi
fl=fh
fm=int32(int64(bo<<(uint(C)%32))|int64(cz))
goto aW
cm:fv=fj
fw=fk
cG=ft
fx=fu
goto A
h: *_u16(a,uint32(bq))=uint16(cB)
fr=bq+2
*_i32(a,uint32(l0)+12)=fr
fs=16
ft=cA-fs
fu=int32(uint32(cB)>>(uint(fs)%32))
if 31<cA{cA=ft
D=fr
E=cF
cB=fu
goto aX
}
goto cm
a0:if F==D{goto W
}
if bp==0{goto W
}
kh= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,aN,kh,bp)
W:ki= *_i32(a,uint32(l0)+8)
Fn38023(m,ki)
a=m.M
fq=fp+aN
*_i32(a,uint32(l0)+16)=fq
*_i32(a,uint32(l0)+8)=aN
bq=aN+bp
cF=fq
goto h
aY:fo=fn
goto aZ
a2:G=8
goto a3
a4:cH= *_i32(a,uint32(l0))
H= *_i32(a,uint32(l0)+4)
if 32<=H+G{goto cn
}
if H<16{fM=l
fN=G
cO=H
fO=cH
goto X
}
fA=l
fB=G
fC=H
fD=cH
co:kj= *_i32(a,uint32(l0)+16)
kk= *_i32(a,uint32(l0)+12)
cI=fC
I=kk
J=kj
cJ=fD
cp:if uint32(I+2)<=uint32(J){bs=I
cN=J
goto n
}
K= *_i32(a,uint32(l0)+8)
cK=J-K
jz=base.I64_extend_i32_s(cK)+32768
if 4294967295<uint64(jz){cM=K
goto Y
}
br=I-K
jA=jz+base.I64_extend_i32_u(br)
if 4294967295<uint64(jA){cM=K
goto Y
}
cL=base.I32_wrap_i64(jA)
if base.B2i32(K!=J)&base.B2i32(uint32(cL)<=uint32(cK))!=0{bs=I
cN=J
goto n
}
fE=int32(uint32(cK*3)>>1)
if uint32(cL)<uint32(fE){goto cq
}
fF=cL
cr:fG=fF&-1024+1024
aO=Fn30193(m,1,fG)
a=m.M
if aO!=0{goto cs
}
kl= *_i32(a,uint32(l0)+8)
cM=kl
Y: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=cM
goto C
X: *_i32(a,uint32(l0)+4)=fN+cO
*_i32(a,uint32(l0))=int32(int64(fM<<(uint(cO)%32))|int64(fO))
goto C
cn:fy=32
fz=fy-H
fA=int32(uint32(l)>>(uint(fz)%32))
fB=G-fz
fC=fy
fD=int32(int64(l<<(uint(H)%32))|int64(cH))
goto co
ct:fM=fA
fN=fB
cO=fK
fO=fL
goto X
n: *_u16(a,uint32(bs))=uint16(cJ)
fI=bs+2
*_i32(a,uint32(l0)+12)=fI
fJ=16
fK=cI-fJ
fL=int32(uint32(cJ)>>(uint(fJ)%32))
if 31<cI{cI=fK
I=fI
J=cN
cJ=fL
goto cp
}
goto ct
cs:if K==I{goto Z
}
if br==0{goto Z
}
km= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,aO,km,br)
Z:kn= *_i32(a,uint32(l0)+8)
Fn38023(m,kn)
a=m.M
fH=fG+aO
*_i32(a,uint32(l0)+16)=fH
*_i32(a,uint32(l0)+8)=aO
bs=aO+br
cN=fH
goto n
cq:fF=fE
goto cr
D: *_i32(a,uint32(l0)+4)=f4+cW
*_i32(a,uint32(l0))=int32(int64(f3<<(uint(cW)%32))|int64(f5))
goto bb
a5:fP=32
fQ=fP-L
fR=int32(uint32(aJ)>>(uint(fQ)%32))
fS=bt-fQ
fT=fP
fU=int32(int64(aJ<<(uint(L)%32))|int64(cP))
goto a6
cu:f3=fR
f4=fS
cW=f1
f5=f2
goto D
i: *_u16(a,uint32(bv))=uint16(cR)
fZ=bv+2
*_i32(a,uint32(l0)+12)=fZ
f0=16
f1=cQ-f0
f2=int32(uint32(cR)>>(uint(f0)%32))
if 31<cQ{cQ=f1
N=fZ
O=cV
cR=f2
goto a7
}
goto cu
ba:if P==N{goto aa
}
if bu==0{goto aa
}
kr= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,aP,kr,bu)
aa:ks= *_i32(a,uint32(l0)+8)
Fn38023(m,ks)
a=m.M
fY=fX+aP
*_i32(a,uint32(l0)+16)=fY
*_i32(a,uint32(l0)+8)=aP
bv=aP+bu
cV=fY
goto i
a8:fW=fV
goto a9
G: *_i32(a,uint32(l0)+4)=gm+c4
*_i32(a,uint32(l0))=int32(int64(gl<<(uint(c4)%32))|int64(gn))
goto bo
bi:f7=32
f8=f7-Q
f9=int32(uint32(aQ)>>(uint(f8)%32))
ga=bw-f8
gb=f7
gc=int32(int64(aQ<<(uint(Q)%32))|int64(cX))
goto bj
cv:gl=f9
gm=ga
c4=gj
gn=gk
goto G
j: *_u16(a,uint32(by))=uint16(cZ)
gh=by+2
*_i32(a,uint32(l0)+12)=gh
gi=16
gj=cY-gi
gk=int32(uint32(cZ)>>(uint(gi)%32))
if 31<cY{cY=gj
R=gh
S=c3
cZ=gk
goto bk
}
goto cv
bn:if T==R{goto ab
}
if bx==0{goto ab
}
kw= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,aR,kw,bx)
ab:kx= *_i32(a,uint32(l0)+8)
Fn38023(m,kx)
a=m.M
gg=gf+aR
*_i32(a,uint32(l0)+16)=gg
*_i32(a,uint32(l0)+8)=aR
by=aR+bx
c3=gg
goto j
bl:ge=gd
goto bm
bp:aS=gp
i=l2
U=8
cw:gq= *_i32(a,uint32(l3)+4)
e=int32(*_u8(a,uint32(gq+aS)))
c5=aS+1
if c5<bz{goto cx
}
aT=c5
cy:if aS==aT-1{aU=aT
goto ac
}
bA=c5
cz:ky=int32(*_u8(a,uint32(bA+gq)))
if e==ky{goto cA
}
aU=bA
ac:n=aU-aS
if e==0{goto cB
}
if e!=U{goto cC
}
W=n
bB=i
cD:if W<=0{bF=bB
goto o
}
kG=base.I32_rem_u_s(W-1,int32(6))
if uint32(W)<3{bD=W
c6=bB
goto cE
}
bC=W
X=bB
cF:kH=16
*_u8(a,uint32(X))=uint8(kH)
if uint32(bC)<=6{goto cG
}
kI=3
*_u8(a,uint32(X+1))=uint8(kI)
gu=X+2
gv=bC-6
if base.B2i32(uint32(bC)<9)==0{bC=gv
X=gu
goto cF
}
bD=gv
c6=gu
cE:gx=7
gy=bD&gx
if uint32(gx)<=uint32(bD-1){goto cH
}
gC=c6
cI:bE=gC
gD=gy
cJ: *_u8(a,uint32(bE))=uint8(e)
gE=1
kK=0
*_u8(a,uint32(bE+gE))=uint8(kK)
gF=bE+2
gG=gD-gE
if gG!=0{bE=gF
gD=gG
goto cJ
}
bF=gF
o:Y=bF
aV=e
c:if aU<bz{aS=aU
i=Y
U=aV
goto cw
}
gI=Y
goto bq
cx:aT=bz
goto cy
cA:gr=bA+1
if gr!=aT{bA=gr
goto cz
}
aU=aT
goto ac
ad:c9=gH<<1
if c9!=0{goto cK
}
cL:Y=c8+c9
aV=U
goto c
cB:if n<=0{Y=i
aV=U
goto c
}
kz=base.I32_rem_u_s(n-1,int32(138))
if uint32(n)<3{gH=n
c8=i
goto ad
}
V=n
g=i
cM:if uint32(V)<=10{goto cN
}
kC=18
*_u8(a,uint32(g))=uint8(kC)
if 138<uint32(V){goto cO
}
kE=kz-10
*_u8(a,uint32(g+1))=uint8(kE)
Y=g+2
aV=U
goto c
cN:kA=17
*_u8(a,uint32(g))=uint8(kA)
kB=V-3
*_u8(a,uint32(g+1))=uint8(kB)
Y=g+2
aV=U
goto c
cO:kD=127
*_u8(a,uint32(g+1))=uint8(kD)
gs=g+2
gt=V-138
if uint32(V)<141{gH=gt
c8=gs
goto ad
}
V=gt
g=gs
goto cM
cC:kF=0
*_u8(a,uint32(i)+1)=uint8(kF)
*_u8(a,uint32(i))=uint8(e)
W=n-1
bB=i+2
goto cD
cG:gw=2
kJ=kG-gw
*_u8(a,uint32(X+1))=uint8(kJ)
bF=X+gw
goto o
cH:gz=bD& -8
c=c6
cP: *_u8(a,uint32(c))=uint8(e)
j=0
*_u8(a,uint32(c+15))=uint8(j)
*_u8(a,uint32(c+14))=uint8(e)
*_u8(a,uint32(c+13))=uint8(j)
*_u8(a,uint32(c+12))=uint8(e)
*_u8(a,uint32(c+11))=uint8(j)
*_u8(a,uint32(c+10))=uint8(e)
*_u8(a,uint32(c+9))=uint8(j)
gA=8
*_u8(a,uint32(c+gA))=uint8(e)
*_u8(a,uint32(c+7))=uint8(j)
*_u8(a,uint32(c+6))=uint8(e)
*_u8(a,uint32(c+5))=uint8(j)
*_u8(a,uint32(c+4))=uint8(e)
*_u8(a,uint32(c+3))=uint8(j)
*_u8(a,uint32(c+2))=uint8(e)
*_u8(a,uint32(c+1))=uint8(j)
c7=c+16
gB=gz-gA
if gB!=0{gz=gB
c=c7
goto cP
}
if gy==0{bF=c7
goto o
}
gC=c7
goto cI
cK:base.MemoryFill(m,c8,int32(0),c9)
goto cL
br:Z=l2
gK=aG
cQ:bG=b+48
kL=int32(*_u8(a,uint32(Z)))
aW=2
gL=bG+kL<<(uint(aW)%32)
kM= *_i32(a,uint32(gL))
bH=1
*_i32(a,uint32(gL))=kM+bH
kN=int32(*_u8(a,uint32(Z+aW)))
gM=bG+kN<<(uint(aW)%32)
kO= *_i32(a,uint32(gM))
*_i32(a,uint32(gM))=kO+bH
gN=4
kP=int32(*_u8(a,uint32(Z+gN)))
gO=bG+kP<<(uint(aW)%32)
kQ= *_i32(a,uint32(gO))
*_i32(a,uint32(gO))=kQ+bH
kR=int32(*_u8(a,uint32(Z+6)))
gP=bG+kR<<(uint(aW)%32)
kS= *_i32(a,uint32(gP))
*_i32(a,uint32(gP))=kS+bH
db=gK+gN
if f&2147483644!=db{Z=Z+8
gK=db
goto cQ
}
if gJ==0{goto I
}
gQ=db
goto bs
bu:return
bv:d=18
goto a
bw:d=17
goto a
bx:d=16
goto a
by:d=15
goto a
bz:d=14
goto a
bA:d=13
goto a
bB:d=12
goto a
bC:d=11
goto a
bD:d=10
goto a
bE:d=9
goto a
bF:d=8
goto a
bG:d=7
goto a
bH:d=6
goto a
bI:gW=5
goto bJ
J: *_i32(a,uint32(l0)+4)=hc+dk
*_i32(a,uint32(l0))=int32(int64(hb<<(uint(dk)%32))|int64(hd))
goto bQ
bK:gX=32
gY=gX-aa
gZ=int32(uint32(bI)>>(uint(gY)%32))
g0=aX-gY
g1=gX
g2=int32(int64(bI<<(uint(aa)%32))|int64(dd))
goto bL
cR:hb=gZ
hc=g0
dk=g9
hd=ha
goto J
k: *_u16(a,uint32(bK))=uint16(df)
g7=bK+2
*_i32(a,uint32(l0)+12)=g7
g8=16
g9=de-g8
ha=int32(uint32(df)>>(uint(g8)%32))
if 31<de{de=g9
ab=g7
ac=dj
df=ha
goto bM
}
goto cR
bP:if ad==ab{goto ae
}
if bJ==0{goto ae
}
le= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,aY,le,bJ)
ae:lf= *_i32(a,uint32(l0)+8)
Fn38023(m,lf)
a=m.M
g6=g5+aY
*_i32(a,uint32(l0)+16)=g6
*_i32(a,uint32(l0)+8)=aY
bK=aY+bJ
dj=g6
goto k
bN:g4=g3
goto bO
L: *_i32(a,uint32(l0)+4)=ht+dt
*_i32(a,uint32(l0))=int32(int64(hs<<(uint(dt)%32))|int64(hu))
goto bY
bS:he=32
hf=he-ae
hg=int32(uint32(bL)>>(uint(hf)%32))
hh=bM-hf
hi=he
hj=int32(int64(bL<<(uint(ae)%32))|int64(dm))
goto bT
cS:hs=hg
ht=hh
dt=hq
hu=hr
goto L
l: *_u16(a,uint32(bO))=uint16(do)
ho=bO+2
*_i32(a,uint32(l0)+12)=ho
hp=16
hq=dn-hp
hr=int32(uint32(do)>>(uint(hp)%32))
if 31<dn{dn=hq
af=ho
ag=ds
do=hr
goto bU
}
goto cS
bX:if ah==af{goto af
}
if bN==0{goto af
}
lk= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,aZ,lk,bN)
af:ll= *_i32(a,uint32(l0)+8)
Fn38023(m,ll)
a=m.M
hn=hm+aZ
*_i32(a,uint32(l0)+16)=hn
*_i32(a,uint32(l0)+8)=aZ
bO=aZ+bN
ds=hn
goto l
bV:hl=hk
goto bW
b0:hy=dv
goto b1
b3:a1=f
hF=0
goto b7
b6:bR=dz+7
goto P
b5:bR=dz+3
goto P
Q: *_i32(a,uint32(l0)+4)=hV+dJ
*_i32(a,uint32(l0))=int32(int64(hU<<(uint(dJ)%32))|int64(hW))
goto ce
b8:hG=32
hH=hG-ai
hI=int32(uint32(a3)>>(uint(hH)%32))
hJ=a2-hH
hK=hG
hL=int32(int64(a3<<(uint(ai)%32))|int64(dC))
goto b9
cT:hU=hI
hV=hJ
dJ=hS
hW=hT
goto Q
m: *_u16(a,uint32(bT))=uint16(dE)
hQ=bT+2
*_i32(a,uint32(l0)+12)=hQ
hR=16
hS=dD-hR
hT=int32(uint32(dE)>>(uint(hR)%32))
if 31<dD{dD=hS
aj=hQ
ak=dI
dE=hT
goto ca
}
goto cT
cd:if al==aj{goto ag
}
if bS==0{goto ag
}
lv= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,a4,lv,bS)
ag:lw= *_i32(a,uint32(l0)+8)
Fn38023(m,lw)
a=m.M
hP=hO+a4
*_i32(a,uint32(l0)+16)=hP
*_i32(a,uint32(l0)+8)=a4
bT=a4+bS
dI=hP
goto m
cb:hN=hM
goto cc
cf:hX=2
if a1==hX{goto cU
}
a6=a1-2
ig=base.I32_clz(a6)^31
bY=int32(uint32(ig)>>1)
bZ=3
dS= *_i32(a,uint32(l0))
aq= *_i32(a,uint32(l0)+4)
if 32<=aq+bZ{goto cV
}
if aq<16{iv=bY
iw=bZ
dZ=aq
ix=dS
goto ah
}
ij=bY
ik=bZ
il=aq
im=dS
cW:lC= *_i32(a,uint32(l0)+16)
lD= *_i32(a,uint32(l0)+12)
dT=il
ar=lD
as=lC
dU=im
cX:if uint32(ar+2)<=uint32(as){b1=ar
dY=as
goto p
}
at= *_i32(a,uint32(l0)+8)
dV=as-at
jO=base.I64_extend_i32_s(dV)+32768
if 4294967295<uint64(jO){dX=at
goto ai
}
b0=ar-at
jP=jO+base.I64_extend_i32_u(b0)
if 4294967295<uint64(jP){dX=at
goto ai
}
dW=base.I32_wrap_i64(jP)
if base.B2i32(at!=as)&base.B2i32(uint32(dW)<=uint32(dV))!=0{b1=ar
dY=as
goto p
}
in=int32(uint32(dV*3)>>1)
if uint32(dW)<uint32(in){goto cY
}
io=dW
cZ:ip=io&-1024+1024
a7=Fn30193(m,1,ip)
a=m.M
if a7!=0{goto c0
}
lE= *_i32(a,uint32(l0)+8)
dX=lE
ai: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=dX
c1:a8=ig&62+2
if 0<a8{goto c2
}
aj:d8=a1
goto S
cU:bU=0
bV=5
dK= *_i32(a,uint32(l0))
am= *_i32(a,uint32(l0)+4)
if 32<=am+bV{goto c3
}
if am<16{ic=bU
id=bV
dR=am
ie=dK
goto ak
}
h0=bU
h1=bV
h2=am
h3=dK
c4:lx= *_i32(a,uint32(l0)+16)
ly= *_i32(a,uint32(l0)+12)
dL=h2
an=ly
ao=lx
dM=h3
c5:if uint32(an+2)<=uint32(ao){bX=an
dQ=ao
goto q
}
ap= *_i32(a,uint32(l0)+8)
dN=ao-ap
jM=base.I64_extend_i32_s(dN)+32768
if 4294967295<uint64(jM){dP=ap
goto al
}
bW=an-ap
jN=jM+base.I64_extend_i32_u(bW)
if 4294967295<uint64(jN){dP=ap
goto al
}
dO=base.I32_wrap_i64(jN)
if base.B2i32(ap!=ao)&base.B2i32(uint32(dO)<=uint32(dN))!=0{bX=an
dQ=ao
goto q
}
h4=int32(uint32(dN*3)>>1)
if uint32(dO)<uint32(h4){goto c6
}
h5=dO
c7:h6=h5&-1024+1024
a5=Fn30193(m,1,h6)
a=m.M
if a5!=0{goto c8
}
lz= *_i32(a,uint32(l0)+8)
dP=lz
al: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=dP
c9:d8=hX
goto S
ak: *_i32(a,uint32(l0)+4)=id+dR
*_i32(a,uint32(l0))=int32(int64(ic<<(uint(dR)%32))|int64(ie))
goto c9
c3:hY=32
hZ=hY-am
h0=int32(uint32(bU)>>(uint(hZ)%32))
h1=bV-hZ
h2=hY
h3=int32(int64(bU<<(uint(am)%32))|int64(dK))
goto c4
da:ic=h0
id=h1
dR=ia
ie=ib
goto ak
q: *_u16(a,uint32(bX))=uint16(dM)
h8=bX+2
*_i32(a,uint32(l0)+12)=h8
h9=16
ia=dL-h9
ib=int32(uint32(dM)>>(uint(h9)%32))
if 31<dL{dL=ia
an=h8
ao=dQ
dM=ib
goto c5
}
goto da
c8:if ap==an{goto am
}
if bW==0{goto am
}
lA= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,a5,lA,bW)
am:lB= *_i32(a,uint32(l0)+8)
Fn38023(m,lB)
a=m.M
h7=h6+a5
*_i32(a,uint32(l0)+16)=h7
*_i32(a,uint32(l0)+8)=a5
bX=a5+bW
dQ=h7
goto q
c6:h5=h4
goto c7
ah: *_i32(a,uint32(l0)+4)=iw+dZ
*_i32(a,uint32(l0))=int32(int64(iv<<(uint(dZ)%32))|int64(ix))
goto c1
cV:ih=32
ii=ih-aq
ij=int32(uint32(bY)>>(uint(ii)%32))
ik=bZ-ii
il=ih
im=int32(int64(bY<<(uint(aq)%32))|int64(dS))
goto cW
db:iv=ij
iw=ik
dZ=it
ix=iu
goto ah
p: *_u16(a,uint32(b1))=uint16(dU)
ir=b1+2
*_i32(a,uint32(l0)+12)=ir
is=16
it=dT-is
iu=int32(uint32(dU)>>(uint(is)%32))
if 31<dT{dT=it
ar=ir
as=dY
dU=iu
goto cX
}
goto db
c0:if at==ar{goto an
}
if b0==0{goto an
}
lF= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,a7,lF,b0)
an:lG= *_i32(a,uint32(l0)+8)
Fn38023(m,lG)
a=m.M
iq=ip+a7
*_i32(a,uint32(l0)+16)=iq
*_i32(a,uint32(l0)+8)=a7
b1=a7+b0
dY=iq
goto p
cY:io=in
goto cZ
c2:d0= *_i32(a,uint32(l0))
au= *_i32(a,uint32(l0)+4)
if 32<=au+a8{goto dc
}
if au<16{iM=a6
iN=a8
d7=au
iO=d0
goto ao
}
iA=a6
iB=a8
iC=au
iD=d0
dd:lH= *_i32(a,uint32(l0)+16)
lI= *_i32(a,uint32(l0)+12)
d1=iC
av=lI
aw=lH
d2=iD
de:if uint32(av+2)<=uint32(aw){b3=av
d6=aw
goto r
}
ax= *_i32(a,uint32(l0)+8)
d3=aw-ax
jQ=base.I64_extend_i32_s(d3)+32768
if 4294967295<uint64(jQ){d5=ax
goto ap
}
b2=av-ax
jR=jQ+base.I64_extend_i32_u(b2)
if 4294967295<uint64(jR){d5=ax
goto ap
}
d4=base.I32_wrap_i64(jR)
if base.B2i32(ax!=aw)&base.B2i32(uint32(d4)<=uint32(d3))!=0{b3=av
d6=aw
goto r
}
iE=int32(uint32(d3*3)>>1)
if uint32(d4)<uint32(iE){goto df
}
iF=d4
dg:iG=iF&-1024+1024
a9=Fn30193(m,1,iG)
a=m.M
if a9!=0{goto dh
}
lJ= *_i32(a,uint32(l0)+8)
d5=lJ
ap: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=d5
goto aj
ao: *_i32(a,uint32(l0)+4)=iN+d7
*_i32(a,uint32(l0))=int32(int64(iM<<(uint(d7)%32))|int64(iO))
goto aj
dc:iy=32
iz=iy-au
iA=int32(uint32(a6)>>(uint(iz)%32))
iB=a8-iz
iC=iy
iD=int32(int64(a6<<(uint(au)%32))|int64(d0))
goto dd
di:iM=iA
iN=iB
d7=iK
iO=iL
goto ao
r: *_u16(a,uint32(b3))=uint16(d2)
iI=b3+2
*_i32(a,uint32(l0)+12)=iI
iJ=16
iK=d1-iJ
iL=int32(uint32(d2)>>(uint(iJ)%32))
if 31<d1{d1=iK
av=iI
aw=d6
d2=iL
goto de
}
goto di
dh:if ax==av{goto aq
}
if b2==0{goto aq
}
lK= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,a9,lK,b2)
aq:lL= *_i32(a,uint32(l0)+8)
Fn38023(m,lL)
a=m.M
iH=iG+a9
*_i32(a,uint32(l0)+16)=iH
*_i32(a,uint32(l0)+8)=a9
b3=a9+b2
d6=iH
goto r
df:iF=iE
goto dg
ch:ea= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(l0)+4)
if 32<=ay+ba{goto dj
}
if ay<16{i5=b6
i6=ba
eh=ay
i7=ea
goto ar
}
iT=b6
iU=ba
iV=ay
iW=ea
dk:lO= *_i32(a,uint32(l0)+16)
lP= *_i32(a,uint32(l0)+12)
eb=iV
az=lP
aA=lO
ec=iW
dl:if uint32(az+2)<=uint32(aA){b8=az
eg=aA
goto s
}
aB= *_i32(a,uint32(l0)+8)
ed=aA-aB
jS=base.I64_extend_i32_s(ed)+32768
if 4294967295<uint64(jS){ef=aB
goto as
}
b7=az-aB
jT=jS+base.I64_extend_i32_u(b7)
if 4294967295<uint64(jT){ef=aB
goto as
}
ee=base.I32_wrap_i64(jT)
if base.B2i32(aB!=aA)&base.B2i32(uint32(ee)<=uint32(ed))!=0{b8=az
eg=aA
goto s
}
iX=int32(uint32(ed*3)>>1)
if uint32(ee)<uint32(iX){goto dm
}
iY=ee
dn:iZ=iY&-1024+1024
bb=Fn30193(m,1,iZ)
a=m.M
if bb!=0{goto do
}
lQ= *_i32(a,uint32(l0)+8)
ef=lQ
as: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=ef
goto T
ar: *_i32(a,uint32(l0)+4)=i6+eh
*_i32(a,uint32(l0))=int32(int64(i5<<(uint(eh)%32))|int64(i7))
goto T
dj:iR=32
iS=iR-ay
iT=int32(uint32(b6)>>(uint(iS)%32))
iU=ba-iS
iV=iR
iW=int32(int64(b6<<(uint(ay)%32))|int64(ea))
goto dk
dp:i5=iT
i6=iU
eh=i3
i7=i4
goto ar
s: *_u16(a,uint32(b8))=uint16(ec)
i1=b8+2
*_i32(a,uint32(l0)+12)=i1
i2=16
i3=eb-i2
i4=int32(uint32(ec)>>(uint(i2)%32))
if 31<eb{eb=i3
az=i1
aA=eg
ec=i4
goto dl
}
goto dp
do:if aB==az{goto at
}
if b7==0{goto at
}
lR= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,bb,lR,b7)
at:lS= *_i32(a,uint32(l0)+8)
Fn38023(m,lS)
a=m.M
i0=iZ+bb
*_i32(a,uint32(l0)+16)=i0
*_i32(a,uint32(l0)+8)=bb
b8=bb+b7
eg=i0
goto s
dm:iY=iX
goto dn
ci:bc=int32(*_u8(a,uint32(i8)+uint32(_consts[191])))
if 0<bc{goto dq
}
au:goto cj
dq:ei= *_i32(a,uint32(l0))
aC= *_i32(a,uint32(l0)+4)
if 32<=aC+bc{goto dr
}
if aC<16{jn=b5
jo=bc
ep=aC
jp=ei
goto av
}
jb=b5
jc=bc
jd=aC
je=ei
ds:lT= *_i32(a,uint32(l0)+16)
lU= *_i32(a,uint32(l0)+12)
ej=jd
aD=lU
aE=lT
ek=je
dt:if uint32(aD+2)<=uint32(aE){ca=aD
eo=aE
goto t
}
aF= *_i32(a,uint32(l0)+8)
el=aE-aF
jU=base.I64_extend_i32_s(el)+32768
if 4294967295<uint64(jU){en=aF
goto aw
}
b9=aD-aF
jV=jU+base.I64_extend_i32_u(b9)
if 4294967295<uint64(jV){en=aF
goto aw
}
em=base.I32_wrap_i64(jV)
if base.B2i32(aF!=aE)&base.B2i32(uint32(em)<=uint32(el))!=0{ca=aD
eo=aE
goto t
}
jf=int32(uint32(el*3)>>1)
if uint32(em)<uint32(jf){goto du
}
jg=em
dv:jh=jg&-1024+1024
bd=Fn30193(m,1,jh)
a=m.M
if bd!=0{goto dw
}
lV= *_i32(a,uint32(l0)+8)
en=lV
aw: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=en
goto au
av: *_i32(a,uint32(l0)+4)=jo+ep
*_i32(a,uint32(l0))=int32(int64(jn<<(uint(ep)%32))|int64(jp))
goto au
dr:i9=32
ja=i9-aC
jb=int32(uint32(b5)>>(uint(ja)%32))
jc=bc-ja
jd=i9
je=int32(int64(b5<<(uint(aC)%32))|int64(ei))
goto ds
dx:jn=jb
jo=jc
ep=jl
jp=jm
goto av
t: *_u16(a,uint32(ca))=uint16(ek)
jj=ca+2
*_i32(a,uint32(l0)+12)=jj
jk=16
jl=ej-jk
jm=int32(uint32(ek)>>(uint(jk)%32))
if 31<ej{ej=jl
aD=jj
aE=eo
ek=jm
goto dt
}
goto dx
dw:if aF==aD{goto ax
}
if b9==0{goto ax
}
lW= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,bd,lW,b9)
ax:lX= *_i32(a,uint32(l0)+8)
Fn38023(m,lX)
a=m.M
ji=jh+bd
*_i32(a,uint32(l0)+16)=ji
*_i32(a,uint32(l0)+8)=bd
ca=bd+b9
eo=ji
goto t
du:jg=jf
goto dv
}
func Fn34445(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aA,c,aB,aC,aD,C,aE,aF,aG,D,e,i,aH,aI,aJ,Z int32
var aK,E,aa,F,ab,G,ac,ad,aL,aM,j,aN,aO,aP,aQ,aR int32
var aS,aT,aU,d,aV,b,aW,ae,aX,aY,af,H,aZ,a0,a1,a2 int32
var a3,a4,a5,ag,ah,a6,a7,ai,k,l,I,a8,a9,ba,bb,bc int32
var bd,aj,be,bf,bg,bh,f,n,J,bi,K,ak,bj,L,al,bk int32
var bl,bm,bn,bo,bp,bq,br,bs,bt,am,o,p,N,bu,bv,bw int32
var bx,by,bz,an,bA,bB,bC,bD,g,q,O,bE,P,ao,bF,r int32
var Q,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,ap,s,t,R,bQ int32
var bR,bS,bT,bU,bV,aq,bW,bX,bY,bZ,h,u,S,b0,v,T int32
var b1,U,ar,b2,b3,w,V,b4,x,W,b5,y,X,b6,b7,b8 int32
var b9,ca,cb,cc,as,cd,Y,at,au,ce,cf,cg,ch,ci,cj,ck int32
var cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA int32
var cB int32
var cC,cD,cE,cF,cG,av,z,A,B,aw,cH,cI,cJ,ax,cK,cL int64
var cM,ay,cN,cO,cP,az,cQ,cR,cS,cT,cU,cV int64
_,_=bp,bL
aA=m.G0
c=aA-400
m.G0=c
aB= *_i32(a,uint32(l2))
if 0<aB{goto j
}
if l0==0{goto n
}
C=l0
o: *_i32(a,uint32(c)+48)=C
aE=Fn37997(m,C)
a=m.M
*_i32(a,uint32(c)+52)=aE
cC= *_i64(a,uint32(c)+48)
*_i64(a,uint32(c)+40)=cC
Fn35319(m,c+56,c+40,l2)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(l2))
if 0<aG{goto g
}
D= *_i32(a,uint32(c)+56)
if D==0{goto p
}
e=0
*_i32(a,uint32(c)+396)=e
i=40
*_i32(a,uint32(c)+348)=i
*_u16(a,uint32(c)+352)=uint16(e)
*_i32(a,uint32(c)+344)=c+353
*_i32(a,uint32(c)+340)=e
*_i32(a,uint32(c)+292)=i
*_i32(a,uint32(c)+288)=c+297
*_u16(a,uint32(c)+296)=uint16(e)
*_i32(a,uint32(c)+284)=e
*_i32(a,uint32(c)+236)=i
*_i32(a,uint32(c)+232)=c+241
*_u16(a,uint32(c)+240)=uint16(e)
*_i32(a,uint32(c)+228)=e
*_i32(a,uint32(c)+180)=i
*_i32(a,uint32(c)+176)=c+185
*_u16(a,uint32(c)+184)=uint16(e)
*_i32(a,uint32(c)+172)=e
*_i32(a,uint32(c)+164)=D
aH=Fn37997(m,D)
a=m.M
*_i32(a,uint32(c)+168)=aH
cD= *_i64(a,uint32(c)+164)
*_i64(a,uint32(c)+32)=cD
Fn35307(m,c+32,c+344,c+288,c+232,c+176,c+172,l2)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l2))
if 0<aJ{goto c
}
Z= *_i32(a,uint32(c)+228)
if 0<Z{goto q
}
r:aL= *_i32(a,uint32(c)+172)
aM=Fn37997(m,aL)
a=m.M
j=Fn34453(m,l2)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l2))
if 0<aO{goto c
}
aP= *_i32(a,uint32(c)+396)
*_i32(a,uint32(c)+132)=aP
aQ= *_i32(a,uint32(c)+344)
*_i32(a,uint32(c)+128)=aQ
aR= *_i32(a,uint32(c)+340)
*_i32(a,uint32(c)+124)=aR
aS= *_i32(a,uint32(c)+288)
*_i32(a,uint32(c)+120)=aS
aT= *_i32(a,uint32(c)+284)
*_i32(a,uint32(c)+116)=aT
aU= *_i32(a,uint32(c)+232)
*_i32(a,uint32(c)+112)=aU
cE= *_i64(a,uint32(c)+128)
*_i64(a,uint32(c)+24)=cE
cF= *_i64(a,uint32(c)+120)
*_i64(a,uint32(c)+16)=cF
cG= *_i64(a,uint32(c)+112)
*_i64(a,uint32(c)+8)=cG
d=c+136
aV=m.G0
b=aV-464
m.G0=b
aW= *_i32(a,uint32(l2))
if 0<aW{goto s
}
z= *_i64(a,uint32(c+24))
*_i64(a,uint32(b)+408)=z
A= *_i64(a,uint32(c+8))
B= *_i64(a,uint32(c+16))
*_i64(a,uint32(b)+176)=B
*_i64(a,uint32(b)+184)=z
*_i64(a,uint32(b)+168)=A
*_i64(a,uint32(b)+400)=B
*_i64(a,uint32(b)+392)=A
Fn34455(m,b+420,j,b+184,b+176,b+168,1,l2)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(l2))
if 0<aY{goto t
}
H= *_i32(a,uint32(b)+420)
aZ=int32(*_u8(a,uint32(H)))
if aZ!=0{goto h
}
a0= *_i32(a,uint32(b)+424)
a1=int32(*_u8(a,uint32(a0)))
if a1!=0{goto h
}
a2= *_i32(a,uint32(b)+428)
a3=int32(*_u8(a,uint32(a2)))
if a3!=0{goto h
}
*_i64(a,uint32(b)+376)=B
*_i64(a,uint32(b)+384)=z
*_i64(a,uint32(b)+368)=A
*_i64(a,uint32(b)+16)=z
*_i64(a,uint32(b)+8)=B
*_i64(a,uint32(b))=A
Fn34467(m,d,b+16,b+8,b,7,l2)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
i:ca= *_i32(a,uint32(b)+432)
if ca==0{goto k
}
Fn34468(m,b+420)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
k:m.G0=b+464
cc= *_i32(a,uint32(l2))
if cc<=0{goto u
}
v:cl= *_i32(a,uint32(c)+148)
if cl==0{goto c
}
Fn34468(m,c+136)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
c:cn=int32(*_u8(a,uint32(c)+184))
if cn!=0{goto w
}
x:cq=int32(*_u8(a,uint32(c)+240))
if cq!=0{goto y
}
z:ct=int32(*_u8(a,uint32(c)+296))
if ct!=0{goto A
}
l:cw=int32(*_u8(a,uint32(c)+352))
if cw==0{goto g
}
cx= *_i32(a,uint32(c)+344)
Fn34280(m,cx)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
g:cz=int32(*_u8(a,uint32(c)+64))
if cz==0{goto j
}
cA= *_i32(a,uint32(c)+56)
Fn34280(m,cA)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
j:m.G0=c+400
return
n:aC=Fn34392(m)
a=m.M
aD=m.ExcPending
if aD==0{C=aC
goto o
}
a:return
p: *_i32(a,uint32(l2))=1
goto g
B: *_i32(a,uint32(l2))=1
goto c
q:aK= *_i32(a,uint32(c)+176)
E=0
aa=Z
F=aK
C:ab=int32(*_u8(a,uint32(F)))
if ab==45{G=0
goto m
}
if ab==95{G=0
goto m
}
if E==8{goto B
}
G=E+1
m:ac=1
ad=aa-ac
if ad!=0{E=G
aa=ad
F=F+ac
goto C
}
goto r
s:av=0
*_i64(a,uint32(d)+12)=av
ae=9844351
*_i32(a,uint32(d)+8)=ae
*_i32(a,uint32(d)+4)=ae
*_i32(a,uint32(d))=9005765
*_i64(a,uint32(d)+20)=av
goto k
t:aw=0
*_i64(a,uint32(d)+12)=aw
af=9844351
*_i32(a,uint32(d)+8)=af
*_i32(a,uint32(d)+4)=af
*_i32(a,uint32(d))=9005765
*_i64(a,uint32(d)+20)=aw
goto i
h:a5=Fn37997(m,H)
a=m.M
*_i32(a,uint32(b)+292)=a5
*_i32(a,uint32(b)+288)=H
ag=0
*_i32(a,uint32(b)+460)=ag
ah=9844351
*_i32(a,uint32(b)+456)=ah
*_i32(a,uint32(b)+452)=ag
*_i32(a,uint32(b)+448)=ah
cH= *_i64(a,uint32(b)+288)
*_i64(a,uint32(b)+160)=cH
cI= *_i64(a,uint32(b)+456)
*_i64(a,uint32(b)+152)=cI
cJ= *_i64(a,uint32(b)+448)
*_i64(a,uint32(b)+144)=cJ
Fn34455(m,b+340,j,b+160,b+152,b+144,1,l2)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(l2))
if 0<a7{goto D
}
k=b+340
l=b+420
I=0
a8= *_i32(a,uint32(k))
a9= *_i32(a,uint32(l))
ba=Fn37990(m,a8,a9)
a=m.M
if ba!=0{f=I
goto d
}
bb= *_i32(a,uint32(k)+4)
bc= *_i32(a,uint32(l)+4)
bd=Fn37990(m,bb,bc)
a=m.M
if bd!=0{f=I
goto d
}
aj= *_i32(a,uint32(k)+16)
be= *_i32(a,uint32(l)+16)
if aj!=be{f=I
goto d
}
if 0<aj{f=1
goto d
}
bf= *_i32(a,uint32(k)+8)
bg= *_i32(a,uint32(l)+8)
bh=Fn37990(m,bf,bg)
a=m.M
f=base.B2i32(bh==0)
d:if f!=0{goto E
}
bm= *_i32(a,uint32(b)+420)
bn= *_i32(a,uint32(b)+428)
Fn34456(m,b+288,j,bm,9844351,bn,l2)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=Fn34469(m,b+340,b+288)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(b)+300)
if br!=0{goto F
}
G:bt= *_i32(a,uint32(l2))
if 0<bt{goto H
}
o=b+340
p=b+420
N=0
bu= *_i32(a,uint32(o))
bv= *_i32(a,uint32(p))
bw=Fn37990(m,bu,bv)
a=m.M
if bw!=0{g=N
goto e
}
bx= *_i32(a,uint32(o)+4)
by= *_i32(a,uint32(p)+4)
bz=Fn37990(m,bx,by)
a=m.M
if bz!=0{g=N
goto e
}
an= *_i32(a,uint32(o)+16)
bA= *_i32(a,uint32(p)+16)
if an!=bA{g=N
goto e
}
if 0<an{g=1
goto e
}
bB= *_i32(a,uint32(o)+8)
bC= *_i32(a,uint32(p)+8)
bD=Fn37990(m,bB,bC)
a=m.M
g=base.B2i32(bD==0)
e:if g!=0{goto I
}
bI= *_i32(a,uint32(b)+420)
bJ= *_i32(a,uint32(b)+424)
Fn34456(m,b+288,j,bI,bJ,9844351,l2)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL=Fn34469(m,b+340,b+288)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(b)+300)
if bN!=0{goto J
}
K:bP= *_i32(a,uint32(l2))
if 0<bP{goto L
}
s=b+340
t=b+420
R=0
bQ= *_i32(a,uint32(s))
bR= *_i32(a,uint32(t))
bS=Fn37990(m,bQ,bR)
a=m.M
if bS!=0{h=R
goto f
}
bT= *_i32(a,uint32(s)+4)
bU= *_i32(a,uint32(t)+4)
bV=Fn37990(m,bT,bU)
a=m.M
if bV!=0{h=R
goto f
}
aq= *_i32(a,uint32(s)+16)
bW= *_i32(a,uint32(t)+16)
if aq!=bW{h=R
goto f
}
if 0<aq{h=1
goto f
}
bX= *_i32(a,uint32(s)+8)
bY= *_i32(a,uint32(t)+8)
bZ=Fn37990(m,bX,bY)
a=m.M
h=base.B2i32(bZ==0)
f:if h!=0{goto M
}
w=b+208
V= *_i32(a,uint32(b)+420)
*_i32(a,uint32(w))=V
if V==0{goto N
}
b4=Fn37997(m,V)
a=m.M
*_i32(a,uint32(w)+4)=b4
O:x=b+200
W= *_i32(a,uint32(b)+424)
*_i32(a,uint32(x))=W
if W==0{goto P
}
b5=Fn37997(m,W)
a=m.M
*_i32(a,uint32(x)+4)=b5
Q:y=b+192
X= *_i32(a,uint32(b)+428)
*_i32(a,uint32(y))=X
if X==0{goto R
}
b6=Fn37997(m,X)
a=m.M
*_i32(a,uint32(y)+4)=b6
S:cT= *_i64(a,uint32(w))
*_i64(a,uint32(b)+40)=cT
cU= *_i64(a,uint32(x))
*_i64(a,uint32(b)+32)=cU
cV= *_i64(a,uint32(y))
*_i64(a,uint32(b)+24)=cV
Fn34467(m,d,b+40,b+32,b+24,0,l2)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b:b8= *_i32(a,uint32(b)+352)
if b8==0{goto i
}
Fn34468(m,b+340)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto i
D:ax=0
*_i64(a,uint32(d)+12)=ax
ai=9844351
*_i32(a,uint32(d)+8)=ai
*_i32(a,uint32(d)+4)=ai
*_i32(a,uint32(d))=9005765
*_i64(a,uint32(d)+20)=ax
goto b
E:n=b+332
J= *_i32(a,uint32(b)+420)
*_i32(a,uint32(n))=J
if J==0{goto T
}
bi=Fn37997(m,J)
a=m.M
*_i32(a,uint32(n)+4)=bi
U:K=b+324
ak=9844351
*_i32(a,uint32(K))=ak
bj=Fn37997(m,ak)
a=m.M
*_i32(a,uint32(K)+4)=bj
L=b+316
al=9844351
*_i32(a,uint32(L))=al
bk=Fn37997(m,al)
a=m.M
*_i32(a,uint32(L)+4)=bk
cK= *_i64(a,uint32(n))
*_i64(a,uint32(b)+136)=cK
cL= *_i64(a,uint32(K))
*_i64(a,uint32(b)+128)=cL
cM= *_i64(a,uint32(L))
*_i64(a,uint32(b)+120)=cM
Fn34467(m,d,b+136,b+128,b+120,0,l2)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto b
T: *_i32(a,uint32(n)+4)=0
goto U
F:Fn34468(m,b+288)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto G
H:ay=0
*_i64(a,uint32(d)+12)=ay
am=9844351
*_i32(a,uint32(d)+8)=am
*_i32(a,uint32(d)+4)=am
*_i32(a,uint32(d))=9005765
*_i64(a,uint32(d)+20)=ay
goto b
I:q=b+280
O= *_i32(a,uint32(b)+420)
*_i32(a,uint32(q))=O
if O==0{goto V
}
bE=Fn37997(m,O)
a=m.M
*_i32(a,uint32(q)+4)=bE
W:P=b+272
ao=9844351
*_i32(a,uint32(P))=ao
bF=Fn37997(m,ao)
a=m.M
*_i32(a,uint32(P)+4)=bF
r=b+264
Q= *_i32(a,uint32(b)+428)
*_i32(a,uint32(r))=Q
if Q==0{goto X
}
bG=Fn37997(m,Q)
a=m.M
*_i32(a,uint32(r)+4)=bG
Y:cN= *_i64(a,uint32(q))
*_i64(a,uint32(b)+112)=cN
cO= *_i64(a,uint32(P))
*_i64(a,uint32(b)+104)=cO
cP= *_i64(a,uint32(r))
*_i64(a,uint32(b)+96)=cP
Fn34467(m,d,b+112,b+104,b+96,0,l2)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto b
V: *_i32(a,uint32(q)+4)=0
goto W
X: *_i32(a,uint32(r)+4)=0
goto Y
J:Fn34468(m,b+288)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto K
L:az=0
*_i64(a,uint32(d)+12)=az
ap=9844351
*_i32(a,uint32(d)+8)=ap
*_i32(a,uint32(d)+4)=ap
*_i32(a,uint32(d))=9005765
*_i64(a,uint32(d)+20)=az
goto b
M:u=b+256
S= *_i32(a,uint32(b)+420)
*_i32(a,uint32(u))=S
if S==0{goto Z
}
b0=Fn37997(m,S)
a=m.M
*_i32(a,uint32(u)+4)=b0
aa:v=b+248
T= *_i32(a,uint32(b)+424)
*_i32(a,uint32(v))=T
if T==0{goto ab
}
b1=Fn37997(m,T)
a=m.M
*_i32(a,uint32(v)+4)=b1
ac:U=b+240
ar=9844351
*_i32(a,uint32(U))=ar
b2=Fn37997(m,ar)
a=m.M
*_i32(a,uint32(U)+4)=b2
cQ= *_i64(a,uint32(u))
*_i64(a,uint32(b)+88)=cQ
cR= *_i64(a,uint32(v))
*_i64(a,uint32(b)+80)=cR
cS= *_i64(a,uint32(U))
*_i64(a,uint32(b)+72)=cS
Fn34467(m,d,b+88,b+80,b+72,0,l2)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto b
Z: *_i32(a,uint32(u)+4)=0
goto aa
ab: *_i32(a,uint32(v)+4)=0
goto ac
N: *_i32(a,uint32(w)+4)=0
goto O
P: *_i32(a,uint32(x)+4)=0
goto Q
R: *_i32(a,uint32(y)+4)=0
goto S
u:as= *_i32(a,uint32(c)+136)
cd=Fn37990(m,as,9005765)
a=m.M
if cd!=0{goto ad
}
Y=9844351
ae:at= *_i32(a,uint32(c)+140)
au= *_i32(a,uint32(c)+144)
ce=Fn37997(m,Y)
a=m.M
cf=Fn37997(m,at)
a=m.M
cg=Fn37997(m,au)
a=m.M
ch= *_i32(a,uint32(c)+176)
ci= *_i32(a,uint32(c)+228)
cj= *_i32(a,uint32(c)+172)
Fn34444(m,Y,ce,at,cf,au,cg,ch,ci,cj,aM,l1,l2)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto v
ad:Y=as
goto ae
w:co= *_i32(a,uint32(c)+176)
Fn34280(m,co)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto x
y:cr= *_i32(a,uint32(c)+232)
Fn34280(m,cr)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto z
A:cu= *_i32(a,uint32(c)+288)
Fn34280(m,cu)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto l
goto l
}
func Fn35176(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ac,cd,aS,c,aT,h,A,ce,aU,i,ad,b,aV,aW,cf,cg int32
var ae,J,af,ch,ci,cj,aX,aY,K,aZ,a0,ck,a1,a2,p,L int32
var ag,N,cl,a3,a4,a5,a6,a7,a8,a9,ba,q,O,ah,r,k int32
var l,j,B,n,s,o,e,ai,bb,cm,aj,bc,bd,ak,cn,al int32
var co,am,cp,an,be,ao,cq,ap,bf,bg,bh,bi,bj,bk,bl,bm int32
var aq,ar,as,cr,bn,cs,t,at,bo,bp,P,ct,u,v,f,bq int32
var au,br,bs,cu,cv,av,aw,bt,bu,bv,ax,bw,bx,Q,cw,ay int32
var by,cx,w,az,C,g,cy,D,bz,R,cz,cA,cB,E,bA,bB int32
var bC,bD,S,bE,cC,bF,aA,bG,aB,T,U,V,W,cD,cE,cF int32
var cG,aC,aD,cH,x,F,G,X,Y,H,bH,bI,bJ,cI,cJ,bK int32
var cK,cL,cM,cN,cO,cP,bL,d,cQ,cR,Z,y,bM,bN,aE,aF int32
var aa,aG,bO,bP,bQ,z,ab,bR,bS,aH,bT,bU,bV,bW,bX,bY int32
var bZ,b0,b1,aI,aJ,aK,aL,b2,b3,b4,b5,aM,aN,b6,b7,b8 int32
var aO,b9,ca,cb,cc,aP,aQ,aR,I,cS int32
ac=0
cd=m.G0
aS=16
c=cd-aS
m.G0=c
aT= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c)+12)=aT
h= *_i32(a,uint32(l0)+4)
A= *_i32(a,uint32(h)+24)
ce=int32(*_u8(a,uint32(h)+28))
if ce&aS!=0{goto q
}
aU=188
r:i= *_i32(a,uint32(l1)+12)
ad= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(l1)+4)
aV=int32(*_i8(a,uint32(b)+36))
if aV<=0{goto s
}
cf= *_i32(a,uint32(b)+44)
cg=int32(*_i8(a,uint32(b)+48))
ae=cf
J=aV
af=cg
t:ch=int32(*_u8(a,uint32(h)+35))
ci= *_i32(a,uint32(l0)+20)
cj=int32(*_u8(a,uint32(A)+201))
aX=J-af+(i-ad)
if aX<=0{p=i
goto b
}
aY=i-1
K=int32(*_i8(a,uint32(aY)))
if 0<=K{p=i
goto b
}
if aX==1{goto i
}
if 4294967231<uint32(K){goto i
}
aZ=i-2
a0=int32(*_u8(a,uint32(aZ)))
if a0&240!=224{p=i
goto b
}
ck=int32(*_u8(a,uint32(a0&15)+uint32(_consts[192])))
if int32(uint32(ck)>>(uint(int32(uint32(K&224)>>5))%32))&1!=0{goto u
}
a1=i
v:p=a1
b:if ch!=0{goto w
}
L=3072
x:ag=A+60
N= *_i32(a,uint32(A+aU))
cl= *_i32(a,uint32(A)+208)
a3= *_i32(a,uint32(A)+52)
a4=0
a5=ci-aT
if a4<a5{goto y
}
a6=a4
z:if a6==0{goto A
}
a7=0
*_u8(a,uint32(b)+36)=uint8(a7)
*_i32(a,uint32(b)+44)=a7
a8=ac
a9=J
ba=1
B:q=a8
O=ae
ah=ba
r=a5
k=J
l=ad
j=af
B=a9
j:if ah==0{goto C
}
P=k&255
if j<=P{goto D
}
ct= *_i32(a,uint32(l1)+12)
u=l
v=O
f=P
bq=k
E:if uint32(u)<uint32(ct){goto F
}
bw=B&255
if base.I32_extend8_s(f)<=base.I32_extend8_s(B){goto G
}
bx=l-P
Q=bw
H:cw=int32(*_u8(a,uint32(bx+Q)))
*_u8(a,uint32(Q+(b+37)))=uint8(cw)
ay=Q+1
if uint32(ay)<uint32(f){Q=ay
goto H
}
by=bx+ay
I: *_i32(a,uint32(b)+48)=j
*_u8(a,uint32(b)+36)=uint8(f)
*_i32(a,uint32(b)+44)=v
*_i32(a,uint32(l1)+8)=by
cx= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+16)=cx
k:m.G0=c+16
return
q:aU=192
goto r
s:aW=0
ae=ac
J=aW
af=aW
goto t
i:if uint32((K+62)&255)<46{goto J
}
a2=i
K:p=a2
goto b
u:a1=aZ
goto v
J:a2=aY
goto K
w:L=2048
goto x
y:a6=ae
goto z
A:a8=ad
a9=ac
ba=0
goto B
a: *_i32(a,uint32(l1)+8)=I
cS= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+16)=cS
goto k
L:cQ= *_i32(a,uint32(l2))
if 0<cQ{I=d
goto a
}
cR= *_i32(a,uint32(h)+180)
if 0<=cR{I=d
goto a
}
Z= *_i32(a,uint32(l1)+12)
if uint32(Z)<=uint32(d){I=d
goto a
}
y=int32(*_i8(a,uint32(d)))
*_u8(a,uint32(b)+37)=uint8(y)
bM=1
if 0<=y{aE=bM
goto l
}
if 50<uint32((y+62)&255){aE=0
goto l
}
if 4294967279<uint32(y){goto M
}
bN=2
N:aE=base.B2i32(4294967263<uint32(y))+bN
l:aF=y&255
aa=d+1
if uint32(Z)<=uint32(aa){goto O
}
aG=b+37
bO=d^ -1+Z
bP=3
bQ=bO&bP
if uint32(Z-d-2)<uint32(bP){goto P
}
z=aa
ab=1
bR=aF
bS=bO& -4
Q:aH=aG+base.I32_extend8_s(ab)
bT=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(aH))=uint8(bT)
bU=1
bV=int32(*_u8(a,uint32(z+bU)))
*_u8(a,uint32(aH+bU))=uint8(bV)
bW=2
bX=int32(*_u8(a,uint32(z+bW)))
*_u8(a,uint32(aH+bW))=uint8(bX)
bY=3
bZ=int32(*_u8(a,uint32(z+bY)))
*_u8(a,uint32(aG+base.I32_extend8_s(ab+bY)))=uint8(bZ)
b0=12
b1=6
aI=bZ+((bV+(bR<<(uint(b0)%32)+bT<<(uint(b1)%32)))<<(uint(b0)%32)+bX<<(uint(b1)%32))
aJ=4
aK=z+aJ
aL=ab+aJ
b2=bS-aJ
if b2!=0{z=aK
ab=aL
bR=aI
bS=b2
goto Q
}
if bQ==0{aP=aK
aQ=aL
aR=aI
goto m
}
b3=aK
b4=aL
b5=aI
R:aM=b3
aN=b4
b6=b5
b7=bQ
S:b8=int32(*_u8(a,uint32(aM)))
*_u8(a,uint32(aG+base.I32_extend8_s(aN)))=uint8(b8)
aO=1
b9=aM+aO
ca=aN+aO
cb=b8+b6<<6
cc=b7-aO
if cc!=0{aM=b9
aN=ca
b6=cb
b7=cc
goto S
}
aP=b9
aQ=ca
aR=cb
m: *_i32(a,uint32(b)+48)=aE
*_u8(a,uint32(b)+36)=uint8(aQ)
*_i32(a,uint32(b)+44)=aR
I=aP
goto a
c:goto L
d:if uint32(L)<=uint32(H&65535){goto T
}
bJ=26243332
*_i32(a,uint32(c)+8)=bJ
cI= *_i32(a,uint32(h)+24)
cJ= *_i32(a,uint32(c)+12)
bK=0
cK=int32(*_i8(a,uint32(l0)+2))
cL=Fn35164(m,h,cI,F,c+8,bJ,c+12,cJ+G,bK,-1,cK,l2)
a=m.M
cM= *_i32(a,uint32(l2))
if bK<cM{goto U
}
cN= *_i32(a,uint32(h)+180)
if 0<=cN{goto V
}
cO= *_i32(a,uint32(l0)+20)
cP= *_i32(a,uint32(c)+12)
bL=cO-cP
W:q=x
O=F
ah=0
r=bL
k=X
l=Y
goto j
C:if uint32(p)<=uint32(q){d=q
goto c
}
if 0<r{goto X
}
bp=q
Y: *_i32(a,uint32(l2))=15
I=bp
goto a
X:n=q
s=r
Z:o=n+1
e=int32(*_u8(a,uint32(n)))
if 0<=base.I32_extend8_s(e){goto aa
}
ai=e&255
if uint32(ai)<=223{goto ab
}
if ai!=224{goto ac
}
co=int32(*_u8(a,uint32(o)))
am=co^128
if am&224!=32{goto e
}
cp=int32(*_u8(a,uint32(n)+2))
an=(cp^ -128)&255
if 63<uint32(an){goto e
}
be=n+3
ao=1
cq=int32(*_u16(a,uint32(ag+am<<(uint(ao)%32))))
ap=int32(*_u16(a,uint32(N+cq<<(uint(ao)%32)+an<<(uint(ao)%32))))
if uint32(L)<=uint32(ap){t=be
at=ap
goto f
}
bf=be
bg=ap
bh=an
bi=am
ad:x=bf
F=bi<<6|bh
G=s
X=k
Y=o
H=bg
goto d
ae:bp=t
goto Y
f:bo= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=bo+1
*_u8(a,uint32(bo))=uint8(at)
if uint32(p)<=uint32(t){d=t
goto c
}
if base.B2i32(s<2)==0{n=t
s=s-1
goto Z
}
goto ae
af:cr=int32(*_u16(a,uint32(ag)))
bn=1
cs=int32(*_u16(a,uint32(N+cr<<(uint(bn)%32)+e<<(uint(bn)%32))))
x=o
F=e
G=s
X=k
Y=o
H=cs
goto d
aa:if int32(uint32(cl)>>(uint(int32(uint32(e)>>2))%32))&1==0{goto af
}
t=o
at=e
goto f
g:q=n
O=e
ah=1
r=s
k=aq
l=o
j=ar
B=as
goto j
n:aq=1
ar=bm+bl
as=0
goto g
ag:if 239<uint32(bj){goto ah
}
bk=2
ai:bl=bk
bm=1
goto n
e:bl=2
bm=base.B2i32(223<uint32(e&255))
goto n
ac:bj=e&255
if uint32(bj)<245{goto ag
}
aq=1
ar=0
as=0
goto g
ab:if uint32(ai)<194{goto aj
}
cm=int32(*_u8(a,uint32(o)))
aj=(cm^ -128)&255
if 63<uint32(aj){goto e
}
bc=n+2
bd=e&31
ak=1
cn=int32(*_u16(a,uint32(ag+bd<<(uint(ak)%32))))
al=int32(*_u16(a,uint32(N+cn<<(uint(ak)%32)+aj<<(uint(ak)%32))))
if uint32(L)<=uint32(al){t=bc
at=al
goto f
}
bf=bc
bg=al
bh=aj
bi=bd
goto ad
aj:bb=0
aq=1
ar=bb
as=bb
goto g
ah:bk=3
goto ai
h:if C==j{goto ak
}
E=B&255
bA=w+(E-C)
if base.I32_extend8_s(g)<=base.I32_extend8_s(B){aD=bA
goto o
}
bB=g&255
bC=(g-E)&3
if bC==0{goto al
}
bD=w-C
S=E
bE=bC
am:cC=int32(*_u8(a,uint32(S+bD)))
*_u8(a,uint32(S+(b+37)))=uint8(cC)
bF=1
aA=S+bF
bG=bE-bF
if bG!=0{S=aA
bE=bG
goto am
}
aB=aA
T=aA+bD
an:if 4294967292<uint32(E-bB){aD=T
goto o
}
U=0
ao:V=U+(aB+b)
W=U+T
cD=int32(*_u8(a,uint32(W)))
*_u8(a,uint32(V+37))=uint8(cD)
cE=int32(*_u8(a,uint32(W+1)))
*_u8(a,uint32(V+38))=uint8(cE)
cF=int32(*_u8(a,uint32(W+2)))
*_u8(a,uint32(V+39))=uint8(cF)
cG=int32(*_u8(a,uint32(W+3)))
*_u8(a,uint32(V+40))=uint8(cG)
aC=U+4
if bB-aB!=aC{U=aC
goto ao
}
aD=aC+T
o: *_i32(a,uint32(l1)+8)=aD
*_u8(a,uint32(b)+36)=uint8(g)
cH= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+16)=cH
*_i32(a,uint32(l2))=12
goto k
D:w=l
az=O
C=P
g=k
goto h
ap:w=u
az=v
C=f
g=f
goto h
F:au=int32(*_u8(a,uint32(u)))
br=base.I32_extend8_s(au)
bs=0
if base.B2i32(base.B2i32(uint32(j)<3)==bs)&base.B2i32(uint32(f)<2)==bs{av=base.B2i32(br< -64)
goto p
}
if j==3{goto aq
}
cv=int32(*_u8(a,uint32(int32(uint32(au)>>4))+uint32(_consts[193])))
av=cv&(int32(1)<<(uint(v&7)%32))
p:if av==0{goto ap
}
aw=1
bt=bq+aw
bu=u+aw
bv=v<<6+au
ax=f+aw
if ax<j{u=bu
v=bv
f=ax
bq=bt
goto E
}
w=bu
az=bv
C=ax
g=bt
goto h
aq:cu=int32(*_u8(a,uint32(v&15)+uint32(_consts[192])))
av=cu&(int32(1)<<(uint(int32(uint32(br&224)>>5))%32))
goto p
G:by=u+(bw-f)
goto I
ak:cy= *_i32(a,uint32(j<<2)+uint32(_consts[194]))
D=az-cy
if 4<=base.I32_extend8_s(g){goto ar
}
as:R=1
cz=int32(*_u16(a,uint32(a3+D>>10<<(uint(R)%32))))
cA=int32(*_u16(a,uint32(a3+int32(uint32(D)>>3)&126+cz<<(uint(R)%32))))
cB=int32(*_u16(a,uint32(N+D&15<<(uint(R)%32)+cA<<(uint(R)%32))))
x=w
F=D
G=r
X=g
Y=l
H=cB
goto d
ar:bz=0
if cj&1==bz{x=w
F=D
G=r
X=g
Y=l
H=bz
goto d
}
goto as
al:aB=E
T=bA
goto an
T:bH= *_i32(a,uint32(c)+12)
bI=1
*_i32(a,uint32(c)+12)=bH+bI
*_u8(a,uint32(bH))=uint8(H)
bL=G-bI
goto W
U: *_i32(a,uint32(h)+56)=cL
d=x
goto c
V: *_i32(a,uint32(l2))= -127
d=x
goto c
M:bN=3
goto N
O:aP=aa
aQ=bM
aR=aF
goto m
P:b3=aa
b4=1
b5=aF
goto R
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
