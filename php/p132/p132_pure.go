//go:build !arm64 && !amd64

package p132
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p131"
"unsafe"
)
func Fn1618(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var a1,e,a2,af,ag,a3,a4,p,j,ah,a5,a6,a7,a8,ai,aj int32
var a9,ba,bb,d,b,q,ak,bc,al,am,bd,be,bf,bg,an,r int32
var bh,ao,bi,bj,bk,ap,B,aq,ar,as,at,bl,bm,au,av,bn int32
var bo,bp,C,bq,br,bs,f,bt,aw,bu,bv,c,D,bw,bx,E int32
var by,ax,s,F,bz,bA,ay,G,H,bB,bC,az,aA,I,aB,k int32
var J,bD,bE,K,bF,aC,t,L,bG,bH,aD,N,O,bI,bJ,aE int32
var aF,P,aG,u,bK,aH,Q,aI,R,aJ,bL,l,S,bM,bN,T int32
var bO,aK,v,U,bP,bQ,aL,V,W,bR,bS,aM,aN,X,aO,Y int32
var bT,aP,aQ,bU,bV,Z,bW,bX,w,aR,bY,bZ,b0,aS,b1,aT int32
var n,b2,b3,b4,b5,aU,b6,x,h,aa,y,aV,b7,b8,ab,b9 int32
var ca,cb,cc,cd,z,ce,cf,cg,aW,ch,aX,o,ci,cj,ck,cl int32
var aY,cm,ac,i,ad,A,aZ,cn,co,ae,cp,cq,cr,g,cs,ct int32
var cu,a0,cv int32
_,_=bi,bu
a1=m.G0
e=a1-96
m.G0=e
*_i32(a,uint32(e)+88)=0
a2= *_i32(a,uint32(l0)+28)
if l2&1!=0{goto w
}
af=27972584
x:ag= *_i32(a,uint32(af))
*_i32(a,uint32(e)+76)=ag
*_i32(a,uint32(e)+68)=ag
*_i32(a,uint32(e)+72)=e+88
*_i32(a,uint32(e)+64)=e+92
a3=Fn11538(m,a2,9602951,e- -64)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3== -1{goto b
}
p= *_i32(a,uint32(l0)+16)
j=p-16
ah= *_i32(a,uint32(j))
if ah==0{goto y
}
a8= *_i32(a,uint32(e)+92)
ai= *_i32(a,uint32(a8))
aj= *_i32(a,uint32(ai-16))
if aj==0{goto z
}
d= *_i32(a,uint32(ah))
b= *_i32(a,uint32(aj))
q= *_i32(a,uint32(e)+88)
if l2&1!=0{goto A
}
ap= *_i32(a,uint32(d)+4)
if(base.B2i32(14<uint32(ap))|int32(base.Ui32(int32(10855))>>(uint(ap)%32)))&1==0{goto B
}
B=p-12
aq= *_i32(a,uint32(B))
if aq!=0{goto C
}
D:as=10401464
E:at=int32(*_u8(a,uint32(as)+9))
bl=Fn1619(m,d,b,at,1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{goto F
}
if q==0{goto G
}
au= *_i32(a,uint32(q))
av= *_i32(a,uint32(au-16))
if av==0{goto H
}
C= *_i32(a,uint32(av))
bq= *_i32(a,uint32(C)+20)
if d!=bq{goto I
}
if C!=b{f=C
goto g
}
bs= *_i32(a,uint32(b)+24)
f=bs
g:bt= *_i32(a,uint32(b)+32)
if bt!=0{goto d
}
aw= *_i32(a,uint32(d)+32)
if aw==0{goto d
}
bu=Fn15390(m,b,aw)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
c= *_i32(a,uint32(B))
if c==0{goto f
}
D=Fn1729(m,b)
a=m.M
if D!=0{goto J
}
K:E=1
by= *_i32(a,uint32(b)+4)
if by!=E{I=E
goto h
}
ax= *_i32(a,uint32(b)+44)
if ax==0{I=E
goto h
}
s=ax
L:F=Fn1729(m,s)
a=m.M
if F==0{goto i
}
bz= *_i32(a,uint32(F)+4)
if bz!=0{goto i
}
*_i32(a,uint32(F)+4)=c
bA= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bA+1
i:ay= *_i32(a,uint32(s)+12)
if ay!=0{goto M
}
N:aA= *_i32(a,uint32(s)+24)
if aA!=0{s=aA
goto L
}
I=1
h:aB=I
O:if aB==0{goto d
}
k= *_i32(a,uint32(b)+12)
if k==0{goto d
}
J=Fn1729(m,k)
a=m.M
if J!=0{goto P
}
Q:K=1
bF= *_i32(a,uint32(k)+4)
if bF!=K{P=K
goto j
}
aC= *_i32(a,uint32(k)+44)
if aC==0{P=K
goto j
}
t=aC
R:L=Fn1729(m,t)
a=m.M
if L==0{goto k
}
bG= *_i32(a,uint32(L)+4)
if bG!=0{goto k
}
*_i32(a,uint32(L)+4)=c
bH= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bH+1
k:aD= *_i32(a,uint32(t)+12)
if aD!=0{goto S
}
T:aF= *_i32(a,uint32(t)+24)
if aF!=0{t=aF
goto R
}
P=1
j:aG=P
U:if aG==0{goto d
}
u=k
V:bK= *_i32(a,uint32(u)+4)
if bK==1{goto W
}
X:Q=u
Y:aI= *_i32(a,uint32(Q)+24)
if aI!=0{l=aI
goto l
}
R= *_i32(a,uint32(Q)+20)
if R==b{goto d
}
if R!=0{Q=R
goto Y
}
aJ=0
Fn13876(m,aJ,9479599,aJ)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
d:Y= *_i32(a,uint32(B))
if Y==0{goto f
}
bT= *_i32(a,uint32(Y)+8)
aP=bT+1
if aP==0{goto f
}
*_i32(a,uint32(Y)+8)=aP
f:aQ= *_i32(a,uint32(b)+20)
if f!=0{goto Z
}
if aQ!=0{goto aa
}
ab:cd= *_i32(a,uint32(b)+4)
switch cd-2{case 0:goto ac
case 1:goto ad
default:case 9:goto ae
}
m:ae=Fn15399(m,d,b)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if ae==0{goto e
}
cq= *_i32(a,uint32(d)+32)
Fn1775(m,cq,ae)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
g=ae
c:Fn1735(m,g,l1,j)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
b:m.G0=e+96
return
w:af=27972648
goto x
a:return
y:a5= *_i32(a,uint32(p)+16)
a6= *_i32(a,uint32(a5)+4)
*_i32(a,uint32(e))=a6
Fn13876(m,0,9202913,e)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto b
z:a9= *_i32(a,uint32(ai)+16)
ba= *_i32(a,uint32(a9)+4)
*_i32(a,uint32(e)+16)=ba
Fn13876(m,0,9202913,e+16)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto b
A:ak= *_i32(a,uint32(d)+4)
if(base.B2i32(13<uint32(ak))|int32(base.Ui32(int32(5629))>>(uint(ak)%32)))&1!=0{goto af
}
if q!=0{goto ag
}
an=0
ah:r= *_i32(a,uint32(p-12))
if r==0{goto n
}
bh= *_i32(a,uint32(r)+8)
ao=bh+1
if ao==0{goto n
}
*_i32(a,uint32(r)+8)=ao
n:bi=Fn1717(m,r,b,d,an)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn1735(m,b,l1,j)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto b
af:Fn1428(m,3,1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
ag:al= *_i32(a,uint32(q))
am= *_i32(a,uint32(al-16))
if am!=0{bg= *_i32(a,uint32(am))
an=bg
goto ah
}
bd= *_i32(a,uint32(al)+16)
be= *_i32(a,uint32(bd)+4)
*_i32(a,uint32(e)+32)=be
Fn13876(m,0,9202913,e+32)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto b
B: *_i32(a,uint32(l1)+8)=2
goto b
C:ar= *_i32(a,uint32(aq)+4)
if ar!=0{as=ar
goto E
}
goto D
F: *_i32(a,uint32(l1)+8)=2
goto b
G:f=0
goto g
H:bn= *_i32(a,uint32(au)+16)
bo= *_i32(a,uint32(bn)+4)
*_i32(a,uint32(e)+48)=bo
Fn13876(m,0,9202913,e+48)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto b
I:Fn1428(m,8,at)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
J:bw= *_i32(a,uint32(D)+4)
if bw==0{*_i32(a,uint32(D)+4)=c
bx= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bx+1
goto K
}
aB=0
goto O
M:G=ay
ai:H=Fn1729(m,G)
a=m.M
if H==0{goto o
}
bB= *_i32(a,uint32(H)+4)
if bB!=0{goto o
}
*_i32(a,uint32(H)+4)=c
bC= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bC+1
o:az= *_i32(a,uint32(G)+24)
if az!=0{G=az
goto ai
}
goto N
P:bD= *_i32(a,uint32(J)+4)
if bD==0{*_i32(a,uint32(J)+4)=c
bE= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bE+1
goto Q
}
aG=0
goto U
S:N=aD
aj:O=Fn1729(m,N)
a=m.M
if O==0{goto p
}
bI= *_i32(a,uint32(O)+4)
if bI!=0{goto p
}
*_i32(a,uint32(O)+4)=c
bJ= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bJ+1
p:aE= *_i32(a,uint32(N)+24)
if aE!=0{N=aE
goto aj
}
goto T
l:S=Fn1729(m,l)
a=m.M
if S!=0{goto ak
}
al:T=1
bO= *_i32(a,uint32(l)+4)
if bO!=T{X=T
goto q
}
aK= *_i32(a,uint32(l)+44)
if aK==0{X=T
goto q
}
v=aK
am:U=Fn1729(m,v)
a=m.M
if U==0{goto r
}
bP= *_i32(a,uint32(U)+4)
if bP!=0{goto r
}
*_i32(a,uint32(U)+4)=c
bQ= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bQ+1
r:aL= *_i32(a,uint32(v)+12)
if aL!=0{goto an
}
ao:aN= *_i32(a,uint32(v)+24)
if aN!=0{v=aN
goto am
}
X=1
q:aO=X
ap:if aO!=0{u=l
goto V
}
goto d
W:aH= *_i32(a,uint32(u)+12)
if aH!=0{l=aH
goto l
}
goto X
ak:bM= *_i32(a,uint32(S)+4)
if bM==0{*_i32(a,uint32(S)+4)=c
bN= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bN+1
goto al
}
aO=0
goto ap
an:V=aL
aq:W=Fn1729(m,V)
a=m.M
if W==0{goto s
}
bR= *_i32(a,uint32(W)+4)
if bR!=0{goto s
}
*_i32(a,uint32(W)+4)=c
bS= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bS+1
s:aM= *_i32(a,uint32(V)+24)
if aM!=0{V=aM
goto aq
}
goto ao
e:a0=0
Fn13876(m,a0,8968234,a0)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto b
ar:Fn1735(m,b,l1,j)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto b
as:Fn1735(m,b,l1,j)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto b
Z:if aQ!=0{goto at
}
au:bV= *_i32(a,uint32(b)+4)
switch bV-2{case 0:goto av
case 1:goto aw
default:case 9:goto ax
}
t:ab=Fn15397(m,f,b)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if ab==0{goto e
}
ca= *_i32(a,uint32(d)+32)
Fn1775(m,ca,ab)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
g=ab
goto c
at:Fn15401(m,b)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto au
ax:x= *_i32(a,uint32(b)+16)
h= *_i32(a,uint32(b)+12)
if h!=0{goto ay
}
az:b7= *_i32(a,uint32(d)+32)
Fn1776(m,b7,h,x)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
g=h
goto c
av:bZ= *_i32(a,uint32(f)+20)
b0= *_i32(a,uint32(b)+8)
aS= *_i32(a,uint32(b)+36)
if aS!=0{goto aA
}
aT=0
aB:n=Fn15437(m,bZ,b0,aT)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if n==0{goto u
}
b3= *_i32(a,uint32(n)+4)
if b3==16{goto u
}
if n==b{goto as
}
Fn15401(m,n)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn447(m,n)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
u:aU=Fn15397(m,f,b)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if aU!=0{g=aU
goto c
}
goto e
aw:Z= *_i32(a,uint32(f)+28)
bW= *_i32(a,uint32(f)+4)
if bW!=3{goto aC
}
aD: *_i32(a,uint32(b)+28)=Z
*_i32(a,uint32(f)+28)=b
*_i32(a,uint32(b)+24)=f
w= *_i32(a,uint32(f)+20)
*_i32(a,uint32(b)+20)=w
aR= *_i32(a,uint32(b)+28)
if aR!=0{goto aE
}
aF:if w==0{goto aG
}
bY= *_i32(a,uint32(w)+12)
if f!=bY{goto aH
}
*_i32(a,uint32(w)+12)=b
g=b
goto c
aC:if Z==0{goto t
}
bX= *_i32(a,uint32(Z)+4)
if bX!=3{goto t
}
goto aD
aE: *_i32(a,uint32(aR)+24)=b
goto aF
aG:g=b
goto c
aH:g=b
goto c
aA:b1= *_i32(a,uint32(aS)+8)
aT=b1
goto aB
ay:aa= *_i32(a,uint32(f)+28)
if aa==0{goto aI
}
*_i32(a,uint32(aa)+24)=h
aJ: *_i32(a,uint32(h)+28)=aa
*_i32(a,uint32(x)+24)=f
*_i32(a,uint32(f)+28)=x
y=h
aK: *_i32(a,uint32(y)+20)=d
if y==x{goto aL
}
aV= *_i32(a,uint32(y)+24)
if aV!=0{y=aV
goto aK
}
aL: *_i64(a,uint32(b)+12)=0
goto az
aI: *_i32(a,uint32(d)+12)=h
goto aJ
aa:Fn15401(m,b)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto ab
ae:ac= *_i32(a,uint32(b)+16)
i= *_i32(a,uint32(b)+12)
if i!=0{goto aM
}
aN:cn= *_i32(a,uint32(d)+32)
Fn1776(m,cn,i,ac)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
g=i
goto c
ac:cg= *_i32(a,uint32(b)+8)
aW= *_i32(a,uint32(b)+36)
if aW!=0{goto aO
}
aX=0
aP:o=Fn15437(m,d,cg,aX)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if o==0{goto v
}
cj= *_i32(a,uint32(o)+4)
if cj==16{goto v
}
if o==b{goto ar
}
Fn15401(m,o)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
Fn447(m,o)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
v:aY=Fn15399(m,d,b)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if aY==0{goto e
}
g=aY
goto c
ad:z= *_i32(a,uint32(d)+16)
if z==0{goto m
}
ce= *_i32(a,uint32(z)+4)
if ce!=3{goto m
}
*_i32(a,uint32(b)+20)=d
cf= *_i32(a,uint32(d)+12)
if cf!=0{*_i32(a,uint32(b)+28)=z
*_i32(a,uint32(z)+24)=b
*_i32(a,uint32(d)+16)=b
g=b
goto c
}
*_i32(a,uint32(d)+16)=b
*_i32(a,uint32(d)+12)=b
g=b
goto c
aO:ch= *_i32(a,uint32(aW)+8)
aX=ch
goto aP
aM:ad= *_i32(a,uint32(d)+16)
if ad==0{goto aQ
}
*_i32(a,uint32(ad)+24)=i
aR: *_i32(a,uint32(d)+16)=ac
*_i32(a,uint32(i)+28)=ad
A=i
aS: *_i32(a,uint32(A)+20)=d
if A==ac{goto aT
}
aZ= *_i32(a,uint32(A)+24)
if aZ!=0{A=aZ
goto aS
}
aT: *_i64(a,uint32(b)+12)=0
goto aN
aQ: *_i32(a,uint32(d)+12)=i
goto aR
}
func Fn2887(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,ad,b,i,t,u,k,j,ae,af,ag,ah,ai,aj,ak,al int32
var am,an,ao,ap,E,aq,ar,as,F,G,H,c,v,w,l,I int32
var d,at,au,av,aw,ax,ay,q,az,J,aA,K,aB,L,aC,N int32
var O,aD,aE,aF,P,Q,R,e,x,y,n,f,aG,aH,aI,aJ int32
var S,aK,aL,aM,T,aN,z,aO,aP,aQ,aR,aS,U,aT,aU,V int32
var W,g,A,B,o,h,aV,aW,aX,aY,aZ,a0,p,a1,X,a2 int32
var C,a3,r,a4,Y,Z,a5,s,aa,a6,ab,ac,a7,a8,a9,ba int32
var bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm int32
var bn,bo,bp,bq int64
D=0
ad=m.G0
b=ad-160
m.G0=b
base.MemoryCopy(m,b,l1,int32(128))
bn= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+152)=bn
bo= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+144)=bo
bp= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+136)=bp
bq= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+128)=bq
i=D
t=D
u=b
for{k=b+128
j=2
ae= *_i32(a,uint32(u))
af=int32(*_i16(a,uint32(i)+uint32(_consts[0])))
ag= *_i32(a,uint32(k+af<<(uint(j)%32)))
ah=int32(*_i16(a,uint32(i)+uint32(_consts[1])))
ai= *_i32(a,uint32(k+ah<<(uint(j)%32)))
aj=int32(*_i16(a,uint32(i)+uint32(_consts[2])))
ak= *_i32(a,uint32(k+aj<<(uint(j)%32)))
al=int32(*_i16(a,uint32(i)+uint32(_consts[3])))
am= *_i32(a,uint32(k+al<<(uint(j)%32)))
an=int32(*_i16(a,uint32(i)+uint32(_consts[4])))
ao= *_i32(a,uint32(k+an<<(uint(j)%32)))
ap=int32(*_i16(a,uint32(i)+uint32(_consts[5])))
E= *_i32(a,uint32(k+ap<<(uint(j)%32)))
aq=int32(*_i16(a,uint32(i)+uint32(_consts[6])))
ar= *_i32(a,uint32(k+aq<<(uint(j)%32)))
as=int32(*_i16(a,uint32(i)+uint32(_consts[7])))
F= *_i32(a,uint32(k+as<<(uint(j)%32)))
*_i32(a,uint32(k+(t^-1)&7<<(uint(j)%32)))=ae+base.I32_rotl(ag,int32(21))+base.I32_rotl(ai&ak^(am&ao^E&ar)^F&E^F,int32(25))
G=i+j
if G!=64{i=G
t=t+1
u=u+4
continue
}
break
break
}
H=0
c=H
v=21274736
w=H
for{l=b+128
I= -1
d=2
at= *_i32(a,uint32(v))
au=int32(*_i16(a,uint32(c)+uint32(_consts[8])))
av= *_i32(a,uint32(b+au<<(uint(d)%32)))
aw=int32(*_i16(a,uint32(c)+uint32(_consts[0])))
ax= *_i32(a,uint32(l+aw<<(uint(d)%32)))
ay=int32(*_i16(a,uint32(c)+uint32(_consts[6])))
q= *_i32(a,uint32(l+ay<<(uint(d)%32)))
az=int32(*_i16(a,uint32(c)+uint32(_consts[3])))
J= *_i32(a,uint32(l+az<<(uint(d)%32)))
aA=int32(*_i16(a,uint32(c)+uint32(_consts[7])))
K= *_i32(a,uint32(l+aA<<(uint(d)%32)))
aB=int32(*_i16(a,uint32(c)+uint32(_consts[1])))
L= *_i32(a,uint32(l+aB<<(uint(d)%32)))
aC=int32(*_i16(a,uint32(c)+uint32(_consts[4])))
N= *_i32(a,uint32(l+aC<<(uint(d)%32)))
O=N&L
aD=int32(*_i16(a,uint32(c)+uint32(_consts[5])))
aE= *_i32(a,uint32(l+aD<<(uint(d)%32)))
aF=int32(*_i16(a,uint32(c)+uint32(_consts[2])))
P= *_i32(a,uint32(l+aF<<(uint(d)%32)))
*_i32(a,uint32(l+(w^I)&7<<(uint(d)%32)))=at+(av+base.I32_rotl(ax,int32(21)))+base.I32_rotl(q&(J&(K^I))^L&J^O&q^N&K^aE&q^P&q^O^P,int32(25))
Q=c+d
if Q!=64{c=Q
v=v+4
w=w+1
continue
}
break
break
}
R=0
e=R
x=R
y=21274928
for{n=b+128
f=2
aG= *_i32(a,uint32(y))
aH=int32(*_i16(a,uint32(e)+uint32(_consts[9])))
aI= *_i32(a,uint32(b+aH<<(uint(f)%32)))
aJ=int32(*_i16(a,uint32(e)+uint32(_consts[1])))
S= *_i32(a,uint32(n+aJ<<(uint(f)%32)))
aK=int32(*_i16(a,uint32(e)+uint32(_consts[5])))
aL= *_i32(a,uint32(n+aK<<(uint(f)%32)))
aM=int32(*_i16(a,uint32(e)+uint32(_consts[7])))
T= *_i32(a,uint32(n+aM<<(uint(f)%32)))
aN=int32(*_i16(a,uint32(e)+uint32(_consts[3])))
z= *_i32(a,uint32(n+aN<<(uint(f)%32)))
aO=int32(*_i16(a,uint32(e)+uint32(_consts[2])))
aP= *_i32(a,uint32(n+aO<<(uint(f)%32)))
aQ=int32(*_i16(a,uint32(e)+uint32(_consts[6])))
aR= *_i32(a,uint32(n+aQ<<(uint(f)%32)))
aS=int32(*_i16(a,uint32(e)+uint32(_consts[4])))
U= *_i32(a,uint32(n+aS<<(uint(f)%32)))
aT=int32(*_i16(a,uint32(e)+uint32(_consts[0])))
aU= *_i32(a,uint32(n+aT<<(uint(f)%32)))
*_i32(a,uint32(n+(x^-1)&7<<(uint(f)%32)))=aG+(aI+(base.I32_rotl(S&aL^T&S&z^aP&T^aR&z^U&z^U,int32(25))+base.I32_rotl(aU,int32(21))))
V=e+f
if V!=64{e=V
x=x+1
y=y+4
continue
}
break
break
}
W=0
g=W
A=21275120
B=W
for{o=b+128
h=2
aV= *_i32(a,uint32(A))
aW=int32(*_i16(a,uint32(g)+uint32(_consts[10])))
aX= *_i32(a,uint32(b+aW<<(uint(h)%32)))
aY=int32(*_i16(a,uint32(g)+uint32(_consts[0])))
aZ= *_i32(a,uint32(o+aY<<(uint(h)%32)))
a0=int32(*_i16(a,uint32(g)+uint32(_consts[7])))
p= *_i32(a,uint32(o+a0<<(uint(h)%32)))
a1=int32(*_i16(a,uint32(g)+uint32(_consts[6])))
X= *_i32(a,uint32(o+a1<<(uint(h)%32)))
a2=int32(*_i16(a,uint32(g)+uint32(_consts[1])))
C= *_i32(a,uint32(o+a2<<(uint(h)%32)))
a3=int32(*_i16(a,uint32(g)+uint32(_consts[4])))
r= *_i32(a,uint32(o+a3<<(uint(h)%32)))
a4=int32(*_i16(a,uint32(g)+uint32(_consts[2])))
Y= *_i32(a,uint32(o+a4<<(uint(h)%32)))
Z=Y&p
a5=int32(*_i16(a,uint32(g)+uint32(_consts[3])))
s= *_i32(a,uint32(o+a5<<(uint(h)%32)))
aa=r&p
a6=int32(*_i16(a,uint32(g)+uint32(_consts[5])))
ab= *_i32(a,uint32(o+a6<<(uint(h)%32)))
*_i32(a,uint32(o+(B^-1)&7<<(uint(h)%32)))=aV+(aX+base.I32_rotl(aZ,int32(21)))+base.I32_rotl(p&X^C&X&r^Z&C^r&Y^s&aa^s&C^r&s^p&s^ab&p^Z^aa^ab,int32(25))
ac=g+h
if ac!=64{g=ac
A=A+4
B=B+1
continue
}
break
break
}
a7= *_i32(a,uint32(l0))
a8= *_i32(a,uint32(b)+128)
*_i32(a,uint32(l0))=a7+a8
a9= *_i32(a,uint32(l0)+4)
ba= *_i32(a,uint32(b)+132)
*_i32(a,uint32(l0)+4)=a9+ba
bb= *_i32(a,uint32(l0)+8)
bc= *_i32(a,uint32(b)+136)
*_i32(a,uint32(l0)+8)=bb+bc
bd= *_i32(a,uint32(l0)+12)
be= *_i32(a,uint32(b)+140)
*_i32(a,uint32(l0)+12)=bd+be
bf= *_i32(a,uint32(l0)+16)
bg= *_i32(a,uint32(b)+144)
*_i32(a,uint32(l0)+16)=bf+bg
bh= *_i32(a,uint32(l0)+20)
bi= *_i32(a,uint32(b)+148)
*_i32(a,uint32(l0)+20)=bh+bi
bj= *_i32(a,uint32(l0)+24)
bk= *_i32(a,uint32(b)+152)
*_i32(a,uint32(l0)+24)=bj+bk
bl= *_i32(a,uint32(l0)+28)
bm= *_i32(a,uint32(b)+156)
*_i32(a,uint32(l0)+28)=bl+bm
base.MemoryFill(m,b,int32(0),int32(128))
m.G0=b+160
return
}
func Fn4933(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var N,cj,ck,cl,b,cm,aY,cn,co,cp,cq,i,d,cr,cs,aZ int32
var a0,ct,cu,cv,cw,a1,cx,cy,cz,cA,e,a2,cB,cC,Y,x int32
var cD,cE,Z,aa,cF,a3,cG,ab,ac,cH,a4,ad,a5,cI,j,O int32
var a6,a7,cJ,cK,a8,P,a9,ba,bb,bc,bd,y,z,l,cL,be int32
var cM,ae,af,cN,bf,cO,ag,ah,cP,bg,Q,bh,n,A,bi,cQ int32
var cR,cS,cT,o,cU,cV,bj,B,ai,R,cW,aj,ak,C,bk,al int32
var bl,bm,bn,am,cX,bo,bp,bq,cY,p,cZ,c0,c1,br,c2,bs int32
var D,an,S,c3,ao,ap,E,bt,aq,bu,bv,bw,ar,c4,bx,by int32
var bz,c5,q,c6,c7,c8,c9,da,db,bA,f,r,dc,bB,dd,as int32
var at,de,bC,df,au,av,dg,bD,h,bE,dh,di,aw,ax,dj,bF int32
var ay,az,dk,bG,s,bH,dl,bI,dm,dn,aA,F,do,dp,aB,aC int32
var dq,bJ,dr,aD,aE,ds,bK,aF,bL,G,t,dt,bM,aG,du,aH int32
var aI,dv,bN,aJ,dw,aK,aL,dx,bO,T,bP,dy,bQ,bR,u,bS int32
var bT,dz,dA,H,I,v,dB,bU,dC,aM,aN,dD,bV,dE,aO,aP int32
var dF,bW,U,bX,w,V,bY,dG,dH,dI,bZ,b0,b1,aQ,dJ,dK int32
var dL,dM,dN,J,dO,b2,dP,dQ,b3,dR,g,b4,b5,K,dS,b6 int32
var b7,dT,dU,k,L,aR,aS,dV,b8,dW,dX,b9,dY,dZ,d0,d1 int32
var d2,ca,d3,cb,d4,d5,d6,cc,c int32
var d7,d8,cd,ce,aT,cf,aU,W,d9,cg,aV,ch,aW,X,ea,eb int64
var ci,aX int64
_,_,_,_,_=cZ,c6,c8,da,d5
N=0
cj=m.G0
ck=m.G4
if cj-ck<65536{goto A
}
cl=m.G0
b=cl-208
m.G0=b
cm=int32(*_u8(a,uint32(l1)+8))
if cm!=7{goto B
}
cp=int32(*_u8(a,uint32(l2)+8))
if cp==12{goto C
}
i=l2
D:d= *_i32(a,uint32(l1))
cr=Fn13254(m)
a=m.M
cs=m.ExcPending
if cs!=0{goto b
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=cr
aZ= *_i32(a,uint32(d)+24)
if aZ==0{goto E
}
d7= *_i64(a,uint32(d)+40)
if d7!=base.I64_extend_i32_u(aZ){goto F
}
dl=int32(*_u8(a,uint32(i)+8))
if dl!=7{goto G
}
aA=b+200
F= *_i32(a,uint32(d)+20)
do=int32(*_u8(a,uint32(d)+8))
if do&4!=0{goto H
}
if F!=0{goto I
}
*_i32(a,uint32(aA))=0
o:bL=b+184
G= *_i32(a,uint32(d)+20)
t= *_i32(a,uint32(b+200))
dt= *_i32(a,uint32(d)+8)
bM=dt&4
if bM!=0{goto J
}
aJ=3
if uint32(G)<=uint32(t){u=aJ
goto c
}
dw= *_i32(a,uint32(d)+16)
aK=t
aL=dw+t<<5+8
K:dx=int32(*_u8(a,uint32(aL)))
if dx!=0{T=aK
bP=aJ
goto p
}
bO=aK+1
if G!=bO{aK=bO
aL=aL+32
goto K
}
u=aJ
c:bS=u
L:if bS==3{goto M
}
H=0
I= *_i32(a,uint32(d)+20)
v= *_i32(a,uint32(b+200))
dB= *_i32(a,uint32(d)+8)
bU=dB&4
if bU!=0{goto N
}
if uint32(I)<=uint32(v){w=H
goto d
}
dE= *_i32(a,uint32(d)+16)
aO=v
aP=dE+v<<5+8
O:dF=int32(*_u8(a,uint32(aP)))
if dF!=0{U=aO
goto q
}
bW=aO+1
if I!=bW{aO=bW
aP=aP+32
goto O
}
w=H
d:V=w
P:if V==0{goto Q
}
dI=int32(*_u8(a,uint32(V)+8))
switch dI-6{case 0,2:goto R
case 1:goto S
default:b0=1
b1=N
}
T:aQ= *_i32(a,uint32(i))
dJ=int32(*_u8(a,uint32(i)+8))
if dJ!=7{goto U
}
J=aQ
V:dO= *_i32(a,uint32(J)+24)
if dO==0{goto W
}
b3= *_i32(a,uint32(J)+20)
if b3==0{goto X
}
dR= *_i32(a,uint32(J)+16)
g=dR
b4=0
b5=b3
K=N
Y:dS=int32(*_u8(a,uint32(J)+8))
if dS&4!=0{goto Z
}
b6=g+32
b7= *_i32(a,uint32(g)+24)
ci= *_i64(a,uint32(g)+16)
dT=int32(*_u8(a,uint32(g)+8))
if dT!=12{k=g
L=b7
aR=b6
aX=ci
aS=K
goto r
}
dU= *_i32(a,uint32(g))
k=dU
L=b7
aR=b6
aX=ci
aS=K
r:dV=int32(*_u8(a,uint32(k)+8))
if dV!=0{goto aa
}
ab:cc=b5-1
if cc!=0{g=aR
b4=L
b5=cc
K=aS
goto Y
}
c=0
a:m.G0=b+208
return c
A:base.Wasm_trap_unreachable()
for{}
B:aY= -1
cn=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if cn!=1{c=aY
goto a
}
*_i32(a,uint32(b)+144)=8421752
Fn13870(m,2,8422098,b+144)
a=m.M
co=m.ExcPending
if co==0{c=aY
goto a
}
b:return 0
C:cq= *_i32(a,uint32(l2))
i=cq
goto D
E:a0= -1
ct=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if ct!=1{c=a0
goto a
}
*_i32(a,uint32(b))=8421752
Fn13870(m,2,9434036,b)
a=m.M
cu=m.ExcPending
if cu!=0{goto b
}
c=a0
goto a
F:cv=int32(*_u8(a,uint32(i)+8))
switch cv-7{case 0:goto ac
case 1:goto ad
default:}
ae:a2= -1
cB=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if cB!=1{c=a2
goto a
}
*_i32(a,uint32(b)+112)=8421752
Fn13870(m,2,8422135,b+112)
a=m.M
cC=m.ExcPending
if cC!=0{goto b
}
c=a2
goto a
af:Y=b+180
x= *_i32(a,uint32(e)+20)
cD=int32(*_u8(a,uint32(e)+8))
if cD&4!=0{goto ag
}
if x!=0{goto ah
}
*_i32(a,uint32(Y))=0
s:a5= *_i32(a,uint32(d)+20)
if a5!=0{goto ai
}
aj:c=0
goto a
t:if e!=0{goto af
}
goto ae
ad:a1= *_i32(a,uint32(i))
cx= *_i32(a,uint32(a1)+20)
cy= *_i32(a,uint32(cx)+56)
cz=m.T0[cy].(func(*base.Module,int32)int32)(m,a1)
a=m.M
cA=m.ExcPending
if cA!=0{goto b
}
e=cz
goto t
ac:cw= *_i32(a,uint32(i))
e=cw
goto t
m: *_i32(a,uint32(Y))=ad
goto s
u:ad=x
goto m
ah:cG= *_i32(a,uint32(e)+16)
ab=0
ac=cG+8
ak:cH=int32(*_u8(a,uint32(ac)))
if cH!=0{ad=ab
goto m
}
a4=ab+1
if x!=a4{ab=a4
ac=ac+32
goto ak
}
goto u
al:cE= *_i32(a,uint32(e)+16)
Z=0
aa=cE+8
am:cF=int32(*_u8(a,uint32(aa)))
if cF!=0{ad=Z
goto m
}
a3=Z+1
if x!=a3{Z=a3
aa=aa+16
goto am
}
goto u
ag:if x!=0{goto al
}
*_i32(a,uint32(Y))=0
goto s
ai:cI= *_i32(a,uint32(d)+16)
j=cI
O=N
a6=N
a7=a5
an:cJ=int32(*_u8(a,uint32(d)+8))
if cJ&4!=0{goto ao
}
cK= *_i32(a,uint32(j)+24)
d8= *_i64(a,uint32(j)+16)
a8=O
P=cK
cd=d8
a9=j+32
ap:ba=int32(*_u8(a,uint32(j)+8))
if ba!=0{goto aq
}
ar:bH=a7-1
if bH!=0{j=a9
O=a8
a6=P
a7=bH
goto an
}
goto aj
ao:a8=O+1
P=a6
cd=base.I64_extend_i32_u(O)
a9=j+16
goto ap
aq: *_i32(a,uint32(b)+196)=P
*_i64(a,uint32(b)+184)=cd
if P==0{goto j
}
switch ba-7{case 0:goto as
case 1:goto at
default:bc=1
bd=0
}
au:y=0
z= *_i32(a,uint32(e)+20)
l= *_i32(a,uint32(b+180))
cL= *_i32(a,uint32(e)+8)
be=cL&4
if be!=0{goto av
}
if uint32(z)<=uint32(l){n=y
goto e
}
cO= *_i32(a,uint32(e)+16)
ag=l
ah=cO+l<<5+8
aw:cP=int32(*_u8(a,uint32(ah)))
if cP!=0{Q=ag
goto v
}
bg=ag+1
if z!=bg{ag=bg
ah=ah+32
goto aw
}
n=y
e:A=n
ax:if A==0{goto ay
}
cS=int32(*_u8(a,uint32(A)+8))
if cS==12{goto az
}
o=A
aA:if bc==0{goto aB
}
c1=int32(*_u8(a,uint32(o)+9))
if c1!=0{goto aC
}
aD:bs= *_i32(a,uint32(l0))
D= *_i32(a,uint32(b)+196)
an=int32(*_i8(a,uint32(D)+20))
if 57<an{goto k
}
S= *_i32(a,uint32(D)+16)
if an<=47{goto aE
}
aF:ao=D+20
ap=b+160
E=0
bt=int32(*_u8(a,uint32(ao)))
aq=base.B2i32(bt==45)
bu=ao+aq
cg=int64(*_i8(a,uint32(bu)))
if base.B2i32(1<uint32(S))&base.B2i32(cg==48)!=0{q=E
goto f
}
if 19<S-aq{q=E
goto f
}
aV=cg-48
*_i64(a,uint32(ap))=aV
if bt==45{goto aG
}
bv=1
aH:if S!=bv{goto aI
}
X=aV
aJ:c5=int32(*_u8(a,uint32(ao)))
if c5==45{goto aK
}
if X<0{q=E
goto f
}
aL:q=1
f:if q==0{goto k
}
ea= *_i64(a,uint32(b)+160)
c6=Fn13303(m,bs,ea,o)
a=m.M
c7=m.ExcPending
if c7!=0{goto b
}
j:bA=b+180
f= *_i32(a,uint32(e)+20)
r= *_i32(a,uint32(bA))
dc= *_i32(a,uint32(e)+8)
bB=dc&4
if bB!=0{goto aM
}
if uint32(f)<=uint32(r){goto g
}
df= *_i32(a,uint32(e)+16)
au=r
av=df+r<<5+8
aN:dg=int32(*_u8(a,uint32(av)))
if dg!=0{h=au
goto w
}
bD=au+1
if f!=bD{au=bD
av=av+32
goto aN
}
g:goto ar
x:bc=0
bd=bb
goto au
at:bb=3672
goto x
as:bb=3671
goto x
v:if uint32(z)<=uint32(Q){n=y
goto e
}
bh= *_i32(a,uint32(e)+16)
if be!=0{goto aO
}
n=bh+Q<<5
goto e
av:if uint32(z)<=uint32(l){n=y
goto e
}
cM= *_i32(a,uint32(e)+16)
ae=l
af=cM+l<<4+8
aP:cN=int32(*_u8(a,uint32(af)))
if cN!=0{Q=ae
goto v
}
bf=ae+1
if z!=bf{ae=bf
af=af+16
goto aP
}
n=y
goto e
aO:A=bh+Q<<4
goto ax
ay:bi= -1
cQ=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if cQ!=1{c=bi
goto a
}
*_i32(a,uint32(b)+128)=8421752
Fn13870(m,2,9145330,b+128)
a=m.M
cR=m.ExcPending
if cR!=0{goto b
}
c=bi
goto a
az:cT= *_i32(a,uint32(A))
o=cT
goto aA
l:da=Fn13286(m,bj,B,b+160)
a=m.M
db=m.ExcPending
if db!=0{goto b
}
goto j
aQ:c= -1
goto a
aB:cU=m.T0[bd].(func(*base.Module,int32,int32,int32)int32)(m,b+160,j,o)
a=m.M
cV=m.ExcPending
if cV!=0{goto b
}
if cU!=0{goto aQ
}
bj= *_i32(a,uint32(l0))
B= *_i32(a,uint32(b)+196)
ai=int32(*_i8(a,uint32(B)+20))
if 57<ai{goto l
}
R= *_i32(a,uint32(B)+16)
if ai<=47{goto aR
}
aS:aj=B+20
ak=b+200
C=0
bk=int32(*_u8(a,uint32(aj)))
al=base.B2i32(bk==45)
bl=aj+al
ce=int64(*_i8(a,uint32(bl)))
if base.B2i32(1<uint32(R))&base.B2i32(ce==48)!=0{p=C
goto h
}
if 19<R-al{p=C
goto h
}
aT=ce-48
*_i64(a,uint32(ak))=aT
if bk==45{goto aT
}
bm=1
aU:if R!=bm{goto aV
}
W=aT
aW:cY=int32(*_u8(a,uint32(aj)))
if cY==45{goto aX
}
if W<0{p=C
goto h
}
aY:p=1
h:if p==0{goto l
}
d9= *_i64(a,uint32(b)+200)
cZ=Fn13303(m,bj,d9,b+160)
a=m.M
c0=m.ExcPending
if c0!=0{goto b
}
goto j
aR:if ai!=45{goto l
}
cW=int32(*_u8(a,uint32(B)+21))
if uint32((cW-58)&255)<246{goto l
}
goto aS
aT:bm=2
goto aU
aV:bn=al^ -1+R
cf=aT
am=bl+1
aZ:cX=int32(*_u8(a,uint32(am)))
bo=cX-48
if 9<uint32(bo&255){p=C
goto h
}
aU=cf*10+base.I64_extend_i32_u(bo)&255
*_i64(a,uint32(ak))=aU
bp=1
bq=bn-bp
if bq!=0{bn=bq
cf=aU
am=am+bp
goto aZ
}
W=aU
goto aW
aX:if W-1<0{p=C
goto h
}
*_i64(a,uint32(ak))=0-W
goto aY
aC:br= *_i32(a,uint32(o))
c2= *_i32(a,uint32(br))
*_i32(a,uint32(br))=c2+1
goto aD
k:c8=Fn13286(m,bs,D,o)
a=m.M
c9=m.ExcPending
if c9!=0{goto b
}
goto j
aE:if an!=45{goto k
}
c3=int32(*_u8(a,uint32(D)+21))
if uint32((c3-58)&255)<246{goto k
}
goto aF
aG:bv=2
goto aH
aI:bw=aq^ -1+S
ch=aV
ar=bu+1
a0:c4=int32(*_u8(a,uint32(ar)))
bx=c4-48
if 9<uint32(bx&255){q=E
goto f
}
aW=ch*10+base.I64_extend_i32_u(bx)&255
*_i64(a,uint32(ap))=aW
by=1
bz=bw-by
if bz!=0{bw=bz
ch=aW
ar=ar+by
goto a0
}
X=aW
goto aJ
aK:if X-1<0{q=E
goto f
}
*_i64(a,uint32(ap))=0-X
goto aL
w:if uint32(f)<=uint32(h){goto g
}
bE=f-1
if bB!=0{goto a1
}
if h==bE{s=f
goto i
}
di= *_i32(a,uint32(e)+16)
ay=di+h<<5+40
az=h+1
a2:dk=int32(*_u8(a,uint32(ay)))
if dk==0{goto a3
}
s=az
i: *_i32(a,uint32(bA))=s
goto g
aM:if uint32(f)<=uint32(r){goto g
}
dd= *_i32(a,uint32(e)+16)
as=r
at=dd+r<<4+8
a4:de=int32(*_u8(a,uint32(at)))
if de!=0{h=as
goto w
}
bC=as+1
if f!=bC{as=bC
at=at+16
goto a4
}
goto g
a5:aw=dh+h<<4+24
ax=h+1
a6:dj=int32(*_u8(a,uint32(aw)))
if dj==0{goto a7
}
s=ax
goto i
a1:if h==bE{s=f
goto i
}
dh= *_i32(a,uint32(e)+16)
goto a5
a7:bF=ax+1
if bF!=f{aw=aw+16
ax=bF
goto a6
}
s=f
goto i
a3:bG=az+1
if bG!=f{ay=ay+32
az=bG
goto a2
}
s=f
goto i
G:bI= -1
dm=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if dm!=1{c=bI
goto a
}
*_i32(a,uint32(b)+96)=8421752
Fn13870(m,2,9441722,b+96)
a=m.M
dn=m.ExcPending
if dn!=0{goto b
}
c=bI
goto a
n: *_i32(a,uint32(aA))=aF
goto o
y:aF=F
goto n
I:dr= *_i32(a,uint32(d)+16)
aD=0
aE=dr+8
a8:ds=int32(*_u8(a,uint32(aE)))
if ds!=0{aF=aD
goto n
}
bK=aD+1
if F!=bK{aD=bK
aE=aE+32
goto a8
}
goto y
a9:dp= *_i32(a,uint32(d)+16)
aB=0
aC=dp+8
ba:dq=int32(*_u8(a,uint32(aC)))
if dq!=0{aF=aB
goto n
}
bJ=aB+1
if F!=bJ{aB=bJ
aC=aC+16
goto ba
}
goto y
H:if F!=0{goto a9
}
*_i32(a,uint32(aA))=0
goto o
p:if uint32(G)<=uint32(T){u=bP
goto c
}
if bM!=0{goto bb
}
dy= *_i32(a,uint32(d)+16)
bQ=dy+T<<5
bR= *_i32(a,uint32(bQ)+24)
if bR!=0{goto bc
}
eb= *_i64(a,uint32(bQ)+16)
*_i64(a,uint32(bL))=eb
bd:u=2
goto c
J:aG=3
if uint32(G)<=uint32(t){u=aG
goto c
}
du= *_i32(a,uint32(d)+16)
aH=t
aI=du+t<<4+8
be:dv=int32(*_u8(a,uint32(aI)))
if dv!=0{T=aH
bP=aG
goto p
}
bN=aH+1
if G!=bN{aH=bN
aI=aI+16
goto be
}
u=aG
goto c
bb: *_i64(a,uint32(bL))=base.I64_extend_i32_u(T)
goto bd
bc: *_i32(a,uint32(b+196))=bR
bS=1
goto L
M:bT= -1
dz=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if dz!=1{c=bT
goto a
}
*_i32(a,uint32(b)+16)=8421752
Fn13870(m,2,8394356,b+16)
a=m.M
dA=m.ExcPending
if dA!=0{goto b
}
c=bT
goto a
q:if uint32(I)<=uint32(U){w=H
goto d
}
bX= *_i32(a,uint32(d)+16)
if bU!=0{goto bf
}
w=bX+U<<5
goto d
N:if uint32(I)<=uint32(v){w=H
goto d
}
dC= *_i32(a,uint32(d)+16)
aM=v
aN=dC+v<<4+8
bg:dD=int32(*_u8(a,uint32(aN)))
if dD!=0{U=aM
goto q
}
bV=aM+1
if I!=bV{aM=bV
aN=aN+16
goto bg
}
w=H
goto d
bf:V=bX+U<<4
goto P
Q:bY= -1
dG=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if dG!=1{c=bY
goto a
}
*_i32(a,uint32(b)+32)=8421752
Fn13870(m,2,9332780,b+32)
a=m.M
dH=m.ExcPending
if dH!=0{goto b
}
c=bY
goto a
z:b0=0
b1=bZ
goto T
R:bZ=3672
goto z
S:bZ=3671
goto z
U:dK= *_i32(a,uint32(aQ)+20)
dL= *_i32(a,uint32(dK)+56)
dM=m.T0[dL].(func(*base.Module,int32)int32)(m,aQ)
a=m.M
dN=m.ExcPending
if dN!=0{goto b
}
J=dM
goto V
W:b2= -1
dP=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if dP!=1{c=b2
goto a
}
*_i32(a,uint32(b)+48)=8421752
Fn13870(m,2,9146680,b+48)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto b
}
c=b2
goto a
X:c=0
goto a
Z:k=g
L=b4
aR=g+16
aX=base.I64_extend_i32_u(K)
aS=K+1
goto r
aa: *_i32(a,uint32(b)+196)=L
*_i64(a,uint32(b)+184)=aX
if L!=0{goto bh
}
if b0==0{goto bi
}
d2=int32(*_u8(a,uint32(k)+9))
if d2!=0{goto bj
}
bk:cb=k
bl:d4= *_i32(a,uint32(l0))
d5=Fn13301(m,d4,cb)
a=m.M
d6=m.ExcPending
if d6!=0{goto b
}
goto ab
bh:b8= -1
dW=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if dW!=1{c=b8
goto a
}
*_i32(a,uint32(b)+80)=8421752
Fn13870(m,2,8848146,b+80)
a=m.M
dX=m.ExcPending
if dX!=0{goto b
}
c=b8
goto a
bi:b9=b+160
dY=m.T0[b1].(func(*base.Module,int32,int32,int32)int32)(m,b9,V,k)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto b
}
if dY==0{cb=b9
goto bl
}
d0=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if d0==1{goto bm
}
bn:c= -1
goto a
bm: *_i32(a,uint32(b)+64)=8421752
Fn13870(m,2,8423461,b- -64)
a=m.M
d1=m.ExcPending
if d1!=0{goto b
}
goto bn
bj:ca= *_i32(a,uint32(k))
d3= *_i32(a,uint32(ca))
*_i32(a,uint32(ca))=d3+1
goto bk
}
func Fn5642(m*base.Module,l0 int32,l1 int32){a:=m.M
var ac,c,ad,ae,af,ag,ah,ai,aj,u,ak,v,al,am,an,ao int32
var ap,w,x,aq,ar,as,at,au,av,aw,y,ax,z,ay,az,aA int32
var aB,aC,A,B,aD,C,aE,aF,aG,aH,D,E,aI,aJ,aK,aL int32
var aM,F,G,aN,H,aO,aP,aQ,k,l,aR,aS,aT,d,aU,n int32
var aV,b,aW,aX,aY,aZ,p,a0,a1,I,a2,h,i,j,a3,a4 int32
var a5,J,a6,a7,q,a8,a9,K,ba,o,bb,bc,bd,be,bf,bg int32
var bh,L,bi,bj,bk,e,N,O,P,r,bl,Q,bm,bn,bo,bp int32
var bq,br,bs,bt,R,bu,bv,f,S,T,U,s,bw,V,bx,by int32
var bz,bA,bB,bC,bD,t,bE,bF,W,bG,bH,bI,bJ,bK,bL,bM int32
var bN,g,X int32
var Y,Z,aa,ab int64
_,_=bk,bI
ac=m.G0
c=ac-112
m.G0=c
*_i32(a,uint32(c)+104)=0
ad= *_i32(a,uint32(l0)+28)
ae= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(c)+68)=ae
*_i32(a,uint32(c)+64)=c+104
*_i32(a,uint32(c)+72)=c+88
*_i32(a,uint32(c)+76)=c+96
af=Fn11534(m,ad,9236595,c- -64)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto i
}
am= *_i32(a,uint32(l0)+28)
an= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(c)+52)=an
*_i32(a,uint32(c)+48)=c+104
*_i32(a,uint32(c)+56)=c+100
*_i32(a,uint32(c)+60)=c+96
ao=Fn11534(m,am,9237495,c+48)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto j
}
az= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+36)=c+96
*_i32(a,uint32(c)+32)=c+88
aA=Fn11534(m,az,9236596,c+32)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{goto k
}
aF= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+20)=c+96
*_i32(a,uint32(c)+16)=c+100
aG=Fn11534(m,aF,9237569,c+16)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{goto l
}
aP= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=aP
Fn13879(m,8758775,c)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
b:m.G0=c+112
return
e:aR= *_i32(a,uint32(c)+96)
aS=Fn10881(m,aR+20)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS!=0{goto m
}
d= *_i32(a,uint32(l))
aU= *_i32(a,uint32(c)+96)
n=aU+20
aV=m.G0
b=aV-8528
m.G0=b
aW=Fn36688(m,d)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if 0<=aW{goto n
}
o:g= -1
c:m.G0=b+8528
if g== -1{goto p
}
X=3
q: *_i32(a,uint32(l1)+8)=X
goto b
a:return
i:Y= *_i64(a,uint32(c)+88)
if Y<=0{goto r
}
ai= *_i32(a,uint32(c)+104)
aj= *_i32(a,uint32(ai))
u=aj-16
ak= *_i32(a,uint32(u))
if ak!=0{goto s
}
v=0
Fn13876(m,v,9048978,v)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
r:Fn11511(m,2,9047217,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
s:k=base.I32_wrap_i64(Y)
l=u
goto e
j:w= *_i32(a,uint32(c)+100)
x=w+20
aq=Fn37980(m,x,c+108,10)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(c)+108)
at= *_i32(a,uint32(w)+16)
if as!=x+at{goto t
}
av= *_i32(a,uint32(c)+104)
aw= *_i32(a,uint32(av))
y=aw-16
ax= *_i32(a,uint32(y))
if ax!=0{k=aq
l=y
goto e
}
z=0
Fn13876(m,z,9048978,z)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
t:Fn11511(m,2,9047217,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
k:Z= *_i64(a,uint32(c)+88)
if Z<=0{goto u
}
A= *(*int32)(unsafe.Add(a,_consts[13]))
B=0
Fn10898(m,B,8192,9042920,B)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if A!=0{goto v
}
C=0
Fn13876(m,C,8505735,C)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
u:Fn11511(m,1,9047217,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
v:k=base.I32_wrap_i64(Z)
l=A-16
goto e
l:D= *_i32(a,uint32(c)+100)
E=D+20
aI=Fn37980(m,E,c+108,10)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(c)+108)
aL= *_i32(a,uint32(D)+16)
if aK!=E+aL{goto w
}
F= *(*int32)(unsafe.Add(a,_consts[13]))
G=0
Fn10898(m,G,8192,9042920,G)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if F!=0{goto x
}
H=0
Fn13876(m,H,8505735,H)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
w:Fn11511(m,1,9047217,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
x:k=aI
l=F-16
goto e
m: *_i32(a,uint32(l1)+8)=2
goto b
y:h= -1
i= *_i32(a,uint32(b)+64)
if i==h{g=h
goto c
}
*_i32(a,uint32(b)+48)=438
j=Fn14064(m,n,268472320,b+48)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if 0<=j{goto f
}
bp= *(*int32)(unsafe.Add(a,_consts[14]))
bq=Fn36688(m,d)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if 0<=bq{goto z
}
A:f=d+884
if f!=0{goto B
}
g: *_i32(a,uint32(d)+896)=0
bx=Fn36871(m,bp,b- -64,256)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(b)+4)=bx
*_i32(a,uint32(b))=n
Fn36713(m,d,8632941,b)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
g=h
goto c
n: *_i32(a,uint32(b)+328)=k
aa=4294967300
*_i64(a,uint32(b)+320)=aa
*_i32(a,uint32(b)+340)=262144
*_i64(a,uint32(b)+332)=aa
aY= *_i32(a,uint32(d)+768)
aZ= *_i32(a,uint32(aY))
p=Fn36661(m,d,aZ,b- -64,b+8524,b+320,2)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if p==0{goto C
}
a1= *_i32(a,uint32(p)+28)
I=a1
D:Fn36628(m,p)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if I==1{goto y
}
goto o
C:I=7
goto D
E:bJ=Fn14042(m,j)
a=m.M
if bJ==0{goto F
}
bK= *(*int32)(unsafe.Add(a,_consts[14]))
bL=Fn36871(m,bK,b- -64,256)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(b)+36)=bL
*_i32(a,uint32(b)+32)=n
Fn36713(m,d,8632908,b+32)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
g=h
goto c
d:bI=Fn14042(m,j)
a=m.M
g=h
goto c
G:if o<0{goto d
}
bA=Fn36688(m,d)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA<0{goto d
}
*_i32(a,uint32(b)+72)=i
*_i64(a,uint32(b)+64)=4294967300
bC= *_i32(a,uint32(d)+768)
bD= *_i32(a,uint32(bC)+4)
t=Fn36661(m,d,bD,b+8524,b+8520,b- -64,1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if t==0{goto H
}
bF= *_i32(a,uint32(t)+28)
W=bF
I:Fn36628(m,t)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if W!=1{goto d
}
bH= *_i32(a,uint32(b)+uint32(_consts[15]))
if bH==0{goto E
}
goto d
f:a4=Fn36688(m,d)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4<0{goto d
}
*_i32(a,uint32(b)+72)=i
ab=4294967300
*_i64(a,uint32(b)+64)=ab
J=8192
*_i32(a,uint32(b)+84)=J
*_i64(a,uint32(b)+76)=ab
a6= *_i32(a,uint32(d)+768)
a7= *_i32(a,uint32(a6)+44)
q=Fn36662(m,d,a7,b+320,J,b+8524,0,b- -64,2)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if q==0{goto J
}
a9= *_i32(a,uint32(q)+28)
K=a9
K:Fn36628(m,q)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if K!=1{goto d
}
o= *_i32(a,uint32(b)+uint32(_consts[15]))
if o<=0{goto G
}
bb=Fn14037(m,j,b+320,o)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb==o{goto f
}
bd= *(*int32)(unsafe.Add(a,_consts[14]))
be=Fn36688(m,d)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if 0<=be{goto L
}
M:bk=Fn14042(m,j)
a=m.M
e=d+884
if e!=0{goto N
}
h: *_i32(a,uint32(d)+896)=0
bm=Fn36871(m,bd,b- -64,256)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(b)+20)=bm
*_i32(a,uint32(b)+16)=n
Fn36713(m,d,8632908,b+16)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
g=h
goto c
J:K=7
goto K
L: *_i32(a,uint32(b)+72)=i
*_i64(a,uint32(b)+64)=4294967300
bg= *_i32(a,uint32(d)+768)
bh= *_i32(a,uint32(bg)+4)
L=Fn36661(m,d,bh,b+8524,b+8520,b- -64,1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if L!=0{}
Fn36628(m,L)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto M
N:N= *_i32(a,uint32(e))
if N!=26626304{goto O
}
P=256
r=Fn38022(m,P)
a=m.M
*_i32(a,uint32(e))=r
if r==0{goto P
}
bl=0
*_u8(a,uint32(r))=uint8(bl)
Q=P
Q: *_i32(a,uint32(e)+4)=0
*_i32(a,uint32(e)+8)=Q
goto h
O:O=0
*_i32(a,uint32(e)+4)=O
*_u8(a,uint32(N))=uint8(O)
goto h
P: *_i32(a,uint32(e))=26626304
Q=0
goto Q
z: *_i32(a,uint32(b)+328)=i
*_i64(a,uint32(b)+320)=4294967300
bs= *_i32(a,uint32(d)+768)
bt= *_i32(a,uint32(bs)+4)
R=Fn36661(m,d,bt,b- -64,b+8524,b+320,1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if R!=0{}
Fn36628(m,R)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto A
B:S= *_i32(a,uint32(f))
if S!=26626304{goto R
}
U=256
s=Fn38022(m,U)
a=m.M
*_i32(a,uint32(f))=s
if s==0{goto S
}
bw=0
*_u8(a,uint32(s))=uint8(bw)
V=U
T: *_i32(a,uint32(f)+4)=0
*_i32(a,uint32(f)+8)=V
goto g
R:T=0
*_i32(a,uint32(f)+4)=T
*_u8(a,uint32(S))=uint8(T)
goto g
S: *_i32(a,uint32(f))=26626304
V=0
goto T
H:W=7
goto I
F:g=1
goto c
p:X=2
goto q
}
func Fn5691(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int64)int32{a:=m.M
var bb,c,Z,aa,bc,b,ab,ac,bd,be,e,ad,bf,bg,ae,h int32
var af,l,bh,bi,n,t,ag,u,bj,v,bk,bl,ah,bm,ai,aj int32
var ak,bn,w,al,x,bo,y,bp,bq,am,br,an,ao,ap,bs,bt int32
var aq,bu,bv,z,ar,A,bw,B,bx,by,as,bz,at,au,av,C int32
var bA,D,bB,E,bC,bD,bE,F,aw,bF,f,i,bG,bH,bI,o int32
var bJ,ax,bK,G,bL,bM,H,bN,I,bO,J,bP,bQ,bR,j,ay int32
var bS,az,p,bT,bU,bV,aA,bW,aB,aC,aD,q,bX,bY,bZ,b0 int32
var aE,b1,b2,b3,b4,b5,aF,K,L,b6,b7,b8,aG,b9,aH,aI int32
var aJ,aK,ca,N,cb,O,cc,cd,aL,P,ce,Q,aM,R,S,cf int32
var cg,ch,aN,ci,aO,aP,aQ,T,cj,ck,cl,aR,cm,aS,aT,aU int32
var aV,aW,cn,aX,aY,co,cp,cq,aZ,d,cr,cs,a0,k,a1,U int32
var ct,V,cu,cv,a2,cw,a3,a4,a5,cx,a6,W,X,cy,g int32
var Y,r,a7,a8,s,a9,ba int64
var cz float64
_,_,_,_,_,_,_,_,_,_,_=bk,bp,bx,bC,bP,bU,bY,b7,cg,ck,cu
bb=m.G0
c=bb-80
m.G0=c
Z= *_i32(a,uint32(l2)+20)
if Z!=0{goto j
}
k:W=0
X= *_i32(a,uint32(l1))
if X==W{g=W
goto c
}
cy= *_i32(a,uint32(X)+16)
*_i32(a,uint32(X)+16)=cy-l5
g=W
c:m.G0=c+80
return g
j:aa=c+79
bc= *_i32(a,uint32(l2)+16)
b=bc
ab=0
ac=Z
l:bd=int32(*_u8(a,uint32(l2)+8))
if bd&4!=0{goto m
}
be= *_i32(a,uint32(b)+24)
e=be
ad=b+32
n:bf=int32(*_u8(a,uint32(b)+8))
if bf!=0{goto o
}
p:a6=ac-1
if a6!=0{b=ad
ab=e
ac=a6
goto l
}
goto k
m:e=ab
ad=b+16
goto n
o:if e==0{goto q
}
ae=e+20
h= *_i32(a,uint32(e)+16)
af=base.B2i32(l6&4096==0)
if af==0{goto r
}
w= *_i32(a,uint32(l1))
if w!=0{goto s
}
y=h
t:bp=Fn13743(m,l1,y,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
am= *_i32(a,uint32(l1))
br= *_i32(a,uint32(am)+16)
an=y
ao=am
ap=br
u:if h!=0{goto v
}
w:bs= *_i32(a,uint32(l1))
*_i32(a,uint32(bs)+16)=an
x:if l3==0{goto e
}
bt=int32(*_u8(a,uint32(b)+8))
switch bt-2{case 0,1:goto f
default:case 4:goto y
}
e:C= *_i32(a,uint32(l1))
if C==0{goto z
}
bA= *_i32(a,uint32(C)+16)
D=bA+1
bB= *_i32(a,uint32(l1)+4)
if uint32(D)<uint32(bB){F=D
aw=C
goto A
}
E=D
B:bC=Fn13743(m,l1,E,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(l1))
F=E
aw=bE
A:bF=61
*_u8(a,uint32(F+aw+19))=uint8(bF)
f=F
C:i= *_i32(a,uint32(l1))
*_i32(a,uint32(i)+16)=f
bG=int32(*_u8(a,uint32(b)+8))
switch bG-1{case 0:goto D
default:case 3:goto E
case 4:goto F
case 5:goto G
}
aV=int32(*_u8(a,uint32(b)+8))
if aV==10{goto H
}
aX=b
aY=aV
I:switch aY&255-2{case 0:goto J
case 1:goto K
case 2:goto L
case 3:goto M
case 4:goto N
case 5:goto O
case 6:goto P
case 7:goto Q
case 8,9,13,15:goto R
case 10:goto S
case 11:goto T
case 12:goto U
case 14:goto V
case 16:goto W
case 17:goto X
default:aZ=8793884
}
Y:d=aZ
b: *_i32(a,uint32(c))=d
Fn13878(m,8755936,c)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
g= -1
goto c
q:Fn13880(m,8528213,0)
a=m.M
bg=m.ExcPending
if bg==0{g= -1
goto c
}
a:return 0
r:l=Fn36683(m,l0,ae,h)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if l==0{goto Z
}
n=Fn37997(m,l)
a=m.M
t= *_i32(a,uint32(l1))
if t!=0{goto aa
}
v=n
ab:bk=Fn13743(m,l1,v,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
ah= *_i32(a,uint32(l1))
bm= *_i32(a,uint32(ah)+16)
ai=v
aj=ah
ak=bm
ac:if n!=0{goto ad
}
ae:bn= *_i32(a,uint32(l1))
*_i32(a,uint32(bn)+16)=ai
Fn38023(m,l)
a=m.M
goto x
Z: *_i32(a,uint32(c)+32)=e
Fn10898(m,0,8,9576498,c+32)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
g= -1
goto c
aa:ag= *_i32(a,uint32(t)+16)
u=ag+n
bj= *_i32(a,uint32(l1)+4)
if uint32(u)<uint32(bj){ai=u
aj=t
ak=ag
goto ac
}
v=u
goto ab
ad:base.MemoryCopy(m,aj+ak+20,l,n)
goto ae
s:al= *_i32(a,uint32(w)+16)
x=al+h
bo= *_i32(a,uint32(l1)+4)
if uint32(x)<uint32(bo){an=x
ao=w
ap=al
goto u
}
y=x
goto t
v:base.MemoryCopy(m,ao+ap+20,ae,h)
goto w
f:z= *_i32(a,uint32(l1))
if z==0{goto af
}
ar= *_i32(a,uint32(z)+16)
A=ar+4
bw= *_i32(a,uint32(l1)+4)
if uint32(A)<uint32(bw){at=A
au=z
av=ar
goto ag
}
B=A
ah:bx=Fn13743(m,l1,B,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
as= *_i32(a,uint32(l1))
bz= *_i32(a,uint32(as)+16)
at=B
au=as
av=bz
ag: *_i32(a,uint32(au+av)+20)=542329120
f=at
goto C
y:aq= *_i32(a,uint32(b))
bu= *_i32(a,uint32(aq)+16)
if bu!=4{goto e
}
bv= *_i32(a,uint32(aq)+20)
if bv!=1280070990{goto e
}
goto f
af:B=4
goto ah
z:E=1
goto B
g:if l5!=0{goto ai
}
aj:cx= *_i32(a,uint32(l1))
*_i32(a,uint32(cx)+16)=a4
goto p
h:cu=Fn13743(m,l1,V,0)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
a2= *_i32(a,uint32(l1))
cw= *_i32(a,uint32(a2)+16)
a3=a2
a4=V
a5=cw
goto g
d:a1= *_i32(a,uint32(k)+16)
U=a1+l5
ct= *_i32(a,uint32(l1)+4)
if uint32(U)<uint32(ct){a3=k
a4=U
a5=a1
goto g
}
V=U
goto h
i:a0= *_i32(a,uint32(l1))
if a0==0{V=l5
goto h
}
k=a0
goto d
F:cz= *_f64(a,uint32(b))
Fn13746(m,l1,cz,6,0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto i
D:T=f+4
cj= *_i32(a,uint32(l1)+4)
if uint32(cj)<=uint32(T){goto ak
}
aS=i
aT=f
al: *_i32(a,uint32(aT+aS)+20)=1280070990
aU= *_i32(a,uint32(l1))
*_i32(a,uint32(aU)+16)=T
k=aU
goto d
E:Y= *_i64(a,uint32(b))
if Y<0{goto am
}
cd=0
*_u8(a,uint32(c)+79)=uint8(cd)
s=Y
aL=aa
an:P=aL-1
a9=10
ba=base.I64_div_u_s(s,a9)
ce=base.I32_wrap_i64(s-ba*a9)|48
*_u8(a,uint32(P))=uint8(ce)
if 9<uint64(s){s=ba
aL=P
goto an
}
Q=P
ao:aM= *_i32(a,uint32(i)+16)
R=aa-Q
S=aM+R
cf= *_i32(a,uint32(l1)+4)
if uint32(cf)<=uint32(S){goto ap
}
aO=i
aP=aM
aq:if R!=0{goto ar
}
as:aQ= *_i32(a,uint32(l1))
*_i32(a,uint32(aQ)+16)=S
k=aQ
goto d
G:if af==0{goto at
}
aF= *_i32(a,uint32(b))
K= *_i32(a,uint32(aF)+16)
L=f+K
b6= *_i32(a,uint32(l1)+4)
if uint32(b6)<=uint32(L){goto au
}
aH=f
aI=i
av:if K!=0{goto aw
}
ax:aK= *_i32(a,uint32(l1))
*_i32(a,uint32(aK)+16)=L
k=aK
goto d
at:bH= *_i32(a,uint32(b))
bI= *_i32(a,uint32(bH)+16)
o=Fn11465(m,bI,2,1)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
ax= *_i32(a,uint32(b))
bK= *_i32(a,uint32(ax)+16)
G=Fn36679(m,l0,o,ax+20,bK,c+48)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *_i32(a,uint32(c)+48)
if bM==0{goto ay
}
*_i32(a,uint32(c)+16)=e
Fn10898(m,0,8,8884965,c+16)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn11415(m,o)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
g= -1
goto c
ay:H= *_i32(a,uint32(l1))
if H==0{goto az
}
bN= *_i32(a,uint32(H)+16)
I=bN+1
bO= *_i32(a,uint32(l1)+4)
if uint32(I)<uint32(bO){j=I
ay=H
goto aA
}
J=I
aB:bP=Fn13743(m,l1,J,0)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(l1))
j=J
ay=bR
aA:bS=39
*_u8(a,uint32(j+ay+19))=uint8(bS)
az= *_i32(a,uint32(l1))
*_i32(a,uint32(az)+16)=j
p=j+G
bT= *_i32(a,uint32(l1)+4)
if uint32(bT)<=uint32(p){goto aC
}
aB=j
aC=az
aD:if G!=0{goto aE
}
aF:aD= *_i32(a,uint32(l1))
*_i32(a,uint32(aD)+16)=p
q=p+1
bX= *_i32(a,uint32(l1)+4)
if uint32(bX)<=uint32(q){goto aG
}
aE=aD
aH:b1=39
*_u8(a,uint32(q+aE+19))=uint8(b1)
b2= *_i32(a,uint32(l1))
*_i32(a,uint32(b2)+16)=q
Fn11415(m,o)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto i
az:J=1
goto aB
aC:bU=Fn13743(m,l1,p,0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
aA= *_i32(a,uint32(l1))
bW= *_i32(a,uint32(aA)+16)
aB=bW
aC=aA
goto aD
aE:base.MemoryCopy(m,aB+aC+20,o,G)
goto aF
aG:bY=Fn13743(m,l1,q,0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *_i32(a,uint32(l1))
aE=b0
goto aH
au:b7=Fn13743(m,l1,L,0)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
aG= *_i32(a,uint32(l1))
b9= *_i32(a,uint32(aG)+16)
aH=b9
aI=aG
goto av
aw:aJ=20
base.MemoryCopy(m,aH+aI+aJ,aF+aJ,K)
goto ax
am:ca=0
*_u8(a,uint32(c)+79)=uint8(ca)
r=0-Y
N=c+78
aI:a7=10
a8=base.I64_div_u_s(r,a7)
cb=base.I32_wrap_i64(r-a8*a7)|48
*_u8(a,uint32(N))=uint8(cb)
O=N-1
if 9<uint64(r){r=a8
N=O
goto aI
}
cc=45
*_u8(a,uint32(O))=uint8(cc)
Q=O
goto ao
ap:cg=Fn13743(m,l1,S,0)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
aN= *_i32(a,uint32(l1))
ci= *_i32(a,uint32(aN)+16)
aO=aN
aP=ci
goto aq
ar:base.MemoryCopy(m,aO+aP+20,Q,R)
goto as
ak:ck=Fn13743(m,l1,T,0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
aR= *_i32(a,uint32(l1))
cm= *_i32(a,uint32(aR)+16)
aS=aR
aT=cm
goto al
W:aZ=8787396
goto Y
K:d=8879606
goto b
J:d=8905609
goto b
R:base.Wasm_trap_unreachable()
for{}
X:d=8524527
goto b
V:d=9023364
goto b
U:d=9017202
goto b
O:d=8423666
goto b
T:d=8952703
goto b
S:d=8952984
goto b
Q:d=8987399
goto b
N:d=8850815
goto b
M:d=8524692
goto b
L:d=8482294
goto b
P:co= *_i32(a,uint32(aX))
cp= *_i32(a,uint32(co)+16)
cq= *_i32(a,uint32(cp)+4)
d=cq+20
goto b
H:aW= *_i32(a,uint32(b))
cn=int32(*_u8(a,uint32(aW)+16))
aX=aW+8
aY=cn
goto I
ai:base.MemoryCopy(m,a3+a5+20,l4,l5)
goto aj
}
func Fn5785(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,bf,b,bg,bh,bi,ag,bj,bk,f,q,bl,bm,bn,bo,bp int32
var bq,br,bs,bt,bu,e,ah,bv,ai,aj,I,bw,bx,ak,by,bz int32
var bA,bB,bC,t,al,bD,am,an,J,bE,bF,ao,bG,bH,bI,bJ int32
var ap,K,bK,aq,L,ar,u,v,as,bL,bM,at,N,au,O,w int32
var av,bN,bO,bP,bQ,bR,bS,bT,bU,bV,aw,j,P,bW,ax,Q int32
var ay,x,y,az,bX,bY,aA,R,aB,S,z,bZ,b0,b1,b2,b3 int32
var b4,b5,b6,b7,aC,b8,T,U,h,g,V,b9,ca,cb,c,d int32
var cc,aD,aE,aF,cd,aG,aH,ce,cf,aI,aJ,aK,A,B,cg,aL int32
var aM,r,W,ch,ci,cj,ck,cl,aN,aO,C,aP,aQ,aR,k,l int32
var cm,aS,aT,cn,i,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy int32
var cz,cA,cB,cC,cD,cE,cF,aU,n,X,cG,aV,Y,aW,D,E int32
var aX,cH,cI,aY,Z,aZ,aa,ab,cJ,s,cK,F,cL,cM,a0,G int32
var cN,cO,a1,cP,cQ,cR,cS,cT,cU,o,a2,cV,a3,cW,p,a4 int32
var cX,a5,cY,a6,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,a7,a8 int32
var a9,c9,da,db,dc,dd,de,ac,ba,df,dg,dh,di,dj,bb,dk int32
var dl,dm,dn,do int32
var bc,dp,dq,ad,dr,bd,ds,dt,ae,du,be,dv,dw,af,dx int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bm,bt,bB,bI,bT,b6,cg,cu,cD,c1,c5,di,dl,dp,ds,dv
H=0
bf=m.G0
b=bf-320
m.G0=b
base.MemoryFill(m,b+168,H,int32(128))
*_i32(a,uint32(b)+164)=H
*_i32(a,uint32(b)+160)=H
bg= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+144)=b+160
*_i32(a,uint32(b)+148)=b+164
bh=Fn11538(m,bg,9237720,b+144)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh== -1{goto c
}
ag= *_i32(a,uint32(l0)+16)
bj= *_i32(a,uint32(ag)+20)
bk= *_i32(a,uint32(bj))
f=ag-bk
q= *_i32(a,uint32(f))
if q==0{goto G
}
bo=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if bo!=1{goto r
}
bp=int32(*_u8(a,uint32(q)+268))
if bp&128!=0{goto r
}
bq= *_i32(a,uint32(b)+160)
*_i32(a,uint32(b))=bq
br= *_i32(a,uint32(b)+164)
*_i32(a,uint32(b)+4)=br
bs= *(*int32)(unsafe.Add(a,_consts[17]))
bt=Fn11991(m,bs,0,8408185,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
c:m.G0=b+320
return
a:return
G:bl= *(*int32)(unsafe.Add(a,_consts[18]))
bm=Fn11991(m,bl,0,8520894,0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto c
r:e= *_i32(a,uint32(b)+160)
ah= *_i32(a,uint32(e)+16)
if ah==0{goto g
}
bv=int32(*_u8(a,uint32(e)+20))
ai=base.B2i32(bv==47)
aj=ah-ai
if uint32(aj)<5{goto g
}
I=e+20+ai
bw= *_i32(a,uint32(I))
bx=int32(*_u8(a,uint32(I+4)))
if bw^1634234414|(bx^114)!=0{goto g
}
if aj==5{goto s
}
ak=int32(*_u8(a,uint32(I)+5))
if ak==92{goto s
}
if ak!=47{goto g
}
s:by= *_i32(a,uint32(q))
*_i32(a,uint32(b)+128)=e
bz= *_i32(a,uint32(b)+164)
*_i32(a,uint32(b)+132)=bz
*_i32(a,uint32(b)+136)=by
bA= *(*int32)(unsafe.Add(a,_consts[17]))
bB=Fn11991(m,bA,0,9202312,b+128)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto c
g:t= *_i32(a,uint32(b)+164)
al= *_i32(a,uint32(t)+16)
if al==0{goto h
}
bD=int32(*_u8(a,uint32(t)+20))
am=base.B2i32(bD==47)
an=al-am
if uint32(an)<5{goto h
}
J=t+20+am
bE= *_i32(a,uint32(J))
bF=int32(*_u8(a,uint32(J+4)))
if bE^1634234414|(bF^114)!=0{goto h
}
if an==5{goto t
}
ao=int32(*_u8(a,uint32(J)+5))
if ao==92{goto t
}
if ao!=47{goto h
}
t:bG= *_i32(a,uint32(q))
*_i32(a,uint32(b)+112)=e
*_i32(a,uint32(b)+116)=t
*_i32(a,uint32(b)+120)=bG
bH= *(*int32)(unsafe.Add(a,_consts[17]))
bI=Fn11991(m,bH,0,9202389,b+112)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto c
h:ap=q+40
bc= *_i64(a,uint32(e)+8)
if bc==0{goto H
}
ad=bc
I:K= *_i32(a,uint32(ap)+16)
bK= *_i32(a,uint32(ap)+12)
aq= *_i32(a,uint32(K+(bK|base.I32_wrap_i64(ad))<<2))
if aq== -1{goto J
}
L=aq+K
ar= *_i32(a,uint32(L)+24)
if ar==e{O=L
goto u
}
u=L
v=ar
K:dr= *_i64(a,uint32(u)+16)
if dr!=ad{goto j
}
if v==0{goto j
}
as= *_i32(a,uint32(v)+16)
bL= *_i32(a,uint32(e)+16)
if as!=bL{goto j
}
bM=Fn37983(m,v+20,e+20,as)
a=m.M
if bM==0{O=u
goto u
}
j:at= *_i32(a,uint32(u)+12)
if at== -1{goto L
}
N=at+K
au= *_i32(a,uint32(N)+24)
if au!=e{u=N
v=au
goto K
}
O=N
u:w=O
v:if w!=0{goto M
}
N:bO= *_i32(a,uint32(f))
bP= *_i32(a,uint32(bO))
bQ= *_i32(a,uint32(b)+160)
*_i32(a,uint32(b)+16)=bQ
bR= *_i32(a,uint32(b)+164)
*_i32(a,uint32(b)+20)=bR
*_i32(a,uint32(b)+24)=bP
bS= *(*int32)(unsafe.Add(a,_consts[17]))
bT=Fn11991(m,bS,0,9202242,b+16)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto c
O:bV= *_i32(a,uint32(f))
aw=bV+40
j= *_i32(a,uint32(b)+164)
bd= *_i64(a,uint32(j)+8)
if bd==0{goto P
}
ae=bd
Q:P= *_i32(a,uint32(aw)+16)
bW= *_i32(a,uint32(aw)+12)
ax= *_i32(a,uint32(P+(bW|base.I32_wrap_i64(ae))<<2))
if ax== -1{goto R
}
Q=ax+P
ay= *_i32(a,uint32(Q)+24)
if ay==j{S=Q
goto w
}
x=Q
y=ay
S:du= *_i64(a,uint32(x)+16)
if du!=ae{goto k
}
if y==0{goto k
}
az= *_i32(a,uint32(y)+16)
bX= *_i32(a,uint32(j)+16)
if az!=bX{goto k
}
bY=Fn37983(m,y+20,j+20,az)
a=m.M
if bY==0{S=x
goto w
}
k:aA= *_i32(a,uint32(x)+12)
if aA== -1{goto T
}
R=aA+P
aB= *_i32(a,uint32(R)+24)
if aB!=j{x=R
y=aB
goto S
}
S=R
w:z=S
x:if z==0{goto y
}
bZ= *_i32(a,uint32(z))
b0=int32(*_u8(a,uint32(bZ)+122))
if b0&4!=0{goto y
}
b1= *_i32(a,uint32(f))
b2= *_i32(a,uint32(b1))
b3= *_i32(a,uint32(b)+160)
*_i32(a,uint32(b)+96)=b3
b4= *_i32(a,uint32(b)+164)
*_i32(a,uint32(b)+100)=b4
*_i32(a,uint32(b)+104)=b2
b5= *(*int32)(unsafe.Add(a,_consts[17]))
b6=Fn11991(m,b5,0,9201891,b+96)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto c
H:dp=Fn13772(m,e)
a=m.M
dq= *_i64(a,uint32(e)+8)
ad=dq
goto I
J:w=0
goto v
L:w=0
goto v
M:av= *_i32(a,uint32(w))
bN=int32(*_u8(a,uint32(av)+122))
if bN&4==0{goto O
}
goto N
y:aC= *_i32(a,uint32(b)+164)
b8= *_i32(a,uint32(aC)+16)
*_i32(a,uint32(b)+156)=b8
*_i32(a,uint32(b)+152)=aC+20
T=b+152
U=b+156
h=b+296
g= *_i32(a,uint32(T))
V= *_i32(a,uint32(U))
switch V-1{case 0:goto U
case 1:goto V
default:}
l:c=g
d:d=int32(*_u8(a,uint32(c)))
if uint32(d)<=91{goto W
}
if 236<uint32(d){goto X
}
if 193<uint32(d){goto Y
}
if d==92{goto Z
}
if base.I32_extend8_s(d)<0{goto b
}
m:c=c+1
goto d
P:ds=Fn13772(m,j)
a=m.M
dt= *_i64(a,uint32(j)+8)
ae=dt
goto Q
R:z=0
goto x
T:z=0
goto x
e:if 2<=uint32(i){goto aa
}
cw= *_i32(a,uint32(f))
cx=int32(*_u8(a,uint32(cw)+269))
if cx&1!=0{goto ab
}
s=av
ac:base.MemoryCopy(m,b+168,s,int32(128))
Fn5838(m,b+192)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
F= *_i32(a,uint32(b)+164)
cL=int32(*_u8(a,uint32(F)+4))
if cL&64==0{goto ad
}
ae:a0=0
*_i32(a,uint32(b)+260)=a0
*_i32(a,uint32(b)+216)=F
G= *_i32(a,uint32(b)+276)
if G==a0{goto z
}
cN=int32(*_u8(a,uint32(G)+4))
if cN&64!=0{goto z
}
cO= *_i32(a,uint32(G))
*_i32(a,uint32(G))=cO+1
z:a1= *_i32(a,uint32(b)+268)
if a1!=0{goto af
}
ag:cR= *_i32(a,uint32(s)+88)
if cR==0{goto ah
}
cT=Fn5903(m,s,b+168,b+300)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
o= *_i32(a,uint32(b)+216)
if cT!= -1{a7=o
goto A
}
a2= *_i32(a,uint32(o)+4)
if a2&64!=0{goto n
}
cV= *_i32(a,uint32(o))
a3=cV-1
*_i32(a,uint32(o))=a3
if a3!=0{goto n
}
if a2&128!=0{goto ai
}
Fn11415(m,o)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
n:p= *_i32(a,uint32(b)+276)
if p==0{goto i
}
a4= *_i32(a,uint32(p)+4)
if a4&64!=0{goto i
}
cX= *_i32(a,uint32(p))
a5=cX-1
*_i32(a,uint32(p))=a5
if a5!=0{goto i
}
if a4&128!=0{goto aj
}
Fn11415(m,p)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
i:a6= *_i32(a,uint32(b)+268)
if a6!=0{goto ak
}
al:c0= *_i32(a,uint32(b)+248)
c1=Fn11207(m,c0,3)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
c3= *_i32(a,uint32(b)+300)
*_i32(a,uint32(b)+64)=c3
c4= *(*int32)(unsafe.Add(a,_consts[19]))
c5=Fn11991(m,c4,0,8635152,b- -64)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
c7= *_i32(a,uint32(b)+300)
Fn11415(m,c7)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto c
V:ca=int32(*_u8(a,uint32(g)))
if ca!=46{goto l
}
cb=int32(*_u8(a,uint32(g)+1))
if cb!=46{goto l
}
*_i32(a,uint32(h))=8989741
i=3
goto e
U:b9=int32(*_u8(a,uint32(g)))
if b9!=46{goto l
}
*_i32(a,uint32(h))=8989713
i=4
goto e
am: *_i32(a,uint32(h))=8660619
i=7
goto e
b:goto am
B:aT=aS+c
cn=int32(*_i8(a,uint32(aT)+1))
if-64<=cn{goto b
}
c=aT+2
goto d
o:cm=int32(*_i8(a,uint32(c)+2))
if-64<=cm{goto b
}
aS=2
goto B
p:aS=1
goto B
f: *_i32(a,uint32(h))=l
i=k
goto e
an:aN=4
aO=8989713
C=int32(*_u8(a,uint32(c)+2))
if C==0{k=aN
l=aO
goto f
}
if uint32(C)<46{c=r
goto d
}
if C!=46{goto ao
}
aP=3
aQ=8989741
aR=int32(*_u8(a,uint32(c)+3))
if aR==47{k=aP
l=aQ
goto f
}
if aR!=0{c=r
goto d
}
k=aP
l=aQ
goto f
ap:cl=int32(*_i8(a,uint32(c)+1))
if-64<=cl{goto b
}
goto o
aq:ck=int32(*_u8(a,uint32(c)+1))
if 48<=uint32((ck+112)&255){goto b
}
goto o
ar:cj=int32(*_i8(a,uint32(c)+1))
if-96<=cj{goto b
}
goto p
C:ci=int32(*_i8(a,uint32(c)+1))
if-64<=ci{goto b
}
goto p
as:ch=int32(*_i8(a,uint32(c)+1))
if-64<=ch{goto b
}
c=c+2
goto d
at:r=c+1
W=int32(*_u8(a,uint32(c)+1))
if uint32(W)<46{c=r
goto d
}
if W==46{goto an
}
if 48<=uint32(W){c=r
goto d
}
*_i32(a,uint32(h))=8829350
i=2
goto e
au:cf=int32(*_u8(a,uint32(g)))
if cf==47{goto av
}
A=g
B=V
aw:cg=base.B2i32(A^-1+(c+1)==B)
if A^-1+(c+1)==B{goto ax
}
aL=8660619
ay: *_i32(a,uint32(h))=aL
if A^-1+(c+1)==B{goto az
}
aM=7
aA:i=aM
goto e
X:if uint32(d)<=240{goto aB
}
if uint32(d)<244{goto ap
}
aG=7
aH=8660619
if d!=244{k=aG
l=aH
goto f
}
ce=int32(*_i8(a,uint32(c)+1))
if-112<=ce{k=aG
l=aH
goto f
}
goto o
Y:if uint32(d)<224{goto as
}
if d!=224{goto C
}
cd=int32(*_u8(a,uint32(c)+1))
if cd&224!=160{goto b
}
goto p
W:if uint32(d)<=41{goto aC
}
if uint32(d)<=47{goto aD
}
if d!=63{goto m
}
cc=int32(*_u8(a,uint32(g)))
if cc==47{goto aE
}
aE=g
aF: *_i32(a,uint32(U))=aE^ -1+(c+1)
aF=0
*_i32(a,uint32(h))=aF
i=aF
goto e
aC:if uint32(d)<=12{goto aG
}
if uint32(d)<26{goto b
}
goto m
aG:if d==0{goto au
}
goto b
aD:switch d-42{case 0:k=6
l=8682449
goto f
default:goto m
case 5:goto at
}
aE:aD=g+1
*_i32(a,uint32(T))=aD
aE=aD
goto aF
Z: *_i32(a,uint32(h))=8829299
i=5
goto e
aB:switch d-237{case 0:goto ar
default:goto C
case 3:goto aq
}
av:aI=1
aJ=V-aI
*_i32(a,uint32(U))=aJ
aK=g+aI
*_i32(a,uint32(T))=aK
A=aK
B=aJ
goto aw
ax:aL=0
goto ay
az:aM=1
goto aA
ao:if 48<=uint32(C){c=r
goto d
}
k=aN
l=aO
goto f
aa:co= *_i32(a,uint32(f))
cp= *_i32(a,uint32(co))
cq= *_i32(a,uint32(b)+164)
*_i32(a,uint32(b)+32)=cq
cr= *_i32(a,uint32(b)+296)
*_i32(a,uint32(b)+36)=cr
cs= *_i32(a,uint32(b)+160)
*_i32(a,uint32(b)+40)=cs
*_i32(a,uint32(b)+44)=cp
ct= *(*int32)(unsafe.Add(a,_consts[17]))
cu=Fn11991(m,ct,0,9201974,b+32)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto c
ab:cy=Fn5895(m,f)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy== -1{goto aH
}
cF= *_i32(a,uint32(f))
aU=cF+40
n= *_i32(a,uint32(b)+160)
be= *_i64(a,uint32(n)+8)
if be==0{goto aI
}
af=be
aJ:X= *_i32(a,uint32(aU)+16)
cG= *_i32(a,uint32(aU)+12)
aV= *_i32(a,uint32(X+(cG|base.I32_wrap_i64(af))<<2))
if aV== -1{goto aK
}
Y=aV+X
aW= *_i32(a,uint32(Y)+24)
if aW==n{aa=Y
goto D
}
D=Y
E=aW
aL:dx= *_i64(a,uint32(D)+16)
if dx!=af{goto q
}
if E==0{goto q
}
aX= *_i32(a,uint32(E)+16)
cH= *_i32(a,uint32(n)+16)
if aX!=cH{goto q
}
cI=Fn37983(m,E+20,n+20,aX)
a=m.M
if cI==0{aa=D
goto D
}
q:aY= *_i32(a,uint32(D)+12)
if aY== -1{goto aM
}
Z=aY+X
aZ= *_i32(a,uint32(Z)+24)
if aZ!=n{D=Z
E=aZ
goto aL
}
aa=Z
D:ab=aa
E:cJ= *_i32(a,uint32(ab))
s=cJ
goto ac
aH:cA= *_i32(a,uint32(f))
cB= *_i32(a,uint32(cA))
*_i32(a,uint32(b)+80)=cB
cC= *(*int32)(unsafe.Add(a,_consts[19]))
cD=Fn11991(m,cC,0,8889906,b+80)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto c
aI:dv=Fn13772(m,n)
a=m.M
dw= *_i64(a,uint32(n)+8)
af=dw
goto aJ
aK:ab=0
goto E
aM:ab=0
goto E
ad:cM= *_i32(a,uint32(F))
*_i32(a,uint32(F))=cM+1
goto ae
af:cP=Fn11471(m,a1)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
*_i32(a,uint32(b)+268)=cP
goto ag
A:a8= *_i32(a,uint32(s)+104)
*_i32(a,uint32(b)+312)=13
*_i32(a,uint32(b)+304)=0
a9=Fn13284(m,a8+40,a7,b+304)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if a9!=0{goto aN
}
aO:ba= *_i32(a,uint32(f))
df=int32(*_u16(a,uint32(ba)+268))
dg=df|2
*_u16(a,uint32(ba)+268)=uint16(dg)
dh= *_i32(a,uint32(f))
di=Fn5833(m,dh,b+300)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
bb= *_i32(a,uint32(b)+300)
if bb!=0{goto aP
}
F: *_i32(a,uint32(l1)+8)=3
goto c
ah:cS= *_i32(a,uint32(b)+216)
a7=cS
goto A
ai:Fn38023(m,o)
a=m.M
goto n
aj:Fn38023(m,p)
a=m.M
goto i
ak:Fn11415(m,a6)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto al
aN:da=int32(*_u8(a,uint32(a8)+44))
if da&128!=0{goto aQ
}
dd=Fn11445(m)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
ac=dd
aR: *_i32(a,uint32(a9))=ac
base.MemoryCopy(m,ac,b+168,int32(128))
goto aO
aQ:db=Fn11413(m,128)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
ac=db
goto aR
aP: *_i32(a,uint32(b)+48)=bb
dk= *(*int32)(unsafe.Add(a,_consts[19]))
dl=Fn11991(m,dk,0,8635152,b+48)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn= *_i32(a,uint32(b)+300)
Fn11415(m,dn)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto F
goto F
}
func Fn5893(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var ak,d,f,al,q,r,h,am,w,an,x,ao,ap,aq,ar,as int32
var C,e,D,at,E,F,au,G,av,aw,H,I,ax,J,K,ay int32
var L,az,aA,b,aB,aC,aD,aE,aF,N,aG,aH,aI,aJ,s,O int32
var P,Q,l,aK,y,aL,aM,R,S,aN,aO,aP,aQ,aR,aS,i int32
var T,aT,U,aU,aV,aW,aX,aY,V,aZ,n,a0,a1,a2,z,a3 int32
var a4,a5,a6,a7,a8,W,X,A,t,a9,ba,o,bb,bc,Y,bd int32
var g,B,be,bf,bg,bh,bi,bj,bk,bl,Z,bm,bn,j,bo,aa int32
var bp,ab,bq,ac,br,ad,ae,bs,p,bt,bu,u,bv,bw,bx,by int32
var bz,af,bA,bB,bC,k,bD,bE,bF,bG,bH,bI,v,bJ,bK,ag int32
var bL,bM,ah,ai,bN,bO,bP,bQ,bR,c int32
var bS,bT,bU,bV,aj int64
_,_,_,_,_,_,_,_=aq,aE,aG,aR,a6,bm,bO,bQ
ak=m.G0
d=ak-80
m.G0=d
f=int32(*_u8(a,uint32(l4)))
if f==114{goto o
}
q=1
p:r=0
*_i32(a,uint32(l6))=r
*_i32(a,uint32(l0))=r
h=l1+20
am= *_i32(a,uint32(l1)+16)
w=Fn5892(m,h,am,r,r,l6)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(d)+76)=w
x= -1
if w==0{c=x
goto b
}
ao=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if q&ao!=1{goto i
}
ap=int32(*_u8(a,uint32(w)+268))
if ap&128!=0{goto i
}
*_i32(a,uint32(d)+4)=h
*_i32(a,uint32(d))=l2
aq=Fn13850(m,l6,4096,8843170,d)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
c=x
b:m.G0=d+80
return c
o:al=int32(*_u8(a,uint32(l4)+1))
q=base.B2i32(al==43)
goto p
a:return 0
i:if l3!=0{goto j
}
*_i32(a,uint32(d)+16)=h
bO=Fn13850(m,l6,4096,8395573,d+16)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
c=x
goto b
q: *_i32(a,uint32(d)+36)=h
*_i32(a,uint32(d)+32)=l2
bQ=Fn13850(m,l6,4096,8762060,d+32)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
c= -1
goto b
j:as=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
C=base.B2i32(f==114)|as
e= *_i32(a,uint32(d)+76)
if l5!=0{goto r
}
H=0
if C&1==H{goto s
}
t:J=l6
u:K=Fn5894(m,e,l2,l3,H,J,l7)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if K!=0{b=K
goto k
}
if f==114{goto f
}
L=0
az=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if az!=1{c=L
goto b
}
aA=int32(*_u8(a,uint32(e)+268))
if aA&128!=0{c=L
goto b
}
f:c= -1
goto b
l:if s&4!=0{goto v
}
Q=s
w:if Q&8!=0{goto x
}
aO= *_i32(a,uint32(b)+88)
if aO==2{goto y
}
if q!=0{goto z
}
bt=Fn5897(m,b,l6,1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt== -1{c= -1
goto b
}
c:u=Fn11437(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i64(a,uint32(u)+8)=0
*_i32(a,uint32(l0))=u
*_i32(a,uint32(u)+24)=b
*_i32(a,uint32(u))=e
bw=Fn5886(m,b,1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(l0))
*_i32(a,uint32(by)+4)=bw
bz= *_i32(a,uint32(b)+108)
if bz==0{k=b
goto m
}
af=Fn5884(m,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if af!=0{k=af
goto m
}
bB= *_i32(a,uint32(l0))
Fn11415(m,bB)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
c= -1
goto b
A:aI= *_i32(a,uint32(b)+92)
if aI!=0{goto q
}
aJ=int32(*_u16(a,uint32(b)+122))
s=aJ
O=b+122
goto l
B:N=int32(*_u16(a,uint32(b)+122))
if N&2==0{s=N
O=b+122
goto l
}
*_i32(a,uint32(d)+68)=h
*_i32(a,uint32(d)+64)=l2
aG=Fn13850(m,l6,4096,8761963,d- -64)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
c= -1
goto b
C: *_i32(a,uint32(d)+52)=h
*_i32(a,uint32(d)+48)=l2
aE=Fn13850(m,l6,4096,8955628,d+48)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
c= -1
goto b
k:if q==0{goto B
}
aB=int32(*_u8(a,uint32(e)+269))
if aB&1==0{goto A
}
aC=Fn5895(m,d+76)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!= -1{goto j
}
goto C
r:if C&1==0{goto D
}
E:E=l6
F:F=Fn5894(m,e,l2,l3,l5,E,l7)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if F!=0{b=F
goto k
}
if f==114{goto f
}
G=0
av=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if av!=1{c=G
goto b
}
aw=int32(*_u8(a,uint32(e)+268))
if aw&128==0{goto f
}
c=G
goto b
D:D=0
at=int32(*_u8(a,uint32(e)+268))
if at&128==D{E=D
goto F
}
goto E
s:I=0
ax=int32(*_u8(a,uint32(e)+268))
if ax&128==I{J=I
goto u
}
goto t
v:if f==114{c= -1
goto b
}
P=s&65531
*_u16(a,uint32(O))=uint16(P)
Q=P
goto w
x:l=Fn11437(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i64(a,uint32(l)+8)=0
*_i32(a,uint32(l0))=l
y=0
*_i32(a,uint32(l)+4)=y
*_i32(a,uint32(l)+24)=b
*_i32(a,uint32(l))=e
aL=int32(*_u8(a,uint32(e)+269))
if aL&1!=0{c=y
goto b
}
aM= *_i32(a,uint32(b)+92)
R=1
*_i32(a,uint32(b)+92)=aM+R
S= *_i32(a,uint32(b)+104)
aN= *_i32(a,uint32(S)+216)
*_i32(a,uint32(S)+216)=aN+R
c=y
goto b
y:if f==119{goto G
}
if f!=97{goto c
}
aR=Fn5888(m,b,2,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto c
G:aP=Fn5896(m,e,b,l6)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!= -1{goto c
}
c= -1
goto b
z:i= *_i32(a,uint32(b)+108)
if i!=0{goto H
}
I:if f==119{goto J
}
V= -1
aZ=m.G0
n=aZ-16
m.G0=n
a0=Fn5897(m,b,l6,1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0== -1{p=V
goto e
}
a2= *_i32(a,uint32(b)+88)
if a2==2{p=0
goto e
}
z=Fn11160(m,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if z==0{goto K
}
a6=Fn5888(m,b,0,1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(b)+108)
if a8==0{g=b
goto d
}
W=b
X=b
L:A=0
t=Fn5885(m,W)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if t==0{g=A
goto d
}
ba= *_i32(a,uint32(t)+108)
if ba==0{goto M
}
o=Fn5885(m,t)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if o==0{g=A
goto d
}
bc= *_i32(a,uint32(o)+108)
if bc==0{goto N
}
Y=Fn5885(m,X)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if Y!=o{W=o
X=Y
goto L
}
g=A
d:if g!=0{goto O
}
B=b
P:be=Fn5886(m,B,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(B))
bh=Fn11230(m,be,z,bg,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh!=0{goto Q
}
j= *_i32(a,uint32(b)+108)
if j==0{goto R
}
aa= *_i32(a,uint32(j)+4)
if aa&64!=0{goto g
}
bp= *_i32(a,uint32(j))
ab=bp-1
*_i32(a,uint32(j))=ab
if ab!=0{goto g
}
if aa&128!=0{goto S
}
Fn11415(m,j)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
g: *_i32(a,uint32(b)+108)=0
ac=int32(*_u16(a,uint32(b)+122))
br=ac<<25>>31&48
*_u8(a,uint32(b)+112)=uint8(br)
ad=ac
T:ae=2
*_i32(a,uint32(b)+88)=ae
*_i32(a,uint32(b)+80)=z
*_i64(a,uint32(b)+64)=0
bs=ad|ae
*_u16(a,uint32(b)+122)=uint16(bs)
p=0
e:m.G0=n+16
if p!= -1{goto c
}
c=V
goto b
H:T= *_i32(a,uint32(i)+4)
if T&64!=0{goto h
}
aT= *_i32(a,uint32(i))
U=aT-1
*_i32(a,uint32(i))=U
if U!=0{goto h
}
if T&128!=0{goto U
}
Fn11415(m,i)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
h: *_i32(a,uint32(b)+108)=0
aV=int32(*_u16(a,uint32(b)+122))
aW=aV<<25>>31&48
*_u8(a,uint32(b)+112)=uint8(aW)
goto I
U:Fn38023(m,i)
a=m.M
goto h
J:aX=Fn5896(m,e,b,l6)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX!= -1{goto c
}
c= -1
goto b
K:a4=Fn11471(m,8944369)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(l6))=a4
p= -1
goto e
M:g=t
goto d
N:g=o
goto d
O:B=g
goto P
Q:bj= *_i32(a,uint32(b)+104)
bk= *_i32(a,uint32(bj))
bl= *_i32(a,uint32(b)+48)
Z=20
*_i32(a,uint32(n))=bl+Z
*_i32(a,uint32(n)+4)=bk+Z
bm=Fn13850(m,l6,4096,8546789,n)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
p= -1
goto e
R:bo=int32(*_u16(a,uint32(b)+122))
ad=bo
goto T
S:Fn38023(m,j)
a=m.M
goto g
m:bD=int32(*_u8(a,uint32(k)+123))
if bD&1==0{goto V
}
bE= *(*int32)(unsafe.Add(a,_consts[20]))
bF= *_i32(a,uint32(k)+104)
bG= *_i32(a,uint32(bF)+264)
bH= *_i32(a,uint32(bE+bG*12)+8)
bI= *_i32(a,uint32(k)+116)
v=bH+bI<<4
bJ= *_i32(a,uint32(v))
if bJ!=0{goto n
}
bT= *_i64(a,uint32(v)+8)
if bT!=0{goto n
}
bU= *_i64(a,uint32(k)+64)
*_i64(a,uint32(v)+8)=bU
n:bV= *_i64(a,uint32(v+8))
aj=bV
W:bK= *_i32(a,uint32(l0))
*_i64(a,uint32(bK)+16)=aj
ag=0
bL=int32(*_u8(a,uint32(e)+269))
if bL&1!=0{c=ag
goto b
}
bM= *_i32(a,uint32(b)+92)
ah=1
*_i32(a,uint32(b)+92)=bM+ah
ai= *_i32(a,uint32(b)+104)
bN= *_i32(a,uint32(ai)+216)
*_i32(a,uint32(ai)+216)=bN+ah
c=ag
goto b
V:bS= *_i64(a,uint32(k- -64))
aj=bS
goto W
}
func Fn5908(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bg,b,bh,bi,an,bj,ao,f,ap,bk,u,n,S,G,y,aq int32
var H,ar,as,T,at,au,av,bl,e,bm,bn,z,aw,bo,o,p int32
var U,V,ax,ay,bp,I,A,az,J,aA,aB,aC,W,aD,aE,bq int32
var g,br,bs,X,bt,bu,Y,bv,bw,bx,by,h,bz,bA,bB,bC int32
var bD,i,bE,bF,bG,bH,bI,aF,bJ,q,bK,bL,bM,aG,bN,bO int32
var bP,bQ,bR,bS,bT,bU,bV,aH,bW,bX,bY,bZ,b0,b1,b2,b3 int32
var b4,b5,b6,b7,B,v,b8,aI,b9,ca,cb,K,aJ,cc,r,s int32
var Z,aa,aK,aL,cd,L,C,aM,N,aN,aO,aP,ab,aQ,aR,ce int32
var j,cf,cg,ch,ac,aS,ci,k,w,O,ad,aT,cj,ae,aU,aV int32
var D,ck,af,E,cl,aW,ag,aX,cm,d,c,F,aY,aZ,ah,cn int32
var a0,P,a1,co,cp,a2,a3,a4,a5,a6,cq,cr,cs,ct,Q,cu int32
var cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK int32
var cL,t,cM,cN,l,x,cO,cP,cQ,cR,cS,ai,a7,R,a8,aj int32
var cT,a9,cU,cV,ak,cW,ba,bb,cX,al,bc,cY,cZ,c0,c1,c2 int32
var c3,c4,bd int32
var be,am,bf,c5,c6,c7,c8,c9,da,db,dc,dd,de,df,dg,dh int64
var di,dj,dk,dl int64
_,_,_,_,_,_,_,_,_,_=bh,bx,bA,bH,bU,b2,ck,co,cr,c3
bg=m.G0
b=bg-1376
m.G0=b
bh=Fn11225(m,l1,0,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
an= *_i32(a,uint32(l0)+236)
if an!=0{goto f
}
g:ao= *_i32(a,uint32(l0)+228)
switch ao-1{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
default:case 15,16,17:goto l
}
*_i32(a,uint32(l0)+228)=3
j:z=b+80
*_i64(a,uint32(z)+32)=0
*_i64(a,uint32(z)+24)=6620516960021240235
*_i64(a,uint32(z)+16)= -7276294671082564993
*_i64(a,uint32(z)+8)= -6534734903820487822
*_i64(a,uint32(z))= -4942790177982912921
aw=Fn11211(m,l1,b+352,1024)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if aw!=0{goto m
}
n:Fn2940(m,b+288,b+80)
a=m.M
g=Fn11440(m)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(g)+16)=32
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
bs=0
*_u8(a,uint32(g)+52)=uint8(bs)
de= *_i64(a,uint32(b)+288)
*_i64(a,uint32(g)+20)=de
df= *_i64(a,uint32(b)+296)
*_i64(a,uint32(g)+28)=df
dg= *_i64(a,uint32(b)+304)
*_i64(a,uint32(g)+36)=dg
dh= *_i64(a,uint32(b)+312)
*_i64(a,uint32(g)+44)=dh
l=32
x=g
c:cO=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if cO==1{goto o
}
cR=Fn11465(m,l,2,1)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
ai=cR
p: *_i32(a,uint32(l0)+236)=ai
a7=0
if l!=0{goto q
}
al=a7
bc=ai
r:cY=0
*_u8(a,uint32(al+bc))=uint8(cY)
*_i32(a,uint32(l0)+232)=al
bd=x
s:m.G0=b+1376
return bd
a:return 0
f:Fn11415(m,an)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(l0)+236)=0
goto g
b:bd=0
goto s
t:Fn18570(m,h)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
Fn17985(m,i)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
Fn11415(m,q)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+32)=c2+20
c3=Fn13850(m,l2,0,9586903,b+32)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
goto b
h:ac=b+80
*_i64(a,uint32(ac)+16)=1167088121787636990
*_i64(a,uint32(ac)+8)= -1167088121787636991
*_i64(a,uint32(ac))=0
aS=Fn11211(m,l1,b+352,1024)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if aS!=0{goto u
}
v:d=b+288
c=b+80
F=b+104
aY= *_i32(a,uint32(c))
aZ=63
ah=aY&aZ
cn=128
*_u8(a,uint32(F+ah))=uint8(cn)
a0=ah+1
P=ah^aZ
if 7<uint32(P){goto w
}
if P!=0{goto x
}
y:a1=64
co=Fn9135(m,c,F,a1)
a=m.M
cp= *_i32(a,uint32(c))
a2=a1
a3=cp
a4=0
z:a5=a2-8
if a5!=0{goto A
}
B:a6=a3<<3
*_i32(a,uint32(c)+80)=a6
*_i32(a,uint32(c))=a6
cq= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+84)=cq
cr=Fn9135(m,c,F,64)
a=m.M
cs= *_i32(a,uint32(c)+8)
*_u8(a,uint32(d))=uint8(cs)
ct= *_i32(a,uint32(c)+8)
Q=8
cu=int32(uint32(ct)>>(uint(Q)%32))
*_u8(a,uint32(d)+1)=uint8(cu)
cv=int32(*_u16(a,uint32(c)+10))
*_u8(a,uint32(d)+2)=uint8(cv)
cw=int32(*_u8(a,uint32(c)+11))
*_u8(a,uint32(d)+3)=uint8(cw)
cx= *_i32(a,uint32(c)+12)
*_u8(a,uint32(d)+4)=uint8(cx)
cy= *_i32(a,uint32(c)+12)
cz=int32(uint32(cy)>>(uint(Q)%32))
*_u8(a,uint32(d)+5)=uint8(cz)
cA=int32(*_u16(a,uint32(c)+14))
*_u8(a,uint32(d)+6)=uint8(cA)
cB=int32(*_u8(a,uint32(c)+15))
*_u8(a,uint32(d)+7)=uint8(cB)
cC= *_i32(a,uint32(c)+16)
*_u8(a,uint32(d)+8)=uint8(cC)
cD= *_i32(a,uint32(c)+16)
cE=int32(uint32(cD)>>(uint(Q)%32))
*_u8(a,uint32(d)+9)=uint8(cE)
cF=int32(*_u16(a,uint32(c)+18))
*_u8(a,uint32(d)+10)=uint8(cF)
cG=int32(*_u8(a,uint32(c)+19))
*_u8(a,uint32(d)+11)=uint8(cG)
cH= *_i32(a,uint32(c)+20)
*_u8(a,uint32(d)+12)=uint8(cH)
cI= *_i32(a,uint32(c)+20)
cJ=int32(uint32(cI)>>(uint(Q)%32))
*_u8(a,uint32(d)+13)=uint8(cJ)
cK=int32(*_u16(a,uint32(c)+22))
*_u8(a,uint32(d)+14)=uint8(cK)
cL=int32(*_u8(a,uint32(c)+23))
*_u8(a,uint32(d)+15)=uint8(cL)
Fn30705(m,c,152)
a=m.M
t=Fn11438(m)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
*_i32(a,uint32(t)+16)=16
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=94489280513
cN=0
*_u8(a,uint32(t)+36)=uint8(cN)
dk= *_i64(a,uint32(b)+288)
*_i64(a,uint32(t)+20)=dk
dl= *_i64(a,uint32(b)+296)
*_i64(a,uint32(t)+28)=dl
l=16
x=t
goto c
i:K=b+80
*_i32(a,uint32(K)+24)=0
*_i64(a,uint32(K)+16)=3285377520
*_i64(a,uint32(K)+8)=1167088121787636990
*_i64(a,uint32(K))= -1167088121787636991
aJ=Fn11211(m,l1,b+352,1024)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if aJ!=0{goto C
}
D:Fn9192(m,b+288,b+80)
a=m.M
j=Fn11439(m)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i32(a,uint32(j)+16)=20
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
cg=0
*_u8(a,uint32(j)+40)=uint8(cg)
di= *_i64(a,uint32(b)+288)
*_i64(a,uint32(j)+20)=di
dj= *_i64(a,uint32(b)+296)
*_i64(a,uint32(j)+28)=dj
ch= *_i32(a,uint32(b)+304)
*_i32(a,uint32(j)+36)=ch
l=20
x=j
goto c
l:switch ao-17{case 0:goto E
case 1:goto F
default:}
X=24236220
e:bt= *(*int32)(unsafe.Add(a,_consts[22]))
bu= *(*int32)(unsafe.Add(a,_consts[23]))
Y=Fn17258(m,bt,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if Y==0{goto G
}
h=Fn19137(m,Y,0,9844351)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA=Fn17198(m,Y)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if h==0{goto H
}
i=Fn17984(m)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if i==0{goto I
}
aF=Fn18600(m,h)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(b)+80)=aF
q=Fn11462(m,aF+1)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL=Fn17990(m,i,X)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL==0{goto t
}
J:aG=Fn11211(m,l1,b+352,1024)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if aG==0{goto K
}
bO=Fn17992(m,i,b+352,aG)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO!=0{goto J
}
Fn18570(m,h)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17985(m,i)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn11415(m,q)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+64)=bT+20
bU=Fn13850(m,l2,0,9586956,b- -64)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto b
k:f=b+80
be=0
*_i64(a,uint32(f)+72)=be
*_i64(a,uint32(f)+64)=be
*_i64(a,uint32(f)+56)=6620516959819538809
*_i64(a,uint32(f)+48)=2270897969802886507
*_i64(a,uint32(f)+40)= -7276294671716946913
*_i64(a,uint32(f)+32)=5840696475078001361
*_i64(a,uint32(f)+24)= -6534734903238641935
*_i64(a,uint32(f)+16)=4354685564936845355
*_i64(a,uint32(f)+8)= -4942790177534073029
*_i64(a,uint32(f))=7640891576956012808
ap=Fn11211(m,l1,b+352,1024)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if ap!=0{goto L
}
M:Fn2950(m,b+288,b+80)
a=m.M
e=Fn11443(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(e)+16)=64
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
c6= *_i64(a,uint32(b)+288)
*_i64(a,uint32(e)+20)=c6
c7= *_i64(a,uint32(b)+296)
*_i64(a,uint32(e)+28)=c7
c8= *_i64(a,uint32(b)+304)
*_i64(a,uint32(e)+36)=c8
c9= *_i64(a,uint32(b)+312)
*_i64(a,uint32(e)+44)=c9
da= *_i64(a,uint32(b)+320)
*_i64(a,uint32(e)+52)=da
db= *_i64(a,uint32(b)+328)
*_i64(a,uint32(e)+60)=db
dc= *_i64(a,uint32(b)+336)
*_i64(a,uint32(e)+68)=dc
dd= *_i64(a,uint32(b)+344)
*_i64(a,uint32(e)+76)=dd
bn=0
*_u8(a,uint32(e)+84)=uint8(bn)
l=64
x=e
goto c
L:u=ap
N:n=b+80
S=b+352
am= *_i64(a,uint32(n)+64)
bf=am+base.I64_extend_i32_u(u)<<3
*_i64(a,uint32(n)+64)=bf
G=int32(uint32(base.I32_wrap_i64(am))>>3)&127
if uint64(bf)<uint64(am){goto O
}
P:y=128-G
if uint32(y)<=uint32(u){goto Q
}
T=0
at=G
R:au=u-T
if au!=0{goto S
}
T:av=Fn11211(m,l1,b+352,1024)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if av!=0{u=av
goto N
}
goto M
O:c5= *_i64(a,uint32(n)+72)
*_i64(a,uint32(n)+72)=c5+1
goto P
Q:aq=b+160
if y!=0{goto U
}
V:Fn2945(m,n,aq)
a=m.M
if uint32(G^255)<uint32(u){goto W
}
as=y
X:T=as
at=0
goto R
U:base.MemoryCopy(m,aq+G,S,y)
goto V
W:H=y
Y:Fn2945(m,n,S+H)
a=m.M
ar=H+128
if uint32(H+255)<uint32(u){H=ar
goto Y
}
as=ar
goto X
S:base.MemoryCopy(m,n+at+80,S+T,au)
goto T
m:o=aw
Z:p=b+80
U=b+352
V= *_i32(a,uint32(p)+32)
ax=3
ay=V+o<<(uint(ax)%32)
*_i32(a,uint32(p)+32)=ay
bp= *_i32(a,uint32(p)+36)
*_i32(a,uint32(p)+36)=bp+base.B2i32(uint32(ay)<uint32(V))+int32(uint32(o)>>29)
I=int32(uint32(V)>>(uint(ax)%32))&63
A=64-I
if uint32(A)<=uint32(o){goto aa
}
aC=I
W=0
ab:aD=o-W
if aD!=0{goto ac
}
ad:aE=Fn11211(m,l1,b+352,1024)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if aE!=0{o=aE
goto Z
}
goto n
aa:az=b+120
if A!=0{goto ae
}
af:Fn2939(m,p,az)
a=m.M
if uint32(I^127)<uint32(o){goto ag
}
aB=A
ah:aC=0
W=aB
goto ab
ae:base.MemoryCopy(m,az+I,U,A)
goto af
ag:J=A
ai:Fn2939(m,p,U+J)
a=m.M
aA=J- -64
if uint32(J+127)<uint32(o){J=aA
goto ai
}
aB=aA
goto ah
ac:base.MemoryCopy(m,p+aC+40,U+W,aD)
goto ad
E:X=24236444
goto e
F:X=24236892
goto e
G:bw= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=bw+20
bx=Fn13850(m,l2,0,8909494,b)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto b
H:bC=Fn11471(m,8414998)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(l2))=bC
goto b
I:Fn18570(m,h)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+16)=bG+20
bH=Fn13850(m,l2,0,9586903,b+16)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto b
K:aH=0
bW=Fn18604(m,i,q,b+80,h,aH,aH)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW==0{goto aj
}
b4= *_i32(a,uint32(b)+80)
b5=0
*_u8(a,uint32(q+b4))=uint8(b5)
Fn18570(m,h)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Fn17985(m,i)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
B= *_i32(a,uint32(b)+80)
v=Fn11462(m,(B+28)&-8)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(v)+16)=B
*_i64(a,uint32(v)+8)=0
*_i64(a,uint32(v))=94489280513
aI=v+20
if B!=0{goto ak
}
al:b9=0
*_u8(a,uint32(B+aI))=uint8(b9)
Fn11415(m,q)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb= *_i32(a,uint32(v)+16)
l=cb
x=v
goto c
aj:Fn18570(m,h)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
Fn17985(m,i)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn11415(m,q)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+48)=b1+20
b2=Fn13850(m,l2,0,8909556,b+48)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto b
ak:base.MemoryCopy(m,aI,q,B)
goto al
C:r=aJ
am:s=b+80
Z=b+352
aa= *_i32(a,uint32(s)+20)
aK=3
aL=aa+r<<(uint(aK)%32)
*_i32(a,uint32(s)+20)=aL
cd= *_i32(a,uint32(s)+24)
*_i32(a,uint32(s)+24)=cd+base.B2i32(uint32(aL)<uint32(aa))+int32(uint32(r)>>29)
L=int32(uint32(aa)>>(uint(aK)%32))&63
C=64-L
if uint32(C)<=uint32(r){goto an
}
aP=L
ab=0
ao:aQ=r-ab
if aQ!=0{goto ap
}
aq:aR=Fn11211(m,l1,b+352,1024)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if aR!=0{r=aR
goto am
}
goto D
an:aM=b+108
if C!=0{goto ar
}
as:Fn9191(m,s,aM)
a=m.M
if uint32(L^127)<uint32(r){goto at
}
aO=C
au:aP=0
ab=aO
goto ao
ar:base.MemoryCopy(m,aM+L,Z,C)
goto as
at:N=C
av:Fn9191(m,s,Z+N)
a=m.M
aN=N- -64
if uint32(N+127)<uint32(r){N=aN
goto av
}
aO=aN
goto au
ap:base.MemoryCopy(m,s+aP+28,Z+ab,aQ)
goto aq
u:k=aS
aw:w=b+80
O=b+352
ad= *_i32(a,uint32(w))
aT=(ad+k)&536870911
*_i32(a,uint32(w))=aT
cj= *_i32(a,uint32(w)+4)
*_i32(a,uint32(w)+4)=cj+base.B2i32(uint32(aT)<uint32(ad))+int32(uint32(k)>>29)
ae=ad&63
if ae!=0{goto ax
}
af=O
E=k
ay:if uint32(E)<64{goto az
}
cl=Fn9135(m,w,af,E&-64)
a=m.M
aW=cl
ag=E&63
aA:if ag==0{goto d
}
base.MemoryCopy(m,b+104,aW,ag)
d:aX=Fn11211(m,l1,b+352,1024)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if aX!=0{k=aX
goto aw
}
goto v
ax:aU=b+104
aV=aU+ae
D=64-ae
if uint32(k)<uint32(D){goto aB
}
if D!=0{goto aC
}
aD:ck=Fn9135(m,w,aU,64)
a=m.M
af=O+D
E=k-D
goto ay
aB:if k==0{goto d
}
base.MemoryCopy(m,aV,O,k)
goto d
aC:base.MemoryCopy(m,aV,O,D)
goto aD
az:aW=af
ag=E
goto aA
w:a2=P
a3=aY
a4=a0
goto z
x:base.MemoryFill(m,F+a0,int32(0),P)
goto y
A:base.MemoryFill(m,F+a4,int32(0),a5)
goto B
o:cP=Fn11466(m,l,2,1)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
ai=cP
goto p
q:R=a7
a8=l
aj=x+20
aE:cT= *_i32(a,uint32(l0)+236)
a9=int32(*_u8(a,uint32(aj)))
cU=int32(*_u8(a,uint32(int32(uint32(a9)>>4))+uint32(_consts[24])))
*_u8(a,uint32(cT+R))=uint8(cU)
cV= *_i32(a,uint32(l0)+236)
ak=1
cW=int32(*_u8(a,uint32(a9&15)+uint32(_consts[24])))
*_u8(a,uint32(cV+R+ak))=uint8(cW)
ba=R+2
bb=a8-ak
if bb!=0{R=ba
a8=bb
aj=aj+ak
goto aE
}
cX= *_i32(a,uint32(l0)+236)
al=ba
bc=cX
goto r
}
func Fn6145(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,al,b,am,an,ao,E,F,ap,aq,ar,G,as,at,c,au int32
var av,aw,ax,ay,az,aA,H,aB,u,I,J,aC,K,p,v,L int32
var aD,aE,aF,N,w,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ int32
var aR,aS,j,aT,x,O,aU,aV,k,P,Q,aW,aX,l,aY,aZ int32
var d,a0,a1,a2,R,a3,S,a4,T,n,a5,a6,a7,a8,e,a9 int32
var ba,bb,U,bc,V,bd,be,bf,bg,bh,bi,bj,bk,bl,g,q int32
var bm,W,bn,X,bo,bp,bq,y,Y,br,bs,bt,bu,Z,aa,bv int32
var bw,r,bx,ab,ac,z,h,A,o,ad,B,ae,af,s,t,ag int32
var ah,by,bz,C,bA,bB,i,bC,bD,ai,bE,D,bF,aj,bG int32
var ak,bH,bI,bJ,bK,bL,bM int64
_=av
f=0
al=m.G0
b=al-128
m.G0=b
*_i32(a,uint32(b)+116)=f
*_i32(a,uint32(b)+112)=f
*_i32(a,uint32(b)+108)=f
*_i32(a,uint32(b)+104)=f
ak= -1
*_i64(a,uint32(b)+80)=ak
*_i64(a,uint32(b)+72)=ak
*_i32(a,uint32(b)+64)=f
*_i64(a,uint32(b)+56)=0
am= *_i32(a,uint32(l0)+28)
an=int32(*_u8(a,uint32(l0)+24))
ao= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(b+40))=b+92
*_i32(a,uint32(b+36))=b+104
*_i32(a,uint32(b+32))=b+72
*_i32(a,uint32(b+28))=b+80
*_i32(a,uint32(b+24))=b+116
*_i32(a,uint32(b+20))=b+96
E=16
*_i32(a,uint32(b+E))=b+108
*_i32(a,uint32(b)+4)=ao
*_i32(a,uint32(b)+12)=b+100
*_i32(a,uint32(b)+8)=b+112
*_i32(a,uint32(b))=b+120
if an==8{goto o
}
F=f
p:ap=Fn11539(m,am,F,8571132,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap== -1{goto q
}
ar= *_i32(a,uint32(b)+100)
if ar==0{goto f
}
G= *_i32(a,uint32(b)+120)
as=int32(*_u8(a,uint32(G)+8))
if as==8{goto r
}
s:au= *(*int32)(unsafe.Add(a,_consts[26]))
av=Fn11970(m,au,8421528,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+128
return
o:F=l0+E
goto p
a:return
q: *_i32(a,uint32(l1)+8)=2
goto b
t:aA= *_i32(a,uint32(b)+96)
if aA!=0{goto u
}
H=1
v:aB= *_i32(a,uint32(b)+108)
if aB!=0{goto w
}
u=1
x:bH= *_i64(a,uint32(b)+80)
bI= *_i64(a,uint32(b)+72)
if 0<=bH|bI{goto y
}
I=u
z:J=I+l3
aC= *_i32(a,uint32(b)+104)
if aC!=0{goto A
}
K=J
B:p=K+l2
v= *_i32(a,uint32(b)+116)
if v==0{w=p
goto g
}
L= *_i32(a,uint32(v))
aD=int32(*_u8(a,uint32(v)+8))
if aD==7{goto C
}
aF= *_i32(a,uint32(L)+16)
if aF!=0{goto D
}
N=p
E:w=N
g:Fn6483(m,b+56,w,9184345,4)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(b)+112)
aI= *_i32(a,uint32(b)+100)
Fn6525(m,b+56,aH,aI,c,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(b)+108)
if aK==0{goto h
}
aL= *_i32(a,uint32(b)+96)
if aL==0{goto h
}
Fn6484(m,b+56,9172949,2)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(b)+108)
aO= *_i32(a,uint32(b)+96)
Fn6484(m,b+56,aN,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
h:bJ= *_i64(a,uint32(b)+80)
if bJ<0{goto i
}
bK= *_i64(a,uint32(b)+72)
if bK<0{goto i
}
Fn6484(m,b+56,9193385,5)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
bL= *_i64(a,uint32(b)+80)
Fn6521(m,b+56,bL)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
bM= *_i64(a,uint32(b)+72)
Fn6521(m,b+56,bM)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
i:j= *_i32(a,uint32(b)+116)
if j==0{goto c
}
aT=int32(*_u8(a,uint32(j)+8))
switch aT-6{case 0:goto F
case 1:goto G
default:}
a7=Fn13655(m,j)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
e=a7
j:Fn6484(m,b+56,9196094,3)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(e)+16)
Fn6484(m,b+56,e+20,ba)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
U= *_i32(a,uint32(e)+4)
if U&64!=0{goto c
}
bc= *_i32(a,uint32(e))
V=bc-1
*_i32(a,uint32(e))=V
if V!=0{goto c
}
if U&128!=0{goto H
}
Fn11415(m,e)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
c:if l2!=0{goto I
}
J:if l3!=0{goto K
}
L:bg= *_i32(a,uint32(b)+104)
if bg==0{goto k
}
bh= *_i32(a,uint32(b)+92)
if bh==0{goto k
}
Fn6484(m,b+56,9295379,5)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(b)+104)
bk= *_i32(a,uint32(b)+92)
Fn6525(m,b+56,bj,bk,c,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
k:g= *_i32(a,uint32(b)+60)
q= *_i32(a,uint32(b)+56)
bm=int32(*_u8(a,uint32(c)+148))
if bm&2!=0{goto M
}
br=Fn6489(m,c,q,g)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if 0<=br{goto l
}
Fn11415(m,q)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
N:ax=Fn6590(m,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if 0<=ax{goto t
}
Fn6055(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto f
r:at= *_i32(a,uint32(G))
c= *_i32(a,uint32(at-8))
if c!=0{goto N
}
goto s
u:H=3
goto v
w:u=H
goto x
y:I=u+3
goto z
A:K=J+2
goto B
C:aE= *_i32(a,uint32(L)+24)
w=aE+p
goto g
D:N=p+2
goto E
F:n= *_i32(a,uint32(j))
a5=int32(*_u8(a,uint32(n)+4))
if a5&64!=0{e=n
goto j
}
a6= *_i32(a,uint32(n))
*_i32(a,uint32(n))=a6+1
e=n
goto j
G:x= *_i32(a,uint32(j))
O= *_i32(a,uint32(x)+20)
if O==0{goto c
}
aU= *_i32(a,uint32(x)+8)
aV= *_i32(a,uint32(x)+16)
k=aV
P=O
O:Q=int32(*_u8(a,uint32(k+8)))
if Q!=6{goto P
}
l= *_i32(a,uint32(k))
aY=int32(*_u8(a,uint32(l)+4))
if aY&64!=0{d=l
goto m
}
aZ= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aZ+1
d=l
m:Fn6484(m,b+56,9196094,3)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(d)+16)
Fn6484(m,b+56,d+20,a1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
R= *_i32(a,uint32(d)+4)
if R&64!=0{goto d
}
a3= *_i32(a,uint32(d))
S=a3-1
*_i32(a,uint32(d))=S
if S!=0{goto d
}
if R&128!=0{goto Q
}
Fn11415(m,d)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
d:T=P-1
if T!=0{k=k+(32-aU<<2&16)
P=T
goto O
}
goto c
P:if Q==0{goto d
}
aW=Fn13655(m,k)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
d=aW
goto m
Q:Fn38023(m,d)
a=m.M
goto d
H:Fn38023(m,e)
a=m.M
goto c
I:Fn6484(m,b+56,9320840,4)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto J
K:Fn6484(m,b+56,9331889,5)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto L
l:Fn11415(m,q)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Z=int32(*_u16(a,uint32(c)+148))
if Z==0{goto R
}
if Z&2!=0{goto n
}
r=Fn6501(m,c,b+124)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if r!=0{goto S
}
T: *_i32(a,uint32(l1)+8)=2
goto b
M:W= *_i32(a,uint32(c)+164)
if W!=0{goto U
}
V:Fn13748(m,c+164,g)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(c)+164)
bq= *_i32(a,uint32(c)+168)
y=bq
Y=bp
W:if g!=0{goto X
}
Y: *_i32(a,uint32(c)+168)=g+y
goto l
U:bn= *_i32(a,uint32(c)+172)
X= *_i32(a,uint32(c)+168)
if uint32(g)<uint32(bn-X){y=X
Y=W
goto W
}
goto V
X:base.MemoryCopy(m,y+Y,q,g)
goto Y
R:aa=0
bv=Fn6508(m,l0,l1,c,aa,aa)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if 0<=bv{goto b
}
*_i32(a,uint32(l1)+8)=2
goto b
n:C=Fn6595(m,c)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(C)+8)=0
*_i32(a,uint32(C))=4582
bB=int32(*_u8(a,uint32(c)+200))
*_u8(a,uint32(C)+4)=uint8(bB)
i= *_i32(a,uint32(l0)+16)
bC=int32(*_u8(a,uint32(l0)+24))
if bC!=10{goto Z
}
D= *_i32(a,uint32(i)+8)
bF= *_i32(a,uint32(i)+12)
aj= *_i32(a,uint32(i)+16)
*_i32(a,uint32(l1)+8)=aj
*_i32(a,uint32(l1)+4)=bF
*_i32(a,uint32(l1))=D
if aj&65280==0{goto b
}
bG= *_i32(a,uint32(D))
*_i32(a,uint32(D))=bG+1
goto b
S:ab=9314852
ac=int32(*_u8(a,uint32(r)))
if ac==0{goto aa
}
z=r+1
h=ab
A=6
o=ac
ab:ad=int32(*_u8(a,uint32(h)))
if o!=ad{s=h
t=o
goto e
}
if ad==0{s=h
t=o
goto e
}
if A==0{s=h
t=o
goto e
}
B=1
ae=h+B
af=int32(*_u8(a,uint32(z)))
if af!=0{z=z+B
h=ae
A=A-B
o=af
goto ab
}
s=ae
t=0
e:ag=s
ah=t
ac:by=int32(*_u8(a,uint32(ag)))
Fn11415(m,r)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if ah-by==0{goto n
}
goto T
aa:ag=ab
ah=0
goto ac
Z:bD= *_i32(a,uint32(l0)+20)
ai= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=ai
*_i32(a,uint32(l1)+4)=bD
*_i32(a,uint32(l1))=i
if ai&65280==0{goto b
}
bE= *_i32(a,uint32(i))
*_i32(a,uint32(i))=bE+1
goto b
}
func Fn8898(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var y,a4,h,ay,i,e,f,a5,az,ao,aA,a6,p,z,J,a7 int32
var a8,a9,ba,K,bb,aB,L,bc,bd,j,A,N,be,aC,bf,bg int32
var B,bh,bi,bj,bk,bl,r,s,t,bm,g,q,b,c,d,bn int32
var aD,O,bo,bp,k,C,P,bq,ap,br,bs,aE,bt,aF,bu,bv int32
var bw,bx,by,bz,aG,Q,bA,bB,l,D,R,bC,aH,bD,bE,aI int32
var bF,aJ,bG,bH,bI,bJ,bK,bL,aK,aL,aM,aN,aO,aq,ar,as int32
var S,at,au,u,n,T,v,E,aP,U,bM,bN,o,F,V,bO int32
var W,bP,bQ,G,aQ,bR,aR,bS,bT,aS,bU,bV,bW,bX,aT,aU int32
var aV,aW,aX,av,X,w,x,Y,Z,aw,aY,H,bY,aa,I,ab int32
var bZ,ac,aZ,ad,b0,a0,b1,a1,b2,a2,ax,a3,ae,af,ag,ah int32
var ai,aj,ak,al,am,an,b3 int32
y=0
a4=m.G0
h=a4-16
*_i32(a,uint32(h)+8)=y
if l2!=0{goto k
}
ay=y
l:if ay==0{goto m
}
g= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(l2))
b= *_i32(a,uint32(l1))
c= *_i32(a,uint32(l4))
d= *_i32(a,uint32(l3))
bn= *_i32(a,uint32(l0)+20)
switch bn-1{case 0:goto n
case 1:goto o
default:ar=d
as=b
S=q
at=c
au=g
}
p:if uint32(S)<3{X=ar
w=as
x=S
Y=at
Z=au
goto d
}
u=ar
n=as
T=S
v=at
E=au
q:if 3<uint32(E){o=u
F=v
V=E
goto e
}
aP= *_i32(a,uint32(l0)+12)
if aP==0{o=u
F=v
V=E
goto e
}
U= *_i32(a,uint32(l0)+16)
if uint32(v)<uint32(U){ae=u
af=n
ag=T
ah=v
ai=E
goto b
}
if U!=0{goto r
}
s:bM= *_i32(a,uint32(l0)+16)
bN= *_i32(a,uint32(l0)+28)
o=U+u
F=v-bM
V=bN
e:if uint32(F)<4{ae=o
af=n
ag=T
ah=F
ai=V
goto b
}
bO=int32(*_u8(a,uint32(n)))
W=2
bP=int32(*_u8(a,uint32(int32(uint32(bO)>>(uint(W)%32)))+uint32(_consts[27])))
*_u8(a,uint32(o))=uint8(bP)
bQ=int32(*_u8(a,uint32(n)))
G=4
aQ=n+1
bR=int32(*_u8(a,uint32(aQ)))
aR=255
bS=int32(*_u8(a,uint32((bQ<<(uint(G)%32)|int32(uint32(bR)>>(uint(G)%32)))&aR)+uint32(_consts[27])))
*_u8(a,uint32(o)+1)=uint8(bS)
bT=int32(*_u8(a,uint32(aQ)))
aS=n+W
bU=int32(*_u8(a,uint32(aS)))
bV=int32(*_u8(a,uint32((bT<<(uint(W)%32)|int32(uint32(bU)>>6))&aR)+uint32(_consts[27])))
*_u8(a,uint32(o)+2)=uint8(bV)
bW=int32(*_u8(a,uint32(aS)))
bX=int32(*_u8(a,uint32(bW)+uint32(_consts[27])))
*_u8(a,uint32(o)+3)=uint8(bX)
aT=V-G
aU=F-G
aV=3
aW=n+aV
aX=o+G
av=T-aV
if uint32(W)<uint32(av){u=aX
n=aW
T=av
v=aU
E=aT
goto q
}
X=aX
w=aW
x=av
Y=aU
Z=aT
d:if x==0{goto t
}
aw= *_i32(a,uint32(l0)+20)
aY=l0+aw
H=0
u:bY=int32(*_u8(a,uint32(H+w)))
*_i32(a,uint32(l0)+20)=H+(aw+1)
*_u8(a,uint32(H+(aY+37)))=uint8(bY)
aa=H+1
if x!=aa{H=aa
goto u
}
if 4<=uint32(x){goto v
}
a3=aa
w:aj=X
ak=a3+w
al=Y
am=Z
an=y
c: *_i32(a,uint32(l2))=an
*_i32(a,uint32(l1))=ak
*_i32(a,uint32(l0)+24)=am
*_i32(a,uint32(l4))=al
*_i32(a,uint32(l3))=aj
b3= *_i32(a,uint32(h)+8)
return b3
k:ay=l1
goto l
m: *_i32(a,uint32(h)+12)=0
i= *_i32(a,uint32(l0)+24)
e= *_i32(a,uint32(l4))
f= *_i32(a,uint32(l3))
a5= *_i32(a,uint32(l0)+20)
switch a5{case 0:r=f
s=e
t=i
goto a
case 1:goto x
case 2:goto y
default:}
*_i32(a,uint32(h)+12)=1
r=f
s=e
t=i
a: *_i32(a,uint32(l4))=s
*_i32(a,uint32(l3))=r
*_i32(a,uint32(l0)+24)=t
bm= *_i32(a,uint32(h)+12)
return bm
y:if 3<uint32(i){j=f
A=e
N=i
goto f
}
aB= *_i32(a,uint32(l0)+12)
if aB==0{j=f
A=e
N=i
goto f
}
L= *_i32(a,uint32(l0)+16)
if uint32(e)<uint32(L){goto z
}
if L!=0{goto A
}
B:bc= *_i32(a,uint32(l0)+16)
bd= *_i32(a,uint32(l0)+28)
j=f+L
A=e-bc
N=bd
f:if uint32(A)<=3{goto C
}
be=int32(*_u8(a,uint32(l0)+37))
aC=2
bf=int32(*_u8(a,uint32(int32(uint32(be)>>(uint(aC)%32)))+uint32(_consts[27])))
*_u8(a,uint32(j))=uint8(bf)
bg=int32(*_u8(a,uint32(l0)+37))
B=4
bh=int32(*_u8(a,uint32(l0)+38))
bi=int32(*_u8(a,uint32((bg<<(uint(B)%32)|int32(uint32(bh)>>(uint(B)%32)))&255)+uint32(_consts[27])))
*_u8(a,uint32(j)+1)=uint8(bi)
bj=int32(*_u8(a,uint32(l0)+38))
bk=61
*_u8(a,uint32(j)+3)=uint8(bk)
bl=int32(*_u8(a,uint32(bj<<(uint(aC)%32)&252)+uint32(_consts[27])))
*_u8(a,uint32(j)+2)=uint8(bl)
*_i32(a,uint32(l0)+20)=0
r=j+B
s=A-B
t=N-B
goto a
x:if 3<uint32(i){p=f
z=e
J=i
goto g
}
az= *_i32(a,uint32(l0)+12)
if az==0{p=f
z=e
J=i
goto g
}
ao= *_i32(a,uint32(l0)+16)
if uint32(e)<uint32(ao){goto D
}
if ao!=0{goto E
}
F:aA= *_i32(a,uint32(l0)+16)
a6= *_i32(a,uint32(l0)+28)
p=f+aA
z=e-aA
J=a6
g:if uint32(z)<=3{goto G
}
a7=int32(*_u8(a,uint32(l0)+37))
a8=int32(*_u8(a,uint32(int32(uint32(a7)>>2))+uint32(_consts[27])))
*_u8(a,uint32(p))=uint8(a8)
a9=int32(*_u8(a,uint32(l0)+37))
ba=15677
*_u16(a,uint32(p)+2)=uint16(ba)
K=4
bb=int32(*_u8(a,uint32(a9<<(uint(K)%32)&240)+uint32(_consts[27])))
*_u8(a,uint32(p)+1)=uint8(bb)
*_i32(a,uint32(l0)+20)=0
r=p+K
s=z-K
t=J-K
goto a
D:return 2
E:base.MemoryCopy(m,f,az,ao)
goto F
G: *_i32(a,uint32(h)+12)=2
r=p
s=z
t=J
goto a
z:return 2
A:base.MemoryCopy(m,f,aB,L)
goto B
C: *_i32(a,uint32(h)+12)=2
r=j
s=A
t=N
goto a
b: *_i32(a,uint32(h)+8)=2
aj=ae
ak=af
al=ah
am=ai
an=ag
goto c
h: *_i32(a,uint32(l0)+20)=0
aq=4
ar=aK+aq
as=aO+b
S=q+aM
at=aL-aq
au=aN-aq
goto p
o:if q==0{goto H
}
if 3<uint32(g){l=d
D=c
R=g
goto i
}
aG= *_i32(a,uint32(l0)+12)
if aG==0{l=d
D=c
R=g
goto i
}
Q= *_i32(a,uint32(l0)+16)
if uint32(c)<uint32(Q){goto I
}
if Q!=0{goto J
}
K:bA= *_i32(a,uint32(l0)+16)
bB= *_i32(a,uint32(l0)+28)
l=Q+d
D=c-bA
R=bB
i:if uint32(D)<4{ae=l
af=b
ag=q
ah=D
ai=R
goto b
}
bC=int32(*_u8(a,uint32(l0)+37))
aH=2
bD=int32(*_u8(a,uint32(int32(uint32(bC)>>(uint(aH)%32)))+uint32(_consts[27])))
*_u8(a,uint32(l))=uint8(bD)
bE=int32(*_u8(a,uint32(l0)+37))
aI=4
bF=int32(*_u8(a,uint32(l0)+38))
aJ=255
bG=int32(*_u8(a,uint32((bE<<(uint(aI)%32)|int32(uint32(bF)>>(uint(aI)%32)))&aJ)+uint32(_consts[27])))
*_u8(a,uint32(l)+1)=uint8(bG)
bH=int32(*_u8(a,uint32(l0)+38))
bI=int32(*_u8(a,uint32(b)))
bJ=int32(*_u8(a,uint32((bH<<(uint(aH)%32)|int32(uint32(bI)>>6))&aJ)+uint32(_consts[27])))
*_u8(a,uint32(l)+2)=uint8(bJ)
bK=int32(*_u8(a,uint32(b)))
bL=int32(*_u8(a,uint32(bK)+uint32(_consts[27])))
*_u8(a,uint32(l)+3)=uint8(bL)
aK=l
aL=D
aM= -1
aN=R
aO=1
goto h
n:if uint32(q)<2{X=d
w=b
x=q
Y=c
Z=g
goto d
}
if 3<uint32(g){k=d
C=c
P=g
goto j
}
aD= *_i32(a,uint32(l0)+12)
if aD==0{k=d
C=c
P=g
goto j
}
O= *_i32(a,uint32(l0)+16)
if uint32(c)<uint32(O){goto L
}
if O!=0{goto M
}
N:bo= *_i32(a,uint32(l0)+16)
bp= *_i32(a,uint32(l0)+28)
k=O+d
C=c-bo
P=bp
j:if uint32(C)<4{ae=k
af=b
ag=q
ah=C
ai=P
goto b
}
bq=int32(*_u8(a,uint32(l0)+37))
ap=2
br=int32(*_u8(a,uint32(int32(uint32(bq)>>(uint(ap)%32)))+uint32(_consts[27])))
*_u8(a,uint32(k))=uint8(br)
bs=int32(*_u8(a,uint32(l0)+37))
aE=4
bt=int32(*_u8(a,uint32(b)))
aF=255
bu=int32(*_u8(a,uint32((bs<<(uint(aE)%32)|int32(uint32(bt)>>(uint(aE)%32)))&aF)+uint32(_consts[27])))
*_u8(a,uint32(k)+1)=uint8(bu)
bv=int32(*_u8(a,uint32(b)))
bw=int32(*_u8(a,uint32(b)+1))
bx=int32(*_u8(a,uint32((bv<<(uint(ap)%32)|int32(uint32(bw)>>6))&aF)+uint32(_consts[27])))
*_u8(a,uint32(k)+2)=uint8(bx)
by=int32(*_u8(a,uint32(b)+1))
bz=int32(*_u8(a,uint32(by)+uint32(_consts[27])))
*_u8(a,uint32(k)+3)=uint8(bz)
aK=k
aL=C
aM= -2
aN=P
aO=ap
goto h
L:return 2
M:base.MemoryCopy(m,d,aD,O)
goto N
H:aj=d
ak=b
al=c
am=g
an=y
goto c
I:return 2
J:base.MemoryCopy(m,d,aG,Q)
goto K
r:base.MemoryCopy(m,u,aP,U)
goto s
t:aj=X
ak=w
al=Y
am=Z
an=y
goto c
v:I=aa
O:ab=I+w
bZ=int32(*_u8(a,uint32(ab)))
ac=I+aw
aZ=1
*_i32(a,uint32(l0)+20)=ac+aZ
ad=I+aY
*_u8(a,uint32(ad+37))=uint8(bZ)
b0=int32(*_u8(a,uint32(ab+aZ)))
a0=2
*_i32(a,uint32(l0)+20)=ac+a0
*_u8(a,uint32(ad+38))=uint8(b0)
b1=int32(*_u8(a,uint32(ab+a0)))
a1=3
*_i32(a,uint32(l0)+20)=ac+a1
*_u8(a,uint32(ad+39))=uint8(b1)
b2=int32(*_u8(a,uint32(ab+a1)))
a2=4
*_i32(a,uint32(l0)+20)=ac+a2
*_u8(a,uint32(ad+40))=uint8(b2)
ax=I+a2
if x!=ax{I=ax
goto O
}
a3=ax
goto w
}
func Fn9127(m*base.Module,l0 int32,l1 int32){a:=m.M
var ah,a6,d,z,ai,a7,L,a8,aj,a9,ba,N,ak,al,O,bb int32
var am,bc,bd,P,an,ao,ap,aq,be,ar,as,Q,bf,q,R,at int32
var S,au,av,aw,ax,bg,ay,az,T,bh,l,A,aA,aB,aC,aD int32
var e,f,i,j,bi,U,bj,aE,bk,bl,aF,aG,bm,bn,aH,bo int32
var b,k,bp,aI,n,c,bq,br,V,bs,aJ,bt,B,bu,W,X int32
var r,aK,Y,bv,Z,aa,aL,C,g,bw,aM,bx,aN,aO,by,D int32
var s,aP,aQ,t,aR,ab,aS,aT,ac,E,ad,u,v,aU,ae,w int32
var af,bz,F,x,bA,ag,o,y,aV,bB,bC,bD,aW,bE,p,bF int32
var aX,bG,bH,aY,aZ,a0,G,H,I,J,bI int32
var bJ,K,bK,a1,a2 int64
var h,a3,a4,a5 float64
_=bv
ah=0
a6=m.G0
d=a6-32
m.G0=d
*_i64(a,uint32(d)+16)=0
z= *_i32(a,uint32(l0)+28)
if uint32(z-5)<=4294967291{goto r
}
L=l0+48
a8=int32(*_u8(a,uint32(l0)+56))
if a8&254==4{goto s
}
aj=1
a9=Fn11530(m,L,d+28,aj)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9!=0{goto j
}
G=9
H=L
I=aj
J=22
e:Fn11503(m,G,I,0,J,H)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
b:m.G0=d+32
return
r:ai=1
Fn11502(m,ai,4)
a=m.M
a7=m.ExcPending
if a7==0{G=ai
H=ah
I=ah
J=0
goto e
}
a:return
j:N=1
ak=9510910
al=9510092
if z==N{goto t
}
O=l0- -64
bb=int32(*_u8(a,uint32(l0)+72))
if bb==4{goto u
}
am=2
bc=Fn11526(m,O,d+16,am)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc!=0{goto k
}
G=9
H=O
I=am
J=0
goto e
s: *_i32(a,uint32(d)+28)=L
goto j
l:G=9
H=aZ
I=a0
J=5
goto e
f:K= *_i64(a,uint32(d)+16)
if uint64(K-2147483648)<=18446744069414584319{goto v
}
U= *_i32(a,uint32(d)+28)
bj=int32(*_u8(a,uint32(U)+8))
if bj==4{goto w
}
h= *_f64(a,uint32(U))
if base.F64_ge(base.F64_abs(h),float64(4.503599627370496e+15))==0{goto g
}
if base.F64_ge(h,float64(9.223372036854776e+18))!=0{goto g
}
if base.F64_lt(h,float64(-9.223372036854776e+18))!=0{goto g
}
aG=Fn9126(m,base.I64_trunc_sat_f64_s(h),K,j,f,i,e)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(l1))=aG
bn= *_i32(a,uint32(aG)+4)
if bn&64!=0{goto x
}
aH=262
y: *_i32(a,uint32(l1)+8)=aH
goto b
t:e=1
f=N
i=ak
j=al
goto f
k:if uint32(z)<3{e=1
f=N
i=ak
j=al
goto f
}
P=l0+80
an=int32(*_u8(a,uint32(l0)+88))
if an!=6{goto z
}
ar= *_i32(a,uint32(P))
if ar!=0{Q=ar
goto m
}
as=0
q=as
R=as
n:if z!=4{goto A
}
S=l0+96
au=int32(*_u8(a,uint32(l0)+104))
if au!=6{goto B
}
ay= *_i32(a,uint32(S))
if ay!=0{T=ay
goto o
}
az=0
l=az
A=az
h:if l!=0{goto C
}
aA=1
D:if q!=0{goto E
}
aB=1
F:if l!=0{goto G
}
aC=9510910
H:if q!=0{goto I
}
aD=9510092
J:e=aA
f=aB
i=aC
j=aD
goto f
u:bJ= *_i64(a,uint32(O))
*_i64(a,uint32(d)+16)=bJ
goto k
m:bf= *_i32(a,uint32(Q)+16)
q=Q+20
R=bf
goto n
z:ao=0
if an==1{q=ao
R=ao
goto n
}
ap=3
aq=Fn11520(m,P,ap)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if aq!=0{Q=aq
goto m
}
aZ=P
a0=ap
goto l
A:at=0
l=at
A=at
goto h
o:bh= *_i32(a,uint32(T)+16)
l=T+20
A=bh
goto h
B:av=0
if au==1{l=av
A=av
goto h
}
aw=4
ax=Fn11520(m,S,aw)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if ax==0{aZ=S
a0=aw
goto l
}
T=ax
goto o
C:aA=A
goto D
E:aB=R
goto F
G:aC=l
goto H
I:aD=q
goto J
v: *_i64(a,uint32(d))=9223372034707292160
Fn11511(m,2,9101494,d)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto b
w:bK= *_i64(a,uint32(U))
aE=Fn9126(m,bK,K,j,f,i,e)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(l1))=aE
bl= *_i32(a,uint32(aE)+4)
if bl&64!=0{goto K
}
aF=262
L: *_i32(a,uint32(l1)+8)=aF
goto b
K:aF=6
goto L
g:bo=m.G0
b=bo-48
m.G0=b
if base.F64_lt(h,float64(0))!=0{goto M
}
a3=h
N:k=base.I32_wrap_i64(K)
a4=Fn9082(m,a3,k,1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_f64(a,uint32(b)+40)=a4
aI=0
if aI<k{goto O
}
n=aI
P: *_i32(a,uint32(b)+32)=n
c=Fn13852(m,0,9286859,b+32)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if c==0{p=0
goto c
}
br=int32(*_u8(a,uint32(c)+20))
if 9<uint32((br-48)&255){goto Q
}
if k<=0{goto p
}
V=c+20
bs=Fn37992(m,V,9510818)
a=m.M
aJ=bs+V
bt=int32(*_u8(a,uint32(aJ)))
if bt!=0{goto R
}
B=0
S:if B==0{goto p
}
W=B
X=0
r=B-V
T:if i!=0{goto U
}
Y=r
V:bv=base.B2i32(k<=0)
if k<=0{aa=Y
goto q
}
Z=Y+n
if j==0{aa=Z
goto q
}
a2=base.I64_extend_i32_u(Z)+base.I64_extend_i32_u(f)
if 4294967296<=uint64(a2){goto W
}
aa=base.I32_wrap_i64(a2)
q:a5=float64(0)
aL=base.F64_ne(a4,a5)&base.F64_lt(h,a5)
C=aa+aL
g=Fn11462(m,(C+28)&-8)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
aM=g+C
bx=0
*_u8(a,uint32(aM)+20)=uint8(bx)
aN=19
aO=aM+aN
by= *_i32(a,uint32(c)+16)
D=by+aN
if k<=0{u=aO
v=D
goto i
}
s=c+D-W
aP=n-s
if uint32(aP)<=uint32(n){goto X
}
aQ=0
Y:if X!=0{goto Z
}
t=aQ
aa:if t!=0{goto ab
}
ab=aO
ac:if X==0{goto ad
}
ac=ab
E=D
ae:if j==0{u=ac
v=E
goto i
}
ad=ac-f
if f==0{u=ad
v=E
goto i
}
base.MemoryCopy(m,ad+1,j,f)
u=ad
v=E
i:if 20<=v{goto af
}
aV=u
ag:if aL!=0{goto ah
}
ai: *_i32(a,uint32(g)+16)=C
bC=int32(*_u8(a,uint32(c)+4))
if bC&64!=0{p=g
goto c
}
bD= *_i32(a,uint32(c))
aW=bD-1
*_i32(a,uint32(c))=aW
if aW!=0{p=g
goto c
}
Fn11415(m,c)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
p=g
c:m.G0=b+48
*_i32(a,uint32(l1))=p
bH= *_i32(a,uint32(p)+4)
if bH&64!=0{goto aj
}
aY=262
ak: *_i32(a,uint32(l1)+8)=aY
goto b
x:aH=6
goto y
M:a3=base.F64_neg(h)
goto N
O:n=k
goto P
W: *_i32(a,uint32(b)+12)=f
aX=1
*_i32(a,uint32(b)+8)=aX
*_i32(a,uint32(b)+4)=Z
*_i32(a,uint32(b))=8843547
Fn13872(m,aX,9513945,b)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
al: *_i32(a,uint32(b)+28)=r
*_i32(a,uint32(b)+24)=e
*_i32(a,uint32(b)+20)=aK
*_i32(a,uint32(b)+16)=8843547
Fn13872(m,1,9513945,b+16)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
Q:p=c
goto c
p:bu= *_i32(a,uint32(c)+16)
W=0
X=1
r=bu
goto T
R:B=aJ
goto S
U:aK=base.I32_div_u_s(r-1,int32(3))
a1=base.I64_extend_i32_u(r)+base.I64_extend_i32_u(aK)*base.I64_extend_i32_u(e)
if 4294967296<=uint64(a1){goto al
}
Y=base.I32_wrap_i64(a1)
goto V
X:aQ=aP
goto Y
Z:t=n
goto aa
ab:aR=C-t+g
if t!=0{goto am
}
an:ab=aR+19
goto ac
am:base.MemoryFill(m,aR+20,int32(48),t)
goto an
ad:aS=ab-s
if s!=0{goto ao
}
ap:ac=aS
E=D+(s^ -1)
goto ae
ao:aT=1
base.MemoryCopy(m,aS+aT,W+aT,s)
goto ap
af:aU=0
ae=u
w=v
af=aU
aq:bz=int32(*_u8(a,uint32(c+w)))
*_u8(a,uint32(ae))=uint8(bz)
F=ae-1
if i==0{o=F
y=af
goto d
}
x=af+1
bA=base.I32_rem_s(x,int32(3))
if w==20{o=F
y=x
goto d
}
if bA!=0{o=F
y=x
goto d
}
ag=F+(aU-e)
if e==0{o=ag
y=x
goto d
}
base.MemoryCopy(m,ag+1,i,e)
o=ag
y=x
d:if 20<uint32(w){ae=o
w=w-1
af=y
goto aq
}
aV=o
goto ag
ah:bB=45
*_u8(a,uint32(aV))=uint8(bB)
goto ai
aj:aY=6
goto ak
}
func Fn10155(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ay,b,s,O,P,Q,d,az,aA,R,aB,aC,aD,aE,S,aF int32
var T,h,t,u,aG,aH,U,p,aI,V,W,v,w,aJ,aK,aL int32
var aM,x,X,aN,g,Y,y,aO,aP,aQ,Z,c,aa,ab,e,aR int32
var l,ac,aS,aT,ad,aU,aV,aW,aX,z,n,aY,aZ,ae,a0,a1 int32
var a2,a3,A,B,af,a4,a5,ag,a6,a7,a8,a9,C,D,ba,bb int32
var ah,bc,bd,be,bf,E,q,ai,bg,bh,aj,bi,bj,bk,bl,F int32
var i,bm,bn,ak,bo,bp,bq,br,G,j,bs,bt,bu,bv,bw,bx int32
var by,bz,bA,bB,bC,al,am,bD,bE,bF,an,bG,H,I,o,bH int32
var bI,ao,bJ,bK,ap,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV int32
var bW,bX,bY,bZ,aq,b0,b1,b2,f,ar,as,k,J,K,b3,b4 int32
var at,r,b5,au,av,L,N,b6,b7,b8,b9 int32
var ca,aw,ax,cb,cc,cd,ce,cf,cg,ch int64
var ci,cj,ck float64
ay=m.G0
b=ay-192
m.G0=b
if l3!=0{d=23640176
goto c
}
ca= *(*int64)(unsafe.Add(a,_consts[28]))
aw=1
ax=ca-aw
if uint64(ax)<=uint64(aw){goto q
}
r:d=23640368
c:az= *_i32(a,uint32(d)+52)
if l1!=0{goto s
}
R=9844351
t: *_i32(a,uint32(b)+176)=R
Fn9948(m,l0,az,b+176)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if l2!=0{goto u
}
v:aD= *_i32(a,uint32(d)+60)
if l1!=0{goto w
}
S=9844351
x: *_i32(a,uint32(b))=S
Fn9948(m,l0,aD,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
T= *_i32(a,uint32(d)+56)
h=Fn37997(m,T)
a=m.M
t= *_i32(a,uint32(l0)+4)
if t==0{goto e
}
u= *_i32(a,uint32(l0))
if u==0{goto e
}
if uint32(t-1)<uint32(h+u){goto e
}
aG= *_i32(a,uint32(l0)+8)
v=aG
w=u
g:if h!=0{goto y
}
z:aJ= *_i32(a,uint32(l0)+8)
aK= *_i32(a,uint32(l0))
aL=0
*_u8(a,uint32(aJ+aK+h))=uint8(aL)
aM= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aM+h
A:m.G0=b+192
return
q:s=23640272
if base.I32_wrap_i64(ax)==1{d=s
goto c
}
O= *(*int32)(unsafe.Add(a,_consts[29]))
if O== -1{goto B
}
Q=O
C:if Q!=0{d=s
goto c
}
cb= *(*int64)(unsafe.Add(a,_consts[28]))
if cb==2{d=s
goto c
}
goto r
B:P=Fn14071(m,1)
a=m.M
*(*int32)(unsafe.Add(a,_consts[29]))=P
Q=P
goto C
s:aA= *_i32(a,uint32(d)+84)
R=aA
goto t
a:return
D:x= *_i32(a,uint32(l2))
X= *_i32(a,uint32(x)+20)
if X!=0{goto E
}
F:as= *_i32(a,uint32(d)+56)
k=Fn37997(m,as)
a=m.M
J= *_i32(a,uint32(l0)+4)
if J==0{goto f
}
K= *_i32(a,uint32(l0))
if K==0{goto f
}
if uint32(J-1)<uint32(k+K){goto f
}
b3= *_i32(a,uint32(l0)+8)
L=b3
N=K
h:if k!=0{goto G
}
H:b6= *_i32(a,uint32(l0)+8)
b7= *_i32(a,uint32(l0))
b8=0
*_u8(a,uint32(b6+b7+k))=uint8(b8)
b9= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=b9+k
goto A
u:aC=int32(*_u8(a,uint32(l2)+8))
if aC==7{goto D
}
goto v
w:aE= *_i32(a,uint32(d)+84)
S=aE
goto x
e:aH= *_i32(a,uint32(l0)+8)
U=h+1024
p=Fn38025(m,aH,t+U)
a=m.M
*_i32(a,uint32(l0)+8)=p
aI= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aI+U
V= *_i32(a,uint32(l0))
if V!=0{v=p
w=V
goto g
}
W=0
*_u8(a,uint32(p))=uint8(W)
v=p
w=W
goto g
y:base.MemoryCopy(m,v+w,T,h)
goto z
E:aN= *_i32(a,uint32(x)+16)
g=aN
Y=X
y=0
I:aO=int32(*_u8(a,uint32(x)+8))
if aO&4!=0{goto J
}
aP=int32(*_u8(a,uint32(g)+8))
if aP!=12{goto K
}
aQ= *_i32(a,uint32(g))
Z=aQ
L:c=Z
aa=g+32
M:ab=int32(*_u8(a,uint32(c)+8))
if ab==0{f=y
goto b
}
e=y+1
if ab!=7{f=e
goto b
}
aR= *_i32(a,uint32(c))
l=Fn13251(m,aR,8930911,4)
a=m.M
ac=0
aS=int32(*_u8(a,uint32(c)+8))
switch aS-7{case 0:goto N
case 1:goto O
default:z=ac
}
i:n=Fn13251(m,z,8402641,6)
a=m.M
aY=int32(*_u8(a,uint32(c)+8))
switch aY-7{case 0:goto P
case 1:goto Q
default:A=ac
}
j:B=Fn13251(m,A,8549002,5)
a=m.M
af=0
a4=int32(*_u8(a,uint32(c)+8))
switch a4-7{case 0:goto R
case 1:goto S
default:C=af
}
k:D=Fn13251(m,C,8922776,4)
a=m.M
ba=int32(*_u8(a,uint32(c)+8))
switch ba-7{case 0:goto T
case 1:goto U
default:E=af
}
l:q=Fn13251(m,E,8721985,8)
a=m.M
ai=0
bg=int32(*_u8(a,uint32(c)+8))
switch bg-7{case 0:goto V
case 1:goto W
default:F=ai
}
m:i=Fn13251(m,F,8947381,4)
a=m.M
bm=int32(*_u8(a,uint32(c)+8))
switch bm-7{case 0:goto X
case 1:goto Y
default:G=ai
}
n:j=Fn13251(m,G,8928476,4)
a=m.M
if l==0{f=e
goto b
}
if n==0{f=e
goto b
}
if q==0{f=e
goto b
}
if i==0{f=e
goto b
}
if j==0{f=e
goto b
}
bs=int32(*_u8(a,uint32(l)+8))
if bs!=5{f=e
goto b
}
bt=int32(*_u8(a,uint32(n)+8))
if bt!=4{f=e
goto b
}
bu=int32(*_u8(a,uint32(q)+8))
if bu!=6{f=e
goto b
}
bv=int32(*_u8(a,uint32(i)+8))
if bv!=6{f=e
goto b
}
bw=int32(*_u8(a,uint32(j)+8))
if bw!=4{f=e
goto b
}
if B==0{goto d
}
if D==0{goto d
}
bx=int32(*_u8(a,uint32(B)+8))
if bx!=6{goto d
}
by=int32(*_u8(a,uint32(D)+8))
if by!=6{goto d
}
bz= *_i32(a,uint32(B))
bA= *_i32(a,uint32(q))
bB= *_i32(a,uint32(D))
bC=Fn37990(m,bB+20,9113645)
a=m.M
if bC!=0{goto Z
}
al=9362338
aa: *_i32(a,uint32(b)+164)=al
am=20
*_i32(a,uint32(b)+160)=bz+am
*_i32(a,uint32(b)+168)=bA+am
bD=Fn9949(m,8606163,b+160)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
o=bD
ab:if l3!=0{goto ac
}
if l1!=0{goto ad
}
aq=9844351
ae:b0= *_i32(a,uint32(d)+64)
ck= *_f64(a,uint32(l))
b1= *_i32(a,uint32(i))
cg= *_i64(a,uint32(n))
ch= *_i64(a,uint32(j))
*_i64(a,uint32(b+56))=ch
*_i32(a,uint32(b+44))=o
*_i32(a,uint32(b+40))=e
*_i64(a,uint32(b+32))=cg
*_i32(a,uint32(b+48))=b1+20
*_f64(a,uint32(b)+24)=ck
*_i32(a,uint32(b)+16)=aq
Fn9948(m,l0,b0,b+16)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
af:Fn38023(m,o)
a=m.M
f=e
b:ar=Y-1
if ar!=0{g=aa
Y=ar
y=f
goto I
}
goto F
J:c=g
aa=g+16
goto M
K:Z=g
goto L
O:ad= *_i32(a,uint32(c))
aU= *_i32(a,uint32(ad)+20)
aV= *_i32(a,uint32(aU)+56)
aW=m.T0[aV].(func(*base.Module,int32)int32)(m,ad)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
z=aW
goto i
N:aT= *_i32(a,uint32(c))
z=aT
goto i
Q:ae= *_i32(a,uint32(c))
a0= *_i32(a,uint32(ae)+20)
a1= *_i32(a,uint32(a0)+56)
a2=m.T0[a1].(func(*base.Module,int32)int32)(m,ae)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
A=a2
goto j
P:aZ= *_i32(a,uint32(c))
A=aZ
goto j
S:ag= *_i32(a,uint32(c))
a6= *_i32(a,uint32(ag)+20)
a7= *_i32(a,uint32(a6)+56)
a8=m.T0[a7].(func(*base.Module,int32)int32)(m,ag)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
C=a8
goto k
R:a5= *_i32(a,uint32(c))
C=a5
goto k
U:ah= *_i32(a,uint32(c))
bc= *_i32(a,uint32(ah)+20)
bd= *_i32(a,uint32(bc)+56)
be=m.T0[bd].(func(*base.Module,int32)int32)(m,ah)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
E=be
goto l
T:bb= *_i32(a,uint32(c))
E=bb
goto l
W:aj= *_i32(a,uint32(c))
bi= *_i32(a,uint32(aj)+20)
bj= *_i32(a,uint32(bi)+56)
bk=m.T0[bj].(func(*base.Module,int32)int32)(m,aj)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
F=bk
goto m
V:bh= *_i32(a,uint32(c))
F=bh
goto m
Y:ak= *_i32(a,uint32(c))
bo= *_i32(a,uint32(ak)+20)
bp= *_i32(a,uint32(bo)+56)
bq=m.T0[bp].(func(*base.Module,int32)int32)(m,ak)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
G=bq
goto n
X:bn= *_i32(a,uint32(c))
G=bn
goto n
d:bF= *_i32(a,uint32(q))
an=bF+20
bG=Fn37997(m,an)
a=m.M
H=bG+1
I=Fn38022(m,H)
a=m.M
if I==0{goto o
}
if H==0{goto o
}
base.MemoryCopy(m,I,an,H)
o:o=I
goto ab
Z:al=9357935
goto aa
ac:bH= *_i32(a,uint32(i))
Fn9866(m,b+188,8768037,bH)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
ao= *_i32(a,uint32(i))
bJ= *(*int32)(unsafe.Add(a,_consts[30]))
bK=int32(*_u8(a,uint32(bJ)))
if bK==0{goto p
}
ap=ao+20
bL=Fn37990(m,ap,8707961)
a=m.M
if bL==0{goto p
}
bM= *_i32(a,uint32(j))
Fn9865(m,b+184,ap,bM)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
ci= *_f64(a,uint32(l))
bO= *_i32(a,uint32(i))
cc= *_i64(a,uint32(j))
cd= *_i64(a,uint32(n))
*_i64(a,uint32(b+128))=cd
*_i32(a,uint32(b+136))=o
bP= *_i32(a,uint32(b)+184)
*_i32(a,uint32(b+144))=bP
bQ= *_i32(a,uint32(b)+188)
*_i32(a,uint32(b+148))=bQ
*_i64(a,uint32(b+152))=cc
*_i32(a,uint32(b+140))=bO+20
bR= *_i32(a,uint32(d)+84)
*_i32(a,uint32(b)+112)=bR
*_i32(a,uint32(b)+116)=e
*_f64(a,uint32(b)+120)=ci
bS= *_i32(a,uint32(d)+64)
Fn9948(m,l0,bS,b+112)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *_i32(a,uint32(b)+184)
Fn38023(m,bU)
a=m.M
ag:bY= *_i32(a,uint32(b)+188)
Fn38023(m,bY)
a=m.M
goto af
p:cj= *_f64(a,uint32(l))
ce= *_i64(a,uint32(j))
cf= *_i64(a,uint32(n))
*_i64(a,uint32(b+80))=cf
*_i32(a,uint32(b+88))=o
*_i32(a,uint32(b+92))=ao+20
bV= *_i32(a,uint32(b)+188)
*_i32(a,uint32(b+96))=bV
*_i64(a,uint32(b+104))=ce
*_i32(a,uint32(b)+64)=e
*_f64(a,uint32(b)+72)=cj
bW= *_i32(a,uint32(d)+80)
Fn9948(m,l0,bW,b- -64)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto ag
ad:bZ= *_i32(a,uint32(d)+84)
aq=bZ
goto ae
f:b4= *_i32(a,uint32(l0)+8)
at=k+1024
r=Fn38025(m,b4,J+at)
a=m.M
*_i32(a,uint32(l0)+8)=r
b5= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=b5+at
au= *_i32(a,uint32(l0))
if au!=0{L=r
N=au
goto h
}
av=0
*_u8(a,uint32(r))=uint8(av)
L=r
N=av
goto h
G:base.MemoryCopy(m,L+N,as,k)
goto H
}
func Fn12110(m*base.Module,l0 int32)int32{a:=m.M
var e,ag,b,d,ah,I,w,x,y,f,k,ai,aj,l,ak,g int32
var z,n,J,al,am,K,an,L,A,N,ao,ap,O,aq,h,ar int32
var as,at,au,B,av,P,aw,ax,ay,az,aA,aB,aC,o,aD,aE int32
var aF,Q,aG,aH,R,aI,S,aJ,aK,T,C,U,aL,D,aM,V int32
var aN,aO,aP,aQ,aR,p,q,aS,aT,aU,W,aV,aW,X,E,j int32
var F,G,r,aX,aY,Y,aZ,a0,a1,a2,a3,s,t,a4,a5,a6 int32
var Z,a7,a8,aa,a9,ba,ab,bb,bc,bd,be,bf,u,bg,bh,bi int32
var ac,bj,bk,bl,bm,bn,bo,bp,bq,v,br,bs,bt,ad,bu,H int32
var bv,bw,ae,bx,by,i,bz,bA,bB,bC,af,c int32
_,_,_,_,_=ay,aO,a0,bc,bm
e=0
ag=m.G0
b=ag-16
m.G0=b
d= *_i32(a,uint32(l0)+12)
ah=int32(*_u8(a,uint32(d)))
if ah==2{goto k
}
aW=int32(*_u8(a,uint32(d)+7))
if aW&4!=0{c=e
goto a
}
X= *_i32(a,uint32(l0)+28)
if X==0{c=e
goto a
}
E=e
j=e
F=8
l:G=l0+E
r=G+56
aX=int32(*_u8(a,uint32(r)))
if aX!=0{goto g
}
aY= *_i32(a,uint32(d)+24)
if uint32(j)<uint32(aY){goto m
}
a8= *_i32(a,uint32(d)+28)
aa=a8+F
a9=Fn11646(m,b,aa-8)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
if a9== -1{goto n
}
bk=int32(*_u8(a,uint32(b)+8))
if bk==11{goto o
}
h:H=G+48
bv= *_i32(a,uint32(b))
*_i32(a,uint32(H))=bv
bw= *_i32(a,uint32(b)+8)
*_i32(a,uint32(r))=bw
ae=G+52
bx= *_i32(a,uint32(b)+4)
*_i32(a,uint32(ae))=bx
by=int32(*_u8(a,uint32(aa)+3))
if by&2==0{goto g
}
i=Fn11437(m)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
*_i64(a,uint32(i))=111669149697
*_i32(a,uint32(i)+24)=0
bA= *_i32(a,uint32(H))
*_i32(a,uint32(H))=i
bB= *_i32(a,uint32(r))
*_i32(a,uint32(r))=778
*_i32(a,uint32(i)+16)=bB
bC= *_i32(a,uint32(ae))
*_i32(a,uint32(i)+12)=bC
*_i32(a,uint32(i)+8)=bA
g:af=j+1
if X!=af{E=E+16
j=af
F=F+20
goto l
}
i:c=0
a:m.G0=b+16
return c
c:c= -1
goto a
k:I= *_i32(a,uint32(l0)+28)
if I==0{goto i
}
w=e
x=e
y=e
p:f=l0+w
k=f+56
ai=int32(*_u8(a,uint32(k)))
if ai!=0{goto d
}
aj= *_i32(a,uint32(d)+68)
l=aj+x
ak=int32(*_u8(a,uint32(l+24)))
if ak!=64{goto q
}
g= *_i32(a,uint32(l+8))
z= *_i32(a,uint32(g)+8)
if z&255==11{goto r
}
aL= *_i32(a,uint32(g)+4)
D= *_i32(a,uint32(g))
*_i32(a,uint32(f+48))=D
*_i32(a,uint32(k))=z
*_i32(a,uint32(f+52))=aL
if z&65280==0{goto d
}
aM= *_i32(a,uint32(D))
*_i32(a,uint32(D))=aM+1
d:V=y+1
if I!=V{w=w+16
x=x+28
y=V
goto p
}
goto i
q:aN= *_i32(a,uint32(l0)+32)
aO=28089392
aP= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(l0)+32)=aP
*_i32(a,uint32(l0))=l
*(*int32)(unsafe.Add(a,_consts[31]))=l0
aQ= *(*int32)(unsafe.Add(a,_consts[32]))
Fn11514(m,aQ,y+1,9047097,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
p= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[31]))=p
*_i32(a,uint32(l0)+32)=aN
q= -1
aS= *(*int32)(unsafe.Add(a,_consts[33]))
if aS==0{c=q
goto a
}
aT= *_i32(a,uint32(p)+12)
aU=int32(*_u8(a,uint32(aT)))
if aU==1{c=q
goto a
}
W= *_i32(a,uint32(p))
aV=int32(*_u8(a,uint32(W)+24))
if aV==149{c=q
goto a
}
*(*int32)(unsafe.Add(a,_consts[34]))=W
*_i32(a,uint32(p))=28089832
c=q
goto a
r:n= *_i32(a,uint32(d)+36)
J=n&1
if J!=0{goto s
}
K=n
t:if K!=0{goto u
}
Fn12102(m,d)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
L= *_i32(a,uint32(d)+36)
A=L
N=L&1
v:if N!=0{goto w
}
O=A
x:aq= *_i32(a,uint32(g)+12)
h=O+aq
ar=int32(*_u8(a,uint32(h)+8))
if ar!=0{goto y
}
B= *_i32(a,uint32(g))
av= *_i32(a,uint32(g)+4)
P= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+8)=P
*_i32(a,uint32(b)+4)=av
*_i32(a,uint32(b))=B
if P&65280!=0{goto z
}
A: *_i32(a,uint32(l0))=l
ax= *_i32(a,uint32(l0)+32)
ay=28089392
az= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(l0)+32)=az
*(*int32)(unsafe.Add(a,_consts[31]))=l0
aA= *_i32(a,uint32(d)+12)
aB=Fn12019(m,b,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
o= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[31]))=o
*_i32(a,uint32(l0)+32)=ax
aD= *(*int32)(unsafe.Add(a,_consts[33]))
if aD==0{goto e
}
aE= *_i32(a,uint32(o)+12)
aF=int32(*_u8(a,uint32(aE)))
if aF==1{goto e
}
Q= *_i32(a,uint32(o))
aG=int32(*_u8(a,uint32(Q)+24))
if aG==149{goto e
}
*(*int32)(unsafe.Add(a,_consts[34]))=Q
*_i32(a,uint32(o))=28089832
e:if aB== -1{goto B
}
T= *_i32(a,uint32(b))
*_i32(a,uint32(f+48))=T
C= *_i32(a,uint32(b)+8)
*_i32(a,uint32(k))=C
U= *_i32(a,uint32(b)+4)
*_i32(a,uint32(f+52))=U
if C&65280!=0{goto d
}
*_i32(a,uint32(h)+8)=C
*_i32(a,uint32(h)+4)=U
*_i32(a,uint32(h))=T
goto d
s:al= *(*int32)(unsafe.Add(a,_consts[35]))
am= *_i32(a,uint32(al+n))
K=am
goto t
u:A=n
N=J
goto v
b:return 0
w:ao= *(*int32)(unsafe.Add(a,_consts[35]))
ap= *_i32(a,uint32(ao+A))
O=ap
goto x
y:as= *_i32(a,uint32(h)+4)
at= *_i32(a,uint32(h)+8)
au= *_i32(a,uint32(h))
*_i32(a,uint32(f+48))=au
*_i32(a,uint32(k))=at
*_i32(a,uint32(f+52))=as
goto d
z:aw= *_i32(a,uint32(B))
*_i32(a,uint32(B))=aw+1
goto A
B:aH=int32(*_u8(a,uint32(b)+9))
if aH==0{goto j
}
R= *_i32(a,uint32(b))
aI= *_i32(a,uint32(R))
S=aI-1
*_i32(a,uint32(R))=S
if S!=0{goto j
}
aJ= *_i32(a,uint32(b))
Fn13802(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
j:c= -1
goto a
m:Y=0
*_i32(a,uint32(l0))=Y
aZ= *_i32(a,uint32(l0)+32)
a0=28089392
a1= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(l0)+32)=a1
*(*int32)(unsafe.Add(a,_consts[31]))=l0
a2= *(*int32)(unsafe.Add(a,_consts[32]))
Fn11514(m,a2,j+1,9047097,Y)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
s= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[31]))=s
*_i32(a,uint32(l0)+32)=aZ
t= -1
a4= *(*int32)(unsafe.Add(a,_consts[33]))
if a4==0{c=t
goto a
}
a5= *_i32(a,uint32(s)+12)
a6=int32(*_u8(a,uint32(a5)))
if a6==1{c=t
goto a
}
Z= *_i32(a,uint32(s))
a7=int32(*_u8(a,uint32(Z)+24))
if a7==149{c=t
goto a
}
*(*int32)(unsafe.Add(a,_consts[34]))=Z
*_i32(a,uint32(s))=28089832
c=t
goto a
n:ab=0
*_i32(a,uint32(l0))=ab
bb= *_i32(a,uint32(l0)+32)
bc=28089392
bd= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(l0)+32)=bd
*(*int32)(unsafe.Add(a,_consts[31]))=l0
be= *(*int32)(unsafe.Add(a,_consts[32]))
Fn11514(m,be,j+1,8707969,ab)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
u= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[31]))=u
*_i32(a,uint32(l0)+32)=bb
bg= *(*int32)(unsafe.Add(a,_consts[33]))
if bg==0{goto c
}
bh= *_i32(a,uint32(u)+12)
bi=int32(*_u8(a,uint32(bh)))
if bi==1{goto c
}
ac= *_i32(a,uint32(u))
bj=int32(*_u8(a,uint32(ac)+24))
if bj==149{goto c
}
*(*int32)(unsafe.Add(a,_consts[34]))=ac
*_i32(a,uint32(u))=28089832
goto c
o: *_i32(a,uint32(l0))=0
bl= *_i32(a,uint32(l0)+32)
bm=28089392
bn= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(l0)+32)=bn
*(*int32)(unsafe.Add(a,_consts[31]))=l0
bo= *_i32(a,uint32(d)+12)
bp=Fn12019(m,b,bo)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
v= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[31]))=v
*_i32(a,uint32(l0)+32)=bl
br= *(*int32)(unsafe.Add(a,_consts[33]))
if br==0{goto f
}
bs= *_i32(a,uint32(v)+12)
bt=int32(*_u8(a,uint32(bs)))
if bt==1{goto f
}
ad= *_i32(a,uint32(v))
bu=int32(*_u8(a,uint32(ad)+24))
if bu==149{goto f
}
*(*int32)(unsafe.Add(a,_consts[34]))=ad
*_i32(a,uint32(v))=28089832
f:if bp== -1{goto c
}
goto h
goto h
}
func Fn12572(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var a8,a9,l,c,ba,b,H,ag,ah,ai,aj,h,q,ak,i,I int32
var w,bb,J,K,u,al,L,am,an,ao,N,bc,ap,aq,ar,bd int32
var r,be,bf,bg,bh,x,O,d,g,as,bi,P,bj,bk,at,bl int32
var bm,bn,bo,bp,bq,br,bs,Q,bt,au,bu,bv,R,bw,bx,by int32
var bz,av,bA,bB,bC,bD,bE,bF,bG,aw,bH,n,bI,bJ,bK,y int32
var bL,ax,ay,bM,bN,o,bO,az,aA,aB,bP,S,aC,bQ,z,bR int32
var bS,v,aD,bT,bU,T,U,bV,aE,bW,bX,aF,bY,bZ,A,b0 int32
var b1,aG,aH,b2,aI,aJ,b3,b4,b5,aK,e,b6,b7,f,V,b8 int32
var aL,W,aM,B,C,aN,b9,ca,aO,X,aP,Y,D,cb,cc,cd int32
var aQ,ce,aR,cf,aS,aT,E,cg,aU,Z,ch,j,aV,aW,aX,ci int32
var aa,aY,cj,F,ck int32
var cl,aZ,ab,a0,ac,G,cm,cn,co,cp,s,k,a1,a2,a3,a4 int64
var cq,cr,a5,cs,ct,ad,cu,t,cv,cw,cx,ae,cy int64
var p,a6,af,a7 float64
_=cs
a8=m.G0
a9=m.G4
if a8-a9<65536{goto w
}
l=m.G0
c=l+ -64
m.G0=c
ba= *_i32(a,uint32(l3)+12)
b=l4+ba
H=int32(*_u8(a,uint32(l0)+8))
if H!=7{goto x
}
aj=l0
y:h= *_i32(a,uint32(aj))
q=l1
z:ak=int32(*_u8(a,uint32(q)+8))
if ak!=4{goto A
}
cl= *_i64(a,uint32(q))
*_i64(a,uint32(c)+56)=cl
k:t= *_i64(a,uint32(c)+56)
cc=int32(*_u8(a,uint32(h)+8))
if cc&4!=0{goto B
}
aR= *_i32(a,uint32(h)+16)
cf= *_i32(a,uint32(h)+12)
aS= *_i32(a,uint32(aR+(cf|base.I32_wrap_i64(t))<<2))
if aS!= -1{goto C
}
D:Z=0
E:if Z!=0{j=Z
goto h
}
cx= *_i64(a,uint32(c)+56)
ae=cx
l:Fn12073(m,ae)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
j=28089048
h:aV= *_i32(a,uint32(j)+8)
if aV&65280==0{F=j
goto m
}
if aV&255==10{goto F
}
aa=j
G:aY= *_i32(a,uint32(aa))
cj= *_i32(a,uint32(aY))
*_i32(a,uint32(aY))=cj+1
F=aa
m:cy= *_i64(a,uint32(F))
ck= *_i32(a,uint32(F)+8)
*_i32(a,uint32(b)+8)=ck
*_i64(a,uint32(b))=cy
c:m.G0=c- -64
return
w:base.Wasm_trap_unreachable()
for{}
n:j=28089048
goto h
d:a5= *_i64(a,uint32(f)+8)
if a5==0{goto H
}
ad=a5
I:V= *_i32(a,uint32(h)+16)
b8= *_i32(a,uint32(h)+12)
aL= *_i32(a,uint32(V+(b8|base.I32_wrap_i64(ad))<<2))
if aL== -1{goto J
}
W=aL+V
aM= *_i32(a,uint32(W)+24)
if aM==f{Y=W
goto o
}
B=W
C=aM
K:cu= *_i64(a,uint32(B)+16)
if cu!=ad{goto i
}
if C==0{goto i
}
aN= *_i32(a,uint32(C)+16)
b9= *_i32(a,uint32(f)+16)
if aN!=b9{goto i
}
ca=Fn37983(m,C+20,f+20,aN)
a=m.M
if ca==0{Y=B
goto o
}
i:aO= *_i32(a,uint32(B)+12)
if aO== -1{goto L
}
X=aO+V
aP= *_i32(a,uint32(X)+24)
if aP!=f{B=X
C=aP
goto K
}
Y=X
o:D=Y
p:if D!=0{j=D
goto h
}
Fn12075(m,f)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto n
q:if O!=6{goto M
}
d= *_i32(a,uint32(x))
g=l1
N:as=int32(*_u8(a,uint32(g)+8))
if as==4{goto O
}
switch as{case 0:goto P
case 1,2,3,5:goto Q
default:case 6:goto R
case 10:goto S
}
Fn12085(m,g,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(b)+8)=1
goto c
x:if H!=10{x=l0
O=H
goto q
}
ag= *_i32(a,uint32(l0))
ah=ag+8
ai=int32(*_u8(a,uint32(ag)+16))
if ai!=7{x=ah
O=ai
goto q
}
aj=ah
goto y
T:bf=Fn12082(m,h,q,l+-16,l4)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
switch bf-4{case 0:goto U
default:goto n
case 2:goto V
}
W:goto T
X:be= *_i32(a,uint32(q))
q=be+8
goto z
Y:i= *_i32(a,uint32(q))
I=int32(*_i8(a,uint32(i)+20))
if 57<I{f=i
goto d
}
w= *_i32(a,uint32(i)+16)
if I<=47{goto Z
}
aa:J=i+20
K=l+ -8
u=0
al=int32(*_u8(a,uint32(J)))
L=base.B2i32(al==45)
am=J+L
aZ=int64(*_i8(a,uint32(am)))
if base.B2i32(1<uint32(w))&base.B2i32(aZ==48)!=0{r=u
goto e
}
if 19<w-L{r=u
goto e
}
ab=aZ-48
*_i64(a,uint32(K))=ab
if al==45{goto ab
}
an=1
ac:if w!=an{goto ad
}
G=ab
ae:bd=int32(*_u8(a,uint32(J)))
if bd==45{goto af
}
if G<0{r=u
goto e
}
ag:r=1
e:if r!=0{goto k
}
f=i
goto d
A:switch ak-6{case 0:goto Y
default:goto W
case 4:goto X
}
Z:if I!=45{f=i
goto d
}
bb=int32(*_u8(a,uint32(i)+21))
if uint32((bb-58)&255)<246{f=i
goto d
}
goto aa
ab:an=2
goto ac
ad:ao=L^ -1+w
a0=ab
N=am+1
ah:bc=int32(*_u8(a,uint32(N)))
ap=bc-48
if 9<uint32(ap&255){r=u
goto e
}
ac=a0*10+base.I64_extend_i32_u(ap)&255
*_i64(a,uint32(K))=ac
aq=1
ar=ao-aq
if ar!=0{ao=ar
a0=ac
N=N+aq
goto ah
}
G=ac
goto ae
af:if G-1<0{r=u
goto e
}
*_i64(a,uint32(K))=0-G
goto ag
U:cm= *_i64(a,uint32(c)+48)
*_i64(a,uint32(c)+56)=cm
goto k
V:bh= *_i32(a,uint32(c)+48)
f=bh
goto d
a:return
r:Fn12085(m,g,0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_i32(a,uint32(b)+8)=1
goto c
s:b0=int32(*_u8(a,uint32(l1)+8))
if b0==0{goto ai
}
aj:aG=int32(*_u8(a,uint32(A)+8))
if aG==10{goto ak
}
aI=A
aJ=aG
al:switch aJ&255-2{case 0:goto am
case 1:goto an
case 2:goto ao
case 3:goto ap
case 4:goto aq
case 5:goto ar
case 6:goto as
case 7:goto at
case 8,9,13,15:goto au
case 10:goto av
case 11:goto aw
case 12:goto ax
case 14:goto ay
case 16:goto az
case 17:goto aA
default:aK=8793884
}
aB:e=aK
b: *_i32(a,uint32(c))=e
Fn13870(m,2,8615560,c)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
*_i32(a,uint32(b)+8)=1
goto c
aC:Fn12084(m,l4)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
A=28089048
goto s
aD:n= *_i32(a,uint32(x))
bI= *_i32(a,uint32(n))
*_i32(a,uint32(n))=bI+1
bJ=int32(*_u8(a,uint32(l1)+8))
if bJ==0{goto aE
}
y=l1
aF:if l2==1{goto aG
}
ay=y
aH:bM= *_i32(a,uint32(n)+20)
bN= *_i32(a,uint32(bM)+28)
o=m.T0[bN].(func(*base.Module,int32,int32,int32,int32)int32)(m,n,ay,0,b)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if o!=0{goto aI
}
*_i32(a,uint32(b)+8)=1
f:bX= *_i32(a,uint32(n))
aF=bX-1
*_i32(a,uint32(n))=aF
if aF!=0{goto c
}
Fn13596(m,n)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto c
M:switch O{case 0:goto aC
default:A=x
goto s
case 8:goto aD
}
t:a1=int64(*_u32(a,uint32(d)+16))
a2=0
if k<a2{goto aJ
}
a3=k+1
aK:if uint64(a1)<uint64(a3){goto aL
}
if k<0{goto aM
}
a4=k
aN:bG=int32(*_u8(a,uint32(d+base.I32_wrap_i64(a4)+20)))
aw=bG<<2+28094608
aO:bH= *_i32(a,uint32(aw))
*_i32(a,uint32(b)+8)=6
*_i32(a,uint32(b))=bH
goto c
g: *_i64(a,uint32(c)+56)=s
k=s
goto t
O:cp= *_i64(a,uint32(g))
s=cp
goto g
aP:co=Fn13641(m,g,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
s=co
goto g
S:bC= *_i32(a,uint32(g))
g=bC+8
goto N
j:if R&64==0{goto aQ
}
aR:Fn13870(m,2,9049660,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by=int32(*_u8(a,uint32(d)+4))
if by&64!=0{goto u
}
bz= *_i32(a,uint32(d))
av=bz-1
*_i32(a,uint32(d))=av
if av!=0{goto u
}
Fn11415(m,d)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(b)+8)=1
goto c
Q:bv= *_i32(a,uint32(d)+4)
R=bv
goto j
P:bq=int32(*_u8(a,uint32(d)+4))
if bq&64==0{goto aS
}
aT:Fn12086(m,l4)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Q= *_i32(a,uint32(d)+4)
if Q&64!=0{R=Q
goto j
}
bt= *_i32(a,uint32(d))
au=bt-1
*_i32(a,uint32(d))=au
if au!=0{R=Q
goto j
}
Fn11415(m,d)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(b)+8)=1
goto c
R:bi=0
*_u8(a,uint32(c)+48)=uint8(bi)
P= *_i32(a,uint32(g))
bj=int32(*_i8(a,uint32(P)+20))
if 57<bj{goto r
}
bk= *_i32(a,uint32(P)+16)
at=0
bl=Fn13637(m,P+20,bk,l+-8,at,1,at,l+-16)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl!=4{goto r
}
bn=int32(*_u8(a,uint32(c)+48))
if bn==1{goto aU
}
aV:cn= *_i64(a,uint32(c)+56)
k=cn
goto t
aU:bo= *_i32(a,uint32(g))
*_i32(a,uint32(c)+32)=bo
Fn13870(m,2,9595835,l+-32)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto aV
aS:br= *_i32(a,uint32(d))
*_i32(a,uint32(d))=br+1
goto aT
aQ:bw= *_i32(a,uint32(d))
*_i32(a,uint32(d))=bw+1
goto aR
u:bB=int32(*_u8(a,uint32(g)+8))
if bB!=5{goto aP
}
p= *_f64(a,uint32(g))
if 18437736874454810623<uint64(base.I64_reinterpret_f64(p)<<1){s=0
goto g
}
if base.F64_lt(p,float64(-9.223372036854776e+18))|base.F64_ge(p,float64(9.223372036854776e+18))==0{s=base.I64_trunc_sat_f64_s(p)
goto g
}
a6=float64(1.8446744073709552e+19)
af=base.F64_copysign(base.F64_sub(p,base.F64_mul(base.F64_trunc(base.F64_mul(p,float64(5.421010862427522e-20))),a6)),p)
if base.F64_lt(af,float64(0))!=0{goto aW
}
a7=af
aX:s=base.I64_trunc_sat_f64_u(a7)
goto g
aW:a7=base.F64_add(af,a6)
goto aX
aJ:a3=a2-k
goto aK
aL: *_i64(a,uint32(c)+16)=k
Fn13870(m,2,9011606,l+-48)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
aw=28094516
goto aO
aM:a4=k+a1
goto aN
aE:Fn12086(m,l4)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
y=28089048
goto aF
aG:bL= *_i32(a,uint32(y)+12)
if bL==1{goto aY
}
ax=0
aZ:ay=y+ax
goto aH
aY:ax=16
goto aZ
aI:if o!=b{goto a0
}
bS=int32(*_u8(a,uint32(o)+8))
if bS!=10{goto f
}
v= *_i32(a,uint32(b))
aD= *_i32(a,uint32(v))
if aD==1{goto a1
}
*_i32(a,uint32(v))=aD-1
T= *_i32(a,uint32(b))
U= *_i32(a,uint32(T)+8)
bV= *_i32(a,uint32(T)+12)
aE= *_i32(a,uint32(T)+16)
*_i32(a,uint32(b)+8)=aE
*_i32(a,uint32(b)+4)=bV
*_i32(a,uint32(b))=U
if aE&65280==0{goto f
}
bW= *_i32(a,uint32(U))
*_i32(a,uint32(U))=bW+1
goto f
a0:az= *_i32(a,uint32(o)+8)
if az&65280==0{z=o
goto v
}
if az&255==10{goto a2
}
S=o
a3:aC= *_i32(a,uint32(S))
bQ= *_i32(a,uint32(aC))
*_i32(a,uint32(aC))=bQ+1
z=S
v:cq= *_i64(a,uint32(z))
bR= *_i32(a,uint32(z)+8)
*_i32(a,uint32(b)+8)=bR
*_i64(a,uint32(b))=cq
goto f
a2:aA= *_i32(a,uint32(o))
aB=aA+8
bP=int32(*_u8(a,uint32(aA)+17))
if bP==0{z=aB
goto v
}
S=aB
goto a3
a1:cr= *_i64(a,uint32(v)+8)
bT= *_i32(a,uint32(v)+16)
*_i32(a,uint32(b)+8)=bT
*_i64(a,uint32(b))=cr
Fn11458(m,v)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto f
ai:Fn12086(m,l4)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto aj
az:aK=8787396
goto aB
an:e=8879606
goto b
am:e=8905609
goto b
au:base.Wasm_trap_unreachable()
for{}
aA:e=8524527
goto b
ay:e=9023364
goto b
ax:e=9017202
goto b
ar:e=8423666
goto b
aw:e=8952703
goto b
av:e=8952984
goto b
at:e=8987399
goto b
aq:e=8850815
goto b
ap:e=8524692
goto b
ao:e=8482294
goto b
as:b3= *_i32(a,uint32(aI))
b4= *_i32(a,uint32(b3)+16)
b5= *_i32(a,uint32(b4)+4)
e=b5+20
goto b
ak:aH= *_i32(a,uint32(A))
b2=int32(*_u8(a,uint32(aH)+16))
aI=aH+8
aJ=b2
goto al
H:cs=Fn13772(m,f)
a=m.M
ct= *_i64(a,uint32(f)+8)
ad=ct
goto I
J:D=0
goto p
L:D=0
goto p
B:cv=int64(*_u32(a,uint32(h)+20))
if uint64(cv)<=uint64(t){ae=t
goto l
}
cd= *_i32(a,uint32(h)+16)
aQ=cd+base.I32_wrap_i64(t)<<4
ce=int32(*_u8(a,uint32(aQ)+8))
if ce==0{ae=t
goto l
}
j=aQ
goto h
C:aT=aS
a4:E=aT+aR
cw= *_i64(a,uint32(E)+16)
if cw!=t{goto a5
}
cg= *_i32(a,uint32(E)+24)
if cg==0{Z=E
goto E
}
a5:aU= *_i32(a,uint32(E)+12)
if aU!= -1{aT=aU
goto a4
}
goto D
F:aW= *_i32(a,uint32(j))
aX=aW+8
ci=int32(*_u8(a,uint32(aW)+17))
if ci==0{F=aX
goto m
}
aa=aX
goto G
}
func Fn17543(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,ay,g,h,r,az,n,aA,aB,aC,N,aD,O,aE,aF,aG int32
var aH,aI,P,aJ,aK,A,aL,aM,aN,Q,aO,aP,aQ,aR,aS,ac int32
var aT,ad,R,aU,aV,aW,ae,aX,b,aY,aZ,a0,S,a1,B,i int32
var a2,a3,a4,a5,a6,a7,a8,a9,ba,af,bb,T,bc,bd,ag,be int32
var bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,U,bp,ah,V,ai,bq int32
var t,aj,br,W,y,e,bs,C,o,bt,D,X,ak,bu,u,al int32
var bv,v,am,bw,Y,bx,by,bz,bA,bB,an,ao,bC,ap,bD,bE int32
var bF,bG,bH,bI,s,aq,bJ,bK,bL,z,bM,ar,as,f,bN,w int32
var Z,at,bO,p,E,bP,c,bQ,au,bR,bS,bT,bU,bV,bW,aa int32
var bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,F,q,b7,x,b8,b9 int32
var ab,ca,cb,cc,cd,ce,av,aw,j,k,l,ax,G,H,I,J int32
var K,cf,cg,ch,ci,L int32
_,_=aQ,a4
d=0
ay=m.G0
g=ay-80
m.G0=g
if l0!=0{goto m
}
h=d
n:r=Fn17511(m,l0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
n= *_i32(a,uint32(l1)+4)
aA= *_i32(a,uint32(n)+16)
if aA==0{goto o
}
O= *_i32(a,uint32(n)+8)
if O!=0{goto p
}
q:Fn17928(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17929(m,9128414,333,8474164)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
P=0
Fn17930(m,46,179,P,P)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
L=P
f:m.G0=g+80
return L
m:h=l0+8
goto n
a:return 0
o:Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9128414,327,8474164)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
N=0
Fn17930(m,46,178,N,N)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
L=N
goto f
r:aK= *_i32(a,uint32(O)+4)
A=Fn17040(m,24126696,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if A==0{goto s
}
aP= *_i32(a,uint32(A))
aQ=Fn19064(m,g+16,50,aP,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if h==0{goto t
}
aS= *_i32(a,uint32(h))
ac=aS
u:if h==0{goto v
}
aT= *_i32(a,uint32(h)+4)
ad=aT
w:R=Fn18049(m,ac,g+16,ad)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if R==0{goto x
}
b=Fn18029(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if b==0{goto y
}
B=0
i=1
a2=Fn18031(m,b,R,B,B,l2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==0{j=B
k=b
l=i
goto b
}
a4=Fn18044(m,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(A)+4)
a7=Fn18068(m,b,a6)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7<=0{goto z
}
T= *_i32(a,uint32(n)+4)
if T==0{goto A
}
bf= *_i32(a,uint32(T))
bg= *_i32(a,uint32(n)+16)
bh= *_i32(a,uint32(n)+20)
bi= *_i32(a,uint32(T)+4)
bj= *_i32(a,uint32(h))
bk= *_i32(a,uint32(h)+4)
bl=Fn18093(m,bf,bg,bh,bi,b,l2,bj,bk)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{goto B
}
if l2!=0{goto C
}
bK= *_i32(a,uint32(n)+12)
bL= *_i32(a,uint32(bK))
z=Fn18826(m,bL,9128414,403)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if z==0{goto g
}
ar= *_i32(a,uint32(n)+12)
as= *_i32(a,uint32(ar)+8)
f= *_i32(a,uint32(ar))
bN=m.G0
w=bN-16
m.G0=w
Z=0
if b==Z{p=Z
goto i
}
at= *_i32(a,uint32(b))
if at==0{p=Z
goto i
}
bO= *_i32(a,uint32(at)+4)
p=bO
i:if p<4{x=d
goto e
}
if f<0{x=d
goto e
}
E=p<<1
if uint32(f)<uint32(E){x=d
goto e
}
bP=base.I32_rem_u_s(f,p)
if bP!=0{x=d
goto e
}
c=Fn18826(m,f,9128414,219)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if c==0{x=d
goto e
}
au=c+f
bR=Fn18037(m,b,au-E,w+12,f+as-E,E)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR==0{q=d
goto c
}
bT=Fn18037(m,b,c,w+12,au-p,p)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT==0{q=d
goto c
}
bV=Fn18037(m,b,c,w+12,as,f-p)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV==0{q=d
goto c
}
aa=0
bX=Fn18042(m,b,aa,aa,aa)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX==0{q=d
goto c
}
bZ=Fn18037(m,b,c,w+12,c,f)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ==0{q=d
goto c
}
b1=int32(*_u8(a,uint32(c)+5))
b2=int32(*_u8(a,uint32(c)+2))
b3=int32(*_u8(a,uint32(c)+4))
b4=int32(*_u8(a,uint32(c)+1))
b5=int32(*_u8(a,uint32(c)+6))
b6=int32(*_u8(a,uint32(c)+3))
if(b1^b2)&(b3^b4)&(b5^b6)!=255{q=d
goto c
}
F=int32(*_u8(a,uint32(c)))
if uint32(f)<uint32(F+4){q=d
goto c
}
*_i32(a,uint32(g+12))=F
if F!=0{goto D
}
E:q=1
c:Fn18831(m,c,f,9128414,252)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
x=q
e:m.G0=w+16
if x==0{goto F
}
cb= *_i32(a,uint32(r)+16)
cc= *_i32(a,uint32(r)+20)
Fn18831(m,cb,cc,9128414,414)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*_i32(a,uint32(r)+16)=z
ce= *_i32(a,uint32(g)+12)
*_i32(a,uint32(r)+20)=ce
av=z
aw=f
G:G=1
H=av
I=b
J=aw
K=0
h:Fn18028(m,R)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
Fn18030(m,I)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if K!=0{goto H
}
j:Fn17140(m,A)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
L=G
goto f
p:aE= *_i32(a,uint32(O))
aF=Fn19065(m,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==893{goto r
}
goto q
s:Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9128414,341,8474164)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Q=0
Fn17930(m,46,176,Q,Q)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
L=Q
goto f
b:ax=0
G=j
H=ax
I=k
J=ax
K=l
goto h
t:ac=0
goto u
v:ad=0
goto w
x:Fn17928(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17929(m,9128414,350,8474164)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
ae=0
Fn17930(m,46,148,ae,ae)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
j=0
k=d
l=1
goto b
y:Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn17929(m,9128414,356,8474164)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
S=0
Fn17930(m,46,524294,S,S)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
j=0
k=S
l=1
goto b
z:Fn17928(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn17929(m,9128414,364,8474164)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
af=0
Fn17930(m,46,102,af,af)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
j=B
k=b
l=i
goto b
A:Fn17928(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn17929(m,9128414,373,8474164)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
ag=0
Fn17930(m,46,176,8777222,ag)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
j=ag
k=b
l=i
goto b
B:Fn17928(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn17929(m,9128414,381,8474164)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
U=0
Fn17930(m,46,524294,U,U)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
j=U
k=b
l=i
goto b
g:j=0
k=b
l=i
goto b
C:ah= *_i32(a,uint32(r)+20)
V=0
if b==V{t=V
goto k
}
ai= *_i32(a,uint32(b))
if ai==0{t=V
goto k
}
bq= *_i32(a,uint32(ai)+4)
t=bq
k:if t==0{goto g
}
aj=t+ah+3
br=base.I32_rem_u_s(aj,t)
W=0
if 255<uint32(ah){j=W
k=b
l=i
goto b
}
y=aj-br
if uint32(y)<uint32(t<<1){j=W
k=b
l=i
goto b
}
*_i32(a,uint32(g)+12)=y
e=Fn18826(m,y,9128414,392)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if e==0{goto g
}
C= *_i32(a,uint32(r)+16)
o= *_i32(a,uint32(r)+20)
bt=m.G0
D=bt-16
m.G0=D
X=0
if b==X{u=X
goto l
}
ak= *_i32(a,uint32(b))
if ak==0{u=X
goto l
}
bu= *_i32(a,uint32(ak)+4)
u=bu
l:if u==0{goto I
}
al=u+o+3
bv=base.I32_rem_u_s(al,u)
if 255<uint32(o){goto J
}
v=al-bv
if uint32(v)<uint32(u<<1){goto K
}
if e!=0{goto L
}
M: *_i32(a,uint32(g+12))=v
s=1
d:m.G0=D+16
if s==0{G=W
H=e
I=b
J=y
K=i
goto h
}
aq= *_i32(a,uint32(n)+12)
*_i32(a,uint32(aq)+8)=e
bJ= *_i32(a,uint32(g)+12)
*_i32(a,uint32(aq))=bJ
av=e
aw=y
goto G
I:s=0
goto d
J:s=0
goto d
K:s=0
goto d
L:am=4
*_u8(a,uint32(e))=uint8(o)
bw=int32(*_u8(a,uint32(C)))
Y= -1
bx=bw^Y
*_u8(a,uint32(e)+1)=uint8(bx)
by=int32(*_u8(a,uint32(C)+1))
bz=by^Y
*_u8(a,uint32(e)+2)=uint8(bz)
bA=int32(*_u8(a,uint32(C)+2))
bB=bA^Y
*_u8(a,uint32(e)+3)=uint8(bB)
an=e+am
if o!=0{goto N
}
O:if uint32(o+am)<uint32(v){goto P
}
Q:bF=Fn18036(m,b,e,D+12,e,v)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF==0{goto R
}
bH=Fn18036(m,b,e,D+12,e,v)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH==0{s=0
goto d
}
goto M
N:base.MemoryCopy(m,an,C,o)
goto O
P:ao=0
if h==ao{goto S
}
bC= *_i32(a,uint32(h))
ap=bC
T:bD=Fn19282(m,ap,o+an,v-o-4,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD<=0{s=ao
goto d
}
goto Q
S:ap=0
goto T
R:s=0
goto d
D:base.MemoryCopy(m,z,c+4,F)
goto E
F:Fn17928(m)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
Fn17929(m,9128414,410,8474164)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ab=0
Fn17930(m,46,180,ab,ab)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
G=ab
H=z
I=b
J=f
K=i
goto h
H:Fn18831(m,H,J,9128414,426)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto j
goto j
}
func Fn17922(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var s,b,d,t,u,v,h,w,x,y,i,z,j,A,B,k int32
var l,e,c,f,n,o,C,p,q,r,D,E,F,g,G,H int32
var I,J,K int32
_,_,_,_=A,E,G,J
s=m.G0
b=s-384
m.G0=b
if l3==0{goto c
}
if l0<0{goto e
}
d=int32(uint32(l0)>>23)
f:t=Fn19032(m,28160892,11285)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto b
}
v= *(*int32)(unsafe.Add(a,_consts[36]))
if v==0{goto b
}
if l0<0{goto g
}
h=l0& -8388608
h: *_i32(a,uint32(b)+64)=h
w= *(*int32)(unsafe.Add(a,_consts[37]))
x= *_i32(a,uint32(w))
if base.B2i32(x==1)==0{goto b
}
y= *(*int32)(unsafe.Add(a,_consts[38]))
i=Fn18716(m,y,b- -64)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if i==0{goto b
}
j= *_i32(a,uint32(i)+4)
if j!=0{k=j
goto i
}
b: *_i32(a,uint32(b)+48)=d
A=Fn17239(m,b+320,64,9514197,b+48)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
k=b+320
i:if l0<0{goto j
}
l=8388607
k:e=l&l0
if l0<0{goto l
}
r=Fn17923(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if r!=0{g=r
goto d
}
m: *_i32(a,uint32(b)+32)=e&2139357183
E=Fn17239(m,b- -64,256,9514185,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g=b- -64
d: *_i32(a,uint32(b)+28)=g
*_i32(a,uint32(b)+24)=l1
*_i32(a,uint32(b)+20)=k
*_i32(a,uint32(b)+16)=l0
G=Fn17239(m,l2,l3,8608490,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn37997(m,l2)
a=m.M
if I!=l3-1{goto c
}
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=l0
J=Fn17239(m,l2,l3,8426688,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c:m.G0=b+384
return
e:d=2
goto f
a:return
g:h=16777216
goto h
j:l=2147483647
goto k
l:c=b- -64
f=Fn37789(m,e)
a=m.M
n=Fn37997(m,f)
a=m.M
if 256<=uint32(n){goto n
}
p=n+1
if p!=0{goto o
}
p:q=0
q:if q!=0{goto m
}
g=c
goto d
n:o=255
base.MemoryCopy(m,c,f,o)
C=0
*_u8(a,uint32(c+o))=uint8(C)
q=68
goto q
o:base.MemoryCopy(m,c,f,p)
goto p
}
func Fn18448(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var h,ay,az,aA,b,G,aB,aC,H,I,aD,aE,c,aF,aG,aH int32
var J,aI,K,L,N,aJ,e,i,aK,v,aL,aM,aN,aO,aP,O int32
var aQ,aR,P,aS,Q,aT,aU,aV,aW,R,aX,p,aY,q,aZ,a0 int32
var w,a1,a2,a3,a4,r,a5,a6,x,a7,a8,a9,ba,bb,y,bc int32
var bd,be,bf,S,bg,bh,T,bi,U,z,A,bj,bk,bl,V,bm int32
var W,bn,X,bo,bp,bq,br,B,bs,bt,bu,bv,Y,bw,bx,Z int32
var by,C,j,aa,ab,bz,bA,bB,bC,bD,ac,bE,bF,bG,ad,bH int32
var ae,bI,af,ag,bJ,bK,bL,ah,bM,bN,bO,bP,bQ,bR,bS,ai int32
var aj,bT,l,ak,bU,al,D,bV,E,am,bW,bX,bY,bZ,b0,an int32
var b1,f,d,k,s,b2,b3,n,b4,b5,b6,b7,b8,F,b9,ca int32
var t,cb,g,ao,u,ap,cc,cd,ce,cf,aq,cg,ch,ci,cj,ar int32
var ck,as,cl,at,cm,cn,au,co,cp,cq,cr,av,cs,ct,cu,cv int32
var aw,cw,cx,ax,cy,cz,o int32
_,_,_,_,_,_,_=aF,aM,aT,bA,bF,bN,bX
h=0
ay=m.G0
az=m.G4
if ay-az<65536{goto k
}
aA=m.G0
b=aA-160
m.G0=b
G=0
*_i32(a,uint32(b)+156)=G
base.MemoryFill(m,b- -64,G,int32(80))
aB=Fn17986(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==0{o=h
goto d
}
H= *_i32(a,uint32(l0)+12)
if H==0{goto l
}
m:aE= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=aE& -2049
c= *_i32(a,uint32(l0)+12)
aF=Fn17932(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(c)+16)
if aH==0{goto g
}
if l6!=0{e=h
i=0
goto e
}
J=0
if H==J{e=h
i=J
goto e
}
aI= *_i32(a,uint32(c))
if l7!=0{goto n
}
K=128
o:if aI!=K{e=h
i=0
goto e
}
L= *_i32(a,uint32(c)+20)
if L==0{goto p
}
aJ= *_i32(a,uint32(c)+24)
e=L
i=base.B2i32(aJ!=0)
e:if l5==0{goto q
}
v=l5
r:aL= *_i32(a,uint32(c)+64)
if aL==0{goto s
}
if i==0{goto t
}
p=0
if l2|l3!=0{f=l3
d=e
k=p
goto f
}
aY= *_i32(a,uint32(l0))
q=Fn18080(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if q==0{f=q
d=e
k=p
goto f
}
a0=Fn37990(m,q,9286501)
a=m.M
if a0!=0{f=q
d=e
k=p
goto f
}
f=0
d=e
k=p
f:if l1!=0{goto u
}
v:if l2!=0{goto w
}
n=0
if i|base.B2i32(f!=n)==n{goto x
}
if f==0{g=n
goto b
}
F=f
y:Fn17980(m,l0,1)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *_i32(a,uint32(c)+4)
t=Fn18003(m,ca,F,v)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
*_i32(a,uint32(l0)+20)=t
if t!=0{goto z
}
A:g=F
b:ao= *_i32(a,uint32(d)+8)
if ao!=0{goto B
}
u=9844351
C:if l7!=0{goto D
}
aq= *_i32(a,uint32(d)+72)
if aq!=0{ar=aq
goto h
}
Fn17928(m)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
Fn17929(m,9124258,251,8499002)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+20)=u
*_i32(a,uint32(b)+16)=ci
Fn17930(m,6,237,8608184,b+16)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
c:Fn18624(m,c)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
ax=0
*_i32(a,uint32(c))=ax
cy= *_i32(a,uint32(b)+156)
Fn18433(m,cy)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
o=ax
d:m.G0=b+160
return o
k:base.Wasm_trap_unreachable()
for{}
a:return 0
l:I=Fn18623(m,l4,l6,l5)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(l0)+12)=I
if I==0{o=h
goto d
}
goto m
E:bX=Fn17935(m)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
Fn17928(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn17929(m,9124258,104,8499002)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
an=0
Fn17930(m,6,134,an,an)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto c
g:bN=Fn17933(m)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(b)+156)
Fn18433(m,bP)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17928(m)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn17929(m,9124258,286,8499002)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
ai= *_i32(a,uint32(c)+64)
aj=0
bT=m.G0
l=bT-16
m.G0=l
*_i32(a,uint32(l)+12)=aj
ak= *_i32(a,uint32(ai)+48)
if ak!=0{goto F
}
al= *_i32(a,uint32(ai)+8)
if al==0{E=aj
goto i
}
D=0
Fn18385(m,D,D,D,l+12,al)
a=m.M
bV= *_i32(a,uint32(l)+12)
E=bV
i:m.G0=l+16
*_i32(a,uint32(b))=E
if l7!=0{goto G
}
am=8499167
H:Fn17930(m,6,150,am,b)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
o=h
goto d
n:K=256
goto o
p:N=0
e=N
i=N
goto e
q:aK= *_i32(a,uint32(c)+8)
v=aK
goto r
s:aM=Fn17935(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn17928(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn17929(m,9124258,79,8499002)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
O=0
Fn17930(m,6,154,O,O)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto c
j:w=Fn18429(m,P,12)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if w==0{goto E
}
Fn18644(m,e)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(b)+156)
Fn18433(m,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
r=0
*_i32(a,uint32(b)+156)=r
a5= *_i32(a,uint32(c)+4)
a6= *_i32(a,uint32(c)+8)
x=Fn18645(m,a5,w,a6)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if x!=0{goto I
}
z=r
A=r
J:if A!=0{goto K
}
Fn18644(m,z)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(b)+156)
Fn18433(m,bk)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
V=0
*_i32(a,uint32(b)+156)=V
bm= *_i32(a,uint32(c)+16)
W= *_i32(a,uint32(bm)+20)
bn= *_i32(a,uint32(c)+8)
X=Fn18053(m,W,12,w,bn,11591,11592,11593)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if X==0{goto g
}
bp= *_i32(a,uint32(c)+16)
bq= *_i32(a,uint32(bp)+12)
br= *_i32(a,uint32(c)+8)
B=Fn18430(m,W,bq,br)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(b)+156)=B
if B!=0{goto L
}
Z=V
M:Fn18433(m,B)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
C=Z
N:j=X
aa=C
ab=base.B2i32(C==0)
O:if ab!=0{goto P
}
bF=Fn17933(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(c)+20)=j
if l7!=0{goto Q
}
ad=128
R: *_i32(a,uint32(c))=ad
bH= *_i32(a,uint32(j)+20)
ae= *_i32(a,uint32(j)+12)
if ae==0{goto S
}
bI= *_i32(a,uint32(ae)+108)
af=bI
T:ag=m.T0[bH].(func(*base.Module,int32,int32)int32)(m,af,v)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(c)+24)=ag
if ag!=0{f=l3
d=j
k=aa
goto f
}
Fn17928(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn17929(m,9124258,193,8499002)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
ah=0
Fn17930(m,6,134,ah,ah)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto c
t:Fn18624(m,c)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
P= *_i32(a,uint32(c)+16)
aS= *_i32(a,uint32(c)+64)
Q= *_i32(a,uint32(aS)+48)
if Q==0{goto j
}
if P==Q{goto j
}
aT=Fn17935(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn17928(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17929(m,9124258,97,8499002)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
R=0
Fn17930(m,6,786691,R,R)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto c
I:a8= *_i32(a,uint32(x)+12)
a9= *_i32(a,uint32(c)+16)
ba= *_i32(a,uint32(a9)+12)
bb= *_i32(a,uint32(c)+8)
y=Fn18430(m,a8,ba,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(b)+156)=y
if y!=0{goto U
}
T=r
V:Fn18433(m,y)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
U=T
W:z=x
A=U
goto J
U:bd= *_i32(a,uint32(c)+64)
be= *_i32(a,uint32(c)+4)
bf= *_i32(a,uint32(c)+8)
S=Fn18564(m,bd,be,b+156,bf)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(b)+156)
if bh!=0{U=S
goto W
}
T=S
goto V
K:j=z
aa=A
ab=0
goto O
L:bt= *_i32(a,uint32(c)+64)
bu= *_i32(a,uint32(c)+4)
bv= *_i32(a,uint32(c)+8)
Y=Fn18564(m,bt,bu,b+156,bv)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(b)+156)
if bx!=0{C=Y
goto N
}
Z=Y
goto M
P:Fn18644(m,j)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA=Fn17935(m)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
Fn17928(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn17929(m,9124258,179,8499002)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
ac=0
Fn17930(m,6,134,ac,ac)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto c
Q:ad=256
goto R
S:af=0
goto T
F:bU= *_i32(a,uint32(ak)+12)
E=bU
goto i
G:am=8498762
goto H
u: *_i32(a,uint32(l1))=c
goto v
w: *_i32(a,uint32(l0))=l2
if f!=0{g=f
goto b
}
s=Fn18080(m,l2)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if s==0{g=s
goto b
}
b3=Fn37990(m,s,9286501)
a=m.M
if b3!=0{g=s
goto b
}
g=0
goto b
x:b4= *_i32(a,uint32(b)+156)
b5=Fn18428(m,b4,k,b- -64,80)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5<=0{g=n
goto b
}
b7= *_i32(a,uint32(b)+64)
b8=int32(*_u16(a,uint32(b)+68))
if b7^1162104405|(b8^70)!=0{F=b- -64
goto y
}
g=n
goto b
z: *_i32(a,uint32(l0)+4)=t
*_i32(a,uint32(l0))=t
goto A
B:u=ao
goto C
h:ck= *_i32(a,uint32(c)+24)
as=m.T0[ar].(func(*base.Module,int32,int32,int32,int32)int32)(m,ck,g,k,l8)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
at=0
if base.B2i32(g==0)&base.B2i32(as<=at)==at{goto X
}
if l2==0{goto Y
}
Z:Fn17928(m)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
Fn17929(m,9124258,272,8499002)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+36)=u
*_i32(a,uint32(b)+32)=cv
if l7!=0{goto aa
}
aw=8608184
ab:Fn17930(m,6,234,aw,b+32)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto c
D:ap= *_i32(a,uint32(d)+88)
if ap!=0{ar=ap
goto h
}
Fn17928(m)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
Fn17929(m,9124258,243,8499002)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+52)=u
*_i32(a,uint32(b)+48)=ce
Fn17930(m,6,237,8608069,b+48)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto c
X:if as<=0{goto ac
}
cm=Fn18641(m,c)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
au=base.B2i32(0<cm)
ad:co= *_i32(a,uint32(b)+156)
Fn18433(m,co)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
o=au
goto d
ac:au=0
goto ad
Y:Fn17928(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
Fn17929(m,9124258,271,8499002)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
av=0
Fn17930(m,6,158,av,av)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto Z
aa:aw=8608069
goto ab
}
func Fn19120(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var g,a8,a9,ba,b,H,I,bb,bc,ah,bd,ai,be,bf,aj,bg int32
var bh,ak,bi,al,bj,bk,am,bl,bm,bn,bo,bp,f,bq,br,an int32
var bs,e,bt,v,ao,bu,bv,bw,bx,w,by,bz,bA,bB,J,bC int32
var bD,ap,bE,K,aq,bF,ar,bG,bH,bI,bJ,bK,bL,bM,x,as int32
var at,bN,bO,bP,au,bQ,L,bR,p,av,aw,ax,N,bS,ay,az int32
var O,P,Q,aA,bT,R,bU,aB,aC,aD,aE,aF,aG,bV,o,bW int32
var S,bX,bY,bZ,b0,b1,b2,b3,b4,b5,aH,aI,T,aJ,U,aK int32
var b6,i,aL,c,b7,y,b8,b9,ca,cb,cc,cd,V,ce,cf,cg int32
var ch,d,ci,z,W,aM,aN,A,aO,h,s,cj,q,B,t,ck int32
var aP,X,aQ,aR,Y,Z,aa,aS,C,u,aT,aU,aV,aW,aX,ab int32
var aY,aZ,cl,cm,a0,a1,a2,a3,D,cn,E,a4,F,co,cp,ac int32
var a5,ad,a6,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz,r,ae,af int32
var cA,cB,a7,cC,ag,G,cD,cE,j,k,l,n,cF,cG,cH,cI int32
var cJ int32
_=bO
g=0
a8=m.G0
a9=m.G4
if a8-a9<65536{goto q
}
ba=m.G0
b=ba-1120
m.G0=b
H=0
*_i32(a,uint32(b)+1116)=H
*_i32(a,uint32(b)+1112)=H
if l6==H{al=g
goto i
}
I=Fn18079(m,l6)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if I==0{goto e
}
if l6==0{goto r
}
bc= *_i32(a,uint32(l6)+12)
ah=bc
s:if ah==0{goto e
}
if l6==0{goto t
}
bd= *_i32(a,uint32(l6)+12)
ai=bd
u:if 16<ai{goto e
}
be=Fn37997(m,I)
a=m.M
if l6==0{goto v
}
bf= *_i32(a,uint32(l6)+12)
aj=bf
w:if 4294966270<uint32(be+aj<<1-989){al=I
goto i
}
e:Fn17928(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn17929(m,9133923,342,8802175)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
ak=0
Fn17930(m,9,113,ak,ak)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
v=g
f:ao=0
j=ao
k=ao
l=g
n=v
b:Fn18832(m,b+16,64)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
Fn18832(m,b,16)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
Fn18030(m,l)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
Fn18832(m,b+80,1024)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
Fn18831(m,k,n,9133923,420)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
m.G0=b+1120
return j
q:base.Wasm_trap_unreachable()
for{}
x: *_i32(a,uint32(b)+1108)=e
if l0!=0{goto y
}
bw=m.T0[l1].(func(*base.Module,int32,int32,int32)int32)(m,l5,b+1108,l2)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
w=bw
z: *_i32(a,uint32(b)+1116)=w
if l6!=0{goto A
}
aI=0
*_u8(a,uint32(b)+80)=uint8(aI)
T=w
aJ=aI
B:U=b+80
aK=0
b6=m.G0
i=b6-16
m.G0=i
aL=524294
c=Fn18018(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if c==0{goto C
}
*_i64(a,uint32(c)+84)=0
*_i32(a,uint32(c))=0
y=Fn37997(m,l3)
a=m.M
b8=Fn17210(m,l4,9608217,11)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8!=11{goto d
}
ca=Fn17210(m,l4,l3,y)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ca!=y{goto d
}
cc=Fn17210(m,l4,9823019,6)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if cc!=6{goto d
}
if U==0{goto j
}
V=Fn37997(m,U)
a=m.M
if V<=0{goto j
}
ce=Fn17210(m,l4,U,V)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce!=V{goto d
}
cg=Fn17210(m,l4,9843598,1)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if cg!=1{goto d
}
j:d=Fn18720(m,1024,8,9133923,661)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if d==0{goto D
}
if 0<T{goto E
}
a3=aK
F:D=0
cn=m.G0
E=cn-16
m.G0=E
*_i32(a,uint32(E)+12)=D
a4= *_i32(a,uint32(c))
if a4==D{ad=D
goto k
}
F=Fn18017(m,c,d,c+4,a4,E+12)
a=m.M
if F==0{ad=D
goto k
}
co=int32(*_u8(a,uint32(c)+88))
if co&1!=0{goto G
}
cp=10
*_u8(a,uint32(d+F))=uint8(cp)
ac=F+1
H:a5=0
*_u8(a,uint32(ac+d))=uint8(a5)
*_i32(a,uint32(c))=a5
ad=ac
k: *_i32(a,uint32(i+12))=ad
m.G0=E+16
a6= *_i32(a,uint32(i)+12)
if 0<a6{goto I
}
l:ct=Fn17210(m,l4,9609253,9)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if ct!=9{r=d
goto c
}
cv=Fn17210(m,l4,l3,y)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if cv!=y{r=d
goto c
}
cx=Fn17210(m,l4,9823019,6)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx!=6{r=d
goto c
}
cz= *_i32(a,uint32(i)+12)
ag=d
G=cz+a3
m:Fn18019(m,c)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
Fn18831(m,ag,8192,9133923,695)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
m.G0=i+16
*_i32(a,uint32(b)+1116)=G
j=base.B2i32(0<G)
k=e
l=aJ
n=f
goto b
i:if l0|l1==0{goto J
}
if l0!=0{goto K
}
bo=m.T0[l1].(func(*base.Module,int32,int32,int32)int32)(m,l5,0,l2)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
f=bo
L:if f<=0{goto M
}
e=Fn18826(m,f+32,9133923,359)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if e!=0{goto x
}
v=f
goto f
a:return 0
r:ah=0
goto s
t:ai=0
goto u
v:aj=0
goto w
J:Fn17928(m)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn17929(m,9133923,348,8802175)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
am=0
Fn17930(m,15,109,am,am)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
v=g
goto f
K:bm=m.T0[l0].(func(*base.Module,int32,int32)int32)(m,l5,0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
f=bm
goto L
M:Fn17928(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn17929(m,9133923,354,8802175)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
an=0
Fn17930(m,9,524301,an,an)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
v=0
goto f
y:bu=m.T0[l0].(func(*base.Module,int32,int32)int32)(m,l5,b+1108)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
w=bu
goto z
A:if l7!=0{K=l7
aq=l8
goto n
}
if l9==0{goto N
}
bA=m.T0[l9].(func(*base.Module,int32,int32,int32,int32)int32)(m,b+80,1024,1,l10)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
J=bA
O:if 0<J{K=b+80
aq=J
goto n
}
Fn17928(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn17929(m,9133923,372,8802175)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
ap=0
Fn17930(m,9,111,ap,ap)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
j=0
k=e
l=g
n=f
goto b
n:if l6==0{goto P
}
bF= *_i32(a,uint32(l6)+12)
ar=bF
Q:bG=Fn19284(m,b,ar)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG<=0{goto R
}
bI=Fn19113(m,l6,24267732,b,K,aq,b+16)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI==0{goto S
}
if b+80==K{goto T
}
U:bL=0
*_u8(a,uint32(b)+80)=uint8(bL)
bM=m.G0
x=bM-16
m.G0=x
as=b+80
at=Fn37997(m,as)
a=m.M
bN= *(*int32)(unsafe.Add(a,_consts[39]))
*_i32(a,uint32(x))=bN
bO=Fn17239(m,at+as,1024-at,9733697,x)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
m.G0=x+16
au=b+80
if l6==0{goto V
}
bQ= *_i32(a,uint32(l6)+12)
L=bQ
W:bR=m.G0
p=bR-32
m.G0=p
av=Fn37997(m,au)
a=m.M
*_i32(a,uint32(p)+16)=al
aw=au+av
ax=1024-av
N=Fn17239(m,aw,ax,9510681,p+16)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if N<=0{goto g
}
ay=N+aw
az=ax-N
if 0<L{goto X
}
aF=az
aG=ay
Y:if aF<2{goto g
}
bV=10
*_u16(a,uint32(aG))=uint16(bV)
g:m.G0=p+32
o=Fn18029(m)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if o==0{goto Z
}
S=0
bX=Fn18041(m,o,l6,b+16,b)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX==0{goto aa
}
bZ=Fn18036(m,o,e,b+1112,e,w)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ==0{goto ab
}
b1= *_i32(a,uint32(b)+1112)
b2=Fn18039(m,o,e+b1,b+1116)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2==0{goto ac
}
b4= *_i32(a,uint32(b)+1116)
b5= *_i32(a,uint32(b)+1112)
aH=b4+b5
*_i32(a,uint32(b)+1116)=aH
T=aH
aJ=o
goto B
N:by=Fn19114(m,b+80,1024,1,l10)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
J=by
goto O
P:ar=0
goto Q
R:j=0
k=e
l=g
n=f
goto b
S:j=0
k=e
l=g
n=f
goto b
T:Fn18832(m,b+80,1024)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto U
V:L=0
goto W
X:O=b
P=az
Q=ay
aA=L
ad:bT=int32(*_u8(a,uint32(O)))
*_i32(a,uint32(p))=bT
R=Fn17239(m,Q,P,9176511,p)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if R<=0{goto g
}
aB=1
aC=Q+R
aD=P-R
aE=aA-aB
if aE!=0{O=O+aB
P=aD
Q=aC
aA=aE
goto ad
}
aF=aD
aG=aC
goto Y
Z:j=0
k=e
l=g
n=f
goto b
aa:j=S
k=e
l=o
n=f
goto b
ab:j=S
k=e
l=o
n=f
goto b
ac:j=S
k=e
l=o
n=f
goto b
h:Fn17928(m)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
Fn17929(m,9133923,693,8700854)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
a7=0
Fn17930(m,9,af,a7,a7)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
ag=ae
G=g
goto m
C:ae=0
af=aL
goto h
c:ae=r
af=524320
goto h
d:r=0
goto c
D:ag=0
G=g
goto m
E:z=T
W=0
aM=aK
ae:aN=i+12
A=W+e
aO=5120
if uint32(aO)<=uint32(z){goto af
}
h=z
ag:s=0
cj=m.G0
q=cj-16
m.G0=q
*_i32(a,uint32(aN))=s
if h<=s{ab=s
goto o
}
B= *_i32(a,uint32(c))
t=48-B
if h<t{goto ah
}
if B==0{goto ai
}
aP=c+4
if t!=0{goto aj
}
ak:X=0
*_i32(a,uint32(q)+12)=X
aQ=Fn18017(m,c,d,aP,48,q+12)
a=m.M
*_i32(a,uint32(c))=X
aR=d+aQ
*_u8(a,uint32(aR))=uint8(X)
Y=aR
Z=A+t
aa=h-t
aS=aQ
al:C=0
*_i32(a,uint32(q)+8)=C
u=base.I32_rem_s(aa,int32(48))
aT=aa-u
aU=Fn18017(m,c,Y,Z,aT,q+8)
a=m.M
*_u8(a,uint32(Y+aU))=uint8(C)
aV=aU+aS
if C<=aV{goto am
}
aW=C
aX=s
an: *_i32(a,uint32(aN))=aX
ab=aW
o:m.G0=q+16
if ab==0{ae=d
af=aL
goto h
}
aY= *_i32(a,uint32(i)+12)
if aY==0{goto ao
}
aZ=Fn17210(m,l4,d,aY)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm= *_i32(a,uint32(i)+12)
if aZ!=cm{r=d
goto c
}
a0=aZ
ap:a1=a0+aM
a2=z-h
if 0<a2{z=a2
W=W+h
aM=a1
goto ae
}
a3=a1
goto F
af:h=aO
goto ag
ah:if h!=0{goto aq
}
ar:ck= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ck+h
ab=1
goto o
aq:base.MemoryCopy(m,c+B+4,A,h)
goto ar
ai:Y=d
Z=A
aa=h
aS=s
goto al
aj:base.MemoryCopy(m,B+aP,A,t)
goto ak
am:if u==0{goto p
}
if u==0{goto p
}
base.MemoryCopy(m,c+4,Z+aT,u)
p: *_i32(a,uint32(c))=u
aW=1
aX=aV
goto an
ao:a0=0
goto ap
G:ac=F
goto H
I:cq=Fn17210(m,l4,d,a6)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs= *_i32(a,uint32(i)+12)
if cq!=cs{r=d
goto c
}
goto l
goto l
}
func Fn20726(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,au,q,z,R,r,S,A,B,av,h,T,U,V,aw,c int32
var C,ax,b,W,X,Y,i,D,e,ay,E,Z,F,s,aa,ab int32
var G,t,ac,ad,ae,af,j,H,f,az,I,ag,J,u,ah,ai int32
var K,v,aj,aA,aB,ak,al,am,an,ao,ap,k,L,w,aC,aD int32
var N,aq,O,x,ar,as,P,at,y,aE,Q,aF,aG,aH,g int32
var aI,aJ,aK,aL,aM,aN,l,n,aO,aP,aQ,aR,aS,aT,d,o int64
var aU,aV int64
_=aA
p=0
au=m.G0
q=au-16
m.G0=q
if l0==p{g=p
goto a
}
z=1
if l1==0{g=z
goto a
}
R= *_i32(a,uint32(l1))
if R==0{g=z
goto a
}
r=l1
S=p
A=p
B=R
g:av=Fn37990(m,8570374,B)
a=m.M
if av!=0{goto h
}
if A!=0{goto i
}
h=r
T=r
j:U=r+20
V= *_i32(a,uint32(U))
if V!=0{r=U
S=h
A=T
B=V
goto g
}
if h==0{g=z
goto a
}
aw= *_i32(a,uint32(h)+12)
c= *_i32(a,uint32(h)+8)
C=0
ax=m.G0
b=ax-80
m.G0=b
if l0==C{Q=C
goto f
}
if aw!=48{Q=C
goto f
}
W= *_i32(a,uint32(l0)+24)
X= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=X+384
if 4294966912<=uint32(X){goto k
}
Y=W
l: *_i32(a,uint32(l0)+24)=Y
i= *_i32(a,uint32(l0)+92)
if i==0{goto m
}
D=l0+28
e=D+i
if uint32(i+48)<=63{goto n
}
E=64-i
if E!=0{goto o
}
p:Fn20516(m,l0,D,1)
a=m.M
Z=0
base.MemoryFill(m,D,Z,int32(68))
F=c+E
s=i-16
aa=int32(uint32(s)>>6)
if aa==Z{goto q
}
Fn20516(m,l0,F,aa)
a=m.M
ab=F+s&-64
G=s&63
r:if G==0{goto c
}
t=G
ac=ab
s: *_i32(a,uint32(l0)+92)=t
if t==0{goto c
}
base.MemoryCopy(m,l0+28,ac,t)
c:l=3906369333256140342
*_i64(a,uint32(b)+64)=l
*_i64(a,uint32(b)+56)=l
*_i64(a,uint32(b)+48)=l
*_i64(a,uint32(b)+40)=l
*_i64(a,uint32(b)+32)=l
ad= *_i32(a,uint32(l0)+24)
ae= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=ae+320
if 4294966976<=uint32(ae){goto t
}
af=ad
u: *_i32(a,uint32(l0)+24)=af
j= *_i32(a,uint32(l0)+92)
if j==0{goto v
}
H=l0+28
f=H+j
if uint32(j+40)<=63{goto w
}
I=64-j
if I!=0{goto x
}
y:Fn20516(m,l0,H,1)
a=m.M
ag=0
base.MemoryFill(m,H,ag,int32(68))
J=b+32+I
u=j-24
ah=int32(uint32(u)>>6)
if ah==ag{goto z
}
Fn20516(m,l0,J,ah)
a=m.M
ai=J+u&-64
K=u&63
A:if K==0{goto d
}
v=K
aj=ai
B: *_i32(a,uint32(l0)+92)=v
if v==0{goto d
}
base.MemoryCopy(m,l0+28,aj,v)
d:aA=Fn20518(m,b,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
ak=24
al=0
base.MemoryFill(m,l0+ak,al,int32(68))
*_i32(a,uint32(l0)+92)=48
*_i64(a,uint32(l0)+16)=1652552819184
*_i64(a,uint32(l0)+8)=1167088121787636990
*_i64(a,uint32(l0))= -1167088121787636991
aO= *_i64(a,uint32(c))
*_i64(a,uint32(l0)+28)=aO
aP= *_i64(a,uint32(c)+8)
*_i64(a,uint32(l0)+36)=aP
aQ= *_i64(a,uint32(c)+16)
*_i64(a,uint32(l0)+44)=aQ
aR= *_i64(a,uint32(c)+24)
*_i64(a,uint32(l0)+52)=aR
aS= *_i64(a,uint32(c)+32)
*_i64(a,uint32(l0)+60)=aS
aT= *_i64(a,uint32(c)+40)
*_i64(a,uint32(l0)+68)=aT
*_i32(a,uint32(l0)+24)=al
*_i32(a,uint32(l0)+20)=704
d=6655295901103053916
*_i64(a,uint32(l0)+76)=d
*_i64(a,uint32(l0)+84)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+56)=d
*_i64(a,uint32(b)+64)=d
am=1
Fn20516(m,l0,l0+28,am)
a=m.M
o=0
*_i64(a,uint32(l0)+84)=o
*_i64(a,uint32(l0)+76)=o
*_i64(a,uint32(l0)+68)=o
*_i64(a,uint32(l0)+60)=o
*_i64(a,uint32(l0)+52)=o
*_i32(a,uint32(l0)+92)=ak
*_i64(a,uint32(l0)+28)=d
*_i64(a,uint32(l0)+36)=d
*_i64(a,uint32(l0)+44)=d
an= *_i32(a,uint32(l0)+24)
ao= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=ao+160
if 4294967136<=uint32(ao){goto C
}
ap=an
D: *_i32(a,uint32(l0)+24)=ap
k= *_i32(a,uint32(l0)+92)
if k==0{goto E
}
L=l0+28
w=L+k
if uint32(k+20)<=63{goto F
}
N=64-k
if N!=0{goto G
}
H:Fn20516(m,l0,L,1)
a=m.M
aq=0
base.MemoryFill(m,L,aq,int32(68))
O=N+b
x=k-44
ar=int32(uint32(x)>>6)
if ar==aq{goto I
}
Fn20516(m,l0,O,ar)
a=m.M
as=O+x&-64
P=x&63
J:if P==0{goto e
}
at=as
y=P
K: *_i32(a,uint32(l0)+92)=y
if y==0{goto e
}
base.MemoryCopy(m,l0+28,at,y)
e:Fn18832(m,b,20)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
Q=1
f:m.G0=b+80
g=Q
a:m.G0=q+16
return g
i:Fn17928(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
Fn17929(m,9109428,38,8674229)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
*_i32(a,uint32(q))=B
Fn17930(m,57,252,9040380,q)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
g=0
goto a
h:h=S
T=A
goto j
k:Y=W+1
goto l
m:t=48
ac=c
goto s
n:aI= *_i64(a,uint32(c)+40)
*_i64(a,uint32(e)+40)=aI
aJ= *_i64(a,uint32(c)+32)
*_i64(a,uint32(e)+32)=aJ
aK= *_i64(a,uint32(c)+24)
*_i64(a,uint32(e)+24)=aK
aL= *_i64(a,uint32(c)+16)
*_i64(a,uint32(e)+16)=aL
aM= *_i64(a,uint32(c)+8)
*_i64(a,uint32(e)+8)=aM
aN= *_i64(a,uint32(c))
*_i64(a,uint32(e))=aN
ay= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(l0)+92)=ay+48
goto c
o:base.MemoryCopy(m,e,c,E)
goto p
q:ab=F
G=s
goto r
t:af=ad+1
goto u
v:v=40
aj=b+32
goto B
w:n=3906369333256140342
*_i64(a,uint32(f)+32)=n
*_i64(a,uint32(f)+24)=n
*_i64(a,uint32(f)+16)=n
*_i64(a,uint32(f)+8)=n
*_i64(a,uint32(f))=n
az= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(l0)+92)=az+40
goto d
x:base.MemoryFill(m,f,int32(54),I)
goto y
z:ai=J
K=u
goto A
b:return 0
C:ap=an+am
goto D
E:at=b
y=20
goto K
F:aC= *_i32(a,uint32(b)+16)
*_i32(a,uint32(w)+16)=aC
aU= *_i64(a,uint32(b)+8)
*_i64(a,uint32(w)+8)=aU
aV= *_i64(a,uint32(b))
*_i64(a,uint32(w))=aV
aD= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(l0)+92)=aD+20
goto e
G:base.MemoryCopy(m,w,b,N)
goto H
I:as=O
P=x
goto J
}
func Fn23427(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var K,L,aD,d,b,e,aE,N,O,aF,aG,P,aH,aI,B,aJ int32
var aK,C,aL,j,Q,aM,R,D,S,T,aN,U,g,E,F,aO int32
var aP,aQ,aR,c,V,aS,k,f,aT,aU,W,aV,aW,X,G,aX int32
var l,n,o,Y,Z,aY,aa,ab,ac,aZ,a0,ad,p,H,a1,q int32
var a2,r,I,ae,af,a3,ag,s,a4,ah,ai,a5,a6,aj,a7,a8 int32
var ak,a9,al,t,u,ba,v,w,bb,am,x,bc,an,ao,bd,ap int32
var be,bf,bg,bh,y,bi,bj,bk,bl,bm,aq,bn,ar,bo,as,at int32
var h,bp,au,bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC int32
var bD,bE,bF,bG,bH,z,J,A,av,aw,ax,bI,ay int32
var az,aA,aB,aC,i int64
_,_=bB,bD
K=l4
L=0
aD=m.G0
d=aD-32
m.G0=d
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l0)+248)
if e==L{goto b
}
aE=int32(*_u8(a,uint32(l0)+220))
if aE==1{goto b
}
if l1==0{goto n
}
B= *_i32(a,uint32(l1))
if l3==0{C=B
goto g
}
aJ= *_i32(a,uint32(l3))
if aJ==B{j=B
goto h
}
Fn22913(m,l0,8952008,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
o:Fn23061(m,b,l1)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
z=l3
J=b
A=d
i:if z==0{ay=A
goto p
}
av=z
aw=J
ax=A
q:Fn23061(m,aw,av)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
ay=ax
p:m.G0=ay+32
return
b:if l1==0{z=l3
J=b
A=d
goto i
}
goto o
d:if b!=0{goto r
}
aQ=Fn22859(m,i)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
c=aQ
s:if c==0{goto b
}
V=base.I32_wrap_i64(i)
if V!=0{goto t
}
u: *_i32(a,uint32(c))=e
aS= *_i32(a,uint32(e)+48)
k=c+36
f=k+g<<3
*_i32(a,uint32(c)+8)=f
*_i32(a,uint32(c)+4)=aS
aT=int32(*_u8(a,uint32(l0)+220))
if 2<=uint32(aT){goto v
}
w:W= *_i32(a,uint32(l2)+4)
if W!=0{goto x
}
y:aW= *_i32(a,uint32(l2)+4)
X=0
*_u8(a,uint32(f+aW))=uint8(X)
G=int32(*_u8(a,uint32(f)))
aX=int32(*_i8(a,uint32(G)+uint32(_consts[40])))
if aX<X{goto z
}
A:a0= *_i32(a,uint32(E))
*_i32(a,uint32(c)+20)=g
if l1!=0{goto B
}
a7=int32(*_i16(a,uint32(e)+34))
*_i32(a,uint32(k))=a7-1
j:if base.B2i32(0<g)&F!=0{goto C
}
D: *_u8(a,uint32(c)+25)=uint8(K)
be=0
*_u8(a,uint32(c)+24)=uint8(be)
bf=int32(uint32(K)>>8)
*_u8(a,uint32(c)+26)=uint8(bf)
bg= *_i32(a,uint32(e)+60)
bh= *_i32(a,uint32(c)+8)
y=Fn23095(m,bg+56,bh,c)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if c==y{goto E
}
if y!=0{goto F
}
G: *_i32(a,uint32(e)+48)=c
goto b
h:Q=l2+4
aM= *_i32(a,uint32(l2)+4)
az=base.I64_extend_i32_u(aM+j<<3+37)
R= *_i32(a,uint32(l3))
if R<=0{g=j
E=Q
i=az
F=1
goto d
}
D=l3+12
S=R
aA=az
H:T= *_i32(a,uint32(D))
if T!=0{goto I
}
aB=1
J:aC=aA+aB
U=S-1
if U!=0{D=D+16
S=U
aA=aC
goto H
}
g=j
E=Q
i=aC
F=1
goto d
g:aL= *_i32(a,uint32(l2)+4)
g=C
E=l2+4
i=base.I64_extend_i32_u(aL+C<<3+37)
F=0
goto d
n:N=1
O=int32(*_i16(a,uint32(e)+34))
if O<=0{z=l3
J=b
A=d
goto i
}
if l3==0{C=N
goto g
}
aF= *_i32(a,uint32(l3))
if aF==1{j=N
goto h
}
aG= *_i32(a,uint32(e)+4)
P=12
aH= *_i32(a,uint32(aG+O*P-P))
*_i32(a,uint32(d)+20)=l2
*_i32(a,uint32(d)+16)=aH
Fn22913(m,l0,9198240,d+16)
a=m.M
aI=m.ExcPending
if aI==0{av=l3
aw=b
ax=d
goto q
}
a:return
I:aN=Fn37997(m,T)
a=m.M
aB=base.I64_extend_i32_u(aN&1073741823+1)
goto J
r:aO=Fn22872(m,b,i)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
c=aO
goto s
t:base.MemoryFill(m,c,int32(0),V)
goto u
v:Fn23440(m,l0,f,l2)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto w
x:aV= *_i32(a,uint32(l2))
base.MemoryCopy(m,f,aV,W)
goto y
z:if G==91{goto K
}
l=G
L:n=1
o=f
M:Y=int32(*_u8(a,uint32(n+f)))
if l==Y{goto N
}
aa=n
ab=Y
O: *_u8(a,uint32(o))=uint8(ab)
ac=1
n=aa+ac
o=o+ac
goto M
K:l=93
goto L
P:aZ=0
*_u8(a,uint32(o))=uint8(aZ)
goto A
N:Z=n+1
aY=int32(*_u8(a,uint32(f+Z)))
if aY!=l{goto P
}
aa=Z
ab=l
goto O
k:bx= *(*int32)(unsafe.Add(a,_consts[41]))
if bx!=0{goto Q
}
R:bF= *(*int32)(unsafe.Add(a,_consts[42]))
m.T0[bF].(func(*base.Module,int32))(m,c)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto b
c:bq= *_i32(a,uint32(b)+356)
if uint32(bq)<=uint32(c){goto l
}
br= *_i32(a,uint32(b)+348)
if uint32(br)<=uint32(c){goto S
}
bt= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(bt){goto l
}
bu= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c))=bu
*_i32(a,uint32(b)+336)=c
goto b
m: *_i32(a,uint32(d))=ak
Fn22913(m,l0,8718082,d)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if b==0{goto k
}
goto c
T:a8= *_i32(a,uint32(l1)+12)
ak=a8
goto m
B:if g<=0{goto j
}
ad=int32(*_i16(a,uint32(e)+34))
p=L
U:if ad<=0{goto T
}
H= *_i32(a,uint32(l1+p<<4)+12)
a1= *_i32(a,uint32(e)+4)
q=0
V:a2= *_i32(a,uint32(a1+q*12))
r=0
W:I=int32(*_u8(a,uint32(r+a2)))
ae=int32(*_u8(a,uint32(H+r)))
if I==ae{goto X
}
a5=int32(*_u8(a,uint32(I)+uint32(_consts[43])))
a6=int32(*_u8(a,uint32(ae)+uint32(_consts[43])))
if a5!=a6{goto Y
}
Z:r=r+1
goto W
aa:ak=H
goto m
Y:aj=q+1
if aj!=ad{q=aj
goto V
}
goto aa
X:if I!=0{goto Z
}
af=k+p<<3
*_i32(a,uint32(af))=q
a3=int32(*_u8(a,uint32(l0)+220))
if uint32(a3)<2{goto e
}
ag= *_i32(a,uint32(l0)+280)
if ag==0{goto e
}
s=ag
ab:a4= *_i32(a,uint32(s))
if H==a4{goto ac
}
ah= *_i32(a,uint32(s)+12)
if ah!=0{s=ah
goto ab
}
e:ai=p+1
if ai!=g{p=ai
goto U
}
goto j
ac: *_i32(a,uint32(s))=af
goto e
C:al=f+a0
t=0
ad:u= *_i32(a,uint32(l3+t<<4)+12)
if u!=0{goto ae
}
v=0
af:w=al+1
*_i32(a,uint32(k+t<<3)+4)=w
bb=int32(*_u8(a,uint32(l0)+220))
if uint32(bb)<2{goto f
}
am= *_i32(a,uint32(l0)+280)
if am==0{goto f
}
x=am
ag:bc= *_i32(a,uint32(x))
if u==bc{goto ah
}
an= *_i32(a,uint32(x)+12)
if an!=0{x=an
goto ag
}
f:if v!=0{goto ai
}
aj:ao=v+w
bd=0
*_u8(a,uint32(ao))=uint8(bd)
ap=t+1
if ap!=g{al=ao
t=ap
goto ad
}
goto D
ae:ba=Fn37997(m,u)
a=m.M
v=ba&1073741823
goto af
ah: *_i32(a,uint32(x))=w
goto f
ai:base.MemoryCopy(m,w,u,v)
goto aj
E:bj=int32(*_u8(a,uint32(b)+87))
if bj!=0{goto c
}
bk=int32(*_u8(a,uint32(b)+88))
if bk!=0{goto c
}
bl=1
*_u8(a,uint32(b)+87)=uint8(bl)
bm= *_i32(a,uint32(b)+200)
if 0<bm{goto ak
}
al:aq=0
*_u16(a,uint32(b)+308)=uint16(aq)
bn= *_i32(a,uint32(b)+304)
*_i32(a,uint32(b)+304)=bn+1
ar= *_i32(a,uint32(b)+268)
if ar==aq{goto c
}
Fn22913(m,ar,8402340,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
as= *_i32(a,uint32(b)+268)
*_i32(a,uint32(as)+12)=7
at= *_i32(a,uint32(as)+168)
if at==0{goto c
}
h=at
am: *_i32(a,uint32(h)+12)=7
bp= *_i32(a,uint32(h)+40)
*_i32(a,uint32(h)+40)=bp+1
au= *_i32(a,uint32(h)+168)
if au!=0{h=au
goto am
}
goto c
ak: *_i32(a,uint32(b)+296)=1
goto al
F: *_i32(a,uint32(c)+12)=y
*_i32(a,uint32(y)+16)=c
goto G
l:bv= *_i32(a,uint32(b)+528)
if bv==0{goto k
}
Fn22852(m,b,c)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto b
S:bs= *_i32(a,uint32(b)+344)
*_i32(a,uint32(c))=bs
*_i32(a,uint32(b)+344)=c
goto b
Q:by= *(*int32)(unsafe.Add(a,_consts[44]))
bz=m.T0[by].(func(*base.Module,int32)int32)(m,c)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=28166848
bC= *(*int32)(unsafe.Add(a,_consts[45]))
*(*int32)(unsafe.Add(a,_consts[45]))=bC-bz
bD=28166884
bE= *(*int32)(unsafe.Add(a,_consts[46]))
*(*int32)(unsafe.Add(a,_consts[46]))=bE-1
goto R
}
func Fn23462(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,L,N,b,O,q,P,Q,r,R,S,s,e,h,T,c int32
var U,t,V,u,W,X,i,v,j,d,w,Y,Z,aa,ab,ac int32
var x,k,y,l,z,ad,ae,af,A,B,C,n,D,ag,E,F int32
var o,G,ah,ai,aj,H,I,ak,p,al,am,an,J,g,f,ao int32
K=m.G0
L=m.G4
if K-L<65536{goto j
}
N=m.G0
m.G0=N-32
b=l1
k:O= *_i32(a,uint32(l0)+4)
q=m.T0[O].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if q!=0{goto l
}
Q=int32(*_u8(a,uint32(b)+6))
if Q&129!=0{goto b
}
r= *_i32(a,uint32(b)+12)
if r==0{goto f
}
R=Fn23462(m,l0,r)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto f
}
f=2
c:ao=m.G0
m.G0=ao+32
return f
j:base.Wasm_trap_unreachable()
for{}
d:f=g
goto c
b:g=0
goto d
m:e= *_i32(a,uint32(b)+20)
h= *_i32(a,uint32(b)+4)
if h&4096!=0{goto n
}
if e==0{p=h
goto g
}
F= *_i32(a,uint32(e))
if F<=0{p=h
goto g
}
o=e+8
G=F+1
o:ah= *_i32(a,uint32(o))
ai=Fn23660(m,l0,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto p
}
H=1
I=G-H
if H<I{o=o+16
G=I
goto o
}
ak= *_i32(a,uint32(b)+4)
p=ak
g:if p&16777216==0{goto b
}
al= *_i32(a,uint32(b)+44)
am=Fn23662(m,l0,al,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{goto b
}
f=2
goto c
a:return 0
l:f=q&2
goto c
f:s= *_i32(a,uint32(b)+16)
if s!=0{b=s
goto k
}
goto m
q:J=2
if t&J!=0{g=J
goto d
}
goto b
n:if e==0{goto b
}
T= *_i32(a,uint32(l0)+8)
if T==0{goto b
}
c=e
r:U= *_i32(a,uint32(l0)+8)
t=m.T0[U].(func(*base.Module,int32,int32)int32)(m,l0,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if t!=0{goto q
}
u=2
W=Fn23661(m,l0,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{g=u
goto d
}
i= *_i32(a,uint32(c)+24)
if i==0{goto h
}
v= *_i32(a,uint32(i))
if v<=0{goto h
}
j=v
d=i+8
s:w=int32(*_u16(a,uint32(d)+13))
if w&4!=0{goto t
}
x=w
u:if x&8==0{goto e
}
k= *_i32(a,uint32(d)+32)
if k==0{goto e
}
y= *_i32(a,uint32(k))
if y<=0{goto e
}
l=k+8
z=y+1
v:ad= *_i32(a,uint32(l))
ae=Fn23660(m,l0,ad)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{n=2
goto i
}
A=1
B=z-A
if A<B{l=l+16
z=B
goto v
}
e:C=1
if C<j{j=j-C
d=d+48
goto s
}
h:n=0
i:if n!=0{g=u
goto d
}
D= *_i32(a,uint32(l0)+12)
if D!=0{goto w
}
x:E= *_i32(a,uint32(c)+44)
if E!=0{c=E
goto r
}
goto b
t:Y= *_i32(a,uint32(d)+44)
Z= *_i32(a,uint32(Y))
aa=Fn23505(m,l0,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{n=2
goto i
}
ac=int32(*_u16(a,uint32(d)+13))
x=ac
goto u
w:m.T0[D].(func(*base.Module,int32,int32))(m,l0,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto x
p:f=2
goto c
}
func Fn23505(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,t,b,u,f,v,w,x,e,g,c,h,i,j int32
var y,z,A,B,C,k,D,E,F,l,n,o,G,p,d,H int32
q=m.G0
r=m.G4
if q-r<65536{goto g
}
s=m.G0
m.G0=s-32
if l1==0{goto c
}
t= *_i32(a,uint32(l0)+8)
if t==0{goto c
}
b=l1
h:u= *_i32(a,uint32(l0)+8)
f=m.T0[u].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if f!=0{goto i
}
w=Fn23661(m,l0,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto j
}
e= *_i32(a,uint32(b)+24)
if e==0{goto d
}
g= *_i32(a,uint32(e))
if g<=0{goto d
}
c=e+52
h=g+1
k:i=c-31
j=int32(*_u16(a,uint32(i)))
if j&4!=0{goto l
}
k=j
m:if k&8==0{goto e
}
D= *_i32(a,uint32(c-12))
E=Fn23522(m,l0,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto e
}
d=2
b:H=m.G0
m.G0=H+32
return d
g:base.Wasm_trap_unreachable()
for{}
c:d=0
goto b
a:return 0
i:d=f&2
goto b
j:d=2
goto b
d:o= *_i32(a,uint32(l0)+12)
if o!=0{goto n
}
f:p= *_i32(a,uint32(b)+44)
if p!=0{b=p
goto h
}
goto c
e:l=1
n=h-l
if l<n{c=c+48
h=n
goto k
}
goto d
l:y= *_i32(a,uint32(c))
z= *_i32(a,uint32(y))
A=Fn23505(m,l0,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{C=int32(*_u16(a,uint32(i)))
k=C
goto m
}
d=2
goto b
n:m.T0[o].(func(*base.Module,int32,int32))(m,l0,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto f
goto f
}
func Fn23522(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e,h,i,f,g int32
if l1==0{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(l1)))
if c<=0{goto a
}
a=l1+8
d=c+1
c:e= *(*int32)(unsafe.Add(b,uint32(a)))
if e==0{goto b
}
h=Fn23462(m,l0,e)
b=m.M
i=m.ExcPending
if i!=0{goto d
}
if h==0{goto b
}
return 2
a:return 0
b:f=1
g=d-f
if f<g{a=a+16
d=g
goto c
}
goto a
d:return 0
}
func Fn23660(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
if l1==0{return 0
}
a=Fn23462(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn23661(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,i,e,j,x,y,z,k,l,n,A,B,f,o,g,p int32
var C,D,E,q,r,s,F,G,t,H,I,J,u,K,L,c int32
var v,h,w,N,O,P,b int32
d= *_i32(a,uint32(l1)+20)
if d==0{goto d
}
i= *_i32(a,uint32(d))
if i<=0{goto d
}
e=d+8
j=i+1
h:x= *_i32(a,uint32(e))
y=Fn23660(m,l0,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto i
}
k=1
l=j-k
if k<l{e=e+16
j=l
goto h
}
d:n= *_i32(a,uint32(l1)+28)
if n==0{goto e
}
A=Fn23462(m,l0,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto e
}
return 2
a:return 0
i:return 2
e:f= *_i32(a,uint32(l1)+32)
if f==0{goto f
}
o= *_i32(a,uint32(f))
if o<=0{goto f
}
g=f+8
p=o+1
j:C= *_i32(a,uint32(g))
D=Fn23660(m,l0,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto k
}
q=1
r=p-q
if q<r{g=g+16
p=r
goto j
}
f:s= *_i32(a,uint32(l1)+36)
if s==0{goto g
}
F=Fn23462(m,l0,s)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto g
}
return 2
k:return 2
g:t=2
H= *_i32(a,uint32(l1)+40)
I=Fn23522(m,l0,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{b=t
goto b
}
u= *_i32(a,uint32(l1)+52)
if u!=0{goto l
}
m:c=0
v= *_i32(a,uint32(l1)+64)
if v==c{b=c
goto b
}
h= *_i32(a,uint32(l0)+12)
if h==15622{goto c
}
w= *_i32(a,uint32(l0))
if w!=0{goto n
}
if h!=15650{b=c
goto b
}
c:O=Fn23662(m,l0,v,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b=O
b:return b
l:K=Fn23462(m,l0,u)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{b=t
goto b
}
goto m
n:if h==15650{goto c
}
N=int32(*_u8(a,uint32(w)+220))
if 1<uint32(N){goto c
}
b=c
goto b
}
func Fn23662(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,g,d,h,v,w,x,i,j,e,k,f,l,y,z int32
var A,n,o,p,B,C,q,D,E,r,s,F,t,u int32
if l1==0{goto b
}
b=l1
f:c= *_i32(a,uint32(b)+12)
if c==0{goto c
}
g= *_i32(a,uint32(c))
if g<=0{goto c
}
d=c+8
h=g+1
g:v= *_i32(a,uint32(d))
w=Fn23660(m,l0,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto h
}
i=1
j=h-i
if i<j{d=d+16
h=j
goto g
}
c:e= *_i32(a,uint32(b)+8)
if e==0{goto d
}
k= *_i32(a,uint32(e))
if k<=0{goto d
}
f=e+8
l=k+1
i:y= *_i32(a,uint32(f))
z=Fn23660(m,l0,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto j
}
n=1
o=l-n
if n<o{f=f+16
l=o
goto i
}
d:p= *_i32(a,uint32(b)+40)
if p==0{goto e
}
B=Fn23462(m,l0,p)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto e
}
return 2
b:return 0
a:return 0
h:return 2
j:return 2
e:q= *_i32(a,uint32(b)+24)
if q==0{goto k
}
D=Fn23462(m,l0,q)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{return 2
}
k:r= *_i32(a,uint32(b)+28)
if r!=0{goto l
}
if l2!=0{goto b
}
m:u= *_i32(a,uint32(b)+36)
if u!=0{b=u
goto f
}
goto b
l:s=Fn23462(m,l0,r)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if s|l2==0{goto m
}
if s!=0{goto n
}
t=0
o:return t
n:t=2
goto o
}
func Fn23775(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var j,aq,h,u,P,ar,as,at,au,av,aw,e,Q,y,ax,R int32
var ay,az,aA,z,k,aB,B,C,S,T,aC,aD,U,aE,aF,aG int32
var aH,V,aI,D,aJ,l,f,aK,W,aL,aM,E,aN,aO,aP,X int32
var aQ,Y,aR,A,aS,aT,aU,aV,c,aW,Z,aX,aY,aZ,b,a0 int32
var aa,a1,a2,a3,F,ab,G,ac,a4,ad,a5,a6,a7,H,a8,n int32
var g,a9,ae,ba,bb,I,bc,bd,be,af,bf,ag,bg,i,bh,d int32
var bi,ah,bj,bk,J,bl,ai,aj,K,bm,ak,bn,L,bo,bp,v int32
var bq,br,o,bs,bt,bu,w,al,bv,am,N,bw,bx,by,bz,x int32
var an,bA,bB,ao,bC,bD,bE,ap int32
var p,q,r,s,t,O int64
_,_=bs,bx
j=0
aq=m.G0
h=aq-48
m.G0=h
u= *_i32(a,uint32(l0))
P= *_i32(a,uint32(l0)+8)
if P==j{goto l
}
e=P
m:if 0<=l7{k=j
goto c
}
Q=int32(*_u8(a,uint32(l4)+24))
y= *_i32(a,uint32(e)+108)
ax= *_i32(a,uint32(e)+112)
if ax<=y{goto n
}
*_i32(a,uint32(e)+108)=y+1
aA= *_i32(a,uint32(e)+104)
z=aA+y*20
*_i32(a,uint32(z)+16)=0
*_i64(a,uint32(z)+8)=0
*_i32(a,uint32(z)+4)=Q
*_i32(a,uint32(z))=60
k=y
c:aB= *_i32(a,uint32(l4)+20)
if 0<aB{goto o
}
A=j
p:if l7<=0{o=A
goto d
}
aS= *_i32(a,uint32(l4))
if l2!=aS{o=A
goto d
}
aT=int32(*_u8(a,uint32(l2)+28))
if aT&128!=0{goto q
}
aV= *_i32(a,uint32(l0))
c=Fn22872(m,aV,53)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if c!=0{goto r
}
s:aZ= *_i32(a,uint32(l1)+24)
b=Fn22872(m,u,53)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if b!=0{goto t
}
u:a2=Fn23421(m,l0,53,c,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
v=a2
b:bq=Fn23456(m,l0,A,v)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
o=bq
d: *_i32(a,uint32(h)+44)=0
O=0
*_i64(a,uint32(h)+36)=O
*_i64(a,uint32(h)+28)=O
*_i64(a,uint32(h)+20)=O
*_i32(a,uint32(h)+16)=l1
*_i32(a,uint32(h)+12)=l0
bs=Fn23490(m,h+12,o)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(l0)+40)
if bu!=0{goto e
}
w=0
al=Fn23540(m,l0,l1,o,w,w,w,w,w)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
am=int32(*_u8(a,uint32(l4)+24))
N= *_i32(a,uint32(e)+108)
bw= *_i32(a,uint32(e)+112)
if bw<=N{goto v
}
*_i32(a,uint32(e)+108)=N+1
bz= *_i32(a,uint32(e)+104)
x=bz+N*20
an=0
*_i32(a,uint32(x)+16)=an
*_i32(a,uint32(x)+12)=an
*_i32(a,uint32(x)+8)=l7
*_i32(a,uint32(x)+4)=am
*_i32(a,uint32(x))=160
w:if al==0{goto e
}
Fn23551(m,al)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
e:if o!=0{goto x
}
y:if k==0{goto f
}
ao= *_i32(a,uint32(e)+108)
if ao-1==k{goto z
}
bC= *_i32(a,uint32(e))
bD=int32(*_u8(a,uint32(bC)+87))
if bD!=0{goto A
}
bE= *_i32(a,uint32(e)+104)
ap=bE+k*20
B: *_i32(a,uint32(ap)+8)=ao
f:m.G0=h+48
return
l:ar= *_i32(a,uint32(l0)+120)
if ar!=0{goto g
}
as=int32(*_u8(a,uint32(u)+80))
if as&8!=0{goto g
}
at=int32(*_u16(a,uint32(l0)+27))
au=at|128
*_u16(a,uint32(l0)+27)=uint16(au)
g:av=Fn23043(m,l0)
a=m.M
aw=m.ExcPending
if aw==0{e=av
goto m
}
a:return
n:R=0
ay=Fn23055(m,e,60,Q,R,R)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
k=ay
goto c
o:B=j
C=l5
S=j
T=j
C:if l3!=0{goto D
}
U=65535
E:aE=Fn23779(m,l0,l2,l6,base.I32_extend16_s(U))
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(l4))
aH= *_i32(a,uint32(aG)+4)
if l5!=0{goto F
}
V=l4+36
G:aI=int32(*_i16(a,uint32(V)))
D= *_i32(a,uint32(aH+aI*12))
if D!=0{goto H
}
l=0
I:f=Fn22872(m,u,base.I64_extend_i32_u(l+53))
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if f!=0{goto J
}
K:aO=Fn23421(m,l0,54,aE,f)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
X=Fn23456(m,l0,S,aO)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Y=T+1
aR= *_i32(a,uint32(l4)+20)
if Y<aR{B=B+2
C=C+4
S=X
T=Y
goto C
}
A=X
goto p
D:aC= *_i32(a,uint32(l3)+4)
aD=int32(*_u16(a,uint32(aC+B)))
U=aD
goto E
F:V=C
goto G
H:aJ=Fn37997(m,D)
a=m.M
l=aJ&1073741823
goto I
J:p=0
*_i64(a,uint32(f)+32)=p
*_i64(a,uint32(f))=p
*_i64(a,uint32(f)+8)=p
W=0
*_i32(a,uint32(f)+48)=W
*_i64(a,uint32(f)+40)=p
*_i64(a,uint32(f)+24)=p
*_i64(a,uint32(f)+16)=p
aL=65535
*_u16(a,uint32(f)+34)=uint16(aL)
aM=60
*_u8(a,uint32(f))=uint8(aM)
E=f+52
*_i32(a,uint32(f)+8)=E
if l==W{goto h
}
if l==0{goto h
}
base.MemoryCopy(m,E,D,l)
h: *_i32(a,uint32(f)+24)=1
aN=0
*_u8(a,uint32(l+E))=uint8(aN)
goto K
i:bh= *_i32(a,uint32(l0))
d=Fn22872(m,bh,52)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if d!=0{goto L
}
L=0
if i==L{v=L
goto b
}
bo= *_i32(a,uint32(l0))
Fn22853(m,bo,i)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
v=L
goto b
M:F=0
ab=F
G=F
ac=F
N:a4= *_i32(a,uint32(l3)+4)
ad=int32(*_i16(a,uint32(a4+G)))
a5=Fn23779(m,l0,l2,l6,ad)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(l2)+4)
H= *_i32(a,uint32(a7+ad*12))
if H!=0{goto O
}
n=0
P:g=Fn22872(m,u,base.I64_extend_i32_u(n+53))
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if g!=0{goto Q
}
R:bd=Fn23421(m,l0,45,a5,g)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
af=Fn23456(m,l0,ab,bd)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
ag=ac+1
bg=int32(*_u16(a,uint32(l3)+50))
if uint32(ag)<uint32(bg){ab=af
G=G+2
ac=ag
goto N
}
i=af
goto i
q:aU=int32(*_u16(a,uint32(l3)+50))
if aU!=0{goto M
}
i=0
goto i
r:q=0
*_i64(a,uint32(c)+32)=q
*_i64(a,uint32(c)+8)=q
*_i64(a,uint32(c)+24)=q
*_i64(a,uint32(c))=q
Z=0
*_i32(a,uint32(c)+48)=Z
*_i64(a,uint32(c)+40)=q
*_i64(a,uint32(c)+16)=q
*_u8(a,uint32(c)+52)=uint8(Z)
aX=65535
*_u16(a,uint32(c)+34)=uint16(aX)
*_i32(a,uint32(c)+8)=c+52
*_i32(a,uint32(c)+28)=l6
*_i32(a,uint32(c)+24)=1
aY=17584
*_u16(a,uint32(c))=uint16(aY)
goto s
t:r=0
*_i64(a,uint32(b))=r
*_i64(a,uint32(b)+8)=r
*_i64(a,uint32(b)+40)=r
*_i64(a,uint32(b)+24)=r
*_i64(a,uint32(b)+32)=r
aa=0
*_i32(a,uint32(b)+48)=aa
*_i64(a,uint32(b)+16)=r
*_u8(a,uint32(b)+52)=uint8(aa)
a1=168
*_u8(a,uint32(b))=uint8(a1)
*_i32(a,uint32(b)+8)=b+52
*_i32(a,uint32(b)+44)=l2
*_i32(a,uint32(b)+24)=1
*_i32(a,uint32(b)+32)= -1
*_i32(a,uint32(b)+28)=aZ
goto u
O:a8=Fn37997(m,H)
a=m.M
n=a8&1073741823
goto P
Q:s=0
*_i64(a,uint32(g)+32)=s
*_i64(a,uint32(g))=s
*_i64(a,uint32(g)+8)=s
ae=0
*_i32(a,uint32(g)+48)=ae
*_i64(a,uint32(g)+40)=s
*_i64(a,uint32(g)+24)=s
*_i64(a,uint32(g)+16)=s
ba=65535
*_u16(a,uint32(g)+34)=uint16(ba)
bb=60
*_u8(a,uint32(g))=uint8(bb)
I=g+52
*_i32(a,uint32(g)+8)=I
if n==ae{goto j
}
if n==0{goto j
}
base.MemoryCopy(m,I,H,n)
j: *_i32(a,uint32(g)+24)=1
bc=0
*_u8(a,uint32(n+I))=uint8(bc)
goto R
L:t=0
*_i64(a,uint32(d)+32)=t
*_i64(a,uint32(d))=t
*_i64(a,uint32(d)+24)=t
ah=0
*_i32(a,uint32(d)+48)=ah
*_i64(a,uint32(d)+40)=t
*_i64(a,uint32(d)+16)=t
*_i64(a,uint32(d)+8)=t
bj=65535
*_u16(a,uint32(d)+34)=uint16(bj)
bk=19
*_u8(a,uint32(d))=uint8(bk)
J=1
*_i32(a,uint32(d)+24)=J
if i==ah{K=J
goto k
}
*_i32(a,uint32(d)+12)=i
bl= *_i32(a,uint32(i)+4)
*_i32(a,uint32(d)+4)=bl&4194824
ai= *_i32(a,uint32(i)+24)
if ai<=0{K=J
goto k
}
aj=ai+1
*_i32(a,uint32(d)+24)=aj
K=aj
k:bm= *_i32(a,uint32(l0))
ak= *_i32(a,uint32(bm)+132)
if K<=ak{v=d
goto b
}
*_i32(a,uint32(h))=ak
Fn22913(m,l0,9538071,h)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
v=d
goto b
v:bx=Fn23055(m,e,160,am,l7,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto w
x:Fn22853(m,u,o)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto y
z: *_i32(a,uint32(e)+108)=k
goto f
A:ap=28167352
goto B
}
func Fn23953(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var J,aA,aB,aC,aD,aE,aF,K,b,aG,L,v,N,O,aH,P int32
var o,Q,w,aI,aJ,aK,aL,aM,aN,aO,aP,R,aQ,aR,S,c int32
var aS,aT,aU,aV,aW,aX,aY,aZ,a0,T,e,a1,a2,a3,a4,x int32
var U,V,a5,W,X,a6,Y,a7,a8,a9,ba,Z,bb,aa,bc,ab int32
var bd,be,p,g,bf,ac,bg,bh,bi,bj,ad,y,q,r,h,ae int32
var af,z,ag,s,ah,ai,i,aj,ak,al,A,f,am,an,j,bk int32
var ao,bl,k,bm,t,bn,bo,ap,bp,bq,br,bs,B,bt,C,bu int32
var bv,bw,bx,by,bz,bA,D,bB,l,aq,bC,ar,bD,n,as,at int32
var au,bE,bF,bG,d,bH,bI,av,bJ,bK,aw,bL,bM,bN,bO,u int32
var E,ax,F,bP int32
var ay,bQ,G,H,bR,az,I int64
_,_,_=bo,br,bz
J=0
aA=m.G0
aB=m.G4
if aA-aB<65536{goto q
}
aC=m.G0
m.G0=aC-32
aD= *_i32(a,uint32(l0)+56)
aE= *_i32(a,uint32(l0)+52)
aF=base.I32_rem_u_s(l1,aE)
K= *_i32(a,uint32(aD+aF<<2))
if K!=0{goto r
}
s:if l2!=0{goto t
}
F=0
h:bP=m.G0
m.G0=bP+32
return F
q:base.Wasm_trap_unreachable()
for{}
i:F=ax
goto h
t:P= *_i32(a,uint32(l0)+48)
o= *_i32(a,uint32(l0))
if l2!=1{goto d
}
Q= *_i32(a,uint32(l0)+44)
w=P-Q
aI= *_i32(a,uint32(o)+12)
if uint32(aI)<=uint32(w){u=J
goto b
}
aJ= *_i32(a,uint32(l0)+32)
if uint32(aJ)<=uint32(w){u=J
goto b
}
aK= *(*int32)(unsafe.Add(a,_consts[47]))
if aK==0{goto j
}
aL= *(*int32)(unsafe.Add(a,_consts[48]))
aM= *_i32(a,uint32(l0)+12)
aN= *_i32(a,uint32(l0)+8)
if aL<aM+aN{goto j
}
aO= *(*int32)(unsafe.Add(a,_consts[49]))
R=aO
u:if R==0{goto d
}
if uint32(w)<=uint32(Q){goto d
}
E=0
k:ax=E
goto i
v:v= *_i32(a,uint32(b)+24)
if v==0{ax=b
goto i
}
N= *_i32(a,uint32(b)+28)
*_i32(a,uint32(N)+24)=v
*_i32(a,uint32(v)+28)=N
*_i32(a,uint32(b)+24)=0
O= *_i32(a,uint32(b)+20)
aH= *_i32(a,uint32(O)+44)
*_i32(a,uint32(O)+44)=aH-1
F=b
goto h
r:b=K
w:aG= *_i32(a,uint32(b)+8)
if aG==l1{goto v
}
L= *_i32(a,uint32(b)+16)
if L!=0{b=L
goto w
}
goto s
b:E=u
goto k
d:aQ= *_i32(a,uint32(l0)+52)
if uint32(aQ)<=uint32(P){goto x
}
y:S= *_i32(a,uint32(l0)+20)
if S==0{goto e
}
c= *_i32(a,uint32(o)+48)
aS=int32(*_u16(a,uint32(c)+14))
if aS!=0{goto e
}
aT= *_i32(a,uint32(l0)+28)
aU= *_i32(a,uint32(l0)+48)
if uint32(aU+1)<uint32(aT){goto z
}
A:e= *_i32(a,uint32(c)+20)
a1= *_i32(a,uint32(e)+56)
a2= *_i32(a,uint32(c)+8)
a3= *_i32(a,uint32(e)+52)
a4=base.I32_rem_u_s(a2,a3)
x=a1+a4<<2
B:U= *_i32(a,uint32(x))
V=U+16
if U!=c{x=V
goto B
}
a5= *_i32(a,uint32(V))
*_i32(a,uint32(x))=a5
W= *_i32(a,uint32(c)+28)
X= *_i32(a,uint32(c)+24)
*_i32(a,uint32(W)+24)=X
a6= *_i32(a,uint32(e)+48)
Y=1
*_i32(a,uint32(e)+48)=a6-Y
a7= *_i32(a,uint32(e)+44)
*_i32(a,uint32(e)+44)=a7-Y
*_i32(a,uint32(X)+28)=W
*_i32(a,uint32(c)+24)=0
a8= *_i32(a,uint32(e)+16)
a9= *_i32(a,uint32(l0)+16)
if a8==a9{goto C
}
Fn23955(m,c)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
e:Z= *_i32(a,uint32(l0)+60)
if Z!=0{j=Z
goto f
}
bb= *_i32(a,uint32(l0)+48)
if bb!=0{goto c
}
aa= *(*int32)(unsafe.Add(a,_consts[50]))
if aa==0{goto c
}
bc= *_i32(a,uint32(l0)+28)
if uint32(bc)<3{goto c
}
ab= *(*int32)(unsafe.Add(a,_consts[51]))
if ab!=0{goto D
}
p=aa
E:if 0<p{goto F
}
bQ=int64(*_i32(a,uint32(l0)+16))
G=bQ
H=0-base.I64_extend_i32_s(p)<<10
G:bR=int64(*_u32(a,uint32(l0)+28))
az=G*bR
if H<az{goto H
}
I=az
I:if I<G{goto l
}
g=Fn22859(m,I)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(l0)+64)=g
ac= *(*int32)(unsafe.Add(a,_consts[52]))
if ac!=0{goto J
}
K:if g==0{goto l
}
bh= *(*int32)(unsafe.Add(a,_consts[44]))
bi=m.T0[bh].(func(*base.Module,int32)int32)(m,g)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
ad= *_i32(a,uint32(l0)+60)
y= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(l0)+16)
r=base.I32_div_s(bi,q)
if r&1==0{goto L
}
h=g+y
*_i32(a,uint32(h)+28)=0
*_i32(a,uint32(h)+16)=ad
ae=1
*_i32(a,uint32(h)+12)=ae
*_i32(a,uint32(h))=g
*_i32(a,uint32(h)+4)=h+32
af=g+q
z=h
ag=r-ae
M:if r==1{j=z
goto f
}
s=af
ah=z
ai=ag
N:i=s+y
*_i32(a,uint32(i))=s
aj=32
*_i32(a,uint32(i+4))=i+aj
ak=0
*_i32(a,uint32(i+28))=ak
al=1
*_i32(a,uint32(i+12))=al
*_i32(a,uint32(i+16))=ah
A=s+q
f=A+y
*_i32(a,uint32(f))=A
*_i32(a,uint32(f)+4)=f+aj
*_i32(a,uint32(f)+28)=ak
*_i32(a,uint32(f)+16)=i
*_i32(a,uint32(f)+12)=al
am=ai-2
if am!=0{s=A+q
ah=f
ai=am
goto N
}
j=f
f:bk= *_i32(a,uint32(j)+16)
*_i32(a,uint32(l0)+60)=bk
*_i32(a,uint32(j)+16)=0
at=j
O:au= *_i32(a,uint32(l0)+4)
bE= *_i32(a,uint32(au))
*_i32(a,uint32(au))=bE+1
d=at
P: *_i32(a,uint32(d)+20)=l0
bH= *_i32(a,uint32(l0)+52)
bI=base.I32_rem_u_s(l1,bH)
av=bI<<2
bJ= *_i32(a,uint32(l0)+56)
bK= *_i32(a,uint32(av+bJ))
*_i32(a,uint32(d)+16)=bK
aw=0
*_i32(a,uint32(d)+24)=aw
bL= *_i32(a,uint32(d)+4)
*_i32(a,uint32(bL))=aw
*_i32(a,uint32(d)+8)=l1
bM= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=bM+1
bN= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(bN+av))=d
bO= *_i32(a,uint32(l0)+36)
if uint32(l1)<=uint32(bO){u=d
goto b
}
*_i32(a,uint32(l0)+36)=l1
u=d
goto b
j:aP= *(*int32)(unsafe.Add(a,_consts[53]))
R=aP
goto u
x:Fn23949(m,l0)
a=m.M
aR=m.ExcPending
if aR==0{goto y
}
a:return 0
C:bF= *_i32(a,uint32(o)+16)
bG= *_i32(a,uint32(e)+20)
*_i32(a,uint32(o)+16)=bF+(S-bG)
d=c
goto P
z:aV= *(*int32)(unsafe.Add(a,_consts[47]))
if aV==0{goto m
}
aW= *(*int32)(unsafe.Add(a,_consts[48]))
aX= *_i32(a,uint32(l0)+12)
aY= *_i32(a,uint32(l0)+8)
if aW<aX+aY{goto m
}
aZ= *(*int32)(unsafe.Add(a,_consts[49]))
T=aZ
Q:if T==0{goto e
}
goto A
m:a0= *(*int32)(unsafe.Add(a,_consts[53]))
T=a0
goto Q
c:if l2!=1{goto n
}
ao= *(*int32)(unsafe.Add(a,_consts[51]))
if ao==0{goto n
}
m.T0[ao].(func(*base.Module))(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
n:k= *_i32(a,uint32(l0)+16)
bm= *(*int32)(unsafe.Add(a,_consts[48]))
if bm<k{goto o
}
t= *(*int32)(unsafe.Add(a,_consts[54]))
if t==0{goto o
}
bn= *_i32(a,uint32(t))
*(*int32)(unsafe.Add(a,_consts[54]))=bn
bo=28167308
ap= *(*int32)(unsafe.Add(a,_consts[55]))
*(*int32)(unsafe.Add(a,_consts[55]))=ap-1
bp= *(*int32)(unsafe.Add(a,_consts[56]))
*(*int32)(unsafe.Add(a,_consts[49]))=base.B2i32(ap<=bp)
bq= *(*int32)(unsafe.Add(a,_consts[57]))
if uint32(bq)<uint32(k){goto R
}
S:br=28166852
bs= *(*int32)(unsafe.Add(a,_consts[58]))
B=bs+1
*(*int32)(unsafe.Add(a,_consts[58]))=B
bt= *(*int32)(unsafe.Add(a,_consts[59]))
if uint32(B)<=uint32(bt){goto T
}
*(*int32)(unsafe.Add(a,_consts[59]))=B
l=t
g:if l2!=1{goto p
}
aq= *(*int32)(unsafe.Add(a,_consts[52]))
if aq==0{goto p
}
m.T0[aq].(func(*base.Module))(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
p:ar=0
if l==ar{E=ar
goto k
}
bD= *_i32(a,uint32(l0)+8)
n=l+bD
as=0
*_i32(a,uint32(n)+28)=as
*_i32(a,uint32(n)+12)=as
*_i32(a,uint32(n))=l
*_i32(a,uint32(n)+4)=n+32
at=n
goto O
D:m.T0[ab].(func(*base.Module))(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *(*int32)(unsafe.Add(a,_consts[50]))
p=be
goto E
F:ay=int64(*_i32(a,uint32(l0)+16))
G=ay
H=ay*base.I64_extend_i32_u(p)
goto G
l:an= *_i32(a,uint32(l0)+60)
if an==0{goto c
}
j=an
goto f
H:I=H
goto I
J:m.T0[ac].(func(*base.Module))(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto K
L:af=g
z=ad
ag=r
goto M
o:C=Fn22859(m,base.I64_extend_i32_s(k))
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if C==0{l=0
goto g
}
bv= *(*int32)(unsafe.Add(a,_consts[44]))
bw=m.T0[bv].(func(*base.Module,int32)int32)(m,C)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *(*int32)(unsafe.Add(a,_consts[57]))
if uint32(by)<uint32(k){goto U
}
V:bz=28166856
bA= *(*int32)(unsafe.Add(a,_consts[60]))
D=bA+bw
*(*int32)(unsafe.Add(a,_consts[60]))=D
bB= *(*int32)(unsafe.Add(a,_consts[61]))
if uint32(bB)<uint32(D){goto W
}
X:l=C
goto g
R: *(*int32)(unsafe.Add(a,_consts[57]))=k
goto S
T:l=t
goto g
U: *(*int32)(unsafe.Add(a,_consts[57]))=k
goto V
W: *(*int32)(unsafe.Add(a,_consts[61]))=D
goto X
}
func Fn24615(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var aT,aU,aV,c,z,f,P,A,B,aW,aX,d,aY,Q,R,C int32
var S,aZ,a0,T,r,a1,a2,b,a3,a4,U,D,j,E,n,V int32
var F,W,X,s,t,Y,Z,a5,aa,a6,a7,i,a8,ab,G,H int32
var ac,a9,ba,bb,ad,ae,af,ag,bc,I,ah,bd,be,bf,bg,u int32
var ai,J,K,aj,bh,bi,bj,ak,al,am,an,bk,L,bl,bm,ao int32
var bn,ap,bo,v,bp,bq,br,bs,aq,bt,bu,ar,bv,bw,as,at int32
var N,bx,by,bz,bA,au,bB,bC,bD,bE,av,bF,bG,bH,aw,bI int32
var bJ,bK,bL,bM,w,bN,bO,bP,ax,bQ,bR,bS,bT,bU,bV,bW int32
var bX,bY,ay,x,y,az,aA,aB,aC,k,o,bZ,b0,aD,b1,b2 int32
var aE,b3,b4,h,b5,b6,b7,aF,b8,aG,b9,aH,ca,O,cb,p int32
var cc,cd,ce,cf,cg,aI,aJ,ch,aK,ci,cj,ck,cl,cm,cn,g int32
var co,cp,cq,aL,cr,aM,cs,aN,ct,aO,cu,l,cv,cw,aP,cx int32
var cy,cz,cA,cB,cC,cD,q,cE,cF,cG,cH,cI,aQ,aR,cJ,aS int32
var cK,cL,cM,cN,cO,cP,cQ,cR,cS,e int32
_,_,_=bT,cA,cP
aT=m.G0
aU=m.G4
if aT-aU<65536{goto u
}
aV=m.G0
c=aV-192
m.G0=c
z= *_i32(a,uint32(l7)+8)
f= -902
P= *_i32(a,uint32(l1)+4)
A=0
B=Fn25435(m,l0,base.I64_extend_i32_s(P))
a=m.M
if B==A{d=A
goto g
}
aW=int32(*_u8(a,uint32(B)+92))
if aW&2!=0{d=A
goto g
}
aX= *_i32(a,uint32(B)+44)
d=aX
g:if d==0{e=f
goto b
}
aY= *_i32(a,uint32(d))
if aY!= -1059136595{e=f
goto b
}
Q=z+104
R= *_i32(a,uint32(d)+4)
C=0
S= *_i32(a,uint32(Q))
if S==C{b=C
goto h
}
aZ= *_i32(a,uint32(Q)+8)
a0=base.I32_rem_u_s(R,aZ)
T=S+a0<<2
v:r= *_i32(a,uint32(T))
if r==0{b=C
goto h
}
a1= *_i32(a,uint32(r)+8)
if R!=a1{T=r
goto v
}
a2= *_i32(a,uint32(r)+4)
b=a2
h:if b==0{goto w
}
a4=int32(*_u8(a,uint32(l1)+8))
if a4==5{goto x
}
bG=int32(*_u8(a,uint32(b)+144))
if bG&32!=0{goto y
}
if l3!=7{goto i
}
bX= *_i32(a,uint32(l2))
bY= *_i32(a,uint32(l2+3))
if bX^1635021626|(bY^1937077345)!=0{goto i
}
ay=b+124
x=43
y= -1
if l5!=3{k=x
o=y
goto c
}
az=int32(*_u8(a,uint32(l4)))
if uint32((az-58)&255)<246{k=x
o=y
goto c
}
aA=int32(*_u8(a,uint32(l4)+1))
if uint32((aA-58)&255)<246{k=x
o=y
goto c
}
aB=int32(*_u8(a,uint32(l4)+2))
if uint32((aB-58)&255)<246{k=x
o=y
goto c
}
aC=10
k=0
o=(az*aC+aA)*aC+aB-5328
c: *_i32(a,uint32(ay))=o
if k!=0{goto z
}
b0= *_i32(a,uint32(ay))
*_i32(a,uint32(c)+48)=b0
aD=c+160
b1=Fn24725(m,aD,32,9718133,c+48)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
aE=Fn24549(m,d,aD,b1,16)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if aE!=0{goto A
}
h=z+88
b5= *_i32(a,uint32(h)+4)
if b5!=0{goto B
}
C: *_i32(a,uint32(h)+4)=0
aF=Fn25394(m,h,9614986,7)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if aF!=0{O=aF
goto j
}
aG=Fn25394(m,h,l4,l5)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if aG!=0{O=aG
goto j
}
aH=Fn25394(m,h,9836230,3)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if aH==0{goto D
}
O=aH
j:Fn24647(m,l7,d,b,O)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
e= -902
b:m.G0=c+192
return e
u:base.Wasm_trap_unreachable()
for{}
w:Fn24486(m,d,8783523,0)
a=m.M
a3=m.ExcPending
if a3==0{e=f
goto b
}
a:return 0
k:cP=Fn25526(m,l0,P,1)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[cR].(func(*base.Module,int32))(m,i)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
e=f
goto b
x:if l3!=10{goto l
}
U=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if U==0{goto E
}
D=8396815
j=l2
E=9
n=U
F:V=int32(*_u8(a,uint32(j)))
if n!=V{s=j
t=n
goto d
}
if V==0{s=j
t=n
goto d
}
if E==0{s=j
t=n
goto d
}
F=1
W=j+F
X=int32(*_u8(a,uint32(D)))
if X!=0{D=D+F
j=W
E=E-F
n=X
goto F
}
s=W
t=0
d:Y=s
Z=t
G:a5=int32(*_u8(a,uint32(Y)))
if Z-a5!=0{goto l
}
aa= *_i32(a,uint32(d)+1580)
a6= *_i32(a,uint32(aa)+4)
a7=int32(*_u16(a,uint32(aa)+20))
*_i32(a,uint32(c)+20)=a7
*_i32(a,uint32(c)+16)=a6
i=Fn24729(m,9094969,c+16)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if i==0{e=f
goto b
}
if i==0{goto m
}
if l4==0{goto m
}
ab=int32(*_u8(a,uint32(i)))
if ab!=0{goto H
}
ag=l4
I:bc=int32(*_u8(a,uint32(ag)))
I=base.B2i32(bc==0)
n:if I==0{goto J
}
K:bl= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[bl].(func(*base.Module,int32))(m,i)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
l:ao= *_i32(a,uint32(b)+112)
if ao==0{goto L
}
v= *_i32(a,uint32(b)+116)
bp= *_i32(a,uint32(b)+120)
if v!=bp{goto o
}
if 1001<=uint32(v){goto M
}
*_i32(a,uint32(b)+120)=v<<1
bs= *(*int32)(unsafe.Add(a,_consts[64]))
aq=m.T0[bs].(func(*base.Module,int32,int32)int32)(m,ao,v<<3)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if aq==0{goto N
}
*_i32(a,uint32(b)+112)=aq
o: *_i32(a,uint32(c)+4)=l4
*_i32(a,uint32(c))=l2
ar=Fn24729(m,8608505,c)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if ar==0{goto O
}
av= *_i32(a,uint32(b)+116)
*_i32(a,uint32(b)+116)=av+1
bF= *_i32(a,uint32(b)+112)
*_i32(a,uint32(bF+av<<2))=ar
e=0
goto b
E:Y=l2
Z=0
goto G
m:I=base.B2i32(i|l4==0)
goto n
H:G=i+1
H=l4
ac=ab
P:a9=int32(*_u8(a,uint32(ac)+uint32(_consts[65])))
ba=int32(*_u8(a,uint32(H)))
bb=int32(*_u8(a,uint32(ba)+uint32(_consts[65])))
if a9!=bb{goto Q
}
ad=1
ae=H+ad
af=int32(*_u8(a,uint32(G)))
if af!=0{G=G+ad
H=ae
ac=af
goto P
}
ag=ae
goto I
Q:I=0
goto n
J:ah= *_i32(a,uint32(d)+1580)
bd=int32(*_u16(a,uint32(ah)+20))
be= *_i32(a,uint32(l7)+12)
bf= *_i32(a,uint32(be)+40)
bg=int32(*_u16(a,uint32(bf)+28))
if bd!=bg{goto k
}
u= *_i32(a,uint32(ah)+4)
if u==0{goto p
}
if l4==0{goto p
}
ai=int32(*_u8(a,uint32(u)))
if ai!=0{goto R
}
an=l4
S:bk=int32(*_u8(a,uint32(an)))
L=base.B2i32(bk==0)
q:if L==0{goto k
}
goto K
p:L=base.B2i32(u|l4==0)
goto q
R:J=u+1
K=l4
aj=ai
T:bh=int32(*_u8(a,uint32(aj)+uint32(_consts[65])))
bi=int32(*_u8(a,uint32(K)))
bj=int32(*_u8(a,uint32(bi)+uint32(_consts[65])))
if bh!=bj{goto U
}
ak=1
al=K+ak
am=int32(*_u8(a,uint32(J)))
if am!=0{J=J+ak
K=al
aj=am
goto T
}
an=al
goto S
U:L=0
goto q
L: *_i32(a,uint32(b)+120)=10
bn= *(*int32)(unsafe.Add(a,_consts[66]))
ap=m.T0[bn].(func(*base.Module,int32)int32)(m,40)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(b)+112)=ap
if ap==0{e=f
goto b
}
*_i32(a,uint32(b)+116)=0
goto o
M:Fn24486(m,d,8557390,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn24646(m,b)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
e=f
goto b
N:Fn24646(m,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
e=f
goto b
O:bw= *_i32(a,uint32(b)+116)
if bw!=0{goto V
}
W:bC= *_i32(a,uint32(b)+112)
bD= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[bD].(func(*base.Module,int32))(m,bC)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i64(a,uint32(b)+112)=0
e=f
goto b
V:as=0
at=as
N=as
X:bx= *_i32(a,uint32(b)+112)
by= *_i32(a,uint32(bx+N))
bz= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[bz].(func(*base.Module,int32))(m,by)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
au=at+1
bB= *_i32(a,uint32(b)+116)
if uint32(au)<uint32(bB){at=au
N=N+4
goto X
}
goto W
y:bH=int32(*_u8(a,uint32(d)+1075))
if bH&64==0{goto e
}
aw= *_i32(a,uint32(d)+2064)
if aw!=0{goto Y
}
Z:bJ= *_i32(a,uint32(l7))
bK= *_i32(a,uint32(bJ)+8)
if bK<=0{goto e
}
bL= *_i32(a,uint32(b)+140)
*_i32(a,uint32(c+144))=l4
*_i32(a,uint32(c)+140)=l5
*_i32(a,uint32(c)+136)=l2
*_i32(a,uint32(c)+132)=l3
*_i32(a,uint32(c)+128)=bL
Fn24491(m,d,l7,8604936,c+128)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
e:w=Fn24507(m,b+72,l2,l3,l4,l5)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if w==0{goto aa
}
bO= *_i32(a,uint32(l7)+8)
if uint32(w)<=101{goto ab
}
ax=8646096
ac: *_i32(a,uint32(c)+116)=ax
*_i32(a,uint32(c)+112)=w
Fn24486(m,d,9519842,c+112)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(bO))
bS= *_i32(a,uint32(b)+140)
bT=Fn25526(m,bR,bS,5)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=int32(*_u8(a,uint32(b)+144))
bW=bV|6
*_u8(a,uint32(b)+144)=uint8(bW)
e=f
goto b
Y:bI= *_i32(a,uint32(aw)+4)
if bI<=0{goto e
}
goto Z
aa:e=0
goto b
ab:bP= *_i32(a,uint32(w<<2)+uint32(_consts[67]))
ax=bP
goto ac
i:g=z+88
co= *_i32(a,uint32(g)+4)
if co!=0{goto ad
}
ae: *_i32(a,uint32(g)+4)=0
aL=Fn25394(m,g,l2,l3)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if aL!=0{l=aL
goto f
}
aM=Fn25394(m,g,9614983,2)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if aM!=0{l=aM
goto f
}
aN=Fn25394(m,g,l4,l5)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if aN!=0{l=aN
goto f
}
aO=Fn25394(m,g,9836296,2)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if aO==0{goto af
}
l=aO
f:cv= *_i32(a,uint32(l7)+8)
if uint32(l)<=101{goto ag
}
aP=8646096
ah: *_i32(a,uint32(c)+100)=aP
*_i32(a,uint32(c)+96)=l
Fn24486(m,d,9519842,c+96)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy= *_i32(a,uint32(cv))
cz= *_i32(a,uint32(b)+140)
cA=Fn25526(m,cy,cz,5)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC=int32(*_u8(a,uint32(b)+144))
cD=cC|6
*_u8(a,uint32(b)+144)=uint8(cD)
e=f
goto b
z:Fn24647(m,l7,d,b,k)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
e= -902
goto b
A:Fn24647(m,l7,d,b,aE)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
e= -902
goto b
B:b6= *_i32(a,uint32(h))
b7=0
*_u8(a,uint32(b6))=uint8(b7)
goto C
D:p=0
cc= *_i32(a,uint32(h))
cd= *_i32(a,uint32(h)+4)
Fn24644(m,l7,d,b,cc,cd,p)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf= *_i32(a,uint32(l7)+8)
cg= *_i32(a,uint32(cf)+4)
if d!=cg{goto ai
}
aj:ch=int32(*_u8(a,uint32(d)+1075))
if ch&64==0{e=p
goto b
}
aK= *_i32(a,uint32(d)+2064)
if aK!=0{goto ak
}
al:cj= *_i32(a,uint32(l7))
ck= *_i32(a,uint32(cj)+8)
if ck<=0{e=p
goto b
}
cl= *_i32(a,uint32(b)+140)
cm= *_i32(a,uint32(b)+124)
*_i32(a,uint32(c)+36)=cm
*_i32(a,uint32(c)+32)=cl
Fn24491(m,d,l7,9091182,c+32)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
e=p
goto b
ai:aI= *_i32(a,uint32(d)+20)
if aI==0{goto r
}
aJ= *_i32(a,uint32(d)+4)
if aJ== -1{goto r
}
Fn25155(m,aI+48,aJ)
a=m.M
r:goto aj
ak:ci= *_i32(a,uint32(aK)+4)
if ci<=0{e=p
goto b
}
goto al
ad:cp= *_i32(a,uint32(g))
cq=0
*_u8(a,uint32(cp))=uint8(cq)
goto ae
af:q=0
cE= *_i32(a,uint32(g))
cF= *_i32(a,uint32(g)+4)
Fn24644(m,l7,d,b,cE,cF,q)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH= *_i32(a,uint32(l7)+8)
cI= *_i32(a,uint32(cH)+4)
if d!=cI{goto am
}
an:cJ=int32(*_u8(a,uint32(d)+1075))
if cJ&64==0{e=q
goto b
}
aS= *_i32(a,uint32(d)+2064)
if aS!=0{goto ao
}
s:cL= *_i32(a,uint32(l7))
cM= *_i32(a,uint32(cL)+8)
if cM<=0{e=q
goto b
}
cN= *_i32(a,uint32(b)+140)
*_i32(a,uint32(c+80))=l4
*_i32(a,uint32(c)+76)=l5
*_i32(a,uint32(c)+72)=l2
*_i32(a,uint32(c)+68)=l3
*_i32(a,uint32(c)+64)=cN
Fn24491(m,d,l7,8604961,c- -64)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
e=q
goto b
ag:cw= *_i32(a,uint32(l<<2)+uint32(_consts[67]))
aP=cw
goto ah
am:aQ= *_i32(a,uint32(d)+20)
if aQ==0{goto t
}
aR= *_i32(a,uint32(d)+4)
if aR== -1{goto t
}
Fn25155(m,aQ+48,aR)
a=m.M
t:goto an
ao:cK= *_i32(a,uint32(aS)+4)
if cK<=0{e=q
goto b
}
goto s
goto s
}
func Fn24787(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aN,b,L,aO,aP,aQ,e,aR,aS,aT,aU,N,aV,aW,aX,O int32
var q,P,aY,aZ,a0,a1,a2,x,Q,a3,a4,R,a5,y,S,T int32
var U,a6,V,a7,W,a8,X,a9,z,ba,bb,bc,f,bd,Y,be int32
var bf,bg,bh,bi,bj,bk,bl,Z,bm,bn,bo,bp,bq,br,aa,bs int32
var ab,k,bt,ac,ad,bu,bv,bw,bx,by,bz,ae,bA,af,bB,r int32
var n,bC,o,s,ag,A,B,ah,ai,aj,C,ak,D,E,al,bD int32
var bE,bF,am,an,bG,bH,F,G,ao,ap,aq,ar,t,bI,bJ,as int32
var l,bK,bL,bM,bN,bO,bP,at,bQ,bR,H,d,au,bS,bT,u int32
var v,av,I,J,aw,bU,bV,bW,ax,ay,az,aA,bX,K,bY,bZ int32
var b0,aB,b1,b2,b3,aC,b4,b5,b6,b7,b8,b9,ca,cb,aD,cc int32
var aE,cd,aF,ce,cf,cg,ch,ci,cj,ck,cl,aG,cm,aH,cn,co int32
var g,cp,aI,w,aJ,aK,c,cq,p,aL,cr,h,cs,ct,cu,cv int32
var cw,cx,aM,cy,cz,i int32
var j int64
_,_=a1,bb
aN=m.G0
b=aN-176
m.G0=b
L=int32(*_u8(a,uint32(l1)+20))
if L&1!=0{goto u
}
v:aQ=L&254
*_u8(a,uint32(l1)+20)=uint8(aQ)
e=Fn37934(m,l4,8685424)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(l1)+4)
if aS!=0{goto w
}
x: *_i32(a,uint32(l1)+4)=0
N=3
if e==0{f=N
goto h
}
aV= *_i32(a,uint32(e)+68)
if aV<0{goto y
}
aX=Fn37920(m,e)
a=m.M
O= *_i32(a,uint32(e)+56)
if aX==0{q=O
goto i
}
Fn37921(m,e)
a=m.M
q=O
i:if q<0{goto z
}
P=q
A:aY=Fn14066(m,P,b+32)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY== -1{goto j
}
a0= *_i32(a,uint32(b)+56)
if a0&61440!=16384{goto j
}
a1=Fn37923(m,e)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
f=N
h:if l0==0{i=f
goto c
}
bd=int32(*_u8(a,uint32(l0)+1075))
if bd&64==0{i=f
goto c
}
Y= *_i32(a,uint32(l0)+2064)
if Y!=0{goto B
}
bg= *(*int32)(unsafe.Add(a,_consts[68]))
if bg<=0{i=f
goto c
}
C: *_i32(a,uint32(b))=l4
Fn24494(m,l0,9570493,b)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
i=f
c:m.G0=b+176
return i
k:aa= *_i32(a,uint32(l1))
Fn24664(m,l5)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
ab=0
*_i32(a,uint32(b)+88)=ab
j=0
*_i64(a,uint32(b)+80)=j
*_i64(a,uint32(b)+72)=j
*_i64(a,uint32(b)+64)=j
*_i64(a,uint32(b)+56)=j
*_i64(a,uint32(b)+48)=j
*_i64(a,uint32(b)+40)=j
*_i64(a,uint32(b)+32)=j
k=b+44
*_i32(a,uint32(k)+12)=4096
*_i32(a,uint32(k)+8)=ab
*_i64(a,uint32(k))=j
*_i32(a,uint32(b)+40)=aa
*_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(b)+68)=l2
*_i32(a,uint32(b)+36)=aa
if l3!=0{goto D
}
ad=0
E: *_i32(a,uint32(b)+72)=ad
bu= *_i32(a,uint32(b)+76)
bv= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[bv].(func(*base.Module,int32))(m,bu)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
*_i32(a,uint32(b)+76)=0
bx= *_i32(a,uint32(b)+80)
by= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[by].(func(*base.Module,int32))(m,bx)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
ae=0
*_u8(a,uint32(b)+88)=uint8(ae)
*_i32(a,uint32(b)+80)=ae
bA=int32(*_u8(a,uint32(b)+89))
if bA!=0{goto l
}
F:af=Fn24788(m,b+32,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if af!=0{h=af
goto d
}
r= *_i32(a,uint32(b)+60)
if 7<uint32(r){H=r
goto m
}
if int32(1)<<(uint(r)%32)&141==0{H=r
goto m
}
n=0
bC=int32(*_u8(a,uint32(b)+88))
if bC&1==n{l=n
goto e
}
o= *_i32(a,uint32(b)+76)
if o!=0{goto G
}
am= *_i32(a,uint32(b)+80)
if am==0{goto H
}
bH=1
*_u8(a,uint32(b)+89)=uint8(bH)
F=am
G=0
n:ao= *_i32(a,uint32(b)+72)
if ao!=0{goto I
}
ap=G
J:aq=ap
ar=F
K:t=0
bI=Fn24663(m,aq,ar,t,t,t,3,b+84)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI!=0{goto L
}
as=t
M:l=as
e:bK= *_i32(a,uint32(b)+76)
bL= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[bL].(func(*base.Module,int32))(m,bK)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(b)+76)=0
bN= *_i32(a,uint32(b)+80)
bO= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[bO].(func(*base.Module,int32))(m,bN)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
at=0
*_u8(a,uint32(b)+88)=uint8(at)
*_i32(a,uint32(b)+80)=at
if l!=0{p=l
goto f
}
bQ=int32(*_u8(a,uint32(b)+89))
if bQ&1!=0{p=l
goto f
}
bR= *_i32(a,uint32(b)+60)
H=bR
m:d=0
switch H{case 0:goto l
default:c=d
case 2:goto N
case 3:goto O
case 4:goto P
case 5:goto Q
case 6:goto R
case 7:goto S
}
b:if c!=0{p=c
goto f
}
cq=int32(*_u8(a,uint32(b)+89))
if cq&1==0{goto F
}
p=c
f:if p!=0{h=p
goto d
}
l:aL= *_i32(a,uint32(b)+84)
if aL==0{goto T
}
Fn24666(m,l5,aL)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
h=0
d:cs= *_i32(a,uint32(b)+76)
ct= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[ct].(func(*base.Module,int32))(m,cs)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
*_i32(a,uint32(b)+76)=0
cv= *_i32(a,uint32(b)+80)
cw= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[cw].(func(*base.Module,int32))(m,cv)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
aM=0
*_u8(a,uint32(b)+88)=uint8(aM)
*_i32(a,uint32(b)+80)=aM
*_i64(a,uint32(b)+68)=0
Fn24664(m,b+84)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
*_i32(a,uint32(b)+40)=0
*_i64(a,uint32(b)+32)=0
Fn25153(m,k)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
i=h
goto c
u:aO= *_i32(a,uint32(l1)+16)
aP=Fn37990(m,l4,aO)
a=m.M
if aP==0{goto k
}
goto v
a:return 0
w:aT= *_i32(a,uint32(l1))
aU=0
*_u8(a,uint32(aT))=uint8(aU)
goto x
U:bi= *_i32(a,uint32(l1)+16)
bj= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[bj].(func(*base.Module,int32))(m,bi)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *(*int32)(unsafe.Add(a,_consts[69]))
Z=m.T0[bl].(func(*base.Module,int32)int32)(m,l4)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(l1)+16)=Z
if Z==0{goto V
}
bq=int32(*_u8(a,uint32(l1)+20))
br=bq|1
*_u8(a,uint32(l1)+20)=uint8(br)
goto k
j:x=b+12
*_i32(a,uint32(x)+12)=16384
*_i32(a,uint32(x)+8)=0
*_i64(a,uint32(x))=0
W:Q=Fn24430(m,b+12,e,b+31)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if Q==0{goto X
}
W=Q
Y:Fn25153(m,l1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if W==27{goto Z
}
X=2
aa:z=X
ab:Fn25153(m,b+12)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=Fn37923(m,e)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if z==0{goto U
}
f=z
goto h
y:aW= *_i32(a,uint32(e)+56)
q=aW
goto i
z: *(*int32)(unsafe.Add(a,_consts[14]))=8
P= -1
goto A
ac:z=0
goto ab
o:a9=int32(*_u8(a,uint32(b)+31))
if a9!=1{goto W
}
goto ac
X:a4= *_i32(a,uint32(b+12))
*_i32(a,uint32(b)+8)=a4
R=b+8
a5= *_i32(a,uint32(R))
y=a5
ad:S=int32(*_u8(a,uint32(y)))
if base.B2i32(S!=32)&base.B2i32(S!=9)==0{goto ae
}
U= *_i32(a,uint32(b)+8)
a6=int32(*_u8(a,uint32(U)))
if a6==35{goto o
}
V=Fn25395(m,l1,U)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if V==0{goto o
}
W=V
goto Y
ae:T=y+1
*_i32(a,uint32(R))=T
y=T
goto ad
Z:X=4
goto aa
B:be= *_i32(a,uint32(Y)+4)
if be<=0{i=f
goto c
}
bf= *(*int32)(unsafe.Add(a,_consts[68]))
if 0<bf{goto C
}
i=f
goto c
V:bn= *_i32(a,uint32(l1)+4)
if bn!=0{goto af
}
ag: *_i32(a,uint32(l1)+4)=0
i=4
goto c
af:bo= *_i32(a,uint32(l1))
bp=0
*_u8(a,uint32(bo))=uint8(bp)
goto ag
D:bt=int32(*_u8(a,uint32(l3)))
if bt!=0{goto ah
}
ac=0
ai:ad=ac
goto E
ah:ac=l3
goto ai
G:s= *_i32(a,uint32(b)+72)
if s==0{bE=1
*_u8(a,uint32(b)+89)=uint8(bE)
bF= *_i32(a,uint32(b)+80)
aq=o
ar=bF
goto K
}
ag=0
if s==ag{goto p
}
if o==0{goto p
}
A=s
B=o
ah=ag
aj:ai=int32(*_u8(a,uint32(B)))
aj=int32(*_u8(a,uint32(A)))
C=ah|base.I32_extend8_s(ai^aj)
if aj==0{D=C
goto q
}
ak=1
if ai!=0{A=A+ak
B=B+ak
ah=C
goto aj
}
D=C
q:if D!=0{l=n
goto e
}
E= *_i32(a,uint32(b)+80)
al=0
*_u8(a,uint32(b)+89)=uint8(base.B2i32(E!=al))
if E==al{l=n
goto e
}
bD= *_i32(a,uint32(b)+76)
F=E
G=bD
goto n
p:D=base.B2i32(s|o!=0)
goto q
H:an=0
bG=int32(*_u8(a,uint32(b)+89))
if bG!=0{F=an
G=an
goto n
}
l=n
goto e
I:ap=ao
goto J
L:as=4
goto M
S:co= *_i32(a,uint32(b)+40)
g=co
g:cp=int32(*_u8(a,uint32(g)))
switch cp{case 0:aK=g
goto r
default:case 10:goto ak
case 13:goto al
}
g=g+1
goto g
R:aF=Fn24788(m,b+32,1)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if aF!=0{h=aF
goto d
}
cf= *_i32(a,uint32(b)+60)
if cf==1{goto am
}
cn=1
*_u8(a,uint32(b)+64)=uint8(cn)
c=d
goto b
Q:aC=Fn24788(m,b+32,1)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if aC!=0{h=aC
goto d
}
b5= *_i32(a,uint32(b)+60)
if b5==1{goto an
}
cd=1
*_u8(a,uint32(b)+64)=uint8(cd)
c=d
goto b
P:aB=Fn24788(m,b+32,1)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if aB!=0{h=aB
goto d
}
b2= *_i32(a,uint32(b)+60)
if b2==1{c=d
goto b
}
b3=1
*_u8(a,uint32(b)+64)=uint8(b3)
c=d
goto b
O:b0=1
*_u8(a,uint32(b)+88)=uint8(b0)
c=d
goto b
N:au=Fn24788(m,b+32,1)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if au!=0{h=au
goto d
}
bT= *_i32(a,uint32(b)+60)
if bT!=1{bY=1
*_u8(a,uint32(b)+64)=uint8(bY)
bZ=0
*_u8(a,uint32(b)+88)=uint8(bZ)
c=d
goto b
}
u= *_i32(a,uint32(b)+68)
v= *_i32(a,uint32(k))
if u==0{goto s
}
if v==0{goto s
}
av=int32(*_u8(a,uint32(u)))
if av!=0{goto ao
}
aA=v
ap:bX=int32(*_u8(a,uint32(aA)))
K=base.B2i32(bX==0)
t: *_u8(a,uint32(b)+88)=uint8(base.B2i32(K!=0))
c=d
goto b
s:K=base.B2i32(u|v==0)
goto t
ao:I=u+1
J=v
aw=av
aq:bU=int32(*_u8(a,uint32(aw)+uint32(_consts[65])))
bV=int32(*_u8(a,uint32(J)))
bW=int32(*_u8(a,uint32(bV)+uint32(_consts[65])))
if bU!=bW{goto ar
}
ax=1
ay=J+ax
az=int32(*_u8(a,uint32(I)))
if az!=0{I=I+ax
J=ay
aw=az
goto aq
}
aA=ay
goto ap
ar:K=0
goto t
an:b6=int32(*_u8(a,uint32(b)+88))
if b6&1==0{c=d
goto b
}
b7= *_i32(a,uint32(b)+76)
b8= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[b8].(func(*base.Module,int32))(m,b7)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *_i32(a,uint32(k))
cb= *(*int32)(unsafe.Add(a,_consts[69]))
aD=m.T0[cb].(func(*base.Module,int32)int32)(m,ca)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(b)+76)=aD
if aD!=0{goto as
}
aE=4
at:c=aE
goto b
as:aE=0
goto at
am:cg=int32(*_u8(a,uint32(b)+88))
if cg&1==0{c=d
goto b
}
ch= *_i32(a,uint32(b)+80)
ci= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[ci].(func(*base.Module,int32))(m,ch)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *_i32(a,uint32(k))
cl= *(*int32)(unsafe.Add(a,_consts[69]))
aG=m.T0[cl].(func(*base.Module,int32)int32)(m,ck)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
*_i32(a,uint32(b)+80)=aG
if aG!=0{goto au
}
aH=4
av:c=aH
goto b
au:aH=0
goto av
r: *_i32(a,uint32(b)+40)=aK
c=d
goto b
ak:aI=g
aw:w=aI+1
aJ=int32(*_u8(a,uint32(w)))
if aJ==13{aI=w
goto aw
}
if aJ!=10{g=w
goto g
}
aK=w
goto r
al:g=g+1
goto g
T:h=1
goto d
}
func Fn25216(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aY,aZ,a0,c,Z,a1,aa,a2,a3,a4,a5,a6,A,a7,a8,a9 int32
var ba,bb,i,bc,bd,n,be,bf,ab,bg,bh,B,bi,bj,ac,bk int32
var f,C,bl,bm,ad,bn,bo,s,bp,bq,ae,br,o,D,af,E int32
var ag,F,bs,bt,ah,G,bu,bv,ai,aj,ak,t,al,bw,bx,am int32
var an,ao,by,u,H,ap,I,J,aq,ar,p,bz,b,j,as,at int32
var v,au,bA,bB,av,aw,ax,bC,K,bD,L,N,bE,bF,ay,bG int32
var bH,bI,az,O,bJ,k,P,Q,aA,bK,aB,R,bL,aC,bM,aD int32
var bN,bO,bP,bQ,bR,bS,bT,aE,bU,l,bV,aF,bW,w,S,aG int32
var T,U,aH,aI,q,bX,bY,bZ,h,aJ,V,W,b0,b1,b2,b3 int32
var b4,b5,b6,b7,X,aK,b8,aL,aM,x,b9,ca,y,cb,cc,cd int32
var g,aN,r,ce,aO,cf,cg,ch,aP,aQ,z,aR,ci,cj,aS,aT int32
var aU,ck,cl,cm,aV,cn,co,cp,cq,cr,cs,ct,cu,cv,d,aW int32
var e int32
var Y,aX,cw int64
aY=m.G0
aZ=m.G4
if aY-aZ<65536{goto q
}
a0=m.G0
c=a0-80
m.G0=c
Z= *_i32(a,uint32(l1)+8)
if l0==0{goto d
}
a1=int32(*_u8(a,uint32(l0)+1075))
if a1&64==0{goto d
}
aa= *_i32(a,uint32(l0)+2064)
if aa!=0{goto r
}
a4= *(*int32)(unsafe.Add(a,_consts[70]))
if a4<=0{goto d
}
s: *_i32(a,uint32(c)+52)=l2
*_i32(a,uint32(c)+48)=l4
Fn24496(m,l0,9534137,c+48)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
d:if l2&1!=0{goto t
}
u:A= *_i32(a,uint32(l1)+4)
if A==0{goto v
}
a7= *_i32(a,uint32(A))
a8= *_i32(a,uint32(a7)+16)
a9=m.T0[a8].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,A,l2,l3,l4)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
e=a9
b:m.G0=c+80
return e
q:base.Wasm_trap_unreachable()
for{}
r:a2= *_i32(a,uint32(aa)+4)
if a2<=0{goto d
}
a3= *(*int32)(unsafe.Add(a,_consts[70]))
if 0<a3{goto s
}
goto d
a:return 0
w:bb= *_i32(a,uint32(l0)+16)
i=Fn25192(m,bb,8746137)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if i==0{goto x
}
if l4==0{goto m
}
n=Fn24281(m,Z+16,l3,l4,c- -64)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if n==0{goto m
}
bf=int32(*_u8(a,uint32(l0)+1075))
if bf&64==0{e=n
goto b
}
ab= *_i32(a,uint32(l0)+2064)
if ab!=0{goto y
}
z: *_i32(a,uint32(c)+32)=n
Fn24489(m,l0,9098030,c+32)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
e=n
goto b
t:a6=int32(*_u8(a,uint32(l0)+1078))
if a6&128==0{goto w
}
goto u
v:e=23
goto b
x:Fn24486(m,l0,8669143,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
e=2
goto b
m:B= *_i32(a,uint32(l1)+4)
if B==0{goto A
}
bi= *_i32(a,uint32(B))
bj= *_i32(a,uint32(bi)+20)
ac=m.T0[bj].(func(*base.Module,int32,int32)int32)(m,l0,B)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if ac!=0{e=ac
goto b
}
f=Z+16
C= *_i32(a,uint32(f))
if C==0{goto B
}
bl= *_i32(a,uint32(C)+8)
bm= *_i32(a,uint32(C)+12)
ad=base.B2i32(uint32(bm)<=uint32(bl))
C:if ad!=0{goto n
}
D:bn=int32(*_u8(a,uint32(l0)+204))
if bn&1!=0{goto n
}
*_i32(a,uint32(c)+68)=i
*_i32(a,uint32(c)+64)=l0
*_i32(a,uint32(c)+76)=l2
bo= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(c)+72)=bo
s=Fn25209(m,i+8,l0,f,c- -64)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if s!=0{goto E
}
F= *_i32(a,uint32(f))
if F==0{goto F
}
bs= *_i32(a,uint32(F)+8)
bt= *_i32(a,uint32(F)+12)
ah=base.B2i32(uint32(bt)<=uint32(bs))
G:if ah==0{goto D
}
n:if l2&128==0{goto k
}
G= *_i32(a,uint32(f))
if G==0{goto H
}
bu= *_i32(a,uint32(G)+8)
bv= *_i32(a,uint32(G)+12)
ai=base.B2i32(uint32(bv)<=uint32(bu))
I:if ai!=0{goto k
}
aj=0
ak= *_i32(a,uint32(f))
if ak==aj{goto J
}
t=ak
al=aj
K:bw= *_i32(a,uint32(t)+12)
bx= *_i32(a,uint32(t)+8)
am=bw+al-bx
an= *_i32(a,uint32(t))
if an!=0{t=an
al=am
goto K
}
ao=am
L: *_i32(a,uint32(c))=ao
Fn24486(m,l0,8852770,c)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
e=56
goto b
y:bg= *_i32(a,uint32(ab)+4)
if bg<=0{e=n
goto b
}
goto z
A:e=23
goto b
k:u=0
if l0==u{p=u
goto f
}
H= *_i32(a,uint32(l0)+20)
if H==0{p=u
goto f
}
ap=int32(*_u16(a,uint32(H)+84))
if ap==0{p=u
goto f
}
I=H+86
J=ap-1
M:aq=int32(*_u16(a,uint32(I)))
ar=base.B2i32(16383<uint32(aq))
if 16383<uint32(aq){p=ar
goto f
}
if J!=0{I=I+2
J=J-1
goto M
}
p=ar
f:bz=m.G0
b=bz-48
m.G0=b
j=i+128
as=0
at= *_i32(a,uint32(j))
if at==as{goto N
}
v=at
au=as
O:bA= *_i32(a,uint32(v)+12)
bB= *_i32(a,uint32(v)+8)
av=bA+au-bB
aw= *_i32(a,uint32(v))
if aw!=0{v=aw
au=av
goto O
}
ax=av
P:bC= *_i32(a,uint32(i)+152)
if uint32(bC)<=uint32(ax){goto o
}
K=Fn25211(m,l0,i)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if K==81{goto o
}
if K!=0{d=K
goto c
}
o:L=0
N= *_i32(a,uint32(j))
if N==L{goto Q
}
bE= *_i32(a,uint32(N)+8)
bF= *_i32(a,uint32(N)+12)
ay=base.B2i32(uint32(bF)<=uint32(bE))
R:if ay!=0{d=L
goto c
}
bG=Fn24285(m,j,b+44,b+40)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG!=0{goto p
}
S:d=L
c:m.G0=b+48
if d!=81{goto T
}
aW=0
U:e=aW
goto b
B:ad=1
goto C
E:if s==81{goto k
}
*_i32(a,uint32(c)+16)=s
Fn24486(m,l0,9097654,c+16)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
ae= *_i32(a,uint32(f))
if ae!=0{goto V
}
W: *_i32(a,uint32(f)+4)=0
e=s
goto b
V:br= *_i32(a,uint32(f)+8)
D=ae
E=br
o=D
af=E
X:ag= *_i32(a,uint32(o))
*_i32(a,uint32(o))=af
if ag!=0{D=ag
E=o
o=D
af=E
goto X
}
*_i32(a,uint32(f)+8)=o
*_i32(a,uint32(f))=0
goto W
F:ah=1
goto G
H:ai=1
goto I
J:ao=0
goto L
N:ax=0
goto P
Q:ay=1
goto R
p:if p!=0{goto Y
}
bW=int32(*_u8(a,uint32(l0)+1072))
if bW&1==0{goto Z
}
aa:bX= *_i32(a,uint32(b)+44)
bY= *_i32(a,uint32(b)+40)
bZ=m.G0
h=bZ-16
m.G0=h
aJ=b+36
V=0
*_i32(a,uint32(aJ))=V
*_i32(a,uint32(h)+12)=V
if l0==V{goto ab
}
W=1
b0=int32(*_u8(a,uint32(l0)+1072))
if b0&W==0{goto ac
}
b2=Fn24400(m,l0,h+12)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2== -1{goto ad
}
b5= *_i32(a,uint32(l0)+16)
if b5==0{goto ae
}
af:X=0
aK=Fn24341(m,l0,X,bX,bY,X,aJ)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if aK!=0{goto ag
}
aL=X
ah:if aK==81{goto ai
}
aM=aL
aj:x=aM
l:m.G0=h+16
g=x
g:if g==0{goto ak
}
aN=81
if g!=aN{goto al
}
if l0==0{d=aN
goto c
}
am:r=81
ce=int32(*_u8(a,uint32(l0)+1075))
if ce&64==0{d=r
goto c
}
aO= *_i32(a,uint32(l0)+2064)
if aO!=0{goto an
}
ch= *(*int32)(unsafe.Add(a,_consts[71]))
if ch<=0{d=r
goto c
}
ao:aP=0
aQ= *_i32(a,uint32(j))
if aQ==aP{goto ap
}
z=aQ
aR=aP
aq:ci= *_i32(a,uint32(z)+12)
cj= *_i32(a,uint32(z)+8)
aS=ci+aR-cj
aT= *_i32(a,uint32(z))
if aT!=0{z=aT
aR=aS
goto aq
}
aU=aS
ar: *_i32(a,uint32(b)+16)=aU
Fn24502(m,l0,8670600,b+16)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
d=r
goto c
ak:if l0==0{goto e
}
cm=int32(*_u8(a,uint32(l0)+1075))
if cm&64==0{goto e
}
aV= *_i32(a,uint32(l0)+2064)
if aV!=0{goto as
}
cp= *(*int32)(unsafe.Add(a,_consts[71]))
if cp<=0{goto e
}
at:cq= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+32)=cq
Fn24502(m,l0,8581617,b+32)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
e:cs= *_i32(a,uint32(b)+36)
Fn24286(m,j,cs)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu=Fn24285(m,j,b+44,b+40)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if cu!=0{goto p
}
goto S
al: *_i32(a,uint32(b))=g
Fn24486(m,l0,9097535,b)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
d=g
goto c
Y:bI= *_i32(a,uint32(b)+44)
az= *_i32(a,uint32(b)+40)
O=0
bJ=m.G0
k=bJ-16
m.G0=k
if l0==O{l=O
goto h
}
if az==0{l=O
goto h
}
P=az
Q=bI
au:aA=Fn25145(m,l0,Q,P,0,k+12)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if aA!=0{l=aA
goto h
}
aB= *_i32(a,uint32(k)+12)
R=P-aB
if R==0{goto av
}
bL= *_i32(a,uint32(l0)+16)
aC= *_i32(a,uint32(bL)+216)
bM=int32(*_u8(a,uint32(l0)+1075))
if bM&64==0{goto i
}
aD= *_i32(a,uint32(l0)+2064)
if aD!=0{goto aw
}
bP= *(*int32)(unsafe.Add(a,_consts[71]))
if bP<=0{goto i
}
ax: *_i32(a,uint32(k))=R
Fn24502(m,l0,9006426,k)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
i:bR=Fn24802(m,l0)
a=m.M
Y=Fn24396(m,l0,bR)
a=m.M
if Y<0{aE=8950888
goto ay
}
if aC== -1{goto az
}
if Y==0{goto aA
}
aX=Y
aB:bS=Fn24986(m,-1,aC,aX)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if 0<=bS{P=R
Q=Q+aB
goto au
}
aE=8950938
ay:Fn24486(m,l0,aE,0)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
az:l=55
h:m.G0=k+16
bV= *_i32(a,uint32(b)+40)
if l!=0{goto aC
}
aF=bV
aD: *_i32(a,uint32(b)+36)=aF
g=l
goto g
av:l=0
goto h
aw:bN= *_i32(a,uint32(aD)+4)
if bN<=0{goto i
}
bO= *(*int32)(unsafe.Add(a,_consts[71]))
if 0<bO{goto ax
}
goto i
aA:aX=500
goto aB
aC:aF=0
goto aD
aE:b9= *_i32(a,uint32(b)+44)
ca= *_i32(a,uint32(b)+40)
y=Fn25145(m,l0,b9,ca,0,b+36)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if y!=0{g=y
goto g
}
cc= *_i32(a,uint32(b)+36)
if cc!=0{g=y
goto g
}
cd= *_i32(a,uint32(b)+40)
if cd!=0{goto am
}
g=y
goto g
Z:w=0
if l0==w{q=w
goto j
}
S= *_i32(a,uint32(l0)+20)
if S==0{q=w
goto j
}
aG=int32(*_u16(a,uint32(S)+84))
if aG==0{q=w
goto j
}
T=S+86
U=aG-1
aF:aH=int32(*_u16(a,uint32(T)))
aI=base.B2i32(16383<uint32(aH))
if 16383<uint32(aH){q=aI
goto j
}
if U!=0{T=T+2
U=U-1
goto aF
}
q=aI
j:if q==0{goto aE
}
goto aa
ab:x=43
goto l
ac:Fn24486(m,l0,9050970,0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
x=W
goto l
ad:cw= *_i64(a,uint32(l0)+1568)
*_i64(a,uint32(h))=cw
Fn24486(m,l0,9010948,h)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
x=W
goto l
ae:b6= *_i32(a,uint32(h)+12)
Fn24753(m,l0,b6,1)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto af
ag:aL=55
goto ah
ai:aM=81
goto aj
an:cf= *_i32(a,uint32(aO)+4)
if cf<=0{d=r
goto c
}
cg= *(*int32)(unsafe.Add(a,_consts[71]))
if 0<cg{goto ao
}
d=r
goto c
ap:aU=0
goto ar
as:cn= *_i32(a,uint32(aV)+4)
if cn<=0{goto e
}
co= *(*int32)(unsafe.Add(a,_consts[71]))
if 0<co{goto at
}
goto e
T:aW=d
goto U
}
func Fn25285(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aZ,a0,a1,c,n,i,t,a2,r,a3,a4,D,a5,E,a6,s int32
var a7,a8,S,a9,ba,bb,bc,e,bd,T,U,u,be,bf,bg,V int32
var W,X,bh,bi,Y,v,bj,bk,bl,Z,aa,ab,bm,bn,ac,bo int32
var bp,bq,F,j,br,ad,bs,bt,bu,ae,bv,bw,bx,by,bz,bA int32
var bB,af,bC,bD,bE,ag,bF,bG,bH,bI,G,H,bJ,bK,I,bL int32
var bM,ah,bN,bO,bP,bQ,bR,J,bS,bT,ai,bU,bV,bW,bX,bY int32
var K,bZ,f,b0,aj,ak,w,b1,b2,b3,al,am,an,b4,b5,ao int32
var x,b6,b7,b8,ap,aq,ar,b9,ca,as,cb,cc,cd,L,k,g int32
var ce,at,au,y,cf,cg,ch,av,aw,ax,ci,cj,ay,z,ck,cl int32
var cm,az,aA,aB,cn,co,aC,cp,cq,cr,N,l,O,cs,ct,A int32
var cu,cv,aD,cw,cx,cy,cz,h,cA,aE,aF,B,cB,cC,cD,aG int32
var aH,aI,cE,cF,aJ,C,cG,cH,cI,aK,aL,aM,cJ,cK,aN,cL int32
var cM,cN,P,d,cO,cP,cQ,cR,aO,cS,cT,cU,cV,aP,cW,cX int32
var cY,aQ,cZ,o,c0,aR,c1,c2,c3,p,c4,aS,c5,c6,c7,aT int32
var c8,c9,aU,da,db,dc,dd,de,df,aV,aW,dg,dh,di,dj,dk int32
var q,dl,aX,dm,dn,do,Q,R,dp,b,dq,aY,dr,ds,dt,du int32
aZ=m.G0
a0=m.G4
if aZ-a0<65536{goto E
}
a1=m.G0
c=a1-1072
m.G0=c
n= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(n)+32)
t= *_i32(a,uint32(i)+4)
if t==0{goto a
}
a2=int32(*_u8(a,uint32(l0)+17))
if a2&2!=0{goto a
}
r=0
*_u8(a,uint32(l3))=uint8(r)
*_i32(a,uint32(n)+120)=r
if t==r{D=r
goto x
}
a3= *_i32(a,uint32(t))
if a3!=0{D=r
goto x
}
a4= *_i32(a,uint32(t)+72)
D=a4
x:if D&1!=0{goto m
}
Fn17914(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
E=9
F:a6= *_i32(a,uint32(i)+4)
s=Fn16457(m,a6,c+48,1024)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
if l1==0{goto k
}
a8=int32(*_u8(a,uint32(l1)+1075))
if a8&64==0{goto k
}
S= *_i32(a,uint32(l1)+2064)
if S!=0{goto G
}
H:ba= *_i32(a,uint32(l0))
bb= *_i32(a,uint32(ba)+8)
if bb<=0{goto k
}
*_i32(a,uint32(c)+32)=s
Fn24491(m,l1,l0,9103636,c+32)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
k:if 0<s{goto I
}
J:e= *_i32(a,uint32(i)+4)
if e!=0{goto K
}
j=base.B2i32(s<=0)
d:if s!=0{goto m
}
if j!=6{goto m
}
if l2==0{goto L
}
ae= *_i32(a,uint32(l0)+4)
bv= *_i32(a,uint32(ae))
bw= *_i32(a,uint32(bv)+44)
bx=m.T0[bw].(func(*base.Module,int32,int32,int32)int32)(m,ae,l1,c+47)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
if bx!=0{goto y
}
bz=int32(*_u8(a,uint32(n)+124))
bA=bz|1
*_u8(a,uint32(n)+124)=uint8(bA)
if l1==0{goto h
}
bB=int32(*_u8(a,uint32(l1)+1075))
if bB&64==0{goto h
}
af= *_i32(a,uint32(l1)+2064)
if af!=0{goto M
}
N:bD= *_i32(a,uint32(l0))
bE= *_i32(a,uint32(bD)+8)
if bE<=0{goto h
}
ag=8723931
O:Fn24491(m,l1,l0,ag,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto b
}
h:bG=1
*_u8(a,uint32(l3))=uint8(bG)
bH=int32(*_u8(a,uint32(l0)+17))
bI=bH|2
*_u8(a,uint32(l0)+17)=uint8(bI)
n:dt=int32(*_u8(a,uint32(n)+124))
du=dt&251
*_u8(a,uint32(n)+124)=uint8(du)
P:m.G0=c+1072
return 0
E:base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(n)+120)=b
dq=int32(*_u8(a,uint32(l0)+17))
aY=int32(*_u8(a,uint32(l3)))
dr=dq&253+aY<<1
*_u8(a,uint32(l0)+17)=uint8(dr)
if aY!=0{goto n
}
ds= *_i32(a,uint32(n)+120)
if ds==0{goto P
}
goto n
o:Fn24491(m,l1,l0,R,0)
a=m.M
dp=m.ExcPending
if dp!=0{goto b
}
b=Q
goto c
Q:q=2
dl=int32(*_u8(a,uint32(l1)+1075))
if dl&64==0{b=q
goto c
}
aX= *_i32(a,uint32(l1)+2064)
if aX!=0{goto R
}
if l0==0{b=q
goto c
}
S:dn= *_i32(a,uint32(l0))
do= *_i32(a,uint32(dn)+8)
if do<=0{b=q
goto c
}
Q=q
R=9006475
goto o
a:di=1
*_u8(a,uint32(l3))=uint8(di)
dj=int32(*_u8(a,uint32(l0)+17))
dk=dj|2
*_u8(a,uint32(l0)+17)=uint8(dk)
goto n
l:O=9
T:Fn17914(m)
a=m.M
cs=m.ExcPending
if cs!=0{goto b
}
ct= *_i32(a,uint32(i)+4)
A=Fn16457(m,ct,c+48,1024)
a=m.M
cu=m.ExcPending
if cu!=0{goto b
}
if l1==0{goto i
}
cv=int32(*_u8(a,uint32(l1)+1075))
if cv&64==0{goto i
}
aD= *_i32(a,uint32(l1)+2064)
if aD!=0{goto U
}
if l0==0{goto i
}
V:cx= *_i32(a,uint32(l0))
cy= *_i32(a,uint32(cx)+8)
if cy<=0{goto i
}
*_i32(a,uint32(c)+16)=A
Fn24491(m,l1,l0,9103612,c+16)
a=m.M
cz=m.ExcPending
if cz!=0{goto b
}
i:if 0<A{goto W
}
X:h= *_i32(a,uint32(i)+4)
if h!=0{goto Y
}
d=base.B2i32(A<=0)
e:switch d{case 0,2:goto Z
default:case 3:goto aa
case 6:goto ab
}
aT=Fn17917(m)
a=m.M
c8=m.ExcPending
if c8!=0{goto b
}
if l1==0{goto a
}
c9=int32(*_u8(a,uint32(l1)+1075))
if c9&64==0{goto a
}
aU= *_i32(a,uint32(l1)+2064)
if aU!=0{goto ac
}
if l0==0{goto a
}
ad:db= *_i32(a,uint32(l0))
dc= *_i32(a,uint32(db)+8)
if dc<=0{goto a
}
if aT!=0{goto ae
}
if uint32(d)<=11{goto af
}
aV=8707908
ag:aW=aV
ah: *_i32(a,uint32(c))=aW
dg= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(c)+4)=dg
Fn24491(m,l1,l0,9099075,c)
a=m.M
dh=m.ExcPending
if dh!=0{goto b
}
goto a
y:G= *_i32(a,uint32(i)+4)
H=0
if G==H{I=H
goto z
}
bJ= *_i32(a,uint32(G))
if bJ!=0{I=H
goto z
}
bK= *_i32(a,uint32(G)+72)
I=bK
z:if I&1!=0{goto l
}
Fn17914(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto b
}
if l1!=0{goto ai
}
bY= *_i32(a,uint32(i)+4)
K=Fn16462(m,bY)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto b
}
if K==1{goto a
}
f= *_i32(a,uint32(i)+4)
if f!=0{goto aj
}
k=base.B2i32(K<=0)
f:if k==3{b=2
goto c
}
goto l
m:if l2==0{goto l
}
goto y
b:return 0
G:a9= *_i32(a,uint32(S)+4)
if a9<=0{goto k
}
goto H
I:if E!=0{E=E-1
goto F
}
goto J
K:if 0<s{F=0
goto p
}
bd= *_i32(a,uint32(e))
if bd!=0{goto ak
}
T= *_i32(a,uint32(e)+124)
switch T-1{case 0:F=T
goto p
case 1:goto q
default:}
U= *_i32(a,uint32(e)+52)
if U==3{goto al
}
Y=U
am:if Y==2{goto an
}
ao:bn= *_i32(a,uint32(e)+52)
ac=bn-4
if uint32(ac)<5{goto ap
}
A:bo=int32(*_u8(a,uint32(e)+72))
if bo&2==0{goto q
}
bp= *_i32(a,uint32(e)+304)
if bp!=0{goto q
}
j=6
goto d
p:j=F
goto d
ak:j=1
goto d
ap:bq=int32(*_u8(a,uint32(ac)+uint32(_consts[72])))
F=bq
goto p
q:j=5
goto d
al:u= *_i32(a,uint32(e)+40)
be=Fn17203(m,u,1)
a=m.M
if be!=0{goto aq
}
bf=Fn17203(m,u,2)
a=m.M
if bf!=0{goto ar
}
bg=Fn17203(m,u,4)
a=m.M
if bg!=0{goto as
}
bh= *_i32(a,uint32(e))
if bh!=0{goto A
}
bi= *_i32(a,uint32(e)+52)
Y=bi
goto am
aq:j=2
goto d
ar:j=3
goto d
as:V= *_i32(a,uint32(u)+32)
if V==3{goto at
}
W=5
au:if V==2{goto av
}
X=W
aw:j=X
goto d
at:W=8
goto au
av:X=7
goto aw
an:v= *_i32(a,uint32(e)+44)
bj=Fn17203(m,v,2)
a=m.M
if bj!=0{goto ax
}
bk=Fn17203(m,v,1)
a=m.M
if bk!=0{goto ay
}
bl=Fn17203(m,v,4)
a=m.M
if bl!=0{goto az
}
bm= *_i32(a,uint32(e))
if bm!=0{goto A
}
goto ao
ax:j=3
goto d
ay:j=2
goto d
az:Z= *_i32(a,uint32(v)+32)
if Z==3{goto aA
}
aa=5
aB:if Z==2{goto aC
}
ab=aa
aD:j=ab
goto d
aA:aa=8
goto aB
aC:ab=7
goto aD
L:if l1==0{goto h
}
br=int32(*_u8(a,uint32(l1)+1075))
if br&64==0{goto h
}
ad= *_i32(a,uint32(l1)+2064)
if ad!=0{goto aE
}
aF:bt= *_i32(a,uint32(l0))
bu= *_i32(a,uint32(bt)+8)
if bu<=0{goto h
}
ag=8858499
goto O
aE:bs= *_i32(a,uint32(ad)+4)
if bs<=0{goto h
}
goto aF
M:bC= *_i32(a,uint32(af)+4)
if bC<=0{goto h
}
goto N
aG:g= *_i32(a,uint32(i)+4)
if g!=0{goto aH
}
l=base.B2i32(J<=0)
g:if l==3{goto Q
}
goto l
ai:bM=int32(*_u8(a,uint32(l1)+1075))
if bM&64==0{goto j
}
ah= *_i32(a,uint32(l1)+2064)
if ah!=0{goto aI
}
if l0==0{goto j
}
aJ:bO= *_i32(a,uint32(l0))
bP= *_i32(a,uint32(bO)+8)
if bP<=0{goto j
}
Fn24491(m,l1,l0,8410310,0)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto b
}
j:bR= *_i32(a,uint32(i)+4)
J=Fn16462(m,bR)
a=m.M
bS=m.ExcPending
if bS!=0{goto b
}
if J!=1{goto aG
}
bT=int32(*_u8(a,uint32(l1)+1075))
if bT&64==0{goto a
}
ai= *_i32(a,uint32(l1)+2064)
if ai!=0{goto aK
}
if l0==0{goto a
}
aL:bV= *_i32(a,uint32(l0))
bW= *_i32(a,uint32(bV)+8)
if bW<=0{goto a
}
Fn24491(m,l1,l0,9070774,0)
a=m.M
bX=m.ExcPending
if bX!=0{goto b
}
goto a
aI:if l0==0{goto j
}
bN= *_i32(a,uint32(ah)+4)
if 0<bN{goto aJ
}
goto j
aK:if l0==0{goto a
}
bU= *_i32(a,uint32(ai)+4)
if 0<bU{goto aL
}
goto a
aj:if 0<K{L=0
goto r
}
b0= *_i32(a,uint32(f))
if b0!=0{goto aM
}
aj= *_i32(a,uint32(f)+124)
switch aj-1{case 0:L=aj
goto r
case 1:goto s
default:}
ak= *_i32(a,uint32(f)+52)
if ak==3{goto aN
}
ao=ak
aO:if ao==2{goto aP
}
aQ:ca= *_i32(a,uint32(f)+52)
as=ca-4
if uint32(as)<5{goto aR
}
B:cb=int32(*_u8(a,uint32(f)+72))
if cb&2==0{goto s
}
cc= *_i32(a,uint32(f)+304)
if cc!=0{goto s
}
k=6
goto f
r:k=L
goto f
aM:k=1
goto f
aR:cd=int32(*_u8(a,uint32(as)+uint32(_consts[72])))
L=cd
goto r
s:k=5
goto f
aN:w= *_i32(a,uint32(f)+40)
b1=Fn17203(m,w,1)
a=m.M
if b1!=0{goto aS
}
b2=Fn17203(m,w,2)
a=m.M
if b2!=0{goto aT
}
b3=Fn17203(m,w,4)
a=m.M
if b3!=0{goto aU
}
b4= *_i32(a,uint32(f))
if b4!=0{goto B
}
b5= *_i32(a,uint32(f)+52)
ao=b5
goto aO
aS:k=2
goto f
aT:k=3
goto f
aU:al= *_i32(a,uint32(w)+32)
if al==3{goto aV
}
am=5
aW:if al==2{goto aX
}
an=am
aY:k=an
goto f
aV:am=8
goto aW
aX:an=7
goto aY
aP:x= *_i32(a,uint32(f)+44)
b6=Fn17203(m,x,2)
a=m.M
if b6!=0{goto aZ
}
b7=Fn17203(m,x,1)
a=m.M
if b7!=0{goto a0
}
b8=Fn17203(m,x,4)
a=m.M
if b8!=0{goto a1
}
b9= *_i32(a,uint32(f))
if b9!=0{goto B
}
goto aQ
aZ:k=3
goto f
a0:k=2
goto f
a1:ap= *_i32(a,uint32(x)+32)
if ap==3{goto a2
}
aq=5
a3:if ap==2{goto a4
}
ar=aq
a5:k=ar
goto f
a2:aq=8
goto a3
a4:ar=7
goto a5
aH:if 0<J{N=0
goto t
}
ce= *_i32(a,uint32(g))
if ce!=0{goto a6
}
at= *_i32(a,uint32(g)+124)
switch at-1{case 0:N=at
goto t
case 1:goto u
default:}
au= *_i32(a,uint32(g)+52)
if au==3{goto a7
}
ay=au
a8:if ay==2{goto a9
}
ba:co= *_i32(a,uint32(g)+52)
aC=co-4
if uint32(aC)<5{goto bb
}
C:cp=int32(*_u8(a,uint32(g)+72))
if cp&2==0{goto u
}
cq= *_i32(a,uint32(g)+304)
if cq!=0{goto u
}
l=6
goto g
t:l=N
goto g
a6:l=1
goto g
bb:cr=int32(*_u8(a,uint32(aC)+uint32(_consts[72])))
N=cr
goto t
u:l=5
goto g
a7:y= *_i32(a,uint32(g)+40)
cf=Fn17203(m,y,1)
a=m.M
if cf!=0{goto bc
}
cg=Fn17203(m,y,2)
a=m.M
if cg!=0{goto bd
}
ch=Fn17203(m,y,4)
a=m.M
if ch!=0{goto be
}
ci= *_i32(a,uint32(g))
if ci!=0{goto C
}
cj= *_i32(a,uint32(g)+52)
ay=cj
goto a8
bc:l=2
goto g
bd:l=3
goto g
be:av= *_i32(a,uint32(y)+32)
if av==3{goto bf
}
aw=5
bg:if av==2{goto bh
}
ax=aw
bi:l=ax
goto g
bf:aw=8
goto bg
bh:ax=7
goto bi
a9:z= *_i32(a,uint32(g)+44)
ck=Fn17203(m,z,2)
a=m.M
if ck!=0{goto bj
}
cl=Fn17203(m,z,1)
a=m.M
if cl!=0{goto bk
}
cm=Fn17203(m,z,4)
a=m.M
if cm!=0{goto bl
}
cn= *_i32(a,uint32(g))
if cn!=0{goto C
}
goto ba
bj:l=3
goto g
bk:l=2
goto g
bl:az= *_i32(a,uint32(z)+32)
if az==3{goto bm
}
aA=5
bn:if az==2{goto bo
}
aB=aA
bp:l=aB
goto g
bm:aA=8
goto bn
bo:aB=7
goto bp
U:if l0==0{goto i
}
cw= *_i32(a,uint32(aD)+4)
if 0<cw{goto V
}
goto i
W:if O!=0{O=O-1
goto T
}
goto X
aa:p=2
if l1==0{b=p
goto c
}
c4=int32(*_u8(a,uint32(l1)+1075))
if c4&64==0{b=p
goto c
}
aS= *_i32(a,uint32(l1)+2064)
if aS!=0{goto bq
}
if l0==0{b=p
goto c
}
br:c6= *_i32(a,uint32(l0))
c7= *_i32(a,uint32(c6)+8)
if c7<=0{b=p
goto c
}
Q=p
R=9067391
goto o
Z:o=1
if l1==0{b=o
goto c
}
c0=int32(*_u8(a,uint32(l1)+1075))
if c0&64==0{b=o
goto c
}
aR= *_i32(a,uint32(l1)+2064)
if aR!=0{goto bs
}
if l0==0{b=o
goto c
}
bt:c2= *_i32(a,uint32(l0))
c3= *_i32(a,uint32(c2)+8)
if c3<=0{b=o
goto c
}
Q=o
R=8879151
goto o
ab:cO= *_i32(a,uint32(i)+4)
cP=Fn16462(m,cO)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto b
}
if cP==1{goto bu
}
if l1==0{goto a
}
cV=int32(*_u8(a,uint32(l1)+1075))
if cV&64==0{goto a
}
aP= *_i32(a,uint32(l1)+2064)
if aP!=0{goto bv
}
if l0==0{goto a
}
bw:cX= *_i32(a,uint32(l0))
cY= *_i32(a,uint32(cX)+8)
if cY<=0{goto a
}
aQ=9048525
bx:Fn24491(m,l1,l0,aQ,0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto b
}
goto a
Y:if 0<A{P=0
goto v
}
cA= *_i32(a,uint32(h))
if cA!=0{goto by
}
aE= *_i32(a,uint32(h)+124)
switch aE-1{case 0:P=aE
goto v
case 1:goto w
default:}
aF= *_i32(a,uint32(h)+52)
if aF==3{goto bz
}
aJ=aF
bA:if aJ==2{goto bB
}
bC:cK= *_i32(a,uint32(h)+52)
aN=cK-4
if uint32(aN)<5{goto bD
}
D:cL=int32(*_u8(a,uint32(h)+72))
if cL&2==0{goto w
}
cM= *_i32(a,uint32(h)+304)
if cM!=0{goto w
}
d=6
goto e
v:d=P
goto e
by:d=1
goto e
bD:cN=int32(*_u8(a,uint32(aN)+uint32(_consts[72])))
P=cN
goto v
w:d=5
goto e
bz:B= *_i32(a,uint32(h)+40)
cB=Fn17203(m,B,1)
a=m.M
if cB!=0{goto bE
}
cC=Fn17203(m,B,2)
a=m.M
if cC!=0{goto bF
}
cD=Fn17203(m,B,4)
a=m.M
if cD!=0{goto bG
}
cE= *_i32(a,uint32(h))
if cE!=0{goto D
}
cF= *_i32(a,uint32(h)+52)
aJ=cF
goto bA
bE:d=2
goto e
bF:d=3
goto e
bG:aG= *_i32(a,uint32(B)+32)
if aG==3{goto bH
}
aH=5
bI:if aG==2{goto bJ
}
aI=aH
bK:d=aI
goto e
bH:aH=8
goto bI
bJ:aI=7
goto bK
bB:C= *_i32(a,uint32(h)+44)
cG=Fn17203(m,C,2)
a=m.M
if cG!=0{goto bL
}
cH=Fn17203(m,C,1)
a=m.M
if cH!=0{goto bM
}
cI=Fn17203(m,C,4)
a=m.M
if cI!=0{goto bN
}
cJ= *_i32(a,uint32(h))
if cJ!=0{goto D
}
goto bC
bL:d=3
goto e
bM:d=2
goto e
bN:aK= *_i32(a,uint32(C)+32)
if aK==3{goto bO
}
aL=5
bP:if aK==2{goto bQ
}
aM=aL
bR:d=aM
goto e
bO:aL=8
goto bP
bQ:aM=7
goto bR
bu:if l1==0{goto a
}
cR=int32(*_u8(a,uint32(l1)+1075))
if cR&64==0{goto a
}
aO= *_i32(a,uint32(l1)+2064)
if aO!=0{goto bS
}
if l0==0{goto a
}
bT:cT= *_i32(a,uint32(l0))
cU= *_i32(a,uint32(cT)+8)
if cU<=0{goto a
}
aQ=9070774
goto bx
bS:if l0==0{goto a
}
cS= *_i32(a,uint32(aO)+4)
if 0<cS{goto bT
}
goto a
bv:if l0==0{goto a
}
cW= *_i32(a,uint32(aP)+4)
if 0<cW{goto bw
}
goto a
bs:if l0==0{b=o
goto c
}
c1= *_i32(a,uint32(aR)+4)
if c1<=0{b=o
goto c
}
goto bt
bq:if l0==0{b=p
goto c
}
c5= *_i32(a,uint32(aS)+4)
if c5<=0{b=p
goto c
}
goto br
ac:if l0==0{goto a
}
da= *_i32(a,uint32(aU)+4)
if 0<da{goto ad
}
goto a
ae:dd=Fn25277(m,aT,c+48,1024)
a=m.M
de=m.ExcPending
if de!=0{goto b
}
aW=dd
goto ah
af:df= *_i32(a,uint32(d<<2)+uint32(_consts[73]))
aV=df
goto ag
R:if l0==0{b=q
goto c
}
dm= *_i32(a,uint32(aX)+4)
if 0<dm{goto S
}
b=q
goto c
}
func Fn25400(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bd,b,ag,be,bf,bg,bh,bi,bj,ah,t,bk,bl,W,O,ai int32
var aj,bm,bn,bo,ak,c,al,bp,am,an,ao,ap,aq,P,k,I int32
var ar,u,bq,X,as,at,au,av,br,aw,ax,l,v,w,e,bs int32
var ay,az,aA,aB,aC,bt,aD,aE,n,x,y,f,bu,aF,aG,aH int32
var aI,aJ,bv,aK,aL,o,z,A,g,bw,aM,aN,aO,aP,aQ,bx int32
var aR,aS,p,B,C,h,by,aT,aU,aV,aW,aX,bz,aY,aZ,J int32
var q,r,i,bA,a0,a1,a2,a3,bB,Y,a4,a5,a6,a7,K,D int32
var a8,d,Z,a9,bC,Q,bD,R,bE,aa,bF,bG,ab,E,j,ac int32
var bH,bI,s,bJ,bK,bL,bM,bN,ba,bO,bP,F,ad,bQ,bR,bS int32
var G,bb,bT,S,bU,T,bV,ae,bW,U,bc,L,bX,af,N,bY int32
var bZ,H int32
var V int64
_,_,_,_,_,_,_,_=bi,br,bt,bv,bx,bz,bB,bO
bd=m.G0
b=bd-128
m.G0=b
ag=1
switch l0-ag{case 0:goto t
case 1:goto u
default:H=ag
}
a:m.G0=b+128
return H
d:H=0
goto a
u:V=0
*_i64(a,uint32(b)+56)=V
*_i64(a,uint32(b)+48)=V
*_i64(a,uint32(b)+40)=V
*_i64(a,uint32(b)+32)=V
W=0
O=l1
v:ai=32
aj=b+ai+W
bm=int32(*_u8(a,uint32(O+1)))
bn= *_i32(a,uint32(aj))
bo=int32(*_u8(a,uint32(O)))
*_i32(a,uint32(aj))=bm|(bn|bo<<8)
ak=W+4
if ak!=ai{W=ak
O=O+2
goto v
}
c= *_i32(a,uint32(b)+32)
al=base.B2i32(c!=0)
bp= *_i32(a,uint32(b)+36)
if bp!=0{goto w
}
ap=1
if c!=0{goto x
}
aq=2
y:P= -1
k=al
I=0
ar=ap
u=aq
z:bq= *_i32(a,uint32(b)+40)
if bq!=0{goto A
}
av=1
br=base.B2i32(k== -1)
if k== -1{goto B
}
aw=u+av
C:if k== -1{goto D
}
ax=k
E:l=aw
v=P
w=I
e=ax
e:bs= *_i32(a,uint32(b)+44)
if bs!=0{goto F
}
aC=1
bt=base.B2i32(e== -1)
if e== -1{goto G
}
aD=l+aC
H:if e== -1{goto I
}
aE=e
J:n=aD
x=v
y=w
f=aE
f:bu= *_i32(a,uint32(b)+48)
if bu!=0{goto K
}
aJ=1
bv=base.B2i32(f== -1)
if f== -1{goto L
}
aK=n+aJ
M:if f== -1{goto N
}
aL=f
O:o=aK
z=x
A=y
g=aL
g:bw= *_i32(a,uint32(b)+52)
if bw!=0{goto P
}
aQ=1
bx=base.B2i32(g== -1)
if g== -1{goto Q
}
aR=o+aQ
R:if g== -1{goto S
}
aS=g
T:p=aR
B=z
C=A
h=aS
h:by= *_i32(a,uint32(b)+56)
if by!=0{goto U
}
aX=1
bz=base.B2i32(h== -1)
if h== -1{goto V
}
aY=p+aX
W:if h== -1{goto X
}
aZ=h
Y:J=aY
q=B
r=C
i=aZ
i:bA= *_i32(a,uint32(b)+60)
if bA!=0{goto Z
}
a3=1
bB=base.B2i32(i== -1)
if i== -1{goto aa
}
Y=J+a3
ab:a4=base.B2i32(q== -1)|base.B2i32(uint32(r)<uint32(Y))
if a4!=0{goto ac
}
a5=r
ad:if i== -1{goto ae
}
a6=i
af:if a4!=0{goto ag
}
a7=q
ah:K=a7
D=a5
j:if uint32(D)<2{goto ai
}
a8=K
aj:if K!= -1{goto ak
}
d=K
al:Z=d+D
if d== -1{goto k
}
if 0<d{goto k
}
if 0<Z{goto am
}
k:a9=c&61440
if a9!=0{goto an
}
Q=b- -64
ao:if c&65280!=0{goto ap
}
R=Q
aq:if c&65520!=0{goto ar
}
aa=R
as:bF=int32(*_u8(a,uint32(c&15)+uint32(_consts[74])))
*_u8(a,uint32(aa))=uint8(bF)
ab=aa+1
l:E=1
j=ab
ac=b+32|4
at:if d== -1{goto c
}
if E<d{goto c
}
if Z<=E{goto c
}
if E!=d{U=j
goto m
}
bH=58
*_u8(a,uint32(j))=uint8(bH)
U=j+1
m:bc=E+1
if bc!=8{E=bc
j=U
ac=ac+4
goto at
}
L=U
au:if d== -1{af=L
goto n
}
if Z!=8{af=L
goto n
}
bX=58
*_u8(a,uint32(L))=uint8(bX)
af=L+1
n:N=af-(b- -64)
if uint32(l3)<=uint32(N){H=100
goto a
}
if uint32(N)<uint32(l3){goto av
}
if l3!=0{goto aw
}
o:goto d
t:be=int32(*_u8(a,uint32(l1)))
bf=int32(*_u8(a,uint32(l1)+1))
bg=int32(*_u8(a,uint32(l1)+2))
bh=int32(*_u8(a,uint32(l1)+3))
*_i32(a,uint32(b)+12)=bh
*_i32(a,uint32(b)+8)=bg
*_i32(a,uint32(b)+4)=bf
*_i32(a,uint32(b))=be
bi=Fn24725(m,b- -64,16,9095146,b)
a=m.M
bj=m.ExcPending
if bj!=0{goto p
}
ah=100
t=Fn37997(m,b- -64)
a=m.M
if t==0{H=ah
goto a
}
if uint32(l3)<=uint32(t){H=ah
goto a
}
if uint32(t)<uint32(l3){goto ax
}
if l3!=0{goto ay
}
q:goto d
p:return 0
ax:if t!=0{goto az
}
aA:bk=0
*_u8(a,uint32(l2+t))=uint8(bk)
goto q
az:base.MemoryCopy(m,l2,b- -64,t)
goto aA
ay:bl=0
*_u8(a,uint32(l2))=uint8(bl)
goto q
w:am= -1
if c!=0{goto aB
}
an=0
aC:ao=base.B2i32(c==0)
P=an
k=am
I=ao
ar=al
u=ao
goto z
aB:an=am
goto aC
x:aq=ap
goto y
A:X= -1
if k==X{l=u
v=P
w=I
e=X
goto e
}
as=ar|base.B2i32(uint32(I)<uint32(u))
if as!=0{goto aD
}
at=P
aE:if as!=0{goto aF
}
au=I
aG:l=u
v=at
w=au
e=X
goto e
aD:at=k
goto aE
aF:au=u
goto aG
B:aw=av
goto C
D:ax=2
goto E
F:ay= -1
if e==ay{n=l
x=v
y=w
f=ay
goto f
}
az=base.B2i32(v== -1)|base.B2i32(uint32(w)<uint32(l))
if az!=0{goto aH
}
aA=v
aI:if az!=0{goto aJ
}
aB=w
aK:n=l
x=aA
y=aB
f= -1
goto f
aH:aA=e
goto aI
aJ:aB=l
goto aK
G:aD=aC
goto H
I:aE=3
goto J
K:aF= -1
if f==aF{o=n
z=x
A=y
g=aF
goto g
}
aG=base.B2i32(x== -1)|base.B2i32(uint32(y)<uint32(n))
if aG!=0{goto aL
}
aH=x
aM:if aG!=0{goto aN
}
aI=y
aO:o=n
z=aH
A=aI
g= -1
goto g
aL:aH=f
goto aM
aN:aI=n
goto aO
L:aK=aJ
goto M
N:aL=4
goto O
P:aM= -1
if g==aM{p=o
B=z
C=A
h=aM
goto h
}
aN=base.B2i32(z== -1)|base.B2i32(uint32(A)<uint32(o))
if aN!=0{goto aP
}
aO=z
aQ:if aN!=0{goto aR
}
aP=A
aS:p=o
B=aO
C=aP
h= -1
goto h
aP:aO=g
goto aQ
aR:aP=o
goto aS
Q:aR=aQ
goto R
S:aS=5
goto T
U:aT= -1
if h==aT{J=p
q=B
r=C
i=aT
goto i
}
aU=base.B2i32(B== -1)|base.B2i32(uint32(C)<uint32(p))
if aU!=0{goto aT
}
aV=B
aU:if aU!=0{goto aV
}
aW=C
aW:J=p
q=aV
r=aW
i= -1
goto i
aT:aV=h
goto aU
aV:aW=p
goto aW
V:aY=aX
goto W
X:aZ=6
goto Y
Z:if i== -1{K=q
D=r
goto j
}
a0=base.B2i32(q== -1)|base.B2i32(uint32(r)<uint32(J))
if a0!=0{goto aX
}
a1=q
aY:if a0!=0{goto aZ
}
a2=r
a0:K=a1
D=a2
goto j
aX:a1=i
goto aY
aZ:a2=J
goto a0
aa:Y=a3
goto ab
ac:a5=Y
goto ad
ae:a6=7
goto af
ag:a7=a6
goto ah
ai:a8= -1
goto aj
ak:d=a8
goto al
am:if d!=0{ab=b- -64
goto l
}
bG=58
*_u8(a,uint32(b)+64)=uint8(bG)
ab=b- -64|1
goto l
an:bC=int32(*_u8(a,uint32(int32(uint32(a9)>>12))+uint32(_consts[74])))
*_u8(a,uint32(b)+64)=uint8(bC)
Q=b- -64|1
goto ao
ap:bD=int32(*_u8(a,uint32(int32(uint32(c)>>8)&15)+uint32(_consts[74])))
*_u8(a,uint32(Q))=uint8(bD)
R=Q+1
goto aq
ar:bE=int32(*_u8(a,uint32(int32(uint32(c)>>4)&15)+uint32(_consts[74])))
*_u8(a,uint32(R))=uint8(bE)
aa=R+1
goto as
c:bI=58
*_u8(a,uint32(j))=uint8(bI)
s=j+1
if d!=0{goto b
}
if E!=6{goto b
}
if D!=6{goto a1
}
a2:bK=int32(*_u8(a,uint32(l1)+12))
bL=int32(*_u8(a,uint32(l1)+13))
bM=int32(*_u8(a,uint32(l1)+14))
bN=int32(*_u8(a,uint32(l1)+15))
*_i32(a,uint32(b)+28)=bN
*_i32(a,uint32(b)+24)=bM
*_i32(a,uint32(b)+20)=bL
*_i32(a,uint32(b)+16)=bK
ba=16
bO=Fn24725(m,b+112,ba,9095146,b+ba)
a=m.M
bP=m.ExcPending
if bP!=0{goto p
}
F=Fn37997(m,b+112)
a=m.M
if F==0{goto r
}
ad=b-s+110
if uint32(ad)<=uint32(F){goto r
}
if uint32(F)<uint32(ad){goto a3
}
if ad!=0{goto a4
}
s:bS=Fn37997(m,s)
a=m.M
L=bS+s
goto au
b:G= *_i32(a,uint32(ac))
bb=G&61440
if bb!=0{goto a5
}
S=s
a6:if G&65280!=0{goto a7
}
T=S
a8:if G&65520!=0{goto a9
}
ae=T
ba:bW=int32(*_u8(a,uint32(G&15)+uint32(_consts[74])))
*_u8(a,uint32(ae))=uint8(bW)
U=ae+1
goto m
a1:if D!=5{goto b
}
bJ= *_i32(a,uint32(b)+52)
if bJ!=65535{goto b
}
goto a2
r:H=100
goto a
a3:if F!=0{goto bb
}
bc:bQ=0
*_u8(a,uint32(s+F))=uint8(bQ)
goto s
bb:base.MemoryCopy(m,s,b+112,F)
goto bc
a4:bR=0
*_u8(a,uint32(s))=uint8(bR)
goto s
a5:bT=int32(*_u8(a,uint32(int32(uint32(bb)>>12))+uint32(_consts[74])))
*_u8(a,uint32(j)+1)=uint8(bT)
S=j+2
goto a6
a7:bU=int32(*_u8(a,uint32(int32(uint32(G)>>8)&15)+uint32(_consts[74])))
*_u8(a,uint32(S))=uint8(bU)
T=S+1
goto a8
a9:bV=int32(*_u8(a,uint32(int32(uint32(G)>>4)&15)+uint32(_consts[74])))
*_u8(a,uint32(T))=uint8(bV)
ae=T+1
goto ba
av:if N!=0{goto bd
}
be:bY=0
*_u8(a,uint32(l2+N))=uint8(bY)
goto o
bd:base.MemoryCopy(m,l2,b- -64,N)
goto be
aw:bZ=0
*_u8(a,uint32(l2))=uint8(bZ)
goto o
}
func Fn25736(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ck,dm,b,bE,bF,cl,dn,bG,cm,bH,bI,do,dp,cn,bJ,co int32
var dq,cp,bK,dr,cq,bL,bM,bC,cr,cs,ct,bN,cu,bO,bP,ds int32
var dt,cv,bQ,cw,du,cx,bR,cy,dv,cz,bS,cA,bT,bU,dw,dx int32
var cB,bV,cC,dy,cD,bW,dz,c,dA,dB,dC,dD,dE,dF,dG,dH int32
var dI,dJ,dK,dL,dM,dN,dO,dP,U,p,i,dQ,q,dR,r,dS int32
var s,t,dT,dU,dV,V,dW,dX,dY,dZ,W,d0,d1,d2,d3,X int32
var d4,d5,d6,d7,Y,d8,d9,ea,eb,Z,ec,ed,ee,ef,aa,eg int32
var eh,ei,ej,ab,ek,el,em,en,ac,eo,ep,eq,er,ad,es,et int32
var eu,ev,ae,ew,ex,ey,ez,af,eA,eB,eC,eD,ag,eE,eF,eG int32
var eH,ah,eI,eJ,eK,eL,ai,eM,eN,eO,eP,aj,eQ,eR,eS,eT int32
var eU,eV,bX,bY,cE,cF,cG,cH,bZ,cI,b0,bD,cJ,cK,cL,b1 int32
var cM,b2,b3,eW,eX,cN,b4,cO,eY,cP,b5,cQ,eZ,cR,b6,cS int32
var b7,b8,e0,e1,cT,b9,cU,e2,cV,ca,e3,d,e4,e5,e6,e7 int32
var e8,e9,fa,fb,fc,fd,fe,ff,fg,fh,fi,fj,ak,u,j,fk int32
var v,fl,w,fm,x,y,fn,fo,fp,al,fq,fr,fs,ft,am,fu int32
var fv,fw,fx,an,fy,fz,fA,fB,ao,fC,fD,fE,fF,ap,fG,fH int32
var fI,fJ,aq,fK,fL,fM,fN,ar,fO,fP,fQ,fR,as,fS,fT,fU int32
var fV,at,fW,fX,fY,fZ,au,f0,f1,f2,f3,av,f4,f5,f6,f7 int32
var aw,f8,f9,ga,gb,ax,gc,gd,ge,gf,ay,gg,gh,gi,gj,az int32
var gk,gl,gm,gn,gp,gq,cb,cc,cW,cX,cY,cZ,c0,c1,c2,cd int32
var ce,c3,cf,c4,cg,ch,gr,c5,c6,gs,c7,ci,c8,gt,c9,da int32
var cj,gu,db,dc,dd,de,df,dg,dh,di,dj,e,gv,gw,gx,gy int32
var gz,gA,gB,gC,gD,gE,gF,gG,gH,gI,gJ,gK,aA,z,k,gL int32
var A,gM,B,gN,C,D,gO,gP,gQ,aB,gR,gS,gT,gU,aC,gV int32
var gW,gX,gY,aD,gZ,g0,g1,g2,aE,g3,g4,g5,g6,aF,g7,g8 int32
var g9,ha,aG,hb,hc,hd,he,aH,hf,hg,hh,hi,aI,hj,hk,hl int32
var hm,aJ,hn,ho,hp,hq,aK,hr,hs,ht,hu,aL,hv,hw,hx,hy int32
var aM,hz,hA,hB,hC,aN,hD,hE,hF,hG,aO,hH,hI,hJ,hK,aP int32
var hL,hM,hN,hO,hP,hQ,f,hR,hS,hT,hU,hV,hW,hX,hY,hZ int32
var h0,h1,h2,h3,h4,h5,h6,aQ,E,l,h7,F,h8,G,h9,H int32
var I,ia,ib,ic,aR,id,ie,ig,ih,aS,ii,ij,ik,il,aT,im int32
var in,io,ip,aU,iq,ir,is,it,aV,iu,iv,iw,ix,aW,iy,iz int32
var iA,iB,aX,iC,iD,iE,iF,aY,iG,iH,iI,iJ,aZ,iK,iL,iM int32
var iN,a0,iO,iP,iQ,iR,a1,iS,iT,iU,iV,a2,iW,iX,iY,iZ int32
var a3,i0,i1,i2,i3,a4,i4,i5,i6,i7,a5,i8,i9,ja,jb,jc int32
var jd,g,je,jf,jg,jh,ji,jj,jk,jl,jm,jn,jo,jp,jq,jr int32
var js,jt,a6,J,n,ju,K,jv,L,jw,N,O,jx,jy,jz,a7 int32
var jA,jB,jC,jD,a8,jE,jF,jG,jH,a9,jI,jJ,jK,jL,ba,jM int32
var jN,jO,jP,bb,jQ,jR,jS,jT,bc,jU,jV,jW,jX,bd,jY,jZ int32
var j0,j1,be,j2,j3,j4,j5,bf,j6,j7,j8,j9,bg,ka,kb,kc int32
var kd,bh,ke,kf,kg,kh,bi,ki,kj,kk,kl,bj,km,kn,ko,kp int32
var bk,kq,kr,ks,kt,bl,ku,kv,kw,kx,ky,kz,h,kA,kB,kC int32
var kD,kE,kF,kG,kH,kI,kJ,kK,kL,kM,kN,kO,kP,bm,P,o int32
var kQ,Q,kR,R,kS,S,T,kT,kU,kV,bn,kW,kX,kY,kZ,bo int32
var k0,k1,k2,k3,bp,k4,k5,k6,k7,bq,k8,k9,la,lb,br,lc int32
var ld,le,lf,bs,lg,lh,li,lj,bt,lk,ll,lm,ln,bu,lo,lp int32
var lq,lr,bv,ls,lt,lu,lv,bw,lw,lx,ly,lz,bx,lA,lB,lC int32
var lD,by,lE,lF,lG,lH,bz,lI,lJ,lK,lL,bA,lM,lN,lO,lP int32
var bB,lQ,lR,lS,lT,lU,lV,dk,dl int32
var lW,lX,lY,lZ,l3,l4,l5,l6 int64
ck=0
dm=m.G0
b=dm-4240
m.G0=b
lW= *(*int64)(unsafe.Add(a,_consts[75]))
*_i64(a,uint32(b)+56)=lW
lX= *(*int64)(unsafe.Add(a,_consts[76]))
*_i64(a,uint32(b)+48)=lX
lY= *(*int64)(unsafe.Add(a,_consts[77]))
*_i64(a,uint32(b)+40)=lY
lZ= *(*int64)(unsafe.Add(a,_consts[78]))
*_i64(a,uint32(b)+32)=lZ
base.MemoryCopy(m,b+68,int32(24642016),int32(4168))
bE=ck
bF=4096
for{cl=b+68+bF
dn= *_i32(a,uint32(cl))
if uint32(bE&65535)<64{bG=bE
}else{bG=0
}
cm=bG+1
if uint32(cm&65535)<64{bH=cm
}else{bH=0
}
bI=65535
do=int32(*_u8(a,uint32(l0+bH&bI)))
dp=int32(*_u8(a,uint32(l0+bG&bI)))
cn=bH+1
if uint32(cn&bI)<64{bJ=cn
}else{bJ=0
}
co=65535
dq=int32(*_u8(a,uint32(l0+bJ&co)))
cp=bJ+1
if uint32(cp&co)<64{bK=cp
}else{bK=0
}
dr=int32(*_u8(a,uint32(l0+bK&65535)))
*_i32(a,uint32(cl))=dn^((do<<8|dp<<16|dq)<<8|dr)
cq=bF+4
if cq!=4168{bE=bK+1
bF=cq
continue
}
break
break
}
bL=0
bM=bL
bC=b+4168
cr=bL
cs=bL
ct= -2
for{if uint32(bM&65535)<64{bN=bM
}else{bN=0
}
cu=bN+1
if uint32(cu&65535)<64{bO=cu
}else{bO=0
}
bP=65535
ds=int32(*_u8(a,uint32(l1+bO&bP)))
dt=int32(*_u8(a,uint32(l1+bN&bP)))
cv=bO+1
if uint32(cv&bP)<64{bQ=cv
}else{bQ=0
}
cw=65535
du=int32(*_u8(a,uint32(l1+bQ&cw)))
cx=bQ+1
if uint32(cx&cw)<64{bR=cx
}else{bR=0
}
cy=65535
dv=int32(*_u8(a,uint32(l1+bR&cy)))
*_i32(a,uint32(b))=(ds<<8|dt<<16|du)<<8|dv^cr
cz=bR+1
if uint32(cz&cy)<64{bS=cz
}else{bS=0
}
cA=bS+1
if uint32(cA&65535)<64{bT=cA
}else{bT=0
}
bU=65535
dw=int32(*_u8(a,uint32(l1+bT&bU)))
dx=int32(*_u8(a,uint32(l1+bS&bU)))
cB=bT+1
if uint32(cB&bU)<64{bV=cB
}else{bV=0
}
cC=65535
dy=int32(*_u8(a,uint32(l1+bV&cC)))
cD=bV+1
if uint32(cD&cC)<64{bW=cD
}else{bW=0
}
dz=int32(*_u8(a,uint32(l1+bW&65535)))
*_i32(a,uint32(b)+uint32(_consts[79]))=(dw<<8|dx<<16|dy)<<8|dz^cs
c=b+68
dA= *_i32(a,uint32(b)+uint32(_consts[80]))
dB= *_i32(a,uint32(b)+uint32(_consts[81]))
dC= *_i32(a,uint32(b)+uint32(_consts[82]))
dD= *_i32(a,uint32(b)+uint32(_consts[83]))
dE= *_i32(a,uint32(b)+uint32(_consts[84]))
dF= *_i32(a,uint32(b)+uint32(_consts[85]))
dG= *_i32(a,uint32(b)+uint32(_consts[86]))
dH= *_i32(a,uint32(b)+uint32(_consts[87]))
dI= *_i32(a,uint32(b)+uint32(_consts[88]))
dJ= *_i32(a,uint32(b)+uint32(_consts[89]))
dK= *_i32(a,uint32(b)+uint32(_consts[90]))
dL= *_i32(a,uint32(b)+uint32(_consts[91]))
dM= *_i32(a,uint32(b)+uint32(_consts[92]))
dN= *_i32(a,uint32(b)+uint32(_consts[93]))
dO= *_i32(a,uint32(b)+uint32(_consts[94]))
dP= *_i32(a,uint32(b))
U=dO^dP
p=14
i=1020
dQ= *_i32(a,uint32(c+int32(uint32(U)>>(uint(p)%32))&i)+1024)
q=22
dR= *_i32(a,uint32(c+int32(uint32(U)>>(uint(q)%32))&i))
r=6
dS= *_i32(a,uint32(c+int32(uint32(U)>>(uint(r)%32))&i)+2048)
s=255
t=2
dT= *_i32(a,uint32(c+U&s<<(uint(t)%32))+3072)
dU= *_i32(a,uint32(b)+uint32(_consts[95]))
dV= *_i32(a,uint32(b)+uint32(_consts[79]))
V=dQ+dR^dS+dT^(dU^dV)
dW= *_i32(a,uint32(c+int32(uint32(V)>>(uint(p)%32))&i)+1024)
dX= *_i32(a,uint32(c+int32(uint32(V)>>(uint(q)%32))&i))
dY= *_i32(a,uint32(c+int32(uint32(V)>>(uint(r)%32))&i)+2048)
dZ= *_i32(a,uint32(c+V&s<<(uint(t)%32))+3072)
W=dN^(dW+dX^dY+dZ)^U
d0= *_i32(a,uint32(c+int32(uint32(W)>>(uint(p)%32))&i)+1024)
d1= *_i32(a,uint32(c+int32(uint32(W)>>(uint(q)%32))&i))
d2= *_i32(a,uint32(c+int32(uint32(W)>>(uint(r)%32))&i)+2048)
d3= *_i32(a,uint32(c+W&s<<(uint(t)%32))+3072)
X=dM^(d0+d1^d2+d3)^V
d4= *_i32(a,uint32(c+int32(uint32(X)>>(uint(p)%32))&i)+1024)
d5= *_i32(a,uint32(c+int32(uint32(X)>>(uint(q)%32))&i))
d6= *_i32(a,uint32(c+int32(uint32(X)>>(uint(r)%32))&i)+2048)
d7= *_i32(a,uint32(c+X&s<<(uint(t)%32))+3072)
Y=dL^(d4+d5^d6+d7)^W
d8= *_i32(a,uint32(c+int32(uint32(Y)>>(uint(p)%32))&i)+1024)
d9= *_i32(a,uint32(c+int32(uint32(Y)>>(uint(q)%32))&i))
ea= *_i32(a,uint32(c+int32(uint32(Y)>>(uint(r)%32))&i)+2048)
eb= *_i32(a,uint32(c+Y&s<<(uint(t)%32))+3072)
Z=dK^(d8+d9^ea+eb)^X
ec= *_i32(a,uint32(c+int32(uint32(Z)>>(uint(p)%32))&i)+1024)
ed= *_i32(a,uint32(c+int32(uint32(Z)>>(uint(q)%32))&i))
ee= *_i32(a,uint32(c+int32(uint32(Z)>>(uint(r)%32))&i)+2048)
ef= *_i32(a,uint32(c+Z&s<<(uint(t)%32))+3072)
aa=dJ^(ec+ed^ee+ef)^Y
eg= *_i32(a,uint32(c+int32(uint32(aa)>>(uint(p)%32))&i)+1024)
eh= *_i32(a,uint32(c+int32(uint32(aa)>>(uint(q)%32))&i))
ei= *_i32(a,uint32(c+int32(uint32(aa)>>(uint(r)%32))&i)+2048)
ej= *_i32(a,uint32(c+aa&s<<(uint(t)%32))+3072)
ab=dI^(eg+eh^ei+ej)^Z
ek= *_i32(a,uint32(c+int32(uint32(ab)>>(uint(p)%32))&i)+1024)
el= *_i32(a,uint32(c+int32(uint32(ab)>>(uint(q)%32))&i))
em= *_i32(a,uint32(c+int32(uint32(ab)>>(uint(r)%32))&i)+2048)
en= *_i32(a,uint32(c+ab&s<<(uint(t)%32))+3072)
ac=dH^(ek+el^em+en)^aa
eo= *_i32(a,uint32(c+int32(uint32(ac)>>(uint(p)%32))&i)+1024)
ep= *_i32(a,uint32(c+int32(uint32(ac)>>(uint(q)%32))&i))
eq= *_i32(a,uint32(c+int32(uint32(ac)>>(uint(r)%32))&i)+2048)
er= *_i32(a,uint32(c+ac&s<<(uint(t)%32))+3072)
ad=dG^(eo+ep^eq+er)^ab
es= *_i32(a,uint32(c+int32(uint32(ad)>>(uint(p)%32))&i)+1024)
et= *_i32(a,uint32(c+int32(uint32(ad)>>(uint(q)%32))&i))
eu= *_i32(a,uint32(c+int32(uint32(ad)>>(uint(r)%32))&i)+2048)
ev= *_i32(a,uint32(c+ad&s<<(uint(t)%32))+3072)
ae=dF^(es+et^eu+ev)^ac
ew= *_i32(a,uint32(c+int32(uint32(ae)>>(uint(p)%32))&i)+1024)
ex= *_i32(a,uint32(c+int32(uint32(ae)>>(uint(q)%32))&i))
ey= *_i32(a,uint32(c+int32(uint32(ae)>>(uint(r)%32))&i)+2048)
ez= *_i32(a,uint32(c+ae&s<<(uint(t)%32))+3072)
af=dE^(ew+ex^ey+ez)^ad
eA= *_i32(a,uint32(c+int32(uint32(af)>>(uint(p)%32))&i)+1024)
eB= *_i32(a,uint32(c+int32(uint32(af)>>(uint(q)%32))&i))
eC= *_i32(a,uint32(c+int32(uint32(af)>>(uint(r)%32))&i)+2048)
eD= *_i32(a,uint32(c+af&s<<(uint(t)%32))+3072)
ag=dD^(eA+eB^eC+eD)^ae
eE= *_i32(a,uint32(c+int32(uint32(ag)>>(uint(p)%32))&i)+1024)
eF= *_i32(a,uint32(c+int32(uint32(ag)>>(uint(q)%32))&i))
eG= *_i32(a,uint32(c+int32(uint32(ag)>>(uint(r)%32))&i)+2048)
eH= *_i32(a,uint32(c+ag&s<<(uint(t)%32))+3072)
ah=dC^(eE+eF^eG+eH)^af
eI= *_i32(a,uint32(c+int32(uint32(ah)>>(uint(p)%32))&i)+1024)
eJ= *_i32(a,uint32(c+int32(uint32(ah)>>(uint(q)%32))&i))
eK= *_i32(a,uint32(c+int32(uint32(ah)>>(uint(r)%32))&i)+2048)
eL= *_i32(a,uint32(c+ah&s<<(uint(t)%32))+3072)
ai=dB^(eI+eJ^eK+eL)^ag
eM= *_i32(a,uint32(c+int32(uint32(ai)>>(uint(p)%32))&i)+1024)
eN= *_i32(a,uint32(c+int32(uint32(ai)>>(uint(q)%32))&i))
eO= *_i32(a,uint32(c+int32(uint32(ai)>>(uint(r)%32))&i)+2048)
eP= *_i32(a,uint32(c+ai&s<<(uint(t)%32))+3072)
aj=dA^(eM+eN^eO+eP)^ah
eQ= *_i32(a,uint32(c+aj&s<<(uint(t)%32))+3072)
eR= *_i32(a,uint32(c+int32(uint32(aj)>>(uint(r)%32))&i)+2048)
eS= *_i32(a,uint32(c+int32(uint32(aj)>>(uint(p)%32))&i)+1024)
eT= *_i32(a,uint32(c+int32(uint32(aj)>>(uint(q)%32))&i))
eU= *_i32(a,uint32(b)+uint32(_consts[96]))
eV= *_i32(a,uint32(b)+uint32(_consts[97]))
*_i32(a,uint32(b))=eV^aj
*_i32(a,uint32(b)+uint32(_consts[79]))=eU^(eQ+(eR^(eS+eT)))^ai
bX= *_i32(a,uint32(b))
*_i32(a,uint32(bC-4))=bX
bY= *_i32(a,uint32(b)+uint32(_consts[79]))
*_i32(a,uint32(bC))=bY
cE=ct+2
if uint32(cE)<16{bM=bW+1
bC=bC+8
cr=bX
cs=bY
ct=cE
continue
}
break
break
}
cF=8
cG=bX
cH=bY
bZ=b+68
cI=ck
for{b0=cF
bD=bZ
cJ=cG
cK=cH
cL= -2
for{if uint32(b0&65535)<64{b1=b0
}else{b1=0
}
cM=b1+1
if uint32(cM&65535)<64{b2=cM
}else{b2=0
}
b3=65535
eW=int32(*_u8(a,uint32(l1+b2&b3)))
eX=int32(*_u8(a,uint32(l1+b1&b3)))
cN=b2+1
if uint32(cN&b3)<64{b4=cN
}else{b4=0
}
cO=65535
eY=int32(*_u8(a,uint32(l1+b4&cO)))
cP=b4+1
if uint32(cP&cO)<64{b5=cP
}else{b5=0
}
cQ=65535
eZ=int32(*_u8(a,uint32(l1+b5&cQ)))
*_i32(a,uint32(b))=(eW<<8|eX<<16|eY)<<8|eZ^cJ
cR=b5+1
if uint32(cR&cQ)<64{b6=cR
}else{b6=0
}
cS=b6+1
if uint32(cS&65535)<64{b7=cS
}else{b7=0
}
b8=65535
e0=int32(*_u8(a,uint32(l1+b7&b8)))
e1=int32(*_u8(a,uint32(l1+b6&b8)))
cT=b7+1
if uint32(cT&b8)<64{b9=cT
}else{b9=0
}
cU=65535
e2=int32(*_u8(a,uint32(l1+b9&cU)))
cV=b9+1
if uint32(cV&cU)<64{ca=cV
}else{ca=0
}
e3=int32(*_u8(a,uint32(l1+ca&65535)))
*_i32(a,uint32(b)+uint32(_consts[79]))=(e0<<8|e1<<16|e2)<<8|e3^cK
d=b+68
e4= *_i32(a,uint32(b)+uint32(_consts[80]))
e5= *_i32(a,uint32(b)+uint32(_consts[81]))
e6= *_i32(a,uint32(b)+uint32(_consts[82]))
e7= *_i32(a,uint32(b)+uint32(_consts[83]))
e8= *_i32(a,uint32(b)+uint32(_consts[84]))
e9= *_i32(a,uint32(b)+uint32(_consts[85]))
fa= *_i32(a,uint32(b)+uint32(_consts[86]))
fb= *_i32(a,uint32(b)+uint32(_consts[87]))
fc= *_i32(a,uint32(b)+uint32(_consts[88]))
fd= *_i32(a,uint32(b)+uint32(_consts[89]))
fe= *_i32(a,uint32(b)+uint32(_consts[90]))
ff= *_i32(a,uint32(b)+uint32(_consts[91]))
fg= *_i32(a,uint32(b)+uint32(_consts[92]))
fh= *_i32(a,uint32(b)+uint32(_consts[93]))
fi= *_i32(a,uint32(b)+uint32(_consts[94]))
fj= *_i32(a,uint32(b))
ak=fi^fj
u=14
j=1020
fk= *_i32(a,uint32(d+int32(uint32(ak)>>(uint(u)%32))&j)+1024)
v=22
fl= *_i32(a,uint32(d+int32(uint32(ak)>>(uint(v)%32))&j))
w=6
fm= *_i32(a,uint32(d+int32(uint32(ak)>>(uint(w)%32))&j)+2048)
x=255
y=2
fn= *_i32(a,uint32(d+ak&x<<(uint(y)%32))+3072)
fo= *_i32(a,uint32(b)+uint32(_consts[95]))
fp= *_i32(a,uint32(b)+uint32(_consts[79]))
al=fk+fl^fm+fn^(fo^fp)
fq= *_i32(a,uint32(d+int32(uint32(al)>>(uint(u)%32))&j)+1024)
fr= *_i32(a,uint32(d+int32(uint32(al)>>(uint(v)%32))&j))
fs= *_i32(a,uint32(d+int32(uint32(al)>>(uint(w)%32))&j)+2048)
ft= *_i32(a,uint32(d+al&x<<(uint(y)%32))+3072)
am=fh^(fq+fr^fs+ft)^ak
fu= *_i32(a,uint32(d+int32(uint32(am)>>(uint(u)%32))&j)+1024)
fv= *_i32(a,uint32(d+int32(uint32(am)>>(uint(v)%32))&j))
fw= *_i32(a,uint32(d+int32(uint32(am)>>(uint(w)%32))&j)+2048)
fx= *_i32(a,uint32(d+am&x<<(uint(y)%32))+3072)
an=fg^(fu+fv^fw+fx)^al
fy= *_i32(a,uint32(d+int32(uint32(an)>>(uint(u)%32))&j)+1024)
fz= *_i32(a,uint32(d+int32(uint32(an)>>(uint(v)%32))&j))
fA= *_i32(a,uint32(d+int32(uint32(an)>>(uint(w)%32))&j)+2048)
fB= *_i32(a,uint32(d+an&x<<(uint(y)%32))+3072)
ao=ff^(fy+fz^fA+fB)^am
fC= *_i32(a,uint32(d+int32(uint32(ao)>>(uint(u)%32))&j)+1024)
fD= *_i32(a,uint32(d+int32(uint32(ao)>>(uint(v)%32))&j))
fE= *_i32(a,uint32(d+int32(uint32(ao)>>(uint(w)%32))&j)+2048)
fF= *_i32(a,uint32(d+ao&x<<(uint(y)%32))+3072)
ap=fe^(fC+fD^fE+fF)^an
fG= *_i32(a,uint32(d+int32(uint32(ap)>>(uint(u)%32))&j)+1024)
fH= *_i32(a,uint32(d+int32(uint32(ap)>>(uint(v)%32))&j))
fI= *_i32(a,uint32(d+int32(uint32(ap)>>(uint(w)%32))&j)+2048)
fJ= *_i32(a,uint32(d+ap&x<<(uint(y)%32))+3072)
aq=fd^(fG+fH^fI+fJ)^ao
fK= *_i32(a,uint32(d+int32(uint32(aq)>>(uint(u)%32))&j)+1024)
fL= *_i32(a,uint32(d+int32(uint32(aq)>>(uint(v)%32))&j))
fM= *_i32(a,uint32(d+int32(uint32(aq)>>(uint(w)%32))&j)+2048)
fN= *_i32(a,uint32(d+aq&x<<(uint(y)%32))+3072)
ar=fc^(fK+fL^fM+fN)^ap
fO= *_i32(a,uint32(d+int32(uint32(ar)>>(uint(u)%32))&j)+1024)
fP= *_i32(a,uint32(d+int32(uint32(ar)>>(uint(v)%32))&j))
fQ= *_i32(a,uint32(d+int32(uint32(ar)>>(uint(w)%32))&j)+2048)
fR= *_i32(a,uint32(d+ar&x<<(uint(y)%32))+3072)
as=fb^(fO+fP^fQ+fR)^aq
fS= *_i32(a,uint32(d+int32(uint32(as)>>(uint(u)%32))&j)+1024)
fT= *_i32(a,uint32(d+int32(uint32(as)>>(uint(v)%32))&j))
fU= *_i32(a,uint32(d+int32(uint32(as)>>(uint(w)%32))&j)+2048)
fV= *_i32(a,uint32(d+as&x<<(uint(y)%32))+3072)
at=fa^(fS+fT^fU+fV)^ar
fW= *_i32(a,uint32(d+int32(uint32(at)>>(uint(u)%32))&j)+1024)
fX= *_i32(a,uint32(d+int32(uint32(at)>>(uint(v)%32))&j))
fY= *_i32(a,uint32(d+int32(uint32(at)>>(uint(w)%32))&j)+2048)
fZ= *_i32(a,uint32(d+at&x<<(uint(y)%32))+3072)
au=e9^(fW+fX^fY+fZ)^as
f0= *_i32(a,uint32(d+int32(uint32(au)>>(uint(u)%32))&j)+1024)
f1= *_i32(a,uint32(d+int32(uint32(au)>>(uint(v)%32))&j))
f2= *_i32(a,uint32(d+int32(uint32(au)>>(uint(w)%32))&j)+2048)
f3= *_i32(a,uint32(d+au&x<<(uint(y)%32))+3072)
av=e8^(f0+f1^f2+f3)^at
f4= *_i32(a,uint32(d+int32(uint32(av)>>(uint(u)%32))&j)+1024)
f5= *_i32(a,uint32(d+int32(uint32(av)>>(uint(v)%32))&j))
f6= *_i32(a,uint32(d+int32(uint32(av)>>(uint(w)%32))&j)+2048)
f7= *_i32(a,uint32(d+av&x<<(uint(y)%32))+3072)
aw=e7^(f4+f5^f6+f7)^au
f8= *_i32(a,uint32(d+int32(uint32(aw)>>(uint(u)%32))&j)+1024)
f9= *_i32(a,uint32(d+int32(uint32(aw)>>(uint(v)%32))&j))
ga= *_i32(a,uint32(d+int32(uint32(aw)>>(uint(w)%32))&j)+2048)
gb= *_i32(a,uint32(d+aw&x<<(uint(y)%32))+3072)
ax=e6^(f8+f9^ga+gb)^av
gc= *_i32(a,uint32(d+int32(uint32(ax)>>(uint(u)%32))&j)+1024)
gd= *_i32(a,uint32(d+int32(uint32(ax)>>(uint(v)%32))&j))
ge= *_i32(a,uint32(d+int32(uint32(ax)>>(uint(w)%32))&j)+2048)
gf= *_i32(a,uint32(d+ax&x<<(uint(y)%32))+3072)
ay=e5^(gc+gd^ge+gf)^aw
gg= *_i32(a,uint32(d+int32(uint32(ay)>>(uint(u)%32))&j)+1024)
gh= *_i32(a,uint32(d+int32(uint32(ay)>>(uint(v)%32))&j))
gi= *_i32(a,uint32(d+int32(uint32(ay)>>(uint(w)%32))&j)+2048)
gj= *_i32(a,uint32(d+ay&x<<(uint(y)%32))+3072)
az=e4^(gg+gh^gi+gj)^ax
gk= *_i32(a,uint32(d+az&x<<(uint(y)%32))+3072)
gl= *_i32(a,uint32(d+int32(uint32(az)>>(uint(w)%32))&j)+2048)
gm= *_i32(a,uint32(d+int32(uint32(az)>>(uint(u)%32))&j)+1024)
gn= *_i32(a,uint32(d+int32(uint32(az)>>(uint(v)%32))&j))
gp= *_i32(a,uint32(b)+uint32(_consts[96]))
gq= *_i32(a,uint32(b)+uint32(_consts[97]))
*_i32(a,uint32(b))=gq^az
*_i32(a,uint32(b)+uint32(_consts[79]))=gp^(gk+(gl^(gm+gn)))^ay
cb= *_i32(a,uint32(b))
*_i32(a,uint32(bD))=cb
cc= *_i32(a,uint32(b)+uint32(_consts[79]))
*_i32(a,uint32(bD+4))=cc
cW=ca+1
cX=cL+2
if uint32(cX)<254{b0=cW
bD=bD+8
cJ=cb
cK=cc
cL=cX
continue
}
break
break
}
cY=cI+1
if cY!=4{cF=cW
cG=cb
cH=cc
bZ=bZ+1024
cI=cY
continue
}
break
break
}
cZ=64
for{c0=b+68
Fn25738(m,c0,l1)
a=m.M
Fn25738(m,c0,l0)
a=m.M
c1=cZ-1
if c1!=0{cZ=c1
continue
}
break
break
}
c2=0
cd=c2
ce=c2
for{c3=32
if uint32(ce&65535)<uint32(c3){cf=ce
}else{cf=0
}
c4=cf+1
if uint32(c4&65535)<32{cg=c4
}else{cg=0
}
ch=65535
gr=int32(*_u8(a,uint32(b+c3+cg&ch)))
c5=32
c6=b+c5
gs=int32(*_u8(a,uint32(c6+cf&ch)))
c7=cg+1
if uint32(c7&ch)<uint32(c5){ci=c7
}else{ci=0
}
c8=65535
gt=int32(*_u8(a,uint32(c6+ci&c8)))
c9=32
da=ci+1
if uint32(da&c8)<uint32(c9){cj=da
}else{cj=0
}
gu=int32(*_u8(a,uint32(b+c9+cj&65535)))
*_i32(a,uint32(cd+b))=(gr<<8|gs<<16|gt)<<8|gu
db=cd+4
if db!=32{cd=db
ce=cj+1
continue
}
break
break
}
dc=b+28
dd=b+24
de=b+20
df=b+16
dg=b|12
dh=b|8
di=b|4
dj=64
for{e=b+68
gv= *_i32(a,uint32(b)+uint32(_consts[80]))
gw= *_i32(a,uint32(b)+uint32(_consts[81]))
gx= *_i32(a,uint32(b)+uint32(_consts[82]))
gy= *_i32(a,uint32(b)+uint32(_consts[83]))
gz= *_i32(a,uint32(b)+uint32(_consts[84]))
gA= *_i32(a,uint32(b)+uint32(_consts[85]))
gB= *_i32(a,uint32(b)+uint32(_consts[86]))
gC= *_i32(a,uint32(b)+uint32(_consts[87]))
gD= *_i32(a,uint32(b)+uint32(_consts[88]))
gE= *_i32(a,uint32(b)+uint32(_consts[89]))
gF= *_i32(a,uint32(b)+uint32(_consts[90]))
gG= *_i32(a,uint32(b)+uint32(_consts[91]))
gH= *_i32(a,uint32(b)+uint32(_consts[92]))
gI= *_i32(a,uint32(b)+uint32(_consts[93]))
gJ= *_i32(a,uint32(b)+uint32(_consts[94]))
gK= *_i32(a,uint32(b))
aA=gJ^gK
z=14
k=1020
gL= *_i32(a,uint32(e+int32(uint32(aA)>>(uint(z)%32))&k)+1024)
A=22
gM= *_i32(a,uint32(e+int32(uint32(aA)>>(uint(A)%32))&k))
B=6
gN= *_i32(a,uint32(e+int32(uint32(aA)>>(uint(B)%32))&k)+2048)
C=255
D=2
gO= *_i32(a,uint32(e+aA&C<<(uint(D)%32))+3072)
gP= *_i32(a,uint32(b)+uint32(_consts[95]))
gQ= *_i32(a,uint32(di))
aB=gL+gM^gN+gO^(gP^gQ)
gR= *_i32(a,uint32(e+int32(uint32(aB)>>(uint(z)%32))&k)+1024)
gS= *_i32(a,uint32(e+int32(uint32(aB)>>(uint(A)%32))&k))
gT= *_i32(a,uint32(e+int32(uint32(aB)>>(uint(B)%32))&k)+2048)
gU= *_i32(a,uint32(e+aB&C<<(uint(D)%32))+3072)
aC=gI^(gR+gS^gT+gU)^aA
gV= *_i32(a,uint32(e+int32(uint32(aC)>>(uint(z)%32))&k)+1024)
gW= *_i32(a,uint32(e+int32(uint32(aC)>>(uint(A)%32))&k))
gX= *_i32(a,uint32(e+int32(uint32(aC)>>(uint(B)%32))&k)+2048)
gY= *_i32(a,uint32(e+aC&C<<(uint(D)%32))+3072)
aD=gH^(gV+gW^gX+gY)^aB
gZ= *_i32(a,uint32(e+int32(uint32(aD)>>(uint(z)%32))&k)+1024)
g0= *_i32(a,uint32(e+int32(uint32(aD)>>(uint(A)%32))&k))
g1= *_i32(a,uint32(e+int32(uint32(aD)>>(uint(B)%32))&k)+2048)
g2= *_i32(a,uint32(e+aD&C<<(uint(D)%32))+3072)
aE=gG^(gZ+g0^g1+g2)^aC
g3= *_i32(a,uint32(e+int32(uint32(aE)>>(uint(z)%32))&k)+1024)
g4= *_i32(a,uint32(e+int32(uint32(aE)>>(uint(A)%32))&k))
g5= *_i32(a,uint32(e+int32(uint32(aE)>>(uint(B)%32))&k)+2048)
g6= *_i32(a,uint32(e+aE&C<<(uint(D)%32))+3072)
aF=gF^(g3+g4^g5+g6)^aD
g7= *_i32(a,uint32(e+int32(uint32(aF)>>(uint(z)%32))&k)+1024)
g8= *_i32(a,uint32(e+int32(uint32(aF)>>(uint(A)%32))&k))
g9= *_i32(a,uint32(e+int32(uint32(aF)>>(uint(B)%32))&k)+2048)
ha= *_i32(a,uint32(e+aF&C<<(uint(D)%32))+3072)
aG=gE^(g7+g8^g9+ha)^aE
hb= *_i32(a,uint32(e+int32(uint32(aG)>>(uint(z)%32))&k)+1024)
hc= *_i32(a,uint32(e+int32(uint32(aG)>>(uint(A)%32))&k))
hd= *_i32(a,uint32(e+int32(uint32(aG)>>(uint(B)%32))&k)+2048)
he= *_i32(a,uint32(e+aG&C<<(uint(D)%32))+3072)
aH=gD^(hb+hc^hd+he)^aF
hf= *_i32(a,uint32(e+int32(uint32(aH)>>(uint(z)%32))&k)+1024)
hg= *_i32(a,uint32(e+int32(uint32(aH)>>(uint(A)%32))&k))
hh= *_i32(a,uint32(e+int32(uint32(aH)>>(uint(B)%32))&k)+2048)
hi= *_i32(a,uint32(e+aH&C<<(uint(D)%32))+3072)
aI=gC^(hf+hg^hh+hi)^aG
hj= *_i32(a,uint32(e+int32(uint32(aI)>>(uint(z)%32))&k)+1024)
hk= *_i32(a,uint32(e+int32(uint32(aI)>>(uint(A)%32))&k))
hl= *_i32(a,uint32(e+int32(uint32(aI)>>(uint(B)%32))&k)+2048)
hm= *_i32(a,uint32(e+aI&C<<(uint(D)%32))+3072)
aJ=gB^(hj+hk^hl+hm)^aH
hn= *_i32(a,uint32(e+int32(uint32(aJ)>>(uint(z)%32))&k)+1024)
ho= *_i32(a,uint32(e+int32(uint32(aJ)>>(uint(A)%32))&k))
hp= *_i32(a,uint32(e+int32(uint32(aJ)>>(uint(B)%32))&k)+2048)
hq= *_i32(a,uint32(e+aJ&C<<(uint(D)%32))+3072)
aK=gA^(hn+ho^hp+hq)^aI
hr= *_i32(a,uint32(e+int32(uint32(aK)>>(uint(z)%32))&k)+1024)
hs= *_i32(a,uint32(e+int32(uint32(aK)>>(uint(A)%32))&k))
ht= *_i32(a,uint32(e+int32(uint32(aK)>>(uint(B)%32))&k)+2048)
hu= *_i32(a,uint32(e+aK&C<<(uint(D)%32))+3072)
aL=gz^(hr+hs^ht+hu)^aJ
hv= *_i32(a,uint32(e+int32(uint32(aL)>>(uint(z)%32))&k)+1024)
hw= *_i32(a,uint32(e+int32(uint32(aL)>>(uint(A)%32))&k))
hx= *_i32(a,uint32(e+int32(uint32(aL)>>(uint(B)%32))&k)+2048)
hy= *_i32(a,uint32(e+aL&C<<(uint(D)%32))+3072)
aM=gy^(hv+hw^hx+hy)^aK
hz= *_i32(a,uint32(e+int32(uint32(aM)>>(uint(z)%32))&k)+1024)
hA= *_i32(a,uint32(e+int32(uint32(aM)>>(uint(A)%32))&k))
hB= *_i32(a,uint32(e+int32(uint32(aM)>>(uint(B)%32))&k)+2048)
hC= *_i32(a,uint32(e+aM&C<<(uint(D)%32))+3072)
aN=gx^(hz+hA^hB+hC)^aL
hD= *_i32(a,uint32(e+int32(uint32(aN)>>(uint(z)%32))&k)+1024)
hE= *_i32(a,uint32(e+int32(uint32(aN)>>(uint(A)%32))&k))
hF= *_i32(a,uint32(e+int32(uint32(aN)>>(uint(B)%32))&k)+2048)
hG= *_i32(a,uint32(e+aN&C<<(uint(D)%32))+3072)
aO=gw^(hD+hE^hF+hG)^aM
hH= *_i32(a,uint32(e+int32(uint32(aO)>>(uint(z)%32))&k)+1024)
hI= *_i32(a,uint32(e+int32(uint32(aO)>>(uint(A)%32))&k))
hJ= *_i32(a,uint32(e+int32(uint32(aO)>>(uint(B)%32))&k)+2048)
hK= *_i32(a,uint32(e+aO&C<<(uint(D)%32))+3072)
aP=gv^(hH+hI^hJ+hK)^aN
hL= *_i32(a,uint32(e+aP&C<<(uint(D)%32))+3072)
hM= *_i32(a,uint32(e+int32(uint32(aP)>>(uint(B)%32))&k)+2048)
hN= *_i32(a,uint32(e+int32(uint32(aP)>>(uint(z)%32))&k)+1024)
hO= *_i32(a,uint32(e+int32(uint32(aP)>>(uint(A)%32))&k))
hP= *_i32(a,uint32(b)+uint32(_consts[96]))
hQ= *_i32(a,uint32(b)+uint32(_consts[97]))
*_i32(a,uint32(b))=hQ^aP
*_i32(a,uint32(di))=hP^(hL+(hM^(hN+hO)))^aO
f=b+68
hR= *_i32(a,uint32(b)+uint32(_consts[80]))
hS= *_i32(a,uint32(b)+uint32(_consts[81]))
hT= *_i32(a,uint32(b)+uint32(_consts[82]))
hU= *_i32(a,uint32(b)+uint32(_consts[83]))
hV= *_i32(a,uint32(b)+uint32(_consts[84]))
hW= *_i32(a,uint32(b)+uint32(_consts[85]))
hX= *_i32(a,uint32(b)+uint32(_consts[86]))
hY= *_i32(a,uint32(b)+uint32(_consts[87]))
hZ= *_i32(a,uint32(b)+uint32(_consts[88]))
h0= *_i32(a,uint32(b)+uint32(_consts[89]))
h1= *_i32(a,uint32(b)+uint32(_consts[90]))
h2= *_i32(a,uint32(b)+uint32(_consts[91]))
h3= *_i32(a,uint32(b)+uint32(_consts[92]))
h4= *_i32(a,uint32(b)+uint32(_consts[93]))
h5= *_i32(a,uint32(b)+uint32(_consts[94]))
h6= *_i32(a,uint32(dh))
aQ=h5^h6
E=14
l=1020
h7= *_i32(a,uint32(f+int32(uint32(aQ)>>(uint(E)%32))&l)+1024)
F=22
h8= *_i32(a,uint32(f+int32(uint32(aQ)>>(uint(F)%32))&l))
G=6
h9= *_i32(a,uint32(f+int32(uint32(aQ)>>(uint(G)%32))&l)+2048)
H=255
I=2
ia= *_i32(a,uint32(f+aQ&H<<(uint(I)%32))+3072)
ib= *_i32(a,uint32(b)+uint32(_consts[95]))
ic= *_i32(a,uint32(dg))
aR=h7+h8^h9+ia^(ib^ic)
id= *_i32(a,uint32(f+int32(uint32(aR)>>(uint(E)%32))&l)+1024)
ie= *_i32(a,uint32(f+int32(uint32(aR)>>(uint(F)%32))&l))
ig= *_i32(a,uint32(f+int32(uint32(aR)>>(uint(G)%32))&l)+2048)
ih= *_i32(a,uint32(f+aR&H<<(uint(I)%32))+3072)
aS=h4^(id+ie^ig+ih)^aQ
ii= *_i32(a,uint32(f+int32(uint32(aS)>>(uint(E)%32))&l)+1024)
ij= *_i32(a,uint32(f+int32(uint32(aS)>>(uint(F)%32))&l))
ik= *_i32(a,uint32(f+int32(uint32(aS)>>(uint(G)%32))&l)+2048)
il= *_i32(a,uint32(f+aS&H<<(uint(I)%32))+3072)
aT=h3^(ii+ij^ik+il)^aR
im= *_i32(a,uint32(f+int32(uint32(aT)>>(uint(E)%32))&l)+1024)
in= *_i32(a,uint32(f+int32(uint32(aT)>>(uint(F)%32))&l))
io= *_i32(a,uint32(f+int32(uint32(aT)>>(uint(G)%32))&l)+2048)
ip= *_i32(a,uint32(f+aT&H<<(uint(I)%32))+3072)
aU=h2^(im+in^io+ip)^aS
iq= *_i32(a,uint32(f+int32(uint32(aU)>>(uint(E)%32))&l)+1024)
ir= *_i32(a,uint32(f+int32(uint32(aU)>>(uint(F)%32))&l))
is= *_i32(a,uint32(f+int32(uint32(aU)>>(uint(G)%32))&l)+2048)
it= *_i32(a,uint32(f+aU&H<<(uint(I)%32))+3072)
aV=h1^(iq+ir^is+it)^aT
iu= *_i32(a,uint32(f+int32(uint32(aV)>>(uint(E)%32))&l)+1024)
iv= *_i32(a,uint32(f+int32(uint32(aV)>>(uint(F)%32))&l))
iw= *_i32(a,uint32(f+int32(uint32(aV)>>(uint(G)%32))&l)+2048)
ix= *_i32(a,uint32(f+aV&H<<(uint(I)%32))+3072)
aW=h0^(iu+iv^iw+ix)^aU
iy= *_i32(a,uint32(f+int32(uint32(aW)>>(uint(E)%32))&l)+1024)
iz= *_i32(a,uint32(f+int32(uint32(aW)>>(uint(F)%32))&l))
iA= *_i32(a,uint32(f+int32(uint32(aW)>>(uint(G)%32))&l)+2048)
iB= *_i32(a,uint32(f+aW&H<<(uint(I)%32))+3072)
aX=hZ^(iy+iz^iA+iB)^aV
iC= *_i32(a,uint32(f+int32(uint32(aX)>>(uint(E)%32))&l)+1024)
iD= *_i32(a,uint32(f+int32(uint32(aX)>>(uint(F)%32))&l))
iE= *_i32(a,uint32(f+int32(uint32(aX)>>(uint(G)%32))&l)+2048)
iF= *_i32(a,uint32(f+aX&H<<(uint(I)%32))+3072)
aY=hY^(iC+iD^iE+iF)^aW
iG= *_i32(a,uint32(f+int32(uint32(aY)>>(uint(E)%32))&l)+1024)
iH= *_i32(a,uint32(f+int32(uint32(aY)>>(uint(F)%32))&l))
iI= *_i32(a,uint32(f+int32(uint32(aY)>>(uint(G)%32))&l)+2048)
iJ= *_i32(a,uint32(f+aY&H<<(uint(I)%32))+3072)
aZ=hX^(iG+iH^iI+iJ)^aX
iK= *_i32(a,uint32(f+int32(uint32(aZ)>>(uint(E)%32))&l)+1024)
iL= *_i32(a,uint32(f+int32(uint32(aZ)>>(uint(F)%32))&l))
iM= *_i32(a,uint32(f+int32(uint32(aZ)>>(uint(G)%32))&l)+2048)
iN= *_i32(a,uint32(f+aZ&H<<(uint(I)%32))+3072)
a0=hW^(iK+iL^iM+iN)^aY
iO= *_i32(a,uint32(f+int32(uint32(a0)>>(uint(E)%32))&l)+1024)
iP= *_i32(a,uint32(f+int32(uint32(a0)>>(uint(F)%32))&l))
iQ= *_i32(a,uint32(f+int32(uint32(a0)>>(uint(G)%32))&l)+2048)
iR= *_i32(a,uint32(f+a0&H<<(uint(I)%32))+3072)
a1=hV^(iO+iP^iQ+iR)^aZ
iS= *_i32(a,uint32(f+int32(uint32(a1)>>(uint(E)%32))&l)+1024)
iT= *_i32(a,uint32(f+int32(uint32(a1)>>(uint(F)%32))&l))
iU= *_i32(a,uint32(f+int32(uint32(a1)>>(uint(G)%32))&l)+2048)
iV= *_i32(a,uint32(f+a1&H<<(uint(I)%32))+3072)
a2=hU^(iS+iT^iU+iV)^a0
iW= *_i32(a,uint32(f+int32(uint32(a2)>>(uint(E)%32))&l)+1024)
iX= *_i32(a,uint32(f+int32(uint32(a2)>>(uint(F)%32))&l))
iY= *_i32(a,uint32(f+int32(uint32(a2)>>(uint(G)%32))&l)+2048)
iZ= *_i32(a,uint32(f+a2&H<<(uint(I)%32))+3072)
a3=hT^(iW+iX^iY+iZ)^a1
i0= *_i32(a,uint32(f+int32(uint32(a3)>>(uint(E)%32))&l)+1024)
i1= *_i32(a,uint32(f+int32(uint32(a3)>>(uint(F)%32))&l))
i2= *_i32(a,uint32(f+int32(uint32(a3)>>(uint(G)%32))&l)+2048)
i3= *_i32(a,uint32(f+a3&H<<(uint(I)%32))+3072)
a4=hS^(i0+i1^i2+i3)^a2
i4= *_i32(a,uint32(f+int32(uint32(a4)>>(uint(E)%32))&l)+1024)
i5= *_i32(a,uint32(f+int32(uint32(a4)>>(uint(F)%32))&l))
i6= *_i32(a,uint32(f+int32(uint32(a4)>>(uint(G)%32))&l)+2048)
i7= *_i32(a,uint32(f+a4&H<<(uint(I)%32))+3072)
a5=hR^(i4+i5^i6+i7)^a3
i8= *_i32(a,uint32(f+a5&H<<(uint(I)%32))+3072)
i9= *_i32(a,uint32(f+int32(uint32(a5)>>(uint(G)%32))&l)+2048)
ja= *_i32(a,uint32(f+int32(uint32(a5)>>(uint(E)%32))&l)+1024)
jb= *_i32(a,uint32(f+int32(uint32(a5)>>(uint(F)%32))&l))
jc= *_i32(a,uint32(b)+uint32(_consts[96]))
jd= *_i32(a,uint32(b)+uint32(_consts[97]))
*_i32(a,uint32(dh))=jd^a5
*_i32(a,uint32(dg))=jc^(i8+(i9^(ja+jb)))^a4
g=b+68
je= *_i32(a,uint32(b)+uint32(_consts[80]))
jf= *_i32(a,uint32(b)+uint32(_consts[81]))
jg= *_i32(a,uint32(b)+uint32(_consts[82]))
jh= *_i32(a,uint32(b)+uint32(_consts[83]))
ji= *_i32(a,uint32(b)+uint32(_consts[84]))
jj= *_i32(a,uint32(b)+uint32(_consts[85]))
jk= *_i32(a,uint32(b)+uint32(_consts[86]))
jl= *_i32(a,uint32(b)+uint32(_consts[87]))
jm= *_i32(a,uint32(b)+uint32(_consts[88]))
jn= *_i32(a,uint32(b)+uint32(_consts[89]))
jo= *_i32(a,uint32(b)+uint32(_consts[90]))
jp= *_i32(a,uint32(b)+uint32(_consts[91]))
jq= *_i32(a,uint32(b)+uint32(_consts[92]))
jr= *_i32(a,uint32(b)+uint32(_consts[93]))
js= *_i32(a,uint32(b)+uint32(_consts[94]))
jt= *_i32(a,uint32(df))
a6=js^jt
J=14
n=1020
ju= *_i32(a,uint32(g+int32(uint32(a6)>>(uint(J)%32))&n)+1024)
K=22
jv= *_i32(a,uint32(g+int32(uint32(a6)>>(uint(K)%32))&n))
L=6
jw= *_i32(a,uint32(g+int32(uint32(a6)>>(uint(L)%32))&n)+2048)
N=255
O=2
jx= *_i32(a,uint32(g+a6&N<<(uint(O)%32))+3072)
jy= *_i32(a,uint32(b)+uint32(_consts[95]))
jz= *_i32(a,uint32(de))
a7=ju+jv^jw+jx^(jy^jz)
jA= *_i32(a,uint32(g+int32(uint32(a7)>>(uint(J)%32))&n)+1024)
jB= *_i32(a,uint32(g+int32(uint32(a7)>>(uint(K)%32))&n))
jC= *_i32(a,uint32(g+int32(uint32(a7)>>(uint(L)%32))&n)+2048)
jD= *_i32(a,uint32(g+a7&N<<(uint(O)%32))+3072)
a8=jr^(jA+jB^jC+jD)^a6
jE= *_i32(a,uint32(g+int32(uint32(a8)>>(uint(J)%32))&n)+1024)
jF= *_i32(a,uint32(g+int32(uint32(a8)>>(uint(K)%32))&n))
jG= *_i32(a,uint32(g+int32(uint32(a8)>>(uint(L)%32))&n)+2048)
jH= *_i32(a,uint32(g+a8&N<<(uint(O)%32))+3072)
a9=jq^(jE+jF^jG+jH)^a7
jI= *_i32(a,uint32(g+int32(uint32(a9)>>(uint(J)%32))&n)+1024)
jJ= *_i32(a,uint32(g+int32(uint32(a9)>>(uint(K)%32))&n))
jK= *_i32(a,uint32(g+int32(uint32(a9)>>(uint(L)%32))&n)+2048)
jL= *_i32(a,uint32(g+a9&N<<(uint(O)%32))+3072)
ba=jp^(jI+jJ^jK+jL)^a8
jM= *_i32(a,uint32(g+int32(uint32(ba)>>(uint(J)%32))&n)+1024)
jN= *_i32(a,uint32(g+int32(uint32(ba)>>(uint(K)%32))&n))
jO= *_i32(a,uint32(g+int32(uint32(ba)>>(uint(L)%32))&n)+2048)
jP= *_i32(a,uint32(g+ba&N<<(uint(O)%32))+3072)
bb=jo^(jM+jN^jO+jP)^a9
jQ= *_i32(a,uint32(g+int32(uint32(bb)>>(uint(J)%32))&n)+1024)
jR= *_i32(a,uint32(g+int32(uint32(bb)>>(uint(K)%32))&n))
jS= *_i32(a,uint32(g+int32(uint32(bb)>>(uint(L)%32))&n)+2048)
jT= *_i32(a,uint32(g+bb&N<<(uint(O)%32))+3072)
bc=jn^(jQ+jR^jS+jT)^ba
jU= *_i32(a,uint32(g+int32(uint32(bc)>>(uint(J)%32))&n)+1024)
jV= *_i32(a,uint32(g+int32(uint32(bc)>>(uint(K)%32))&n))
jW= *_i32(a,uint32(g+int32(uint32(bc)>>(uint(L)%32))&n)+2048)
jX= *_i32(a,uint32(g+bc&N<<(uint(O)%32))+3072)
bd=jm^(jU+jV^jW+jX)^bb
jY= *_i32(a,uint32(g+int32(uint32(bd)>>(uint(J)%32))&n)+1024)
jZ= *_i32(a,uint32(g+int32(uint32(bd)>>(uint(K)%32))&n))
j0= *_i32(a,uint32(g+int32(uint32(bd)>>(uint(L)%32))&n)+2048)
j1= *_i32(a,uint32(g+bd&N<<(uint(O)%32))+3072)
be=jl^(jY+jZ^j0+j1)^bc
j2= *_i32(a,uint32(g+int32(uint32(be)>>(uint(J)%32))&n)+1024)
j3= *_i32(a,uint32(g+int32(uint32(be)>>(uint(K)%32))&n))
j4= *_i32(a,uint32(g+int32(uint32(be)>>(uint(L)%32))&n)+2048)
j5= *_i32(a,uint32(g+be&N<<(uint(O)%32))+3072)
bf=jk^(j2+j3^j4+j5)^bd
j6= *_i32(a,uint32(g+int32(uint32(bf)>>(uint(J)%32))&n)+1024)
j7= *_i32(a,uint32(g+int32(uint32(bf)>>(uint(K)%32))&n))
j8= *_i32(a,uint32(g+int32(uint32(bf)>>(uint(L)%32))&n)+2048)
j9= *_i32(a,uint32(g+bf&N<<(uint(O)%32))+3072)
bg=jj^(j6+j7^j8+j9)^be
ka= *_i32(a,uint32(g+int32(uint32(bg)>>(uint(J)%32))&n)+1024)
kb= *_i32(a,uint32(g+int32(uint32(bg)>>(uint(K)%32))&n))
kc= *_i32(a,uint32(g+int32(uint32(bg)>>(uint(L)%32))&n)+2048)
kd= *_i32(a,uint32(g+bg&N<<(uint(O)%32))+3072)
bh=ji^(ka+kb^kc+kd)^bf
ke= *_i32(a,uint32(g+int32(uint32(bh)>>(uint(J)%32))&n)+1024)
kf= *_i32(a,uint32(g+int32(uint32(bh)>>(uint(K)%32))&n))
kg= *_i32(a,uint32(g+int32(uint32(bh)>>(uint(L)%32))&n)+2048)
kh= *_i32(a,uint32(g+bh&N<<(uint(O)%32))+3072)
bi=jh^(ke+kf^kg+kh)^bg
ki= *_i32(a,uint32(g+int32(uint32(bi)>>(uint(J)%32))&n)+1024)
kj= *_i32(a,uint32(g+int32(uint32(bi)>>(uint(K)%32))&n))
kk= *_i32(a,uint32(g+int32(uint32(bi)>>(uint(L)%32))&n)+2048)
kl= *_i32(a,uint32(g+bi&N<<(uint(O)%32))+3072)
bj=jg^(ki+kj^kk+kl)^bh
km= *_i32(a,uint32(g+int32(uint32(bj)>>(uint(J)%32))&n)+1024)
kn= *_i32(a,uint32(g+int32(uint32(bj)>>(uint(K)%32))&n))
ko= *_i32(a,uint32(g+int32(uint32(bj)>>(uint(L)%32))&n)+2048)
kp= *_i32(a,uint32(g+bj&N<<(uint(O)%32))+3072)
bk=jf^(km+kn^ko+kp)^bi
kq= *_i32(a,uint32(g+int32(uint32(bk)>>(uint(J)%32))&n)+1024)
kr= *_i32(a,uint32(g+int32(uint32(bk)>>(uint(K)%32))&n))
ks= *_i32(a,uint32(g+int32(uint32(bk)>>(uint(L)%32))&n)+2048)
kt= *_i32(a,uint32(g+bk&N<<(uint(O)%32))+3072)
bl=je^(kq+kr^ks+kt)^bj
ku= *_i32(a,uint32(g+bl&N<<(uint(O)%32))+3072)
kv= *_i32(a,uint32(g+int32(uint32(bl)>>(uint(L)%32))&n)+2048)
kw= *_i32(a,uint32(g+int32(uint32(bl)>>(uint(J)%32))&n)+1024)
kx= *_i32(a,uint32(g+int32(uint32(bl)>>(uint(K)%32))&n))
ky= *_i32(a,uint32(b)+uint32(_consts[96]))
kz= *_i32(a,uint32(b)+uint32(_consts[97]))
*_i32(a,uint32(df))=kz^bl
*_i32(a,uint32(de))=ky^(ku+(kv^(kw+kx)))^bk
h=b+68
kA= *_i32(a,uint32(b)+uint32(_consts[80]))
kB= *_i32(a,uint32(b)+uint32(_consts[81]))
kC= *_i32(a,uint32(b)+uint32(_consts[82]))
kD= *_i32(a,uint32(b)+uint32(_consts[83]))
kE= *_i32(a,uint32(b)+uint32(_consts[84]))
kF= *_i32(a,uint32(b)+uint32(_consts[85]))
kG= *_i32(a,uint32(b)+uint32(_consts[86]))
kH= *_i32(a,uint32(b)+uint32(_consts[87]))
kI= *_i32(a,uint32(b)+uint32(_consts[88]))
kJ= *_i32(a,uint32(b)+uint32(_consts[89]))
kK= *_i32(a,uint32(b)+uint32(_consts[90]))
kL= *_i32(a,uint32(b)+uint32(_consts[91]))
kM= *_i32(a,uint32(b)+uint32(_consts[92]))
kN= *_i32(a,uint32(b)+uint32(_consts[93]))
kO= *_i32(a,uint32(b)+uint32(_consts[94]))
kP= *_i32(a,uint32(dd))
bm=kO^kP
P=14
o=1020
kQ= *_i32(a,uint32(h+int32(uint32(bm)>>(uint(P)%32))&o)+1024)
Q=22
kR= *_i32(a,uint32(h+int32(uint32(bm)>>(uint(Q)%32))&o))
R=6
kS= *_i32(a,uint32(h+int32(uint32(bm)>>(uint(R)%32))&o)+2048)
S=255
T=2
kT= *_i32(a,uint32(h+bm&S<<(uint(T)%32))+3072)
kU= *_i32(a,uint32(b)+uint32(_consts[95]))
kV= *_i32(a,uint32(dc))
bn=kQ+kR^kS+kT^(kU^kV)
kW= *_i32(a,uint32(h+int32(uint32(bn)>>(uint(P)%32))&o)+1024)
kX= *_i32(a,uint32(h+int32(uint32(bn)>>(uint(Q)%32))&o))
kY= *_i32(a,uint32(h+int32(uint32(bn)>>(uint(R)%32))&o)+2048)
kZ= *_i32(a,uint32(h+bn&S<<(uint(T)%32))+3072)
bo=kN^(kW+kX^kY+kZ)^bm
k0= *_i32(a,uint32(h+int32(uint32(bo)>>(uint(P)%32))&o)+1024)
k1= *_i32(a,uint32(h+int32(uint32(bo)>>(uint(Q)%32))&o))
k2= *_i32(a,uint32(h+int32(uint32(bo)>>(uint(R)%32))&o)+2048)
k3= *_i32(a,uint32(h+bo&S<<(uint(T)%32))+3072)
bp=kM^(k0+k1^k2+k3)^bn
k4= *_i32(a,uint32(h+int32(uint32(bp)>>(uint(P)%32))&o)+1024)
k5= *_i32(a,uint32(h+int32(uint32(bp)>>(uint(Q)%32))&o))
k6= *_i32(a,uint32(h+int32(uint32(bp)>>(uint(R)%32))&o)+2048)
k7= *_i32(a,uint32(h+bp&S<<(uint(T)%32))+3072)
bq=kL^(k4+k5^k6+k7)^bo
k8= *_i32(a,uint32(h+int32(uint32(bq)>>(uint(P)%32))&o)+1024)
k9= *_i32(a,uint32(h+int32(uint32(bq)>>(uint(Q)%32))&o))
la= *_i32(a,uint32(h+int32(uint32(bq)>>(uint(R)%32))&o)+2048)
lb= *_i32(a,uint32(h+bq&S<<(uint(T)%32))+3072)
br=kK^(k8+k9^la+lb)^bp
lc= *_i32(a,uint32(h+int32(uint32(br)>>(uint(P)%32))&o)+1024)
ld= *_i32(a,uint32(h+int32(uint32(br)>>(uint(Q)%32))&o))
le= *_i32(a,uint32(h+int32(uint32(br)>>(uint(R)%32))&o)+2048)
lf= *_i32(a,uint32(h+br&S<<(uint(T)%32))+3072)
bs=kJ^(lc+ld^le+lf)^bq
lg= *_i32(a,uint32(h+int32(uint32(bs)>>(uint(P)%32))&o)+1024)
lh= *_i32(a,uint32(h+int32(uint32(bs)>>(uint(Q)%32))&o))
li= *_i32(a,uint32(h+int32(uint32(bs)>>(uint(R)%32))&o)+2048)
lj= *_i32(a,uint32(h+bs&S<<(uint(T)%32))+3072)
bt=kI^(lg+lh^li+lj)^br
lk= *_i32(a,uint32(h+int32(uint32(bt)>>(uint(P)%32))&o)+1024)
ll= *_i32(a,uint32(h+int32(uint32(bt)>>(uint(Q)%32))&o))
lm= *_i32(a,uint32(h+int32(uint32(bt)>>(uint(R)%32))&o)+2048)
ln= *_i32(a,uint32(h+bt&S<<(uint(T)%32))+3072)
bu=kH^(lk+ll^lm+ln)^bs
lo= *_i32(a,uint32(h+int32(uint32(bu)>>(uint(P)%32))&o)+1024)
lp= *_i32(a,uint32(h+int32(uint32(bu)>>(uint(Q)%32))&o))
lq= *_i32(a,uint32(h+int32(uint32(bu)>>(uint(R)%32))&o)+2048)
lr= *_i32(a,uint32(h+bu&S<<(uint(T)%32))+3072)
bv=kG^(lo+lp^lq+lr)^bt
ls= *_i32(a,uint32(h+int32(uint32(bv)>>(uint(P)%32))&o)+1024)
lt= *_i32(a,uint32(h+int32(uint32(bv)>>(uint(Q)%32))&o))
lu= *_i32(a,uint32(h+int32(uint32(bv)>>(uint(R)%32))&o)+2048)
lv= *_i32(a,uint32(h+bv&S<<(uint(T)%32))+3072)
bw=kF^(ls+lt^lu+lv)^bu
lw= *_i32(a,uint32(h+int32(uint32(bw)>>(uint(P)%32))&o)+1024)
lx= *_i32(a,uint32(h+int32(uint32(bw)>>(uint(Q)%32))&o))
ly= *_i32(a,uint32(h+int32(uint32(bw)>>(uint(R)%32))&o)+2048)
lz= *_i32(a,uint32(h+bw&S<<(uint(T)%32))+3072)
bx=kE^(lw+lx^ly+lz)^bv
lA= *_i32(a,uint32(h+int32(uint32(bx)>>(uint(P)%32))&o)+1024)
lB= *_i32(a,uint32(h+int32(uint32(bx)>>(uint(Q)%32))&o))
lC= *_i32(a,uint32(h+int32(uint32(bx)>>(uint(R)%32))&o)+2048)
lD= *_i32(a,uint32(h+bx&S<<(uint(T)%32))+3072)
by=kD^(lA+lB^lC+lD)^bw
lE= *_i32(a,uint32(h+int32(uint32(by)>>(uint(P)%32))&o)+1024)
lF= *_i32(a,uint32(h+int32(uint32(by)>>(uint(Q)%32))&o))
lG= *_i32(a,uint32(h+int32(uint32(by)>>(uint(R)%32))&o)+2048)
lH= *_i32(a,uint32(h+by&S<<(uint(T)%32))+3072)
bz=kC^(lE+lF^lG+lH)^bx
lI= *_i32(a,uint32(h+int32(uint32(bz)>>(uint(P)%32))&o)+1024)
lJ= *_i32(a,uint32(h+int32(uint32(bz)>>(uint(Q)%32))&o))
lK= *_i32(a,uint32(h+int32(uint32(bz)>>(uint(R)%32))&o)+2048)
lL= *_i32(a,uint32(h+bz&S<<(uint(T)%32))+3072)
bA=kB^(lI+lJ^lK+lL)^by
lM= *_i32(a,uint32(h+int32(uint32(bA)>>(uint(P)%32))&o)+1024)
lN= *_i32(a,uint32(h+int32(uint32(bA)>>(uint(Q)%32))&o))
lO= *_i32(a,uint32(h+int32(uint32(bA)>>(uint(R)%32))&o)+2048)
lP= *_i32(a,uint32(h+bA&S<<(uint(T)%32))+3072)
bB=kA^(lM+lN^lO+lP)^bz
lQ= *_i32(a,uint32(h+bB&S<<(uint(T)%32))+3072)
lR= *_i32(a,uint32(h+int32(uint32(bB)>>(uint(R)%32))&o)+2048)
lS= *_i32(a,uint32(h+int32(uint32(bB)>>(uint(P)%32))&o)+1024)
lT= *_i32(a,uint32(h+int32(uint32(bB)>>(uint(Q)%32))&o))
lU= *_i32(a,uint32(b)+uint32(_consts[96]))
lV= *_i32(a,uint32(b)+uint32(_consts[97]))
*_i32(a,uint32(dd))=lV^bB
*_i32(a,uint32(dc))=lU^(lQ+(lR^(lS+lT)))^bA
dk=dj-1
if dk!=0{dj=dk
continue
}
break
break
}
l3= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l2)+24)=l3
l4= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l2)+16)=l4
l5= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l2)+8)=l5
l6= *_i64(a,uint32(b))
*_i64(a,uint32(l2))=l6
dl=32
base.MemoryFill(m,b+dl,int32(0),dl)
base.MemoryFill(m,b,int32(0),int32(32))
base.MemoryFill(m,b+68,int32(0),int32(4168))
m.G0=b+4240
return
}
func Fn25990(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,s,aC,aD,R,k,aE,S,T,U,V,t,W,X,Y,y int32
var aF,Z,aG,aa,z,A,ab,B,C,aH,aI,ac,aJ,ad,f,e int32
var ae,D,af,h,aK,ag,ah,l,ai,aL,i,aM,E,aN,aj,ak int32
var aO,c,g,n,al,am,an,F,G,ao,H,d,ap,aP,aq,I int32
var J int32
var ar int64
var o,p,K,u,as,v,q,j,r,w,L,at,x,N,au,av float32
var aw,ax,aQ,aR,aS,ay,az,O,P,Q,aA,aB float32
_=aK
b=0
s=int32(*_u16(a,uint32(l0)+80))
if s&65534!=16{goto n
}
aC= *_i32(a,uint32(l1)+8)
aD= *_i32(a,uint32(l0)+8)
if s==16{goto o
}
R= -1
p:if aC!=aD+R{return 0
}
n:k= *_i32(a,uint32(l1)+8)
if 16<uint32(k){f=b
goto c
}
if int32(1)<<(uint(k)%32)&70912==0{f=b
goto c
}
aE= *_i32(a,uint32(l1)+36)
if aE!=0{goto q
}
T= *_i32(a,uint32(l1)+12)
if T==6{goto r
}
U=T
s:if 9<uint32(U){f=b
goto c
}
t:if 8<uint32(k){goto u
}
V=1
v: *_i32(a,uint32(l2))=V
t= *_i32(a,uint32(l1)+12)
switch t-6{case 0:Z=2
goto w
case 1:y=1
goto h
default:}
if t&-2==8{goto x
}
W=3
if t==W{goto y
}
X=4
z:if t!=0{goto A
}
Y=3
B:y=Y
h:aF= *_i32(a,uint32(l1)+8)
Z=y<<(uint(base.B2i32(8<uint32(aF)))%32)
w:ar=0
*_i64(a,uint32(l2)+8)=ar
*_i64(a,uint32(l2)+16)=ar
*_i32(a,uint32(l2)+24)=0
*_i32(a,uint32(l2)+4)=Z
aG= *_i32(a,uint32(l1)+12)
switch aG{case 0:goto C
case 1:goto D
case 2:goto E
case 3:goto F
case 4:goto G
case 5:goto H
default:case 8:goto I
case 9:goto J
case 10:f=b
goto c
}
b:ac= -1
aJ= *_i32(a,uint32(l1)+8)
ad=int32(int64(ac<<(uint(aJ)%32))^int64(ac))
*_i32(a,uint32(l2)+28)=ad
*_f32(a,uint32(l2)+32)=base.F32_convert_i32_u(ad)
f=1
c:if f==0{J=b
goto e
}
e=l2+36
ae= *_i32(a,uint32(l0)+8)
if 16<uint32(ae){d=b
goto a
}
if int32(1)<<(uint(ae)%32)&70912==0{d=b
goto a
}
D= *_i32(a,uint32(l0)+12)
if 3<uint32(D-1){d=b
goto a
}
af= *_i32(a,uint32(l0)+16)
if 1<uint32(af){d=b
goto a
}
h=int32(*_u16(a,uint32(l0)+80))
aK=base.B2i32(17<uint32(h))
if 17<uint32(h){goto i
}
ag=int32(1)<<(uint(h)%32)
if ag&27656!=0{d=b
goto a
}
if ag&196864==0{goto i
}
if af==0{d=b
goto a
}
ah=h-10
if 4<uint32(ah&65535){goto f
}
if int32(base.Ui32(int32(27))>>(uint(ah)%32))&1!=0{d=b
goto a
}
f:l=l2+80
*_i32(a,uint32(l)+8)=0
*_i64(a,uint32(l))=0
switch D-2{case 0:ai=4
goto j
case 1:goto k
case 2:goto K
default:}
L:aL=m.G0
i=aL-16
m.G0=i
aM=int32(*_u16(a,uint32(l0)+80))
switch aM-1{case 0:g=27922720
goto d
default:O=float32(0.58699995)
P=float32(0.299)
Q=float32(0.114)
case 3:goto M
case 4:goto N
case 5:goto O
case 6:goto P
case 8:goto Q
case 11:goto R
}
l: *_f32(a,uint32(e))=P
*_f32(a,uint32(l2+40))=O
*_f32(a,uint32(l2+44))=Q
m.G0=i+16
n= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(e)+16)=n
al= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(e)+20)=al
if 8<uint32(n){goto S
}
am=1
T: *_i32(a,uint32(e)+12)=am
an= -1
F=int32(int64(an<<(uint(n)%32))^int64(an))
*_i32(a,uint32(e)+24)=F
if al==0{goto U
}
ao=F
aA=float32(0)
aB=base.F32_convert_i32_u(F)
V: *_f32(a,uint32(e)+36)=aB
*_f32(a,uint32(e)+28)=aA
*_f32(a,uint32(e)+40)=base.F32_convert_i32_s(ao)
H=1
*_f32(a,uint32(e)+32)=base.F32_convert_i32_s(H<<(uint(n-H)%32))
d=H
a:if d==0{J=b
goto e
}
*_i32(a,uint32(l2)+92)=0
ap=1
aP=int32(*_u16(a,uint32(l0)+80))
switch aP{case 0:I=ap
goto g
default:case 8:goto W
}
if s&65534==16{goto X
}
return 1
o:R= -2
goto p
r:if k!=8{f=b
goto c
}
goto t
q:if k!=16{f=b
goto c
}
S= *_i32(a,uint32(l1)+12)
if S!=6{U=S
goto s
}
f=b
goto c
u:V=2
goto v
x:y=2
goto h
y:X=W
goto z
A:Y=X
goto B
J:aI= *_i32(a,uint32(l2))
*_i32(a,uint32(l2)+24)=aI
goto b
I:aH= *_i32(a,uint32(l2))
*_i32(a,uint32(l2)+20)=aH
goto b
H:C= *_i32(a,uint32(l2))
*_i32(a,uint32(l2)+16)=C
*_i32(a,uint32(l2)+12)=C<<1
*_i32(a,uint32(l2)+8)=C*3
goto b
G:B= *_i32(a,uint32(l2))
*_i32(a,uint32(l2)+12)=B
*_i32(a,uint32(l2)+20)=B*3
*_i32(a,uint32(l2)+8)=B<<1
goto b
F:ab= *_i32(a,uint32(l2))
*_i32(a,uint32(l2)+12)=ab
*_i32(a,uint32(l2)+8)=ab<<1
goto b
E:A= *_i32(a,uint32(l2))
*_i32(a,uint32(l2)+8)=A
*_i32(a,uint32(l2)+16)=A*3
*_i32(a,uint32(l2)+12)=A<<1
goto b
D:z= *_i32(a,uint32(l2))
*_i32(a,uint32(l2)+12)=z
*_i32(a,uint32(l2)+20)=z*3
*_i32(a,uint32(l2)+16)=z<<1
goto b
C:aa= *_i32(a,uint32(l2))
*_i32(a,uint32(l2)+12)=aa
*_i32(a,uint32(l2)+16)=aa<<1
goto b
e:return J
i:if 17<uint32(h){d=b
goto a
}
if h!=0{goto f
}
switch D-1{case 0,3:goto f
default:d=b
goto a
}
j: *_i32(a,uint32(l+ai))=1
goto L
k: *_i32(a,uint32(l)+4)=1
ai=8
goto j
K: *_i32(a,uint32(l))=1
goto k
d:ay= *_f32(a,uint32(g)+8)
az= *_f32(a,uint32(g)+12)
O=base.F32_sub(base.F32_sub(float32(1),ay),az)
P=ay
Q=az
goto l
Q:g=27922800
goto d
P:g=27922784
goto d
O:g=27922768
goto d
N:g=27922752
goto d
M:g=27922736
goto d
R:E=i+4
aN=int32(*_u16(a,uint32(l0)+76))
aj=aN-1
ak=aj&65535
if 21<uint32(ak){c=27922280
goto m
}
if int32(base.Ui32(int32(2101241))>>(uint(ak)%32))&1==0{c=27922280
goto m
}
aO= *_i32(a,uint32(aj&65535<<2)+uint32(_consts[98]))
c=aO+8
m:o= *_f32(a,uint32(c)+20)
p=float32(1)
K= *_f32(a,uint32(c)+24)
u= *_f32(a,uint32(c)+28)
as=base.F32_sub(p,base.F32_add(K,u))
v= *_f32(a,uint32(c))
q= *_f32(a,uint32(c)+12)
j= *_f32(a,uint32(c)+8)
r= *_f32(a,uint32(c)+4)
w=base.F32_sub(p,base.F32_add(j,q))
L=base.F32_sub(p,base.F32_add(v,r))
at=base.F32_sub(base.F32_mul(r,w),base.F32_mul(q,L))
x= *_f32(a,uint32(c)+16)
N=base.F32_sub(p,base.F32_add(x,o))
au=base.F32_sub(base.F32_mul(q,N),base.F32_mul(o,w))
av=base.F32_mul(u,base.F32_add(base.F32_mul(x,at),base.F32_add(base.F32_mul(v,au),base.F32_mul(j,base.F32_sub(base.F32_mul(o,L),base.F32_mul(r,N))))))
aw=base.F32_div(base.F32_mul(o,base.F32_add(base.F32_mul(as,base.F32_sub(base.F32_mul(v,q),base.F32_mul(j,r))),base.F32_add(base.F32_mul(K,at),base.F32_mul(u,base.F32_sub(base.F32_mul(j,L),base.F32_mul(v,w)))))),av)
*_f32(a,uint32(E)+8)=aw
ax=base.F32_div(base.F32_mul(r,base.F32_add(base.F32_mul(as,base.F32_sub(base.F32_mul(j,o),base.F32_mul(x,q))),base.F32_add(base.F32_mul(K,au),base.F32_mul(u,base.F32_sub(base.F32_mul(x,w),base.F32_mul(j,N)))))),av)
*_f32(a,uint32(E))=ax
*_f32(a,uint32(E)+4)=base.F32_sub(base.F32_sub(p,ax),aw)
aQ= *_f32(a,uint32(i)+12)
aR= *_f32(a,uint32(i)+8)
aS= *_f32(a,uint32(i)+4)
O=aR
P=aS
Q=aQ
goto l
S:am=2
goto T
U:G=n-8
ao=int32(224)<<(uint(G)%32)
aA=base.F32_convert_i32_s(int32(16)<<(uint(G)%32))
aB=base.F32_convert_i32_s(int32(219)<<(uint(G)%32))
goto V
g: *_i32(a,uint32(l2)+44)=0
*_i64(a,uint32(l2)+36)=0
*_i32(a,uint32(l2)+92)=I
J=ap
goto e
W:I=2
goto g
X:if s==16{goto Y
}
aq=4
Z:I=aq
goto g
Y:aq=3
goto Z
}
func Fn29085(m*base.Module,l0 int32){a:=m.M
var h,o,p,w,k,b,q,c,d,g,r,l,i,x,y,z int32
var A int32
var s,j,t,e,n,f,u,v int64
h=258796
for{if h!=259048{o=36
base.MemoryCopy(m,l0+h,int32(25358896),o)
h=h+o
continue
}
break
break
}
p=0
*_u8(a,uint32(l0)+uint32(_consts[99]))=uint8(p)
w= *_i32(a,uint32(l0)+uint32(_consts[100]))
Fn29673(m,l0,w)
a=m.M
base.MemoryFill(m,l0+262640,p,int32(332))
s=8589934594400
*_i64(a,uint32(l0)+uint32(_consts[101]))=s
j=8589934594000
*_i64(a,uint32(l0)+uint32(_consts[102]))=j
t=9448928052200
*_i64(a,uint32(l0)+uint32(_consts[103]))=t
e=4294967297000
*_i64(a,uint32(l0)+uint32(_consts[104]))=e
*_i64(a,uint32(l0)+uint32(_consts[105]))=e
*_i64(a,uint32(l0)+uint32(_consts[106]))=e
*_i64(a,uint32(l0)+uint32(_consts[107]))=e
*_i64(a,uint32(l0)+uint32(_consts[108]))=4724464026600
*_i64(a,uint32(l0)+uint32(_consts[109]))=e
*_i64(a,uint32(l0)+uint32(_consts[110]))=4294967296300
n=1288490189100
*_i64(a,uint32(l0)+uint32(_consts[111]))=n
*_i64(a,uint32(l0)+uint32(_consts[112]))=n
*_i64(a,uint32(l0)+uint32(_consts[113]))=n
*_i64(a,uint32(l0)+uint32(_consts[114]))=s
k=1200
*_i32(a,uint32(l0)+uint32(_consts[115]))=k
b=1500
*_i32(a,uint32(l0)+uint32(_consts[116]))=b
*_i64(a,uint32(l0)+uint32(_consts[117]))=4294967297100
*_i64(a,uint32(l0)+uint32(_consts[118]))=3865470567200
*_i64(a,uint32(l0)+uint32(_consts[119]))=e
*_i64(a,uint32(l0)+uint32(_consts[120]))=e
*_i64(a,uint32(l0)+uint32(_consts[121]))=e
*_i64(a,uint32(l0)+uint32(_consts[122]))=e
*_i64(a,uint32(l0)+uint32(_consts[123]))=j
*_i64(a,uint32(l0)+uint32(_consts[124]))=j
*_i64(a,uint32(l0)+uint32(_consts[125]))=6442450946400
*_i64(a,uint32(l0)+uint32(_consts[126]))=5153960757950
*_i64(a,uint32(l0)+uint32(_consts[127]))=6571299964750
*_i32(a,uint32(l0)+uint32(_consts[128]))=b
f=5153960757700
*_i64(a,uint32(l0)+uint32(_consts[129]))=f
*_i64(a,uint32(l0)+uint32(_consts[130]))=8031588845220
*_i32(a,uint32(l0)+uint32(_consts[131]))=b
*_i64(a,uint32(l0)+uint32(_consts[132]))=6442450945800
*_i64(a,uint32(l0)+uint32(_consts[133]))=6442450946000
*_i64(a,uint32(l0)+uint32(_consts[134]))=7301444404900
*_i64(a,uint32(l0)+uint32(_consts[135]))=5669356833720
*_i64(a,uint32(l0)+uint32(_consts[136]))=6442450945500
*_i64(a,uint32(l0)+uint32(_consts[137]))=8761733285540
q=2250
*_i32(a,uint32(l0)+uint32(_consts[138]))=q
c=2000
*_i32(a,uint32(l0)+uint32(_consts[139]))=c
*_i32(a,uint32(l0)+uint32(_consts[140]))=b
*_i32(a,uint32(l0)+uint32(_consts[141]))=k
*_i32(a,uint32(l0)+uint32(_consts[142]))=1360
*_i32(a,uint32(l0)+uint32(_consts[143]))=b
d=1700
*_i32(a,uint32(l0)+uint32(_consts[144]))=d
*_i32(a,uint32(l0)+uint32(_consts[145]))=b
*_i32(a,uint32(l0)+uint32(_consts[146]))=k
*_i32(a,uint32(l0)+uint32(_consts[147]))=q
g=2400
*_i32(a,uint32(l0)+uint32(_consts[148]))=g
*_i32(a,uint32(l0)+uint32(_consts[149]))=d
*_i32(a,uint32(l0)+uint32(_consts[150]))=b
*_i32(a,uint32(l0)+uint32(_consts[151]))=d
*_i32(a,uint32(l0)+uint32(_consts[152]))=b
*_i64(a,uint32(l0)+uint32(_consts[153]))=f
*_i32(a,uint32(l0)+uint32(_consts[154]))=c
*_i32(a,uint32(l0)+uint32(_consts[155]))=1870
*_i32(a,uint32(l0)+uint32(_consts[156]))=b
*_i32(a,uint32(l0)+uint32(_consts[157]))=d
*_i32(a,uint32(l0)+uint32(_consts[158]))=b
*_i64(a,uint32(l0)+uint32(_consts[159]))=f
*_i32(a,uint32(l0)+uint32(_consts[160]))=c
*_i32(a,uint32(l0)+uint32(_consts[161]))=d
*_i32(a,uint32(l0)+uint32(_consts[162]))=b
*_i32(a,uint32(l0)+uint32(_consts[163]))=d
r=1800
*_i32(a,uint32(l0)+uint32(_consts[164]))=r
*_i64(a,uint32(l0)+uint32(_consts[165]))=f
*_i32(a,uint32(l0)+uint32(_consts[166]))=c
*_i32(a,uint32(l0)+uint32(_consts[167]))=d
*_i32(a,uint32(l0)+uint32(_consts[168]))=b
*_i32(a,uint32(l0)+uint32(_consts[169]))=d
*_i32(a,uint32(l0)+uint32(_consts[170]))=b
*_i64(a,uint32(l0)+uint32(_consts[171]))=f
*_i32(a,uint32(l0)+uint32(_consts[172]))=c
*_i32(a,uint32(l0)+uint32(_consts[173]))=d
*_i32(a,uint32(l0)+uint32(_consts[174]))=b
*_i32(a,uint32(l0)+uint32(_consts[175]))=d
*_i32(a,uint32(l0)+uint32(_consts[176]))=b
*_i64(a,uint32(l0)+uint32(_consts[177]))=6184752908740
*_i32(a,uint32(l0)+uint32(_consts[178]))=c
*_i32(a,uint32(l0)+uint32(_consts[179]))=d
*_i32(a,uint32(l0)+uint32(_consts[180]))=b
*_i32(a,uint32(l0)+uint32(_consts[181]))=d
*_i32(a,uint32(l0)+uint32(_consts[182]))=b
*_i64(a,uint32(l0)+uint32(_consts[183]))=f
*_i32(a,uint32(l0)+uint32(_consts[184]))=c
*_i32(a,uint32(l0)+uint32(_consts[185]))=d
*_i32(a,uint32(l0)+uint32(_consts[186]))=b
*_i32(a,uint32(l0)+uint32(_consts[187]))=d
*_i32(a,uint32(l0)+uint32(_consts[188]))=c
*_i64(a,uint32(l0)+uint32(_consts[189]))=6871947676350
*_i32(a,uint32(l0)+uint32(_consts[190]))=c
l=2640
*_i32(a,uint32(l0)+uint32(_consts[191]))=l
*_i32(a,uint32(l0)+uint32(_consts[192]))=c
i=2200
*_i32(a,uint32(l0)+uint32(_consts[193]))=i
*_i32(a,uint32(l0)+uint32(_consts[194]))=c
u=6871947676800
*_i64(a,uint32(l0)+uint32(_consts[195]))=u
*_i32(a,uint32(l0)+uint32(_consts[196]))=g
*_i32(a,uint32(l0)+uint32(_consts[197]))=i
*_i32(a,uint32(l0)+uint32(_consts[198]))=r
*_i32(a,uint32(l0)+uint32(_consts[199]))=i
*_i32(a,uint32(l0)+uint32(_consts[200]))=g
*_i64(a,uint32(l0)+uint32(_consts[201]))=7559142444160
*_i32(a,uint32(l0)+uint32(_consts[202]))=g
*_i32(a,uint32(l0)+uint32(_consts[203]))=1760
*_i32(a,uint32(l0)+uint32(_consts[204]))=c
*_i32(a,uint32(l0)+uint32(_consts[205]))=l
*_i32(a,uint32(l0)+uint32(_consts[206]))=c
*_i64(a,uint32(l0)+uint32(_consts[207]))=u
*_i32(a,uint32(l0)+uint32(_consts[208]))=g
*_i32(a,uint32(l0)+uint32(_consts[209]))=i
*_i32(a,uint32(l0)+uint32(_consts[210]))=c
*_i32(a,uint32(l0)+uint32(_consts[211]))=1980
*_i64(a,uint32(l0)+uint32(_consts[212]))=10737418242500
v=8589934594500
*_i64(a,uint32(l0)+uint32(_consts[213]))=v
*_i64(a,uint32(l0)+uint32(_consts[214]))=v
*_i64(a,uint32(l0)+uint32(_consts[215]))=7730941134800
*_i64(a,uint32(l0)+uint32(_consts[216]))=j
*_i64(a,uint32(l0)+uint32(_consts[217]))=t
*_i64(a,uint32(l0)+uint32(_consts[218]))=4294967299200
*_i32(a,uint32(l0)+uint32(_consts[219]))=l
x=4
*_u8(a,uint32(l0)+uint32(_consts[220]))=uint8(x)
y=int32(*_u8(a,uint32(l0)+uint32(_consts[221])))
z=int32(*_u8(a,uint32(l0)+uint32(_consts[222])))
A=y|z
*_u8(a,uint32(l0)+uint32(_consts[223]))=uint8(A)
return
}
func Fn29780(m*base.Module,l0 int32,l1 int32,l2 int32,l3 float32,l4 int32,l5 int32){a:=m.M
var cj,b,ck,aN,aO,aP,aQ,o,h,cl,aR,N,i,cm,cn,co int32
var aS,cp,cq,aT,d,cr,cs,aU,aV,aW,O,P,p,Q,R,ct int32
var cu,aX,aY,e,q,cv,cw,aZ,a0,r,a1,a2,a3,a4,S,T int32
var s,a5,U,l,n,V,a6,W,a7,a8,cx,t,a9,X,cy,ba int32
var bb,bc,bd,cz,be,cA,bf,bg,bh,Y,bi,bj,Z,bk,aa,j int32
var cB,bl,bm,ab,u,ac,v,cC,bn,bo,ad,bp,bq,br,bs,bt int32
var ae,af,ag,ah,c,ai,cD,f,bu,bv,bw,aj,bx,by,bz,cE int32
var bA,bB,cF,bC,cG,bD,bE,bF,ak,bG,bH,al,bI,am,bJ,k int32
var cH,bK,bL,an,w,ao,x,cI,bM,bN,y,bO,bP,z,bQ,cJ int32
var A,cK,ap,cL,aq,bR,ar,g,B,as,at,bS,C,bT,bU,bV int32
var bW,cM,cN,D,au,bX,bY,E,av,bZ,aw,ax,ay,b0,az,aA int32
var aB,b1,b2,b3,b4,cO,cP,F,aC,b5,b6,aD,aE,aF,b7,G int32
var aG,cQ int32
var aH,H,b8,b9,cR,ca,cS,cT,aI,aJ,I,cb,cc,cU,cd,cV float32
var cW,aK,J,ce,cf,cX,cg,cY,cZ,aL,c0,c1,c2,c3,aM,c4 float32
var c5,c6,K,c7,c8,ch,ci,c9 float32
var L int64
_,_,_=cB,cH,cJ
cj=m.G0
b=cj-160
m.G0=b
base.MemoryFill(m,b+32,int32(0),int32(128))
ck=int32(*_u8(a,uint32(l1)+uint32(_consts[224])))
aN= *_i32(a,uint32(l0)+uint32(_consts[225]))
aO=31
aP=3
aQ=l0+l5*1336
o= *_i32(a,uint32(aQ)+244)
h=(ck+aN&(aN>>(uint(aO)%32))>>(uint(aP)%32))>>(uint(o)%32)
cl=int32(*_u8(a,uint32(l1)+uint32(_consts[226])))
aR= *_i32(a,uint32(l0)+uint32(_consts[227]))
N= *_i32(a,uint32(aQ)+248)
i=(cl+aR&(aR>>(uint(aO)%32))>>(uint(aP)%32))>>(uint(N)%32)
cm=int32(*_u8(a,uint32(l0+l5)+uint32(_consts[228])))
if cm==1{goto i
}
aY=l0+l5*72
e= *_i32(a,uint32(aY)+40)
q= *_i32(a,uint32(aY)+24)
cv= *_i32(a,uint32(l0)+uint32(_consts[229]))
cw=int32(*_u8(a,uint32(cv)+140))
if cw&8!=0{goto j
}
ad=1
bp=2
if i<=bp{goto k
}
bq=i
l:br=2
if h<=br{goto m
}
bs=h
n:bt=1
aK=float32(0.1)
ae=q
af=e+q-ad
ag=bt
ah=e<<(uint(ad)%32)+q-ad
o:if ag==bq-1{aL=aK
goto a
}
c=1
J=aK
b:if c==bs-bt{goto p
}
ai=c+ae
cD=int32(*_u8(a,uint32(ai)))
f=1
bu=int32(*_u8(a,uint32(ai-f)))
bv=int32(*_u8(a,uint32(ai+f)))
bw=cD<<(uint(f)%32)+bu+bv
aj=c+ah
bx=int32(*_u8(a,uint32(aj)))
by=2
bz=int32(*_u8(a,uint32(aj+by)))
cE=int32(*_u8(a,uint32(aj+f)))
bA=bx+bz+cE<<(uint(f)%32)
bB=c+af
cF=int32(*_u8(a,uint32(bB+by)))
bC=cF<<(uint(f)%32)+bv+bz
cG=int32(*_u8(a,uint32(bB)))
bD=cG<<(uint(f)%32)+bu+bx
bE=base.B2i32(bC!=bD)
bF=0
if base.B2i32(bE==bF)&base.B2i32(bw==bA)==bF{goto q
}
r:c=c+1
goto b
a:y=0
s:if base.B2i32(y==128)==0{goto t
}
bP=1
z=0
u:if base.B2i32(z==128)==0{goto v
}
L=0
*_i64(a,uint32(b)+24)=L
*_i64(a,uint32(b)+16)=L
*_i64(a,uint32(b)+8)=L
*_i64(a,uint32(b))=L
cJ=25621792
A=0
cK=m.G0
ap=cK-1024
m.G0=ap
cL= *(*int32)(unsafe.Add(a,_consts[230]))
aq= *(*int32)(unsafe.Add(a,_consts[231]))
if A<aq{goto w
}
bR=A
x:ar=b+32
g=cL
B=A
as=A
y:if B==bR{goto z
}
az=0
aA=B<<2
aB= *_i32(a,uint32(aA)+uint32(_consts[232]))
if az<aB{goto A
}
b1=az
B:b2=0
if b2<g{goto C
}
b3=b2
D:b4=ap+as<<9
cO= *_i32(a,uint32(aA)+uint32(_consts[233]))
cP= *_i32(a,uint32(aA)+uint32(_consts[234]))
F=az
aC=cP
E:if F==b1{goto F
}
b6=F<<2
c6= *_f32(a,uint32(cO+b6))
aD=b3
aE=ar
K=c6
aF=aC
G:if aD!=0{goto H
}
ch=float32(0)
if base.F32_gt(K,ch)!=0{goto I
}
ci=ch
J: *_f32(a,uint32(b4+b6))=ci
F=F+1
aC=aC+g<<2
goto E
i:cn= *_i32(a,uint32(l0)+uint32(_consts[235]))
co=int32(*_u8(a,uint32(l2)+uint32(_consts[224])))
aS=int32(uint32(co)>>(uint(o)%32))
cp= *_i32(a,uint32(l0)+224)
cq=int32(*_u8(a,uint32(l2)+uint32(_consts[236])))
aT=1
d=2
cr= *_i32(a,uint32(l0)+228)
cs=int32(*_u8(a,uint32(l2)+uint32(_consts[237])))
if i<=d{goto K
}
aU=i
L:aV=2
if h<=aV{goto M
}
aW=h
N:O=cn+(aS*(cp&(cq-aT)<<(uint(d-N)%32)<<(uint(d)%32)+4)+l5<<16+cr&(cs-aT)<<(uint(d-o)%32)<<(uint(d)%32))
P=1
aH=float32(0.1)
O:if P==aU-1{aL=aH
goto a
}
p=0
H=aH
P:if p==aW<<2-8{goto Q
}
Q=p+O
R=int32(*_u16(a,uint32(Q+4)))
if R==0{aI=H
goto c
}
b8=base.F32_convert_i32_u(R)
b9=base.F32_add(H,b8)
ct=int32(*_u8(a,uint32(Q+7)))
if ct==1{goto R
}
cu=int32(*_i8(a,uint32(Q+6)))
aX=b+32+cu<<2
cT= *_f32(a,uint32(aX))
*_f32(a,uint32(aX))=base.F32_add(cT,b8)
aI=b9
c:p=p+4
H=aI
goto P
K:aU=d
goto L
M:aW=aV
goto N
Q:O=O+aS<<(uint(d)%32)
P=P+1
aH=H
goto O
R:cR= *_f32(a,uint32(b)+32)
ca=base.F32_convert_i32_u(int32(uint32(R)>>1))
*_f32(a,uint32(b)+32)=base.F32_add(cR,ca)
cS= *_f32(a,uint32(b)+156)
*_f32(a,uint32(b)+156)=base.F32_add(cS,ca)
aI=b9
goto c
j:aZ=2
if h<=aZ{goto S
}
a0=h
T:r=2
a1=1
a2=e<<(uint(a1)%32)
if i<=r{goto U
}
a3=i
V:a4=1
aJ=float32(0.1)
S=q<<(uint(a1)%32)-r
T=a4
W:if T==a3-a4{aL=aJ
goto a
}
s=1
I=aJ
d:a5=1
U=s<<(uint(a5)%32)
l=S
n=s+a5
X:if n==a0{goto Y
}
V=l+(e<<(uint(r)%32)+U)
a6=int32(*_u16(a,uint32(V)))
W=4
a7=int32(*_u16(a,uint32(V+W)))
a8=2
cx=int32(*_u16(a,uint32(V+a8)))
t=1
a9=a6+a7+cx<<(uint(t)%32)
X=l+U
cy=int32(*_u16(a,uint32(X+a8)))
ba=int32(*_u16(a,uint32(X)))
bb=int32(*_u16(a,uint32(X+W)))
bc=cy<<(uint(t)%32)+ba+bb
bd=l+(U+a2)
cz=int32(*_u16(a,uint32(bd+W)))
be=cz<<(uint(t)%32)+bb+a7
cA=int32(*_u16(a,uint32(bd)))
bf=cA<<(uint(t)%32)+ba+a6
bg=base.B2i32(be!=bf)
bh=0
if base.B2i32(bg==bh)&base.B2i32(bc==a9)==bh{goto Z
}
aa:l=l+2
n=n+1
goto X
S:a0=aZ
goto T
U:a3=r
goto V
ab:cb=base.F32_convert_i32_u(aa)
cc=base.F32_add(I,cb)
if bg==0{goto ac
}
j=base.I32_div_s(Y<<16,Z)
if j< -72302{goto ad
}
if j< -3193{goto ae
}
cB=base.B2i32(j<59426)
if j<59426{goto af
}
bl=31
ag:if j<59426{goto ah
}
bm=24
ai:ab=bl
u=bm
e:ac=u<<2+25620608
v=u
aj:if uint32(ab)<uint32(v){goto ak
}
cC= *_i32(a,uint32(ac))
if j<=cC{bn=v
goto f
}
ac=ac+4
v=v+1
goto aj
Y:aJ=I
S=S+a2
T=T+1
goto W
Z:Y=a9-bc
bi=31
bj=Y>>(uint(bi)%32)
Z=be-bf
bk=Z>>(uint(bi)%32)
aa=Y^bj-bj+(Z^bk-bk)
if aa!=0{goto ab
}
goto aa
ac:cU= *_f32(a,uint32(b)+32)
cd=base.F32_convert_i32_u(int32(uint32(aa)>>1))
*_f32(a,uint32(b)+32)=base.F32_add(cU,cd)
cV= *_f32(a,uint32(b)+156)
*_f32(a,uint32(b)+156)=base.F32_add(cV,cd)
s=n
I=cc
goto d
al:bo=b+32+bn<<2
cW= *_f32(a,uint32(bo))
*_f32(a,uint32(bo))=base.F32_add(cW,cb)
s=n
I=cc
goto d
ad:ab=7
u=0
goto e
ae:ab=15
u=8
goto e
af:bl=23
goto ag
ah:bm=16
goto ai
f:goto al
ak:bn=31
goto f
k:bq=bp
goto l
m:bs=br
goto n
p:aK=J
ae=e+ae
af=e+af
ag=ag+1
ah=e+ah
goto o
am:bJ=c+1
ce=base.F32_convert_i32_u(am)
cf=base.F32_add(J,ce)
if bE==0{goto an
}
k=base.I32_div_s(ak<<16,al)
if k< -72302{goto ao
}
if k< -3193{goto ap
}
cH=base.B2i32(k<59426)
if k<59426{goto aq
}
bK=31
ar:if k<59426{goto as
}
bL=24
at:an=bK
w=bL
g:ao=w<<2+25620608
x=w
au:if uint32(an)<uint32(x){goto av
}
cI= *_i32(a,uint32(ao))
if k<=cI{bM=x
goto h
}
ao=ao+4
x=x+1
goto au
q:ak=bA-bw
bG=31
bH=ak>>(uint(bG)%32)
al=bC-bD
bI=al>>(uint(bG)%32)
am=ak^bH-bH+(al^bI-bI)
if am!=0{goto am
}
goto r
an:cX= *_f32(a,uint32(b)+32)
cg=base.F32_convert_i32_u(int32(uint32(am)>>1))
*_f32(a,uint32(b)+32)=base.F32_add(cX,cg)
cY= *_f32(a,uint32(b)+156)
*_f32(a,uint32(b)+156)=base.F32_add(cY,cg)
c=bJ
J=cf
goto b
aw:bN=b+32+bM<<2
cZ= *_f32(a,uint32(bN))
*_f32(a,uint32(bN))=base.F32_add(cZ,ce)
c=bJ
J=cf
goto b
ao:an=7
w=0
goto g
ap:an=15
w=8
goto g
aq:bK=23
goto ar
as:bL=16
goto at
h:goto aw
av:bM=31
goto h
t:bO=b+32+y
c0= *_f32(a,uint32(bO))
*_f32(a,uint32(bO))=base.F32_div(c0,aL)
y=y+4
goto s
v:bQ=b+32+z
c1= *_f32(a,uint32(bQ))
*_f32(a,uint32(bQ))=base.F32_mul(c1,base.F32_convert_i32_s((N+bP)*(o+bP)))
z=z+4
goto u
ax:G=0
aG=b
ay:if G!=8{goto az
}
m.G0=b+160
return
w:bR=aq
goto x
z:at=0
if at<g{goto aA
}
bS=at
aB:C= *(*int32)(unsafe.Add(a,_consts[238]))
bT=0
if bT<C{goto aC
}
bU=bT
aD:bV=2
bW=aq<<(uint(bV)%32)
cM= *_i32(a,uint32(bW)+uint32(_consts[233]))
cN= *_i32(a,uint32(bW)+uint32(_consts[234]))
D=at
au=cN
aE:if D==bU{goto aF
}
bZ=D<<2
c3= *_f32(a,uint32(cM+bZ))
aw=bS
ax=ar
aM=c3
ay=au
aG:if aw!=0{goto aH
}
*_f32(a,uint32(b+bZ))=aM
D=D+1
au=au+g<<(uint(bV)%32)
goto aE
aA:bS=g
goto aB
aC:bU=C
goto aD
aF:bX=0
if bX<C{goto aI
}
bY=bX
aJ:E=b
av=bY
aK:if av!=0{goto aL
}
m.G0=ap+1024
goto ax
aI:bY=C
goto aJ
aL:c2= *_f32(a,uint32(E))
*_f32(a,uint32(E))=base.F32_mul(base.F32_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_add(base.F64_promote_f32(base.F32_mul(c2,float32(512))),float64(0.5)))),float32(0.001953125))
E=E+4
av=av-1
goto aK
aH:c4= *_f32(a,uint32(ay))
c5= *_f32(a,uint32(ax))
b0=4
aw=aw-1
ax=ax+b0
aM=base.F32_add(base.F32_mul(c4,c5),aM)
ay=ay+b0
goto aG
A:b1=aB
goto B
C:b3=g
goto D
F:b5=1
ar=b4
g=aB
B=B+b5
as=as^b5
goto y
H:c7= *_f32(a,uint32(aF))
c8= *_f32(a,uint32(aE))
b7=4
aD=aD-1
aE=aE+b7
K=base.F32_add(base.F32_mul(c7,c8),K)
aF=aF+b7
goto G
I:ci=K
goto J
az:c9= *_f32(a,uint32(aG))
if base.F32_ge(l3,c9)!=0{goto aM
}
aN:G=G+1
aG=aG+4
goto ay
aM:cQ=1
*_u8(a,uint32(G+(l4+1)))=uint8(cQ)
goto aN
}
func Fn30357(m*base.Module,l0 int32){a:=m.M
var af,E,F,ag,ah,ai,G,H,j,k,aj,ak,I,al,am,an int32
var l,d,J,ao,ap,aq,K,n,e,L,N,ar,as,at,O,o int32
var f,P,Q,au,av,aw,h,b,R,S,ax,ay,az,p,z,c int32
var T,U,aA,aB,aC,i,q,V,aD,aE,aF,aG,W,r,X,g int32
var s,Y,A,B,t,Z,aH,aI int32
var aa,C,D,u,v,w,x,ab,ac,y,ad,ae int64
af= *_i32(a,uint32(l0)+40)
switch af{case 0:goto c
case 1:goto d
case 2,6,7,8,9,10,11,12,13,14,15:goto e
case 3:goto f
case 4:goto g
case 5:goto h
default:}
Z= *_i32(a,uint32(l0))
*_i32(a,uint32(Z)+20)=9
aH= *_i32(a,uint32(Z))
m.T0[aH].(func(*base.Module,int32))(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
return
c:T= *_i32(a,uint32(l0)+20)
if T!=100{goto i
}
j:i=0
*_i32(a,uint32(l0)+220)=i
*_i32(a,uint32(l0)+208)=i
*_i32(a,uint32(l0)+64)=i
q= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+60)=q
if uint32(q-11)<=4294967285{goto k
}
r=q
l:X= *_i32(a,uint32(l0)+68)
if r!=1{goto m
}
B=i
n:t=X+B*84
*_i32(a,uint32(t)+24)=0
*_i64(a,uint32(t)+16)=0
*_i64(a,uint32(t)+8)=4294967297
*_i32(a,uint32(t))=B
b:return
h:R= *_i32(a,uint32(l0)+20)
if R!=100{goto o
}
p:p=1
*_i32(a,uint32(l0)+220)=p
z=0
*_i32(a,uint32(l0)+208)=z
*_i64(a,uint32(l0)+60)=21474836484
c= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(c)+276)=z
ab=0
*_i64(a,uint32(c)+268)=ab
ac=8589934594
*_i64(a,uint32(c)+260)=ac
*_i32(a,uint32(c)+252)=4
*_i32(a,uint32(c)+192)=p
y=4294967297
*_i64(a,uint32(c)+184)=y
*_i64(a,uint32(c)+176)=y
*_i32(a,uint32(c)+168)=3
*_i32(a,uint32(c)+108)=p
*_i64(a,uint32(c)+100)=y
*_i64(a,uint32(c)+92)=y
*_i32(a,uint32(c)+84)=2
*_i32(a,uint32(c)+24)=z
*_i64(a,uint32(c)+16)=ab
*_i64(a,uint32(c)+8)=ac
*_i32(a,uint32(c))=p
return
g:P= *_i32(a,uint32(l0)+20)
if P!=100{goto q
}
r: *_i32(a,uint32(l0)+220)=1
h=0
*_i32(a,uint32(l0)+208)=h
*_i64(a,uint32(l0)+60)=17179869188
b= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(b)+276)=h
w=0
*_i64(a,uint32(b)+268)=w
x=4294967297
*_i64(a,uint32(b)+260)=x
*_i32(a,uint32(b)+252)=75
*_i32(a,uint32(b)+192)=h
*_i64(a,uint32(b)+184)=w
*_i64(a,uint32(b)+176)=x
*_i32(a,uint32(b)+168)=89
*_i32(a,uint32(b)+108)=h
*_i64(a,uint32(b)+100)=w
*_i64(a,uint32(b)+92)=x
*_i32(a,uint32(b)+84)=77
*_i32(a,uint32(b)+24)=h
*_i64(a,uint32(b)+16)=w
*_i64(a,uint32(b)+8)=x
*_i32(a,uint32(b))=67
return
f:L= *_i32(a,uint32(l0)+20)
if L!=100{goto s
}
t:O=0
*_i32(a,uint32(l0)+220)=O
*_i64(a,uint32(l0)+60)=12884901891
o=1
*_i32(a,uint32(l0)+208)=o
f= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(f)+192)=o
v=4294967297
*_i64(a,uint32(f)+184)=v
*_i64(a,uint32(f)+176)=v
*_i32(a,uint32(f)+168)=3
*_i32(a,uint32(f)+108)=o
*_i64(a,uint32(f)+100)=v
*_i64(a,uint32(f)+92)=v
*_i32(a,uint32(f)+84)=2
*_i32(a,uint32(f)+24)=O
*_i64(a,uint32(f)+16)=0
*_i64(a,uint32(f)+8)=8589934594
*_i32(a,uint32(f))=o
return
e:k= *_i32(a,uint32(l0)+20)
aj= *_i32(a,uint32(l0)+332)
ak= *_i32(a,uint32(aj)+20)
if ak!=0{goto u
}
if k!=100{goto v
}
w:K=0
*_i32(a,uint32(l0)+220)=K
*_i64(a,uint32(l0)+60)=12884901891
n=1
*_i32(a,uint32(l0)+208)=n
e= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(e)+192)=n
u=4294967297
*_i64(a,uint32(e)+184)=u
*_i64(a,uint32(e)+176)=u
*_i32(a,uint32(e)+168)=3
*_i32(a,uint32(e)+108)=n
*_i64(a,uint32(e)+100)=u
*_i64(a,uint32(e)+92)=u
*_i32(a,uint32(e)+84)=2
*_i32(a,uint32(e)+24)=K
*_i64(a,uint32(e)+16)=0
*_i64(a,uint32(e)+8)=8589934594
*_i32(a,uint32(e))=n
return
d:E= *_i32(a,uint32(l0)+20)
if E!=100{goto x
}
y:G=0
*_i32(a,uint32(l0)+220)=G
aa=4294967297
*_i64(a,uint32(l0)+60)=aa
H=1
*_i32(a,uint32(l0)+208)=H
j= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(j)+24)=G
*_i64(a,uint32(j)+16)=0
*_i64(a,uint32(j)+8)=aa
*_i32(a,uint32(j))=H
return
x:F= *_i32(a,uint32(l0))
*_i32(a,uint32(F)+24)=E
*_i32(a,uint32(F)+20)=20
ag= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(ag))
m.T0[ah].(func(*base.Module,int32))(m,l0)
a=m.M
ai=m.ExcPending
if ai==0{goto y
}
a:return
u:if k!=100{goto z
}
A: *_i32(a,uint32(l0)+220)=1
l=0
*_i32(a,uint32(l0)+208)=l
*_i64(a,uint32(l0)+60)=8589934595
d= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(d)+192)=l
C=0
*_i64(a,uint32(d)+184)=C
D=4294967297
*_i64(a,uint32(d)+176)=D
*_i32(a,uint32(d)+168)=66
*_i32(a,uint32(d)+108)=l
*_i64(a,uint32(d)+100)=C
*_i64(a,uint32(d)+92)=D
*_i32(a,uint32(d)+84)=71
*_i32(a,uint32(d)+24)=l
*_i64(a,uint32(d)+16)=C
*_i64(a,uint32(d)+8)=D
*_i32(a,uint32(d))=82
return
z:I= *_i32(a,uint32(l0))
*_i32(a,uint32(I)+24)=k
*_i32(a,uint32(I)+20)=20
al= *_i32(a,uint32(l0))
am= *_i32(a,uint32(al))
m.T0[am].(func(*base.Module,int32))(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto A
v:J= *_i32(a,uint32(l0))
*_i32(a,uint32(J)+24)=k
*_i32(a,uint32(J)+20)=20
ao= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(ao))
m.T0[ap].(func(*base.Module,int32))(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto w
s:N= *_i32(a,uint32(l0))
*_i32(a,uint32(N)+24)=L
*_i32(a,uint32(N)+20)=20
ar= *_i32(a,uint32(l0))
as= *_i32(a,uint32(ar))
m.T0[as].(func(*base.Module,int32))(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto t
q:Q= *_i32(a,uint32(l0))
*_i32(a,uint32(Q)+24)=P
*_i32(a,uint32(Q)+20)=20
au= *_i32(a,uint32(l0))
av= *_i32(a,uint32(au))
m.T0[av].(func(*base.Module,int32))(m,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto r
o:S= *_i32(a,uint32(l0))
*_i32(a,uint32(S)+24)=R
*_i32(a,uint32(S)+20)=20
ax= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(ax))
m.T0[ay].(func(*base.Module,int32))(m,l0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto p
i:U= *_i32(a,uint32(l0))
*_i32(a,uint32(U)+24)=T
*_i32(a,uint32(U)+20)=20
aA= *_i32(a,uint32(l0))
aB= *_i32(a,uint32(aA))
m.T0[aB].(func(*base.Module,int32))(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto j
k:V= *_i32(a,uint32(l0))
*_i32(a,uint32(V)+24)=q
*_i32(a,uint32(V)+20)=26
aD= *_i32(a,uint32(l0))
*_i32(a,uint32(aD)+28)=10
aE= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(aE))
m.T0[aF].(func(*base.Module,int32))(m,l0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
W= *_i32(a,uint32(l0)+60)
if W<=0{goto b
}
r=W
goto l
m:g=X
s=i
B: *_i32(a,uint32(g))=s
Y=0
*_i32(a,uint32(g+108))=Y
ad=0
*_i64(a,uint32(g+100))=ad
ae=4294967297
*_i64(a,uint32(g+92))=ae
*_i32(a,uint32(g+84))=s+1
*_i32(a,uint32(g+24))=Y
*_i64(a,uint32(g+16))=ad
*_i64(a,uint32(g+8))=ae
A=s+2
if A!=r&-2{g=g+168
s=A
goto B
}
if r&1==0{goto b
}
B=A
goto n
}
func Fn30647(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var a0,s,a1,a2,a3,a4,J,j,c,a5,h,t,d,k,K,a6 int32
var B,a7,C,D,a8,u,a9,E,L,N,ba,bb,v,O,bc,bd int32
var w,P,Q,be,bf,l,bg,bh,q,R,S,bi,bj,n,T,U int32
var V,bk,bl,W,x,X,g,Y,Z,aa,ab,ac,ad,ae,af,ag int32
var ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,i,F,bm int32
var e,au,G,y,o,av,r,aw,p,ax,ay,az,H,I,aA,aB int32
var bn,z,b,A,aC,aD,f,bo,bp,aE,aF,aG,aH,aI,bq,br int32
var aJ,aK,aL,aM,bs,bt,aN,aO,aP,bu,bv,aQ,aR,aS,aT,bw int32
var bx,aU,aV,aW,by,bz,aX,aY,bA,bB,aZ int32
a0=m.G0
s=a0-448
m.G0=s
a1= *_i32(a,uint32(l0)+324)
a2= *_i32(a,uint32(l0)+420)
a3= *_i32(a,uint32(a2)+124)
if a3==8{a4= *_i32(a,uint32(l0)+212)
if a4==12{J=16
}else{J=1
}
j=J
}else{j=1
}
c=a1+4096
a5= *_i32(a,uint32(l1)+80)
h=l2
t=0
for{d=t+s
k=t+a5
K=192
a6= *_i32(a,uint32(k+K))
B=96
a7=int32(*_i16(a,uint32(h+B)))
C=a6*(j*a7)
D= -64
a8= *_i32(a,uint32(k-D))
u=32
a9=int32(*_i16(a,uint32(h+u)))
E=a8*(j*a9)
L=(C+E)*9058
N=L+E*2237
ba= *_i32(a,uint32(k))
bb=int32(*_i16(a,uint32(h)))
v=ba*(j<<13*bb)|2048
O=128
bc= *_i32(a,uint32(k+O))
bd=int32(*_i16(a,uint32(h-D)))
w=bc*(j*bd)
P=v+w*10438
Q=N+P
be= *_i32(a,uint32(k+B))
bf=int32(*_i16(a,uint32(h+48)))
l=be*(j*bf)
bg= *_i32(a,uint32(k+u))
bh=int32(*_i16(a,uint32(h+16)))
q=bg*(j*bh)
R=(l+q)*10935
S=160
bi= *_i32(a,uint32(k+S))
bj=int32(*_i16(a,uint32(h+80)))
n=bi*(j*bj)
T=n+q
U=T*9810
V=224
bk= *_i32(a,uint32(k+V))
bl=int32(*_i16(a,uint32(h+112)))
W=bk*(j*bl)
x=W<<13
X=R+q*-9232+U+x
g=12
*_i32(a,uint32(d+416))=(Q-X)>>(uint(g)%32)
*_i32(a,uint32(d))=(Q+X)>>(uint(g)%32)
Y=L+C*-14084
Z=w*2578+v
aa=Y+Z
ab=(l+n)*-1297-x
ac=R+l*-3474+ab
*_i32(a,uint32(d+384))=(aa-ac)>>(uint(g)%32)
*_i32(a,uint32(d+u))=(aa+ac)>>(uint(g)%32)
ad=U+n*-19447+ab
ae=C*-11295+E*5027
af=w*-7223+v
ag=ae+af
*_i32(a,uint32(d-D))=(ad+ag)>>(uint(g)%32)
*_i32(a,uint32(d+352))=(ag-ad)>>(uint(g)%32)
ah=q-l
ai=(ah-n+W)<<1
aj=(w*-11586+v)>>(uint(g)%32)
*_i32(a,uint32(d+B))=ai+aj
*_i32(a,uint32(d+320))=aj-ai
ak=(n-l)*11512
al=T*6164
am=ak+n*-13850+al+x
an=af-ae
*_i32(a,uint32(d+O))=(am+an)>>(uint(g)%32)
*_i32(a,uint32(d+288))=(an-am)>>(uint(g)%32)
ao=ah*3826-x
ap=ao+(ak+l*5529)
aq=Z-Y
*_i32(a,uint32(d+S))=(ap+aq)>>(uint(g)%32)
*_i32(a,uint32(d+256))=(aq-ap)>>(uint(g)%32)
ar=al+q*-8693+ao
as=P-N
*_i32(a,uint32(d+K))=(ar+as)>>(uint(g)%32)
*_i32(a,uint32(d+V))=(as-ar)>>(uint(g)%32)
at=t+4
if at!=u{h=h+2
t=at
continue
}
break
break
}
i=s
F=0
for{bm= *_i32(a,uint32(l3+F))
e=bm+l4<<1
au= *_i32(a,uint32(i+28))
G=13
y=au<<(uint(G)%32)
o= *_i32(a,uint32(i+12))
av=4
r= *_i32(a,uint32(i+av))
aw=(o+r)*10935
p= *_i32(a,uint32(i+20))
ax=p+r
ay=ax*9810
az=y+(aw+r*-9232+ay)
H= *_i32(a,uint32(i+24))
I= *_i32(a,uint32(i+8))
aA=(H+I)*9058
aB=aA+I*2237
bn= *_i32(a,uint32(i))
z=bn<<(uint(G)%32)+65536
b=16
A= *_i32(a,uint32(i+b))
aC=z+A*10438
aD=aB+aC
f=32766
bo=int32(*_u16(a,uint32(c+int32(uint32(az+aD)>>(uint(b)%32))&f)))
*_u16(a,uint32(e))=uint16(bo)
bp=int32(*_u16(a,uint32(c+int32(uint32(aD-az)>>(uint(b)%32))&f)))
*_u16(a,uint32(e)+26)=uint16(bp)
aE=(o+p)*-1297-y
aF=aw+o*-3474+aE
aG=aA+H*-14084
aH=z+A*2578
aI=aG+aH
bq=int32(*_u16(a,uint32(c+int32(uint32(aF+aI)>>(uint(b)%32))&f)))
*_u16(a,uint32(e)+2)=uint16(bq)
br=int32(*_u16(a,uint32(c+int32(uint32(aI-aF)>>(uint(b)%32))&f)))
*_u16(a,uint32(e)+24)=uint16(br)
aJ=ay+p*-19447+aE
aK=H*-11295+I*5027
aL=A*-7223+z
aM=aK+aL
bs=int32(*_u16(a,uint32(c+int32(uint32(aJ+aM)>>(uint(b)%32))&f)))
*_u16(a,uint32(e)+4)=uint16(bs)
bt=int32(*_u16(a,uint32(c+int32(uint32(aM-aJ)>>(uint(b)%32))&f)))
*_u16(a,uint32(e)+22)=uint16(bt)
aN=r-o
aO=(au+(aN-p))<<(uint(G)%32)
aP=A*-11586+z
bu=int32(*_u16(a,uint32(c+int32(uint32(aO+aP)>>(uint(b)%32))&f)))
*_u16(a,uint32(e)+6)=uint16(bu)
bv=int32(*_u16(a,uint32(c+int32(uint32(aP-aO)>>(uint(b)%32))&f)))
*_u16(a,uint32(e)+20)=uint16(bv)
aQ=ax*6164
aR=(p-o)*11512
aS=aQ+(y+p*-13850+aR)
aT=aL-aK
bw=int32(*_u16(a,uint32(c+int32(uint32(aS+aT)>>(uint(b)%32))&f)))
*_u16(a,uint32(e)+8)=uint16(bw)
bx=int32(*_u16(a,uint32(c+int32(uint32(aT-aS)>>(uint(b)%32))&f)))
*_u16(a,uint32(e)+18)=uint16(bx)
aU=aN*3826-y
aV=aR+o*5529+aU
aW=aH-aG
by=int32(*_u16(a,uint32(c+int32(uint32(aV+aW)>>(uint(b)%32))&f)))
*_u16(a,uint32(e)+10)=uint16(by)
bz=int32(*_u16(a,uint32(c+int32(uint32(aW-aV)>>(uint(b)%32))&f)))
*_u16(a,uint32(e)+16)=uint16(bz)
aX=aQ+r*-8693+aU
aY=aC-aB
bA=int32(*_u16(a,uint32(c+int32(uint32(aX+aY)>>(uint(b)%32))&f)))
*_u16(a,uint32(e)+12)=uint16(bA)
bB=int32(*_u16(a,uint32(c+int32(uint32(aY-aX)>>(uint(b)%32))&f)))
*_u16(a,uint32(e)+14)=uint16(bB)
aZ=F+av
if aZ!=56{i=i+32
F=aZ
continue
}
break
break
}
m.G0=s+448
return
}
func Fn31215(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bh,j,co,cp,bi,d,cq,c,G,cr,cs,bj,H,g,aa,ab int32
var ac,x,ad,ct,bk,cu,e,b,ae,cv,cw,k,af,ag,ah,bl int32
var t,cx,cy,I,bm,bn,l,bo,bp,bq,y,cz,J,ai,br,bs int32
var bt,cA,cB,bu,aj,K,bv,bw,n,bx,cC,cD,by,ak,bz,bA int32
var cE,cF,bB,bC,bD,bE,bF,cG,al,cH,bG,am,an,ao,ap,bH int32
var aq,ar,bI,bJ,as,at,L,au,bK,av,cI,cJ,bL,bM,f,aw int32
var ax,ay,bN,cK,cL,az,N,bO,aA,cM,cN,bP,bQ,aB,cO,cP int32
var bR,bS,aC,cQ,cR,O,aD,P,aE,aF,aG,Q,aH,aI,u,aJ int32
var aK,aL,aM,aN,cS,z,cT,aO,cU,cV,bT,aP,cW,cX,bU,R int32
var A,v,o,aQ,aR,aS,cY,cZ,bV,bW,c0,aT,aU,aV,c1,bX int32
var bY,bZ,b0,S,T,aW,U,aX,b1,b2,aY,B,h,p,V,b3 int32
var W,q,aZ,c2,X,i,c3,c4,C,b4,b5,a0,c5,b6,c6,b7 int32
var b8,a1,c7,c8,D,a2,b9,c9,da,ca,a3,cb,cc,db,cd,a4 int32
var ce,a5,dc,dd,r,cf,Y,E,cg,ch,de,w,a6,a7,a8,a9 int32
var ci,ba,Z,df,dg,cj,ck,bb,s,cl,dh,di,bc,bd,be,cm int32
var cn,dj,bf,bg,F int32
bh=0
j= *_i32(a,uint32(l0)+16)
co=int32(*_u8(a,uint32(j)+6))
cp=int32(*_u8(a,uint32(j)+7))
bi=co<<8|cp
d=int32(uint32(bi)>>1)
if d==bh{goto q
}
cq= *_i32(a,uint32(l1))
c=cq+l2
G= *_i32(a,uint32(l0))
cr= *_i32(a,uint32(G)+524)
cs= *_i32(a,uint32(G)+528)
bj=cr+cs
H=j+14
g=bi&65534
aa=g+2
ab=bh
ac=d
r:x=ab+ac
ad=H+x&-2
ct=int32(*_u8(a,uint32(ad)))
bk=8
cu=int32(*_u8(a,uint32(ad)+1))
e=ct<<(uint(bk)%32)|cu
b=int32(uint32(x)>>1)
ae=ad+aa
cv=int32(*_u8(a,uint32(ae)))
cw=int32(*_u8(a,uint32(ae)+1))
k=cv<<(uint(bk)%32)|cw
if uint32(k)<=uint32(c){goto s
}
af=b
ag=ab
t:if uint32(ag)<uint32(af){ab=ag
ac=af
goto r
}
b1=b
b2=e
u:aY=0
if l2==aY{F=aY
goto a
}
B=b1
h=aY
p=c
V=b2
d:if uint32(p)<=uint32(V){W=B
goto h
}
b3=B+1
if b3!=d{W=b3
goto h
}
return 0
q:return 0
a:return F
v:ah=0
bl=ae+g
t=bl+g
cx=int32(*_u8(a,uint32(t)))
cy=int32(*_u8(a,uint32(t)+1))
I=cx<<8|cy
bm=65535
bn=base.B2i32(k==bm)&base.B2i32(e==bm)&base.B2i32(uint32(d-1)<=uint32(b))&base.B2i32(I!=ah)&base.B2i32(uint32(bj)<uint32(t+I+2))
if bn!=0{goto w
}
l=I
x:bo=int32(*_u16(a,uint32(bl)))
bp=8
bq=base.I32_extend16_s(bo<<(uint(bp)%32)|int32(uint32(bo)>>(uint(bp)%32)))
if bn!=0{goto y
}
y=bq
z:cz=int32(*_u8(a,uint32(l0)+20))
if cz&2!=0{goto A
}
if l==65535{aW=b
U=ah
aX=e
goto e
}
R=l
A=b
v=e
o=y
aQ=t
aR=k
i:if R!=0{goto B
}
aU=c+o
aV=aU&65535
if l2==0{F=aV
goto a
}
c1= *_i32(a,uint32(G)+16)
if uint32(aV)<uint32(c1){S=aV
T=c
goto f
}
bX=v+o
if 0<=aU{goto j
}
bY=0
if bX<bY{goto j
}
S=bY
T=0-o
f:B=A
h=S
p=T
V=v
goto d
s:if uint32(c)<=uint32(e){goto v
}
af=ac
ag=b+1
goto t
w:l=ah
goto x
y:y=1
goto z
e:if l2!=0{B=aW
h=U
p=c
V=aX
goto d
}
F=U
goto a
A:J=b+1
if b!=0{goto C
}
bI=65535
bJ=0
if l==bI{as=y
at=k
L=e
au=bI
goto g
}
aH=bJ
aI=l
u=bJ
aJ=e
aK=y
aL=t
aM=k
k:if aH==u{goto D
}
aN=H+u<<1
cS=int32(*_u8(a,uint32(aN)))
z=8
cT=int32(*_u8(a,uint32(aN)+1))
aO=aN+aa
cU=int32(*_u8(a,uint32(aO)))
cV=int32(*_u8(a,uint32(aO)+1))
bT=aO+g
aP=bT+g
cW=int32(*_u8(a,uint32(aP)))
cX=int32(*_u8(a,uint32(aP)+1))
bU=int32(*_u16(a,uint32(bT)))
R=cW<<(uint(z)%32)|cX
A=u
v=cS<<(uint(z)%32)|cT
o=base.I32_extend16_s(bU<<(uint(z)%32)|int32(uint32(bU)>>(uint(z)%32)))
aQ=aP
aR=cU<<(uint(z)%32)|cV
goto i
g:bK=0
if uint32(d)<=uint32(J){goto E
}
av=H+J<<1+aa
cI=int32(*_u8(a,uint32(av)))
cJ=int32(*_u8(a,uint32(av)+1))
bL=cI<<8|cJ
if uint32(c)<uint32(bL){O=b
aD=au
P=b
aE=as
aF=av
aG=at
Q=L
goto l
}
bM=b
f=j+x&-2
aw=int32(uint32(x)>>1)
ax=bL
F:ay=aw+1
bN=f+d*6
cK=int32(*_u8(a,uint32(bN+18)))
cL=int32(*_u8(a,uint32(bN+19)))
az=cK<<8|cL
if az==65535{goto G
}
N=ay
H:if aw==d-2{goto I
}
bO=f+g
aA=f+2
cM=int32(*_u8(a,uint32(bO+21)))
cN=int32(*_u8(a,uint32(bO+20)))
bP=cM|cN<<8
if uint32(bP)<=uint32(c){bM=N
f=aA
aw=ay
ax=bP
goto F
}
bR=16
bS=int32(*_u16(a,uint32(aA+d<<2+bR)))
aC=8
cQ=int32(*_u8(a,uint32(f+17)))
cR=int32(*_u8(a,uint32(f+bR)))
O=ay
aD=az
P=N
aE=base.I32_extend16_s(bS<<(uint(aC)%32)|int32(uint32(bS)>>(uint(aC)%32)))
aF=aA+g+18
aG=ax
Q=cQ|cR<<(uint(aC)%32)
l:if P==b{aW=O
U=bK
aX=Q
goto e
}
aH=O
aI=aD
u=P
aJ=Q
aK=aE
aL=aF
aM=aG
goto k
J:if am==b{as=ao
at=ap
L=aq
au=ar
goto g
}
as=bq
at=k
L=e
au=I
goto g
C:if l==65535{goto K
}
ai=b
L:br=1
bs=b-br
bt=H+bs<<(uint(br)%32)
cA=int32(*_u8(a,uint32(bt)))
cB=int32(*_u8(a,uint32(bt)+1))
bu=cA<<8|cB
if uint32(bu)<uint32(c){goto M
}
aj=d*6
K=bs
bv=bu
bw=ai
n=j+x&-2
N:bx=n+aj
cC=int32(*_u8(a,uint32(bx+14)))
cD=int32(*_u8(a,uint32(bx+15)))
by=cC<<8|cD
if by==65535{goto O
}
ak=K
P:if K==0{goto Q
}
bz=n-2
bA=K-1
cE=int32(*_u8(a,uint32(n+11)))
cF=int32(*_u8(a,uint32(n+10)))
bB=cE|cF<<8
if uint32(c)<=uint32(bB){K=bA
bv=bB
bw=ak
n=bz
goto N
}
bC=aj+bz+16
bD=bA+1
R:bE=n+g
bF=14
cG=int32(*_u8(a,uint32(bE+bF)))
al=8
cH=int32(*_u8(a,uint32(bE+15)))
bG=int32(*_u16(a,uint32(n+d<<2+bF)))
am=bD
an=ak
ao=base.I32_extend16_s(bG<<(uint(al)%32)|int32(uint32(bG)>>(uint(al)%32)))
ap=cG<<(uint(al)%32)|cH
bH=bC
aq=bv
ar=by
S:if an==J{goto J
}
aH=am
aI=ar
u=an
aJ=aq
aK=ao
aL=bH
aM=ap
goto k
K:ai=J
goto L
M:am=b
an=ai
ao=y
ap=k
bH=t
aq=e
ar=l
goto S
Q:bC=j+aj+16
bD=0
goto R
O:ak=bw
goto P
E:aW=b
U=bK
aX=L
goto e
I:bQ=int32(*_u16(a,uint32(f+d<<2+18)))
aB=8
cO=int32(*_u8(a,uint32(f+17)))
cP=int32(*_u8(a,uint32(f+16)))
O=d-1
aD=az
P=N
aE=base.I32_extend16_s(bQ<<(uint(aB)%32)|int32(uint32(bQ)>>(uint(aB)%32)))
aF=j+d<<3+14
aG=ax
Q=cO|cP<<(uint(aB)%32)
goto l
G:N=bM
goto H
D:R=aI
A=u
v=aJ
o=aK
aQ=aL
aR=aM
goto i
B:aS=R+aQ+(c-aR)<<1
if l2!=0{goto T
}
U:cY=int32(*_u8(a,uint32(aS)+1))
cZ=int32(*_u8(a,uint32(aS)))
bV=cY|cZ<<8
if bV==0{b1=A
b2=v
goto u
}
bW=(bV+o)&65535
c0= *_i32(a,uint32(G)+16)
if uint32(bW)<uint32(c0){goto V
}
aT=0
W:if l2!=0{B=A
h=aT
p=c
V=v
goto d
}
F=aT
goto a
T:if uint32(bj)<uint32(aS){S=0
T=c
goto f
}
goto U
V:aT=bW
goto W
j:if 65535<bX{goto X
}
bZ=c
Y:if aU<65536{goto Z
}
b0=c
aa:S=0
T=b0
goto f
X:bZ=65536-o
goto Y
Z:b0=bZ
goto aa
h:q= *_i32(a,uint32(l0)+40)
if uint32(W)<uint32(q){goto ab
}
ac:cc= -1
ad:if cc!=0{goto ae
}
*_i32(a,uint32(l0)+32)=p
if h!=0{goto af
}
db= *_i32(a,uint32(l0)+32)
cd=db+1
a4= *_i32(a,uint32(l0)+48)
if uint32(a4)<uint32(cd){goto ag
}
ce=a4
ah:a5= *_i32(a,uint32(l0))
dc= *_i32(a,uint32(a5)+524)
dd= *_i32(a,uint32(a5)+528)
r=ce
cf=a4
ai:Y= *_i32(a,uint32(l0)+52)
if uint32(Y)<uint32(r){s=r
goto b
}
E= *_i32(a,uint32(l0)+56)
cg= *_i32(a,uint32(l0)+60)
if cg==0{goto aj
}
ci=cg+(r-cf)<<1
if uint32(dc+dd)<uint32(ci){s=r
goto b
}
ba=r
Z=ci
ak:df=int32(*_u8(a,uint32(Z+1)))
dg=int32(*_u8(a,uint32(Z)))
cj=df|dg<<8
if cj!=0{goto al
}
am:bb=ba+1
if uint32(bb)<=uint32(Y){ba=bb
Z=Z+2
goto ak
}
s=bb
b:cl=0
dh= *_i32(a,uint32(l0)+44)
di=Fn31353(m,l0,dh+1)
a=m.M
if cl<=di{goto an
}
bc= -1
bd=cl
m: *_i32(a,uint32(l0)+36)=bd
*_i32(a,uint32(l0)+32)=bc
cn= *_i32(a,uint32(l0)+36)
if cn==0{goto ao
}
dj= *_i32(a,uint32(l0)+32)
bf=cn
bg=dj
n: *_i32(a,uint32(l1))=bg
F=bf
goto a
ab:aZ=1
c2= *_i32(a,uint32(l0)+16)
X=W
i=c2+W<<(uint(aZ)%32)
ap:c3=int32(*_u8(a,uint32(i+15)))
c4=int32(*_u8(a,uint32(i+14)))
C=8
b4=c3|c4<<(uint(C)%32)
*_i32(a,uint32(l0)+52)=b4
b5=i+q<<(uint(aZ)%32)
a0=16
c5=int32(*_u8(a,uint32(b5+a0)))
b6=17
c6=int32(*_u8(a,uint32(b5+b6)))
b7=c5<<(uint(C)%32)|c6
*_i32(a,uint32(l0)+48)=b7
b8=int32(*_u16(a,uint32(i+q<<2+a0)))
*_i32(a,uint32(l0)+56)=base.I32_extend16_s(b8<<(uint(C)%32)|int32(uint32(b8)>>(uint(C)%32)))
a1=i+q*6
c7=int32(*_u8(a,uint32(a1+a0)))
c8=int32(*_u8(a,uint32(a1+b6)))
D=c7<<(uint(C)%32)|c8
if uint32(X)<uint32(q-aZ){goto c
}
if b7!=65535{goto c
}
if b4!=65535{goto c
}
a2=0
if D==a2{a3=a2
goto o
}
b9= *_i32(a,uint32(l0))
c9= *_i32(a,uint32(b9)+524)
da= *_i32(a,uint32(b9)+528)
if uint32(D+a1+18)<=uint32(c9+da){goto c
}
*_i32(a,uint32(l0)+56)=1
a3=a2
o: *_i32(a,uint32(l0)+44)=X
*_i32(a,uint32(l0)+60)=a3
cc=0
goto ad
aq:cb=X+1
if q!=cb{X=cb
i=i+2
goto ap
}
goto ac
c:if D==65535{goto aq
}
if D!=0{goto ar
}
ca=0
as:a3=ca
goto o
ar:ca=i+q*6+D+16
goto as
ae:if h!=0{bf=h
bg=p
goto n
}
return 0
af: *_i32(a,uint32(l0)+36)=h
bf=h
bg=p
goto n
ag:ce=cd
goto ah
an:be= *_i32(a,uint32(l0)+48)
if uint32(be)<uint32(s){goto at
}
cm=be
au:r=cm
cf=be
goto ai
aj:ch=E+Y
de= *_i32(a,uint32(a5)+16)
w=r
av:a6=w+E
a7=a6&65535
if uint32(de)<=uint32(a7){goto aw
}
if a7!=0{bc=w
bd=a7
goto m
}
a8=w
p:a9=a8+1
if uint32(a9)<=uint32(Y){w=a9
goto av
}
s=a9
goto b
aw:if a6<0{goto ax
}
ay:if 65535<a6{s=w
goto b
}
if 65535<ch{a8=65536-E
goto p
}
s=w
goto b
ax:if 0<=ch{a8=0-E
goto p
}
goto ay
al:ck=(cj+E)&65535
if ck!=0{bc=ba
bd=ck
goto m
}
goto am
at:cm=s
goto au
ao:return 0
}
func Fn31733(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ay,az,aA,aB,o,aC,d,aD,aE,aF,aG,aH,aI,aJ,aK,aL int32
var aM,aN,aO,aP,aQ,aR,aS,aT,aU,f,aV,aW,aX,aY,aZ,a0 int32
var a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,H int32
var bg,bh,bi,bj,bk,bl,bm,c,bn,bo,bp,g,bq,w,br,t int32
var bs,bt,bu,b,bv,bw,I,bx,by,bz,bA,J,K,L,bB,N int32
var bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,O int32
var P,bR,Q,p,h,x,R,y,z,A,B,S,C,T,D,U int32
var V,W,X,u,Y,Z,aa,ab,bS,ac,E,ad,ae,i,bT,bU int32
var bV,bW,af,bX,bY,bZ,b0,ag,b1,ah,ai,aj,b2,ak,b3,b4 int32
var b5,b6,al,b7,b8,b9,am,ca,cb,j,k,F,v,cc,cd,ce int32
var q,an,cf,ao,cg,ch,ci,ap,cj,aq,ar,as,at,ck,au,cl int32
var cm,cn,av,co,cp,cq,aw,cr,cs,l,n,G,r,ct,cu,cv int32
var s,ax,e,cw int32
ay=m.G0
az=m.G4
if ay-az<65536{goto i
}
aA=m.G0
m.G0=aA-32
aB= *_i32(a,uint32(l2))
if aB<=0{goto j
}
ax=0
k:e=ax
b:cw=m.G0
m.G0=cw+32
return e
i:base.Wasm_trap_unreachable()
for{}
j:if 24<=uint32(l1){goto l
}
o= *_i32(a,uint32(l0))
switch l1-5{case 0:goto m
case 1:goto n
case 2,4,5,6,7,8,9,10,11,13,15,16:goto o
default:case 18:goto p
}
bm= *_i32(a,uint32(o)+80)
c=m.T0[bm].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *_i32(a,uint32(l0))
bp= *_i32(a,uint32(bo)+64)
g=m.T0[bp].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
w=0
br=m.G0
t=br-16
m.G0=t
bs= *_i32(a,uint32(l2))
if w<bs{s=w
goto f
}
if 24<=uint32(l1){goto q
}
if c==g{goto r
}
bt= *_i32(a,uint32(l0))
bu= *_i32(a,uint32(bt)+12)
b=m.T0[bu].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if b==0{goto s
}
bw= *_i32(a,uint32(l2))
if 0<bw{goto c
}
I=int32(*_u8(a,uint32(b)+140))
if I&1==0{goto t
}
N=I
u:if N&2!=0{goto c
}
bC= *_i32(a,uint32(b))
bD= *_i32(a,uint32(bC)+128)
m.T0[bD].(func(*base.Module,int32,int32))(m,b,l2)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(l2))
if 0<bF{goto c
}
bG=int32(*_u8(a,uint32(b)+140))
bH=bG|6
*_u8(a,uint32(b)+140)=uint8(bH)
c:bI=int32(*_u8(a,uint32(b)+140))
bJ=bI|16
*_u8(a,uint32(b)+140)=uint8(bJ)
bK= *_i32(a,uint32(b))
bL= *_i32(a,uint32(bK)+148)
m.T0[bL].(func(*base.Module,int32,int32,int32,int32))(m,b,l1,base.B2i32(g<=c),l2)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN=int32(*_u8(a,uint32(b)+140))
if bN&8!=0{goto v
}
w:O=b+l1<<2
*_i32(a,uint32(O)+4)=c
P=int32(*_u8(a,uint32(b)+124))
if P==127{goto x
}
E=P
y:ad=4
ae=O+ad
i=1
bT=E+i
*_u8(a,uint32(b)+124)=uint8(bT)
*_u8(a,uint32(l1+b)+100)=uint8(E)
bU=int32(*_u8(a,uint32(b)+140))
bV=bU&244
*_u8(a,uint32(b)+140)=uint8(bV)
bW=base.B2i32(c<g)
af=0
bX= *_i32(a,uint32(l2))
if af<bX{j=i
k=af
goto d
}
bY= *_i32(a,uint32(b))
bZ= *_i32(a,uint32(bY)+124)
m.T0[bZ].(func(*base.Module,int32,int32))(m,b,l2)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
ag=0
b1= *_i32(a,uint32(l2))
if ag<b1{j=i
k=ag
goto d
}
ah=int32(*_u8(a,uint32(b)+140))
if ah&20==4{goto z
}
ai= -12
A:aj=ai&ah
b2=aj|1
*_u8(a,uint32(b)+140)=uint8(b2)
ak=0
b3= *_i32(a,uint32(l2))
if ak<b3{j=i
k=ak
goto d
}
if aj&2==0{goto B
}
C:cb= *_i32(a,uint32(ae))
j=0
k=cb
d:if bW&(base.B2i32(l1!=ad)&base.B2i32(k!=c))!=0{goto D
}
if j!=0{goto E
}
if c<g{goto F
}
F= -1
G:v=c
H:cc= *_i32(a,uint32(b))
cd= *_i32(a,uint32(cc)+28)
m.T0[cd].(func(*base.Module,int32,int32,int32,int32))(m,b,l1,F,l2)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
q=1
an=0
cf= *_i32(a,uint32(l2))
if an<cf{l=q
n=an
goto e
}
ao=int32(*_u8(a,uint32(b)+140))
if ao&1==0{goto I
}
au=ao
J:if au&2==0{goto K
}
h:cs= *_i32(a,uint32(ae))
l=0
n=cs
e:G=v+F
if n!=G{r=v
goto g
}
if l!=0{r=v
goto g
}
if g!=G{v=G
goto H
}
r=g
g:ct= *_i32(a,uint32(b))
cu= *_i32(a,uint32(ct)+4)
m.T0[cu].(func(*base.Module,int32))(m,b)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
s=r
f:m.G0=t+16
ax=s
goto k
l: *_i32(a,uint32(l2))=1
e=0
goto b
p:bd= *_i32(a,uint32(o)+112)
be=m.T0[bd].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
H= *_i32(a,uint32(l0))
if be!=0{goto L
}
bj= *_i32(a,uint32(H)+80)
bk=m.T0[bj].(func(*base.Module,int32,int32)int32)(m,l0,23)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
e=bk
goto b
o:ba= *_i32(a,uint32(o)+64)
bb=m.T0[ba].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
e=bb
goto b
n:aU= *_i32(a,uint32(o)+12)
f=m.T0[aU].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if f==0{goto M
}
aW=int32(*_u8(a,uint32(f)+140))
aX=aW|16
*_u8(a,uint32(f)+140)=uint8(aX)
aY= *_i32(a,uint32(f))
aZ= *_i32(a,uint32(aY)+148)
m.T0[aZ].(func(*base.Module,int32,int32,int32,int32))(m,f,6,0,l2)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=Fn31686(m,f,19,l2)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(l0))
a4= *_i32(a,uint32(a3)+168)
a5=m.T0[a4].(func(*base.Module,int32,int32,int32)int32)(m,l0,a1,l2)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(f))
a8= *_i32(a,uint32(a7)+4)
m.T0[a8].(func(*base.Module,int32))(m,f)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
e=a5
goto b
m:aC= *_i32(a,uint32(o)+12)
d=m.T0[aC].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if d==0{goto N
}
aE=int32(*_u8(a,uint32(d)+140))
aF=aE|16
*_u8(a,uint32(d)+140)=uint8(aF)
aG= *_i32(a,uint32(d))
aH= *_i32(a,uint32(aG)+148)
m.T0[aH].(func(*base.Module,int32,int32,int32,int32))(m,d,5,0,l2)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=Fn31686(m,d,19,l2)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=Fn31686(m,d,2,l2)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(l0))
aO= *_i32(a,uint32(aN)+164)
aP=m.T0[aO].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,aJ,aL,l2)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(d))
aS= *_i32(a,uint32(aR)+4)
m.T0[aS].(func(*base.Module,int32))(m,d)
a=m.M
aT=m.ExcPending
if aT==0{e=aP
goto b
}
a:return 0
N: *_i32(a,uint32(l2))=7
e=0
goto b
M: *_i32(a,uint32(l2))=7
e=0
goto b
L:bg= *_i32(a,uint32(H)+64)
bh=m.T0[bg].(func(*base.Module,int32,int32)int32)(m,l0,23)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
e=bh
goto b
q: *_i32(a,uint32(l2))=1
s=w
goto f
r:s=c
goto f
s: *_i32(a,uint32(l2))=7
s=c
goto f
t:bx= *_i32(a,uint32(b))
by= *_i32(a,uint32(bx)+124)
m.T0[by].(func(*base.Module,int32,int32))(m,b,l2)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(l2))
if 0<bA{goto c
}
J=int32(*_u8(a,uint32(b)+140))
if J&20==4{goto O
}
K= -12
P:L=K&J|1
*_u8(a,uint32(b)+140)=uint8(L)
bB= *_i32(a,uint32(l2))
if 0<bB{goto c
}
N=L
goto u
O:K= -10
goto P
v: *_i32(a,uint32(t)+12)=0
bO= *_i32(a,uint32(b))
bP= *_i32(a,uint32(bO)+128)
m.T0[bP].(func(*base.Module,int32,int32))(m,b,t+12)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto w
x:bR=1
*_u8(a,uint32(b)+124)=uint8(bR)
Q=0
Q:p=int32(*_i8(a,uint32(b)+124))
h=0
x=127
R= -1
R:y=h+b
z=int32(*_i8(a,uint32(y+102)))
A=int32(*_i8(a,uint32(y+101)))
B=int32(*_i8(a,uint32(y+100)))
S=base.B2i32(p<B)&base.B2i32(B<x)
if S!=0{goto S
}
C=x
T:T=base.B2i32(p<A)&base.B2i32(A<C)
if T!=0{goto U
}
D=C
V:U=base.B2i32(p<z)&base.B2i32(z<D)
if U!=0{goto W
}
V=D
X:if S!=0{goto Y
}
W=R
Z:if T!=0{goto aa
}
X=W
ab:if U!=0{goto ac
}
u=X
ad:Y=h+3
if Y!=24{h=Y
x=V
R=u
goto R
}
if u<0{ac=p
goto ae
}
Z=1
aa=p+Z
*_u8(a,uint32(b)+124)=uint8(aa)
*_u8(a,uint32(u+(b+100)))=uint8(aa)
ab=Q+Z
if ab!=24{Q=ab
goto Q
}
bS=int32(*_u8(a,uint32(b)+124))
ac=bS
ae:E=ac+1
goto y
S:C=B
goto T
U:D=A
goto V
W:V=z
goto X
Y:W=h
goto Z
aa:X=h+1
goto ab
ac:u=h+2
goto ad
z:ai= -10
goto A
B:b4= *_i32(a,uint32(b))
b5= *_i32(a,uint32(b4)+128)
m.T0[b5].(func(*base.Module,int32,int32))(m,b,l2)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
al=0
b7= *_i32(a,uint32(l2))
if al<b7{j=i
k=al
goto d
}
b8=int32(*_u8(a,uint32(b)+140))
b9=b8|6
*_u8(a,uint32(b)+140)=uint8(b9)
am=0
ca= *_i32(a,uint32(l2))
if am<ca{j=i
k=am
goto d
}
goto C
D:r=c
goto g
E:r=c
goto g
F:F=1
goto G
I:cg= *_i32(a,uint32(b))
ch= *_i32(a,uint32(cg)+124)
m.T0[ch].(func(*base.Module,int32,int32))(m,b,l2)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
ap=0
cj= *_i32(a,uint32(l2))
if ap<cj{l=q
n=ap
goto e
}
aq=int32(*_u8(a,uint32(b)+140))
if aq&20==4{goto af
}
ar= -12
ag:as=ar&aq|1
*_u8(a,uint32(b)+140)=uint8(as)
at=0
ck= *_i32(a,uint32(l2))
if at<ck{l=q
n=at
goto e
}
au=as
goto J
af:ar= -10
goto ag
K:cl= *_i32(a,uint32(b))
cm= *_i32(a,uint32(cl)+128)
m.T0[cm].(func(*base.Module,int32,int32))(m,b,l2)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
av=0
co= *_i32(a,uint32(l2))
if av<co{l=q
n=av
goto e
}
cp=int32(*_u8(a,uint32(b)+140))
cq=cp|6
*_u8(a,uint32(b)+140)=uint8(cq)
aw=0
cr= *_i32(a,uint32(l2))
if aw<cr{l=q
n=aw
goto e
}
goto h
goto h
}
func Fn32450(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aa,ab,ac,h,E,ad,F,i,G,H,ae,I,af,ag,J,ah int32
var c,ai,K,aj,L,ak,u,al,am,N,n,an,O,d,ao,ap int32
var e,aq,P,o,ar,v,w,as,at,au,av,aw,Q,j,p,ax int32
var R,ay,az,x,aA,y,aB,aC,aD,aE,aF,aG,aH,aI,S,aJ int32
var aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ int32
var b,a0,z,a1,a2,A,a3,a4,T,q,a5,U,f,a6,a7,k int32
var a8,V,r,s,a9,ba,B,bb,bc,bd,be,bf,l,t,bg,W int32
var bh,bi,C,bj,D,bk,bl,bm,bn,bo,bp,bq,br,X,bs,bt int32
var bu,bv,bw,bx,by,bz,bA,bB,bC int32
var Y,Z,g int64
_,_,_,_,_,_,_,_,_,_=ap,aD,aL,aS,aU,aX,a7,bm,bu,by
aa=m.G0
ab=m.G4
if aa-ab<65536{goto h
}
ac=m.G0
m.G0=ac-32
h= *_i32(a,uint32(l0)+228)
if h<0{i=h
goto b
}
E= *_i32(a,uint32(l0)+180)
if E<h{i=h
goto b
}
if E<=0{i=h
goto b
}
ad= *_i32(a,uint32(l0)+228)
F=ad+1
*_i32(a,uint32(l0)+228)=F
i=F
b:G= *_i32(a,uint32(l0)+180)
if i!=G{goto e
}
if G<=0{goto e
}
H=Fn34278(m,464)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if H==0{goto i
}
I=Fn32492(m,H,l0,l2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l0)+228)= -2147483648
*_i32(a,uint32(l0)+224)=I
J=I
j:ah=m.G0
c=ah-416
m.G0=c
ai=2
*_u16(a,uint32(c)+40)=uint16(ai)
K=0
*_i32(a,uint32(c)+32)=K
*_u8(a,uint32(c)+28)=uint8(K)
aj=65533
*_u16(a,uint32(c)+16)=uint16(aj)
*_i32(a,uint32(c)+8)=25855404
*_i32(a,uint32(c)+36)=26254004
L=c+36
Fn35503(m,L)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
u=0
*_u8(a,uint32(c)+164)=uint8(u)
*_i32(a,uint32(c)+144)= -2
al=1
*_u8(a,uint32(c)+140)=uint8(al)
*_i32(a,uint32(c)+128)=u
Y=0
*_i64(a,uint32(c)+100)=Y
*_i32(a,uint32(c)+192)=u
am=65535
*_u16(a,uint32(c)+156)=uint16(am)
N=c+200
*_i64(a,uint32(N)+4)=Y
*_i32(a,uint32(N))=25859152
n=0
*_i32(a,uint32(c)+240)=n
*_i64(a,uint32(c)+232)=0
*_i32(a,uint32(c)+228)=25857888
an=1
*_u8(a,uint32(c)+224)=uint8(an)
O=25856312
*_i32(a,uint32(c)+220)=O
*_u8(a,uint32(c)+216)=uint8(n)
*_i32(a,uint32(c)+212)=O
d=c+248
*_i32(a,uint32(d)+80)=n
*_i64(a,uint32(d)+72)= -4294967296
*_u16(a,uint32(d)+68)=uint16(n)
ao=2
*_u16(a,uint32(d)+8)=uint16(ao)
*_i32(a,uint32(d)+4)=26254004
*_i32(a,uint32(d))=25857368
ap=Fn32571(m,c+332)
a=m.M
e=c+344
aq=17
*_u8(a,uint32(e)+10)=uint8(aq)
P=0
*_u16(a,uint32(e)+8)=uint16(P)
*_i32(a,uint32(e)+4)=P
*_i32(a,uint32(e))=25849780
o=0
*_u8(a,uint32(c)+408)=uint8(o)
*_i64(a,uint32(c)+400)=4294967295
*_i32(a,uint32(c)+392)=o
*_u8(a,uint32(c)+368)=uint8(o)
*_i32(a,uint32(c)+364)=2
*_i32(a,uint32(c)+360)=c+376
ar= *_i32(a,uint32(l2))
if o<ar{goto c
}
v= *_i32(a,uint32(J))
if v==0{goto k
}
w=l1+288
as= *_i32(a,uint32(v))
at= *_i32(a,uint32(as)+8)
m.T0[at].(func(*base.Module,int32,int32,int32,int32))(m,v,w,c+8,l2)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn32505(m,c+156,w,l2)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l2))
if 0<aw{goto c
}
Q=4
j=l1+Q
p=Fn32494(m,c+8|Q,w,j,0,l2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
R= *_i32(a,uint32(c)+196)
ay= *_i32(a,uint32(R))
az= *_i32(a,uint32(ay)+8)
x=m.T0[az].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,R,j,0,p,l2)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
y= *_i32(a,uint32(c)+192)
aB= *_i32(a,uint32(c)+144)
if 0<aB{goto l
}
aF= *_i32(a,uint32(y))
aG= *_i32(a,uint32(aF)+8)
aH=m.T0[aG].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,y,j,0,x+p,l2)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
S= *_i32(a,uint32(c)+188)
aJ= *_i32(a,uint32(S))
aK= *_i32(a,uint32(aJ)+8)
aL=m.T0[aK].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,S,j,0,x+aH+p,l2)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
m:Fn32292(m,l1+352,e)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(c)+184)
*_i32(a,uint32(l1)+364)=aO
c: *_i32(a,uint32(c)+8)=25855404
aP=int32(*_u8(a,uint32(c)+368))
if aP!=0{goto n
}
o:aS=Fn32298(m,e)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(d))=25857368
aU=Fn35521(m,c+252)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(c)+228)=25857888
Fn32607(m,c+232)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=Fn35521(m,L)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
m.G0=c+416
p:bA= *_i32(a,uint32(l2))
if bA<=0{goto q
}
f:bC=m.G0
m.G0=bC+32
return
h:base.Wasm_trap_unreachable()
for{}
g:aZ=m.G0
b=aZ-464
m.G0=b
a0=2
*_u16(a,uint32(b)+40)=uint16(a0)
z=0
*_i32(a,uint32(b)+32)=z
*_u8(a,uint32(b)+28)=uint8(z)
a1=65533
*_u16(a,uint32(b)+16)=uint16(a1)
*_i32(a,uint32(b)+8)=25855404
*_i32(a,uint32(b))=z
*_i32(a,uint32(b)+36)=26254004
Fn35503(m,b+36)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
A=0
*_u8(a,uint32(b)+164)=uint8(A)
*_i32(a,uint32(b)+144)= -2
a3=1
*_u8(a,uint32(b)+140)=uint8(a3)
*_i32(a,uint32(b)+128)=A
Z=0
*_i64(a,uint32(b)+100)=Z
*_i32(a,uint32(b)+192)=A
a4=65535
*_u16(a,uint32(b)+156)=uint16(a4)
T=b+200
*_i64(a,uint32(T)+4)=Z
*_i32(a,uint32(T))=25859152
q=0
*_i32(a,uint32(b)+240)=q
*_i64(a,uint32(b)+232)=0
*_i32(a,uint32(b)+228)=25857888
a5=1
*_u8(a,uint32(b)+224)=uint8(a5)
U=25856312
*_i32(a,uint32(b)+220)=U
*_u8(a,uint32(b)+216)=uint8(q)
*_i32(a,uint32(b)+212)=U
f=b+248
*_i32(a,uint32(f)+80)=q
*_i64(a,uint32(f)+72)= -4294967296
*_u16(a,uint32(f)+68)=uint16(q)
a6=2
*_u16(a,uint32(f)+8)=uint16(a6)
*_i32(a,uint32(f)+4)=26254004
*_i32(a,uint32(f))=25857368
a7=Fn32571(m,b+332)
a=m.M
k=b+344
a8=17
*_u8(a,uint32(k)+10)=uint8(a8)
V=0
*_u16(a,uint32(k)+8)=uint16(V)
*_i32(a,uint32(k)+4)=V
*_i32(a,uint32(k))=25849780
g=0
*_i64(a,uint32(b)+416)=g
r=0
*_u8(a,uint32(b)+408)=uint8(r)
*_i64(a,uint32(b)+400)=4294967295
*_i32(a,uint32(b)+392)=r
*_u8(a,uint32(b)+368)=uint8(r)
*_i32(a,uint32(b)+364)=2
*_i32(a,uint32(b)+360)=b+376
*_i64(a,uint32(b)+424)=g
*_i64(a,uint32(b)+432)=g
*_i64(a,uint32(b)+440)=g
*_i64(a,uint32(b)+448)=g
*_i64(a,uint32(b)+456)=g
s=Fn32493(m,b,l0,r,l2)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(b))=s
ba= *_i32(a,uint32(l2))
if 0<ba{goto d
}
if s==0{goto r
}
B=l1+288
bb= *_i32(a,uint32(s))
bc= *_i32(a,uint32(bb)+8)
m.T0[bc].(func(*base.Module,int32,int32,int32,int32))(m,s,B,b+8,l2)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn32505(m,b+156,B,l2)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l2))
if 0<bf{goto d
}
l=l1+4
t=Fn32494(m,b+12,B,l,0,l2)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
W= *_i32(a,uint32(b)+196)
bh= *_i32(a,uint32(W))
bi= *_i32(a,uint32(bh)+8)
C=m.T0[bi].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,W,l,0,t,l2)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
D= *_i32(a,uint32(b)+192)
bk= *_i32(a,uint32(b)+144)
if 0<bk{goto s
}
bo= *_i32(a,uint32(D))
bp= *_i32(a,uint32(bo)+8)
bq=m.T0[bp].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,D,l,0,C+t,l2)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
X= *_i32(a,uint32(b)+188)
bs= *_i32(a,uint32(X))
bt= *_i32(a,uint32(bs)+8)
bu=m.T0[bt].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,X,l,0,bq+C+t,l2)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
t:Fn32292(m,l1+352,k)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(b)+184)
*_i32(a,uint32(l1)+364)=bx
d:by=Fn32446(m,b)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
m.G0=b+464
goto p
e:if 0<=i{goto g
}
ag= *_i32(a,uint32(l0)+224)
J=ag
goto j
a:return
i: *_i32(a,uint32(l2))=7
goto g
k: *_i32(a,uint32(l2))=5
goto c
l:aC= *_i32(a,uint32(c)+188)
aD=Fn32629(m,c+144,y,aC,j,x+p,l2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto m
n:aQ= *_i32(a,uint32(c)+360)
Fn34280(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto o
r: *_i32(a,uint32(l2))=5
goto d
s:bl= *_i32(a,uint32(b)+188)
bm=Fn32629(m,b+144,D,bl,l,C+t,l2)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto t
q:Fn32081(m,l1+4,l2)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto f
goto f
}
func Fn32921(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var d,au,av,aw,b,r,ax,L,N,c,ay,az,aA,aB,aC,aD int32
var aE,p,aF,s,aG,aH,aI,aJ,aK,aL,aM,aN,aO,A,aP,t int32
var aQ,B,aR,u,aS,aT,O,C,aU,P,Q,aV,R,S,h,aW int32
var aX,aY,aZ,T,a0,a1,g,a2,a3,a4,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,U,bn,bo,bp int32
var D,bq,br,E,bs,v,bt,bu,V,F,bv,W,X,bw,Y,Z int32
var i,bx,by,bz,bA,aa,bB,bC,n,bD,ab,bE,bF,bG,bH,bI int32
var bJ,ac,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX int32
var bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,ad,b9,ca,cb,G int32
var cc,cd,H,ce,w,cf,cg,ae,I,ch,af,ag,ci,ah,ai,j int32
var cj,ck,cl,cm,aj,cn,co,o,cp,cq,cr,cs,ct,ak,cu,cv int32
var cw,cx,cy,cz,cA,cB,cC,J,cD,cE,cF,al,cG,cH,cI,cJ int32
var cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,f,e,K int32
var cX,cY,cZ,c0,c1,c2,am,k,l,c3,c4,c5,c6,c7,c8,c9 int32
var da,db,dc,dd,de int32
var an int64
var q,ao,ap,x,df,dg,aq,ar,y,dh,di,as,at,z,dj float64
_,_,_,_,_,_,_=a7,bI,cs,c0,c3,c5,dd
d=0
au=m.G0
av=m.G4
if au-av<65536{goto o
}
aw=m.G0
b=aw-192
m.G0=b
r=0
*_i32(a,uint32(l3))=r
*_i32(a,uint32(l2))=r
*_i32(a,uint32(l4))=r
ax= *_i32(a,uint32(l5))
if ax<=r{goto p
}
q:m.G0=b+192
return
o:base.Wasm_trap_unreachable()
for{}
p:L=2
*_u16(a,uint32(b)+124)=uint16(L)
N=26254004
*_i32(a,uint32(b)+120)=N
*_u16(a,uint32(b)+60)=uint16(L)
*_i32(a,uint32(b)+56)=N
c=b+32
an=0
*_i64(a,uint32(c)+8)=an
*_i64(a,uint32(c)+16)=an
*_i32(a,uint32(c))=25887940
ay= *_i32(a,uint32(l0))
az= *_i32(a,uint32(ay)+56)
aA=m.T0[az].(func(*base.Module,int32,float64,int32,int32)int32)(m,l0,l1,0,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{goto r
}
cJ= *_i32(a,uint32(l0))
cK= *_i32(a,uint32(cJ)+60)
cL=m.T0[cK].(func(*base.Module,int32,float64,int32,int32)int32)(m,l0,l1,1,c)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL!=0{goto s
}
cT= *_i32(a,uint32(l0))
cU= *_i32(a,uint32(cT)+24)
m.T0[cU].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,l0,l1,0,b+188,b+184,l5)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW= *_i32(a,uint32(l5))
if 0<cW{k=d
l=d
goto c
}
f=d
e=d
b:K=Fn34278(m,76)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if K!=0{goto t
}
u: *_i32(a,uint32(l2))=K
if e==0{goto v
}
if f==0{goto w
}
c2= *_i32(a,uint32(e)+72)
if c2!=0{goto x
}
*_i32(a,uint32(l3))=e
*_i32(a,uint32(l4))=f
y:am=0
k=am
l=am
c:c3=Fn33785(m,c)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
c5=Fn35521(m,b+56)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if l!=0{goto z
}
A:if k!=0{goto B
}
g:dd=Fn35521(m,b+120)
a=m.M
de=m.ExcPending
if de==0{goto q
}
a:return
r:aC= *_i32(a,uint32(c)+16)
Fn33748(m,aC,b+120)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(c)+16)
p= *_i32(a,uint32(aE)+68)
*_i32(a,uint32(b)+188)=p
aF= *_i32(a,uint32(c)+16)
s= *_i32(a,uint32(aF)+72)
*_i32(a,uint32(b)+184)=s
q= *_f64(a,uint32(c)+8)
aG= *_i32(a,uint32(c)+16)
aH= *_i32(a,uint32(aG)+72)
if aH==0{goto C
}
D:aK= *_i32(a,uint32(c)+16)
aL= *_i32(a,uint32(aK)+72)
if aL==0{f=d
e=d
goto b
}
aM= *_i32(a,uint32(c)+20)
aN= *_i32(a,uint32(aM)+72)
if base.F64_gt(base.F64_add(l1,float64(3.1536e+10)),q)==0{f=d
e=d
goto b
}
if aN!=0{f=d
e=d
goto b
}
E:ao=base.F64_add(base.F64_add(q,base.F64_convert_i32_s(p)),base.F64_convert_i32_s(s))
aO=m.G0
A=aO-16
m.G0=A
aP= *_i32(a,uint32(l5))
if 0<aP{goto h
}
ap=float64(8.64e+07)
x=base.F64_floor(base.F64_div(ao,ap))
*_i32(a,uint32(b+24))=base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(ao),base.F64_mul(x,ap)))
if base.F64_lt(x,float64(-2.147483648e+09))|base.F64_gt(x,float64(2.147483647e+09))!=0{goto F
}
Fn32144(m,base.I32_trunc_sat_f64_s(x),b+28,b+23,b+22,b+21,A+14,l5)
a=m.M
h:m.G0=A+16
t=0
aQ= *_i32(a,uint32(l5))
if t<aQ{k=d
l=t
goto c
}
B= *_i32(a,uint32(b)+28)
aR=int32(*_i8(a,uint32(b)+23))
u=int32(*_i8(a,uint32(b)+22))
if uint32(u-22)<=6{goto G
}
Q=7
aV=base.I32_div_s(u+6,Q)
if uint32(u-29)<uint32(Q){goto H
}
R=aV
I:S=R
J:h=Fn34278(m,32)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if h!=0{goto K
}
L:a0= *_i32(a,uint32(c)+20)
Fn33748(m,a0,b+56)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
g=Fn34278(m,88)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if g!=0{goto M
}
N:a9= *_i32(a,uint32(c)+20)
ba= *_i32(a,uint32(a9)+68)
if p!=ba{goto d
}
bb= *_i32(a,uint32(l0))
bc= *_i32(a,uint32(bb)+56)
bd=m.T0[bc].(func(*base.Module,int32,float64,int32,int32)int32)(m,l0,q,0,c)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd==0{goto d
}
bf= *_i32(a,uint32(c)+16)
bg= *_i32(a,uint32(bf)+72)
if bg==0{goto O
}
P:bj= *_i32(a,uint32(c)+16)
bk= *_i32(a,uint32(bj)+72)
if bk==0{goto d
}
bl= *_i32(a,uint32(c)+20)
bm= *_i32(a,uint32(bl)+72)
if bm!=0{goto d
}
Q:df= *_f64(a,uint32(c)+8)
if base.F64_lt(df,base.F64_add(q,float64(3.1536e+10)))==0{goto d
}
dg= *_f64(a,uint32(c)+8)
U= *_i32(a,uint32(c)+16)
bn= *_i32(a,uint32(U)+68)
bo= *_i32(a,uint32(U)+72)
aq=base.F64_add(base.F64_add(dg,base.F64_convert_i32_s(bn)),base.F64_convert_i32_s(bo))
bp=m.G0
D=bp-16
m.G0=D
bq= *_i32(a,uint32(l5))
if 0<bq{goto i
}
ar=float64(8.64e+07)
y=base.F64_floor(base.F64_div(aq,ar))
*_i32(a,uint32(b+24))=base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(aq),base.F64_mul(y,ar)))
if base.F64_lt(y,float64(-2.147483648e+09))|base.F64_gt(y,float64(2.147483647e+09))!=0{goto R
}
Fn32144(m,base.I32_trunc_sat_f64_s(y),b+28,b+23,b+22,b+21,D+14,l5)
a=m.M
i:m.G0=D+16
br= *_i32(a,uint32(l5))
if 0<br{k=g
l=t
goto c
}
E= *_i32(a,uint32(b)+28)
bs=int32(*_i8(a,uint32(b)+23))
v=int32(*_i8(a,uint32(b)+22))
if uint32(v-22)<=6{goto S
}
X=7
bw=base.I32_div_s(v+6,X)
if uint32(v-29)<uint32(X){goto T
}
Y=bw
U:Z=Y
V:i=Fn34278(m,32)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if i!=0{goto W
}
X:bB= *_i32(a,uint32(c)+20)
Fn33748(m,bB,b+56)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
n=Fn34278(m,88)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if n!=0{goto Y
}
Z:ac= *_i32(a,uint32(c)+16)
bK= *_i32(a,uint32(ac)+68)
bL= *_i32(a,uint32(ac)+72)
bM= *_i32(a,uint32(n))
bN= *_i32(a,uint32(bM)+40)
bO=m.T0[bN].(func(*base.Module,int32,float64,int32,int32,int32,int32)int32)(m,n,l1,bK,bL,1,b+8)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO==0{goto e
}
dh= *_f64(a,uint32(b)+8)
if base.F64_gt(dh,l1)!=0{goto e
}
bQ= *_i32(a,uint32(c)+20)
bR= *_i32(a,uint32(bQ)+68)
if p!=bR{goto e
}
bS= *_i32(a,uint32(c)+20)
bT= *_i32(a,uint32(bS)+72)
if s==bT{al=n
goto j
}
e:bU= *_i32(a,uint32(n))
bV= *_i32(a,uint32(bU)+4)
m.T0[bV].(func(*base.Module,int32))(m,n)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
d:bX= *_i32(a,uint32(l0))
bY= *_i32(a,uint32(bX)+60)
bZ=m.T0[bY].(func(*base.Module,int32,float64,int32,int32)int32)(m,l0,l1,1,c)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ==0{goto f
}
b1= *_i32(a,uint32(c)+16)
b2= *_i32(a,uint32(b1)+72)
if b2==0{goto aa
}
ab:b5= *_i32(a,uint32(c)+16)
b6= *_i32(a,uint32(b5)+72)
if b6==0{goto f
}
b7= *_i32(a,uint32(c)+20)
b8= *_i32(a,uint32(b7)+72)
if b8!=0{goto f
}
ac:di= *_f64(a,uint32(c)+8)
ad= *_i32(a,uint32(c)+16)
b9= *_i32(a,uint32(ad)+68)
ca= *_i32(a,uint32(ad)+72)
as=base.F64_add(base.F64_add(di,base.F64_convert_i32_s(b9)),base.F64_convert_i32_s(ca))
cb=m.G0
G=cb-16
m.G0=G
cc= *_i32(a,uint32(l5))
if 0<cc{goto k
}
at=float64(8.64e+07)
z=base.F64_floor(base.F64_div(as,at))
*_i32(a,uint32(b+24))=base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(as),base.F64_mul(z,at)))
if base.F64_lt(z,float64(-2.147483648e+09))|base.F64_gt(z,float64(2.147483647e+09))!=0{goto ad
}
Fn32144(m,base.I32_trunc_sat_f64_s(z),b+28,b+23,b+22,b+21,G+14,l5)
a=m.M
k:m.G0=G+16
cd= *_i32(a,uint32(l5))
if 0<cd{k=g
l=t
goto c
}
H= *_i32(a,uint32(b)+28)
ce=int32(*_i8(a,uint32(b)+23))
w=int32(*_i8(a,uint32(b)+22))
if uint32(w-22)<=6{goto ae
}
ag=7
ci=base.I32_div_s(w+6,ag)
if uint32(w-29)<uint32(ag){goto af
}
ah=ci
ag:ai=ah
ah:j=Fn34278(m,32)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if j!=0{goto ai
}
aj:cn= *_i32(a,uint32(c)+20)
Fn33748(m,cn,b+56)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
o=Fn34278(m,88)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if o!=0{goto ak
}
al:ak= *_i32(a,uint32(c)+16)
cu= *_i32(a,uint32(ak)+68)
cv= *_i32(a,uint32(ak)+72)
cw= *_i32(a,uint32(o))
cx= *_i32(a,uint32(cw)+36)
cy=m.T0[cx].(func(*base.Module,int32,float64,int32,int32,int32,int32)int32)(m,o,l1,cu,cv,0,b+8)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy!=0{goto am
}
an:cA= *_i32(a,uint32(o))
cB= *_i32(a,uint32(cA)+4)
m.T0[cB].(func(*base.Module,int32))(m,o)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
f:J=0
if g==J{goto ao
}
cD= *_i32(a,uint32(g))
cE= *_i32(a,uint32(cD)+4)
m.T0[cE].(func(*base.Module,int32))(m,g)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
f=J
e=0
goto b
ap:if base.F64_gt(base.F64_add(l1,float64(3.1536e+10)),q)==0{f=d
e=d
goto b
}
goto E
C:aI= *_i32(a,uint32(c)+20)
aJ= *_i32(a,uint32(aI)+72)
if aJ!=0{goto ap
}
goto D
F: *_i32(a,uint32(l5))=1
goto h
G:if B&3!=0{C=0
goto l
}
aS=base.I32_rem_s(B,int32(100))
if aS!=0{C=12
goto l
}
aT=base.I32_rem_s(B,int32(400))
if aT!=0{goto aq
}
O=12
ar:C=O
l:aU=int32(*_i8(a,uint32(C+aR)+uint32(_consts[239])))
if aU<u+7{goto as
}
P=4
at:S=P
goto J
aq:O=0
goto ar
as:P= -1
goto at
H:R= -1
goto I
K:aX=int32(*_i8(a,uint32(b)+23))
aY=int32(*_i8(a,uint32(b)+21))
aZ= *_i32(a,uint32(b)+24)
T=0
*_i32(a,uint32(h)+28)=T
*_i32(a,uint32(h)+24)=1
*_i32(a,uint32(h)+20)=aZ
*_i32(a,uint32(h)+16)=S
*_i32(a,uint32(h)+12)=aY
*_i32(a,uint32(h)+8)=T
*_i32(a,uint32(h)+4)=aX
*_i32(a,uint32(h))=25866260
goto L
M:a3= *_i32(a,uint32(c)+20)
a4= *_i32(a,uint32(a3)+72)
a5= *_i32(a,uint32(b)+28)
a6= *(*int32)(unsafe.Add(a,_consts[240]))
a7=Fn33758(m,g,b+56,p,a4,h,a5,a6)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto N
j:Fn33748(m,g,b+120)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH= *_i32(a,uint32(g)+68)
*_i32(a,uint32(b)+188)=cH
cI= *_i32(a,uint32(g)+72)
*_i32(a,uint32(b)+184)=cI
f=al
e=g
goto b
O:bh= *_i32(a,uint32(c)+20)
bi= *_i32(a,uint32(bh)+72)
if bi!=0{goto Q
}
goto P
R: *_i32(a,uint32(l5))=1
goto i
S:if E&3!=0{F=0
goto m
}
bt=base.I32_rem_s(E,int32(100))
if bt!=0{F=12
goto m
}
bu=base.I32_rem_s(E,int32(400))
if bu!=0{goto au
}
V=12
av:F=V
m:bv=int32(*_i8(a,uint32(F+bs)+uint32(_consts[239])))
if bv<v+7{goto aw
}
W=4
ax:Z=W
goto V
au:V=0
goto av
aw:W= -1
goto ax
T:Y= -1
goto U
W:by=int32(*_i8(a,uint32(b)+23))
bz=int32(*_i8(a,uint32(b)+21))
bA= *_i32(a,uint32(b)+24)
aa=0
*_i32(a,uint32(i)+28)=aa
*_i32(a,uint32(i)+24)=1
*_i32(a,uint32(i)+20)=bA
*_i32(a,uint32(i)+16)=Z
*_i32(a,uint32(i)+12)=bz
*_i32(a,uint32(i)+8)=aa
*_i32(a,uint32(i)+4)=by
*_i32(a,uint32(i))=25866260
goto X
Y:ab= *_i32(a,uint32(c)+20)
bE= *_i32(a,uint32(ab)+68)
bF= *_i32(a,uint32(ab)+72)
bG= *_i32(a,uint32(b)+28)
bH= *(*int32)(unsafe.Add(a,_consts[240]))
bI=Fn33758(m,n,b+56,bE,bF,i,bG-1,bH)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto Z
aa:b3= *_i32(a,uint32(c)+20)
b4= *_i32(a,uint32(b3)+72)
if b4!=0{goto ac
}
goto ab
ad: *_i32(a,uint32(l5))=1
goto k
ae:if H&3!=0{I=0
goto n
}
cf=base.I32_rem_s(H,int32(100))
if cf!=0{I=12
goto n
}
cg=base.I32_rem_s(H,int32(400))
if cg!=0{goto ay
}
ae=12
az:I=ae
n:ch=int32(*_i8(a,uint32(I+ce)+uint32(_consts[239])))
if ch<w+7{goto aA
}
af=4
aB:ai=af
goto ah
ay:ae=0
goto az
aA:af= -1
goto aB
af:ah= -1
goto ag
ai:ck=int32(*_i8(a,uint32(b)+23))
cl=int32(*_i8(a,uint32(b)+21))
cm= *_i32(a,uint32(b)+24)
aj=0
*_i32(a,uint32(j)+28)=aj
*_i32(a,uint32(j)+24)=1
*_i32(a,uint32(j)+20)=cm
*_i32(a,uint32(j)+16)=ai
*_i32(a,uint32(j)+12)=cl
*_i32(a,uint32(j)+8)=aj
*_i32(a,uint32(j)+4)=ck
*_i32(a,uint32(j))=25866260
goto aj
ak:cq= *_i32(a,uint32(g)+80)
cr= *(*int32)(unsafe.Add(a,_consts[240]))
cs=Fn33758(m,o,b+56,p,s,j,cq-1,cr)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto al
am:dj= *_f64(a,uint32(b)+8)
if base.F64_le(dj,q)==0{al=o
goto j
}
goto an
ao:f=J
e=0
goto b
s:cN= *_i32(a,uint32(c)+20)
Fn33748(m,cN,b+120)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP= *_i32(a,uint32(c)+20)
cQ= *_i32(a,uint32(cP)+68)
*_i32(a,uint32(b)+188)=cQ
cR= *_i32(a,uint32(c)+20)
cS= *_i32(a,uint32(cR)+72)
*_i32(a,uint32(b)+184)=cS
f=d
e=d
goto b
t:cY= *_i32(a,uint32(b)+188)
cZ= *_i32(a,uint32(b)+184)
c0=Fn33751(m,K,b+120,cY,cZ)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto u
v:k=e
l=f
goto c
w:k=e
l=f
goto c
x: *_i32(a,uint32(l4))=e
*_i32(a,uint32(l3))=f
goto y
z:c7= *_i32(a,uint32(l))
c8= *_i32(a,uint32(c7)+4)
m.T0[c8].(func(*base.Module,int32))(m,l)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto A
B:da= *_i32(a,uint32(k))
db= *_i32(a,uint32(da)+4)
m.T0[db].(func(*base.Module,int32))(m,k)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
goto g
goto g
}
func Fn33048(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var h,a9,ba,bb,b,bc,bd,u,H,j,ae,be,af,bf,d,v int32
var w,ag,ah,ai,aj,ak,al,am,an,I,J,ao,ap,aq,ar,as int32
var x,y,bg,K,L,i,N,at,au,av,O,bh,P,aw,k,ax int32
var ay,bi,bj,az,Q,aA,c,R,S,e,aB,aC,T,aD,f,g int32
var aE,U,aF,bk,aG,aH,aI,aJ,V,aK,aL,bl,l,aM,aN,W int32
var aO,bm,aP,aQ,aR,X,bn,Y,aS,n,aT,o,z,p,A,q int32
var B,aU,bo,C,aV,D,aW,Z,bp,aa,aX,ab,aY,aZ,ac,r int32
var s,a0,E,F,ad,a1,bq,br,a2,a3,a4,a5,t,bs,bt,G int32
var bu,bv,bw,bx,a6,by,bz,a7,a8,bA int32
h=0
a9=m.G0
ba=m.G4
if a9-ba<65536{goto k
}
bb=m.G0
b=bb-256
m.G0=b
bc= *_i32(a,uint32(l5))
if 0<bc{goto a
}
*_i32(a,uint32(l4)+4)=0
switch l2{case 0:goto a
case 1:goto l
default:}
m:base.MemoryFill(m,b,int32(0),int32(256))
u= *_i32(a,uint32(l0)+64)
H= *_i32(a,uint32(l0)+60)
j=u+H<<1
ae=int32(*_u16(a,uint32(j+28)))
if ae!=0{goto n
}
o:af=int32(*_u16(a,uint32(j+30)))
if af!=0{goto p
}
q:d= *_i32(a,uint32(l0)+68)
v= *_i32(a,uint32(l0)+72)
if l2<=0{x=h
goto f
}
if l2!=1{goto r
}
ao=h
ap=h
s:aq= *_i32(a,uint32(l1+ao<<2))
ar=4096
if aq&-8==ar{goto t
}
as=0
u:x=as|ap
f:y=int32(*_u16(a,uint32(d+v<<1-2)))
bg=int32(*_u16(a,uint32(d)+2))
K=j
L=h
i=bg
v:N=int32(*_u16(a,uint32(K)))
if N==0{k=i
goto g
}
if int32(uint32(x)>>(uint(L)%32))&1!=0{k=i
goto g
}
at=d+N<<1
au=int32(*_u16(a,uint32(at)))
av=255
if uint32(au&av)<uint32(i&av){goto w
}
O=i
x:bh=int32(uint32(O)>>8)
*_u8(a,uint32(N+b))=uint8(bh)
P=65280
aw=int32(*_u16(a,uint32(at+2)))
k=O&P+(aw&P-au&P|aw&255)
g:ax=L+1
if ax!=8{K=K+2
L=ax
i=k
goto v
}
ay=0
if x!=0{goto c
}
if l3!=0{goto c
}
bi= *_i32(a,uint32(l1))
if bi!=25{goto c
}
bj=int32(*_u16(a,uint32(u)+50))
az=int32(*_u16(a,uint32(d+bj<<1)))
Q=az
aA=(az-k)&65280
y:if l2<=0{o=Q
z=ay
p=y
goto b
}
c=Q
R=l1
S=0
z:e= *_i32(a,uint32(R))
if e!= -1{goto A
}
*_i32(a,uint32(l5))=1
a:m.G0=b+256
return
k:base.Wasm_trap_unreachable()
for{}
l:bd= *_i32(a,uint32(l1))
if bd==103{goto a
}
goto m
n:be=255
*_u8(a,uint32(ae+b))=uint8(be)
goto o
p:bf=255
*_u8(a,uint32(af+b))=uint8(bf)
goto q
r:w=l1
ag=h
ah=h
B:ai= *_i32(a,uint32(w+4))
aj=4096
if ai&-8==aj{goto C
}
ak=0
D:al= *_i32(a,uint32(w))
am=4096
if al&-8==am{goto E
}
an=0
F:I=ak|(an|ah)
J=ag+2
if l2&2147483646!=J{w=w+8
ag=J
ah=I
goto B
}
if l2&1==0{x=I
goto f
}
ao=J
ap=I
goto s
C:ak=int32(1)<<(uint(ai-aj)%32)
goto D
E:an=int32(1)<<(uint(al-am)%32)
goto F
t:as=int32(1)<<(uint(aq-ar)%32)
goto u
w:O=i+256
goto x
c:Q=k
aA=0
goto y
b:if 3<=v{goto G
}
ac=o
H:if ac<=p{goto I
}
if ac-aA<=p{goto J
}
*_i32(a,uint32(l5))=15
goto a
K:o=n
z=ay
p=y
goto b
L:if e<0{n=c
goto d
}
if e<H{goto M
}
if e&2147483640!=4096{n=c
goto d
}
aN=j+e<<1+ -8192
N:W=int32(*_u16(a,uint32(aN)))
if W==0{n=c
goto d
}
aO=W+b
bm=int32(*_u8(a,uint32(aO)))
if bm!=0{goto O
}
aP=d+W<<1
aQ=int32(*_u16(a,uint32(aP)))
aR=255
if uint32(aQ&aR)<uint32(c&aR){goto P
}
X=c
Q:bn=int32(uint32(X)>>8)
*_u8(a,uint32(aO))=uint8(bn)
Y=65280
aS=int32(*_u16(a,uint32(aP+2)))
n=X&Y+(aS&Y-aQ&Y|aS&255)
d:aT=S+1
if l2!=aT{c=n
R=R+4
S=aT
goto z
}
goto K
A:if e!=103{goto L
}
aB=1
aC=S+aB
if l2<=aC{o=c
z=aB
p=y
goto b
}
T=l2<<2+l1-4
aD=l2
f=y
R:g= *_i32(a,uint32(T))
if base.B2i32(g!=103)&base.B2i32(g!= -1)==0{goto S
}
if g<0{l=f
goto e
}
if g<H{goto T
}
if g&2147483640!=4096{l=f
goto e
}
aE=j+g<<1+ -8192
U:U=int32(*_u16(a,uint32(aE)))
if U==0{l=f
goto e
}
aF=U+b
bk=int32(*_u8(a,uint32(aF)))
if bk!=0{goto V
}
aG=d+U<<1
aH=int32(*_u16(a,uint32(aG+2)))
aI=255
if uint32(f&aI)<uint32(aH&aI){goto W
}
aJ=f
X:V=65280
aK=int32(*_u16(a,uint32(aG)))
aL=aJ&V+(aK&V-aH&V)
bl=int32(uint32(aL)>>8)
*_u8(a,uint32(aF))=uint8(bl)
l=aL|aK&255
e:aM=aD-1
if aC<aM{T=T-4
aD=aM
f=l
goto R
}
o=c
z=1
p=l
goto b
S: *_i32(a,uint32(l5))=1
goto a
T:aE=u+g<<1
goto U
V: *_i32(a,uint32(l5))=1
goto a
W:aJ=f+65280
goto X
M:aN=u+e<<1
goto N
O: *_i32(a,uint32(l5))=1
goto a
P:X=c+256
goto Q
G:A=b|1
q=o
B=d+4
aU=v-2
Y:bo=int32(*_u8(a,uint32(A)))
if bo==0{goto Z
}
ab=q
aa:aY=1
aZ=aU-aY
if aZ!=0{A=A+aY
q=ab
B=B+2
aU=aZ
goto Y
}
ac=ab
goto H
Z:C=int32(*_u16(a,uint32(B-2)))
if C<q{goto ab
}
aV=C
ac:if z!=0{goto ad
}
D=aV
ae:aW=255
if uint32(C&aW)<uint32(D&aW){goto af
}
Z=D
ag:bp=int32(uint32(Z)>>8)
*_u8(a,uint32(A))=uint8(bp)
aa=65280
aX=int32(*_u16(a,uint32(B)))
ab=Z&aa+(aX&aa-C&aa|aX&255)
goto aa
ab:aV=q
goto ac
ad:D=q
goto ae
af:Z=D+256
goto ag
I:r=1
s=0
a0=v
ah:E=a0-1
if E<=r{goto ai
}
F=r
ad=r<<1
aj:a1=int32(*_u8(a,uint32(F+b)))
if a1==255{goto h
}
bq= *_i32(a,uint32(l0)+68)
br=int32(*_u8(a,uint32(bq+ad)+1))
a2=a1-br
if a2==s{goto h
}
a5=a2
t=F
ak:if base.B2i32(s==0)&base.B2i32(E<=t)!=0{goto i
}
bs= *_i32(a,uint32(l0)+68)
bt=int32(*_u16(a,uint32(bs+t<<1)))
G= *_i32(a,uint32(l4)+4)
if-1<=G{goto al
}
am:bv=Fn35902(m,l4,G+1,l5)
a=m.M
bw=m.ExcPending
if bw!=0{goto j
}
if bv==0{goto i
}
bx= *_i32(a,uint32(l4)+4)
a6=bx
an:by= *_i32(a,uint32(l4)+16)
*_i32(a,uint32(by+a6<<2))=s&65535|bt<<16
bz= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l4)+4)=bz+1
i:a7=1
a8= *_i32(a,uint32(l0)+72)
if t!=a8-a7{r=t+a7
s=a5
a0=a8
goto ah
}
goto a
ai:a4=r
ao:a5=s
t=a4
goto ak
ap:a4=E
goto ao
h:a3=F+1
if E!=a3{F=a3
ad=ad+2
goto aj
}
goto ap
al:bu= *_i32(a,uint32(l4)+8)
if G<bu{a6=G
goto an
}
goto am
j:return
J:Fn33048(m,l0,l1,l2,1,l4,l5)
a=m.M
bA=m.ExcPending
if bA!=0{goto j
}
goto a
goto a
}
func Fn34568(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var z,bs,an,ao,ap,aq,ar,e,as,at,au,w,av,A,B,C int32
var D,E,aw,q,c,h,r,F,k,ax,bt,bu,ay,bv,s,az int32
var aA,l,bw,bx,G,by,aB,bz,aC,aD,P,aE,aF,bA,Q,aG int32
var aH,bB,aI,bC,aJ,bD,R,bE,H,b,d,f,bF,aK,i,t int32
var aL,u,aM,bG,aN,S,bH,aO,T,I,U,V,W,bI,aP,aQ int32
var aR,J,x,X,Y,aS,aT,aU,aV,aW,Z,aa,ab,aX,aY,bJ int32
var aZ,a0,n,K,a1,ac,bK,j,g,a2,a3,ad,o,bL,bM,a4 int32
var a5,a6,ae,af,bN,bO,bP,a7,v,L,ag,ah,bQ,a8,a9,ba int32
var ai,aj,bb,bR,bS,bT,bU,bV,N,bW,bc,bX,bd,be,ak,bf int32
var bg,bY,al,bh,bi,bZ,bj,b0,bk,b1,b2,O,y,b3,am,b4 int32
var bl,bm,b5,bn,bo,b6,bp,bq,br,p,b7,b8,b9 int32
z=0
bs= *_i32(a,uint32(l1)+8)
an=bs+l2<<1
ao= *_i32(a,uint32(l1)+16)
if an!=ao{goto n
}
o:return
n:ap=an
aq=ao
ar=z
e=z
as=z
at=z
p:au=e+6
w=e+2
av=e+4
A=ap
B=aq
C=ar
D=as
E=at
c:aw=E&255
q=A
c=B
h=C
r=D
d:F=q+2
k=int32(*_u16(a,uint32(q)))
if k&63488!=55296{goto q
}
ay=0
if base.B2i32(k&1024==ay)&base.B2i32(F!=c)==ay{goto r
}
s= *_i32(a,uint32(l0)+32)
az=int32(*_u16(a,uint32(F)))
if az&64512!=56320{R=s
goto g
}
aA=q+4
l=k<<10+az-56613888
bw= *_i32(a,uint32(s)+16)
if bw<=l{goto s
}
G= *_i32(a,uint32(s))
by=int32(*_u8(a,uint32(s)+22))
if by!=0{goto t
}
aB=2040
u:bz=int32(*_u16(a,uint32(G+l>>14<<1+aB)))
aC=int32(*_i16(a,uint32(G+int32(uint32(l)>>8)&62+bz<<1)))
aD=aC&65535
P=int32(uint32(l)>>4)
aE=P&31
if 0<=aC{goto v
}
Q=1
aG=2
aH=G+aD&32767<<(uint(Q)%32)+P&24<<(uint(Q)%32)+int32(uint32(aE)>>(uint(aG)%32))&6
bB=int32(*_u16(a,uint32(aH)))
aI=P&7<<(uint(Q)%32)
bC=int32(*_u16(a,uint32(aH+aI)+2))
aJ=bB<<(uint(aI+aG)%32)&196608|bC
w:bD= *_i32(a,uint32(l0)+32)
H=aJ+l&15
b=aA
d=l
f=bD
e:bF= *_i32(a,uint32(f)+4)
aK=1
i=int32(*_u16(a,uint32(bF+H<<(uint(aK)%32))))
if 64511<uint32(i){goto x
}
t=0
y:aL=t&255
u=int32(*_u16(a,uint32(l0)+26))
if 65024<uint32(i){goto a
}
if uint32(i)<uint32(u){goto a
}
if h==0{goto a
}
aM=0
if base.B2i32(aw==aM)|base.B2i32(uint32(aw)<uint32(aL))==aM{goto a
}
if i==65024{goto z
}
if uint32(d)<=13311{goto A
}
aZ=d<<6&65472
a0=(int32(uint32(d)>>9)+13312)&65534
n=h
h:K=int32(*_u16(a,uint32(n)))
if uint32(K)<uint32(a0){goto B
}
if a0!=K&32766{goto a
}
ac=int32(*_u16(a,uint32(n)+2))
if uint32(ac)<uint32(aZ){goto C
}
if aZ!=ac&65472{goto a
}
bK=int32(*_u16(a,uint32(n)+4))
j=bK|ac<<16&4128768
i:g=int32(uint32(j)>>1)
a2=65536
a3=g-a2
if uint32(d)<uint32(a2){goto D
}
ad= -4
E:o=b+ad
if r!=0{goto F
}
if uint32(a3)<=1048575{goto G
}
*_u16(a,uint32(e))=uint16(g)
a7=o
H:v=a7
L=0
j:if uint32(v)<uint32(b){goto I
}
if b==c{p=c
goto b
}
ai=b
aj=c
J:bb=0
if j&1==bb{q=ai
c=aj
h=bb
r=L
goto d
}
bR= *_i32(a,uint32(f)+4)
if uint32(j)<=131071{goto K
}
if uint32(j)<=2228223{goto L
}
b2= *_i32(a,uint32(f)+12)
O=b2-1
y=u
f:b3= *_i32(a,uint32(l0)+36)
am=int32(*_u16(a,uint32(bR+O<<1)))
b4=int32(*_u16(a,uint32(l0)+22))
if uint32(am)<uint32(y){goto M
}
bl=b4+(am-y)
N:bm=b3+bl&65534
b5=int32(*_u16(a,uint32(bm)))
q=ai
c=aj
h=bm+b5&31<<1+2
r=L
goto d
O:b7=0
*_u8(a,uint32(l1)+24)=uint8(b7)
*_i32(a,uint32(l1)+12)=p
b8= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=p
b9= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=b9+(b8-p)>>1
goto o
b:goto O
P:if b==c{p=c
goto b
}
if aL==0{goto Q
}
if l3!=0{goto R
}
br=h
S:A=b
B=c
C=br
D=r
E=t
goto c
q:ax= *_i32(a,uint32(l0)+32)
bt= *_i32(a,uint32(ax))
bu=int32(*_u16(a,uint32(bt+int32(uint32(k)>>5)&2046)))
H=bu+k&63
b=F
d=k
f=ax
goto e
g:bE= *_i32(a,uint32(R)+12)
H=bE-1
b=F
d=k
f=R
goto e
r:bv= *_i32(a,uint32(l0)+32)
R=bv
goto g
s:bx= *_i32(a,uint32(s)+12)
H=bx-2
b=aA
d=l
f=s
goto e
t:aB=128
goto u
v:aF=1
bA=int32(*_u16(a,uint32(G+aE<<(uint(aF)%32)+aD<<(uint(aF)%32))))
aJ=bA
goto w
x:t=int32(uint32(i)>>(uint(aK)%32))
goto y
a:goto P
z:if 4518<uint32(d){goto T
}
bG=int32(*_u16(a,uint32(e)))
aN=bG-4352
if 18<uint32(aN&65535){goto U
}
S=(d+aN*21)*28-15004
if b==c{T=S
I=b
goto k
}
bH=int32(*_u16(a,uint32(b)))
aO=bH-4519
if 27<uint32(aO&65535){T=S
I=b
goto k
}
T=aO+S
I=b+2
k:U=b-2
*_u16(a,uint32(e))=uint16(T)
if uint32(c)<=uint32(I){goto V
}
V=I
W=U
W:bI=int32(*_u16(a,uint32(V)))
*_u16(a,uint32(W))=uint16(bI)
aP=2
aQ=W+aP
aR=V+aP
if uint32(aR)<uint32(c){V=aR
W=aQ
goto W
}
J=U
x=aQ
l:if J!=x{q=J
c=x
h=0
goto d
}
p=x
goto b
T:J=b
x=c
goto l
U:J=b
x=c
goto l
V:p=U
goto b
A:X=d<<1
Y=int32(*_u16(a,uint32(h)))
if uint32(X)<=uint32(Y){goto X
}
aS=Y
aT=h
Y:aU=1
aV=aT+aS&aU<<(uint(aU)%32)
aW=aV+4
Z=int32(*_u16(a,uint32(aV)+4))
if uint32(Z)<uint32(X){aS=Z
aT=aW
goto Y
}
aa=Z
ab=aW
Z:if X!=aa&32766{goto a
}
aX=int32(*_u16(a,uint32(ab)+2))
if aa&1==0{j=aX
goto i
}
aY=aX<<16
if aY<0{goto a
}
bJ=int32(*_u16(a,uint32(ab)+4))
j=aY|bJ
goto i
X:aa=Y
ab=h
goto Z
B:a1=1
n=n+K&a1<<(uint(a1)%32)+4
goto h
C:if base.I32_extend16_s(K)<0{goto a
}
n=n+6
goto h
D:ad= -2
goto E
F:if uint32(a3)<=1048575{goto aa
}
*_u16(a,uint32(e))=uint16(g)
if uint32(o)<=uint32(av){goto m
}
a4=b+ad
if uint32(au)<uint32(a4){goto ab
}
a5=au
ac:a6=(a5+(-5-e))&-2+2
if a6==0{goto m
}
base.MemoryCopy(m,w,av,a6)
m:a7=o-2
goto H
aa:bL=g&1023|56320
*_u16(a,uint32(w))=uint16(bL)
bM=int32(uint32(j)>>11)-10304
*_u16(a,uint32(e))=uint16(bM)
v=o
L=1
goto j
ab:a5=a4
goto ac
G:if uint32(w)<uint32(o){goto ad
}
ae:bO=int32(uint32(j)>>11)-10304
*_u16(a,uint32(e))=uint16(bO)
bP=g&1023|56320
*_u16(a,uint32(w))=uint16(bP)
v=o+2
L=1
goto j
ad:ae=o
af:af=ae-2
bN=int32(*_u16(a,uint32(af)))
*_u16(a,uint32(ae))=uint16(bN)
if uint32(w)<uint32(af){ae=af
goto af
}
goto ae
I:if uint32(c)<=uint32(b){goto ag
}
ag=v
ah=b
ah:bQ=int32(*_u16(a,uint32(ah)))
*_u16(a,uint32(ag))=uint16(bQ)
a8=2
a9=ag+a8
ba=ah+a8
if uint32(ba)<uint32(c){ag=a9
ah=ba
goto ah
}
ai=v
aj=a9
goto J
ag:p=v
goto b
K:bS= *_i32(a,uint32(f))
bT=int32(*_u16(a,uint32(bS+int32(uint32(j)>>6)&67108862)))
O=bT+g&63
y=u
goto f
L:bU= *_i32(a,uint32(f)+16)
if bU<=g{goto ai
}
N= *_i32(a,uint32(f))
bW=int32(*_u8(a,uint32(f)+22))
if bW!=0{goto aj
}
bc=2040
ak:bX=int32(*_u16(a,uint32(N+g>>14<<1+bc)))
bd=int32(*_i16(a,uint32(N+int32(uint32(g)>>8)&62+bX<<1)))
be=bd&65535
ak=int32(uint32(g)>>4)
bf=ak&31
if 0<=bd{goto al
}
al=1
bh=2
bi=N+be&32767<<(uint(al)%32)+ak&24<<(uint(al)%32)+int32(uint32(bf)>>(uint(bh)%32))&6
bZ=int32(*_u16(a,uint32(bi)))
bj=ak&7<<(uint(al)%32)
b0=int32(*_u16(a,uint32(bi+bj)+2))
bk=bZ<<(uint(bj+bh)%32)&196608|b0
am:b1=int32(*_u16(a,uint32(l0)+26))
O=bk+g&15
y=b1
goto f
ai:bV= *_i32(a,uint32(f)+12)
O=bV-2
y=u
goto f
aj:bc=128
goto ak
al:bg=1
bY=int32(*_u16(a,uint32(N+bf<<(uint(bg)%32)+be<<(uint(bg)%32))))
bk=bY
goto am
M:bl=am
goto N
Q:bn=0
if uint32((i+1024)&65535)<1026{A=b
B=c
C=bn
D=r
E=t
goto c
}
bo= *_i32(a,uint32(l0)+36)
if bo==0{A=b
B=c
C=bn
D=r
E=t
goto c
}
b6=int32(*_u16(a,uint32(l0)+22))
if uint32(i)<uint32(u){goto an
}
bp=b6+(i-u)
ao:if uint32(d)<65536{goto ap
}
bq= -4
aq:ap=b
aq=c
ar=bo+bp&65534
e=b+bq
as=base.B2i32(65535<uint32(d))
at=t
goto p
an:bp=i
goto ao
ap:bq= -2
goto aq
R:br=0
goto S
}
func Fn35023(m*base.Module,l0 int32,l1 int32){a:=m.M
var bO,b,l,C,D,x,bP,j,E,ab,bQ,bR,F,bS,bT,G int32
var aT,aU,bU,aV,aW,bV,ac,aX,ad,aY,n,e,o,r,bW,c int32
var bX,aZ,ae,bY,a0,bZ,a1,a2,H,af,a3,s,b0,I,b1,ag int32
var ah,a4,a5,J,a6,y,t,ai,a7,a8,aj,b2,a9,d,K,ba int32
var ak,b3,bb,bc,bd,al,b4,be,b5,bf,bg,am,b6,bh,an,bi int32
var b7,ao,bj,bk,b8,bl,ap,bm,b9,ca,cb,aq,bn,cc,p,bo int32
var bp,ar,L,as,z,at,A,cd,bq,br,bs,N,O,P,Q,R int32
var ce,f,q,g,cf,cg,S,ch,au,bt,av,bu,T,ci,cj,U int32
var V,W,bv,aw,u,ax,ay,az,aA,ck,aB,aC,X,aD,aE,aF int32
var aG,aH,cl,aI,aJ,aK,Y,aL,aM,aN,aO,aP,B,Z,k,bw int32
var bx,aQ,by,aR,cm,aS,bz,bA,bB,bC,bD,bE,h,bF,i,cn int32
var bG,co,bH,cp,bI,cq,bJ,cr,bK,cs,bL,ct,bM,cu,aa,bN int32
var cv,v,w,cw int32
_=cd
bO=m.G0
b=bO-16
m.G0=b
l= *_i32(a,uint32(l0)+20)
C= *_i32(a,uint32(l0)+16)
D= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+8)
bP= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+8)=bP
*_i32(a,uint32(b)+4)=0
j= *_i32(a,uint32(l0)+4)
E= *_i32(a,uint32(j)+8)
ab= *_i32(a,uint32(E)+40)
bQ= *_i32(a,uint32(E)+64)
if bQ==1{goto s
}
ac= *_i32(a,uint32(j)+52)
aX=int32(*_i8(a,uint32(j)+35))
ad= *_i32(a,uint32(ab)+24)
aY= *_i32(a,uint32(j)+56)
if aY==0{goto h
}
if uint32(l)<=uint32(C){goto h
}
L=aY
as=C
z=x
at=ac
t:if uint32(D)<=uint32(z){N=L
O=as
P=z
Q=at
R=0
goto e
}
A=int32(*_u16(a,uint32(z)))
cd=base.B2i32(A&64512==56320)
if A&64512==56320{goto u
}
bq=L
v:if A&64512==56320{goto w
}
br=0
x:if A&64512==56320{goto y
}
bs=12
z:N=bq
O=as
P=z+br
Q=at
R=bs
e: *_i32(a,uint32(l1))=R
ce= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ce)+56)=N
f=O
q=P
g=Q
c:cf= *_i32(a,uint32(l1))
if 0<cf{v=f
w=g
goto b
}
if g&255==0{v=f
w=g
goto b
}
cg=int32(*_u8(a,uint32(l0)+2))
if cg==0{v=f
w=g
goto b
}
if uint32(q)<uint32(D){v=f
w=g
goto b
}
S= *_i32(a,uint32(l0)+4)
ch= *_i32(a,uint32(S)+56)
if ch!=0{v=f
w=g
goto b
}
au= *_i32(a,uint32(l0)+8)
bt=q-au
av=bt>>1
if av<=0{goto A
}
bu=1
T=av-bu
ci=int32(*_u16(a,uint32(au+T<<(uint(bu)%32))))
if ci&64512!=56320{U=T
goto f
}
if T!=0{goto B
}
C:U=av-2
f: *_i32(a,uint32(b)+12)=f
V=26227236
W=1
bv=b+12
aw=b+8
u= *_i32(a,uint32(bv))
if aw==0{goto i
}
ax= *_i32(a,uint32(aw))
if ax==0{goto i
}
if uint32(u)<uint32(l){goto D
}
aM=V
aN=u
aO=W
aP=ax
j: *_i32(a,uint32(aw))=aP
B=aM
Z=aN
k=aO
g: *_i32(a,uint32(bv))=Z
if 0<k{goto E
}
F:cv= *_i32(a,uint32(b)+12)
v=cv
w=0
b: *_i32(a,uint32(l0)+16)=v
*_i32(a,uint32(l0)+8)=q
cw= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(cw)+52)=base.I32_extend8_s(w)
G:m.G0=b+16
return
s: *_i32(a,uint32(l0)+4)=ab
bR= *_i32(a,uint32(j)+56)
*_i32(a,uint32(ab)+56)=bR
Fn35163(m,l0,l1)
a=m.M
F= *_i32(a,uint32(E)+40)
bS= *_i32(a,uint32(F)+56)
*_i32(a,uint32(j)+56)=bS
bT= *_i32(a,uint32(l1))
if bT==15{goto H
}
I: *_i32(a,uint32(l0)+4)=j
goto G
H:G=int32(*_i8(a,uint32(F)+63))
if 0<G{goto J
}
aV=F
aW=G
K: *_u8(a,uint32(j)+63)=uint8(aW)
bV=0
*_u8(a,uint32(aV)+63)=uint8(bV)
goto I
J:if G!=0{goto L
}
M:aU= *_i32(a,uint32(E)+40)
bU=int32(*_u8(a,uint32(aU)+63))
aV=aU
aW=bU
goto K
L:aT=76
base.MemoryCopy(m,j+aT,F+aT,G)
goto M
h:if uint32(D)<=uint32(x){goto N
}
n=x
e=C
o=ac
r=x+2
O: *_i32(a,uint32(b)+4)=65535
bW= *_i32(a,uint32(l0)+20)
if uint32(e)<uint32(bW){goto P
}
*_i32(a,uint32(l1))=15
f=e
q=n
g=o
goto c
N:f=C
q=x
g=ac
goto c
k:ar=n+2
if c&63488!=55296{N=c
O=e
P=ar
Q=o
R=10
goto e
}
if c&1024==0{L=c
as=e
z=ar
at=o
goto t
}
N=c
O=e
P=ar
Q=o
R=12
goto e
Q:f=p
q=n+2
g=ai
goto c
a:bo=2
bp=n+bo
if uint32(bp)<uint32(D){n=bp
e=p
o=ai
r=r+bo
goto O
}
goto Q
l: *_i32(a,uint32(l1))=15
p=d
goto a
R:aq= *_i32(a,uint32(l0)+4)
bn=int32(*_i8(a,uint32(aq)+63))
cc=bn+1
*_u8(a,uint32(aq)+63)=uint8(cc)
*_u8(a,uint32(aq+bn+76))=uint8(K)
goto l
P:c=int32(*_u16(a,uint32(n)))
if 31<uint32(c){goto S
}
if int32(1)<<(uint(c)%32)&134266880!=0{*_i32(a,uint32(l1))=12
bX= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bX)+56)=c
f=e
q=n+2
g=o
goto c
}
S:aZ=1
ae=2
bY= *_i32(a,uint32(ad)+188)
a0= *_i32(a,uint32(ad)+52)
bZ=int32(*_u16(a,uint32(a0+int32(uint32(c)>>9)&126)))
a1= *_i32(a,uint32(a0+int32(uint32(c)>>(uint(ae)%32))&252+bZ<<(uint(ae)%32)))
a2=c&15
H=int32(*_u16(a,uint32(bY+a1<<5&2097120+a2<<(uint(aZ)%32))))
if uint32(H)<256{goto T
}
af=ae
U:if int32(uint32(a1)>>(uint(a2)%32))&65536!=0{goto V
}
if base.B2i32(aX==0)&base.B2i32(uint32((c+1792)&65535)<59136)!=0{goto m
}
if H==0{goto m
}
*_i32(a,uint32(b)+4)=H
y=af
n:if uint32(y-3)<4294967294{goto d
}
t= *_i32(a,uint32(b)+4)
if base.B2i32(y==1)&base.B2i32(127<uint32(t))!=0{goto d
}
if y!=2{goto o
}
if 23901<uint32((t+24159)&65534){goto d
}
if uint32((t+95)&254)<94{goto o
}
d: *_i32(a,uint32(b)+4)=65535
goto k
T:af=aZ
goto U
o:if t==65535{goto k
}
ai=base.B2i32(255<uint32(t))
if base.I32_extend8_s(o)==ai{d=e
goto p
}
if 255<uint32(t){goto W
}
a7=15
X: *_u8(a,uint32(e))=uint8(a7)
a8=e+1
aj= *_i32(a,uint32(b)+8)
if aj==0{d=a8
goto p
}
b2= *_i32(a,uint32(l0)+8)
a9=1
*_i32(a,uint32(aj))=(r-b2)>>(uint(a9)%32)-a9
*_i32(a,uint32(b)+8)=aj+4
d=a8
p:K= *_i32(a,uint32(b)+4)
if uint32(K)<=255{goto Y
}
bc=int32(uint32(K)>>8)^ -128
if uint32(d)<uint32(l){goto Z
}
ao= *_i32(a,uint32(l0)+4)
bj=int32(*_i8(a,uint32(ao)+63))
bk=1
b8=bj+bk
*_u8(a,uint32(ao)+63)=uint8(b8)
bl=76
*_u8(a,uint32(ao+bj+bl))=uint8(bc)
ap= *_i32(a,uint32(l0)+4)
bm=int32(*_i8(a,uint32(ap)+63))
b9=bm+bk
*_u8(a,uint32(ap)+63)=uint8(b9)
ca=int32(*_u8(a,uint32(b)+4))
cb=ca^128
*_u8(a,uint32(bm+ap+bl))=uint8(cb)
goto l
V: *_i32(a,uint32(b)+4)=H
y=af
goto n
m:a3= *_i32(a,uint32(ad)+224)
if a3==0{goto d
}
s=0
b0=m.G0
I=b0-16
m.G0=I
b1=Fn35055(m,a3,c,s,s,s,s,I+12,aX,1)
a=m.M
if b1<2{J=s
goto q
}
ag= *_i32(a,uint32(I)+12)
ah=int32(uint32(ag)>>24)&31
if 3<uint32(ah){J=s
goto q
}
*_i32(a,uint32(b+4))=ag&16777215
a4=0
if ag<a4{goto aa
}
a5=a4-ah
ab:J=a5
q:m.G0=I+16
a6=J>>31
y=J^a6-a6
goto n
aa:a5=ah
goto ab
W:a7=14
goto X
Y:if uint32(l)<=uint32(d){goto R
}
*_u8(a,uint32(d))=uint8(K)
ba=d+1
ak= *_i32(a,uint32(b)+8)
if ak==0{p=ba
goto a
}
b3= *_i32(a,uint32(l0)+8)
bb=1
*_i32(a,uint32(ak))=(r-b3)>>(uint(bb)%32)-bb
*_i32(a,uint32(b)+8)=ak+4
p=ba
goto a
Z: *_u8(a,uint32(d))=uint8(bc)
bd=d+1
al= *_i32(a,uint32(b)+8)
if al!=0{goto ac
}
ad:b5=int32(*_u8(a,uint32(b)+4))
bf=b5^ -128
if uint32(bd)<uint32(l){goto ae
}
an= *_i32(a,uint32(l0)+4)
bi=int32(*_i8(a,uint32(an)+63))
b7=bi+1
*_u8(a,uint32(an)+63)=uint8(b7)
*_u8(a,uint32(an+bi+76))=uint8(bf)
*_i32(a,uint32(l1))=15
p=bd
goto a
ac:b4= *_i32(a,uint32(l0)+8)
be=1
*_i32(a,uint32(al))=(r-b4)>>(uint(be)%32)-be
*_i32(a,uint32(b)+8)=al+4
goto ad
ae: *_u8(a,uint32(d)+1)=uint8(bf)
bg=d+2
am= *_i32(a,uint32(b)+8)
if am==0{p=bg
goto a
}
b6= *_i32(a,uint32(l0)+8)
bh=1
*_i32(a,uint32(am))=(r-b6)>>(uint(bh)%32)-bh
*_i32(a,uint32(b)+8)=am+4
p=bg
goto a
u:bq=A+L<<10-56613888
goto v
w:br=2
goto x
y:bs=10
goto z
A:U= -1
goto f
B:cj=int32(*_u16(a,uint32(au+bt-4)))
if cj&64512!=55296{U=T
goto f
}
goto C
D:aE=V
aF=W
aG=u
aH=ax
af:cl=int32(*_u8(a,uint32(aE)))
*_u8(a,uint32(aG))=uint8(cl)
*_i32(a,uint32(aH))=U
aI=1
aJ=aF-aI
aK=aH+4
Y=aG+aI
aL=aE+aI
if uint32(aF)<2{aM=aL
aN=Y
aO=aJ
aP=aK
goto j
}
if uint32(Y)<uint32(l){aE=aL
aF=aJ
aG=Y
aH=aK
goto af
}
aM=aL
aN=Y
aO=aJ
aP=aK
goto j
i:if uint32(l)<=uint32(u){goto ag
}
ay=V
az=W
aA=u
ah:ck=int32(*_u8(a,uint32(ay)))
*_u8(a,uint32(aA))=uint8(ck)
aB=1
aC=az-aB
X=aA+aB
aD=ay+aB
if uint32(az)<2{B=aD
Z=X
k=aC
goto g
}
if uint32(X)<uint32(l){ay=aD
az=aC
aA=X
goto ah
}
B=aD
Z=X
k=aC
goto g
ag:B=V
Z=u
k=W
goto g
E:if S==0{goto r
}
*_u8(a,uint32(S)+63)=uint8(k)
bw=S+76
bx=k&7
if bx==0{goto ai
}
aQ=B
by=bx
aR=bw
aj:cm=int32(*_u8(a,uint32(aQ)))
*_u8(a,uint32(aR))=uint8(cm)
aS=1
bz=aR+aS
bA=aQ+aS
bB=by-aS
if bB!=0{aQ=bA
by=bB
aR=bz
goto aj
}
bC=bA
bD=bz
bE=k& -8
ak:if uint32(k)<8{goto r
}
h=bC
bF=bE+8
i=bD
al:cn=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(i))=uint8(cn)
bG=1
co=int32(*_u8(a,uint32(h+bG)))
*_u8(a,uint32(i+bG))=uint8(co)
bH=2
cp=int32(*_u8(a,uint32(h+bH)))
*_u8(a,uint32(i+bH))=uint8(cp)
bI=3
cq=int32(*_u8(a,uint32(h+bI)))
*_u8(a,uint32(i+bI))=uint8(cq)
bJ=4
cr=int32(*_u8(a,uint32(h+bJ)))
*_u8(a,uint32(i+bJ))=uint8(cr)
bK=5
cs=int32(*_u8(a,uint32(h+bK)))
*_u8(a,uint32(i+bK))=uint8(cs)
bL=6
ct=int32(*_u8(a,uint32(h+bL)))
*_u8(a,uint32(i+bL))=uint8(ct)
bM=7
cu=int32(*_u8(a,uint32(h+bM)))
*_u8(a,uint32(i+bM))=uint8(cu)
aa=8
bN=bF-aa
if aa<bN{h=h+aa
bF=bN
i=i+aa
goto al
}
r: *_i32(a,uint32(l1))=15
goto F
ai:bC=B
bD=bw
bE=k
goto ak
}
func Fn35128(m*base.Module,l0 int32,l1 int32){a:=m.M
var aA,c,aB,aC,aD,O,aE,g,bI,aF,aG,aH,aI,ae,t,e int32
var j,af,ag,P,ah,aJ,aK,aL,ai,Q,A,u,B,C,D,aj int32
var aM,ak,al,aN,aO,R,S,T,U,k,am,V,an,W,bJ,X int32
var ao,Y,aP,aQ,ap,aR,aS,aT,aU,aV,aW,aX,l,n,aY,aZ int32
var aq,E,Z,aa,d,o,f,F,b,p,h,q,a0,v,i,r int32
var a1,ab,G,a2,a3,s,a4,H,w,a5,a6,ar,a7,a8,I,bK int32
var as,a9,at,au,ba,bb,bc,bd,ac,bL,be,bf,bM,bg,bh,bi int32
var bj,bk,ad,bl,bm,av,bn,aw,J,bN,bo,bp,bO,bq,br,bs int32
var bt,bu,ax,ay,az,x,y,K,L,z,N,bP,bv,bw,bx,by int32
var bz,bA,bB,bC,bD,bE,bF,bG,bH int32
aA=0
c= *_i32(a,uint32(l0)+4)
aB=c+37
aC= *_i32(a,uint32(c)+44)
if aC!=0{goto t
}
aD=64
u:O= *_i32(a,uint32(l0)+20)
aE= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(l0)+12)
bI= *_i32(a,uint32(l0)+8)
aF=int32(*_i8(a,uint32(c)+36))
aG= *_i32(a,uint32(c)+48)
aH=aG&3
if aH==0{goto f
}
if aF<=0{goto f
}
if uint32(aE)<uint32(O){goto v
}
f:aI=0
w:ae=aI
t=bI
e=aE
j=aD
af=aA
ag=aH
P=aF
ah=aA
aJ=O
aK=aG
g:if ae==0{goto x
}
k=t
am=ag
V=P
an=aK>>2
y:if uint32(g)<=uint32(k){x=k
y=e
K=j
L=am
z=V
N=an
goto a
}
W=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(aB+base.I32_extend8_s(V)))=uint8(W)
if uint32(W)<=32{goto z
}
X=W-13
A:ao=am-1
switch ao{case 0:Y=X
goto h
case 1:goto B
default:}
Y=X*59049
h:aP=V+1
if Y<0{goto C
}
aQ=k+1
ap=Y+an
if ao!=0{k=aQ
am=ao
V=aP
an=ap
goto y
}
aR=0
aS=j+ap
if 1114111<uint32(aS){goto D
}
aT=1
aU=aQ
aV=e
aW=j
aX=aS
l=0
n=aR
aY=ap
aZ=e
E:aq=aT
E=aU
Z=aV
aa=aW
d=aX
o=aY
f=aZ
i:if aq==0{goto F
}
if 4294924444<=uint32(d-55204){goto G
}
aw=d&2147483520|64
if 65535<uint32(d){goto H
}
J=aw
b: *_u16(a,uint32(f))=uint16(d)
bt=f+2
bu=J
I:aq=0
Z=bt
aa=bu
goto i
t:aD=aC
goto u
v:aI=1
goto w
j: *_u8(a,uint32(c)+36)=uint8(bG)
*_i32(a,uint32(c)+48)=bH
*_i32(a,uint32(l0)+16)=bF
*_i32(a,uint32(l0)+8)=bE
return
k: *_i32(a,uint32(c)+44)=bA
bE=by
bF=bz
bG=bC
bH=bD<<2|bB
goto j
l: *_i32(a,uint32(c)+44)=64
bE=bv
bF=bw
bG=bx
bH=0
goto j
a:bP= *_i32(a,uint32(l1))
if bP!=12{by=x
bz=y
bA=K
bB=L
bC=z
bD=N
goto k
}
bv=x
bw=y
bx=z
goto l
J: *_i32(a,uint32(l1))=12
bv=ax
bw=ay
bx=az
goto l
d:goto J
x:aL=(aJ-e)>>1
ai=g-t
if aL<ai{goto K
}
Q=ai
L:if Q<=0{R=t
S=e
T=j
U=Q
goto e
}
A=t
u=e
B=j
C=Q
M:D=int32(*_u8(a,uint32(A)))
if 0<=base.I32_extend8_s(D-80){goto N
}
if 32<uint32(D){R=A
S=u
T=B
U=C
goto e
}
*_u16(a,uint32(u))=uint16(D)
if D!=32{goto O
}
aM=B
P:ak=aM
Q:al=1
aN=A+al
aO=u+2
if al<C{A=aN
u=aO
B=ak
C=C-al
goto M
}
R=aN
S=aO
T=ak
U=0
e:aT=0
aU=R
aV=S
aW=T
aX=af
l=U
n=P
aY=ai
aZ=ah
goto E
K:Q=aL
goto L
N:aj=D+B-144
if 12287<aj{R=A
S=u
T=B
U=C
goto e
}
*_u16(a,uint32(u))=uint16(aj)
ak=aj&-128|64
goto Q
O:aM=64
goto P
D:ax=k+1
ay=e
az=aR
goto d
C:ax=k+1
ay=e
az=aP
goto d
z:bJ=int32(*_i8(a,uint32(W)+uint32(_consts[241])))
X=bJ
goto A
B:Y=X*243
goto h
m: *_i32(a,uint32(l1))=15
by=bq
bz=br
bA=bs
bB=l
bC=n
bD=o
goto k
F:if uint32(g)<=uint32(E){x=E
y=Z
K=aa
L=l
z=n
N=o
goto a
}
F=E
b=Z
p=aa
R:if uint32(O)<=uint32(b){bq=F
br=b
bs=p
goto m
}
h=F+1
q=int32(*_u8(a,uint32(F)))
if base.I32_extend8_s(q-80)<0{goto S
}
a6=q
ar=h
a7=p
a8=p-144
T:I=a8+a6&255
if 12287<I{goto U
}
*_u16(a,uint32(b))=uint16(I)
bK= *_i32(a,uint32(l0)+20)
ae=0
t=ar
e=b+2
j=I&-128|64
af=I
ag=l
P=n
ah=f
aJ=bK
goto g
V:x=ad
y=bn
K=av
L=l
z=n
N=o
goto a
n:bm=bk&255
*_u16(a,uint32(b))=uint16(bm)
if bm!=32{goto W
}
av=bl
X:bn=b+2
if uint32(ad)<uint32(g){F=ad
b=bn
p=av
goto R
}
goto V
o:aq=1
E=bg
Z=b
aa=bh
d=bi
o=bj
f=b
goto i
p:ba=as&255
if 143<uint32(ba){goto Y
}
bb= -19504
Z:bc=ba*243+bb
bd=a9+2
ac=int32(*_u8(a,uint32(au)))
if 33<=uint32(ac){goto aa
}
bL=int32(*_i8(a,uint32(ac)+uint32(_consts[241])))
if int64(1)<<(uint(base.I64_extend_i32_u(ac))%64)&4496359297!=0{goto q
}
be=bL
ab:bf=at+bc+be
if 1114112<=uint32(bf){goto q
}
bg=bd
bh=at
bi=bf
bj=bc
goto o
S:a0=q&255
if uint32(a0)<33{goto ac
}
if 213<uint32((q-37)&255){goto r
}
if uint32(g)<=uint32(h){goto r
}
as=q
a9=F
at=p
au=h
goto p
ac:bk=q
ad=h
bl=p
goto n
r:if a0!=255{goto ad
}
v=64
if uint32(g)<=uint32(h){goto ae
}
i=h
af:r=int32(*_u8(a,uint32(i)))
if 0<=base.I32_extend8_s(r-80){goto ag
}
a1=r&255
if uint32(a1)<=32{goto ah
}
ab=i+1
if 213<uint32((r-37)&255){goto s
}
if uint32(g)<=uint32(ab){goto s
}
as=r
a9=i
at=v
au=i+1
goto p
ad:G=q
a2=p
a3=h
ai: *_u8(a,uint32(aB))=uint8(G)
s=G&255
if 80<=uint32(s){goto aj
}
if 37<=uint32(s){goto ak
}
if G&255==33{H= -14536567
w=3
goto c
}
a4=s*59049-2195326
al:H=a4
w=2
c:a5=1
ae=a5
t=a3
e=b
j=a2
af=d
ag=w
P=a5
ah=f
aK=w|H<<2
goto g
ae:x=h
y=b
K=v
L=l
z=n
N=o
goto a
am:G=r
a2=v
a3=i+1
goto ai
ag:a6=r
ar=i+1
a7=v
a8= -80
goto T
ah:bk=r
ad=i+1
bl=v
goto n
s:if a1!=255{goto am
}
if uint32(g)<=uint32(ab){x=ab
y=b
K=v
L=l
z=n
N=o
goto a
}
i=ab
goto af
aj:if uint32(s)<=250{goto an
}
if G&255==254{H=187660
w=3
goto c
}
a4=s*59049-14810786
goto al
an:H=s*243-50480
w=1
goto c
ak:H=s*243-19504
w=1
goto c
U:bg=ar
bh=a7
bi=I
bj=o
goto o
Y:bb= -50480
goto Z
q: *_u8(a,uint32(c)+37)=uint8(as)
bM=int32(*_u8(a,uint32(au)))
*_u8(a,uint32(c)+38)=uint8(bM)
ax=bd
ay=b
az=2
goto d
aa:be=ac-13
goto ab
W:av=64
goto X
H:bN=int32(uint32(d)>>10)-10304
*_u16(a,uint32(f))=uint16(bN)
bo=d&1023| -9216
bp=f+2
if uint32(bp)<uint32(O){goto ao
}
bO=1
*_u8(a,uint32(c)+65)=uint8(bO)
*_u16(a,uint32(c)+116)=uint16(bo)
bq=E
br=bp
bs=aw
goto m
G:if uint32(d)<12448{J=12400
goto b
}
if uint32(d-19968)<20902{J=30481
goto b
}
if 44031<uint32(d){J=49617
goto b
}
J=d&65408|64
goto b
ao: *_u16(a,uint32(f)+2)=uint16(bo)
bt=f+4
bu=aw
goto I
}
func Fn35915(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var k,af,d,ag,ah,ai,aj,l,ak,al,i,u,C,D,am,an int32
var ao,ap,n,v,E,F,o,G,aq,w,H,ar,x,I,as,at int32
var b,au,av,aw,ax,ay,j,az,aA,aB,aC,aD,aE,J,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,aP,c,K,L,N,aQ,y,aR int32
var aS,aT,p,g,aU,aV,h,aW,aX,q,O,r,z,P,aY,Q int32
var aZ,a0,R,a1,S,a2,a3,T,A,s,U,a4,V,a5,a6,W int32
var a7,X,a8,a9,ba,bb,Y,bc,bd,Z,be,bf,bg,bh,bi,e int32
var bj,bk,bl,f,aa,ab,bm,bn,ac,bo,bp,ad,bq,br,B,bs int32
var bt,bu,ae,t,bv int32
_,_=a9,be
k=0
af=m.G0
d=af-48
m.G0=d
ag=int32(*(*uint8)(unsafe.Add(a,_consts[242])))
if ag&1!=0{goto k
}
l:if l0!=0{goto m
}
Fn37790(m,9260851,9124066,252,8496086)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
k:Fn36001(m,1,9727255,0)
a=m.M
ah=m.ExcPending
if ah==0{goto l
}
a:return 0
d:if l7!=0{goto n
}
h:m.G0=d+48
return t
e:ae= -14
*_i32(a,uint32(l0)+4)=ae
t=ae
goto d
f:E=v-100
if int32(1)<<(uint(E)%32)&2129921!=0{goto o
}
F=0
p:if F!=0{goto e
}
o=l0+8
G= *_i32(a,uint32(l0)+8)
if G!=0{goto q
}
r:w=l0+12
H= *_i32(a,uint32(l0)+12)
if H!=0{goto s
}
t:x=l0+16
I= *_i32(a,uint32(l0)+16)
if I!=0{goto u
}
v:at= *_i32(a,uint32(n)+8)
b=Fn36073(m,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(l0))
aw= *_i32(a,uint32(av)+56)
if aw<=1{goto w
}
*_i32(a,uint32(d)+36)=w
*_i32(a,uint32(d)+40)=o
*_i32(a,uint32(d)+32)=l0+4
j= -1
az=Fn36063(m,b,9332329,d+32)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az== -1{f=j
goto c
}
aB=Fn36057(m,b,d+44)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==163{goto x
}
y:J= *_i32(a,uint32(n)+4)
if J!=120{goto z
}
aH=Fn36057(m,b,d+44)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==138{goto A
}
B:aL=Fn36057(m,b,d+44)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!=139{goto g
}
C:aN=Fn36063(m,b,8433110,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN== -1{f=j
goto c
}
g:aP=m.G0
c=aP-48
m.G0=c
if b!=0{goto D
}
Fn37790(m,9260470,9123318,154,8570629)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
E:ap= *_i32(a,uint32(l)+4)
n=l
v=ap
goto f
F:Fn37790(m,9260472,9124066,254,8496086)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
G:Fn37790(m,9560263,9124066,253,8496086)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
m:ai= *_i32(a,uint32(l0))
aj=int32(*_u16(a,uint32(ai)+48))
if aj!=2{goto G
}
if l1==0{goto F
}
if l2!=0{goto H
}
I:if l3!=0{goto J
}
K:if l4!=0{goto L
}
M:if l5!=0{goto N
}
O:if l6!=0{goto P
}
Q:l= *_i32(a,uint32(l1)+16)
if l==0{goto e
}
ak= *_i32(a,uint32(l1))
al= *_i32(a,uint32(l))
if ak==al{goto E
}
i=l1
R:u= *_i32(a,uint32(i)+4)
C=u-100
if 21<uint32(C){n=i
v=u
goto f
}
if int32(1)<<(uint(C)%32)&2129921==0{n=i
v=u
goto f
}
D= *_i32(a,uint32(i)+12)
if D!=0{i=D
goto R
}
goto e
H: *_i32(a,uint32(l2))=0
goto I
J: *_i32(a,uint32(l3))=0
goto K
L: *_i32(a,uint32(l4))=0
goto M
N: *_i32(a,uint32(l5))=0
goto O
P: *_i32(a,uint32(l6))=0
goto Q
o:F=base.B2i32(uint32(E)<=21)
goto p
q:Fn36083(m,G,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(o))=0
goto r
s:Fn36083(m,H,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(w))=0
goto t
u:Fn36084(m,I,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(x))=0
goto v
c:if f== -1{goto S
}
ab=0
T:if b!=0{goto U
}
V:if l2!=0{goto W
}
X:if f== -1{t=ab
goto d
}
if l3==0{goto i
}
ac= *_i32(a,uint32(w))
if ac==0{goto i
}
bo=Fn36095(m,ac)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(l3))=bo
i:if l4==0{goto j
}
ad= *_i32(a,uint32(o))
if ad==0{goto j
}
bq=Fn36095(m,ad)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(l4))=bq
j:B=0
if l5==B{t=B
goto d
}
bs= *_i32(a,uint32(x))
bt=Fn35963(m,bs)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(l5))=bt
t=B
goto d
w: *_i32(a,uint32(d)+4)=o
*_i32(a,uint32(d))=l0+4
ax=Fn36063(m,b,8390574,d)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
f=ax
goto c
x: *_i32(a,uint32(d)+16)=x
aD=Fn36063(m,b,8438777,d+16)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD== -1{f=j
goto c
}
goto y
z:if J!=97{goto g
}
aF=Fn36057(m,b,d+44)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==135{goto C
}
goto g
A:aJ=Fn36063(m,b,8433110,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ== -1{f=j
goto c
}
goto B
Y:if e!=0{f=j
goto c
}
bk=Fn36063(m,b,8390771,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
f=bk
goto c
D:if l6==0{e=k
goto b
}
*_i32(a,uint32(l6))=0
K= *_i32(a,uint32(b)+28)
L= *_i32(a,uint32(b)+24)
*_i32(a,uint32(c)+44)=K-L
if K==L{e=k
goto b
}
N=Fn36057(m,b,c+44)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if N== -1{goto Z
}
if N!=160{e=k
goto b
}
y=Fn36085(m,4,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(l6))=y
if y==0{goto aa
}
*_i32(a,uint32(y))=0
aS=Fn36061(m,b,c+44,c+40)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS== -1{e=k
goto b
}
p=8
ab:g=Fn36087(m,1,16)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if g!=0{goto ac
}
ad:q= *_i32(a,uint32(l6))
if q!=0{goto ae
}
af: *_i32(a,uint32(l6))=0
e= -10
b:m.G0=c+48
goto Y
Z:e= -4
goto b
aa:e= -10
goto b
ag:e=0
goto b
ah:S=p+h
*_i32(a,uint32(S-4))=0
*_i32(a,uint32(S-8))=g
*_i32(a,uint32(c)+32)=g
a2=Fn36063(m,b,9140621,c+32)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2== -1{goto ai
}
X=Fn36057(m,b,c+44)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if X==1{goto aj
}
Z=X
ak:if Z==4{goto al
}
*_i64(a,uint32(g)+4)=0
am: *_i32(a,uint32(l6))=h
bg= *_i32(a,uint32(c)+40)
bh=Fn36062(m,b,c+44,bg)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh!= -1{p=p+4
goto ab
}
goto ag
ac:aV= *_i32(a,uint32(l6))
h=Fn36089(m,aV,p,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if h!=0{goto ah
}
Fn36083(m,g,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto ad
ae:O= *_i32(a,uint32(q))
if O!=0{goto an
}
ao:Fn36083(m,q,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto af
an:r=O
z=q+4
ap:P= *_i32(a,uint32(r))
if P!=0{goto aq
}
ar:Q= *_i32(a,uint32(r)+8)
if Q!=0{goto as
}
at:Fn36083(m,r,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
R= *_i32(a,uint32(z))
if R!=0{r=R
z=z+4
goto ap
}
goto ao
aq:Fn36083(m,P,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto ar
as:Fn36083(m,Q,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto at
ai: *_i32(a,uint32(l6))=0
T= *_i32(a,uint32(h))
if T!=0{goto au
}
av:Fn36083(m,h,0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
e= -4
goto b
au:A=h+4
s=T
aw:U= *_i32(a,uint32(s))
if U!=0{goto ax
}
ay:V= *_i32(a,uint32(s)+8)
if V!=0{goto az
}
aA:Fn36083(m,s,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
W= *_i32(a,uint32(A))
if W!=0{A=A+4
s=W
goto aw
}
goto av
ax:Fn36083(m,U,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto ay
az:Fn36083(m,V,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto aA
aj: *_i32(a,uint32(c)+16)=c+36
a9=Fn36063(m,b,9140555,c+16)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(c)+36)
if bb!=0{goto aB
}
Y= -1
aC: *_u8(a,uint32(g)+12)=uint8(Y)
bc=Fn36057(m,b,c+44)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Z=bc
goto ak
aB:Y=0
goto aC
al: *_i32(a,uint32(c))=g+4
be=Fn36063(m,b,8707474,c)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto am
S:aa= -4
*_i32(a,uint32(l0)+4)=aa
ab=aa
goto T
U:Fn36070(m,b,0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto V
W:bn= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l2))=bn
goto X
n:Fn35911(m,l1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto h
goto h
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
