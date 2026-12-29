//go:build !arm64 && !amd64

package p134
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p133"
"unsafe"
)
func Fn621(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,j,T,U,V,W,X,aI,aJ,Y,aK,aL,aM,s,aN int32
var aO,aP,aQ,g,Z,aa,ab,ac,aR,aS,ad,aT,aU,aV,t,aW int32
var aX,aY,aZ,k,ae,a0,af,a1,ag,a2,ah,D,a3,ai,a4,a5 int32
var h,u,a6,e,a7,a8,a9,aj,ba,bb,bc,ak,bd,be,bf,al int32
var bg,am,an,bh,bi,bj,E,bk,bl,bm,v,F,p,bn,ao,bo int32
var bp,G,H,B,bq,br,bs,I,bt,l,bu,ap,n,bv,bw,bx int32
var by,bz,bA,bB,bC,aq,ar,bD,bE,w,x,y,bF,bG,z,J int32
var bH,bI,bJ,bK,bL,bM,bN,bO,as,bP,bQ,C,d,bR,at,bS int32
var au,bT,av,K,aw,L,ax,N,O,bU,bV,bW,bX,P,b,bY int32
var bZ,b0,b1,ay,az,b2,q,A,b3,b4,r,b5,Q,b6,b7,b8 int32
var aA,o,b9,ca,cb,cc,cd,ce,cf,R,cg,ch,ci,cj,ck,S int32
var cl,aB,aC,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,aD,aE int32
var cx,aF,cy,cz,cA,cB,cC,cD,aG,cE,cF,cG,cH,aH,cI,cJ int32
var cK,cL,cM,i int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_=bz,bH,bJ,b6,cd,ch,co,cq,cs,cu,cz,cG,cI,cL
c=0
f=m.G0
j=f+ -64
m.G0=j
T= *_i32(a,uint32(l1)+4)
U= *_i32(a,uint32(l1)+116)
if U!=0{goto o
}
ae=c
p:a0= *(*int32)(unsafe.Add(a,_consts[0]))
af=Fn13251(m,a0,8943049,14)
a=m.M
if af==0{goto q
}
a1= *_i32(a,uint32(af))
ag= *_i32(a,uint32(20+a1))
a2= *(*int32)(unsafe.Add(a,_consts[1]))
if ag!=0{goto r
}
ah=a2
s:D=ah
t:a3= *_i32(a,uint32(D)+16)
if a3!=0{goto u
}
ai=0
v:C=ae
d=ai
h:if C!=0{goto w
}
bR= *(*int32)(unsafe.Add(a,_consts[0]))
at=Fn13251(m,bR,8827115,14)
a=m.M
if at==0{goto x
}
bS= *_i32(a,uint32(at))
au= *_i32(a,uint32(20+bS))
bT= *(*int32)(unsafe.Add(a,_consts[1]))
if au!=0{goto y
}
av=bT
z:K=av
A:aw= *_i32(a,uint32(K)+16)
if aw!=0{goto B
}
L=0
C:ax=base.B2i32(d!=0)
if d!=0{N=ax
O=L
goto i
}
if aw==0{goto D
}
N=ax
O=L
i:bU=Fn16489(m,l0,d,O)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bU!=0{goto b
}
Fn17914(m)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if N==0{goto b
}
bX= *_i32(a,uint32(l0)+20)
P=0
b=Fn11241(m,d,9137603,P,P,P)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if b==0{goto E
}
b0= *_i32(a,uint32(b)+56)
b1= *_i32(a,uint32(b0)+8)
if b1==0{goto F
}
aF=0
Fn11193(m,b,aF,2,1,17,8587303,aF)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz=Fn11207(m,b,3)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
i= -1
c:m.G0=j- -64
return i
G:a4= *_i32(a,uint32(T)+60)
if a4!=0{C=k
d=g
goto h
}
a5=m.G0
h=a5-16
m.G0=h
u=Fn17197(m,24127332)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(h)+12)=0
e=Fn18710(m,10574,10575)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if e!=0{goto H
}
I:if g==0{goto J
}
if e==0{goto K
}
if u==0{goto L
}
am=0
an=Fn20027(m,am,am)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(h)+12)=an
if an==0{goto M
}
bl=Fn17205(m,u,108,3,g)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if 0<bl{goto N
}
v=0
d:w=0
x=v
y=c
e:Fn19982(m,x)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn19451(m,w,10555)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
z=0
J=y
j:bH=Fn18737(m,J)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=Fn17198(m,u)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(h)+12)
Fn20024(m,bL)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
Fn18712(m,e)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if z!=0{goto O
}
P:m.G0=h+16
if z==0{goto Q
}
Fn16368(m,l0,z)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
C=k
d=g
goto h
o:V= *_i32(a,uint32(U)+20)
if V==0{g=c
goto g
}
W=8785150
X=8943098
aI= *_i32(a,uint32(V)+8)
aJ=Fn37997(m,W)
a=m.M
Y=Fn13251(m,aI,W,aJ)
a=m.M
if Y==0{goto R
}
aK= *_i32(a,uint32(Y))
aL=Fn37997(m,X)
a=m.M
aM=Fn13251(m,aK,X,aL)
a=m.M
s=aM
S:if s==0{g=c
goto g
}
aN=int32(*_u8(a,uint32(s)+8))
if aN!=6{goto T
}
U:aQ= *_i32(a,uint32(s))
g=aQ+20
g:Z= *_i32(a,uint32(l1)+116)
if Z==0{k=c
goto f
}
aa= *_i32(a,uint32(Z)+20)
if aa==0{k=c
goto f
}
ab=8785150
ac=8827123
aR= *_i32(a,uint32(aa)+8)
aS=Fn37997(m,ab)
a=m.M
ad=Fn13251(m,aR,ab,aS)
a=m.M
if ad==0{goto V
}
aT= *_i32(a,uint32(ad))
aU=Fn37997(m,ac)
a=m.M
aV=Fn13251(m,aT,ac,aU)
a=m.M
t=aV
W:if t==0{k=c
goto f
}
aW=int32(*_u8(a,uint32(t)+8))
if aW!=6{goto X
}
Y:aZ= *_i32(a,uint32(t))
k=aZ+20
f:if g!=0{goto G
}
ae=k
goto p
R:s=0
goto S
T:aO=Fn13648(m,s)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{g=c
goto g
}
goto U
a:return 0
V:t=0
goto W
X:aX=Fn13648(m,t)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{k=c
goto f
}
goto Y
q:D=0
goto t
r:ah=ag
goto s
u:ai=D+20
goto v
H: *_i32(a,uint32(e)+24)=10579
*_i32(a,uint32(e)+20)=10578
*_i32(a,uint32(e)+12)=10576
*_i32(a,uint32(e)+16)=10577
goto I
N:F=0
p=Fn18737(m,F)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
ao=0
bo=Fn19140(m,u,h+12,ao,ao)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo==0{z=F
J=p
goto j
}
G=F
H=0
Z:if G!=0{l=G
goto k
}
B=Fn19435(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if B!=0{goto aa
}
ab:if B!=0{l=B
goto k
}
Fn17928(m)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn17929(m,9121103,812,8430487)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
I=0
Fn17930(m,20,524303,I,I)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
w=I
x=H
y=p
goto e
J:Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9121103,784,8430487)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
aj=0
Fn17930(m,20,786690,aj,aj)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
v=c
goto d
K:Fn17928(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17929(m,9121103,788,8430487)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
ak=0
Fn17930(m,20,524303,ak,ak)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
v=c
goto d
L:Fn17928(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn17929(m,9121103,792,8430487)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
al=0
Fn17930(m,20,524320,al,al)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
v=c
goto d
M:Fn17928(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn17929(m,9121103,798,8430487)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
E=0
Fn17930(m,20,524299,E,E)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
v=E
goto d
ac:z=l
J=p
goto j
k:bu= *_i32(a,uint32(h)+12)
ap= *_i32(a,uint32(bu)+40)
if ap==0{w=l
x=H
y=p
goto e
}
n=Fn19983(m,ap)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if n==0{goto ad
}
bw=Fn18716(m,e,n)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw!=0{goto ae
}
bz=Fn18714(m,e,n)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=Fn19448(m,l,n)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB==0{w=l
x=n
y=p
goto e
}
aq=n
af:ar=0
bD=Fn19140(m,u,h+12,ar,ar)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD!=0{G=l
H=aq
goto Z
}
goto ac
aa: *_i32(a,uint32(B)+24)=10573
goto ab
ad:w=l
x=0
y=p
goto e
ae:Fn19982(m,n)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
aq=0
goto af
O:Fn17914(m)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto P
Q:as=0
Fn11193(m,l1,as,2,1,71,8943064,as)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
i= -1
goto c
b: *_i32(a,uint32(l0)+276)=319
*_i32(a,uint32(l0)+236)=1
i=0
goto c
l:if aH!=0{goto ag
}
*_i32(a,uint32(j)+48)=d
Fn11193(m,b,0,2,1,70,9570935,f+-16)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
cL=Fn11207(m,b,3)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
i= -1
goto c
ah: *_i32(a,uint32(j)+16)=d
Fn11193(m,b,0,2,1,70,9570935,f+-48)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG=Fn11207(m,b,3)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
i= -1
goto c
D:cB= *_i32(a,uint32(T)+60)
if cB==0{goto b
}
cC=Fn16488(m,l0)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if cC!=0{goto b
}
aG=0
Fn11193(m,l1,aG,2,1,60,9069321,aG)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
i= -1
goto c
w:N=base.B2i32(d!=0)
O=C
goto i
x:K=0
goto A
y:av=au
goto z
B:L=K+20
goto C
E: *_i32(a,uint32(j))=d
Fn13870(m,2,9562776,j)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
i= -1
goto c
F:ay=0
az=Fn11221(m,b,ay,ay,f+-4)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if az==0{goto ah
}
q=az
A=0
m:b3=Fn37990(m,q,9822830)
a=m.M
if b3!=0{goto ai
}
aj:r=Fn17197(m,24127388)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
Q=q
ak:b6=Fn17213(m,r,Q)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn11415(m,Q)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
aA=0
o=Fn11221(m,b,aA,aA,f+-4)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if o==0{goto al
}
ca=Fn37990(m,o,9510554)
a=m.M
if ca==0{goto n
}
cb=Fn37990(m,o,9822859)
a=m.M
if cb==0{goto n
}
cc=Fn37990(m,o,9836184)
a=m.M
if cc!=0{Q=o
goto ak
}
n:cd=Fn17213(m,r,o)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
Fn11415(m,o)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
R=Fn601(m,r)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch=Fn17198(m,r)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if R!=0{goto am
}
S=A
an:Fn20024(m,R)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
aB=0
aC=Fn11221(m,b,aB,aB,f+-4)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if aC!=0{q=aC
A=S
goto m
}
aH=S
goto l
ao:aH=A
goto l
ap:Fn11415(m,q)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
aD=0
aE=Fn11221(m,b,aD,aD,f+-4)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if aE!=0{q=aE
goto m
}
goto ao
ai:b4=Fn37990(m,q,9836154)
a=m.M
if b4!=0{goto ap
}
goto aj
al:if A==0{goto aq
}
cs=Fn11207(m,b,3)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu=Fn17198(m,r)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto b
am:cj=Fn19857(m,bX,R)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
S=A+base.B2i32(cj!=0)
goto an
aq: *_i32(a,uint32(j)+32)=d
Fn11193(m,b,0,2,1,70,9570935,f+-32)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co=Fn11207(m,b,3)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq=Fn17198(m,r)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
i= -1
goto c
ag:cI=Fn11207(m,b,3)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto b
goto b
}
func Fn717(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int64){a:=m.M
var G,ao,c,f,ap,d,x,H,aq,O,P,ar,as,at,au,Q int32
var av,aw,e,ax,y,ay,az,aA,aB,aC,aD,z,l,R,aE,S int32
var g,I,T,r,aF,aG,U,n,s,aH,V,aI,aJ,aK,aL,A int32
var aM,W,aN,aO,o,X,aP,aQ,J,B,aR,Y,p,t,aS,Z int32
var aT,aU,aV,aW,C,aX,aa,aY,aZ,ab,b,a0,a1,a2,a3,D int32
var a4,a5,a6,K,ac,a7,ad,ae,a8,a9,ba,bb,bc,bd,u,L int32
var af,h,i,v,be,bf,bg,bh,j,bi,bj,bk,bl,bm,ag,ah int32
var q,w,bn,ai,bo,bp,bq,br,E,bs,aj,N,bt,bu int32
var ak,al,F,am,an,k int64
_,_,_=aN,aY,bt
G=0
ao=m.G0
c=ao-16
m.G0=c
f=Fn13254(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l2)+8)=775
*_i32(a,uint32(l2))=f
*(*int32)(unsafe.Add(a,_consts[2]))=0
d=l1+20
x=base.I32_wrap_i64(l4)
H=x&4
aq= *_i32(a,uint32(l0)+16)
if uint64(l3-1)<=18446744073709551613{goto m
}
ak= -1
n:O=aq+1
P=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
if P!=0{goto e
}
if 32<uint32(O){goto e
}
ar=1
*(*uint8)(unsafe.Add(a,_consts[3]))=uint8(ar)
as= *(*int32)(unsafe.Add(a,_consts[4]))
e=as
o:ax= *_i32(a,uint32(l0)+20)
y=e+56
ay= *_i32(a,uint32(l0))
az= *_i32(a,uint32(l1)+16)
aA= *(*int32)(unsafe.Add(a,_consts[5]))
aB=Fn675(m,ay,d,az,0,(ax^-1)<<11&1073741824,e,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *(*int32)(unsafe.Add(a,_consts[6]))
if aD!=0{goto p
}
z=G
l=aB
al=ak
q:if 0<=l{goto r
}
if l== -1{v=z
goto c
}
u=z
L=l
s:switch L+53{case 0:goto t
default:case 6:h=u
i=2
goto b
case 17:goto u
}
if uint32(L+23)<21{goto v
}
af=1
w:h=u
i=af
b: *(*int32)(unsafe.Add(a,_consts[2]))=i
v=h
c:be= *(*int32)(unsafe.Add(a,_consts[4]))
if be!=e{goto x
}
y: *(*uint8)(unsafe.Add(a,_consts[3]))=uint8(P)
bg= *(*int32)(unsafe.Add(a,_consts[2]))
if bg==0{j=v
goto f
}
Fn13803(m,l2)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(l2)+8)=2
d:m.G0=c+16
return
a:return
f:if x&1!=0{goto z
}
A:if H!=0{goto B
}
if j==0{goto C
}
ag=j+d
ah= *_i32(a,uint32(l1)+16)
q=ah-j
if 2<=uint32(q){goto D
}
if j==ah{goto E
}
bq=int32(*_u8(a,uint32(ag)))
br= *_i32(a,uint32(bq<<2)+uint32(_consts[7]))
E=br
g: *_i32(a,uint32(c))=E
bs=int32(*_u8(a,uint32(E)+4))
if bs&64!=0{goto F
}
aj=262
G:N=aj
h: *_i32(a,uint32(c)+8)=N
bt=Fn13302(m,f,c)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto d
m:if l3<2{j=G
goto f
}
ak=l3
goto n
e:at= *_i32(a,uint32(l0))
au= *(*int32)(unsafe.Add(a,_consts[8]))
Q=Fn672(m,at,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if Q!=0{e=Q
goto o
}
*(*int32)(unsafe.Add(a,_consts[2]))=1
Fn13803(m,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l2)+8)=2
goto d
p:h=G
i=1
goto b
r:if l==0{goto H
}
S=l
I:g=z
I=S
F=al
J:T=1
r= *_i32(a,uint32(y))
aF= *_i32(a,uint32(y)+4)
if uint32(aF)<uint32(r){h=g
i=T
goto b
}
if base.B2i32(g==r)&x==0{goto K
}
k=F
L:if l4&2==0{goto i
}
if uint32(I)<2{goto i
}
o=e+64
X=I-1
M:if x&1!=0{goto N
}
O:J= *_i32(a,uint32(o+4))
B= *_i32(a,uint32(o))
if H!=0{goto P
}
Y=B+d
p=J-B
if 2<=uint32(p){goto Q
}
if B==J{goto R
}
aV=int32(*_u8(a,uint32(Y)))
aW= *_i32(a,uint32(aV<<2)+uint32(_consts[7]))
C=aW
j: *_i32(a,uint32(c))=C
aX= *_i32(a,uint32(C)+4)
if aX&64!=0{goto S
}
aa=262
T: *_i32(a,uint32(c)+8)=aa
aY=Fn13302(m,f,c)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
k:ab=X-1
if ab!=0{o=o+8
X=ab
goto M
}
i:b= *_i32(a,uint32(y)+4)
a0= *_i32(a,uint32(y))
if b!=a0{goto U
}
if base.B2i32(k!= -1)&base.B2i32(k<2)!=0{v=b
goto c
}
a1= *_i32(a,uint32(l0))
a2= *_i32(a,uint32(l1)+16)
a3= *(*int32)(unsafe.Add(a,_consts[5]))
D=Fn675(m,a1,d,a2,b,-1073741816,e,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if 0<=D{g=b
I=D
F=k
goto J
}
if D!= -1{u=b
L=D
goto s
}
a5= *_i32(a,uint32(l1)+16)
if uint32(a5)<=uint32(b){v=b
goto c
}
a6=int32(*_u8(a,uint32(l0)+22))
if a6&8!=0{goto V
}
ad=1
W:ae=b+ad
X:if base.B2i32(k!= -1)&base.B2i32(k<2)!=0{v=b
goto c
}
a8= *_i32(a,uint32(l0))
a9= *_i32(a,uint32(l1)+16)
ba= *(*int32)(unsafe.Add(a,_consts[5]))
bb=Fn675(m,a8,d,a9,ae,1073741824,e,ba)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *(*int32)(unsafe.Add(a,_consts[6]))
if bd==0{z=b
l=bb
al=k
goto q
}
h=b
i=T
goto b
H:R=0
Fn10898(m,R,8,8575773,R)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
S=O
goto I
K:if H!=0{goto Y
}
U=g+d
n=r-g
if 2<=uint32(n){goto Z
}
if g==r{goto aa
}
aK=int32(*_u8(a,uint32(U)))
aL= *_i32(a,uint32(aK<<2)+uint32(_consts[7]))
A=aL
l: *_i32(a,uint32(c))=A
aM= *_i32(a,uint32(A)+4)
if aM&64!=0{goto ab
}
W=262
ac: *_i32(a,uint32(c)+8)=W
aN=Fn13302(m,f,c)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
ad:am= -1
if F==am{goto ae
}
an=F-1
af:k=an
goto L
Y:Fn699(m,f,d,g,r,0,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto ad
Z:s=Fn11465(m,n,1,24)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(s)+16)=n
*_i64(a,uint32(s)+8)=0
*_i64(a,uint32(s))=94489280513
V=s+20
if n!=0{goto ag
}
ah:aI=0
*_u8(a,uint32(V+n))=uint8(aI)
A=s
goto l
ag:base.MemoryCopy(m,V,U,n)
goto ah
aa:aJ= *(*int32)(unsafe.Add(a,_consts[1]))
A=aJ
goto l
ab:W=6
goto ac
ae:an=am
goto af
N:aP= *_i32(a,uint32(o))
aQ= *_i32(a,uint32(o+4))
if aP==aQ{goto k
}
goto O
P:Fn699(m,f,d,B,J,0,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto k
Q:t=Fn11465(m,p,1,24)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(t)+16)=p
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=94489280513
Z=t+20
if p!=0{goto ai
}
aj:aT=0
*_u8(a,uint32(Z+p))=uint8(aT)
C=t
goto j
ai:base.MemoryCopy(m,Z,Y,p)
goto aj
R:aU= *(*int32)(unsafe.Add(a,_consts[1]))
C=aU
goto j
S:aa=6
goto T
U:ae=b
goto X
V:K=0
ak:ac=K+1
a7=int32(*_i8(a,uint32(K+(b+(l1+21)))))
if a7< -64{K=ac
goto ak
}
ad=ac
goto W
u:h=u
i=5
goto b
t:h=u
i=3
goto b
v:af=4
goto w
x:Fn673(m,e)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto y
z:bi= *_i32(a,uint32(l1)+16)
if uint32(bi)<=uint32(j){goto d
}
goto A
B:bj= *_i32(a,uint32(l1)+16)
Fn699(m,f,d,j,bj,0,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto d
C: *_i32(a,uint32(c))=l1
bl=int32(*_u8(a,uint32(l1)+4))
if bl&64!=0{N=6
goto h
}
bm= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=bm+1
N=262
goto h
D:w=Fn11465(m,q,1,24)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(w)+16)=q
*_i64(a,uint32(w)+8)=0
*_i64(a,uint32(w))=94489280513
ai=w+20
if q!=0{goto al
}
am:bo=0
*_u8(a,uint32(q+ai))=uint8(bo)
E=w
goto g
al:base.MemoryCopy(m,ai,ag,q)
goto am
E:bp= *(*int32)(unsafe.Add(a,_consts[1]))
E=bp
goto g
F:aj=6
goto G
}
func Fn4224(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aL,aM,aN,q,F,g,r,ac,ad,s,b,G,ae,H,af,h int32
var I,ag,t,aO,ah,aP,ai,J,aQ,aj,K,ak,al,i,L,am int32
var u,aR,an,aS,ao,N,v,e,w,j,k,O,ap,x,aT,aq int32
var aU,P,ar,l,Q,as,y,aV,at,aW,R,au,av,z,aw,S int32
var aX,ax,ay,n,aY,aZ,a0,A,B,az,aA,o,aB,C,a1,aC int32
var a2,aD,T,U,aE,a3,a4,a5,a6,V,a7,a8,a9,aF,ba,bb int32
var d,bc,bd,be,aG,bf,bg,D,W,bh,X,Y,aH,Z,p,aa int32
var aI,E,bi,aJ,bj,aK,ab,c,bk int32
var f int64
_=aX
aL=m.G0
aM=m.G4
if aL-aM<65536{goto d
}
aN=m.G0
m.G0=aN-32
*_i32(a,uint32(l0)+76)=l1
q=l1
e:F=q+4
if uint32(l2)<uint32(F){s=q
goto f
}
g= *_i32(a,uint32(q))
r=16843009
ac=(g^1010580540-r|(g^640034342-r|(g^218959117-r|(g-r))))&(g^ -1)& -2139062144
if ac==0{q=F
goto e
}
ad=16843009
s=F+int32(uint32((ac-1)&ad*ad)>>24)-5
f:if l2!=s{goto g
}
X=l1
Y=s
h:aH= *_i32(a,uint32(l0)+72)
Z= *_i32(a,uint32(l0)+68)
p=Y-X
if uint32(aH)<uint32(Z+p){goto i
}
aK=X
ab=Z
j:if p!=0{goto k
}
l: *_i32(a,uint32(l0)+68)=p+ab
c=Y
a:bk=m.G0
m.G0=bk+32
return c
d:base.Wasm_trap_unreachable()
for{}
m: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
n: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
o: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
p: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
q: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
r: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
g:b=s
s:G=int32(*_u8(a,uint32(b)))
switch G{case 0:goto t
case 1,2,3,4,5,6,7,8,9,10,11,12:D=b
goto c
case 13:goto u
default:}
if G!=38{goto v
}
aj= *_i32(a,uint32(l0)+72)
K= *_i32(a,uint32(l0)+68)
ak=b+1
al= *_i32(a,uint32(l0)+76)
i=ak-al
if uint32(aj)<uint32(K+i){goto w
}
ao=al
N=K
x:if i!=0{goto y
}
z: *_i32(a,uint32(l0)+4)=3149
*_i32(a,uint32(l0))=3127
*_i32(a,uint32(l0)+68)=i+N
c=ak
goto a
A:bh= *_i32(a,uint32(l0)+76)
X=bh
Y=W
goto h
c:W=D+1
if W!=l2{b=W
goto s
}
goto A
t:n= *_i32(a,uint32(l0)+32)
aY=int32(*_u8(a,uint32(l0)+128))
if aY==1{goto B
}
aG= *_i32(a,uint32(n)+36)
if aG== -1{goto C
}
*_i32(a,uint32(n)+36)=aG+1
bf= *_i32(a,uint32(l0)+44)
Fn3912(m,bf,b,45)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
D=b
goto c
u:v= *_i32(a,uint32(l0)+72)
e= *_i32(a,uint32(l0)+68)
w= *_i32(a,uint32(l0)+76)
j=b+1
if uint32(l2)<=uint32(j){goto D
}
l=j-w
if uint32(v)<uint32(e+l){goto E
}
R=e
au=w
F:if l!=0{goto G
}
H:av=l+R
*_i32(a,uint32(l0)+68)=av
z=10
*_u8(a,uint32(av-1))=uint8(z)
aw=b+2
*_i32(a,uint32(l0)+76)=aw
S=int32(*_u8(a,uint32(b)+1))
aX=base.B2i32(S==z)
if S==z{goto I
}
ax=j
J: *_i32(a,uint32(l0)+76)=ax
if S==z{goto K
}
ay=b
L:D=ay
goto c
v:if G!=60{D=b
goto c
}
ae= *_i32(a,uint32(l0)+72)
H= *_i32(a,uint32(l0)+68)
af= *_i32(a,uint32(l0)+76)
h=b-af
if uint32(ae)<uint32(H+h){goto M
}
ai=af
J=H
N:if h!=0{goto O
}
P: *_i32(a,uint32(l0)+68)=h+J
*_i32(a,uint32(l0))=3150
aQ= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(aQ)+4)=b
c=b+1
goto a
M:I= *_i32(a,uint32(l0)+64)
ag=h+ae-I+4096
t=Fn4328(m,I,ag)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
*_i32(a,uint32(l0)+64)=t
if t==0{goto r
}
*_i32(a,uint32(l0)+72)=t+ag
ah=t+(H-I)
*_i32(a,uint32(l0)+68)=ah
aP= *_i32(a,uint32(l0)+76)
ai=aP
J=ah
goto N
b:return 0
O:base.MemoryCopy(m,J,ai,h)
goto P
w:L= *_i32(a,uint32(l0)+64)
am=i+aj-L+4096
u=Fn4328(m,L,am)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
*_i32(a,uint32(l0)+64)=u
if u==0{goto q
}
*_i32(a,uint32(l0)+72)=u+am
an=u+(K-L)
*_i32(a,uint32(l0)+68)=an
aS= *_i32(a,uint32(l0)+76)
ao=aS
N=an
goto x
y:base.MemoryCopy(m,N,ao,i)
goto z
D:k=b-w
if uint32(v)<uint32(e+k){goto Q
}
P=e
ar=w
R:if k!=0{goto S
}
T: *_i32(a,uint32(l0)+4)=3149
*_i32(a,uint32(l0))=3097
*_i32(a,uint32(l0)+68)=P+k
c=j
goto a
Q:O= *_i32(a,uint32(l0)+64)
ap=k+v-O+4096
x=Fn4328(m,O,ap)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
*_i32(a,uint32(l0)+64)=x
if x==0{goto p
}
*_i32(a,uint32(l0)+72)=x+ap
aq=x+(e-O)
*_i32(a,uint32(l0)+68)=aq
aU= *_i32(a,uint32(l0)+76)
P=aq
ar=aU
goto R
S:base.MemoryCopy(m,P,ar,k)
goto T
E:Q= *_i32(a,uint32(l0)+64)
as=l+v-Q+4096
y=Fn4328(m,Q,as)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
*_i32(a,uint32(l0)+64)=y
if y==0{goto o
}
*_i32(a,uint32(l0)+72)=y+as
at=y+(e-Q)
*_i32(a,uint32(l0)+68)=at
aW= *_i32(a,uint32(l0)+76)
R=at
au=aW
goto F
G:base.MemoryCopy(m,R,au,l)
goto H
I:ax=aw
goto J
K:ay=j
goto L
B:aZ= *_i32(a,uint32(n))
if aZ!=0{goto U
}
V:A= *_i32(a,uint32(l0)+68)
B= *_i32(a,uint32(l0)+64)
if A==B{goto W
}
*_i32(a,uint32(n)+40)=2
az= *_i32(a,uint32(l0)+72)
aA= *_i32(a,uint32(l0)+76)
o=b-aA
if uint32(az)<uint32(A+o){goto X
}
aD=aA
T=A
Y:if o!=0{goto Z
}
aa:U= *_i32(a,uint32(l0)+32)
aE=o+T
*_i32(a,uint32(U)+20)=aE
a3= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(U)+16)=a3
*_i32(a,uint32(l0)+68)=aE
a4=int32(*_u8(a,uint32(l0)+120))
if a4&16==0{goto ab
}
V=U
ac:a7=int32(*_u8(a,uint32(V)+44))
if a7&1!=0{goto ad
}
aF=V
ae:ba= *_i32(a,uint32(l0)+12)
bb= *_i32(a,uint32(l0)+8)
d=m.T0[bb].(func(*base.Module,int32,int32,int32)int32)(m,l0,aF,ba)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto af
}
f=0
*_i64(a,uint32(d)+40)=f
*_i64(a,uint32(d)+32)=f
*_i64(a,uint32(d)+24)=f
*_i64(a,uint32(d)+16)=f
*_i64(a,uint32(d)+8)=f
*_i64(a,uint32(d))=f
be= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=be
c=l2
goto a
U:a0= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(n)+4)=a0
goto V
W:c=l2
goto a
X:aB=o-B+az+4096
C=Fn4328(m,B,aB)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
*_i32(a,uint32(l0)+64)=C
if C==0{goto n
}
*_i32(a,uint32(l0)+72)=C+aB
aC=C+(A-B)
*_i32(a,uint32(l0)+68)=aC
a2= *_i32(a,uint32(l0)+76)
aD=a2
T=aC
goto Y
Z:base.MemoryCopy(m,T,aD,o)
goto aa
ab:Fn4163(m,l0)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
a6= *_i32(a,uint32(l0)+32)
V=a6
goto ac
ad:Fn4164(m,l0)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
a9= *_i32(a,uint32(l0)+32)
aF=a9
goto ae
af:bd= *_i32(a,uint32(l0)+124)
if bd==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto a
}
c=l2
goto a
C: *_i32(a,uint32(l0)+124)=13
c=l2
goto a
i:aa= *_i32(a,uint32(l0)+64)
aI=p+aH-aa+4096
E=Fn4328(m,aa,aI)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
*_i32(a,uint32(l0)+64)=E
if E==0{goto m
}
*_i32(a,uint32(l0)+72)=E+aI
aJ=E+(Z-aa)
*_i32(a,uint32(l0)+68)=aJ
bj= *_i32(a,uint32(l0)+76)
aK=bj
ab=aJ
goto j
k:base.MemoryCopy(m,ab,aK,p)
goto l
}
func Fn5345(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var l,bm,b,bn,bo,bp,bq,br,R,S,bs,T,U,bt,bu,bv int32
var V,d,bw,bx,by,bz,bA,bB,bC,W,X,bD,Y,Z,bE,bF int32
var bG,aa,e,bH,bI,bJ,bK,bL,bM,bN,ab,ac,bO,ad,ae,bP int32
var bQ,bR,af,f,bS,bT,bU,p,ag,bV,bW,ah,bX,ai,bY,aj int32
var ak,v,bZ,al,H,q,b0,am,b1,b2,b3,b4,b5,b6,an,ao int32
var b7,ap,aq,b8,b9,ca,ar,g,cb,cc,as,cd,ce,cf,cg,at int32
var au,av,ch,aw,ax,ci,cj,ck,ay,h,cl,I,cm,cn,az,co int32
var aA,cp,cq,cr,cs,ct,aB,aC,cu,aD,aE,cv,cw,cx,aF,i int32
var cy,r,aG,cz,cA,aH,cB,aI,cC,aJ,aK,w,cD,aL,J,s int32
var aM,cE,cF,cG,n,cH,aN,cI,o,cJ,aO,cK,K,L,aP,aQ int32
var aR,x,aS,y,aT,aU,cL,aV,cM,aW,cN,t,aX,cO,cP,aY int32
var cQ,aZ,cR,a0,a1,z,cS,a2,N,k,cT,a3,a4,cU,a5,a6 int32
var cV,cW,cX,a7,j,cY,cZ,c0,O,P,c1,a8,c2,a9,c3,c4 int32
var c5,c6,ba,u,c7,bb,c8,c9,da,db,bc,dc,dd,de,df,dg int32
var bd,dh,di,be,dj,c int32
var bf,bg,bh,dk,A,bi,bj,dl,B,bk,bl,dm,C,D,dn,do int64
var dp,dq,dr,ds,dt,E,Q,F,du,dv,G,dw,dx int64
_=cp
l=0
bm=m.G0
b=bm-112
m.G0=b
bf=l1-3
if 16<uint64(bf){goto t
}
switch base.I32_wrap_i64(bf)-1{case 0,1,2,3,5,6,8,10,11,12,14:goto t
case 4:goto G
case 7:goto H
case 9:goto I
case 13:goto J
case 15:goto K
default:}
bn=int32(*_u8(a,uint32(l2)+8))
switch bn-2{case 0,1:goto L
case 2:goto M
default:case 4:goto N
}
O:R=int32(*_u8(a,uint32(l2)+8))
if R==10{goto P
}
T=l2
U=R
Q:switch U&255-2{case 0:goto R
case 1:goto S
case 2:goto T
case 3:goto U
case 4:goto V
case 5:goto W
case 6:goto X
case 7:goto Y
case 8,9,13,15:goto Z
case 10:goto aa
case 11:goto ab
case 12:goto ac
case 14:goto ad
case 16:goto ae
case 17:goto af
default:V=8793884
}
ag:d=V
c: *_i32(a,uint32(b))=d
Fn13878(m,8756867,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
c=l
b:m.G0=b+112
return c
t:a9= *_i32(a,uint32(l0))
c3= *_i32(a,uint32(a9)+28)
if c3!=0{goto ah
}
ai:bd=0
Fn5342(m,l0,bd,9424061,8584437)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
c=bd
goto b
I:cr=int32(*_u8(a,uint32(l0)+16))
if cr&1!=0{goto aj
}
ct=int32(*_u8(a,uint32(l2)+8))
if ct!=7{goto ak
}
r= *_i32(a,uint32(l2))
F=0
aG=0
cz=int32(*_u8(a,uint32(r)+8))
if cz&4!=0{goto al
}
aI= *_i32(a,uint32(r)+16)
cC= *_i32(a,uint32(r)+12)
aJ= *_i32(a,uint32(aI+(cC|base.I32_wrap_i64(F))<<2))
if aJ== -1{J=aG
goto j
}
aK=aJ
am:w=aK+aI
dv= *_i64(a,uint32(w)+16)
if dv!=F{goto u
}
cD= *_i32(a,uint32(w)+24)
if cD!=0{goto u
}
s=w
v:if s==0{goto an
}
cF=int32(*_u8(a,uint32(s)+8))
if cF==6{goto ao
}
ap:aN=0
Fn11510(m,l3,8548835,aN)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
c=aN
goto b
J:ce=int32(*_u8(a,uint32(l2)+8))
switch ce-2{case 0:goto aq
case 1:I=32
goto k
case 2:goto ar
default:}
au=int32(*_u8(a,uint32(l2)+8))
if au==10{goto as
}
aw=l2
ax=au
at:switch ax&255-2{case 0:goto au
case 1:goto av
case 2:goto aw
case 3:goto ax
case 4:goto ay
case 5:goto az
case 6:goto aA
case 7:goto aB
case 8,9,13,15:goto aC
case 10:goto aD
case 11:goto aE
case 12:goto aF
case 14:goto aG
case 16:goto aH
case 17:goto aI
default:ay=8793884
}
aJ:h=ay
d: *_i32(a,uint32(b)+64)=h
Fn13878(m,8756936,b- -64)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
c=0
goto b
K:bU=int32(*_u8(a,uint32(l2)+8))
switch bU-2{case 0,1:goto aK
case 2:goto w
default:case 4:goto aL
case 5:goto aM
}
aN:an=int32(*_u8(a,uint32(l2)+8))
if an==10{goto aO
}
ap=l2
aq=an
aP:switch aq&255-2{case 0:goto aQ
case 1:goto aR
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
case 16:goto a3
case 17:goto a4
default:ar=8793884
}
a5:g=ar
e: *_i32(a,uint32(b)+48)=g
Fn13878(m,8756867,b+48)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
c=l
goto b
H:bJ=int32(*_u8(a,uint32(l2)+8))
switch bJ-2{case 0,1:goto a6
case 2:goto a7
default:case 4:goto a8
}
a9:ab=int32(*_u8(a,uint32(l2)+8))
if ab==10{goto ba
}
ad=l2
ae=ab
bb:switch ae&255-2{case 0:goto bc
case 1:goto bd
case 2:goto be
case 3:goto bf
case 4:goto bg
case 5:goto bh
case 6:goto bi
case 7:goto bj
case 8,9,13,15:goto bk
case 10:goto bl
case 11:goto bm
case 12:goto bn
case 14:goto bo
case 16:goto bp
case 17:goto bq
default:af=8793884
}
br:f=af
f: *_i32(a,uint32(b)+32)=f
Fn13878(m,8756867,b+32)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
c=l
goto b
G:by=int32(*_u8(a,uint32(l2)+8))
switch by-2{case 0,1:goto bs
case 2:goto bt
default:case 4:goto bu
}
bv:W=int32(*_u8(a,uint32(l2)+8))
if W==10{goto bw
}
Y=l2
Z=W
bx:switch Z&255-2{case 0:goto by
case 1:goto bz
case 2:goto bA
case 3:goto bB
case 4:goto bC
case 5:goto bD
case 6:goto bE
case 7:goto bF
case 8,9,13,15:goto bG
case 10:goto bH
case 11:goto bI
case 12:goto bJ
case 14:goto bK
case 16:goto bL
case 17:goto bM
default:aa=8793884
}
bN:e=aa
g: *_i32(a,uint32(b)+16)=e
Fn13878(m,8756867,b+16)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
c=l
goto b
l:if uint64(A)<=2{goto bO
}
Fn11511(m,l3,8540032,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
c=l
goto b
bP:dk= *_i64(a,uint32(b)+104)
A=dk
goto l
N:bp= *_i32(a,uint32(l2))
bq=Fn13703(m,bp,b+104,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq==4{goto bP
}
goto O
L:bh=Fn13641(m,l2,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i64(a,uint32(b)+104)=bh
A=bh
goto l
M:bg= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+104)=bg
A=bg
goto l
a:return 0
ae:V=8787396
goto ag
S:d=8879606
goto c
R:d=8905609
goto c
Z:base.Wasm_trap_unreachable()
for{}
af:d=8524527
goto c
ad:d=9023364
goto c
ac:d=9017202
goto c
W:d=8423666
goto c
ab:d=8952703
goto c
aa:d=8952984
goto c
Y:d=8987399
goto c
V:d=8850815
goto c
U:d=8524692
goto c
T:d=8482294
goto c
X:bt= *_i32(a,uint32(T))
bu= *_i32(a,uint32(bt)+16)
bv= *_i32(a,uint32(bu)+4)
d=bv+20
goto c
P:S= *_i32(a,uint32(l2))
bs=int32(*_u8(a,uint32(S)+16))
T=S+8
U=bs
goto Q
bO: *_u8(a,uint32(l0)+18)=uint8(A)
c=1
goto b
m:if uint64(B)<=2{goto bQ
}
Fn11511(m,l3,8539847,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
c=l
goto b
bR:dl= *_i64(a,uint32(b)+104)
B=dl
goto m
bu:bA= *_i32(a,uint32(l2))
bB=Fn13703(m,bA,b+104,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB==4{goto bR
}
goto bv
bs:bj=Fn13641(m,l2,0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*_i64(a,uint32(b)+104)=bj
B=bj
goto m
bt:bi= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+104)=bi
B=bi
goto m
bL:aa=8787396
goto bN
bz:e=8879606
goto g
by:e=8905609
goto g
bG:base.Wasm_trap_unreachable()
for{}
bM:e=8524527
goto g
bK:e=9023364
goto g
bJ:e=9017202
goto g
bD:e=8423666
goto g
bI:e=8952703
goto g
bH:e=8952984
goto g
bF:e=8987399
goto g
bC:e=8850815
goto g
bB:e=8524692
goto g
bA:e=8482294
goto g
bE:bE= *_i32(a,uint32(Y))
bF= *_i32(a,uint32(bE)+16)
bG= *_i32(a,uint32(bF)+4)
e=bG+20
goto g
bw:X= *_i32(a,uint32(l2))
bD=int32(*_u8(a,uint32(X)+16))
Y=X+8
Z=bD
goto bx
bQ: *_u8(a,uint32(l0)+21)=uint8(B)
c=1
goto b
n:if uint64(C)<=2{goto bS
}
Fn11511(m,l3,8539647,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
c=l
goto b
bT:dm= *_i64(a,uint32(b)+104)
C=dm
goto n
a8:bL= *_i32(a,uint32(l2))
bM=Fn13703(m,bL,b+104,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM==4{goto bT
}
goto a9
a6:bl=Fn13641(m,l2,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
*_i64(a,uint32(b)+104)=bl
C=bl
goto n
a7:bk= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+104)=bk
C=bk
goto n
bp:af=8787396
goto br
bd:f=8879606
goto f
bc:f=8905609
goto f
bk:base.Wasm_trap_unreachable()
for{}
bq:f=8524527
goto f
bo:f=9023364
goto f
bn:f=9017202
goto f
bh:f=8423666
goto f
bm:f=8952703
goto f
bl:f=8952984
goto f
bj:f=8987399
goto f
bg:f=8850815
goto f
bf:f=8524692
goto f
be:f=8482294
goto f
bi:bP= *_i32(a,uint32(ad))
bQ= *_i32(a,uint32(bP)+16)
bR= *_i32(a,uint32(bQ)+4)
f=bR+20
goto f
ba:ac= *_i32(a,uint32(l2))
bO=int32(*_u8(a,uint32(ac)+16))
ad=ac+8
ae=bO
goto bb
bS: *_u8(a,uint32(l0)+19)=uint8(C)
c=1
goto b
x:if Q==0{goto bU
}
*_u16(a,uint32(l0)+38)=uint16(Q)
c=1
goto b
o: *_i64(a,uint32(b)+104)=E
Q=E
goto x
bV:dt=Fn13641(m,l2,0)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
E=dt
goto o
aL:b4= *_i32(a,uint32(l2))
b5=Fn13703(m,b4,b+104,0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5!=4{goto aN
}
ds= *_i64(a,uint32(b)+104)
Q=ds
goto x
aK:dr=Fn13641(m,l2,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
E=dr
goto o
w:dq= *_i64(a,uint32(l2))
E=dq
goto o
aM:p= *_i32(a,uint32(l2))
D=0
ag=0
bV=int32(*_u8(a,uint32(p)+8))
if bV&4!=0{goto bW
}
ai= *_i32(a,uint32(p)+16)
bY= *_i32(a,uint32(p)+12)
aj= *_i32(a,uint32(ai+(bY|base.I32_wrap_i64(D))<<2))
if aj== -1{H=ag
goto p
}
ak=aj
bX:v=ak+ai
do= *_i64(a,uint32(v)+16)
if do!=D{goto y
}
bZ= *_i32(a,uint32(v)+24)
if bZ!=0{goto y
}
q=v
z:if q==0{goto q
}
b0=int32(*_u8(a,uint32(q)+8))
if b0!=4{goto q
}
dp= *_i64(a,uint32(q))
if dp&-2!=8{goto q
}
am=0
Fn11511(m,l3,8971235,am)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
c=am
goto b
q:b2=int32(*_u8(a,uint32(l2)+8))
if b2!=4{goto bV
}
goto w
p:q=H
goto z
bW:dn=int64(*_u32(a,uint32(p)+20))
if uint64(D)<uint64(dn){goto bY
}
bZ:q=0
goto z
bY:bW= *_i32(a,uint32(p)+16)
ah=bW+base.I32_wrap_i64(D)<<4
bX=int32(*_u8(a,uint32(ah)+8))
if bX!=0{H=ah
goto p
}
goto bZ
b0:H=ag
goto p
y:al= *_i32(a,uint32(v)+12)
if al!= -1{ak=al
goto bX
}
goto b0
a3:ar=8787396
goto a5
aR:g=8879606
goto e
aQ:g=8905609
goto e
aY:base.Wasm_trap_unreachable()
for{}
a4:g=8524527
goto e
a2:g=9023364
goto e
a1:g=9017202
goto e
aV:g=8423666
goto e
a0:g=8952703
goto e
aZ:g=8952984
goto e
aX:g=8987399
goto e
aU:g=8850815
goto e
aT:g=8524692
goto e
aS:g=8482294
goto e
aW:b8= *_i32(a,uint32(ap))
b9= *_i32(a,uint32(b8)+16)
ca= *_i32(a,uint32(b9)+4)
g=ca+20
goto e
aO:ao= *_i32(a,uint32(l2))
b7=int32(*_u8(a,uint32(ao)+16))
ap=ao+8
aq=b7
goto aP
bU:as=0
Fn11511(m,l3,8539711,as)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
c=as
goto b
k:cm=int32(*_u8(a,uint32(l0)+16))
cn=cm&223|I
*_u8(a,uint32(l0)+16)=uint8(cn)
az=1
co= *_i32(a,uint32(l0))
aA= *_i32(a,uint32(co)+28)
if aA==0{c=az
goto b
}
cp=m.T0[aA].(func(*base.Module,int32,int64,int32)int32)(m,l0,17,l2)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
c=az
goto b
aq:I=0
goto k
ar:cf=Fn13668(m,l2)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf!=0{goto b1
}
at=0
b2:I=at
goto k
b1:at=32
goto b2
aH:ay=8787396
goto aJ
av:h=8879606
goto d
au:h=8905609
goto d
aC:base.Wasm_trap_unreachable()
for{}
aI:h=8524527
goto d
aG:h=9023364
goto d
aF:h=9017202
goto d
az:h=8423666
goto d
aE:h=8952703
goto d
aD:h=8952984
goto d
aB:h=8987399
goto d
ay:h=8850815
goto d
ax:h=8524692
goto d
aw:h=8482294
goto d
aA:ci= *_i32(a,uint32(aw))
cj= *_i32(a,uint32(ci)+16)
ck= *_i32(a,uint32(cj)+4)
h=ck+20
goto d
as:av= *_i32(a,uint32(l2))
ch=int32(*_u8(a,uint32(av)+16))
aw=av+8
ax=ch
goto at
aj:Fn5342(m,l0,0,9431854,8598170)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
c=l
goto b
ak:aB=int32(*_u8(a,uint32(l2)+8))
if aB==10{goto b3
}
aD=l2
aE=aB
b4:switch aE&255-2{case 0:goto b5
case 1:goto b6
case 2:goto b7
case 3:goto b8
case 4:goto b9
case 5:goto ca
case 6:goto cb
case 7:goto cc
case 8,9,13,15:goto cd
case 10:goto ce
case 11:goto cf
case 12:goto cg
case 14:goto ch
case 16:goto ci
case 17:goto cj
default:aF=8793884
}
ck:i=aF
h: *_i32(a,uint32(b)+96)=i
Fn11510(m,l3,8751797,b+96)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
c=l
goto b
ci:aF=8787396
goto ck
b6:i=8879606
goto h
b5:i=8905609
goto h
cd:base.Wasm_trap_unreachable()
for{}
cj:i=8524527
goto h
ch:i=9023364
goto h
cg:i=9017202
goto h
ca:i=8423666
goto h
cf:i=8952703
goto h
ce:i=8952984
goto h
cc:i=8987399
goto h
b9:i=8850815
goto h
b8:i=8524692
goto h
b7:i=8482294
goto h
cb:cv= *_i32(a,uint32(aD))
cw= *_i32(a,uint32(cv)+16)
cx= *_i32(a,uint32(cw)+4)
i=cx+20
goto h
b3:aC= *_i32(a,uint32(l2))
cu=int32(*_u8(a,uint32(aC)+16))
aD=aC+8
aE=cu
goto b4
j:s=J
goto v
al:du=int64(*_u32(a,uint32(r)+20))
if uint64(F)<uint64(du){goto cl
}
cm:s=0
goto v
cl:cA= *_i32(a,uint32(r)+16)
aH=cA+base.I32_wrap_i64(F)<<4
cB=int32(*_u8(a,uint32(aH)+8))
if cB!=0{J=aH
goto j
}
goto cm
cn:J=aG
goto j
u:aL= *_i32(a,uint32(w)+12)
if aL!= -1{aK=aL
goto am
}
goto cn
an:aM=0
Fn11511(m,l3,9517660,aM)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
c=aM
goto b
co:o= *(*int32)(unsafe.Add(a,_consts[9]))
if n==o{goto A
}
cJ=int32(*_u8(a,uint32(o)+16))
if cJ&1!=0{goto cp
}
aR=n
cq:x= *_i32(a,uint32(aR)+8)
aS=base.B2i32(x==o)
if x==o{y=aS
goto r
}
if x!=0{aR=x
goto cq
}
y=aS
r:aT=y
cr:if aT!=0{goto A
}
aU=0
Fn11510(m,l3,8491460,aU)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
c=aU
goto b
ao:cG= *_i32(a,uint32(s))
n=Fn12028(m,cG)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if n!=0{goto co
}
goto ap
A:aV= *_i32(a,uint32(n)+228)
if aV==0{goto B
}
cM=int32(*_u8(a,uint32(aV)+4))
if cM&6!=0{goto B
}
aW=0
Fn11510(m,l3,8639162,aW)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
c=aW
goto b
cp:aO= *_i32(a,uint32(n)+312)
if aO==0{goto cs
}
cK= *_i32(a,uint32(n)+328)
K=cK
L=aO-1
ct:aP= *_i32(a,uint32(K))
aQ=base.B2i32(aP==o)
if aP==o{y=aQ
goto r
}
if L!=0{K=K+4
L=L-1
goto ct
}
y=aQ
goto r
cs:aT=0
goto cr
B:t= *_i32(a,uint32(l2))
G=1
aX=0
cO=int32(*_u8(a,uint32(t)+8))
if cO&4!=0{goto cu
}
aZ= *_i32(a,uint32(t)+16)
cR= *_i32(a,uint32(t)+12)
a0= *_i32(a,uint32(aZ+(cR|base.I32_wrap_i64(G))<<2))
if a0== -1{N=aX
goto s
}
a1=a0
cv:z=a1+aZ
dx= *_i64(a,uint32(z)+16)
if dx!=G{goto C
}
cS= *_i32(a,uint32(z)+24)
if cS!=0{goto C
}
k=z
D:if k==0{goto E
}
cT=int32(*_u8(a,uint32(k)+8))
if cT==7{goto E
}
a3=int32(*_u8(a,uint32(k)+8))
if a3==10{goto cw
}
a5=k
a6=a3
cx:switch a6&255-2{case 0:goto cy
case 1:goto cz
case 2:goto cA
case 3:goto cB
case 4:goto cC
case 5:goto cD
case 6:goto cE
case 7:goto cF
case 8,9,13,15:goto cG
case 10:goto cH
case 11:goto cI
case 12:goto cJ
case 14:goto cK
case 16:goto cL
case 17:goto cM
default:a7=8793884
}
cN:j=a7
i: *_i32(a,uint32(b)+80)=j
Fn11510(m,l3,8751537,b+80)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
c=0
goto b
E: *_i32(a,uint32(l0)+64)=n
cZ=int32(*_u8(a,uint32(l0)+80))
if cZ!=0{goto cO
}
cP:O=1
if k==0{c=O
goto b
}
P= *_i32(a,uint32(k))
c1= *_i32(a,uint32(k)+4)
a8= *_i32(a,uint32(k)+8)
*_i32(a,uint32(l0)+80)=a8
*_i32(a,uint32(l0)+76)=c1
*_i32(a,uint32(l0)+72)=P
if a8&65280==0{c=O
goto b
}
c2= *_i32(a,uint32(P))
*_i32(a,uint32(P))=c2+1
c=O
goto b
s:k=N
goto D
cu:dw=int64(*_u32(a,uint32(t)+20))
if uint64(G)<uint64(dw){goto cQ
}
cR:k=0
goto D
cQ:cP= *_i32(a,uint32(t)+16)
aY=cP+base.I32_wrap_i64(G)<<4
cQ=int32(*_u8(a,uint32(aY)+8))
if cQ!=0{N=aY
goto s
}
goto cR
cS:N=aX
goto s
C:a2= *_i32(a,uint32(z)+12)
if a2!= -1{a1=a2
goto cv
}
goto cS
cL:a7=8787396
goto cN
cz:j=8879606
goto i
cy:j=8905609
goto i
cG:base.Wasm_trap_unreachable()
for{}
cM:j=8524527
goto i
cK:j=9023364
goto i
cJ:j=9017202
goto i
cD:j=8423666
goto i
cI:j=8952703
goto i
cH:j=8952984
goto i
cF:j=8987399
goto i
cC:j=8850815
goto i
cB:j=8524692
goto i
cA:j=8482294
goto i
cE:cV= *_i32(a,uint32(a5))
cW= *_i32(a,uint32(cV)+16)
cX= *_i32(a,uint32(cW)+4)
j=cX+20
goto i
cw:a4= *_i32(a,uint32(k))
cU=int32(*_u8(a,uint32(a4)+16))
a5=a4+8
a6=cU
goto cx
cO:Fn13803(m,l0+72)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
*_i32(a,uint32(l0)+80)=0
goto cP
cT:di=Fn37990(m,l0+32,9432357)
a=m.M
if di==0{goto cU
}
be=0
Fn5343(m,l0,be)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
c=be
goto b
ah:c4=int32(*(*uint16)(unsafe.Add(a,_consts[10])))
*_u16(a,uint32(l0)+36)=uint16(c4)
c5= *(*int32)(unsafe.Add(a,_consts[11]))
*_i32(a,uint32(l0)+32)=c5
c6= *_i32(a,uint32(l0)+88)
if c6!=0{goto cV
}
bc=a9
cW:dc= *_i32(a,uint32(bc)+28)
dd=m.T0[dc].(func(*base.Module,int32,int64,int32)int32)(m,l0,l1,l2)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if dd!=0{goto cX
}
df= *_i32(a,uint32(l0))
dg= *_i32(a,uint32(df)+28)
if dg!=0{goto cT
}
goto ai
cV:ba=0
*_i32(a,uint32(l0)+88)=ba
u= *_i32(a,uint32(l0)+92)
c7= *_i32(a,uint32(u))
bb=c7-1
*_i32(a,uint32(u))=bb
if bb==ba{goto cY
}
c9= *_i32(a,uint32(u)+4)
if c9&-1008!=0{goto F
}
Fn13207(m,u)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
F: *_i32(a,uint32(l0)+92)=0
db= *_i32(a,uint32(l0))
bc=db
goto cW
cY:Fn13596(m,u)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto F
cX:c=1
goto b
cU:c=0
goto b
}
func Fn5472(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,aM,aN,s,c,x,aO,I,aP,aQ,X,Y,aR,Z,y,z int32
var aS,aT,aU,aV,aW,aa,ab,J,aX,aY,ac,ad,aZ,K,t,u int32
var L,a0,a1,ae,af,a2,N,A,B,O,P,ag,Q,ah,a3,n int32
var o,p,q,a4,ai,aj,g,h,i,j,k,ak,b,a5,a6,a7 int32
var a8,a9,ba,bb,al,v,bc,am,bd,be,bf,an,bg,ao,ap,bh int32
var bi,bj,aq,ar,bk,bl,e,bm,as,bn,at,bo,bp,au,bq,w int32
var br,bs,l,bt,bu,bv,av,bw,bx,aw,by,C,bz,ax,bA,bB int32
var ay,D,bC,bD,bE,bF,R,bG,bH,bI,az,aA,bJ,d,bK,bL int32
var aB,aC,bM,bN,bO,aD,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY int32
var bZ,b0,S,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd int32
var ce,cf,cg,aE,ch,T,ci,cj,ck,aF,r,cl,aG,E,aH,F int32
var cm,U,cn,V,co,cp,aI,cq,aJ,aK,cr,cs,G,aL,H,ct int32
var W,cu,cv,cw,cx int32
_,_=bh,bk
f=0
aM=m.G0
aN=m.G4
if aM-aN<65536{goto r
}
s=m.G0
c=s+ -64
m.G0=c
x= *_i32(a,uint32(l0)+28)
if uint32(x-6)<=4294967291{goto s
}
I=l0+48
aP=int32(*_u8(a,uint32(l0)+56))
if aP==6{goto t
}
X=1
Y=Fn11520(m,I,X)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if Y!=0{Z=Y
goto f
}
n=I
o=X
p=4
q=9
d:Fn11503(m,q,o,0,p,n)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
b:m.G0=c- -64
return
r:base.Wasm_trap_unreachable()
for{}
c:ak= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(ak-8))
a5= *_i32(a,uint32(b)+60)
if a5==0{goto u
}
a9=int32(*(*uint16)(unsafe.Add(a,_consts[10])))
*_u16(a,uint32(b)+36)=uint16(a9)
ba= *(*int32)(unsafe.Add(a,_consts[11]))
*_i32(a,uint32(b)+32)=ba
bb= *_i32(a,uint32(b)+88)
if bb!=0{goto v
}
w:an=Z+20
if g!=0{goto x
}
if k!=0{goto y
}
aq=9
z: *_i32(a,uint32(c)+20)=aq
*_i32(a,uint32(c)+16)=an
if i!=0{goto A
}
ar=9242758
B: *_i32(a,uint32(c)+24)=ar
bk=Fn13850(m,s+-4,0,9563071,s+-48)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
C:e= *_i32(a,uint32(b)+4)
bm= *_i32(a,uint32(e))
as=Fn36648(m,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if as!=0{goto D
}
E:w=b+32
br= *_i32(a,uint32(e))
bs= *_i32(a,uint32(c)+60)
l=Fn36649(m,br,bs)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(c)+60)
Fn11415(m,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
av=0
*_i32(a,uint32(c)+60)=av
if l==av{goto F
}
if l==0{goto G
}
bx= *_i32(a,uint32(l)+28)
aw=bx
H:if aw!=4{goto g
}
Fn36628(m,l)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
C= *_i32(a,uint32(l0)+64)
bz=int32(*_u8(a,uint32(l0)+72))
if bz==7{goto I
}
aA= *_i32(a,uint32(C)+16)
bJ= *_i32(a,uint32(aA)+296)
d=m.T0[bJ].(func(*base.Module,int32,int32,int32)int32)(m,aA,z,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if d==0{goto b
}
bL= *(*int32)(unsafe.Add(a,_consts[12]))
if bL!=0{goto b
}
aB= *_i32(a,uint32(d)+64)
aC= *_i32(a,uint32(aB)+20)
if aC!=0{goto J
}
aD=aB
K:bP= *_i32(a,uint32(aD)+4)
bQ=m.T0[bP].(func(*base.Module,int32)int32)(m,d)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ!=0{goto e
}
bS= *(*int32)(unsafe.Add(a,_consts[12]))
if bS!=0{goto e
}
L:bT= *_i32(a,uint32(d)+64)
bU= *_i32(a,uint32(bT)+8)
bV=m.T0[bU].(func(*base.Module,int32)int32)(m,d)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX=Fn5488(m,e,bV)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX==0{goto M
}
b4= *_i32(a,uint32(d)+64)
b5= *_i32(a,uint32(b4)+16)
m.T0[b5].(func(*base.Module,int32))(m,d)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7= *_i32(a,uint32(d)+64)
b8= *_i32(a,uint32(b7)+4)
b9=m.T0[b8].(func(*base.Module,int32)int32)(m,d)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9!=0{goto e
}
cb= *(*int32)(unsafe.Add(a,_consts[12]))
if cb==0{goto L
}
e:Fn13460(m,d)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
h:cd= *_i32(a,uint32(e))
ce=Fn36651(m,cd,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce==1{goto N
}
T=0
Fn5482(m,b,T,7,T,T,9124182,811)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj=Fn37990(m,w,9432357)
a=m.M
if cj!=0{goto O
}
P: *_i32(a,uint32(l1)+8)=2
goto b
i:g=aj+20
h=A
i=B
j=t
k=u
goto c
Q:ai= *_i32(a,uint32(P))
if ai==0{g=O
h=A
i=B
j=t
k=u
goto c
}
aj=ai
goto i
s:Fn11502(m,2,5)
a=m.M
aO=m.ExcPending
if aO==0{n=0
o=f
p=f
q=1
goto d
}
a:return
f:y=9
z=l0- -64
aS=int32(*_u8(a,uint32(z)+8))
switch aS-7{case 0:aa=1
goto R
case 1:goto S
default:}
aa=0
R:ab=aa
T:if ab==0{goto U
}
if x==2{goto V
}
J=l0+80
aX=int32(*_u8(a,uint32(l0)+88))
if aX==6{goto W
}
ac=3
ad=Fn11520(m,J,ac)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if ad!=0{K=ad
goto j
}
n=J
o=ac
p=4
q=y
goto d
t:aQ= *_i32(a,uint32(I))
Z=aQ
goto f
S:aT= *_i32(a,uint32(z))
aU= *_i32(a,uint32(aT)+16)
aV= *(*int32)(unsafe.Add(a,_consts[13]))
aW=Fn13699(m,aU,aV)
a=m.M
ab=aW
goto T
U:n=z
o=2
p=10
q=y
goto d
V:g=0
h=f
i=f
j=f
k=f
goto c
j:t=K+20
u= *_i32(a,uint32(K)+16)
if uint32(x)<4{goto X
}
L=l0+96
a0=int32(*_u8(a,uint32(l0)+104))
if a0==6{goto Y
}
ae=4
af=Fn11520(m,L,ae)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if af!=0{N=af
goto k
}
n=L
o=4
p=ae
q=y
goto d
W:aY= *_i32(a,uint32(J))
K=aY
goto j
X:g=0
h=f
i=f
j=t
k=u
goto c
k:A=N+20
B= *_i32(a,uint32(N)+16)
O=0
if x!=5{g=O
h=A
i=B
j=t
k=u
goto c
}
P=l0+112
ag=int32(*_u8(a,uint32(l0)+120))
if ag==6{goto Q
}
if ag==1{g=O
h=A
i=B
j=t
k=u
goto c
}
Q=5
ah=Fn11520(m,P,Q)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if ah!=0{aj=ah
goto i
}
n=P
o=Q
p=Q
q=y
goto d
Y:a1= *_i32(a,uint32(L))
N=a1
goto k
u:a6= *_i32(a,uint32(ak)+16)
a7= *_i32(a,uint32(a6)+4)
*_i32(a,uint32(c))=a7+20
Fn13876(m,0,9022203,c)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto b
v:al=0
*_i32(a,uint32(b)+88)=al
v= *_i32(a,uint32(b)+92)
bc= *_i32(a,uint32(v))
am=bc-1
*_i32(a,uint32(v))=am
if am==al{goto Z
}
be= *_i32(a,uint32(v)+4)
if be&-1008!=0{goto l
}
Fn13207(m,v)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
l: *_i32(a,uint32(b)+92)=0
goto w
Z:Fn13596(m,v)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto l
x:if k!=0{goto aa
}
ao=9
ab: *_i32(a,uint32(c)+40)=ao
*_i32(a,uint32(c)+36)=g
*_i32(a,uint32(c)+32)=an
if i!=0{goto ac
}
ap=9242758
ad: *_i32(a,uint32(c)+44)=ap
bh=Fn13850(m,s+-4,0,9563125,s+-32)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto C
aa:bg=int32(*_i8(a,uint32(j)))
ao=bg
goto ab
ac:ap=h
goto ad
y:bj=int32(*_i8(a,uint32(j)))
aq=bj
goto z
A:ar=h
goto B
D:at=as
ae:Fn36628(m,at)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(e))
au=Fn36648(m,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if au!=0{at=au
goto ae
}
goto E
g:G=0
if l==G{W=G
goto m
}
aL=l+132
af:H= *_i32(a,uint32(aL))
if H==0{W=G
goto m
}
ct=int32(*_i8(a,uint32(H)+4))
if 67!=ct{aL=H
goto af
}
W=H+5
m:Fn5482(m,b,G,7,W,0,9124182,827)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
Fn36628(m,l)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw=Fn37990(m,w,9432357)
a=m.M
if cw!=0{goto ag
}
n: *_i32(a,uint32(l1)+8)=2
goto b
F:bw= *_i32(a,uint32(e))
if bw!=0{}
goto g
G:aw=7
goto H
I:ax= *_i32(a,uint32(C)+20)
if ax==0{goto h
}
bA= *_i32(a,uint32(C)+8)
bB= *_i32(a,uint32(C)+16)
ay=ax
D=bB
ah:bC=int32(*_u8(a,uint32(D+8)))
if bC==0{goto o
}
bD=Fn5488(m,e,D)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD!=0{goto o
}
bF= *(*int32)(unsafe.Add(a,_consts[12]))
if bF!=0{goto b
}
R=0
Fn5482(m,b,R,7,R,R,9124182,777)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=Fn37990(m,w,9432357)
a=m.M
if bH!=0{goto ai
}
aj: *_i32(a,uint32(l1)+8)=2
goto b
o:az=ay-1
if az!=0{ay=az
D=D+(32-bA<<2&16)
goto ah
}
goto h
ai:Fn5343(m,b,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto aj
J:m.T0[aC].(func(*base.Module,int32))(m,d)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *(*int32)(unsafe.Add(a,_consts[12]))
if bN!=0{goto b
}
bO= *_i32(a,uint32(d)+64)
aD=bO
goto K
M:Fn13460(m,d)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *(*int32)(unsafe.Add(a,_consts[12]))
if b0!=0{goto b
}
S=0
Fn5482(m,b,S,7,S,S,9124182,802)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2=Fn37990(m,w,9432357)
a=m.M
if b2!=0{goto ak
}
al: *_i32(a,uint32(l1)+8)=2
goto b
ak:Fn5343(m,b,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto al
p:cr=Fn37990(m,w,9432357)
a=m.M
if cr!=0{goto am
}
an: *_i32(a,uint32(l1)+8)=aK
goto b
ao:aF=0
r=aE
ap:if r==0{goto aq
}
cl= *_i32(a,uint32(r)+28)
aG=cl
ar:if aG!=1{goto as
}
V=aF
at:Fn36628(m,r)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp= *_i32(a,uint32(e))
aI=Fn36648(m,cp)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if aI!=0{aF=V
r=aI
goto ap
}
if V!=0{goto au
}
aJ=3
av:aK=aJ
goto p
N:cg= *_i32(a,uint32(e))
aE=Fn36648(m,cg)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if aE!=0{goto ao
}
aK=3
goto p
O:Fn5343(m,b,0)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto P
aq:aG=7
goto ar
as:E=0
if r==E{U=E
goto q
}
aH=r+132
aw:F= *_i32(a,uint32(aH))
if F==0{U=E
goto q
}
cm=int32(*_i8(a,uint32(F)+4))
if 67!=cm{aH=F
goto aw
}
U=F+5
q:Fn5482(m,b,E,7,U,0,9124182,818)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
V=1
goto at
au:aJ=2
goto av
am:Fn5343(m,b,0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto an
ag:Fn5343(m,b,0)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto n
goto n
}
func Fn5510(m*base.Module,l0 int32)int32{a:=m.M
var aV,aW,aX,c,b,d,P,aY,aZ,a0,a1,a2,Q,a3,a4,w int32
var a5,a6,x,a7,a8,R,a9,ba,bb,S,bc,T,bd,be,bf,bg int32
var bh,bi,bj,bk,U,bl,y,V,bm,bn,W,bo,bp,bq,br,bs int32
var bt,bu,bv,bw,bx,X,z,Y,k,by,A,bz,Z,bA,aa,bB int32
var bC,ab,bD,ac,bE,B,bF,bG,C,ad,bH,ae,af,bI,bJ,bK int32
var bL,ag,D,ah,l,bM,h,bN,bO,bP,ai,bQ,bR,bS,n,aj int32
var bT,bU,ak,o,bV,al,bW,bX,bY,bZ,b0,b1,b2,am,b3,b4 int32
var b5,b6,b7,b8,b9,an,ao,ca,cb,cc,cd,ce,cf,p,ap,aq int32
var cg,ch,ar,ci,cj,ck,cl,cm,cn,as,co,cp,cq,cr,cs,f int32
var ct,cu,q,cv,cw,cx,e,at,cy,au,cz,cA,cB,cC,cD,av int32
var cE,cF,cG,cH,cI,cJ,aw,cK,E,cL,i,ax,r,cM,ay,az int32
var s,cN,F,cO,aA,cP,G,cQ,cR,cS,H,cT,cU,t,j,I int32
var aB,aC,aD,cV,aE,aF,aG,aH,J,aI,cW,aJ,cX,cY,cZ,c0 int32
var aK,K,aL,c1,c2,c3,c4,c5,c6,u,L,c7,N,c8,aM,v int32
var aN,c9,aO,da,db,aP,g int32
var aQ,aR,aS,aT,O,aU int64
_,_=bd,bp
aV=m.G0
aW=m.G4
if aV-aW<65536{goto p
}
aX=m.G0
c=aX-32
m.G0=c
b= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(b))
P= *_i32(a,uint32(l0)+64)
aY= *_i32(a,uint32(P))
aZ= *_i32(a,uint32(aY)+56)
a0=m.T0[aZ].(func(*base.Module,int32)int32)(m,P)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=int32(*_u8(a,uint32(b)+58))
if a2!=1{goto f
}
Q= *_i32(a,uint32(d)+64)
if Q==0{goto f
}
Fn5509(m,Q,2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(d)+64)=0
f:Fn5509(m,b,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(b)+40)=0
w= *_i32(a,uint32(b)+12)
if w!=0{goto q
}
Z= *_i32(a,uint32(b)+16)
if Z!=0{goto r
}
n= *_i32(a,uint32(d))
aj=int32(*_u8(a,uint32(b)+58))
bT=int32(*_u16(a,uint32(l0)+14))
if bT&12==4{goto s
}
b9= *_i32(a,uint32(l0)+84)
an=b9+20
ao=1
if aj&ao!=0{goto t
}
cc=Fn36649(m,n,an)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*_i32(a,uint32(b)+4)=cc
f=ao
d: *_i32(a,uint32(d)+64)=b
ct=int32(*_u8(a,uint32(b)+58))
if ct==0{goto u
}
if f==0{goto v
}
cx=1
*_u8(a,uint32(b)+59)=uint8(cx)
e= *_i32(a,uint32(d))
aQ= *_i64(a,uint32(b)+48)
if 0<aQ{goto w
}
if e==0{goto b
}
cD= *_i32(a,uint32(e)+260)
if cD!=1{goto b
}
av= *_i32(a,uint32(e)+320)
if av==0{goto b
}
cE= *_i32(a,uint32(av))
if 1<uint32(cE){goto b
}
cF= *_i32(a,uint32(e)+840)
if cF!=0{goto b
}
cG=int32(*_u8(a,uint32(e)+844))
if cG!=0{goto b
}
*_i32(a,uint32(e)+284)=1
cH=257
*_u16(a,uint32(e)+280)=uint16(cH)
b:cI= *_i32(a,uint32(b))
cJ= *_i32(a,uint32(cI))
aw=Fn36648(m,cJ)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
*_i32(a,uint32(b)+4)=aw
E=aw
x:if E==0{goto y
}
cL= *_i32(a,uint32(E)+28)
i=cL
z:if int32(1)<<(uint(i)%32)&4614!=0{goto A
}
ax=0
B:if ax==0{goto C
}
aA= *_i32(a,uint32(b)+4)
if aA==0{goto D
}
cP= *_i32(a,uint32(aA)+4)
G=cP
E: *_i32(a,uint32(l0)+32)=G
cQ= *_i32(a,uint32(b)+8)
if cQ==0{goto F
}
G:H= *_i32(a,uint32(b)+4)
if i==1{goto H
}
if H==0{goto I
}
c0= *_i32(a,uint32(H))
aK=c0
J: *_i64(a,uint32(l0)+72)=base.I64_extend_i32_s(aK)
K:K=1
if a0==0{g=K
goto e
}
aL= *_i32(a,uint32(l0)+64)
c1= *_i32(a,uint32(aL))
c2= *_i32(a,uint32(c1)+56)
c3=m.T0[c2].(func(*base.Module,int32)int32)(m,aL)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if c3!=0{g=K
goto e
}
c5= *_i32(a,uint32(l0)+64)
c6= *_i32(a,uint32(c5)+4)
u= *_i32(a,uint32(c6)+36)
if u==0{goto g
}
L= *_i32(a,uint32(u)+20)
if L==0{goto g
}
c7= *_i32(a,uint32(u)+8)
N=c7<<2&16
c8= *_i32(a,uint32(u)+16)
aM=32
v=c8+((aM-N)*L+N)-aM
aN=L
L:c9=int32(*_u8(a,uint32(v+8)))
if c9==0{goto h
}
aO= *_i32(a,uint32(v))
da= *_i32(a,uint32(aO)+16)
if da<0{goto h
}
Fn13501(m,aO)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
h:aP=aN-1
if aP!=0{v=v+(N| -32)
aN=aP
goto L
}
g:g=K
e:m.G0=c+32
return g
p:base.Wasm_trap_unreachable()
for{}
a:return 0
q: *_i32(a,uint32(c)+28)=0
a5=int32(*_u8(a,uint32(b)+57))
if a5==1{goto M
}
S=w
N:bc= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(c)+16)=S
*_i32(a,uint32(c)+20)=bc+20
T=0
bd=Fn13850(m,c+28,T,8620216,c+16)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(d))
bg= *_i32(a,uint32(c)+28)
bh=Fn36649(m,bf,bg)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(b)+4)=bh
bj= *_i32(a,uint32(c)+28)
Fn11415(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
U= *_i32(a,uint32(b)+4)
if U==0{goto O
}
bl= *_i32(a,uint32(U)+28)
y=bl
P:V=1
if uint32(y-V)<=uint32(V){goto Q
}
bx= *_i32(a,uint32(l0)+64)
X= *_i32(a,uint32(b)+4)
z=0
if X==z{A=z
goto i
}
Y=X+132
R:k= *_i32(a,uint32(Y))
if k==0{A=z
goto i
}
by=int32(*_i8(a,uint32(k)+4))
if 67!=by{Y=k
goto R
}
A=k+5
i:Fn5482(m,bx,l0,y,A,0,9121528,316)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
g=T
goto e
M:a6= *_i32(a,uint32(d))
x=Fn36657(m,a6,w)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if x==0{goto S
}
a8= *_i32(a,uint32(x)+28)
R=a8
T:if R==1{goto U
}
V:Fn36628(m,x)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(b)+12)
S=bb
goto N
S:R=7
goto T
U:a9=0
*_u8(a,uint32(b)+57)=uint8(a9)
goto V
O:y=7
goto P
Q:bm= *_i32(a,uint32(b)+4)
Fn36628(m,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
W=1
*_u8(a,uint32(b)+57)=uint8(W)
bo= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c))=bo
bp=Fn13850(m,c+28,0,8620342,c)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(d))
bs= *_i32(a,uint32(c)+28)
bt=Fn36649(m,br,bs)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(b)+4)=bt
bv= *_i32(a,uint32(c)+28)
Fn11415(m,bv)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
f=W
goto d
j:p= *_i32(a,uint32(l0)+16)
ap= *_i32(a,uint32(b)+16)
aq= *_i32(a,uint32(d))
cg=int32(*_u8(a,uint32(b)+58))
if cg==1{goto W
}
if p!=0{goto X
}
as=0
Y:co= *_i32(a,uint32(b)+24)
cp= *_i32(a,uint32(b)+28)
cq= *_i32(a,uint32(b)+32)
cr=Fn36654(m,aq,ap,as,co,cp,cq)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
*_i32(a,uint32(b)+4)=cr
f=1
goto d
k:ce= *_i32(a,uint32(l0)+64)
Fn5482(m,ce,l0,C,h,0,9121528,372)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
g=0
goto e
r:bA=int32(*_u8(a,uint32(b)+56))
if bA!=0{goto j
}
aa=Z
Z:bB= *_i32(a,uint32(d))
bC= *_i32(a,uint32(b)+20)
ab= *_i32(a,uint32(l0)+16)
if ab!=0{goto aa
}
ac=0
ab:bE= *_i32(a,uint32(b)+36)
B=Fn36653(m,bB,aa,bC+20,ac,bE)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*_i32(a,uint32(b)+4)=B
if B==0{goto ac
}
bG= *_i32(a,uint32(B)+28)
C=bG
ad:ad=1
if uint32(C-ad)<=uint32(ad){goto ae
}
ag= *_i32(a,uint32(b)+4)
D=0
if ag==D{h=D
goto l
}
ah=ag+132
af:l= *_i32(a,uint32(ah))
if l==0{h=D
goto l
}
bM=int32(*_i8(a,uint32(l)+4))
if 67!=bM{ah=l
goto af
}
h=l+5
l:if h==0{goto k
}
bN=Fn37990(m,h,9388048)
a=m.M
if bN!=0{goto k
}
bO= *_i32(a,uint32(d))
bP= *_i32(a,uint32(b)+16)
ai=Fn36656(m,bO,bP)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if ai!=0{goto ag
}
ah:bS= *_i32(a,uint32(b)+16)
aa=bS
goto Z
aa:bD= *_i32(a,uint32(ab)+24)
ac=bD
goto ab
ac:C=7
goto ad
ae:bH=1
*_u8(a,uint32(b)+56)=uint8(bH)
ae= *_i32(a,uint32(d)+40)
if ae!=0{goto ai
}
aj:bK= *_i32(a,uint32(b)+4)
Fn36628(m,bK)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
*_i32(a,uint32(b)+4)=0
goto j
ai:af= *_i32(a,uint32(b)+16)
bI=Fn37997(m,af)
a=m.M
Fn13299(m,ae,af,bI)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto aj
ag:Fn36628(m,ai)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto ah
s:bU= *_i32(a,uint32(b)+20)
ak=bU+20
o= *_i32(a,uint32(l0)+16)
if aj&1!=0{goto ak
}
if o!=0{goto al
}
am=0
am:b3= *_i32(a,uint32(b)+36)
b4= *_i32(a,uint32(b)+24)
b5= *_i32(a,uint32(b)+28)
b6= *_i32(a,uint32(b)+32)
b7=Fn36652(m,n,ak,am,b3,b4,b5,b6)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(b)+4)=b7
f=1
goto d
ak:if o!=0{goto an
}
al=0
ao:bW= *_i32(a,uint32(b)+36)
bX= *_i32(a,uint32(b)+24)
bY= *_i32(a,uint32(b)+28)
bZ= *_i32(a,uint32(b)+32)
b0=Fn36640(m,n,ak,al,bW,bX,bY,bZ)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
f=b0
goto d
an:bV= *_i32(a,uint32(o)+24)
al=bV
goto ao
al:b2= *_i32(a,uint32(o)+24)
am=b2
goto am
t:ca=Fn36635(m,n,an)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
f=ca
goto d
W:if p!=0{goto ap
}
ar=0
aq:ci= *_i32(a,uint32(b)+24)
cj= *_i32(a,uint32(b)+28)
ck= *_i32(a,uint32(b)+32)
cl=Fn36644(m,aq,ap,ar,ci,cj,ck)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
f=cl
goto d
ap:ch= *_i32(a,uint32(p)+24)
ar=ch
goto aq
X:cn= *_i32(a,uint32(p)+24)
as=cn
goto Y
u:cu= *_i32(a,uint32(b)+4)
E=cu
goto x
v:q=0
cv= *_i32(a,uint32(l0)+64)
Fn5482(m,cv,l0,q,q,q,9121528,429)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
*_i32(a,uint32(d)+64)=0
g=q
goto e
w:at=base.I32_wrap_i64(aQ)
if e==0{goto c
}
if at<=0{goto c
}
cy= *_i32(a,uint32(e)+260)
if cy!=1{goto c
}
au= *_i32(a,uint32(e)+320)
if au==0{goto c
}
cz= *_i32(a,uint32(au))
if 1<uint32(cz){goto c
}
cA= *_i32(a,uint32(e)+840)
if cA!=0{goto c
}
cB=int32(*_u8(a,uint32(e)+844))
if cB!=0{goto c
}
*_i32(a,uint32(e)+284)=at
cC=1
*_u16(a,uint32(e)+280)=uint16(cC)
c:goto b
y:i=7
goto z
A:ax=base.B2i32(uint32(i)<=12)
goto B
C:r=0
cM= *_i32(a,uint32(l0)+64)
ay= *_i32(a,uint32(b)+4)
if ay==r{F=r
goto m
}
az=ay+132
ar:s= *_i32(a,uint32(az))
if s==0{F=r
goto m
}
cN=int32(*_i8(a,uint32(s)+4))
if 67!=cN{az=s
goto ar
}
F=s+5
m:Fn5482(m,cM,l0,i,F,0,9121528,452)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
g=r
goto e
D:G=0
goto E
F:cR=Fn11470(m,G,4)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
*_i32(a,uint32(b)+8)=cR
goto G
H:cT=Fn36672(m,H)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
aR=0
t=cT
n:j=t+1
I=int32(*_i8(a,uint32(t)))
aB=I&255
if aB==32{t=j
goto n
}
if 4294967290<uint32(I-14){t=j
goto n
}
aC=1
switch aB-43{case 0:aD=aC
goto o
default:case 2:goto as
}
aE=j-1
aF=I
aG=aC
at:aH=aF-48
if uint32(aH)<=9{goto au
}
O=aR
av:if aG!=0{goto aw
}
aU=O
ax: *_i64(a,uint32(l0)+72)=aU
cX= *_i32(a,uint32(b)+4)
cY=Fn36671(m,cX)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
*_i32(a,uint32(d)+24)=cY
goto K
o:cV=int32(*_i8(a,uint32(j)))
aE=j
aF=cV
aG=aD
goto at
as:aD=0
goto o
au:J=aE+1
aI=aH
aS=aR
ay:aT=aS*10-base.I64_extend_i32_u(aI)
cW=int32(*_i8(a,uint32(J)))
aJ=cW-48
if uint32(aJ)<10{J=J+1
aI=aJ
aS=aT
goto ay
}
O=aT
goto av
aw:aU=0-O
goto ax
I:aK=0
goto J
}
func Fn5565(m*base.Module,l0 int32)int32{a:=m.M
var n,e,d,aq,ar,as,I,k,at,J,K,au,L,av,a2,aw int32
var N,a3,o,O,p,a4,P,l,ax,Q,ay,az,R,q,a5,S int32
var T,U,V,W,r,aA,g,aB,s,aC,aD,aE,t,a6,X,Y int32
var Z,aa,u,aF,h,aG,v,aH,aI,aJ,w,a7,ab,aK,ac,ad int32
var ae,af,x,aL,i,aM,y,aN,aO,aP,z,a8,ag,aQ,ah,ai int32
var aj,ak,A,aR,j,aS,B,aT,aU,aV,C,a9,ba,aW,al,D int32
var bb,am,bc,aX,an,aY,ao,E,bd,aZ,F,be,ap,G,H,a0 int32
var f,b,c,a1 int32
n=0
e= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+8)=e
d= *_i32(a,uint32(l0)+12)
aq=d-e
if aq<=1{goto g
}
h:ar=int32(*_u8(a,uint32(e)))
switch ar-34{case 0:goto i
case 1,2,3,4,6,7,8,9,10,12,14,15,16,17,18,19,20,21,22,23,25,26,27,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,58,59,60,61:goto j
case 5:goto k
case 11:goto l
case 13:goto m
case 24:goto n
case 29:goto o
case 57:goto p
case 62:goto q
default:}
if ar==0{goto c
}
j:as=6
I=e+1
if uint32(d)<=uint32(I){b=I
c=as
goto a
}
k=I
r:at=int32(*_u8(a,uint32(k)))
switch at-34{case 0,5,11,13,24,29,57,62:f=k
goto b
case 1,2,3,4,6,7,8,9,10,12,14,15,16,17,18,19,20,21,22,23,25,26,27,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,58,59,60,61:goto s
default:}
if at==0{f=k
goto b
}
s:J=k+1
if uint32(J)<uint32(d){k=J
goto r
}
b=J
c=as
a: *_i32(a,uint32(l0)+4)=b
a1=c
t:return a1
g:if uint32(d-1)<=uint32(e){a1=6
goto t
}
goto h
b:b=f
c=1
goto a
c:a0=1
b=e+a0
c=a0
goto a
d:if H!=0{f=G
goto b
}
goto c
n:bc=int32(*_u8(a,uint32(e)+1))
switch bc-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,47,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74:goto u
case 10:goto v
default:goto c
}
o:ba=int32(*_u8(a,uint32(e)+1))
if ba!=63{goto w
}
aW=6
al=e+2
if uint32(d)<=uint32(al){b=al
c=aW
goto a
}
D=al
x:bb=int32(*_u8(a,uint32(D)))
if bb!=63{f=D
goto b
}
am=D+1
if uint32(am)<uint32(d){D=am
goto x
}
b=am
c=aW
goto a
p:ag=e+1
*_i32(a,uint32(l0))=ag
aQ=int32(*_u8(a,uint32(e)+1))
if aQ==0{goto c
}
ah=ag
ai=ag
aj=aQ
ak=n
y:if aj!=93{goto z
}
A=ai+1
*_i32(a,uint32(l0))=A
aR=6
if uint32(d)<=uint32(A){b=A
c=aR
goto a
}
j=A
A:aS=int32(*_u8(a,uint32(j)))
if aS==93{goto B
}
if aS==0{f=j
goto b
}
aT=j
aU=j
aV=3
C:C=aU+1
if uint32(d)<=uint32(C){goto D
}
a9=int32(*_u8(a,uint32(C)))
ah=aT
ai=C
aj=a9
ak=aV
goto y
q:ab=e+1
*_i32(a,uint32(l0))=ab
aK=int32(*_u8(a,uint32(e)+1))
if aK==0{goto c
}
ac=ab
ad=ab
ae=aK
af=n
E:if ae!=96{goto F
}
x=ad+1
*_i32(a,uint32(l0))=x
aL=6
if uint32(d)<=uint32(x){b=x
c=aL
goto a
}
i=x
G:aM=int32(*_u8(a,uint32(i)))
if aM==96{goto H
}
if aM==0{f=i
goto b
}
aN=i
aO=i
aP=4
I:z=aO+1
if uint32(d)<=uint32(z){goto J
}
a8=int32(*_u8(a,uint32(z)))
ac=aN
ad=z
ae=a8
af=aP
goto E
K:X=K
Y=K
Z=au
aa=n
L:if Z!=34{goto M
}
u=Y+1
*_i32(a,uint32(l0))=u
aF=6
if uint32(d)<=uint32(u){b=u
c=aF
goto a
}
h=u
N:aG=int32(*_u8(a,uint32(h)))
if aG==34{goto O
}
if aG==0{f=h
goto b
}
aH=h
aI=h
aJ=1
P:w=aI+1
if uint32(d)<=uint32(w){goto Q
}
a7=int32(*_u8(a,uint32(w)))
X=aH
Y=w
Z=a7
aa=aJ
goto L
R:T=L
U=L
V=av
W=n
S:if V!=39{goto T
}
r=U+1
*_i32(a,uint32(l0))=r
aA=6
if uint32(d)<=uint32(r){b=r
c=aA
goto a
}
g=r
U:aB=int32(*_u8(a,uint32(g)))
if aB==39{goto V
}
if aB==0{f=g
goto b
}
aC=g
aD=g
aE=2
W:t=aD+1
if uint32(d)<=uint32(t){goto X
}
a6=int32(*_u8(a,uint32(t)))
T=aC
U=t
V=a6
W=aE
goto S
Y:q=N
Z:a5=int32(*_u8(a,uint32(q)))
if a5==10{f=q
goto b
}
S=q+1
if uint32(S)<uint32(d){q=S
goto Z
}
b=S
c=aw
goto a
m:a3=int32(*_u8(a,uint32(e)+1))
if a3!=42{goto c
}
o=6
O=e+2
if uint32(d)<=uint32(O){b=O
c=o
goto a
}
p=O
aa:a4=int32(*_u8(a,uint32(p)))
if a4!=42{az=p
goto e
}
P=p+1
if uint32(d)<=uint32(P){b=P
c=o
goto a
}
l=P
ab:ax=int32(*_u8(a,uint32(l)))
if ax==42{goto ac
}
if ax!=47{az=l
goto e
}
ay=1
b=l+ay
c=ay
goto a
l:a2=int32(*_u8(a,uint32(e)+1))
if a2!=45{goto c
}
aw=6
N=e+2
if uint32(d)<=uint32(N){b=N
c=aw
goto a
}
goto Y
k:L=e+1
*_i32(a,uint32(l0))=L
av=int32(*_u8(a,uint32(e)+1))
if av==0{goto c
}
goto R
i:K=e+1
*_i32(a,uint32(l0))=K
au=int32(*_u8(a,uint32(e)+1))
if au==0{goto c
}
goto K
ad:b=R
c=o
goto a
e:R=az+1
if uint32(R)<uint32(d){p=R
goto aa
}
goto ad
ac:Q=l+1
if uint32(Q)<uint32(d){l=Q
goto ab
}
b=Q
c=o
goto a
T:if V==0{G=T
H=W
goto d
}
aC=T
aD=U
aE=W
goto W
V:s=g+1
*_i32(a,uint32(l0))=s
if uint32(s)<uint32(d){g=s
goto U
}
b=s
c=aA
goto a
X:b=t
c=6
goto a
M:if Z==0{G=X
H=aa
goto d
}
aH=X
aI=Y
aJ=aa
goto P
O:v=h+1
*_i32(a,uint32(l0))=v
if uint32(v)<uint32(d){h=v
goto N
}
b=v
c=aF
goto a
Q:b=w
c=6
goto a
F:if ae==0{G=ac
H=af
goto d
}
aN=ac
aO=ad
aP=af
goto I
H:y=i+1
*_i32(a,uint32(l0))=y
if uint32(y)<uint32(d){i=y
goto G
}
b=y
c=aL
goto a
J:b=z
c=6
goto a
z:if aj==0{G=ah
H=ak
goto d
}
aT=ah
aU=ai
aV=ak
goto C
B:B=j+1
*_i32(a,uint32(l0))=B
if uint32(B)<uint32(d){j=B
goto A
}
b=B
c=aR
goto a
D:b=C
c=6
goto a
w:b=e+1
c=3
goto a
ae:b=E
c=2
goto a
af:F=an
ag:be=int32(*_u8(a,uint32(F)))
if be!=58{f=F
goto b
}
ap=F+1
if uint32(ap)<uint32(d){F=ap
goto ag
}
b=ap
c=aX
goto a
u:aY=6
ao=e+2
if uint32(d)<=uint32(ao){b=ao
c=aY
goto a
}
E=ao
ah:bd=int32(*_u8(a,uint32(E)))
switch bd-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,47,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74:goto ai
default:goto ae
}
v:aX=6
an=e+2
if uint32(d)<=uint32(an){b=an
c=aX
goto a
}
goto af
f:b=aq+e
c=aY
goto a
ai:aZ=E+1
if aZ!=d{E=aZ
goto ah
}
goto f
goto f
}
func Fn6434(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,be,b,bf,l,bg,bh,aj,bi,bj,y,L,N,bk,ak,bl int32
var bm,bn,bo,bp,al,bq,z,O,am,P,an,br,ao,ap,i,j int32
var d,bs,bt,n,aq,bu,bv,o,bw,ar,as,Q,R,at,bx,au int32
var by,av,S,aw,T,bz,ax,bA,bB,A,U,ay,V,az,W,p int32
var q,X,bC,bD,aA,aB,aC,B,C,bE,bF,bG,aD,Y,aE,Z int32
var r,s,aa,bH,bI,aF,aG,aH,D,E,bJ,bK,bL,aI,ab,aJ int32
var ac,t,u,ad,bM,bN,aK,aL,aM,F,G,bO,bP,bQ,aN,e int32
var f,aO,H,I,ae,bR,aP,bS,bT,bU,bV,bW,bX,aQ,bY,bZ int32
var b0,aR,b1,b2,b3,b4,b5,b6,b7,af,aS,b8,b9,v,aT,aU int32
var aV,ca,aW,ag,cb,cc,aX,aY,cd,aZ,ce,a0,cf,cg,ch,ci int32
var cj,a1,ck,cl,a2,cm,a3,cn,co,J,a4,cp,cq,w,a5,a6 int32
var a7,cr,a8,ah,cs,ct,a9,cu,ai,cv,cw,cx,cy,cz,cA,cB int32
var cC,cD,cE,cF,cG,cH,k int32
var K,h,ba,g,x int64
var cI,cJ,bb,cK,cL,bc,cM,cN,bd float64
c=0
K=0
be=m.G0
b=be-96
m.G0=b
*_i32(a,uint32(b)+64)=c
*_i64(a,uint32(b)+56)=K
*_i32(a,uint32(b)+44)=c
*_u16(a,uint32(b)+42)=uint16(c)
bf= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+52
*_i32(a,uint32(b+20))=b+48
*_i32(a,uint32(b+24))=b+84
*_i32(a,uint32(b+28))=b+72
*_i32(a,uint32(b+32))=b+44
*_i32(a,uint32(b))=b+92
*_i32(a,uint32(b)+4)=b+80
*_i32(a,uint32(b)+8)=b+88
*_i32(a,uint32(b)+12)=b+76
l= -1
bg=Fn11538(m,bf,9140562,b)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg== -1{k=l
goto c
}
aj= *_i32(a,uint32(b)+48)
bi=int32(*_u8(a,uint32(aj)+8))
switch bi-4{case 0,1:L=5
goto j
default:case 3:goto v
}
k:ak=0
Fn10898(m,ak,2,8565138,ak)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
k=l
c:m.G0=b+96
return k
a:return 0
d:am= *_i32(a,uint32(b)+44)
if am==0{H=c
I=c
x=K
goto l
}
P= *_i32(a,uint32(am))
an= *_i32(a,uint32(P)+20)
if an==0{H=c
I=c
x=K
goto l
}
br= *_i32(a,uint32(P)+16)
ao=0
ap=an
i=br
j=c
d=c
h=K
w:bs=int32(*_u8(a,uint32(P)+8))
if bs&4!=0{goto x
}
bt= *_i32(a,uint32(i)+24)
n=bt
aq=i+32
y:bu=int32(*_u8(a,uint32(i)+8))
switch bu{case 0:e=j
f=d
g=h
goto b
default:o=i
case 10:goto z
}
A:if n!=0{goto B
}
bB=int32(*_u8(a,uint32(o)+8))
if bB!=6{e=j
f=d
g=h
goto b
}
A= *_i32(a,uint32(o))
U=A+20
ay=9320918
V=0
az=int32(*_u8(a,uint32(U)))
if az==V{B=ay
C=V
goto e
}
W=A+21
p=ay
q=az
C:X=int32(*_u8(a,uint32(p)))
if X==0{goto D
}
if q==X{goto m
}
bC=Fn37838(m,q)
a=m.M
bD=Fn37838(m,X)
a=m.M
if bC==bD{goto m
}
B=p
C=q
e:bE=Fn37838(m,C)
a=m.M
bF=int32(*_u8(a,uint32(B)))
bG=Fn37838(m,bF)
a=m.M
if bE-bG==0{goto E
}
aD=9320840
Y=0
aE=int32(*_u8(a,uint32(U)))
if aE==Y{D=aD
E=Y
goto f
}
Z=A+21
r=aD
s=aE
F:aa=int32(*_u8(a,uint32(r)))
if aa==0{goto G
}
if s==aa{goto n
}
bH=Fn37838(m,s)
a=m.M
bI=Fn37838(m,aa)
a=m.M
if bH==bI{goto n
}
D=r
E=s
f:bJ=Fn37838(m,E)
a=m.M
bK=int32(*_u8(a,uint32(D)))
bL=Fn37838(m,bK)
a=m.M
if bJ-bL==0{goto H
}
aI=9183199
ab=0
aJ=int32(*_u8(a,uint32(U)))
if aJ==ab{F=aI
G=ab
goto g
}
ac=A+21
t=aI
u=aJ
I:ad=int32(*_u8(a,uint32(t)))
if ad==0{goto J
}
if u==ad{goto o
}
bM=Fn37838(m,u)
a=m.M
bN=Fn37838(m,ad)
a=m.M
if bM==bN{goto o
}
F=t
G=u
g:bO=Fn37838(m,G)
a=m.M
bP=int32(*_u8(a,uint32(F)))
bQ=Fn37838(m,bP)
a=m.M
if bO-bQ!=0{goto K
}
aN=2
L:e=j
f=aN
g=h
b:aO=ap-1
if aO!=0{ao=n
ap=aO
i=aq
j=e
d=f
h=g
goto w
}
H=e
I=f
x=g
l:ae=0
bR=base.B2i32(x==0)
if x==0{goto M
}
aP=2
N:Fn6483(m,b+56,O+base.B2i32(I!=ae)+base.B2i32(H!=ae)+aP,9295328,14)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(b)+92)
bU= *_i32(a,uint32(b)+80)
Fn6525(m,b+56,bT,bU,l1,l4)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *_i32(a,uint32(b)+88)
bX= *_i32(a,uint32(b)+76)
if l4!=0{goto O
}
aQ=0
P:Fn6525(m,b+56,bW,bX,l1,aQ)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if l4==0{goto p
}
bZ=int32(*_u16(a,uint32(l4)))
b0=int32(*_u16(a,uint32(b)+42))
if bZ==b0{goto p
}
aR=0
Fn10898(m,aR,2,8476398,aR)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2= *_i32(a,uint32(b)+56)
Fn11415(m,b2)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
k=l
goto c
Q:z=1
O=y+4
goto d
h:al=0
Fn10898(m,al,2,8717526,al)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
k=l
goto c
R:bo= *_i32(a,uint32(N))
bp= *_i32(a,uint32(bo)+24)
if bp!=2{goto h
}
z=c
O=L+3
goto d
S:bm= *_i32(a,uint32(N))
bn= *_i32(a,uint32(bm)+16)
if bn==0{goto h
}
z=c
O=L+2
goto d
T:if uint32(y)<6{goto k
}
if y&1==0{goto Q
}
goto k
j:N= *_i32(a,uint32(b)+52)
bk=int32(*_u8(a,uint32(N)+8))
switch bk-6{case 0:goto S
case 1:goto R
default:goto h
}
v:bj= *_i32(a,uint32(aj))
y= *_i32(a,uint32(bj)+24)
if y!=2{goto T
}
L=6
goto j
x:n=ao
aq=i+16
goto y
z:bv= *_i32(a,uint32(i))
o=bv+8
goto A
B:bw= *_i32(a,uint32(n)+16)
if bw!=5{e=j
f=d
g=h
goto b
}
ar=n+20
as=9187542
if ar==as{goto U
}
Q=ar
R=as
at=5
V:bx=int32(*_u8(a,uint32(Q)))
au=int32(*_u8(a,uint32(bx)+uint32(_consts[14])))
by=int32(*_u8(a,uint32(R)))
av=int32(*_u8(a,uint32(by)+uint32(_consts[14])))
if au==av{goto W
}
T=au-av
q:if T!=0{e=j
f=d
g=h
goto b
}
bz=int32(*_u8(a,uint32(o)+8))
if bz==4{goto X
}
Y:ax=0
Fn10898(m,ax,2,9603062,ax)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
k=l
goto c
U:T=0
goto q
Z:T=0
goto q
W:S=1
aw=at-S
if aw!=0{Q=Q+S
R=R+S
at=aw
goto V
}
goto Z
X:ba= *_i64(a,uint32(o))
if 0<ba{e=j
f=d
g=ba
goto b
}
goto Y
aa:B=aB
C=V
goto e
D:B=p
C=q
goto e
m:aA=1
aB=p+aA
aC=int32(*_u8(a,uint32(W)))
if aC!=0{W=W+aA
p=aB
q=aC
goto C
}
goto aa
E:e=1
f=d
g=h
goto b
ab:D=aG
E=Y
goto f
G:D=r
E=s
goto f
n:aF=1
aG=r+aF
aH=int32(*_u8(a,uint32(Z)))
if aH!=0{Z=Z+aF
r=aG
s=aH
goto F
}
goto ab
H:e=2
f=d
g=h
goto b
ac:F=aL
G=ab
goto g
J:F=t
G=u
goto g
o:aK=1
aL=t+aK
aM=int32(*_u8(a,uint32(ac)))
if aM!=0{ac=ac+aK
t=aL
u=aM
goto I
}
goto ac
K:aN=d
goto L
M:aP=ae
goto N
O:aQ=b+42
goto P
p:if z==0{goto ad
}
aZ= *_i32(a,uint32(b)+48)
ce=int32(*_u8(a,uint32(aZ)+8))
if ce!=7{goto i
}
a0= *_i32(a,uint32(aZ))
Fn6484(m,b+56,9248596,9)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg= *_i32(a,uint32(a0)+24)
Fn6521(m,b+56,base.I64_extend_i32_u(int32(uint32(cg)>>1)))
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
J=a0
ae:a4= *_i32(a,uint32(J)+20)
if a4==0{goto r
}
cp= *_i32(a,uint32(J)+8)
cq= *_i32(a,uint32(J)+16)
w=cq
a5=a4
af:a6=int32(*_u8(a,uint32(w+8)))
switch a6{case 0:goto ag
default:a8=a6
ah=w
case 10:goto ah
}
ai:if a8&255==5{goto aj
}
cL=Fn13654(m,ah)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
bc=cL
ak:Fn6519(m,b+56,bc)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
ag:a9=a5-1
if a9!=0{w=w+(32-cp<<2&16)
a5=a9
goto af
}
r:if z==0{goto al
}
am:switch H-1{case 0:goto an
case 1:goto ao
default:}
s:if bR==0{goto ap
}
aq:if I==2{goto ar
}
t:cG= *_i32(a,uint32(b)+56)
*_i32(a,uint32(l2))=cG
cH= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l3))=cH
k=0
goto c
i:Fn6484(m,b+56,9205742,8)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
ai= *_i32(a,uint32(b)+48)
cv=int32(*_u8(a,uint32(ai)+8))
if cv==5{goto as
}
cN=Fn13654(m,ai)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
bd=cN
at:Fn6519(m,b+56,bd)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto r
u:cn= *_i32(a,uint32(a3))
Fn6484(m,b+56,9174023,5)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
J=cn
goto ae
au:Fn6484(m,b+56,9234384,10)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj= *_i32(a,uint32(b)+52)
a1= *_i32(a,uint32(cj))
ck= *_i32(a,uint32(a1)+16)
Fn6484(m,b+56,a1+20,ck)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
a2= *_i32(a,uint32(b)+48)
cm=int32(*_u8(a,uint32(a2)+8))
if cm!=7{goto i
}
a3=a2
goto u
ad:b4= *_i32(a,uint32(b)+52)
b5=int32(*_u8(a,uint32(b4)+8))
if b5!=7{goto au
}
Fn6484(m,b+56,9197944,10)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7= *_i32(a,uint32(b)+52)
af= *_i32(a,uint32(b7))
aS= *_i32(a,uint32(af)+20)
if aS!=0{goto av
}
aw:aY= *_i32(a,uint32(b)+48)
cd=int32(*_u8(a,uint32(aY)+8))
if cd==7{a3=aY
goto u
}
goto i
av:b8= *_i32(a,uint32(af)+8)
b9= *_i32(a,uint32(af)+16)
v=b9
aT=aS
ax:aU=int32(*_u8(a,uint32(v+8)))
switch aU{case 0:goto ay
default:aW=aU
ag=v
case 10:goto az
}
aA:if aW&255==5{goto aB
}
cJ=Fn13654(m,ag)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
bb=cJ
aC:Fn6519(m,b+56,bb)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
ay:aX=aT-1
if aX!=0{v=v+(32-b8<<2&16)
aT=aX
goto ax
}
goto aw
az:aV= *_i32(a,uint32(v))
ca=int32(*_u8(a,uint32(aV)+16))
aW=ca
ag=aV+8
goto aA
aB:cI= *_f64(a,uint32(ag))
bb=cI
goto aC
ah:a7= *_i32(a,uint32(w))
cr=int32(*_u8(a,uint32(a7)+16))
a8=cr
ah=a7+8
goto ai
aj:cK= *_f64(a,uint32(ah))
bc=cK
goto ak
as:cM= *_f64(a,uint32(ai))
bd=cM
goto at
al:cy= *_i32(a,uint32(b)+84)
cz= *_i32(a,uint32(b)+72)
Fn6484(m,b+56,cy,cz)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
goto am
ao:Fn6484(m,b+56,9320840,4)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto s
an:Fn6484(m,b+56,9320918,3)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto s
ap:Fn6484(m,b+56,9187542,5)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
Fn6521(m,b+56,x)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto aq
ar:Fn6484(m,b+56,9183199,9)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto t
goto t
}
func Fn6673(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var D,aI,aJ,aK,f,aL,U,V,aM,u,W,X,Y,aN,E,k int32
var aO,Z,aP,l,n,aQ,aa,aR,aS,c,ab,o,aT,aU,ac,aV int32
var p,aW,ad,ae,aX,aY,aZ,q,a0,a1,r,a2,af,a3,ag,a4 int32
var a5,a6,ah,a7,ai,a8,a9,s,b,ba,aj,g,bb,bc,v,bd int32
var be,F,bf,bg,bh,bi,bj,bk,bl,bm,ak,al,G,bn,bo,w int32
var H,am,bp,an,I,bq,J,ao,br,K,ap,x,L,N,aq,O int32
var bs,P,y,Q,ar,bt,e,bu,d,as,bv,bw,at,bx,t,by int32
var au,av,bz,bA,bB,bC,bD,aw,bE,ax,bF,bG,z,bH,ay,bI int32
var az,bJ,bK,i,bL,aA,bM,aB,bN,A,aC,bO,aD,bP,bQ,j int32
var B,bR,bS,R,bT,aE,aF,bU,C,S,bV,aG,h,T,bW,aH int64
var bX int64
_,_,_=aX,bs,bz
D=0
aI=m.G0
aJ=m.G4
if aI-aJ<65536{goto m
}
aK=m.G0
f=aK-16
m.G0=f
aL=int32(*_u8(a,uint32(l0)+32))
if aL==1{goto n
}
aS=m.G0
c=aS-32
m.G0=c
ab=l0+24
o=0
aT=Fn11607(m,ab,o,o,o,o,o)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{goto o
}
*_i32(a,uint32(c)+24)=1
p=Fn11462(m,(l2+28)&-8)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(p)+16)=l2
*_i64(a,uint32(p)+8)=0
*_i64(a,uint32(p))=94489280513
ad=p+20
if l2!=0{goto p
}
q:ae=0
*_u8(a,uint32(l2+ad))=uint8(ae)
*_i32(a,uint32(c)+8)=262
*_i32(a,uint32(c))=p
aX=Fn12020(m,ae,ab,c+16,1,c)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=int32(*_u8(a,uint32(c)+24))
if aZ!=6{r=D
goto i
}
q= *_i32(a,uint32(c)+16)
a0=int32(*_u8(a,uint32(q)+4))
if a0&64!=0{r=q
goto i
}
a1= *_i32(a,uint32(q))
*_i32(a,uint32(q))=a1+1
r=q
i:a2=int32(*_u8(a,uint32(c)+9))
if a2==0{goto j
}
af= *_i32(a,uint32(c))
a3= *_i32(a,uint32(af))
ag=a3-1
*_i32(a,uint32(af))=ag
if ag!=0{goto j
}
a4= *_i32(a,uint32(c))
Fn13802(m,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
j:a6=int32(*_u8(a,uint32(c)+25))
if a6==0{s=r
goto c
}
ah= *_i32(a,uint32(c)+16)
a7= *_i32(a,uint32(ah))
ai=a7-1
*_i32(a,uint32(ah))=ai
if ai!=0{s=r
goto c
}
a8= *_i32(a,uint32(c)+16)
Fn13802(m,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
s=r
c:m.G0=c+32
if s!=0{b=s
goto d
}
j=D
b:m.G0=f+16
return j
m:base.Wasm_trap_unreachable()
for{}
d:ba=int32(*_u8(a,uint32(l0)+48))
if ba==1{goto r
}
e=0
bu=m.G0
d=bu-32
m.G0=d
as=l0+40
bv=Fn11607(m,as,e,e,e,e,e)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv==0{goto s
}
*_i32(a,uint32(d)+24)=1
t=Fn11462(m,(l2+28)&-8)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(t)+16)=l2
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=94489280513
au=t+20
if l2!=0{goto t
}
u:av=0
*_u8(a,uint32(l2+au))=uint8(av)
*_i32(a,uint32(d)+8)=262
*_i32(a,uint32(d))=t
bz=Fn12020(m,av,as,d+16,1,d)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=int32(*_u8(a,uint32(d)+24))
bC= *_i32(a,uint32(d)+16)
bD=int32(*_u8(a,uint32(d)+9))
if bD==0{goto k
}
aw= *_i32(a,uint32(d))
bE= *_i32(a,uint32(aw))
ax=bE-1
*_i32(a,uint32(aw))=ax
if ax!=0{goto k
}
bF= *_i32(a,uint32(d))
Fn13802(m,bF)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
k:if bB==4{goto v
}
z= -1
w:bH=int32(*_u8(a,uint32(d)+25))
if bH==0{i=z
goto e
}
ay= *_i32(a,uint32(d)+16)
bI= *_i32(a,uint32(ay))
az=bI-1
*_i32(a,uint32(ay))=az
if az!=0{i=z
goto e
}
bJ= *_i32(a,uint32(d)+16)
Fn13802(m,bJ)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
i=z
e:m.G0=d+32
if 0<=i{goto x
}
y:aA= *_i32(a,uint32(b)+4)
if aA&64!=0{j=e
goto b
}
bM= *_i32(a,uint32(b))
aB=bM-1
*_i32(a,uint32(b))=aB
if aB!=0{j=e
goto b
}
if aA&128!=0{goto z
}
Fn11415(m,b)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
j=e
goto b
n:U=123
V=Fn37989(m,l1,U)
a=m.M
aM=int32(*_u8(a,uint32(V)))
if aM==U{goto A
}
u=0
B:if u!=0{goto C
}
D:k=Fn11462(m,(l2+28)&-8)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(k)+16)=l2
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
Z=k+20
if l2!=0{goto E
}
F:aP=0
*_u8(a,uint32(l2+Z))=uint8(aP)
b=k
goto d
G:l=E+(u^ -1)
n=Fn11462(m,(l+28)&-8)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(n)+16)=l
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
aa=n+20
if l!=0{goto H
}
I:aR=0
*_u8(a,uint32(l+aa))=uint8(aR)
b=n
goto d
A:u=V
goto B
C:W=u+1
X=125
Y=Fn37989(m,W,X)
a=m.M
aN=int32(*_u8(a,uint32(Y)))
if aN==X{goto J
}
E=0
K:if E!=0{goto G
}
goto D
J:E=Y
goto K
a:return 0
E:base.MemoryCopy(m,Z,l1,l2)
goto F
H:base.MemoryCopy(m,aa,W,l)
goto I
o:ac=0
Fn10898(m,ac,1,8720834,ac)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
s=D
goto c
p:base.MemoryCopy(m,ad,l1,l2)
goto q
f:aC= *_i32(a,uint32(b)+4)
if aC&64!=0{goto g
}
bO= *_i32(a,uint32(b))
aD=bO-1
*_i32(a,uint32(b))=aD
if aD!=0{goto g
}
if aC&128!=0{goto L
}
Fn11415(m,b)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
g:if l3!=0{goto M
}
N:bQ= *_i32(a,uint32(l0)+8)
j=bQ+A<<4
goto b
O:bW=int64(*_i32(a,uint32(l0)))
aH=4294967295
bX=base.I64_div_u_s(bW*(h^aH),aH)
A=base.I32_wrap_i64(bX)
goto f
r:B=4294967295
*_i64(a,uint32(f)+8)=B
aj= *_i32(a,uint32(l0)+56)
if aj==0{goto l
}
g=Fn2997(m,aj)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if g==0{goto l
}
bc= *_i32(a,uint32(g)+40)
v=Fn11462(m,bc)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(g)+32)
F=Fn11462(m,be)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(g)+4)
m.T0[bg].(func(*base.Module,int32,int32))(m,v,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(b)+16)
bj= *_i32(a,uint32(g)+8)
m.T0[bj].(func(*base.Module,int32,int32,int32))(m,v,b+20,bi)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *_i32(a,uint32(g)+12)
m.T0[bl].(func(*base.Module,int32,int32))(m,F,v)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
ak=8
al= *_i32(a,uint32(g)+32)
if uint32(ak)<=uint32(al){goto P
}
G=al
Q:if G!=0{goto R
}
S:bR= *_i64(a,uint32(f)+8)
Fn11415(m,F)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn11415(m,v)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bS=base.I64_rem_u_s(bR,int64(4294967295))
h=bS
h:K= *_i32(a,uint32(l0)+80)
if K==0{goto O
}
ap= *_i32(a,uint32(K)+4)
x= *_i32(a,uint32(K))
if 0<x{goto T
}
Q=x
U:if Q!=x{goto V
}
ar=0
W:bt= *_i32(a,uint32(ap+ar<<3)+4)
A=bt
goto f
l:w= *_i32(a,uint32(b)+16)
if w==0{h=B
goto h
}
if w==1{goto X
}
H=0
R=B
Y:am=H+b
bp=int32(*_u8(a,uint32(am+20)))
an=255
I=2
bT=int64(*_u32(a,uint32((bp^base.I32_wrap_i64(R)&an)<<(uint(I)%32))+uint32(_consts[15])))
aE=8
aF=bT^int64(uint64(R)>>(uint(aE)%64))
bq=int32(*_u8(a,uint32(am+21)))
bU=int64(*_u32(a,uint32((bq^base.I32_wrap_i64(aF)&an)<<(uint(I)%32))+uint32(_consts[15])))
C=int64(uint64(aF)>>(uint(aE)%64))^bU
J=H+I
if w&-2!=J{H=J
R=C
goto Y
}
*_i64(a,uint32(f)+8)=C
if w&1==0{h=C
goto h
}
ao=J
S=C
Z:br=int32(*_u8(a,uint32(b+20+ao)))
bV=int64(*_u32(a,uint32((br^base.I32_wrap_i64(S)&255)<<2)+uint32(_consts[15])))
aG=bV^int64(uint64(S)>>8)
*_i64(a,uint32(f)+8)=aG
h=aG
goto h
P:G=ak
goto Q
R:base.MemoryCopy(m,f+8,F,G)
goto S
X:ao=0
S=B
goto Z
T:L=0
N=x
aa:aq=1
O=int32(uint32(L+N)>>(uint(aq)%32))
T=int64(*_u32(a,uint32(ap+O<<3)))
bs=base.B2i32(uint64(T)<uint64(h))
if uint64(T)<uint64(h){goto ab
}
P=L
ac:if uint64(T)<uint64(h){goto ad
}
y=O
ae:if P<y{L=P
N=y
goto aa
}
Q=y
goto U
ab:P=O+aq
goto ac
ad:y=N
goto ae
V:ar=Q
goto W
s:at=0
Fn10898(m,at,1,8720798,at)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
i= -1
goto e
t:base.MemoryCopy(m,au,l1,l2)
goto u
v:z=bC
goto w
x:bL= *_i32(a,uint32(l0))
if i<bL{A=i
goto f
}
goto y
z:Fn38023(m,b)
a=m.M
j=e
goto b
L:Fn38023(m,b)
a=m.M
goto g
M: *_i32(a,uint32(l3))=A
goto N
}
func Fn7714(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,a0,b,ac,a1,a2,s,t,ad,a3,ae,af,a4,ag,ah,a5 int32
var a6,a7,ai,i,a8,J,a9,aj,ba,A,q,ak,j,k,l,n int32
var K,o,bb,bc,bd,be,bf,bg,bh,al,f,g,c,d,am,an int32
var bi,bj,ao,B,ap,aq,ar,as,bk,C,u,h,bl,bm,bn,bo int32
var bp,bq,br,bs,bt,at,bu,bv,bw,bx,by,bz,D,au,av,e int32
var bA,L,bB,aw,bC,w,bD,N,bE,ax,bF,O,bG,ay,bH,x int32
var bI,P,bJ,az,bK,aA,bL,aB,bM,v,E,Q,aC,R,bN,S int32
var bO,bP,aD,bQ,T,aE,aF,aG,y,bR,bS,bT,bU,aH,bV,aI int32
var bW,U,V,bX,W,F,aJ,X,bY,aK,Y,bZ,b0,aL,b1,aM int32
var Z,aa,aN,aO,b2,b3,b4,b5,z,b6,b7,aP,b8,p,aQ,ab int32
var b9,ca,r,aR,aS,aT,aU,aV,aW,aX,aY,aZ,G,cb,H int64
_,_,_,_=bO,bS,bZ,b4
I=0
a0=m.G0
b=a0-32
m.G0=b
ac= *_i32(a,uint32(l1)+20)
if ac==I{goto i
}
a1= *_i32(a,uint32(l1)+8)
a2= *_i32(a,uint32(l1)+16)
s=I
t=a2
ad=ac
j:a3=int32(*_u8(a,uint32(t)+8))
switch a3{case 0:p=s
goto d
default:case 7:goto k
}
ae=int32(*_u8(a,uint32(t)+8))
if ae==10{goto l
}
ag=t
ah=ae
m:switch ah&255-2{case 0:goto n
case 1:goto o
case 2:goto p
case 3:goto q
case 4:goto r
case 5:goto s
case 6:goto t
case 7:goto u
case 8,9,13,15:goto v
case 10:goto w
case 11:goto x
case 12:goto y
case 14:goto z
case 16:goto A
case 17:goto B
default:ai=8793884
}
C:i=ai
b: *_i32(a,uint32(b))=i
Fn13878(m,8751721,b)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
ab=0
h:m.G0=b+32
return ab
i:ab=I
goto h
D:ab=p
goto h
d:aQ=ad-1
if aQ!=0{s=p
t=t+(32-a1<<2&16)
ad=aQ
goto j
}
goto D
k:J= *_i32(a,uint32(t))
a9=int32(*_u8(a,uint32(J)+8))
if a9&4!=0{p=s
goto d
}
aj= *_i32(a,uint32(J)+20)
if aj==0{p=s
goto d
}
ba= *_i32(a,uint32(J)+16)
A=0
q=ba
ak=aj<<5
j=A
k=A
l=A
n=A
E:K=int32(*_u8(a,uint32(q+8)))
if K==0{f=j
g=k
c=l
d=n
goto c
}
o= *_i32(a,uint32(q+24))
if o==0{f=j
g=k
c=l
d=n
goto c
}
bb= *_i32(a,uint32(o)+16)
switch bb-6{case 0:goto F
case 1:goto G
case 2:goto H
case 3:goto I
default:f=j
g=k
c=l
d=n
}
c:am=32
an=ak-am
if an!=0{q=q+am
ak=an
j=f
k=g
l=c
n=d
goto E
}
if c==0{p=s
goto d
}
*_i64(a,uint32(b)+8)=0
if d!=0{goto J
}
ao=Fn37997(m,c)
a=m.M
B=0
ap=Fn13251(m,27997528,c,ao)
a=m.M
if ap==B{goto K
}
as=ap
L:bk= *_i32(a,uint32(as))
C=bk
g:u=C
M:h=Fn11437(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
G=0
*_i64(a,uint32(h)+24)=G
*_i64(a,uint32(h)+16)=G
*_i64(a,uint32(h)+8)=G
*_i64(a,uint32(h))=G
if u!=0{goto N
}
at=Fn7528(m,999998)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(at))
*_i32(a,uint32(h))=bv
if d!=0{goto O
}
P:by=Fn11471(m,c)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
D=at
au=4
av=by
Q: *_i32(a,uint32(h+au))=av
cb= *_i64(a,uint32(D)+24)
*_i64(a,uint32(h)+24)=cb
e=Fn11437(m)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
H=0
*_i64(a,uint32(e))=H
*_i32(a,uint32(h)+20)=e
*_i64(a,uint32(e)+8)=H
*_i64(a,uint32(e)+16)=H
*_i64(a,uint32(e)+24)=H
if g!=0{goto R
}
w= *_i32(a,uint32(D)+20)
if w==0{goto e
}
bD=int32(*_u8(a,uint32(w)+8))
if bD==0{goto e
}
N= *_i32(a,uint32(w))
bE= *_i32(a,uint32(w)+4)
ax= *_i32(a,uint32(w)+8)
*_i32(a,uint32(e)+8)=ax
*_i32(a,uint32(e)+4)=bE
*_i32(a,uint32(e))=N
if ax&65280==0{goto e
}
bF= *_i32(a,uint32(N))
*_i32(a,uint32(N))=bF+1
e:if f!=0{goto S
}
x= *_i32(a,uint32(D)+20)
if x==0{goto f
}
bI=int32(*_u8(a,uint32(x)+24))
if bI==0{goto f
}
P= *_i32(a,uint32(x)+16)
bJ= *_i32(a,uint32(x)+20)
az= *_i32(a,uint32(x)+24)
*_i32(a,uint32(e)+24)=az
*_i32(a,uint32(e)+20)=bJ
*_i32(a,uint32(e)+16)=P
if az&65280==0{goto f
}
bK= *_i32(a,uint32(P))
*_i32(a,uint32(P))=bK+1
f:if s==0{goto T
}
v=s
U:if d!=0{goto V
}
U=Fn37997(m,c)
a=m.M
V= *_i32(a,uint32(b)+8)
if V==0{goto W
}
bX= *_i32(a,uint32(V)+16)
W=bX
F=U
aJ=V
X:X=W+F
bY= *_i32(a,uint32(b)+12)
if uint32(X)<uint32(bY){aM=W
Z=F
aa=X
aN=aJ
goto Y
}
aK=F
Y=X
Z:bZ=Fn13743(m,b+8,Y,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
aL= *_i32(a,uint32(b)+8)
b1= *_i32(a,uint32(aL)+16)
aM=b1
Z=aK
aa=Y
aN=aL
Y:if Z!=0{goto aa
}
ab:aO= *_i32(a,uint32(b)+8)
b2=0
*_u8(a,uint32(aO+aa)+20)=uint8(b2)
*_i32(a,uint32(aO)+16)=aa
b3= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=h
b4=Fn13286(m,v,b3,b+16)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
z= *_i32(a,uint32(b)+8)
if z==0{p=v
goto d
}
b6=int32(*_u8(a,uint32(z)+4))
if b6&64!=0{p=v
goto d
}
b7= *_i32(a,uint32(z))
aP=b7-1
*_i32(a,uint32(z))=aP
if aP!=0{p=v
goto d
}
Fn11415(m,z)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
p=v
goto d
A:ai=8787396
goto C
o:i=8879606
goto b
n:i=8905609
goto b
v:base.Wasm_trap_unreachable()
for{}
B:i=8524527
goto b
z:i=9023364
goto b
y:i=9017202
goto b
s:i=8423666
goto b
x:i=8952703
goto b
w:i=8952984
goto b
u:i=8987399
goto b
r:i=8850815
goto b
q:i=8524692
goto b
p:i=8482294
goto b
t:a5= *_i32(a,uint32(ag))
a6= *_i32(a,uint32(a5)+16)
a7= *_i32(a,uint32(a6)+4)
i=a7+20
goto b
l:af= *_i32(a,uint32(t))
a4=int32(*_u8(a,uint32(af)+16))
ag=af+8
ah=a4
goto m
a:return 0
H:r= *_i64(a,uint32(o)+20)
aR=56
aS=65280
aT=40
aU=16711680
aV=24
aW=4278190080
aX=8
aY=r<<(uint(aR)%64)|r&aS<<(uint(aT)%64)|(r&aU<<(uint(aV)%64)|r&aW<<(uint(aX)%64))|(int64(uint64(r)>>(uint(aX)%64))&aW|int64(uint64(r)>>(uint(aV)%64))&aU|(int64(uint64(r)>>(uint(aT)%64))&aS|int64(uint64(r)>>(uint(aR)%64))))
aZ=7382085254757510508
if base.B2i32(uint64(aZ)<uint64(aY))-base.B2i32(uint64(aY)<uint64(aZ))!=0{goto ac
}
al=q
ad:f=al
g=k
c=l
d=n
goto c
F:bg= *_i32(a,uint32(o)+20)
bh=int32(*_u16(a,uint32(o+24)))
if bg^2019520372|(bh^27757)!=0{f=j
g=k
c=l
d=n
goto c
}
f=j
g=q
c=l
d=n
goto c
G:bd= *_i32(a,uint32(o)+20)
be= *_i32(a,uint32(o+23))
if bd^1701869940|(be^1936613221)!=0{f=j
g=k
c=l
d=n
goto c
}
if K!=6{f=j
g=k
c=l
d=n
goto c
}
bf= *_i32(a,uint32(q))
f=j
g=k
c=l
d=bf+20
goto c
I:b9= *_i64(a,uint32(o)+20)
ca=int64(*_u8(a,uint32(o+28)))
if b9^7881702178877897076|(ca^101)!=0{f=j
g=k
c=l
d=n
goto c
}
if K!=6{f=j
g=k
c=l
d=n
goto c
}
bc= *_i32(a,uint32(q))
f=j
g=k
c=bc+20
d=n
goto c
ac:al=j
goto ad
J:bi=Fn7636(m,l0,d,c)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
u=bi
goto M
K:if l0==0{C=B
goto g
}
aq= *_i32(a,uint32(l0)+64)
if aq==0{C=B
goto g
}
ar=Fn13251(m,aq,c,ao)
a=m.M
if ar==0{C=B
goto g
}
as=ar
goto L
N:bm= *_i32(a,uint32(u))
*_i32(a,uint32(h))=bm
bn= *_i32(a,uint32(u)+8)
bo=Fn11471(m,bn)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(h)+8)=bo
bq= *_i32(a,uint32(u)+4)
br=Fn11471(m,bq)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(h)+4)=br
bt= *_i32(a,uint32(u)+16)
D=u
au=16
av=bt
goto Q
O:bw=Fn11471(m,d)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(h)+8)=bw
goto P
R:L= *_i32(a,uint32(g))
bB= *_i32(a,uint32(g)+4)
aw= *_i32(a,uint32(g)+8)
*_i32(a,uint32(e)+8)=aw
*_i32(a,uint32(e)+4)=bB
*_i32(a,uint32(e))=L
if aw&65280!=0{goto ae
}
af: *_i32(a,uint32(h)+28)=5818
goto e
ae:bC= *_i32(a,uint32(L))
*_i32(a,uint32(L))=bC+1
goto af
S:O= *_i32(a,uint32(f))
bG= *_i32(a,uint32(f)+4)
ay= *_i32(a,uint32(f)+8)
*_i32(a,uint32(e)+24)=ay
*_i32(a,uint32(e)+20)=bG
*_i32(a,uint32(e)+16)=O
if ay&65280!=0{goto ag
}
ah: *_i32(a,uint32(h)+24)=5819
goto f
ag:bH= *_i32(a,uint32(O))
*_i32(a,uint32(O))=bH+1
goto ah
T:aA=Fn11440(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
aB=0
Fn13253(m,aA,aB,5779,aB)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
v=aA
goto U
V:E=Fn37997(m,d)
a=m.M
Q= *_i32(a,uint32(b)+8)
if Q!=0{goto ai
}
S=E
aj:bO=Fn13743(m,b+8,S,0)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
aD= *_i32(a,uint32(b)+8)
bQ= *_i32(a,uint32(aD)+16)
T=S
aE=aD
aF=bQ
ak:if E!=0{goto al
}
am:aG= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aG)+16)=T
y=T+1
bR= *_i32(a,uint32(b)+12)
if uint32(bR)<=uint32(y){goto an
}
aH=aG
ao:bV=58
*_u8(a,uint32(y+aH+19))=uint8(bV)
aI= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aI)+16)=y
bW=Fn37997(m,c)
a=m.M
W=y
F=bW
aJ=aI
goto X
ai:aC= *_i32(a,uint32(Q)+16)
R=aC+E
bN= *_i32(a,uint32(b)+12)
if uint32(R)<uint32(bN){T=R
aE=Q
aF=aC
goto ak
}
S=R
goto aj
al:base.MemoryCopy(m,aE+aF+20,d,E)
goto am
an:bS=Fn13743(m,b+8,y,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *_i32(a,uint32(b)+8)
aH=bU
goto ao
W:aK=U
Y=U
goto Z
aa:base.MemoryCopy(m,aM+aN+20,c,Z)
goto ab
}
func Fn9334(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,a6,l,al,am,a7,S,a8,a9,an,ao,ba,z,g,T,bb int32
var ap,bc,bd,aq,ar,as,at,au,av,aw,be,bf,d,bg,ax,bh int32
var U,bi,ay,az,A,V,W,n,aA,h,X,Y,aB,aC,aD,aE int32
var Z,aF,q,r,s,bj,aG,i,aH,aI,aJ,aa,B,bk,aK,ab int32
var aL,j,C,aM,o,bl,aN,ac,D,E,F,aO,c,ad,aP,t int32
var G,H,I,J,u,bm,ae,aQ,f,k,K,bn,L,bo,aR,e int32
var aS,N,bp,aT,aU,aV,b,aW,aX,bq,br,v,bs,aY,O,af int32
var ag,bt,aZ,a0,a1,ah,P,Q,a2,a3,a4,R,bu,bv int32
var bw,w,p,ai,aj,a5,ak,x int64
_=br
y=0
a6=m.G0
l=a6-16
m.G0=l
*_i64(a,uint32(l)+8)=0
al= *_i32(a,uint32(l0)+28)
if uint32(al-3)<=4294967293{goto s
}
S=l0+48
a8=int32(*_u8(a,uint32(l0)+56))
if a8==6{goto t
}
an=1
ao=Fn11520(m,S,an)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
if ao!=0{z=ao
goto i
}
aq=S
ar=an
as=4
u:at=9
au=aq
av=as
aw=ar
v:Fn11503(m,at,aw,0,av,au)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
j:m.G0=l+16
return
e:if g==0{goto w
}
d=Fn11462(m,g+1)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
ax=d+g
bh=0
*_u8(a,uint32(ax))=uint8(bh)
U=z+20
bi=int32(*_u8(a,uint32(U)))
if uint32((bi+32)&255)<27{goto x
}
ay=1
y:az=1
A=g-az
V=0
W=U
n=ax-az
aA=ay
h=y
z:if aA!=2{goto A
}
j=V
C=W
B:aM=C+1
o=int32(*_u8(a,uint32(aM)))
if uint32((o+32)&255)<27{goto f
}
if o==9{goto f
}
if o==32{goto f
}
if uint32(o-33)<=93{goto C
}
aN=0
D:if base.B2i32(aN==0)&base.B2i32(o!=10)!=0{goto k
}
if uint32(j)<uint32(A){goto l
}
k:ac=1
D=j+ac
if uint32(D)<uint32(h+ac){goto E
}
E=h+20
F=n
F:aO=int32(*_u8(a,uint32(E+z)))
*_u8(a,uint32(F))=uint8(aO)
switch aO-40{case 0:c=41
goto a
case 1:goto G
default:case 7:goto H
case 20:goto I
case 22:goto J
case 51:goto K
case 52:goto L
case 53:goto M
case 83:goto N
case 85:goto O
}
P:ad=1
aP=F-ad
if uint32(E-18)<=uint32(D){E=E+ad
F=aP
goto F
}
t=j
G=C
H=aP
I=ad
J=D
g:if uint32(t)<uint32(A){V=t
W=G
n=H
aA=I
h=J
goto z
}
u=Fn11462(m,(g+28)&-8)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
*_i32(a,uint32(u)+16)=g
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
ae=u+20
aQ=g
Q:w= *_i64(a,uint32(l)+8)
f=aQ-1
k=f
p=0
R:if w!=0{goto S
}
if k==0{ak=p
goto h
}
T:ai=p+1
K=k-1
bn=int32(*_u8(a,uint32(K+d)))
switch bn-10{case 0,3:goto U
default:k=K
p=ai
goto R
}
s:am=1
Fn11502(m,am,2)
a=m.M
a7=m.ExcPending
if a7==0{at=am
au=y
av=y
aw=y
goto v
}
b:return
i:g= *_i32(a,uint32(z)+16)
if al==1{goto e
}
T=l0- -64
bb=int32(*_u8(a,uint32(l0)+72))
if bb==4{goto V
}
ap=2
bc=Fn11526(m,T,l+8,ap)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
if bc!=0{goto e
}
aq=T
ar=ap
as=0
goto u
t:a9= *_i32(a,uint32(S))
z=a9
goto i
V:bw= *_i64(a,uint32(T))
*_i64(a,uint32(l)+8)=bw
goto e
w: *_i32(a,uint32(l1)+8)=6
bf= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(l1))=bf
goto j
x:ay=2
goto y
A:X=V
Y=W+1
W:aB=1
aC=Y+aB
aD=X+aB
aE=int32(*_u8(a,uint32(Y)))
if aE==10{goto m
}
if 228<uint32((aE+5)&255){goto m
}
if uint32(X)<uint32(A){X=aD
Y=aC
goto W
}
m:Z=aD-1
if uint32(h)<uint32(Z){goto X
}
aF=Z
Y:q=Z
r=aC-2
Z:s=int32(*_u8(a,uint32(r)))
if s==9{goto n
}
if s==32{goto n
}
if uint32(s-33)<=93{goto aa
}
aG=0
ab:if aG==0{i=q
goto o
}
switch s-45{case 0,2:i=q
goto o
default:}
n:if uint32(h)<uint32(q){goto ac
}
i=aF
o:aH=2
aI=1
aJ=h+aI
aa=i+aI
if uint32(aa)<uint32(aJ){t=i
G=r
H=n
I=aH
J=aa
goto g
}
B=0
ad:bk=int32(*_u8(a,uint32(B+(i+U))))
*_u8(a,uint32(B+n))=uint8(bk)
aK=1
ab=B-aK
if uint32(aJ)<=uint32(i+ab+aK){B=ab
goto ad
}
t=i
G=r
H=ab+n
I=aH
J=aa
goto g
X:aF=h
goto Y
ac:aL=1
q=q-aL
r=r-aL
goto Z
aa:bj=Fn37826(m,s)
a=m.M
aG=base.B2i32(bj==0)
goto ab
l:j=j+1
C=aM
goto B
f:if uint32(A)<=uint32(j){goto k
}
goto l
C:bl=Fn37826(m,o)
a=m.M
aN=base.B2i32(bl==0)
goto D
E:t=j
G=C
H=n
I=ac
J=D
goto g
a: *_u8(a,uint32(F))=uint8(c)
goto P
H:c=92
goto a
L:c=47
goto a
J:c=60
goto a
I:c=62
goto a
O:c=123
goto a
N:c=125
goto a
M:c=91
goto a
K:c=93
goto a
G:c=40
goto a
ae:bu=0
*_u8(a,uint32(R))=uint8(bu)
Fn11415(m,d)
a=m.M
bv=m.ExcPending
if bv!=0{goto b
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=u
goto j
c:aW=b+d
aX=int32(*_u8(a,uint32(aW)))
if base.B2i32(aX!=32)&base.B2i32(aX!=9)==0{goto af
}
ag:br=base.B2i32(uint32(f)<uint32(b))
if uint32(f)<uint32(b){O=b
goto p
}
v=b
ah:bs=int32(*_u8(a,uint32(v+d)))
switch bs-10{case 0,3:goto ai
default:}
O=v
p:if uint32(O)<=uint32(f){goto aj
}
ah=ae
ak:if uint32(f)<uint32(b){R=ah
goto q
}
P=ah
Q=b
al:a2=int32(*_u8(a,uint32(Q+d)))
switch a2-10{case 0,3:goto am
default:R=P
}
q:if b!=0{ae=R
aQ=b
goto Q
}
goto ae
d:if w<0{b=e
goto c
}
if x!=w{b=e
goto c
}
aS=base.I32_wrap_i64(x)
if aS==0{b=e
goto c
}
N=0
an:bp=int32(*_u8(a,uint32(N+(e+d))))
aT=bp-9
if int32(1)<<(uint(aT)%32)&8388627!=0{goto ao
}
aU=0
ap:if aU==0{goto aq
}
b=N+e
goto c
h:e=0
x=ak
goto d
U:if K==0{ak=ai
goto h
}
L=K
aj=ai
ar:bo=int32(*_u8(a,uint32(L+d-1)))
switch bo-10{case 0,3:goto as
default:e=L
x=aj
goto d
}
S:if w<=0{b=k
goto c
}
if w<=p{e=k
x=p
goto d
}
if k==0{e=k
x=p
goto d
}
goto T
at:ak=a5
goto h
as:a5=aj+1
aR=L-1
if aR!=0{L=aR
aj=a5
goto ar
}
goto at
ao:aU=base.B2i32(uint32(aT)<=23)
goto ap
aq:aV=N+1
if aS!=aV{N=aV
goto an
}
b=e
goto c
af:bq=10
*_u8(a,uint32(aW))=uint8(bq)
goto ag
ai:aY=v+1
if uint32(v)<uint32(f){v=aY
goto ah
}
O=aY
goto p
aj:af=ae
ag=O
au:bt=int32(*_u8(a,uint32(ag+d)))
*_u8(a,uint32(af))=uint8(bt)
aZ=1
a0=af+aZ
a1=ag+aZ
if uint32(a1)<=uint32(f){af=a0
ag=a1
goto au
}
ah=a0
goto ak
r:R=a4
goto q
am: *_u8(a,uint32(P))=uint8(a2)
a3=1
a4=P+a3
if uint32(Q)<uint32(f){P=a4
Q=Q+a3
goto al
}
goto r
goto r
}
func Fn9722(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ci,b,cj,X,ck,G,c,t,aK,H,aL,aM,h,cl,cm,aN int32
var cn,aO,co,am,aP,Y,cp,cq,aQ,aR,aS,an,aT,cr,u,I int32
var v,aU,J,aV,aW,i,cs,ct,aX,cu,aY,cv,ao,aZ,Z,cw int32
var cx,a0,a1,a2,ap,a3,cy,o,a4,K,w,a5,L,a6,a7,j int32
var cz,cA,a8,cB,a9,cC,aq,ba,aa,cD,cE,bb,bc,bd,ar,be int32
var cF,p,N,x,bf,O,bg,bh,k,cG,cH,bi,cI,bj,cJ,as int32
var bk,ab,cK,cL,bl,bm,bn,at,bo,cM,cN,cO,l,cP,cQ,cR int32
var bp,cS,au,cT,d,q,cU,cV,cW,P,cX,cY,y,cZ,bq,br int32
var bs,bt,c0,c1,c2,z,bu,c3,c4,c5,c6,c7,c8,c9,av,da int32
var aw,db,ax,dc,dd,de,bv,ac,df,A,dg,dh,di,bw,dj,ad int32
var e,r,dk,dl,dm,Q,dn,do,B,dp,bx,by,bz,bA,dq,dr int32
var R,ds,dt,du,dv,bB,bC,n,dw,dx,dy,bD,dz,dA,dB,f int32
var g,dC,dD,dE,S,dF,dG,T,dH,bE,bF,bG,bH,dI,dJ,dK int32
var U,dL,bI,dM,V,W,dN,bJ,bK,s int32
var bL,C,ay,dO,bM,az,bN,bO,bP,ae,bQ,bR,bS,af,aA,bT int64
var dP,dQ,D,aB,dR,bU,aC,bV,bW,bX,ag,bY,bZ,b0,ah,aD int64
var b1,dS,dT,E,aE,dU,b2,aF,b3,b4,b5,ai,b6,b7,b8,aj int64
var aG,b9,dV,dW,F,aH,dX,ca,aI,cb,cc,cd,ak,ce,cf,cg int64
var al,aJ,ch,dY,dZ int64
_,_,_,_,_,_=cN,c3,c8,dc,dt,dv
ci=m.G0
b=ci-16
m.G0=b
cj= *_i32(a,uint32(l0)+12)
switch cj{case 0:goto x
default:case 3:goto y
case 4:goto z
case 5:goto A
}
if l1==2{goto B
}
dM= *_i32(a,uint32(l0)+16)
V= *_i32(a,uint32(l0)+20)
W=Fn11462(m,(V+28)&-8)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
*_i32(a,uint32(W)+16)=V
*_i64(a,uint32(W)+8)=0
*_i64(a,uint32(W))=94489280513
bJ=W+20
if V!=0{goto C
}
D: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=W
bK=0
*_u8(a,uint32(V+bJ))=uint8(bK)
s=bK
b:m.G0=b+16
return s
e:s=0
goto b
x: *_i32(a,uint32(l2)+8)=1
goto e
A: *_i32(a,uint32(l2)+8)=6
ds= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(l2))=ds
s=0
goto b
z: *_i64(a,uint32(b)+8)=0
bu=1
c3=Fn13743(m,b+8,bu,0)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
c5= *_i32(a,uint32(b)+8)
c6=91
*_u8(a,uint32(c5+20))=uint8(c6)
c7= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c7)+16)=1
c8=Fn4381(m,l0+16,b+8)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
av= *_i32(a,uint32(b)+8)
if av!=0{goto E
}
ax=bu
F:dc=Fn13743(m,b+8,ax,0)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
de= *_i32(a,uint32(b)+8)
bv=de
ac=ax
G:df=93
*_u8(a,uint32(bv+ac+19))=uint8(df)
A= *_i32(a,uint32(b)+8)
*_i32(a,uint32(A)+16)=ac
dg= *(*int32)(unsafe.Add(a,_consts[6]))
if dg!=0{goto H
}
ad=0
*_u8(a,uint32(ac+A)+20)=uint8(ad)
e= *_i32(a,uint32(b)+8)
if e==ad{R=ad
goto d
}
r= *_i32(a,uint32(e)+16)
dk= *_i32(a,uint32(b)+12)
if uint32(dk)<=uint32(r){goto I
}
dl=int32(*_u8(a,uint32(e)+4))
if dl&64!=0{goto i
}
dm= *_i32(a,uint32(e))
if dm!=1{goto i
}
Q=Fn11467(m,e,1,r,24)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
*_i64(a,uint32(Q)+8)=0
*_i32(a,uint32(Q)+16)=r
do= *_i32(a,uint32(Q)+4)
*_i32(a,uint32(Q)+4)=do& -513
R=Q
d: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=R
s=ad
goto b
y:bL=0
*_i64(a,uint32(b)+8)=bL
X= *_i32(a,uint32(l0)+16)
ck=m.G0
G=128
c=ck-G
m.G0=c
C=base.I64_extend_i32_u(int32(uint32(X)>>24))
if C!=bL{goto J
}
cn=48
*_u8(a,uint32(c))=uint8(cn)
an=1
K:aT=c+an
cr=46
*_u8(a,uint32(aT))=uint8(cr)
D=base.I64_extend_i32_u(int32(uint32(X)>>16)&255)
u=aT+1
I=127-an
if D!=0{goto L
}
if I==0{goto M
}
cu=48
*_u8(a,uint32(u))=uint8(cu)
ap=1
j:a3=ap+u
cy=46
*_u8(a,uint32(a3))=uint8(cy)
E=base.I64_extend_i32_u(int32(uint32(X)>>8)&255)
o=a3+1
a4=c+128
K=a4-o
if E!=0{goto N
}
if K==0{goto O
}
cB=48
*_u8(a,uint32(o))=uint8(cB)
ar=1
k:be=ar+o
cF=46
*_u8(a,uint32(be))=uint8(cF)
F=base.I64_extend_i32_u(X&255)
p=be+1
N=a4-p
if F!=0{goto P
}
if N==0{goto Q
}
cI=48
*_u8(a,uint32(p))=uint8(cI)
at=1
l:bo=at+p
cM=0
*_u8(a,uint32(bo))=uint8(cM)
cN=Fn9718(m,c,bo-c,b+8)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
m.G0=c+128
l= *_i32(a,uint32(b)+8)
cP= *(*int32)(unsafe.Add(a,_consts[6]))
if cP!=0{goto R
}
if l!=0{goto S
}
c2= *(*int32)(unsafe.Add(a,_consts[1]))
z=c2
c: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=z
goto e
m:an=aS
goto K
n:if h!=t+aN{goto T
}
U:aS=h
goto m
V:aO=h-1
bQ=10
bR=base.I64_div_u_s(ae,bQ)
co=int32(*_u8(a,uint32(base.I32_wrap_i64(ae-bR*bQ))+uint32(_consts[21])))
*_u8(a,uint32(c+aO))=uint8(co)
am=aO
bS=bR
goto n
J:t=base.I32_wrap_i64(int64(uint64(C)>>63))
aK=t
ay=C
W:H=aK+1
dO=base.I64_div_s(ay,int64(10))
if 19<=uint64(ay+9){aK=H
ay=dO
goto W
}
bM=C>>63
az=C^bM-bM
if uint32(G)<uint32(H){goto X
}
h=H
ae=az
Y:if C<0{goto Z
}
aa:cm=0
*_u8(a,uint32(c+h))=uint8(cm)
if h==t{aS=t
goto m
}
aN=1
if(h-t)&aN!=0{goto V
}
am=h
bS=ae
goto n
X:if G!=H{goto ab
}
bP=az
ac:h=G
ae=bP
goto Y
ab:bN=az
aL=G
ad:bO=base.I64_div_u_s(bN,int64(10))
aM=aL+1
if H!=aM{bN=bO
aL=aM
goto ad
}
bP=bO
goto ac
Z:cl=45
*_u8(a,uint32(c))=uint8(cl)
goto aa
T:af=bS
aP=t-am
Y=c+am-2
ae:aA=10
bT=base.I64_div_u_s(af,aA)
dP=base.I64_rem_u_s(bT,aA)
cp=int32(*_u8(a,uint32(base.I32_wrap_i64(dP))+uint32(_consts[21])))
*_u8(a,uint32(Y))=uint8(cp)
cq=int32(*_u8(a,uint32(base.I32_wrap_i64(af-bT*aA))+uint32(_consts[21])))
*_u8(a,uint32(Y+1))=uint8(cq)
aQ=2
dQ=base.I64_div_u_s(af,int64(100))
aR=aP+aQ
if aR!=0{af=dQ
aP=aR
Y=Y-aQ
goto ae
}
goto U
o:ap=a2
goto j
p:if i!=v+aX{goto af
}
ag:a2=i
goto o
ah:aY=i-1
bY=10
bZ=base.I64_div_u_s(ag,bY)
cv=int32(*_u8(a,uint32(base.I32_wrap_i64(ag-bZ*bY))+uint32(_consts[21])))
*_u8(a,uint32(u+aY))=uint8(cv)
ao=aY
b0=bZ
goto p
L:v=base.I32_wrap_i64(int64(uint64(D)>>63))
aU=v
aB=D
ai:J=aU+1
dR=base.I64_div_s(aB,int64(10))
if 19<=uint64(aB+9){aU=J
aB=dR
goto ai
}
bU=D>>63
aC=D^bU-bU
if uint32(I)<uint32(J){goto aj
}
i=J
ag=aC
ak:if D<0{goto al
}
am:ct=0
*_u8(a,uint32(u+i))=uint8(ct)
if i==v{a2=v
goto o
}
aX=1
if(i-v)&aX!=0{goto ah
}
ao=i
b0=ag
goto p
aj:if I!=J{goto an
}
bX=aC
ao:i=I
ag=bX
goto ak
an:bV=aC
aV=I
ap:bW=base.I64_div_u_s(bV,int64(10))
aW=aV+1
if J!=aW{bV=bW
aV=aW
goto ap
}
bX=bW
goto ao
al:cs=45
*_u8(a,uint32(u))=uint8(cs)
goto am
M:ap=0
goto j
af:ah=b0
aZ=v-ao
Z=u+ao-2
aq:aD=10
b1=base.I64_div_u_s(ah,aD)
dS=base.I64_rem_u_s(b1,aD)
cw=int32(*_u8(a,uint32(base.I32_wrap_i64(dS))+uint32(_consts[21])))
*_u8(a,uint32(Z))=uint8(cw)
cx=int32(*_u8(a,uint32(base.I32_wrap_i64(ah-b1*aD))+uint32(_consts[21])))
*_u8(a,uint32(Z+1))=uint8(cx)
a0=2
dT=base.I64_div_u_s(ah,int64(100))
a1=aZ+a0
if a1!=0{ah=dT
aZ=a1
Z=Z-a0
goto aq
}
goto ag
q:ar=bd
goto k
r:if j!=w+a8{goto ar
}
as:bd=j
goto q
at:a9=j-1
b6=10
b7=base.I64_div_u_s(ai,b6)
cC=int32(*_u8(a,uint32(base.I32_wrap_i64(ai-b7*b6))+uint32(_consts[21])))
*_u8(a,uint32(o+a9))=uint8(cC)
aq=a9
b8=b7
goto r
N:w=base.I32_wrap_i64(int64(uint64(E)>>63))
a5=w
aE=E
au:L=a5+1
dU=base.I64_div_s(aE,int64(10))
if 19<=uint64(aE+9){a5=L
aE=dU
goto au
}
b2=E>>63
aF=E^b2-b2
if uint32(K)<uint32(L){goto av
}
j=L
ai=aF
aw:if E<0{goto ax
}
ay:cA=0
*_u8(a,uint32(o+j))=uint8(cA)
if j==w{bd=w
goto q
}
a8=1
if(j-w)&a8!=0{goto at
}
aq=j
b8=ai
goto r
av:if K!=L{goto az
}
b5=aF
aA:j=K
ai=b5
goto aw
az:b3=aF
a6=K
aB:b4=base.I64_div_u_s(b3,int64(10))
a7=a6+1
if L!=a7{b3=b4
a6=a7
goto aB
}
b5=b4
goto aA
ax:cz=45
*_u8(a,uint32(o))=uint8(cz)
goto ay
O:ar=0
goto k
ar:aj=b8
ba=w-aq
aa=o+aq-2
aC:aG=10
b9=base.I64_div_u_s(aj,aG)
dV=base.I64_rem_u_s(b9,aG)
cD=int32(*_u8(a,uint32(base.I32_wrap_i64(dV))+uint32(_consts[21])))
*_u8(a,uint32(aa))=uint8(cD)
cE=int32(*_u8(a,uint32(base.I32_wrap_i64(aj-b9*aG))+uint32(_consts[21])))
*_u8(a,uint32(aa+1))=uint8(cE)
bb=2
dW=base.I64_div_u_s(aj,int64(100))
bc=ba+bb
if bc!=0{aj=dW
ba=bc
aa=aa-bb
goto aC
}
goto as
s:at=bn
goto l
t:if k!=x+bi{goto aD
}
aE:bn=k
goto s
aF:bj=k-1
ce=10
cf=base.I64_div_u_s(ak,ce)
cJ=int32(*_u8(a,uint32(base.I32_wrap_i64(ak-cf*ce))+uint32(_consts[21])))
*_u8(a,uint32(p+bj))=uint8(cJ)
as=bj
cg=cf
goto t
P:x=base.I32_wrap_i64(int64(uint64(F)>>63))
bf=x
aH=F
aG:O=bf+1
dX=base.I64_div_s(aH,int64(10))
if 19<=uint64(aH+9){bf=O
aH=dX
goto aG
}
ca=F>>63
aI=F^ca-ca
if uint32(N)<uint32(O){goto aH
}
k=O
ak=aI
aI:if F<0{goto aJ
}
aK:cH=0
*_u8(a,uint32(p+k))=uint8(cH)
if k==x{bn=x
goto s
}
bi=1
if(k-x)&bi!=0{goto aF
}
as=k
cg=ak
goto t
aH:if N!=O{goto aL
}
cd=aI
aM:k=N
ak=cd
goto aI
aL:cb=aI
bg=N
aN:cc=base.I64_div_u_s(cb,int64(10))
bh=bg+1
if O!=bh{cb=cc
bg=bh
goto aN
}
cd=cc
goto aM
aJ:cG=45
*_u8(a,uint32(p))=uint8(cG)
goto aK
Q:at=0
goto l
aD:al=cg
bk=x-as
ab=p+as-2
aO:aJ=10
ch=base.I64_div_u_s(al,aJ)
dY=base.I64_rem_u_s(ch,aJ)
cK=int32(*_u8(a,uint32(base.I32_wrap_i64(dY))+uint32(_consts[21])))
*_u8(a,uint32(ab))=uint8(cK)
cL=int32(*_u8(a,uint32(base.I32_wrap_i64(al-ch*aJ))+uint32(_consts[21])))
*_u8(a,uint32(ab+1))=uint8(cL)
bl=2
dZ=base.I64_div_u_s(al,int64(100))
bm=bk+bl
if bm!=0{al=dZ
bk=bm
ab=ab-bl
goto aO
}
goto aE
a:return 0
R:if l==0{goto f
}
cQ=int32(*_u8(a,uint32(l)+4))
if cQ&64!=0{goto f
}
cR= *_i32(a,uint32(l))
bp=cR-1
*_i32(a,uint32(l))=bp
if bp!=0{goto f
}
Fn11415(m,l)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
f:s= -1
goto b
S:au=0
cT= *_i32(a,uint32(l)+16)
*_u8(a,uint32(l+cT)+20)=uint8(au)
d= *_i32(a,uint32(b)+8)
if d==au{z=au
goto c
}
q= *_i32(a,uint32(d)+16)
cU= *_i32(a,uint32(b)+12)
if uint32(cU)<=uint32(q){goto aP
}
cV=int32(*_u8(a,uint32(d)+4))
if cV&64!=0{goto u
}
cW= *_i32(a,uint32(d))
if cW!=1{goto u
}
P=Fn11467(m,d,1,q,24)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
*_i64(a,uint32(P)+8)=0
*_i32(a,uint32(P)+16)=q
cY= *_i32(a,uint32(P)+4)
*_i32(a,uint32(P)+4)=cY& -513
z=P
goto c
aP:z=d
goto c
u:y=Fn11462(m,(q+28)&-8)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
*_i32(a,uint32(y)+16)=q
*_i64(a,uint32(y))=94489280513
*_i64(a,uint32(y)+8)=0
bq= *_i32(a,uint32(d)+16)
if uint32(q)<uint32(bq){goto aQ
}
br=bq
aR:bs=br+1
if bs!=0{goto aS
}
aT:c0=int32(*_u8(a,uint32(d)+4))
if c0&64!=0{z=y
goto c
}
c1= *_i32(a,uint32(d))
*_i32(a,uint32(d))=c1-1
z=y
goto c
aQ:br=q
goto aR
aS:bt=20
base.MemoryCopy(m,y+bt,d+bt,bs)
goto aT
E:da= *_i32(a,uint32(av)+16)
aw=da+1
db= *_i32(a,uint32(b)+12)
if uint32(aw)<uint32(db){bv=av
ac=aw
goto G
}
ax=aw
goto F
H:dh=int32(*_u8(a,uint32(A)+4))
if dh&64!=0{goto v
}
di= *_i32(a,uint32(A))
bw=di-1
*_i32(a,uint32(A))=bw
if bw!=0{goto v
}
Fn11415(m,A)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
v:s= -1
goto b
I:R=e
goto d
i:B=Fn11462(m,(r+28)&-8)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
*_i32(a,uint32(B)+16)=r
*_i64(a,uint32(B))=94489280513
*_i64(a,uint32(B)+8)=0
bx= *_i32(a,uint32(e)+16)
if uint32(r)<uint32(bx){goto aU
}
by=bx
aV:bz=by+1
if bz!=0{goto aW
}
aX:dq=int32(*_u8(a,uint32(e)+4))
if dq&64!=0{R=B
goto d
}
dr= *_i32(a,uint32(e))
*_i32(a,uint32(e))=dr-1
R=B
goto d
aU:by=r
goto aV
aW:bA=20
base.MemoryCopy(m,B+bA,e+bA,bz)
goto aX
B: *_i64(a,uint32(b)+8)=0
dt=Fn4379(m,28081712,l0+12,b+8)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
dv=28081712
bB=0
*(*int32)(unsafe.Add(a,_consts[16]))=bB
*(*uint16)(unsafe.Add(a,_consts[17]))=uint16(bB)
bC= *(*int32)(unsafe.Add(a,_consts[18]))
*(*int32)(unsafe.Add(a,_consts[19]))=bC
*(*int32)(unsafe.Add(a,_consts[20]))=bC
n= *_i32(a,uint32(b)+8)
dw= *(*int32)(unsafe.Add(a,_consts[6]))
if dw!=0{goto aY
}
if n!=0{goto aZ
}
dK= *(*int32)(unsafe.Add(a,_consts[1]))
U=dK
g: *_i32(a,uint32(l2))=U
dL= *_i32(a,uint32(U)+4)
if dL&64!=0{goto a0
}
bI=262
a1: *_i32(a,uint32(l2)+8)=bI
goto e
aY:if n==0{goto h
}
dx=int32(*_u8(a,uint32(n)+4))
if dx&64!=0{goto h
}
dy= *_i32(a,uint32(n))
bD=dy-1
*_i32(a,uint32(n))=bD
if bD!=0{goto h
}
Fn11415(m,n)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
h:s= -1
goto b
aZ:dA= *_i32(a,uint32(n)+16)
dB=0
*_u8(a,uint32(n+dA)+20)=uint8(dB)
f= *_i32(a,uint32(b)+8)
g= *_i32(a,uint32(f)+16)
dC= *_i32(a,uint32(b)+12)
if uint32(dC)<=uint32(g){goto a2
}
dD=int32(*_u8(a,uint32(f)+4))
if dD&64!=0{goto w
}
dE= *_i32(a,uint32(f))
if dE!=1{goto w
}
S=Fn11467(m,f,1,g,24)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
*_i64(a,uint32(S)+8)=0
*_i32(a,uint32(S)+16)=g
dG= *_i32(a,uint32(S)+4)
*_i32(a,uint32(S)+4)=dG& -513
*_i32(a,uint32(b)+12)=g
U=S
goto g
a2:U=f
goto g
w:T=Fn11462(m,(g+28)&-8)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
*_i32(a,uint32(T)+16)=g
*_i64(a,uint32(T))=94489280513
*_i64(a,uint32(T)+8)=0
bE= *_i32(a,uint32(f)+16)
if uint32(g)<uint32(bE){goto a3
}
bF=bE
a4:bG=bF+1
if bG!=0{goto a5
}
a6:dI=int32(*_u8(a,uint32(f)+4))
if dI&64==0{goto a7
}
a8: *_i32(a,uint32(b)+12)=g
U=T
goto g
a3:bF=g
goto a4
a5:bH=20
base.MemoryCopy(m,T+bH,f+bH,bG)
goto a6
a7:dJ= *_i32(a,uint32(f))
*_i32(a,uint32(f))=dJ-1
goto a8
a0:bI=6
goto a1
C:base.MemoryCopy(m,bJ,dM,V)
goto D
}
func Fn11074(m*base.Module)int32{a:=m.M
var Z,aH,aI,aJ,b,aK,aL,aM,aN,z,aO,n,d,A,aP,B int32
var C,aQ,aa,ab,D,g,E,h,F,aR,aS,G,ac,ad,ae,s int32
var t,aT,aU,aV,af,H,aW,I,aX,ag,J,K,aY,c,i,ah int32
var o,aZ,a0,ai,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc int32
var aj,L,bd,u,be,N,bf,bg,O,f,bh,p,bi,bj,ak,bk int32
var bl,bm,bn,j,bo,al,bp,bq,br,bs,am,an,bt,bu,P,bv int32
var bw,ao,bx,by,ap,bz,bA,bB,bC,bD,bE,bF,aq,Q,bG,q int32
var e,R,bH,S,T,bI,ar,as,U,k,V,l,W,bJ,bK,X int32
var at,au,av,v,w,bL,bM,bN,aw,ax,bO,ay,Y,bP,az,aA int32
var bQ,aB,x,aC,bR,bS,bT,bU,bV,bW,bX,bY,bZ,r,aD,b0 int32
var y,b1,aE,b2 int32
var b3,b4,b5,aF,aG,b6,b7,b8,b9 int64
_,_,_=a9,ba,bb
Z=0
aH=m.G0
aI=m.G4
if aH-aI<65536{goto p
}
aJ=m.G0
b=aJ-320
m.G0=b
aK=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
if aK!=0{y=Z
goto c
}
aL=int32(*(*uint8)(unsafe.Add(a,_consts[23])))
if aL&1!=0{y=Z
goto c
}
aM=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
if aM==0{goto h
}
aN= *(*int32)(unsafe.Add(a,_consts[25]))
if aN==0{goto h
}
z= *(*int32)(unsafe.Add(a,_consts[26]))
if z==0{goto q
}
aO=Fn37997(m,z)
a=m.M
n=z
d=aO
r:A= *(*int32)(unsafe.Add(a,_consts[27]))
if A==0{goto s
}
aP=Fn37997(m,A)
a=m.M
B=A
C=aP
t:aQ=int32(*_u8(a,uint32(B)))
if aQ==0{goto i
}
aa=9436952
ab=int32(*_u8(a,uint32(n)))
if ab!=0{goto u
}
ae=aa
v:s=ae
t=0
d:aT=Fn37838(m,t)
a=m.M
aU=int32(*_u8(a,uint32(s)))
aV=Fn37838(m,aU)
a=m.M
if aT-aV!=0{goto i
}
af=d+C
H=Fn11462(m,af+11)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if d!=0{goto w
}
x:I=d+H
aX=int32(*(*uint16)(unsafe.Add(a,_consts[28])))
*_u16(a,uint32(I)+8)=uint16(aX)
b3= *(*int64)(unsafe.Add(a,_consts[29]))
*_i64(a,uint32(I))=b3
ag=C+1
if ag!=0{goto y
}
z:c=af+10
i=H
j:if i==0{goto k
}
if c==0{goto k
}
*(*int32)(unsafe.Add(a,_consts[30]))=i
ah=c+14
*_i32(a,uint32(b)+52)=ah
if 4294967282<=uint32(c){goto A
}
if ah== -1{goto B
}
o=Fn11462(m,c+15)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
b4= *(*int64)(unsafe.Add(a,_consts[31]))
*_i64(a,uint32(o)+6)=b4
b5= *(*int64)(unsafe.Add(a,_consts[32]))
*_i64(a,uint32(o))=b5
if c!=0{goto C
}
D:a0=0
*_u8(a,uint32(c+o+14))=uint8(a0)
*_i32(a,uint32(b)+48)=o
ai= *(*int32)(unsafe.Add(a,_consts[33]))
if ai!=0{goto E
}
F:Fn13516(m,28087216,b+48)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
l:a7=0
*(*uint8)(unsafe.Add(a,_consts[24]))=uint8(a7)
h:a8= *(*int32)(unsafe.Add(a,_consts[34]))
if a8==0{goto b
}
a9=28087512
aF= *(*int64)(unsafe.Add(a,_consts[34]))
aG=0
*(*int64)(unsafe.Add(a,_consts[34]))=aG
ba=28087520
b6= *(*int64)(unsafe.Add(a,_consts[35]))
*(*int64)(unsafe.Add(a,_consts[35]))=aG
bb=28087528
bc= *(*int32)(unsafe.Add(a,_consts[36]))
aj=0
*(*int32)(unsafe.Add(a,_consts[36]))=aj
*_i32(a,uint32(b)+64)=bc
*_i64(a,uint32(b)+56)=b6
*_i64(a,uint32(b)+48)=aF
L=base.I32_wrap_i64(aF)
bd=int32(*_u8(a,uint32(L)+6))
if bd&4==aj{goto G
}
u=Fn11446(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
base.MemoryCopy(m,u,L,int32(156))
N= *_i32(a,uint32(u)+8)
bf=int32(*_u8(a,uint32(N)+4))
if bf&64!=0{O=u
goto m
}
bg= *_i32(a,uint32(N))
*_i32(a,uint32(N))=bg+1
O=u
m:f= *_i32(a,uint32(b)+60)
bh= *_i32(a,uint32(b)+56)
p=0
Fn12023(m,O,f,bh,p,p,p,p,p)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if f==0{goto e
}
bj= *_i32(a,uint32(f))
ak=bj-1
*_i32(a,uint32(f))=ak
if ak==0{goto H
}
bl= *_i32(a,uint32(f)+4)
if bl&-1008!=0{goto e
}
Fn13207(m,f)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
e:Fn11603(m,b+48)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
j= *_i32(a,uint32(b)+64)
if j==0{goto b
}
bo= *_i32(a,uint32(j))
al=bo-1
*_i32(a,uint32(j))=al
if al==0{goto I
}
bq= *_i32(a,uint32(j)+4)
if bq&-1008!=0{goto b
}
Fn13207(m,j)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
b:bs=1
*(*uint8)(unsafe.Add(a,_consts[22]))=uint8(bs)
am= *(*int32)(unsafe.Add(a,_consts[25]))
if am==0{goto n
}
an= -1
bt=m.T0[am].(func(*base.Module,int32)int32)(m,28087216)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
switch bt-1{case 0:goto J
case 1:goto n
case 2:goto K
default:r=an
}
f:aD= *(*int32)(unsafe.Add(a,_consts[37]))
if aD==0{y=r
goto c
}
Fn11415(m,aD)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[37]))=0
y=r
c:m.G0=b+320
return y
p:base.Wasm_trap_unreachable()
for{}
B:aE=1
*_i32(a,uint32(b)+24)=aE
*_i64(a,uint32(b)+16)= -4294967295
Fn13872(m,aE,9513995,b+16)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
A: *_i32(a,uint32(b)+8)=c
*_i64(a,uint32(b))=60129542145
Fn13872(m,1,9513995,b)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
q:n=8792238
d=9
goto r
s:B=9370927
C=5
goto t
i:J=d+1
K=Fn11462(m,J)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if J==0{c=d
i=K
goto j
}
base.MemoryCopy(m,K,n,J)
c=d
i=K
goto j
u:D=n+1
g=aa
E=4
h=ab
L:F=int32(*_u8(a,uint32(g)))
if F==0{s=g
t=h
goto d
}
if E==0{s=g
t=h
goto d
}
if h!=F{goto M
}
N:G=1
ac=g+G
ad=int32(*_u8(a,uint32(D)))
if ad!=0{D=D+G
g=ac
E=E-G
h=ad
goto L
}
ae=ac
goto v
M:aR=Fn37838(m,h)
a=m.M
aS=Fn37838(m,F)
a=m.M
if aR!=aS{s=g
t=h
goto d
}
goto N
a:return 0
w:base.MemoryCopy(m,H,n,d)
goto x
y:base.MemoryCopy(m,I+10,B,ag)
goto z
k:Fn11415(m,i)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto l
C:base.MemoryCopy(m,o+14,i,c)
goto D
O:a4= *_i32(a,uint32(b)+48)
Fn11415(m,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto l
E:a1=m.T0[ai].(func(*base.Module,int32,int32,int32)int32)(m,b+48,1,28087216)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1&1==0{goto O
}
goto F
G:O=L
goto m
H:Fn13596(m,f)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto e
I:Fn13596(m,j)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto b
K:bZ=0
*(*uint8)(unsafe.Add(a,_consts[22]))=uint8(bZ)
r=an
goto f
n:P= *(*int32)(unsafe.Add(a,_consts[37]))
if P!=0{goto P
}
bw= *(*int32)(unsafe.Add(a,_consts[38]))
*_i32(a,uint32(b)+32)=bw
ao=b+48
*_i32(a,uint32(b)+312)=ao
bx=Fn11086(m,ao,255,9176607,b+32)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
ap=bx
Q: *_i32(a,uint32(b)+316)=ap
bz= *(*int32)(unsafe.Add(a,_consts[39]))
bA= *(*int32)(unsafe.Add(a,_consts[40]))
m.T0[bA].(func(*base.Module,int32,int32))(m,b+312,bz)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *(*int32)(unsafe.Add(a,_consts[40]))
bD= *(*int32)(unsafe.Add(a,_consts[39]))
Fn13523(m,28087216,bC,bD)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
if bF!=0{goto R
}
S:bW= *(*int32)(unsafe.Add(a,_consts[39]))
bX= *(*int32)(unsafe.Add(a,_consts[40]))
m.T0[bX].(func(*base.Module,int32,int32))(m,0,bW)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
r=0
goto f
J:r=0
goto f
P: *_i32(a,uint32(b)+312)=P
bv=Fn37997(m,P)
a=m.M
ap=bv
goto Q
R:aq=b+48
Q= *(*int32)(unsafe.Add(a,_consts[26]))
if Q==0{goto T
}
bG=Fn37997(m,Q)
a=m.M
q=Q
e=bG
U:R= *(*int32)(unsafe.Add(a,_consts[27]))
if R==0{goto V
}
bH=Fn37997(m,R)
a=m.M
S=R
T=bH
W:bI=int32(*_u8(a,uint32(S)))
if bI==0{goto o
}
ar=9436952
as=int32(*_u8(a,uint32(q)))
if as!=0{goto X
}
av=ar
Y:v=av
w=0
g:bL=Fn37838(m,w)
a=m.M
bM=int32(*_u8(a,uint32(v)))
bN=Fn37838(m,bM)
a=m.M
if bL-bN!=0{goto o
}
aw=T+e
ax=Fn11462(m,aw+25)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
ay=ax+14
if e!=0{goto Z
}
aa:Y=e+ay
bP=int32(*(*uint16)(unsafe.Add(a,_consts[28])))
*_u16(a,uint32(Y)+8)=uint16(bP)
b7= *(*int64)(unsafe.Add(a,_consts[29]))
*_i64(a,uint32(Y))=b7
az=T+1
if az!=0{goto ab
}
ac:x=ax
aC=aw+24
ad: *_i32(a,uint32(aq)+4)=aC
*_i32(a,uint32(aq))=x
b8= *(*int64)(unsafe.Add(a,_consts[32]))
*_i64(a,uint32(x))=b8
b9= *(*int64)(unsafe.Add(a,_consts[31]))
*_i64(a,uint32(x)+6)=b9
bR= *(*int32)(unsafe.Add(a,_consts[39]))
bS= *(*int32)(unsafe.Add(a,_consts[40]))
m.T0[bS].(func(*base.Module,int32,int32))(m,b+48,bR)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *_i32(a,uint32(b)+48)
Fn11415(m,bU)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto S
T:q=8792238
e=9
goto U
V:S=9370927
T=5
goto W
o:aA=Fn11462(m,e+15)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
aB=e+1
if aB!=0{goto ae
}
af:x=aA
aC=e+14
goto ad
X:U=q+1
k=ar
V=4
l=as
ag:W=int32(*_u8(a,uint32(k)))
if W==0{v=k
w=l
goto g
}
if V==0{v=k
w=l
goto g
}
if l!=W{goto ah
}
ai:X=1
at=k+X
au=int32(*_u8(a,uint32(U)))
if au!=0{U=U+X
k=at
V=V-X
l=au
goto ag
}
av=at
goto Y
ah:bJ=Fn37838(m,l)
a=m.M
bK=Fn37838(m,W)
a=m.M
if bJ!=bK{v=k
w=l
goto g
}
goto ai
Z:base.MemoryCopy(m,ay,q,e)
goto aa
ab:base.MemoryCopy(m,Y+10,S,az)
goto ac
ae:base.MemoryCopy(m,aA+14,q,aB)
goto af
}
func Fn11417(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var az,aA,aB,aC,aD,s,N,aE,h,j,O,aF,aG,P,Q,R int32
var aH,S,aI,aJ,aK,aL,aM,T,U,aN,aO,aP,V,k,l,aQ int32
var aR,W,X,t,aS,aT,n,Y,aU,aV,aW,aX,i,u,Z,v int32
var c,w,aa,x,ab,ac,ad,ae,af,ag,e,aY,aZ,y,ah,z int32
var a0,A,a1,a2,ai,a3,B,C,a4,a5,a6,D,aj,f,a7,a8 int32
var E,ak,F,a9,G,ba,bb,bc,o,al,p,am,bd,d,an,be int32
var H,ao,I,ap,q,bf,aq,bg,ar,b,J,as,bh,at,bi,bj int32
var au,g,bk,K,av,L,aw,r,bl,bm,bn,bo,bp,bq,br,bs int32
var bt,bu,bv,bw,bx int32
var by,ax,bz float64
var ay int64
az=m.G0
aA=m.G4
if az-aA<65536{goto f
}
aB=m.G0
m.G0=aB-32
aC= *_i32(a,uint32(l0))
if aC!=0{goto g
}
V= *_i32(a,uint32(l0)+176)
*_i32(a,uint32(l0)+176)=0
if V!=0{goto h
}
i:n= *_i32(a,uint32(l0)+180)
Y= *_i32(a,uint32(n)+4)
if Y!=n{goto j
}
k:if l1!=0{goto l
}
by= *_f64(a,uint32(l0)+200)
a6= *_i32(a,uint32(l0)+192)
ax=base.F64_mul(base.F64_add(by,base.F64_convert_i32_s(a6)),float64(0.5))
*_f64(a,uint32(l0)+200)=ax
D= *_i32(a,uint32(l0)+196)
if base.F64_gt(base.F64_add(base.F64_convert_i32_s(D),float64(0.9)),ax)==0{p=D
goto c
}
aj= *_i32(a,uint32(l0)+184)
if aj==0{p=D
goto c
}
f=aj
m:a7= *_i32(a,uint32(f)+12)
a8= *_i32(a,uint32(l0)+16)
E=a7^(a8^(f+12))
ak=8
F=int32(uint32((E^base.I32_rotr(E,int32(16)))&-16711936)>>(uint(ak)%32))^base.I32_rotr(E,ak)
if F&2097151!=0{goto n
}
a9= *_i32(a,uint32(f)+4)
if a9!=F{goto o
}
*_i32(a,uint32(l0)+184)=F
G= *_i32(a,uint32(l0)+4)
if G!=0{goto p
}
Fn38023(m,f)
a=m.M
q:bc= *_i32(a,uint32(l0)+196)
o=bc-1
*_i32(a,uint32(l0)+196)=o
bz= *_f64(a,uint32(l0)+200)
if base.F64_lt(bz,base.F64_add(base.F64_convert_i32_s(o),float64(0.9)))==0{p=o
goto c
}
al= *_i32(a,uint32(l0)+184)
if al!=0{f=al
goto m
}
p=o
c:am= *_i32(a,uint32(l0)+184)
if am!=0{goto r
}
ar=p
s:ay=0
*_i64(a,uint32(l0)+8)=ay
b= *_i32(a,uint32(l0)+180)
J=0
*_i32(a,uint32(b)+24)=J
*_i64(a,uint32(b)+16)=4294967807
*_i32(a,uint32(b))=b- -64
*_i32(a,uint32(b)+8)=b
*_i32(a,uint32(b)+4)=b
base.MemoryFill(m,l0+20,J,int32(120))
*_i64(a,uint32(l0)+208)=ay
*_i64(a,uint32(l0)+188)=4294967297
as=ar<<21+2097152
*_i32(a,uint32(l0)+144)=as
*_i32(a,uint32(l0)+140)=as
base.MemoryFill(m,b+368,J,int32(2112))
*_i32(a,uint32(b)+432)=1073741825
*_i64(a,uint32(b)+368)=1
bh= *_i32(a,uint32(l0)+16)
at=l0+16
bi= *(*int32)(unsafe.Add(a,_consts[41]))
m.T0[bi].(func(*base.Module,int32,int32,int32))(m,l0+256,at,4)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
au= *_i32(a,uint32(l0)+184)
if au==0{goto b
}
g=au
t:bk= *_i32(a,uint32(g)+12)
K=bh^bk
av=g+12
L=K^av
aw=8
r=int32(uint32((L^base.I32_rotr(L,int32(16)))&-16711936)>>(uint(aw)%32))^base.I32_rotr(L,aw)
if r&2097151!=0{goto u
}
bl= *_i32(a,uint32(g)+4)
if bl!=r{goto v
}
*_i32(a,uint32(g)+4)=r
bm= *_i32(a,uint32(at))
*_i32(a,uint32(g)+12)=bm^K
if K!=av{g=r
goto t
}
b:bx=m.G0
m.G0=bx+32
return
f:base.Wasm_trap_unreachable()
for{}
v:Fn11412(m,9034478)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
u:Fn11412(m,9034478)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
w:Fn11412(m,9034478)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
x:Fn11412(m,9034478)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
o:Fn11412(m,9034478)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n:Fn11412(m,9034478)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
y:Fn11412(m,9034478)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
z:Fn11412(m,9034478)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
A:Fn11412(m,9034478)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:Fn11412(m,9034478)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:aD= *_i32(a,uint32(l0)+216)
if aD==8637{goto B
}
C:U= *_i32(a,uint32(l0)+232)
if l1!=0{goto D
}
E:if U==0{goto b
}
m.T0[U].(func(*base.Module,int32,int32))(m,l1,l2)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
B:if l2==0{goto e
}
s= *_i32(a,uint32(l0)+236)
N= *_i32(a,uint32(s)+20)
if N==0{goto e
}
aE= *_i32(a,uint32(s)+16)
h=aE
j=0
O=N
F:aF=int32(*_u8(a,uint32(s)+8))
if aF&4!=0{goto G
}
aG= *_i32(a,uint32(h)+16)
P=aG
Q=j
R=h+32
H:aH=int32(*_u8(a,uint32(h)+8))
if aH!=0{goto I
}
J:S=O-1
if S!=0{h=R
j=Q
O=S
goto F
}
e: *_i64(a,uint32(l0)+248)=0
aI= *_i32(a,uint32(l0)+236)
Fn13316(m,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if l1!=0{goto K
}
L:T=0
*_i32(a,uint32(l0)+140)=T
*_i32(a,uint32(l0)+8)=T
goto C
G:P=j
Q=j+1
R=h+16
goto H
I:Fn38023(m,P<<3)
a=m.M
goto J
a:return
K:aK= *_i32(a,uint32(l0)+236)
Fn13313(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l0)+236)
Fn38023(m,aM)
a=m.M
*_i32(a,uint32(l0)+220)=8638
goto L
D:aN= *_i32(a,uint32(l0)+220)
m.T0[aN].(func(*base.Module,int32))(m,l0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto E
h:k=V
M:l= *_i32(a,uint32(k)+4)
if l==0{goto d
}
aQ= *(*int32)(unsafe.Add(a,_consts[42]))
if(aQ-1)&l!=0{goto d
}
aR= *_i32(a,uint32(l0)+140)
if uint32(aR)<uint32(l){goto A
}
W= *_i32(a,uint32(k)+8)
X= *_i32(a,uint32(k))
t= *_i32(a,uint32(l0)+4)
if t!=0{goto N
}
Fn38023(m,X)
a=m.M
O:if W!=0{k=W
goto M
}
goto i
N:aS= *_i32(a,uint32(t)+4)
m.T0[aS].(func(*base.Module,int32,int32,int32))(m,t,X,l)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto O
j:aU= *_i32(a,uint32(l0)+196)
aV= *_i32(a,uint32(l0)+188)
aW= *_i32(a,uint32(l0)+184)
aX= *_i32(a,uint32(l0)+16)
u=aW
v=aU
w=Y
x=aV
i=u
Z=v
c=w
aa=x
P:ab= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=i
ac=8
*_i32(a,uint32(c)+12)=aX^(c+12)^(int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(ac)%32))^base.I32_rotr(i,ac))
ad=1
ae=Z+ad
af=aa-ad
if ab!=n{u=c
v=ae
w=ab
x=af
i=u
Z=v
c=w
aa=x
goto P
}
*_i32(a,uint32(l0)+196)=ae
*_i32(a,uint32(l0)+188)=af
*_i32(a,uint32(l0)+184)=c
goto k
l:ag= *_i32(a,uint32(l0)+184)
if ag!=0{goto Q
}
B=n
R:C= *_i32(a,uint32(l0)+4)
if C!=0{goto S
}
Fn38023(m,B)
a=m.M
goto b
Q:e=ag
T:aY= *_i32(a,uint32(e)+12)
aZ= *_i32(a,uint32(l0)+16)
y=aY^(aZ^(e+12))
ah=8
z=int32(uint32((y^base.I32_rotr(y,int32(16)))&-16711936)>>(uint(ah)%32))^base.I32_rotr(y,ah)
if z&2097151!=0{goto z
}
a0= *_i32(a,uint32(e)+4)
if a0!=z{goto y
}
*_i32(a,uint32(l0)+184)=z
A= *_i32(a,uint32(l0)+4)
if A!=0{goto U
}
Fn38023(m,e)
a=m.M
V:ai= *_i32(a,uint32(l0)+184)
if ai!=0{e=ai
goto T
}
a3= *_i32(a,uint32(l0)+180)
B=a3
goto R
U:a1= *_i32(a,uint32(A)+4)
m.T0[a1].(func(*base.Module,int32,int32,int32))(m,A,e,2097152)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto V
S:a4= *_i32(a,uint32(C)+4)
m.T0[a4].(func(*base.Module,int32,int32,int32))(m,C,B,2097152)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
p:ba= *_i32(a,uint32(G)+4)
m.T0[ba].(func(*base.Module,int32,int32,int32))(m,G,f,2097152)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto q
r:bd= *_i32(a,uint32(l0)+16)
d=am
an=bd
W:be= *_i32(a,uint32(d)+12)
H=an^be
ao=d+12
I=H^ao
ap=8
q=int32(uint32((I^base.I32_rotr(I,int32(16)))&-16711936)>>(uint(ap)%32))^base.I32_rotr(I,ap)
if q&2097151!=0{goto x
}
bf= *_i32(a,uint32(d)+4)
if bf!=q{goto w
}
base.MemoryFill(m,d,int32(0),int32(2480))
*_i32(a,uint32(d)+4)=q
aq= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(d)+12)=aq^H
if H!=ao{d=q
an=aq
goto W
}
bg= *_i32(a,uint32(l0)+196)
ar=bg
goto s
}
func Fn11455(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aP,aQ,aR,f,k,d,w,p,x,y,z,h,i,A,B,X int32
var Y,s,C,g,D,E,F,Z,aa,ab,G,ac,l,aS,ad,ae int32
var af,ag,ah,n,aT,aU,aV,H,ai,I,aW,aj,ak,aX,aY,J int32
var al,aZ,K,a0,a1,a2,am,L,an,N,O,ao,ap,aq,ar,a3 int32
var a4,a5,a6,a7,a8,as,a9,at,ba,bb,bc,au,bd,P,be,Q int32
var av,aw,c,ax,ay,az,bf,R,aA,bg,bh,bi,aB,b,e,j int32
var o,q,aC,bj,S,bk,bl,bm,bn,aD,aE,aF,r,T,t,aG int32
var aH,aI,U,aJ,aK,bo,bp,bq,br,bs,bt,bu int32
var bv,V,aL,u,aM,aN,v,bw,aO,W,bx int64
_,_=aS,a7
aP=m.G0
aQ=m.G4
if aP-aQ<65536{goto j
}
aR=m.G0
f=aR-32
m.G0=f
k= *_i32(a,uint32(l0)+180)
d=k
w=0
k:p= *_i32(a,uint32(d)+16)
if uint32(p)<uint32(l1){goto c
}
bv= *_i64(a,uint32(d)+368)
x= *_i32(a,uint32(d)+20)
y=0
z=d+376
V=bv
h= -1
i=512
l:if V!= -1{goto m
}
A=y
B=z
n:if A==448{goto o
}
X=A- -64
aL= *_i64(a,uint32(B))
Y=B+8
if aL== -1{A=X
B=Y
goto n
}
s=X
C=Y
u=aL
p:g=s+base.I32_wrap_i64(base.I64_ctz(u^-1))
aM=(u+1)&u
if aM!=0{goto q
}
D=C
E=s
r:F=E- -64
if base.B2i32(E!=448)&base.B2i32(uint32(F)<uint32(x))==0{goto s
}
aN= *_i64(a,uint32(D))
ab=D+8
if aN==0{D=ab
E=F
goto r
}
G=F
ac=ab
v=aN
t:l=base.I32_wrap_i64(base.I64_ctz(v))+(G-g)
if uint32(l1)<=uint32(l){goto u
}
af=h
ag=i
v:y=G
z=ac
V=v-1|v
h=af
i=ag
goto l
j:base.Wasm_trap_unreachable()
for{}
w:Fn11412(m,9034478)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
x:Fn11412(m,9034478)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
y:goto x
z:d=ah
w=w+1
goto k
d:Fn11422(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
A:Fn11421(m,l0,2097152)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
B:Fn11412(m,9034478)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
C:Fn11412(m,9034478)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
D:Fn11412(m,9034478)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:m.G0=f+32
return aK
b:if 7<uint32(l1){goto f
}
if uint32(w)<3{goto f
}
aC= *_i32(a,uint32(b)+4)
bj= *_i32(a,uint32(aC)+8)
if bj!=b{goto y
}
S= *_i32(a,uint32(b)+8)
bk= *_i32(a,uint32(S)+4)
if bk!=b{goto w
}
*_i32(a,uint32(S)+4)=aC
bl= *_i32(a,uint32(b)+4)
bm= *_i32(a,uint32(j)+4)
*_i32(a,uint32(b)+4)=bm
*_i32(a,uint32(bl)+8)=S
*_i32(a,uint32(j)+4)=b
*_i32(a,uint32(b)+8)=j
bn= *_i32(a,uint32(b)+4)
*_i32(a,uint32(bn)+8)=b
f: *_i32(a,uint32(b)+16)=q-l1
aD=b+368
if l1==1{goto E
}
aE=e&63
aF=6
r=int32(uint32(e)>>(uint(aF)%32))
T=l1+e-1
t=int32(uint32(T)>>(uint(aF)%32))
if r!=t{goto F
}
aO= -1
U=r
W=aO<<(uint(base.I64_extend_i32_u(aE))%64)&int64(uint64(aO)>>(uint(base.I64_extend_i32_u(T^-1))%64))
g: *_i32(a,uint32(b+e<<2)+432)=l1|1073741824
aJ=aD+U<<3
bx= *_i64(a,uint32(aJ))
*_i64(a,uint32(aJ))=bx|W
if e==o{goto G
}
H:aK=b+e<<12
goto e
c:ah= *_i32(a,uint32(d)+4)
if ah!=k{goto z
}
I:n= *_i32(a,uint32(l0)+184)
if n!=0{goto J
}
aj= *_i32(a,uint32(l0)+148)
ak= *_i32(a,uint32(l0)+140)
if base.B2i32(uint32(ak)<=uint32(aj))&base.B2i32(2097151<uint32(aj-ak))==0{goto K
}
L:L= *_i32(a,uint32(l0)+4)
if L==0{goto M
}
as=2097152
a9= *_i32(a,uint32(L))
at=m.T0[a9].(func(*base.Module,int32,int32,int32)int32)(m,L,as,as)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if at!=0{P=at
goto h
}
N:bb=Fn11416(m,l0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb==0{goto d
}
au=Fn11456(m,l0,2097152)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if au==0{goto d
}
P=au
h:be= *_i32(a,uint32(l0)+140)
Q=be+2097152
*_i32(a,uint32(l0)+140)=Q
av= *_i32(a,uint32(l0)+144)
if uint32(Q)<uint32(av){goto O
}
aw=Q
P: *_i32(a,uint32(l0)+144)=aw
c=P
Q:ax=1
ay= *_i32(a,uint32(l0)+188)
az=ay+ax
*_i32(a,uint32(l0)+188)=az
bf= *_i32(a,uint32(l0)+192)
if bf<=ay{goto R
}
S:R= *_i32(a,uint32(l0)+180)
*_i32(a,uint32(c)+4)=R
aA= *_i32(a,uint32(R)+8)
*_i32(a,uint32(aA)+4)=c
*_i32(a,uint32(c)+8)=aA
bg= *_i32(a,uint32(c)+4)
*_i32(a,uint32(bg)+8)=c
*_i32(a,uint32(c))=l0
*_i64(a,uint32(c)+16)=4294967807
*_i64(a,uint32(c)+368)=1
bh= *_i32(a,uint32(c)+8)
bi= *_i32(a,uint32(bh)+24)
*_i32(a,uint32(c)+432)=1073741825
aB=1
*_i32(a,uint32(c)+24)=bi+aB
b=c
e=aB
j=R
o=ax
q=511
goto b
m:s=y
C=z
u=V
goto p
o:if h<=0{goto c
}
b=d
e=h
j=k
o=x
q=p
goto b
q:G=s
ac=C
v=aM
goto t
s:Z=512-g
if uint32(Z)<uint32(l1){goto T
}
if!(uint32(i)<=uint32(Z)){aa=l1+g
*_i32(a,uint32(d)+20)=aa
b=d
e=g
j=k
o=aa
q=p
goto b
}
T: *_i32(a,uint32(d)+20)=g
if h<=0{goto c
}
b=d
e=h
j=k
o=g
q=p
goto b
u:if l1==l{b=d
e=g
j=k
o=x
q=p
goto b
}
aS=base.B2i32(uint32(l)<uint32(i))
if uint32(l)<uint32(i){goto U
}
ad=i
V:if uint32(l)<uint32(i){goto W
}
ae=h
X:af=ae
ag=ad
goto v
U:ad=l
goto V
W:ae=g
goto X
J:aT= *_i32(a,uint32(l0)+196)
*_i32(a,uint32(l0)+196)=aT-1
if n&2097151!=0{goto D
}
aU= *_i32(a,uint32(n)+12)
aV= *_i32(a,uint32(l0)+16)
H=aU^(aV^(n+12))
ai=8
I=int32(uint32((H^base.I32_rotr(H,int32(16)))&-16711936)>>(uint(ai)%32))^base.I32_rotr(H,ai)
if I&2097151!=0{goto C
}
aW= *_i32(a,uint32(n)+4)
if aW!=I{goto B
}
*_i32(a,uint32(l0)+184)=I
c=n
goto Q
K:aX=Fn11416(m,l0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
J= *_i32(a,uint32(l0)+148)
al=int32(*_u8(a,uint32(l0)+172))
aZ= *_i32(a,uint32(l0)+152)
K= *_i32(a,uint32(l0)+140)
if base.B2i32(al&1==0)&base.B2i32(uint32(aZ-K)<=2097151)!=0{goto A
}
if base.B2i32(2097151<uint32(J-K))&base.B2i32(uint32(K)<=uint32(J))==0{goto Y
}
Z:if aX!=0{goto I
}
goto L
a:return 0
Y:a0= *(*int32)(unsafe.Add(a,_consts[6]))
if a0!=0{goto aa
}
*_i32(a,uint32(f)+20)=2097152
*_i32(a,uint32(f)+16)=J
Fn11419(m,f+16)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=int32(*_u8(a,uint32(l0)+172))
am=a2
ab:if am&255!=0{aK=0
goto e
}
goto Z
aa:am=al
goto ab
M:an=2097152
N=Fn38027(m,an,an)
a=m.M
if N!=0{base.MemoryFill(m,N,int32(0),int32(2097152))
P=N
goto h
}
O= *(*int32)(unsafe.Add(a,_consts[43]))
ao= *(*int32)(unsafe.Add(a,_consts[44]))
if ao==0{goto ac
}
aq=ao
ad:if uint32(O)<=76{goto ae
}
ar=0
af:a3=int32(*_u16(a,uint32(ar<<1)+uint32(_consts[45])))
a4= *_i32(a,uint32(aq)+20)
a5=Fn37851(m,a3+26781896,a4)
a=m.M
*_i32(a,uint32(f)+4)=a5
*_i32(a,uint32(f))=O
a6= *(*int32)(unsafe.Add(a,_consts[46]))
a7=Fn37939(m,a6,9739317,f)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto N
ac:ap=28255024
*(*int32)(unsafe.Add(a,_consts[44]))=ap
aq=ap
goto ad
ae:ar=O
goto af
O:aw=av
goto P
R: *_i32(a,uint32(l0)+192)=az
goto S
E:U=int32(uint32(e)>>6)
W=int64(1)<<(uint(base.I64_extend_i32_u(e))%64)
goto g
F:aG=r<<3
aH=aD+aG
bw= *_i64(a,uint32(aH))
*_i64(a,uint32(aH))=bw|int64(-1)<<(uint(base.I64_extend_i32_u(aE))%64)
if r+1==t{goto i
}
aI=(t+(r^ -1))<<3
if aI==0{goto i
}
base.MemoryFill(m,b+aG+376,int32(255),aI)
i:U=t
W=int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(T^-1))%64))
goto g
G: *_i32(a,uint32(b)+20)=l1+o
goto H
}
func Fn13568(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var a6,a7,v,e,L,b,d,N,a8,a9,ba,bb,as,O,bc,at int32
var P,au,w,x,av,bd,be,aw,Q,ax,R,y,bf,bg,bh,q int32
var r,ay,az,S,T,U,bi,aA,V,f,bj,z,aB,A,aC,W int32
var bk,bl,i,X,bm,bn,Y,aD,aE,B,aF,C,Z,aG,h,aa int32
var bo,bp,bq,br,ab,aH,u,ac,k,aI,bs,D,ad,aJ,aK,bt int32
var bu,aL,ae,bv,bw,l,aM,bx,E,by,n,aN,s,bz,g,j int32
var F,bA,bB,bC,bD,bE,af,bF,bG,bH,bI,bJ,bK,bL,bM,o int32
var bN,aO,bO,bP,bQ,G,bR,aP,bS,bT,bU,bV,bW,bX,bY,bZ int32
var b0,b1,aQ,aR,b2,ag,b3,b4,b5,b6,b7,ah,b8,aS,aT,b9 int32
var ai,ca,cb,cc,cd,ce,aj,cf,cg,ch,aU,t,aV,ci,aW,cj int32
var ak,al,ck,aX,am,aY,H,I,aZ,cl,cm,a0,an,a1,ao,J int32
var cn,co,cp,cq,cr,ap,cs,ct,p,cu,cv,cw,K,cx,a2,cy int32
var cz,cA,a3,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,c int32
var a4,cN,cO,aq,cP,a5,cQ,cR,ar,cS int64
_,_,_=cF,cN,cQ
a6=m.G0
a7=m.G4
if a6-a7<65536{goto F
}
v=m.G0
e=v+ -64
m.G0=e
L=28089064
b=l0
c:d= *_i32(a,uint32(b)+16)
N= *_i32(a,uint32(d)+240)
if l3==0{goto m
}
a8= *_i32(a,uint32(l3))
if d!=a8{goto m
}
a9= *_i32(a,uint32(l3)+4)
ba= *_i32(a,uint32(l3)+8)
u=a9
ac=ba
G:if 16<=u{n=ac
aN=u
goto n
}
if u<0{goto e
}
if u==0{goto f
}
k=ac
o:aI=0
bs=int32(*_u8(a,uint32(k)+5))
if bs&2!=0{c=aI
goto a
}
D=1
ad= *(*int32)(unsafe.Add(a,_consts[47]))
if ad==0{l=D
goto d
}
aJ= *_i32(a,uint32(ad)+12)
if aJ==0{l=D
goto d
}
aK= *_i32(a,uint32(aJ)+52)
if aK==0{l=D
goto d
}
bt= *_i32(a,uint32(k)+32)
bu= *_i32(a,uint32(aK)+32)
if bt!=bu{l=D
goto d
}
aL=0
ae= *_i32(a,uint32(ad)+16)
if ae==b{l=aL
goto d
}
bv= *_i32(a,uint32(ae)+12)
if bv&-1073741824==1073741824{goto H
}
I:l=1
d:if l!=0{c=aI
goto a
}
aM= *_i32(a,uint32(k))
bx= *_i32(a,uint32(k)+28)
if bx&33554431!=0{n=k
aN=aM
goto n
}
E=b+aM
by=int32(*_u8(a,uint32(E)+8))
if by!=0{goto J
}
g=0
j=E
F=E+8
K:bA= *_i32(a,uint32(b)+16)
bB= *_i32(a,uint32(bA)+240)
if bB==0{goto p
}
bC=Fn13551(m,b,l1)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
bE=int32(*_u8(a,uint32(bC)))
if bE&1!=0{goto p
}
af=0
if g==af{c=af
goto a
}
bF= *_i32(a,uint32(j)+12)
if bF&1==0{c=af
goto a
}
p:bG= *_i32(a,uint32(b)+12)
if uint32(bG)<1073741824{goto q
}
bH=int32(*_u8(a,uint32(j)+12))
if bH&4==0{goto q
}
bI= *_i32(a,uint32(b)+16)
bJ= *_i32(a,uint32(bI)+240)
if bJ!=0{goto L
}
aO=Fn13494(m,b)
a=m.M
bO=m.ExcPending
if bO!=0{goto b
}
if aO!=0{b=aO
goto c
}
c=L
a:m.G0=e- -64
return c
F:base.Wasm_trap_unreachable()
for{}
M:a3= *_i32(a,uint32(ap)+16)
if a3&8192!=0{goto N
}
if a3&32768!=0{goto r
}
cC=Fn13562(m,b,l1)
a=m.M
cD=m.ExcPending
if cD!=0{goto b
}
if cC!=0{goto r
}
c=28089064
goto a
O: *_i32(a,uint32(K))=a2|1
cy=Fn13568(m,p,l1,l2,l3)
a=m.M
cz=m.ExcPending
if cz!=0{goto b
}
cA= *_i32(a,uint32(K))
*_i32(a,uint32(K))=cA& -2
c=cy
goto a
e:t= *_i32(a,uint32(b)+24)
if t!=0{goto P
}
Q:cn= *_i32(a,uint32(b)+16)
co= *_i32(a,uint32(cn)+240)
if co!=0{goto R
}
S:ap= *_i32(a,uint32(b)+16)
cs= *_i32(a,uint32(b)+12)
if uint32(cs)<1073741824{goto M
}
ct= *_i32(a,uint32(ap)+240)
p=Fn13494(m,b)
a=m.M
cu=m.ExcPending
if cu!=0{goto b
}
if p==0{goto T
}
if ct==0{b=p
goto c
}
cv= *_i32(a,uint32(p)+16)
cw=int32(*_u8(a,uint32(cv)+19))
if cw&64==0{b=p
goto c
}
K=Fn13551(m,p,l1)
a=m.M
cx=m.ExcPending
if cx!=0{goto b
}
a2= *_i32(a,uint32(K))
if a2&1!=0{b=p
goto c
}
goto O
i:if l3==0{goto e
}
*_i64(a,uint32(l3)+4)=4294967295
*_i32(a,uint32(l3))=d
goto e
f:cg= *_i32(a,uint32(b)+16)
ch= *_i32(a,uint32(cg)+240)
if ch!=0{goto U
}
aU=28089064
V:c=aU
goto a
s:if N!=0{goto f
}
Fn13548(m,q,d,l1)
a=m.M
cf=m.ExcPending
if cf!=0{goto b
}
goto f
g:c=0
goto a
W:if n==0{goto X
}
aS= *_i32(a,uint32(n)+4)
if aS&7296==0{goto Y
}
if aS&128!=0{goto g
}
aT= *(*int32)(unsafe.Add(a,_consts[48]))
if aT==0{goto Z
}
ai=aT
aa:ca= *_i32(a,uint32(n)+20)
if ai==ca{goto ab
}
cb=int32(*_u8(a,uint32(n)+5))
if cb&8==0{goto ac
}
cc= *_i32(a,uint32(n)+32)
cd= *_i32(a,uint32(cc)+20)
ce=Fn13547(m,cd,ai)
a=m.M
aj=ce
t:if aj!=0{c=s
goto a
}
goto g
n:s=b+aN
bz=int32(*_u8(a,uint32(s)+8))
if bz!=0{goto W
}
g=n
j=s
F=s+8
goto K
m:bb= *_i32(a,uint32(d)+128)
if bb!=0{goto ad
}
ae:bf=int32(*_u8(a,uint32(l1)+20))
if bf!=0{goto i
}
bg= *_i32(a,uint32(l1)+16)
if bg==0{goto i
}
if N!=0{goto f
}
Fn13545(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
goto f
af:q= *_i32(a,uint32(y))
r= *_i32(a,uint32(q)+4)
if r&14==0{goto j
}
ay= *(*int32)(unsafe.Add(a,_consts[48]))
if ay==0{goto ag
}
f=ay
ah:bj= *_i32(a,uint32(q)+20)
if bj==f{goto j
}
if r&8!=0{goto ai
}
aj:if r&4!=0{goto ak
}
bn= *_i32(a,uint32(q)+32)
Y= *_i32(a,uint32(bn)+20)
if f==0{goto al
}
aD=1
if Y==f{Z=aD
goto u
}
aE=Y
am:B= *_i32(a,uint32(aE)+8)
if B!=0{goto an
}
ao:if B!=0{Z=aD
goto u
}
aF=f
ap:C= *_i32(a,uint32(aF)+8)
if Y!=C{goto aq
}
ar:Z=base.B2i32(C!=0)
u:aG=Z
as:if aG==0{goto s
}
j:h=q
aa=r
v:if aa&16!=0{goto at
}
bq= *_i32(a,uint32(h)+36)
if bq!=0{goto au
}
br= *_i32(a,uint32(h)+28)
if br&33554431!=0{goto av
}
ab=0
aw:aH= *_i32(a,uint32(h))
if l3!=0{goto ax
}
ay:u=aH
ac=ab
goto G
ad:as=d+104
a4= *_i64(a,uint32(l1)+8)
if a4==0{goto az
}
aq=a4
aA:O= *_i32(a,uint32(as)+16)
bc= *_i32(a,uint32(as)+12)
at= *_i32(a,uint32(O+(bc|base.I32_wrap_i64(aq))<<2))
if at== -1{goto aB
}
P=at+O
au= *_i32(a,uint32(P)+24)
if au==l1{R=P
goto w
}
w=P
x=au
aC:cP= *_i64(a,uint32(w)+16)
if cP!=aq{goto k
}
if x==0{goto k
}
av= *_i32(a,uint32(x)+16)
bd= *_i32(a,uint32(l1)+16)
if av!=bd{goto k
}
be=Fn37983(m,x+20,l1+20,av)
a=m.M
if be==0{R=w
goto w
}
k:aw= *_i32(a,uint32(w)+12)
if aw== -1{goto aD
}
Q=aw+O
ax= *_i32(a,uint32(Q)+24)
if ax!=l1{w=Q
x=ax
goto aC
}
R=Q
w:y=R
x:if y!=0{goto af
}
goto ae
az:cN=Fn13772(m,l1)
a=m.M
cO= *_i64(a,uint32(l1)+8)
aq=cO
goto aA
aB:y=0
goto x
aD:y=0
goto x
b:return 0
ag:az= *(*int32)(unsafe.Add(a,_consts[47]))
if az!=0{goto aE
}
aF:V=0
y:f=V
goto ah
aE:S=az
aG:T= *_i32(a,uint32(S)+12)
if T!=0{goto aH
}
aI:aA= *_i32(a,uint32(S)+32)
if aA!=0{S=aA
goto aG
}
goto aF
aH:U= *_i32(a,uint32(T)+12)
bi=int32(*_u8(a,uint32(T)))
if bi!=1{V=U
goto y
}
if U!=0{V=U
goto y
}
goto aI
ai:z=0
if f==z{i=z
goto h
}
if f==d{i=z
goto h
}
aB=d
aJ:A= *_i32(a,uint32(aB)+8)
if A!=0{goto aK
}
aL:if A==0{i=z
goto h
}
aC=Fn13325(m,f+104,l1)
a=m.M
if aC==0{goto z
}
W= *_i32(a,uint32(aC))
bk=int32(*_u8(a,uint32(W)+4))
if bk&4==0{goto z
}
bl= *_i32(a,uint32(W)+20)
if bl==f{i=W
goto h
}
z:i=0
h:if i!=0{goto aM
}
aN:if r&1!=0{goto j
}
goto aj
aK:if f!=A{aB=A
goto aJ
}
goto aL
aM:X= *_i32(a,uint32(i)+4)
if r&16!=0{h=i
aa=X
goto v
}
if X&16==0{h=i
aa=X
goto v
}
goto aN
ak:bm= *_i32(a,uint32(q)+20)
if bm!=d{goto i
}
goto s
al:aG=0
goto as
an:if f!=B{aE=B
goto am
}
goto ao
aq:if C!=0{aF=C
goto ap
}
goto ar
at:if N!=0{goto e
}
bo= *_i32(a,uint32(d)+4)
*_i32(a,uint32(e)+52)=l1
*_i32(a,uint32(e)+48)=bo
Fn13870(m,8,9113486,v+-16)
a=m.M
bp=m.ExcPending
if bp!=0{goto b
}
goto e
au:if l3==0{k=h
goto o
}
*_i32(a,uint32(l3)+8)=h
*_i32(a,uint32(l3)+4)=1
*_i32(a,uint32(l3))=d
k=h
goto o
av:ab=h
goto aw
ax: *_i32(a,uint32(l3)+8)=ab
*_i32(a,uint32(l3)+4)=aH
*_i32(a,uint32(l3))=d
goto ay
H:bw=Fn13491(m,ae)
a=m.M
if bw==b{l=aL
goto d
}
goto I
J:c=E
goto a
q:if l2==2{goto aO
}
if g==0{goto A
}
aQ= *_i32(a,uint32(g)+4)
if aQ&7296!=0{goto aP
}
b8= *_i32(a,uint32(g)+28)
if b8&33554431==0{goto A
}
c=j
goto a
aQ:if bM&1==0{b=o
goto c
}
bP= *_i32(a,uint32(o)+16)
bQ=int32(*_u8(a,uint32(bP)+19))
if bQ&64==0{b=o
goto c
}
G=Fn13551(m,o,l1)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
aP= *_i32(a,uint32(G))
if aP&1!=0{b=o
goto c
}
*_i32(a,uint32(G))=aP|1
bS=Fn13568(m,o,l1,l2,l3)
a=m.M
bT=m.ExcPending
if bT!=0{goto b
}
bU= *_i32(a,uint32(G))
*_i32(a,uint32(G))=bU& -2
c=bS
goto a
L:bK=Fn13551(m,b,l1)
a=m.M
bL=m.ExcPending
if bL!=0{goto b
}
bM= *_i32(a,uint32(bK))
o=Fn13494(m,b)
a=m.M
bN=m.ExcPending
if bN!=0{goto b
}
if o!=0{goto aQ
}
c=L
goto a
aO:if g!=0{goto aR
}
bY= *_i32(a,uint32(b)+16)
bZ= *_i32(a,uint32(bY)+4)
*_i32(a,uint32(e)+20)=l1
*_i32(a,uint32(e)+16)=bZ
Fn13870(m,2,9200486,v+-48)
a=m.M
b0=m.ExcPending
if b0!=0{goto b
}
b1=int32(*_u8(a,uint32(F)))
if b1!=0{goto aS
}
*_i32(a,uint32(F))=1
c=j
goto a
aR:bV= *_i32(a,uint32(g)+20)
bW= *_i32(a,uint32(bV)+4)
*_i32(a,uint32(e)+36)=l1
*_i32(a,uint32(e)+32)=bW
Fn13876(m,0,8726567,v+-32)
a=m.M
bX=m.ExcPending
if bX!=0{goto b
}
c=28089064
goto a
aS:c=j
goto a
A: *_i32(a,uint32(F))=1
c=j
goto a
aP:if aQ&128!=0{goto g
}
aR= *(*int32)(unsafe.Add(a,_consts[48]))
if aR==0{goto aT
}
ag=aR
aU:b3= *_i32(a,uint32(g)+20)
if ag==b3{goto aV
}
b4=int32(*_u8(a,uint32(g)+5))
if b4&8==0{goto aW
}
b5= *_i32(a,uint32(g)+32)
b6= *_i32(a,uint32(b5)+20)
b7=Fn13547(m,b6,ag)
a=m.M
ah=b7
B:if ah!=0{c=j
goto a
}
goto g
aT:b2=Fn12017(m)
a=m.M
ag=b2
goto aU
aV:ah=1
goto B
aW:ah=0
goto B
X:c=s
goto a
Y:c=s
goto a
Z:b9=Fn12017(m)
a=m.M
ai=b9
goto aa
ab:aj=1
goto t
ac:aj=0
goto t
U:aU=0
goto V
P:aV= *_i32(a,uint32(t))
if 2<=uint32(aV){goto aX
}
ak=t
aY:a5= *_i64(a,uint32(l1)+8)
if a5==0{goto aZ
}
ar=a5
a0:al= *_i32(a,uint32(ak)+16)
ck= *_i32(a,uint32(ak)+12)
aX= *_i32(a,uint32(al+(ck|base.I32_wrap_i64(ar))<<2))
if aX== -1{goto a1
}
am=aX+al
aY= *_i32(a,uint32(am)+24)
if aY==l1{ao=am
goto C
}
H=am
I=aY
a2:cS= *_i64(a,uint32(H)+16)
if cS!=ar{goto l
}
if I==0{goto l
}
aZ= *_i32(a,uint32(I)+16)
cl= *_i32(a,uint32(l1)+16)
if aZ!=cl{goto l
}
cm=Fn37983(m,I+20,l1+20,aZ)
a=m.M
if cm==0{ao=H
goto C
}
l:a0= *_i32(a,uint32(H)+12)
if a0== -1{goto a3
}
an=a0+al
a1= *_i32(a,uint32(an)+24)
if a1!=l1{H=an
I=a1
goto a2
}
ao=an
C:J=ao
D:if J!=0{c=J
goto a
}
goto Q
aX:ci=int32(*_u8(a,uint32(t)+4))
if ci&64==0{goto a4
}
a5:aW=Fn13279(m,t)
a=m.M
cj=m.ExcPending
if cj!=0{goto b
}
*_i32(a,uint32(b)+24)=aW
ak=aW
goto aY
a4: *_i32(a,uint32(t))=aV-1
goto a5
aZ:cQ=Fn13772(m,l1)
a=m.M
cR= *_i64(a,uint32(l1)+8)
ar=cR
goto a0
a1:J=0
goto D
a3:J=0
goto D
R:cp=Fn13551(m,b,l1)
a=m.M
cq=m.ExcPending
if cq!=0{goto b
}
cr=int32(*_u8(a,uint32(cp)))
if cr&1==0{c=0
goto a
}
goto S
T:c=L
goto a
N:Fn13561(m,ap,l1)
a=m.M
cB=m.ExcPending
if cB!=0{goto b
}
c=28089064
goto a
r:cE= *_i32(a,uint32(b)+24)
if cE==0{goto a6
}
a7:if l2==2{goto a8
}
E:cK= *_i32(a,uint32(b)+24)
cL=Fn13284(m,cK,l1,28089048)
a=m.M
cM=m.ExcPending
if cM!=0{goto b
}
c=cL
goto a
a6:cF=Fn13538(m,b)
a=m.M
cG=m.ExcPending
if cG!=0{goto b
}
goto a7
a8:cH= *_i32(a,uint32(b)+16)
cI= *_i32(a,uint32(cH)+4)
*_i32(a,uint32(e)+4)=l1
*_i32(a,uint32(e))=cI
Fn13870(m,2,9200486,e)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto b
}
goto E
goto E
}
func Fn14097(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ag,ah,e,D,E,ai,F,G,o,H,p,k,aj,I,J,K int32
var q,ak,r,al,f,L,am,an,ao,s,N,c,ap,O,aq,g int32
var t,h,P,l,b,Q,u,v,w,R,S,T,x,U,y,n int32
var ar,V,W,as,X,Y,at,i,d,Z,aa,z,ab,ac,A,au int32
var ad,av,B,aw,ax,C,ay,ae,af,az,j int32
_,_,_=am,ao,az
ag=int32(*_u8(a,uint32(l0)))
if ag==0{goto h
}
ah=m.G0
e=ah-16
m.G0=e
D=int32(*_u8(a,uint32(l0)))
switch D-46{case 0:goto i
case 1:s=l0
goto b
default:}
if D!=0{o=l0
goto d
}
e:G= *(*int32)(unsafe.Add(a,_consts[49]))
if G!=0{s=G
goto b
}
j: *(*int32)(unsafe.Add(a,_consts[43]))=48
j= -1
a:m.G0=e+16
return j
h: *(*int32)(unsafe.Add(a,_consts[43]))=44
return-1
k:au= *_i32(a,uint32(l3))
ad= *_i32(a,uint32(e)+12)
av=Fn37997(m,ad)
a=m.M
B=av+1
if uint32(B)<=uint32(au){goto l
}
if l4==0{goto m
}
ax= *_i32(a,uint32(l2))
C=Fn38025(m,ax,B)
a=m.M
if C==0{goto n
}
*_i32(a,uint32(l3))=B
*_i32(a,uint32(l2))=C
ay= *_i32(a,uint32(e)+12)
ae=ay
af=C
o:az=Fn37985(m,af,ae)
a=m.M
j=A
goto a
b:Fn37780(m)
a=m.M
N=s-1
p:c=N+1
ap=int32(*_u8(a,uint32(c)))
if ap==47{N=c
goto p
}
O= *(*int32)(unsafe.Add(a,_consts[50]))
if O!=0{goto q
}
r: *(*int32)(unsafe.Add(a,_consts[43]))=44
A= -1
s:if A!= -1{goto k
}
j= -1
goto a
d:H= *(*int32)(unsafe.Add(a,_consts[51]))
p= *(*int32)(unsafe.Add(a,_consts[49]))
k=Fn37997(m,p)
a=m.M
aj=Fn37997(m,o)
a=m.M
I=1
J=int32(*_u8(a,uint32(k+p-I)))
K=base.B2i32(J!=47)
q=k+aj+K+I
ak= *(*int32)(unsafe.Add(a,_consts[52]))
if uint32(ak)<uint32(q){goto t
}
f=H
L=p
u:am=Fn37985(m,f,L)
a=m.M
if J!=47{goto v
}
w:ao=Fn37985(m,f+k+K,o)
a=m.M
s=f
goto b
i:E=int32(*_u8(a,uint32(l0)+1))
if E==0{goto e
}
if E!=47{goto x
}
ai=int32(*_u8(a,uint32(l0)+2))
if ai==0{goto e
}
F=2
y:o=F+l0
goto d
x:F=0
goto y
t:r=Fn38025(m,H,q)
a=m.M
if r==0{goto j
}
*(*int32)(unsafe.Add(a,_consts[52]))=q
*(*int32)(unsafe.Add(a,_consts[51]))=r
al= *(*int32)(unsafe.Add(a,_consts[49]))
f=r
L=al
goto u
v:an=47
*_u16(a,uint32(f+k))=uint16(an)
goto w
z:aa=i+c-1
A:z=aa+1
ab=int32(*_u8(a,uint32(z)))
if ab==47{aa=z
goto A
}
if ab!=0{goto B
}
ac=9510092
C: *_i32(a,uint32(e+12))=ac
A=d
goto s
q:aq= *(*int32)(unsafe.Add(a,_consts[53]))
g=0
t=O
h= -1
D:P=aq+t<<3
l= *_i32(a,uint32(P-8))
b=Fn37997(m,l)
a=m.M
if base.B2i32(h!= -1)&base.B2i32(uint32(b)<=uint32(g))!=0{i=g
d=h
goto c
}
Q=int32(*_u8(a,uint32(c)))
if base.B2i32(b==0)&base.B2i32(Q!=47)!=0{goto f
}
u=0
if b==u{y=u
goto g
}
v=c
w=l
R=b
E:S=int32(*_u8(a,uint32(v)))
T=int32(*_u8(a,uint32(w)))
if S==T{goto F
}
y=S-T
g:if y!=0{i=g
d=h
goto c
}
if b!=0{goto G
}
X=Q
H:Y=X&255
if Y==47{goto f
}
if Y!=0{i=g
d=h
goto c
}
f: *_i32(a,uint32(l1))=l
at= *_i32(a,uint32(P-4))
i=b
d=at
c:Z=t-1
if Z!=0{g=i
t=Z
h=d
goto D
}
if d!= -1{goto z
}
goto r
F:x=1
U=R-x
if U!=0{v=v+x
w=w+x
R=U
goto E
}
y=u
goto g
G:n=b
I:ar=int32(*_u8(a,uint32(n+(l-1))))
if ar!=47{W=n
goto J
}
V=n-1
if V!=0{n=V
goto I
}
W=0
J:as=int32(*_u8(a,uint32(c+W)))
X=as
goto H
B:ac=z
goto C
l:aw= *_i32(a,uint32(l2))
ae=ad
af=aw
goto o
m: *(*int32)(unsafe.Add(a,_consts[43]))=68
j= -1
goto a
n: *(*int32)(unsafe.Add(a,_consts[43]))=48
j= -1
goto a
}
func Fn14360(m*base.Module,l0 int32,l1 int32){a:=m.M
var an,ao,ap,y,i,z,A,B,g,r,j,C,k,D,aq,E int32
var ar,F,as,at,G,au,s,av,aw,ax,H,ay,b,I,az,J int32
var K,aA,aB,aC,L,aD,aE,aF,aG,N,O,f,p,c,t,aH int32
var aI,aJ,aK,P,aL,aM,Q,l,R,aN,S,aO,T,aP,aQ,U int32
var V,aR,aS,aT,W,n,aU,X,aV,aW,aX,aY,aZ,d,Y,a0 int32
var Z,aa,a1,a2,a3,ab,a4,a5,a6,a7,a8,ac,a9,ad,ba,ae int32
var u,bb,o,v,q,bc,bd,af,h,be,ag,ah,bf,bg,w,x int32
var bh,ai,bi,bj,bk,bl,bm,e,aj,bn,ak,al,bo,bp,bq,am int32
var br,bs,bt,bu,bv int32
var bw,bx,by,bz,bA int64
_,_,_,_,_,_,_,_,_=ay,aA,aE,aZ,a1,a5,bm,bo,bs
an=m.G0
ao=m.G4
if an-ao<65536{goto m
}
ap=m.G0
m.G0=ap-32
y= *(*int32)(unsafe.Add(a,_consts[47]))
if l1!=y{goto n
}
o:bv=m.G0
m.G0=bv+32
return
m:base.Wasm_trap_unreachable()
for{}
n:i=y
p:z=i+24
A= *_i32(a,uint32(i)+24)
if A&131072!=0{goto q
}
f=i
p=z
r:c= *_i32(a,uint32(f)+32)
*(*int32)(unsafe.Add(a,_consts[47]))=c
t= *_i32(a,uint32(c))
aH= *(*int32)(unsafe.Add(a,_consts[12]))
if aH!=0{goto s
}
t:aJ=int32(*_u8(a,uint32(t)+27))
if aJ!=0{goto u
}
Fn13803(m,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
v:Q= *_i32(a,uint32(f)+28)
if Q!=0{goto w
}
x:V= *_i32(a,uint32(p))
if V&134217728!=0{goto y
}
W=V
z:if W&2097152==0{goto f
}
n= *_i32(a,uint32(f)+16)
aU= *_i32(a,uint32(n))
X=aU-1
*_i32(a,uint32(n))=X
if X==0{goto A
}
aW= *_i32(a,uint32(n)+4)
if aW&-1008!=0{goto f
}
Fn13207(m,n)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
f:aY=int32(*_u8(a,uint32(p)+2))
if aY&4!=0{goto B
}
*(*int32)(unsafe.Add(a,_consts[54]))=f
c:a8= *(*int32)(unsafe.Add(a,_consts[12]))
if a8!=0{goto C
}
ad=t+28
D: *_i32(a,uint32(c))=ad
E:ba=int32(*_u8(a,uint32(c)+26))
if ba&2==0{goto F
}
o=c
G:v= *_i32(a,uint32(o)+32)
q= *_i32(a,uint32(o)+8)
bc= *(*int32)(unsafe.Add(a,_consts[55]))
m.T0[bc].(func(*base.Module,int32))(m,c)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if v==0{goto b
}
af=0
*_i32(a,uint32(l0)+8)=af
if q==af{goto d
}
h= *_i32(a,uint32(q))
be= *_i32(a,uint32(q)+4)
ag= *_i32(a,uint32(q)+8)
*_i32(a,uint32(l0)+8)=ag
*_i32(a,uint32(l0)+4)=be
*_i32(a,uint32(l0))=h
if ag&255!=10{goto d
}
ah= *_i32(a,uint32(h))
if ah==1{goto H
}
*_i32(a,uint32(h))=ah-1
w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(w)+8)
bh= *_i32(a,uint32(w)+12)
ai= *_i32(a,uint32(w)+16)
*_i32(a,uint32(l0)+8)=ai
*_i32(a,uint32(l0)+4)=bh
*_i32(a,uint32(l0))=x
if ai&65280==0{goto d
}
bi= *_i32(a,uint32(x))
*_i32(a,uint32(x))=bi+1
d:bj=int32(*_u8(a,uint32(l0)+8))
if bj!=0{goto g
}
bk= *(*int32)(unsafe.Add(a,_consts[12]))
if bk!=0{goto g
}
*_i32(a,uint32(l0)+8)=1
g:bl=int32(*_u8(a,uint32(o)+26))
if bl&4!=0{goto I
}
*(*int32)(unsafe.Add(a,_consts[54]))=o
b:if l1!=v{i=v
goto p
}
goto o
q:B=A
g=i
r=z
J:j= *_i32(a,uint32(g)+32)
C= *_i32(a,uint32(g)+28)
if C!=0{goto K
}
s=B
L:if s&134217728!=0{goto M
}
H=s
N:if H&262144!=0{goto O
}
*(*int32)(unsafe.Add(a,_consts[54]))=g
e: *(*int32)(unsafe.Add(a,_consts[47]))=j
N=j+24
O= *_i32(a,uint32(j)+24)
if O&131072!=0{B=O
g=j
r=N
goto J
}
f=j
p=N
goto r
K:k=g+48
D=C
P:aq=int32(*_u8(a,uint32(k+9)))
if aq==0{goto h
}
E= *_i32(a,uint32(k))
ar= *_i32(a,uint32(E))
F=ar-1
*_i32(a,uint32(E))=F
if F!=0{goto h
}
as= *_i32(a,uint32(k))
Fn13802(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
h:G=D-1
if G!=0{k=k+16
D=G
goto P
}
au= *_i32(a,uint32(r))
s=au
goto L
a:return
M:av= *_i32(a,uint32(g)+44)
Fn12107(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(r))
H=ax
goto N
O:ay=28089384
b= *(*int32)(unsafe.Add(a,_consts[56]))
I= *_i32(a,uint32(b)+8)
*(*int32)(unsafe.Add(a,_consts[56]))=I
bw= *_i64(a,uint32(I))
*(*int64)(unsafe.Add(a,_consts[54]))=bw
az= *_i32(a,uint32(b)+4)
J=az-b
if J==16384{goto Q
}
L= *(*int32)(unsafe.Add(a,_consts[57]))
if 31<uint32(L){goto i
}
aD= *(*int32)(unsafe.Add(a,_consts[58]))
if J!=aD{goto i
}
aE=28090640
aF= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(b)+8)=aF
*(*int32)(unsafe.Add(a,_consts[57]))=L+1
*(*int32)(unsafe.Add(a,_consts[59]))=b
goto e
Q:K= *(*int32)(unsafe.Add(a,_consts[60]))
if uint32(K)<=31{goto R
}
Fn11415(m,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto e
R:aA=28090648
aB= *(*int32)(unsafe.Add(a,_consts[61]))
*_i32(a,uint32(b)+8)=aB
*(*int32)(unsafe.Add(a,_consts[60]))=K+1
*(*int32)(unsafe.Add(a,_consts[61]))=b
goto e
i:Fn11415(m,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto e
s:Fn13803(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
goto t
u:bx= *_i64(a,uint32(l0))
aK= *_i32(a,uint32(t)+12)
P=c+aK
aL= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(P)+8)=aL
*_i64(a,uint32(P))=bx
goto v
w:l=f+48
R=Q
S:aN=int32(*_u8(a,uint32(l+9)))
if aN==0{goto j
}
S= *_i32(a,uint32(l))
aO= *_i32(a,uint32(S))
T=aO-1
*_i32(a,uint32(S))=T
if T!=0{goto j
}
aP= *_i32(a,uint32(l))
Fn13802(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
j:U=R-1
if U!=0{l=l+16
R=U
goto S
}
goto x
y:aR= *_i32(a,uint32(f)+44)
Fn12107(m,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(p))
W=aT
goto z
A:Fn13596(m,n)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto f
B:aZ=28089384
d= *(*int32)(unsafe.Add(a,_consts[56]))
Y= *_i32(a,uint32(d)+8)
*(*int32)(unsafe.Add(a,_consts[56]))=Y
by= *_i64(a,uint32(Y))
*(*int64)(unsafe.Add(a,_consts[54]))=by
a0= *_i32(a,uint32(d)+4)
Z=a0-d
if Z==16384{goto T
}
ab= *(*int32)(unsafe.Add(a,_consts[57]))
if 31<uint32(ab){goto k
}
a4= *(*int32)(unsafe.Add(a,_consts[58]))
if Z!=a4{goto k
}
a5=28090640
a6= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(d)+8)=a6
*(*int32)(unsafe.Add(a,_consts[57]))=ab+1
*(*int32)(unsafe.Add(a,_consts[59]))=d
goto c
T:aa= *(*int32)(unsafe.Add(a,_consts[60]))
if uint32(aa)<=31{goto U
}
Fn11415(m,d)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto c
U:a1=28090648
a2= *(*int32)(unsafe.Add(a,_consts[61]))
*_i32(a,uint32(d)+8)=a2
*(*int32)(unsafe.Add(a,_consts[60]))=aa+1
*(*int32)(unsafe.Add(a,_consts[61]))=d
goto c
k:Fn11415(m,d)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto c
C:ac= *_i32(a,uint32(c))
a9=int32(*_u8(a,uint32(ac)+24))
if a9==149{goto E
}
*(*int32)(unsafe.Add(a,_consts[62]))=ac
ad=28089832
goto D
F:ae=c
V:u= *_i32(a,uint32(ae)+32)
bb=int32(*_u8(a,uint32(u)+26))
if bb&2==0{ae=u
goto V
}
o=u
goto G
H:bz= *_i64(a,uint32(h)+8)
bf= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l0)+8)=bf
*_i64(a,uint32(l0))=bz
Fn11458(m,h)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto d
I:bm=28089384
e= *(*int32)(unsafe.Add(a,_consts[56]))
aj= *_i32(a,uint32(e)+8)
*(*int32)(unsafe.Add(a,_consts[56]))=aj
bA= *_i64(a,uint32(aj))
*(*int64)(unsafe.Add(a,_consts[54]))=bA
bn= *_i32(a,uint32(e)+4)
ak=bn-e
if ak==16384{goto W
}
am= *(*int32)(unsafe.Add(a,_consts[57]))
if 31<uint32(am){goto l
}
br= *(*int32)(unsafe.Add(a,_consts[58]))
if ak!=br{goto l
}
bs=28090640
bt= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(e)+8)=bt
*(*int32)(unsafe.Add(a,_consts[57]))=am+1
*(*int32)(unsafe.Add(a,_consts[59]))=e
goto b
W:al= *(*int32)(unsafe.Add(a,_consts[60]))
if uint32(al)<=31{goto X
}
Fn11415(m,e)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto b
X:bo=28090648
bp= *(*int32)(unsafe.Add(a,_consts[61]))
*_i32(a,uint32(e)+8)=bp
*(*int32)(unsafe.Add(a,_consts[60]))=al+1
*(*int32)(unsafe.Add(a,_consts[61]))=e
goto b
l:Fn11415(m,e)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto b
goto b
}
func Fn14417(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var U,q,b,aP,aQ,aR,V,aS,aT,aU,aV,aW,j,W,aX,aY int32
var X,aZ,Y,a0,Z,a1,k,a2,t,B,a3,aa,ab,ac,C,ad int32
var u,a4,a5,v,w,ae,af,ag,D,r,d,a6,a7,x,E,a8 int32
var F,ah,G,a9,ba,l,bb,ai,H,bc,bd,be,aj,ak,al,bf int32
var n,I,J,am,bg,an,bh,K,ao,bi,ap,bj,L,aq,bk,ar int32
var bl,N,as,bm,at,bn,O,bo,bp,au,bq,br,bs,bt,bu,bv int32
var av,aw,bw,bx,ax,ay,e,az,by,f,o,y,P,z,p,bz int32
var Q,aA,R,bA,bB,g,bC,bD,bE,bF,bG,bH,bI,bJ,h,A int32
var S,T,aB,bK,bL,bM,aC,aD,aE,bN,aF,bO,i,c,bP,aG int32
var aH,aI,aJ,aK,aL int32
var aM,bQ,bR,aN,aO,bS,bT,bU,bV,bW,bX,bY,s int64
U=0
q=m.G0
b=q+ -64
m.G0=b
aP= *_i32(a,uint32(l0)+132)
if aP==U{goto l
}
V=U
m:aS= *_i32(a,uint32(l0)+176)
if aS!=0{goto n
}
o: *_i32(a,uint32(l0)+176)=0
*_i64(a,uint32(b)+56)=0
k=Fn38022(m,16)
a=m.M
*_i32(a,uint32(b)+52)=k
if k!=0{goto p
}
*_i32(a,uint32(l0))=1
b:aw= *_i32(a,uint32(b)+52)
if aw!=0{goto q
}
d:aL=0
r:m.G0=b- -64
return aL
l:aQ= *_i32(a,uint32(l0)+172)
aR= *_i32(a,uint32(l0)+120)
V=base.B2i32(aQ==aR)
goto m
n:aM= *_i64(a,uint32(l0)+112)
aT= *_i32(a,uint32(l0)+120)
aU= *_i32(a,uint32(l0)+144)
aV= *_i32(a,uint32(l0)+148)
aW= *_i32(a,uint32(l0)+152)
j= *_i32(a,uint32(l0)+188)
W=j-24
aX= *_i32(a,uint32(W))
if aX==0{goto s
}
aY= *_i32(a,uint32(j-20))
if aY!=0{X=j-12
bQ= *_i64(a,uint32(X))
aZ= *_i32(a,uint32(X)+8)
*_i32(a,uint32(l0)+40)=aZ
*_i64(a,uint32(l0)+32)=bQ
*_i32(a,uint32(l0)+28)=8415992
*_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=9577262
Y=l0+112
bR= *_i64(a,uint32(Y))
*_i64(a,uint32(l0)+16)=bR
a0= *_i32(a,uint32(Y)+8)
*_i32(a,uint32(l0)+24)=a0
goto d
}
s: *_i32(a,uint32(W))=1
*_i32(a,uint32(j-20))=V
Z=j-12
*_i32(a,uint32(Z)+8)=aT
a1=base.I32_div_s(aV-aU,int32(40))
*_i32(a,uint32(j-16))=a1+aW
*_i64(a,uint32(Z))=base.I64_extend_i32_u(base.I32_wrap_i64(aM))|aM&-4294967296
goto o
e: *_i64(a,uint32(b)+20)=0
bw= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+16)=bw
bT= *_i64(a,uint32(w))
*_i64(a,uint32(b)+40)=bT
bx= *_i32(a,uint32(w)+8)
*_i32(a,uint32(b)+48)=bx
*_i32(a,uint32(b)+36)=B
ax=19
if l1==ax{goto t
}
ay=18
u: *_i32(a,uint32(b)+12)=ay
*_i64(a,uint32(b)+28)=base.I64_extend_i32_u(ag)|base.I64_extend_i32_u(ae)<<32
e=l0+148
az= *_i32(a,uint32(l0)+148)
by= *_i32(a,uint32(l0)+140)
if az==by{goto v
}
i=az
w: *_i32(a,uint32(e))=i+40
bU= *_i64(a,uint32(b)+44)
*_i64(a,uint32(i)+32)=bU
bV= *_i64(a,uint32(b)+36)
*_i64(a,uint32(i)+24)=bV
bW= *_i64(a,uint32(b)+28)
*_i64(a,uint32(i)+16)=bW
bX= *_i64(a,uint32(b)+20)
*_i64(a,uint32(i)+8)=bX
bY= *_i64(a,uint32(b)+12)
*_i64(a,uint32(i))=bY
aL=1
goto r
x: *_i32(a,uint32(l0))=1
goto b
p:aN=0
*_i64(a,uint32(k)+8)=aN
*_i32(a,uint32(b)+60)=k
*_i32(a,uint32(b)+56)=k+16
*_i64(a,uint32(k))=aN
aO= *_i64(a,uint32(l0)+112)
a2= *_i32(a,uint32(l0)+112)
t=1
*_i32(a,uint32(l0)+112)=a2+t
B= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=B+t
a3= *_i32(a,uint32(l0)+84)
aa=a3-t
*_i32(a,uint32(l0)+84)=aa
ab= *_i32(a,uint32(l0)+76)
ac=int32(*_i8(a,uint32(ab)))
if 0<=ac{u=t
goto f
}
C=ac&255
if C&224==192{u=2
goto f
}
if C&240==224{u=3
goto f
}
if C&248==240{goto y
}
ad=0
z:u=ad
f: *_i32(a,uint32(l0)+76)=u+ab
if aa==0{goto A
}
B:v=q+ -8
w=l0+112
ae=base.I32_wrap_i64(int64(uint64(aO)>>32))
af=q+ -4
ag=base.I32_wrap_i64(aO)
D=0
C:r= *_i32(a,uint32(l0)+76)
d=int32(*_u8(a,uint32(r)))
if uint32((d-48)&255)<10{goto g
}
if uint32((d&223-65)&255)<26{goto g
}
if d==95{goto g
}
if d!=45{goto D
}
g:a6= *_i32(a,uint32(b)+56)
a7= *_i32(a,uint32(b)+60)
if uint32(a6)<=uint32(a7+5){goto E
}
n=r
I=d
F:if base.I32_extend8_s(I)<0{goto G
}
N=n
H:as=1
*_i32(a,uint32(l0)+76)=N+as
bm=int32(*_u8(a,uint32(N)))
at= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=at+as
*_u8(a,uint32(at))=uint8(bm)
I:bn= *_i32(a,uint32(l0)+112)
O=1
*_i32(a,uint32(l0)+112)=bn+O
bo= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=bo+O
bp= *_i32(a,uint32(l0)+84)
au=bp-O
*_i32(a,uint32(l0)+84)=au
if au==0{goto J
}
K:D=D-1
goto C
y:ad=4
goto z
A:a4=Fn14412(m,l0,1)
a=m.M
a5=m.ExcPending
if a5!=0{goto i
}
if a4==0{goto b
}
goto B
i:return 0
D:if D==0{goto a
}
switch d{case 0,9,10,13,32,37,44,58,63,64,93,96,125:goto e
case 1,2,3,4,5,6,7,8,11,12,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,33,34,35,36,38,39,40,41,42,43,45,46,47,48,49,50,51,52,53,54,55,56,57,59,60,61,62,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,94,95,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124:goto a
default:}
if d!=226{goto L
}
bt=int32(*_u8(a,uint32(r)+1))
if bt!=128{goto a
}
bu=int32(*_u8(a,uint32(r)+2))
if bu&254==168{goto e
}
a: *_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=8661070
bS= *_i64(a,uint32(w))
*_i64(a,uint32(l0)+16)=bS
bv= *_i32(a,uint32(w)+8)
*_i32(a,uint32(l0)+24)=bv
*_i32(a,uint32(l0)+40)=B
if l1==19{goto M
}
av=8602911
N: *_i32(a,uint32(l0)+28)=av
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_u(ag)|base.I64_extend_i32_u(ae)<<32
goto b
E:x=q+ -12
E=1
a8= *_i32(a,uint32(v))
F= *_i32(a,uint32(x))
ah=(a8-F)<<(uint(E)%32)
if uint32(ah)<=uint32(E){goto O
}
G=ah
P:if F!=0{goto Q
}
ba=Fn38022(m,G)
a=m.M
l=ba
R:if l==0{goto S
}
bb= *_i32(a,uint32(v))
ai= *_i32(a,uint32(x))
H=bb-ai
if H!=0{goto T
}
U:bc= *_i32(a,uint32(af))
*_i32(a,uint32(af))=l+(bc-ai)
bd= *_i32(a,uint32(v))
be= *_i32(a,uint32(x))
aj=1
*_i32(a,uint32(v))=l+(bd-be)<<(uint(aj)%32)
*_i32(a,uint32(x))=l
ak=aj
V:if ak==0{goto x
}
al= *_i32(a,uint32(l0)+76)
bf=int32(*_u8(a,uint32(al)))
n=al
I=bf
goto F
O:G=E
goto P
Q:a9=Fn38025(m,F,G)
a=m.M
l=a9
goto R
S:ak=0
goto V
T:base.MemoryFill(m,l+H,int32(0),H)
goto U
G:J=I&255
if J&224!=192{goto W
}
L=n
X:aq=1
*_i32(a,uint32(l0)+76)=L+aq
bk=int32(*_u8(a,uint32(L)))
ar= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=ar+aq
*_u8(a,uint32(ar))=uint8(bk)
bl= *_i32(a,uint32(l0)+76)
N=bl
goto H
W:if J&240!=224{goto Y
}
K=n
Z:ao=1
*_i32(a,uint32(l0)+76)=K+ao
bi=int32(*_u8(a,uint32(K)))
ap= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=ap+ao
*_u8(a,uint32(ap))=uint8(bi)
bj= *_i32(a,uint32(l0)+76)
L=bj
goto X
Y:if J&248!=240{goto I
}
am=1
*_i32(a,uint32(l0)+76)=n+am
bg=int32(*_u8(a,uint32(n)))
an= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=an+am
*_u8(a,uint32(an))=uint8(bg)
bh= *_i32(a,uint32(l0)+76)
K=bh
goto Z
J:bq=Fn14412(m,l0,1)
a=m.M
br=m.ExcPending
if br!=0{goto i
}
if bq==0{goto b
}
goto K
L:if d!=194{goto a
}
bs=int32(*_u8(a,uint32(r)+1))
if bs!=133{goto a
}
goto e
M:av=8651026
goto N
q:Fn38023(m,aw)
a=m.M
goto d
t:ay=ax
goto u
aa: *_i32(a,uint32(l0))=1
c=q+ -52
bP= *_i32(a,uint32(c))
switch bP-4{case 0:goto ab
default:case 14,15,17:goto ac
case 16:goto ad
}
h:s=0
*_i64(a,uint32(c)+32)=s
*_i64(a,uint32(c)+24)=s
*_i64(a,uint32(c)+16)=s
*_i64(a,uint32(c)+8)=s
*_i64(a,uint32(c))=s
goto d
v:f=l0+136
o=l0+144
y=l0+140
P= *_i32(a,uint32(y))
z= *_i32(a,uint32(e))
p= *_i32(a,uint32(f))
bz= *_i32(a,uint32(o))
if p!=bz{h=P
A=p
S=z
goto j
}
if P!=z{h=P
A=p
S=z
goto j
}
Q=1
aA=(z-p)<<(uint(Q)%32)
if uint32(aA)<=uint32(Q){goto ae
}
R=aA
af:if p!=0{goto ag
}
bB=Fn38022(m,R)
a=m.M
g=bB
ah:if g==0{goto ai
}
bC= *_i32(a,uint32(o))
bD= *_i32(a,uint32(f))
*_i32(a,uint32(o))=g+(bC-bD)
bE= *_i32(a,uint32(e))
bF= *_i32(a,uint32(f))
*_i32(a,uint32(e))=g+(bE-bF)
bG= *_i32(a,uint32(y))
bH= *_i32(a,uint32(f))
*_i32(a,uint32(y))=g+(bG-bH)<<1
*_i32(a,uint32(f))=g
bI= *_i32(a,uint32(y))
bJ= *_i32(a,uint32(e))
h=bI
A=g
S=bJ
j:if h==S{goto aj
}
ak:aF=1
al:if aF==0{goto aa
}
bO= *_i32(a,uint32(e))
i=bO
goto w
ae:R=Q
goto af
ag:bA=Fn38025(m,p,R)
a=m.M
g=bA
goto ah
ai:aF=0
goto al
aj:T= *_i32(a,uint32(o))
if h==T{goto am
}
aB=h-T
if aB!=0{goto an
}
ao:bK= *_i32(a,uint32(f))
bL= *_i32(a,uint32(o))
bM= *_i32(a,uint32(e))
aC=bL
aD=bK
aE=bM
ap: *_i32(a,uint32(e))=aE-aC+aD
bN= *_i32(a,uint32(f))
*_i32(a,uint32(o))=bN
goto ak
am:aC=h
aD=A
aE=h
goto ap
an:base.MemoryCopy(m,A,T,aB)
goto ao
k:Fn38023(m,aK)
a=m.M
goto h
c:aJ= *_i32(a,uint32(c)+8)
if aJ==0{goto h
}
aK=aJ
goto k
ac:aI= *_i32(a,uint32(c)+4)
if aI==0{goto h
}
aK=aI
goto k
ad:aH= *_i32(a,uint32(c)+4)
if aH==0{goto c
}
Fn38023(m,aH)
a=m.M
goto c
ab:aG= *_i32(a,uint32(c)+4)
if aG==0{goto c
}
Fn38023(m,aG)
a=m.M
goto c
}
func Fn14866(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bg,p,c,b,bh,ab,C,ac,bi,ad,ae,af,D,q,r,bj int32
var s,i,t,ag,ah,ai,aj,bk,bl,ak,E,al,bm,am,an,F int32
var ao,ap,bn,bo,G,H,d,aq,ar,as,at,au,av,I,bp,bq int32
var u,aw,br,ax,ay,v,J,K,bs,bt,j,az,aA,aB,bu,bv int32
var aC,L,aD,bw,aE,aF,N,aG,aH,aI,bx,by,bz,k,aJ,bA int32
var aK,aL,w,O,P,aM,bB,aN,x,aO,aP,bC,aQ,aR,aS,aT int32
var l,Q,aU,aV,aW,y,R,n,aX,aY,aZ,S,a0,a1,T,a2 int32
var U,e,V,W,a3,bD,bE,a4,a5,z,a6,X,a7,a8,a9,f int32
var o,bF,bG,ba,g,Y,bH,bI,bb,h,A,bc,Z int32
var bd,be,aa,B,bf int64
bg=m.G0
p=bg-256
m.G0=p
c= *_i32(a,uint32(l0)+4)
b=l1-c
bh= *_i32(a,uint32(l0)+184)
ab=int32(1)<<(uint(bh)%32)
C= *_i32(a,uint32(l0)+16)
if uint32(ab)<uint32(b-C){goto h
}
ac=C
i:bi= *_i32(a,uint32(l0)+24)
ad=6
ae= *_i32(a,uint32(l0)+196)
if uint32(ad)<=uint32(ae){goto j
}
af=ae
k:bd= *_i64(a,uint32(l0)+80)
D= *_i32(a,uint32(l0)+36)
q= *_i32(a,uint32(l0)+40)
r= *_i32(a,uint32(l0)+92)
bj= *_i32(a,uint32(l0)+220)
if bj==0{goto l
}
bz= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+28)=b
k=int32(uint32(base.I32_wrap_i64(bd)^bz*-1640531535)>>(uint(24-D)%32))
m:if bi!=0{goto n
}
aJ=ac
o:bA= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=bA+k
aK=k&255*16843009
aL=int32(uint32(k)>>2)&1073741760
w=q+aL
O=int32(*_u8(a,uint32(w)))
P=72
be=0
p:aM=P+w
bB= *_i32(a,uint32(aM-12))
aN=bB^aK
x= -2139062144
aO=16843009
aP=2113665
bC= *_i32(a,uint32(aM-16))
aQ=bC^aK
aa=base.I64_extend_i32_u(int32(uint32((aN|x-aO|aN)&x*aP)>>24)&240)|be<<8|base.I64_extend_i32_u(int32(uint32((aQ|x-aO|aQ)&x*aP)>>28))
aR=P-8
if 11<aR{P=aR
be=aa
goto p
}
aS=r+aL<<2
aT=0
if aa== -1{n=aT
goto a
}
l=aT
B=base.I64_rotr(aa^-1,base.I64_extend_i32_u(O))
Q=int32(1)<<(uint(af)%32)
q:aU=(base.I32_wrap_i64(base.I64_ctz(B))+O)&63
if aU!=0{goto r
}
y=l
R=Q
s:bf=(B-1)&B
if bf==0{n=y
goto a
}
if R!=0{l=y
B=bf
Q=R
goto q
}
n=y
a:aX=63
aY=(O-1)&aX
if aY!=0{goto t
}
aZ=aX
u:S=aZ+aY
*_u8(a,uint32(w))=uint8(S)
*_u8(a,uint32(S+w))=uint8(k)
a0= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=a0+1
*_i32(a,uint32(aS+S<<2))=a0
if n==0{goto v
}
a1=4
T=3
a2=l2-T
U=0
e=T
w:V= *_i32(a,uint32(p+U<<2))
W=c+V
a3=3
bD= *_i32(a,uint32(W+e-a3))
bE= *_i32(a,uint32(l1+e-a3))
if bD!=bE{A=e
goto b
}
if uint32(a2)<=uint32(l1){goto x
}
a4= *_i32(a,uint32(W))
a5= *_i32(a,uint32(l1))
if a4==a5{goto y
}
h=int32(uint32(base.I32_ctz(a4^a5))>>3)
c:if uint32(h)<=uint32(e){A=e
goto b
}
*_i32(a,uint32(l3))=b+T-V
if l1+h==l2{Z=h
goto d
}
A=h
b:bc=U+1
if bc!=n{U=bc
e=A
goto w
}
Z=A
d:m.G0=p+256
return Z
h:ac=b-ab
goto i
j:af=ad
goto k
l:s=l0+44
i= *_i32(a,uint32(l0)+28)
if uint32(b-i)<385{goto z
}
if uint32(i)<=4294967199{goto A
}
G=q
H=r
B:d=b-32
aq=8
ar=1
as=l1+ar
at=d+c
au=as-at+ar
if uint32(aq)<=uint32(au){goto C
}
av=au
D:if uint32(at)<=uint32(as){goto E
}
I=0
F:if uint32(d+I)<=uint32(d){v=d
J=G
K=H
goto e
}
bp= *_i32(a,uint32(l0)+36)
bq= *_i32(a,uint32(l0)+80)
u=d
aw=I
G:br= *_i32(a,uint32(u+c))
*_i32(a,uint32(s+u&7<<2))=int32(uint32(br*-1640531535^bq)>>(uint(24-bp)%32))
ax=1
ay=aw-ax
if ay!=0{u=u+ax
aw=ay
goto G
}
v=d
J=G
K=H
e:if uint32(v)<uint32(b){goto H
}
I: *_i32(a,uint32(l0)+28)=b
aI=s+b&7<<2
bx= *_i32(a,uint32(aI))
by= *_i32(a,uint32(b+c)+8)
*_i32(a,uint32(aI))=int32(uint32(base.I32_wrap_i64(bd)^by*-1640531535)>>(uint(24-D)%32))
k=bx
goto m
z:v=i
J=q
K=r
goto e
A:t=0
J:ag=i+t
ah=2
ai=s+ag&7<<(uint(ah)%32)
aj= *_i32(a,uint32(ai))
bk= *_i32(a,uint32(l0)+80)
bl= *_i32(a,uint32(t+(i+c+8)))
*_i32(a,uint32(ai))=int32(uint32(bk^bl*-1640531535)>>(uint(24-D)%32))
ak=int32(uint32(aj)>>(uint(ah)%32))&1073741760
E=q+ak
al=63
bm=int32(*_u8(a,uint32(E)))
am=(bm-1)&al
if am!=0{goto K
}
an=al
L:F=an+am
*_u8(a,uint32(E))=uint8(F)
*_u8(a,uint32(E+F))=uint8(aj)
ao=2
*_i32(a,uint32(r+ak<<(uint(ao)%32)+F<<(uint(ao)%32)))=ag
ap=t+1
if ap!=96{t=ap
goto J
}
bn= *_i32(a,uint32(l0)+92)
bo= *_i32(a,uint32(l0)+40)
G=bo
H=bn
goto B
K:an=0
goto L
C:av=aq
goto D
E:I=av
goto F
H:bs= *_i32(a,uint32(l0)+4)
bt= *_i32(a,uint32(l0)+36)
j=v
M:az=2
aA=s+j&7<<(uint(az)%32)
aB= *_i32(a,uint32(aA))
bu= *_i32(a,uint32(l0)+80)
bv= *_i32(a,uint32(j+(bs+8)))
*_i32(a,uint32(aA))=int32(uint32(bu^bv*-1640531535)>>(uint(24-bt)%32))
aC=int32(uint32(aB)>>(uint(az)%32))&1073741760
L=J+aC
aD=63
bw=int32(*_u8(a,uint32(L)))
aE=(bw-1)&aD
if aE!=0{goto N
}
aF=aD
O:N=aF+aE
*_u8(a,uint32(L))=uint8(N)
*_u8(a,uint32(L+N))=uint8(aB)
aG=2
*_i32(a,uint32(K+aC<<(uint(aG)%32)+N<<(uint(aG)%32)))=j
aH=j+1
if uint32(aH)<uint32(b){j=aH
goto M
}
goto I
N:aF=0
goto O
n:aJ=C
goto o
r:aV= *_i32(a,uint32(aS+aU<<2))
if uint32(aV)<uint32(aJ){n=l
goto a
}
*_i32(a,uint32(p+l<<2))=aV
aW=1
y=l+aW
R=Q-aW
goto s
t:aZ=0
goto u
v:Z=3
goto d
f:if uint32(l2-1)<=uint32(f){g=f
Y=o
goto g
}
bF=int32(*_u16(a,uint32(o)))
bG=int32(*_u16(a,uint32(f)))
if bF!=bG{g=f
Y=o
goto g
}
ba=2
g=f+ba
Y=o+ba
g:if uint32(g)<uint32(l2){goto P
}
bb=g
Q:h=bb-l1
goto c
x:f=l1
o=W
goto f
y:z=0
R:a6=V+(c+a1)+z
X=z+(l1+a1)
if uint32(a2)<=uint32(X){f=X
o=a6
goto f
}
a7=z+4
a8= *_i32(a,uint32(a6))
a9= *_i32(a,uint32(X))
if a8==a9{z=a7
goto R
}
h=int32(uint32(base.I32_ctz(a9^a8))>>3)+a7
goto c
P:bH=int32(*_u8(a,uint32(Y)))
bI=int32(*_u8(a,uint32(g)))
bb=g+base.B2i32(bH==bI)
goto Q
}
func Fn15784(m*base.Module,l0 int32){a:=m.M
var P,ay,Q,x,H,R,I,az,S,aA,aB,T,aC,aD,k,d int32
var b,U,V,W,X,g,aE,aF,y,aG,n,Y,Z,aH,aI,aJ int32
var o,p,e,q,z,A,aK,aL,aM,aa,aN,J,aO,ab,aP,aQ int32
var ac,aR,ad,aS,K,r,ae,af,ag,ah,h,aT,aU,B,aV,ai int32
var aj,ak,i,aW,aX,C,aY,s,l,aZ,al,a0,a1,a2,a3,a4 int32
var t,a5,c,am,an,a6,a7,a8,a9,ba,bb,ao,ap,aq,bc,bd int32
var u,ar,as,j,be,bf,D,bg,f,v,E,F,bh,bi,bj,at int32
var bk,L,bl,au,bm,bn,av,bo,aw,bp,N,w,bq,O,br,bs int32
var bt,bu,bv,bw,bx,ax,G,by int32
_,_=ba,bw
P= *_i32(a,uint32(l0)+4)
ay=int32(*_u8(a,uint32(P)))
Q=ay
x=P
w:if Q&255!=92{goto g
}
H= *_i32(a,uint32(l0)+8)
R=x+1
I= *_i32(a,uint32(l0))
if uint32(H)<=uint32(R-I){goto h
}
az=int32(*_u8(a,uint32(R)))
switch az-33{case 0,1,2,3,4,7,8,9,10,11,12,13,14,25,26,28,29,30,31,58,59,60,61,63,77,81,83,90,91,92,93:goto x
default:case 84:goto y
}
h:Fn15783(m,l0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
o:ax= *_i32(a,uint32(l0)+4)
G=int32(*_u8(a,uint32(ax)))
if G==0{goto i
}
if G==45{goto i
}
if G==93{goto i
}
by= *_i32(a,uint32(l0)+12)
if by==0{Q=G
x=ax
goto w
}
i:return
g:k=m.G0
d=k+ -64
m.G0=d
b= *_i32(a,uint32(l0)+4)
U=int32(*_u8(a,uint32(b)))
switch U-91{case 0,2:goto z
case 1:goto A
default:}
if U!=0{goto B
}
V=1450
*_i32(a,uint32(l0)+12)=V
W= *_i32(a,uint32(l0))
X=9575715
*_i32(a,uint32(d)+32)=X
g=0
aE=Fn15158(m,g,g,g,g,g,14,V,3,g,X,W,g,b-W,9740734,k+-32)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if 0<=aE{goto b
}
*_i32(a,uint32(l0)+12)=2
y=0
Fn15147(m,y,y,y,14,y)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
b:m.G0=d- -64
goto o
y:T=x+6
if uint32(H)<=uint32(T-I){goto h
}
aC=int32(*_u8(a,uint32(T)))
if aC==45{goto g
}
goto h
x:S=x+2
if uint32(S-I)<uint32(H){goto C
}
D:Fn15783(m,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto o
C:aA=int32(*_u8(a,uint32(S)))
if aA==45{goto g
}
goto D
a:return
p:if l!=45{goto j
}
aZ= *_i32(a,uint32(l0)+8)
al=s+1
a0= *_i32(a,uint32(l0))
if uint32(al-a0)<uint32(aZ){goto E
}
F:a2=int32(*_u8(a,uint32(s-1)))
switch a2-91{case 0,3:goto j
default:}
a3= *_i32(a,uint32(d)+60)
*_i32(a,uint32(l0)+4)=s+a3
goto b
z:ai=1450
*_i32(a,uint32(l0)+12)=ai
aj= *_i32(a,uint32(l0))
ak=8960716
*_i32(a,uint32(d)+48)=ak
i=0
aW=Fn15158(m,i,i,i,i,i,14,ai,3,i,ak,aj,i,b-aj,9740734,k+-16)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if 0<=aW{goto b
}
*_i32(a,uint32(l0)+12)=2
C=0
Fn15147(m,C,C,C,14,C)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
B: *_i32(a,uint32(d)+60)=4
e=k+ -4
if b==0{goto q
}
if e==0{goto q
}
q=int32(*_i8(a,uint32(b)))
z=q&255
A= *_i32(a,uint32(e))
if 0<=q{goto G
}
if A<2{goto c
}
aK=int32(*_i8(a,uint32(b)+1))
if-65<aK{goto c
}
if uint32(q)<=4294967263{goto H
}
if A==2{goto c
}
aM=int32(*_i8(a,uint32(b)+2))
if-65<aM{goto c
}
if uint32(q)<=4294967279{goto I
}
if uint32(A)<4{goto c
}
aP=int32(*_i8(a,uint32(b)+3))
if-65<aP{goto c
}
*_i32(a,uint32(e))=4
aQ=int32(*_u8(a,uint32(b)+1))
ac=z<<18&1835008|aQ&63<<12
if uint32(ac-1114112)<4293918720{goto c
}
aR=int32(*_u8(a,uint32(b)+3))
ad=63
aS=int32(*_u8(a,uint32(b)+2))
r=aR&ad|aS&ad<<6|ac
k:ae= *_i32(a,uint32(l0)+4)
if 0<=r{s=ae
l=r
goto p
}
af=1450
*_i32(a,uint32(l0)+12)=af
ag= *_i32(a,uint32(l0))
ah=9370856
*_i32(a,uint32(d))=ah
h=0
aT=Fn15158(m,h,h,h,h,h,14,af,3,h,ah,ag,h,ae-ag,9740734,d)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if 0<=aT{goto b
}
*_i32(a,uint32(l0)+12)=2
B=0
Fn15147(m,B,B,B,14,B)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
A:n=b+1
*_i32(a,uint32(l0)+4)=n
Y=int32(*_u8(a,uint32(b)+1))
switch Y-33{case 0,1,2,3,4,7,8,9,10,11,12,13,14,25,26,28,29,30,31,58,59,60,61,63,90,91,92,93:goto J
default:case 77:o=n
p=10
goto e
case 81:goto K
case 83:goto L
case 84:goto M
}
*_i32(a,uint32(l0)+12)=1450
Fn15752(m,l0,8884228)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
e: *_i32(a,uint32(d)+60)=1
s=o
l=p
goto p
K:o=n
p=13
goto e
J:o=n
p=Y
goto e
M:Z=Fn15787(m,l0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if Z<0{goto b
}
aI= *_i32(a,uint32(l0)+4)
o=aI
p=Z
goto e
L:o=n
p=9
goto e
l:r=K
goto k
r:K= -1
goto l
c: *_i32(a,uint32(e))=0
goto r
q:if e==0{goto r
}
goto c
G:if A<=0{goto c
}
*_i32(a,uint32(e))=1
r=z
goto k
H:if uint32(q)<4294967234{goto c
}
*_i32(a,uint32(e))=2
aL=int32(*_u8(a,uint32(b)+1))
r=z<<6&1984|aL&63
goto k
I: *_i32(a,uint32(e))=3
aa=z<<12&61440
aN=int32(*_u8(a,uint32(b)+1))
J=aa|aN&63<<6
if uint32(J)<2048{goto c
}
aO=int32(*_u8(a,uint32(b)+2))
ab=J|aO&63
if uint32(J)<55296{K=ab
goto l
}
if uint32(aa)<57344{goto c
}
K=ab
goto l
j:a4= *_i32(a,uint32(d)+60)
t=s+a4
*_i32(a,uint32(l0)+4)=t
a5=int32(*_u8(a,uint32(t)))
if a5!=45{goto s
}
c=t+1
am= *_i32(a,uint32(l0))
an=c-am
a6= *_i32(a,uint32(l0)+8)
if uint32(a6)<=uint32(an){goto N
}
a7=int32(*_u8(a,uint32(c)))
switch a7-91{case 0,2:goto s
default:}
N: *_i32(a,uint32(l0)+4)=c
ao=int32(*_u8(a,uint32(c)))
switch ao-91{case 0,2:goto O
case 1:goto P
default:}
if ao!=0{goto Q
}
O:ar=1450
*_i32(a,uint32(l0)+12)=ar
as=8960739
*_i32(a,uint32(d)+16)=as
j=0
be=Fn15158(m,j,j,j,j,j,14,ar,3,j,as,am,j,an,9740734,k+-48)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if 0<=be{goto b
}
*_i32(a,uint32(l0)+12)=2
D=0
Fn15147(m,D,D,D,14,D)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto b
E:a1=int32(*_u8(a,uint32(al)))
if a1==93{goto j
}
goto F
s:a8= *_i32(a,uint32(l0)+32)
a9= *_i32(a,uint32(l0)+16)
ba=Fn15785(m,l0,a8,a9,2,l,l,0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto b
t:if uint32(O)<uint32(l){goto R
}
bs= *_i32(a,uint32(l0)+4)
bt= *_i32(a,uint32(d)+60)
*_i32(a,uint32(l0)+4)=bs+bt
bu= *_i32(a,uint32(l0)+32)
bv= *_i32(a,uint32(l0)+16)
bw=Fn15785(m,l0,bu,bv,2,l,O,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto b
Q: *_i32(a,uint32(d)+60)=4
f=k+ -4
if c==0{goto u
}
if f==0{goto u
}
v=int32(*_i8(a,uint32(c)))
E=v&255
F= *_i32(a,uint32(f))
if 0<=v{goto S
}
if F<2{goto d
}
bh=int32(*_i8(a,uint32(c)+1))
if-65<bh{goto d
}
if uint32(v)<=4294967263{goto T
}
if F==2{goto d
}
bj=int32(*_i8(a,uint32(c)+2))
if-65<bj{goto d
}
if uint32(v)<=4294967279{goto U
}
if uint32(F)<4{goto d
}
bm=int32(*_i8(a,uint32(c)+3))
if-65<bm{goto d
}
*_i32(a,uint32(f))=4
bn=int32(*_u8(a,uint32(c)+1))
av=E<<18&1835008|bn&63<<12
if uint32(av-1114112)<4293918720{goto d
}
bo=int32(*_u8(a,uint32(c)+3))
aw=63
bp=int32(*_u8(a,uint32(c)+2))
w=bo&aw|bp&aw<<6|av
m:if 0<=w{O=w
goto t
}
*_i32(a,uint32(l0)+12)=1450
Fn15752(m,l0,9370856)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto b
P: *_i32(a,uint32(l0)+4)=t+2
ap=int32(*_u8(a,uint32(t)+2))
switch ap-33{case 0,1,2,3,4,7,8,9,10,11,12,13,14,25,26,28,29,30,31,58,59,60,61,63,90,91,92,93:goto V
default:case 77:u=10
goto f
case 81:goto W
case 83:goto X
case 84:goto Y
}
*_i32(a,uint32(l0)+12)=1450
Fn15752(m,l0,8884228)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto b
f: *_i32(a,uint32(d)+60)=1
O=u
goto t
W:u=13
goto f
V:u=ap
goto f
Y:aq=Fn15787(m,l0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if 0<=aq{u=aq
goto f
}
goto b
X:u=9
goto f
n:w=N
goto m
v:N= -1
goto n
d: *_i32(a,uint32(f))=0
goto v
u:if f==0{goto v
}
goto d
S:if F<=0{goto d
}
*_i32(a,uint32(f))=1
w=E
goto m
T:if uint32(v)<4294967234{goto d
}
*_i32(a,uint32(f))=2
bi=int32(*_u8(a,uint32(c)+1))
w=E<<6&1984|bi&63
goto m
U: *_i32(a,uint32(f))=3
at=E<<12&61440
bk=int32(*_u8(a,uint32(c)+1))
L=at|bk&63<<6
if uint32(L)<2048{goto d
}
bl=int32(*_u8(a,uint32(c)+2))
au=L|bl&63
if uint32(L)<55296{N=au
goto n
}
if uint32(at)<57344{goto d
}
N=au
goto n
R: *_i32(a,uint32(l0)+12)=1450
Fn15752(m,l0,8961892)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto b
goto b
}
func Fn17790(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var bM,fy,fz,fA,fB,fC,fD,fE,fF,fG,fH,fI,bN,fJ,fK,fL int32
var fM,fN,bO,fO,fP,G,bP,i,fQ,b,fR,fS,fT,fU,fV,fW int32
var bQ,fX,bR,fY,bS,fZ,bT,f0,bU,f1,bV,f2,bW,f3,bX,f4 int32
var bY,f5,r,f6,h,f7,g,f8,f9,ga,gb,gc,am,an,ao,gd int32
var bZ,ge,ap,ag,b0,b1,b2,aq,b3,b4,ar,as,b5,b6,at,au int32
var b7,av,aw,b8,ax,ay,b9,ca,cb,cc,cd,ce,cf,cg,gf,az int32
var ch,ci,aA,cj,aB,aC,ck,aD,aE,cl,aF,aG,cm,cn,z,co int32
var aH,H,gg,gh,gi,gj,gk,gl,gm,aI,aJ,aK,gn,cp,gp,aL int32
var ah,cq,cr,cs,aM,ct,cu,aN,aO,cv,cw,aP,aQ,cx,aR,aS int32
var cy,aT,aU,cz,cA,cB,cC,cD,cE,cF,cG,gq,aV,cH,cI,aW int32
var cJ,aX,aY,cK,aZ,a0,cL,a1,a2,cM,cN,a3,gr,gs,gt,gu int32
var gv,gw,gx,gy,gz,gA,gB,gC,a4,cO,gD,gE,gF,a5,a6,gG int32
var cP,gH,I,j,cQ,gI,cR,gJ,cS,gK,cT,gL,cU,gM,cV,cW int32
var X,J,cX,gN,cY,cZ,gO,c0,a7,gP,c1,c2,c3,gQ,c4,a8 int32
var c5,c6,a9,gR,c7,c8,c9,gS,y,gT,gU,c,gV,gW,gX,gY int32
var gZ,g0,g1,g2,g3,g4,g5,g6,g7,g8,g9,ha,hb,hc,hd,he int32
var hf,hg,hh,hi,hj,hk,hl,da,hm,db,hn,ho,hp,dc,hq,hr int32
var hs,ht,hu,hv,ba,dd,de,bb,bc,bd,df,hw,hx,hy,Y,ai int32
var A,s,be,hz,dg,hA,K,k,dh,hB,di,hC,dj,hD,dk,hE int32
var dl,hF,dm,dn,Z,L,do,hG,dp,dq,hH,dr,bf,hI,ds,dt int32
var du,hJ,dv,bg,dw,dx,bh,hK,dy,dz,dA,hL,B,t,bi,hM int32
var dB,hN,N,l,dC,hO,dD,hP,dE,hQ,dF,hR,dG,hS,dH,dI int32
var aa,O,dJ,hT,dK,dL,hU,dM,bj,hV,dN,dO,dP,hW,dQ,bk int32
var dR,dS,bl,hX,dT,dU,dV,hY,C,u,bm,hZ,dW,h0,P,n int32
var dX,h1,dY,h2,dZ,h3,d0,h4,d1,h5,d2,d3,ab,Q,d4,h6 int32
var d5,d6,h7,d7,bn,h8,d8,d9,ea,h9,eb,bo,ec,ed,bp,ia int32
var ee,ef,eg,ib,eh,ic,ei,id,ie,ej,ig,ih,ii,ij,ik,il int32
var bq,ek,ac,D,v,br,im,el,in,R,o,em,io,en,ip,eo int32
var iq,ep,ir,eq,is,er,es,ad,S,et,it,eu,ev,iu,ew,bs int32
var iv,ex,ey,ez,iw,eA,bt,eB,eC,bu,ix,eD,eE,eF,iy,E int32
var w,bv,iz,eG,iA,T,p,eH,iB,eI,iC,eJ,iD,eK,iE,eL int32
var iF,eM,eN,ae,U,eO,iG,eP,eQ,iH,eR,bw,iI,eS,eT,eU int32
var iJ,eV,bx,eW,eX,by,iK,eY,eZ,e0,iL,F,x,bz,iM,e1 int32
var iN,V,q,e2,iO,e3,iP,e4,iQ,e5,iR,e6,iS,e7,e8,af int32
var W,e9,iT,fa,fb,iU,fc,bA,iV,fd,fe,ff,iW,fg,bB,fh int32
var fi,bC,iX,fj,fk,fl,iY,fm,iZ,fn,i0,i1,fo,i2,i3,d int32
var e,f,i4,i5,fp,i6,bD,bE,i7,i8,fq,i9,fr,bF,ja,aj int32
var fs,ak,bG,bH,ft,fu,jb,jc,bI,bJ,bK,fv,jd,je,bL,jf int32
var jg,fw,fx,al,jh int32
bM=0
fy=m.G0
fz=m.G4
if fy-fz<65536{goto x
}
fA=m.G0
m.G0=fA-32
if l3==0{goto d
}
fB=Fn17777(m,l0,l3)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
if fB==0{goto d
}
fD=Fn17773(m,l0,l1)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
al=fD
c:jh=m.G0
m.G0=jh+32
return al
x:base.Wasm_trap_unreachable()
for{}
d:fF= *_i32(a,uint32(l0)+8)
fG= *_i32(a,uint32(fF)+4)
if fG==0{goto y
}
fK= *_i32(a,uint32(l0)+12)
fL= *_i32(a,uint32(fK)+4)
if fL==0{goto z
}
Fn17286(m,l4)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
G=524304
bP=169
i=Fn17759(m,l0)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
if i==0{d=G
e=bM
f=bP
goto b
}
b=Fn17759(m,l0)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
if b==0{goto A
}
if l3==0{goto B
}
fV=Fn17760(m,i,l3)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
if fV!=0{goto e
}
d=G
e=b
f=180
b:Fn17928(m)
a=m.M
i4=m.ExcPending
if i4!=0{goto a
}
Fn17929(m,9122186,f,8677078)
a=m.M
i5=m.ExcPending
if i5!=0{goto a
}
fp=0
Fn17930(m,16,d,fp,fp)
a=m.M
i6=m.ExcPending
if i6!=0{goto a
}
bD=e
bE=bM
f:Fn17756(m,i)
a=m.M
i7=m.ExcPending
if i7!=0{goto a
}
Fn17757(m,bD)
a=m.M
i8=m.ExcPending
if i8!=0{goto a
}
if l4!=0{goto C
}
g:al=bE
goto c
a:return 0
y:Fn17928(m)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
Fn17929(m,9122186,157,8677078)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
bN=0
Fn17930(m,16,114,bN,bN)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
al=0
goto c
z:Fn17928(m)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
Fn17929(m,9122186,161,8677078)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
bO=0
Fn17930(m,16,164,bO,bO)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
al=0
goto c
A:d=G
e=0
f=bP
goto b
e:bQ= *_i32(a,uint32(i)+8)
fX= *_i32(a,uint32(bQ)+16)
*_i32(a,uint32(bQ)+16)=fX|4
bR= *_i32(a,uint32(i)+12)
fY= *_i32(a,uint32(bR)+16)
*_i32(a,uint32(bR)+16)=fY|4
bS= *_i32(a,uint32(i)+16)
fZ= *_i32(a,uint32(bS)+16)
*_i32(a,uint32(bS)+16)=fZ|4
bT= *_i32(a,uint32(l1)+8)
f0= *_i32(a,uint32(bT)+16)
*_i32(a,uint32(bT)+16)=f0|4
bU= *_i32(a,uint32(l1)+12)
f1= *_i32(a,uint32(bU)+16)
*_i32(a,uint32(bU)+16)=f1|4
bV= *_i32(a,uint32(l1)+16)
f2= *_i32(a,uint32(bV)+16)
*_i32(a,uint32(bV)+16)=f2|4
bW= *_i32(a,uint32(b)+8)
f3= *_i32(a,uint32(bW)+16)
*_i32(a,uint32(bW)+16)=f3|4
bX= *_i32(a,uint32(b)+12)
f4= *_i32(a,uint32(bX)+16)
*_i32(a,uint32(bX)+16)=f4|4
bY= *_i32(a,uint32(b)+16)
f5= *_i32(a,uint32(bY)+16)
*_i32(a,uint32(bY)+16)=f5|4
r=Fn17288(m,l4)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
h=Fn17288(m,l4)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
g=Fn17288(m,l4)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
if g==0{goto D
}
f9= *_i32(a,uint32(l0)+8)
ga= *_i32(a,uint32(l0)+12)
gb=Fn17381(m,r,f9,ga,l4)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
if gb==0{goto E
}
am=0
an= *_i32(a,uint32(r)+4)
ao=an-1
gd=int32(*_u8(a,uint32(r)+16))
if gd&4!=0{goto F
}
if an==0{goto G
}
gf= *_i32(a,uint32(r))
az= *_i32(a,uint32(gf+ao<<2))
ch=0
ci=16
aA=int32(uint32(az)>>(uint(ci)%32))
if aA!=0{goto H
}
cj=ch
I:if aA!=0{goto J
}
aB=az
K:aC=int32(uint32(aB)>>8)
if aC!=0{goto L
}
ck=0
M:if aC!=0{goto N
}
aD=aB
O:aE=int32(uint32(aD)>>4)
if aE!=0{goto P
}
cl=0
Q:if aE!=0{goto R
}
aF=aD
S:aG=int32(uint32(aF)>>2)
if aG!=0{goto T
}
cm=0
U:if aG!=0{goto V
}
cn=aF
W:z=ao<<5|base.B2i32(az!=ch)|cj|ck|cl|cm+base.B2i32(1<uint32(cn))
h:co=212
aH= *_i32(a,uint32(r)+4)
H=aH+2
gg=Fn17313(m,g,H)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
if gg==0{goto X
}
gi=Fn17313(m,h,H)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
if gi==0{goto Y
}
gk=Fn17312(m,g,l2)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
if gk==0{goto Z
}
gm= *_i32(a,uint32(g)+16)
*_i32(a,uint32(g)+16)=gm|4
aI=0
aJ= *_i32(a,uint32(g)+4)
aK=aJ-1
gn=int32(*_u8(a,uint32(g)+16))
if gn&4!=0{goto aa
}
if aJ==0{goto ab
}
gq= *_i32(a,uint32(g))
aV= *_i32(a,uint32(gq+aK<<2))
cH=0
cI=16
aW=int32(uint32(aV)>>(uint(cI)%32))
if aW!=0{goto ac
}
cJ=cH
ad:if aW!=0{goto ae
}
aX=aV
af:aY=int32(uint32(aX)>>8)
if aY!=0{goto ag
}
cK=0
ah:if aY!=0{goto ai
}
aZ=aX
aj:a0=int32(uint32(aZ)>>4)
if a0!=0{goto ak
}
cL=0
al:if a0!=0{goto am
}
a1=aZ
an:a2=int32(uint32(a1)>>2)
if a2!=0{goto ao
}
cM=0
ap:if a2!=0{goto aq
}
cN=a1
ar:a3=aK<<5|base.B2i32(aV!=cH)|cJ|cK|cL|cM+base.B2i32(1<uint32(cN))
i:if a3<=z{goto as
}
at:gs=Fn17352(m,g,g,r,l4)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
if gs!=0{goto j
}
d=524291
e=b
f=240
goto b
B:fS= *_i32(a,uint32(l0)+4)
fT=Fn17760(m,i,fS)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
if fT!=0{goto e
}
d=G
e=b
f=175
goto b
D:d=524291
e=b
f=193
goto b
E:d=524291
e=b
f=198
goto b
F:bZ= *_i32(a,uint32(r)+8)
if 0<bZ{goto au
}
cf=am
av:if an!=0{goto aw
}
cg=0
ax:z=cg
goto h
au:ge= *_i32(a,uint32(r))
ap=ge
ag=ao
b0=am
b1=bZ
b2=am
ay:if ag!=0{goto az
}
aq= -1
aA:b3=0
b4=16
ar= *_i32(a,uint32(ap))
as=int32(uint32(ar)>>(uint(b4)%32))
if as!=0{goto aB
}
b5=b3
aC:b6=0
if as!=0{goto aD
}
at=ar
aE:au=int32(uint32(at)>>8)
if au!=0{goto aF
}
b7=b6
aG:if au!=0{goto aH
}
av=at
aI:aw=int32(uint32(av)>>4)
if aw!=0{goto aJ
}
b8=0
aK:if aw!=0{goto aL
}
ax=av
aM:ay=int32(uint32(ax)>>2)
if ay!=0{goto aN
}
b9=0
aO:if ay!=0{goto aP
}
ca=ax
aQ:if ag!=0{goto aR
}
cb=b5|base.B2i32(ar!=b6)|b7|b8|b9+base.B2i32(1<uint32(ca))
aS:cc=(aq^-1)&32+b0+cb
cd=1
ce=b1-cd
if ce!=0{ap=ap+4
ag=ag-cd
b0=cc
b1=ce
b2=aq
goto ay
}
cf=cc
goto av
az:aq=b2
goto aA
aB:b5=b4
goto aC
aD:at=as
goto aE
aF:b7=8
goto aG
aH:av=au
goto aI
aJ:b8=4
goto aK
aL:ax=aw
goto aM
aN:b9=2
goto aO
aP:ca=ay
goto aQ
aR:cb=b3
goto aS
aw:cg=cf
goto ax
G:z=0
goto h
H:cj=ci
goto I
J:aB=aA
goto K
L:ck=8
goto M
N:aD=aC
goto O
P:cl=4
goto Q
R:aF=aE
goto S
T:cm=2
goto U
V:cn=aG
goto W
X:d=524291
e=b
f=co
goto b
Y:d=524291
e=b
f=co
goto b
Z:d=524291
e=b
f=228
goto b
j:gu=Fn17645(m,g,aH)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
if gu==0{goto aT
}
gw=Fn17348(m,h,g,r)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
if gw==0{goto aU
}
gy=Fn17645(m,h,aH+1)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
if gy==0{goto aV
}
gA= *_i32(a,uint32(h)+16)
*_i32(a,uint32(h)+16)=gA|4
gB=Fn17348(m,g,h,r)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
if gB==0{goto aW
}
a4=0
if z<a4{a5=a4
goto k
}
cO=int32(uint32(z)>>5)
gD= *_i32(a,uint32(h)+4)
if gD<=cO{a5=a4
goto k
}
gE= *_i32(a,uint32(h))
gF= *_i32(a,uint32(gE+cO<<2))
a5=int32(uint32(gF)>>(uint(z)%32))&1
k:a6=0
gG= *_i32(a,uint32(h)+4)
cP= *_i32(a,uint32(g)+4)
gH=m.G0
I=gH-16
if a5!=0{goto aX
}
j=a6
aY: *_i32(a,uint32(I)+12)=j
cQ=j&(cP^gG)
*_i32(a,uint32(g)+4)=cP^cQ
gI= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=gI^cQ
cR= *_i32(a,uint32(g)+12)
gJ= *_i32(a,uint32(h)+12)
*_i32(a,uint32(I)+12)=j
cS=j&(cR^gJ)
*_i32(a,uint32(g)+12)=cR^cS
gK= *_i32(a,uint32(h)+12)
*_i32(a,uint32(h)+12)=gK^cS
cT= *_i32(a,uint32(g)+16)
gL= *_i32(a,uint32(h)+16)
*_i32(a,uint32(I)+12)=j
cU=j&(cT^gL)&4
*_i32(a,uint32(g)+16)=cT^cU
gM= *_i32(a,uint32(h)+16)
*_i32(a,uint32(h)+16)=gM^cU
if H<=0{goto l
}
cV= *_i32(a,uint32(h))
cW= *_i32(a,uint32(g))
if H!=1{goto aZ
}
c5=a6
a0:c6=c5<<2
a9=cV+c6
gR= *_i32(a,uint32(a9))
c7=c6+cW
c8= *_i32(a,uint32(c7))
*_i32(a,uint32(I)+12)=j
c9=j&(c8^gR)
*_i32(a,uint32(c7))=c8^c9
gS= *_i32(a,uint32(a9))
*_i32(a,uint32(a9))=gS^c9
l:y=297
gT= *_i32(a,uint32(b)+8)
gU= *_i32(a,uint32(l0)+40)
c= *_i32(a,uint32(gU)+4)
gV=Fn17313(m,gT,c)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
if gV==0{goto a1
}
gX= *_i32(a,uint32(b)+12)
gY=Fn17313(m,gX,c)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
if gY==0{goto a2
}
g0= *_i32(a,uint32(b)+16)
g1=Fn17313(m,g0,c)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
if g1==0{goto a3
}
g3= *_i32(a,uint32(l1)+8)
g4=Fn17313(m,g3,c)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
if g4==0{goto a4
}
g6= *_i32(a,uint32(l1)+12)
g7=Fn17313(m,g6,c)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
if g7==0{goto a5
}
g9= *_i32(a,uint32(l1)+16)
ha=Fn17313(m,g9,c)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
if ha==0{goto a6
}
hc= *_i32(a,uint32(i)+8)
hd=Fn17313(m,hc,c)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
if hd==0{goto a7
}
hf= *_i32(a,uint32(i)+12)
hg=Fn17313(m,hf,c)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
if hg==0{goto a8
}
hi= *_i32(a,uint32(i)+16)
hj=Fn17313(m,hi,c)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
if hj==0{goto a9
}
hl= *_i32(a,uint32(i)+20)
if hl==0{goto ba
}
bb:hp= *_i32(a,uint32(l0))
dc= *_i32(a,uint32(hp)+212)
if dc!=0{goto bc
}
hs=Fn17760(m,b,i)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
if hs==0{ba=0
goto m
}
hu=Fn17779(m,l0,l1,b,l4)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
ba=base.B2i32(hu!=0)
m:if ba==0{goto bd
}
if z<=0{ac=1
goto be
}
dd=1
de=dd
bb=z+dd
bf:bc=bb-2
bd=0
if bc<bd{Y=bd
goto n
}
df=int32(uint32(bc)>>5)
hw= *_i32(a,uint32(g)+4)
if hw<=df{Y=bd
goto n
}
hx= *_i32(a,uint32(g))
hy= *_i32(a,uint32(hx+df<<2))
Y=int32(uint32(hy)>>(uint(bc)%32))&1
n:ai=Y^de
A= *_i32(a,uint32(l1)+8)
s= *_i32(a,uint32(b)+8)
be=0
hz= *_i32(a,uint32(s)+4)
dg= *_i32(a,uint32(A)+4)
hA=m.G0
K=hA-16
if ai!=0{goto bg
}
k=be
bh: *_i32(a,uint32(K)+12)=k
dh=k&(dg^hz)
*_i32(a,uint32(A)+4)=dg^dh
hB= *_i32(a,uint32(s)+4)
*_i32(a,uint32(s)+4)=hB^dh
di= *_i32(a,uint32(A)+12)
hC= *_i32(a,uint32(s)+12)
*_i32(a,uint32(K)+12)=k
dj=k&(di^hC)
*_i32(a,uint32(A)+12)=di^dj
hD= *_i32(a,uint32(s)+12)
*_i32(a,uint32(s)+12)=hD^dj
dk= *_i32(a,uint32(A)+16)
hE= *_i32(a,uint32(s)+16)
*_i32(a,uint32(K)+12)=k
dl=k&(dk^hE)&4
*_i32(a,uint32(A)+16)=dk^dl
hF= *_i32(a,uint32(s)+16)
*_i32(a,uint32(s)+16)=hF^dl
if c<=0{goto o
}
dm= *_i32(a,uint32(s))
dn= *_i32(a,uint32(A))
if c!=1{goto bi
}
dw=be
bj:dx=dw<<2
bh=dm+dx
hK= *_i32(a,uint32(bh))
dy=dx+dn
dz= *_i32(a,uint32(dy))
*_i32(a,uint32(K)+12)=k
dA=k&(dz^hK)
*_i32(a,uint32(dy))=dz^dA
hL= *_i32(a,uint32(bh))
*_i32(a,uint32(bh))=hL^dA
o:B= *_i32(a,uint32(l1)+12)
t= *_i32(a,uint32(b)+12)
bi=0
hM= *_i32(a,uint32(t)+4)
dB= *_i32(a,uint32(B)+4)
hN=m.G0
N=hN-16
if ai!=0{goto bk
}
l=bi
bl: *_i32(a,uint32(N)+12)=l
dC=l&(dB^hM)
*_i32(a,uint32(B)+4)=dB^dC
hO= *_i32(a,uint32(t)+4)
*_i32(a,uint32(t)+4)=hO^dC
dD= *_i32(a,uint32(B)+12)
hP= *_i32(a,uint32(t)+12)
*_i32(a,uint32(N)+12)=l
dE=l&(dD^hP)
*_i32(a,uint32(B)+12)=dD^dE
hQ= *_i32(a,uint32(t)+12)
*_i32(a,uint32(t)+12)=hQ^dE
dF= *_i32(a,uint32(B)+16)
hR= *_i32(a,uint32(t)+16)
*_i32(a,uint32(N)+12)=l
dG=l&(dF^hR)&4
*_i32(a,uint32(B)+16)=dF^dG
hS= *_i32(a,uint32(t)+16)
*_i32(a,uint32(t)+16)=hS^dG
if c<=0{goto p
}
dH= *_i32(a,uint32(t))
dI= *_i32(a,uint32(B))
if c!=1{goto bm
}
dR=bi
bn:dS=dR<<2
bl=dH+dS
hX= *_i32(a,uint32(bl))
dT=dS+dI
dU= *_i32(a,uint32(dT))
*_i32(a,uint32(N)+12)=l
dV=l&(dU^hX)
*_i32(a,uint32(dT))=dU^dV
hY= *_i32(a,uint32(bl))
*_i32(a,uint32(bl))=hY^dV
p:C= *_i32(a,uint32(l1)+16)
u= *_i32(a,uint32(b)+16)
bm=0
hZ= *_i32(a,uint32(u)+4)
dW= *_i32(a,uint32(C)+4)
h0=m.G0
P=h0-16
if ai!=0{goto bo
}
n=bm
bp: *_i32(a,uint32(P)+12)=n
dX=n&(dW^hZ)
*_i32(a,uint32(C)+4)=dW^dX
h1= *_i32(a,uint32(u)+4)
*_i32(a,uint32(u)+4)=h1^dX
dY= *_i32(a,uint32(C)+12)
h2= *_i32(a,uint32(u)+12)
*_i32(a,uint32(P)+12)=n
dZ=n&(dY^h2)
*_i32(a,uint32(C)+12)=dY^dZ
h3= *_i32(a,uint32(u)+12)
*_i32(a,uint32(u)+12)=h3^dZ
d0= *_i32(a,uint32(C)+16)
h4= *_i32(a,uint32(u)+16)
*_i32(a,uint32(P)+12)=n
d1=n&(d0^h4)&4
*_i32(a,uint32(C)+16)=d0^d1
h5= *_i32(a,uint32(u)+16)
*_i32(a,uint32(u)+16)=h5^d1
if c<=0{goto q
}
d2= *_i32(a,uint32(u))
d3= *_i32(a,uint32(C))
if c!=1{goto bq
}
ec=bm
br:ed=ec<<2
bp=d2+ed
ia= *_i32(a,uint32(bp))
ee=ed+d3
ef= *_i32(a,uint32(ee))
*_i32(a,uint32(P)+12)=n
eg=n&(ef^ia)
*_i32(a,uint32(ee))=ef^eg
ib= *_i32(a,uint32(bp))
*_i32(a,uint32(bp))=ib^eg
q:eh= *_i32(a,uint32(l1)+20)
ic= *_i32(a,uint32(b)+20)
ei=(eh^ic)&ai
*_i32(a,uint32(l1)+20)=ei^eh
id= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=id^ei
ie= *_i32(a,uint32(l0))
ej= *_i32(a,uint32(ie)+216)
if ej!=0{goto bs
}
ii=Fn17778(m,l0,b,l1,b,l4)
a=m.M
ij=m.ExcPending
if ij!=0{goto a
}
if ii==0{bq=0
goto r
}
ik=Fn17779(m,l0,l1,l1,l4)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
bq=base.B2i32(ik!=0)
r:if bq==0{goto bt
}
ek=bb-1
if 2<=ek{de=Y
bb=ek
goto bf
}
ac=Y
be:D= *_i32(a,uint32(l1)+8)
v= *_i32(a,uint32(b)+8)
br=0
im= *_i32(a,uint32(v)+4)
el= *_i32(a,uint32(D)+4)
in=m.G0
R=in-16
if ac!=0{goto bu
}
o=br
bv: *_i32(a,uint32(R)+12)=o
em=o&(el^im)
*_i32(a,uint32(D)+4)=el^em
io= *_i32(a,uint32(v)+4)
*_i32(a,uint32(v)+4)=io^em
en= *_i32(a,uint32(D)+12)
ip= *_i32(a,uint32(v)+12)
*_i32(a,uint32(R)+12)=o
eo=o&(en^ip)
*_i32(a,uint32(D)+12)=en^eo
iq= *_i32(a,uint32(v)+12)
*_i32(a,uint32(v)+12)=iq^eo
ep= *_i32(a,uint32(D)+16)
ir= *_i32(a,uint32(v)+16)
*_i32(a,uint32(R)+12)=o
eq=o&(ep^ir)&4
*_i32(a,uint32(D)+16)=ep^eq
is= *_i32(a,uint32(v)+16)
*_i32(a,uint32(v)+16)=is^eq
if c<=0{goto s
}
er= *_i32(a,uint32(v))
es= *_i32(a,uint32(D))
if c!=1{goto bw
}
eB=br
bx:eC=eB<<2
bu=er+eC
ix= *_i32(a,uint32(bu))
eD=eC+es
eE= *_i32(a,uint32(eD))
*_i32(a,uint32(R)+12)=o
eF=o&(eE^ix)
*_i32(a,uint32(eD))=eE^eF
iy= *_i32(a,uint32(bu))
*_i32(a,uint32(bu))=iy^eF
s:E= *_i32(a,uint32(l1)+12)
w= *_i32(a,uint32(b)+12)
bv=0
iz= *_i32(a,uint32(w)+4)
eG= *_i32(a,uint32(E)+4)
iA=m.G0
T=iA-16
if ac!=0{goto by
}
p=bv
bz: *_i32(a,uint32(T)+12)=p
eH=p&(eG^iz)
*_i32(a,uint32(E)+4)=eG^eH
iB= *_i32(a,uint32(w)+4)
*_i32(a,uint32(w)+4)=iB^eH
eI= *_i32(a,uint32(E)+12)
iC= *_i32(a,uint32(w)+12)
*_i32(a,uint32(T)+12)=p
eJ=p&(eI^iC)
*_i32(a,uint32(E)+12)=eI^eJ
iD= *_i32(a,uint32(w)+12)
*_i32(a,uint32(w)+12)=iD^eJ
eK= *_i32(a,uint32(E)+16)
iE= *_i32(a,uint32(w)+16)
*_i32(a,uint32(T)+12)=p
eL=p&(eK^iE)&4
*_i32(a,uint32(E)+16)=eK^eL
iF= *_i32(a,uint32(w)+16)
*_i32(a,uint32(w)+16)=iF^eL
if c<=0{goto t
}
eM= *_i32(a,uint32(w))
eN= *_i32(a,uint32(E))
if c!=1{goto bA
}
eW=bv
bB:eX=eW<<2
by=eM+eX
iK= *_i32(a,uint32(by))
eY=eX+eN
eZ= *_i32(a,uint32(eY))
*_i32(a,uint32(T)+12)=p
e0=p&(eZ^iK)
*_i32(a,uint32(eY))=eZ^e0
iL= *_i32(a,uint32(by))
*_i32(a,uint32(by))=iL^e0
t:F= *_i32(a,uint32(l1)+16)
x= *_i32(a,uint32(b)+16)
bz=0
iM= *_i32(a,uint32(x)+4)
e1= *_i32(a,uint32(F)+4)
iN=m.G0
V=iN-16
if ac!=0{goto bC
}
q=bz
bD: *_i32(a,uint32(V)+12)=q
e2=q&(e1^iM)
*_i32(a,uint32(F)+4)=e1^e2
iO= *_i32(a,uint32(x)+4)
*_i32(a,uint32(x)+4)=iO^e2
e3= *_i32(a,uint32(F)+12)
iP= *_i32(a,uint32(x)+12)
*_i32(a,uint32(V)+12)=q
e4=q&(e3^iP)
*_i32(a,uint32(F)+12)=e3^e4
iQ= *_i32(a,uint32(x)+12)
*_i32(a,uint32(x)+12)=iQ^e4
e5= *_i32(a,uint32(F)+16)
iR= *_i32(a,uint32(x)+16)
*_i32(a,uint32(V)+12)=q
e6=q&(e5^iR)&4
*_i32(a,uint32(F)+16)=e5^e6
iS= *_i32(a,uint32(x)+16)
*_i32(a,uint32(x)+16)=iS^e6
if c<=0{goto u
}
e7= *_i32(a,uint32(x))
e8= *_i32(a,uint32(F))
if c!=1{goto bE
}
fh=bz
bF:fi=fh<<2
bC=e7+fi
iX= *_i32(a,uint32(bC))
fj=fi+e8
fk= *_i32(a,uint32(fj))
*_i32(a,uint32(V)+12)=q
fl=q&(fk^iX)
*_i32(a,uint32(fj))=fk^fl
iY= *_i32(a,uint32(bC))
*_i32(a,uint32(bC))=iY^fl
u:fm= *_i32(a,uint32(l1)+20)
iZ= *_i32(a,uint32(b)+20)
fn=(fm^iZ)&ac
*_i32(a,uint32(l1)+20)=fn^fm
i0= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=i0^fn
i1= *_i32(a,uint32(l0))
fo= *_i32(a,uint32(i1)+220)
if fo==0{goto bG
}
i2=m.T0[fo].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,b,i,l4)
a=m.M
i3=m.ExcPending
if i3!=0{goto a
}
if i2!=0{goto bH
}
d=136
e=b
f=405
goto b
aa:cp= *_i32(a,uint32(g)+8)
if 0<cp{goto bI
}
cF=aI
bJ:if aJ!=0{goto bK
}
cG=0
bL:a3=cG
goto i
bI:gp= *_i32(a,uint32(g))
aL=gp
ah=aK
cq=aI
cr=cp
cs=aI
bM:if ah!=0{goto bN
}
aM= -1
bO:ct=0
cu=16
aN= *_i32(a,uint32(aL))
aO=int32(uint32(aN)>>(uint(cu)%32))
if aO!=0{goto bP
}
cv=ct
bQ:cw=0
if aO!=0{goto bR
}
aP=aN
bS:aQ=int32(uint32(aP)>>8)
if aQ!=0{goto bT
}
cx=cw
bU:if aQ!=0{goto bV
}
aR=aP
bW:aS=int32(uint32(aR)>>4)
if aS!=0{goto bX
}
cy=0
bY:if aS!=0{goto bZ
}
aT=aR
b0:aU=int32(uint32(aT)>>2)
if aU!=0{goto b1
}
cz=0
b2:if aU!=0{goto b3
}
cA=aT
b4:if ah!=0{goto b5
}
cB=cv|base.B2i32(aN!=cw)|cx|cy|cz+base.B2i32(1<uint32(cA))
b6:cC=(aM^-1)&32+cq+cB
cD=1
cE=cr-cD
if cE!=0{aL=aL+4
ah=ah-cD
cq=cC
cr=cE
cs=aM
goto bM
}
cF=cC
goto bJ
bN:aM=cs
goto bO
bP:cv=cu
goto bQ
bR:aP=aO
goto bS
bT:cx=8
goto bU
bV:aR=aQ
goto bW
bX:cy=4
goto bY
bZ:aT=aS
goto b0
b1:cz=2
goto b2
b3:cA=aU
goto b4
b5:cB=ct
goto b6
bK:cG=cF
goto bL
ab:a3=0
goto i
ac:cJ=cI
goto ad
ae:aX=aW
goto af
ag:cK=8
goto ah
ai:aZ=aY
goto aj
ak:cL=4
goto al
am:a1=a0
goto an
ao:cM=2
goto ap
aq:cN=a2
goto ar
as:gr= *_i32(a,uint32(g)+12)
if base.B2i32(gr!=0)==0{goto j
}
goto at
aT:d=524291
e=b
f=256
goto b
aU:d=524291
e=b
f=261
goto b
aV:d=524291
e=b
f=272
goto b
aW:d=524291
e=b
f=277
goto b
aX:j= -1
goto aY
aZ:X=cW
J=cV
cX=a6
b7:gN= *_i32(a,uint32(J))
cY= *_i32(a,uint32(X))
*_i32(a,uint32(I)+12)=j
cZ=j&(cY^gN)
*_i32(a,uint32(X))=cY^cZ
gO= *_i32(a,uint32(J))
*_i32(a,uint32(J))=gO^cZ
c0=4
a7=J+c0
gP= *_i32(a,uint32(a7))
c1=X+c0
c2= *_i32(a,uint32(c1))
*_i32(a,uint32(I)+12)=j
c3=j&(c2^gP)
*_i32(a,uint32(c1))=c2^c3
gQ= *_i32(a,uint32(a7))
*_i32(a,uint32(a7))=gQ^c3
c4=8
a8=cX+2
if H&2147483646!=a8{X=X+c4
J=J+c4
cX=a8
goto b7
}
if H&1==0{goto l
}
c5=a8
goto a0
a1:d=524291
e=b
f=y
goto b
a2:d=524291
e=b
f=y
goto b
a3:d=524291
e=b
f=y
goto b
a4:d=524291
e=b
f=y
goto b
a5:d=524291
e=b
f=y
goto b
a6:d=524291
e=b
f=y
goto b
a7:d=524291
e=b
f=y
goto b
a8:d=524291
e=b
f=y
goto b
a9:d=524291
e=b
f=y
goto b
ba:da=303
hm= *_i32(a,uint32(l0))
db= *_i32(a,uint32(hm)+108)
if db==0{d=G
e=b
f=da
goto b
}
hn=m.T0[db].(func(*base.Module,int32,int32,int32)int32)(m,l0,i,l4)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
if hn==0{d=G
e=b
f=da
goto b
}
goto bb
bc:hq=m.T0[dc].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,b,i,l4)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
ba=hq
goto m
bd:d=153
e=b
f=309
goto b
bt:d=162
e=b
f=390
goto b
bg:k= -1
goto bh
bi:Z=dn
L=dm
do=be
b8:hG= *_i32(a,uint32(L))
dp= *_i32(a,uint32(Z))
*_i32(a,uint32(K)+12)=k
dq=k&(dp^hG)
*_i32(a,uint32(Z))=dp^dq
hH= *_i32(a,uint32(L))
*_i32(a,uint32(L))=hH^dq
dr=4
bf=L+dr
hI= *_i32(a,uint32(bf))
ds=Z+dr
dt= *_i32(a,uint32(ds))
*_i32(a,uint32(K)+12)=k
du=k&(dt^hI)
*_i32(a,uint32(ds))=dt^du
hJ= *_i32(a,uint32(bf))
*_i32(a,uint32(bf))=hJ^du
dv=8
bg=do+2
if c&2147483646!=bg{Z=Z+dv
L=L+dv
do=bg
goto b8
}
if c&1==0{goto o
}
dw=bg
goto bj
bk:l= -1
goto bl
bm:aa=dI
O=dH
dJ=bi
b9:hT= *_i32(a,uint32(O))
dK= *_i32(a,uint32(aa))
*_i32(a,uint32(N)+12)=l
dL=l&(dK^hT)
*_i32(a,uint32(aa))=dK^dL
hU= *_i32(a,uint32(O))
*_i32(a,uint32(O))=hU^dL
dM=4
bj=O+dM
hV= *_i32(a,uint32(bj))
dN=aa+dM
dO= *_i32(a,uint32(dN))
*_i32(a,uint32(N)+12)=l
dP=l&(dO^hV)
*_i32(a,uint32(dN))=dO^dP
hW= *_i32(a,uint32(bj))
*_i32(a,uint32(bj))=hW^dP
dQ=8
bk=dJ+2
if c&2147483646!=bk{aa=aa+dQ
O=O+dQ
dJ=bk
goto b9
}
if c&1==0{goto p
}
dR=bk
goto bn
bo:n= -1
goto bp
bq:ab=d3
Q=d2
d4=bm
ca:h6= *_i32(a,uint32(Q))
d5= *_i32(a,uint32(ab))
*_i32(a,uint32(P)+12)=n
d6=n&(d5^h6)
*_i32(a,uint32(ab))=d5^d6
h7= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=h7^d6
d7=4
bn=Q+d7
h8= *_i32(a,uint32(bn))
d8=ab+d7
d9= *_i32(a,uint32(d8))
*_i32(a,uint32(P)+12)=n
ea=n&(d9^h8)
*_i32(a,uint32(d8))=d9^ea
h9= *_i32(a,uint32(bn))
*_i32(a,uint32(bn))=h9^ea
eb=8
bo=d4+2
if c&2147483646!=bo{ab=ab+eb
Q=Q+eb
d4=bo
goto ca
}
if c&1==0{goto q
}
ec=bo
goto br
bs:ig=m.T0[ej].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,b,i,l4)
a=m.M
ih=m.ExcPending
if ih!=0{goto a
}
bq=ig
goto r
bu:o= -1
goto bv
bw:ad=es
S=er
et=br
cb:it= *_i32(a,uint32(S))
eu= *_i32(a,uint32(ad))
*_i32(a,uint32(R)+12)=o
ev=o&(eu^it)
*_i32(a,uint32(ad))=eu^ev
iu= *_i32(a,uint32(S))
*_i32(a,uint32(S))=iu^ev
ew=4
bs=S+ew
iv= *_i32(a,uint32(bs))
ex=ad+ew
ey= *_i32(a,uint32(ex))
*_i32(a,uint32(R)+12)=o
ez=o&(ey^iv)
*_i32(a,uint32(ex))=ey^ez
iw= *_i32(a,uint32(bs))
*_i32(a,uint32(bs))=iw^ez
eA=8
bt=et+2
if c&2147483646!=bt{ad=ad+eA
S=S+eA
et=bt
goto cb
}
if c&1==0{goto s
}
eB=bt
goto bx
by:p= -1
goto bz
bA:ae=eN
U=eM
eO=bv
cc:iG= *_i32(a,uint32(U))
eP= *_i32(a,uint32(ae))
*_i32(a,uint32(T)+12)=p
eQ=p&(eP^iG)
*_i32(a,uint32(ae))=eP^eQ
iH= *_i32(a,uint32(U))
*_i32(a,uint32(U))=iH^eQ
eR=4
bw=U+eR
iI= *_i32(a,uint32(bw))
eS=ae+eR
eT= *_i32(a,uint32(eS))
*_i32(a,uint32(T)+12)=p
eU=p&(eT^iI)
*_i32(a,uint32(eS))=eT^eU
iJ= *_i32(a,uint32(bw))
*_i32(a,uint32(bw))=iJ^eU
eV=8
bx=eO+2
if c&2147483646!=bx{ae=ae+eV
U=U+eV
eO=bx
goto cc
}
if c&1==0{goto t
}
eW=bx
goto bB
bC:q= -1
goto bD
bE:af=e8
W=e7
e9=bz
cd:iT= *_i32(a,uint32(W))
fa= *_i32(a,uint32(af))
*_i32(a,uint32(V)+12)=q
fb=q&(fa^iT)
*_i32(a,uint32(af))=fa^fb
iU= *_i32(a,uint32(W))
*_i32(a,uint32(W))=iU^fb
fc=4
bA=W+fc
iV= *_i32(a,uint32(bA))
fd=af+fc
fe= *_i32(a,uint32(fd))
*_i32(a,uint32(V)+12)=q
ff=q&(fe^iV)
*_i32(a,uint32(fd))=fe^ff
iW= *_i32(a,uint32(bA))
*_i32(a,uint32(bA))=iW^ff
fg=8
bB=e9+2
if c&2147483646!=bB{af=af+fg
W=W+fg
e9=bB
goto cd
}
if c&1==0{goto u
}
fh=bB
goto bF
bG:bD=b
bE=1
goto f
bH:bD=b
bE=1
goto f
C:fq= *_i32(a,uint32(l4)+36)
if fq!=0{goto ce
}
i9= *_i32(a,uint32(l4)+24)
fr=i9-1
*_i32(a,uint32(l4)+24)=fr
bF= *_i32(a,uint32(l4)+32)
ja= *_i32(a,uint32(l4)+20)
aj= *_i32(a,uint32(ja+fr<<2))
if uint32(bF)<=uint32(aj){goto v
}
fs= *_i32(a,uint32(l4)+12)
ak=bF-aj
*_i32(a,uint32(l4)+12)=fs-ak
bG=1
bH=(fs-bG)&15
if ak&bG==0{bI=ak
bJ=bH
goto w
}
ft=1
fu=ak-ft
if bH!=0{bI=fu
bJ=bH-ft
goto w
}
jb= *_i32(a,uint32(l4)+4)
jc= *_i32(a,uint32(jb)+320)
*_i32(a,uint32(l4)+4)=jc
bI=fu
bJ=15
w:if bF==aj+bG{goto v
}
bK=bJ
fv=bI
cf:if bK==0{goto cg
}
bL=bK-1
ch:if bL!=0{goto ci
}
jf= *_i32(a,uint32(l4)+4)
jg= *_i32(a,uint32(jf)+320)
*_i32(a,uint32(l4)+4)=jg
fw=15
cj:fx=fv-2
if fx!=0{bK=fw
fv=fx
goto cf
}
v: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=aj
goto g
ce: *_i32(a,uint32(l4)+36)=fq-1
goto g
cg:jd= *_i32(a,uint32(l4)+4)
je= *_i32(a,uint32(jd)+320)
*_i32(a,uint32(l4)+4)=je
bL=15
goto ch
ci:fw=bL-1
goto cj
}
func Fn18118(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,ac,b,ad,ae,A,af,ag,ah,ai,aj,ak,c,al,am,an int32
var p,ao,B,ap,C,aq,ar,D,as,at,au,av,E,aw,q,F int32
var ax,ay,G,az,aA,aB,aC,H,aD,r,aE,aF,I,aG,aH,aI int32
var aJ,J,aK,aL,aM,K,aN,g,L,s,aO,h,aP,d,aQ,i int32
var aR,aS,aT,N,aU,aV,aW,aX,aY,j,aZ,a0,O,a1,a2,a3 int32
var k,t,a4,e,u,v,l,a5,a6,a7,n,a8,a9,P,ba,bb int32
var bc,bd,be,bf,bg,bh,bi,bj,w,Q,bk,x,bl,bm,R,bn int32
var bo,bp,bq,S,br,y,bs,bt,bu,bv,T,bw,bx,by,bz,U int32
var bA,z,bB,bC,V,bD,bE,bF,bG,bH,W,X,bI,bJ,Y,bK int32
var Z,aa,bL,bM,bN,bO,bP,bQ,bR,bS,bT,f int32
var bU,ab int64
_,_,_,_=aX,bE,bM,bQ
o=0
ac=m.G0
b=ac-48
m.G0=b
if l0==o{goto n
}
ag= *_i32(a,uint32(l0)+12)
if ag!=0{goto h
}
ah= *_i32(a,uint32(l0)+52)
if ah!=0{goto h
}
Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9118624,357,8412222)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17930(m,59,524550,8417543,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
f=o
d:m.G0=b+48
return f
n:Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9118624,352,8412222)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
A=0
Fn17930(m,59,786690,A,A)
a=m.M
af=m.ExcPending
if af==0{f=o
goto d
}
a:return 0
h:c=Fn18827(m,56,9128963,613)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if c==0{goto o
}
B= *_i32(a,uint32(l0)+48)
if B!=0{goto p
}
q:if l2!=0{goto r
}
C=0
s:if C==0{goto t
}
at= *_i32(a,uint32(c)+52)
if at!=0{goto u
}
*_i32(a,uint32(c)+4)=l2
q=1
i:if q==0{goto c
}
if l3!=0{goto v
}
w:if c==0{goto x
}
aH= *_i32(a,uint32(c)+52)
if aH!=0{goto y
}
if l1==0{goto z
}
*_i32(a,uint32(c))=l1
g=1
f:if g==0{goto c
}
L= *_i32(a,uint32(l0)+48)
if L==0{goto e
}
s= *_i32(a,uint32(L)+20)
if s==0{goto A
}
aO= *_i32(a,uint32(s)+40)
h=aO
B:aP= *_i32(a,uint32(l0)+48)
if aP==0{goto e
}
d=Fn18827(m,20,9118624,252)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if d==0{goto c
}
i=Fn19435(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if i!=0{goto C
}
D: *_i32(a,uint32(b)+40)=i
if i==0{goto E
}
aV=0
*_u8(a,uint32(b)+44)=uint8(aV)
aW= *_i32(a,uint32(l0)+48)
aX=Fn18437(m,aW,11369,b+40)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
j= *_i32(a,uint32(b)+40)
aZ=int32(*_u8(a,uint32(b)+44))
if aZ&1!=0{goto F
}
*_i32(a,uint32(b))=j
O=0
*_i32(a,uint32(b)+28)=O
*_i32(a,uint32(b)+16)=s
*_i32(a,uint32(b)+4)=O
*_i32(a,uint32(b)+20)=c
bU= *_i64(a,uint32(c)+4)
*_i64(a,uint32(b)+8)=base.I64_rotl(bU,int64(32))
a1=Fn18764(m,h)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if j==0{goto G
}
a3= *_i32(a,uint32(j))
k=a3
H:if 0<k{goto I
}
J:ba=0
*_u8(a,uint32(b)+24)=uint8(ba)
Fn18108(m,h,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc=int32(*_u8(a,uint32(b)+24))
bd=bc|1
*_u8(a,uint32(b)+24)=uint8(bd)
Fn18108(m,h,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(b)+4)
Fn18829(m,bf,9118624,313)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(b)+40)
Fn19439(m,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(b)+28)
if bj==0{goto K
}
Fn17928(m)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
Fn17929(m,9118624,316,8412282)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
V=0
Fn17930(m,59,524303,V,V)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
b:bQ=Fn18102(m,c,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn18829(m,d,9118624,337)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
c:Fn18110(m,c)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
f=0
goto d
o:Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9118624,363,8412222)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
p=0
Fn17930(m,59,524347,p,p)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
f=p
goto d
p:ap= *_i32(a,uint32(B)+20)
if ap!=0{}
goto q
r:C=c
goto s
t:Fn17928(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17929(m,9133638,196,8915498)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
D=0
Fn17930(m,59,786690,D,D)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
q=0
goto i
u:Fn17928(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn17929(m,9133638,201,8915498)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
E=0
Fn17930(m,59,786689,E,E)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
q=0
goto i
v:if l3!=0{goto L
}
F=0
M:if F==0{goto N
}
aA= *_i32(a,uint32(c)+52)
if aA!=0{goto O
}
*_i32(a,uint32(c)+8)=l3
r=1
j:if r==0{goto c
}
goto w
L:F=c
goto M
N:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9133638,213,8908497)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
G=0
Fn17930(m,59,786690,G,G)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
r=0
goto j
O:Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9133638,218,8908497)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
H=0
Fn17930(m,59,786689,H,H)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
r=0
goto j
x:Fn17928(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn17929(m,9133638,174,8724588)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
I=0
Fn17930(m,59,786690,I,I)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
g=0
goto f
y:Fn17928(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn17929(m,9133638,179,8724588)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
J=0
Fn17930(m,59,786689,J,J)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
g=0
goto f
z:Fn17928(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn17929(m,9133638,184,8724588)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
K=0
Fn17930(m,59,524550,K,K)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
g=0
goto f
P:bO= *_i32(a,uint32(b)+40)
Fn19439(m,bO)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto b
e:if c==0{goto Q
}
bH= *_i32(a,uint32(c)+52)
if bH==0{goto R
}
W=369
X=786689
S:Fn17928(m)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Fn17929(m,9133638,W,9150204)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
Y=0
Fn17930(m,59,X,Y,Y)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Z=0
T:if Z==0{goto c
}
aa=1
*_i32(a,uint32(c)+52)=aa
bL= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+40)=bL
*_i64(a,uint32(b)+12)= -4294967292
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+4)=aa
*_i32(a,uint32(b))=8552160
*_i32(a,uint32(b)+36)=0
ab=0
*_i64(a,uint32(b)+28)=ab
*_i64(a,uint32(b)+20)=ab
bM=Fn18109(m,c,b)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
f=c
goto d
A:h=0
goto B
C: *_i32(a,uint32(i)+24)=11368
goto D
E:Fn17928(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn17929(m,9118624,261,8412282)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
N=0
Fn17930(m,59,524303,N,N)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
F:Fn19439(m,j)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
G:k= -1
goto H
I:t=Fn18720(m,k,4,9118624,288)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(b)+4)=t
if t==0{goto P
}
e=0
u=t
U:v= *_i32(a,uint32(b)+40)
l=0
if v==l{n=l
goto g
}
if e<0{n=l
goto g
}
a5= *_i32(a,uint32(v))
if a5<=e{n=l
goto g
}
a6= *_i32(a,uint32(v)+4)
a7= *_i32(a,uint32(a6+e<<2))
n=a7
g:a8=Fn18763(m,a1,n)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(u))=a8
P=e+1
if k!=P{e=P
u=u+4
goto U
}
goto J
V:bE=Fn18102(m,c,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn18829(m,d,9118624,337)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto e
K:w=0
if c==w{x=w
goto k
}
Q= *_i32(a,uint32(c)+12)
if Q==0{x=w
goto k
}
bk=Fn19452(m,Q)
a=m.M
x=bk
k:if x==0{goto V
}
if c==0{goto W
}
bo= *_i32(a,uint32(c)+52)
if bo!=0{goto X
}
*_i32(a,uint32(c)+16)=11371
y=1
l:if y==0{goto b
}
bs=Fn18102(m,c,d)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{goto b
}
if c==0{goto Y
}
bx= *_i32(a,uint32(c)+52)
if bx!=0{goto Z
}
*_i32(a,uint32(c)+20)=11372
z=1
m:if z==0{goto b
}
*_i32(a,uint32(d)+4)=l1
*_i32(a,uint32(d))=l0
goto e
W:Fn17928(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn17929(m,9133638,387,8517383)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
R=0
Fn17930(m,59,786690,R,R)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
y=0
goto l
X:Fn17928(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Fn17929(m,9133638,392,8517383)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
S=0
Fn17930(m,59,786689,S,S)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
y=0
goto l
Y:Fn17928(m)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Fn17929(m,9133638,421,8687924)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
T=0
Fn17930(m,59,786690,T,T)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
z=0
goto m
Z:Fn17928(m)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Fn17929(m,9133638,426,8687924)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
U=0
Fn17930(m,59,786689,U,U)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
z=0
goto m
R:Z=1
goto T
Q:W=364
X=786690
goto S
}
func Fn19521(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,aR,b,aS,aT,aU,aV,R,aW,aX,aY,aZ,a0,t,a1,a2 int32
var a3,S,a4,a5,a6,a7,a8,a9,ba,bb,T,bc,bd,be,bf,bg int32
var bh,bi,bj,bk,bl,bm,u,bn,bo,bp,bq,br,f,bs,bt,bu int32
var bv,bw,bx,v,w,x,y,z,A,by,o,bz,U,bA,bB,bC int32
var B,V,W,C,X,Y,D,bD,bE,E,bF,Z,aa,ab,bG,bH int32
var F,ac,ad,ae,af,ag,ah,ai,j,G,H,I,J,K,L,aj int32
var ak,al,bI,am,an,ao,ap,aq,bJ,bK,ar,as,p,h,k,i int32
var bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,at,au,av,aw,ax int32
var ay,bW,bX,bY,bZ,q,N,az,aA,O,l,b0,b1,aB,b2,aC int32
var P,b3,r,d,b4,b5,b6,aD,n,s,b7,b8,b9,e,ca,cb int32
var cc,aE,cd,ce,cf,aF,aG,cg,ch,ci,cj,ck,cl,aH,cm,cn int32
var co,cp,aI,cq,aJ,cr,aK,aL,cs,ct,cu,cv,cw,c,cx,aM int32
var aN,aO,cy,cz,Q,cA,aP,aQ int32
g=0
aR=m.G0
b=aR-192
m.G0=b
aS=Fn17210(m,l0,9791423,21)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS<=0{goto c
}
aU=Fn17210(m,l0,9792802,10)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU<=0{goto c
}
R=Fn19869(m,l1)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if R==0{goto l
}
*_i32(a,uint32(b)+180)=R
*_i32(a,uint32(b)+176)=9844351
aZ=Fn17237(m,l0,9824977,b+176)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ<=0{goto c
}
m: *_i32(a,uint32(b)+144)=32
t=0
a1=Fn17237(m,l0,9135896,b+144)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1<=0{c=t
goto b
}
a3= *_i32(a,uint32(l1)+16)
S=0
a4=Fn17025(m,l0,a3,S,S)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4<=0{c=t
goto b
}
a6=Fn17210(m,l0,9843598,1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6<=0{c=t
goto b
}
a8=Fn17210(m,l0,9792323,33)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8<=0{goto c
}
*_i32(a,uint32(b)+128)=9844351
ba=Fn17237(m,l0,9613403,b+128)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba<=0{goto c
}
T=b+188
bc= *_i32(a,uint32(l1)+20)
if T!=0{goto n
}
o:bf= *_i32(a,uint32(b)+188)
bg=Fn17011(m,l0,bf)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg<=0{goto c
}
bi=Fn17213(m,l0,9843598)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi<=0{goto c
}
if l1!=0{goto p
}
u=0
q:if u==0{goto r
}
bq=Fn18589(m,l0,u)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq<=0{goto c
}
s: *_i32(a,uint32(b)+96)=9844351
f=0
bs=Fn17237(m,l0,9791942,b+96)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs<=0{c=f
goto b
}
bu= *_i32(a,uint32(l1)+24)
bv=Fn19452(m,bu)
a=m.M
if bv!=0{goto t
}
*_i32(a,uint32(b)+64)=9844351
bY=Fn17237(m,l0,9824747,b- -64)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY<=0{c=f
goto b
}
f:q=0
if l1==q{r=q
goto d
}
N= *(*int32)(unsafe.Add(a,_consts[63]))
if N==0{r=q
goto d
}
az= *_i32(a,uint32(N))
if az!=0{goto u
}
v:P=Fn19435(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if P!=0{goto w
}
x:r=P
d:d=r
y:if d!=0{goto z
}
A:aK=b+188
aL=b+184
if aL!=0{goto B
}
C:if aK!=0{goto D
}
E:ct= *_i32(a,uint32(b)+188)
cu= *_i32(a,uint32(b)+184)
cv=Fn19525(m,l0,ct,cu)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if cv!=0{aP=b
aQ=1
goto F
}
c:c=0
b:Fn19451(m,c,10593)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
aM=212
aN=b
aO=524295
G:Fn17928(m)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
Fn17929(m,9124557,aM,8429518)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
Q=0
Fn17930(m,11,aO,Q,Q)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
aP=aN
aQ=Q
F:m.G0=aP+192
return aQ
a:return 0
l: *_i64(a,uint32(b)+164)=1
*_i32(a,uint32(b)+160)=9844351
aX=Fn17237(m,l0,9823332,b+160)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if 0<aX{goto m
}
goto c
n:bd= *_i32(a,uint32(bc))
be= *_i32(a,uint32(bd))
*_i32(a,uint32(T))=be
goto o
p:bk= *_i32(a,uint32(l1)+20)
bl=Fn20001(m,bk)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
u=bl
goto q
r: *_i32(a,uint32(b)+112)=9844351
bn=Fn17237(m,l0,9722974,b+112)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn<=0{goto c
}
Fn19484(m,l0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto s
t:bw= *_i32(a,uint32(l1)+24)
bx=Fn19452(m,bw)
a=m.M
if bx<=0{goto f
}
v=g
w=g
x=g
y=g
z=g
A=g
H:by= *_i32(a,uint32(l1)+24)
o=Fn19808(m,by,A)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
U=Fn19815(m,o)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=Fn19065(m,U)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
B=0
V= *(*int32)(unsafe.Add(a,_consts[63]))
W= *_i32(a,uint32(V))
if W==B{D=B
goto g
}
C=V+4
X=W
I:if bB!=X{goto J
}
D=1
g:if D!=0{at=v
au=w
av=x
aw=y
ax=z
goto h
}
*_i32(a,uint32(b)+80)=9844351
bD=Fn17237(m,l0,8604499,b+80)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD<=0{c=f
goto b
}
E=Fn17011(m,l0,U)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if E<=0{goto K
}
ab=0
if o==ab{goto L
}
bG= *_i32(a,uint32(o)+4)
bH=Fn19452(m,bG)
a=m.M
F=bH
M:if F==0{goto N
}
ac=v
ad=ab
ae=x
af=y
ag=F
ah=z
ai=0
O:j=ac
G=E
H=ad
I=ae
J=ai
K=af
L=ah
i:if J==0{goto P
}
ao=1
if 0<j{goto Q
}
ap=j
R:aq=j+ao
S:bJ=Fn17210(m,l0,9718121,1)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ!=1{c=f
goto b
}
ar=1
as=aq-ar
if ar<as{aq=as
goto S
}
p=ap-1
h=I
k=K
i=L
T:bL=Fn17213(m,l0,9362624)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL<=0{c=f
goto b
}
if 22<uint32(k){goto j
}
if int32(1)<<(uint(k)%32)&6033408==0{goto j
}
bN= *_i32(a,uint32(i)+8)
bO= *_i32(a,uint32(i))
bP=Fn17210(m,l0,bN,bO)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(i))
if bP!=bR{c=f
goto b
}
bS=Fn17213(m,l0,9843598)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if 0<bS{goto k
}
c=f
goto b
J:Y= *_i32(a,uint32(C))
if Y!=0{C=C+4
X=Y
goto I
}
D=B
goto g
h:ay=A+1
bW= *_i32(a,uint32(l1)+24)
bX=Fn19452(m,bW)
a=m.M
if ay<bX{v=at
w=au
x=av
y=aw
z=ax
A=ay
goto H
}
goto f
U:ac=25-E
ad=w
ae=aa
af=Z
ag=aa
ah=Z
ai=1
goto O
K:Z=0
aa=1
goto U
L:F=0
goto M
N:aM=133
aN=b
aO=138
goto G
P:aj=25-G
ak=H+1
al=Fn19816(m,o,H)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
am= *_i32(a,uint32(al)+4)
an= *_i32(a,uint32(al))
if 24<G{p=aj
h=ak
k=an
i=am
goto T
}
j=aj
I=ak
J=1
K=an
L=am
goto i
Q:ap=ao
goto R
k:if ag<=h{at=p
au=h
av=h
aw=k
ax=i
goto h
}
j=p
G=p
H=h
I=h
J=0
K=k
L=i
goto i
j:bU=Fn17213(m,l0,9758577)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bU<=0{c=f
goto b
}
goto k
u:aA=az
O=N+4
V:l=Fn19866(m,l1,aA)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if l==0{r=q
goto d
}
if l==0{goto W
}
b1= *_i32(a,uint32(l))
aB=b1
X:if 0<aB{d=l
goto y
}
Fn19439(m,l)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
aC= *_i32(a,uint32(O))
if aC!=0{aA=aC
O=O+4
goto V
}
goto v
W:aB= -1
goto X
w: *_i32(a,uint32(P)+24)=12225
goto x
z: *_i32(a,uint32(b)+48)=9844351
b4=Fn17237(m,l0,9791758,b+48)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4<=0{c=d
goto b
}
if d==0{goto Y
}
b6= *_i32(a,uint32(d))
aD=b6
Z:if 0<aD{goto aa
}
ab:Fn19451(m,d,10593)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto A
Y:aD= -1
goto Z
aa:n=0
ac:s=0
if d==s{e=s
goto e
}
if n<0{e=s
goto e
}
b7= *_i32(a,uint32(d))
if b7<=n{e=s
goto e
}
b8= *_i32(a,uint32(d)+4)
b9= *_i32(a,uint32(b8+n<<2))
e=b9
e: *_i32(a,uint32(b)+32)=9844351
ca=Fn17237(m,l0,8604269,b+32)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ca<=0{c=d
goto b
}
if e==0{goto ad
}
cc= *_i32(a,uint32(e))
aE=cc
ae:cd=Fn17011(m,l0,aE)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd<=0{c=d
goto b
}
if e==0{goto af
}
cf= *_i32(a,uint32(e)+4)
aF=base.B2i32(0<cf)
ag:if aF!=0{goto ah
}
aG=9844351
ai: *_i32(a,uint32(b)+16)=aG
cg=Fn17237(m,l0,9741790,b+16)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if cg<=0{c=d
goto b
}
ci=Fn19713(m,l0,e,20)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if ci==0{goto aj
}
ak:co=Fn17210(m,l0,9843598,1)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if co<=0{c=d
goto b
}
aI=n+1
if d==0{goto al
}
cq= *_i32(a,uint32(d))
aJ=cq
am:if aI<aJ{n=aI
goto ac
}
goto ab
ad:aE=0
goto ae
af:aF=0
goto ag
ah:aG=8804891
goto ai
aj: *_i32(a,uint32(b))=9844351
ck=Fn17237(m,l0,8604510,b)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if ck<=0{c=d
goto b
}
if e!=0{goto an
}
aH=0
ao:cm=Fn19520(m,l0,aH)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if cm<=0{c=d
goto b
}
goto ak
an:aH=e+8
goto ao
al:aJ= -1
goto am
B:cs= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(aL))=cs
goto C
D: *_i32(a,uint32(aK))=l1+28
goto E
}
func Fn21917(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,cb,i,bx,by,c,b,r,s,B,C,D,E,t,u,v int32
var w,x,y,z,A,F,G,H,I,J,K,cc,cd,ce,cf,cg int32
var ch,bz,bA,ci,aA,bB,cj,bC,ck,cl,cm,cn,co,cp,cq,cr int32
var cs,ct,cu,cv,bD,cw,bE,W,cx,cy,cz,L,N,e,f,g int32
var h,O,P,Q,R,S,T,U,V,j,k,l,n,o,p,bF int32
var bG,Z,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,aB int32
var cN,aC,aD,cO,aE,bH,aF,cP,ai,bI,aG,aH,aI,bJ,aa,aj int32
var ak,bK,bL,aJ,aK,bM,cQ,al,aL,cR,aM,cS,aN,aO,cT,aP int32
var bN,aQ,cU,am,bO,aR,aS,aT,bP,ab,an,ao,bQ,bR,aU,aV int32
var bS,cV,ap,aW,cW,aX,cX,aY,aq,cY,aZ,bT,ae,cZ,bU,a0 int32
var a1,a2,bV,ac,ar,as,bW,bX,a3,a4,bY,c0,a5,bZ,a6,b0 int32
var c1,a7,a8,a9,b1,ad,at,au,b2,b3,ba,bb,b4,c2,c3,af int32
var av,bc,c4,aw,c5,Y,ax,ay,bd,c6,be,c7,X,c8,bf,ah int32
var az,bg,c9,da,db,dc,dd,de,df,dg,dh,di,dj,dk,b5,dl int32
var ag,bh,b6,b7,b8,bi,dm,dn,do,dp,bj,b9,bk,dq,ca,dr int32
var ds,dt,q int32
var bl,bm,bn,du,dv,dw,dx,bo,bp,bq,dy,dz,dA,dB,br,bs int64
var bt,bu,bv,bw,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN int64
var dO,dP,dQ,dR,dS,dT,dU,dV int64
d=0
cb=m.G0
i=cb-304
m.G0=i
if l0==d{goto f
}
bx=1
if l1==0{q=bx
goto b
}
by= *_i32(a,uint32(l1))
if by==0{q=bx
goto b
}
c=l1
b=by
r=0
s=d
B=d
C=d
D=d
E=d
t=d
u=d
v=d
w=d
x=d
y=d
z=d
A=d
F=d
G=d
H=d
I=d
J=d
K=d
x:cc=int32(*_u8(a,uint32(b)))
switch cc-98{case 0:goto y
default:L=r
N=s
e=B
f=C
g=D
h=E
O=t
P=u
Q=v
R=w
S=x
T=y
U=z
V=A
j=F
k=G
l=H
n=I
o=J
p=K
case 3:goto z
case 9:goto A
case 11:goto B
case 14:goto C
case 16:goto D
case 17:goto E
}
d:bF=c+20
bG= *_i32(a,uint32(bF))
if bG!=0{c=bF
b=bG
r=L
s=N
B=e
C=f
D=g
E=h
t=O
u=P
v=Q
w=R
x=S
y=T
z=U
A=V
F=j
G=k
H=l
I=n
J=o
K=p
goto x
}
Z= *_i32(a,uint32(l0))
if j!=0{goto F
}
G:if o!=0{goto H
}
I:if l!=0{goto J
}
K:if p!=0{goto L
}
M:if g==0{goto h
}
cM= *_i32(a,uint32(l0)+32)
if cM==0{goto h
}
aB=0
cN= *_i32(a,uint32(g)+4)
if cN!=5{q=aB
goto b
}
aC= *_i32(a,uint32(Z)+12)
*_i32(a,uint32(g)+16)=aC
aD= *_i32(a,uint32(g)+8)
if aD==0{goto h
}
cO= *_i32(a,uint32(g)+12)
if uint32(cO)<uint32(aC){q=aB
goto b
}
aE=0
bH= *_i32(a,uint32(l0)+32)
if bH==aE{aL=aE
goto l
}
aF= *_i32(a,uint32(l0))
cP= *_i32(a,uint32(aF)+12)
if aC!=cP{aL=aE
goto l
}
ai= *_i32(a,uint32(l0)+24)
bI= *_i32(a,uint32(aF)+40)
if 0<bI{goto N
}
O:cQ= *_i32(a,uint32(aF)+24)
al=aD+cQ
du= *_i64(a,uint32(ai)+24)
*_i64(a,uint32(al)+24)=du
dv= *_i64(a,uint32(ai)+16)
*_i64(a,uint32(al)+16)=dv
dw= *_i64(a,uint32(ai)+8)
*_i64(a,uint32(al)+8)=dw
dx= *_i64(a,uint32(ai))
*_i64(a,uint32(al))=dx
aL=1
l:if aL==0{q=aB
goto b
}
h:if e==0{goto i
}
cR= *_i32(a,uint32(l0)+32)
if cR==0{goto i
}
aM=0
cS= *_i32(a,uint32(e)+4)
if cS!=5{q=aM
goto b
}
aN= *_i32(a,uint32(Z)+12)
*_i32(a,uint32(e)+16)=aN
aO= *_i32(a,uint32(e)+8)
if aO==0{goto i
}
cT= *_i32(a,uint32(e)+12)
if uint32(cT)<uint32(aN){q=aM
goto b
}
aP=0
bN= *_i32(a,uint32(l0)+32)
if bN==aP{aW=aP
goto m
}
aQ= *_i32(a,uint32(l0))
cU= *_i32(a,uint32(aQ)+12)
if aN!=cU{aW=aP
goto m
}
am= *_i32(a,uint32(l0)+24)
bO= *_i32(a,uint32(aQ)+40)
if 0<bO{goto P
}
Q:cV= *_i32(a,uint32(aQ)+24)
ap=aO+cV
dy= *_i64(a,uint32(am)+24)
*_i64(a,uint32(ap)+24)=dy
dz= *_i64(a,uint32(am)+16)
*_i64(a,uint32(ap)+16)=dz
dA= *_i64(a,uint32(am)+8)
*_i64(a,uint32(ap)+8)=dA
dB= *_i64(a,uint32(am))
*_i64(a,uint32(ap))=dB
aW=1
m:if aW==0{q=aM
goto b
}
i:if f==0{goto j
}
cW= *_i32(a,uint32(l0)+40)
if cW==0{goto j
}
aX=0
cX= *_i32(a,uint32(f)+4)
if cX!=5{q=aX
goto b
}
aY= *_i32(a,uint32(Z)+4)
*_i32(a,uint32(f)+16)=aY
aq= *_i32(a,uint32(f)+8)
if aq==0{goto j
}
cY= *_i32(a,uint32(f)+12)
if uint32(cY)<uint32(aY){q=aX
goto b
}
aZ=0
bT= *_i32(a,uint32(l0)+40)
if bT==aZ{bd=aZ
goto n
}
ae= *_i32(a,uint32(l0))
cZ= *_i32(a,uint32(ae)+4)
if aY!=cZ{bd=aZ
goto n
}
bU= *_i32(a,uint32(ae)+40)
if 0<bU{goto R
}
c2= *_i32(a,uint32(ae)+24)
c3= *_i32(a,uint32(l0)+24)
af=c3
av=aq+c2
bc=ae
o:c4= *_i32(a,uint32(bc)+24)
aw=av+c4
dC= *_i64(a,uint32(af)+24)
*_i64(a,uint32(aw)+24)=dC
dD= *_i64(a,uint32(af)+16)
*_i64(a,uint32(aw)+16)=dD
dE= *_i64(a,uint32(af)+8)
*_i64(a,uint32(aw)+8)=dE
dF= *_i64(a,uint32(af))
*_i64(a,uint32(aw))=dF
c5= *_i32(a,uint32(ae)+12)
Y=av+c5
ax= *_i32(a,uint32(l0)+28)
dG= *_i64(a,uint32(ax)+24)
*_i64(a,uint32(Y)+24)=dG
dH= *_i64(a,uint32(ax)+16)
*_i64(a,uint32(Y)+16)=dH
dI= *_i64(a,uint32(ax)+8)
*_i64(a,uint32(Y)+8)=dI
dJ= *_i64(a,uint32(ax))
*_i64(a,uint32(Y))=dJ
ay= *_i32(a,uint32(l0)+44)
dK= *_i64(a,uint32(ay)+8)
*_i64(a,uint32(Y)+40)=dK
dL= *_i64(a,uint32(ay)+16)
*_i64(a,uint32(Y)+48)=dL
dM= *_i64(a,uint32(ay)+24)
*_i64(a,uint32(Y)+56)=dM
dN= *_i64(a,uint32(ay))
*_i64(a,uint32(Y)+32)=dN
bd=1
n:if bd==0{q=aX
goto b
}
j:if h==0{goto k
}
c6= *_i32(a,uint32(l0)+48)
if c6==0{goto k
}
be=0
c7= *_i32(a,uint32(h)+4)
if c7!=5{q=be
goto b
}
*_i32(a,uint32(h)+16)=64
X= *_i32(a,uint32(h)+8)
if X==0{goto k
}
c8= *_i32(a,uint32(h)+12)
if uint32(c8)<64{q=be
goto b
}
bf=0
if l0==bf{bg=bf
goto p
}
ah= *_i32(a,uint32(l0)+48)
if ah==0{bg=bf
goto p
}
dO= *_i64(a,uint32(ah)+24)
*_i64(a,uint32(X)+24)=dO
dP= *_i64(a,uint32(ah)+16)
*_i64(a,uint32(X)+16)=dP
dQ= *_i64(a,uint32(ah)+8)
*_i64(a,uint32(X)+8)=dQ
dR= *_i64(a,uint32(ah))
*_i64(a,uint32(X))=dR
az= *_i32(a,uint32(l0)+44)
dS= *_i64(a,uint32(az)+8)
*_i64(a,uint32(X)+40)=dS
dT= *_i64(a,uint32(az)+16)
*_i64(a,uint32(X)+48)=dT
dU= *_i64(a,uint32(az)+24)
*_i64(a,uint32(X)+56)=dU
dV= *_i64(a,uint32(az))
*_i64(a,uint32(X)+32)=dV
bg=1
p:if bg==0{q=be
goto b
}
k:if n!=0{goto S
}
T:if k==0{goto U
}
*_i32(a,uint32(i)+44)=0
db=Fn18863(m,i+16,i+48,256)
a=m.M
dc=m.ExcPending
if dc!=0{goto c
}
dd=Fn21668(m,i+16)
a=m.M
de=m.ExcPending
if de!=0{goto c
}
if dd==0{goto g
}
df=Fn21663(m,i+16,-1,24557840,13)
a=m.M
dg=m.ExcPending
if dg!=0{goto c
}
if df==0{goto g
}
dh=Fn21669(m,i+16)
a=m.M
di=m.ExcPending
if di!=0{goto c
}
if dh==0{goto g
}
if db&1==0{goto g
}
dj=Fn18868(m,i+16)
a=m.M
dk=m.ExcPending
if dk!=0{goto c
}
if dj!=0{goto V
}
bk=0
W:Fn18876(m,i+16)
a=m.M
dq=m.ExcPending
if dq!=0{goto c
}
if bk==0{goto q
}
ca= *_i32(a,uint32(i)+44)
if ca==0{goto q
}
dr=Fn18917(m,k,bk,ca)
a=m.M
ds=m.ExcPending
if ds!=0{goto c
}
if dr==0{goto f
}
q:q=1
b:m.G0=i+304
return q
f:q=0
goto b
a:L=r
N=s
e=B
f=C
g=D
h=E
O=t
P=u
Q=v
R=w
S=x
T=y
U=z
V=A
j=F
k=G
l=H
n=I
o=J
p=K
goto d
e:Fn17928(m)
a=m.M
cx=m.ExcPending
if cx!=0{goto c
}
Fn17929(m,9109779,W,8676117)
a=m.M
cy=m.ExcPending
if cy!=0{goto c
}
*_i32(a,uint32(i))=b
Fn17930(m,57,252,9040380,i)
a=m.M
cz=m.ExcPending
if cz!=0{goto c
}
goto f
E:cl=int32(*_u8(a,uint32(b)+1))
if cl!=101{goto a
}
cm=int32(*_u8(a,uint32(b)+2))
switch cm-99{case 0:goto X
default:L=r
N=s
e=B
f=C
g=D
h=E
O=t
P=u
Q=v
R=w
S=x
T=y
U=z
V=A
j=F
k=G
l=H
n=I
o=J
p=K
goto d
case 2:goto Y
}
D:ck=Fn37990(m,8916677,b+1)
a=m.M
if ck!=0{goto a
}
if w==0{L=r
N=s
e=B
f=C
g=D
h=E
O=t
P=u
Q=v
R=c
S=x
T=y
U=z
V=A
j=F
k=G
l=H
n=c
o=J
p=K
goto d
}
W=204
goto e
C:ch=int32(*_u8(a,uint32(b)+1))
switch ch-114{case 0:goto Z
default:L=r
N=s
e=B
f=C
g=D
h=E
O=t
P=u
Q=v
R=w
S=x
T=y
U=z
V=A
j=F
k=G
l=H
n=I
o=J
p=K
goto d
case 3:goto aa
}
B:cg=Fn37990(m,8870586,b+1)
a=m.M
if cg!=0{goto a
}
if y==0{L=r
N=s
e=B
f=C
g=D
h=E
O=t
P=u
Q=v
R=w
S=x
T=c
U=z
V=A
j=F
k=G
l=c
n=I
o=J
p=K
goto d
}
W=166
goto e
A:cf=Fn37990(m,8860051,b+1)
a=m.M
if cf!=0{goto a
}
if z==0{L=r
N=s
e=B
f=C
g=D
h=E
O=t
P=u
Q=v
R=w
S=x
T=y
U=c
V=A
j=F
k=c
l=H
n=I
o=J
p=K
goto d
}
W=155
goto e
z:ce=Fn37990(m,8414208,b+1)
a=m.M
if ce!=0{goto a
}
if s==0{L=r
N=c
e=c
f=C
g=D
h=E
O=t
P=u
Q=v
R=w
S=x
T=y
U=z
V=A
j=F
k=G
l=H
n=I
o=J
p=K
goto d
}
W=144
goto e
y:cd=Fn37990(m,8541645,b+1)
a=m.M
if cd!=0{goto a
}
if r==0{L=c
N=s
e=B
f=C
g=D
h=E
O=t
P=u
Q=v
R=w
S=x
T=y
U=z
V=A
j=c
k=G
l=H
n=I
o=J
p=K
goto d
}
W=133
goto e
aa:bB=int32(*_u8(a,uint32(b)+2))
if bB!=98{goto ab
}
cj=int32(*_u8(a,uint32(b)+3))
bC=cj
ac:if bC!=0{goto a
}
if x==0{L=r
N=s
e=B
f=C
g=c
h=E
O=t
P=u
Q=v
R=w
S=c
T=y
U=z
V=A
j=F
k=G
l=H
n=I
o=J
p=K
goto d
}
W=192
goto e
Z:bz=int32(*_u8(a,uint32(b)+2))
if bz!=105{goto ad
}
bA=int32(*_u8(a,uint32(b)+3))
if bA!=118{goto ae
}
ci=int32(*_u8(a,uint32(b)+4))
aA=ci
r:if aA!=0{goto a
}
if A==0{L=r
N=s
e=B
f=c
g=D
h=E
O=t
P=u
Q=v
R=w
S=x
T=y
U=z
V=c
j=F
k=G
l=H
n=I
o=J
p=K
goto d
}
W=181
goto e
ad:aA=105-bz
goto r
ae:aA=118-bA
goto r
ab:bC=98-bB
goto ac
Y:bD=int32(*_u8(a,uint32(b)+3))
if bD!=100{goto af
}
cw=int32(*_u8(a,uint32(b)+4))
bE=cw
ag:if bE!=0{goto a
}
if t==0{L=r
N=s
e=B
f=C
g=D
h=c
O=c
P=u
Q=v
R=w
S=x
T=y
U=z
V=A
j=F
k=G
l=H
n=I
o=J
p=K
goto d
}
W=280
goto e
X:cn=int32(*_u8(a,uint32(b)+3))
if cn!=117{goto a
}
co=int32(*_u8(a,uint32(b)+4))
if co!=114{goto a
}
cp=int32(*_u8(a,uint32(b)+5))
if cp!=105{goto a
}
cq=int32(*_u8(a,uint32(b)+6))
if cq!=116{goto a
}
cr=int32(*_u8(a,uint32(b)+7))
if cr!=121{goto a
}
cs=int32(*_u8(a,uint32(b)+8))
if cs!=45{goto a
}
ct=int32(*_u8(a,uint32(b)+9))
switch ct-98{case 0:goto ah
case 1:default:L=r
N=s
e=B
f=C
g=D
h=E
O=t
P=u
Q=v
R=w
S=x
T=y
U=z
V=A
j=F
k=G
l=H
n=I
o=J
p=K
goto d
}
cv=Fn37990(m,8404101,b+10)
a=m.M
if cv!=0{goto a
}
if u==0{L=r
N=s
e=B
f=C
g=D
h=E
O=t
P=c
Q=v
R=w
S=x
T=y
U=z
V=A
j=F
k=G
l=H
n=I
o=J
p=c
goto d
}
W=262
goto e
ah:cu=Fn37990(m,8541645,b+10)
a=m.M
if cu!=0{goto a
}
if v==0{L=r
N=s
e=B
f=C
g=D
h=E
O=t
P=u
Q=c
R=w
S=x
T=y
U=z
V=A
j=F
k=G
l=H
n=I
o=c
p=K
goto d
}
W=251
goto e
af:bE=100-bD
goto ag
c:return 0
F:cA= *_i32(a,uint32(Z)+36)
cB=Fn18902(m,j,cA)
a=m.M
cC=m.ExcPending
if cC!=0{goto c
}
if cB==0{goto f
}
goto G
H:cD= *_i32(a,uint32(Z)+52)
cE=Fn18902(m,o,cD)
a=m.M
cF=m.ExcPending
if cF!=0{goto c
}
if cE==0{goto f
}
goto I
J:cG= *_i32(a,uint32(Z)+20)
cH=Fn18902(m,l,cG)
a=m.M
cI=m.ExcPending
if cI!=0{goto c
}
if cH==0{goto f
}
goto K
L:cJ= *_i32(a,uint32(Z)+56)
cK=Fn18897(m,p,cJ)
a=m.M
cL=m.ExcPending
if cL!=0{goto c
}
if cK==0{goto f
}
goto M
N:aG=bH
aH=bI
aI=aD
ai:bJ=0
aa=bJ
bl=0
aj=aI
ak=bJ
aj:bK=aa+12
bm=int64(*_u16(a,uint32(aG+ak)))
if aa<=51{goto ak
}
*_i64(a,uint32(aj))=bm<<(uint(base.I64_extend_i32_u(aa))%64)|bl
bL=aj+8
if bK==64{goto al
}
bn=int64(uint64(bm)>>(uint(base.I64_extend_i32_u(64-aa))%64))
aJ=bL
aK=aa-52
s:if uint32(ak)<510{aa=aK
bl=bn
aj=aJ
ak=ak+2
goto aj
}
bM=1
if bM<aH{aG=aG+512
aH=aH-bM
aI=aI+384
goto ai
}
goto O
ak:bn=bm<<(uint(base.I64_extend_i32_u(aa))%64)|bl
aJ=aj
aK=bK
goto s
al:bn=0
aJ=bL
aK=0
goto s
P:aR=bN
aS=bO
aT=aO
am:bP=0
ab=bP
bo=0
an=aT
ao=bP
an:bQ=ab+12
bp=int64(*_u16(a,uint32(aR+ao)))
if ab<=51{goto ao
}
*_i64(a,uint32(an))=bp<<(uint(base.I64_extend_i32_u(ab))%64)|bo
bR=an+8
if bQ==64{goto ap
}
bq=int64(uint64(bp)>>(uint(base.I64_extend_i32_u(64-ab))%64))
aU=bR
aV=ab-52
t:if uint32(ao)<510{ab=aV
bo=bq
an=aU
ao=ao+2
goto an
}
bS=1
if bS<aS{aR=aR+512
aS=aS-bS
aT=aT+384
goto am
}
goto Q
ao:bq=bp<<(uint(base.I64_extend_i32_u(ab))%64)|bo
aU=an
aV=bQ
goto t
ap:bq=0
aU=bR
aV=0
goto t
R:a0=bT
a1=bU
a2=aq
aq:bV=0
ac=bV
br=0
ar=a2
as=bV
ar:bW=ac+12
bs=int64(*_u16(a,uint32(a0+as)))
if ac<=51{goto as
}
*_i64(a,uint32(ar))=bs<<(uint(base.I64_extend_i32_u(ac))%64)|br
bX=ar+8
if bW==64{goto at
}
bt=int64(uint64(bs)>>(uint(base.I64_extend_i32_u(64-ac))%64))
a3=bX
a4=ac-52
u:if uint32(as)<510{ac=a4
br=bt
ar=a3
as=as+2
goto ar
}
bY=1
if bY<a1{a0=a0+512
a1=a1-bY
a2=a2+384
goto aq
}
c0= *_i32(a,uint32(ae)+24)
a5=aq+c0
bZ= *_i32(a,uint32(l0)+24)
a6= *_i32(a,uint32(l0))
b0= *_i32(a,uint32(a6)+40)
if b0<=0{af=bZ
av=a5
bc=a6
goto o
}
c1= *_i32(a,uint32(l0)+32)
a7=c1
a8=b0
a9=a5
au:b1=0
ad=b1
bu=0
at=a9
au=b1
av:b2=ad+12
bv=int64(*_u16(a,uint32(a7+au)))
if ad<=51{goto aw
}
*_i64(a,uint32(at))=bv<<(uint(base.I64_extend_i32_u(ad))%64)|bu
b3=at+8
if b2==64{goto ax
}
bw=int64(uint64(bv)>>(uint(base.I64_extend_i32_u(64-ad))%64))
ba=b3
bb=ad-52
v:if uint32(au)<510{ad=bb
bu=bw
at=ba
au=au+2
goto av
}
b4=1
if b4<a8{a7=a7+512
a8=a8-b4
a9=a9+384
goto au
}
af=bZ
av=a5
bc=a6
goto o
as:bt=bs<<(uint(base.I64_extend_i32_u(ac))%64)|br
a3=ar
a4=bW
goto u
at:bt=0
a3=bX
a4=0
goto u
aw:bw=bv<<(uint(base.I64_extend_i32_u(ad))%64)|bu
ba=at
bb=b2
goto v
ax:bw=0
ba=b3
bb=0
goto v
S:c9=Fn18897(m,n,5)
a=m.M
da=m.ExcPending
if da!=0{goto c
}
if c9==0{goto f
}
goto T
U:q=1
goto b
g:Fn18876(m,i+16)
a=m.M
dt=m.ExcPending
if dt!=0{goto c
}
goto f
V:b5=i+44
if b5==0{goto ay
}
dl= *_i32(a,uint32(i+16)+12)
*_i32(a,uint32(b5))=dl
ay:ag=i+16
bh=0
b6= *_i32(a,uint32(ag)+4)
if b6==bh{goto az
}
bi=b6
aA:dm=int32(*_u8(a,uint32(ag)+24))
if dm&1!=0{goto aB
}
dp= *_i32(a,uint32(ag)+8)
bj=bi+dp
w:b9=bj
aC:bk=b9
goto W
az:b7= *_i32(a,uint32(ag))
if b7==0{bj=bh
goto w
}
b8= *_i32(a,uint32(b7)+4)
if b8==0{bj=bh
goto w
}
bi=b8
goto aA
aB:dn= *_i32(a,uint32(ag)+16)
do= *_i32(a,uint32(ag)+8)
b9=bi+dn-do
goto aC
}
func Fn23059(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,h,i,b,j,k,l,n,o,p,q,r,s,t,u,v int32
var w,x,y,z,A,B,C,D,E,F,G,H,I,J,K,L int32
var N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac int32
var ad,ae,af,ag,ah,ai,aj,ak,al,am,e,d,an,ao,ap,aq int32
var ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,f,a3,c,a4,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq int32
var br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_=w,y,O,Q,af,ah,ay,aA,aQ,aS,bf,bh,bw,by
g=m.G0
h=m.G4
if g-h<65536{goto o
}
i=m.G0
m.G0=i-32
switch l1+18{case 0:goto p
case 1:goto q
case 2:goto r
case 3,4,5,11:goto s
case 6:goto t
case 7:goto u
default:case 9:goto v
case 10:goto w
}
a:bC=m.G0
m.G0=bC+32
return
o:base.Wasm_trap_unreachable()
for{}
p:c= *_i32(a,uint32(l2)+8)
if c!=0{goto x
}
y:if l0==0{goto f
}
d:bl= *_i32(a,uint32(l0)+356)
if uint32(bl)<=uint32(l2){goto g
}
bm= *_i32(a,uint32(l0)+348)
if uint32(bm)<=uint32(l2){goto z
}
bo= *_i32(a,uint32(l0)+352)
if uint32(l2)<uint32(bo){goto g
}
bp= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l2))=bp
*_i32(a,uint32(l0)+336)=l2
goto a
q:if l2==0{goto a
}
a1= *_i32(a,uint32(l0)+528)
if a1!=0{goto a
}
a2= *_i32(a,uint32(l2)+24)
f=a2-1
*_i32(a,uint32(l2)+24)=f
if f!=0{goto a
}
Fn22849(m,l0,l2)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
goto a
t:aZ= *_i32(a,uint32(l0)+528)
if aZ!=0{goto a
}
Fn22950(m,l2)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
goto a
u:aW= *_i32(a,uint32(l0)+528)
if aW==0{goto A
}
Fn23225(m,l0,l2)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
goto a
w:aE=int32(*_u8(a,uint32(l2)+4))
if aE&16==0{goto a
}
aF= *_i32(a,uint32(l0)+356)
if uint32(aF)<=uint32(l2){goto h
}
aG= *_i32(a,uint32(l0)+348)
if uint32(aG)<=uint32(l2){goto B
}
aI= *_i32(a,uint32(l0)+352)
if uint32(l2)<uint32(aI){goto h
}
aJ= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l2))=aJ
*_i32(a,uint32(l0)+336)=l2
goto a
v:if l2==0{goto a
}
al= *_i32(a,uint32(l0)+528)
if al!=0{goto a
}
am= *_i32(a,uint32(l2))
e=am-1
*_i32(a,uint32(l2))=e
if e!=0{goto a
}
d= *_i32(a,uint32(l2)+12)
an= *_i32(a,uint32(d)+356)
if uint32(an)<=uint32(l2){goto i
}
ao= *_i32(a,uint32(d)+348)
if uint32(ao)<=uint32(l2){goto C
}
aq= *_i32(a,uint32(d)+352)
if uint32(l2)<uint32(aq){goto i
}
ar= *_i32(a,uint32(d)+336)
*_i32(a,uint32(l2))=ar
*_i32(a,uint32(d)+336)=l2
goto a
s:if l2==0{goto a
}
U= *_i32(a,uint32(l0)+356)
if uint32(U)<=uint32(l2){goto j
}
V= *_i32(a,uint32(l0)+348)
if uint32(V)<=uint32(l2){goto D
}
X= *_i32(a,uint32(l0)+352)
if uint32(l2)<uint32(X){goto j
}
Y= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l2))=Y
*_i32(a,uint32(l0)+336)=l2
goto a
r:b= *_i32(a,uint32(l2)+4)
j=int32(*_u8(a,uint32(b)+4))
if j&16==0{goto c
}
k= *_i32(a,uint32(l0)+356)
if uint32(k)<=uint32(b){goto k
}
l= *_i32(a,uint32(l0)+348)
if uint32(l)<=uint32(b){goto E
}
o= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(o){goto k
}
p= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=p
*_i32(a,uint32(l0)+336)=b
c:C= *_i32(a,uint32(l0)+356)
if uint32(C)<=uint32(l2){goto l
}
D= *_i32(a,uint32(l0)+348)
if uint32(D)<=uint32(l2){goto F
}
F= *_i32(a,uint32(l0)+352)
if uint32(l2)<uint32(F){goto l
}
G= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l2))=G
*_i32(a,uint32(l0)+336)=l2
e:goto a
k:q= *_i32(a,uint32(l0)+528)
if q!=0{goto G
}
s= *(*int32)(unsafe.Add(a,_consts[64]))
if s!=0{goto H
}
I:A= *(*int32)(unsafe.Add(a,_consts[68]))
m.T0[A].(func(*base.Module,int32))(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
goto c
E:n= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=n
*_i32(a,uint32(l0)+344)=b
goto c
G:Fn22852(m,l0,b)
a=m.M
r=m.ExcPending
if r==0{goto c
}
b:return
H:t= *(*int32)(unsafe.Add(a,_consts[65]))
u=m.T0[t].(func(*base.Module,int32)int32)(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w=28166848
x= *(*int32)(unsafe.Add(a,_consts[66]))
*(*int32)(unsafe.Add(a,_consts[66]))=x-u
y=28166884
z= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=z-1
goto I
l:H= *_i32(a,uint32(l0)+528)
if H!=0{goto J
}
J= *(*int32)(unsafe.Add(a,_consts[64]))
if J!=0{goto K
}
L:S= *(*int32)(unsafe.Add(a,_consts[68]))
m.T0[S].(func(*base.Module,int32))(m,l2)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
goto e
F:E= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l2))=E
*_i32(a,uint32(l0)+344)=l2
goto e
J:Fn22852(m,l0,l2)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
goto e
K:K= *(*int32)(unsafe.Add(a,_consts[65]))
L=m.T0[K].(func(*base.Module,int32)int32)(m,l2)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
O=28166848
P= *(*int32)(unsafe.Add(a,_consts[66]))
*(*int32)(unsafe.Add(a,_consts[66]))=P-L
Q=28166884
R= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=R-1
goto L
j:Z= *_i32(a,uint32(l0)+528)
if Z!=0{goto M
}
ab= *(*int32)(unsafe.Add(a,_consts[64]))
if ab!=0{goto N
}
O:aj= *(*int32)(unsafe.Add(a,_consts[68]))
m.T0[aj].(func(*base.Module,int32))(m,l2)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
goto a
D:W= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l2))=W
*_i32(a,uint32(l0)+344)=l2
goto a
M:Fn22852(m,l0,l2)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
goto a
N:ac= *(*int32)(unsafe.Add(a,_consts[65]))
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,l2)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
af=28166848
ag= *(*int32)(unsafe.Add(a,_consts[66]))
*(*int32)(unsafe.Add(a,_consts[66]))=ag-ad
ah=28166884
ai= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=ai-1
goto O
i:as= *_i32(a,uint32(d)+528)
if as!=0{goto P
}
au= *(*int32)(unsafe.Add(a,_consts[64]))
if au!=0{goto Q
}
R:aC= *(*int32)(unsafe.Add(a,_consts[68]))
m.T0[aC].(func(*base.Module,int32))(m,l2)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
goto a
C:ap= *_i32(a,uint32(d)+344)
*_i32(a,uint32(l2))=ap
*_i32(a,uint32(d)+344)=l2
goto a
P:Fn22852(m,d,l2)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
goto a
Q:av= *(*int32)(unsafe.Add(a,_consts[65]))
aw=m.T0[av].(func(*base.Module,int32)int32)(m,l2)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
ay=28166848
az= *(*int32)(unsafe.Add(a,_consts[66]))
*(*int32)(unsafe.Add(a,_consts[66]))=az-aw
aA=28166884
aB= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=aB-1
goto R
h:aK= *_i32(a,uint32(l0)+528)
if aK!=0{goto S
}
aM= *(*int32)(unsafe.Add(a,_consts[64]))
if aM!=0{goto T
}
U:aU= *(*int32)(unsafe.Add(a,_consts[68]))
m.T0[aU].(func(*base.Module,int32))(m,l2)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
goto a
B:aH= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l2))=aH
*_i32(a,uint32(l0)+344)=l2
goto a
S:Fn22852(m,l0,l2)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
goto a
T:aN= *(*int32)(unsafe.Add(a,_consts[65]))
aO=m.T0[aN].(func(*base.Module,int32)int32)(m,l2)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
aQ=28166848
aR= *(*int32)(unsafe.Add(a,_consts[66]))
*(*int32)(unsafe.Add(a,_consts[66]))=aR-aO
aS=28166884
aT= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=aT-1
goto U
A:Fn22976(m,l2)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
goto a
f:bs= *(*int32)(unsafe.Add(a,_consts[64]))
if bs!=0{goto V
}
W:bA= *(*int32)(unsafe.Add(a,_consts[68]))
m.T0[bA].(func(*base.Module,int32))(m,l2)
a=m.M
bB=m.ExcPending
if bB!=0{goto b
}
goto a
x:if l0==0{goto m
}
a4= *_i32(a,uint32(l0)+356)
if uint32(a4)<=uint32(c){goto n
}
a5= *_i32(a,uint32(l0)+348)
if uint32(a5)<=uint32(c){goto X
}
a7= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(a7){goto n
}
a8= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=a8
*_i32(a,uint32(l0)+336)=c
goto d
m:bb= *(*int32)(unsafe.Add(a,_consts[64]))
if bb!=0{goto Y
}
Z:bj= *(*int32)(unsafe.Add(a,_consts[68]))
m.T0[bj].(func(*base.Module,int32))(m,c)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
goto y
n:a9= *_i32(a,uint32(l0)+528)
if a9==0{goto m
}
Fn22852(m,l0,c)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
goto d
X:a6= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=a6
*_i32(a,uint32(l0)+344)=c
goto d
Y:bc= *(*int32)(unsafe.Add(a,_consts[65]))
bd=m.T0[bc].(func(*base.Module,int32)int32)(m,c)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
bf=28166848
bg= *(*int32)(unsafe.Add(a,_consts[66]))
*(*int32)(unsafe.Add(a,_consts[66]))=bg-bd
bh=28166884
bi= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=bi-1
goto Z
g:bq= *_i32(a,uint32(l0)+528)
if bq==0{goto f
}
Fn22852(m,l0,l2)
a=m.M
br=m.ExcPending
if br!=0{goto b
}
goto a
z:bn= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l2))=bn
*_i32(a,uint32(l0)+344)=l2
goto a
V:bt= *(*int32)(unsafe.Add(a,_consts[65]))
bu=m.T0[bt].(func(*base.Module,int32)int32)(m,l2)
a=m.M
bv=m.ExcPending
if bv!=0{goto b
}
bw=28166848
bx= *(*int32)(unsafe.Add(a,_consts[66]))
*(*int32)(unsafe.Add(a,_consts[66]))=bx-bu
by=28166884
bz= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=bz-1
goto W
}
func Fn23266(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,b,aL,ab,aM,D,P,ac,Q,ad,aN,aO,aP,j,aQ,s int32
var E,aR,aS,c,aT,aU,k,aV,F,g,aW,aX,aY,t,l,n int32
var u,aZ,a0,a1,a2,a3,a4,ae,a5,a6,a7,a8,a9,ba,v,af int32
var R,ag,ah,G,ai,S,bb,aj,bc,ak,h,o,w,bd,be,bf int32
var bg,bh,bi,al,bj,bk,bl,bm,bn,bo,x,bp,am,bq,d,br int32
var bs,an,bt,T,ao,U,bu,ap,bv,aq,bw,H,bx,V,ar,I int32
var by,as,at,au,bz,bA,av,bB,bC,W,aw,ax,y,bD,bE,X int32
var ay,bF,az,bG,bH,aA,bI,Y,bJ,Z,bK,bL,bM,aa,J,aB int32
var bN,aC,p,bO,aD,bP,bQ,aE,aF,K,aG,bR,bS,e,f,q int32
var r,bT,z,bU,L,bV,bW,bX,A,aH,B,bY,N,bZ,b0,b1 int32
var O int32
var b2,aI,b3,b4,aJ,b5,C,b6,aK,b7 int64
i=m.G0
b=i+ -64
m.G0=b
*_i32(a,uint32(b)+60)=0
if 2<=uint32(l2){goto p
}
q: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=80074
*_i32(a,uint32(b))=8713303
ab=11
Fn22847(m,ab,9158234,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
O=ab
e:m.G0=b- -64
return O
r:D= *_i32(a,uint32(l0)+12)
if l1!=0{goto s
}
Q=0
ad= *_i32(a,uint32(l0))
aN= *_i32(a,uint32(ad)+228)
aO= *_i32(a,uint32(aN)+52)
aP= *(*int32)(unsafe.Add(a,_consts[69]))
j=m.T0[aP].(func(*base.Module,int32,int32,int32)int32)(m,aO,l2,Q)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if j==0{t=Q
goto f
}
s= *_i32(a,uint32(ad)+228)
E= *_i32(a,uint32(j)+4)
aR= *_i32(a,uint32(E))
if aR!=0{goto t
}
aS= *_i32(a,uint32(j)+4)
c=aS
u:C=0
*_i64(a,uint32(c)+40)=C
*_i64(a,uint32(c)+32)=C
*_i64(a,uint32(c)+24)=C
*_i64(a,uint32(c)+16)=C
aT= *_i32(a,uint32(j))
*_i64(a,uint32(c)+48)=C
*_i32(a,uint32(c))=j
*_i32(a,uint32(c)+12)=s
*_i32(a,uint32(c)+8)=c+48
aU=1
*_u16(a,uint32(c)+28)=uint16(aU)
*_i32(a,uint32(c)+24)=l2
*_i32(a,uint32(c)+4)=aT
k= *_i32(a,uint32(j)+4)
aV= *_i32(a,uint32(k))
if aV==0{c=k
goto u
}
b6= *_i64(a,uint32(s)+16)
aK=1
*_i64(a,uint32(s)+16)=b6+aK
b7= *_i64(a,uint32(k)+32)
*_i64(a,uint32(k)+32)=b7+aK
if k==0{t=Q
goto f
}
F=k
v:g= *_i32(a,uint32(F)+8)
aW= *_i32(a,uint32(g)+4)
if l2==aW{t=g
goto f
}
*_i32(a,uint32(g)+72)=F
*_i32(a,uint32(g)+52)=l0
aX=0
*_u8(a,uint32(g)+9)=uint8(aX)
*_i32(a,uint32(g)+4)=l2
aY= *_i32(a,uint32(F)+4)
*_i32(a,uint32(g)+56)=aY
t=g
f: *_i32(a,uint32(b)+56)=t
l=t
w:n= *_i32(a,uint32(D)+72)
u= *_i32(a,uint32(n)+20)
aZ=int32(*_u8(a,uint32(n)+28))
if aZ&4==0{goto g
}
a0= *_i32(a,uint32(u)+28)
a1= *_i32(a,uint32(n)+24)
if uint32(a0)<uint32(a1){goto g
}
a2= *_i32(a,uint32(u)+104)
if a2==0{goto x
}
a3=Fn22942(m,n)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
v=a3
h: *_i32(a,uint32(b)+52)=v
if v!=0{e=l
f=v
goto b
}
y:af= *_i32(a,uint32(D)+56)
R= *_i32(a,uint32(af)+36)
ag=16
ah= -16711936
G=8
ai=int32(uint32((R^base.I32_rotr(R,ag))&ah)>>(uint(G)%32))^base.I32_rotr(R,G)
S=ai+1
*_i32(a,uint32(af)+36)=int32(uint32((S^base.I32_rotr(S,ag))&ah)>>(uint(G)%32))^base.I32_rotr(S,G)
bb=int32(*_u8(a,uint32(l0)+24))
if bb&4==0{d=l
goto i
}
if l==0{goto z
}
h=l
A:o= *_i32(a,uint32(h)+72)
w= *_i32(a,uint32(o)+20)
bd=int32(*_u8(a,uint32(o)+28))
if bd&4==0{goto j
}
be= *_i32(a,uint32(w)+28)
bf= *_i32(a,uint32(o)+24)
if uint32(be)<uint32(bf){goto j
}
bg= *_i32(a,uint32(w)+104)
if bg==0{goto B
}
bh=Fn22942(m,o)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
x=bh
k: *_i32(a,uint32(b)+52)=x
if x!=0{q=h
r=x
goto d
}
C:bp= *_i32(a,uint32(h)+52)
am= *_i32(a,uint32(bp)+36)
if am==0{d=h
goto i
}
bq= *_i32(a,uint32(h)+56)
base.MemoryFill(m,bq,int32(0),am)
d=h
i:br=int32(*_u8(a,uint32(l0)+17))
if br!=0{goto D
}
E:if ai==0{goto F
}
bt= *_i32(a,uint32(D)+56)
T= *_i32(a,uint32(bt)+32)
ao=8
U=int32(uint32((T^base.I32_rotr(T,int32(16)))&-16711936)>>(uint(ao)%32))^base.I32_rotr(T,ao)
bu= *_i32(a,uint32(l0)+48)
if uint32(bu)<uint32(U){goto G
}
aq=Fn23175(m,l0,U,i+-4)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if aq!=0{e=d
f=aq
goto b
}
H= *_i32(a,uint32(b)+60)
bx= *_i32(a,uint32(H)+56)
V= *_i32(a,uint32(bx)+4)
ar=8
I=int32(uint32((V^base.I32_rotr(V,int32(16)))&-16711936)>>(uint(ar)%32))^base.I32_rotr(V,ar)
by= *_i32(a,uint32(l0)+40)
as=2
at=int32(uint32(by)>>(uint(as)%32))
if uint32(at-as)<uint32(I){goto H
}
if uint32(at-8)<=uint32(I){J=U
goto l
}
bA= *_i32(a,uint32(H)+72)
av=Fn22952(m,bA)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if av!=0{e=d
f=av
goto b
}
bC= *_i32(a,uint32(H)+56)
W=I+1
aw=16
ax= -16711936
y=8
*_i32(a,uint32(bC)+4)=int32(uint32((W^base.I32_rotr(W,aw))&ax)>>(uint(y)%32))^base.I32_rotr(W,y)
bD= *_i32(a,uint32(H)+56)
*_i32(a,uint32(bD+I<<2+y))=int32(uint32((l2^base.I32_rotr(l2,aw))&ax)>>(uint(y)%32))^base.I32_rotr(l2,y)
if d==0{goto c
}
bE=int32(*_u8(a,uint32(l0)+24))
if bE&4!=0{goto c
}
X= *_i32(a,uint32(d)+72)
ay= *_i32(a,uint32(X)+20)
bF=int32(*_u8(a,uint32(ay)+12))
if bF!=0{goto c
}
az=int32(*_u16(a,uint32(X)+28))
if az&2==0{goto c
}
bG= *_i32(a,uint32(ay)+104)
if bG!=0{goto c
}
bH=az&65515|16
*_u16(a,uint32(X)+28)=uint16(bH)
c:aA= *_i32(a,uint32(l0)+64)
if aA!=0{Z=aA
goto m
}
bI= *_i32(a,uint32(l0)+48)
Y=Fn23114(m,bI)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(l0)+64)=Y
if Y!=0{Z=Y
goto m
}
aa=7
n:e=d
f=aa
b:if e==0{A=f
goto o
}
q=e
r=f
d:bT=0
*_u8(a,uint32(q))=uint8(bT)
z= *_i32(a,uint32(q)+72)
bU=int32(*_u8(a,uint32(z)+28))
if bU&32!=0{goto I
}
Fn22906(m,z)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
A=r
o:aH= *_i32(a,uint32(b)+60)
if aH==0{O=A
goto e
}
B= *_i32(a,uint32(aH)+72)
bY=int32(*_u8(a,uint32(B)+28))
if bY&32!=0{goto J
}
Fn22906(m,B)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
O=A
goto e
p:aL= *_i32(a,uint32(l0)+48)
if uint32(l2)<=uint32(aL){goto r
}
goto q
a:return 0
s: *_i32(a,uint32(b)+56)=l1
P= *_i32(a,uint32(l1)+72)
b2= *_i64(a,uint32(P)+32)
aI=1
*_i64(a,uint32(P)+32)=b2+aI
ac= *_i32(a,uint32(P)+12)
b3= *_i64(a,uint32(ac)+16)
*_i64(a,uint32(ac)+16)=b3+aI
l=l1
goto w
t:b4= *_i64(a,uint32(s)+16)
aJ=1
*_i64(a,uint32(s)+16)=b4+aJ
b5= *_i64(a,uint32(E)+32)
*_i64(a,uint32(E)+32)=b5+aJ
F=E
goto v
g:ae= *_i32(a,uint32(u)+44)
if ae!=0{e=l
f=ae
goto b
}
a5= *_i32(a,uint32(u)+156)
a6= *_i32(a,uint32(u)+168)
if uint32(a6)<uint32(a5){goto K
}
a9=Fn22944(m,n)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
v=a9
goto h
x: *_i32(a,uint32(b)+52)=0
goto y
K:a7=Fn22943(m,n)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
v=a7
goto h
z:aj=Fn23175(m,l0,l2,i+-8)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
ak= *_i32(a,uint32(b)+56)
if aj!=0{e=ak
f=aj
goto b
}
h=ak
goto A
j:al= *_i32(a,uint32(w)+44)
if al!=0{q=h
r=al
goto d
}
bj= *_i32(a,uint32(w)+156)
bk= *_i32(a,uint32(w)+168)
if uint32(bk)<uint32(bj){goto L
}
bn=Fn22944(m,o)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
x=bn
goto k
B: *_i32(a,uint32(b)+52)=0
goto C
L:bl=Fn22943(m,o)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
x=bl
goto k
D:Fn23220(m,l0,l2,2,0,i+-12)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
an= *_i32(a,uint32(b)+52)
if an!=0{e=d
f=an
goto b
}
goto E
l:if d==0{goto M
}
p=d
N:bO= *_i32(a,uint32(p)+72)
aD=Fn22952(m,bO)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if aD!=0{q=p
r=aD
goto d
}
bQ= *_i32(a,uint32(p)+56)
aE=16
aF= -16711936
K=8
*_i32(a,uint32(bQ))=int32(uint32((J^base.I32_rotr(J,aE))&aF)>>(uint(K)%32))^base.I32_rotr(J,K)
aG=0
bR= *_i32(a,uint32(p)+56)
*_i32(a,uint32(bR)+4)=aG
bS= *_i32(a,uint32(D)+56)
*_i32(a,uint32(bS)+32)=int32(uint32((l2^base.I32_rotr(l2,aE))&aF)>>(uint(K)%32))^base.I32_rotr(l2,K)
q=p
r=aG
goto d
F:J=0
goto l
G: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=80121
*_i32(a,uint32(b)+16)=8713303
ap=11
Fn22847(m,ap,9158234,i+-48)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
e=d
f=ap
goto b
H: *_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=80132
*_i32(a,uint32(b)+32)=8713303
au=11
Fn22847(m,au,9158234,i+-32)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
e=d
f=au
goto b
m:bK= *_i32(a,uint32(Z))
if uint32(bK)<uint32(l2){aa=0
goto n
}
bL=Fn23115(m,Z,l2)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
aa=bL
goto n
M:aB=Fn23175(m,l0,l2,i+-8)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
aC= *_i32(a,uint32(b)+56)
if aB!=0{e=aC
f=aB
goto b
}
p=aC
goto N
I:L= *_i32(a,uint32(z)+20)
bV= *_i32(a,uint32(L)+144)
*_i32(a,uint32(L)+144)=z
*_i32(a,uint32(z)+16)=bV
bW= *_i32(a,uint32(L)+128)
*_i32(a,uint32(L)+128)=bW-1
A=r
goto o
J:N= *_i32(a,uint32(B)+20)
bZ= *_i32(a,uint32(N)+144)
*_i32(a,uint32(N)+144)=B
*_i32(a,uint32(B)+16)=bZ
b0= *_i32(a,uint32(N)+128)
*_i32(a,uint32(N)+128)=b0-1
O=A
goto e
}
func Fn23414(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var L,aS,aT,aU,g,b,N,O,o,P,Q,R,p,S,aV,aW int32
var T,U,V,W,X,Y,Z,h,aX,aY,q,r,s,aa,aZ,a0 int32
var ab,ac,t,ad,ae,a1,u,v,a2,a3,a4,w,d,a5,a6,a7 int32
var a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn int32
var bo,bp,bq,c,br,af,bs,bt,ag,ah,bu,bv,bw,bx,x,by int32
var bz,bA,bB,bC,ai,aj,y,ak,al,am,z,an,bD,bE,ao,ap int32
var aq,ar,as,at,au,i,bF,bG,A,B,C,av,bH,bI,aw,ax int32
var D,ay,az,bJ,e,bK,j,E,aA,aB,F,aC,aD,aE,G,bL int32
var aF,bM,bN,aG,aH,aI,aJ,aK,aL,aM,k,bO,bP,H,I,J int32
var aN,bQ,bR,aO,aP,K,bS,aQ,bT,l,bU,aR,bV,n int32
var f,bW,bX int64
_,_,_=bk,bm,bs
L=0
aS=m.G0
aT=m.G4
if aS-aT<65536{goto q
}
aU=m.G0
g=aU-16
m.G0=g
b= *_i32(a,uint32(l0))
if l2==0{goto r
}
v=l2
s:a2= *_i32(a,uint32(v)+12)
if a2!=0{n=v
goto b
}
i:a3= *_i32(a,uint32(b)+280)
if a3==0{goto c
}
if l3==0{goto j
}
a4=Fn37997(m,l3)
a=m.M
w=a4+1
d=Fn22872(m,b,base.I64_extend_i32_u(w))
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if d==0{goto t
}
if w!=0{goto u
}
v:a6= *_i32(a,uint32(b)+288)
a7= *_i32(a,uint32(b)+280)
m.T0[a7].(func(*base.Module,int32,int32,int32,int32))(m,a6,b,l1,d)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(b)+356)
if uint32(a9)<=uint32(d){goto k
}
ba= *_i32(a,uint32(b)+348)
if uint32(ba)<=uint32(d){goto w
}
bc= *_i32(a,uint32(b)+352)
if uint32(d)<uint32(bc){goto k
}
bd= *_i32(a,uint32(b)+336)
*_i32(a,uint32(d))=bd
*_i32(a,uint32(b)+336)=d
c:bq= *_i32(a,uint32(b)+284)
if bq!=0{goto x
}
y:if l3==0{goto j
}
t:ai=int32(*_u8(a,uint32(l3)))
if ai==0{goto z
}
aj=ai
y=l3+1
ak=0
A:al=(ak+aj&223)* -1640531535
am=int32(*_u8(a,uint32(y)))
if am!=0{aj=am
y=y+1
ak=al
goto A
}
z=al
B:an= *_i32(a,uint32(b)+444)
if an!=0{goto C
}
ap=b+436
aq=b+440
D:ar=28167332
as= *_i32(a,uint32(ap))
if as==0{D=ar
goto d
}
at=as
au=aq
E:i= *_i32(a,uint32(au))
bF= *_i32(a,uint32(i)+16)
if z!=bF{goto l
}
bG= *_i32(a,uint32(i)+12)
A=bG
B=l3
F:C=int32(*_u8(a,uint32(A)))
av=int32(*_u8(a,uint32(B)))
if C==av{goto G
}
bH=int32(*_u8(a,uint32(C)+uint32(_consts[70])))
bI=int32(*_u8(a,uint32(av)+uint32(_consts[70])))
if bH!=bI{goto l
}
H:aw=1
A=A+aw
B=B+aw
goto F
q:base.Wasm_trap_unreachable()
for{}
b:m.G0=g+16
return n
r:if l3!=0{goto I
}
a1= *_i32(a,uint32(b)+8)
u=a1
J:if u==0{goto i
}
v=u
goto s
I:N=int32(*_u8(a,uint32(l3)))
if N==0{goto K
}
O=N
o=l3+1
P=L
L:Q=(P+O&223)* -1640531535
R=int32(*_u8(a,uint32(o)))
if R!=0{O=R
o=o+1
P=Q
goto L
}
p=Q
M:S= *_i32(a,uint32(b)+444)
if S!=0{goto N
}
U=b+436
V=b+440
O:W=28167332
X= *_i32(a,uint32(U))
if X==0{t=W
goto e
}
Y=X
Z=V
P:h= *_i32(a,uint32(Z))
aX= *_i32(a,uint32(h)+16)
if p!=aX{goto m
}
aY= *_i32(a,uint32(h)+12)
q=aY
r=l3
Q:s=int32(*_u8(a,uint32(q)))
aa=int32(*_u8(a,uint32(r)))
if s==aa{goto R
}
aZ=int32(*_u8(a,uint32(s)+uint32(_consts[70])))
a0=int32(*_u8(a,uint32(aa)+uint32(_consts[70])))
if aZ!=a0{goto m
}
S:ab=1
q=q+ab
r=r+ab
goto Q
K:p=L
goto M
N:aV= *_i32(a,uint32(b)+432)
aW=base.I32_rem_u_s(p,aV)
T=S+aW<<3
U=T
V=T+4
goto O
e:ad= *_i32(a,uint32(t)+8)
if ad==0{goto i
}
ae=20
u=ad+l1*ae-ae
goto J
T:t=W
goto e
m:ac=Y-1
if ac!=0{Y=ac
Z=h
goto P
}
goto T
R:if s!=0{goto S
}
t=h
goto e
f: *_i32(a,uint32(g))=l3
Fn22913(m,l0,8628123,g)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*_i32(a,uint32(l0)+12)=257
n=0
goto b
n:if e==0{goto f
}
bK= *_i32(a,uint32(e)+12)
if bK!=0{n=e
goto b
}
j= *_i32(a,uint32(e))
E=0
U:if j!=0{goto V
}
bT= *_i32(a,uint32(b)+8)
l=bT
W:bU= *_i32(a,uint32(l)+12)
if bU==0{goto X
}
bW= *_i64(a,uint32(l)+8)
*_i64(a,uint32(e)+8)=bW
bX= *_i64(a,uint32(l))
*_i64(a,uint32(e))=bX
*_i32(a,uint32(e)+16)=0
n=e
goto b
j:bJ= *_i32(a,uint32(b)+8)
e=bJ
goto n
a:return 0
u:base.MemoryCopy(m,d,l3,w)
goto v
k:be= *_i32(a,uint32(b)+528)
if be!=0{goto Y
}
bg= *(*int32)(unsafe.Add(a,_consts[64]))
if bg!=0{goto Z
}
aa:bo= *(*int32)(unsafe.Add(a,_consts[68]))
m.T0[bo].(func(*base.Module,int32))(m,d)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto c
w:bb= *_i32(a,uint32(b)+344)
*_i32(a,uint32(d))=bb
*_i32(a,uint32(b)+344)=d
goto c
Y:Fn22852(m,b,d)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto c
Z:bh= *(*int32)(unsafe.Add(a,_consts[65]))
bi=m.T0[bh].(func(*base.Module,int32)int32)(m,d)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=28166848
bl= *(*int32)(unsafe.Add(a,_consts[66]))
*(*int32)(unsafe.Add(a,_consts[66]))=bl-bi
bm=28166884
bn= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=bn-1
goto aa
x:c=Fn22872(m,b,40)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if c==0{goto g
}
f=0
*_i64(a,uint32(c)+16)=f
*_i64(a,uint32(c)+32)=f
*_i64(a,uint32(c)+24)=f
*_i64(a,uint32(c)+8)=f
*_i64(a,uint32(c))=f
*_i32(a,uint32(c)+20)=b
af=1
*_u16(a,uint32(c)+16)=uint16(af)
bs=Fn22917(m,c,l3,-1,af,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
ag=int32(*_u16(a,uint32(c)+16))
ah=514
if ag&ah!=ah{goto o
}
bu=int32(*_u8(a,uint32(c)+18))
if bu!=2{goto o
}
bv= *_i32(a,uint32(c)+8)
x=bv
ab:if x==0{goto g
}
by= *_i32(a,uint32(b)+288)
bz=int32(*_u8(a,uint32(b)+84))
bA= *_i32(a,uint32(b)+284)
m.T0[bA].(func(*base.Module,int32,int32,int32,int32))(m,by,b,bz,x)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
g:Fn22976(m,c)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto y
o:if ag&1!=0{goto g
}
bw=Fn22866(m,c,2)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
x=bw
goto ab
z:z=0
goto B
C:bD= *_i32(a,uint32(b)+432)
bE=base.I32_rem_u_s(z,bD)
ao=an+bE<<3
ap=ao
aq=ao+4
goto D
d:ay= *_i32(a,uint32(D)+8)
if ay==0{goto f
}
az=20
e=ay+l1*az-az
goto n
ac:D=ar
goto d
l:ax=at-1
if ax!=0{at=ax
au=i
goto E
}
goto ac
G:if C!=0{goto H
}
D=i
goto d
V:aA=int32(*_u8(a,uint32(j)))
if aA==0{goto ad
}
aB=aA
F=j+1
aC=0
ae:aD=(aC+aB&223)* -1640531535
aE=int32(*_u8(a,uint32(F)))
if aE!=0{aB=aE
F=F+1
aC=aD
goto ae
}
G=aD
af:bL=int32(*_u8(a,uint32(E)+uint32(_consts[71])))
aF= *_i32(a,uint32(b)+444)
if aF!=0{goto ag
}
aH=b+436
aI=b+440
ah:aJ=28167332
aK= *_i32(a,uint32(aH))
if aK==0{K=aJ
goto h
}
aL=aK
aM=aI
ai:k= *_i32(a,uint32(aM))
bO= *_i32(a,uint32(k)+16)
if G!=bO{goto p
}
bP= *_i32(a,uint32(k)+12)
H=bP
I=j
aj:J=int32(*_u8(a,uint32(H)))
aN=int32(*_u8(a,uint32(I)))
if J==aN{goto ak
}
bQ=int32(*_u8(a,uint32(J)+uint32(_consts[70])))
bR=int32(*_u8(a,uint32(aN)+uint32(_consts[70])))
if bQ!=bR{goto p
}
al:aO=1
H=H+aO
I=I+aO
goto aj
ad:G=0
goto af
ag:bM= *_i32(a,uint32(b)+432)
bN=base.I32_rem_u_s(G,bM)
aG=aF+bN<<3
aH=aG
aI=aG+4
goto ah
h:bS= *_i32(a,uint32(K)+8)
aQ=20
l=bS+bL*aQ-aQ
goto W
am:K=aJ
goto h
p:aP=aL-1
if aP!=0{aL=aP
aM=k
goto ai
}
goto am
ak:if J!=0{goto al
}
K=k
goto h
X:aR=E+1
if aR==3{goto f
}
E=aR
goto U
}
func Fn24028(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var L,aE,g,d,aF,i,t,aG,aH,N,q,aI,aJ,aK,aL,aM int32
var O,P,aN,c,aO,aP,aQ,aR,aS,aT,B,aU,Q,aV,C,aW int32
var aX,aY,R,aZ,a0,a1,S,T,a2,b,U,a3,u,D,V,W int32
var E,a4,a5,a6,a7,a8,F,G,X,Y,a9,ba,bb,bc,bd,be int32
var e,bf,v,bg,bh,H,Z,f,bi,aa,j,ab,ac,bj,ad,ae int32
var bk,o,af,bl,ag,ah,ai,bm,bn,bo,aj,bp,bq,ak,al,h int32
var am,an,br,ao,ap,bs,r,aq,bt,ar,as,at,bu,bv,bw,au int32
var bx,by,bz,bA,w,bB,x,bC,bD,av,bE,bF,bG,k,bH,y int32
var bI,aw,z,ax,ay,bJ,bK,bL,az,bM,bN,bO,bP,I,bQ,aA int32
var bR,J,bS,bT,bU,bV,bW,A,bX,bY,s,l,bZ,p int32
var aB,b0,b1,n,b2,aC,b3,b4,aD,b5 int64
var K float64
_,_,_,_,_,_,_,_,_=aL,aO,aQ,aS,bd,bx,bJ,bM,bO
L=0
aB=0
aE=m.G0
g=aE-16
m.G0=g
d= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(d)+36)
switch aF{case 0,3:goto q
default:}
i= *_i32(a,uint32(l2)+4)
t=int32(*_u16(a,uint32(i)+16))
if int64(1)<<(uint(base.I64_extend_i32_u(t))%64)&1347440720!=0{goto r
}
aM= *_i32(a,uint32(d)+56)
if aM==0{goto s
}
O=0
*_i32(a,uint32(g)+12)=O
P=Fn23999(m,l0,7,g+12,O)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if P!=0{p=P
goto d
}
c= *_i32(a,uint32(g)+12)
aO=Fn23021(m,c,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=Fn23021(m,c,1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=Fn22901(m,c)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if c==0{goto h
}
B= *_i32(a,uint32(c))
b2= *_i64(a,uint32(c)+136)
if 0<b2{goto t
}
u:Q=Fn22911(m,c)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
C=0
*_i32(a,uint32(c)+36)=C
aW=1
*_u8(a,uint32(c)+151)=uint8(aW)
aC=0
*_i64(a,uint32(c)+40)=aC
aX=65282
*_u16(a,uint32(c)+148)=uint16(aX)
*_i64(a,uint32(c)+28)= -4294967295
*_i64(a,uint32(c)+64)=aC
*_i32(a,uint32(c)+48)=C
if Q==C{goto v
}
w:R=Fn22912(m,B,Q)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if R!=0{p=R
goto d
}
h:a0= *_i32(a,uint32(l0))
a1= *_i32(a,uint32(a0))
b3= *_i64(a,uint32(a1)+40)
*_i64(a,uint32(l3))=b3
p=0
d:m.G0=g+16
return p
q:S=0
*_i32(a,uint32(g)+8)=S
T=Fn23999(m,l0,l1|4,g+8,S)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
b= *_i32(a,uint32(g)+8)
if b==0{goto i
}
U=int32(*_i16(a,uint32(b)+16))
if 0<U{goto x
}
y:a9= *_i32(a,uint32(b)+220)
if a9==0{goto i
}
ba=int32(*_u16(a,uint32(b)+152))
bb=ba&65532|1
*_u16(a,uint32(b)+152)=uint16(bb)
i:bc= *_i32(a,uint32(l2)+4)
bd=Fn23026(m,b,1,bc)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if T!=0{l=T
goto b
}
e=2
z:bf= *_i32(a,uint32(d)+16)
if e<=bf+1{goto A
}
bO=Fn22901(m,b)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if b==0{goto B
}
I= *_i32(a,uint32(b))
b4= *_i64(a,uint32(b)+136)
if 0<b4{goto C
}
D:aA=Fn22911(m,b)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
J=0
*_i32(a,uint32(b)+36)=J
bS=1
*_u8(a,uint32(b)+151)=uint8(bS)
aD=0
*_i64(a,uint32(b)+40)=aD
bT=65282
*_u16(a,uint32(b)+148)=uint16(bT)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=aD
*_i32(a,uint32(b)+48)=J
if aA==J{goto E
}
j:bV=Fn22912(m,I,aA)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
l=bV
b:bZ= *_i32(a,uint32(d))
b5= *_i64(a,uint32(bZ)+40)
*_i64(a,uint32(l3))=b5
p=l
goto d
r:if t&36!=0{goto F
}
if t&8!=0{goto G
}
if t&18==0{n=aB
goto c
}
aG= *_i32(a,uint32(i)+8)
if aG==0{n=aB
goto c
}
aH=m.G0
N=16
q=aH-N
m.G0=q
*_i64(a,uint32(q)+8)=0
aI= *_i32(a,uint32(i)+8)
aJ= *_i32(a,uint32(i)+12)
aK=int32(*_u8(a,uint32(i)+18))
aL=Fn23037(m,aI,q+8,aJ,aK)
a=m.M
b1= *_i64(a,uint32(q)+8)
m.G0=q+N
n=b1
c: *_i64(a,uint32(l3))=n
p=L
goto d
F:b0= *_i64(a,uint32(i))
n=b0
goto c
G:K= *_f64(a,uint32(i))
if base.F64_lt(K,float64(-9.223372036854775e+18))!=0{goto H
}
if base.F64_gt(K,float64(9.223372036854775e+18))!=0{goto I
}
n=base.I64_trunc_sat_f64_s(K)
goto c
H:n=int64(-9223372036854775807-1)
goto c
I:n=9223372036854775807
goto c
s:p=20
goto d
a:return 0
t:Fn22910(m,B,c)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto u
v:aY=int32(*_u8(a,uint32(B)+87))
if aY==0{goto h
}
goto w
x:a3= *_i32(a,uint32(b)+100)
u=16
D=a3
V=L
W=U
J:E=u+D
a4=int32(*_u8(a,uint32(E)+1))
if a4&144==0{goto K
}
L:Fn22978(m,E-16)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7=int32(*_u16(a,uint32(b)+16))
a8= *_i32(a,uint32(b)+100)
F=a8
G=a7
M:X=1
*_u16(a,uint32(u+F))=uint16(X)
Y=V+X
if Y<base.I32_extend16_s(G){u=u+40
D=F
V=Y
W=G
goto J
}
goto y
K:a5= *_i32(a,uint32(E+8))
if a5==0{F=D
G=W
goto M
}
goto L
N:l=s
goto b
e:if s==0{e=e+1
goto z
}
goto N
f:bX=Fn23026(m,b,e,A)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
s=bX
goto e
A:v=0
bg= *_i32(a,uint32(d)+36)
bh= *_i32(a,uint32(d)+24)
H=int32(*_u8(a,uint32(bh+e-2)))
if H!=0{goto O
}
Z=bg
P:if Z!=0{s=v
goto e
}
f= *_i32(a,uint32(l2+e<<2))
bi=int32(*_u16(a,uint32(f)+16))
aa=1025
if bi&aa!=aa{goto k
}
j= *_i32(a,uint32(l0)+28)
if j==0{goto k
}
ab= *_i32(a,uint32(j)+120)
if ab==0{goto l
}
ac=e-1
bj=int32(*_u16(a,uint32(j)+144))
if uint32(bj)<=uint32(ac){goto l
}
o=ab+ac*40
Q:af=int32(*_u16(a,uint32(o)+16))
if af&8192!=0{goto R
}
S:ag= *_i32(a,uint32(j))
ah= *_i32(a,uint32(j)+36)
if ah==0{goto T
}
U:bn=Fn22912(m,ag,ah)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
aj=bn
V: *_i32(a,uint32(j)+36)=aj
bp= *_i32(a,uint32(d)+64)
if bp==0{A=o
goto f
}
if H&255!=0{A=o
goto f
}
bq= *_i32(a,uint32(d)+16)
ak=bq+e
al=24564760
h= *_i32(a,uint32(l0)+28)
if h==0{r=al
goto m
}
am= *_i32(a,uint32(h)+120)
if am==0{goto n
}
an=ak-1
br=int32(*_u16(a,uint32(h)+144))
if uint32(br)<=uint32(an){goto n
}
r=am+an*40
m:aq=int32(*_u16(a,uint32(r)+16))
if aq&8192!=0{goto W
}
X:if h!=0{goto Y
}
Z:bx=Fn23026(m,b,ak,r)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
A=o
goto f
O:Z=v
goto P
k:bz=Fn23991(m,d,f)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz==0{A=f
goto f
}
w=Fn22979(m,f)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
x=int32(*_u16(a,uint32(f)+16))
if x&2==0{goto o
}
bC=int32(*_u8(a,uint32(f)+18))
if bC!=1{goto o
}
bD= *_i32(a,uint32(f)+12)
k=bD
g:bH=int32(*_u8(a,uint32(w)+16))
if bH==0{z=16
goto p
}
if k==17{goto aa
}
y=17
ab:bI=int32(*_u8(a,uint32(y+w)))
if bI==0{z=y
goto p
}
aw=y+1
if k!=aw{y=aw
goto ab
}
l=20
goto b
l:ad= *_i32(a,uint32(j))
ae=25
*_i32(a,uint32(ad)+64)=ae
Fn22921(m,ad,ae)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
o=24564760
goto Q
R:bl=af&40959|16384
*_u16(a,uint32(o)+16)=uint16(bl)
goto S
T:ai=0
bm=int32(*_u8(a,uint32(ag)+87))
if bm==ai{aj=ai
goto V
}
goto U
n:ao= *_i32(a,uint32(h))
ap=25
*_i32(a,uint32(ao)+64)=ap
Fn22921(m,ao,ap)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
r=al
goto m
W:bt=aq&40959|16384
*_u16(a,uint32(r)+16)=uint16(bt)
goto X
Y:ar= *_i32(a,uint32(h))
as= *_i32(a,uint32(h)+36)
if as==0{goto ac
}
ad:bv=Fn22912(m,ar,as)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
au=bv
ae: *_i32(a,uint32(h)+36)=au
goto Z
ac:at=0
bu=int32(*_u8(a,uint32(ar)+87))
if bu==at{au=at
goto ae
}
goto ad
o:if x&16!=0{goto af
}
if x&1!=0{k=0
goto g
}
bF=Fn22983(m,f,1)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
k=bF
goto g
af:av= *_i32(a,uint32(f)+12)
if x&1024==0{k=av
goto g
}
bE= *_i32(a,uint32(f))
k=bE+av
goto g
p:ax=1
ay= -1
bJ=Fn23022(m,b,e,z+w+ax,base.I64_extend_i32_s(k+(z^ay)),ay,ax)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if H&255!=0{s=v
goto e
}
bL= *_i32(a,uint32(d)+16)
az=16
bM=Fn23022(m,b,bL+e,w+az,base.I64_extend_i32_s(z-az),-1,1)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
s=v
goto e
aa:l=20
goto b
B:l=0
goto b
C:Fn22910(m,I,b)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto D
E:bU=int32(*_u8(a,uint32(I)+87))
if bU==0{l=0
goto b
}
goto j
goto j
}
func Fn24713(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ad,b,c,w,ae,x,af,ag,ah,ai,aj,y,ak,al,z,am int32
var an,ao,ap,aq,A,g,k,l,ar,as,B,n,o,p,at,au int32
var C,q,D,r,av,aw,ax,ay,E,F,az,h,s,aA,G,aB int32
var aC,aD,aE,aF,H,j,aG,I,aH,J,aI,t,aJ,aK,f,aL int32
var K,aM,aN,aO,aP,aQ,i,aR,L,N,aS,aT,aU,O,P,aV int32
var aW,aX,Q,aY,aZ,a0,a1,R,a2,a3,a4,S,T,a5,a6,a7 int32
var U,V,a8,a9,ba,bb,bc,bd,e,be,W,bf,bg,bh,bi,bj int32
var bk,d int32
var X,bl,u,Y,Z,v,aa,bm,ab,ac,bn,bo int64
ad=m.G0
b=ad-416
m.G0=b
c= *_i32(a,uint32(l1)+8)
w=int32(*_u8(a,uint32(c)+76))
if w&2!=0{goto l
}
if w&1!=0{goto m
}
X= *_i64(a,uint32(c)+24)
if 0<=X{goto n
}
g=l3
o:k=c+44
l= *_i32(a,uint32(k))
if l==0{goto p
}
ar= *_i32(a,uint32(l)+8)
as= *_i32(a,uint32(l)+12)
B=base.B2i32(uint32(as)<=uint32(ar))
q:if B==0{q=g
D=k
goto j
}
if 4<uint32(g){goto r
}
h=g
s=k
s:if l0==0{goto c
}
aA=int32(*_u8(a,uint32(l0)+1075))
if aA&64==0{goto c
}
G= *_i32(a,uint32(l0)+2064)
if G!=0{goto t
}
aD= *(*int32)(unsafe.Add(a,_consts[72]))
if aD<=0{goto c
}
u: *_i32(a,uint32(b)+96)=h
Fn24495(m,l0,8690552,b+96)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
c:aF= *_i32(a,uint32(c)+16)
v:H=0
*_u8(a,uint32(b)+140)=uint8(H)
j=Fn24703(m,aF,b+144,256,b+140,H)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if j== -2{goto v
}
*_i32(a,uint32(b)+412)=j
if 256<uint32(j){f=h
goto h
}
I=Fn24281(m,s,b+144,j,b+140)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if I==0{goto w
}
t=I
x: *_i32(a,uint32(c)+40)=t
aJ=int32(*_u8(a,uint32(c)+76))
aK=aJ|2
*_u8(a,uint32(c)+76)=uint8(aK)
d=t
b:m.G0=b+416
return d
l:if l0==0{goto d
}
ae=int32(*_u8(a,uint32(l0)+1075))
if ae&64==0{goto d
}
x= *_i32(a,uint32(l0)+2064)
if x!=0{goto y
}
ah= *(*int32)(unsafe.Add(a,_consts[72]))
if ah<=0{goto d
}
z:ai= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+132)=ai
*_i32(a,uint32(b)+128)=l3
Fn24495(m,l0,9427574,b+128)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d:y=0
*_u8(a,uint32(l5))=uint8(y)
*_i32(a,uint32(l4))=y
ak= *_i32(a,uint32(c)+40)
d=ak
goto b
y:af= *_i32(a,uint32(x)+4)
if af<=0{goto d
}
ag= *(*int32)(unsafe.Add(a,_consts[72]))
if 0<ag{goto z
}
goto d
a:return 0
m:if l0==0{goto e
}
al=int32(*_u8(a,uint32(l0)+1075))
if al&64==0{goto e
}
z= *_i32(a,uint32(l0)+2064)
if z!=0{goto A
}
ao= *(*int32)(unsafe.Add(a,_consts[72]))
if ao<=0{goto e
}
B: *_i32(a,uint32(b)+112)=l3
Fn24495(m,l0,9420736,b+112)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
e:aq=1
*_u8(a,uint32(l5))=uint8(aq)
A=0
*_i32(a,uint32(l4))=A
d=A
goto b
A:am= *_i32(a,uint32(z)+4)
if am<=0{goto e
}
an= *(*int32)(unsafe.Add(a,_consts[72]))
if 0<an{goto B
}
goto e
h:if l0==0{goto f
}
aL=int32(*_u8(a,uint32(l0)+1075))
if aL&64==0{goto f
}
K= *_i32(a,uint32(l0)+2064)
if K!=0{goto C
}
aO= *(*int32)(unsafe.Add(a,_consts[72]))
if aO<=0{goto f
}
D: *_i32(a,uint32(b)+80)=f
aP= *_i32(a,uint32(b)+412)
*_i32(a,uint32(b)+84)=aP
Fn24495(m,l0,8440766,b+80)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
f:i= *_i32(a,uint32(b)+412)
switch i+2{case 0,1:goto E
case 2:goto F
default:}
switch i-268435456{case 0:goto G
case 1:goto H
default:}
if uint32(f)<uint32(i){goto I
}
bm= *_i64(a,uint32(c)+32)
ab=bm+base.I64_extend_i32_u(i)
*_i64(a,uint32(c)+32)=ab
ac= *_i64(a,uint32(c)+24)
if 0<=ac{goto J
}
K: *_i32(a,uint32(l4))=i
bc=int32(*_u8(a,uint32(c)+76))
bd=bc&1
*_u8(a,uint32(l5))=uint8(bd)
e=0
i:if l0==0{d=e
goto b
}
be=int32(*_u8(a,uint32(l0)+1075))
if be&64==0{d=e
goto b
}
W= *_i32(a,uint32(l0)+2064)
if W!=0{goto L
}
bh= *(*int32)(unsafe.Add(a,_consts[72]))
if bh<=0{d=e
goto b
}
M:bn= *_i64(a,uint32(c)+24)
bo= *_i64(a,uint32(c)+32)
bi= *_i32(a,uint32(l4))
bj=int32(*_u8(a,uint32(l5)))
*_i32(a,uint32(b+32))=bj
*_i32(a,uint32(b+28))=bi
*_i32(a,uint32(b+24))=e
*_i64(a,uint32(b+16))=bo
*_i64(a,uint32(b)+8)=bn
*_i32(a,uint32(b))=f
Fn24495(m,l0,9106206,b)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
d=e
goto b
r:ay= *_i32(a,uint32(c)+16)
N:E=0
*_u8(a,uint32(b)+144)=uint8(E)
F=Fn24703(m,ay,l2,g,b+144,E)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if F== -2{goto N
}
*_i32(a,uint32(b)+412)=F
f=g
goto h
j:r=Fn24283(m,D,l2,q,b+412)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if r==0{f=q
goto h
}
*_i32(a,uint32(c)+40)=r
aw=int32(*_u8(a,uint32(c)+76))
ax=aw|2
*_u8(a,uint32(c)+76)=uint8(ax)
d=r
goto b
O:n=0
o=c+44
p= *_i32(a,uint32(o))
if p==n{goto P
}
at= *_i32(a,uint32(p)+8)
au= *_i32(a,uint32(p)+12)
C=base.B2i32(uint32(au)<=uint32(at))
Q:if C!=0{h=n
s=o
goto s
}
q=n
D=o
goto j
n:bl= *_i64(a,uint32(c)+32)
u=X-bl
if u<=0{goto O
}
Y=base.I64_extend_i32_u(l3)
if uint64(u)<uint64(Y){goto R
}
Z=Y
S:g=base.I32_wrap_i64(Z)
goto o
R:Z=u
goto S
p:B=1
goto q
P:C=1
goto Q
t:aB= *_i32(a,uint32(G)+4)
if aB<=0{goto c
}
aC= *(*int32)(unsafe.Add(a,_consts[72]))
if 0<aC{goto u
}
goto c
w:J=Fn24283(m,s,l2,h,b+412)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if J==0{f=h
goto h
}
t=J
goto x
C:aM= *_i32(a,uint32(K)+4)
if aM<=0{goto f
}
aN= *(*int32)(unsafe.Add(a,_consts[72]))
if 0<aN{goto D
}
goto f
E:Fn24486(m,l0,9146424,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
S=0
*_u8(a,uint32(l5))=uint8(S)
*_i32(a,uint32(l4))=S
T=26
*_i32(a,uint32(c)+40)=T
a5=int32(*_u8(a,uint32(c)+76))
a6=a5|2
*_u8(a,uint32(c)+76)=uint8(a6)
e=T
goto i
H:if l0==0{goto g
}
aX=int32(*_u8(a,uint32(l0)+1075))
if aX&64==0{goto g
}
Q= *_i32(a,uint32(l0)+2064)
if Q!=0{goto T
}
a0= *(*int32)(unsafe.Add(a,_consts[72]))
if a0<=0{goto g
}
U: *_i32(a,uint32(b)+64)=f
Fn24495(m,l0,8811659,b- -64)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
g:R=0
*_u8(a,uint32(l5))=uint8(R)
*_i32(a,uint32(l4))=R
a2=Fn25149(m,l0,1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
e=a2
goto i
G:Fn24486(m,l0,8811629,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
O=0
*_u8(a,uint32(l5))=uint8(O)
*_i32(a,uint32(l4))=O
P=42
*_i32(a,uint32(c)+40)=P
aV=int32(*_u8(a,uint32(c)+76))
aW=aV|2
*_u8(a,uint32(c)+76)=uint8(aW)
e=P
goto i
F:v= *_i64(a,uint32(c)+24)
if v<0{goto k
}
aa= *_i64(a,uint32(c)+32)
if v<=aa{goto k
}
*_i64(a,uint32(b)+56)=v
*_i64(a,uint32(b)+48)=aa
Fn24486(m,l0,9089898,b+48)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
d=26
goto b
k:L=1
*_u8(a,uint32(l5))=uint8(L)
N=0
*_i32(a,uint32(l4))=N
aS=int32(*_u8(a,uint32(c)+76))
aT=aS|L
*_u8(a,uint32(c)+76)=uint8(aT)
e=N
goto i
T:aY= *_i32(a,uint32(Q)+4)
if aY<=0{goto g
}
aZ= *(*int32)(unsafe.Add(a,_consts[72]))
if 0<aZ{goto U
}
goto g
I:Fn24486(m,l0,8880982,0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
U=0
*_u8(a,uint32(l5))=uint8(U)
*_i32(a,uint32(l4))=U
V=26
*_i32(a,uint32(c)+40)=V
a8=int32(*_u8(a,uint32(c)+76))
a9=a8|2
*_u8(a,uint32(c)+76)=uint8(a9)
d=V
goto b
J:ba=int32(*_u8(a,uint32(c)+76))
bb=ba&254|base.B2i32(ac<=ab)
*_u8(a,uint32(c)+76)=uint8(bb)
goto K
L:bf= *_i32(a,uint32(W)+4)
if bf<=0{d=e
goto b
}
bg= *(*int32)(unsafe.Add(a,_consts[72]))
if 0<bg{goto M
}
d=e
goto b
}
func Fn26897(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var x,aW,d,aX,aY,V,aZ,a0,a1,e,W,j,c,a2,a3,a4 int32
var a5,o,a6,a7,a8,y,z,X,a9,Y,ba,bb,Z,bc,A,B int32
var C,bd,be,aa,ab,p,k,ac,ad,D,E,ae,bf,bg,af,bh int32
var bi,ag,F,ah,q,bj,bk,bl,ai,bm,bn,bo,bp,aj,ak,al int32
var r,bq,am,br,s,an,G,ao,ap,H,aq,ar,I,bs,as,bt int32
var J,at,t,l,h,u,au,bu,bv,av,aw,ax,ay,az,bw,i int32
var f,n,K,aA,aB,b,v,aC,L,aD,aE,N,aF,O,aG,bx int32
var aH,aI,aJ,aK,P,aL,aM,aN,w,g,Q,aO,by,R,aP,bz int32
var bA,aQ,bB,S,aR,T,U,bC,bD,aS,aT,bE,bF,bG,bH,bI int32
var bJ,bK,aU,aV int32
var bL int64
x=0
aW=m.G0
d=aW-384
m.G0=d
aX= *_i32(a,uint32(l1)+uint32(_consts[73]))
aY=int32(*_u8(a,uint32(aX)+77))
if aY!=0{goto j
}
V=3
k:Fn26194(m,l6,l0,l1,l2,V)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(l1)+uint32(_consts[73]))
a1=int32(*_u8(a,uint32(a0)+77))
if a1!=0{goto l
}
e=3
m:W=l1+13856
j=0
c=x
n:if j==e*44{goto o
}
am=l1+j
br= *_i32(a,uint32(am)+uint32(_consts[74]))
if br==0{I=c
goto c
}
s= *_i32(a,uint32(am)+uint32(_consts[75]))
an= *_i32(a,uint32(j+l6+20))
G=1
ao=base.I32_div_s(an+s>>(uint(G)%32),s)
if ao<=G{goto p
}
ap=ao
q:if ap<c{I=c
goto c
}
H=1
aq=base.I32_div_s(an+s>>(uint(H)%32),s)
if aq<=H{goto r
}
ar=aq
s:I=ar
c:j=j+44
c=I
goto n
j:V=1
goto k
a:return
l:e=1
goto m
t:bs= *_i32(a,uint32(l5)+32)
as= *_i32(a,uint32(l1)+uint32(_consts[73]))
bt=int32(*_u8(a,uint32(as)+77))
*_i64(a,uint32(l5)+36)=0
if bt!=0{goto u
}
J=3
v:at=0
t=at
l=at
w:if l==J*44{goto x
}
bI= *_i32(a,uint32(l+W))
if bI!=0{goto y
}
aV=t
z:t=aV
l=l+44
goto w
o:a2= *_i32(a,uint32(l5)+12)
if a2==0{goto b
}
a3= *_i32(a,uint32(l5)+16)
if a3<c{goto b
}
a4= *_i32(a,uint32(l5)+24)
if a4<l4{goto b
}
a5= *_i32(a,uint32(l5)+20)
if e<=a5{goto d
}
b:if l5!=0{goto A
}
B: *_i32(a,uint32(l5)+20)=e
*_i32(a,uint32(l5)+16)=c
Z=392
if l4!=0{goto C
}
D:A=l4*Z
B=Fn26112(m,A)
a=m.M
if B==0{goto e
}
if A!=0{goto E
}
F:C=B
G: *_i32(a,uint32(l5)+28)=C
if C==0{goto H
}
I: *_i32(a,uint32(l5)+24)=l4
aa=0
if aa<l4{goto J
}
ab=aa
K:p=0
k=4
L:if p==ab{goto M
}
if p<l4-1{goto N
}
bp= *_i32(a,uint32(l5)+28)
bL= *_i64(a,uint32(l1)+uint32(_consts[76]))
*_i64(a,uint32(bp+k-4))=bL
f:p=p+1
k=k+392
goto L
d:aj=0
*_u8(a,uint32(l5)+44)=uint8(aj)
ak=2
al=c<<(uint(ak)%32)
r=aj
O:if r==e<<(uint(ak)%32){goto t
}
if al!=0{goto P
}
Q:r=r+4
goto O
A:o=0
R:if o!=12{goto S
}
a7= *_i32(a,uint32(l5)+32)
Fn26114(m,a7)
a=m.M
a8= *_i32(a,uint32(l5)+28)
if a8==0{goto g
}
y=0
z=4
T:X= *_i32(a,uint32(l5)+28)
a9= *_i32(a,uint32(l5)+24)
if a9-1<=y{goto U
}
Y=X+z
ba= *_i32(a,uint32(Y-4))
Fn26114(m,ba)
a=m.M
bb= *_i32(a,uint32(Y))
Fn26114(m,bb)
a=m.M
y=y+1
z=z+392
goto T
S:a6= *_i32(a,uint32(l5+o))
Fn26114(m,a6)
a=m.M
o=o+4
goto R
g:base.MemoryFill(m,l5,int32(0),int32(48))
goto B
U:Fn26114(m,X)
a=m.M
goto g
e:C=0
goto G
C:bc=base.I32_div_u_s(int32(2147418101),l4)
if uint32(bc)<uint32(Z){goto e
}
goto D
E:base.MemoryFill(m,B,int32(0),A)
goto F
H:bd= *_i32(a,uint32(l1)+44)
Fn26098(m,bd,2,9141575,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto I
J:ab=l4
goto K
M:ac=0
if ac<e{goto V
}
ad=ac
W:D=ad
E=l5
X:if D==0{goto Y
}
af=Fn26111(m,8,c<<2)
a=m.M
*_i32(a,uint32(E))=af
if af==0{goto Z
}
aa:D=D-1
E=E+4
goto X
V:ad=e
goto W
Y:ae=Fn26111(m,8,c*e*28)
a=m.M
*_i32(a,uint32(l5)+32)=ae
if ae==0{goto ab
}
ac: *_i32(a,uint32(l5)+12)=1
goto d
ab:bf= *_i32(a,uint32(l1)+44)
Fn26098(m,bf,2,8885782,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto ac
Z:bh= *_i32(a,uint32(l1)+44)
Fn26098(m,bh,2,9159451,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto aa
N:ag=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(1292704))){q=ag
goto h
}
F=Fn38022(m,1292723)
a=m.M
if F==0{q=ag
goto h
}
ah=(F+19)& -16
*_i32(a,uint32(ah-4))=F
q=ah
h:bj= *_i32(a,uint32(l5)+28)
*_i32(a,uint32(bj+k-4))=q
if q==0{goto ad
}
ae:ai=Fn26111(m,8,4704)
a=m.M
bm= *_i32(a,uint32(l5)+28)
*_i32(a,uint32(bm+k))=ai
if ai!=0{goto f
}
bn= *_i32(a,uint32(l1)+44)
Fn26098(m,bn,2,8602314,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto f
ad:bk= *_i32(a,uint32(l1)+44)
Fn26098(m,bk,2,8863499,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto ae
P:bq= *_i32(a,uint32(r+l5))
base.MemoryFill(m,bq,int32(255),al)
goto Q
p:ap=G
goto q
r:ar=H
goto s
u:J=1
goto v
x: *_i32(a,uint32(d)+12)=t
*_i32(a,uint32(d)+8)=0
h=x
u=x
af:if h!=J{goto ag
}
aM=392
aN=28
w=l4
g=l4*aN+l3-aN
Q=l4*aM-aM
ah:if 0<w{goto ai
}
aQ= *_i32(a,uint32(l3)+24)
if aQ!=0{goto aj
}
ak:S=l4
aR=base.B2i32(aQ==0)
al:T=l3+20+S*28
U=S
am:if U<=1{goto an
}
aS=U-1
aT=T-28
bE= *(*int32)(unsafe.Add(a,_consts[77]))
bF=m.T0[bE].(func(*base.Module,int32)int32)(m,T-48)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF!=0{T=aT
U=aS
goto am
}
bH= *_i32(a,uint32(aT))
base.MemoryCopy(m,d+8,bH+16,int32(376))
S=aS
aR=0
goto al
ag:au=h*44
bu= *_i32(a,uint32(W+au))
if bu!=0{goto ao
}
aL=u
ap:h=h+1
u=aL
goto af
ao:if h!=0{goto aq
}
av=0
ar:aw=int32(base.Ui32(int32(8))>>(uint(av)%32))
ax=au+(l6+4)
ay= *_i32(a,uint32(ax))
az= *_i32(a,uint32(ay)+4)
bw=base.I32_div_s(az*3,int32(2))
i= *_i32(a,uint32(ax)+16)
f=0
n=0
as:if n<i{goto at
}
aL=f+u
goto ap
aq:bv= *_i32(a,uint32(as)+100)
av=base.B2i32(bv!=0)
goto ar
at:K=f&1
aA=d+8+K<<2
aB= *_i32(a,uint32(aA))
b=bs+aB*28
*_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b)+16)=K
v=n-aw
aC=0
if aC<v{goto au
}
L=aC
av: *_i32(a,uint32(b))=L
aD=i-n
if aD<bw{goto aw
}
aE=az
ax:N=aE+n
if N<i{goto ay
}
aF=0
az:O=N-aF
*_i32(a,uint32(b)+4)=O
if K==0{goto aA
}
aH=O+3
if aH<i{goto aB
}
aI=i
aC: *_i32(a,uint32(b)+24)=aI
aJ=3
if v<=aJ{goto aD
}
aK=v
aE: *_i32(a,uint32(b)+20)=aK-3
i:P=1
*_i32(a,uint32(aA))=aB+P
*_i32(a,uint32(l5)+36)=f+u+P
f=f+P
n=N
goto as
au:L=v
goto av
aw:aE=aD
goto ax
ay:aF=aw
goto az
aA:aG=3
*_i32(a,uint32(b)+24)=O-aG
*_i32(a,uint32(b)+20)=L+aG
if f==0{goto aF
}
aG:bx= *_i32(a,uint32(ay)+12)
if f!=bx-1{goto i
}
*_i32(a,uint32(b)+24)=i
goto i
aF: *_i32(a,uint32(b)+20)=0
goto aG
aB:aI=aH
goto aC
aD:aK=aJ
goto aE
ai: *_i32(a,uint32(g+16))=l5
aO=12
*_i32(a,uint32(g+aO))=17240
by= *_i32(a,uint32(l5)+28)
R=by+Q
*_i32(a,uint32(g+20))=R
*_i32(a,uint32(R+8))=l6
*_i32(a,uint32(g+24))=0
*_i32(a,uint32(R+aO))=l7
if w==1{goto aH
}
aP=27922980
aI:bz= *_i32(a,uint32(aP))
m.T0[bz].(func(*base.Module,int32))(m,g)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
w=w-1
g=g-28
Q=Q-392
goto ah
aH:aP=27922984
goto aI
aj:bB= *_i32(a,uint32(l3)+20)
base.MemoryCopy(m,d+8,bB+16,int32(376))
goto ak
an:if aR&1==0{goto aJ
}
aK:m.G0=d+384
return
aJ:bC= *_i32(a,uint32(l1)+44)
Fn26099(m,bC,d+8)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto aK
y:bJ= *_i32(a,uint32(l+l6+4))
bK= *_i32(a,uint32(bJ)+12)
aU=1
aV=(bK+aU)>>(uint(aU)%32)+t
goto z
}
func Fn27206(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bh,r,bi,ah,ai,aj,C,ak,s,al,t,bj,D,am,E,F int32
var an,ao,ap,aq,G,ar,g,bk,as,H,I,i,c,at,n,J int32
var bl,au,av,K,L,bm,aw,ax,ay,d,N,az,aA,aB,aC,aD int32
var O,P,aE,h,aF,aG,aH,Q,u,bn,aI,aJ,e,j,v,aK int32
var bo,b,bp,aL,aM,bq,aN,br,R,aO,o,aP,aQ,bs,bt,k int32
var S,f,T,aR,bu,aS,l,w,U,p,aT,aU,bv,q,x,aV int32
var bw,aW,aX,aY,y,bx,aZ,a0,by,bz,bA,bB,V,a1,a2,a3 int32
var W,X,a4,Y,Z,aa,a5,ab,a6,a7,a8,a9,ac,z,ba,bC int32
var ad,bb,bc,bd,A,ae,B,be,bf,bD,bE,bF,bg,af,ag int32
_,_=bj,bx
bh=m.G0
r=bh-16
m.G0=r
bi= *_i32(a,uint32(l0)+4048)
ah= *_i32(a,uint32(bi))
ai=int32(*_u8(a,uint32(ah)))
aj=int32(*_u8(a,uint32(ai)+uint32(_consts[78])))
C=l0+l1*1336
ak= *_i32(a,uint32(C+20))
s=int32(uint32(aj)>>(uint(ak)%32))
if uint32(s)<4{goto d
}
al=0
e:t=0
bj=base.B2i32(t<l1)
if t<l1{goto f
}
D=t
g:am= *_i32(a,uint32(l0)+4084)
E=(am&(am>>31)>>3+aj)>>(uint(ak)%32)
F=D+E
an=int32(*_u8(a,uint32(ai)+uint32(_consts[79])))
ao= *_i32(a,uint32(C+24))
ap=int32(uint32(an)>>(uint(ao)%32))
if uint32(ap)<4{goto h
}
aq=0
i:if t<l1{goto j
}
G=0
k:ar= *_i32(a,uint32(l0)+4092)
g=G+(ar&(ar>>31)>>3+an)>>(uint(ao)%32)
bk= *_i32(a,uint32(l0)+uint32(_consts[80]))
if l1!=0{goto l
}
as=9944
m:H= *_i32(a,uint32(C+128))
I=int32(*_u16(a,uint32(l0+l1<<1)+uint32(_consts[81])))
i=H+I
c=int32(*_u8(a,uint32(l1+ah+130)))
at=base.I32_clz(c)
n=0
J=31-at
n:if 0<J{goto o
}
av=int32(1)<<(uint(32-at)%32)-c
if av<=n{goto p
}
ax=n
q:ay=G+ap
d=D+s
*_u8(a,uint32(i))=uint8(ax)
N=1
az=g-N
aA=az+F
if aA<=N{goto r
}
aB=aA
s:aC=c-2
if uint32(aC)<=uint32(c){goto t
}
aD=0
u:O=1
P=l2+8
aE=F-O
h=O
v:if h==aB{goto w
}
aI=h-g
if h<aE{goto x
}
aJ=aE
y:e=aJ
z:if e<=aI|aI>>31{goto A
}
j=h-e
v=r+8
aK=0
bo=m.G0
b=bo-128
if aK<e{goto B
}
*_i64(a,uint32(b)+116)= -1
if j<=0{goto C
}
aN=(j-1)*d
D:br=int32(*_u8(a,uint32(i+aN+e)))
R=br
a: *_i32(a,uint32(b)+124)=R
aO=0
base.MemoryFill(m,b+32,aO,int32(72))
o=aO
E:if o!=12{goto F
}
k=0
S=b
G:if k==8{goto H
}
*_i32(a,uint32(S))=k
*_u8(a,uint32(k+v))=uint8(k)
k=k+1
S=S+4
goto G
d:al=2
goto e
f:D=al
goto g
h:aq=2
goto i
j:G=aq
goto k
l:as=10574
goto m
o:bl=Fn27037(m,l2+8)
a=m.M
au=J-1
n=int32(int64(bl<<(uint(au)%32))|int64(n))
J=au
goto n
p:K=0
L=1
I:if!(0<L){ax=K+(n<<1-av)
goto q
}
bm=Fn27037(m,l2+8)
a=m.M
aw=L-1
K=int32(int64(bm<<(uint(aw)%32))|int64(K))
L=aw
goto I
r:aB=N
goto s
t:aD=aC
goto u
J:if g<ay{goto K
}
bg=g
L:af=bg-g
ag=H+(d*g+I)
M:if af!=0{goto N
}
m.G0=r+16
return
b:goto J
w:if s<=E{goto b
}
aF=0
if aF<g{goto O
}
aG=aF
P:aH=s-E
Q=aG
u=F+I+H-1
Q:if Q==0{goto b
}
if aH!=0{goto R
}
S:Q=Q-1
u=u+d
goto Q
O:aG=g
goto P
R:bn=int32(*_u8(a,uint32(u)))
base.MemoryFill(m,u+1,bn,aH)
goto S
x:aJ=h
goto y
A:h=h+1
goto v
T:V=bk+as+c*90-180+bB*18
a1=int32(*_u16(a,uint32(P)+20))
a2=int32(uint32(a1)>>8)
a3= *_i32(a,uint32(P)+16)
X=V
Y=c<<2
aa= -1
ab=a1
W=X
a4=Y
Z=aa
a5=ab
U:a6=int32(*_u16(a,uint32(W)))
a7=1
a8=int32(uint32(a2*int32(uint32(a6)>>6))>>(uint(a7)%32))
a9=2
ac=Z+a7
z=a4-4
if uint32(int32(uint32(a3)>>16))<uint32(a8+z){X=W+a9
Y=z
aa=ac
ab=a8+(c-Z)<<(uint(a9)%32)-8
W=X
a4=Y
Z=aa
a5=ab
goto U
}
ba=int32(uint32(a2*int32(uint32(a6)>>6))>>1)
Fn27038(m,P,a3-(ba+z)<<16,a5-ba-z)
a=m.M
bC=int32(*_u8(a,uint32(l2)+32))
if bC!=0{goto V
}
W:bF=int32(*_u8(a,uint32(r+8+ac)))
*_u8(a,uint32(i+d*j+e))=uint8(bF)
e=e-1
goto z
B:bp=int32(*_u8(a,uint32(i+d*j+e-1)))
*_i32(a,uint32(b)+116)=bp
if!(j<=0){aL=1
aM=(j-aL)*d
bq=int32(*_u8(a,uint32(i+aM+e-aL)))
*_i32(a,uint32(b)+120)=bq
aN=aM
goto D
}
*_i32(a,uint32(b)+120)= -1
R= -1
goto a
C:R= -1
goto a
F:aP= *_i32(a,uint32(b+116+o))
if 0<=aP{goto X
}
Y:o=o+4
goto E
X:aQ=b+32+aP<<2
bs= *_i32(a,uint32(aQ))
bt= *_i32(a,uint32(o)+uint32(_consts[82]))
*_i32(a,uint32(aQ))=bs+bt
goto Y
H:f=aK
T=b+32|4
Z:if f!=3{goto aa
}
by= *_i32(a,uint32(b)+36)
bz= *_i32(a,uint32(b)+40)
bA= *_i32(a,uint32(b)+32)
bB= *_i32(a,uint32((by+bz)<<3+bA<<2)+uint32(_consts[83]))
goto T
c:f=aS
T=T+4
goto Z
aa:aR=b+32+f<<2
bu= *_i32(a,uint32(aR))
aS=f+1
l=f
w=aS
U=T
p=bu
ab:if c<=w{goto ac
}
y= *_i32(a,uint32(U))
bx=base.B2i32(p<y)
if p<y{goto ad
}
aZ=p
ae:if p<y{goto af
}
a0=l
ag:l=a0
w=w+1
U=U+4
p=aZ
goto ab
ac:if f==l{goto c
}
aT=l<<2
aU=int32(*_u8(a,uint32(l+v)))
bv= *_i32(a,uint32(b+32+aT))
q=l
x=b+28+aT
ah:if!(q<=f){aV=4
bw= *_i32(a,uint32(x))
*_i32(a,uint32(x+aV))=bw
aW=q+v
aX=1
aY=int32(*_u8(a,uint32(aW-aX)))
*_u8(a,uint32(aW))=uint8(aY)
*_i32(a,uint32(b+aY<<2))=q
q=q-aX
x=x-aV
goto ah
}
*_i32(a,uint32(aR))=bv
*_u8(a,uint32(f+v))=uint8(aU)
*_i32(a,uint32(b+aU<<2))=f
goto c
ad:aZ=y
goto ae
af:a0=w
goto ag
V:ad=V+c<<1
bb=int32(*_u16(a,uint32(ad)))
bc=4
bd=int32(uint32(bb)>>(uint(bc)%32))+base.B2i32(3<uint32(c))+bc
A=V
ae=0
ai:B=int32(*_u16(a,uint32(A)))
if ae<base.I32_extend8_s(ac){goto aj
}
be=B-int32(uint32(B)>>(uint(bd)%32))
ak: *_u16(a,uint32(A))=uint16(be)
bf=ae+1
if aD+O!=bf{A=A+2
ae=bf
goto ai
}
bD=int32(*_u16(a,uint32(ad)))
bE=bD+base.B2i32(uint32(bb)<32)
*_u16(a,uint32(ad))=uint16(bE)
goto W
aj:be=(32768-B)>>(uint(bd)%32)+B
goto ak
K:bg=ay
goto L
N:if d!=0{goto al
}
am:af=af-1
ag=ag+d
goto M
al:base.MemoryCopy(m,ag,i+d*az,d)
goto am
}
func Fn29097(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var a7,E,l,s,ao,e,a8,a9,ba,ap,aq,bb,d,ar,bc,bd int32
var be,bf,bg,bh,F,bi,bj,as,bk,bl,t,bm,bn,bo,at,au int32
var bp,bq,b,br,bs,bt,bu,bv,bw,h,bx,av,aw,by,bz,bA int32
var bB,bC,G,bD,u,H,ax,ay,az,aA,aB,bE,o,aC,aD,v int32
var aE,bF,bG,I,J,K,bH,bI,aF,aG,bJ,bK,p,aH,aI,w int32
var aJ,bL,bM,L,N,O,bN,aK,bO,bP,bQ,bR,aL,aM,x,bS int32
var bT,aN,n,aO,bU,bV,aP,y,P,i,bW,aQ,bX,bY,bZ,b0 int32
var aR,b1,b2,b3,Q,aS,aT,b4,c,R,S,T,U,b5,b6,b7 int32
var b8,q,b9,ca,cb,cc,cd,V,W,z,A,j,aU,aV,ce,cf int32
var cg,ch,f,aW,X,Y,B,C,k,aX,aY,ci,cj,ck,cl,g int32
var Z,cm,aZ,cn,co,cp,aa,cq,cr,cs,ct,cu,a0,a1,D,ab int32
var a2,cv,ac,ad,ae,cw,cx,a3,cy,cz,cA,af,a4,cB,ag,ah int32
var ai,cC,cD,cE,a5,cF,r,aj,cG,cH,a6,cI,ak,al,am,cJ int32
var cK,cL,cM,cN,cO,cP,an int32
var cQ,cR int64
a7= *_i32(a,uint32(l0)+uint32(_consts[84]))
E=int32(*_u8(a,uint32(a7)+77))
if E!=0{goto v
}
l=3
w:s=l0+261932
ao=l0+243744
e=1
x:if e!=8{goto y
}
return
v:l=1
goto w
y:a8= *_i32(a,uint32(l0)+uint32(_consts[85]))
a9=int32(*_u8(a,uint32(e)+uint32(_consts[86])))
if a8&a9!=0{goto z
}
cM= *_i32(a,uint32(l0)+uint32(_consts[87]))
if cM!=0{goto A
}
cN= *_i32(a,uint32(l0))
cO= *_i32(a,uint32(cN)+uint32(_consts[88]))
if cO==0{goto B
}
cP=int32(*_u8(a,uint32(l0)+uint32(_consts[89])))
an=base.B2i32(cP==1)
k:if an!=0{goto a
}
*_i32(a,uint32(s+e<<2))=0
a:e=e+1
goto x
z:ba= *_i32(a,uint32(l0)+uint32(_consts[90]))
ap=0
if 7<uint32((e-1)&255){d=ap
goto l
}
aq= *_i32(a,uint32(ao+e<<2+216))
if aq== -1{d=ap
goto l
}
bb= *_i32(a,uint32(ao+aq<<2+396))
d=bb
l:if d==0{goto C
}
ar= *_i32(a,uint32(l0))
bc= *_i32(a,uint32(ar)+uint32(_consts[91]))
if bc==0{goto e
}
bd= *_i32(a,uint32(l0)+uint32(_consts[92]))
if bd==0{goto e
}
be= *_i32(a,uint32(ar)+uint32(_consts[93]))
if be==0{goto e
}
switch e-1{case 0:goto D
default:case 3:goto E
case 6:goto F
}
e:F=0
bi=Fn27568(m,l0)
a=m.M
if bi==F{t=F
goto h
}
bj= *_i32(a,uint32(l0)+uint32(_consts[94]))
if bj!=0{t=F
goto h
}
as=1
bk=int32(*_u8(a,uint32(l0)+uint32(_consts[89])))
if bk==as{t=as
goto h
}
bl= *_i32(a,uint32(l0)+uint32(_consts[95]))
t=base.B2i32(1<bl)
h:if t==0{goto i
}
if e!=4{goto i
}
bm=int32(*_u8(a,uint32(l0)+uint32(_consts[96])))
if bm&1==0{goto i
}
bn= *_i32(a,uint32(l0)+uint32(_consts[97]))
bo= *_i32(a,uint32(l0)+uint32(_consts[98]))
if bn<bo-1{goto a
}
i:at= *_i32(a,uint32(d)+1244)
au= *_i32(a,uint32(l0)+uint32(_consts[99]))
if at==au{goto G
}
H:b=d+1228
if at<=au{goto I
}
J:bt= *_i32(a,uint32(d)+1312)
if 287<bt{goto f
}
bu= *_i32(a,uint32(l0)+uint32(_consts[100]))
bv=int32(*_u8(a,uint32(l0)+uint32(_consts[101])))
bw=m.G0
h=bw-160
m.G0=h
if b==0{goto K
}
bx= *_i32(a,uint32(b)+84)
if bx==288{goto L
}
av=h+12
aw=0
base.MemoryFill(m,av,aw,int32(148))
by= *_i32(a,uint32(b)+16)
bz= *_i32(a,uint32(b)+24)
bA= *_i32(a,uint32(b)+92)
bB= *_i32(a,uint32(b)+96)
bC= *_i32(a,uint32(b)+140)
G=Fn26184(m,av,by,bz,bA,bB,bC&8,288,bu,bv,aw)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
if G!=0{x=G
goto g
}
u=0
if u<l{goto M
}
H=u
N:ax=h+44
ay=d+1260
az=d+1236
aA=h+52
aB=d+1268
bE=int32(*_u8(a,uint32(b)+140))
if bE&8!=0{goto O
}
p=u
P:if p==H{goto m
}
aH=0
aI=2
w=base.B2i32(p!=aH)<<(uint(aI)%32)
aJ=p<<(uint(aI)%32)
bL= *_i32(a,uint32(aA+aJ))
bM= *_i32(a,uint32(aJ+aB))
L=bL
N=bM
O=aH
Q:bN= *_i32(a,uint32(w+az))
if bN<=O{goto R
}
aK= *_i32(a,uint32(b+w))
if aK!=0{goto S
}
T:bO= *_i32(a,uint32(ax+w))
bP= *_i32(a,uint32(w+ay))
L=L+bO
N=N+bP
O=O+1
goto Q
C: *_i32(a,uint32(s+e<<2))=0
goto a
F:bh= *_i32(a,uint32(l0)+uint32(_consts[102]))
if bh!=0{goto a
}
goto e
E:bg= *_i32(a,uint32(l0)+uint32(_consts[103]))
if bg==0{goto e
}
goto a
D:bf= *_i32(a,uint32(l0)+uint32(_consts[104]))
if bf==0{goto e
}
goto a
U: *_i32(a,uint32(s+e<<2))=d
cL= *_i32(a,uint32(d))
*_i32(a,uint32(d))=cL+1
goto a
G:bp= *_i32(a,uint32(d)+1252)
bq= *_i32(a,uint32(l0)+uint32(_consts[105]))
if bp==bq{goto U
}
goto H
f:aN=s+e<<2
n= *_i32(a,uint32(aN))
if n==0{goto V
}
Q= *_i32(a,uint32(l0)+uint32(_consts[105]))
aS= *_i32(a,uint32(n)+1244)
aT= *_i32(a,uint32(l0)+uint32(_consts[99]))
if aS!=aT{goto W
}
b4= *_i32(a,uint32(n)+1252)
if b4==Q{goto a
}
c=n
R=aS
S=Q
n:T=c+1228
U= *_i32(a,uint32(l0)+uint32(_consts[84]))
b5= *_i32(a,uint32(U)+96)
b6= *_i32(a,uint32(U)+100)
b7=int32(*_u8(a,uint32(U)+76))
b8= *_i32(a,uint32(l0)+uint32(_consts[100]))
q=0
b9=Fn26183(m,T,R,S,b5,b6,b7,288,b8,q,q,q,q,q)
a=m.M
ca=m.ExcPending
if ca!=0{goto b
}
if b9!=0{goto X
}
Y:V= *_i32(a,uint32(d)+1244)
W= *_i32(a,uint32(d)+1252)
z= *_i32(a,uint32(c)+1244)
A= *_i32(a,uint32(c)+1252)
j=0
if z<<2<V{f=j
goto c
}
if A<<2<W{f=j
goto c
}
aU=V<<4
if aU<z{f=j
goto c
}
aV=W<<4
if aV<A{f=j
goto c
}
ce=base.I32_rem_s(z<<4,V)
if ce!=0{f=j
goto c
}
cf=base.I32_rem_s(aU,z)
if cf!=0{f=j
goto c
}
cg=base.I32_rem_s(A<<4,W)
if cg!=0{f=j
goto c
}
ch=base.I32_rem_s(aV,A)
f=base.B2i32(ch==0)
c:aW=f&base.B2i32(E!=0)
if E!=0{Z=aW
goto o
}
if f&1==0{Z=aW
goto o
}
X= *_i32(a,uint32(d)+1248)
Y= *_i32(a,uint32(d)+1256)
B= *_i32(a,uint32(c)+1248)
C= *_i32(a,uint32(c)+1256)
k=0
if B<<2<X{g=k
goto d
}
if C<<2<Y{g=k
goto d
}
aX=X<<4
if aX<B{g=k
goto d
}
aY=Y<<4
if aY<C{g=k
goto d
}
ci=base.I32_rem_s(B<<4,X)
if ci!=0{g=k
goto d
}
cj=base.I32_rem_s(aX,B)
if cj!=0{g=k
goto d
}
ck=base.I32_rem_s(C<<4,Y)
if ck!=0{g=k
goto d
}
cl=base.I32_rem_s(aY,C)
g=base.B2i32(cl==0)
d:Z=g
o:cm= *_i32(a,uint32(l0)+uint32(_consts[84]))
aZ= *_i32(a,uint32(cm)+72)
if l3==0{goto j
}
if Z==0{goto j
}
if aZ!=8{goto j
}
Fn26163(m,b,T,l1,l2,l)
a=m.M
p: *_i32(a,uint32(aN))=c
aa= *_i32(a,uint32(c)+76)
if aa==0{goto q
}
cq= *_i32(a,uint32(c)+256)
cr= *_i32(a,uint32(l0)+uint32(_consts[106]))
if cq!=cr{goto q
}
cs= *_i32(a,uint32(c)+260)
ct= *_i32(a,uint32(l0)+uint32(_consts[107]))
if cs==ct{goto r
}
q:if aa!=0{goto Z
}
aa:a0= *_i32(a,uint32(l0)+uint32(_consts[106]))
*_i32(a,uint32(c)+256)=a0
a1= *_i32(a,uint32(l0)+uint32(_consts[107]))
*_i32(a,uint32(c)+260)=a1
D=1
ab=(a1+D)>>(uint(D)%32)*((a0+D)>>(uint(D)%32))
a2=8
if ab!=0{goto ab
}
ac:ac=ab*a2
ad=Fn26112(m,ac)
a=m.M
if ad==0{goto s
}
if ac!=0{goto ad
}
ae:ae=ad
af: *_i32(a,uint32(c)+76)=ae
if ae==0{goto ag
}
ah:a3= *_i32(a,uint32(c)+80)
if a3!=0{goto ai
}
aj:cz= *_i32(a,uint32(l0)+uint32(_consts[107]))
cA= *_i32(a,uint32(l0)+uint32(_consts[106]))
af=cz*cA
a4=1
if af!=0{goto ak
}
al:ag=af*a4
ah=Fn26112(m,ag)
a=m.M
if ah==0{goto t
}
if ag!=0{goto am
}
an:ai=ah
ao: *_i32(a,uint32(c)+80)=ai
if ai!=0{goto r
}
cC= *_i32(a,uint32(l0)+uint32(_consts[108]))
Fn26098(m,cC,2,8695073,0)
a=m.M
cD=m.ExcPending
if cD!=0{goto b
}
r:cE= *_i32(a,uint32(l0)+uint32(_consts[106]))
a5=1
cF= *_i32(a,uint32(l0)+uint32(_consts[109]))
r=(cE>>(uint(a5)%32)+16)*(cF>>(uint(a5)%32))
aj= *_i32(a,uint32(l0)+uint32(_consts[110]))
if aj!=0{goto ap
}
aq:if aj!=0{goto ar
}
as:a6=8
if r!=0{goto at
}
au:ak=r*a6
al=Fn26112(m,ak)
a=m.M
if al==0{goto u
}
if ak!=0{goto av
}
aw:am=al
ax: *_i32(a,uint32(l0)+uint32(_consts[110]))=am
if am==0{goto ay
}
az: *_i32(a,uint32(l0)+uint32(_consts[111]))=r
aA:cR= *_i64(a,uint32(l0)+uint32(_consts[99]))
*_i64(a,uint32(c)+264)=cR
goto a
I:br= *_i32(a,uint32(d)+1252)
bs= *_i32(a,uint32(l0)+uint32(_consts[105]))
if br<=bs{goto f
}
goto J
g:m.G0=h+160
if x==0{goto f
}
bS= *_i32(a,uint32(l0)+uint32(_consts[108]))
Fn26098(m,bS,2,8670781,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto b
}
goto f
K:x= -2
goto g
L:x=0
goto g
b:return
aB:if b==0{goto aC
}
bQ= *_i32(a,uint32(b)+80)
if bQ!=0{goto aD
}
aE:aL= *_i32(a,uint32(b)+68)
if aL!=0{goto aF
}
aG:aM= *_i32(a,uint32(b)+72)
if aM!=0{goto aH
}
aI:Fn26182(m,b)
a=m.M
base.MemoryFill(m,b,int32(0),int32(148))
aC:base.MemoryCopy(m,b,h+12,int32(148))
x=G
goto g
M:H=l
goto N
m:Fn26132(m,h+12,l)
a=m.M
goto aB
O:o=u
aJ:if o==H{goto m
}
aC=0
aD=2
v=base.B2i32(o!=aC)<<(uint(aD)%32)
aE=o<<(uint(aD)%32)
bF= *_i32(a,uint32(aA+aE))
bG= *_i32(a,uint32(aE+aB))
I=bF
J=bG
K=aC
aK:bH= *_i32(a,uint32(v+az))
if bH<=K{goto aL
}
bI= *_i32(a,uint32(b+v))
aF=bI<<1
if aF!=0{goto aM
}
aN:bJ= *_i32(a,uint32(ax+v))
bK= *_i32(a,uint32(v+ay))
I=I+bJ
J=J+bK
K=K+1
goto aK
aL:o=o+1
goto aJ
aM:aG=1
base.MemoryCopy(m,I<<(uint(aG)%32),J<<(uint(aG)%32),aF)
goto aN
R:p=p+1
goto P
S:base.MemoryCopy(m,L,N,aK)
goto T
aD:bR= *_i32(a,uint32(b)+76)
Fn26114(m,bR)
a=m.M
goto aE
aF:Fn26177(m,aL)
a=m.M
goto aG
aH:Fn26180(m,aM)
a=m.M
goto aI
V:aO= *_i32(a,uint32(l0)+uint32(_consts[90]))
bU=int32(*_u8(a,uint32(aO)+16))
bV= *_i32(a,uint32(aO)+12)
aP=0
y=aP
P=aP
aO:if y==bU*22668{goto aP
}
i=y+bV
bW= *_i32(a,uint32(i))
if bW!=0{goto aQ
}
aQ=i+1280
bX= *_i32(a,uint32(aQ))
if bX!=0{goto aR
}
aS: *_i32(a,uint32(i))=1
aR=P
aT:b1= *_i32(a,uint32(ba)+12)
b2= *_i32(a,uint32(l0)+uint32(_consts[105]))
b3= *_i32(a,uint32(l0)+uint32(_consts[99]))
c=b1+aR*22668
R=b3
S=b2
goto n
aP:bZ= *_i32(a,uint32(l0)+uint32(_consts[108]))
Fn26098(m,bZ,2,8670813,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto b
}
aR= -1
goto aT
aQ:y=y+22668
P=P+1
goto aO
aR: *_i32(a,uint32(aQ))=0
bY= *_i32(a,uint32(i+1284))
*_i32(a,uint32(i+1268))=bY
cQ= *_i64(a,uint32(i+1288))
*_i64(a,uint32(i+1272))=cQ
goto aS
W:c=n
R=aT
S=Q
goto n
X:if n==0{goto aU
}
aV:cc= *_i32(a,uint32(l0)+uint32(_consts[108]))
Fn26098(m,cc,2,8670781,0)
a=m.M
cd=m.ExcPending
if cd!=0{goto b
}
goto Y
aU:cb= *_i32(a,uint32(c))
*_i32(a,uint32(c))=cb-1
goto aV
j:cn=Fn26164(m,b,T,aZ,l)
a=m.M
if cn!=0{goto p
}
co= *_i32(a,uint32(l0)+uint32(_consts[108]))
Fn26098(m,co,2,8869523,0)
a=m.M
cp=m.ExcPending
if cp!=0{goto b
}
goto p
Z:cu= *_i32(a,uint32(aa-4))
Fn38023(m,cu)
a=m.M
goto aa
s:ae=0
goto af
ab:cv=base.I32_div_u_s(int32(2147418101),ab)
if uint32(cv)<uint32(a2){goto s
}
goto ac
ad:base.MemoryFill(m,ad,int32(0),ac)
goto ae
ag:cw= *_i32(a,uint32(l0)+uint32(_consts[108]))
Fn26098(m,cw,2,8529575,0)
a=m.M
cx=m.ExcPending
if cx!=0{goto b
}
goto ah
ai:cy= *_i32(a,uint32(a3-4))
Fn38023(m,cy)
a=m.M
goto aj
t:ai=0
goto ao
ak:cB=base.I32_div_u_s(int32(2147418101),af)
if uint32(cB)<uint32(a4){goto t
}
goto al
am:base.MemoryFill(m,ah,int32(0),ag)
goto an
ap:cG= *_i32(a,uint32(l0)+uint32(_consts[111]))
if r<=cG{goto aA
}
goto aq
ar:cH= *_i32(a,uint32(aj-4))
Fn38023(m,cH)
a=m.M
goto as
u:am=0
goto ax
at:cI=base.I32_div_u_s(int32(2147418101),r)
if uint32(cI)<uint32(a6){goto u
}
goto au
av:base.MemoryFill(m,al,int32(0),ak)
goto aw
ay:cJ= *_i32(a,uint32(l0)+uint32(_consts[108]))
Fn26098(m,cJ,2,8529544,0)
a=m.M
cK=m.ExcPending
if cK!=0{goto b
}
goto az
A:an=0
goto k
B:an=1
goto k
}
func Fn29348(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var Y,Z,bh,bi,aa,bj,bk,ab,ac,bl,ad,ae,af,bm,bn,ag int32
var bo,bp,d,e,bq,ah,ai,aj,ak,b,c,k,l,n,y,z int32
var o,br,al,am,an,A,ao,ap,aq,B,bs,bt,bu,p,q,ar int32
var C,as,f,r,D,E,bv,at,F,bw,bx,by,bz,bA,G,au int32
var av,aw,ax,ay,az,aA,aB,H,aC,aD,aE,aF,aG,I,aH,aI int32
var aJ,aK,aL,J,aM,aN,aO,aP,aQ,aR,s,t,aS,bB,aT,aU int32
var aV,bC,aW,aX,u,K,L,v,N,O,aY,g,P,w,aZ,Q int32
var bD,bE,bF,a0,a1,bG,bH,a2,bI,bJ,bK,R,a3,bL,a4,bM int32
var a5,bN,bO,bP,bQ,bR,bS,a6,a7,bT,a8,h,a9,S,ba,bb int32
var x,i,T,U,V,W,X,bU,bV,bc,j,bd,be,bf,bg int32
var bW,bX,bY int64
Y= *_i32(a,uint32(l0)+uint32(_consts[109]))
*_i32(a,uint32(l2)+uint32(_consts[112]))=Y
Z=l3*Y+l4
bh= *_i32(a,uint32(l0)+uint32(_consts[113]))
*_i32(a,uint32(l2)+uint32(_consts[114]))=Z+bh
bi= *_i32(a,uint32(l0)+uint32(_consts[115]))
aa=bi+Z<<2
*_i32(a,uint32(l2)+uint32(_consts[116]))=aa
bj= *_i32(a,uint32(l0)+uint32(_consts[117]))
bk=int32(*_u8(a,uint32(l0)+uint32(_consts[118])))
ab=int32(*_u8(a,uint32(bk)+uint32(_consts[119])))
ac=base.I32_div_s(l3,ab)
bl= *_i32(a,uint32(l0)+uint32(_consts[120]))
ad=160
ae=base.I32_div_s(l4,ab)
af=bj+ac*bl*ad+ae*ad
*_i32(a,uint32(aa))=af
bm= *_i32(a,uint32(l0)+uint32(_consts[121]))
bn= *_i32(a,uint32(l0)+uint32(_consts[122]))
ag=84
*_i32(a,uint32(l2)+uint32(_consts[123]))=bm+bn*ac*ag+ae*ag
bo= *_i32(a,uint32(l0)+uint32(_consts[84]))
bp=int32(*_u8(a,uint32(bo)+77))
if bp!=0{goto h
}
d=3
i:e=1
bq=int32(*_u8(a,uint32(af)))
ah=e<<(uint(bq)%32)
ai=l4-e
aj=l3-e
ak=l3&e
b=int32(*_u8(a,uint32(l5)+uint32(_consts[124])))
c=int32(*_u8(a,uint32(l5)+uint32(_consts[119])))
k=l4
l=0
n=l3
y=4332
z=4344
j:if base.B2i32(l==d*1336)==0{goto k
}
bs= *_i32(a,uint32(l0)+uint32(_consts[125]))
bt= *_i32(a,uint32(l1)+16)
bu= *_i32(a,uint32(bs+bt<<2))
*_i32(a,uint32(l2)+uint32(_consts[126]))=l2+l3&31+4484
*_i32(a,uint32(l2)+uint32(_consts[127]))=l4+bu
p=0
q= *_i32(a,uint32(l0)+uint32(_consts[128]))
ar=3
if ar<=d{goto l
}
C=d
m:if C<p{goto n
}
as=C
o:f=l2+248
r=p
D=q+1268
p:if r==as{goto q
}
E=4
bv= *_i32(a,uint32(D))
at=0
F=base.B2i32(at<r)<<2
bw= *_i32(a,uint32(q+1244+F))
bx= *_i32(a,uint32(F+(q+1252)))
by= *_i32(a,uint32(F+(q+1260)))
bz= *_i32(a,uint32(f-E))
bA= *_i32(a,uint32(f))
Fn26793(m,f+E,l5,bv,bw,bx,by,l3,l4,at,bz,bA)
a=m.M
f=f+1336
r=r+1
D=D+E
goto p
h:d=1
goto i
k:o=l2+l
br= *_i32(a,uint32(l2+y))
if ah&65539!=0{goto r
}
al=k
s:am= *_i32(a,uint32(o+244))
if am!=0{goto t
}
an=k
u:if l4&e!=0{goto v
}
A=k
w: *_i32(a,uint32(o+312))=br+A>>(uint(am)%32)
if ah&131077!=0{goto x
}
ao=n
y:ap= *_i32(a,uint32(o+248))
if ap!=0{goto z
}
aq=n
A:if ak!=0{goto B
}
B=n
C: *_i32(a,uint32(o+316))=l2+(z+int32(uint32(B&31)>>(uint(ap)%32)))
k=A
l=l+1336
n=B
y=y+4
z=z+32
goto j
r:al=ai
goto s
t:an=al
goto u
v:A=an
goto w
x:ao=aj
goto y
z:aq=ao
goto A
B:B=aq
goto C
q:G= *_i32(a,uint32(l0)+uint32(_consts[129]))
au=2
av=8-(G+l3<<(uint(au)%32))
aw=l3+b
ax=aw<<(uint(au)%32)
ay= -8-ax
if ay<av{goto D
}
az=ay
E: *_i32(a,uint32(l2)+uint32(_consts[130]))=az
aA=2
aB=8-(G+l4<<(uint(aA)%32))
H=l4+c
aC=H<<(uint(aA)%32)
aD= -8-aC
if aD<aB{goto F
}
aE=aD
G: *_i32(a,uint32(l2)+uint32(_consts[131]))=aE
aF=8
aG=G-aF
I= *_i32(a,uint32(l0)+uint32(_consts[106]))
aH=I-l3
aI=2
aJ=aG+(aH-b)<<(uint(aI)%32)
aK=aH<<(uint(aI)%32)+aF
if aJ<aK{goto H
}
aL=aK
I: *_i32(a,uint32(l2)+uint32(_consts[132]))=aL
J= *_i32(a,uint32(l0)+uint32(_consts[107]))
aM=J-l4
aN=2
aO=(aM-c)<<(uint(aN)%32)+aG
aP=aM<<(uint(aN)%32)+8
if aO<aP{goto J
}
aQ=aP
K: *_i32(a,uint32(l2)+uint32(_consts[133]))=aQ
aR=2
s=p
L:if base.B2i32(s==d*1336)==0{goto M
}
*_i32(a,uint32(l2)+228)=l4
*_i32(a,uint32(l2)+224)=l3
u=5
*_i32(a,uint32(l2)+uint32(_consts[134]))=(I-aw)<<(uint(u)%32)
K=0
*_i32(a,uint32(l2)+uint32(_consts[135]))=K-l3<<(uint(u)%32)
*_i32(a,uint32(l2)+uint32(_consts[136]))=(J-H)<<(uint(u)%32)
*_i32(a,uint32(l2)+uint32(_consts[137]))=K-l4<<(uint(u)%32)
L= *_i32(a,uint32(l1))
v=base.B2i32(L<l3)
*_u8(a,uint32(l2)+uint32(_consts[138]))=uint8(v)
*_u8(a,uint32(l2)+uint32(_consts[139]))=uint8(v)
N= *_i32(a,uint32(l1)+8)
O=base.B2i32(N<l4)
*_u8(a,uint32(l2)+uint32(_consts[140]))=uint8(O)
if int32(base.Ui32(int32(4128764))>>(uint(l5)%32))&1!=0{goto N
}
aY=base.B2i32(N<ai)
O:g= *_i32(a,uint32(l2)+1580)
if g!=0{goto P
}
P=O
Q: *_u8(a,uint32(l2)+uint32(_consts[141]))=uint8(P)
w= *_i32(a,uint32(l2)+1584)
if w==0{Q=v
goto a
}
if int32(base.Ui32(int32(131077))>>(uint(l5)%32))&1==0{Q=v
goto a
}
aZ=base.B2i32(L<aj)
*_u8(a,uint32(l2)+uint32(_consts[139]))=uint8(aZ)
Q=aZ
a:if L<l3{goto R
}
a0=K
S: *_i32(a,uint32(l2)+uint32(_consts[142]))=a0
a1=0
if N<l4{goto T
}
a2=a1
U: *_i32(a,uint32(l2)+uint32(_consts[143]))=a2
if ak!=0{goto b
}
if b&1==0{goto b
}
if w!=0{goto V
}
b:if c&1==0{goto c
}
if l4&1!=0{goto c
}
bI=base.B2i32(g==0)
*_u8(a,uint32(l2)+236)=uint8(bI)
if g==0{goto d
}
e:bO=0
*_u8(a,uint32(l2)+uint32(_consts[146]))=uint8(bO)
*_u8(a,uint32(l2)+uint32(_consts[147]))=uint8(c)
*_u8(a,uint32(l2)+uint32(_consts[148]))=uint8(b)
if uint32(b)<=uint32(c){goto f
}
if(b-1)&H!=0{goto f
}
bP=1
*_u8(a,uint32(l2)+uint32(_consts[146]))=uint8(bP)
f:bQ=0
*_u8(a,uint32(l2)+uint32(_consts[149]))=uint8(bQ)
if uint32(c)<=uint32(b){goto g
}
if(c-1)&l3!=0{goto g
}
bR=1
*_u8(a,uint32(l2)+uint32(_consts[149]))=uint8(bR)
g:bS= *_i32(a,uint32(l0)+uint32(_consts[99]))
a6=int32(*_u8(a,uint32(l0)+uint32(_consts[150])))
if a6!=0{goto W
}
a7=J<<2
X: *_i32(a,uint32(l2)+uint32(_consts[151]))=a7-aC
bT= *_i32(a,uint32(l0)+uint32(_consts[105]))
if a6!=0{goto Y
}
a8=I<<2
Z: *_i32(a,uint32(l2)+uint32(_consts[152]))=a8-ax
h= *_i32(a,uint32(l0)+uint32(_consts[153]))
a9=0
*_i32(a,uint32(l2)+uint32(_consts[154]))=h
if a9<d{goto aa
}
S=a9
ab:if 3<=S{goto ac
}
ba=S
ad:bb=int32(1)<<(uint(l5)%32)
x=0
i=x
T=x
U=h+40
ae:if i!=ba*72{goto af
}
bW= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l2)+uint32(_consts[155]))=bW
bX= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l2)+uint32(_consts[156]))=bX
bY= *_i64(a,uint32(l1))
*_i64(a,uint32(l2)+uint32(_consts[157]))=bY
return
l:C=ar
goto m
n:as=p
goto o
D:az=av
goto E
F:aE=aB
goto G
H:aL=aJ
goto I
J:aQ=aO
goto K
M:t=l2+s
aS=4
bB= *_i32(a,uint32(t+248))
aT=int32(uint32(b<<(uint(aR)%32))>>(uint(bB)%32))&255
if uint32(aT)<=uint32(aS){goto ag
}
aU=aT
ah: *_u8(a,uint32(t+357))=uint8(aU)
aV=4
bC= *_i32(a,uint32(t+244))
aW=int32(uint32(c<<(uint(aR)%32))>>(uint(bC)%32))&255
if uint32(aW)<=uint32(aV){goto ai
}
aX=aW
aj: *_u8(a,uint32(t+356))=uint8(aX)
s=s+1336
goto L
ag:aU=aS
goto ah
ai:aX=aV
goto aj
N:aY=O
goto O
P:P=aY
goto Q
R:bD= *_i32(a,uint32(l2)+uint32(_consts[116]))
bE= *_i32(a,uint32(l2)+232)
bF= *_i32(a,uint32(bD-bE<<2))
a0=bF
goto S
T:bG= *_i32(a,uint32(l2)+uint32(_consts[116]))
bH= *_i32(a,uint32(bG-4))
a2=bH
goto U
V:bN=0
*_u8(a,uint32(l2)+236)=uint8(bN)
goto e
d:bK= *_i32(a,uint32(l2)+uint32(_consts[116]))
R= *_i32(a,uint32(l2)+232)
a3=bK-(R*(l3&w)+l4&g)<<2
if Q!=0{goto ak
}
a4=a1
al: *_i32(a,uint32(l2)+uint32(_consts[144]))=a4
if P!=0{goto am
}
a5=0
an: *_i32(a,uint32(l2)+uint32(_consts[145]))=a5
goto e
c:bJ=1
*_u8(a,uint32(l2)+236)=uint8(bJ)
goto d
ak:bL= *_i32(a,uint32(a3+(g-R)<<2))
a4=bL
goto al
am:bM= *_i32(a,uint32(a3+R*w<<2-4))
a5=bM
goto an
W:a7=bS
goto X
Y:a8=bT
goto Z
aa:S=d
goto ab
ac:ba=3
goto ad
af:V=0
W=2
X=base.B2i32(i!=V)<<(uint(W)%32)
bU= *_i32(a,uint32(h+16+X))
bV= *_i32(a,uint32(X+(h+24)))
bc= *_i32(a,uint32(U))
j=l2+i
bd= *_i32(a,uint32(X+(h+32)))
*_i32(a,uint32(j+40))=bd
*_i32(a,uint32(j+36))=bV
*_i32(a,uint32(j+32))=bU
*_i32(a,uint32(j+28))=bc
be=l2+T
bf= *_i32(a,uint32(be+248))
bg= *_i32(a,uint32(be+244))
*_i32(a,uint32(j+24))=bc+bd*((l3-base.B2i32(bf!=V)&l3&base.B2i32(bb&131077!=x))<<(uint(W)%32)>>(uint(bf)%32))+(l4-base.B2i32(bg!=V)&l4&base.B2i32(bb&65539!=x))<<(uint(W)%32)>>(uint(bg)%32)
i=i+72
T=T+1336
U=U+4
goto ae
}
func Fn30050(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var bb,b,am,an,c,bc,ao,ap,w,bd,aq,I,J,ar,as,at int32
var K,f,L,d,N,g,O,x,P,h,Q,E,R,y,S,z int32
var T,au,be,t,U,av,bf,aw,bg,ax,i,V,bh,ay,W,az int32
var aA,bi,aB,aC,aD,aE,u,aF,aG,aH,aI,aJ,bj,bk,bl,bm int32
var aK,bn,aL,bo,n,o,p,aM,q,X,bp,aN,aO,aP,aQ,bq int32
var br,bs,bt,aR,bu,aS,bv,A,B,C,aT,v,Y,aU,aV,aW int32
var aX,Z,aa,F,aY,aZ,ab,ac,bw,ad,bx,a0,a1,by,bz,a2 int32
var bA,ae int32
var j,bB,G,bC,a3,af,r,ag,a4,bD,ah,ai,a5,s,bE,a6 int64
var a7,D,e,bF,aj,bG,ak,a8,al,bH,a9,ba,H,k,l int64
bb=m.G0
b=bb-192
m.G0=b
if l4!=0{goto d
}
am=0
e:an=l0+l4*264+3420
c=base.B2i32(l4==0)
bc=int32(*_u8(a,uint32(c)+uint32(_consts[158])))
ao=int32(*_u8(a,uint32(an+bc*33+l3*11)))
ap=int32(*_u16(a,uint32(l5)+2))
w=15
f:bd=int32(*_u8(a,uint32(w)+uint32(_consts[159])))
aq=int32(*_i16(a,uint32(l1+bd<<1)))
if uint32(int32(uint32(ap*ap)>>2))<uint32(aq*aq){I=w
goto g
}
if uint32(c)<uint32(w){w=w-1
goto f
}
I=am
g:J= *_i32(a,uint32(l0+l4*192+21756+c*12+l3<<2))
j=base.I64_extend_i32_s(l6)
if l3!=0{goto h
}
*_i32(a,uint32(b)+8)=J
bB=int64(*_u16(a,uint32((ao^255)<<1)+uint32(_consts[160])))
G=bB*j
i: *_i64(a,uint32(b))=G
bC=int64(*_u16(a,uint32(ao<<1)+uint32(_consts[160])))
*_i32(a,uint32(b)+24)=J
*_i64(a,uint32(b)+16)=G
ar=I+base.B2i32(I<15)
if ar<c{goto j
}
at=192
K= -1
L=c
N=b
O=b- -64|c<<3
P=K
Q=b+32
R=l4*at|c*12+l0+21768
af=G
ag=j*bC
S=K
T=K
f=L
d=N
g=O
x=P
h=Q
E=R
a3=af
r=ag
y=S
z=T
k:au=2
be=int32(*_u8(a,uint32(f)+uint32(_consts[159])))
t=be<<1
U=int32(*_i16(a,uint32(l1+t)))
av=U>>31
bf=int32(*_u16(a,uint32(t+(l5+at))))
aw=U^av-av+bf
bg=int32(*_u16(a,uint32(t+(l5+32))))
ax=aw*bg
i=int32(uint32(ax)>>17)
if uint32(au)<=uint32(i){goto l
}
V=i
m:bh= *_i32(a,uint32(E+V<<2))
*_i32(a,uint32(h)+8)=bh
ay=2047
W=int32(uint32(ax+65536)>>17)
if uint32(ay)<=uint32(W){goto n
}
az=W
o:aA=aw<<1
bi=int32(*_u8(a,uint32(f)+uint32(_consts[161])))
aB=an+bi*33
aC=int32(uint32(U&32768)>>15)
aD=int32(*_u16(a,uint32(t+l5)))
aE=2047
if uint32(aE)<=uint32(i){goto p
}
u=i
q:if uint32(W)<uint32(u){goto r
}
*_u16(a,uint32(g+2))=uint16(u)
aF=1
*_u8(a,uint32(g+aF))=uint8(aC)
bD= *_i64(a,uint32(d)+16)
aG=int32(*_u16(a,uint32(u<<(uint(aF)%32))+uint32(_consts[162])))
aH=67
if uint32(aH)<=uint32(i){goto s
}
aI=i
t:aJ=aI<<1
bj= *_i32(a,uint32(d)+24)
bk=int32(*_u16(a,uint32(aJ+bj)))
ah=bD+base.I64_extend_i32_u(aG+bk)*j
bl= *_i32(a,uint32(d)+8)
bm=int32(*_u16(a,uint32(bl+aJ)))
ai=base.I64_extend_i32_u(bm+aG)*j+a3
aK=base.B2i32(ah<ai)
*_u8(a,uint32(g))=uint8(aK)
bn=int32(*_u16(a,uint32(t)+uint32(_consts[163])))
aL=u*aD
if ah<ai{goto u
}
a5=ai
v:s=base.I64_extend_i32_s(bn*((aL-aA)*aL))<<8+a5
*_i64(a,uint32(h))=s
if i==0{n=x
D=s
e=r
o=y
p=z
goto a
}
if r<=s{n=x
D=s
e=r
o=y
p=z
goto a
}
if uint32(f)<=14{goto w
}
a6=0
x:a7=a6+s
if r<=a7{n=x
D=s
e=r
o=y
p=z
goto a
}
n=f
D=s
e=a7
o=0
p=aK
a:aM=2
q=u+1
if uint32(aM)<=uint32(q){goto y
}
X=q
z:bp= *_i32(a,uint32(E+X<<2))
*_i32(a,uint32(h)+24)=bp
if uint32(i)<uint32(az){goto A
}
*_i64(a,uint32(h)+16)=36028797018963967
A=n
H=e
B=o
C=p
b:aT=f+1
if ar+1!=aT{L=aT
N=h
O=g+8
P=A
Q=d
R=E+12
af=D
ag=H
S=B
T=C
f=L
d=N
g=O
x=P
h=Q
E=R
a3=af
r=ag
y=S
z=T
goto k
}
v=A
Y=B
aU=C
B:if l4==0{goto C
}
l=0
*_i64(a,uint32(l1)+24)=l
*_i64(a,uint32(l1)+16)=l
*_i64(a,uint32(l1)+8)=l
*_i64(a,uint32(l1))=l
*_i64(a,uint32(l2)+24)=l
*_i64(a,uint32(l2)+16)=l
*_i64(a,uint32(l2)+8)=l
*_i64(a,uint32(l2))=l
D:aV=0
if v== -1{ae=aV
goto c
}
aW=b- -64+v<<3
*_u8(a,uint32(aW+Y<<2))=uint8(aU)
if v<c{ae=aV
goto c
}
aX=0
Z=aW
aa=l2+v<<1
F=v
aY=Y
E:aZ=2
ab=Z+aY<<(uint(aZ)%32)
ac=int32(*_i16(a,uint32(ab+aZ)))
bw=int32(*_u8(a,uint32(ab+1)))
if bw!=0{goto F
}
ad=ac
G: *_u16(a,uint32(aa))=uint16(ad)
bx=int32(*_u8(a,uint32(F)+uint32(_consts[159])))
a0=1
a1=bx<<(uint(a0)%32)
by=int32(*_u16(a,uint32(l5+a1)))
bz=by*ad
*_u16(a,uint32(l1+a1))=uint16(bz)
a2=aX|ac
bA=int32(*_i8(a,uint32(ab)))
if c<F{aX=a2
Z=Z-8
aa=aa-2
F=F-a0
aY=bA
goto E
}
ae=base.B2i32(a2!=0)
c:m.G0=b+192
return ae
d:am= -1
goto e
h: *_i32(a,uint32(b)+8)=J
G=0
goto i
j:as= -1
v=as
Y=as
aU=255
goto B
l:V=au
goto m
n:az=ay
goto o
p:u=aE
goto q
r:a4=36028797018963967
*_i64(a,uint32(h))=a4
n=x
D=a4
e=r
o=y
p=z
goto a
s:aI=aH
goto t
u:a5=ah
goto v
w:bo=int32(*_u8(a,uint32(aB+V*11)))
bE=int64(*_u16(a,uint32(bo<<1)+uint32(_consts[160])))
a6=bE*j
goto x
y:X=aM
goto z
A: *_u16(a,uint32(g+6))=uint16(q)
*_u8(a,uint32(g+5))=uint8(aC)
bF= *_i64(a,uint32(d)+16)
aN=int32(*_u16(a,uint32(q<<1)+uint32(_consts[162])))
aO=67
if uint32(aO)<=uint32(q){goto H
}
aP=q
I:aQ=aP<<1
bq= *_i32(a,uint32(d)+24)
br=int32(*_u16(a,uint32(aQ+bq)))
aj=bF+base.I64_extend_i32_u(aN+br)*j
bG= *_i64(a,uint32(d))
bs= *_i32(a,uint32(d)+8)
bt=int32(*_u16(a,uint32(bs+aQ)))
ak=bG+base.I64_extend_i32_u(bt+aN)*j
aR=base.B2i32(aj<ak)
*_u8(a,uint32(g+4))=uint8(aR)
bu=int32(*_u16(a,uint32(t)+uint32(_consts[163])))
aS=q*aD
if aj<ak{goto J
}
a8=ak
K:al=base.I64_extend_i32_s(bu*((aS-aA)*aS))<<8+a8
*_i64(a,uint32(h)+16)=al
if e<=al{A=n
H=e
B=o
C=p
goto b
}
if uint32(f)<=14{goto L
}
a9=0
M:ba=a9+al
if e<=ba{A=n
H=e
B=o
C=p
goto b
}
A=f
H=ba
B=1
C=aR
goto b
H:aP=aO
goto I
J:a8=aj
goto K
L:bv=int32(*_u8(a,uint32(aB+X*11)))
bH=int64(*_u16(a,uint32(bv<<1)+uint32(_consts[160])))
a9=bH*j
goto M
C:k=0
*_i64(a,uint32(l1)+24)=k
*_i64(a,uint32(l1)+18)=k
*_i64(a,uint32(l1)+10)=k
*_i64(a,uint32(l1)+2)=k
*_i64(a,uint32(l2)+24)=k
*_i64(a,uint32(l2)+18)=k
*_i64(a,uint32(l2)+10)=k
*_i64(a,uint32(l2)+2)=k
goto D
F:ad=0-ac
goto G
}
func Fn30295(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var az,bx,by,bz,b,aA,j,k,bA,bB,bC,H,I,l,aB,aC int32
var bD,aD,J,bE,bF,bG,bH,bI,K,n,aE,bJ,aF,aG,L,bK int32
var bL,bM,bN,bO,o,p,aH,aI,N,aJ,bP,aK,O,bQ,bR,bS int32
var bT,bU,aL,P,bV,aM,Q,bW,bX,bY,bZ,b0,q,r,s,aN int32
var R,S,aO,aP,c,aQ,d,b1,b2,b3,b4,b5,b6,b7,b8,b9 int32
var ca,T,U,h,V,cb,cc,cd,ce,cf,W,X,e,cg,Y,Z int32
var aa,aR,aS,aT,ch,aU,aV,ab,aW,ac,ad,aX,aY,aZ,a0,f int32
var ci,ae,a1,cj,ck,a2,t,a3,af,u,a4,ag,cl,a5,ah,cm int32
var cn,co,cp,cq,ai,v,a6,cr,a7,a8,aj,cs,ct,cu,cv,cw int32
var w,x,a9,ba,bb,y,ak,z,al,bc,A,bd,am,B,be,an int32
var cx,bf,ao,cy,cz,cA,cB,cC,ap,C,bg,cD,bh,bi,aq,cE int32
var cF,cG,cH,cI,D,E,bj,bk,bl,bm,bn,bo,bp,ar,as,bq int32
var cJ,at,au,br,bs,bt,cK,bu,bv,i,g,cL int32
var F,bw,G,av,aw,ax,ay int64
az=0
bx=m.G0
by=m.G4
if bx-by<65536{goto j
}
bz=m.G0
m.G0=bz-32
b= *_i32(a,uint32(l0)+364)
F= *_i64(a,uint32(b)+20)
aA= *_i32(a,uint32(l0)+24)
j= *_i32(a,uint32(aA)+4)
k= *_i32(a,uint32(aA))
bA= *_i32(a,uint32(l0)+200)
if bA==0{q=k
r=j
G=F
goto d
}
bB= *_i32(a,uint32(b)+28)
if bB!=0{q=k
r=j
G=F
goto d
}
bC= *_i32(a,uint32(b)+32)
H=base.I32_wrap_i64(int64(uint64(F)>>32))
if 0<H{goto k
}
N=k
aJ=j
l:bP=255
*_u8(a,uint32(N))=uint8(bP)
aK=aJ-1
if aK!=0{goto m
}
O= *_i32(a,uint32(l0)+24)
bQ= *_i32(a,uint32(O)+12)
bR=m.T0[bQ].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR==0{goto n
}
bT= *_i32(a,uint32(O)+4)
bU= *_i32(a,uint32(O))
aL=bT
P=bU
o:bV=bC-48
*_u8(a,uint32(P))=uint8(bV)
bw=0
aM=aL-1
if aM!=0{goto p
}
Q= *_i32(a,uint32(l0)+24)
bW= *_i32(a,uint32(Q)+12)
bX=m.T0[bW].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX==0{goto q
}
bZ= *_i32(a,uint32(Q)+4)
b0= *_i32(a,uint32(Q))
q=b0
r=bZ
G=bw
d:s= *_i32(a,uint32(b)+188)
if s<=0{goto e
}
if s!=1{goto r
}
U=az
s:h=2
V=b+192+U*12
cb= *_i32(a,uint32(V))
cc= *_i32(a,uint32(l1+cb<<(uint(h)%32)))
cd= *_i32(a,uint32(V)+4)
ce= *_i32(a,uint32(cc+l2<<(uint(h)%32)+cd<<(uint(h)%32)))
cf= *_i32(a,uint32(V)+8)
*_i32(a,uint32(b+148+U<<(uint(h)%32)))=ce+cf*l3<<(uint(h)%32)
e:if l4==0{goto t
}
W=q
X=r
av=G
e=0
u:cg= *_i32(a,uint32(l0)+272)
if 0<cg{goto v
}
at=W
au=X
ay=av
w:br= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(br)+4)=au
*_i32(a,uint32(br))=at
*_i64(a,uint32(b)+20)=ay
bs= *_i32(a,uint32(l0)+200)
if bs!=0{goto x
}
y:bv=e+1
if bv!=l4{W=at
X=au
av=ay
e=bv
goto u
}
i=l4
c:g=i
b:cL=m.G0
m.G0=cL+32
return g
j:base.Wasm_trap_unreachable()
for{}
k:I=k
l=int32(int64(base.I32_wrap_i64(F))|int64(int32(127)<<(uint(17-H)%32)))
aB=H+15
aC=j
z:bD=int32(uint32(l)>>16)
*_u8(a,uint32(I))=uint8(bD)
aD=aC-1
if aD!=0{goto A
}
J= *_i32(a,uint32(l0)+24)
bE= *_i32(a,uint32(J)+12)
bF=m.T0[bE].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF==0{goto B
}
bH= *_i32(a,uint32(J)+4)
bI= *_i32(a,uint32(J))
K=bH
n=bI
C:aE=16711680
if l&aE!=aE{o=K
p=n
goto f
}
bJ=0
*_u8(a,uint32(n))=uint8(bJ)
aF=1
aG=K-aF
if aG!=0{o=aG
p=n+aF
goto f
}
L= *_i32(a,uint32(l0)+24)
bK= *_i32(a,uint32(L)+12)
bL=m.T0[bK].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL==0{goto D
}
bN= *_i32(a,uint32(L)+4)
bO= *_i32(a,uint32(L))
o=bN
p=bO
f:aH=8
aI=aB-aH
if 15<aI{I=p
l=l<<(uint(aH)%32)
aB=aI
aC=o
goto z
}
N=p
aJ=o
goto l
A:K=aD
n=I+1
goto C
a:return 0
B:g=0
goto b
D:g=0
goto b
m:aL=aK
P=N+1
goto o
n:g=0
goto b
p:q=P+1
r=aM
G=bw
goto d
q:g=0
goto b
r:aN=0
R=aN
S=aN
aO=az
E:aP=R+b
c=2
aQ=l2<<(uint(c)%32)
d=S+b
b1= *_i32(a,uint32(d+192))
b2= *_i32(a,uint32(l1+b1<<(uint(c)%32)))
b3= *_i32(a,uint32(d+196))
b4= *_i32(a,uint32(aQ+b2+b3<<(uint(c)%32)))
b5= *_i32(a,uint32(d+200))
*_i32(a,uint32(aP+148))=b4+b5*l3<<(uint(c)%32)
b6= *_i32(a,uint32(d+204))
b7= *_i32(a,uint32(l1+b6<<(uint(c)%32)))
b8= *_i32(a,uint32(d+208))
b9= *_i32(a,uint32(b7+aQ+b8<<(uint(c)%32)))
ca= *_i32(a,uint32(d+212))
*_i32(a,uint32(aP+152))=b9+ca*l3<<(uint(c)%32)
T=aO+c
if s&2147483646!=T{R=R+8
S=S+24
aO=T
goto E
}
if s&1==0{goto e
}
U=T
goto s
t:g=0
goto b
v:Y=0
Z=W
aa=X
aw=av
F:aR=2
aS=Y<<(uint(aR)%32)
aT= *_i32(a,uint32(b+52+aS))
ch= *_i32(a,uint32(aS+(b+312)))
aU=b+148+ch<<(uint(aR)%32)
aV= *_i32(a,uint32(aU))
*_i32(a,uint32(aU))=aV+4
ab= *_i32(a,uint32(aV))
if ab&32768!=0{goto G
}
ad=ab&32767
if ad!=0{aY=ad
aZ=ad
goto g
}
aX=0
a0=aX
f=aX
H:ci= *_i32(a,uint32(aT+f<<2))
ae=int32(*_i8(a,uint32(aT+f)+1024))
if ae==0{goto I
}
J:a2= -1
t=ae+base.I32_wrap_i64(int64(uint64(aw)>>32))
a3=int32(int64(base.I32_wrap_i64(aw))|int64(ci&int32(int64(a2<<(uint(ae)%32))^int64(a2))<<(uint(24-t)%32)))
if 8<=t{goto K
}
y=Z
ak=a3
z=aa
al=t
L:if f&47!=0{goto M
}
ar=y
as=z
ax=base.I64_extend_i32_u(ak)|base.I64_extend_i32_u(al)<<32
N:bq=Y+1
cJ= *_i32(a,uint32(l0)+272)
if bq<cJ{Y=bq
Z=ar
aa=as
aw=ax
goto F
}
at=ar
au=as
ay=ax
goto w
g:a0=aY
f=32-base.I32_clz(aZ)
goto H
G:aW=(0-ab)&32767
if aW!=0{goto O
}
ac=32768
P:aY=ac^ -1
aZ=ac
goto g
O:ac=aW
goto P
I:a1= *_i32(a,uint32(l0))
*_i32(a,uint32(a1)+20)=40
cj= *_i32(a,uint32(a1))
m.T0[cj].(func(*base.Module,int32))(m,l0)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto J
K:af=Z
u=a3
a4=aa
ag=t
Q:cl=int32(uint32(u)>>16)
*_u8(a,uint32(af))=uint8(cl)
a5=a4-1
if a5!=0{goto R
}
ah= *_i32(a,uint32(l0)+24)
cm= *_i32(a,uint32(ah)+12)
cn=m.T0[cm].(func(*base.Module,int32)int32)(m,l0)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if cn==0{i=e
goto c
}
cp= *_i32(a,uint32(ah)+4)
cq= *_i32(a,uint32(ah))
ai=cp
v=cq
S:a6=16711680
if u&a6!=a6{w=ai
x=v
goto h
}
cr=0
*_u8(a,uint32(v))=uint8(cr)
a7=1
a8=ai-a7
if a8!=0{w=a8
x=v+a7
goto h
}
aj= *_i32(a,uint32(l0)+24)
cs= *_i32(a,uint32(aj)+12)
ct=m.T0[cs].(func(*base.Module,int32)int32)(m,l0)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if ct==0{i=e
goto c
}
cv= *_i32(a,uint32(aj)+4)
cw= *_i32(a,uint32(aj))
w=cv
x=cw
h:a9=8
ba=ag-a9
bb=u<<(uint(a9)%32)
if 15<uint32(ag){af=x
u=bb
a4=w
ag=ba
goto Q
}
y=x
ak=bb
z=w
al=ba
goto L
R:ai=a5
v=af+1
goto S
M:bc= -1
A=al+f
bd=int32(int64(a0&int32(int64(bc<<(uint(f)%32))^int64(bc))<<(uint(24-A)%32))|int64(ak))
if 8<=A{goto T
}
bm=y
bn=bd
bo=z
bp=A
U:ar=bm
as=bo
ax=base.I64_extend_i32_u(bn)|base.I64_extend_i32_u(bp)<<32
goto N
T:am=y
B=bd
be=z
an=A
V:cx=int32(uint32(B)>>16)
*_u8(a,uint32(am))=uint8(cx)
bf=be-1
if bf!=0{goto W
}
ao= *_i32(a,uint32(l0)+24)
cy= *_i32(a,uint32(ao)+12)
cz=m.T0[cy].(func(*base.Module,int32)int32)(m,l0)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if cz==0{i=e
goto c
}
cB= *_i32(a,uint32(ao)+4)
cC= *_i32(a,uint32(ao))
ap=cB
C=cC
X:bg=16711680
if B&bg!=bg{D=ap
E=C
goto i
}
cD=0
*_u8(a,uint32(C))=uint8(cD)
bh=1
bi=ap-bh
if bi!=0{D=bi
E=C+bh
goto i
}
aq= *_i32(a,uint32(l0)+24)
cE= *_i32(a,uint32(aq)+12)
cF=m.T0[cE].(func(*base.Module,int32)int32)(m,l0)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if cF==0{i=e
goto c
}
cH= *_i32(a,uint32(aq)+4)
cI= *_i32(a,uint32(aq))
D=cH
E=cI
i:bj=8
bk=an-bj
bl=B<<(uint(bj)%32)
if 15<uint32(an){am=E
B=bl
be=D
an=bk
goto V
}
bm=E
bn=bl
bo=D
bp=bk
goto U
W:ap=bf
C=am+1
goto X
x:bt= *_i32(a,uint32(b)+28)
if bt!=0{goto Y
}
cK= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=(cK+1)&7
bu=bs
Z: *_i32(a,uint32(b)+28)=bu-1
goto y
Y:bu=bt
goto Z
}
func Fn30633(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aV,v,aW,aX,h,w,b,j,H,aY,C,aZ,I,J,a0,D int32
var a1,K,E,L,a2,x,a3,k,a4,a5,y,z,N,O,a6,a7 int32
var n,a8,a9,r,P,Q,ba,bb,o,R,S,bc,bd,s,T,U int32
var V,W,c,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj int32
var ak,al,am,an,ao,ap,d,i,F,be,e,p,aq,t,ar,q int32
var as,u,at,au,av,aw,ax,ay,G,az,l,A,bf,B,aA,aB int32
var f,g,bg,bh,aC,aD,aE,aF,aG,aH,bi,bj,aI,aJ,aK,bk int32
var bl,aL,aM,aN,aO,bm,bn,aP,aQ,aR,bo,bp,aS,aT,bq,br int32
var bs,aU int32
aV=m.G0
v=aV-416
m.G0=v
aW= *_i32(a,uint32(l0)+324)
aX= *_i32(a,uint32(l1)+80)
h=l2
w=0
for{b=w+v
j=w+aX
H=192
aY= *_i32(a,uint32(j+H))
C=96
aZ=int32(*_i16(a,uint32(h+C)))
I=aY*aZ
J=128
a0= *_i32(a,uint32(j+J))
D= -64
a1=int32(*_i16(a,uint32(h-D)))
K=a0*a1
E=I+K
L=E*9465
a2= *_i32(a,uint32(j-D))
x=32
a3=int32(*_i16(a,uint32(h+x)))
k=a2*a3
a4=int32(*_i16(a,uint32(h)))
a5= *_i32(a,uint32(j))
y=a4*a5<<13|1024
z=K-I
N=y+z*793
O=L+k*11249+N
a6= *_i32(a,uint32(j+C))
a7=int32(*_i16(a,uint32(h+48)))
n=a6*a7
a8= *_i32(a,uint32(j+x))
a9=int32(*_i16(a,uint32(h+16)))
r=a8*a9
P=(n+r)*10832
Q=160
ba= *_i32(a,uint32(j+Q))
bb=int32(*_i16(a,uint32(h+80)))
o=ba*bb
R=(o+r)*9534
S=224
bc= *_i32(a,uint32(j+S))
bd=int32(*_i16(a,uint32(h+112)))
s=bc*bd
T=s+r
U=7682
V=T*U
W=P+r*-16549+R+V
c=11
*_i32(a,uint32(b+384))=(O-W)>>(uint(c)%32)
*_i32(a,uint32(b))=(O+W)>>(uint(c)%32)
X=z*3989+y
Y=E*2592
Z=X+(k*8672-Y)
aa=(s+n)* -9534
ab=(n+o)* -2773
ac=aa+(P+n*6859+ab)
*_i32(a,uint32(b+352))=(Z-ac)>>(uint(c)%32)
*_i32(a,uint32(b+x))=(Z+ac)>>(uint(c)%32)
ad=(s+o)* -5384
ae=ab+o*-12879+R+ad
af=k*4108-L+N
*_i32(a,uint32(b-D))=(ae+af)>>(uint(c)%32)
*_i32(a,uint32(b+320))=(af-ae)>>(uint(c)%32)
ag=aa+s*18068+V+ad
ah=z*-7678+y
ai=E*3570
aj=ah+(k*-1396-ai)
*_i32(a,uint32(b+C))=(ag+aj)>>(uint(c)%32)
*_i32(a,uint32(b+288))=(aj-ag)>>(uint(c)%32)
ak=T*2773+(o-n)*U
al=ak+r*2611+n*-3818
am=ai+k*-6581+ah
*_i32(a,uint32(b+J))=(al+am)>>(uint(c)%32)
*_i32(a,uint32(b+256))=(am-al)>>(uint(c)%32)
an=ak+o*3150+s*-14273
ao=Y+k*-10258+X
*_i32(a,uint32(b+Q))=(an+ao)>>(uint(c)%32)
*_i32(a,uint32(b+S))=(ao-an)>>(uint(c)%32)
*_i32(a,uint32(b+H))=((z-k)*11585+y)>>(uint(c)%32)
ap=w+4
if ap!=x{h=h+2
w=ap
continue
}
break
break
}
d=aW+128
i=v
F=0
for{be= *_i32(a,uint32(l3+F))
e=be+l4
p= *_i32(a,uint32(i+12))
aq=4
t= *_i32(a,uint32(i+aq))
ar=(p+t)*10832
q= *_i32(a,uint32(i+20))
as=(q+t)*9534
u= *_i32(a,uint32(i+28))
at=u+t
au=7682
av=at*au
aw=ar+t*-16549+as+av
ax= *_i32(a,uint32(i+24))
ay= *_i32(a,uint32(i+16))
G=ax+ay
az=G*9465
l= *_i32(a,uint32(i+8))
A=ay-ax
bf= *_i32(a,uint32(i))
B=bf<<13+131072
aA=A*793+B
aB=az+l*11249+aA
f=18
g=1023
bg=int32(*_u8(a,uint32(d+int32(uint32(aw+aB)>>(uint(f)%32))&g)))
*_u8(a,uint32(e))=uint8(bg)
bh=int32(*_u8(a,uint32(d+int32(uint32(aB-aw)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+12)=uint8(bh)
aC=(p+u)* -9534
aD=(p+q)* -2773
aE=aC+(ar+p*6859+aD)
aF=A*3989+B
aG=G*2592
aH=aF+(l*8672-aG)
bi=int32(*_u8(a,uint32(d+int32(uint32(aE+aH)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+1)=uint8(bi)
bj=int32(*_u8(a,uint32(d+int32(uint32(aH-aE)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+11)=uint8(bj)
aI=(q+u)* -5384
aJ=aD+q*-12879+as+aI
aK=l*4108-az+aA
bk=int32(*_u8(a,uint32(d+int32(uint32(aJ+aK)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+2)=uint8(bk)
bl=int32(*_u8(a,uint32(d+int32(uint32(aK-aJ)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+10)=uint8(bl)
aL=aC+u*18068+av+aI
aM=A*-7678+B
aN=G*3570
aO=aM+(l*-1396-aN)
bm=int32(*_u8(a,uint32(d+int32(uint32(aL+aO)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+3)=uint8(bm)
bn=int32(*_u8(a,uint32(d+int32(uint32(aO-aL)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+9)=uint8(bn)
aP=at*2773+(q-p)*au
aQ=aP+t*2611+p*-3818
aR=aN+l*-6581+aM
bo=int32(*_u8(a,uint32(d+int32(uint32(aQ+aR)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+4)=uint8(bo)
bp=int32(*_u8(a,uint32(d+int32(uint32(aR-aQ)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+8)=uint8(bp)
aS=aP+q*3150+u*-14273
aT=aG+l*-10258+aF
bq=int32(*_u8(a,uint32(d+int32(uint32(aS+aT)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+5)=uint8(bq)
br=int32(*_u8(a,uint32(d+int32(uint32(aT-aS)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+7)=uint8(br)
bs=int32(*_u8(a,uint32(d+int32(uint32((A-l)*11585+B)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+6)=uint8(bs)
aU=F+aq
if aU!=52{i=i+32
F=aU
continue
}
break
break
}
m.G0=v+416
return
}
func Fn31887(m*base.Module,l0 int32){a:=m.M
var d,aJ,b,aK,aL,e,f,aM,aN,g,h,aO,i,aP,j,k int32
var aQ,aR,aS,l,aT,n,o,aU,aV,aW,p,aX,q,r,aY,aZ int32
var a0,s,a1,t,u,a2,a3,a4,v,a5,w,x,a6,a7,a8,y int32
var a9,z,A,ba,bb,bc,B,bd,C,D,be,bf,bg,E,bh,F int32
var G,bi,bj,bk,H,bl,I,J,bm,bn,bo,K,bp,L,N,bq int32
var br,bs,O,bt,P,Q,bu,bv,bw,R,bx,S,T,by,bz,bA int32
var U,bB,V,W,bC,bD,bE,X,bF,Y,Z,bG,bH,bI,aa,bJ int32
var ab,ac,bK,bL,bM,ad,bN,ae,af,bO,bP,bQ,bR,bS,ag,bT int32
var ah,ai,bU,bV,bW,aj,bX,ak,al,bY,bZ,b0,am,b1,an,ao int32
var b2,b3,b4,ap,b5,aq,ar,b6,b7,b8,as,b9,at,au,ca,cb int32
var cc,av,cd,aw,ax,ce,cf,cg,ay,ch,az,aA,ci,cj,aB,aC int32
var ck,aD,cl,aE,aF,cm,cn,co,aG,cp,aH,aI,cq,cr,c int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aM,aQ,aU,aY,a2,a6,ba,be,bi,bm,bq,bu,by,bC,bG,bK
_,_,_,_,_,_,_,_,_,_=bO,bU,bY,b2,b6,ca,ce,ci,cm,cq
d=0
aJ=m.G0
b=aJ-16
m.G0=b
aK=46
*_u16(a,uint32(b)+14)=uint16(aK)
aL= *_i32(a,uint32(l0)+12)
e=int32(*_i16(a,uint32(l0)+8))
if e<d{goto b
}
f=e>>5
c:aM=Fn35518(m,l0+4,d,f,b+14,0,1)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
g=int32(*_u16(a,uint32(l0)+72))
if g&1!=0{goto d
}
h=g&30
e: *_u16(a,uint32(l0)+72)=uint16(h)
aO=59
*_u16(a,uint32(b)+14)=uint16(aO)
i=0
aP= *_i32(a,uint32(l0)+140)
j=int32(*_i16(a,uint32(l0)+136))
if j<i{goto f
}
k=j>>5
g:aQ=Fn35518(m,l0+132,i,k,b+14,0,1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=37
*_u16(a,uint32(b)+14)=uint16(aS)
l=0
aT= *_i32(a,uint32(l0)+204)
n=int32(*_i16(a,uint32(l0)+200))
if n<l{goto h
}
o=n>>5
i:aU=Fn35518(m,l0+196,l,o,b+14,0,1)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=48
*_u16(a,uint32(b)+14)=uint16(aW)
p=0
aX= *_i32(a,uint32(l0)+268)
q=int32(*_i16(a,uint32(l0)+264))
if q<p{goto j
}
r=q>>5
k:aY=Fn35518(m,l0+260,p,r,b+14,0,1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=49
*_u16(a,uint32(b)+14)=uint16(a0)
s=0
a1= *_i32(a,uint32(l0)+1164)
t=int32(*_i16(a,uint32(l0)+1160))
if t<s{goto l
}
u=t>>5
m:a2=Fn35518(m,l0+1156,s,u,b+14,0,1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=50
*_u16(a,uint32(b)+14)=uint16(a4)
v=0
a5= *_i32(a,uint32(l0)+1228)
w=int32(*_i16(a,uint32(l0)+1224))
if w<v{goto n
}
x=w>>5
o:a6=Fn35518(m,l0+1220,v,x,b+14,0,1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8=51
*_u16(a,uint32(b)+14)=uint16(a8)
y=0
a9= *_i32(a,uint32(l0)+1292)
z=int32(*_i16(a,uint32(l0)+1288))
if z<y{goto p
}
A=z>>5
q:ba=Fn35518(m,l0+1284,y,A,b+14,0,1)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc=52
*_u16(a,uint32(b)+14)=uint16(bc)
B=0
bd= *_i32(a,uint32(l0)+1356)
C=int32(*_i16(a,uint32(l0)+1352))
if C<B{goto r
}
D=C>>5
s:be=Fn35518(m,l0+1348,B,D,b+14,0,1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg=53
*_u16(a,uint32(b)+14)=uint16(bg)
E=0
bh= *_i32(a,uint32(l0)+1420)
F=int32(*_i16(a,uint32(l0)+1416))
if F<E{goto t
}
G=F>>5
u:bi=Fn35518(m,l0+1412,E,G,b+14,0,1)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=54
*_u16(a,uint32(b)+14)=uint16(bk)
H=0
bl= *_i32(a,uint32(l0)+1484)
I=int32(*_i16(a,uint32(l0)+1480))
if I<H{goto v
}
J=I>>5
w:bm=Fn35518(m,l0+1476,H,J,b+14,0,1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo=55
*_u16(a,uint32(b)+14)=uint16(bo)
K=0
bp= *_i32(a,uint32(l0)+1548)
L=int32(*_i16(a,uint32(l0)+1544))
if L<K{goto x
}
N=L>>5
y:bq=Fn35518(m,l0+1540,K,N,b+14,0,1)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs=56
*_u16(a,uint32(b)+14)=uint16(bs)
O=0
bt= *_i32(a,uint32(l0)+1612)
P=int32(*_i16(a,uint32(l0)+1608))
if P<O{goto z
}
Q=P>>5
A:bu=Fn35518(m,l0+1604,O,Q,b+14,0,1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=57
*_u16(a,uint32(b)+14)=uint16(bw)
R=0
bx= *_i32(a,uint32(l0)+1676)
S=int32(*_i16(a,uint32(l0)+1672))
if S<R{goto B
}
T=S>>5
C:by=Fn35518(m,l0+1668,R,T,b+14,0,1)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA=35
*_u16(a,uint32(b)+14)=uint16(bA)
U=0
bB= *_i32(a,uint32(l0)+332)
V=int32(*_i16(a,uint32(l0)+328))
if V<U{goto D
}
W=V>>5
E:bC=Fn35518(m,l0+324,U,W,b+14,0,1)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=43
*_u16(a,uint32(b)+14)=uint16(bE)
X=0
bF= *_i32(a,uint32(l0)+460)
Y=int32(*_i16(a,uint32(l0)+456))
if Y<X{goto F
}
Z=Y>>5
G:bG=Fn35518(m,l0+452,X,Z,b+14,0,1)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI=45
*_u16(a,uint32(b)+14)=uint16(bI)
aa=0
bJ= *_i32(a,uint32(l0)+396)
ab=int32(*_i16(a,uint32(l0)+392))
if ab<aa{goto H
}
ac=ab>>5
I:bK=Fn35518(m,l0+388,aa,ac,b+14,0,1)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM=164
*_u16(a,uint32(b)+14)=uint16(bM)
ad=0
bN= *_i32(a,uint32(l0)+524)
ae=int32(*_i16(a,uint32(l0)+520))
if ae<ad{goto J
}
af=ae>>5
K:bO=Fn35518(m,l0+516,ad,af,b+14,0,1)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(b)+8)=25838080
Fn35513(m,l0+580,1,b+8,2)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=bR
bS=46
*_u16(a,uint32(b)+14)=uint16(bS)
ag=0
bT= *_i32(a,uint32(l0)+652)
ah=int32(*_i16(a,uint32(l0)+648))
if ah<ag{goto L
}
ai=ah>>5
M:bU=Fn35518(m,l0+644,ag,ai,b+14,0,1)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW=69
*_u16(a,uint32(b)+14)=uint16(bW)
aj=0
bX= *_i32(a,uint32(l0)+716)
ak=int32(*_i16(a,uint32(l0)+712))
if ak<aj{goto N
}
al=ak>>5
O:bY=Fn35518(m,l0+708,aj,al,b+14,0,1)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0=8240
*_u16(a,uint32(b)+14)=uint16(b0)
am=0
b1= *_i32(a,uint32(l0)+780)
an=int32(*_i16(a,uint32(l0)+776))
if an<am{goto P
}
ao=an>>5
Q:b2=Fn35518(m,l0+772,am,ao,b+14,0,1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4=42
*_u16(a,uint32(b)+14)=uint16(b4)
ap=0
b5= *_i32(a,uint32(l0)+844)
aq=int32(*_i16(a,uint32(l0)+840))
if aq<ap{goto R
}
ar=aq>>5
S:b6=Fn35518(m,l0+836,ap,ar,b+14,0,1)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8=8734
*_u16(a,uint32(b)+14)=uint16(b8)
as=0
b9= *_i32(a,uint32(l0)+908)
at=int32(*_i16(a,uint32(l0)+904))
if at<as{goto T
}
au=at>>5
U:ca=Fn35518(m,l0+900,as,au,b+14,0,1)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc=65533
*_u16(a,uint32(b)+14)=uint16(cc)
av=0
cd= *_i32(a,uint32(l0)+972)
aw=int32(*_i16(a,uint32(l0)+968))
if aw<av{goto V
}
ax=aw>>5
W:ce=Fn35518(m,l0+964,av,ax,b+14,0,1)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg=64
*_u16(a,uint32(b)+14)=uint16(cg)
ay=0
ch= *_i32(a,uint32(l0)+1036)
az=int32(*_i16(a,uint32(l0)+1032))
if az<ay{goto X
}
aA=az>>5
Y:ci=Fn35518(m,l0+1028,ay,aA,b+14,0,1)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
aB=int32(*_u16(a,uint32(l0)+1096))
if aB&1!=0{goto Z
}
aC=aB&30
aa: *_u16(a,uint32(l0)+1096)=uint16(aC)
ck=215
*_u16(a,uint32(b)+14)=uint16(ck)
aD=0
cl= *_i32(a,uint32(l0)+1740)
aE=int32(*_i16(a,uint32(l0)+1736))
if aE<aD{goto ab
}
aF=aE>>5
ac:cm=Fn35518(m,l0+1732,aD,aF,b+14,0,1)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co=126
*_u16(a,uint32(b)+14)=uint16(co)
aG=0
cp= *_i32(a,uint32(l0)+1804)
aH=int32(*_i16(a,uint32(l0)+1800))
if aH<aG{goto ad
}
aI=aH>>5
ae:cq=Fn35518(m,l0+1796,aG,aI,b+14,0,1)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
c=0
*_u8(a,uint32(l0)+2426)=uint8(c)
*_i32(a,uint32(l0)+2036)=c
*_i32(a,uint32(l0)+1924)=48
*_u16(a,uint32(l0)+2424)=uint16(c)
m.G0=b+16
return
b:f=aL
goto c
a:return
d:h=2
goto e
f:k=aP
goto g
h:o=aT
goto i
j:r=aX
goto k
l:u=a1
goto m
n:x=a5
goto o
p:A=a9
goto q
r:D=bd
goto s
t:G=bh
goto u
v:J=bl
goto w
x:N=bp
goto y
z:Q=bt
goto A
B:T=bx
goto C
D:W=bB
goto E
F:Z=bF
goto G
H:ac=bJ
goto I
J:af=bN
goto K
L:ai=bT
goto M
N:al=bX
goto O
P:ao=b1
goto Q
R:ar=b5
goto S
T:au=b9
goto U
V:ax=cd
goto W
X:aA=ch
goto Y
Z:aC=2
goto aa
ab:aF=cl
goto ac
ad:aI=cp
goto ae
}
func Fn32093(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,af,bj,ag,ah,ai,aj,ak,B,bk,al,bl,bm,bn,u,v int32
var C,bo,D,bp,am,an,E,ao,ap,w,F,G,c,aq,g,H int32
var d,n,e,h,o,bq,br,ar,as,at,I,J,bs,bt,bu,bv int32
var bw,au,av,bx,by,bz,bA,bB,bC,aw,ax,bD,bE,bF,bG,bH int32
var ay,bI,az,bJ,bK,aA,aB,aC,aD,bL,bM,bN,bO,aE,aF,bP int32
var bQ,aG,aH,aI,b,f,aJ,aK,bR,bS,bT,bU,aL,aM,p,bV int32
var bW,K,aN,bX,q,bY,aO,bZ,b0,b1,b2,aP,aQ,r,b3,b4 int32
var L,aR,aS,aT,s,aU,aV,aW,b5,b6,b7,N,x,aX,O,b8 int32
var b9,y,ca,cb,cc,cd,aY,aZ,ce,a0,a1,a2,a3,cf,cg,ch int32
var ci,a4,a5,cj,a6,t,P,a7,ck,cl,cm,cn,a8,a9,co,ba int32
var i,j,k,bb,Q,R,S,T,U,V,z,W,X,Y,Z,aa int32
var ab,bc,bd,be,bf,cp,ac,bg,cq,bh,bi int32
var A,ad,cr,ae,cs int64
l=0
af= *_i32(a,uint32(l0)+280)
if af<=l{goto B
}
A= *_i64(a,uint32(l1))
if base.I64_extend_i32_u(af)<=A{goto C
}
ag= *_i32(a,uint32(l0)+140)
ah=base.I32_wrap_i64(A)
ai= *_i32(a,uint32(ag+ah<<4)+8)
if A<=0{u=ai
v=0
goto e
}
aj=ah
ak=ag
B=ai
D:bk= *_i32(a,uint32(l1)+20)
al=ak+aj<<4
bl= *_i32(a,uint32(al-16))
if bk!=bl{u=B
v=0
goto e
}
bm= *_i32(a,uint32(l1)+8)
bn= *_i32(a,uint32(al-12))
u=B
v=base.B2i32(bm==bn)
e:C= *_i32(a,uint32(l1)+20)
if l2&255==0{D=l
goto h
}
if C!=int32(uint32(l2&240)>>4){D=l
goto h
}
bo= *_i32(a,uint32(l1)+8)
D=base.B2i32(bo==l2&15)
h:if C==2{goto E
}
am=l
F:an= *_i32(a,uint32(l1)+16)
E= *_i32(a,uint32(l0)+132)
if an<=E{goto G
}
ac=E
bg=C
H:cq= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+16)=ac
*_i32(a,uint32(l1)+12)=ac
*_i32(a,uint32(l1)+8)=cq
*_i32(a,uint32(l1)+20)=bg
return 0
B:u= -1
v=0
goto e
C:bj= *_i32(a,uint32(l0)+140)
aj=base.I32_wrap_i64(A)
ak=bj
B= -1
goto D
E:bp= *_i32(a,uint32(l1)+8)
am=base.B2i32(bp==0)
goto F
i: *_i32(a,uint32(l1)+16)=bh
*_i32(a,uint32(l1)+12)=bi
*_i32(a,uint32(l1)+8)=g&15
*_i32(a,uint32(l1)+20)=int32(uint32(g&240)>>4)
return 1
G:ao=l2&15
ap=l0+8
w=l0+88
F=int32(uint32(l2&240)>>4)
G= *_i32(a,uint32(l0)+128)
c=an+G
aq=G+E
g=l
H=G
d= -1
n=v
e=u
h=D
o=am
I:if c<aq{goto J
}
as=25842360
K:at=int32(*_u8(a,uint32(as)))
I=g&255
if I!=0{goto L
}
if base.B2i32(H<c)&n==0{aI=n
goto j
}
bG= *_i32(a,uint32(l0)+140)
bH= *_i32(a,uint32(l1))
ay=bH-1
bI= *_i32(a,uint32(bG+ay<<4)+12)
az=c-bI
bJ= *_i32(a,uint32(l0)+88)
bK=int32(*_u8(a,uint32(l0)+4))
if bK!=0{goto M
}
aA=w
N:aB=int32(*_u8(a,uint32(az+aA)))
if aB!=49{goto O
}
aC=3
aD=1
bL=int32(*_u8(a,uint32(l1)+24))
switch bL{case 0:aE=aD
goto k
case 1:goto P
case 2:goto Q
default:}
base.Wasm_trap_unreachable()
for{}
R:cp= *_i32(a,uint32(l1)+20)
ac=bf
bg=cp
goto H
J:bq= *_i32(a,uint32(l0)+88)
br=int32(*_u8(a,uint32(l0)+4))
if br!=0{goto S
}
ar=w
T:as=ar+c
goto K
S:ar=bq
goto T
l:goto R
f:bc= *_i32(a,uint32(l0)+132)
bd= *_i32(a,uint32(l0)+128)
be=bc+bd
if z<be{c=z+1
aq=be
g=W
H=bd
d=X
n=Y
e=Z
h=aa
o=ab
goto I
}
bf=bc
goto l
g:z=Q
W=0
X=R
Y=S
Z=T
aa=U
ab=V
goto f
L:if at&255==I{goto U
}
J=c-H
if I==38{goto m
}
if g&240==48{goto m
}
bs=Fn34834(m,1)
a=m.M
bt=m.ExcPending
if bt!=0{goto c
}
bu= *_i32(a,uint32(l0)+128)
bv= *_i32(a,uint32(l0)+8)
bw=int32(*_u8(a,uint32(l0)+4))
if bw!=0{goto V
}
au=ap
W:av=Fn35456(m,bs,bu<<1+au,J,1)
a=m.M
bx=m.ExcPending
if bx!=0{goto c
}
if av<=d{goto n
}
by=Fn34834(m,1)
a=m.M
bz=m.ExcPending
if bz!=0{goto c
}
bA= *_i32(a,uint32(l0)+128)
bB= *_i32(a,uint32(l0)+8)
bC=int32(*_u8(a,uint32(l0)+4))
if bC!=0{goto X
}
aw=ap
Y:ax=1
bD= *_i32(a,uint32(l0)+132)
bE=Fn35427(m,by,bA<<1+aw+d<<(uint(ax)%32),bD-d,ax)
a=m.M
bF=m.ExcPending
if bF!=0{goto c
}
bh=av
bi=bE+d
goto i
U:z=c
W=g
X=d
Y=n
Z=e
aa=h
ab=o
goto f
n:Q=c-1
R= -1
S=n
T=e
U=h
V=o
goto g
m:if d<J{bh=J
bi=d
goto i
}
goto n
c:return 0
V:au=bv
goto W
X:aw=bB
goto Y
o:aK=2
bR=int32(*_u8(a,uint32(l1)+24))
switch bR{case 0:aL=1
goto p
case 1:goto Z
case 2:goto aa
default:}
base.Wasm_trap_unreachable()
for{}
j:b=c
f=at
aJ=aI
goto o
M:aA=bJ
goto N
O:b=az
f=aB
aJ=1
goto o
q:if aF==0{goto ab
}
bP= *_i32(a,uint32(l0)+128)
bQ= *_i32(a,uint32(l0)+140)
aG= *_i32(a,uint32(bQ+ay<<4)+12)
aH=c-(bP+aG)
*_i32(a,uint32(l1)+16)=aG+aH
*_i32(a,uint32(l1)+12)=aH
*_i32(a,uint32(l1)+8)=1
*_i32(a,uint32(l1)+20)=3
return 1
k:aF=aE
goto q
P:bO= *_i32(a,uint32(l1)+20)
aE=base.B2i32(bO==aC)
goto k
Q:bM= *_i32(a,uint32(l1)+20)
bN= *_i32(a,uint32(l1)+8)
aF=base.B2i32(bM==aC)&base.B2i32(bN==aD)
goto q
ab:aI=0
goto j
d:if l2&255==0{goto a
}
bZ=int32(*_u8(a,uint32(l1)+24))
switch bZ{case 0:aP=1
goto r
case 1:goto ac
case 2:goto ad
default:}
base.Wasm_trap_unreachable()
for{}
s:if aM==0{goto d
}
p= *_i32(a,uint32(l0)+128)
if h|(base.B2i32(b<=p)|o)!=0{goto d
}
bV= *_i32(a,uint32(l0)+88)
bW=int32(*_u8(a,uint32(l0)+4))
if bW!=0{goto ae
}
K=w
af:aN=b-1
bX=int32(*_u8(a,uint32(K+aN)))
switch bX-32{case 0,6:goto ag
default:goto d
}
p:aM=aL
goto s
Z:bU= *_i32(a,uint32(l1)+20)
aL=base.B2i32(bU==aK)
goto p
aa:bS= *_i32(a,uint32(l1)+20)
bT= *_i32(a,uint32(l1)+8)
aM=base.B2i32(bS==aK)&base.B2i32(bT==0)
goto s
ag:switch f&255-32{case 0,6:goto d
default:}
q=aN
ah:bY=int32(*_u8(a,uint32(q+K)))
switch bY-32{case 0,6:goto ai
default:aO=q
}
aj: *_i32(a,uint32(l1)+16)=b-p
*_i32(a,uint32(l1)+12)=aO-p+1
*_i32(a,uint32(l1)+8)=0
*_i32(a,uint32(l1)+20)=2
return 1
ae:K=bV
goto af
ak:aO=p-1
goto aj
ai:if p<q{q=q-1
goto ah
}
goto ak
a:if aJ!=0{goto t
}
aW=f&255
if aW!=49{goto al
}
am:ad= *_i64(a,uint32(l1))
cr=int64(*_i32(a,uint32(l0)+280))
if cr<=ad{goto an
}
b7= *_i32(a,uint32(l0)+140)
N=b7+base.I32_wrap_i64(ad)<<4
x= *_i32(a,uint32(N)+12)
aX= *_i32(a,uint32(N)+4)
O= *_i32(a,uint32(N))
ae=ad+1
*_i64(a,uint32(l1))=ae
cs=int64(*_i32(a,uint32(l0)+280))
if ae<cs{goto ao
}
y=e
ap:if x==0{goto aq
}
ca=int32(*_u8(a,uint32(l1)+24))
switch ca{case 0:aY=1
goto u
case 1:goto ar
case 2:goto as
default:}
base.Wasm_trap_unreachable()
for{}
v:if aQ==0{goto a
}
r= *_i32(a,uint32(l0)+128)
if h|base.B2i32(b<=r)!=0{goto a
}
b3= *_i32(a,uint32(l0)+88)
b4=int32(*_u8(a,uint32(l0)+4))
if b4!=0{goto at
}
L=w
au:aR=1
aS=b-aR
aT=int32(*_u8(a,uint32(L+aS)))
if base.B2i32(aT!=aR)&base.B2i32(aT&240!=32)!=0{goto a
}
if f&255==1{goto a
}
if f&240==32{goto a
}
s=aS
av:aU=int32(*_u8(a,uint32(s+L)))
if base.B2i32(aU!=1)&base.B2i32(aU&240!=32)!=0{aV=s
goto aw
}
if r<s{s=s-1
goto av
}
aV=r-1
aw: *_i32(a,uint32(l1)+16)=b-r
*_i32(a,uint32(l1)+12)=aV-r+1
*_i32(a,uint32(l1)+8)=ao
*_i32(a,uint32(l1)+20)=F
return 1
r:aQ=aP
goto v
ac:b2= *_i32(a,uint32(l1)+20)
aP=base.B2i32(b2==F)
goto r
ad:b0= *_i32(a,uint32(l1)+20)
b1= *_i32(a,uint32(l1)+8)
aQ=base.B2i32(b0==F)&base.B2i32(b1==ao)
goto v
at:L=b3
goto au
b:bb=0
Q=i
R=d
S=j
T=k
U=bb
V=bb
goto g
aq:Q=b-1
R=d
S=0
T=y
U=h
V=o
goto g
t:t=0
P=f&255
if uint32(P)<16{i=b
j=t
k=e
goto b
}
if P==32{i=b
j=t
k=e
goto b
}
if P==255{i=b
j=t
k=e
goto b
}
a7=int32(uint32(f&240)>>4)
ck=int32(*_u8(a,uint32(l1)+24))
switch ck{case 0:a8=1
goto w
case 1:goto ax
case 2:goto ay
default:}
base.Wasm_trap_unreachable()
for{}
al:b5= *_i32(a,uint32(l0)+128)
if b-b5!=e{goto t
}
goto am
an:b6= *_i32(a,uint32(l0)+132)
bf=b6
goto l
ao:b8= *_i32(a,uint32(l0)+140)
b9= *_i32(a,uint32(b8+base.I32_wrap_i64(ae)<<4)+8)
y=b9
goto ap
x:if aZ!=0{goto az
}
a1=0
if aW!=49{i=b
j=a1
k=y
goto b
}
a2=3
a3=1
cf=int32(*_u8(a,uint32(l1)+24))
switch cf{case 0:a4=a3
goto y
case 1:goto aA
case 2:goto aB
default:}
base.Wasm_trap_unreachable()
for{}
u:aZ=aY
goto x
ar:cd= *_i32(a,uint32(l1)+20)
aY=base.B2i32(cd==O)
goto u
as:cb= *_i32(a,uint32(l1)+20)
cc= *_i32(a,uint32(l1)+8)
aZ=base.B2i32(cb==O)&base.B2i32(cc==aX)
goto x
az:ce= *_i32(a,uint32(l0)+128)
a0=b-ce
*_i32(a,uint32(l1)+16)=a0+x
*_i32(a,uint32(l1)+12)=a0
*_i32(a,uint32(l1)+8)=aX
*_i32(a,uint32(l1)+20)=O
return 1
z:if a5!=0{goto aC
}
i=b+x-1
j=a1
k=y
goto b
y:a5=a4
goto z
aA:ci= *_i32(a,uint32(l1)+20)
a4=base.B2i32(ci==a2)
goto y
aB:cg= *_i32(a,uint32(l1)+20)
ch= *_i32(a,uint32(l1)+8)
a5=base.B2i32(cg==a2)&base.B2i32(ch==a3)
goto z
aC:cj= *_i32(a,uint32(l0)+128)
a6=b-cj
*_i32(a,uint32(l1)+16)=a6+x
*_i32(a,uint32(l1)+12)=a6
*_i32(a,uint32(l1)+8)=1
*_i32(a,uint32(l1)+20)=3
return 1
A:if a9==0{i=b
j=t
k=e
goto b
}
co= *_i32(a,uint32(l0)+128)
ba=0
z=b
W=f
X=b-co
Y=t
Z=e
aa=ba
ab=ba
goto f
w:a9=a8
goto A
ax:cn= *_i32(a,uint32(l1)+20)
a8=base.B2i32(cn==a7)
goto w
ay:cl= *_i32(a,uint32(l1)+20)
cm= *_i32(a,uint32(l1)+8)
a9=base.B2i32(cl==a7)&base.B2i32(cm==f&15)
goto A
}
func Fn33397(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,ad,ae,af,b,ag,ah,ai,aj,q,ak,al,y,am,z,A int32
var B,an,r,ao,ap,C,aq,g,j,k,ar,as,at,au,av,aw int32
var f,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,s,D,aJ int32
var aK,aL,aM,aN,aO,aP,aQ,aR,E,c,t,aS,F,l,u,v int32
var G,H,aT,aU,aV,aW,aX,aY,I,h,w,n,J,K,L,N int32
var O,aZ,a0,a1,a2,a3,a4,x,P,a5,a6,a7,a8,a9,ba,bb int32
var bc,bd,o,p,be,bf,Q,bg,bh,R,d,S,T,U,V,W int32
var X,bi,bj,bk,bl,bm,bn,e int32
var Y,Z,aa,ab,ac int64
_,_,_,_,_,_,_,_,_,_,_,_=as,av,aH,aQ,aV,aX,a1,a3,a9,bc,bk,bm
i=0
ad=m.G0
ae=m.G4
if ad-ae<65536{goto d
}
af=m.G0
b=af-976
m.G0=b
if l1==l2{e=i
goto b
}
ag= *_i32(a,uint32(l3))
if 0<ag{e=i
goto b
}
ah= *_i32(a,uint32(l0)+8)
ai=int32(*_u8(a,uint32(ah)+16))
aj= *_i32(a,uint32(l1)+44)
q=m.T0[aj].(func(*base.Module,int32)int32)(m,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l2)+44)
y=m.T0[al].(func(*base.Module,int32)int32)(m,l2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if q==y{goto e
}
g=i
j=q
k=y
f:if 0<=j{goto g
}
h:if 0<=k{goto i
}
j:f=int32(uint32(ai)>>1)&1
if g==0{goto k
}
if 0<=j{goto l
}
m:if k<0{c=g
goto c
}
aA= *_i32(a,uint32(l0)+4)
aB=Fn33043(m,aA,k,f)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==0{c=g
goto c
}
n:aD= *_i32(a,uint32(l1)+48)
aE=m.T0[aD].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(l2)+48)
aH=m.T0[aG].(func(*base.Module,int32)int32)(m,l2)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if g<2{goto o
}
s=g+1
D=aE
p:aJ= *_i32(a,uint32(l0)+4)
aK=Fn33043(m,aJ,D,f)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{goto q
}
aM= *_i32(a,uint32(l1)+48)
aN=m.T0[aM].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(l2)+48)
aQ=m.T0[aP].(func(*base.Module,int32)int32)(m,l2)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
E=s-1
if 3<=E{s=E
D=aN
goto p
}
c=0
c:t= *_i32(a,uint32(l0)+8)
aS=int32(*_u8(a,uint32(t)+16))
if aS&1==0{goto r
}
*_i32(a,uint32(b)+864)=l1
*_u8(a,uint32(b)+860)=uint8(f)
I= -1
*_i32(a,uint32(b)+856)=I
Z=0
*_i64(a,uint32(b)+848)=Z
h=0
*_u8(a,uint32(b)+520)=uint8(h)
w=40
*_i32(a,uint32(b)+516)=w
*_i32(a,uint32(b)+504)=h
*_i32(a,uint32(b)+872)=c
*_i32(a,uint32(b)+868)=h
*_i32(a,uint32(b)+512)=b+528
n= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+496)=n
J=25888292
*_i32(a,uint32(b)+488)=J
K=26254004
*_i32(a,uint32(b)+888)=K
L= *_i32(a,uint32(n))
*_i32(a,uint32(b)+492)=L
N= *_i32(a,uint32(n)+24)
*_i32(a,uint32(b)+884)=N
O=2
*_u16(a,uint32(b)+892)=uint16(O)
*_i32(a,uint32(b)+376)=l2
*_u8(a,uint32(b)+372)=uint8(f)
*_i32(a,uint32(b)+368)=I
*_i64(a,uint32(b)+360)=Z
*_u8(a,uint32(b)+32)=uint8(h)
*_i32(a,uint32(b)+28)=w
*_i32(a,uint32(b)+24)=b+w
*_i32(a,uint32(b)+16)=h
*_i32(a,uint32(b)+8)=n
*_i32(a,uint32(b)+4)=L
*_u16(a,uint32(b)+404)=uint16(O)
*_i32(a,uint32(b)+400)=K
*_i32(a,uint32(b)+396)=N
*_i32(a,uint32(b)+384)=c
*_i32(a,uint32(b)+380)=h
*_i32(a,uint32(b))=J
aZ=Fn33360(m,b+488,b,t,l3)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=Fn33831(m,b)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=Fn33831(m,b+488)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
x=aZ
s:if x!=0{e=x
goto b
}
P=0
a5= *_i32(a,uint32(l0)+8)
a6= *_i32(a,uint32(a5)+16)
if a6<61440{e=P
goto b
}
a7= *_i32(a,uint32(l3))
if 0<a7{e=P
goto b
}
a8= *_i32(a,uint32(l1)+28)
a9=m.T0[a8].(func(*base.Module,int32,int32,int32)int32)(m,l1,c,3)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(l2)+28)
bc=m.T0[bb].(func(*base.Module,int32,int32,int32)int32)(m,l2,c,3)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
o= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(o)+24)
be= *_i32(a,uint32(l0)+8)
bf=int32(*_u8(a,uint32(be)+16))
if bf&1==0{goto t
}
R=25881636
*_i32(a,uint32(b)+488)=R
ab=4294967295
*_i64(a,uint32(b)+504)=ab
*_i32(a,uint32(b)+888)=l1
d=0
*_u8(a,uint32(b)+884)=uint8(d)
S= -1
*_i32(a,uint32(b)+880)=S
ac=0
*_i64(a,uint32(b)+872)=ac
*_u8(a,uint32(b)+544)=uint8(d)
T=40
*_i32(a,uint32(b)+540)=T
*_i32(a,uint32(b)+528)=d
*_i32(a,uint32(b)+520)=o
*_i32(a,uint32(b)+908)=p
*_i32(a,uint32(b)+896)=c
*_i32(a,uint32(b)+892)=d
U= *_i32(a,uint32(o))
V=2
*_u16(a,uint32(b)+916)=uint16(V)
*_i32(a,uint32(b)+536)=b+552
*_i32(a,uint32(b)+516)=U
W=26254004
*_i32(a,uint32(b)+912)=W
X=25888292
*_i32(a,uint32(b)+512)=X
*_i32(a,uint32(b)+400)=l2
*_u8(a,uint32(b)+396)=uint8(d)
*_i32(a,uint32(b)+392)=S
*_i64(a,uint32(b)+384)=ac
*_u8(a,uint32(b)+56)=uint8(d)
*_i32(a,uint32(b)+52)=T
*_i32(a,uint32(b)+48)=b- -64
*_i32(a,uint32(b)+40)=d
*_i32(a,uint32(b)+32)=o
*_i32(a,uint32(b)+28)=U
*_i32(a,uint32(b))=R
*_i64(a,uint32(b)+16)=ab
*_u16(a,uint32(b)+428)=uint16(V)
*_i32(a,uint32(b)+424)=W
*_i32(a,uint32(b)+420)=p
*_i32(a,uint32(b)+408)=c
*_i32(a,uint32(b)+404)=d
*_i32(a,uint32(b)+24)=X
bi=Fn33388(m,p,b+488,b)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(b))=25881636
bk=Fn33831(m,b+24)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(b)+488)=25881636
bm=Fn33831(m,b+512)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
e=bi
b:m.G0=b+976
return e
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:z=i
A=q
u:if A<0{e=i
goto b
}
B=z+1
an= *_i32(a,uint32(l1)+44)
r=m.T0[an].(func(*base.Module,int32)int32)(m,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l2)+44)
C=m.T0[ap].(func(*base.Module,int32)int32)(m,l2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if r==C{z=B
A=r
goto u
}
g=B
j=r
k=C
goto f
g:ar= *_i32(a,uint32(l1)+48)
as=m.T0[ar].(func(*base.Module,int32)int32)(m,l1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto h
i:au= *_i32(a,uint32(l2)+48)
av=m.T0[au].(func(*base.Module,int32)int32)(m,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto j
k:c=0
goto c
l:ax= *_i32(a,uint32(l0)+4)
ay=Fn33043(m,ax,j,f)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{goto n
}
goto m
o:c=0
goto c
q:c=s-2
goto c
r: *_u8(a,uint32(b)+860)=uint8(f)
F= -1
*_i32(a,uint32(b)+856)=F
Y=0
*_i64(a,uint32(b)+848)=Y
l=0
*_u8(a,uint32(b)+520)=uint8(l)
u=40
*_i32(a,uint32(b)+516)=u
*_i32(a,uint32(b)+504)=l
*_i32(a,uint32(b)+864)=l1
*_i32(a,uint32(b)+512)=b+528
v= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+496)=v
G=25888364
*_i32(a,uint32(b)+488)=G
H= *_i32(a,uint32(v))
*_i32(a,uint32(b)+492)=H
*_u8(a,uint32(b)+372)=uint8(f)
*_i32(a,uint32(b)+368)=F
*_i64(a,uint32(b)+360)=Y
*_u8(a,uint32(b)+32)=uint8(l)
*_i32(a,uint32(b)+28)=u
*_i32(a,uint32(b)+24)=b+u
*_i32(a,uint32(b)+16)=l
*_i32(a,uint32(b)+8)=v
*_i32(a,uint32(b)+4)=H
*_i32(a,uint32(b)+376)=l2
*_i32(a,uint32(b))=G
aT=Fn33360(m,b+488,b,t,l3)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=Fn33034(m,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=Fn33034(m,b+488)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
x=aT
goto s
t: *_i32(a,uint32(b)+512)=l1
Q=25881556
*_i32(a,uint32(b)+488)=Q
aa=4294967295
*_i64(a,uint32(b)+504)=aa
*_i32(a,uint32(b)+24)=l2
*_i32(a,uint32(b))=Q
*_i64(a,uint32(b)+16)=aa
bg=Fn33388(m,p,b+488,b)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
e=bg
goto b
}
func Fn33482(m*base.Module,l0 int32,l1 int32,l2 int32)float64{a:=m.M
var l,n,e,d float64
var s,t,o,p,u,v,w,x,y,z,A,B,C,D,E,F int32
var G,H,I,J,K,L,N,O,P,Q,R,S,T,U,V,W int32
var X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,f int32
var am,g,h,b,an,q,r,ao,ap,aq,ar,as,at,au,av,aw int32
var ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM int32
var aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2 int32
var a3,a4,i,a5,j,k,c,a6 int32
_,_=am,a5
l=float64(-1)
s= *_i32(a,uint32(l2))
if 0<s{d=l
goto c
}
t= *_i32(a,uint32(l2))
if t<=0{goto h
}
i:h= -1
d:b=h
a:an= *_i32(a,uint32(l2))
if an<=0{goto j
}
k:k= -1
e:c=k
b:a6= *_i32(a,uint32(l2))
if 0<a6{d=l
goto c
}
n=base.F64_mul(base.F64_convert_i32_s(c+b),float64(0.5))
if b<=c{d=n
goto c
}
e=base.F64_add(n,float64(12))
if base.F64_ge(e,float64(24))==0{d=e
goto c
}
d=base.F64_add(e,float64(-24))
c:return d
h:switch l1{case 0:h=l1
goto d
case 1:goto l
default:}
o= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(l0)+96)
if base.B2i32(l1==o)&base.B2i32(p==l1)==0{goto m
}
u= *_i32(a,uint32(l0)+92)
if l1!=u{b=23
goto a
}
v= *_i32(a,uint32(l0)+88)
if l1!=v{b=22
goto a
}
w= *_i32(a,uint32(l0)+84)
if l1!=w{b=21
goto a
}
x= *_i32(a,uint32(l0)+80)
if l1!=x{b=20
goto a
}
y= *_i32(a,uint32(l0)+76)
if l1!=y{b=19
goto a
}
z= *_i32(a,uint32(l0)+72)
if l1!=z{b=18
goto a
}
A= *_i32(a,uint32(l0)+68)
if l1!=A{b=17
goto a
}
B= *_i32(a,uint32(l0)+64)
if l1!=B{b=16
goto a
}
C= *_i32(a,uint32(l0)+60)
if l1!=C{b=15
goto a
}
D= *_i32(a,uint32(l0)+56)
if l1!=D{b=14
goto a
}
E= *_i32(a,uint32(l0)+52)
if l1!=E{b=13
goto a
}
F= *_i32(a,uint32(l0)+48)
if l1!=F{b=12
goto a
}
G= *_i32(a,uint32(l0)+44)
if l1!=G{b=11
goto a
}
H= *_i32(a,uint32(l0)+40)
if l1!=H{b=10
goto a
}
I= *_i32(a,uint32(l0)+36)
if l1!=I{b=9
goto a
}
J= *_i32(a,uint32(l0)+32)
if l1!=J{b=8
goto a
}
K= *_i32(a,uint32(l0)+28)
if l1!=K{b=7
goto a
}
L= *_i32(a,uint32(l0)+24)
if l1!=L{b=6
goto a
}
N= *_i32(a,uint32(l0)+20)
if l1!=N{b=5
goto a
}
O= *_i32(a,uint32(l0)+16)
if l1!=O{b=4
goto a
}
P= *_i32(a,uint32(l0)+12)
if l1!=P{b=3
goto a
}
Q= *_i32(a,uint32(l0)+8)
if Q==l1{goto f
}
b=2
goto a
l:b=12
goto a
f: *_i32(a,uint32(l2))=1
goto i
n:R= *_i32(a,uint32(l0)+8)
if l1==R{b=1
goto a
}
S= *_i32(a,uint32(l0)+12)
if l1==S{b=2
goto a
}
T= *_i32(a,uint32(l0)+16)
if l1==T{b=3
goto a
}
U= *_i32(a,uint32(l0)+20)
if l1==U{b=4
goto a
}
V= *_i32(a,uint32(l0)+24)
if l1==V{b=5
goto a
}
W= *_i32(a,uint32(l0)+28)
if l1==W{b=6
goto a
}
X= *_i32(a,uint32(l0)+32)
if l1==X{b=7
goto a
}
Y= *_i32(a,uint32(l0)+36)
if l1==Y{b=8
goto a
}
Z= *_i32(a,uint32(l0)+40)
if l1==Z{b=9
goto a
}
aa= *_i32(a,uint32(l0)+44)
if l1==aa{b=10
goto a
}
ab= *_i32(a,uint32(l0)+48)
if l1==ab{b=11
goto a
}
ac= *_i32(a,uint32(l0)+52)
if l1==ac{b=12
goto a
}
ad= *_i32(a,uint32(l0)+56)
if l1==ad{b=13
goto a
}
ae= *_i32(a,uint32(l0)+60)
if l1==ae{b=14
goto a
}
af= *_i32(a,uint32(l0)+64)
if l1==af{b=15
goto a
}
ag= *_i32(a,uint32(l0)+68)
if l1==ag{b=16
goto a
}
ah= *_i32(a,uint32(l0)+72)
if l1==ah{b=17
goto a
}
ai= *_i32(a,uint32(l0)+76)
if l1==ai{b=18
goto a
}
aj= *_i32(a,uint32(l0)+80)
if l1==aj{b=19
goto a
}
ak= *_i32(a,uint32(l0)+84)
if l1==ak{b=20
goto a
}
al= *_i32(a,uint32(l0)+88)
if l1==al{b=21
goto a
}
f= *_i32(a,uint32(l0)+92)
am=base.B2i32(f==l1)
if f==l1{goto o
}
g=23
p:if f==l1{b=g
goto a
}
if l1==p{h=g
goto d
}
goto f
m:if l1!=o{goto n
}
b=0
goto a
o:g=22
goto p
j:switch l1{case 0:k=l1
goto e
case 1:goto q
default:}
q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(l0)+96)
if base.B2i32(l1==q)&base.B2i32(r==l1)==0{goto r
}
ao= *_i32(a,uint32(l0)+8)
if l1!=ao{c=1
goto b
}
ap= *_i32(a,uint32(l0)+12)
if l1!=ap{c=2
goto b
}
aq= *_i32(a,uint32(l0)+16)
if l1!=aq{c=3
goto b
}
ar= *_i32(a,uint32(l0)+20)
if l1!=ar{c=4
goto b
}
as= *_i32(a,uint32(l0)+24)
if l1!=as{c=5
goto b
}
at= *_i32(a,uint32(l0)+28)
if l1!=at{c=6
goto b
}
au= *_i32(a,uint32(l0)+32)
if l1!=au{c=7
goto b
}
av= *_i32(a,uint32(l0)+36)
if l1!=av{c=8
goto b
}
aw= *_i32(a,uint32(l0)+40)
if l1!=aw{c=9
goto b
}
ax= *_i32(a,uint32(l0)+44)
if l1!=ax{c=10
goto b
}
ay= *_i32(a,uint32(l0)+48)
if l1!=ay{c=11
goto b
}
az= *_i32(a,uint32(l0)+52)
if l1!=az{c=12
goto b
}
aA= *_i32(a,uint32(l0)+56)
if l1!=aA{c=13
goto b
}
aB= *_i32(a,uint32(l0)+60)
if l1!=aB{c=14
goto b
}
aC= *_i32(a,uint32(l0)+64)
if l1!=aC{c=15
goto b
}
aD= *_i32(a,uint32(l0)+68)
if l1!=aD{c=16
goto b
}
aE= *_i32(a,uint32(l0)+72)
if l1!=aE{c=17
goto b
}
aF= *_i32(a,uint32(l0)+76)
if l1!=aF{c=18
goto b
}
aG= *_i32(a,uint32(l0)+80)
if l1!=aG{c=19
goto b
}
aH= *_i32(a,uint32(l0)+84)
if l1!=aH{c=20
goto b
}
aI= *_i32(a,uint32(l0)+88)
if l1!=aI{c=21
goto b
}
aJ= *_i32(a,uint32(l0)+92)
if aJ==l1{goto g
}
c=22
goto b
q:c=12
goto b
g: *_i32(a,uint32(l2))=1
goto k
s:aK= *_i32(a,uint32(l0)+92)
if l1==aK{c=23
goto b
}
aL= *_i32(a,uint32(l0)+88)
if l1==aL{c=22
goto b
}
aM= *_i32(a,uint32(l0)+84)
if l1==aM{c=21
goto b
}
aN= *_i32(a,uint32(l0)+80)
if l1==aN{c=20
goto b
}
aO= *_i32(a,uint32(l0)+76)
if l1==aO{c=19
goto b
}
aP= *_i32(a,uint32(l0)+72)
if l1==aP{c=18
goto b
}
aQ= *_i32(a,uint32(l0)+68)
if l1==aQ{c=17
goto b
}
aR= *_i32(a,uint32(l0)+64)
if l1==aR{c=16
goto b
}
aS= *_i32(a,uint32(l0)+60)
if l1==aS{c=15
goto b
}
aT= *_i32(a,uint32(l0)+56)
if l1==aT{c=14
goto b
}
aU= *_i32(a,uint32(l0)+52)
if l1==aU{c=13
goto b
}
aV= *_i32(a,uint32(l0)+48)
if l1==aV{c=12
goto b
}
aW= *_i32(a,uint32(l0)+44)
if l1==aW{c=11
goto b
}
aX= *_i32(a,uint32(l0)+40)
if l1==aX{c=10
goto b
}
aY= *_i32(a,uint32(l0)+36)
if l1==aY{c=9
goto b
}
aZ= *_i32(a,uint32(l0)+32)
if l1==aZ{c=8
goto b
}
a0= *_i32(a,uint32(l0)+28)
if l1==a0{c=7
goto b
}
a1= *_i32(a,uint32(l0)+24)
if l1==a1{c=6
goto b
}
a2= *_i32(a,uint32(l0)+20)
if l1==a2{c=5
goto b
}
a3= *_i32(a,uint32(l0)+16)
if l1==a3{c=4
goto b
}
a4= *_i32(a,uint32(l0)+12)
if l1==a4{c=3
goto b
}
i= *_i32(a,uint32(l0)+8)
a5=base.B2i32(i==l1)
if i==l1{goto t
}
j=1
u:if i==l1{c=j
goto b
}
if l1==q{k=j
goto e
}
goto g
r:if l1!=r{goto s
}
c=24
goto b
t:j=2
goto u
}
func Fn35022(m*base.Module,l0 int32,l1 int32){a:=m.M
var ay,bZ,b,y,l,t,e,b0,az,aA,D,u,b1,b2,aB,b3 int32
var aC,b4,b5,b6,b7,b8,W,X,E,h,f,n,o,b9,q,aD int32
var aE,ca,cb,aF,cc,aG,cd,aH,aI,ce,F,aJ,cf,c,cg,Y int32
var aK,aL,aM,aN,ch,aO,z,aP,Z,aQ,aa,j,aR,ab,ac,G int32
var aS,H,A,aT,ci,aU,cj,ck,aV,cl,I,cm,aW,cn,co,aX int32
var cp,cq,cr,cs,ct,aY,cu,aZ,cv,ad,J,ae,a0,a1,a2,af int32
var cw,cx,a3,cy,cz,a4,v,ag,ah,cA,K,a5,w,a6,a7,cB int32
var cC,a8,cD,a9,ba,cE,cF,cG,cH,r,i,p,bb,cI,bc,cJ int32
var ai,bd,be,bf,cK,x,bg,bh,bi,bj,aj,ak,g,bk,L,al int32
var N,cL,bl,am,bm,bn,O,bo,cM,cN,bp,bq,br,bs,bt,P int32
var bu,bv,bw,cO,cP,cQ,s,Q,cR,bx,cS,by,an,bz,R,bA int32
var cT,cU,cV,bB,bC,bD,cW,ao,bE,cX,cY,ap,bF,cZ,d,c0 int32
var aq,bG,bH,bI,bJ,c1,bK,B,bL,ar,bM,as,k,bN,at,au int32
var S,bO,T,C,bP,c2,bQ,c3,c4,bR,c5,U,c6,bS,c7,c8 int32
var bT,c9,da,db,dc,dd,bU,de,bV,df,av,V,aw,bW,bX,bY int32
var ax,dg,dh int32
ay=0
bZ=m.G0
b=bZ-32
m.G0=b
y= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b))=y
l= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(t)+8)
b0= *_i32(a,uint32(e)+64)
if b0==1{goto F
}
aB= *_i32(a,uint32(l0)+16)
b3= *_i32(a,uint32(e)+40)
aC= *_i32(a,uint32(b3)+24)
b4= *_i32(a,uint32(e)+60)
if b4!=0{goto G
}
b5=int32(*_u8(a,uint32(t)+36))
if b5!=1{goto l
}
if uint32(l)<=uint32(y){goto l
}
b6= *_i32(a,uint32(l0)+20)
if uint32(b6)<=uint32(aB){goto l
}
b7=0
*_u8(a,uint32(t)+36)=uint8(b7)
b8=int32(*_u8(a,uint32(t)+37))
W=b8
X=2
q:E=X
h=y
f=t
n=W
o=aB
m:switch E{case 0:goto H
case 1:goto I
default:}
K=65535
a5=n&K
w=int32(*_u8(a,uint32(h)))
a6=w-33
if 93<uint32((n+223)&254){goto r
}
if 93<uint32(a6&255){goto r
}
a7=128
cB=w|a7
*_u8(a,uint32(b)+5)=uint8(cB)
cC=n^a7
*_u8(a,uint32(b)+4)=uint8(cC)
a8=h+1
*_i32(a,uint32(b))=a8
cD=Fn35162(m,aC,b+4,2)
a=m.M
r=a8
i=a5<<8|w
p=cD
g:if p<=65533{goto J
}
ai= *_i32(a,uint32(l0)+4)
if uint32(i&65535)<256{goto K
}
*_u8(a,uint32(ai)+38)=uint8(i)
bd=int32(uint32(i&65280)>>8)
be=2
L: *_u8(a,uint32(ai)+37)=uint8(bd)
*_u8(a,uint32(ai)+36)=uint8(be)
if p==65534{goto M
}
bf=12
N: *_i32(a,uint32(l1))=bf
cK= *_i32(a,uint32(b))
x=cK
h: *_i32(a,uint32(l0)+8)=x
*_i32(a,uint32(l0)+16)=o
i:m.G0=b+32
return
s:aj=bj
ak=l
g=t
t:if aj==0{goto O
}
ap=0
bF= *_i32(a,uint32(u))
if uint32(ak)<=uint32(bF){goto e
}
cZ=int32(*_u8(a,uint32(g)+36))
d= *_i32(a,uint32(g)+8)
c0= *_i32(a,uint32(d)+60)
aq=bF
bG=c0
P:bH=1
*_i32(a,uint32(u))=aq+bH
bI=int32(*_u8(a,uint32(aq)))
bJ=int32(*_i8(a,uint32(g)+36))
c1=bJ+bH
*_u8(a,uint32(g)+36)=uint8(c1)
*_u8(a,uint32(bJ+(g+37)))=uint8(bI)
bK=int32(*_i8(a,uint32(bI)+uint32(_consts[164])))
if bK==0{goto Q
}
B=bG<<5+bK
bL=0
ar=74
bM=bL
as=bL
R:k=(ar+as)>>1
if k==bM{T=ap
goto n
}
bN= *_i32(a,uint32(k<<2)+uint32(_consts[165]))
if bN<=B{goto S
}
at=k
au=as
T:if at!=au{ar=at
bM=k
as=au
goto R
}
T=ap
n: *_i32(a,uint32(d)+60)=T
j: *_i32(a,uint32(l1))=18
U:av=int32(*_i8(a,uint32(g)+36))
if av<2{goto e
}
V=base.I32_extend8_s(av-cZ)
aw=base.I32_extend8_s(av-1)
if aw<=V{goto V
}
bW=V-aw
*_u8(a,uint32(g)+254)=uint8(bW)
bX=0
bY=bX-base.I32_extend8_s(bW)
if bY==bX{ax=V
goto u
}
base.MemoryCopy(m,g+222,g+38,bY)
ax=V
u:dg=1
*_u8(a,uint32(g)+36)=uint8(dg)
dh= *_i32(a,uint32(u))
*_i32(a,uint32(u))=dh-ax
e:aj=0
goto t
G:W=ay
X=1
goto q
l:W=ay
X=0
goto q
W:bj=1
goto s
F:az=28
aA=int32(*_u16(a,uint32(l0)))
if uint32(az)<=uint32(aA){goto X
}
D=aA
Y:if D!=0{goto Z
}
aa:u=l0+8
*_u16(a,uint32(b)+4)=uint16(D)
b1= *_i32(a,uint32(e)+40)
*_i32(a,uint32(b)+8)=b1
b2= *_i32(a,uint32(e)+60)
if b2!=0{goto W
}
bj=0
goto s
X:D=az
goto Y
Z:base.MemoryCopy(m,b+4,l0,D)
goto aa
v:E=0
h=bg
n=bh
o=bi
goto m
ab: *_i32(a,uint32(l1))=15
x=h
goto h
ac:if ag<0{r=v
i=ah
p=65535
goto g
}
cH=Fn35162(m,aC,q,1)
a=m.M
r=v
i=ah
p=cH
goto g
ad:cE= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(cE)+37)=uint8(ag)
cF= *_i32(a,uint32(l0)+4)
cG=1
*_u8(a,uint32(cF)+36)=uint8(cG)
x=v
goto h
ae:cz=0
*_u8(a,uint32(e)+68)=uint8(cz)
a4=1
v=q+a4
*_i32(a,uint32(b))=v
ag=base.I32_extend8_s(aD)
ah=ag&255
cA=int32(*_u8(a,uint32(e)+52))
if cA!=a4{goto ac
}
if uint32(l)<=uint32(v){goto ad
}
E=2
h=v
n=ah
goto m
I:F=0
*_u8(a,uint32(e)+68)=uint8(F)
aJ= *_i32(a,uint32(b))
if uint32(l)<=uint32(aJ){goto f
}
cf=int32(*_u8(a,uint32(f)+36))
c= *_i32(a,uint32(f)+8)
cg= *_i32(a,uint32(c)+60)
Y=aJ
aK=cg
af:aL=1
*_i32(a,uint32(b))=Y+aL
aM=int32(*_u8(a,uint32(Y)))
aN=int32(*_i8(a,uint32(f)+36))
ch=aN+aL
*_u8(a,uint32(f)+36)=uint8(ch)
*_u8(a,uint32(aN+(f+37)))=uint8(aM)
aO=int32(*_i8(a,uint32(aM)+uint32(_consts[164])))
if aO==0{goto ag
}
z=aK<<5+aO
aP=0
Z=74
aQ=aP
aa=aP
ah:j=(Z+aa)>>1
if j==aQ{H=F
goto o
}
aR= *_i32(a,uint32(j<<2)+uint32(_consts[165]))
if aR<=z{goto ai
}
ab=j
ac=aa
aj:if ab!=ac{Z=ab
aQ=j
aa=ac
goto ah
}
H=F
o: *_i32(a,uint32(c)+60)=H
k: *_i32(a,uint32(l1))=18
ak:ad=int32(*_i8(a,uint32(f)+36))
if ad<2{goto f
}
J=base.I32_extend8_s(ad-cf)
ae=base.I32_extend8_s(ad-1)
if ae<=J{goto al
}
a0=J-ae
*_u8(a,uint32(f)+254)=uint8(a0)
a1=0
a2=a1-base.I32_extend8_s(a0)
if a2==a1{af=J
goto w
}
base.MemoryCopy(m,f+222,f+38,a2)
af=J
w:cw=1
*_u8(a,uint32(f)+36)=uint8(cw)
cx= *_i32(a,uint32(b))
*_i32(a,uint32(b))=cx-af
f:a3= *_i32(a,uint32(b))
cy= *_i32(a,uint32(l1))
if cy<=0{bg=a3
bh=n
bi=o
goto v
}
x=a3
goto h
H:if uint32(l)<=uint32(h){x=h
goto h
}
b9= *_i32(a,uint32(l0)+20)
q=h
am:if uint32(b9)<=uint32(o){goto ab
}
aD=int32(*_u8(a,uint32(q)))
switch aD-14{case 0:goto an
case 1:goto ao
default:goto ae
case 13:}
*_i32(a,uint32(b))=q
ce= *_i32(a,uint32(l0)+4)
E=1
f=ce
goto m
ap:x=l
goto h
x:aI=q+1
if aI!=l{q=aI
goto am
}
goto ap
an:aH=1
*_u8(a,uint32(e)+68)=uint8(aH)
*_u8(a,uint32(e)+52)=uint8(aH)
goto x
ao:aE=0
*_u8(a,uint32(e)+52)=uint8(aE)
ca=int32(*_u8(a,uint32(e)+68))
if ca==aE{goto x
}
*_i32(a,uint32(l1))=18
cb=0
*_u8(a,uint32(e)+68)=uint8(cb)
aF= *_i32(a,uint32(l0)+4)
cc=15
*_u8(a,uint32(aF)+37)=uint8(cc)
*_i32(a,uint32(aF)+256)=2
*_i32(a,uint32(l0)+16)=o
aG=1
*_i32(a,uint32(l0)+8)=q+aG
cd= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(cd)+36)=uint8(aG)
goto i
y:switch int32(0){case 0:goto aq
case 1:goto ar
default:}
A=int32(*_u8(a,uint32(j)+uint32(_consts[166])))
aT=base.I32_extend8_s(A)
switch A-1{case 0,1:goto as
case 2,3,4,5,6,7,8,9,10,11,12,13,14:goto at
case 15:goto au
default:}
if A==255{goto c
}
at:ct= *_i32(a,uint32(c)+64)
aY=1
cu=int32(*_u16(a,uint32(ct<<(uint(aY)%32))+uint32(_consts[167])))
if int32(uint32(cu)>>(uint(aT)%32))&aY==0{goto c
}
*_u8(a,uint32(c)+48)=uint8(A)
a:aZ= *_i32(a,uint32(l1))
if aZ<=0{goto av
}
switch aZ-18{case 0:goto ak
case 1:goto z
default:goto f
}
aw: *_i32(a,uint32(c)+60)=0
goto y
ax: *_i32(a,uint32(c)+60)=z
if G==0{goto f
}
if G==255{goto k
}
goto y
ay:H=z
goto o
ag:H=F
goto o
az:G=int32(*_u8(a,uint32(j)+uint32(_consts[168])))
if uint32(G-1)<2{goto aw
}
if G!=255{goto aA
}
goto ay
ai:if z<=aR{goto az
}
ab=Z
ac=j
goto aj
aA:aS= *_i32(a,uint32(b))
if uint32(l)<=uint32(aS){goto ax
}
Y=aS
aK=z
goto af
z: *_i32(a,uint32(f)+256)=0
goto f
c: *_i32(a,uint32(l1))=19
goto z
aq:if j!=48{goto c
}
goto a
ar:I=int32(*_u8(a,uint32(j)+uint32(_consts[169])))
switch I-1{case 0,32:goto A
case 1:goto aB
case 2,3,4,5,6,7,8,9,10,11,12,13,14,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31:goto aC
case 15:goto aD
case 16:goto aE
case 33:goto aF
default:}
if I==255{goto c
}
aC:cs= *_i32(a,uint32(c)+64)
if cs==0{goto c
}
*_u8(a,uint32(c)+51)=uint8(I)
goto a
as:ck= *_i32(a,uint32(c)+64)
aV=1
cl=int32(*_u16(a,uint32(ck<<(uint(aV)%32))+uint32(_consts[167])))
if int32(uint32(cl)>>(uint(aT)%32))&aV==0{goto c
}
*_u8(a,uint32(c)+50)=uint8(A)
goto a
au:ci=int32(*_u8(a,uint32(c)+50))
if ci==0{goto k
}
aU=int32(*_i8(a,uint32(c)+52))
if aU<=1{goto aG
}
aH:cj=2
*_u8(a,uint32(c)+52)=uint8(cj)
goto a
aG: *_u8(a,uint32(c)+53)=uint8(aU)
goto aH
aF:cr=34
*_u8(a,uint32(c)+50)=uint8(cr)
goto a
A: *_u8(a,uint32(c)+49)=uint8(I)
goto a
aB:cq= *_i32(a,uint32(c)+64)
if cq==0{goto c
}
goto A
aE:co=int32(*_u8(a,uint32(c)+51))
if co==0{goto k
}
aX=int32(*_i8(a,uint32(c)+52))
if aX<=1{goto aI
}
aJ:cp=3
*_u8(a,uint32(c)+52)=uint8(cp)
goto a
aD:cm=int32(*_u8(a,uint32(c)+50))
if cm==0{goto k
}
aW=int32(*_i8(a,uint32(c)+52))
if aW<=1{goto aK
}
aL:cn=2
*_u8(a,uint32(c)+52)=uint8(cn)
goto a
aK: *_u8(a,uint32(c)+53)=uint8(aW)
goto aL
aI: *_u8(a,uint32(c)+53)=uint8(aX)
goto aJ
av:cv=0
*_u8(a,uint32(f)+36)=uint8(cv)
goto f
al:af=ae
goto w
r:if uint32(a6&255)<94{r=h
i=n
p=K
goto g
}
if int32(1)<<(uint(w)%32)&134266880!=0{goto aM
}
a9=0
aN:if a9!=0{r=h
i=n
p=K
goto g
}
ba=h+1
*_i32(a,uint32(b))=ba
r=ba
i=a5<<8|w
p=K
goto g
aM:a9=base.B2i32(uint32(w)<=31)
goto aN
J:bb= *_i32(a,uint32(l0)+24)
if bb!=0{goto aO
}
aP: *_u16(a,uint32(o))=uint16(p)
bg=r
bh=i
bi=o+2
goto v
aO:cI= *_i32(a,uint32(l0)+16)
if uint32(i&65535)<256{goto aQ
}
bc= -2
aR:cJ= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(bb+(o-cI)<<1))=bc+r-cJ
goto aP
aQ:bc= -1
goto aR
K:bd=i
be=1
goto L
M:bf=10
goto N
O:bk= *_i32(a,uint32(l1))
if 0<bk{goto i
}
L= *_i32(a,uint32(l0)+8)
al= *_i32(a,uint32(l0)+12)
if uint32(al)<=uint32(L){goto i
}
*_i32(a,uint32(b)+12)=L
N=L
aS:cL=int32(*_u8(a,uint32(N)))
if cL==27{am=N
goto aT
}
bl=N+1
if bl!=al{N=bl
goto aS
}
am=al
aT: *_i32(a,uint32(b)+16)=am
if am==L{ao=bk
goto B
}
bm= *_i32(a,uint32(b)+8)
bn= *_i32(a,uint32(l0)+4)
O=int32(*_i8(a,uint32(bn)+36))
if 0<O{goto aU
}
bp=O
aV: *_u8(a,uint32(bm)+36)=uint8(bp)
Fn35159(m,b+4,l1)
a=m.M
bq= *_i32(a,uint32(l0)+24)
if bq==0{goto p
}
br= *_i32(a,uint32(u))
if y==br{goto p
}
bs= *_i32(a,uint32(l0)+16)
bt= *_i32(a,uint32(b)+20)
if uint32(bt)<=uint32(bs){goto p
}
P=bq
bu=bs
aW:bv= *_i32(a,uint32(P))
if 0<=bv{goto aX
}
aY:bw=bu+2
if uint32(bw)<uint32(bt){P=P+4
bu=bw
goto aW
}
p:cO= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+8)=cO
cP= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l0)+16)=cP
cQ= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l0)+24)=cQ
s= *_i32(a,uint32(b)+8)
Q=int32(*_i8(a,uint32(s)+36))
if 0<Q{goto aZ
}
by=Q
a0:an= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(an)+36)=uint8(by)
bz= *_i32(a,uint32(l1))
if bz!=15{ao=bz
goto B
}
R=int32(*_i8(a,uint32(s)+65))
if R<=0{goto a1
}
if R!=0{goto a2
}
a3:cT= *_i32(a,uint32(l0)+4)
cU=int32(*_u8(a,uint32(s)+65))
cV= *_i32(a,uint32(l1))
bB=cU
bC=cT
bD=cV
a4: *_u8(a,uint32(bC)+65)=uint8(bB)
cW=0
*_u8(a,uint32(s)+65)=uint8(cW)
ao=bD
B:if 0<ao{goto i
}
bE= *_i32(a,uint32(l0)+12)
cX= *_i32(a,uint32(l0)+8)
if bE==cX{goto i
}
cY= *_i32(a,uint32(l0)+4)
aj=1
ak=bE
g=cY
goto t
aU:if O!=0{goto a5
}
a6:cM= *_i32(a,uint32(l0)+4)
cN=int32(*_u8(a,uint32(cM)+36))
bp=cN
goto aV
a5:bo=37
base.MemoryCopy(m,bm+bo,bn+bo,O)
goto a6
aX: *_i32(a,uint32(P))=bv+(br-y)
goto aY
aZ:if Q!=0{goto a7
}
a8:cS=int32(*_u8(a,uint32(s)+36))
by=cS
goto a0
a7:cR= *_i32(a,uint32(l0)+4)
bx=37
base.MemoryCopy(m,cR+bx,s+bx,Q)
goto a8
a1:bB=R
bC=an
bD=15
goto a4
a2:bA=116
base.MemoryCopy(m,an+bA,s+bA,R)
goto a3
C:switch int32(0){case 0:goto a9
case 1:goto ba
default:}
C=int32(*_u8(a,uint32(k)+uint32(_consts[166])))
bP=base.I32_extend8_s(C)
switch C-1{case 0,1:goto bb
case 2,3,4,5,6,7,8,9,10,11,12,13,14:goto bc
case 15:goto bd
default:}
if C==255{goto d
}
bc:dd= *_i32(a,uint32(d)+64)
bU=1
de=int32(*_u16(a,uint32(dd<<(uint(bU)%32))+uint32(_consts[167])))
if int32(uint32(de)>>(uint(bP)%32))&bU==0{goto d
}
*_u8(a,uint32(d)+48)=uint8(C)
b:bV= *_i32(a,uint32(l1))
if bV<=0{goto be
}
switch bV-18{case 0:goto U
case 1:goto D
default:goto e
}
bf: *_i32(a,uint32(d)+60)=0
goto C
bg: *_i32(a,uint32(d)+60)=B
if S==0{goto e
}
if S==255{goto j
}
goto C
bh:T=B
goto n
Q:T=ap
goto n
bi:S=int32(*_u8(a,uint32(k)+uint32(_consts[168])))
if uint32(S-1)<2{goto bf
}
if S!=255{goto bj
}
goto bh
S:if B<=bN{goto bi
}
at=ar
au=k
goto T
bj:bO= *_i32(a,uint32(u))
if uint32(ak)<=uint32(bO){goto bg
}
aq=bO
bG=B
goto P
D: *_i32(a,uint32(g)+256)=0
goto e
d: *_i32(a,uint32(l1))=19
goto D
a9:if k!=48{goto d
}
goto b
ba:U=int32(*_u8(a,uint32(k)+uint32(_consts[169])))
switch U-1{case 0,32:goto E
case 1:goto bk
case 2,3,4,5,6,7,8,9,10,11,12,13,14,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31:goto bl
case 15:goto bm
case 16:goto bn
case 33:goto bo
default:}
if U==255{goto d
}
bl:dc= *_i32(a,uint32(d)+64)
if dc==0{goto d
}
*_u8(a,uint32(d)+51)=uint8(U)
goto b
bb:c4= *_i32(a,uint32(d)+64)
bR=1
c5=int32(*_u16(a,uint32(c4<<(uint(bR)%32))+uint32(_consts[167])))
if int32(uint32(c5)>>(uint(bP)%32))&bR==0{goto d
}
*_u8(a,uint32(d)+50)=uint8(C)
goto b
bd:c2=int32(*_u8(a,uint32(d)+50))
if c2==0{goto j
}
bQ=int32(*_i8(a,uint32(d)+52))
if bQ<=1{goto bp
}
bq:c3=2
*_u8(a,uint32(d)+52)=uint8(c3)
goto b
bp: *_u8(a,uint32(d)+53)=uint8(bQ)
goto bq
bo:db=34
*_u8(a,uint32(d)+50)=uint8(db)
goto b
E: *_u8(a,uint32(d)+49)=uint8(U)
goto b
bk:da= *_i32(a,uint32(d)+64)
if da==0{goto d
}
goto E
bn:c8=int32(*_u8(a,uint32(d)+51))
if c8==0{goto j
}
bT=int32(*_i8(a,uint32(d)+52))
if bT<=1{goto br
}
bs:c9=3
*_u8(a,uint32(d)+52)=uint8(c9)
goto b
bm:c6=int32(*_u8(a,uint32(d)+50))
if c6==0{goto j
}
bS=int32(*_i8(a,uint32(d)+52))
if bS<=1{goto bt
}
bu:c7=2
*_u8(a,uint32(d)+52)=uint8(c7)
goto b
bt: *_u8(a,uint32(d)+53)=uint8(bS)
goto bu
br: *_u8(a,uint32(d)+53)=uint8(bT)
goto bs
be:df=0
*_u8(a,uint32(g)+36)=uint8(df)
goto e
V:ax=aw
goto u
}
func Fn37202(m*base.Module,l0 int32,l1 int32){a:=m.M
var bC,cv,h,F,x,i,q,bD,U,cw,bE,cx,bF,cy,cz,ae int32
var cA,cB,cC,cD,bG,cE,cF,cG,cH,c,cI,y,af,cJ,ag,ah int32
var ai,bH,cK,cL,aj,ak,al,cM,am,an,ao,bI,cN,cO,ap,aq int32
var G,ar,cP,z,as,cQ,at,au,av,bJ,cR,cS,aw,ax,ay,cT int32
var az,aA,aB,bK,cU,cV,aC,aD,H,aE,cW,cX,cY,cZ,bL,aF int32
var I,j,c0,c1,r,bM,V,c2,bN,c3,bO,c4,c5,aG,c6,c7 int32
var c8,c9,bP,da,db,dc,dd,b,de,d,W,df,bQ,bR,dg,dh int32
var bS,k,s,bT,X,di,bU,dj,bV,dk,dl,aH,dm,dn,do,dp int32
var bW,dq,dr,ds,dt,J,du,bX,g,dv,bY,l,t,bZ,Y,dw int32
var b0,dx,b1,dy,dz,aI,dA,dB,dC,dD,b2,dE,dF,dG,dH,K int32
var dI,b3,b4,dJ,b5,n,u,b6,Z,dK,b7,dL,b8,dM,dN,aJ int32
var dO,dP,dQ,dR,b9,dS,dT,dU,dV,L,aa,ab,e,A,dW,B int32
var aK,dX,aL,aM,aN,ca,dY,dZ,aO,aP,aQ,d0,aR,aS,aT,cb int32
var d1,d2,aU,aV,N,aW,d3,C,aX,d4,aY,aZ,a0,cc,d5,d6 int32
var a1,a2,a3,d7,a4,a5,a6,cd,d8,d9,a7,a8,O,a9,f,P int32
var ea,D,ba,eb,bb,bc,bd,ce,ec,ed,be,bf,bg,ee,bh,bi int32
var bj,cf,ef,eg,bk,bl,Q,bm,eh,E,bn,ei,bo,bp,bq,cg int32
var ej,ek,br,bs,bt,el,bu,bv,bw,ch,em,en,bx,by,R,bz int32
var ci,eo,cj,o,v,ck,ac,ep,cl,eq,cm,er,es,bA,et,eu int32
var ev,ew,cn,ex,ey,ez,eA,S,eB,eC,co,cp,eD,cq,p,w int32
var cr,ad,eE,cs,eF,ct,eG,eH,bB,eI,eJ,eK,eL,cu,eM,eN int32
var eO,eP,T int32
_,_,_,_,_,_=cI,cP,dW,d3,ea,eh
bC=0
cv=m.G0
h=cv-16
m.G0=h
*_i32(a,uint32(l1)+uint32(_consts[170]))=bC
*_i64(a,uint32(l1))=0
F=l1+4
x=bC
aa:i=l0+x
q=h+12
if i==0{goto E
}
if q==0{goto E
}
bD=int32(*_i8(a,uint32(i)))
U=bD&255
if bD<0{goto ab
}
*_i32(a,uint32(q))=1
c=U
q:if c<=255{goto ac
}
cI=24055140
y=0
if uint32(c)<=65535{goto ad
}
al= *(*int32)(unsafe.Add(a,_consts[171]))
if al==0{G=y
goto r
}
if al<=0{G=y
goto r
}
cM= *(*int32)(unsafe.Add(a,_consts[172]))
am=al-1
an=y
ae:ao=int32(uint32(am+an)>>1)
bI=cM+ao<<3
cN= *_i32(a,uint32(bI))
if uint32(c)<uint32(cN){goto af
}
cO= *_i32(a,uint32(bI)+4)
if uint32(c)<=uint32(cO){goto ag
}
ap=am
aq=ao+1
ah:if aq<=ap{am=ap
an=aq
goto ae
}
ai:G=0
r:ar=G
F:if ar!=0{goto d
}
if c==12295{goto d
}
if uint32(c-19968)<20902{goto d
}
if uint32(c-12321)<9{goto d
}
cP=24055624
z=0
if uint32(c)<=65535{goto aj
}
ay= *(*int32)(unsafe.Add(a,_consts[173]))
if ay==0{H=z
goto s
}
if ay<=0{H=z
goto s
}
cT= *(*int32)(unsafe.Add(a,_consts[174]))
az=ay-1
aA=z
ak:aB=int32(uint32(az+aA)>>1)
bK=cT+aB<<3
cU= *_i32(a,uint32(bK))
if uint32(c)<uint32(cU){goto al
}
cV= *_i32(a,uint32(bK)+4)
if uint32(c)<=uint32(cV){goto am
}
aC=az
aD=aB+1
an:if aD<=aC{az=aC
aA=aD
goto ak
}
ao:H=0
s:aE=H
G:if aE!=0{goto d
}
ap:cW=int32(*_u8(a,uint32(i)))
if cW==0{goto d
}
cX= *_i32(a,uint32(h)+12)
x=cX+x
goto aa
aq:if 0<x{goto ar
}
as:bL=0
*_i32(a,uint32(l1)+uint32(_consts[175]))=bL
aF=bL
I=x
at:j=l0+I
c0=int32(*_u8(a,uint32(j)))
if c0==0{goto H
}
if 0<aF{goto au
}
av:r=h+12
if j==0{goto I
}
if r==0{goto I
}
bM=int32(*_i8(a,uint32(j)))
V=bM&255
if bM<0{goto aw
}
*_i32(a,uint32(r))=1
b=V
t:if b<=2917{goto ax
}
if b<=3429{goto ay
}
if b<=3791{goto az
}
if uint32(b-3872)<2{goto a
}
if 1<uint32(b-3792){goto g
}
a:de= *_i32(a,uint32(l1)+uint32(_consts[175]))
*_i32(a,uint32(F+de*12)+8)=1
d=b
W=I
aA:if d<=2917{goto aB
}
if d<=3429{goto aC
}
if d<=3791{goto aD
}
if d==3872{goto b
}
if d!=3792{goto h
}
b:df= *_i32(a,uint32(l1)+uint32(_consts[175]))
bQ=12
bR=F+df*bQ
dg= *_i32(a,uint32(bR)+8)
*_i32(a,uint32(bR)+8)=dg+1
dh= *_i32(a,uint32(h)+12)
bS=dh+W
k=l0+bS
s=h+bQ
if k==0{goto J
}
if s==0{goto J
}
bT=int32(*_i8(a,uint32(k)))
X=bT&255
if bT<0{goto aE
}
*_i32(a,uint32(s))=1
J=X
u:d=J
W=bS
goto aA
d:goto aq
K:c= -1
goto q
j: *_i32(a,uint32(q))=0
goto K
E:if q==0{goto K
}
goto j
ab:cw=int32(*_i8(a,uint32(i)+1))
if-65<cw{goto j
}
bE=224
if U&bE!=bE{*_i32(a,uint32(q))=2
cG=int32(*_u8(a,uint32(i)+1))
cH=int32(*_u8(a,uint32(i)))
c=cG&63|cH&31<<6
goto q
}
cx=int32(*_i8(a,uint32(i)+2))
if-65<cx{goto j
}
bF=240
if U&bF!=bF{*_i32(a,uint32(q))=3
cD=int32(*_u8(a,uint32(i)+2))
bG=63
cE=int32(*_u8(a,uint32(i)+1))
cF=int32(*_u8(a,uint32(i)))
c=cD&bG|(cE&bG<<6|cF&15<<12)
goto q
}
if U&248!=240{goto j
}
cy=int32(*_i8(a,uint32(i)+3))
if-65<cy{goto j
}
*_i32(a,uint32(q))=4
cz=int32(*_u8(a,uint32(i)+3))
ae=63
cA=int32(*_u8(a,uint32(i)+1))
cB=int32(*_u8(a,uint32(i)))
cC=int32(*_u8(a,uint32(i)+2))
c=cz&ae|(cA&ae<<12|cB&7<<18|cC&ae<<6)
goto q
ac:if uint32(c-192)<23{goto d
}
if uint32(c&-33-65)<26{goto d
}
if 247<c{goto d
}
if uint32(c-216)<31{goto d
}
if 10<=uint32(c-48){goto ap
}
goto d
ad:af= *(*int32)(unsafe.Add(a,_consts[176]))
if af==0{G=y
goto r
}
if af<=0{G=y
goto r
}
cJ= *(*int32)(unsafe.Add(a,_consts[177]))
ag=af-1
ah=y
aF:ai=int32(uint32(ag+ah)>>1)
bH=cJ+ai<<2
cK=int32(*_u16(a,uint32(bH)))
if c<cK{goto aG
}
cL=int32(*_u16(a,uint32(bH)+2))
if uint32(c&65535)<=uint32(cL){goto aH
}
aj=ag
ak=ai+1
aI:if ak<=aj{ag=aj
ah=ak
goto aF
}
goto ai
aG:aj=ai-1
ak=ah
goto aI
aH:ar=1
goto F
af:ap=ao-1
aq=an
goto ah
ag:ar=1
goto F
aj:as= *(*int32)(unsafe.Add(a,_consts[178]))
if as==0{H=z
goto s
}
if as<=0{H=z
goto s
}
cQ= *(*int32)(unsafe.Add(a,_consts[179]))
at=as-1
au=z
aJ:av=int32(uint32(at+au)>>1)
bJ=cQ+av<<2
cR=int32(*_u16(a,uint32(bJ)))
if c<cR{goto aK
}
cS=int32(*_u16(a,uint32(bJ)+2))
if uint32(c&65535)<=uint32(cS){goto aL
}
aw=at
ax=av+1
aM:if ax<=aw{at=aw
au=ax
goto aJ
}
goto ao
aK:aw=av-1
ax=au
goto aM
aL:aE=1
goto G
al:aC=aB-1
aD=aA
goto an
am:aE=1
goto G
ar:cY=Fn15577(m,l0,x)
a=m.M
cZ=m.ExcPending
if cZ==0{*_i32(a,uint32(l1))=cY
goto as
}
aN:return
aO:m.G0=h+16
return
H:goto aO
au:c1= *_i32(a,uint32(l1)+uint32(_consts[170]))
*_i32(a,uint32(l1)+uint32(_consts[170]))=0
*_i32(a,uint32(F+aF*12))=c1
goto av
v:e=aa
A=ab
aP:if e<=255{goto aQ
}
dW=24055140
B=0
if uint32(e)<=65535{goto aR
}
aQ= *(*int32)(unsafe.Add(a,_consts[171]))
if aQ==0{N=B
goto w
}
if aQ<=0{N=B
goto w
}
d0= *(*int32)(unsafe.Add(a,_consts[172]))
aR=aQ-1
aS=B
aS:aT=int32(uint32(aR+aS)>>1)
cb=d0+aT<<3
d1= *_i32(a,uint32(cb))
if uint32(e)<uint32(d1){goto aT
}
d2= *_i32(a,uint32(cb)+4)
if uint32(e)<=uint32(d2){goto aU
}
aU=aR
aV=aT+1
aV:if aV<=aU{aR=aU
aS=aV
goto aS
}
aW:N=0
w:aW=N
L:if aW!=0{goto e
}
if e==12295{goto e
}
if uint32(e-19968)<20902{goto e
}
if uint32(e-12321)<9{goto e
}
d3=24055624
C=0
if uint32(e)<=65535{goto aX
}
a3= *(*int32)(unsafe.Add(a,_consts[173]))
if a3==0{O=C
goto x
}
if a3<=0{O=C
goto x
}
d7= *(*int32)(unsafe.Add(a,_consts[174]))
a4=a3-1
a5=C
aY:a6=int32(uint32(a4+a5)>>1)
cd=d7+a6<<3
d8= *_i32(a,uint32(cd))
if uint32(e)<uint32(d8){goto aZ
}
d9= *_i32(a,uint32(cd)+4)
if uint32(e)<=uint32(d9){goto a0
}
a7=a4
a8=a6+1
a1:if a8<=a7{a4=a7
a5=a8
goto aY
}
a2:O=0
x:a9=O
M:if a9!=0{goto e
}
a3:f=e
P=A
a4:if f<=255{goto a5
}
ea=24055140
D=0
if uint32(f)<=65535{goto a6
}
bg= *(*int32)(unsafe.Add(a,_consts[171]))
if bg==0{Q=D
goto y
}
if bg<=0{Q=D
goto y
}
ee= *(*int32)(unsafe.Add(a,_consts[172]))
bh=bg-1
bi=D
a7:bj=int32(uint32(bh+bi)>>1)
cf=ee+bj<<3
ef= *_i32(a,uint32(cf))
if uint32(f)<uint32(ef){goto a8
}
eg= *_i32(a,uint32(cf)+4)
if uint32(f)<=uint32(eg){goto a9
}
bk=bh
bl=bj+1
ba:if bl<=bk{bh=bk
bi=bl
goto a7
}
bb:Q=0
y:bm=Q
N:if bm!=0{goto f
}
if f==12295{goto f
}
if uint32(f-19968)<20902{goto f
}
if uint32(f-12321)<9{goto f
}
eh=24055624
E=0
if uint32(f)<=65535{goto bc
}
bt= *(*int32)(unsafe.Add(a,_consts[173]))
if bt==0{R=E
goto z
}
if bt<=0{R=E
goto z
}
el= *(*int32)(unsafe.Add(a,_consts[174]))
bu=bt-1
bv=E
bd:bw=int32(uint32(bu+bv)>>1)
ch=el+bw<<3
em= *_i32(a,uint32(ch))
if uint32(f)<uint32(em){goto be
}
en= *_i32(a,uint32(ch)+4)
if uint32(f)<=uint32(en){goto bf
}
bx=bu
by=bw+1
bg:if by<=bx{bu=bx
bv=by
goto bd
}
bh:R=0
z:bz=R
O:ci=base.B2i32(bz!=0)
bi:if f==0{goto f
}
if ci!=0{goto f
}
eo= *_i32(a,uint32(h)+12)
cj=eo+P
o=l0+cj
v=h+12
if o==0{goto P
}
if v==0{goto P
}
ck=int32(*_i8(a,uint32(o)))
ac=ck&255
if ck<0{goto bj
}
*_i32(a,uint32(v))=1
S=ac
A:f=S
P=cj
goto a4
g:dI= *_i32(a,uint32(l1)+uint32(_consts[175]))
b3=F+dI*12
b4=base.I32_rotl(b-65,int32(29))
if 5<uint32(b4){goto Q
}
if int32(1)<<(uint(b4)%32)&51==0{goto Q
}
*_i32(a,uint32(b3)+4)=b
dJ= *_i32(a,uint32(h)+12)
b5=dJ+I
n=l0+b5
u=h+12
if n==0{goto R
}
if u==0{goto R
}
b6=int32(*_i8(a,uint32(n)))
Z=b6&255
if b6<0{goto bk
}
*_i32(a,uint32(u))=1
L=Z
B:aa=L
ab=b5
goto v
S:b= -1
goto t
k: *_i32(a,uint32(r))=0
goto S
I:if r==0{goto S
}
goto k
aw:c2=int32(*_i8(a,uint32(j)+1))
if-65<c2{goto k
}
bN=224
if V&bN!=bN{*_i32(a,uint32(r))=2
dc=int32(*_u8(a,uint32(j)+1))
dd=int32(*_u8(a,uint32(j)))
b=dc&63|dd&31<<6
goto t
}
c3=int32(*_i8(a,uint32(j)+2))
if-65<c3{goto k
}
bO=240
if V&bO!=bO{*_i32(a,uint32(r))=3
c9=int32(*_u8(a,uint32(j)+2))
bP=63
da=int32(*_u8(a,uint32(j)+1))
db=int32(*_u8(a,uint32(j)))
b=c9&bP|(da&bP<<6|db&15<<12)
goto t
}
if V&248!=240{goto k
}
c4=int32(*_i8(a,uint32(j)+3))
if-65<c4{goto k
}
*_i32(a,uint32(r))=4
c5=int32(*_u8(a,uint32(j)+3))
aG=63
c6=int32(*_u8(a,uint32(j)+1))
c7=int32(*_u8(a,uint32(j)))
c8=int32(*_u8(a,uint32(j)+2))
b=c5&aG|(c6&aG<<12|c7&7<<18|c8&aG<<6)
goto t
ax:if b<=2405{goto bl
}
if b<=2661{goto bm
}
if uint32(b-2662)<2{goto a
}
if 2<=uint32(b-2790){goto g
}
goto a
bl:if uint32(b-48)<2{goto a
}
if uint32(b-1632)<2{goto a
}
if 2<=uint32(b-1776){goto g
}
goto a
bm:if uint32(b-2406)<2{goto a
}
if 2<=uint32(b-2534){goto g
}
goto a
ay:if uint32(b-2918)<2{goto a
}
if uint32(b-3174)<2{goto a
}
if 2<=uint32(b-3302){goto g
}
goto a
az:if uint32(b-3430)<2{goto a
}
if uint32(b-3664)<2{goto a
}
goto g
bn:du= *_i32(a,uint32(l1)+uint32(_consts[175]))
bX=F+du*12
g=d-1
if g<=2917{goto bo
}
if g<=3429{goto bp
}
if g<=3791{goto bq
}
if g==3872{goto c
}
if g!=3792{goto i
}
c: *_i32(a,uint32(bX)+4)=g
dv= *_i32(a,uint32(h)+12)
bY=dv+W
l=l0+bY
t=h+12
if l==0{goto T
}
if t==0{goto T
}
bZ=int32(*_i8(a,uint32(l)))
Y=bZ&255
if bZ<0{goto br
}
*_i32(a,uint32(t))=1
K=Y
C:aa=K
ab=bY
goto v
h:goto bn
aB:if d<=2405{goto bs
}
if d<=2661{goto bt
}
if d==2662{goto b
}
if d!=2790{goto h
}
goto b
bs:if d==48{goto b
}
if d==1632{goto b
}
if d!=1776{goto h
}
goto b
bt:if d==2406{goto b
}
if d!=2534{goto h
}
goto b
aC:if d==2918{goto b
}
if d==3174{goto b
}
if d!=3302{goto h
}
goto b
aD:if d==3430{goto b
}
if d==3664{goto b
}
goto h
U:J= -1
goto u
l: *_i32(a,uint32(s))=0
goto U
J:if s==0{goto U
}
goto l
aE:di=int32(*_i8(a,uint32(k)+1))
if-65<di{goto l
}
bU=224
if X&bU!=bU{*_i32(a,uint32(s))=2
ds=int32(*_u8(a,uint32(k)+1))
dt=int32(*_u8(a,uint32(k)))
J=ds&63|dt&31<<6
goto u
}
dj=int32(*_i8(a,uint32(k)+2))
if-65<dj{goto l
}
bV=240
if X&bV!=bV{*_i32(a,uint32(s))=3
dp=int32(*_u8(a,uint32(k)+2))
bW=63
dq=int32(*_u8(a,uint32(k)+1))
dr=int32(*_u8(a,uint32(k)))
J=dp&bW|(dq&bW<<6|dr&15<<12)
goto u
}
if X&248!=240{goto l
}
dk=int32(*_i8(a,uint32(k)+3))
if-65<dk{goto l
}
*_i32(a,uint32(s))=4
dl=int32(*_u8(a,uint32(k)+3))
aH=63
dm=int32(*_u8(a,uint32(k)+1))
dn=int32(*_u8(a,uint32(k)))
do=int32(*_u8(a,uint32(k)+2))
J=dl&aH|(dm&aH<<12|dn&7<<18|do&aH<<6)
goto u
i: *_i64(a,uint32(bX)+4)=4294967344
aa=d
ab=W
goto v
bo:if g<=2405{goto bu
}
if g<=2661{goto bv
}
if g==2662{goto c
}
if g!=2790{goto i
}
goto c
bu:if g==48{goto c
}
if g==1632{goto c
}
if g!=1776{goto i
}
goto c
bv:if g==2406{goto c
}
if g!=2534{goto i
}
goto c
bp:if g==2918{goto c
}
if g==3174{goto c
}
if g!=3302{goto i
}
goto c
bq:if g==3430{goto c
}
if g==3664{goto c
}
goto i
V:K= -1
goto C
m: *_i32(a,uint32(t))=0
goto V
T:if t==0{goto V
}
goto m
br:dw=int32(*_i8(a,uint32(l)+1))
if-65<dw{goto m
}
b0=224
if Y&b0!=b0{*_i32(a,uint32(t))=2
dG=int32(*_u8(a,uint32(l)+1))
dH=int32(*_u8(a,uint32(l)))
K=dG&63|dH&31<<6
goto C
}
dx=int32(*_i8(a,uint32(l)+2))
if-65<dx{goto m
}
b1=240
if Y&b1!=b1{*_i32(a,uint32(t))=3
dD=int32(*_u8(a,uint32(l)+2))
b2=63
dE=int32(*_u8(a,uint32(l)+1))
dF=int32(*_u8(a,uint32(l)))
K=dD&b2|(dE&b2<<6|dF&15<<12)
goto C
}
if Y&248!=240{goto m
}
dy=int32(*_i8(a,uint32(l)+3))
if-65<dy{goto m
}
*_i32(a,uint32(t))=4
dz=int32(*_u8(a,uint32(l)+3))
aI=63
dA=int32(*_u8(a,uint32(l)+1))
dB=int32(*_u8(a,uint32(l)))
dC=int32(*_u8(a,uint32(l)+2))
K=dz&aI|(dA&aI<<12|dB&7<<18|dC&aI<<6)
goto C
Q: *_i64(a,uint32(b3)+4)=4294967344
aa=b
ab=I
goto v
W:L= -1
goto B
n: *_i32(a,uint32(u))=0
goto W
R:if u==0{goto W
}
goto n
bk:dK=int32(*_i8(a,uint32(n)+1))
if-65<dK{goto n
}
b7=224
if Z&b7!=b7{*_i32(a,uint32(u))=2
dU=int32(*_u8(a,uint32(n)+1))
dV=int32(*_u8(a,uint32(n)))
L=dU&63|dV&31<<6
goto B
}
dL=int32(*_i8(a,uint32(n)+2))
if-65<dL{goto n
}
b8=240
if Z&b8!=b8{*_i32(a,uint32(u))=3
dR=int32(*_u8(a,uint32(n)+2))
b9=63
dS=int32(*_u8(a,uint32(n)+1))
dT=int32(*_u8(a,uint32(n)))
L=dR&b9|(dS&b9<<6|dT&15<<12)
goto B
}
if Z&248!=240{goto n
}
dM=int32(*_i8(a,uint32(n)+3))
if-65<dM{goto n
}
*_i32(a,uint32(u))=4
dN=int32(*_u8(a,uint32(n)+3))
aJ=63
dO=int32(*_u8(a,uint32(n)+1))
dP=int32(*_u8(a,uint32(n)))
dQ=int32(*_u8(a,uint32(n)+2))
L=dN&aJ|(dO&aJ<<12|dP&7<<18|dQ&aJ<<6)
goto B
e:eD= *_i32(a,uint32(h)+12)
cq=eD+A
p=l0+cq
w=h+12
if p==0{goto X
}
if w==0{goto X
}
cr=int32(*_i8(a,uint32(p)))
ad=cr&255
if cr<0{goto bw
}
*_i32(a,uint32(w))=1
T=ad
D:e=T
A=cq
goto aP
aQ:if uint32(e-192)<23{goto e
}
if uint32(e&-33-65)<26{goto e
}
if 247<e{goto e
}
if uint32(e-216)<31{goto e
}
if 10<=uint32(e-48){goto a3
}
goto e
aR:aK= *(*int32)(unsafe.Add(a,_consts[176]))
if aK==0{N=B
goto w
}
if aK<=0{N=B
goto w
}
dX= *(*int32)(unsafe.Add(a,_consts[177]))
aL=aK-1
aM=B
bx:aN=int32(uint32(aL+aM)>>1)
ca=dX+aN<<2
dY=int32(*_u16(a,uint32(ca)))
if e<dY{goto by
}
dZ=int32(*_u16(a,uint32(ca)+2))
if uint32(e&65535)<=uint32(dZ){goto bz
}
aO=aL
aP=aN+1
bA:if aP<=aO{aL=aO
aM=aP
goto bx
}
goto aW
by:aO=aN-1
aP=aM
goto bA
bz:aW=1
goto L
aT:aU=aT-1
aV=aS
goto aV
aU:aW=1
goto L
aX:aX= *(*int32)(unsafe.Add(a,_consts[178]))
if aX==0{O=C
goto x
}
if aX<=0{O=C
goto x
}
d4= *(*int32)(unsafe.Add(a,_consts[179]))
aY=aX-1
aZ=C
bB:a0=int32(uint32(aY+aZ)>>1)
cc=d4+a0<<2
d5=int32(*_u16(a,uint32(cc)))
if e<d5{goto bC
}
d6=int32(*_u16(a,uint32(cc)+2))
if uint32(e&65535)<=uint32(d6){goto bD
}
a1=aY
a2=a0+1
bE:if a2<=a1{aY=a1
aZ=a2
goto bB
}
goto a2
bC:a1=a0-1
a2=aZ
goto bE
bD:a9=1
goto M
aZ:a7=a6-1
a8=a5
goto a1
a0:a9=1
goto M
bF:if A<P{goto bG
}
bH:co= *_i32(a,uint32(l1)+uint32(_consts[175]))
cp=co+1
*_i32(a,uint32(l1)+uint32(_consts[175]))=cp
if co<1023{aF=cp
I=P
goto at
}
goto H
f:goto bF
a5:if uint32(f-192)<23{goto f
}
if uint32(f&-33-65)<26{goto f
}
if 247<f{goto f
}
if uint32(f-216)<31{goto f
}
ci=base.B2i32(uint32(f-48)<10)
goto bi
a6:ba= *(*int32)(unsafe.Add(a,_consts[176]))
if ba==0{Q=D
goto y
}
if ba<=0{Q=D
goto y
}
eb= *(*int32)(unsafe.Add(a,_consts[177]))
bb=ba-1
bc=D
bI:bd=int32(uint32(bb+bc)>>1)
ce=eb+bd<<2
ec=int32(*_u16(a,uint32(ce)))
if f<ec{goto bJ
}
ed=int32(*_u16(a,uint32(ce)+2))
if uint32(f&65535)<=uint32(ed){goto bK
}
be=bb
bf=bd+1
bL:if bf<=be{bb=be
bc=bf
goto bI
}
goto bb
bJ:be=bd-1
bf=bc
goto bL
bK:bm=1
goto N
a8:bk=bj-1
bl=bi
goto ba
a9:bm=1
goto N
bc:bn= *(*int32)(unsafe.Add(a,_consts[178]))
if bn==0{R=E
goto z
}
if bn<=0{R=E
goto z
}
ei= *(*int32)(unsafe.Add(a,_consts[179]))
bo=bn-1
bp=E
bM:bq=int32(uint32(bo+bp)>>1)
cg=ei+bq<<2
ej=int32(*_u16(a,uint32(cg)))
if f<ej{goto bN
}
ek=int32(*_u16(a,uint32(cg)+2))
if uint32(f&65535)<=uint32(ek){goto bO
}
br=bo
bs=bq+1
bP:if bs<=br{bo=br
bp=bs
goto bM
}
goto bh
bN:br=bq-1
bs=bp
goto bP
bO:bz=1
goto O
be:bx=bw-1
by=bv
goto bg
bf:bz=1
goto O
Y:S= -1
goto A
o: *_i32(a,uint32(v))=0
goto Y
P:if v==0{goto Y
}
goto o
bj:ep=int32(*_i8(a,uint32(o)+1))
if-65<ep{goto o
}
cl=224
if ac&cl!=cl{*_i32(a,uint32(v))=2
ez=int32(*_u8(a,uint32(o)+1))
eA=int32(*_u8(a,uint32(o)))
S=ez&63|eA&31<<6
goto A
}
eq=int32(*_i8(a,uint32(o)+2))
if-65<eq{goto o
}
cm=240
if ac&cm!=cm{*_i32(a,uint32(v))=3
ew=int32(*_u8(a,uint32(o)+2))
cn=63
ex=int32(*_u8(a,uint32(o)+1))
ey=int32(*_u8(a,uint32(o)))
S=ew&cn|(ex&cn<<6|ey&15<<12)
goto A
}
if ac&248!=240{goto o
}
er=int32(*_i8(a,uint32(o)+3))
if-65<er{goto o
}
*_i32(a,uint32(v))=4
es=int32(*_u8(a,uint32(o)+3))
bA=63
et=int32(*_u8(a,uint32(o)+1))
eu=int32(*_u8(a,uint32(o)))
ev=int32(*_u8(a,uint32(o)+2))
S=es&bA|(et&bA<<12|eu&7<<18|ev&bA<<6)
goto A
bG:eB=Fn15577(m,l0+A,P-A)
a=m.M
eC=m.ExcPending
if eC!=0{goto aN
}
*_i32(a,uint32(l1)+uint32(_consts[170]))=eB
goto bH
Z:T= -1
goto D
p: *_i32(a,uint32(w))=0
goto Z
X:if w==0{goto Z
}
goto p
bw:eE=int32(*_i8(a,uint32(p)+1))
if-65<eE{goto p
}
cs=224
if ad&cs!=cs{*_i32(a,uint32(w))=2
eO=int32(*_u8(a,uint32(p)+1))
eP=int32(*_u8(a,uint32(p)))
T=eO&63|eP&31<<6
goto D
}
eF=int32(*_i8(a,uint32(p)+2))
if-65<eF{goto p
}
ct=240
if ad&ct!=ct{*_i32(a,uint32(w))=3
eL=int32(*_u8(a,uint32(p)+2))
cu=63
eM=int32(*_u8(a,uint32(p)+1))
eN=int32(*_u8(a,uint32(p)))
T=eL&cu|(eM&cu<<6|eN&15<<12)
goto D
}
if ad&248!=240{goto p
}
eG=int32(*_i8(a,uint32(p)+3))
if-65<eG{goto p
}
*_i32(a,uint32(w))=4
eH=int32(*_u8(a,uint32(p)+3))
bB=63
eI=int32(*_u8(a,uint32(p)+1))
eJ=int32(*_u8(a,uint32(p)))
eK=int32(*_u8(a,uint32(p)+2))
T=eH&bB|(eI&bB<<12|eJ&7<<18|eK&bB<<6)
goto D
}
func Fn38026(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,N,y,h,c,aw,j,A,ax,ay,q,O,P,Q,R,S int32
var k,r,B,s,T,U,V,W,f,X,Y,az,aA,aB,aC,C int32
var D,b,e,t,aD,aE,aF,Z,aG,aa,ab,aH,aI,z,u,l int32
var E,aJ,aK,v,ac,ad,ae,af,ag,n,w,F,x,ah,ai,g int32
var aj,ak,aL,aM,aN,aO,G,H,i,I,al,am,an,aP,J,ao int32
var ap,p,K,aq,ar,as,aQ,L,o,aR,at,au,av int32
_,_,_,_,_,_=ax,aA,aE,aH,aJ,aM
d=l0+l1
N= *_i32(a,uint32(l0)+4)
if N&1!=0{b=l0
e=l1
goto a
}
if N&2==0{goto c
}
y= *_i32(a,uint32(l0))
h=y+l1
c=l0-y
aw= *(*int32)(unsafe.Add(a,_consts[180]))
if c!=aw{goto h
}
V= *_i32(a,uint32(d)+4)
W=3
if V&W!=W{b=c
e=h
goto a
}
*_i32(a,uint32(d)+4)=V& -2
*(*int32)(unsafe.Add(a,_consts[181]))=h
*_i32(a,uint32(d))=h
*_i32(a,uint32(c)+4)=h|1
return
c:return
a:t= *_i32(a,uint32(d)+4)
if t&2==0{goto i
}
*_i32(a,uint32(d)+4)=t& -2
*_i32(a,uint32(b+e))=e
*_i32(a,uint32(b)+4)=e|1
i=e
j:if uint32(i)<=255{goto k
}
if uint32(i)<=16777215{goto l
}
p=31
m: *_i32(a,uint32(b)+28)=p
*_i64(a,uint32(b)+16)=0
K=p<<2
aq= *(*int32)(unsafe.Add(a,_consts[182]))
ar=int32(1)<<(uint(p)%32)
if aq&ar==0{goto n
}
if p!=31{goto o
}
as=0
p:aQ= *_i32(a,uint32(K)+uint32(_consts[183]))
L=i<<(uint(as)%32)
o=aQ
q:aR= *_i32(a,uint32(o)+4)
if aR&-8==i{goto r
}
at=o+int32(uint32(L)>>29)&4
au= *_i32(a,uint32(at)+16)
if au!=0{L=L<<1
o=au
goto q
}
*_i32(a,uint32(at+16))=b
*_i32(a,uint32(b)+24)=o
*_i32(a,uint32(b)+12)=b
*_i32(a,uint32(b)+8)=b
return
d:if q==0{b=c
e=h
goto a
}
X= *_i32(a,uint32(c)+28)
Y=X<<2
az= *_i32(a,uint32(Y)+uint32(_consts[183]))
if az==c{goto s
}
aC= *_i32(a,uint32(q)+16)
if c==aC{goto t
}
*_i32(a,uint32(q)+20)=f
u:if f==0{b=c
e=h
goto a
}
v: *_i32(a,uint32(f)+24)=q
C= *_i32(a,uint32(c)+16)
if C!=0{goto w
}
x:D= *_i32(a,uint32(c)+20)
if D==0{b=c
e=h
goto a
}
*_i32(a,uint32(f)+20)=D
*_i32(a,uint32(D)+24)=f
b=c
e=h
goto a
y:f=0
goto d
z: *_i32(a,uint32(j)+8)=A
*_i32(a,uint32(A)+12)=j
b=c
e=h
goto a
h:j= *_i32(a,uint32(c)+12)
if uint32(y)<=255{goto A
}
q= *_i32(a,uint32(c)+24)
if c!=j{goto B
}
P= *_i32(a,uint32(c)+20)
if P!=0{goto C
}
Q= *_i32(a,uint32(c)+16)
if Q==0{goto y
}
R=Q
S=c+16
D:r=R
s=S
k=r
B=s
f:T= *_i32(a,uint32(k)+20)
if T!=0{r=T
s=k+20
k=r
B=s
goto f
}
U= *_i32(a,uint32(k)+16)
if U!=0{r=U
s=k+16
k=r
B=s
goto f
}
*_i32(a,uint32(B))=0
f=k
goto d
A:A= *_i32(a,uint32(c)+8)
if j!=A{goto z
}
ax=28257612
ay= *(*int32)(unsafe.Add(a,_consts[184]))
*(*int32)(unsafe.Add(a,_consts[184]))=ay&base.I32_rotl(int32(-2),int32(uint32(y)>>3))
b=c
e=h
goto a
B:O= *_i32(a,uint32(c)+8)
*_i32(a,uint32(O)+12)=j
*_i32(a,uint32(j)+8)=O
f=j
goto d
C:R=P
S=c+20
goto D
s: *_i32(a,uint32(Y)+uint32(_consts[183]))=f
if f!=0{goto v
}
aA=28257616
aB= *(*int32)(unsafe.Add(a,_consts[182]))
*(*int32)(unsafe.Add(a,_consts[182]))=aB&base.I32_rotl(int32(-2),X)
b=c
e=h
goto a
t: *_i32(a,uint32(q)+16)=f
goto u
w: *_i32(a,uint32(f)+16)=C
*_i32(a,uint32(C)+24)=f
goto x
b: *_i32(a,uint32(b+u))=u
*_i32(a,uint32(b)+4)=u|1
if b!=ab{i=u
goto j
}
*(*int32)(unsafe.Add(a,_consts[181]))=u
return
e:if v==0{goto b
}
aj= *_i32(a,uint32(d)+28)
ak=aj<<2
aL= *_i32(a,uint32(ak)+uint32(_consts[183]))
if aL==d{goto E
}
aO= *_i32(a,uint32(v)+16)
if d==aO{goto F
}
*_i32(a,uint32(v)+20)=g
G:if g==0{goto b
}
H: *_i32(a,uint32(g)+24)=v
G= *_i32(a,uint32(d)+16)
if G!=0{goto I
}
J:H= *_i32(a,uint32(d)+20)
if H==0{goto b
}
*_i32(a,uint32(g)+20)=H
*_i32(a,uint32(H)+24)=g
goto b
K:g=0
goto e
i:aD= *(*int32)(unsafe.Add(a,_consts[185]))
if aD==d{goto L
}
ab= *(*int32)(unsafe.Add(a,_consts[180]))
if ab==d{goto M
}
u=t&-8+e
l= *_i32(a,uint32(d)+12)
if uint32(t)<=255{goto N
}
v= *_i32(a,uint32(d)+24)
if l!=d{goto O
}
ad= *_i32(a,uint32(d)+20)
if ad!=0{goto P
}
ae= *_i32(a,uint32(d)+16)
if ae==0{goto K
}
af=ae
ag=d+16
Q:w=af
x=ag
n=w
F=x
g:ah= *_i32(a,uint32(n)+20)
if ah!=0{w=ah
x=n+20
n=w
F=x
goto g
}
ai= *_i32(a,uint32(n)+16)
if ai!=0{w=ai
x=n+16
n=w
F=x
goto g
}
*_i32(a,uint32(F))=0
g=n
goto e
L: *(*int32)(unsafe.Add(a,_consts[185]))=b
aE=28257624
aF= *(*int32)(unsafe.Add(a,_consts[186]))
Z=aF+e
*(*int32)(unsafe.Add(a,_consts[186]))=Z
*_i32(a,uint32(b)+4)=Z|1
aG= *(*int32)(unsafe.Add(a,_consts[180]))
if b!=aG{goto c
}
aa=0
*(*int32)(unsafe.Add(a,_consts[181]))=aa
*(*int32)(unsafe.Add(a,_consts[180]))=aa
return
M: *(*int32)(unsafe.Add(a,_consts[180]))=b
aH=28257620
aI= *(*int32)(unsafe.Add(a,_consts[181]))
z=aI+e
*(*int32)(unsafe.Add(a,_consts[181]))=z
*_i32(a,uint32(b)+4)=z|1
*_i32(a,uint32(b+z))=z
return
N:E= *_i32(a,uint32(d)+8)
if E!=l{*_i32(a,uint32(l)+8)=E
*_i32(a,uint32(E)+12)=l
goto b
}
aJ=28257612
aK= *(*int32)(unsafe.Add(a,_consts[184]))
*(*int32)(unsafe.Add(a,_consts[184]))=aK&base.I32_rotl(int32(-2),int32(uint32(t)>>3))
goto b
O:ac= *_i32(a,uint32(d)+8)
*_i32(a,uint32(ac)+12)=l
*_i32(a,uint32(l)+8)=ac
g=l
goto e
P:af=ad
ag=d+20
goto Q
E: *_i32(a,uint32(ak)+uint32(_consts[183]))=g
if g!=0{goto H
}
aM=28257616
aN= *(*int32)(unsafe.Add(a,_consts[182]))
*(*int32)(unsafe.Add(a,_consts[182]))=aN&base.I32_rotl(int32(-2),aj)
goto b
F: *_i32(a,uint32(v)+16)=g
goto G
I: *_i32(a,uint32(g)+16)=G
*_i32(a,uint32(G)+24)=g
goto J
k:I=i&248
al=I+28257652
am= *(*int32)(unsafe.Add(a,_consts[184]))
an=int32(1)<<(uint(int32(uint32(i)>>3))%32)
if am&an==0{goto R
}
aP= *_i32(a,uint32(I)+uint32(_consts[187]))
J=aP
S: *_i32(a,uint32(J)+12)=b
*_i32(a,uint32(I)+uint32(_consts[187]))=b
*_i32(a,uint32(b)+12)=al
*_i32(a,uint32(b)+8)=J
return
R: *(*int32)(unsafe.Add(a,_consts[184]))=int32(int64(an)|int64(am))
J=al
goto S
l:ao=base.I32_clz(int32(uint32(i)>>8))
ap=1
p=int32(uint32(i)>>(uint(38-ao)%32))&ap|ao<<(uint(ap)%32)^62
goto m
n: *_i32(a,uint32(K)+uint32(_consts[183]))=b
*(*int32)(unsafe.Add(a,_consts[182]))=int32(int64(ar)|int64(aq))
*_i32(a,uint32(b)+24)=K+28257916
*_i32(a,uint32(b)+8)=b
*_i32(a,uint32(b)+12)=b
return
o:as=25-int32(uint32(p)>>1)
goto p
r:av= *_i32(a,uint32(o)+8)
*_i32(a,uint32(av)+12)=b
*_i32(a,uint32(o)+8)=b
*_i32(a,uint32(b)+24)=0
*_i32(a,uint32(b)+12)=o
*_i32(a,uint32(b)+8)=av
goto c
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
