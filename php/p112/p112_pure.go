//go:build !arm64 && !amd64

package p112
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p111"
"unsafe"
)
func Fn529(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,a3,a4,a5,b,H,a6,a7,a8,a9,ba,v,bb,bc,bd,d int32
var be,c,bf,I,bg,J,T,bh,bi,z,U,bj,K,bk,bl,V int32
var bm,W,bn,X,Y,bo,s,Z,bp,A,bq,br,aa,bs,L,bt int32
var bu,bv,ab,ac,ad,N,bw,bx,ae,by,bz,O,bA,bB,bC,k int32
var bD,P,bE,af,ag,j,bF,bG,bH,ah,bI,bJ,bK,bL,bM,bN int32
var bO,bP,ai,bQ,aj,bR,ak,bS,bT,bU,bV,al,bW,Q,bX,am int32
var w,B,bY,bZ,b0,l,C,i,b1,b2,b3,b4,b5,b6,b7,b8 int32
var b9,ca,cb,an,cc,cd,x,ce,cf,cg,ch,ci,ao,cj,ck,cl int32
var cm,ap,aq,cn,co,ar,cp,as,cq,cr,cs,at,ct,cu,cv,R int32
var cw,au,av,p,D,cx,aw,cy,ax,cz,cA,cB,cC,cD,cE,ay int32
var cF,cG,az,aA,cH,aB,cI,cJ,aC,aD,cK,cL,aE,cM,cN,cO int32
var n,aF,cP,aG,aH,cQ,t,aI,cR,E,cS,cT,aJ,cU,aK,S int32
var aL,cV,q,aM,aN,cW,cX,F,aO,aP,aQ,cY,y,cZ,c0,o int32
var aR,c1,c2,c3,c4,aS,aT,c5,aU,c6,aV,c7,aW,aX,c8,u int32
var aY,c9,G,da,db,aZ,dc,a0,a1,dd,de,df,dg,dh,di,a2 int32
var e,f,g,h,dj,dk,dl,dm,dn,do,dp int32
var dq int64
_,_,_=dd,dk,dm
r=0
a3=m.G0
a4=m.G4
if a3-a4<65536{goto y
}
a5=m.G0
b=a5-112
m.G0=b
H=0
*_i32(a,uint32(b)+104)=H
*_i64(a,uint32(b)+96)=0
*_i64(a,uint32(b)+88)=5
*_i32(a,uint32(b)+84)=H
*_i32(a,uint32(b)+76)=H
*_i32(a,uint32(l1)+8)=2
a6= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+60))=b+88
*_i32(a,uint32(b+56))=b+96
*_i32(a,uint32(b+52))=b+104
*_i32(a,uint32(b+48))=b+108
*_i32(a,uint32(b)+44)=b+72
*_i32(a,uint32(b)+40)=b+76
*_i32(a,uint32(b)+36)=b+80
*_i32(a,uint32(b)+32)=b+84
a7=Fn11538(m,a6,8792737,b+32)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7!= -1{goto z
}
A:m.G0=b+112
return
y:base.Wasm_trap_unreachable()
for{}
a:return
z:a9= *_i32(a,uint32(b)+84)
ba= *_i32(a,uint32(b)+80)
v=Fn582(m,a9,ba,1,8685424)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if v==0{goto l
}
bc= *_i32(a,uint32(b)+76)
bd= *_i32(a,uint32(b)+72)
d=Fn582(m,bc,bd,2,8437053)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if d==0{goto l
}
c=Fn19435(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if c!=0{goto B
}
C:if c==0{goto D
}
I= *_i32(a,uint32(b)+108)
bg=int32(*_u8(a,uint32(I)+8))
if bg==7{goto E
}
ad=0
N=Fn568(m,I,b+71,3,ad,ad)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if N!=0{goto F
}
G:e=c
f=0
g=r
h=d
b:Fn19175(m,f)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk=Fn17198(m,v)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm=Fn17198(m,h)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if e!=0{goto H
}
m:Fn595(m,g)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
goto A
l:a2=0
e=a2
f=r
g=r
h=a2
goto b
B: *_i32(a,uint32(c)+24)=220
goto C
D:e=0
f=r
g=r
h=d
goto b
d:dq= *_i64(a,uint32(b)+88)
k=Fn594(m,dq)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if k==0{goto I
}
af= *_i32(a,uint32(b)+96)
ag=0
j=Fn19174(m,ag,ag)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if j==0{goto J
}
bJ=Fn19199(m,j,23)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ==0{goto n
}
bL= *_i32(a,uint32(j)+16)
bM=Fn19065(m,bL)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
switch bM-23{case 0:goto K
case 1:aj=20
goto o
default:}
Fn17928(m)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
Fn17929(m,9134218,703,8666974)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
ai=0
Fn17930(m,33,113,ai,ai)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Q=0
p:if Q==0{goto L
}
if c==0{goto M
}
bX= *_i32(a,uint32(c))
am=bX
N:if am<=0{goto q
}
w=0
O:B=0
if c==B{l=B
goto e
}
if w<0{l=B
goto e
}
bY= *_i32(a,uint32(c))
if bY<=w{l=B
goto e
}
bZ= *_i32(a,uint32(c)+4)
b0= *_i32(a,uint32(bZ+w<<2))
l=b0
e:C=0
i=Fn17099(m,24339948)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if i==0{goto f
}
b2= *_i32(a,uint32(i))
b3=Fn17000(m,b2,0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3==0{p=C
goto c
}
b5= *_i32(a,uint32(i)+4)
b6= *_i32(a,uint32(l)+28)
b7=Fn19984(m,b5,b6)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7==0{p=C
goto c
}
b9= *_i32(a,uint32(i)+4)
ca= *_i32(a,uint32(b9)+4)
Fn17052(m,ca)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
an=Fn17050(m,l+4)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd= *_i32(a,uint32(i)+4)
*_i32(a,uint32(cd)+4)=an
if an==0{p=C
goto c
}
x=Fn19828(m,l)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if x==0{p=C
goto c
}
cf=Fn18588(m,x,9207618)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf!=0{p= -2
goto c
}
ch=Fn18588(m,x,9328761)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ch!=0{goto P
}
ap= *_i32(a,uint32(x)+8)
if ap!=0{goto Q
}
R:Fn17928(m)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
Fn17929(m,9134218,653,8508412)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
ar=0
Fn17930(m,33,150,ar,ar)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
D=0
g:if D<=0{goto f
}
cx= *_i32(a,uint32(j)+16)
aw=Fn19065(m,cx)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
switch aw-23{case 0:goto S
case 1:ax=aw
goto r
default:}
Fn17928(m)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
Fn17929(m,9134218,603,8701839)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
ay=0
Fn17930(m,33,113,ay,ay)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
f:Fn17094(m,i,24339948)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
az=0
T:if az!=0{goto U
}
aC=120
aD=449
V:Fn17928(m)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
Fn17929(m,9131698,aD,8429481)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
aE=0
Fn17930(m,33,aC,aE,aE)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
n:Fn17223(m,0)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
Fn19175(m,j)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
n=0
s:if n==0{goto W
}
aK= *_i32(a,uint32(b)+104)
if aK==0{goto h
}
S= *_i32(a,uint32(aK))
aL= *_i32(a,uint32(S)+20)
if aL==0{goto h
}
cV= *_i32(a,uint32(S)+16)
q=cV
aM=aL
aN=0
X:cW=int32(*_u8(a,uint32(S)+8))
if cW&4!=0{goto Y
}
cX= *_i32(a,uint32(q)+24)
F=cX
aO=q+32
Z:aP=int32(*_u8(a,uint32(q)+8))
if aP!=6{goto aa
}
y= *_i32(a,uint32(q))
cZ=int32(*_u8(a,uint32(y)+4))
if cZ&64!=0{o=y
goto t
}
c0= *_i32(a,uint32(y))
*_i32(a,uint32(y))=c0+1
o=y
t:if F!=0{goto ab
}
*_i32(a,uint32(b))=o+20
c3=Fn17237(m,d,9742251,b)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
aS=c3
ac:aT= *_i32(a,uint32(o)+4)
if aT&64!=0{goto i
}
c5= *_i32(a,uint32(o))
aU=c5-1
*_i32(a,uint32(o))=aU
if aU!=0{goto i
}
if aT&128!=0{goto ad
}
Fn11415(m,o)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
i:if 0<=aS{goto u
}
aV=Fn17917(m)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if aV==0{e=c
f=n
g=k
h=d
goto b
}
aW= *(*int32)(unsafe.Add(a,_consts[0]))
if aW==0{goto ae
}
u=aW
af:aY=aV
ag:c9= *_i32(a,uint32(u)+64)
G=base.I32_rem_s(c9+1,int32(16))
*_i32(a,uint32(u)+64)=G
da= *_i32(a,uint32(u)+68)
if da==G{goto ah
}
ai: *_i32(a,uint32(u+G<<2))=aY
aZ=Fn17917(m)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if aZ!=0{aY=aZ
goto ag
}
e=c
f=n
g=k
h=d
goto b
E:J= *_i32(a,uint32(I))
T= *_i32(a,uint32(J)+20)
if T==0{goto d
}
bh= *_i32(a,uint32(J)+8)
bi= *_i32(a,uint32(J)+16)
z=bi
U=T
aj:bj=int32(*_u8(a,uint32(z+8)))
if bj==0{goto v
}
K=Fn568(m,z,b+71,3,1,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if K==0{goto j
}
bl=int32(*_u8(a,uint32(b)+71))
if bl!=0{L=K
goto w
}
V=Fn20025(m,K)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if V!=0{L=V
goto w
}
W=Fn17917(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if W==0{goto j
}
X= *(*int32)(unsafe.Add(a,_consts[0]))
if X==0{goto ak
}
s=X
al:Z=W
am:bp= *_i32(a,uint32(s)+64)
A=base.I32_rem_s(bp+1,int32(16))
*_i32(a,uint32(s)+64)=A
bq= *_i32(a,uint32(s)+68)
if bq==A{goto an
}
ao: *_i32(a,uint32(s+A<<2))=Z
aa=Fn17917(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if aa!=0{Z=aa
goto am
}
j:ab=0
e=c
f=ab
g=ab
h=d
goto b
v:ac=U-1
if ac!=0{z=z+(32-bh<<2&16)
U=ac
goto aj
}
goto d
w:bt=Fn19448(m,c,L)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if 0<bt{goto v
}
Fn20024(m,L)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto j
ak:Y=Fn11492(m,1,72)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=Y
s=Y
goto al
an:br=base.I32_rem_s(base.I32_extend8_s(A+1),int32(16))
*_i32(a,uint32(s)+68)=br
goto ao
F:bx=int32(*_u8(a,uint32(b)+71))
if bx!=0{O=N
goto x
}
ae=Fn20025(m,N)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if ae!=0{O=ae
goto x
}
Fn492(m)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
e=c
f=0
g=r
h=d
goto b
x:bA=Fn19448(m,c,O)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if 0<bA{goto d
}
Fn20024(m,O)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto G
I:P=0
Fn10898(m,P,2,8667223,P)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
e=c
f=0
g=P
h=d
goto b
J:Fn17928(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
Fn17929(m,9131698,435,8429481)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
ah=0
Fn17930(m,33,524321,ah,ah)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
n=0
goto s
o:bR= *_i32(a,uint32(j)+20)
ak= *_i32(a,uint32(bR+aj))
bS=Fn18073(m,k)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS==0{goto ap
}
*_i32(a,uint32(ak)+12)=k
*_i32(a,uint32(ak)+16)=j+24
Q=1
goto p
K:aj=8
goto o
ap:Fn17928(m)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn17929(m,9134218,710,8666974)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
al=0
Fn17930(m,33,144,al,al)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Q=0
goto p
L:aC=121
aD=442
goto V
q:if af&4096==0{goto aq
}
ar:n=j
goto s
M:am= -1
goto N
c:D=p
goto g
k:au=0
av= *_i32(a,uint32(l)+112)
*_i32(a,uint32(l)+112)=av+1
if base.B2i32(au<av)==0{p=au
goto c
}
*_i32(a,uint32(i)+16)=l
D=1
goto g
P:ao= *_i32(a,uint32(i)+8)
if ao==0{goto k
}
cj=Fn19055(m,6)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl=Fn17141(m,ao,cj,5,0)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if cl<=0{p=0
goto c
}
goto k
as:as=m.T0[aq].(func(*base.Module,int32,int32,int32,int32)int32)(m,x,2,0,i)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if as== -2{goto at
}
if 0<as{goto k
}
Fn17928(m)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
Fn17929(m,9134218,664,8508412)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
R=0
Fn17930(m,33,149,R,R)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
p=R
goto c
Q:aq= *_i32(a,uint32(ap)+92)
if aq!=0{goto as
}
goto R
at:Fn17928(m)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
Fn17929(m,9134218,660,8508412)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
at=0
Fn17930(m,33,150,at,at)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
D=0
goto g
r:cz= *_i32(a,uint32(j)+20)
cA= *_i32(a,uint32(cz+ax))
cB=Fn19448(m,cA,i)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if cB==0{goto f
}
*_i32(a,uint32(i)+20)=j+24
az=i
goto T
S:ax=4
goto r
U:aA=w+1
if c==0{goto au
}
cH= *_i32(a,uint32(c))
aB=cH
av:if aA<aB{w=aA
goto O
}
goto q
au:aB= -1
goto av
aq:cI=Fn19207(m,j,v,af)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if cI==0{goto n
}
goto ar
W:aF=Fn17917(m)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if aF==0{goto aw
}
aG= *(*int32)(unsafe.Add(a,_consts[0]))
if aG==0{goto ax
}
t=aG
ay:aI=aF
az:cR= *_i32(a,uint32(t)+64)
E=base.I32_rem_s(cR+1,int32(16))
*_i32(a,uint32(t)+64)=E
cS= *_i32(a,uint32(t)+68)
if cS==E{goto aA
}
aB: *_i32(a,uint32(t+E<<2))=aI
aJ=Fn17917(m)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if aJ!=0{aI=aJ
goto az
}
e=c
f=0
g=k
h=d
goto b
aw:e=c
f=0
g=k
h=d
goto b
ax:aH=Fn11492(m,1,72)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=aH
t=aH
goto ay
aA:cT=base.I32_rem_s(base.I32_extend8_s(E+1),int32(16))
*_i32(a,uint32(t)+68)=cT
goto aB
h:a1=0
dd=Fn17205(m,v,1,a1,a1)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
df= *_i32(a,uint32(b)+96)
dg=Fn19205(m,d,n,v,df)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if dg==0{goto aC
}
*_i32(a,uint32(l1)+8)=3
e=c
f=n
g=k
h=d
goto b
Y:F=aN
aO=q+16
goto Z
u:a0=aM-1
if a0!=0{q=aO
aM=a0
aN=F
goto X
}
goto h
aa:if aP==0{goto u
}
aQ=Fn13649(m,q)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if aQ!=0{o=aQ
goto t
}
e=c
f=n
g=k
h=d
goto b
ab:aR=20
*_i32(a,uint32(b)+20)=o+aR
*_i32(a,uint32(b)+16)=F+aR
c1=Fn17237(m,d,9740193,b+16)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
aS=c1
goto ac
ad:Fn38023(m,o)
a=m.M
goto i
ae:aX=Fn11492(m,1,72)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=aX
u=aX
goto af
ah:db=base.I32_rem_s(base.I32_extend8_s(G+1),int32(16))
*_i32(a,uint32(u)+68)=db
goto ai
aC:Fn492(m)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
e=c
f=n
g=k
h=d
goto b
H:Fn19451(m,e,219)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto m
goto m
}
func Fn1532(m*base.Module,l0 int32,l1 int32){a:=m.M
var aK,aL,aM,b,aN,aO,aP,T,aQ,aR,aS,C,aT,aU,aV,aW int32
var aX,w,aY,U,D,V,E,W,aZ,f,a0,F,a1,X,Y,Z int32
var aa,a2,a3,a4,h,a5,a6,a7,a8,a9,i,ba,ab,G,ac,bb int32
var d,H,bc,ad,ae,af,ag,I,bd,be,ah,bf,o,k,c,bg int32
var bh,bi,ai,x,J,bj,aj,bk,bl,bm,ak,al,bn,bo,y,bp int32
var am,bq,br,bs,bt,bu,bv,l,bw,an,bx,K,by,bz,bA,bB int32
var p,bC,bD,bE,bF,ao,ap,aq,q,bG,bH,bI,ar,z,bJ,bK int32
var bL,bM,bN,bO,as,bP,at,bQ,bR,bS,bT,au,g,bU,av,aw int32
var L,n,N,r,ax,O,ay,az,A,B,aA,aB,bV,P,bW,bX int32
var bY,aC,bZ,aD,b0,b1,b2,e,b3,b4,b5,b6,b7,Q,b8,s int32
var b9,ca,aE,cb,cc,cd,ce,cf,R,cg,aF,ch,ci,cj,ck,S int32
var cl,cm,cn,co,cp,t,cq,cr,aG,cs int32
var aH,aI,j,u,v,aJ,ct int64
_,_,_,_,_=a8,bE,cc,cm,co
aK=m.G0
aL=m.G4
if aK-aL<65536{goto q
}
aM=m.G0
b=aM-24832
m.G0=b
*_i32(a,uint32(b)+uint32(_consts[1]))=0
*_i64(a,uint32(b)+uint32(_consts[2]))=0
aN= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+48))=b+24816
*_i32(a,uint32(b)+32)=b+24828
*_i32(a,uint32(b)+36)=b+24820
*_i32(a,uint32(b)+40)=b+24808
*_i32(a,uint32(b)+44)=b+24824
aO=Fn11538(m,aN,9600537,b+32)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO== -1{goto b
}
T= *_i32(a,uint32(b)+uint32(_consts[3]))
aQ=Fn38006(m,T,9432372)
a=m.M
if aQ!=0{goto r
}
aH= *_i64(a,uint32(b)+uint32(_consts[2]))
if aH&-2147557409!=0{goto s
}
C=0
*_i32(a,uint32(b)+uint32(_consts[4]))=C
*_i32(a,uint32(b)+uint32(_consts[5]))=T
*_i32(a,uint32(b)+uint32(_consts[6]))=C
*_i64(a,uint32(b)+uint32(_consts[7]))=4294967297
aT=int32(uint32(base.I32_wrap_i64(aH))>>13)&1
*_u8(a,uint32(b)+uint32(_consts[8]))=uint8(aT)
*_i32(a,uint32(b)+uint32(_consts[9]))=C
aI=0
*_i64(a,uint32(b)+uint32(_consts[10]))=aI
*_i64(a,uint32(b)+uint32(_consts[11]))=aI
aU=int32(*_u8(a,uint32(b)+uint32(_consts[2])))
if aU&32!=0{goto i
}
aV= *(*int32)(unsafe.Add(a,_consts[12]))
if base.B2i32(aV==179)==0{goto t
}
u: *_i32(a,uint32(b)+uint32(_consts[13]))=834
*_i32(a,uint32(b)+uint32(_consts[11]))=833
i: *_i32(a,uint32(b)+uint32(_consts[9]))=b+24772
w=21380264
*_i32(a,uint32(b)+172)=w
*_i32(a,uint32(b)+168)=w
aY=1
*_u8(a,uint32(b)+80)=uint8(aY)
j=0
*_i64(a,uint32(b)+104)=j
*_i64(a,uint32(b)+96)=j
U=4096
*_i32(a,uint32(b)+92)=U
*_i64(a,uint32(b)+124)=j
*_i32(a,uint32(b)+84)=w
*_i64(a,uint32(b)+132)=j
*_i64(a,uint32(b)+140)=j
*_i64(a,uint32(b)+148)=j
*_i64(a,uint32(b)+156)=j
*_i32(a,uint32(b)+164)=0
*_i32(a,uint32(b)+120)=U
*_i32(a,uint32(b)+112)=w
*_i32(a,uint32(b)+88)=b+176
*_i32(a,uint32(b)+104)=3
*_i32(a,uint32(b)+100)=8388691
*_i32(a,uint32(b)+116)=b+4272
*_i32(a,uint32(b)+132)=1
*_i32(a,uint32(b)+128)=b+20656
D= *_i32(a,uint32(b)+uint32(_consts[1]))
if D!=0{goto v
}
w: *_i32(a,uint32(b)+76)=0
a2= *_i32(a,uint32(b)+uint32(_consts[3]))
a3=Fn419(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
h=Fn11241(m,a2,9137603,8,b+76,a3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if h==0{goto x
}
if D!=0{o=0
goto d
}
i=Fn458(m,h)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if i==0{goto y
}
ab= *_i32(a,uint32(i)+16)
G=0
if ab==G{d=G
goto j
}
ac=Fn3787(m,21380656,i+20,ab)
a=m.M
if ac==0{d=G
goto j
}
bb= *_i32(a,uint32(ac)+4)
d=bb
j:if d!=0{goto z
}
A:I=base.B2i32(d==0)
bd=int32(*_u8(a,uint32(i)+4))
if bd&64!=0{o=I
goto d
}
be= *_i32(a,uint32(i))
ah=be-1
*_i32(a,uint32(i))=ah
if ah!=0{o=I
goto d
}
Fn11415(m,i)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
o=I
d:k=0
c=Fn4138(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if c==0{e=k
goto c
}
bh=Fn4139(m,c)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh!=0{e=k
goto c
}
ai=0
*_i32(a,uint32(b)+68)=ai
*_i32(a,uint32(b)+72)=ai
x= *_i32(a,uint32(c)+108)
J=Fn11211(m,h,b+20656,4096)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(b)+64)=J
if 0<J{goto B
}
C:bs=Fn1529(m,b+24752,c,x,b+80,b+72,b+68)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{e=k
goto c
}
bu=Fn4140(m,c)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu!=0{e=k
goto c
}
l=Fn1795(m)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
aJ= *_i64(a,uint32(b)+uint32(_consts[2]))
an=Fn1549(m,c,b+56,base.I32_wrap_i64(int64(uint64(aJ&65536)>>16)),base.B2i32(aJ&2147483648==0),l)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
K= *_i32(a,uint32(x)+4)
by=int32(*_u8(a,uint32(K)+43))
*_u8(a,uint32(b)+uint32(_consts[10]))=uint8(by)
bz=int32(*_u16(a,uint32(K)+44))
*_u16(a,uint32(b)+uint32(_consts[14]))=uint16(bz)
bA= *_i32(a,uint32(K)+4)
bB= *_i32(a,uint32(bA)+52)
*_i32(a,uint32(b)+uint32(_consts[15]))=bB
if an!=0{goto D
}
bE=Fn4137(m,c)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
ao= *_i32(a,uint32(b)+56)
ap=0
ct= *_i64(a,uint32(b)+uint32(_consts[2]))
if ct&8192==0{goto k
}
aq= *_i32(a,uint32(ao)+12)
if aq==0{z=ap
goto l
}
q=aq
E:bG= *_i32(a,uint32(q)+4)
if bG!=1{goto m
}
bH= *_i32(a,uint32(q)+8)
bI=Fn37990(m,bH,8792282)
a=m.M
if bI!=0{goto m
}
z=q
l:bJ=int32(*_u8(a,uint32(b)+uint32(_consts[14])))
if bJ==0{goto F
}
G:bL=int32(*_u8(a,uint32(b)+uint32(_consts[16])))
if bL==0{goto H
}
I:bN=int32(*_u8(a,uint32(b)+uint32(_consts[10])))
if bN!=0{goto k
}
Fn1530(m,ao,8792282)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
k:as= *_i32(a,uint32(b)+172)
if as!=0{goto J
}
at=9370927
K:bQ=Fn15578(m,at)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(b)+56)
*_i32(a,uint32(bS)+60)=bQ
bT= *_i32(a,uint32(h)+56)
if bT!=27830676{goto n
}
au= *_i32(a,uint32(b)+76)
if au==0{goto n
}
g=Fn15470(m,au+20)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if g==0{e=l
goto c
}
av=9437777
aw=int32(*_u8(a,uint32(g)))
if aw==0{goto L
}
L=g+1
n=av
N=5
r=aw
M:ax=int32(*_u8(a,uint32(n)))
if r!=ax{A=n
B=r
goto f
}
if ax==0{A=n
B=r
goto f
}
if N==0{A=n
B=r
goto f
}
O=1
ay=n+O
az=int32(*_u8(a,uint32(L)))
if az!=0{L=L+O
n=ay
N=N-O
r=az
goto M
}
A=ay
B=0
f:aA=A
aB=B
N:bV=int32(*_u8(a,uint32(aA)))
if aB-bV==0{goto O
}
P=Fn15578(m,9439286)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if P==0{goto P
}
aC=Fn15592(m,P,g)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
aD= *(*int32)(unsafe.Add(a,_consts[17]))
if aC!=0{goto Q
}
m.T0[aD].(func(*base.Module,int32))(m,P)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[b1].(func(*base.Module,int32))(m,g)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
e=l
c:Fn1428(m,11,1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
S=e
R:if S!=0{goto S
}
o:cm=Fn4137(m,c)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co=Fn11207(m,h,3)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
t= *_i32(a,uint32(b)+76)
if t==0{goto b
}
cq=int32(*_u8(a,uint32(t)+4))
if cq&64!=0{goto b
}
cr= *_i32(a,uint32(t))
aG=cr-1
*_i32(a,uint32(t))=aG
if aG!=0{goto b
}
Fn11415(m,t)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
b:m.G0=b+24832
return
q:base.Wasm_trap_unreachable()
for{}
a:return
r:Fn11511(m,1,8583700,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
s:Fn11511(m,2,9541029,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
t:aW= *(*int32)(unsafe.Add(a,_consts[18]))
aX= *(*int32)(unsafe.Add(a,_consts[19]))
if(aW|aX)&2==0{goto i
}
goto u
v:V= *_i32(a,uint32(b)+uint32(_consts[20]))
E=0
if V==E{f=E
goto p
}
W=Fn3787(m,21380656,D,V)
a=m.M
if W==0{f=E
goto p
}
aZ= *_i32(a,uint32(W)+4)
f=aZ
p:if f==0{goto T
}
u=0
*_i64(a,uint32(b)+124)=u
*_i64(a,uint32(b)+132)=u
*_i32(a,uint32(b)+172)=f
*_i64(a,uint32(b)+140)=u
*_i64(a,uint32(b)+148)=u
*_i64(a,uint32(b)+156)=u
*_i32(a,uint32(b)+120)=4096
*_i32(a,uint32(b)+112)=f
*_i32(a,uint32(b)+128)=10399032
*_i32(a,uint32(b)+132)=1
F= *_i32(a,uint32(b)+168)
a1=base.B2i32(f==F)
*_u8(a,uint32(b)+80)=uint8(a1)
X=0
*_i32(a,uint32(b)+164)=X
if f==F{goto U
}
Y=X
V: *_i32(a,uint32(b)+uint32(_consts[21]))=Y
Z=b+4272
*_i32(a,uint32(b)+116)=Z
if f==F{goto W
}
aa=Z
X: *_i32(a,uint32(b)+uint32(_consts[22]))=aa
goto w
T:Fn11511(m,3,8856353,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
U:Y=b+20656
goto V
W:aa=0
goto X
x:a6= *(*int32)(unsafe.Add(a,_consts[23]))
if a6!=0{goto b
}
a7= *_i32(a,uint32(b)+uint32(_consts[3]))
*_i32(a,uint32(b))=a7
a8=Fn11991(m,0,0,9569392,b)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto b
y:o=1
goto d
z:v=0
*_i64(a,uint32(b)+124)=v
*_i64(a,uint32(b)+132)=v
*_i32(a,uint32(b)+172)=d
*_i64(a,uint32(b)+140)=v
*_i64(a,uint32(b)+148)=v
*_i64(a,uint32(b)+156)=v
*_i32(a,uint32(b)+120)=4096
*_i32(a,uint32(b)+112)=d
*_i32(a,uint32(b)+128)=10399032
*_i32(a,uint32(b)+132)=1
H= *_i32(a,uint32(b)+168)
bc=base.B2i32(d==H)
*_u8(a,uint32(b)+80)=uint8(bc)
ad=0
*_i32(a,uint32(b)+164)=ad
if d==H{goto Y
}
ae=ad
Z: *_i32(a,uint32(b)+uint32(_consts[21]))=ae
af=b+4272
*_i32(a,uint32(b)+116)=af
if d==H{goto aa
}
ag=af
ab: *_i32(a,uint32(b)+uint32(_consts[22]))=ag
goto A
Y:ae=b+20656
goto Z
aa:ag=0
goto ab
g:b8= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b8)+72)=Q
s= *_i32(a,uint32(b)+76)
if s==0{goto h
}
b9=int32(*_u8(a,uint32(s)+4))
if b9&64!=0{goto h
}
ca= *_i32(a,uint32(s))
aE=ca-1
*_i32(a,uint32(s))=aE
if aE!=0{goto h
}
Fn11415(m,s)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
h:cc=Fn11207(m,h,3)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *(*int32)(unsafe.Add(a,_consts[24]))
cf= *_i32(a,uint32(b)+56)
R=Fn1769(m,l1,ce,cf)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
aF= *_i32(a,uint32(R)+4)
*_i32(a,uint32(aF)+16)=10420576
ch=2
*_u8(a,uint32(aF)+24)=uint8(ch)
ci= *_i32(a,uint32(R)+4)
cj=int32(*_u8(a,uint32(b)+uint32(_consts[15])))
*_u8(a,uint32(ci+25))=uint8(cj)
ck= *_i32(a,uint32(R)+4)
*_i32(a,uint32(ck)+12)=l
goto b
n:b5= *_i32(a,uint32(b)+uint32(_consts[3]))
b6=Fn15578(m,b5)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Q=b6
goto g
Q:m.T0[aD].(func(*base.Module,int32))(m,g)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Q=aC
goto g
B:aj=b+20656
*_i32(a,uint32(b)+60)=aj
if o!=0{goto ac
}
ak=aj
al=J
ad:bn=Fn1528(m,b+24752,c,x,b+60,al+ak,b+80,b+72,b+68)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{e=k
goto c
}
ae:y=Fn11211(m,h,b+20656,4096)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if y<=0{goto af
}
am=b+20656
*_i32(a,uint32(b)+60)=am
bq=Fn1528(m,b+24752,c,x,b+60,am+y,b+80,b+72,b+68)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq!=0{goto ae
}
*_i32(a,uint32(b)+64)=y
e=k
goto c
ac:Fn1527(m,b+60,b- -64,b+80,b+24772)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *_i32(a,uint32(b)+60)
bm= *_i32(a,uint32(b)+64)
ak=bl
al=bm
goto ad
af: *_i32(a,uint32(b)+64)=y
goto C
D:switch an-1{case 0:p=8587641
goto e
case 1:goto ag
case 2:goto ah
case 3:goto ai
default:}
p=8646069
e: *_i32(a,uint32(b)+16)=p
bC= *_i32(a,uint32(b)+uint32(_consts[3]))
*_i32(a,uint32(b)+20)=bC
Fn423(m,0,8615949,b+16)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
S=l
goto R
ai:p=8402340
goto e
ah:p=8435259
goto e
ag:p=8846065
goto e
aj:z=ap
goto l
m:ar= *_i32(a,uint32(q)+24)
if ar!=0{q=ar
goto E
}
goto aj
F:Fn1530(m,z,9090332)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto G
H:Fn1530(m,z,8419902)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto I
J:bP= *_i32(a,uint32(as)+20)
at=bP
goto K
L:aA=av
aB=0
goto N
O:Q=g
goto g
P:bX= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[bX].(func(*base.Module,int32))(m,g)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
e=l
goto c
S:Fn1798(m,S)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto o
goto o
}
func Fn3106(m*base.Module,l0 int32,l1 int32){a:=m.M
var b6,b,h,b7,b8,c,b9,ay,ca,cb,cc,cd,ce,az,cf,aA int32
var aB,A,aC,cg,B,ch,C,ci,cj,aD,D,ck,E,F,aE,G int32
var cl,cm,cn,aF,co,aG,aH,i,cp,aI,H,cq,cr,cs,aJ,ct int32
var aK,aL,cu,cv,cw,cx,cy,cz,aM,cA,aN,cB,cC,j,cD,aO int32
var aP,cE,cF,cG,aQ,cH,aR,aS,aT,cI,cJ,k,aU,aV,I,cK int32
var cL,cM,aW,cN,aX,aY,aZ,cO,cP,J,a0,cQ,K,cR,L,cS int32
var cT,a1,N,cU,O,P,a2,Q,cV,cW,cX,a3,cY,a4,a5,a6 int32
var l,cZ,a7,n,c0,c1,c2,a8,c3,a9,ba,c4,bb,bc,R,bd int32
var S,c5,c6,c7,be,c8,bf,bg,bh,c9,da,db,d,dc,T,bi int32
var U,dd,V,de,df,bj,dg,o,W,bk,e,p,X,bl,Y,dh int32
var Z,di,dj,bm,dk,bn,bo,bp,bq,aa,dl,dm,br,dn,bs,q int32
var do,bt,ab,ac,dp,ad,dq,dr,bu,ds,bv,bw,bx,dt,by,r int32
var ae,du,s,dv,dw,dx,bz,dy,bA,bB,dz,bC,bD,af,bE,ag int32
var dA,dB,dC,bF,dD,ah,bG,bH,f,dE,ai,bI,aj,dF,ak,dG int32
var dH,bJ,dI,al,t,bK,g,u,am,bL,an,dJ,ao,dK,dL,bM int32
var dM,bN,bO,bP,bQ,ap,dN,dO,bR,dP,bS,v,dQ,aq,bT,ar int32
var dR,as,dS,dT,bU,dU,bV,bW,at,dV,bX,au,av,dW int32
var dX,aw,w,bY,bZ,x,b0,b1,dY,dZ,ax,y,b2,b3,z,b4 int64
var b5,d0,d1,d2,d3,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee int64
var ef int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=b7,cd,cm,cr,cB,cF,cL,cW,c1,c6,de,di,dq,dw,dB,dG
_,_=dK,dS
b6=m.G0
b=b6-32
m.G0=b
*_i64(a,uint32(l0))=0
h=12
b7=Fn13743(m,l0,h,0)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
c= *_i32(a,uint32(l0))
b9= *_i32(a,uint32(c)+16)
ay=c+b9
ca= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(ay)+28)=ca
dX= *(*int64)(unsafe.Add(a,_consts[26]))
*_i64(a,uint32(ay)+20)=dX
*_i32(a,uint32(c)+16)=12
cb= *_i32(a,uint32(l1))
if 0<cb{goto h
}
cv= *_i32(a,uint32(l1)+4)
if cv<0{goto i
}
aP=15
cE= *_i32(a,uint32(l0)+4)
if uint32(cE)<=uint32(aP){goto j
}
aR=c
aS=h
k:aT=aS+aR
cI=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
*_u8(a,uint32(aT)+22)=uint8(cI)
cJ=int32(*(*uint16)(unsafe.Add(a,_consts[28])))
*_u16(a,uint32(aT)+20)=uint16(cJ)
k=aP
aU=l1+4
l:aV= *_i32(a,uint32(l0))
*_i32(a,uint32(aV)+16)=k
I=k+7
cK= *_i32(a,uint32(l0)+4)
if uint32(cK)<=uint32(I){goto m
}
aX=aV
aY=k
n:aZ=aX+aY
cO= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(aZ)+23)=cO
cP= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(aZ)+20)=cP
J= *_i32(a,uint32(l0))
*_i32(a,uint32(J)+16)=I
a0=b+31
ax=int64(*_i32(a,uint32(aU)))
if ax<0{goto o
}
cT=0
*_u8(a,uint32(b)+31)=uint8(cT)
a1=a0
z=ax
p:N=a1-1
b4=10
b5=base.I64_div_u_s(z,b4)
cU=base.I32_wrap_i64(z-b5*b4)|48
*_u8(a,uint32(N))=uint8(cU)
if 9<uint64(z){a1=N
z=b5
goto p
}
O=N
q:P=a0-O
a2= *_i32(a,uint32(J)+16)
Q=P+a2
cV= *_i32(a,uint32(l0)+4)
if uint32(cV)<=uint32(Q){goto r
}
a4=J
a5=a2
s:if P!=0{goto t
}
u:a6= *_i32(a,uint32(l0))
*_i32(a,uint32(a6)+16)=Q
l=a6
v:cZ=int32(*_u16(a,uint32(l1)+8))
if cZ==0{r=l
goto w
}
a7= *_i32(a,uint32(l)+16)
n=a7+2
c0= *_i32(a,uint32(l0)+4)
if uint32(c0)<=uint32(n){goto x
}
a9=l
ba=a7
y:c4=8236
*_u16(a,uint32(ba+a9)+20)=uint16(c4)
bb= *_i32(a,uint32(l0))
*_i32(a,uint32(bb)+16)=n
bc=bb
R=n
bd=l1+8
z:S=R+7
c5= *_i32(a,uint32(l0)+4)
if uint32(c5)<=uint32(S){goto A
}
bf=bc
bg=R
B:bh=bf+bg
c9= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(bh)+23)=c9
da= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(bh)+20)=da
db= *_i32(a,uint32(l0))
*_i32(a,uint32(db)+16)=S
d=Fn3090(m,bd,-1,b)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if d==0{goto C
}
p= *_i32(a,uint32(d)+16)
X= *_i32(a,uint32(l0))
if X!=0{goto D
}
Z=p
E:di=Fn13743(m,l0,Z,0)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
bm= *_i32(a,uint32(l0))
dk= *_i32(a,uint32(bm)+16)
bn=Z
bo=bm
bp=dk
F:if p!=0{goto G
}
H:aa= *_i32(a,uint32(l0))
*_i32(a,uint32(aa)+16)=bn
dl=int32(*_u8(a,uint32(d)+4))
if dl&64!=0{q=aa
goto b
}
dm= *_i32(a,uint32(d))
br=dm-1
*_i32(a,uint32(d))=br
if br!=0{q=aa
goto b
}
Fn11415(m,d)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
bs= *_i32(a,uint32(l0))
if bs!=0{q=bs
goto b
}
ad=1
I:dq=Fn13743(m,l0,ad,0)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
bu= *_i32(a,uint32(l0))
ds= *_i32(a,uint32(bu)+16)
bv=bu
bw=ds
bx=ad
J:dt=34
*_u8(a,uint32(bv+bw)+20)=uint8(dt)
by= *_i32(a,uint32(l0))
*_i32(a,uint32(by)+16)=bx
r=by
w:ae= *_i32(a,uint32(r)+16)
du=int32(*_u16(a,uint32(l1)+40))
if du==0{au=r
av=ae
goto d
}
s=ae+2
dv= *_i32(a,uint32(l0)+4)
if uint32(dv)<=uint32(s){goto K
}
bA=r
bB=ae
L:dz=8236
*_u16(a,uint32(bA+bB)+20)=uint16(dz)
bC= *_i32(a,uint32(l0))
*_i32(a,uint32(bC)+16)=s
bD=bC
af=s
bE=l1+40
M:ag=af+14
dA= *_i32(a,uint32(l0)+4)
if uint32(dA)<=uint32(ag){goto N
}
ah=bD
bG=af
O: *_i32(a,uint32(ah)+16)=ag
bH=ah+bG
d7= *(*int64)(unsafe.Add(a,_consts[33]))
*_i64(a,uint32(bH)+26)=d7
d8= *(*int64)(unsafe.Add(a,_consts[34]))
*_i64(a,uint32(bH)+20)=d8
f=Fn3090(m,bE,-1,b)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if f==0{goto P
}
u= *_i32(a,uint32(f)+16)
am= *_i32(a,uint32(l0))
if am!=0{goto Q
}
ao=u
R:dK=Fn13743(m,l0,ao,0)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
bM= *_i32(a,uint32(l0))
dM= *_i32(a,uint32(bM)+16)
bN=ao
bO=bM
bP=dM
S:if u!=0{goto T
}
U:ap= *_i32(a,uint32(l0))
*_i32(a,uint32(ap)+16)=bN
dN=int32(*_u8(a,uint32(f)+4))
if dN&64!=0{v=ap
goto c
}
dO= *_i32(a,uint32(f))
bR=dO-1
*_i32(a,uint32(f))=bR
if bR!=0{v=ap
goto c
}
Fn11415(m,f)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
bS= *_i32(a,uint32(l0))
if bS!=0{v=bS
goto c
}
as=1
V:dS=Fn13743(m,l0,as,0)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
bU= *_i32(a,uint32(l0))
dU= *_i32(a,uint32(bU)+16)
bV=dU
bW=bU
at=as
W:dV=34
*_u8(a,uint32(bV+bW)+20)=uint8(dV)
bX= *_i32(a,uint32(l0))
*_i32(a,uint32(bX)+16)=at
au=bX
av=at
d:dW=0
*_u8(a,uint32(au+av)+20)=uint8(dW)
m.G0=b+32
return
a:return
h:cc= *_i32(a,uint32(l0)+4)
if uint32(cc)<=20{goto X
}
aA=c
aB=h
Y: *_i64(a,uint32(aB+aA)+20)=2334393380926156399
A= *_i32(a,uint32(l0))
*_i32(a,uint32(A)+16)=20
aC=b+31
aw=int64(*_i32(a,uint32(l1)))
if aw<0{goto Z
}
cj=0
*_u8(a,uint32(b)+31)=uint8(cj)
aD=aC
x=aw
aa:D=aD-1
b0=10
b1=base.I64_div_u_s(x,b0)
ck=base.I32_wrap_i64(x-b1*b0)|48
*_u8(a,uint32(D))=uint8(ck)
if 9<uint64(x){aD=D
x=b1
goto aa
}
E=D
ab:F=aC-E
aE= *_i32(a,uint32(A)+16)
G=F+aE
cl= *_i32(a,uint32(l0)+4)
if uint32(cl)<=uint32(G){goto ac
}
aG=A
aH=aE
ad:if F!=0{goto ae
}
af:i= *_i32(a,uint32(l0))
*_i32(a,uint32(i)+16)=G
cp= *_i32(a,uint32(l1)+4)
if cp<0{l=i
goto v
}
aI= *_i32(a,uint32(i)+16)
H=aI+2
cq= *_i32(a,uint32(l0)+4)
if uint32(cq)<=uint32(H){goto ag
}
aK=i
aL=aI
ah:cu=8236
*_u16(a,uint32(aL+aK)+20)=uint16(cu)
k=H
aU=l1+4
goto l
X:cd=Fn13743(m,l0,20,0)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
az= *_i32(a,uint32(l0))
cf= *_i32(a,uint32(az)+16)
aA=az
aB=cf
goto Y
Z:cg=0
*_u8(a,uint32(b)+31)=uint8(cg)
B=b+30
w=0-aw
ai:bY=10
bZ=base.I64_div_u_s(w,bY)
ch=base.I32_wrap_i64(w-bZ*bY)|48
*_u8(a,uint32(B))=uint8(ch)
C=B-1
if 9<uint64(w){B=C
w=bZ
goto ai
}
ci=45
*_u8(a,uint32(C))=uint8(ci)
E=C
goto ab
ac:cm=Fn13743(m,l0,G,0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
aF= *_i32(a,uint32(l0))
co= *_i32(a,uint32(aF)+16)
aG=aF
aH=co
goto ad
ae:base.MemoryCopy(m,aG+aH+20,E,F)
goto af
ag:cr=Fn13743(m,l0,H,0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
aJ= *_i32(a,uint32(l0))
ct= *_i32(a,uint32(aJ)+16)
aK=aJ
aL=ct
goto ah
i:cw=int32(*_u16(a,uint32(l1)+8))
if cw!=0{goto aj
}
cx=int32(*_u16(a,uint32(l1)+40))
if cx!=0{goto ak
}
cy=int32(*_u8(a,uint32(c)+4))
if cy&64!=0{goto e
}
cz= *_i32(a,uint32(c))
aM=cz-1
*_i32(a,uint32(c))=aM
if aM!=0{goto e
}
Fn11415(m,c)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
e: *_i64(a,uint32(l0))=0
aN=14
cB=Fn13743(m,l0,aN,0)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
j= *_i32(a,uint32(l0))
cD= *_i32(a,uint32(j)+16)
*_i32(a,uint32(j)+16)=14
aO=cD+j
dY= *(*int64)(unsafe.Add(a,_consts[35]))
*_i64(a,uint32(aO)+20)=dY
dZ= *(*int64)(unsafe.Add(a,_consts[36]))
*_i64(a,uint32(aO)+26)=dZ
au=j
av=aN
goto d
aj:bc=c
R=12
bd=l1+8
goto z
ak:bD=c
af=h
bE=l1+40
goto M
j:cF=Fn13743(m,l0,15,0)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
aQ= *_i32(a,uint32(l0))
cH= *_i32(a,uint32(aQ)+16)
aR=aQ
aS=cH
goto k
m:cL=Fn13743(m,l0,I,0)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
aW= *_i32(a,uint32(l0))
cN= *_i32(a,uint32(aW)+16)
aX=aW
aY=cN
goto n
o:cQ=0
*_u8(a,uint32(b)+31)=uint8(cQ)
K=b+30
y=0-ax
al:b2=10
b3=base.I64_div_u_s(y,b2)
cR=base.I32_wrap_i64(y-b3*b2)|48
*_u8(a,uint32(K))=uint8(cR)
L=K-1
if 9<uint64(y){K=L
y=b3
goto al
}
cS=45
*_u8(a,uint32(L))=uint8(cS)
O=L
goto q
r:cW=Fn13743(m,l0,Q,0)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
a3= *_i32(a,uint32(l0))
cY= *_i32(a,uint32(a3)+16)
a4=a3
a5=cY
goto s
t:base.MemoryCopy(m,a4+a5+20,O,P)
goto u
x:c1=Fn13743(m,l0,n,0)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
a8= *_i32(a,uint32(l0))
c3= *_i32(a,uint32(a8)+16)
a9=a8
ba=c3
goto y
A:c6=Fn13743(m,l0,S,0)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
be= *_i32(a,uint32(l0))
c8= *_i32(a,uint32(be)+16)
bf=be
bg=c8
goto B
f:ac=ab+1
dp= *_i32(a,uint32(l0)+4)
if uint32(ac)<uint32(dp){bv=bt
bw=ab
bx=ac
goto J
}
ad=ac
goto I
C:T= *_i32(a,uint32(l0))
if T==0{goto am
}
bi= *_i32(a,uint32(T)+16)
U=bi+53
dd= *_i32(a,uint32(l0)+4)
if uint32(U)<uint32(dd){o=T
W=U
bk=bi
goto an
}
V=U
ao:de=Fn13743(m,l0,V,0)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
bj= *_i32(a,uint32(l0))
dg= *_i32(a,uint32(bj)+16)
o=bj
W=V
bk=dg
an: *_i32(a,uint32(o)+16)=W
e=o+bk
d0= *(*int64)(unsafe.Add(a,_consts[37]))
*_i64(a,uint32(e)+65)=d0
d1= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(e)+60)=d1
d2= *(*int64)(unsafe.Add(a,_consts[39]))
*_i64(a,uint32(e)+52)=d2
d3= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(e)+44)=d3
d4= *(*int64)(unsafe.Add(a,_consts[41]))
*_i64(a,uint32(e)+36)=d4
d5= *(*int64)(unsafe.Add(a,_consts[42]))
*_i64(a,uint32(e)+28)=d5
d6= *(*int64)(unsafe.Add(a,_consts[43]))
*_i64(a,uint32(e)+20)=d6
bt=o
ab=W
goto f
am:V=53
goto ao
D:bl= *_i32(a,uint32(X)+16)
Y=bl+p
dh= *_i32(a,uint32(l0)+4)
if uint32(Y)<uint32(dh){bn=Y
bo=X
bp=bl
goto F
}
Z=Y
goto E
G:bq=20
base.MemoryCopy(m,bo+bp+bq,d+bq,p)
goto H
b:do= *_i32(a,uint32(q)+16)
bt=q
ab=do
goto f
K:dw=Fn13743(m,l0,s,0)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
bz= *_i32(a,uint32(l0))
dy= *_i32(a,uint32(bz)+16)
bA=bz
bB=dy
goto L
N:dB=Fn13743(m,l0,ag,0)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
bF= *_i32(a,uint32(l0))
dD= *_i32(a,uint32(bF)+16)
ah=bF
bG=dD
goto O
g:ar=aq+1
dR= *_i32(a,uint32(l0)+4)
if uint32(ar)<uint32(dR){bV=aq
bW=bT
at=ar
goto W
}
as=ar
goto V
P:ai= *_i32(a,uint32(l0))
if ai==0{goto ap
}
bI= *_i32(a,uint32(ai)+16)
aj=bI+54
dF= *_i32(a,uint32(l0)+4)
if uint32(aj)<uint32(dF){al=aj
t=ai
bK=bI
goto aq
}
ak=aj
ar:dG=Fn13743(m,l0,ak,0)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
bJ= *_i32(a,uint32(l0))
dI= *_i32(a,uint32(bJ)+16)
al=ak
t=bJ
bK=dI
aq: *_i32(a,uint32(t)+16)=al
g=t+bK
d9= *(*int64)(unsafe.Add(a,_consts[44]))
*_i64(a,uint32(g)+66)=d9
ea= *(*int64)(unsafe.Add(a,_consts[45]))
*_i64(a,uint32(g)+60)=ea
eb= *(*int64)(unsafe.Add(a,_consts[46]))
*_i64(a,uint32(g)+52)=eb
ec= *(*int64)(unsafe.Add(a,_consts[47]))
*_i64(a,uint32(g)+44)=ec
ed= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(g)+36)=ed
ee= *(*int64)(unsafe.Add(a,_consts[49]))
*_i64(a,uint32(g)+28)=ee
ef= *(*int64)(unsafe.Add(a,_consts[50]))
*_i64(a,uint32(g)+20)=ef
aq=al
bT=t
goto g
ap:ak=54
goto ar
Q:bL= *_i32(a,uint32(am)+16)
an=bL+u
dJ= *_i32(a,uint32(l0)+4)
if uint32(an)<uint32(dJ){bN=an
bO=am
bP=bL
goto S
}
ao=an
goto R
T:bQ=20
base.MemoryCopy(m,bO+bP+bQ,f+bQ,u)
goto U
c:dQ= *_i32(a,uint32(v)+16)
aq=dQ
bT=v
goto g
}
func Fn3706(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,bq,b,br,bs,bt,bu,bv,bw,O,bx,Z,by,i,bz,bA int32
var aa,bB,bC,P,ab,Q,ac,bD,bE,ad,ae,R,q,af,ag,ah int32
var bF,ai,r,bG,j,bH,aj,bI,bJ,bK,bL,k,ak,bM,z,bN int32
var al,am,bO,f,an,ao,ap,bP,aq,ar,bQ,bR,bS,as,c,bT int32
var at,bU,bV,bW,A,bX,au,av,bY,aw,ax,ay,az,bZ,aA,aB int32
var b0,b1,b2,aC,d,b3,b4,b5,B,b6,aD,aE,b7,s,aF,aG int32
var aH,b8,aI,aJ,b9,ca,cb,aK,e,cc,l,cd,aL,ce,cf,cg int32
var ch,n,ci,cj,ck,aM,cl,C,aN,cm,cn,aO,aP,aQ,aR,co int32
var aS,cp,o,cq,D,t,cr,S,aT,cs,ct,p,u,aU,cu,aV int32
var h,cv,cw,aW,cx,E,cy,cz,T,cA,F,cB,cC,G,cD,H int32
var cE,cF,I,cG,cH,cI,aX,cJ,cK,cL,aY,cM,aZ,cN,cO,cP int32
var U,a0,cQ,cR,v,a1,a2,a3,cS,a4,cT,cU,w,cV,cW,g int32
var cX,cY,V,a5,cZ,c0,c1,a6,c2,c3,c4,c5,c6,a7,c7,a8 int32
var c8,a9,c9,da,ba,bb,db,dc,bc,dd,de,df,dg,J,W,x int32
var dh,di,dj,bd,X,be,K,bf,dk,dl,dm,dn,do,dp,dq,bg int32
var bh,bi,bj,dr,ds,bk,dt,bl,du,bm,bn,Y,dv,bo,dw,dx int32
var dy int32
var L,dz,y,bp int64
N=0
bq=m.G0
b=bq-112
m.G0=b
br= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+84))=b+92
*_i32(a,uint32(b+80))=b+96
*_i32(a,uint32(b)+92)=N
bs= *(*int32)(unsafe.Add(a,_consts[51]))
*_i32(a,uint32(b)+68)=bs
*_i32(a,uint32(b)+76)=b+100
*_i32(a,uint32(b)+72)=b+104
*_i32(a,uint32(b)+64)=b+108
bt=Fn11538(m,br,9600795,b- -64)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt!=0{goto b
}
bv= *_i32(a,uint32(b)+108)
bw= *_i32(a,uint32(bv))
O=bw-24
bx= *_i32(a,uint32(O))
if bx==0{goto t
}
i= *_i32(a,uint32(b)+96)
bz= *_i32(a,uint32(i)+24)
if bz==0{goto u
}
aa= *_i32(a,uint32(i)+8)
if aa&4!=0{goto v
}
P= *_i32(a,uint32(i)+20)
if P==0{goto g
}
ab= *_i32(a,uint32(i)+16)
Q=0
w:ac=Q+ab
bD=int32(*_u8(a,uint32(ac+8)))
if bD!=0{goto x
}
y:ad=Q+32
if P<<5!=ad{Q=ad
goto w
}
ae=ab
R=P
z:if R==0{goto g
}
q=ae
af=R
A:ag=int32(*_u8(a,uint32(q)+8))
switch ag{case 0:goto f
default:ai=ag
r=q
case 10:goto B
}
C:if ai&255!=7{goto D
}
j= *_i32(a,uint32(r))
bH= *_i32(a,uint32(j))
if uint32(bH)<2{goto E
}
aj=Fn13279(m,j)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
*_i32(a,uint32(r)+8)=775
*_i32(a,uint32(r))=aj
bJ=int32(*_u8(a,uint32(j)+4))
if bJ&64!=0{k=aj
goto i
}
bK= *_i32(a,uint32(j))
*_i32(a,uint32(j))=bK-1
bL= *_i32(a,uint32(r))
k=bL
i:ak= *_i32(a,uint32(k)+24)
if uint32(ak-4)<=4294967293{goto F
}
z=Fn13251(m,k,9138449,6)
a=m.M
if z==0{goto G
}
al=int32(*_u8(a,uint32(z)+8))
if al==10{goto H
}
f=z
an=al
I:if an&255!=6{goto J
}
at= *_i32(a,uint32(f))
bU= *_i32(a,uint32(at)+16)
bV=Fn37997(m,at+20)
a=m.M
if bU!=bV{goto K
}
A=Fn13251(m,k,8914861,7)
a=m.M
if A==0{goto L
}
au=int32(*_u8(a,uint32(A)+8))
if au==10{goto M
}
aw=A
ax=au
N:if ax&255!=4{goto O
}
L= *_i64(a,uint32(aw))
if uint64(L-1)<3{goto j
}
if L==18{goto j
}
Fn11511(m,3,9261813,0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b:m.G0=b+112
return
a:return
t:Z=0
Fn13876(m,Z,9048938,Z)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto b
u:Fn11516(m,3)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto b
P:Fn11511(m,3,8528460,0)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
goto b
Q:Fn11511(m,3,8528490,0)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
goto b
g:aR= *_i32(a,uint32(b)+92)
if aR==0{o=N
goto k
}
co= *_i32(a,uint32(O))
aS=Fn3674(m,co,aR,4)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if aS!=0{o=aS
goto k
}
*_i32(a,uint32(l1)+8)=2
goto b
v:bB= *_i32(a,uint32(i)+16)
bC= *_i32(a,uint32(i)+20)
ae=bB
R=bC
goto z
x:bE= *_i32(a,uint32(ac+24))
if bE!=0{goto Q
}
goto y
f:aQ=af-1
if aQ!=0{q=q+(32-aa<<2&16)
af=aQ
goto A
}
goto g
B:ah= *_i32(a,uint32(q))
bF=int32(*_u8(a,uint32(ah)+16))
ai=bF
r=ah+8
goto C
D:Fn11510(m,3,8528954,0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto b
E:k=j
goto i
F:Fn11511(m,3,9583945,0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto b
G:Fn11511(m,3,8714933,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto b
H:am= *_i32(a,uint32(z))
bO=int32(*_u8(a,uint32(am)+16))
f=am+8
an=bO
goto I
J:ao=int32(*_u8(a,uint32(f)+8))
if ao==10{goto R
}
aq=f
ar=ao
S:switch ar&255-2{case 0:goto T
case 1:goto U
case 2:goto V
case 3:goto W
case 4:goto X
case 5:goto Y
case 6:goto Z
case 7:goto aa
case 8,9,13,15:goto ab
case 10:goto ac
case 11:goto ad
case 12:goto ae
case 14:goto af
case 16:goto ag
case 17:goto ah
default:as=8793884
}
ai:c=as
c: *_i32(a,uint32(b)+48)=c
Fn11510(m,3,8756762,b+48)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto b
ag:as=8787396
goto ai
U:c=8879606
goto c
T:c=8905609
goto c
ab:base.Wasm_trap_unreachable()
for{}
ah:c=8524527
goto c
af:c=9023364
goto c
ae:c=9017202
goto c
Y:c=8423666
goto c
ad:c=8952703
goto c
ac:c=8952984
goto c
aa:c=8987399
goto c
X:c=8850815
goto c
W:c=8524692
goto c
V:c=8482294
goto c
Z:bQ= *_i32(a,uint32(aq))
bR= *_i32(a,uint32(bQ)+16)
bS= *_i32(a,uint32(bR)+4)
c=bS+20
goto c
R:ap= *_i32(a,uint32(f))
bP=int32(*_u8(a,uint32(ap)+16))
aq=ap+8
ar=bP
goto S
K:Fn11511(m,3,8582554,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto b
L:Fn11511(m,3,8714878,0)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto b
M:av= *_i32(a,uint32(A))
bY=int32(*_u8(a,uint32(av)+16))
aw=av+8
ax=bY
goto N
O:ay=int32(*_u8(a,uint32(f)+8))
if ay==10{goto aj
}
aA=f
aB=ay
ak:switch aB&255-2{case 0:goto al
case 1:goto am
case 2:goto an
case 3:goto ao
case 4:goto ap
case 5:goto aq
case 6:goto ar
case 7:goto as
case 8,9,13,15:goto at
case 10:goto au
case 11:goto av
case 12:goto aw
case 14:goto ax
case 16:goto ay
case 17:goto az
default:aC=8793884
}
aA:d=aC
d: *_i32(a,uint32(b)+32)=d
Fn11510(m,3,8753407,b+32)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto b
ay:aC=8787396
goto aA
am:d=8879606
goto d
al:d=8905609
goto d
at:base.Wasm_trap_unreachable()
for{}
az:d=8524527
goto d
ax:d=9023364
goto d
aw:d=9017202
goto d
aq:d=8423666
goto d
av:d=8952703
goto d
au:d=8952984
goto d
as:d=8987399
goto d
ap:d=8850815
goto d
ao:d=8524692
goto d
an:d=8482294
goto d
ar:b0= *_i32(a,uint32(aA))
b1= *_i32(a,uint32(b0)+16)
b2= *_i32(a,uint32(b1)+4)
d=b2+20
goto d
aj:az= *_i32(a,uint32(f))
bZ=int32(*_u8(a,uint32(az)+16))
aA=az+8
aB=bZ
goto ak
j:if ak!=3{goto l
}
if L!=18{goto l
}
Fn11511(m,3,9261701,0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto b
l:B=Fn13251(m,k,8580746,6)
a=m.M
if B==0{goto aB
}
aD=int32(*_u8(a,uint32(B)+8))
if aD==10{goto aC
}
s=B
aF=aD
aD:if aF&255!=7{goto aE
}
l= *_i32(a,uint32(s))
cd= *_i32(a,uint32(l))
if uint32(cd)<2{goto aF
}
aL=Fn13279(m,l)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
*_i32(a,uint32(s)+8)=775
*_i32(a,uint32(s))=aL
cf=int32(*_u8(a,uint32(l)+4))
if cf&64!=0{n=aL
goto m
}
cg= *_i32(a,uint32(l))
*_i32(a,uint32(l))=cg-1
ch= *_i32(a,uint32(s))
n=ch
m:ci= *_i32(a,uint32(n)+24)
if ci==0{goto aG
}
ck=int32(*_u8(a,uint32(n)+8))
if ck&4!=0{goto f
}
aM= *_i32(a,uint32(n)+20)
if aM==0{goto f
}
cl= *_i32(a,uint32(n)+16)
C=cl+24
aN=aM<<5
aH:cm=int32(*_u8(a,uint32(C-16)))
if cm!=0{goto aI
}
aJ:aO=32
aP=aN-aO
if aP!=0{C=C+aO
aN=aP
goto aH
}
goto f
aB:if L==18{goto f
}
Fn11511(m,3,9261585,0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto b
aC:aE= *_i32(a,uint32(B))
b7=int32(*_u8(a,uint32(aE)+16))
s=aE+8
aF=b7
goto aD
aE:aG=int32(*_u8(a,uint32(f)+8))
if aG==10{goto aK
}
aI=f
aJ=aG
aL:switch aJ&255-2{case 0:goto aM
case 1:goto aN
case 2:goto aO
case 3:goto aP
case 4:goto aQ
case 5:goto aR
case 6:goto aS
case 7:goto aT
case 8,9,13,15:goto aU
case 10:goto aV
case 11:goto aW
case 12:goto aX
case 14:goto aY
case 16:goto aZ
case 17:goto a0
default:aK=8793884
}
a1:e=aK
e: *_i32(a,uint32(b)+16)=e
Fn11510(m,3,8752010,b+16)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto b
aZ:aK=8787396
goto a1
aN:e=8879606
goto e
aM:e=8905609
goto e
aU:base.Wasm_trap_unreachable()
for{}
a0:e=8524527
goto e
aY:e=9023364
goto e
aX:e=9017202
goto e
aR:e=8423666
goto e
aW:e=8952703
goto e
aV:e=8952984
goto e
aT:e=8987399
goto e
aQ:e=8850815
goto e
aP:e=8524692
goto e
aO:e=8482294
goto e
aS:b9= *_i32(a,uint32(aI))
ca= *_i32(a,uint32(b9)+16)
cb= *_i32(a,uint32(ca)+4)
e=cb+20
goto e
aK:aH= *_i32(a,uint32(f))
b8=int32(*_u8(a,uint32(aH)+16))
aI=aH+8
aJ=b8
goto aL
aF:n=l
goto m
aG:Fn11511(m,3,8395525,0)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto b
aI:cn= *_i32(a,uint32(C))
if cn!=0{goto P
}
goto aJ
k:cq= *_i32(a,uint32(b)+96)
D= *_i32(a,uint32(cq)+24)
t=Fn11465(m,D+1,4,0)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
S= *_i32(a,uint32(b)+96)
aT= *_i32(a,uint32(S)+20)
if aT!=0{goto a2
}
a3: *_i32(a,uint32(t+D<<2))=0
db= *_i32(a,uint32(O))
dc= *_i32(a,uint32(b)+104)
bc=Fn35927(m,db,dc,t,o)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if bc!=0{goto a4
}
*_i32(a,uint32(l1)+8)=3
J=D
n:if J!=0{goto a5
}
a6:Fn11415(m,t)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if o==0{goto b
}
bm= *_i32(a,uint32(o))
if bm!=0{goto a7
}
o:Fn11415(m,o)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
goto b
a2:cs= *_i32(a,uint32(S)+8)
ct= *_i32(a,uint32(S)+16)
p=ct
u=N
aU=aT
a8:cu=int32(*_u8(a,uint32(p)+8))
if cu!=0{goto a9
}
ba=u
ba:bb=aU-1
if bb!=0{p=p+(32-cs<<2&16)
u=ba
aU=bb
goto a8
}
goto a3
a9:aV=0
h=t+u<<2
cv=Fn11465(m,1,12,aV)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
*_i32(a,uint32(h))=cv
aW=0
cx= *_i32(a,uint32(p))
E=Fn13251(m,cx,9138449,6)
a=m.M
if E==aW{T=aW
goto p
}
cy=int32(*_u8(a,uint32(E)+8))
if cy!=10{goto bb
}
cz= *_i32(a,uint32(E))
T=cz+8
p:cA= *_i32(a,uint32(p))
F=Fn13251(m,cA,8914861,7)
a=m.M
if F==0{G=aV
goto q
}
cB=int32(*_u8(a,uint32(F)+8))
if cB!=10{goto bc
}
cC= *_i32(a,uint32(F))
G=cC+8
q:cD= *_i32(a,uint32(p))
H=Fn13251(m,cD,8580746,6)
a=m.M
if H==0{goto bd
}
cE=int32(*_u8(a,uint32(H)+8))
if cE!=10{I=H
goto r
}
cF= *_i32(a,uint32(H))
I=cF+8
r:cG= *_i32(a,uint32(h))
cH= *_i32(a,uint32(G))
cI=int32(*_u8(a,uint32(cH)+uint32(_consts[52])))
*_i32(a,uint32(cG))=cI
aX= *_i32(a,uint32(T))
cJ= *_i32(a,uint32(aX)+16)
cK=Fn11472(m,aX+20,cJ)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
aY= *_i32(a,uint32(h))
*_i32(a,uint32(aY)+4)=cK
dz= *_i64(a,uint32(G))
if dz==18{goto be
}
cM= *_i32(a,uint32(I))
aZ= *_i32(a,uint32(cM)+24)
cN=Fn11465(m,aZ+1,4,0)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP= *_i32(a,uint32(h))
*_i32(a,uint32(cP)+8)=cN
U= *_i32(a,uint32(I))
a0= *_i32(a,uint32(U)+20)
if a0!=0{goto bf
}
bg:c9= *_i32(a,uint32(h))
da= *_i32(a,uint32(c9)+8)
*_i32(a,uint32(da+aZ<<2))=0
bh:ba=u+1
goto ba
bb:T=E
goto p
bc:G=F
goto q
bd:I=0
goto r
be: *_i32(a,uint32(aY)+8)=0
goto bh
bf:cQ= *_i32(a,uint32(U)+8)
cR= *_i32(a,uint32(U)+16)
v=cR
a1=a0
y=0
bi:a2=int32(*_u8(a,uint32(v+8)))
if a2!=6{goto bj
}
w= *_i32(a,uint32(v))
cV=int32(*_u8(a,uint32(w)+4))
if cV&64!=0{g=w
goto s
}
cW= *_i32(a,uint32(w))
*_i32(a,uint32(w))=cW+1
g=w
s:cX=Fn11465(m,1,8,0)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
V=base.I32_wrap_i64(y)<<2
a5= *_i32(a,uint32(h))
cZ= *_i32(a,uint32(a5)+8)
*_i32(a,uint32(V+cZ))=cX
c0= *_i32(a,uint32(a5)+8)
c1= *_i32(a,uint32(c0+V))
a6= *_i32(a,uint32(g)+16)
*_i32(a,uint32(c1))=a6
c2=Fn11472(m,g+20,a6)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4= *_i32(a,uint32(h))
c5= *_i32(a,uint32(c4)+8)
c6= *_i32(a,uint32(c5+V))
*_i32(a,uint32(c6)+4)=c2
a7= *_i32(a,uint32(g)+4)
if a7&64!=0{goto h
}
c7= *_i32(a,uint32(g))
a8=c7-1
*_i32(a,uint32(g))=a8
if a8!=0{goto h
}
if a7&128!=0{goto bk
}
Fn11415(m,g)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
h:bp=y+1
bl:a9=a1-1
if a9!=0{v=v+(32-cQ<<2&16)
a1=a9
y=bp
goto bi
}
goto bg
bj:if a2==0{bp=y
goto bl
}
a3=Fn13649(m,v)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if a3!=0{g=a3
goto s
}
a4=2
*_i32(a,uint32(l1)+8)=a4
cT= *_i32(a,uint32(h))
cU= *_i32(a,uint32(cT)+8)
*_i32(a,uint32(cU+base.I32_wrap_i64(y)<<(uint(a4)%32)))=0
J=u+1
goto n
bk:Fn38023(m,g)
a=m.M
goto h
a4:de=Fn35913(m,bc)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
*_i32(a,uint32(b))=de
Fn10898(m,0,2,8620876,b)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
J=D
goto n
a5:W=0
bm:x=t+W<<2
dh= *_i32(a,uint32(x))
di= *_i32(a,uint32(dh)+4)
Fn11415(m,di)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
bd= *_i32(a,uint32(x))
X= *_i32(a,uint32(bd)+8)
if X!=0{goto bn
}
bk=bd
bo:Fn11415(m,bk)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
bl=W+1
if bl!=J{W=bl
goto bm
}
goto a6
bn:be= *_i32(a,uint32(X))
if be!=0{goto bp
}
bj=X
bq:Fn11415(m,bj)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
ds= *_i32(a,uint32(x))
bk=ds
goto bo
bp:K=0
bf=be
br:dk= *_i32(a,uint32(bf)+4)
Fn11415(m,dk)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm= *_i32(a,uint32(x))
dn= *_i32(a,uint32(dm)+8)
do= *_i32(a,uint32(dn+K))
Fn11415(m,do)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq= *_i32(a,uint32(x))
bg= *_i32(a,uint32(dq)+8)
bh=4
bi= *_i32(a,uint32(bg+K+bh))
if bi!=0{K=K+bh
bf=bi
goto br
}
bj=bg
goto bq
a7:bn=bm
Y=o+4
bs:Fn35919(m,bn)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
bo= *_i32(a,uint32(Y))
if bo!=0{bn=bo
Y=Y+4
goto bs
}
goto o
goto o
}
func Fn4722(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var a1,d,aq,ac,ad,a2,e,ar,b,c,as,ae,W,v,at,a3 int32
var J,au,af,w,av,K,aw,x,ax,L,ag,X,q,ah,ay,az int32
var aA,aB,a4,r,aC,ai,g,y,N,z,aD,O,aE,aj,A,aF int32
var P,aG,B,aH,C,aI,Q,ak,Y,D,al,aJ,aK,aL,a5,s int32
var aM,aN,am,f,Z,R,aO,S,E,aP,T,aQ,aR,F,aS,aT int32
var aU,an,aa,k,l,aV,G,ao,ab,aW,aX,a6,aY,a7,t,aZ int32
var U,V,ap,a0,a8,h,i,j,n,o,p,H,u,I,a9 int32
a1=m.G0
d=a1-16
m.G0=d
aq= *_i32(a,uint32(l1))
ac= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(l4))
a2=int32(uint32(ad)>>1)
*_u16(a,uint32(d)+14)=uint16(a2)
e=aq+ac
if aq==0{goto y
}
ar=l2+l3<<2-4
b=l2
c=ac
as=ad
z:if as&1!=0{goto A
}
V=c+1
ap=int32(*_u8(a,uint32(c)))
if ap==38{goto B
}
if uint32((ap-32)&255)<=94{goto C
}
*_i32(a,uint32(b))= -1
D:h=b+4
i=V
j=0
a:if uint32(e)<=uint32(i){n=h
o=i
p=j
goto c
}
if uint32(h)<uint32(ar){b=h
c=i
as=j
goto z
}
n=h
o=i
p=j
c:if o!=e{H=n
u=o
I=p
goto d
}
if p==0{H=n
u=o
I=p
goto d
}
*_i32(a,uint32(n))= -1
H=n+4
u=o
I=1
d: *_i32(a,uint32(l0))=u
*_i32(a,uint32(l1))=e-u
a9=int32(*_u16(a,uint32(d)+14))
*_i32(a,uint32(l4))=a9<<1|I
m.G0=d+16
return(H-l2)>>2
y:n=l2
o=ac
p=ad&1
goto c
A:ae=1
if ar-b<16{goto E
}
W=c+1
v=int32(*_u8(a,uint32(c)))
at=v-65
if uint32(at&255)<26{J=at
goto e
}
if uint32((v-97)&255)<=25{goto F
}
if uint32((v-48)&255)<=9{goto G
}
switch v-43{case 0:J=62
goto e
case 1:goto H
case 2:goto I
default:k=b
l=W
}
b: *_i32(a,uint32(k))= -1
aV=0
*_u16(a,uint32(d)+14)=uint16(aV)
h=k+4
i=l
j=aV
goto a
E:n=b
o=c
p=ae
goto c
J:G=(T&255<<6|Y<<12|aa)&65535
ao=G&64512
ab=d+14
aW=int32(*_u16(a,uint32(ab)))
if aW!=0{goto K
}
t=f
L:if ao!=56320{goto M
}
*_i32(a,uint32(t))= -1
U=t+4
m:h=U
i=aR
j=1
goto a
e:if W==e{goto N
}
af=c+2
w=int32(*_u8(a,uint32(c)+1))
av=w-65
if uint32(av&255)<26{K=av
goto f
}
if uint32((w-97)&255)<=25{goto O
}
if uint32((w-48)&255)<=9{goto P
}
switch w-43{case 0:K=62
goto f
case 1:goto Q
default:k=b
l=af
goto b
}
F:J=v-71
goto e
G:J=v+4
goto e
H:J=63
goto e
I:a3=int32(*_u16(a,uint32(d)+14))
if a3!=0{k=b
l=W
goto b
}
h=b
i=W
j=0
goto a
N: *_i32(a,uint32(b))= -1
au=0
*_u16(a,uint32(d)+14)=uint16(au)
H=b+4
u=e
I=au
goto d
f:if af==e{k=b
l=af
goto b
}
aw=c+3
x=int32(*_u8(a,uint32(c)+2))
ax=x-65
if uint32(ax&255)<26{L=ax
goto g
}
if uint32((x-97)&255)<=25{goto R
}
if uint32((x-48)&255)<=9{goto S
}
switch x-43{case 0:L=62
goto g
case 1:goto T
default:k=b
l=aw
goto b
}
O:K=w-71
goto f
P:K=w+4
goto f
Q:K=63
goto f
g:ag=255
X=L&ag
q=K&ag<<4|J&ag<<10|int32(uint32(X)>>2)
ah=q&64512
ay=int32(*_u16(a,uint32(d)+14))
if ay!=0{goto U
}
r=b
V:if ah!=56320{goto W
}
*_i32(a,uint32(r))= -1
ai=r+4
o:g=ai
y=0
p:if aw==e{goto X
}
N=c+4
z=int32(*_u8(a,uint32(c)+3))
aD=z-65
if uint32(aD&255)<26{O=aD
goto h
}
if uint32((z-97)&255)<=25{goto Y
}
if uint32((z-48)&255)<=9{goto Z
}
switch z-43{case 0:O=62
goto h
case 1:goto aa
case 2:goto ab
default:C=N
}
i: *_i32(a,uint32(g))= -1
aI=0
*_u16(a,uint32(d)+14)=uint16(aI)
h=g+4
i=C
j=aI
goto a
R:L=x-71
goto g
S:L=x+4
goto g
T:L=63
goto g
U:az=b+4
if ah!=56320{*_i32(a,uint32(b))= -1
a4=0
*_u16(a,uint32(d)+14)=uint16(a4)
r=az
goto V
}
aA=1023
*_i32(a,uint32(b))=q&aA|ay&aA<<10+65536
aB=0
*_u16(a,uint32(d)+14)=uint16(aB)
g=az
y=aB
goto p
ac:aC=r+4
if q==38{goto q
}
if 94<uint32((q-32)&65535){goto q
}
*_i32(a,uint32(r))= -1
ai=aC
goto o
W:if ah!=55296{goto ac
}
*_u16(a,uint32(d)+14)=uint16(q)
g=r
y=q
goto p
q: *_i32(a,uint32(r))=q
ai=aC
goto o
ad:S=c+7
E=int32(*_u8(a,uint32(c)+6))
aP=E-65
if uint32(aP&255)<26{T=aP
goto j
}
if uint32((E-97)&255)<=25{goto ae
}
if uint32((E-48)&255)<=9{goto af
}
switch E-43{case 0:T=62
goto j
case 1:goto ag
case 2:goto ah
default:k=f
l=S
goto b
}
r:n=aO
o=e
p=ae
goto c
n: *_i32(a,uint32(R))= -1
aO=R+4
goto r
X:if X&3!=0{R=g
goto n
}
if y&65535!=0{R=g
goto n
}
n=g
o=e
p=ae
goto c
k:ak=255
Y=Q&ak
D=O&ak<<8|X<<14|P&ak<<2|int32(uint32(Y)>>4)
al=D&64512
if y&65535!=0{goto ai
}
s=g
aj:if al!=56320{goto ak
}
*_i32(a,uint32(s))= -1
am=s+4
s:f=am
Z=0
t:if aG!=e{goto ad
}
if Y&15!=0{goto al
}
if Z&65535==0{aO=f
goto r
}
R=f
goto n
am:Q=63
goto k
h:if N==e{goto an
}
aj=c+5
A=int32(*_u8(a,uint32(c)+4))
aF=A-65
if uint32(aF&255)<26{P=aF
goto l
}
if uint32((A-97)&255)<=25{goto ao
}
if uint32((A-48)&255)<=9{goto ap
}
switch A-43{case 0:P=62
goto l
case 1:goto aq
default:C=aj
goto i
}
Y:O=z-71
goto h
Z:O=z+4
goto h
aa:O=63
goto h
ab:if X&3!=0{C=N
goto i
}
if y&65535!=0{C=N
goto i
}
h=g
i=N
j=0
goto a
an: *_i32(a,uint32(g))= -1
aE=0
*_u16(a,uint32(d)+14)=uint16(aE)
H=g+4
u=e
I=aE
goto d
l:if aj==e{C=aj
goto i
}
aG=c+6
B=int32(*_u8(a,uint32(c)+5))
aH=B-65
if uint32(aH&255)<26{Q=aH
goto k
}
if uint32((B-97)&255)<=25{goto ar
}
if uint32((B-48)&255)<=9{goto as
}
switch B-43{case 0:Q=62
goto k
case 1:goto am
default:C=aG
goto i
}
ao:P=A-71
goto l
ap:P=A+4
goto l
aq:P=63
goto l
ar:Q=B-71
goto k
as:Q=B+4
goto k
ai:aJ=g+4
if al!=56320{*_i32(a,uint32(g))= -1
a5=0
*_u16(a,uint32(d)+14)=uint16(a5)
s=aJ
goto aj
}
aK=1023
*_i32(a,uint32(g))=D&aK|y&aK<<10+65536
aL=0
*_u16(a,uint32(d)+14)=uint16(aL)
f=aJ
Z=aL
goto t
at:aM=s+4
aN=D&65535
if aN==38{goto u
}
if 94<uint32((D-32)&65535){goto u
}
*_i32(a,uint32(s))= -1
am=aM
goto s
ak:if al!=55296{goto at
}
*_u16(a,uint32(d)+14)=uint16(D)
f=s
Z=D
goto t
u: *_i32(a,uint32(s))=aN
am=aM
goto s
al:R=f
goto n
j:if S==e{goto au
}
aR=c+8
F=int32(*_u8(a,uint32(c)+7))
aS=F-65
if uint32(aS&255)<26{an=aS
goto v
}
if uint32((F-97)&255)<=25{goto av
}
aT=255
if uint32((F-48)&aT)<=9{goto aw
}
aU=F-43
if 2<uint32(aU&255){an=aT
goto v
}
an=int32(base.Ui32(int32(16531262))>>(uint(aU<<3&248)%32))
v:aa=an&255
w:if uint32(aa)<252{goto J
}
k=f
l=aR
goto b
ae:T=E-71
goto j
af:T=E+4
goto j
ag:T=63
goto j
ah:if Y&15!=0{k=f
l=S
goto b
}
if Z&65535!=0{k=f
l=S
goto b
}
h=f
i=S
j=0
goto a
au: *_i32(a,uint32(f))= -1
aQ=0
*_u16(a,uint32(d)+14)=uint16(aQ)
H=f+4
u=e
I=aQ
goto d
av:aa=(F-71)&255
goto w
aw:aa=(F+4)&255
goto w
K:aX=f+4
if ao!=56320{a7=0
*_u16(a,uint32(ab))=uint16(a7)
*_i32(a,uint32(f))= -1
t=aX
goto L
}
a6=0
*_u16(a,uint32(ab))=uint16(a6)
aY=1023
*_i32(a,uint32(f))=G&aY|aW&aY<<10+65536
U=aX
goto m
ax:aZ=t+4
if G==38{goto x
}
if 94<uint32((G-32)&65535){goto x
}
*_i32(a,uint32(t))= -1
U=aZ
goto m
M:if ao!=55296{goto ax
}
*_u16(a,uint32(ab))=uint16(G)
U=t
goto m
x: *_i32(a,uint32(t))=G
U=aZ
goto m
B:a0=1
if uint32(e)<=uint32(V){h=b
i=V
j=a0
goto a
}
a8=int32(*_u8(a,uint32(V)))
if a8!=45{h=b
i=V
j=a0
goto a
}
*_i32(a,uint32(b))=38
h=b+4
i=c+2
j=0
goto a
C: *_i32(a,uint32(b))=ap
goto D
}
func Fn6658(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,a3,b,a4,I,a5,c,a6,a7,a8,a9,ba,n,bb,bc,J int32
var Z,bd,z,o,be,bf,aa,ab,ac,bg,K,bh,bi,bj,ad,bk int32
var bl,bm,ae,bn,bo,bp,bq,br,bs,A,f,B,bt,C,bu,i int32
var bv,bw,D,bx,af,by,ag,g,j,ah,E,bz,bA,d,ai,aj int32
var bB,bC,ak,bD,bE,L,h,N,al,bF,bG,O,am,p,an,bH int32
var ao,bI,ap,bJ,bK,bL,bM,bN,aq,bO,bP,bQ,q,bR,ar,bS int32
var P,as,at,r,bT,au,bU,s,bV,bW,bX,Q,R,S,T,av int32
var bY,t,k,bZ,b0,aw,b1,U,ax,b2,b3,ay,b4,b5,V,W int32
var az,b6,aA,b7,aB,F,b8,aC,b9,ca,cb,cc,cd,ce,aD,cf int32
var e,aE,cg,ch,u,ci,X,aF,cj,l,aG,aH,G,ck,cl,v int32
var aI,aJ,cm,w,x,cn,aK,co,aL,cp,cq,aM,cr,cs,aN,ct int32
var cu,aO,cv,cw,cx,cy,aP,cz,aQ,cA,cB,cC,aR,cD,aS,aT int32
var cE,cF,aU,cG,cH,aV,cI,aW,cJ,cK,Y,aX,y,aY,cL,aZ int32
var cM,a0,cN,cO,cP,cQ int32
var cR,a1,cS,a2 int64
_,_,_,_=bi,cc,cp,cw
H=0
a3=m.G0
b=a3-144
m.G0=b
a4=int32(*_u8(a,uint32(l0)+24))
if a4==8{goto k
}
l: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+144
return
m:a6= *_i32(a,uint32(c)+12)
if a6!=0{goto n
}
bo= *_i32(a,uint32(l0)+28)
bp= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(b)+20)=bp
*_i32(a,uint32(b)+16)=b+140
*_i32(a,uint32(b)+24)=b+136
bq=Fn11539(m,bo,I,9154809,b+16)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq== -1{goto o
}
bs= *_i32(a,uint32(b)+136)
A= *_i32(a,uint32(bs))
f= *_i32(a,uint32(A)+24)
if f==0{goto p
}
B=Fn11470(m,f,4)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
C=Fn11470(m,f,4)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
i=Fn11470(m,f,4)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *_i32(a,uint32(c))
D=Fn11470(m,bw,4)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
af= *_i32(a,uint32(A)+20)
if af!=0{goto q
}
r:r=Fn11437(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
au=0
*_u8(a,uint32(r)+24)=uint8(au)
*_i64(a,uint32(r)+16)=6072351262756569092
*_i64(a,uint32(r))=94489280513
*_i64(a,uint32(r)+8)=0
*_i32(a,uint32(b)+112)=262
*_i32(a,uint32(b)+104)=r
bU= *_i32(a,uint32(c))
if au<bU{goto s
}
t:aV= *_i32(a,uint32(b)+104)
cI= *_i32(a,uint32(aV))
aW=cI-1
*_i32(a,uint32(aV))=aW
if aW!=0{goto g
}
cJ= *_i32(a,uint32(b)+104)
Fn13802(m,cJ)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
g:if 0<f{goto u
}
v:Fn11415(m,i)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
Fn11415(m,B)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
Fn11415(m,C)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
Fn11415(m,D)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
k:I=l0+16
a5= *_i32(a,uint32(I))
c= *_i32(a,uint32(a5-8))
if c!=0{goto m
}
goto l
n: *_i32(a,uint32(b)+88)=0
a7= *_i32(a,uint32(l0)+28)
a8= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(b)+36)=a8
*_i32(a,uint32(b)+32)=b+140
*_i32(a,uint32(b)+40)=b+88
*_i32(a,uint32(b)+44)=b+104
a9=Fn11539(m,a7,I,9511120,b+32)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9== -1{goto w
}
n=Fn13254(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=n
bc= *_i32(a,uint32(b)+104)
if 0<bc{goto x
}
y:Fn6637(m,l0,l1,c,9194607,4,b+48,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *_i32(a,uint32(n))
ae=bm-1
*_i32(a,uint32(n))=ae
if ae!=0{goto b
}
Fn13802(m,n)
a=m.M
bn=m.ExcPending
if bn==0{goto b
}
a:return
w: *_i32(a,uint32(l1)+8)=2
goto b
x:J=8
Z=H
z:bd= *_i32(a,uint32(b)+88)
z=bd+J
o= *_i32(a,uint32(z-8))
be=int32(*_u8(a,uint32(z)))
if be!=10{goto A
}
ab= *_i32(a,uint32(o)+8)
ac= *_i32(a,uint32(o)+16)
*_i32(a,uint32(b)+128)=ac
bg= *_i32(a,uint32(o)+12)
*_i32(a,uint32(b)+124)=bg
*_i32(a,uint32(b)+120)=ab
if ac&65280==0{goto h
}
K=ab
B:bh= *_i32(a,uint32(K))
*_i32(a,uint32(K))=bh+1
h:bi=Fn13301(m,n,b+120)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
ad=Z+1
bk= *_i32(a,uint32(b)+104)
if ad<bk{J=J+16
Z=ad
goto z
}
goto y
A:bf= *_i32(a,uint32(z-4))
aa= *_i32(a,uint32(z))
*_i32(a,uint32(b)+128)=aa
*_i32(a,uint32(b)+124)=bf
*_i32(a,uint32(b)+120)=o
if aa&65280!=0{K=o
goto B
}
goto h
o: *_i32(a,uint32(l1)+8)=2
goto b
p: *_i32(a,uint32(l1)+8)=2
goto b
q:by= *_i32(a,uint32(A)+16)
ag=0
g=by
j=H
ah=af
E=H
C:bz=int32(*_u8(a,uint32(A)+8))
if bz&4!=0{goto D
}
bA= *_i32(a,uint32(g)+24)
cR= *_i64(a,uint32(g)+16)
d=bA
ai=E
a1=cR
aj=g+32
E:bB=int32(*_u8(a,uint32(g)+8))
if bB!=0{goto F
}
as=j
G:at=ah-1
if at!=0{ag=d
g=aj
j=as
ah=at
E=ai
goto C
}
goto r
D:d=ag
ai=E+1
a1=base.I64_extend_i32_u(E)
aj=g+16
goto E
F:if d!=0{goto H
}
*_i64(a,uint32(b))=a1
ak=b+48
bD=Fn11088(m,ak,40,8442292,b)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
L=ak
h=bD
I:N=j<<2
al=C+N
bF=Fn6673(m,c,L,h,al)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF==0{goto J
}
bN= *_i32(a,uint32(al))
aq=D+bN<<2
bO= *_i32(a,uint32(aq))
*_i32(a,uint32(aq))=bO+1
if d!=0{goto K
}
q=Fn11462(m,(h+28)&-8)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(q)+16)=h
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=94489280513
ar=q+20
if h!=0{goto L
}
M:bS=0
*_u8(a,uint32(h+ar))=uint8(bS)
P=q
i: *_i32(a,uint32(N+B))=g
*_i32(a,uint32(N+i))=P
as=j+1
goto G
H:bC= *_i32(a,uint32(d)+16)
L=d+20
h=bC
goto I
J:if 0<j{goto N
}
O:Fn11415(m,i)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
Fn11415(m,B)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn11415(m,C)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn11415(m,D)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
N:O=i
am=j
P:p= *_i32(a,uint32(O))
an= *_i32(a,uint32(p)+4)
if an&64!=0{goto e
}
bH= *_i32(a,uint32(p))
ao=bH-1
*_i32(a,uint32(p))=ao
if ao!=0{goto e
}
if an&128!=0{goto Q
}
Fn11415(m,p)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
e:ap=am-1
if ap!=0{O=O+4
am=ap
goto P
}
goto O
Q:Fn38023(m,p)
a=m.M
goto e
K:bP=int32(*_u8(a,uint32(d)+4))
if bP&64!=0{P=d
goto i
}
bQ= *_i32(a,uint32(d))
*_i32(a,uint32(d))=bQ+1
P=d
goto i
L:base.MemoryCopy(m,ar,L,h)
goto M
s:s=0
R:bV= *_i32(a,uint32(D+s<<2))
if bV==0{goto c
}
bW=Fn13254(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
*_i32(a,uint32(b)+128)=775
*_i32(a,uint32(b)+120)=bW
if 0<f{goto S
}
T:b6=int32(*_u8(a,uint32(b)+129))
if b6==0{goto c
}
aA= *_i32(a,uint32(b)+120)
b7= *_i32(a,uint32(aA))
aB=b7-1
*_i32(a,uint32(aA))=aB
if aB!=0{goto c
}
aT=b+120
U:cE= *_i32(a,uint32(aT))
Fn13802(m,cE)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
c:aU=s+1
cG= *_i32(a,uint32(c))
if aU<cG{s=aU
goto R
}
cH=int32(*_u8(a,uint32(b)+113))
if cH==0{goto g
}
goto t
V:F=s<<4
b8= *_i32(a,uint32(c)+8)
aC=F+b8
b9=int32(*_u8(a,uint32(c)+16))
if b9==1{goto W
}
cw=Fn12020(m,aC,b+104,b+88,1,b+120)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
X:cy=int32(*_u8(a,uint32(b)+129))
if cy==0{goto j
}
aP= *_i32(a,uint32(b)+120)
cz= *_i32(a,uint32(aP))
aQ=cz-1
*_i32(a,uint32(aP))=aQ
if aQ!=0{goto j
}
cA= *_i32(a,uint32(b)+120)
Fn13802(m,cA)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
j:cC=int32(*_u8(a,uint32(b)+97))
if cC==0{goto c
}
aR= *_i32(a,uint32(b)+88)
cD= *_i32(a,uint32(aR))
aS=cD-1
*_i32(a,uint32(aR))=aS
if aS!=0{goto c
}
aT=b+88
goto U
S:Q=0
R=C
S=B
T=i
av=f
Y:bY= *_i32(a,uint32(R))
if s==bY{goto Z
}
V=Q
aa:W=4
az=av-1
if az!=0{Q=V
R=R+W
S=S+W
T=T+W
av=az
goto Y
}
if V!=0{goto V
}
goto T
Z:t= *_i32(a,uint32(S))
if t==0{goto ab
}
k= *_i32(a,uint32(t))
bZ=int32(*_u8(a,uint32(t)+8))
if bZ!=10{goto ac
}
U= *_i32(a,uint32(k)+8)
ax= *_i32(a,uint32(k)+16)
*_i32(a,uint32(b)+96)=ax
b2= *_i32(a,uint32(k)+12)
*_i32(a,uint32(b)+92)=b2
*_i32(a,uint32(b)+88)=U
if ax&65280==0{goto d
}
b3= *_i32(a,uint32(U))
*_i32(a,uint32(U))=b3+1
d:ay= *_i32(a,uint32(T))
b4= *_i32(a,uint32(ay)+16)
Fn11557(m,b+120,ay+20,b4,b+88)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
V=Q+1
goto aa
ab: *_i32(a,uint32(b)+96)=1
goto d
ac: *_i32(a,uint32(b)+88)=k
b0= *_i32(a,uint32(t)+4)
aw= *_i32(a,uint32(t)+8)
*_i32(a,uint32(b)+96)=aw
*_i32(a,uint32(b)+92)=b0
if aw&65280==0{goto d
}
b1= *_i32(a,uint32(k))
*_i32(a,uint32(k))=b1+1
goto d
W:Fn6675(m,aC,1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb= *_i32(a,uint32(c)+8)
cc=Fn12020(m,cb+F,b+104,b+88,1,b+120)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *_i32(a,uint32(c)+8)
aD=0
cf=m.G0
e=cf-32
m.G0=e
aE=b+120
cg= *_i32(a,uint32(aE))
ch= *_i32(a,uint32(cg)+24)
u=Fn13257(m,ch)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
*_i32(a,uint32(e)+24)=775
*_i32(a,uint32(e)+16)=u
X= *_i32(a,uint32(aE))
aF= *_i32(a,uint32(X)+20)
if aF!=0{goto ad
}
ae:Fn6676(m,9319192,e+16,ce+F)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs= *_i32(a,uint32(u))
aN=cs-1
*_i32(a,uint32(u))=aN
if aN==0{goto af
}
ag:m.G0=e+32
cu= *_i32(a,uint32(c)+8)
aO=0
Fn6678(m,cu+F,aO,aO)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto X
ad:cj= *_i32(a,uint32(X)+16)
l=cj
aG=aF
aH=aD
G=aD
ah:ck=int32(*_u8(a,uint32(X)+8))
if ck&4!=0{goto ai
}
cl= *_i32(a,uint32(l)+24)
cS= *_i64(a,uint32(l)+16)
v=cl
aI=G
a2=cS
aJ=l+32
aj:cm=int32(*_u8(a,uint32(l)+8))
if cm!=0{goto ak
}
al:aM=aG-1
if aM!=0{l=aJ
aG=aM
aH=v
G=aI
goto ah
}
goto ae
ai:v=aH
aI=G+1
a2=base.I64_extend_i32_u(G)
aJ=l+16
goto aj
ak:if v!=0{goto am
}
*_i64(a,uint32(e))=a2
aL=4
an: *_i32(a,uint32(e)+8)=aL
cp=Fn13301(m,u,e)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto al
am:w= *_i32(a,uint32(v)+16)
x=Fn11462(m,(w+28)&-8)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
*_i32(a,uint32(x)+16)=w
*_i64(a,uint32(x)+8)=0
*_i64(a,uint32(x))=94489280513
aK=x+20
if w!=0{goto ao
}
ap:co=0
*_u8(a,uint32(aK+w))=uint8(co)
*_i32(a,uint32(e))=x
aL=262
goto an
ao:base.MemoryCopy(m,aK,v+20,w)
goto ap
af:Fn13802(m,u)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto ag
u:Y=i
aX=f
aq:y= *_i32(a,uint32(Y))
aY= *_i32(a,uint32(y)+4)
if aY&64!=0{goto f
}
cL= *_i32(a,uint32(y))
aZ=cL-1
*_i32(a,uint32(y))=aZ
if aZ!=0{goto f
}
if aY&128!=0{goto ar
}
Fn11415(m,y)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
f:a0=aX-1
if a0!=0{Y=Y+4
aX=a0
goto aq
}
goto v
ar:Fn38023(m,y)
a=m.M
goto f
}
func Fn7093(m*base.Module,l0 int32,l1 int32){a:=m.M
var an,bu,bv,bw,b,bx,by,c,bz,h,ao,bA,x,bB,y,ap int32
var bC,aq,ar,as,bD,i,at,bE,au,bF,av,aw,bG,z,ax,A int32
var bH,B,bI,bJ,ay,bK,k,az,aA,aB,bL,bM,aC,aD,C,l int32
var bN,bO,bP,aE,bQ,aF,aG,aH,aI,n,bR,bS,bT,bU,aJ,bV int32
var bW,aK,e,bX,o,D,aL,E,bY,F,bZ,b0,aM,b1,aN,aO int32
var aP,aQ,b2,aR,b3,aS,b4,d,G,b5,H,b6,I,b7,b8,b9 int32
var aT,J,ca,aU,K,aV,aW,cb,L,f,aX,aY,p,cc,cd,j int32
var aZ,a0,ce,N,a1,O,cf,P,cg,ch,a2,ci,a3,a4,a5,cj int32
var ck,Q,cl,R,cm,S,cn,co,cp,T,a6,cq,cr,cs,ct,U int32
var cu,V,cv,W,cw,cx,cy,q,a7,cz,a8,cA,X,cB,Y,cC int32
var cD,a9,Z,cE,aa,r,ab,ba,ac,cF,ad,cG,cH,bb,cI,ae int32
var bc,bd,be,af,bf,ag,cJ,cK,cL,bg,cM,bh,bi,cN,cO,bj int32
var bk,bl,ah,cP,ai,cQ,aj,cR,cS,cT,ak,bm,bn,cU,cV,g int32
var al,am,s,bo,t,cW,bp,cX,u,v,bq,br,w,bs,bt int64
_,_,_,_,_,_,_,_,_,_,_=bI,bO,bS,bZ,b7,cg,cn,cw,cG,cK,cR
an=0
al=0
bu=m.G0
bv=m.G4
if bu-bv<65536{goto e
}
bw=m.G0
b=bw-32
m.G0=b
bx=Fn13749(m,l0,l1,-1)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx==0{g=b
goto c
}
c= *_i32(a,uint32(l1))
bz=int32(*_u8(a,uint32(l1)+8))
switch bz-7{case 0:goto f
case 1:goto g
default:}
aK=9844351
e=Fn11673(m,aK,c+8,aK)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
o= *_i32(a,uint32(e)+16)
D= *_i32(a,uint32(l0))
if D!=0{goto h
}
F=o
i:bZ=Fn13743(m,l0,F,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
aM= *_i32(a,uint32(l0))
b1= *_i32(a,uint32(aM)+16)
aN=F
aO=aM
aP=b1
j:if o!=0{goto k
}
l:b2= *_i32(a,uint32(l0))
*_i32(a,uint32(b2)+16)=aN
aR= *_i32(a,uint32(e)+4)
if aR&64!=0{g=b
goto c
}
b3= *_i32(a,uint32(e))
aS=b3-1
*_i32(a,uint32(e))=aS
if aS!=0{g=b
goto c
}
if aR&128!=0{goto m
}
Fn11415(m,e)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
g=b
c:m.G0=g+32
return
e:base.Wasm_trap_unreachable()
for{}
a:return
b:G= *_i32(a,uint32(l0))
if G!=0{goto n
}
I=h
o:b7=Fn13743(m,l0,I,0)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9= *_i32(a,uint32(l0))
aT=b9
J=I
p:ca=91
*_u8(a,uint32(aT+J+19))=uint8(ca)
aU= *_i32(a,uint32(l0))
*_i32(a,uint32(aU)+16)=J
K= *_i32(a,uint32(l1))
aV= *_i32(a,uint32(K)+20)
if aV==0{ah=aU
goto d
}
aW=b+31
cb= *_i32(a,uint32(K)+16)
L=1
f=cb
aX=aV
aY=an
p=an
q:cc=int32(*_u8(a,uint32(K)+8))
if cc&4!=0{goto r
}
cd= *_i32(a,uint32(f)+24)
cX= *_i64(a,uint32(f)+16)
u=cX
j=cd
aZ=p
a0=f+32
s:ce=int32(*_u8(a,uint32(f)+8))
if ce!=0{goto t
}
bj=L
u:bk=aX-1
if bk!=0{L=bj
f=a0
aX=bk
aY=j
p=aZ
goto q
}
bl= *_i32(a,uint32(l0))
if bl!=0{ah=bl
goto d
}
aj=1
v:cR=Fn13743(m,l0,aj,0)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
cT= *_i32(a,uint32(l0))
ak=aj
bm=cT
bn=b
w:cU=93
*_u8(a,uint32(ak+bm+19))=uint8(cU)
cV= *_i32(a,uint32(l0))
*_i32(a,uint32(cV)+16)=ak
g=bn
goto c
x:d=0
goto b
g:bG= *_i32(a,uint32(c)+16)
z= *_i32(a,uint32(l0))
if z==0{goto y
}
ax= *_i32(a,uint32(z)+16)
A=ax+7
bH= *_i32(a,uint32(l0)+4)
if uint32(A)<uint32(bH){k=A
az=z
aA=ax
goto z
}
B=A
A:bI=Fn13743(m,l0,B,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
ay= *_i32(a,uint32(l0))
bK= *_i32(a,uint32(ay)+16)
k=B
az=ay
aA=bK
z:aB=az+aA
bL= *(*int32)(unsafe.Add(a,_consts[54]))
*_i32(a,uint32(aB)+23)=bL
bM= *(*int32)(unsafe.Add(a,_consts[55]))
*_i32(a,uint32(aB)+20)=bM
aC= *_i32(a,uint32(l0))
*_i32(a,uint32(aC)+16)=k
aD= *_i32(a,uint32(bG)+4)
C= *_i32(a,uint32(aD)+16)
l=C+k
bN= *_i32(a,uint32(l0)+4)
if uint32(bN)<=uint32(l){goto B
}
aF=k
aG=aC
C:if C!=0{goto D
}
E:aI= *_i32(a,uint32(l0))
*_i32(a,uint32(aI)+16)=l
n=l+1
bR= *_i32(a,uint32(l0)+4)
if uint32(bR)<=uint32(n){goto F
}
aJ=aI
G:bV=41
*_u8(a,uint32(n+aJ+19))=uint8(bV)
bW= *_i32(a,uint32(l0))
*_i32(a,uint32(bW)+16)=n
g=b
goto c
f:h=1
ao= *_i32(a,uint32(c)+24)
if ao==0{d=h
goto b
}
bA=int32(*_u8(a,uint32(c)+8))
if bA&4!=0{goto H
}
as= *_i32(a,uint32(c)+20)
if as==0{d=h
goto b
}
bD= *_i32(a,uint32(c)+16)
i=bD+24
at=as<<5
t=al
I:bE=int32(*_u8(a,uint32(i-16)))
if bE!=0{goto J
}
bp=t
K:av=32
aw=at-av
if aw!=0{i=i+av
at=aw
t=bp
goto I
}
L:d=1
goto b
H:x= *_i32(a,uint32(c)+20)
if x==ao{d=h
goto b
}
if x==0{d=h
goto b
}
bB= *_i32(a,uint32(c)+16)
y=bB+8
ap=x<<4
am=al
s=al
M:bC=int32(*_u8(a,uint32(y)))
if bC!=0{goto N
}
bo=s
O:aq=16
ar=ap-aq
if ar!=0{y=y+aq
ap=ar
am=am+1
s=bo
goto M
}
goto L
N:if am!=s{goto x
}
bo=s+1
goto O
J:au=0
bF= *_i32(a,uint32(i))
if bF!=0{d=au
goto b
}
cW= *_i64(a,uint32(i-8))
if cW!=t{d=au
goto b
}
bp=t+1
goto K
y:B=7
goto A
B:bO=Fn13743(m,l0,l,0)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
aE= *_i32(a,uint32(l0))
bQ= *_i32(a,uint32(aE)+16)
aF=bQ
aG=aE
goto C
D:aH=20
base.MemoryCopy(m,aF+aG+aH,aD+aH,C)
goto E
F:bS=Fn13743(m,l0,n,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *_i32(a,uint32(l0))
aJ=bU
goto G
h:aL= *_i32(a,uint32(D)+16)
E=aL+o
bY= *_i32(a,uint32(l0)+4)
if uint32(E)<uint32(bY){aN=E
aO=D
aP=aL
goto j
}
F=E
goto i
k:aQ=20
base.MemoryCopy(m,aO+aP+aQ,e+aQ,o)
goto l
m:Fn38023(m,e)
a=m.M
g=b
goto c
n:b5= *_i32(a,uint32(G)+16)
H=b5+1
b6= *_i32(a,uint32(l0)+4)
if uint32(H)<uint32(b6){aT=G
J=H
goto p
}
I=H
goto o
d:cP= *_i32(a,uint32(ah)+16)
ai=cP+1
cQ= *_i32(a,uint32(l0)+4)
if uint32(ai)<uint32(cQ){ak=ai
bm=ah
bn=b
goto w
}
aj=ai
goto v
r:u=base.I64_extend_i32_u(p)
j=aY
aZ=p+1
a0=f+16
goto s
t:if L&1==0{goto P
}
Q:if d==0{goto R
}
S:Fn7093(m,l0,f)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
bj=0
goto u
P:N= *_i32(a,uint32(l0))
if N==0{goto T
}
a1= *_i32(a,uint32(N)+16)
O=a1+2
cf= *_i32(a,uint32(l0)+4)
if uint32(O)<uint32(cf){a3=N
a4=O
a5=a1
goto U
}
P=O
V:cg=Fn13743(m,l0,P,0)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
a2= *_i32(a,uint32(l0))
ci= *_i32(a,uint32(a2)+16)
a3=a2
a4=P
a5=ci
U:cj=8236
*_u16(a,uint32(a3+a5)+20)=uint16(cj)
ck= *_i32(a,uint32(l0))
*_i32(a,uint32(ck)+16)=a4
goto Q
T:P=2
goto V
R:if j!=0{goto W
}
if u<0{goto X
}
cD=0
*_u8(a,uint32(b)+31)=uint8(cD)
a9=aW
w=u
Y:Z=a9-1
bs=10
bt=base.I64_div_u_s(w,bs)
cE=base.I32_wrap_i64(w-bt*bs)|48
*_u8(a,uint32(Z))=uint8(cE)
if 9<uint64(w){a9=Z
w=bt
goto Y
}
aa=Z
Z:r=aW-aa
ab= *_i32(a,uint32(l0))
if ab!=0{goto aa
}
ad=r
ab:cG=Fn13743(m,l0,ad,0)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
bb= *_i32(a,uint32(l0))
cI= *_i32(a,uint32(bb)+16)
ae=ad
bc=bb
bd=cI
ac:if r!=0{goto ad
}
ae:be= *_i32(a,uint32(l0))
*_i32(a,uint32(be)+16)=ae
af=ae
bf=be
af:ag=af+4
cJ= *_i32(a,uint32(l0)+4)
if uint32(cJ)<=uint32(ag){goto ag
}
bh=bf
bi=af
ah: *_i32(a,uint32(bi+bh)+20)=540949792
cN= *_i32(a,uint32(l0))
*_i32(a,uint32(cN)+16)=ag
goto S
W:Q= *_i32(a,uint32(l0))
if Q==0{goto ai
}
cl= *_i32(a,uint32(Q)+16)
R=cl+1
cm= *_i32(a,uint32(l0)+4)
if uint32(R)<uint32(cm){T=R
a6=Q
goto aj
}
S=R
ak:cn=Fn13743(m,l0,S,0)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp= *_i32(a,uint32(l0))
T=S
a6=cp
aj:cq=39
*_u8(a,uint32(T+a6+19))=uint8(cq)
cr= *_i32(a,uint32(l0))
*_i32(a,uint32(cr)+16)=T
cs= *_i32(a,uint32(j)+16)
Fn13745(m,l0,j+20,cs)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
U= *_i32(a,uint32(l0))
if U==0{goto al
}
cu= *_i32(a,uint32(U)+16)
V=cu+1
cv= *_i32(a,uint32(l0)+4)
if uint32(V)<uint32(cv){q=V
a7=U
goto am
}
W=V
an:cw=Fn13743(m,l0,W,0)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy= *_i32(a,uint32(l0))
q=W
a7=cy
am:cz=39
*_u8(a,uint32(q+a7+19))=uint8(cz)
a8= *_i32(a,uint32(l0))
*_i32(a,uint32(a8)+16)=q
af=q
bf=a8
goto af
ai:S=1
goto ak
al:W=1
goto an
X:cA=0
*_u8(a,uint32(b)+31)=uint8(cA)
X=b+30
v=0-u
ao:bq=10
br=base.I64_div_u_s(v,bq)
cB=base.I32_wrap_i64(v-br*bq)|48
*_u8(a,uint32(X))=uint8(cB)
Y=X-1
if 9<uint64(v){X=Y
v=br
goto ao
}
cC=45
*_u8(a,uint32(Y))=uint8(cC)
aa=Y
goto Z
aa:ba= *_i32(a,uint32(ab)+16)
ac=ba+r
cF= *_i32(a,uint32(l0)+4)
if uint32(ac)<uint32(cF){ae=ac
bc=ab
bd=ba
goto ac
}
ad=ac
goto ab
ad:base.MemoryCopy(m,bc+bd+20,aa,r)
goto ae
ag:cK=Fn13743(m,l0,ag,0)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
bg= *_i32(a,uint32(l0))
cM= *_i32(a,uint32(bg)+16)
bh=bg
bi=cM
goto ah
}
func Fn11853(m*base.Module,l0 int32){a:=m.M
var C,bz,bA,bB,c,b,bC,e,bD,D,aj,bE,ak,bF,bG,al int32
var bH,am,bI,an,bJ,ao,ap,aq,ar,as,bK,bL,bM,bN,bO,at int32
var bP,au,bQ,av,bR,aw,ax,ay,bS,bT,bU,bV,bW,bX,az,bY int32
var aA,bZ,E,b0,aB,b1,aC,aD,b2,aE,b3,b4,aF,aG,b5,aH int32
var b6,r,s,aI,b7,b8,b9,aJ,aK,ca,cb,t,cc,F,cd,ce int32
var aL,cf,G,cg,ch,j,ci,cj,ck,cl,cm,aM,H,cn,co,cp int32
var cq,I,cr,cs,ct,cu,cv,cw,cx,aN,cy,aO,cz,cA,cB,cC int32
var aP,cD,cE,aQ,aR,cF,aS,aT,cG,cH,cI,cJ,aU,J,cK,K int32
var cL,cM,cN,cO,cP,k,cQ,f,cR,cS,cT,l,aV,cU,cV,aW int32
var cW,aX,cX,aY,aZ,u,cY,a0,L,h,N,cZ,a1,c0,g,d int32
var O,v,c1,P,Q,n,a2,R,a3,a4,a5,S,c2,a6,a7,a8 int32
var c3,i,a9,c4,c5,ba,c6,bb,c7,bc,bd,w,c8,be,T,U int32
var V,c9,bf,W,bg,x,y,bh,da,db,bi,X,bj,Y,Z,o int32
var aa,dc,bk,dd,de,ab,df,dg,ac,dh,di,bl,bm,dj,dk,dl int32
var dm,dn,do,dp,bn,dq,dr,ds,p,dt,du,dv,dw,dx,dy,bo int32
var dz,bp,dA,dB,ad,dC,dD,bq,dE,q,dF,dG,dH,dI,dJ,dK int32
var br,dL,dM,dN,dO,dP,dQ,dR,bs,ae,dS,dT,dU,dV,dW,dX int32
var dY,dZ,bt,d0,d1,d2,d3,d4,d5,d6,d7,d8,d9 int32
var bu,z,ea,eb,bv,af,bw,ag,A,B,ec,ed,bx,ee,ef,ah int64
var eg,by,eh,ai int64
_,_,_,_,_,_=bM,bT,bV,ca,cl,ee
C=0
bz=m.G0
bA=m.G4
if bz-bA<65536{goto v
}
bB=m.G0
c=bB-32
m.G0=c
b= *_i32(a,uint32(l0))
if b==0{goto b
}
bC= *(*int32)(unsafe.Add(a,_consts[56]))
if uint32(c)<=uint32(bC){goto w
}
e=int32(*_u16(a,uint32(b)))
if uint32(e)<=511{goto x
}
switch e-512{case 0:goto y
case 1,2:goto z
case 3,6,7,8,14,16,17,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36:goto b
case 4:goto k
case 5:goto A
case 9:goto B
case 10,11:goto C
case 12,13:goto D
case 15:goto E
case 18:goto F
case 37:goto G
default:}
switch e-770{case 0:goto k
case 1:goto H
default:}
if e!=1028{goto b
}
Fn11853(m,b+20)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
b:m.G0=c+32
return
v:base.Wasm_trap_unreachable()
for{}
I:Fn13872(m,64,9032701,0)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
J:Fn13872(m,64,8859304,0)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
w:Fn11863(m)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:Fn11670(m,b)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
d5=Fn11648(m,c)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
*_i32(a,uint32(l0))=d5
goto b
K:dY=int32(*_u16(a,uint32(b)+2))
if dY==1{goto I
}
Fn11853(m,b+8)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
bt= *_i32(a,uint32(b)+8)
d0=int32(*_u16(a,uint32(bt)))
if d0!=64{goto b
}
d1=int32(*_u16(a,uint32(b)+2))
d2=Fn11862(m,c,d1,bt+8)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if d2==0{goto b
}
goto c
z:Fn11853(m,b+8)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
Fn11853(m,b+12)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
goto b
G:Fn11853(m,b+12)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
goto b
k:dR=int32(*_u16(a,uint32(b)))
if dR!=516{goto L
}
bs=12
M:ae= *_i32(a,uint32(bs+b))
if ae==0{goto b
}
dS=int32(*_u16(a,uint32(ae)))
if dS!=3{goto b
}
Fn11853(m,ae+16)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
goto b
E:Fn11853(m,b+8)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
Fn11853(m,b+12)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
goto b
N:dM= *_i32(a,uint32(b)+8)
dN=Fn11861(m,c,dM)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if dN!=0{goto c
}
goto b
A:bp=b+8
Fn11853(m,bp)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
Fn11853(m,b+12)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
ad= *_i32(a,uint32(b)+12)
dC=int32(*_u16(a,uint32(ad)))
if dC!=64{goto b
}
dD=int32(*_u8(a,uint32(ad)+16))
if dD!=6{goto b
}
bq= *_i32(a,uint32(bp))
dE=int32(*_u16(a,uint32(bq)))
if dE!=64{goto b
}
q=Fn11859(m,bq)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG= *_i32(a,uint32(ad)+8)
dH=Fn11860(m,c,q,dG)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
dJ=int32(*_u8(a,uint32(q)+4))
if dJ&64!=0{goto l
}
dK= *_i32(a,uint32(q))
br=dK-1
*_i32(a,uint32(q))=br
if br!=0{goto l
}
Fn11415(m,q)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
l:if dH!=0{goto c
}
goto b
O:bn= *_i32(a,uint32(b)+8)
dq= *_i32(a,uint32(bn)+8)
dr=int32(*_u16(a,uint32(bn)+2))
ds= *(*int32)(unsafe.Add(a,_consts[57]))
p=Fn11857(m,dq,dr,c+16,1,ds)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
du=int32(*_u8(a,uint32(c)+16))
dv=Fn11858(m,c,p,du)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
dx=int32(*_u8(a,uint32(p)+4))
if dx&64!=0{goto m
}
dy= *_i32(a,uint32(p))
bo=dy-1
*_i32(a,uint32(p))=bo
if bo!=0{goto m
}
Fn11415(m,p)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
m:if dv!=0{goto c
}
goto b
P:if e!=0{goto b
}
do=Fn11856(m,c,b)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
if do!=0{goto c
}
goto b
Q:dm=Fn11855(m,c,b)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if dm!=0{goto c
}
goto b
y:cJ= *_i32(a,uint32(b)+12)
if cJ==0{goto J
}
aU=b+12
J=b+8
cK=int32(*_u8(a,uint32(b)+2))
if cK&1==0{goto n
}
K= *_i32(a,uint32(J))
cL=int32(*_u16(a,uint32(K)))
if cL!=512{goto n
}
cM=int32(*_u16(a,uint32(K)+2))
cN=cM|1
*_u16(a,uint32(K)+2)=uint16(cN)
n:Fn11853(m,J)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
Fn11853(m,aU)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
k= *_i32(a,uint32(J))
cQ=int32(*_u16(a,uint32(k)))
if cQ!=64{goto b
}
f= *_i32(a,uint32(aU))
cR=int32(*_u16(a,uint32(f)))
if cR!=64{goto b
}
cS=int32(*_u8(a,uint32(k)+16))
switch cS-6{case 0:goto R
case 1:goto S
default:goto b
}
H:aN=b+8
Fn11853(m,aN)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
aO= *_i32(a,uint32(b)+8)
cz=int32(*_u16(a,uint32(aO)))
if cz!=64{goto T
}
aP=8
cD=Fn13668(m,aO+aP)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD!=0{goto U
}
aQ=aP
V:aR=aN+aQ
cF= *_i32(a,uint32(aR))
if cF!=0{goto W
}
aS= -4
X:aT=aR+aS
cG= *_i32(a,uint32(aT))
*_i32(a,uint32(aT))=0
Fn11670(m,b)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
*_i32(a,uint32(l0))=cG
Fn11853(m,l0)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto b
F:aM=b+8
H= *_i32(a,uint32(b)+8)
cn=int32(*_u16(a,uint32(H)))
if cn==512{goto Y
}
Z:Fn11853(m,aM)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
I= *_i32(a,uint32(aM))
cr=int32(*_u16(a,uint32(I)))
if cr!=64{goto aa
}
ct=int32(*_u8(a,uint32(I)+16))
if ct==1{goto ab
}
*_i32(a,uint32(l0))=I
*_i32(a,uint32(b)+8)=0
Fn11670(m,b)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto b
ac:Fn11853(m,b+8)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
F= *_i32(a,uint32(b)+8)
cd=int32(*_u16(a,uint32(F)))
if cd!=64{goto b
}
ce=int32(*_u16(a,uint32(b)))
*_i32(a,uint32(c)+24)=4
if ce==259{goto ad
}
bu= -1
ae: *_i64(a,uint32(c)+16)=bu
aL=F+8
cf=int32(*_u8(a,uint32(F)+16))
switch cf-6{case 0:goto af
case 1:goto b
default:}
ag:ck= *(*int32)(unsafe.Add(a,_consts[58]))
cl=m.T0[ck].(func(*base.Module,int32,int32,int32)int32)(m,c,aL,c+16)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto c
ah:Fn11853(m,b+8)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
aH= *_i32(a,uint32(b)+8)
b6=int32(*_u16(a,uint32(aH)))
if b6!=64{goto b
}
r=aH+8
s=int32(*_u16(a,uint32(b)+2))
switch s-13{case 0:goto ai
case 1:goto aj
default:}
if s!=52{goto f
}
aj:b9=int32(*_u8(a,uint32(r)+8))
if b9==5{t=C
goto g
}
f:if s==14{goto ak
}
aJ=0
al:if s==13{goto am
}
aK=aJ
an:ca=m.T0[aK].(func(*base.Module,int32,int32)int32)(m,c,r)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
t=1
g:if t!=0{goto c
}
goto b
D:Fn11853(m,b+8)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
az=b+12
Fn11853(m,az)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
aA= *_i32(a,uint32(b)+8)
bZ=int32(*_u16(a,uint32(aA)))
if bZ!=64{goto b
}
E=Fn13668(m,aA+8)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
aB=int32(*_u16(a,uint32(b)))
b1=base.B2i32(aB==525)
if E^b1==0{goto ao
}
aD= *_i32(a,uint32(az))
b2=int32(*_u16(a,uint32(aD)))
if b2!=64{goto b
}
aE=Fn13668(m,aD+8)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4=int32(*_u16(a,uint32(b)))
if b4==525{goto ap
}
if aE&E!=0{goto aq
}
aG=2
ar: *_i32(a,uint32(c)+8)=aG
goto c
C:Fn11853(m,b+8)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
at=b+12
Fn11853(m,at)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
au= *_i32(a,uint32(b)+8)
bQ=int32(*_u16(a,uint32(au)))
if bQ!=64{goto b
}
av= *_i32(a,uint32(at))
bR=int32(*_u16(a,uint32(av)))
if bR!=64{goto b
}
aw=8
ax=av+aw
ay=au+aw
bS=int32(*_u16(a,uint32(b)))
if bS==522{goto as
}
bV=Fn13698(m,c,ax,ay)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
at:goto c
B:Fn11853(m,b+8)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
al=b+12
Fn11853(m,al)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
am= *_i32(a,uint32(b)+8)
bI=int32(*_u16(a,uint32(am)))
if bI!=64{goto b
}
an= *_i32(a,uint32(al))
bJ=int32(*_u16(a,uint32(an)))
if bJ!=64{goto b
}
ao=int32(*_u16(a,uint32(b)+2))
ap=8
aq=am+ap
ar=an+ap
as=Fn11851(m,ao,aq,ar)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if as==0{goto au
}
av:if as^1!=0{goto c
}
goto b
aw:bD= *_i32(a,uint32(b)+8)
if bD==0{goto b
}
D=b+12
aj=0
ax:Fn11853(m,D)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
ak=aj+1
bF= *_i32(a,uint32(b)+8)
if uint32(ak)<uint32(bF){D=D+4
aj=ak
goto ax
}
goto b
x:switch e-257{case 0:goto O
case 1,5,6,7,8,9,10,11,13,14,15,16,17:goto b
case 2,3:goto ac
case 4:goto K
case 12:goto ah
case 18:goto N
default:}
switch e-128{case 0:goto aw
case 1:goto Q
default:goto P
}
a:return
au:bL= *_i32(a,uint32(ao<<2)+uint32(_consts[59]))
bM=m.T0[bL].(func(*base.Module,int32,int32,int32)int32)(m,c,aq,ar)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto av
as:bT=Fn13697(m,c,ax,ay)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto at
ao:if aB==525{goto ay
}
aC=2
az: *_i32(a,uint32(c)+8)=aC
goto c
ay:aC=3
goto az
ap:if(aE|E)&1!=0{goto aA
}
aF=2
aB: *_i32(a,uint32(c)+8)=aF
goto c
aA:aF=3
goto aB
aq:aG=3
goto ar
ai:aI=int32(*_u8(a,uint32(r)+8))
if aI==6{goto f
}
if uint32(aI)<4{t=C
goto g
}
b7=Fn11850(m,r)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!=0{goto f
}
t=C
goto g
ak:aJ=9919
goto al
am:aK=9918
goto an
ad:bu=1
goto ae
af:G= *_i32(a,uint32(aL))
cg=int32(*_i8(a,uint32(G)+20))
if 57<cg{goto b
}
ch= *_i32(a,uint32(G)+16)
j=0
ci=Fn13637(m,G+20,ch,j,j,j,j,j)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if ci==0{goto b
}
goto ag
Y:co=int32(*_u16(a,uint32(H)+2))
cp=co|1
*_u16(a,uint32(H)+2)=uint16(cp)
goto Z
aa:Fn11853(m,b+12)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto b
ab:Fn11853(m,b+12)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0))=cv
*_i32(a,uint32(b)+12)=0
Fn11670(m,b)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto b
T:cA= *_i32(a,uint32(b)+12)
if cA!=0{goto aC
}
aD:Fn11853(m,b+16)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto b
aC:Fn11853(m,b+12)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto aD
U:aQ=4
goto V
W:aS=0
goto X
R:de=int32(*_u8(a,uint32(f)+16))
switch de-4{case 0:goto aE
default:goto b
case 2:goto aF
}
S:cT=int32(*_u8(a,uint32(f)+16))
switch cT-4{case 0:goto aG
default:goto b
case 2:}
g= *_i32(a,uint32(k)+8)
d= *_i32(a,uint32(f)+8)
O=int32(*_i8(a,uint32(d)+20))
if 57<O{goto e
}
v= *_i32(a,uint32(d)+16)
if O<=47{goto aH
}
aI:P=d+20
Q=c+16
n=0
a2=int32(*_u8(a,uint32(P)))
R=base.B2i32(a2==45)
a3=P+R
bv=int64(*_i8(a,uint32(a3)))
if base.B2i32(1<uint32(v))&base.B2i32(bv==48)!=0{i=n
goto d
}
if 19<v-R{i=n
goto d
}
af=bv-48
*_i64(a,uint32(Q))=af
if a2==45{goto aJ
}
a4=1
aK:if v!=a4{goto aL
}
A=af
aM:c3=int32(*_u8(a,uint32(P)))
if c3==45{goto aN
}
if A<0{i=n
goto d
}
aO:i=1
d:if i==0{goto e
}
B= *_i64(a,uint32(c)+16)
a9=0
c4=int32(*_u8(a,uint32(g)+8))
if c4&4!=0{goto aP
}
bb= *_i32(a,uint32(g)+16)
c7= *_i32(a,uint32(g)+12)
bc= *_i32(a,uint32(bb+(c7|base.I32_wrap_i64(B))<<2))
if bc== -1{T=a9
goto h
}
bd=bc
aQ:w=bd+bb
ed= *_i64(a,uint32(w)+16)
if ed!=B{goto o
}
c8= *_i32(a,uint32(w)+24)
if c8!=0{goto o
}
U=w
p:o=U
aR:if o==0{goto b
}
aa= *_i32(a,uint32(o))
dc= *_i32(a,uint32(o)+4)
bk= *_i32(a,uint32(o)+8)
*_i32(a,uint32(c)+8)=bk
*_i32(a,uint32(c)+4)=dc
*_i32(a,uint32(c))=aa
if bk&65280==0{goto c
}
dd= *_i32(a,uint32(aa))
*_i32(a,uint32(aa))=dd+1
goto c
aG:l= *_i32(a,uint32(k)+8)
z= *_i64(a,uint32(f)+8)
aV=0
cU=int32(*_u8(a,uint32(l)+8))
if cU&4!=0{goto aS
}
aX= *_i32(a,uint32(l)+16)
cX= *_i32(a,uint32(l)+12)
aY= *_i32(a,uint32(aX+(cX|base.I32_wrap_i64(z))<<2))
if aY== -1{L=aV
goto i
}
aZ=aY
aT:u=aZ+aX
eb= *_i64(a,uint32(u)+16)
if eb!=z{goto q
}
cY= *_i32(a,uint32(u)+24)
if cY!=0{goto q
}
h=u
r:if h==0{goto b
}
N= *_i32(a,uint32(h))
cZ= *_i32(a,uint32(h)+4)
a1= *_i32(a,uint32(h)+8)
*_i32(a,uint32(c)+8)=a1
*_i32(a,uint32(c)+4)=cZ
*_i32(a,uint32(c))=N
if a1&65280==0{goto c
}
c0= *_i32(a,uint32(N))
*_i32(a,uint32(N))=c0+1
goto c
i:h=L
goto r
aS:ea=int64(*_u32(a,uint32(l)+20))
if uint64(z)<uint64(ea){goto aU
}
aV:h=0
goto r
aU:cV= *_i32(a,uint32(l)+16)
aW=cV+base.I32_wrap_i64(z)<<4
cW=int32(*_u8(a,uint32(aW)+8))
if cW!=0{L=aW
goto i
}
goto aV
aW:L=aV
goto i
q:a0= *_i32(a,uint32(u)+12)
if a0!= -1{aZ=a0
goto aT
}
goto aW
e:bx= *_i64(a,uint32(d)+8)
if bx==0{goto aX
}
ah=bx
aY:V= *_i32(a,uint32(g)+16)
c9= *_i32(a,uint32(g)+12)
bf= *_i32(a,uint32(V+(c9|base.I32_wrap_i64(ah))<<2))
if bf== -1{goto aZ
}
W=bf+V
bg= *_i32(a,uint32(W)+24)
if bg==d{Y=W
goto s
}
x=W
y=bg
a0:eg= *_i64(a,uint32(x)+16)
if eg!=ah{goto j
}
if y==0{goto j
}
bh= *_i32(a,uint32(y)+16)
da= *_i32(a,uint32(d)+16)
if bh!=da{goto j
}
db=Fn37983(m,y+20,d+20,bh)
a=m.M
if db==0{Y=x
goto s
}
j:bi= *_i32(a,uint32(x)+12)
if bi== -1{goto a1
}
X=bi+V
bj= *_i32(a,uint32(X)+24)
if bj!=d{x=X
y=bj
goto a0
}
Y=X
s:Z=Y
t:o=Z
goto aR
aH:if O!=45{goto e
}
c1=int32(*_u8(a,uint32(d)+21))
if uint32((c1-58)&255)<246{goto e
}
goto aI
aJ:a4=2
goto aK
aL:a5=R^ -1+v
bw=af
S=a3+1
a2:c2=int32(*_u8(a,uint32(S)))
a6=c2-48
if 9<uint32(a6&255){i=n
goto d
}
ag=bw*10+base.I64_extend_i32_u(a6)&255
*_i64(a,uint32(Q))=ag
a7=1
a8=a5-a7
if a8!=0{a5=a8
bw=ag
S=S+a7
goto a2
}
A=ag
goto aM
aN:if A-1<0{i=n
goto d
}
*_i64(a,uint32(Q))=0-A
goto aO
h:U=T
goto p
aP:ec=int64(*_u32(a,uint32(g)+20))
if uint64(B)<uint64(ec){goto a3
}
a4:U=0
goto p
a3:c5= *_i32(a,uint32(g)+16)
ba=c5+base.I32_wrap_i64(B)<<4
c6=int32(*_u8(a,uint32(ba)+8))
if c6!=0{T=ba
goto h
}
goto a4
a5:T=a9
goto h
o:be= *_i32(a,uint32(w)+12)
if be!= -1{bd=be
goto aQ
}
goto a5
aX:ee=Fn13772(m,d)
a=m.M
ef= *_i64(a,uint32(d)+8)
ah=ef
goto aY
aZ:Z=0
goto t
a1:Z=0
goto t
u:if ai<0{goto b
}
bl=base.I32_wrap_i64(ai)
bm= *_i32(a,uint32(k)+8)
dj= *_i32(a,uint32(bm)+16)
if uint32(dj)<=uint32(bl){goto b
}
dk=int32(*_u8(a,uint32(bm+bl+20)))
*_i32(a,uint32(c)+8)=6
dl= *_i32(a,uint32(dk<<2)+uint32(_consts[60]))
*_i32(a,uint32(c))=dl
goto c
aF:ab= *_i32(a,uint32(f)+8)
df=int32(*_i8(a,uint32(ab)+20))
if 57<df{goto b
}
dg= *_i32(a,uint32(ab)+16)
ac=0
dh=Fn13637(m,ab+20,dg,c+16,ac,1,ac,ac)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if dh!=4{goto b
}
eh= *_i64(a,uint32(c)+16)
ai=eh
goto u
aE:by= *_i64(a,uint32(f)+8)
*_i64(a,uint32(c)+16)=by
ai=by
goto u
L:bs=16
goto M
}
func Fn12476(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,aX,aY,D,o,E,aZ,e,a0,F,a1,G,a2,H,a3,I int32
var J,a4,K,l,a5,L,a6,a7,a8,N,p,a9,O,ba,bb,bc int32
var P,q,bd,be,Q,R,bf,bg,S,r,T,bh,f,bi,U,bj int32
var V,bk,W,bl,X,Y,bm,Z,bn,bo,bp,bq,z,br,aa,bs int32
var bt,bu,s,ab,bv,g,bw,ac,bx,ad,by,ae,bz,af,ag,bA int32
var ah,n,bB,ai,bC,bD,bE,aj,t,bF,ak,bG,bH,bI,al,bJ int32
var c,am,bK,an,ao,bL,bM,bN,ap,bO,bP,bQ,bR,u,bS,bT int32
var aq,ar,as,bU,bV,bW,A,at,bX,bY,bZ,b0,b1,h,b2,d int32
var au,b3,av,aw,b4,b5,b6,ax,b7,b8,b9,ca,cb,cc,cd,ce int32
var v,cf,cg,ay,az,ch,ci,aA,w,aB,cj,i,ck,aC,cl,aD int32
var cm,aE,cn,aF,aG,co,aH,cp,cq,B,cr,aI,cs,ct,cu,x int32
var aJ,cv,j,cw,aK,cx,aL,cy,aM,cz,aN,aO,cA,aP,cB,cC int32
var aQ,aR,y,cD,aS,cE,cF,cG,cH,cI,cJ,cK,aT,k,aU,aV int32
var cL,cM,cN,aW,cO,C int32
var cP,cQ int64
_,_,_,_,_,_=bJ,bL,bP,b2,b4,b8
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+24)
if b&136249344==0{goto r
}
if b&196608==0{goto s
}
if b&131072==0{goto t
}
if b&65536==0{goto u
}
cH= *_i32(a,uint32(l0)+36)
cI= *_i32(a,uint32(l0)+12)
cJ= *_i32(a,uint32(cI)+60)
if 0<cJ{goto v
}
if b&1073741824==0{goto b
}
w:aT= *_i32(a,uint32(l0)+32)
if aT==0{goto b
}
k=aT
x:aU= *_i32(a,uint32(k)+12)
if aU==0{goto l
}
aV= *_i32(a,uint32(k)+24)
if aV&1048576==0{goto l
}
cL= *_i32(a,uint32(k)+36)
if cL!=cH{goto b
}
cM= *_i32(a,uint32(aU)+60)
if 0<cM{goto y
}
*_i32(a,uint32(k)+24)=aV|1073741824
b:cO= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[61]))=cO
C=1
m:return C
r:aX= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[61]))=aX
aY= *_i32(a,uint32(l0)+12)
D= *_i32(a,uint32(aY)+60)
if D!=0{goto z
}
A:if b&2097152!=0{goto B
}
if b&4194304==0{goto c
}
N= *_i32(a,uint32(l0)+12)
p=N-48
a9= *_i32(a,uint32(p))
O=a9-1
*_i32(a,uint32(p))=O
if O==0{goto C
}
bb= *_i32(a,uint32(N-44))
if bb&-1008!=0{goto c
}
Fn13207(m,p)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
c: *(*int32)(unsafe.Add(a,_consts[62]))=l0
P= *_i32(a,uint32(l0)+32)
q= *_i32(a,uint32(P))
bd= *(*int32)(unsafe.Add(a,_consts[23]))
if bd!=0{goto D
}
return q+28|1
z:o=l0+57
E=D
E:aZ=int32(*_u8(a,uint32(o)))
if aZ==0{goto e
}
e= *_i32(a,uint32(o-9))
a0= *_i32(a,uint32(e))
F=a0-1
*_i32(a,uint32(e))=F
if F==0{goto F
}
G= *_i32(a,uint32(e)+4)
if G==26{goto G
}
I=e
J=G
H:if J&-1008!=0{goto e
}
Fn13207(m,I)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
e:K=E-1
if K!=0{o=o+16
E=K
goto E
}
goto A
F:Fn13802(m,e)
a=m.M
a1=m.ExcPending
if a1==0{goto e
}
a:return 0
G:a2=int32(*_u8(a,uint32(e)+17))
if a2&2==0{goto e
}
H= *_i32(a,uint32(e)+8)
a3= *_i32(a,uint32(H)+4)
I=H
J=a3
goto H
B:l= *_i32(a,uint32(l0)+16)
a5= *_i32(a,uint32(l))
L=a5-1
*_i32(a,uint32(l))=L
if L==0{goto I
}
a7= *_i32(a,uint32(l)+4)
if a7&-1008!=0{goto c
}
Fn13207(m,l)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto c
I:Fn13596(m,l)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto c
C:Fn13596(m,p)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto c
D:be=int32(*_u8(a,uint32(q)+24))
if be!=149{goto J
}
R=q
K:return R|1
J: *(*int32)(unsafe.Add(a,_consts[63]))=q
Q=28089832
*_i32(a,uint32(P))=Q
R=Q
goto K
s:bf= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[61]))=bf
bg= *_i32(a,uint32(l0)+12)
S= *_i32(a,uint32(bg)+60)
if S!=0{goto L
}
M:if b&1048576!=0{goto N
}
O:if b&134217728!=0{goto P
}
Q:if b&524288!=0{goto R
}
S:if b&2097152!=0{goto T
}
if b&4194304==0{goto d
}
aj= *_i32(a,uint32(l0)+12)
t=aj-48
bF= *_i32(a,uint32(t))
ak=bF-1
*_i32(a,uint32(t))=ak
if ak==0{goto U
}
bH= *_i32(a,uint32(aj-44))
if bH&-1008!=0{goto d
}
Fn13207(m,t)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
d:al= *_i32(a,uint32(l0)+32)
if b&262144!=0{goto V
}
*(*int32)(unsafe.Add(a,_consts[62]))=l0
f:u= *_i32(a,uint32(al))
bS= *(*int32)(unsafe.Add(a,_consts[23]))
if bS!=0{goto W
}
return u+28|1
L:r=l0+57
T=S
X:bh=int32(*_u8(a,uint32(r)))
if bh==0{goto g
}
f= *_i32(a,uint32(r-9))
bi= *_i32(a,uint32(f))
U=bi-1
*_i32(a,uint32(f))=U
if U==0{goto Y
}
V= *_i32(a,uint32(f)+4)
if V==26{goto Z
}
X=f
Y=V
aa:if Y&-1008!=0{goto g
}
Fn13207(m,X)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
g:Z=T-1
if Z!=0{r=r+16
T=Z
goto X
}
goto M
Y:Fn13802(m,f)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto g
Z:bk=int32(*_u8(a,uint32(f)+17))
if bk&2==0{goto g
}
W= *_i32(a,uint32(f)+8)
bl= *_i32(a,uint32(W)+4)
X=W
Y=bl
goto aa
N:bn= *_i32(a,uint32(l0)+36)
Fn12098(m,bn)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto O
P:bp= *_i32(a,uint32(l0)+44)
Fn12107(m,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto Q
R:z= *_i32(a,uint32(l0)+12)
br= *_i32(a,uint32(z)+60)
aa=4
bs= *_i32(a,uint32(z)+44)
bt= *_i32(a,uint32(z)+20)
bu= *_i32(a,uint32(l0)+28)
s=l0+br<<(uint(aa)%32)+bs<<(uint(aa)%32)+48
ab=bt-bu
ab:bv=int32(*_u8(a,uint32(s+9)))
if bv==0{goto h
}
g= *_i32(a,uint32(s))
bw= *_i32(a,uint32(g))
ac=bw-1
*_i32(a,uint32(g))=ac
if ac==0{goto ac
}
ad= *_i32(a,uint32(g)+4)
if ad==26{goto ad
}
af=g
ag=ad
ae:if ag&-1008!=0{goto h
}
Fn13207(m,af)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
h:ah=ab+1
if ah!=0{s=s+16
ab=ah
goto ab
}
goto S
ac:Fn13802(m,g)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto h
ad:by=int32(*_u8(a,uint32(g)+17))
if by&2==0{goto h
}
ae= *_i32(a,uint32(g)+8)
bz= *_i32(a,uint32(ae)+4)
af=ae
ag=bz
goto ae
T:n= *_i32(a,uint32(l0)+16)
bB= *_i32(a,uint32(n))
ai=bB-1
*_i32(a,uint32(n))=ai
if ai==0{goto af
}
bD= *_i32(a,uint32(n)+4)
if bD&-1008!=0{goto d
}
Fn13207(m,n)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto d
af:Fn13596(m,n)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto d
U:Fn13596(m,t)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto d
V:bJ=28089384
c= *(*int32)(unsafe.Add(a,_consts[64]))
am= *_i32(a,uint32(c)+8)
*(*int32)(unsafe.Add(a,_consts[64]))=am
cP= *_i64(a,uint32(am))
*(*int64)(unsafe.Add(a,_consts[62]))=cP
bK= *_i32(a,uint32(c)+4)
an=bK-c
if an==16384{goto ag
}
ap= *(*int32)(unsafe.Add(a,_consts[65]))
if 31<uint32(ap){goto n
}
bO= *(*int32)(unsafe.Add(a,_consts[66]))
if an!=bO{goto n
}
bP=28090640
bQ= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(c)+8)=bQ
*(*int32)(unsafe.Add(a,_consts[65]))=ap+1
*(*int32)(unsafe.Add(a,_consts[67]))=c
goto f
ag:ao= *(*int32)(unsafe.Add(a,_consts[68]))
if uint32(ao)<=31{goto ah
}
Fn11415(m,c)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto f
ah:bL=28090648
bM= *(*int32)(unsafe.Add(a,_consts[69]))
*_i32(a,uint32(c)+8)=bM
*(*int32)(unsafe.Add(a,_consts[68]))=ao+1
*(*int32)(unsafe.Add(a,_consts[69]))=c
goto f
n:Fn11415(m,c)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto f
W:bT=int32(*_u8(a,uint32(u)+24))
if bT!=149{goto ai
}
ar=u
aj:return ar|1
ai: *(*int32)(unsafe.Add(a,_consts[63]))=u
aq=28089832
*_i32(a,uint32(al))=aq
ar=aq
goto aj
t:as= *_i32(a,uint32(l0)+12)
bU= *_i32(a,uint32(as)+60)
if 0<bU{goto ak
}
A=b
at=as
al:Fn13624(m,at)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *_i32(a,uint32(l0)+12)
Fn13619(m,bY)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *_i32(a,uint32(l0)+12)
Fn11460(m,b0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
h= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[61]))=h
if A&262144!=0{goto am
}
*(*int32)(unsafe.Add(a,_consts[62]))=l0
i:if A&1073741824==0{goto o
}
cb= *_i32(a,uint32(h)+12)
cc= *_i32(a,uint32(cb)+60)
if 0<cc{goto an
}
ce= *_i32(a,uint32(h)+24)
*_i32(a,uint32(h)+24)=ce|1073741824
o:v= *_i32(a,uint32(h))
cf= *(*int32)(unsafe.Add(a,_consts[23]))
if cf!=0{goto ao
}
return v+28|1
ak:Fn12043(m,l0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *_i32(a,uint32(l0)+12)
A=b|1073741824
at=bW
goto al
am:b2=28089384
d= *(*int32)(unsafe.Add(a,_consts[64]))
au= *_i32(a,uint32(d)+8)
*(*int32)(unsafe.Add(a,_consts[64]))=au
cQ= *_i64(a,uint32(au))
*(*int64)(unsafe.Add(a,_consts[62]))=cQ
b3= *_i32(a,uint32(d)+4)
av=b3-d
if av==16384{goto ap
}
ax= *(*int32)(unsafe.Add(a,_consts[65]))
if 31<uint32(ax){goto p
}
b7= *(*int32)(unsafe.Add(a,_consts[66]))
if av!=b7{goto p
}
b8=28090640
b9= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(d)+8)=b9
*(*int32)(unsafe.Add(a,_consts[65]))=ax+1
*(*int32)(unsafe.Add(a,_consts[67]))=d
goto i
ap:aw= *(*int32)(unsafe.Add(a,_consts[68]))
if uint32(aw)<=31{goto aq
}
Fn11415(m,d)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto i
aq:b4=28090648
b5= *(*int32)(unsafe.Add(a,_consts[69]))
*_i32(a,uint32(d)+8)=b5
*(*int32)(unsafe.Add(a,_consts[68]))=aw+1
*(*int32)(unsafe.Add(a,_consts[69]))=d
goto i
p:Fn11415(m,d)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto i
an:Fn12042(m,h)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto o
ao:cg=int32(*_u8(a,uint32(v)+24))
if cg!=149{goto ar
}
az=v
as:return az|1
ar: *(*int32)(unsafe.Add(a,_consts[63]))=v
ay=28089832
*_i32(a,uint32(h))=ay
az=ay
goto as
u:ch= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[61]))=ch
ci= *_i32(a,uint32(l0)+12)
aA= *_i32(a,uint32(ci)+60)
if aA!=0{goto at
}
au:if b&135790592==0{goto q
}
if b&1048576!=0{goto av
}
aw:if b&524288!=0{goto ax
}
ay:if b&134217728==0{goto q
}
cB= *_i32(a,uint32(l0)+44)
Fn12107(m,cB)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
q:aQ=1
if b&4194304==0{C=aQ
goto m
}
aR= *_i32(a,uint32(l0)+12)
y=aR-48
cD= *_i32(a,uint32(y))
aS=cD-1
*_i32(a,uint32(y))=aS
if aS==0{goto az
}
cF= *_i32(a,uint32(aR-44))
if cF&-1008!=0{C=aQ
goto m
}
Fn13207(m,y)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
return 1
at:w=l0+57
aB=aA
aA:cj=int32(*_u8(a,uint32(w)))
if cj==0{goto j
}
i= *_i32(a,uint32(w-9))
ck= *_i32(a,uint32(i))
aC=ck-1
*_i32(a,uint32(i))=aC
if aC==0{goto aB
}
aD= *_i32(a,uint32(i)+4)
if aD==26{goto aC
}
aF=i
aG=aD
aD:if aG&-1008!=0{goto j
}
Fn13207(m,aF)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
j:aH=aB-1
if aH!=0{w=w+16
aB=aH
goto aA
}
goto au
aB:Fn13802(m,i)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto j
aC:cm=int32(*_u8(a,uint32(i)+17))
if cm&2==0{goto j
}
aE= *_i32(a,uint32(i)+8)
cn= *_i32(a,uint32(aE)+4)
aF=aE
aG=cn
goto aD
av:cp= *_i32(a,uint32(l0)+36)
Fn12098(m,cp)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto aw
ax:B= *_i32(a,uint32(l0)+12)
cr= *_i32(a,uint32(B)+60)
aI=4
cs= *_i32(a,uint32(B)+44)
ct= *_i32(a,uint32(B)+20)
cu= *_i32(a,uint32(l0)+28)
x=l0+cr<<(uint(aI)%32)+cs<<(uint(aI)%32)+48
aJ=ct-cu
aE:cv=int32(*_u8(a,uint32(x+9)))
if cv==0{goto k
}
j= *_i32(a,uint32(x))
cw= *_i32(a,uint32(j))
aK=cw-1
*_i32(a,uint32(j))=aK
if aK==0{goto aF
}
aL= *_i32(a,uint32(j)+4)
if aL==26{goto aG
}
aN=j
aO=aL
aH:if aO&-1008!=0{goto k
}
Fn13207(m,aN)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
k:aP=aJ+1
if aP!=0{x=x+16
aJ=aP
goto aE
}
goto ay
aF:Fn13802(m,j)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto k
aG:cy=int32(*_u8(a,uint32(j)+17))
if cy&2==0{goto k
}
aM= *_i32(a,uint32(j)+8)
cz= *_i32(a,uint32(aM)+4)
aN=aM
aO=cz
goto aH
az:Fn13596(m,y)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
return 1
v:Fn12043(m,l0)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto w
l:aW= *_i32(a,uint32(k)+32)
if aW!=0{k=aW
goto x
}
goto b
y:Fn12042(m,k)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto b
goto b
}
func Fn14747(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aM,cg,ch,ci,cj,b,ck,cl,cm,G,H,aN,ad,cn,ae,aO int32
var af,ag,co,aP,cp,aQ,z,q,ah,ai,cq,cr,aj,ak,cs,aR int32
var ct,al,aS,cu,cv,A,cw,aT,aU,I,aV,cx,aW,aX,J,aY int32
var K,B,g,cy,d,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ int32
var cK,cL,cM,e,cN,am,cO,L,aZ,cP,a0,cQ,cR,c,cS,a1 int32
var an,cT,cU,cV,cW,h,i,cX,N,cY,cZ,r,c0,c1,c2,c3 int32
var a2,O,ao,c4,c5,t,a3,a4,s,a5,P,Q,C,c6,ap,a6 int32
var u,c7,c8,c9,da,db,v,dc,a7,dd,de,aq,a8,df,dg,dh int32
var di,a9,dj,dk,dl,R,dm,dn,S,do,ba,bb,dp,bc,bd,dq int32
var dr,T,ds,be,bf,ar,j,U,D,bg,as,dt,bh,V,at,au int32
var bi,du,dv,dw,bj,bk,bl,bm,av,bn,dx,aw,dy,dz,bo,bp int32
var dA,dB,bq,br,bs,W,bt,dC,bu,dD,dE,ax,ay,dF,dG,dH int32
var dI,dJ,dK,bv,bw,dL,bx,by,dM,dN,X,dO,bz,bA,az,bB int32
var dP,dQ,aA,bC,E,k,w,bD,x,bE,dR,bF,bG,dS,aB,aC int32
var aD,l,Y,n,dT,dU,bH,dV,bI,dW,bJ,aE,bK,bL,aF,Z int32
var bM,dX,bN,dY,dZ,aG,bO,bP,bQ,bR,y,o,d0,bS,bT,d1 int32
var bU,bV,d2,bW,d3,d4,bX,d5,bY,f,d6,aa,bZ,b0,b1,d7 int32
var b2,d8,d9,aH,aI,b3,ea,eb,aJ,aK,ec,b4,b5,ed,aL,ee int32
var ab,b6,ef,eg,b7,eh,ei,ej,F,b8,ek,el,em,b9,en,eo int32
var ep,eq,er,ca,es,et,eu,ev,cb,cc,ew int32
var cd,ac,ce,cf,p int64
_,_,_=dd,dG,ek
aM=0
cg=m.G0
ch=m.G4
if cg-ch<65536{goto C
}
ci=m.G0
m.G0=ci-32
if l0==0{goto D
}
cj=m.G0
b=cj-8256
m.G0=b
ck= *_i32(a,uint32(l0)+uint32(_consts[70]))
if l1!=0{goto E
}
B=0
F:g=Fn37934(m,B,8685424)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
d=8817607
cz=Fn14444(m,d,d)
a=m.M
if cz==0{e=23817200
goto b
}
cA=Fn14444(m,d,9426785)
a=m.M
if cA==0{e=23817212
goto b
}
cB=Fn14444(m,d,9417986)
a=m.M
if cB==0{e=23817224
goto b
}
cC=Fn14444(m,d,9366198)
a=m.M
if cC==0{e=23817236
goto b
}
cD=Fn14444(m,d,9118166)
a=m.M
if cD==0{e=23817248
goto b
}
cE=Fn14444(m,d,9406865)
a=m.M
if cE==0{e=23817260
goto b
}
cF=Fn14444(m,d,9368257)
a=m.M
if cF==0{e=23817272
goto b
}
cG=Fn14444(m,d,8956711)
a=m.M
if cG==0{e=23817284
goto b
}
cH=Fn14444(m,d,8996192)
a=m.M
if cH==0{e=23817296
goto b
}
cI=Fn14444(m,d,9382076)
a=m.M
if cI==0{e=23817308
goto b
}
cJ=Fn14444(m,d,9384744)
a=m.M
if cJ==0{e=23817320
goto b
}
cK=Fn14444(m,d,8573942)
a=m.M
if cK==0{e=23817332
goto b
}
cL=Fn14444(m,d,9408296)
a=m.M
if cL==0{e=23817344
goto b
}
cM=Fn14444(m,d,8436996)
a=m.M
if cM!=0{am= -1
goto G
}
e=23817356
b:cN= *_i32(a,uint32(e))
am=cN
G:if g!=0{goto H
}
I:cO=m.G0
L=cO-16
m.G0=L
*_i32(a,uint32(L))=B
aZ=0
Fn14607(m,l0,aZ,aZ,574,L)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
m.G0=L+16
cb= -1
J:m.G0=b+8256
cc=cb
K:ew=m.G0
m.G0=ew+32
return cc
C:base.Wasm_trap_unreachable()
for{}
D:cc= -28
goto K
E:cl=int32(*_u8(a,uint32(l1)))
if cl!=126{K=l1
goto g
}
cm=int32(*_u8(a,uint32(l1)+1))
if cm!=47{K=l1
goto g
}
G=9298737
H=0
Fn37763(m)
a=m.M
aN=Fn37989(m,G,61)
a=m.M
if G==aN{goto L
}
ad=aN-G
cn=int32(*_u8(a,uint32(ad)+uint32(_consts[71])))
if cn!=0{z=H
goto e
}
ae= *(*int32)(unsafe.Add(a,_consts[72]))
if ae==0{z=H
goto e
}
aO= *_i32(a,uint32(ae))
if aO==0{z=H
goto e
}
af=aO
ag=ae+4
M:co=Fn38000(m,G,af,ad)
a=m.M
if co==0{goto N
}
O:aQ= *_i32(a,uint32(ag))
if aQ!=0{af=aQ
ag=ag+4
goto M
}
z=H
e:q=z
P:if q==0{K=l1
goto g
}
ah=l1+1
ai=0
if ah==ai{aj=ai
goto j
}
cq=int32(*_u8(a,uint32(ah)))
if cq==0{aj=ai
goto j
}
cr=Fn37997(m,l1+2)
a=m.M
aj=cr+1
j:ak=0
if q==ak{al=ak
goto k
}
cs=int32(*_u8(a,uint32(q)))
if cs==0{al=ak
goto k
}
aR=1
ct=Fn37997(m,q+aR)
a=m.M
al=ct+aR
k:aS= *_i32(a,uint32(l0)+uint32(_consts[73]))
cu= *_i32(a,uint32(aS))
cv= *_i32(a,uint32(cu))
A=m.T0[cv].(func(*base.Module,int32,int32)int32)(m,aS,aj+al+1)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
aT=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(A))=uint8(aT)
if aT==0{goto Q
}
aU=1
I=0
R:aV=int32(*_u8(a,uint32(I+(q+aU))))
*_u8(a,uint32(I+(A+aU)))=uint8(aV)
if aV!=0{I=I+1
goto R
}
Q:cx=Fn37997(m,A)
a=m.M
aW=cx+A
aX=int32(*_u8(a,uint32(ah)))
*_u8(a,uint32(aW))=uint8(aX)
if aX==0{goto S
}
J=0
T:aY=int32(*_u8(a,uint32(J+(l1+2))))
*_u8(a,uint32(J+(aW+1)))=uint8(aY)
if aY!=0{J=J+1
goto T
}
S:K=A
g:B=K
goto F
L:q=0
goto P
U:z=aP+1
goto e
N:aP=af+ad
cp=int32(*_u8(a,uint32(aP)))
if cp==61{goto U
}
goto O
a:return 0
V:a0= *_i32(a,uint32(l0)+uint32(_consts[73]))
cQ= *_i32(a,uint32(a0))
cR= *_i32(a,uint32(cQ))
c=m.T0[cR].(func(*base.Module,int32,int32)int32)(m,a0,324)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
a1=0
base.MemoryFill(m,c+4,a1,int32(316))
*_i32(a,uint32(c)+296)=am
*_i64(a,uint32(c)+288)=4294967297
*_i32(a,uint32(c)+320)=l0
*_i32(a,uint32(c))=a1
*_i32(a,uint32(c)+20)=5
an= *_i32(a,uint32(l0)+uint32(_consts[73]))
*_i32(a,uint32(c)+8)=an
cT= *_i32(a,uint32(an))
cU= *_i32(a,uint32(cT))
cV=m.T0[cU].(func(*base.Module,int32,int32)int32)(m,an,20)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
*_i32(a,uint32(c)+284)=0
*_i32(a,uint32(c)+12)=cV
h= *_i32(a,uint32(l0)+uint32(_consts[73]))
i=c+304
cX=m.G0
N=cX-144
m.G0=N
cY= *_i32(a,uint32(h))
cZ= *_i32(a,uint32(cY))
r=m.T0[cZ].(func(*base.Module,int32,int32)int32)(m,h,16)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if r==0{goto W
}
c1= *_i32(a,uint32(g)+68)
if c1<0{goto X
}
c3=Fn37920(m,g)
a=m.M
a2= *_i32(a,uint32(g)+56)
if c3==0{O=a2
goto l
}
Fn37921(m,g)
a=m.M
O=a2
l:if O<0{goto Y
}
ao=O
Z:c4=Fn14066(m,ao,N)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
if c4== -1{goto m
}
cd= *_i64(a,uint32(N)+48)
if cd==0{goto m
}
t=base.I32_wrap_i64(cd)
*_i32(a,uint32(r)+12)=t
a3=1
if t==0{goto aa
}
a4=t+24
if uint32(a4)<uint32(t){goto ab
}
s=Fn38022(m,a4)
a=m.M
if s==0{goto ac
}
*_i32(a,uint32(s)+16)=t
*_i64(a,uint32(s)+8)=0
*_i32(a,uint32(s)+4)=a3
*_i32(a,uint32(s))=a3
a5=s+24
P=t
Q=a5
ac=0
ad:C=Fn37739(m,ao,Q,P,ac)
a=m.M
if C<0{goto ae
}
if C==0{goto af
}
ap=P-C
a6=Q+C
ce=ac+base.I64_extend_i32_u(C)
ag:if ap!=0{P=ap
Q=a6
ac=ce
goto ad
}
af:u=a5
f: *_i32(a,uint32(r)+4)=u
if u!= -1{goto ah
}
m:c7= *_i32(a,uint32(h))
c8= *_i32(a,uint32(c7)+8)
m.T0[c8].(func(*base.Module,int32,int32))(m,h,r)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
da= *_i32(a,uint32(h))
db= *_i32(a,uint32(da))
v=m.T0[db].(func(*base.Module,int32,int32)int32)(m,h,24)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if v!=0{goto ai
}
a7= -1
aj:aq=a7
n:m.G0=N+144
if aq!=0{goto ak
}
*_i32(a,uint32(c)+300)=0
R=c
al: *_i32(a,uint32(l0)+920)=R
if R!=0{goto am
}
S= -1
an: *_i32(a,uint32(l0)+916)=S
if uint32(S)<=127{goto ao
}
ba=0
ap:if ba==0{goto o
}
aq:bb= *_i32(a,uint32(l0)+916)
if uint32(bb)<=127{goto ar
}
bc=0
as:if bc!=0{goto o
}
bd= *_i32(a,uint32(l0)+920)
if bd!=0{goto at
}
T= -1
au: *_i32(a,uint32(l0)+916)=T
if uint32(T)<=127{goto av
}
be=0
aw:if be!=0{goto aq
}
o:bf= *_i32(a,uint32(l0)+916)
if bf!= -1{goto ax
}
ay:ed= *_i32(a,uint32(l0)+920)
aL=ed+304
ee= *_i32(a,uint32(aL)+4)
if ee==10207{goto az
}
F= *_i32(a,uint32(aL))
if F==0{goto p
}
b8= *_i32(a,uint32(F))
if b8==0{goto p
}
ek=Fn37923(m,b8)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
p:Fn14434(m,F+4)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
b9= *_i32(a,uint32(F)+4)
en= *_i32(a,uint32(b9))
eo= *_i32(a,uint32(en)+8)
m.T0[eo].(func(*base.Module,int32,int32))(m,b9,F)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
aA:eq= *_i32(a,uint32(l0)+920)
Fn14465(m,eq)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
*_i32(a,uint32(l0)+920)=0
if B!=l1{goto aB
}
q:ev= *_i32(a,uint32(l0)+uint32(_consts[70]))
cb=base.B2i32(uint32(ck)<uint32(ev))
goto J
H:if 0<=am{goto V
}
goto I
W:aq= -1
goto n
ah: *_i32(a,uint32(r))=h
*_i32(a,uint32(r)+8)=0
dd=Fn37923(m,g)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
*_i32(a,uint32(i)+12)=10206
*_i32(a,uint32(i)+4)=10207
*_i32(a,uint32(i)+8)=10208
*_i32(a,uint32(i))=r
aq=aM
goto n
X:c2= *_i32(a,uint32(g)+56)
O=c2
goto l
Y: *(*int32)(unsafe.Add(a,_consts[74]))=8
ao= -1
goto Z
aa: *(*int32)(unsafe.Add(a,_consts[74]))=28
u= -1
goto f
ab: *(*int32)(unsafe.Add(a,_consts[74]))=48
u= -1
goto f
ac: *(*int32)(unsafe.Add(a,_consts[74]))=48
u= -1
goto f
ae:c6= *(*int32)(unsafe.Add(a,_consts[74]))
if c6==27{ap=P
a6=Q
ce=ac
goto ag
}
Fn38023(m,s)
a=m.M
u= -1
goto f
ai:cf=0
*_i64(a,uint32(v)+16)=cf
*_i64(a,uint32(v)+8)=cf
*_i32(a,uint32(v)+4)=h
*_i32(a,uint32(v))=g
*_i32(a,uint32(i)+12)=10131
*_i32(a,uint32(i)+4)=10132
*_i32(a,uint32(i)+8)=10133
*_i32(a,uint32(i))=v
a7=0
goto aj
ak:a8= *_i32(a,uint32(c)+8)
df= *_i32(a,uint32(c)+12)
dg= *_i32(a,uint32(a8))
dh= *_i32(a,uint32(dg)+8)
m.T0[dh].(func(*base.Module,int32,int32))(m,a8,df)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
a9= *_i32(a,uint32(c)+8)
dj= *_i32(a,uint32(a9))
dk= *_i32(a,uint32(dj)+8)
m.T0[dk].(func(*base.Module,int32,int32))(m,a9,c)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
R=0
goto al
am:dm=Fn14467(m,R)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
S=dm
goto an
ao:do= *_i32(a,uint32(S<<2)+uint32(_consts[75]))
ba=int32(uint32(do)>>3)&1
goto ap
ar:dp= *_i32(a,uint32(bb<<2)+uint32(_consts[75]))
bc=int32(uint32(dp)>>4)&1
goto as
at:dq=Fn14467(m,bd)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
T=dq
goto au
av:ds= *_i32(a,uint32(T<<2)+uint32(_consts[75]))
be=int32(uint32(ds)>>3)&1
goto aw
ax:ar=bf
j=aM
aC:p=0
*_i64(a,uint32(b)+uint32(_consts[76]))=p
*_i64(a,uint32(b)+uint32(_consts[77]))=p
*_i64(a,uint32(b)+uint32(_consts[78]))=p
*_i64(a,uint32(b)+uint32(_consts[79]))=p
*_i64(a,uint32(b)+uint32(_consts[80]))=p
*_i64(a,uint32(b)+uint32(_consts[81]))=p
*_i64(a,uint32(b)+uint32(_consts[82]))=p
*_i64(a,uint32(b)+uint32(_consts[83]))=p
switch ar-35{case 0,12:f=j
goto c
default:}
U=ar
D=0
aD:switch U+1{case 0,11:f=j
goto c
case 1,2,3,4,5,6,7,8,9,10:goto aE
default:}
if U==58{goto r
}
aE: *_u8(a,uint32(b- -8192+D))=uint8(U)
bg= *_i32(a,uint32(l0)+920)
if bg!=0{goto aF
}
bh= -1
*_i32(a,uint32(l0)+916)=bh
if D!=62{bY=bh
goto s
}
f=j
c:d6= *_i32(a,uint32(l0)+916)
aa=d6
t:switch aa+1{case 0,11:aI=aa
goto u
default:case 14:goto aG
}
bZ= *_i32(a,uint32(l0)+920)
if bZ==0{goto aH
}
b1=Fn14467(m,bZ)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
*_i32(a,uint32(l0)+916)=b1
aa=b1
goto t
s:U=bY
D=D+1
goto aD
r:V= -32
aI:at=b- -8192
au= *_i32(a,uint32(V)+uint32(_consts[84]))
bi=int32(*_i8(a,uint32(at)))
du=Fn14713(m,bi)
a=m.M
dv=int32(*_i8(a,uint32(au)))
dw=Fn14713(m,dv)
a=m.M
if du==dw{goto aJ
}
bo=at
bp=au
aK:dA=int32(*_i8(a,uint32(bo)))
dB=int32(*_i8(a,uint32(bp)))
if dB<dA{goto aL
}
bq= -1
aM:br=bq
aN:if br==0{goto aO
}
bs=V+32
if uint32(bs)<=3295{V=bs
goto aI
}
W=0
aP:bt= -1
dC= *_i32(a,uint32(l0)+916)
if dC!=bt{goto aQ
}
ay=bt
aR:if W!=0{goto aS
}
dI= *_i32(a,uint32(l0)+uint32(_consts[85]))
if dI==0{goto aT
}
aU:if uint32(ay)<=127{goto aV
}
bv=0
aW:if bv==0{goto v
}
aX:bw= *_i32(a,uint32(l0)+916)
if uint32(bw)<=127{goto aY
}
bx=0
aZ:if bx!=0{goto v
}
by= *_i32(a,uint32(l0)+920)
if by!=0{goto a0
}
X= -1
a1: *_i32(a,uint32(l0)+916)=X
if uint32(X)<=127{goto a2
}
bz=0
a3:if bz!=0{goto aX
}
v:bA=0
az= *_i32(a,uint32(l0)+916)
switch az-34{case 0,5:goto a4
default:bC=az
E=bA
}
a5:k=bA
w=bC
bD=0
x=j
a6:bE=w+1
if 14<uint32(bE){goto w
}
if int32(1)<<(uint(bE)%32)&18433==0{goto w
}
y=k
o=x
d:d0=0
*_u8(a,uint32(y+b))=uint8(d0)
bS= *_i32(a,uint32(l0)+uint32(_consts[85]))
if bS!=0{goto a7
}
bV= *_i32(a,uint32(l0)+uint32(_consts[86]))
if bV!=0{bW=bV
goto x
}
a8:Fn14616(m,l0,b- -8192)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
f=o
goto c
a9:if as!=58{f=j
goto c
}
goto r
aF:as=Fn14467(m,bg)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
*_i32(a,uint32(l0)+916)=as
if D==62{goto a9
}
bY=as
goto s
aO:W=V+24002336
goto aP
aJ:bj=at
bk=au
bl=bi
ba:if bl&255==0{goto bb
}
bm=1
av=bj+bm
bn=int32(*_i8(a,uint32(av)))
dx=Fn14713(m,bn)
a=m.M
aw=bk+bm
dy=int32(*_i8(a,uint32(aw)))
dz=Fn14713(m,dy)
a=m.M
if dx==dz{bj=av
bk=aw
bl=bn
goto ba
}
bo=av
bp=aw
goto aK
bb:br=0
goto aN
aL:bq=1
goto aM
aQ:bu= *_i32(a,uint32(l0)+920)
if bu!=0{goto bc
}
ax= -1
bd: *_i32(a,uint32(l0)+916)=ax
ay=ax
goto aR
bc:dD=Fn14467(m,bu)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
ax=dD
goto bd
aS:dF= *_i32(a,uint32(W)+20)
dG=m.T0[dF].(func(*base.Module,int32,int32)int32)(m,l0,W)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
f=j
goto c
y:if bX!=0{f=o
goto c
}
goto a8
x:d3=m.T0[bW].(func(*base.Module,int32,int32,int32)int32)(m,l0,b- -8192,b)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
bX=base.B2i32(d3!=0)
goto y
be:Fn14616(m,l0,b- -8192)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
f=j
goto c
aT:dJ= *_i32(a,uint32(l0)+uint32(_consts[86]))
if dJ==0{goto be
}
goto aU
aV:dK= *_i32(a,uint32(ay<<2)+uint32(_consts[75]))
bv=int32(uint32(dK)>>3)&1
goto aW
aY:dL= *_i32(a,uint32(bw<<2)+uint32(_consts[75]))
bx=int32(uint32(dL)>>4)&1
goto aZ
a0:dM=Fn14467(m,by)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
X=dM
goto a1
a2:dO= *_i32(a,uint32(X<<2)+uint32(_consts[75]))
bz=int32(uint32(dO)>>3)&1
goto a3
a4:bB= *_i32(a,uint32(l0)+920)
if bB!=0{goto bf
}
aA= -1
bg: *_i32(a,uint32(l0)+916)=aA
bC=aA
E=az
goto a5
bf:dP=Fn14467(m,bB)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
aA=dP
goto bg
w:if E==0{goto bh
}
if w==E{y=k
o=x
goto d
}
bh:if uint32(w)<=127{goto bi
}
bF=0
bj:if bF==0{aF=w
Z=x
goto h
}
if bD&1!=0{aF=32
Z=x
goto h
}
bG= -1
dS= *_i32(a,uint32(l0)+916)
if dS!=bG{goto bk
}
aC=x
aD=2
z:l=bG
Y=aD
n=aC
i:switch Y{case 0:goto bl
case 1:goto bm
default:}
bH=l+1
if 14<uint32(bH){goto A
}
if int32(1)<<(uint(bH)%32)&18433==0{goto A
}
y=k
o=n
goto d
h: *_u8(a,uint32(k+b))=uint8(aF)
bM= -1
dX= *_i32(a,uint32(l0)+916)
if dX!=bM{goto bn
}
bO=bM
bo:bP=8190
bQ=1
bR=k+bQ
if bR!=bP{k=bR
w=bO
bD=bQ
x=Z
goto a6
}
y=bP
o=Z
goto d
bi:dR= *_i32(a,uint32(w<<2)+uint32(_consts[75]))
bF=int32(uint32(dR)>>3)&1
goto bj
bk:aB= *_i32(a,uint32(l0)+920)
if aB!=0{aC=aB
aD=0
goto z
}
aC=aB
aD=1
goto z
bp:y=k
o=n
goto d
B:l=bK
Y=1
n=bL
goto i
bm: *_i32(a,uint32(l0)+916)=l
Y=2
goto i
bl:dT=Fn14467(m,n)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
bK=dT
bL=n
goto B
A:if E==0{goto bq
}
if l==E{y=k
o=n
goto d
}
bq:if uint32(l)<=127{goto br
}
bI=0
bs:if bI==0{aF=l
Z=n
goto h
}
dW= *_i32(a,uint32(l0)+916)
if dW== -1{goto bp
}
bJ= -1
aE= *_i32(a,uint32(l0)+920)
if aE==0{bK=bJ
bL=aE
goto B
}
l=bJ
Y=0
n=aE
goto i
br:dV= *_i32(a,uint32(l<<2)+uint32(_consts[75]))
bI=int32(uint32(dV)>>3)&1
goto bs
bn:bN= *_i32(a,uint32(l0)+920)
if bN!=0{goto bt
}
aG= -1
bu: *_i32(a,uint32(l0)+916)=aG
bO=aG
goto bo
bt:dY=Fn14467(m,bN)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
aG=dY
goto bu
a7:bT=m.T0[bS].(func(*base.Module,int32,int32)int32)(m,b- -8192,b)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
bU= *_i32(a,uint32(l0)+uint32(_consts[86]))
if bU==0{bX=bT
goto y
}
if bT!=0{f=o
goto c
}
bW=bU
goto x
bv:b5= *_i32(a,uint32(l0)+916)
if b5!= -1{ar=b5
j=f
goto aC
}
goto ay
u:if aI==10{goto bw
}
aK=aI
bx:if uint32(aK)<=127{goto by
}
b4=0
bz:if b4!=0{goto c
}
goto bv
aG:b2= *_i32(a,uint32(l0)+920)
if b2!=0{goto bA
}
aH= -1
bB: *_i32(a,uint32(l0)+916)=aH
aI=aH
goto u
aH:b0= -1
*_i32(a,uint32(l0)+916)=b0
aa=b0
goto t
bA:d8=Fn14467(m,b2)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
aH=d8
goto bB
bw:b3= *_i32(a,uint32(l0)+920)
if b3!=0{goto bC
}
aJ= -1
bD: *_i32(a,uint32(l0)+916)=aJ
aK=aJ
goto bx
bC:ea=Fn14467(m,b3)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
aJ=ea
goto bD
by:ec= *_i32(a,uint32(aK<<2)+uint32(_consts[75]))
b4=int32(uint32(ec)>>3)&1
goto bz
az:ab= *_i32(a,uint32(aL))
b6= *_i32(a,uint32(ab)+4)
ef= *_i32(a,uint32(ab)+12)
eg= *_i32(a,uint32(b6-8))
if ef!=eg{goto bE
}
Fn38023(m,b6-24)
a=m.M
bF:b7= *_i32(a,uint32(ab))
eh= *_i32(a,uint32(b7))
ei= *_i32(a,uint32(eh)+8)
m.T0[ei].(func(*base.Module,int32,int32))(m,b7,ab)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
goto aA
bE: *(*int32)(unsafe.Add(a,_consts[74]))=28
goto bF
aB:ca= *_i32(a,uint32(l0)+uint32(_consts[73]))
es= *_i32(a,uint32(ca))
et= *_i32(a,uint32(es)+8)
m.T0[et].(func(*base.Module,int32,int32))(m,ca,B)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
goto q
goto q
}
func Fn14877(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var cH,i,c,b,cI,an,cJ,j,cK,aP,ao,cL,cM,aQ,aR,aS int32
var ap,O,P,cN,Q,x,R,aT,aU,aV,aW,aq,aX,cO,aY,aZ int32
var ar,a0,a1,cP,cQ,as,at,k,a2,a3,a4,a5,a6,a7,au,cR int32
var S,a8,a9,ba,T,av,aw,cS,cT,y,bb,bc,bd,ax,be,cU int32
var bf,bg,ay,bh,bi,bj,cV,z,bk,bl,bm,cW,bn,g,U,bo int32
var A,V,cX,bp,d,W,bq,br,cY,bs,bt,cZ,bu,c0,bv,bw int32
var bx,by,bz,bA,bB,bC,B,X,bD,bE,bF,Y,C,D,E,F int32
var bG,bH,bI,az,bJ,bK,aA,bL,aB,l,aC,aD,bM,c1,c2,bN int32
var bO,Z,bP,aE,bQ,bR,bS,n,G,c3,c4,bT,o,aF,c5,c6 int32
var bU,p,aa,bV,q,H,ab,c7,bW,e,ac,bX,bY,c8,bZ,b0 int32
var c9,b1,da,b2,b3,ad,aG,b4,db,b5,b6,aH,b7,I,aI,b8 int32
var b9,ca,ae,aJ,af,f,dc,aK,cb,ag,cc,aL,dd,J,cd,ah int32
var ce,cf,cg,r,ch,ci,cj,ck,cl,K,s,de,df,cm,aM,t int32
var dg,dh,cn,h,ai,co,cp,cq,cr,cs,u,ct,cu,cv,cw,cx int32
var L,v,di,dj,cy,aN,w,dk,dl,cz,aO,cA,aj,ak,cB,N int32
var cC int32
var dm,cD,cE,dn,do,dp,dq,dr,ds,dt,du,dv,dw,dx,al,cF int64
var am,cG int64
cH=m.G0
i=cH-256
m.G0=i
c= *_i32(a,uint32(l0)+4)
b=l1-c
cI= *_i32(a,uint32(l0)+184)
an= *_i32(a,uint32(l0)+16)
cJ= *_i32(a,uint32(l0)+24)
dm= *_i64(a,uint32(l1))
cD=dm* -3523014627271114752
j= *_i32(a,uint32(l0)+180)
cK= *_i32(a,uint32(j)+36)
aP=base.I32_wrap_i64(int64(uint64(cD)>>(uint(base.I64_extend_i32_u(56-cK))%64)))
ao=4
cL= *_i32(a,uint32(j)+40)
cM= *_i32(a,uint32(j)+92)
aQ= *_i32(a,uint32(l0)+12)
aR= *_i32(a,uint32(l0)+196)
if uint32(ao)<=uint32(aR){goto p
}
aS=aR
q:cE= *_i64(a,uint32(l0)+80)
ap= *_i32(a,uint32(l0)+36)
O= *_i32(a,uint32(l0)+40)
P= *_i32(a,uint32(l0)+92)
cN= *_i32(a,uint32(l0)+220)
if cN==0{goto r
}
*_i32(a,uint32(l0)+28)=b
z=base.I32_wrap_i64(int64(uint64(cD^cE)>>(uint(base.I64_extend_i32_u(56-ap))%64)))
s:bk=268435440
bl=int32(uint32(aP)>>(uint(ao)%32))&bk
bm=int32(1)<<(uint(aS)%32)
cW= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=cW+z
bn=int32(uint32(z)>>4)&bk
g=O+bn
U=int32(*_u8(a,uint32(g)))
bo=P+bn<<2
A=16843009
V=z&255*A
cX= *_i32(a,uint32(g)+12)
bp=V^cX
d= -2139062144
W=2113665
bq=24
br=240
cY= *_i32(a,uint32(g)+8)
bs=cY^V
bt=28
cZ= *_i32(a,uint32(g)+4)
bu=cZ^V
c0= *_i32(a,uint32(g))
bv=c0^V
bw=(int32(uint32((bp|d-A|bp)&d*W)>>(uint(bq)%32))&br|int32(uint32((bs|d-A|bs)&d*W)>>(uint(bt)%32)))<<8|int32(uint32((bu|d-A|bu)&d*W)>>(uint(bq)%32))&br|int32(uint32((bv|d-A|bv)&d*W)>>(uint(bt)%32))
if bw==65535{goto t
}
bx=int32(1)<<(uint(cI)%32)
if uint32(bx)<uint32(b-an){goto u
}
by=an
v:if cJ!=0{goto w
}
bz=by
x:bA=0
bB=bw^ -1
bC=15
B=bA
al=base.I64_extend_i32_u(int32(int64(int32(uint32(bB&65535)>>(uint(U&bC)%32)))|int64(bB<<(uint((bA-U)&bC)%32))))&65535
X=bm
y:bD=(base.I32_wrap_i64(base.I64_ctz(al))+U)&15
if bD!=0{goto z
}
Y=B
C=X
A:cF=(al-1)&al
if cF==0{D=Y
E=C
goto b
}
if C!=0{B=Y
al=cF
X=C
goto y
}
D=Y
E=C
b:F=bl+cL
bG=15
bH=(U-1)&bG
if bH!=0{goto B
}
bI=bG
C:az=bI+bH
*_u8(a,uint32(g))=uint8(az)
*_u8(a,uint32(az+g))=uint8(z)
bJ= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bJ+1
*_i32(a,uint32(bo+az<<2))=bJ
if D==0{goto D
}
bK=4
aA=3
bL=l2-aA
aB=0
l=aA
E:aC= *_i32(a,uint32(i+aB<<2))
aD=c+aC
bM=3
c1= *_i32(a,uint32(aD+l-bM))
c2= *_i32(a,uint32(l1+l-bM))
if c1!=c2{aa=l
goto d
}
if uint32(bL)<=uint32(l1){goto F
}
bN= *_i32(a,uint32(aD))
bO= *_i32(a,uint32(l1))
if bN==bO{goto G
}
p=int32(uint32(base.I32_ctz(bO^bN))>>3)
e:if uint32(p)<=uint32(l){aa=l
goto d
}
*_i32(a,uint32(l3))=b+aA-aC
if l1+p==l2{q=p
goto f
}
aa=p
d:bV=aB+1
if bV!=D{aB=bV
l=aa
goto E
}
q=aa
f:H=16843009
ab=aP&255*H
c7= *_i32(a,uint32(F)+12)
bW=ab^c7
e= -2139062144
ac=2113665
bX=24
bY=240
c8= *_i32(a,uint32(F)+8)
bZ=c8^ab
b0=28
c9= *_i32(a,uint32(F)+4)
b1=c9^ab
da= *_i32(a,uint32(F))
b2=da^ab
b3=(int32(uint32((bW|e-H|bW)&e*ac)>>(uint(bX)%32))&bY|int32(uint32((bZ|e-H|bZ)&e*ac)>>(uint(b0)%32)))<<8|int32(uint32((b1|e-H|b1)&e*ac)>>(uint(bX)%32))&bY|int32(uint32((b2|e-H|b2)&e*ac)>>(uint(b0)%32))
if b3==65535{N=q
goto a
}
if E==0{N=q
goto a
}
ad=c+aQ
aG= *_i32(a,uint32(j))
b4= *_i32(a,uint32(j)+4)
db= *_i32(a,uint32(j)+12)
b5=0
b6=b3^ -1
aH=int32(*_u8(a,uint32(F)))
b7=15
I=b5
am=base.I64_extend_i32_u(int32(int64(int32(uint32(b6&65535)>>(uint(aH&b7)%32)))|int64(b6<<(uint((b5-aH)&b7)%32))))&65535
aI=E
H:b8=(base.I32_wrap_i64(base.I64_ctz(am))+aH)&15
if b8!=0{goto I
}
ae=I
aJ=aI
J:cG=(am-1)&am
if cG==0{af=ae
goto g
}
if aJ!=0{I=ae
am=cG
aI=aJ
goto H
}
af=ae
g:if af==0{N=q
goto a
}
f=l1+4
dc= *_i32(a,uint32(l1))
aK=i
cb=af
ag=q
K:cc= *_i32(a,uint32(aK))
aL=b4+cc
dd= *_i32(a,uint32(aL))
if dd!=dc{ak=ag
goto h
}
J=aL+4
cd=f+(aG-J)
if uint32(cd)<uint32(l2){goto L
}
ah=l2
M:ce=ah-3
if uint32(f)<uint32(ce){goto N
}
K=J
s=f
O:if uint32(ah-1)<=uint32(s){aM=K
t=s
goto i
}
de=int32(*_u16(a,uint32(K)))
df=int32(*_u16(a,uint32(s)))
if de!=df{aM=K
t=s
goto i
}
cm=2
aM=K+cm
t=s+cm
i:if uint32(t)<uint32(ah){goto P
}
cn=t
Q:h=cn-f
j:if aG==h+J{goto R
}
cA=h
S:aj=cA+4
if uint32(aj)<=uint32(ag){ak=ag
goto h
}
*_i32(a,uint32(l3))=aG+b+3-(cc+(b4+aQ))
if l1+aj==l2{N=aj
goto a
}
ak=aj
h:cB=cb-1
if cB!=0{aK=aK+4
cb=cB
ag=ak
goto K
}
N=ak
a:m.G0=i+256
return N
p:aS=ao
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
a2=8
a3=1
a4=l1+a3
a5=k+c
a6=a4-a5+a3
if uint32(a2)<=uint32(a6){goto W
}
a7=a6
X:if uint32(a5)<=uint32(a4){goto Y
}
au=0
Z:if uint32(k+au)<=uint32(k){T=k
av=as
aw=at
goto k
}
cR= *_i32(a,uint32(l0)+36)
dq= *_i64(a,uint32(l0)+80)
S=k
a8=au
aa:dr= *_i64(a,uint32(S+c))
ds=int64(uint64(dr*-3523014627271114752^dq)>>(uint(base.I64_extend_i32_u(56-cR))%64))
*_u32(a,uint32(Q+S&7<<2))=uint32(ds)
a9=1
ba=a8-a9
if ba!=0{S=S+a9
a8=ba
goto aa
}
T=k
av=as
aw=at
k:if uint32(T)<uint32(b){goto ab
}
ac: *_i32(a,uint32(l0)+28)=b
bj=Q+b&7<<2
cV= *_i32(a,uint32(bj))
dw= *_i64(a,uint32(b+c)+8)
dx=int64(uint64(dw*-3523014627271114752^cE)>>(uint(base.I64_extend_i32_u(56-ap))%64))
*_u32(a,uint32(bj))=uint32(dx)
z=cV
goto s
T:T=x
av=O
aw=P
goto k
U:R=0
ad:aT=x+R
aU=Q+aT&7<<2
aV= *_i32(a,uint32(aU))
dn= *_i64(a,uint32(l0)+80)
do= *_i64(a,uint32(R+(x+c+8)))
dp=int64(uint64(dn^do*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-ap))%64))
*_u32(a,uint32(aU))=uint32(dp)
aW=int32(uint32(aV)>>4)&268435440
aq=O+aW
aX=15
cO=int32(*_u8(a,uint32(aq)))
aY=(cO-1)&aX
if aY!=0{goto ae
}
aZ=aX
af:ar=aZ+aY
*_u8(a,uint32(aq))=uint8(ar)
*_u8(a,uint32(aq+ar))=uint8(aV)
a0=2
*_i32(a,uint32(P+aW<<(uint(a0)%32)+ar<<(uint(a0)%32)))=aT
a1=R+1
if a1!=96{R=a1
goto ad
}
cP= *_i32(a,uint32(l0)+92)
cQ= *_i32(a,uint32(l0)+40)
as=cQ
at=cP
goto V
ae:aZ=0
goto af
W:a7=a2
goto X
Y:au=a7
goto Z
ab:cS= *_i32(a,uint32(l0)+4)
cT= *_i32(a,uint32(l0)+36)
y=T
ag:bb=Q+y&7<<2
bc= *_i32(a,uint32(bb))
dt= *_i64(a,uint32(l0)+80)
du= *_i64(a,uint32(y+(cS+8)))
dv=int64(uint64(dt^du*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-cT))%64))
*_u32(a,uint32(bb))=uint32(dv)
bd=int32(uint32(bc)>>4)&268435440
ax=av+bd
be=15
cU=int32(*_u8(a,uint32(ax)))
bf=(cU-1)&be
if bf!=0{goto ah
}
bg=be
ai:ay=bg+bf
*_u8(a,uint32(ax))=uint8(ay)
*_u8(a,uint32(ay+ax))=uint8(bc)
bh=2
*_i32(a,uint32(aw+bd<<(uint(bh)%32)+ay<<(uint(bh)%32)))=y
bi=y+1
if uint32(bi)<uint32(b){y=bi
goto ag
}
goto ac
ah:bg=0
goto ai
t:D=0
E=bm
goto b
u:by=b-bx
goto v
w:bz=an
goto x
z:bE= *_i32(a,uint32(bo+bD<<2))
if uint32(bE)<uint32(bz){D=B
E=X
goto b
}
*_i32(a,uint32(i+B<<2))=bE
bF=1
Y=B+bF
C=X-bF
goto A
B:bI=0
goto C
D:q=3
goto f
l:if uint32(l2-1)<=uint32(n){o=n
aF=G
goto m
}
c3=int32(*_u16(a,uint32(G)))
c4=int32(*_u16(a,uint32(n)))
if c3!=c4{o=n
aF=G
goto m
}
bT=2
o=n+bT
aF=G+bT
m:if uint32(o)<uint32(l2){goto aj
}
bU=o
ak:p=bU-l1
goto e
F:n=l1
G=aD
goto l
G:Z=0
al:bP=Z+(aC+(c+bK))
aE=Z+(l1+bK)
if uint32(bL)<=uint32(aE){n=aE
G=bP
goto l
}
bQ=Z+4
bR= *_i32(a,uint32(bP))
bS= *_i32(a,uint32(aE))
if bR==bS{Z=bQ
goto al
}
p=int32(uint32(base.I32_ctz(bS^bR))>>3)+bQ
goto e
aj:c5=int32(*_u8(a,uint32(aF)))
c6=int32(*_u8(a,uint32(o)))
bU=o+base.B2i32(c5==c6)
goto ak
I:b9= *_i32(a,uint32(cM+bl<<2+b8<<2))
if uint32(b9)<uint32(db){af=I
goto g
}
*_i32(a,uint32(i+I<<2))=b9
ca=1
ae=I+ca
aJ=aI-ca
goto J
am:h=int32(uint32(base.I32_ctz(cf^cg))>>3)
goto j
L:ah=cd
goto M
N:cf= *_i32(a,uint32(J))
cg= *_i32(a,uint32(f))
if cf!=cg{goto am
}
cC=8
r=0
an:ch=r+(l1+cC)
if uint32(ce)<=uint32(ch){goto ao
}
ci=r+4
cj= *_i32(a,uint32(r+(aL+cC)))
ck= *_i32(a,uint32(ch))
if cj==ck{r=ci
goto an
}
h=int32(uint32(base.I32_ctz(ck^cj))>>3)+ci
goto j
ao:cl=4
K=J+r+cl
s=f+r+cl
goto O
P:dg=int32(*_u8(a,uint32(aM)))
dh=int32(*_u8(a,uint32(t)))
cn=t+base.B2i32(dg==dh)
goto Q
R:ai=f+h
co=l2-3
if uint32(co)<=uint32(ai){goto ap
}
cp= *_i32(a,uint32(ad))
cq= *_i32(a,uint32(ai))
if cp!=cq{goto aq
}
cr=4
cs=f+h
u=0
ar:ct=cs+cr+u
if uint32(co)<=uint32(ct){goto as
}
cu=u+4
cv= *_i32(a,uint32(u+(ad+cr)))
cw= *_i32(a,uint32(ct))
if cv==cw{u=cu
goto ar
}
aO=int32(uint32(base.I32_ctz(cv^cw))>>3)+cu
n:cA=aO+h
goto S
aq:aO=int32(uint32(base.I32_ctz(cp^cq))>>3)
goto n
c:if uint32(w)<uint32(l2){goto at
}
cz=w
au:aO=cz-ai
goto n
o:if uint32(l2-1)<=uint32(v){aN=L
w=v
goto c
}
di=int32(*_u16(a,uint32(L)))
dj=int32(*_u16(a,uint32(v)))
if di!=dj{aN=L
w=v
goto c
}
cy=2
aN=L+cy
w=v+cy
goto c
ap:L=ad
v=ai
goto o
as:cx=4
L=ad+u+cx
v=cs+u+cx
goto o
at:dk=int32(*_u8(a,uint32(aN)))
dl=int32(*_u8(a,uint32(w)))
cz=w+base.B2i32(dk==dl)
goto au
}
func Fn14880(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var cH,i,c,b,cI,an,cJ,j,cK,aP,ao,cL,cM,aQ,aR,aS int32
var ap,O,P,cN,Q,x,R,aT,aU,aV,aW,aq,aX,cO,aY,aZ int32
var ar,a0,a1,cP,cQ,as,at,k,a2,a3,a4,a5,a6,a7,au,cR int32
var S,a8,a9,ba,T,av,aw,cS,cT,y,bb,bc,bd,ax,be,cU int32
var bf,bg,ay,bh,bi,bj,cV,z,bk,bl,bm,cW,bn,g,U,bo int32
var A,V,cX,bp,d,W,bq,br,cY,bs,bt,cZ,bu,c0,bv,bw int32
var bx,by,bz,bA,bB,bC,B,X,bD,bE,bF,Y,C,D,E,F int32
var bG,bH,bI,az,bJ,bK,aA,bL,aB,l,aC,aD,bM,c1,c2,bN int32
var bO,Z,bP,aE,bQ,bR,bS,n,G,c3,c4,bT,o,aF,c5,c6 int32
var bU,p,aa,bV,q,H,ab,c7,bW,e,ac,bX,bY,c8,bZ,b0 int32
var c9,b1,da,b2,b3,ad,aG,b4,db,b5,b6,aH,b7,I,aI,b8 int32
var b9,ca,ae,aJ,af,f,dc,aK,cb,ag,cc,aL,dd,J,cd,ah int32
var ce,cf,cg,r,ch,ci,cj,ck,cl,K,s,de,df,cm,aM,t int32
var dg,dh,cn,h,ai,co,cp,cq,cr,cs,u,ct,cu,cv,cw,cx int32
var L,v,di,dj,cy,aN,w,dk,dl,cz,aO,cA,aj,ak,cB,N int32
var cC int32
var dm,cD,cE,dn,do,dp,dq,dr,ds,dt,du,dv,dw,dx,al,cF int64
var am,cG int64
cH=m.G0
i=cH-256
m.G0=i
c= *_i32(a,uint32(l0)+4)
b=l1-c
cI= *_i32(a,uint32(l0)+184)
an= *_i32(a,uint32(l0)+16)
cJ= *_i32(a,uint32(l0)+24)
dm= *_i64(a,uint32(l1))
cD=dm* -3523014627193847808
j= *_i32(a,uint32(l0)+180)
cK= *_i32(a,uint32(j)+36)
aP=base.I32_wrap_i64(int64(uint64(cD)>>(uint(base.I64_extend_i32_u(56-cK))%64)))
ao=4
cL= *_i32(a,uint32(j)+40)
cM= *_i32(a,uint32(j)+92)
aQ= *_i32(a,uint32(l0)+12)
aR= *_i32(a,uint32(l0)+196)
if uint32(ao)<=uint32(aR){goto p
}
aS=aR
q:cE= *_i64(a,uint32(l0)+80)
ap= *_i32(a,uint32(l0)+36)
O= *_i32(a,uint32(l0)+40)
P= *_i32(a,uint32(l0)+92)
cN= *_i32(a,uint32(l0)+220)
if cN==0{goto r
}
*_i32(a,uint32(l0)+28)=b
z=base.I32_wrap_i64(int64(uint64(cD^cE)>>(uint(base.I64_extend_i32_u(56-ap))%64)))
s:bk=268435440
bl=int32(uint32(aP)>>(uint(ao)%32))&bk
bm=int32(1)<<(uint(aS)%32)
cW= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=cW+z
bn=int32(uint32(z)>>4)&bk
g=O+bn
U=int32(*_u8(a,uint32(g)))
bo=P+bn<<2
A=16843009
V=z&255*A
cX= *_i32(a,uint32(g)+12)
bp=V^cX
d= -2139062144
W=2113665
bq=24
br=240
cY= *_i32(a,uint32(g)+8)
bs=cY^V
bt=28
cZ= *_i32(a,uint32(g)+4)
bu=cZ^V
c0= *_i32(a,uint32(g))
bv=c0^V
bw=(int32(uint32((bp|d-A|bp)&d*W)>>(uint(bq)%32))&br|int32(uint32((bs|d-A|bs)&d*W)>>(uint(bt)%32)))<<8|int32(uint32((bu|d-A|bu)&d*W)>>(uint(bq)%32))&br|int32(uint32((bv|d-A|bv)&d*W)>>(uint(bt)%32))
if bw==65535{goto t
}
bx=int32(1)<<(uint(cI)%32)
if uint32(bx)<uint32(b-an){goto u
}
by=an
v:if cJ!=0{goto w
}
bz=by
x:bA=0
bB=bw^ -1
bC=15
B=bA
al=base.I64_extend_i32_u(int32(int64(int32(uint32(bB&65535)>>(uint(U&bC)%32)))|int64(bB<<(uint((bA-U)&bC)%32))))&65535
X=bm
y:bD=(base.I32_wrap_i64(base.I64_ctz(al))+U)&15
if bD!=0{goto z
}
Y=B
C=X
A:cF=(al-1)&al
if cF==0{D=Y
E=C
goto b
}
if C!=0{B=Y
al=cF
X=C
goto y
}
D=Y
E=C
b:F=bl+cL
bG=15
bH=(U-1)&bG
if bH!=0{goto B
}
bI=bG
C:az=bI+bH
*_u8(a,uint32(g))=uint8(az)
*_u8(a,uint32(az+g))=uint8(z)
bJ= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bJ+1
*_i32(a,uint32(bo+az<<2))=bJ
if D==0{goto D
}
bK=4
aA=3
bL=l2-aA
aB=0
l=aA
E:aC= *_i32(a,uint32(i+aB<<2))
aD=c+aC
bM=3
c1= *_i32(a,uint32(aD+l-bM))
c2= *_i32(a,uint32(l1+l-bM))
if c1!=c2{aa=l
goto d
}
if uint32(bL)<=uint32(l1){goto F
}
bN= *_i32(a,uint32(aD))
bO= *_i32(a,uint32(l1))
if bN==bO{goto G
}
p=int32(uint32(base.I32_ctz(bO^bN))>>3)
e:if uint32(p)<=uint32(l){aa=l
goto d
}
*_i32(a,uint32(l3))=b+aA-aC
if l1+p==l2{q=p
goto f
}
aa=p
d:bV=aB+1
if bV!=D{aB=bV
l=aa
goto E
}
q=aa
f:H=16843009
ab=aP&255*H
c7= *_i32(a,uint32(F)+12)
bW=ab^c7
e= -2139062144
ac=2113665
bX=24
bY=240
c8= *_i32(a,uint32(F)+8)
bZ=c8^ab
b0=28
c9= *_i32(a,uint32(F)+4)
b1=c9^ab
da= *_i32(a,uint32(F))
b2=da^ab
b3=(int32(uint32((bW|e-H|bW)&e*ac)>>(uint(bX)%32))&bY|int32(uint32((bZ|e-H|bZ)&e*ac)>>(uint(b0)%32)))<<8|int32(uint32((b1|e-H|b1)&e*ac)>>(uint(bX)%32))&bY|int32(uint32((b2|e-H|b2)&e*ac)>>(uint(b0)%32))
if b3==65535{N=q
goto a
}
if E==0{N=q
goto a
}
ad=c+aQ
aG= *_i32(a,uint32(j))
b4= *_i32(a,uint32(j)+4)
db= *_i32(a,uint32(j)+12)
b5=0
b6=b3^ -1
aH=int32(*_u8(a,uint32(F)))
b7=15
I=b5
am=base.I64_extend_i32_u(int32(int64(int32(uint32(b6&65535)>>(uint(aH&b7)%32)))|int64(b6<<(uint((b5-aH)&b7)%32))))&65535
aI=E
H:b8=(base.I32_wrap_i64(base.I64_ctz(am))+aH)&15
if b8!=0{goto I
}
ae=I
aJ=aI
J:cG=(am-1)&am
if cG==0{af=ae
goto g
}
if aJ!=0{I=ae
am=cG
aI=aJ
goto H
}
af=ae
g:if af==0{N=q
goto a
}
f=l1+4
dc= *_i32(a,uint32(l1))
aK=i
cb=af
ag=q
K:cc= *_i32(a,uint32(aK))
aL=b4+cc
dd= *_i32(a,uint32(aL))
if dd!=dc{ak=ag
goto h
}
J=aL+4
cd=f+(aG-J)
if uint32(cd)<uint32(l2){goto L
}
ah=l2
M:ce=ah-3
if uint32(f)<uint32(ce){goto N
}
K=J
s=f
O:if uint32(ah-1)<=uint32(s){aM=K
t=s
goto i
}
de=int32(*_u16(a,uint32(K)))
df=int32(*_u16(a,uint32(s)))
if de!=df{aM=K
t=s
goto i
}
cm=2
aM=K+cm
t=s+cm
i:if uint32(t)<uint32(ah){goto P
}
cn=t
Q:h=cn-f
j:if aG==h+J{goto R
}
cA=h
S:aj=cA+4
if uint32(aj)<=uint32(ag){ak=ag
goto h
}
*_i32(a,uint32(l3))=aG+b+3-(cc+(b4+aQ))
if l1+aj==l2{N=aj
goto a
}
ak=aj
h:cB=cb-1
if cB!=0{aK=aK+4
cb=cB
ag=ak
goto K
}
N=ak
a:m.G0=i+256
return N
p:aS=ao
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
a2=8
a3=1
a4=l1+a3
a5=k+c
a6=a4-a5+a3
if uint32(a2)<=uint32(a6){goto W
}
a7=a6
X:if uint32(a5)<=uint32(a4){goto Y
}
au=0
Z:if uint32(k+au)<=uint32(k){T=k
av=as
aw=at
goto k
}
cR= *_i32(a,uint32(l0)+36)
dq= *_i64(a,uint32(l0)+80)
S=k
a8=au
aa:dr= *_i64(a,uint32(S+c))
ds=int64(uint64(dr*-3523014627193847808^dq)>>(uint(base.I64_extend_i32_u(56-cR))%64))
*_u32(a,uint32(Q+S&7<<2))=uint32(ds)
a9=1
ba=a8-a9
if ba!=0{S=S+a9
a8=ba
goto aa
}
T=k
av=as
aw=at
k:if uint32(T)<uint32(b){goto ab
}
ac: *_i32(a,uint32(l0)+28)=b
bj=Q+b&7<<2
cV= *_i32(a,uint32(bj))
dw= *_i64(a,uint32(b+c)+8)
dx=int64(uint64(dw*-3523014627193847808^cE)>>(uint(base.I64_extend_i32_u(56-ap))%64))
*_u32(a,uint32(bj))=uint32(dx)
z=cV
goto s
T:T=x
av=O
aw=P
goto k
U:R=0
ad:aT=x+R
aU=Q+aT&7<<2
aV= *_i32(a,uint32(aU))
dn= *_i64(a,uint32(l0)+80)
do= *_i64(a,uint32(R+(x+c+8)))
dp=int64(uint64(dn^do*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-ap))%64))
*_u32(a,uint32(aU))=uint32(dp)
aW=int32(uint32(aV)>>4)&268435440
aq=O+aW
aX=15
cO=int32(*_u8(a,uint32(aq)))
aY=(cO-1)&aX
if aY!=0{goto ae
}
aZ=aX
af:ar=aZ+aY
*_u8(a,uint32(aq))=uint8(ar)
*_u8(a,uint32(aq+ar))=uint8(aV)
a0=2
*_i32(a,uint32(P+aW<<(uint(a0)%32)+ar<<(uint(a0)%32)))=aT
a1=R+1
if a1!=96{R=a1
goto ad
}
cP= *_i32(a,uint32(l0)+92)
cQ= *_i32(a,uint32(l0)+40)
as=cQ
at=cP
goto V
ae:aZ=0
goto af
W:a7=a2
goto X
Y:au=a7
goto Z
ab:cS= *_i32(a,uint32(l0)+4)
cT= *_i32(a,uint32(l0)+36)
y=T
ag:bb=Q+y&7<<2
bc= *_i32(a,uint32(bb))
dt= *_i64(a,uint32(l0)+80)
du= *_i64(a,uint32(y+(cS+8)))
dv=int64(uint64(dt^du*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-cT))%64))
*_u32(a,uint32(bb))=uint32(dv)
bd=int32(uint32(bc)>>4)&268435440
ax=av+bd
be=15
cU=int32(*_u8(a,uint32(ax)))
bf=(cU-1)&be
if bf!=0{goto ah
}
bg=be
ai:ay=bg+bf
*_u8(a,uint32(ax))=uint8(ay)
*_u8(a,uint32(ay+ax))=uint8(bc)
bh=2
*_i32(a,uint32(aw+bd<<(uint(bh)%32)+ay<<(uint(bh)%32)))=y
bi=y+1
if uint32(bi)<uint32(b){y=bi
goto ag
}
goto ac
ah:bg=0
goto ai
t:D=0
E=bm
goto b
u:by=b-bx
goto v
w:bz=an
goto x
z:bE= *_i32(a,uint32(bo+bD<<2))
if uint32(bE)<uint32(bz){D=B
E=X
goto b
}
*_i32(a,uint32(i+B<<2))=bE
bF=1
Y=B+bF
C=X-bF
goto A
B:bI=0
goto C
D:q=3
goto f
l:if uint32(l2-1)<=uint32(n){o=n
aF=G
goto m
}
c3=int32(*_u16(a,uint32(G)))
c4=int32(*_u16(a,uint32(n)))
if c3!=c4{o=n
aF=G
goto m
}
bT=2
o=n+bT
aF=G+bT
m:if uint32(o)<uint32(l2){goto aj
}
bU=o
ak:p=bU-l1
goto e
F:n=l1
G=aD
goto l
G:Z=0
al:bP=Z+(aC+(c+bK))
aE=Z+(l1+bK)
if uint32(bL)<=uint32(aE){n=aE
G=bP
goto l
}
bQ=Z+4
bR= *_i32(a,uint32(bP))
bS= *_i32(a,uint32(aE))
if bR==bS{Z=bQ
goto al
}
p=int32(uint32(base.I32_ctz(bS^bR))>>3)+bQ
goto e
aj:c5=int32(*_u8(a,uint32(aF)))
c6=int32(*_u8(a,uint32(o)))
bU=o+base.B2i32(c5==c6)
goto ak
I:b9= *_i32(a,uint32(cM+bl<<2+b8<<2))
if uint32(b9)<uint32(db){af=I
goto g
}
*_i32(a,uint32(i+I<<2))=b9
ca=1
ae=I+ca
aJ=aI-ca
goto J
am:h=int32(uint32(base.I32_ctz(cf^cg))>>3)
goto j
L:ah=cd
goto M
N:cf= *_i32(a,uint32(J))
cg= *_i32(a,uint32(f))
if cf!=cg{goto am
}
cC=8
r=0
an:ch=r+(l1+cC)
if uint32(ce)<=uint32(ch){goto ao
}
ci=r+4
cj= *_i32(a,uint32(r+(aL+cC)))
ck= *_i32(a,uint32(ch))
if cj==ck{r=ci
goto an
}
h=int32(uint32(base.I32_ctz(ck^cj))>>3)+ci
goto j
ao:cl=4
K=J+r+cl
s=f+r+cl
goto O
P:dg=int32(*_u8(a,uint32(aM)))
dh=int32(*_u8(a,uint32(t)))
cn=t+base.B2i32(dg==dh)
goto Q
R:ai=f+h
co=l2-3
if uint32(co)<=uint32(ai){goto ap
}
cp= *_i32(a,uint32(ad))
cq= *_i32(a,uint32(ai))
if cp!=cq{goto aq
}
cr=4
cs=f+h
u=0
ar:ct=cs+cr+u
if uint32(co)<=uint32(ct){goto as
}
cu=u+4
cv= *_i32(a,uint32(u+(ad+cr)))
cw= *_i32(a,uint32(ct))
if cv==cw{u=cu
goto ar
}
aO=int32(uint32(base.I32_ctz(cv^cw))>>3)+cu
n:cA=aO+h
goto S
aq:aO=int32(uint32(base.I32_ctz(cp^cq))>>3)
goto n
c:if uint32(w)<uint32(l2){goto at
}
cz=w
au:aO=cz-ai
goto n
o:if uint32(l2-1)<=uint32(v){aN=L
w=v
goto c
}
di=int32(*_u16(a,uint32(L)))
dj=int32(*_u16(a,uint32(v)))
if di!=dj{aN=L
w=v
goto c
}
cy=2
aN=L+cy
w=v+cy
goto c
ap:L=ad
v=ai
goto o
as:cx=4
L=ad+u+cx
v=cs+u+cx
goto o
at:dk=int32(*_u8(a,uint32(aN)))
dl=int32(*_u8(a,uint32(w)))
cz=w+base.B2i32(dk==dl)
goto au
}
func Fn15221(m*base.Module,l0 int32){a:=m.M
var bs,g,u,v,bt,bu,bv,at,bw,bx,by,bz,bA,i,b,bB int32
var au,av,aw,ax,w,bC,ay,U,V,az,bD,aA,x,aB,W,X int32
var aC,bE,aD,y,aE,z,bF,aF,Y,aG,aH,aI,aJ,A,bG,bH int32
var B,C,bI,bJ,aK,bK,bL,bM,bN,aL,bO,aM,bP,bQ,bR,aN int32
var bS,D,aO,h,aP,E,Z,r,F,aQ,bT,bU,bV,bW,bX,aa int32
var bY,j,k,d,aR,bZ,c,b0,b1,b2,aS,G,aT,aU,b3,b4 int32
var b5,b6,b7,aV,ab,ac,aW,b8,aX,H,b9,ca,cb,l,o,cc int32
var aY,aZ,ad,ae,af,cd,a0,a1,ag,a2,a3,I,a4,a5,J,a6 int32
var ah,a7,a8,ai,a9,ba,bb,aj,n,ce,ak,cf,s,cg,K,ch int32
var ci,cj,ck,cl,f,cm,L,cn,co,cp,cq,cr,bc,al,bd,N int32
var cs,ct,O,be,cu,cv,cw,P,bf,cx,bg,cy,bh,cz,cA,bi int32
var bj,bk,am,cB,bl,cC,cD,cE,cF,an,cG,cH,cI,Q,bm,e int32
var q,cJ,ao,ap,aq,t,cK,cL,cM,cN,R,S,bn,p,bo,cO int32
var bp,cP,cQ,cR,T,cS,cT,cU,cV,bq,ar,br,as,cW,cX,cY int32
var cZ,c0 int32
_,_,_,_,_,_=by,bM,bW,b5,cJ,cX
bs=m.G0
g=bs-48
m.G0=g
u= *_i32(a,uint32(l0)+36)
v= *_i32(a,uint32(u)+16)
bt=int32(*_u8(a,uint32(v)))
if bt!=60{goto b
}
bu=int32(*_u8(a,uint32(v)+1))
if bu!=63{goto b
}
bv= *_i32(a,uint32(l0)+360)
at=2
*_i32(a,uint32(u)+16)=v+at
bw= *_i32(a,uint32(u)+32)
*_i32(a,uint32(u)+32)=bw+at
bx=int32(*_u8(a,uint32(v)+2))
if bx==0{goto B
}
C:bA=m.G0
i=bA-48
m.G0=i
b=Fn15199(m,l0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if b==0{goto c
}
au=int32(*_u8(a,uint32(b)))
if au|32!=120{goto h
}
av=int32(*_u8(a,uint32(b)+1))
if av|32!=109{goto h
}
aw=int32(*_u8(a,uint32(b)+2))
if aw|32!=108{goto h
}
ax=int32(*_u8(a,uint32(b)+3))
if au!=120{goto k
}
if av!=109{goto k
}
if aw!=108{goto k
}
if ax!=0{goto t
}
*_i32(a,uint32(i)+16)=9726341
w=0
Fn15275(m,l0,1,64,3,w,w,w,w,8635152,i+16)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
c:m.G0=i+48
if b!=0{goto D
}
Fn15278(m,l0,46,0)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
b:m.G0=g+48
return
B:by=Fn15280(m,l0)
a=m.M
bz=m.ExcPending
if bz==0{goto C
}
a:return
E:Fn15278(m,l0,64,0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto c
h:if b==0{goto u
}
aF=int32(*_u8(a,uint32(b)))
if aF==0{goto u
}
Y=b
aG=aF
F:if 58==aG{goto G
}
aH=Y+1
aI=int32(*_u8(a,uint32(aH)))
if aI!=0{Y=aH
aG=aI
goto F
}
u:aJ=0
H:if aJ==0{goto c
}
A=0
*_i32(a,uint32(l0)+356)=A
*_i64(a,uint32(i)+4)=0
*_i32(a,uint32(i))=b
Fn15275(m,l0,3,205,2,b,A,A,A,9826501,i)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto c
t:ay=8515740
if b==ay{goto I
}
if b==0{goto J
}
U=b
V=ay
K:az=int32(*_u8(a,uint32(U)))
bD=int32(*_u8(a,uint32(V)))
if az!=bD{goto L
}
aA=1
if az!=0{U=U+aA
V=V+aA
goto K
}
x=1
l:if x!=0{goto c
}
aB=8799308
if b==aB{goto M
}
if b==0{goto N
}
W=b
X=aB
O:aC=int32(*_u8(a,uint32(W)))
bE=int32(*_u8(a,uint32(X)))
if aC!=bE{goto P
}
aD=1
if aC!=0{W=W+aD
X=X+aD
goto O
}
y=1
m:if y!=0{goto c
}
*_i64(a,uint32(i)+32)=0
aE=1
z=0
Fn15275(m,l0,aE,64,aE,z,z,z,z,9827872,i+32)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto h
k:if ax==0{goto E
}
goto t
I:x=1
goto l
J:x=0
goto l
L:x=0
goto l
M:y=1
goto m
N:y=0
goto m
P:y=0
goto m
G:aJ=Y
goto H
D:B= *_i32(a,uint32(l0)+36)
C= *_i32(a,uint32(B)+16)
bI=int32(*_u8(a,uint32(C)))
if bI!=63{goto v
}
bJ=int32(*_u8(a,uint32(C)+1))
if bJ!=62{goto v
}
aK=2
*_i32(a,uint32(B)+16)=C+aK
bK= *_i32(a,uint32(B)+32)
*_i32(a,uint32(B)+32)=bK+aK
bL=int32(*_u8(a,uint32(C)+2))
if bL==0{goto Q
}
R:aL= *_i32(a,uint32(l0))
if aL==0{goto b
}
bO= *_i32(a,uint32(l0)+212)
if bO!=0{goto b
}
aM= *_i32(a,uint32(aL)+76)
if aM==0{goto b
}
bP= *_i32(a,uint32(l0)+4)
m.T0[aM].(func(*base.Module,int32,int32,int32))(m,bP,b,0)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto b
v:bR= *(*int32)(unsafe.Add(a,_consts[87]))
aN=m.T0[bR].(func(*base.Module,int32)int32)(m,100)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if aN!=0{goto S
}
Fn15273(m,l0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto b
Q:bM=Fn15280(m,l0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto R
S:if bv&524288!=0{goto T
}
D=10000000
U:aO=0
V:h= *_i32(a,uint32(l0)+36)
aP= *_i32(a,uint32(h)+16)
E=aP
Z=aP
r=aO
W:F=int32(*_u8(a,uint32(E)))
if F==32{goto n
}
if 2<=uint32((F-9)&255){goto X
}
if F!=10{goto n
}
aQ=1
*_i32(a,uint32(h)+32)=aQ
bT= *_i32(a,uint32(h)+28)
*_i32(a,uint32(h)+28)=bT+aQ
Y:bq=r+1
if bq<r{goto Z
}
ar=bq
aa:br=1
as=E+br
cW=int32(*_u8(a,uint32(as)))
if cW!=0{E=as
Z=Z+br
r=ar
goto W
}
*_i32(a,uint32(h)+16)=as
cX=Fn15280(m,l0)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
aO=ar
goto V
T:D=1000000000
goto U
n:cV= *_i32(a,uint32(h)+32)
*_i32(a,uint32(h)+32)=cV+1
goto Y
ab: *_i32(a,uint32(h)+16)=E
if 5<=r{goto ac
}
if r!=0{goto i
}
*_i32(a,uint32(g)+32)=b
aa=0
Fn15275(m,l0,1,65,3,b,aa,aa,aa,9765368,g+32)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
i:j=100
k=0
d=aN
ad:aR=Fn15284(m,l0,g+44)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if aR==2097152{goto ae
}
c=aR
af:if c<=255{goto ag
}
if uint32(c)<55296{goto e
}
if uint32(c-57344)<8190{goto e
}
if 1048576<=uint32(c-65536){goto o
}
e:if uint32(k+5)<uint32(j){goto ah
}
if 0<j{goto ai
}
am=1
aj:cB= *(*int32)(unsafe.Add(a,_consts[88]))
bl=m.T0[cB].(func(*base.Module,int32,int32)int32)(m,d,am)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if bl!=0{Q=bl
bm=am
goto w
}
Fn15273(m,l0)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[cE].(func(*base.Module,int32))(m,d)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto b
X:if F!=13{goto ab
}
goto n
ac:bU=int32(*_u8(a,uint32(h)+52))
if bU&64!=0{goto i
}
bV= *_i32(a,uint32(h)+20)
if 249<bV-Z{goto i
}
bW=Fn15280(m,l0)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto i
f:cT= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[cT].(func(*base.Module,int32))(m,d)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
goto b
ak:T=0
*_u8(a,uint32(k+d))=uint8(T)
*_i32(a,uint32(g)+16)=b
Fn15275(m,l0,1,47,3,b,T,T,T,9819070,g+16)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto f
o:goto ak
al:if c!=63{goto e
}
b0= *_i32(a,uint32(l0)+36)
b1= *_i32(a,uint32(b0)+16)
b2=int32(*_u8(a,uint32(b1)+1))
if b2!=62{goto e
}
aS=0
*_u8(a,uint32(k+d))=uint8(aS)
G= *_i32(a,uint32(l0)+36)
aT= *_i32(a,uint32(G)+16)
aU=2
*_i32(a,uint32(G)+16)=aT+aU
b3= *_i32(a,uint32(G)+32)
*_i32(a,uint32(G)+32)=b3+aU
b4=int32(*_u8(a,uint32(aT)+2))
if b4==aS{goto am
}
an:b7= *_i32(a,uint32(l0)+216)
if b7!=0{goto g
}
aV=8836793
if b==aV{goto ao
}
if b==0{goto ap
}
ab=b
ac=aV
aq:aW=int32(*_u8(a,uint32(ab)))
b8=int32(*_u8(a,uint32(ac)))
if aW!=b8{goto ar
}
aX=1
if aW!=0{ab=ab+aX
ac=ac+aX
goto aq
}
H=1
p:if H==0{goto g
}
b9= *(*int32)(unsafe.Add(a,_consts[89]))
ca=int32(*_u8(a,uint32(l0)+363))
if ca&4==0{goto g
}
if b9&-2!=2{goto g
}
cb=m.G0
l=cb-32
m.G0=l
o=d
as:cc=int32(*_u8(a,uint32(o)))
aY=cc-9
if 23<uint32(aY){goto x
}
if int32(1)<<(uint(aY)%32)&8388627==0{goto x
}
o=o+1
goto as
ae:c=65533
goto af
ag:if 31<c{goto al
}
if 13<uint32(c){goto o
}
if int32(1)<<(uint(c)%32)&9728!=0{goto e
}
goto o
am:b5=Fn15280(m,l0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto an
g:bg= *_i32(a,uint32(l0))
if bg==0{goto f
}
cy= *_i32(a,uint32(l0)+212)
if cy!=0{goto f
}
bh= *_i32(a,uint32(bg)+76)
if bh==0{goto f
}
cz= *_i32(a,uint32(l0)+4)
m.T0[bh].(func(*base.Module,int32,int32,int32))(m,cz,b,d)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
goto f
ao:H=1
goto p
ap:H=0
goto p
ar:H=0
goto p
at:aZ=8836803
if o==aZ{goto y
}
if o==0{goto au
}
ad=o
ae=aZ
af=6
av:cd=int32(*_u8(a,uint32(ad)))
a0=int32(*_u8(a,uint32(ae)))
a1=cd-a0
if a1!=0{a2=a1
goto aw
}
if af==0{goto y
}
ag=1
if a0!=0{ad=ad+ag
ae=ae+ag
af=af-ag
goto av
}
y:a2=0
aw:a3=a2
ax:if a3!=0{goto j
}
I=o+8
ay:a4=int32(*_u8(a,uint32(I-1)))
a5=a4-9
if 23<uint32(a5){goto z
}
if int32(1)<<(uint(a5)%32)&8388627==0{goto z
}
I=I+1
goto ay
x:goto at
d:m.G0=l+32
goto g
j:P=0
*_i32(a,uint32(l)+4)=P
*_i32(a,uint32(l))=d
bf=1
Fn15275(m,l0,bf,93,bf,d,P,P,P,9740201,l)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto d
au:a3= -1
goto ax
az:if a4!=61{goto d
}
J=I
aA:a6=int32(*_u8(a,uint32(J)))
ah=a6-9
if 30<uint32(ah){goto j
}
if int32(1)<<(uint(ah)%32)&8388627!=0{goto aB
}
if int32(1)<<(uint(ah)%32)&1107296256==0{goto j
}
a7=J+1
a8= -1
ai=a7
aC:a9=1
ba=a8+a9
bb=ai+a9
aj=int32(*_u8(a,uint32(ai)))
if aj==0{goto aD
}
if a6!=aj{a8=ba
ai=bb
goto aC
}
aD:if aj==0{goto j
}
n=Fn15577(m,a7,ba)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
ak=bb
aE:cf=int32(*_u8(a,uint32(ak)))
switch cf{case 0:goto aF
default:case 9,10,13,32:goto aG
}
O=0
*_i32(a,uint32(l)+20)=O
*_i32(a,uint32(l)+16)=d
be=1
Fn15275(m,l0,be,93,be,d,O,O,O,9740201,l+16)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if n==0{goto d
}
cv= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[cv].(func(*base.Module,int32))(m,n)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto d
z:goto az
aB:J=J+1
goto aA
aF:if n==0{goto d
}
s= *_i32(a,uint32(l0)+284)
cg=m.G0
K=cg-16
m.G0=K
Fn15344(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if n==0{N=s
goto q
}
ci= *(*int32)(unsafe.Add(a,_consts[90]))
if ci!=0{goto aH
}
aI:ck= *(*int32)(unsafe.Add(a,_consts[91]))
cl= *(*int32)(unsafe.Add(a,_consts[87]))
f=m.T0[cl].(func(*base.Module,int32)int32)(m,44)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if f==0{goto aJ
}
*_i32(a,uint32(f)+16)=0
*_i64(a,uint32(f)+8)=4294967296
*_i64(a,uint32(f))=0
co=Fn15578(m,n)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
*_i32(a,uint32(f)+20)=co
cq=Fn15578(m,n)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
bc=0
*_i32(a,uint32(f)+40)=bc
*_i64(a,uint32(f)+32)=0
*_i32(a,uint32(f)+28)=ck
*_i32(a,uint32(f)+24)=cq
if s==bc{goto aK
}
al=s
aL:bd= *_i32(a,uint32(al))
if bd!=0{al=bd
goto aL
}
*_i32(a,uint32(al))=f
N=s
q:m.G0=K+16
*_i32(a,uint32(l0)+284)=N
cs= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[cs].(func(*base.Module,int32))(m,n)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto d
aG:ak=ak+1
goto aE
aH: *_i32(a,uint32(K))=n
Fn15618(m,9737149,K)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto aI
aJ:L=0
Fn15147(m,L,L,L,20,L)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
N=s
goto q
aK:N=f
goto q
w:if uint32(c)<=127{goto aM
}
e=Q+k
q=0
if e==q{R=q
goto r
}
if c<0{R=q
goto r
}
if 128<=uint32(c){goto aN
}
*_u8(a,uint32(e))=uint8(c)
R=1
r:S=R
s:bn=S+k
aO:p= *_i32(a,uint32(l0)+36)
bo= *_i32(a,uint32(p)+16)
cO=int32(*_u8(a,uint32(bo)))
if cO==10{goto aP
}
cQ= *_i32(a,uint32(p)+32)
*_i32(a,uint32(p)+32)=cQ+1
aQ:cR= *_i32(a,uint32(g)+44)
*_i32(a,uint32(p)+16)=bo+cR
j=bm
k=bn
d=Q
goto ad
ah:Q=d
bm=j
goto w
aR: *_i32(a,uint32(g))=b
an=0
Fn15275(m,l0,1,47,3,b,an,an,an,9003901,g)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[cH].(func(*base.Module,int32))(m,d)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto b
ai:if uint32(D)<=uint32(j){goto aR
}
bi=1
bj=int32(uint32(j+bi)>>(uint(bi)%32))
if D-bj<j{goto aS
}
bk=bj+j
aT:am=bk
goto aj
aS:bk=D
goto aT
aM: *_u8(a,uint32(Q+k))=uint8(c)
bn=k+1
goto aO
aN:cJ=base.B2i32(uint32(c)<2048)
if uint32(c)<2048{goto aU
}
if uint32(c)<65536{goto aV
}
if 1114111<uint32(c){R=q
goto r
}
ao=1
ap=240
aq=18
t=12
A:cK=ap|int32(uint32(c)>>(uint(aq)%32))
*_u8(a,uint32(e))=uint8(cK)
cL=int32(uint32(c)>>(uint(t)%32))&63|128
*_u8(a,uint32(e)+1)=uint8(cL)
if uint32(c)<2048{goto aW
}
cM=int32(uint32(c)>>(uint(t-6)%32))&63|128
*_u8(a,uint32(e)+2)=uint8(cM)
if ao==0{goto aX
}
cN=int32(uint32(c)>>(uint(t-12)%32))&63|128
*_u8(a,uint32(e)+3)=uint8(cN)
S=e+4-e
goto s
aU:ao=q
ap=192
aq=6
t=0
goto A
aV:ao=q
ap=224
aq=12
t=6
goto A
aW:S=e+2-e
goto s
aX:S=e+3-e
goto s
aP:bp=1
*_i32(a,uint32(p)+32)=bp
cP= *_i32(a,uint32(p)+28)
*_i32(a,uint32(p)+28)=cP+bp
goto aQ
Z:ar=2147483647
goto aa
}
func Fn15692(m*base.Module,l0 int32){a:=m.M
var aD,o,P,aE,aF,aG,g,aH,s,bG,aI,Q,bH,bI,R,bJ int32
var bK,S,aJ,aK,bL,bM,bN,t,T,aL,aM,aN,bO,f,aO,bP int32
var e,aP,aQ,aR,aS,aT,aU,bQ,U,k,V,aV,aW,aX,aY,bR int32
var W,c,aZ,a0,bS,bT,bU,bV,b,bW,a1,bX,h,a2,u,bY int32
var a3,X,bZ,b0,Y,b1,b2,Z,a4,a5,aa,b3,A,a6,v,ab int32
var a7,b4,a8,w,ac,ad,B,C,b5,b6,b7,b8,b9,ca,a9,cb int32
var cc,ae,cd,D,E,ce,af,ag,ah,ba,cf,bb,x,cg,bc,ch int32
var bd,ci,cj,ck,cl,ai,cm,be,aj,F,cn,co,cp,l,cq,cr int32
var cs,ct,bf,cu,ak,cv,cw,cx,cy,cz,cA,bg,al,am,bh,cB int32
var bi,G,cC,cD,cE,cF,d,cG,H,bj,cH,bk,cI,cJ,bl,cK int32
var bm,bn,I,cL,cM,cN,cO,cP,cQ,bo,cR,cS,an,cT,J,K int32
var cU,ao,ap,aq,bp,cV,bq,y,cW,br,cX,bs,cY,cZ,c0,c1 int32
var ar,c2,bt,as,L,c3,c4,c5,n,c6,c7,c8,c9,bu,da,at int32
var db,dc,dd,de,df,dg,dh,di,dj,bv,au,av,bw,dk,bx,N int32
var by,dl,dm,dn,do,bz,dp,dq,i,bA,z,dr,bB,aw,ds,dt int32
var ax,du,dv,ay,bC,az,bD,bE,bF,aA,aB,aC,p,q,j,dw int32
var dx,dy,dz,dA,dB,dC,dD,O,r,dE,dF,dG,dH int32
_=cI
aD= *_i32(a,uint32(l0))
o=aD
P=aD
D:aE=int32(*_u8(a,uint32(o)))
switch aE-9{case 0,1,4,23:goto E
default:case 37:goto F
case 55:goto G
}
t=o+1
T=P
aL=aE
H:aM=aL&255-9
if 23<uint32(aM){goto o
}
if int32(1)<<(uint(aM)%32)&8388627==0{goto o
}
*_i32(a,uint32(l0))=t
aN=1
bO=int32(*_u8(a,uint32(t)))
t=t+aN
T=T+aN
aL=bO
goto H
G:bL= *_i32(a,uint32(l0)+16)
bM=int32(*_u8(a,uint32(bL)+16))
if bM&2!=0{goto I
}
*_i32(a,uint32(l0))=o+1
Fn15691(m,l0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
return
F: *_i32(a,uint32(l0))=o+1
g= *_i32(a,uint32(l0)+16)
aH= *_i32(a,uint32(g)+20)
s= *_i32(a,uint32(g)+24)
if aH<s{goto J
}
if s<=0{goto K
}
if 178956970<uint32(s){goto p
}
aI=1
Q=int32(uint32(s+aI)>>(uint(aI)%32))+s
L:bH= *_i32(a,uint32(g)+28)
bI= *(*int32)(unsafe.Add(a,_consts[88]))
R=m.T0[bI].(func(*base.Module,int32,int32)int32)(m,bH,Q*12)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if R==0{goto p
}
*_i32(a,uint32(g)+24)=Q
*_i32(a,uint32(g)+28)=R
bK= *_i32(a,uint32(g)+20)
S=bK
aJ=R
M: *_i32(a,uint32(g)+20)=S+1
aK=aJ+S*12
*_i32(a,uint32(aK)+8)=0
*_i64(a,uint32(aK))=2
return
E:aF=1
aG=o+aF
*_i32(a,uint32(l0))=aG
o=aG
P=P+aF
goto D
p: *_i32(a,uint32(l0)+8)= -1
return
J:bG= *_i32(a,uint32(g)+28)
S=aH
aJ=bG
goto M
K:Q=10
goto L
a:return
I: *_i32(a,uint32(l0)+8)=1
return
N:f=t-1
aO=50000
bP=m.G0
e=bP-16
m.G0=e
aP=58
aQ=int32(*_i8(a,uint32(f)))
if aQ<0{goto O
}
aS=aQ&255
if aP==aS{c=f
goto c
}
*_i32(a,uint32(e)+12)=1
aT=aS
P:aU=0
bQ=Fn15206(m,aT,aU)
a=m.M
if bQ==0{c=f
goto c
}
U= *_i32(a,uint32(e)+12)
if uint32(aO)<uint32(U){goto q
}
k=f+U
V=aO-U
Q:aV=int32(*_i8(a,uint32(k)))
if 0<=aV{goto R
}
*_i32(a,uint32(e)+12)=4
aX=Fn15595(m,k,e+12)
a=m.M
if aX<0{c=k
goto c
}
aY=aX
S:bR=Fn15205(m,aY,aU)
a=m.M
if bR==0{c=k
goto c
}
W= *_i32(a,uint32(e)+12)
if uint32(V)<uint32(W){goto q
}
k=k+W
V=V-W
goto Q
o:goto N
b:return
T: *_i32(a,uint32(l0))=c
aa=0
b3= *_i32(a,uint32(l0)+8)
if b3<aa{goto b
}
A=int32(*_u8(a,uint32(c)))
a6=A-9
if 23<uint32(a6){w=c
ac=A
ad=aa
goto j
}
if int32(1)<<(uint(a6)%32)&8388627==0{w=c
ac=A
ad=aa
goto j
}
v=c+1
ab=A
U:a7=ab&255-9
if 23<uint32(a7){goto r
}
if int32(1)<<(uint(a7)%32)&8388627==0{goto r
}
*_i32(a,uint32(l0))=v
b4=int32(*_u8(a,uint32(v)))
v=v+1
ab=b4
goto U
s:bW= *_i32(a,uint32(l0)+8)
if bW<0{goto b
}
a1= *_i32(a,uint32(l0))
bX=int32(*_u8(a,uint32(a1)))
if bX==42{goto V
}
*_i32(a,uint32(l0)+8)=1
return
W:if c==0{goto s
}
if c==f{goto s
}
aZ=c-T
a0= *_i32(a,uint32(l0)+12)
if a0!=0{goto X
}
bU=Fn15577(m,f,aZ)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
b=bU
Y:if b!=0{goto T
}
*_i32(a,uint32(l0))=c
*_i32(a,uint32(l0)+8)= -1
return
c:m.G0=e+16
goto W
O: *_i32(a,uint32(e)+12)=4
aR=Fn15595(m,f,e+12)
a=m.M
if 0<=aR{aT=aR
goto P
}
c=f
goto c
q:c=0
goto c
R:aW=aV&255
if aP==aW{c=k
goto c
}
*_i32(a,uint32(e)+12)=1
aY=aW
goto S
X:bS=Fn15102(m,a0,f,aZ)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
b=bS
goto Y
V: *_i32(a,uint32(l0))=a1+1
h= *_i32(a,uint32(l0)+16)
a2= *_i32(a,uint32(h)+20)
u= *_i32(a,uint32(h)+24)
if a2<u{goto Z
}
if u<=0{goto aa
}
if 178956970<uint32(u){goto t
}
a3=1
X=int32(uint32(u+a3)>>(uint(a3)%32))+u
ab:bZ= *_i32(a,uint32(h)+28)
b0= *(*int32)(unsafe.Add(a,_consts[88]))
Y=m.T0[b0].(func(*base.Module,int32,int32)int32)(m,bZ,X*12)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if Y==0{goto t
}
*_i32(a,uint32(h)+24)=X
*_i32(a,uint32(h)+28)=Y
b2= *_i32(a,uint32(h)+20)
Z=b2
a4=Y
ac: *_i32(a,uint32(h)+20)=Z+1
a5=a4+Z*12
*_i32(a,uint32(a5)+8)=0
*_i64(a,uint32(a5))=8
return
t: *_i32(a,uint32(l0)+8)= -1
return
Z:bY= *_i32(a,uint32(h)+28)
Z=a2
a4=bY
goto ac
aa:X=10
goto ab
j:switch ac&255-42{case 0:goto ad
default:case 16:goto ae
}
i= *_i32(a,uint32(l0)+16)
bA= *_i32(a,uint32(i)+20)
z= *_i32(a,uint32(i)+24)
if bA<z{goto af
}
if z<=0{goto ag
}
if 178956970<uint32(z){goto u
}
bB=1
aw=int32(uint32(z+bB)>>(uint(bB)%32))+z
ah:ds= *_i32(a,uint32(i)+28)
dt= *(*int32)(unsafe.Add(a,_consts[88]))
ax=m.T0[dt].(func(*base.Module,int32,int32)int32)(m,ds,aw*12)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if ax==0{goto u
}
*_i32(a,uint32(i)+24)=aw
*_i32(a,uint32(i)+28)=ax
dv= *_i32(a,uint32(i)+20)
ay=dv
bC=ax
ai: *_i32(a,uint32(i)+20)=ay+1
az=bC+ay*12
*_i32(a,uint32(az)+8)=0
*_i32(a,uint32(az)+4)=b
*_i32(a,uint32(az))=2
return
aj:a8=1
w=v-a8
ac=ab
ad=a8
goto j
r:goto aj
d:dE= *_i32(a,uint32(l0)+16)
dF= *_i32(a,uint32(dE)+4)
if dF!=0{goto b
}
dG= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[dG].(func(*base.Module,int32))(m,r)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
goto b
k:if O==0{goto b
}
r=O
goto d
e:if p==0{goto v
}
dw= *_i32(a,uint32(l0)+16)
dx= *_i32(a,uint32(dw)+4)
if dx!=0{goto v
}
dy= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[dy].(func(*base.Module,int32))(m,p)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
v:if q==0{O=j
goto k
}
dA= *_i32(a,uint32(l0)+16)
dB= *_i32(a,uint32(dA)+4)
if dB!=0{O=j
goto k
}
dC= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[dC].(func(*base.Module,int32))(m,q)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if j!=0{r=j
goto d
}
goto b
l: *_i32(a,uint32(l0)+8)=1
p=aA
q=aB
j=aC
goto e
w:bF=0
aA=bE
aB=bF
aC=bF
goto l
x: *_i32(a,uint32(l0)+8)=1
r=bD
goto d
ad: *_i32(a,uint32(l0)+8)=1
if b!=0{r=b
goto d
}
goto b
ae: *_i32(a,uint32(l0))=w+1
B=int32(*_u8(a,uint32(w)+1))
if B!=58{goto ak
}
*_i32(a,uint32(l0))=w+2
bg=9013332
if b==bg{goto al
}
if b==0{goto am
}
al=b
am=bg
an:bh=int32(*_u8(a,uint32(al)))
cB=int32(*_u8(a,uint32(am)))
if bh!=cB{goto ao
}
bi=1
if bh!=0{al=al+bi
am=am+bi
goto an
}
G=1
m:if G!=0{goto ap
}
bv=8888280
if b==bv{goto aq
}
if b==0{goto ar
}
au=b
av=bv
as:bw=int32(*_u8(a,uint32(au)))
dk=int32(*_u8(a,uint32(av)))
if bw!=dk{goto at
}
bx=1
if bw!=0{au=au+bx
av=av+bx
goto as
}
N=1
n:if N==0{bD=b
goto x
}
by= *_i32(a,uint32(l0)+16)
dl= *_i32(a,uint32(by)+4)
if dl!=0{goto au
}
dm= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[dm].(func(*base.Module,int32))(m,b)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
do= *_i32(a,uint32(l0)+16)
bz=do
av:dp=int32(*_u8(a,uint32(bz)+16))
if dp&2!=0{goto aw
}
Fn15691(m,l0)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
return
ak:if ad|base.B2i32(B==32)==0{goto ax
}
ay: *_i32(a,uint32(l0)+8)=1
if b!=0{r=b
goto d
}
goto b
y:C=Fn15693(m,l0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6=int32(*_u8(a,uint32(b)))
if b6!=120{goto f
}
b7=int32(*_u8(a,uint32(b)+1))
if b7!=109{goto f
}
b8=int32(*_u8(a,uint32(b)+2))
if b8!=108{goto f
}
b9=int32(*_u8(a,uint32(b)+3))
if b9!=0{goto f
}
ca= *_i32(a,uint32(l0)+16)
a9= *_i32(a,uint32(ca)+4)
if a9==0{goto az
}
cb=Fn15102(m,a9,8994066,-1)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
l=cb
z:cq= *_i32(a,uint32(l0)+16)
cr= *_i32(a,uint32(cq)+4)
if cr==0{goto aA
}
aB:if C==0{goto aC
}
cy= *_i32(a,uint32(l0)+16)
cz=Fn15690(m,l0,cy,2,C,l)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if cz==0{goto b
}
p=l
q=C
j=0
goto e
ax:if 13<uint32(B){goto y
}
if int32(1)<<(uint(B)%32)&9728==0{goto y
}
goto ay
az:co=Fn15578(m,8994066)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
l=co
goto z
f:ae=0
cd= *_i32(a,uint32(l0)+28)
if ae<cd{goto aD
}
be=ae
aE:aj=be
F=0
A:cn= *_i32(a,uint32(l0)+28)
if aj<cn{l=F
goto z
}
aA=F
aB=C
aC=b
goto l
aD:D=0
E=ae
aF:ce= *_i32(a,uint32(l0)+24)
af= *_i32(a,uint32(ce+D+4))
if af==b{goto aG
}
if af==0{goto aH
}
if b==0{goto aI
}
ag=af
ah=b
aJ:ba=int32(*_u8(a,uint32(ag)))
cf=int32(*_u8(a,uint32(ah)))
if ba!=cf{goto aK
}
bb=1
if ba!=0{ag=ag+bb
ah=ah+bb
goto aJ
}
x=1
g:if x!=0{goto aL
}
ai=E+1
cm= *_i32(a,uint32(l0)+28)
if ai<cm{D=D+8
E=ai
goto aF
}
be=ai
goto aE
aG:x=1
goto g
aH:x=0
goto g
aI:x=0
goto g
aK:x=0
goto g
aL:cg= *_i32(a,uint32(l0)+24)
bc= *_i32(a,uint32(cg+D))
ch= *_i32(a,uint32(l0)+16)
bd= *_i32(a,uint32(ch)+4)
if bd!=0{goto aM
}
ck=Fn15578(m,bc)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
aj=E
F=ck
goto A
aM:ci=Fn15102(m,bd,bc,-1)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
aj=E
F=ci
goto A
aA:cs= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[cs].(func(*base.Module,int32))(m,b)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto aB
aC:bf= *_i32(a,uint32(l0))
cu=int32(*_u8(a,uint32(bf)))
if cu!=42{bE=l
goto w
}
*_i32(a,uint32(l0))=bf+1
ak=0
cv= *_i32(a,uint32(l0)+16)
cw=Fn15690(m,l0,cv,7,l,ak)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if cw==0{goto b
}
p=l
q=ak
j=ak
goto e
al:G=1
goto m
am:G=0
goto m
ao:G=0
goto m
ap:cC= *_i32(a,uint32(l0)+16)
cD= *_i32(a,uint32(cC)+4)
if cD==0{goto aN
}
aO:d=Fn15693(m,l0)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
H= *_i32(a,uint32(l0))
bj=int32(*_u8(a,uint32(H)))
if d==0{goto aP
}
if bj&255==58{goto aQ
}
dh= *_i32(a,uint32(l0)+16)
di=Fn15690(m,l0,dh,2,d,0)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if di!=0{r=d
goto d
}
goto b
aN:cE= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[cE].(func(*base.Module,int32))(m,b)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto aO
aP:if bj&255!=42{*_i32(a,uint32(l0)+8)=1
return
}
*_i32(a,uint32(l0))=H+1
cH= *_i32(a,uint32(l0)+16)
bk=0
cI=Fn15690(m,l0,cH,8,bk,bk)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
return
aQ:bl=1
*_i32(a,uint32(l0))=H+bl
cK=int32(*_u8(a,uint32(H)+1))
bm=cK-9
if bl<<(uint(bm)%32)&8388627!=0{goto aR
}
bn=0
aS:if bn!=0{bD=d
goto x
}
I=Fn15693(m,l0)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM=int32(*_u8(a,uint32(d)))
if cM!=120{goto h
}
cN=int32(*_u8(a,uint32(d)+1))
if cN!=109{goto h
}
cO=int32(*_u8(a,uint32(d)+2))
if cO!=108{goto h
}
cP=int32(*_u8(a,uint32(d)+3))
if cP!=0{goto h
}
cQ= *_i32(a,uint32(l0)+16)
bo= *_i32(a,uint32(cQ)+4)
if bo==0{goto aT
}
cR=Fn15102(m,bo,8994066,-1)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
n=cR
B:c6= *_i32(a,uint32(l0)+16)
c7= *_i32(a,uint32(c6)+4)
if c7==0{goto aU
}
aV:if I==0{goto aW
}
de= *_i32(a,uint32(l0)+16)
df=Fn15690(m,l0,de,2,I,n)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if df==0{goto b
}
p=n
q=I
j=0
goto e
aR:bn=base.B2i32(uint32(bm)<=23)
goto aS
aT:c4=Fn15578(m,8994066)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
n=c4
goto B
h:an=0
cT= *_i32(a,uint32(l0)+28)
if an<cT{goto aX
}
bt=an
aY:as=bt
L=0
C:c3= *_i32(a,uint32(l0)+28)
if c3<=as{aA=L
aB=I
aC=d
goto l
}
n=L
goto B
aX:J=0
K=an
aZ:cU= *_i32(a,uint32(l0)+24)
ao= *_i32(a,uint32(cU+J+4))
if ao==d{goto a0
}
if ao==0{goto a1
}
if d==0{goto a2
}
ap=ao
aq=d
a3:bp=int32(*_u8(a,uint32(ap)))
cV=int32(*_u8(a,uint32(aq)))
if bp!=cV{goto a4
}
bq=1
if bp!=0{ap=ap+bq
aq=aq+bq
goto a3
}
y=1
i:if y!=0{goto a5
}
ar=K+1
c2= *_i32(a,uint32(l0)+28)
if ar<c2{J=J+8
K=ar
goto aZ
}
bt=ar
goto aY
a0:y=1
goto i
a1:y=0
goto i
a2:y=0
goto i
a4:y=0
goto i
a5:cW= *_i32(a,uint32(l0)+24)
br= *_i32(a,uint32(cW+J))
cX= *_i32(a,uint32(l0)+16)
bs= *_i32(a,uint32(cX)+4)
if bs!=0{goto a6
}
c0=Fn15578(m,br)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
as=K
L=c0
goto C
a6:cY=Fn15102(m,bs,br,-1)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
as=K
L=cY
goto C
aU:c8= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[c8].(func(*base.Module,int32))(m,d)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto aV
aW:bu= *_i32(a,uint32(l0))
da=int32(*_u8(a,uint32(bu)))
if da!=42{bE=n
goto w
}
*_i32(a,uint32(l0))=bu+1
at=0
db= *_i32(a,uint32(l0)+16)
dc=Fn15690(m,l0,db,7,n,at)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if dc!=0{p=n
q=at
j=at
goto e
}
goto b
aq:N=1
goto n
ar:N=0
goto n
at:N=0
goto n
au:bz=by
goto av
aw: *_i32(a,uint32(l0)+8)=1
return
u: *_i32(a,uint32(l0)+8)= -1
O=b
goto k
af:dr= *_i32(a,uint32(i)+28)
ay=bA
bC=dr
goto ai
ag:aw=10
goto ah
}
func Fn16431(m*base.Module,l0 int32)int32{a:=m.M
var av,aw,ax,f,b,ay,q,r,az,aA,aB,aC,s,aD,aE,aF int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,t,aP,aQ,u,aR,aS,aT int32
var aU,v,aV,aW,n,aX,aY,aZ,a0,w,a1,a2,a3,a4,a5,x int32
var y,a6,z,a7,a8,A,B,C,D,E,a9,ba,F,G,H,I int32
var J,bb,bc,K,L,N,O,P,bd,be,bf,bg,o,bh,p,bi int32
var bj,bk,bl,bm,bn,bo,bp,Q,bq,R,br,bs,S,bt,T,bu int32
var bv,U,bw,g,bx,by,V,W,bz,i,X,bA,bB,Y,Z,bC int32
var bD,aa,bE,bF,bG,bH,bI,bJ,h,ab,ac,j,k,e,bK,bL int32
var ad,ae,bM,af,ag,bN,bO,ah,ai,bP,aj,bQ,ak,bR,bS,bT int32
var bU,al,bV,bW,am,bX,bY,bZ,an,b0,b1,b2,ao,b3,b4,b5 int32
var ap,b6,d,b7,b8,aq,b9,c,ar,as,at,ca,cb,cc,cd,ce int32
var cf,cg,ch,au,ci int32
var cj,ck,cl,cm,cn,co,cp,cq,cr,cs,l,ct,cu,cv,cw,cx int64
var cy,cz int64
_=aZ
av=m.G0
aw=m.G4
if av-aw<65536{goto i
}
ax=m.G0
m.G0=ax-32
f= *_i32(a,uint32(l0)+4)
b=Fn18827(m,4176,9133944,730)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if b==0{goto e
}
*_i32(a,uint32(b)+32)=b
q= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=q+1
if 0<q{goto j
}
k:Fn18829(m,b,9133944,738)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
d=0
c:Fn17928(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn17929(m,9133944,965,8481149)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
aq=0
Fn17930(m,20,524308,aq,aq)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if d==0{goto e
}
c=d
b:ar= *_i32(a,uint32(c)+16)
as=1
*_i32(a,uint32(c)+16)=ar-as
if as<ar{goto e
}
at= *_i32(a,uint32(c)+12)
if at!=0{goto l
}
f:Fn18789(m,0,c,c+24)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd= *_i32(a,uint32(c)+4)
Fn16427(m,cd)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf= *_i32(a,uint32(c)+20)
Fn19031(m,cf)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
Fn18829(m,c,9133944,1489)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
e:au=0
m:ci=m.G0
m.G0=ci+32
return au
i:base.Wasm_trap_unreachable()
for{}
a:return 0
n: *_i32(a,uint32(b)+12)=f
*_i32(a,uint32(b))=0
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b+2708))=b
cj= *_i64(a,uint32(l0)+192)
*_i64(a,uint32(b)+2008)=cj
aG= *_i32(a,uint32(l0)+592)
*_i32(a,uint32(b)+992)=aG
aH= *_i32(a,uint32(f))
aI= *_i32(a,uint32(l0)+4)
aJ= *_i32(a,uint32(aI))
if aH==aJ{goto o
}
p:aK= *_i32(a,uint32(l0)+200)
*_i32(a,uint32(b)+2016)=aK
aL= *_i32(a,uint32(l0)+212)
*_i32(a,uint32(b)+2028)=aL
cl= *_i64(a,uint32(l0)+612)
*_i64(a,uint32(b)+uint32(_consts[92]))=cl
aM= *_i32(a,uint32(l0)+648)
*_i32(a,uint32(b)+uint32(_consts[93]))=aM
aN= *_i32(a,uint32(l0)+660)
*_i32(a,uint32(b)+2620)=aN
aO= *_i32(a,uint32(l0)+16)
t=Fn19434(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(b)+1008)=t
if t!=0{goto q
}
Fn17928(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
Fn17929(m,9133944,959,8481149)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
ao=0
Fn17930(m,20,524303,ao,ao)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
c=b
goto b
j:r=Fn19029(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b)+20)=r
if r!=0{goto r
}
s=0
s:Fn19031(m,s)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(b)+20)=0
Fn16427(m,l0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto k
r: *_i32(a,uint32(b)+16)=1
aA=Fn18786(m,0,b,b+24)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{goto n
}
aC= *_i32(a,uint32(b)+20)
s=aC
goto s
o:ck= *_i64(a,uint32(l0)+204)
*_i64(a,uint32(b)+2020)=ck
goto p
t: *_i32(a,uint32(b)+2180)=0
c=b
goto b
u: *_i32(a,uint32(b)+2172)=0
c=b
goto b
v: *_i32(a,uint32(b)+2156)=0
c=b
goto b
w:Fn17928(m)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn17929(m,9133944,962,8481149)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
ap=0
Fn17930(m,20,524301,ap,ap)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
c=b
goto b
q:aQ= *_i32(a,uint32(l0)+216)
u=Fn16357(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(b)+1784)=u
if u==0{d=b
goto c
}
aS= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(b)+2744)=aS
cm= *_i64(a,uint32(l0)+228)
*_i64(a,uint32(b)+944)=cm
aT= *_i32(a,uint32(l0)+236)
*_i32(a,uint32(b)+1952)=aT
aU= *_i32(a,uint32(l0)+600)
*_i32(a,uint32(b)+2704)=aU
cn= *_i64(a,uint32(l0)+620)
*_i64(a,uint32(b)+2780)=cn
co= *_i64(a,uint32(l0)+628)
*_i64(a,uint32(b)+2788)=co
v= *_i32(a,uint32(l0)+240)
*_i32(a,uint32(b)+1860)=v
if 32<uint32(v){c=b
goto b
}
cp= *_i64(a,uint32(l0)+268)
*_i64(a,uint32(b)+1888)=cp
cq= *_i64(a,uint32(l0)+260)
*_i64(a,uint32(b)+1880)=cq
cr= *_i64(a,uint32(l0)+252)
*_i64(a,uint32(b)+1872)=cr
cs= *_i64(a,uint32(l0)+244)
*_i64(a,uint32(b)+1864)=cs
aV= *_i32(a,uint32(l0)+276)
*_i32(a,uint32(b)+1956)=aV
aW= *_i32(a,uint32(l0)+280)
*_i32(a,uint32(b)+1912)=aW
n=Fn19935(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(b)+956)=n
if n==0{goto w
}
aY= *_i32(a,uint32(l0)+284)
aZ=Fn19938(m,n,aY)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
w=0
*_i32(a,uint32(b)+2132)=w
l=0
*_i64(a,uint32(b)+2084)=l
*_i64(a,uint32(b)+2108)=l
*_i64(a,uint32(b)+2116)=l
*_i64(a,uint32(b)+2124)=l
a1= *_i32(a,uint32(l0)+288)
*_i32(a,uint32(b)+68)=a1
a2=int32(*_u8(a,uint32(l0)+384))
*_u8(a,uint32(b)+2252)=uint8(a2)
ct= *_i64(a,uint32(l0)+304)
*_i64(a,uint32(b)+2040)=ct
a3= *_i32(a,uint32(l0)+312)
*_i32(a,uint32(b)+2048)=a3
a4= *_i32(a,uint32(l0)+316)
*_i32(a,uint32(b)+2740)=a4
a5= *_i32(a,uint32(l0)+380)
*_i32(a,uint32(b)+2096)=a5
x= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=x+1
if x<=w{c=b
goto b
}
*_i32(a,uint32(b)+2596)=l0
y= *_i32(a,uint32(l0)+392)
if y!=0{goto x
}
y:A= *_i32(a,uint32(l0)+400)
if A!=0{goto z
}
A:F= *_i32(a,uint32(l0)+408)
if F!=0{goto B
}
C:K= *_i32(a,uint32(l0)+416)
if K!=0{goto D
}
E: *_i32(a,uint32(b)+2216)=0
bf= *_i32(a,uint32(l0)+428)
if bf!=0{goto F
}
G: *_i64(a,uint32(b)+1988)=0
*_i32(a,uint32(b)+2612)= -1
cu= *_i64(a,uint32(l0)+124)
*_i64(a,uint32(b)+4084)=cu
cv= *_i64(a,uint32(l0)+652)
*_i64(a,uint32(b)+uint32(_consts[94]))=cv
bj= *_i32(a,uint32(f)+28)
bk=m.T0[bj].(func(*base.Module,int32)int32)(m,b)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk==0{d=b
goto c
}
bm= *_i32(a,uint32(f)+40)
*_i32(a,uint32(b)+60)=base.B2i32(bm!=10544)
bn= *_i32(a,uint32(f)+24)
bo=m.T0[bn].(func(*base.Module,int32)int32)(m,b)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo==0{d=b
goto c
}
*_i32(a,uint32(b)+4092)=0
cw= *_i64(a,uint32(l0)+500)
*_i64(a,uint32(b)+1972)=cw
cx= *_i64(a,uint32(l0)+508)
*_i64(a,uint32(b)+1980)=cx
cy= *_i64(a,uint32(l0)+664)
*_i64(a,uint32(b)+uint32(_consts[95]))=cy
Q= *_i32(a,uint32(l0)+1016)
if Q!=0{goto H
}
I:S= *_i32(a,uint32(l0)+1024)
if S!=0{goto J
}
K:U= *_i32(a,uint32(l0)+296)
bw= *_i32(a,uint32(l0)+300)
g=0
if b==g{h=g
goto d
}
bx= *_i32(a,uint32(b))
if bx!=0{h=g
goto d
}
if U!=0{goto L
}
M: *_i32(a,uint32(b)+2584)=bw
*_i32(a,uint32(b)+2580)=U
h=1
d:ab=h
N:if ab==0{d=b
goto c
}
ac=0
j=b+2284
base.MemoryFill(m,j,ac,int32(288))
k= *_i32(a,uint32(l0)+484)
if k!=0{goto O
}
ai=ac
P:bP= *_i32(a,uint32(l0)+496)
*_i32(a,uint32(b)+2304)=bP
aj= *_i32(a,uint32(l0)+488)
if aj!=0{goto Q
}
al=ai
R: *_i32(a,uint32(b)+2412)= -1
bV=65535
*_u16(a,uint32(b)+2408)=uint16(bV)
if al!=0{goto S
}
T:bW=int32(*_u8(a,uint32(l0)+196))
if bW&32!=0{goto U
}
V:an=1
W:if an==0{d=b
goto c
}
b0= *_i32(a,uint32(l0)+992)
*_i32(a,uint32(b)+188)=b0+9
au=b
goto m
x:a6= *_i32(a,uint32(l0)+388)
z=Fn18843(m,y,a6,9133944,827)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(b)+2144)=z
if z!=0{a8= *_i32(a,uint32(l0)+388)
*_i32(a,uint32(b)+2140)=a8
goto y
}
*_i32(a,uint32(b)+2140)=0
c=b
goto b
z:B=1
C= *_i32(a,uint32(l0)+396)
if uint32(C)<=uint32(B){goto X
}
D=C
Y:E=Fn18843(m,A,D<<1,9133944,842)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(b)+2160)=E
if E==0{goto v
}
ba= *_i32(a,uint32(l0)+396)
*_i32(a,uint32(b)+2156)=ba
goto A
X:D=B
goto Y
B:G=1
H= *_i32(a,uint32(l0)+404)
if uint32(H)<=uint32(G){goto Z
}
I=H
aa:J=Fn18843(m,F,I<<1,9133944,857)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(b)+2176)=J
if J==0{goto u
}
bc= *_i32(a,uint32(l0)+404)
*_i32(a,uint32(b)+2172)=bc
goto C
Z:I=G
goto aa
D:L=1
N= *_i32(a,uint32(l0)+412)
if uint32(N)<=uint32(L){goto ab
}
O=N
ac:P=Fn18843(m,K,O<<2,9133944,872)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(b)+2184)=P
if P==0{goto t
}
be= *_i32(a,uint32(l0)+412)
*_i32(a,uint32(b)+2180)=be
goto E
ab:O=L
goto ac
F:bg= *_i32(a,uint32(l0)+432)
o=Fn18826(m,bg,9133944,885)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(b)+2208)=o
if o==0{goto ad
}
p= *_i32(a,uint32(l0)+432)
if p!=0{goto ae
}
af: *_i32(a,uint32(b)+2212)=p
goto G
ad: *_i32(a,uint32(b)+2212)=0
c=b
goto b
ae:bi= *_i32(a,uint32(l0)+428)
base.MemoryCopy(m,o,bi,p)
goto af
H:bq= *_i32(a,uint32(l0)+1020)
R=Fn18843(m,Q,bq,9133944,932)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[96]))=R
if R==0{d=b
goto c
}
bs= *_i32(a,uint32(l0)+1020)
*_i32(a,uint32(b)+uint32(_consts[97]))=bs
goto I
J:bt= *_i32(a,uint32(l0)+1028)
T=Fn18843(m,S,bt,9133944,939)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[98]))=T
if T==0{d=b
goto c
}
bv= *_i32(a,uint32(l0)+1028)
*_i32(a,uint32(b)+uint32(_consts[99]))=bv
goto K
L:by= *_i32(a,uint32(b)+4)
V= *_i32(a,uint32(by)+216)
W= *_i32(a,uint32(V)+72)
if W!=0{goto ag
}
ah:Z=0
ai:if Z!=0{goto aj
}
bF= *_i32(a,uint32(b))
if bF!=0{h=g
goto d
}
bG= *_i32(a,uint32(b)+12)
bH= *_i32(a,uint32(bG)+84)
bI=m.T0[bH].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,65,1,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI==0{h=g
goto d
}
goto M
ag:bz= *_i32(a,uint32(V)+68)
i=bz
X=W
ak:bA=int32(*_u16(a,uint32(i)))
if bA!=18{goto al
}
bB= *_i32(a,uint32(i+4))
if bB&-3==0{Z=1
goto ai
}
al:Y=X-1
if Y!=0{i=i+36
X=Y
goto ak
}
goto ah
aj:Fn17928(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn17929(m,9133944,6816,8811404)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
aa=0
Fn17930(m,20,206,aa,aa)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
ab=0
goto N
g:Fn16414(m,am)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
*_i32(a,uint32(b)+2284)=0
bY= *_i32(a,uint32(b)+2296)
Fn18829(m,bY,9127954,227)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i64(a,uint32(b)+2296)=0
an=0
goto W
O:e=Fn18827(m,12,9127954,135)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if e!=0{goto am
}
an:ah=0
*_i32(a,uint32(j))=ah
am=ah
goto g
h: *_i32(a,uint32(j))=e
ai=e
goto P
am:bL= *_i32(a,uint32(k)+4)
*_i32(a,uint32(e)+4)=bL
ad= *_i32(a,uint32(k)+8)
if ad!=0{goto ao
}
ap:af= *_i32(a,uint32(k))
if af==0{goto h
}
ag=Fn19433(m,af,10590,10588)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*_i32(a,uint32(e))=ag
if ag!=0{goto h
}
aq:Fn16414(m,e)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto an
ao:ae=Fn18840(m,ad,9127954,140)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(e)+8)=ae
if ae==0{goto aq
}
goto ap
Q:bQ= *_i32(a,uint32(l0)+492)
ak=Fn18843(m,aj,bQ,9127954,211)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(b)+2296)=ak
if ak!=0{bT= *_i32(a,uint32(l0)+492)
*_i32(a,uint32(b)+2300)=bT
bU= *_i32(a,uint32(b)+2284)
al=bU
goto R
}
bS= *_i32(a,uint32(j))
am=bS
goto g
S: *_i32(a,uint32(b)+2400)=1
goto T
U:cz= *_i64(a,uint32(b)+2008)
*_i64(a,uint32(b)+2008)=cz|137438953472
goto V
l:ca= *_i32(a,uint32(at)+20)
m.T0[ca].(func(*base.Module,int32))(m,c)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto f
goto f
}
func Fn17088(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,a1,a2,a3,d,q,z,a4,a5,a6,e,T,a7,a8,a9,ba int32
var U,bb,bc,V,bd,be,bf,W,bg,bh,X,bi,Y,bj,bk,Z int32
var bl,bm,A,bn,bo,aa,bp,bq,br,bs,bt,bu,bv,bw,bx,ab int32
var ac,ad,ae,r,B,af,ag,C,by,bz,l,bA,ah,bB,bC,bD int32
var bE,ai,bF,h,bG,bH,bI,bJ,s,bK,bL,bM,D,aj,bN,E int32
var bO,ak,bP,bQ,F,bR,al,am,an,bS,k,f,ao,ap,aq,ar int32
var as,G,at,au,av,aw,ax,t,ay,H,n,az,aA,o,bT,bU int32
var aB,aC,j,aD,I,bV,aE,aF,aG,J,K,bW,L,aH,aI,p int32
var u,v,w,bX,aJ,bY,bZ,aK,b0,aL,g,b1,aM,N,aN,aO int32
var i,aP,b2,aQ,O,P,aR,Q,aS,aT,x,y,aU,aV,b3,b4 int32
var aW,aX,R,b5,S,b6,b7,b8,b9,ca,aY,cb,cc,aZ,a0,cd int32
var ce,b int32
_,_,_=bt,bJ,b9
c=0
a1=m.G0
a2=m.G4
if a1-a2<65536{goto l
}
a3=m.G0
d=a3-16
m.G0=d
q= *_i32(a,uint32(l2)+16)
z=int32(*_u8(a,uint32(l2)))
if z==0{goto e
}
a4= *_i32(a,uint32(l0))
if a4!=0{goto e
}
b=c
a:m.G0=d+16
return b
l:base.Wasm_trap_unreachable()
for{}
e:if q!=0{goto m
}
e=c
n:switch z{case 0:goto o
case 1:ae=c
r=z
goto f
case 2:goto p
default:b=c
goto a
case 4:goto q
case 5:goto r
case 6:goto s
}
m:a5= *_i32(a,uint32(q)+4)
a6= *_i32(a,uint32(q+a5&8)+16)
e=a6
goto n
f:B=0
af=d+12
if l0==B{h=c
goto c
}
ag= *_i32(a,uint32(l0))
if ag==0{h=c
goto c
}
C= *_i32(a,uint32(l2)+16)
if C==0{h=c
goto c
}
by=int32(*_u8(a,uint32(C)+4))
if by&2==0{h=c
goto c
}
bz= *_i32(a,uint32(C)+20)
l=ag+bz
bA= *_i32(a,uint32(l)+8)
if bA!=0{h=c
goto c
}
if l1!=0{goto t
}
u:ai=1
if af==0{h=ai
goto c
}
bF= *_i32(a,uint32(l)+4)
*_i32(a,uint32(af))=bF
h=ai
c:if h<0{b=B
goto a
}
if h!=0{goto v
}
*_i32(a,uint32(d)+12)=0
if e!=0{goto w
}
x:bJ=base.B2i32(l3== -1)
if l3== -1{goto y
}
s=l4
z:bK= *_i32(a,uint32(l2)+12)
if bK<=0{goto A
}
bM= *_i32(a,uint32(l2)+8)
D=bM
aj=c
B:bN= *_i32(a,uint32(l0))
E=Fn17135(m,bN,D,1)
a=m.M
bO=m.ExcPending
if bO!=0{goto b
}
if E==0{goto C
}
ak= -1
bP= *_i32(a,uint32(l0))
bQ= *_i32(a,uint32(E)+8)
F=Fn17090(m,bP+bQ,0,E,-1,s)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
if F== -1{b=ak
goto a
}
al= *_i32(a,uint32(d)+12)
if al^2147483647<F{b=ak
goto a
}
am=F+al
*_i32(a,uint32(d)+12)=am
an=aj+1
bS= *_i32(a,uint32(l2)+12)
if an<bS{D=D+20
aj=an
goto B
}
k=am
D:if l3== -1{goto E
}
f=l3
F:if k<0{goto G
}
ao=1
if 31<=f{goto H
}
G=ao
I:if r==2{goto J
}
at=G+1
if uint32(k)<128{t=at
goto g
}
au=at
av=k
K:aw=au+1
ax=int32(uint32(av)>>8)
if ax!=0{au=aw
av=ax
goto K
}
t=aw
g:if k^2147483647<=t{goto L
}
ay=k+t
M:H=ay
N:if l1==0{goto d
}
if H== -1{goto d
}
n= *_i32(a,uint32(d)+12)
if r!=0{goto O
}
az=0
P:aA=s&192|az
o= *_i32(a,uint32(l1))
if f<=30{goto Q
}
bU=aA|31
*_u8(a,uint32(o))=uint8(bU)
aB= -1
aC=f
R:j=aB+1
aD=int32(uint32(aC)>>7)
if aD!=0{aB=j
aC=aD
goto R
}
I=j+o
bV=f&127
*_u8(a,uint32(I+1))=uint8(bV)
if j==0{goto h
}
aE=j&3
if aE!=0{goto S
}
aH=f
aI=j
T:if uint32(j)<4{goto h
}
p=aH
u=aI-3
U:v=u+o
w=128
bX=int32(uint32(p)>>14)|w
*_u8(a,uint32(v+2))=uint8(bX)
aJ=3
bY=int32(uint32(p)>>7)|w
*_u8(a,uint32(v+aJ))=uint8(bY)
bZ=int32(uint32(p)>>21)|w
*_u8(a,uint32(v+1))=uint8(bZ)
aK=int32(uint32(p)>>28)
b0=aK|w
*_u8(a,uint32(v))=uint8(b0)
aL=4
if aL<u+aJ{p=aK
u=u-aL
goto U
}
h:g=I+2
V:if r==2{goto W
}
if 128<=n{goto X
}
*_u8(a,uint32(g))=uint8(n)
*_i32(a,uint32(l1))=g+1
i:b3= *_i32(a,uint32(l2)+12)
if 0<b3{goto Y
}
Z:if ae!=0{goto aa
}
j:if e==0{goto d
}
a0=0
cd=m.T0[e].(func(*base.Module,int32,int32,int32,int32)int32)(m,7,l0,l2,a0)
a=m.M
ce=m.ExcPending
if ce!=0{goto b
}
if cd==0{b=a0
goto a
}
d:b=H
goto a
s:ab=1
ac=int32(uint32(l4)>>11)&ab
if ac!=0{goto ab
}
ad=ab
ac:ae=ac
r=ad
goto f
q:bv= *_i32(a,uint32(q)+20)
bw=m.T0[bv].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
b=bw
goto a
p:W= -1
if l3!=W{goto ad
}
if e!=0{goto ae
}
af:Z=0
bl= *_i32(a,uint32(l0))
bm= *_i32(a,uint32(l2)+4)
A= *_i32(a,uint32(bl+bm))
if A<0{goto k
}
bn= *_i32(a,uint32(l2)+12)
if bn<=A{goto k
}
bo= *_i32(a,uint32(l2)+8)
aa=bo+A*20
bp= *_i32(a,uint32(l0))
bq= *_i32(a,uint32(aa)+8)
br=Fn17090(m,bp+bq,l1,aa,-1,l4)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
b=br
goto a
r:U= -1
if l3!=U{goto ag
}
be=Fn17091(m,l0,l1,l2,-1,l4)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
b=be
goto a
o:T= *_i32(a,uint32(l2)+8)
if T!=0{goto ah
}
a9=Fn17091(m,l0,l1,l2,l3,l4)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
b=a9
goto a
ah:a7=Fn17090(m,l0,l1,T,l3,l4)
a=m.M
a8=m.ExcPending
if a8==0{b=a7
goto a
}
b:return 0
ag:Fn17928(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
Fn17929(m,9133127,112,9091263)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
V=0
Fn17930(m,13,230,V,V)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
b=U
goto a
ad:Fn17928(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
Fn17929(m,9133127,123,9091263)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
X=0
Fn17930(m,13,230,X,X)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
b=W
goto a
ae:Y=0
bj=m.T0[e].(func(*base.Module,int32,int32,int32,int32)int32)(m,6,l0,l2,Y)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
if bj==0{b=Y
goto a
}
goto af
k:if e==0{b=Z
goto a
}
bt=m.T0[e].(func(*base.Module,int32,int32,int32,int32)int32)(m,7,l0,l2,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto b
}
b=Z
goto a
ab:ad=2
goto ac
t:ah= *_i32(a,uint32(l)+4)
if ah!=0{goto ai
}
aj:bD= *_i32(a,uint32(l1))
bE= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l1))=bD+bE
goto u
ai:bB= *_i32(a,uint32(l1))
bC= *_i32(a,uint32(l))
base.MemoryCopy(m,bB,bC,ah)
goto aj
v:bG= *_i32(a,uint32(d)+12)
b=bG
goto a
w:bH=m.T0[e].(func(*base.Module,int32,int32,int32,int32)int32)(m,6,l0,l2,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
if bH==0{b=B
goto a
}
goto x
y:s=l4& -193
goto z
A:bL= *_i32(a,uint32(d)+12)
k=bL
goto D
C:b=0
goto a
E:f=16
goto F
G:H= -1
goto N
H:ap=f
aq=ao
ak:ar=aq+1
as=int32(uint32(ap)>>7)
if as!=0{ap=as
aq=ar
goto ak
}
G=ar
goto I
J:t=G+3
goto g
L:ay= -1
goto M
O:az=32
goto P
Q:bT=aA|f&31
*_u8(a,uint32(o))=uint8(bT)
g=o+1
goto V
S:aF=0
aG=f
J=aF
al:K=int32(uint32(aG)>>7)
bW=K|128
*_u8(a,uint32(J+I))=uint8(bW)
L=J-1
if aF-aE!=L{aG=K
J=L
goto al
}
aH=K
aI=j+L
goto T
W:b1=128
*_u8(a,uint32(g))=uint8(b1)
*_i32(a,uint32(l1))=g+1
goto i
X:aM=0
N=1
aN=n
am:aO=1
i=aM+aO
aP=int32(uint32(aN)>>8)
if aP!=0{aM=i
N=N+aO
aN=aP
goto am
}
b2=i|128
*_u8(a,uint32(g))=uint8(b2)
if i&3!=0{goto an
}
aS=n
aT=i
ao:if 3<=uint32(i-1){goto ap
}
aq: *_i32(a,uint32(l1))=i+g+1
goto i
an:aQ=0
O=n
P=aQ
ar: *_u8(a,uint32(P+(i+g)))=uint8(O)
aR=int32(uint32(O)>>8)
Q=P-1
if aQ-N&3!=Q{O=aR
P=Q
goto ar
}
aS=aR
aT=i+Q
goto ao
ap:x=aS
y=aT-3
as:aU=8
*_i32(a,uint32(y+g))=int32(uint32((x^base.I32_rotr(x,int32(16)))&-16711936)>>(uint(aU)%32))^base.I32_rotr(x,aU)
aV=4
if aV<y+3{x=0
y=y-aV
goto as
}
goto aq
Y:b4= *_i32(a,uint32(l2)+8)
aW=0
aX=aW
R=b4
at:b5= *_i32(a,uint32(l0))
S=Fn17135(m,b5,R,1)
a=m.M
b6=m.ExcPending
if b6!=0{goto b
}
if S==0{b=aW
goto a
}
b7= *_i32(a,uint32(l0))
b8= *_i32(a,uint32(S)+8)
b9=Fn17090(m,b7+b8,l1,S,-1,s)
a=m.M
ca=m.ExcPending
if ca!=0{goto b
}
aY=aX+1
cb= *_i32(a,uint32(l2)+12)
if aY<cb{aX=aY
R=R+20
goto at
}
goto Z
aa:cc=0
aZ= *_i32(a,uint32(l1))
*_u16(a,uint32(aZ))=uint16(cc)
*_i32(a,uint32(l1))=aZ+2
goto j
goto j
}
func Fn17090(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ao,de,c,j,y,aW,df,aX,d,z,ap,i,v,b,dg,aY int32
var aq,A,N,dh,di,dj,O,ar,dk,dl,dm,P,dn,do,dp,dq int32
var aZ,dr,a0,a1,ds,a2,g,a3,a4,as,a5,k,a6,a7,a8,a9 int32
var ba,at,bb,bc,bd,be,bf,Q,bg,f,bh,bi,bj,bk,bl,au int32
var bm,bn,bo,bp,bq,R,br,B,bs,bt,C,dt,du,bu,bv,s int32
var bw,av,dv,bx,by,bz,aw,ax,dw,ay,bA,bB,D,S,T,U int32
var dx,bC,dy,dz,bD,dA,bE,l,dB,bF,az,bG,bH,p,bI,dC int32
var bJ,aA,aB,bK,aC,bL,bM,V,W,bN,bO,bP,bQ,bR,bS,E int32
var dD,dE,bT,bU,t,bV,aD,dF,bW,bX,bY,aE,aF,dG,aG,bZ int32
var b0,F,X,Y,Z,dH,b1,dI,dJ,b2,dK,b3,n,dL,b4,aH int32
var b5,b6,q,b7,dM,b8,aI,aJ,b9,aK,ca,cb,aa,ab,cc,cd int32
var dN,ce,dO,cf,dP,cg,dQ,ch,w,dR,G,dS,dT,ci,H,ac int32
var dU,dV,dW,ad,dX,dY,cj,dZ,ck,d0,cl,I,J,ae,d1,d2 int32
var d3,af,d4,d5,d6,d7,cm,d8,cn,d9,co,ea,eb,ec,cp,ag int32
var cq,cr,cs,ed,ee,ef,eg,ct,eh,cu,ei,ej,cv,aL,aM,ek int32
var el,em,cw,en,cx,ah,eo,ep,eq,cy,er,cz,es,cA,et,cB int32
var h,eu,ev,ew,ex,cC,ey,cD,cE,cF,cG,cH,aN,cI,cJ,cK int32
var cL,cM,ai,cN,x,cO,cP,K,ez,eA,cQ,cR,u,cS,aO,eB int32
var cT,cU,cV,aP,aQ,eC,aR,cW,cX,L,aj,ak,al,eD,cY,eE int32
var eF,cZ,eG,c0,o,eH,c1,aS,c2,c3,r,c4,eI,c5,aT,aU int32
var c6,aV,c7,c8,am,an,c9,da,eJ,eK,eL,eM,eN,eO,db,dc int32
var eP,eQ,eR,eS,dd,eT,e int32
_,_,_=dX,el,eM
ao=0
de=m.G0
c=de-16
m.G0=c
j= *_i32(a,uint32(l2))
if j&4096!=0{goto t
}
y=l0
u:if j&24!=0{goto v
}
if l3!= -1{goto w
}
aX=0
x:d=l3
z=aX
y:ap=l4&j&2048
if ap!=0{goto z
}
i=1
A:v=l4& -193
if j&6!=0{goto B
}
es= *_i32(a,uint32(l2)+16)
cA=m.T0[es].(func(*base.Module)int32)(m)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if j&16!=0{goto C
}
dc=Fn17088(m,y,l1,cA,d,v|z)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
if dc!=0{e=dc
goto b
}
eQ=int32(*_u8(a,uint32(l2)))
if eQ&1!=0{e=0
goto b
}
Fn17928(m)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
Fn17929(m,9133127,371,9091280)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
dd=0
Fn17930(m,13,222,dd,dd)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
D:e= -1
b:m.G0=c+16
return e
t: *_i32(a,uint32(c)+4)=l0
y=c+4
goto u
v:aW= -1
if l3!=aW{e=aW
goto b
}
df= *_i32(a,uint32(l2)+4)
d=df
z=j&192
goto y
w:aX=l4&192
goto x
z:i=2
goto A
B:b= *_i32(a,uint32(y))
if b==0{goto E
}
if b==0{goto F
}
dg= *_i32(a,uint32(b))
aY=dg
G:if 0<aY{goto H
}
g=ao
I:a3=j&2
if a3!=0{goto J
}
a4=16
K:as=j&16
a5=base.B2i32(as==0)&base.B2i32(d!= -1)
if a5!=0{goto L
}
k=a4
M:if g<0{goto N
}
a6=1
if 31<=k{goto O
}
at=a6
P:if i==2{goto Q
}
bb=at+1
if uint32(g)<128{Q=bb
goto h
}
bc=bb
bd=g
R:be=bc+1
bf=int32(uint32(bd)>>8)
if bf!=0{bc=be
bd=bf
goto R
}
Q=be
h:if g^2147483647<=Q{goto S
}
bg=g+Q
T:f=bg
U:if f== -1{e= -1
goto b
}
if as==0{goto V
}
if f<0{goto W
}
bh=1
if 31<=d{goto X
}
au=bh
Y:if i==2{goto Z
}
bm=au+1
if uint32(f)<128{R=bm
goto i
}
bn=bm
bo=f
aa:bp=bn+1
bq=int32(uint32(bo)>>8)
if bq!=0{bn=bp
bo=bq
goto aa
}
R=bp
i:if f^2147483647<=R{goto ab
}
br=f+R
ac:B=br
ad:if l1==0{e=B
goto b
}
if B== -1{e=B
goto b
}
if i!=0{goto ae
}
bs=0
af:bt=z&192|bs
C= *_i32(a,uint32(l1))
if d<=30{goto ag
}
du=bt|31
*_u8(a,uint32(C))=uint8(du)
bu= -1
bv=d
ah:s=bu+1
bw=int32(uint32(bv)>>7)
if bw!=0{bu=s
bv=bw
goto ah
}
av=s+C
dv=d&127
*_u8(a,uint32(av+1))=uint8(dv)
if s==0{goto j
}
bx=s&3
if bx!=0{goto ai
}
bA=d
bB=s
aj:if uint32(s)<4{goto j
}
D=bA
S=bB-3
ak:T=S+C
U=128
dx=int32(uint32(D)>>14)|U
*_u8(a,uint32(T+2))=uint8(dx)
bC=3
dy=int32(uint32(D)>>7)|U
*_u8(a,uint32(T+bC))=uint8(dy)
dz=int32(uint32(D)>>21)|U
*_u8(a,uint32(T+1))=uint8(dz)
bD=int32(uint32(D)>>28)
dA=bD|U
*_u8(a,uint32(T))=uint8(dA)
bE=4
if bE<S+bC{D=bD
S=S-bE
goto ak
}
j:l=av+2
al:if i==2{goto am
}
if 128<=f{goto an
}
*_u8(a,uint32(l))=uint8(f)
*_i32(a,uint32(l1))=l+1
k:bP=B
ao:if a5!=0{goto ap
}
bQ=0
aq:if i!=0{goto ar
}
bR=0
as:bS=bQ&192|bR
E= *_i32(a,uint32(l1))
if k<=30{goto at
}
dE=bS|31
*_u8(a,uint32(E))=uint8(dE)
bT= -1
bU=k
au:t=bT+1
bV=int32(uint32(bU)>>7)
if bV!=0{bT=t
bU=bV
goto au
}
aD=t+E
dF=k&127
*_u8(a,uint32(aD+1))=uint8(dF)
if t==0{goto l
}
bW=t&3
if bW!=0{goto av
}
bZ=k
b0=t
aw:if uint32(t)<4{goto l
}
F=bZ
X=b0-3
ax:Y=X+E
Z=128
dH=int32(uint32(F)>>14)|Z
*_u8(a,uint32(Y+2))=uint8(dH)
b1=3
dI=int32(uint32(F)>>7)|Z
*_u8(a,uint32(Y+b1))=uint8(dI)
dJ=int32(uint32(F)>>21)|Z
*_u8(a,uint32(Y+1))=uint8(dJ)
b2=int32(uint32(F)>>28)
dK=b2|Z
*_u8(a,uint32(Y))=uint8(dK)
b3=4
if b3<X+b1{F=b2
X=X-b3
goto ax
}
l:n=aD+2
ay:if i==2{goto az
}
if 128<=g{goto aA
}
*_u8(a,uint32(n))=uint8(g)
*_i32(a,uint32(l1))=n+1
m:dN= *_i32(a,uint32(l2)+16)
ce=m.T0[dN].(func(*base.Module)int32)(m)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
cf=0
*_i32(a,uint32(c)+8)=cf
if a3==cf{goto n
}
if b==0{goto aB
}
dP= *_i32(a,uint32(b))
cg=dP
aC:if cg<2{goto n
}
if b==0{goto aD
}
dQ= *_i32(a,uint32(b))
ch=dQ
aE:w=Fn18826(m,ch*12,9133127,414)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
if w==0{goto c
}
G=Fn18826(m,g,9133127,417)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if G!=0{goto aF
}
ah=0
d:Fn18829(m,w,9133127,456)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
Fn18829(m,ah,9133127,457)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
c:if ap==0{goto aG
}
eq=0
cy= *_i32(a,uint32(l1))
*_u16(a,uint32(cy))=uint16(eq)
*_i32(a,uint32(l1))=cy+2
if as!=0{er=0
cz= *_i32(a,uint32(l1))
*_u16(a,uint32(cz))=uint16(er)
*_i32(a,uint32(l1))=cz+2
}
aG:e=bP
goto b
E:e=0
goto b
F:aY= -1
goto G
H:aq=ao
A=ao
aH:N=0
if b==N{O=N
goto e
}
if A<0{O=N
goto e
}
dh= *_i32(a,uint32(b))
if dh<=A{O=N
goto e
}
di= *_i32(a,uint32(b)+4)
dj= *_i32(a,uint32(di+A<<2))
O=dj
e: *_i32(a,uint32(c))=O
ar= -1
dk= *_i32(a,uint32(l2)+16)
dl=m.T0[dk].(func(*base.Module)int32)(m)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
P=Fn17088(m,c,0,dl,-1,v)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if P== -1{e=ar
goto b
}
if P^2147483647<aq{e=ar
goto b
}
if P!=0{goto o
}
do=int32(*_u8(a,uint32(l2)))
if do&1!=0{goto o
}
Fn17928(m)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
Fn17929(m,9133127,309,9091280)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
aZ=0
Fn17930(m,13,222,aZ,aZ)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
e=ar
goto b
aI:g=a0
goto I
a:return 0
o:a0=P+aq
a1=A+1
if b==0{goto aJ
}
ds= *_i32(a,uint32(b))
a2=ds
aK:if a1<a2{aq=a0
A=a1
goto aH
}
goto aI
aJ:a2= -1
goto aK
J:a4=17
goto K
L:k=d
goto M
N:f= -1
goto U
O:a7=k
a8=a6
aL:a9=a8+1
ba=int32(uint32(a7)>>7)
if ba!=0{a7=ba
a8=a9
goto aL
}
at=a9
goto P
Q:Q=at+3
goto h
S:bg= -1
goto T
V:if l1!=0{bP=f
goto ao
}
e=f
goto b
W:B= -1
goto ad
X:bi=d
bj=bh
aM:bk=bj+1
bl=int32(uint32(bi)>>7)
if bl!=0{bi=bl
bj=bk
goto aM
}
au=bk
goto Y
Z:R=au+3
goto i
ab:br= -1
goto ac
ae:bs=32
goto af
ag:dt=bt|d&31
*_u8(a,uint32(C))=uint8(dt)
l=C+1
goto al
ai:by=0
bz=d
aw=by
aN:ax=int32(uint32(bz)>>7)
dw=ax|128
*_u8(a,uint32(aw+av))=uint8(dw)
ay=aw-1
if by-bx!=ay{bz=ax
aw=ay
goto aN
}
bA=ax
bB=s+ay
goto aj
am:dB=128
*_u8(a,uint32(l))=uint8(dB)
*_i32(a,uint32(l1))=l+1
goto k
an:bF=0
az=1
bG=f
aO:bH=1
p=bF+bH
bI=int32(uint32(bG)>>8)
if bI!=0{bF=p
az=az+bH
bG=bI
goto aO
}
dC=p|128
*_u8(a,uint32(l))=uint8(dC)
if p&3!=0{goto aP
}
bL=f
bM=p
aQ:if 3<=uint32(p-1){goto aR
}
aS: *_i32(a,uint32(l1))=p+l+1
goto k
aP:bJ=0
aA=f
aB=bJ
aT: *_u8(a,uint32(aB+(p+l)))=uint8(aA)
bK=int32(uint32(aA)>>8)
aC=aB-1
if bJ-az&3!=aC{aA=bK
aB=aC
goto aT
}
bL=bK
bM=p+aC
goto aQ
aR:V=bL
W=bM-3
aU:bN=8
*_i32(a,uint32(W+l))=int32(uint32((V^base.I32_rotr(V,int32(16)))&-16711936)>>(uint(bN)%32))^base.I32_rotr(V,bN)
bO=4
if bO<W+3{V=0
W=W-bO
goto aU
}
goto aS
ap:bQ=z
goto aq
ar:bR=32
goto as
at:dD=bS|k&31
*_u8(a,uint32(E))=uint8(dD)
n=E+1
goto ay
av:bX=0
bY=k
aE=bX
aV:aF=int32(uint32(bY)>>7)
dG=aF|128
*_u8(a,uint32(aE+aD))=uint8(dG)
aG=aE-1
if bX-bW!=aG{bY=aF
aE=aG
goto aV
}
bZ=aF
b0=t+aG
goto aw
az:dL=128
*_u8(a,uint32(n))=uint8(dL)
*_i32(a,uint32(l1))=n+1
goto m
aA:b4=0
aH=1
b5=g
aW:b6=1
q=b4+b6
b7=int32(uint32(b5)>>8)
if b7!=0{b4=q
aH=aH+b6
b5=b7
goto aW
}
dM=q|128
*_u8(a,uint32(n))=uint8(dM)
if q&3!=0{goto aX
}
ca=g
cb=q
aY:if 3<=uint32(q-1){goto aZ
}
a0: *_i32(a,uint32(l1))=q+n+1
goto m
aX:b8=0
aI=g
aJ=b8
a1: *_u8(a,uint32(aJ+(q+n)))=uint8(aI)
b9=int32(uint32(aI)>>8)
aK=aJ-1
if b8-aH&3!=aK{aI=b9
aJ=aK
goto a1
}
ca=b9
cb=q+aK
goto aY
aZ:aa=ca
ab=cb-3
a2:cc=8
*_i32(a,uint32(ab+n))=int32(uint32((aa^base.I32_rotr(aa,int32(16)))&-16711936)>>(uint(cc)%32))^base.I32_rotr(aa,cc)
cd=4
if cd<ab+3{aa=0
ab=ab-cd
goto a2
}
goto a0
aF: *_i32(a,uint32(c)+8)=G
if b==0{goto a3
}
d0= *_i32(a,uint32(b))
cl=d0
a4:if 0<cl{goto a5
}
a6:if b==0{goto a7
}
d9= *_i32(a,uint32(b))
co=d9
a8:Fn37972(m,w,co,12,10937)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
eb= *_i32(a,uint32(l1))
*_i32(a,uint32(c)+8)=eb
if b==0{goto a9
}
ec= *_i32(a,uint32(b))
cp=ec
ba:if 0<cp{goto bb
}
bc:ei= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l1))=ei
if j&4==0{ah=G
goto d
}
if b==0{goto bd
}
ej= *_i32(a,uint32(b))
cv=ej
be:if cv<=0{ah=G
goto d
}
aL=w+8
aM=0
bf:ek= *_i32(a,uint32(aL))
el=Fn19454(m,b,aM,ek)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
cw=aM+1
if b==0{goto bg
}
en= *_i32(a,uint32(b))
cx=en
bh:if cw<cx{aL=aL+12
aM=cw
goto bf
}
ah=G
goto d
n:if b==0{goto bi
}
dT= *_i32(a,uint32(b))
ci=dT
bj:if ci<=0{goto c
}
H=0
bk:ac=0
if b==ac{ad=ac
goto f
}
if H<0{ad=ac
goto f
}
dU= *_i32(a,uint32(b))
if dU<=H{ad=ac
goto f
}
dV= *_i32(a,uint32(b)+4)
dW= *_i32(a,uint32(dV+H<<2))
ad=dW
f: *_i32(a,uint32(c)+12)=ad
dX=Fn17088(m,c+12,l1,ce,-1,v)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
cj=H+1
if b==0{goto bl
}
dZ= *_i32(a,uint32(b))
ck=dZ
bm:if cj<ck{H=cj
goto bk
}
goto c
aB:cg= -1
goto aC
aD:ch= -1
goto aE
bi:ci= -1
goto bj
bl:ck= -1
goto bm
a3:cl= -1
goto a4
a5:I=w
J=0
bn:ae=0
if b==ae{af=ae
goto g
}
if J<0{af=ae
goto g
}
d1= *_i32(a,uint32(b))
if d1<=J{af=ae
goto g
}
d2= *_i32(a,uint32(b)+4)
d3= *_i32(a,uint32(d2+J<<2))
af=d3
g:d4= *_i32(a,uint32(c)+8)
*_i32(a,uint32(I))=d4
*_i32(a,uint32(c)+12)=af
d5=Fn17088(m,c+12,c+8,ce,-1,v)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
*_i32(a,uint32(I+4))=d5
d7= *_i32(a,uint32(c)+12)
*_i32(a,uint32(I+8))=d7
cm=J+1
if b==0{goto bo
}
d8= *_i32(a,uint32(b))
cn=d8
bp:if cm<cn{I=I+12
J=cm
goto bn
}
goto a6
bo:cn= -1
goto bp
a7:co= -1
goto a8
a9:cp= -1
goto ba
bb:ag=w
cq=0
bq:cr=ag+4
cs= *_i32(a,uint32(cr))
if cs!=0{goto br
}
bs:ef= *_i32(a,uint32(c)+8)
eg= *_i32(a,uint32(cr))
*_i32(a,uint32(c)+8)=ef+eg
ct=cq+1
if b==0{goto bt
}
eh= *_i32(a,uint32(b))
cu=eh
bu:if ct<cu{ag=ag+12
cq=ct
goto bq
}
goto bc
br:ed= *_i32(a,uint32(c)+8)
ee= *_i32(a,uint32(ag))
base.MemoryCopy(m,ed,ee,cs)
goto bs
bt:cu= -1
goto bu
bd:cv= -1
goto be
bg:cx= -1
goto bh
C:cB=0
h=Fn17088(m,y,cB,cA,-1,v)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if h==0{goto bv
}
if h<0{goto bw
}
cD=1
if 31<=d{goto bx
}
aN=cD
by:if i==2{goto bz
}
cI=aN+1
if uint32(h)<128{ai=cI
goto p
}
cJ=cI
cK=h
bA:cL=cJ+1
cM=int32(uint32(cK)>>8)
if cM!=0{cJ=cL
cK=cM
goto bA
}
ai=cL
p:if h^2147483647<=ai{goto bB
}
cN=h+ai
bC:x=cN
bD:if l1==0{e=x
goto b
}
if x== -1{e=x
goto b
}
if i!=0{goto bE
}
cO=0
bF:cP=z&192|cO
K= *_i32(a,uint32(l1))
if d<=30{goto bG
}
eA=cP|31
*_u8(a,uint32(K))=uint8(eA)
cQ= -1
cR=d
bH:u=cQ+1
cS=int32(uint32(cR)>>7)
if cS!=0{cQ=u
cR=cS
goto bH
}
aO=u+K
eB=d&127
*_u8(a,uint32(aO+1))=uint8(eB)
if u==0{goto q
}
cT=u&3
if cT!=0{goto bI
}
cW=d
cX=u
bJ:if uint32(u)<4{goto q
}
L=cW
aj=cX-3
bK:ak=aj+K
al=128
eD=int32(uint32(L)>>14)|al
*_u8(a,uint32(ak+2))=uint8(eD)
cY=3
eE=int32(uint32(L)>>7)|al
*_u8(a,uint32(ak+cY))=uint8(eE)
eF=int32(uint32(L)>>21)|al
*_u8(a,uint32(ak+1))=uint8(eF)
cZ=int32(uint32(L)>>28)
eG=cZ|al
*_u8(a,uint32(ak))=uint8(eG)
c0=4
if c0<aj+cY{L=cZ
aj=aj-c0
goto bK
}
q:o=aO+2
bL:if i==2{goto bM
}
if 128<=h{goto bN
}
*_u8(a,uint32(o))=uint8(h)
*_i32(a,uint32(l1))=o+1
r:eJ= *_i32(a,uint32(l2)+16)
eK=m.T0[eJ].(func(*base.Module)int32)(m)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
eM=Fn17088(m,y,l1,eK,-1,v)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
if ap==0{e=x
goto b
}
eO=0
db= *_i32(a,uint32(l1))
*_u16(a,uint32(db))=uint16(eO)
*_i32(a,uint32(l1))=db+2
e=x
goto b
bv:ev=int32(*_u8(a,uint32(l2)))
if ev&1!=0{e=cB
goto b
}
Fn17928(m)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
Fn17929(m,9133127,350,9091280)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
cC=0
Fn17930(m,13,222,cC,cC)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
goto D
bw:x= -1
goto bD
bx:cE=d
cF=cD
bO:cG=cF+1
cH=int32(uint32(cE)>>7)
if cH!=0{cE=cH
cF=cG
goto bO
}
aN=cG
goto by
bz:ai=aN+3
goto p
bB:cN= -1
goto bC
bE:cO=32
goto bF
bG:ez=cP|d&31
*_u8(a,uint32(K))=uint8(ez)
o=K+1
goto bL
bI:cU=0
cV=d
aP=cU
bP:aQ=int32(uint32(cV)>>7)
eC=aQ|128
*_u8(a,uint32(aP+aO))=uint8(eC)
aR=aP-1
if cU-cT!=aR{cV=aQ
aP=aR
goto bP
}
cW=aQ
cX=u+aR
goto bJ
bM:eH=128
*_u8(a,uint32(o))=uint8(eH)
*_i32(a,uint32(l1))=o+1
goto r
bN:c1=0
aS=1
c2=h
bQ:c3=1
r=c1+c3
c4=int32(uint32(c2)>>8)
if c4!=0{c1=r
aS=aS+c3
c2=c4
goto bQ
}
eI=r|128
*_u8(a,uint32(o))=uint8(eI)
if r&3!=0{goto bR
}
c7=h
c8=r
bS:if 3<=uint32(r-1){goto bT
}
s: *_i32(a,uint32(l1))=r+o+1
goto r
bR:c5=0
aT=h
aU=c5
bU: *_u8(a,uint32(aU+(r+o)))=uint8(aT)
c6=int32(uint32(aT)>>8)
aV=aU-1
if c5-aS&3!=aV{aT=c6
aU=aV
goto bU
}
c7=c6
c8=r+aV
goto bS
bT:am=c7
an=c8-3
bV:c9=8
*_i32(a,uint32(an+o))=int32(uint32((am^base.I32_rotr(am,int32(16)))&-16711936)>>(uint(c9)%32))^base.I32_rotr(am,c9)
da=4
if da<an+3{am=0
an=an-da
goto bV
}
goto s
goto s
}
func Fn17599(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,cE,cF,cG,b,ai,aO,aP,cH,cI,d,aQ,y,r,cJ,e int32
var cK,cL,aR,E,O,cM,cN,cO,P,cP,aj,cQ,cR,cS,aS,cT int32
var aT,cU,s,aU,c,cV,cW,cX,ak,cY,f,cZ,c0,c1,aV,c2 int32
var c3,c4,aW,c5,c6,c7,c8,c9,aX,da,aY,db,dc,dd,aZ,de int32
var a0,df,dg,dh,a1,di,al,dj,a2,dk,dl,dm,F,dn,do,dp int32
var a3,dq,dr,a4,a5,a6,ds,dt,a7,du,a8,dv,a9,dw,dx,Q int32
var dy,dz,dA,ba,dB,bb,dC,dD,dE,dF,dG,dH,dI,bc,dJ,dK int32
var dL,dM,dN,bd,dO,g,h,dP,dQ,be,dR,dS,dT,z,dU,dV int32
var dW,dX,am,A,dY,an,dZ,d0,d1,k,l,d2,d3,d4,d5,t int32
var d6,d7,R,d8,d9,bf,ea,ao,eb,bg,ec,bh,B,ed,ee,ap int32
var bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,aq,bu,ar,as int32
var at,au,bv,bw,G,bx,by,ef,C,bz,bA,bB,bC,bD,bE,bF int32
var bG,bH,bI,bJ,bK,av,bL,S,bM,eg,aw,T,eh,ei,bN,u int32
var U,bO,H,D,ej,bP,bQ,I,ek,el,bR,bS,v,bT,ax,em int32
var bU,bV,bW,ay,az,en,aA,bX,bY,J,V,W,X,eo,bZ,ep int32
var eq,b0,er,b1,i,es,b2,aB,b3,b4,n,b5,et,b6,aC,aD int32
var b7,aE,b8,b9,Y,Z,ca,cb,eu,cc,ev,cd,ew,o,aa,ce int32
var cf,aF,K,cg,ch,L,ex,ey,ci,cj,w,ck,aG,ez,cl,cm int32
var cn,aH,aI,eA,aJ,co,cp,N,ab,ac,ad,eB,cq,eC,eD,cr int32
var eE,cs,j,eF,ct,aK,cu,cv,p,cw,eG,cx,aL,aM,cy,aN int32
var cz,cA,ae,af,cB,cC,eH,eI,eJ,eK,cD,ag,ah,eL,eM,eN int32
var x int32
q=0
cE=m.G0
cF=m.G4
if cE-cF<65536{goto t
}
cG=m.G0
b=cG-480
m.G0=b
ai=0
*_i32(a,uint32(b)+40)=ai
*_i32(a,uint32(b)+28)=ai
*_i32(a,uint32(b)+464)=ai
aO=1
*_i32(a,uint32(b)+56)=aO
*_i64(a,uint32(b)+44)= -1
aP=44
cH=Fn17613(m,l0,aP,aO,11116,b+aP)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH!=0{goto u
}
d= *_i32(a,uint32(b)+52)
if d&-2==16{goto v
}
s= *_i32(a,uint32(b)+56)
aU= *_i32(a,uint32(b)+60)
c=Fn17099(m,24126376)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if c==0{goto w
}
if aU!=0{goto x
}
f=9844351
y:switch d-1{case 0:goto z
case 1,9:goto A
case 2,3:goto B
case 4:goto C
case 5:goto D
default:g=196
h=735
case 11,17,18,19,21,25,26,27,29:goto E
case 22,23:goto F
}
b:Fn17928(m)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
Fn17929(m,9126126,h,8916578)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
be=0
Fn17930(m,13,g,be,be)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=9358606
Fn17926(m,2,b)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
d:Fn17124(m,c)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
t=0
g:if t==0{x=q
goto f
}
d6= *_i32(a,uint32(b)+44)
if d6!= -1{goto k
}
d7= *_i32(a,uint32(b)+464)
if d7!=0{goto k
}
x=t
f:m.G0=b+480
return x
t:base.Wasm_trap_unreachable()
for{}
a:return 0
u: *_i32(a,uint32(l3))=194
x=q
goto f
e:d2= *_i32(a,uint32(b)+468)
Fn18829(m,d2,9126126,461)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
Fn19451(m,r,10930)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
Fn19532(m,l1,l)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
t=k
goto g
h:if d==17{goto G
}
dW=Fn17089(m,r,b+468,24126600)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
am=dW
H:if am<0{k=y
l=z
goto e
}
A=Fn17099(m,24126376)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if A==0{goto I
}
an=Fn17054(m,d)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
*_i32(a,uint32(A)+4)=an
if an==0{k=A
l=z
goto e
}
d0= *_i32(a,uint32(b)+468)
*_i32(a,uint32(an)+8)=d0
*_i32(a,uint32(A))=d
d1= *_i32(a,uint32(A)+4)
*_i32(a,uint32(d1))=am
*_i32(a,uint32(b)+468)=0
k=A
l=z
goto e
v:if l1==0{goto J
}
if 50<=l2{goto K
}
aQ= *_i32(a,uint32(b)+60)
y=0
*_i32(a,uint32(b)+468)=y
r=Fn19435(m)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if r!=0{goto L
}
M:if r==0{k=y
l=q
goto e
}
if aQ==0{z=q
goto h
}
e=Fn19531(m,l1,aQ)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if e==0{goto N
}
if e==0{goto O
}
cL= *_i32(a,uint32(e))
aR=cL
P:if aR<=0{z=e
goto h
}
E=0
Q:O=0
if e==O{P=O
goto i
}
if E<0{P=O
goto i
}
cM= *_i32(a,uint32(e))
if cM<=E{P=O
goto i
}
cN= *_i32(a,uint32(e)+4)
cO= *_i32(a,uint32(cN+E<<2))
P=cO
i:cP= *_i32(a,uint32(P)+8)
aj=Fn17599(m,cP,l1,l2+1,l3)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if aj==0{k=y
l=e
goto e
}
cR=Fn19448(m,r,aj)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if cR!=0{goto R
}
Fn17124(m,aj)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
k=y
l=e
goto e
J: *_i32(a,uint32(l3))=192
x=q
goto f
K: *_i32(a,uint32(l3))=181
x=q
goto f
L: *_i32(a,uint32(r)+24)=11117
goto M
N:k=y
l=0
goto e
O:aR= -1
goto P
R:aS=E+1
if e==0{goto S
}
cT= *_i32(a,uint32(e))
aT=cT
T:if aT<=aS{z=e
goto h
}
E=aS
goto Q
S:aT= -1
goto T
w:Fn17928(m)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
Fn17929(m,9126126,592,8916578)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
ak=0
Fn17930(m,13,524301,ak,ak)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
t=ak
goto g
x:f=aU
goto y
c: *_i32(a,uint32(c))=d
t=c
goto g
B:Q=Fn17051(m)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
*_i32(a,uint32(c)+4)=Q
if Q==0{goto U
}
switch s-1{case 0:goto V
default:case 2:goto W
}
if d!=3{goto l
}
if s!=4{goto l
}
dF=Fn17613(m,f,44,1,11118,Q)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
if dF!=0{goto c
}
g=188
h=719
goto b
E:switch s-1{case 0:a8=4097
goto m
case 1:goto X
default:}
Fn17928(m)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
Fn17929(m,9126126,683,8916578)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
a7=0
Fn17930(m,13,177,a7,a7)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
goto d
F:if s!=1{goto Y
}
al=Fn17051(m)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
*_i32(a,uint32(c)+4)=al
a2=524301
if al==0{goto Z
}
dk=Fn17049(m,al,f,-1)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if dk==0{goto aa
}
dm= *_i32(a,uint32(c)+4)
*_i32(a,uint32(dm)+4)=d
F= *_i32(a,uint32(c)+4)
dn= *_i32(a,uint32(F)+4)
switch dn-23{case 0:goto ab
case 1:goto ac
default:a5=0
}
ad:a6=a5
ae:if a6!=0{goto c
}
g=184
h=663
goto b
D:if s!=1{goto af
}
a0=Fn19059(m,f,0)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
*_i32(a,uint32(c)+4)=a0
if a0!=0{goto c
}
g=183
h=642
goto b
A:if s!=1{goto ag
}
aY=Fn19786(m,f)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
*_i32(a,uint32(c)+4)=aY
if aY!=0{goto c
}
g=180
h=631
goto b
z:if s!=1{goto ah
}
*_i32(a,uint32(b)+476)=f
*_i64(a,uint32(b)+468)=0
c6=Fn19788(m,b+468,c+4)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if c6!=0{goto c
}
g=176
h=617
goto b
C:cZ=int32(*_u8(a,uint32(f)))
if cZ==0{goto c
}
Fn17928(m)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
Fn17929(m,9126126,603,8916578)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
aV=0
Fn17930(m,13,182,aV,aV)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
goto d
ah:Fn17928(m)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
Fn17929(m,9126126,610,8916578)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
aW=0
Fn17930(m,13,190,aW,aW)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
goto d
ag:Fn17928(m)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
Fn17929(m,9126126,625,8916578)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
aX=0
Fn17930(m,13,185,aX,aX)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
goto d
af:Fn17928(m)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
Fn17929(m,9126126,638,8916578)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
aZ=0
Fn17930(m,13,191,aZ,aZ)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto d
Y:Fn17928(m)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
Fn17929(m,9126126,650,8916578)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
a1=0
Fn17930(m,13,193,a1,a1)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
goto d
Z:g=a2
h=654
goto b
aa:g=a2
h=658
goto b
ab:dq= *_i32(a,uint32(F)+4)
if dq==23{goto ai
}
a4=0
aj:a5=a4
goto ad
ac:do= *_i32(a,uint32(F)+4)
if do==24{goto ak
}
a3=0
al:a6=a3
goto ae
ak:dp=Fn17490(m,0,F)
a=m.M
a3=dp
goto al
ai:dr=Fn17490(m,0,F)
a=m.M
a4=dr
goto aj
m:if uint32(d)<=30{goto am
}
a9=0
an:dw=Fn17016(m,c+4,f,-1,a8,a9)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
if 0<dw{goto c
}
g=524301
h=690
goto b
X:a8=4096
goto m
am:dv= *_i32(a,uint32(d<<2)+uint32(_consts[100]))
a9=dv
goto an
U:Fn17928(m)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
Fn17929(m,9126126,699,8916578)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
ba=0
Fn17930(m,13,524301,ba,ba)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
goto d
n:if d!=3{goto c
}
bd= *_i32(a,uint32(c)+4)
dO= *_i32(a,uint32(bd)+12)
*_i32(a,uint32(bd)+12)=0|dO&-16|8
goto c
ao:dK= *_i32(a,uint32(c)+4)
*_i32(a,uint32(dK)+8)=bb
dL= *_i32(a,uint32(c)+4)
dM= *_i32(a,uint32(b)+468)
*_i32(a,uint32(dL))=dM
dN= *_i32(a,uint32(c)+4)
*_i32(a,uint32(dN)+4)=d
goto n
V:dD=Fn17049(m,Q,f,-1)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if dD!=0{goto n
}
g=524301
h=713
goto b
W:bb=Fn18849(m,f,b+468)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if bb!=0{goto ao
}
g=178
h=705
goto b
l:Fn17928(m)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
Fn17929(m,9126126,725,8916578)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
bc=0
Fn17930(m,13,175,bc,bc)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
goto d
G:dU=Fn17089(m,r,b+468,24126648)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
am=dU
goto H
I:k=0
l=z
goto e
k:R=Fn17123(m,t,b+40)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
Fn17124(m,t)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
bf= *_i32(a,uint32(b)+40)
if bf==0{x=q
goto f
}
*_i32(a,uint32(b)+468)=bf
ea= *_i32(a,uint32(b)+44)
if ea== -1{goto ap
}
ao=Fn17043(m,b+468,b+28,b+24,b+20,R)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
if ao&128!=0{goto o
}
if ao&1!=0{goto aq
}
ec= *_i32(a,uint32(b)+28)
bh=ao&32
B=ec
ar:ed= *_i32(a,uint32(b)+468)
ee= *_i32(a,uint32(b)+40)
ap=0
bi= *_i32(a,uint32(b)+44)
if B<ap{goto as
}
bj=1
if 31<=bi{goto at
}
bo=bj
au:bp=bo+1
if uint32(B)<128{aq=bp
goto av
}
bq=bp
br=B
aw:bs=bq+1
bt=int32(uint32(br)>>8)
if bt!=0{bq=bs
br=bt
goto aw
}
aq=bs
av:if B^2147483647<=aq{goto ax
}
bu=B+aq
ay:ar=bu
az:if ar== -1{ag=ap
ah=ap
goto j
}
as=ar
at=R-ed+ee
au=bh
aA:bv= *_i32(a,uint32(b)+464)
if bv<=0{aw=as
goto aB
}
bw=0
G=b+44+bv*20
bx=bw
by=as
aC:ef= *_i32(a,uint32(G+12))
C=ef+by
*_i32(a,uint32(G+16))=C
bz= *_i32(a,uint32(G))
if C<0{goto aD
}
bA=1
if 31<=bz{goto aE
}
bF=bA
aF:bG=bF+1
if uint32(C)<128{av=bG
goto aG
}
bH=bG
bI=C
aH:bJ=bH+1
bK=int32(uint32(bI)>>8)
if bK!=0{bH=bJ
bI=bK
goto aH
}
av=bJ
aG:if C^2147483647<=av{goto aI
}
bL=C+av
aJ:S=bL
aK:if S== -1{goto aL
}
bM=bx+1
eg= *_i32(a,uint32(b)+464)
if bM<eg{G=G-20
bx=bM
by=S
goto aC
}
aw=S
aB:T=Fn18826(m,aw,9126126,205)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
if T==0{goto o
}
*_i32(a,uint32(b)+36)=T
ei= *_i32(a,uint32(b)+464)
if 0<ei{goto aM
}
aN:o= *_i32(a,uint32(b)+44)
if o!= -1{goto aO
}
aP:if at!=0{goto aQ
}
aR: *_i32(a,uint32(b)+32)=T
eJ=Fn17122(m,0,b+32,aw)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
ag=T
ah=eJ
j:eL= *_i32(a,uint32(b)+40)
Fn18829(m,eL,9126126,243)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
Fn18829(m,ag,9126126,244)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
x=ah
goto f
o:cD=0
ag=cD
ah=cD
goto j
ap:as=R
at=R
au=0
goto aA
aq:bg=0
*_i32(a,uint32(b)+28)=bg
bh=2
B=bg
goto ar
as:ar= -1
goto az
at:bk=bi
bl=bj
aS:bm=bl+1
bn=int32(uint32(bk)>>7)
if bn!=0{bk=bn
bl=bm
goto aS
}
bo=bm
goto au
ax:bu= -1
goto ay
aL:ag=0
ah=bw
goto j
aD:S= -1
goto aK
aE:bB=bz
bC=bA
aT:bD=bC+1
bE=int32(uint32(bB)>>7)
if bE!=0{bB=bE
bC=bD
goto aT
}
bF=bD
goto aF
aI:bL= -1
goto aJ
aM:bN=0
u=b- -64
aU:U=b+36
bO= *_i32(a,uint32(u+8))
H= *_i32(a,uint32(u+16))
D= *_i32(a,uint32(u))
ej= *_i32(a,uint32(u+4))
if bO!=0{goto aV
}
bP=0
aW:bQ=ej&192|bP
I= *_i32(a,uint32(U))
if D<=30{goto aX
}
el=bQ|31
*_u8(a,uint32(I))=uint8(el)
bR= -1
bS=D
aY:v=bR+1
bT=int32(uint32(bS)>>7)
if bT!=0{bR=v
bS=bT
goto aY
}
ax=v+I
em=D&127
*_u8(a,uint32(ax+1))=uint8(em)
if v==0{goto p
}
bU=v&3
if bU!=0{goto aZ
}
bX=D
bY=v
a0:if uint32(v)<4{goto p
}
J=bX
V=bY-3
a1:W=V+I
X=128
eo=int32(uint32(J)>>14)|X
*_u8(a,uint32(W+2))=uint8(eo)
bZ=3
ep=int32(uint32(J)>>7)|X
*_u8(a,uint32(W+bZ))=uint8(ep)
eq=int32(uint32(J)>>21)|X
*_u8(a,uint32(W+1))=uint8(eq)
b0=int32(uint32(J)>>28)
er=b0|X
*_u8(a,uint32(W))=uint8(er)
b1=4
if b1<V+bZ{J=b0
V=V-b1
goto a1
}
p:i=ax+2
a2:if bO==2{goto a3
}
if 128<=H{goto a4
}
*_u8(a,uint32(i))=uint8(H)
*_i32(a,uint32(U))=i+1
q:eu= *_i32(a,uint32(u+12))
if eu!=0{goto a5
}
a6:cd=bN+1
ew= *_i32(a,uint32(b)+464)
if cd<ew{bN=cd
u=u+20
goto aU
}
goto aN
aV:bP=32
goto aW
aX:ek=bQ|D&31
*_u8(a,uint32(I))=uint8(ek)
i=I+1
goto a2
aZ:bV=0
bW=D
ay=bV
a7:az=int32(uint32(bW)>>7)
en=az|128
*_u8(a,uint32(ay+ax))=uint8(en)
aA=ay-1
if bV-bU!=aA{bW=az
ay=aA
goto a7
}
bX=az
bY=v+aA
goto a0
a3:es=128
*_u8(a,uint32(i))=uint8(es)
*_i32(a,uint32(U))=i+1
goto q
a4:b2=0
aB=1
b3=H
a8:b4=1
n=b2+b4
b5=int32(uint32(b3)>>8)
if b5!=0{b2=n
aB=aB+b4
b3=b5
goto a8
}
et=n|128
*_u8(a,uint32(i))=uint8(et)
if n&3!=0{goto a9
}
b8=H
b9=n
ba:if 3<=uint32(n-1){goto bb
}
bc: *_i32(a,uint32(U))=n+i+1
goto q
a9:b6=0
aC=H
aD=b6
bd: *_u8(a,uint32(aD+(n+i)))=uint8(aC)
b7=int32(uint32(aC)>>8)
aE=aD-1
if b6-aB&3!=aE{aC=b7
aD=aE
goto bd
}
b8=b7
b9=n+aE
goto ba
bb:Y=b8
Z=b9-3
be:ca=8
*_i32(a,uint32(Z+i))=int32(uint32((Y^base.I32_rotr(Y,int32(16)))&-16711936)>>(uint(ca)%32))^base.I32_rotr(Y,ca)
cb=4
if cb<Z+3{Y=0
Z=Z-cb
goto be
}
goto bc
a5:cc= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=cc+1
ev=0
*_u8(a,uint32(cc))=uint8(ev)
goto a6
aO:aa=b+36
ce= *_i32(a,uint32(b)+48)
if ce!=0{goto bf
}
cf=32
bg:if o&-2==16{goto bh
}
aF=au
bi:K= *_i32(a,uint32(b)+28)
if aF!=0{goto bj
}
cg=0
bk:ch=ce&192|cg
L= *_i32(a,uint32(aa))
if o<=30{goto bl
}
ey=ch|31
*_u8(a,uint32(L))=uint8(ey)
ci= -1
cj=o
bm:w=ci+1
ck=int32(uint32(cj)>>7)
if ck!=0{ci=w
cj=ck
goto bm
}
aG=w+L
ez=o&127
*_u8(a,uint32(aG+1))=uint8(ez)
if w==0{goto r
}
cl=w&3
if cl!=0{goto bn
}
co=o
cp=w
bo:if uint32(w)<4{goto r
}
N=co
ab=cp-3
bp:ac=ab+L
ad=128
eB=int32(uint32(N)>>14)|ad
*_u8(a,uint32(ac+2))=uint8(eB)
cq=3
eC=int32(uint32(N)>>7)|ad
*_u8(a,uint32(ac+cq))=uint8(eC)
eD=int32(uint32(N)>>21)|ad
*_u8(a,uint32(ac+1))=uint8(eD)
cr=int32(uint32(N)>>28)
eE=cr|ad
*_u8(a,uint32(ac))=uint8(eE)
cs=4
if cs<ab+cq{N=cr
ab=ab-cs
goto bp
}
r:j=aG+2
bq:if aF==2{goto br
}
if 128<=K{goto bs
}
*_u8(a,uint32(j))=uint8(K)
*_i32(a,uint32(aa))=j+1
s:goto aP
bf:cf=au
goto bg
bh:aF=cf
goto bi
bj:cg=32
goto bk
bl:ex=ch|o&31
*_u8(a,uint32(L))=uint8(ex)
j=L+1
goto bq
bn:cm=0
cn=o
aH=cm
bt:aI=int32(uint32(cn)>>7)
eA=aI|128
*_u8(a,uint32(aH+aG))=uint8(eA)
aJ=aH-1
if cm-cl!=aJ{cn=aI
aH=aJ
goto bt
}
co=aI
cp=w+aJ
goto bo
br:eF=128
*_u8(a,uint32(j))=uint8(eF)
*_i32(a,uint32(aa))=j+1
goto s
bs:ct=0
aK=1
cu=K
bu:cv=1
p=ct+cv
cw=int32(uint32(cu)>>8)
if cw!=0{ct=p
aK=aK+cv
cu=cw
goto bu
}
eG=p|128
*_u8(a,uint32(j))=uint8(eG)
if p&3!=0{goto bv
}
cz=K
cA=p
bw:if 3<=uint32(p-1){goto bx
}
by: *_i32(a,uint32(aa))=p+j+1
goto s
bv:cx=0
aL=K
aM=cx
bz: *_u8(a,uint32(aM+(p+j)))=uint8(aL)
cy=int32(uint32(aL)>>8)
aN=aM-1
if cx-aK&3!=aN{aL=cy
aM=aN
goto bz
}
cz=cy
cA=p+aN
goto bw
bx:ae=cz
af=cA-3
bA:cB=8
*_i32(a,uint32(af+j))=int32(uint32((ae^base.I32_rotr(ae,int32(16)))&-16711936)>>(uint(cB)%32))^base.I32_rotr(ae,cB)
cC=4
if cC<af+3{ae=0
af=af-cC
goto bA
}
goto by
aQ:eH= *_i32(a,uint32(b)+36)
eI= *_i32(a,uint32(b)+468)
base.MemoryCopy(m,eH,eI,at)
goto aR
}
func Fn18032(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,ao,ap,aq,ar,c,as,at,au,N,av,O,P,aw,ax,ay int32
var Q,az,aA,R,l,e,d,k,A,B,aB,aC,aD,aE,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc int32
var bd,be,bf,i,j,bg,bh,bi,bj,bk,bl,b,f,p,q,bm int32
var r,bn,s,bo,t,bp,u,bq,v,br,w,bs,x,bt,y,bu int32
var C,bv,S,bw,T,bx,by,U,bz,bA,bB,n,bC,bD,bE,D int32
var bF,V,E,bG,W,F,bH,X,G,bI,Y,H,bJ,Z,I,bK int32
var aa,ab,bL,J,bM,ac,ad,bN,ae,bO,bP,bQ,o,af,K,ag int32
var bR,ah,ai,aj,bS,g,h,bT,bU,ak,bV,bW,al,am,bX,bY int32
var bZ,b0,b1,L,b2 int32
var b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci int64
var cj,ck,an,cl,cm int64
z=0
ao=m.G0
ap=m.G4
if ao-ap<65536{goto m
}
aq=m.G0
m.G0=aq-32
ar= *_i32(a,uint32(l1)+8)
c=Fn18827(m,124,9133085,1303)
a=m.M
as=m.ExcPending
if as!=0{goto c
}
if c==0{goto n
}
*_i32(a,uint32(c))=0
*_i32(a,uint32(c)+40)=1
O=786691
P=1360
aw=Fn18059(m,l2,l0,11330,c)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
if aw==0{g=O
h=P
goto d
}
ay= *_i32(a,uint32(c))
if ay== -1{g=O
h=P
goto d
}
*_i32(a,uint32(c)+24)=l0
Q=Fn18744(m,l1)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
*_i32(a,uint32(c)+28)=Q
if Q==0{goto e
}
aA= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+32)=aA
R=0
l=R
e=R
d=ar
k=z
A=z
B=z
b:aB= *_i32(a,uint32(d))
switch aB{case 0:goto o
case 1:goto p
case 2:goto q
case 3:goto r
case 4:goto s
case 5:goto t
case 6:goto u
case 7:goto v
case 8:goto w
case 9:goto x
case 10:goto y
case 11:goto z
case 12:goto A
case 13:goto B
case 14:goto C
case 15:goto D
case 16:goto E
case 17:goto F
case 18:goto G
case 19:goto H
case 20:goto I
default:}
a:d=d+8
goto b
m:base.Wasm_trap_unreachable()
for{}
f:b2=m.G0
m.G0=b2+32
return L
c:return 0
n:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto c
}
Fn17929(m,9133085,1352,8775434)
a=m.M
au=m.ExcPending
if au!=0{goto c
}
N=0
Fn17930(m,6,524294,N,N)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
L=0
goto f
e:bW= *_i32(a,uint32(c)+20)
if bW!=0{goto i
}
al= *_i32(a,uint32(c)+40)
am=1
*_i32(a,uint32(c)+40)=al-am
if am<al{goto i
}
bX= *_i32(a,uint32(c)+28)
Fn18829(m,bX,9133085,1569)
a=m.M
bY=m.ExcPending
if bY!=0{goto c
}
bZ= *_i32(a,uint32(c)+36)
Fn18963(m,bZ)
a=m.M
b0=m.ExcPending
if b0!=0{goto c
}
Fn18829(m,c,9133085,1572)
a=m.M
b1=m.ExcPending
if b1!=0{goto c
}
i:L=0
goto f
d:Fn17928(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto c
}
Fn17929(m,9133085,h,8775434)
a=m.M
bU=m.ExcPending
if bU!=0{goto c
}
ak=0
Fn17930(m,6,g,ak,ak)
a=m.M
bV=m.ExcPending
if bV!=0{goto c
}
goto e
J:i=193
j=1498
switch l+A+B{case 0:goto K
default:g=i
h=j
goto d
case 3,4:goto g
}
o:goto J
C:be= *_i32(a,uint32(c)+112)
if be!=0{goto a
}
bf= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+112)=bf
goto a
B:bc= *_i32(a,uint32(c)+108)
if bc!=0{goto a
}
bd= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+108)=bd
d=d+8
goto b
A:ba= *_i32(a,uint32(c)+104)
if ba!=0{goto a
}
bb= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+104)=bb
d=d+8
goto b
z:a8= *_i32(a,uint32(c)+100)
if a8!=0{goto a
}
a9= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+100)=a9
d=d+8
goto b
y:a6= *_i32(a,uint32(c)+96)
if a6!=0{goto a
}
a7= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+96)=a7
d=d+8
goto b
x:a4= *_i32(a,uint32(c)+92)
if a4!=0{goto a
}
a5= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+92)=a5
d=d+8
goto b
w:a2= *_i32(a,uint32(c)+88)
if a2!=0{goto a
}
a3= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+88)=a3
d=d+8
goto b
v:a0= *_i32(a,uint32(c)+84)
if a0!=0{goto a
}
a1= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+84)=a1
d=d+8
k=k+1
goto b
G:aY= *_i32(a,uint32(c)+80)
if aY!=0{goto a
}
aZ= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+80)=aZ
e=e+1
d=d+8
goto b
F:aW= *_i32(a,uint32(c)+76)
if aW!=0{goto a
}
aX= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+76)=aX
e=e+1
d=d+8
goto b
E:aU= *_i32(a,uint32(c)+72)
if aU!=0{goto a
}
aV= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+72)=aV
e=e+1
d=d+8
goto b
D:aS= *_i32(a,uint32(c)+68)
if aS!=0{goto a
}
aT= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+68)=aT
e=e+1
d=d+8
goto b
u:aQ= *_i32(a,uint32(c)+64)
if aQ!=0{goto a
}
aR= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+64)=aR
d=d+8
goto b
t:aO= *_i32(a,uint32(c)+60)
if aO!=0{goto a
}
aP= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+60)=aP
l=l+1
d=d+8
goto b
s:aM= *_i32(a,uint32(c)+56)
if aM!=0{goto a
}
aN= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+56)=aN
l=l+1
d=d+8
goto b
I:aK= *_i32(a,uint32(c)+120)
if aK!=0{goto a
}
aL= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+120)=aL
d=d+8
B=1
goto b
H:aI= *_i32(a,uint32(c)+116)
if aI!=0{goto a
}
aJ= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+116)=aJ
d=d+8
A=1
goto b
r:aG= *_i32(a,uint32(c)+52)
if aG!=0{goto a
}
aH= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+52)=aH
d=d+8
B=1
goto b
q:aE= *_i32(a,uint32(c)+48)
if aE!=0{goto a
}
aF= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+48)=aF
d=d+8
A=1
goto b
p:aC= *_i32(a,uint32(c)+44)
if aC!=0{goto a
}
aD= *_i32(a,uint32(d+4))
*_i32(a,uint32(c)+44)=aD
d=d+8
k=k+1
goto b
g:if e!=0{goto L
}
if k!=2{g=i
h=j
goto d
}
M:if l2!=0{goto N
}
O: *_i32(a,uint32(c)+36)=l2
bl=m.G0
b=bl-304
m.G0=b
f=0
*_i32(a,uint32(b)+300)=f
*_i32(a,uint32(b)+296)=f
*_i32(a,uint32(b)+292)=f
*_i32(a,uint32(b)+288)=f
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+280)=f
*_i32(a,uint32(b)+276)=f
*_i32(a,uint32(b)+272)=f
*_i32(a,uint32(b)+268)=f
*_i32(a,uint32(b)+264)=f
p=b+32
*_i64(a,uint32(p)+12)= -4294967292
*_i32(a,uint32(p)+8)=b+272
*_i32(a,uint32(p)+4)=2
*_i32(a,uint32(p))=8869391
q=b+12
*_i64(a,uint32(q)+12)= -4294967292
*_i32(a,uint32(q)+8)=b+276
*_i32(a,uint32(q)+4)=2
*_i32(a,uint32(q))=8762364
bm= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=bm
b3= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=b3
b4= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=b4
r=b+12
*_i64(a,uint32(r)+12)= -4294967292
*_i32(a,uint32(r)+8)=b+268
*_i32(a,uint32(r)+4)=2
*_i32(a,uint32(r))=8762350
bn= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+88)=bn
b5= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+80)=b5
b6= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+72)=b6
s=b+12
*_i64(a,uint32(s)+12)= -4294967292
*_i32(a,uint32(s)+8)=b+264
*_i32(a,uint32(s)+4)=2
*_i32(a,uint32(s))=8972887
bo= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+108)=bo
b7= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+100)=b7
b8= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+92)=b8
t=b+12
*_i64(a,uint32(t)+12)= -4294967292
*_i32(a,uint32(t)+8)=b+300
*_i32(a,uint32(t)+4)=1
*_i32(a,uint32(t))=9090459
bp= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+128)=bp
b9= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+120)=b9
ca= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+112)=ca
u=b+12
*_i64(a,uint32(u)+12)= -4294967292
*_i32(a,uint32(u)+8)=b+296
*_i32(a,uint32(u)+4)=1
*_i32(a,uint32(u))=8438272
bq= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+148)=bq
cb= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+140)=cb
cc= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+132)=cc
v=b+12
*_i64(a,uint32(v)+12)= -4294967292
*_i32(a,uint32(v)+8)=b+292
*_i32(a,uint32(v)+4)=1
*_i32(a,uint32(v))=8542796
br= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+168)=br
cd= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+160)=cd
ce= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+152)=ce
w=b+12
*_i64(a,uint32(w)+12)= -4294967292
*_i32(a,uint32(w)+8)=b+288
*_i32(a,uint32(w)+4)=1
*_i32(a,uint32(w))=8814042
bs= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+188)=bs
cf= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+180)=cf
cg= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+172)=cg
x=b+12
*_i64(a,uint32(x)+12)= -4294967292
*_i32(a,uint32(x)+8)=b+284
*_i32(a,uint32(x)+4)=1
*_i32(a,uint32(x))=8412606
bt= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+208)=bt
ch= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+200)=ch
ci= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+192)=ci
y=b+12
*_i64(a,uint32(y)+12)= -4294967292
*_i32(a,uint32(y)+8)=b+280
*_i32(a,uint32(y)+4)=1
*_i32(a,uint32(y))=9117995
bu= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+228)=bu
cj= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+220)=cj
ck= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+212)=ck
C=b+12
*_i32(a,uint32(C)+16)=0
an=0
*_i64(a,uint32(C)+8)=an
*_i64(a,uint32(C))=an
bv= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+248)=bv
cl= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+240)=cl
cm= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+232)=cm
S=0
if c==S{n=S
goto h
}
bw= *_i32(a,uint32(c)+36)
if bw==0{n= -1
goto h
}
T= *_i32(a,uint32(c)+92)
if T==0{goto P
}
bA=m.T0[T].(func(*base.Module,int32)int32)(m,b+32)
a=m.M
bB=m.ExcPending
if bB!=0{goto c
}
n=bA
h:if n<=0{goto j
}
bC= *_i32(a,uint32(b)+272)
*_i32(a,uint32(c)+4)=bC
bD= *_i32(a,uint32(b)+276)
*_i32(a,uint32(c)+12)=bD
bE= *_i32(a,uint32(b)+268)
*_i32(a,uint32(c)+8)=bE
D= *_i32(a,uint32(b)+264)
*_i32(a,uint32(c)+16)=D
bF= *_i32(a,uint32(b)+300)
if bF!=0{goto Q
}
E=D
R:bG= *_i32(a,uint32(b)+296)
if bG!=0{goto S
}
F=E
T:bH= *_i32(a,uint32(b)+292)
if bH!=0{goto U
}
G=F
V:bI= *_i32(a,uint32(b)+288)
if bI!=0{goto W
}
H=G
X:bJ= *_i32(a,uint32(c)+64)
if bJ!=0{goto Y
}
I=H
Z:bK= *_i32(a,uint32(b)+284)
if bK!=0{goto aa
}
ab=I
ab:bL= *_i32(a,uint32(b)+280)
if bL!=0{goto ac
}
ad:J=0
if c==J{o=J
goto k
}
bM= *_i32(a,uint32(c)+108)
if bM==0{o=J
goto k
}
ac=0
ad= *_i32(a,uint32(c)+36)
if ad==ac{goto ae
}
bN= *_i32(a,uint32(ad)+108)
ae=bN
af:bO= *_i32(a,uint32(c)+108)
bP=m.T0[bO].(func(*base.Module,int32,int32)int32)(m,ac,ae)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto c
}
o=bP
k:if o==0{goto l
}
af= *_i32(a,uint32(o))
if af==0{goto l
}
K=o
ag=af
ag:bR=Fn37990(m,8569919,ag)
a=m.M
if bR==0{goto ah
}
ah=K+20
ai= *_i32(a,uint32(ah))
if ai!=0{K=ah
ag=ai
goto ag
}
l:aj=0
ai:if aj==0{goto j
}
bS= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=bS|16777216
j:m.G0=b+304
if 0<n{goto aj
}
g=225
h=1507
goto d
K:bg= *_i32(a,uint32(c)+64)
if bg!=0{goto g
}
if e==0{g=i
h=j
goto d
}
goto g
L:if e<3{g=i
h=j
goto d
}
bh= *_i32(a,uint32(c)+76)
if bh==0{g=i
h=j
goto d
}
bi= *_i32(a,uint32(c)+80)
if bi==0{g=i
h=j
goto d
}
if k==2{goto M
}
g=i
h=j
goto d
N:bj=Fn18966(m,l2)
a=m.M
bk=m.ExcPending
if bk!=0{goto c
}
if bj==0{goto e
}
goto O
P:Fn17928(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto c
}
Fn17929(m,9123352,65,8636882)
a=m.M
by=m.ExcPending
if by!=0{goto c
}
U=0
Fn17930(m,6,197,U,U)
a=m.M
bz=m.ExcPending
if bz!=0{goto c
}
n=0
goto h
Q:V=D|2097152
*_i32(a,uint32(c)+16)=V
E=V
goto R
S:W=E|16
*_i32(a,uint32(c)+16)=W
F=W
goto T
U:X=F|16384
*_i32(a,uint32(c)+16)=X
G=X
goto V
W:Y=G|4194304
*_i32(a,uint32(c)+16)=Y
H=Y
goto X
Y:Z=H|1048576
*_i32(a,uint32(c)+16)=Z
I=Z
goto Z
aa:aa=I|512
*_i32(a,uint32(c)+16)=aa
ab=aa
goto ab
ac: *_i32(a,uint32(c)+16)=ab|268435456
goto ad
ae:ae=0
goto af
ah:aj=K
goto ai
aj:L=c
goto f
}
func Fn18974(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aa,bi,bj,bk,c,A,ab,bl,bm,bn,ac,bo,ad,ae,af,bp int32
var bq,B,br,bs,bt,ag,bu,bv,bw,ah,C,bx,f,o,ai,D int32
var by,E,aj,F,G,bz,ak,bA,al,j,H,p,I,am,bB,bC int32
var an,bD,ao,ap,g,bE,bF,aq,bG,ar,bH,bI,as,bJ,J,bK int32
var at,bL,au,av,aw,bM,bN,bO,ax,k,ay,q,r,h,az,bP int32
var bQ,aA,bR,bS,aB,bT,bU,bV,aC,bW,bX,K,i,bY,bZ,b0 int32
var L,N,b1,b2,aD,aE,b3,b4,b5,aF,b6,b7,b8,b9,aG,O int32
var ca,cb,cc,cd,ce,aH,cf,cg,ch,ci,cj,ck,aI,P,b,s int32
var aJ,t,cl,aK,cm,cn,co,cp,cq,cr,cs,ct,cu,aL,aM,aN int32
var Q,aO,aP,R,u,e,cv,cw,aQ,aR,aS,aT,aU,aV,v,S int32
var aW,aX,aY,aZ,a0,a1,a2,cx,cy,a3,T,a4,a5,a6,cz,cA int32
var cB,U,cC,cD,cE,a7,cF,cG,cH,V,cI,cJ,w,cK,a8,cL int32
var cM,cN,a9,cO,cP,cQ,cR,cS,W,cT,cU,cV,cW,X,cX,cY int32
var x,ba,cZ,bb,c0,c1,c2,bc,bd,c3,Y,l,be,Z,y,c4 int32
var c5,c6,n,c7,c8,c9,da,bf,bg,z,db,dc,dd,de,bh,d int32
var df,dg,dh int64
_=cD
aa=0
bi=m.G0
bj=m.G4
if bi-bj<65536{goto z
}
bk=m.G0
c=bk-48
m.G0=c
*_i32(a,uint32(c)+36)= -1
A= *_i32(a,uint32(l0)+44)
if A==0{goto A
}
V=l1
B:cI= *_i32(a,uint32(l0)+76)
if cI==0{goto k
}
cJ= *_i32(a,uint32(l0)+40)
w=Fn18739(m,cJ,5)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if w!=0{goto C
}
a9=0
D:if a9!=0{goto k
}
d= -1
b:m.G0=c+48
return d
z:base.Wasm_trap_unreachable()
for{}
d:d= -1
goto b
A:ab=0
*_i32(a,uint32(c)+44)=ab
*_i32(a,uint32(c)+40)=ab
bl=int32(*_u8(a,uint32(l0)))
if bl&1!=0{goto E
}
ad= *_i32(a,uint32(l0)+32)
if ad!=0{aH=ad
goto l
}
ae= *_i32(a,uint32(l0)+28)
if ae!=0{aG=ae
goto m
}
af=Fn17628(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(l0)+28)=af
if af==0{goto d
}
bq= *_i32(a,uint32(l0)+40)
B=Fn18739(m,bq,1)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if B==0{goto F
}
bv= *_i32(a,uint32(B)+12)
bw= *_i32(a,uint32(bv))
if base.B2i32(bw==1)==0{goto d
}
ah= *_i32(a,uint32(B)+20)
if ah!=0{goto G
}
f=0
o=9220427
Fn37763(m)
a=m.M
ai=Fn37989(m,o,61)
a=m.M
if o==ai{goto H
}
D=ai-o
by=int32(*_u8(a,uint32(D)+uint32(_consts[101])))
if by!=0{j=f
goto e
}
E= *(*int32)(unsafe.Add(a,_consts[72]))
if E==0{j=f
goto e
}
aj= *_i32(a,uint32(E))
if aj==0{j=f
goto e
}
F=aj
G=E+4
I:bz=Fn38000(m,o,F,D)
a=m.M
if bz==0{goto J
}
K:al= *_i32(a,uint32(G))
if al!=0{F=al
G=G+4
goto I
}
j=f
e:H=j
L:if H!=0{p=H
I=f
goto n
}
p=8591355
I=f
n:am= *_i32(a,uint32(l0)+28)
if am==0{goto M
}
*_i32(a,uint32(am)+12)=2
N:ao= *_i32(a,uint32(l0)+24)
if ao!=0{q=0
r=ao
goto o
}
ap= *_i32(a,uint32(l0)+20)
g= *_i32(a,uint32(l0)+28)
if g==0{goto O
}
if ap!=0{J=ap
goto p
}
ar= *_i32(a,uint32(g)+32)
if ar!=0{J=ar
goto p
}
Fn17928(m)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
Fn17929(m,9133838,274,8934442)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
as=0
Fn17930(m,37,111,as,as)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
k=0
q:if k!=0{q=k
r=k
goto o
}
ay=0
L=ay
N=ay
r:b1= *_i32(a,uint32(l0)+28)
Fn17629(m,b1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
aD=L
aE=N
P:Fn18829(m,aE,9131519,1025)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn18829(m,aD,9131519,1026)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn18829(m,I,9131519,1027)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
aF= *_i32(a,uint32(l0)+28)
if aF!=0{aG=aF
goto m
}
Fn17928(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Fn17929(m,9131519,1032,8499048)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(c))=b8
Fn17930(m,15,524325,8607885,c)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
d= -1
goto b
E:Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn17929(m,9131519,965,8499048)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
ac=0
Fn17930(m,15,786691,ac,ac)
a=m.M
bo=m.ExcPending
if bo==0{goto d
}
a:return 0
l:cf=m.T0[aH].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,24268816,c+44,c+40)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf==0{goto Q
}
aI= *_i32(a,uint32(c)+40)
*_i32(a,uint32(l0)+108)=aI
P= *_i32(a,uint32(c)+44)
*_i32(a,uint32(l0)+112)=P
if P==0{goto f
}
b=P
s=0
c:aJ= *_i32(a,uint32(b))
switch aJ-1024{case 0:goto R
case 1:goto S
case 2:goto T
case 3:goto U
case 4:goto V
case 5:goto W
case 6:goto X
case 7:goto Y
case 8:goto Z
default:}
if aJ!=0{aL=s
goto s
}
*_i32(a,uint32(c)+44)=b
if s==0{goto f
}
t=m.T0[s].(func(*base.Module,int32)int32)(m,aI)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
aK= *_i32(a,uint32(t))
if aK!=0{goto aa
}
R=0
ab:u=R+2
e=Fn18721(m,u,8,9131519,1127)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
*_i32(a,uint32(l0)+52)=e
if e==0{goto d
}
cw= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(e)+4)=cw
aQ= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(e))=aQ<<23&2139095040
if R== -1{goto t
}
if 3<=uint32(u){goto ac
}
a1=1
ad:a2=a1<<3
dh= *_i64(a,uint32(a2+t-8))
*_i64(a,uint32(e+a2))=dh
t:cx=Fn17910(m)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx!=0{goto ae
}
f:cG=int32(*_u8(a,uint32(l0)))
cH=cG|1
*_u8(a,uint32(l0))=uint8(cH)
V=0
goto B
m:O=Fn17631(m,aG,8499043)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
*_i32(a,uint32(l0)+32)=O
if O!=0{aH=O
goto l
}
Fn17928(m)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn17929(m,9131519,1044,8499048)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(c)+16)=cd
Fn17930(m,15,524556,8720590,c+16)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
d= -1
goto b
F:Fn17928(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn17929(m,9131519,335,8912418)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
ag=0
Fn17930(m,15,786691,ag,ag)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
d= -1
goto b
G:C=Fn18840(m,ah,9131519,995)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if C==0{goto d
}
p=C
I=C
goto n
H:H=0
goto L
af:j=ak+1
goto e
J:ak=F+D
bA=int32(*_u8(a,uint32(ak)))
if bA==61{goto af
}
goto K
M:Fn17928(m)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
Fn17929(m,9133838,190,8785749)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
an=0
Fn17930(m,37,786690,an,an)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto N
o:h= *_i32(a,uint32(l0)+28)
if r!=0{goto ag
}
az=0
ah:if az==0{goto ai
}
bS=int32(*_u8(a,uint32(h)+12))
if bS&1!=0{K=aa
goto u
}
aB= *_i32(a,uint32(h)+28)
if aB!=0{goto aj
}
bV= *_i32(a,uint32(h))
aC= *_i32(a,uint32(bV)+24)
if aC==0{K=aa
goto u
}
bW=m.T0[aC].(func(*base.Module,int32,int32,int32)int32)(m,h,r,p)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
K=bW
u:i=K
v:if i==0{goto ak
}
bY= *_i32(a,uint32(l0)+28)
bZ=Fn17630(m,bY,i)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ!=0{aD=q
aE=i
goto P
}
L=q
N=i
goto r
O:Fn17928(m)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn17929(m,9133838,268,8934442)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
aq=0
Fn17930(m,37,786690,aq,aq)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
k=0
goto q
p:bK=int32(*_u8(a,uint32(g)+12))
if bK&1!=0{goto w
}
at= *_i32(a,uint32(g)+24)
if at==0{goto al
}
av=at
am:aw=m.T0[av].(func(*base.Module,int32,int32)int32)(m,g,J)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if aw!=0{ax=aw
goto an
}
w:bN=Fn18840(m,J,9133838,284)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
ax=bN
an:k=ax
goto q
al:bL= *_i32(a,uint32(g))
au= *_i32(a,uint32(bL)+20)
if au==0{goto w
}
av=au
goto am
ag:az=h
goto ah
ai:Fn17928(m)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn17929(m,9133838,251,8958911)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
aA=0
Fn17930(m,37,786690,aA,aA)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
i=0
goto v
aj:bT=m.T0[aB].(func(*base.Module,int32,int32,int32)int32)(m,h,r,p)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
i=bT
goto v
ak:L=q
N=0
goto r
Q:Fn17928(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
Fn17929(m,9131519,1060,8499048)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(c)+32)=cj
Fn17930(m,15,786693,8607885,c+32)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
d= -1
goto b
aa:aM=aK
aN=0
Q=t+8
ao:if 8388607<uint32(aM){goto d
}
aO=aN+1
aP= *_i32(a,uint32(Q))
if aP!=0{aM=aP
aN=aO
Q=Q+8
goto ao
}
R=aO
goto ab
s:b=b+8
s=aL
goto c
W:cu= *_i32(a,uint32(b+4))
aL=cu
goto s
V:ct= *_i32(a,uint32(b+4))
*_i32(a,uint32(l0)+84)=ct
b=b+8
goto c
U:cs= *_i32(a,uint32(b+4))
*_i32(a,uint32(l0)+80)=cs
b=b+8
goto c
X:cr= *_i32(a,uint32(b+4))
*_i32(a,uint32(l0)+68)=cr
b=b+8
goto c
Z:cq= *_i32(a,uint32(b+4))
*_i32(a,uint32(l0)+76)=cq
b=b+8
goto c
Y:cp= *_i32(a,uint32(b+4))
*_i32(a,uint32(l0)+72)=cp
b=b+8
goto c
T:co= *_i32(a,uint32(b+4))
*_i32(a,uint32(l0)+64)=co
b=b+8
goto c
S:cn= *_i32(a,uint32(b+4))
*_i32(a,uint32(l0)+60)=cn
b=b+8
goto c
R:cm= *_i32(a,uint32(b+4))
*_i32(a,uint32(l0)+56)=cm
b=b+8
goto c
ac:aR=2
if uint32(u)<=uint32(aR){goto ap
}
aS=u
aq:aT=1
aU=aS-aT
aV=0
v=aV
S=aV
ar:aW=e+v
aX=8
aY=v+t
df= *_i64(a,uint32(aY))
*_i64(a,uint32(aW+aX))=df
aZ=16
dg= *_i64(a,uint32(aY+aX))
*_i64(a,uint32(aW+aZ))=dg
a0=S+2
if aU&-2!=a0{v=v+aZ
S=a0
goto ar
}
if aU&aT==0{goto t
}
a1=S+3
goto ad
ap:aS=aR
goto aq
ae:a3= *_i32(a,uint32(e))
if a3!=0{goto as
}
at:cz= *(*int32)(unsafe.Add(a,_consts[102]))
cA= *_i32(a,uint32(cz))
if cA==1{goto au
}
av:goto f
as:T=e
a4=a3
aw: *_i32(a,uint32(T))=a4|aQ<<23&2139095040
a5=T+8
a6= *_i32(a,uint32(a5))
if a6!=0{T=a5
a4=a6
goto aw
}
goto at
au:cB= *_i32(a,uint32(e))
if cB!=0{goto ax
}
ay:goto av
ax:U=e
az:cC= *(*int32)(unsafe.Add(a,_consts[103]))
cD=Fn18714(m,cC,U)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
a7=U+8
cF= *_i32(a,uint32(a7))
if cF!=0{U=a7
goto az
}
goto ay
k:if l2==0{goto g
}
cO=int32(*_u8(a,uint32(l0)+104))
if cO&1==0{goto g
}
cP=Fn18952(m,l0,1)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if cP!=0{goto g
}
d= -1
goto b
C:a8= *_i32(a,uint32(w)+16)
if a8==0{goto h
}
cL= *_i32(a,uint32(w)+12)
if cL!=0{goto h
}
cM= *_i32(a,uint32(l0)+20)
cN=Fn37990(m,a8,cM)
a=m.M
if cN!=0{goto h
}
*_i32(a,uint32(w)+12)=l0
h:a9=1
goto D
g:if V==0{goto x
}
cR= *_i32(a,uint32(A)+16)
cS= *_i32(a,uint32(cR))
if base.B2i32(cS==1)==0{goto aA
}
cV= *_i32(a,uint32(l0)+4)
cW= *_i32(a,uint32(cV))
if cW==1{goto x
}
X= -1
if l2==0{d=X
goto b
}
cX=int32(*_u8(a,uint32(l0)+104))
if cX&1==0{d=X
goto b
}
Fn18953(m,l0,1)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
d=X
goto b
x:x=0
ba=l0+16
cZ= *_i32(a,uint32(ba))
bb=cZ+1
*_i32(a,uint32(ba))=bb
*_i32(a,uint32(c+36))=bb
c0=int32(*_u8(a,uint32(l0)))
c1=c0|2
*_u8(a,uint32(l0))=uint8(c1)
if A==0{z=x
goto i
}
c2= *_i32(a,uint32(c)+36)
if c2!=1{z=x
goto i
}
bc= *_i32(a,uint32(l0)+44)
bd= *_i32(a,uint32(bc)+8)
if bd==0{goto aB
}
c3= *_i32(a,uint32(bd))
Y=c3
aC:if Y<=0{z=x
goto i
}
l=x
be=1
aD:Z= *_i32(a,uint32(bc)+8)
y=0
if Z==y{n=y
goto j
}
if l<0{n=y
goto j
}
c4= *_i32(a,uint32(Z))
if c4<=l{n=y
goto j
}
c5= *_i32(a,uint32(Z)+4)
c6= *_i32(a,uint32(c5+l<<2))
n=c6
j:c7= *_i32(a,uint32(n)+16)
c8= *_i32(a,uint32(n)+4)
c9=m.T0[c8].(func(*base.Module,int32,int32)int32)(m,l0,c7)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
bf=c9&be
bg=l+1
if Y!=bg{l=bg
be=bf
goto aD
}
z=base.B2i32(bf==0)
i:if V==0{goto y
}
db= *_i32(a,uint32(c)+36)
if db!=1{goto y
}
dc= *_i32(a,uint32(l0)+40)
Fn17902(m,dc)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
y:de= *_i32(a,uint32(c)+36)
if z!=0{goto aE
}
bh=de
aF:d=bh
goto b
aA:W= -1
if l2==0{d=W
goto b
}
cT=int32(*_u8(a,uint32(l0)+104))
if cT&1==0{d=W
goto b
}
Fn18953(m,l0,1)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
d=W
goto b
aB:Y= -1
goto aC
aE:bh= -1
goto aF
}
func Fn20092(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,bn,bo,dE,bp,dF,z,A,F,dG,w,Z,aa,ab,dH,bq int32
var dI,ac,G,br,bs,bt,ad,bu,bv,ae,af,bw,bx,ag,ah,by int32
var ai,aj,bz,ak,al,bA,bB,bC,bD,bE,bF,bG,bH,dJ,am,bI int32
var bJ,an,bK,ao,ap,bL,aq,ar,bM,as,at,bN,bO,au,dK,av int32
var x,dL,B,bP,bQ,bR,bS,bT,aw,bU,bV,bW,bX,bY,bZ,b0 int32
var ax,b1,b2,b3,b4,b5,b6,b7,ay,b8,b9,C,ca,cb,cc,cd int32
var ce,az,cf,cg,H,dM,dN,ch,dO,dP,r,v,dQ,u,ci,dR int32
var aA,dS,aB,cj,dT,dU,ck,dV,cl,cm,dW,dX,cn,dY,y,aC int32
var aD,aE,dZ,co,d0,aF,I,cp,cq,cr,aG,cs,ct,aH,aI,cu int32
var cv,aJ,aK,cw,aL,aM,cx,aN,aO,cy,cz,cA,cB,cC,cD,cE int32
var cF,d1,aP,cG,cH,aQ,cI,aR,aS,cJ,aT,aU,cK,aV,aW,cL int32
var cM,J,s,cN,d2,d3,cO,d4,d,d5,e,d6,cP,d7,d8,cQ int32
var d9,c,ea,eb,ec,cR,ed,ee,K,ef,cS,eg,cT,eh,cU,ei int32
var aX,ej,ek,el,cV,em,f,en,h,eo,cW,g,ep,cX,eq,er int32
var cY,aY,cZ,c0,es,et,eu,ev,ew,ex,ey,ez,eA,eB,c1,eC int32
var eD,c2,eE,c3,eF,eG,c4,eH,c5,eI,eJ,eK,eL,c6,eM,D int32
var c7,aZ,L,eN,eO,eP,eQ,a0,a1,c8,c9,da,db,a2,eR,dc int32
var dd,de,df,dg,dh,N,E,eS,O,eT,eU,di,dj,eV,eW,eX int32
var dk,dl,eY,eZ,e0,dm,dn,e1,e2,e3,a3,a4,a5,P,do,e4 int32
var e5,e6,a6,dp,e7,e8,t,e9,fa,fb,a7,fc,fd,fe,ff,fg int32
var dq,fh,fi,fj,fk,fl,fm,fn,fo,fp,fq,fr,fs,ft,a8,fu int32
var a9,fv,ba,fw,dr,fx,fy,bb,fz,fA,fB,fC,fD,fE,fF,bc int32
var fG,bd,ds,fH,fI,fJ,dt,fK,fL,fM,fN,du,fO,dv,fP,fQ int32
var fR,be,fS,Q,R,S,T,U,V,W,b,j,k,l,n,o int32
var p,q,fT,fU,fV,fW,fX,fY,fZ,f0,f1,dw,f2,dx,bf,f3 int32
var X,dy,Y,bg,bh,dz,dA,f4,f5,bi,bj,bk,dB,f6,f7,bl int32
var f8,f9,dC,dD,ga,gb,gc,bm int32
i=0
bn=l0+8
bo= *_i32(a,uint32(bn))
if bo==i{goto o
}
z=bo
p:A= *_i32(a,uint32(l0)+4)
if l1==0{goto q
}
dP=m.G0
r=dP-32
m.G0=r
*_i32(a,uint32(r)+28)=l1
v=Fn17984(m)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
u= *_i32(a,uint32(A)+8)
ci= *_i32(a,uint32(u)+8)
dR= *_i32(a,uint32(A)+12)
aA=Fn18082(m,z)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
aB= *_i32(a,uint32(A)+44)
cj= *_i32(a,uint32(A)+48)
*_i64(a,uint32(r)+20)=0
if 1073741824<=uint32(l5){goto r
}
cl=0
if cl<aA{goto s
}
cm=cl
t:if cm==0{goto u
}
y= *_i32(a,uint32(u)+40)
if y!=0{goto v
}
w:Fn17928(m)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
Fn17929(m,9121230,152,8473288)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
cO=0
Fn17930(m,53,786691,cO,cO)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
x:Q=i
R=i
d:S=0
T=i
U=i
V=Q
W=R
e:b=S
j=0
k=i
l=i
n=T
o=U
p=V
q=W
b:Fn17981(m,k)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
fU= *_i32(a,uint32(r)+24)
Fn17052(m,fU)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
fW= *_i32(a,uint32(r)+20)
Fn17052(m,fW)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
Fn18829(m,l,9121230,281)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
Fn18829(m,n,9121230,282)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
Fn18829(m,o,9121230,283)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
Fn17985(m,v)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
if b!=0{goto y
}
h:Fn17285(m,b)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
Fn17756(m,p)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
Fn17756(m,q)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
m.G0=r+32
bm=j
i:return bm
o:dE= *_i32(a,uint32(l0))
bp=Fn20069(m,bn,dE)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if bp==0{bm=i
goto i
}
z=bp
goto p
a:return 0
q:F=0
dG= *_i32(a,uint32(A)+8)
w= *_i32(a,uint32(dG)+40)
if w!=0{goto z
}
av=F
A:x=Fn18082(m,z)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
if 1073741823<uint32(l5){H=F
goto f
}
if av==0{H=F
goto f
}
if x<=0{H=F
goto f
}
B=av+1
if B<0{goto B
}
bP=2
if uint32(B)<128{aw=bP
goto C
}
bQ=bP
bR=B
D:bS=bQ+1
bT=int32(uint32(bR)>>8)
if bT!=0{bQ=bS
bR=bT
goto D
}
aw=bS
C:if B^2147483647<=aw{goto E
}
bU=B+aw
F:bV=bU
G:if x<0{goto H
}
bW=2
if uint32(x)<128{ax=bW
goto I
}
bX=bW
bY=x
J:bZ=bX+1
b0=int32(uint32(bY)>>8)
if b0!=0{bX=bZ
bY=b0
goto J
}
ax=bZ
I:if x^2147483647<=ax{goto K
}
b1=x+ax
L:b2=b1
M:if l5<0{goto N
}
b3=2
if uint32(l5)<128{ay=b3
goto O
}
b4=b3
b5=l5
P:b6=b4+1
b7=int32(uint32(b5)>>8)
if b7!=0{b4=b6
b5=b7
goto P
}
ay=b6
O:if l5^2147483647<=ay{goto Q
}
b8=l5+ay
R:b9=b8
S:C=bV<<1+b2+b9
if C<0{goto T
}
ca=2
if uint32(C)<128{az=ca
goto U
}
cb=ca
cc=C
V:cd=cb+1
ce=int32(uint32(cc)>>8)
if ce!=0{cb=cd
cc=ce
goto V
}
az=cd
U:if C^2147483647<=az{goto W
}
cf=C+az
X:cg=cf
Y: *_i32(a,uint32(l2))=cg
H=1
f:if H!=0{bm=1
goto i
}
Fn17928(m)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
Fn17929(m,9133227,96,8472698)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
ch=0
Fn17930(m,57,158,ch,ch)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
return 0
z:Z=0
aa= *_i32(a,uint32(w)+4)
ab=aa-1
dH=int32(*_u8(a,uint32(w)+16))
if dH&4!=0{goto Z
}
if aa==0{goto aa
}
dJ= *_i32(a,uint32(w))
am= *_i32(a,uint32(dJ+ab<<2))
bI=0
bJ=16
an=int32(uint32(am)>>(uint(bJ)%32))
if an!=0{goto ab
}
bK=bI
ac:if an!=0{goto ad
}
ao=am
ae:ap=int32(uint32(ao)>>8)
if ap!=0{goto af
}
bL=0
ag:if ap!=0{goto ah
}
aq=ao
ai:ar=int32(uint32(aq)>>4)
if ar!=0{goto aj
}
bM=0
ak:if ar!=0{goto al
}
as=aq
am:at=int32(uint32(as)>>2)
if at!=0{goto an
}
bN=0
ao:if at!=0{goto ap
}
bO=as
aq:au=ab<<5|base.B2i32(am!=bI)|bK|bL|bM|bN+base.B2i32(1<uint32(bO))
j:dK=base.I32_div_s(au+7,int32(8))
av=dK
goto A
Z:bq= *_i32(a,uint32(w)+8)
if 0<bq{goto ar
}
bG=Z
as:if aa!=0{goto at
}
bH=0
au:au=bH
goto j
ar:dI= *_i32(a,uint32(w))
ac=dI
G=ab
br=Z
bs=bq
bt=Z
av:if G!=0{goto aw
}
ad= -1
ax:bu=0
bv=16
ae= *_i32(a,uint32(ac))
af=int32(uint32(ae)>>(uint(bv)%32))
if af!=0{goto ay
}
bw=bu
az:bx=0
if af!=0{goto aA
}
ag=ae
aB:ah=int32(uint32(ag)>>8)
if ah!=0{goto aC
}
by=bx
aD:if ah!=0{goto aE
}
ai=ag
aF:aj=int32(uint32(ai)>>4)
if aj!=0{goto aG
}
bz=0
aH:if aj!=0{goto aI
}
ak=ai
aJ:al=int32(uint32(ak)>>2)
if al!=0{goto aK
}
bA=0
aL:if al!=0{goto aM
}
bB=ak
aN:if G!=0{goto aO
}
bC=bw|base.B2i32(ae!=bx)|by|bz|bA+base.B2i32(1<uint32(bB))
aP:bD=(ad^-1)&32+br+bC
bE=1
bF=bs-bE
if bF!=0{ac=ac+4
G=G-bE
br=bD
bs=bF
bt=ad
goto av
}
bG=bD
goto as
aw:ad=bt
goto ax
ay:bw=bv
goto az
aA:ag=af
goto aB
aC:by=8
goto aD
aE:ai=ah
goto aF
aG:bz=4
goto aH
aI:ak=aj
goto aJ
aK:bA=2
goto aL
aM:bB=al
goto aN
aO:bC=bu
goto aP
at:bH=bG
goto au
aa:au=0
goto j
ab:bK=bJ
goto ac
ad:ao=an
goto ae
af:bL=8
goto ag
ah:aq=ap
goto ai
aj:bM=4
goto ak
al:as=ar
goto am
an:bN=2
goto ao
ap:bO=at
goto aq
B:bV= -1
goto G
E:bU= -1
goto F
H:b2= -1
goto M
K:b1= -1
goto L
N:b9= -1
goto S
Q:b8= -1
goto R
T:cg= -1
goto Y
W:cf= -1
goto X
r:Fn17928(m)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
Fn17929(m,9121230,141,8473288)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
ck=0
Fn17930(m,53,524550,ck,ck)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
Q=i
R=i
goto d
s:cm=v
goto t
u:Fn17928(m)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
Fn17929(m,9121230,146,8473288)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
cn=0
Fn17930(m,53,786691,cn,cn)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
goto x
aQ:d=Fn17759(m,u)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
e=Fn17759(m,u)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
if e!=0{goto aR
}
cP=0
aS:if cP==0{goto aT
}
c=Fn17281(m,aB)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if c==0{goto aU
}
Fn17286(m,c)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
K=Fn17288(m,c)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
cS=Fn17288(m,c)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
cT=Fn17288(m,c)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
cU=Fn17288(m,c)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
aX=Fn17288(m,c)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
if aX==0{goto aV
}
f=Fn18721(m,2,s,9121230,180)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
h=Fn18827(m,aA,9121230,181)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if f==0{S=c
T=f
U=h
V=d
W=e
goto e
}
if h==0{S=c
T=f
U=h
V=d
W=e
goto e
}
cW= *_i32(a,uint32(l2))
if cW!=0{goto aW
}
aX:g=Fn18827(m,l5,9121230,188)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if g==0{goto aY
}
eq=Fn17649(m,K,ci,c)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if eq!=0{goto aZ
}
a0:Fn17928(m)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
Fn17929(m,9121230,194,8473288)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
dq=0
Fn17930(m,53,786691,dq,dq)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
b=c
j=0
k=i
l=g
n=f
o=h
p=d
q=e
goto b
v:aC=0
aD= *_i32(a,uint32(y)+4)
aE=aD-1
dZ=int32(*_u8(a,uint32(y)+16))
if dZ&4!=0{goto a1
}
if aD==0{goto a2
}
d1= *_i32(a,uint32(y))
aP= *_i32(a,uint32(d1+aE<<2))
cG=0
cH=16
aQ=int32(uint32(aP)>>(uint(cH)%32))
if aQ!=0{goto a3
}
cI=cG
a4:if aQ!=0{goto a5
}
aR=aP
a6:aS=int32(uint32(aR)>>8)
if aS!=0{goto a7
}
cJ=0
a8:if aS!=0{goto a9
}
aT=aR
ba:aU=int32(uint32(aT)>>4)
if aU!=0{goto bb
}
cK=0
bc:if aU!=0{goto bd
}
aV=aT
be:aW=int32(uint32(aV)>>2)
if aW!=0{goto bf
}
cL=0
bg:if aW!=0{goto bh
}
cM=aV
bi:J=aE<<5|base.B2i32(aP!=cG)|cI|cJ|cK|cL+base.B2i32(1<uint32(cM))
k:s=base.I32_div_s(J+7,int32(8))
cN=14
if uint32(cN)<uint32(J+cN){goto aQ
}
goto w
a1:co= *_i32(a,uint32(y)+8)
if 0<co{goto bj
}
cE=aC
bk:if aD!=0{goto bl
}
cF=0
bm:J=cF
goto k
bj:d0= *_i32(a,uint32(y))
aF=d0
I=aE
cp=aC
cq=co
cr=aC
bn:if I!=0{goto bo
}
aG= -1
bp:cs=0
ct=16
aH= *_i32(a,uint32(aF))
aI=int32(uint32(aH)>>(uint(ct)%32))
if aI!=0{goto bq
}
cu=cs
br:cv=0
if aI!=0{goto bs
}
aJ=aH
bt:aK=int32(uint32(aJ)>>8)
if aK!=0{goto bu
}
cw=cv
bv:if aK!=0{goto bw
}
aL=aJ
bx:aM=int32(uint32(aL)>>4)
if aM!=0{goto by
}
cx=0
bz:if aM!=0{goto bA
}
aN=aL
bB:aO=int32(uint32(aN)>>2)
if aO!=0{goto bC
}
cy=0
bD:if aO!=0{goto bE
}
cz=aN
bF:if I!=0{goto bG
}
cA=cu|base.B2i32(aH!=cv)|cw|cx|cy+base.B2i32(1<uint32(cz))
bH:cB=(aG^-1)&32+cp+cA
cC=1
cD=cq-cC
if cD!=0{aF=aF+4
I=I-cC
cp=cB
cq=cD
cr=aG
goto bn
}
cE=cB
goto bk
bo:aG=cr
goto bp
bq:cu=ct
goto br
bs:aJ=aI
goto bt
bu:cw=8
goto bv
bw:aL=aK
goto bx
by:cx=4
goto bz
bA:aN=aM
goto bB
bC:cy=2
goto bD
bE:cz=aO
goto bF
bG:cA=cs
goto bH
bl:cF=cE
goto bm
a2:J=0
goto k
a3:cI=cH
goto a4
a5:aR=aQ
goto a6
a7:cJ=8
goto a8
a9:aT=aS
goto ba
bb:cK=4
goto bc
bd:aV=aU
goto be
bf:cL=2
goto bg
bh:cM=aW
goto bi
aR:cP=d
goto aS
aT:Fn17928(m)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
Fn17929(m,9121230,159,8473288)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
cQ=0
Fn17930(m,53,524304,cQ,cQ)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
Q=d
R=e
goto d
aU:Fn17928(m)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
Fn17929(m,9121230,164,8473288)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
cR=0
Fn17930(m,53,524291,cR,cR)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
Q=d
R=e
goto d
aV:Fn17928(m)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
Fn17929(m,9121230,176,8473288)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
cV=0
Fn17930(m,53,524291,cV,cV)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
S=c
T=i
U=i
V=d
W=e
goto e
aW:base.MemoryFill(m,l1,int32(0),cW)
goto aX
aY:cX=0
b=c
j=cX
k=i
l=cX
n=f
o=h
p=d
q=e
goto b
bI:fi=Fn17990(m,v,t)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
if fi==0{goto c
}
fk=Fn17992(m,v,f,s)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
if fk==0{goto c
}
fm=Fn17992(m,v,l4,l5)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
if fm==0{goto c
}
fo=Fn17992(m,v,cZ,s)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
if fo==0{goto c
}
fq=Fn17993(m,v,h,0)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
if fq!=0{goto bJ
}
c:Fn17928(m)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
Fn17929(m,9121230,237,8473288)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
a8=0
Fn17930(m,53,524294,a8,a8)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
b=c
j=a8
k=t
l=g
n=f
o=h
p=d
q=e
goto b
aZ:cY=l5&3
aY=s<<1
cZ=f+s
bK:c0=0
es=Fn17781(m,u,d,K,c0,c0,c)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if es==0{goto g
}
eu=Fn17776(m,u,d,cS,cU,c)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
if eu==0{goto g
}
ew=Fn17781(m,u,e,0,dR,K,c)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
if ew==0{goto g
}
ey=Fn17776(m,u,e,cT,aX,c)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
if ey!=0{goto bL
}
g:Fn17928(m)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
Fn17929(m,9121230,202,8473288)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
c1=0
Fn17930(m,53,524304,c1,c1)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
b=c
j=0
k=i
l=g
n=f
o=h
p=d
q=e
goto b
bL:if s<0{goto bM
}
eD=Fn17320(m,cT,f,s,0,1)
a=m.M
c2=eD
bN:if 0<=c2{goto bO
}
bP:Fn17928(m)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
Fn17929(m,9121230,208,8473288)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
c4=0
Fn17930(m,53,786691,c4,c4)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
b=c
j=0
k=i
l=g
n=f
o=h
p=d
q=e
goto b
bQ:c5=0
eI=Fn20088(m,g,l5,f,aY,c5,c5,z,aB,cj)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
if eI==0{goto bR
}
if l5==0{goto l
}
D=0
if base.B2i32(uint32(l5)<4)==D{goto bS
}
c8=D
c9=D
bT:da=c8
db=cY
a2=c9+g
bU:eR=int32(*_u8(a,uint32(a2)))
dc=da|eR
dd=1
de=db-dd
if de!=0{da=dc
db=de
a2=a2+dd
goto bU
}
df=dc
bV:if df==0{goto l
}
dg=l5&3
dh=0
if 4<=uint32(l5){goto bW
}
a4=dh
bX:a5=l4+a4
P=a4+g
do=dg
bY:e4=int32(*_u8(a,uint32(P)))
e5=int32(*_u8(a,uint32(a5)))
e6=e4^e5
*_u8(a,uint32(P))=uint8(e6)
a6=1
dp=do-a6
if dp!=0{a5=a5+a6
P=P+a6
do=dp
goto bY
}
bZ:e7=Fn18080(m,z)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
t=Fn18003(m,aB,e7,cj)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
if t!=0{goto bI
}
Fn17928(m)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
Fn17929(m,9121230,229,8473288)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
a7=0
Fn17930(m,53,786691,a7,a7)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
b=c
j=0
k=a7
l=g
n=f
o=h
p=d
q=e
goto b
bM:c2= -1
goto bN
bO:if s<0{goto b0
}
eE=Fn17320(m,aX,cZ,s,0,1)
a=m.M
c3=eE
b1:if 0<=c3{goto bQ
}
goto bP
b0:c3= -1
goto b1
bR:Fn17928(m)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
Fn17929(m,9121230,215,8473288)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
c6=0
Fn17930(m,53,524294,c6,c6)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
b=c
j=0
k=i
l=g
n=f
o=h
p=d
q=e
goto b
l:if aY!=0{goto b2
}
b3:fd=Fn17649(m,K,ci,c)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
if fd!=0{goto bK
}
goto a0
bS:c7=D
aZ=D
b4:L=aZ+g
eN=int32(*_u8(a,uint32(L)))
eO=int32(*_u8(a,uint32(L+1)))
eP=int32(*_u8(a,uint32(L+2)))
eQ=int32(*_u8(a,uint32(L+3)))
a0=c7|eN|eO|eP|eQ
a1=aZ+4
if l5&1073741820!=a1{c7=a0
aZ=a1
goto b4
}
if cY==0{df=a0
goto bV
}
c8=a0
c9=a1
goto bT
bW:N=dh
b5:E=N+g
eS=int32(*_u8(a,uint32(E)))
O=l4+N
eT=int32(*_u8(a,uint32(O)))
eU=eS^eT
*_u8(a,uint32(E))=uint8(eU)
di=1
dj=E+di
eV=int32(*_u8(a,uint32(dj)))
eW=int32(*_u8(a,uint32(O+di)))
eX=eV^eW
*_u8(a,uint32(dj))=uint8(eX)
dk=2
dl=E+dk
eY=int32(*_u8(a,uint32(dl)))
eZ=int32(*_u8(a,uint32(O+dk)))
e0=eY^eZ
*_u8(a,uint32(dl))=uint8(e0)
dm=3
dn=E+dm
e1=int32(*_u8(a,uint32(dn)))
e2=int32(*_u8(a,uint32(O+dm)))
e3=e1^e2
*_u8(a,uint32(dn))=uint8(e3)
a3=N+4
if l5&1073741820!=a3{N=a3
goto b5
}
if dg==0{goto bZ
}
a4=a3
goto bX
b2:base.MemoryFill(m,f,int32(0),aY)
goto b3
bJ: *_i32(a,uint32(r)+16)=cU
*_i32(a,uint32(r)+12)=cS
a9=Fn17054(m,4)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
*_i32(a,uint32(r)+20)=a9
ba=Fn17054(m,4)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
*_i32(a,uint32(r)+24)=ba
if ba!=0{goto b6
}
dr=0
b7:if dr==0{goto b8
}
fA=Fn17049(m,a9,h,aA)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
if fA!=0{goto b9
}
ca:Fn17928(m)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
Fn17929(m,9121230,252,8473288)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
bc=0
Fn17930(m,53,786691,bc,bc)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
b=c
j=bc
k=t
l=g
n=f
o=h
p=d
q=e
goto b
b6:dr=a9
goto b7
b8:Fn17928(m)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
Fn17929(m,9121230,247,8473288)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
bb=0
Fn17930(m,53,524301,bb,bb)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
b=c
j=bb
k=t
l=g
n=f
o=h
p=d
q=e
goto b
cb:bd=0
ds=Fn17089(m,r+12,bd,24390556)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
if ds<0{goto cc
}
fL= *_i32(a,uint32(l2))
if uint32(fL)<uint32(ds){goto cd
}
dv=Fn17089(m,r+12,r+28,24390556)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
if dv<0{goto ce
}
*_i32(a,uint32(l2))=dv
b=c
j=1
k=t
l=g
n=f
o=h
p=d
q=e
goto b
b9:fC=Fn17049(m,ba,g,l5)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
if fC!=0{goto cb
}
goto ca
cc:Fn17928(m)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
Fn17929(m,9121230,259,8473288)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
dt=0
Fn17930(m,53,786691,dt,dt)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
b=c
j=bd
k=t
l=g
n=f
o=h
p=d
q=e
goto b
cd:Fn17928(m)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
Fn17929(m,9121230,264,8473288)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
du=0
Fn17930(m,53,107,du,du)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
b=c
j=bd
k=t
l=g
n=f
o=h
p=d
q=e
goto b
ce:Fn17928(m)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
Fn17929(m,9121230,270,8473288)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
be=0
Fn17930(m,53,786691,be,be)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
b=c
j=be
k=t
l=g
n=f
o=h
p=d
q=e
goto b
y:dw= *_i32(a,uint32(b)+36)
if dw!=0{goto cf
}
f2= *_i32(a,uint32(b)+24)
dx=f2-1
*_i32(a,uint32(b)+24)=dx
bf= *_i32(a,uint32(b)+32)
f3= *_i32(a,uint32(b)+20)
X= *_i32(a,uint32(f3+dx<<2))
if uint32(bf)<=uint32(X){goto m
}
dy= *_i32(a,uint32(b)+12)
Y=bf-X
*_i32(a,uint32(b)+12)=dy-Y
bg=1
bh=(dy-bg)&15
if Y&bg==0{bi=Y
bj=bh
goto n
}
dz=1
dA=Y-dz
if bh!=0{bi=dA
bj=bh-dz
goto n
}
f4= *_i32(a,uint32(b)+4)
f5= *_i32(a,uint32(f4)+320)
*_i32(a,uint32(b)+4)=f5
bi=dA
bj=15
n:if bf==X+bg{goto m
}
bk=bj
dB=bi
cg:if bk==0{goto ch
}
bl=bk-1
ci:if bl!=0{goto cj
}
f8= *_i32(a,uint32(b)+4)
f9= *_i32(a,uint32(f8)+320)
*_i32(a,uint32(b)+4)=f9
dC=15
ck:dD=dB-2
if dD!=0{bk=dC
dB=dD
goto cg
}
m: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=X
goto h
cf: *_i32(a,uint32(b)+36)=dw-1
goto h
ch:f6= *_i32(a,uint32(b)+4)
f7= *_i32(a,uint32(f6)+320)
*_i32(a,uint32(b)+4)=f7
bl=15
goto ci
cj:dC=bl-1
goto ck
}
func Fn25201(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,bI,b,ad,ae,af,bJ,ag,bK,ah,ai,bL,bM,bN,bO,bP int32
var bQ,E,aj,ak,bR,bS,bT,bU,al,am,an,s,ao,bV,ap,aq int32
var bW,bX,bY,ar,as,F,at,bZ,b0,au,av,G,b1,t,aw,H int32
var I,ax,b2,b3,b4,ay,az,aA,aB,b5,J,aC,b6,aD,aE,aF int32
var aG,b7,b8,aH,aI,K,b9,ca,cb,cc,o,u,cd,aJ,ce,cf int32
var cg,ch,ci,aK,aL,L,cj,v,p,e,ck,cl,cm,N,cn,co int32
var cp,aM,cq,aN,aO,O,P,aP,aQ,aR,aS,w,Q,aT,aU,R int32
var S,aV,aW,aX,aY,x,j,cr,cs,ct,cu,aZ,y,a0,T,a1 int32
var a2,cv,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,cw,cx int32
var cy,q,r,cz,U,V,z,f,d,g,k,n,cA,bf,bg,l int32
var bh,cB,cC,bi,cD,cE,bj,cF,cG,bk,cH,cI,bl,bm,bn,bo int32
var bp,A,cJ,cK,bq,br,cL,cM,cN,cO,cP,cQ,h,bs,W,bt int32
var bu,cR,cS,cT,cU,bv,X,bw,bx,Y,Z,by,bz,bA,bB,B int32
var cV,cW,aa,bC,bD,ab,ac,bE,bF,bG,bH,C,cX,cY,D,c int32
var cZ int64
_,_,_,_,_=bP,bT,cb,cf,cs
i=0
bI=m.G0
b=bI-272
m.G0=b
if l0==i{goto s
}
if l2==0{goto t
}
*_i32(a,uint32(l2))=0
switch l1{case 0:goto u
case 1:goto v
case 2:q=11
r=4
goto d
case 3:goto w
case 4:goto x
case 5:goto y
case 6:goto z
case 7:goto A
case 8:goto B
case 9:goto C
case 10:goto D
default:c=9
}
a:m.G0=b+272
return c
s:c=1
goto a
t:c=2
goto a
f: *_i32(a,uint32(l2))=D
c=0
goto a
E:c=6
goto a
e:c=30
goto a
c:k=Fn37997(m,f)
a=m.M
n=Fn25405(m,f,k)
a=m.M
cA=m.ExcPending
if cA!=0{goto b
}
bf=0
*_i32(a,uint32(l2))=bf
if n==bf{goto F
}
if base.B2i32(k==0)|(g^1)!=0{goto n
}
bg=k&3
if 4<=uint32(k){goto G
}
bo=n
H:bp=bg
A=bo
I:cJ=int32(*_u8(a,uint32(A)))
if cJ==43{goto J
}
K:bq=1
br=bp-bq
if br!=0{bp=br
A=A+bq
goto I
}
n:if d&64!=0{goto L
}
h=n
bs=k
M:if d&128!=0{goto N
}
bv=base.B2i32(l1==5)
if bv&int32(uint32(d&4096)>>12)!=0{goto O
}
if bv&int32(uint32(d&8192)>>13)==0{D=h
goto f
}
aa= *_i32(a,uint32(l0)+16)
bC=1
if aa==0{C=bC
goto h
}
bD=Fn37997(m,aa)
a=m.M
if bD==0{C=bC
goto h
}
ab=aa
ac=bD-1
P:bE=int32(*_i8(a,uint32(ab)))
bF=0
bG=base.B2i32(bF<=bE)
if bE<bF{C=bG
goto h
}
bH=1
if ac!=0{ab=ab+bH
ac=ac-bH
goto P
}
C=bG
h:if C==0{D=h
goto f
}
cX= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[cX].(func(*base.Module,int32))(m,h)
a=m.M
cY=m.ExcPending
if cY!=0{goto b
}
goto e
i:if z==0{c=V
goto a
}
f=z
d=U
g=i
goto c
d:cz= *_i32(a,uint32(l0+r))
U=l3
V=q
z=cz
goto i
w:q=12
r=8
goto d
u:bX= *_i32(a,uint32(l0)+32)
if bX==0{goto Q
}
F=9582957
R:at= *_i32(a,uint32(l0)+28)
if at!=0{goto S
}
T:b0=int32(*_u8(a,uint32(l0)+38))
if int32(uint32(b0&2)>>1)!=0{goto U
}
au=9844351
V:if int32(uint32(l3&16384)>>14)!=0{goto W
}
av=9844351
X:G=av
Y:b1=8947381
t= *_i32(a,uint32(l0))
if t==0{goto Z
}
aw=int32(*(*uint8)(unsafe.Add(a,_consts[105])))
if aw!=0{goto aa
}
aB=t
ab:b5=int32(*_u8(a,uint32(aB)))
J=base.B2i32(b5==0)
o:if J!=0{goto ac
}
b8= *_i32(a,uint32(l0)+16)
if b8==0{goto ad
}
aH= *_i32(a,uint32(l0)+12)
aI= *_i32(a,uint32(l0))
if aI!=0{K=aI
goto p
}
if l3&4!=0{K=8559508
goto p
}
c=10
goto a
C:ap= *_i32(a,uint32(l0)+32)
if ap!=0{goto ae
}
aq=17
if l3&16384==0{c=aq
goto a
}
bW=int32(*_u8(a,uint32(l0)+38))
if bW&4!=0{f=9844351
d=l3
g=i
goto c
}
c=aq
goto a
B:an=16
s= *_i32(a,uint32(l0)+28)
if s==0{c=an
goto a
}
ao=int32(uint32(l3&64)>>6)
if l3&16384!=0{goto af
}
bV=int32(*_u8(a,uint32(s)))
if bV!=0{f=s
d=l3
g=ao
goto c
}
c=an
goto a
A:al= *_i32(a,uint32(l0)+24)
if al!=0{goto ag
}
am=9440401
ah:f=am
d=l3
g=i
goto c
z:ag=l3& -65
bK=int32(*_u8(a,uint32(l0)+38))
if bK&1!=0{goto ai
}
E=15
if l3&1==0{c=E
goto a
}
aj= *_i32(a,uint32(l0))
if aj==0{c=E
goto a
}
ak=Fn24954(m,aj)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
if ak==0{c=E
goto a
}
bS=int32(*_u16(a,uint32(ak)+28))
*_i32(a,uint32(b))=bS
bT=Fn24725(m,b+192,7,8447544,b)
a=m.M
bU=m.ExcPending
if bU!=0{goto b
}
f=b+192
d=ag
g=i
goto c
D:q=18
r=20
goto d
y:q=14
r=16
goto d
x:q=13
r=12
goto d
v:ad=l3& -65
ae= *_i32(a,uint32(l0))
af=10
if l3&32768==0{goto aj
}
bJ=int32(*_u8(a,uint32(l0)+38))
if bJ&8==0{U=ad
V=af
z=ae
goto i
}
c=10
goto a
aj:U=ad
V=af
z=ae
goto i
ai:ah= *_i32(a,uint32(l0))
if ah==0{goto j
}
ai=Fn24954(m,ah)
a=m.M
bL=m.ExcPending
if bL!=0{goto b
}
if ai==0{goto j
}
if l3&2==0{goto j
}
bM=int32(*_u16(a,uint32(ai)+28))
bN=int32(*_u16(a,uint32(l0)+36))
if bM==bN{c=15
goto a
}
j:bO=int32(*_u16(a,uint32(l0)+36))
*_i32(a,uint32(b)+16)=bO
bP=Fn24725(m,b+192,7,8447544,b+16)
a=m.M
bQ=m.ExcPending
if bQ==0{f=b+192
d=ag
g=i
goto c
}
b:return 0
ag:am=al
goto ah
af:f=s
d=l3
g=ao
goto c
ae:f=ap
d=l3
g=i
goto c
Q:bY=int32(*_u8(a,uint32(l0)+38))
if int32(uint32(bY&4)>>2)!=0{goto ak
}
ar=9844351
al:if int32(uint32(l3&16384)>>14)!=0{goto am
}
as=9844351
an:F=as
goto R
ak:ar=9582957
goto al
am:as=ar
goto an
S:bZ=int32(*_u8(a,uint32(at)))
if bZ!=0{G=9335841
goto Y
}
goto T
U:au=9335841
goto V
W:av=au
goto X
Z:J=base.B2i32(b1|t==0)
goto o
aa:H=8947382
I=t
ax=aw
ao:b2=int32(*_u8(a,uint32(ax)+uint32(_consts[106])))
b3=int32(*_u8(a,uint32(I)))
b4=int32(*_u8(a,uint32(b3)+uint32(_consts[106])))
if b2!=b4{goto ap
}
ay=1
az=I+ay
aA=int32(*_u8(a,uint32(H)))
if aA!=0{H=H+ay
I=az
ax=aA
goto ao
}
aB=az
goto ab
ap:J=0
goto o
ac:aC= *_i32(a,uint32(l0)+28)
b6= *_i32(a,uint32(l0)+24)
aD= *_i32(a,uint32(l0)+32)
if aD!=0{goto aq
}
aE=9844351
ar: *_i32(a,uint32(b+176))=aE
*_i32(a,uint32(b)+172)=F
*_i32(a,uint32(b)+164)=G
*_i32(a,uint32(b)+160)=b6
if aC!=0{goto as
}
aF=9844351
at: *_i32(a,uint32(b)+168)=aF
aG=Fn24729(m,8605717,b+160)
a=m.M
b7=m.ExcPending
if b7!=0{goto b
}
if aG==0{goto au
}
*_i32(a,uint32(l2))=aG
c=0
goto a
aq:aE=aD
goto ar
as:aF=aC
goto at
au:c=7
goto a
ad:c=14
goto a
p:b9=int32(*_u8(a,uint32(l0)+38))
if b9&1!=0{goto av
}
o=0
aw:u=Fn24954(m,K)
a=m.M
cd=m.ExcPending
if cd!=0{goto b
}
if u!=0{goto ax
}
v=o
p=aH
ay:e= *_i32(a,uint32(l0)+16)
ck=int32(*_u8(a,uint32(e)))
if ck==91{goto az
}
if l3&128!=0{goto aA
}
if l3&4096==0{goto aB
}
aN=1
if e==0{w=aN
goto k
}
aO=Fn37997(m,e)
a=m.M
if aO==0{w=aN
goto k
}
O=e
P=aO-1
aC:aP=int32(*_i8(a,uint32(O)))
aQ=0
aR=base.B2i32(aQ<=aP)
if aP<aQ{w=aR
goto k
}
aS=1
if P!=0{O=O+aS
P=P-aS
goto aC
}
w=aR
k:if w==0{goto e
}
aD:j=0
g:if l3&32768!=0{goto aE
}
aF: *_i32(a,uint32(b)+96)=K
cs=Fn24725(m,b+208,45,9439196,b+96)
a=m.M
ct=m.ExcPending
if ct!=0{goto b
}
aG:if p!=0{goto aH
}
aZ=9844351
aI:y= *_i32(a,uint32(l0)+8)
if y!=0{goto aJ
}
a0=9844351
aK:T= *_i32(a,uint32(l0)+4)
if T|y|p!=0{goto aL
}
a1=9844351
aM:if T!=0{goto aN
}
a2=9844351
aO:if j==0{goto aP
}
a3=j
aQ:if p!=0{goto aR
}
a4=9844351
aS:if y!=0{goto aT
}
a5=9844351
aU:a6= *_i32(a,uint32(l0)+24)
a7= *_i32(a,uint32(l0)+28)
a8= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b+84))=F
*_i32(a,uint32(b+76))=G
if v!=0{goto aV
}
a9=9844351
aW: *_i32(a,uint32(b+68))=a9
if v!=0{goto aX
}
ba=9844351
aY: *_i32(a,uint32(b- -64))=ba
*_i32(a,uint32(b+60))=a3
*_i32(a,uint32(b+56))=a1
*_i32(a,uint32(b+52))=a4
*_i32(a,uint32(b+48))=aZ
if a8!=0{goto aZ
}
bb=9844351
a0: *_i32(a,uint32(b+88))=bb
if a7!=0{goto a1
}
bc=9844351
a2: *_i32(a,uint32(b+80))=bc
if a6!=0{goto a3
}
bd=9440401
a4: *_i32(a,uint32(b+72))=bd
*_i32(a,uint32(b)+44)=a5
*_i32(a,uint32(b)+40)=a0
*_i32(a,uint32(b)+36)=a2
*_i32(a,uint32(b)+32)=b+208
be=Fn24729(m,8605585,b+32)
a=m.M
cw=m.ExcPending
if cw!=0{goto b
}
cx= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[cx].(func(*base.Module,int32))(m,j)
a=m.M
cy=m.ExcPending
if cy!=0{goto b
}
if be!=0{goto a5
}
a6:c=7
goto a
av:ca=int32(*_u16(a,uint32(l0)+36))
*_i32(a,uint32(b)+144)=ca
cb=Fn24725(m,b+264,7,8447544,b+144)
a=m.M
cc=m.ExcPending
if cc!=0{goto b
}
o=b+264
goto aw
ax:aJ=int32(*_u8(a,uint32(l0)+38))
if l3&1==0{goto q
}
if aJ&1!=0{goto q
}
ce=int32(*_u16(a,uint32(u)+28))
*_i32(a,uint32(b)+128)=ce
cf=Fn24725(m,b+264,7,8447544,b+128)
a=m.M
cg=m.ExcPending
if cg!=0{goto b
}
L=b+264
r:cj= *_i32(a,uint32(u)+24)
v=L
p=cj<<21>>31&aH
goto ay
q:if aJ&1==0{L=o
goto r
}
ch=int32(*_u16(a,uint32(u)+28))
ci=int32(*_u16(a,uint32(l0)+36))
if ch!=ci{goto a7
}
aK=0
a8:if l3&2!=0{goto a9
}
aL=o
ba:L=aL
goto r
a7:aK=o
goto a8
a9:aL=aK
goto ba
a5: *_i32(a,uint32(l2))=be
c=0
goto a
aB:Q=0
if l3&8192==Q{j=Q
goto g
}
aT=1
if e==0{x=aT
goto l
}
aU=Fn37997(m,e)
a=m.M
if aU==0{x=aT
goto l
}
R=e
S=aU-1
bb:aV=int32(*_i8(a,uint32(R)))
aW=0
aX=base.B2i32(aW<=aV)
if aV<aW{x=aX
goto l
}
aY=1
if S!=0{R=R+aY
S=S-aY
goto bb
}
x=aX
l:if x!=0{goto e
}
j=Q
goto g
az:cl= *_i32(a,uint32(l0)+20)
if cl==0{goto aD
}
cm=Fn37997(m,e)
a=m.M
N=b+192
*_i32(a,uint32(N)+12)=8000000
*_i32(a,uint32(N)+8)=0
*_i64(a,uint32(N))=0
cZ= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+116)=cZ
*_i32(a,uint32(b)+112)=cm-1
cn=Fn25396(m,b+192,9159007,b+112)
a=m.M
co=m.ExcPending
if co!=0{goto b
}
if cn!=0{goto a6
}
cp= *_i32(a,uint32(b+192))
j=cp
goto g
aA:aM=Fn24526(m,e,0)
a=m.M
cq=m.ExcPending
if cq!=0{goto b
}
if aM!=0{j=aM
goto g
}
c=7
goto a
bc:cu=0
*_u8(a,uint32(b)+208)=uint8(cu)
goto aG
aE:cr=int32(*_u8(a,uint32(l0)+38))
if cr&8!=0{goto bc
}
goto aF
aH:aZ=9360477
goto aI
aJ:a0=9362624
goto aK
aL:a1=9332731
goto aM
aN:a2=T
goto aO
aP:cv= *_i32(a,uint32(l0)+16)
a3=cv
goto aQ
aR:a4=p
goto aS
aT:a5=y
goto aU
aV:a9=v
goto aW
aX:ba=9362624
goto aY
aZ:bb=a8
goto a0
a1:bc=a7
goto a2
a3:bd=a6
goto a4
F:c=7
goto a
G:l=n
bh=k& -4
bd:cB=int32(*_u8(a,uint32(l)))
if cB==43{goto be
}
bf:bi=l+1
cD=int32(*_u8(a,uint32(bi)))
if cD==43{goto bg
}
bh:bj=l+2
cF=int32(*_u8(a,uint32(bj)))
if cF==43{goto bi
}
bj:bk=l+3
cH=int32(*_u8(a,uint32(bk)))
if cH==43{goto bk
}
bl:bl=4
bm=l+bl
bn=bh-bl
if bn!=0{l=bm
bh=bn
goto bd
}
if bg==0{goto n
}
bo=bm
goto H
be:cC=32
*_u8(a,uint32(l))=uint8(cC)
goto bf
bg:cE=32
*_u8(a,uint32(bi))=uint8(cE)
goto bh
bi:cG=32
*_u8(a,uint32(bj))=uint8(cG)
goto bj
bk:cI=32
*_u8(a,uint32(bk))=uint8(cI)
goto bl
J:cK=32
*_u8(a,uint32(A))=uint8(cK)
goto K
L:cL=Fn24527(m,n,k,b+208,b+264,3)
a=m.M
cM=m.ExcPending
if cM!=0{goto b
}
cN= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[cN].(func(*base.Module,int32))(m,n)
a=m.M
cO=m.ExcPending
if cO!=0{goto b
}
if cL!=0{goto E
}
cP= *_i32(a,uint32(b)+264)
cQ= *_i32(a,uint32(b)+208)
h=cQ
bs=cP
goto M
N:W=b+208
*_i32(a,uint32(W)+12)=8000000
*_i32(a,uint32(W)+8)=0
*_i64(a,uint32(W))=0
if l1==8{goto bm
}
bt=2
bn:bu=Fn25202(m,b+208,h,bs,1,bt)
a=m.M
cR=m.ExcPending
if cR!=0{goto b
}
cS= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[cS].(func(*base.Module,int32))(m,h)
a=m.M
cT=m.ExcPending
if cT!=0{goto b
}
if bu!=0{c=bu
goto a
}
cU= *_i32(a,uint32(b+208))
D=cU
goto f
bm:bt=4
goto bn
O:X= *_i32(a,uint32(l0)+16)
bw=1
if X==0{B=bw
goto m
}
bx=Fn37997(m,X)
a=m.M
if bx==0{B=bw
goto m
}
Y=X
Z=bx-1
bo:by=int32(*_i8(a,uint32(Y)))
bz=0
bA=base.B2i32(bz<=by)
if by<bz{B=bA
goto m
}
bB=1
if Z!=0{Y=Y+bB
Z=Z-bB
goto bo
}
B=bA
m:if B!=0{D=h
goto f
}
cV= *(*int32)(unsafe.Add(a,_consts[104]))
m.T0[cV].(func(*base.Module,int32))(m,h)
a=m.M
cW=m.ExcPending
if cW!=0{goto b
}
goto e
goto e
}
func Fn25401(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,bc,d,ad,aG,C,aH,ae,D,p,q,y,aI,aJ,E,aK int32
var af,ag,ah,ai,F,aj,aL,bd,G,be,aM,c,ak,j,e,aN int32
var aO,g,f,bf,al,H,aP,bg,am,I,aQ,bh,an,J,aR,bi int32
var aS,ao,ap,aT,K,z,bj,aq,L,bk,ar,N,bl,as,O,bm int32
var aU,at,aV,P,Q,r,s,t,bn,aW,aX,h,i,k,A,bo int32
var au,aY,av,aZ,u,v,R,S,T,a0,U,a1,V,aw,ax,W int32
var ay,az,a2,bp,l,X,w,B,bq,n,x,aA,a3,aB,Y,Z int32
var aa,a4,a5,br,ab,a6,bs,a7,bt,a8,bu,aC,aD,aE,a9,ac int32
var bv,bw,aF,ba,b int32
var bb,bx,by int64
o=0
bc=m.G0
d=bc-16
m.G0=d
switch l0-1{case 0:goto q
case 1:goto r
default:b= -1
}
a:m.G0=d+16
return b
r:bb=0
*_i64(a,uint32(d)+8)=bb
*_i64(a,uint32(d))=bb
G=int32(*_u8(a,uint32(l1)))
if G==0{b=G
goto a
}
if G==58{goto s
}
aM=l1
t:c=aM
ak=G
j=o
e=o
u:aN=255
aO=ak&aN
g=j+d
if uint32((ak-48)&aN)<10{goto k
}
f=0
switch aO-46{case 0:h=f
i=c
k=e
goto b
default:b=f
goto a
case 12:goto v
case 19,20,21,22,23,24,51,52,53,54,55,56:goto k
}
q:ad=0
*_u8(a,uint32(d))=uint8(ad)
aG=int32(*_u8(a,uint32(l1)))
if aG==ad{b=ad
goto a
}
C=aG
aH=o
ae=l1+1
D=o
p=d
q=o
w:if uint32((C-48)&255)<=9{goto x
}
af=0
if C&255!=46{b=af
goto a
}
if D==0{b=af
goto a
}
if q==4{b=af
goto a
}
ag=0
*_u8(a,uint32(p)+1)=uint8(ag)
ah=ag
ai=p+1
F=q
aj=ag
l:aL=int32(*_u8(a,uint32(ae)))
if aL!=0{C=aL
aH=ah
ae=ae+1
D=aj
p=ai
q=F
goto w
}
if F<4{b=0
goto a
}
bd= *_i32(a,uint32(d))
*_i32(a,uint32(l2))=bd
b=1
goto a
x:y=0
aI=aH&255
if base.B2i32(aI==y)&base.B2i32(D!=y)!=0{b=y
goto a
}
aJ=255
E=aI*10+C&aJ-48
if uint32(aJ)<uint32(E){b=y
goto a
}
*_u8(a,uint32(p))=uint8(E)
if D!=0{ah=E
ai=p
F=q
aj=1
goto l
}
if 3<q{b=y
goto a
}
aK=1
ah=E
ai=p
F=q+aK
aj=aK
goto l
g:bx= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l2)+8)=bx
by= *_i64(a,uint32(d))
*_i64(a,uint32(l2))=by
b=1
goto a
d:b=0
goto a
s:be=int32(*_u8(a,uint32(l1)+1))
if be!=58{goto d
}
aM=l1+1
goto t
h:if x!=0{goto y
}
if n==16{goto g
}
goto d
z:n=j
x=j+d
goto h
e:if 14<uint32(j){goto d
}
bq=int32(uint32(w)>>8)
*_u8(a,uint32(g))=uint8(bq)
*_u8(a,uint32(g+1))=uint8(w)
n=j+2
x=B
goto h
i:w=X
B=g
goto e
b:if 12<uint32(j){b=h
goto a
}
A=0
bo=m.G0
au=bo-16
*_u8(a,uint32(au)+12)=uint8(A)
aY=int32(*_u8(a,uint32(i)))
if aY==A{l=A
goto c
}
av=i+1
aZ=A
u=A
v=au+12
R=o
S=aY
A:if uint32((S-48)&255)<=9{goto B
}
V=0
if R==V{l=V
goto c
}
if S!=46{l=V
goto c
}
if u==4{l=V
goto c
}
aw=0
*_u8(a,uint32(v)+1)=uint8(aw)
ax=aw
W=u
ay=v+1
az=aw
m:a2=int32(*_u8(a,uint32(av)))
if a2!=0{av=av+1
aZ=ax
u=W
v=ay
R=az
S=a2
goto A
}
if W<4{l=0
goto c
}
bp= *_i32(a,uint32(au)+12)
*_i32(a,uint32(g))=bp
l=1
c:if l==0{b=h
goto a
}
n=j+4
x=k
goto h
C:if aV!=46{b=f
goto a
}
h=f
i=z
k=g
goto b
f:if 14<uint32(j){goto d
}
bn=int32(uint32(r)>>8)
*_u8(a,uint32(g))=uint8(bn)
*_u8(a,uint32(g+1))=uint8(r)
aW=j+2
aX=int32(*_u8(a,uint32(s)))
if aX!=0{c=s
ak=aX
j=aW
e=t
goto u
}
n=aW
x=t
goto h
v:if e!=0{b=f
goto a
}
K=int32(*_u8(a,uint32(c)+1))
if K==0{goto z
}
z=c+1
if uint32((K-48)&255)<10{goto n
}
switch K&255-46{case 0:h=f
i=z
k=g
goto b
default:b=f
goto a
case 19,20,21,22,23,24,51,52,53,54,55,56:goto n
}
k:bf=int32(*_u8(a,uint32(aO)+uint32(_consts[107])))
al=bf&15
H=int32(*_u8(a,uint32(c)+1))
if H==0{w=al
B=e
goto e
}
if uint32((H-48)&255)<10{goto D
}
aP=0
switch H&255-46{case 0:h=aP
i=c
k=e
goto b
default:b=aP
goto a
case 12:r=al
s=c+2
t=e
goto f
case 19,20,21,22,23,24,51,52,53,54,55,56:}
D:bg=int32(*_u8(a,uint32(H)+uint32(_consts[107])))
am=bg&15|al<<4
I=int32(*_u8(a,uint32(c)+2))
if I==0{w=am
B=e
goto e
}
if uint32((I-48)&255)<10{goto E
}
aQ=0
switch I&255-46{case 0:h=aQ
i=c
k=e
goto b
default:b=aQ
goto a
case 12:r=am
s=c+3
t=e
goto f
case 19,20,21,22,23,24,51,52,53,54,55,56:}
E:bh=int32(*_u8(a,uint32(I)+uint32(_consts[107])))
an=bh&15|am<<4
J=int32(*_u8(a,uint32(c)+3))
if J==0{w=an
B=e
goto e
}
if uint32((J-48)&255)<10{goto F
}
aR=0
switch J&255-46{case 0:h=aR
i=c
k=e
goto b
default:b=aR
goto a
case 12:r=an
s=c+4
t=e
goto f
case 19,20,21,22,23,24,51,52,53,54,55,56:}
F:bi=int32(*_u8(a,uint32(J)+uint32(_consts[107])))
aS=bi&15|an<<4
ao=int32(*_u8(a,uint32(c)+4))
if ao==0{w=aS
B=e
goto e
}
ap=0
if uint32((ao-48)&255)<10{b=ap
goto a
}
aT=ao&255
if aT==58{goto G
}
if aT==46{h=ap
i=c
k=e
goto b
}
b=ap
goto a
G:r=aS
s=c+5
t=e
goto f
n:bj=int32(*_u8(a,uint32(K)+uint32(_consts[107])))
aq=bj&15
L=int32(*_u8(a,uint32(c)+2))
if L==0{X=aq
goto i
}
if uint32((L-48)&255)<10{goto o
}
switch L&255-46{case 0:h=f
i=z
k=g
goto b
default:b=f
goto a
case 12:goto H
case 19,20,21,22,23,24,51,52,53,54,55,56:goto o
}
j:r=P
s=Q
t=g
goto f
H:P=aq
Q=c+3
goto j
o:bk=int32(*_u8(a,uint32(L)+uint32(_consts[107])))
ar=bk&15|aq<<4
N=int32(*_u8(a,uint32(c)+3))
if N==0{X=ar
goto i
}
if uint32((N-48)&255)<10{goto I
}
switch N&255-46{case 0:h=f
i=z
k=g
goto b
default:b=f
goto a
case 12:goto J
case 19,20,21,22,23,24,51,52,53,54,55,56:}
I:bl=int32(*_u8(a,uint32(N)+uint32(_consts[107])))
as=bl&15|ar<<4
O=int32(*_u8(a,uint32(c)+4))
if O==0{X=as
goto i
}
if uint32((O-48)&255)<10{goto p
}
switch O&255-46{case 0:h=f
i=z
k=g
goto b
default:b=f
goto a
case 12:goto K
case 19,20,21,22,23,24,51,52,53,54,55,56:goto p
}
J:P=ar
Q=c+4
goto j
p:bm=int32(*_u8(a,uint32(O)+uint32(_consts[107])))
aU=bm&15|as<<4
at=int32(*_u8(a,uint32(c)+5))
if at==0{X=aU
goto i
}
if uint32((at-48)&255)<10{b=f
goto a
}
aV=at&255
if aV!=58{goto C
}
P=aU
Q=c+6
goto j
K:P=as
Q=c+5
goto j
B:T=0
a0=aZ&255
if R&base.B2i32(a0==T)!=0{l=T
goto c
}
U=S+a0*10-48
if 255<uint32(U){l=T
goto c
}
*_u8(a,uint32(v))=uint8(U)
if R!=0{ax=U
W=u
ay=v
az=1
goto m
}
if 3<u{l=T
goto c
}
a1=1
ax=U
W=u+a1
ay=v
az=a1
goto m
y:if n==16{goto d
}
aA=n+d-x
if aA<=0{goto g
}
a3=aA&3
aB=n+d
if uint32(x-aB)<=4294967292{goto L
}
aD=1
M:aE=d-aD+16
a9=a3
ac=aB-aD
N:bv=int32(*_u8(a,uint32(ac)))
*_u8(a,uint32(aE))=uint8(bv)
bw=0
*_u8(a,uint32(ac))=uint8(bw)
aF=1
ba=a9-aF
if ba!=0{aE=aE-aF
a9=ba
ac=ac-aF
goto N
}
goto g
L:Y= -1
O:Z=Y+d
aa=Y+(aB-4)
a4=4
a5=aa+a4
br=int32(*_u8(a,uint32(a5)))
*_u8(a,uint32(Z+16))=uint8(br)
ab=0
*_u8(a,uint32(a5))=uint8(ab)
a6=aa+3
bs=int32(*_u8(a,uint32(a6)))
*_u8(a,uint32(Z+15))=uint8(bs)
*_u8(a,uint32(a6))=uint8(ab)
a7=aa+2
bt=int32(*_u8(a,uint32(a7)))
*_u8(a,uint32(Z+14))=uint8(bt)
*_u8(a,uint32(a7))=uint8(ab)
a8=aa+1
bu=int32(*_u8(a,uint32(a8)))
*_u8(a,uint32(Z+13))=uint8(bu)
*_u8(a,uint32(a8))=uint8(ab)
aC=Y-a4
if aA&2147483644+aC!= -1{Y=aC
goto O
}
if a3==0{goto g
}
aD=0-aC
goto M
}
func Fn29324(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32){a:=m.M
var bl,c5,b,z,K,c6,c,bm,c7,bn,bo,bp,c8,bq,br,bs int32
var bt,c9,da,h,bu,L,bv,ai,aj,r,ak,al,bw,bx,by,bz int32
var bA,bB,am,an,bC,ao,ap,bD,bE,bF,db,bG,dc,aq,N,dd int32
var bH,bI,ar,as,at,de,au,av,aw,O,bJ,bK,bL,ax,ay,bM int32
var az,aA,df,bN,dg,aB,P,aC,dh,di,i,n,o,dj,dk,dl int32
var dm,bO,dn,do,bP,s,A,bQ,dp,e,bR,bS,bT,bU,aD,bV int32
var bW,aE,aF,aG,aH,aI,Q,aJ,R,S,B,bX,bY,bZ,b0,b1 int32
var b2,b3,aK,aL,aM,aN,aO,T,aP,U,V,C,b4,b5,t,u int32
var p,v,dq,dr,b6,aQ,b7,ds,aR,D,aS,b8,dt,aT,b9,ca int32
var cb,aU,cc,W,X,cd,d,E,w,aV,ce,Y,Z,du,cf,dv int32
var cg,aW,ch,ci,cj,F,aX,ck,aa,cl,aY,ab,aZ,cm,cn,dw int32
var G,co,a0,ac,cp,ad,a1,a2,cq,cr,dx,a3,a4,a5,cs,f int32
var ct,a6,cu,cv,cw,g,ae,cx,x,q,a7,cy,af,a8,dy,H int32
var cz,cA,dz,dA,ag,a9,dB,ba,I,dC,cB,j,cC,cD,cE,cF int32
var k,dD,bb,cG,bc,cH,cI,bd,be,cJ,cK,dE,dF,cL,l,dG int32
var bf,cM,bg,cN,cO,bh,bi,cP,cQ,dH,dI,cR,cS,y,cT,cU int32
var dJ,dK,cV,dL,dM,dN,bj,dO,cW,cX,dP,dQ,cY,dR,dS,bk int32
var cZ,ah,c0,J,dT,dU,dV,c1 int32
var dW,dX,dY,c2,c3,c4 int64
_,_,_,_,_,_=dE,dH,dJ,dL,dP,dR
bl=0
c5=m.G0
b=c5-17520
m.G0=b
z= *_i32(a,uint32(l1)+24)
K= *_i32(a,uint32(l1)+40)
c6= *_i32(a,uint32(l1)+uint32(_consts[108]))
c= *_i32(a,uint32(c6))
bm=l1+224
c7= *_i32(a,uint32(bm)+24)
bn= *_i32(a,uint32(l1)+uint32(_consts[109]))
bo= *_i32(a,uint32(l1)+uint32(_consts[110]))
bp=int32(*_u8(a,uint32(l2)+uint32(_consts[111])))
c8= *_i32(a,uint32(bm)+20)
bq=0
*_i32(a,uint32(b)+uint32(_consts[112]))=bq+int32(uint32(bp)>>(uint(c8)%32))
br=int32(*_u8(a,uint32(l2)+uint32(_consts[113])))
bs=0
*_i32(a,uint32(b)+uint32(_consts[114]))=bs+int32(uint32(br)>>(uint(c7)%32))
bt=l1+240
if b+17508!=0{goto o
}
p:if b+17504!=0{goto q
}
r:h= *_i32(a,uint32(l0)+uint32(_consts[115]))
bu= *_i32(a,uint32(l0)+uint32(_consts[116]))
L= *_i32(a,uint32(bu)+72)
bv=int32(*_u8(a,uint32(bu)+76))
*_i32(a,uint32(b)+1096)=0
if bv!=0{goto s
}
au= *_i32(a,uint32(b)+uint32(_consts[117]))
av= *_i32(a,uint32(b)+uint32(_consts[118]))
aw=b+1104
O=0
base.MemoryFill(m,aw,O,int32(1024))
if O<au{goto t
}
bJ=O
u:bK=0
if bK<av{goto v
}
bL=bK
w:ax=z
ay=O
x:if ay==bJ{goto y
}
az=bL
aA=ax
z:if az!=0{goto A
}
ax=ax+K
ay=ay+1
goto x
o:c9= *_i32(a,uint32(bt)+8)
*_i32(a,uint32(b)+uint32(_consts[117]))=(bn&(bn>>31)>>3+br)>>(uint(c9)%32)+bs
goto p
q:da= *_i32(a,uint32(bt)+4)
*_i32(a,uint32(b)+uint32(_consts[118]))=(bo&(bo>>31)>>3+bp)>>(uint(da)%32)+bq
goto r
e:o= *_i32(a,uint32(l1)+uint32(_consts[119]))
dj= *_i32(a,uint32(l0)+uint32(_consts[120]))
if dj==0{s=o
goto c
}
dk=int32(*_u8(a,uint32(l0)+uint32(_consts[121])))
if dk!=1{s=o
goto c
}
dl= *_i32(a,uint32(l0)+uint32(_consts[122]))
if dl==0{s=o
goto c
}
dm= *_i32(a,uint32(l1)+uint32(_consts[123]))
if uint32(dm)<51{s=o
goto c
}
bO=int32(*_u8(a,uint32(l1)+uint32(_consts[124])))
if bO!=0{goto f
}
dn=int32(*_u8(a,uint32(l1)+uint32(_consts[125])))
if dn!=0{goto f
}
s=o+20
c:A= *_i32(a,uint32(l1)+352)
bQ= *_i32(a,uint32(b)+1096)
if bQ<2{goto b
}
if s<bQ{goto b
}
dp= *_i32(a,uint32(l1)+uint32(_consts[126]))
e=dp+4096
if bv!=0{goto B
}
bZ=0
if bZ<n{goto C
}
b0=bZ
D:b1=0
if b1<i{goto E
}
b2=b1
F:b3=int32(*_u8(a,uint32(z)))
aK=z
aL=b3
aM=b3
aN=bl
aO=e
G:if aN==b0{t=aL
u=aM
goto g
}
T=0
aP=aO
U=aL
V=aM
H:if T==b2{goto I
}
C=int32(*_u8(a,uint32(T+aK)))
*_u16(a,uint32(aP))=uint16(C)
if C<U{goto J
}
b4=C
K:if V<C{goto L
}
b5=C
M:T=T+1
aP=aP+2
U=b4
V=b5
goto H
s:ai= *_i32(a,uint32(b)+uint32(_consts[117]))
aj= *_i32(a,uint32(b)+uint32(_consts[118]))
r=b+1104
ak=b- -64
al=0
base.MemoryFill(m,ak,al,int32(1024))
if r==al{goto h
}
bw=int32(4)<<(uint(L)%32)
if bw==0{goto h
}
base.MemoryFill(m,r,int32(0),bw)
h:bx=int32(1)<<(uint(L)%32)
by=0
if by<ai{goto N
}
bz=by
O:bA=0
if bA<aj{goto P
}
bB=bA
Q:am=al
an=z<<1
R:if am==bz{goto S
}
ao=an
ap=bB
T:if ap!=0{goto U
}
am=am+1
an=an+K<<1
goto R
V:i=aj
n=ai
goto e
N:bz=ai
goto O
P:bB=aj
goto Q
W:aq=bC
N=bC
X:if base.B2i32(N==1024)==0{goto Y
}
*_i32(a,uint32(b+1096))=aq
if r!=0{goto Z
}
aa:goto V
S:bC=0
goto W
U:bD=int32(*_u16(a,uint32(ao)))
bE=int32(uint32(bD)>>(uint(L-8)%32))
if 255<uint32(bE){goto i
}
bF=ak+bE<<2
db= *_i32(a,uint32(bF))
*_i32(a,uint32(bF))=db+1
if r==0{goto i
}
bG=r+bD<<2
dc= *_i32(a,uint32(bG))
*_i32(a,uint32(bG))=dc+1
i:ao=ao+2
ap=ap-1
goto T
Y:dd= *_i32(a,uint32(N+ak))
aq=aq+base.B2i32(dd!=0)
N=N+4
goto X
Z:bH=0
if bH<bx{goto ab
}
bI=bH
ac:ar=0
as=bI
at=r
ad:if as!=0{goto ae
}
*_i32(a,uint32(b+1100))=ar
goto aa
ab:bI=bx
goto ac
ae:de= *_i32(a,uint32(at))
ar=ar+base.B2i32(de!=0)
as=as-1
at=at+4
goto ad
af:di= *_i32(a,uint32(b)+1100)
*_i32(a,uint32(b)+1096)=di
i=av
n=au
goto e
t:bJ=au
goto u
v:bL=av
goto w
ag:P=bM
aC=bM
ah:if base.B2i32(P==1024)==0{goto ai
}
*_i32(a,uint32(b+1100))=aC
goto af
y:bM=0
goto ag
A:df=int32(*_u8(a,uint32(aA)))
bN=aw+df<<2
dg= *_i32(a,uint32(bN))
aB=1
*_i32(a,uint32(bN))=dg+aB
az=az-aB
aA=aA+aB
goto z
ai:dh= *_i32(a,uint32(P+aw))
P=P+4
aC=aC+base.B2i32(dh!=0)
goto ah
f:dW= *_i64(a,uint32(l1)+uint32(_consts[127]))
dX=int64(*_u8(a,uint32(l2)+uint32(_consts[128])))
dY=int64(*_u8(a,uint32(l2)+uint32(_consts[129])))
c2=dW>>(uint(dX+dY)%64)
if bO!=0{goto aj
}
c3=c2
ak:if c3<8000{goto al
}
bP=o
am:s=bP
goto c
aj:do=int32(*_u8(a,uint32(l1)+uint32(_consts[125])))
c3=c2>>(uint(base.I64_extend_i32_u(base.B2i32(do!=0)))%64)
goto ak
al:bP=o+20
goto am
b:dT=int32(*_u8(a,uint32(l4)+130))
if dT==0{goto j
}
dU= *_i32(a,uint32(b)+uint32(_consts[114]))
dV= *_i32(a,uint32(b)+uint32(_consts[112]))
c1=dU*dV
if c1==0{goto j
}
base.MemoryCopy(m,A,l5,c1)
j:base.MemoryCopy(m,c,l4,int32(160))
m.G0=b+17520
return
g:p=0
*_u8(a,uint32(c)+79)=uint8(p)
*_u8(a,uint32(c)+2)=uint8(p)
v=b+32
dq= *_i32(a,uint32(l1)+uint32(_consts[130]))
if(p-dq)&504==p{goto an
}
b6= *_i32(a,uint32(l1)+uint32(_consts[131]))
aQ= *_i32(a,uint32(l1)+uint32(_consts[132]))
if aQ!=0{goto ao
}
b7=b6
ap:aR=p
D=b7
aS=0
aq:b8=0
if D!=0{goto ar
}
aT=p
as:if aS|aT==0{f=b8
goto k
}
b9=82
ca=0
cb=b8
aU=ca
cc=aS
W=aT
X=ca
at:cd=1
d=cb
E=aU
w=cc
aV=aR+b9+aU<<(uint(cd)%32)
au:if W!=0{goto av
}
ce=0
aw:if ce==0{goto ax
}
Y=int32(*_u16(a,uint32(D+b9+X<<(uint(cd)%32))))
Z=int32(*_u16(a,uint32(aV)))
if uint32(Y)<uint32(Z){goto ay
}
if 0<d{goto az
}
aA:cg=1
*_u16(a,uint32(v+d<<(uint(cg)%32)))=uint16(Z)
aW=d+cg
aB:ch=1
ci=w-ch
cj=E+ch
if Z!=Y{d=aW
E=cj
w=ci
aV=aV+2
goto au
}
a3=aW
a4=cj
a5=ci
l:cs=1
cb=a3
aU=a4
cc=a5
W=W-cs
X=X+cs
goto at
B:bR=0
if bR<n{goto aC
}
bS=bR
aD:bT=0
if bT<i{goto aE
}
bU=bT
aF:aD=1
bV=z<<(uint(aD)%32)
bW=int32(*_u16(a,uint32(bV)))
aE=bV
aF=bW
aG=bW
aH=bl
aI=e
aG:if aH==bS{t=aF
u=aG
goto g
}
Q=0
aJ=bU
R=aF
S=aG
aH:if aJ!=0{goto aI
}
aE=aE+K<<(uint(aD)%32)
aF=R
aG=S
aH=aH+1
aI=aI+i<<(uint(aD)%32)
goto aG
aC:bS=n
goto aD
aE:bU=i
goto aF
aI:B=int32(*_u16(a,uint32(Q+aE)))
*_u16(a,uint32(Q+aI))=uint16(B)
if B<R{goto aJ
}
bX=B
aK:if S<B{goto aL
}
bY=B
aM:Q=Q+2
aJ=aJ-1
R=bX
S=bY
goto aH
aJ:bX=R
goto aK
aL:bY=S
goto aM
C:b0=n
goto D
E:b2=i
goto F
I:aK=aK+K
aL=U
aM=V
aN=aN+1
aO=aO+i<<1
goto G
J:b4=U
goto K
L:b5=V
goto M
aN:c4=0
*_i64(a,uint32(b)+24)=c4
*_i64(a,uint32(b)+16)=c4
ct= *_i32(a,uint32(b)+1100)
a6=0
base.MemoryFill(m,b- -64,a6,int32(64))
cu=int32(1)<<(uint(L)%32)
if a6<cu{goto aO
}
cv=a6
aP:cw=8
if cw<=ct{goto aQ
}
g=ct
aR:ae=g-1
cx=3
x=0
q=p
aS:if x==cv{goto aT
}
H= *_i32(a,uint32(b+1104+x<<2))
if H<=0{J=q
goto d
}
if q<g{goto aU
}
dA= *_i32(a,uint32(b- -64+ae<<(uint(cx)%32))+4)
if H<=dA{J=q
goto d
}
ag=ae
a9=g<<(uint(cx)%32)+b+52
aV:if ag<=0{goto aW
}
dB= *_i32(a,uint32(a9))
if H<=dB{bk=ag
goto m
}
ag=ag-1
a9=a9-8
goto aV
ao:ds=int32(*_u8(a,uint32(aQ+0)+130))
aR=aQ
D=b6
aS=ds
goto aq
an:dr= *_i32(a,uint32(l1)+uint32(_consts[131]))
b7=dr
goto ap
ar:dt=int32(*_u8(a,uint32(D+0)+130))
aT=dt
goto as
k:goto aN
ax:F=d
aX=E
ck=w
aX:aa=1
cl=v+F<<(uint(aa)%32)
aY=aR+82+aX<<(uint(aa)%32)
ab=ck-aa
aZ=aX+aa
aY:if ab+1<=0{goto aZ
}
cm=int32(*_u16(a,uint32(aY)))
if 0<F{goto a0
}
a1: *_u16(a,uint32(cl))=uint16(cm)
F=F+1
aX=aZ
ck=ab
goto aX
av:ce=w
goto aw
ay:if 0<d{goto a2
}
a3:cf=1
*_u16(a,uint32(v+d<<(uint(cf)%32)))=uint16(Y)
a3=d+cf
a4=E
a5=w
goto l
a2:du=int32(*_u16(a,uint32(v+d<<1-2)))
if Y==du{a3=d
a4=E
a5=w
goto l
}
goto a3
az:dv=int32(*_u16(a,uint32(v+d<<1-2)))
if Z==dv{aW=d
goto aB
}
goto aA
aZ:G=F
co=W
a0=X
a4:ac=1
cp=v+G<<(uint(ac)%32)
ad=co-ac
a1=D+82+a0<<(uint(ac)%32)
a2=a0+ac
a5:if ad+1<=0{f=G
goto k
}
cq=int32(*_u16(a,uint32(a1)))
if 0<G{goto a6
}
a7: *_u16(a,uint32(cp))=uint16(cq)
G=G+1
co=ad
a0=a2
goto a4
a0:cn=1
dw=int32(*_u16(a,uint32(cl-2)))
if dw==cm&65535{aY=aY+2
ab=ab-cn
aZ=aZ+cn
goto aY
}
goto a1
a6:cr=1
dx=int32(*_u16(a,uint32(cp-2)))
if dx==cq&65535{ad=ad-cr
a1=a1+2
a2=a2+cr
goto a5
}
goto a7
aO:cv=cu
goto aP
aQ:g=cw
goto aR
d:x=x+1
q=J
goto aS
m:cZ=3
ah=b- -64+bk<<(uint(cZ)%32)
c0=(g+(bk^ -1))<<(uint(cZ)%32)
if c0!=0{goto a8
}
a9: *_i32(a,uint32(ah)+4)=H
*_i32(a,uint32(ah))=x
J=q
goto d
ba:ba= *_i32(a,uint32(l0)+uint32(_consts[133]))
I= *_i32(a,uint32(b)+1100)
dC= *_i32(a,uint32(l0)+uint32(_consts[134]))
if dC!=1{goto n
}
if I<3{goto n
}
cB=8
if uint32(cB)<=uint32(I){goto bb
}
j=I
bc:cC=int32(*_u8(a,uint32(j)+uint32(_consts[135])))
cD=j+1
cE=int32(*_u8(a,uint32(j)+uint32(_consts[136])))
cF=base.B2i32(ba!=0)
k=Fn29327(m,l0,l1,c,l2,l3,e,b+16,cC,cD,cE,cF,b+17500,b+32,f,l4,l5,l6,l7,l8,l9,l10,l11,l12,l13,h)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if k<=j{goto bd
}
be:cL=i*n
l=Fn29328(m,l0,l1,c,l2,l3,e,u,t,cC,cD,cE,cF,b+17500,b+32,f,l4,l5,l6,l7,l8,l9,l10,l11,l12,l13,A,cL,h)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
if j<l{goto b
}
bf=3
if l<=bf{goto bf
}
cM=l
bg:if l==2{goto bh
}
bg=cM-1
bi:cN=7
if cN<=l{goto bj
}
cO=l
bk:if j==l{goto bl
}
bh=cO+1
bm:bi=1
cP=bh-bg
if cP<=bi{goto bn
}
cQ=cP
bo:dH=Fn29328(m,l0,l1,c,l2,l3,e,u,t,bg,bh+bi,cQ,0,b+17500,b+32,f,l4,l5,l6,l7,l8,l9,l10,l11,l12,l13,A,cL,h)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
goto b
aT:a7=0
if a7<g{goto bp
}
cy=a7
bq:af=a7
a8=b- -64
br:if af==cy<<1{goto ba
}
dy= *_i32(a,uint32(a8))
*_u16(a,uint32(b+16+af))=uint16(dy)
af=af+2
a8=a8+8
goto br
bp:cy=g
goto bq
aU:cz=b- -64+q<<3
*_i32(a,uint32(cz)+4)=H
*_i32(a,uint32(cz))=x
cA=q+1
if cA!=g{J=cA
goto d
}
Fn37972(m,b- -64,g,8,18762)
a=m.M
dz=m.ExcPending
if dz==0{J=g
goto d
}
a:return
aW:bk=ae&(ae>>31)
goto m
n:cR=2
*_i32(a,uint32(b)+12)=cR
cS=8
if cS<=I{goto bs
}
y=I
bt:cT=1
cU=y+cT
dJ=Fn29327(m,l0,l1,c,l2,l3,e,b+16,cR,cU,cT,base.B2i32(ba!=0),b+12,b+32,f,l4,l5,l6,l7,l8,l9,l10,l11,l12,l13,h)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
cV= *_i32(a,uint32(b)+12)
if cV<y{goto bu
}
bv:dN= *_i32(a,uint32(b)+1100)
if dN==2{goto bw
}
cW=2
*_i32(a,uint32(b)+12)=cW
cX=i*n
dP=Fn29328(m,l0,l1,c,l2,l3,e,u,t,cW,cU,1,base.B2i32(ba!=0),b+12,b+32,f,l4,l5,l6,l7,l8,l9,l10,l11,l12,l13,A,cX,h)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
cY= *_i32(a,uint32(b)+12)
if y<=cY{goto b
}
dR=Fn29328(m,l0,l1,c,l2,l3,e,u,t,y,cY,-1,0,b+17500,b+32,f,l4,l5,l6,l7,l8,l9,l10,l11,l12,l13,A,cX,h)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
goto b
bb:j=cB
goto bc
bd:bb=3
if k<=bb{goto bx
}
cG=k
by:if k==2{goto bz
}
bc=cG-1
bA:cH=7
if cH<=k{goto bB
}
cI=k
bC:if j==k{goto bD
}
bd=cI+1
bE:be=1
cJ=bd-bc
if cJ<=be{goto bF
}
cK=cJ
bG:dE=Fn29327(m,l0,l1,c,l2,l3,e,b+16,bc,bd+be,cK,0,b+17500,b+32,f,l4,l5,l6,l7,l8,l9,l10,l11,l12,l13,h)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
goto be
bx:cG=bb
goto by
bz:bc=bb
goto bA
bB:cI=cH
goto bC
bD:bd=k-1
goto bE
bF:cK=be
goto bG
bf:cM=bf
goto bg
bh:bg=bf
goto bi
bj:cO=cN
goto bk
bl:bh=l-1
goto bm
bn:cQ=bi
goto bo
bs:y=cS
goto bt
bu:dL=Fn29327(m,l0,l1,c,l2,l3,e,b+16,y,cV,-1,0,b+17500,b+32,f,l4,l5,l6,l7,l8,l9,l10,l11,l12,l13,h)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
goto bv
bw: *_u16(a,uint32(b)+66)=uint16(t)
*_u16(a,uint32(b)+64)=uint16(u)
bj=0
Fn29329(m,l0,l1,c,l2,l3,e,b- -64,2,b+32,f,bj,l4,l5,l6,l7,l8,l9,l10,l11,l12,l13,bj,bj,h)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto b
a8:base.MemoryCopy(m,ah+8,ah,c0)
goto a9
}
func Fn32406(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aj,eH,J,eI,K,aS,L,t,eJ,eK,b,d,e,eL,N,c int32
var eM,f,ak,O,P,bX,Q,eN,aT,eO,bY,bZ,b0,i,R,b1 int32
var u,eP,eQ,al,b2,eR,b3,aU,aV,eS,b4,b5,v,eT,b6,aW int32
var aX,eU,b7,b8,aY,S,w,eV,aZ,a0,b9,eW,eX,eY,ca,x int32
var eZ,a1,y,e0,e1,e2,e3,e4,cb,e5,e6,e7,e8,z,e9,fa int32
var fb,fc,fd,fe,ff,fg,fh,a2,fi,fj,fk,fl,fm,am,cc,fn int32
var cd,a3,a4,fo,ce,cf,fp,fq,cg,fr,ch,ci,a5,a6,fs,ft int32
var fu,cj,ck,an,a7,cl,cm,ao,fv,ap,T,a8,fw,fx,g,U int32
var a9,ba,fy,aq,cn,co,ar,cp,cq,as,cr,cs,ct,bb,cu,bc int32
var fz,p,cv,V,cw,fA,cx,bd,be,cy,cz,fB,bf,bg,cA,cB int32
var fC,bh,fD,fE,cC,cD,cE,cF,A,cG,at,cH,au,av,aw,cI int32
var j,ax,W,B,bi,ay,cJ,cK,cL,cM,cN,s,C,bj,az,aA int32
var fF,X,aB,fG,cO,fH,cP,Y,aC,cQ,bk,cR,cS,fI,aD,cT int32
var cU,cV,bl,bm,bn,fJ,aE,cW,cX,fK,o,k,cY,fL,cZ,c0 int32
var bo,fM,c1,bp,c2,Z,aa,fN,ab,c3,bq,br,ac,bs,c4,fO int32
var fP,D,c5,fQ,c6,c7,fR,aF,bt,c8,c9,bu,da,aG,db,bv int32
var aH,ad,ae,dc,fS,fT,dd,de,df,E,dg,fU,dh,di,fV,aI int32
var bw,dj,af,dk,dl,aJ,fW,bx,by,dm,dn,bz,do,dp,dq,fX int32
var h,aK,F,bA,dr,bB,bC,ds,fY,bD,dt,du,dv,dw,dx,dy int32
var l,n,dz,fZ,dA,f0,dB,f1,dC,f2,dD,f3,dE,f4,dF,f5 int32
var dG,f6,aL,dH,f7,f8,f9,ga,dI,aM,aN,dJ,dK,dL,bE,dM int32
var gb,bF,dN,gc,gd,G,dO,dP,ge,dQ,dR,gf,dS,dT,gg,dU int32
var dV,gh,dW,aO,dX,dY,dZ,d0,d1,d2,bG,d3,gi,d4,bH,d5 int32
var d6,d7,d8,ag,bI,d9,ah,ai,bJ,ea,eb,ec,H,ed,ee,ef int32
var bK,eg,bL,bM,gj,eh,ei,ej,ek,el,em,aP,q,r,en,gk int32
var eo,gl,ep,gm,eq,gn,er,gp,es,gq,et,gr,aQ,gs,eu,ev int32
var gt,bN,gu,ew,bO,gv,aR,ex,ey,ez,gw,eA,gx,gy,bP,bQ int32
var bR,eB,eC,bS,gz,bT,eD,eE,gA,gB,gC,gD,gE,eF,gF,gG int32
var gH,I,gI,bU,gJ,eG,gK,gL,gM,gN,gO,bV,gP,gQ,gR,gS int32
var gT,bW int64
_,_=fG,fN
aj=0
eH=m.G0
J=eH-96
m.G0=J
eI= *_i32(a,uint32(l0)+12)
if eI==aj{goto o
}
K=J+8
aS=0
*_u8(a,uint32(K)+8)=uint8(aS)
*_i32(a,uint32(K)+4)=34
*_i32(a,uint32(K))=J+20
L=J+68
*_u8(a,uint32(L)+24)=uint8(aS)
*_i64(a,uint32(L)+16)=8927
*_i64(a,uint32(L)+8)=11884901889
*_i64(a,uint32(L))=4294967291705032713
*_i32(a,uint32(L)+12)=3
*_i32(a,uint32(K)+76)=aS
t=Fn32405(m,l0,K,l2)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
eK= *_i32(a,uint32(l2))
if 0<eK{goto p
}
b= *_i32(a,uint32(t))
d= *_i32(a,uint32(l1))
e=t+60
eL=m.G0
N=eL-16
m.G0=N
*_i32(a,uint32(N)+12)=0
c=N+12
eM=m.G0
f=eM-144
m.G0=f
ak=int32(*_u8(a,uint32(d)+8))
O=int32(*_u8(a,uint32(b)+8))
P=(ak^O)&128
bX=ak|O
if bX&112!=0{goto I
}
z= *_i32(a,uint32(e))
e9=int32(*_u8(a,uint32(d)+9))
if e9!=0{goto h
}
if ak&112!=0{goto h
}
fa= *_i32(a,uint32(d))
if fa!=1{goto h
}
fb=int32(*_u8(a,uint32(b)+9))
if fb!=0{goto i
}
if O&112!=0{goto i
}
fc= *_i32(a,uint32(b))
if fc!=1{goto i
}
fd=0
*_u16(a,uint32(b)+8)=uint16(fd)
*_i64(a,uint32(b))=1
fe= *_i32(a,uint32(c))
*_i32(a,uint32(c))=fe|8
b:m.G0=f+144
I= *_i32(a,uint32(N)+12)
if I!=0{goto J
}
K:m.G0=N+16
eG= *_i32(a,uint32(t)+80)
if eG==0{goto q
}
if eG&32!=0{goto q
}
*_i32(a,uint32(l2))=5
q:gK= *_i32(a,uint32(l2))
if 0<gK{goto p
}
gL=int32(*_u8(a,uint32(l0)+56))
if gL==1{goto L
}
M:bV=0
*_i32(a,uint32(l0)+44)=bV
*_i32(a,uint32(l0)+32)=bV
bW=0
*_i64(a,uint32(l0)+24)=bW
*_i64(a,uint32(l0)+48)=bW
*_i64(a,uint32(l0)+8)=bW
*_u16(a,uint32(l0)+16)=uint16(bV)
Fn32411(m,l0,t,l2)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
p:gQ=int32(*_u8(a,uint32(t)+8))
if gQ==0{goto o
}
gR= *_i32(a,uint32(t))
Fn34280(m,gR)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
o:m.G0=J+96
return
a:return
I:if bX&48!=0{goto N
}
if O&64!=0{goto O
}
cb=0
*_i32(a,uint32(f)+12)=cb
*_u8(a,uint32(b)+9)=uint8(cb)
*_i64(a,uint32(b))=1
*_u8(a,uint32(b)+8)=uint8(P)
e5= *_i32(a,uint32(e)+8)
e6= *_i32(a,uint32(e))
*_i32(a,uint32(b)+4)=e5-e6+1
e7= *_i32(a,uint32(c))
*_i32(a,uint32(c))=e7|1024
Fn32740(m,b,e,f+12,c)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
goto b
N:Q=int32(*_u8(a,uint32(b)+8))
if Q&16!=0{goto P
}
if d==0{i=b
R=Q
goto j
}
aT=int32(*_u8(a,uint32(d)+8))
if aT&16!=0{goto Q
}
bY=Q&32
if bY!=0{goto R
}
bZ=aT
S:if bY!=0{goto T
}
b0=d
U:i=b0
R=bZ
j:b1= *_i32(a,uint32(i))
u= *_i32(a,uint32(e))
if b1<=u{goto V
}
*_u8(a,uint32(b)+8)=uint8(R)
v=b+9
if u<=49{goto W
}
b6=u
X:aW=v
aX=i+9
Y:eU=int32(*_u8(a,uint32(aX)))
*_u8(a,uint32(aW))=uint8(eU)
b7=1
b8=aW+b7
if uint32(b8)<uint32(v+b6){aW=b8
aX=aX+b7
goto Y
}
aY= *_i32(a,uint32(e))
if 49<aY{y=aY
goto c
}
S=aY
Z:w=int32(*_u8(a,uint32(S)+uint32(_consts[137])))
*_i32(a,uint32(b))=w
if w<=S{goto e
}
if S<=0{goto aa
}
aZ=1
a0=w+v-aZ
b9=S-w+aZ
if b9!=aZ{goto ab
}
ac:if uint32(a0)<uint32(v){goto ad
}
ca=b+8
x=w
ae:eZ=int32(*_u8(a,uint32(x+ca)))
if eZ!=0{y=x
goto c
}
if x==1{y=x
goto c
}
a1=x-1
if uint32(v)<=uint32(ca+a1){x=a1
goto ae
}
y=a1
c: *_i32(a,uint32(b))=y
e: *_i32(a,uint32(b)+4)=0
e0=int32(*_u8(a,uint32(b)+8))
e1=e0&207|32
*_u8(a,uint32(b)+8)=uint8(e1)
goto b
P:eN= *_i32(a,uint32(c))
*_i32(a,uint32(c))=eN|1073741952
i=b
R=Q
goto j
Q:eO= *_i32(a,uint32(c))
*_i32(a,uint32(c))=eO|1073741952
i=d
R=aT
goto j
R:bZ=Q
goto S
T:b0=b
goto U
V:if b==i{goto e
}
*_u8(a,uint32(b)+8)=uint8(R)
*_i32(a,uint32(b))=b1
eP= *_i32(a,uint32(i)+4)
*_i32(a,uint32(b)+4)=eP
eQ=int32(*_u8(a,uint32(i)+9))
*_u8(a,uint32(b)+9)=uint8(eQ)
al= *_i32(a,uint32(i))
if al<2{goto e
}
b2=10
if uint32(al)<=49{goto af
}
b3=al
ag:aU=i+b2
aV=b+b2
ah:eS=int32(*_u8(a,uint32(aU)))
*_u8(a,uint32(aV))=uint8(eS)
b4=1
b5=aU+b4
if uint32(b5)<uint32(b3+(i+9)){aU=b5
aV=aV+b4
goto ah
}
goto e
af:eR=int32(*_u8(a,uint32(al)+uint32(_consts[137])))
b3=eR
goto ag
W:if u==0{S=u
goto Z
}
eT=int32(*_u8(a,uint32(u)+uint32(_consts[137])))
b6=eT
goto X
aa:eV=0
*_u8(a,uint32(v))=uint8(eV)
y=1
goto c
ab:eW=int32(*_u8(a,uint32(a0)))
eX= *_i32(a,uint32(b9<<2)+uint32(_consts[138]))
eY=base.I32_rem_u_s(eW,eX)
*_u8(a,uint32(a0))=uint8(eY)
goto ac
ad:y=w
goto c
O:if ak&64==0{e3=0
*_u8(a,uint32(b)+9)=uint8(e3)
*_i64(a,uint32(b))=1
e4=P|64
*_u8(a,uint32(b)+8)=uint8(e4)
goto b
}
e2= *_i32(a,uint32(c))
*_i32(a,uint32(c))=e2|128
goto b
h:a2= *_i32(a,uint32(b))
fi=int32(*_u8(a,uint32(b)+9))
if fi!=0{goto k
}
if O&112!=0{goto k
}
if a2!=1{goto k
}
*_i32(a,uint32(f)+12)=0
fj= *_i32(a,uint32(d)+4)
fk= *_i32(a,uint32(b)+4)
if b==b{goto r
}
fl=int32(*_u8(a,uint32(b)+8))
*_u8(a,uint32(b)+8)=uint8(fl)
gT= *_i64(a,uint32(b))
*_i64(a,uint32(b))=gT
fm=int32(*_u8(a,uint32(b)+9))
*_u8(a,uint32(b)+9)=uint8(fm)
am= *_i32(a,uint32(b))
if am<2{goto r
}
cc=b+10
if uint32(am)<=49{goto ai
}
cd=am
aj:a3=cc
a4=cc
ak:fo=int32(*_u8(a,uint32(a3)))
*_u8(a,uint32(a4))=uint8(fo)
ce=1
cf=a3+ce
if uint32(cf)<uint32(cd+(b+9)){a3=cf
a4=a4+ce
goto ak
}
r: *_i32(a,uint32(b)+4)=fk-fj
*_u8(a,uint32(b)+8)=uint8(P)
Fn32740(m,b,e,f+12,c)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
goto b
i:ff=0
*_u16(a,uint32(b)+8)=uint16(ff)
*_i64(a,uint32(b))=1
fg= *_i32(a,uint32(c))
fh=P|64
*_u8(a,uint32(b)+8)=uint8(fh)
*_i32(a,uint32(c))=fg|2
goto b
k:fq= *_i32(a,uint32(b)+4)
cg= *_i32(a,uint32(d))
fr= *_i32(a,uint32(d)+4)
ch=a2+fq-(cg+fr)
if 48<z{goto al
}
ci=int32(*_u8(a,uint32(z)+uint32(_consts[139])))
if 47<=z{a5=ci
goto s
}
cj=cg
ck=ci
an=a2
a7=aj
cl=f+96
am:cm=cj+z
if an<cm{goto an
}
ao=an
ao:if ao<=49{goto ap
}
ap=ao
aq:T=ap+2
if uint32(T)<73{goto ar
}
a8=Fn34278(m,ap+3)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
if a8==0{goto as
}
fx= *_i32(a,uint32(b))
g=a8
U=fx
a9=a8
at:ba=g+T-1
if U<=49{goto au
}
aq=U
av:cn=10
co=aq+9
if cn<=co{goto aw
}
ar=co
ax:cp=T+ar-aq+g
cq=aq-ar+10
if cq!=0{goto ay
}
az:as=cp-11
aA:if uint32(as)<uint32(g){goto t
}
cr=1
cs=as-cr
ct=g-cr
if uint32(cs)<uint32(ct){goto aB
}
bb=ct
aC:cu=as-bb
if cu==0{goto t
}
base.MemoryFill(m,bb+1,int32(0),cu)
t:bc= *_i32(a,uint32(d))
if bc<=49{goto aD
}
p=bc
aE:cv=p+8
V=int32(*_u8(a,uint32(d+cv)))
cw=V*10
if 2<=uint32(p){goto aF
}
cx=cw
aG:bd=int32(*_u8(a,uint32(ba)))
if 10<=uint32(bd){goto aH
}
bf=ch
aI:if 10<=uint32(V){goto aJ
}
bh=bf
aK:fD= *_i32(a,uint32(b)+4)
fE= *_i32(a,uint32(d)+4)
if uint32(V)<=uint32(bd){cD=bh
cE=T
goto aL
}
cC=1
cD=bh-cC
cE=ap+cC
aL:cF=d+9
A=cE
cG=T
at=cD
cH=ba
au=ck+cl-1
av=aj
aw=aj
aM:cI=A-p
j=g+cI
ax=cG
W=0
B=cH
aN:bi=int32(*_u8(a,uint32(B)))
if uint32(B)<=uint32(g){s=ax
C=B
bj=bi
goto u
}
if bi!=0{s=ax
C=B
bj=bi
goto u
}
ay=B-1
cJ=ax
aO:cK=1
cL=ay-cK
cM=cJ-cK
cN=int32(*_u8(a,uint32(ay)))
if uint32(ay)<=uint32(g){goto aP
}
if cN==0{ay=cL
cJ=cM
goto aO
}
aP:s=cM
C=cL+1
bj=cN
u:if s<A{Y=s
aC=W
goto l
}
if A!=s{cZ=base.B2i32(1<uint32(p))+V
goto v
}
az=cv
aA=C
aQ:if 9<=az{goto aR
}
X=0
aS:aB=int32(*_u8(a,uint32(aA)))
fG=base.B2i32(X!=aB)
if X!=aB{goto w
}
if aA==g{goto w
}
cO=1
az=az-cO
aA=aA-cO
goto aQ
ai:fn=int32(*_u8(a,uint32(am)+uint32(_consts[137])))
cd=fn
goto aj
m:if a7==0{goto b
}
Fn34280(m,a7)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
goto b
aT:gG= *_i32(a,uint32(c))
*_i32(a,uint32(c))=gG|16
goto b
s:a6=Fn34278(m,a5)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
if a6==0{goto aT
}
ft= *_i32(a,uint32(b))
fu= *_i32(a,uint32(d))
cj=fu
ck=a5
an=ft
a7=a6
cl=a6
goto am
al:a5=z+1
goto s
as:gF= *_i32(a,uint32(c))
*_i32(a,uint32(c))=gF|16
goto m
an:ao=cm-1
goto ao
ap:fv=int32(*_u8(a,uint32(ao)+uint32(_consts[137])))
ap=fv
goto aq
ar:g=f+16
U=an
a9=0
goto at
au:if U==0{as=ba
goto aA
}
fy=int32(*_u8(a,uint32(U)+uint32(_consts[137])))
aq=fy
goto av
aw:ar=cn
goto ax
ay:base.MemoryCopy(m,cp-10,ar+b-1,cq)
goto az
aB:bb=cs
goto aC
aD:fz=int32(*_u8(a,uint32(bc)+uint32(_consts[137])))
p=fz
goto aE
aF:fA=int32(*_u8(a,uint32(d+p)+7))
cx=fA+(cw|base.B2i32(p!=2))
goto aG
aH:be=25861784
cy=ch
aU:cz=cy-1
fB= *_i32(a,uint32(be))
if uint32(fB)<=uint32(bd){be=be+4
cy=cz
goto aU
}
bf=cz
goto aI
aJ:bg=25861784
cA=bf
aV:cB=cA+1
fC= *_i32(a,uint32(bg))
if uint32(fC)<=uint32(V){bg=bg+4
cA=cB
goto aV
}
bh=cB
goto aK
x:eF=1
A=A-eF
cG=Y
at=at-eF
cH=C
au=bl
av=bm
aw=bn
goto aM
aW: *_i32(a,uint32(b)+4)=at
fX=P&128
*_u8(a,uint32(b)+8)=uint8(fX)
h=f+12
aK= *_i32(a,uint32(e))
F=k-aK
if F<=0{goto aX
}
f9= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=f9+F
ga= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ga|2048
dI=1
aM= *_i32(a,uint32(h))
if aM<=dI{goto aY
}
*_i32(a,uint32(h))=1
if aK<0{goto f
}
aN=dI
aZ:if F==1{ag=o
bI=aN
d9=0
goto a0
}
dJ=k+(aK^ -1)
dK=3
dL=dJ&dK
if uint32(dK)<=uint32(F-2){goto a1
}
d0=o
d1=aN
a2:d2=dL
bG=d0
d3=d1
a3:gi=int32(*_u8(a,uint32(bG)))
if gi!=0{goto a4
}
bH=d3
a5:d5=1
d6=d2-d5
if d6!=0{d2=d6
bG=bG+d5
d3=bH
goto a3
}
d7=bH
a6:d8=F-1
ag=o+d8
bI=d7
d9=d8
a0:ah=int32(*_u8(a,uint32(ag)))
ai=F-d9
bJ=ai-1
if bJ==0{goto a7
}
ev=bJ<<2
gt= *_i32(a,uint32(ev)+uint32(_consts[140]))
bN=int32(uint32(gt*int32(uint32(ah)>>(uint(bJ)%32)))>>17)
gu= *_i32(a,uint32(ev)+uint32(_consts[138]))
if bN*gu!=ah{goto a8
}
ew=bI
a9:bO=int32(uint32(bN*6554)>>16)
gv=int32(*_u8(a,uint32(bO*-10+bN)+uint32(_consts[141])))
*_i32(a,uint32(h))=ew+gv
aR= *_i32(a,uint32(e))
if aR<=0{goto y
}
*_u8(a,uint32(b)+9)=uint8(bO)
*_i32(a,uint32(b))=aR
ex=1-ai
if aR-ex<=0{goto d
}
ey=1
ez=2
gw= *_i32(a,uint32(ex<<(uint(ez)%32))+uint32(_consts[138]))
eA=ai<<(uint(ez)%32)
gx= *_i32(a,uint32(eA)+uint32(_consts[138]))
gy= *_i32(a,uint32(eA)+uint32(_consts[140]))
bP=ag+ey
bQ=b+9
bR=aR-ey
eB=bO
ba:eC=int32(*_u8(a,uint32(bP)))
bS=int32(uint32(int32(uint32(eC)>>(uint(ai)%32))*gy)>>17)
gz=(eC-bS*gx)*gw+eB
*_u8(a,uint32(bQ))=uint8(gz)
if bR<=0{goto d
}
bT=1
eD=bQ+bT
*_u8(a,uint32(eD))=uint8(bS)
eE=bR-bT
if 0<ai+eE{bP=bP+bT
bQ=eD
bR=eE
eB=bS
goto ba
}
d:gB= *_i32(a,uint32(h))
if gB==0{goto g
}
gC= *_i32(a,uint32(c))
*_i32(a,uint32(c))=gC|32
g:Fn32740(m,b,e,f+12,c)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
if a9==0{goto m
}
Fn34280(m,a9)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
goto m
z:goto aW
v:c0=s-cI
bo=1
fM=int32(*_u8(a,uint32(C-bo)))
c1=base.I32_div_u_s(fM+bj*10,cZ)
if uint32(c1)<=uint32(bo){goto bb
}
bp=c1
bc:c2=0-bp
Z=p+j
aa=c0+j
fN=base.B2i32(uint32(aa)<uint32(Z))
if uint32(aa)<uint32(Z){goto bd
}
ab=aa
be:c3=0
if uint32(aa)<uint32(Z){goto bf
}
bq=Z
bg:if uint32(j)<uint32(bq){goto bh
}
da=cF
aG=j
db=j
bv=c3
bi:if uint32(aG)<uint32(ab){goto bj
}
dj=aG
af=bv
bk:if af!=0{goto bl
}
n:ax=s
W=bp+W
B=C
goto aN
l:cQ=aC&255
if aw!=0{goto A
}
if cQ!=0{goto A
}
bl=au
bm=av
bn=0
bm:fJ=int32(*_u8(a,uint32(g)))
if fJ!=0{goto B
}
if Y!=1{goto B
}
if at<=fD-fE{aE=bl
cW=bm
cX=bn
goto C
}
goto x
bn:if uint32(aB)<uint32(X){goto bo
}
if X!=aB{cZ=cx
goto v
}
fH=0
*_u8(a,uint32(g))=uint8(fH)
cP=1
Y=cP
aC=W+cP
goto l
aR:fF=int32(*_u8(a,uint32(az+d)))
X=fF
goto aS
w:goto bn
bo:Y=A
aC=W
goto l
C:if cX==0{goto bp
}
o=aE+1
k=cW
bq:cY=0
*_i32(a,uint32(f)+12)=cY
fL=int32(*_u8(a,uint32(g)))
if base.B2i32(fL==cY)&base.B2i32(Y<2)!=0{goto z
}
*_i32(a,uint32(f)+12)=1
goto z
A: *_u8(a,uint32(au))=uint8(aC)
if aw==0{goto br
}
aD=av+1
bs:cT=1
cU=au-cT
cV=aw+cT
if z<aD{aE=cU
cW=aD
cX=cV
goto C
}
bl=cU
bm=aD
bn=cV
goto bm
br:bk=25861780
cR=av
bt:cS=cR+1
fI= *_i32(a,uint32(bk))
if uint32(fI)<=uint32(cQ){bk=bk+4
cR=cS
goto bt
}
aD=cS
goto bs
B:goto x
bp:fK=0
*_u8(a,uint32(aE))=uint8(fK)
o=aE
k=1
goto bq
bb:bp=bo
goto bc
bd:ab=Z
goto be
bf:bq=aa
goto bg
bh:br=cF
ac=j
bs=j
c4=c3
bu:fO=int32(*_u8(a,uint32(bs)))
fP=int32(*_u8(a,uint32(br)))
D=c4+fO+c2*fP
if uint32(D)<=9{goto bv
}
if 0<=D{goto bw
}
c6=D+100
c7=int32(uint32(int32(uint32(c6)>>1)*26215)>>17)
fR=c7*246+c6
*_u8(a,uint32(ac))=uint8(fR)
aF=c7-10
D:bt=1
c8=br+bt
c9=bs+bt
bu=ac+bt
if uint32(bu)<uint32(bq){br=c8
ac=bu
bs=c9
c4=aF
goto bu
}
da=c8
aG=bu
db=c9
bv=aF
goto bi
bv: *_u8(a,uint32(ac))=uint8(D)
aF=0
goto D
bw:c5=int32(uint32(int32(uint32(D)>>1)*26215)>>17)
fQ=c5*246+D
*_u8(a,uint32(ac))=uint8(fQ)
aF=c5
goto D
bj:aH=da
ad=aG
ae=db
dc=bv
bx:if uint32(ae)<uint32(j+c0){goto by
}
fT=int32(*_u8(a,uint32(aH)))
dd=aH+1
de=ae
df=c2*fT
bz:E=dc+df
if uint32(E)<=9{goto bA
}
if 0<=E{goto bB
}
dh=E+100
di=int32(uint32(int32(uint32(dh)>>1)*26215)>>17)
fV=di*246+dh
*_u8(a,uint32(ad))=uint8(fV)
aI=di-10
E:bw=ad+1
if uint32(bw)<uint32(ab){aH=dd
ad=bw
ae=de
dc=aI
goto bx
}
dj=bw
af=aI
goto bk
by:fS=int32(*_u8(a,uint32(ae)))
dd=aH
de=ae+1
df=fS
goto bz
bA: *_u8(a,uint32(ad))=uint8(E)
aI=0
goto E
bB:dg=int32(uint32(int32(uint32(E)>>1)*26215)>>17)
fU=dg*246+E
*_u8(a,uint32(ad))=uint8(fU)
aI=dg
goto E
bC: *_u8(a,uint32(dj))=uint8(af)
goto n
bl:if 0<af{goto bC
}
dk=1
if uint32(j)<uint32(ab){goto bD
}
do=dk
dp=j
bE:dq=do+(af^ -1)
if dq==0{goto n
}
*_u8(a,uint32(dp))=uint8(dq)
goto n
bD:dl=dk
aJ=j
bF:fW=int32(*_u8(a,uint32(aJ)))
bx=9
by=dl-fW+bx
dm=base.B2i32(bx<by)
if bx<by{goto bG
}
dn=by
bH: *_u8(a,uint32(aJ))=uint8(dn)
bz=aJ+1
if uint32(bz)<uint32(ab){dl=dm
aJ=bz
goto bF
}
do=dm
dp=bz
goto bE
bG:dn=0
goto bH
aX:bA=b+9
if o!=bA{goto bI
}
bJ:f7= *_i32(a,uint32(h))
if f7==0{goto g
}
f8= *_i32(a,uint32(c))
*_i32(a,uint32(c))=f8|2080
goto g
bI:if k<=0{goto F
}
dr=k&7
if dr==0{goto bK
}
bB=o
bC=bA
ds=dr
bL:fY=int32(*_u8(a,uint32(bB)))
*_u8(a,uint32(bC))=uint8(fY)
bD=1
dt=bB+bD
du=bC+bD
dv=ds-bD
if dv!=0{bB=dt
bC=du
ds=dv
goto bL
}
dw=dt
dx=du
dy=k& -8
bM:if uint32(k)<8{goto F
}
l=dw
n=dx
dz=dy+8
bN:fZ=int32(*_u8(a,uint32(l)))
*_u8(a,uint32(n))=uint8(fZ)
dA=1
f0=int32(*_u8(a,uint32(l+dA)))
*_u8(a,uint32(n+dA))=uint8(f0)
dB=2
f1=int32(*_u8(a,uint32(l+dB)))
*_u8(a,uint32(n+dB))=uint8(f1)
dC=3
f2=int32(*_u8(a,uint32(l+dC)))
*_u8(a,uint32(n+dC))=uint8(f2)
dD=4
f3=int32(*_u8(a,uint32(l+dD)))
*_u8(a,uint32(n+dD))=uint8(f3)
dE=5
f4=int32(*_u8(a,uint32(l+dE)))
*_u8(a,uint32(n+dE))=uint8(f4)
dF=6
f5=int32(*_u8(a,uint32(l+dF)))
*_u8(a,uint32(n+dF))=uint8(f5)
dG=7
f6=int32(*_u8(a,uint32(l+dG)))
*_u8(a,uint32(n+dG))=uint8(f6)
aL=8
dH=dz-aL
if aL<dH{l=l+aL
n=n+aL
dz=dH
goto bN
}
F: *_i32(a,uint32(b))=k
goto bJ
bK:dw=o
dx=bA
dy=k
goto bM
a1:G=o
dO=aN
dP=dJ& -4
bO:ge=int32(*_u8(a,uint32(G)))
if ge!=0{goto bP
}
dR=dO
bQ:gf=int32(*_u8(a,uint32(G+1)))
if gf!=0{goto bR
}
dT=dR
bS:gg=int32(*_u8(a,uint32(G+2)))
if gg!=0{goto bT
}
dV=dT
bU:gh=int32(*_u8(a,uint32(G+3)))
if gh!=0{goto bV
}
aO=dV
bW:dX=4
dY=G+dX
dZ=dP-dX
if dZ!=0{G=dY
dO=aO
dP=dZ
goto bO
}
if dL==0{d7=aO
goto a6
}
d0=dY
d1=aO
goto a2
G: *_i32(a,uint32(b))=1
gd=0
*_u8(a,uint32(b)+9)=uint8(gd)
goto g
f:gc= *_i32(a,uint32(c))
*_i32(a,uint32(c))=gc|32
goto G
bX:if aM==1{goto f
}
if 0<k{goto bY
}
bZ:if aM==0{goto G
}
goto f
aY:if aK<0{goto bX
}
aN=aM
goto aZ
bY:bE=o
dM=k+1
b0:gb=int32(*_u8(a,uint32(bE)))
if gb!=0{goto b1
}
bF=1
dN=dM-bF
if bF<dN{bE=bE+bF
dM=dN
goto b0
}
goto bZ
b1: *_i32(a,uint32(h))=1
goto f
bP:dQ=1
*_i32(a,uint32(h))=dQ
dR=dQ
goto bQ
bR:dS=1
*_i32(a,uint32(h))=dS
dT=dS
goto bS
bT:dU=1
*_i32(a,uint32(h))=dU
dV=dU
goto bU
bV:dW=1
*_i32(a,uint32(h))=dW
aO=dW
goto bW
a4:d4=1
*_i32(a,uint32(h))=d4
bH=d4
goto a5
y: *_i32(a,uint32(b))=1
gA=0
*_u8(a,uint32(b)+9)=uint8(gA)
goto d
a7:if 5<=uint32(ah){goto b2
}
if ah==0{goto b3
}
ec=3
b4: *_i32(a,uint32(h))=ec
b3:H= *_i32(a,uint32(e))
if H<=0{goto y
}
*_i32(a,uint32(b))=H
ed=b+9
ee=H&7
if ee==0{goto b5
}
ef=ag
bK=ed
eg=ee
b6:bL=1
bM=ef+bL
gj=int32(*_u8(a,uint32(bM)))
*_u8(a,uint32(bK))=uint8(gj)
eh=bK+bL
ei=eg-bL
if ei!=0{ef=bM
bK=eh
eg=ei
goto b6
}
ej=bM
ek=eh
el=H& -8
b7:if uint32(H)<8{goto d
}
em=el+8
aP=0
b8:q=ek+aP
r=ej+aP
en=1
gk=int32(*_u8(a,uint32(r+en)))
*_u8(a,uint32(q))=uint8(gk)
eo=2
gl=int32(*_u8(a,uint32(r+eo)))
*_u8(a,uint32(q+en))=uint8(gl)
ep=3
gm=int32(*_u8(a,uint32(r+ep)))
*_u8(a,uint32(q+eo))=uint8(gm)
eq=4
gn=int32(*_u8(a,uint32(r+eq)))
*_u8(a,uint32(q+ep))=uint8(gn)
er=5
gp=int32(*_u8(a,uint32(r+er)))
*_u8(a,uint32(q+eq))=uint8(gp)
es=6
gq=int32(*_u8(a,uint32(r+es)))
*_u8(a,uint32(q+er))=uint8(gq)
et=7
gr=int32(*_u8(a,uint32(r+et)))
*_u8(a,uint32(q+es))=uint8(gr)
aQ=8
gs=int32(*_u8(a,uint32(r+aQ)))
*_u8(a,uint32(q+et))=uint8(gs)
eu=em-aQ
if aQ<eu{em=eu
aP=aP+aQ
goto b8
}
goto d
b2:ea=5
if ah!=ea{goto b9
}
eb=bI+ea
ca:ec=eb
goto b4
b9:eb=7
goto ca
b5:ej=ag
ek=ed
el=H
goto b7
a8:ew=1
goto a9
J:if I&221==0{bU=I
goto H
}
if I&1073741824!=0{goto cb
}
*_i64(a,uint32(b))=1
gI=32
*_u16(a,uint32(b)+8)=uint16(gI)
bU=I
H:gJ= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=gJ|bU
goto K
cb:bU=I& -1073741825
goto H
L:gM= *_i32(a,uint32(l0)+48)
Fn34280(m,gM)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
gO=0
*_u8(a,uint32(l0)+56)=uint8(gO)
goto M
}
func Fn33050(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var cF,cG,cH,V,cI,y,cJ,cK,z,a2,cL,cM,cN,cO,a3,A int32
var W,cP,X,cQ,cR,B,a4,cS,cT,cU,cV,a5,Y,a6,cW,c int32
var C,q,cX,cY,r,cZ,c0,a7,a8,k,c1,c2,Z,aa,ab,c3 int32
var c4,a9,f,c5,c6,D,l,ac,ba,ad,c7,E,c8,ae,af,c9 int32
var s,bb,ag,bc,da,ah,F,ai,bd,be,bf,o,db,bg,aj,dc int32
var t,dd,ak,al,bh,bi,am,bj,an,bk,bl,bm,bn,bo,u,ao int32
var de,df,dg,dh,di,dj,dk,bp,dl,dm,dn,do,dp,bq,dq,br int32
var bs,dr,ds,dt,du,bt,bu,dv,dw,ap,dx,aq,dy,dz,G,bv int32
var dA,dB,dC,dD,bw,ar,dE,dF,n,h,as,dG,H,dH,dI,I int32
var bx,dJ,dK,dL,dM,by,at,au,av,dN,aw,dO,dP,J,bz,dQ int32
var dR,dS,dT,bA,ax,bB,bC,dU,b,K,L,dV,dW,N,dX,dY int32
var j,dZ,d0,d1,d2,d3,bD,bE,ay,az,aA,d4,d5,bF,d,d6 int32
var d7,O,i,aB,bG,aC,d8,P,d9,aD,aE,ea,v,bH,aF,bI int32
var eb,aG,Q,aH,bJ,bK,bL,p,ec,bM,aI,ed,w,ee,aJ,aK int32
var bN,bO,aL,bP,aM,bQ,bR,bS,bT,bU,x,aN,ef,bV,eg,eh int32
var ei,bW,ej,bX,bY,ek,el,em,en,eo,ep,eq,er,es,bZ,et int32
var b0,eu,ev,ew,b1,ex,b2,b3,ey,ez,eA,eB,eC,eD,eE,eF int32
var b4,eG,aO,eH,aP,eI,eJ,R,b5,eK,eL,eM,eN,b6,aQ,eO int32
var e,g,b7,b8,eP,eQ,aR,b9,ca,cb,cc,cd,ce,cf,cg,ch int32
var ci,cj,ck,aS,cl,aT,cm,cn,aU,eR,eS,co,cp,eT,eU,aV int32
var aW,cq,eV,eW,cr,cs,ct,cu,aX,eX,eY,cv,cw,eZ,e0,aY int32
var aZ,cx,cy,cz,a0,cA,e1,e2,e3,e4,e5,e6,e7,e8,cB,e9 int32
var fa,fb,fc,a1,fd,fe,ff,fg,fh,S,fi,fj,fk,T,cC,fl int32
var cD,cE,fm,fn,fo,fp,fq,fr,fs int32
var U,ft,fu int64
_,_,_,_,_,_,_,_,_,_=dh,do,d2,en,ep,eB,fg,fj,fm,fq
cF=m.G0
cG=m.G4
if cF-cG<65536{goto v
}
cH=m.G0
m.G0=cH-32
if l2&207==200{goto w
}
if l3&207!=200{n=l2
h=l3
goto f
}
ap= *_i32(a,uint32(l0)+4)
dx= *_i32(a,uint32(ap)+12)
aq=dx+int32(uint32(l3)>>12)&1048574
dy=int32(*_u16(a,uint32(aq)))
dz=int32(*_u16(a,uint32(aq)+2))
G=dy<<16|dz
bv=192
if G&bv!=bv{goto x
}
switch G&15-10{case 0:goto y
case 1:goto z
default:case 3:bw= -1
goto A
}
x:bw=G
A:ar=bw
h:dE= *_i32(a,uint32(l0)+4)
Fn33051(m,l0,dE,l1,aq+4)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
n=l2
h=ar
f:if n&207==201{goto B
}
if h&207!=201{e=n
g=h
goto g
}
aO= *_i32(a,uint32(l0)+4)
eH= *_i32(a,uint32(aO)+12)
aP=eH+int32(uint32(h)>>12)&1048574
eI=int32(*_u16(a,uint32(aP)))
eJ=int32(*_u16(a,uint32(aP)+2))
R=eI<<16|eJ
b5=192
if R&b5!=b5{goto C
}
switch R&15-10{case 0:goto D
case 1:goto E
default:case 3:b6= -1
goto F
}
C:b6=R
F:aQ=b6
i:Fn33052(m,l0,l1,aP+4)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
e=n
g=aQ
g:b7=192
if g&b7!=b7{aS= -1
goto j
}
b8=g&15
if b8!=14{aS=b8
goto j
}
if e&207!=193{goto b
}
eP= *_i32(a,uint32(l0)+4)
eQ= *_i32(a,uint32(eP)+8)
U= *_i64(a,uint32(eQ+int32(uint32(g)>>10)&4194296))
aR=base.I32_wrap_i64(U)
b9=255
ca=(l1-aR>>8)*(aR&127)+base.I32_wrap_i64(int64(uint64(U)>>40))&b9-2
cb=base.I32_div_s(ca,int32(254))
cc=cb+base.I32_wrap_i64(int64(uint64(U)>>48))&b9
if aR&128!=0{goto G
}
cg=cc-2
ch=254
ci=base.I32_div_s(cg,ch)
cj=ci
ck=(cg-ci*ch)<<16+131072
H:if base.I32_wrap_i64(int64(uint64(U)>>32))&-16777216+cj<<24|(ck|((ca-cb*254)<<8+512))!=e&-256{goto b
}
aS=14
j:cl=192
if e&cl!=cl{goto I
}
aT=e&15
J:if aT!=aS{goto b
}
switch aT-5{case 0:goto K
case 1:goto L
default:case 7:goto M
}
if e==g{goto c
}
b:fc=m.G0
a1=fc+ -64
m.G0=a1
fd=int32(*_u16(a,uint32(l0)+16))
if 31<uint32(fd){goto k
}
fe= *_i32(a,uint32(l0)+76)
if fe!=0{goto k
}
ff= *_i32(a,uint32(l0)+8)
fg=Fn35407(m,ff,l1)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
N:m.G0=a1- -64
c:fs=m.G0
m.G0=fs+32
return
v:base.Wasm_trap_unreachable()
for{}
w:V= *_i32(a,uint32(l0))
cI= *_i32(a,uint32(V)+12)
y=cI+int32(uint32(l2)>>12)&1048574
cJ=int32(*_u16(a,uint32(y)))
cK=int32(*_u16(a,uint32(y)+2))
z=cJ<<16|cK
a2=192
if z&a2!=a2{goto O
}
switch z&15-10{case 0:goto P
case 1:goto Q
default:case 3:a3= -1
goto R
}
O:a3=z
R:A=a3
l:if l3&207==200{goto S
}
dv= *_i32(a,uint32(l0))
Fn33051(m,l0,dv,l1,y+4)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
n=A
h=l3
goto f
Q:cN= *_i32(a,uint32(V)+4)
cO= *_i32(a,uint32(cN))
A=cO
goto l
P:cL= *_i32(a,uint32(V)+4)
cM= *_i32(a,uint32(cL+int32(uint32(z)>>11)&2097148))
A=cM
goto l
S:W= *_i32(a,uint32(l0)+4)
cP= *_i32(a,uint32(W)+12)
X=cP+int32(uint32(l3)>>12)&1048574
cQ=int32(*_u16(a,uint32(X)))
cR=int32(*_u16(a,uint32(X)+2))
B=cQ<<16|cR
a4=192
if B&a4!=a4{goto T
}
switch B&15-10{case 0:goto U
case 1:goto V
default:case 3:a5= -1
goto W
}
T:a5=B
W:Y=a5
m:a6=4
cW=m.G0
c=cW-288
m.G0=c
*_i32(a,uint32(c)+184)=y+a6
C=l0+80
q=Fn34966(m,c+188,c+184,C)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
cY= *_i32(a,uint32(c)+184)
*_i32(a,uint32(c)+12)=cY
*_i32(a,uint32(c)+80)=X+a6
r=Fn34966(m,c+84,c+80,C)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0= *_i32(a,uint32(c)+80)
*_i32(a,uint32(c)+8)=c0
a7=l0+12
a8=24
k=c+16
c1=65535
*_u16(a,uint32(k)+6)=uint16(c1)
c2=34
*_u16(a,uint32(k)+4)=uint16(c2)
*_i32(a,uint32(k))=26254004
Z=0
n:aa=Z
ab=0
X:if ab==0{goto Y
}
f=ab
Z:if aa==0{goto aa
}
D=aa
ab:if k!=f{goto ac
}
if D==k{goto ad
}
l=D
o:ac=int32(*_i16(a,uint32(f)+4))
ba=int32(*_u16(a,uint32(l)+4))
if ba&1!=0{goto ae
}
ad=0
c7= *_i32(a,uint32(f)+8)
if ac<ad{goto af
}
E=ac>>5
ag:c8= *_i32(a,uint32(l)+16)
ae=base.I32_extend16_s(ba)
if ae&2!=0{goto ah
}
af=c8
ai:c9= *_i32(a,uint32(l)+8)
if ae<0{goto aj
}
s=ae>>5
ak:bb=0
if bb<s{goto al
}
ag=bb
am:bc=int32(*_u16(a,uint32(f)+4))
if bc&1!=0{u=255
goto d
}
da= *_i32(a,uint32(f)+8)
ah=base.I32_extend16_s(bc)
if ah<0{goto an
}
F=ah>>5
ao:if ad<F{goto ap
}
ai=F
aq:bd=F-ai
if E<bd{goto ar
}
be=bd
as:bf=0
if bf<=E{goto at
}
o=bf
au:if af==0{goto av
}
db= *_i32(a,uint32(f)+16)
bg=s&(s>>31)<<1
aj=af+bg
if ag<0{goto aw
}
t=ag
ax:dd=base.B2i32(o<t)
ak=base.B2i32(t<o)-dd
if o<t{goto ay
}
al=t
az:if al<=0{u=ak
goto d
}
if ah&2!=0{goto aA
}
bh=db
aB:bi=ai<<1+bh
if bi==aj{u=ak
goto d
}
am=bi
bj=al+1
an=aj
aC:bk=int32(*_u16(a,uint32(am)))
bl=int32(*_u16(a,uint32(an)))
if bk==bl{goto aD
}
u=int32(uint32(bk-bl)>>15)|1
d:ao=base.I32_extend8_s(u)
aE:if 0<=ao{bp=ao
goto p
}
de= *_i32(a,uint32(l0))
df= *_i32(a,uint32(q)+92)
Fn33053(m,l0,de,f,l1,df)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
Z=l
goto n
V:cU= *_i32(a,uint32(W)+4)
cV= *_i32(a,uint32(cU))
Y=cV
goto m
U:cS= *_i32(a,uint32(W)+4)
cT= *_i32(a,uint32(cS+int32(uint32(B)>>11)&2097148))
Y=cT
goto m
a:return
aF:n=A
h=Y
goto f
aG:do=Fn35527(m,a7,f)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
bq=0
dq= *_i32(a,uint32(l0)+20)
br=int32(*_i16(a,uint32(l0)+16))
if br<bq{goto aH
}
bs=br>>5
aI:Fn35564(m,a7,bs)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
ds= *_i32(a,uint32(q)+92)
dt= *_i32(a,uint32(r)+92)
Fn33050(m,l0,l1,ds,dt)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
bt=int32(*_u16(a,uint32(l0)+16))
if bt&1!=0{goto aJ
}
bu=bt&30
aK: *_u16(a,uint32(l0)+16)=uint16(bu)
Z=bq
goto n
Y:c3=Fn34968(m,q,C)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if c3!=0{goto aL
}
a9=k
aM:f=a9
goto Z
aL:a9=q+a8
goto aM
p:if bp!=0{goto aN
}
goto aG
ad:dh=Fn35521(m,k)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
Fn34967(m,r)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
Fn34967(m,q)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
m.G0=c+288
goto aF
aa:c5=Fn34968(m,r,C)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if c5!=0{l=r+a8
goto o
}
D=k
goto ab
ac:l=D
goto o
ae:bp=(ac^ -1)&1
goto p
af:E=c7
goto ag
ah:af=l+6
goto ai
aj:s=c9
goto ak
al:ag=s
goto am
an:F=da
goto ao
ap:ai=ad
goto aq
ar:be=E
goto as
at:o=be
goto au
av:ao=base.I32_extend8_s(base.B2i32(o!=0))
goto aE
aw:dc=Fn35766(m,aj+bg)
a=m.M
t=dc
goto ax
ay:al=o
goto az
aA:bh=f+6
goto aB
aD:bm=2
bn=1
bo=bj-bn
if bn<bo{am=am+bm
bj=bo
an=an+bm
goto aC
}
u=ak
goto d
aN:dl= *_i32(a,uint32(l0)+4)
dm= *_i32(a,uint32(r)+92)
Fn33053(m,l0,dl,l,l1,dm)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
aa=0
ab=f
goto X
aH:bs=dq
goto aI
aJ:bu=2
goto aK
z:dC= *_i32(a,uint32(ap)+4)
dD= *_i32(a,uint32(dC))
ar=dD
goto h
y:dA= *_i32(a,uint32(ap)+4)
dB= *_i32(a,uint32(dA+int32(uint32(G)>>11)&2097148))
ar=dB
goto h
B:as= *_i32(a,uint32(l0))
dG= *_i32(a,uint32(as)+12)
H=dG+int32(uint32(n)>>12)&1048574
if n&256==0{goto aO
}
au=1
aP:if h&207==201{goto aQ
}
Fn33052(m,l0,l1,H+4)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
e=au
g=h
goto g
aO:dH=int32(*_u16(a,uint32(H)+2))
dI=int32(*_u16(a,uint32(H)))
I=dH|dI<<16
bx=192
if I&bx!=bx{goto aR
}
switch I&15-10{case 0:goto aS
case 1:goto aT
default:case 3:by= -1
goto aU
}
aR:by=I
aU:at=by
q:au=at
goto aP
aT:dL= *_i32(a,uint32(as)+4)
dM= *_i32(a,uint32(dL))
at=dM
goto q
aS:dJ= *_i32(a,uint32(as)+4)
dK= *_i32(a,uint32(dJ+int32(uint32(I)>>11)&2097148))
at=dK
goto q
aQ:av= *_i32(a,uint32(l0)+4)
dN= *_i32(a,uint32(av)+12)
aw=dN+int32(uint32(h)>>12)&1048574
if h&256==0{goto aV
}
bB=1
aW:bC=4
dU=m.G0
b=dU-352
m.G0=b
*_i32(a,uint32(b)+184)=H+bC
K=l0+80
L=Fn34966(m,b+188,b+184,K)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
dW= *_i32(a,uint32(b)+184)
*_i32(a,uint32(b)+12)=dW
*_i32(a,uint32(b)+80)=aw+bC
N=Fn34966(m,b+84,b+80,K)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
dY= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+8)=dY
j=b+16
dZ=65535
*_u16(a,uint32(j)+6)=uint16(dZ)
d0=34
*_u16(a,uint32(j)+4)=uint16(d0)
*_i32(a,uint32(j))=26254004
d1=65535
*_u16(a,uint32(b)+288)=uint16(d1)
d2=Fn35502(m,j,b+288,0,1)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
bD=l0+12
bE=24
ay=0
r:az=ay
aA=0
aX:if aA==0{goto aY
}
d=aA
aZ:if az==0{goto a0
}
O=az
a1:if j!=d{goto a2
}
if O==j{goto a3
}
i=O
s:aB=int32(*_i16(a,uint32(d)+4))
bG=int32(*_u16(a,uint32(i)+4))
if bG&1!=0{goto a4
}
aC=0
d8= *_i32(a,uint32(d)+8)
if aB<aC{goto a5
}
P=aB>>5
a6:d9= *_i32(a,uint32(i)+16)
aD=base.I32_extend16_s(bG)
if aD&2!=0{goto a7
}
aE=d9
a8:ea= *_i32(a,uint32(i)+8)
if aD<0{goto a9
}
v=aD>>5
ba:bH=0
if bH<v{goto bb
}
aF=bH
bc:bI=int32(*_u16(a,uint32(d)+4))
if bI&1!=0{x=255
goto e
}
eb= *_i32(a,uint32(d)+8)
aG=base.I32_extend16_s(bI)
if aG<0{goto bd
}
Q=aG>>5
be:if aC<Q{goto bf
}
aH=Q
bg:bJ=Q-aH
if P<bJ{goto bh
}
bK=bJ
bi:bL=0
if bL<=P{goto bj
}
p=bL
bk:if aE==0{goto bl
}
ec= *_i32(a,uint32(d)+16)
bM=v&(v>>31)<<1
aI=aE+bM
if aF<0{goto bm
}
w=aF
bn:ee=base.B2i32(p<w)
aJ=base.B2i32(w<p)-ee
if p<w{goto bo
}
aK=w
bp:if aK<=0{x=aJ
goto e
}
if aG&2!=0{goto bq
}
bN=ec
br:bO=aH<<1+bN
if bO==aI{x=aJ
goto e
}
aL=bO
bP=aK+1
aM=aI
bs:bQ=int32(*_u16(a,uint32(aL)))
bR=int32(*_u16(a,uint32(aM)))
if bQ==bR{goto bt
}
x=int32(uint32(bQ-bR)>>15)|1
e:aN=base.I32_extend8_s(x)
bu:if 0<=aN{bZ=aN
goto t
}
ef= *_i32(a,uint32(l0)+8)
bV=Fn35514(m,b+288,bD)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
eh=Fn35532(m,bV,l1)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
bW=0
ej= *_i32(a,uint32(d)+8)
bX=int32(*_i16(a,uint32(d)+4))
if bX<bW{goto bv
}
bY=bX>>5
bw:ek=Fn35560(m,eh,d,bW,bY)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
Fn35440(m,ef,ek)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
en=Fn35521(m,bV)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
ay=i
goto r
aV:dO=int32(*_u16(a,uint32(aw)+2))
dP=int32(*_u16(a,uint32(aw)))
J=dO|dP<<16
bz=192
if J&bz!=bz{goto bx
}
switch J&15-10{case 0:goto by
case 1:goto bz
default:case 3:bA= -1
goto bA
}
bx:bA=J
bA:ax=bA
u:bB=ax
goto aW
bz:dS= *_i32(a,uint32(av)+4)
dT= *_i32(a,uint32(dS))
ax=dT
goto u
by:dQ= *_i32(a,uint32(av)+4)
dR= *_i32(a,uint32(dQ+int32(uint32(J)>>11)&2097148))
ax=dR
goto u
bB:e=au
g=bB
goto g
bC: *_i32(a,uint32(l0)+76)=d
eD= *_i32(a,uint32(L)+92)
eE= *_i32(a,uint32(N)+92)
Fn33050(m,l0,l1,eD,eE)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
b4=0
*_i32(a,uint32(l0)+76)=b4
ay=b4
goto r
aY:d4=Fn34968(m,L,K)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if d4!=0{goto bD
}
bF=j
bE:d=bF
goto aZ
bD:bF=L+bE
goto bE
t:if bZ!=0{goto bF
}
goto bC
a3:ep=Fn35521(m,j)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
Fn34967(m,N)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
Fn34967(m,L)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
m.G0=b+352
goto bB
a0:d6=Fn34968(m,N,K)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
if d6!=0{i=N+bE
goto s
}
O=j
goto a1
a2:i=O
goto s
a4:bZ=(aB^ -1)&1
goto t
a5:P=d8
goto a6
a7:aE=i+6
goto a8
a9:v=ea
goto ba
bb:aF=v
goto bc
bd:Q=eb
goto be
bf:aH=aC
goto bg
bh:bK=P
goto bi
bj:p=bK
goto bk
bl:aN=base.I32_extend8_s(base.B2i32(p!=0))
goto bu
bm:ed=Fn35766(m,aI+bM)
a=m.M
w=ed
goto bn
bo:aK=p
goto bp
bq:bN=d+6
goto br
bt:bS=2
bT=1
bU=bP-bT
if bT<bU{aL=aL+bS
bP=bU
aM=aM+bS
goto bs
}
x=aJ
goto e
bv:bY=ej
goto bw
bF:et= *_i32(a,uint32(l0)+8)
b0=Fn35514(m,b+288,bD)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
ev=Fn35532(m,b0,l1)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
b1=0
ex= *_i32(a,uint32(i)+8)
b2=int32(*_i16(a,uint32(i)+4))
if b2<b1{goto bG
}
b3=b2>>5
bH:ey=Fn35560(m,ev,i,b1,b3)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
Fn35440(m,et,ey)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
eB=Fn35521(m,b0)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
az=0
aA=d
goto aX
bG:b3=ex
goto bH
E:eM= *_i32(a,uint32(aO)+4)
eN= *_i32(a,uint32(eM))
aQ=eN
goto i
D:eK= *_i32(a,uint32(aO)+4)
eL= *_i32(a,uint32(eK+int32(uint32(R)>>11)&2097148))
aQ=eL
goto i
G:cd=cc-4
ce=251
cf=base.I32_div_s(cd,ce)
cj=cf
ck=(cd-cf*ce)<<16+262144
goto H
I:aT= -1
goto J
M:a0=l1-44032
cA=base.I32_div_s(a0,int32(28))
e1= *_i32(a,uint32(l0)+8)
e2=base.I32_div_s(a0,int32(588))
e3=Fn35425(m,e1,(e2+4352)&65535)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
if e3!=0{goto b
}
e5= *_i32(a,uint32(l0)+8)
e6=base.I32_rem_s(cA,int32(21))
e7=Fn35425(m,e5,e6+4449)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
if e7!=0{goto b
}
cB=a0-cA*28
if cB==0{goto c
}
e9= *_i32(a,uint32(l0)+8)
fa=Fn35425(m,e9,cB+4519)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
if fa!=0{goto b
}
goto c
L:ct=8
cu=31
aX=int32(uint32(e)>>(uint(ct)%32))&cu
if aX!=int32(uint32(g)>>(uint(ct)%32))&cu{goto b
}
if aX==0{goto c
}
eX= *_i32(a,uint32(l0)+4)
eY= *_i32(a,uint32(eX)+8)
cv=10
cw=4194296
eZ= *_i32(a,uint32(l0))
e0= *_i32(a,uint32(eZ)+8)
aY=e0+int32(uint32(e)>>(uint(cv)%32))&cw
aZ=eY+int32(uint32(g)>>(uint(cv)%32))&cw
cx=aX
bI:ft= *_i64(a,uint32(aY))
fu= *_i64(a,uint32(aZ))
if ft!=fu{goto b
}
cy=8
cz=cx-1
if cz!=0{aY=aY+cy
aZ=aZ+cy
cx=cz
goto bI
}
goto c
K:cm=8
cn=31
aU=int32(uint32(e)>>(uint(cm)%32))&cn
if aU!=int32(uint32(g)>>(uint(cm)%32))&cn{goto b
}
if aU==0{goto c
}
eR= *_i32(a,uint32(l0)+4)
eS= *_i32(a,uint32(eR)+4)
co=11
cp=2097148
eT= *_i32(a,uint32(l0))
eU= *_i32(a,uint32(eT)+4)
aV=eU+int32(uint32(e)>>(uint(co)%32))&cp
aW=eS+int32(uint32(g)>>(uint(co)%32))&cp
cq=aU
bJ:eV= *_i32(a,uint32(aV))
eW= *_i32(a,uint32(aW))
if eV!=eW{goto b
}
cr=4
cs=cq-1
if cs!=0{aV=aV+cr
aW=aW+cr
cq=cs
goto bJ
}
goto c
k:S=Fn35514(m,a1,l0+12)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
fj=Fn35532(m,S,l1)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
T= *_i32(a,uint32(l0)+76)
if T!=0{goto bK
}
bL:fo= *_i32(a,uint32(l0)+8)
Fn35440(m,fo,S)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
fq=Fn35521(m,S)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
goto N
bK:cC=0
fl= *_i32(a,uint32(T)+8)
cD=int32(*_i16(a,uint32(T)+4))
if cD<cC{goto bM
}
cE=cD>>5
bN:fm=Fn35560(m,S,T,cC,cE)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
goto bL
bM:cE=fl
goto bN
}
func Fn33468(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var T,bk,bl,bm,e,bn,bo,bp,bq,br,y,av,bs,aw,z,ax int32
var U,bt,bu,I,bv,ay,V,bw,bx,A,J,az,W,aA,by,aB int32
var bz,bA,aC,aD,aE,K,aF,d,bB,h,bC,bD,bE,bF,aG,bG int32
var X,bH,bI,bJ,bK,bL,Y,bM,B,aH,bN,bO,bP,bQ,Z,bR int32
var bS,bT,bU,bV,bW,bX,aI,bY,bZ,b0,b1,aJ,b2,b3,b4,b5 int32
var aa,b6,b7,b8,b9,ca,f,cb,cc,cd,ce,cf,cg,ch,ci,cj int32
var k,aK,aL,ab,ck,v,aM,L,aN,cl,aO,aP,aQ,b,l,n int32
var aR,ac,cm,w,cn,co,cp,cq,cr,ad,cs,ct,cu,cv,cw,ae int32
var cx,cy,cz,cA,cB,o,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL int32
var g,cM,cN,C,u,af,cO,aS,D,aT,ag,cP,cQ,N,cR,ah int32
var cS,cT,E,O,aU,ai,aV,cU,aW,cV,cW,aX,aj,p,q,cX int32
var aY,i,aZ,ak,cY,cZ,c0,F,c1,a0,c2,P,al,c3,c4,c5 int32
var G,c6,c7,c8,c9,j,da,a1,a2,x,db,H,a3,Q,a4,dc int32
var a5,a6,a7,c,r,s,a8,dd,am,a9,an,de,df,ba,bb,bc int32
var dg,dh,bd,ao,di,dj,be,dk,dl,bf,dm,R,ap,dn,do,dp int32
var S,dq,dr,ds,dt,aq,du,dv,dw,dx,dy,bg,bh,dz,ar,dA int32
var dB,dC,dD,dE,as,dF,dG,dH,dI,dJ,bi,dK,dL,bj,at,au int32
var dM,dN,dO,t,dP,dQ,dR int32
_,_,_,_,_,_,_,_,_,_=cp,ct,cy,cC,cM,de,di,dv,dB,dG
T=0
bk=m.G0
bl=m.G4
if bk-bl<65536{goto A
}
bm=m.G0
e=bm-112
m.G0=e
*_i32(a,uint32(e)+108)=l1
bn= *_i32(a,uint32(l4))
if 0<bn{goto f
}
bo= *_i32(a,uint32(l2))
bp= *_i32(a,uint32(bo)+44)
m.T0[bp].(func(*base.Module,int32,int32,int32))(m,e+84,l2,l4)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(l4))
if 0<br{goto f
}
y=e+84
av=0
bs= *_i32(a,uint32(y)+16)
if bs<=av{aD=av
goto B
}
aw= *_i32(a,uint32(y))
if aw!=0{goto C
}
I= *_i32(a,uint32(l2)+4)
bv= *_i32(a,uint32(y)+4)
ay=0
V= *_i32(a,uint32(bv+ay))
if ay<=V{goto D
}
bx= *_i32(a,uint32(I)+12)
A=I
J=bx+V&2147483647
h: *_i32(a,uint32(e+108))=J
az= *_i32(a,uint32(y)+8)
if az!=0{goto E
}
bz= *_i32(a,uint32(y)+12)
bA= *_i32(a,uint32(bz+0))
aC=bA
F: *_i32(a,uint32(l2)+12)=aC
aD=1
B:if aD!=0{goto G
}
p=T
H:q=l0+220
cX= *_i32(a,uint32(l0)+224)
aY=cX
I:if aY<=0{goto l
}
i=0
aZ=1
m:ak=0
if i<ak{F=ak
goto n
}
cY= *_i32(a,uint32(q)+4)
if cY<=i{F=ak
goto n
}
cZ= *_i32(a,uint32(q)+12)
c0= *_i32(a,uint32(cZ+i<<2))
F=c0
n:c1= *_i32(a,uint32(l0)+4)
a0=Fn35250(m,c1,F)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if a0!=0{goto J
}
dl= *_i32(a,uint32(l0)+116)
bf=Fn35250(m,dl,F)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if bf!=0{goto K
}
bg=i+2
bh= *_i32(a,uint32(l0)+224)
if bg<bh{i=bg
goto m
}
if aZ&1!=0{goto l
}
at=bh
L:if at!=0{aY=at
goto I
}
l:if p==0{goto f
}
au= *_i32(a,uint32(l0)+372)
if au!=0{goto M
}
o: *_i32(a,uint32(l0)+372)=p
f:m.G0=e+112
return
A:base.Wasm_trap_unreachable()
for{}
a:return
d:if t==0{goto f
}
dP= *_i32(a,uint32(t))
dQ= *_i32(a,uint32(dP)+4)
m.T0[dQ].(func(*base.Module,int32))(m,t)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
goto f
C:z= *_i32(a,uint32(l2)+4)
ax= *_i32(a,uint32(z)+20)
U=int32(*_u16(a,uint32(aw+0)))
if!(U<ax){bu= *_i32(a,uint32(z)+12)
A=z
J=bu+U-ax
goto h
}
bt= *_i32(a,uint32(z)+4)
A=z
J=bt+U
goto h
D:bw= *_i32(a,uint32(I)+4)
A=I
J=bw+V
goto h
E:W=int32(*_u16(a,uint32(az+0)))
aA= *_i32(a,uint32(A)+32)
if aA<=W{goto N
}
aB=W
O:aC=aB|1610612736
goto F
N:by= *_i32(a,uint32(A)+28)
aB=by+(W-aA)
goto O
G:aE=l0+220
K=l0+376
aF=T
d=T
P:bB= *_i32(a,uint32(e)+108)
h=Fn35512(m,e+20,bB,-1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD=Fn33469(m,l0,h,l2,l4)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(l4))
if 0<bF{o=d
goto c
}
switch bD-1{case 0:goto Q
case 1:g=d
goto b
case 2:goto R
default:}
bS= *_i32(a,uint32(l0)+4)
bT=Fn35250(m,bS,K)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT!=0{g=d
goto b
}
bV= *_i32(a,uint32(l0)+116)
bW=Fn35250(m,bV,K)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW!=0{g=d
goto b
}
aI=Fn35520(m,K)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if aI!=0{goto p
}
bZ= *_i32(a,uint32(l4))
if 0<bZ{goto p
}
*_i32(a,uint32(l4))=7
p:Fn35879(m,aE,aI,l4)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(l4))
if 0<b1{o=d
goto c
}
aJ=Fn35520(m,h)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if aJ!=0{goto q
}
b3= *_i32(a,uint32(l4))
if 0<b3{goto q
}
*_i32(a,uint32(l4))=7
q:Fn35879(m,aE,aJ,l4)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5= *_i32(a,uint32(l4))
if 0<b5{o=d
goto c
}
g=d
b:cM=Fn35521(m,h)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
C=e+84
u=aF+1
af=0
if u<af{aj=af
goto r
}
cO= *_i32(a,uint32(C)+16)
if cO<=u{aj=af
goto r
}
aS= *_i32(a,uint32(C))
if aS!=0{goto S
}
N= *_i32(a,uint32(l2)+4)
cR= *_i32(a,uint32(C)+4)
ah= *_i32(a,uint32(cR+u<<2))
if 0<=ah{goto T
}
cT= *_i32(a,uint32(N)+12)
E=N
O=cT+ah&2147483647
i: *_i32(a,uint32(e+108))=O
aU= *_i32(a,uint32(C)+8)
if aU!=0{goto U
}
cV= *_i32(a,uint32(C)+12)
cW= *_i32(a,uint32(cV+u<<2))
aX=cW
V: *_i32(a,uint32(l2)+12)=aX
aj=1
r:if aj!=0{aF=u
d=g
goto P
}
p=g
goto H
W:cE=Fn37990(m,f,25882697)
a=m.M
if cE==0{goto e
}
cF=Fn37990(m,f,25882775)
a=m.M
if cF==0{goto e
}
cG=Fn37990(m,f,25882702)
a=m.M
if cG==0{goto e
}
cH=Fn37990(m,f,25882766)
a=m.M
if cH==0{goto e
}
cI=Fn37990(m,f,25882677)
a=m.M
if cI==0{goto e
}
cJ=Fn37990(m,f,25882386)
a=m.M
if cJ==0{goto e
}
cK=Fn37990(m,f,25882455)
a=m.M
if cK!=0{g=d
goto b
}
e:Fn33470(m,l0,h,f,l2,l4)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
g=d
goto b
c:cC=Fn35521(m,h)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
t=o
goto d
R:aa= *_i32(a,uint32(l0)+372)
if aa==0{goto j
}
b6= *_i32(a,uint32(aa)+4)
if b6==0{goto j
}
b7=Fn35887(m,aa,h)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if 0<=b7{goto j
}
b9= *_i32(a,uint32(e)+108)
ca=Fn37990(m,b9,25882720)
a=m.M
if ca!=0{g=d
goto b
}
j:f= *_i32(a,uint32(e)+108)
cb=Fn37990(m,f,25882754)
a=m.M
if cb==0{goto s
}
cc=Fn37990(m,f,25882720)
a=m.M
if cc==0{goto s
}
cd=Fn37990(m,f,25882736)
a=m.M
if cd!=0{goto W
}
s:ce= *_i32(a,uint32(l0)+4)
cf=Fn35250(m,ce,h)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf!=0{g=d
goto b
}
ch= *_i32(a,uint32(l2))
ci= *_i32(a,uint32(ch)+40)
m.T0[ci].(func(*base.Module,int32,int32,int32))(m,e+4,l2,l4)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
k= *_i32(a,uint32(e)+12)
aK=k<<6
if 67108863<uint32(k){goto X
}
aL=aK|4
Y:ab=Fn34278(m,aL)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if ab!=0{goto Z
}
ac=0
cm= *_i32(a,uint32(l4))
if ac<cm{w=ac
goto g
}
*_i32(a,uint32(l4))=7
w=ac
g:cn= *_i32(a,uint32(l2))
co= *_i32(a,uint32(cn)+52)
cp=m.T0[co].(func(*base.Module,int32,int32,int32,int32)int32)(m,l2,w,k,l4)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr= *_i32(a,uint32(l0)+4)
ad=Fn34278(m,64)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if ad!=0{goto aa
}
ab:Fn35252(m,cr,ad,w,l4)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw= *_i32(a,uint32(l0)+60)
ae=Fn34278(m,64)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if ae!=0{goto ac
}
ad:Fn35256(m,cw,ae,k,l4)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB= *_i32(a,uint32(l4))
if cB<=0{g=d
goto b
}
o=d
goto c
Q:if d!=0{B=d
goto t
}
aG=Fn34278(m,24)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if aG==0{goto ae
}
X=Fn35873(m,aG,20621,20638,l4)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(l4))
if bI<=0{B=X
goto t
}
bJ= *_i32(a,uint32(X))
bK= *_i32(a,uint32(bJ)+4)
m.T0[bK].(func(*base.Module,int32))(m,X)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Y=0
bM= *_i32(a,uint32(l4))
if Y<bM{o=Y
goto c
}
B=Y
t:aH=Fn35520(m,K)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if aH!=0{goto u
}
bO= *_i32(a,uint32(l4))
if 0<bO{goto u
}
*_i32(a,uint32(l4))=7
u:Fn35879(m,B,aH,l4)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *_i32(a,uint32(l4))
if 0<bQ{o=B
goto c
}
g=B
goto b
ae:Z=0
bR= *_i32(a,uint32(l4))
if Z<bR{o=Z
goto c
}
*_i32(a,uint32(l4))=7
o=Z
goto c
X:aL= -1
goto Y
Z: *_i32(a,uint32(ab))=k
v=ab+4
if k==0{w=v
goto g
}
aM=k&7
if aM!=0{goto af
}
aQ=v
ag:if uint32((k-1)&67108863)<7{w=v
goto g
}
b=aQ
ah:l=2
*_u16(a,uint32(b+452))=uint16(l)
n=26254004
*_i32(a,uint32(b+448))=n
*_u16(a,uint32(b+388))=uint16(l)
*_i32(a,uint32(b+384))=n
*_u16(a,uint32(b+324))=uint16(l)
*_i32(a,uint32(b+320))=n
*_u16(a,uint32(b+260))=uint16(l)
*_i32(a,uint32(b+256))=n
*_u16(a,uint32(b+196))=uint16(l)
*_i32(a,uint32(b+192))=n
*_u16(a,uint32(b+132))=uint16(l)
*_i32(a,uint32(b+128))=n
*_u16(a,uint32(b+68))=uint16(l)
*_i32(a,uint32(b- -64))=n
*_u16(a,uint32(b+4))=uint16(l)
*_i32(a,uint32(b))=n
aR=b+512
if aR!=v+aK{b=aR
goto ah
}
w=v
goto g
af:L=v
aN=aM
ai:cl=2
*_u16(a,uint32(L+4))=uint16(cl)
*_i32(a,uint32(L))=26254004
aO=L- -64
aP=aN-1
if aP!=0{L=aO
aN=aP
goto ai
}
aQ=aO
goto ag
aa:ct=Fn35514(m,ad,h)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto ab
ac:cy=Fn35514(m,ae,h)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
goto ad
S:D= *_i32(a,uint32(l2)+4)
aT= *_i32(a,uint32(D)+20)
ag=int32(*_u16(a,uint32(aS+u<<1)))
if!(ag<aT){cQ= *_i32(a,uint32(D)+12)
E=D
O=cQ+ag-aT
goto i
}
cP= *_i32(a,uint32(D)+4)
E=D
O=cP+ag
goto i
T:cS= *_i32(a,uint32(N)+4)
E=N
O=cS+ah
goto i
U:ai=int32(*_u16(a,uint32(aU+u<<1)))
aV= *_i32(a,uint32(E)+32)
if aV<=ai{goto aj
}
aW=ai
ak:aX=aW|1610612736
goto V
aj:cU= *_i32(a,uint32(E)+28)
aW=cU+(ai-aV)
goto ak
v:Fn35884(m,q,bi)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
Fn35884(m,q,i)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
bj= *_i32(a,uint32(l0)+224)
if i<bj{aZ=0
goto m
}
at=bj
goto L
w:dJ= *_i32(a,uint32(l4))
if 0<dJ{t=p
goto d
}
bi=P
goto v
k:dz= *_i32(a,uint32(l0)+4)
ar=Fn34278(m,64)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if ar!=0{goto al
}
am:Fn35252(m,dz,ar,H,l4)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE= *_i32(a,uint32(l0)+60)
as=Fn34278(m,64)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if as!=0{goto an
}
ao:Fn35256(m,dE,as,j,l4)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
goto w
J:P=i+1
al=0
if P<al{G=al
goto x
}
c3= *_i32(a,uint32(q)+4)
if c3<=P{G=al
goto x
}
c4= *_i32(a,uint32(q)+12)
c5= *_i32(a,uint32(c4+P<<2))
G=c5
x:c6= *_i32(a,uint32(l0)+4)
c7=Fn35250(m,c6,G)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
if c7!=0{goto w
}
c9= *_i32(a,uint32(l0)+60)
j=Fn35250(m,c9,F)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
a1=j<<6
if 67108863<uint32(j){goto ap
}
a2=a1|4
aq:x=Fn34278(m,a2)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if x!=0{goto ar
}
dg= *_i32(a,uint32(l4))
if 0<dg{t=p
goto d
}
*_i32(a,uint32(l4))=7
t=p
goto d
y:bd= *_i32(a,uint32(x))
if bd!=0{goto as
}
at:Fn33742(m,x)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
t=p
goto d
au:dh= *_i32(a,uint32(l4))
if dh<=0{goto k
}
goto y
ap:a2= -1
goto aq
ar: *_i32(a,uint32(x))=j
H=x+4
if j==0{goto au
}
a3=j&7
if a3!=0{goto av
}
a7=H
aw:if 7<=uint32((j-1)&67108863){goto ax
}
ay:dd= *_i32(a,uint32(l4))
if 0<dd{goto y
}
if j<=0{goto k
}
am=H
a9=j+1
an=a0
az:de=Fn35527(m,am,an)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
ba= -64
bb=1
bc=a9-bb
if uint32(bb)<uint32(bc){am=am-ba
a9=bc
an=an-ba
goto az
}
goto k
av:Q=H
a4=a3
aA:dc=2
*_u16(a,uint32(Q+4))=uint16(dc)
*_i32(a,uint32(Q))=26254004
a5=Q- -64
a6=a4-1
if a6!=0{Q=a5
a4=a6
goto aA
}
a7=a5
goto aw
ax:c=a7
aB:r=2
*_u16(a,uint32(c+452))=uint16(r)
s=26254004
*_i32(a,uint32(c+448))=s
*_u16(a,uint32(c+388))=uint16(r)
*_i32(a,uint32(c+384))=s
*_u16(a,uint32(c+324))=uint16(r)
*_i32(a,uint32(c+320))=s
*_u16(a,uint32(c+260))=uint16(r)
*_i32(a,uint32(c+256))=s
*_u16(a,uint32(c+196))=uint16(r)
*_i32(a,uint32(c+192))=s
*_u16(a,uint32(c+132))=uint16(r)
*_i32(a,uint32(c+128))=s
*_u16(a,uint32(c+68))=uint16(r)
*_i32(a,uint32(c- -64))=s
*_u16(a,uint32(c+4))=uint16(r)
*_i32(a,uint32(c))=s
a8=c+512
if a8!=H+a1{c=a8
goto aB
}
goto ay
as:ao=bd<<6
aC:di=Fn35521(m,ao+(x-60))
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
be=ao+ -64
if be!=0{ao=be
goto aC
}
goto at
K:R=i+1
ap=0
if R<ap{S=ap
goto z
}
dn= *_i32(a,uint32(q)+4)
if dn<=R{S=ap
goto z
}
do= *_i32(a,uint32(q)+12)
dp= *_i32(a,uint32(do+R<<2))
S=dp
z:dq= *_i32(a,uint32(l0)+116)
dr=Fn35250(m,dq,S)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if dr==0{goto aD
}
aE:dy= *_i32(a,uint32(l4))
if 0<dy{t=p
goto d
}
bi=R
goto v
aD:dt= *_i32(a,uint32(l0)+116)
aq=Fn34278(m,64)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if aq!=0{goto aF
}
aG:Fn35252(m,dt,aq,bf,l4)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
goto aE
aF:dv=Fn35514(m,aq,S)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
goto aG
al:dB=Fn35514(m,ar,G)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
goto am
an:dG=Fn35514(m,as,G)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
goto ao
M:dM= *_i32(a,uint32(au))
dN= *_i32(a,uint32(dM)+4)
m.T0[dN].(func(*base.Module,int32))(m,au)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto o
goto o
}
func Fn35025(m*base.Module,l0 int32,l1 int32){a:=m.M
var X,dh,b,aB,di,q,bQ,f,dj,l,aC,bR,bS,aD,L,N int32
var O,e,P,d,aE,Q,aF,aG,aH,bT,aI,aJ,R,bU,c,Y int32
var C,dk,bV,aK,bW,bX,aL,aM,dl,aN,dm,dn,do,dp,dq,dr int32
var D,bY,aO,bZ,b0,ds,dt,du,aP,Z,t,r,z,i,A,aa int32
var ab,dv,b1,aQ,dw,b2,dx,b3,aR,b4,b5,dy,b6,aS,dz,aT int32
var b7,G,dA,ac,dB,aU,aV,b8,b9,aW,aX,ad,dC,dD,ca,cb int32
var cc,dE,cd,S,dF,ce,cf,cg,H,dG,ae,dH,aY,aZ,ch,ci int32
var af,cj,ck,a0,dI,cl,ag,ah,ai,aj,a1,dJ,cm,cn,j,k int32
var g,n,h,co,a2,cp,dK,cq,cr,dL,dM,cs,E,a3,ct,dN int32
var dO,cu,dP,dQ,dR,dS,T,cv,dT,dU,dV,dW,dX,cw,a4,cx int32
var a5,cy,ak,dY,dZ,al,am,an,cz,a6,I,a7,a8,a9,ba,d0 int32
var bb,bc,ao,bd,be,bf,bg,bh,d1,bi,bj,bk,ap,bl,bm,bn int32
var bo,bp,U,aq,B,cA,cB,bq,cC,br,d2,bs,cD,cE,cF,cG int32
var cH,cI,u,cJ,v,d3,cK,d4,cL,d5,cM,d6,cN,d7,cO,d8 int32
var cP,d9,cQ,ea,ar,cR,eb,bt,s,bu,bv,ec,cS,bw,ed,cT int32
var bx,ee,ef,as,eg,cU,cV,eh,J,cW,by,cX,F,at,bz,bA int32
var bB,ei,bC,bD,au,bE,bF,bG,bH,bI,ej,bJ,bK,bL,av,bM int32
var aw,ax,ay,az,K,V,w,cY,cZ,bN,c0,bO,ek,bP,c1,c2 int32
var c3,c4,c5,c6,x,c7,y,el,c8,em,c9,en,da,eo,db,ep int32
var dc,eq,dd,er,de,es,aA,df,dg,et,o,p,W int32
_,_,_=dt,du,dJ
X=0
dh=m.G0
b=dh-32
m.G0=b
aB= *_i32(a,uint32(l0)+12)
di= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(l0)+20)
bQ= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+4)
dj= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+24)=dj
l= *_i32(a,uint32(f)+8)
aC=l+54
bR= *_i32(a,uint32(f)+56)
if bR==X{goto D
}
if uint32(bQ)<uint32(q){goto E
}
D:bS=0
F:L=bS
O=bR
P=di
aE=bQ
aF=X
aH=X
aI=X
aD=L
N=O
e=P
d=aE
Q=aF
aG=aH
bT=aI
n:if aD==0{goto G
}
if uint32(aB)<=uint32(e){goto H
}
bU=int32(*_u16(a,uint32(e)))
if bU&64512==56320{goto I
}
*_i32(a,uint32(f)+56)=N
*_i32(a,uint32(l1))=12
o=e
p=d
a: *_i32(a,uint32(l0)+16)=p
*_i32(a,uint32(l0)+8)=o
m.G0=b+32
return
E:bS=1
goto F
c:L=0
O=c
P=C
aE=W
aF=bu
aH=bv
aD=L
N=O
e=P
d=aE
Q=aF
aG=aH
goto n
f:switch s-1{case 0:goto J
case 1:goto K
default:}
L:eh= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+28)=d
J=b+16
cW=b+28
by=b+24
if uint32(c)<65536{goto M
}
cX= -2
N:F= *_i32(a,uint32(cW))
if by==0{goto o
}
at= *_i32(a,uint32(by))
if at==0{goto o
}
if s<=0{goto O
}
if uint32(F)<uint32(q){goto P
}
aw=J
ax=F
ay=s
az=at
g: *_i32(a,uint32(by))=az
K=aw
V=ax
w=ay
e: *_i32(a,uint32(cW))=V
if 0<w{goto Q
}
R:dg= *_i32(a,uint32(b)+28)
et= *_i32(a,uint32(l1))
if et<=0{W=dg
goto c
}
o=C
p=dg
goto a
S:bt=0
*_u16(a,uint32(aC)+4)=uint16(bt)
*_i32(a,uint32(aC))=bt
s=aK
bu=bt
bv=Y
goto f
T: *_i32(a,uint32(l1))=15
o=e
p=d
goto a
p:dU= *_i32(a,uint32(l1))
if 0<dU{o=e
p=d
goto a
}
dV=int32(*_u8(a,uint32(l)+58))
if dV==0{o=e
p=d
goto a
}
dW=int32(*_u8(a,uint32(l0)+2))
if dW==0{o=e
p=d
goto a
}
if uint32(e)<uint32(aB){o=e
p=d
goto a
}
dX= *_i32(a,uint32(f)+56)
if dX!=0{o=e
p=d
goto a
}
cw=0
*_u8(a,uint32(l)+58)=uint8(cw)
a4= *_i32(a,uint32(l0)+8)
cx=e-a4
a5=cx>>1
if a5<=cw{goto U
}
cy=1
ak=a5-cy
dY=int32(*_u16(a,uint32(a4+ak<<(uint(cy)%32))))
if dY&64512!=56320{al=ak
goto h
}
if ak!=0{goto V
}
W:al=a5-2
h: *_i32(a,uint32(b)+28)=d
am=26227236
an=1
cz=b+28
a6=b+24
I= *_i32(a,uint32(cz))
if a6==0{goto q
}
a7= *_i32(a,uint32(a6))
if a7==0{goto q
}
if uint32(I)<uint32(q){goto X
}
bm=am
bn=I
bo=an
bp=a7
r: *_i32(a,uint32(a6))=bp
U=bm
aq=bn
B=bo
i: *_i32(a,uint32(cz))=aq
if 0<B{goto Y
}
Z:eb= *_i32(a,uint32(b)+28)
o=e
p=eb
goto a
H: *_i32(a,uint32(f)+56)=N
goto p
s:if c<=127{goto aa
}
if Q==0{goto ab
}
if Q<=0{goto j
}
D=Q
d:bY=int32(uint32(c)>>10)
aO=c&15
bZ=int32(65536)<<(uint(aO)%32)
b0=int32(uint32(c)>>4)&63
ds=int32(*_u8(a,uint32(f)+35))
dt=base.B2i32(uint32(c-57344)<6400)
du=base.B2i32(131071<uint32(c-983040))
aP=0
Z=1
t=aP
r=aP
z=Y
i=ds
A=aP
ac:aa=int32(*_i8(a,uint32(Z+b+12)))
if aa<=0{goto ad
}
if 32<=uint32(aa){goto ae
}
ad= *_i32(a,uint32(l+aa<<2))
if 65536<=uint32(c){goto af
}
ag:dD= *_i32(a,uint32(ad)+188)
ca= *_i32(a,uint32(ad)+52)
cb=2
cc=1
dE=int32(*_u16(a,uint32(ca+bY<<(uint(cc)%32))))
cd= *_i32(a,uint32(ca+b0<<(uint(cb)%32)+dE<<(uint(cb)%32)))
S=int32(*_u16(a,uint32(dD+cd<<5&2097120+aO<<(uint(cc)%32))))
dF=base.B2i32(uint32(S)<256)
if cd&bZ!=0{goto ah
}
if i!=0{goto t
}
if uint32(c-57344)<6400{goto t
}
if 131071<uint32(c-983040){goto k
}
t:if S==0{goto k
}
if uint32(S)<256{goto ai
}
ce= -2
aj: *_i32(a,uint32(b)+28)=S
cj=ce
ak:ck= -2
if cj!=ck{goto al
}
if r!=0{j=t
k=r
g=z
n=i
h=A
goto b
}
a0=ck
u:dI= *_i32(a,uint32(b)+28)
j=1
k=a0
g=dI
n=0
h=aa
b:if uint32(Z)<uint32(D){goto am
}
an:if k==0{goto j
}
co=255
a2=j&co
cp=aC+a2
dK=int32(*_u8(a,uint32(cp)))
if dK!=h&co{goto ao
}
E=0
a3=b+16
ct=D
ap:dN=int32(*_u8(a,uint32(l)+58))
if a2==dN{T=E
goto l
}
switch j&255-1{case 0:goto aq
case 1:goto ar
default:}
dR=27
*_u8(a,uint32(b+16+E))=uint8(dR)
dS=79
*_u8(a,uint32(a3)+1)=uint8(dS)
T=E|2
l:cv=8
dT=g<<(uint(cv)%32)|int32(uint32(g&65280)>>(uint(cv)%32))
*_u16(a,uint32(b+16+T))=uint16(dT)
s=T+2
bu=ct
bv=g
goto f
I: *_i32(a,uint32(f)+56)=0
c=N<<10+bU-56613888
Y=bT
C=e+2
goto s
as: *_i32(a,uint32(f)+56)=R
*_i32(a,uint32(l1))=12
o=aJ
p=d
goto a
G:if uint32(aB)<=uint32(e){goto p
}
if uint32(q)<=uint32(d){goto T
}
aJ=e+2
R=int32(*_u16(a,uint32(e)))
if R&63488!=55296{c=R
Y=aG
C=aJ
goto s
}
if R&1024!=0{goto as
}
L=1
O=R
P=aJ
aI=aG
aD=L
N=O
e=P
bT=aI
goto n
aa:if 31<c{goto at
}
if int32(1)<<(uint(c)%32)&134266880!=0{*_i32(a,uint32(f)+56)=c
*_i32(a,uint32(l1))=12
o=C
p=d
goto a
}
at:dk=int32(*_u8(a,uint32(l)+58))
if dk!=0{goto au
}
aK=1
bW=Q
bX=c
av: *_u8(a,uint32(b)+16)=uint8(bX)
switch c-10{case 0,3:goto S
default:s=aK
bu=bW
bv=Y
goto f
}
au:bV=0
*_u8(a,uint32(l)+58)=uint8(bV)
*_u8(a,uint32(b)+17)=uint8(c)
aK=2
bW=bV
bX=15
goto av
j: *_i32(a,uint32(f)+56)=c
*_i32(a,uint32(l1))=10
o=C
p=d
goto a
ab:aL=int32(*_u8(a,uint32(l)+55))
aM=1
dl=base.B2i32(uint32(aM)<uint32(aL))
if uint32(aM)<uint32(aL){goto aw
}
aN=aM
ax: *_u8(a,uint32(b)+13)=uint8(aN)
dm= *_i32(a,uint32(l)+64)
switch dm{case 0:goto ay
case 1:goto az
default:goto j
}
aw:aN=aL
goto ax
az:switch aN-1{case 0:goto aA
case 1:goto aB
default:}
dr=513
*_u16(a,uint32(b)+14)=uint16(dr)
D=3
goto d
ay:if dl!=0{do=1
*_u8(a,uint32(b)+14)=uint8(do)
D=2
goto d
}
dn=33
*_u8(a,uint32(b)+14)=uint8(dn)
D=2
goto d
aB:dq=8449
*_u16(a,uint32(b)+14)=uint16(dq)
D=3
goto d
aA:dp=545
*_u16(a,uint32(b)+14)=uint16(dp)
D=3
goto d
ad:j=t
k=r
g=z
n=i
h=A
goto b
v:ai= *_i32(a,uint32(b)+28)
aj=int32(uint32(ai)>>16)-96
switch aj&255-33{case 0:j=1
k=ah
g=ai
n=ag
h=aj
goto b
case 1:goto aC
default:}
a1= *_i32(a,uint32(l)+64)
dJ=base.B2i32(a1==1)
if a1==1{goto aD
}
cm=t
aE:if a1==1{goto aF
}
cn=0
aG:j=cm
k=cn
g=ai
n=ag
h=aj
goto b
w:if cl!= -3{goto aH
}
if r!=0{goto aI
}
ag=0
ah= -2
goto v
ae:ab= *_i32(a,uint32(l)+12)
if 65536<=uint32(c){goto aJ
}
aK:b1=3
aQ=2
dw= *_i32(a,uint32(ab)+188)
b2= *_i32(a,uint32(ab)+52)
dx=int32(*_u16(a,uint32(b2+bY<<1)))
b3= *_i32(a,uint32(b2+b0<<(uint(aQ)%32)+dx<<(uint(aQ)%32)))
aR=dw+(b3<<4&1048560|aO)*b1
b4=int32(*_u8(a,uint32(aR)))
if b4!=0{goto aL
}
b5=aQ
aM:dy=int32(*_u8(a,uint32(aR)+1))
b6=dy<<8|b4<<16
if b6!=0{goto aN
}
aS=1
aO:dz=int32(*_u8(a,uint32(aR)+2))
aT=b6|dz
if b3&bZ!=0{goto aP
}
if i!=0{goto x
}
if uint32(c-57344)<6400{goto x
}
if 131071<uint32(c-983040){goto m
}
x:if aT==0{goto m
}
*_i32(a,uint32(b)+28)=aT
cl=0-aS
goto w
y:if aX!=3{cl=aX
goto w
}
ag=i
ah=2
goto v
m:b7= *_i32(a,uint32(ab)+224)
if b7==0{goto aQ
}
G=0
dA=m.G0
ac=dA-16
m.G0=ac
dB=Fn35055(m,b7,c,G,G,G,G,ac+12,base.I32_extend8_s(i),1)
a=m.M
if dB<2{aW=G
goto z
}
aU= *_i32(a,uint32(ac)+12)
aV=int32(uint32(aU)>>24)&31
if 3<uint32(aV){aW=G
goto z
}
*_i32(a,uint32(b+28))=aU&16777215
b8=0
if aU<b8{goto aR
}
b9=b8-aV
aS:aW=b9
z:m.G0=ac+16
aX=aW
goto y
aJ:dv=int32(*_u8(a,uint32(ab)+201))
if dv&1==0{goto m
}
goto aK
aL:b5=b1
goto aM
aN:aS=b5
goto aO
aP: *_i32(a,uint32(b)+28)=aT
aX=aS
goto y
aQ:j=t
k=r
g=z
n=i
h=A
goto b
aR:b9=aV
goto aS
k:cf= *_i32(a,uint32(ad)+224)
if cf==0{goto aT
}
cg=2
H=0
dG=m.G0
ae=dG-16
m.G0=ae
dH=Fn35055(m,cf,c,H,H,H,H,ae+12,base.I32_extend8_s(i),1)
a=m.M
if dH<cg{af=H
goto A
}
aY= *_i32(a,uint32(ae)+12)
aZ=int32(uint32(aY)>>24)&31
if 3<uint32(aZ){af=H
goto A
}
*_i32(a,uint32(b+28))=aY&16777215
ch=0
if aY<ch{goto aU
}
ci=ch-aZ
aV:af=ci
A:m.G0=ae+16
if af==2{a0=cg
goto u
}
cj=af
goto ak
af:dC=int32(*_u8(a,uint32(ad)+201))
if dC&1==0{goto k
}
goto ag
ah: *_i32(a,uint32(b)+28)=S
if dF==0{a0=2
goto u
}
j=t
k=r
g=z
n=i
h=A
goto b
ai:ce= -1
goto aj
aT:j=t
k=r
g=z
n=i
h=A
goto b
aU:ci=aZ
goto aV
al:j=t
k=r
g=z
n=i
h=A
goto b
aH:j=t
k=r
g=z
n=i
h=A
goto b
aI:j=t
k=r
g=z
n=i
h=A
goto b
aC:j=2
k=ah
g=ai
n=ag
h=aj
goto b
aD:cm=3
goto aE
aF:cn=ah
goto aG
am:if k<=0{Z=Z+1
t=j
r=k
z=g
i=n
A=h
goto ac
}
goto an
ao:cq=base.I32_extend8_s(h)
if 3<=cq{goto aW
}
cr=0
aX:dL= *_i32(a,uint32(cq<<2+cr)+uint32(_consts[142]))
dM= *_i32(a,uint32(dL))
*_i32(a,uint32(b)+16)=dM
*_u8(a,uint32(cp))=uint8(h)
if a2!=1{goto aY
}
cs=0
aZ:E=4
a3=b+20
ct=cs
goto ap
aW:cr= -120
goto aX
aY:cs=D
goto aZ
ar:dP=27
*_u8(a,uint32(b+16+E))=uint8(dP)
dQ=78
*_u8(a,uint32(a3)+1)=uint8(dQ)
T=E|2
goto l
aq:dO=14
*_u8(a,uint32(b+16+E))=uint8(dO)
cu=1
*_u8(a,uint32(l)+58)=uint8(cu)
T=E|cu
goto l
U:al= -1
goto h
V:dZ=int32(*_u16(a,uint32(a4+cx-4)))
if dZ&64512!=55296{al=ak
goto h
}
goto W
X:be=am
bf=an
bg=I
bh=a7
a0:d1=int32(*_u8(a,uint32(be)))
*_u8(a,uint32(bg))=uint8(d1)
*_i32(a,uint32(bh))=al
bi=1
bj=bf-bi
bk=bh+4
ap=bg+bi
bl=be+bi
if uint32(bf)<2{bm=bl
bn=ap
bo=bj
bp=bk
goto r
}
if uint32(ap)<uint32(q){be=bl
bf=bj
bg=ap
bh=bk
goto a0
}
bm=bl
bn=ap
bo=bj
bp=bk
goto r
q:if uint32(q)<=uint32(I){goto a1
}
a8=am
a9=an
ba=I
a2:d0=int32(*_u8(a,uint32(a8)))
*_u8(a,uint32(ba))=uint8(d0)
bb=1
bc=a9-bb
ao=ba+bb
bd=a8+bb
if uint32(a9)<2{U=bd
aq=ao
B=bc
goto i
}
if uint32(ao)<uint32(q){a8=bd
a9=bc
ba=ao
goto a2
}
U=bd
aq=ao
B=bc
goto i
a1:U=am
aq=I
B=an
goto i
Y:if f==0{goto B
}
*_u8(a,uint32(f)+63)=uint8(B)
cA=f+76
cB=B&7
if cB==0{goto a3
}
bq=U
cC=cB
br=cA
a4:d2=int32(*_u8(a,uint32(bq)))
*_u8(a,uint32(br))=uint8(d2)
bs=1
cD=br+bs
cE=bq+bs
cF=cC-bs
if cF!=0{bq=cE
cC=cF
br=cD
goto a4
}
cG=cE
cH=cD
cI=B& -8
a5:if uint32(B)<8{goto B
}
u=cG
cJ=cI+8
v=cH
a6:d3=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(v))=uint8(d3)
cK=1
d4=int32(*_u8(a,uint32(u+cK)))
*_u8(a,uint32(v+cK))=uint8(d4)
cL=2
d5=int32(*_u8(a,uint32(u+cL)))
*_u8(a,uint32(v+cL))=uint8(d5)
cM=3
d6=int32(*_u8(a,uint32(u+cM)))
*_u8(a,uint32(v+cM))=uint8(d6)
cN=4
d7=int32(*_u8(a,uint32(u+cN)))
*_u8(a,uint32(v+cN))=uint8(d7)
cO=5
d8=int32(*_u8(a,uint32(u+cO)))
*_u8(a,uint32(v+cO))=uint8(d8)
cP=6
d9=int32(*_u8(a,uint32(u+cP)))
*_u8(a,uint32(v+cP))=uint8(d9)
cQ=7
ea=int32(*_u8(a,uint32(u+cQ)))
*_u8(a,uint32(v+cQ))=uint8(ea)
ar=8
cR=cJ-ar
if ar<cR{u=u+ar
cJ=cR
v=v+ar
goto a6
}
B: *_i32(a,uint32(l1))=15
goto Z
a3:cG=U
cH=cA
cI=B
goto a5
K:bx=d+2
if uint32(q)<uint32(bx){goto L
}
ee=int32(*_u8(a,uint32(b)+16))
*_u8(a,uint32(d))=uint8(ee)
ef=int32(*_u8(a,uint32(b)+17))
*_u8(a,uint32(d)+1)=uint8(ef)
as= *_i32(a,uint32(b)+24)
if as==0{goto a7
}
eg= *_i32(a,uint32(l0)+8)
if uint32(c)<65536{goto a8
}
cU= -2
a9:cV=(C-eg)>>1+cU
*_i32(a,uint32(as))=cV
*_i32(a,uint32(as)+4)=cV
*_i32(a,uint32(b)+24)=as+8
W=bx
goto c
J:ec=int32(*_u8(a,uint32(b)+16))
*_u8(a,uint32(d))=uint8(ec)
cS=d+1
bw= *_i32(a,uint32(b)+24)
if bw==0{W=cS
goto c
}
ed= *_i32(a,uint32(l0)+8)
cT=1
*_i32(a,uint32(bw))=(C-ed)>>(uint(cT)%32)-cT
*_i32(a,uint32(b)+24)=bw+4
W=cS
goto c
a7:W=bx
goto c
a8:cU= -1
goto a9
M:cX= -1
goto N
P:bF=J
bG=s
bH=F
bI=at
ba:ej=int32(*_u8(a,uint32(bF)))
*_u8(a,uint32(bH))=uint8(ej)
*_i32(a,uint32(bI))=(C-eh)>>1+cX
bJ=1
bK=bG-bJ
bL=bI+4
av=bH+bJ
bM=bF+bJ
if uint32(bG)<2{aw=bM
ax=av
ay=bK
az=bL
goto g
}
if uint32(av)<uint32(q){bF=bM
bG=bK
bH=av
bI=bL
goto ba
}
aw=bM
ax=av
ay=bK
az=bL
goto g
o:if s<=0{goto bb
}
if uint32(q)<=uint32(F){goto bc
}
bz=J
bA=s
bB=F
bd:ei=int32(*_u8(a,uint32(bz)))
*_u8(a,uint32(bB))=uint8(ei)
bC=1
bD=bA-bC
au=bB+bC
bE=bz+bC
if uint32(bA)<2{K=bE
V=au
w=bD
goto e
}
if uint32(au)<uint32(q){bz=bE
bA=bD
bB=au
goto bd
}
K=bE
V=au
w=bD
goto e
O:aw=J
ax=F
ay=s
az=at
goto g
bb:K=J
V=F
w=s
goto e
bc:K=J
V=F
w=s
goto e
Q:if f==0{goto C
}
*_u8(a,uint32(f)+63)=uint8(w)
cY=f+76
cZ=w&7
if cZ==0{goto be
}
bN=K
c0=cZ
bO=cY
bf:ek=int32(*_u8(a,uint32(bN)))
*_u8(a,uint32(bO))=uint8(ek)
bP=1
c1=bO+bP
c2=bN+bP
c3=c0-bP
if c3!=0{bN=c2
c0=c3
bO=c1
goto bf
}
c4=c2
c5=c1
c6=w& -8
bg:if uint32(w)<8{goto C
}
x=c4
c7=c6+8
y=c5
bh:el=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(y))=uint8(el)
c8=1
em=int32(*_u8(a,uint32(x+c8)))
*_u8(a,uint32(y+c8))=uint8(em)
c9=2
en=int32(*_u8(a,uint32(x+c9)))
*_u8(a,uint32(y+c9))=uint8(en)
da=3
eo=int32(*_u8(a,uint32(x+da)))
*_u8(a,uint32(y+da))=uint8(eo)
db=4
ep=int32(*_u8(a,uint32(x+db)))
*_u8(a,uint32(y+db))=uint8(ep)
dc=5
eq=int32(*_u8(a,uint32(x+dc)))
*_u8(a,uint32(y+dc))=uint8(eq)
dd=6
er=int32(*_u8(a,uint32(x+dd)))
*_u8(a,uint32(y+dd))=uint8(er)
de=7
es=int32(*_u8(a,uint32(x+de)))
*_u8(a,uint32(y+de))=uint8(es)
aA=8
df=c7-aA
if aA<df{x=x+aA
c7=df
y=y+aA
goto bh
}
C: *_i32(a,uint32(l1))=15
goto R
be:c4=K
c5=cY
c6=w
goto bg
}
func Fn35073(m*base.Module,l0 int32,l1 int32){a:=m.M
var bi,c8,b,bj,c9,da,e,bk,as,db,dc,dd,de,g,bl,df int32
var bm,bn,bo,d,f,bp,aa,bq,dg,dh,h,br,bs,bt,bu,bv int32
var bw,bx,di,dj,dk,at,ab,dl,B,dm,dn,N,do,by,n,O int32
var dp,au,dq,dr,bz,av,ds,dt,bA,aw,bB,du,ax,ay,az,ac int32
var c,i,aA,bC,C,aB,dv,ad,dw,dx,ae,dy,dz,bD,dA,bE int32
var bF,dB,bG,bH,aC,bI,bJ,bK,bL,bM,w,bN,P,dC,bO,x int32
var dD,aD,dE,dF,aE,bP,dG,dH,aF,bQ,bR,bS,dI,D,aG,dJ int32
var af,dK,dL,ag,dM,dN,bT,dO,bU,bV,dP,bW,bX,aH,bY,bZ int32
var b0,b1,b2,y,dQ,Q,dR,aI,dS,dT,b3,aJ,dU,dV,b4,aK int32
var b5,b6,dW,dX,b7,u,ah,dY,E,dZ,d0,R,d1,b8,o,S int32
var d2,aL,d3,d4,b9,aM,d5,d6,ca,aN,cb,d7,ai,aj,j,ak int32
var d8,F,d9,ea,T,eb,cc,p,U,ec,aO,ed,ee,cd,aP,ef int32
var eg,ce,aQ,cf,eh,aR,G,k,al,ei,H,ej,ek,V,el,cg int32
var q,W,em,aS,en,eo,ch,aT,ep,eq,ci,aU,cj,er,aV,am int32
var ck,an,aW,aX,aY,aZ,es,et,v,ao,eu,I,ev,ew,X,ex int32
var cl,r,Y,ey,a0,ez,eA,cm,a1,eB,eC,cn,a2,co,eD,a3 int32
var J,cp,cq,K,a4,eE,ap,eF,eG,aq,eH,eI,cr,eJ,cs,ct int32
var eK,cu,cv,a5,cw,cx,cy,cz,cA,z,cB,Z,eL,a6,eM,eN int32
var cC,a7,eO,eP,cD,a8,cE,eQ,L,eR,cF,cG,cH,cI,cJ,l int32
var eS,cK,eT,ar,a9,ba,eU,bb,cL,eV,bc,cM,bd,A,cN,cO int32
var cP,be,bf,cQ,eW,bg,cR,cS,cT,cU,cV,cW,s,t,cX,eX int32
var cY,eY,cZ,eZ,c0,e0,c1,e1,c2,e2,c3,e3,c4,e4,bh,c5 int32
var c6,e5 int32
var c7 int64
bi=0
c8=m.G0
b=c8-32
m.G0=b
*_u8(a,uint32(b)+27)=uint8(bi)
bj= *_i32(a,uint32(l0)+8)
c9= *_i32(a,uint32(l0)+12)
if uint32(c9)<=uint32(bj){goto l
}
da= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(da)+8)
bk=bj
as=bi
ag:db= *_i32(a,uint32(l1))
if 0<db{goto l
}
dc= *_i32(a,uint32(l0)+16)
dd= *_i32(a,uint32(l0)+20)
if uint32(dd)<=uint32(dc){goto ah
}
de=int32(*_u8(a,uint32(e)+81))
g=int32(*_u16(a,uint32(bk)))
*_u16(a,uint32(b)+24)=uint16(g)
if g&65408==128{goto ai
}
bm=g-128
if uint32(bm&65535)<65440{bn=bm
goto t
}
*_u8(a,uint32(b)+21)=uint8(g)
l=1
a:eS= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=eS+2
cK= *_i32(a,uint32(l0)+16)
eT= *_i32(a,uint32(l0)+20)
if uint32(cK)<uint32(eT){goto aj
}
bd=b+21
A=l
ak:if A<=0{goto b
}
*_i32(a,uint32(l1))=15
cN= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(cN)+63)=uint8(A)
cO=cN+76
cP=A&7
if cP==0{goto al
}
be=bd
bf=cO
cQ=cP
am:eW=int32(*_u8(a,uint32(be)))
*_u8(a,uint32(bf))=uint8(eW)
bg=1
cR=bf+bg
cS=be+bg
cT=cQ-bg
if cT!=0{be=cS
bf=cR
cQ=cT
goto am
}
cU=cS
cV=cR
cW=A& -8
an:if uint32(A)<8{goto b
}
s=cU
t=cV
cX=cW
ao:eX=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(t))=uint8(eX)
cY=1
eY=int32(*_u8(a,uint32(s+cY)))
*_u8(a,uint32(t+cY))=uint8(eY)
cZ=2
eZ=int32(*_u8(a,uint32(s+cZ)))
*_u8(a,uint32(t+cZ))=uint8(eZ)
c0=3
e0=int32(*_u8(a,uint32(s+c0)))
*_u8(a,uint32(t+c0))=uint8(e0)
c1=4
e1=int32(*_u8(a,uint32(s+c1)))
*_u8(a,uint32(t+c1))=uint8(e1)
c2=5
e2=int32(*_u8(a,uint32(s+c2)))
*_u8(a,uint32(t+c2))=uint8(e2)
c3=6
e3=int32(*_u8(a,uint32(s+c3)))
*_u8(a,uint32(t+c3))=uint8(e3)
c4=7
e4=int32(*_u8(a,uint32(s+c4)))
*_u8(a,uint32(t+c4))=uint8(e4)
bh=8
c5=cX-bh
if c5!=0{s=s+bh
t=t+bh
cX=c5
goto ao
}
b: *_u8(a,uint32(e)+81)=uint8(de)
c6= *_i32(a,uint32(l0)+8)
e5= *_i32(a,uint32(l0)+12)
if uint32(c6)<uint32(e5){bk=c6
as=as+1
goto ag
}
l:m.G0=b+32
return
ah: *_i32(a,uint32(l1))=15
goto l
t:bo=b+21
d=g&65535
if 25<uint32(d){f=bo
goto u
}
if int32(1)<<(uint(d)%32)&33564161==0{f=bo
goto u
}
*_u8(a,uint32(b)+21)=uint8(g)
f=b+22
u:if uint32(d)<26{goto ap
}
aq:aa=26233802
ar:bq=aa+6
dg=int32(*_u16(a,uint32(aa+8)))
if uint32(dg)<uint32(d){aa=bq
goto ar
}
dh=int32(*_u16(a,uint32(bq)))
if uint32(d)<uint32(dh){goto v
}
h=int32(*_u8(a,uint32(aa+10)))
switch h-15{case 0:goto as
default:case 5:goto v
}
if 19<uint32(h){c=f
i=h
goto at
}
ab=0
dl=m.G0
B=dl-16
m.G0=B
dm= *_i32(a,uint32(e+h<<2))
dn=int32(*_u16(a,uint32(b+24)))
N=Fn35165(m,dm,dn,B+12,ab)
a=m.M
if ab<N{goto au
}
du=1
*_u8(a,uint32(h+b))=uint8(du)
ax=ab
w:m.G0=B+16
ay=f
az=h
ac=ax
x:if ac!=0{l=ac
goto a
}
c=ay
i=az
at: *_i32(a,uint32(b)+16)=0
c7=0
*_i64(a,uint32(b)+8)=c7
*_i64(a,uint32(b))=c7
aA=int32(*_u8(a,uint32(e)+80))
if aA==1{goto m
}
if base.B2i32(i==128)&base.B2i32(uint32(aA)<16)!=0{goto n
}
switch i-129{case 0:goto av
case 1:goto n
default:}
m:aj=0
j=int32(*_u8(a,uint32(e)+81))
if j==aj{G=aj
goto o
}
if base.B2i32(i==128)&base.B2i32(uint32(j)<16)!=0{goto p
}
switch i-129{case 0:goto aw
case 1:goto p
default:G=aj
}
o:if G!=0{am=G
goto y
}
k=int32(*_u8(a,uint32(b)+27))
if k==0{am=G
goto y
}
if base.B2i32(i==128)&base.B2i32(uint32(k)<16)!=0{goto z
}
if i==130{goto z
}
if base.B2i32(i==129)&base.B2i32(15<uint32(k))==0{goto ax
}
z:al=0
ei=m.G0
H=ei-16
m.G0=H
ej= *_i32(a,uint32(e+k<<2))
ek=int32(*_u16(a,uint32(b+24)))
V=Fn35165(m,ej,ek,H+12,al)
a=m.M
if al<V{goto ay
}
er=1
*_u8(a,uint32(k+b))=uint8(er)
aV=al
A:m.G0=H+16
am=aV
y:if am!=0{l=am
goto a
}
ax:if uint32((i+127)&255)<2{goto az
}
ck=11
aA:if i!=129{goto aB
}
an=16
aC:aW=e+an<<2
aX=b+an
aY=an
aD:aZ=0
es= *_i32(a,uint32(aW))
if es==aZ{J=aZ
goto B
}
et=int32(*_u8(a,uint32(aX)))
if et!=0{J=aZ
goto B
}
v=aY&255
ao=0
eu=m.G0
I=eu-16
m.G0=I
ev= *_i32(a,uint32(e+v<<2))
ew=int32(*_u16(a,uint32(b+24)))
X=Fn35165(m,ev,ew,I+12,ao)
a=m.M
if ao<X{goto aE
}
eD=1
*_u8(a,uint32(v+b))=uint8(eD)
a3=ao
C:m.G0=I+16
J=a3
B:if J==0{goto aF
}
aG:if i==129{L=J
goto c
}
if J!=0{L=J
goto c
}
K= *_i32(a,uint32(e))
a4=b+28
if 65536<=d{goto aH
}
aI:ap= *_i32(a,uint32(K)+52)
eF=int32(*_u8(a,uint32(K)+200))
switch eF{case 0:goto aJ
case 1:goto aK
default:cA= -1
}
aL:z=cA
q:if 0<z{goto aM
}
eQ=1
*_u8(a,uint32(b))=uint8(eQ)
L=0
c:if L!=0{l=L
goto a
}
eR=20
*_u8(a,uint32(c))=uint8(eR)
cF=255
cG=int32(uint32(g)>>8)&cF
cH=g&cF
if cH!=0{goto aN
}
cI=cG
aO: *_u8(a,uint32(c)+2)=uint8(cI)
if cH!=0{goto aP
}
cJ= -10
aQ: *_u8(a,uint32(c)+1)=uint8(cJ)
l=c-b-18
goto a
ai:bl=g&255
switch bl-167{case 0,1,9,10,13,15,48:goto D
case 2,3,4,5,6,7,8,11,12,14,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47:goto aR
default:}
if bl==247{goto D
}
aR:df=1
*_u8(a,uint32(e)+81)=uint8(df)
D:bn=g-128
goto t
ap:bp=1
if int32(base.Ui32(int32(33564161))>>(uint(d)%32))&bp!=0{l=bp
goto a
}
goto aq
as:if uint32(d)<=31{goto aS
}
if 32<uint32(bn&65535){at=f
goto aT
}
*_u8(a,uint32(f)+1)=uint8(g)
dk=15
*_u8(a,uint32(f))=uint8(dk)
aU:at=f+2
aT:ay=at
az=15
ac=at-(b+21)
goto x
v:br=20
*_u8(a,uint32(f))=uint8(br)
bs=255
bt=int32(uint32(g)>>8)&bs
bu=g&bs
if bu!=0{goto aV
}
bv=bt
aW: *_u8(a,uint32(f)+2)=uint8(bv)
if bu!=0{goto aX
}
bw= -10
aY: *_u8(a,uint32(f)+1)=uint8(bw)
bx=f+3
ay=bx
az=br
ac=bx-(b+21)
goto x
aV:bv=g
goto aW
aX:bw=bt
goto aY
aS:di=15
*_u8(a,uint32(f))=uint8(di)
dj=g|32
*_u8(a,uint32(f)+1)=uint8(dj)
goto aU
au: *_u8(a,uint32(b+27))=uint8(h)
if h==0{n=f
goto d
}
do=int32(*_u8(a,uint32(e)+80))
if do==h{n=f
goto d
}
*_u8(a,uint32(f))=uint8(h)
by=f+1
if uint32(h)<16{n=by
goto d
}
if N!=1{n=by
goto d
}
*_u8(a,uint32(f)+1)=uint8(h)
n=f+2
d:O= *_i32(a,uint32(B)+12)
if N==1{goto aZ
}
a0:switch N-1{case 0:bA=O
aw=n
goto E
case 1:bz=O
av=n
goto F
case 2:au=n
goto G
case 3:goto a1
default:bB=n
}
a2:ax=bB-f
goto w
aZ:if O&(int32(224)<<(uint(N<<3-8)%32))==0{ax=ab
goto w
}
goto a0
E: *_u8(a,uint32(aw))=uint8(bA)
bB=aw+1
goto a2
F:ds=int32(uint32(bz)>>8)
*_u8(a,uint32(av))=uint8(ds)
dt= *_i32(a,uint32(B)+12)
bA=dt
aw=av+1
goto E
G:dq=int32(uint32(O)>>16)
*_u8(a,uint32(au))=uint8(dq)
dr= *_i32(a,uint32(B)+12)
bz=dr
av=au+1
goto F
a1:dp=int32(uint32(O)>>24)
*_u8(a,uint32(n))=uint8(dp)
au=n+1
goto G
n:bC=int32(*_u8(a,uint32(e)+81))
if uint32(bC)<=15{goto a3
}
b7=bC
a4:u=b7&255
ah=0
dY=m.G0
E=dY-16
m.G0=E
dZ= *_i32(a,uint32(e+u<<2))
d0=int32(*_u16(a,uint32(b+24)))
R=Fn35165(m,dZ,d0,E+12,ah)
a=m.M
if ah<R{goto a5
}
d7=1
*_u8(a,uint32(u+b))=uint8(d7)
ai=ah
H:m.G0=E+16
if ai!=0{l=ai
goto a
}
goto m
av:if uint32(aA)<16{goto m
}
goto n
a3:C= *_i32(a,uint32(e)+4)
aB=b+28
if 65536<=d{goto a6
}
a7:ad= *_i32(a,uint32(C)+52)
dw=int32(*_u8(a,uint32(C)+200))
switch dw{case 0:goto a8
case 1:goto a9
default:bM= -1
}
ba:w=bM
r:if 0<w{goto bb
}
dI=1
*_u8(a,uint32(b)+1)=uint8(dI)
I:D= *_i32(a,uint32(e))
aG=b+28
if 65536<=d{goto bc
}
bd:af= *_i32(a,uint32(D)+52)
dK=int32(*_u8(a,uint32(D)+200))
switch dK{case 0:goto be
case 1:goto bf
default:b2= -1
}
bg:y=b2
s:if 0<y{goto bh
}
dW=1
*_u8(a,uint32(b))=uint8(dW)
J:dX=int32(*_u8(a,uint32(e)+81))
b7=dX
goto a4
e:bJ= *_i32(a,uint32(C)+224)
if bJ==0{goto bi
}
bK=Fn35056(m,bJ,d,aB,0)
a=m.M
bL=bK>>31
bM=bK^bL-bL
goto ba
a6:dv=int32(*_u8(a,uint32(C)+201))
if dv&1==0{goto e
}
goto a7
a9:dA= *_i32(a,uint32(C)+188)
bE=2
bF=1
dB=int32(*_u16(a,uint32(ad+d>>10<<(uint(bF)%32))))
bG= *_i32(a,uint32(ad+int32(uint32(d)>>(uint(bE)%32))&252+dB<<(uint(bE)%32)))
bH=d&15
aC=int32(*_u16(a,uint32(dA+bG<<5&2097120+bH<<(uint(bF)%32))))
if int32(uint32(bG)>>(uint(bH)%32))&65536==0{goto bj
}
bk: *_i32(a,uint32(aB))=aC
if uint32(aC)<256{goto bl
}
bI=2
bm:w=bI
goto r
a8:dx= *_i32(a,uint32(C)+188)
ae=1
dy=int32(*_u16(a,uint32(ad+d>>10<<(uint(ae)%32))))
dz=int32(*_u16(a,uint32(ad+int32(uint32(d)>>3)&126+dy<<(uint(ae)%32))))
bD=int32(*_u16(a,uint32(dx+d&15<<(uint(ae)%32)+dz<<(uint(ae)%32))))
if uint32(bD&65535)<3072{goto e
}
*_i32(a,uint32(aB))=bD&255
w=1
goto r
bj:if uint32(d-57344)<6400{goto bn
}
if 131071<uint32(d-983040){goto e
}
bn:if aC==0{goto e
}
goto bk
bl:bI=1
goto bm
bi:w=0
goto r
bb:bN=1
*_u8(a,uint32(b)+27)=uint8(bN)
P= *_i32(a,uint32(b)+28)
dC=int32(*_u8(a,uint32(e)+80))
if dC!=bN{goto bo
}
x=c
bp:if w==1{goto bq
}
br:switch w-1{case 0:aF=x
bQ=P
goto K
case 1:aE=x
bP=P
goto L
case 2:aD=x
goto M
case 3:goto bs
default:bR=x
}
bt:bS=bR-c
if bS==0{goto I
}
l=bS
goto a
bo:bO=1
*_u8(a,uint32(c))=uint8(bO)
x=c+bO
goto bp
bq:if P&(int32(224)<<(uint(w<<3-8)%32))==0{goto I
}
goto br
K: *_u8(a,uint32(aF))=uint8(bQ)
bR=aF+1
goto bt
L:dG=int32(uint32(bP)>>8)
*_u8(a,uint32(aE))=uint8(dG)
dH= *_i32(a,uint32(b)+28)
aF=aE+1
bQ=dH
goto K
M:dE=int32(uint32(P)>>16)
*_u8(a,uint32(aD))=uint8(dE)
dF= *_i32(a,uint32(b)+28)
aE=aD+1
bP=dF
goto L
bs:dD=int32(uint32(P)>>24)
*_u8(a,uint32(x))=uint8(dD)
aD=x+1
goto M
f:bZ= *_i32(a,uint32(D)+224)
if bZ==0{goto bu
}
b0=Fn35056(m,bZ,d,aG,0)
a=m.M
b1=b0>>31
b2=b0^b1-b1
goto bg
bc:dJ=int32(*_u8(a,uint32(D)+201))
if dJ&1==0{goto f
}
goto bd
bf:dO= *_i32(a,uint32(D)+188)
bU=2
bV=1
dP=int32(*_u16(a,uint32(af+d>>10<<(uint(bV)%32))))
bW= *_i32(a,uint32(af+int32(uint32(d)>>(uint(bU)%32))&252+dP<<(uint(bU)%32)))
bX=d&15
aH=int32(*_u16(a,uint32(dO+bW<<5&2097120+bX<<(uint(bV)%32))))
if int32(uint32(bW)>>(uint(bX)%32))&65536==0{goto bv
}
bw: *_i32(a,uint32(aG))=aH
if uint32(aH)<256{goto bx
}
bY=2
by:y=bY
goto s
be:dL= *_i32(a,uint32(D)+188)
ag=1
dM=int32(*_u16(a,uint32(af+d>>10<<(uint(ag)%32))))
dN=int32(*_u16(a,uint32(af+int32(uint32(d)>>3)&126+dM<<(uint(ag)%32))))
bT=int32(*_u16(a,uint32(dL+d&15<<(uint(ag)%32)+dN<<(uint(ag)%32))))
if uint32(bT&65535)<3072{goto f
}
*_i32(a,uint32(aG))=bT&255
y=1
goto s
bv:if uint32(d-57344)<6400{goto bz
}
if 131071<uint32(d-983040){goto f
}
bz:if aH==0{goto f
}
goto bw
bx:bY=1
goto by
bu:y=0
goto s
bh:dQ=0
*_u8(a,uint32(b)+27)=uint8(dQ)
Q= *_i32(a,uint32(b)+28)
if y==1{goto bA
}
bB:switch y-1{case 0:b4=Q
aK=c
goto N
case 1:b3=Q
aJ=c
goto O
case 2:aI=c
goto P
case 3:goto bC
default:b5=c
}
bD:b6=b5-c
if b6==0{goto J
}
l=b6
goto a
bA:if Q&(int32(224)<<(uint(y<<3-8)%32))==0{goto J
}
goto bB
N: *_u8(a,uint32(aK))=uint8(b4)
b5=aK+1
goto bD
O:dU=int32(uint32(b3)>>8)
*_u8(a,uint32(aJ))=uint8(dU)
dV= *_i32(a,uint32(b)+28)
b4=dV
aK=aJ+1
goto N
P:dS=int32(uint32(Q)>>16)
*_u8(a,uint32(aI))=uint8(dS)
dT= *_i32(a,uint32(b)+28)
b3=dT
aJ=aI+1
goto O
bC:dR=int32(uint32(Q)>>24)
*_u8(a,uint32(c))=uint8(dR)
aI=c+1
goto P
a5: *_u8(a,uint32(b+27))=uint8(u)
if u==0{o=c
goto g
}
d1=int32(*_u8(a,uint32(e)+80))
if d1==u{o=c
goto g
}
*_u8(a,uint32(c))=uint8(u)
b8=c+1
if uint32(u)<16{o=b8
goto g
}
if R!=1{o=b8
goto g
}
*_u8(a,uint32(c)+1)=uint8(u)
o=c+2
g:S= *_i32(a,uint32(E)+12)
if R==1{goto bE
}
bF:switch R-1{case 0:ca=S
aN=o
goto Q
case 1:b9=S
aM=o
goto R
case 2:aL=o
goto S
case 3:goto bG
default:cb=o
}
bH:ai=cb-c
goto H
bE:if S&(int32(224)<<(uint(R<<3-8)%32))==0{ai=ah
goto H
}
goto bF
Q: *_u8(a,uint32(aN))=uint8(ca)
cb=aN+1
goto bH
R:d5=int32(uint32(b9)>>8)
*_u8(a,uint32(aM))=uint8(d5)
d6= *_i32(a,uint32(E)+12)
ca=d6
aN=aM+1
goto Q
S:d3=int32(uint32(S)>>16)
*_u8(a,uint32(aL))=uint8(d3)
d4= *_i32(a,uint32(E)+12)
b9=d4
aM=aL+1
goto R
bG:d2=int32(uint32(S)>>24)
*_u8(a,uint32(o))=uint8(d2)
aL=o+1
goto S
p:ak=0
d8=m.G0
F=d8-16
m.G0=F
d9= *_i32(a,uint32(e+j<<2))
ea=int32(*_u16(a,uint32(b+24)))
T=Fn35165(m,d9,ea,F+12,ak)
a=m.M
if ak<T{goto bI
}
eh=1
*_u8(a,uint32(j+b))=uint8(eh)
aR=ak
T:m.G0=F+16
G=aR
goto o
aw:if uint32(j)<16{G=aj
goto o
}
goto p
bI: *_u8(a,uint32(b+27))=uint8(j)
if j==0{p=c
goto h
}
eb=int32(*_u8(a,uint32(e)+80))
if eb==j{p=c
goto h
}
*_u8(a,uint32(c))=uint8(j)
cc=c+1
if uint32(j)<16{p=cc
goto h
}
if T!=1{p=cc
goto h
}
*_u8(a,uint32(c)+1)=uint8(j)
p=c+2
h:U= *_i32(a,uint32(F)+12)
if T==1{goto bJ
}
bK:switch T-1{case 0:ce=U
aQ=p
goto U
case 1:cd=U
aP=p
goto V
case 2:aO=p
goto W
case 3:goto bL
default:cf=p
}
bM:aR=cf-c
goto T
bJ:if U&(int32(224)<<(uint(T<<3-8)%32))==0{aR=ak
goto T
}
goto bK
U: *_u8(a,uint32(aQ))=uint8(ce)
cf=aQ+1
goto bM
V:ef=int32(uint32(cd)>>8)
*_u8(a,uint32(aP))=uint8(ef)
eg= *_i32(a,uint32(F)+12)
ce=eg
aQ=aP+1
goto U
W:ed=int32(uint32(U)>>16)
*_u8(a,uint32(aO))=uint8(ed)
ee= *_i32(a,uint32(F)+12)
cd=ee
aP=aO+1
goto V
bL:ec=int32(uint32(U)>>24)
*_u8(a,uint32(p))=uint8(ec)
aO=p+1
goto W
ay: *_u8(a,uint32(b+27))=uint8(k)
if k==0{q=c
goto i
}
el=int32(*_u8(a,uint32(e)+80))
if el==k{q=c
goto i
}
*_u8(a,uint32(c))=uint8(k)
cg=c+1
if uint32(k)<16{q=cg
goto i
}
if V!=1{q=cg
goto i
}
*_u8(a,uint32(c)+1)=uint8(k)
q=c+2
i:W= *_i32(a,uint32(H)+12)
if V==1{goto bN
}
bO:switch V-1{case 0:ci=W
aU=q
goto X
case 1:ch=W
aT=q
goto Y
case 2:aS=q
goto Z
case 3:goto bP
default:cj=q
}
bQ:aV=cj-c
goto A
bN:if W&(int32(224)<<(uint(V<<3-8)%32))==0{aV=al
goto A
}
goto bO
X: *_u8(a,uint32(aU))=uint8(ci)
cj=aU+1
goto bQ
Y:ep=int32(uint32(ch)>>8)
*_u8(a,uint32(aT))=uint8(ep)
eq= *_i32(a,uint32(H)+12)
ci=eq
aU=aT+1
goto X
Z:en=int32(uint32(W)>>16)
*_u8(a,uint32(aS))=uint8(en)
eo= *_i32(a,uint32(H)+12)
ch=eo
aT=aS+1
goto Y
bP:em=int32(uint32(W)>>24)
*_u8(a,uint32(q))=uint8(em)
aS=q+1
goto Z
az:ck=19
goto aA
aB:an=1
goto aC
aE: *_u8(a,uint32(b+27))=uint8(v)
if v==0{r=c
goto j
}
ex=int32(*_u8(a,uint32(e)+80))
if ex==v{r=c
goto j
}
*_u8(a,uint32(c))=uint8(v)
cl=c+1
if uint32(v)<16{r=cl
goto j
}
if X!=1{r=cl
goto j
}
*_u8(a,uint32(c)+1)=uint8(v)
r=c+2
j:Y= *_i32(a,uint32(I)+12)
if X==1{goto bR
}
bS:switch X-1{case 0:cn=Y
a2=r
goto aa
case 1:cm=Y
a1=r
goto ab
case 2:a0=r
goto ac
case 3:goto bT
default:co=r
}
bU:a3=co-c
goto C
bR:if Y&(int32(224)<<(uint(X<<3-8)%32))==0{a3=ao
goto C
}
goto bS
aa: *_u8(a,uint32(a2))=uint8(cn)
co=a2+1
goto bU
ab:eB=int32(uint32(cm)>>8)
*_u8(a,uint32(a1))=uint8(eB)
eC= *_i32(a,uint32(I)+12)
cn=eC
a2=a1+1
goto aa
ac:ez=int32(uint32(Y)>>16)
*_u8(a,uint32(a0))=uint8(ez)
eA= *_i32(a,uint32(I)+12)
cm=eA
a1=a0+1
goto ab
bT:ey=int32(uint32(Y)>>24)
*_u8(a,uint32(r))=uint8(ey)
a0=r+1
goto ac
aF:cp=1
cq=aY+cp
if uint32(cq&255)<=uint32(ck){aW=aW+4
aX=aX+cp
aY=cq
goto aD
}
goto aG
k:cx= *_i32(a,uint32(K)+224)
if cx==0{goto bV
}
cy=Fn35056(m,cx,d,a4,0)
a=m.M
cz=cy>>31
cA=cy^cz-cz
goto aL
aH:eE=int32(*_u8(a,uint32(K)+201))
if eE&1==0{goto k
}
goto aI
aK:eJ= *_i32(a,uint32(K)+188)
cs=2
ct=1
eK=int32(*_u16(a,uint32(ap+d>>10<<(uint(ct)%32))))
cu= *_i32(a,uint32(ap+int32(uint32(d)>>(uint(cs)%32))&252+eK<<(uint(cs)%32)))
cv=d&15
a5=int32(*_u16(a,uint32(eJ+cu<<5&2097120+cv<<(uint(ct)%32))))
if int32(uint32(cu)>>(uint(cv)%32))&65536==0{goto bW
}
bX: *_i32(a,uint32(a4))=a5
if uint32(a5)<256{goto bY
}
cw=2
bZ:z=cw
goto q
aJ:eG= *_i32(a,uint32(K)+188)
aq=1
eH=int32(*_u16(a,uint32(ap+d>>10<<(uint(aq)%32))))
eI=int32(*_u16(a,uint32(ap+int32(uint32(d)>>3)&126+eH<<(uint(aq)%32))))
cr=int32(*_u16(a,uint32(eG+d&15<<(uint(aq)%32)+eI<<(uint(aq)%32))))
if uint32(cr&65535)<3072{goto k
}
*_i32(a,uint32(a4))=cr&255
z=1
goto q
bW:if uint32(d-57344)<6400{goto b0
}
if 131071<uint32(d-983040){goto k
}
b0:if a5==0{goto k
}
goto bX
bY:cw=1
goto bZ
bV:z=0
goto q
aM:cB=0
*_u8(a,uint32(b)+27)=uint8(cB)
Z= *_i32(a,uint32(b)+28)
if z==1{goto b1
}
b2:switch z-1{case 0:cD=Z
a8=c
goto ad
case 1:cC=Z
a7=c
goto ae
case 2:a6=c
goto af
case 3:goto b3
default:cE=c
}
b4:L=cE-c
goto c
b1:if Z&(int32(224)<<(uint(z<<3-8)%32))==0{L=cB
goto c
}
goto b2
ad: *_u8(a,uint32(a8))=uint8(cD)
cE=a8+1
goto b4
ae:eO=int32(uint32(cC)>>8)
*_u8(a,uint32(a7))=uint8(eO)
eP= *_i32(a,uint32(b)+28)
cD=eP
a8=a7+1
goto ad
af:eM=int32(uint32(Z)>>16)
*_u8(a,uint32(a6))=uint8(eM)
eN= *_i32(a,uint32(b)+28)
cC=eN
a7=a6+1
goto ae
b3:eL=int32(uint32(Z)>>24)
*_u8(a,uint32(c))=uint8(eL)
a6=c+1
goto af
aN:cI=g
goto aO
aP:cJ=cG
goto aQ
aj:if l==0{goto b
}
ar=b+21
a9=cK
ba=1-l
b5: *_i32(a,uint32(l0)+16)=a9+1
eU=int32(*_u8(a,uint32(ar)))
*_u8(a,uint32(a9))=uint8(eU)
bb= *_i32(a,uint32(l0)+24)
if bb!=0{goto b6
}
b7:cL= *_i32(a,uint32(l0)+16)
eV= *_i32(a,uint32(l0)+20)
if uint32(cL)<uint32(eV){goto b8
}
bd=ar+1
A=0-ba
goto ak
b6: *_i32(a,uint32(bb))=as
*_i32(a,uint32(l0)+24)=bb+4
goto b7
b8:bc=1
cM=ba+bc
if cM==bc{goto b
}
ar=ar+bc
a9=cL
ba=cM
goto b5
al:cU=bd
cV=cO
cW=A
goto an
}
func Fn36993(m*base.Module,l0 int32,l1 int32){a:=m.M
var c9,b,a6,r,a7,a8,aw,a9,ax,ba,bb,bc,bd,ay,az,aA int32
var af,ag,ah,ai,aj,ak,al,am,an,ao,aB,aC,ap,i,da,db int32
var dc,dd,de,df,dg,dh,di,dj,be,bf,bg,bh,bi,bj,bk,bl int32
var bm,bn,bo,bp,bq,br,bs,bt,aD,aE,f,g,I,aF,dk,dl int32
var aG,J,dm,aH,dn,aq,do,K,bu,dp,dq,dr,L,ds,bv,dt int32
var bw,du,N,bx,dv,dw,dx,O,dy,dz,dA,P,dB,dC,dD,Q int32
var dE,dF,dG,R,dH,dI,dJ,ar,dK,dL,dM,dN,dO,by,aI,bz int32
var aJ,bA,aK,bB,aL,bC,aM,bD,aN,bE,aO,bF,aP,bG,aQ,bH int32
var aR,d,e,c,h,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,S int32
var dP,dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4 int32
var d5,d6,d7,d8,bS,bT,bU,bV,aS,bW,aT,bX,bY,bZ,b0,aU int32
var aV,j,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce int32
var s,aW,t,E,F,k,w,l,x,as,n,aX,at,T,U,aY int64
var cf,y,cg,z,ch,V,ci,W,cj,ck,X,d9,cl,aZ,a0,cm int64
var cn,co,cp,cq,cr,cs,ea,ct,cu,Y,eb,cv,cw,ec,cx,cy int64
var cz,ed,cA,cB,cC,ee,ef,cD,cE,eg,cF,cG,eh,ei,u,a1 int64
var v,G,H,o,A,p,B,au,q,a2,av,Z,aa,a3,cH,C int64
var cI,D,cJ,ab,cK,ac,cL,cM,ad,ej,cN,a4,a5,cO,cP,cQ int64
var cR,cS,cT,cU,ek,cV,cW,ae,el,cX,cY,em,cZ,c0,c1,en int64
var c2,c3,c4,eo,ep,c5,c6,eq,c7,c8,er,es int64
c9=m.G0
b=c9-624
m.G0=b
a6= *_i32(a,uint32(l1+12))
r=1
s=base.I64_extend_i32_s(a6<<(uint(r)%32))
aW=base.I64_extend_i32_s(a6)
a7= *_i32(a,uint32(l1+16))
t=base.I64_extend_i32_s(a7)
a8= *_i32(a,uint32(l1+8))
E=base.I64_extend_i32_s(a8<<(uint(r)%32))
aw= *_i32(a,uint32(l1+20))
F=base.I64_extend_i32_s(aw<<(uint(r)%32))
a9= *_i32(a,uint32(l1+4))
k=base.I64_extend_i32_s(a9<<(uint(r)%32))
ax= *_i32(a,uint32(l1+24))
w=base.I64_extend_i32_s(ax)
ba= *_i32(a,uint32(l1))
l=base.I64_extend_i32_s(ba<<(uint(r)%32))
bb= *_i32(a,uint32(l1+32))
bc=19
x=base.I64_extend_i32_s(bb*bc)
as=base.I64_extend_i32_s(bb)
bd= *_i32(a,uint32(l1+36))
ay=38
n=base.I64_extend_i32_s(bd*ay)
az= *_i32(a,uint32(l1+28))
aX=base.I64_extend_i32_s(az<<(uint(r)%32))
at=base.I64_extend_i32_s(aw)
T=base.I64_extend_i32_s(a8)
U=base.I64_extend_i32_s(az*ay)
aY=base.I64_extend_i32_s(az)
cf=k*s+T*T+l*t+U*aY+x*base.I64_extend_i32_s(ax<<(uint(r)%32))+n*F
y=33554432
cg=cf+y
z=26
ch=k*t+E*aW+at*l+x*aX+n*w+cg>>(uint(z)%64)
V=16777216
ci=ch+V
W=25
cj=s*aW+t*E+F*k+w*l+x*as+n*aX+ci>>(uint(W)%64)
ck=cj+y
X=4227858432
d9=cj-ck&X
*_u32(a,uint32(b+504))=uint32(d9)
cl=base.I64_extend_i32_s(a9)
aZ=base.I64_extend_i32_s(ax*bc)
a0=base.I64_extend_i32_s(a7<<(uint(r)%32))
cm=base.I64_extend_i32_s(ba)
cn=base.I64_extend_i32_s(aw*ay)*at+cm*cm+aZ*a0+s*U+x*E+k*n
co=cn+y
cp=F*aZ+l*cl+t*U+x*s+n*T+co>>(uint(z)%64)
cq=cp+V
cr=l*T+k*cl+aZ*w+F*U+x*a0+n*s+cq>>(uint(W)%64)
cs=cr+y
ea=cr-cs&X
*_u32(a,uint32(b+488))=uint32(ea)
ct=E*at+t*s+k*w+l*aY+n*as+ck>>(uint(z)%64)
cu=ct+V
Y=4261412864
eb=ct-cu&Y
*_u32(a,uint32(b+508))=uint32(eb)
cv=l*aW+k*T+w*U+x*F+n*t+cs>>(uint(z)%64)
cw=cv+V
ec=cv-cw&Y
*_u32(a,uint32(b+492))=uint32(ec)
cx=base.I64_extend_i32_s(bd)
cy=w*E+t*t+s*F+k*aX+l*as+n*cx+cu>>(uint(W)%64)
cz=cy+y
ed=cy-cz&X
*_u32(a,uint32(b+512))=uint32(ed)
cA= -67108864
cB=cf-cg&cA+cw>>(uint(W)%64)
cC=cB+y
ee=ch-ci&Y+int64(uint64(cC)>>(uint(z)%64))
*_u32(a,uint32(b+500))=uint32(ee)
ef=cB-cC&X
*_u32(a,uint32(b+496))=uint32(ef)
cD=s*w+at*a0+E*aY+k*as+l*cx+cz>>(uint(z)%64)
cE=cD+V
eg=cD-cE&Y
*_u32(a,uint32(b+516))=uint32(eg)
cF=cn-co&cA+cE>>(uint(W)%64)*19
cG=cF+y
eh=cp-cq&Y+int64(uint64(cG)>>(uint(z)%64))
*_u32(a,uint32(b+484))=uint32(eh)
ei=cF-cG&X
*_u32(a,uint32(b+480))=uint32(ei)
aA=b+480
Fn36970(m,aA,26719056,aA)
a=m.M
af= *_i32(a,uint32(b)+516)
*_i32(a,uint32(b)+276)=af
ag= *_i32(a,uint32(b)+512)
*_i32(a,uint32(b)+272)=ag
ah= *_i32(a,uint32(b)+508)
*_i32(a,uint32(b)+268)=ah
ai= *_i32(a,uint32(b)+504)
*_i32(a,uint32(b)+264)=ai
aj= *_i32(a,uint32(b)+500)
*_i32(a,uint32(b)+260)=aj
ak= *_i32(a,uint32(b)+496)
*_i32(a,uint32(b)+256)=ak
al= *_i32(a,uint32(b)+492)
*_i32(a,uint32(b)+252)=al
am= *_i32(a,uint32(b)+488)
*_i32(a,uint32(b)+248)=am
an= *_i32(a,uint32(b)+484)
*_i32(a,uint32(b)+244)=an
ao= *_i32(a,uint32(b)+480)
aB=1
*_i32(a,uint32(b)+240)=ao+aB
aC=b+240
Fn36970(m,aC,aC,26751392)
a=m.M
*_i32(a,uint32(b)+468)=af-12055116
*_i32(a,uint32(b)+464)=ag-18696448
*_i32(a,uint32(b)+460)=ah-3247719
*_i32(a,uint32(b)+456)=ai-6275908
*_i32(a,uint32(b)+452)=aj-8787816
*_i32(a,uint32(b)+448)=ak+114729
*_i32(a,uint32(b)+444)=al+6949391
*_i32(a,uint32(b)+440)=am-15372611
*_i32(a,uint32(b)+436)=an+13857413
*_i32(a,uint32(b)+432)=ao-10913610
ap=b+192
Fn36970(m,ap,aA,26719008)
a=m.M
i=0
da= *_i32(a,uint32(b)+228)
*_i32(a,uint32(b)+228)=i-da
db= *_i32(a,uint32(b)+224)
*_i32(a,uint32(b)+224)=i-db
dc= *_i32(a,uint32(b)+220)
*_i32(a,uint32(b)+220)=i-dc
dd= *_i32(a,uint32(b)+216)
*_i32(a,uint32(b)+216)=i-dd
de= *_i32(a,uint32(b)+212)
*_i32(a,uint32(b)+212)=i-de
df= *_i32(a,uint32(b)+208)
*_i32(a,uint32(b)+208)=i-df
dg= *_i32(a,uint32(b)+204)
*_i32(a,uint32(b)+204)=i-dg
dh= *_i32(a,uint32(b)+200)
*_i32(a,uint32(b)+200)=i-dh
di= *_i32(a,uint32(b)+196)
*_i32(a,uint32(b)+196)=i-di
dj= *_i32(a,uint32(b)+192)
*_i32(a,uint32(b)+192)=dj^ -1
Fn36970(m,ap,ap,b+432)
a=m.M
be=b+384
bf=Fn36990(m,be,aC,ap)
a=m.M
bg=b+336
Fn36970(m,bg,be,l1)
a=m.M
bh= *_i32(a,uint32(b+368))
bi= *_i32(a,uint32(b+364))
bj=24
bk= *_i32(a,uint32(b+360))
bl= *_i32(a,uint32(b+356))
bm=16
bn= *_i32(a,uint32(b+352))
bo= *_i32(a,uint32(b+348))
bp=8
bq= *_i32(a,uint32(b+344))
br=4
bs= *_i32(a,uint32(b+340))
bt= *_i32(a,uint32(bg))
aD= *_i32(a,uint32(b+372))
aE=19
f=25
g=26
I=((bh+(bi+(bk+(bl+(bn+(bo+(bq+(bs+(bt+int32(uint32(aD*aE+16777216)>>(uint(f)%32)))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32)+aD)>>(uint(f)%32)*aE+bt
*_u8(a,uint32(b+576))=uint8(I)
aF=2
dk=int32(uint32(I)>>(uint(bm)%32))
*_u8(a,uint32(b+578))=uint8(dk)
dl=int32(uint32(I)>>(uint(bp)%32))
*_u8(a,uint32(b+577))=uint8(dl)
aG=5
J=bs+I>>(uint(g)%32)
dm=int32(uint32(J)>>14)
*_u8(a,uint32(b+581))=uint8(dm)
aH=6
dn=int32(uint32(J)>>(uint(aH)%32))
*_u8(a,uint32(b+580))=uint8(dn)
aq=3
do=int32(uint32(I)>>(uint(bj)%32))&aq|J<<(uint(aF)%32)
*_u8(a,uint32(b+579))=uint8(do)
K=bq+J>>(uint(f)%32)
bu=13
dp=int32(uint32(K)>>(uint(bu)%32))
*_u8(a,uint32(b+584))=uint8(dp)
dq=int32(uint32(K)>>(uint(aG)%32))
*_u8(a,uint32(b+583))=uint8(dq)
dr=K<<(uint(aq)%32)|int32(uint32(J&29360128)>>22)
*_u8(a,uint32(b+582))=uint8(dr)
L=bo+K>>(uint(g)%32)
ds=int32(uint32(L)>>11)
*_u8(a,uint32(b+587))=uint8(ds)
bv=10
dt=int32(uint32(L)>>(uint(aq)%32))
*_u8(a,uint32(b+586))=uint8(dt)
bw=21
du=L<<(uint(aG)%32)|int32(uint32(K&65011712)>>(uint(bw)%32))
*_u8(a,uint32(b+585))=uint8(du)
N=bn+L>>(uint(f)%32)
bx=18
dv=int32(uint32(N)>>(uint(bx)%32))
*_u8(a,uint32(b+591))=uint8(dv)
dw=int32(uint32(N)>>(uint(bv)%32))
*_u8(a,uint32(b+590))=uint8(dw)
dx=int32(uint32(N)>>(uint(aF)%32))
*_u8(a,uint32(b+589))=uint8(dx)
O=bl+N>>(uint(g)%32)
*_u8(a,uint32(b+592))=uint8(O)
dy=N<<(uint(aH)%32)|int32(uint32(L&33030144)>>(uint(aE)%32))
*_u8(a,uint32(b+588))=uint8(dy)
dz=int32(uint32(O)>>(uint(bm)%32))
*_u8(a,uint32(b+594))=uint8(dz)
dA=int32(uint32(O)>>(uint(bp)%32))
*_u8(a,uint32(b+593))=uint8(dA)
P=bk+O>>(uint(f)%32)
dB=int32(uint32(P)>>15)
*_u8(a,uint32(b+597))=uint8(dB)
dC=int32(uint32(P)>>7)
*_u8(a,uint32(b+596))=uint8(dC)
dD=int32(uint32(O)>>(uint(bj)%32))&aB|P<<(uint(aB)%32)
*_u8(a,uint32(b+595))=uint8(dD)
Q=bi+P>>(uint(g)%32)
dE=int32(uint32(Q)>>(uint(bu)%32))
*_u8(a,uint32(b+600))=uint8(dE)
dF=int32(uint32(Q)>>(uint(aG)%32))
*_u8(a,uint32(b+599))=uint8(dF)
dG=Q<<(uint(aq)%32)|int32(uint32(P&58720256)>>23)
*_u8(a,uint32(b+598))=uint8(dG)
R=bh+Q>>(uint(f)%32)
dH=int32(uint32(R)>>12)
*_u8(a,uint32(b+603))=uint8(dH)
dI=int32(uint32(R)>>(uint(br)%32))
*_u8(a,uint32(b+602))=uint8(dI)
dJ=R<<(uint(br)%32)|int32(uint32(Q&31457280)>>(uint(bw)%32))
*_u8(a,uint32(b+601))=uint8(dJ)
ar=aD+R>>(uint(g)%32)
dK=int32(uint32(ar)>>(uint(bv)%32))
*_u8(a,uint32(b+606))=uint8(dK)
dL=int32(uint32(ar)>>(uint(aF)%32))
*_u8(a,uint32(b+605))=uint8(dL)
dM=int32(uint32(ar&33292288)>>(uint(bx)%32))
*_u8(a,uint32(b+607))=uint8(dM)
dN=ar<<(uint(aH)%32)|int32(uint32(R&66060288)>>20)
*_u8(a,uint32(b+604))=uint8(dN)
dO=int32(*_u8(a,uint32(b)+576))
by= *_i32(a,uint32(b)+420)
aI= *_i32(a,uint32(b)+372)
bz= *_i32(a,uint32(b)+416)
aJ= *_i32(a,uint32(b)+368)
bA= *_i32(a,uint32(b)+412)
aK= *_i32(a,uint32(b)+364)
bB= *_i32(a,uint32(b)+408)
aL= *_i32(a,uint32(b)+360)
bC= *_i32(a,uint32(b)+404)
aM= *_i32(a,uint32(b)+356)
bD= *_i32(a,uint32(b)+400)
aN= *_i32(a,uint32(b)+352)
bE= *_i32(a,uint32(b)+396)
aO= *_i32(a,uint32(b)+348)
bF= *_i32(a,uint32(b)+392)
aP= *_i32(a,uint32(b)+344)
bG= *_i32(a,uint32(b)+388)
aQ= *_i32(a,uint32(b)+340)
bH= *_i32(a,uint32(b)+384)
aR= *_i32(a,uint32(b)+336)
d=1
e=bf-d
*_i32(a,uint32(b)+612)=af&e
*_i32(a,uint32(b)+608)=e&ag
*_i32(a,uint32(b)+604)=e&ah
*_i32(a,uint32(b)+600)=e&ai
*_i32(a,uint32(b)+596)=e&aj
*_i32(a,uint32(b)+592)=e&ak
*_i32(a,uint32(b)+588)=e&al
*_i32(a,uint32(b)+584)=e&am
*_i32(a,uint32(b)+580)=e&an
c=0
*_i32(a,uint32(b)+576)=ao|(c-bf)
h=c-dO&d
bI=bH^(bH^(c-(aR^h&(aR^(c-aR)))))&e
*_i32(a,uint32(b)+384)=bI
bJ=bG^(bG^(c-(aQ^(aQ^(c-aQ))&h)))&e
*_i32(a,uint32(b)+388)=bJ
bK=bF^(bF^(c-(aP^(aP^(c-aP))&h)))&e
*_i32(a,uint32(b)+392)=bK
bL=bE^(bE^(c-(aO^(aO^(c-aO))&h)))&e
*_i32(a,uint32(b)+396)=bL
bM=bD^(bD^(c-(aN^(aN^(c-aN))&h)))&e
*_i32(a,uint32(b)+400)=bM
bN=bC^(bC^(c-(aM^(aM^(c-aM))&h)))&e
*_i32(a,uint32(b)+404)=bN
bO=bB^(bB^(c-(aL^(aL^(c-aL))&h)))&e
*_i32(a,uint32(b)+408)=bO
bP=bA^(bA^(c-(aK^(aK^(c-aK))&h)))&e
*_i32(a,uint32(b)+412)=bP
bQ=bz^(bz^(c-(aJ^(aJ^(c-aJ))&h)))&e
*_i32(a,uint32(b)+416)=bQ
bR=by^(by^(c-(aI^(aI^(c-aI))&h)))&e
*_i32(a,uint32(b)+420)=bR
*_i32(a,uint32(b)+564)=af
*_i32(a,uint32(b)+560)=ag
*_i32(a,uint32(b)+556)=ah
*_i32(a,uint32(b)+552)=ai
*_i32(a,uint32(b)+548)=aj
*_i32(a,uint32(b)+544)=ak
*_i32(a,uint32(b)+540)=al
*_i32(a,uint32(b)+536)=am
*_i32(a,uint32(b)+532)=an
*_i32(a,uint32(b)+528)=ao-d
S=b+528
Fn36970(m,S,S,b+576)
a=m.M
Fn36970(m,S,S,26751440)
a=m.M
dP= *_i32(a,uint32(b)+192)
dQ= *_i32(a,uint32(b)+528)
dR= *_i32(a,uint32(b)+196)
dS= *_i32(a,uint32(b)+532)
dT= *_i32(a,uint32(b)+200)
dU= *_i32(a,uint32(b)+536)
dV= *_i32(a,uint32(b)+204)
dW= *_i32(a,uint32(b)+540)
dX= *_i32(a,uint32(b)+208)
dY= *_i32(a,uint32(b)+544)
dZ= *_i32(a,uint32(b)+212)
d0= *_i32(a,uint32(b)+548)
d1= *_i32(a,uint32(b)+216)
d2= *_i32(a,uint32(b)+552)
d3= *_i32(a,uint32(b)+220)
d4= *_i32(a,uint32(b)+556)
d5= *_i32(a,uint32(b)+224)
d6= *_i32(a,uint32(b)+560)
d7= *_i32(a,uint32(b)+228)
d8= *_i32(a,uint32(b)+564)
*_i32(a,uint32(b)+180)=bR<<(uint(d)%32)
*_i32(a,uint32(b)+176)=bQ<<(uint(d)%32)
*_i32(a,uint32(b)+172)=bP<<(uint(d)%32)
*_i32(a,uint32(b)+168)=bO<<(uint(d)%32)
*_i32(a,uint32(b)+164)=bN<<(uint(d)%32)
*_i32(a,uint32(b)+160)=bM<<(uint(d)%32)
*_i32(a,uint32(b)+156)=bL<<(uint(d)%32)
*_i32(a,uint32(b)+152)=bK<<(uint(d)%32)
*_i32(a,uint32(b)+148)=bJ<<(uint(d)%32)
*_i32(a,uint32(b)+144)=bI<<(uint(d)%32)
*_i32(a,uint32(b)+564)=d8-d7
*_i32(a,uint32(b)+560)=d6-d5
*_i32(a,uint32(b)+556)=d4-d3
*_i32(a,uint32(b)+552)=d2-d1
*_i32(a,uint32(b)+548)=d0-dZ
*_i32(a,uint32(b)+544)=dY-dX
*_i32(a,uint32(b)+540)=dW-dV
*_i32(a,uint32(b)+536)=dU-dT
*_i32(a,uint32(b)+532)=dS-dR
*_i32(a,uint32(b)+528)=dQ-dP
bS=b+144
Fn36970(m,bS,bS,b+192)
a=m.M
Fn36970(m,b+96,S,26751488)
a=m.M
bT= *_i32(a,uint32(b+396))
u=base.I64_extend_i32_s(bT<<(uint(d)%32))
a1=base.I64_extend_i32_s(bT)
bU= *_i32(a,uint32(b+400))
v=base.I64_extend_i32_s(bU)
bV= *_i32(a,uint32(b+392))
G=base.I64_extend_i32_s(bV<<(uint(d)%32))
aS= *_i32(a,uint32(b+404))
H=base.I64_extend_i32_s(aS<<(uint(d)%32))
bW= *_i32(a,uint32(b+388))
o=base.I64_extend_i32_s(bW<<(uint(d)%32))
aT= *_i32(a,uint32(b+408))
A=base.I64_extend_i32_s(aT)
bX= *_i32(a,uint32(b+384))
p=base.I64_extend_i32_s(bX<<(uint(d)%32))
bY= *_i32(a,uint32(b+416))
bZ=19
B=base.I64_extend_i32_s(bY*bZ)
au=base.I64_extend_i32_s(bY)
b0= *_i32(a,uint32(b+420))
aU=38
q=base.I64_extend_i32_s(b0*aU)
aV= *_i32(a,uint32(b+412))
a2=base.I64_extend_i32_s(aV<<(uint(d)%32))
av=base.I64_extend_i32_s(aS)
Z=base.I64_extend_i32_s(bV)
aa=base.I64_extend_i32_s(aV*aU)
a3=base.I64_extend_i32_s(aV)
cH=o*u+Z*Z+p*v+aa*a3+B*base.I64_extend_i32_s(aT<<(uint(d)%32))+q*H
C=33554432
cI=cH+C
D=26
cJ=o*v+G*a1+av*p+B*a2+q*A+cI>>(uint(D)%64)
ab=16777216
cK=cJ+ab
ac=25
cL=u*a1+v*G+H*o+A*p+B*au+q*a2+cK>>(uint(ac)%64)
cM=cL+C
ad=4227858432
ej=cL-cM&ad
*_u32(a,uint32(b+312))=uint32(ej)
cN=base.I64_extend_i32_s(bW)
a4=base.I64_extend_i32_s(aT*bZ)
a5=base.I64_extend_i32_s(bU<<(uint(d)%32))
cO=base.I64_extend_i32_s(bX)
cP=base.I64_extend_i32_s(aS*aU)*av+cO*cO+a4*a5+u*aa+B*G+o*q
cQ=cP+C
cR=H*a4+p*cN+v*aa+B*u+q*Z+cQ>>(uint(D)%64)
cS=cR+ab
cT=p*Z+o*cN+a4*A+H*aa+B*a5+q*u+cS>>(uint(ac)%64)
cU=cT+C
ek=cT-cU&ad
*_u32(a,uint32(b+296))=uint32(ek)
cV=G*av+v*u+o*A+p*a3+q*au+cM>>(uint(D)%64)
cW=cV+ab
ae=4261412864
el=cV-cW&ae
*_u32(a,uint32(b+316))=uint32(el)
cX=p*a1+o*Z+A*aa+B*H+q*v+cU>>(uint(D)%64)
cY=cX+ab
em=cX-cY&ae
*_u32(a,uint32(b+300))=uint32(em)
cZ=base.I64_extend_i32_s(b0)
c0=A*G+v*v+u*H+o*a2+p*au+q*cZ+cW>>(uint(ac)%64)
c1=c0+C
en=c0-c1&ad
*_u32(a,uint32(b+320))=uint32(en)
c2= -67108864
c3=cH-cI&c2+cY>>(uint(ac)%64)
c4=c3+C
eo=cJ-cK&ae+int64(uint64(c4)>>(uint(D)%64))
*_u32(a,uint32(b+308))=uint32(eo)
ep=c3-c4&ad
*_u32(a,uint32(b+304))=uint32(ep)
c5=u*A+av*a5+G*a3+o*au+p*cZ+c1>>(uint(D)%64)
c6=c5+ab
eq=c5-c6&ae
*_u32(a,uint32(b+324))=uint32(eq)
c7=cP-cQ&c2+c6>>(uint(ac)%64)*19
c8=c7+C
er=cR-cS&ae+int64(uint64(c8)>>(uint(D)%64))
*_u32(a,uint32(b+292))=uint32(er)
es=c7-c8&ad
*_u32(a,uint32(b+288))=uint32(es)
j=0
b1= *_i32(a,uint32(b)+324)
*_i32(a,uint32(b)+84)=j-b1
b2= *_i32(a,uint32(b)+320)
*_i32(a,uint32(b)+80)=j-b2
b3= *_i32(a,uint32(b)+316)
*_i32(a,uint32(b)+76)=j-b3
b4= *_i32(a,uint32(b)+312)
*_i32(a,uint32(b)+72)=j-b4
b5= *_i32(a,uint32(b)+308)
*_i32(a,uint32(b)+68)=j-b5
b6= *_i32(a,uint32(b)+304)
*_i32(a,uint32(b)+64)=j-b6
b7= *_i32(a,uint32(b)+300)
*_i32(a,uint32(b)+60)=j-b7
b8= *_i32(a,uint32(b)+296)
*_i32(a,uint32(b)+56)=j-b8
b9= *_i32(a,uint32(b)+292)
*_i32(a,uint32(b)+52)=j-b9
ca=1
cb= *_i32(a,uint32(b)+288)
*_i32(a,uint32(b)+48)=ca-cb
*_i32(a,uint32(b)+36)=b1
*_i32(a,uint32(b)+32)=b2
*_i32(a,uint32(b)+28)=b3
*_i32(a,uint32(b)+24)=b4
*_i32(a,uint32(b)+20)=b5
*_i32(a,uint32(b)+16)=b6
*_i32(a,uint32(b)+12)=b7
*_i32(a,uint32(b)+8)=b8
*_i32(a,uint32(b)+4)=b9
*_i32(a,uint32(b))=cb+ca
cc=b+144
Fn36970(m,l0,cc,b)
a=m.M
cd=b+48
ce=b+96
Fn36970(m,l0+40,cd,ce)
a=m.M
Fn36970(m,l0+80,ce,b)
a=m.M
Fn36970(m,l0+120,cc,cd)
a=m.M
m.G0=b+624
return
}
func Fn37160(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,aH,f,z,aI,o,r,A,B,aJ,s,C,D,aK,t,E int32
var F,aL,u,G,H,aM,v,I,J,aN,w,K,L,aO,x,N int32
var O,P,Q,aP,aQ,j,k,h,l,g,R,aR,aS,S,T,U int32
var V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,aT,n,i,aU int32
var aV,ah,y,aW,aX,ai,d,e,aY,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF int32
var q,aZ,a0,aG,a1,a2,a3,a4,a5,a6,a7,a8,c,a9,ba,bb int32
var bc,bd,be,b int32
p=0
aH=m.G0
f=aH-32
m.G0=f
if l0==p{b=p
goto a
}
z=int32(*_u8(a,uint32(l0)))
if uint32((z&223-91)&255)<230{b=p
goto a
}
aI=z|32
*_u8(a,uint32(f))=uint8(aI)
o=1
r=int32(*_u8(a,uint32(l0)+1))
if 25<uint32((r&223-65)&255){goto g
}
aJ=r|32
*_u8(a,uint32(f)+1)=uint8(aJ)
s=int32(*_u8(a,uint32(l0)+2))
if 25<uint32((s&223-65)&255){goto h
}
aK=s|32
*_u8(a,uint32(f)+2)=uint8(aK)
t=int32(*_u8(a,uint32(l0)+3))
if 25<uint32((t&223-65)&255){goto i
}
aL=t|32
*_u8(a,uint32(f)+3)=uint8(aL)
u=int32(*_u8(a,uint32(l0)+4))
if 25<uint32((u&223-65)&255){goto j
}
aM=u|32
*_u8(a,uint32(f)+4)=uint8(aM)
v=int32(*_u8(a,uint32(l0)+5))
if 25<uint32((v&223-65)&255){goto k
}
aN=v|32
*_u8(a,uint32(f)+5)=uint8(aN)
w=int32(*_u8(a,uint32(l0)+6))
if 25<uint32((w&223-65)&255){goto l
}
aO=w|32
*_u8(a,uint32(f)+6)=uint8(aO)
x=int32(*_u8(a,uint32(l0)+7))
if 25<uint32((x&223-65)&255){goto m
}
P=8
Q=f|P
aP=x|32
*_u8(a,uint32(f)+7)=uint8(aP)
aQ=int32(*_u8(a,uint32(l0)+8))
j=Q
k=aQ
h=l0+P
l=o
g=Q
c:R=k&255
if R==0{goto n
}
if R!=45{b=p
goto a
}
aR=95
*_u8(a,uint32(g))=uint8(aR)
aS=int32(*_u8(a,uint32(h)+1))
S=aS& -33
if uint32((S-91)&255)<230{b=p
goto a
}
*_u8(a,uint32(g)+1)=uint8(S)
T=int32(*_u8(a,uint32(h)+2))
U=T& -33
if 25<uint32((U-65)&255){n=T
i=g+2
goto d
}
*_u8(a,uint32(g)+2)=uint8(U)
V=int32(*_u8(a,uint32(h)+3))
W=V& -33
if 25<uint32((W-65)&255){n=V
i=g+3
goto d
}
*_u8(a,uint32(g)+3)=uint8(W)
X=int32(*_u8(a,uint32(h)+4))
Y=X& -33
if 25<uint32((Y-65)&255){n=X
i=g+4
goto d
}
*_u8(a,uint32(g)+4)=uint8(Y)
Z=int32(*_u8(a,uint32(h)+5))
aa=Z& -33
if 25<uint32((aa-65)&255){n=Z
i=g+5
goto d
}
*_u8(a,uint32(g)+5)=uint8(aa)
ab=int32(*_u8(a,uint32(h)+6))
ac=ab& -33
if 25<uint32((ac-65)&255){n=ab
i=g+6
goto d
}
*_u8(a,uint32(g)+6)=uint8(ac)
ad=int32(*_u8(a,uint32(h)+7))
ae=ad& -33
if 25<uint32((ae-65)&255){n=ad
i=g+7
goto d
}
*_u8(a,uint32(g)+7)=uint8(ae)
af=int32(*_u8(a,uint32(h)+8))
ag=af& -33
if 25<uint32((ag-65)&255){n=af
i=g+8
goto d
}
*_u8(a,uint32(g)+8)=uint8(ag)
aT=int32(*_u8(a,uint32(h)+9))
n=aT
i=g+9
d:if n&255!=0{b=p
goto a
}
aU= *(*int32)(unsafe.Add(a,_consts[143]))
*_i32(a,uint32(i)+3)=aU
aV= *(*int32)(unsafe.Add(a,_consts[144]))
*_i32(a,uint32(i))=aV
ah=Fn37853(m,2147483647,f)
a=m.M
if ah!=0{b=ah
goto a
}
y=j
o:aW= *(*int32)(unsafe.Add(a,_consts[143]))
*_i32(a,uint32(y)+3)=aW
aX= *(*int32)(unsafe.Add(a,_consts[144]))
*_i32(a,uint32(y))=aX
ai=Fn37853(m,2147483647,f)
a=m.M
if ai|l!=0{b=ai
goto a
}
d=int32(*_u8(a,uint32(f)+1))
e=0
aY=int32(*_u8(a,uint32(f)))
switch aY-97{case 0:goto p
case 1:goto q
case 2:goto r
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
default:b=e
case 17:goto F
case 18:goto G
case 19:goto H
case 20:goto I
case 21:goto J
case 22:goto K
case 23:goto L
case 25:goto M
}
a:m.G0=f+32
return b
g:A=1
B=f|A
j=B
k=r
h=l0+A
l=o
g=B
goto c
h:C=2
D=f|C
j=D
k=s
h=l0+C
l=0
g=D
goto c
i:E=3
F=f|E
j=F
k=t
h=l0+E
l=o
g=F
goto c
j:G=4
H=f|G
j=H
k=u
h=l0+G
l=o
g=H
goto c
k:I=5
J=f|I
j=J
k=v
h=l0+I
l=o
g=J
goto c
l:K=6
L=f|K
j=L
k=w
h=l0+K
l=o
g=L
goto c
m:N=7
O=f|N
j=O
k=x
h=l0+N
l=o
g=O
goto c
n:y=g
goto o
b:a9=95
*_u8(a,uint32(f)+2)=uint8(a9)
ba=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(f)+3)=uint8(ba)
bb=int32(*_u8(a,uint32(c)+1))
*_u8(a,uint32(f)+4)=uint8(bb)
bc= *(*int32)(unsafe.Add(a,_consts[144]))
*_i32(a,uint32(f)+5)=bc
bd= *(*int32)(unsafe.Add(a,_consts[143]))
*_i32(a,uint32(f)+8)=bd
be=Fn37853(m,2147483647,f)
a=m.M
b=be
goto a
N:c=9251653
goto b
O:if int32(base.Ui32(int32(5123))>>(uint(aD)%32))&1==0{b=e
goto a
}
a8= *_i32(a,uint32(aC&255<<2)+uint32(_consts[147]))
c=a8
goto b
P:if int32(base.Ui32(int32(169161))>>(uint(aB)%32))&1==0{b=e
goto a
}
a7= *_i32(a,uint32(aA&255<<2)+uint32(_consts[148]))
c=a7
goto b
Q:if int32(base.Ui32(int32(13321))>>(uint(ay)%32))&1==0{b=e
goto a
}
a6= *_i32(a,uint32(ax&255<<2)+uint32(_consts[149]))
c=a6
goto b
R:if int32(base.Ui32(int32(907))>>(uint(aw)%32))&1==0{b=e
goto a
}
a5= *_i32(a,uint32(av&255<<2)+uint32(_consts[150]))
c=a5
goto b
S:if int32(base.Ui32(int32(622593))>>(uint(at)%32))&1==0{b=e
goto a
}
a4= *_i32(a,uint32(as&255<<2)+uint32(_consts[151]))
c=a4
goto b
T:if int32(base.Ui32(int32(73745))>>(uint(ar)%32))&1==0{b=e
goto a
}
a3= *_i32(a,uint32(aq&255<<2)+uint32(_consts[152]))
c=a3
goto b
U:if int32(base.Ui32(int32(147713))>>(uint(ap)%32))&1==0{b=e
goto a
}
a2= *_i32(a,uint32(ao&255<<2)+uint32(_consts[153]))
c=a2
goto b
V:aG=(d-115)&255
if 3<=uint32(aG){b=e
goto a
}
a1= *_i32(a,uint32(aG<<2)+uint32(_consts[154]))
c=a1
goto b
W:if int32(base.Ui32(int32(25093))>>(uint(am)%32))&1==0{b=e
goto a
}
a0= *_i32(a,uint32(al&255<<2)+uint32(_consts[146]))
c=a0
goto b
X:if int32(base.Ui32(int32(33697825))>>(uint(ak)%32))&1==0{b=e
goto a
}
aZ= *_i32(a,uint32(aj&255<<2)+uint32(_consts[145]))
c=aZ
goto b
e:if q!=0{c=q
goto b
}
b=e
goto a
M:if d==104{goto N
}
if d==117{goto Y
}
aF=0
Z:q=aF
goto e
L:if d!=104{b=e
goto a
}
c=9327757
goto b
K:if d!=97{b=e
goto a
}
c=9309607
goto b
J:if d!=105{b=e
goto a
}
c=9243086
goto b
I:if d==114{goto aa
}
aE=0
ab:if d!=107{q=aE
goto e
}
c=9327852
goto b
H:if d&251==97{goto ac
}
aC=d-104
aD=aC&255
if uint32(aD)<13{goto O
}
b=e
goto a
G:aA=d-101
aB=aA&255
if uint32(aB)<18{goto P
}
b=e
goto a
F:if d==117{goto ad
}
az=0
ae:if d!=111{q=az
goto e
}
c=9241015
goto b
E:switch d-97{case 0:c=9249839
goto b
default:b=e
goto a
case 11:goto af
case 19:goto ag
}
D:if d!=109{b=e
goto a
}
c=9196111
goto b
C:ax=d-98
ay=ax&255
if uint32(ay)<14{goto Q
}
b=e
goto a
B:av=d-107
aw=av&255
if uint32(aw)<10{goto R
}
b=e
goto a
A:if d==118{goto ah
}
au=0
ai:if d!=116{q=au
goto e
}
c=9191862
goto b
f:c=9325985
goto b
z:switch d-108{case 0:c=9263053
goto b
default:b=e
goto a
case 3:goto aj
case 11:goto f
}
y:if d!=97{b=e
goto a
}
c=9238754
goto b
x:as=d-100
at=as&255
if uint32(at)<20{goto S
}
b=e
goto a
w:aq=d-101
ar=aq&255
if uint32(ar)<17{goto T
}
b=e
goto a
v:switch d-97{case 0:c=9304561
goto b
default:b=e
goto a
case 11:goto ak
case 21:goto f
}
u:ao=d-97
ap=ao&255
if uint32(ap)<18{goto U
}
b=e
goto a
t:if d==108{goto al
}
if d&254!=110{goto V
}
c=9205799
goto b
s:if d==101{goto am
}
an=0
an:if d!=97{q=an
goto e
}
c=9268203
goto b
r:switch d-97{case 0:c=9221631
goto b
default:b=e
goto a
case 18:goto ao
case 24:goto f
}
q:al=d-101
am=al&255
if uint32(am)<15{goto W
}
b=e
goto a
p:aj=d-97
ak=aj&255
if uint32(ak)<26{goto X
}
b=e
goto a
ao:c=9166356
goto b
am:an=9307637
goto an
al:c=9229745
goto b
ak:c=9221631
goto b
aj:c=9228963
goto b
ah:au=9178919
goto ai
ag:c=9186807
goto b
af:c=9257377
goto b
ad:az=9179394
goto ae
ac:c=9249839
goto b
aa:aE=9266871
goto ab
Y:aF=9327757
goto Z
}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
