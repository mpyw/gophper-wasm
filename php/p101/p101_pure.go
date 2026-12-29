//go:build !arm64 && !amd64

package p101
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p100"
"math"
"unsafe"
)
func Fn646(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,K,f,z,c,b,i,p,A,L,j,k,B,N,l,q int32
var C,r,D,s,t,u,E,g,O,P,v,Q,w,n,x,R int32
var y,S,T,F,G,U,V,H,d,e,I,J,h int32
o=0
K=m.G0
f=K-16
m.G0=f
*_i32(a,uint32(f)+12)=l0
*_i32(a,uint32(l3)+84)= -1
*_i32(a,uint32(f)+8)=o
z= *_i32(a,uint32(l0))
if z== -2147483648{h=o
goto b
}
c=l0
b=o
i=z
e:if 0<=i{d=c
e=b
goto a
}
switch int32(uint32(i+2147418112)>>16){case 0,2,8,9,10,11,12,13,21,22,29,30,41,42,43,45,47,49,51,52,53,54,55,56,57,58,59:d=c
e=b
goto a
case 1,7,14,25,33,34,35,38:goto f
case 3,32:goto g
case 4,27,28:goto h
case 5:goto i
case 6:goto j
case 15:goto k
case 16,17,18,19:goto l
case 20:goto m
case 23:goto n
case 24:goto o
case 26,60,61,62:goto p
case 31:goto q
case 36,37,39:goto r
case 40,44,46,48,50:goto s
default:h=170
}
b:m.G0=f+16
return h
t:h=0
goto b
a:I=d+4
*_i32(a,uint32(f)+12)=I
J= *_i32(a,uint32(d)+4)
if J!= -2147483648{c=I
b=e
i=J
goto e
}
goto t
n:if uint32(i+2145910769)<2{goto u
}
H=0
v:d=c+H
e=b
goto a
r:j=f+12
k=f+8
B=0
N=m.G0
l=N-16
m.G0=l
q= *_i32(a,uint32(j))
C= *_i32(a,uint32(q)+4)
r=q+4
D=r
s=2147483647
t=q
u=B
E=B
w: *_i32(a,uint32(j))=D+4
g=Fn660(m,j,l+12,k,l4,l2,l3)
a=m.M
if g<0{goto x
}
v= *_i32(a,uint32(l)+12)
Q= *_i32(a,uint32(l3)+168)
if Q<g{goto y
}
z:if u<g{goto A
}
w=u
B:if v<s{goto C
}
n=s
D:if g!=v{goto E
}
x=E
F:R= *_i32(a,uint32(t))
*_i32(a,uint32(t))=R|g
y= *_i32(a,uint32(j))
S=int32(*_u16(a,uint32(y)+2))
if S<<16== -2147418112{D=y
s=n
t=y
u=w
E=x
goto w
}
if x==0{goto G
}
*_i32(a,uint32(r))=n
T= *_i32(a,uint32(l3)+164)
if uint32(w)<=uint32(T){F=n
goto c
}
*_i32(a,uint32(l3)+84)=C
*_i32(a,uint32(k))=200
d:G=0
H:m.G0=l+16
if G!=0{goto I
}
V= *_i32(a,uint32(f)+8)
h=V
goto b
s:A=c+4
L= *_i32(a,uint32(A))
d=A+L<<2
e=b
goto a
i:d=c+12
e=b
goto a
p:d=c+8
e=b
goto a
h:d=c+4
e=b
goto a
j:d=c+16
e=b
goto a
m:d=c+12
e=b+1
goto a
l:d=c+8
e=b+1
goto a
k:d=c+4
e=b+1
goto a
g:d=c+8
e=b
goto a
q:d=c+4
e=b
goto a
f:d=c
e=b+1
goto a
o:if 0<b{goto J
}
p=0
if l1==p{h=p
goto b
}
*_i32(a,uint32(l1))=c
h=p
goto b
J:d=c
e=b-1
goto a
c: *_i32(a,uint32(r))=F
G=1
goto H
x:O= *_i32(a,uint32(k))
if O==0{goto K
}
L:P= *_i32(a,uint32(l3)+84)
if P!= -1{goto d
}
*_i32(a,uint32(l3)+84)=C
goto d
K: *_i32(a,uint32(k))=125
goto L
y: *_i32(a,uint32(l3)+168)=g
goto z
A:w=g
goto B
C:n=v
goto D
E:x=1
goto F
G:F=65535
goto c
I:U= *_i32(a,uint32(f)+12)
d=U
e=b
goto a
u:H=4
goto v
}
func Fn656(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,u,c,e,p,f,q,g,h,i,r,b,v,w,j,x int32
var k,d,l,y,n,z,A,s,t int32
o=0
u=m.G0
c=u-16
m.G0=c
e= *_i32(a,uint32(l0))
p= *_i32(a,uint32(e)+4)
f=e+4
q=f
g=2147483647
h=e
i=o
r=o
c: *_i32(a,uint32(l0))=q+4
b=Fn660(m,l0,c+12,l1,l2,l3,l4)
a=m.M
if b<0{goto d
}
j= *_i32(a,uint32(c)+12)
x= *_i32(a,uint32(l4)+168)
if x<b{goto e
}
f:if i<b{goto g
}
k=i
h:if j<g{goto i
}
d=g
j:if b!=j{goto k
}
l=r
l:y= *_i32(a,uint32(h))
*_i32(a,uint32(h))=y|b
n= *_i32(a,uint32(l0))
z=int32(*_u16(a,uint32(n)+2))
if z<<16== -2147418112{q=n
g=d
h=n
i=k
r=l
goto c
}
if l==0{goto m
}
*_i32(a,uint32(f))=d
A= *_i32(a,uint32(l4)+164)
if uint32(k)<=uint32(A){s=d
goto a
}
*_i32(a,uint32(l4)+84)=p
*_i32(a,uint32(l1))=200
b:t=0
n:m.G0=c+16
return t
a: *_i32(a,uint32(f))=s
t=1
goto n
d:v= *_i32(a,uint32(l1))
if v==0{goto o
}
p:w= *_i32(a,uint32(l4)+84)
if w!= -1{goto b
}
*_i32(a,uint32(l4)+84)=p
goto b
o: *_i32(a,uint32(l1))=125
goto p
e: *_i32(a,uint32(l4)+168)=b
goto f
g:k=b
goto h
i:d=j
goto j
k:l=1
goto l
m:s=65535
goto a
}
func Fn660(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ab,cq,cr,cs,b,a9,ba,d,X,g,az,e,L,bb,y,c int32
var ct,j,u,ac,bc,bd,cu,aA,I,J,be,cv,bf,bg,ad,ae int32
var cw,aB,aC,bh,aD,cx,K,bi,h,f,af,aE,bj,cy,cz,cA int32
var cB,bk,i,k,bl,bm,N,aF,cC,bn,ag,bo,cD,ah,aG,bp int32
var aH,bq,aI,aJ,aK,br,O,cE,cF,aL,cG,aM,ai,aN,cH,aO int32
var cI,cJ,bs,bt,cK,aj,bu,cL,aP,cM,bv,T,bw,cN,cO,aQ int32
var aR,bx,by,bz,bA,aS,bB,bC,cP,aT,bD,aU,cQ,cR,cS,cT int32
var ak,cU,bE,cV,z,al,cW,aV,bF,am,aW,aX,bG,bH,P,bI int32
var l,p,an,bJ,bK,cX,bL,A,B,bM,cY,bN,bO,ao,bP,aY int32
var cZ,bQ,ap,bR,bS,bT,c0,Y,c1,Q,c2,aZ,c3,bU,a0,a1 int32
var a2,bV,aq,ar,bW,c4,bX,bY,c5,c6,U,c7,c8,n,q,as int32
var bZ,b0,c9,b1,C,D,b2,da,b3,b4,a3,b5,R,at,V,b6 int32
var db,Z,dc,S,dd,a4,de,df,dg,b7,a5,a6,a7,b8,au,av int32
var b9,dh,ca,cb,di,dj,W,dk,cc,dl,aw,aa,dm,cd,ce,a8 int32
var E,x,F,r,s,v,w,cf,dn,cg,ch,o,t,ax,ci,cj int32
var do,ck,G,H,cl,dp,cm,cn,ay,co,cp int32
ab=0
cq=m.G0
cr=m.G4
if cq-cr<65536{goto L
}
cs=m.G0
b=cs-32
m.G0=b
a9= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+24)=a9
ba= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=ba+1
if ba<=2000{goto M
}
*_i32(a,uint32(l2))=135
c:cp= -1
N:m.G0=b+32
return cp
L:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(l2))=125
goto c
x: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l0))=co
cp=g
goto N
M:d=a9
X=ab
g=ab
az=ab
e=ab
O:L= *_i32(a,uint32(d))
if 0<=L{goto P
}
y=1
c=0
switch int32(uint32(L+2147418112)>>16){case 0,24:co=d
goto x
case 1,25,33:b5=c
goto y
case 2:goto Q
case 3:goto R
case 4:goto S
case 5:goto T
case 6:goto U
case 7:goto V
case 8,21,43,45,47,49:r=c
s=c
v=g
w=e
goto b
case 9,13:goto W
default:goto d
case 11,22:E=y
x=y
F=e
goto e
case 14:goto X
case 15:goto Y
case 16,17,18,19:R=c
at=12
goto k
case 20:goto Z
case 23:goto aa
case 26:goto ab
case 31:goto ac
case 32:goto z
case 34,35,38:goto ad
case 36,37,39:goto ae
case 40,44,46,48,50:goto af
case 41,42:goto ag
case 57,58,59:aw=c
aa=y
goto A
case 60,61,62:goto ah
}
o: *_i32(a,uint32(l2))=190
goto c
ag:ch=0
o=d
t=ch
ai:ax= *_i32(a,uint32(o))
ci=int32(uint32(ax)>>16)
switch ci-32768{case 0:ck=0
goto B
case 1:goto aj
case 2,8,15,16,17,18,19,20,21,26,34,35,36,37,38,39,40:goto ak
case 3:goto al
default:case 13:goto am
case 24:goto an
case 25:goto ao
case 41,45,47,49,51:goto ap
}
if ax<0{G=o
H=t
goto f
}
cm=o
cn=t
aq:o=cm+4
t=cn
goto ai
ar:dn= *_i32(a,uint32(b)+24)
cg=dn+4
*_i32(a,uint32(b)+24)=cg
d=cg
X=r
g=cf
az=s
e=s+w
goto O
C: *_i32(a,uint32(l2))=187
goto c
b:cf=r+v
if cf<65536{goto ar
}
goto C
e:if g^2147483647<x{goto C
}
r=x
s=E
v=g
w=F
goto b
P:bb=1
E=bb
x=bb
F=e
goto e
S: *_i32(a,uint32(b)+24)=d+4
E=y
x=y
F=e
goto e
A:if X==0{goto p
}
if aa==0{goto p
}
dm=base.I32_div_u_s(g^2147483647,X)
if uint32(aa-1)<=uint32(dm){goto p
}
*_i32(a,uint32(l2))=187
goto c
ah: *_i32(a,uint32(b)+24)=d+8
cc= *_i32(a,uint32(d)+8)
if cc==65536{goto d
}
dl= *_i32(a,uint32(d)+4)
aw=dl
aa=cc
goto A
k: *_i32(a,uint32(b)+24)=d+at
V=b+24
b6=b+28
db=m.G0
Z=db-16
m.G0=Z
dc= *_i32(a,uint32(l5)+128)
S=dc+R<<3
if R<=0{goto q
}
dd=int32(*_u8(a,uint32(l5)+110))
if dd&32!=0{goto q
}
a4= *_i32(a,uint32(S))
if a4&1073741824!=0{W= -1
goto l
}
if 0<=a4{goto q
}
de= *_i32(a,uint32(V))
df=Fn661(m,de,2)
a=m.M
*_i32(a,uint32(V))=df
dg= *_i32(a,uint32(S)+4)
*_i32(a,uint32(b6))=dg
W=a4&65535
l:m.G0=Z+16
if W<0{goto c
}
dk= *_i32(a,uint32(b)+28)
E=dk
x=W
F=e
goto e
y:R=b5
at=4
goto k
V:b5=L&65535
goto y
Z:R=c
at=16
goto k
X:R=c
at=4
goto k
Y:n=d+4
q=0
as:as= *_i32(a,uint32(n))
bZ=int32(uint32(as)>>16)
switch bZ-32768{case 0:b1=0
goto D
case 1:goto at
case 2,8,15,16,17,18,19,20,21,26,34,35,36,37,38,39,40:goto au
case 3:goto av
default:case 13:goto aw
case 24:goto ax
case 25:goto ay
case 41,45,47,49,51:goto az
}
if as<0{C=n
D=q
goto g
}
b3=n
b4=q
aA:n=b3+4
q=b4
goto as
m:cW= *_i32(a,uint32(l5)+112)
if uint32(cW)<uint32(z){goto aB
}
if z==0{goto d
}
aV= *_i32(a,uint32(l5)+120)
bF= *_i32(a,uint32(aV))
if bF== -2147483648{P=aV
goto E
}
am=aV
aW=bF
aC:if aW&-65536== -2147155968{goto aD
}
if z|-2146959360==aW{P=am
goto E
}
aX=am
aE:bG=aX+4
bH= *_i32(a,uint32(aX)+4)
if bH!= -2147483648{am=bG
aW=bH
goto aC
}
P=bG
E: *_i32(a,uint32(b)+12)=P
bI=P+4
l=bI
p=0
aF:an= *_i32(a,uint32(l))
bJ=int32(uint32(an)>>16)
switch bJ-32768{case 0:bL=0
goto F
case 1:goto aG
case 2,8,15,16,17,18,19,20,21,26,34,35,36,37,38,39,40:goto aH
case 3:goto aI
default:case 13:goto aJ
case 24:goto aK
case 25:goto aL
case 41,45,47,49,51:goto aM
}
if an<0{A=l
B=p
goto h
}
bN=l
bO=p
aN:l=bN+4
p=bO
goto aF
G: *_i32(a,uint32(b)+24)=d+4
cV= *_i32(a,uint32(d)+4)
z=bE
al=cV
goto m
ac:bE=L&65535
goto G
Q:cS=int32(*_u8(a,uint32(l5)+105))
if cS&2!=0{goto d
}
cT=int32(*_u8(a,uint32(l5)+110))
if cT&32!=0{goto d
}
ak=L&65535
if 9<uint32(ak){bE=ak
goto G
}
cU= *_i32(a,uint32(l5+44+ak<<2))
z=ak
al=cU
goto m
z: *_i32(a,uint32(b)+24)=d+8
aj= *_i32(a,uint32(d)+8)
bu=int32(*_u16(a,uint32(l5)+88))
if bu==0{goto H
}
cL= *_i32(a,uint32(l5)+28)
aP= *_i32(a,uint32(d)+4)
cM= *_i32(a,uint32(l5)+96)
bv=c
T=cM
bw=bu
aO:cN=int32(*_u16(a,uint32(T+8)))
if cN==aP{goto aP
}
aT=bw
aQ:bD=bv+1
if uint32(bD)<uint32(aT&65535){bv=bD
T=T+12
bw=aT
goto aO
}
H: *_i32(a,uint32(l5)+84)=aj
*_i32(a,uint32(l2))=115
goto c
R:cK=int32(*_u8(a,uint32(l5)+105))
if cK&2!=0{goto d
}
goto z
ae:ag=b+24
bo=0
cD=m.G0
ah=cD-16
m.G0=ah
aG= *_i32(a,uint32(ag))
bp= *_i32(a,uint32(aG)+4)
aH=aG+4
bq=aH
aI=2147483647
aJ=aG
aK=bo
br=bo
aR: *_i32(a,uint32(ag))=bq+4
O=Fn660(m,ag,ah+12,l2,l3,l4,l5)
a=m.M
if O<0{goto aS
}
aL= *_i32(a,uint32(ah)+12)
cG= *_i32(a,uint32(l5)+168)
if cG<O{goto aT
}
aU:if aK<O{goto aV
}
aM=aK
aW:if aL<aI{goto aX
}
ai=aI
aY:if O!=aL{goto aZ
}
aN=br
a0:cH= *_i32(a,uint32(aJ))
*_i32(a,uint32(aJ))=cH|O
aO= *_i32(a,uint32(ag))
cI=int32(*_u16(a,uint32(aO)+2))
if cI<<16== -2147418112{bq=aO
aI=ai
aJ=aO
aK=aM
br=aN
goto aR
}
if aN==0{goto a1
}
*_i32(a,uint32(aH))=ai
cJ= *_i32(a,uint32(l5)+164)
if uint32(aM)<=uint32(cJ){bs=ai
goto I
}
*_i32(a,uint32(l5)+84)=bp
*_i32(a,uint32(l2))=200
J:bt=0
a2:m.G0=ah+16
if bt!=0{r=c
s=c
v=g
w=e
goto b
}
goto c
ad:aC=d+4
bh=b+24
aD=0
cx=m.G0
K=cx-16
m.G0=K
*_i32(a,uint32(K)+12)=aC
*_i32(a,uint32(l5)+84)= -1
*_i32(a,uint32(K)+8)=aD
bi= *_i32(a,uint32(aC))
if bi== -2147483648{N=aD
goto j
}
h=aC
f=aD
af=bi
a3:if 0<=af{i=h
k=f
goto a
}
switch int32(uint32(af+2147418112)>>16){case 0,2,8,9,10,11,12,13,21,22,29,30,41,42,43,45,47,49,51,52,53,54,55,56,57,58,59:i=h
k=f
goto a
case 1,7,14,25,33,34,35,38:goto a4
case 3,32:goto a5
case 4,27,28:goto a6
case 5:goto a7
case 6:goto a8
case 15:goto a9
case 16,17,18,19:goto ba
case 20:goto bb
case 23:goto bc
case 24:goto bd
case 26,60,61,62:goto be
case 31:goto bf
case 36,37,39:goto bg
case 40,44,46,48,50:goto bh
default:N=170
}
j:m.G0=K+16
*_i32(a,uint32(l2))=N
if N!=0{goto c
}
aF= *_i32(a,uint32(b)+24)
cC= *_i32(a,uint32(aF)+4)
bn=base.I32_rotl(cC+2144075776,int32(16))
if 9<=uint32(bn){goto bi
}
*_i32(a,uint32(b)+24)=aF+4
r=0
s=c
v=g
w=e
goto b
aa:ae=L&65535
switch ae-17{case 0:E=y
x=2
F=e
goto e
default:case 5:goto c
}
if 16<uint32(ae-6){goto bj
}
if ae!=14{goto K
}
cw= *_i32(a,uint32(l5)+104)
if cw&524288==0{goto K
}
*_i32(a,uint32(l2))=136
goto c
U: *_i32(a,uint32(b)+24)=d+16
r=c
s=c
v=g
w=e
goto b
T: *_i32(a,uint32(b)+24)=d+12
r=c
s=c
v=g
w=e
goto b
W:j=d
u=0
bk:ac= *_i32(a,uint32(j))
bc=int32(uint32(ac)>>16)
switch bc-32768{case 0:aA=0
goto r
case 1:goto bl
case 2,8,15,16,17,18,19,20,21,26,34,35,36,37,38,39,40:goto bm
case 3:goto bn
default:case 13:goto bo
case 24:goto bp
case 25:goto bq
case 41,45,47,49,51:goto br
}
if ac<0{I=j
J=u
goto i
}
bf=j
bg=u
bs:j=bf+4
u=bg
goto bk
ab: *_i32(a,uint32(b)+24)=d+8
r=c
s=c
v=g
w=e
goto b
af:ct= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+24)=d+ct<<2+4
r=c
s=c
v=g
w=e
goto b
s: *_i32(a,uint32(b)+24)=ad
if ad!=0{E=y
x=y
F=e
goto e
}
goto o
i:be=bc&32767
if 63<uint32(be){goto bt
}
cv=int32(*_u8(a,uint32(be)+uint32(_consts[0])))
bf=I+cv<<2
bg=J
goto bs
r:ad=aA
goto s
bo:aA=j
goto r
bq:if u==0{goto bu
}
I=j
J=u-1
goto i
bl:if 1|u!=0{I=j
J=u
goto i
}
aA=j
goto r
bm:I=j
J=u+1
goto i
br:cu= *_i32(a,uint32(j)+4)
I=j+cu<<2
J=u
goto i
bp:switch ac&65535-15{case 0,1:goto bv
default:I=j
J=u
goto i
case 12,13:goto bw
}
bn:if 9<uint32(ac&65534){goto bx
}
bd=0
by:I=j+bd
J=u
goto i
bx:bd=4
goto by
bw:I=j+8
J=u
goto i
bv:I=j+4
J=u
goto i
bu:ad=j
goto s
bt:ad=0
goto s
bj:r=0
s=c
v=g
w=e
goto b
K:aB=1
if!(uint32(aB)<uint32(ae-15)){*_i32(a,uint32(b)+24)=d+4
E=y
x=aB
F=e
goto e
}
E=y
x=aB
F=e
goto e
bz:N=0
goto j
a:bl=i+4
*_i32(a,uint32(K)+12)=bl
bm= *_i32(a,uint32(i)+4)
if bm!= -2147483648{h=bl
f=k
af=bm
goto a3
}
goto bz
bc:if uint32(af+2145910769)<2{goto bA
}
bk=0
bB:i=h+bk
k=f
goto a
bg:cz=Fn656(m,K+12,K+8,l3,l4,l5)
a=m.M
if cz!=0{goto bC
}
cB= *_i32(a,uint32(K)+8)
N=cB
goto j
bh:bj=h+4
cy= *_i32(a,uint32(bj))
i=bj+cy<<2
k=f
goto a
a7:i=h+12
k=f
goto a
be:i=h+8
k=f
goto a
a6:i=h+4
k=f
goto a
a8:i=h+16
k=f
goto a
bb:i=h+12
k=f+1
goto a
ba:i=h+8
k=f+1
goto a
a9:i=h+4
k=f+1
goto a
a5:i=h+8
k=f
goto a
bf:i=h+4
k=f
goto a
a4:i=h
k=f+1
goto a
bd:if 0<f{goto bD
}
aE=0
if bh==aE{N=aE
goto j
}
*_i32(a,uint32(bh))=h
N=aE
goto j
bD:i=h
k=f-1
goto a
bC:cA= *_i32(a,uint32(K)+12)
i=cA
k=f
goto a
bA:bk=4
goto bB
bE: *_i32(a,uint32(b)+24)=aF+12
r=0
s=c
v=g
w=e
goto b
bi:if uint32(bn-9)<3{goto bE
}
r=0
s=c
v=g
w=e
goto b
I: *_i32(a,uint32(aH))=bs
bt=1
goto a2
aS:cE= *_i32(a,uint32(l2))
if cE==0{goto bF
}
bG:cF= *_i32(a,uint32(l5)+84)
if cF!= -1{goto J
}
*_i32(a,uint32(l5)+84)=bp
goto J
bF: *_i32(a,uint32(l2))=125
goto bG
aT: *_i32(a,uint32(l5)+168)=O
goto aU
aV:aM=O
goto aW
aX:ai=aL
goto aY
aZ:aN=1
goto a0
a1:bs=65535
goto I
bH:if L&-65536== -2145320960{z=aU
al=aj
goto m
}
cQ=int32(*_u16(a,uint32(T+10)))
if cQ!=0{goto d
}
cR=int32(*_u8(a,uint32(l5)+110))
if cR&32==0{z=aU
al=aj
goto m
}
goto d
bI:aU= *_i32(a,uint32(T+4))
if aU!=0{goto bH
}
goto H
aP:cO= *_i32(a,uint32(T))
if aP!=0{goto bJ
}
bK:bC=0
bL:if bC==0{goto bI
}
cP=int32(*_u16(a,uint32(l5)+88))
aT=cP
goto aQ
bJ:aQ=cL+aj
aR=cO
bx=aP
bM:by=int32(*_u8(a,uint32(aQ)))
bz=int32(*_u8(a,uint32(aR)))
if by!=bz{goto bN
}
aS=1
bB=bx-aS
if bB!=0{aQ=aQ+aS
aR=aR+aS
bx=bB
goto bM
}
goto bK
bN:if uint32(bz)<uint32(by){goto bO
}
bA= -1
bP:bC=bA
goto bL
bO:bA=1
goto bP
aB: *_i32(a,uint32(l2))=115
*_i32(a,uint32(l5)+84)=al
goto c
aD:aX=am+4
goto aE
t:if ao==0{goto o
}
bP= *_i32(a,uint32(b)+24)
if base.B2i32(uint32(P)<uint32(bP))&base.B2i32(uint32(bP)<uint32(ao))!=0{goto d
}
if l4!=0{goto bQ
}
bR: *_i32(a,uint32(b)+20)=P
*_i32(a,uint32(b)+16)=l4
*_i32(a,uint32(b)+12)=bI
ap=b+12
bR=b+28
bS=16
bT=b+bS
c0=m.G0
Y=c0-bS
m.G0=Y
c1= *_i32(a,uint32(l5)+128)
Q=c1+z<<3
if z<=0{goto u
}
c2=int32(*_u8(a,uint32(l5)+110))
if c2&32!=0{goto u
}
aZ= *_i32(a,uint32(Q))
if aZ&1073741824!=0{U= -1
goto n
}
if 0<=aZ{goto u
}
c3= *_i32(a,uint32(Q)+4)
*_i32(a,uint32(bR))=c3
U=aZ&65535
n:m.G0=Y+16
if U<0{goto bS
}
c8= *_i32(a,uint32(b)+28)
E=c8
x=U
F=e
goto e
h:bM=bJ&32767
if 63<uint32(bM){goto bT
}
cY=int32(*_u8(a,uint32(bM)+uint32(_consts[0])))
bN=A+cY<<2
bO=B
goto aN
F:ao=bL
goto t
aJ:A=l
B=p
goto h
aL:if p==0{goto bU
}
A=l
B=p-1
goto h
aG:if 2|p!=0{A=l
B=p
goto h
}
bL=l
goto F
aH:A=l
B=p+1
goto h
aM:cX= *_i32(a,uint32(l)+4)
A=l+cX<<2
B=p
goto h
aK:switch an&65535-15{case 0,1:goto bV
default:A=l
B=p
goto h
case 12,13:goto bW
}
aI:if 9<uint32(an&65534){goto bX
}
bK=0
bY:A=l+bK
B=p
goto h
bX:bK=4
goto bY
bW:A=l+8
B=p
goto h
bV:A=l+4
B=p
goto h
bU:ao=l
goto t
bT:ao=0
goto t
bQ:aY=l4
bZ:cZ= *_i32(a,uint32(aY)+4)
if cZ==P{goto d
}
bQ= *_i32(a,uint32(aY))
if bQ!=0{aY=bQ
goto bZ
}
goto bR
u:bU=Fn660(m,ap,Y+12,l2,l3,bT,l5)
a=m.M
if 0<=bU{goto b0
}
b1:bY= -1
if z<=0{U=bY
goto n
}
c5= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=c5|1073741824
U=bY
goto n
b2:if 0<z{goto b3
}
b4: *_i32(a,uint32(bR))=aq
U=ar
goto n
b0:a0=2147483647
a1= -1
a2=bU
b5:bV= *_i32(a,uint32(Y)+12)
if bV<a0{goto b6
}
aq=a0
b7:if a1<a2{goto b8
}
ar=a1
b9:bW= *_i32(a,uint32(ap))
c4= *_i32(a,uint32(bW))
if c4== -2145845248{goto b2
}
*_i32(a,uint32(ap))=bW+4
bX=Fn660(m,ap,Y+12,l2,l3,bT,l5)
a=m.M
if 0<=bX{a0=aq
a1=ar
a2=bX
goto b5
}
goto b1
b6:aq=bV
goto b7
b8:ar=a2
goto b9
b3: *_i32(a,uint32(Q)+4)=aq
c6= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=ar|c6| -2147483648
goto b4
bS:c7= *_i32(a,uint32(l2))
if c7==0{goto d
}
goto c
v: *_i32(a,uint32(b)+24)=a3
r=c
s=c
v=g
w=e
goto b
g:b2=bZ&32767
if 63<uint32(b2){goto ca
}
da=int32(*_u8(a,uint32(b2)+uint32(_consts[0])))
b3=C+da<<2
b4=D
goto aA
D:a3=b1
goto v
aw:C=n
D=q
goto g
ay:if q==0{goto cb
}
C=n
D=q-1
goto g
at:if 2|q!=0{C=n
D=q
goto g
}
b1=n
goto D
au:C=n
D=q+1
goto g
az:c9= *_i32(a,uint32(n)+4)
C=n+c9<<2
D=q
goto g
ax:switch as&65535-15{case 0,1:goto cc
default:C=n
D=q
goto g
case 12,13:goto cd
}
av:if 9<uint32(as&65534){goto ce
}
b0=0
cf:C=n+b0
D=q
goto g
ce:b0=4
goto cf
cd:C=n+8
D=q
goto g
cc:C=n+4
D=q
goto g
cb:a3=n
goto v
ca:a3=0
goto v
q:b7=Fn660(m,V,Z+12,l2,l3,l4,l5)
a=m.M
if 0<=b7{goto cg
}
ch:cb= -1
if R<=0{W=cb
goto l
}
di= *_i32(a,uint32(S))
*_i32(a,uint32(S))=di|1073741824
W=cb
goto l
ci:if 0<R{goto cj
}
ck: *_i32(a,uint32(b6))=au
W=av
goto l
cg:a5=2147483647
a6= -1
a7=b7
cl:b8= *_i32(a,uint32(Z)+12)
if b8<a5{goto cm
}
au=a5
cn:if a6<a7{goto co
}
av=a6
cp:b9= *_i32(a,uint32(V))
dh= *_i32(a,uint32(b9))
if dh== -2145845248{goto ci
}
*_i32(a,uint32(V))=b9+4
ca=Fn660(m,V,Z+12,l2,l3,l4,l5)
a=m.M
if 0<=ca{a5=au
a6=av
a7=ca
goto cl
}
goto ch
cm:au=b8
goto cn
co:av=a7
goto cp
cj: *_i32(a,uint32(S)+4)=au
dj= *_i32(a,uint32(S))
*_i32(a,uint32(S))=av|dj| -2147483648
goto ck
p:if aw!=0{goto cq
}
cd=az
cr:ce=e-cd
if aw!=0{goto cs
}
a8=0
ct:if aa==0{goto cu
}
E=a8
x=(aa-1)*X
F=ce
goto e
cq:cd=0
goto cr
cs:a8=(aw-1)*az
goto ct
cu:r=c
s=a8
v=g-X
w=ce
goto b
w:if ay!=0{co=ay
goto x
}
goto o
f:cl=ci&32767
if 63<uint32(cl){goto cv
}
dp=int32(*_u8(a,uint32(cl)+uint32(_consts[0])))
cm=G+dp<<2
cn=H
goto aq
B:ay=ck
goto w
am:G=o
H=t
goto f
ao:if t==0{goto cw
}
G=o
H=t-1
goto f
aj:if ch|t!=0{G=o
H=t
goto f
}
ck=o
goto B
ak:G=o
H=t+1
goto f
ap:do= *_i32(a,uint32(o)+4)
G=o+do<<2
H=t
goto f
an:switch ax&65535-15{case 0,1:goto cx
default:G=o
H=t
goto f
case 12,13:goto cy
}
al:if 9<uint32(ax&65534){goto cz
}
cj=0
cA:G=o+cj
H=t
goto f
cz:cj=4
goto cA
cy:G=o+8
H=t
goto f
cx:G=o+4
H=t
goto f
cw:ay=o
goto w
cv:ay=0
goto w
}
func Fn662(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var C,g,D,f,E,l,F,b,c,i,r,s,G,t,d,e int32
var u,H,v,w,n,I,x,o,p,q,y,j,k,z,J,A int32
var B,K,L,h int32
C=m.G0
g=C-16
m.G0=g
D= *_i32(a,uint32(l7)+128)
f=D+l5<<3
if l5<=0{goto c
}
E=int32(*_u8(a,uint32(l7)+110))
if E&32!=0{goto c
}
l= *_i32(a,uint32(f))
if l&1073741824!=0{h= -1
goto b
}
if 0<=l{goto c
}
if l2!=0{goto f
}
g:I= *_i32(a,uint32(f)+4)
*_i32(a,uint32(l1))=I
h=l&65535
b:m.G0=g+16
return h
c:x=Fn660(m,l0,g+12,l3,l4,l6,l7)
a=m.M
if 0<=x{goto h
}
i:B= -1
if l5<=0{h=B
goto b
}
K= *_i32(a,uint32(f))
*_i32(a,uint32(f))=K|1073741824
h=B
goto b
f:F= *_i32(a,uint32(l0))
b=F
c=0
j:i= *_i32(a,uint32(b))
r=int32(uint32(i)>>16)
switch r-32768{case 0:t=0
goto e
case 1:goto k
case 2,8,15,16,17,18,19,20,21,26,34,35,36,37,38,39,40:goto l
case 3:goto m
default:case 13:goto n
case 24:goto o
case 25:goto p
case 41,45,47,49,51:goto q
}
if i<0{d=b
e=c
goto a
}
v=b
w=c
r:b=v+4
c=w
goto j
d: *_i32(a,uint32(l0))=n
goto g
a:u=r&32767
if 63<uint32(u){goto s
}
H=int32(*_u8(a,uint32(u)+uint32(_consts[0])))
v=d+H<<2
w=e
goto r
e:n=t
goto d
n:d=b
e=c
goto a
p:if c==0{goto t
}
d=b
e=c-1
goto a
k:if 2|c!=0{d=b
e=c
goto a
}
t=b
goto e
l:d=b
e=c+1
goto a
q:G= *_i32(a,uint32(b)+4)
d=b+G<<2
e=c
goto a
o:switch i&65535-15{case 0,1:goto u
default:d=b
e=c
goto a
case 12,13:goto v
}
m:if 9<uint32(i&65534){goto w
}
s=0
x:d=b+s
e=c
goto a
w:s=4
goto x
v:d=b+8
e=c
goto a
u:d=b+4
e=c
goto a
t:n=b
goto d
s:n=0
goto d
y:if 0<l5{goto z
}
A: *_i32(a,uint32(l1))=j
h=k
goto b
h:o=2147483647
p= -1
q=x
B:y= *_i32(a,uint32(g)+12)
if y<o{goto C
}
j=o
D:if p<q{goto E
}
k=p
F:z= *_i32(a,uint32(l0))
J= *_i32(a,uint32(z))
if J== -2145845248{goto y
}
*_i32(a,uint32(l0))=z+4
A=Fn660(m,l0,g+12,l3,l4,l6,l7)
a=m.M
if 0<=A{o=j
p=k
q=A
goto B
}
goto i
C:j=y
goto D
E:k=q
goto F
z: *_i32(a,uint32(f)+4)=j
L= *_i32(a,uint32(f))
*_i32(a,uint32(f))=k|L| -2147483648
goto A
}
func Fn3755(m*base.Module,l0 float64,l1 int32)int32{a:=m.M
var cj,g,ck,cl,aE,b,Y,C,Z,aF,aa,ab,aG,aH,aI,aJ int32
var cm,cn,aK,co,l,aL,n,h,d,D,y,ac,aM,aN,aO,aP int32
var aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,j,k int32
var cp,a4,ad,a5,a6,cq,t,a7,cr,cs,a8,a9,E,ct,ba,F int32
var bb,ae,cu,u,bc,cv,cw,c,o,i,G,bd,r,af,be,bf int32
var cx,bg,bh,bi,ag,cy,cz,ah,bj,cA,bk,bl,bm,H,ai,bn int32
var bo,cB,I,bp,bq,aj,cC,J,cD,br,bs,bt,K,ak,bu,bv int32
var cE,L,bw,bx,e,by int32
var bz,al,bA,p,bB,bC,am,bD,bE,cF,bF,bG,bH,bI,bJ,bK int64
var bL,bM,bN,bO,bP,f,an,s,ao,q,v,bQ,N,bR,bS,O int64
var ap,aq,bT,bU,bV,bW,bX,bY,bZ,b0,ar,z,w,b1,as,at int64
var b2,P,b3,b4,b5,Q,au,av,aw,R,S,ax,ay,az,T,cG int64
var A,aA,aB,b6,b7,b8,b9,U,V,ca,aC,cb,cc,cd,aD,x int64
var ce,W,cf,cg,ch,ci,B,X int64
_=cn
cj=m.G0
g=cj-32
m.G0=g
if base.F64_eq(l0,float64(0))!=0{goto i
}
bz=base.I64_reinterpret_f64(l0)
if bz<0{goto j
}
al=bz
b=l1
Y=0
k:bA=al&4503599627370495
C=base.I32_wrap_i64(int64(uint64(al)>>52))&2047
if C!=0{goto l
}
p=bA
m:bB=1
bC=p<<(uint(bB)%64)
am=bC|bB
if C!=0{goto n
}
Z= -1074
o:aF=Z-1
if C!=0{goto p
}
bD=base.I64_clz(am&9007199254740991)
aa= -1065-base.I32_wrap_i64(bD)
bE=am<<(uint(53-(bD^63))%64)
q:ab=g+16
*_i32(a,uint32(ab)+12)=0
aG=aa-10
aH=3
aI=(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-61-aG),float64(0.30102999566398114))))+347)>>(uint(aH)%32)+1
aJ=aI<<4
cm=int32(*_i16(a,uint32(aJ)+uint32(_consts[1])))
*_i32(a,uint32(ab)+8)=cm
cF= *_i64(a,uint32(aJ)+uint32(_consts[2]))
*_i64(a,uint32(ab))=cF
*_i32(a,uint32(g+12))=348-aI<<(uint(aH)%32)
cn=base.B2i32(p==4503599627370496)
if p==4503599627370496{goto r
}
bF=bC-1
s:if p==4503599627370496{goto t
}
aK=aF
u:bG=bF<<(uint(base.I64_extend_i32_u(aK-aG))%64)
bH=bE<<10
co= *_i32(a,uint32(g)+24)
bI= *_i64(a,uint32(g)+16)
if p==0{goto v
}
bJ=0
bK=p
w:bL=1
bM=bJ+bL
bN=bK<<(uint(bL)%64)
if 0<=bN{bJ=bM
bK=bN
goto w
}
bO=bM&4294967295
x:bP=p<<(uint(bO)%64)
f=32
an=int64(uint64(bP)>>(uint(f)%64))
s=int64(uint64(bI)>>(uint(f)%64))
ao=an*s
q=4294967295
v=bI&q
bQ=an*v
N=int64(uint64(bQ)>>(uint(f)%64))
bR=bP&q
bS=bR*s
O=int64(uint64(bS)>>(uint(f)%64))
ap=bQ&q+int64(uint64(v*bR)>>(uint(f)%64))+bS&q
aq=2147483648
bT=int64(uint64(bG)>>(uint(f)%64))
bU=v*bT
bV=int64(uint64(bU)>>(uint(f)%64))
bW=bT*s
bX=bG&q
bY=s*bX
bZ=int64(uint64(bY)>>(uint(f)%64))
b0=bU&q+int64(uint64(v*bX)>>(uint(f)%64))+bY&q
ar=1
z=base.I64_extend_i32_u(-54-(aa+co))
w=ar<<(uint(z)%64)
b1=w-ar
as=int64(uint64(bH)>>(uint(f)%64))
at=s*as
b2=v*as
P=int64(uint64(b2)>>(uint(f)%64))
b3=4294966272
b4=bH&b3
b5=s*b4
Q=int64(uint64(b5)>>(uint(f)%64))
au=b5&b3
av=b2&q
aw=int64(uint64(v*b4)>>(uint(f)%64))
R=at+P+Q+int64(uint64(au+(av+aw)+aq)>>(uint(f)%64))-ar
l=base.I32_wrap_i64(int64(uint64(R)>>(uint(z)%64)))
if uint32(l)<10{n=1
goto d
}
if uint32(l)<100{n=2
goto d
}
if uint32(l)<1000{n=3
goto d
}
if uint32(l)<10000{n=4
goto d
}
if uint32(l)<100000{n=5
goto d
}
if uint32(l)<1000000{n=6
goto d
}
if uint32(l)<10000000{n=7
goto d
}
if uint32(l)<100000000{n=8
goto d
}
if uint32(l)<1000000000{goto y
}
aL=10
z:n=aL
d:h=l1+127
S=R-(ao+N+O+int64(uint64(ap+aq)>>(uint(f)%64)))
ax=R+(bV+bW+bZ+int64(uint64(b0+aq)>>(uint(f)%64))^ -1)
ay=R&b1
d=l
D=n
y=b
ac=n<<3
A:switch D-1{case 0:j=d
k=0
goto c
case 1:goto B
case 2:goto C
case 3:goto D
case 4:goto E
case 5:goto F
case 6:goto G
case 7:goto H
case 8:goto I
case 9:goto J
default:}
aC=ax
cb=ay
a8=D
a9=21366800-ac
E=y
K:cc=cb*10
cd=int64(uint64(cc)>>(uint(z)%64))
if b==E{goto L
}
M:ct=base.I32_wrap_i64(cd)+48
*_u8(a,uint32(E))=uint8(ct)
ba=E+1
if ba!=h{F=ba
goto e
}
c=h-b
b:o= *_i32(a,uint32(g)+12)
i=o+c
if o<0{goto f
}
if 21<i{goto f
}
if o==0{e=i
goto a
}
G=c+b
if uint32(G+o)<uint32(h){goto N
}
bd=h-G
if bd==0{e=i
goto a
}
base.MemoryFill(m,G,int32(48),bd)
e=i
a:by=e+Y
O:m.G0=g+32
return by
i:ck=48
*_u8(a,uint32(l1))=uint8(ck)
by=1
goto O
j:cl=45
*_u8(a,uint32(l1))=uint8(cl)
aE=1
al=base.I64_reinterpret_f64(l0)^int64(-9223372036854775807-1)
b=l1+aE
Y=aE
goto k
l:p=bA|4503599627370496
goto m
n:Z=C-1075
goto o
p:aa=aF
bE=am
goto q
r:bF=18014398509481983
goto s
t:aK=Z-2
goto u
v:bO=64
goto x
y:aL=9
goto z
P:cq= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+12)=cq+a6
t=ad-b
if uint64(S)<=uint64(T){c=t
goto b
}
cG= *_i64(a,uint32(a5)+uint32(_consts[3]))
A=cG<<(uint(z)%64)
if uint64(ax-T)<uint64(A){c=t
goto b
}
aA=2147483648
aB=32
b6=int64(uint64(au+aw+av+aA)>>(uint(aB)%64))
b7=ay+A
b8=b7+az
b9=int64(uint64(ap+aA)>>(uint(aB)%64))
a7=t+b-1
U=0
V=b6+(P+Q)+at
Q:ca=U+b8
if base.B2i32(uint64(V+(b9+(N+O)+ao+T^-1))<=uint64(U+(b7+O+N+b9+s*(an-as)-Q-P-b6+az+1)))&base.B2i32(uint64(S)<=uint64(ca))!=0{c=t
goto b
}
cr=int32(*_u8(a,uint32(a7)))
cs=cr-1
*_u8(a,uint32(a7))=uint8(cs)
if uint64(S)<=uint64(ca){c=t
goto b
}
if uint64(A)<=uint64(V+(-2-(b8+(bV+bZ+int64(uint64(b0+aA)>>(uint(aB)%64))+bW)))){U=U+A
V=V-A
goto Q
}
c=t
goto b
c:if b==y{goto R
}
S:cp=j+48
*_u8(a,uint32(y))=uint8(cp)
a4=y+1
if a4!=h{ad=a4
goto g
}
c=h-b
goto b
B:a2=10
a3=base.I32_div_u_s(d,a2)
j=a3
k=d-a3*a2
goto c
C:a0=100
a1=base.I32_div_u_s(d,a0)
j=a1
k=d-a1*a0
goto c
D:aY=1000
aZ=base.I32_div_u_s(d,aY)
j=aZ
k=d-aZ*aY
goto c
E:aW=10000
aX=base.I32_div_u_s(d,aW)
j=aX
k=d-aX*aW
goto c
F:aU=100000
aV=base.I32_div_u_s(d,aU)
j=aV
k=d-aV*aU
goto c
G:aS=1000000
aT=base.I32_div_u_s(d,aS)
j=aT
k=d-aT*aS
goto c
H:aQ=10000000
aR=base.I32_div_u_s(d,aQ)
j=aR
k=d-aR*aQ
goto c
I:aO=100000000
aP=base.I32_div_u_s(d,aO)
j=aP
k=d-aP*aO
goto c
J:aM=1000000000
aN=base.I32_div_u_s(d,aM)
j=aN
k=d-aN*aM
goto c
g:a5=ac-8
a6=D-1
az=base.I64_extend_i32_u(k)<<(uint(z)%64)
T=az+ay
if uint64(ax)<uint64(T){d=k
D=a6
y=ad
ac=a5
goto A
}
goto P
R:if j==0{ad=b
goto g
}
goto S
T:cu= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+12)=cu+ae
if ae+1<= -9{goto U
}
u=F-b
if uint64(aD-x)<uint64(w){c=u
goto b
}
ce= *_i64(a,uint32(bb))
W=ce*S
if uint64(W)<=uint64(x){c=u
goto b
}
cf=0
cg=2147483648
ch=32
ci=x+w
bc=u+b-1
B=ci
X=cf
V:if base.B2i32(uint64(X+(W-x))<=uint64(B+(cf-ce*(P+Q+int64(uint64(au+aw+av+cg)>>(uint(ch)%64))+at+(N+O+int64(uint64(ap+cg)>>(uint(ch)%64))+ao^-1)))))&base.B2i32(uint64(W)<=uint64(B))!=0{c=u
goto b
}
cv=int32(*_u8(a,uint32(bc)))
cw=cv-1
*_u8(a,uint32(bc))=uint8(cw)
if uint64(W)<=uint64(B){c=u
goto b
}
if uint64(w)<=uint64(X+(aC*10-ci)){B=B+w
X=X-w
goto V
}
c=u
goto b
e:bb=a9+8
ae=a8-1
aD=aC*10
x=cc&b1
if uint64(aD)<=uint64(x){aC=aD
cb=x
a8=ae
a9=bb
E=F
goto K
}
goto T
L:if cd&255==0{F=b
goto e
}
goto M
U:c=F-b
goto b
f:r=i-1
if uint32(r)<=20{goto W
}
bg=5
if uint32(i+bg)<=uint32(bg){goto X
}
bj=1
if c==bj{goto Y
}
bq=b+2
aj=c-1
if uint32(h)<=uint32(bq+aj){goto Z
}
if aj!=0{goto aa
}
ab:cC=46
*_u8(a,uint32(b)+1)=uint8(cC)
J=c+b
cD=101
*_u8(a,uint32(J+1))=uint8(cD)
if uint32(J+6)<uint32(h){goto ac
}
bx=0
ad:e=bx+c+2
goto a
N:if o==0{e=i
goto a
}
base.MemoryFill(m,G,int32(48),o)
e=i
goto a
W:af=i+b
be=af+1
if uint32(h)<=uint32(be-o){goto ae
}
bf=0-o
if bf!=0{goto af
}
ag:cx=46
*_u8(a,uint32(af))=uint8(cx)
e=c+1
goto a
ae:e=c
goto a
af:base.MemoryCopy(m,be,af,bf)
goto ag
X:bh=2-i
bi=b+bh
if uint32(h)<=uint32(bi+c){goto ah
}
ag=b+2
if uint32(h)<=uint32(ag){goto ai
}
if c!=0{goto aj
}
ak:cy=48
*_u8(a,uint32(l1+Y))=uint8(cy)
cz=46
*_u8(a,uint32(b)+1)=uint8(cz)
if i==0{goto h
}
ah=0-i
if uint32(h)<=uint32(ag+ah){goto al
}
if ah==0{goto h
}
base.MemoryFill(m,ag,int32(48),ah)
h:e=c+bh
goto a
ah:e=c
goto a
ai:e=c
goto a
aj:base.MemoryCopy(m,bi,b,c)
goto ak
al:e=c
goto a
Y:if uint32(h)<=uint32(b+1){e=bj
goto a
}
cA=101
*_u8(a,uint32(b)+1)=uint8(cA)
if uint32(h)<=uint32(b+6){e=2
goto a
}
bk=0
if r<bk{goto am
}
bl=43
an: *_u8(a,uint32(b)+2)=uint8(bl)
bm=r>>31
H=r^bm-bm
ai=bk
ao:bn=10
bo=base.I32_div_u_s(H,bn)
cB=H-bo*bn|48
*_u8(a,uint32(ai+g+18))=uint8(cB)
I=ai-1
if 9<uint32(H){H=bo
ai=I
goto ao
}
bp=0-I
if bp!=0{goto ap
}
aq:e=3-I
goto a
am:bl=45
goto an
ap:base.MemoryCopy(m,b+3,I+g+19,bp)
goto aq
Z:e=c
goto a
aa:base.MemoryCopy(m,bq,b+1,aj)
goto ab
ac:br=0
if r<br{goto ar
}
bs=43
as: *_u8(a,uint32(J+2))=uint8(bs)
bt=r>>31
K=r^bt-bt
ak=br
at:bu=10
bv=base.I32_div_u_s(K,bu)
cE=K-bv*bu|48
*_u8(a,uint32(ak+g+18))=uint8(cE)
L=ak-1
if 9<uint32(K){K=bv
ak=L
goto at
}
bw=0-L
if bw!=0{goto au
}
av:bx=1-L
goto ad
ar:bs=45
goto as
au:base.MemoryCopy(m,J+3,L+g+19,bw)
goto av
}
func Fn3910(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var iZ,uB,bG,uC,b,uD,Q,uE,uF,i0,i1,uG,uH,uI,e4,e5 int32
var uJ,uK,uL,uM,a8,i2,i3,uN,ca,uO,J,uP,uQ,c,e6,cb int32
var e7,i4,e8,e9,i5,i6,i7,i8,uR,uS,i9,uT,aq,ja,ar,R int32
var r,cc,bH,fa,jb,jc,jd,je,jf,jg,jh,ji,jj,jk,jl,jm int32
var jn,jo,jp,jq,jr,js,ae,af,uU,jt,fb,ju,jv,uV,a9,jw int32
var uW,uX,jx,jy,cd,uY,jz,ce,jA,fc,uZ,ba,jB,u0,u1,d int32
var aC,Y,cf,jC,aV,fd,jD,jE,u2,jF,jG,jH,fe,u3,u4,ff int32
var jI,u5,jJ,jK,jL,cg,fg,jM,jN,u6,ch,jO,jP,fh,u7,ci int32
var u8,jQ,jR,jS,cj,fi,jT,jU,u9,ck,jV,jW,x,fj,jX,jY int32
var va,cl,vb,K,vc,vd,e,fk,cm,fl,jZ,fm,fn,j0,j1,j2 int32
var j3,ve,vf,j4,vg,as,j5,at,S,s,cn,bI,fo,j6,j7,j8 int32
var j9,ka,kb,kc,kd,ke,kf,kg,kh,ki,kj,kk,kl,km,kn,ag int32
var ah,vh,ko,fp,kp,kq,vi,bb,kr,vj,vk,ks,kt,co,vl,ku int32
var cp,kv,fq,vm,bc,kw,vn,vo,f,aD,Z,cq,kx,aW,fr,ky int32
var kz,vp,kA,kB,kC,fs,vq,vr,ft,kD,vs,kE,kF,kG,cr,fu int32
var kH,kI,vt,cs,kJ,kK,fv,vu,ct,vv,kL,kM,kN,cu,fw,kO int32
var kP,vw,cv,kQ,kR,y,fx,vx,kS,vy,kT,vz,kU,vA,kV,vB int32
var kW,vC,kX,vD,kY,vE,kZ,vF,k0,vG,k1,vH,k2,vI,k3,vJ int32
var k4,vK,k5,vL,vM,k6,vN,k7,vO,vP,k8,vQ,vR,k9,vS,vT int32
var la,vU,lb,vV,lc,vW,fy,cw,cx,bd,bJ,fz,ld,le,vX,lf int32
var vY,lg,vZ,lh,v0,bK,fA,li,fB,lj,v1,lk,v2,ll,v3,v4 int32
var lm,v5,ln,v6,lo,v7,v8,lp,v9,lq,wa,cy,wb,L,wc,wd int32
var g,fC,cz,fD,lr,fE,fF,ls,lt,lu,lv,we,wf,lw,wg,au int32
var lx,av,T,t,cA,bL,fG,ly,lz,lA,lB,lC,lD,lE,lF,lG int32
var lH,lI,lJ,lK,lL,lM,lN,lO,lP,ai,aj,wh,lQ,fH,lR,lS int32
var wi,be,lT,wj,wk,lU,lV,cB,wl,lW,cC,lX,fI,wm,bf,lY int32
var wn,wo,h,aE,aa,cD,lZ,aX,fJ,l3,l4,wp,l5,l6,l7,fK int32
var wq,wr,fL,l8,ws,l9,ma,mb,cE,fM,mc,md,wt,cF,me,mf int32
var fN,wu,cG,wv,mg,mh,mi,cH,fO,mj,mk,ww,cI,ml,mm,z int32
var fP,wx,mn,wy,wz,mo,wA,mp,wB,mq,wC,wD,fQ,mr,ms,mt int32
var fR,mu,fS,fT,wE,mv,wF,cJ,wG,fU,mw,mx,my,mz,fV,mA int32
var fW,fX,wH,mB,wI,mC,mD,mE,mF,mG,wJ,p,wK,mH,wL,wM int32
var U,wN,wO,mI,mJ,wP,wQ,wR,fY,fZ,wS,wT,wU,wV,aF,mK int32
var wW,cK,wX,wY,wZ,cL,w0,N,w1,w2,i,f0,cM,f1,mL,f2 int32
var f3,mM,mN,mO,mP,w3,w4,mQ,w5,aw,mR,ax,V,u,cN,bM int32
var f4,mS,mT,mU,mV,mW,mX,mY,mZ,m0,m1,m2,m3,m4,m5,m6 int32
var m7,m8,m9,ak,al,w6,na,f5,nb,nc,w7,bg,nd,w8,w9,ne int32
var nf,cO,xa,ng,cP,nh,f6,xb,bh,ni,xc,xd,j,aG,ab,cQ int32
var nj,aY,f7,nk,nl,xe,nm,nn,no,f8,xf,xg,f9,np,xh,nq int32
var nr,ns,cR,ga,nt,nu,xi,cS,nv,nw,gb,xj,cT,xk,nx,ny int32
var nz,cU,gc,nA,nB,xl,cV,nC,nD,A,bN,nE,xm,cW,xn,xo int32
var xp,cX,xq,O,xr,xs,k,gd,cY,ge,nF,gf,gg,nG,nH,nI int32
var nJ,xt,xu,nK,xv,ay,nL,az,W,v,cZ,bO,gh,nM,nN,nO int32
var nP,nQ,nR,nS,nT,nU,nV,nW,nX,nY,nZ,n0,n1,n2,n3,am int32
var an,xw,n4,gi,n5,n6,xx,bi,n7,xy,xz,n8,n9,c0,xA,oa int32
var c1,ob,gj,xB,bj,oc,xC,xD,l,aH,ac,c2,od,aZ,gk,oe int32
var of,xE,og,oh,oi,gl,xF,xG,gm,oj,xH,ok,ol,om,c3,gn int32
var on,oo,xI,c4,op,oq,gp,xJ,c5,xK,or,os,ot,c6,gq,ou int32
var ov,xL,c7,ow,ox,B,bP,oy,xM,c8,xN,xO,xP,oz,c9,xQ int32
var xR,xS,gr,da,xT,xU,xV,oA,db,xW,xX,xY,oB,dc,xZ,x0 int32
var x1,oC,dd,x2,x3,x4,oD,de,x5,x6,x7,oE,df,x8,x9,ya int32
var oF,dg,yb,yc,yd,oG,dh,ye,yf,yg,oH,di,yh,yi,yj,oI int32
var dj,yk,yl,ym,oJ,dk,yn,yo,yp,oK,dl,yq,yr,ys,yt,gs int32
var dm,yu,yv,yw,oL,dn,yx,yy,yz,yA,gt,do,yB,yC,yD,yE int32
var gu,dp,yF,yG,yH,yI,gv,dq,yJ,yK,yL,oM,dr,yM,yN,yO int32
var oN,ds,yP,yQ,yR,gw,dt,a0,bk,du,gx,oO,gy,dv,yS,yT int32
var yU,oP,dw,yV,yW,yX,gz,dx,yY,yZ,y0,oQ,dy,y1,y2,y3 int32
var bl,gA,oR,gB,gC,dz,y4,y5,y6,oS,dA,y7,y8,y9,gD,dB int32
var za,zb,zc,zd,gE,dC,ze,zf,zg,oT,dD,zh,zi,zj,oU,dE int32
var zk,zl,zm,zn,gF,dF,zo,zp,zq,oV,dG,zr,zs,zt,dH,zu int32
var P,zv,zw,n,gG,dI,gH,oW,gI,gJ,oX,oY,oZ,o0,zx,zy int32
var o1,zz,aA,o2,aB,X,w,dJ,bQ,gK,o3,o4,o5,o6,o7,o8 int32
var o9,pa,pb,pc,pd,pe,pf,pg,ph,pi,pj,pk,ao,ap,zA,pl int32
var gL,pm,pn,zB,bm,po,zC,zD,pp,pq,dK,zE,pr,dL,ps,gM int32
var zF,bn,pt,zG,zH,o,aI,ad,dM,pu,a1,gN,pv,pw,zI,px int32
var py,pz,gO,zJ,zK,gP,pA,zL,pB,pC,pD,dN,gQ,pE,pF,zM int32
var dO,pG,pH,gR,zN,dP,zO,pI,pJ,pK,dQ,gS,pL,pM,zP,dR int32
var pN,pO,C,bR,pP,zQ,dS,zR,zS,zT,zU,gT,dT,zV,zW,zX int32
var pQ,dU,zY,zZ,z0,pR,dV,z1,z2,z3,z4,gU,pS,pT,pU,gV int32
var pV,gW,gX,z5,pW,z6,dW,z7,gY,pX,pY,pZ,p0,gZ,p1,g0 int32
var g1,z8,p2,z9,p3,p4,dX,p5,Aa,dY,Ab,Ac,Ad,q,p6,Ae int32
var Af,Ag,Ah,p7,Ai,Aj,dZ,Ak,Al,Am,An,Ao,p8 int32
var g2,g3,g4,g5,g6,g7 float64
var p9,g8,qa,aJ,qb,qc,g9,qd,qe,Ap,qf,qg,qh,qi,qj,qk int64
var ql,qm,qn,qo,qp,D,ha,a2,hb,aK,bo,qq,d0,qr,qs,d1 int64
var hc,hd,qt,qu,qv,qw,qx,qy,qz,qA,he,bS,bp,qB,hf,hg int64
var qC,d2,qD,qE,qF,d3,hh,hi,hj,d4,d5,hk,hl,hm,d6,Aq int64
var bT,hn,ho,qG,qH,qI,qJ,d7,d8,qK,hp,qL,qM,qN,hq,bq int64
var qO,d9,qP,qQ,qR,qS,bU,ea,qT,hr,qU,aL,qV,qW,hs,qX int64
var qY,Ar,qZ,q0,q1,q2,q3,q4,q5,q6,q7,q8,q9,E,ht,a3 int64
var hu,aM,br,ra,eb,rb,rc,ec,hv,hw,rd,re,rf,rg,rh,ri int64
var rj,rk,hx,bV,bs,rl,hy,hz,rm,ed,rn,ro,rp,ee,hA,hB int64
var hC,ef,eg,hD,hE,hF,eh,As,bW,hG,hH,rq,rr,rs,rt,ei int64
var ej,ru,hI,rv,rw,rx,hJ,bt,ry,ek,rz,rA,rB,rC,bX,el int64
var rD,hK,rE,aN,rF,rG,hL,rH,rI,At,rJ,rK,rL,rM,rN,rO int64
var rP,rQ,rR,rS,rT,F,hM,a4,hN,aO,bu,rU,em,rV,rW,en int64
var hO,hP,rX,rY,rZ,r0,r1,r2,r3,r4,hQ,bY,bv,r5,hR,hS int64
var r6,eo,r7,r8,r9,ep,hT,hU,hV,eq,er,hW,hX,hY,es,Au int64
var bZ,hZ,h0,sa,sb,sc,sd,et,eu,se,h1,sf,sg,sh,h2,bw int64
var si,ev,sj,sk,sl,sm,b0,ew,sn,h3,so,aP,sp,sq,h4,sr int64
var ss,Av,st,su,sv,sw,sx,sy,sz,sA,sB,sC,sD,G,h5,a5 int64
var h6,aQ,bx,sE,ex,sF,sG,ey,h7,h8,sH,sI,sJ,sK,sL,sM int64
var sN,sO,h9,b1,by,sP,ia,ib,sQ,ez,sR,sS,sT,eA,ic,id int64
var ie,eB,eC,ig,ih,ii,eD,Aw,b2,ij,ik,sU,sV,sW,sX,eE int64
var eF,sY,il,sZ,s0,s1,im,bz,s2,eG,s3,s4,s5,s6,b3,eH int64
var s7,in,s8,aR,s9,ta,io,tb,tc,Ax,td,te,tf,tg,th,ti int64
var tj,tk,tl,tm,tn,H,ip,a6,iq,aS,bA,to,eI,tp,tq,eJ int64
var ir,is,tr,ts,tt,tu,tv,tw,tx,ty,it,b4,bB,tz,iu,iv int64
var tA,eK,tB,tC,tD,eL,iw,ix,iy,eM,eN,iz,iA,iB,eO,Ay int64
var b5,iC,iD,tE,tF,tG,tH,eP,eQ,tI,iE,tJ,tK,tL,iF,bC int64
var tM,eR,tN,tO,tP,tQ,b6,eS,tR,iG,tS,aT,tT,tU,iH,tV int64
var tW,Az,tX,tY,tZ,t0,t1,t2,t3,t4,t5,t6,t7,I,iI,a7 int64
var iJ,aU,bD,t8,eT,t9,ua,eU,iK,iL,ub,uc,ud,ue,uf,ug int64
var uh,ui,iM,b7,bE,uj,iN,iO,uk,eV,ul,um,un,eW,iP,iQ int64
var iR,eX,eY,iS,iT,iU,eZ,AA,b8,iV,iW,uo,up,uq,ur,e0 int64
var e1,us,iX,ut,uu,uv,iY,bF,uw,e2,ux,uy,uz,uA,b9,e3 int64
_,_,_,_,_,_,_,_=uS,vf,wf,w4,xu,zy,Ai,An
iZ=0
uB=m.G0
bG=uB-16
m.G0=bG
uC=m.G0
b=uC-144
m.G0=b
*_i32(a,uint32(b)+12)=iZ
uD= *_i32(a,uint32(l1)+56)
switch uD-1{case 0,9:goto ag
case 1:goto ah
case 2:goto ai
case 3:goto aj
case 4,5:goto ak
case 6,7:goto al
case 8:goto am
case 10:goto an
case 11:goto ao
case 12:goto ap
case 13:goto aq
case 14:goto ar
case 15:goto as
case 16:goto at
case 17:goto au
case 18:goto av
case 19:goto aw
case 20:goto ax
case 21:goto ay
case 22:goto az
case 23:goto aA
case 24:goto aB
case 25:goto aC
case 26:goto aD
case 27:goto aE
default:}
D:dZ=0
aF:m.G0=b+144
if dZ!=0{goto aG
}
p8=iZ
aH:m.G0=bG+16
return p8
a:if p!=0{goto D
}
wK= *_i32(a,uint32(b)+12)
mH=Fn4327(m,wK+1)
a=m.M
wL=m.ExcPending
if wL!=0{goto A
}
*_i32(a,uint32(b)+4)=mH
if mH==0{goto D
}
*_i32(a,uint32(b)+8)=0
wM= *_i32(a,uint32(l1)+56)
switch wM-1{case 0,9:goto aI
case 1:goto aJ
case 2:goto aK
case 3:goto aL
case 4,5:goto aM
case 6,7:goto aN
case 8:goto aO
case 10:goto aP
case 11:goto aQ
case 12:goto aR
case 13:goto aS
case 14:goto aT
case 15:goto aU
case 16:goto aV
case 17:goto aW
case 18:goto aX
case 19:goto aY
case 20:goto aZ
case 21:goto a0
case 22:goto a1
case 23:goto a2
case 24:goto a3
case 25:goto a4
case 26:goto a5
case 27:goto a6
default:}
Ah= *_i32(a,uint32(b)+4)
p7=Ah
a7:Ai=Fn4330(m,p7)
a=m.M
Aj=m.ExcPending
if Aj!=0{goto A
}
goto D
ap:wD=11093
*_u16(a,uint32(b)+16)=uint16(wD)
fQ= *_i32(a,uint32(l1)+12)
mr=b+16|2
if fQ!=0{goto a8
}
wF=48
*_u8(a,uint32(mr))=uint8(wF)
cJ=1
a9:wG=45
*_u8(a,uint32(b+cJ+18))=uint8(wG)
fU= *_i32(a,uint32(l1)+16)
mw=cJ+3
mx=mw+(b+16)
if fU!=0{goto ba
}
if 124-cJ==0{goto bb
}
wI=48
*_u8(a,uint32(mx))=uint8(wI)
mC=1
bc:mD=mC
bd:mE=mD+mw
mF=0
*_u8(a,uint32(mE+(b+16)))=uint8(mF)
mG=b+12
wJ= *_i32(a,uint32(mG))
*_i32(a,uint32(mG))=wJ+mE
p=mF
goto a
aE:mq=b+12
wC= *_i32(a,uint32(mq))
*_i32(a,uint32(mq))=wC+3
p=0
goto a
aD:mp=b+12
wB= *_i32(a,uint32(mp))
*_i32(a,uint32(mp))=wB+11
p=0
goto a
an:g4= *_f64(a,uint32(l1)+16)
cy=b+16
wb=m.G0
L=wb-32
m.G0=L
if base.F64_eq(g4,float64(0))!=0{goto be
}
rD=base.I64_reinterpret_f64(g4)
if rD<0{goto bf
}
hK=rD
g=cy
fC=0
bg:rE=hK&4503599627370495
cz=base.I32_wrap_i64(int64(uint64(hK)>>52))&2047
if cz!=0{goto bh
}
aN=rE
bi:rF=1
rG=aN<<(uint(rF)%64)
hL=rG|rF
if cz!=0{goto bj
}
fD= -1074
bk:lr=fD-1
if cz!=0{goto bl
}
rH=base.I64_clz(hL&9007199254740991)
fE= -1065-base.I32_wrap_i64(rH)
rI=hL<<(uint(53-(rH^63))%64)
bm:fF=L+16
*_i32(a,uint32(fF)+12)=0
ls=fE-10
lt=3
lu=(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-61-ls),float64(0.30102999566398114))))+347)>>(uint(lt)%32)+1
lv=lu<<4
we=int32(*_i16(a,uint32(lv)+uint32(_consts[1])))
*_i32(a,uint32(fF)+8)=we
At= *_i64(a,uint32(lv)+uint32(_consts[2]))
*_i64(a,uint32(fF))=At
*_i32(a,uint32(L+12))=348-lu<<(uint(lt)%32)
wf=base.B2i32(aN==4503599627370496)
if aN==4503599627370496{goto bn
}
rJ=rG-1
bo:if aN==4503599627370496{goto bp
}
lw=lr
bq:rK=rJ<<(uint(base.I64_extend_i32_u(lw-ls))%64)
rL=rI<<10
wg= *_i32(a,uint32(L)+24)
rM= *_i64(a,uint32(L)+16)
if aN==0{goto br
}
rN=0
rO=aN
bs:rP=1
rQ=rN+rP
rR=rO<<(uint(rP)%64)
if 0<=rR{rN=rQ
rO=rR
goto bs
}
rS=rQ&4294967295
bt:rT=aN<<(uint(rS)%64)
F=32
hM=int64(uint64(rT)>>(uint(F)%64))
a4=int64(uint64(rM)>>(uint(F)%64))
hN=hM*a4
aO=4294967295
bu=rM&aO
rU=hM*bu
em=int64(uint64(rU)>>(uint(F)%64))
rV=rT&aO
rW=rV*a4
en=int64(uint64(rW)>>(uint(F)%64))
hO=rU&aO+int64(uint64(bu*rV)>>(uint(F)%64))+rW&aO
hP=2147483648
rX=int64(uint64(rK)>>(uint(F)%64))
rY=bu*rX
rZ=int64(uint64(rY)>>(uint(F)%64))
r0=rX*a4
r1=rK&aO
r2=a4*r1
r3=int64(uint64(r2)>>(uint(F)%64))
r4=rY&aO+int64(uint64(bu*r1)>>(uint(F)%64))+r2&aO
hQ=1
bY=base.I64_extend_i32_u(-54-(fE+wg))
bv=hQ<<(uint(bY)%64)
r5=bv-hQ
hR=int64(uint64(rL)>>(uint(F)%64))
hS=a4*hR
r6=bu*hR
eo=int64(uint64(r6)>>(uint(F)%64))
r7=4294966272
r8=rL&r7
r9=a4*r8
ep=int64(uint64(r9)>>(uint(F)%64))
hT=r9&r7
hU=r6&aO
hV=int64(uint64(bu*r8)>>(uint(F)%64))
eq=hS+eo+ep+int64(uint64(hT+(hU+hV)+hP)>>(uint(F)%64))-hQ
au=base.I32_wrap_i64(int64(uint64(eq)>>(uint(bY)%64)))
if uint32(au)<10{av=1
goto u
}
if uint32(au)<100{av=2
goto u
}
if uint32(au)<1000{av=3
goto u
}
if uint32(au)<10000{av=4
goto u
}
if uint32(au)<100000{av=5
goto u
}
if uint32(au)<1000000{av=6
goto u
}
if uint32(au)<10000000{av=7
goto u
}
if uint32(au)<100000000{av=8
goto u
}
if uint32(au)<1000000000{goto bu
}
lx=10
bv:av=lx
u:T=b+143
er=eq-(hN+em+en+int64(uint64(hO+hP)>>(uint(F)%64)))
hW=eq+(rZ+r0+r3+int64(uint64(r4+hP)>>(uint(F)%64))^ -1)
hX=eq&r5
t=au
cA=av
bL=g
fG=av<<3
bw:switch cA-1{case 0:ai=t
aj=0
goto o
case 1:goto bx
case 2:goto by
case 3:goto bz
case 4:goto bA
case 5:goto bB
case 6:goto bC
case 7:goto bD
case 8:goto bE
case 9:goto bF
default:}
h1=hW
sf=hX
lU=cA
lV=21366800-fG
cB=bL
bG:sg=sf*10
sh=int64(uint64(sg)>>(uint(bY)%64))
if g==cB{goto bH
}
bI:wl=base.I32_wrap_i64(sh)+48
*_u8(a,uint32(cB))=uint8(wl)
lW=cB+1
if lW!=T{cC=lW
goto F
}
h=T-g
i:aE= *_i32(a,uint32(L)+12)
aa=aE+h
if aE<0{goto G
}
if 21<aa{goto G
}
if aE==0{z=aa
goto c
}
cD=h+g
if uint32(cD+aE)<uint32(T){goto bJ
}
lZ=T-cD
if lZ==0{z=aa
goto c
}
base.MemoryFill(m,cD,int32(48),lZ)
z=aa
c:fP=z+fC
bK:m.G0=L+32
wx=0
*_u8(a,uint32(fP+(b+16)))=uint8(wx)
mn=b+12
wy= *_i32(a,uint32(mn))
*_i32(a,uint32(mn))=wy+fP
wz= *_i32(a,uint32(l1)+48)
mo=b+12
wA= *_i32(a,uint32(mo))
*_i32(a,uint32(mo))=wA+wz
p=0
goto a
am:lo=b+12
v7= *_i32(a,uint32(lo))
*_i32(a,uint32(lo))=v7+2
v8= *_i32(a,uint32(l1)+16)
lp=b+12
v9= *_i32(a,uint32(lp))
*_i32(a,uint32(lp))=v9+v8
lq=b+12
wa= *_i32(a,uint32(lq))
*_i32(a,uint32(lq))=wa+2
p=0
goto a
al:ll=b+12
v3= *_i32(a,uint32(ll))
*_i32(a,uint32(ll))=v3+4
v4= *_i32(a,uint32(l1)+16)
lm=b+12
v5= *_i32(a,uint32(lm))
*_i32(a,uint32(lm))=v5+v4
ln=b+12
v6= *_i32(a,uint32(ln))
*_i32(a,uint32(ln))=v6+1
p=0
goto a
ak:lc=b+12
vW= *_i32(a,uint32(lc))
*_i32(a,uint32(lc))=vW+1
fy= *_i32(a,uint32(l1)+16)
if fy==0{goto H
}
cw= *_i32(a,uint32(l1)+12)
cx=cw
bd=cw
bJ=cw
fz=fy-1
bL:ld=int32(*_u8(a,uint32(bd)))
if ld!=34{goto bM
}
if bd!=bJ{goto bN
}
bO:lh=b+12
v0= *_i32(a,uint32(lh))
*_i32(a,uint32(lh))=v0+1
bK=bd
I:fA=1
li=cx+fA
fB=bd+fA
if uint32(fB)<uint32(cw+fy){cx=li
bd=fB
bJ=bK
fz=fz-fA
goto bL
}
if fB!=bK{lj=b+12
v1= *_i32(a,uint32(lj))
*_i32(a,uint32(lj))=v1+(li-bK)
}
H:lk=b+12
v2= *_i32(a,uint32(lk))
*_i32(a,uint32(lk))=v2+1
p=0
goto a
ah:vT= *_i32(a,uint32(l1)+16)
la=b+12
vU= *_i32(a,uint32(la))
*_i32(a,uint32(la))=vU+vT
lb=b+12
vV= *_i32(a,uint32(lb))
*_i32(a,uint32(lb))=vV+1
p=0
goto a
ag:vR= *_i32(a,uint32(l1)+16)
k9=b+12
vS= *_i32(a,uint32(k9))
*_i32(a,uint32(k9))=vS+vR
p=0
goto a
ai:k7=b+12
vO= *_i32(a,uint32(k7))
*_i32(a,uint32(k7))=vO+1
vP= *_i32(a,uint32(l1)+16)
k8=b+12
vQ= *_i32(a,uint32(k8))
*_i32(a,uint32(k8))=vQ+vP
p=0
goto a
aj:k5=b+12
vL= *_i32(a,uint32(k5))
*_i32(a,uint32(k5))=vL+1
vM= *_i32(a,uint32(l1)+16)
k6=b+12
vN= *_i32(a,uint32(k6))
*_i32(a,uint32(k6))=vN+vM
p=0
goto a
aC:k4=b+12
vK= *_i32(a,uint32(k4))
*_i32(a,uint32(k4))=vK+1
p=0
goto a
aB:k3=b+12
vJ= *_i32(a,uint32(k3))
*_i32(a,uint32(k3))=vJ+1
p=0
goto a
aA:k2=b+12
vI= *_i32(a,uint32(k2))
*_i32(a,uint32(k2))=vI+1
p=0
goto a
az:k1=b+12
vH= *_i32(a,uint32(k1))
*_i32(a,uint32(k1))=vH+1
p=0
goto a
ay:k0=b+12
vG= *_i32(a,uint32(k0))
*_i32(a,uint32(k0))=vG+1
p=0
goto a
ax:kZ=b+12
vF= *_i32(a,uint32(kZ))
*_i32(a,uint32(kZ))=vF+1
p=0
goto a
aw:kY=b+12
vE= *_i32(a,uint32(kY))
*_i32(a,uint32(kY))=vE+1
p=0
goto a
av:kX=b+12
vD= *_i32(a,uint32(kX))
*_i32(a,uint32(kX))=vD+1
p=0
goto a
au:kW=b+12
vC= *_i32(a,uint32(kW))
*_i32(a,uint32(kW))=vC+1
p=0
goto a
at:kV=b+12
vB= *_i32(a,uint32(kV))
*_i32(a,uint32(kV))=vB+3
p=0
goto a
as:kU=b+12
vA= *_i32(a,uint32(kU))
*_i32(a,uint32(kU))=vA+4
p=0
goto a
ar:g3= *_f64(a,uint32(l1)+16)
cl=b+16
vb=m.G0
K=vb-32
m.G0=K
if base.F64_eq(g3,float64(0))!=0{goto bP
}
qT=base.I64_reinterpret_f64(g3)
if qT<0{goto bQ
}
hr=qT
e=cl
fk=0
bR:qU=hr&4503599627370495
cm=base.I32_wrap_i64(int64(uint64(hr)>>52))&2047
if cm!=0{goto bS
}
aL=qU
bT:qV=1
qW=aL<<(uint(qV)%64)
hs=qW|qV
if cm!=0{goto bU
}
fl= -1074
bV:jZ=fl-1
if cm!=0{goto bW
}
qX=base.I64_clz(hs&9007199254740991)
fm= -1065-base.I32_wrap_i64(qX)
qY=hs<<(uint(53-(qX^63))%64)
bX:fn=K+16
*_i32(a,uint32(fn)+12)=0
j0=fm-10
j1=3
j2=(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-61-j0),float64(0.30102999566398114))))+347)>>(uint(j1)%32)+1
j3=j2<<4
ve=int32(*_i16(a,uint32(j3)+uint32(_consts[1])))
*_i32(a,uint32(fn)+8)=ve
Ar= *_i64(a,uint32(j3)+uint32(_consts[2]))
*_i64(a,uint32(fn))=Ar
*_i32(a,uint32(K+12))=348-j2<<(uint(j1)%32)
vf=base.B2i32(aL==4503599627370496)
if aL==4503599627370496{goto bY
}
qZ=qW-1
bZ:if aL==4503599627370496{goto b0
}
j4=jZ
b1:q0=qZ<<(uint(base.I64_extend_i32_u(j4-j0))%64)
q1=qY<<10
vg= *_i32(a,uint32(K)+24)
q2= *_i64(a,uint32(K)+16)
if aL==0{goto b2
}
q3=0
q4=aL
b3:q5=1
q6=q3+q5
q7=q4<<(uint(q5)%64)
if 0<=q7{q3=q6
q4=q7
goto b3
}
q8=q6&4294967295
b4:q9=aL<<(uint(q8)%64)
E=32
ht=int64(uint64(q9)>>(uint(E)%64))
a3=int64(uint64(q2)>>(uint(E)%64))
hu=ht*a3
aM=4294967295
br=q2&aM
ra=ht*br
eb=int64(uint64(ra)>>(uint(E)%64))
rb=q9&aM
rc=rb*a3
ec=int64(uint64(rc)>>(uint(E)%64))
hv=ra&aM+int64(uint64(br*rb)>>(uint(E)%64))+rc&aM
hw=2147483648
rd=int64(uint64(q0)>>(uint(E)%64))
re=br*rd
rf=int64(uint64(re)>>(uint(E)%64))
rg=rd*a3
rh=q0&aM
ri=a3*rh
rj=int64(uint64(ri)>>(uint(E)%64))
rk=re&aM+int64(uint64(br*rh)>>(uint(E)%64))+ri&aM
hx=1
bV=base.I64_extend_i32_u(-54-(fm+vg))
bs=hx<<(uint(bV)%64)
rl=bs-hx
hy=int64(uint64(q1)>>(uint(E)%64))
hz=a3*hy
rm=br*hy
ed=int64(uint64(rm)>>(uint(E)%64))
rn=4294966272
ro=q1&rn
rp=a3*ro
ee=int64(uint64(rp)>>(uint(E)%64))
hA=rp&rn
hB=rm&aM
hC=int64(uint64(br*ro)>>(uint(E)%64))
ef=hz+ed+ee+int64(uint64(hA+(hB+hC)+hw)>>(uint(E)%64))-hx
as=base.I32_wrap_i64(int64(uint64(ef)>>(uint(bV)%64)))
if uint32(as)<10{at=1
goto v
}
if uint32(as)<100{at=2
goto v
}
if uint32(as)<1000{at=3
goto v
}
if uint32(as)<10000{at=4
goto v
}
if uint32(as)<100000{at=5
goto v
}
if uint32(as)<1000000{at=6
goto v
}
if uint32(as)<10000000{at=7
goto v
}
if uint32(as)<100000000{at=8
goto v
}
if uint32(as)<1000000000{goto b5
}
j5=10
b6:at=j5
v:S=b+143
eg=ef-(hu+eb+ec+int64(uint64(hv+hw)>>(uint(E)%64)))
hD=ef+(rf+rg+rj+int64(uint64(rk+hw)>>(uint(E)%64))^ -1)
hE=ef&rl
s=as
cn=at
bI=e
fo=at<<3
b7:switch cn-1{case 0:ag=s
ah=0
goto p
case 1:goto b8
case 2:goto b9
case 3:goto ca
case 4:goto cb
case 5:goto cc
case 6:goto cd
case 7:goto ce
case 8:goto cf
case 9:goto cg
default:}
hI=hD
rv=hE
ks=cn
kt=21366800-fo
co=bI
ch:rw=rv*10
rx=int64(uint64(rw)>>(uint(bV)%64))
if e==co{goto ci
}
cj:vl=base.I32_wrap_i64(rx)+48
*_u8(a,uint32(co))=uint8(vl)
ku=co+1
if ku!=S{cp=ku
goto J
}
f=S-e
j:aD= *_i32(a,uint32(K)+12)
Z=aD+f
if aD<0{goto K
}
if 21<Z{goto K
}
if aD==0{y=Z
goto d
}
cq=f+e
if uint32(cq+aD)<uint32(S){goto ck
}
kx=S-cq
if kx==0{y=Z
goto d
}
base.MemoryFill(m,cq,int32(48),kx)
y=Z
d:fx=y+fk
cl:m.G0=K+32
vx=0
*_u8(a,uint32(fx+(b+16)))=uint8(vx)
kS=b+12
vy= *_i32(a,uint32(kS))
*_i32(a,uint32(kS))=vy+fx
kT=b+12
vz= *_i32(a,uint32(kT))
*_i32(a,uint32(kT))=vz+1
p=0
goto a
aq:g2= *_f64(a,uint32(l1)+16)
ca=b+16
uO=m.G0
J=uO-32
m.G0=J
if base.F64_eq(g2,float64(0))!=0{goto cm
}
p9=base.I64_reinterpret_f64(g2)
if p9<0{goto cn
}
g8=p9
c=ca
e6=0
co:qa=g8&4503599627370495
cb=base.I32_wrap_i64(int64(uint64(g8)>>52))&2047
if cb!=0{goto cp
}
aJ=qa
cq:qb=1
qc=aJ<<(uint(qb)%64)
g9=qc|qb
if cb!=0{goto cr
}
e7= -1074
cs:i4=e7-1
if cb!=0{goto ct
}
qd=base.I64_clz(g9&9007199254740991)
e8= -1065-base.I32_wrap_i64(qd)
qe=g9<<(uint(53-(qd^63))%64)
cu:e9=J+16
*_i32(a,uint32(e9)+12)=0
i5=e8-10
i6=3
i7=(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-61-i5),float64(0.30102999566398114))))+347)>>(uint(i6)%32)+1
i8=i7<<4
uR=int32(*_i16(a,uint32(i8)+uint32(_consts[1])))
*_i32(a,uint32(e9)+8)=uR
Ap= *_i64(a,uint32(i8)+uint32(_consts[2]))
*_i64(a,uint32(e9))=Ap
*_i32(a,uint32(J+12))=348-i7<<(uint(i6)%32)
uS=base.B2i32(aJ==4503599627370496)
if aJ==4503599627370496{goto cv
}
qf=qc-1
cw:if aJ==4503599627370496{goto cx
}
i9=i4
cy:qg=qf<<(uint(base.I64_extend_i32_u(i9-i5))%64)
qh=qe<<10
uT= *_i32(a,uint32(J)+24)
qi= *_i64(a,uint32(J)+16)
if aJ==0{goto cz
}
qj=0
qk=aJ
cA:ql=1
qm=qj+ql
qn=qk<<(uint(ql)%64)
if 0<=qn{qj=qm
qk=qn
goto cA
}
qo=qm&4294967295
cB:qp=aJ<<(uint(qo)%64)
D=32
ha=int64(uint64(qp)>>(uint(D)%64))
a2=int64(uint64(qi)>>(uint(D)%64))
hb=ha*a2
aK=4294967295
bo=qi&aK
qq=ha*bo
d0=int64(uint64(qq)>>(uint(D)%64))
qr=qp&aK
qs=qr*a2
d1=int64(uint64(qs)>>(uint(D)%64))
hc=qq&aK+int64(uint64(bo*qr)>>(uint(D)%64))+qs&aK
hd=2147483648
qt=int64(uint64(qg)>>(uint(D)%64))
qu=bo*qt
qv=int64(uint64(qu)>>(uint(D)%64))
qw=qt*a2
qx=qg&aK
qy=a2*qx
qz=int64(uint64(qy)>>(uint(D)%64))
qA=qu&aK+int64(uint64(bo*qx)>>(uint(D)%64))+qy&aK
he=1
bS=base.I64_extend_i32_u(-54-(e8+uT))
bp=he<<(uint(bS)%64)
qB=bp-he
hf=int64(uint64(qh)>>(uint(D)%64))
hg=a2*hf
qC=bo*hf
d2=int64(uint64(qC)>>(uint(D)%64))
qD=4294966272
qE=qh&qD
qF=a2*qE
d3=int64(uint64(qF)>>(uint(D)%64))
hh=qF&qD
hi=qC&aK
hj=int64(uint64(bo*qE)>>(uint(D)%64))
d4=hg+d2+d3+int64(uint64(hh+(hi+hj)+hd)>>(uint(D)%64))-he
aq=base.I32_wrap_i64(int64(uint64(d4)>>(uint(bS)%64)))
if uint32(aq)<10{ar=1
goto w
}
if uint32(aq)<100{ar=2
goto w
}
if uint32(aq)<1000{ar=3
goto w
}
if uint32(aq)<10000{ar=4
goto w
}
if uint32(aq)<100000{ar=5
goto w
}
if uint32(aq)<1000000{ar=6
goto w
}
if uint32(aq)<10000000{ar=7
goto w
}
if uint32(aq)<100000000{ar=8
goto w
}
if uint32(aq)<1000000000{goto cC
}
ja=10
cD:ar=ja
w:R=b+143
d5=d4-(hb+d0+d1+int64(uint64(hc+hd)>>(uint(D)%64)))
hk=d4+(qv+qw+qz+int64(uint64(qA+hd)>>(uint(D)%64))^ -1)
hl=d4&qB
r=aq
cc=ar
bH=c
fa=ar<<3
cE:switch cc-1{case 0:ae=r
af=0
goto q
case 1:goto cF
case 2:goto cG
case 3:goto cH
case 4:goto cI
case 5:goto cJ
case 6:goto cK
case 7:goto cL
case 8:goto cM
case 9:goto cN
default:}
hp=hk
qL=hl
jx=cc
jy=21366800-fa
cd=bH
cO:qM=qL*10
qN=int64(uint64(qM)>>(uint(bS)%64))
if c==cd{goto cP
}
cQ:uY=base.I32_wrap_i64(qN)+48
*_u8(a,uint32(cd))=uint8(uY)
jz=cd+1
if jz!=R{ce=jz
goto L
}
d=R-c
k:aC= *_i32(a,uint32(J)+12)
Y=aC+d
if aC<0{goto M
}
if 21<Y{goto M
}
if aC==0{x=Y
goto e
}
cf=d+c
if uint32(cf+aC)<uint32(R){goto cR
}
jC=R-cf
if jC==0{x=Y
goto e
}
base.MemoryFill(m,cf,int32(48),jC)
x=Y
e:fj=x+e6
cS:m.G0=J+32
jX=0
*_u8(a,uint32(fj+(b+16)))=uint8(jX)
jY=b+12
va= *_i32(a,uint32(jY))
*_i32(a,uint32(jY))=va+fj
p=jX
goto a
ao:Q= *_i32(a,uint32(l1)+12)
if uint32(Q)<=127{goto cT
}
if uint32(Q)<=2047{goto cU
}
if uint32(Q)<=65535{goto cV
}
if 1114111<uint32(Q){a8=0
goto B
}
e4=63
e5=128
uJ=Q&e4|e5
*_u8(a,uint32(b)+19)=uint8(uJ)
uK=int32(uint32(Q)>>18)|240
*_u8(a,uint32(b)+16)=uint8(uK)
uL=int32(uint32(Q)>>6)&e4|e5
*_u8(a,uint32(b)+18)=uint8(uL)
uM=int32(uint32(Q)>>12)&e4|e5
*_u8(a,uint32(b)+17)=uint8(uM)
a8=4
B:i2=0
*_u8(a,uint32(a8|(b+16)))=uint8(i2)
i3=b+12
uN= *_i32(a,uint32(i3))
*_i32(a,uint32(i3))=uN+a8
p=i2
goto a
cT: *_u8(a,uint32(b)+16)=uint8(Q)
a8=1
goto B
cU:uE=Q&63|128
*_u8(a,uint32(b)+17)=uint8(uE)
uF=int32(uint32(Q)>>6)|192
*_u8(a,uint32(b)+16)=uint8(uF)
a8=2
goto B
cV:i0=63
i1=128
uG=Q&i0|i1
*_u8(a,uint32(b)+18)=uint8(uG)
uH=int32(uint32(Q)>>12)|224
*_u8(a,uint32(b)+16)=uint8(uH)
uI=int32(uint32(Q)>>6)&i0|i1
*_u8(a,uint32(b)+17)=uint8(uI)
a8=3
goto B
cm:uP=48
*_u8(a,uint32(ca))=uint8(uP)
fj=1
goto cS
cn:uQ=45
*_u8(a,uint32(ca))=uint8(uQ)
g8=base.I64_reinterpret_f64(g2)^int64(-9223372036854775807-1)
c=b+17
e6=1
goto co
cp:aJ=qa|4503599627370496
goto cq
cr:e7=cb-1075
goto cs
ct:e8=i4
qe=g9
goto cu
cv:qf=18014398509481983
goto cw
cx:i9=e7-2
goto cy
cz:qo=64
goto cB
cC:ja=9
goto cD
cW:uV= *_i32(a,uint32(J)+12)
*_i32(a,uint32(J)+12)=uV+jv
a9=fb-c
if uint64(d5)<=uint64(d6){d=a9
goto k
}
Aq= *_i64(a,uint32(ju)+uint32(_consts[3]))
bT=Aq<<(uint(bS)%64)
if uint64(hk-d6)<uint64(bT){d=a9
goto k
}
hn=2147483648
ho=32
qG=int64(uint64(hh+hj+hi+hn)>>(uint(ho)%64))
qH=hl+bT
qI=qH+hm
qJ=int64(uint64(hc+hn)>>(uint(ho)%64))
jw=a9+c-1
d7=0
d8=qG+(d2+d3)+hg
cX:qK=d7+qI
if base.B2i32(uint64(d8+(qJ+(d0+d1)+hb+d6^-1))<=uint64(d7+(qH+d1+d0+qJ+a2*(ha-hf)-d3-d2-qG+hm+1)))&base.B2i32(uint64(d5)<=uint64(qK))!=0{d=a9
goto k
}
uW=int32(*_u8(a,uint32(jw)))
uX=uW-1
*_u8(a,uint32(jw))=uint8(uX)
if uint64(d5)<=uint64(qK){d=a9
goto k
}
if uint64(bT)<=uint64(d8+(-2-(qI+(qv+qz+int64(uint64(qA+hn)>>(uint(ho)%64))+qw)))){d7=d7+bT
d8=d8-bT
goto cX
}
d=a9
goto k
q:if c==bH{goto cY
}
cZ:uU=ae+48
*_u8(a,uint32(bH))=uint8(uU)
jt=bH+1
if jt!=R{fb=jt
goto N
}
d=R-c
goto k
cF:jr=10
js=base.I32_div_u_s(r,jr)
ae=js
af=r-js*jr
goto q
cG:jp=100
jq=base.I32_div_u_s(r,jp)
ae=jq
af=r-jq*jp
goto q
cH:jn=1000
jo=base.I32_div_u_s(r,jn)
ae=jo
af=r-jo*jn
goto q
cI:jl=10000
jm=base.I32_div_u_s(r,jl)
ae=jm
af=r-jm*jl
goto q
cJ:jj=100000
jk=base.I32_div_u_s(r,jj)
ae=jk
af=r-jk*jj
goto q
cK:jh=1000000
ji=base.I32_div_u_s(r,jh)
ae=ji
af=r-ji*jh
goto q
cL:jf=10000000
jg=base.I32_div_u_s(r,jf)
ae=jg
af=r-jg*jf
goto q
cM:jd=100000000
je=base.I32_div_u_s(r,jd)
ae=je
af=r-je*jd
goto q
cN:jb=1000000000
jc=base.I32_div_u_s(r,jb)
ae=jc
af=r-jc*jb
goto q
N:ju=fa-8
jv=cc-1
hm=base.I64_extend_i32_u(af)<<(uint(bS)%64)
d6=hm+hl
if uint64(hk)<uint64(d6){r=af
cc=jv
bH=fb
fa=ju
goto cE
}
goto cW
cY:if ae==0{fb=c
goto N
}
goto cZ
c0:uZ= *_i32(a,uint32(J)+12)
*_i32(a,uint32(J)+12)=uZ+fc
if fc+1<= -9{goto c1
}
ba=ce-c
if uint64(hq-bq)<uint64(bp){d=ba
goto k
}
qO= *_i64(a,uint32(jA))
d9=qO*d5
if uint64(d9)<=uint64(bq){d=ba
goto k
}
qP=0
qQ=2147483648
qR=32
qS=bq+bp
jB=ba+c-1
bU=qS
ea=qP
c2:if base.B2i32(uint64(ea+(d9-bq))<=uint64(bU+(qP-qO*(d2+d3+int64(uint64(hh+hj+hi+qQ)>>(uint(qR)%64))+hg+(d0+d1+int64(uint64(hc+qQ)>>(uint(qR)%64))+hb^-1)))))&base.B2i32(uint64(d9)<=uint64(bU))!=0{d=ba
goto k
}
u0=int32(*_u8(a,uint32(jB)))
u1=u0-1
*_u8(a,uint32(jB))=uint8(u1)
if uint64(d9)<=uint64(bU){d=ba
goto k
}
if uint64(bp)<=uint64(ea+(hp*10-qS)){bU=bU+bp
ea=ea-bp
goto c2
}
d=ba
goto k
L:jA=jy+8
fc=jx-1
hq=hp*10
bq=qM&qB
if uint64(hq)<=uint64(bq){hp=hq
qL=bq
jx=fc
jy=jA
cd=ce
goto cO
}
goto c0
cP:if qN&255==0{ce=c
goto L
}
goto cQ
c1:d=ce-c
goto k
M:aV=Y-1
if uint32(aV)<=20{goto c3
}
jF=5
if uint32(Y+jF)<=uint32(jF){goto c4
}
jI=1
if d==jI{goto c5
}
jP=c+2
fh=d-1
if uint32(R)<=uint32(jP+fh){goto c6
}
if fh!=0{goto c7
}
c8:u7=46
*_u8(a,uint32(c)+1)=uint8(u7)
ci=d+c
u8=101
*_u8(a,uint32(ci+1))=uint8(u8)
if uint32(ci+6)<uint32(R){goto c9
}
jW=0
da:x=jW+d+2
goto e
cR:if aC==0{x=Y
goto e
}
base.MemoryFill(m,cf,int32(48),aC)
x=Y
goto e
c3:fd=Y+c
jD=fd+1
if uint32(R)<=uint32(jD-aC){goto db
}
jE=0-aC
if jE!=0{goto dc
}
dd:u2=46
*_u8(a,uint32(fd))=uint8(u2)
x=d+1
goto e
db:x=d
goto e
dc:base.MemoryCopy(m,jD,fd,jE)
goto dd
c4:jG=2-Y
jH=c+jG
if uint32(R)<=uint32(jH+d){goto de
}
fe=c+2
if uint32(R)<=uint32(fe){goto df
}
if d!=0{goto dg
}
dh:u3=48
*_u8(a,uint32(ca+e6))=uint8(u3)
u4=46
*_u8(a,uint32(c)+1)=uint8(u4)
if Y==0{goto O
}
ff=0-Y
if uint32(R)<=uint32(fe+ff){goto di
}
if ff==0{goto O
}
base.MemoryFill(m,fe,int32(48),ff)
O:x=d+jG
goto e
de:x=d
goto e
df:x=d
goto e
dg:base.MemoryCopy(m,jH,c,d)
goto dh
di:x=d
goto e
c5:if uint32(R)<=uint32(c+1){x=jI
goto e
}
u5=101
*_u8(a,uint32(c)+1)=uint8(u5)
if uint32(R)<=uint32(c+6){x=2
goto e
}
jJ=0
if aV<jJ{goto dj
}
jK=43
dk: *_u8(a,uint32(c)+2)=uint8(jK)
jL=aV>>31
cg=aV^jL-jL
fg=jJ
dl:jM=10
jN=base.I32_div_u_s(cg,jM)
u6=cg-jN*jM|48
*_u8(a,uint32(fg+J+18))=uint8(u6)
ch=fg-1
if 9<uint32(cg){cg=jN
fg=ch
goto dl
}
jO=0-ch
if jO!=0{goto dm
}
dn:x=3-ch
goto e
dj:jK=45
goto dk
dm:base.MemoryCopy(m,c+3,ch+J+19,jO)
goto dn
c6:x=d
goto e
c7:base.MemoryCopy(m,jP,c+1,fh)
goto c8
c9:jQ=0
if aV<jQ{goto do
}
jR=43
dp: *_u8(a,uint32(ci+2))=uint8(jR)
jS=aV>>31
cj=aV^jS-jS
fi=jQ
dq:jT=10
jU=base.I32_div_u_s(cj,jT)
u9=cj-jU*jT|48
*_u8(a,uint32(fi+J+18))=uint8(u9)
ck=fi-1
if 9<uint32(cj){cj=jU
fi=ck
goto dq
}
jV=0-ck
if jV!=0{goto dr
}
ds:jW=1-ck
goto da
do:jR=45
goto dp
dr:base.MemoryCopy(m,ci+3,ck+J+19,jV)
goto ds
bP:vc=48
*_u8(a,uint32(cl))=uint8(vc)
fx=1
goto cl
bQ:vd=45
*_u8(a,uint32(cl))=uint8(vd)
hr=base.I64_reinterpret_f64(g3)^int64(-9223372036854775807-1)
e=b+17
fk=1
goto bR
bS:aL=qU|4503599627370496
goto bT
bU:fl=cm-1075
goto bV
bW:fm=jZ
qY=hs
goto bX
bY:qZ=18014398509481983
goto bZ
b0:j4=fl-2
goto b1
b2:q8=64
goto b4
b5:j5=9
goto b6
dt:vi= *_i32(a,uint32(K)+12)
*_i32(a,uint32(K)+12)=vi+kq
bb=fp-e
if uint64(eg)<=uint64(eh){f=bb
goto j
}
As= *_i64(a,uint32(kp)+uint32(_consts[3]))
bW=As<<(uint(bV)%64)
if uint64(hD-eh)<uint64(bW){f=bb
goto j
}
hG=2147483648
hH=32
rq=int64(uint64(hA+hC+hB+hG)>>(uint(hH)%64))
rr=hE+bW
rs=rr+hF
rt=int64(uint64(hv+hG)>>(uint(hH)%64))
kr=bb+e-1
ei=0
ej=rq+(ed+ee)+hz
du:ru=ei+rs
if base.B2i32(uint64(ej+(rt+(eb+ec)+hu+eh^-1))<=uint64(ei+(rr+ec+eb+rt+a3*(ht-hy)-ee-ed-rq+hF+1)))&base.B2i32(uint64(eg)<=uint64(ru))!=0{f=bb
goto j
}
vj=int32(*_u8(a,uint32(kr)))
vk=vj-1
*_u8(a,uint32(kr))=uint8(vk)
if uint64(eg)<=uint64(ru){f=bb
goto j
}
if uint64(bW)<=uint64(ej+(-2-(rs+(rf+rj+int64(uint64(rk+hG)>>(uint(hH)%64))+rg)))){ei=ei+bW
ej=ej-bW
goto du
}
f=bb
goto j
p:if e==bI{goto dv
}
dw:vh=ag+48
*_u8(a,uint32(bI))=uint8(vh)
ko=bI+1
if ko!=S{fp=ko
goto P
}
f=S-e
goto j
b8:km=10
kn=base.I32_div_u_s(s,km)
ag=kn
ah=s-kn*km
goto p
b9:kk=100
kl=base.I32_div_u_s(s,kk)
ag=kl
ah=s-kl*kk
goto p
ca:ki=1000
kj=base.I32_div_u_s(s,ki)
ag=kj
ah=s-kj*ki
goto p
cb:kg=10000
kh=base.I32_div_u_s(s,kg)
ag=kh
ah=s-kh*kg
goto p
cc:ke=100000
kf=base.I32_div_u_s(s,ke)
ag=kf
ah=s-kf*ke
goto p
cd:kc=1000000
kd=base.I32_div_u_s(s,kc)
ag=kd
ah=s-kd*kc
goto p
ce:ka=10000000
kb=base.I32_div_u_s(s,ka)
ag=kb
ah=s-kb*ka
goto p
cf:j8=100000000
j9=base.I32_div_u_s(s,j8)
ag=j9
ah=s-j9*j8
goto p
cg:j6=1000000000
j7=base.I32_div_u_s(s,j6)
ag=j7
ah=s-j7*j6
goto p
P:kp=fo-8
kq=cn-1
hF=base.I64_extend_i32_u(ah)<<(uint(bV)%64)
eh=hF+hE
if uint64(hD)<uint64(eh){s=ah
cn=kq
bI=fp
fo=kp
goto b7
}
goto dt
dv:if ag==0{fp=e
goto P
}
goto dw
dx:vm= *_i32(a,uint32(K)+12)
*_i32(a,uint32(K)+12)=vm+fq
if fq+1<= -9{goto dy
}
bc=cp-e
if uint64(hJ-bt)<uint64(bs){f=bc
goto j
}
ry= *_i64(a,uint32(kv))
ek=ry*eg
if uint64(ek)<=uint64(bt){f=bc
goto j
}
rz=0
rA=2147483648
rB=32
rC=bt+bs
kw=bc+e-1
bX=rC
el=rz
dz:if base.B2i32(uint64(el+(ek-bt))<=uint64(bX+(rz-ry*(ed+ee+int64(uint64(hA+hC+hB+rA)>>(uint(rB)%64))+hz+(eb+ec+int64(uint64(hv+rA)>>(uint(rB)%64))+hu^-1)))))&base.B2i32(uint64(ek)<=uint64(bX))!=0{f=bc
goto j
}
vn=int32(*_u8(a,uint32(kw)))
vo=vn-1
*_u8(a,uint32(kw))=uint8(vo)
if uint64(ek)<=uint64(bX){f=bc
goto j
}
if uint64(bs)<=uint64(el+(hI*10-rC)){bX=bX+bs
el=el-bs
goto dz
}
f=bc
goto j
J:kv=kt+8
fq=ks-1
hJ=hI*10
bt=rw&rl
if uint64(hJ)<=uint64(bt){hI=hJ
rv=bt
ks=fq
kt=kv
co=cp
goto ch
}
goto dx
ci:if rx&255==0{cp=e
goto J
}
goto cj
dy:f=cp-e
goto j
K:aW=Z-1
if uint32(aW)<=20{goto dA
}
kA=5
if uint32(Z+kA)<=uint32(kA){goto dB
}
kD=1
if f==kD{goto dC
}
kK=e+2
fv=f-1
if uint32(S)<=uint32(kK+fv){goto dD
}
if fv!=0{goto dE
}
dF:vu=46
*_u8(a,uint32(e)+1)=uint8(vu)
ct=f+e
vv=101
*_u8(a,uint32(ct+1))=uint8(vv)
if uint32(ct+6)<uint32(S){goto dG
}
kR=0
dH:y=kR+f+2
goto d
ck:if aD==0{y=Z
goto d
}
base.MemoryFill(m,cq,int32(48),aD)
y=Z
goto d
dA:fr=Z+e
ky=fr+1
if uint32(S)<=uint32(ky-aD){goto dI
}
kz=0-aD
if kz!=0{goto dJ
}
dK:vp=46
*_u8(a,uint32(fr))=uint8(vp)
y=f+1
goto d
dI:y=f
goto d
dJ:base.MemoryCopy(m,ky,fr,kz)
goto dK
dB:kB=2-Z
kC=e+kB
if uint32(S)<=uint32(kC+f){goto dL
}
fs=e+2
if uint32(S)<=uint32(fs){goto dM
}
if f!=0{goto dN
}
dO:vq=48
*_u8(a,uint32(cl+fk))=uint8(vq)
vr=46
*_u8(a,uint32(e)+1)=uint8(vr)
if Z==0{goto Q
}
ft=0-Z
if uint32(S)<=uint32(fs+ft){goto dP
}
if ft==0{goto Q
}
base.MemoryFill(m,fs,int32(48),ft)
Q:y=f+kB
goto d
dL:y=f
goto d
dM:y=f
goto d
dN:base.MemoryCopy(m,kC,e,f)
goto dO
dP:y=f
goto d
dC:if uint32(S)<=uint32(e+1){y=kD
goto d
}
vs=101
*_u8(a,uint32(e)+1)=uint8(vs)
if uint32(S)<=uint32(e+6){y=2
goto d
}
kE=0
if aW<kE{goto dQ
}
kF=43
dR: *_u8(a,uint32(e)+2)=uint8(kF)
kG=aW>>31
cr=aW^kG-kG
fu=kE
dS:kH=10
kI=base.I32_div_u_s(cr,kH)
vt=cr-kI*kH|48
*_u8(a,uint32(fu+K+18))=uint8(vt)
cs=fu-1
if 9<uint32(cr){cr=kI
fu=cs
goto dS
}
kJ=0-cs
if kJ!=0{goto dT
}
dU:y=3-cs
goto d
dQ:kF=45
goto dR
dT:base.MemoryCopy(m,e+3,cs+K+19,kJ)
goto dU
dD:y=f
goto d
dE:base.MemoryCopy(m,kK,e+1,fv)
goto dF
dG:kL=0
if aW<kL{goto dV
}
kM=43
dW: *_u8(a,uint32(ct+2))=uint8(kM)
kN=aW>>31
cu=aW^kN-kN
fw=kL
dX:kO=10
kP=base.I32_div_u_s(cu,kO)
vw=cu-kP*kO|48
*_u8(a,uint32(fw+K+18))=uint8(vw)
cv=fw-1
if 9<uint32(cu){cu=kP
fw=cv
goto dX
}
kQ=0-cv
if kQ!=0{goto dY
}
dZ:kR=1-cv
goto dH
dV:kM=45
goto dW
dY:base.MemoryCopy(m,ct+3,cv+K+19,kQ)
goto dZ
bM:if ld!=92{bK=bJ
goto I
}
le=b+12
vX= *_i32(a,uint32(le))
*_i32(a,uint32(le))=vX+(cx-bJ+1)
if fz!=0{bK=bd
goto I
}
lf=b+12
vY= *_i32(a,uint32(lf))
*_i32(a,uint32(lf))=vY+1
goto H
bN:lg=b+12
vZ= *_i32(a,uint32(lg))
*_i32(a,uint32(lg))=vZ+(cx-bJ)
goto bO
be:wc=48
*_u8(a,uint32(cy))=uint8(wc)
fP=1
goto bK
bf:wd=45
*_u8(a,uint32(cy))=uint8(wd)
hK=base.I64_reinterpret_f64(g4)^int64(-9223372036854775807-1)
g=b+17
fC=1
goto bg
bh:aN=rE|4503599627370496
goto bi
bj:fD=cz-1075
goto bk
bl:fE=lr
rI=hL
goto bm
bn:rJ=18014398509481983
goto bo
bp:lw=fD-2
goto bq
br:rS=64
goto bt
bu:lx=9
goto bv
d0:wi= *_i32(a,uint32(L)+12)
*_i32(a,uint32(L)+12)=wi+lS
be=fH-g
if uint64(er)<=uint64(es){h=be
goto i
}
Au= *_i64(a,uint32(lR)+uint32(_consts[3]))
bZ=Au<<(uint(bY)%64)
if uint64(hW-es)<uint64(bZ){h=be
goto i
}
hZ=2147483648
h0=32
sa=int64(uint64(hT+hV+hU+hZ)>>(uint(h0)%64))
sb=hX+bZ
sc=sb+hY
sd=int64(uint64(hO+hZ)>>(uint(h0)%64))
lT=be+g-1
et=0
eu=sa+(eo+ep)+hS
d1:se=et+sc
if base.B2i32(uint64(eu+(sd+(em+en)+hN+es^-1))<=uint64(et+(sb+en+em+sd+a4*(hM-hR)-ep-eo-sa+hY+1)))&base.B2i32(uint64(er)<=uint64(se))!=0{h=be
goto i
}
wj=int32(*_u8(a,uint32(lT)))
wk=wj-1
*_u8(a,uint32(lT))=uint8(wk)
if uint64(er)<=uint64(se){h=be
goto i
}
if uint64(bZ)<=uint64(eu+(-2-(sc+(rZ+r3+int64(uint64(r4+hZ)>>(uint(h0)%64))+r0)))){et=et+bZ
eu=eu-bZ
goto d1
}
h=be
goto i
o:if g==bL{goto d2
}
d3:wh=ai+48
*_u8(a,uint32(bL))=uint8(wh)
lQ=bL+1
if lQ!=T{fH=lQ
goto R
}
h=T-g
goto i
bx:lO=10
lP=base.I32_div_u_s(t,lO)
ai=lP
aj=t-lP*lO
goto o
by:lM=100
lN=base.I32_div_u_s(t,lM)
ai=lN
aj=t-lN*lM
goto o
bz:lK=1000
lL=base.I32_div_u_s(t,lK)
ai=lL
aj=t-lL*lK
goto o
bA:lI=10000
lJ=base.I32_div_u_s(t,lI)
ai=lJ
aj=t-lJ*lI
goto o
bB:lG=100000
lH=base.I32_div_u_s(t,lG)
ai=lH
aj=t-lH*lG
goto o
bC:lE=1000000
lF=base.I32_div_u_s(t,lE)
ai=lF
aj=t-lF*lE
goto o
bD:lC=10000000
lD=base.I32_div_u_s(t,lC)
ai=lD
aj=t-lD*lC
goto o
bE:lA=100000000
lB=base.I32_div_u_s(t,lA)
ai=lB
aj=t-lB*lA
goto o
bF:ly=1000000000
lz=base.I32_div_u_s(t,ly)
ai=lz
aj=t-lz*ly
goto o
R:lR=fG-8
lS=cA-1
hY=base.I64_extend_i32_u(aj)<<(uint(bY)%64)
es=hY+hX
if uint64(hW)<uint64(es){t=aj
cA=lS
bL=fH
fG=lR
goto bw
}
goto d0
d2:if ai==0{fH=g
goto R
}
goto d3
d4:wm= *_i32(a,uint32(L)+12)
*_i32(a,uint32(L)+12)=wm+fI
if fI+1<= -9{goto d5
}
bf=cC-g
if uint64(h2-bw)<uint64(bv){h=bf
goto i
}
si= *_i64(a,uint32(lX))
ev=si*er
if uint64(ev)<=uint64(bw){h=bf
goto i
}
sj=0
sk=2147483648
sl=32
sm=bw+bv
lY=bf+g-1
b0=sm
ew=sj
d6:if base.B2i32(uint64(ew+(ev-bw))<=uint64(b0+(sj-si*(eo+ep+int64(uint64(hT+hV+hU+sk)>>(uint(sl)%64))+hS+(em+en+int64(uint64(hO+sk)>>(uint(sl)%64))+hN^-1)))))&base.B2i32(uint64(ev)<=uint64(b0))!=0{h=bf
goto i
}
wn=int32(*_u8(a,uint32(lY)))
wo=wn-1
*_u8(a,uint32(lY))=uint8(wo)
if uint64(ev)<=uint64(b0){h=bf
goto i
}
if uint64(bv)<=uint64(ew+(h1*10-sm)){b0=b0+bv
ew=ew-bv
goto d6
}
h=bf
goto i
F:lX=lV+8
fI=lU-1
h2=h1*10
bw=sg&r5
if uint64(h2)<=uint64(bw){h1=h2
sf=bw
lU=fI
lV=lX
cB=cC
goto bG
}
goto d4
bH:if sh&255==0{cC=g
goto F
}
goto bI
d5:h=cC-g
goto i
G:aX=aa-1
if uint32(aX)<=20{goto d7
}
l5=5
if uint32(aa+l5)<=uint32(l5){goto d8
}
l8=1
if h==l8{goto d9
}
mf=g+2
fN=h-1
if uint32(T)<=uint32(mf+fN){goto ea
}
if fN!=0{goto eb
}
ec:wu=46
*_u8(a,uint32(g)+1)=uint8(wu)
cG=h+g
wv=101
*_u8(a,uint32(cG+1))=uint8(wv)
if uint32(cG+6)<uint32(T){goto ed
}
mm=0
ee:z=mm+h+2
goto c
bJ:if aE==0{z=aa
goto c
}
base.MemoryFill(m,cD,int32(48),aE)
z=aa
goto c
d7:fJ=aa+g
l3=fJ+1
if uint32(T)<=uint32(l3-aE){goto ef
}
l4=0-aE
if l4!=0{goto eg
}
eh:wp=46
*_u8(a,uint32(fJ))=uint8(wp)
z=h+1
goto c
ef:z=h
goto c
eg:base.MemoryCopy(m,l3,fJ,l4)
goto eh
d8:l6=2-aa
l7=g+l6
if uint32(T)<=uint32(l7+h){goto ei
}
fK=g+2
if uint32(T)<=uint32(fK){goto ej
}
if h!=0{goto ek
}
el:wq=48
*_u8(a,uint32(cy+fC))=uint8(wq)
wr=46
*_u8(a,uint32(g)+1)=uint8(wr)
if aa==0{goto S
}
fL=0-aa
if uint32(T)<=uint32(fK+fL){goto em
}
if fL==0{goto S
}
base.MemoryFill(m,fK,int32(48),fL)
S:z=h+l6
goto c
ei:z=h
goto c
ej:z=h
goto c
ek:base.MemoryCopy(m,l7,g,h)
goto el
em:z=h
goto c
d9:if uint32(T)<=uint32(g+1){z=l8
goto c
}
ws=101
*_u8(a,uint32(g)+1)=uint8(ws)
if uint32(T)<=uint32(g+6){z=2
goto c
}
l9=0
if aX<l9{goto en
}
ma=43
eo: *_u8(a,uint32(g)+2)=uint8(ma)
mb=aX>>31
cE=aX^mb-mb
fM=l9
ep:mc=10
md=base.I32_div_u_s(cE,mc)
wt=cE-md*mc|48
*_u8(a,uint32(fM+L+18))=uint8(wt)
cF=fM-1
if 9<uint32(cE){cE=md
fM=cF
goto ep
}
me=0-cF
if me!=0{goto eq
}
er:z=3-cF
goto c
en:ma=45
goto eo
eq:base.MemoryCopy(m,g+3,cF+L+19,me)
goto er
ea:z=h
goto c
eb:base.MemoryCopy(m,mf,g+1,fN)
goto ec
ed:mg=0
if aX<mg{goto es
}
mh=43
et: *_u8(a,uint32(cG+2))=uint8(mh)
mi=aX>>31
cH=aX^mi-mi
fO=mg
eu:mj=10
mk=base.I32_div_u_s(cH,mj)
ww=cH-mk*mj|48
*_u8(a,uint32(fO+L+18))=uint8(ww)
cI=fO-1
if 9<uint32(cH){cH=mk
fO=cI
goto eu
}
ml=0-cI
if ml!=0{goto ev
}
ew:mm=1-cI
goto ee
es:mh=45
goto et
ev:base.MemoryCopy(m,cG+3,cI+L+19,ml)
goto ew
a8:ms=0
mt=fQ
ex:fR=ms+1
mu=int32(uint32(mt)>>4)
if mu!=0{ms=fR
mt=mu
goto ex
}
fS=fQ
fT=mr+fR-1
ey:wE=int32(*_u8(a,uint32(fS&15)+uint32(_consts[4])))
*_u8(a,uint32(fT))=uint8(wE)
mv=int32(uint32(fS)>>4)
if mv!=0{fS=mv
fT=fT-1
goto ey
}
cJ=fR
goto a9
ba:my=0
mz=fU
ez:fV=my+1
mA=int32(uint32(mz)>>4)
if mA!=0{my=fV
mz=mA
goto ez
}
fW=fU
fX=mx+fV-1
eA:wH=int32(*_u8(a,uint32(fW&15)+uint32(_consts[4])))
*_u8(a,uint32(fX))=uint8(wH)
mB=int32(uint32(fW)>>4)
if mB!=0{fW=mB
fX=fX-1
goto eA
}
mC=fV
goto bc
bb:mD=0
goto bd
A:return 0
b:p6= *_i32(a,uint32(b)+4)
if q!=0{p7=p6
goto a7
}
Ae= *_i32(a,uint32(b)+8)
Af=0
*_u8(a,uint32(p6+Ae))=uint8(Af)
Ag= *_i32(a,uint32(b)+4)
dZ=Ag
goto aF
aR:z4=11093
*_u16(a,uint32(b)+16)=uint16(z4)
gU= *_i32(a,uint32(l1)+12)
pS=b+16|2
if gU!=0{goto eB
}
z6=48
*_u8(a,uint32(pS))=uint8(z6)
dW=1
eC:z7=45
*_u8(a,uint32(b+dW+18))=uint8(z7)
gY= *_i32(a,uint32(l1)+16)
pX=dW+3
pY=pX+(b+16)
if gY!=0{goto eD
}
if 124-dW==0{goto eE
}
z9=48
*_u8(a,uint32(pY))=uint8(z9)
p3=1
eF:p4=p3
eG:dX=p4+pX
p5=b+16
Aa=0
*_u8(a,uint32(dX+p5))=uint8(Aa)
dY=b+4
if dX!=0{goto eH
}
eI:Ad= *_i32(a,uint32(dY)+4)
*_i32(a,uint32(dY)+4)=Ad+dX
q=0
goto b
a6:pR=3
dV=b+4
z1= *_i32(a,uint32(dV))
z2= *_i32(a,uint32(dV)+4)
base.MemoryCopy(m,z1+z2,int32(9312026),pR)
z3= *_i32(a,uint32(dV)+4)
*_i32(a,uint32(dV)+4)=z3+pR
q=0
goto b
a5:pQ=11
dU=b+4
zY= *_i32(a,uint32(dU))
zZ= *_i32(a,uint32(dU)+4)
base.MemoryCopy(m,zY+zZ,int32(9303062),pQ)
z0= *_i32(a,uint32(dU)+4)
*_i32(a,uint32(dU)+4)=z0+pQ
q=0
goto b
aP:g7= *_f64(a,uint32(l1)+16)
dH=b+16
zu=m.G0
P=zu-32
m.G0=P
if base.F64_eq(g7,float64(0))!=0{goto eJ
}
tR=base.I64_reinterpret_f64(g7)
if tR<0{goto eK
}
iG=tR
n=dH
gG=0
eL:tS=iG&4503599627370495
dI=base.I32_wrap_i64(int64(uint64(iG)>>52))&2047
if dI!=0{goto eM
}
aT=tS
eN:tT=1
tU=aT<<(uint(tT)%64)
iH=tU|tT
if dI!=0{goto eO
}
gH= -1074
eP:oW=gH-1
if dI!=0{goto eQ
}
tV=base.I64_clz(iH&9007199254740991)
gI= -1065-base.I32_wrap_i64(tV)
tW=iH<<(uint(53-(tV^63))%64)
eR:gJ=P+16
*_i32(a,uint32(gJ)+12)=0
oX=gI-10
oY=3
oZ=(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-61-oX),float64(0.30102999566398114))))+347)>>(uint(oY)%32)+1
o0=oZ<<4
zx=int32(*_i16(a,uint32(o0)+uint32(_consts[1])))
*_i32(a,uint32(gJ)+8)=zx
Az= *_i64(a,uint32(o0)+uint32(_consts[2]))
*_i64(a,uint32(gJ))=Az
*_i32(a,uint32(P+12))=348-oZ<<(uint(oY)%32)
zy=base.B2i32(aT==4503599627370496)
if aT==4503599627370496{goto eS
}
tX=tU-1
eT:if aT==4503599627370496{goto eU
}
o1=oW
eV:tY=tX<<(uint(base.I64_extend_i32_u(o1-oX))%64)
tZ=tW<<10
zz= *_i32(a,uint32(P)+24)
t0= *_i64(a,uint32(P)+16)
if aT==0{goto eW
}
t1=0
t2=aT
eX:t3=1
t4=t1+t3
t5=t2<<(uint(t3)%64)
if 0<=t5{t1=t4
t2=t5
goto eX
}
t6=t4&4294967295
eY:t7=aT<<(uint(t6)%64)
I=32
iI=int64(uint64(t7)>>(uint(I)%64))
a7=int64(uint64(t0)>>(uint(I)%64))
iJ=iI*a7
aU=4294967295
bD=t0&aU
t8=iI*bD
eT=int64(uint64(t8)>>(uint(I)%64))
t9=t7&aU
ua=t9*a7
eU=int64(uint64(ua)>>(uint(I)%64))
iK=t8&aU+int64(uint64(bD*t9)>>(uint(I)%64))+ua&aU
iL=2147483648
ub=int64(uint64(tY)>>(uint(I)%64))
uc=bD*ub
ud=int64(uint64(uc)>>(uint(I)%64))
ue=ub*a7
uf=tY&aU
ug=a7*uf
uh=int64(uint64(ug)>>(uint(I)%64))
ui=uc&aU+int64(uint64(bD*uf)>>(uint(I)%64))+ug&aU
iM=1
b7=base.I64_extend_i32_u(-54-(gI+zz))
bE=iM<<(uint(b7)%64)
uj=bE-iM
iN=int64(uint64(tZ)>>(uint(I)%64))
iO=a7*iN
uk=bD*iN
eV=int64(uint64(uk)>>(uint(I)%64))
ul=4294966272
um=tZ&ul
un=a7*um
eW=int64(uint64(un)>>(uint(I)%64))
iP=un&ul
iQ=uk&aU
iR=int64(uint64(bD*um)>>(uint(I)%64))
eX=iO+eV+eW+int64(uint64(iP+(iQ+iR)+iL)>>(uint(I)%64))-iM
aA=base.I32_wrap_i64(int64(uint64(eX)>>(uint(b7)%64)))
if uint32(aA)<10{aB=1
goto x
}
if uint32(aA)<100{aB=2
goto x
}
if uint32(aA)<1000{aB=3
goto x
}
if uint32(aA)<10000{aB=4
goto x
}
if uint32(aA)<100000{aB=5
goto x
}
if uint32(aA)<1000000{aB=6
goto x
}
if uint32(aA)<10000000{aB=7
goto x
}
if uint32(aA)<100000000{aB=8
goto x
}
if uint32(aA)<1000000000{goto eZ
}
o2=10
e0:aB=o2
x:X=b+143
eY=eX-(iJ+eT+eU+int64(uint64(iK+iL)>>(uint(I)%64)))
iS=eX+(ud+ue+uh+int64(uint64(ui+iL)>>(uint(I)%64))^ -1)
iT=eX&uj
w=aA
dJ=aB
bQ=n
gK=aB<<3
e1:switch dJ-1{case 0:ao=w
ap=0
goto r
case 1:goto e2
case 2:goto e3
case 3:goto e4
case 4:goto e5
case 5:goto e6
case 6:goto e7
case 7:goto e8
case 8:goto e9
case 9:goto fa
default:}
iX=iS
ut=iT
pp=dJ
pq=21366800-gK
dK=bQ
fb:uu=ut*10
uv=int64(uint64(uu)>>(uint(b7)%64))
if n==dK{goto fc
}
fd:zE=base.I32_wrap_i64(uv)+48
*_u8(a,uint32(dK))=uint8(zE)
pr=dK+1
if pr!=X{dL=pr
goto T
}
o=X-n
l:aI= *_i32(a,uint32(P)+12)
ad=aI+o
if aI<0{goto U
}
if 21<ad{goto U
}
if aI==0{C=ad
goto f
}
dM=o+n
if uint32(dM+aI)<uint32(X){goto fe
}
pu=X-dM
if pu==0{C=ad
goto f
}
base.MemoryFill(m,dM,int32(48),pu)
C=ad
f:bR=C+gG
ff:m.G0=P+32
pP=b+16
zQ=0
*_u8(a,uint32(bR+pP))=uint8(zQ)
dS=b+4
if bR!=0{goto fg
}
fh:zT= *_i32(a,uint32(dS)+4)
*_i32(a,uint32(dS)+4)=zT+bR
zU= *_i32(a,uint32(l1)+44)
gT= *_i32(a,uint32(l1)+48)
dT=b+4
if gT!=0{goto fi
}
fj:zX= *_i32(a,uint32(dT)+4)
*_i32(a,uint32(dT)+4)=zX+gT
q=0
goto b
aO:oU=2
dE=b+4
zk= *_i32(a,uint32(dE))
zl= *_i32(a,uint32(dE)+4)
base.MemoryCopy(m,zk+zl,int32(9511179),oU)
zm= *_i32(a,uint32(dE)+4)
*_i32(a,uint32(dE)+4)=zm+oU
zn= *_i32(a,uint32(l1)+12)
gF= *_i32(a,uint32(l1)+16)
dF=b+4
if gF!=0{goto fk
}
fl:zq= *_i32(a,uint32(dF)+4)
*_i32(a,uint32(dF)+4)=zq+gF
oV=2
dG=b+4
zr= *_i32(a,uint32(dG))
zs= *_i32(a,uint32(dG)+4)
base.MemoryCopy(m,zr+zs,int32(9440397),oV)
zt= *_i32(a,uint32(dG)+4)
*_i32(a,uint32(dG)+4)=zt+oV
q=0
goto b
aN:gD=4
dB=b+gD
za= *_i32(a,uint32(dB))
zb= *_i32(a,uint32(dB)+4)
base.MemoryCopy(m,za+zb,int32(9560538),gD)
zc= *_i32(a,uint32(dB)+4)
*_i32(a,uint32(dB)+4)=zc+gD
zd= *_i32(a,uint32(l1)+12)
gE= *_i32(a,uint32(l1)+16)
dC=b+4
if gE!=0{goto fm
}
fn:zg= *_i32(a,uint32(dC)+4)
*_i32(a,uint32(dC)+4)=zg+gE
oT=1
dD=b+4
zh= *_i32(a,uint32(dD))
zi= *_i32(a,uint32(dD)+4)
base.MemoryCopy(m,zh+zi,int32(9560404),oT)
zj= *_i32(a,uint32(dD)+4)
*_i32(a,uint32(dD)+4)=zj+oT
q=0
goto b
aM:oN=1
ds=b+4
yP= *_i32(a,uint32(ds))
yQ= *_i32(a,uint32(ds)+4)
base.MemoryCopy(m,yP+yQ,int32(9599225),oN)
yR= *_i32(a,uint32(ds)+4)
*_i32(a,uint32(ds)+4)=yR+oN
gw= *_i32(a,uint32(l1)+16)
if gw==0{goto E
}
dt= *_i32(a,uint32(l1)+12)
a0=dt
bk=dt
du=dt
gx=gw-1
fo:oO=int32(*_u8(a,uint32(bk)))
if oO!=34{goto fp
}
if a0!=bk{goto fq
}
fr:oQ=1
dy=b+4
y1= *_i32(a,uint32(dy))
y2= *_i32(a,uint32(dy)+4)
base.MemoryCopy(m,y1+y2,int32(9165863),oQ)
y3= *_i32(a,uint32(dy)+4)
*_i32(a,uint32(dy)+4)=y3+oQ
bl=bk
V:gA=1
oR=du+gA
gB=bk+gA
if uint32(gB)<uint32(dt+gw){a0=bl
bk=gB
du=oR
gx=gx-gA
goto fo
}
if bl==gB{goto E
}
gC=oR-bl
dz=b+4
if gC!=0{goto fs
}
ft:y6= *_i32(a,uint32(dz)+4)
*_i32(a,uint32(dz)+4)=y6+gC
E:oS=1
dA=b+4
y7= *_i32(a,uint32(dA))
y8= *_i32(a,uint32(dA)+4)
base.MemoryCopy(m,y7+y8,int32(9599225),oS)
y9= *_i32(a,uint32(dA)+4)
*_i32(a,uint32(dA)+4)=y9+oS
q=0
goto b
aJ:yI= *_i32(a,uint32(l1)+12)
gv= *_i32(a,uint32(l1)+16)
dq=b+4
if gv!=0{goto fu
}
fv:yL= *_i32(a,uint32(dq)+4)
*_i32(a,uint32(dq)+4)=yL+gv
oM=1
dr=b+4
yM= *_i32(a,uint32(dr))
yN= *_i32(a,uint32(dr)+4)
base.MemoryCopy(m,yM+yN,int32(9560759),oM)
yO= *_i32(a,uint32(dr)+4)
*_i32(a,uint32(dr)+4)=yO+oM
q=0
goto b
aI:yE= *_i32(a,uint32(l1)+12)
gu= *_i32(a,uint32(l1)+16)
dp=b+4
if gu!=0{goto fw
}
fx:yH= *_i32(a,uint32(dp)+4)
*_i32(a,uint32(dp)+4)=yH+gu
q=0
goto b
aK:oL=1
dn=b+4
yx= *_i32(a,uint32(dn))
yy= *_i32(a,uint32(dn)+4)
base.MemoryCopy(m,yx+yy,int32(9332731),oL)
yz= *_i32(a,uint32(dn)+4)
*_i32(a,uint32(dn)+4)=yz+oL
yA= *_i32(a,uint32(l1)+12)
gt= *_i32(a,uint32(l1)+16)
do=b+4
if gt!=0{goto fy
}
fz:yD= *_i32(a,uint32(do)+4)
*_i32(a,uint32(do)+4)=yD+gt
q=0
goto b
aL:oK=1
dl=b+4
yq= *_i32(a,uint32(dl))
yr= *_i32(a,uint32(dl)+4)
base.MemoryCopy(m,yq+yr,int32(9582957),oK)
ys= *_i32(a,uint32(dl)+4)
*_i32(a,uint32(dl)+4)=ys+oK
yt= *_i32(a,uint32(l1)+12)
gs= *_i32(a,uint32(l1)+16)
dm=b+4
if gs!=0{goto fA
}
fB:yw= *_i32(a,uint32(dm)+4)
*_i32(a,uint32(dm)+4)=yw+gs
q=0
goto b
a4:oJ=1
dk=b+4
yn= *_i32(a,uint32(dk))
yo= *_i32(a,uint32(dk)+4)
base.MemoryCopy(m,yn+yo,int32(8390771),oJ)
yp= *_i32(a,uint32(dk)+4)
*_i32(a,uint32(dk)+4)=yp+oJ
q=0
goto b
a3:oI=1
dj=b+4
yk= *_i32(a,uint32(dj))
yl= *_i32(a,uint32(dj)+4)
base.MemoryCopy(m,yk+yl,int32(8391101),oI)
ym= *_i32(a,uint32(dj)+4)
*_i32(a,uint32(dj)+4)=ym+oI
q=0
goto b
a2:oH=1
di=b+4
yh= *_i32(a,uint32(di))
yi= *_i32(a,uint32(di)+4)
base.MemoryCopy(m,yh+yi,int32(9560404),oH)
yj= *_i32(a,uint32(di)+4)
*_i32(a,uint32(di)+4)=yj+oH
q=0
goto b
a1:oG=1
dh=b+4
ye= *_i32(a,uint32(dh))
yf= *_i32(a,uint32(dh)+4)
base.MemoryCopy(m,ye+yf,int32(9560759),oG)
yg= *_i32(a,uint32(dh)+4)
*_i32(a,uint32(dh)+4)=yg+oG
q=0
goto b
a0:oF=1
dg=b+4
yb= *_i32(a,uint32(dg))
yc= *_i32(a,uint32(dg)+4)
base.MemoryCopy(m,yb+yc,int32(9165802),oF)
yd= *_i32(a,uint32(dg)+4)
*_i32(a,uint32(dg)+4)=yd+oF
q=0
goto b
aZ:oE=1
df=b+4
x8= *_i32(a,uint32(df))
x9= *_i32(a,uint32(df)+4)
base.MemoryCopy(m,x8+x9,int32(9165946),oE)
ya= *_i32(a,uint32(df)+4)
*_i32(a,uint32(df)+4)=ya+oE
q=0
goto b
aY:oD=1
de=b+4
x5= *_i32(a,uint32(de))
x6= *_i32(a,uint32(de)+4)
base.MemoryCopy(m,x5+x6,int32(9510910),oD)
x7= *_i32(a,uint32(de)+4)
*_i32(a,uint32(de)+4)=x7+oD
q=0
goto b
aX:oC=1
dd=b+4
x2= *_i32(a,uint32(dd))
x3= *_i32(a,uint32(dd)+4)
base.MemoryCopy(m,x2+x3,int32(9360477),oC)
x4= *_i32(a,uint32(dd)+4)
*_i32(a,uint32(dd)+4)=x4+oC
q=0
goto b
aW:oB=1
dc=b+4
xZ= *_i32(a,uint32(dc))
x0= *_i32(a,uint32(dc)+4)
base.MemoryCopy(m,xZ+x0,int32(9362624),oB)
x1= *_i32(a,uint32(dc)+4)
*_i32(a,uint32(dc)+4)=x1+oB
q=0
goto b
aV:oA=3
db=b+4
xW= *_i32(a,uint32(db))
xX= *_i32(a,uint32(db)+4)
base.MemoryCopy(m,xW+xX,int32(9357934),oA)
xY= *_i32(a,uint32(db)+4)
*_i32(a,uint32(db)+4)=xY+oA
q=0
goto b
aU:gr=4
da=b+gr
xT= *_i32(a,uint32(da))
xU= *_i32(a,uint32(da)+4)
base.MemoryCopy(m,xT+xU,int32(9510581),gr)
xV= *_i32(a,uint32(da)+4)
*_i32(a,uint32(da)+4)=xV+gr
q=0
goto b
aT:g6= *_f64(a,uint32(l1)+16)
cX=b+16
xq=m.G0
O=xq-32
m.G0=O
if base.F64_eq(g6,float64(0))!=0{goto fC
}
s7=base.I64_reinterpret_f64(g6)
if s7<0{goto fD
}
in=s7
k=cX
gd=0
fE:s8=in&4503599627370495
cY=base.I32_wrap_i64(int64(uint64(in)>>52))&2047
if cY!=0{goto fF
}
aR=s8
fG:s9=1
ta=aR<<(uint(s9)%64)
io=ta|s9
if cY!=0{goto fH
}
ge= -1074
fI:nF=ge-1
if cY!=0{goto fJ
}
tb=base.I64_clz(io&9007199254740991)
gf= -1065-base.I32_wrap_i64(tb)
tc=io<<(uint(53-(tb^63))%64)
fK:gg=O+16
*_i32(a,uint32(gg)+12)=0
nG=gf-10
nH=3
nI=(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-61-nG),float64(0.30102999566398114))))+347)>>(uint(nH)%32)+1
nJ=nI<<4
xt=int32(*_i16(a,uint32(nJ)+uint32(_consts[1])))
*_i32(a,uint32(gg)+8)=xt
Ax= *_i64(a,uint32(nJ)+uint32(_consts[2]))
*_i64(a,uint32(gg))=Ax
*_i32(a,uint32(O+12))=348-nI<<(uint(nH)%32)
xu=base.B2i32(aR==4503599627370496)
if aR==4503599627370496{goto fL
}
td=ta-1
fM:if aR==4503599627370496{goto fN
}
nK=nF
fO:te=td<<(uint(base.I64_extend_i32_u(nK-nG))%64)
tf=tc<<10
xv= *_i32(a,uint32(O)+24)
tg= *_i64(a,uint32(O)+16)
if aR==0{goto fP
}
th=0
ti=aR
fQ:tj=1
tk=th+tj
tl=ti<<(uint(tj)%64)
if 0<=tl{th=tk
ti=tl
goto fQ
}
tm=tk&4294967295
fR:tn=aR<<(uint(tm)%64)
H=32
ip=int64(uint64(tn)>>(uint(H)%64))
a6=int64(uint64(tg)>>(uint(H)%64))
iq=ip*a6
aS=4294967295
bA=tg&aS
to=ip*bA
eI=int64(uint64(to)>>(uint(H)%64))
tp=tn&aS
tq=tp*a6
eJ=int64(uint64(tq)>>(uint(H)%64))
ir=to&aS+int64(uint64(bA*tp)>>(uint(H)%64))+tq&aS
is=2147483648
tr=int64(uint64(te)>>(uint(H)%64))
ts=bA*tr
tt=int64(uint64(ts)>>(uint(H)%64))
tu=tr*a6
tv=te&aS
tw=a6*tv
tx=int64(uint64(tw)>>(uint(H)%64))
ty=ts&aS+int64(uint64(bA*tv)>>(uint(H)%64))+tw&aS
it=1
b4=base.I64_extend_i32_u(-54-(gf+xv))
bB=it<<(uint(b4)%64)
tz=bB-it
iu=int64(uint64(tf)>>(uint(H)%64))
iv=a6*iu
tA=bA*iu
eK=int64(uint64(tA)>>(uint(H)%64))
tB=4294966272
tC=tf&tB
tD=a6*tC
eL=int64(uint64(tD)>>(uint(H)%64))
iw=tD&tB
ix=tA&aS
iy=int64(uint64(bA*tC)>>(uint(H)%64))
eM=iv+eK+eL+int64(uint64(iw+(ix+iy)+is)>>(uint(H)%64))-it
ay=base.I32_wrap_i64(int64(uint64(eM)>>(uint(b4)%64)))
if uint32(ay)<10{az=1
goto y
}
if uint32(ay)<100{az=2
goto y
}
if uint32(ay)<1000{az=3
goto y
}
if uint32(ay)<10000{az=4
goto y
}
if uint32(ay)<100000{az=5
goto y
}
if uint32(ay)<1000000{az=6
goto y
}
if uint32(ay)<10000000{az=7
goto y
}
if uint32(ay)<100000000{az=8
goto y
}
if uint32(ay)<1000000000{goto fS
}
nL=10
fT:az=nL
y:W=b+143
eN=eM-(iq+eI+eJ+int64(uint64(ir+is)>>(uint(H)%64)))
iz=eM+(tt+tu+tx+int64(uint64(ty+is)>>(uint(H)%64))^ -1)
iA=eM&tz
v=ay
cZ=az
bO=k
gh=az<<3
fU:switch cZ-1{case 0:am=v
an=0
goto s
case 1:goto fV
case 2:goto fW
case 3:goto fX
case 4:goto fY
case 5:goto fZ
case 6:goto f0
case 7:goto f1
case 8:goto f2
case 9:goto f3
default:}
iE=iz
tJ=iA
n8=cZ
n9=21366800-gh
c0=bO
f4:tK=tJ*10
tL=int64(uint64(tK)>>(uint(b4)%64))
if k==c0{goto f5
}
f6:xA=base.I32_wrap_i64(tL)+48
*_u8(a,uint32(c0))=uint8(xA)
oa=c0+1
if oa!=W{c1=oa
goto W
}
l=W-k
m:aH= *_i32(a,uint32(O)+12)
ac=aH+l
if aH<0{goto X
}
if 21<ac{goto X
}
if aH==0{B=ac
goto g
}
c2=l+k
if uint32(c2+aH)<uint32(W){goto f7
}
od=W-c2
if od==0{B=ac
goto g
}
base.MemoryFill(m,c2,int32(48),od)
B=ac
g:bP=B+gd
f8:m.G0=O+32
oy=b+16
xM=0
*_u8(a,uint32(bP+oy))=uint8(xM)
c8=b+4
if bP!=0{goto f9
}
ga:xP= *_i32(a,uint32(c8)+4)
*_i32(a,uint32(c8)+4)=xP+bP
oz=1
c9=b+4
xQ= *_i32(a,uint32(c9))
xR= *_i32(a,uint32(c9)+4)
base.MemoryCopy(m,xQ+xR,int32(9582496),oz)
xS= *_i32(a,uint32(c9)+4)
*_i32(a,uint32(c9)+4)=xS+oz
q=0
goto b
aS:g5= *_f64(a,uint32(l1)+16)
cL=b+16
w0=m.G0
N=w0-32
m.G0=N
if base.F64_eq(g5,float64(0))!=0{goto gb
}
sn=base.I64_reinterpret_f64(g5)
if sn<0{goto gc
}
h3=sn
i=cL
f0=0
gd:so=h3&4503599627370495
cM=base.I32_wrap_i64(int64(uint64(h3)>>52))&2047
if cM!=0{goto ge
}
aP=so
gf:sp=1
sq=aP<<(uint(sp)%64)
h4=sq|sp
if cM!=0{goto gg
}
f1= -1074
gh:mL=f1-1
if cM!=0{goto gi
}
sr=base.I64_clz(h4&9007199254740991)
f2= -1065-base.I32_wrap_i64(sr)
ss=h4<<(uint(53-(sr^63))%64)
gj:f3=N+16
*_i32(a,uint32(f3)+12)=0
mM=f2-10
mN=3
mO=(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-61-mM),float64(0.30102999566398114))))+347)>>(uint(mN)%32)+1
mP=mO<<4
w3=int32(*_i16(a,uint32(mP)+uint32(_consts[1])))
*_i32(a,uint32(f3)+8)=w3
Av= *_i64(a,uint32(mP)+uint32(_consts[2]))
*_i64(a,uint32(f3))=Av
*_i32(a,uint32(N+12))=348-mO<<(uint(mN)%32)
w4=base.B2i32(aP==4503599627370496)
if aP==4503599627370496{goto gk
}
st=sq-1
gl:if aP==4503599627370496{goto gm
}
mQ=mL
gn:su=st<<(uint(base.I64_extend_i32_u(mQ-mM))%64)
sv=ss<<10
w5= *_i32(a,uint32(N)+24)
sw= *_i64(a,uint32(N)+16)
if aP==0{goto gp
}
sx=0
sy=aP
gq:sz=1
sA=sx+sz
sB=sy<<(uint(sz)%64)
if 0<=sB{sx=sA
sy=sB
goto gq
}
sC=sA&4294967295
gr:sD=aP<<(uint(sC)%64)
G=32
h5=int64(uint64(sD)>>(uint(G)%64))
a5=int64(uint64(sw)>>(uint(G)%64))
h6=h5*a5
aQ=4294967295
bx=sw&aQ
sE=h5*bx
ex=int64(uint64(sE)>>(uint(G)%64))
sF=sD&aQ
sG=sF*a5
ey=int64(uint64(sG)>>(uint(G)%64))
h7=sE&aQ+int64(uint64(bx*sF)>>(uint(G)%64))+sG&aQ
h8=2147483648
sH=int64(uint64(su)>>(uint(G)%64))
sI=bx*sH
sJ=int64(uint64(sI)>>(uint(G)%64))
sK=sH*a5
sL=su&aQ
sM=a5*sL
sN=int64(uint64(sM)>>(uint(G)%64))
sO=sI&aQ+int64(uint64(bx*sL)>>(uint(G)%64))+sM&aQ
h9=1
b1=base.I64_extend_i32_u(-54-(f2+w5))
by=h9<<(uint(b1)%64)
sP=by-h9
ia=int64(uint64(sv)>>(uint(G)%64))
ib=a5*ia
sQ=bx*ia
ez=int64(uint64(sQ)>>(uint(G)%64))
sR=4294966272
sS=sv&sR
sT=a5*sS
eA=int64(uint64(sT)>>(uint(G)%64))
ic=sT&sR
id=sQ&aQ
ie=int64(uint64(bx*sS)>>(uint(G)%64))
eB=ib+ez+eA+int64(uint64(ic+(id+ie)+h8)>>(uint(G)%64))-h9
aw=base.I32_wrap_i64(int64(uint64(eB)>>(uint(b1)%64)))
if uint32(aw)<10{ax=1
goto z
}
if uint32(aw)<100{ax=2
goto z
}
if uint32(aw)<1000{ax=3
goto z
}
if uint32(aw)<10000{ax=4
goto z
}
if uint32(aw)<100000{ax=5
goto z
}
if uint32(aw)<1000000{ax=6
goto z
}
if uint32(aw)<10000000{ax=7
goto z
}
if uint32(aw)<100000000{ax=8
goto z
}
if uint32(aw)<1000000000{goto gs
}
mR=10
gt:ax=mR
z:V=b+143
eC=eB-(h6+ex+ey+int64(uint64(h7+h8)>>(uint(G)%64)))
ig=eB+(sJ+sK+sN+int64(uint64(sO+h8)>>(uint(G)%64))^ -1)
ih=eB&sP
u=aw
cN=ax
bM=i
f4=ax<<3
gu:switch cN-1{case 0:ak=u
al=0
goto t
case 1:goto gv
case 2:goto gw
case 3:goto gx
case 4:goto gy
case 5:goto gz
case 6:goto gA
case 7:goto gB
case 8:goto gC
case 9:goto gD
default:}
il=ig
sZ=ih
ne=cN
nf=21366800-f4
cO=bM
gE:s0=sZ*10
s1=int64(uint64(s0)>>(uint(b1)%64))
if i==cO{goto gF
}
gG:xa=base.I32_wrap_i64(s1)+48
*_u8(a,uint32(cO))=uint8(xa)
ng=cO+1
if ng!=V{cP=ng
goto Y
}
j=V-i
n:aG= *_i32(a,uint32(N)+12)
ab=aG+j
if aG<0{goto Z
}
if 21<ab{goto Z
}
if aG==0{A=ab
goto h
}
cQ=j+i
if uint32(cQ+aG)<uint32(V){goto gH
}
nj=V-cQ
if nj==0{A=ab
goto h
}
base.MemoryFill(m,cQ,int32(48),nj)
A=ab
h:bN=A+f0
gI:m.G0=N+32
nE=b+16
xm=0
*_u8(a,uint32(bN+nE))=uint8(xm)
cW=b+4
if bN!=0{goto gJ
}
gK:xp= *_i32(a,uint32(cW)+4)
*_i32(a,uint32(cW)+4)=xp+bN
q=0
goto b
aQ:U= *_i32(a,uint32(l1)+12)
if uint32(U)<=127{goto gL
}
if uint32(U)<=2047{goto gM
}
if uint32(U)<=65535{goto gN
}
if 1114111<uint32(U){aF=0
goto C
}
fY=63
fZ=128
wS=U&fY|fZ
*_u8(a,uint32(b)+19)=uint8(wS)
wT=int32(uint32(U)>>18)|240
*_u8(a,uint32(b)+16)=uint8(wT)
wU=int32(uint32(U)>>6)&fY|fZ
*_u8(a,uint32(b)+18)=uint8(wU)
wV=int32(uint32(U)>>12)&fY|fZ
*_u8(a,uint32(b)+17)=uint8(wV)
aF=4
C:mK=b+16
wW=0
*_u8(a,uint32(aF|mK))=uint8(wW)
cK=b+4
if aF!=0{goto gO
}
gP:wZ= *_i32(a,uint32(cK)+4)
*_i32(a,uint32(cK)+4)=wZ+aF
q=0
goto b
gL: *_u8(a,uint32(b)+16)=uint8(U)
aF=1
goto C
gM:wN=U&63|128
*_u8(a,uint32(b)+17)=uint8(wN)
wO=int32(uint32(U)>>6)|192
*_u8(a,uint32(b)+16)=uint8(wO)
aF=2
goto C
gN:mI=63
mJ=128
wP=U&mI|mJ
*_u8(a,uint32(b)+18)=uint8(wP)
wQ=int32(uint32(U)>>12)|224
*_u8(a,uint32(b)+16)=uint8(wQ)
wR=int32(uint32(U)>>6)&mI|mJ
*_u8(a,uint32(b)+17)=uint8(wR)
aF=3
goto C
gO:wX= *_i32(a,uint32(cK))
wY= *_i32(a,uint32(cK)+4)
base.MemoryCopy(m,wX+wY,mK,aF)
goto gP
gb:w1=48
*_u8(a,uint32(cL))=uint8(w1)
bN=1
goto gI
gc:w2=45
*_u8(a,uint32(cL))=uint8(w2)
h3=base.I64_reinterpret_f64(g5)^int64(-9223372036854775807-1)
i=b+17
f0=1
goto gd
ge:aP=so|4503599627370496
goto gf
gg:f1=cM-1075
goto gh
gi:f2=mL
ss=h4
goto gj
gk:st=18014398509481983
goto gl
gm:mQ=f1-2
goto gn
gp:sC=64
goto gr
gs:mR=9
goto gt
gQ:w7= *_i32(a,uint32(N)+12)
*_i32(a,uint32(N)+12)=w7+nc
bg=f5-i
if uint64(eC)<=uint64(eD){j=bg
goto n
}
Aw= *_i64(a,uint32(nb)+uint32(_consts[3]))
b2=Aw<<(uint(b1)%64)
if uint64(ig-eD)<uint64(b2){j=bg
goto n
}
ij=2147483648
ik=32
sU=int64(uint64(ic+ie+id+ij)>>(uint(ik)%64))
sV=ih+b2
sW=sV+ii
sX=int64(uint64(h7+ij)>>(uint(ik)%64))
nd=bg+i-1
eE=0
eF=sU+(ez+eA)+ib
gR:sY=eE+sW
if base.B2i32(uint64(eF+(sX+(ex+ey)+h6+eD^-1))<=uint64(eE+(sV+ey+ex+sX+a5*(h5-ia)-eA-ez-sU+ii+1)))&base.B2i32(uint64(eC)<=uint64(sY))!=0{j=bg
goto n
}
w8=int32(*_u8(a,uint32(nd)))
w9=w8-1
*_u8(a,uint32(nd))=uint8(w9)
if uint64(eC)<=uint64(sY){j=bg
goto n
}
if uint64(b2)<=uint64(eF+(-2-(sW+(sJ+sN+int64(uint64(sO+ij)>>(uint(ik)%64))+sK)))){eE=eE+b2
eF=eF-b2
goto gR
}
j=bg
goto n
t:if i==bM{goto gS
}
gT:w6=ak+48
*_u8(a,uint32(bM))=uint8(w6)
na=bM+1
if na!=V{f5=na
goto aa
}
j=V-i
goto n
gv:m8=10
m9=base.I32_div_u_s(u,m8)
ak=m9
al=u-m9*m8
goto t
gw:m6=100
m7=base.I32_div_u_s(u,m6)
ak=m7
al=u-m7*m6
goto t
gx:m4=1000
m5=base.I32_div_u_s(u,m4)
ak=m5
al=u-m5*m4
goto t
gy:m2=10000
m3=base.I32_div_u_s(u,m2)
ak=m3
al=u-m3*m2
goto t
gz:m0=100000
m1=base.I32_div_u_s(u,m0)
ak=m1
al=u-m1*m0
goto t
gA:mY=1000000
mZ=base.I32_div_u_s(u,mY)
ak=mZ
al=u-mZ*mY
goto t
gB:mW=10000000
mX=base.I32_div_u_s(u,mW)
ak=mX
al=u-mX*mW
goto t
gC:mU=100000000
mV=base.I32_div_u_s(u,mU)
ak=mV
al=u-mV*mU
goto t
gD:mS=1000000000
mT=base.I32_div_u_s(u,mS)
ak=mT
al=u-mT*mS
goto t
aa:nb=f4-8
nc=cN-1
ii=base.I64_extend_i32_u(al)<<(uint(b1)%64)
eD=ii+ih
if uint64(ig)<uint64(eD){u=al
cN=nc
bM=f5
f4=nb
goto gu
}
goto gQ
gS:if ak==0{f5=i
goto aa
}
goto gT
gU:xb= *_i32(a,uint32(N)+12)
*_i32(a,uint32(N)+12)=xb+f6
if f6+1<= -9{goto gV
}
bh=cP-i
if uint64(im-bz)<uint64(by){j=bh
goto n
}
s2= *_i64(a,uint32(nh))
eG=s2*eC
if uint64(eG)<=uint64(bz){j=bh
goto n
}
s3=0
s4=2147483648
s5=32
s6=bz+by
ni=bh+i-1
b3=s6
eH=s3
gW:if base.B2i32(uint64(eH+(eG-bz))<=uint64(b3+(s3-s2*(ez+eA+int64(uint64(ic+ie+id+s4)>>(uint(s5)%64))+ib+(ex+ey+int64(uint64(h7+s4)>>(uint(s5)%64))+h6^-1)))))&base.B2i32(uint64(eG)<=uint64(b3))!=0{j=bh
goto n
}
xc=int32(*_u8(a,uint32(ni)))
xd=xc-1
*_u8(a,uint32(ni))=uint8(xd)
if uint64(eG)<=uint64(b3){j=bh
goto n
}
if uint64(by)<=uint64(eH+(il*10-s6)){b3=b3+by
eH=eH-by
goto gW
}
j=bh
goto n
Y:nh=nf+8
f6=ne-1
im=il*10
bz=s0&sP
if uint64(im)<=uint64(bz){il=im
sZ=bz
ne=f6
nf=nh
cO=cP
goto gE
}
goto gU
gF:if s1&255==0{cP=i
goto Y
}
goto gG
gV:j=cP-i
goto n
Z:aY=ab-1
if uint32(aY)<=20{goto gX
}
nm=5
if uint32(ab+nm)<=uint32(nm){goto gY
}
np=1
if j==np{goto gZ
}
nw=i+2
gb=j-1
if uint32(V)<=uint32(nw+gb){goto g0
}
if gb!=0{goto g1
}
g2:xj=46
*_u8(a,uint32(i)+1)=uint8(xj)
cT=j+i
xk=101
*_u8(a,uint32(cT+1))=uint8(xk)
if uint32(cT+6)<uint32(V){goto g3
}
nD=0
g4:A=nD+j+2
goto h
gH:if aG==0{A=ab
goto h
}
base.MemoryFill(m,cQ,int32(48),aG)
A=ab
goto h
gX:f7=ab+i
nk=f7+1
if uint32(V)<=uint32(nk-aG){goto g5
}
nl=0-aG
if nl!=0{goto g6
}
g7:xe=46
*_u8(a,uint32(f7))=uint8(xe)
A=j+1
goto h
g5:A=j
goto h
g6:base.MemoryCopy(m,nk,f7,nl)
goto g7
gY:nn=2-ab
no=i+nn
if uint32(V)<=uint32(no+j){goto g8
}
f8=i+2
if uint32(V)<=uint32(f8){goto g9
}
if j!=0{goto ha
}
hb:xf=48
*_u8(a,uint32(cL+f0))=uint8(xf)
xg=46
*_u8(a,uint32(i)+1)=uint8(xg)
if ab==0{goto ab
}
f9=0-ab
if uint32(V)<=uint32(f8+f9){goto hc
}
if f9==0{goto ab
}
base.MemoryFill(m,f8,int32(48),f9)
ab:A=j+nn
goto h
g8:A=j
goto h
g9:A=j
goto h
ha:base.MemoryCopy(m,no,i,j)
goto hb
hc:A=j
goto h
gZ:if uint32(V)<=uint32(i+1){A=np
goto h
}
xh=101
*_u8(a,uint32(i)+1)=uint8(xh)
if uint32(V)<=uint32(i+6){A=2
goto h
}
nq=0
if aY<nq{goto hd
}
nr=43
he: *_u8(a,uint32(i)+2)=uint8(nr)
ns=aY>>31
cR=aY^ns-ns
ga=nq
hf:nt=10
nu=base.I32_div_u_s(cR,nt)
xi=cR-nu*nt|48
*_u8(a,uint32(ga+N+18))=uint8(xi)
cS=ga-1
if 9<uint32(cR){cR=nu
ga=cS
goto hf
}
nv=0-cS
if nv!=0{goto hg
}
hh:A=3-cS
goto h
hd:nr=45
goto he
hg:base.MemoryCopy(m,i+3,cS+N+19,nv)
goto hh
g0:A=j
goto h
g1:base.MemoryCopy(m,nw,i+1,gb)
goto g2
g3:nx=0
if aY<nx{goto hi
}
ny=43
hj: *_u8(a,uint32(cT+2))=uint8(ny)
nz=aY>>31
cU=aY^nz-nz
gc=nx
hk:nA=10
nB=base.I32_div_u_s(cU,nA)
xl=cU-nB*nA|48
*_u8(a,uint32(gc+N+18))=uint8(xl)
cV=gc-1
if 9<uint32(cU){cU=nB
gc=cV
goto hk
}
nC=0-cV
if nC!=0{goto hl
}
hm:nD=1-cV
goto g4
hi:ny=45
goto hj
hl:base.MemoryCopy(m,cT+3,cV+N+19,nC)
goto hm
gJ:xn= *_i32(a,uint32(cW))
xo= *_i32(a,uint32(cW)+4)
base.MemoryCopy(m,xn+xo,nE,bN)
goto gK
fC:xr=48
*_u8(a,uint32(cX))=uint8(xr)
bP=1
goto f8
fD:xs=45
*_u8(a,uint32(cX))=uint8(xs)
in=base.I64_reinterpret_f64(g6)^int64(-9223372036854775807-1)
k=b+17
gd=1
goto fE
fF:aR=s8|4503599627370496
goto fG
fH:ge=cY-1075
goto fI
fJ:gf=nF
tc=io
goto fK
fL:td=18014398509481983
goto fM
fN:nK=ge-2
goto fO
fP:tm=64
goto fR
fS:nL=9
goto fT
hn:xx= *_i32(a,uint32(O)+12)
*_i32(a,uint32(O)+12)=xx+n6
bi=gi-k
if uint64(eN)<=uint64(eO){l=bi
goto m
}
Ay= *_i64(a,uint32(n5)+uint32(_consts[3]))
b5=Ay<<(uint(b4)%64)
if uint64(iz-eO)<uint64(b5){l=bi
goto m
}
iC=2147483648
iD=32
tE=int64(uint64(iw+iy+ix+iC)>>(uint(iD)%64))
tF=iA+b5
tG=tF+iB
tH=int64(uint64(ir+iC)>>(uint(iD)%64))
n7=bi+k-1
eP=0
eQ=tE+(eK+eL)+iv
ho:tI=eP+tG
if base.B2i32(uint64(eQ+(tH+(eI+eJ)+iq+eO^-1))<=uint64(eP+(tF+eJ+eI+tH+a6*(ip-iu)-eL-eK-tE+iB+1)))&base.B2i32(uint64(eN)<=uint64(tI))!=0{l=bi
goto m
}
xy=int32(*_u8(a,uint32(n7)))
xz=xy-1
*_u8(a,uint32(n7))=uint8(xz)
if uint64(eN)<=uint64(tI){l=bi
goto m
}
if uint64(b5)<=uint64(eQ+(-2-(tG+(tt+tx+int64(uint64(ty+iC)>>(uint(iD)%64))+tu)))){eP=eP+b5
eQ=eQ-b5
goto ho
}
l=bi
goto m
s:if k==bO{goto hp
}
hq:xw=am+48
*_u8(a,uint32(bO))=uint8(xw)
n4=bO+1
if n4!=W{gi=n4
goto ac
}
l=W-k
goto m
fV:n2=10
n3=base.I32_div_u_s(v,n2)
am=n3
an=v-n3*n2
goto s
fW:n0=100
n1=base.I32_div_u_s(v,n0)
am=n1
an=v-n1*n0
goto s
fX:nY=1000
nZ=base.I32_div_u_s(v,nY)
am=nZ
an=v-nZ*nY
goto s
fY:nW=10000
nX=base.I32_div_u_s(v,nW)
am=nX
an=v-nX*nW
goto s
fZ:nU=100000
nV=base.I32_div_u_s(v,nU)
am=nV
an=v-nV*nU
goto s
f0:nS=1000000
nT=base.I32_div_u_s(v,nS)
am=nT
an=v-nT*nS
goto s
f1:nQ=10000000
nR=base.I32_div_u_s(v,nQ)
am=nR
an=v-nR*nQ
goto s
f2:nO=100000000
nP=base.I32_div_u_s(v,nO)
am=nP
an=v-nP*nO
goto s
f3:nM=1000000000
nN=base.I32_div_u_s(v,nM)
am=nN
an=v-nN*nM
goto s
ac:n5=gh-8
n6=cZ-1
iB=base.I64_extend_i32_u(an)<<(uint(b4)%64)
eO=iB+iA
if uint64(iz)<uint64(eO){v=an
cZ=n6
bO=gi
gh=n5
goto fU
}
goto hn
hp:if am==0{gi=k
goto ac
}
goto hq
hr:xB= *_i32(a,uint32(O)+12)
*_i32(a,uint32(O)+12)=xB+gj
if gj+1<= -9{goto hs
}
bj=c1-k
if uint64(iF-bC)<uint64(bB){l=bj
goto m
}
tM= *_i64(a,uint32(ob))
eR=tM*eN
if uint64(eR)<=uint64(bC){l=bj
goto m
}
tN=0
tO=2147483648
tP=32
tQ=bC+bB
oc=bj+k-1
b6=tQ
eS=tN
ht:if base.B2i32(uint64(eS+(eR-bC))<=uint64(b6+(tN-tM*(eK+eL+int64(uint64(iw+iy+ix+tO)>>(uint(tP)%64))+iv+(eI+eJ+int64(uint64(ir+tO)>>(uint(tP)%64))+iq^-1)))))&base.B2i32(uint64(eR)<=uint64(b6))!=0{l=bj
goto m
}
xC=int32(*_u8(a,uint32(oc)))
xD=xC-1
*_u8(a,uint32(oc))=uint8(xD)
if uint64(eR)<=uint64(b6){l=bj
goto m
}
if uint64(bB)<=uint64(eS+(iE*10-tQ)){b6=b6+bB
eS=eS-bB
goto ht
}
l=bj
goto m
W:ob=n9+8
gj=n8-1
iF=iE*10
bC=tK&tz
if uint64(iF)<=uint64(bC){iE=iF
tJ=bC
n8=gj
n9=ob
c0=c1
goto f4
}
goto hr
f5:if tL&255==0{c1=k
goto W
}
goto f6
hs:l=c1-k
goto m
X:aZ=ac-1
if uint32(aZ)<=20{goto hu
}
og=5
if uint32(ac+og)<=uint32(og){goto hv
}
oj=1
if l==oj{goto hw
}
oq=k+2
gp=l-1
if uint32(W)<=uint32(oq+gp){goto hx
}
if gp!=0{goto hy
}
hz:xJ=46
*_u8(a,uint32(k)+1)=uint8(xJ)
c5=l+k
xK=101
*_u8(a,uint32(c5+1))=uint8(xK)
if uint32(c5+6)<uint32(W){goto hA
}
ox=0
hB:B=ox+l+2
goto g
f7:if aH==0{B=ac
goto g
}
base.MemoryFill(m,c2,int32(48),aH)
B=ac
goto g
hu:gk=ac+k
oe=gk+1
if uint32(W)<=uint32(oe-aH){goto hC
}
of=0-aH
if of!=0{goto hD
}
hE:xE=46
*_u8(a,uint32(gk))=uint8(xE)
B=l+1
goto g
hC:B=l
goto g
hD:base.MemoryCopy(m,oe,gk,of)
goto hE
hv:oh=2-ac
oi=k+oh
if uint32(W)<=uint32(oi+l){goto hF
}
gl=k+2
if uint32(W)<=uint32(gl){goto hG
}
if l!=0{goto hH
}
hI:xF=48
*_u8(a,uint32(cX+gd))=uint8(xF)
xG=46
*_u8(a,uint32(k)+1)=uint8(xG)
if ac==0{goto ad
}
gm=0-ac
if uint32(W)<=uint32(gl+gm){goto hJ
}
if gm==0{goto ad
}
base.MemoryFill(m,gl,int32(48),gm)
ad:B=l+oh
goto g
hF:B=l
goto g
hG:B=l
goto g
hH:base.MemoryCopy(m,oi,k,l)
goto hI
hJ:B=l
goto g
hw:if uint32(W)<=uint32(k+1){B=oj
goto g
}
xH=101
*_u8(a,uint32(k)+1)=uint8(xH)
if uint32(W)<=uint32(k+6){B=2
goto g
}
ok=0
if aZ<ok{goto hK
}
ol=43
hL: *_u8(a,uint32(k)+2)=uint8(ol)
om=aZ>>31
c3=aZ^om-om
gn=ok
hM:on=10
oo=base.I32_div_u_s(c3,on)
xI=c3-oo*on|48
*_u8(a,uint32(gn+O+18))=uint8(xI)
c4=gn-1
if 9<uint32(c3){c3=oo
gn=c4
goto hM
}
op=0-c4
if op!=0{goto hN
}
hO:B=3-c4
goto g
hK:ol=45
goto hL
hN:base.MemoryCopy(m,k+3,c4+O+19,op)
goto hO
hx:B=l
goto g
hy:base.MemoryCopy(m,oq,k+1,gp)
goto hz
hA:or=0
if aZ<or{goto hP
}
os=43
hQ: *_u8(a,uint32(c5+2))=uint8(os)
ot=aZ>>31
c6=aZ^ot-ot
gq=or
hR:ou=10
ov=base.I32_div_u_s(c6,ou)
xL=c6-ov*ou|48
*_u8(a,uint32(gq+O+18))=uint8(xL)
c7=gq-1
if 9<uint32(c6){c6=ov
gq=c7
goto hR
}
ow=0-c7
if ow!=0{goto hS
}
hT:ox=1-c7
goto hB
hP:os=45
goto hQ
hS:base.MemoryCopy(m,c5+3,c7+O+19,ow)
goto hT
f9:xN= *_i32(a,uint32(c8))
xO= *_i32(a,uint32(c8)+4)
base.MemoryCopy(m,xN+xO,oy,bP)
goto ga
fA:yu= *_i32(a,uint32(dm))
yv= *_i32(a,uint32(dm)+4)
base.MemoryCopy(m,yu+yv,yt,gs)
goto fB
fy:yB= *_i32(a,uint32(do))
yC= *_i32(a,uint32(do)+4)
base.MemoryCopy(m,yB+yC,yA,gt)
goto fz
fw:yF= *_i32(a,uint32(dp))
yG= *_i32(a,uint32(dp)+4)
base.MemoryCopy(m,yF+yG,yE,gu)
goto fx
fu:yJ= *_i32(a,uint32(dq))
yK= *_i32(a,uint32(dq)+4)
base.MemoryCopy(m,yJ+yK,yI,gv)
goto fv
fp:if oO!=92{bl=a0
goto V
}
gy=du-a0+1
dv=b+4
if gy!=0{goto hU
}
hV:yU= *_i32(a,uint32(dv)+4)
*_i32(a,uint32(dv)+4)=yU+gy
if gx!=0{bl=bk
goto V
}
oP=1
dw=b+4
yV= *_i32(a,uint32(dw))
yW= *_i32(a,uint32(dw)+4)
base.MemoryCopy(m,yV+yW,int32(9165863),oP)
yX= *_i32(a,uint32(dw)+4)
*_i32(a,uint32(dw)+4)=yX+oP
goto E
hU:yS= *_i32(a,uint32(dv))
yT= *_i32(a,uint32(dv)+4)
base.MemoryCopy(m,yS+yT,a0,gy)
goto hV
fq:gz=du-a0
dx=b+4
if gz!=0{goto hW
}
hX:y0= *_i32(a,uint32(dx)+4)
*_i32(a,uint32(dx)+4)=y0+gz
goto fr
hW:yY= *_i32(a,uint32(dx))
yZ= *_i32(a,uint32(dx)+4)
base.MemoryCopy(m,yY+yZ,a0,gz)
goto hX
fs:y4= *_i32(a,uint32(dz))
y5= *_i32(a,uint32(dz)+4)
base.MemoryCopy(m,y4+y5,bl,gC)
goto ft
fm:ze= *_i32(a,uint32(dC))
zf= *_i32(a,uint32(dC)+4)
base.MemoryCopy(m,ze+zf,zd,gE)
goto fn
fk:zo= *_i32(a,uint32(dF))
zp= *_i32(a,uint32(dF)+4)
base.MemoryCopy(m,zo+zp,zn,gF)
goto fl
eJ:zv=48
*_u8(a,uint32(dH))=uint8(zv)
bR=1
goto ff
eK:zw=45
*_u8(a,uint32(dH))=uint8(zw)
iG=base.I64_reinterpret_f64(g7)^int64(-9223372036854775807-1)
n=b+17
gG=1
goto eL
eM:aT=tS|4503599627370496
goto eN
eO:gH=dI-1075
goto eP
eQ:gI=oW
tW=iH
goto eR
eS:tX=18014398509481983
goto eT
eU:o1=gH-2
goto eV
eW:t6=64
goto eY
eZ:o2=9
goto e0
hY:zB= *_i32(a,uint32(P)+12)
*_i32(a,uint32(P)+12)=zB+pn
bm=gL-n
if uint64(eY)<=uint64(eZ){o=bm
goto l
}
AA= *_i64(a,uint32(pm)+uint32(_consts[3]))
b8=AA<<(uint(b7)%64)
if uint64(iS-eZ)<uint64(b8){o=bm
goto l
}
iV=2147483648
iW=32
uo=int64(uint64(iP+iR+iQ+iV)>>(uint(iW)%64))
up=iT+b8
uq=up+iU
ur=int64(uint64(iK+iV)>>(uint(iW)%64))
po=bm+n-1
e0=0
e1=uo+(eV+eW)+iO
hZ:us=e0+uq
if base.B2i32(uint64(e1+(ur+(eT+eU)+iJ+eZ^-1))<=uint64(e0+(up+eU+eT+ur+a7*(iI-iN)-eW-eV-uo+iU+1)))&base.B2i32(uint64(eY)<=uint64(us))!=0{o=bm
goto l
}
zC=int32(*_u8(a,uint32(po)))
zD=zC-1
*_u8(a,uint32(po))=uint8(zD)
if uint64(eY)<=uint64(us){o=bm
goto l
}
if uint64(b8)<=uint64(e1+(-2-(uq+(ud+uh+int64(uint64(ui+iV)>>(uint(iW)%64))+ue)))){e0=e0+b8
e1=e1-b8
goto hZ
}
o=bm
goto l
r:if n==bQ{goto h0
}
h1:zA=ao+48
*_u8(a,uint32(bQ))=uint8(zA)
pl=bQ+1
if pl!=X{gL=pl
goto ae
}
o=X-n
goto l
e2:pj=10
pk=base.I32_div_u_s(w,pj)
ao=pk
ap=w-pk*pj
goto r
e3:ph=100
pi=base.I32_div_u_s(w,ph)
ao=pi
ap=w-pi*ph
goto r
e4:pf=1000
pg=base.I32_div_u_s(w,pf)
ao=pg
ap=w-pg*pf
goto r
e5:pd=10000
pe=base.I32_div_u_s(w,pd)
ao=pe
ap=w-pe*pd
goto r
e6:pb=100000
pc=base.I32_div_u_s(w,pb)
ao=pc
ap=w-pc*pb
goto r
e7:o9=1000000
pa=base.I32_div_u_s(w,o9)
ao=pa
ap=w-pa*o9
goto r
e8:o7=10000000
o8=base.I32_div_u_s(w,o7)
ao=o8
ap=w-o8*o7
goto r
e9:o5=100000000
o6=base.I32_div_u_s(w,o5)
ao=o6
ap=w-o6*o5
goto r
fa:o3=1000000000
o4=base.I32_div_u_s(w,o3)
ao=o4
ap=w-o4*o3
goto r
ae:pm=gK-8
pn=dJ-1
iU=base.I64_extend_i32_u(ap)<<(uint(b7)%64)
eZ=iU+iT
if uint64(iS)<uint64(eZ){w=ap
dJ=pn
bQ=gL
gK=pm
goto e1
}
goto hY
h0:if ao==0{gL=n
goto ae
}
goto h1
h2:zF= *_i32(a,uint32(P)+12)
*_i32(a,uint32(P)+12)=zF+gM
if gM+1<= -9{goto h3
}
bn=dL-n
if uint64(iY-bF)<uint64(bE){o=bn
goto l
}
uw= *_i64(a,uint32(ps))
e2=uw*eY
if uint64(e2)<=uint64(bF){o=bn
goto l
}
ux=0
uy=2147483648
uz=32
uA=bF+bE
pt=bn+n-1
b9=uA
e3=ux
h4:if base.B2i32(uint64(e3+(e2-bF))<=uint64(b9+(ux-uw*(eV+eW+int64(uint64(iP+iR+iQ+uy)>>(uint(uz)%64))+iO+(eT+eU+int64(uint64(iK+uy)>>(uint(uz)%64))+iJ^-1)))))&base.B2i32(uint64(e2)<=uint64(b9))!=0{o=bn
goto l
}
zG=int32(*_u8(a,uint32(pt)))
zH=zG-1
*_u8(a,uint32(pt))=uint8(zH)
if uint64(e2)<=uint64(b9){o=bn
goto l
}
if uint64(bE)<=uint64(e3+(iX*10-uA)){b9=b9+bE
e3=e3-bE
goto h4
}
o=bn
goto l
T:ps=pq+8
gM=pp-1
iY=iX*10
bF=uu&uj
if uint64(iY)<=uint64(bF){iX=iY
ut=bF
pp=gM
pq=ps
dK=dL
goto fb
}
goto h2
fc:if uv&255==0{dL=n
goto T
}
goto fd
h3:o=dL-n
goto l
U:a1=ad-1
if uint32(a1)<=20{goto h5
}
px=5
if uint32(ad+px)<=uint32(px){goto h6
}
pA=1
if o==pA{goto h7
}
pH=n+2
gR=o-1
if uint32(X)<=uint32(pH+gR){goto h8
}
if gR!=0{goto h9
}
ia:zN=46
*_u8(a,uint32(n)+1)=uint8(zN)
dP=o+n
zO=101
*_u8(a,uint32(dP+1))=uint8(zO)
if uint32(dP+6)<uint32(X){goto ib
}
pO=0
ic:C=pO+o+2
goto f
fe:if aI==0{C=ad
goto f
}
base.MemoryFill(m,dM,int32(48),aI)
C=ad
goto f
h5:gN=ad+n
pv=gN+1
if uint32(X)<=uint32(pv-aI){goto id
}
pw=0-aI
if pw!=0{goto ie
}
ig:zI=46
*_u8(a,uint32(gN))=uint8(zI)
C=o+1
goto f
id:C=o
goto f
ie:base.MemoryCopy(m,pv,gN,pw)
goto ig
h6:py=2-ad
pz=n+py
if uint32(X)<=uint32(pz+o){goto ih
}
gO=n+2
if uint32(X)<=uint32(gO){goto ii
}
if o!=0{goto ij
}
ik:zJ=48
*_u8(a,uint32(dH+gG))=uint8(zJ)
zK=46
*_u8(a,uint32(n)+1)=uint8(zK)
if ad==0{goto af
}
gP=0-ad
if uint32(X)<=uint32(gO+gP){goto il
}
if gP==0{goto af
}
base.MemoryFill(m,gO,int32(48),gP)
af:C=o+py
goto f
ih:C=o
goto f
ii:C=o
goto f
ij:base.MemoryCopy(m,pz,n,o)
goto ik
il:C=o
goto f
h7:if uint32(X)<=uint32(n+1){C=pA
goto f
}
zL=101
*_u8(a,uint32(n)+1)=uint8(zL)
if uint32(X)<=uint32(n+6){C=2
goto f
}
pB=0
if a1<pB{goto im
}
pC=43
in: *_u8(a,uint32(n)+2)=uint8(pC)
pD=a1>>31
dN=a1^pD-pD
gQ=pB
io:pE=10
pF=base.I32_div_u_s(dN,pE)
zM=dN-pF*pE|48
*_u8(a,uint32(gQ+P+18))=uint8(zM)
dO=gQ-1
if 9<uint32(dN){dN=pF
gQ=dO
goto io
}
pG=0-dO
if pG!=0{goto ip
}
iq:C=3-dO
goto f
im:pC=45
goto in
ip:base.MemoryCopy(m,n+3,dO+P+19,pG)
goto iq
h8:C=o
goto f
h9:base.MemoryCopy(m,pH,n+1,gR)
goto ia
ib:pI=0
if a1<pI{goto ir
}
pJ=43
is: *_u8(a,uint32(dP+2))=uint8(pJ)
pK=a1>>31
dQ=a1^pK-pK
gS=pI
it:pL=10
pM=base.I32_div_u_s(dQ,pL)
zP=dQ-pM*pL|48
*_u8(a,uint32(gS+P+18))=uint8(zP)
dR=gS-1
if 9<uint32(dQ){dQ=pM
gS=dR
goto it
}
pN=0-dR
if pN!=0{goto iu
}
iv:pO=1-dR
goto ic
ir:pJ=45
goto is
iu:base.MemoryCopy(m,dP+3,dR+P+19,pN)
goto iv
fg:zR= *_i32(a,uint32(dS))
zS= *_i32(a,uint32(dS)+4)
base.MemoryCopy(m,zR+zS,pP,bR)
goto fh
fi:zV= *_i32(a,uint32(dT))
zW= *_i32(a,uint32(dT)+4)
base.MemoryCopy(m,zV+zW,zU,gT)
goto fj
eB:pT=0
pU=gU
iw:gV=pT+1
pV=int32(uint32(pU)>>4)
if pV!=0{pT=gV
pU=pV
goto iw
}
gW=gU
gX=pS+gV-1
ix:z5=int32(*_u8(a,uint32(gW&15)+uint32(_consts[4])))
*_u8(a,uint32(gX))=uint8(z5)
pW=int32(uint32(gW)>>4)
if pW!=0{gW=pW
gX=gX-1
goto ix
}
dW=gV
goto eC
eD:pZ=0
p0=gY
iy:gZ=pZ+1
p1=int32(uint32(p0)>>4)
if p1!=0{pZ=gZ
p0=p1
goto iy
}
g0=gY
g1=pY+gZ-1
iz:z8=int32(*_u8(a,uint32(g0&15)+uint32(_consts[4])))
*_u8(a,uint32(g1))=uint8(z8)
p2=int32(uint32(g0)>>4)
if p2!=0{g0=p2
g1=g1-1
goto iz
}
p3=gZ
goto eF
eE:p4=0
goto eG
eH:Ab= *_i32(a,uint32(dY))
Ac= *_i32(a,uint32(dY)+4)
base.MemoryCopy(m,Ab+Ac,p5,dX)
goto eI
aG:Ak= *_i32(a,uint32(l0)+132)
*_i32(a,uint32(bG)+4)=dZ
*_i32(a,uint32(bG))=l2
Al=Fn3805(m,Ak,21374752,bG)
a=m.M
Am=m.ExcPending
if Am!=0{goto A
}
An=Fn4330(m,dZ)
a=m.M
Ao=m.ExcPending
if Ao!=0{goto A
}
p8=Al
goto aH
}
func Fn4464(m*base.Module,l0 int32,l1 int32){a:=m.M
var dH,l,d,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT,dU int32
var bi,c,bj,bk,dV,bl,I,dW,bm,bn,dX,bo,bp,bq,br,dY int32
var bs,b,bt,bu,bv,J,K,bw,dZ,bx,d0,by,L,bz,N,d1 int32
var d2,bA,d3,d4,bB,d5,d6,bC,d7,d8,d9,bD,ea,bE,eb,bF int32
var n,ec,ed,ee,ef,bG,bH,O,P,eg,bI,eh,Q,ei,ej,bJ int32
var bK,R,S,ek,bL,el,T,em,en,bM,bN,U,V,eo,bO,ep int32
var W,eq,er,es,bP,et,e,eu,ev,ew,ex,ey,ez,eA,eB,eC int32
var eD,eE,eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO,eP,eQ,f,eR int32
var bQ,eS,bR,eT,eU,eV,X,bS,eW,eX,eY,bT,eZ,e0,e1,e2 int32
var e3,e4,e5,e6,e7,e8,Y,bU,bV,Z,aa,bW,e9,bX,fa,bY int32
var ab,bZ,ac,fb,ad,b0,b1,ae,af,b2,fc,b3,fd,b4,ag,b5 int32
var ah,b6,b7,o,p,fe,b8,ff,fg,b9,q,r,fh,ca,fi,fj int32
var ai,cb,cc,aj,ak,cd,fk,ce,fl,cf,al,cg,am,fm,an,ch int32
var ci,ao,ap,cj,fn,ck,fo,cl,aq,cm,ar,fp,cn,fq,co,fr int32
var cp,s,fs,ft,cq,t,u,fu,cr,fv,fw,fx,as,cs,ct,at int32
var au,cu,fy,cv,fz,cw,av,cx,aw,fA,ax,cy,cz,cA,ay,az int32
var cB,fB,cC,fC,cD,aA,cE,aB,fD,cF,cG,aC,aD,fE,cH,fF int32
var F,v,w,fG,cI,fH,fI,cJ,cK,aE,aF,fJ,cL,fK,G,x int32
var y,fL,cM,fM,fN,aG,cN,cO,aH,aI,cP,fO,cQ,fP,cR,aJ int32
var cS,aK,fQ,aL,cT,cU,aM,aN,cV,fR,cW,fS,cX,aO,cY,aP int32
var fT,cZ,c0,aQ,aR,fU,c1,fV,H,z,A,fW,c2,fX,fY,aS int32
var c3,c4,c5,aT,aU,c6,fZ,c7,f0,c8,aV,c9,aW,f1,aX,da int32
var db,aY,aZ,dc,f2,dd,f3,de,a0,df,a1,g,f4,f5,f6,f7 int32
var f8,f9,ga,gb,gc,gd,ge,gf,gg,gh,gi,gj,gk,gl,gm,gn int32
var gp,gq,gr,h,gs,a2,B,C,gt,dg,gu,gv,i,gw,gx,gy int32
var gz,dh,gA,gB,gC,a3,di,dj,a4,a5,dk,gD,dl,gE,dm,a6 int32
var dn,a7,gF,a8,do,dp,dq,a9,ba,dr,gG,ds,gH,dt,bb,du int32
var bc,gI,dv,gJ,gK,gL,bd,dw,gM,gN,gO,dx,D,gP,gQ,E int32
var gR,gS,k,gT,gU,gV,gW,gX,dy,dz,dA,be,bf,dB,gY,dC int32
var gZ,dD,bg,dE,bh,g0,j,g1,g2,g3,g4,dF,g5,g6,dG,g7 int32
var g8,g9,ha,hb int64
dH=m.G0
l=dH-16
m.G0=l
d= *(*int32)(unsafe.Add(a,_consts[5]))
dI= *(*int32)(unsafe.Add(a,_consts[6]))
if d==dI{goto K
}
dJ= *(*int32)(unsafe.Add(a,_consts[7]))
if d==dJ{goto L
}
dK= *(*int32)(unsafe.Add(a,_consts[8]))
if d==dK{goto M
}
dL= *(*int32)(unsafe.Add(a,_consts[9]))
if d==dL{goto N
}
dM= *(*int32)(unsafe.Add(a,_consts[10]))
if d==dM{goto O
}
dN= *(*int32)(unsafe.Add(a,_consts[11]))
if d==dN{goto P
}
dO= *(*int32)(unsafe.Add(a,_consts[12]))
if d==dO{goto Q
}
dP= *(*int32)(unsafe.Add(a,_consts[13]))
if d==dP{goto R
}
dQ= *(*int32)(unsafe.Add(a,_consts[14]))
if d==dQ{goto S
}
dR= *(*int32)(unsafe.Add(a,_consts[15]))
if d==dR{goto T
}
dS= *(*int32)(unsafe.Add(a,_consts[16]))
if d==dS{goto U
}
dT=23255220
dU= *(*int32)(unsafe.Add(a,_consts[17]))
if dU==d{goto V
}
bi=0
W:c=bi
c:bj= *_i32(a,uint32(l0)+28)
if 2<=uint32(bj){goto X
}
if bj==0{goto f
}
I=l0+48
dW=int32(*_u8(a,uint32(l0)+56))
if dW==6{goto Y
}
bm=1
bn=Fn11520(m,I,bm)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if bn!=0{b=bn
goto h
}
bo=9
bp=I
bq=bm
br=4
Z:Fn11503(m,bo,bq,0,br,bp)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
b:m.G0=l+16
return
K:c=23255276
goto c
L:c=23255164
goto c
M:c=23255192
goto c
N:c=23255304
goto c
O:c=23255332
goto c
P:c=23255136
goto c
Q:c=23255108
goto c
R:c=23255248
goto c
S:c=23255416
goto c
T:c=23255360
goto c
U:c=23255388
goto c
V:bi=dT
goto W
i:if Y==17{goto aa
}
ad=Y
ab:if ad!=10{ai=ad
goto j
}
b0=b+20
b1=8452275
if b0==b1{goto ac
}
ae=b0
af=b1
b2=10
ad:fc=int32(*_u8(a,uint32(ae)))
b3=int32(*_u8(a,uint32(fc)+uint32(_consts[18])))
fd=int32(*_u8(a,uint32(af)))
b4=int32(*_u8(a,uint32(fd)+uint32(_consts[18])))
if b3==b4{goto ae
}
ah=b3-b4
k:if ah!=0{goto af
}
b6= *(*int32)(unsafe.Add(a,_consts[19]))
if b6==0{goto ag
}
b7= *_i32(a,uint32(b6)+4)
o=Fn37997(m,b7)
a=m.M
p=Fn11462(m,(o+28)&-8)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
*_i32(a,uint32(p)+16)=o
*_i64(a,uint32(p)+8)=0
*_i64(a,uint32(p))=94489280513
b8=p+20
if o!=0{goto ah
}
ai: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=p
ff=0
*_u8(a,uint32(o+b8))=uint8(ff)
goto b
aj:e8= *_i32(a,uint32(b)+16)
Y=e8
goto i
f:d1=Fn13254(m)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=d1
bA= *(*int32)(unsafe.Add(a,_consts[20]))
if bA!=0{goto ak
}
al:bB= *(*int32)(unsafe.Add(a,_consts[19]))
if bB!=0{goto am
}
an:bC= *(*int32)(unsafe.Add(a,_consts[21]))
if bC!=0{goto ao
}
ap:d9= *(*int32)(unsafe.Add(a,_consts[22]))
bD=Fn13251(m,d9,8587970,35)
a=m.M
if bD==0{goto aq
}
ea= *_i32(a,uint32(bD))
bE= *_i32(a,uint32(20+ea))
eb= *(*int32)(unsafe.Add(a,_consts[23]))
if bE!=0{goto ar
}
bF=eb
as:n=bF
at:ec=int32(*_u8(a,uint32(n)+4))
if ec&64==0{goto au
}
av:Fn11554(m,l1,8587979,26,n)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
ef= *_i32(a,uint32(c)+16)
bG=9844351
bH= *(*int32)(unsafe.Add(a,_consts[24]))
if bH==0{Q=bG
goto l
}
O=bH
P=27819700
aw:eg= *_i32(a,uint32(O))
if ef!=eg{goto ax
}
eh= *_i32(a,uint32(O)+4)
Q=eh
l:Fn11555(m,l1,8506314,12,Q)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
ej= *_i32(a,uint32(c)+20)
bJ=9844351
bK= *(*int32)(unsafe.Add(a,_consts[24]))
if bK==0{T=bJ
goto m
}
R=bK
S=27819700
ay:ek= *_i32(a,uint32(R))
if ej!=ek{goto az
}
el= *_i32(a,uint32(R)+4)
T=el
m:Fn11555(m,l1,8855863,20,T)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
en= *_i32(a,uint32(c)+24)
bM=9844351
bN= *(*int32)(unsafe.Add(a,_consts[24]))
if bN==0{W=bM
goto n
}
U=bN
V=27819700
aA:eo= *_i32(a,uint32(U))
if en!=eo{goto aB
}
ep= *_i32(a,uint32(U)+4)
W=ep
n:Fn11555(m,l1,8855609,18,W)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
g8=int64(*(*uint32)(unsafe.Add(a,_consts[25])))
Fn11550(m,l1,8558225,13,g8)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
es=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
if es!=0{goto aC
}
bP=8867569
aD:Fn11555(m,l1,8732561,20,bP)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[5]))
eu=23255276
ev= *(*int32)(unsafe.Add(a,_consts[6]))
if e==ev{f=eu
goto d
}
ew=23255164
ex= *(*int32)(unsafe.Add(a,_consts[7]))
if e==ex{f=ew
goto d
}
ey=23255192
ez= *(*int32)(unsafe.Add(a,_consts[8]))
if e==ez{f=ey
goto d
}
eA=23255304
eB= *(*int32)(unsafe.Add(a,_consts[9]))
if e==eB{f=eA
goto d
}
eC=23255332
eD= *(*int32)(unsafe.Add(a,_consts[10]))
if e==eD{f=eC
goto d
}
eE=23255136
eF= *(*int32)(unsafe.Add(a,_consts[11]))
if e==eF{f=eE
goto d
}
eG=23255108
eH= *(*int32)(unsafe.Add(a,_consts[12]))
if e==eH{f=eG
goto d
}
eI=23255248
eJ= *(*int32)(unsafe.Add(a,_consts[13]))
if e==eJ{f=eI
goto d
}
eK=23255416
eL= *(*int32)(unsafe.Add(a,_consts[14]))
if e==eL{f=eK
goto d
}
eM=23255360
eN= *(*int32)(unsafe.Add(a,_consts[15]))
if e==eN{f=eM
goto d
}
eO=23255388
eP= *(*int32)(unsafe.Add(a,_consts[16]))
if e==eP{f=eO
goto d
}
eQ= *(*int32)(unsafe.Add(a,_consts[17]))
if eQ!=e{bQ=9844351
goto aE
}
f=23255220
d:eR= *_i32(a,uint32(f)+4)
bQ=eR
aE:Fn11555(m,l1,8963489,8,bQ)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
bR= *(*int32)(unsafe.Add(a,_consts[27]))
if bR!=0{goto aF
}
aG:e0= *(*int32)(unsafe.Add(a,_consts[28]))
switch e0{case 0:goto aH
default:case 2:goto aI
case 3:goto aJ
}
g9=int64(*(*uint32)(unsafe.Add(a,_consts[29])))
Fn11550(m,l1,8660366,20,g9)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
g:e5=int32(*(*uint8)(unsafe.Add(a,_consts[30])))
if e5==1{goto aK
}
Fn11555(m,l1,8722524,16,8867569)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
goto b
h:bt= *_i32(a,uint32(b)+16)
if bt!=3{Y=bt
goto i
}
bu=b+20
bv=8796765
if bu==bv{goto aL
}
J=bu
K=bv
bw=3
aM:dZ=int32(*_u8(a,uint32(J)))
bx=int32(*_u8(a,uint32(dZ)+uint32(_consts[18])))
d0=int32(*_u8(a,uint32(K)))
by=int32(*_u8(a,uint32(d0)+uint32(_consts[18])))
if bx==by{goto aN
}
N=bx-by
o:if N!=0{goto aj
}
goto f
Y:bs= *_i32(a,uint32(I))
if bs==0{goto f
}
b=bs
goto h
X:bk=1
Fn11502(m,0,bk)
a=m.M
dV=m.ExcPending
if dV==0{bl=0
bo=bk
bp=bl
bq=0
br=bl
goto Z
}
a:return
aL:N=0
goto o
aO:N=0
goto o
aN:L=1
bz=bw-L
if bz!=0{J=J+L
K=K+L
bw=bz
goto aM
}
goto aO
ak:d3= *_i32(a,uint32(bA)+4)
Fn11555(m,l1,8855985,17,d3)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto al
am:d5= *_i32(a,uint32(bB)+4)
Fn11555(m,l1,8452275,10,d5)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
goto an
ao:d7= *_i32(a,uint32(bC)+4)
Fn11555(m,l1,8451964,11,d7)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
goto ap
aq:n=0
goto at
ar:bF=bE
goto as
au:ed= *_i32(a,uint32(n))
*_i32(a,uint32(n))=ed+1
goto av
ax:bI= *_i32(a,uint32(P))
if bI!=0{O=bI
P=P+4
goto aw
}
Q=bG
goto l
az:bL= *_i32(a,uint32(S))
if bL!=0{R=bL
S=S+4
goto ay
}
T=bJ
goto m
aB:bO= *_i32(a,uint32(V))
if bO!=0{U=bO
V=V+4
goto aA
}
W=bM
goto n
aC:bP=8768012
goto aD
aF:eT= *(*int32)(unsafe.Add(a,_consts[31]))
eU=Fn13254(m)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
*_i32(a,uint32(l)+8)=775
*_i32(a,uint32(l))=eU
X=eT
bS=bR
aP:eW= *_i32(a,uint32(X))
eX= *_i32(a,uint32(eW)+4)
Fn11571(m,l,eX)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
bT=bS-1
if bT!=0{X=X+4
bS=bT
goto aP
}
Fn11557(m,l1,8671573,12,l)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
goto aG
aJ:Fn11555(m,l1,8660366,20,8396532)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
goto g
aI:Fn11555(m,l1,8660366,20,8842416)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
goto g
aH:Fn11555(m,l1,8660366,20,8926596)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
goto g
aK:Fn11555(m,l1,8722524,16,8768012)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
goto b
j:if ai==11{goto aQ
}
an=ai
aR:if an!=26{as=an
goto p
}
ch=b+20
ci=8587979
if ch==ci{goto aS
}
ao=ch
ap=ci
cj=26
aT:fn=int32(*_u8(a,uint32(ao)))
ck=int32(*_u8(a,uint32(fn)+uint32(_consts[18])))
fo=int32(*_u8(a,uint32(ap)))
cl=int32(*_u8(a,uint32(fo)+uint32(_consts[18])))
if ck==cl{goto aU
}
ar=ck-cl
q:if ar!=0{goto aV
}
fp= *(*int32)(unsafe.Add(a,_consts[22]))
cn=Fn13251(m,fp,8587970,35)
a=m.M
if cn==0{goto aW
}
fq= *_i32(a,uint32(cn))
co= *_i32(a,uint32(20+fq))
fr= *(*int32)(unsafe.Add(a,_consts[23]))
if co!=0{goto aX
}
cp=fr
aY:s=cp
aZ: *_i32(a,uint32(l1))=s
fs=int32(*_u8(a,uint32(s)+4))
if fs&64==0{goto a0
}
*_i32(a,uint32(l1)+8)=6
goto b
af:fj= *_i32(a,uint32(b)+16)
ai=fj
goto j
ag: *_i32(a,uint32(l1)+8)=1
goto b
a1:fg= *(*int32)(unsafe.Add(a,_consts[20]))
b9= *_i32(a,uint32(fg)+4)
q=Fn37997(m,b9)
a=m.M
r=Fn11462(m,(q+28)&-8)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
*_i32(a,uint32(r)+16)=q
*_i64(a,uint32(r)+8)=0
*_i64(a,uint32(r))=94489280513
ca=r+20
if q!=0{goto a2
}
a3: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=r
fi=0
*_u8(a,uint32(q+ca))=uint8(fi)
goto b
aa:bU=b+20
bV=8855985
if bU==bV{goto a4
}
Z=bU
aa=bV
bW=17
a5:e9=int32(*_u8(a,uint32(Z)))
bX=int32(*_u8(a,uint32(e9)+uint32(_consts[18])))
fa=int32(*_u8(a,uint32(aa)))
bY=int32(*_u8(a,uint32(fa)+uint32(_consts[18])))
if bX==bY{goto a6
}
ac=bX-bY
r:if ac==0{goto a1
}
fb= *_i32(a,uint32(b)+16)
ad=fb
goto ab
a4:ac=0
goto r
a7:ac=0
goto r
a6:ab=1
bZ=bW-ab
if bZ!=0{Z=Z+ab
aa=aa+ab
bW=bZ
goto a5
}
goto a7
ac:ah=0
goto k
a8:ah=0
goto k
ae:ag=1
b5=b2-ag
if b5!=0{ae=ae+ag
af=af+ag
b2=b5
goto ad
}
goto a8
ah:base.MemoryCopy(m,b8,b7,o)
goto ai
a2:base.MemoryCopy(m,ca,b9,q)
goto a3
p:if as==12{goto a9
}
ax=as
ba:if ax!=20{aG=ax
goto s
}
cy=20
cz=b+cy
cA=8855863
if cz==cA{goto bb
}
ay=cz
az=cA
cB=cy
bc:fB=int32(*_u8(a,uint32(ay)))
cC=int32(*_u8(a,uint32(fB)+uint32(_consts[18])))
fC=int32(*_u8(a,uint32(az)))
cD=int32(*_u8(a,uint32(fC)+uint32(_consts[18])))
if cC==cD{goto bd
}
aB=cC-cD
t:if aB!=0{goto be
}
fD= *_i32(a,uint32(c)+20)
cF=9844351
cG= *(*int32)(unsafe.Add(a,_consts[24]))
if cG==0{F=cF
goto u
}
aC=cG
aD=27819700
bf:fE= *_i32(a,uint32(aC))
if fD!=fE{goto bg
}
fF= *_i32(a,uint32(aC)+4)
F=fF
u:v=Fn37997(m,F)
a=m.M
w=Fn11462(m,(v+28)&-8)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
*_i32(a,uint32(w)+16)=v
*_i64(a,uint32(w)+8)=0
*_i64(a,uint32(w))=94489280513
cI=w+20
if v!=0{goto bh
}
bi: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=w
fH=0
*_u8(a,uint32(v+cI))=uint8(fH)
goto b
aV:fx= *_i32(a,uint32(b)+16)
as=fx
goto p
a0:fw= *_i32(a,uint32(s))
*_i32(a,uint32(s))=fw+1
*_i32(a,uint32(l1)+8)=262
goto b
bj:ft= *(*int32)(unsafe.Add(a,_consts[21]))
cq= *_i32(a,uint32(ft)+4)
t=Fn37997(m,cq)
a=m.M
u=Fn11462(m,(t+28)&-8)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
*_i32(a,uint32(u)+16)=t
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
cr=u+20
if t!=0{goto bk
}
bl: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=u
fv=0
*_u8(a,uint32(t+cr))=uint8(fv)
goto b
aQ:cb=b+20
cc=8451964
if cb==cc{goto bm
}
aj=cb
ak=cc
cd=11
bn:fk=int32(*_u8(a,uint32(aj)))
ce=int32(*_u8(a,uint32(fk)+uint32(_consts[18])))
fl=int32(*_u8(a,uint32(ak)))
cf=int32(*_u8(a,uint32(fl)+uint32(_consts[18])))
if ce==cf{goto bo
}
am=ce-cf
v:if am==0{goto bj
}
fm= *_i32(a,uint32(b)+16)
an=fm
goto aR
bm:am=0
goto v
bp:am=0
goto v
bo:al=1
cg=cd-al
if cg!=0{aj=aj+al
ak=ak+al
cd=cg
goto bn
}
goto bp
aS:ar=0
goto q
bq:ar=0
goto q
aU:aq=1
cm=cj-aq
if cm!=0{ao=ao+aq
ap=ap+aq
cj=cm
goto aT
}
goto bq
aW:s=0
goto aZ
aX:cp=co
goto aY
bk:base.MemoryCopy(m,cr,cq,t)
goto bl
s:if aG==18{goto br
}
aL=aG
bs:if aL!=13{aS=aL
goto w
}
cT=b+20
cU=8558225
if cT==cU{goto bt
}
aM=cT
aN=cU
cV=13
bu:fR=int32(*_u8(a,uint32(aM)))
cW=int32(*_u8(a,uint32(fR)+uint32(_consts[18])))
fS=int32(*_u8(a,uint32(aN)))
cX=int32(*_u8(a,uint32(fS)+uint32(_consts[18])))
if cW==cX{goto bv
}
aP=cW-cX
x:if aP!=0{goto bw
}
ha=int64(*(*uint32)(unsafe.Add(a,_consts[25])))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=ha
goto b
be:fN= *_i32(a,uint32(b)+16)
aG=fN
goto s
bx:fI= *_i32(a,uint32(c)+16)
cJ=9844351
cK= *(*int32)(unsafe.Add(a,_consts[24]))
if cK==0{G=cJ
goto y
}
aE=cK
aF=27819700
by:fJ= *_i32(a,uint32(aE))
if fI!=fJ{goto bz
}
fK= *_i32(a,uint32(aE)+4)
G=fK
y:x=Fn37997(m,G)
a=m.M
y=Fn11462(m,(x+28)&-8)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
*_i32(a,uint32(y)+16)=x
*_i64(a,uint32(y)+8)=0
*_i64(a,uint32(y))=94489280513
cM=y+20
if x!=0{goto bA
}
bB: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=y
fM=0
*_u8(a,uint32(x+cM))=uint8(fM)
goto b
a9:cs=b+20
ct=8506314
if cs==ct{goto bC
}
at=cs
au=ct
cu=12
bD:fy=int32(*_u8(a,uint32(at)))
cv=int32(*_u8(a,uint32(fy)+uint32(_consts[18])))
fz=int32(*_u8(a,uint32(au)))
cw=int32(*_u8(a,uint32(fz)+uint32(_consts[18])))
if cv==cw{goto bE
}
aw=cv-cw
z:if aw==0{goto bx
}
fA= *_i32(a,uint32(b)+16)
ax=fA
goto ba
bC:aw=0
goto z
bF:aw=0
goto z
bE:av=1
cx=cu-av
if cx!=0{at=at+av
au=au+av
cu=cx
goto bD
}
goto bF
bb:aB=0
goto t
bG:aB=0
goto t
bd:aA=1
cE=cB-aA
if cE!=0{ay=ay+aA
az=az+aA
cB=cE
goto bc
}
goto bG
bg:cH= *_i32(a,uint32(aD))
if cH!=0{aC=cH
aD=aD+4
goto bf
}
F=cF
goto u
bh:base.MemoryCopy(m,cI,F,v)
goto bi
bz:cL= *_i32(a,uint32(aF))
if cL!=0{aE=cL
aF=aF+4
goto by
}
G=cJ
goto y
bA:base.MemoryCopy(m,cM,G,x)
goto bB
w:if aS==20{goto bH
}
aX=aS
bI:if aX!=8{a3=aX
goto A
}
da=b+20
db=8963489
if da==db{goto bJ
}
aY=da
aZ=db
dc=8
bK:f2=int32(*_u8(a,uint32(aY)))
dd=int32(*_u8(a,uint32(f2)+uint32(_consts[18])))
f3=int32(*_u8(a,uint32(aZ)))
de=int32(*_u8(a,uint32(f3)+uint32(_consts[18])))
if dd==de{goto bL
}
a1=dd-de
B:if a1!=0{goto bM
}
g= *(*int32)(unsafe.Add(a,_consts[5]))
f4=23255276
f5= *(*int32)(unsafe.Add(a,_consts[6]))
if g==f5{h=f4
goto e
}
f6=23255164
f7= *(*int32)(unsafe.Add(a,_consts[7]))
if g==f7{h=f6
goto e
}
f8=23255192
f9= *(*int32)(unsafe.Add(a,_consts[8]))
if g==f9{h=f8
goto e
}
ga=23255304
gb= *(*int32)(unsafe.Add(a,_consts[9]))
if g==gb{h=ga
goto e
}
gc=23255332
gd= *(*int32)(unsafe.Add(a,_consts[10]))
if g==gd{h=gc
goto e
}
ge=23255136
gf= *(*int32)(unsafe.Add(a,_consts[11]))
if g==gf{h=ge
goto e
}
gg=23255108
gh= *(*int32)(unsafe.Add(a,_consts[12]))
if g==gh{h=gg
goto e
}
gi=23255248
gj= *(*int32)(unsafe.Add(a,_consts[13]))
if g==gj{h=gi
goto e
}
gk=23255416
gl= *(*int32)(unsafe.Add(a,_consts[14]))
if g==gl{h=gk
goto e
}
gm=23255360
gn= *(*int32)(unsafe.Add(a,_consts[15]))
if g==gn{h=gm
goto e
}
gp=23255388
gq= *(*int32)(unsafe.Add(a,_consts[16]))
if g==gq{h=gp
goto e
}
gr= *(*int32)(unsafe.Add(a,_consts[17]))
if gr!=g{a2=9844351
goto bN
}
h=23255220
e:gs= *_i32(a,uint32(h)+4)
a2=gs
bN:B=Fn37997(m,a2)
a=m.M
C=Fn11462(m,(B+28)&-8)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
*_i32(a,uint32(C)+16)=B
*_i64(a,uint32(C)+8)=0
*_i64(a,uint32(C))=94489280513
dg=C+20
if B!=0{goto bO
}
bP: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=C
gu=0
*_u8(a,uint32(B+dg))=uint8(gu)
goto b
bw:fY= *_i32(a,uint32(b)+16)
aS=fY
goto w
bQ:fT= *_i32(a,uint32(c)+24)
cZ=9844351
c0= *(*int32)(unsafe.Add(a,_consts[24]))
if c0==0{H=cZ
goto C
}
aQ=c0
aR=27819700
bR:fU= *_i32(a,uint32(aQ))
if fT!=fU{goto bS
}
fV= *_i32(a,uint32(aQ)+4)
H=fV
C:z=Fn37997(m,H)
a=m.M
A=Fn11462(m,(z+28)&-8)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
*_i32(a,uint32(A)+16)=z
*_i64(a,uint32(A)+8)=0
*_i64(a,uint32(A))=94489280513
c2=A+20
if z!=0{goto bT
}
bU: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=A
fX=0
*_u8(a,uint32(z+c2))=uint8(fX)
goto b
br:cN=b+20
cO=8855609
if cN==cO{goto bV
}
aH=cN
aI=cO
cP=18
bW:fO=int32(*_u8(a,uint32(aH)))
cQ=int32(*_u8(a,uint32(fO)+uint32(_consts[18])))
fP=int32(*_u8(a,uint32(aI)))
cR=int32(*_u8(a,uint32(fP)+uint32(_consts[18])))
if cQ==cR{goto bX
}
aK=cQ-cR
D:if aK==0{goto bQ
}
fQ= *_i32(a,uint32(b)+16)
aL=fQ
goto bs
bV:aK=0
goto D
bY:aK=0
goto D
bX:aJ=1
cS=cP-aJ
if cS!=0{aH=aH+aJ
aI=aI+aJ
cP=cS
goto bW
}
goto bY
bt:aP=0
goto x
bZ:aP=0
goto x
bv:aO=1
cY=cV-aO
if cY!=0{aM=aM+aO
aN=aN+aO
cV=cY
goto bu
}
goto bZ
bS:c1= *_i32(a,uint32(aR))
if c1!=0{aQ=c1
aR=aR+4
goto bR
}
H=cZ
goto C
bT:base.MemoryCopy(m,c2,H,z)
goto bU
A:if a3==12{goto b0
}
a8=a3
b1:if a8!=20{dy=a8
goto E
}
do=20
dp=b+do
dq=8660366
if dp==dq{goto b2
}
a9=dp
ba=dq
dr=do
b3:gG=int32(*_u8(a,uint32(a9)))
ds=int32(*_u8(a,uint32(gG)+uint32(_consts[18])))
gH=int32(*_u8(a,uint32(ba)))
dt=int32(*_u8(a,uint32(gH)+uint32(_consts[18])))
if ds==dt{goto b4
}
bc=ds-dt
F:if bc!=0{goto b5
}
gI= *(*int32)(unsafe.Add(a,_consts[28]))
switch gI{case 0:goto b6
default:case 2:goto b7
case 3:goto b8
}
hb=int64(*(*uint32)(unsafe.Add(a,_consts[29])))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=hb
goto b
bM:gC= *_i32(a,uint32(b)+16)
a3=gC
goto A
b9:gv=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
i=Fn11436(m)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
if gv==1{goto ca
}
*_i32(a,uint32(i)+16)=3
gz=0
*_u8(a,uint32(i)+23)=uint8(gz)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=i
dh=i+20
gA=int32(*(*uint16)(unsafe.Add(a,_consts[32])))
*_u16(a,uint32(dh))=uint16(gA)
gB=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
*_u8(a,uint32(dh)+2)=uint8(gB)
goto b
bH:c3=20
c4=b+c3
c5=8732561
if c4==c5{goto cb
}
aT=c4
aU=c5
c6=c3
cc:fZ=int32(*_u8(a,uint32(aT)))
c7=int32(*_u8(a,uint32(fZ)+uint32(_consts[18])))
f0=int32(*_u8(a,uint32(aU)))
c8=int32(*_u8(a,uint32(f0)+uint32(_consts[18])))
if c7==c8{goto cd
}
aW=c7-c8
G:if aW==0{goto b9
}
f1= *_i32(a,uint32(b)+16)
aX=f1
goto bI
cb:aW=0
goto G
ce:aW=0
goto G
cd:aV=1
c9=c6-aV
if c9!=0{aT=aT+aV
aU=aU+aV
c6=c9
goto cc
}
goto ce
bJ:a1=0
goto B
cf:a1=0
goto B
bL:a0=1
df=dc-a0
if df!=0{aY=aY+a0
aZ=aZ+a0
dc=df
goto bK
}
goto cf
bO:base.MemoryCopy(m,dg,a2,B)
goto bP
ca:gx=0
*_u8(a,uint32(i)+22)=uint8(gx)
gy=28239
*_u16(a,uint32(i)+20)=uint16(gy)
*_i32(a,uint32(i)+16)=2
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=i
goto b
E:if dy!=16{goto H
}
dz=b+20
dA=8722524
if dz==dA{goto cg
}
be=dz
bf=dA
dB=16
ch:gY=int32(*_u8(a,uint32(be)))
dC=int32(*_u8(a,uint32(gY)+uint32(_consts[18])))
gZ=int32(*_u8(a,uint32(bf)))
dD=int32(*_u8(a,uint32(gZ)+uint32(_consts[18])))
if dC==dD{goto ci
}
bh=dC-dD
I:if bh!=0{goto H
}
g0=int32(*(*uint8)(unsafe.Add(a,_consts[30])))
j=Fn11436(m)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
if g0==1{goto cj
}
*_i32(a,uint32(j)+16)=3
g4=0
*_u8(a,uint32(j)+23)=uint8(g4)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=j
dF=j+20
g5=int32(*(*uint16)(unsafe.Add(a,_consts[32])))
*_u16(a,uint32(dF))=uint16(g5)
g6=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
*_u8(a,uint32(dF)+2)=uint8(g6)
goto b
b5:gX= *_i32(a,uint32(b)+16)
dy=gX
goto E
b8:k=Fn11437(m)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
*_i32(a,uint32(k)+16)=6
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
gU=0
*_u8(a,uint32(k)+26)=uint8(gU)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=k
gV= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(k)+20)=gV
gW=int32(*(*uint16)(unsafe.Add(a,_consts[35])))
*_u16(a,uint32(k)+24)=uint16(gW)
goto b
b7:E=Fn11437(m)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
gS=0
*_u8(a,uint32(E)+24)=uint8(gS)
*_i64(a,uint32(E)+16)=7453016942991900676
*_i64(a,uint32(E)+8)=0
*_i64(a,uint32(E))=94489280513
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=E
goto b
b6:D=Fn11437(m)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
gQ=0
*_u8(a,uint32(D)+24)=uint8(gQ)
*_i64(a,uint32(D)+16)=7308901763505979396
*_i64(a,uint32(D)+8)=0
*_i64(a,uint32(D))=94489280513
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=D
goto b
ck:dv= *(*int32)(unsafe.Add(a,_consts[27]))
if dv==0{goto b
}
gJ= *(*int32)(unsafe.Add(a,_consts[31]))
gK=Fn13254(m)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=gK
bd=gJ
dw=dv
cl:gM= *_i32(a,uint32(bd))
gN= *_i32(a,uint32(gM)+4)
Fn11571(m,l1,gN)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
dx=dw-1
if dx!=0{bd=bd+4
dw=dx
goto cl
}
goto b
b0:di=b+20
dj=8671573
if di==dj{goto cm
}
a4=di
a5=dj
dk=12
cn:gD=int32(*_u8(a,uint32(a4)))
dl=int32(*_u8(a,uint32(gD)+uint32(_consts[18])))
gE=int32(*_u8(a,uint32(a5)))
dm=int32(*_u8(a,uint32(gE)+uint32(_consts[18])))
if dl==dm{goto co
}
a7=dl-dm
J:if a7==0{goto ck
}
gF= *_i32(a,uint32(b)+16)
a8=gF
goto b1
cm:a7=0
goto J
cp:a7=0
goto J
co:a6=1
dn=dk-a6
if dn!=0{a4=a4+a6
a5=a5+a6
dk=dn
goto cn
}
goto cp
b2:bc=0
goto F
cq:bc=0
goto F
b4:bb=1
du=dr-bb
if du!=0{a9=a9+bb
ba=ba+bb
dr=du
goto b3
}
goto cq
H:dG=0
Fn10898(m,dG,2,8922374,dG)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
cg:bh=0
goto I
cr:bh=0
goto I
ci:bg=1
dE=dB-bg
if dE!=0{be=be+bg
bf=bf+bg
dB=dE
goto ch
}
goto cr
cj:g2=0
*_u8(a,uint32(j)+22)=uint8(g2)
g3=28239
*_u16(a,uint32(j)+20)=uint16(g3)
*_i32(a,uint32(j)+16)=2
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=j
goto b
}
func Fn4842(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,o,b,p,f,q,r,s,t,u,g,v,w,x,y int32
var h,z,i,j,A,e,B,C,D,E,F,G,H,I,J,K int32
var L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int32
var as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX int32
var aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd int32
var be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt int32
var bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ int32
var bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ int32
var b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf int32
var cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv int32
var cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL int32
var cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1 int32
var c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de,df,dg,dh int32
var di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du,dv,dw,dx int32
var dy,dz,dA,c,dB,dC,dD,dE,k,d int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
b=o-384
m.G0=b
p=27984056
base.MemoryCopy(m,p,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[36]))=16
*(*int32)(unsafe.Add(a,_consts[37]))=3559
f=0
*(*int32)(unsafe.Add(a,_consts[38]))=f
q=Fn13512(m,f,3560,8723499,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[39]))=q
base.MemoryFill(m,b+8,int32(0),int32(376))
s= *(*int32)(unsafe.Add(a,_consts[40]))
t=m.T0[s].(func(*base.Module,int32,int32,int32)int32)(m,9071600,9,1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+368)=23255536
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=t
g=Fn11595(m,b+8,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[41]))=g
*_i32(a,uint32(g)+292)=3561
base.MemoryFill(m,b+8,int32(0),int32(376))
w= *(*int32)(unsafe.Add(a,_consts[40]))
x=m.T0[w].(func(*base.Module,int32,int32,int32)int32)(m,8716840,18,1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+368)=0
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=x
h= *(*int32)(unsafe.Add(a,_consts[42]))
if h!=0{e=h
goto c
}
z= *(*int32)(unsafe.Add(a,_consts[43]))
i=Fn13251(m,z,8715204,16)
a=m.M
if i!=0{goto e
}
A= *(*int32)(unsafe.Add(a,_consts[44]))
e=A
c:B=Fn11595(m,b+8,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[45]))=B
D= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,D,9174781,24,16781316)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,F,9247207,15,-1001)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,H,9296418,20,-1004)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,J,9263089,21,-1007)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,L,9170168,14,-1002)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,O,9229791,14,-1003)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,Q,9215566,14,-1006)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,S,9187084,21,-1005)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,U,9193086,19,-1008)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11629(m,W,9168392,13,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11629(m,Y,9310246,9,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11629(m,aa,9243922,9,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11629(m,ac,9269049,12,1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11629(m,ae,9282138,13,1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11629(m,ag,9247127,12,1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11629(m,ai,9256544,9,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,ak,9274866,8,2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,am,9191354,12,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,ao,9385396,8,1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,aq,9320969,8,2)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,as,9393193,12,3)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,au,9393157,13,4)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,aw,9407595,12,5)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,ay,9407581,13,6)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,aA,9275440,10,7)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,aC,9223480,11,8)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,aE,9244127,16,9)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,aG,9329200,19,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,aI,9188190,23,1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,aK,9195622,27,6)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,aM,9303475,24,16)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,aO,9274951,18,17)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,aQ,9289519,17,32)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,aS,9219792,17,10)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,aU,9257626,19,18)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,aW,9268327,12,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,aY,9173214,15,1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,a0,9287714,20,4)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,a2,9287218,20,5)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,a4,9181145,19,14)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,a6,9181006,17,15)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,a8,9181595,16,36)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,ba,9181527,16,19)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bc,9181088,16,20)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,be,9181310,16,8)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bg,9210567,17,6)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bi,9193106,24,21)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bk,9205944,20,28)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bm,9170183,24,25)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bo,9169179,11,26)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bq,9205899,14,12)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bs,9170123,14,13)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bu,9240152,11,27)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bw,9222714,22,29)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,by,9319695,26,30)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bA,9209267,25,35)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bC,9192682,24,37)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bE,9208139,11,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bG,9294608,11,1)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bI,9294656,23,2)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bK,9294770,22,3)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bM,9294915,27,4)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bO,9294860,17,5)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bQ,9294963,16,6)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bS,9294980,24,7)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bU,9227385,18,8)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bW,9226311,16,9)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,bY,9226777,16,10)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,b0,9206146,15,12)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,b2,9182654,23,13)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,b4,9316635,13,14)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,b6,9316624,10,15)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,b8,9311284,12,16)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,ca,9319656,16,18)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cc,9209133,15,19)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,ce,9209252,14,20)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cg,9311487,7,21)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,ci,9315452,11,22)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,ck,9290113,9,23)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cm,9197506,8,24)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,co,9254394,8,25)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cq,9241082,9,26)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cs,9195679,20,27)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cu,9314998,17,28)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cw,9318767,19,29)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cy,9318170,21,30)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cA,9181235,11,31)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cC,9316981,12,32)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cE,9318787,20,33)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cG,9257681,25,34)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cI,9319911,22,35)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cK,9170270,20,36)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cM,9206606,21,38)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cO,9228038,15,43)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cQ,9226809,20,44)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
cS= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cS,9315968,14,45)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cU,9207805,15,46)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cW,9243356,18,49)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
cY= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,cY,9294793,29,17)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,c0,9294878,36,11)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,c2,9283270,9,37)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,c4,9283140,15,39)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,c6,9317699,31,47)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c8= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,c8,9294823,36,48)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
da= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,da,9294943,19,-1001)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,dc,9239342,14,1)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
de= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,de,9168372,19,2)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,dg,9243906,15,3)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
di= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,di,9173015,21,4)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,dk,9269030,18,5)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,dm,9166288,18,2)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
do= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,do,9325835,16,1)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,dq,9310203,16,3)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
ds= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,ds,9233425,18,1)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
du= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11628(m,du,9318361,12,2)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
dw= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11629(m,dw,9290222,22,0)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
Fn13406(m,23259456,l1,l0)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
dz=Fn13512(m,0,3635,8723429,l1)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[46]))=dz
c= -128
f:dB= *_i32(a,uint32(c)+uint32(_consts[47]))
if dB==0{goto g
}
dC= *_i32(a,uint32(c)+uint32(_consts[48]))
if dC==0{goto h
}
dD= *_i32(a,uint32(c)+uint32(_consts[49]))
if dD==0{goto i
}
dE= *_i32(a,uint32(c)+uint32(_consts[50]))
if dE==0{goto j
}
k=c+16
if k!=0{c=k
goto f
}
k:m.G0=b+384
return 0
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:j= *_i32(a,uint32(i))
*(*int32)(unsafe.Add(a,_consts[42]))=j
e=j
goto c
b: *_i32(a,uint32(d))=27820124
goto k
g:d=c+27823104
goto b
h:d=c+27823108
goto b
i:d=c+27823112
goto b
j:d=c+27823116
goto b
}
func Fn8793(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var d,hh,b,aJ,de,a3,y,T,U,df,aK,dg,hi,dh,di,hj int32
var hk,am,a4,dj,an,aL,dk,a5,a6,a7,dl,hl,a8,dm,dn,do int32
var a9,ba,dp,g,h,dq,hm,dr,hn,ds,ho,dt,hp,du,hq,dv int32
var hr,dw,hs,dx,ht,bb,dy,dz,dA,bc,bd,dB,dC,dD,dE,H int32
var dF,dG,be,e,f,hu,hv,dH,bf,dI,dJ,dK,hw,hx,i,bg int32
var ao,hy,hz,hA,hB,hC,hD,hE,dL,hF,hG,hH,hI,hJ,hK,hL int32
var hM,dM,hN,hO,hP,hQ,bh,bi,bj,bk,bl,hR,V,bm,dN,bn int32
var z,W,X,dO,aM,dP,hS,dQ,dR,hT,hU,ap,bo,dS,aq,aN int32
var dT,bp,bq,br,dU,hV,bs,dV,dW,dX,bt,bu,dY,j,k,dZ int32
var hW,d0,hX,d1,hY,d2,hZ,d3,h0,d4,h1,d5,h2,d6,h3,bv int32
var d7,d8,d9,bw,bx,ea,eb,ec,ed,I,ee,ef,by,h4,h5,bz int32
var eg,bA,h6,bB,eh,ei,h7,h8,J,h9,ia,ib,ar,bC,ej,ek int32
var K,el,ic,bD,em,id,ie,ig,ih,bE,en,bF,A,Y,Z,eo int32
var aO,ep,ii,eq,er,ij,ik,as,bG,es,at,aP,et,bH,bI,bJ int32
var eu,il,bK,ev,ew,ex,bL,bM,ey,l,n,ez,im,eA,in,eB int32
var io,eC,ip,eD,iq,eE,ir,eF,is,eG,it,bN,eH,eI,eJ,bO int32
var bP,eK,eL,eM,eN,L,eO,eP,bQ,iu,au,bR,eQ,bS,B,aa int32
var ab,eR,aQ,eS,iv,eT,eU,iw,ix,av,bT,eV,aw,aR,eW,bU int32
var bV,bW,eX,iy,bX,eY,eZ,e0,bY,bZ,e1,o,p,e2,iz,e3 int32
var iA,e4,iB,e5,iC,e6,iD,e7,iE,e8,iF,e9,iG,b0,fa,fb int32
var fc,b1,b2,fd,fe,ff,fg,N,fh,fi,b3,iH,ac,fj,b4,fk int32
var iI,b5,fl,iJ,b6,b7,iK,b8,fm,iL,fn,b9,fo,iM,ca,cb int32
var q,cc,cd,fp,iN,iO,fq,iP,aS,fr,iQ,iR,iS,ce,fs,iT int32
var C,ax,ay,cf,iU,cg,iV,iW,iX,iY,ch,ad,iZ,i0,ft,O int32
var P,fu,i1,aT,fv,i2,i3,fw,i4,fx,ci,cj,ck,cl,cm,cn int32
var co,fy,fz,aU,cp,cq,r,cr,i5,i6,fA,i7,fB,aV,i8,i9 int32
var ja,cs,fC,jb,az,aA,aB,fD,D,fE,fF,aC,jc,ct,fG,jd int32
var cu,fH,cv,E,ae,af,fI,aW,fJ,je,fK,fL,jf,jg,aD,cw int32
var fM,aE,aX,fN,cx,cy,cz,fO,jh,cA,fP,fQ,fR,cB,cC,fS int32
var s,t,fT,ji,fU,jj,fV,jk,fW,jl,fX,jm,fY,jn,fZ,jo int32
var f0,jp,cD,f1,f2,f3,cE,cF,f4,f5,f6,f7,Q,f8,f9,cG int32
var jq,ag,jr,js,jt,ju,ga,jv,jw,jx,gb,jy,jz,jA,cH,gc int32
var cI,F,ah,ai,gd,aY,ge,jB,gf,gg,jC,jD,aF,cJ,gh,aG int32
var aZ,gi,cK,cL,cM,gj,jE,cN,gk,gl,gm,cO,cP,gn,u,v int32
var gp,jF,gq,jG,gr,jH,gs,jI,gt,jJ,gu,jK,gv,jL,gw,jM int32
var cQ,gx,gy,gz,cR,cS,gA,gB,gC,gD,R,gE,gF,cT,jN,gG int32
var jO,jP,jQ,jR,gH,jS,jT,jU,cU,gI,cV,jV,cW,gJ,cX,jW int32
var cY,gK,aj,jX,cZ,gL,c0,G,ak,al,gM,a0,gN,jY,gO,gP int32
var jZ,j0,aH,c1,gQ,aI,a1,gR,c2,c3,c4,gS,j1,c5,gT,gU int32
var gV,c6,c7,gW,w,x,gX,j2,gY,j3,gZ,j4,g0,j5,g1,j6 int32
var g2,j7,g3,j8,g4,j9,c8,g5,g6,g7,c9,da,g8,g9,ha,hb int32
var S,hc,hd,db,ka,kb,kc,he,kd,dc,a2,dd,ke,hf,hg,kf int32
var c int32
var kg int64
_,_=hK,i2
d=0
hh=m.G0
b=hh-1104
m.G0=b
aJ=b+80
base.MemoryFill(m,aJ,d,int32(1024))
*_i32(a,uint32(l6)+8)=d
de= -1
if l1==l0{H=de
goto c
}
a3=l1-l2
if a3<=0{H=de
goto c
}
y=l0
T=aJ
U= -1
df=d
B:aK=int32(*_u8(a,uint32(y)))
if 64<=uint32(aK){goto C
}
if aK==0{goto D
}
if T!=aJ{goto E
}
am=aJ
a4=aK
F:dj= -1
an=a4&255
aL=y+1
if l1-aL<=an{H=dj
goto c
}
if b+334-am<=an{H=dj
goto c
}
dk=a4&255
if dk==0{bc=aL
bd=am
goto n
}
a5=an&7
if a5!=0{goto G
}
a9=aL
ba=am
dp=an
H:if uint32(dk)<8{bc=a9
bd=ba
goto n
}
g=a9
h=ba
dq=dp
I:hm=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(h))=uint8(hm)
dr=1
hn=int32(*_u8(a,uint32(g+dr)))
*_u8(a,uint32(h+dr))=uint8(hn)
ds=2
ho=int32(*_u8(a,uint32(g+ds)))
*_u8(a,uint32(h+ds))=uint8(ho)
dt=3
hp=int32(*_u8(a,uint32(g+dt)))
*_u8(a,uint32(h+dt))=uint8(hp)
du=4
hq=int32(*_u8(a,uint32(g+du)))
*_u8(a,uint32(h+du))=uint8(hq)
dv=5
hr=int32(*_u8(a,uint32(g+dv)))
*_u8(a,uint32(h+dv))=uint8(hr)
dw=6
hs=int32(*_u8(a,uint32(g+dw)))
*_u8(a,uint32(h+dw))=uint8(hs)
dx=7
ht=int32(*_u8(a,uint32(g+dx)))
*_u8(a,uint32(h+dx))=uint8(ht)
bb=8
dy=h+bb
dz=g+bb
dA=dq-bb
if dA!=0{g=dz
h=dy
dq=dA
goto I
}
bc=dz
bd=dy
n:dB=bc
dC=bd
dD=U
J:dE=df+2
if dE<a3{y=dB
T=dC
U=dD
df=dE
goto B
}
H= -1
c:be=H
K:if be<0{c=d
goto b
}
e=l0+be
f=e+10
if uint32(l1)<uint32(f){c=d
goto b
}
hu=int32(*_u8(a,uint32(e)+1))
hv=int32(*_u8(a,uint32(e)))
dH=hu|hv<<8
bf= *_i32(a,uint32(e+4))
dI=8
dJ=8
dK=e+dJ
hw=int32(*_u8(a,uint32(dK)+1))
hx=int32(*_u8(a,uint32(dK)))
i=(hw|hx<<(uint(dJ)%32))&65535
if i==0{c=d
goto b
}
bg=f+i
if uint32(l1)<uint32(bg){c=d
goto b
}
if l4==0{goto j
}
ao=dH&65535
if base.B2i32(l3!=255)&base.B2i32(ao!=l3)!=0{goto j
}
hy=Fn13254(m)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
*_i32(a,uint32(l6)+8)=775
*_i32(a,uint32(l6))=hy
Fn11555(m,l6,8455570,4,b+80)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
Fn11555(m,l6,8549002,5,9249839)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
Fn11550(m,l6,8784948,3,base.I64_extend_i32_u(int32(uint32((bf^base.I32_rotr(bf,int32(16)))&-16711936)>>(uint(dI)%32))^base.I32_rotr(bf,dI)))
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
if l5!=0{goto L
}
dL=dH&65535
switch dL-1{case 0:goto M
case 1:bi=f
goto o
case 2,3,6,7,8,9,10,13,16,17,18,19,20,21,22,23,24,25,26,28,29,30,31,33,35,36:goto N
case 4:bh=f
goto p
case 5:goto O
case 11:bj=f
goto q
case 12:goto P
case 14:goto Q
case 15:goto R
case 27:goto S
case 32:goto T
case 34:goto U
case 37:goto V
default:}
if dL==257{goto W
}
N:Fn13803(m,l6)
a=m.M
kb=m.ExcPending
if kb!=0{goto a
}
*_i32(a,uint32(l6)+8)=0
j:c=bg
b:m.G0=b+1104
return c
D:dF=0
*_u8(a,uint32(T))=uint8(dF)
if U<dF{goto X
}
dG=U
Y:be=dG
goto K
C:dg= -1
if y+1==l1{H=dg
goto c
}
hi=int32(*_u8(a,uint32(y)+1))
dh=hi|aK&63<<8
if a3<=dh{H=dg
goto c
}
if U<0{goto Z
}
di=U
aa:dB=l2+dh
dC=T
dD=di
goto J
Z:di=y-l0+2
goto aa
E:hj=46
*_u8(a,uint32(T))=uint8(hj)
hk=int32(*_u8(a,uint32(y)))
am=T+1
a4=hk
goto F
G:a6=aL
a7=am
dl=a5
ab:hl=int32(*_u8(a,uint32(a6)))
*_u8(a,uint32(a7))=uint8(hl)
a8=1
dm=a7+a8
dn=a6+a8
do=dl-a8
if do!=0{a6=dn
a7=dm
dl=do
goto ab
}
a9=dn
ba=dm
dp=an-a5
goto H
X:dG=y-l0+1
goto Y
W:Fn11555(m,l6,8922776,4,9332352)
a=m.M
kc=m.ExcPending
if kc!=0{goto a
}
he=e+11
if uint32(l1)<uint32(he){c=d
goto b
}
kg=int64(*_u8(a,uint32(e)+10))
Fn11550(m,l6,8577833,5,kg)
a=m.M
kd=m.ExcPending
if kd!=0{goto a
}
dc=e+12
if uint32(l1)<uint32(dc){c=d
goto b
}
a2=int32(*_u8(a,uint32(he)))
dd=dc+a2
if uint32(l1)<uint32(dd){c=d
goto b
}
Fn11556(m,l6,8862253,3,dc,a2)
a=m.M
ke=m.ExcPending
if ke!=0{goto a
}
if uint32(i)<uint32(a2+2){c=d
goto b
}
hf=i-a2-2
hg=dd+hf
if uint32(l1)<uint32(hg){c=d
goto b
}
Fn11556(m,l6,8884994,5,dd,hf)
a=m.M
kf=m.ExcPending
if kf==0{c=hg
goto b
}
a:return 0
L:Fn11550(m,l6,8922776,4,base.I64_extend_i32_u(ao))
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
Fn11556(m,l6,9147760,4,f,i)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
goto j
U:gG=e+14
if uint32(l1)<uint32(gG){c=d
goto b
}
Fn11555(m,l6,8922776,4,9223922)
a=m.M
jO=m.ExcPending
if jO!=0{goto a
}
jP=int32(*_u8(a,uint32(f)+1))
jQ=int32(*_u8(a,uint32(f)))
Fn11550(m,l6,8671881,5,base.I64_extend_i32_s(jP|jQ<<8))
a=m.M
jR=m.ExcPending
if jR!=0{goto a
}
gH=e+12
jS=int32(*_u8(a,uint32(gH)+1))
jT=int32(*_u8(a,uint32(gH)))
Fn11550(m,l6,8867671,4,base.I64_extend_i32_s(jS|jT<<8))
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
cU=e+15
if uint32(l1)<uint32(cU){c=d
goto b
}
gI=int32(*_u8(a,uint32(gG)))
cV=cU+gI
if uint32(l1)<uint32(cV){c=d
goto b
}
Fn11556(m,l6,8577833,5,cU,gI)
a=m.M
jV=m.ExcPending
if jV!=0{goto a
}
cW=cV+1
if uint32(l1)<uint32(cW){c=d
goto b
}
gJ=int32(*_u8(a,uint32(cV)))
cX=cW+gJ
if uint32(l1)<uint32(cX){c=d
goto b
}
Fn11556(m,l6,8598251,8,cW,gJ)
a=m.M
jW=m.ExcPending
if jW!=0{goto a
}
cY=cX+1
if uint32(l1)<uint32(cY){c=d
goto b
}
gK=int32(*_u8(a,uint32(cX)))
aj=cY+gK
if uint32(l1)<uint32(aj){c=d
goto b
}
Fn11556(m,l6,8428306,5,cY,gK)
a=m.M
jX=m.ExcPending
if jX!=0{goto a
}
cZ=b+80
gL= -1
if l1==aj{S=gL
goto d
}
c0=l1-l2
if c0<=0{S=gL
goto d
}
G=aj
ak=cZ
al= -1
gM=0
ac:a0=int32(*_u8(a,uint32(G)))
if 64<=uint32(a0){goto ad
}
if a0==0{goto ae
}
if ak!=cZ{goto af
}
aH=cZ
c1=a0
ag:gQ= -1
aI=c1&255
a1=G+1
if l1-a1<=aI{S=gQ
goto d
}
if b+334-aH<=aI{S=gQ
goto d
}
gR=c1&255
if gR==0{c9=a1
da=aH
goto r
}
c2=aI&7
if c2!=0{goto ah
}
c6=a1
c7=aH
gW=aI
ai:if uint32(gR)<8{c9=c6
da=c7
goto r
}
w=c6
x=c7
gX=gW
aj:j2=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(x))=uint8(j2)
gY=1
j3=int32(*_u8(a,uint32(w+gY)))
*_u8(a,uint32(x+gY))=uint8(j3)
gZ=2
j4=int32(*_u8(a,uint32(w+gZ)))
*_u8(a,uint32(x+gZ))=uint8(j4)
g0=3
j5=int32(*_u8(a,uint32(w+g0)))
*_u8(a,uint32(x+g0))=uint8(j5)
g1=4
j6=int32(*_u8(a,uint32(w+g1)))
*_u8(a,uint32(x+g1))=uint8(j6)
g2=5
j7=int32(*_u8(a,uint32(w+g2)))
*_u8(a,uint32(x+g2))=uint8(j7)
g3=6
j8=int32(*_u8(a,uint32(w+g3)))
*_u8(a,uint32(x+g3))=uint8(j8)
g4=7
j9=int32(*_u8(a,uint32(w+g4)))
*_u8(a,uint32(x+g4))=uint8(j9)
c8=8
g5=x+c8
g6=w+c8
g7=gX-c8
if g7!=0{w=g6
x=g5
gX=g7
goto aj
}
c9=g6
da=g5
r:g8=c9
g9=da
ha=al
ak:hb=gM+2
if hb<c0{G=g8
ak=g9
al=ha
gM=hb
goto ac
}
S= -1
d:db=S
al:if db<0{c=d
goto b
}
Fn11555(m,l6,8493277,11,b+80)
a=m.M
ka=m.ExcPending
if ka!=0{goto a
}
c=db+aj
goto b
T:ag=e+16
if uint32(l1)<uint32(ag){c=d
goto b
}
Fn11555(m,l6,8922776,4,9178468)
a=m.M
jr=m.ExcPending
if jr!=0{goto a
}
js=int32(*_u8(a,uint32(f)+1))
jt=int32(*_u8(a,uint32(f)))
Fn11550(m,l6,8814625,3,base.I64_extend_i32_s(js|jt<<8))
a=m.M
ju=m.ExcPending
if ju!=0{goto a
}
ga=e+12
jv=int32(*_u8(a,uint32(ga)+1))
jw=int32(*_u8(a,uint32(ga)))
Fn11550(m,l6,8504183,6,base.I64_extend_i32_s(jv|jw<<8))
a=m.M
jx=m.ExcPending
if jx!=0{goto a
}
gb=e+14
jy=int32(*_u8(a,uint32(gb)+1))
jz=int32(*_u8(a,uint32(gb)))
Fn11550(m,l6,8468567,4,base.I64_extend_i32_s(jy|jz<<8))
a=m.M
jA=m.ExcPending
if jA!=0{goto a
}
cH=b+80
gc= -1
if l1==ag{R=gc
goto e
}
cI=l1-l2
if cI<=0{R=gc
goto e
}
F=ag
ah=cH
ai= -1
gd=0
am:aY=int32(*_u8(a,uint32(F)))
if 64<=uint32(aY){goto an
}
if aY==0{goto ao
}
if ah!=cH{goto ap
}
aF=cH
cJ=aY
aq:gh= -1
aG=cJ&255
aZ=F+1
if l1-aZ<=aG{R=gh
goto e
}
if b+334-aF<=aG{R=gh
goto e
}
gi=cJ&255
if gi==0{cR=aZ
cS=aF
goto s
}
cK=aG&7
if cK!=0{goto ar
}
cO=aZ
cP=aF
gn=aG
as:if uint32(gi)<8{cR=cO
cS=cP
goto s
}
u=cO
v=cP
gp=gn
at:jF=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(v))=uint8(jF)
gq=1
jG=int32(*_u8(a,uint32(u+gq)))
*_u8(a,uint32(v+gq))=uint8(jG)
gr=2
jH=int32(*_u8(a,uint32(u+gr)))
*_u8(a,uint32(v+gr))=uint8(jH)
gs=3
jI=int32(*_u8(a,uint32(u+gs)))
*_u8(a,uint32(v+gs))=uint8(jI)
gt=4
jJ=int32(*_u8(a,uint32(u+gt)))
*_u8(a,uint32(v+gt))=uint8(jJ)
gu=5
jK=int32(*_u8(a,uint32(u+gu)))
*_u8(a,uint32(v+gu))=uint8(jK)
gv=6
jL=int32(*_u8(a,uint32(u+gv)))
*_u8(a,uint32(v+gv))=uint8(jL)
gw=7
jM=int32(*_u8(a,uint32(u+gw)))
*_u8(a,uint32(v+gw))=uint8(jM)
cQ=8
gx=v+cQ
gy=u+cQ
gz=gp-cQ
if gz!=0{u=gy
v=gx
gp=gz
goto at
}
cR=gy
cS=gx
s:gA=cR
gB=cS
gC=ai
au:gD=gd+2
if gD<cI{F=gA
ah=gB
ai=gC
gd=gD
goto am
}
R= -1
e:cT=R
av:if cT<0{c=d
goto b
}
Fn11555(m,l6,8514944,6,b+80)
a=m.M
jN=m.ExcPending
if jN!=0{goto a
}
c=cT+ag
goto b
V:Fn11555(m,l6,8922776,4,9374901)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
ch=e+11
if uint32(l1)<uint32(ch){c=d
goto b
}
ad=int32(*_u8(a,uint32(f)))
Fn11550(m,l6,8762829,7,base.I64_extend_i32_u(ad))
a=m.M
iZ=m.ExcPending
if iZ!=0{goto a
}
if uint32(ad)<16{goto aw
}
i0=58
*_u8(a,uint32(b)+80)=uint8(i0)
ft=1
O=b+80|ft
P=ft
ax:if uint32(ad&15)<9{goto ay
}
fu=int32(*_u8(a,uint32(ch)))
if fu!=0{goto az
}
fw=1
if 15<uint32(ad){goto aA
}
i4=58
*_u8(a,uint32(b+80|P))=uint8(i4)
fx=1
ci=fw
cj=fx
ck=O+fx
t:cl=e+12
cm=ci
cn=cj
co=ck
aB:if uint32(ad)<=119{goto aC
}
D=cl
fE=cm
fF=cn
aC=co
aD:if fF==0{ct=aC
goto u
}
if fE==0{ct=aC
goto u
}
jc=58
*_u8(a,uint32(aC))=uint8(jc)
ct=aC+1
u:fG=0
*_u8(a,uint32(ct))=uint8(fG)
Fn11555(m,l6,9374159,4,b+80)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
if uint32(bg)<=uint32(D){goto aE
}
cu=b+80
fH= -1
if l1==D{Q=fH
goto f
}
cv=l1-l2
if cv<=0{Q=fH
goto f
}
E=D
ae=cu
af= -1
fI=0
aF:aW=int32(*_u8(a,uint32(E)))
if 64<=uint32(aW){goto aG
}
if aW==0{goto aH
}
if ae!=cu{goto aI
}
aD=cu
cw=aW
aJ:fM= -1
aE=cw&255
aX=E+1
if l1-aX<=aE{Q=fM
goto f
}
if b+334-aD<=aE{Q=fM
goto f
}
fN=cw&255
if fN==0{cE=aX
cF=aD
goto v
}
cx=aE&7
if cx!=0{goto aK
}
cB=aX
cC=aD
fS=aE
aL:if uint32(fN)<8{cE=cB
cF=cC
goto v
}
s=cB
t=cC
fT=fS
aM:ji=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(t))=uint8(ji)
fU=1
jj=int32(*_u8(a,uint32(s+fU)))
*_u8(a,uint32(t+fU))=uint8(jj)
fV=2
jk=int32(*_u8(a,uint32(s+fV)))
*_u8(a,uint32(t+fV))=uint8(jk)
fW=3
jl=int32(*_u8(a,uint32(s+fW)))
*_u8(a,uint32(t+fW))=uint8(jl)
fX=4
jm=int32(*_u8(a,uint32(s+fX)))
*_u8(a,uint32(t+fX))=uint8(jm)
fY=5
jn=int32(*_u8(a,uint32(s+fY)))
*_u8(a,uint32(t+fY))=uint8(jn)
fZ=6
jo=int32(*_u8(a,uint32(s+fZ)))
*_u8(a,uint32(t+fZ))=uint8(jo)
f0=7
jp=int32(*_u8(a,uint32(s+f0)))
*_u8(a,uint32(t+f0))=uint8(jp)
cD=8
f1=t+cD
f2=s+cD
f3=fT-cD
if f3!=0{s=f2
t=f1
fT=f3
goto aM
}
cE=f2
cF=f1
v:f4=cE
f5=cF
f6=af
aN:f7=fI+2
if f7<cv{E=f4
ae=f5
af=f6
fI=f7
goto aF
}
Q= -1
f:cG=Q
aO:if cG<0{c=fG
goto b
}
Fn11555(m,l6,8749770,5,b+80)
a=m.M
jq=m.ExcPending
if jq!=0{goto a
}
c=cG+D
goto b
S:if uint32(l1)<uint32(e+26){c=d
goto b
}
ca=0
cb=ca
q=b+80
cc=ca
cd=ca
aP:fp=cb+f
iN=int32(*_u8(a,uint32(fp)+1))
iO=int32(*_u8(a,uint32(fp)))
fq=(iN|iO<<8)&65535
if fq!=0{goto aQ
}
if cd==0{goto aR
}
fs=1
if cc!=0{goto aS
}
iT=12346
*_u16(a,uint32(q))=uint16(iT)
C=q+2
ax=0
ay=fs
k:cf=cb+2
if cf!=16{cb=cf
q=C
cc=ax
cd=ay
goto aP
}
if ay==0{cg=C
goto w
}
if ax==0{cg=C
goto w
}
iU=58
*_u8(a,uint32(C))=uint8(iU)
cg=C+1
w:iV=0
*_u8(a,uint32(cg))=uint8(iV)
Fn11555(m,l6,8922776,4,9332367)
a=m.M
iW=m.ExcPending
if iW!=0{goto a
}
Fn11555(m,l6,9374159,4,b+80)
a=m.M
iX=m.ExcPending
if iX!=0{goto a
}
c=cf+f
goto b
O:Fn11555(m,l6,8922776,4,9328998)
a=m.M
ih=m.ExcPending
if ih!=0{goto a
}
bE=b+80
en= -1
if l1==f{L=en
goto g
}
bF=l1-l2
if bF<=0{L=en
goto g
}
A=f
Y=bE
Z= -1
eo=0
aT:aO=int32(*_u8(a,uint32(A)))
if 64<=uint32(aO){goto aU
}
if aO==0{goto aV
}
if Y!=bE{goto aW
}
as=bE
bG=aO
aX:es= -1
at=bG&255
aP=A+1
if l1-aP<=at{L=es
goto g
}
if b+334-as<=at{L=es
goto g
}
et=bG&255
if et==0{bO=aP
bP=as
goto x
}
bH=at&7
if bH!=0{goto aY
}
bL=aP
bM=as
ey=at
aZ:if uint32(et)<8{bO=bL
bP=bM
goto x
}
l=bL
n=bM
ez=ey
a0:im=int32(*_u8(a,uint32(l)))
*_u8(a,uint32(n))=uint8(im)
eA=1
in=int32(*_u8(a,uint32(l+eA)))
*_u8(a,uint32(n+eA))=uint8(in)
eB=2
io=int32(*_u8(a,uint32(l+eB)))
*_u8(a,uint32(n+eB))=uint8(io)
eC=3
ip=int32(*_u8(a,uint32(l+eC)))
*_u8(a,uint32(n+eC))=uint8(ip)
eD=4
iq=int32(*_u8(a,uint32(l+eD)))
*_u8(a,uint32(n+eD))=uint8(iq)
eE=5
ir=int32(*_u8(a,uint32(l+eE)))
*_u8(a,uint32(n+eE))=uint8(ir)
eF=6
is=int32(*_u8(a,uint32(l+eF)))
*_u8(a,uint32(n+eF))=uint8(is)
eG=7
it=int32(*_u8(a,uint32(l+eG)))
*_u8(a,uint32(n+eG))=uint8(it)
bN=8
eH=n+bN
eI=l+bN
eJ=ez-bN
if eJ!=0{l=eI
n=eH
ez=eJ
goto a0
}
bO=eI
bP=eH
x:eK=bO
eL=bP
eM=Z
a1:eN=eo+2
if eN<bF{A=eK
Y=eL
Z=eM
eo=eN
goto aT
}
L= -1
g:bQ=L
a2:if bQ<0{c=d
goto b
}
Fn11555(m,l6,8934144,5,b+80)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
au=bQ+f
bR=b+80
eQ= -1
if l1==au{N=eQ
goto h
}
bS=l1-l2
if bS<=0{N=eQ
goto h
}
B=au
aa=bR
ab= -1
eR=0
a3:aQ=int32(*_u8(a,uint32(B)))
if 64<=uint32(aQ){goto a4
}
if aQ==0{goto a5
}
if aa!=bR{goto a6
}
av=bR
bT=aQ
a7:eV= -1
aw=bT&255
aR=B+1
if l1-aR<=aw{N=eV
goto h
}
if b+334-av<=aw{N=eV
goto h
}
eW=bT&255
if eW==0{b1=aR
b2=av
goto y
}
bU=aw&7
if bU!=0{goto a8
}
bY=aR
bZ=av
e1=aw
a9:if uint32(eW)<8{b1=bY
b2=bZ
goto y
}
o=bY
p=bZ
e2=e1
ba:iz=int32(*_u8(a,uint32(o)))
*_u8(a,uint32(p))=uint8(iz)
e3=1
iA=int32(*_u8(a,uint32(o+e3)))
*_u8(a,uint32(p+e3))=uint8(iA)
e4=2
iB=int32(*_u8(a,uint32(o+e4)))
*_u8(a,uint32(p+e4))=uint8(iB)
e5=3
iC=int32(*_u8(a,uint32(o+e5)))
*_u8(a,uint32(p+e5))=uint8(iC)
e6=4
iD=int32(*_u8(a,uint32(o+e6)))
*_u8(a,uint32(p+e6))=uint8(iD)
e7=5
iE=int32(*_u8(a,uint32(o+e7)))
*_u8(a,uint32(p+e7))=uint8(iE)
e8=6
iF=int32(*_u8(a,uint32(o+e8)))
*_u8(a,uint32(p+e8))=uint8(iF)
e9=7
iG=int32(*_u8(a,uint32(o+e9)))
*_u8(a,uint32(p+e9))=uint8(iG)
b0=8
fa=p+b0
fb=o+b0
fc=e2-b0
if fc!=0{o=fb
p=fa
e2=fc
goto ba
}
b1=fb
b2=fa
y:fd=b1
fe=b2
ff=ab
bb:fg=eR+2
if fg<bS{B=fd
aa=fe
ab=ff
eR=fg
goto a3
}
N= -1
h:b3=N
bc:if b3<0{c=d
goto b
}
Fn11555(m,l6,8934099,5,b+80)
a=m.M
iH=m.ExcPending
if iH!=0{goto a
}
ac=au+b3
fj=ac+20
if uint32(l1)<uint32(fj){c=d
goto b
}
b4= *_i32(a,uint32(ac))
fk=8
Fn11550(m,l6,8804147,6,base.I64_extend_i32_s(int32(uint32((b4^base.I32_rotr(b4,int32(16)))&-16711936)>>(uint(fk)%32))^base.I32_rotr(b4,fk)))
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
b5= *_i32(a,uint32(ac+4))
fl=8
Fn11550(m,l6,8829207,7,base.I64_extend_i32_s(int32(uint32((b5^base.I32_rotr(b5,int32(16)))&-16711936)>>(uint(fl)%32))^base.I32_rotr(b5,fl)))
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
b6=8
b7= *_i32(a,uint32(ac+b6))
Fn11550(m,l6,8399770,5,base.I64_extend_i32_s(int32(uint32((b7^base.I32_rotr(b7,int32(16)))&-16711936)>>(uint(b6)%32))^base.I32_rotr(b7,b6)))
a=m.M
iK=m.ExcPending
if iK!=0{goto a
}
b8= *_i32(a,uint32(ac+12))
fm=8
Fn11550(m,l6,8913405,6,base.I64_extend_i32_s(int32(uint32((b8^base.I32_rotr(b8,int32(16)))&-16711936)>>(uint(fm)%32))^base.I32_rotr(b8,fm)))
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
fn=16
b9= *_i32(a,uint32(ac+fn))
fo=8
Fn11550(m,l6,8784940,11,base.I64_extend_i32_s(int32(uint32((b9^base.I32_rotr(b9,fn))&-16711936)>>(uint(fo)%32))^base.I32_rotr(b9,fo)))
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
c=fj
goto b
R:Fn11555(m,l6,8922776,4,9180208)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
J=Fn11462(m,(i+28)&131064)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
*_i32(a,uint32(J)+16)=i
*_i64(a,uint32(J)+8)=0
*_i64(a,uint32(J))=94489280513
ia=Fn13254(m)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
*_i32(a,uint32(b)+72)=775
*_i32(a,uint32(b)+64)=ia
ar=0
bC=d
bd:ej=ar+f
ek=int32(*_u8(a,uint32(ej)))
if ek+ar<i{goto be
}
K=i+(ar^ -1)
bf:if K!=0{goto bg
}
bh:bD=K+bC
em=K+ar+1
if em<i{ar=em
bC=bD
goto bd
}
id=0
*_u8(a,uint32(J+bD+20))=uint8(id)
*_i32(a,uint32(J)+16)=bD
Fn11554(m,l6,8447893,3,J)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
Fn11557(m,l6,8595213,7,b- -64)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
goto j
P:Fn11555(m,l6,8922776,4,9242106)
a=m.M
h5=m.ExcPending
if h5!=0{goto a
}
bz=e+11
if uint32(l1)<uint32(bz){c=d
goto b
}
eg=int32(*_u8(a,uint32(f)))
bA=bz+eg
if uint32(l1)<uint32(bA){c=d
goto b
}
Fn11556(m,l6,8441651,3,bz,eg)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
bB=bA+1
if uint32(l1)<uint32(bB){c=d
goto b
}
eh=int32(*_u8(a,uint32(bA)))
ei=bB+eh
if uint32(l1)<uint32(ei){c=d
goto b
}
Fn11556(m,l6,8560693,2,bB,eh)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
c=ei
goto b
z:bm=b+80
dN= -1
if l1==V{I=dN
goto i
}
bn=l1-l2
if bn<=0{I=dN
goto i
}
z=V
W=bm
X= -1
dO=0
bi:aM=int32(*_u8(a,uint32(z)))
if 64<=uint32(aM){goto bj
}
if aM==0{goto bk
}
if W!=bm{goto bl
}
ap=bm
bo=aM
bm:dS= -1
aq=bo&255
aN=z+1
if l1-aN<=aq{I=dS
goto i
}
if b+334-ap<=aq{I=dS
goto i
}
dT=bo&255
if dT==0{bw=aN
bx=ap
goto A
}
bp=aq&7
if bp!=0{goto bn
}
bt=aN
bu=ap
dY=aq
bo:if uint32(dT)<8{bw=bt
bx=bu
goto A
}
j=bt
k=bu
dZ=dY
bp:hW=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(k))=uint8(hW)
d0=1
hX=int32(*_u8(a,uint32(j+d0)))
*_u8(a,uint32(k+d0))=uint8(hX)
d1=2
hY=int32(*_u8(a,uint32(j+d1)))
*_u8(a,uint32(k+d1))=uint8(hY)
d2=3
hZ=int32(*_u8(a,uint32(j+d2)))
*_u8(a,uint32(k+d2))=uint8(hZ)
d3=4
h0=int32(*_u8(a,uint32(j+d3)))
*_u8(a,uint32(k+d3))=uint8(h0)
d4=5
h1=int32(*_u8(a,uint32(j+d4)))
*_u8(a,uint32(k+d4))=uint8(h1)
d5=6
h2=int32(*_u8(a,uint32(j+d5)))
*_u8(a,uint32(k+d5))=uint8(h2)
d6=7
h3=int32(*_u8(a,uint32(j+d6)))
*_u8(a,uint32(k+d6))=uint8(h3)
bv=8
d7=k+bv
d8=j+bv
d9=dZ-bv
if d9!=0{j=d8
k=d7
dZ=d9
goto bp
}
bw=d8
bx=d7
A:ea=bw
eb=bx
ec=X
bq:ed=dO+2
if ed<bn{z=ea
W=eb
X=ec
dO=ed
goto bi
}
I= -1
i:by=I
br:if by<0{c=d
goto b
}
Fn11555(m,l6,8514944,6,b+80)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
c=by+V
goto b
l:Fn11555(m,l6,8922776,4,bl)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
V=bk
goto z
q:if ao!=12{V=bj
goto z
}
bk=bj
bl=9223924
goto l
o:if ao!=2{bj=bi
goto q
}
bk=bi
bl=9212304
goto l
p:if ao!=5{bi=bh
goto o
}
bk=bh
bl=9301521
goto l
Q:dM=e+12
if uint32(l1)<uint32(dM){c=d
goto b
}
Fn11555(m,l6,8922776,4,9174106)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
hO=int32(*_u8(a,uint32(f)+1))
hP=int32(*_u8(a,uint32(f)))
Fn11550(m,l6,8814625,3,base.I64_extend_i32_s(hO|hP<<8))
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
bh=dM
goto p
M:if uint32(l1)<uint32(e+14){c=d
goto b
}
Fn11555(m,l6,8922776,4,9332724)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
hG=int32(*_u8(a,uint32(e)+10))
hH=int32(*_u8(a,uint32(e)+11))
hI=int32(*_u8(a,uint32(e)+12))
hJ=int32(*_u8(a,uint32(e)+13))
*_i32(a,uint32(b)+12)=hJ
*_i32(a,uint32(b)+8)=hI
*_i32(a,uint32(b)+4)=hH
*_i32(a,uint32(b))=hG
hK=Fn11088(m,b+80,1024,9095146,b)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
Fn11555(m,l6,8693332,2,b+80)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
goto j
bk:ee=0
*_u8(a,uint32(W))=uint8(ee)
if X<ee{goto bs
}
ef=X
bt:by=ef
goto br
bj:dP= -1
if z+1==l1{I=dP
goto i
}
hS=int32(*_u8(a,uint32(z)+1))
dQ=hS|aM&63<<8
if bn<=dQ{I=dP
goto i
}
if X<0{goto bu
}
dR=X
bv:ea=l2+dQ
eb=W
ec=dR
goto bq
bu:dR=z-V+2
goto bv
bl:hT=46
*_u8(a,uint32(W))=uint8(hT)
hU=int32(*_u8(a,uint32(z)))
ap=W+1
bo=hU
goto bm
bn:bq=aN
br=ap
dU=bp
bw:hV=int32(*_u8(a,uint32(bq)))
*_u8(a,uint32(br))=uint8(hV)
bs=1
dV=br+bs
dW=bq+bs
dX=dU-bs
if dX!=0{bq=dW
br=dV
dU=dX
goto bw
}
bt=dW
bu=dV
dY=aq-bp
goto bo
bs:ef=z-V+1
goto bt
be:K=ek
goto bf
bg:el=ej+1
if K!=0{goto bx
}
by:Fn11572(m,b- -64,el,K)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
goto bh
bx:base.MemoryCopy(m,J+20+bC,el,K)
goto by
aV:eO=0
*_u8(a,uint32(Y))=uint8(eO)
if Z<eO{goto bz
}
eP=Z
bA:bQ=eP
goto a2
aU:ep= -1
if A+1==l1{L=ep
goto g
}
ii=int32(*_u8(a,uint32(A)+1))
eq=ii|aO&63<<8
if bF<=eq{L=ep
goto g
}
if Z<0{goto bB
}
er=Z
bC:eK=l2+eq
eL=Y
eM=er
goto a1
bB:er=A-f+2
goto bC
aW:ij=46
*_u8(a,uint32(Y))=uint8(ij)
ik=int32(*_u8(a,uint32(A)))
as=Y+1
bG=ik
goto aX
aY:bI=aP
bJ=as
eu=bH
bD:il=int32(*_u8(a,uint32(bI)))
*_u8(a,uint32(bJ))=uint8(il)
bK=1
ev=bJ+bK
ew=bI+bK
ex=eu-bK
if ex!=0{bI=ew
bJ=ev
eu=ex
goto bD
}
bL=ew
bM=ev
ey=at-bH
goto aZ
bz:eP=A-f+1
goto bA
a5:fh=0
*_u8(a,uint32(aa))=uint8(fh)
if ab<fh{goto bE
}
fi=ab
bF:b3=fi
goto bc
a4:eS= -1
if B+1==l1{N=eS
goto h
}
iv=int32(*_u8(a,uint32(B)+1))
eT=iv|aQ&63<<8
if bS<=eT{N=eS
goto h
}
if ab<0{goto bG
}
eU=ab
bH:fd=l2+eT
fe=aa
ff=eU
goto bb
bG:eU=B-au+2
goto bH
a6:iw=46
*_u8(a,uint32(aa))=uint8(iw)
ix=int32(*_u8(a,uint32(B)))
av=aa+1
bT=ix
goto a7
a8:bV=aR
bW=av
eX=bU
bI:iy=int32(*_u8(a,uint32(bV)))
*_u8(a,uint32(bW))=uint8(iy)
bX=1
eY=bW+bX
eZ=bV+bX
e0=eX-bX
if e0!=0{bV=eZ
bW=eY
eX=e0
goto bI
}
bY=eZ
bZ=eY
e1=aw-bU
goto a9
bE:fi=B-au+1
goto bF
aQ:if uint32(b+80)<uint32(q){goto bJ
}
aS=q
fr=cc
bK: *_i32(a,uint32(b)+16)=fq
iQ=Fn11088(m,aS,b+1104-aS,8433090,b+16)
a=m.M
iR=m.ExcPending
if iR!=0{goto a
}
C=iQ+aS
ax=fr
ay=cd
goto k
bJ:iP=58
*_u8(a,uint32(q))=uint8(iP)
aS=q+1
fr=0
goto bK
aR:iS=58
*_u8(a,uint32(q))=uint8(iS)
ce=1
C=q+ce
ax=ce
ay=ce
goto k
aS:C=q
ax=1
ay=fs
goto k
aw:O=b+80
P=0
goto ax
ay:cl=ch
cm=P
cn=P
co=O
goto aB
az:if uint32(O)<=uint32(b+80){goto bL
}
i1=58
*_u8(a,uint32(b+80|P))=uint8(i1)
aT=O+1
fv=0
bM: *_i32(a,uint32(b)+48)=fu
i2=Fn11088(m,aT,b-aT+1104,8433090,b+48)
a=m.M
i3=m.ExcPending
if i3!=0{goto a
}
ci=fv
cj=P
ck=aT
goto t
bL:aT=O
fv=P
goto bM
aA:ci=fw
cj=1
ck=O
goto t
aC:fy=8
fz=int32(uint32(ad+fy)>>4)-fy
aU=cl
cp=cm
cq=cn
r=co
bN:cr=aU+2
if uint32(l1)<uint32(cr){goto bO
}
i5=int32(*_u8(a,uint32(aU)+1))
i6=int32(*_u8(a,uint32(aU)))
fA=(i5|i6<<8)&65535
if fA!=0{goto bP
}
if cq==0{goto bQ
}
fC=1
if cp!=0{goto bR
}
jb=12346
*_u16(a,uint32(r))=uint16(jb)
az=0
aA=fC
aB=r+2
m:fD=fz+1
if fD!=0{fz=fD
aU=cr
cp=az
cq=aA
r=aB
goto bN
}
D=cr
fE=az
fF=aA
aC=aB
goto aD
bO:c=0
goto b
bP:if uint32(b+80)<uint32(r){goto bS
}
fB=cp
aV=r
bT: *_i32(a,uint32(b)+32)=fA
i8=Fn11088(m,aV,b+1104-aV,8433090,b+32)
a=m.M
i9=m.ExcPending
if i9!=0{goto a
}
az=fB
aA=cq
aB=i8+aV
goto m
bS:i7=58
*_u8(a,uint32(r))=uint8(i7)
fB=0
aV=r+1
goto bT
bQ:ja=58
*_u8(a,uint32(r))=uint8(ja)
cs=1
az=cs
aA=cs
aB=r+cs
goto m
bR:az=1
aA=fC
aB=r
goto m
aE:c=D
goto b
aH:f8=0
*_u8(a,uint32(ae))=uint8(f8)
if af<f8{goto bU
}
f9=af
bV:cG=f9
goto aO
aG:fJ= -1
if E+1==l1{Q=fJ
goto f
}
je=int32(*_u8(a,uint32(E)+1))
fK=je|aW&63<<8
if cv<=fK{Q=fJ
goto f
}
if af<0{goto bW
}
fL=af
bX:f4=l2+fK
f5=ae
f6=fL
goto aN
bW:fL=E-D+2
goto bX
aI:jf=46
*_u8(a,uint32(ae))=uint8(jf)
jg=int32(*_u8(a,uint32(E)))
aD=ae+1
cw=jg
goto aJ
aK:cy=aX
cz=aD
fO=cx
bY:jh=int32(*_u8(a,uint32(cy)))
*_u8(a,uint32(cz))=uint8(jh)
cA=1
fP=cz+cA
fQ=cy+cA
fR=fO-cA
if fR!=0{cy=fQ
cz=fP
fO=fR
goto bY
}
cB=fQ
cC=fP
fS=aE-cx
goto aL
bU:f9=E-D+1
goto bV
ao:gE=0
*_u8(a,uint32(ah))=uint8(gE)
if ai<gE{goto bZ
}
gF=ai
b0:cT=gF
goto av
an:ge= -1
if F+1==l1{R=ge
goto e
}
jB=int32(*_u8(a,uint32(F)+1))
gf=jB|aY&63<<8
if cI<=gf{R=ge
goto e
}
if ai<0{goto b1
}
gg=ai
b2:gA=l2+gf
gB=ah
gC=gg
goto au
b1:gg=F-ag+2
goto b2
ap:jC=46
*_u8(a,uint32(ah))=uint8(jC)
jD=int32(*_u8(a,uint32(F)))
aF=ah+1
cJ=jD
goto aq
ar:cL=aZ
cM=aF
gj=cK
b3:jE=int32(*_u8(a,uint32(cL)))
*_u8(a,uint32(cM))=uint8(jE)
cN=1
gk=cM+cN
gl=cL+cN
gm=gj-cN
if gm!=0{cL=gl
cM=gk
gj=gm
goto b3
}
cO=gl
cP=gk
gn=aG-cK
goto as
bZ:gF=F-ag+1
goto b0
ae:hc=0
*_u8(a,uint32(ak))=uint8(hc)
if al<hc{goto b4
}
hd=al
b5:db=hd
goto al
ad:gN= -1
if G+1==l1{S=gN
goto d
}
jY=int32(*_u8(a,uint32(G)+1))
gO=jY|a0&63<<8
if c0<=gO{S=gN
goto d
}
if al<0{goto b6
}
gP=al
b7:g8=l2+gO
g9=ak
ha=gP
goto ak
b6:gP=G-aj+2
goto b7
af:jZ=46
*_u8(a,uint32(ak))=uint8(jZ)
j0=int32(*_u8(a,uint32(G)))
aH=ak+1
c1=j0
goto ag
ah:c3=a1
c4=aH
gS=c2
b8:j1=int32(*_u8(a,uint32(c3)))
*_u8(a,uint32(c4))=uint8(j1)
c5=1
gT=c4+c5
gU=c3+c5
gV=gS-c5
if gV!=0{c3=gU
c4=gT
gS=gV
goto b8
}
c6=gU
c7=gT
gW=aI-c2
goto ai
b4:hd=G-aj+1
goto b5
}
func Fn9790(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Q,bF,i,ar,c,as,at,au,bG,F,av,bH,bI,bJ,R,aw int32
var bK,S,T,bL,l,bM,x,ax,bN,bO,bP,U,ay,bQ,G,bR int32
var az,bS,bT,bU,V,aA,W,X,aB,Y,aC,bV,Z,bW,aa,ab int32
var bX,H,I,bY,d,bZ,J,y,b0,k,aD,r,z,aE,aF,aG int32
var b1,ac,b2,aH,aI,b3,b4,b5,aJ,aK,aL,b6,b7,b8,b9,ca int32
var cb,cc,aM,aN,ad,aO,cd,ce,cf,aP,aQ,n,o,A,cg,aR int32
var ae,aS,ch,aT,aU,e,aV,aW,f,ci,j,aX,cj,ck,cl,aY int32
var aZ,cm,s,cn,af,a0,K,co,cp,cq,cr,cs,a1,a2,a3,ag int32
var ct,t,a4,ah,cu,a5,g,a6,cv,p,cw,a7,a8,ai,cx,cy int32
var cz,a9,ba,h,cA,cB,bb,cC,cD,cE,aj,bc,cF,cG,bd,B int32
var be,u,C,cH,bf,v,ak,q,cI,bg,bh,al,bi,cJ,cK,cL int32
var am,an,L,bj,cM,cN,D,cO,bk,bl,bm,ao,bn,cP,bo,bp int32
var bq,cQ,br,cR,bs,N,bt,ap,cS,bu,cT,bv,bw,cU,O,bx int32
var by,bz,cV,bA,cW,w,cX,cY,bB,cZ,bC,P,bD,aq,c0,E int32
var bE,c1,c2,b int32
Q=0
bF=m.G0
i=bF-16
m.G0=i
if l0|l3!=0{goto t
}
ar=Q
u:if ar==0{goto v
}
if l2<=0{goto w
}
c=l2-1
if l0==0{goto x
}
bK=0
*_u8(a,uint32(l0))=uint8(bK)
S= *_i32(a,uint32(l1))
if S!=0{goto y
}
x=Q
z:if l1==0{goto A
}
ax=1
bN= *_i32(a,uint32(l1)+16)
if bN!=0{U=ax
goto k
}
bO= *_i32(a,uint32(l1)+24)
if bO!=0{U=ax
goto k
}
bP= *_i32(a,uint32(l1)+28)
U=base.B2i32(bP!=0)
k:ay=U
B:if ay!=0{goto C
}
h=x
e:cA= *_i32(a,uint32(l1)+72)
if cA==0{goto D
}
E:if l0!=0{goto F
}
bd= *_i32(a,uint32(l3))
if bd==2147483647{goto G
}
*_i32(a,uint32(l3))=bd+1
B=h
i:be= *_i32(a,uint32(l1)+48)
if be!=0{goto H
}
L=B
I:bj= *_i32(a,uint32(l1)+56)
if bj==0{goto J
}
if l0!=0{D=L
goto l
}
bl=bj
K:bm=4
ao= *_i32(a,uint32(l3))
if ao==2147483647{b=bm
goto a
}
bn=ao+1
*_i32(a,uint32(l3))=bn
cP= *_i32(a,uint32(l1)+60)
bo=cP-bl
if uint32(2147483646-ao)<uint32(bo){b=bm
goto a
}
bp=bo+bn
*_i32(a,uint32(l3))=bp
bq= *_i32(a,uint32(l1)+64)
if bq!=0{O=bp
bx=bq
goto m
}
b=0
a:m.G0=i+16
return b
t:ar=l1
goto u
v:b=2
goto a
w:b=4
goto a
L:c2=0
*_u8(a,uint32(l0))=uint8(c2)
b=ab
goto a
M:c1=0
*_u8(a,uint32(l0))=uint8(c1)
b=ab
goto a
h:bZ= *_i32(a,uint32(l1)+24)
if bZ!=0{goto N
}
cd= *_i32(a,uint32(l1)+28)
if cd!=0{goto O
}
aZ= *_i32(a,uint32(l1)+32)
if aZ!=0{goto P
}
ag= *_i32(a,uint32(l1)+16)
if ag==0{g=d
goto d
}
ct= *_i32(a,uint32(l1)+20)
t=ct-ag
if l0!=0{goto Q
}
a5= *_i32(a,uint32(l3))
if uint32(a5^2147483647)<uint32(t){goto R
}
*_i32(a,uint32(l3))=t+a5
g=d
d:a6= *_i32(a,uint32(l1)+40)
if a6==0{h=g
goto e
}
cv= *_i32(a,uint32(l1)+44)
p=cv-a6
if l0!=0{goto S
}
a9=4
if 2147483646<uint32(p){b=a9
goto a
}
ba= *_i32(a,uint32(l3))
if uint32(ba^2147483647)<=uint32(p){b=a9
goto a
}
*_i32(a,uint32(l3))=p+ba+1
h=g
goto e
T:bW=12079
*_u16(a,uint32(l0+x))=uint16(bW)
aa= *_i32(a,uint32(l1)+8)
if aa==0{d=G
goto h
}
ab=4
bX= *_i32(a,uint32(l1)+12)
H=bX-aa
if uint32(2147483645-x)<uint32(H){b=ab
goto a
}
I=G+H
if uint32(c)<uint32(I){goto L
}
if H!=0{goto U
}
V:if uint32(c)<=uint32(I){goto M
}
bY=64
*_u8(a,uint32(l0+I))=uint8(bY)
d=I+1
goto h
n:W=4
X= *_i32(a,uint32(l3))
if X&-2==2147483646{b=W
goto a
}
aB=X+2
*_i32(a,uint32(l3))=aB
Y=0
aC= *_i32(a,uint32(l1)+8)
if aC==Y{d=Y
goto h
}
bV= *_i32(a,uint32(l1)+12)
Z=bV-aC
if 2147483646<uint32(Z){b=W
goto a
}
if uint32(2147483645-X)<=uint32(Z){b=W
goto a
}
*_i32(a,uint32(l3))=Z+aB+1
d=Y
goto h
W:if l1==0{goto X
}
az=1
bS= *_i32(a,uint32(l1)+16)
if bS!=0{V=az
goto o
}
bT= *_i32(a,uint32(l1)+24)
if bT!=0{V=az
goto o
}
bU= *_i32(a,uint32(l1)+28)
V=base.B2i32(bU!=0)
o:aA=V
Y:if aA==0{h=Q
goto e
}
goto n
x:as=0
*_i32(a,uint32(l3))=as
at= *_i32(a,uint32(l1))
if at==as{goto W
}
au=4
bG= *_i32(a,uint32(l1)+4)
F=bG-at
if F<0{b=au
goto a
}
*_i32(a,uint32(l3))=F
if F==2147483647{b=au
goto a
}
*_i32(a,uint32(l3))=F+1
if l1==0{goto Z
}
av=1
bH= *_i32(a,uint32(l1)+16)
if bH!=0{R=av
goto p
}
bI= *_i32(a,uint32(l1)+24)
if bI!=0{R=av
goto p
}
bJ= *_i32(a,uint32(l1)+28)
R=base.B2i32(bJ!=0)
p:aw=R
aa:if aw!=0{goto n
}
h=0
goto e
Z:aw=0
goto aa
C:G=x+2
if uint32(G)<uint32(l2){goto T
}
bR=0
*_u8(a,uint32(l0))=uint8(bR)
b=4
goto a
ab:bQ=0
*_u8(a,uint32(l0))=uint8(bQ)
b=T
goto a
y:T=4
bL= *_i32(a,uint32(l1)+4)
l=bL-S
if l<0{b=T
goto a
}
if uint32(c)<uint32(l){b=T
goto a
}
if l!=0{goto ac
}
ad:if uint32(c)<=uint32(l){goto ab
}
bM=58
*_u8(a,uint32(l0+l))=uint8(bM)
x=l+1
goto z
ac:base.MemoryCopy(m,l0,S,l)
goto ad
A:ay=0
goto B
X:aA=0
goto Y
U:base.MemoryCopy(m,l0+G,aa,H)
goto V
N:J=d
y=0
ae:b0= *_i32(a,uint32(l1)+24)
k=int32(*_u8(a,uint32(b0+y)))
if 9<uint32(k){goto af
}
aD=1
ag:if 99<uint32(k){goto ah
}
r=aD
ai:if l0!=0{goto aj
}
aM=r+base.B2i32(y!=3)
aN= *_i32(a,uint32(l3))
if uint32(aN^2147483647)<uint32(aM){goto ak
}
*_i32(a,uint32(l3))=aM+aN
ad=J
al:aO=y+1
if aO!=4{J=ad
y=aO
goto ae
}
g=ad
goto d
af:aD=2
goto ag
ah:r=3
goto ai
aj:z=J+r
if z<l2{goto am
}
ca=0
*_u8(a,uint32(l0))=uint8(ca)
b=4
goto a
an:if z<c{goto ao
}
cc=0
*_u8(a,uint32(l0))=uint8(cc)
b=4
goto a
am:if 100<=uint32(k){goto ap
}
if 10<=uint32(k){goto aq
}
b8=k|48
*_u8(a,uint32(i)+12)=uint8(b8)
q:b9=0
*_u8(a,uint32(i+12+r))=uint8(b9)
if r!=0{goto ar
}
as:if y!=3{goto an
}
g=z
goto d
ap:aE=255
aF=k&aE
aG=10
b1=base.I32_rem_u_s(aF,aG)
ac=48
b2=b1|ac
*_u8(a,uint32(i)+14)=uint8(b2)
aH=100
aI=base.I32_div_u_s(aF,aH)
b3=aI|ac
*_u8(a,uint32(i)+12)=uint8(b3)
b4=base.I32_div_u_s((k-aI*aH)&aE,aG)
b5=b4|ac
*_u8(a,uint32(i)+13)=uint8(b5)
goto q
aq:aJ=10
aK=base.I32_div_u_s(k&255,aJ)
aL=48
b6=aK|aL
*_u8(a,uint32(i)+12)=uint8(b6)
b7=k-aK*aJ|aL
*_u8(a,uint32(i)+13)=uint8(b7)
goto q
ar:base.MemoryCopy(m,l0+J,i+12,r)
goto as
ao:cb=46
*_u8(a,uint32(l0+z))=uint8(cb)
ad=z+1
goto al
ak:b=4
goto a
O:if l0!=0{goto at
}
aP= *_i32(a,uint32(l3))
if aP==2147483647{goto au
}
*_i32(a,uint32(l3))=aP+1
aQ=d
av:n=aQ
o=0
aw:if l0!=0{goto ax
}
aR=4
ae= *_i32(a,uint32(l3))
if ae&-2==2147483646{b=aR
goto a
}
aS=ae+2
*_i32(a,uint32(l3))=aS
if o==15{j=n
goto f
}
if o&1==0{j=n
goto f
}
if aS==2147483647{b=aR
goto a
}
*_i32(a,uint32(l3))=ae+3
j=n
f:aX=o+1
if aX!=16{n=j
o=aX
goto aw
}
if l0==0{goto ay
}
if c<=j{goto az
}
cj=93
*_u8(a,uint32(l0+j))=uint8(cj)
g=j+1
goto d
at:if!(uint32(d)<uint32(c)){cf=0
*_u8(a,uint32(l0))=uint8(cf)
b=4
goto a
}
ce=91
*_u8(a,uint32(l0+d))=uint8(ce)
aQ=d+1
goto av
au:b=4
goto a
ay:aY= *_i32(a,uint32(l3))
if aY==2147483647{goto aA
}
*_i32(a,uint32(l3))=aY+1
g=j
goto d
az:cl=0
*_u8(a,uint32(l0))=uint8(cl)
b=4
goto a
aB:ck=0
*_u8(a,uint32(l0))=uint8(ck)
b=4
goto a
aC:ch= *_i32(a,uint32(l1)+28)
aT=int32(*_u8(a,uint32(ch+o)))
switch int32(uint32(aT)>>4){case 0:aU=48
goto aD
case 1:goto aE
case 2:goto aF
case 3:goto aG
case 4:goto aH
case 5:goto aI
case 6:goto aJ
case 7:goto aK
case 8:goto aL
case 9:goto aM
case 10:goto aN
case 11:goto aO
case 12:goto aP
case 13:goto aQ
case 14:goto aR
default:}
aU=102
aD:e=aU
b:aV=l0+n
switch aT&15{case 0:aW=48
goto aS
case 1:goto aT
case 2:goto aU
case 3:goto aV
case 4:goto aW
case 5:goto aX
case 6:goto aY
case 7:goto aZ
case 8:goto a0
case 9:goto a1
case 10:goto a2
case 11:goto a3
case 12:goto a4
case 13:goto a5
case 14:goto a6
default:}
aW=102
aS:f=aW
c: *_u8(a,uint32(aV)+1)=uint8(f)
*_u8(a,uint32(aV))=uint8(e)
if o==15{goto a7
}
if o&1==0{goto a8
}
if c<=A{goto aB
}
ci=58
*_u8(a,uint32(l0+A))=uint8(ci)
j=n+3
goto f
ax:A=n+2
if A<l2{goto aC
}
cg=0
*_u8(a,uint32(l0))=uint8(cg)
b=4
goto a
aR:e=101
goto b
aQ:e=100
goto b
aP:e=99
goto b
aO:e=98
goto b
aN:e=97
goto b
aM:e=57
goto b
aL:e=56
goto b
aK:e=55
goto b
aJ:e=54
goto b
aI:e=53
goto b
aH:e=52
goto b
aG:e=51
goto b
aF:e=50
goto b
aE:e=49
goto b
a6:f=101
goto c
a5:f=100
goto c
a4:f=99
goto c
a3:f=98
goto c
a2:f=97
goto c
a1:f=57
goto c
a0:f=56
goto c
aZ:f=55
goto c
aY:f=54
goto c
aX:f=53
goto c
aW:f=52
goto c
aV:f=51
goto c
aU:f=50
goto c
aT:f=49
goto c
a7:j=A
goto f
a8:j=A
goto f
aA:b=4
goto a
P:cm= *_i32(a,uint32(l1)+36)
s=cm-aZ
if l0!=0{goto a9
}
a1=4
if 2147483645<uint32(s){b=a1
goto a
}
a2=s+2
a3= *_i32(a,uint32(l3))
if uint32(a3^2147483647)<uint32(a2){b=a1
goto a
}
*_i32(a,uint32(l3))=a2+a3
g=d
goto d
a9:if uint32(d)<uint32(c){goto ba
}
cq=0
*_u8(a,uint32(l0))=uint8(cq)
b=4
goto a
bb:cs=0
*_u8(a,uint32(l0))=uint8(cs)
b=af
goto a
bc:cr=0
*_u8(a,uint32(l0))=uint8(cr)
b=af
goto a
ba:cn=91
*_u8(a,uint32(l0+d))=uint8(cn)
af=4
if uint32(2147483646-d)<uint32(s){b=af
goto a
}
a0=d+1
K=s+a0
if uint32(c)<uint32(K){goto bc
}
if s!=0{goto bd
}
be:if uint32(c)<=uint32(K){goto bb
}
cp=93
*_u8(a,uint32(l0+K))=uint8(cp)
g=K+1
goto d
bd:co= *_i32(a,uint32(l1)+32)
base.MemoryCopy(m,l0+a0,co,s)
goto be
Q:a4=4
if uint32(d^2147483647)<uint32(t){b=a4
goto a
}
ah=t+d
if!(uint32(ah)<=uint32(c)){cu=0
*_u8(a,uint32(l0))=uint8(cu)
b=a4
goto a
}
if t!=0{base.MemoryCopy(m,l0+d,ag,t)
g=ah
goto d
}
g=ah
goto d
R:b=4
goto a
S:if g<c{goto bf
}
cy=0
*_u8(a,uint32(l0))=uint8(cy)
b=4
goto a
bg:cz=0
*_u8(a,uint32(l0))=uint8(cz)
b=a7
goto a
bf:cw=58
*_u8(a,uint32(l0+g))=uint8(cw)
a7=4
if uint32(2147483646-g)<uint32(p){b=a7
goto a
}
a8=g+1
ai=p+a8
if uint32(c)<uint32(ai){goto bg
}
if p==0{h=ai
goto e
}
cx= *_i32(a,uint32(l1)+40)
base.MemoryCopy(m,l0+a8,cx,p)
h=ai
goto e
D:cB= *_i32(a,uint32(l1)+48)
if cB==0{B=h
goto i
}
if l1==0{goto bh
}
bb=1
cC= *_i32(a,uint32(l1)+16)
if cC!=0{aj=bb
goto r
}
cD= *_i32(a,uint32(l1)+24)
if cD!=0{aj=bb
goto r
}
cE= *_i32(a,uint32(l1)+28)
aj=base.B2i32(cE!=0)
r:bc=aj
bi:if bc==0{B=h
goto i
}
goto E
bh:bc=0
goto bi
F:if!(h<c){cG=0
*_u8(a,uint32(l0))=uint8(cG)
b=4
goto a
}
cF=47
*_u8(a,uint32(l0+h))=uint8(cF)
B=h+1
goto i
G:b=4
goto a
g:bE=0
*_u8(a,uint32(l0+E))=uint8(bE)
b=bE
goto a
j:if c<=w{goto bj
}
cY=35
*_u8(a,uint32(l0+w))=uint8(cY)
bB=4
cZ= *_i32(a,uint32(l1)+68)
bC= *_i32(a,uint32(l1)+64)
P=cZ-bC
if uint32(2147483646-w)<uint32(P){b=bB
goto a
}
bD=w+1
aq=P+bD
if uint32(aq)<=uint32(c){goto bk
}
c0=0
*_u8(a,uint32(l0))=uint8(c0)
b=bB
goto a
bl:cW= *_i32(a,uint32(l1)+64)
if cW==0{E=q
goto g
}
w=q
goto j
bm:if l0!=0{E=L
goto g
}
b=0
goto a
m:by=4
if O==2147483647{b=by
goto a
}
bz=O+1
*_i32(a,uint32(l3))=bz
cV= *_i32(a,uint32(l1)+68)
bA=cV-bx
if uint32(2147483646-O)<uint32(bA){b=by
goto a
}
*_i32(a,uint32(l3))=bA+bz
b=0
goto a
s:cU= *_i32(a,uint32(l3))
O=cU
bx=bw
goto m
J:bv= *_i32(a,uint32(l1)+64)
if bv==0{goto bm
}
if l0!=0{w=L
goto j
}
bw=bv
goto s
bn:if N!=0{goto bo
}
bp:cT= *_i32(a,uint32(l1)+64)
if cT!=0{w=ap
goto j
}
E=ap
goto g
bq:bu= *_i32(a,uint32(l1)+64)
if bu!=0{bw=bu
goto s
}
b=0
goto a
br:cQ=63
*_u8(a,uint32(l0+D))=uint8(cQ)
br=4
cR= *_i32(a,uint32(l1)+60)
bs= *_i32(a,uint32(l1)+56)
N=cR-bs
if uint32(2147483646-D)<uint32(N){b=br
goto a
}
bt=D+1
ap=N+bt
if uint32(ap)<=uint32(c){goto bn
}
cS=0
*_u8(a,uint32(l0))=uint8(cS)
b=br
goto a
bs:bk= *_i32(a,uint32(l1)+56)
if bk==0{goto bq
}
bl=bk
goto K
l:if D<c{goto br
}
cO=0
*_u8(a,uint32(l0))=uint8(cO)
b=4
goto a
bt:cN= *_i32(a,uint32(l1)+56)
if cN==0{goto bl
}
D=q
goto l
bu:cM=0
*_u8(a,uint32(l0))=uint8(cM)
b=ak
goto a
H:u=be
C=B
bv:cH= *_i32(a,uint32(u)+4)
bf= *_i32(a,uint32(u))
v=cH-bf
if l0!=0{goto bw
}
bg=4
bh= *_i32(a,uint32(l3))
if uint32(bh^2147483647)<uint32(v){b=bg
goto a
}
al=v+bh
*_i32(a,uint32(l3))=al
bi= *_i32(a,uint32(u)+8)
if bi==0{goto bs
}
if al==2147483647{b=bg
goto a
}
*_i32(a,uint32(l3))=al+1
am=bi
an=C
bx:if am!=0{u=am
C=an
goto bv
}
L=an
goto I
by:if v!=0{goto bz
}
bA:cJ= *_i32(a,uint32(u)+8)
if cJ==0{goto bt
}
if c<=q{goto bu
}
cK=47
*_u8(a,uint32(l0+q))=uint8(cK)
cL= *_i32(a,uint32(u)+8)
am=cL
an=q+1
goto bx
bw:ak=4
if uint32(C^2147483647)<uint32(v){b=ak
goto a
}
q=C+v
if uint32(q)<=uint32(c){goto by
}
cI=0
*_u8(a,uint32(l0))=uint8(cI)
b=ak
goto a
bz:base.MemoryCopy(m,l0+C,bf,v)
goto bA
bo:base.MemoryCopy(m,l0+bt,bs,N)
goto bp
bj:cX=0
*_u8(a,uint32(l0))=uint8(cX)
b=4
goto a
bk:if P==0{E=aq
goto g
}
base.MemoryCopy(m,l0+bD,bC,P)
E=aq
goto g
}
func Fn10430(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var F,ax,U,a4,b,V,a5,a6,i,W,ay,co,cp,cq,az,cr int32
var a7,a8,e,X,cs,ct,cu,a9,s,cv,cw,g,Y,cx,A,Z int32
var aA,cy,aa,ab,ba,bb,G,bc,bd,aB,ac,aC,aD,be,cz,ad int32
var ae,bf,bg,H,bh,bi,aE,af,ag,aF,bj,bk,ah,aG,aH,aI int32
var bl,bm,bn,bo,bp,z,I,J,ai,bq,aj,K,t,q,br,cA int32
var bs,bt,bu,bv,cB,bw,ak,B,cC,bx,by,cD,cE,aJ,bz,cF int32
var bA,aK,bB,bC,u,aL,v,L,bD,bE,bF,bG,aM,al,bH,aN int32
var aO,bI,bJ,am,bK,bL,bM,N,O,C,bN,aP,an,bO,cG,aQ int32
var P,ao,cH,Q,aR,aS,bP,R,cI,aT,bQ,aU,ap,bR,aV,aW int32
var bS,bT,h,j,cJ,n,k,c,cK,bU,cL,cM,cN,cO,D,bV int32
var aq,cP,bW,bX,aX,bY,w,bZ,ar,cQ,b0,b1,aY,cR,cS,as int32
var S,aZ,b2,b3,b4,cT,b5,b6,b7,b8,a0,b9,cU,ca,cV,l int32
var f,d,E,T,cb,cc,cd,ce,at,cf,r,au,cg,cW,ch,ci int32
var a1,cX,cY,cZ,c0,o,p,x,y,c1,a2 int32
var cj,c2,c3,av,c4,ck,cl,cm,a3,cn int64
var aw,c5,c6 float64
F=0
if l1==F{goto f
}
ax=l0+l1
D:U=ax-1
a4=int32(*_u8(a,uint32(U)))
if base.B2i32(a4!=32)&base.B2i32(a4!=9)==0{goto E
}
b=ax
F:if uint32(b)<=uint32(l0){i=l0
goto k
}
V=l0
G:a5=int32(*_u8(a,uint32(V)))
if base.B2i32(a5!=32)&base.B2i32(a5!=9)!=0{i=V
goto k
}
a6=V+1
if a6!=b{V=a6
goto G
}
i=b
k:if i==b{goto f
}
if i==0{goto l
}
W=0
ay=40
co=Fn37990(m,9251886,i)
a=m.M
if co==W{l=W
f=ay
d=F
goto g
}
cp=Fn37990(m,9242705,i)
a=m.M
if cp==0{l=W
f=ay
d=F
goto g
}
cq=Fn37990(m,8766098,i)
a=m.M
if cq==0{l=W
f=ay
d=F
goto g
}
az=int32(*_u8(a,uint32(i)))
if az!=46{goto H
}
cr=int32(*_u8(a,uint32(i)+1))
a7=0-cr
I:if a7==0{goto f
}
switch az-43{case 0:goto l
default:e=i
X=1
case 2:goto J
}
m:if e==b{goto f
}
cs=Fn37990(m,9285242,e)
a=m.M
if cs==0{goto n
}
ct=Fn37990(m,8865353,e)
a=m.M
if ct==0{goto n
}
cu=Fn37990(m,8865288,e)
a=m.M
if cu!=0{goto K
}
n:if X!=0{goto L
}
a9=39
M:n=0
k=a9
c=F
N:if l2==0{l=n
f=k
d=c
goto g
}
if k&16==0{l=n
f=k
d=c
goto g
}
switch k&15-1{case 0:goto O
case 1:goto P
default:case 3:goto Q
case 4:goto R
}
ck=0
as=c
o:S=as+1
aZ=int32(*_i8(a,uint32(as)))
b2=aZ&255
if b2==32{as=S
goto o
}
if 4294967290<uint32(aZ-14){as=S
goto o
}
b3=1
switch b2-43{case 0:b4=b3
goto p
default:case 2:goto S
}
b5=S-1
b6=aZ
b7=b3
T:b8=b6-48
if uint32(b8)<=9{goto U
}
a3=ck
V:if b7!=0{goto W
}
cn=a3
X: *_i64(a,uint32(l2))=cn
o=k
p=c
d:if p==0{a2=o
goto q
}
x=o
y=p
e:Fn11415(m,y)
a=m.M
c1=m.ExcPending
if c1!=0{goto c
}
a2=x
q:return a2
g:if l3==0{o=f
p=d
goto d
}
if f&32==0{o=f
p=d
goto d
}
switch f&15-5{case 0:goto Y
case 1:goto Z
case 2:goto aa
case 3:goto ab
default:}
c6=Fn13787(m,d,0)
a=m.M
c0=m.ExcPending
if c0!=0{goto c
}
*_f64(a,uint32(l3))=c6
o=f
p=d
goto d
f:return 0
E:if uint32(l0)<uint32(U){ax=U
goto D
}
b=U
goto F
J:e=i+1
X=0
goto m
l:a8=1
e=i+a8
X=a8
goto m
H:a7=46-az
goto I
a:if s==0{goto f
}
Fn11415(m,s)
a=m.M
cV=m.ExcPending
if cV!=0{goto c
}
goto f
K:s=Fn11462(m,l1+3)
a=m.M
cv=m.ExcPending
if cv!=0{goto c
}
if X==0{goto ac
}
g=s
ad:Y=int32(*_u8(a,uint32(e)))
if Y==48{goto ae
}
if uint32((Y-49)&255)<=8{goto af
}
switch Y-46{case 0:goto ag
default:goto a
case 12:aj=g
K=e
goto i
}
L:a9=38
goto M
c:return 0
ac:cw=45
*_u8(a,uint32(s))=uint8(cw)
g=s+1
goto ad
b:cJ=0
*_u8(a,uint32(h))=uint8(cJ)
n=h
k=j
c=s
goto N
r:cH=46
*_u8(a,uint32(P))=uint8(cH)
Q=ao+1
if uint32(b)<=uint32(Q){R=b
goto s
}
aR=b
ah:aS=aR-1
bP=int32(*_u8(a,uint32(aS)))
if base.B2i32(bP!=95)&base.B2i32(bP!=48)!=0{R=aR
goto s
}
if uint32(Q)<uint32(aS){aR=aS
goto ah
}
R=ao+1
s:if Q!=R{goto ai
}
cI=48
*_u8(a,uint32(P)+1)=uint8(cI)
aT=P+2
aj:bQ=37
if uint32(R)<=uint32(Q){h=aT
j=bQ
goto b
}
aU=Q
ap=aT
bR=ao^ -1+R
ak:aV=int32(*_u8(a,uint32(aU)))
if aV!=95{goto al
}
aW=ap
am:bS=1
bT=bR-bS
if bT!=0{aU=aU+bS
ap=aW
bR=bT
goto ak
}
h=aW
j=bQ
goto b
t:bC=bB+1
if uint32(bC)<uint32(b){goto an
}
bN=aK
ao:aP=bN+2
ap:an=aP-1
bO=int32(*_u8(a,uint32(aP-3)))
if bO==48{aP=an
goto ap
}
if bO==46{goto aq
}
aQ=an-1
u:h=aQ
j=35
goto b
j:if l2!=0{goto ar
}
as:if l3!=0{goto at
}
au:bA=16
if s==0{a2=bA
goto q
}
x=bA
y=s
goto e
v:cF=46
*_u8(a,uint32(aJ))=uint8(cF)
aK=aJ+1
bB=bz
goto t
ag:cD=48
*_u8(a,uint32(g))=uint8(cD)
cE=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(g)+1)=uint8(cE)
aK=g+2
bB=e
goto t
i:if uint32(K)<uint32(b){goto av
}
bx=aj
by=K
aw:if b!=by{goto a
}
h=bx
j=21
goto b
ae:cx=48
*_u8(a,uint32(g))=uint8(cx)
A=e+1
if A==b{goto j
}
Z=g+1
aA=int32(*_u8(a,uint32(A)))
switch aA-95{case 0:goto ax
default:case 3:goto ay
case 25:goto az
}
if aA&248!=48{goto aA
}
ax:bk=18
if uint32(b)<=uint32(A){h=Z
j=bk
goto b
}
ah=Z
aG=A
aB:aH=int32(*_u8(a,uint32(aG)))
if aH!=95{goto aC
}
aI=ah
aD:bl=aG+1
if bl!=b{ah=aI
aG=bl
goto aB
}
h=aI
j=bk
goto b
aA:switch aA-46{case 0:aJ=Z
bz=A
goto v
default:goto a
case 12:aj=Z
K=A
goto i
}
az:cz=120
*_u8(a,uint32(g)+1)=uint8(cz)
ad=e+2
if ad==b{goto a
}
if uint32(b)<=uint32(ad){H=ad
goto w
}
ae=ad
aE:bf=int32(*_u8(a,uint32(ae)))
if base.B2i32(bf!=95)&base.B2i32(bf!=48)!=0{H=ae
goto w
}
bg=ae+1
if bg!=b{ae=bg
goto aE
}
H=b
w:if H==b{goto j
}
bh=g+2
bi=20
if uint32(b)<=uint32(H){h=bh
j=bi
goto b
}
aE=H
af=bh
aF:ag=int32(*_u8(a,uint32(aE)))
if ag!=95{goto aG
}
aF=af
aH:bj=aE+1
if bj!=b{aE=bj
af=aF
goto aF
}
h=aF
j=bi
goto b
ay:cy=98
*_u8(a,uint32(g)+1)=uint8(cy)
aa=e+2
if aa==b{goto a
}
if uint32(b)<=uint32(aa){G=aa
goto x
}
ab=aa
aI:ba=int32(*_u8(a,uint32(ab)))
if base.B2i32(ba!=95)&base.B2i32(ba!=48)!=0{G=ab
goto x
}
bb=ab+1
if bb!=b{ab=bb
goto aI
}
G=b
x:if G==b{goto j
}
bc=g+2
bd=17
if uint32(b)<=uint32(G){h=bc
j=bd
goto b
}
aB=G
ac=bc
aJ:aC=int32(*_u8(a,uint32(aB)))
if 2<=uint32(aC-48){goto aK
}
*_u8(a,uint32(ac))=uint8(aC)
aD=ac+1
aL:be=aB+1
if be!=b{aB=be
ac=aD
goto aJ
}
h=aD
j=bd
goto b
aK:if aC==95{aD=ac
goto aL
}
goto a
aG:if uint32((ag-48)&255)<10{goto aM
}
switch ag&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:goto a
}
aM: *_u8(a,uint32(af))=uint8(ag)
aF=af+1
goto aH
aC:if aH&248!=48{goto a
}
*_u8(a,uint32(ah))=uint8(aH)
aI=ah+1
goto aD
af: *_u8(a,uint32(g))=uint8(Y)
bm=1
bn=g+bm
bo=19
bp=e+bm
if uint32(b)<=uint32(bp){h=bn
j=bo
goto b
}
z=bn
I=bp
aN:J=int32(*_u8(a,uint32(I)))
if J==44{ai=z
goto y
}
if J==95{ai=z
goto y
}
if 9<uint32((J-48)&255){goto aO
}
*_u8(a,uint32(z))=uint8(J)
ai=z+1
y:bq=I+1
if bq!=b{z=ai
I=bq
goto aN
}
h=ai
j=bo
goto b
aP:switch J-46{case 0:aJ=z
bz=I
goto v
default:goto a
case 12:aj=z
K=I
goto i
}
aO:goto aP
av:t=aj
q=K
aQ:br=int32(*_u8(a,uint32(q)))
if br!=58{goto aR
}
cA=58
*_u8(a,uint32(t))=uint8(cA)
bs=q+2
bt=int32(*_u8(a,uint32(q)+2))
switch bt-46{case 0,12:goto aS
default:}
if bs!=b{goto aT
}
aS:bu=int32(*_u8(a,uint32(q)+1))
if 9<uint32((bu-48)&255){goto a
}
*_u8(a,uint32(t)+1)=uint8(bu)
ak=t+2
B=bs
aU:if uint32(B)<uint32(b){t=ak
q=B
goto aQ
}
cC=int32(*_u8(a,uint32(B)))
if cC==46{P=ak
ao=B
goto r
}
bx=ak
by=B
goto aw
aR:if br!=46{goto a
}
P=t
ao=q
goto r
aT:if 9<uint32((bt-48)&255){goto a
}
bv=int32(*_u8(a,uint32(q)+1))
if 5<uint32((bv-48)&255){goto a
}
*_u8(a,uint32(t)+1)=uint8(bv)
cB=int32(*_u8(a,uint32(q)+2))
*_u8(a,uint32(t)+2)=uint8(cB)
bw=3
ak=t+bw
B=q+bw
goto aU
ar: *_i64(a,uint32(l2))=0
goto as
at: *_i64(a,uint32(l3))=0
goto au
an:u=bC
aL=0
v=aK
aV:L=int32(*_u8(a,uint32(u)))
if L==95{goto aW
}
if uint32((L-48)&255)<=9{goto aX
}
if L|32!=101{goto a
}
*_u8(a,uint32(v))=uint8(L)
bE=u+1
if bE==b{goto a
}
bF=int32(*_u8(a,uint32(bE)))
switch bF-43{case 0,2:goto aY
default:goto a
}
aZ:if O!=0{aQ=C
goto u
}
bN=C
goto ao
h:if uint32(N)<uint32(b){u=N
aL=O
v=C
goto aV
}
goto aZ
aW:N=u+1
O=aL
C=v
goto h
aX: *_u8(a,uint32(v))=uint8(L)
bD=1
N=u+bD
O=aL
C=v+bD
goto h
aY: *_u8(a,uint32(v)+1)=uint8(bF)
bG=u+2
if bG==b{goto a
}
aM=int32(*_u8(a,uint32(bG)))
if uint32((aM-58)&255)<246{goto a
}
al=u+3
if base.B2i32(aM&255==48)&base.B2i32(al==b)!=0{goto a
}
*_u8(a,uint32(v)+2)=uint8(aM)
bH=v+3
if uint32(b)<=uint32(al){goto a0
}
aN=al
aO=bH
bI=b-3-u
a1:bJ=int32(*_u8(a,uint32(aN)))
if 9<uint32((bJ-48)&255){goto a
}
*_u8(a,uint32(aO))=uint8(bJ)
am=1
bK=aO+am
bL=aN+am
bM=bI-am
if bM!=0{aN=bL
aO=bK
bI=bM
goto a1
}
N=bL
O=am
C=bK
goto h
a0:N=al
O=1
C=bH
goto h
aq:cG=48
*_u8(a,uint32(an-1))=uint8(cG)
aQ=an
goto u
ai:aT=P+1
goto aj
al:if 9<uint32((aV-48)&255){goto a
}
*_u8(a,uint32(ap))=uint8(aV)
aW=ap+1
goto am
R:D=c
av=0
a2:if uint32(n)<=uint32(D){goto a3
}
bV=n-D
aq=D
a4:cP=int32(*_u8(a,uint32(aq)))
if 245<uint32((cP-58)&255){aX=aq
goto a5
}
bW=1
bX=bV-bW
if bX!=0{bV=bX
aq=aq+bW
goto a4
}
aX=n
a5:bY=aX
w=aX
a6:if uint32(n)<=uint32(w){aY=bY
goto z
}
bZ=n-w
ar=w
a7:cQ=int32(*_u8(a,uint32(ar)))
if 9<uint32((cQ-48)&255){aY=ar
goto z
}
b0=1
b1=bZ-b0
if b1!=0{bZ=b1
ar=ar+b0
goto a7
}
aY=n+w-w
z:if n!=w{goto a8
}
*_i64(a,uint32(l2))=av
cS=int32(*_u8(a,uint32(c)))
if cS!=45{x=k
y=c
goto e
}
*_i64(a,uint32(l2))=0-av
x=k
y=c
goto e
Q:c3=Fn37979(m,c,0,16)
a=m.M
cO=m.ExcPending
if cO!=0{goto c
}
*_i64(a,uint32(l2))=c3
o=k
p=c
goto d
P:c2=Fn37979(m,c,0,8)
a=m.M
cN=m.ExcPending
if cN!=0{goto c
}
*_i64(a,uint32(l2))=c2
o=k
p=c
goto d
O:cK=int32(*_u8(a,uint32(c)+2))
if cK==98{goto a9
}
bU=c+2
ba:cj=Fn37979(m,bU,0,2)
a=m.M
cL=m.ExcPending
if cL!=0{goto c
}
*_i64(a,uint32(l2))=cj
cM=int32(*_u8(a,uint32(c)))
if cM!=45{x=k
y=c
goto e
}
*_i64(a,uint32(l2))=0-cj
x=k
y=c
goto e
a9:bU=c+3
goto ba
a3:bY=D
w=D
goto a6
a8:c4=Fn37979(m,w,0,10)
a=m.M
cR=m.ExcPending
if cR!=0{goto c
}
D=aY
av=c4+av*60
goto a2
p:cT=int32(*_i8(a,uint32(S)))
b5=S
b6=cT
b7=b4
goto T
S:b4=0
goto p
U:a0=b5+1
b9=b8
cl=ck
bb:cm=cl*10-base.I64_extend_i32_u(b9)
cU=int32(*_i8(a,uint32(a0)))
ca=cU-48
if uint32(ca)<10{a0=a0+1
b9=ca
cl=cm
goto bb
}
a3=cm
goto V
W:cn=0-a3
goto X
ab: *_f64(a,uint32(l3))=math.Float64frombits(uint64(0x7ff8000000000000))
o=f
p=d
goto d
aa: *_f64(a,uint32(l3))=math.Float64frombits(uint64(0xfff0000000000000))
o=f
p=d
goto d
Z: *_f64(a,uint32(l3))=math.Float64frombits(uint64(0x7ff0000000000000))
o=f
p=d
goto d
Y:E=d
aw=float64(0)
bc:if uint32(l)<=uint32(E){goto bd
}
T=E
cb=l-E
be:cc=int32(*_u8(a,uint32(T)))
if cc==46{at=T
goto A
}
if 245<uint32((cc-58)&255){at=T
goto A
}
cd=1
ce=cb-cd
if ce!=0{T=T+cd
cb=ce
goto be
}
at=l
A:cf=at
r=at
bf:if uint32(l)<=uint32(r){a1=cf
goto B
}
au=r
cg=l-r
bg:cW=int32(*_u8(a,uint32(au)))
if 9<uint32((cW-48)&255){a1=au
goto B
}
ch=1
ci=cg-ch
if ci!=0{au=au+ch
cg=ci
goto bg
}
a1=r+l-r
B:if r==l{goto C
}
cX=int32(*_u8(a,uint32(r)))
if cX==46{goto C
}
c5=Fn13787(m,r,0)
a=m.M
cY=m.ExcPending
if cY!=0{goto c
}
E=a1
aw=base.F64_add(base.F64_mul(aw,float64(60)),c5)
goto bc
bh: *_f64(a,uint32(l3))=aw
cZ=int32(*_u8(a,uint32(d)))
if cZ!=45{x=f
y=d
goto e
}
*_f64(a,uint32(l3))=base.F64_neg(aw)
x=f
y=d
goto e
bd:cf=E
r=E
goto bf
C:goto bh
}
func Fn11832(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,al,bi,bj,bk,am,an,ao,p,H,bl,bm,bn,bo,bp,n int32
var bq,br,bs,ap,bt,bu,K,bv,aq,bw,ar,bx,F,as,by,at int32
var bz,ae,au,bA,bB,bC,bD,o,L,bE,af,av,bF,bG,N,bH int32
var aw,bI,ax,q,l,bJ,bK,ag,bL,ay,I,ah,bM,bN,ai,bO int32
var bP,az,aA,aj,bQ,r,bR,bS,aB,bT,bU,O,bV,aC,bW,aD int32
var bX,e,bY,u,bZ,b0,aE,b1,b2,P,b3,aF,b4,aG,b5,f int32
var b6,v,b7,b8,aH,b9,ca,Q,cb,aI,cc,aJ,cd,g,ce,w int32
var cf,cg,aK,ch,ci,R,cj,aL,ck,aM,cl,h,cm,x,cn,co int32
var aN,cp,cq,S,cr,aO,cs,aP,ct,i,cu,y,cv,cw,aQ,cx int32
var cy,T,cz,aR,cA,aS,cB,j,cC,z,cD,cE,aT,cF,cG,U int32
var cH,aU,cI,aV,cJ,b,aW,cK,A,cL,cM,aX,cN,cO,V,cP int32
var aY,cQ,aZ,cR,B,cS,cT,a0,cU,cV,W,cW,a1,cX,a2,cY int32
var C,cZ,c0,a3,c1,c2,X,c3,a4,c4,a5,ak,c5,c,c6,D int32
var c7,c8,a6,c9,da,Y,db,a7,dc,a8,dd,k,de,E,df,dg int32
var a9,dh,di,Z,dj,ba,dk,bb,dl,d,aa,ab,dm,dn,ac,do int32
var bc,dp,bd,dq,J,dr,ds,dt,be,du,ad,dv,bf,dw,bg,bh int32
var dx,dy,dz,G,dA,dB,s int32
t= *_i32(a,uint32(l0)+4)
if t&524288!=0{goto x
}
if t&4194304!=0{goto y
}
if t&16777216==0{goto z
}
bB= *_i32(a,uint32(l0))
bC=Fn11834(m,bB,l1)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
o=bC
L=t
r:if L&262143!=1022{q=o
l=L
goto s
}
bE= *(*int32)(unsafe.Add(a,_consts[51]))
af= *_i32(a,uint32(bE)+252)
if o==0{G=af
goto t
}
av=20
bF= *_i32(a,uint32(o)+16)
bG= *_i32(a,uint32(af)+16)
N=Fn13786(m,o+av,bF,8390833,1,af+av,bG)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
aw= *_i32(a,uint32(o)+4)
if aw&64!=0{s=N
goto c
}
bI= *_i32(a,uint32(o))
ax=bI-1
*_i32(a,uint32(o))=ax
if ax!=0{s=N
goto c
}
if aw&128==0{goto A
}
Fn38023(m,o)
a=m.M
return N
c:return s
t:dA=int32(*_u8(a,uint32(G)+4))
if dA&64!=0{s=G
goto c
}
dB= *_i32(a,uint32(G))
*_i32(a,uint32(G))=dB+1
return G
u:dy= *(*int32)(unsafe.Add(a,_consts[51]))
dz= *_i32(a,uint32(dy)+252)
G=dz
goto t
d:if l&4096==0{goto B
}
bY= *(*int32)(unsafe.Add(a,_consts[51]))
u= *_i32(a,uint32(bY)+224)
if e==0{goto C
}
aE=20
b1= *_i32(a,uint32(e)+16)
b2= *_i32(a,uint32(u)+16)
P=Fn13786(m,e+aE,b1,8390833,1,u+aE,b2)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
aF= *_i32(a,uint32(e)+4)
if aF&64!=0{f=P
goto e
}
b4= *_i32(a,uint32(e))
aG=b4-1
*_i32(a,uint32(e))=aG
if aG!=0{f=P
goto e
}
if aF&128!=0{goto D
}
Fn11415(m,e)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
f=P
e:if l&256==0{goto E
}
b6= *(*int32)(unsafe.Add(a,_consts[51]))
v= *_i32(a,uint32(b6)+16)
if f==0{goto F
}
aH=20
b9= *_i32(a,uint32(f)+16)
ca= *_i32(a,uint32(v)+16)
Q=Fn13786(m,f+aH,b9,8390833,1,v+aH,ca)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
aI= *_i32(a,uint32(f)+4)
if aI&64!=0{g=Q
goto f
}
cc= *_i32(a,uint32(f))
aJ=cc-1
*_i32(a,uint32(f))=aJ
if aJ!=0{g=Q
goto f
}
if aI&128!=0{goto G
}
Fn11415(m,f)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
g=Q
f:if l&128==0{goto H
}
ce= *(*int32)(unsafe.Add(a,_consts[51]))
w= *_i32(a,uint32(ce)+184)
if g==0{goto I
}
aK=20
ch= *_i32(a,uint32(g)+16)
ci= *_i32(a,uint32(w)+16)
R=Fn13786(m,g+aK,ch,8390833,1,w+aK,ci)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
aL= *_i32(a,uint32(g)+4)
if aL&64!=0{h=R
goto g
}
ck= *_i32(a,uint32(g))
aM=ck-1
*_i32(a,uint32(g))=aM
if aM!=0{h=R
goto g
}
if aL&128!=0{goto J
}
Fn11415(m,g)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
h=R
g:if l&64==0{goto K
}
cm= *(*int32)(unsafe.Add(a,_consts[51]))
x= *_i32(a,uint32(cm)+120)
if h==0{goto L
}
aN=20
cp= *_i32(a,uint32(h)+16)
cq= *_i32(a,uint32(x)+16)
S=Fn13786(m,h+aN,cp,8390833,1,x+aN,cq)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
aO= *_i32(a,uint32(h)+4)
if aO&64!=0{i=S
goto h
}
cs= *_i32(a,uint32(h))
aP=cs-1
*_i32(a,uint32(h))=aP
if aP!=0{i=S
goto h
}
if aO&128!=0{goto M
}
Fn11415(m,h)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
i=S
h:if l&16==0{goto N
}
cu= *(*int32)(unsafe.Add(a,_consts[51]))
y= *_i32(a,uint32(cu)+216)
if i==0{goto O
}
aQ=20
cx= *_i32(a,uint32(i)+16)
cy= *_i32(a,uint32(y)+16)
T=Fn13786(m,i+aQ,cx,8390833,1,y+aQ,cy)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
aR= *_i32(a,uint32(i)+4)
if aR&64!=0{j=T
goto i
}
cA= *_i32(a,uint32(i))
aS=cA-1
*_i32(a,uint32(i))=aS
if aS!=0{j=T
goto i
}
if aR&128!=0{goto P
}
Fn11415(m,i)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
j=T
i:if l&32==0{goto Q
}
cC= *(*int32)(unsafe.Add(a,_consts[51]))
z= *_i32(a,uint32(cC)+220)
if j==0{goto R
}
aT=20
cF= *_i32(a,uint32(j)+16)
cG= *_i32(a,uint32(z)+16)
U=Fn13786(m,j+aT,cF,8390833,1,z+aT,cG)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
aU= *_i32(a,uint32(j)+4)
if aU&64!=0{b=U
goto j
}
cI= *_i32(a,uint32(j))
aV=cI-1
*_i32(a,uint32(j))=aV
if aV!=0{b=U
goto j
}
if aU&128!=0{goto S
}
Fn11415(m,j)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
b=U
j:aW=12
if l&aW==aW{goto T
}
if l&4!=0{goto U
}
if l&8==0{goto V
}
cY= *(*int32)(unsafe.Add(a,_consts[51]))
C= *_i32(a,uint32(cY)+244)
if b==0{goto W
}
a3=20
c1= *_i32(a,uint32(b)+16)
c2= *_i32(a,uint32(C)+16)
X=Fn13786(m,b+a3,c1,8390833,1,C+a3,c2)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
a4= *_i32(a,uint32(b)+4)
if a4&64!=0{c=X
goto b
}
c4= *_i32(a,uint32(b))
a5=c4-1
*_i32(a,uint32(b))=a5
if a5!=0{c=X
goto b
}
if a4&128==0{ak=X
goto n
}
Fn38023(m,b)
a=m.M
c=X
b:if l&16384==0{goto X
}
c6= *(*int32)(unsafe.Add(a,_consts[51]))
D= *_i32(a,uint32(c6)+232)
if c==0{goto Y
}
a6=20
c9= *_i32(a,uint32(c)+16)
da= *_i32(a,uint32(D)+16)
Y=Fn13786(m,c+a6,c9,8390833,1,D+a6,da)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
a7= *_i32(a,uint32(c)+4)
if a7&64!=0{k=Y
goto k
}
dc= *_i32(a,uint32(c))
a8=dc-1
*_i32(a,uint32(c))=a8
if a8!=0{k=Y
goto k
}
if a7&128!=0{goto Z
}
Fn11415(m,c)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
k=Y
k:if l&131072==0{goto aa
}
de= *(*int32)(unsafe.Add(a,_consts[51]))
E= *_i32(a,uint32(de)+236)
if k==0{goto ab
}
a9=20
dh= *_i32(a,uint32(k)+16)
di= *_i32(a,uint32(E)+16)
Z=Fn13786(m,k+a9,dh,8390833,1,E+a9,di)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
ba= *_i32(a,uint32(k)+4)
if ba&64!=0{d=Z
goto l
}
dk= *_i32(a,uint32(k))
bb=dk-1
*_i32(a,uint32(k))=bb
if bb!=0{d=Z
goto l
}
if ba&128!=0{goto ac
}
Fn11415(m,k)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
d=Z
l:if l&2==0{goto ad
}
if d!=0{goto ae
}
dq= *(*int32)(unsafe.Add(a,_consts[51]))
J= *_i32(a,uint32(dq)+248)
dr=int32(*_u8(a,uint32(J)+4))
if dr&64!=0{s=J
goto c
}
ds= *_i32(a,uint32(J))
*_i32(a,uint32(J))=ds+1
return J
af:bK= *(*int32)(unsafe.Add(a,_consts[51]))
ag= *_i32(a,uint32(bK)+84)
if l1==0{r=ag
goto o
}
bL=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
if bL&1!=0{r=ag
goto o
}
ay= *(*int32)(unsafe.Add(a,_consts[53]))
if ay==0{goto p
}
I=ay
ag:ah= *_i32(a,uint32(I)+16)
bM=int32(*_u8(a,uint32(I)+24))
if bM==8{goto ah
}
if ah!=0{aA=ah
goto ai
}
ai= *_i32(a,uint32(I)+12)
if ai!=0{goto aj
}
ak:az= *_i32(a,uint32(I)+32)
if az!=0{I=az
goto ag
}
p:aA=0
ai:aj=aA
al:if aj==0{r=ag
goto o
}
bQ= *_i32(a,uint32(aj)+4)
r=bQ
o:if q==0{goto am
}
aB=20
bT= *_i32(a,uint32(q)+16)
bU= *_i32(a,uint32(r)+16)
O=Fn13786(m,q+aB,bT,8390833,1,r+aB,bU)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
aC= *_i32(a,uint32(q)+4)
if aC&64!=0{e=O
goto d
}
bW= *_i32(a,uint32(q))
aD=bW-1
*_i32(a,uint32(q))=aD
if aD!=0{e=O
goto d
}
if aC&128!=0{goto an
}
Fn11415(m,q)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
e=O
goto d
A:Fn11415(m,o)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
return N
s:if l&32768!=0{goto af
}
e=q
goto d
v:q=0
l=t
goto s
z:if t&262143==1022{goto u
}
goto v
ao:if t&262143!=1022{goto v
}
goto u
x:al=0
bi= *_i32(a,uint32(l0))
bj=Fn11833(m,al,bi,al)
a=m.M
bk=m.ExcPending
if bk==0{o=bj
L=t
goto r
}
a:return 0
y:am= *_i32(a,uint32(l0))
an= *_i32(a,uint32(am))
if an==0{goto ao
}
ao=am+4
p=0
H=ao
ap:bl=int32(*_u8(a,uint32(H+6)))
if bl&8!=0{goto aq
}
bp= *_i32(a,uint32(H))
n=Fn11834(m,bp,l1)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if p==0{goto ar
}
ap=20
bt= *_i32(a,uint32(p)+16)
bu= *_i32(a,uint32(n)+16)
K=Fn13786(m,p+ap,bt,8390833,1,n+ap,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
aq= *_i32(a,uint32(p)+4)
if aq&64!=0{F=K
goto m
}
bw= *_i32(a,uint32(p))
ar=bw-1
*_i32(a,uint32(p))=ar
if ar!=0{F=K
goto m
}
if aq&128!=0{goto as
}
Fn11415(m,p)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
F=K
m:as= *_i32(a,uint32(n)+4)
if as&64!=0{goto q
}
by= *_i32(a,uint32(n))
at=by-1
*_i32(a,uint32(n))=at
if at!=0{goto q
}
if as&128!=0{goto at
}
Fn11415(m,n)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
q:ae=F
au:au=H+8
if uint32(au)<uint32(ao+an<<3){p=ae
H=au
goto ap
}
bA= *_i32(a,uint32(l0)+4)
o=ae
L=bA
goto r
aq:bm= *_i32(a,uint32(H))
bn=Fn11833(m,p,bm,1)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
ae=bn
goto au
ar:br=int32(*_u8(a,uint32(n)+4))
if br&64!=0{F=n
goto m
}
bs= *_i32(a,uint32(n))
*_i32(a,uint32(n))=bs+1
F=n
goto m
as:Fn38023(m,p)
a=m.M
F=K
goto m
at:Fn38023(m,n)
a=m.M
goto q
ah:bN= *_i32(a,uint32(ah)+16)
aj=bN
goto al
aj:bO=int32(*_u8(a,uint32(ai)))
if bO!=1{goto p
}
bP= *_i32(a,uint32(ai)+12)
if bP!=0{goto p
}
goto ak
am:bR=int32(*_u8(a,uint32(r)+4))
if bR&64!=0{e=r
goto d
}
bS= *_i32(a,uint32(r))
*_i32(a,uint32(r))=bS+1
e=r
goto d
an:Fn38023(m,q)
a=m.M
e=O
goto d
B:f=e
goto e
C:bZ=int32(*_u8(a,uint32(u)+4))
if bZ&64!=0{f=u
goto e
}
b0= *_i32(a,uint32(u))
*_i32(a,uint32(u))=b0+1
f=u
goto e
D:Fn38023(m,e)
a=m.M
f=P
goto e
E:g=f
goto f
F:b7=int32(*_u8(a,uint32(v)+4))
if b7&64!=0{g=v
goto f
}
b8= *_i32(a,uint32(v))
*_i32(a,uint32(v))=b8+1
g=v
goto f
G:Fn38023(m,f)
a=m.M
g=Q
goto f
H:h=g
goto g
I:cf=int32(*_u8(a,uint32(w)+4))
if cf&64!=0{h=w
goto g
}
cg= *_i32(a,uint32(w))
*_i32(a,uint32(w))=cg+1
h=w
goto g
J:Fn38023(m,g)
a=m.M
h=R
goto g
K:i=h
goto h
L:cn=int32(*_u8(a,uint32(x)+4))
if cn&64!=0{i=x
goto h
}
co= *_i32(a,uint32(x))
*_i32(a,uint32(x))=co+1
i=x
goto h
M:Fn38023(m,h)
a=m.M
i=S
goto h
N:j=i
goto i
O:cv=int32(*_u8(a,uint32(y)+4))
if cv&64!=0{j=y
goto i
}
cw= *_i32(a,uint32(y))
*_i32(a,uint32(y))=cw+1
j=y
goto i
P:Fn38023(m,i)
a=m.M
j=T
goto i
Q:b=j
goto j
R:cD=int32(*_u8(a,uint32(z)+4))
if cD&64!=0{b=z
goto j
}
cE= *_i32(a,uint32(z))
*_i32(a,uint32(z))=cE+1
b=z
goto j
S:Fn38023(m,j)
a=m.M
b=U
goto j
n:Fn11415(m,b)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c=ak
goto b
T:cK= *(*int32)(unsafe.Add(a,_consts[51]))
A= *_i32(a,uint32(cK)+212)
if b==0{goto av
}
aX=20
cN= *_i32(a,uint32(b)+16)
cO= *_i32(a,uint32(A)+16)
V=Fn13786(m,b+aX,cN,8390833,1,A+aX,cO)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
aY= *_i32(a,uint32(b)+4)
if aY&64!=0{c=V
goto b
}
cQ= *_i32(a,uint32(b))
aZ=cQ-1
*_i32(a,uint32(b))=aZ
if aZ!=0{c=V
goto b
}
if aY&128==0{ak=V
goto n
}
Fn38023(m,b)
a=m.M
c=V
goto b
av:cL=int32(*_u8(a,uint32(A)+4))
if cL&64!=0{c=A
goto b
}
cM= *_i32(a,uint32(A))
*_i32(a,uint32(A))=cM+1
c=A
goto b
U:cR= *(*int32)(unsafe.Add(a,_consts[51]))
B= *_i32(a,uint32(cR)+240)
if b==0{goto aw
}
a0=20
cU= *_i32(a,uint32(b)+16)
cV= *_i32(a,uint32(B)+16)
W=Fn13786(m,b+a0,cU,8390833,1,B+a0,cV)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
a1= *_i32(a,uint32(b)+4)
if a1&64!=0{c=W
goto b
}
cX= *_i32(a,uint32(b))
a2=cX-1
*_i32(a,uint32(b))=a2
if a2!=0{c=W
goto b
}
if a1&128==0{ak=W
goto n
}
Fn38023(m,b)
a=m.M
c=W
goto b
aw:cS=int32(*_u8(a,uint32(B)+4))
if cS&64!=0{c=B
goto b
}
cT= *_i32(a,uint32(B))
*_i32(a,uint32(B))=cT+1
c=B
goto b
V:c=b
goto b
W:cZ=int32(*_u8(a,uint32(C)+4))
if cZ&64!=0{c=C
goto b
}
c0= *_i32(a,uint32(C))
*_i32(a,uint32(C))=c0+1
c=C
goto b
X:k=c
goto k
Y:c7=int32(*_u8(a,uint32(D)+4))
if c7&64!=0{k=D
goto k
}
c8= *_i32(a,uint32(D))
*_i32(a,uint32(D))=c8+1
k=D
goto k
Z:Fn38023(m,c)
a=m.M
k=Y
goto k
aa:d=k
goto l
ab:df=int32(*_u8(a,uint32(E)+4))
if df&64!=0{d=E
goto l
}
dg= *_i32(a,uint32(E))
*_i32(a,uint32(E))=dg+1
d=E
goto l
ac:Fn38023(m,k)
a=m.M
d=Z
goto l
ad:return d
w:Fn11415(m,d)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
s=bh
goto c
ax:dt= *(*int32)(unsafe.Add(a,_consts[51]))
be= *_i32(a,uint32(dt)+248)
du= *_i32(a,uint32(be)+16)
ad=Fn13786(m,aa,ab,8390833,1,be+20,du)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
bf= *_i32(a,uint32(d)+4)
if bf&64!=0{s=ad
goto c
}
dw= *_i32(a,uint32(d))
bg=dw-1
*_i32(a,uint32(d))=bg
if bg!=0{s=ad
goto c
}
if bf&128==0{bh=ad
goto w
}
Fn38023(m,d)
a=m.M
return ad
ae:aa=d+20
ab= *_i32(a,uint32(d)+16)
dm=Fn37982(m,aa,124,ab)
a=m.M
dn=Fn37982(m,aa,38,ab)
a=m.M
if dm|dn!=0{goto ax
}
ac=Fn13785(m,9335841,1,aa,ab)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
bc= *_i32(a,uint32(d)+4)
if bc&64!=0{s=ac
goto c
}
dp= *_i32(a,uint32(d))
bd=dp-1
*_i32(a,uint32(d))=bd
if bd!=0{s=ac
goto c
}
if bc&128==0{bh=ac
goto w
}
Fn38023(m,d)
a=m.M
return ac
}
func Fn14863(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var tS,h,bf,O,ag,cp,eE,iv,iw,eF,tT,ix,iy,tU,iz,P int32
var tV,tW,iA,eG,iB,cq,eH,cr,iC,c,iD,iE,iF,iG,bg,eI int32
var iH,cs,iI,eJ,tX,eK,iJ,iK,eL,eM,ct,bh,iL,cu,d,b int32
var D,cv,iM,tY,tZ,bi,eN,iN,iO,iP,iQ,bj,iR,iS,iT,iU int32
var iV,ah,bk,t0,t1,iW,ai,eO,t2,t3,iX,iY,t4,cw,Q,k int32
var t5,eP,t6,iZ,eQ,cx,cy,t7,cz,bl,cA,i0,i1,i2,t8,t9 int32
var i3,eR,i4,ua,i5,i6,eS,i7,i8,ub,uc,eT,eU,aj,i9,ja int32
var jb,jc,jd,je,eV,ud,ue,cB,jf,uf,jg,jh,cC,eW,eX,ug int32
var uh,bm,ji,jj,ui,uj,jk,eY,jl,uk,jm,jn,eZ,jo,jp,jq int32
var ul,um,un,bn,uo,jr,R,cD,js,jt,bo,cE,up,ju,E,cF int32
var jv,jw,uq,jx,jy,ur,jz,us,jA,jB,jC,jD,jE,jF,jG,jH int32
var jI,e0,bp,jJ,jK,jL,e1,cG,bq,jM,jN,jO,e2,jP,jQ,e3 int32
var jR,ak,e4,e5,e6,jS,ut,uu,jT,jU,cH,jV,e7,jW,jX,jY int32
var al,br,uv,uw,jZ,am,e8,ux,uy,j0,an,cI,j1,e9,j2,uz int32
var cJ,S,l,uA,fa,uB,j3,fb,cK,cL,uC,cM,bs,cN,j4,j5 int32
var j6,uD,uE,j7,fc,j8,uF,j9,ka,fd,kb,kc,uG,uH,fe,ff int32
var ao,kd,ke,kf,kg,kh,ki,fg,uI,uJ,cO,kj,uK,kk,kl,cP int32
var fh,fi,uL,uM,bt,km,kn,uN,uO,ko,fj,kp,uP,kq,kr,fk int32
var ks,kt,ku,uQ,uR,uS,bu,uT,fl,kv,n,fm,kw,kx,z,F int32
var uU,ky,e,G,cQ,cR,uV,kz,cS,fn,uW,kA,uX,kB,uY,kC int32
var uZ,kD,u0,kE,u1,kF,kG,kH,kI,kJ,kK,kL,fo,bv,kM,kN int32
var kO,fp,cT,bw,kP,kQ,kR,fq,kS,kT,kU,kV,ap,fr,fs,ft int32
var kW,u2,u3,kX,kY,cU,kZ,fu,k0,k1,k2,aq,bx,u4,u5,k3 int32
var ar,fv,u6,u7,k4,as,cV,k5,fw,u8,cW,T,o,u9,k6,fx int32
var k7,va,k8,k9,la,fy,cX,cY,vb,cZ,by,c0,lb,lc,ld,le int32
var vc,vd,lf,fz,lg,ve,lh,li,fA,lj,lk,vf,vg,fB,fC,at int32
var ll,lm,ln,lo,lp,lq,fD,vh,vi,c1,lr,vj,ls,lt,c2,fE int32
var fF,vk,vl,bz,lu,lv,lw,vm,vn,lx,fG,ly,vo,lz,lA,fH int32
var lB,lC,lD,vp,vq,vr,bA,lE,vs,lF,lG,c3,fI,fJ,lH,vt int32
var lI,c4,lJ,lK,vu,lL,lM,lN,lO,bB,fK,lP,lQ,lR,c5,fL int32
var bC,lS,lT,lU,fM,lV,lW,fN,lX,fO,au,fP,fQ,lY,vv,vw int32
var lZ,l5,c6,l6,fR,l7,l8,l9,av,bD,vx,vy,ma,aw,fS,vz int32
var vA,mb,ax,c7,mc,fT,md,vB,c8,U,p,vC,fU,vD,me,fV int32
var c9,da,vE,db,bE,dc,mf,mg,mh,mi,fW,mj,vF,mk,ml,fX int32
var mm,mn,vG,vH,fY,fZ,ay,mo,mp,mq,mr,ms,mt,f0,vI,dd int32
var mu,mv,mw,de,f1,f2,vJ,vK,bF,mx,my,mz,f3,mA,vL,mB int32
var mC,f4,mD,mE,mF,vM,bG,vN,mG,V,df,mH,mI,bH,dg,vO int32
var mJ,H,dh,mK,mL,vP,mM,mN,vQ,mO,vR,mP,mQ,mR,mS,mT int32
var mU,mV,mW,mX,f5,bI,mY,mZ,m0,f6,di,bJ,m1,m2,m3,f7 int32
var m4,m5,f8,m6,az,f9,ga,gb,m7,vS,vT,m8,m9,dj,na,gc int32
var nb,nc,nd,aA,bK,vU,vV,ne,aB,gd,vW,vX,nf,aC,dk,ng int32
var ge,nh,vY,dl,W,q,vZ,gf,v0,ni,gg,dm,dn,v1,do,bL int32
var dp,nj,nk,nl,nm,gh,nn,v2,no,np,gi,nq,nr,v3,v4,gj int32
var gk,aD,ns,nt,nu,nv,nw,nx,gl,v5,dq,ny,nz,nA,dr,gm int32
var gn,v6,v7,bM,nB,nC,nD,gp,nE,v8,nF,nG,gq,nH,nI,nJ int32
var v9,bN,wa,gr,nK,r,gs,nL,nM,A,I,wb,nN,f,J,ds int32
var dt,wc,nO,du,gt,wd,nP,we,nQ,wf,nR,wg,nS,wh,nT,wi int32
var nU,nV,nW,nX,nY,nZ,n0,gu,bO,n1,n2,n3,gv,dv,bP,n4 int32
var n5,n6,gw,n7,n8,n9,oa,gx,aE,gy,gz,ob,wj,wk,oc,od int32
var dw,oe,gA,of,og,oh,aF,bQ,wl,wm,oi,aG,gB,wn,wo,oj int32
var aH,dx,ok,gC,wp,dy,X,s,wq,ol,gD,om,wr,on,oo,op int32
var gE,dz,dA,ws,dB,bR,dC,oq,or,os,ot,ou,gF,ov,wt,ow int32
var ox,gG,oy,oz,wu,wv,gH,gI,aI,oA,oB,oC,oD,oE,oF,gJ int32
var ww,dD,oG,oH,oI,dE,gK,gL,wx,wy,bS,oJ,oK,oL,oM,gM int32
var oN,wz,oO,oP,gN,oQ,oR,oS,wA,bT,oT,wB,oU,oV,dF,gO int32
var gP,oW,wC,oX,dG,oY,oZ,wD,o0,o1,o2,o3,bU,gQ,o4,o5 int32
var o6,dH,gR,bV,o7,o8,o9,gS,pa,pb,gT,pc,gU,aJ,gV,gW int32
var pd,wE,wF,pe,pf,dI,pg,gX,ph,pi,pj,aK,bW,wG,wH,pk int32
var aL,gY,wI,wJ,pl,aM,dJ,pm,gZ,pn,wK,dK,Y,t,wL,g0 int32
var wM,po,g1,dL,dM,wN,dN,bX,dO,pp,pq,pr,ps,g2,pt,wO int32
var pu,pv,g3,pw,px,wP,wQ,g4,g5,aN,py,pz,pA,pB,pC,pD int32
var g6,wR,dP,pE,pF,pG,dQ,g7,g8,wS,wT,bY,pH,pI,pJ,g9 int32
var pK,wU,pL,pM,ha,pN,pO,pP,wV,bZ,wW,pQ,Z,dR,pR,pS int32
var b0,dS,wX,pT,K,dT,pU,pV,wY,pW,pX,wZ,pY,w0,pZ,p0 int32
var p1,p2,p3,p4,p5,p6,p7,hb,b1,p8,p9,qa,hc,dU,b2,qb int32
var qc,qd,hd,qe,qf,he,qg,aO,hf,hg,hh,qh,w1,w2,qi,qj int32
var dV,qk,hi,ql,qm,qn,aP,b3,w3,w4,qo,aQ,hj,w5,w6,qp int32
var aR,dW,qq,hk,qr,w7,dX,aa,u,w8,hl,w9,qs,hm,dY,dZ int32
var xa,d0,b4,d1,qt,qu,qv,qw,hn,qx,xb,qy,qz,ho,qA,qB int32
var xc,xd,hp,hq,aS,qC,qD,qE,qF,qG,qH,hr,xe,d2,qI,qJ int32
var qK,d3,hs,ht,xf,xg,b5,qL,qM,qN,hu,qO,xh,qP,qQ,hv int32
var qR,qS,qT,xi,b6,xj,hw,qU,v,hx,qV,qW,B,L,xk,qX int32
var g,N,d4,d5,xl,qY,d6,hy,xm,qZ,xn,q0,xo,q1,xp,q2 int32
var xq,q3,xr,q4,q5,q6,q7,q8,q9,ra,hz,b7,rb,rc,rd,hA int32
var d7,b8,re,rf,rg,hB,rh,ri,rj,rk,hC,aT,hD,hE,rl,xs int32
var xt,rm,rn,d8,ro,hF,rp,rq,rr,aU,b9,xu,xv,rs,aV,hG int32
var xw,xx,rt,aW,d9,ru,hH,xy,ea,ab,w,xz,rv,hI,rw,xA int32
var rx,ry,rz,hJ,eb,ec,xB,ed,ca,ee,rA,rB,rC,rD,rE,hK int32
var rF,xC,rG,rH,hL,rI,rJ,xD,xE,hM,hN,aX,rK,rL,rM,rN int32
var rO,rP,hO,xF,ef,rQ,rR,rS,eg,hP,hQ,xG,xH,cb,rT,rU int32
var rV,rW,hR,rX,xI,rY,rZ,hS,r0,r1,r2,xJ,cc,r3,xK,r4 int32
var r5,eh,hT,hU,r6,xL,r7,ei,r8,r9,xM,sa,sb,sc,sd,cd int32
var hV,se,sf,sg,ej,hW,ce,sh,si,sj,hX,sk,sl,hY,sm,hZ int32
var aY,h0,h1,sn,xN,xO,so,sp,ek,sq,h2,sr,ss,st,aZ,cf int32
var xP,xQ,su,a0,h3,xR,xS,sv,a1,el,sw,h4,i,sx,a2,h5 int32
var em,cg,xT,sy,xU,h6,ch,ci,h7,en,C,h8,cj,eo,ac,ad int32
var ep,ck,a3,sz,sA,sB,sC,sD,sE,cl,a4,sF,sG,sH,sI,a5 int32
var h9,sJ,ia,ib,sK,xV,ic,sL,sM,sN,sO,sP,x,y,xW,sQ int32
var xX,sR,xY,sS,xZ,sT,x0,sU,x1,sV,x2,sW,x3,sX,sY,x4 int32
var id,x5,x6,x7,ae,sZ,x8,s0,x9,eq,s1,s2,s3,s4,ie,s5 int32
var s6,er,ig,ya,ih,s7,s8,es,j,ii,af,ij,s9,ik,a6,il int32
var yb,yc,cm,im,ta,tb,tc,td,cn,te,tf,tg,th,ti,a7,co int32
var yd,ye,tj,a8,in,yf,yg,tk,et,tl,yh,a9,tm,yi,tn,yj int32
var to,ba,bb,bc,bd,be,tp,eu,io,tq,tr,ip,ts,tt,tu int32
var tv,iq,yk,yl,tw,ev,tx,ty,ew,tz,tA,tB,ir,ex,tC,tD int64
var ym,yn,yo,yp,yq,yr,ys,yt,yu,yv,yw,yx,ey,tE,tF,yy int64
var yz,yA,yB,yC,yD,yE,yF,yG,yH,yI,yJ,ez,tG,tH,yK,yL int64
var yM,yN,yO,yP,yQ,yR,yS,yT,yU,yV,tI,is,eA,tJ,tK,yW int64
var yX,yY,yZ,y0,y1,y2,y3,y4,y5,y6,y7,eB,tL,tM,y8,y9 int64
var za,zb,zc,zd,ze,zf,zg,zh,zi,zj,eC,tN,tO,zk,zl,zm int64
var zn,zo,zp,zq,zr,zs,zt,zu,zv,tP,it,eD,tQ,zw,zx,zy int64
var zz,zA,zB,zC,zD,zE,zF,zG,zH,zI,zJ,tR,iu,zK,zL,zM int64
var zN int64
_,_=tV,tW
tS=m.G0
h=tS-16
m.G0=h
bf= *_i32(a,uint32(l2)+4)
O= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
ag= *_i32(a,uint32(l0)+4)
cp= *_i32(a,uint32(l0)+12)
eE=ag+cp
iv=base.B2i32(l3==eE)
iw=l3+iv
eF=iw-ag
tT= *_i32(a,uint32(l0)+184)
ix=int32(1)<<(uint(tT)%32)
if uint32(ix)<uint32(eF-cp){goto aC
}
iy=cp
aD:tU= *_i32(a,uint32(l0)+24)
if tU!=0{goto aE
}
iz=iy
aF:P=eF-iz
tV=base.B2i32(uint32(P)<uint32(O))
tW=base.B2i32(uint32(P)<uint32(bf))
iA= *_i32(a,uint32(l0)+196)
eG=4
iB= *_i32(a,uint32(l0)+200)
if uint32(iB)<=uint32(eG){goto aG
}
cq=iB
aH:if 6<=uint32(cq){goto aI
}
eH=cq
aJ:cr= *_i32(a,uint32(l0)+28)
iC=8
c=l3+l4
iD=c-15
iE=cr+ag
iF=iD-iE
if uint32(iC)<=uint32(iF){goto aK
}
iG=iF
aL:bg=c-16
if uint32(iE)<=uint32(bg){goto aM
}
eI=0
aN:if uint32(cr)<uint32(cr+eI){goto aO
}
aP:if uint32(P)<uint32(O){goto aQ
}
eL=O
aR:if uint32(P)<uint32(bf){goto aS
}
eM=bf
aT:if iv<l4-16{goto aU
}
tp=l3
eu=eL
io=eM
aV:if uint32(P)<uint32(O){goto aW
}
tq=0
aX:if eu!=0{goto aY
}
tr=tq
aZ: *_i32(a,uint32(l2))=tr
if uint32(P)<uint32(bf){goto a0
}
ip=0
a1:if eu!=0{goto a2
}
ts=ip
a3:if uint32(P)<uint32(O){goto a4
}
tt=ip
a5:if io!=0{goto a6
}
tu=tt
a7: *_i32(a,uint32(l2)+4)=tu
m.G0=h+16
return c-tp
aC:iy=eF-ix
goto aD
aE:iz=cp
goto aF
aG:cq=eG
goto aH
aI:eH=6
goto aJ
aK:iG=iC
goto aL
aM:eI=iG
goto aN
aO:iH= *_i32(a,uint32(l0)+36)
tv=base.I64_extend_i32_u(56-iH)
iq= *_i64(a,uint32(l0)+80)
cs=cr
iI=eI
a8:eJ=cs+ag
switch eH-5{case 0:goto a9
case 1:goto ba
default:}
tX= *_i32(a,uint32(eJ))
eK=int32(uint32(tX*-1640531535^base.I32_wrap_i64(iq))>>(uint(24-iH)%32))
n: *_i32(a,uint32(l0+44+cs&7<<2))=eK
iJ=1
iK=iI-iJ
if iK!=0{cs=cs+iJ
iI=iK
goto a8
}
goto aP
ba:yl= *_i64(a,uint32(eJ))
eK=base.I32_wrap_i64(int64(uint64(yl*-3523014627193847808^iq)>>(uint(tv)%64)))
goto n
a9:yk= *_i64(a,uint32(eJ))
eK=base.I32_wrap_i64(int64(uint64(yk*-3523014627271114752^iq)>>(uint(tv)%64)))
goto n
aQ:eL=0
goto aR
aS:eM=0
goto aT
aU:if uint32(eG)<uint32(iA){goto bb
}
ct=4
bc:bh=c-32
iL=c-1
cu=c-3
d=l3
b=iw
D=eL
cv=eM
bd:if D==0{goto o
}
iM=b+1
tY= *_i32(a,uint32(iM-D))
tZ= *_i32(a,uint32(b)+1)
if tY!=tZ{goto o
}
bi=b+5
eN=0-D
iN=bi+eN
if uint32(cu)<=uint32(bi){goto be
}
iO= *_i32(a,uint32(iN))
iP= *_i32(a,uint32(bi))
if iO!=iP{goto bf
}
iQ=b+9
bj=0
bg:iR=iQ+bj
if uint32(cu)<=uint32(iR){goto bh
}
iS=bj+4
iT= *_i32(a,uint32(bj+(iQ+eN)))
iU= *_i32(a,uint32(iR))
if iT==iU{bj=iS
goto bg
}
h7=int32(uint32(base.I32_ctz(iT^iU))>>3)+iS
p:en=h7+4
C=iM
h8=1
cj=cv
eo=D
q:ac=C-d
ad= *_i32(a,uint32(l1)+12)
if uint32(C)<=uint32(bh){goto bi
}
if uint32(d)<=uint32(bh){goto bj
}
a5=d
h9=ad
bk:if uint32(C)<=uint32(a5){goto d
}
sJ=(C-a5)&7
if sJ==0{goto bl
}
ia=h9
ib=a5
sK=sJ
bm:xV=int32(*_u8(a,uint32(ib)))
*_u8(a,uint32(ia))=uint8(xV)
ic=1
sL=ia+ic
sM=ib+ic
sN=sK-ic
if sN!=0{ia=sL
ib=sM
sK=sN
goto bm
}
sO=sL
sP=sM
bn:if 4294967288<uint32(a5-C){goto d
}
x=sO
y=sP
bo:xW=int32(*_u8(a,uint32(y)))
*_u8(a,uint32(x))=uint8(xW)
sQ=1
xX=int32(*_u8(a,uint32(y+sQ)))
*_u8(a,uint32(x+sQ))=uint8(xX)
sR=2
xY=int32(*_u8(a,uint32(y+sR)))
*_u8(a,uint32(x+sR))=uint8(xY)
sS=3
xZ=int32(*_u8(a,uint32(y+sS)))
*_u8(a,uint32(x+sS))=uint8(xZ)
sT=4
x0=int32(*_u8(a,uint32(y+sT)))
*_u8(a,uint32(x+sT))=uint8(x0)
sU=5
x1=int32(*_u8(a,uint32(y+sU)))
*_u8(a,uint32(x+sU))=uint8(x1)
sV=6
x2=int32(*_u8(a,uint32(y+sV)))
*_u8(a,uint32(x+sV))=uint8(x2)
sW=7
x3=int32(*_u8(a,uint32(y+sW)))
*_u8(a,uint32(x+sW))=uint8(x3)
sX=8
sY=y+sX
if sY!=C{x=x+sX
y=sY
goto bo
}
d:x4= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=x4+ac
id= *_i32(a,uint32(l1)+4)
if uint32(ac)<65536{ae=id
goto r
}
*_i32(a,uint32(l1)+36)=1
x5= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(id-x5)>>3
ae=id
r: *_i32(a,uint32(ae))=h8
*_u16(a,uint32(ae)+4)=uint16(ac)
sZ=en-3
if 65536<=uint32(sZ){goto bp
}
bq: *_u16(a,uint32(ae)+6)=uint16(sZ)
s0=ae+8
*_i32(a,uint32(l1)+4)=s0
x9= *_i32(a,uint32(l0)+220)
if x9!=0{goto br
}
bs:es=en+C
if cj==0{goto s
}
if uint32(bg)<uint32(es){goto s
}
ii=es
ij=cj
ik=s0
il=eo
j=ii
af=ij
s9=ik
a6=il
bt:yb= *_i32(a,uint32(j))
yc= *_i32(a,uint32(j-af))
if yb!=yc{goto bu
}
cm=j+4
im=0-af
ta=cm+im
if uint32(cu)<=uint32(cm){goto bv
}
tb= *_i32(a,uint32(ta))
tc= *_i32(a,uint32(cm))
if tb!=tc{goto bw
}
td=j+8
cn=0
bx:te=cn+td
if uint32(cu)<=uint32(te){goto by
}
tf=cn+4
tg= *_i32(a,uint32(cn+(td+im)))
th= *_i32(a,uint32(te))
if tg==th{cn=tf
goto bx
}
et=int32(uint32(base.I32_ctz(th^tg))>>3)+tf
t:if uint32(j)<=uint32(bh){goto bz
}
a9=s9
bA:tm=1
*_i32(a,uint32(a9))=tm
yi=0
*_u16(a,uint32(a9)+4)=uint16(yi)
tn=et+tm
if 65536<=uint32(tn){goto bB
}
bC: *_u16(a,uint32(a9)+6)=uint16(tn)
to=a9+8
*_i32(a,uint32(l1)+4)=to
ba=j+et+4
if a6==0{goto bD
}
if uint32(ba)<=uint32(bg){ii=ba
ij=a6
ik=to
il=af
j=ii
af=ij
s9=ik
a6=il
goto bt
}
bb=ba
bc=ba
bd=af
be=a6
b:if uint32(bc)<uint32(bg){d=bb
b=bc
D=bd
cv=be
goto bd
}
tp=bb
eu=bd
io=be
goto aV
bb:ct=iA
goto bc
bf:h7=int32(uint32(base.I32_ctz(iO^iP))>>3)
goto p
o: *_i32(a,uint32(h)+12)=999999999
switch cq-4{case 0:goto bE
case 1:goto bF
default:}
switch ct-4{case 0:goto bG
case 1:goto bH
default:}
xy=m.G0
ea=xy-256
m.G0=ea
ab= *_i32(a,uint32(l0)+4)
w=b-ab
xz= *_i32(a,uint32(l0)+184)
rv=int32(1)<<(uint(xz)%32)
hI= *_i32(a,uint32(l0)+16)
if uint32(rv)<uint32(w-hI){goto bI
}
rw=hI
bJ:xA= *_i32(a,uint32(l0)+24)
rx=6
ry= *_i32(a,uint32(l0)+196)
if uint32(rx)<=uint32(ry){goto bK
}
rz=ry
bL:tO= *_i64(a,uint32(l0)+80)
hJ= *_i32(a,uint32(l0)+36)
eb= *_i32(a,uint32(l0)+40)
ec= *_i32(a,uint32(l0)+92)
xB= *_i32(a,uint32(l0)+220)
if xB==0{goto bM
}
*_i32(a,uint32(l0)+28)=w
zv= *_i64(a,uint32(b))
cc=base.I32_wrap_i64(int64(uint64(zv*-3523014627193847808^tO)>>(uint(base.I64_extend_i32_u(56-hJ))%64)))
bN:if xA!=0{goto bO
}
r3=rw
bP:xK= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=xK+cc
r4=cc&255*16843009
r5=int32(uint32(cc)>>2)&1073741760
eh=eb+r5
hT=int32(*_u8(a,uint32(eh)))
hU=72
tP=0
bQ:r6=hU+eh
xL= *_i32(a,uint32(r6-12))
r7=xL^r4
ei= -2139062144
r8=16843009
r9=2113665
xM= *_i32(a,uint32(r6-16))
sa=xM^r4
it=base.I64_extend_i32_u(int32(uint32((r7|ei-r8|r7)&ei*r9)>>24)&240)|tP<<8|base.I64_extend_i32_u(int32(uint32((sa|ei-r8|sa)&ei*r9)>>28))
sb=hU-8
if 11<sb{hU=sb
tP=it
goto bQ
}
sc=ec+r5<<2
sd=0
if it== -1{ce=sd
goto e
}
cd=sd
eD=base.I64_rotr(it^-1,base.I64_extend_i32_u(hT))
hV=int32(1)<<(uint(rz)%32)
bR:se=(base.I32_wrap_i64(base.I64_ctz(eD))+hT)&63
if se!=0{goto bS
}
ej=cd
hW=hV
bT:tQ=(eD-1)&eD
if tQ==0{ce=ej
goto e
}
if hW!=0{cd=ej
eD=tQ
hV=hW
goto bR
}
ce=ej
e:sh=63
si=(hT-1)&sh
if si!=0{goto bU
}
sj=sh
bV:hX=sj+si
*_u8(a,uint32(eh))=uint8(hX)
*_u8(a,uint32(hX+eh))=uint8(cc)
sk= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=sk+1
*_i32(a,uint32(sc+hX<<2))=sk
if ce==0{goto bW
}
sl=4
hY=3
sm=c-hY
hZ=0
aY=hY
bX:h0= *_i32(a,uint32(ea+hZ<<2))
h1=ab+h0
sn=3
xN= *_i32(a,uint32(h1+aY-sn))
xO= *_i32(a,uint32(b+aY-sn))
if xN!=xO{el=aY
goto u
}
if uint32(sm)<=uint32(b){goto bY
}
so= *_i32(a,uint32(h1))
sp= *_i32(a,uint32(b))
if so==sp{goto bZ
}
a1=int32(uint32(base.I32_ctz(so^sp))>>3)
v:if uint32(a1)<=uint32(aY){el=aY
goto u
}
*_i32(a,uint32(h+12))=w+hY-h0
if b+a1==c{h4=a1
goto w
}
el=a1
u:sw=hZ+1
if sw!=ce{hZ=sw
aY=el
goto bX
}
h4=el
w:m.G0=ea+256
i=h4
a:if uint32(i)<=3{goto b0
}
a2= *_i32(a,uint32(h)+12)
if uint32(a2)<4{goto b1
}
if uint32(b)<=uint32(d){goto b2
}
if uint32(b-a2+3)<=uint32(eE){goto b3
}
h5=i
em=b
b4:cg=em-1
xT=int32(*_u8(a,uint32(cg)))
sy=em+(2-a2)
xU=int32(*_u8(a,uint32(sy)))
if xT!=xU{goto b5
}
h6=h5+1
if uint32(cg)<=uint32(d){ch=h6
ci=cg
goto c
}
if uint32(eE)<uint32(sy){h5=h6
em=cg
goto b4
}
ch=h6
ci=cg
c:en=ch
C=ci
h8=a2
cj=D
eo=a2-3
goto q
x:if uint32(iL)<=uint32(ah){ai=ah
eO=bk
goto y
}
t0=int32(*_u16(a,uint32(bk)))
t1=int32(*_u16(a,uint32(ah)))
if t0!=t1{ai=ah
eO=bk
goto y
}
iW=2
ai=ah+iW
eO=bk+iW
y:if uint32(ai)<uint32(c){goto b6
}
iX=ai
b7:h7=iX-bi
goto p
be:ah=bi
bk=iN
goto x
bh:iV=b+bj+9
ah=iV
bk=iV+eN
goto x
b6:t2=int32(*_u8(a,uint32(eO)))
t3=int32(*_u8(a,uint32(ai)))
iX=ai+base.B2i32(t2==t3)
goto b7
bF:switch ct-4{case 0:goto b8
case 1:goto b9
default:}
wp=m.G0
dy=wp-256
m.G0=dy
X= *_i32(a,uint32(l0)+4)
s=b-X
wq= *_i32(a,uint32(l0)+184)
ol=int32(1)<<(uint(wq)%32)
gD= *_i32(a,uint32(l0)+16)
if uint32(ol)<uint32(s-gD){goto ca
}
om=gD
cb:wr= *_i32(a,uint32(l0)+24)
on=6
oo= *_i32(a,uint32(l0)+196)
if uint32(on)<=uint32(oo){goto cc
}
op=oo
cd:tH= *_i64(a,uint32(l0)+80)
gE= *_i32(a,uint32(l0)+36)
dz= *_i32(a,uint32(l0)+40)
dA= *_i32(a,uint32(l0)+92)
ws= *_i32(a,uint32(l0)+220)
if ws==0{goto ce
}
*_i32(a,uint32(l0)+28)=s
yV= *_i64(a,uint32(b))
bT=base.I32_wrap_i64(int64(uint64(yV*-3523014627271114752^tH)>>(uint(base.I64_extend_i32_u(56-gE))%64)))
cf:if wr!=0{goto cg
}
oT=om
ch:wB= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=wB+bT
oU=bT&255*16843009
oV=int32(uint32(bT)>>2)&1073741760
dF=dz+oV
gO=int32(*_u8(a,uint32(dF)))
gP=72
tI=0
ci:oW=gP+dF
wC= *_i32(a,uint32(oW-12))
oX=wC^oU
dG= -2139062144
oY=16843009
oZ=2113665
wD= *_i32(a,uint32(oW-16))
o0=wD^oU
is=base.I64_extend_i32_u(int32(uint32((oX|dG-oY|oX)&dG*oZ)>>24)&240)|tI<<8|base.I64_extend_i32_u(int32(uint32((o0|dG-oY|o0)&dG*oZ)>>28))
o1=gP-8
if 11<o1{gP=o1
tI=is
goto ci
}
o2=dA+oV<<2
o3=0
if is== -1{bV=o3
goto f
}
bU=o3
eA=base.I64_rotr(is^-1,base.I64_extend_i32_u(gO))
gQ=int32(1)<<(uint(op)%32)
cj:o4=(base.I32_wrap_i64(base.I64_ctz(eA))+gO)&63
if o4!=0{goto ck
}
dH=bU
gR=gQ
cl:tJ=(eA-1)&eA
if tJ==0{bV=dH
goto f
}
if gR!=0{bU=dH
eA=tJ
gQ=gR
goto cj
}
bV=dH
f:o7=63
o8=(gO-1)&o7
if o8!=0{goto cm
}
o9=o7
cn:gS=o9+o8
*_u8(a,uint32(dF))=uint8(gS)
*_u8(a,uint32(gS+dF))=uint8(bT)
pa= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=pa+1
*_i32(a,uint32(o2+gS<<2))=pa
if bV==0{goto co
}
pb=4
gT=3
pc=c-gT
gU=0
aJ=gT
cp:gV= *_i32(a,uint32(dy+gU<<2))
gW=X+gV
pd=3
wE= *_i32(a,uint32(gW+aJ-pd))
wF= *_i32(a,uint32(b+aJ-pd))
if wE!=wF{dJ=aJ
goto z
}
if uint32(pc)<=uint32(b){goto cq
}
pe= *_i32(a,uint32(gW))
pf= *_i32(a,uint32(b))
if pe==pf{goto cr
}
aM=int32(uint32(base.I32_ctz(pe^pf))>>3)
A:if uint32(aM)<=uint32(aJ){dJ=aJ
goto z
}
*_i32(a,uint32(h+12))=s+gT-gV
if b+aM==c{gZ=aM
goto B
}
dJ=aM
z:pm=gU+1
if pm!=bV{gU=pm
aJ=dJ
goto cp
}
gZ=dJ
B:m.G0=dy+256
i=gZ
goto a
bE:switch ct-4{case 0:goto cs
case 1:goto ct
default:}
u8=m.G0
cW=u8-256
m.G0=cW
T= *_i32(a,uint32(l0)+4)
o=b-T
u9= *_i32(a,uint32(l0)+184)
k6=int32(1)<<(uint(u9)%32)
fx= *_i32(a,uint32(l0)+16)
if uint32(k6)<uint32(o-fx){goto cu
}
k7=fx
cv:va= *_i32(a,uint32(l0)+24)
k8=6
k9= *_i32(a,uint32(l0)+196)
if uint32(k8)<=uint32(k9){goto cw
}
la=k9
cx:tA= *_i64(a,uint32(l0)+80)
fy= *_i32(a,uint32(l0)+36)
cX= *_i32(a,uint32(l0)+40)
cY= *_i32(a,uint32(l0)+92)
vb= *_i32(a,uint32(l0)+220)
if vb==0{goto cy
}
vr= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+28)=o
bA=int32(uint32(base.I32_wrap_i64(tA)^vr*-1640531535)>>(uint(24-fy)%32))
cz:if va!=0{goto cA
}
lE=k7
cB:vs= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=vs+bA
lF=bA&255*16843009
lG=int32(uint32(bA)>>2)&1073741760
c3=cX+lG
fI=int32(*_u8(a,uint32(c3)))
fJ=72
tB=0
cC:lH=fJ+c3
vt= *_i32(a,uint32(lH-12))
lI=vt^lF
c4= -2139062144
lJ=16843009
lK=2113665
vu= *_i32(a,uint32(lH-16))
lL=vu^lF
ir=base.I64_extend_i32_u(int32(uint32((lI|c4-lJ|lI)&c4*lK)>>24)&240)|tB<<8|base.I64_extend_i32_u(int32(uint32((lL|c4-lJ|lL)&c4*lK)>>28))
lM=fJ-8
if 11<lM{fJ=lM
tB=ir
goto cC
}
lN=cY+lG<<2
lO=0
if ir== -1{bC=lO
goto g
}
bB=lO
ex=base.I64_rotr(ir^-1,base.I64_extend_i32_u(fI))
fK=int32(1)<<(uint(la)%32)
cD:lP=(base.I32_wrap_i64(base.I64_ctz(ex))+fI)&63
if lP!=0{goto cE
}
c5=bB
fL=fK
cF:tC=(ex-1)&ex
if tC==0{bC=c5
goto g
}
if fL!=0{bB=c5
ex=tC
fK=fL
goto cD
}
bC=c5
g:lS=63
lT=(fI-1)&lS
if lT!=0{goto cG
}
lU=lS
cH:fM=lU+lT
*_u8(a,uint32(c3))=uint8(fM)
*_u8(a,uint32(fM+c3))=uint8(bA)
lV= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=lV+1
*_i32(a,uint32(lN+fM<<2))=lV
if bC==0{goto cI
}
lW=4
fN=3
lX=c-fN
fO=0
au=fN
cJ:fP= *_i32(a,uint32(cW+fO<<2))
fQ=T+fP
lY=3
vv= *_i32(a,uint32(fQ+au-lY))
vw= *_i32(a,uint32(b+au-lY))
if vv!=vw{c7=au
goto C
}
if uint32(lX)<=uint32(b){goto cK
}
lZ= *_i32(a,uint32(fQ))
l5= *_i32(a,uint32(b))
if lZ==l5{goto cL
}
ax=int32(uint32(base.I32_ctz(lZ^l5))>>3)
D:if uint32(ax)<=uint32(au){c7=au
goto C
}
*_i32(a,uint32(h+12))=o+fN-fP
if b+ax==c{fT=ax
goto E
}
c7=ax
C:mc=fO+1
if mc!=bC{fO=mc
au=c7
goto cJ
}
fT=c7
E:m.G0=cW+256
i=fT
goto a
ct:j2=0
uz=m.G0
cJ=uz-256
m.G0=cJ
S= *_i32(a,uint32(l0)+4)
l=b-S
uA= *_i32(a,uint32(l0)+184)
fa= *_i32(a,uint32(l0)+16)
uB= *_i32(a,uint32(l0)+24)
j3= *_i32(a,uint32(l0)+196)
ty= *_i64(a,uint32(l0)+80)
fb= *_i32(a,uint32(l0)+36)
cK= *_i32(a,uint32(l0)+40)
cL= *_i32(a,uint32(l0)+92)
uC= *_i32(a,uint32(l0)+220)
if uC==j2{goto cM
}
uS= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+28)=l
bu=int32(uint32(base.I32_wrap_i64(ty)^uS*-1640531535)>>(uint(24-fb)%32))
cN:uT= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=uT+bu
fl=3
kv=int32(uint32(bu)>>(uint(fl)%32))&536870880
n=cK+kv
fm=int32(*_u8(a,uint32(n)))
kw=cL+kv<<2
kx=0
z=16843009
F=bu&255*z
uU= *_i32(a,uint32(n)+28)
ky=F^uU
e= -2139062144
G=2113665
cQ=24
cR=240
uV= *_i32(a,uint32(n)+24)
kz=uV^F
cS=28
fn=8
uW= *_i32(a,uint32(n)+20)
kA=uW^F
uX= *_i32(a,uint32(n)+16)
kB=uX^F
uY= *_i32(a,uint32(n)+12)
kC=uY^F
uZ= *_i32(a,uint32(n)+8)
kD=uZ^F
u0= *_i32(a,uint32(n)+4)
kE=u0^F
u1= *_i32(a,uint32(n))
kF=u1^F
kG=(((int32(uint32((ky|e-z|ky)&e*G)>>(uint(cQ)%32))&cR|int32(uint32((kz|e-z|kz)&e*G)>>(uint(cS)%32)))<<(uint(fn)%32)|int32(uint32((kA|e-z|kA)&e*G)>>(uint(cQ)%32))&cR|int32(uint32((kB|e-z|kB)&e*G)>>(uint(cS)%32)))<<(uint(fn)%32)|int32(uint32((kC|e-z|kC)&e*G)>>(uint(cQ)%32))&cR|int32(uint32((kD|e-z|kD)&e*G)>>(uint(cS)%32)))<<(uint(fn)%32)|int32(uint32((kE|e-z|kE)&e*G)>>(uint(cQ)%32))&cR|int32(uint32((kF|e-z|kF)&e*G)>>(uint(cS)%32))
if kG== -1{bw=kx
goto h
}
kH=int32(1)<<(uint(uA)%32)
if uint32(kH)<uint32(l-fa){goto cO
}
kI=fa
cP:if uB!=0{goto cQ
}
kJ=kI
cR:kK=5
if uint32(kK)<=uint32(j3){goto cS
}
kL=j3
cT:fo=int32(1)<<(uint(kL)%32)
bv=kx
ew=base.I64_extend_i32_u(base.I32_rotr(kG^-1,fm))
cU:kM=(base.I32_wrap_i64(base.I64_ctz(ew))+fm)&31
if kM!=0{goto cV
}
fp=fo
cT=bv
cW:tz=(ew-1)&ew
if tz==0{bw=cT
goto h
}
if fp!=0{fo=fp
bv=cT
ew=tz
goto cU
}
bw=cT
h:kP=31
kQ=(fm-1)&kP
if kQ!=0{goto cX
}
kR=kP
cY:fq=kR+kQ
*_u8(a,uint32(n))=uint8(fq)
*_u8(a,uint32(fq+n))=uint8(bu)
kS= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=kS+1
*_i32(a,uint32(kw+fq<<2))=kS
if bw==0{fw=fl
goto F
}
kT=4
kU=3
kV=c-kU
ap=fl
fr=0
cZ:fs= *_i32(a,uint32(cJ+fr<<2))
ft=S+fs
kW=3
u2= *_i32(a,uint32(ft+ap-kW))
u3= *_i32(a,uint32(b+ap-kW))
if u2!=u3{cV=ap
goto G
}
if uint32(kV)<=uint32(b){goto c0
}
kX= *_i32(a,uint32(ft))
kY= *_i32(a,uint32(b))
if kX==kY{goto c1
}
as=int32(uint32(base.I32_ctz(kY^kX))>>3)
H:if uint32(as)<=uint32(ap){cV=ap
goto G
}
*_i32(a,uint32(h+12))=l+kU-fs
if b+as==c{fw=as
goto F
}
cV=as
G:k5=fr+1
if k5!=bw{ap=cV
fr=k5
goto cZ
}
fw=cV
F:m.G0=cJ+256
i=fw
goto a
cs:iY=0
t4=m.G0
cw=t4-256
m.G0=cw
Q= *_i32(a,uint32(l0)+4)
k=b-Q
t5= *_i32(a,uint32(l0)+184)
eP= *_i32(a,uint32(l0)+16)
t6= *_i32(a,uint32(l0)+24)
iZ= *_i32(a,uint32(l0)+196)
tw= *_i64(a,uint32(l0)+80)
eQ= *_i32(a,uint32(l0)+36)
cx= *_i32(a,uint32(l0)+40)
cy= *_i32(a,uint32(l0)+92)
t7= *_i32(a,uint32(l0)+220)
if t7==iY{goto c2
}
un= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+28)=k
bn=int32(uint32(base.I32_wrap_i64(tw)^un*-1640531535)>>(uint(24-eQ)%32))
c3:uo= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=uo+bn
jr=int32(uint32(bn)>>4)&268435440
R=cx+jr
cD=int32(*_u8(a,uint32(R)))
js=cy+jr<<2
jt=0
bo=16843009
cE=bn&255*bo
up= *_i32(a,uint32(R)+12)
ju=cE^up
E= -2139062144
cF=2113665
jv=24
jw=240
uq= *_i32(a,uint32(R)+8)
jx=uq^cE
jy=28
ur= *_i32(a,uint32(R)+4)
jz=ur^cE
us= *_i32(a,uint32(R))
jA=us^cE
jB=(int32(uint32((ju|E-bo|ju)&E*cF)>>(uint(jv)%32))&jw|int32(uint32((jx|E-bo|jx)&E*cF)>>(uint(jy)%32)))<<8|int32(uint32((jz|E-bo|jz)&E*cF)>>(uint(jv)%32))&jw|int32(uint32((jA|E-bo|jA)&E*cF)>>(uint(jy)%32))
if jB==65535{bq=jt
goto i
}
jC=int32(1)<<(uint(t5)%32)
if uint32(jC)<uint32(k-eP){goto c4
}
jD=eP
c5:if t6!=0{goto c6
}
jE=jD
c7:jF=4
if uint32(jF)<=uint32(iZ){goto c8
}
jG=iZ
c9:jH=jB^ -1
jI=15
e0=int32(1)<<(uint(jG)%32)
bp=jt
ev=base.I64_extend_i32_u(int32(int64(int32(uint32(jH&65535)>>(uint(cD&jI)%32)))|int64(jH<<(uint((0-cD)&jI)%32))))&65535
da:jJ=(base.I32_wrap_i64(base.I64_ctz(ev))+cD)&15
if jJ!=0{goto db
}
e1=e0
cG=bp
dc:tx=(ev-1)&ev
if tx==0{bq=cG
goto i
}
if e1!=0{e0=e1
bp=cG
ev=tx
goto da
}
bq=cG
i:jM=15
jN=(cD-1)&jM
if jN!=0{goto dd
}
jO=jM
de:e2=jO+jN
*_u8(a,uint32(R))=uint8(e2)
*_u8(a,uint32(e2+R))=uint8(bn)
jP= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=jP+1
*_i32(a,uint32(js+e2<<2))=jP
if bq==0{goto df
}
jQ=4
e3=3
jR=c-e3
ak=e3
e4=0
dg:e5= *_i32(a,uint32(cw+e4<<2))
e6=Q+e5
jS=3
ut= *_i32(a,uint32(e6+ak-jS))
uu= *_i32(a,uint32(b+ak-jS))
if ut!=uu{cI=ak
goto I
}
if uint32(jR)<=uint32(b){goto dh
}
jT= *_i32(a,uint32(e6))
jU= *_i32(a,uint32(b))
if jT==jU{goto di
}
an=int32(uint32(base.I32_ctz(jU^jT))>>3)
J:if uint32(an)<=uint32(ak){cI=ak
goto I
}
*_i32(a,uint32(h+12))=k+e3-e5
if b+an==c{e9=an
goto K
}
cI=an
I:j1=e4+1
if j1!=bq{ak=cI
e4=j1
goto dg
}
e9=cI
K:m.G0=cw+256
i=e9
goto a
c2:cz=l0+44
bl= *_i32(a,uint32(l0)+28)
if uint32(k-bl)<385{goto dj
}
if uint32(bl)<=4294967199{goto dk
}
eT=cy
eU=cx
dl:aj=k-32
i9=8
ja=1
jb=b+ja
jc=aj+Q
jd=jb-jc+ja
if uint32(i9)<=uint32(jd){goto dm
}
je=jd
dn:if uint32(jc)<=uint32(jb){goto do
}
eV=0
dp:if uint32(aj+eV)<=uint32(aj){cC=aj
eW=eT
eX=eU
goto L
}
ud= *_i32(a,uint32(l0)+36)
ue= *_i32(a,uint32(l0)+80)
cB=aj
jf=eV
dq:uf= *_i32(a,uint32(cB+Q))
*_i32(a,uint32(cz+cB&7<<2))=int32(uint32(uf*-1640531535^ue)>>(uint(24-ud)%32))
jg=1
jh=jf-jg
if jh!=0{cB=cB+jg
jf=jh
goto dq
}
cC=aj
eW=eT
eX=eU
L:if uint32(cC)<uint32(k){goto dr
}
ds: *_i32(a,uint32(l0)+28)=k
jq=cz+k&7<<2
ul= *_i32(a,uint32(jq))
um= *_i32(a,uint32(k+Q)+8)
*_i32(a,uint32(jq))=int32(uint32(base.I32_wrap_i64(tw)^um*-1640531535)>>(uint(24-eQ)%32))
bn=ul
goto c3
dj:cC=bl
eW=cy
eX=cx
goto L
dk:cA=iY
dt:i0=bl+cA
i1=cz+i0&7<<2
i2= *_i32(a,uint32(i1))
t8= *_i32(a,uint32(l0)+80)
t9= *_i32(a,uint32(cA+(bl+Q+8)))
*_i32(a,uint32(i1))=int32(uint32(t8^t9*-1640531535)>>(uint(24-eQ)%32))
i3=int32(uint32(i2)>>4)&268435440
eR=cx+i3
i4=15
ua=int32(*_u8(a,uint32(eR)))
i5=(ua-1)&i4
if i5!=0{goto du
}
i6=i4
dv:eS=i6+i5
*_u8(a,uint32(eR))=uint8(eS)
*_u8(a,uint32(eR+eS))=uint8(i2)
i7=2
*_i32(a,uint32(cy+i3<<(uint(i7)%32)+eS<<(uint(i7)%32)))=i0
i8=cA+1
if i8!=96{cA=i8
goto dt
}
ub= *_i32(a,uint32(l0)+40)
uc= *_i32(a,uint32(l0)+92)
eT=uc
eU=ub
goto dl
du:i6=0
goto dv
dm:je=i9
goto dn
do:eV=je
goto dp
dr:ug= *_i32(a,uint32(l0)+4)
uh= *_i32(a,uint32(l0)+36)
bm=cC
dw:ji=cz+bm&7<<2
jj= *_i32(a,uint32(ji))
ui= *_i32(a,uint32(l0)+80)
uj= *_i32(a,uint32(bm+(ug+8)))
*_i32(a,uint32(ji))=int32(uint32(ui^uj*-1640531535)>>(uint(24-uh)%32))
jk=int32(uint32(jj)>>4)&268435440
eY=eX+jk
jl=15
uk=int32(*_u8(a,uint32(eY)))
jm=(uk-1)&jl
if jm!=0{goto dx
}
jn=jl
dy:eZ=jn+jm
*_u8(a,uint32(eY))=uint8(eZ)
*_u8(a,uint32(eZ+eY))=uint8(jj)
jo=2
*_i32(a,uint32(eW+jk<<(uint(jo)%32)+eZ<<(uint(jo)%32)))=bm
jp=bm+1
if uint32(jp)<uint32(k){bm=jp
goto dw
}
goto ds
dx:jn=0
goto dy
c4:jD=k-jC
goto c5
c6:jE=eP
goto c7
c8:jG=jF
goto c9
db:jK= *_i32(a,uint32(js+jJ<<2))
if uint32(jK)<uint32(jE){bq=bp
goto i
}
*_i32(a,uint32(cw+bp<<2))=jK
jL=1
e1=e0-jL
cG=bp+jL
goto dc
dd:jO=0
goto de
df:e9=3
goto K
M:if uint32(c-1)<=uint32(al){am=al
e8=br
goto N
}
uv=int32(*_u16(a,uint32(br)))
uw=int32(*_u16(a,uint32(al)))
if uv!=uw{am=al
e8=br
goto N
}
jZ=2
am=al+jZ
e8=br+jZ
N:if uint32(am)<uint32(c){goto dz
}
j0=am
dA:an=j0-b
goto J
dh:al=b
br=e6
goto M
di:cH=0
dB:jV=cH+(e5+(Q+jQ))
e7=cH+(b+jQ)
if uint32(jR)<=uint32(e7){al=e7
br=jV
goto M
}
jW=cH+4
jX= *_i32(a,uint32(jV))
jY= *_i32(a,uint32(e7))
if jX==jY{cH=jW
goto dB
}
an=int32(uint32(base.I32_ctz(jY^jX))>>3)+jW
goto J
dz:ux=int32(*_u8(a,uint32(e8)))
uy=int32(*_u8(a,uint32(am)))
j0=am+base.B2i32(ux==uy)
goto dA
cM:cM=l0+44
bs= *_i32(a,uint32(l0)+28)
if uint32(l-bs)<385{goto dC
}
if uint32(bs)<=4294967199{goto dD
}
fe=cK
ff=cL
dE:ao=l-32
kd=8
ke=1
kf=b+ke
kg=ao+S
kh=kf-kg+ke
if uint32(kd)<=uint32(kh){goto dF
}
ki=kh
dG:if uint32(kg)<=uint32(kf){goto dH
}
fg=0
dI:if uint32(ao+fg)<=uint32(ao){cP=ao
fh=fe
fi=ff
goto O
}
uI= *_i32(a,uint32(l0)+36)
uJ= *_i32(a,uint32(l0)+80)
cO=ao
kj=fg
dJ:uK= *_i32(a,uint32(cO+S))
*_i32(a,uint32(cM+cO&7<<2))=int32(uint32(uK*-1640531535^uJ)>>(uint(24-uI)%32))
kk=1
kl=kj-kk
if kl!=0{cO=cO+kk
kj=kl
goto dJ
}
cP=ao
fh=fe
fi=ff
O:if uint32(cP)<uint32(l){goto dK
}
dL: *_i32(a,uint32(l0)+28)=l
ku=cM+l&7<<2
uQ= *_i32(a,uint32(ku))
uR= *_i32(a,uint32(l+S)+8)
*_i32(a,uint32(ku))=int32(uint32(base.I32_wrap_i64(ty)^uR*-1640531535)>>(uint(24-fb)%32))
bu=uQ
goto cN
dC:cP=bs
fh=cK
fi=cL
goto O
dD:cN=j2
dM:j4=bs+cN
j5=cM+j4&7<<2
j6= *_i32(a,uint32(j5))
uD= *_i32(a,uint32(l0)+80)
uE= *_i32(a,uint32(cN+(bs+S+8)))
*_i32(a,uint32(j5))=int32(uint32(uD^uE*-1640531535)>>(uint(24-fb)%32))
j7=int32(uint32(j6)>>3)&536870880
fc=cK+j7
j8=31
uF=int32(*_u8(a,uint32(fc)))
j9=(uF-1)&j8
if j9!=0{goto dN
}
ka=j8
dO:fd=ka+j9
*_u8(a,uint32(fc))=uint8(fd)
*_u8(a,uint32(fd+fc))=uint8(j6)
kb=2
*_i32(a,uint32(cL+j7<<(uint(kb)%32)+fd<<(uint(kb)%32)))=j4
kc=cN+1
if kc!=96{cN=kc
goto dM
}
uG= *_i32(a,uint32(l0)+92)
uH= *_i32(a,uint32(l0)+40)
fe=uH
ff=uG
goto dE
dN:ka=0
goto dO
dF:ki=kd
goto dG
dH:fg=ki
goto dI
dK:uL= *_i32(a,uint32(l0)+4)
uM= *_i32(a,uint32(l0)+36)
bt=cP
dP:km=cM+bt&7<<2
kn= *_i32(a,uint32(km))
uN= *_i32(a,uint32(l0)+80)
uO= *_i32(a,uint32(bt+(uL+8)))
*_i32(a,uint32(km))=int32(uint32(uN^uO*-1640531535)>>(uint(24-uM)%32))
ko=int32(uint32(kn)>>3)&536870880
fj=fh+ko
kp=31
uP=int32(*_u8(a,uint32(fj)))
kq=(uP-1)&kp
if kq!=0{goto dQ
}
kr=kp
dR:fk=kr+kq
*_u8(a,uint32(fj))=uint8(fk)
*_u8(a,uint32(fk+fj))=uint8(kn)
ks=2
*_i32(a,uint32(fi+ko<<(uint(ks)%32)+fk<<(uint(ks)%32)))=bt
kt=bt+1
if uint32(kt)<uint32(l){bt=kt
goto dP
}
goto dL
dQ:kr=0
goto dR
cO:kI=l-kH
goto cP
cQ:kJ=fa
goto cR
cS:kL=kK
goto cT
cV:kN= *_i32(a,uint32(kw+kM<<2))
if uint32(kN)<uint32(kJ){bw=bv
goto h
}
*_i32(a,uint32(cJ+bv<<2))=kN
kO=1
fp=fo-kO
cT=bv+kO
goto cW
cX:kR=0
goto cY
P:if uint32(c-1)<=uint32(aq){ar=aq
fv=bx
goto Q
}
u4=int32(*_u16(a,uint32(bx)))
u5=int32(*_u16(a,uint32(aq)))
if u4!=u5{ar=aq
fv=bx
goto Q
}
k3=2
ar=aq+k3
fv=bx+k3
Q:if uint32(ar)<uint32(c){goto dS
}
k4=ar
dT:as=k4-b
goto H
c0:aq=b
bx=ft
goto P
c1:cU=0
dU:kZ=cU+(fs+(S+kT))
fu=cU+(b+kT)
if uint32(kV)<=uint32(fu){aq=fu
bx=kZ
goto P
}
k0=cU+4
k1= *_i32(a,uint32(kZ))
k2= *_i32(a,uint32(fu))
if k1==k2{cU=k0
goto dU
}
as=int32(uint32(base.I32_ctz(k2^k1))>>3)+k0
goto H
dS:u6=int32(*_u8(a,uint32(fv)))
u7=int32(*_u8(a,uint32(ar)))
k4=ar+base.B2i32(u6==u7)
goto dT
cu:k7=o-k6
goto cv
cw:la=k8
goto cx
cy:cZ=l0+44
by= *_i32(a,uint32(l0)+28)
if uint32(o-by)<385{goto dV
}
if uint32(by)<=4294967199{goto dW
}
fB=cX
fC=cY
dX:at=o-32
ll=8
lm=1
ln=b+lm
lo=at+T
lp=ln-lo+lm
if uint32(ll)<=uint32(lp){goto dY
}
lq=lp
dZ:if uint32(lo)<=uint32(ln){goto d0
}
fD=0
d1:if uint32(at+fD)<=uint32(at){c2=at
fE=fB
fF=fC
goto R
}
vh= *_i32(a,uint32(l0)+36)
vi= *_i32(a,uint32(l0)+80)
c1=at
lr=fD
d2:vj= *_i32(a,uint32(c1+T))
*_i32(a,uint32(cZ+c1&7<<2))=int32(uint32(vj*-1640531535^vi)>>(uint(24-vh)%32))
ls=1
lt=lr-ls
if lt!=0{c1=c1+ls
lr=lt
goto d2
}
c2=at
fE=fB
fF=fC
R:if uint32(c2)<uint32(o){goto d3
}
d4: *_i32(a,uint32(l0)+28)=o
lD=cZ+o&7<<2
vp= *_i32(a,uint32(lD))
vq= *_i32(a,uint32(o+T)+8)
*_i32(a,uint32(lD))=int32(uint32(base.I32_wrap_i64(tA)^vq*-1640531535)>>(uint(24-fy)%32))
bA=vp
goto cz
dV:c2=by
fE=cX
fF=cY
goto R
dW:c0=0
d5:lb=by+c0
lc=2
ld=cZ+lb&7<<(uint(lc)%32)
le= *_i32(a,uint32(ld))
vc= *_i32(a,uint32(l0)+80)
vd= *_i32(a,uint32(c0+(by+T+8)))
*_i32(a,uint32(ld))=int32(uint32(vc^vd*-1640531535)>>(uint(24-fy)%32))
lf=int32(uint32(le)>>(uint(lc)%32))&1073741760
fz=cX+lf
lg=63
ve=int32(*_u8(a,uint32(fz)))
lh=(ve-1)&lg
if lh!=0{goto d6
}
li=lg
d7:fA=li+lh
*_u8(a,uint32(fz))=uint8(fA)
*_u8(a,uint32(fz+fA))=uint8(le)
lj=2
*_i32(a,uint32(cY+lf<<(uint(lj)%32)+fA<<(uint(lj)%32)))=lb
lk=c0+1
if lk!=96{c0=lk
goto d5
}
vf= *_i32(a,uint32(l0)+92)
vg= *_i32(a,uint32(l0)+40)
fB=vg
fC=vf
goto dX
d6:li=0
goto d7
dY:lq=ll
goto dZ
d0:fD=lq
goto d1
d3:vk= *_i32(a,uint32(l0)+4)
vl= *_i32(a,uint32(l0)+36)
bz=c2
d8:lu=2
lv=cZ+bz&7<<(uint(lu)%32)
lw= *_i32(a,uint32(lv))
vm= *_i32(a,uint32(l0)+80)
vn= *_i32(a,uint32(bz+(vk+8)))
*_i32(a,uint32(lv))=int32(uint32(vm^vn*-1640531535)>>(uint(24-vl)%32))
lx=int32(uint32(lw)>>(uint(lu)%32))&1073741760
fG=fE+lx
ly=63
vo=int32(*_u8(a,uint32(fG)))
lz=(vo-1)&ly
if lz!=0{goto d9
}
lA=ly
ea:fH=lA+lz
*_u8(a,uint32(fG))=uint8(fH)
*_u8(a,uint32(fG+fH))=uint8(lw)
lB=2
*_i32(a,uint32(fF+lx<<(uint(lB)%32)+fH<<(uint(lB)%32)))=bz
lC=bz+1
if uint32(lC)<uint32(o){bz=lC
goto d8
}
goto d4
d9:lA=0
goto ea
cA:lE=fx
goto cB
cE:lQ= *_i32(a,uint32(lN+lP<<2))
if uint32(lQ)<uint32(lE){bC=bB
goto g
}
*_i32(a,uint32(cW+bB<<2))=lQ
lR=1
c5=bB+lR
fL=fK-lR
goto cF
cG:lU=0
goto cH
cI:fT=3
goto E
S:if uint32(c-1)<=uint32(av){aw=av
fS=bD
goto T
}
vx=int32(*_u16(a,uint32(bD)))
vy=int32(*_u16(a,uint32(av)))
if vx!=vy{aw=av
fS=bD
goto T
}
ma=2
aw=av+ma
fS=bD+ma
T:if uint32(aw)<uint32(c){goto eb
}
mb=aw
ec:ax=mb-b
goto D
cK:av=b
bD=fQ
goto S
cL:c6=0
ed:l6=fP+(T+lW)+c6
fR=c6+(b+lW)
if uint32(lX)<=uint32(fR){av=fR
bD=l6
goto S
}
l7=c6+4
l8= *_i32(a,uint32(l6))
l9= *_i32(a,uint32(fR))
if l8==l9{c6=l7
goto ed
}
ax=int32(uint32(base.I32_ctz(l9^l8))>>3)+l7
goto D
eb:vz=int32(*_u8(a,uint32(fS)))
vA=int32(*_u8(a,uint32(aw)))
mb=aw+base.B2i32(vz==vA)
goto ec
b9:nh=0
vY=m.G0
dl=vY-256
m.G0=dl
W= *_i32(a,uint32(l0)+4)
q=b-W
vZ= *_i32(a,uint32(l0)+184)
gf= *_i32(a,uint32(l0)+16)
v0= *_i32(a,uint32(l0)+24)
ni= *_i32(a,uint32(l0)+196)
tF= *_i64(a,uint32(l0)+80)
gg= *_i32(a,uint32(l0)+36)
dm= *_i32(a,uint32(l0)+40)
dn= *_i32(a,uint32(l0)+92)
v1= *_i32(a,uint32(l0)+220)
if v1==nh{goto ee
}
*_i32(a,uint32(l0)+28)=q
yJ= *_i64(a,uint32(b))
bN=base.I32_wrap_i64(int64(uint64(yJ*-3523014627271114752^tF)>>(uint(base.I64_extend_i32_u(56-gg))%64)))
ef:wa= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=wa+bN
gr=3
nK=int32(uint32(bN)>>(uint(gr)%32))&536870880
r=dm+nK
gs=int32(*_u8(a,uint32(r)))
nL=dn+nK<<2
nM=0
A=16843009
I=bN&255*A
wb= *_i32(a,uint32(r)+28)
nN=I^wb
f= -2139062144
J=2113665
ds=24
dt=240
wc= *_i32(a,uint32(r)+24)
nO=wc^I
du=28
gt=8
wd= *_i32(a,uint32(r)+20)
nP=wd^I
we= *_i32(a,uint32(r)+16)
nQ=we^I
wf= *_i32(a,uint32(r)+12)
nR=wf^I
wg= *_i32(a,uint32(r)+8)
nS=wg^I
wh= *_i32(a,uint32(r)+4)
nT=wh^I
wi= *_i32(a,uint32(r))
nU=wi^I
nV=(((int32(uint32((nN|f-A|nN)&f*J)>>(uint(ds)%32))&dt|int32(uint32((nO|f-A|nO)&f*J)>>(uint(du)%32)))<<(uint(gt)%32)|int32(uint32((nP|f-A|nP)&f*J)>>(uint(ds)%32))&dt|int32(uint32((nQ|f-A|nQ)&f*J)>>(uint(du)%32)))<<(uint(gt)%32)|int32(uint32((nR|f-A|nR)&f*J)>>(uint(ds)%32))&dt|int32(uint32((nS|f-A|nS)&f*J)>>(uint(du)%32)))<<(uint(gt)%32)|int32(uint32((nT|f-A|nT)&f*J)>>(uint(ds)%32))&dt|int32(uint32((nU|f-A|nU)&f*J)>>(uint(du)%32))
if nV== -1{bP=nM
goto j
}
nW=int32(1)<<(uint(vZ)%32)
if uint32(nW)<uint32(q-gf){goto eg
}
nX=gf
eh:if v0!=0{goto ei
}
nY=nX
ej:nZ=5
if uint32(nZ)<=uint32(ni){goto ek
}
n0=ni
el:gu=int32(1)<<(uint(n0)%32)
bO=nM
ez=base.I64_extend_i32_u(base.I32_rotr(nV^-1,gs))
em:n1=(base.I32_wrap_i64(base.I64_ctz(ez))+gs)&31
if n1!=0{goto en
}
gv=gu
dv=bO
eo:tG=(ez-1)&ez
if tG==0{bP=dv
goto j
}
if gv!=0{gu=gv
bO=dv
ez=tG
goto em
}
bP=dv
j:n4=31
n5=(gs-1)&n4
if n5!=0{goto ep
}
n6=n4
eq:gw=n6+n5
*_u8(a,uint32(r))=uint8(gw)
*_u8(a,uint32(gw+r))=uint8(bN)
n7= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=n7+1
*_i32(a,uint32(nL+gw<<2))=n7
if bP==0{gC=gr
goto U
}
n8=4
n9=3
oa=c-n9
gx=0
aE=gr
er:gy= *_i32(a,uint32(dl+gx<<2))
gz=W+gy
ob=3
wj= *_i32(a,uint32(gz+aE-ob))
wk= *_i32(a,uint32(b+aE-ob))
if wj!=wk{dx=aE
goto V
}
if uint32(oa)<=uint32(b){goto es
}
oc= *_i32(a,uint32(gz))
od= *_i32(a,uint32(b))
if oc==od{goto et
}
aH=int32(uint32(base.I32_ctz(od^oc))>>3)
W:if uint32(aH)<=uint32(aE){dx=aE
goto V
}
*_i32(a,uint32(h+12))=q+n9-gy
if b+aH==c{gC=aH
goto U
}
dx=aH
V:ok=gx+1
if ok!=bP{gx=ok
aE=dx
goto er
}
gC=dx
U:m.G0=dl+256
i=gC
goto a
b8:md=0
vB=m.G0
c8=vB-256
m.G0=c8
U= *_i32(a,uint32(l0)+4)
p=b-U
vC= *_i32(a,uint32(l0)+184)
fU= *_i32(a,uint32(l0)+16)
vD= *_i32(a,uint32(l0)+24)
me= *_i32(a,uint32(l0)+196)
tD= *_i64(a,uint32(l0)+80)
fV= *_i32(a,uint32(l0)+36)
c9= *_i32(a,uint32(l0)+40)
da= *_i32(a,uint32(l0)+92)
vE= *_i32(a,uint32(l0)+220)
if vE==md{goto eu
}
*_i32(a,uint32(l0)+28)=p
yx= *_i64(a,uint32(b))
bG=base.I32_wrap_i64(int64(uint64(yx*-3523014627271114752^tD)>>(uint(base.I64_extend_i32_u(56-fV))%64)))
ev:vN= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=vN+bG
mG=int32(uint32(bG)>>4)&268435440
V=c9+mG
df=int32(*_u8(a,uint32(V)))
mH=da+mG<<2
mI=0
bH=16843009
dg=bG&255*bH
vO= *_i32(a,uint32(V)+12)
mJ=dg^vO
H= -2139062144
dh=2113665
mK=24
mL=240
vP= *_i32(a,uint32(V)+8)
mM=vP^dg
mN=28
vQ= *_i32(a,uint32(V)+4)
mO=vQ^dg
vR= *_i32(a,uint32(V))
mP=vR^dg
mQ=(int32(uint32((mJ|H-bH|mJ)&H*dh)>>(uint(mK)%32))&mL|int32(uint32((mM|H-bH|mM)&H*dh)>>(uint(mN)%32)))<<8|int32(uint32((mO|H-bH|mO)&H*dh)>>(uint(mK)%32))&mL|int32(uint32((mP|H-bH|mP)&H*dh)>>(uint(mN)%32))
if mQ==65535{bJ=mI
goto k
}
mR=int32(1)<<(uint(vC)%32)
if uint32(mR)<uint32(p-fU){goto ew
}
mS=fU
ex:if vD!=0{goto ey
}
mT=mS
ez:mU=4
if uint32(mU)<=uint32(me){goto eA
}
mV=me
eB:mW=mQ^ -1
mX=15
f5=int32(1)<<(uint(mV)%32)
bI=mI
ey=base.I64_extend_i32_u(int32(int64(int32(uint32(mW&65535)>>(uint(df&mX)%32)))|int64(mW<<(uint((0-df)&mX)%32))))&65535
eC:mY=(base.I32_wrap_i64(base.I64_ctz(ey))+df)&15
if mY!=0{goto eD
}
f6=f5
di=bI
eE:tE=(ey-1)&ey
if tE==0{bJ=di
goto k
}
if f6!=0{f5=f6
bI=di
ey=tE
goto eC
}
bJ=di
k:m1=15
m2=(df-1)&m1
if m2!=0{goto eF
}
m3=m1
eG:f7=m3+m2
*_u8(a,uint32(V))=uint8(f7)
*_u8(a,uint32(f7+V))=uint8(bG)
m4= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=m4+1
*_i32(a,uint32(mH+f7<<2))=m4
if bJ==0{goto eH
}
m5=4
f8=3
m6=c-f8
az=f8
f9=0
eI:ga= *_i32(a,uint32(c8+f9<<2))
gb=U+ga
m7=3
vS= *_i32(a,uint32(gb+az-m7))
vT= *_i32(a,uint32(b+az-m7))
if vS!=vT{dk=az
goto X
}
if uint32(m6)<=uint32(b){goto eJ
}
m8= *_i32(a,uint32(gb))
m9= *_i32(a,uint32(b))
if m8==m9{goto eK
}
aC=int32(uint32(base.I32_ctz(m9^m8))>>3)
Y:if uint32(aC)<=uint32(az){dk=az
goto X
}
*_i32(a,uint32(h+12))=p+f8-ga
if b+aC==c{ge=aC
goto Z
}
dk=aC
X:ng=f9+1
if ng!=bJ{az=dk
f9=ng
goto eI
}
ge=dk
Z:m.G0=c8+256
i=ge
goto a
eu:db=l0+44
bE= *_i32(a,uint32(l0)+28)
if uint32(p-bE)<385{goto eL
}
if uint32(bE)<=4294967199{goto eM
}
fY=da
fZ=c9
eN:ay=p-32
mo=8
mp=1
mq=b+mp
mr=ay+U
ms=mq-mr+mp
if uint32(mo)<=uint32(ms){goto eO
}
mt=ms
eP:if uint32(mr)<=uint32(mq){goto eQ
}
f0=0
eR:if uint32(ay+f0)<=uint32(ay){de=ay
f1=fY
f2=fZ
goto aa
}
vI= *_i32(a,uint32(l0)+36)
yp= *_i64(a,uint32(l0)+80)
dd=ay
mu=f0
eS:yq= *_i64(a,uint32(dd+U))
yr=int64(uint64(yq*-3523014627271114752^yp)>>(uint(base.I64_extend_i32_u(56-vI))%64))
*_u32(a,uint32(db+dd&7<<2))=uint32(yr)
mv=1
mw=mu-mv
if mw!=0{dd=dd+mv
mu=mw
goto eS
}
de=ay
f1=fY
f2=fZ
aa:if uint32(de)<uint32(p){goto eT
}
eU: *_i32(a,uint32(l0)+28)=p
mF=db+p&7<<2
vM= *_i32(a,uint32(mF))
yv= *_i64(a,uint32(p+U)+8)
yw=int64(uint64(yv*-3523014627271114752^tD)>>(uint(base.I64_extend_i32_u(56-fV))%64))
*_u32(a,uint32(mF))=uint32(yw)
bG=vM
goto ev
eL:de=bE
f1=da
f2=c9
goto aa
eM:dc=md
eV:mf=bE+dc
mg=db+mf&7<<2
mh= *_i32(a,uint32(mg))
ym= *_i64(a,uint32(l0)+80)
yn= *_i64(a,uint32(dc+(bE+U+8)))
yo=int64(uint64(ym^yn*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-fV))%64))
*_u32(a,uint32(mg))=uint32(yo)
mi=int32(uint32(mh)>>4)&268435440
fW=c9+mi
mj=15
vF=int32(*_u8(a,uint32(fW)))
mk=(vF-1)&mj
if mk!=0{goto eW
}
ml=mj
eX:fX=ml+mk
*_u8(a,uint32(fW))=uint8(fX)
*_u8(a,uint32(fW+fX))=uint8(mh)
mm=2
*_i32(a,uint32(da+mi<<(uint(mm)%32)+fX<<(uint(mm)%32)))=mf
mn=dc+1
if mn!=96{dc=mn
goto eV
}
vG= *_i32(a,uint32(l0)+40)
vH= *_i32(a,uint32(l0)+92)
fY=vH
fZ=vG
goto eN
eW:ml=0
goto eX
eO:mt=mo
goto eP
eQ:f0=mt
goto eR
eT:vJ= *_i32(a,uint32(l0)+4)
vK= *_i32(a,uint32(l0)+36)
bF=de
eY:mx=db+bF&7<<2
my= *_i32(a,uint32(mx))
ys= *_i64(a,uint32(l0)+80)
yt= *_i64(a,uint32(bF+(vJ+8)))
yu=int64(uint64(ys^yt*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-vK))%64))
*_u32(a,uint32(mx))=uint32(yu)
mz=int32(uint32(my)>>4)&268435440
f3=f2+mz
mA=15
vL=int32(*_u8(a,uint32(f3)))
mB=(vL-1)&mA
if mB!=0{goto eZ
}
mC=mA
e0:f4=mC+mB
*_u8(a,uint32(f3))=uint8(f4)
*_u8(a,uint32(f4+f3))=uint8(my)
mD=2
*_i32(a,uint32(f1+mz<<(uint(mD)%32)+f4<<(uint(mD)%32)))=bF
mE=bF+1
if uint32(mE)<uint32(p){bF=mE
goto eY
}
goto eU
eZ:mC=0
goto e0
ew:mS=p-mR
goto ex
ey:mT=fU
goto ez
eA:mV=mU
goto eB
eD:mZ= *_i32(a,uint32(mH+mY<<2))
if uint32(mZ)<uint32(mT){bJ=bI
goto k
}
*_i32(a,uint32(c8+bI<<2))=mZ
m0=1
f6=f5-m0
di=bI+m0
goto eE
eF:m3=0
goto eG
eH:ge=3
goto Z
ab:if uint32(c-1)<=uint32(aA){aB=aA
gd=bK
goto ac
}
vU=int32(*_u16(a,uint32(bK)))
vV=int32(*_u16(a,uint32(aA)))
if vU!=vV{aB=aA
gd=bK
goto ac
}
ne=2
aB=aA+ne
gd=bK+ne
ac:if uint32(aB)<uint32(c){goto e1
}
nf=aB
e2:aC=nf-b
goto Y
eJ:aA=b
bK=gb
goto ab
eK:dj=0
e3:na=dj+(ga+(U+m5))
gc=dj+(b+m5)
if uint32(m6)<=uint32(gc){aA=gc
bK=na
goto ab
}
nb=dj+4
nc= *_i32(a,uint32(na))
nd= *_i32(a,uint32(gc))
if nc==nd{dj=nb
goto e3
}
aC=int32(uint32(base.I32_ctz(nd^nc))>>3)+nb
goto Y
e1:vW=int32(*_u8(a,uint32(gd)))
vX=int32(*_u8(a,uint32(aB)))
nf=aB+base.B2i32(vW==vX)
goto e2
ee:do=l0+44
bL= *_i32(a,uint32(l0)+28)
if uint32(q-bL)<385{goto e4
}
if uint32(bL)<=4294967199{goto e5
}
gj=dn
gk=dm
e6:aD=q-32
ns=8
nt=1
nu=b+nt
nv=aD+W
nw=nu-nv+nt
if uint32(ns)<=uint32(nw){goto e7
}
nx=nw
e8:if uint32(nv)<=uint32(nu){goto e9
}
gl=0
fa:if uint32(aD+gl)<=uint32(aD){dr=aD
gm=gj
gn=gk
goto ad
}
v5= *_i32(a,uint32(l0)+36)
yB= *_i64(a,uint32(l0)+80)
dq=aD
ny=gl
fb:yC= *_i64(a,uint32(dq+W))
yD=int64(uint64(yC*-3523014627271114752^yB)>>(uint(base.I64_extend_i32_u(56-v5))%64))
*_u32(a,uint32(do+dq&7<<2))=uint32(yD)
nz=1
nA=ny-nz
if nA!=0{dq=dq+nz
ny=nA
goto fb
}
dr=aD
gm=gj
gn=gk
ad:if uint32(dr)<uint32(q){goto fc
}
fd: *_i32(a,uint32(l0)+28)=q
nJ=do+q&7<<2
v9= *_i32(a,uint32(nJ))
yH= *_i64(a,uint32(q+W)+8)
yI=int64(uint64(yH*-3523014627271114752^tF)>>(uint(base.I64_extend_i32_u(56-gg))%64))
*_u32(a,uint32(nJ))=uint32(yI)
bN=v9
goto ef
e4:dr=bL
gm=dn
gn=dm
goto ad
e5:dp=nh
fe:nj=bL+dp
nk=do+nj&7<<2
nl= *_i32(a,uint32(nk))
yy= *_i64(a,uint32(l0)+80)
yz= *_i64(a,uint32(dp+(bL+W+8)))
yA=int64(uint64(yy^yz*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-gg))%64))
*_u32(a,uint32(nk))=uint32(yA)
nm=int32(uint32(nl)>>3)&536870880
gh=dm+nm
nn=31
v2=int32(*_u8(a,uint32(gh)))
no=(v2-1)&nn
if no!=0{goto ff
}
np=nn
fg:gi=np+no
*_u8(a,uint32(gh))=uint8(gi)
*_u8(a,uint32(gi+gh))=uint8(nl)
nq=2
*_i32(a,uint32(dn+nm<<(uint(nq)%32)+gi<<(uint(nq)%32)))=nj
nr=dp+1
if nr!=96{dp=nr
goto fe
}
v3= *_i32(a,uint32(l0)+40)
v4= *_i32(a,uint32(l0)+92)
gj=v4
gk=v3
goto e6
ff:np=0
goto fg
e7:nx=ns
goto e8
e9:gl=nx
goto fa
fc:v6= *_i32(a,uint32(l0)+4)
v7= *_i32(a,uint32(l0)+36)
bM=dr
fh:nB=do+bM&7<<2
nC= *_i32(a,uint32(nB))
yE= *_i64(a,uint32(l0)+80)
yF= *_i64(a,uint32(bM+(v6+8)))
yG=int64(uint64(yE^yF*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-v7))%64))
*_u32(a,uint32(nB))=uint32(yG)
nD=int32(uint32(nC)>>3)&536870880
gp=gn+nD
nE=31
v8=int32(*_u8(a,uint32(gp)))
nF=(v8-1)&nE
if nF!=0{goto fi
}
nG=nE
fj:gq=nG+nF
*_u8(a,uint32(gp))=uint8(gq)
*_u8(a,uint32(gp+gq))=uint8(nC)
nH=2
*_i32(a,uint32(gm+nD<<(uint(nH)%32)+gq<<(uint(nH)%32)))=bM
nI=bM+1
if uint32(nI)<uint32(q){bM=nI
goto fh
}
goto fd
fi:nG=0
goto fj
eg:nX=q-nW
goto eh
ei:nY=gf
goto ej
ek:n0=nZ
goto el
en:n2= *_i32(a,uint32(nL+n1<<2))
if uint32(n2)<uint32(nY){bP=bO
goto j
}
*_i32(a,uint32(dl+bO<<2))=n2
n3=1
gv=gu-n3
dv=bO+n3
goto eo
ep:n6=0
goto eq
ae:if uint32(c-1)<=uint32(aF){aG=aF
gB=bQ
goto af
}
wl=int32(*_u16(a,uint32(bQ)))
wm=int32(*_u16(a,uint32(aF)))
if wl!=wm{aG=aF
gB=bQ
goto af
}
oi=2
aG=aF+oi
gB=bQ+oi
af:if uint32(aG)<uint32(c){goto fk
}
oj=aG
fl:aH=oj-b
goto W
es:aF=b
bQ=gz
goto ae
et:dw=0
fm:oe=dw+(gy+(W+n8))
gA=dw+(b+n8)
if uint32(oa)<=uint32(gA){aF=gA
bQ=oe
goto ae
}
of=dw+4
og= *_i32(a,uint32(oe))
oh= *_i32(a,uint32(gA))
if og==oh{dw=of
goto fm
}
aH=int32(uint32(base.I32_ctz(oh^og))>>3)+of
goto W
fk:wn=int32(*_u8(a,uint32(gB)))
wo=int32(*_u8(a,uint32(aG)))
oj=aG+base.B2i32(wn==wo)
goto fl
ca:om=s-ol
goto cb
cc:op=on
goto cd
ce:dB=l0+44
bR= *_i32(a,uint32(l0)+28)
if uint32(s-bR)<385{goto fn
}
if uint32(bR)<=4294967199{goto fo
}
gH=dz
gI=dA
fp:aI=s-32
oA=8
oB=1
oC=b+oB
oD=aI+X
oE=oC-oD+oB
if uint32(oA)<=uint32(oE){goto fq
}
oF=oE
fr:if uint32(oD)<=uint32(oC){goto fs
}
gJ=0
ft:if uint32(aI+gJ)<=uint32(aI){dE=aI
gK=gH
gL=gI
goto ag
}
ww= *_i32(a,uint32(l0)+36)
yN= *_i64(a,uint32(l0)+80)
dD=aI
oG=gJ
fu:yO= *_i64(a,uint32(dD+X))
yP=int64(uint64(yO*-3523014627271114752^yN)>>(uint(base.I64_extend_i32_u(56-ww))%64))
*_u32(a,uint32(dB+dD&7<<2))=uint32(yP)
oH=1
oI=oG-oH
if oI!=0{dD=dD+oH
oG=oI
goto fu
}
dE=aI
gK=gH
gL=gI
ag:if uint32(dE)<uint32(s){goto fv
}
fw: *_i32(a,uint32(l0)+28)=s
oS=dB+s&7<<2
wA= *_i32(a,uint32(oS))
yT= *_i64(a,uint32(s+X)+8)
yU=int64(uint64(yT*-3523014627271114752^tH)>>(uint(base.I64_extend_i32_u(56-gE))%64))
*_u32(a,uint32(oS))=uint32(yU)
bT=wA
goto cf
fn:dE=bR
gK=dz
gL=dA
goto ag
fo:dC=0
fx:oq=bR+dC
or=2
os=dB+oq&7<<(uint(or)%32)
ot= *_i32(a,uint32(os))
yK= *_i64(a,uint32(l0)+80)
yL= *_i64(a,uint32(dC+(bR+X+8)))
yM=int64(uint64(yK^yL*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-gE))%64))
*_u32(a,uint32(os))=uint32(yM)
ou=int32(uint32(ot)>>(uint(or)%32))&1073741760
gF=dz+ou
ov=63
wt=int32(*_u8(a,uint32(gF)))
ow=(wt-1)&ov
if ow!=0{goto fy
}
ox=ov
fz:gG=ox+ow
*_u8(a,uint32(gF))=uint8(gG)
*_u8(a,uint32(gF+gG))=uint8(ot)
oy=2
*_i32(a,uint32(dA+ou<<(uint(oy)%32)+gG<<(uint(oy)%32)))=oq
oz=dC+1
if oz!=96{dC=oz
goto fx
}
wu= *_i32(a,uint32(l0)+92)
wv= *_i32(a,uint32(l0)+40)
gH=wv
gI=wu
goto fp
fy:ox=0
goto fz
fq:oF=oA
goto fr
fs:gJ=oF
goto ft
fv:wx= *_i32(a,uint32(l0)+4)
wy= *_i32(a,uint32(l0)+36)
bS=dE
fA:oJ=2
oK=dB+bS&7<<(uint(oJ)%32)
oL= *_i32(a,uint32(oK))
yQ= *_i64(a,uint32(l0)+80)
yR= *_i64(a,uint32(bS+(wx+8)))
yS=int64(uint64(yQ^yR*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-wy))%64))
*_u32(a,uint32(oK))=uint32(yS)
oM=int32(uint32(oL)>>(uint(oJ)%32))&1073741760
gM=gK+oM
oN=63
wz=int32(*_u8(a,uint32(gM)))
oO=(wz-1)&oN
if oO!=0{goto fB
}
oP=oN
fC:gN=oP+oO
*_u8(a,uint32(gM))=uint8(gN)
*_u8(a,uint32(gM+gN))=uint8(oL)
oQ=2
*_i32(a,uint32(gL+oM<<(uint(oQ)%32)+gN<<(uint(oQ)%32)))=bS
oR=bS+1
if uint32(oR)<uint32(s){bS=oR
goto fA
}
goto fw
fB:oP=0
goto fC
cg:oT=gD
goto ch
ck:o5= *_i32(a,uint32(o2+o4<<2))
if uint32(o5)<uint32(oT){bV=bU
goto f
}
*_i32(a,uint32(dy+bU<<2))=o5
o6=1
dH=bU+o6
gR=gQ-o6
goto cl
cm:o9=0
goto cn
co:gZ=3
goto B
ah:if uint32(c-1)<=uint32(aK){aL=aK
gY=bW
goto ai
}
wG=int32(*_u16(a,uint32(bW)))
wH=int32(*_u16(a,uint32(aK)))
if wG!=wH{aL=aK
gY=bW
goto ai
}
pk=2
aL=aK+pk
gY=bW+pk
ai:if uint32(aL)<uint32(c){goto fD
}
pl=aL
fE:aM=pl-b
goto A
cq:aK=b
bW=gW
goto ah
cr:dI=0
fF:pg=gV+(X+pb)+dI
gX=dI+(b+pb)
if uint32(pc)<=uint32(gX){aK=gX
bW=pg
goto ah
}
ph=dI+4
pi= *_i32(a,uint32(pg))
pj= *_i32(a,uint32(gX))
if pi==pj{dI=ph
goto fF
}
aM=int32(uint32(base.I32_ctz(pj^pi))>>3)+ph
goto A
fD:wI=int32(*_u8(a,uint32(gY)))
wJ=int32(*_u8(a,uint32(aL)))
pl=aL+base.B2i32(wI==wJ)
goto fE
bH:qr=0
w7=m.G0
dX=w7-256
m.G0=dX
aa= *_i32(a,uint32(l0)+4)
u=b-aa
w8= *_i32(a,uint32(l0)+184)
hl= *_i32(a,uint32(l0)+16)
w9= *_i32(a,uint32(l0)+24)
qs= *_i32(a,uint32(l0)+196)
tM= *_i64(a,uint32(l0)+80)
hm= *_i32(a,uint32(l0)+36)
dY= *_i32(a,uint32(l0)+40)
dZ= *_i32(a,uint32(l0)+92)
xa= *_i32(a,uint32(l0)+220)
if xa==qr{goto fG
}
*_i32(a,uint32(l0)+28)=u
zj= *_i64(a,uint32(b))
b6=base.I32_wrap_i64(int64(uint64(zj*-3523014627193847808^tM)>>(uint(base.I64_extend_i32_u(56-hm))%64)))
fH:xj= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=xj+b6
hw=3
qU=int32(uint32(b6)>>(uint(hw)%32))&536870880
v=dY+qU
hx=int32(*_u8(a,uint32(v)))
qV=dZ+qU<<2
qW=0
B=16843009
L=b6&255*B
xk= *_i32(a,uint32(v)+28)
qX=L^xk
g= -2139062144
N=2113665
d4=24
d5=240
xl= *_i32(a,uint32(v)+24)
qY=xl^L
d6=28
hy=8
xm= *_i32(a,uint32(v)+20)
qZ=xm^L
xn= *_i32(a,uint32(v)+16)
q0=xn^L
xo= *_i32(a,uint32(v)+12)
q1=xo^L
xp= *_i32(a,uint32(v)+8)
q2=xp^L
xq= *_i32(a,uint32(v)+4)
q3=xq^L
xr= *_i32(a,uint32(v))
q4=xr^L
q5=(((int32(uint32((qX|g-B|qX)&g*N)>>(uint(d4)%32))&d5|int32(uint32((qY|g-B|qY)&g*N)>>(uint(d6)%32)))<<(uint(hy)%32)|int32(uint32((qZ|g-B|qZ)&g*N)>>(uint(d4)%32))&d5|int32(uint32((q0|g-B|q0)&g*N)>>(uint(d6)%32)))<<(uint(hy)%32)|int32(uint32((q1|g-B|q1)&g*N)>>(uint(d4)%32))&d5|int32(uint32((q2|g-B|q2)&g*N)>>(uint(d6)%32)))<<(uint(hy)%32)|int32(uint32((q3|g-B|q3)&g*N)>>(uint(d4)%32))&d5|int32(uint32((q4|g-B|q4)&g*N)>>(uint(d6)%32))
if q5== -1{b8=qW
goto l
}
q6=int32(1)<<(uint(w8)%32)
if uint32(q6)<uint32(u-hl){goto fI
}
q7=hl
fJ:if w9!=0{goto fK
}
q8=q7
fL:q9=5
if uint32(q9)<=uint32(qs){goto fM
}
ra=qs
fN:hz=int32(1)<<(uint(ra)%32)
b7=qW
eC=base.I64_extend_i32_u(base.I32_rotr(q5^-1,hx))
fO:rb=(base.I32_wrap_i64(base.I64_ctz(eC))+hx)&31
if rb!=0{goto fP
}
hA=hz
d7=b7
fQ:tN=(eC-1)&eC
if tN==0{b8=d7
goto l
}
if hA!=0{hz=hA
b7=d7
eC=tN
goto fO
}
b8=d7
l:re=31
rf=(hx-1)&re
if rf!=0{goto fR
}
rg=re
fS:hB=rg+rf
*_u8(a,uint32(v))=uint8(hB)
*_u8(a,uint32(hB+v))=uint8(b6)
rh= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=rh+1
*_i32(a,uint32(qV+hB<<2))=rh
if b8==0{hH=hw
goto aj
}
ri=4
rj=3
rk=c-rj
hC=0
aT=hw
fT:hD= *_i32(a,uint32(dX+hC<<2))
hE=aa+hD
rl=3
xs= *_i32(a,uint32(hE+aT-rl))
xt= *_i32(a,uint32(b+aT-rl))
if xs!=xt{d9=aT
goto ak
}
if uint32(rk)<=uint32(b){goto fU
}
rm= *_i32(a,uint32(hE))
rn= *_i32(a,uint32(b))
if rm==rn{goto fV
}
aW=int32(uint32(base.I32_ctz(rn^rm))>>3)
al:if uint32(aW)<=uint32(aT){d9=aT
goto ak
}
*_i32(a,uint32(h+12))=u+rj-hD
if b+aW==c{hH=aW
goto aj
}
d9=aW
ak:ru=hC+1
if ru!=b8{hC=ru
aT=d9
goto fT
}
hH=d9
aj:m.G0=dX+256
i=hH
goto a
bG:pn=0
wK=m.G0
dK=wK-256
m.G0=dK
Y= *_i32(a,uint32(l0)+4)
t=b-Y
wL= *_i32(a,uint32(l0)+184)
g0= *_i32(a,uint32(l0)+16)
wM= *_i32(a,uint32(l0)+24)
po= *_i32(a,uint32(l0)+196)
tK= *_i64(a,uint32(l0)+80)
g1= *_i32(a,uint32(l0)+36)
dL= *_i32(a,uint32(l0)+40)
dM= *_i32(a,uint32(l0)+92)
wN= *_i32(a,uint32(l0)+220)
if wN==pn{goto fW
}
*_i32(a,uint32(l0)+28)=t
y7= *_i64(a,uint32(b))
bZ=base.I32_wrap_i64(int64(uint64(y7*-3523014627193847808^tK)>>(uint(base.I64_extend_i32_u(56-g1))%64)))
fX:wW= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=wW+bZ
pQ=int32(uint32(bZ)>>4)&268435440
Z=dL+pQ
dR=int32(*_u8(a,uint32(Z)))
pR=dM+pQ<<2
pS=0
b0=16843009
dS=bZ&255*b0
wX= *_i32(a,uint32(Z)+12)
pT=dS^wX
K= -2139062144
dT=2113665
pU=24
pV=240
wY= *_i32(a,uint32(Z)+8)
pW=wY^dS
pX=28
wZ= *_i32(a,uint32(Z)+4)
pY=wZ^dS
w0= *_i32(a,uint32(Z))
pZ=w0^dS
p0=(int32(uint32((pT|K-b0|pT)&K*dT)>>(uint(pU)%32))&pV|int32(uint32((pW|K-b0|pW)&K*dT)>>(uint(pX)%32)))<<8|int32(uint32((pY|K-b0|pY)&K*dT)>>(uint(pU)%32))&pV|int32(uint32((pZ|K-b0|pZ)&K*dT)>>(uint(pX)%32))
if p0==65535{b2=pS
goto m
}
p1=int32(1)<<(uint(wL)%32)
if uint32(p1)<uint32(t-g0){goto fY
}
p2=g0
fZ:if wM!=0{goto f0
}
p3=p2
f1:p4=4
if uint32(p4)<=uint32(po){goto f2
}
p5=po
f3:p6=p0^ -1
p7=15
hb=int32(1)<<(uint(p5)%32)
b1=pS
eB=base.I64_extend_i32_u(int32(int64(int32(uint32(p6&65535)>>(uint(dR&p7)%32)))|int64(p6<<(uint((0-dR)&p7)%32))))&65535
f4:p8=(base.I32_wrap_i64(base.I64_ctz(eB))+dR)&15
if p8!=0{goto f5
}
hc=hb
dU=b1
f6:tL=(eB-1)&eB
if tL==0{b2=dU
goto m
}
if hc!=0{hb=hc
b1=dU
eB=tL
goto f4
}
b2=dU
m:qb=15
qc=(dR-1)&qb
if qc!=0{goto f7
}
qd=qb
f8:hd=qd+qc
*_u8(a,uint32(Z))=uint8(hd)
*_u8(a,uint32(hd+Z))=uint8(bZ)
qe= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=qe+1
*_i32(a,uint32(pR+hd<<2))=qe
if b2==0{goto f9
}
qf=4
he=3
qg=c-he
aO=he
hf=0
ga:hg= *_i32(a,uint32(dK+hf<<2))
hh=Y+hg
qh=3
w1= *_i32(a,uint32(hh+aO-qh))
w2= *_i32(a,uint32(b+aO-qh))
if w1!=w2{dW=aO
goto am
}
if uint32(qg)<=uint32(b){goto gb
}
qi= *_i32(a,uint32(hh))
qj= *_i32(a,uint32(b))
if qi==qj{goto gc
}
aR=int32(uint32(base.I32_ctz(qj^qi))>>3)
an:if uint32(aR)<=uint32(aO){dW=aO
goto am
}
*_i32(a,uint32(h+12))=t+he-hg
if b+aR==c{hk=aR
goto ao
}
dW=aR
am:qq=hf+1
if qq!=b2{aO=dW
hf=qq
goto ga
}
hk=dW
ao:m.G0=dK+256
i=hk
goto a
fW:dN=l0+44
bX= *_i32(a,uint32(l0)+28)
if uint32(t-bX)<385{goto gd
}
if uint32(bX)<=4294967199{goto ge
}
g4=dM
g5=dL
gf:aN=t-32
py=8
pz=1
pA=b+pz
pB=aN+Y
pC=pA-pB+pz
if uint32(py)<=uint32(pC){goto gg
}
pD=pC
gh:if uint32(pB)<=uint32(pA){goto gi
}
g6=0
gj:if uint32(aN+g6)<=uint32(aN){dQ=aN
g7=g4
g8=g5
goto ap
}
wR= *_i32(a,uint32(l0)+36)
yZ= *_i64(a,uint32(l0)+80)
dP=aN
pE=g6
gk:y0= *_i64(a,uint32(dP+Y))
y1=int64(uint64(y0*-3523014627193847808^yZ)>>(uint(base.I64_extend_i32_u(56-wR))%64))
*_u32(a,uint32(dN+dP&7<<2))=uint32(y1)
pF=1
pG=pE-pF
if pG!=0{dP=dP+pF
pE=pG
goto gk
}
dQ=aN
g7=g4
g8=g5
ap:if uint32(dQ)<uint32(t){goto gl
}
gm: *_i32(a,uint32(l0)+28)=t
pP=dN+t&7<<2
wV= *_i32(a,uint32(pP))
y5= *_i64(a,uint32(t+Y)+8)
y6=int64(uint64(y5*-3523014627193847808^tK)>>(uint(base.I64_extend_i32_u(56-g1))%64))
*_u32(a,uint32(pP))=uint32(y6)
bZ=wV
goto fX
gd:dQ=bX
g7=dM
g8=dL
goto ap
ge:dO=pn
gn:pp=bX+dO
pq=dN+pp&7<<2
pr= *_i32(a,uint32(pq))
yW= *_i64(a,uint32(l0)+80)
yX= *_i64(a,uint32(dO+(bX+Y+8)))
yY=int64(uint64(yW^yX*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-g1))%64))
*_u32(a,uint32(pq))=uint32(yY)
ps=int32(uint32(pr)>>4)&268435440
g2=dL+ps
pt=15
wO=int32(*_u8(a,uint32(g2)))
pu=(wO-1)&pt
if pu!=0{goto gp
}
pv=pt
gq:g3=pv+pu
*_u8(a,uint32(g2))=uint8(g3)
*_u8(a,uint32(g2+g3))=uint8(pr)
pw=2
*_i32(a,uint32(dM+ps<<(uint(pw)%32)+g3<<(uint(pw)%32)))=pp
px=dO+1
if px!=96{dO=px
goto gn
}
wP= *_i32(a,uint32(l0)+40)
wQ= *_i32(a,uint32(l0)+92)
g4=wQ
g5=wP
goto gf
gp:pv=0
goto gq
gg:pD=py
goto gh
gi:g6=pD
goto gj
gl:wS= *_i32(a,uint32(l0)+4)
wT= *_i32(a,uint32(l0)+36)
bY=dQ
gr:pH=dN+bY&7<<2
pI= *_i32(a,uint32(pH))
y2= *_i64(a,uint32(l0)+80)
y3= *_i64(a,uint32(bY+(wS+8)))
y4=int64(uint64(y2^y3*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-wT))%64))
*_u32(a,uint32(pH))=uint32(y4)
pJ=int32(uint32(pI)>>4)&268435440
g9=g8+pJ
pK=15
wU=int32(*_u8(a,uint32(g9)))
pL=(wU-1)&pK
if pL!=0{goto gs
}
pM=pK
gt:ha=pM+pL
*_u8(a,uint32(g9))=uint8(ha)
*_u8(a,uint32(ha+g9))=uint8(pI)
pN=2
*_i32(a,uint32(g7+pJ<<(uint(pN)%32)+ha<<(uint(pN)%32)))=bY
pO=bY+1
if uint32(pO)<uint32(t){bY=pO
goto gr
}
goto gm
gs:pM=0
goto gt
fY:p2=t-p1
goto fZ
f0:p3=g0
goto f1
f2:p5=p4
goto f3
f5:p9= *_i32(a,uint32(pR+p8<<2))
if uint32(p9)<uint32(p3){b2=b1
goto m
}
*_i32(a,uint32(dK+b1<<2))=p9
qa=1
hc=hb-qa
dU=b1+qa
goto f6
f7:qd=0
goto f8
f9:hk=3
goto ao
aq:if uint32(c-1)<=uint32(aP){aQ=aP
hj=b3
goto ar
}
w3=int32(*_u16(a,uint32(b3)))
w4=int32(*_u16(a,uint32(aP)))
if w3!=w4{aQ=aP
hj=b3
goto ar
}
qo=2
aQ=aP+qo
hj=b3+qo
ar:if uint32(aQ)<uint32(c){goto gu
}
qp=aQ
gv:aR=qp-b
goto an
gb:aP=b
b3=hh
goto aq
gc:dV=0
gw:qk=dV+(hg+(Y+qf))
hi=dV+(b+qf)
if uint32(qg)<=uint32(hi){aP=hi
b3=qk
goto aq
}
ql=dV+4
qm= *_i32(a,uint32(qk))
qn= *_i32(a,uint32(hi))
if qm==qn{dV=ql
goto gw
}
aR=int32(uint32(base.I32_ctz(qn^qm))>>3)+ql
goto an
gu:w5=int32(*_u8(a,uint32(hj)))
w6=int32(*_u8(a,uint32(aQ)))
qp=aQ+base.B2i32(w5==w6)
goto gv
fG:d0=l0+44
b4= *_i32(a,uint32(l0)+28)
if uint32(u-b4)<385{goto gx
}
if uint32(b4)<=4294967199{goto gy
}
hp=dZ
hq=dY
gz:aS=u-32
qC=8
qD=1
qE=b+qD
qF=aS+aa
qG=qE-qF+qD
if uint32(qC)<=uint32(qG){goto gA
}
qH=qG
gB:if uint32(qF)<=uint32(qE){goto gC
}
hr=0
gD:if uint32(aS+hr)<=uint32(aS){d3=aS
hs=hp
ht=hq
goto as
}
xe= *_i32(a,uint32(l0)+36)
zb= *_i64(a,uint32(l0)+80)
d2=aS
qI=hr
gE:zc= *_i64(a,uint32(d2+aa))
zd=int64(uint64(zc*-3523014627193847808^zb)>>(uint(base.I64_extend_i32_u(56-xe))%64))
*_u32(a,uint32(d0+d2&7<<2))=uint32(zd)
qJ=1
qK=qI-qJ
if qK!=0{d2=d2+qJ
qI=qK
goto gE
}
d3=aS
hs=hp
ht=hq
as:if uint32(d3)<uint32(u){goto gF
}
gG: *_i32(a,uint32(l0)+28)=u
qT=d0+u&7<<2
xi= *_i32(a,uint32(qT))
zh= *_i64(a,uint32(u+aa)+8)
zi=int64(uint64(zh*-3523014627193847808^tM)>>(uint(base.I64_extend_i32_u(56-hm))%64))
*_u32(a,uint32(qT))=uint32(zi)
b6=xi
goto fH
gx:d3=b4
hs=dZ
ht=dY
goto as
gy:d1=qr
gH:qt=b4+d1
qu=d0+qt&7<<2
qv= *_i32(a,uint32(qu))
y8= *_i64(a,uint32(l0)+80)
y9= *_i64(a,uint32(d1+(b4+aa+8)))
za=int64(uint64(y8^y9*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-hm))%64))
*_u32(a,uint32(qu))=uint32(za)
qw=int32(uint32(qv)>>3)&536870880
hn=dY+qw
qx=31
xb=int32(*_u8(a,uint32(hn)))
qy=(xb-1)&qx
if qy!=0{goto gI
}
qz=qx
gJ:ho=qz+qy
*_u8(a,uint32(hn))=uint8(ho)
*_u8(a,uint32(ho+hn))=uint8(qv)
qA=2
*_i32(a,uint32(dZ+qw<<(uint(qA)%32)+ho<<(uint(qA)%32)))=qt
qB=d1+1
if qB!=96{d1=qB
goto gH
}
xc= *_i32(a,uint32(l0)+40)
xd= *_i32(a,uint32(l0)+92)
hp=xd
hq=xc
goto gz
gI:qz=0
goto gJ
gA:qH=qC
goto gB
gC:hr=qH
goto gD
gF:xf= *_i32(a,uint32(l0)+4)
xg= *_i32(a,uint32(l0)+36)
b5=d3
gK:qL=d0+b5&7<<2
qM= *_i32(a,uint32(qL))
ze= *_i64(a,uint32(l0)+80)
zf= *_i64(a,uint32(b5+(xf+8)))
zg=int64(uint64(ze^zf*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-xg))%64))
*_u32(a,uint32(qL))=uint32(zg)
qN=int32(uint32(qM)>>3)&536870880
hu=ht+qN
qO=31
xh=int32(*_u8(a,uint32(hu)))
qP=(xh-1)&qO
if qP!=0{goto gL
}
qQ=qO
gM:hv=qQ+qP
*_u8(a,uint32(hu))=uint8(hv)
*_u8(a,uint32(hu+hv))=uint8(qM)
qR=2
*_i32(a,uint32(hs+qN<<(uint(qR)%32)+hv<<(uint(qR)%32)))=b5
qS=b5+1
if uint32(qS)<uint32(u){b5=qS
goto gK
}
goto gG
gL:qQ=0
goto gM
fI:q7=u-q6
goto fJ
fK:q8=hl
goto fL
fM:ra=q9
goto fN
fP:rc= *_i32(a,uint32(qV+rb<<2))
if uint32(rc)<uint32(q8){b8=b7
goto l
}
*_i32(a,uint32(dX+b7<<2))=rc
rd=1
hA=hz-rd
d7=b7+rd
goto fQ
fR:rg=0
goto fS
at:if uint32(c-1)<=uint32(aU){aV=aU
hG=b9
goto au
}
xu=int32(*_u16(a,uint32(b9)))
xv=int32(*_u16(a,uint32(aU)))
if xu!=xv{aV=aU
hG=b9
goto au
}
rs=2
aV=aU+rs
hG=b9+rs
au:if uint32(aV)<uint32(c){goto gN
}
rt=aV
gO:aW=rt-b
goto al
fU:aU=b
b9=hE
goto at
fV:d8=0
gP:ro=d8+(hD+(aa+ri))
hF=d8+(b+ri)
if uint32(rk)<=uint32(hF){aU=hF
b9=ro
goto at
}
rp=d8+4
rq= *_i32(a,uint32(ro))
rr= *_i32(a,uint32(hF))
if rq==rr{d8=rp
goto gP
}
aW=int32(uint32(base.I32_ctz(rr^rq))>>3)+rp
goto al
gN:xw=int32(*_u8(a,uint32(hG)))
xx=int32(*_u8(a,uint32(aV)))
rt=aV+base.B2i32(xw==xx)
goto gO
bI:rw=w-rv
goto bJ
bK:rz=rx
goto bL
bM:ed=l0+44
ca= *_i32(a,uint32(l0)+28)
if uint32(w-ca)<385{goto gQ
}
if uint32(ca)<=4294967199{goto gR
}
hM=eb
hN=ec
gS:aX=w-32
rK=8
rL=1
rM=b+rL
rN=aX+ab
rO=rM-rN+rL
if uint32(rK)<=uint32(rO){goto gT
}
rP=rO
gU:if uint32(rN)<=uint32(rM){goto gV
}
hO=0
gW:if uint32(aX+hO)<=uint32(aX){eg=aX
hP=hM
hQ=hN
goto av
}
xF= *_i32(a,uint32(l0)+36)
zn= *_i64(a,uint32(l0)+80)
ef=aX
rQ=hO
gX:zo= *_i64(a,uint32(ef+ab))
zp=int64(uint64(zo*-3523014627193847808^zn)>>(uint(base.I64_extend_i32_u(56-xF))%64))
*_u32(a,uint32(ed+ef&7<<2))=uint32(zp)
rR=1
rS=rQ-rR
if rS!=0{ef=ef+rR
rQ=rS
goto gX
}
eg=aX
hP=hM
hQ=hN
av:if uint32(eg)<uint32(w){goto gY
}
gZ: *_i32(a,uint32(l0)+28)=w
r2=ed+w&7<<2
xJ= *_i32(a,uint32(r2))
zt= *_i64(a,uint32(w+ab)+8)
zu=int64(uint64(zt*-3523014627193847808^tO)>>(uint(base.I64_extend_i32_u(56-hJ))%64))
*_u32(a,uint32(r2))=uint32(zu)
cc=xJ
goto bN
gQ:eg=ca
hP=eb
hQ=ec
goto av
gR:ee=0
g0:rA=ca+ee
rB=2
rC=ed+rA&7<<(uint(rB)%32)
rD= *_i32(a,uint32(rC))
zk= *_i64(a,uint32(l0)+80)
zl= *_i64(a,uint32(ee+(ca+ab+8)))
zm=int64(uint64(zk^zl*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-hJ))%64))
*_u32(a,uint32(rC))=uint32(zm)
rE=int32(uint32(rD)>>(uint(rB)%32))&1073741760
hK=eb+rE
rF=63
xC=int32(*_u8(a,uint32(hK)))
rG=(xC-1)&rF
if rG!=0{goto g1
}
rH=rF
g2:hL=rH+rG
*_u8(a,uint32(hK))=uint8(hL)
*_u8(a,uint32(hK+hL))=uint8(rD)
rI=2
*_i32(a,uint32(ec+rE<<(uint(rI)%32)+hL<<(uint(rI)%32)))=rA
rJ=ee+1
if rJ!=96{ee=rJ
goto g0
}
xD= *_i32(a,uint32(l0)+92)
xE= *_i32(a,uint32(l0)+40)
hM=xE
hN=xD
goto gS
g1:rH=0
goto g2
gT:rP=rK
goto gU
gV:hO=rP
goto gW
gY:xG= *_i32(a,uint32(l0)+4)
xH= *_i32(a,uint32(l0)+36)
cb=eg
g3:rT=2
rU=ed+cb&7<<(uint(rT)%32)
rV= *_i32(a,uint32(rU))
zq= *_i64(a,uint32(l0)+80)
zr= *_i64(a,uint32(cb+(xG+8)))
zs=int64(uint64(zq^zr*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-xH))%64))
*_u32(a,uint32(rU))=uint32(zs)
rW=int32(uint32(rV)>>(uint(rT)%32))&1073741760
hR=hP+rW
rX=63
xI=int32(*_u8(a,uint32(hR)))
rY=(xI-1)&rX
if rY!=0{goto g4
}
rZ=rX
g5:hS=rZ+rY
*_u8(a,uint32(hR))=uint8(hS)
*_u8(a,uint32(hR+hS))=uint8(rV)
r0=2
*_i32(a,uint32(hQ+rW<<(uint(r0)%32)+hS<<(uint(r0)%32)))=cb
r1=cb+1
if uint32(r1)<uint32(w){cb=r1
goto g3
}
goto gZ
g4:rZ=0
goto g5
bO:r3=hI
goto bP
bS:sf= *_i32(a,uint32(sc+se<<2))
if uint32(sf)<uint32(r3){ce=cd
goto e
}
*_i32(a,uint32(ea+cd<<2))=sf
sg=1
ej=cd+sg
hW=hV-sg
goto bT
bU:sj=0
goto bV
bW:h4=3
goto w
aw:if uint32(c-1)<=uint32(aZ){a0=aZ
h3=cf
goto ax
}
xP=int32(*_u16(a,uint32(cf)))
xQ=int32(*_u16(a,uint32(aZ)))
if xP!=xQ{a0=aZ
h3=cf
goto ax
}
su=2
a0=aZ+su
h3=cf+su
ax:if uint32(a0)<uint32(c){goto g6
}
sv=a0
g7:a1=sv-b
goto v
bY:aZ=b
cf=h1
goto aw
bZ:ek=0
g8:sq=h0+(ab+sl)+ek
h2=ek+(b+sl)
if uint32(sm)<=uint32(h2){aZ=h2
cf=sq
goto aw
}
sr=ek+4
ss= *_i32(a,uint32(sq))
st= *_i32(a,uint32(h2))
if ss==st{ek=sr
goto g8
}
a1=int32(uint32(base.I32_ctz(st^ss))>>3)+sr
goto v
g6:xR=int32(*_u8(a,uint32(h3)))
xS=int32(*_u8(a,uint32(a0)))
sv=a0+base.B2i32(xR==xS)
goto g7
b0:sx=b-d
*_i32(a,uint32(l0)+220)=base.B2i32(2047<uint32(sx))
bb=d
bc=b+int32(uint32(sx)>>8)+1
bd=D
be=cv
goto b
b1:en=i
C=b
h8=a2
cj=cv
eo=D
goto q
b2:ch=i
ci=b
goto c
b3:ch=i
ci=b
goto c
b5:ch=h5
ci=em
goto c
ay:x6= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=x6+ac
x7= *_i32(a,uint32(l1)+4)
ae=x7
goto r
bi:zw= *_i64(a,uint32(d))
zx= *_i64(a,uint32(d)+8)
*_i64(a,uint32(ad)+8)=zx
*_i64(a,uint32(ad))=zw
if uint32(ac)<17{goto ay
}
zy= *_i64(a,uint32(d)+16)
ep= *_i32(a,uint32(l1)+12)
zz= *_i64(a,uint32(d)+24)
*_i64(a,uint32(ep)+24)=zz
*_i64(a,uint32(ep)+16)=zy
if uint32(ac)<33{goto ay
}
ck=d+48
a3=ep+32
g9:sz=16
sA=ck-sz
zA= *_i64(a,uint32(sA))
zB= *_i64(a,uint32(sA)+8)
*_i64(a,uint32(a3)+8)=zB
*_i64(a,uint32(a3))=zA
zC= *_i64(a,uint32(ck))
zD= *_i64(a,uint32(ck)+8)
*_i64(a,uint32(a3+24))=zD
*_i64(a,uint32(a3+sz))=zC
sB=32
sC=a3+sB
if uint32(sC)<uint32(ep+ac){ck=ck+sB
a3=sC
goto g9
}
goto d
bj:zE= *_i64(a,uint32(d))
zF= *_i64(a,uint32(d)+8)
*_i64(a,uint32(ad)+8)=zF
*_i64(a,uint32(ad))=zE
sD=bh-d
sE=ad+sD
if 17<=uint32(sD){goto ha
}
hb:a5=bh
h9=sE
goto bk
ha:cl=d+32
a4=ad+16
hc:sF=16
sG=cl-sF
zG= *_i64(a,uint32(sG))
zH= *_i64(a,uint32(sG)+8)
*_i64(a,uint32(a4)+8)=zH
*_i64(a,uint32(a4))=zG
zI= *_i64(a,uint32(cl))
zJ= *_i64(a,uint32(cl)+8)
*_i64(a,uint32(a4+24))=zJ
*_i64(a,uint32(a4+sF))=zI
sH=32
sI=a4+sH
if uint32(sI)<uint32(sE){cl=cl+sH
a4=sI
goto hc
}
goto hb
bl:sO=h9
sP=a5
goto bn
bp: *_i32(a,uint32(l1)+36)=2
x8= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(ae-x8)>>3
goto bq
br:eq= *_i32(a,uint32(l0)+28)
s1=8
s2=eq+ag
s3=iD-s2
if uint32(s1)<=uint32(s3){goto hd
}
s4=s3
he:if uint32(s2)<=uint32(bg){goto hf
}
ie=0
hg:if uint32(eq)<uint32(eq+ie){goto hh
}
hi: *_i32(a,uint32(l0)+220)=0
goto bs
hd:s4=s1
goto he
hf:ie=s4
goto hg
hh:s5= *_i32(a,uint32(l0)+36)
tR=base.I64_extend_i32_u(56-s5)
iu= *_i64(a,uint32(l0)+80)
s6=ie
er=eq
hj:ig=er+ag
switch eH-5{case 0:goto hk
case 1:goto hl
default:}
ya= *_i32(a,uint32(ig))
ih=int32(uint32(ya*-1640531535^base.I32_wrap_i64(iu))>>(uint(24-s5)%32))
az: *_i32(a,uint32(l0+44+er&7<<2))=ih
s7=1
s8=s6-s7
if s8!=0{s6=s8
er=er+s7
goto hj
}
goto hi
hl:zL= *_i64(a,uint32(ig))
ih=base.I32_wrap_i64(int64(uint64(zL*-3523014627193847808^iu)>>(uint(tR)%64)))
goto az
hk:zK= *_i64(a,uint32(ig))
ih=base.I32_wrap_i64(int64(uint64(zK*-3523014627271114752^iu)>>(uint(tR)%64)))
goto az
s:bb=es
bc=es
bd=eo
be=cj
goto b
bu:bb=j
bc=j
bd=a6
be=af
goto b
bw:et=int32(uint32(base.I32_ctz(tb^tc))>>3)
goto t
aA:if uint32(iL)<=uint32(a7){a8=a7
in=co
goto aB
}
yd=int32(*_u16(a,uint32(co)))
ye=int32(*_u16(a,uint32(a7)))
if yd!=ye{a8=a7
in=co
goto aB
}
tj=2
a8=a7+tj
in=co+tj
aB:if uint32(a8)<uint32(c){goto hm
}
tk=a8
hn:et=tk-cm
goto t
bv:a7=cm
co=ta
goto aA
by:ti=j+cn+8
a7=ti
co=ti+im
goto aA
hm:yf=int32(*_u8(a,uint32(in)))
yg=int32(*_u8(a,uint32(a8)))
tk=a8+base.B2i32(yf==yg)
goto hn
bz:zM= *_i64(a,uint32(j))
tl= *_i32(a,uint32(l1)+12)
zN= *_i64(a,uint32(j)+8)
*_i64(a,uint32(tl)+8)=zN
*_i64(a,uint32(tl))=zM
yh= *_i32(a,uint32(l1)+4)
a9=yh
goto bA
bB: *_i32(a,uint32(l1)+36)=2
yj= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(a9-yj)>>3
goto bC
bD:bb=ba
bc=ba
bd=af
be=a6
goto b
aW:tq=O
goto aX
aY:tr=eu
goto aZ
a0:ip=bf
goto a1
a2:ts=O
goto a3
a4:tt=ts
goto a5
a6:tu=io
goto a7
}
func Fn15017(m*base.Module,l0 int32,l1 int32){a:=m.M
var Z,cD,c,b,aC,aD,aE,aa,v,y,aF,cE,cF,aG,cG,cH int32
var z,aH,ab,aI,aJ,aK,p,aL,aM,A,aN,cI,B,aO,aP,cJ int32
var cK,cL,cM,ac,ad,aQ,C,D,q,h,ae,aR,aS,i,aT,E int32
var aU,F,aV,aW,aX,aY,cN,cO,j,aZ,a0,af,a1,cP,cQ,a2 int32
var a3,G,a4,f,d,cR,H,g,a5,a6,ag,I,a7,k,a8,J int32
var a9,K,ba,bb,bc,bd,cS,cT,l,be,bf,ah,bg,cU,cV,bh int32
var bi,L,r,cW,bj,bk,ai,cX,bl,bm,bn,cY,bo,cZ,c0,bp int32
var bq,br,bs,bt,c1,bu,n,bv,N,bw,O,bx,by,bz,bA,c2 int32
var c3,o,bB,bC,aj,bD,c4,c5,bE,bF,P,bG,bH,c6,bI,ak int32
var c7,Q,bJ,c8,s,bK,bL,R,c9,da,db,al,am,an,bM,bN int32
var S,bO,bP,ao,dc,ap,dd,T,bQ,bR,de,df,dg,aq,dh,bS int32
var di,dj,ar,bT,bU,bV,as,at,U,bW,V,bX,dk,dl,dm,dn int32
var do,au,t,bY,av,bZ,aw,b0,ax,b1,ay,b2,dp,dq,b3,b4 int32
var b5,dr,ds,e,b6,b7,dt,b8,du,b9,dv,ca,dw,cb,dx,cc int32
var dy,cd,dz,ce,dA,cf,dB,cg,dC,ch,dD,ci,dE,cj,dF,dG int32
var W,ck,w,cl,cm,az,dH,cn,co,cp,u,cq,x,aA,cr,cs int32
var ct,cu,cv,cw,cx,aB,cy,cz,X,cA,cB,cC int32
var Y int64
_=cI
Z=0
cD=m.G0
c=cD-32
*_i64(a,uint32(l0)+uint32(_consts[54]))=2461016260608
b= *_i32(a,uint32(l1))
aC= *_i32(a,uint32(l1)+8)
aD= *_i32(a,uint32(aC))
aE= -1
aa= *_i32(a,uint32(aC)+12)
if Z<aa{goto l
}
aI=Z
aJ=aE
m:aK=aI
p=aJ
n:aL=1
aM=aK+aL
*_i32(a,uint32(l0)+uint32(_consts[54]))=aM
A=2
aN=p+aL
cI=base.B2i32(p<A)
if p<A{goto o
}
B=0
p: *_i32(a,uint32(l0+2908+aM<<(uint(A)%32)))=B
aO=B<<2
aP=1
*_u16(a,uint32(b+aO))=uint16(aP)
cJ=0
*_u8(a,uint32(B+(l0+5208)))=uint8(cJ)
cK= *_i32(a,uint32(l0)+uint32(_consts[55]))
*_i32(a,uint32(l0)+uint32(_consts[55]))=cK-aP
if aD!=0{goto q
}
r:if p<A{goto s
}
ac=p
t:ad= *_i32(a,uint32(l0)+uint32(_consts[54]))
if ad<2{aK=ad
p=ac
goto n
}
aQ=ad
C=ac
u: *_i32(a,uint32(l1)+4)=C
D=l0+5208
q=l0+2908
h=int32(uint32(aQ)>>1)
v:ae= *_i32(a,uint32(q+h<<2))
aR=h<<1
aS= *_i32(a,uint32(l0)+uint32(_consts[54]))
if aS<aR{G=h
goto a
}
i=aR
aT=aS
E=h
w:if aT<=i{j=i
goto b
}
aU=i|1
F=2
aV= *_i32(a,uint32(q+aU<<(uint(F)%32)))
aW=int32(*_u16(a,uint32(b+aV<<(uint(F)%32))))
aX= *_i32(a,uint32(q+i<<(uint(F)%32)))
aY=int32(*_u16(a,uint32(b+aX<<(uint(F)%32))))
if uint32(aY)<=uint32(aW){goto x
}
y:j=aU
b:aZ=int32(*_u16(a,uint32(b+ae<<2)))
a0=2
af= *_i32(a,uint32(q+j<<(uint(a0)%32)))
a1=int32(*_u16(a,uint32(b+af<<(uint(a0)%32))))
if uint32(aZ)<uint32(a1){goto z
}
if aZ!=a1{goto h
}
cP=int32(*_u8(a,uint32(D+ae)))
cQ=int32(*_u8(a,uint32(af+D)))
if uint32(cQ)<uint32(cP){goto h
}
G=E
a: *_i32(a,uint32(q+G<<2))=ae
a4=1
if a4<h{h=h-a4
goto v
}
f=l0+5208
d=l0+2908
cR= *_i32(a,uint32(l0)+uint32(_consts[54]))
H=cR
g=aa
A:a5=1
a6=H-a5
*_i32(a,uint32(l0)+uint32(_consts[54]))=a6
ag= *_i32(a,uint32(l0)+2912)
I= *_i32(a,uint32(d+H<<2))
*_i32(a,uint32(l0)+2912)=I
if H<3{L=a5
goto c
}
a7=2
k=a7
a8=a6
J=1
B:if a8<=k{l=k
goto d
}
a9=k|1
K=2
ba= *_i32(a,uint32(d+a9<<(uint(K)%32)))
bb=int32(*_u16(a,uint32(b+ba<<(uint(K)%32))))
bc= *_i32(a,uint32(d+k<<(uint(K)%32)))
bd=int32(*_u16(a,uint32(b+bc<<(uint(K)%32))))
if uint32(bd)<=uint32(bb){goto C
}
D:l=a9
d:be=int32(*_u16(a,uint32(b+I<<(uint(a7)%32))))
bf=2
ah= *_i32(a,uint32(d+l<<(uint(bf)%32)))
bg=int32(*_u16(a,uint32(b+ah<<(uint(bf)%32))))
if uint32(be)<uint32(bg){goto E
}
if be!=bg{goto i
}
cU=int32(*_u8(a,uint32(f+I)))
cV=int32(*_u8(a,uint32(ah+f)))
if uint32(cV)<uint32(cU){goto i
}
L=J
c:r=2
*_i32(a,uint32(d+L<<(uint(r)%32)))=I
cW= *_i32(a,uint32(l0)+uint32(_consts[56]))
bj=1
bk=cW-bj
*_i32(a,uint32(l0)+uint32(_consts[56]))=bk
ai= *_i32(a,uint32(l0)+2912)
*_i32(a,uint32(d+bk<<(uint(r)%32)))=ag
cX= *_i32(a,uint32(l0)+uint32(_consts[56]))
bl=cX-bj
*_i32(a,uint32(l0)+uint32(_consts[56]))=bl
*_i32(a,uint32(d+bl<<(uint(r)%32)))=ai
bm=b+g<<(uint(r)%32)
bn=b+ai<<(uint(r)%32)
cY=int32(*_u16(a,uint32(bn)))
bo=b+ag<<(uint(r)%32)
cZ=int32(*_u16(a,uint32(bo)))
c0=cY+cZ
*_u16(a,uint32(bm))=uint16(c0)
bp=f+g
bq=int32(*_u8(a,uint32(f+ag)))
br=int32(*_u8(a,uint32(ai+f)))
if uint32(br)<uint32(bq){goto F
}
bs=br
G:bt=1
c1=bs+bt
*_u8(a,uint32(bp))=uint8(c1)
*_u16(a,uint32(bn)+2)=uint16(g)
*_u16(a,uint32(bo)+2)=uint16(g)
*_i32(a,uint32(l0)+2912)=g
bu= *_i32(a,uint32(l0)+uint32(_consts[54]))
if bu<2{P=bt
goto e
}
n=2
bv=bu
N=1
H:if bv<=n{o=n
goto f
}
bw=n|1
O=2
bx= *_i32(a,uint32(d+bw<<(uint(O)%32)))
by=int32(*_u16(a,uint32(b+bx<<(uint(O)%32))))
bz= *_i32(a,uint32(d+n<<(uint(O)%32)))
bA=int32(*_u16(a,uint32(b+bz<<(uint(O)%32))))
if uint32(bA)<=uint32(by){goto I
}
J:o=bw
f:bB=int32(*_u16(a,uint32(bm)))
bC=2
aj= *_i32(a,uint32(d+o<<(uint(bC)%32)))
bD=int32(*_u16(a,uint32(b+aj<<(uint(bC)%32))))
if uint32(bB)<uint32(bD){goto K
}
if bB!=bD{goto j
}
c4=int32(*_u8(a,uint32(bp)))
c5=int32(*_u8(a,uint32(aj+f)))
if uint32(c5)<uint32(c4){goto j
}
P=N
e:bG=1
*_i32(a,uint32(d+P<<2))=g
bH= *_i32(a,uint32(l0)+uint32(_consts[54]))
if bG<bH{H=bH
g=g+bG
goto A
}
c6= *_i32(a,uint32(l0)+uint32(_consts[56]))
bI=c6-1
*_i32(a,uint32(l0)+uint32(_consts[56]))=bI
ak=2
c7= *_i32(a,uint32(l0)+2912)
*_i32(a,uint32(d+bI<<(uint(ak)%32)))=c7
Q= *_i32(a,uint32(l1)+8)
bJ= *_i32(a,uint32(Q))
c8= *_i32(a,uint32(Q)+4)
s= *_i32(a,uint32(Q)+16)
bK= *_i32(a,uint32(Q)+8)
bL= *_i32(a,uint32(l1)+4)
R= *_i32(a,uint32(l1))
Y=0
*_i64(a,uint32(l0)+2900)=Y
*_i64(a,uint32(l0)+2892)=Y
*_i64(a,uint32(l0)+2884)=Y
*_i64(a,uint32(l0)+2876)=Y
c9= *_i32(a,uint32(l0)+uint32(_consts[56]))
da= *_i32(a,uint32(d+c9<<(uint(ak)%32)))
db=0
*_u16(a,uint32(R+da<<(uint(ak)%32))+2)=uint16(db)
al= *_i32(a,uint32(l0)+uint32(_consts[56]))
if 571<al{goto g
}
am=l0+2876
an=al<<2+l0+2912
bM=0
bN=al-572
L:S= *_i32(a,uint32(an))
bO=2
bP=S<<(uint(bO)%32)
ao=R+bP
dc=int32(*_u16(a,uint32(ao)+2))
ap=int32(*_u16(a,uint32(R+dc<<(uint(bO)%32))+2))
dd=base.B2i32(s<=ap)
if s<=ap{goto M
}
T=ap+1
N: *_u16(a,uint32(ao)+2)=uint16(T)
if bL<S{goto k
}
bQ=1
bR=am+T<<(uint(bQ)%32)
de=int32(*_u16(a,uint32(bR)))
df=de+bQ
*_u16(a,uint32(bR))=uint16(df)
if bK<=S{goto O
}
aq=0
P:dh= *_i32(a,uint32(l0)+uint32(_consts[55]))
bS=int32(*_u16(a,uint32(ao)))
*_i32(a,uint32(l0)+uint32(_consts[55]))=dh+bS*(aq+T)
if bJ==0{goto k
}
di= *_i32(a,uint32(l0)+uint32(_consts[57]))
dj=int32(*_u16(a,uint32(bJ+bP)+2))
*_i32(a,uint32(l0)+uint32(_consts[57]))=di+(aq+dj)*bS
k:ar=bM+dd
bT=bN+1
if bT!=0{an=an+4
bM=ar
bN=bT
goto L
}
if ar==0{goto g
}
bU=s<<1
bV=am+bU
as=ar
Q:at=l0+bU+2878
R:U=at-2
bW=int32(*_u16(a,uint32(at-4)))
if bW==0{at=U
goto R
}
V=2
bX=1
dk=bW-bX
*_u16(a,uint32(U-V))=uint16(dk)
dl=int32(*_u16(a,uint32(U)))
dm=dl+V
*_u16(a,uint32(U))=uint16(dm)
dn=int32(*_u16(a,uint32(bV)))
do=dn-bX
*_u16(a,uint32(bV))=uint16(do)
if V<as{as=as-V
goto Q
}
if s==0{goto g
}
au=573
t=s
S:bY=int32(*_u16(a,uint32(am+t<<1)))
if bY!=0{goto T
}
b4=au
U:b5=t-1
if b5!=0{au=b4
t=b5
goto S
}
g:dr=int32(*_u16(a,uint32(l0+2878)))
ds=int32(*_u16(a,uint32(l0)+2876))
e=1
b6=ds<<(uint(e)%32)
*_u16(a,uint32(c)+2)=uint16(b6)
b7=(dr+b6)<<(uint(e)%32)
*_u16(a,uint32(c)+4)=uint16(b7)
dt=int32(*_u16(a,uint32(l0+2880)))
b8=(b7+dt)<<(uint(e)%32)
*_u16(a,uint32(c)+6)=uint16(b8)
du=int32(*_u16(a,uint32(l0+2882)))
b9=(b8+du)<<(uint(e)%32)
*_u16(a,uint32(c)+8)=uint16(b9)
dv=int32(*_u16(a,uint32(l0+2884)))
ca=(b9+dv)<<(uint(e)%32)
*_u16(a,uint32(c)+10)=uint16(ca)
dw=int32(*_u16(a,uint32(l0+2886)))
cb=(ca+dw)<<(uint(e)%32)
*_u16(a,uint32(c)+12)=uint16(cb)
dx=int32(*_u16(a,uint32(l0+2888)))
cc=(cb+dx)<<(uint(e)%32)
*_u16(a,uint32(c)+14)=uint16(cc)
dy=int32(*_u16(a,uint32(l0+2890)))
cd=(cc+dy)<<(uint(e)%32)
*_u16(a,uint32(c)+16)=uint16(cd)
dz=int32(*_u16(a,uint32(l0+2892)))
ce=(cd+dz)<<(uint(e)%32)
*_u16(a,uint32(c)+18)=uint16(ce)
dA=int32(*_u16(a,uint32(l0+2894)))
cf=(ce+dA)<<(uint(e)%32)
*_u16(a,uint32(c)+20)=uint16(cf)
dB=int32(*_u16(a,uint32(l0+2896)))
cg=(cf+dB)<<(uint(e)%32)
*_u16(a,uint32(c)+22)=uint16(cg)
dC=int32(*_u16(a,uint32(l0+2898)))
ch=(cg+dC)<<(uint(e)%32)
*_u16(a,uint32(c)+24)=uint16(ch)
dD=int32(*_u16(a,uint32(l0+2900)))
ci=(dD+ch)<<(uint(e)%32)
*_u16(a,uint32(c)+26)=uint16(ci)
dE=int32(*_u16(a,uint32(l0+2902)))
cj=(dE+ci)<<(uint(e)%32)
*_u16(a,uint32(c)+28)=uint16(cj)
dF=int32(*_u16(a,uint32(l0+2904)))
dG=(cj+dF)<<(uint(e)%32)
*_u16(a,uint32(c)+30)=uint16(dG)
if 0<=C{goto V
}
W:return
l:v=Z
y=b
aF=aE
X:cE=int32(*_u16(a,uint32(y)))
if cE!=0{goto Y
}
cH=0
*_u16(a,uint32(y+2))=uint16(cH)
z=aF
Z:aH=v+1
if aa!=aH{v=aH
y=y+4
aF=z
goto X
}
ab= *_i32(a,uint32(l0)+uint32(_consts[54]))
if 1<ab{aQ=ab
C=z
goto u
}
aI=ab
aJ=z
goto m
Y:cF= *_i32(a,uint32(l0)+uint32(_consts[54]))
aG=cF+1
*_i32(a,uint32(l0)+uint32(_consts[54]))=aG
*_i32(a,uint32(l0+2908+aG<<2))=v
cG=0
*_u8(a,uint32(v+(l0+5208)))=uint8(cG)
z=v
goto Z
o:B=aN
goto p
q:cL= *_i32(a,uint32(l0)+uint32(_consts[57]))
cM=int32(*_u16(a,uint32(aD+aO)+2))
*_i32(a,uint32(l0)+uint32(_consts[57]))=cL-cM
goto r
s:ac=aN
goto t
aa:G=j
goto a
x:if aW!=aY{j=i
goto b
}
cN=int32(*_u8(a,uint32(D+aV)))
cO=int32(*_u8(a,uint32(D+aX)))
if uint32(cO)<uint32(cN){j=i
goto b
}
goto y
z:G=E
goto a
h: *_i32(a,uint32(q+E<<2))=af
a2=j<<1
a3= *_i32(a,uint32(l0)+uint32(_consts[54]))
if a2<=a3{i=a2
aT=a3
E=j
goto w
}
goto aa
ab:L=l
goto c
C:if bb!=bd{l=k
goto d
}
cS=int32(*_u8(a,uint32(f+ba)))
cT=int32(*_u8(a,uint32(f+bc)))
if uint32(cT)<uint32(cS){l=k
goto d
}
goto D
E:L=J
goto c
i: *_i32(a,uint32(d+J<<2))=ah
bh=l<<1
bi= *_i32(a,uint32(l0)+uint32(_consts[54]))
if bh<=bi{k=bh
a8=bi
J=l
goto B
}
goto ab
F:bs=bq
goto G
ac:P=o
goto e
I:if by!=bA{o=n
goto f
}
c2=int32(*_u8(a,uint32(f+bx)))
c3=int32(*_u8(a,uint32(f+bz)))
if uint32(c3)<uint32(c2){o=n
goto f
}
goto J
K:P=N
goto e
j: *_i32(a,uint32(d+N<<2))=aj
bE=o<<1
bF= *_i32(a,uint32(l0)+uint32(_consts[54]))
if bE<=bF{n=bE
bv=bF
N=o
goto H
}
goto ac
M:T=s
goto N
O:dg= *_i32(a,uint32(c8+(S-bK)<<2))
aq=dg
goto P
T:av=au
bZ=bY
ad:aw=l0+2904+av<<2
b0=av
ae:ax=b0-1
b1= *_i32(a,uint32(aw))
if bL<b1{aw=aw-4
b0=ax
goto ae
}
ay=R+b1<<2
b2=int32(*_u16(a,uint32(ay)+2))
if b2!=t{goto af
}
ag:b3=bZ-1
if b3!=0{av=ax
bZ=b3
goto ad
}
b4=ax
goto U
af:dp= *_i32(a,uint32(l0)+uint32(_consts[55]))
dq=int32(*_u16(a,uint32(ay)))
*_i32(a,uint32(l0)+uint32(_consts[55]))=dp+dq*(t-b2)
*_u16(a,uint32(ay)+2)=uint16(t)
goto ag
V:W=0
ah:ck=b+W<<2
w=int32(*_u16(a,uint32(ck)+2))
if w!=0{goto ai
}
aj:if W!=C{W=W+1
goto ah
}
goto W
ai:cl=1
cm=c+w<<(uint(cl)%32)
az=int32(*_u16(a,uint32(cm)))
dH=az+cl
*_u16(a,uint32(cm))=uint16(dH)
cn=w&3
co=0
if 4<=uint32(w){goto ak
}
cw=az
cx=co
al:aB=cw
cy=cx
cz=cn
am:X=1
cA=cy|aB&X
cB=cz-X
if cB!=0{aB=int32(uint32(aB)>>(uint(X)%32))
cy=cA<<(uint(X)%32)
cz=cB
goto am
}
cC=cA
an: *_u16(a,uint32(ck))=uint16(cC)
goto aj
ak:cp=w&65532
u=az
cq=co
ao:x=1
aA=2
cr=int32(uint32(u)>>3)&x|(int32(uint32(u)>>(uint(aA)%32))&x|(u&aA|(cq|u&x)<<(uint(aA)%32)))<<(uint(x)%32)
cs=cr<<(uint(x)%32)
ct=4
cu=int32(uint32(u)>>(uint(ct)%32))
cv=cp-ct
if cv!=0{cp=cv
u=cu
cq=cs
goto ao
}
if cn==0{cC=cr
goto an
}
cw=cu
cx=cs
goto al
}
func Fn16660(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var bq,br,bs,q,bt,bu,bv,ay,bw,bx,ad,by,bz,ae,bA,af int32
var bB,n,az,aA,z,bC,bD,bE,A,bF,bG,bH,aB,r,bI,u int32
var bJ,bK,bL,bM,bN,bO,aC,bP,aD,bQ,h,bR,bS,bT,bU,v int32
var bV,bW,bX,aE,bY,bZ,b0,b1,aF,b2,ag,b3,b4,ah,ai,b5 int32
var b6,B,b7,b8,b9,aj,C,ca,cb,cc,cd,ce,cf,aG,cg,aH int32
var b,o,ch,ci,cj,ck,D,aI,aJ,aK,aL,aM,aN,cl,e,cm int32
var d,cn,aO,co,cp,cq,cr,aP,cs,ct,cu,ak,cv,cw,cx,cy int32
var cz,aQ,cA,aR,E,aS,F,aT,G,aU,al,aV,w,cB,cC,cD int32
var cE,cF,cG,aW,cH,cI,aX,am,cJ,cK,an,cL,cM,cN,cO,aY int32
var cP,cQ,ao,cR,cS,x,cT,cU,cV,cW,cX,cY,cZ,ap,c0,c1 int32
var aZ,c2,c3,c4,aq,ar,p,a0,c5,c6,c7,a1,c8,a2,as,at int32
var c9,a3,da,db,a4,dc,dd,de,df,dg,dh,di,dj,dk,dl,dm int32
var a5,dn,do,a6,dp,dq,dr,ds,a7,dt,du,dv,a8,dw,a9,dx int32
var dy,ba,dz,dA,dB,dC,bb,dD,dE,dF,dG,dH,dI,f,H,g int32
var dJ,dK,dL,y,dM,bc,dN,dO,dP,dQ,dR,dS,dT,dU,I,dV int32
var dW,dX,dY,dZ,d0,d1,d2,d3,d4,d5,d6,d7,au,d8,d9,s int32
var ea,eb,J,ec,ed,ee,K,ef,eg,bd,eh,ei,ej,av,ek,be int32
var el,em,en,eo,ep,eq,aw,er,es,t,et,eu,ev,ew,bf,ex int32
var ey,ez,bg,eA,eB,eC,L,eD,eE,eF,ax,eG,N,bh,eH,eI int32
var bi,eJ,c int32
var eK,eL,eM,eN,eO,eP,eQ,bj,bk,bl,eR,eS,eT,eU,eV,i int64
var O,P,Q,R,S,T,U,bm,j,bn,k,V,W,X,Y,Z int64
var aa,ab,bo,l,bp,ac int64
_=di
bq=m.G0
br=m.G4
if bq-br<65536{goto C
}
bs=m.G0
q=bs-48
m.G0=q
if l0==0{goto b
}
bt= *_i32(a,uint32(l0))
if bt!=0{goto b
}
if 23<uint32(l1){goto m
}
if int32(1)<<(uint(l1)%32)&12582913==0{goto m
}
if l1==23{goto n
}
if l5==0{goto n
}
m:Fn17928(m)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Fn17929(m,9135660,211,8581106)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
ay=0
Fn16899(m,l0,80,786691,ay,ay)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
b:c= -1
c:m.G0=q+48
return c
C:base.Wasm_trap_unreachable()
for{}
n:bx= *_i32(a,uint32(l0)+136)
if bx!=0{goto o
}
ad=0
if l0==ad{ae=ad
goto p
}
by= *_i32(a,uint32(l0))
if by!=0{ae=ad
goto p
}
bz= *_i32(a,uint32(l0)+128)
ae=bz
p:if ae==0{goto o
}
bA= *_i32(a,uint32(l0)+56)
af=m.T0[bA].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if af<0{c=af
goto c
}
if af==0{goto b
}
o:n=l0+2804
az=0
aA=0
d: *_i32(a,uint32(l0)+52)=1
z=0
if l0==z{A=z
goto f
}
bC= *_i32(a,uint32(l0))
if bC!=0{A=z
goto f
}
bD= *_i32(a,uint32(l0)+128)
if bD!=0{A=z
goto f
}
bE= *_i32(a,uint32(l0)+116)
A=base.B2i32(bE==1)
f:if A==0{goto g
}
bF= *_i32(a,uint32(l0)+2800)
bG= *_i32(a,uint32(l0)+2796)
if uint32(bF)<uint32(bG){goto g
}
bH= *_i32(a,uint32(l0)+2776)
aB= *_i32(a,uint32(bH)+4)
r= *_i32(a,uint32(aB))
if r!=0{goto D
}
E:if r==0{goto g
}
u= *_i32(a,uint32(r)+8)
eK= *_i64(a,uint32(u)+32)
*_i64(a,uint32(n)+32)=eK
eL= *_i64(a,uint32(u)+24)
*_i64(a,uint32(n)+24)=eL
eM= *_i64(a,uint32(u)+16)
*_i64(a,uint32(n)+16)=eM
eN= *_i64(a,uint32(u)+8)
*_i64(a,uint32(n)+8)=eN
eO= *_i64(a,uint32(u))
*_i64(a,uint32(n))=eO
*_i64(a,uint32(l0)+2796)=1
bJ= *_i32(a,uint32(r)+8)
Fn18829(m,bJ,9135660,163)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn16305(m,r)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
g:bM=Fn16285(m,l0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if 0<bM{goto d
}
bO= *_i32(a,uint32(l0)+96)
if bO==1{goto b
}
aC= *_i32(a,uint32(l0)+2800)
bP= *_i32(a,uint32(l0)+2796)
if uint32(bP)<=uint32(aC){goto F
}
aH=aC
G:b=n+aH*40
o=int32(*_u8(a,uint32(b)+8))
if o!=21{goto H
}
cj= *_i32(a,uint32(l0)+300)
if cj==0{goto h
}
I:ck= *_i32(a,uint32(l0)+2776)
D= *_i32(a,uint32(ck)+4)
aI= *_i32(a,uint32(D))
if aI==0{goto J
}
aJ=0
aK=aI
K:aL=aJ+1
aM= *_i32(a,uint32(aK)+12)
if aM!=0{aJ=aL
aK=aM
goto K
}
aN=aL
L:if 99<uint32(aN){goto q
}
cl= *_i32(a,uint32(b)+24)
if cl!=0{goto b
}
e=Fn18826(m,40,9135660,89)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
d=Fn16304(m,b+30,e)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if d!=0{goto M
}
aO=0
N:if aO==0{goto O
}
eR= *_i64(a,uint32(b)+32)
*_i64(a,uint32(e)+32)=eR
eS= *_i64(a,uint32(b)+24)
*_i64(a,uint32(e)+24)=eS
eT= *_i64(a,uint32(b)+16)
*_i64(a,uint32(e)+16)=eT
eU= *_i64(a,uint32(b)+8)
*_i64(a,uint32(e)+8)=eU
eV= *_i64(a,uint32(b))
*_i64(a,uint32(e))=eV
ct= *_i32(a,uint32(b)+12)
cu= *_i32(a,uint32(b)+20)
ak=Fn18843(m,ct,cu,9135660,104)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
*_i32(a,uint32(e)+12)=ak
*_i32(a,uint32(e)+16)=ak
if ak==0{goto P
}
*_i32(a,uint32(d)+8)=e
aR=0
*_i32(a,uint32(e))=aR
E= *_i32(a,uint32(D))
if E!=0{goto Q
}
*_i32(a,uint32(D))=d
w=d
e:if w!=0{goto q
}
cB= *_i32(a,uint32(e)+16)
Fn18829(m,cB,9135660,129)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
Fn18829(m,e,9135660,130)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
Fn16305(m,d)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
q:cF=Fn16665(m,l0,b,0)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if cF!=0{goto d
}
goto b
a:return 0
R:eB= *_i32(a,uint32(l0)+332)
if eB==0{goto i
}
eC= *_i32(a,uint32(l0)+324)
if eC==0{goto i
}
L=0
eD= *_i32(a,uint32(l0)+96)
if eD==L{N=L
goto j
}
eE= *_i32(a,uint32(l0)+332)
if eE==0{N=L
goto j
}
eF= *_i32(a,uint32(l0)+324)
if eF==0{N=L
goto j
}
ax= *_i32(a,uint32(l0)+116)
eG= *_i32(a,uint32(l0)+60)
if eG!=0{goto S
}
N=base.B2i32(ax==13)
j:bh=N
T:if bh==0{goto i
}
*_i32(a,uint32(l0)+332)=2
goto b
U:Fn17928(m)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
Fn17929(m,9135660,586,8581106)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
bg=0
Fn16899(m,l0,10,786691,bg,bg)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
goto b
V:Fn17928(m)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
Fn17929(m,9135660,576,8581106)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
bf=0
Fn16899(m,l0,10,245,bf,bf)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
goto b
W: *_i32(a,uint32(l0)+52)=3
aw=0
if l0==aw{t=aw
goto r
}
er= *_i32(a,uint32(l0))
if er!=0{t=aw
goto r
}
es= *_i32(a,uint32(l0)+40)
t=es
r:et= *_i32(a,uint32(t)+28)
*_i32(a,uint32(t)+28)=et& -16
eu= *_i32(a,uint32(t)+28)
*_i32(a,uint32(t)+28)=eu|9
c=be
goto c
D:bI= *_i32(a,uint32(r)+12)
*_i32(a,uint32(aB))=bI
goto E
h:aW= *_i32(a,uint32(l0)+72)
if aW&2!=0{goto X
}
if l1!=o{goto Y
}
Z:am=0
if l0==am{an=am
goto s
}
cJ= *_i32(a,uint32(l0))
if cJ!=0{an=am
goto s
}
cK= *_i32(a,uint32(l0)+128)
an=cK
s:if l1!=23{goto k
}
if an==0{goto k
}
cL= *_i32(a,uint32(l0)+464)
if cL!=0{goto aa
}
ab:Fn17928(m)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
Fn17929(m,9135660,325,8581106)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
aY=0
Fn16899(m,l0,10,100,aY,aY)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
goto b
F: *_i64(a,uint32(l0)+2796)=0
aD=0
ac:bQ= *_i32(a,uint32(l0)+2728)
h=n+aD*40
bR= *_i32(a,uint32(l0)+2720)
bS= *_i32(a,uint32(bR)+32)
bT=m.T0[bS].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,bQ,h,h+4,h+8,h+12,h+20,h+28,h+30)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
v=Fn16666(m,l0,0,bT,9135660,254)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if v<=0{goto ad
}
*_i32(a,uint32(h)+24)=0
ca= *_i32(a,uint32(l0)+2796)
*_i32(a,uint32(l0)+2796)=ca+1
cb= *_i32(a,uint32(l0)+2728)
cc= *_i32(a,uint32(l0)+2720)
cd= *_i32(a,uint32(cc)+12)
ce=m.T0[cd].(func(*base.Module,int32)int32)(m,cb)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce!=0{goto ae
}
af:cg= *_i32(a,uint32(l0)+2800)
aH=cg
goto G
ad:if 0<v{goto ag
}
bZ= *_i32(a,uint32(l0)+940)
eP= *_i64(a,uint32(bZ)+360)
if eP==0{goto ah
}
eQ=Fn19039(m)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(l0)+940)
bj= *_i64(a,uint32(b1)+360)
bk=bj-eQ
if uint64(bk)<=uint64(bj){goto ai
}
bl=0
aj:aF=base.B2i32(uint64(bl)<15000001)
ak:if aF==0{aj=v
goto t
}
b2= *_i32(a,uint32(l0)+96)
if b2==1{aj=v
goto t
}
ag=0
if l0==ag{ah=ag
goto u
}
b3= *_i32(a,uint32(l0))
if b3!=0{ah=ag
goto u
}
b4= *_i32(a,uint32(l0)+128)
ah=b4
u:if ah==0{goto al
}
b8=Fn16285(m,l0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
aj=b8
t:C=aj
v:if 0<C{goto d
}
c=C
goto c
ag:Fn17928(m)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Fn17929(m,9123273,1069,9058179)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
aE=0
Fn16899(m,l0,80,786691,aE,aE)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
C=0
goto v
ah:aF=0
goto ak
ai:bl=bk
goto aj
al:ai=0
if l0==ai{B=ai
goto w
}
b5= *_i32(a,uint32(l0))
if b5!=0{B=ai
goto w
}
b6= *_i32(a,uint32(l0)+40)
B=b6
w:b7= *_i32(a,uint32(B)+28)
*_i32(a,uint32(B)+28)=b7|1
C=v
goto v
ae:aG= *_i32(a,uint32(l0)+2796)
if uint32(aG)<32{aD=aG
goto ac
}
goto af
H:ch= *_i32(a,uint32(b)+20)
if ch!=0{goto am
}
an:if o==22{goto h
}
ci= *_i32(a,uint32(l0)+300)
if ci!=0{goto I
}
goto h
am: *_i32(a,uint32(l0)+2772)=0
goto an
J:aN=0
goto L
M:aO=e
goto N
O:Fn18829(m,e,9135660,92)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
Fn16305(m,d)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
Fn17928(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
Fn17929(m,9135660,94,8999322)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
aP=0
Fn16899(m,l0,80,786691,aP,aP)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto b
P:Fn18829(m,e,9135660,106)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
Fn16305(m,d)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
Fn17928(m)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
Fn17929(m,9135660,108,8999322)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
aQ=0
Fn16899(m,l0,80,524303,aQ,aQ)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
goto b
ao: *_i32(a,uint32(d)+12)=0
*_i32(a,uint32(F)+12)=d
w=d
goto e
x: *_i32(a,uint32(d)+12)=aV
if al==0{goto ap
}
*_i32(a,uint32(al)+12)=d
w=d
goto e
aq:F=E
aT=aS
ar:if aT==0{goto as
}
G= *_i32(a,uint32(F)+12)
if G==0{goto ao
}
k= *_i64(a,uint32(G))
V=56
W=65280
X=40
Y=16711680
Z=24
aa=4278190080
ab=8
bo=k<<(uint(V)%64)|k&W<<(uint(X)%64)|(k&Y<<(uint(Z)%64)|k&aa<<(uint(ab)%64))|(int64(uint64(k)>>(uint(ab)%64))&aa|int64(uint64(k)>>(uint(Z)%64))&Y|(int64(uint64(k)>>(uint(X)%64))&W|int64(uint64(k)>>(uint(V)%64))))
l= *_i64(a,uint32(d))
bp=l<<(uint(V)%64)|l&W<<(uint(X)%64)|(l&Y<<(uint(Z)%64)|l&aa<<(uint(ab)%64))|(int64(uint64(l)>>(uint(ab)%64))&aa|int64(uint64(l)>>(uint(Z)%64))&Y|(int64(uint64(l)>>(uint(X)%64))&W|int64(uint64(l)>>(uint(V)%64))))
aU=base.B2i32(uint64(bp)<uint64(bo))-base.B2i32(uint64(bo)<uint64(bp))
if aU<=0{F=G
aT=aU
goto ar
}
al=F
aV=G
goto x
Q:i= *_i64(a,uint32(E))
O=56
P=65280
Q=40
R=16711680
S=24
T=4278190080
U=8
bm=i<<(uint(O)%64)|i&P<<(uint(Q)%64)|(i&R<<(uint(S)%64)|i&T<<(uint(U)%64))|(int64(uint64(i)>>(uint(U)%64))&T|int64(uint64(i)>>(uint(S)%64))&R|(int64(uint64(i)>>(uint(Q)%64))&P|int64(uint64(i)>>(uint(O)%64))))
j= *_i64(a,uint32(d))
bn=j<<(uint(O)%64)|j&P<<(uint(Q)%64)|(j&R<<(uint(S)%64)|j&T<<(uint(U)%64))|(int64(uint64(j)>>(uint(U)%64))&T|int64(uint64(j)>>(uint(S)%64))&R|(int64(uint64(j)>>(uint(Q)%64))&P|int64(uint64(j)>>(uint(O)%64))))
aS=base.B2i32(uint64(bn)<uint64(bm))-base.B2i32(uint64(bm)<uint64(bn))
if aS<=0{goto aq
}
al=aR
aV=E
goto x
as:w=0
goto e
ap: *_i32(a,uint32(D))=d
w=d
goto e
X:cH=Fn16665(m,l0,b,0)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH==0{c= -1
goto c
}
*_i32(a,uint32(l0)+52)=1
c=0
goto c
at:if o==21{goto au
}
if aW&1!=0{goto av
}
if aX==0{goto aw
}
if o==22{goto ax
}
bb=o
ay:switch bb&255-20{case 0,1,2:goto U
case 3:goto R
default:goto V
}
Y:aX=base.B2i32(o!=20)
if base.B2i32(base.B2i32(l1==22)&base.B2i32(l2!=az)==az)|aX!=0{goto at
}
goto Z
k:if l2!=0{goto az
}
aA:ao= *_i32(a,uint32(b)+20)
if l4==0{goto aB
}
if uint32(l4)<uint32(ao){goto aC
}
x=ao
aD:if x!=0{goto aE
}
aF:if l5!=0{goto aG
}
cY=Fn16665(m,l0,b,x)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if cY==0{c= -1
goto c
}
y: *_i32(a,uint32(l6))=x
c=1
goto c
aa:cM= *_i32(a,uint32(l0)+596)
if cM!=0{goto k
}
goto ab
az:cQ=int32(*_u8(a,uint32(b)+8))
*_u8(a,uint32(l2))=uint8(cQ)
goto aA
aB:if ao==0{goto aH
}
aI:c=0
goto c
aH:cR=Fn16665(m,l0,b,0)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if cR==0{c= -1
goto c
}
goto aI
aC:x=l4
goto aD
aE:cT= *_i32(a,uint32(b)+12)
cU= *_i32(a,uint32(b)+24)
base.MemoryCopy(m,l3,cT+cU,x)
goto aF
aG:cV= *_i32(a,uint32(b)+20)
if cV!=0{goto y
}
cW=Fn16665(m,l0,b,0)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if cW!=0{goto y
}
c= -1
goto c
au:ap= *_i32(a,uint32(b)+20)
if ap<=0{goto z
}
if ap==1{goto z
}
if ap==2{goto aJ
}
z:Fn17928(m)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
Fn17929(m,9135660,386,8581106)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
aZ=0
Fn16899(m,l0,10,205,aZ,aZ)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
goto b
aJ:c3= *_i32(a,uint32(b)+12)
c4= *_i32(a,uint32(b)+24)
aq=c3+c4
ar=int32(*_u8(a,uint32(aq)))
p=int32(*_u8(a,uint32(aq)+1))
a0= *_i32(a,uint32(l0)+944)
if a0!=0{goto aK
}
aL:a1= *_i32(a,uint32(l0)+1960)
if a1!=0{at=a1
goto A
}
c8= *_i32(a,uint32(l0)+4)
a2= *_i32(a,uint32(c8)+176)
if a2!=0{goto aM
}
as=aA
aN:if as!=0{at=as
goto A
}
a3=0
aO:if ar!=1{goto aP
}
*_i32(a,uint32(l0)+304)=p
dk=Fn16665(m,l0,b,0)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if dk==0{goto b
}
dm= *_i32(a,uint32(l0)+2772)
a5=dm+1
*_i32(a,uint32(l0)+2772)=a5
if a5==5{goto aQ
}
if p!=100{goto aR
}
Fn17928(m)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
Fn17929(m,9135660,442,8581106)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
a7=0
Fn16899(m,l0,40,339,a7,a7)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
goto b
aK:c5= *_i32(a,uint32(l0)+36)
c6= *_i32(a,uint32(l0)+948)
m.T0[a0].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,0,c5,21,aq,2,l0,c6)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
goto aL
A:m.T0[at].(func(*base.Module,int32,int32,int32))(m,l0,16388,ar<<8|p)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
a3=at
goto aO
aM:as=a2
goto aN
aS:Fn17928(m)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
Fn17929(m,9135660,457,8581106)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
a8=0
Fn16899(m,l0,47,246,a8,a8)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
goto b
aP:if ar!=2{goto aS
}
*_i32(a,uint32(l0)+308)=p
*_i32(a,uint32(l0)+52)=1
Fn17928(m)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
Fn17929(m,9135660,448,8581106)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
*_i32(a,uint32(q))=p
a4= -1
Fn16899(m,l0,a4,p+1000,9098101,q)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
dd= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=dd|2
de=Fn16665(m,l0,b,0)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if de==0{c=a4
goto c
}
dg= *_i32(a,uint32(l0)+2596)
dh= *_i32(a,uint32(l0)+1896)
di=Fn16565(m,dg,dh)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
c=0
goto c
aQ:Fn17928(m)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
Fn17929(m,9135660,412,8581106)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
a6=0
Fn16899(m,l0,10,409,a6,a6)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
goto b
aR:if p!=0{aA=a3
goto d
}
dq= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=dq|2
c=0
goto c
av: *_i32(a,uint32(l0)+52)=1
a9=0
dx=Fn16665(m,l0,b,a9)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
if dx!=0{goto aT
}
ba= -1
aU:c=ba
goto c
aT:ba=a9
goto aU
aw:dz=Fn16665(m,l0,b,0)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if dz!=0{goto d
}
goto b
aV:dD=int32(*_u16(a,uint32(b)+28))
dE= *_i32(a,uint32(l0)+2776)
dF=int32(*_u16(a,uint32(dE)))
if dD==dF{goto aW
}
aX:dH=Fn16665(m,l0,b,0)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
if dH!=0{goto d
}
goto b
ax:dB= *_i32(a,uint32(l0)+136)
if dB==0{goto aV
}
dC=int32(*_u8(a,uint32(b)+8))
bb=dC
goto ay
aY:f= *_i32(a,uint32(b)+12)
H=16
g=q+H
ac=0
*_i64(a,uint32(g)+24)=ac
*_i64(a,uint32(g)+16)=ac
*_i64(a,uint32(g)+8)=ac
*_i64(a,uint32(g))=ac
dJ=int32(*_u8(a,uint32(f)))
*_u8(a,uint32(g))=uint8(dJ)
dK=int32(*_u8(a,uint32(f)+3))
dL=int32(*_u8(a,uint32(f)+2))
y=8
dM=int32(*_u8(a,uint32(f)+1))
*_i32(a,uint32(g)+4)=dK|(dL<<(uint(y)%32)|dM<<(uint(H)%32))
bc=int32(*_u16(a,uint32(f)+4))
dN=bc<<(uint(y)%32)|int32(uint32(bc)>>(uint(y)%32))
*_u16(a,uint32(g)+8)=uint16(dN)
dO=int32(*_u8(a,uint32(f)+8))
dP=int32(*_u8(a,uint32(f)+7))
dQ=int32(*_u8(a,uint32(f)+6))
*_i32(a,uint32(g)+12)=dO|(dP<<(uint(y)%32)|dQ<<(uint(H)%32))
dR=int32(*_u8(a,uint32(f)+11))
dS=int32(*_u8(a,uint32(f)+10))
dT=int32(*_u8(a,uint32(f)+9))
*_i32(a,uint32(g)+16)=dR|(dS<<(uint(y)%32)|dT<<(uint(H)%32))
dU=int32(*_u8(a,uint32(q)+16))
if dU==20{goto aZ
}
J=0
if l0==J{K=J
goto l
}
ec= *_i32(a,uint32(l0))
if ec!=0{K=J
goto l
}
ed= *_i32(a,uint32(l0)+128)
if ed!=0{K=J
goto l
}
ee= *_i32(a,uint32(l0)+116)
K=base.B2i32(ee==1)
l:if K==0{goto a0
}
Fn16896(m,l0,1)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
ej= *_i32(a,uint32(l0)+56)
av=m.T0[ej].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
if av<0{goto a1
}
be= -1
if av==0{c=be
goto c
}
el=int32(*_u8(a,uint32(l0)+2016))
if el&4!=0{goto d
}
em= *_i32(a,uint32(l0)+2728)
en= *_i32(a,uint32(l0)+2720)
eo= *_i32(a,uint32(en)+8)
ep=m.T0[eo].(func(*base.Module,int32)int32)(m,em)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
if ep!=0{goto d
}
goto W
aW:dG= *_i32(a,uint32(b)+20)
if 11<uint32(dG){goto aY
}
goto aX
aZ:I= -1
dV=Fn16286(m,l0)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if dV<0{c=I
goto c
}
dX=Fn16933(m,l0)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if dX<=0{goto a2
}
a3:d0=Fn16665(m,l0,b,0)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if d0==0{c=I
goto c
}
d2=int32(*_u8(a,uint32(l0)+2016))
if d2&4!=0{goto d
}
d3= *_i32(a,uint32(l0)+2728)
d4= *_i32(a,uint32(l0)+2720)
d5= *_i32(a,uint32(d4)+8)
d6=m.T0[d5].(func(*base.Module,int32)int32)(m,d3)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
if d6!=0{goto d
}
*_i32(a,uint32(l0)+52)=3
au=0
if l0==au{s=au
goto B
}
d8= *_i32(a,uint32(l0))
if d8!=0{s=au
goto B
}
d9= *_i32(a,uint32(l0)+40)
s=d9
B:ea= *_i32(a,uint32(s)+28)
*_i32(a,uint32(s)+28)=ea& -16
eb= *_i32(a,uint32(s)+28)
*_i32(a,uint32(s)+28)=eb|9
c=I
goto c
a2:dZ= *_i32(a,uint32(l0)+96)
if dZ==1{c=I
goto c
}
goto a3
a0:Fn17928(m)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
Fn17929(m,9135660,540,8581106)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
bd=0
Fn16899(m,l0,80,786691,bd,bd)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
goto b
a1:c=av
goto c
i:Fn17928(m)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
Fn17929(m,9135660,600,8581106)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
bi=0
Fn16899(m,l0,10,245,bi,bi)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
goto b
S:bh=base.B2i32(ax==0)|base.B2i32(ax==22)
goto T
}
func Fn22642(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var I,bO,c,an,ao,J,ap,k,K,D,bP,aq,bQ,bR,bS,L int32
var N,O,P,ar,bT,as,at,au,av,aw,E,ax,F,ay,G,az int32
var aA,aB,aC,bU,bV,bW,bX,bY,bZ,b0,b1,Q,b2,b3,b4,f int32
var aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,d,b5,b6,b7 int32
var b8,n,g,b,R,b9,h,S,ca,e,T,cb,i,aP,aQ,o int32
var aR,aS,aT,aU,cc,U,cd,aV,aW,p,aX,ce,aY,aZ,a0,a1 int32
var cf,a2,cg,ch,ci,cj,ck,q,cl,cm,a3,cn,V,a4,co,cp int32
var cq,cr,cs,ct,cu,cv,r,a5,cw,a6,cx,W,cy,a7,s,a8 int32
var cz,a9,cA,cB,cC,cD,cE,ba,cF,bb,t,X,cG,Y,cH,cI int32
var bc,Z,cJ,cK,aa,bd,cL,cM,cN,cO,cP,cQ,cR,u,be,cS int32
var bf,cT,ab,cU,ac,cV,cW,cX,bg,cY,cZ,c0,c1,c2,v,ad int32
var c3,bh,c4,ae,c5,af,bi,w,bj,c6,ag,c7,bk,c8,bl,c9 int32
var bm,x,bn,da,ah,db,dc,bo,bp,bq,dd,de,br,df,dg,dh int32
var di,dj,dk,dl,y,dm,dn,bs,do,bt,dp,dq,dr,ds,dt,du int32
var dv,dw,z,bu,dx,bv,dy,ai,dz,bw,A,aj,dA,bx,dB,by int32
var bz,B,bA,bB,dC,bC,bD,dD,dE,ak,dF,dG,bE,bF,dH,dI int32
var dJ,C,bG,dK,dL,bH,bI,dM,bJ,bK,dN,dO,dP,bL,dQ,l int32
var al,H,dR,dS,dT,bM,am,dU,bN int32
var j int64
I=0
bO=m.G0
c=bO-192
m.G0=c
j=0
*_i64(a,uint32(c)+128)=j
*_i64(a,uint32(c)+136)=j
*_i64(a,uint32(c)+144)=j
*_i64(a,uint32(c)+152)=j
*_i64(a,uint32(c)+160)=j
*_i64(a,uint32(c)+168)=j
*_i64(a,uint32(c)+176)=j
*_i64(a,uint32(c)+184)=j
an=l0+128
if I<l2{goto a
}
au=1
b: *_i32(a,uint32(an)+128)=au
av= *_i32(a,uint32(c)+188)
aw= *_i32(a,uint32(c)+180)
E=16
ax= *_i32(a,uint32(c)+176)
F=24
ay= *_i32(a,uint32(c)+184)
G=8
az= *_i32(a,uint32(c)+172)
aA= *_i32(a,uint32(c)+164)
aB= *_i32(a,uint32(c)+160)
aC= *_i32(a,uint32(c)+168)
bU= *_i32(a,uint32(c)+156)
bV= *_i32(a,uint32(c)+148)
bW= *_i32(a,uint32(c)+144)
bX= *_i32(a,uint32(c)+152)
bY= *_i32(a,uint32(c)+140)
bZ= *_i32(a,uint32(c)+132)
b0= *_i32(a,uint32(c)+128)
b1= *_i32(a,uint32(c)+136)
Q=2
b2= *_i32(a,uint32(az<<(uint(Q)%32))+uint32(_consts[58]))
b3= *_i32(a,uint32(aB<<(uint(Q)%32))+uint32(_consts[59]))
b4= *_i32(a,uint32(av<<(uint(Q)%32))+uint32(_consts[58]))
f=c
aD=b3
aE=av|(aw<<(uint(E)%32)|ax<<(uint(F)%32)|ay<<(uint(G)%32))
aF=az|(aA<<(uint(E)%32)|aB<<(uint(F)%32)|aC<<(uint(G)%32))
aG=bU|(bV<<(uint(E)%32)|bW<<(uint(F)%32)|bX<<(uint(G)%32))
aH=bY|(bZ<<(uint(E)%32)|b0<<(uint(F)%32)|b1<<(uint(G)%32))
aI=aw
aJ=ax
aK=ay
aL=aA
aM=aC
aN=b4
aO=b2
c:d=2
b5= *_i32(a,uint32(aM<<(uint(d)%32))+uint32(_consts[60]))
b6= *_i32(a,uint32(aK<<(uint(d)%32))+uint32(_consts[60]))
b7= *_i32(a,uint32(aJ<<(uint(d)%32))+uint32(_consts[59]))
b8= *_i32(a,uint32(aI<<(uint(d)%32))+uint32(_consts[61]))
n=b6^(b7^(b8^aH^aN))^aD
g=22
b=1020
R=int32(uint32(n)>>(uint(g)%32))&b
b9= *_i32(a,uint32(R)+uint32(_consts[61]))
h=6
S=int32(uint32(n)>>(uint(h)%32))&b
ca= *_i32(a,uint32(S)+uint32(_consts[58]))
e=255
T=n&e<<(uint(d)%32)
cb= *_i32(a,uint32(T)+uint32(_consts[60]))
i=14
aP=int32(uint32(n)>>(uint(i)%32))&b
aQ= *_i32(a,uint32(aP)+uint32(_consts[59]))
o=b5^(b9^aF^ca^cb)^aQ
aR=int32(uint32(o)>>(uint(h)%32))&b
aS= *_i32(a,uint32(aR)+uint32(_consts[58]))
aT=int32(uint32(o)>>(uint(g)%32))&b
aU= *_i32(a,uint32(aT)+uint32(_consts[60]))
cc= *_i32(a,uint32(aL<<(uint(d)%32))+uint32(_consts[61]))
U=o&e<<(uint(d)%32)
cd= *_i32(a,uint32(U)+uint32(_consts[61]))
aV=int32(uint32(o)>>(uint(i)%32))&b
aW= *_i32(a,uint32(aV)+uint32(_consts[59]))
p=aU^(aS^(cc^(aE^cd))^aW)
aX=p&e<<(uint(d)%32)
ce= *_i32(a,uint32(aX)+uint32(_consts[58]))
aY= *_i32(a,uint32(int32(uint32(p)>>(uint(h)%32))&b)+uint32(_consts[61]))
*_i32(a,uint32(f+4))=aS^ce^aW^aU^aY
aZ= *_i32(a,uint32(aR)+uint32(_consts[60]))
a0=int32(uint32(p)>>(uint(i)%32))&b
a1= *_i32(a,uint32(a0)+uint32(_consts[58]))
cf= *_i32(a,uint32(S)+uint32(_consts[61]))
a2=int32(uint32(p)>>(uint(g)%32))&b
cg= *_i32(a,uint32(a2)+uint32(_consts[61]))
ch= *_i32(a,uint32(U)+uint32(_consts[59]))
*_i32(a,uint32(f))=aZ^(a1^(cf^(cg^ch)))
ci= *_i32(a,uint32(R)+uint32(_consts[60]))
cj= *_i32(a,uint32(a2)+uint32(_consts[60]))
ck= *_i32(a,uint32(aX)+uint32(_consts[59]))
q=a1^(aY^(cj^(aG^ck)^aO))
cl= *_i32(a,uint32(int32(uint32(q)>>(uint(h)%32))&b)+uint32(_consts[61]))
cm= *_i32(a,uint32(q&e<<(uint(d)%32))+uint32(_consts[58]))
a3=int32(uint32(q)>>(uint(g)%32))&b
cn= *_i32(a,uint32(a3)+uint32(_consts[60]))
*_i32(a,uint32(f+12))=aQ^(ci^(cl^cm)^cn)
V=8
a4= *_i32(a,uint32(S)+uint32(_consts[60]))
co= *_i32(a,uint32(a0)+uint32(_consts[59]))
cp= *_i32(a,uint32(T)+uint32(_consts[59]))
cq= *_i32(a,uint32(int32(uint32(q)>>(uint(i)%32))&b)+uint32(_consts[58]))
cr= *_i32(a,uint32(a3)+uint32(_consts[61]))
*_i32(a,uint32(f+V))=a4^(co^(cp^(cq^cr)))
cs= *_i32(a,uint32(R)+uint32(_consts[59]))
ct= *_i32(a,uint32(aT)+uint32(_consts[59]))
cu= *_i32(a,uint32(aV)+uint32(_consts[61]))
cv= *_i32(a,uint32(U)+uint32(_consts[58]))
r=aZ^(cs^(ct^(cu^cv))^p)
a5=int32(uint32(r)>>(uint(g)%32))&b
cw= *_i32(a,uint32(a5)+uint32(_consts[61]))
a6=int32(uint32(r)>>(uint(i)%32))&b
cx= *_i32(a,uint32(a6)+uint32(_consts[59]))
W=r&e<<(uint(d)%32)
cy= *_i32(a,uint32(W)+uint32(_consts[60]))
a7= *_i32(a,uint32(int32(uint32(r)>>(uint(h)%32))&b)+uint32(_consts[58]))
s=a4^(cw^cx^cy^n)^a7
a8=int32(uint32(s)>>(uint(g)%32))&b
cz= *_i32(a,uint32(a8)+uint32(_consts[58]))
a9=int32(uint32(s)>>(uint(i)%32))&b
cA= *_i32(a,uint32(a9)+uint32(_consts[61]))
cB= *_i32(a,uint32(aP)+uint32(_consts[61]))
cC= *_i32(a,uint32(a9)+uint32(_consts[59]))
cD= *_i32(a,uint32(a8)+uint32(_consts[60]))
cE= *_i32(a,uint32(int32(uint32(s)>>(uint(h)%32))&b)+uint32(_consts[58]))
ba=s&e<<(uint(d)%32)
cF= *_i32(a,uint32(ba)+uint32(_consts[61]))
bb=cE^cF
t=cB^(cC^cD)^o^bb
X=int32(uint32(t)>>(uint(h)%32))&b
cG= *_i32(a,uint32(X)+uint32(_consts[59]))
Y=t&e<<(uint(d)%32)
cH= *_i32(a,uint32(Y)+uint32(_consts[60]))
cI= *_i32(a,uint32(ba)+uint32(_consts[60]))
*_i32(a,uint32(f+28))=cz^cA^cG^cH^cI
bc=24
Z=int32(uint32(t)>>(uint(i)%32))&b
cJ= *_i32(a,uint32(Z)+uint32(_consts[60]))
cK= *_i32(a,uint32(W)+uint32(_consts[59]))
aa=int32(uint32(t)>>(uint(g)%32))&b
bd= *_i32(a,uint32(aa)+uint32(_consts[59]))
*_i32(a,uint32(f+bc))=cJ^cK^bb^bd
cL= *_i32(a,uint32(a5)+uint32(_consts[58]))
cM= *_i32(a,uint32(a6)+uint32(_consts[61]))
cN= *_i32(a,uint32(T)+uint32(_consts[58]))
cO= *_i32(a,uint32(aa)+uint32(_consts[60]))
cP= *_i32(a,uint32(Y)+uint32(_consts[59]))
cQ= *_i32(a,uint32(X)+uint32(_consts[61]))
cR= *_i32(a,uint32(Z)+uint32(_consts[58]))
u=cN^(cO^(cP^(cQ^cR)))^q
be=int32(uint32(u)>>(uint(h)%32))&b
cS= *_i32(a,uint32(be)+uint32(_consts[59]))
bf=u&e<<(uint(d)%32)
cT= *_i32(a,uint32(bf)+uint32(_consts[60]))
ab=int32(uint32(u)>>(uint(i)%32))&b
cU= *_i32(a,uint32(ab)+uint32(_consts[58]))
*_i32(a,uint32(f+20))=cL^cM^cS^cT^cU
ac=16
cV= *_i32(a,uint32(aa)+uint32(_consts[61]))
cW= *_i32(a,uint32(W)+uint32(_consts[61]))
cX= *_i32(a,uint32(ab)+uint32(_consts[60]))
bg= *_i32(a,uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[59]))
*_i32(a,uint32(f+ac))=a7^(cV^(cW^cX))^bg
cY= *_i32(a,uint32(Z)+uint32(_consts[61]))
cZ= *_i32(a,uint32(X)+uint32(_consts[60]))
c0= *_i32(a,uint32(be)+uint32(_consts[60]))
c1= *_i32(a,uint32(ab)+uint32(_consts[61]))
c2= *_i32(a,uint32(bf)+uint32(_consts[58]))
v=bd^(bg^(c0^(c1^c2)^r))
ad=int32(uint32(v)>>(uint(g)%32))&b
c3= *_i32(a,uint32(ad)+uint32(_consts[61]))
bh=int32(uint32(v)>>(uint(i)%32))&b
c4= *_i32(a,uint32(bh)+uint32(_consts[59]))
ae=v&e<<(uint(d)%32)
c5= *_i32(a,uint32(ae)+uint32(_consts[60]))
af=int32(uint32(v)>>(uint(h)%32))&b
bi= *_i32(a,uint32(af)+uint32(_consts[58]))
w=cZ^(c3^c4^c5)^t^bi
bj=int32(uint32(w)>>(uint(i)%32))&b
c6= *_i32(a,uint32(bj)+uint32(_consts[59]))
ag=int32(uint32(w)>>(uint(g)%32))&b
c7= *_i32(a,uint32(ag)+uint32(_consts[60]))
bk=int32(uint32(w)>>(uint(h)%32))&b
c8= *_i32(a,uint32(bk)+uint32(_consts[58]))
bl=w&e<<(uint(d)%32)
c9= *_i32(a,uint32(bl)+uint32(_consts[61]))
bm=c8^c9
x=cY^(c6^c7)^u^bm
bn=int32(uint32(x)>>(uint(g)%32))&b
da= *_i32(a,uint32(bn)+uint32(_consts[59]))
ah=int32(uint32(x)>>(uint(i)%32))&b
db= *_i32(a,uint32(ah)+uint32(_consts[60]))
dc= *_i32(a,uint32(af)+uint32(_consts[59]))
*_i32(a,uint32(f+40))=da^db^dc^bm
bo= *_i32(a,uint32(bk)+uint32(_consts[60]))
bp= *_i32(a,uint32(bj)+uint32(_consts[61]))
bq=x&e<<(uint(d)%32)
dd= *_i32(a,uint32(bq)+uint32(_consts[60]))
de= *_i32(a,uint32(ag)+uint32(_consts[58]))
br=int32(uint32(x)>>(uint(h)%32))&b
df= *_i32(a,uint32(br)+uint32(_consts[59]))
*_i32(a,uint32(f+44))=bo^(bp^(dd^(de^df)))
dg= *_i32(a,uint32(ad)+uint32(_consts[58]))
dh= *_i32(a,uint32(Y)+uint32(_consts[58]))
di= *_i32(a,uint32(bn)+uint32(_consts[60]))
dj= *_i32(a,uint32(bq)+uint32(_consts[59]))
dk= *_i32(a,uint32(br)+uint32(_consts[61]))
dl= *_i32(a,uint32(ah)+uint32(_consts[58]))
y=dh^(di^(dj^(dk^dl)))^s
dm= *_i32(a,uint32(int32(uint32(y)>>(uint(h)%32))&b)+uint32(_consts[59]))
dn= *_i32(a,uint32(y&e<<(uint(d)%32))+uint32(_consts[60]))
bs=int32(uint32(y)>>(uint(g)%32))&b
do= *_i32(a,uint32(bs)+uint32(_consts[58]))
bt= *_i32(a,uint32(bh)+uint32(_consts[61]))
*_i32(a,uint32(f+36))=dg^dm^dn^do^bt
dp= *_i32(a,uint32(ah)+uint32(_consts[61]))
dq= *_i32(a,uint32(int32(uint32(y)>>(uint(i)%32))&b)+uint32(_consts[60]))
dr= *_i32(a,uint32(ae)+uint32(_consts[61]))
ds= *_i32(a,uint32(bs)+uint32(_consts[59]))
*_i32(a,uint32(f+32))=bi^(dp^(dq^(dr^ds)))
dt= *_i32(a,uint32(af)+uint32(_consts[60]))
du= *_i32(a,uint32(ad)+uint32(_consts[59]))
dv= *_i32(a,uint32(bl)+uint32(_consts[58]))
dw= *_i32(a,uint32(ag)+uint32(_consts[59]))
z=bo^(bp^(du^(dv^dw)))^x
bu=int32(uint32(z)>>(uint(g)%32))&b
dx= *_i32(a,uint32(bu)+uint32(_consts[61]))
bv=int32(uint32(z)>>(uint(h)%32))&b
dy= *_i32(a,uint32(bv)+uint32(_consts[58]))
ai=z&e<<(uint(d)%32)
dz= *_i32(a,uint32(ai)+uint32(_consts[60]))
bw= *_i32(a,uint32(int32(uint32(z)>>(uint(i)%32))&b)+uint32(_consts[59]))
A=dt^(dx^dy^dz)^v^bw
aj=A&e<<(uint(d)%32)
dA= *_i32(a,uint32(aj)+uint32(_consts[61]))
bx=int32(uint32(A)>>(uint(h)%32))&b
dB= *_i32(a,uint32(bx)+uint32(_consts[58]))
by= *_i32(a,uint32(int32(uint32(A)>>(uint(i)%32))&b)+uint32(_consts[59]))
bz= *_i32(a,uint32(int32(uint32(A)>>(uint(g)%32))&b)+uint32(_consts[60]))
B=bt^(dA^dB^by^bz^w)
bA=B&e<<(uint(d)%32)
bB= *_i32(a,uint32(bA)+uint32(_consts[58]))
dC= *_i32(a,uint32(aj)+uint32(_consts[58]))
bC=int32(uint32(B)>>(uint(V)%32))&e
bD= *_i32(a,uint32(bC<<(uint(d)%32))+uint32(_consts[61]))
*_i32(a,uint32(f+52))=bB^dC^by^bz^bD
dD= *_i32(a,uint32(ai)+uint32(_consts[61]))
dE= *_i32(a,uint32(bx)+uint32(_consts[60]))
ak=int32(uint32(B)>>(uint(g)%32))&b
dF= *_i32(a,uint32(ak)+uint32(_consts[61]))
dG= *_i32(a,uint32(aj)+uint32(_consts[59]))
bE=int32(uint32(B)>>(uint(ac)%32))&e
bF= *_i32(a,uint32(bE<<(uint(d)%32))+uint32(_consts[58]))
*_i32(a,uint32(f+48))=dD^(dE^(dF^dG))^bF
dH= *_i32(a,uint32(ae)+uint32(_consts[58]))
dI= *_i32(a,uint32(bA)+uint32(_consts[59]))
dJ= *_i32(a,uint32(ak)+uint32(_consts[60]))
C=bF^(bD^(dH^(dI^dJ)^y))
bG=int32(uint32(C)>>(uint(V)%32))&e
dK= *_i32(a,uint32(bG<<(uint(d)%32))+uint32(_consts[61]))
dL= *_i32(a,uint32(bu)+uint32(_consts[60]))
bH=int32(uint32(C)>>(uint(ac)%32))&e
bI=bH<<(uint(d)%32)
dM= *_i32(a,uint32(bI)+uint32(_consts[60]))
bJ= *_i32(a,uint32(C&e<<(uint(d)%32))+uint32(_consts[58]))
*_i32(a,uint32(f+60))=bw^(dK^dL^dM^bJ)
bK= *_i32(a,uint32(ak)+uint32(_consts[59]))
dN= *_i32(a,uint32(bv)+uint32(_consts[60]))
dO= *_i32(a,uint32(ai)+uint32(_consts[59]))
dP= *_i32(a,uint32(bI)+uint32(_consts[58]))
bL=int32(uint32(C)>>(uint(bc)%32))
dQ= *_i32(a,uint32(bL<<(uint(d)%32))+uint32(_consts[61]))
*_i32(a,uint32(f+56))=bK^(dN^(dO^(dP^dQ)))
if f==c{f=f- -64
aD=bK
aE=C
aF=B
aG=A
aH=z
aI=bH
aJ=bL
aK=bG
aL=bE
aM=bC
aN=bJ
aO=bB
goto c
}
l=c
al= -128
d:H=al+an
dR= *_i32(a,uint32(l))
*_i32(a,uint32(H+128))=dR
dS= *_i32(a,uint32(l+4))
*_i32(a,uint32(H+136))=dS
dT= *_i32(a,uint32(l- -64))
bM=31
am=16
*_i32(a,uint32(H+132))=dT&bM^am
dU= *_i32(a,uint32(l+68))
*_i32(a,uint32(H+140))=dU&bM^am
bN=al+am
if bN!=0{l=l+8
al=bN
goto d
}
m.G0=c+192
return 1
a:ao=16
if ao<=l2{goto e
}
J=l2
f:ap=J&3
if 4<=l2{goto g
}
N=I
h:O=N+l1
P=c+128+N<<2
ar=ap
i:bT=int32(*_u8(a,uint32(O)))
*_i32(a,uint32(P))=bT
as=1
at=ar-as
if at!=0{O=O+as
P=P+4
ar=at
goto i
}
j:au=base.B2i32(uint32(l2)<11)
goto b
e:J=ao
goto f
g:k=c+128
K=I
k:D=K+l1
bP=int32(*_u8(a,uint32(D)))
*_i32(a,uint32(k))=bP
aq=4
bQ=int32(*_u8(a,uint32(D+1)))
*_i32(a,uint32(k+aq))=bQ
bR=int32(*_u8(a,uint32(D+2)))
*_i32(a,uint32(k+8))=bR
bS=int32(*_u8(a,uint32(D+3)))
*_i32(a,uint32(k+12))=bS
L=K+aq
if J&28!=L{k=k+16
K=L
goto k
}
if ap==0{goto j
}
N=L
goto h
}
func Fn24576(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var cg,fh,e,fi,ch,g,ci,d,l,fj,cj,R,S,T,U,ck int32
var fk,fl,fm,cl,V,W,D,cm,X,Y,Z,fn,fo,fp,E,cn int32
var fq,fr,fs,co,ft,fu,n,fv,cp,fw,fx,u,fy,cq,c,fz int32
var aa,cr,ab,ac,ad,ae,cs,fA,fB,fC,ct,af,ag,F,cu,ah int32
var ai,aj,fD,fE,fF,G,cv,fG,cw,fH,ak,cx,cy,fI,fJ,b int32
var fK,fL,fM,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW,fX,fY,fZ int32
var f0,f1,f2,f3,f4,f5,f6,f7,cz,h,al,am,o,i,cA,H int32
var cB,an,cC,ao,cD,ap,f8,cE,j,I,f9,ga,v,cF,aq,cG int32
var cH,ar,as,at,au,k,cI,cJ,cK,av,aw,w,p,q,ax,cL int32
var cM,cN,cO,cP,cQ,cR,ay,az,cS,aA,aB,cT,gb,gc,gd,cU int32
var cV,cW,cX,ge,aC,gf,gg,gh,gi,cY,gj,aD,aE,cZ,aF,aG int32
var c0,gk,gl,gm,c1,c2,c3,c4,gn,aH,aI,aJ,c5,aK,aL,c6 int32
var gp,gq,gr,c7,c8,c9,da,gs,aM,db,gt,gu,aN,aO,dc,aP int32
var aQ,dd,gv,gw,gx,de,df,dg,dh,gy,aR,gz,gA,gB,gC,di int32
var gD,aS,aT,dj,aU,aV,dk,gE,gF,gG,dl,dm,dn,do,gH,aW int32
var gI,gJ,gK,gL,dp,gM,aX,aY,dq,aZ,a0,dr,gN,gO,gP,ds int32
var dt,du,dv,gQ,a1,dw,J,dx,a2,a3,gR,x,dy,dz,dA,dB int32
var gS,dC,dD,dE,a4,dF,dG,dH,dI,gT,gU,gV,dJ,dK,dL,dM int32
var gW,gX,gY,dN,a5,a6,dO,dP,gZ,dQ,g0,a7,dR,dS,a8,a9 int32
var g1,y,dT,dU,dV,dW,g2,dX,dY,g3,g4,g5,g6,dZ,g7,g8 int32
var g9,ha,hb,d0,hc,hd,d1,he,hf,hg,ba,bb,d2,bc,bd,d3 int32
var hh,hi,hj,d4,d5,d6,d7,hk,be,hl,hm,hn,ho,d8,hp,bf int32
var bg,d9,bh,bi,ea,hq,hr,hs,eb,ec,ed,ee,ht,bj,hu,bk int32
var bl,ef,bm,bn,eg,hv,hw,hx,eh,ei,ej,ek,hy,bo,hz,bp int32
var bq,el,br,bs,em,hA,hB,hC,en,eo,ep,eq,hD,bt,hE,bu int32
var bv,er,bw,bx,es,hF,hG,hH,et,eu,ev,ew,hI,by,hJ,bz int32
var bA,ex,bB,bC,ey,hK,hL,hM,ez,eA,eB,eC,hN,bD,hO,bE int32
var bF,eD,bG,bH,eE,hP,hQ,hR,eF,eG,eH,eI,hS,bI,hT,bJ int32
var bK,eJ,bL,bM,eK,hU,hV,hW,eL,eM,eN,eO,hX,bN,bO,bP int32
var eP,bQ,bR,eQ,hY,hZ,h0,eR,eS,eT,eU,h1,bS,h2,h3,r int32
var eV,f,h4,K,h5,eW,h6,h7,h8,z,A,h9,B,eX,bT,bU int32
var bV,bW,eY,ia,ib,ic,eZ,bX,bY,L,e0,bZ,b0,b1,id,ie int32
var ig,N,e1,ih,b2,ii,ij,e2,ik,e3,il,im,in,s,t,io int32
var C,e4,b3,b4,b5,b6,e5,ip,iq,ir,e6,b7,b8,O,e7,b9 int32
var ca,cb,is,it,iu,P,e8,iv,cc,iw,ix,e9,iy,fa,iz,iA int32
var iB,cd,iC,fb,fc,iD,ce,fd,iE,cf,fe,ff,fg,iF,Q int32
cg=0
fh=m.G0
e=fh-16
m.G0=e
*_i32(a,uint32(e)+12)=l2
fi=int32(*_u8(a,uint32(l2)))
if fi==cg{Q=cg
goto k
}
if l1!=0{goto W
}
ch=2352
X:g=l0+ch
if l1!=0{goto Y
}
ci=1712
Z:d=l0+ci
l=l2
aa:fj=8464903
cj=6
if l==0{goto ab
}
R=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if R==0{goto ac
}
S=8464904
T=l
U=cj
ck=R
ad:fk=int32(*_u8(a,uint32(ck)+uint32(_consts[63])))
fl=int32(*_u8(a,uint32(T)))
fm=int32(*_u8(a,uint32(fl)+uint32(_consts[63])))
if fk!=fm{goto ae
}
cl=1
V=T+cl
W=U-cl
D=int32(*_u8(a,uint32(S)))
if D==0{X=V
Y=D
Z=W
goto r
}
cm=1
if U!=cm{S=S+cm
T=V
U=W
ck=D
goto ad
}
X=V
Y=D
Z=W
r:if Z==0{goto af
}
fn=int32(*_u8(a,uint32(Y)+uint32(_consts[63])))
fo=int32(*_u8(a,uint32(X)))
fp=int32(*_u8(a,uint32(fo)+uint32(_consts[63])))
E=base.B2i32(fn==fp)
l:if E==0{goto d
}
cn=int32(*_u8(a,uint32(l)+6))
if 245<uint32((cn-58)&255){goto d
}
if 229<uint32((cn&-33-91)&255){goto d
}
fq=int32(*_u8(a,uint32(d)+8))
if fq&2!=0{goto ag
}
n= *_i32(a,uint32(e)+12)
fv= *_i32(a,uint32(g))
cp=2
*_i32(a,uint32(g))=fv|cp
fw= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=fw|cp
fx=m.G0
u=fx-16
m.G0=u
if l1!=0{goto ah
}
cq=l0+1580
c=l0+1632
ai:fz= *_i32(a,uint32(cq))
aa=8464903
cr=6
if n==0{goto aj
}
ab=int32(*_u8(a,uint32(n)))
if ab==0{goto ak
}
ac=n+1
ad=aa
ae=cr
cs=ab
al:fA=int32(*_u8(a,uint32(cs)+uint32(_consts[63])))
fB=int32(*_u8(a,uint32(ad)))
fC=int32(*_u8(a,uint32(fB)+uint32(_consts[63])))
if fA!=fC{goto am
}
ct=1
af=ad+ct
ag=ae-ct
F=int32(*_u8(a,uint32(ac)))
if F==0{ah=af
ai=F
aj=ag
goto s
}
cu=1
if ae!=cu{ac=ac+cu
ad=af
ae=ag
cs=F
goto al
}
ah=af
ai=F
aj=ag
s:if aj==0{goto an
}
fD=int32(*_u8(a,uint32(ai)+uint32(_consts[63])))
fE=int32(*_u8(a,uint32(ah)))
fF=int32(*_u8(a,uint32(fE)+uint32(_consts[63])))
G=base.B2i32(fD==fF)
m:if G!=0{goto ao
}
ap:Fn25226(m,c)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
K=94
aq:m.G0=u+16
if K==0{goto d
}
if K==27{s=0
t=K
goto e
}
h5=int32(*_u8(a,uint32(l0)+1075))
if h5&64==0{goto t
}
eW= *_i32(a,uint32(l0)+2064)
if eW!=0{goto ar
}
as:Fn24489(m,l0,9467511,0)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
t:h8= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=h8|64
d:z=0
A=1
h9=9113725
B= *_i32(a,uint32(e)+12)
eX=5
if B==0{goto at
}
bT=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if bT==0{goto au
}
bU=9113726
bV=B
bW=eX
eY=bT
av:ia=int32(*_u8(a,uint32(eY)+uint32(_consts[63])))
ib=int32(*_u8(a,uint32(bV)))
ic=int32(*_u8(a,uint32(ib)+uint32(_consts[63])))
if ia!=ic{goto aw
}
eZ=1
bX=bV+eZ
bY=bW-eZ
L=int32(*_u8(a,uint32(bU)))
if L==0{bZ=bX
b0=L
b1=bY
goto u
}
e0=1
if bW!=e0{bU=bU+e0
bV=bX
bW=bY
eY=L
goto av
}
bZ=bX
b0=L
b1=bY
u:if b1==0{goto ax
}
id=int32(*_u8(a,uint32(b0)+uint32(_consts[63])))
ie=int32(*_u8(a,uint32(bZ)))
ig=int32(*_u8(a,uint32(ie)+uint32(_consts[63])))
N=base.B2i32(id==ig)
n:if N==0{s=A
t=z
goto e
}
e1=int32(*_u8(a,uint32(B)+5))
if 245<uint32((e1-58)&255){s=A
t=z
goto e
}
if 229<uint32((e1&-33-91)&255){s=A
t=z
goto e
}
ih= *_i32(a,uint32(g))
b2=1
*_i32(a,uint32(g))=ih|b2
ii= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=ii|b2
ij= *_i32(a,uint32(d)+4)
if ij!=b2{s=A
t=z
goto e
}
e2=0
*_i32(a,uint32(d)+8)=e2
ik=int32(*_u8(a,uint32(l0)+1075))
if ik&64==e2{goto v
}
e3= *_i32(a,uint32(l0)+2064)
if e3!=0{goto ay
}
az:Fn24489(m,l0,9467593,0)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
v:in= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=in|64
s=A
t=z
e:io=8661808
C= *_i32(a,uint32(e)+12)
e4=6
if C==0{goto aA
}
b3=int32(*(*uint8)(unsafe.Add(a,_consts[65])))
if b3==0{goto aB
}
b4=8661809
b5=C
b6=e4
e5=b3
aC:ip=int32(*_u8(a,uint32(e5)+uint32(_consts[63])))
iq=int32(*_u8(a,uint32(b5)))
ir=int32(*_u8(a,uint32(iq)+uint32(_consts[63])))
if ip!=ir{goto aD
}
e6=1
b7=b5+e6
b8=b6-e6
O=int32(*_u8(a,uint32(b4)))
if O==0{b9=b7
ca=O
cb=b8
goto w
}
e7=1
if b6!=e7{b4=b4+e7
b5=b7
b6=b8
e5=O
goto aC
}
b9=b7
ca=O
cb=b8
w:if cb==0{goto aE
}
is=int32(*_u8(a,uint32(ca)+uint32(_consts[63])))
it=int32(*_u8(a,uint32(b9)))
iu=int32(*_u8(a,uint32(it)+uint32(_consts[63])))
P=base.B2i32(is==iu)
o:if P==0{goto p
}
e8=int32(*_u8(a,uint32(C)+6))
if 245<uint32((e8-58)&255){goto p
}
if 229<uint32((e8&-33-91)&255){goto p
}
iv= *_i32(a,uint32(g))
cc=64
*_i32(a,uint32(g))=iv|cc
iw= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=iw|cc
ix= *_i32(a,uint32(d)+4)
if ix!=cc{goto x
}
e9=0
*_i32(a,uint32(d)+8)=e9
iy=int32(*_u8(a,uint32(l0)+1075))
if iy&64==e9{goto y
}
fa= *_i32(a,uint32(l0)+2064)
if fa!=0{goto aF
}
aG:Fn24489(m,l0,9467552,0)
a=m.M
iA=m.ExcPending
if iA!=0{goto a
}
y:iB= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=iB|64
x:cd=0
iC= *_i32(a,uint32(e)+12)
fb=44
fc=Fn37989(m,iC,fb)
a=m.M
iD=int32(*_u8(a,uint32(fc)))
if iD==fb{goto aH
}
ce=cd
aI:if ce==0{Q=cd
goto k
}
*_i32(a,uint32(e)+12)=ce+1
fd=e+12
iE= *_i32(a,uint32(fd))
cf=iE
aJ:fe=int32(*_u8(a,uint32(cf)))
if base.B2i32(fe!=32)&base.B2i32(fe!=9)==0{goto aK
}
fg= *_i32(a,uint32(e)+12)
iF=int32(*_u8(a,uint32(fg)))
if iF!=0{l=fg
goto aa
}
Q=cd
k:m.G0=e+16
return Q
W:ch=2348
goto X
Y:ci=1728
goto Z
ab:E=base.B2i32(fj|l==0)&1
goto l
ac:X=l
Y=R
Z=cj
goto r
ae:E=0
goto l
af:E=1
goto l
ag:fr= *_i32(a,uint32(g))
*_i32(a,uint32(g))=fr|2
fs=int32(*_u8(a,uint32(l0)+1075))
if fs&64==0{goto d
}
co= *_i32(a,uint32(l0)+2064)
if co!=0{goto aL
}
aM:Fn24489(m,l0,9455567,0)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
goto d
aL:ft= *_i32(a,uint32(co)+4)
if ft<=0{goto d
}
goto aM
a:return 0
ah:fy= *_i32(a,uint32(l0)+16)
cq=fy+180
c=l0+1672
goto ai
z: *_i32(a,uint32(u)+12)=n+6
cw=u+12
fH= *_i32(a,uint32(cw))
ak=fH
aN:cx=int32(*_u8(a,uint32(ak)))
if base.B2i32(cx!=32)&base.B2i32(cx!=9)==0{goto aO
}
fI= *_i32(a,uint32(u)+12)
fJ=m.G0
b=fJ-1296
m.G0=b
fK= *_i32(a,uint32(c)+8)
Fn24796(m,c+4)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
Fn24664(m,c)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
fN= *_i32(a,uint32(c)+8)
fO= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[fO].(func(*base.Module,int32))(m,fN)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
*_i32(a,uint32(c)+8)=0
fQ= *_i32(a,uint32(c)+12)
fR= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[fR].(func(*base.Module,int32))(m,fQ)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
*_i32(a,uint32(c)+12)=0
fT= *_i32(a,uint32(c)+16)
fU= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[fU].(func(*base.Module,int32))(m,fT)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
*_i32(a,uint32(c)+16)=0
fW= *_i32(a,uint32(c)+20)
fX= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[fX].(func(*base.Module,int32))(m,fW)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
*_i32(a,uint32(c)+20)=0
fZ= *_i32(a,uint32(c)+24)
f0= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[f0].(func(*base.Module,int32))(m,fZ)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
*_i32(a,uint32(c)+24)=0
f2= *_i32(a,uint32(c)+28)
f3= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[f3].(func(*base.Module,int32))(m,f2)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
f5=0
*_u8(a,uint32(c)+36)=uint8(f5)
*_i64(a,uint32(c)+28)=0
f6=int32(*_u8(a,uint32(c)+37))
f7=f6&252
*_u8(a,uint32(c)+37)=uint8(f7)
cz=c+28
h=fI
f:al=int32(*_u8(a,uint32(h)))
if al==9{goto A
}
if al==32{goto A
}
am=al
o= -252
aP:i=b+1040+o
cA=am&255
if cA==0{goto B
}
if cA==61{goto B
}
*_u8(a,uint32(i+252))=uint8(am)
H=h+o
cB=H+253
an=int32(*_u8(a,uint32(cB)))
if an==0{goto C
}
if an==61{goto C
}
*_u8(a,uint32(i+253))=uint8(an)
cC=H+254
ao=int32(*_u8(a,uint32(cC)))
if ao==0{goto D
}
if ao==61{goto D
}
*_u8(a,uint32(i+254))=uint8(ao)
cD=H+255
ap=int32(*_u8(a,uint32(cD)))
if ap==0{goto q
}
if ap==61{goto q
}
if o==0{goto q
}
*_u8(a,uint32(i+255))=uint8(ap)
f8=int32(*_u8(a,uint32(H+256)))
am=f8
o=o+4
goto aP
aj:G=base.B2i32(n|aa==0)&1
goto m
ak:ah=aa
ai=ab
aj=cr
goto s
am:G=0
goto m
an:G=1
goto m
ao:cv=int32(*_u8(a,uint32(n)+6))
if cv==9{goto z
}
if cv==32{goto z
}
goto ap
aO:cy=ak+1
*_i32(a,uint32(cw))=cy
ak=cy
goto aN
aQ:m.G0=b+1296
Fn24797(m,c+4,fz)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
K=f
goto aq
c:goto aQ
b:r=cP
aR:eV=int32(*_u8(a,uint32(r)))
switch eV-32{case 0:goto aS
case 1,2,3,4,5,6,7,8,9,10,11:h=r
goto f
case 12:goto aT
default:}
if eV!=9{h=r
goto f
}
aS:r=r+1
goto aR
aU:ba=b+1040
bb=8777123
if ba==0{goto aV
}
d2=int32(*_u8(a,uint32(ba)))
if d2!=0{goto aW
}
d7=bb
aX:hk=int32(*_u8(a,uint32(d7)))
be=base.B2i32(hk==0)
E:if be!=0{goto aY
}
bJ=b+1040
bK=8829543
if bJ==0{goto aZ
}
eJ=int32(*_u8(a,uint32(bJ)))
if eJ!=0{goto a0
}
eO=bK
a1:hX=int32(*_u8(a,uint32(eO)))
bN=base.B2i32(hX==0)
F:if bN==0{goto b
}
bO=b+16
bP=8879606
if bO==0{goto a2
}
eP=int32(*_u8(a,uint32(bO)))
if eP!=0{goto a3
}
eU=bP
a4:h1=int32(*_u8(a,uint32(eU)))
bS=base.B2i32(h1==0)
G:if bS==0{goto b
}
h2=int32(*_u8(a,uint32(c)+37))
h3=h2|2
*_u8(a,uint32(c)+37)=uint8(h3)
goto b
g:if fK!=0{goto a5
}
a6:d1=61
he= *_i32(a,uint32(c)+8)
if he==0{f=d1
goto c
}
hf= *_i32(a,uint32(c)+24)
if hf==0{goto a7
}
a8:f=0
goto c
A:h=h+1
goto f
h:f9=0
*_u8(a,uint32(I))=uint8(f9)
ga=int32(*_u8(a,uint32(j)))
if ga!=61{goto g
}
v=int32(*_u8(a,uint32(j)+1))
cF=base.B2i32(v==34)
if v==34{goto a9
}
aq=j+1
ba:if v==34{goto bb
}
cG=1
bc:cH=int32(*_u8(a,uint32(j+cG)))
if cH==0{goto bd
}
ar=1023
as=aq
at=0
au=cH
k=b+16
be:if ar!=0{goto bf
}
cM=as
cN=at
cO=k
bg:if cN&1!=0{goto g
}
cP=cM
cQ=cO
bh:cR=0
*_u8(a,uint32(cQ))=uint8(cR)
ay=b+1040
az=8988014
if ay==cR{goto bi
}
cS=int32(*_u8(a,uint32(ay)))
if cS!=0{goto bj
}
cX=az
bk:ge=int32(*_u8(a,uint32(cX)))
aC=base.B2i32(ge==0)
H:if aC!=0{goto bl
}
aD=b+1040
aE=8956127
if aD==0{goto bm
}
cZ=int32(*_u8(a,uint32(aD)))
if cZ!=0{goto bn
}
c4=aE
bo:gn=int32(*_u8(a,uint32(c4)))
aH=base.B2i32(gn==0)
I:if aH!=0{goto bp
}
aN=b+1040
aO=8774911
if aN==0{goto bq
}
dc=int32(*_u8(a,uint32(aN)))
if dc!=0{goto br
}
dh=aO
bs:gy=int32(*_u8(a,uint32(dh)))
aR=base.B2i32(gy==0)
J:if aR!=0{goto bt
}
aS=b+1040
aT=8879722
if aS==0{goto bu
}
dj=int32(*_u8(a,uint32(aS)))
if dj!=0{goto bv
}
do=aT
bw:gH=int32(*_u8(a,uint32(do)))
aW=base.B2i32(gH==0)
K:if aW!=0{goto bx
}
aX=b+1040
aY=8689895
if aX==0{goto by
}
dq=int32(*_u8(a,uint32(aX)))
if dq!=0{goto bz
}
dv=aY
bA:gQ=int32(*_u8(a,uint32(dv)))
a1=base.B2i32(gQ==0)
L:if a1==0{goto aU
}
dw=b+16
*_i32(a,uint32(b)+12)=dw
J=dw
bB:dx=int32(*_u8(a,uint32(J)))
if dx==9{goto M
}
if dx==32{goto M
}
*_i32(a,uint32(b)+12)=J
a2=b+12
a3=b+4
gR= *_i32(a,uint32(a2))
*_i64(a,uint32(a3))=0
x=0
bC:dy=x+gR
dz=int32(*_u8(a,uint32(dy)))
if dz==0{goto N
}
if dz==44{goto N
}
dA=1
dB=x+dA
if uint32(dB)<=32{x=dB
goto bC
}
dC=dA
bD:dD=dC
bE:if dD!=0{goto b
}
dE=0
a4=dE
dF=dE
bF:dG=b+4
dH=8822008
dI=Fn37997(m,dH)
a=m.M
gT= *_i32(a,uint32(dG)+4)
if dI==gT{goto bG
}
dJ=0
bH:if dJ!=0{goto bI
}
dK=b+4
dL=8481839
dM=Fn37997(m,dL)
a=m.M
gW= *_i32(a,uint32(dK)+4)
if dM==gW{goto bJ
}
dN=0
bK:a5=base.B2i32(dN!=0)|a4
a6=dF
bL:dO=b+12
dP= *_i32(a,uint32(dO))
gZ=int32(*_u8(a,uint32(dP)))
if gZ==44{goto bM
}
dQ=5
bN:if dQ==0{goto bO
}
bP:if a6&1!=0{goto bQ
}
if a5&1==0{goto b
}
g8= *_i32(a,uint32(c)+24)
g9= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[g9].(func(*base.Module,int32))(m,g8)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
hb= *(*int32)(unsafe.Add(a,_consts[67]))
d0=m.T0[hb].(func(*base.Module,int32)int32)(m,8481839)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
*_i32(a,uint32(c)+24)=d0
if d0!=0{goto b
}
bR:f=27
goto c
B:cE=252
j=h+o+cE
I=i+cE
goto h
C:j=cB
I=i+253
goto h
D:j=cC
I=i+254
goto h
bS:j=cD
I=i+255
goto h
q:goto bS
a9:aq=j+2
goto ba
bb:cG=2
goto bc
bd:cP=aq
cQ=b+16
goto bh
bf:cI=1
cJ=ar-cI
if at&cI!=0{goto i
}
cK=au&255
switch cK-10{case 0,3:goto bT
case 1,2,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,25,26,27,28,29,30,31,32,33:goto i
case 24:goto bU
case 34:goto bV
default:}
if cK!=92{goto i
}
if v==34{w=cJ
p=1
q=k
goto j
}
i: *_u8(a,uint32(k))=uint8(au)
w=cJ
p=0
q=k+1
j:ax=as+1
cL=int32(*_u8(a,uint32(ax)))
if cL!=0{ar=w
as=ax
at=p
au=cL
k=q
goto be
}
cM=ax
cN=p
cO=q
goto bg
bT:aw=0
if cF==aw{w=aw
p=aw
q=k
goto j
}
goto g
bU:av=0
if cF==av{goto g
}
w=av
p=av
q=k
goto j
bV:if v==34{goto i
}
w=0
p=0
q=k
goto j
bi:aC=base.B2i32(ay|az==0)
goto H
bj:aA=b+1041
aB=az
cT=cS
bW:gb=int32(*_u8(a,uint32(cT)+uint32(_consts[63])))
gc=int32(*_u8(a,uint32(aB)))
gd=int32(*_u8(a,uint32(gc)+uint32(_consts[63])))
if gb!=gd{goto bX
}
cU=1
cV=aB+cU
cW=int32(*_u8(a,uint32(aA)))
if cW!=0{aA=aA+cU
aB=cV
cT=cW
goto bW
}
cX=cV
goto bk
bX:aC=0
goto H
bl:gf= *_i32(a,uint32(c)+8)
gg= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[gg].(func(*base.Module,int32))(m,gf)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
gi= *(*int32)(unsafe.Add(a,_consts[67]))
cY=m.T0[gi].(func(*base.Module,int32)int32)(m,b+16)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
*_i32(a,uint32(c)+8)=cY
if cY!=0{goto b
}
f=27
goto c
bm:aH=base.B2i32(aD|aE==0)
goto I
bn:aF=b+1041
aG=aE
c0=cZ
bY:gk=int32(*_u8(a,uint32(c0)+uint32(_consts[63])))
gl=int32(*_u8(a,uint32(aG)))
gm=int32(*_u8(a,uint32(gl)+uint32(_consts[63])))
if gk!=gm{goto bZ
}
c1=1
c2=aG+c1
c3=int32(*_u8(a,uint32(aF)))
if c3!=0{aF=aF+c1
aG=c2
c0=c3
goto bY
}
c4=c2
goto bo
bZ:aH=0
goto I
bp:aI=b+16
aJ=8879606
if aI==0{goto b0
}
c5=int32(*_u8(a,uint32(aI)))
if c5!=0{goto b1
}
da=aJ
b2:gs=int32(*_u8(a,uint32(da)))
aM=base.B2i32(gs==0)
O:if aM==0{goto b
}
db=1
*_i32(a,uint32(c)+32)=db
gt=int32(*_u8(a,uint32(c)+37))
gu=gt|db
*_u8(a,uint32(c)+37)=uint8(gu)
goto b
b0:aM=base.B2i32(aI|aJ==0)
goto O
b1:aK=b+17
aL=aJ
c6=c5
b3:gp=int32(*_u8(a,uint32(c6)+uint32(_consts[63])))
gq=int32(*_u8(a,uint32(aL)))
gr=int32(*_u8(a,uint32(gq)+uint32(_consts[63])))
if gp!=gr{goto b4
}
c7=1
c8=aL+c7
c9=int32(*_u8(a,uint32(aK)))
if c9!=0{aK=aK+c7
aL=c8
c6=c9
goto b3
}
da=c8
goto b2
b4:aM=0
goto O
bq:aR=base.B2i32(aN|aO==0)
goto J
br:aP=b+1041
aQ=aO
dd=dc
b5:gv=int32(*_u8(a,uint32(dd)+uint32(_consts[63])))
gw=int32(*_u8(a,uint32(aQ)))
gx=int32(*_u8(a,uint32(gw)+uint32(_consts[63])))
if gv!=gx{goto b6
}
de=1
df=aQ+de
dg=int32(*_u8(a,uint32(aP)))
if dg!=0{aP=aP+de
aQ=df
dd=dg
goto b5
}
dh=df
goto bs
b6:aR=0
goto J
bt:gz= *_i32(a,uint32(c)+16)
gA= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[gA].(func(*base.Module,int32))(m,gz)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
gC= *(*int32)(unsafe.Add(a,_consts[67]))
di=m.T0[gC].(func(*base.Module,int32)int32)(m,b+16)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
*_i32(a,uint32(c)+16)=di
if di!=0{goto b
}
f=27
goto c
bu:aW=base.B2i32(aS|aT==0)
goto K
bv:aU=b+1041
aV=aT
dk=dj
b7:gE=int32(*_u8(a,uint32(dk)+uint32(_consts[63])))
gF=int32(*_u8(a,uint32(aV)))
gG=int32(*_u8(a,uint32(gF)+uint32(_consts[63])))
if gE!=gG{goto b8
}
dl=1
dm=aV+dl
dn=int32(*_u8(a,uint32(aU)))
if dn!=0{aU=aU+dl
aV=dm
dk=dn
goto b7
}
do=dm
goto bw
b8:aW=0
goto K
bx:gI= *_i32(a,uint32(c)+20)
gJ= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[gJ].(func(*base.Module,int32))(m,gI)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
gL= *(*int32)(unsafe.Add(a,_consts[67]))
dp=m.T0[gL].(func(*base.Module,int32)int32)(m,b+16)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
*_i32(a,uint32(c)+20)=dp
if dp!=0{goto b
}
f=27
goto c
by:a1=base.B2i32(aX|aY==0)
goto L
bz:aZ=b+1041
a0=aY
dr=dq
b9:gN=int32(*_u8(a,uint32(dr)+uint32(_consts[63])))
gO=int32(*_u8(a,uint32(a0)))
gP=int32(*_u8(a,uint32(gO)+uint32(_consts[63])))
if gN!=gP{goto ca
}
ds=1
dt=a0+ds
du=int32(*_u8(a,uint32(aZ)))
if du!=0{aZ=aZ+ds
a0=dt
dr=du
goto b9
}
dv=dt
goto bA
ca:a1=0
goto L
M:J=J+1
goto bB
cb:if x==0{goto cc
}
gS= *_i32(a,uint32(a2))
*_i32(a,uint32(a3))=gS
*_i32(a,uint32(a3)+4)=x
*_i32(a,uint32(a2))=dy
dC=0
goto bD
N:goto cb
cc:dD=2
goto bE
bG:gU= *_i32(a,uint32(dG))
gV=Fn25110(m,gU,dH,dI)
a=m.M
dJ=base.B2i32(gV!=0)
goto bH
bI:a5=a4
a6=1
goto bL
bJ:gX= *_i32(a,uint32(dK))
gY=Fn25110(m,gX,dL,dM)
a=m.M
dN=base.B2i32(gY!=0)
goto bK
bM: *_i32(a,uint32(dO))=dP+1
dQ=0
goto bN
bO:g0= *_i32(a,uint32(b)+12)
a7=g0
cd:dR=int32(*_u8(a,uint32(a7)))
if base.B2i32(dR!=32)&base.B2i32(dR!=9)==0{goto ce
}
a8=b+12
a9=b+4
g1= *_i32(a,uint32(a8))
*_i64(a,uint32(a9))=0
y=0
cf:dT=y+g1
dU=int32(*_u8(a,uint32(dT)))
if dU==0{goto P
}
if dU==44{goto P
}
dV=1
dW=y+dV
if uint32(dW)<=32{y=dW
goto cf
}
dX=dV
cg:dY=dX
ch:if dY==0{a4=a5
dF=a6
goto bF
}
goto bP
ce:dS=a7+1
*_i32(a,uint32(b)+12)=dS
a7=dS
goto cd
ci:if y==0{goto cj
}
g2= *_i32(a,uint32(a8))
*_i32(a,uint32(a9))=g2
*_i32(a,uint32(a9)+4)=y
*_i32(a,uint32(a8))=dT
dX=0
goto cg
P:goto ci
cj:dY=2
goto ch
bQ:g3= *_i32(a,uint32(c)+24)
g4= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[g4].(func(*base.Module,int32))(m,g3)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
g6= *(*int32)(unsafe.Add(a,_consts[67]))
dZ=m.T0[g6].(func(*base.Module,int32)int32)(m,8822008)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
*_i32(a,uint32(c)+24)=dZ
if dZ==0{goto bR
}
goto b
a5:hd=int32(*_u8(a,uint32(c)+37))
if hd&1==0{f=61
goto c
}
goto a6
a7:hg=int32(*_u8(a,uint32(c)+36))
if hg&1!=0{f=d1
goto c
}
goto a8
aV:be=base.B2i32(ba|bb==0)
goto E
aW:bc=b+1041
bd=bb
d3=d2
ck:hh=int32(*_u8(a,uint32(d3)+uint32(_consts[63])))
hi=int32(*_u8(a,uint32(bd)))
hj=int32(*_u8(a,uint32(hi)+uint32(_consts[63])))
if hh!=hj{goto cl
}
d4=1
d5=bd+d4
d6=int32(*_u8(a,uint32(bc)))
if d6!=0{bc=bc+d4
bd=d5
d3=d6
goto ck
}
d7=d5
goto aX
cl:be=0
goto E
aY:hl= *_i32(a,uint32(cz))
hm= *(*int32)(unsafe.Add(a,_consts[66]))
m.T0[hm].(func(*base.Module,int32))(m,hl)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
ho= *(*int32)(unsafe.Add(a,_consts[67]))
d8=m.T0[ho].(func(*base.Module,int32)int32)(m,b+16)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
*_i32(a,uint32(cz))=d8
if d8==0{goto cm
}
bf=b+16
bg=8543805
if bf==0{goto cn
}
d9=int32(*_u8(a,uint32(bf)))
if d9!=0{goto co
}
ee=bg
cp:ht=int32(*_u8(a,uint32(ee)))
bj=base.B2i32(ht==0)
Q:if bj!=0{goto cq
}
bk=b+16
bl=9385462
if bk==0{goto cr
}
ef=int32(*_u8(a,uint32(bk)))
if ef!=0{goto cs
}
ek=bl
ct:hy=int32(*_u8(a,uint32(ek)))
bo=base.B2i32(hy==0)
R:if bo!=0{goto cu
}
bp=b+16
bq=9380586
if bp==0{goto cv
}
el=int32(*_u8(a,uint32(bp)))
if el!=0{goto cw
}
eq=bq
cx:hD=int32(*_u8(a,uint32(eq)))
bt=base.B2i32(hD==0)
S:if bt!=0{goto cy
}
bu=b+16
bv=9207675
if bu==0{goto cz
}
er=int32(*_u8(a,uint32(bu)))
if er!=0{goto cA
}
ew=bv
cB:hI=int32(*_u8(a,uint32(ew)))
by=base.B2i32(hI==0)
T:if by!=0{goto cC
}
bz=b+16
bA=9380806
if bz==0{goto cD
}
ex=int32(*_u8(a,uint32(bz)))
if ex!=0{goto cE
}
eC=bA
cF:hN=int32(*_u8(a,uint32(eC)))
bD=base.B2i32(hN==0)
U:if bD!=0{goto cG
}
bE=b+16
bF=9207688
if bE==0{goto cH
}
eD=int32(*_u8(a,uint32(bE)))
if eD!=0{goto cI
}
eI=bF
cJ:hS=int32(*_u8(a,uint32(eI)))
bI=base.B2i32(hS==0)
V:if bI==0{goto cK
}
hT=5
*_u8(a,uint32(c)+36)=uint8(hT)
goto b
cm:f=27
goto c
cn:bj=base.B2i32(bf|bg==0)
goto Q
co:bh=b+17
bi=bg
ea=d9
cL:hq=int32(*_u8(a,uint32(ea)+uint32(_consts[63])))
hr=int32(*_u8(a,uint32(bi)))
hs=int32(*_u8(a,uint32(hr)+uint32(_consts[63])))
if hq!=hs{goto cM
}
eb=1
ec=bi+eb
ed=int32(*_u8(a,uint32(bh)))
if ed!=0{bh=bh+eb
bi=ec
ea=ed
goto cL
}
ee=ec
goto cp
cM:bj=0
goto Q
cq:hu=1
*_u8(a,uint32(c)+36)=uint8(hu)
goto b
cr:bo=base.B2i32(bk|bl==0)
goto R
cs:bm=b+17
bn=bl
eg=ef
cN:hv=int32(*_u8(a,uint32(eg)+uint32(_consts[63])))
hw=int32(*_u8(a,uint32(bn)))
hx=int32(*_u8(a,uint32(hw)+uint32(_consts[63])))
if hv!=hx{goto cO
}
eh=1
ei=bn+eh
ej=int32(*_u8(a,uint32(bm)))
if ej!=0{bm=bm+eh
bn=ei
eg=ej
goto cN
}
ek=ei
goto ct
cO:bo=0
goto R
cu:hz=0
*_u8(a,uint32(c)+36)=uint8(hz)
goto b
cv:bt=base.B2i32(bp|bq==0)
goto S
cw:br=b+17
bs=bq
em=el
cP:hA=int32(*_u8(a,uint32(em)+uint32(_consts[63])))
hB=int32(*_u8(a,uint32(bs)))
hC=int32(*_u8(a,uint32(hB)+uint32(_consts[63])))
if hA!=hC{goto cQ
}
en=1
eo=bs+en
ep=int32(*_u8(a,uint32(br)))
if ep!=0{br=br+en
bs=eo
em=ep
goto cP
}
eq=eo
goto cx
cQ:bt=0
goto S
cy:hE=2
*_u8(a,uint32(c)+36)=uint8(hE)
goto b
cz:by=base.B2i32(bu|bv==0)
goto T
cA:bw=b+17
bx=bv
es=er
cR:hF=int32(*_u8(a,uint32(es)+uint32(_consts[63])))
hG=int32(*_u8(a,uint32(bx)))
hH=int32(*_u8(a,uint32(hG)+uint32(_consts[63])))
if hF!=hH{goto cS
}
et=1
eu=bx+et
ev=int32(*_u8(a,uint32(bw)))
if ev!=0{bw=bw+et
bx=eu
es=ev
goto cR
}
ew=eu
goto cB
cS:by=0
goto T
cC:hJ=3
*_u8(a,uint32(c)+36)=uint8(hJ)
goto b
cD:bD=base.B2i32(bz|bA==0)
goto U
cE:bB=b+17
bC=bA
ey=ex
cT:hK=int32(*_u8(a,uint32(ey)+uint32(_consts[63])))
hL=int32(*_u8(a,uint32(bC)))
hM=int32(*_u8(a,uint32(hL)+uint32(_consts[63])))
if hK!=hM{goto cU
}
ez=1
eA=bC+ez
eB=int32(*_u8(a,uint32(bB)))
if eB!=0{bB=bB+ez
bC=eA
ey=eB
goto cT
}
eC=eA
goto cF
cU:bD=0
goto U
cG:hO=4
*_u8(a,uint32(c)+36)=uint8(hO)
goto b
cH:bI=base.B2i32(bE|bF==0)
goto V
cI:bG=b+17
bH=bF
eE=eD
cV:hP=int32(*_u8(a,uint32(eE)+uint32(_consts[63])))
hQ=int32(*_u8(a,uint32(bH)))
hR=int32(*_u8(a,uint32(hQ)+uint32(_consts[63])))
if hP!=hR{goto cW
}
eF=1
eG=bH+eF
eH=int32(*_u8(a,uint32(bG)))
if eH!=0{bG=bG+eF
bH=eG
eE=eH
goto cV
}
eI=eG
goto cJ
cW:bI=0
goto V
cK:f=61
goto c
aZ:bN=base.B2i32(bJ|bK==0)
goto F
a0:bL=b+1041
bM=bK
eK=eJ
cX:hU=int32(*_u8(a,uint32(eK)+uint32(_consts[63])))
hV=int32(*_u8(a,uint32(bM)))
hW=int32(*_u8(a,uint32(hV)+uint32(_consts[63])))
if hU!=hW{goto cY
}
eL=1
eM=bM+eL
eN=int32(*_u8(a,uint32(bL)))
if eN!=0{bL=bL+eL
bM=eM
eK=eN
goto cX
}
eO=eM
goto a1
cY:bN=0
goto F
a2:bS=base.B2i32(bO|bP==0)
goto G
a3:bQ=b+17
bR=bP
eQ=eP
cZ:hY=int32(*_u8(a,uint32(eQ)+uint32(_consts[63])))
hZ=int32(*_u8(a,uint32(bR)))
h0=int32(*_u8(a,uint32(hZ)+uint32(_consts[63])))
if hY!=h0{goto c0
}
eR=1
eS=bR+eR
eT=int32(*_u8(a,uint32(bQ)))
if eT!=0{bQ=bQ+eR
bR=eS
eQ=eT
goto cZ
}
eU=eS
goto a4
c0:bS=0
goto G
aT:h=r+1
goto f
ar:h6= *_i32(a,uint32(eW)+4)
if h6<=0{goto t
}
goto as
at:N=base.B2i32(h9|B==0)&1
goto n
au:bZ=B
b0=bT
b1=eX
goto u
aw:N=0
goto n
ax:N=1
goto n
ay:il= *_i32(a,uint32(e3)+4)
if il<=0{goto v
}
goto az
p:if s==0{Q=t
goto k
}
goto x
aA:P=base.B2i32(io|C==0)&1
goto o
aB:b9=C
ca=b3
cb=e4
goto w
aD:P=0
goto o
aE:P=1
goto o
aF:iz= *_i32(a,uint32(fa)+4)
if iz<=0{goto y
}
goto aG
aH:ce=fc
goto aI
aK:ff=cf+1
*_i32(a,uint32(fd))=ff
cf=ff
goto aJ
}
func Fn25740(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,dh,b,di,dj,V,bH,dk,dl,bI,bJ,ay,L,az,W,bK int32
var aA,bL,bM,af,ag,bN,bO,dm,dn,do,x,bP,X,aB,dp,bQ int32
var aC,bR,aD,aE,bS,bT,aF,dq,aG,y,dr,ds,dt,z,bU,Y int32
var aH,du,bV,aI,bW,aJ,aK,bX,bY,aL,dv,aM,A,dw,dx,dy int32
var B,bZ,Z,aN,dz,b0,aO,b1,aP,aQ,b2,b3,aR,dA,aS,C int32
var dB,dC,b4,dD,dE,dF,dG,b5,dH,dI,dJ,dK,dL,dM,dN,dO int32
var ah,b6,b7,dP,aT,b8,aU,b9,aV,dQ,dR,dS,D,ca,aa,aW int32
var dT,cb,aX,cc,aY,aZ,cd,ce,a0,dU,a1,E,dV,dW,dX,F int32
var cf,ab,a2,dY,cg,a3,ch,a4,a5,ci,cj,a6,dZ,a7,G,ck int32
var d0,d1,cl,cm,d2,cn,d3,a8,a9,ba,bb,d4,co,bc,bd,be int32
var cp,cq,cr,bf,cs,bg,ct,d,cu,d5,d6,ac,q,k,g,e int32
var d7,d8,d9,ea,eb,H,cv,ad,bh,ec,cw,bi,cx,bj,bk,cy int32
var cz,bl,ed,bm,I,ai,cA,cB,ee,bn,cC,bo,cD,bp,ef,eg int32
var eh,ei,cE,ej,N,bq,ek,c,v,cF,br,cG,cH,aj,w,el int32
var bs,cI,em,en,eo,ep,eq,er,es,ak,al,ae,bt,cJ,O,et int32
var eu,ev,ew,ex,ey,cK,ez,eA,eB,eC,eD,eE,am,an,cL,cM int32
var eF,ao,eG,eH,cN,cO,eI,eJ,eK,cP,cQ,eL,eM,eN,cR,cS int32
var eO,eP,eQ,cT,cU,ap,aq,ar,as,eR,cV,bu,cW,cX,J,at int32
var K,eS,eT,eU,eV,eW,eX,eY,eZ,au,s,e0,e1,e2,t,e3 int32
var e4,e5,av,e6,e7,e8,bv,e9,fa,fb,fc,fd,fe,cY,ff,fg int32
var fh,fi,fj,fk,fl,bw,cZ,fm,fn,fo,c0,fp,fq,fr,c1,fs int32
var ft,bx,c2,fu,fv,c3,fw,fx,fy,fz,fA,fB,fC,fD,fE,fF int32
var fG,fH,fI,fJ,fK,fL,fM,fN,by,c4,P,Q,R,S,T,U int32
var aw,c5,c6,fO,bz,c7,bA,c8,bB,ax,c9,da,fP,bC,db,bD int32
var dc,bE,fQ,fR,fS,fT,bF,fU,u,fV,fW,fX,fY,bG,fZ,f0 int32
var f1,f2,dd,f3,f4,f5,f6,f7,h,i,l,j,n,o,p,f8 int32
var f9,ga,gb,gc,gd,r,de,df,ge,gf,gg int32
var dg,gh,gi,gj,gk int64
_,_,_,_,_,_,_=fb,fk,fq,fz,fI,fM,fS
f=0
dh=m.G0
b=dh-96
m.G0=b
*_i32(a,uint32(b)+56)=f
*_i32(a,uint32(b)+52)=f
*_i32(a,uint32(b)+48)=f
*_i32(a,uint32(b)+44)=f
*_i32(a,uint32(b)+40)=f
*_i32(a,uint32(b)+24)=f
*_i32(a,uint32(b)+20)=f
*_i32(a,uint32(b)+16)=f
*_i32(a,uint32(b)+12)=f
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b)+4)=f
if l4!=0{goto C
}
D:di=Fn25721(m,l0,b+20,b+16,l2,l3)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if di!=0{goto E
}
V= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+88)=V
*_i32(a,uint32(b)+84)=V
bH= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+92)=bH
if uint32(bH)<=13{goto F
}
bI=9413612
bJ=int32(*_u8(a,uint32(V)))
if bJ==0{goto G
}
ay=V+1
L=bI
az=13
W=bJ
H:bK=int32(*_u8(a,uint32(L)))
if W!=bK{af=L
ag=W
goto l
}
if bK==0{af=L
ag=W
goto l
}
if az==0{af=L
ag=W
goto l
}
aA=1
bL=L+aA
bM=int32(*_u8(a,uint32(ay)))
if bM!=0{ay=ay+aA
L=bL
az=az-aA
W=bM
goto H
}
af=bL
ag=0
l:bN=af
bO=ag
I:dm=int32(*_u8(a,uint32(bN)))
if bO-dm!=0{goto J
}
*_i32(a,uint32(b)+88)=V+15
x=b+84
bP=b+8
X= -1
if x==0{y=X
goto d
}
aB= *_i32(a,uint32(x)+8)
dp= *_i32(a,uint32(x))
bQ=aB+dp
aC= *_i32(a,uint32(x)+4)
bR=bQ-aC
if uint32(bR)<4{y=X
goto d
}
if uint32(aB)<uint32(bR){y=X
goto d
}
aD= *_i32(a,uint32(aC))
aE=aC+4
*_i32(a,uint32(x)+4)=aE
bS=bQ-aE
if uint32(aB)<uint32(bS){y=X
goto d
}
bT=8
aF=int32(uint32((aD^base.I32_rotr(aD,int32(16)))&-16711936)>>(uint(bT)%32))^base.I32_rotr(aD,bT)
if uint32(bS)<uint32(aF){y=X
goto d
}
*_i32(a,uint32(b+56))=aE
dq= *_i32(a,uint32(x)+4)
*_i32(a,uint32(x)+4)=dq+aF
aG=0
if bP==aG{y=aG
goto d
}
*_i32(a,uint32(bP))=aF
y=aG
d:if y==0{goto K
}
L:ds=Fn25714(m,l0,-14,8845248)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
r=ds
c:de= *_i32(a,uint32(b)+20)
if de!=0{goto M
}
N:m.G0=b+96
return r
C: *_i32(a,uint32(l4))=0
goto D
a:return 0
E:r= -1
goto c
F:dk=Fn25714(m,l0,-14,8468732)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
r=dk
goto c
G:bN=bI
bO=0
goto I
J:dn=Fn25714(m,l0,-14,8832706)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
r=dn
goto c
O:z=b+84
bU=b+8
Y= -1
if z==0{A=Y
goto e
}
aH= *_i32(a,uint32(z)+8)
du= *_i32(a,uint32(z))
bV=aH+du
aI= *_i32(a,uint32(z)+4)
bW=bV-aI
if uint32(bW)<4{A=Y
goto e
}
if uint32(aH)<uint32(bW){A=Y
goto e
}
aJ= *_i32(a,uint32(aI))
aK=aI+4
*_i32(a,uint32(z)+4)=aK
bX=bV-aK
if uint32(aH)<uint32(bX){A=Y
goto e
}
bY=8
aL=int32(uint32((aJ^base.I32_rotr(aJ,int32(16)))&-16711936)>>(uint(bY)%32))^base.I32_rotr(aJ,bY)
if uint32(bX)<uint32(aL){A=Y
goto e
}
*_i32(a,uint32(b+52))=aK
dv= *_i32(a,uint32(z)+4)
*_i32(a,uint32(z)+4)=dv+aL
aM=0
if bU==aM{A=aM
goto e
}
*_i32(a,uint32(bU))=aL
A=aM
e:if A==0{goto P
}
Q:dx=Fn25714(m,l0,-14,8845270)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
r=dx
goto c
K:dr= *_i32(a,uint32(b)+8)
if dr!=0{goto O
}
goto L
R:B=b+84
bZ=b+12
Z= -1
if B==0{C=Z
goto f
}
aN= *_i32(a,uint32(B)+8)
dz= *_i32(a,uint32(B))
b0=aN+dz
aO= *_i32(a,uint32(B)+4)
b1=b0-aO
if uint32(b1)<4{C=Z
goto f
}
if uint32(aN)<uint32(b1){C=Z
goto f
}
aP= *_i32(a,uint32(aO))
aQ=aO+4
*_i32(a,uint32(B)+4)=aQ
b2=b0-aQ
if uint32(aN)<uint32(b2){C=Z
goto f
}
b3=8
aR=int32(uint32((aP^base.I32_rotr(aP,int32(16)))&-16711936)>>(uint(b3)%32))^base.I32_rotr(aP,b3)
if uint32(b2)<uint32(aR){C=Z
goto f
}
*_i32(a,uint32(b+48))=aQ
dA= *_i32(a,uint32(B)+4)
*_i32(a,uint32(B)+4)=dA+aR
aS=0
if bZ==aS{C=aS
goto f
}
*_i32(a,uint32(bZ))=aR
C=aS
f:if C!=0{goto S
}
b4= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+64)=b4
*_i32(a,uint32(b)+60)=b4
dD= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+68)=dD
if l1!=0{goto T
}
U:dF= *_i32(a,uint32(b)+56)
dG=Fn37990(m,dF,8926596)
a=m.M
if dG==0{goto p
}
r= -48
goto c
P:dw= *_i32(a,uint32(b)+8)
if dw!=0{goto R
}
goto Q
S:dB=Fn25714(m,l0,-14,8845163)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
r=dB
goto c
p:b5= *_i32(a,uint32(b)+52)
dH=Fn37990(m,b5,8926596)
a=m.M
if dH!=0{goto V
}
dL= *_i32(a,uint32(b)+56)
dM=Fn37990(m,dL,8926596)
a=m.M
if dM==0{goto q
}
dN=Fn25714(m,l0,-14,8526345)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
r=dN
goto c
T:dE=int32(*_u8(a,uint32(l1)))
if dE!=0{goto p
}
goto U
q:ah=b+84
b6= -1
b7= *_i32(a,uint32(ah)+8)
dP= *_i32(a,uint32(ah))
aT= *_i32(a,uint32(ah)+4)
b8=b7+dP-aT
if uint32(b8)<4{aV=b6
goto r
}
if uint32(b7)<uint32(b8){aV=b6
goto r
}
aU= *_i32(a,uint32(aT))
*_i32(a,uint32(ah)+4)=aT+4
b9=8
*_i32(a,uint32(b+36))=int32(uint32((aU^base.I32_rotr(aU,int32(16)))&-16711936)>>(uint(b9)%32))^base.I32_rotr(aU,b9)
aV=0
r:if aV==0{goto W
}
X:dR=Fn25714(m,l0,-14,9028668)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
r=dR
goto c
V:dI=Fn37990(m,b5,8474157)
a=m.M
if dI==0{goto q
}
dJ=Fn25714(m,l0,-14,8667254)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
r=dJ
goto c
Y:D=b+84
ca=b+8
aa= -1
if D==0{E=aa
goto g
}
aW= *_i32(a,uint32(D)+8)
dT= *_i32(a,uint32(D))
cb=aW+dT
aX= *_i32(a,uint32(D)+4)
cc=cb-aX
if uint32(cc)<4{E=aa
goto g
}
if uint32(aW)<uint32(cc){E=aa
goto g
}
aY= *_i32(a,uint32(aX))
aZ=aX+4
*_i32(a,uint32(D)+4)=aZ
cd=cb-aZ
if uint32(aW)<uint32(cd){E=aa
goto g
}
ce=8
a0=int32(uint32((aY^base.I32_rotr(aY,int32(16)))&-16711936)>>(uint(ce)%32))^base.I32_rotr(aY,ce)
if uint32(cd)<uint32(a0){E=aa
goto g
}
*_i32(a,uint32(b+44))=aZ
dU= *_i32(a,uint32(D)+4)
*_i32(a,uint32(D)+4)=dU+a0
a1=0
if ca==a1{E=a1
goto g
}
*_i32(a,uint32(ca))=a0
E=a1
g:if E==0{goto Z
}
aa:dW=Fn25714(m,l0,-14,8417093)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
r=dW
goto c
W:dQ= *_i32(a,uint32(b)+36)
if dQ==1{goto Y
}
goto X
ab:F=b+84
cf=b+8
ab= -1
if F==0{G=ab
goto h
}
a2= *_i32(a,uint32(F)+8)
dY= *_i32(a,uint32(F))
cg=a2+dY
a3= *_i32(a,uint32(F)+4)
ch=cg-a3
if uint32(ch)<4{G=ab
goto h
}
if uint32(a2)<uint32(ch){G=ab
goto h
}
a4= *_i32(a,uint32(a3))
a5=a3+4
*_i32(a,uint32(F)+4)=a5
ci=cg-a5
if uint32(a2)<uint32(ci){G=ab
goto h
}
cj=8
a6=int32(uint32((a4^base.I32_rotr(a4,int32(16)))&-16711936)>>(uint(cj)%32))^base.I32_rotr(a4,cj)
if uint32(ci)<uint32(a6){G=ab
goto h
}
*_i32(a,uint32(b+44))=a5
dZ= *_i32(a,uint32(F)+4)
*_i32(a,uint32(F)+4)=dZ+a6
a7=0
if cf==a7{G=a7
goto h
}
*_i32(a,uint32(cf))=a6
G=a7
h:if G==0{goto ac
}
ad:d0=Fn25714(m,l0,-14,9002632)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
r=d0
goto c
Z:dV= *_i32(a,uint32(b)+8)
if dV!=0{goto ab
}
goto aa
ae:cl= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+76)=cl
*_i32(a,uint32(b)+80)=ck
*_i32(a,uint32(b)+72)=cl
cm= *_i32(a,uint32(b)+56)
if cm==0{goto s
}
d2=Fn37990(m,cm,8926596)
a=m.M
if d2==0{goto s
}
cn= *(*int32)(unsafe.Add(a,_consts[68]))
if cn!=0{goto af
}
ag:d5=Fn25714(m,l0,-14,9003421)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
r=d5
goto c
ac:ck= *_i32(a,uint32(b)+8)
if ck!=0{goto ae
}
goto ad
b:if i!=0{goto ah
}
ai:if j!=0{goto aj
}
ak:if h==0{r=l
goto c
}
if o!=0{goto al
}
am:gc= *_i32(a,uint32(l0)+12)
m.T0[gc].(func(*base.Module,int32,int32))(m,h,l0)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
r=l
goto c
t:aw=b+72
c5= -1
c6= *_i32(a,uint32(aw)+8)
fO= *_i32(a,uint32(aw))
bz= *_i32(a,uint32(aw)+4)
c7=c6+fO-bz
if uint32(c7)<4{bB=c5
goto u
}
if uint32(c6)<uint32(c7){bB=c5
goto u
}
bA= *_i32(a,uint32(bz))
*_i32(a,uint32(aw)+4)=bz+4
c8=8
*_i32(a,uint32(b+32))=int32(uint32((bA^base.I32_rotr(bA,int32(16)))&-16711936)>>(uint(c8)%32))^base.I32_rotr(bA,c8)
bB=0
u:if bB!=0{goto v
}
ax=b+72
c9= -1
da= *_i32(a,uint32(ax)+8)
fP= *_i32(a,uint32(ax))
bC= *_i32(a,uint32(ax)+4)
db=da+fP-bC
if uint32(db)<4{bE=c9
goto w
}
if uint32(da)<uint32(db){bE=c9
goto w
}
bD= *_i32(a,uint32(bC))
*_i32(a,uint32(ax)+4)=bC+4
dc=8
*_i32(a,uint32(b+28))=int32(uint32((bD^base.I32_rotr(bD,int32(16)))&-16711936)>>(uint(dc)%32))^base.I32_rotr(bD,dc)
bE=0
w:if bE!=0{goto v
}
fQ= *_i32(a,uint32(b)+32)
fR= *_i32(a,uint32(b)+28)
if fQ==fR{goto an
}
v:fS=Fn25714(m,l0,-14,9543389)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
h=P
i=Q
l= -48
j=R
n=S
o=T
p=U
goto b
s:c4=0
P=c4
Q=c4
R=f
S=f
T=f
U=f
goto t
ao:ac=0
*_i32(a,uint32(b)+32)=ac
*_i32(a,uint32(b)+28)=ac
*_i32(a,uint32(b))=ac
q= *_i32(a,uint32(d)+12)
k= *_i32(a,uint32(d)+16)
g=q+k
e=Fn25725(m,l0,g)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
if e==0{goto ap
}
ea= *_i32(a,uint32(b)+52)
eb=Fn37990(m,ea,8474157)
a=m.M
if l1==0{goto x
}
if eb!=0{goto x
}
H=b+60
cv=b+4
ad= -1
if H==0{I=ad
goto i
}
bh= *_i32(a,uint32(H)+8)
ec= *_i32(a,uint32(H))
cw=bh+ec
bi= *_i32(a,uint32(H)+4)
cx=cw-bi
if uint32(cx)<4{I=ad
goto i
}
if uint32(bh)<uint32(cx){I=ad
goto i
}
bj= *_i32(a,uint32(bi))
bk=bi+4
*_i32(a,uint32(H)+4)=bk
cy=cw-bk
if uint32(bh)<uint32(cy){I=ad
goto i
}
cz=8
bl=int32(uint32((bj^base.I32_rotr(bj,int32(16)))&-16711936)>>(uint(cz)%32))^base.I32_rotr(bj,cz)
if uint32(cy)<uint32(bl){I=ad
goto i
}
*_i32(a,uint32(b+40))=bk
ed= *_i32(a,uint32(H)+4)
*_i32(a,uint32(H)+4)=ed+bl
bm=0
if cv==bm{I=bm
goto i
}
*_i32(a,uint32(cv))=bl
I=bm
i:if I==0{goto aq
}
ar:ef=Fn25714(m,l0,-14,8580566)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
eh= *_i32(a,uint32(l0)+12)
m.T0[eh].(func(*base.Module,int32,int32))(m,e,l0)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
by=ef
y:h=0
i=e
l=by
j=ac
n=k
o=q
p=g
goto b
af:d3= *_i32(a,uint32(b)+56)
a8=27921924
a9=cn
ba=f
as:bb= *_i32(a,uint32(a9))
d4=int32(*_u8(a,uint32(bb)))
if d4!=0{goto at
}
d=ba
au:cu= *_i32(a,uint32(a8))
if cu!=0{a8=a8+4
a9=cu
ba=d
goto as
}
if d!=0{goto ao
}
goto ag
at:co=Fn37997(m,bb)
a=m.M
bc=0
if co==bc{bg=bc
goto z
}
bd=d3
be=bb
cp=co
av:cq=int32(*_u8(a,uint32(bd)))
cr=int32(*_u8(a,uint32(be)))
if cq==cr{goto aw
}
bg=cq-cr
z:if bg!=0{goto ax
}
ct=a9
ay:d=ct
goto au
aw:bf=1
cs=cp-bf
if cs!=0{bd=bd+bf
be=be+bf
cp=cs
goto av
}
bg=bc
goto z
ax:ct=ba
goto ay
ap:d8=Fn25714(m,l0,-14,8416308)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
h=0
i=e
l=d8
j=ac
n=k
o=q
p=g
goto b
az:au= *_i32(a,uint32(d)+8)
s=Fn25725(m,l0,k)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
if s==0{goto aA
}
t=Fn25725(m,l0,q)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
if t==0{goto aB
}
if k!=0{goto aC
}
aD:if q!=0{goto aE
}
aF:av= -12
e6= *_i32(a,uint32(d)+28)
e7=m.T0[e6].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,d,t,b+32,s,b+28,0,b)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
if e7!=0{h=t
i=e
l=av
j=s
n=k
o=q
p=g
goto b
}
bv= *_i32(a,uint32(b)+80)
e9=base.I32_rem_u_s(bv,au)
if e9!=0{goto aG
}
fd=int32(*_u8(a,uint32(d)+24))
if fd&4==0{goto aH
}
cY=0
ff= *_i32(a,uint32(b)+72)
fg= *_i32(a,uint32(d)+36)
fh=m.T0[fg].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,cY,ff,bv,b,cY)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
if fh==0{goto m
}
fj= *_i32(a,uint32(d)+40)
fk=m.T0[fj].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
h=t
i=e
l=av
j=s
n=k
o=q
p=g
goto b
x:eW=Fn25714(m,l0,-48,8906093)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
eY= *_i32(a,uint32(l0)+12)
m.T0[eY].(func(*base.Module,int32,int32))(m,e,l0)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
by=eW
goto y
aI:cE=Fn37997(m,l1)
a=m.M
ej= *_i32(a,uint32(b)+40)
N= *_i32(a,uint32(b)+4)
bq= *_i32(a,uint32(b)+24)
ek=m.G0
c=ek-208
m.G0=c
v= -1
if bq==0{K=v
goto j
}
if 1048576<uint32(N){K=v
goto j
}
if cE==0{K=v
goto j
}
if N==0{K=v
goto j
}
if uint32(g-1025)<4294966272{K=v
goto j
}
cF=1
br=N+4
dg=base.I64_extend_i32_u(cF)*base.I64_extend_i32_u(br)
cG=base.I32_wrap_i64(dg)
if uint32(cF|br)<65536{aj=cG
goto aJ
}
if base.I32_wrap_i64(int64(uint64(dg)>>32))!=0{goto aK
}
cH=cG
aL:aj=cH
aJ:w=Fn38022(m,aj)
a=m.M
if w==0{goto n
}
el=int32(*_u8(a,uint32(w-4)))
if el&3==0{goto n
}
if aj==0{goto n
}
base.MemoryFill(m,w,int32(0),aj)
n:if w==0{K=v
goto j
}
if N!=0{goto aM
}
aN:bs=int32(uint32(g+31)>>5)
cI=65535
em=base.I32_div_u_s((bs+g-1)&cI,bs&cI)
en=Fn25628(m,c+12)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if en==0{at=v
goto o
}
ep=Fn25624(m,c+12,l1,cE)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
if ep==0{at=v
goto o
}
er=Fn25625(m,c+12,c+144)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
if er==0{at=v
goto o
}
ak=em
al=g
ae=1
bt=f
aO:cJ=8
*_i32(a,uint32(N+w))=int32(uint32((ae^base.I32_rotr(ae,int32(16)))&-16711936)>>(uint(cJ)%32))^base.I32_rotr(ae,cJ)
O= -1
et=Fn25628(m,c+12)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if et==0{J=O
goto k
}
ev=Fn25624(m,c+12,w,br)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
if ev==0{J=O
goto k
}
ex=Fn25625(m,c+12,c+80)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
if ex==0{J=O
goto k
}
Fn25736(m,c+144,c+80,c+16)
a=m.M
gh= *_i64(a,uint32(c)+40)
*_i64(a,uint32(c)+72)=gh
gi= *_i64(a,uint32(c)+32)
*_i64(a,uint32(c)+64)=gi
gj= *_i64(a,uint32(c)+24)
*_i64(a,uint32(c)+56)=gj
gk= *_i64(a,uint32(c)+16)
*_i64(a,uint32(c)+48)=gk
if bq!=1{goto aP
}
aQ:if uint32(ak)<uint32(al){goto aR
}
ap=al
aS:aq=0
if ak==aq{bu=aq
goto A
}
ar=bt
as=aq
aT:if uint32(g)<=uint32(ar){bu=as
goto A
}
eR=int32(*_u8(a,uint32(c+48+as)))
*_u8(a,uint32(e+ar))=uint8(eR)
cV=as+1
if ap!=cV{ar=ar+bs
as=cV
goto aT
}
bu=ap
A:cW=1
cX=al-bu
if cX!=0{ak=ap
al=cX
ae=ae+cW
bt=bt+cW
goto aO
}
J=aq
k:base.MemoryFill(m,c+48,int32(0),int32(32))
at=J
o:Fn38023(m,w)
a=m.M
K=at
j:m.G0=c+208
if 0<=K{goto az
}
eS=Fn25714(m,l0,-12,8526345)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
eU= *_i32(a,uint32(l0)+12)
m.T0[eU].(func(*base.Module,int32,int32))(m,e,l0)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
by=eS
goto y
aq:ai=b+60
cA= -1
cB= *_i32(a,uint32(ai)+8)
ee= *_i32(a,uint32(ai))
bn= *_i32(a,uint32(ai)+4)
cC=cB+ee-bn
if uint32(cC)<4{bp=cA
goto B
}
if uint32(cB)<uint32(cC){bp=cA
goto B
}
bo= *_i32(a,uint32(bn))
*_i32(a,uint32(ai)+4)=bn+4
cD=8
*_i32(a,uint32(b+24))=int32(uint32((bo^base.I32_rotr(bo,int32(16)))&-16711936)>>(uint(cD)%32))^base.I32_rotr(bo,cD)
bp=0
B:if bp==0{goto aI
}
goto ar
aK:cH= -1
goto aL
aM:base.MemoryCopy(m,w,ej,N)
goto aN
aP:cK=1
aU:ez=Fn25628(m,c+12)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
if ez==0{J=O
goto k
}
eB=Fn25624(m,c+12,c+16,32)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
if eB==0{J=O
goto k
}
eD=Fn25625(m,c+12,c+80)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
if eD==0{J=O
goto k
}
Fn25736(m,c+144,c+80,c+16)
a=m.M
am= -32
aV:an=c+48+am
cL=32
cM=an+cL
eF=int32(*_u8(a,uint32(cM)))
ao=c+16+am
eG=int32(*_u8(a,uint32(ao+cL)))
eH=eF^eG
*_u8(a,uint32(cM))=uint8(eH)
cN=33
cO=an+cN
eI=int32(*_u8(a,uint32(cO)))
eJ=int32(*_u8(a,uint32(ao+cN)))
eK=eI^eJ
*_u8(a,uint32(cO))=uint8(eK)
cP=34
cQ=an+cP
eL=int32(*_u8(a,uint32(cQ)))
eM=int32(*_u8(a,uint32(ao+cP)))
eN=eL^eM
*_u8(a,uint32(cQ))=uint8(eN)
cR=35
cS=an+cR
eO=int32(*_u8(a,uint32(cS)))
eP=int32(*_u8(a,uint32(ao+cR)))
eQ=eO^eP
*_u8(a,uint32(cS))=uint8(eQ)
cT=am+4
if cT!=0{am=cT
goto aV
}
cU=cK+1
if cU!=bq{cK=cU
goto aU
}
goto aQ
aR:ap=ak
goto aS
aA:e1=Fn25714(m,l0,-14,8471896)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
h=0
i=e
l=e1
j=0
n=k
o=q
p=g
goto b
aB:e4=Fn25714(m,l0,-14,8471921)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
h=0
i=e
l=e4
j=s
n=k
o=q
p=g
goto b
aC:base.MemoryCopy(m,s,e,k)
goto aD
aE:base.MemoryCopy(m,t,e+k,q)
goto aF
aG:fa= *_i32(a,uint32(d)+40)
fb=m.T0[fa].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
h=t
i=e
l=av
j=s
n=k
o=q
p=g
goto b
m:fL= *_i32(a,uint32(d)+40)
fM=m.T0[fL].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
P=t
Q=e
R=s
S=k
T=q
U=g
goto t
aW:bw=0
aX:cZ=0
fm= *_i32(a,uint32(d)+36)
fn=m.T0[fm].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,cZ,bw+fe,au,b,cZ)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
if fn==0{goto aY
}
fp= *_i32(a,uint32(d)+40)
fq=m.T0[fp].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
h=t
i=e
l=av
j=s
n=k
o=q
p=g
goto b
aH:fe= *_i32(a,uint32(b)+72)
goto aW
aZ:c1= *_i32(a,uint32(d))
fs=Fn37990(m,c1,8774211)
a=m.M
if fs!=0{goto a0
}
a1:bx=b+84
c2= *_i32(a,uint32(bx)+8)
fu= *_i32(a,uint32(bx))
fv= *_i32(a,uint32(bx)+4)
c3=c2+fu-fv
if base.B2i32(16<=uint32(c3))&base.B2i32(uint32(c3)<=uint32(c2))==0{goto a2
}
fB= *_i32(a,uint32(b)+88)
fC= *_i32(a,uint32(d)+36)
fD=m.T0[fC].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,0,fB,16,b,2)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
if fD!=0{goto a3
}
fK= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=fK+16
goto m
aY:c0=bw+au
if uint32(c0)<=uint32(bv-au){bw=c0
goto aX
}
goto aZ
a0:ft=Fn37990(m,c1,8774188)
a=m.M
if ft!=0{goto m
}
goto a1
a2:fw=Fn25714(m,l0,-14,8845616)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
fy= *_i32(a,uint32(d)+40)
fz=m.T0[fy].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
h=t
i=e
l=fw
j=s
n=k
o=q
p=g
goto b
a3:fF=Fn25714(m,l0,-12,9018757)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
fH= *_i32(a,uint32(d)+40)
fI=m.T0[fH].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
h=t
i=e
l=fF
j=s
n=k
o=q
p=g
goto b
an:bF=0
if l4==bF{h=P
i=Q
l=bF
j=R
n=S
o=T
p=U
goto b
}
fU= *_i32(a,uint32(l0)+4)
u=m.T0[fU].(func(*base.Module,int32,int32)int32)(m,12,l0)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
if u!=0{goto a4
}
a5:if u==0{goto a6
}
fY= *_i32(a,uint32(b)+80)
bG=Fn25725(m,l0,fY)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
*_i32(a,uint32(u))=bG
if bG==0{goto a7
}
dd= *_i32(a,uint32(b)+80)
if dd!=0{goto a8
}
a9: *_i32(a,uint32(l4))=u
f4= *_i32(a,uint32(b)+80)
*_i32(a,uint32(u)+8)=f4
f5= *_i32(a,uint32(u))
f6= *_i32(a,uint32(b)+76)
f7= *_i32(a,uint32(b)+72)
*_i32(a,uint32(u)+4)=f5+(f6-f7)
h=P
i=Q
l=bF
j=R
n=S
o=T
p=U
goto b
a4: *_i32(a,uint32(u)+8)=0
*_i64(a,uint32(u))=0
goto a5
a6:fW=Fn25714(m,l0,-6,8517503)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
h=P
i=Q
l=fW
j=R
n=S
o=T
p=U
goto b
a7:f0=Fn25714(m,l0,-6,8517503)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
Fn25726(m,l0,u)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
h=P
i=Q
l=f0
j=R
n=S
o=T
p=U
goto b
a8:f3= *_i32(a,uint32(b)+72)
base.MemoryCopy(m,bG,f3,dd)
goto a9
ah:if p!=0{goto ba
}
bb:f8= *_i32(a,uint32(l0)+12)
m.T0[f8].(func(*base.Module,int32,int32))(m,i,l0)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
goto ai
ba:base.MemoryFill(m,i,int32(0),p)
goto bb
aj:if n!=0{goto bc
}
bd:ga= *_i32(a,uint32(l0)+12)
m.T0[ga].(func(*base.Module,int32,int32))(m,j,l0)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
goto ak
bc:base.MemoryFill(m,j,int32(0),n)
goto bd
al:base.MemoryFill(m,h,int32(0),o)
goto am
M:df= *_i32(a,uint32(b)+16)
if df!=0{goto be
}
bf:ge= *_i32(a,uint32(b)+20)
gf= *_i32(a,uint32(l0)+12)
m.T0[gf].(func(*base.Module,int32,int32))(m,ge,l0)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
goto N
be:base.MemoryFill(m,de,int32(0),df)
goto bf
}
func Fn29228(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,bj,r,b,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv int32
var bw,bx,by,bz,f,g,bA,s,j,bB,t,bC,u,bD,v,w int32
var x,y,z,A,B,C,D,E,F,G,H,I,J,K,L,bE int32
var N,h,O,i,P,Q,R,S,bF,T,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,k,an,l int32
var ao,ap,n,aq,o,ar,as,at,au,av,aw,p,ax,ay,q,az int32
var aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP int32
var aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5 int32
var a6,a7,a8,a9,ba,bb,bc,bd,be,bG,bH,bI,bJ,bK,bL,bM int32
var bN,bO,bP,bQ,bR,bS,bT int32
var bU,bV,bW,d,bf,c,bX,bY,bg,bZ,b0,bh,b1,b2,b3,bi int64
var b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj int64
var ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz int64
var cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ int64
e=0
bj=m.G0
r= -64
b=bj+r
m.G0=b
bk= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=bk
bl= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l1)+4)=e-bl
bm= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+8)=e-bm
bn= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1)+12)=bn
bo= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+16)=e-bo
bp= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l1)+20)=bp
bq= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+24)=bq
br= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l1)+28)=e-br
bs= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+32)=e-bs
bt= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+36)=bt
bu= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+40)=bu
bv= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l1)+44)=e-bv
bw= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+48)=bw
bx= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l1)+52)=e-bx
by= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+56)=e-by
bz= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l1)+60)=bz
bU= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=bU
bV= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=bV
bW= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+32)=bW
d=int64(1)<<(uint(base.I64_extend_i32_u(l2-1))%64)
f=l2<<8+25277216
g= *_i32(a,uint32(f-2432))
bA= *_i32(a,uint32(l1)+8)
bf=d+base.I64_extend_i32_s(g*bA)
s= *_i32(a,uint32(l1)+12)
j=e-g
c=base.I64_extend_i32_u(l2)
bX=(bf+base.I64_extend_i32_s(s*j))>>(uint(c)%64)
*_u32(a,uint32(b)+12)=uint32(bX)
bY=(bf+base.I64_extend_i32_s(g*s))>>(uint(c)%64)
*_u32(a,uint32(b)+8)=uint32(bY)
bB= *_i32(a,uint32(l1)+24)
bg=d+base.I64_extend_i32_s(g*bB)
t= *_i32(a,uint32(l1)+28)
bZ=(bg+base.I64_extend_i32_s(t*j))>>(uint(c)%64)
*_u32(a,uint32(b)+28)=uint32(bZ)
b0=(bg+base.I64_extend_i32_s(g*t))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(b0)
bC= *_i32(a,uint32(l1)+40)
bh=d+base.I64_extend_i32_s(g*bC)
u= *_i32(a,uint32(l1)+44)
b1=(bh+base.I64_extend_i32_s(u*j))>>(uint(c)%64)
*_u32(a,uint32(b)+44)=uint32(b1)
b2=(bh+base.I64_extend_i32_s(g*u))>>(uint(c)%64)
*_u32(a,uint32(b)+40)=uint32(b2)
b3= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(b)+48)=b3
bD= *_i32(a,uint32(l1)+56)
bi=d+base.I64_extend_i32_s(g*bD)
v= *_i32(a,uint32(l1)+60)
b4=(bi+base.I64_extend_i32_s(v*j))>>(uint(c)%64)
*_u32(a,uint32(b)+60)=uint32(b4)
b5=(bi+base.I64_extend_i32_s(g*v))>>(uint(c)%64)
*_u32(a,uint32(b)+56)=uint32(b5)
w= *_i32(a,uint32(b)+8)
x= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=w+x
y= *_i32(a,uint32(b)+4)
z= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+12)=y-z
*_i32(a,uint32(l1)+8)=x-w
*_i32(a,uint32(l1)+4)=y+z
A= *_i32(a,uint32(b)+24)
B= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+16)=A+B
C= *_i32(a,uint32(b)+20)
D= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+28)=C-D
*_i32(a,uint32(l1)+24)=B-A
*_i32(a,uint32(l1)+20)=C+D
E= *_i32(a,uint32(b)+40)
F= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l1)+32)=E+F
*_i32(a,uint32(l1)+40)=F-E
G= *_i32(a,uint32(b)+36)
H= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l1)+44)=G-H
*_i32(a,uint32(l1)+36)=G+H
I= *_i32(a,uint32(b)+56)
J= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l1)+48)=I+J
K= *_i32(a,uint32(b)+52)
L= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l1)+60)=K-L
*_i32(a,uint32(l1)+56)=J-I
*_i32(a,uint32(l1)+52)=K+L
b6= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=b6
b7= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=b7
b8= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+32)=b8
bE= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(b)+40)=bE
N= *_i32(a,uint32(l1)+20)
h= *_i32(a,uint32(f-2496))
O=e-h
i= *_i32(a,uint32(f-2368))
P= *_i32(a,uint32(l1)+16)
b9=(base.I64_extend_i32_s(N*O)+(d+base.I64_extend_i32_s(i*P)))>>(uint(c)%64)
*_u32(a,uint32(b)+20)=uint32(b9)
ca=(base.I64_extend_i32_s(i*N)+(d+base.I64_extend_i32_s(h*P)))>>(uint(c)%64)
*_u32(a,uint32(b)+16)=uint32(ca)
Q= *_i32(a,uint32(l1)+28)
R= *_i32(a,uint32(l1)+24)
cb=(base.I64_extend_i32_s(i*Q)+(d+base.I64_extend_i32_s(h*R)))>>(uint(c)%64)
*_u32(a,uint32(b)+28)=uint32(cb)
S=e-i
cc=(base.I64_extend_i32_s(h*Q)+(d+base.I64_extend_i32_s(R*S)))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(cc)
bF= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(b)+44)=bF
T= *_i32(a,uint32(l1)+52)
U= *_i32(a,uint32(l1)+48)
cd=(base.I64_extend_i32_s(T*O)+(d+base.I64_extend_i32_s(i*U)))>>(uint(c)%64)
*_u32(a,uint32(b)+52)=uint32(cd)
ce=(base.I64_extend_i32_s(i*T)+(d+base.I64_extend_i32_s(h*U)))>>(uint(c)%64)
*_u32(a,uint32(b)+48)=uint32(ce)
V= *_i32(a,uint32(l1)+60)
W= *_i32(a,uint32(l1)+56)
cf=(base.I64_extend_i32_s(i*V)+(d+base.I64_extend_i32_s(h*W)))>>(uint(c)%64)
*_u32(a,uint32(b)+60)=uint32(cf)
cg=(base.I64_extend_i32_s(h*V)+(d+base.I64_extend_i32_s(W*S)))>>(uint(c)%64)
*_u32(a,uint32(b)+56)=uint32(cg)
X= *_i32(a,uint32(b)+16)
Y= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=X+Y
Z= *_i32(a,uint32(b)+20)
aa= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1)+4)=Z+aa
ab= *_i32(a,uint32(b)+24)
ac= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=ab+ac
ad= *_i32(a,uint32(b)+12)
ae= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+28)=ad-ae
*_i32(a,uint32(l1)+24)=ac-ab
*_i32(a,uint32(l1)+20)=aa-Z
*_i32(a,uint32(l1)+16)=Y-X
*_i32(a,uint32(l1)+12)=ad+ae
af= *_i32(a,uint32(b)+48)
ag= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l1)+32)=af+ag
*_i32(a,uint32(l1)+48)=ag-af
ah= *_i32(a,uint32(b)+52)
ai= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l1)+36)=ah+ai
aj= *_i32(a,uint32(b)+56)
ak= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l1)+40)=aj+ak
al= *_i32(a,uint32(b)+44)
am= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l1)+60)=al-am
*_i32(a,uint32(l1)+56)=ak-aj
*_i32(a,uint32(l1)+52)=ai-ah
*_i32(a,uint32(l1)+44)=al+am
ch= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=ch
ci= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=ci
cj= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=cj
ck= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+24)=ck
k= *_i32(a,uint32(f-2528))
an= *_i32(a,uint32(l1)+36)
l= *_i32(a,uint32(f-2336))
ao= *_i32(a,uint32(l1)+32)
cl=(base.I64_extend_i32_s(e-k*an)+(d+base.I64_extend_i32_s(l*ao)))>>(uint(c)%64)
*_u32(a,uint32(b)+36)=uint32(cl)
cm=(base.I64_extend_i32_s(l*an)+(d+base.I64_extend_i32_s(k*ao)))>>(uint(c)%64)
*_u32(a,uint32(b)+32)=uint32(cm)
ap= *_i32(a,uint32(l1)+44)
n= *_i32(a,uint32(f-2464))
aq= *_i32(a,uint32(l1)+40)
o= *_i32(a,uint32(f-2400))
cn=(base.I64_extend_i32_s(ap*n)+(d+base.I64_extend_i32_s(aq*o)))>>(uint(c)%64)
*_u32(a,uint32(b)+40)=uint32(cn)
co=(base.I64_extend_i32_s(e-o*ap)+(d+base.I64_extend_i32_s(n*aq)))>>(uint(c)%64)
*_u32(a,uint32(b)+44)=uint32(co)
ar= *_i32(a,uint32(l1)+52)
as= *_i32(a,uint32(l1)+48)
cp=(base.I64_extend_i32_s(l*ar)+(d+base.I64_extend_i32_s(k*as)))>>(uint(c)%64)
*_u32(a,uint32(b)+52)=uint32(cp)
cq=(base.I64_extend_i32_s(k*ar)+(d+base.I64_extend_i32_s(e-l*as)))>>(uint(c)%64)
*_u32(a,uint32(b)+48)=uint32(cq)
at= *_i32(a,uint32(l1)+60)
au= *_i32(a,uint32(l1)+56)
cr=(base.I64_extend_i32_s(n*at)+(d+base.I64_extend_i32_s(o*au)))>>(uint(c)%64)
*_u32(a,uint32(b)+60)=uint32(cr)
cs=(base.I64_extend_i32_s(at*o)+(d+base.I64_extend_i32_s(e-au*n)))>>(uint(c)%64)
*_u32(a,uint32(b)+56)=uint32(cs)
av= *_i32(a,uint32(b)+32)
aw= *_i32(a,uint32(b))
p=av+aw
*_i32(a,uint32(l1))=p
ax= *_i32(a,uint32(b)+36)
ay= *_i32(a,uint32(b)+4)
q=ax+ay
*_i32(a,uint32(l1)+4)=q
az= *_i32(a,uint32(b)+40)
aA= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=az+aA
aB= *_i32(a,uint32(b)+44)
aC= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+12)=aB+aC
aD= *_i32(a,uint32(b)+48)
aE= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+16)=aD+aE
aF= *_i32(a,uint32(b)+52)
aG= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1)+20)=aF+aG
*_i32(a,uint32(l1)+52)=aG-aF
*_i32(a,uint32(l1)+48)=aE-aD
*_i32(a,uint32(l1)+44)=aC-aB
*_i32(a,uint32(l1)+40)=aA-az
*_i32(a,uint32(l1)+36)=ay-ax
*_i32(a,uint32(l1)+32)=aw-av
aH= *_i32(a,uint32(b)+56)
aI= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+24)=aH+aI
aJ= *_i32(a,uint32(b)+28)
aK= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l1)+60)=aJ-aK
*_i32(a,uint32(l1)+56)=aI-aH
*_i32(a,uint32(l1)+28)=aJ+aK
aL= *_i32(a,uint32(f-2552))
aM= *_i32(a,uint32(f-2312))
ct=(base.I64_extend_i32_s(e-aL*q)+(d+base.I64_extend_i32_s(aM*p)))>>(uint(c)%64)
*_u32(a,uint32(b)+4)=uint32(ct)
cu=(base.I64_extend_i32_s(aM*q)+(d+base.I64_extend_i32_s(p*aL)))>>(uint(c)%64)
*_u32(a,uint32(b))=uint32(cu)
aN= *_i32(a,uint32(f-2520))
aO= *_i32(a,uint32(l1)+12)
aP= *_i32(a,uint32(f-2344))
aQ= *_i32(a,uint32(l1)+8)
cv=(base.I64_extend_i32_s(e-aN*aO)+(d+base.I64_extend_i32_s(aP*aQ)))>>(uint(c)%64)
*_u32(a,uint32(b)+12)=uint32(cv)
cw=(base.I64_extend_i32_s(aP*aO)+(d+base.I64_extend_i32_s(aQ*aN)))>>(uint(c)%64)
*_u32(a,uint32(b)+8)=uint32(cw)
aR= *_i32(a,uint32(f-2488))
aS= *_i32(a,uint32(l1)+20)
aT= *_i32(a,uint32(f-2376))
aU= *_i32(a,uint32(l1)+16)
cx=(base.I64_extend_i32_s(e-aR*aS)+(d+base.I64_extend_i32_s(aT*aU)))>>(uint(c)%64)
*_u32(a,uint32(b)+20)=uint32(cx)
cy=(base.I64_extend_i32_s(aT*aS)+(d+base.I64_extend_i32_s(aU*aR)))>>(uint(c)%64)
*_u32(a,uint32(b)+16)=uint32(cy)
aV= *_i32(a,uint32(f-2456))
aW= *_i32(a,uint32(l1)+28)
aX= *_i32(a,uint32(f-2408))
aY= *_i32(a,uint32(l1)+24)
cz=(base.I64_extend_i32_s(e-aV*aW)+(d+base.I64_extend_i32_s(aX*aY)))>>(uint(c)%64)
*_u32(a,uint32(b)+28)=uint32(cz)
cA=(base.I64_extend_i32_s(aX*aW)+(d+base.I64_extend_i32_s(aY*aV)))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(cA)
aZ= *_i32(a,uint32(f-2424))
a0= *_i32(a,uint32(l1)+36)
a1= *_i32(a,uint32(f-2440))
a2= *_i32(a,uint32(l1)+32)
cB=(base.I64_extend_i32_s(e-aZ*a0)+(d+base.I64_extend_i32_s(a1*a2)))>>(uint(c)%64)
*_u32(a,uint32(b)+36)=uint32(cB)
cC=(base.I64_extend_i32_s(a1*a0)+(d+base.I64_extend_i32_s(a2*aZ)))>>(uint(c)%64)
*_u32(a,uint32(b)+32)=uint32(cC)
a3= *_i32(a,uint32(l1)+44)
a4= *_i32(a,uint32(f-2472))
a5= *_i32(a,uint32(l1)+40)
a6= *_i32(a,uint32(f-2392))
cD=(base.I64_extend_i32_s(a3*a4)+(d+base.I64_extend_i32_s(a5*a6)))>>(uint(c)%64)
*_u32(a,uint32(b)+40)=uint32(cD)
cE=(base.I64_extend_i32_s(e-a6*a3)+(d+base.I64_extend_i32_s(a5*a4)))>>(uint(c)%64)
*_u32(a,uint32(b)+44)=uint32(cE)
a7= *_i32(a,uint32(l1)+52)
a8= *_i32(a,uint32(f-2504))
a9= *_i32(a,uint32(l1)+48)
ba= *_i32(a,uint32(f-2360))
cF=(base.I64_extend_i32_s(a7*a8)+(d+base.I64_extend_i32_s(a9*ba)))>>(uint(c)%64)
*_u32(a,uint32(b)+48)=uint32(cF)
cG=(base.I64_extend_i32_s(e-ba*a7)+(d+base.I64_extend_i32_s(a9*a8)))>>(uint(c)%64)
*_u32(a,uint32(b)+52)=uint32(cG)
bb= *_i32(a,uint32(l1)+56)
bc= *_i32(a,uint32(f-2328))
bd= *_i32(a,uint32(l1)+60)
be= *_i32(a,uint32(f-2536))
cH=(d+base.I64_extend_i32_s(bb*bc)+base.I64_extend_i32_s(bd*be))>>(uint(c)%64)
*_u32(a,uint32(b)+56)=uint32(cH)
cI=(base.I64_extend_i32_s(e-bc*bd)+(d+base.I64_extend_i32_s(bb*be)))>>(uint(c)%64)
*_u32(a,uint32(b)+60)=uint32(cI)
bG= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1))=bG
bH= *_i32(a,uint32(b)+56)
*_i32(a,uint32(l1)+4)=bH
bI= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+8)=bI
bJ= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l1)+12)=bJ
bK= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1)+16)=bK
bL= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l1)+20)=bL
bM= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+24)=bM
cJ= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l1)+28)=cJ
bN= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+36)=bN
bO= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l1)+40)=bO
bP= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+44)=bP
bQ= *_i32(a,uint32(b)+52)
*_i32(a,uint32(l1)+48)=bQ
bR= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+52)=bR
bS= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l1)+56)=bS
bT= *_i32(a,uint32(b))
*_i32(a,uint32(l1)+60)=bT
m.G0=b-r
return
}
func Fn29735(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int64,l14 int64,l15 int32,l16 int32,l17 int32){a:=m.M
var c,cg,gb,gc,gd,b,ge,ch,ci,gf,t,cj,ck,gg,gh,gi int32
var gj,cl,cm,cn,au,av,gk,co,cp,aw,ax,gl,gm,cq,gn,gp int32
var u,cr,k,cs,ct,v,w,x,y,cu,cv,gq,ay,cw,R,az int32
var aA,aB,aC,aD,aE,aF,cx,cy,z,cz,cA,cB,aG,aH,cC,aI int32
var aJ,aK,aL,cD,cE,cF,cG,cH,gr,cI,S,cJ,cK,gs,cL,gt int32
var A,cM,l,h,cN,gu,gv,aM,cO,cP,gw,gx,gy,cQ,gz,gA int32
var cR,i,e,f,o,gB,cS,gC,gD,gE,gF,cT,gG,cU,cV,cW int32
var gH,cX,cY,gI,cZ,c0,c1,gJ,gK,c2,aN,c3,c4,c5,c6,gL int32
var gM,c7,c8,gN,c9,gO,gP,da,db,dc,gQ,gR,dd,de,gS,df int32
var aO,gT,gU,dg,dh,di,aP,gV,gW,dj,dk,gX,dl,gY,gZ,g0 int32
var g1,dm,dn,do,g2,g3,g4,g5,dp,dq,g6,dr,aQ,g7,g8,ds int32
var dt,du,aR,g9,ha,dv,dw,hb,dx,aS,dy,hc,dz,dA,dB,aT int32
var dC,hd,dD,dE,dF,dG,dH,dI,dJ,dK,he,dL,dM,dN,aU,dO int32
var dP,dQ,aV,hf,hg,dR,dS,dT,aW,dU,aX,hh,hi,dV,dW,hj int32
var hk,aY,dX,dY,hl,dZ,d0,d1,d2,aZ,d3,hm,d4,d5,d6,d7 int32
var d8,d9,ea,eb,ec,hn,p,ho,a0,hp,hq,hr,hs,ht,hu,hv int32
var a1,hw,T,ed,ee,hx,ef,eg,hy,hz,a2,a3,U,hA,a4,eh int32
var hB,ei,ej,hC,B,hD,hE,C,V,hF,a5,W,ek,X,Y,Z int32
var a6,el,a7,em,a8,hG,hH,hI,en,q,hJ,hK,eo,D,E,F int32
var G,aa,H,hL,ep,hM,I,ab,a9,eq,er,ba,J,K,hN,r int32
var ac,ad,es,et,bb,ae,af,bc,bd,ag,be,bf,bg,bh,bi,eu int32
var ev,ew,L,s,ex,hO,bj,hP,bk,ey,ez,eA,bl,n,ah,bm int32
var bn,eB,ai,eC,eD,eE,eF,hQ,hR,aj,bo,eG,eH,ak,bp,eI int32
var bq,br,bs,eJ,bt,bu,bv,eK,eL,eM,eN,hS,hT,al,bw,eO int32
var eP,bx,by,bz,eQ,eR,eS,bA,eT,eU,eV,eW,hU,eX,eY,eZ int32
var hV,e0,e1,hW,e2,e3,e4,e5,e6,bB,hX,e7,bC,hY,e8,e9 int32
var am,fa,an,N,fb,hZ,h0,d,O,fc,fd,h1,h2,h3,h4,h5 int32
var h6,fe,h7,h8,ff,fg,ao,ap,fh,h9,ia,fi,ib,ic,bD,bE int32
var fj,bF,bG,fk,bH,fl,fm,fn,aq,bI,bJ,id,ie,ig,fo,fp int32
var fq,ih,fr,fs,ii,ij,bK,bL,ar,ik int32
var ft,bM,bN,bO,bP,bQ,fu,bR,fv,bS,fw,fx,fy,fz,fA,bT float32
var fB,bU,bV,bW,bX,bY,fC,fD,fE,bZ,b0,fF,fG,fH,fI,fJ float32
var fK,fL,il,im,b1,in,io,ip,as,iq,ir,fM,fN,is float32
var fO,b2,b3,b4,b5,fP,b6,b7 float64
var P,b8,b9,fQ,fR,ca,fS,fT,fU,it,iu,fV,fW,iv,fX,fY int64
var fZ,f0,iw,ix,g,iy,iz,iA,Q,j,f1,cb,cc,f2,f3,cd int64
var ce,iB,iC,cf,f4,f5,f6,iD,iE,f7,f8,iF,iG,iH,f9,iI int64
var ga,at int64
c=l5
cg=0
ft=float32(0)
fO=float64(0)
gb=m.G0
gc=m.G4
if gb-gc<65536{goto w
}
gd=m.G0
b=gd-320
m.G0=b
P=0
*_i64(a,uint32(l12)+8)=P
*_i64(a,uint32(l12))=P
*_i64(a,uint32(l12)+16)=P
*_i64(a,uint32(l12)+24)=P
ge=1
*_u8(a,uint32(l12)+32)=uint8(ge)
if l14<P{goto x
}
ch=l3+l10
ci=l2+l11
gf= *_i32(a,uint32(l1)+uint32(_consts[69]))
t= *_i32(a,uint32(gf))
cj=int32(*_u8(a,uint32(t)))
if c==0{goto y
}
ck=c<<2
gg=int32(*_u8(a,uint32(ck)+uint32(_consts[70])))
gh=int32(*_u8(a,uint32(ci)))
gi=int32(*_u8(a,uint32(ck)+uint32(_consts[71])))
gj=int32(*_u8(a,uint32(ch)))
cl=63
cm=int32(*_u8(a,uint32(cj)+uint32(_consts[72])))
cn=int32(*_u8(a,uint32(cj)+uint32(_consts[73])))
if uint32(cn)<uint32(cm){goto z
}
au=cn
A:if base.I32_popcnt(au)!=1{aw=cl
goto k
}
av=base.I32_ctz(au)-3
if 4<uint32(av){aw=cl
goto k
}
gk=int32(*_u8(a,uint32(c)+uint32(_consts[74])))
co=3
cp=base.I32_wrap_i64(int64(base.Ui64(int64(17247175169))>>(uint(base.I64_extend_i32_u(av<<(uint(co)%32)))%64)))
aw=((base.B2i32(av!=0)&base.B2i32(gk!=cp&7)-cp<<1)*co+24)&255
k:ax=base.B2i32(uint32(gj)<uint32(gi))+base.B2i32(uint32(gh)<uint32(gg))+aw
B:gl=int32(*_u8(a,uint32(l0)+uint32(_consts[75])))
if gl!=0{goto l
}
if int32(1)<<(uint(c)%32)&399376==0{goto l
}
u=0
m:cr=0
k=base.B2i32(c!=cr)&base.B2i32(l6<2)
if k==cr{goto C
}
if u==0{l=u
h=k
goto b
}
cs= *_i32(a,uint32(l0)+uint32(_consts[76]))
if cs<=0{l=1
h=k
goto b
}
ct=c<<2
v= *_i32(a,uint32(ct)+uint32(_consts[71]))
w= *_i32(a,uint32(ct)+uint32(_consts[70]))
x=v>>(uint(base.B2i32(w<=v))%32)
y=w>>(uint(base.B2i32(v<=w))%32)
cu=x*y
cv=1
gq= *_i32(a,uint32(l1))
ay=int32(*_u8(a,uint32(l7)+uint32(_consts[72])))
cw=3
R=0
az=cg
b8=0
aA=gq+l2*ay<<(uint(cw)%32)+l3<<(uint(cw)%32)
aB=cg
b2=fO
bM=ft
b3=fO
bN=ft
D:if aB<w{goto E
}
fv=float32(0)
if 1<R{goto F
}
bU=fv
bV=fv
G:cH= *_i32(a,uint32(l1)+68)
gr=int32(*_i16(a,uint32(cH)+2))
cI=3
S=gr>>(uint(cI)%32)
cJ=cs<<2
cK= *_i32(a,uint32(cJ)+uint32(_consts[77]))
gs=int32(*_i16(a,uint32(cH)))
cL=gs>>(uint(cI)%32)
if base.F32_le(bV,base.F32_convert_i32_s(cL))==0{A=k
goto n
}
gt= *_i32(a,uint32(cJ)+uint32(_consts[78]))
if base.F32_ge(base.F32_convert_i32_u(S*S),base.F32_mul(bU,base.F32_convert_i32_s(gt)))==0{A=k
goto n
}
A=0
n:cM=1
if base.F32_gt(bV,base.F32_convert_i32_s(cK*cL))==0{l=cM
h=A
goto b
}
if base.F32_gt(bU,base.F32_convert_i32_s(S*S*cK))==0{l=cM
h=A
goto b
}
l=0
h=A
b:cN=l1+224
gu= *_i32(a,uint32(l0)+uint32(_consts[79]))
if gu==0{goto i
}
if h==0{goto i
}
gv= *_i32(a,uint32(l1)+uint32(_consts[80]))
if gv==0{goto i
}
aM=1
fU=9223372036854775807
cO=0
cP=16
gw= *_i32(a,uint32(l1)+16)
gx=int32(*_u16(a,uint32(gw+l4<<(uint(aM)%32))))
if gx!=0{G=aM
j=fU
aa=cO
H=cP
goto g
}
if l==0{G=aM
j=fU
aa=cO
H=cP
goto g
}
H:gy= *_i32(a,uint32(l1)+uint32(_consts[69]))
cQ= *_i32(a,uint32(gy))
gz=int32(*_u8(a,uint32(c)+uint32(_consts[81])))
gA=int32(*_u8(a,uint32(c)+uint32(_consts[74])))
cR=1
i=0
e=l3+l8
f=l2+l9
o=b+48
switch c{case 0:goto I
case 1:goto J
case 2:goto K
case 3:goto L
default:}
dL=1
dM=c<<2
dN= *_i32(a,uint32(dM)+uint32(_consts[82]))
if dN<=dL{goto M
}
aU=dN
N:dO= *_i32(a,uint32(dM)+uint32(_consts[83]))
dP=0
dQ=dP
aV=dP
O:hf=int32(*_u8(a,uint32(e+aV)))
hg=int32(*_i8(a,uint32(int32(uint32(hf)>>3))+uint32(_consts[84])))
dR=dQ+hg
dS=aV+1
if aU!=dS{dQ=dR
aV=dS
goto O
}
dT=1
if dO<=dT{goto P
}
aW=dO
Q:dU=dR
aX=0
R:hh=int32(*_u8(a,uint32(f+aX)))
hi=int32(*_i8(a,uint32(int32(uint32(hh)>>3))+uint32(_consts[84])))
dV=dU+hi
dW=aX+1
if aW!=dW{dU=dV
aX=dW
goto R
}
hj=int32(*_i8(a,uint32(dV)+uint32(_consts[85])))
*_i32(a,uint32(o)+4)=hj
hk=int32(*_u8(a,uint32(c)+uint32(_consts[86])))
if l7==hk{goto c
}
aY=e
dX=0
dY=aU
S:hl=int32(*_u8(a,uint32(aY)))
dZ=dX|hl
d0=1
d1=dY-d0
if d1!=0{aY=aY+d0
dX=dZ
dY=d1
goto S
}
d2=0
aZ=f
d3=aW
T:hm=int32(*_u8(a,uint32(aZ)))
d4=d2|hm
d5=1
d6=d3-d5
if d6!=0{d2=d4
aZ=aZ+d5
d3=d6
goto T
}
d7=4
d8=dZ&7
if uint32(d7)<=uint32(d8){goto U
}
d9=d8
V:ea=4
eb=d4&7
if uint32(ea)<=uint32(eb){goto W
}
ec=eb
X:hn=int32(*_u8(a,uint32(d9*5+ec)+uint32(_consts[87])))
p=hn
d: *_i32(a,uint32(o))=p
ho= *_i32(a,uint32(b)+48)
a0= *_i32(a,uint32(l1+int32(uint32(gz+gA+cR)>>(uint(cR)%32))*7552+ho<<3)+uint32(_consts[88]))
*_i32(a,uint32(l12)+4)=a0
hp=int32(*_u8(a,uint32(l7)+uint32(_consts[89])))
hq=int32(*_u8(a,uint32(l7)+uint32(_consts[90])))
hr=int32(*_u8(a,uint32(l7)+uint32(_consts[91])))
*_u8(a,uint32(int32(int64(l2>>(uint(hp)%32)<<(uint(hq)%32))+int64(l3>>(uint(hr)%32)))+cQ+134))=uint8(c)
Fn29750(m,l0,l1,c,l2,l3,l4,l7,b+48,l12,l16,l14)
a=m.M
hs=m.ExcPending
if hs!=0{goto o
}
ht=int32(*_u16(a,uint32(cQ)+155))
hu= *_i32(a,uint32(l1+ht&7<<2)+uint32(_consts[92]))
if hu!=0{a4=i
goto j
}
hv=int32(*_u8(a,uint32(l12)+32))
if hv==1{goto Y
}
iu= *_i64(a,uint32(l12)+8)
fV=7
fW=int64(*_i32(a,uint32(l1)+uint32(_consts[93])))
iv=int64(*_i32(a,uint32(l12)))
fX=256
fY=9
fZ= *_i64(a,uint32(l12)+24)
if iu<<(uint(fV)%64)+(fW*iv+fX)>>(uint(fY)%64)<(fW*base.I64_extend_i32_s(a0)+fX)>>(uint(fY)%64)+fZ<<(uint(fV)%64){a4=i
goto j
}
f0=fZ
Z: *_i64(a,uint32(l12)+8)=f0
*_i32(a,uint32(l12))=a0
a1=1
hw= *_i32(a,uint32(l1)+16)
T=0
*_u16(a,uint32(hw+l4<<(uint(a1)%32)))=uint16(T)
ed= *_i32(a,uint32(l1)+uint32(_consts[94]))
ee=ed*l2
hx= *_i32(a,uint32(l1)+uint32(_consts[95]))
*_u8(a,uint32(ee+hx+l3))=uint8(T)
if a1<<(uint(c)%32)&399376==T{goto p
}
ef=2
eg=c<<(uint(ef)%32)
hy= *_i32(a,uint32(eg)+uint32(_consts[83]))
hz= *_i32(a,uint32(eg)+uint32(_consts[82]))
a2=l3+ee
a3=0
aa:if hy<=a3{goto p
}
U=0
ab:if hz<=U{goto ac
}
hA= *_i32(a,uint32(l1)+uint32(_consts[95]))
*_u8(a,uint32(hA+a2+U))=uint8(T)
U=U+4
goto ab
w:base.Wasm_trap_unreachable()
for{}
e:m.G0=b+320
return
x: *_i32(a,uint32(l15))=0
goto e
y:ax=0
goto B
z:au=cm
goto A
l:gm=int32(*_u8(a,uint32(l0)+uint32(_consts[96])))
if gm!=0{u=1
goto m
}
cq=c<<2
gn= *_i32(a,uint32(cq)+uint32(_consts[71]))
gp= *_i32(a,uint32(cq)+uint32(_consts[70]))
u=base.B2i32(gn==gp)
goto m
C:l=u
h=k
goto b
E:aC=0
aD=aA
aE=R
aF=az
b9=b8
b4=b2
bO=bM
b5=b3
bP=bN
ad:if v<=aC{goto ae
}
cx=b+8
cy=b+48
z=0
fQ=0
*_i64(a,uint32(cy))=fQ
*_i32(a,uint32(cx))=z
if z<y{goto af
}
cz=z
ag:cA=0
if cA<x{goto ah
}
cB=cA
ai:aG=aD
aH=z
fR=fQ
cC=z
aj:if aH==cz{goto ak
}
aI=aG
aJ=cB
ca=fR
aK=cC
al:if aJ!=0{goto am
}
aG=aG+ay<<1
aH=aH+1
fR=ca
cC=aK
goto aj
ae:R=aE
az=aF
b8=b9
aA=aA+y*ay<<(uint(cv)%32)
aB=aB+y
b2=b4
bM=bO
b3=b5
bN=bP
goto D
ak:fT= *_i64(a,uint32(b)+48)
cE= *_i32(a,uint32(b)+8)
bQ=base.F32_div(base.F32_convert_i32_s(cE),base.F32_convert_i32_s(cu))
fu=base.F32_mul(bQ,bQ)
bR=base.F32_sub(base.F32_demote_f64(base.F64_div(base.F64_convert_i64_s(fT),base.F64_convert_i32_s(cu))),fu)
aC=aC+x
aD=aD+x<<(uint(cv)%32)
aE=aE+1
aF=aF+cE
b9=b9+fT
b4=base.F64_add(b4,base.F64_promote_f32(fu))
bO=base.F32_add(bO,bQ)
b5=base.F64_add(b5,base.F64_promote_f32(base.F32_mul(bR,bR)))
bP=base.F32_add(bP,bR)
goto ad
af:cz=y
goto ag
ah:cB=x
goto ai
am:aL=int32(*_i16(a,uint32(aI)))
cD=aK+aL
*_i32(a,uint32(cx))=cD
fS=ca+base.I64_extend_i32_u(aL*aL)
*_i64(a,uint32(cy))=fS
aI=aI+2
aJ=aJ-1
ca=fS
aK=cD
goto al
F:cF=v*w
bS=base.F32_div(base.F32_convert_i32_s(az),base.F32_convert_i32_s(cF))
fw=base.F32_mul(bS,bS)
cG=R+1
fP=base.F64_convert_i32_u(cG)
fx=base.F32_div(base.F32_add(bM,bS),float32(5))
fy=base.F32_sub(base.F32_demote_f64(base.F64_div(base.F64_add(b2,base.F64_promote_f32(fw)),fP)),base.F32_mul(fx,fx))
fz=float32(0)
if base.F32_gt(fy,fz)!=0{goto an
}
fA=fz
ao:bT=base.F32_sub(base.F32_demote_f64(base.F64_div(base.F64_convert_i64_s(b8),base.F64_convert_i32_s(cF))),fw)
fB=base.F32_div(base.F32_add(bN,bT),base.F32_convert_i32_u(cG))
bU=base.F32_sub(base.F32_demote_f64(base.F64_div(base.F64_add(b3,base.F64_promote_f32(base.F32_mul(bT,bT))),fP)),base.F32_mul(fB,fB))
bV=fA
goto G
an:fA=base.F32_sqrt(fy)
goto ao
g:hL= *_i32(a,uint32(l1)+uint32(_consts[97]))
if hL!=8{goto q
}
if G==0{goto q
}
f1=9223372036854775807
if base.B2i32(l14==f1)&base.B2i32(j==f1)!=0{goto h
}
ep= *_i32(a,uint32(l0)+uint32(_consts[98]))
if ep<0{goto h
}
if c!=0{goto ap
}
eU= -1
aq:if 0-ep<=eU{goto h
}
r:ga=9223372036854775807
*_i64(a,uint32(b)+24)=ga
at=ga
s:if j<at{goto ar
}
base.MemoryCopy(m,l12,b+8,int32(40))
if at!=9223372036854775807{goto e
}
*_i32(a,uint32(l15))=0
goto e
f:G=D
j=Q
aa=E
H=F
goto g
i:if l!=0{goto H
}
D=h
Q=9223372036854775807
E=0
F=16
goto f
c:p=0
goto d
L:dr=i
aQ=i
as:g7=int32(*_u8(a,uint32(e+aQ)))
g8=int32(*_i8(a,uint32(int32(uint32(g7)>>3))+uint32(_consts[84])))
ds=dr+g8
dt=aQ+1
if dt!=8{dr=ds
aQ=dt
goto as
}
du=ds
aR=0
at:g9=int32(*_u8(a,uint32(f+aR)))
ha=int32(*_i8(a,uint32(int32(uint32(g9)>>3))+uint32(_consts[84])))
dv=du+ha
dw=aR+1
if dw!=8{du=dv
aR=dw
goto at
}
hb=int32(*_i8(a,uint32(dv)+uint32(_consts[85])))
*_i32(a,uint32(o)+4)=hb
if l7==9{goto c
}
dx=0
aS=dx
dy=dx
au:hc=int32(*_u8(a,uint32(e+aS)))
dz=dy|hc
dA=aS+1
if dA!=8{aS=dA
dy=dz
goto au
}
dB=0
aT=dB
dC=dB
av:hd=int32(*_u8(a,uint32(aT+f)))
dD=dC|hd
dE=aT+1
if dE!=8{aT=dE
dC=dD
goto av
}
dF=4
dG=dz&7
if uint32(dF)<=uint32(dG){goto aw
}
dH=dG
ax:dI=4
dJ=dD&7
if uint32(dI)<=uint32(dJ){goto ay
}
dK=dJ
az:he=int32(*_u8(a,uint32(dH*5+dK)+uint32(_consts[87])))
p=he
goto d
K:df=i
aO=i
aA:gT=int32(*_u8(a,uint32(e+aO)))
gU=int32(*_i8(a,uint32(int32(uint32(gT)>>3))+uint32(_consts[84])))
dg=df+gU
dh=aO+1
if dh!=4{df=dg
aO=dh
goto aA
}
di=dg
aP=0
aB:gV=int32(*_u8(a,uint32(f+aP)))
gW=int32(*_i8(a,uint32(int32(uint32(gV)>>3))+uint32(_consts[84])))
dj=di+gW
dk=aP+1
if dk!=4{di=dj
aP=dk
goto aB
}
gX=int32(*_i8(a,uint32(dj)+uint32(_consts[85])))
*_i32(a,uint32(o)+4)=gX
if l7==6{goto c
}
dl=4
gY=int32(*_u8(a,uint32(e)+3))
gZ=int32(*_u8(a,uint32(e)+2))
g0=int32(*_u8(a,uint32(e)+1))
g1=int32(*_u8(a,uint32(e)))
dm=(gY|(gZ|(g0|g1)))&7
if uint32(dl)<=uint32(dm){goto aC
}
dn=dm
aD:do=4
g2=int32(*_u8(a,uint32(f)+3))
g3=int32(*_u8(a,uint32(f)+2))
g4=int32(*_u8(a,uint32(f)+1))
g5=int32(*_u8(a,uint32(f)))
dp=(g2|(g3|(g4|g5)))&7
if uint32(do)<=uint32(dp){goto aE
}
dq=dp
aF:g6=int32(*_u8(a,uint32(dn*5+dq)+uint32(_consts[87])))
p=g6
goto d
J:cZ=i
c0=1
c1=i
aG:gJ=int32(*_u8(a,uint32(e+c1)))
gK=int32(*_i8(a,uint32(int32(uint32(gJ)>>3))+uint32(_consts[84])))
c2=cZ+gK
aN=1
c3=0
if c0&aN!=0{cZ=c2
c0=c3
c1=aN
goto aG
}
c4=c2
c5=c3
c6=aN
aH:gL=int32(*_u8(a,uint32(f+c5)))
gM=int32(*_i8(a,uint32(int32(uint32(gL)>>3))+uint32(_consts[84])))
c7=c4+gM
c8=1
if c6&c8!=0{c4=c7
c5=c8
c6=0
goto aH
}
gN=int32(*_i8(a,uint32(c7)+uint32(_consts[85])))
*_i32(a,uint32(o)+4)=gN
if l7==3{goto c
}
c9=4
gO=int32(*_u8(a,uint32(e)+1))
gP=int32(*_u8(a,uint32(e)))
da=(gO|gP)&7
if uint32(c9)<=uint32(da){goto aI
}
db=da
aJ:dc=4
gQ=int32(*_u8(a,uint32(f)+1))
gR=int32(*_u8(a,uint32(f)))
dd=(gQ|gR)&7
if uint32(dc)<=uint32(dd){goto aK
}
de=dd
aL:gS=int32(*_u8(a,uint32(db*5+de)+uint32(_consts[87])))
p=gS
goto d
I:gB=int32(*_u8(a,uint32(e)))
cS=3
gC=int32(*_i8(a,uint32(int32(uint32(gB)>>(uint(cS)%32)))+uint32(_consts[84])))
gD=int32(*_u8(a,uint32(f)))
gE=int32(*_i8(a,uint32(int32(uint32(gD)>>(uint(cS)%32)))+uint32(_consts[84])))
gF=int32(*_i8(a,uint32(gC+gE)+uint32(_consts[85])))
*_i32(a,uint32(o)+4)=gF
if l7==0{goto c
}
cT=4
gG=int32(*_u8(a,uint32(e)))
cU=gG&7
if uint32(cT)<=uint32(cU){goto aM
}
cV=cU
aN:cW=4
gH=int32(*_u8(a,uint32(f)))
cX=gH&7
if uint32(cW)<=uint32(cX){goto aO
}
cY=cX
aP:gI=int32(*_u8(a,uint32(cV*5+cY)+uint32(_consts[87])))
p=gI
goto d
aM:cV=cT
goto aN
aO:cY=cW
goto aP
aI:db=c9
goto aJ
aK:de=dc
goto aL
aC:dn=dl
goto aD
aE:dq=do
goto aF
aw:dH=dF
goto ax
ay:dK=dI
goto az
M:aU=dL
goto N
P:aW=dT
goto Q
U:d9=d7
goto V
W:ec=ea
goto X
o:return
j: *_u8(a,uint32(l12)+32)=uint8(a4)
eh= *_i32(a,uint32(l12))
if k!=0{goto aQ
}
ej=eh
aR:iw= *_i64(a,uint32(l12+8))
ix=int64(*_i32(a,uint32(l1)+uint32(_consts[93])))
g=iw<<7+(ix*base.I64_extend_i32_s(ej)+256)>>9
hC= *_i32(a,uint32(l1)+20)
B=int32(*_u8(a,uint32(hC+l4)))
hD= *_i32(a,uint32(l1)+uint32(_consts[95]))
hE= *_i32(a,uint32(l1)+uint32(_consts[94]))
C=int32(*_u8(a,uint32(hD+hE*l2+l3)))
V= *_i32(a,uint32(l0)+uint32(_consts[99]))
if V==0{goto a
}
if l17== -1{goto a
}
if g==9223372036854775807{goto a
}
hF=int32(*_u8(a,uint32(t)+155))
if hF&192!=0{goto a
}
a5=0
W= *_i32(a,uint32(V<<2)+uint32(_consts[100]))
if a5<W{goto aS
}
ek=a5
aT:X=a5
Y=l1+l17<<5+151392
aU:if X==ek{goto a
}
iy= *_i64(a,uint32(Y))
if g<iy{goto aV
}
X=X+1
Y=Y+8
goto aU
Y:it= *_i64(a,uint32(l12)+24)
f0=it
goto Z
aW:a4=a1
goto j
p:goto aW
ac:a2=a2+ed<<(uint(ef)%32)
a3=a3+4
goto aa
aQ:hB= *_i32(a,uint32(l1+ax<<3)+uint32(_consts[101]))
ei=hB+eh
*_i32(a,uint32(l12))=ei
ej=ei
goto aR
a:a7= *_i32(a,uint32(l0)+uint32(_consts[102]))
if a7!=0{goto aX
}
a8=h
aY:hG= *_i32(a,uint32(l0)+uint32(_consts[103]))
if hG!=0{goto aZ
}
q=a8
a0:if V==0{D=q
Q=g
E=B
F=C
goto f
}
if l17== -1{D=q
Q=g
E=B
F=C
goto f
}
if g==9223372036854775807{D=q
Q=g
E=B
F=C
goto f
}
hJ=int32(*_u8(a,uint32(t)+155))
if hJ&192!=0{D=q
Q=g
E=B
F=C
goto f
}
hK= *_i32(a,uint32(V<<2)+uint32(_consts[100]))
iA= *_i64(a,uint32(l1+l17<<5+hK<<3)+uint32(_consts[104]))
if g<=iA{goto a1
}
eo=0
a2:G=eo
j=g
aa=B
H=C
goto g
aS:ek=W
goto aT
aV:Z=l17<<5+W<<3+l1+151376
a6=W-1
a3:if!(a6<=X){el=8
iz= *_i64(a,uint32(Z))
*_i64(a,uint32(Z+el))=iz
Z=Z-el
a6=a6-1
goto a3
}
*_i64(a,uint32(Y))=g
goto a
aX:if l14<g-g>>(uint(base.I64_extend_i32_u(a7+1))%64){goto a4
}
if g-g>>(uint(base.I64_extend_i32_u(a7+2))%64)<=l13{goto a5
}
em=0
a6:a8=em
goto aY
a4: *_i32(a,uint32(l15))=0
goto e
a5:em=h
goto a6
aZ:hH= *_i32(a,uint32(l1)+16)
hI=int32(*_u16(a,uint32(hH+l4<<1)))
if hI!=0{goto a7
}
en=0
a8:q=en
goto a0
a7:en=a8
goto a8
a1:eo=q
goto a2
a9: *_u8(a,uint32(t)+133)=uint8(c)
fp= *_i32(a,uint32(l1)+uint32(_consts[94]))
fq=fp*l2
ih= *_i32(a,uint32(l1)+uint32(_consts[95]))
*_u8(a,uint32(fq+ih+l3))=uint8(H)
if int32(1)<<(uint(c)%32)&399376==0{goto t
}
fr=2
fs=c<<(uint(fr)%32)
ii= *_i32(a,uint32(fs)+uint32(_consts[83]))
ij= *_i32(a,uint32(fs)+uint32(_consts[82]))
bK=l3+fq
bL=0
ba:if ii<=bL{goto t
}
ar=0
bb:if ij<=ar{goto bc
}
ik= *_i32(a,uint32(l1)+uint32(_consts[95]))
*_u8(a,uint32(ik+bK+ar))=uint8(H)
ar=ar+4
goto bb
h:eV=int32(*_u8(a,uint32(l7)+uint32(_consts[73])))
eW= *_i32(a,uint32(l1)+uint32(_consts[105]))
if eW<0{goto bd
}
eX=eV
be:eY=int32(*_u8(a,uint32(l7)+uint32(_consts[72])))
eZ= *_i32(a,uint32(l1)+uint32(_consts[106]))
if eZ<0{goto bf
}
e0=eY
bg:cd=0
*_i64(a,uint32(b)+32)=cd
*_i64(a,uint32(b)+24)=cd
*_i64(a,uint32(b)+16)=cd
e1=0
*_i32(a,uint32(b)+12)=e1
hW= *_i32(a,uint32(l1+ax<<3)+uint32(_consts[107]))
*_i32(a,uint32(b)+8)=hW
e2=2
e3=c<<(uint(e2)%32)
e4= *_i32(a,uint32(e3)+uint32(_consts[82]))
e5=int32(*_u8(a,uint32(c)+uint32(_consts[108])))
e6=e5<<(uint(e2)%32)
bB= *_i32(a,uint32(e6)+uint32(_consts[82]))
hX=base.I32_div_s(e4,bB)
e7= *_i32(a,uint32(e3)+uint32(_consts[83]))
bC= *_i32(a,uint32(e6)+uint32(_consts[83]))
hY=base.I32_div_s(e7,bC)
if j<l14{goto bh
}
ce=l14
bi:e8=1
*_u8(a,uint32(b)+40)=uint8(e8)
e9=l4
am=e1
bj:if e7<=am{goto u
}
fa=l2+am
if eX>>2<=fa{goto u
}
an=0
N=e9
bk:if an<e4{goto bl
}
e9=N
am=am+bC
goto bj
q:f3=9223372036854775807
*_i64(a,uint32(b)+24)=f3
if G==0{at=f3
goto s
}
goto h
ap:hM= *_i32(a,uint32(l1))
I=b+48
ab=0
base.MemoryFill(m,I,ab,int32(256))
a9=int32(*_u8(a,uint32(l7)+uint32(_consts[72])))
eq=3
er=2
ba=c<<(uint(er)%32)
J= *_i32(a,uint32(ba)+uint32(_consts[71]))
K= *_i32(a,uint32(ba)+uint32(_consts[70]))
hN=m.G0
r=hN-16
m.G0=r
ac=J>>(uint(base.B2i32(K<=J))%32)
ad=K>>(uint(base.B2i32(J<=K))%32)
es=ac*ad
et=1
bb=hM+l2*a9<<(uint(eq)%32)+l3<<(uint(eq)%32)
ae=er
af=ab
cb=0
b6=float64(0)
bW=float32(0)
bc=ab
bd=ab
bm:if bc<K{goto bn
}
ev=J*K
b0=base.F32_div(base.F32_convert_i32_s(bd),base.F32_convert_i32_s(ev))
*_f32(a,uint32(I))=b0
fF=base.F32_mul(base.F32_neg(b0),b0)
fG=base.F32_add(fF,base.F32_demote_f64(base.F64_div(base.F64_convert_i64_s(cb),base.F64_convert_i32_s(ev))))
fH=float32(0)
if base.F32_gt(fG,fH)!=0{goto bo
}
fI=fH
bp: *_f32(a,uint32(I)+4)=fI
ew=I+ae<<2
*_f32(a,uint32(ew+4))=base.F32_div(bW,base.F32_convert_i32_s(af))
fJ=base.F32_add(fF,base.F32_demote_f64(base.F64_div(b6,base.F64_convert_i32_s(af))))
fK=float32(0)
if base.F32_gt(fJ,fK)!=0{goto bq
}
fL=fK
br: *_f32(a,uint32(ew))=fL
m.G0=r+16
L=0
*_i32(a,uint32(b)+8)=L
s= *_i32(a,uint32(ba)+uint32(_consts[109]))
ex=b+8
hO=m.G0
bj=hO-1024
m.G0=bj
hP= *_i32(a,uint32(s))
bk= *_i32(a,uint32(s)+8)
if L<bk{goto bs
}
ey=L
bt:ez=s+96
eA=s+52
bl=b+48
n=hP
ah=L
bm=L
bu:if ah==ey{goto bv
}
bt=0
bu=ah<<2
bv= *_i32(a,uint32(s+12+bu))
if bt<bv{goto bw
}
eK=bt
bx:eL=0
if eL<n{goto by
}
eM=eL
bz:eN=bj+bm<<9
hS= *_i32(a,uint32(bu+ez))
hT= *_i32(a,uint32(bu+eA))
al=bt
bw=hT
bA:if al==eK{goto bB
}
eP=al<<2
ip= *_f32(a,uint32(hS+eP))
bx=eM
by=bl
as=ip
bz=bw
bC:if bx!=0{goto bD
}
fM=float32(0)
if base.F32_gt(as,fM)!=0{goto bE
}
fN=fM
bF: *_f32(a,uint32(eN+eP))=fN
al=al+1
bw=bw+n<<2
goto bA
bn:ag=I+ae<<2
be=ae
bf=af
cc=cb
b7=b6
bX=bW
bg=bd
bh=0
bi=bb
bG:if J<=bh{goto bH
}
Fn29718(m,bi,a9,ac,ad,r+12,r)
a=m.M
eu= *_i32(a,uint32(r)+12)
bY=base.F32_div(base.F32_convert_i32_s(eu),base.F32_convert_i32_s(es))
*_f32(a,uint32(ag))=bY
f2= *_i64(a,uint32(r))
fC=base.F32_mul(bY,bY)
fD=base.F32_sub(base.F32_demote_f64(base.F64_div(base.F64_convert_i64_s(f2),base.F64_convert_i32_s(es))),fC)
fE=float32(0)
if base.F32_gt(fD,fE)!=0{goto bI
}
bZ=fE
bJ: *_f32(a,uint32(ag+4))=bZ
ag=ag+8
be=be+2
bf=bf+1
cc=cc+f2
b7=base.F64_add(b7,base.F64_promote_f32(fC))
bX=base.F32_add(bX,bZ)
bg=bg+eu
bh=ac+bh
bi=bi+ac<<(uint(et)%32)
goto bG
bH:bb=bb+a9*ad<<(uint(et)%32)
ae=be
af=bf
cb=cc
b6=b7
bW=bX
bc=ad+bc
bd=bg
goto bm
bI:bZ=base.F32_sqrt(fD)
goto bJ
bo:fI=base.F32_sqrt(fG)
goto bp
bq:fL=base.F32_sqrt(fJ)
goto br
bK:eR= -80000
is= *_f32(a,uint32(b)+8)
eS=base.I32_trunc_sat_f32_s(base.F32_mul(is,float32(10000)))
if eS<=eR{goto bL
}
bA=eS
bM:if 80000<=bA{goto bN
}
eT=bA
bO:eU=eT
goto aq
bs:ey=bk
goto bt
bv:bn=0
if bn<n{goto bP
}
eB=bn
bQ:ai= *_i32(a,uint32(s)+4)
eC=0
if eC<ai{goto bR
}
eD=eC
bS:eE=2
eF=bk<<(uint(eE)%32)
hQ= *_i32(a,uint32(ez+eF))
hR= *_i32(a,uint32(eF+eA))
aj=bn
bo=hR
bT:if aj==eD{goto bU
}
eI=aj<<2
im= *_f32(a,uint32(hQ+eI))
bq=eB
br=bl
b1=im
bs=bo
bV:if bq!=0{goto bW
}
*_f32(a,uint32(ex+eI))=b1
aj=aj+1
bo=bo+n<<(uint(eE)%32)
goto bT
bP:eB=n
goto bQ
bR:eD=ai
goto bS
bU:eG=0
if eG<ai{goto bX
}
eH=eG
bY:ak=ex
bp=eH
bZ:if bp!=0{goto b0
}
m.G0=bj+1024
goto bK
bX:eH=ai
goto bY
b0:il= *_f32(a,uint32(ak))
*_f32(a,uint32(ak))=base.F32_mul(base.F32_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_add(base.F64_promote_f32(base.F32_mul(il,float32(512))),float64(0.5)))),float32(0.001953125))
ak=ak+4
bp=bp-1
goto bZ
bW:in= *_f32(a,uint32(bs))
io= *_f32(a,uint32(br))
eJ=4
bq=bq-1
br=br+eJ
b1=base.F32_add(base.F32_mul(in,io),b1)
bs=bs+eJ
goto bV
bw:eK=bv
goto bx
by:eM=n
goto bz
bB:eO=1
bl=eN
n=bv
ah=ah+eO
bm=bm^eO
goto bu
bD:iq= *_f32(a,uint32(bz))
ir= *_f32(a,uint32(by))
eQ=4
bx=bx-1
by=by+eQ
as=base.F32_add(base.F32_mul(iq,ir),as)
bz=bz+eQ
goto bC
bE:fN=as
goto bF
bL:bA=eR
goto bM
bN:eT=80000
goto bO
bd:hU= *_i32(a,uint32(cN)+24)
eX=eW>>(uint(hU+3)%32)+eV
goto be
bf:hV= *_i32(a,uint32(cN)+20)
e0=eZ>>(uint(hV+3)%32)+eY
goto bg
bh:ce=j
goto bi
b1:iI= *_i64(a,uint32(b)+24)
at=iI
goto s
u:goto b1
bl:fb=l3+an
if fb<e0>>2{goto b2
}
fe=N
b3:an=an+bB
N=fe
goto bk
b2: *_i32(a,uint32(b)+316)=1
iB=base.I64_div_s(j,base.I64_extend_i32_s(hX*hY))
iC= *_i64(a,uint32(b)+24)
Fn29735(m,l0,l1,fa,fb,N,e5,l6+e8,l7,l8,l9,l10,l11,b+48,iB,ce-iC,b+316,l16,-1)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto o
}
h0= *_i32(a,uint32(b)+316)
if h0==0{goto r
}
d=b+8
O=b+48
fc= *_i32(a,uint32(d))
if fc!=2147483647{goto b4
}
b5:h1=0
*_u8(a,uint32(d)+32)=uint8(h1)
cf=9223372036854775807
*_i64(a,uint32(d)+24)=cf
*_i64(a,uint32(d)+16)=cf
*_i64(a,uint32(d)+8)=cf
*_i64(a,uint32(d))=2147483647
b6:iF= *_i64(a,uint32(b)+16)
iG=int64(*_i32(a,uint32(l1)+uint32(_consts[93])))
iH=int64(*_i32(a,uint32(b)+8))
f9=iF<<7+(iG*iH+256)>>9
*_i64(a,uint32(b)+24)=f9
if ce<f9{goto r
}
fe=N+bB*bC
goto b3
b7:f4=2147483647
f5=base.I64_extend_i32_s(fd)+base.I64_extend_i32_s(fc)
if f4<=f5{goto b8
}
f6=f5
b9: *_u32(a,uint32(d))=uint32(f6)
h2= *_i32(a,uint32(d)+4)
if h2==0{goto ca
}
cb:iD= *_i64(a,uint32(d)+8)
iE= *_i64(a,uint32(O)+8)
*_i64(a,uint32(d)+8)=iD+iE
f7= *_i64(a,uint32(d)+24)
if f7==9223372036854775807{goto v
}
f8= *_i64(a,uint32(O)+24)
if f8==9223372036854775807{goto v
}
*_i64(a,uint32(d)+24)=f7+f8
v:h4=int32(*_u8(a,uint32(d)+32))
h5=int32(*_u8(a,uint32(O)+32))
h6=h4&h5
*_u8(a,uint32(d)+32)=uint8(h6)
goto b6
b4:fd= *_i32(a,uint32(O))
if fd!=2147483647{goto b7
}
goto b5
b8:f6=f4
goto b9
ca:h3= *_i32(a,uint32(O)+4)
*_i32(a,uint32(d)+4)=h3
goto cb
ar:h7= *_i32(a,uint32(l1)+20)
*_u8(a,uint32(h7+l4))=uint8(aa)
h8= *_i32(a,uint32(l1)+20)
ff=int32(*_u8(a,uint32(h8+l4)))
fg=c<<2
ao= *_i32(a,uint32(fg)+uint32(_consts[82]))
if ao!=0{goto cc
}
cd:ap= *_i32(a,uint32(fg)+uint32(_consts[83]))
if ap!=0{goto ce
}
cf:fh=c<<2
h9= *_i32(a,uint32(fh)+uint32(_consts[70]))
ia= *_i32(a,uint32(fh)+uint32(_consts[71]))
fi=int32(*_u8(a,uint32(c)+uint32(_consts[86])))
ib=int32(*_u8(a,uint32(fi)+uint32(_consts[110])))
ic=int32(*_u8(a,uint32(fi)+uint32(_consts[111])))
bD=ci
bE=ic
cg:if bE!=0{goto ch
}
bF=ch
bG=ib
ci:if bG!=0{goto cj
}
bH=0
if bH<ap{goto ck
}
fl=bH
cl:fm=0
if fm<ao{goto cm
}
fn=fm
cn:aq=bH
co:if aq==fl{goto a9
}
bI=fn
bJ=l3
cp:if bI==0{goto cq
}
id=int32(*_u8(a,uint32(l7)+uint32(_consts[89])))
ie=int32(*_u8(a,uint32(l7)+uint32(_consts[90])))
ig=int32(*_u8(a,uint32(l7)+uint32(_consts[91])))
*_u8(a,uint32(int32(int64((l2+aq)>>(uint(id)%32)<<(uint(ie)%32))+int64(bJ>>(uint(ig)%32)))+(t+134)))=uint8(c)
fo=1
bI=bI-fo
bJ=bJ+fo
goto cp
cc:base.MemoryFill(m,l3+l8,ff,ao)
goto cd
ce:base.MemoryFill(m,l2+l9,ff,ap)
goto cf
ch: *_u8(a,uint32(bD))=uint8(h9)
fj=1
bD=bD+fj
bE=bE-fj
goto cg
cj: *_u8(a,uint32(bF))=uint8(ia)
fk=1
bF=bF+fk
bG=bG-fk
goto ci
ck:fl=ap
goto cl
cm:fn=ao
goto cn
cq:aq=aq+1
goto co
t:goto e
bc:bK=bK+fp<<(uint(fr)%32)
bL=bL+4
goto ba
}
func Fn30175(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var v,cW,b,c,ab,h,cX,a0,cY,E,w,ac,l,ad,a1,a2 int32
var cZ,o,i,a3,a4,c0,a5,x,ae,g,d,F,c1,a6,c2,c3 int32
var a7,a8,a9,ba,c4,bb,p,bc,af,y,ag,ah,ai,bd,aj,be int32
var bf,ak,G,c5,c6,c7,c8,c9,al,da,am,z,db,an,ao,ap int32
var bg,bh,q,bi,bj,dc,H,bk,dd,de,df,aq,ar,bl,bm,as int32
var bn,bo,dg,bp,bq,n,br,r,at,au,bs,bt,bu,A,j,I int32
var J,K,L,av,aw,bv,N,ax,ay,bw,az,aA,bx,aB,aC,aD int32
var by,dh,O,s,B,P,bz,bA,bB,bC,bD,bE,bF,bG,aE,aF int32
var di,bH,Q,bI,t,bJ,bK,bL,bM,dj,dk,dl,bN,bO,bP,bQ int32
var bR,aG,dm,aH,bS,bT,bU,dn,do,dp,dq,aI,aJ,R,S,bV int32
var aK,bW,aL,bX,aM,bY,T,bZ,b0,b1,aN,aO,b2,b3,aP,b4 int32
var b5,aQ,U,u,dr,e,b6,b7,b8,aR,V,ds,C,b9,dt,D int32
var du,ca,dv,dw,cb,dx,dy,cc,dz,aS,cd,aT,ce,dA,cf,dB int32
var aU,cg,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP int32
var ch,ci,aV,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,f,cu int32
var cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,dQ,dR,W,X,cG int32
var aW,Y,cH,cI,Z,aa,cJ,cK,cL,dS,dT,aX,aY,cM,cN,cO int32
var cP,cQ,cR,dU,aZ,cS,dV,cT int32
var dW,cU,cV,dX,k int64
_=c1
v=0
cW=m.G0
b=cW-128
m.G0=b
c= *_i32(a,uint32(l4))
if c!=0{goto m
}
n:if 0<=c{goto o
}
U=l4+4
a:k=0
*_i64(a,uint32(b)+56)=k
*_i64(a,uint32(b)+48)=k
*_i64(a,uint32(b)+40)=k
*_i64(a,uint32(b)+32)=k
*_i64(a,uint32(b)+24)=k
*_i64(a,uint32(b)+16)=k
*_i64(a,uint32(b)+8)=k
*_i64(a,uint32(b))=k
u= *_i32(a,uint32(l4))
dr=base.B2i32(u<=0)
if u<=0{goto p
}
b6=u&3
b7= *_i32(a,uint32(U))
b8=0
if 4<=uint32(u){goto q
}
cd=b8
r:aT=cd+b7
ce=b6
s:dA=int32(*_u8(a,uint32(aT)))
cf=b+dA<<2
dB= *_i32(a,uint32(cf))
aU=1
*_i32(a,uint32(cf))=dB+aU
cg=ce-aU
if cg!=0{aT=aT+aU
ce=cg
goto s
}
t:dC= *_i32(a,uint32(b)+4)
dD= *_i32(a,uint32(b)+56)
dE= *_i32(a,uint32(b)+52)
dF= *_i32(a,uint32(b)+48)
dG= *_i32(a,uint32(b)+44)
dH= *_i32(a,uint32(b)+40)
dI= *_i32(a,uint32(b)+36)
dJ= *_i32(a,uint32(b)+32)
dK= *_i32(a,uint32(b)+28)
dL= *_i32(a,uint32(b)+24)
dM= *_i32(a,uint32(b)+20)
dN= *_i32(a,uint32(b)+16)
dO= *_i32(a,uint32(b)+12)
dP= *_i32(a,uint32(b)+8)
ch=dM
ci=dH
aV=dC<<1
cj=dD
ck=dE
cl=dG
cm=dF
cn=dI
co=dO
cp=dJ
cq=dL
cr=dK
cs=dN
ct=dP
u: *_i64(a,uint32(b)+64)=0
*_i32(a,uint32(b)+72)=aV
f=1
cu=(ct+aV)<<(uint(f)%32)
*_i32(a,uint32(b)+76)=cu
cv=(cu+co)<<(uint(f)%32)
*_i32(a,uint32(b)+80)=cv
cw=(cv+cs)<<(uint(f)%32)
*_i32(a,uint32(b)+84)=cw
cx=(ch+cw)<<(uint(f)%32)
*_i32(a,uint32(b)+88)=cx
cy=(cx+cq)<<(uint(f)%32)
*_i32(a,uint32(b)+92)=cy
cz=(cy+cr)<<(uint(f)%32)
*_i32(a,uint32(b)+96)=cz
cA=(cz+cp)<<(uint(f)%32)
*_i32(a,uint32(b)+100)=cA
cB=(cA+cn)<<(uint(f)%32)
*_i32(a,uint32(b)+104)=cB
cC=(ci+cB)<<(uint(f)%32)
*_i32(a,uint32(b)+108)=cC
cD=(cC+cl)<<(uint(f)%32)
*_i32(a,uint32(b)+112)=cD
cE=(cD+cm)<<(uint(f)%32)
*_i32(a,uint32(b)+116)=cE
cF=(cE+ck)<<(uint(f)%32)
*_i32(a,uint32(b)+120)=cF
*_i32(a,uint32(b)+124)=(cF+cj)<<(uint(f)%32)
if dr==0{goto v
}
w:m.G0=b+128
return
m:base.MemoryFill(m,l2,int32(0),c)
goto n
f:bg=c&3
bh=0
if 4<=uint32(c){goto x
}
bl=bh
bm=v
y:as=l0+bl<<2
bn=bg
bo=bm
z:dg= *_i32(a,uint32(as))
bp=bo+base.B2i32(dg!=0)
bq=bn-1
if bq!=0{as=as+4
bn=bq
bo=bp
goto z
}
n=bp
A:br=l4+4
if n==0{U=br
goto a
}
r= *_i32(a,uint32(l4)+4)
at=1
au=c-at
bs=3
bt=au&bs
bu=2
A=l3+n<<4
j=at
B:I=0
if au!=0{goto C
}
bx=I
aB=I
D:aC= *_i32(a,uint32(l0+aB<<2))
if aC==0{goto g
}
aD=l3+bx<<4
*_i64(a,uint32(aD)+8)= -1
*_i32(a,uint32(aD)+4)=aB
if uint32(j)<uint32(aC){goto E
}
by=j
F: *_i32(a,uint32(aD))=by
g:Fn37972(m,l3,n,16,19016)
a=m.M
dh=m.ExcPending
if dh!=0{goto G
}
if n!=1{goto H
}
dp= *_i32(a,uint32(l3)+4)
dq=1
*_u8(a,uint32(r+dp))=uint8(dq)
I:aI=int32(*_u8(a,uint32(r)))
if c==1{aQ=aI
goto h
}
if uint32(c-bu)<uint32(bs){goto J
}
aJ=aI
R=0
K:S=r+R
bV=int32(*_u8(a,uint32(S+1)))
if uint32(bV)<uint32(aJ){goto L
}
aK=bV
M:bW=int32(*_u8(a,uint32(S+2)))
if uint32(bW)<uint32(aK){goto N
}
aL=bW
O:bX=int32(*_u8(a,uint32(S+3)))
if uint32(bX)<uint32(aL){goto P
}
aM=bX
Q:bY=int32(*_u8(a,uint32(S+4)))
if uint32(bY)<uint32(aM){goto R
}
T=bY
S:bZ=R+4
if au&-4!=bZ{aJ=T
R=bZ
goto K
}
if bt==0{aQ=T
goto h
}
b0=T
b1=R+5
T:aN=b0
aO=b1+r
b2=bt
U:b3=int32(*_u8(a,uint32(aO)))
if uint32(b3)<uint32(aN){goto V
}
aP=b3
W:b4=1
b5=b2-b4
if b5!=0{aN=aP
aO=aO+b4
b2=b5
goto U
}
aQ=aP
h:if l1<aQ{j=j<<1
goto B
}
U=br
goto a
X:cY= *_i32(a,uint32(l0))
E=l0
w=cY
ac=v
l=v
Y:ad= *_i32(a,uint32(E))
if w!=ad{goto Z
}
o=w
i=l+1
b:a3=ac+1
if h!=a3{E=E+4
w=o
ac=a3
l=i
goto Y
}
a4=0
if base.B2i32(o==a4)&base.B2i32(4<i)==a4{goto aa
}
ab:if i==0{goto c
}
base.MemoryFill(m,l2-i+h,int32(1),i)
c:c0= *_i32(a,uint32(l0))
a5=0
x=a5
ae=c0
g=a5
d=v
F=l0-4
ac:c1=base.B2i32(d==h)
if d==h{goto d
}
a6=l2+d
c2=int32(*_u8(a,uint32(a6)))
if c2!=0{goto d
}
if d!=0{goto ad
}
ae:a7= *_i32(a,uint32(l0+d<<2))
if 4294967288<uint32(a7-ae-4){goto af
}
d:if uint32(g)<=3{goto ag
}
ah:a8=0
a9=1
ba=int32(uint32(g)>>(uint(a9)%32))+x
c4=base.I32_div_u_s(ba,g)
if uint32(ba)<uint32(g){goto ai
}
bb=c4
aj:if x!=0{goto ak
}
p=0
al:bc=g&3
if 4<=uint32(g){goto am
}
bd=a8
an:aj=F-bd<<2
be=bc
ao: *_i32(a,uint32(aj))=p
bf=be-1
if bf!=0{aj=aj-4
be=bf
goto ao
}
e:if d<h-3{goto ap
}
if h<=d{al=0
goto i
}
c9= *_i32(a,uint32(l0+d<<2))
al=c9
i:if d==h{goto f
}
da= *_i32(a,uint32(l0+d<<2))
an=da
ao=al
ap=1
j:x=an
ae=ao
g=ap
d=d+1
F=F+4
goto ac
o:if c==0{U=l4+4
goto a
}
ab=c<<2+l0-4
h=c
aq:cX= *_i32(a,uint32(ab))
if cX!=0{goto X
}
a0=h-1
if a0!=0{ab=ab-4
h=a0
goto aq
}
goto f
Z:a1=0
if base.B2i32(w==a1)&base.B2i32(4<l)==a1{goto ar
}
as:if l!=0{goto at
}
au:cZ= *_i32(a,uint32(E))
o=cZ
i=1
goto b
ar:a2=1
if w==0{goto av
}
if l<7{o=ad
i=a2
goto b
}
goto as
av:o=ad
i=a2
goto b
at:base.MemoryFill(m,l2+(ac-l),int32(1),l)
goto au
aa:if o==0{goto c
}
if i<7{goto c
}
goto ab
af:am=x+a7
z=g+1
if uint32(z)<4{an=am
ao=ae
ap=z
goto j
}
db=base.I32_div_u_s(am+int32(uint32(z)>>1),z)
an=am
ao=db
ap=z
goto j
ad:c3=int32(*_u8(a,uint32(a6-1)))
if c3!=0{goto d
}
goto ae
ag:if g!=3{goto e
}
if x!=0{goto e
}
goto ah
ai:bb=a9
goto aj
ak:p=bb
goto al
am:af=l0+d<<2
y=a8
ag=F
aw: *_i32(a,uint32(ag))=p
ah=2
*_i32(a,uint32(af+(y^1073741822)<<(uint(ah)%32)))=p
*_i32(a,uint32(af+(y^1073741821)<<(uint(ah)%32)))=p
*_i32(a,uint32(af+(y^1073741820)<<(uint(ah)%32)))=p
ai=y+4
if g&-4!=ai{y=ai
ag=ag-16
goto aw
}
if bc==0{goto e
}
bd=ai
goto an
ap:ak=2
G=l0+d<<(uint(ak)%32)
c5= *_i32(a,uint32(G))
c6= *_i32(a,uint32(G)+4)
c7= *_i32(a,uint32(G)+8)
c8= *_i32(a,uint32(G)+12)
al=int32(uint32(c5+c6+c7+c8+ak)>>(uint(ak)%32))
goto i
x:q=l0
bi=bh
bj=v
ax:dc= *_i32(a,uint32(q))
H=0
bk=4
dd= *_i32(a,uint32(q+bk))
de= *_i32(a,uint32(q+8))
df= *_i32(a,uint32(q+12))
aq=bj+base.B2i32(dc!=H)+base.B2i32(dd!=H)+base.B2i32(de!=H)+base.B2i32(df!=H)
ar=bi+bk
if c&2147483644!=ar{q=q+16
bi=ar
bj=aq
goto ax
}
if bg==0{n=aq
goto A
}
bl=ar
bm=aq
goto y
C:J=l0
K=I
L=I
ay:av= *_i32(a,uint32(J))
if av!=0{goto az
}
N=K
aA:ax= *_i32(a,uint32(J+4))
if ax!=0{goto aB
}
az=N
aC:aA=L+2
if c&2147483646!=aA{J=J+8
K=az
L=aA
goto ay
}
if c&at==0{goto g
}
bx=az
aB=aA
goto D
az:aw=l3+K<<4
*_i64(a,uint32(aw)+8)= -1
*_i32(a,uint32(aw)+4)=L
if uint32(j)<uint32(av){goto aD
}
bv=j
aE: *_i32(a,uint32(aw))=bv
N=K+1
goto aA
aD:bv=av
goto aE
aB:ay=l3+N<<4
*_i64(a,uint32(ay)+8)= -1
*_i32(a,uint32(ay)+4)=L+1
if uint32(j)<uint32(ax){goto aF
}
bw=j
aG: *_i32(a,uint32(ay))=bw
az=N+1
goto aC
aF:bw=ax
goto aG
E:by=aC
goto F
G:return
H:O=n-bu
s=n
B=0
aH:P=4
bz=A+B<<(uint(P)%32)
bA=l3+s<<(uint(P)%32)-16
dW= *_i64(a,uint32(bA)+8)
*_i64(a,uint32(bz)+8)=dW
cU= *_i64(a,uint32(bA))
*_i64(a,uint32(bz))=cU
bB=B|1
bC=A+bB<<(uint(P)%32)
bD=s-2
bE=l3+bD<<(uint(P)%32)
cV= *_i64(a,uint32(bE))
*_i64(a,uint32(bC))=cV
dX= *_i64(a,uint32(bE)+8)
*_i64(a,uint32(bC)+8)=dX
bF=base.I32_wrap_i64(cU)+base.I32_wrap_i64(cV)
bG=0
if uint32(s)<3{Q=bG
goto k
}
aE=l3
aF=bG
aI:di= *_i32(a,uint32(aE))
if uint32(di)<=uint32(bF){Q=aF
goto k
}
bH=aF+1
if O!=bH{aE=aE+16
aF=bH
goto aI
}
Q=O
k:bI=4
t=l3+Q<<(uint(bI)%32)
bJ=(bD-Q)<<(uint(bI)%32)
if bJ!=0{goto aJ
}
aK: *_i32(a,uint32(t)+12)=B
*_i32(a,uint32(t)+8)=bB
*_i32(a,uint32(t)+4)= -1
*_i32(a,uint32(t))=bF
bK=1
bL=2
if bL<s{O=O-bK
s=s-bK
B=B+bL
goto aH
}
bM=0
dj=m.G0
dk=m.G4
if dj-dk<65536{goto aL
}
dl=m.G0
m.G0=dl-32
bN= *_i32(a,uint32(l3)+8)
if 0<=bN{goto aM
}
bT=l3
bU=bM
aN:dn= *_i32(a,uint32(bT)+4)
*_u8(a,uint32(r+dn))=uint8(bU)
do=m.G0
m.G0=do+32
goto I
aJ:base.MemoryCopy(m,t+16,t,bJ)
goto aK
aL:base.Wasm_trap_unreachable()
for{}
aM:bO=l3
bP=bM
bQ=bN
aO:bR=4
aG=bP+1
Fn30177(m,A+bQ<<(uint(bR)%32),A,r,aG)
a=m.M
dm= *_i32(a,uint32(bO)+12)
aH=A+dm<<(uint(bR)%32)
bS= *_i32(a,uint32(aH)+8)
if 0<=bS{bO=aH
bP=aG
bQ=bS
goto aO
}
bT=aH
bU=aG
goto aN
J:b0=aI
b1=1
goto T
L:aK=aJ
goto M
N:aL=aK
goto O
P:aM=aL
goto Q
R:T=aM
goto S
V:aP=aN
goto W
p:e=0
ch=e
ci=e
aV=e
cj=e
ck=e
cl=e
cm=e
cn=e
co=e
cp=e
cq=e
cr=e
cs=e
ct=e
goto u
q:aR=b8
aP:V=aR+b7
ds=int32(*_u8(a,uint32(V)))
C=2
b9=b+ds<<(uint(C)%32)
dt= *_i32(a,uint32(b9))
D=1
*_i32(a,uint32(b9))=dt+D
du=int32(*_u8(a,uint32(V+D)))
ca=b+du<<(uint(C)%32)
dv= *_i32(a,uint32(ca))
*_i32(a,uint32(ca))=dv+D
dw=int32(*_u8(a,uint32(V+C)))
cb=b+dw<<(uint(C)%32)
dx= *_i32(a,uint32(cb))
*_i32(a,uint32(cb))=dx+D
dy=int32(*_u8(a,uint32(V+3)))
cc=b+dy<<(uint(C)%32)
dz= *_i32(a,uint32(cc))
*_i32(a,uint32(cc))=dz+D
aS=aR+4
if u&2147483644!=aS{aR=aS
goto aP
}
if b6==0{goto t
}
cd=aS
goto r
v:dQ= *_i32(a,uint32(l4)+8)
dR= *_i32(a,uint32(l4)+4)
W=0
aQ:X=int32(*_u8(a,uint32(W+dR)))
cG=b- -64+X<<2
aW= *_i32(a,uint32(cG))
*_i32(a,uint32(cG))=aW+1
Y=0
if X==Y{aZ=Y
goto l
}
cH=X-1
cI=int32(uint32(cH)>>2)
if cI!=0{goto aR
}
cP=aW
cQ=Y
cR=0
aS:dU=int32(*_u8(a,uint32(cP&15)+uint32(_consts[112])))
aZ=int32(int64(dU<<(uint(12-cR)%32))|int64(cQ))
l:cS=1
dV=int32(uint32(aZ)>>(uint(16-X)%32))
*_u16(a,uint32(dQ+W<<(uint(cS)%32)))=uint16(dV)
cT=W+cS
if cT!=u{W=cT
goto aQ
}
goto w
aR:Z=aW
aa=0
cJ=Y
cK=(cI+1)&2147483646
aT:cL=15
dS=int32(*_u8(a,uint32(Z&cL)+uint32(_consts[112])))
dT=int32(*_u8(a,uint32(int32(uint32(Z)>>4)&cL)+uint32(_consts[112])))
aX=8
aY=int32(int64(int32(int64(dS<<(uint(aa+12)%32))|int64(cJ)))|int64(dT<<(uint(aa+aX)%32)))
cM=aa-aX
cN=int32(uint32(Z)>>(uint(aX)%32))
cO=cK-2
if cO!=0{Z=cN
aa=cM
cJ=aY
cK=cO
goto aT
}
if cH&4!=0{aZ=aY
goto l
}
cP=cN
cQ=aY
cR=0-cM
goto aS
}
func Fn30512(m*base.Module,l0 int32){a:=m.M
var B,aj,ak,al,am,F,v,w,an,p,n,o,q,G,ao,H int32
var I,ap,J,aq,ar,K,as,L,at,x,y,s,au,N,O,av int32
var P,b,Q,c,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX int32
var aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd int32
var be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt int32
var bu,bv,bw,bx,t,R,by,d,S,C,bz,D,T,bA,U,V int32
var W,bB,u,z,bC,X,bD,Y,Z,aa,bE,bF,ab,ac,bG,ad int32
var ae,af,bH,r,E,A,bI,bJ,ag,bK,bL,ah,k,l,ai,bM int32
var bN int32
var e,f,g,h,i,j float64
B=0
aj=m.G0
ak=m.G4
if aj-ak<65536{goto e
}
al=m.G0
m.G0=al-32
am= *_i32(a,uint32(l0)+36)
if 0<am{goto f
}
g:bN=m.G0
m.G0=bN+32
return
e:base.Wasm_trap_unreachable()
for{}
f:F= *_i32(a,uint32(l0)+448)
v=F+96
w=F+4
an= *_i32(a,uint32(l0)+216)
p=B
n=an
o=B
q=B
h:G= *_i32(a,uint32(n)+36)
switch G-1{case 0:d=19414
goto a
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
case 6:goto n
case 7:goto o
case 8:goto p
case 9:goto q
case 10:goto r
case 11:goto s
case 12:goto t
case 13:goto u
case 14:goto v
case 15:goto w
default:}
I= *_i32(a,uint32(l0))
*_i32(a,uint32(I)+24)=G
*_i32(a,uint32(I)+20)=7
ap= *_i32(a,uint32(l0))
J=ap
x:aq= *_i32(a,uint32(J))
m.T0[aq].(func(*base.Module,int32))(m,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto y
}
K=q<<2
*_i32(a,uint32(w+K))=o
as= *_i32(a,uint32(n)+48)
if as==0{k=p
l=o
goto b
}
L=K+v
at= *_i32(a,uint32(L))
if at==p{k=p
l=o
goto b
}
x= *_i32(a,uint32(n)+76)
if x==0{k=p
l=o
goto b
}
*_i32(a,uint32(L))=p
switch p-1{case 0:V=x
W=o
goto c
case 1:b=x
Q=o
goto d
default:ae=x
af=o
}
z:bH= *_i32(a,uint32(n)+80)
r=bH
E= -128
A:A=ae+E
bI=int32(*_u16(a,uint32(A+128)))
*_i32(a,uint32(r))=bI
bJ=int32(*_u16(a,uint32(A+130)))
*_i32(a,uint32(r+4))=bJ
ag=8
bK=int32(*_u16(a,uint32(A+132)))
*_i32(a,uint32(r+ag))=bK
bL=int32(*_u16(a,uint32(A+134)))
*_i32(a,uint32(r+12))=bL
ah=E+ag
if ah!=0{r=r+16
E=ah
goto A
}
k=0
l=af
b:ai=q+1
bM= *_i32(a,uint32(l0)+36)
if ai<bM{p=k
n=n+84
o=l
q=ai
goto h
}
goto g
B:ac=S+v
bG= *_i32(a,uint32(ac))
if bG==0{goto C
}
ad= *_i32(a,uint32(n)+76)
if ad==0{goto D
}
*_i32(a,uint32(ac))=0
ae=ad
af=d
goto z
c:bB= *_i32(a,uint32(n)+80)
u=0
z=bB
E:bC=int32(*_i16(a,uint32(u)+uint32(_consts[113])))
X=u+V
bD=int32(*_u16(a,uint32(X)))
Y=2048
Z=12
*_i32(a,uint32(z))=(bC*bD+Y)>>(uint(Z)%32)
aa=4
bE=int32(*_i16(a,uint32(u)+uint32(_consts[114])))
bF=int32(*_u16(a,uint32(X+2)))
*_i32(a,uint32(z+aa))=(bE*bF+Y)>>(uint(Z)%32)
ab=u+aa
if ab!=128{u=ab
z=z+8
goto E
}
k=1
l=W
goto b
F:D=1
T=R+v
bA= *_i32(a,uint32(T))
if bA==D{k=D
l=t
goto b
}
U= *_i32(a,uint32(n)+76)
if U==0{k=D
l=t
goto b
}
*_i32(a,uint32(T))=1
V=U
W=t
goto c
a:S=q<<2
*_i32(a,uint32(w+S))=d
C=0
bz= *_i32(a,uint32(n)+48)
if bz!=0{goto B
}
k=C
l=d
goto b
i:d=19431
goto a
G:t=19430
R=q<<2
*_i32(a,uint32(w+R))=t
by= *_i32(a,uint32(n)+48)
if by!=0{goto F
}
k=1
l=t
goto b
d:c= *_i32(a,uint32(n)+80)
aw=int32(*_u16(a,uint32(b)))
*_f32(a,uint32(c))=base.F32_convert_i32_u(aw)
ax=int32(*_u16(a,uint32(b)+8))
*_f32(a,uint32(c)+16)=base.F32_convert_i32_u(ax)
ay=int32(*_u16(a,uint32(b)+2))
e=float64(1.387039845)
*_f32(a,uint32(c)+4)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(ay),e))
az=int32(*_u16(a,uint32(b)+4))
f=float64(1.306562965)
*_f32(a,uint32(c)+8)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(az),f))
aA=int32(*_u16(a,uint32(b)+6))
g=float64(1.175875602)
*_f32(a,uint32(c)+12)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aA),g))
aB=int32(*_u16(a,uint32(b)+10))
h=float64(0.785694958)
*_f32(a,uint32(c)+20)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aB),h))
aC=int32(*_u16(a,uint32(b)+12))
i=float64(0.5411961)
*_f32(a,uint32(c)+24)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aC),i))
aD=int32(*_u16(a,uint32(b)+14))
j=float64(0.275899379)
*_f32(a,uint32(c)+28)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aD),j))
aE=int32(*_u16(a,uint32(b)+16))
*_f32(a,uint32(c)+32)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aE),e))
aF=int32(*_u16(a,uint32(b)+24))
*_f32(a,uint32(c)+48)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aF),e))
aG=int32(*_u16(a,uint32(b)+32))
*_f32(a,uint32(c)+64)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aG),f))
aH=int32(*_u16(a,uint32(b)+18))
*_f32(a,uint32(c)+36)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aH),e),e))
aI=int32(*_u16(a,uint32(b)+20))
*_f32(a,uint32(c)+40)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aI),e),f))
aJ=int32(*_u16(a,uint32(b)+22))
*_f32(a,uint32(c)+44)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aJ),e),g))
aK=int32(*_u16(a,uint32(b)+26))
*_f32(a,uint32(c)+52)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aK),e),h))
aL=int32(*_u16(a,uint32(b)+28))
*_f32(a,uint32(c)+56)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aL),e),i))
aM=int32(*_u16(a,uint32(b)+30))
*_f32(a,uint32(c)+60)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aM),e),j))
aN=int32(*_u16(a,uint32(b)+34))
*_f32(a,uint32(c)+68)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aN),f),e))
aO=int32(*_u16(a,uint32(b)+40))
*_f32(a,uint32(c)+80)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aO),f))
aP=int32(*_u16(a,uint32(b)+48))
*_f32(a,uint32(c)+96)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aP),g))
aQ=int32(*_u16(a,uint32(b)+36))
*_f32(a,uint32(c)+72)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aQ),f),f))
aR=int32(*_u16(a,uint32(b)+38))
*_f32(a,uint32(c)+76)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aR),f),g))
aS=int32(*_u16(a,uint32(b)+42))
*_f32(a,uint32(c)+84)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aS),f),h))
aT=int32(*_u16(a,uint32(b)+44))
*_f32(a,uint32(c)+88)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aT),f),i))
aU=int32(*_u16(a,uint32(b)+46))
*_f32(a,uint32(c)+92)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aU),f),j))
aV=int32(*_u16(a,uint32(b)+50))
*_f32(a,uint32(c)+100)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aV),g),e))
aW=int32(*_u16(a,uint32(b)+52))
*_f32(a,uint32(c)+104)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aW),g),f))
aX=int32(*_u16(a,uint32(b)+54))
*_f32(a,uint32(c)+108)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aX),g),g))
aY=int32(*_u16(a,uint32(b)+56))
*_f32(a,uint32(c)+112)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aY),g))
aZ=int32(*_u16(a,uint32(b)+58))
*_f32(a,uint32(c)+116)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aZ),g),h))
a0=int32(*_u16(a,uint32(b)+60))
*_f32(a,uint32(c)+120)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(a0),g),i))
a1=int32(*_u16(a,uint32(b)+62))
*_f32(a,uint32(c)+124)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(a1),g),j))
a2=int32(*_u16(a,uint32(b)+64))
*_f32(a,uint32(c)+128)=base.F32_convert_i32_u(a2)
a3=int32(*_u16(a,uint32(b)+66))
*_f32(a,uint32(c)+132)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a3),e))
a4=int32(*_u16(a,uint32(b)+68))
*_f32(a,uint32(c)+136)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a4),f))
a5=int32(*_u16(a,uint32(b)+70))
*_f32(a,uint32(c)+140)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a5),g))
a6=int32(*_u16(a,uint32(b)+72))
*_f32(a,uint32(c)+144)=base.F32_convert_i32_u(a6)
a7=int32(*_u16(a,uint32(b)+74))
*_f32(a,uint32(c)+148)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a7),h))
a8=int32(*_u16(a,uint32(b)+76))
*_f32(a,uint32(c)+152)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a8),i))
a9=int32(*_u16(a,uint32(b)+78))
*_f32(a,uint32(c)+156)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a9),j))
ba=int32(*_u16(a,uint32(b)+80))
*_f32(a,uint32(c)+160)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(ba),h))
bb=int32(*_u16(a,uint32(b)+82))
*_f32(a,uint32(c)+164)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bb),h),e))
bc=int32(*_u16(a,uint32(b)+84))
*_f32(a,uint32(c)+168)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bc),h),f))
bd=int32(*_u16(a,uint32(b)+86))
*_f32(a,uint32(c)+172)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bd),h),g))
be=int32(*_u16(a,uint32(b)+88))
*_f32(a,uint32(c)+176)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(be),h))
bf=int32(*_u16(a,uint32(b)+90))
*_f32(a,uint32(c)+180)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bf),h),h))
bg=int32(*_u16(a,uint32(b)+92))
*_f32(a,uint32(c)+184)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bg),h),i))
bh=int32(*_u16(a,uint32(b)+94))
*_f32(a,uint32(c)+188)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bh),h),j))
bi=int32(*_u16(a,uint32(b)+96))
*_f32(a,uint32(c)+192)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bi),i))
bj=int32(*_u16(a,uint32(b)+98))
*_f32(a,uint32(c)+196)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bj),i),e))
bk=int32(*_u16(a,uint32(b)+100))
*_f32(a,uint32(c)+200)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bk),i),f))
bl=int32(*_u16(a,uint32(b)+102))
*_f32(a,uint32(c)+204)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bl),i),g))
bm=int32(*_u16(a,uint32(b)+104))
*_f32(a,uint32(c)+208)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bm),i))
bn=int32(*_u16(a,uint32(b)+106))
*_f32(a,uint32(c)+212)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bn),i),h))
bo=int32(*_u16(a,uint32(b)+108))
*_f32(a,uint32(c)+216)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bo),i),i))
bp=int32(*_u16(a,uint32(b)+110))
*_f32(a,uint32(c)+220)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bp),i),j))
bq=int32(*_u16(a,uint32(b)+112))
*_f32(a,uint32(c)+224)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bq),j))
br=int32(*_u16(a,uint32(b)+114))
*_f32(a,uint32(c)+228)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(br),j),e))
bs=int32(*_u16(a,uint32(b)+116))
*_f32(a,uint32(c)+232)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bs),j),f))
bt=int32(*_u16(a,uint32(b)+118))
*_f32(a,uint32(c)+236)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bt),j),g))
bu=int32(*_u16(a,uint32(b)+120))
*_f32(a,uint32(c)+240)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bu),j))
bv=int32(*_u16(a,uint32(b)+122))
*_f32(a,uint32(c)+244)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bv),j),h))
bw=int32(*_u16(a,uint32(b)+124))
*_f32(a,uint32(c)+248)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bw),j),i))
bx=int32(*_u16(a,uint32(b)+126))
*_f32(a,uint32(c)+252)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bx),j),j))
k=2
l=Q
goto b
H:y=2
s=19429
*_i32(a,uint32(w+q<<(uint(y)%32)))=s
au= *_i32(a,uint32(n)+48)
if au==0{k=y
l=s
goto b
}
N=2
O=v+q<<(uint(N)%32)
av= *_i32(a,uint32(O))
if av==N{k=y
l=s
goto b
}
P= *_i32(a,uint32(n)+76)
if P==0{k=y
l=s
goto b
}
*_i32(a,uint32(O))=2
b=P
Q=s
goto d
w:d=19428
goto a
v:d=19427
goto a
u:d=19426
goto a
t:d=19425
goto a
s:d=19424
goto a
r:d=19423
goto a
q:d=19422
goto a
p:d=19421
goto a
o:ao= *_i32(a,uint32(l0)+72)
switch ao{case 0:d=19420
goto a
case 1:goto G
case 2:goto H
default:}
H= *_i32(a,uint32(l0))
*_i32(a,uint32(H)+20)=48
J=H
goto x
n:d=19419
goto a
m:d=19418
goto a
l:d=19417
goto a
k:d=19416
goto a
j:d=19415
goto a
y:return
C:k=C
l=d
goto b
D:k=C
l=d
goto b
}
func Fn30513(m*base.Module,l0 int32){a:=m.M
var C,ai,aj,ak,al,G,w,x,am,p,n,o,q,H,an,I int32
var J,ao,K,ap,aq,L,ar,N,as,y,z,s,at,O,P,au int32
var Q,b,R,c,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc int32
var bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs int32
var bt,bu,bv,bw,t,S,bx,d,T,D,by,E,U,bz,V,W int32
var X,bA,u,A,v,bB,Y,bC,Z,bD,bE,aa,ab,bF,ac,ad int32
var ae,bG,r,F,B,bH,bI,af,bJ,bK,ag,k,l,ah,bL,bM int32
var e,f,g,h,i,j float64
C=0
ai=m.G0
aj=m.G4
if ai-aj<65536{goto e
}
ak=m.G0
m.G0=ak-32
al= *_i32(a,uint32(l0)+36)
if 0<al{goto f
}
g:bM=m.G0
m.G0=bM+32
return
e:base.Wasm_trap_unreachable()
for{}
f:G= *_i32(a,uint32(l0)+448)
w=G+96
x=G+44
am= *_i32(a,uint32(l0)+216)
p=C
n=am
o=C
q=C
h:H= *_i32(a,uint32(n)+36)
switch H-1{case 0:d=19433
goto a
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
case 6:goto n
case 7:goto o
case 8:goto p
case 9:goto q
case 10:goto r
case 11:goto s
case 12:goto t
case 13:goto u
case 14:goto v
case 15:goto w
default:}
J= *_i32(a,uint32(l0))
*_i32(a,uint32(J)+24)=H
*_i32(a,uint32(J)+20)=7
ao= *_i32(a,uint32(l0))
K=ao
x:ap= *_i32(a,uint32(K))
m.T0[ap].(func(*base.Module,int32))(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto y
}
L=q<<2
*_i32(a,uint32(x+L))=o
ar= *_i32(a,uint32(n)+48)
if ar==0{k=p
l=o
goto b
}
N=L+w
as= *_i32(a,uint32(N))
if as==p{k=p
l=o
goto b
}
y= *_i32(a,uint32(n)+76)
if y==0{k=p
l=o
goto b
}
*_i32(a,uint32(N))=p
switch p-1{case 0:W=y
X=o
goto c
case 1:b=y
R=o
goto d
default:ad=y
ae=o
}
z:bG= *_i32(a,uint32(n)+80)
r=bG
F= -128
A:B=ad+F
bH=int32(*_u16(a,uint32(B+128)))
*_i32(a,uint32(r))=bH
bI=int32(*_u16(a,uint32(B+130)))
*_i32(a,uint32(r+4))=bI
af=8
bJ=int32(*_u16(a,uint32(B+132)))
*_i32(a,uint32(r+af))=bJ
bK=int32(*_u16(a,uint32(B+134)))
*_i32(a,uint32(r+12))=bK
ag=F+af
if ag!=0{r=r+16
F=ag
goto A
}
k=0
l=ae
b:ah=q+1
bL= *_i32(a,uint32(l0)+36)
if ah<bL{p=k
n=n+84
o=l
q=ah
goto h
}
goto g
B:ab=T+w
bF= *_i32(a,uint32(ab))
if bF==0{goto C
}
ac= *_i32(a,uint32(n)+76)
if ac==0{goto D
}
*_i32(a,uint32(ab))=0
ad=ac
ae=d
goto z
c:bA= *_i32(a,uint32(n)+80)
u=0
A=bA
E:v=1
bB=int32(*_i16(a,uint32(u)+uint32(_consts[115])))
Y=u+W
bC=int32(*_u16(a,uint32(Y)))
*_i32(a,uint32(A))=(bB*bC+v)>>(uint(v)%32)
Z=4
bD=int32(*_i16(a,uint32(u)+uint32(_consts[116])))
bE=int32(*_u16(a,uint32(Y+2)))
*_i32(a,uint32(A+Z))=(bD*bE+v)>>(uint(v)%32)
aa=u+Z
if aa!=128{u=aa
A=A+8
goto E
}
k=v
l=X
goto b
F:E=1
U=S+w
bz= *_i32(a,uint32(U))
if bz==E{k=E
l=t
goto b
}
V= *_i32(a,uint32(n)+76)
if V==0{k=E
l=t
goto b
}
*_i32(a,uint32(U))=1
W=V
X=t
goto c
a:T=q<<2
*_i32(a,uint32(x+T))=d
D=0
by= *_i32(a,uint32(n)+48)
if by!=0{goto B
}
k=D
l=d
goto b
i:d=19450
goto a
G:t=19449
S=q<<2
*_i32(a,uint32(x+S))=t
bx= *_i32(a,uint32(n)+48)
if bx!=0{goto F
}
k=1
l=t
goto b
d:c= *_i32(a,uint32(n)+80)
av=int32(*_u16(a,uint32(b)))
*_f32(a,uint32(c))=base.F32_convert_i32_u(av)
aw=int32(*_u16(a,uint32(b)+8))
*_f32(a,uint32(c)+16)=base.F32_convert_i32_u(aw)
ax=int32(*_u16(a,uint32(b)+2))
e=float64(1.387039845)
*_f32(a,uint32(c)+4)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(ax),e))
ay=int32(*_u16(a,uint32(b)+4))
f=float64(1.306562965)
*_f32(a,uint32(c)+8)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(ay),f))
az=int32(*_u16(a,uint32(b)+6))
g=float64(1.175875602)
*_f32(a,uint32(c)+12)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(az),g))
aA=int32(*_u16(a,uint32(b)+10))
h=float64(0.785694958)
*_f32(a,uint32(c)+20)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aA),h))
aB=int32(*_u16(a,uint32(b)+12))
i=float64(0.5411961)
*_f32(a,uint32(c)+24)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aB),i))
aC=int32(*_u16(a,uint32(b)+14))
j=float64(0.275899379)
*_f32(a,uint32(c)+28)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aC),j))
aD=int32(*_u16(a,uint32(b)+16))
*_f32(a,uint32(c)+32)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aD),e))
aE=int32(*_u16(a,uint32(b)+24))
*_f32(a,uint32(c)+48)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aE),e))
aF=int32(*_u16(a,uint32(b)+32))
*_f32(a,uint32(c)+64)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aF),f))
aG=int32(*_u16(a,uint32(b)+18))
*_f32(a,uint32(c)+36)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aG),e),e))
aH=int32(*_u16(a,uint32(b)+20))
*_f32(a,uint32(c)+40)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aH),e),f))
aI=int32(*_u16(a,uint32(b)+22))
*_f32(a,uint32(c)+44)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aI),e),g))
aJ=int32(*_u16(a,uint32(b)+26))
*_f32(a,uint32(c)+52)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aJ),e),h))
aK=int32(*_u16(a,uint32(b)+28))
*_f32(a,uint32(c)+56)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aK),e),i))
aL=int32(*_u16(a,uint32(b)+30))
*_f32(a,uint32(c)+60)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aL),e),j))
aM=int32(*_u16(a,uint32(b)+34))
*_f32(a,uint32(c)+68)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aM),f),e))
aN=int32(*_u16(a,uint32(b)+40))
*_f32(a,uint32(c)+80)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aN),f))
aO=int32(*_u16(a,uint32(b)+48))
*_f32(a,uint32(c)+96)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aO),g))
aP=int32(*_u16(a,uint32(b)+36))
*_f32(a,uint32(c)+72)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aP),f),f))
aQ=int32(*_u16(a,uint32(b)+38))
*_f32(a,uint32(c)+76)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aQ),f),g))
aR=int32(*_u16(a,uint32(b)+42))
*_f32(a,uint32(c)+84)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aR),f),h))
aS=int32(*_u16(a,uint32(b)+44))
*_f32(a,uint32(c)+88)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aS),f),i))
aT=int32(*_u16(a,uint32(b)+46))
*_f32(a,uint32(c)+92)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aT),f),j))
aU=int32(*_u16(a,uint32(b)+50))
*_f32(a,uint32(c)+100)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aU),g),e))
aV=int32(*_u16(a,uint32(b)+52))
*_f32(a,uint32(c)+104)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aV),g),f))
aW=int32(*_u16(a,uint32(b)+54))
*_f32(a,uint32(c)+108)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aW),g),g))
aX=int32(*_u16(a,uint32(b)+56))
*_f32(a,uint32(c)+112)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aX),g))
aY=int32(*_u16(a,uint32(b)+58))
*_f32(a,uint32(c)+116)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aY),g),h))
aZ=int32(*_u16(a,uint32(b)+60))
*_f32(a,uint32(c)+120)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aZ),g),i))
a0=int32(*_u16(a,uint32(b)+62))
*_f32(a,uint32(c)+124)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(a0),g),j))
a1=int32(*_u16(a,uint32(b)+64))
*_f32(a,uint32(c)+128)=base.F32_convert_i32_u(a1)
a2=int32(*_u16(a,uint32(b)+66))
*_f32(a,uint32(c)+132)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a2),e))
a3=int32(*_u16(a,uint32(b)+68))
*_f32(a,uint32(c)+136)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a3),f))
a4=int32(*_u16(a,uint32(b)+70))
*_f32(a,uint32(c)+140)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a4),g))
a5=int32(*_u16(a,uint32(b)+72))
*_f32(a,uint32(c)+144)=base.F32_convert_i32_u(a5)
a6=int32(*_u16(a,uint32(b)+74))
*_f32(a,uint32(c)+148)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a6),h))
a7=int32(*_u16(a,uint32(b)+76))
*_f32(a,uint32(c)+152)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a7),i))
a8=int32(*_u16(a,uint32(b)+78))
*_f32(a,uint32(c)+156)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a8),j))
a9=int32(*_u16(a,uint32(b)+80))
*_f32(a,uint32(c)+160)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a9),h))
ba=int32(*_u16(a,uint32(b)+82))
*_f32(a,uint32(c)+164)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(ba),h),e))
bb=int32(*_u16(a,uint32(b)+84))
*_f32(a,uint32(c)+168)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bb),h),f))
bc=int32(*_u16(a,uint32(b)+86))
*_f32(a,uint32(c)+172)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bc),h),g))
bd=int32(*_u16(a,uint32(b)+88))
*_f32(a,uint32(c)+176)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bd),h))
be=int32(*_u16(a,uint32(b)+90))
*_f32(a,uint32(c)+180)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(be),h),h))
bf=int32(*_u16(a,uint32(b)+92))
*_f32(a,uint32(c)+184)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bf),h),i))
bg=int32(*_u16(a,uint32(b)+94))
*_f32(a,uint32(c)+188)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bg),h),j))
bh=int32(*_u16(a,uint32(b)+96))
*_f32(a,uint32(c)+192)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bh),i))
bi=int32(*_u16(a,uint32(b)+98))
*_f32(a,uint32(c)+196)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bi),i),e))
bj=int32(*_u16(a,uint32(b)+100))
*_f32(a,uint32(c)+200)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bj),i),f))
bk=int32(*_u16(a,uint32(b)+102))
*_f32(a,uint32(c)+204)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bk),i),g))
bl=int32(*_u16(a,uint32(b)+104))
*_f32(a,uint32(c)+208)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bl),i))
bm=int32(*_u16(a,uint32(b)+106))
*_f32(a,uint32(c)+212)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bm),i),h))
bn=int32(*_u16(a,uint32(b)+108))
*_f32(a,uint32(c)+216)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bn),i),i))
bo=int32(*_u16(a,uint32(b)+110))
*_f32(a,uint32(c)+220)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bo),i),j))
bp=int32(*_u16(a,uint32(b)+112))
*_f32(a,uint32(c)+224)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bp),j))
bq=int32(*_u16(a,uint32(b)+114))
*_f32(a,uint32(c)+228)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bq),j),e))
br=int32(*_u16(a,uint32(b)+116))
*_f32(a,uint32(c)+232)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(br),j),f))
bs=int32(*_u16(a,uint32(b)+118))
*_f32(a,uint32(c)+236)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bs),j),g))
bt=int32(*_u16(a,uint32(b)+120))
*_f32(a,uint32(c)+240)=base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bt),j))
bu=int32(*_u16(a,uint32(b)+122))
*_f32(a,uint32(c)+244)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bu),j),h))
bv=int32(*_u16(a,uint32(b)+124))
*_f32(a,uint32(c)+248)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bv),j),i))
bw=int32(*_u16(a,uint32(b)+126))
*_f32(a,uint32(c)+252)=base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bw),j),j))
k=2
l=R
goto b
H:z=2
s=19448
*_i32(a,uint32(x+q<<(uint(z)%32)))=s
at= *_i32(a,uint32(n)+48)
if at==0{k=z
l=s
goto b
}
O=2
P=w+q<<(uint(O)%32)
au= *_i32(a,uint32(P))
if au==O{k=z
l=s
goto b
}
Q= *_i32(a,uint32(n)+76)
if Q==0{k=z
l=s
goto b
}
*_i32(a,uint32(P))=2
b=Q
R=s
goto d
w:d=19447
goto a
v:d=19446
goto a
u:d=19445
goto a
t:d=19444
goto a
s:d=19443
goto a
r:d=19442
goto a
q:d=19441
goto a
p:d=19440
goto a
o:an= *_i32(a,uint32(l0)+72)
switch an{case 0:d=19439
goto a
case 1:goto G
case 2:goto H
default:}
I= *_i32(a,uint32(l0))
*_i32(a,uint32(I)+20)=48
K=I
goto x
n:d=19438
goto a
m:d=19437
goto a
l:d=19436
goto a
k:d=19435
goto a
j:d=19434
goto a
y:return
C:k=D
l=d
goto b
D:k=D
l=d
goto b
}
func Fn32472(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aH,b,z,aI,c,aJ,e,A,B,C,aK,Y,o,p,D,q int32
var E,F,Z,h,r,s,t,aL,aa,ab,ac,ad,i,ae,G,af int32
var ag,aM,ah,l,j,aN,ai,aj,f,aO,g,aP,aQ,aR,ak,al int32
var am,aS,k,H,I,J,K,aT,d,L,an,ao,N,ap,aU,u int32
var O,aq,n,ar,aV,aW,as,P,Q,v,aX,aY,at,R,au,S int32
var w,aZ,x,av,T,U,a0,V,aw,ax,W,ay,az,aA,aB,X int32
var aC,aD,a1,a2 int32
var a3,aE,aF,aG int64
var y float64
aH=m.G0
b=aH-80
m.G0=b
z= -1
*_i32(a,uint32(l1)+24)=z
aI= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+20)=aI
c= *_i32(a,uint32(l1))
aJ= *_i32(a,uint32(l1)+8)
if aJ<=c{ao=z
goto i
}
e=l1+12
A=c
B=z
C= -1
l: *_i32(a,uint32(l1))=A+1
aK= *_i32(a,uint32(l1)+4)
Y=int32(*_i8(a,uint32(aK+A)))
o= *_i32(a,uint32(e)+8)
if o==0{goto m
}
p=o+1
D=int32(uint32(Y)>>23)&256+Y
q=int32(*_u8(a,uint32(o)))
E= *_i32(a,uint32(e)+12)
if 0<=E{goto n
}
if 16<=uint32(q){goto o
}
af=q
ag=p
p:aM=Fn34231(m,e,ag,af,D)
a=m.M
j=aM
c:switch j{case 0:d=B
L=C
goto j
case 1:goto q
default:}
ai= *_i32(a,uint32(l1)+20)
aj=1
f=ai+aj
aO=int32(*_u8(a,uint32(ai)))
g=int32(uint32(aO)>>(uint(aj)%32))
if g<=80{goto r
}
if uint32(g)<=107{goto s
}
if uint32(g)<=125{goto t
}
ak=int32(*_u8(a,uint32(f)+2))
al=int32(*_u8(a,uint32(f)+1))
am=int32(*_u8(a,uint32(f)))
if g==126{goto u
}
aS=int32(*_u8(a,uint32(f)+3))
k=aS|(al<<16|am<<24|ak<<8)
d:H= *_i32(a,uint32(l1))
if j==2{d=k
L=H
goto j
}
I=H
J=k
K=H
v:aT= *_i32(a,uint32(l1)+8)
if I<aT{A=I
B=J
C=K
goto l
}
d=J
L=K
j:if d<0{ao=d
goto i
}
*_i32(a,uint32(l1))=L
*_i64(a,uint32(l0))=base.I64_extend_i32_u(d)
if uint32(d)<128{goto w
}
if uint32(d)<192{goto x
}
if uint32(d)<256{goto y
}
if uint32(d)<512{goto z
}
if uint32(d)<51200{goto A
}
an=7
B: *_i32(a,uint32(l0)+8)=an
a:m.G0=b+80
return
i:N=b+28
ap=9510599
*_i32(a,uint32(N))=ap
aU=Fn37997(m,ap)
a=m.M
*_i32(a,uint32(N)+4)=aU
a3= *_i64(a,uint32(N))
*_i64(a,uint32(b)+8)=a3
u=l1+4
O= *_i32(a,uint32(u)+4)
aq=b+8
n= *_i32(a,uint32(aq)+4)
if O|n==0{S=0
goto f
}
ar= -1
if O<=c{S=ar
goto f
}
aV= *_i32(a,uint32(u))
aW= *_i32(a,uint32(aq))
as=c
P=c+n
Q=aV+c
C:if n<=0{w=c
goto k
}
v=0
D:aX=int32(*_u8(a,uint32(v+Q)))
aY=int32(*_u8(a,uint32(v+aW)))
if aX!=aY{goto E
}
at=v+1
if n!=at{v=at
goto D
}
w=P-n
k:if w== -1{goto F
}
x=w
G:if x<=c{goto H
}
T=b+16
U=x-c
a0= *_i32(a,uint32(u))
V= *_i32(a,uint32(u)+4)
if c<V{goto I
}
aw=V
J:ax=0
if ax<=c{goto K
}
W=ax
L: *_i32(a,uint32(T))=a0+W
ay=V-W
if U<ay{goto M
}
az=ay
N:aA=0
if aA<=U{goto O
}
aB=aA
P: *_i32(a,uint32(T)+4)=aB
*_i32(a,uint32(l1))=x
X=0
*_i32(a,uint32(l0)+8)=X
aE= *_i64(a,uint32(T))
aF=0
*_i64(a,uint32(b)+48)=aF
*_i32(a,uint32(b)+40)=X
*_i64(a,uint32(b)+56)=aF
*_u16(a,uint32(b)+72)=uint16(X)
aC=9844351
*_i32(a,uint32(b)+68)=aC
*_i32(a,uint32(b)+64)=aC
aD=base.I32_wrap_i64(int64(uint64(aE)>>32))
y=Fn32386(m,b+40,base.I32_wrap_i64(aE),aD,b+36)
a=m.M
a1= *_i32(a,uint32(b)+36)
if a1!=aD{goto e
}
if base.F64_gt(y,float64(9.223372036854776e+18))!=0{goto e
}
if base.F64_lt(y,float64(1))!=0{goto e
}
a2= *_i32(a,uint32(l2))
if 0<a2{goto e
}
aG=base.I64_trunc_sat_f64_u(y)
if base.F64_gt(base.F64_abs(base.F64_sub(y,base.F64_convert_i64_u(aG))),float64(1e-09))==0{goto Q
}
e: *_i32(a,uint32(l2))=1
goto a
q:aN= *_i32(a,uint32(l1))
I=aN
J=B
K=C
goto v
m:j=0
goto c
b:j=l
goto c
g:ah=0
*_i32(a,uint32(e)+8)=ah
l=ah
goto b
n:if q!=D{goto g
}
*_i32(a,uint32(e)+8)=p
F=1
*_i32(a,uint32(e)+12)=E-F
if E!=0{l=F
goto b
}
Z=int32(*_u8(a,uint32(p)))
if uint32(Z)<32{l=F
goto b
}
j=Z&1^3
goto c
o:h=q
r=o
s=p
R:t=h&255
if uint32(t)<=31{goto S
}
if h&1!=0{goto g
}
if uint32(t)<162{i=s
goto h
}
if uint32(t)<=215{i=r+2
goto h
}
if uint32(t)<=251{i=r+3
goto h
}
ad=1
i=s+int32(uint32(h)>>(uint(ad)%32))&ad+3
h:ae=i+1
G=int32(*_u8(a,uint32(i)))
if 16<=uint32(G){h=G
r=i
s=ae
goto R
}
af=G
ag=ae
goto p
S:aL=int32(*_u8(a,uint32(s)))
if D!=aL{goto g
}
aa=r+2
*_i32(a,uint32(e)+8)=aa
*_i32(a,uint32(e)+12)=h-17
ab=1
if h&255!=16{l=ab
goto b
}
ac=int32(*_u8(a,uint32(aa)))
if uint32(ac)<32{l=ab
goto b
}
j=ac&1^3
goto c
r:k=g-16
goto d
s:aP=int32(*_u8(a,uint32(f)))
k=aP|g<<8-20736
goto d
t:aQ=int32(*_u8(a,uint32(f)+1))
aR=int32(*_u8(a,uint32(f)))
k=aQ|(g<<16|aR<<8)-7077888
goto d
u:k=al<<8|am<<16|ak
goto d
w: *_i32(a,uint32(l0)+8)=1
goto a
x: *_i32(a,uint32(l0)+8)=2
goto a
y: *_i32(a,uint32(l0)+8)=3
goto a
z: *_i32(a,uint32(l0)+8)=4
goto a
A:an=5
goto B
f:w=S
goto k
T:S=ar
goto f
E:R=1
au=as+R
if au<O{as=au
P=P+R
Q=Q+R
goto C
}
goto T
F:aZ= *_i32(a,uint32(l1)+8)
x=aZ
goto G
H:av=1
*_i32(a,uint32(l0)+8)=av
*_i32(a,uint32(l2))=av
*_i64(a,uint32(l0))=base.I64_extend_i32_s(ao)
goto a
I:aw=c
goto J
K:W=aw
goto L
M:az=U
goto N
O:aB=az
goto P
Q: *_i32(a,uint32(l0)+8)=6
*_i64(a,uint32(l0))=aG
goto a
}
func Fn34258(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aM int64
var aN,aO,cH,cI,aP,cJ,cK,cL,cM,aQ,f,cN,cO,cP,cQ,cR int32
var cS,cT,cU,aR,aS,cV,cW,cX,cY,ac,cZ,c0,c1,x,c2,c3 int32
var aT,c4,c5,c6,c7,c8,aU,j,aV,g,c9,t,aW,B,aX,da int32
var aY,aZ,a0,c,k,l,a1,a2,db,ad,ae,dc,af,q,a3,y int32
var a4,C,dd,a5,a6,a7,a8,n,D,E,de,ag,ah,df,ai,a9 int32
var h,ba,bb,bc,r,aj,dg,dh,di,dj,ak,bd,dk,be,bf,dl int32
var dm,al,am,bg,an,dn,bh,bi,bj,F,ao,ap,bk,do,bl,bm int32
var dp,dq,aq,z,dr,ds,dt,du,ar,dv,dw,dx,dy,bn,G,bo int32
var e,dz,as,H,dA,b,dB,at,dC,dD,dE,bp,I,au,dF,dG int32
var dH,bq,av,dI,dJ,dK,dL,dM,dN,br,bs,dO,J,s,dP,u int32
var dQ,aw,dR,K,dS,bt,bu,dT,dU,dV,bv,dW,bw,bx,by,bz int32
var bA,dX,bB,L,ax,dY,bC,N,bD,dZ,bE,d0,d1,d2,d3,bF int32
var bG,bH,bI,bJ,d4,bK,O,ay,d5,bL,P,bM,d6,Q,d7,d8 int32
var bN,d9,ea,eb,ec,bO,ed,bP,ee,bQ,az,ef,aA,bR,bS,eg int32
var bT,eh,ei,bU,ej,aB,ek,el,em,en,aC,eo,ep,eq,er,bV int32
var bW,bX,bY,bZ,es,b0,R,aD,et,b1,S,eu,ev,ew,ex,b2 int32
var b3,b4,b5,b6,ey,b7,T,aE,ez,b8,U,eA,eB,V,eC,eD int32
var v,b9,ca,aF,eE,w,cb,W,cc,eF,cd,ce,cf,d,o,p int32
var cg,ch,ci,cj,ck,cl,eG,cm,X,aG,eH,cn,Y,co,eI,cp int32
var eJ,eK,cq,cr,cs,ct,cu,eL,cv,Z,aH,eM,cw,aa,i,cx int32
var eN,A,cy,eO,ab,cz,eP,eQ,cA,eR,cB,cC,aI,eS,eT,cD int32
var eU,cE,aJ,eV,eW,cF,eX,eY,aK,cG,aL int32
_,_,_,_,_,_,_,_,_,_,_,_,_=cP,dl,dp,dU,eb,el,ep,eu,ew,eA,eJ,eS,eV
aM=0
*_i64(a,uint32(l0)+72)=aM
aN=2
*_u16(a,uint32(l0)+8)=uint16(aN)
*_i64(a,uint32(l0)+80)=aM
*_i32(a,uint32(l0)+88)=0
*_u16(a,uint32(l0)+96)=uint16(aN)
aO=26254004
*_i32(a,uint32(l0)+4)=aO
*_i32(a,uint32(l0))=25895684
*_i32(a,uint32(l0)+92)=aO
cH=Fn34497(m,l2)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
*_i32(a,uint32(l0)+156)=cH
aP=Fn34499(m,l2)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
*_i32(a,uint32(l0)+160)=aP
cK= *_i32(a,uint32(l2))
if 0<cK{aL=l0
goto k
}
cL=Fn34558(m,aP,l2)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL==0{aL=l0
goto k
}
aQ= *_i32(a,uint32(l0)+156)
f=l0+4
cN= *_i32(a,uint32(aQ))
cO= *_i32(a,uint32(cN)+12)
cP=m.T0[cO].(func(*base.Module,int32,int32,int32,int32)int32)(m,aQ,l1,f,l2)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR= *_i32(a,uint32(l2))
if cR<=0{goto w
}
cG=l0
x:aL=cG
k:return aL
a:return 0
w:cS=0
*_u8(a,uint32(l0)+68)=uint8(cS)
Fn34259(m,l0)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU= *_i32(a,uint32(l1)+8)
aR=int32(*_i16(a,uint32(l1)+4))
if aR<0{goto y
}
aS=aR>>5
z:if aS==0{goto A
}
c8= *_i32(a,uint32(l0)+12)
aU=int32(*_i16(a,uint32(l0)+8))
if aU<0{goto B
}
j=aU>>5
C:if 67108863<uint32(j){goto D
}
aV=j<<6|4
E:g=Fn34278(m,aV)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if g!=0{goto F
}
*_i32(a,uint32(l2))=7
f:Fn34259(m,l0)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
aK=l0
l:cG=aK
goto x
y:aS=cU
goto z
A:cV=Fn34278(m,4)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
*_i32(a,uint32(l0)+72)=cV
cX=Fn34278(m,4)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
*_i32(a,uint32(l0)+76)=1
*_i32(a,uint32(l0)+80)=cX
ac=Fn34278(m,4)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
*_i32(a,uint32(l0)+88)=1
*_i32(a,uint32(l0)+84)=ac
c0= *_i32(a,uint32(l0)+72)
if c0==0{goto m
}
if ac==0{goto m
}
c1= *_i32(a,uint32(l0)+80)
if c1!=0{goto G
}
m: *_i32(a,uint32(l2))=7
goto f
G: *_i32(a,uint32(ac))=0
x=Fn34278(m,68)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if x==0{*_i32(a,uint32(l2))=7
c6= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(c6))=0
c7= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(c7))=1
goto f
}
c3=2
*_u16(a,uint32(x)+8)=uint16(c3)
aT=1
*_i32(a,uint32(x))=aT
*_i32(a,uint32(x)+4)=26254004
c4= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(c4))=aT
c5= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(c5))=x+4
aK=l0
goto l
B:j=c8
goto C
D:aV= -1
goto E
F: *_i32(a,uint32(g))=j
t=g+4
if j==0{goto n
}
aW=j&7
if aW!=0{goto H
}
a0=t
I:if uint32((j-1)&67108863)<7{goto n
}
c=a0
J:k=2
*_u16(a,uint32(c+452))=uint16(k)
l=26254004
*_i32(a,uint32(c+448))=l
*_u16(a,uint32(c+388))=uint16(k)
*_i32(a,uint32(c+384))=l
*_u16(a,uint32(c+324))=uint16(k)
*_i32(a,uint32(c+320))=l
*_u16(a,uint32(c+260))=uint16(k)
*_i32(a,uint32(c+256))=l
*_u16(a,uint32(c+196))=uint16(k)
*_i32(a,uint32(c+192))=l
*_u16(a,uint32(c+132))=uint16(k)
*_i32(a,uint32(c+128))=l
*_u16(a,uint32(c+68))=uint16(k)
*_i32(a,uint32(c- -64))=l
*_u16(a,uint32(c+4))=uint16(k)
*_i32(a,uint32(c))=l
a1=c+512
if a1!=t+j<<6{c=a1
goto J
}
n:a2=0
db= *_i32(a,uint32(f)+8)
ad=int32(*_i16(a,uint32(f)+4))
if ad<a2{goto K
}
ae=ad>>5
L:if uint32(ae)<=uint32(a2){y=65535
goto d
}
dc= *_i32(a,uint32(f)+16)
if ad&2!=0{goto M
}
af=dc
N:q=int32(*_u16(a,uint32(af+0)))
if q&63488!=55296{y=q
goto d
}
if q&1024==0{goto O
}
y=q
d:a4=y
P:if uint32(a4)<65536{goto Q
}
C=2
R:dd= *_i32(a,uint32(l0)+12)
a5=int32(*_i16(a,uint32(l0)+8))
if a5<0{goto S
}
a6=a5>>5
T:if a6<=C{goto U
}
a8=0
n=C
D=a8
E=a8
V:de= *_i32(a,uint32(f)+8)
ag=int32(*_i16(a,uint32(f)+4))
if ag<0{goto W
}
ah=ag>>5
X:if uint32(ah)<=uint32(n){r=65535
goto c
}
df= *_i32(a,uint32(f)+16)
if ag&2!=0{goto Y
}
ai=df
Z:a9=ai+n<<1
h=int32(*_u16(a,uint32(a9)))
if h&63488!=55296{r=h
goto c
}
if h&1024==0{goto aa
}
if n<=0{r=h
goto c
}
bc=int32(*_u16(a,uint32(a9-2)))
if bc&64512!=55296{r=h
goto c
}
r=h+bc<<10-56613888
c:aj=r
ab:dg= *_i32(a,uint32(l0)+160)
dh= *_i32(a,uint32(dg)+52)
di= *_i32(a,uint32(dh)+4)
dj=Fn35193(m,di,aj)
a=m.M
if int32(uint32(dj^-1)>>31)!=0{goto ac
}
al=D
am=E
ad:if uint32(aj)<65536{goto ae
}
bg=2
af:an=bg+n
dn= *_i32(a,uint32(l0)+12)
bh=int32(*_i16(a,uint32(l0)+8))
if bh<0{goto ag
}
bi=bh>>5
ah:if an<bi{n=an
D=al
E=am
goto V
}
bj=an
F=al
ao=am
ai:ap=t+F<<6
bk=0
do= *_i32(a,uint32(ap)+8)
bl=int32(*_i16(a,uint32(ap)+4))
if bl<bk{goto aj
}
bm=bl>>5
ak:dp=Fn35558(m,ap,bk,bm,f,ao,bj-ao)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
aq=F+1
z=aq<<2
dr=Fn34278(m,z)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
*_i32(a,uint32(l0)+76)=aq
*_i32(a,uint32(l0)+72)=dr
dt=Fn34278(m,z)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
*_i32(a,uint32(l0)+80)=dt
ar=Fn34278(m,z)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
*_i32(a,uint32(l0)+88)=aq
*_i32(a,uint32(l0)+84)=ar
dw= *_i32(a,uint32(l0)+72)
if dw==0{goto g
}
dx= *_i32(a,uint32(l0)+80)
if dx==0{goto g
}
if ar==0{goto g
}
if F<0{goto o
}
if z==0{goto o
}
base.MemoryFill(m,ar,int32(0),z)
o:dy= *_i32(a,uint32(l0)+76)
if 0<dy{goto al
}
cB=l0
am:cC= *_i32(a,uint32(g))
if cC!=0{goto an
}
ao:Fn33742(m,g)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
aK=cB
goto l
H:B=t
aX=aW
ap:da=2
*_u16(a,uint32(B+4))=uint16(da)
*_i32(a,uint32(B))=26254004
aY=B- -64
aZ=aX-1
if aZ!=0{B=aY
aX=aZ
goto ap
}
a0=aY
goto I
K:ae=db
goto L
M:af=l0+10
goto N
O:if 1==ae{y=q
goto d
}
a3=int32(*_u16(a,uint32(af+2)))
if a3&64512!=56320{y=q
goto d
}
a4=q<<10+a3-56613888
goto P
Q:C=1
goto R
S:a6=dd
goto T
U:a7=0
bj=C
F=a7
ao=a7
goto ai
W:ah=de
goto X
Y:ai=l0+10
goto Z
aa:ba=n+1
if ba==ah{r=h
goto c
}
bb=int32(*_u16(a,uint32(ai+ba<<1)))
if bb&64512!=56320{r=h
goto c
}
aj=h<<10+bb-56613888
goto ab
ac:ak=t+D<<6
bd=0
dk= *_i32(a,uint32(ak)+8)
be=int32(*_i16(a,uint32(ak)+4))
if be<bd{goto aq
}
bf=be>>5
ar:dl=Fn35558(m,ak,bd,bf,f,E,n-E)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
al=D+1
am=n
goto ad
aq:bf=dk
goto ar
ae:bg=1
goto af
ag:bi=dn
goto ah
aj:bm=do
goto ak
g: *_i32(a,uint32(l2))=7
cE= *_i32(a,uint32(g))
if cE!=0{goto as
}
p:Fn33742(m,g)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
goto f
al:bn=0
G=bn
bo=bn
e=t
at:dz= *_i32(a,uint32(l0)+80)
as=dz+G
H=0
dA=m.G0
b=dA-896
m.G0=b
*_i32(a,uint32(b)+840)=H
dB= *_i32(a,uint32(l2))
if H<dB{ab=H
goto h
}
at=b+844
Fn35243(m,at,20637,20638,0,l2)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
dD= *_i32(a,uint32(l2))
if 0<dD{ab=H
goto h
}
*_i32(a,uint32(b)+840)=at
*_i32(a,uint32(at)+16)=20621
dE= *_i32(a,uint32(l2))
bp=0
*_i32(a,uint32(b)+784)=bp
if dE<=bp{goto au
}
av:A=0
i:cy= *_i32(a,uint32(b)+784)
if cy==0{ab=A
goto h
}
Fn35245(m,cy)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
ab=A
h:cz= *_i32(a,uint32(b)+840)
if cz!=0{goto aw
}
ax:m.G0=b+896
eQ= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(eQ+G))=ab
cA=bo+1
eR= *_i32(a,uint32(l0)+76)
if cA<eR{G=G+4
bo=cA
e=e- -64
goto at
}
cB=l0
goto am
ay: *_i32(a,uint32(b)+784)=au
*_i32(a,uint32(au)+16)=20621
dH= *_i32(a,uint32(l2))
bq=0
*_i32(a,uint32(b)+728)=bq
if bq<dH{A=I
goto i
}
av=b+732
Fn35243(m,av,20637,20638,0,l2)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
dJ= *_i32(a,uint32(l2))
if 0<dJ{i=I
goto b
}
*_i32(a,uint32(b)+728)=av
*_i32(a,uint32(av)+16)=20621
dK= *_i32(a,uint32(l2))
if 0<dK{i=I
goto b
}
dL= *_i32(a,uint32(b)+840)
*_i32(a,uint32(dL)+20)=20621
dM= *_i32(a,uint32(b)+784)
*_i32(a,uint32(dM)+20)=20621
dN= *_i32(a,uint32(b)+728)
*_i32(a,uint32(dN)+20)=20621
*_i32(a,uint32(b)+204)=b+208
br=b+204
bs=256
dO= *_i32(a,uint32(e)+8)
J=int32(*_i16(a,uint32(e)+4))
if J<0{goto az
}
s=J>>5
aA:dP= *_i32(a,uint32(l2))
if dP<=0{goto aB
}
bt=s
aC:bu=bt
aD:dT= *_i32(a,uint32(b)+204)
*_i32(a,uint32(b))=dT
dU=Fn34263(m,l0,b+728,b+208,bu,l2)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
bv=0
dW= *_i32(a,uint32(l2))
if bv<dW{i=bv
goto b
}
*_i32(a,uint32(b)+200)= -1
bw= *_i32(a,uint32(b)+728)
bx=b+200
by= *_i32(a,uint32(bx))
bz=by+1
bA= *_i32(a,uint32(bw)+28)
if bA<=bz{goto aE
}
dX= *_i32(a,uint32(bw))
bB=12
L=dX+by*bB+bB
ax=bz
aF:dY= *_i32(a,uint32(L))
if 0<=dY{goto aG
}
bC=ax+1
if bC<bA{L=L+12
ax=bC
goto aF
}
N=0
q:if N!=0{goto aH
}
aI:V=0
eC= *_i32(a,uint32(l2))
if V<eC{i=V
goto b
}
eD= *_i32(a,uint32(b)+840)
v= *_i32(a,uint32(eD)+24)
if v==0{goto aJ
}
b9=v<<6
if 67108863<uint32(v){goto aK
}
ca=b9|4
aL:aF=Fn34278(m,ca)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
if aF==0{goto aM
}
*_i32(a,uint32(aF))=v
w=aF+4
cb=v&7
if cb!=0{goto aN
}
cf=w
aO:if 7<=uint32((v-1)&67108863){goto aP
}
aQ: *_i32(a,uint32(as))=0
*_i32(a,uint32(b)+200)= -1
ch= *_i32(a,uint32(b)+840)
ci=b+200
cj= *_i32(a,uint32(ci))
ck=cj+1
cl= *_i32(a,uint32(ch)+28)
if cl<=ck{goto aR
}
eG= *_i32(a,uint32(ch))
cm=12
X=eG+cj*cm+cm
aG=ck
aS:eH= *_i32(a,uint32(X))
if 0<=eH{goto aT
}
cn=aG+1
if cn<cl{X=X+12
aG=cn
goto aS
}
Y=0
r:if Y==0{i=w
goto b
}
co=Y
aU:eI= *_i32(a,uint32(co)+4)
cp= *_i32(a,uint32(as))
*_i32(a,uint32(as))=cp+1
eJ=Fn35527(m,w+cp<<6,eI)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
cq= *_i32(a,uint32(b)+840)
cr=b+200
cs= *_i32(a,uint32(cr))
ct=cs+1
cu= *_i32(a,uint32(cq)+28)
if cu<=ct{goto aV
}
eL= *_i32(a,uint32(cq))
cv=12
Z=eL+cs*cv+cv
aH=ct
aW:eM= *_i32(a,uint32(Z))
if 0<=eM{goto aX
}
cw=aH+1
if cw<cu{Z=Z+12
aH=cw
goto aW
}
aa=0
s:if aa!=0{co=aa
goto aU
}
i=w
b:cx= *_i32(a,uint32(b)+728)
if cx==0{A=i
goto i
}
Fn35245(m,cx)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
A=i
goto i
au:I=0
au=b+788
Fn35243(m,au,20637,20638,I,l2)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG= *_i32(a,uint32(l2))
if dG<=0{goto ay
}
goto av
az:s=dO
goto aA
aB:if J&1!=0{goto aY
}
u= *_i32(a,uint32(br))
if u!=0{goto aZ
}
aY: *_i32(a,uint32(l2))=1
bu=s
goto aD
aZ:if s<=0{K=u
goto j
}
if bs<s{K=u
goto j
}
dQ= *_i32(a,uint32(e)+16)
if J&2!=0{goto a0
}
aw=dQ
a1:if aw==u{K=u
goto j
}
Fn35776(m,u,aw,s)
a=m.M
dR= *_i32(a,uint32(br))
K=dR
j:dS=Fn35780(m,K,bs,s,l2)
a=m.M
bt=dS
goto aC
a0:aw=e+6
goto a1
aE:N=0
goto q
aG: *_i32(a,uint32(bx))=ax
N=L
goto q
aH:bD=N
a2:dZ= *_i32(a,uint32(bD)+4)
bE=Fn35514(m,b+136,dZ)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
d1= *_i32(a,uint32(b)+784)
Fn35260(m,d1)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
Fn34264(m,bE,1,b+784,l2,0)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
*_i32(a,uint32(b)+132)= -1
bF= *_i32(a,uint32(b)+784)
bG=b+132
bH= *_i32(a,uint32(bG))
bI=bH+1
bJ= *_i32(a,uint32(bF)+28)
if bJ<=bI{goto a3
}
d4= *_i32(a,uint32(bF))
bK=12
O=d4+bH*bK+bK
ay=bI
a4:d5= *_i32(a,uint32(O))
if 0<=d5{goto a5
}
bL=ay+1
if bL<bJ{O=O+12
ay=bL
goto a4
}
P=0
t:if P!=0{goto a6
}
a7:b2= *_i32(a,uint32(b)+728)
b3=b+200
b4= *_i32(a,uint32(b3))
b5=b4+1
b6= *_i32(a,uint32(b2)+28)
if b6<=b5{goto a8
}
ey= *_i32(a,uint32(b2))
b7=12
T=ey+b4*b7+b7
aE=b5
a9:ez= *_i32(a,uint32(T))
if 0<=ez{goto ba
}
b8=aE+1
if b8<b6{T=T+12
aE=b8
goto a9
}
U=0
u:eA=Fn35521(m,bE)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
if U!=0{bD=U
goto a2
}
goto aI
a3:P=0
goto t
a5: *_i32(a,uint32(bG))=ay
P=O
goto t
a6:bM=P
bb:d6= *_i32(a,uint32(bM)+4)
Q=Fn35514(m,b+68,d6)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
*_i32(a,uint32(b)+4)=26254004
d8=2
*_u16(a,uint32(b)+8)=uint16(d8)
bN= *_i32(a,uint32(l0)+156)
d9= *_i32(a,uint32(bN))
ea= *_i32(a,uint32(d9)+12)
eb=m.T0[ea].(func(*base.Module,int32,int32,int32,int32)int32)(m,bN,Q,b+4,l2)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
bO=int32(*_u16(a,uint32(b)+8))
if bO&1!=0{goto bc
}
bP=int32(*_u16(a,uint32(e)+4))
if bP&1!=0{goto e
}
ee= *_i32(a,uint32(b)+12)
bQ=base.I32_extend16_s(bO)
if bQ<0{goto bd
}
az=bQ>>5
be:ef= *_i32(a,uint32(e)+8)
aA=base.I32_extend16_s(bP)
if aA<0{goto bf
}
bR=aA>>5
bg:if az!=bR{goto e
}
bS=b+4
eg= *_i32(a,uint32(e)+16)
if aA&2!=0{goto bh
}
bT=eg
bi:eh= *_i32(a,uint32(bS)+16)
ei=int32(*_u16(a,uint32(bS)+4))
if ei&2!=0{goto bj
}
bU=eh
bk:ej=Fn37983(m,bU,bT,az<<1)
a=m.M
if base.B2i32(ej==0)==0{goto e
}
bl:aB=Fn34278(m,64)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
if aB!=0{goto bm
}
bn:en= *_i32(a,uint32(b)+840)
aC=Fn34278(m,64)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if aC!=0{goto bo
}
bp:Fn35252(m,en,aC,aB,l2)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
e:bV= *_i32(a,uint32(b)+784)
bW=b+132
bX= *_i32(a,uint32(bW))
bY=bX+1
bZ= *_i32(a,uint32(bV)+28)
if bZ<=bY{goto bq
}
es= *_i32(a,uint32(bV))
b0=12
R=es+bX*b0+b0
aD=bY
br:et= *_i32(a,uint32(R))
if 0<=et{goto bs
}
b1=aD+1
if b1<bZ{R=R+12
aD=b1
goto br
}
S=0
v:eu=Fn35521(m,b+4)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
ew=Fn35521(m,Q)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
if S!=0{bM=S
goto bb
}
goto a7
bc:ed=int32(*_u16(a,uint32(e)+4))
if ed&1!=0{goto bl
}
goto e
bd:az=ee
goto be
bf:bR=ef
goto bg
bh:bT=e+6
goto bi
bj:bU=b+10
goto bk
bm:el=Fn35514(m,aB,Q)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
goto bn
bo:ep=Fn35514(m,aC,Q)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
goto bp
bq:S=0
goto v
bs: *_i32(a,uint32(bW))=aD
S=R
goto v
a8:U=0
goto u
ba: *_i32(a,uint32(b3))=aE
U=T
goto u
aJ: *_i32(a,uint32(l2))=1
i=V
goto b
aK:ca= -1
goto aL
aM: *_i32(a,uint32(l2))=7
i=V
goto b
aN:W=w
cc=cb
bt:eF=2
*_u16(a,uint32(W+4))=uint16(eF)
*_i32(a,uint32(W))=26254004
cd=W- -64
ce=cc-1
if ce!=0{W=cd
cc=ce
goto bt
}
cf=cd
goto aO
aP:d=cf
bu:o=2
*_u16(a,uint32(d+452))=uint16(o)
p=26254004
*_i32(a,uint32(d+448))=p
*_u16(a,uint32(d+388))=uint16(o)
*_i32(a,uint32(d+384))=p
*_u16(a,uint32(d+324))=uint16(o)
*_i32(a,uint32(d+320))=p
*_u16(a,uint32(d+260))=uint16(o)
*_i32(a,uint32(d+256))=p
*_u16(a,uint32(d+196))=uint16(o)
*_i32(a,uint32(d+192))=p
*_u16(a,uint32(d+132))=uint16(o)
*_i32(a,uint32(d+128))=p
*_u16(a,uint32(d+68))=uint16(o)
*_i32(a,uint32(d- -64))=p
*_u16(a,uint32(d+4))=uint16(o)
*_i32(a,uint32(d))=p
cg=d+512
if cg!=b9+w{d=cg
goto bu
}
goto aQ
aR:Y=0
goto r
aT: *_i32(a,uint32(ci))=aG
Y=X
goto r
aV:aa=0
goto s
aX: *_i32(a,uint32(cr))=aH
aa=Z
goto s
aw:Fn35245(m,cz)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
goto ax
an:aI=cC<<6
bv:eS=Fn35521(m,aI+(g-60))
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
cD=aI+ -64
if cD!=0{aI=cD
goto bv
}
goto ao
as:aJ=cE<<6
bw:eV=Fn35521(m,aJ+(g-60))
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
cF=aJ+ -64
if cF!=0{aJ=cF
goto bw
}
goto p
goto p
}
func Fn35181(m*base.Module,l0 int32,l1 int32){a:=m.M
var aQ,cM,U,cN,n,cO,e,o,aR,cP,cQ,aS,bx,by,bz,aG int32
var aH,aI,ar,N,b,O,f,P,c,Q,i,R,k,Z,K,as int32
var g,aa,d,at,h,au,j,aT,aU,aV,ae,z,av,L,V,aJ int32
var bA,cR,aw,bB,cS,bC,cT,bD,bE,bF,bG,cU,bH,W,ab,bI int32
var ax,aK,l,ay,aW,aL,af,A,p,bJ,cV,bK,bL,bM,bN,bO int32
var bP,bQ,bR,bS,bT,bU,bV,cW,bW,bX,bY,az,aX,cX,bZ,aY int32
var b0,b1,b2,b3,b4,aZ,a0,b5,cY,b6,b7,b8,b9,aA,a1,a2 int32
var ca,a3,a4,cb,aM,a5,cZ,c0,cc,cd,ce,cf,cg,ac,S,X int32
var ch,ci,cj,ck,c1,c2,cl,c3,aB,cm,c4,cn,c5,co,cp,c6 int32
var c7,c8,cq,cr,cs,ct,aN,a6,Y,c9,da,db,a7,dc,cu,ag int32
var a8,T,ah,B,cv,cw,cx,aO,cy,cz,cA,dd,cB,cC,cD,cE int32
var de,cF,a9,ba,bb,bc,bd,cG,be,bf,bg,bh,bi,cH,ad,bj int32
var aC,bk,bl,bm,bn,bo,cI,df,dg,bp,aP,cJ,bq,br,bs,bt int32
var bu,aD,aE,aF,ai,aj,ak,al,am,an,ao,ap,aq,D,E,F int32
var C,G,H,I,J,cK,cL,bv,bw,q,r,s,t,u,v,w int32
var x,y int32
aQ=0
cM= *_i32(a,uint32(l0)+24)
U= *_i32(a,uint32(l0)+20)
cN= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(l0)+12)
cO= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(e)+8)
aR=int32(*_u8(a,uint32(o)+68))
cP=int32(*_u8(a,uint32(o)+67))
cQ=int32(*_u8(a,uint32(o)+66))
aS=int32(*_u8(a,uint32(o)+65))
bx=int32(*_u8(a,uint32(o)+64))
if bx!=0{goto w
}
bz= -1
if aS&255!=0{goto x
}
aG=bz
aH=aR
aI=2
g:N=aI
O=cM
P=cO
Q=cN
R=aQ
Z=aS
as=aG
aa=aR
at=cP
au=bx
aT=cQ
aV=aH
ar=N
b=O
f=P
c=Q
i=R
k=Z
K=as
g=aa
d=at
h=au
j=aT
aU=aV
f:switch ar{case 0:goto y
case 1:goto z
case 2:goto A
default:}
if uint32(n)<=uint32(f){goto j
}
ag=0
a8=k
T=aU
B:if uint32(U)<=uint32(c){goto C
}
ah=f+ag
B=int32(*_u8(a,uint32(ah)))
switch a8&255{case 0:goto D
case 1:goto E
case 2:goto F
default:bc=a8
bd=T
}
G:cG=ag+1
if f+cG!=n{ag=cG
a8=bc
T=bd
goto B
}
D=ah+1
E=b
F=c
C=bc
G=bd
H=d
I=0
J=j
b:cK= *_i32(a,uint32(l1))
if 0<cK{goto H
}
k:if C&255!=0{bv=C
goto l
}
cL=0
*_u8(a,uint32(e)+36)=uint8(cL)
bv=cL
l: *_u8(a,uint32(o)+68)=uint8(G)
*_u8(a,uint32(o)+67)=uint8(H)
*_u8(a,uint32(o)+66)=uint8(J)
*_u8(a,uint32(o)+65)=uint8(bv)
*_u8(a,uint32(o)+64)=uint8(I)
*_i32(a,uint32(l0)+24)=E
*_i32(a,uint32(l0)+16)=F
*_i32(a,uint32(l0)+8)=D
return
x:aG=bz
aH=aR
aI=3
goto g
I:aG=by
aH=aQ
aI=1
goto g
J:aG=by
aH=aQ
aI=0
goto g
w:by= -1
if aS&255==0{goto J
}
goto I
a:N=0
O=q
P=r
Q=s
R=t
Z=u
aa=v
at=w
au=x
aT=y
ar=N
b=O
f=P
c=Q
i=R
k=Z
g=aa
d=at
h=au
j=aT
goto f
K:bw=1
q=b
r=ah+bw
s=c
t=i+ag+bw
u=k
v=T
w=cv
x=bw
y=j
goto a
c:N=1
O=ai
P=aj
Q=ak
R=al
Z=am
as=an
aa=ao
at=ap
au=aq
ar=N
b=O
f=P
c=Q
i=R
k=Z
K=as
g=aa
d=at
h=au
goto f
d:D=A
E=b
F=c
C=aD
G=g
H=aE
I=h
J=aF
goto b
A:cH=0
if base.B2i32(uint32(c)<uint32(U))&base.B2i32(uint32(f+1)<uint32(n))==cH{goto L
}
bj=0
bk=b
bm=i
ad=bj
aC=bk
bl=bm
M:bn=ad+c
bo=ad+f
cI=int32(*_u8(a,uint32(bo)))
if 236<uint32((cI+13)&255){goto N
}
df=int32(*_u8(a,uint32(bo+1)))
dg=df|cI<<8
*_u16(a,uint32(bn))=uint16(dg)
if aC!=0{goto O
}
bp=0
P:aP=ad+2
if uint32(ad+f+3)<uint32(n){goto Q
}
R:cJ=i+aP
bq=bp
br=f+aP
bs=c+aP
bt=cJ
bu=cJ-2
m:N=3
O=bq
P=br
Q=bs
R=bt
Z=cH
as=bu
aV=g
ar=N
b=O
f=P
c=Q
i=R
k=Z
K=as
aU=aV
goto f
j:D=f
E=b
F=c
C=k
G=aU
H=d
I=0
J=j
goto b
h:N=2
O=be
P=bf
Q=bg
R=bh
aa=bi
ar=N
b=O
f=P
c=Q
i=R
g=aa
goto f
z:if uint32(n)<=uint32(f){goto S
}
l=0
T:if uint32(U)<=uint32(c){goto U
}
switch k&255{case 0:goto V
case 1:goto W
case 2:goto X
case 3:goto Y
case 4:goto Z
case 5:goto aa
case 6:goto ab
default:}
cu=l+1
if f+cu!=n{l=cu
goto T
}
D=l+f+1
E=b
F=c
C=k
G=g
H=d
I=h
J=j
goto b
y:ae=0
if uint32(n)<=uint32(f){goto ac
}
if uint32(U)<=uint32(c){goto ad
}
z=b
av=f
L=c
V=i
ae:aJ=int32(*_u8(a,uint32(av)))
if uint32(aJ)<32{goto af
}
if 0<=base.I32_extend8_s(aJ){goto ag
}
cR= *_i32(a,uint32(o+base.I32_extend8_s(d)<<2))
aw=cR+aJ&127
if uint32(aw)<=65535{goto ah
}
cS=int32(uint32(aw)>>10)-10304
*_u16(a,uint32(L))=uint16(cS)
bC=L+2
if uint32(bC)<uint32(U){goto ai
}
if z!=0{goto aj
}
bF=0
ak:bG=1
*_u8(a,uint32(e)+65)=uint8(bG)
*_i32(a,uint32(l1))=15
cU=aw&1023|56320
*_u16(a,uint32(e)+116)=uint16(cU)
D=av+bG
E=bF
F=bC
C=ae
G=g
H=d
I=h
J=j
goto b
ac:ai=b
aj=f
ak=c
al=i
am=ae
an=i
ao=g
ap=d
aq=h
goto c
ad:ai=b
aj=f
ak=c
al=i
am=ae
an=i
ao=g
ap=d
aq=h
goto c
al:ai=ab
aj=aK
ak=W
al=ax
am=ae
an=ax
ao=g
ap=d
aq=h
goto c
af:ai=z
aj=av
ak=L
al=V
am=ae
an=V
ao=g
ap=d
aq=h
goto c
e:bI=1
ax=V+bI
aK=av+bI
if uint32(n)<=uint32(aK){goto am
}
if uint32(W)<uint32(U){z=ab
av=aK
L=W
V=ax
goto ae
}
goto al
n: *_i32(a,uint32(z))=V
W=bH
ab=z+4
goto e
ag: *_u16(a,uint32(L))=uint16(aJ)
bA=L+2
if z!=0{bH=bA
goto n
}
W=bA
ab=0
goto e
ah: *_u16(a,uint32(L))=uint16(aw)
bB=L+2
if z!=0{bH=bB
goto n
}
W=bB
ab=0
goto e
ai:cT=aw&1023|56320
*_u16(a,uint32(L)+2)=uint16(cT)
bD=L+4
bE=0
if z==bE{W=bD
ab=bE
goto e
}
*_i32(a,uint32(z)+4)=V
*_i32(a,uint32(z))=V
W=bD
ab=z+8
goto e
aj: *_i32(a,uint32(z))=V
bF=z+4
goto ak
am:ai=ab
aj=aK
ak=W
al=ax
am=ae
an=ax
ao=g
ap=d
aq=h
goto c
S:D=f
E=b
F=c
C=k
G=g
H=d
I=h
J=j
goto b
U: *_i32(a,uint32(l1))=15
D=f
E=b
F=c
C=k
G=g
H=d
I=h
J=j
goto b
an:aD=6
aE=cq
aF=j
goto d
o:Y=int32(*_u8(a,uint32(cs)))
if Y==0{goto ao
}
if uint32(Y)<=103{a7=Y<<7
goto p
}
if uint32(Y)<=167{a7=Y<<7+44032
goto p
}
if uint32(Y)<249{goto ap
}
db= *_i32(a,uint32(Y<<2)+uint32(_consts[117]))
a7=db
p: *_i32(a,uint32(o+base.I32_extend8_s(aN)<<2))=a7
q=b
r=a6
s=c
t=ct
u=k
v=g
w=aN
x=h
y=j
goto a
aq:c8=1
*_u8(a,uint32(e)+36)=uint8(c8)
*_u8(a,uint32(e)+37)=uint8(p)
cq=p-24
if A==n{goto an
}
cr=2
cs=A
ct=ay+cr
aN=cq
a6=af+cr
goto o
ar:aD=3
aE=d
aF=ce
goto d
q:ch=int32(*_i8(a,uint32(cg)))
ci=ch&255
cj=base.I32_extend8_s(S)
if 0<=ch{goto as
}
c3= *_i32(a,uint32(o+cj<<2))
aB=c3+ci&127
if uint32(aB)<=65535{goto at
}
c4=int32(uint32(aB)>>10)-10304
*_u16(a,uint32(c))=uint16(c4)
cn=c+2
if uint32(cn)<uint32(U){goto au
}
if b!=0{goto av
}
cp=0
aw:c6=1
*_u8(a,uint32(e)+65)=uint8(c6)
*_i32(a,uint32(l1))=15
c7=aB&1023|56320
*_u16(a,uint32(e)+116)=uint16(c7)
D=X
E=cp
F=cn
C=3
G=g
H=d
I=h
J=S
goto b
ax:cd=1
*_u8(a,uint32(e)+36)=uint8(cd)
*_u8(a,uint32(e)+37)=uint8(p)
ce=p-cd
if A==n{goto ar
}
cf=2
cg=A
ac=ay+cf
S=ce
X=af+cf
goto q
ay:D=aA
E=b
F=c
C=a2
G=a1
H=d
I=h
J=j
goto b
r:cZ=int32(*_u8(a,uint32(cb)))
c0=cZ|aM<<8
*_u16(a,uint32(c))=uint16(c0)
cc=c+2
if b==0{goto az
}
*_i32(a,uint32(b))=K
q=b+4
r=a5
s=cc
t=a3
u=a4
v=aM
w=d
x=h
y=j
goto a
s:a1=int32(*_u8(a,uint32(b8)))
a2=2
*_u8(a,uint32(e)+36)=uint8(a2)
*_u8(a,uint32(e)+38)=uint8(a1)
if aA==n{goto ay
}
ca=1
a3=b9+ca
a4=a2
cb=aA
aM=a1
a5=aA+ca
goto r
aA:b6=1
*_u8(a,uint32(e)+36)=uint8(b6)
*_u8(a,uint32(e)+37)=uint8(p)
if A==n{aD=b6
aE=d
aF=j
goto d
}
b7=2
b8=A
b9=ay+b7
aA=af+b7
goto s
aB:aD=4
aE=d
aF=j
goto d
aC:D=az
E=b
F=c
C=aY
G=bZ
H=b0
I=h
J=j
goto b
t:cY=int32(*_u8(a,uint32(b4)))
*_i32(a,uint32(o+base.I32_extend8_s(a0)<<2))=aZ&255<<15|cY<<7+65536
q=b
r=b5
s=c
t=b2
u=b3
v=aZ
w=a0
x=h
y=j
goto a
u:aX=int32(*_u8(a,uint32(bX)))
cX=2
*_u8(a,uint32(e)+36)=uint8(cX)
*_u8(a,uint32(e)+38)=uint8(aX)
bZ=aX&31
aY=5
b0=int32(uint32(aX)>>(uint(aY)%32))
if az==n{goto aC
}
b1=1
b2=bY+b1
b3=aY
b4=az
aZ=bZ
a0=b0
b5=az+b1
goto t
aD:cW=1
*_u8(a,uint32(e)+36)=uint8(cW)
*_u8(a,uint32(e)+37)=uint8(p)
if A==n{goto aB
}
bW=2
bX=A
bY=ay+bW
az=af+bW
goto u
W:bU=1
bV=l+f
b8=bV
b9=l+i+bU
aA=bV+bU
goto s
Z:bS=1
bT=l+f
bX=bT
bY=l+i+bS
az=bT+bS
goto u
ab:bQ=1
bR=l+f
cs=bR
ct=l+i+bQ
aN=d
a6=bR+bQ
goto o
aa:bO=1
bP=l+f
b2=l+i+bO
b3=k
b4=bP
aZ=g
a0=d
b5=bP+bO
goto t
Y:bM=1
bN=l+f
cg=bN
ac=l+i+bM
S=j
X=bN+bM
goto q
X:bK=1
bL=l+f
a3=l+i+bK
a4=k
cb=bL
aM=g
a5=bL+bK
goto r
V:ay=l+i
aW=1
aL=ay+aW
af=l+f
A=af+aW
p=int32(*_u8(a,uint32(af)))
if aW<<(uint(p)%32)&9729!=0{goto aE
}
if 16<=uint32(p){goto aF
}
if uint32(p)<9{goto ax
}
switch p-11{case 0:goto aD
default:case 3:goto aA
case 4:goto aG
}
*_i32(a,uint32(l1))=12
cV=1
*_u8(a,uint32(e)+36)=uint8(cV)
*_u8(a,uint32(e)+37)=uint8(p)
aD=0
aE=d
aF=j
goto d
aE: *_u16(a,uint32(c))=uint16(p)
bJ=c+2
if b!=0{*_i32(a,uint32(b))=K
q=b+4
r=A
s=bJ
t=aL
u=k
v=g
w=d
x=h
y=j
goto a
}
q=0
r=A
s=bJ
t=aL
u=k
v=g
w=d
x=h
y=j
goto a
aF:if 23<uint32(p){goto aq
}
q=b
r=A
s=c
t=aL
u=k
v=g
w=p-16
x=h
y=j
goto a
aG:be=b
bf=A
bg=c
bh=aL
bi=g
goto h
az:q=0
r=a5
s=cc
t=a3
u=a4
v=aM
w=d
x=h
y=j
goto a
as:ck=2
c1= *_i32(a,uint32(cj<<(uint(ck)%32))+uint32(_consts[118]))
c2=c1+ci
*_u16(a,uint32(c))=uint16(c2)
cl=c+ck
if b!=0{*_i32(a,uint32(b))=K
q=b+4
r=X
s=cl
t=ac
u=k
v=g
w=d
x=h
y=S
goto a
}
q=0
r=X
s=cl
t=ac
u=k
v=g
w=d
x=h
y=S
goto a
at: *_u16(a,uint32(c))=uint16(aB)
cm=c+2
if b!=0{*_i32(a,uint32(b))=K
q=b+4
r=X
s=cm
t=ac
u=k
v=g
w=d
x=h
y=S
goto a
}
q=0
r=X
s=cm
t=ac
u=k
v=g
w=d
x=h
y=S
goto a
au:c5=aB&1023|56320
*_u16(a,uint32(c)+2)=uint16(c5)
co=c+4
if b!=0{*_i32(a,uint32(b)+4)=K
*_i32(a,uint32(b))=K
q=b+8
r=X
s=co
t=ac
u=k
v=g
w=d
x=h
y=S
goto a
}
q=0
r=X
s=co
t=ac
u=k
v=g
w=d
x=h
y=S
goto a
av: *_i32(a,uint32(b))=K
cp=b+4
goto aw
v:D=a6
E=b
F=c
C=6
G=g
H=aN
I=h
J=j
goto b
ao:c9=2
*_u8(a,uint32(e)+36)=uint8(c9)
da=0
*_u8(a,uint32(e)+38)=uint8(da)
goto v
ap:dc=2
*_u8(a,uint32(e)+36)=uint8(dc)
*_u8(a,uint32(e)+38)=uint8(Y)
goto v
C: *_i32(a,uint32(l1))=15
goto j
i: *_u8(a,uint32(e)+36)=uint8(a9)
bc=bb
bd=ba
goto G
aH:de=240
*_u8(a,uint32(e)+37)=uint8(de)
cF=1
a9=cF
ba=T
bb=cF
goto i
F:dd=T<<8|B
*_u16(a,uint32(c))=uint16(dd)
cB=c+2
cC=1
cD=i+ag+cC
cE=ah+cC
if b==0{goto aI
}
*_i32(a,uint32(b))=K
be=b+4
bf=cE
bg=cB
bh=cD
bi=T
goto h
E: *_u8(a,uint32(e)+38)=uint8(B)
cA=2
a9=cA
ba=B
bb=cA
goto i
D:cv=B+32
if 19<=uint32(cv&255){goto aJ
}
if uint32(B)<232{goto K
}
if uint32(B)<=239{goto aK
}
if B==240{goto aH
}
if B!=241{goto aL
}
cw=d
cx=4
aM:aO=1
*_u8(a,uint32(e)+36)=uint8(aO)
*_u8(a,uint32(e)+37)=uint8(B)
ai=b
aj=ah+aO
ak=c
al=i+ag+aO
am=cx
an=K
ao=T
ap=cw
aq=aO
goto c
aJ: *_u8(a,uint32(e)+37)=uint8(B)
a9=1
ba=B
bb=2
goto i
aL: *_i32(a,uint32(l1))=12
cy=1
*_u8(a,uint32(e)+36)=uint8(cy)
*_u8(a,uint32(e)+37)=uint8(B)
cz=0
D=ah+cy
E=b
F=c
C=cz
G=T
H=d
I=cz
J=j
goto b
aK:cw=B+24
cx=6
goto aM
aI:be=0
bf=cE
bg=cB
bh=cD
bi=T
goto h
L:bq=b
br=f
bs=c
bt=i
bu=i
goto m
N:bq=aC
br=bo
bs=bn
bt=ad+i
bu=bl
goto m
O: *_i32(a,uint32(aC))=bl
bp=aC+4
goto P
Q:if uint32(bn+2)<uint32(U){bj=aP
bk=bp
bm=ad+i
ad=bj
aC=bk
bl=bm
goto M
}
goto R
H:if cK!=15{bv=0
goto l
}
goto k
goto k
}
func Fn36162(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var cL,b,V,c,I,aA,cM,ai,cN,cO,cP,cQ,P,aj,cR,aB int32
var cS,cT,cU,cV,bG,Q,cW,cX,cY,cZ,c0,c1,Z,ak,c2,aC int32
var c3,c4,c5,c6,bH,c7,c8,c9,da,db,dc,al,j,W,k,bI int32
var a9,bJ,bK,aD,bL,R,dd,S,de,df,dg,dh,am,an,bM,bN int32
var bO,di,dj,dk,bP,bQ,dl,dm,dn,r,bR,l,bS,bT,ao,do int32
var d,bU,bV,K,h,aa,aE,t,aF,bW,L,J,ba,dp,T,dq int32
var dr,ds,dt,ap,ab,aq,bb,bX,bY,bZ,b0,bc,aG,bd,aH,aI int32
var du,b1,dv,dw,dx,dy,b2,b3,b4,aJ,be,b5,aK,bf,dz,b6 int32
var dA,dB,dC,dD,b7,dE,b8,b9,ca,ar,dF,cb,bg,cc,dG,dH int32
var dI,cd,aL,aM,ac,ce,cf,dJ,dK,cg,dL,as,ch,u,v,w int32
var x,y,z,A,B,C,D,E,F,G,ci,bh,bi,dM,cj,ck int32
var aN,aO,at,aP,au,aQ,aR,X,Y,aS,aT,aU,aV,dN,dO,dP int32
var dQ,dR,dS,dT,aW,cl,dU,aX,dV,aY,cm,av,cn,aZ,a0,H int32
var a1,i,ad,o,aw,e,U,a2,ax,bj,dW,dX,dY,bk,co,dZ int32
var d0,cp,bl,d1,N,bm,bn,a3,cq,bo,bp,bq,a4,br,ae,bs int32
var ay,af,cr,cs,ag,ct,bt,d2,bu,cu,cv,cw,ah,bv,d3,bw int32
var a5,az,d4,cx,d5,d6,bx,d7,d8,cy,s,by,O,d9,cz,cA int32
var ea,cB,eb,cC,ec,ed,cD,cE,ee,ef,eg,bz,bA,eh,a6,bB int32
var a7,cF,ei,ej,cG,cH,p,q,n,bC,cI,bD,ek,cJ,cK,f int32
var g int32
var a8,bE,bF,el int64
cL=m.G0
b=cL-80
m.G0=b
V= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(V){goto I
}
c= *_i32(a,uint32(l3)+8)
I=V
J:aA= -118
if uint32(l2)<=uint32(I){f=aA
g=b
goto b
}
cM= *_i32(a,uint32(c)+20)
ai=m.T0[cM].(func(*base.Module,int32,int32)int32)(m,I,l2)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO= *_i32(a,uint32(c))
cP=m.T0[cO].(func(*base.Module,int32)int32)(m,I)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
P=cP+I
if ai==41{goto q
}
if ai==123{goto q
}
if ai!=91{I=P
goto J
}
q:if uint32(I)<=uint32(V){goto K
}
aj=V
L:cR= *_i32(a,uint32(c)+20)
aB=m.T0[cR].(func(*base.Module,int32,int32)int32)(m,aj,I)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if uint32(aB&-33-65)<26{goto i
}
if aB==95{goto r
}
if uint32(aB-48)<=9{goto r
}
f= -228
g=b
b:m.G0=g+80
return f
I:f= -227
g=b
goto b
a:return 0
K:f= -228
g=b
goto b
M:if ai!=91{goto N
}
if uint32(l2)<=uint32(P){f=aA
g=b
goto b
}
Q=P
O:cW= *_i32(a,uint32(c)+20)
cX=m.T0[cW].(func(*base.Module,int32,int32)int32)(m,Q,l2)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
cZ= *_i32(a,uint32(c))
c0=m.T0[cZ].(func(*base.Module,int32)int32)(m,Q)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
Z=c0+Q
if cX==93{goto P
}
if uint32(Z)<uint32(l2){Q=Z
goto O
}
P:if uint32(Q)<=uint32(P){goto Q
}
ak=P
R:c2= *_i32(a,uint32(c)+20)
aC=m.T0[c2].(func(*base.Module,int32,int32)int32)(m,ak,Q)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if uint32(aC&-33-65)<26{goto j
}
if aC==95{goto s
}
if uint32(aC-48)<=9{goto s
}
f= -231
g=b
goto b
i:cT= *_i32(a,uint32(c))
cU=m.T0[cT].(func(*base.Module,int32)int32)(m,aj)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
bG=cU+aj
if uint32(bG)<uint32(I){aj=bG
goto L
}
goto M
r:if aj!=V{goto i
}
if 58<=uint32(aB){goto i
}
f= -228
g=b
goto b
t:if al==123{goto S
}
aW=0
cl=Fn36179(m,c,aW,V,I,b+72)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if cl!=0{f=cl
g=b
goto b
}
aX= *(*int32)(unsafe.Add(a,_consts[119]))
dV= *_i32(a,uint32(aX)+8)
aY= *_i32(a,uint32(b)+72)
cm=dV+aY*76
av= *_i32(a,uint32(cm)+16)
if av<=0{aZ=l0
a0=l1
H=l3
a1=al
i=aW
ad=aX
o=aY
aw=j
e=b
U=av
a2=W
ax=k
goto k
}
cn=av<<2
if cn==0{aZ=l0
a0=l1
H=l3
a1=al
i=aW
ad=aX
o=aY
aw=j
e=b
U=av
a2=W
ax=k
goto k
}
base.MemoryCopy(m,b+48,cm+24,cn)
aZ=l0
a0=l1
H=l3
a1=al
i=aW
ad=aX
o=aY
aw=j
e=b
U=av
a2=W
ax=k
k:bj=0
if o<bj{bk=bj
goto u
}
dW= *_i32(a,uint32(ad))
if dW<=o{bk=bj
goto u
}
dX= *_i32(a,uint32(ad)+8)
dY= *_i32(a,uint32(dX+o*76)+4)
bk=dY
u:co= -232
if U<i{p=i
q=co
n=e
goto c
}
dZ= *_i32(a,uint32(ad)+8)
d0= *_i32(a,uint32(dZ+o*76)+20)
if i<U-d0{p=i
q=co
n=e
goto c
}
if a1!=41{goto T
}
cp=0
bl= -5
d1= *_i32(a,uint32(H)+44)
N=Fn36180(m,d1)
a=m.M
if N==cp{ay=bl
goto l
}
bm= *_i32(a,uint32(N)+20)
if bm==0{goto U
}
a3= *_i32(a,uint32(N)+12)
cq=a3+1
bo= *_i32(a,uint32(N)+16)
if a3<bo{bq=bm
a4=cq
br=a3
goto v
}
bp=Fn38025(m,bm,bo*184)
a=m.M
if bp==0{ay=bl
goto l
}
*_i32(a,uint32(N)+20)=bp
*_i32(a,uint32(N)+16)=bo<<1
bq=bp
a4=cq
br=a3
v:ae=bq+br*92
a8=0
*_i64(a,uint32(ae)+16)=a8
*_i64(a,uint32(ae))=a8
*_i64(a,uint32(ae)+24)=a8
*_i64(a,uint32(ae)+32)=a8
bs=0
*_i32(a,uint32(ae)+40)=bs
*_i32(a,uint32(ae)+8)=bs
*_i32(a,uint32(N)+12)=a4
*_i32(a,uint32(e+76))=a4
ay=bs
l:if ay!=0{p=i
q=ay
n=e
goto c
}
af= -5
cr= *_i32(a,uint32(H)+44)
cs= *_i32(a,uint32(cr)+388)
if cs==0{goto V
}
ct=cs
W:bt=ct
X:if bt==0{p=i
q=af
n=e
goto c
}
d2= *_i32(a,uint32(bt))
if d2!=0{goto w
}
bu= *_i32(a,uint32(H)+44)
cu= *_i32(a,uint32(H)+28)
cv= *_i32(a,uint32(H)+32)
cw= *_i32(a,uint32(bu)+388)
if cw==0{goto Y
}
bv=cw
Z:d3= *_i32(a,uint32(bu)+68)
bw=Fn36240(m,d3,cu,cv)
a=m.M
if bw==0{goto aa
}
*_i32(a,uint32(bv))=bw
*_i32(a,uint32(bv)+4)=bw+(cv-cu)
a5=0
x:if a5==0{goto w
}
p=i
q=a5
n=e
c:if p==0{f=q
g=n
goto b
}
bC=n+16
cI=p
bD=n+48
ab:ek= *_i32(a,uint32(bD))
if ek!=4{goto y
}
cJ= *_i32(a,uint32(bC))
if cJ==0{goto y
}
Fn38023(m,cJ)
a=m.M
y:cK=cI-1
if cK!=0{bC=bC+8
cI=cK
bD=bD+4
goto ab
}
f=q
g=n
goto b
N:al=ai
j=0
W=P
k=0
goto t
Q:f= -231
g=b
goto b
ac:if uint32(l2)<=uint32(Z){f=aA
g=b
goto b
}
c7= *_i32(a,uint32(c)+20)
c8=m.T0[c7].(func(*base.Module,int32,int32)int32)(m,Z,l2)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
da= *_i32(a,uint32(c))
db=m.T0[da].(func(*base.Module,int32)int32)(m,Z)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
al=c8
j=Q
W=db+Z
k=P
goto t
j:c4= *_i32(a,uint32(c))
c5=m.T0[c4].(func(*base.Module,int32)int32)(m,ak)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
bH=c5+ak
if uint32(bH)<uint32(Q){ak=bH
goto R
}
goto ac
s:if ak!=P{goto j
}
if 58<=uint32(aC){goto j
}
f= -231
g=b
goto b
S:if uint32(l2)<=uint32(W){f=aA
g=b
goto b
}
bI= *_i32(a,uint32(l3)+8)
a9=W
bJ=0
ad:if uint32(l2)<=uint32(a9){goto ae
}
bK=0
aD=a9
bL=bK
R=bK
af:dd= *_i32(a,uint32(bI)+20)
S=m.T0[dd].(func(*base.Module,int32,int32)int32)(m,aD,l2)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
df= *_i32(a,uint32(bI))
dg=m.T0[df].(func(*base.Module,int32)int32)(m,aD)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
am=dg+aD
if bL!=0{goto ag
}
if S==92{bM=R
bN=1
goto ah
}
if S==44{goto z
}
if S==125{goto z
}
an=R
f:bM=an+1
bN=0
ah:if uint32(am)<uint32(l2){aD=am
bL=bN
R=bM
goto af
}
f= -227
g=b
goto b
ai:if S!=125{f= -227
g=b
goto b
}
if uint32(am)<uint32(l2){goto aj
}
bP=1
ak: *_i32(a,uint32(b)+12)=W
bQ=Fn36179(m,c,bP,V,I,b+72)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if bQ!=0{f=bQ
g=b
goto b
}
dm= *(*int32)(unsafe.Add(a,_consts[119]))
dn= *_i32(a,uint32(dm)+8)
r= *_i32(a,uint32(b)+72)
bR=dn+r*76
l= *_i32(a,uint32(bR)+16)
if l<=0{goto A
}
bS=l<<2
if bS==0{goto A
}
base.MemoryCopy(m,b+48,bR+24,bS)
A:bT=b+48
ao=b+16
do=m.G0
d=do-144
m.G0=d
bU=b+12
bV= *_i32(a,uint32(bU))
if uint32(l2)<=uint32(bV){aN=l0
aO=l1
at=l2
aP=l3
au=c
aQ=r
aR=j
X= -227
Y=b
aS=l
aT=k
aU=d
goto m
}
K= *_i32(a,uint32(l3)+8)
h=0
aa=bV
al:if uint32(l2)<=uint32(aa){ch=h
goto B
}
aE=0
t=aa
aF=aE
bW=aE
L=d+16
J=aE
ba=aE
am:dp= *_i32(a,uint32(K)+20)
T=m.T0[dp].(func(*base.Module,int32,int32)int32)(m,t,l2)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
dr= *_i32(a,uint32(K))
ds=m.T0[dr].(func(*base.Module,int32)int32)(m,t)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
ap=ds+t
if bW!=0{goto an
}
if T==92{goto ao
}
if T==44{goto C
}
if T==125{goto C
}
ab=t
aq=J
g:bb=ap-ab
bX=bb+ba
if 128<bX{goto ap
}
if bb!=0{goto aq
}
ar:bY=aF
bZ=0
b0=aq+1
bc=bX
as:if uint32(ap)<uint32(l2){t=ap
aF=bY
bW=bZ
L=d+16+bc
J=b0
ba=bc
goto am
}
u=l0
v=l1
w=l2
x=l3
y=c
z=r
A=j
B= -227
C=b
D=l
E=h
F=k
G=d
d:if E<=0{aN=u
aO=v
at=w
aP=x
au=y
aQ=z
aR=A
X=B
Y=C
aS=D
aT=F
aU=G
goto m
}
ci=E
bh=ao
bi=bT
at:dM= *_i32(a,uint32(bi))
if dM!=4{goto D
}
cj= *_i32(a,uint32(bh))
if cj==0{goto D
}
Fn38023(m,cj)
a=m.M
D:ck=ci-1
if ck!=0{ci=ck
bh=bh+8
bi=bi+4
goto at
}
aN=u
aO=v
at=w
aP=x
au=y
aQ=z
aR=A
X=B
Y=C
aS=D
aT=F
aU=G
m:m.G0=aU+144
if X<0{goto au
}
aV= *_i32(a,uint32(Y)+12)
if uint32(at)<=uint32(aV){goto av
}
dN= *_i32(a,uint32(au)+20)
dO=m.T0[dN].(func(*base.Module,int32,int32)int32)(m,aV,at)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
dQ= *_i32(a,uint32(au))
dR=m.T0[dQ].(func(*base.Module,int32)int32)(m,aV)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
dT= *(*int32)(unsafe.Add(a,_consts[119]))
aZ=aN
a0=aO
H=aP
a1=dO
i=X
ad=dT
o=aQ
aw=aR
e=Y
U=aS
a2=dR+aV
ax=aT
goto k
ae:f= -227
g=b
goto b
z:if S!=125{goto aw
}
ax:goto ai
ag:if S==44{an=R
goto f
}
if S==92{an=R
goto f
}
if S==125{an=R
goto f
}
an=R+1
goto f
aw:bO=bJ+base.B2i32(R!=0)
if uint32(bO)<4{a9=am
bJ=bO
goto ad
}
goto ax
aj:di= *_i32(a,uint32(c)+20)
dj=m.T0[di].(func(*base.Module,int32,int32)int32)(m,am,l2)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
bP=base.B2i32(dj!=41)
goto ak
ay: *_i32(a,uint32(bU))=ap
aN=l0
aO=l1
at=l2
aP=l3
au=c
aQ=r
aR=j
X=as
Y=b
aS=l
aT=k
aU=d
goto m
B:u=l0
v=l1
w=l2
x=l3
y=c
z=r
A=j
B= -227
C=b
D=l
E=ch
F=k
G=d
goto d
az:if T==125{goto ay
}
ch=as
goto B
aA:if J!=0{goto aB
}
as=h
aC:if T!=125{goto aD
}
aE:goto az
C:goto aA
an:if T==44{ab=t
aq=J
goto g
}
if T==92{ab=t
aq=J
goto g
}
if T==125{ab=t
aq=J
goto g
}
ab=aF
aq=J+1
goto g
ao:bY=t
bZ=1
b0=J
bc=ba
goto as
ap:u=l0
v=l1
w=l2
x=l3
y=c
z=r
A=j
B= -232
C=b
D=l
E=h
F=k
G=d
goto d
aq:base.MemoryCopy(m,L,ab,bb)
goto ar
aB:if l<0{goto aF
}
if!(h<l){u=l0
v=l1
w=l2
x=l3
y=c
z=r
A=j
B= -232
C=b
D=l
E=h
F=k
G=d
goto d
}
aF:aG=bT+h<<2
bd= *_i32(a,uint32(aG))
if bd&1==0{cc=bd
goto E
}
if 0<J{goto aG
}
cb=bd
aH:bg=cb& -2
*_i32(a,uint32(aG))=bg
if bg!=0{cc=bg
goto E
}
u=l0
v=l1
w=l2
x=l3
y=c
z=r
A=j
B= -232
C=b
D=l
E=h
F=k
G=d
goto d
e:as=h+1
goto aC
aI:dL= *_i32(a,uint32(d)+12)
*_i32(a,uint32(ao+h<<3))=dL
*_i32(a,uint32(aG))=1
goto e
E:switch cc{case 0,8:u=l0
v=l1
w=l2
x=l3
y=c
z=r
A=j
B= -11
C=b
D=l
E=h
F=k
G=d
goto d
default:goto e
case 2:goto aJ
case 4:goto aK
case 16:goto aL
}
aG:aH= -232
aI=d+16
if uint32(L)<=uint32(aI){ar=aH
goto h
}
du= *_i32(a,uint32(K)+20)
b1=m.T0[du].(func(*base.Module,int32,int32)int32)(m,aI,L)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
dw= *_i32(a,uint32(K))
dx=m.T0[dw].(func(*base.Module,int32)int32)(m,aI)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
b2=1
b3=b1-48
if uint32(b3)<10{aJ=b3
be=b2
goto n
}
b4=0
switch b1-43{case 0:aJ=b4
be=b2
goto n
default:ar=aH
case 2:goto aM
}
h:if ar==0{goto aI
}
dF= *_i32(a,uint32(aG))
cb=dF
goto aH
n:b5=aI+dx
if uint32(b5)<uint32(L){goto aN
}
ca=aJ
aO: *_i32(a,uint32(d+12))=ca*be
ar=0
goto h
aM:aJ=b4
be= -1
goto n
aN:aK=b5
bf=aJ
aP:dz= *_i32(a,uint32(K)+20)
b6=m.T0[dz].(func(*base.Module,int32,int32)int32)(m,aK,L)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
dB= *_i32(a,uint32(K))
dC=m.T0[dB].(func(*base.Module,int32)int32)(m,aK)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
b7=b6-48
if 9<uint32(b7){ar=aH
goto h
}
dE=base.I32_div_u_s(-2147483601-b6,int32(10))
if dE<bf{ar=aH
goto h
}
b8=b7+bf*10
b9=aK+dC
if uint32(b9)<uint32(L){aK=b9
bf=b8
goto aP
}
ca=b8
goto aO
aL:cf= -231
if aF!=0{u=l0
v=l1
w=l2
x=l3
y=c
z=r
A=j
B=cf
C=b
D=l
E=h
F=k
G=d
goto d
}
dJ=Fn36131(m,K,aa,t)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if dJ==0{u=l0
v=l1
w=l2
x=l3
y=c
z=r
A=j
B=cf
C=b
D=l
E=h
F=k
G=d
goto d
}
cg=ao+h<<3
*_i32(a,uint32(cg)+4)=t
*_i32(a,uint32(cg))=aa
goto e
aK:cd=d+16
aL= *_i32(a,uint32(K)+12)
aM=L-cd
ac=Fn38022(m,aL+aM)
a=m.M
if ac==0{goto o
}
if aM!=0{goto aQ
}
aR:if aL<=0{goto o
}
if aL==0{goto o
}
base.MemoryFill(m,ac+aM,int32(0),aL)
o:if ac==0{goto aS
}
ce=ao+h<<3
*_i32(a,uint32(ce)+4)=ac+(t-aa)
*_i32(a,uint32(ce))=ac
goto e
aJ:if J!=1{goto aT
}
dG= *_i32(a,uint32(K)+20)
dH=m.T0[dG].(func(*base.Module,int32,int32)int32)(m,d+16,L)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
*_i32(a,uint32(ao+h<<3))=dH
goto e
aT:u=l0
v=l1
w=l2
x=l3
y=c
z=r
A=j
B= -232
C=b
D=l
E=h
F=k
G=d
goto d
aQ:base.MemoryCopy(m,ac,cd,aM)
goto aR
aS:u=l0
v=l1
w=l2
x=l3
y=c
z=r
A=j
B= -5
C=b
D=l
E=h
F=k
G=d
goto d
aD:if as<4{h=as
aa=ap
goto al
}
goto aE
au:f=X
g=Y
goto b
av:p=X
q= -118
n=Y
goto c
T:p=i
q= -227
n=e
goto c
U:bn=Fn38022(m,276)
a=m.M
if bn==0{ay=bl
goto l
}
*_i32(a,uint32(N)+16)=3
*_i32(a,uint32(N)+20)=bn
bq=bn
a4=1
br=cp
goto v
V:ag=Fn38022(m,24)
a=m.M
if ag!=0{bE=0
*_i64(a,uint32(ag)+16)=bE
*_i64(a,uint32(ag)+8)=bE
*_i64(a,uint32(ag))=bE
*_i32(a,uint32(cr)+388)=ag
ct=ag
goto W
}
bt=0
goto X
w:az= *_i32(a,uint32(e)+76)
if aw==ax{goto F
}
d4= *_i32(a,uint32(H)+44)
cx=Fn36178(m,H,d4,ax,aw,az)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if cx==0{goto F
}
p=i
q=cx
n=e
goto c
Y:ah=Fn38022(m,24)
a=m.M
if ah!=0{bF=0
*_i64(a,uint32(ah)+16)=bF
*_i64(a,uint32(ah)+8)=bF
*_i64(a,uint32(ah))=bF
*_i32(a,uint32(bu)+388)=ah
bv=ah
goto Z
}
a5= -5
goto x
aa:a5= -5
goto x
F:if az<=0{p=i
q=af
n=e
goto c
}
d6= *_i32(a,uint32(H)+44)
bx= *_i32(a,uint32(d6)+388)
if bx==0{p=i
q=af
n=e
goto c
}
d7= *_i32(a,uint32(bx)+12)
if d7<az{p=i
q=af
n=e
goto c
}
d8= *_i32(a,uint32(bx)+20)
cy=92
s=d8+az*cy
if s==cy{p=i
q=af
n=e
goto c
}
by=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
O=Fn38022(m,by)
a=m.M
if O==0{goto p
}
d9=int32(*_u8(a,uint32(O-4)))
if d9&3==0{goto p
}
if by==0{goto p
}
base.MemoryFill(m,O,int32(0),by)
p:if O==0{p=i
q=af
n=e
goto c
}
*_i32(a,uint32(O)+24)=o
*_i32(a,uint32(O))=10
*_i32(a,uint32(O)+20)=az
*_i64(a,uint32(O)+12)=4294967299
*_i32(a,uint32(s-80))=o
*_i32(a,uint32(s-84))=bk
*_i32(a,uint32(s-88))=1
cz=0
if cz<=o{goto aU
}
*_i64(a,uint32(s-68))=0
bz=cz
G: *_i32(a,uint32(s-52))=i
*_i32(a,uint32(s-56))=U
*_i32(a,uint32(s-60))=bz
if U!=0{goto aV
}
aW: *_i32(a,uint32(a0))=a2
*_i32(a,uint32(aZ))=O
f=0
g=e
goto b
H: *_i32(a,uint32(s+-64))=cD
cE= *(*int32)(unsafe.Add(a,_consts[119]))
ee= *_i32(a,uint32(cE))
if ee<=o{bz=0
goto G
}
ef= *_i32(a,uint32(cE)+8)
eg= *_i32(a,uint32(ef+o*76)+12)
bz=eg
goto G
aX:eb= *_i32(a,uint32(cA)+8)
cC=eb+o*76
ec= *_i32(a,uint32(cC))
*_i32(a,uint32(s-68))=ec
ed= *_i32(a,uint32(cC)+8)
cD=ed
goto H
aU:cA= *(*int32)(unsafe.Add(a,_consts[119]))
ea= *_i32(a,uint32(cA))
if o<ea{goto aX
}
cB=0
*_i32(a,uint32(s-68))=cB
cD=cB
goto H
aV:bA=0
eh= *(*int32)(unsafe.Add(a,_consts[119]))
a6=bA
bB=bA
a7=bA
aY:cF=48
ei= *_i32(a,uint32(e+cF+a6))
*_i32(a,uint32(a6+s-cF))=ei
if i<=bB{goto aZ
}
cG=e+16
a0:el= *_i64(a,uint32(cG+a7))
*_i64(a,uint32(a7+s-32))=el
cH=bB+1
if U!=cH{a6=a6+4
bB=cH
a7=a7+8
goto aY
}
goto aW
aZ:ej= *_i32(a,uint32(eh)+8)
cG=ej+o*76+40
goto a0
}
func Fn37453(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int64{a:=m.M
var d,r,ap,s,cU,N,a8,O,aq,B,cV,a9,cW,P,ar,t int64
var cX,ba,cY,bb,as,Q,bc,bd,at,be,bf,cZ,bg,bh,au,R int64
var c0,bi,bj,c1,bk,c2,bl,bm,av,S,c3,bn,bo,c4,c5,bp int64
var bq,aw,T,c6,br,bs,c7,c8,c9,da,bt,db,bu,bv,u,bw int64
var dc,dd,ax,bx,ay,w,de,by,az,U,bz,bA,aA,V,df,bB int64
var aB,bC,aC,dg,bD,v,dh,bE,bF,aD,W,di,bG,bH,dj,dk int64
var bI,bJ,aE,X,dl,bK,bL,dm,dn,bM,do,dp,dq,C,D,Y int64
var bN,aF,Z,E,dr,bO,ds,aG,aa,F,dt,bP,du,dv,dw,G int64
var H,ab,bQ,aH,ac,I,dx,bR,dy,aI,ad,J,bS,ae,dz,bT int64
var aJ,bU,bV,bW,bX,bY,aK,aL,af,K,bZ,ag,b0,L,b1,ah int64
var dA,b2,b3,ai,dB,dC,dD,aM,aN,aO,b4,b5,b6,b7,aP,dE int64
var aj,x,aQ,b8,dF,b9,aR,y,ca,cb,cc,aS,dG,ak,cd,ce int64
var aT,dH,b int64
var dI,e,f,aU,l,aV,p,dJ,cf,aW,dK,al,cg,ch,o,dL int32
var dM,dN,am,g,ci,dO,aX,dP,dQ,dR,dS,dT,dU,dV,h,cj int32
var dW,aY,dX,dY,dZ,d0,i,ck,d1,aZ,d2,d3,d4,d5,cl,q int32
var cm,cn,d6,co,d7,cp,d8,cq,cr,cs,ct,cu,d9,cv,n,cw int32
var a0,j,cx,ea,a1,eb,ec,ed,ee,k,cy,ef,a2,eg,eh,ei int32
var ej,z,ek,cz,A,el,cA,em,cB,en,cC,a3,cD,eo,ep,c int32
var cE,a4,an,cF,eq,cG,cH,a5,cI,cJ,er,cK,cL,a6,es,et int32
var cM,cN,cO,a7,eu,cP,cQ,cR,cS,ev,cT,ew,ao int32
d=0
dI=m.G0
e=dI-80
m.G0=e
switch l3{case 0:goto o
case 1:goto p
case 2:b=d
goto a
case 3:goto q
case 4:goto r
case 5:goto s
case 6:goto t
case 7:goto u
case 8:goto v
case 9:goto w
case 10:goto x
case 11:goto y
case 12:goto z
case 13:goto A
case 14:goto B
case 15:goto C
default:case 17:goto D
case 19:goto E
}
if l0!=0{goto F
}
b:b= -1
a:m.G0=e+80
return b
g: *_i32(a,uint32(l0)+52)=0
goto b
c:if l0!=0{goto G
}
H:goto g
y:if l2<0{goto I
}
c= *_i32(a,uint32(l0)+52)
bX= *_i64(a,uint32(c)+56)
if uint64(-65536-bX)<uint64(l2){goto J
}
bY=l2+bX
cE= *_i32(a,uint32(c)+4)
aK= *_i64(a,uint32(c)+8)
aL= *_i64(a,uint32(cE+base.I32_wrap_i64(aK)<<3))
if uint64(bY)<=uint64(aL){a7=cE
goto l
}
a4=c+4
af=int64(uint64(bY-aL+65535)>>16)+aK
K= *_i64(a,uint32(c)+16)
if uint64(K)<uint64(af){goto K
}
aM=aK
L:if uint64(af)<=uint64(aM){goto M
}
et= *_i32(a,uint32(c))
aN=aM
aO=aL+65536
N:cM=et+base.I32_wrap_i64(aN)<<4
cN=Fn38022(m,65536)
a=m.M
*_i32(a,uint32(cM))=cN
if cN==0{goto O
}
b4=65536
*_i64(a,uint32(cM)+8)=b4
b5=aN+1
*_i64(a,uint32(c)+8)=b5
cO= *_i32(a,uint32(c)+4)
*_i64(a,uint32(cO+base.I32_wrap_i64(b5)<<3))=aO
b6= *_i64(a,uint32(c)+8)
if uint64(b6)<uint64(af){aN=b6
aO=aO+b4
goto N
}
a7=cO
l:b7= *_i64(a,uint32(c)+56)
aP= *_i64(a,uint32(c)+64)
if l2==0{goto P
}
dE= *_i64(a,uint32(a7+base.I32_wrap_i64(aP)<<3))
eu= *_i32(a,uint32(c))
cP=eu
aj=0
x=b7-dE
aQ=aP
Q:b8=l2-aj
cQ=base.I32_wrap_i64(aQ)<<4
cR=cP+cQ
dF= *_i64(a,uint32(cR)+8)
b9=dF-x
if uint64(b8)<uint64(b9){goto R
}
aR=b9
S:if 4294967295<=uint64(aR){goto T
}
y=aR
U:cS=base.I32_wrap_i64(y)
if cS!=0{goto V
}
W:cT= *_i32(a,uint32(c))
ca= *_i64(a,uint32(cT+cQ)+8)
ew=base.B2i32(y==ca-x)
if y==ca-x{goto X
}
cb=x+y
Y:cc=aQ+base.I64_extend_i32_u(ew)
aS=aj+y
if uint64(aS)<uint64(l2){cP=cT
aj=aS
x=cb
aQ=cc
goto Q
}
dG= *_i64(a,uint32(c)+56)
ak=aS
cd=dG
ce=cc
Z: *_i64(a,uint32(c)+64)=ce
aT=ak+cd
*_i64(a,uint32(c)+56)=aT
dH= *_i64(a,uint32(c)+48)
if uint64(aT)<=uint64(dH){b=ak
goto a
}
*_i64(a,uint32(c)+48)=aT
b=ak
goto a
A:ep= *_i32(a,uint32(l0)+52)
bW= *_i64(a,uint32(ep)+56)
if 0<=bW{b=bW
goto a
}
if l0!=0{goto aa
}
ab:goto b
u:eo= *_i32(a,uint32(l0)+48)
bV= *_i64(a,uint32(eo)+56)
if 0<=bV{b=bV
goto a
}
if l0!=0{goto ac
}
ad:goto b
B: *_i64(a,uint32(e- -64))= -4294967276
*_i64(a,uint32(e+56))=47244640269
*_i64(a,uint32(e+48))=51539607562
*_i64(a,uint32(e+40))=64424509449
*_i64(a,uint32(e+32))=73014444040
*_i64(a,uint32(e+24))=30064771078
cB=16
*_i64(a,uint32(e+cB))=21474836484
*_i64(a,uint32(e)+8)=12884901890
*_i64(a,uint32(e))=4294967296
en=m.G0
cC=en-cB
*_i32(a,uint32(cC)+12)=e
a3=e
aJ=int64(1)<<(uint(base.I64_extend_i32_u(int32(19)))%64)
ae:cD=a3+4
*_i32(a,uint32(cC)+12)=cD
bU=int64(*_i32(a,uint32(a3)))
if 0<=bU{a3=cD
aJ=aJ|int64(1)<<(uint(bU)%64)
goto ae
}
b=aJ
goto a
q:if uint64(l2)<=63{goto af
}
bS= -1
*_i64(a,uint32(l1)+16)=bS
*_i32(a,uint32(l1)+8)=0
ae=0
*_i64(a,uint32(l1))=ae
*_i64(a,uint32(l1)+48)=ae
*_i64(a,uint32(l1)+40)=bS
*_i64(a,uint32(l1)+24)=ae
*_i64(a,uint32(l1)+32)=ae
*_i32(a,uint32(l1)+52)=0
*_i64(a,uint32(l1))=220
dz= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l1)+40)=dz
em= *_i32(a,uint32(l0)+48)
bT= *_i64(a,uint32(em)+48)
*_i64(a,uint32(l1)+32)=bT
*_i64(a,uint32(l1)+24)=bT
b=64
goto a
z:A= *_i32(a,uint32(l0)+52)
dt= *_i64(a,uint32(A)+56)
bP= *_i64(a,uint32(A)+48)
if uint64(l2)<16{goto h
}
if l1==0{goto ag
}
el= *_i32(a,uint32(l1)+8)
switch el{case 0:goto ah
case 1:goto ai
case 2:goto aj
default:}
h:Fn37398(m,l0,18,0)
a=m.M
ag:H= -1
ak:if H<0{goto b
}
*_i64(a,uint32(A)+56)=H
ab= *_i64(a,uint32(A)+8)
if ab==0{J=d
goto d
}
bQ=ab-1
if bQ==0{J=d
goto d
}
cA= *_i32(a,uint32(A)+4)
aH=bQ
ac=d
al:I=int64(uint64(aH-ac)>>1)+ac
dx= *_i64(a,uint32(cA+base.I32_wrap_i64(I)<<3))
if uint64(H)<uint64(dx){goto am
}
if I==ab{goto an
}
bR=I+1
dy= *_i64(a,uint32(cA+base.I32_wrap_i64(bR)<<3))
if uint64(H)<uint64(dy){J=I
goto d
}
aI=aH
ad=bR
ao:if uint64(ad)<uint64(aI){aH=aI
ac=ad
goto al
}
J=ad
d: *_i64(a,uint32(A)+64)=J
b=0
goto a
t:z= *_i32(a,uint32(l0)+48)
dn= *_i64(a,uint32(z)+56)
bM= *_i64(a,uint32(z)+48)
if uint64(l2)<16{goto i
}
if l1==0{goto ap
}
ek= *_i32(a,uint32(l1)+8)
switch ek{case 0:goto aq
case 1:goto ar
case 2:goto as
default:}
i:Fn37398(m,l0,18,0)
a=m.M
ap:D= -1
at:if D<0{goto b
}
*_i64(a,uint32(z)+56)=D
Y= *_i64(a,uint32(z)+8)
if Y==0{F=d
goto e
}
bN=Y-1
if bN==0{F=d
goto e
}
cz= *_i32(a,uint32(z)+4)
aF=bN
Z=d
au:E=int64(uint64(aF-Z)>>1)+Z
dr= *_i64(a,uint32(cz+base.I32_wrap_i64(E)<<3))
if uint64(D)<uint64(dr){goto av
}
if E==Y{goto aw
}
bO=E+1
ds= *_i64(a,uint32(cz+base.I32_wrap_i64(bO)<<3))
if uint64(D)<uint64(ds){F=E
goto e
}
aG=aF
aa=bO
ax:if uint64(aa)<uint64(aG){aF=aG
Z=aa
goto au
}
F=aa
e: *_i64(a,uint32(z)+64)=F
b=0
goto a
x:k= *_i32(a,uint32(l0)+52)
if k!=0{goto ay
}
az: *_i32(a,uint32(l0)+52)=0
b=d
goto a
C:bD= -1
n=Fn38022(m,72)
a=m.M
if n==0{b=bD
goto a
}
cw=0
*_i32(a,uint32(n)+40)=cw
v=0
*_i64(a,uint32(n)+32)=v
*_i64(a,uint32(n)+24)=v
*_i64(a,uint32(n)+16)=v
*_i64(a,uint32(n)+8)=v
*_i64(a,uint32(n))=v
*_i64(a,uint32(n)+48)=v
*_i64(a,uint32(n)+56)=v
a0=Fn38022(m,8)
a=m.M
*_i32(a,uint32(n)+4)=a0
if a0==cw{goto aA
}
*_i64(a,uint32(a0))=0
j= *_i32(a,uint32(l0)+48)
if j!=0{goto aB
}
aC: *_i32(a,uint32(l0)+48)=n
b=0
goto a
p:if l2<0{goto aD
}
q= *_i32(a,uint32(l0)+48)
db= *_i64(a,uint32(q)+48)
bu= *_i64(a,uint32(q)+56)
bv=db-bu
if uint64(l2)<uint64(bv){goto aE
}
u=bv
aF:if u==0{b=d
goto a
}
bw= *_i64(a,uint32(q)+64)
cm=base.I32_wrap_i64(bw)
cn=cm<<4
d6= *_i32(a,uint32(q))
co=cn+d6
dc= *_i64(a,uint32(co)+8)
d7= *_i32(a,uint32(q)+4)
dd= *_i64(a,uint32(d7+cm<<3))
ax=bu-dd
bx=dc-ax
if uint64(u)<uint64(bx){goto aG
}
ay=bx
aH:if 4294967295<=uint64(ay){goto aI
}
w=ay
aJ:cp=base.I32_wrap_i64(w)
if cp!=0{goto aK
}
aL:cq= *_i32(a,uint32(q))
de= *_i64(a,uint32(cq+cn)+8)
by=bw+base.I64_extend_i32_u(base.B2i32(w==de-ax))
if uint64(w)<uint64(u){goto aM
}
bC=by
aC=w
aN: *_i64(a,uint32(q)+64)=bC
dg= *_i64(a,uint32(q)+56)
*_i64(a,uint32(q)+56)=dg+aC
b=aC
goto a
o:cl= *_i32(a,uint32(l0)+48)
bt=0
*_i64(a,uint32(cl)+64)=bt
*_i64(a,uint32(cl)+56)=bt
b=d
goto a
E:if uint64(l2)<=23{goto aO
}
c8= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l1)+16)=c8
c9= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l1)+8)=c9
da= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l1))=da
b=24
goto a
s:h= *_i32(a,uint32(l0)+48)
if h!=0{goto aP
}
aQ:i= *_i32(a,uint32(l0)+52)
if i!=0{goto aR
}
aS:Fn38023(m,l0)
a=m.M
b=d
goto a
r:if 8<=uint64(l2){goto aT
}
bk= -1
aU:b=bk
goto a
w:g= *_i32(a,uint32(l0)+48)
if g!=0{goto aV
}
aW:dT= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=0
*_i32(a,uint32(l0)+48)=dT
b=d
goto a
D:if l2==0{goto aX
}
p= *_i32(a,uint32(l0)+48)
cU= *_i64(a,uint32(p)+48)
if uint64(cU)<uint64(l2){goto aY
}
dJ= *_i32(a,uint32(p)+40)
if dJ!=0{goto aZ
}
N= *_i64(a,uint32(p)+8)
if N==0{t=d
goto f
}
a8=N-1
if a8==0{t=d
goto f
}
cf= *_i32(a,uint32(p)+4)
O=d
aq=a8
a0:B=int64(uint64(aq-O)>>1)+O
cV= *_i64(a,uint32(cf+base.I32_wrap_i64(B)<<3))
if uint64(l2)<uint64(cV){goto a1
}
if B==N{goto a2
}
a9=B+1
cW= *_i64(a,uint32(cf+base.I32_wrap_i64(a9)<<3))
if uint64(l2)<uint64(cW){t=B
goto f
}
P=a9
ar=aq
a3:if uint64(P)<uint64(ar){O=P
aq=ar
goto a0
}
t=P
f:aW= *_i32(a,uint32(p))
dK= *_i32(a,uint32(p)+4)
al=base.I32_wrap_i64(t)
cX= *_i64(a,uint32(dK+al<<3))
ba=l2-cX
if ba!=0{goto a4
}
cg=al-1
bb= *_i64(a,uint32(aW+cg<<4)+8)
as=bb
Q=t
bc=bb
ch=cg
a5:if uint64(l2)<uint64(bc-as){goto a6
}
o=Fn37452(m,aW,Q,l0)
a=m.M
if o==0{goto g
}
dL= *_i32(a,uint32(o))
*_i64(a,uint32(dL+ch<<4)+8)=as
dM= *_i32(a,uint32(o)+4)
dN= *_i32(a,uint32(o)+8)
*_i64(a,uint32(dM+dN<<3))=l2
*_i32(a,uint32(p)+40)=o
*_i64(a,uint32(p)+32)=Q
*_i32(a,uint32(o)+40)=p
*_i64(a,uint32(o)+48)=l2
*_i64(a,uint32(o)+32)=Q
bd= *_i64(a,uint32(p)+24)
at= *_i64(a,uint32(o)+8)
if uint64(bd)<uint64(at){goto a7
}
be=at
a8: *_i64(a,uint32(o)+24)=be
am=o
bf=at
a9: *_i64(a,uint32(am)+64)=bf
*_i64(a,uint32(am)+56)=l2
*_i32(a,uint32(l0)+52)=am
b=0
goto a
v:f=Fn38022(m,72)
a=m.M
if f!=0{goto ba
}
bb: *_i32(a,uint32(l0)+52)=0
goto b
bc: *_i32(a,uint32(l0)+52)=f
ap=0
*_i64(a,uint32(aU))=ap
*_i64(a,uint32(f)+56)=ap
*_i64(a,uint32(f)+64)=ap
b=d
goto a
ba: *_i32(a,uint32(f)+40)=0
r=0
*_i64(a,uint32(f)+32)=r
*_i64(a,uint32(f)+24)=r
*_i64(a,uint32(f)+16)=r
*_i64(a,uint32(f)+8)=r
*_i64(a,uint32(f))=r
*_i64(a,uint32(f)+48)=r
*_i64(a,uint32(f)+56)=r
aU=Fn38022(m,8)
a=m.M
*_i32(a,uint32(f)+4)=aU
if aU!=0{goto bc
}
Fn38023(m,f)
a=m.M
if l0!=0{goto bd
}
be:goto bb
bd: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=14
goto be
bf: *_i64(a,uint32(aV))=0
am=l
bf=d
goto a9
aX:l=Fn38022(m,72)
a=m.M
if l==0{goto g
}
*_i32(a,uint32(l)+40)=0
s=0
*_i64(a,uint32(l)+32)=s
*_i64(a,uint32(l)+24)=s
*_i64(a,uint32(l)+16)=s
*_i64(a,uint32(l)+8)=s
*_i64(a,uint32(l))=s
*_i64(a,uint32(l)+48)=s
*_i64(a,uint32(l)+56)=s
aV=Fn38022(m,8)
a=m.M
*_i32(a,uint32(l)+4)=aV
if aV!=0{goto bf
}
Fn38023(m,l)
a=m.M
ao=14
goto c
aY:ao=18
goto c
aZ:ao=29
goto c
a1:P=O
ar=B-1
goto a3
a2:t=N
goto f
a4:cY= *_i64(a,uint32(aW+al<<4)+8)
as=ba
Q=t+1
bc=cY
ch=al
goto a5
a6:ao=28
goto c
a7:be=bd
goto a8
aV:ci= *_i32(a,uint32(g)+40)
if ci==0{goto bg
}
*_i32(a,uint32(ci)+40)=0
dO= *_i32(a,uint32(g)+40)
*_i64(a,uint32(dO)+32)=0
bg= *_i64(a,uint32(g)+24)
bh= *_i64(a,uint32(g)+32)
if uint64(bh)<uint64(bg){goto bh
}
au=bh
bi: *_i64(a,uint32(g)+24)=au
R=au
bj:c0= *_i64(a,uint32(g)+8)
if uint64(R)<uint64(c0){goto bk
}
bl:dR= *_i32(a,uint32(g))
Fn38023(m,dR)
a=m.M
dS= *_i32(a,uint32(g)+4)
Fn38023(m,dS)
a=m.M
Fn38023(m,g)
a=m.M
goto aW
bg:cZ= *_i64(a,uint32(g)+24)
R=cZ
goto bj
bh:au=bg
goto bi
bk:bi=R
aX=base.I32_wrap_i64(R)<<4
bm:dP= *_i32(a,uint32(g))
dQ= *_i32(a,uint32(dP+aX))
Fn38023(m,dQ)
a=m.M
bj=bi+1
c1= *_i64(a,uint32(g)+8)
if uint64(bj)<uint64(c1){bi=bj
aX=aX+16
goto bm
}
goto bl
aT:dU= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=dU
dV= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+4)=dV
bk=8
goto aU
aP:cj= *_i32(a,uint32(h)+40)
if cj==0{goto bn
}
*_i32(a,uint32(cj)+40)=0
dW= *_i32(a,uint32(h)+40)
*_i64(a,uint32(dW)+32)=0
bl= *_i64(a,uint32(h)+24)
bm= *_i64(a,uint32(h)+32)
if uint64(bm)<uint64(bl){goto bo
}
av=bm
bp: *_i64(a,uint32(h)+24)=av
S=av
bq:c3= *_i64(a,uint32(h)+8)
if uint64(S)<uint64(c3){goto br
}
bs:dZ= *_i32(a,uint32(h))
Fn38023(m,dZ)
a=m.M
d0= *_i32(a,uint32(h)+4)
Fn38023(m,d0)
a=m.M
Fn38023(m,h)
a=m.M
goto aQ
bn:c2= *_i64(a,uint32(h)+24)
S=c2
goto bq
bo:av=bl
goto bp
br:bn=S
aY=base.I32_wrap_i64(S)<<4
bt:dX= *_i32(a,uint32(h))
dY= *_i32(a,uint32(dX+aY))
Fn38023(m,dY)
a=m.M
bo=bn+1
c4= *_i64(a,uint32(h)+8)
if uint64(bo)<uint64(c4){bn=bo
aY=aY+16
goto bt
}
goto bs
aR:ck= *_i32(a,uint32(i)+40)
if ck==0{goto bu
}
*_i32(a,uint32(ck)+40)=0
d1= *_i32(a,uint32(i)+40)
*_i64(a,uint32(d1)+32)=0
bp= *_i64(a,uint32(i)+24)
bq= *_i64(a,uint32(i)+32)
if uint64(bq)<uint64(bp){goto bv
}
aw=bq
bw: *_i64(a,uint32(i)+24)=aw
T=aw
bx:c6= *_i64(a,uint32(i)+8)
if uint64(T)<uint64(c6){goto by
}
bz:d4= *_i32(a,uint32(i))
Fn38023(m,d4)
a=m.M
d5= *_i32(a,uint32(i)+4)
Fn38023(m,d5)
a=m.M
Fn38023(m,i)
a=m.M
goto aS
bu:c5= *_i64(a,uint32(i)+24)
T=c5
goto bx
bv:aw=bp
goto bw
by:br=T
aZ=base.I32_wrap_i64(T)<<4
bA:d2= *_i32(a,uint32(i))
d3= *_i32(a,uint32(d2+aZ))
Fn38023(m,d3)
a=m.M
bs=br+1
c7= *_i64(a,uint32(i)+8)
if uint64(bs)<uint64(c7){br=bs
aZ=aZ+16
goto bA
}
goto bz
aO:if l0!=0{goto bB
}
bC:goto b
bB: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=18
goto bC
aD:if l0!=0{goto bD
}
bE:goto b
bD: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=18
goto bE
aE:u=l2
goto aF
aG:ay=u
goto aH
aI:w=4294967295
goto aJ
aK:d8= *_i32(a,uint32(co))
base.MemoryCopy(m,l1,d8+base.I32_wrap_i64(ax),cp)
goto aL
aM:cr=cq
az=by
U=w
bF:bz=u-U
cs=base.I32_wrap_i64(az)<<4
ct=cr+cs
bA= *_i64(a,uint32(ct)+8)
if uint64(bz)<uint64(bA){goto bG
}
aA=bA
bH:if 4294967295<=uint64(aA){goto bI
}
V=aA
bJ:cu=base.I32_wrap_i64(V)
if cu!=0{goto bK
}
bL:cv= *_i32(a,uint32(q))
df= *_i64(a,uint32(cv+cs)+8)
bB=az+base.I64_extend_i32_u(base.B2i32(V==df))
aB=U+V
if uint64(aB)<uint64(u){cr=cv
az=bB
U=aB
goto bF
}
bC=bB
aC=aB
goto aN
bG:aA=bz
goto bH
bI:V=4294967295
goto bJ
bK:d9= *_i32(a,uint32(ct))
base.MemoryCopy(m,l1+base.I32_wrap_i64(U),d9,cu)
goto bL
aA:Fn38023(m,n)
a=m.M
if l0!=0{goto bM
}
bN:b=bD
goto a
bM: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=14
goto bN
aB:cx= *_i32(a,uint32(j)+40)
if cx==0{goto bO
}
*_i32(a,uint32(cx)+40)=0
ea= *_i32(a,uint32(j)+40)
*_i64(a,uint32(ea)+32)=0
bE= *_i64(a,uint32(j)+24)
bF= *_i64(a,uint32(j)+32)
if uint64(bF)<uint64(bE){goto bP
}
aD=bF
bQ: *_i64(a,uint32(j)+24)=aD
W=aD
bR:di= *_i64(a,uint32(j)+8)
if uint64(W)<uint64(di){goto bS
}
bT:ed= *_i32(a,uint32(j))
Fn38023(m,ed)
a=m.M
ee= *_i32(a,uint32(j)+4)
Fn38023(m,ee)
a=m.M
Fn38023(m,j)
a=m.M
goto aC
bO:dh= *_i64(a,uint32(j)+24)
W=dh
goto bR
bP:aD=bE
goto bQ
bS:bG=W
a1=base.I32_wrap_i64(W)<<4
bU:eb= *_i32(a,uint32(j))
ec= *_i32(a,uint32(eb+a1))
Fn38023(m,ec)
a=m.M
bH=bG+1
dj= *_i64(a,uint32(j)+8)
if uint64(bH)<uint64(dj){bG=bH
a1=a1+16
goto bU
}
goto bT
ay:cy= *_i32(a,uint32(k)+40)
if cy==0{goto bV
}
*_i32(a,uint32(cy)+40)=0
ef= *_i32(a,uint32(k)+40)
*_i64(a,uint32(ef)+32)=0
bI= *_i64(a,uint32(k)+24)
bJ= *_i64(a,uint32(k)+32)
if uint64(bJ)<uint64(bI){goto bW
}
aE=bJ
bX: *_i64(a,uint32(k)+24)=aE
X=aE
bY:dl= *_i64(a,uint32(k)+8)
if uint64(X)<uint64(dl){goto bZ
}
b0:ei= *_i32(a,uint32(k))
Fn38023(m,ei)
a=m.M
ej= *_i32(a,uint32(k)+4)
Fn38023(m,ej)
a=m.M
Fn38023(m,k)
a=m.M
goto az
bV:dk= *_i64(a,uint32(k)+24)
X=dk
goto bY
bW:aE=bI
goto bX
bZ:bK=X
a2=base.I32_wrap_i64(X)<<4
b1:eg= *_i32(a,uint32(k))
eh= *_i32(a,uint32(eg+a2))
Fn38023(m,eh)
a=m.M
bL=bK+1
dm= *_i64(a,uint32(k)+8)
if uint64(bL)<uint64(dm){bK=bL
a2=a2+16
goto b1
}
goto b0
j:if C<0{goto i
}
if uint64(C)<=uint64(bM){D=C
goto at
}
goto i
aq:dq= *_i64(a,uint32(l1))
C=dq
goto j
as:dp= *_i64(a,uint32(l1))
C=dp+bM
goto j
ar:do= *_i64(a,uint32(l1))
C=do+dn
goto j
av:aG=E-1
aa=Z
goto ax
aw:F=Y
goto e
k:if G<0{goto h
}
if uint64(G)<=uint64(bP){H=G
goto ak
}
goto h
ah:dw= *_i64(a,uint32(l1))
G=dw
goto k
aj:dv= *_i64(a,uint32(l1))
G=dv+bP
goto k
ai:du= *_i64(a,uint32(l1))
G=du+dt
goto k
am:aI=I-1
ad=ac
goto ao
an:J=ab
goto d
af:if l0!=0{goto b2
}
b3:goto b
b2: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=18
goto b3
ac: *_i32(a,uint32(l0)+4)=61
*_i32(a,uint32(l0))=30
goto ad
aa: *_i32(a,uint32(l0)+4)=61
*_i32(a,uint32(l0))=30
goto ab
I:if l0!=0{goto b4
}
b5:b= -1
goto a
b4: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=18
goto b5
J:if l0!=0{goto b6
}
b7:goto b
b6: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=18
goto b7
K:an=c+16
if K==0{goto b8
}
bZ=K
b9:ag=bZ
ca:if uint64(ag)<uint64(af){ag=ag<<1
goto ca
}
*_i64(a,uint32(e)+72)=K+1
b0=16
L=ag-K
if L!=0{goto cb
}
cc:a5=1
m:if a5!=0{goto cd
}
ce:if l0!=0{goto cf
}
cg:goto b
b8:bZ=16
goto b9
ch:dD= *_i64(a,uint32(c)+8)
aM=dD
goto L
cb:b1= *_i64(a,uint32(an))
ah=b1+L
if uint64(b1)<=uint64(ah){goto ci
}
cj:cF=0
Fn37398(m,l0,14,cF)
a=m.M
a5=cF
goto m
ck:eq= *_i32(a,uint32(c))
cG=Fn38025(m,eq,base.I32_wrap_i64(b0*ah))
a=m.M
if cG==0{goto cl
}
*_i64(a,uint32(an))=ah
*_i32(a,uint32(c))=cG
goto cc
ci:dA=base.I64_div_u_s(int64(4294967295),b0)
if uint64(ah)<=uint64(dA){goto ck
}
goto cj
cl:cH=0
Fn37398(m,l0,14,cH)
a=m.M
a5=cH
goto m
cd:cI=e+72
b2=8
if L!=0{goto cm
}
cn:a6=1
n:if a6!=0{goto ch
}
dC= *_i64(a,uint32(an))
*_i64(a,uint32(an))=dC-L
goto ce
cm:b3= *_i64(a,uint32(cI))
ai=b3+L
if uint64(b3)<=uint64(ai){goto co
}
cp:cJ=0
Fn37398(m,l0,14,cJ)
a=m.M
a6=cJ
goto n
cq:er= *_i32(a,uint32(a4))
cK=Fn38025(m,er,base.I32_wrap_i64(b2*ai))
a=m.M
if cK==0{goto cr
}
*_i64(a,uint32(cI))=ai
*_i32(a,uint32(a4))=cK
goto cn
co:dB=base.I64_div_u_s(int64(4294967295),b2)
if uint64(ai)<=uint64(dB){goto cq
}
goto cp
cr:cL=0
Fn37398(m,l0,14,cL)
a=m.M
a6=cL
goto n
cf: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=14
goto cg
M:es= *_i32(a,uint32(a4))
a7=es
goto l
O:if l0!=0{goto cs
}
ct:goto b
cs: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=14
goto ct
P:ak=0
cd=b7
ce=aP
goto Z
R:aR=b8
goto S
T:y=4294967295
goto U
V:ev= *_i32(a,uint32(cR))
base.MemoryCopy(m,ev+base.I32_wrap_i64(x),l1+base.I32_wrap_i64(aj),cS)
goto W
X:cb=0
goto Y
F: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=28
goto b
G: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=ao
goto H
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
