//go:build !arm64 && !amd64

package p151
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p150"
"unsafe"
)
func Fn658(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var L,bO,bP,bQ,aA,c,bR,aB,aC,bS,aD,bT,aE,A,bU,aF int32
var aG,aH,bV,N,aI,bW,bX,aJ,aK,bY,bZ,aL,B,aM,aN,aO int32
var aP,x,aQ,g,l,aR,n,o,O,h,aS,b0,aT,b1,aU,aV int32
var aW,P,Q,aX,aY,p,R,d,C,aZ,b2,a0,b3,a1,b4,a2 int32
var b5,b6,b7,D,a3,a4,a5,a6,E,S,F,b8,T,a7,a8,a9 int32
var U,b9,ca,ba,V,W,cb,bb,bc,y,i,b,q,k,bd,be int32
var bf,X,cc,cd,G,bg,bh,ce,Y,cf,bi,bj,Z,bk,j,r int32
var cg,z,aa,ab,ac,ad,ch,bl,e,bm,bn,ae,af,bo,ci,bp int32
var ag,bq,br,ah,bs,bt,s,bu,t,H,I,cj,ck,cl,cm,ai int32
var bv,bw,aj,ak,bx,al,by,cn,co,bz,u,am,an,ao,ap,cp int32
var bA,f,bB,bC,aq,ar,bD,cq,bE,as,bF,bG,at,bH,bI,v int32
var bJ,w,J,K,cr,cs,ct,cu,au,bK,bL,av,aw,bM,ax,bN int32
var cv,cw,ay,az,cx int32
L=0
bO=m.G0
bP=m.G4
if bO-bP<65536{goto k
}
bQ=m.G0
m.G0=bQ-32
aA=255
if uint32(aA)<=uint32(l6){goto l
}
c=l6
m:if l2&8==0{y=l2
i=l5
b=l6
q=c
k=L
goto a
}
if l2&655360==0{goto n
}
B=l2& -9
aM=l5
aN=l6
aO=c
aP=L
x=l5
o:aQ=aM
g=aN
l=aO
aR=aP
p:n=aQ
o=aR
b:if uint32(g)<uint32(n){goto q
}
O=n<<1+10300960
h=n
r:aS=base.I32_div_s(h,int32(128))
b0=int32(*_u16(a,uint32(aS<<1)+uint32(_consts[0])))
aT=8
b1=int32(*_u16(a,uint32(O+(b0<<(uint(aT)%32)-aS<<(uint(aT)%32)))))
aU=b1*12
aV=int32(*_u8(a,uint32(aU)+uint32(_consts[1])))
if aV!=0{goto s
}
t:Q= *_i32(a,uint32(aU)+uint32(_consts[2]))
if Q!=0{goto u
}
aX=h+1
if uint32(aX)<=uint32(g){O=O+2
h=aX
goto r
}
y=B
i=x
b=g
q=l
k=o
a:bd=255
if uint32(bd)<=uint32(b){goto v
}
be=b
w:bf=y&524288
if bf!=0{goto x
}
X=be
y:cc= *_i32(a,uint32(l4)+148)
if uint32(cc)<uint32(i){goto z
}
A:if uint32(i)<=uint32(q){goto B
}
Z=k
C:bk=256
if uint32(i)<=uint32(bk){goto D
}
j=i
E:if uint32(X)<uint32(j){az=Z
goto c
}
r= *_i32(a,uint32(l1))
if bf==0{ay=r
goto d
}
if uint32(j)<uint32(b){goto F
}
if b!=j{ay=r
goto d
}
bz=1
*_u8(a,uint32(r))=uint8(bz)
u=r+bz
G:am=0
an= *(*int32)(unsafe.Add(a,_consts[3]))
if an<=am{av=b
aw=am
goto e
}
ao=am
ap=10256672
H:cp= *_i32(a,uint32(ap))
if b<=cp{f=ao
goto I
}
bA=ao+1
if an!=bA{ao=bA
ap=ap+4
goto H
}
f=an
I:bB=u+f
if f<=0{bM=b
ax=f
bN=bB
goto J
}
bC=f&3
if bC==0{goto K
}
aq=b
ar=f
bD=bC
L:cq=aq&63|128
*_u8(a,uint32(u+ar))=uint8(cq)
bE=1
as=ar-bE
bF=int32(uint32(aq)>>6)
bG=bD-bE
if bG!=0{aq=bF
ar=as
bD=bG
goto L
}
at=bF
bH=as
bI=u+as
M:if uint32(f)<4{av=at
aw=f
goto e
}
v=at
bJ=bH+4
w=bI
N:J=63
K=128
cr=v&J|K
*_u8(a,uint32(w))=uint8(cr)
cs=int32(uint32(v)>>6)&J|K
*_u8(a,uint32(w-1))=uint8(cs)
ct=int32(uint32(v)>>12)&J|K
*_u8(a,uint32(w-2))=uint8(ct)
cu=int32(uint32(v)>>18)&J|K
*_u8(a,uint32(w-3))=uint8(cu)
au=4
bK=int32(uint32(v)>>24)
bL=bJ-au
if au<bL{v=bK
bJ=bL
w=w-au
goto N
}
av=bK
aw=f
e:bM=av
ax=aw
bN=u
J:cv= *_i32(a,uint32(ax<<2)+uint32(_consts[4]))
cw=cv|bM
*_u8(a,uint32(bN))=uint8(cw)
ay=ax+1+u
d: *_i32(a,uint32(l1))=ay
az=Z
c:cx=m.G0
m.G0=cx+32
return az
k:base.Wasm_trap_unreachable()
for{}
l:c=aA
goto m
n:if uint32(c)<uint32(l5){y=l2
i=l5
b=l6
q=c
k=L
goto a
}
if(c+l5)&1==0{goto O
}
aE=l5
P:if l5!=c{goto Q
}
R:y=l2
i=l5
b=l6
q=c
k=c+1-l5
goto a
O:bR= *_i32(a,uint32(l4)+8)
aB=int32(*_u8(a,uint32(bR+l5)))
aC=l0+int32(uint32(aB)>>3)
bS=int32(*_u8(a,uint32(aC)))
aD=1
bT=int32(int64(bS)|int64(aD<<(uint(aB&7)%32)))
*_u8(a,uint32(aC))=uint8(bT)
aE=l5+aD
goto P
Q:A=aE
S:bU= *_i32(a,uint32(l4)+8)
aF=int32(*_u8(a,uint32(bU+A)))
aG=3
aH=l0+int32(uint32(aF)>>(uint(aG)%32))
bV=int32(*_u8(a,uint32(aH)))
N=1
aI=7
bW=int32(int64(bV)|int64(N<<(uint(aF&aI)%32)))
*_u8(a,uint32(aH))=uint8(bW)
bX= *_i32(a,uint32(l4)+8)
aJ=int32(*_u8(a,uint32(bX+A+N)))
aK=l0+int32(uint32(aJ)>>(uint(aG)%32))
bY=int32(*_u8(a,uint32(aK)))
bZ=int32(int64(bY)|int64(N<<(uint(aJ&aI)%32)))
*_u8(a,uint32(aK))=uint8(bZ)
aL=A+2
if c+1!=aL{A=aL
goto S
}
goto R
T:aM=p+1
aN=g
aO=l
aP=o
x=D
goto o
q:y=B
i=x
b=g
q=l
k=o
goto a
f:n=bb
o=bc+o
goto b
g:cb=Fn658(m,l0,l1,B,l3,l4,D,d)
a=m.M
bb=p+1
bc=cb
goto f
h:a6=h+1
if P== -1{n=a6
goto b
}
E=P
S=0
F=aW+10263536
U:if E==h{goto V
}
T=F+4
a7=0
W:a8= *_i32(a,uint32(T))
a9=T+4
U=a7+1
if a8==E+U{T=a9
a7=U
goto W
}
b9= *_i32(a,uint32(a9-8))
ca=Fn658(m,l0,l1,B,l3,l4,E,b9)
a=m.M
ba=U
V=ca+S
W=a8
X:if W!= -1{E=W
S=V
F=F+ba<<2
goto U
}
bb=a6
bc=V
goto f
u:aY=h+Q
p=h
R=h<<1+10300962
d=aY
Y:C=p+1
if uint32(g)<uint32(C){goto i
}
aZ=base.I32_div_s(C,int32(128))
b2=int32(*_u16(a,uint32(aZ<<1)+uint32(_consts[0])))
a0=8
b3=int32(*_u16(a,uint32(R+(b2<<(uint(a0)%32)-aZ<<(uint(a0)%32)))))
a1=b3*12
b4=int32(*_u8(a,uint32(a1)+uint32(_consts[1])))
if b4!=0{goto i
}
a2=d+1
b5= *_i32(a,uint32(a1)+uint32(_consts[2]))
if a2==b5+C{p=C
R=R+2
d=a2
goto Y
}
i:b6= *_i32(a,uint32(l4)+148)
if uint32(b6)<=uint32(aY){goto Z
}
aa:D=Q+h
if base.B2i32(uint32(D)<uint32(x))&base.B2i32(uint32(x-1)<=uint32(d))!=0{goto T
}
if uint32(d)<=uint32(g){goto g
}
if uint32(g+1)<uint32(D){goto g
}
a3=255
if uint32(a3)<=uint32(d){goto ab
}
a4=d
ac:if uint32(l)<uint32(d){goto ad
}
a5=l
ae:aQ=p+1
g=d
l=a5
aR=o
goto p
s:aW=aV<<2
P= *_i32(a,uint32(aW)+uint32(_consts[5]))
if l3&128==0{goto h
}
if 127<uint32(P){goto h
}
goto t
Z:b7= *_i32(a,uint32(l4)+152)
if uint32(d)<=uint32(b7){n=p+1
goto b
}
goto aa
ab:a4=a3
goto ac
ad:a5=a4
goto ae
V:b8= *_i32(a,uint32(F)+4)
ba=1
V=S
W=b8
goto X
v:be=bd
goto w
x:X=b
goto y
z:cd= *_i32(a,uint32(l4)+152)
if uint32(X)<uint32(cd){az=k
goto c
}
goto A
B:G=i
bg=k
af:bh=l0+int32(uint32(G)>>3)
ce=int32(*_u8(a,uint32(bh)))
Y=1
cf=int32(int64(ce)|int64(Y<<(uint(G&7)%32)))
*_u8(a,uint32(bh))=uint8(cf)
bi=bg+Y
bj=G+Y
if uint32(bj)<=uint32(q){G=bj
bg=bi
goto af
}
Z=bi
goto C
D:j=bk
goto E
F:cg=2
*_u8(a,uint32(r))=uint8(cg)
z=r+1
aa=0
ab= *(*int32)(unsafe.Add(a,_consts[3]))
if ab<=aa{aj=j
ak=aa
goto j
}
ac=aa
ad=10256672
ag:ch= *_i32(a,uint32(ad))
if j<=ch{e=ac
goto ah
}
bl=ac+1
if ab!=bl{ac=bl
ad=ad+4
goto ag
}
e=ab
ah:bm=z+e
if e<=0{bx=j
al=e
by=bm
goto ai
}
bn=e&3
if bn==0{goto aj
}
ae=j
af=e
bo=bn
ak:ci=ae&63|128
*_u8(a,uint32(z+af))=uint8(ci)
bp=1
ag=af-bp
bq=int32(uint32(ae)>>6)
br=bo-bp
if br!=0{ae=bq
af=ag
bo=br
goto ak
}
ah=bq
bs=ag
bt=z+ag
al:if uint32(e)<4{aj=ah
ak=e
goto j
}
s=ah
bu=bs+4
t=bt
am:H=63
I=128
cj=s&H|I
*_u8(a,uint32(t))=uint8(cj)
ck=int32(uint32(s)>>6)&H|I
*_u8(a,uint32(t-1))=uint8(ck)
cl=int32(uint32(s)>>12)&H|I
*_u8(a,uint32(t-2))=uint8(cl)
cm=int32(uint32(s)>>18)&H|I
*_u8(a,uint32(t-3))=uint8(cm)
ai=4
bv=int32(uint32(s)>>24)
bw=bu-ai
if ai<bw{s=bv
bu=bw
t=t-ai
goto am
}
aj=bv
ak=e
j:bx=aj
al=ak
by=z
ai:cn= *_i32(a,uint32(al<<2)+uint32(_consts[4]))
co=cn|bx
*_u8(a,uint32(by))=uint8(co)
u=al+1+z
goto G
aj:ah=j
bs=e
bt=bm
goto al
K:at=b
bH=f
bI=bB
goto M
}
func Fn896(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,s,ac,t,ad,c,u,ae,v,af,d,w,ag,x,ah,e int32
var y,ai,z,aj,f,A,ak,B,al,g,C,am,D,an,h,E int32
var ao,F,ap,i,G,aq,H,ar,j,I,as,J,at,k,K,au int32
var L,av,l,N,aw,O,ax,n,P,ay,Q,az,o,R,aA,S int32
var aB,p,T,aC,U,aD,q,V,aE,W,aF,aG,aH,aI,aJ,X int32
var aK,aL,Y,Z,r,aa,aM,ab,aN int32
b= *(*int32)(unsafe.Add(a,_consts[6]))
s= *_i32(a,uint32(b)+4)
if s&64!=0{goto b
}
ac= *_i32(a,uint32(b))
t=ac-1
*_i32(a,uint32(b))=t
if t!=0{goto b
}
if s&128!=0{goto q
}
Fn11415(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b:c= *(*int32)(unsafe.Add(a,_consts[7]))
u= *_i32(a,uint32(c)+4)
if u&64!=0{goto c
}
ae= *_i32(a,uint32(c))
v=ae-1
*_i32(a,uint32(c))=v
if v!=0{goto c
}
if u&128!=0{goto r
}
Fn11415(m,c)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c:d= *(*int32)(unsafe.Add(a,_consts[8]))
w= *_i32(a,uint32(d)+4)
if w&64!=0{goto d
}
ag= *_i32(a,uint32(d))
x=ag-1
*_i32(a,uint32(d))=x
if x!=0{goto d
}
if w&128!=0{goto s
}
Fn11415(m,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d:e= *(*int32)(unsafe.Add(a,_consts[9]))
y= *_i32(a,uint32(e)+4)
if y&64!=0{goto e
}
ai= *_i32(a,uint32(e))
z=ai-1
*_i32(a,uint32(e))=z
if z!=0{goto e
}
if y&128!=0{goto t
}
Fn11415(m,e)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
e:f= *(*int32)(unsafe.Add(a,_consts[10]))
A= *_i32(a,uint32(f)+4)
if A&64!=0{goto f
}
ak= *_i32(a,uint32(f))
B=ak-1
*_i32(a,uint32(f))=B
if B!=0{goto f
}
if A&128!=0{goto u
}
Fn11415(m,f)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
f:g= *(*int32)(unsafe.Add(a,_consts[11]))
C= *_i32(a,uint32(g)+4)
if C&64!=0{goto g
}
am= *_i32(a,uint32(g))
D=am-1
*_i32(a,uint32(g))=D
if D!=0{goto g
}
if C&128!=0{goto v
}
Fn11415(m,g)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
g:h= *(*int32)(unsafe.Add(a,_consts[12]))
E= *_i32(a,uint32(h)+4)
if E&64!=0{goto h
}
ao= *_i32(a,uint32(h))
F=ao-1
*_i32(a,uint32(h))=F
if F!=0{goto h
}
if E&128!=0{goto w
}
Fn11415(m,h)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
h:i= *(*int32)(unsafe.Add(a,_consts[13]))
G= *_i32(a,uint32(i)+4)
if G&64!=0{goto i
}
aq= *_i32(a,uint32(i))
H=aq-1
*_i32(a,uint32(i))=H
if H!=0{goto i
}
if G&128!=0{goto x
}
Fn11415(m,i)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
i:j= *(*int32)(unsafe.Add(a,_consts[14]))
I= *_i32(a,uint32(j)+4)
if I&64!=0{goto j
}
as= *_i32(a,uint32(j))
J=as-1
*_i32(a,uint32(j))=J
if J!=0{goto j
}
if I&128!=0{goto y
}
Fn11415(m,j)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
j:k= *(*int32)(unsafe.Add(a,_consts[15]))
K= *_i32(a,uint32(k)+4)
if K&64!=0{goto k
}
au= *_i32(a,uint32(k))
L=au-1
*_i32(a,uint32(k))=L
if L!=0{goto k
}
if K&128!=0{goto z
}
Fn11415(m,k)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
k:l= *(*int32)(unsafe.Add(a,_consts[16]))
N= *_i32(a,uint32(l)+4)
if N&64!=0{goto l
}
aw= *_i32(a,uint32(l))
O=aw-1
*_i32(a,uint32(l))=O
if O!=0{goto l
}
if N&128!=0{goto A
}
Fn11415(m,l)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
l:n= *(*int32)(unsafe.Add(a,_consts[17]))
P= *_i32(a,uint32(n)+4)
if P&64!=0{goto m
}
ay= *_i32(a,uint32(n))
Q=ay-1
*_i32(a,uint32(n))=Q
if Q!=0{goto m
}
if P&128!=0{goto B
}
Fn11415(m,n)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
m:o= *(*int32)(unsafe.Add(a,_consts[18]))
R= *_i32(a,uint32(o)+4)
if R&64!=0{goto n
}
aA= *_i32(a,uint32(o))
S=aA-1
*_i32(a,uint32(o))=S
if S!=0{goto n
}
if R&128!=0{goto C
}
Fn11415(m,o)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
n:p= *(*int32)(unsafe.Add(a,_consts[19]))
T= *_i32(a,uint32(p)+4)
if T&64!=0{goto o
}
aC= *_i32(a,uint32(p))
U=aC-1
*_i32(a,uint32(p))=U
if U!=0{goto o
}
if T&128!=0{goto D
}
Fn11415(m,p)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
o:q= *(*int32)(unsafe.Add(a,_consts[20]))
V= *_i32(a,uint32(q)+4)
if V&64!=0{goto p
}
aE= *_i32(a,uint32(q))
W=aE-1
*_i32(a,uint32(q))=W
if W!=0{goto p
}
if V&128!=0{goto E
}
Fn11415(m,q)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
p:aG=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if aG!=0{goto F
}
G:aI=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
if aI==1{goto H
}
I:Fn13408(m,l1,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
return 0
q:Fn38023(m,b)
a=m.M
goto b
a:return 0
r:Fn38023(m,c)
a=m.M
goto c
s:Fn38023(m,d)
a=m.M
goto d
t:Fn38023(m,e)
a=m.M
goto e
u:Fn38023(m,f)
a=m.M
goto f
v:Fn38023(m,g)
a=m.M
goto g
w:Fn38023(m,h)
a=m.M
goto h
x:Fn38023(m,i)
a=m.M
goto i
y:Fn38023(m,j)
a=m.M
goto j
z:Fn38023(m,k)
a=m.M
goto k
A:Fn38023(m,l)
a=m.M
goto l
B:Fn38023(m,n)
a=m.M
goto m
C:Fn38023(m,o)
a=m.M
goto n
D:Fn38023(m,p)
a=m.M
goto o
E:Fn38023(m,q)
a=m.M
goto p
F:aH=0
*(*uint8)(unsafe.Add(a,_consts[21]))=uint8(aH)
goto G
H:aJ=int32(*(*uint8)(unsafe.Add(a,_consts[23])))
if aJ==1{goto J
}
K:Y= *(*int32)(unsafe.Add(a,_consts[25]))
if 0<Y{goto L
}
M:goto I
J:X= *(*int32)(unsafe.Add(a,_consts[24]))
if X!=0{goto N
}
O:Fn922(m,27970096)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=0
*(*uint8)(unsafe.Add(a,_consts[23]))=uint8(aL)
goto K
N:Fn38023(m,X)
a=m.M
goto O
L:Z= *(*int32)(unsafe.Add(a,_consts[26]))
r=Z
aa=Y
P:aM= *_i32(a,uint32(r))
Fn38023(m,aM)
a=m.M
ab=aa-1
if ab!=0{r=r+4
aa=ab
goto P
}
Fn38023(m,Z)
a=m.M
*(*int32)(unsafe.Add(a,_consts[25]))=0
goto M
}
func Fn904(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32)int32{a:=m.M
var p,ao,b,q,i,d,n,P,Q,z,j,ap,r,aq,f,R int32
var ar,as,at,au,av,aw,ax,ay,c,az,aA,aB,aC,aD,aE,aF int32
var aG,aH,S,T,e,k,o,C,aI,U,aJ,A,D,aK,aL,g int32
var E,B,V,W,aM,aN,aO,X,Y,Z,aa,F,ab,G,H,ac int32
var s,ad,aP,aQ,aR,aS,aT,aU,ae,af,I,ag,ah,aV,J,aW int32
var aX,aY,aZ,a0,t int32
var ai,h,l,u,a1,aj,K,L,ak,a2,al,N,am,an,v,w int64
var O,x,y,a3,a4,a5,a6 int64
_=aG
p=0
ai=0
ao=m.G0
b=ao-224
m.G0=b
q=l0+8
i=p
d=p
h=ai
l=ai
n=p
P=p
Q= -1
z=p
j:if Q!=1{goto k
}
e=i
k=d
x=h
y=l
o=n
C=P
l:if C==0{goto m
}
*(*int32)(unsafe.Add(a,_consts[27]))=k
A=z
D=0
n:aK= *(*int32)(unsafe.Add(a,_consts[28]))
if aK==0{goto o
}
p:if D!=0{goto q
}
aP=A&1
*_u8(a,uint32(b)+195)=uint8(aP)
aQ= *_i32(a,uint32(o))
*_i32(a,uint32(b)+196)=k
*_i32(a,uint32(b)+200)=e
*_i32(a,uint32(b)+204)=o
*_i64(a,uint32(b)+208)=x
*_i64(a,uint32(b)+216)=y
Fn924(m,aQ,e)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
r: *(*int32)(unsafe.Add(a,_consts[27]))=k
if C==0{t=D
goto b
}
*_i32(a,uint32(b)+196)=k
*_i32(a,uint32(b)+200)=e
*_i32(a,uint32(b)+204)=o
*_i64(a,uint32(b)+208)=x
*_i64(a,uint32(b)+216)=y
aS=A&1
*_u8(a,uint32(b)+195)=uint8(aS)
Fn13860(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+224
return t
a:aU=int32(m.ExcTag)
a4=int64(m.ExcVals[0])
m.ExcPending=0
if aU==0{goto s
}
m.ExcPending=1
t:return 0
k: *_i32(a,uint32(b)+196)=d
*_i32(a,uint32(b)+200)=i
*_i32(a,uint32(b)+204)=n
*_i64(a,uint32(b)+208)=h
*_i64(a,uint32(b)+216)=l
j=z&1
*_u8(a,uint32(b)+195)=uint8(j)
u=Fn934(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
r=0
if l0==r{t=r
goto b
}
aq=int32(*_u8(a,uint32(l0)+48))
if aq==1{goto u
}
v=h
w=l
v: *_i32(a,uint32(b)+196)=d
*_i32(a,uint32(b)+200)=i
*_i64(a,uint32(b)+208)=v
*_i64(a,uint32(b)+216)=w
*_u8(a,uint32(b)+195)=uint8(j)
*_i32(a,uint32(b)+204)=q
ax= *_i32(a,uint32(l0)+8)
ay= *_i32(a,uint32(l0)+12)
c=Fn950(m,ax,ay,l1,l2)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if c==0{t=r
goto b
}
*_i64(a,uint32(c)+56)=u
*_i64(a,uint32(c)+40)=u
*_i64(a,uint32(c)+32)=u
O=0
*_i64(a,uint32(c)+24)=O
*_i64(a,uint32(c))=O
*_i64(a,uint32(c)+8)=l3
*_i64(a,uint32(c)+48)=O
aA= *(*int32)(unsafe.Add(a,_consts[28]))
if aA!=0{goto e
}
*_i32(a,uint32(b)+196)=d
*_i32(a,uint32(b)+200)=c
*_i32(a,uint32(b)+204)=q
*_i64(a,uint32(b)+208)=v
*_i64(a,uint32(b)+216)=w
*_u8(a,uint32(b)+195)=uint8(j)
aB= *_i32(a,uint32(l0))
aC=Fn876(m,aB)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!=0{goto e
}
*_i32(a,uint32(b)+196)=d
*_i32(a,uint32(b)+200)=c
*_i64(a,uint32(b)+208)=v
*_i64(a,uint32(b)+216)=w
*_u8(a,uint32(b)+195)=uint8(j)
*_i32(a,uint32(b)+204)=q
aE= *_i32(a,uint32(q))
Fn924(m,aE,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
t=r
goto b
u: *_i32(a,uint32(b)+196)=d
*_i32(a,uint32(b)+200)=i
*_i32(a,uint32(b)+204)=n
*_i64(a,uint32(b)+208)=h
*_i64(a,uint32(b)+216)=l
*_u8(a,uint32(b)+195)=uint8(j)
f= *_i32(a,uint32(l0))
R=Fn14000(m)
a=m.M
a1= *_i64(a,uint32(f)+96)
aj= *_i64(a,uint32(l1)+8)
if aj==0{goto w
}
L=l
ak=aj
x:if a1!=ak{goto c
}
as= *_i32(a,uint32(f)+104)
at= *_i32(a,uint32(l1)+16)
if as!=at{goto c
}
a2= *_i64(a,uint32(f)+112)
if a2!=u{goto c
}
au= *_i32(a,uint32(f)+120)
if au!=R{t=r
goto b
}
c:al= *_i64(a,uint32(l1)+8)
if al==0{goto y
}
am=h
an=al
z: *_i64(a,uint32(f)+96)=an
*_i32(a,uint32(f)+120)=R
*_i64(a,uint32(f)+112)=u
aw= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(f)+104)=aw
v=am
w=L
goto v
w: *_i32(a,uint32(b)+196)=d
*_i32(a,uint32(b)+200)=i
*_i32(a,uint32(b)+204)=n
*_i64(a,uint32(b)+208)=h
*_i64(a,uint32(b)+216)=l
*_u8(a,uint32(b)+195)=uint8(j)
ar= *_i32(a,uint32(l1)+16)
K=Fn13773(m,l1+20,ar)
a=m.M
*_i64(a,uint32(l1)+8)=K
L=K
ak=K
goto x
y: *_i32(a,uint32(b)+196)=d
*_i32(a,uint32(b)+200)=i
*_i32(a,uint32(b)+204)=n
*_i64(a,uint32(b)+208)=h
*_i64(a,uint32(b)+216)=L
*_u8(a,uint32(b)+195)=uint8(j)
av= *_i32(a,uint32(l1)+16)
N=Fn13773(m,l1+20,av)
a=m.M
*_i64(a,uint32(l1)+8)=N
am=N
an=N
goto z
e:aG=28089328
aH= *(*int32)(unsafe.Add(a,_consts[27]))
*(*int32)(unsafe.Add(a,_consts[27]))=b+16
S=b+16
T=b+12
if T!=0{*_i32(a,uint32(S)+4)=1
*_i32(a,uint32(S))=T
e=c
k=aH
x=v
y=w
o=q
C=0
goto l
}
base.Wasm_trap_unreachable()
for{}
m: *_i32(a,uint32(b)+196)=k
*_i32(a,uint32(b)+200)=e
*_i32(a,uint32(b)+204)=o
*_i64(a,uint32(b)+208)=x
*_i64(a,uint32(b)+216)=y
aI=z&1
*_u8(a,uint32(b)+195)=uint8(aI)
U=Fn905(m,l0,e,l4)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
A=U
D=U
goto n
o: *_i32(a,uint32(b)+196)=k
*_i32(a,uint32(b)+200)=e
*_i32(a,uint32(b)+204)=o
*_i64(a,uint32(b)+208)=x
*_i64(a,uint32(b)+216)=y
aL=A&1
*_u8(a,uint32(b)+195)=uint8(aL)
g= *_i32(a,uint32(l0))
E=0
B= *_i32(a,uint32(g))
V=B&128
W=B&15
if W==E{G=E
H=E
goto d
}
aM=28255056
aN= *(*int32)(unsafe.Add(a,_consts[29]))
if aN!=aM{goto A
}
B:aO= *(*int32)(unsafe.Add(a,_consts[30]))
X= *_i32(a,uint32(g)+4)
if aO!=X&1073741823{goto f
}
if B&3!=1{goto g
}
Y= *_i32(a,uint32(g)+20)
if Y==0{goto g
}
*_i32(a,uint32(g)+20)=Y-1
C:goto p
f:goto C
d:ac=g+4
D:s= *_i32(a,uint32(ac))
if s==s{goto E
}
ad=s
F: *_i32(a,uint32(ac))=ad
if s!=s{goto D
}
if W==0{goto h
}
if V==0{goto h
}
*_i32(a,uint32(H)+80)=0
h:goto f
A:Fn37797(m)
a=m.M
goto B
g:if V!=0{goto G
}
H:Z=X<<1&(B<<29)>>31&2147483647
aa= *_i32(a,uint32(g)+12)
F= *_i32(a,uint32(g)+16)
*_i32(a,uint32(aa))=F
ab=28255056
if F==28255128{G=Z
H=ab
goto d
}
*_i32(a,uint32(F-4))=aa
G=Z
H=ab
goto d
G: *(*int32)(unsafe.Add(a,_consts[31]))=g+16
goto H
E:ad=G
goto F
q:a3= *_i64(a,uint32(e)+16)
*_i64(a,uint32(e)+16)=a3-1
goto r
s:ae=int32(a4)
m.G0=b
af= *_i32(a,uint32(ae+4))
I= *_i32(a,uint32(ae))
ag=b+12
ah= *_i32(a,uint32(I)+4)
if ah==0{goto i
}
if ag==0{goto i
}
aV= *_i32(a,uint32(I))
if aV==ag{goto I
}
J=0
J:if J!=0{goto K
}
Fn14365(m,I,af)
a=m.M
a0=m.ExcPending
if a0!=0{goto t
}
base.Wasm_trap_unreachable()
for{}
i:base.Wasm_trap_unreachable()
for{}
I:J=ah
goto J
K:a5= *_i64(a,uint32(b)+216)
a6= *_i64(a,uint32(b)+208)
aW= *_i32(a,uint32(b)+204)
aX= *_i32(a,uint32(b)+200)
aY= *_i32(a,uint32(b)+196)
aZ=int32(*_u8(a,uint32(b)+195))
i=aX
d=aY
h=a6
l=a5
n=aW
P=af
Q=J
z=aZ
goto j
}
func Fn1860(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,f,c,h,V,z,W,e,A,B,X,Y,i,C,Z,q int32
var b,aa,ab,ac,ad,ae,af,ag,ah,D,ai,E,r,aj,s,ak int32
var al,am,t,an,o,d,F,ao,ap,aq,ar,as,G,at,au,av int32
var aw,H,ax,j,ay,I,az,aA,aB,aC,k,aD,J,aE,aF,aG int32
var K,aH,aI,l,aJ,L,aK,aL,aM,aN,n,aO,N,aP,aQ,aR int32
var aS,aT,O,P,aU,aV,g,aW,aX,Q,u,aY,aZ,a0,R,a1 int32
var S,v,a2,w,a3,a4,a5,a6,a7,a8,a9,ba,x,bb,p int32
var T,U int64
_,_,_=ap,aS,a4
y=0
f=m.G0
c=f+ -64
m.G0=c
h=Fn1861(m,l0,y)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if l2!=0{goto n
}
if l1!=0{goto o
}
*_i32(a,uint32(h)+56)=1
j:p=0
d:m.G0=c- -64
return p
a:return 0
e:Fn11415(m,x)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
p= -1
goto d
n:z= *_i32(a,uint32(l2)+20)
if z!=0{goto p
}
q: *_i32(a,uint32(h)+56)=2
goto j
p:W= *_i32(a,uint32(l2)+16)
e=W
A=y
B=z
r:X=int32(*_u8(a,uint32(l2)+8))
if X&4!=0{goto s
}
Y= *_i32(a,uint32(e)+24)
i=Y
C=e+32
t:Z=int32(*_u8(a,uint32(e)+8))
if Z==0{goto b
}
q=0
b=Fn11436(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn11607(m,e,q,q,q,b,f+-40)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{goto u
}
ah= *_i32(a,uint32(b))
if ah==28090144{goto v
}
w:r= *_i32(a,uint32(b)+12)
if r!=0{goto x
}
y:s= *_i32(a,uint32(b)+16)
if s!=0{goto z
}
A: *_i32(a,uint32(c)+56)=13
*_i32(a,uint32(c)+48)=b
if i==0{goto B
}
K= *_i32(a,uint32(i)+16)
if K==0{goto k
}
aH=Fn37997(m,i+20)
a=m.M
if aH!=K{goto k
}
aS=Fn13286(m,h,i,f+-16)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
b:O=B-1
if O!=0{e=C
A=i
B=O
goto r
}
goto q
s:i=A
C=e+16
goto t
u:ad= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+16)=ad
Fn11510(m,1,8633722,f+-48)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn11415(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(c)+24)
x=ag
goto e
v:D=Fn11446(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
E= *_i32(a,uint32(b))
base.MemoryCopy(m,D,E,int32(156))
*_i32(a,uint32(E)+8)=0
*_i32(a,uint32(b))=D
goto w
x:aj= *_i32(a,uint32(r))
*_i32(a,uint32(r))=aj+1
goto y
z:ak= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ak+1
goto A
B:al=int32(*_u8(a,uint32(e)+8))
if al==6{goto C
}
t=Fn13649(m,e)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if t==0{goto c
}
o=t
d=t
D:F= *_i32(a,uint32(o)+16)
if F==0{goto l
}
ao=Fn37997(m,o+20)
a=m.M
if ao!=F{goto l
}
ap=Fn13286(m,h,o,f+-16)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if d==0{goto b
}
ar=int32(*_u8(a,uint32(d)+4))
if ar&64!=0{goto b
}
as= *_i32(a,uint32(d))
G=as-1
*_i32(a,uint32(d))=G
if G!=0{goto b
}
Fn11415(m,d)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
c:j= *_i32(a,uint32(b)+12)
if j==0{goto f
}
ay= *_i32(a,uint32(j))
I=ay-1
*_i32(a,uint32(j))=I
if I==0{goto E
}
aA= *_i32(a,uint32(j)+4)
if aA&-1008!=0{goto f
}
Fn13207(m,j)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
f:Fn11603(m,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
k= *_i32(a,uint32(b)+16)
if k==0{goto g
}
aD= *_i32(a,uint32(k))
J=aD-1
*_i32(a,uint32(k))=J
if J==0{goto F
}
aF= *_i32(a,uint32(k)+4)
if aF&-1008!=0{goto g
}
Fn13207(m,k)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
g: *_i32(a,uint32(b)+16)=0
T=0
*_i64(a,uint32(b)+8)=T
*_i64(a,uint32(b))=T
x=b
goto e
C:am= *_i32(a,uint32(e))
o=am
d=0
goto D
l:Fn11511(m,1,8590934,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if d==0{goto c
}
av=int32(*_u8(a,uint32(d)+4))
if av&64!=0{goto c
}
aw= *_i32(a,uint32(d))
H=aw-1
*_i32(a,uint32(d))=H
if H!=0{goto c
}
Fn11415(m,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto c
E:Fn13596(m,j)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto f
F:Fn13596(m,k)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto g
k:Fn11511(m,1,8590934,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
l= *_i32(a,uint32(b)+12)
if l==0{goto h
}
aJ= *_i32(a,uint32(l))
L=aJ-1
*_i32(a,uint32(l))=L
if L==0{goto G
}
aL= *_i32(a,uint32(l)+4)
if aL&-1008!=0{goto h
}
Fn13207(m,l)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
h:Fn11603(m,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
n= *_i32(a,uint32(b)+16)
if n==0{goto i
}
aO= *_i32(a,uint32(n))
N=aO-1
*_i32(a,uint32(n))=N
if N==0{goto H
}
aQ= *_i32(a,uint32(n)+4)
if aQ&-1008!=0{goto i
}
Fn13207(m,n)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
i: *_i32(a,uint32(b)+16)=0
U=0
*_i64(a,uint32(b)+8)=U
*_i64(a,uint32(b))=U
x=b
goto e
G:Fn13596(m,l)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto h
H:Fn13596(m,n)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto i
o:P= *_i32(a,uint32(l1)+16)
if P==0{goto m
}
aU=Fn37997(m,l1+20)
a=m.M
if aU!=P{goto m
}
g=Fn11436(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(c)+24)=l1
aX= *_i32(a,uint32(l1)+4)
if aX&64!=0{goto I
}
Q=262
J: *_i32(a,uint32(c)+32)=Q
u=0
aY=Fn11607(m,f+-40,u,u,u,g,f+-20)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY!=0{goto K
}
a6= *_i32(a,uint32(c)+44)
*_i32(a,uint32(c))=a6
Fn11510(m,1,8634121,c)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn11415(m,g)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(c)+44)
Fn11415(m,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
p= -1
goto d
m:Fn11511(m,1,8938545,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
p= -1
goto d
I:Q=6
goto J
K:a0= *_i32(a,uint32(g))
if a0==28090144{goto L
}
M:v= *_i32(a,uint32(g)+12)
if v!=0{goto N
}
O:w= *_i32(a,uint32(g)+16)
if w!=0{goto P
}
Q: *_i32(a,uint32(c)+56)=13
*_i32(a,uint32(c)+48)=g
a4=Fn13286(m,h,l1,f+-16)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(h)+56)=2
goto j
L:R=Fn11446(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
S= *_i32(a,uint32(g))
base.MemoryCopy(m,R,S,int32(156))
*_i32(a,uint32(S)+8)=0
*_i32(a,uint32(g))=R
goto M
N:a2= *_i32(a,uint32(v))
*_i32(a,uint32(v))=a2+1
goto O
P:a3= *_i32(a,uint32(w))
*_i32(a,uint32(w))=a3+1
goto Q
}
func Fn2502(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,aJ,O,aK,p,aL,q,g,aM,aN,r,aO,P,aP,x int32
var y,Q,R,S,s,T,t,U,aQ,z,aR,aS,aT,A,aU,aV int32
var aW,V,aX,B,aY,aZ,a0,W,a1,C,a2,a3,a4,X,a5,a6 int32
var a7,a8,Y,Z,aa,a9,D,ba,ab,ac,ad,ae,E,l,F,G int32
var bb,bc,bd,be,af,ag,ah,ai,H,aj,I int32
var bf,bg,bh,ak,al,am int64
var an,ao float64
var h,c,ap,i,aq,n,ar,as,at,au,av,aw,u,ax,v,e float32
var d,ay,f,az,w,aA,aB,j,aC,aD,J,K,L,N,o,aE float32
var aF,aG,aH,aI float32
k=m.G0
b=k+ -64
m.G0=b
aJ= *_i32(a,uint32(l0)+28)
if aJ!=4{goto k
}
q=l0+48
g= *(*int32)(unsafe.Add(a,_consts[32]))
aM=int32(*_u8(a,uint32(l0)+56))
if aM==8{goto l
}
z=g
m:if z==0{goto n
}
aS= *_i32(a,uint32(z)+4)
Fn11503(m,3,1,aS+20,0,q)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
b:m.G0=b- -64
return
k:O=4
Fn11502(m,O,O)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
p=0
Fn11503(m,1,p,p,p,p)
a=m.M
aL=m.ExcPending
if aL==0{goto b
}
a:return
d:A=l0- -64
aU=int32(*_u8(a,uint32(l0)+72))
if aU==4{goto o
}
aV=Fn11526(m,A,k+-8,2)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV!=0{goto f
}
V=0
Fn11503(m,9,2,V,V,A)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
l:if g==0{goto d
}
aN= *_i32(a,uint32(q))
r= *_i32(a,uint32(aN)+16)
if r==g{goto d
}
aO=int32(*_u8(a,uint32(g)+16))
if aO&1!=0{goto p
}
S=r
q:s= *_i32(a,uint32(S)+8)
T=base.B2i32(s==g)
if s==g{t=T
goto e
}
if s!=0{S=s
goto q
}
t=T
e:U=t
r:if U!=0{goto d
}
aQ= *(*int32)(unsafe.Add(a,_consts[32]))
z=aQ
goto m
p:P= *_i32(a,uint32(r)+312)
if P==0{goto s
}
aP= *_i32(a,uint32(r)+328)
x=aP
y=P-1
t:Q= *_i32(a,uint32(x))
R=base.B2i32(Q==g)
if Q==g{t=R
goto e
}
if y!=0{x=x+4
y=y-1
goto t
}
t=R
goto e
s:U=0
goto r
n:Fn11503(m,9,1,0,18,q)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
f:B=l0+80
aY=int32(*_u8(a,uint32(l0)+88))
if aY==4{goto u
}
aZ=Fn11526(m,B,k+-16,3)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ!=0{goto g
}
W=0
Fn11503(m,9,3,W,W,B)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
o:bf= *_i64(a,uint32(A))
*_i64(a,uint32(b)+56)=bf
goto f
g:C=l0+96
a2=int32(*_u8(a,uint32(l0)+104))
if a2==4{goto v
}
a3=Fn11526(m,C,k+-24,4)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!=0{goto h
}
X=0
Fn11503(m,9,4,X,X,C)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
u:bg= *_i64(a,uint32(B))
*_i64(a,uint32(b)+48)=bg
goto g
h:ak= *_i64(a,uint32(b)+56)
if 256<=uint64(ak){goto w
}
al= *_i64(a,uint32(b)+48)
if 256<=uint64(al){goto x
}
am= *_i64(a,uint32(b)+40)
if 256<=uint64(am){goto y
}
Y=base.I32_wrap_i64(ak)
Z=base.I32_wrap_i64(al)
aa=base.I32_wrap_i64(am)
a9= *_i32(a,uint32(q))
D= *_i32(a,uint32(a9-8))
ba= *_i32(a,uint32(D)+uint32(_consts[33]))
if ba==0{goto z
}
I=Z<<8+Y<<16+aa
i: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(I)
goto b
v:bh= *_i64(a,uint32(C))
*_i64(a,uint32(b)+40)=bh
goto h
w: *_i32(a,uint32(b))=255
Fn11511(m,2,9528008,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
x: *_i32(a,uint32(b)+16)=255
Fn11511(m,3,9528008,k+-48)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto b
y: *_i32(a,uint32(b)+32)=255
Fn11511(m,4,9528008,k+-32)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto b
A:an=float64(255)
h=base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(Y),an))
c=base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(aa),an))
if base.F32_gt(c,h)!=0{goto B
}
ap=c
C:i=base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(Z),float64(255)))
if base.F32_gt(c,i)!=0{goto D
}
aq=c
E:ac=base.F32_lt(h,i)
if ac!=0{goto F
}
n=aq
G:ad=base.F32_eq(n,i)
if ad!=0{goto H
}
ar=float32(1)
I:ae=base.F32_eq(h,n)
if ae!=0{goto J
}
as=ar
K:if ad!=0{goto L
}
at=base.F32_sub(h,i)
M:if ae!=0{goto N
}
au=at
O:if base.F32_lt(c,i)!=0{goto P
}
av=c
Q:if base.F32_lt(c,h)!=0{goto R
}
aw=c
S:if ac!=0{goto T
}
u=aw
U:ax=base.F32_sub(as,base.F32_div(au,base.F32_sub(u,n)))
E=1
l=D+3088
F= -1
G=0
v=float32(0)
V:bb= *_i32(a,uint32(l))
if bb==0{goto W
}
ai=E
H=F
aI=v
X:aj=G+1
if ab!=aj{E=ai
l=l+4
F=H
G=aj
v=aI
goto V
}
I=H
goto i
z:ab= *_i32(a,uint32(D)+12)
if 0<ab{goto A
}
I= -1
goto i
B:ap=h
goto C
D:aq=i
goto E
F:n=ap
goto G
H:ar=float32(5)
goto I
J:as=float32(3)
goto K
L:at=base.F32_sub(c,h)
goto M
N:au=base.F32_sub(i,c)
goto O
P:av=i
goto Q
R:aw=h
goto S
T:u=av
goto U
W:bc= *_i32(a,uint32(l-2048))
ao=float64(255)
e=base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(bc),ao))
bd= *_i32(a,uint32(l-1024))
d=base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(bd),ao))
if base.F32_lt(d,e)!=0{goto Y
}
ay=d
Z:be= *_i32(a,uint32(l-3072))
f=base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(be),float64(255)))
if base.F32_lt(d,f)!=0{goto aa
}
az=d
ab:af=base.F32_lt(f,e)
if af!=0{goto ac
}
w=az
ad:if base.F32_gt(d,f)!=0{goto ae
}
aA=d
af:if base.F32_gt(d,e)!=0{goto ag
}
aB=d
ah:if af!=0{goto ai
}
j=aB
aj:if base.F32_ne(w,j)!=0{goto ak
}
K=float32(-1)
al:L=float32(0)
if base.F32_eq(n,u)!=0{o=L
goto c
}
if base.F32_eq(K,float32(-1))!=0{o=L
goto c
}
if base.F32_eq(ax,float32(-1))!=0{o=L
goto c
}
N=base.F32_abs(base.F32_sub(K,ax))
if base.F32_gt(N,float32(3))==0{o=N
goto c
}
o=base.F32_sub(float32(6),N)
c:aE=base.F32_add(base.F32_add(u,float32(-1)),base.F32_sub(float32(1),w))
aF=base.F32_sub(j,n)
aG=base.F32_add(base.F32_mul(aE,aE),base.F32_add(base.F32_mul(aF,aF),base.F32_mul(o,o)))
ag=base.B2i32(E!=0)|base.F32_lt(aG,v)
if ag!=0{goto am
}
aH=v
an:if ag!=0{goto ao
}
ah=F
ap:ai=0
H=ah
aI=aH
goto X
Y:ay=e
goto Z
aa:az=f
goto ab
ac:w=ay
goto ad
ae:aA=f
goto af
ag:aB=e
goto ah
ai:j=aA
goto aj
ak:if base.F32_eq(e,j)!=0{goto aq
}
aC=float32(1)
ar:if base.F32_eq(f,j)!=0{goto as
}
aD=aC
at:if base.F32_eq(f,j)!=0{J=base.F32_sub(e,d)
goto j
}
if base.F32_eq(e,j)!=0{J=base.F32_sub(d,f)
goto j
}
J=base.F32_sub(f,e)
j:K=base.F32_sub(aD,base.F32_div(J,base.F32_sub(w,j)))
goto al
aq:aC=float32(5)
goto ar
as:aD=float32(3)
goto at
am:aH=aG
goto an
ao:ah=G
goto ap
}
func Fn2512(m*base.Module,l0 int32,l1 int32){a:=m.M
var aw,b,ax,R,ay,r,az,s,h,aA,aB,t,aC,S,aD,C int32
var D,T,U,V,u,W,v,X,aE,E,aF,F,aG,aH,aI,Y int32
var aJ,aK,aL,G,aM,aN,aO,Z,aP,H,aQ,aR,aS,aa,aT,I int32
var aU,aV,aW,ab,aX,J,aY,aZ,a0,ac,a1,i,k,d,a2,c int32
var e,j,l,f,g,n,o,p,K,ad,w,q,x,ae,af,L int32
var N,ag,ah,ai,aj,ak,al,O,P,am,an,ao,ap,aq,ar,y int32
var z,A,B,Q,as,at int32
var a3,a4,a5,a6,au,a7,av int64
aw=m.G0
b=aw-48
m.G0=b
ax= *_i32(a,uint32(l0)+28)
if ax!=6{goto m
}
s=l0+48
h= *(*int32)(unsafe.Add(a,_consts[32]))
aA=int32(*_u8(a,uint32(l0)+56))
if aA==8{goto n
}
E=h
o:if E!=0{goto p
}
Fn11503(m,9,1,0,18,s)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
b:m.G0=b+48
return
m:R=6
Fn11502(m,R,R)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
r=0
Fn11503(m,1,r,r,r,r)
a=m.M
az=m.ExcPending
if az==0{goto b
}
a:return
g:G=l0+80
aM=int32(*_u8(a,uint32(l0)+88))
if aM==4{goto q
}
aN=Fn11526(m,G,b+32,3)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN!=0{goto h
}
Z=0
Fn11503(m,9,3,Z,Z,G)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
p:aK= *_i32(a,uint32(E)+4)
Fn11503(m,3,1,aK+20,0,s)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
c:F=l0- -64
aG=int32(*_u8(a,uint32(l0)+72))
if aG==4{goto r
}
aH=Fn11526(m,F,b+40,2)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto g
}
Y=0
Fn11503(m,9,2,Y,Y,F)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
n:if h==0{goto c
}
aB= *_i32(a,uint32(s))
t= *_i32(a,uint32(aB)+16)
if t==h{goto c
}
aC=int32(*_u8(a,uint32(h)+16))
if aC&1!=0{goto s
}
V=t
t:u= *_i32(a,uint32(V)+8)
W=base.B2i32(u==h)
if u==h{v=W
goto d
}
if u!=0{V=u
goto t
}
v=W
d:X=v
u:if X!=0{goto c
}
aE= *(*int32)(unsafe.Add(a,_consts[32]))
E=aE
goto o
s:S= *_i32(a,uint32(t)+312)
if S==0{goto v
}
aD= *_i32(a,uint32(t)+328)
C=aD
D=S-1
w:T= *_i32(a,uint32(C))
U=base.B2i32(T==h)
if T==h{v=U
goto d
}
if D!=0{C=C+4
D=D-1
goto w
}
v=U
goto d
v:X=0
goto u
r:a3= *_i64(a,uint32(F))
*_i64(a,uint32(b)+40)=a3
goto g
h:H=l0+96
aQ=int32(*_u8(a,uint32(l0)+104))
if aQ==4{goto x
}
aR=Fn11526(m,H,b+24,4)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR!=0{goto i
}
aa=0
Fn11503(m,9,4,aa,aa,H)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
q:a4= *_i64(a,uint32(G))
*_i64(a,uint32(b)+32)=a4
goto h
i:I=l0+112
aU=int32(*_u8(a,uint32(l0)+120))
if aU==4{goto y
}
aV=Fn11526(m,I,b+16,5)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV!=0{goto j
}
ab=0
Fn11503(m,9,5,ab,ab,I)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
x:a5= *_i64(a,uint32(H))
*_i64(a,uint32(b)+24)=a5
goto i
j:J=l0+128
aY=int32(*_u8(a,uint32(l0)+136))
if aY==4{goto z
}
aZ=Fn11526(m,J,b+8,6)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{goto A
}
a7= *_i64(a,uint32(b)+8)
av=a7
B:i= *_i32(a,uint32(b)+32)
k= *_i32(a,uint32(b)+16)
d=base.I32_wrap_i64(av)
a2= *_i32(a,uint32(s))
c= *_i32(a,uint32(a2-8))
e= *_i32(a,uint32(c)+uint32(_consts[34]))
j= *_i32(a,uint32(b)+40)
l= *_i32(a,uint32(b)+24)
if j!=l{goto e
}
if i!=k{goto e
}
if e!=1{goto e
}
Fn2721(m,c,j,i,d)
a=m.M
k: *_i32(a,uint32(l1)+8)=3
goto b
y:a6= *_i64(a,uint32(I))
*_i64(a,uint32(b)+16)=a6
goto j
z:au= *_i64(a,uint32(J))
*_i64(a,uint32(b)+8)=au
av=au
goto B
A:ac=0
Fn11503(m,9,6,ac,ac,J)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
e:if l<j{goto C
}
f=j
D:if j<l{goto E
}
g=j
F:if k<i{goto G
}
n=i
H:if i<k{goto I
}
o=i
J:if 2<=e{goto K
}
if base.B2i32(j!=l)&base.B2i32(i!=k)==0{goto L
}
Fn2726(m,c,f,n,g,n,d)
a=m.M
Fn2726(m,c,f,o,g,o,d)
a=m.M
ap=1
aq=n+ap
ar=o-ap
Fn2726(m,c,f,aq,f,ar,d)
a=m.M
Fn2726(m,c,g,aq,g,ar,d)
a=m.M
f:goto k
C:f=l
goto D
E:g=l
goto F
G:n=k
goto H
I:o=k
goto J
l:if y<w{goto f
}
z=w
M:A=q
N:Fn2721(m,c,A,z,d)
a=m.M
if A<q+e{A=A+1
goto N
}
if z<y{z=z+1
goto M
}
if x<=x+(e^-1){goto f
}
B=w
O:Q=0-e
P:Fn2721(m,c,Q+x,B,d)
a=m.M
as=1
at=Q+as
if at!=as{Q=at
goto P
}
if B<y{B=B+1
goto O
}
goto f
Q:y=K-e
goto l
K:p=int32(uint32(e)>>1)
K=p+o
ad=n-p
w=ad+e
q=f-p
x=g+p
if x<q{goto Q
}
ae=1
af=w
R:L=af-1
N=q
ag=g+p<<(uint(ae)%32)-f+ae
S:Fn2721(m,c,N,L,d)
a=m.M
ah=1
ai=ag-ah
if ai!=0{N=N+ah
ag=ai
goto S
}
if ad<L{af=L
goto R
}
aj=1
ak=K-e
al=ak
T:O=al+1
P=q
am=g+p<<(uint(aj)%32)-f+aj
U:Fn2721(m,c,P,O,d)
a=m.M
an=1
ao=am-an
if ao!=0{P=P+an
am=ao
goto U
}
if O<K{al=O
goto T
}
y=ak
goto l
L:Fn2726(m,c,f,n,g,o,d)
a=m.M
goto k
}
func Fn2542(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,L,b,n,N,O,P,Q,R,S,T,U,h,i,V,W int32
var o,j,X,p,Y,d,q,r,g,Z,aa,s,t,ab,ac,ad int32
var ae,af,ag,ah,ai,aj,k,ak,u,al,am,an,ao,ap,aq,ar int32
var as,at,au int32
var c,av,aw,ax,ay,az,v,w,x,aA,aB,aC,y,z,A,B int64
var C,D,aD,aE,aF,aG,aH,aI,aJ,aK int64
var e,aL,l,aM,aN,E,F,G,H,I,J,K float64
f=0
c=0
L=m.G0
b=L-256
m.G0=b
*_i32(a,uint32(b)+248)=f
*_i64(a,uint32(b)+240)= -1
*_i64(a,uint32(b)+232)=c
*_i64(a,uint32(b)+224)=c
*_i32(a,uint32(b)+156)=f
*_i32(a,uint32(b)+152)=f
*_i64(a,uint32(b)+144)=c
*_i64(a,uint32(b)+136)=c
*_i64(a,uint32(b)+128)=c
*_i64(a,uint32(b)+120)=c
*_i64(a,uint32(b)+112)=c
n= *_i32(a,uint32(l0)+28)
if l2!=0{goto f
}
P= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(b)+36)=P
*_i32(a,uint32(b+48))=b+232
*_i32(a,uint32(b+52))=b+224
*_i32(a,uint32(b+56))=b+240
*_i32(a,uint32(b+60))=b+152
*_i32(a,uint32(b- -64))=b+216
*_i32(a,uint32(b+68))=b+156
*_i32(a,uint32(b+72))=b+220
*_i32(a,uint32(b+76))=b+248
*_i32(a,uint32(b)+32)=b+252
*_i32(a,uint32(b)+40)=b+168
*_i32(a,uint32(b)+44)=b+160
Q=Fn11538(m,n,9140570,b+32)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q== -1{goto b
}
S= *_i32(a,uint32(b)+252)
T= *_i32(a,uint32(S))
U= *_i32(a,uint32(T-8))
h=2
i=U
g:e= *_f64(a,uint32(b)+168)
if base.F64_lt(e,float64(-3.3554432e+07))|base.F64_ge(e,float64(3.3554431984375e+07))!=0{goto h
}
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(e)<<1){goto i
}
aL= *_f64(a,uint32(b)+160)
l=base.F64_mul(aL,float64(0.017453292519943295))
*_f64(a,uint32(b)+160)=l
o= *_i32(a,uint32(b)+248)
if o==0{goto j
}
j= *_i32(a,uint32(o))
X=int32(*_u8(a,uint32(j)+8))
if X&4!=0{goto d
}
p= *_i32(a,uint32(j)+20)
if p==0{goto d
}
Y= *_i32(a,uint32(j)+16)
d=Y
q=p<<5
k:r=int32(*_u8(a,uint32(d+8)))
if r==0{goto c
}
g= *_i32(a,uint32(d+24))
if g==0{goto c
}
Z= *_i32(a,uint32(g)+16)
if Z!=11{goto c
}
ay= *_i64(a,uint32(g)+20)
az= *_i64(a,uint32(g+23))
if ay^7161128523421084012|(az^7453010308902187877)!=0{goto c
}
*_i32(a,uint32(b)+112)=1
if r==5{goto l
}
aN=Fn13654(m,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
E=aN
m: *_f64(a,uint32(b)+120)=E
c:s=32
t=q-s
if t!=0{d=d+s
q=t
goto k
}
v= *_i64(a,uint32(b)+224)
w= *_i64(a,uint32(b)+232)
x= *_i64(a,uint32(b)+240)
F= *_f64(a,uint32(b)+160)
G= *_f64(a,uint32(b)+168)
ab= *_i32(a,uint32(b)+248)
if ab==0{J=G
B=v
C=w
D=x
K=F
goto e
}
H=G
y=v
z=w
A=x
I=F
n:ac= *_i32(a,uint32(b)+152)
ad= *_i32(a,uint32(b)+156)
ae=Fn2750(m,i,b+176,base.I32_wrap_i64(A),ac,H,I,base.I32_wrap_i64(z),base.I32_wrap_i64(y),ad,b+112)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
k=ae
o:if k!=0{goto p
}
u=Fn13254(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=u
Fn13263(m,u)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
aD=int64(*_i32(a,uint32(b)+176))
Fn11558(m,l1,0,aD)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
aE=int64(*_i32(a,uint32(b)+180))
Fn11558(m,l1,1,aE)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
aF=int64(*_i32(a,uint32(b)+184))
Fn11558(m,l1,2,aF)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aG=int64(*_i32(a,uint32(b)+188))
Fn11558(m,l1,3,aG)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
aH=int64(*_i32(a,uint32(b)+192))
Fn11558(m,l1,4,aH)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
aI=int64(*_i32(a,uint32(b)+196))
Fn11558(m,l1,5,aI)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
aJ=int64(*_i32(a,uint32(b)+200))
Fn11558(m,l1,6,aJ)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
aK=int64(*_i32(a,uint32(b)+204))
Fn11558(m,l1,7,aK)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b:m.G0=b+256
return
f: *_i32(a,uint32(b+104))=b+248
*_i32(a,uint32(b+100))=b+220
*_i32(a,uint32(b+96))=b+156
*_i32(a,uint32(b)+92)=b+216
*_i32(a,uint32(b)+88)=b+152
*_i32(a,uint32(b)+84)=b+160
*_i32(a,uint32(b)+80)=b+168
N=Fn11538(m,n,9140581,b+80)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!= -1{h=1
i=f
goto g
}
goto b
a:return
h: *_i64(a,uint32(b)+8)=33554431
*_i64(a,uint32(b))= -33554432
Fn11511(m,h,9012386,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
i:Fn11511(m,h,8890024,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(b)+152)
ah= *_i32(a,uint32(b)+156)
ai=Fn2750(m,i,b+176,base.I32_wrap_i64(D),ag,J,K,base.I32_wrap_i64(C),base.I32_wrap_i64(B),ah,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
k=ai
goto o
j:av= *_i64(a,uint32(b)+224)
aw= *_i64(a,uint32(b)+232)
ax= *_i64(a,uint32(b)+240)
J=e
B=av
C=aw
D=ax
K=l
goto e
d:aA= *_i64(a,uint32(b)+224)
aB= *_i64(a,uint32(b)+232)
aC= *_i64(a,uint32(b)+240)
H=e
y=aA
z=aB
A=aC
I=l
goto n
l:aM= *_f64(a,uint32(d))
E=aM
goto m
p: *_i32(a,uint32(b)+16)=k
Fn10898(m,0,2,8635152,b+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn2582(m*base.Module,l0 int32,l1 int32,l2 float32,l3 float32)int32{a:=m.M
var B,bc,bd,be,bf,bg,b,bh,aj,d,bi,i,C,D,bj,ak int32
var E,j,al,am,bk,k,bl,bm,an,bn,l,F,G,H,bo,ao int32
var I,n,c,ap,bp,bq,br,o,aq,J,v,p,K,ar,as,at int32
var au,L,bs,av,w,x,bt,bu,N,O,bv,bw,bx,aw,by,ax int32
var ay,y,bz,bA,P,Q,bB,bC,bD,az,bE,aA,aB,z,bF,bG int32
var R,S,bH,bI,bJ,aC,aD,aE,e,aF,f,aG,g,aH,bK,q int32
var T,U,bL,aI,V,r,aJ,W,X,bM,aK,h,Y,Z,A,aa int32
var bN,bO,aL,bP,aM,bQ,aN,bR,aO,aP,aQ,aR,aS,aT,ab,aU int32
var aV,ac,aW,aX,bS,ad,aY,aZ,bT,ae,bU int32
var af,a0,a1,a2,ag,a3,a4,ah,a5,a6,ai,a7,a8,a9,ba,bb float32
var s,t,u float32
B=0
bc=m.G0
bd=m.G4
if bc-bd<65536{goto g
}
be=m.G0
m.G0=be-32
if l0==0{ae=B
goto e
}
bf= *_i32(a,uint32(l0)+4)
bg= *_i32(a,uint32(l0)+8)
b=Fn2712(m,bf,bg)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if b==0{ae=B
goto e
}
aj=1
*_i32(a,uint32(b)+uint32(_consts[35]))=aj
d=0
bi= *_i32(a,uint32(b)+uint32(_consts[33]))
if bi==d{goto h
}
am=2130706432
i:Fn2736(m,b,d,d,am)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
k=0
bl= *_i32(a,uint32(l0)+4)
bm= *_i32(a,uint32(l0)+8)
Fn2740(m,b,l0,k,k,k,k,bl,bm)
a=m.M
an= *_i32(a,uint32(l0)+8)
if k<an{goto j
}
k:Fn2713(m,b)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
ae=aj
e:bU=m.G0
m.G0=bU+32
return ae
g:base.Wasm_trap_unreachable()
for{}
a:return 0
h:i= *_i32(a,uint32(b)+12)
if 0<i{goto l
}
m: *_i32(a,uint32(b)+12)=i+1
E=i
n:j=b+E<<2
*_i32(a,uint32(j+1040))=d
*_i32(a,uint32(j+16))=d
*_i32(a,uint32(j+2064))=d
*_i32(a,uint32(j)+uint32(_consts[36]))=127
*_i32(a,uint32(j+3088))=0
al=E
o:am=al
goto i
l:C=b+3088
D=d
p:bj= *_i32(a,uint32(C))
if bj!=0{goto q
}
ak=D+1
if i!=ak{C=C+4
D=ak
goto p
}
if i==256{al= -1
goto o
}
goto m
q:E=D
goto n
j:bn= *_i32(a,uint32(l0)+uint32(_consts[33]))
if bn!=0{goto r
}
l=1752
s:F=b+2064
G=b+1040
H=b+16
bo= *_i32(a,uint32(l0)+4)
ao=an
I=bo
n=B
t:if 0<I{goto u
}
ad=ao
aY=I
v:aZ=n+1
if aZ<ad{ao=ad
I=aY
n=aZ
goto t
}
goto k
r:l=1751
goto s
u:c=0
w:ap=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,b,c,n)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(b)+uint32(_consts[33]))
if bq!=0{goto x
}
br= *_i32(a,uint32(b+6200+ap<<2))
o=br
y:aq=1
if c<=aq{goto z
}
J=c
A:v=c+1
af=float32(0)
a0=af
p=l1
a1=af
a2=af
K= -1
B:ar= *_i32(a,uint32(l0)+4)
if J<ar{goto C
}
as=ar
D:at=K+n
au=0
if au<at{goto E
}
L=au
F:bs= *_i32(a,uint32(l0)+8)
av=bs-1
if L<av{goto G
}
w=av
H:x=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,b,as-1,w)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
ag= *_f32(a,uint32(p))
bu= *_i32(a,uint32(b)+uint32(_consts[33]))
if bu!=0{goto I
}
O=x<<2
bv= *_i32(a,uint32(F+O))
bw= *_i32(a,uint32(O+H))
bx= *_i32(a,uint32(O+G))
a3=base.F32_convert_i32_s(bw)
aw=bv
a4=base.F32_convert_i32_s(bx)
J:by= *_i32(a,uint32(l0)+4)
ax=by-1
if c<ax{goto K
}
ay=ax
L:y=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,b,ay,w)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
ah= *_f32(a,uint32(p+4))
bA= *_i32(a,uint32(b)+uint32(_consts[33]))
if bA!=0{goto M
}
Q=y<<2
bB= *_i32(a,uint32(F+Q))
bC= *_i32(a,uint32(Q+H))
bD= *_i32(a,uint32(Q+G))
a5=base.F32_convert_i32_s(bC)
az=bB
a6=base.F32_convert_i32_s(bD)
N:bE= *_i32(a,uint32(l0)+4)
aA=bE-1
if v<aA{goto O
}
aB=aA
P:z=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,b,aB,w)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
ai= *_f32(a,uint32(p+8))
bG= *_i32(a,uint32(b)+uint32(_consts[33]))
if bG!=0{goto Q
}
S=z<<2
bH= *_i32(a,uint32(F+S))
bI= *_i32(a,uint32(S+H))
bJ= *_i32(a,uint32(S+G))
aC=bH
a7=base.F32_convert_i32_s(bI)
a8=base.F32_convert_i32_s(bJ)
R:a9=base.F32_add(base.F32_add(base.F32_add(a2,base.F32_mul(ag,a4)),base.F32_mul(ah,a6)),base.F32_mul(ai,a8))
ba=base.F32_add(base.F32_add(base.F32_add(a0,base.F32_mul(ag,a3)),base.F32_mul(ah,a5)),base.F32_mul(ai,a7))
bb=base.F32_add(base.F32_add(base.F32_add(a1,base.F32_mul(ag,base.F32_convert_i32_s(aw))),base.F32_mul(ah,base.F32_convert_i32_s(az))),base.F32_mul(ai,base.F32_convert_i32_s(aC)))
aD=K+1
if aD!=2{a0=ba
p=p+12
a1=bb
a2=a9
K=aD
goto B
}
s=base.F32_add(l3,base.F32_div(a9,l2))
t=base.F32_add(l3,base.F32_div(ba,l2))
if 4278190080<=uint32(base.I32_reinterpret_f32(t)<<1){goto S
}
if base.F32_gt(t,float32(255))!=0{e=255
goto b
}
if base.F32_lt(t,float32(0))!=0{e=0
goto b
}
e=base.I32_trunc_sat_f32_s(t)
b:u=base.F32_add(l3,base.F32_div(bb,l2))
if base.F32_gt(s,float32(0))!=0{goto T
}
aF=0
U:if 4278190080<=uint32(base.I32_reinterpret_f32(s)<<1){f=aF
goto c
}
if base.F32_gt(s,float32(255))!=0{f=255
goto c
}
if base.F32_lt(s,float32(0))!=0{f=0
goto c
}
f=base.I32_trunc_sat_f32_s(s)
c:if base.F32_gt(u,float32(0))!=0{goto V
}
aG=0
W:if 4278190080<=uint32(base.I32_reinterpret_f32(u)<<1){g=aG
goto d
}
if base.F32_gt(u,float32(255))!=0{g=255
goto d
}
if base.F32_lt(u,float32(0))!=0{g=0
goto d
}
g=base.I32_trunc_sat_f32_s(u)
d:aH=0
bK= *_i32(a,uint32(l0)+uint32(_consts[33]))
if bK==aH{goto X
}
W=f<<8+e<<16+g+o<<24
Y:if W== -1{goto Z
}
aW=W
aa:Fn2721(m,l0,c,n,aW)
a=m.M
aX= *_i32(a,uint32(l0)+4)
if v<aX{c=v
goto w
}
bS= *_i32(a,uint32(l0)+8)
ad=bS
aY=aX
goto v
x:o=int32(uint32(ap)>>24)&127
goto y
z:J=aq
goto A
C:as=J
goto D
E:L=at
goto F
G:w=L
goto H
I:N=255
a3=base.F32_convert_i32_u(int32(uint32(x)>>16)&N)
aw=x&N
a4=base.F32_convert_i32_u(int32(uint32(x)>>8)&N)
goto J
K:ay=c
goto L
M:P=255
a5=base.F32_convert_i32_u(int32(uint32(y)>>16)&P)
az=y&P
a6=base.F32_convert_i32_u(int32(uint32(y)>>8)&P)
goto N
O:aB=v
goto P
Q:R=255
aC=z&R
a7=base.F32_convert_i32_u(int32(uint32(z)>>16)&R)
a8=base.F32_convert_i32_u(int32(uint32(z)>>8)&R)
goto R
S:if base.F32_gt(t,float32(0))!=0{goto ab
}
aE=0
ac:e=aE
goto b
ab:aE=255
goto ac
T:aF=255
goto U
V:aG=255
goto W
X:q= *_i32(a,uint32(l0)+12)
if 0<q{goto ad
}
ae: *_i32(a,uint32(l0)+12)=q+1
V=q
af:r=l0+V<<2
*_i32(a,uint32(r+1040))=f
*_i32(a,uint32(r+16))=e
*_i32(a,uint32(r+2064))=g
*_i32(a,uint32(r)+uint32(_consts[36]))=o
*_i32(a,uint32(r+3088))=0
aJ=V
ag:W=aJ
goto Y
ad:T=l0+3088
U=aH
ah:bL= *_i32(a,uint32(T))
if bL!=0{goto ai
}
aI=U+1
if q!=aI{T=T+4
U=aI
goto ah
}
if q==256{aJ= -1
goto ag
}
goto ae
ai:V=U
goto af
Z:X=0
bM= *_i32(a,uint32(l0)+uint32(_consts[33]))
if bM==X{goto aj
}
ac=f<<8+e<<16+g+o<<24
f:aW=ac
goto aa
ak:h=l0+6200
Y=1
Z= -1
A=X
aa=X
al:bN= *_i32(a,uint32(h-3112))
if bN==0{goto am
}
aT=Y
ab=Z
aU=A
an:aV=aa+1
if aK!=aV{h=h+4
Y=aT
Z=ab
A=aU
aa=aV
goto al
}
ac=ab
goto f
aj:aK= *_i32(a,uint32(l0)+12)
if 0<aK{goto ak
}
ac= -1
goto f
am:bO= *_i32(a,uint32(h-5160))
aL=bO-f
bP= *_i32(a,uint32(h-6184))
aM=bP-e
bQ= *_i32(a,uint32(h-4136))
aN=bQ-g
bR= *_i32(a,uint32(h))
aO=bR-o
aP=aL*aL+aM*aM+aN*aN+aO*aO
aQ=Y|base.B2i32(aP<A)
if aQ!=0{goto ao
}
aR=A
ap:if aQ!=0{goto aq
}
aS=Z
ar:aT=0
ab=aS
aU=aR
goto an
ao:aR=aP
goto ap
aq:aS=aa
goto ar
}
func Fn2592(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,b,aH,aI,d,aJ,aK,ac,aL,aM,aN,aO,aP,aQ,aR,aS int32
var aT,ad,A,ae,c,aU,B,h,aV,af,r,aW,s,aX,C,ag int32
var ah,t,aY,ai,D,aZ,aj,a0,ak,a1,a2,al,a3,i,f,j int32
var am,an,a4,ao,ap,E,F,G,aq,ar,u,k,H,as,I,at int32
var l,au,n,g,v,J,a5,K,o,L,w,a6,av,a7,x,a8 int32
var a9,ba,bb,bc,bd,N,aw,O,P,be,bf,bg,bh,bi,bj,bk int32
var bl,bm,ax,p,ay,az,bn,bo,bp,aA,bq,br,aB,aC,bs,bt int32
var bu,bv,q,aD,Q,aE,R,bw,bx,by,bz,y,aF,bA,bB,bC int32
var bD,aG,bE,bF,S,T,U,V,W,bG,X,Y,Z,aa,bH,bI int32
var z,ab,bJ,bK int32
_,_,_=a1,by,bE
e=0
b=Fn2638(m,l1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if b!=0{goto g
}
h:return
a:return
g:aI=m.G0
d=aI-16
m.G0=d
aJ= *_i32(a,uint32(l0)+8)
aK= *_i32(a,uint32(l0)+4)
ac= *_i32(a,uint32(l0)+uint32(_consts[33]))
Fn2645(m,103,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn2645(m,100,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn2645(m,50,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn2645(m,0,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn2646(m,2,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l0)+4)
Fn2646(m,aQ,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(l0)+8)
Fn2646(m,aS,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
ad=64
if l2<=ad{goto i
}
A=l2
j:if 4096<=A{goto k
}
ae=A
l:if l2!=0{goto m
}
c=128
n:Fn2646(m,c,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if uint32(l3-3)<4294967294{goto o
}
B=l3
p:if ac!=0{goto q
}
h=B
r:Fn2646(m,h,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
af=c-1
r=base.I32_div_s(aK+af,c)
Fn2646(m,r,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
s=base.I32_div_s(af+aJ,c)
Fn2646(m,s,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
switch h-2{case 0,2:goto s
default:i=0
f=e
j=e
am=e
an=e
}
t:Fn2586(m,l0,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if 0<s{goto u
}
R=e
v:switch h-2{case 0,2:goto w
default:}
x:if f==0{X=b
Y=i
Z=j
aa=d
goto y
}
S=b
T=i
U=f
V=j
W=d
d:Fn11415(m,U)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
X=S
Y=T
Z=V
aa=W
y:if Z!=0{goto z
}
e:if Y==0{z=X
ab=aa
goto f
}
Fn11415(m,Y)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
z=X
ab=aa
f:m.G0=ab+16
bJ= *_i32(a,uint32(z)+24)
m.T0[bJ].(func(*base.Module,int32))(m,z)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto h
i:A=ad
goto j
k:ae=4096
goto l
m:c=ae
goto n
o:B=2
goto p
q:h=B+2
goto r
s:C=0
if ac!=0{goto A
}
ag=C
B:ah=c<<(uint(ag)%32)*c
t=Fn11475(m,ah,1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if t==0{z=b
ab=d
goto f
}
ai=base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_u(ah),float32(1.02)))+12
D=Fn11475(m,ai,1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if D==0{goto C
}
aj=Fn2657(m,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
ak=r*s
a1=Fn2656(m,b,aj+ak<<3)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
al=Fn11475(m,ak<<6,1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if al==0{S=b
T=C
U=t
V=D
W=d
goto d
}
i=al
f=t
j=D
am=ai
an=aj
goto t
A:ag=2
goto B
C:S=b
T=C
U=t
V=0
W=d
goto d
u:ao=2
ap=h-ao
E=e
F=e
D:if base.B2i32(r<=0)==0{goto E
}
Q=E
F:aE=F+1
if aE!=s{E=Q
F=aE
goto D
}
R=Q
goto v
E:G=c*F
aq=G+c
ar=0
u=ar
k=E
H=ar
G:as=0
I= *_i32(a,uint32(l0)+8)
if G<I{goto H
}
az=as
I:switch ap{case 0,2:goto J
default:q=k
}
b:aD=H+1
if aD!=r{u=u+c<<(uint(ao)%32)
k=q
H=aD
goto G
}
Q=q
goto F
H:if aq<I{goto K
}
at=I
L:l=c*H
au=l+c
n=as
g=G
M:v= *_i32(a,uint32(l0)+4)
if au<v{goto N
}
J=v
O:switch ap{case 0,2:goto P
default:}
if v<=l{p=n
goto c
}
O=u
P=l
Q:be= *_i32(a,uint32(l0)+uint32(_consts[33]))
if be!=0{goto R
}
bj= *_i32(a,uint32(l0))
bk= *_i32(a,uint32(bj+g<<2))
bl=int32(*_u8(a,uint32(bk+P)))
Fn2645(m,bl,b)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
S:ax=P+1
if ax<J{O=O+4
P=ax
goto Q
}
p=n
c:ay=g+1
if ay<at{n=p
g=ay
goto M
}
az=p
goto I
K:at=aq
goto L
N:J=au
goto O
P:if v<=l{p=n
goto c
}
a5= *_i32(a,uint32(l0)+uint32(_consts[33]))
K=u
o=n
L=l
T:if a5!=0{goto U
}
bb= *_i32(a,uint32(l0))
bc= *_i32(a,uint32(bb+g<<2))
bd=int32(*_u8(a,uint32(bc+L)))
*_u8(a,uint32(o+f))=uint8(bd)
N=o+1
V:aw=L+1
if aw<J{K=K+4
o=N
L=aw
goto T
}
p=N
goto c
U:w=o+f
a6= *_i32(a,uint32(l0)+uint32(_consts[37]))
av=2
a7= *_i32(a,uint32(a6+g<<(uint(av)%32)))
x= *_i32(a,uint32(a7+K))
*_u8(a,uint32(w+3))=uint8(x)
a8=int32(uint32(x)>>8)
*_u8(a,uint32(w+av))=uint8(a8)
a9=int32(uint32(x)>>16)
*_u8(a,uint32(w+1))=uint8(a9)
ba=int32(uint32(x)>>24)&127
*_u8(a,uint32(w))=uint8(ba)
N=o+4
goto V
R:bf= *_i32(a,uint32(l0)+uint32(_consts[37]))
bg= *_i32(a,uint32(bf+g<<2))
bh= *_i32(a,uint32(bg+O))
Fn2647(m,bh,b)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto S
J: *_i32(a,uint32(d)+12)=am
bn=Fn15023(m,j,d+12,f,az)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn!=0{goto W
}
aA=i+k<<3
bq=Fn2657(m,b)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(aA))=bq
aB= *_i32(a,uint32(d)+12)
*_i32(a,uint32(aA)+4)=aB
aC=k+1
bs=Fn2654(m,j,aB,b)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if 0<bs{q=aC
goto b
}
bu= *(*int32)(unsafe.Add(a,_consts[38]))
*_i32(a,uint32(d))=bu
Fn2709(m,2,8889956,d)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
q=aC
goto b
W:Fn2708(m,8845753,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
q=k
goto b
w:bw=Fn2657(m,b)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by=Fn2656(m,b,an)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if 0<R{goto X
}
Y:bE=Fn2656(m,b,bw)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto x
X:y=i
aF=R
Z:bA= *_i32(a,uint32(y))
Fn2647(m,bA,b)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *_i32(a,uint32(y+4))
Fn2647(m,bC,b)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
aG=aF-1
if aG!=0{y=y+8
aF=aG
goto Z
}
goto Y
z:Fn11415(m,Z)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto e
goto e
}
func Fn2824(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,c3,f,br,bs,c4,bt,B,c5,c6,c7,bu,bv,c8,bw,bx int32
var c9,da,db,by,d,dc,U,dd,bz,de,df,V,W,X,bA,dg int32
var bB,bC,dh,b,bD,bE,bF,bG,bH,di,bI,bJ,bK,g,bL,Y int32
var bM,h,bN,v,n,Z,aa,bO,ab,ac,bP,N,ad,bQ,ae,af int32
var bR,O,bS,ag,bT,ah,ai,bU,o,aj,bV,ak,dj,bW,C,al int32
var bX,bY,c,bZ,w,p,am,an,b0,ao,ap,b1,P,aq,b2,ar int32
var as,b3,Q,b4,at,b5,au,av,b6,q,aw,b7,b8,b9,R,ca int32
var cb,cc,cd,ce,ax,dk,cf,e,cg,x,r,ay,az,ch,aA,aB int32
var ci,S,aC,cj,aD,aE,ck,T,cl,aF,cm,aG,aH,cn,s,aI int32
var dl,dm,dn,co,cp,cq,cr,do,cs,ct,cu,cv,cw,aJ,cx,dp int32
var dq,cy,dr,ds,cz,dt,cA,aK,aL,du,cB,cC,dv,dw,aM,cD int32
var dx,cE,cF,dy,i,dz int32
var cG,dA,aN,dB,dC,cH,dD,cI,dE,aO,y,j,aP,cJ,aQ,dF int64
var D,aR,aS,aT,cK,aU,dG,E,aV,aW,aX,cL,aY,dH,F,aZ int64
var a0,z,k,a1,cM,a2,dI,G,a3,a4,a5,cN,a6,dJ,H,a7 int64
var a8,a9,cO,ba,dK,I,bb,bc,t,cP,cQ,dL,dM,cR,cS,dN int64
var cT,cU,dO,bd,cV,dP,cW,dQ,cX,A,l,be,cY,bf,dR,J int64
var bg,bh,bi,cZ,bj,dS,K,bk,bl,bm,c0,bn,dT,L,bo,bp int64
var c1,dU,c2,dV,bq int64
u=0
c3=m.G0
f=c3-32
m.G0=f
*_i64(a,uint32(f)+16)=10
br= *_i32(a,uint32(l0)+28)
if uint32(br-3)<=4294967293{goto A
}
bt=1
B=l0+48
c5=Fn2785(m,B,f+28,bt,0)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if c5==0{goto B
}
if br==1{goto C
}
U=l0- -64
dd=int32(*_u8(a,uint32(l0)+72))
if dd==4{goto D
}
bz=2
de=Fn11526(m,U,f+16,bz)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if de!=0{goto E
}
V=9
W=bz
X=U
q:bA=0
Fn11503(m,V,W,bA,bA,X)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
F:m.G0=f+32
return
g:bB= *_i32(a,uint32(f)+28)
bC=base.I32_wrap_i64(aN)
dh=m.G0
b=dh-2576
m.G0=b
dB= *_i64(a,uint32(bB)+8)
*_i64(a,uint32(b)+2536)=dB
dC= *_i64(a,uint32(bB))
*_i64(a,uint32(b)+2528)=dC
bD=0
*_i32(a,uint32(b)+2536)=bD
bE=b+2528
bF= *_i32(a,uint32(bE))
if bF==bD{goto G
}
bG=bF-1
bH=bG*28
di= *_i32(a,uint32(bE)+12)
bI= *_i32(a,uint32(di+bG<<2))
if bI!=0{goto H
}
bJ=bH
I:bK=bJ
J:g= *_i32(a,uint32(b)+2528)
if bK<=32{goto K
}
if g<=0{i=u
goto c
}
ak= *_i32(a,uint32(b)+2540)
dj= *_i32(a,uint32(ak))
if dj&1==0{i=u
goto c
}
if uint32(g)<20{goto L
}
bW=2000
M:C=3
N:al=C
bX=C
bY=1
r:c=al+1
if uint32(c)<2{goto h
}
bZ=1
if base.B2i32(c&bZ==0)&base.B2i32(c!=2)!=0{goto h
}
if c==2{q=bZ
goto d
}
w=c-1
z=base.I64_extend_i32_u(w)
k=base.I64_extend_i32_u(c)
p=base.I32_ctz(w)
am=int32(uint32(w)>>(uint(p)%32))
a1=1
an=am
cM=2
O:a2=base.I64_rem_u_s(cM,k)
if an&1!=0{goto P
}
G=a1
Q:b0=int32(uint32(an)>>1)
if b0!=0{a1=G
an=b0
cM=a2*a2
goto O
}
ao=base.B2i32(w==base.I32_wrap_i64(G))|base.B2i32(G==1)
if uint32(p)<2{P=ao
goto i
}
if ao!=0{P=ao
goto i
}
a3=G
ap=2
R:a4=base.I64_rem_u_s(a3*a3,k)
b1=base.B2i32(a4==z)
if uint32(p)<=uint32(ap){P=b1
goto i
}
if a4!=z{a3=a4
ap=ap+1
goto R
}
P=b1
i:if P==0{goto h
}
if c==7{goto S
}
a5=1
aq=am
cN=7
T:a6=base.I64_rem_u_s(cN,k)
if aq&1!=0{goto U
}
H=a5
V:b2=int32(uint32(aq)>>1)
if b2!=0{a5=H
aq=b2
cN=a6*a6
goto T
}
ar=base.B2i32(w==base.I32_wrap_i64(H))|base.B2i32(H==1)
if uint32(p)<2{Q=ar
goto j
}
if ar!=0{Q=ar
goto j
}
a7=H
as=2
W:a8=base.I64_rem_u_s(a7*a7,k)
b3=base.B2i32(a8==z)
if uint32(p)<=uint32(as){Q=b3
goto j
}
if a8!=z{a7=a8
as=as+1
goto W
}
Q=b3
j:b4=0
if Q==b4{q=b4
goto d
}
if c==61{goto X
}
a9=1
cO=61
at=am
Y:ba=base.I64_rem_u_s(cO,k)
if at&1!=0{goto Z
}
I=a9
aa:b5=int32(uint32(at)>>1)
if b5!=0{a9=I
cO=ba*ba
at=b5
goto Y
}
au=base.B2i32(w==base.I32_wrap_i64(I))|base.B2i32(I==1)
if uint32(p)<2{q=au
goto d
}
if au!=0{q=au
goto d
}
av=2
bb=I
ab:bc=base.I64_rem_u_s(bb*bb,k)
b6=base.B2i32(bc==z)
if uint32(p)<=uint32(av){q=b6
goto d
}
if bc!=z{av=av+1
bb=bc
goto ab
}
q=b6
d:aw=q
s:if aw==0{al=c
goto r
}
b7=bX*bY
t=base.I64_extend_i32_u(b7)
b8=base.B2i32(uint32(bW)<=uint32(c))
if b8==0{goto ac
}
ad:cP=0
if g!=1{goto ae
}
ce=g
cV=cP
af:dP=int64(*_u32(a,uint32(ak+ce<<2-4)))
cW=dP|cV<<28
dQ=base.I64_div_u_s(cW,t)
cX=cW-dQ&4294967295*t
ag:if uint32(C)<uint32(c){goto ah
}
ai:if b8==0{C=c
goto N
}
dl=Fn14197(m,b+2528)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if dl==0{i=u
goto c
}
dn= *_i32(a,uint32(b)+2536)
if dn==1{goto t
}
co=b+2528
cp= *_i32(a,uint32(co))
if cp==0{goto aj
}
cq=cp-1
cr=cq*28
do= *_i32(a,uint32(co)+12)
cs= *_i32(a,uint32(do+cq<<2))
if cs!=0{goto ak
}
ct=cr
al:cu=ct
am:if 64<cu{goto t
}
cv=2
cw= *_i32(a,uint32(b)+2528)
if cw<=0{i=cv
goto c
}
aJ= *_i32(a,uint32(b)+2540)
c1=int64(*_u32(a,uint32(aJ)))
cx=cw-1
if cx==0{bq=c1
goto u
}
dU=int64(*_u32(a,uint32(aJ)+4))
c2=dU<<28|c1
if cx==1{bq=c2
goto u
}
dV=int64(*_u32(a,uint32(aJ)+8))
bq=dV<<56|c2
u:if uint64(bq)<2462906046218232{i=cv
goto c
}
t:if bC<25{i=1
goto c
}
Fn14198(m,b+16,5489)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
Fn14199(m,b+16,b+2528)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
cy=Fn31610(m,b,8)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if cy!=0{goto an
}
cz=24
v:Fn14200(m,b,b+16,b+2528)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
cA=0
*_i32(a,uint32(b)+2572)=cA
*_i64(a,uint32(b)+2564)=1
*_i32(a,uint32(b)+2556)=cA
*_i64(a,uint32(b)+2548)=12884901889
*_i32(a,uint32(b)+2560)=b+2564
aK=b+2548
aL= *_i32(a,uint32(b)+8)
du= *_i32(a,uint32(aK)+8)
if aL!=du{goto ao
}
if aL==1{goto ap
}
dw=Fn31599(m,b,aK)
a=m.M
aM=dw
w:if aM<=0{goto v
}
cD=Fn14201(m,b+2528,b)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
cE=cz+1
if cD!=0{goto aq
}
cF=0
ar:if cF!=0{cz=cE
goto v
}
Fn31597(m,b)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
i=cD
c:m.G0=b+2576
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(i)
goto F
E:dA= *_i64(a,uint32(f)+16)
aN=dA
goto g
A:bs=1
Fn11502(m,bs,2)
a=m.M
c4=m.ExcPending
if c4==0{V=bs
W=u
X=u
goto q
}
a:return
B:c7= *(*int32)(unsafe.Add(a,_consts[39]))
if c7==0{goto as
}
at:V=1
W=bt
X=B
goto q
as:bu=int32(*_u8(a,uint32(B)+8))
if bu==10{goto au
}
bw=B
bx=bu
av:switch bx&255-2{case 0:goto aw
case 1:goto ax
case 2:goto ay
case 3:goto az
case 4:goto aA
case 5:goto aB
case 6:goto aC
case 7:goto aD
case 8,9,13,15:goto aE
case 10:goto aF
case 11:goto aG
case 12:goto aH
case 14:goto aI
case 16:goto aJ
case 17:goto aK
default:by=8793884
}
aL:d=by
b: *_i32(a,uint32(f))=d
Fn11510(m,1,8752155,f)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
goto at
aJ:by=8787396
goto aL
ax:d=8879606
goto b
aw:d=8905609
goto b
aE:base.Wasm_trap_unreachable()
for{}
aK:d=8524527
goto b
aI:d=9023364
goto b
aH:d=9017202
goto b
aB:d=8423666
goto b
aG:d=8952703
goto b
aF:d=8952984
goto b
aD:d=8987399
goto b
aA:d=8850815
goto b
az:d=8524692
goto b
ay:d=8482294
goto b
aC:c9= *_i32(a,uint32(bw))
da= *_i32(a,uint32(c9)+16)
db= *_i32(a,uint32(da)+4)
d=db+20
goto b
au:bv= *_i32(a,uint32(B))
c8=int32(*_u8(a,uint32(bv)+16))
bw=bv+8
bx=c8
goto av
C:aN=10
goto g
D:cG= *_i64(a,uint32(U))
*_i64(a,uint32(f)+16)=cG
aN=cG
goto g
G:bK=0
goto J
H:bJ=bH-base.I32_clz(bI)+32
goto I
aM:Fn14149(m,9722699)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
K:bL=0
if bL<g{goto aN
}
h=0
aO:if uint32(h)<2{goto k
}
bN=1
if base.B2i32(h&bN==0)&base.B2i32(h!=2)!=0{goto k
}
if h==2{o=bN
goto e
}
v=h-1
y=base.I64_extend_i32_u(v)
j=base.I64_extend_i32_u(h)
n=base.I32_ctz(v)
Z=int32(uint32(v)>>(uint(n)%32))
aP=1
aa=Z
cJ=2
aP:aQ=base.I64_rem_u_s(cJ,j)
if aa&1!=0{goto aQ
}
D=aP
aR:bO=int32(uint32(aa)>>1)
if bO!=0{aP=D
aa=bO
cJ=aQ*aQ
goto aP
}
ab=base.B2i32(v==base.I32_wrap_i64(D))|base.B2i32(D==1)
if uint32(n)<2{N=ab
goto l
}
if ab!=0{N=ab
goto l
}
aR=D
ac=2
aS:aS=base.I64_rem_u_s(aR*aR,j)
bP=base.B2i32(aS==y)
if uint32(n)<=uint32(ac){N=bP
goto l
}
if aS!=y{aR=aS
ac=ac+1
goto aS
}
N=bP
l:if N==0{goto k
}
if h==7{goto aT
}
aT=1
ad=Z
cK=7
aU:aU=base.I64_rem_u_s(cK,j)
if ad&1!=0{goto aV
}
E=aT
aW:bQ=int32(uint32(ad)>>1)
if bQ!=0{aT=E
ad=bQ
cK=aU*aU
goto aU
}
ae=base.B2i32(v==base.I32_wrap_i64(E))|base.B2i32(E==1)
if uint32(n)<2{O=ae
goto m
}
if ae!=0{O=ae
goto m
}
aV=E
af=2
aX:aW=base.I64_rem_u_s(aV*aV,j)
bR=base.B2i32(aW==y)
if uint32(n)<=uint32(af){O=bR
goto m
}
if aW!=y{aV=aW
af=af+1
goto aX
}
O=bR
m:bS=0
if O==bS{o=bS
goto e
}
if h==61{goto aY
}
aX=1
cL=61
ag=Z
aZ:aY=base.I64_rem_u_s(cL,j)
if ag&1!=0{goto a0
}
F=aX
a1:bT=int32(uint32(ag)>>1)
if bT!=0{aX=F
cL=aY*aY
ag=bT
goto aZ
}
ah=base.B2i32(v==base.I32_wrap_i64(F))|base.B2i32(F==1)
if uint32(n)<2{o=ah
goto e
}
if ah!=0{o=ah
goto e
}
ai=2
aZ=F
a2:a0=base.I64_rem_u_s(aZ*aZ,j)
bU=base.B2i32(a0==y)
if uint32(n)<=uint32(ai){o=bU
goto e
}
if a0!=y{ai=ai+1
aZ=a0
goto a2
}
o=bU
e:aj=o
x:if aj!=0{goto a3
}
bV=bL
a4:i=bV
goto c
aN:Y= *_i32(a,uint32(b)+2540)
cH=int64(*_u32(a,uint32(Y)))
bM=g-1
if bM==0{aO=cH
goto y
}
dD=int64(*_u32(a,uint32(Y)+4))
cI=dD<<28|cH
if bM==1{aO=cI
goto y
}
dE=int64(*_u32(a,uint32(Y)+8))
aO=dE<<56|cI
y:h=base.I32_wrap_i64(aO)
goto aO
k:o=0
goto e
aQ:dF=base.I64_rem_u_s(aP*aQ,j)
D=dF
goto aR
aT:aj=1
goto x
aV:dG=base.I64_rem_u_s(aT*aU,j)
E=dG
goto aW
aY:aj=1
goto x
a0:dH=base.I64_rem_u_s(aX*aY,j)
F=dH
goto a1
a3:bV=2
goto a4
L:bW=200
goto M
h:q=0
goto d
P:dI=base.I64_rem_u_s(a1*a2,k)
G=dI
goto Q
S:aw=1
goto s
U:dJ=base.I64_rem_u_s(a5*a6,k)
H=dJ
goto V
X:aw=1
goto s
Z:dK=base.I64_rem_u_s(a9*ba,k)
I=dK
goto aa
ac:if uint64(t*base.I64_extend_i32_u(c))<268435456{al=c
bX=c
bY=b7
goto r
}
goto ad
ae:b9=g
cQ=cP
R=g<<2+ak-8
ca=g&2147483646
a5:dL=int64(*_u32(a,uint32(R)))
dM=int64(*_u32(a,uint32(R+4)))
cR=28
cS=dM|cQ<<(uint(cR)%64)
dN=base.I64_div_u_s(cS,t)
cT=4294967295
cU=dL|(cS-dN&cT*t)<<(uint(cR)%64)
dO=base.I64_div_u_s(cU,t)
bd=cU-dO&cT*t
cb=2
cc=b9-cb
cd=ca-cb
if cd!=0{b9=cc
cQ=bd
R=R-8
ca=cd
goto a5
}
if g&1==0{cX=bd
goto ag
}
ce=cc
cV=bd
goto af
ah:ax=C
a6:dk=base.I32_rem_u_s(base.I32_wrap_i64(cX),ax)
if dk==0{i=u
goto c
}
cf=ax
a7:e=cf+1
if uint32(e)<2{goto n
}
cg=1
if base.B2i32(e&cg==0)&base.B2i32(e!=2)!=0{goto n
}
if e==2{s=cg
goto f
}
x=e-1
A=base.I64_extend_i32_u(x)
l=base.I64_extend_i32_u(e)
r=base.I32_ctz(x)
ay=int32(uint32(x)>>(uint(r)%32))
be=1
az=ay
cY=2
a8:bf=base.I64_rem_u_s(cY,l)
if az&1!=0{goto a9
}
J=be
ba:ch=int32(uint32(az)>>1)
if ch!=0{be=J
az=ch
cY=bf*bf
goto a8
}
aA=base.B2i32(x==base.I32_wrap_i64(J))|base.B2i32(J==1)
if uint32(r)<2{S=aA
goto o
}
if aA!=0{S=aA
goto o
}
bg=J
aB=2
bb:bh=base.I64_rem_u_s(bg*bg,l)
ci=base.B2i32(bh==A)
if uint32(r)<=uint32(aB){S=ci
goto o
}
if bh!=A{bg=bh
aB=aB+1
goto bb
}
S=ci
o:if S==0{goto n
}
if e==7{goto bc
}
bi=1
aC=ay
cZ=7
bd:bj=base.I64_rem_u_s(cZ,l)
if aC&1!=0{goto be
}
K=bi
bf:cj=int32(uint32(aC)>>1)
if cj!=0{bi=K
aC=cj
cZ=bj*bj
goto bd
}
aD=base.B2i32(x==base.I32_wrap_i64(K))|base.B2i32(K==1)
if uint32(r)<2{T=aD
goto p
}
if aD!=0{T=aD
goto p
}
bk=K
aE=2
bg:bl=base.I64_rem_u_s(bk*bk,l)
ck=base.B2i32(bl==A)
if uint32(r)<=uint32(aE){T=ck
goto p
}
if bl!=A{bk=bl
aE=aE+1
goto bg
}
T=ck
p:cl=0
if T==cl{s=cl
goto f
}
if e==61{goto bh
}
bm=1
c0=61
aF=ay
bi:bn=base.I64_rem_u_s(c0,l)
if aF&1!=0{goto bj
}
L=bm
bk:cm=int32(uint32(aF)>>1)
if cm!=0{bm=L
c0=bn*bn
aF=cm
goto bi
}
aG=base.B2i32(x==base.I32_wrap_i64(L))|base.B2i32(L==1)
if uint32(r)<2{s=aG
goto f
}
if aG!=0{s=aG
goto f
}
aH=2
bo=L
bl:bp=base.I64_rem_u_s(bo*bo,l)
cn=base.B2i32(bp==A)
if uint32(r)<=uint32(aH){s=cn
goto f
}
if bp!=A{aH=aH+1
bo=bp
goto bl
}
s=cn
f:aI=s
z:if aI==0{cf=e
goto a7
}
if uint32(e)<uint32(c){ax=e
goto a6
}
goto ai
n:s=0
goto f
a9:dR=base.I64_rem_u_s(be*bf,l)
J=dR
goto ba
bc:aI=1
goto z
be:dS=base.I64_rem_u_s(bi*bj,l)
K=dS
goto bf
bh:aI=1
goto z
bj:dT=base.I64_rem_u_s(bm*bn,l)
L=dT
goto bk
aj:cu=0
goto am
ak:ct=cr-base.I32_clz(cs)+32
goto al
an:if cy== -2{goto aM
}
Fn14151(m)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ao:cB=1
if aL==cB{goto bm
}
cC=cB
bn:aM=cC
goto w
bm:cC= -1
goto bn
ap:dv=Fn31599(m,aK,b)
a=m.M
aM=dv
goto w
aq:cF=base.B2i32(cE<bC)
goto ar
}
func Fn3137(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,e,b,Z,aa,ab,ac,w,ad,ae,af,t,h,ag,x,ah int32
var y,ai,aj,ak,c,al,d,am,i,z,an,f,n,A,o,ao int32
var ap,p,B,C,D,E,aq,ar,as,at,au,av,aw,ax,ay,F int32
var az,aA,G,aB,aC,H,I,aD,aE,aF,aG,J,K,aH,aI,aJ int32
var aK,aL,aM,u,L,aN,aO,aP,v,aQ,j,N,aR,g,O,q int32
var r,aS,aT,s,P,Q,R,S,aU,T,aV,aW,aX,aY,aZ,a0 int32
var U,a1,a2,V,a3,a4,l,a5,a6,a7,a8 int32
var a9,W,ba,X,bb,Y int64
_,_,_,_,_,_=au,aw,aD,aF,aW,aY
k=0
e=m.G0
b=e+ -64
m.G0=b
*_i32(a,uint32(b)+52)=k
*_i64(a,uint32(b)+40)=0
*_i32(a,uint32(b)+36)=k
Fn3096(m,k)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l1)+28)
ab=int32(*_u8(a,uint32(l1)+24))
ac= *(*int32)(unsafe.Add(a,_consts[40]))
*_i32(a,uint32(b)+4)=ac
*_i32(a,uint32(b))=e+ -28
*_i32(a,uint32(b)+8)=e+ -12
*_i32(a,uint32(b)+12)=e+ -24
if ab==8{goto g
}
w=0
h:ad=Fn11539(m,aa,w,8784370,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad== -1{goto b
}
af= *_i32(a,uint32(b)+36)
t= *_i32(a,uint32(af))
h=t-16
Fn3096(m,h)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
x=t-8
ah= *_i32(a,uint32(x))
if ah==0{goto i
}
aj= *_i32(a,uint32(b)+52)
ak= *_i32(a,uint32(aj))
c=Fn13279(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d=t-12
am=m.G0
i=am-16
m.G0=i
z= *_i32(a,uint32(c)+20)
if z==0{goto c
}
an= *_i32(a,uint32(c)+16)
f=an
n=z-1
A=k
o=k
j:ao=int32(*_u8(a,uint32(c)+8))
if ao&4!=0{goto k
}
ap= *_i32(a,uint32(f)+24)
a9= *_i64(a,uint32(f)+16)
p=ap
B=o
W=a9
C=f+32
l:D=int32(*_u8(a,uint32(f)+8))
if D!=0{goto m
}
if n==0{goto c
}
n:f=C
n=n-1
A=p
o=B
goto j
a:return
b:m.G0=b- -64
return
g:w=l1+16
goto h
i:y=0
Fn13876(m,y,9022530,y)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
c:m.G0=i+16
F= *_i32(a,uint32(d))
if 0<F{goto o
}
G=F
p: *(*int32)(unsafe.Add(a,_consts[41]))=G
aB= *_i32(a,uint32(d))
if 0<aB{goto q
}
H=e+ -8
if H!=0{goto r
}
I=27981276
s: *_i64(a,uint32(I))=0
aD=27981256
ba= *(*int64)(unsafe.Add(a,_consts[42]))
aE= *_i32(a,uint32(x))
*(*int32)(unsafe.Add(a,_consts[42]))=aE
aF=27981268
aG= *(*int32)(unsafe.Add(a,_consts[43]))
X= *_i64(a,uint32(b)+40)
if X==1{goto t
}
J=2316
u:if X==2{goto v
}
K=J
w: *(*int32)(unsafe.Add(a,_consts[43]))=K
*(*int32)(unsafe.Add(a,_consts[44]))=e+ -8
Fn13340(m,c,309,2317,base.B2i32(l0!=0))
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[43]))=aG
*(*int64)(unsafe.Add(a,_consts[42]))=ba
aI= *(*int32)(unsafe.Add(a,_consts[39]))
if aI!=0{goto x
}
aL= *_i32(a,uint32(b)+60)
if 0<aL{goto y
}
Fn3096(m,e+-8)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
v=0
aQ=m.G0
j=aQ-16
m.G0=j
N= *_i32(a,uint32(c)+20)
if N==v{goto d
}
aR= *_i32(a,uint32(c)+16)
g=aR
O=v
q=v
r=N-1
z:aS=int32(*_u8(a,uint32(c)+8))
if aS&4!=0{goto A
}
aT= *_i32(a,uint32(g)+24)
bb= *_i64(a,uint32(g)+16)
s=aT
P=q
Y=bb
Q=g+32
B:R=int32(*_u8(a,uint32(g)+8))
if R!=0{goto C
}
if r==0{goto d
}
D:g=Q
O=s
q=P
r=r-1
goto z
k:p=A
B=o+1
W=base.I64_extend_i32_u(o)
C=f+16
goto l
m:if D!=6{goto e
}
E= *_i32(a,uint32(f))
aq= *_i32(a,uint32(E)+16)
ar=Fn3089(m,E+20,aq,d)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(d))
if 0<at{goto e
}
*_i32(a,uint32(i)+8)=262
*_i32(a,uint32(i))=ar
if p!=0{goto E
}
aw=Fn13303(m,c,W,i)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
e:ay= *_i32(a,uint32(d))
if 0<ay{goto c
}
if n!=0{goto n
}
goto c
E:au=Fn13286(m,c,p,i)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto e
o:Fn13315(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(d))
G=aA
goto p
q:Fn3104(m,h,9383142)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(l2)+8)=2
goto b
r:I=H
goto s
t:J=2315
goto u
v:K=2314
goto w
x:Fn13315(m,c)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn3096(m,e+-8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
y:Fn13315(m,c)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
u= *_i32(a,uint32(b)+60)
L= *_i32(a,uint32(b)+56)
if L!=0{goto F
}
if h!=0{goto G
}
H: *(*int32)(unsafe.Add(a,_consts[41]))=u
I:Fn3096(m,e+-8)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(l2)+8)=2
goto b
F:Fn3102(m,h,u,L+20)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto I
G: *_i32(a,uint32(h)+4)=u
goto H
d:m.G0=j+16
U= *_i32(a,uint32(d))
if 0<U{goto J
}
V=U
K: *(*int32)(unsafe.Add(a,_consts[41]))=V
a3= *_i32(a,uint32(d))
if 0<a3{goto L
}
l= *_i32(a,uint32(b)+52)
a5= *_i32(a,uint32(l))
a6= *_i32(a,uint32(l)+4)
a7= *_i32(a,uint32(l)+8)
*_i32(a,uint32(b)+24)=a7
*_i32(a,uint32(l)+8)=775
*_i32(a,uint32(b)+20)=a6
*_i32(a,uint32(b)+16)=a5
*_i32(a,uint32(l))=c
Fn13803(m,e+-48)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(l2)+8)=3
goto b
A:s=O
P=q+1
Y=base.I64_extend_i32_u(q)
Q=g+16
goto B
C:if R!=6{goto f
}
S= *_i32(a,uint32(g))
aU= *_i32(a,uint32(S)+16)
T=Fn3090(m,S+20,int32(uint32(aU)>>1),d)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if T==0{goto f
}
*_i32(a,uint32(j)+8)=262
*_i32(a,uint32(j))=T
if s!=0{goto M
}
aY=Fn13303(m,c,Y,j)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
f:a0= *_i32(a,uint32(d))
if 0<a0{goto d
}
if r!=0{goto D
}
goto d
M:aW=Fn13286(m,c,s,j)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto f
J:Fn13315(m,c)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(d))
V=a2
goto K
L:Fn3104(m,h,9370722)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(l2)+8)=2
goto b
}
func Fn4892(m*base.Module,l0 int32,l1 int64){a:=m.M
var b,d,F,e,aZ,f,a0,a1,G,a2,H,I,J,K,a3,L int32
var g,N,h,a4,i,a5,a6,O,a7,P,Q,R,S,a8,T,a9 int32
var j,U,k,ba,l,bb,bc,V,bd,W,X,Y,Z,be,n,aa int32
var o,bf,p,bg,bh,ab,bi,ac,ad,ae,af,bj,q,ag,r,bk int32
var s,bl,bm,ah,bn,ai,aj,ak,t,al,u,bo,v,bp,bq,am int32
var br,an,ao,ap,aq,bs,ar,bt,w,as,x,bu,y,bv,bw,at int32
var bx,au,av,aw,ax,by,ay,z,az,A,bz,B,bA,bB,aA,bC int32
var aB,aC,aD,aE,bD,C,aF,D,bE,E,bF,bG,aG,bH,aH,aI int32
var aJ,aK,bI,c,bJ int32
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY int64
_,_,_,_,_,_,_,_,_=a0,a5,bb,bg,bl,bp,bv,bA,bF
b=base.I32_wrap_i64(l1)
if l1<= -33{goto c
}
if l1<=127{goto d
}
if uint64(l1)<=65535{goto e
}
if uint64(l1)<=4294967295{goto f
}
aS=56
aT=65280
aU=40
aV=16711680
aW=24
aX=4278190080
aY=8
C= *_i32(a,uint32(l0))
if C==0{goto g
}
aF= *_i32(a,uint32(C)+16)
D=aF+9
bE= *_i32(a,uint32(l0)+4)
if uint32(D)<uint32(bE){aH=C
aI=aF
aJ=D
goto h
}
E=D
i:bF=Fn13743(m,l0,E,0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
aG= *_i32(a,uint32(l0))
bH= *_i32(a,uint32(aG)+16)
aH=aG
aI=bH
aJ=E
h:aK=aH+aI
*_i64(a,uint32(aK)+21)=l1<<(uint(aS)%64)|l1&aT<<(uint(aU)%64)|(l1&aV<<(uint(aW)%64)|l1&aX<<(uint(aY)%64))|(int64(uint64(l1)>>(uint(aY)%64))&aX|int64(uint64(l1)>>(uint(aW)%64))&aV|(int64(uint64(l1)>>(uint(aU)%64))&aT|int64(uint64(l1)>>(uint(aS)%64))))
bI=207
*_u8(a,uint32(aK)+20)=uint8(bI)
c=aJ
b:bJ= *_i32(a,uint32(l0))
*_i32(a,uint32(bJ)+16)=c
return
c:if uint64(l1)<=18446744073709518847{goto j
}
if uint64(l1)<=18446744073709551487{goto k
}
n= *_i32(a,uint32(l0))
if n==0{goto l
}
aa= *_i32(a,uint32(n)+16)
o=aa+2
bf= *_i32(a,uint32(l0)+4)
if uint32(o)<uint32(bf){ac=n
ad=o
ae=aa
goto m
}
p=o
n:bg=Fn13743(m,l0,p,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
ab= *_i32(a,uint32(l0))
bi= *_i32(a,uint32(ab)+16)
ac=ab
ad=p
ae=bi
m:af=ac+ae
*_u8(a,uint32(af)+21)=uint8(b)
bj=208
*_u8(a,uint32(af)+20)=uint8(bj)
c=ad
goto b
j:if uint64(l1)<=18446744071562067967{goto o
}
L=8
g= *_i32(a,uint32(l0))
if g==0{goto p
}
N= *_i32(a,uint32(g)+16)
h=N+5
a4= *_i32(a,uint32(l0)+4)
if uint32(h)<uint32(a4){P=g
Q=N
R=h
goto q
}
i=h
r:a5=Fn13743(m,l0,i,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
O= *_i32(a,uint32(l0))
a7= *_i32(a,uint32(O)+16)
P=O
Q=a7
R=i
q:S=P+Q
*_i32(a,uint32(S)+21)=int32(uint32((b^base.I32_rotr(b,int32(16)))&-16711936)>>(uint(L)%32))^base.I32_rotr(b,L)
a8=210
*_u8(a,uint32(S)+20)=uint8(a8)
c=R
goto b
o:aL=56
aM=65280
aN=40
aO=16711680
aP=24
aQ=4278190080
aR=8
d= *_i32(a,uint32(l0))
if d==0{goto s
}
F= *_i32(a,uint32(d)+16)
e=F+9
aZ= *_i32(a,uint32(l0)+4)
if uint32(e)<uint32(aZ){H=d
I=F
J=e
goto t
}
f=e
u:a0=Fn13743(m,l0,f,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
G= *_i32(a,uint32(l0))
a2= *_i32(a,uint32(G)+16)
H=G
I=a2
J=f
t:K=H+I
*_i64(a,uint32(K)+21)=l1<<(uint(aL)%64)|l1&aM<<(uint(aN)%64)|(l1&aO<<(uint(aP)%64)|l1&aQ<<(uint(aR)%64))|(int64(uint64(l1)>>(uint(aR)%64))&aQ|int64(uint64(l1)>>(uint(aP)%64))&aO|(int64(uint64(l1)>>(uint(aN)%64))&aM|int64(uint64(l1)>>(uint(aL)%64))))
a3=211
*_u8(a,uint32(K)+20)=uint8(a3)
c=J
goto b
s:f=9
goto u
a:return
p:i=5
goto r
k:T=8
a9=b<<(uint(T)%32)|int32(uint32(b&65280)>>(uint(T)%32))
j= *_i32(a,uint32(l0))
if j==0{goto v
}
U= *_i32(a,uint32(j)+16)
k=U+3
ba= *_i32(a,uint32(l0)+4)
if uint32(k)<uint32(ba){W=j
X=U
Y=k
goto w
}
l=k
x:bb=Fn13743(m,l0,l,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
V= *_i32(a,uint32(l0))
bd= *_i32(a,uint32(V)+16)
W=V
X=bd
Y=l
w:Z=W+X
*_u16(a,uint32(Z)+21)=uint16(a9)
be=209
*_u8(a,uint32(Z)+20)=uint8(be)
c=Y
goto b
v:l=3
goto x
l:p=2
goto n
d:q= *_i32(a,uint32(l0))
if q==0{goto y
}
ag= *_i32(a,uint32(q)+16)
r=ag+1
bk= *_i32(a,uint32(l0)+4)
if uint32(r)<uint32(bk){ai=q
aj=r
ak=ag
goto z
}
s=r
A:bl=Fn13743(m,l0,s,0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
ah= *_i32(a,uint32(l0))
bn= *_i32(a,uint32(ah)+16)
ai=ah
aj=s
ak=bn
z: *_u8(a,uint32(ai+ak)+20)=uint8(b)
c=aj
goto b
y:s=1
goto A
e:if uint64(l1)<=255{goto B
}
ar=8
bt=b<<(uint(ar)%32)|int32(uint32(b&65280)>>(uint(ar)%32))
w= *_i32(a,uint32(l0))
if w==0{goto C
}
as= *_i32(a,uint32(w)+16)
x=as+3
bu= *_i32(a,uint32(l0)+4)
if uint32(x)<uint32(bu){au=w
av=as
aw=x
goto D
}
y=x
E:bv=Fn13743(m,l0,y,0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
at= *_i32(a,uint32(l0))
bx= *_i32(a,uint32(at)+16)
au=at
av=bx
aw=y
D:ax=au+av
*_u16(a,uint32(ax)+21)=uint16(bt)
by=205
*_u8(a,uint32(ax)+20)=uint8(by)
c=aw
goto b
B:t= *_i32(a,uint32(l0))
if t==0{goto F
}
al= *_i32(a,uint32(t)+16)
u=al+2
bo= *_i32(a,uint32(l0)+4)
if uint32(u)<uint32(bo){an=t
ao=u
ap=al
goto G
}
v=u
H:bp=Fn13743(m,l0,v,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
am= *_i32(a,uint32(l0))
br= *_i32(a,uint32(am)+16)
an=am
ao=v
ap=br
G:aq=an+ap
*_u8(a,uint32(aq)+21)=uint8(b)
bs=204
*_u8(a,uint32(aq)+20)=uint8(bs)
c=ao
goto b
F:v=2
goto H
C:y=3
goto E
f:ay=8
z= *_i32(a,uint32(l0))
if z==0{goto I
}
az= *_i32(a,uint32(z)+16)
A=az+5
bz= *_i32(a,uint32(l0)+4)
if uint32(A)<uint32(bz){aB=z
aC=az
aD=A
goto J
}
B=A
K:bA=Fn13743(m,l0,B,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
aA= *_i32(a,uint32(l0))
bC= *_i32(a,uint32(aA)+16)
aB=aA
aC=bC
aD=B
J:aE=aB+aC
*_i32(a,uint32(aE)+21)=int32(uint32((b^base.I32_rotr(b,int32(16)))&-16711936)>>(uint(ay)%32))^base.I32_rotr(b,ay)
bD=206
*_u8(a,uint32(aE)+20)=uint8(bD)
c=aD
goto b
I:B=5
goto K
g:E=9
goto i
}
func Fn5042(m*base.Module,l0 int32,l1 int32){a:=m.M
var P,Q,R,b,i,S,T,U,j,V,W,X,Y,k,Z,aa int32
var l,ab,ac,d,e,ad,ae,af,ag,ah,ai,aj,c,n,ak,al int32
var am,an,o,ao,ap,aq,ar,as,f,p,q,r,s,at,au,av int32
var aw,ax,t,ay,az,aA,aB,aC,u,aD,aE,aF,aG,aH,v,aI int32
var aJ,aK,aL,aM,w,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX int32
var x,aY,aZ,a0,a1,a2,y,a3,a4,a5,a6,a7,z,a8,a9,ba int32
var bb,bc,A,bd,be,bf,bg,bh,bi,B,bj,bk,bl,bm,bn,bo int32
var bp,C,bq,br,bs,bt,bu,bv,D,bw,E,bx,F,by,bz,bA int32
var G,bB,bC,bD,bE,bF,H,bG,bH,bI,bJ,bK,I,bL,bM,bN int32
var bO,bP,J,bQ,bR,bS,bT,bU,bV,bW,bX,K,bY,bZ,b0,b1 int32
var b2,g,b3,b4,L,b5 int32
var h,b6,N,b7,O int64
_=aq
P=m.G0
Q=m.G4
if P-Q<65536{goto h
}
R=m.G0
b=R-96
m.G0=b
i=0
*_i32(a,uint32(b)+88)=i
*_i64(a,uint32(b)+72)=0
S= *_i32(a,uint32(l0)+28)
T=int32(*_u8(a,uint32(l0)+24))
U= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(b)+52)=U
*_i32(a,uint32(b- -64))=b+72
*_i32(a,uint32(b)+48)=b+92
*_i32(a,uint32(b)+56)=b+88
*_i32(a,uint32(b)+60)=b+84
if T==8{goto i
}
j=i
j:V=Fn11539(m,S,j,8784305,b+48)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V== -1{goto b
}
X= *_i32(a,uint32(b)+84)
if X==0{goto k
}
h= *_i64(a,uint32(b)+72)
if h&-9==1{goto c
}
if h&-25==0{goto c
}
aa=int32(*_u8(a,uint32(l0)+24))
if aa==8{goto l
}
l=3
m:Fn11511(m,l,8862523,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b:m.G0=b+96
return
h:base.Wasm_trap_unreachable()
for{}
i:j=l0+16
goto j
a:return
k:Y=int32(*_u8(a,uint32(l0)+24))
if Y==8{goto n
}
k=2
o:Fn11516(m,k)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
n:k=1
goto o
c:ac= *_i32(a,uint32(b)+92)
d= *_i32(a,uint32(ac))
e= *_i32(a,uint32(d-8))
if e==0{goto p
}
ag= *_i32(a,uint32(e)+8)
if uint32(ag)<=1{goto q
}
c= *_i32(a,uint32(e))
n= *_i32(a,uint32(c))
if n==0{goto r
}
an= *_i32(a,uint32(c)+8)
if an!=0{goto s
}
N=h
t:as= *_i32(a,uint32(c))
f= *_i32(a,uint32(as))
p= *_i32(a,uint32(f)+864)
q= *_i32(a,uint32(b)+84)
r= *_i32(a,uint32(b)+88)
if N&8!=0{goto u
}
aT= *_i32(a,uint32(p)+12)
aU=m.T0[aT].(func(*base.Module,int32,int32,int32)int32)(m,f,r,q)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU!=0{goto v
}
bi= *_i32(a,uint32(c))
B= *_i32(a,uint32(bi))
bj= *_i32(a,uint32(B)+864)
bk= *_i32(a,uint32(bj)+132)
bl=m.T0[bk].(func(*base.Module,int32)int32)(m,B)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{goto w
}
b7= *_i64(a,uint32(b)+72)
O=b7& -25
if uint64(O)<=1{goto x
}
y:bz=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if bz&1==0{goto d
}
bA= *_i32(a,uint32(c))
G= *_i32(a,uint32(bA))
bB= *_i32(a,uint32(G)+864)
bC= *_i32(a,uint32(bB)+68)
bD=m.T0[bC].(func(*base.Module,int32)int32)(m,G)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD==0{goto d
}
bF= *_i32(a,uint32(c))
H= *_i32(a,uint32(bF))
bG= *_i32(a,uint32(H)+864)
bH= *_i32(a,uint32(bG)+76)
bI=m.T0[bH].(func(*base.Module,int32)int32)(m,H)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(c))
I= *_i32(a,uint32(bK))
bL= *_i32(a,uint32(I)+864)
bM= *_i32(a,uint32(bL)+68)
bN=m.T0[bM].(func(*base.Module,int32)int32)(m,I)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(c))
J= *_i32(a,uint32(bP))
bQ= *_i32(a,uint32(J)+864)
bR= *_i32(a,uint32(bQ)+72)
bS=m.T0[bR].(func(*base.Module,int32)int32)(m,J)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn5089(m,bI,bN,bS)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
d: *_i32(a,uint32(l1)+8)=2
goto b
l:l=2
goto m
p:ad= *_i32(a,uint32(d)+16)
ae= *_i32(a,uint32(ad)+4)
*_i32(a,uint32(b))=ae
Fn13876(m,0,9048228,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
q:ah= *_i32(a,uint32(d)+16)
ai= *_i32(a,uint32(ah)+4)
*_i32(a,uint32(b)+16)=ai
Fn13876(m,0,9022407,b+16)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
r:ak= *_i32(a,uint32(d)+16)
al= *_i32(a,uint32(ak)+4)
*_i32(a,uint32(b)+32)=al
Fn13876(m,0,9022407,b+32)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
s:o= *_i32(a,uint32(n))
ao= *_i32(a,uint32(o)+864)
ap= *_i32(a,uint32(ao)+140)
aq=m.T0[ap].(func(*base.Module,int32,int32)int32)(m,o,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(c)+8)=0
b6= *_i64(a,uint32(b)+72)
N=b6
goto t
u:s=0
at= *_i32(a,uint32(p)+16)
au=m.T0[at].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,r,q,s,s)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{aS= *_i32(a,uint32(b)+72)
*_i32(a,uint32(c)+16)=aS& -9
*_i32(a,uint32(l1)+8)=3
goto b
}
aw=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if aw&1==0{goto e
}
ax= *_i32(a,uint32(c))
t= *_i32(a,uint32(ax))
ay= *_i32(a,uint32(t)+864)
az= *_i32(a,uint32(ay)+68)
aA=m.T0[az].(func(*base.Module,int32)int32)(m,t)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{goto e
}
aC= *_i32(a,uint32(c))
u= *_i32(a,uint32(aC))
aD= *_i32(a,uint32(u)+864)
aE= *_i32(a,uint32(aD)+76)
aF=m.T0[aE].(func(*base.Module,int32)int32)(m,u)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(c))
v= *_i32(a,uint32(aH))
aI= *_i32(a,uint32(v)+864)
aJ= *_i32(a,uint32(aI)+68)
aK=m.T0[aJ].(func(*base.Module,int32)int32)(m,v)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(c))
w= *_i32(a,uint32(aM))
aN= *_i32(a,uint32(w)+864)
aO= *_i32(a,uint32(aN)+72)
aP=m.T0[aO].(func(*base.Module,int32)int32)(m,w)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn5089(m,aF,aK,aP)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=2
goto b
v:aW=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if aW&1==0{goto f
}
aX= *_i32(a,uint32(c))
x= *_i32(a,uint32(aX))
aY= *_i32(a,uint32(x)+864)
aZ= *_i32(a,uint32(aY)+68)
a0=m.T0[aZ].(func(*base.Module,int32)int32)(m,x)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{goto f
}
a2= *_i32(a,uint32(c))
y= *_i32(a,uint32(a2))
a3= *_i32(a,uint32(y)+864)
a4= *_i32(a,uint32(a3)+76)
a5=m.T0[a4].(func(*base.Module,int32)int32)(m,y)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(c))
z= *_i32(a,uint32(a7))
a8= *_i32(a,uint32(z)+864)
a9= *_i32(a,uint32(a8)+68)
ba=m.T0[a9].(func(*base.Module,int32)int32)(m,z)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(c))
A= *_i32(a,uint32(bc))
bd= *_i32(a,uint32(A)+864)
be= *_i32(a,uint32(bd)+72)
bf=m.T0[be].(func(*base.Module,int32)int32)(m,A)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn5089(m,a5,ba,bf)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=2
goto b
w:bn=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if bn&4!=0{goto z
}
A: *_i32(a,uint32(l1)+8)=3
goto b
z:bo= *_i32(a,uint32(b)+88)
bp= *_i32(a,uint32(c))
C= *_i32(a,uint32(bp))
bq= *_i32(a,uint32(C)+864)
br= *_i32(a,uint32(bq)+136)
bs=m.T0[br].(func(*base.Module,int32)int32)(m,C)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn5090(m,bo,bs)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto A
B:bV=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if bV&4!=0{goto C
}
g:g=Fn11470(m,1,12)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*_i32(a,uint32(g)+8)=2
*_i32(a,uint32(g))=F
b4= *(*int32)(unsafe.Add(a,_consts[47]))
L=Fn5112(m,b4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=L
*_i32(a,uint32(L-8))=g
goto b
x:bv= *_i32(a,uint32(c))
D= *_i32(a,uint32(bv))
bw= *_i32(a,uint32(D)+864)
if base.I32_wrap_i64(O)==1{goto D
}
E=28
E:bx= *_i32(a,uint32(bw+E))
F=m.T0[bx].(func(*base.Module,int32)int32)(m,D)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if F!=0{goto B
}
goto y
D:E=24
goto E
C:bW= *_i32(a,uint32(b)+88)
bX= *_i32(a,uint32(c))
K= *_i32(a,uint32(bX))
bY= *_i32(a,uint32(K)+864)
bZ= *_i32(a,uint32(bY)+136)
b0=m.T0[bZ].(func(*base.Module,int32)int32)(m,K)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
Fn5090(m,bW,b0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
goto g
goto g
}
func Fn5431(m*base.Module,l0 int32)int32{c:=m.M
var d,e,Q,an,R,s,i,ao,t,u,S,v,T,ap,U,w int32
var aq,j,x,k,ar,y,h,V,z,W,X,A,l,as,B,C int32
var D,E,F,f,at,Y,Z,aa,n,au,G,H,I,J,g,ab int32
var av,ac,ad,ae,o,aw,ax,af,K,p,ay,L,az,ag,N,ah int32
var O,q,aA,ai,r,aB,P,aj,ak,al,a,b,am int32
d= *(*int32)(unsafe.Add(c,uint32(l0)+4))
*(*int32)(unsafe.Add(c,uint32(l0)+8))=d
e= *(*int32)(unsafe.Add(c,uint32(l0)+12))
Q=e-d
if Q<=1{goto e
}
f:an=int32(*(*uint8)(unsafe.Add(c,uint32(d))))
switch an{case 0:goto b
default:case 34:goto g
case 39:goto h
case 45:goto i
case 47:goto j
case 58:goto k
case 63:goto l
}
R=6
s=d+1
if uint32(e)<=uint32(s){a=s
b=R
goto a
}
i=s
m:ao=int32(*(*uint8)(unsafe.Add(c,uint32(i))))
switch ao{case 0,34,39,45,47,58,63:goto n
default:}
t=i+1
if uint32(t)<uint32(e){i=t
goto m
}
a=t
b=R
a: *(*int32)(unsafe.Add(c,uint32(l0)+4))=a
am=b
o:return am
e:if uint32(e-1)<=uint32(d){am=6
goto o
}
goto f
b:al=1
a=d+al
b=al
goto a
c:if ak==0{goto b
}
a=aj
b=1
goto a
k:az=int32(*(*uint8)(unsafe.Add(c,uint32(d)+1)))
switch az-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,47,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74:goto p
case 10:goto q
default:goto b
}
l:ax=int32(*(*uint8)(unsafe.Add(c,uint32(d)+1)))
if ax!=63{goto r
}
af=6
K=d+2
if uint32(e)<=uint32(K){a=K
b=af
goto a
}
p=K
s:ay=int32(*(*uint8)(unsafe.Add(c,uint32(p))))
if ay==63{goto t
}
a=p
b=1
goto a
u:G=u
H=0
I=u
J=S
v:if J!=34{goto w
}
g=I+1
*(*int32)(unsafe.Add(c,uint32(l0)))=g
if uint32(e)<=uint32(g){goto x
}
ab=1
av=int32(*(*uint8)(unsafe.Add(c,uint32(g))))
if av!=34{a=g
b=ab
goto a
}
ac=g
ad=ab
ae=g
y:o=ae+1
if uint32(e)<=uint32(o){goto z
}
aw=int32(*(*uint8)(unsafe.Add(c,uint32(o))))
G=ac
H=ad
I=o
J=aw
goto v
A:C=v
D=0
E=v
F=T
B:if F!=39{goto C
}
f=E+1
*(*int32)(unsafe.Add(c,uint32(l0)))=f
if uint32(e)<=uint32(f){goto D
}
at=int32(*(*uint8)(unsafe.Add(c,uint32(f))))
if at!=39{goto E
}
Y=f
Z=2
aa=f
F:n=aa+1
if uint32(e)<=uint32(n){goto G
}
au=int32(*(*uint8)(unsafe.Add(c,uint32(n))))
C=Y
D=Z
E=n
F=au
goto B
H:l=w
I:as=int32(*(*uint8)(unsafe.Add(c,uint32(l))))
if as!=10{goto J
}
a=l
b=1
goto a
n:a=i
b=1
goto a
j:aq=int32(*(*uint8)(unsafe.Add(c,uint32(d)+1)))
if aq!=42{goto b
}
j=6
x=d+2
if uint32(e)<=uint32(x){a=x
b=j
goto a
}
k=x
K:ar=int32(*(*uint8)(unsafe.Add(c,uint32(k))))
if ar!=42{X=k
goto d
}
y=k+1
if uint32(e)<=uint32(y){a=y
b=j
goto a
}
h=y
L:V=int32(*(*uint8)(unsafe.Add(c,uint32(h))))
if V==42{goto M
}
if V!=47{X=h
goto d
}
W=1
a=h+W
b=W
goto a
i:ap=int32(*(*uint8)(unsafe.Add(c,uint32(d)+1)))
if ap!=45{goto b
}
U=6
w=d+2
if uint32(e)<=uint32(w){a=w
b=U
goto a
}
goto H
h:v=d+1
*(*int32)(unsafe.Add(c,uint32(l0)))=v
T=int32(*(*uint8)(unsafe.Add(c,uint32(d)+1)))
if T==0{goto b
}
goto A
g:u=d+1
*(*int32)(unsafe.Add(c,uint32(l0)))=u
S=int32(*(*uint8)(unsafe.Add(c,uint32(d)+1)))
if S==0{goto b
}
goto u
N:a=A
b=j
goto a
d:A=X+1
if uint32(A)<uint32(e){k=A
goto K
}
goto N
M:z=h+1
if uint32(z)<uint32(e){h=z
goto L
}
a=z
b=j
goto a
J:B=l+1
if uint32(B)<uint32(e){l=B
goto I
}
a=B
b=U
goto a
E:a=f
b=1
goto a
C:if F==0{aj=C
ak=D
goto c
}
Y=C
Z=D
aa=E
goto F
D:a=f
b=6
goto a
G:a=n
b=6
goto a
x:a=g
b=6
goto a
w:if J==0{aj=G
ak=H
goto c
}
ac=G
ad=H
ae=I
goto y
z:a=o
b=6
goto a
r:a=d+1
b=3
goto a
t:L=p+1
if uint32(L)<uint32(e){p=L
goto s
}
a=L
b=af
goto a
O:a=q
b=2
goto a
P:r=N
Q:aB=int32(*(*uint8)(unsafe.Add(c,uint32(r))))
if aB==58{goto R
}
a=r
b=1
goto a
p:ah=6
O=d+2
if uint32(e)<=uint32(O){a=O
b=ah
goto a
}
q=O
S:aA=int32(*(*uint8)(unsafe.Add(c,uint32(q))))
switch aA-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,47,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74:goto T
default:goto O
}
q:ag=6
N=d+2
if uint32(e)<=uint32(N){a=N
b=ag
goto a
}
goto P
U:a=d+Q
b=ah
goto a
T:ai=q+1
if ai!=e{q=ai
goto S
}
goto U
R:P=r+1
if uint32(P)<uint32(e){r=P
goto Q
}
a=P
b=ag
goto a
}
func Fn5474(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,N,b,O,P,Q,p,c,R,S,T,U,V,W,X,q int32
var h,Y,r,Z,aa,ab,i,d,ac,s,ad,g,ae,af,t,ag int32
var u,ah,ai,v,aj,w,x,y,z,ak,al,am,an,ao,A,ap int32
var aq,B,ar,as,at,au,C,av,aw,D,ax,ay,az,aA,e,aB int32
var aC,aD,aE,aF,E,aG,aH,F,aI,j,aJ,aK,aL,G,aM,aN int32
var aO,aP,aQ,n,aR,aS,aT,aU,aV,aW,aX,H,aY,aZ,a0,a1 int32
var I,a2,J,a3,a4,K,a5,a6,a7,k,L,l,a8,o,a9,ba int32
var bb,bc int32
_,_,_,_,_,_=ar,ax,aO,aS,aZ,a6
f=0
N=m.G0
b=N-144
m.G0=b
*_i32(a,uint32(b)+136)=f
*_i32(a,uint32(b)+132)=f
*_i32(a,uint32(b)+128)=f
*_i32(a,uint32(b)+124)=f
*_i32(a,uint32(b)+116)=f
*_i32(a,uint32(b)+112)=f
O= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+84))=b+108
*_i32(a,uint32(b+80))=b+128
*_i32(a,uint32(b+76))=b+112
*_i32(a,uint32(b+72))=b+132
*_i32(a,uint32(b+68))=b+116
*_i32(a,uint32(b- -64))=b+136
*_i32(a,uint32(b)+60)=b+104
*_i32(a,uint32(b)+56)=b+124
*_i32(a,uint32(b)+52)=b+120
*_i32(a,uint32(b)+48)=b+140
P=Fn11538(m,O,9600030,b+48)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto b
}
p= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(p-8))
R= *_i32(a,uint32(c)+60)
if R==0{goto j
}
V=int32(*(*uint16)(unsafe.Add(a,_consts[48])))
*_u16(a,uint32(c)+36)=uint16(V)
W= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(c)+32)=W
X= *_i32(a,uint32(c)+88)
if X!=0{goto k
}
l:i=c+32
d= *_i32(a,uint32(c)+4)
ac= *_i32(a,uint32(b)+124)
s=0
ad= *(*int32)(unsafe.Add(a,_consts[50]))
g=Fn11241(m,ac,9136329,s,s,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if g!=0{goto m
}
z=0
Fn5482(m,c,z,7,z,8843843,9124182,971)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn37990(m,i,9432357)
a=m.M
if al!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+144
return
a:return
j:S= *_i32(a,uint32(p)+16)
T= *_i32(a,uint32(S)+4)
*_i32(a,uint32(b))=T+20
Fn13876(m,0,9022203,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
k:q=0
*_i32(a,uint32(c)+88)=q
h= *_i32(a,uint32(c)+92)
Y= *_i32(a,uint32(h))
r=Y-1
*_i32(a,uint32(h))=r
if r==q{goto p
}
aa= *_i32(a,uint32(h)+4)
if aa&-1008!=0{goto c
}
Fn13207(m,h)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c: *_i32(a,uint32(c)+92)=0
goto l
p:Fn13596(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto c
d:az= *_i32(a,uint32(d))
aA= *_i32(a,uint32(b)+100)
e=Fn36649(m,az,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(b)+100)
Fn11415(m,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if e==0{goto q
}
if e==0{goto r
}
aF= *_i32(a,uint32(e)+28)
E=aF
s:if E!=3{goto e
}
Fn36628(m,e)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(b)+96)=0
aH= *_i32(a,uint32(d))
F=Fn36660(m,aH,b+96)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if F!= -1{goto t
}
u:aZ=Fn11207(m,g,3)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(d))
I=Fn36648(m,a1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if I!=0{goto v
}
w: *_i32(a,uint32(l1)+8)=3
goto b
x:if w!=0{goto y
}
C=9
z: *_i32(a,uint32(b)+16)=x
*_i32(a,uint32(b)+20)=C
av= *_i32(a,uint32(b)+132)
aw= *_i32(a,uint32(b)+112)
if aw!=0{goto A
}
D=9242758
B: *_i32(a,uint32(b)+24)=D
ax=Fn13850(m,b+100,0,9562962,b+16)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto d
f: *_i32(a,uint32(b)+32)=x
*_i32(a,uint32(b)+36)=y
*_i32(a,uint32(b)+40)=A
ap= *_i32(a,uint32(b)+132)
aq= *_i32(a,uint32(b)+112)
if aq!=0{goto C
}
B=9242758
D: *_i32(a,uint32(b)+44)=B
ar=Fn13850(m,b+100,0,9563014,b+32)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto d
E:an= *_i32(a,uint32(b)+136)
ao=int32(*_i8(a,uint32(an)))
A=ao
goto f
m:af= *_i32(a,uint32(d))
t=Fn36648(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if t!=0{goto F
}
G:w= *_i32(a,uint32(b)+116)
x= *_i32(a,uint32(b)+140)
y= *_i32(a,uint32(b)+128)
if y==0{goto x
}
if w!=0{goto E
}
A=9
goto f
F:u=t
H:Fn36628(m,u)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(d))
v=Fn36648(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if v!=0{u=v
goto H
}
goto G
n:Fn5343(m,c,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto o
C:B=ap
goto D
y:at= *_i32(a,uint32(b)+136)
au=int32(*_i8(a,uint32(at)))
C=au
goto z
A:D=av
goto B
e:a6=Fn11207(m,g,3)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
k=0
if e==k{o=k
goto g
}
L=e+132
I:l= *_i32(a,uint32(L))
if l==0{o=k
goto g
}
a8=int32(*_i8(a,uint32(l)+4))
if 67!=a8{L=l
goto I
}
o=l+5
g:Fn5482(m,c,k,7,o,0,9124182,1028)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn36628(m,e)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=Fn37990(m,i,9432357)
a=m.M
if bb!=0{goto J
}
h: *_i32(a,uint32(l1)+8)=2
goto b
q:aE= *_i32(a,uint32(d))
if aE!=0{}
goto e
r:E=7
goto s
t:j=F
K:if 0<j{goto L
}
n=0
Fn5482(m,c,n,7,n,n,9124182,1014)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=Fn11207(m,g,3)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=Fn37990(m,i,9432357)
a=m.M
if aU==0{goto i
}
M:Fn5343(m,c,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
i: *_i32(a,uint32(l1)+8)=2
goto b
N:aW= *_i32(a,uint32(b)+96)
Fn38023(m,aW)
a=m.M
*_i32(a,uint32(b)+96)=0
aX= *_i32(a,uint32(d))
H=Fn36660(m,aX,b+96)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if H!= -1{j=H
goto K
}
goto u
L:aJ= *_i32(a,uint32(b)+96)
aK=Fn11217(m,g,aJ,j)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==j{goto N
}
G=0
Fn5482(m,c,G,7,G,8945071,9124182,1005)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(b)+96)
Fn38023(m,aN)
a=m.M
aO=Fn11207(m,g,3)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=Fn37990(m,i,9432357)
a=m.M
if aQ!=0{goto M
}
goto i
v:J=I
O:Fn36628(m,J)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(d))
K=Fn36648(m,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if K!=0{J=K
goto O
}
goto w
J:Fn5343(m,c,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto h
goto h
}
func Fn5608(m*base.Module,l0 int32,l1 int32){a:=m.M
var av,b,H,aw,l,ax,n,d,ay,az,o,aA,I,aB,y,z int32
var J,K,L,p,N,q,O,aC,A,aD,B,aE,aF,aG,P,aH int32
var aI,aJ,Q,R,S,aK,aL,r,T,U,C,V,aM,aN,aO,W int32
var aP,aQ,aR,X,aS,aT,Y,aU,aV,Z,aW,aa,aX,ab,ac,s int32
var aY,ad,D,t,u,aZ,a0,ae,a1,a2,g,a3,h,a4,E,af int32
var a5,ag,ah,v,ai,w,a6,a7,a8,aj,a9,ak,al,am,ba,bb int32
var bc,e,bd,i,be,bf,an,bg,ao,F,bh,ap,bi,aq,G,bj int32
var bk,j,c,bl,ar,bm,bn,bo,bp,bq,br,k int32
var bs,as,f,bt,bu,bv,bw,bx,by,bz,x,at,au int64
_,_,_,_=aT,a1,a7,bn
av=m.G0
b=av-48
m.G0=b
*_i64(a,uint32(b)+8)= -1
H= *_i32(a,uint32(l0)+28)
if H&-2!=2{goto l
}
n=l0+48
d= *(*int32)(unsafe.Add(a,_consts[51]))
ay=int32(*_u8(a,uint32(l0)+56))
if ay==8{goto m
}
A=d
n:if A!=0{goto o
}
Fn11503(m,9,1,0,18,n)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
b:m.G0=b+48
return
l:Fn11502(m,2,3)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
l=0
Fn11503(m,1,l,l,l,l)
a=m.M
ax=m.ExcPending
if ax==0{goto b
}
a:return
h:if H==2{r=0
goto d
}
Q=int32(*_u8(a,uint32(l0)+88))
if Q==3{r=1
goto d
}
if Q!=2{goto p
}
r=0
d:T= *_i32(a,uint32(n))
U=T-12
C= *_i32(a,uint32(U))
if C==0{goto q
}
as= *_i64(a,uint32(b)+8)
if as<0{goto r
}
if C==0{goto s
}
aO= *_i32(a,uint32(C)+4)
W=aO
t:if base.I64_extend_i32_s(W)<=as{goto u
}
aQ= *_i32(a,uint32(U))
aR= *_i32(a,uint32(b)+8)
X=Fn36668(m,aQ,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if X==0{goto v
}
f=base.I64_extend_i32_u(X)
if r!=0{goto w
}
aT=27991888
Y=0
aU=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
if aU&4!=0{goto x
}
aa= *(*int32)(unsafe.Add(a,_consts[53]))
aX= *(*int32)(unsafe.Add(a,_consts[54]))
ab= *_i32(a,uint32(aa+(aX|base.I32_wrap_i64(f))<<2))
if ab== -1{D=Y
goto e
}
ac=ab
y:s=ac+aa
bu= *_i64(a,uint32(s)+16)
if bu!=f{goto i
}
aY= *_i32(a,uint32(s)+24)
if aY!=0{goto i
}
t=s
j:if t!=0{goto z
}
*_i64(a,uint32(b))=0
ae=0
a1=Fn13743(m,b,39,ae)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
g= *_i32(a,uint32(b))
a3= *_i32(a,uint32(g)+16)
*_i32(a,uint32(g)+16)=39
h=a3+g
bv= *(*int64)(unsafe.Add(a,_consts[55]))
*_i64(a,uint32(h)+20)=bv
bw= *(*int64)(unsafe.Add(a,_consts[56]))
*_i64(a,uint32(h)+28)=bw
bx= *(*int64)(unsafe.Add(a,_consts[57]))
*_i64(a,uint32(h)+36)=bx
by= *(*int64)(unsafe.Add(a,_consts[58]))
*_i64(a,uint32(h)+44)=by
bz= *(*int64)(unsafe.Add(a,_consts[59]))
*_i64(a,uint32(h)+51)=bz
a4=0
*_u8(a,uint32(b)+47)=uint8(a4)
E=b+16
af=ae
x=f
A:at=10
au=base.I64_div_u_s(x,at)
a5=base.I32_wrap_i64(x-au*at)|48
*_u8(a,uint32(E+30))=uint8(a5)
ag=1
ah=E-ag
v=af+ag
if 9<uint64(x){E=ah
af=v
x=au
goto A
}
ai= *_i32(a,uint32(g)+16)
w=ai+v
a6= *_i32(a,uint32(b)+4)
if uint32(a6)<=uint32(w){goto B
}
ak=g
al=ai
C:if v!=0{goto D
}
E:am= *_i32(a,uint32(b))
*_i32(a,uint32(am)+16)=w
ba=0
*_u8(a,uint32(am+w)+20)=uint8(ba)
bb= *_i32(a,uint32(T-16))
bc= *_i32(a,uint32(b))
e=Fn36649(m,bb,bc+20)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
i= *_i32(a,uint32(b))
if i!=0{goto F
}
G:ao=0
*_i32(a,uint32(b)+4)=ao
F=2
if e==ao{k=F
goto c
}
if e==0{goto H
}
bh= *_i32(a,uint32(e)+28)
ap=bh
I:if ap!=2{goto J
}
aq=0
G=Fn36673(m,e,aq,aq)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if G==0{goto K
}
j=Fn37997(m,G)
a=m.M
c=Fn11462(m,(j+28)&-8)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(c)+16)=j
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
ar=c+20
if j!=0{goto L
}
M:bm=0
*_u8(a,uint32(j+ar))=uint8(bm)
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=c
bn=Fn13303(m,27991888,f,b+16)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn36628(m,e)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(l1))=c
bq=int32(*_u8(a,uint32(c)+4))
if bq&64!=0{goto N
}
br= *_i32(a,uint32(c))
*_i32(a,uint32(c))=br+1
k=262
c: *_i32(a,uint32(l1)+8)=k
goto b
o:aI= *_i32(a,uint32(A)+4)
Fn11503(m,3,1,aI+20,0,n)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
f:B=l0- -64
aE=int32(*_u8(a,uint32(l0)+72))
if aE==4{goto O
}
aF=Fn11526(m,B,b+8,2)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF!=0{goto h
}
P=0
Fn11503(m,9,2,P,P,B)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
m:if d==0{goto f
}
az= *_i32(a,uint32(n))
o= *_i32(a,uint32(az)+16)
if o==d{goto f
}
aA=int32(*_u8(a,uint32(d)+16))
if aA&1!=0{goto P
}
L=o
Q:p= *_i32(a,uint32(L)+8)
N=base.B2i32(p==d)
if p==d{q=N
goto g
}
if p!=0{L=p
goto Q
}
q=N
g:O=q
R:if O!=0{goto f
}
aC= *(*int32)(unsafe.Add(a,_consts[51]))
A=aC
goto n
P:I= *_i32(a,uint32(o)+312)
if I==0{goto S
}
aB= *_i32(a,uint32(o)+328)
y=aB
z=I-1
T:J= *_i32(a,uint32(y))
K=base.B2i32(J==d)
if J==d{q=K
goto g
}
if z!=0{y=y+4
z=z-1
goto T
}
q=K
goto g
S:O=0
goto R
O:bs= *_i64(a,uint32(B))
*_i64(a,uint32(b)+8)=bs
goto h
p:R=l0+80
S=Fn11523(m,R,3)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if S!=2{r=base.B2i32(S!=0)
goto d
}
Fn11503(m,9,3,0,2,R)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
q:V=0
Fn13876(m,V,9048848,V)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
r:Fn11511(m,2,9434711,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
s:W=0
goto t
u:Fn11511(m,2,8508940,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
v: *_i32(a,uint32(l1)+8)=2
goto b
w: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
goto b
e:t=D
goto j
x:bt=int64(*(*uint32)(unsafe.Add(a,_consts[60])))
if uint64(f)<uint64(bt){goto U
}
V:t=0
goto j
U:aV= *(*int32)(unsafe.Add(a,_consts[53]))
Z=aV+base.I32_wrap_i64(f)<<4
aW=int32(*_u8(a,uint32(Z)+8))
if aW!=0{D=Z
goto e
}
goto V
W:D=Y
goto e
i:ad= *_i32(a,uint32(s)+12)
if ad!= -1{ac=ad
goto y
}
goto W
z:u= *_i32(a,uint32(t))
*_i32(a,uint32(l1))=u
aZ=int32(*_u8(a,uint32(u)+4))
if aZ&64==0{a0= *_i32(a,uint32(u))
*_i32(a,uint32(u))=a0+1
*_i32(a,uint32(l1)+8)=262
goto b
}
*_i32(a,uint32(l1)+8)=6
goto b
B:a7=Fn13743(m,b,w,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
aj= *_i32(a,uint32(b))
a9= *_i32(a,uint32(aj)+16)
ak=aj
al=a9
goto C
D:base.MemoryCopy(m,ak+al+20,ah+31,v)
goto E
F:be=int32(*_u8(a,uint32(i)+4))
if be&64!=0{goto k
}
bf= *_i32(a,uint32(i))
an=bf-1
*_i32(a,uint32(i))=an
if an!=0{goto k
}
Fn11415(m,i)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
k: *_i32(a,uint32(b))=0
goto G
H:ap=7
goto I
J:Fn36628(m,e)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
k=F
goto c
K:Fn36628(m,e)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
k=F
goto c
L:base.MemoryCopy(m,ar,G,j)
goto M
N:k=6
goto c
}
func Fn6561(m*base.Module,l0 int32)int32{a:=m.M
var bP,bQ,bR,b,bS,bT,F,T,G,bU,bV,U,V,bW,aK,bX int32
var W,X,bY,aL,Y,r,k,l,bZ,aM,b0,Z,aa,b1,aN,aO int32
var b2,ab,ac,b3,aP,s,b4,ad,b5,b6,aQ,H,aR,t,I,J int32
var u,b7,aS,b8,ae,af,b9,aT,ca,ag,ah,cb,aU,Q,aV,v int32
var g,cc,aW,aX,cd,aY,ce,cf,aZ,c,cg,ch,n,a0,e,w int32
var ci,a1,cj,ai,aj,ck,a2,cl,ak,al,cm,a3,h,a4,cn,co int32
var am,an,cp,a5,ao,ap,cq,a6,x,y,K,L,z,cr,a7,cs int32
var aq,ar,ct,a8,cu,as,at,cv,a9,R,ba,A,i,bb,cw,bc int32
var cx,cy,bd,be,cz,bf,cA,cB,bg,cC,cD,bh,cE,bi,cF,cG int32
var bj,bk,cH,bl,cI,cJ,cK,bm,N,cL,bn,bo,bp,cM,au,cN int32
var cO,cP,bq,cQ,br,cR,cS,cT,cU,bs,bt,cV,bu,cW,cX,cY int32
var bv,O,cZ,bw,bx,by,c0,av,c1,c2,c3,c4,o,bz,f,B int32
var c5,bA,c6,aw,ax,c7,bB,c8,ay,az,c9,bC,j,bD,da,db int32
var aA,aB,dc,bE,aC,aD,dd,bF,C,D,p,q,de,bG,df,aE int32
var aF,dg,bH,bI,dh,aG,aH,di,bJ,E,dj,aI,dk,dl,bK,P int32
var bL,dm,bM,dn,bN,do,dp,S,dq,aJ,dr,bO,ds,dt,d int32
var du int64
_,_,_=b4,c3,dj
bP=m.G0
bQ=m.G4
if bP-bQ<65536{goto A
}
bR=m.G0
b=bR-32
m.G0=b
bS=Fn13254(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=bS
F= *_i32(a,uint32(l0))
T=F+32
G= *_i32(a,uint32(F)+20)
bU=int32(*_u8(a,uint32(F)+8))
if bU&4!=0{goto B
}
if G!=0{goto C
}
*_i32(a,uint32(T))=0
q:r= *_i32(a,uint32(l0))
k= *_i32(a,uint32(r)+20)
l= *_i32(a,uint32(r+32))
bZ= *_i32(a,uint32(r)+8)
aM=bZ&4
if aM==0{goto D
}
aO=3
if uint32(k)<=uint32(l){H=aO
goto i
}
b2= *_i32(a,uint32(r)+16)
ab=l
ac=b2+l<<4+8
E:b3=int32(*_u8(a,uint32(ac)))
if b3!=0{s=ab
goto l
}
aP=ab+1
if k!=aP{ab=aP
ac=ac+16
goto E
}
H=aO
i:aR=H
F:if aR!=3{goto r
}
G:dm=int32(*_u8(a,uint32(l0)+9))
if dm==0{goto s
}
bM= *_i32(a,uint32(l0))
dn= *_i32(a,uint32(bM))
bN=dn-1
*_i32(a,uint32(bM))=bN
if bN!=0{goto s
}
do= *_i32(a,uint32(l0))
Fn13802(m,do)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
s:S= *_i32(a,uint32(b)+16)
dq=int32(*_u8(a,uint32(b)+24))
if dq!=10{goto H
}
aJ= *_i32(a,uint32(S)+8)
dr= *_i32(a,uint32(S)+12)
bO= *_i32(a,uint32(S)+16)
*_i32(a,uint32(l0)+8)=bO
*_i32(a,uint32(l0)+4)=dr
*_i32(a,uint32(l0))=aJ
if bO&65280!=0{goto I
}
J:Fn13803(m,b+16)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
K:d=0
b:m.G0=b+32
return d
A:base.Wasm_trap_unreachable()
for{}
a:return 0
m: *_i32(a,uint32(T))=Y
goto q
t:Y=G
goto m
C:bX= *_i32(a,uint32(F)+16)
W=0
X=bX+8
L:bY=int32(*_u8(a,uint32(X)))
if bY!=0{Y=W
goto m
}
aL=W+1
if G!=aL{W=aL
X=X+32
goto L
}
goto t
M:bV= *_i32(a,uint32(F)+16)
U=0
V=bV+8
N:bW=int32(*_u8(a,uint32(V)))
if bW!=0{Y=U
goto m
}
aK=U+1
if G!=aK{U=aK
V=V+16
goto N
}
goto t
B:if G!=0{goto M
}
*_i32(a,uint32(T))=0
goto q
l:b4=base.B2i32(uint32(k)<=uint32(s))
if uint32(k)<=uint32(s){goto O
}
ad=2
P:if aM!=0{H=ad
goto i
}
if uint32(k)<=uint32(s){H=ad
goto i
}
b5= *_i32(a,uint32(r)+16)
b6= *_i32(a,uint32(b5+s<<5)+24)
if b6!=0{goto Q
}
aQ=2
R:H=aQ
goto i
D:if uint32(k)<=uint32(l){s=l
goto l
}
b0= *_i32(a,uint32(r)+16)
Z=l
aa=b0+l<<5+8
S:b1=int32(*_u8(a,uint32(aa)))
if b1!=0{s=Z
goto l
}
aN=Z+1
if k!=aN{Z=aN
aa=aa+32
goto S
}
aR=3
goto F
O:ad=3
goto P
Q:aQ=1
goto R
r:t= *_i32(a,uint32(l0))
I=0
J= *_i32(a,uint32(t)+20)
u= *_i32(a,uint32(t+32))
b7= *_i32(a,uint32(t)+8)
aS=b7&4
if aS!=0{goto T
}
if uint32(J)<=uint32(u){v=I
goto c
}
ca= *_i32(a,uint32(t)+16)
ag=u
ah=ca+u<<5+8
U:cb=int32(*_u8(a,uint32(ah)))
if cb!=0{Q=ag
goto u
}
aU=ag+1
if J!=aU{ag=aU
ah=ah+32
goto U
}
v=I
c:g=v
V:if g==0{goto W
}
aZ=int32(*_u8(a,uint32(g)+8))
switch aZ-6{case 0:goto X
case 1:goto Y
default:bv=aZ
}
Z:O= *_i32(a,uint32(g))
if bv&255!=10{goto aa
}
bx= *_i32(a,uint32(O)+8)
by= *_i32(a,uint32(O)+16)
*_i32(a,uint32(b)+8)=by
c0= *_i32(a,uint32(O)+12)
*_i32(a,uint32(b)+4)=c0
*_i32(a,uint32(b))=bx
if by&65280==0{goto v
}
av=bx
ab:c1= *_i32(a,uint32(av))
*_i32(a,uint32(av))=c1+1
v:c2= *_i32(a,uint32(b)+16)
c3=Fn13301(m,c2,b)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
j:o= *_i32(a,uint32(l0))
bz=o+32
f= *_i32(a,uint32(o)+20)
B= *_i32(a,uint32(bz))
c5= *_i32(a,uint32(o)+8)
bA=c5&4
if bA!=0{goto ac
}
if uint32(f)<=uint32(B){goto d
}
c8= *_i32(a,uint32(o)+16)
ay=B
az=c8+B<<5+8
ad:c9=int32(*_u8(a,uint32(az)))
if c9!=0{j=ay
goto w
}
bC=ay+1
if f!=bC{ay=bC
az=az+32
goto ad
}
d:D= *_i32(a,uint32(l0))
p= *_i32(a,uint32(D)+20)
q= *_i32(a,uint32(D+32))
de= *_i32(a,uint32(D)+8)
bG=de&4
if bG==0{goto ae
}
bI=3
if uint32(p)<=uint32(q){P=bI
goto k
}
dh= *_i32(a,uint32(D)+16)
aG=q
aH=dh+q<<4+8
af:di=int32(*_u8(a,uint32(aH)))
if di!=0{E=aG
goto n
}
bJ=aG+1
if p!=bJ{aG=bJ
aH=aH+16
goto af
}
P=bI
k:bL=P
ag:if bL!=3{goto r
}
goto G
u:if uint32(J)<=uint32(Q){v=I
goto c
}
aV= *_i32(a,uint32(t)+16)
if aS!=0{goto ah
}
v=aV+Q<<5
goto c
T:if uint32(J)<=uint32(u){v=I
goto c
}
b8= *_i32(a,uint32(t)+16)
ae=u
af=b8+u<<4+8
ai:b9=int32(*_u8(a,uint32(af)))
if b9!=0{Q=ae
goto u
}
aT=ae+1
if J!=aT{ae=aT
af=af+16
goto ai
}
v=I
goto c
ah:g=aV+Q<<4
goto V
W:cc=int32(*_u8(a,uint32(b)+25))
if cc==0{goto aj
}
aW= -1
aX= *_i32(a,uint32(b)+16)
cd= *_i32(a,uint32(aX))
aY=cd-1
*_i32(a,uint32(aX))=aY
if aY!=0{d=aW
goto b
}
ce= *_i32(a,uint32(b)+16)
Fn13802(m,ce)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
d=aW
goto b
aj:d= -1
goto b
Y:cS=Fn6561(m,g)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if cS!=0{goto ak
}
cY=int32(*_u8(a,uint32(g)+8))
bv=cY
goto Z
X:c= *_i32(a,uint32(g))
cg=int32(*_u8(a,uint32(c)+4))
if cg&64==0{goto al
}
am:n= *_i32(a,uint32(l0))
a0=n+32
e= *_i32(a,uint32(n)+20)
w= *_i32(a,uint32(a0))
ci= *_i32(a,uint32(n)+8)
a1=ci&4
if a1!=0{goto an
}
if uint32(e)<=uint32(w){goto e
}
cl= *_i32(a,uint32(n)+16)
ak=w
al=cl+w<<5+8
ao:cm=int32(*_u8(a,uint32(al)))
if cm!=0{h=ak
goto x
}
a3=ak+1
if e!=a3{ak=a3
al=al+32
goto ao
}
e:y= *_i32(a,uint32(l0))
K=0
L= *_i32(a,uint32(y)+20)
z= *_i32(a,uint32(y+32))
cr= *_i32(a,uint32(y)+8)
a7=cr&4
if a7!=0{goto ap
}
if uint32(L)<=uint32(z){A=K
goto f
}
cu= *_i32(a,uint32(y)+16)
as=z
at=cu+z<<5+8
aq:cv=int32(*_u8(a,uint32(at)))
if cv!=0{R=as
goto y
}
a9=as+1
if L!=a9{as=a9
at=at+32
goto aq
}
A=K
f:i=A
ar:if i==0{goto as
}
bg=int32(*_u8(a,uint32(i)+8))
if bg==7{goto at
}
bm=bg
au:N= *_i32(a,uint32(i))
if bm&255!=10{goto av
}
bo= *_i32(a,uint32(N)+8)
bp= *_i32(a,uint32(N)+16)
*_i32(a,uint32(b)+8)=bp
cM= *_i32(a,uint32(N)+12)
*_i32(a,uint32(b)+4)=cM
*_i32(a,uint32(b))=bo
if bp&65280==0{goto z
}
au=bo
aw:cN= *_i32(a,uint32(au))
*_i32(a,uint32(au))=cN+1
z:cO= *_i32(a,uint32(c)+16)
Fn11557(m,b+16,c+20,cO,b)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
bq= *_i32(a,uint32(c)+4)
if bq&64!=0{goto j
}
cQ= *_i32(a,uint32(c))
br=cQ-1
*_i32(a,uint32(c))=br
if br!=0{goto j
}
if bq&128!=0{goto ax
}
Fn11415(m,c)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto j
al:ch= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ch+1
goto am
x:if uint32(e)<=uint32(h){goto e
}
a4=e-1
if a1!=0{goto ay
}
if h==a4{x=e
goto g
}
co= *_i32(a,uint32(n)+16)
ao=co+h<<5+40
ap=h+1
az:cq=int32(*_u8(a,uint32(ao)))
if cq==0{goto aA
}
x=ap
g: *_i32(a,uint32(a0))=x
goto e
an:if uint32(e)<=uint32(w){goto e
}
cj= *_i32(a,uint32(n)+16)
ai=w
aj=cj+w<<4+8
aB:ck=int32(*_u8(a,uint32(aj)))
if ck!=0{h=ai
goto x
}
a2=ai+1
if e!=a2{ai=a2
aj=aj+16
goto aB
}
goto e
aC:am=cn+h<<4+24
an=h+1
aD:cp=int32(*_u8(a,uint32(am)))
if cp==0{goto aE
}
x=an
goto g
ay:if h==a4{x=e
goto g
}
cn= *_i32(a,uint32(n)+16)
goto aC
aE:a5=an+1
if a5!=e{am=am+16
an=a5
goto aD
}
x=e
goto g
aA:a6=ap+1
if a6!=e{ao=ao+32
ap=a6
goto az
}
x=e
goto g
y:if uint32(L)<=uint32(R){A=K
goto f
}
ba= *_i32(a,uint32(y)+16)
if a7!=0{goto aF
}
A=ba+R<<5
goto f
ap:if uint32(L)<=uint32(z){A=K
goto f
}
cs= *_i32(a,uint32(y)+16)
aq=z
ar=cs+z<<4+8
aG:ct=int32(*_u8(a,uint32(ar)))
if ct!=0{R=aq
goto y
}
a8=aq+1
if L!=a8{aq=a8
ar=ar+16
goto aG
}
A=K
goto f
aF:i=ba+R<<4
goto ar
as:bb= *_i32(a,uint32(c)+4)
if bb&64!=0{goto o
}
cw= *_i32(a,uint32(c))
bc=cw-1
*_i32(a,uint32(c))=bc
if bc!=0{goto o
}
if bb&128!=0{goto aH
}
Fn11415(m,c)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
o:cy=int32(*_u8(a,uint32(b)+25))
if cy==0{goto aI
}
bd= -1
be= *_i32(a,uint32(b)+16)
cz= *_i32(a,uint32(be))
bf=cz-1
*_i32(a,uint32(be))=bf
if bf!=0{d=bd
goto b
}
cA= *_i32(a,uint32(b)+16)
Fn13802(m,cA)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
d=bd
goto b
aH:Fn38023(m,c)
a=m.M
goto o
aI:d= -1
goto b
at:cC=Fn6561(m,i)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if cC==0{cK=int32(*_u8(a,uint32(i)+8))
bm=cK
goto au
}
bh= *_i32(a,uint32(c)+4)
if bh&64!=0{goto p
}
cE= *_i32(a,uint32(c))
bi=cE-1
*_i32(a,uint32(c))=bi
if bi!=0{goto p
}
if bh&128!=0{goto aJ
}
Fn11415(m,c)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
p:cG=int32(*_u8(a,uint32(b)+25))
if cG==0{goto aK
}
bj= -1
bk= *_i32(a,uint32(b)+16)
cH= *_i32(a,uint32(bk))
bl=cH-1
*_i32(a,uint32(bk))=bl
if bl!=0{d=bj
goto b
}
cI= *_i32(a,uint32(b)+16)
Fn13802(m,cI)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
d=bj
goto b
aJ:Fn38023(m,c)
a=m.M
goto p
aK:d= -1
goto b
av: *_i32(a,uint32(b))=N
cL= *_i32(a,uint32(i)+4)
bn= *_i32(a,uint32(i)+8)
*_i32(a,uint32(b)+8)=bn
*_i32(a,uint32(b)+4)=cL
if bn&65280!=0{au=N
goto aw
}
goto z
ax:Fn38023(m,c)
a=m.M
goto j
ak:cU=int32(*_u8(a,uint32(b)+25))
if cU==0{goto aL
}
bs= -1
bt= *_i32(a,uint32(b)+16)
cV= *_i32(a,uint32(bt))
bu=cV-1
*_i32(a,uint32(bt))=bu
if bu!=0{d=bs
goto b
}
cW= *_i32(a,uint32(b)+16)
Fn13802(m,cW)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
d=bs
goto b
aL:d= -1
goto b
aa: *_i32(a,uint32(b))=O
cZ= *_i32(a,uint32(g)+4)
bw= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+8)=bw
*_i32(a,uint32(b)+4)=cZ
if bw&65280!=0{av=O
goto ab
}
goto v
w:if uint32(f)<=uint32(j){goto d
}
bD=f-1
if bA!=0{goto aM
}
if j==bD{C=f
goto h
}
db= *_i32(a,uint32(o)+16)
aC=db+j<<5+40
aD=j+1
aN:dd=int32(*_u8(a,uint32(aC)))
if dd==0{goto aO
}
C=aD
h: *_i32(a,uint32(bz))=C
goto d
ac:if uint32(f)<=uint32(B){goto d
}
c6= *_i32(a,uint32(o)+16)
aw=B
ax=c6+B<<4+8
aP:c7=int32(*_u8(a,uint32(ax)))
if c7!=0{j=aw
goto w
}
bB=aw+1
if f!=bB{aw=bB
ax=ax+16
goto aP
}
goto d
aQ:aA=da+j<<4+24
aB=j+1
aR:dc=int32(*_u8(a,uint32(aA)))
if dc==0{goto aS
}
C=aB
goto h
aM:if j==bD{C=f
goto h
}
da= *_i32(a,uint32(o)+16)
goto aQ
aS:bE=aB+1
if bE!=f{aA=aA+16
aB=bE
goto aR
}
C=f
goto h
aO:bF=aD+1
if bF!=f{aC=aC+32
aD=bF
goto aN
}
C=f
goto h
n:dj=base.B2i32(uint32(p)<=uint32(E))
if uint32(p)<=uint32(E){goto aT
}
aI=2
aU:if bG!=0{P=aI
goto k
}
if uint32(p)<=uint32(E){P=aI
goto k
}
dk= *_i32(a,uint32(D)+16)
dl= *_i32(a,uint32(dk+E<<5)+24)
if dl!=0{goto aV
}
bK=2
aW:P=bK
goto k
ae:if uint32(p)<=uint32(q){E=q
goto n
}
df= *_i32(a,uint32(D)+16)
aE=q
aF=df+q<<5+8
aX:dg=int32(*_u8(a,uint32(aF)))
if dg!=0{E=aE
goto n
}
bH=aE+1
if p!=bH{aE=bH
aF=aF+32
goto aX
}
bL=3
goto ag
aT:aI=3
goto aU
aV:bK=1
goto aW
H:du= *_i64(a,uint32(b)+20)
*_i64(a,uint32(l0)+4)=du
*_i32(a,uint32(l0))=S
goto K
I:ds= *_i32(a,uint32(aJ))
*_i32(a,uint32(aJ))=ds+1
goto J
}
func Fn8910(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var A,ah,c,ai,l,n,aj,K,p,aO,L,B,e,ak,aP,r int32
var s,t,b,o,g,C,u,w,q,f,h,D,d,V,x,W int32
var al,X,am,Y,an,E,ao,Z,ap,aq,ar,F,aa,as,G,at int32
var ab,ac,au,av,aw,N,ax,aQ,ay,az,aA,ad,aB,aC,aR,aD int32
var O,ae,H,aS,y,aE,aF,aT,af,aG,aH,aU,aI,aJ,ag,v int32
var z,I,J,P,Q,R,S,T,i,j,k,aK,U,aL,aM,aN int32
A=0
ah= *_i32(a,uint32(l2))
if ah==A{goto m
}
c= *_i32(a,uint32(l1)+8)
ai=ah
l=A
n=A
aj=A
n:K=0
p=Fn11122(m,ai)
a=m.M
aO=m.ExcPending
if aO!=0{goto o
}
L= *_i32(a,uint32(p)+16)
if L==0{i=K
j=l
k=n
goto a
}
B= *_i32(a,uint32(p)+12)
e=B+L
ak= *_i32(a,uint32(c)+4)
switch ak{case 0:goto p
case 1:goto q
case 2:goto r
case 3:goto s
case 4:goto t
case 5:goto u
case 6:goto v
case 7:goto w
case 8:i=K
j=l
k=n
goto a
case 9:Q=K
R=L
S=l
T=n
goto d
default:}
x:goto x
g:if l4!=0{goto y
}
z:return 2
m:aN=A
goto g
A:aN=aK
goto g
a:aK=aj+L
*_i32(a,uint32(p)+16)=i
U= *_i32(a,uint32(l3)+4)
if p!=U{goto B
}
C:aM= *_i32(a,uint32(l2))
if aM!=0{ai=aM
l=j
n=k
aj=aK
goto n
}
goto A
o:return 0
d:i=Q+R
j=S
k=T
goto a
b:o=B
C=K
w=B
f=t
D=r
V=s
W=B
X=ak
Y=0
b=o
g=C
u=w
q=f
h=D
d=V
x=W
al=X
am=Y
c:switch q{case 0:goto D
case 1:goto E
case 2:goto F
case 3:goto G
case 4:goto H
case 5:goto I
case 6:goto J
default:}
aU=int32(*_u8(a,uint32(b)))
aI=aU
K:if aI&255==10{goto L
}
v=b
z=x
e: *_i32(a,uint32(c)+4)=9
if uint32(e)<=uint32(v){i=g
j=h
k=d
goto a
}
I=e-v
if v==z{Q=g
R=I
S=h
T=d
goto d
}
if I==0{Q=g
R=I
S=h
T=d
goto d
}
base.MemoryCopy(m,z,v,I)
Q=g
R=I
S=h
T=d
goto d
w:r=l
s=n
t=7
goto b
v:r=l
s=n
t=6
goto b
t:r=l
s=n
t=4
goto b
s:r=l
s=n
t=3
goto b
r:r=l
s=n
t=2
goto b
q:r=l
s=n
t=1
goto b
p:r=l
s=n
t=0
goto b
u:aP= *_i32(a,uint32(c))
r=aP
s=B
t=5
goto b
f:if J==e{i=g
j=h
k=d
goto a
}
o=J
w=P
f=2
b=o
u=w
q=f
goto c
h: *_i32(a,uint32(c)+4)=2
J=ag
P=ag
goto f
M:if am!=0{v=b
z=x
goto e
}
ag=b
goto h
N:o=aH
f=7
b=o
q=f
goto c
O:o=aF
C=aE
f=6
D=y
W=b+y
b=o
g=C
q=f
h=D
x=W
goto c
P:f=5
D=O
V=ae
q=f
h=D
d=V
goto c
Q:w=aC
f=4
u=w
q=f
goto c
J:aG=int32(*_u8(a,uint32(b)))
if aG!=13{aI=aG
goto K
}
aH=b+1
if aH!=e{goto N
}
*_i32(a,uint32(c)+4)=7
i=g
j=h
k=d
goto a
I:H=e-d
if uint32(h)<=uint32(H){goto R
}
if b!=d{goto S
}
af=h
T: *_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=af-H
i=g+H
j=af
k=d
goto a
i:if aD&255!=10{goto U
}
O= *_i32(a,uint32(c))
if O==0{goto V
}
ae=u+1
if ae!=e{goto P
}
*_i32(a,uint32(c)+4)=5
i=g
j=O
k=ae
goto a
H:aR=int32(*_u8(a,uint32(u)))
aD=aR
goto i
G:aB=int32(*_u8(a,uint32(u)))
if aB!=13{aD=aB
goto i
}
aC=u+1
if aC!=e{goto Q
}
*_i32(a,uint32(c)+4)=4
i=g
j=h
k=d
goto a
F:if uint32(e)<=uint32(b){aA=b
goto j
}
N=b
ax=e-b
W:aQ=int32(*_u8(a,uint32(N)))
switch aQ-10{case 0,3:aA=N
goto j
default:}
ay=1
az=ax-ay
if az!=0{N=N+ay
ax=az
goto W
}
ad=e
X:if ad==e{i=g
j=h
k=d
goto a
}
o=x
w=ad
f=3
b=o
u=w
q=f
goto c
E:if uint32(e)<=uint32(b){J=b
P=b
goto f
}
E=int32(*_u8(a,uint32(b)))
ao=(E-48)&255
if uint32(ao)<10{Z=ao
goto k
}
if 6<=uint32((E-65)&255){goto Y
}
Z=E-55
k:ap= *_i32(a,uint32(c))
if 268435455<uint32(ap){v=b
z=x
goto e
}
aq=1
*_i32(a,uint32(c)+4)=aq
ar=ap<<4+Z
*_i32(a,uint32(c))=ar
if e-b==aq{J=e
P=b
goto f
}
F=b+1
aa=ar
as=b^ -1+e
Z:G=int32(*_u8(a,uint32(F)))
at=(G-48)&255
if uint32(at)<=9{ab=at
goto l
}
if uint32((G-65)&255)<=5{goto aa
}
if 5<uint32((G-97)&255){goto ab
}
ab=G-87
l:if 268435455<uint32(aa){goto ac
}
ac=1
*_i32(a,uint32(c)+4)=ac
au=aa<<4+ab
*_i32(a,uint32(c))=au
av=F+ac
aw=as-ac
if aw!=0{F=av
aa=au
as=aw
goto Z
}
J=av
P=b
goto f
D: *_i32(a,uint32(c))=0
an=1
C=al
f=an
Y=an
g=C
q=f
am=Y
goto c
Y:if 5<uint32((E-97)&255){goto M
}
Z=E-87
goto k
aa:ab=G-55
goto l
ab:ag=F
goto h
ac:v=F
z=x
goto e
j:ad=aA
goto X
U:v=u
z=b
goto e
V: *_i32(a,uint32(c)+4)=8
i=g
j=O
k=d
goto a
R:if b!=d{goto ad
}
y=h
ae:aE=g+y
aF=y+d
if aF!=e{goto O
}
*_i32(a,uint32(c)+4)=6
i=aE
j=y
k=d
goto a
ad:if h!=0{goto af
}
ag:aS= *_i32(a,uint32(c))
y=aS
goto ae
af:base.MemoryCopy(m,b,d,h)
goto ag
S:if H!=0{goto ah
}
ai:aT= *_i32(a,uint32(c))
af=aT
goto T
ah:base.MemoryCopy(m,b,d,H)
goto ai
L: *_i32(a,uint32(c)+4)=0
aJ=b+1
if uint32(e)<=uint32(aJ){i=g
j=h
k=d
goto a
}
o=aJ
f=0
X=g
b=o
q=f
al=X
goto c
B: *_i32(a,uint32(p))=0
*_i32(a,uint32(p)+4)=U
if U!=0{goto aj
}
aL=l3
ak: *_i32(a,uint32(aL))=p
*_i32(a,uint32(p)+8)=l3
*_i32(a,uint32(l3)+4)=p
goto C
aj:aL=U
goto ak
y: *_i32(a,uint32(l4))=aN
goto z
}
func Fn9049(m*base.Module,l0 int32,l1 int32){a:=m.M
var aA,c,Q,aB,n,aC,B,d,aD,aE,o,aF,R,aG,C,D int32
var S,T,U,p,V,q,W,aH,E,aI,aJ,aK,aL,aM,F,X int32
var r,s,G,Y,t,aN,aO,g,H,Z,aP,aa,u,f,aQ,ab int32
var aR,I,J,ac,ad,ae,v,af,w,ag,aS,ah,aT,h,ai,aU int32
var i,aV,aW,aX,aY,aj,j,ak,aZ,a0,al,a1,am,a2,an,ao int32
var x,a3,ap,K,y,a4,aq,a5,a6,a7,a8,a9,ba,bb,bc,bd int32
var be,b,ar,z,bf,L,bg,as,bh,bi,bj,bk,at,bl,N,bm int32
var bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx,O,au,A,av,by int32
var aw,bz,k,bA,bB,bC,bD,ax,bE,bF,bG,e,bH,ay,bI,bJ int32
var bK,bL,bM,P,bN,bO,bP,az,bQ,bR int32
var l,bS,bT int64
_,_,_,_,_,_,_=aX,a9,bd,bn,bq,bu,bQ
aA=m.G0
c=aA-32
m.G0=c
Q= *_i32(a,uint32(l0)+28)
if Q&-2!=2{goto n
}
B=l0+48
d= *(*int32)(unsafe.Add(a,_consts[61]))
aD=int32(*_u8(a,uint32(l0)+56))
if aD==8{goto o
}
E=d
p:if E!=0{goto q
}
Fn11503(m,9,1,0,18,B)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
b:m.G0=c+32
return
n:Fn11502(m,2,3)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
n=0
Fn11503(m,1,n,n,n,n)
a=m.M
aC=m.ExcPending
if aC==0{goto b
}
a:return
r:F= *_i32(a,uint32(l0)+64)
X= *_i32(a,uint32(F)+20)
if X==0{goto c
}
r= *_i32(a,uint32(l0)+48)
s=r-8
G= *_i32(a,uint32(l0)+16)
Y=16
t=G-Y
aN= *_i32(a,uint32(F)+8)
aO= *_i32(a,uint32(F)+16)
g=aO
H=0
Z=X
s:aP=int32(*_u8(a,uint32(g+8)))
switch aP{case 0:h=H
goto i
default:case 8:goto t
}
c:Fn11510(m,2,8566282,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
q:aL= *_i32(a,uint32(E)+4)
Fn11503(m,3,1,aL+20,0,B)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
d:aJ=int32(*_u8(a,uint32(l0)+72))
if aJ==7{goto r
}
Fn11503(m,9,2,0,6,l0- -64)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
o:if d==0{goto d
}
aE= *_i32(a,uint32(B))
o= *_i32(a,uint32(aE)+16)
if o==d{goto d
}
aF=int32(*_u8(a,uint32(d)+16))
if aF&1!=0{goto u
}
U=o
v:p= *_i32(a,uint32(U)+8)
V=base.B2i32(p==d)
if p==d{q=V
goto e
}
if p!=0{U=p
goto v
}
q=V
e:W=q
w:if W!=0{goto d
}
aH= *(*int32)(unsafe.Add(a,_consts[61]))
E=aH
goto p
u:R= *_i32(a,uint32(o)+312)
if R==0{goto x
}
aG= *_i32(a,uint32(o)+328)
C=aG
D=R-1
y:S= *_i32(a,uint32(C))
T=base.B2i32(S==d)
if S==d{q=T
goto e
}
if D!=0{C=C+4
D=D-1
goto y
}
q=T
goto e
x:W=0
goto w
z:i=Fn11114(m,s)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if i== -1{goto A
}
aj=G-12
j= *_i32(a,uint32(aj))
l=base.I64_extend_i32_s(i)
ak=0
aZ=int32(*_u8(a,uint32(j)+8))
if aZ&4!=0{goto B
}
am= *_i32(a,uint32(j)+16)
a2= *_i32(a,uint32(j)+12)
an= *_i32(a,uint32(am+(a2|base.I32_wrap_i64(l))<<2))
if an== -1{K=ak
goto f
}
ao=an
C:x=ao+am
bT= *_i64(a,uint32(x)+16)
if bT!=l{goto j
}
a3= *_i32(a,uint32(x)+24)
if a3!=0{goto j
}
y=x
k:if y!=0{goto D
}
E:bc= *(*int32)(unsafe.Add(a,_consts[62]))
bd=Fn11547(m,l1,bc)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
b= *_i32(a,uint32(l1))
*_i32(a,uint32(b-48))=0
ar=b-52
*_i32(a,uint32(ar))=h
z=b-56
*_i32(a,uint32(z))=s
bf= *_i32(a,uint32(r))
*_i32(a,uint32(r))=bf+1
if Q!=2{goto F
}
*_i32(a,uint32(b-32))=1
l:bi= *_i32(a,uint32(t))
bj=Fn11105(m,bi,i,h,z)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj!=0{goto G
}
*_i32(a,uint32(c)+8)=776
*_i32(a,uint32(c))=b
bs= *_i32(a,uint32(b))
*_i32(a,uint32(b))=bs+1
bt= *_i32(a,uint32(aj))
bu=Fn13300(m,bt,l,c)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(b-12))=i
*_i32(a,uint32(b-16))=t
bw=1
*_u8(a,uint32(b-24))=uint8(bw)
bx= *_i32(a,uint32(s))
O=0
au= *(*int32)(unsafe.Add(a,_consts[63]))
if au<=O{k=O
goto m
}
A=28087648
av=au
H:by= *_i32(a,uint32(A))
if bx!=by{goto I
}
bz= *_i32(a,uint32(A+4))
k=bz
m: *_i32(a,uint32(b-20))=k
if k==0{goto g
}
bA= *_i32(a,uint32(k))
if bA==0{goto g
}
bB= *_i32(a,uint32(ar))
if bB&65!=1{goto g
}
bC=1
*_u8(a,uint32(G-8))=uint8(bC)
g:bD= *_i32(a,uint32(s))
if bD!=27826164{goto b
}
ax= *_i32(a,uint32(r-4))
if ax==0{goto b
}
bE= *_i32(a,uint32(ax))
bF= *(*int32)(unsafe.Add(a,_consts[64]))
bG= *(*int32)(unsafe.Add(a,_consts[65]))
e=Fn13503(m,bE,0,bF,bG)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if e==0{goto b
}
ay= *_i32(a,uint32(e)+164)
if ay==0{goto J
}
az=ay
K: *_i32(a,uint32(c)+24)=13
*_i32(a,uint32(c)+16)=z
bQ=Fn13300(m,az,base.I64_rotl(base.I64_extend_i32_u(z),int64(61)),c+16)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(b-8))=e
goto b
L:if h!=0{goto z
}
goto c
i:ai=Z-1
if ai!=0{g=g+(32-aN<<2&Y)
H=h
Z=ai
goto s
}
goto L
t:aa= *_i32(a,uint32(g))
u= *_i32(a,uint32(aa)+16)
f= *(*int32)(unsafe.Add(a,_consts[66]))
if u!=f{goto M
}
ah=aa
N:aT= *_i32(a,uint32(ah-8))
h=int32(int64(int32(1)<<(uint(aT-1)%32))|int64(H))
goto i
M:aQ=int32(*_u8(a,uint32(f)+16))
if aQ&1!=0{goto O
}
ae=u
P:v= *_i32(a,uint32(ae)+8)
af=base.B2i32(v==f)
if v==f{w=af
goto h
}
if v!=0{ae=v
goto P
}
w=af
h:ag=w
Q:if ag==0{goto c
}
aS= *_i32(a,uint32(g))
ah=aS
goto N
O:ab= *_i32(a,uint32(u)+312)
if ab==0{goto R
}
aR= *_i32(a,uint32(u)+328)
I=aR
J=ab-1
S:ac= *_i32(a,uint32(I))
ad=base.B2i32(ac==f)
if ac==f{w=ad
goto h
}
if J!=0{I=I+4
J=J-1
goto S
}
w=ad
goto h
R:ag=0
goto Q
A:aW= *(*int32)(unsafe.Add(a,_consts[67]))
aX=Fn11970(m,aW,8853656,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
f:y=K
goto k
B:bS=int64(*_u32(a,uint32(j)+20))
if uint64(l)<uint64(bS){goto T
}
U:y=0
goto k
T:a0= *_i32(a,uint32(j)+16)
al=a0+base.I32_wrap_i64(l)<<4
a1=int32(*_u8(a,uint32(al)+8))
if a1!=0{K=al
goto f
}
goto U
V:K=ak
goto f
j:ap= *_i32(a,uint32(x)+12)
if ap!= -1{ao=ap
goto C
}
goto V
D:a4= *_i32(a,uint32(y))
aq=a4-56
a5= *_i32(a,uint32(aq))
a6=Fn11114(m,a5)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6==i{goto W
}
Fn9028(m,t,aq)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto E
W:a8= *(*int32)(unsafe.Add(a,_consts[68]))
a9=Fn11970(m,a8,9075414,0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto b
F:L= *_i32(a,uint32(l0)+80)
bg= *_i32(a,uint32(l0)+84)
as= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(b-32))=as
*_i32(a,uint32(b-36))=bg
*_i32(a,uint32(b-40))=L
if as&65280==0{goto l
}
bh= *_i32(a,uint32(L))
*_i32(a,uint32(L))=bh+1
goto l
G:at= *_i32(a,uint32(t))
if at==0{goto X
}
bl= *_i32(a,uint32(at)+8)
N=bl
Y:if N==4{goto Z
}
bp= *(*int32)(unsafe.Add(a,_consts[69]))
bq=Fn11970(m,bp,8948854,base.I64_extend_i32_u(N))
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto b
X:N=3
goto Y
Z:bm= *(*int32)(unsafe.Add(a,_consts[68]))
bn=Fn11970(m,bm,9075414,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto b
I:aw=av-1
if aw!=0{A=A+8
av=aw
goto H
}
k=O
goto m
J:bI=int32(*_u8(a,uint32(e)+80))
if bI&1!=0{goto aa
}
bL=Fn11440(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
P=bL
ab: *_i32(a,uint32(e)+164)=P
bN=int32(*_u16(a,uint32(e)+80))
Fn13253(m,P,4,0,bN&1)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(e)+164)
az=bP
goto K
aa:bJ=Fn11413(m,56)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
P=bJ
goto ab
}
func Fn9835(m*base.Module,l0 int32,l1 int32){a:=m.M
var aH,b,V,i,c,W,aI,t,n,aJ,aK,E,aL,o,p,aM int32
var X,aN,aO,aP,aQ,aR,aS,u,aT,aU,aV,aW,v,aX,aY,f int32
var d,aZ,a0,a1,Y,Z,aa,F,j,G,q,ab,H,ac,ad,w int32
var x,ae,af,a2,ag,I,a3,ah,J,a4,a5,a6,ai,aj,y,ak int32
var a7,al,am,an,a8,K,a9,ba,bb,bc,e,bd,ao,z,ap,aq int32
var ar,L,k,N,r,as,O,at,au,A,B,av,aw,be,ax,ay int32
var P,l,Q,s,az,R,aA,aB,C,D,aC,aD,bf,g,bg,bh int32
var aE,bi,S,bj,aF,aG,h,bk,bl,bm int32
var T,bn,bo,bp,U,bq int64
aH=m.G0
b=aH-32
m.G0=b
T=0
*_i64(a,uint32(l0)+16)=T
*_i64(a,uint32(l0)+8)=T
*_i64(a,uint32(l0))=T
if l1==0{goto a
}
V= *_i32(a,uint32(l1)+12)
if V!=23690928{goto m
}
n: *_i32(a,uint32(l0)+16)=32
h=Fn11437(m)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
*_i32(a,uint32(h)+16)=11
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
bl=0
*_u8(a,uint32(h)+31)=uint8(bl)
*_i32(a,uint32(l0)+8)=h
bq= *(*int64)(unsafe.Add(a,_consts[70]))
*_i64(a,uint32(h)+20)=bq
bm= *(*int32)(unsafe.Add(a,_consts[71]))
*_i32(a,uint32(h)+27)=bm
a:m.G0=b+32
return
j: *_i32(a,uint32(l0)+16)=0
goto a
m:i=l1
c=V
W=l1+12
o:if c==0{goto a
}
*_i32(a,uint32(l0)+16)=1
aI=int32(*_u8(a,uint32(i)+24))
if aI==8{goto p
}
aV= *_i32(a,uint32(c)+12)
if aV==0{f=c
goto d
}
*_i32(a,uint32(l0)+16)=2
aW= *_i32(a,uint32(c)+12)
v= *_i32(a,uint32(aW)+4)
aX=int32(*_u8(a,uint32(v)+4))
if aX&64==0{goto q
}
r: *_i32(a,uint32(l0))=v
f=c
d:d= *_i32(a,uint32(f)+8)
if d!=0{goto s
}
e= *_i32(a,uint32(i)+32)
bd=int32(*_u8(a,uint32(f)))
if bd==4{goto t
}
if e==0{goto j
}
e:aE= *_i32(a,uint32(e)+12)
if aE==0{goto c
}
bi=int32(*_u8(a,uint32(aE)))
if bi!=2{goto c
}
S= *_i32(a,uint32(e))
if S==0{goto c
}
bj=int32(*_u8(a,uint32(S)+24))
if bj!=73{goto c
}
aF= *_i32(a,uint32(S)+16)
if base.I32_popcnt(aF)!=1{goto u
}
switch base.I32_ctz(aF){case 0:goto v
case 1:goto w
case 2:goto x
case 3:goto y
case 4:goto z
default:}
u: *_i32(a,uint32(l0)+16)=0
goto a
p: *_i32(a,uint32(l0)+16)=3
t= *_i32(a,uint32(c)+12)
if t!=0{goto A
}
B:aR= *_i32(a,uint32(i)+16)
aS= *_i32(a,uint32(aR)+16)
u= *_i32(a,uint32(aS)+4)
aT=int32(*_u8(a,uint32(u)+4))
if aT&64==0{goto C
}
D: *_i32(a,uint32(l0))=u
f=c
goto d
A:n= *_i32(a,uint32(t)+4)
aJ=Fn38006(m,n+20,8530587)
a=m.M
if aJ!=0{goto E
}
aP=int32(*_u8(a,uint32(n)+4))
if aP&64==0{goto F
}
G: *_i32(a,uint32(l0)+4)=n
goto B
E:aK= *_i32(a,uint32(t)+360)
bn= *_i64(a,uint32(t)+364)
*_i64(a,uint32(b)+20)=bn
*_i32(a,uint32(b)+16)=aK+20
E=Fn9949(m,8390235,b+16)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
o=Fn37997(m,E)
a=m.M
p=Fn11462(m,(o+28)&-8)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
*_i32(a,uint32(p)+16)=o
*_i64(a,uint32(p)+8)=0
*_i64(a,uint32(p))=94489280513
X=p+20
if o!=0{goto H
}
I: *_i32(a,uint32(l0))=p
aN=0
*_u8(a,uint32(o+X))=uint8(aN)
Fn38023(m,E)
a=m.M
aO= *_i32(a,uint32(W))
f=aO
goto d
b:return
H:base.MemoryCopy(m,X,E,o)
goto I
F:aQ= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aQ+1
goto G
C:aU= *_i32(a,uint32(u))
*_i32(a,uint32(u))=aU+1
goto D
q:aY= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aY+1
goto r
s:aZ=int32(*_u8(a,uint32(f)+6))
if aZ&64!=0{goto J
}
Y=d+20
Z=9108593
aa=int32(*_u8(a,uint32(Y)))
if aa==0{goto K
}
F=d+21
j=Z
G=13
q=aa
L:ab=int32(*_u8(a,uint32(j)))
if q!=ab{w=j
x=q
goto f
}
if ab==0{w=j
x=q
goto f
}
if G==0{w=j
x=q
goto f
}
H=1
ac=j+H
ad=int32(*_u8(a,uint32(F)))
if ad!=0{F=F+H
j=ac
G=G-H
q=ad
goto L
}
w=ac
x=0
f:ae=w
af=x
M:a2=int32(*_u8(a,uint32(ae)))
if af-a2!=0{goto k
}
ag= *_i32(a,uint32(i)+32)
if ag==0{goto g
}
I= *_i32(a,uint32(ag)+12)
if I==0{goto g
}
a3=int32(*_u8(a,uint32(I)))
if a3!=2{goto g
}
ah= *_i32(a,uint32(I)+104)
if ah!=0{aj=ah
goto N
}
g:J= *(*int32)(unsafe.Add(a,_consts[72]))
a4= *_i32(a,uint32(J)+12)
a5= *_i32(a,uint32(J)+8)
a6= *_i32(a,uint32(J)+4)
ai= *_i32(a,uint32(a4+a5*(a6-1))+72)
if ai==0{goto k
}
aj=ai
N:y=i
O:ak= *_i32(a,uint32(y)+12)
if ak!=0{goto P
}
Q:al= *_i32(a,uint32(y)+32)
if al!=0{y=al
goto O
}
K=0
l: *_i32(a,uint32(b)+8)=K
*_i32(a,uint32(b))=Y
*_i32(a,uint32(b)+4)=aj+20
a9=Fn13852(m,0,8390224,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
*_i32(a,uint32(l0)+8)=a9
goto a
J:a0=Fn9918(m,f,d)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
*_i32(a,uint32(l0)+8)=a0
goto a
k:bb=int32(*_u8(a,uint32(d)+4))
if bb&64==0{goto R
}
S: *_i32(a,uint32(l0)+8)=d
goto a
K:ae=Z
af=0
goto M
T:am=0
an= *_i32(a,uint32(y))
if an==am{K=am
goto l
}
a8= *_i32(a,uint32(an)+20)
K=a8
goto l
P:a7=int32(*_u8(a,uint32(ak)))
if a7!=1{goto T
}
goto Q
R:bc= *_i32(a,uint32(d))
*_i32(a,uint32(d))=bc+1
goto S
t:if e==0{goto j
}
ao= *_i32(a,uint32(e)+12)
if ao==0{goto e
}
z= *_i32(a,uint32(ao)+8)
if z==0{goto e
}
ap=z+20
aq=8469897
ar=int32(*_u8(a,uint32(ap)))
if ar==0{goto U
}
L=z+21
k=aq
N=5
r=ar
V:as=int32(*_u8(a,uint32(k)))
if r!=as{A=k
B=r
goto h
}
if as==0{A=k
B=r
goto h
}
if N==0{A=k
B=r
goto h
}
O=1
at=k+O
au=int32(*_u8(a,uint32(L)))
if au!=0{L=L+O
k=at
N=N-O
r=au
goto V
}
A=at
B=0
h:av=A
aw=B
W:be=int32(*_u8(a,uint32(av)))
if aw-be!=0{goto X
}
Y: *_i32(a,uint32(l0)+16)=1
g=Fn11438(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
*_i32(a,uint32(g)+16)=15
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
bh=0
*_u8(a,uint32(g)+35)=uint8(bh)
*_i32(a,uint32(l0)+8)=g
bo= *(*int64)(unsafe.Add(a,_consts[73]))
*_i64(a,uint32(g)+20)=bo
bp= *(*int64)(unsafe.Add(a,_consts[74]))
*_i64(a,uint32(g)+27)=bp
goto a
U:av=aq
aw=0
goto W
X:ax=8720445
ay=int32(*_u8(a,uint32(ap)))
if ay==0{goto Z
}
P=z+21
l=ax
Q=14
s=ay
aa:az=int32(*_u8(a,uint32(l)))
if s!=az{C=l
D=s
goto i
}
if az==0{C=l
D=s
goto i
}
if Q==0{C=l
D=s
goto i
}
R=1
aA=l+R
aB=int32(*_u8(a,uint32(P)))
if aB!=0{P=P+R
l=aA
Q=Q-R
s=aB
goto aa
}
C=aA
D=0
i:aC=C
aD=D
ab:bf=int32(*_u8(a,uint32(aC)))
if aD-bf!=0{goto e
}
goto Y
Z:aC=ax
aD=0
goto ab
c:U=0
*_i64(a,uint32(l0)+16)=U
*_i64(a,uint32(l0)+8)=U
*_i64(a,uint32(l0))=U
aG= *_i32(a,uint32(e)+12)
if aG!=23690928{i=e
c=aG
W=e+12
goto o
}
goto n
z: *_i32(a,uint32(l0)+16)=20
goto a
x: *_i32(a,uint32(l0)+16)=18
goto a
y: *_i32(a,uint32(l0)+16)=19
goto a
w: *_i32(a,uint32(l0)+16)=17
goto a
v: *_i32(a,uint32(l0)+16)=16
goto a
}
func Fn10076(m*base.Module,l0 int32,l1 int32){a:=m.M
var bG,b,bH,aE,bI,N,B,bJ,aF,e,bK,O,aG,bL,bM,aH int32
var aI,aJ,f,bN,P,aK,aL,g,bO,Q,aM,R,bP,S,aN,aO int32
var T,h,U,C,aP,V,aQ,aR,I,J,aS,aT,bQ,bR,aU,i int32
var bS,W,aV,bT,X,bU,bV,aW,j,bW,Y,aX,bX,bY,bZ,b0 int32
var b1,b2,b3,b4,b5,aY,aZ,b6,b7,b8,b9,ca,Z,cb,cc,a0 int32
var k,cd,aa,a1,ce,ab,cf,cg,a2,l,ch,ac,a3,ci,a4,a5 int32
var D,cj,c,a6,a7,ad,ck,cl,ae,cm,cn,a8,n,co,af,a9 int32
var cp,ag,cq,cr,ba,o,cs,ah,bb,K,ct,bc,bd,ai,cu,aj int32
var E,cv,be,p,cw,ak,bf,al,cx,am,F,cy,bg,q,cz,an int32
var bh,ao,cA,ap,G,cB,bi,r,cC,aq,bj,cD,bk,s,cE,ar int32
var bl,cF,bm,t,cG,as,bn,bo,u,cH,at,bp,cI,au,cJ,cK int32
var bq,v,cL,av,br,cM,bs,w,cN,aw,bt,bu,x,cO,ax,bv int32
var bw,y,cP,ay,bx,cQ,d,by,cR,H,L,cS,bz,az,bA,cT int32
var aA,cU,cV,bB,z,cW,aB,bC,cX,aC,cY,cZ,bD,A,c0,aD int32
var bE int32
var c1 float64
var bF int64
bG=m.G0
b=bG-144
m.G0=b
bH= *_i32(a,uint32(l1)+4)
c1=Fn37884(m,base.F64_convert_i32_s(bH))
a=m.M
aE= *_i32(a,uint32(base.I32_trunc_sat_f64_s(c1)<<3)+uint32(_consts[75]))
bI=Fn37997(m,aE)
a=m.M
N=bI+1
B=Fn38022(m,N)
a=m.M
if B==0{goto e
}
if N==0{goto e
}
base.MemoryCopy(m,B,aE,N)
e:bJ=Fn37997(m,B)
a=m.M
aF=0
e=Fn38022(m,20)
a=m.M
*_i32(a,uint32(e)+4)=4
*_i32(a,uint32(e))=8922776
bK=Fn9952(m,B,bJ)
a=m.M
*_i32(a,uint32(e)+16)=aF
*_i32(a,uint32(e)+12)=aF
*_i32(a,uint32(e)+8)=bK
Fn38023(m,B)
a=m.M
O=l0+8
l:aG= *_i32(a,uint32(O))
if aG!=0{O=aG+12
goto l
}
*_i32(a,uint32(O))=e
bL= *(*int32)(unsafe.Add(a,_consts[76]))
if bL==0{goto f
}
bM= *_i32(a,uint32(l1)+8)
if bM==1{goto m
}
aL=0
g=Fn38022(m,20)
a=m.M
*_i32(a,uint32(g)+4)=8
*_i32(a,uint32(g))=9026246
bO=Fn9952(m,9026224,10)
a=m.M
*_i32(a,uint32(g)+16)=aL
*_i32(a,uint32(g)+12)=aL
*_i32(a,uint32(g)+8)=bO
Q=l0+8
n:aM= *_i32(a,uint32(Q))
if aM!=0{Q=aM+12
goto n
}
*_i32(a,uint32(Q))=g
f:R= *_i32(a,uint32(l1)+28)
if R==0{goto b
}
bP= *_i32(a,uint32(l1)+36)
if bP==0{goto b
}
S=R+20
aN=9439239
aO=int32(*_u8(a,uint32(S)))
if aO==0{goto o
}
T=R+21
h=aN
U=6
C=aO
p:aP=int32(*_u8(a,uint32(h)))
if C!=aP{I=h
J=C
goto c
}
if aP==0{I=h
J=C
goto c
}
if U==0{I=h
J=C
goto c
}
V=1
aQ=h+V
aR=int32(*_u8(a,uint32(T)))
if aR!=0{T=T+V
h=aQ
U=U-V
C=aR
goto p
}
I=aQ
J=0
c:aS=I
aT=J
q:bQ=int32(*_u8(a,uint32(aS)))
if aT-bQ==0{goto r
}
bX=int32(*(*uint8)(unsafe.Add(a,_consts[77])))
if bX!=0{goto s
}
t:a4= *_i32(a,uint32(l1)+28)
a5=20
D= *_i32(a,uint32(a4)+16)
cj=0
c=Fn38022(m,a5)
a=m.M
*_u8(a,uint32(c)+16)=uint8(cj)
a6=1
*_i32(a,uint32(c)+12)=a6
a7=D+a6
*_i32(a,uint32(c)+4)=a7
*_i32(a,uint32(c))=D
ad=Fn38022(m,a7)
a=m.M
*_i32(a,uint32(c)+8)=ad
if D!=0{goto u
}
v:ck=0
*_u8(a,uint32(D+ad))=uint8(ck)
*_i32(a,uint32(b)+140)=c
cl= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(b)+136)=cl
ae=Fn9862(m,c)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn=Fn37997(m,ae)
a=m.M
a8=0
n=Fn38022(m,20)
a=m.M
*_i32(a,uint32(n)+4)=8
*_i32(a,uint32(n))=8934998
co=Fn9952(m,ae,cn)
a=m.M
*_i32(a,uint32(n)+16)=a8
*_i32(a,uint32(n)+12)=a8
*_i32(a,uint32(n)+8)=co
Fn38023(m,ae)
a=m.M
af=l0+8
w:a9= *_i32(a,uint32(af))
if a9!=0{af=a9+12
goto w
}
*_i32(a,uint32(af))=n
cp= *_i32(a,uint32(b)+136)
*_i32(a,uint32(b)+64)=cp
ag=Fn9949(m,8442666,b- -64)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr=Fn37997(m,ag)
a=m.M
ba=0
o=Fn38022(m,20)
a=m.M
*_i32(a,uint32(o)+4)=6
*_i32(a,uint32(o))=8699416
cs=Fn9952(m,ag,cr)
a=m.M
*_i32(a,uint32(o)+16)=ba
*_i32(a,uint32(o)+12)=ba
*_i32(a,uint32(o)+8)=cs
Fn38023(m,ag)
a=m.M
ah=l0+8
x:bb= *_i32(a,uint32(ah))
if bb!=0{ah=bb+12
goto x
}
*_i32(a,uint32(ah))=o
K= *_i32(a,uint32(b)+140)
ct= *_i32(a,uint32(K)+12)
bc=ct-1
*_i32(a,uint32(K)+12)=bc
if bc==0{goto y
}
b:ai= *_i32(a,uint32(l1)+16)
if ai!=0{goto z
}
A:al= *_i32(a,uint32(l1)+12)
if al!=0{goto B
}
C:ao= *_i32(a,uint32(l1)+20)
if ao!=0{goto D
}
E:cD= *_i32(a,uint32(l1)+44)
if cD!=0{goto F
}
cF= *_i32(a,uint32(l1)+48)
if cF!=0{goto G
}
bo=0
u=Fn38022(m,20)
a=m.M
*_i32(a,uint32(u)+4)=5
*_i32(a,uint32(u))=8892664
cH=Fn9952(m,9066992,7)
a=m.M
*_i32(a,uint32(u)+16)=bo
*_i32(a,uint32(u)+12)=bo
*_i32(a,uint32(u)+8)=cH
at=l0+8
H:bp= *_i32(a,uint32(at))
if bp!=0{at=bp+12
goto H
}
*_i32(a,uint32(at))=u
g:cI= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(b)+32)=cI
au=Fn9949(m,8442666,b+32)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK=Fn37997(m,au)
a=m.M
bq=0
v=Fn38022(m,20)
a=m.M
*_i32(a,uint32(v)+4)=9
*_i32(a,uint32(v))=8477589
cL=Fn9952(m,au,cK)
a=m.M
*_i32(a,uint32(v)+16)=bq
*_i32(a,uint32(v)+12)=bq
*_i32(a,uint32(v)+8)=cL
Fn38023(m,au)
a=m.M
av=l0+8
I:br= *_i32(a,uint32(av))
if br!=0{av=br+12
goto I
}
*_i32(a,uint32(av))=v
cM= *_i32(a,uint32(l1)+60)
switch cM-1{case 0:goto J
case 1:goto K
case 2:goto L
default:}
d:cQ= *_i32(a,uint32(l1)+40)
if cQ!=0{goto M
}
N:cT= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(b)+16)=cT
aA=Fn9949(m,8442666,b+16)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV=Fn37997(m,aA)
a=m.M
bB=0
z=Fn38022(m,20)
a=m.M
*_i32(a,uint32(z)+4)=9
*_i32(a,uint32(z))=8880371
cW=Fn9952(m,aA,cV)
a=m.M
*_i32(a,uint32(z)+16)=bB
*_i32(a,uint32(z)+12)=bB
*_i32(a,uint32(z)+8)=cW
Fn38023(m,aA)
a=m.M
aB=l0+8
O:bC= *_i32(a,uint32(aB))
if bC!=0{aB=bC+12
goto O
}
*_i32(a,uint32(aB))=z
cX= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=cX
aC=Fn9949(m,8442666,b)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
cZ=Fn37997(m,aC)
a=m.M
bD=0
A=Fn38022(m,20)
a=m.M
*_i32(a,uint32(A)+4)=2
*_i32(a,uint32(A))=9021539
c0=Fn9952(m,aC,cZ)
a=m.M
*_i32(a,uint32(A)+16)=bD
*_i32(a,uint32(A)+12)=bD
*_i32(a,uint32(A)+8)=c0
Fn38023(m,aC)
a=m.M
aD=l0+8
P:bE= *_i32(a,uint32(aD))
if bE!=0{aD=bE+12
goto P
}
*_i32(a,uint32(aD))=A
m.G0=b+144
return
m:aH=9026246
aI=8
aJ=0
f=Fn38022(m,20)
a=m.M
*_i32(a,uint32(f)+4)=aI
*_i32(a,uint32(f))=aH
bN=Fn9952(m,aH,aI)
a=m.M
*_i32(a,uint32(f)+16)=aJ
*_i32(a,uint32(f)+12)=aJ
*_i32(a,uint32(f)+8)=bN
P=l0+8
Q:aK= *_i32(a,uint32(P))
if aK!=0{P=aK+12
goto Q
}
*_i32(a,uint32(P))=f
goto f
o:aS=aN
aT=0
goto q
r:bR=Fn37997(m,S)
a=m.M
aU=0
i=Fn38022(m,20)
a=m.M
*_i32(a,uint32(i)+4)=8
*_i32(a,uint32(i))=8934998
bS=Fn9952(m,S,bR)
a=m.M
*_i32(a,uint32(i)+16)=aU
*_i32(a,uint32(i)+12)=aU
*_i32(a,uint32(i)+8)=bS
W=l0+8
R:aV= *_i32(a,uint32(W))
if aV!=0{W=aV+12
goto R
}
*_i32(a,uint32(W))=i
bT= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(b)+48)=bT
X=Fn9949(m,8442666,b+48)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=Fn37997(m,X)
a=m.M
aW=0
j=Fn38022(m,20)
a=m.M
*_i32(a,uint32(j)+4)=6
*_i32(a,uint32(j))=8699416
bW=Fn9952(m,X,bV)
a=m.M
*_i32(a,uint32(j)+16)=aW
*_i32(a,uint32(j)+12)=aW
*_i32(a,uint32(j)+8)=bW
Fn38023(m,X)
a=m.M
Y=l0+8
S:aX= *_i32(a,uint32(Y))
if aX!=0{Y=aX+12
goto S
}
*_i32(a,uint32(Y))=j
goto b
a:return
s:bY= *_i32(a,uint32(l1)+28)
bZ= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(b)+132)=bZ
*_i32(a,uint32(b)+128)=bY+20
Fn9927(m,8,7,9317826,9094814,b+128)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(l1)+28)
b2= *_i32(a,uint32(l1)+36)
b3=Fn10003(m,b1+20,b2,b+140,b+136)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5= *_i32(a,uint32(l1)+28)
aY=b5+20
aZ= *_i32(a,uint32(l1)+36)
if b3!=0{goto T
}
*_i32(a,uint32(b)+84)=aZ
*_i32(a,uint32(b)+80)=aY
Fn9927(m,8,7,9262917,9094786,b+80)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
goto t
T:b6= *_i32(a,uint32(b)+140)
b7= *_i32(a,uint32(b6)+8)
*_i32(a,uint32(b)+112)=aY
*_i32(a,uint32(b)+116)=aZ
*_i32(a,uint32(b)+120)=b7
b8= *_i32(a,uint32(b)+136)
*_i32(a,uint32(b)+124)=b8
Fn9927(m,8,7,9317164,8996499,b+112)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *_i32(a,uint32(b)+140)
Z=Fn9862(m,ca)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc=Fn37997(m,Z)
a=m.M
a0=0
k=Fn38022(m,20)
a=m.M
*_i32(a,uint32(k)+4)=8
*_i32(a,uint32(k))=8934998
cd=Fn9952(m,Z,cc)
a=m.M
*_i32(a,uint32(k)+16)=a0
*_i32(a,uint32(k)+12)=a0
*_i32(a,uint32(k)+8)=cd
Fn38023(m,Z)
a=m.M
aa=l0+8
U:a1= *_i32(a,uint32(aa))
if a1!=0{aa=a1+12
goto U
}
*_i32(a,uint32(aa))=k
ce= *_i32(a,uint32(b)+136)
*_i32(a,uint32(b)+96)=ce
ab=Fn9949(m,8442666,b+96)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg=Fn37997(m,ab)
a=m.M
a2=0
l=Fn38022(m,20)
a=m.M
*_i32(a,uint32(l)+4)=6
*_i32(a,uint32(l))=8699416
ch=Fn9952(m,ab,cg)
a=m.M
*_i32(a,uint32(l)+16)=a2
*_i32(a,uint32(l)+12)=a2
*_i32(a,uint32(l)+8)=ch
Fn38023(m,ab)
a=m.M
ac=l0+8
V:a3= *_i32(a,uint32(ac))
if a3!=0{ac=a3+12
goto V
}
*_i32(a,uint32(ac))=l
goto b
u:base.MemoryCopy(m,ad,a4+a5,D)
goto v
y:bd= *_i32(a,uint32(K)+8)
if bd!=0{goto W
}
X:Fn38023(m,K)
a=m.M
goto b
W:Fn38023(m,bd)
a=m.M
goto X
z:cu=Fn37997(m,ai)
a=m.M
aj=cu+1
E=Fn38022(m,aj)
a=m.M
if E==0{goto h
}
if aj==0{goto h
}
base.MemoryCopy(m,E,ai,aj)
h:cv=Fn37997(m,E)
a=m.M
be=0
p=Fn38022(m,20)
a=m.M
*_i32(a,uint32(p)+4)=8
*_i32(a,uint32(p))=8721985
cw=Fn9952(m,E,cv)
a=m.M
*_i32(a,uint32(p)+16)=be
*_i32(a,uint32(p)+12)=be
*_i32(a,uint32(p)+8)=cw
Fn38023(m,E)
a=m.M
ak=l0+8
Y:bf= *_i32(a,uint32(ak))
if bf!=0{ak=bf+12
goto Y
}
*_i32(a,uint32(ak))=p
goto A
B:cx=Fn37997(m,al)
a=m.M
am=cx+1
F=Fn38022(m,am)
a=m.M
if F==0{goto i
}
if am==0{goto i
}
base.MemoryCopy(m,F,al,am)
i:cy=Fn37997(m,F)
a=m.M
bg=0
q=Fn38022(m,20)
a=m.M
*_i32(a,uint32(q)+4)=5
*_i32(a,uint32(q))=8549002
cz=Fn9952(m,F,cy)
a=m.M
*_i32(a,uint32(q)+16)=bg
*_i32(a,uint32(q)+12)=bg
*_i32(a,uint32(q)+8)=cz
Fn38023(m,F)
a=m.M
an=l0+8
Z:bh= *_i32(a,uint32(an))
if bh!=0{an=bh+12
goto Z
}
*_i32(a,uint32(an))=q
goto C
D:cA=Fn37997(m,ao)
a=m.M
ap=cA+1
G=Fn38022(m,ap)
a=m.M
if G==0{goto j
}
if ap==0{goto j
}
base.MemoryCopy(m,G,ao,ap)
j:cB=Fn37997(m,G)
a=m.M
bi=0
r=Fn38022(m,20)
a=m.M
*_i32(a,uint32(r)+4)=9
*_i32(a,uint32(r))=8715711
cC=Fn9952(m,G,cB)
a=m.M
*_i32(a,uint32(r)+16)=bi
*_i32(a,uint32(r)+12)=bi
*_i32(a,uint32(r)+8)=cC
Fn38023(m,G)
a=m.M
aq=l0+8
aa:bj= *_i32(a,uint32(aq))
if bj!=0{aq=bj+12
goto aa
}
*_i32(a,uint32(aq))=r
goto E
F:bk=0
s=Fn38022(m,20)
a=m.M
*_i32(a,uint32(s)+4)=5
*_i32(a,uint32(s))=8892664
cE=Fn9952(m,9065878,8)
a=m.M
*_i32(a,uint32(s)+16)=bk
*_i32(a,uint32(s)+12)=bk
*_i32(a,uint32(s)+8)=cE
ar=l0+8
ab:bl= *_i32(a,uint32(ar))
if bl!=0{ar=bl+12
goto ab
}
*_i32(a,uint32(ar))=s
goto g
G:bm=0
t=Fn38022(m,20)
a=m.M
*_i32(a,uint32(t)+4)=5
*_i32(a,uint32(t))=8892664
cG=Fn9952(m,8404919,9)
a=m.M
*_i32(a,uint32(t)+16)=bm
*_i32(a,uint32(t)+12)=bm
*_i32(a,uint32(t)+8)=cG
as=l0+8
ac:bn= *_i32(a,uint32(as))
if bn!=0{as=bn+12
goto ac
}
*_i32(a,uint32(as))=t
goto g
L:bw=0
y=Fn38022(m,20)
a=m.M
*_i32(a,uint32(y)+4)=13
*_i32(a,uint32(y))=8719835
cP=Fn9952(m,9582496,1)
a=m.M
*_i32(a,uint32(y)+16)=bw
*_i32(a,uint32(y)+12)=bw
*_i32(a,uint32(y)+8)=cP
ay=l0+8
ad:bx= *_i32(a,uint32(ay))
if bx!=0{ay=bx+12
goto ad
}
*_i32(a,uint32(ay))=y
goto d
K:bu=0
x=Fn38022(m,20)
a=m.M
*_i32(a,uint32(x)+4)=13
*_i32(a,uint32(x))=8719835
cO=Fn9952(m,9358962,2)
a=m.M
*_i32(a,uint32(x)+16)=bu
*_i32(a,uint32(x)+12)=bu
*_i32(a,uint32(x)+8)=cO
ax=l0+8
ae:bv= *_i32(a,uint32(ax))
if bv!=0{ax=bv+12
goto ae
}
*_i32(a,uint32(ax))=x
goto d
J:bs=0
w=Fn38022(m,20)
a=m.M
*_i32(a,uint32(w)+4)=13
*_i32(a,uint32(w))=8719835
cN=Fn9952(m,9358959,2)
a=m.M
*_i32(a,uint32(w)+16)=bs
*_i32(a,uint32(w)+12)=bs
*_i32(a,uint32(w)+8)=cN
aw=l0+8
af:bt= *_i32(a,uint32(aw))
if bt!=0{aw=bt+12
goto af
}
*_i32(a,uint32(aw))=w
goto d
M:d=Fn38022(m,24)
a=m.M
bF=0
*_i64(a,uint32(d)+4)=bF
*_i32(a,uint32(d))=8738655
*_i64(a,uint32(d)+12)=bF
*_i32(a,uint32(d)+20)=0
by= *_i32(a,uint32(l1)+40)
cR=Fn37997(m,by)
a=m.M
H=Fn38022(m,16)
a=m.M
*_i32(a,uint32(H)+8)=1
*_i32(a,uint32(H)+4)=0
L= *_i32(a,uint32(d)+4)
if L!=0{goto ag
}
ah: *_i32(a,uint32(H)+12)=cR
*_i32(a,uint32(H))=by
*_i32(a,uint32(d)+4)=H
az=l0+12
ai:bA= *_i32(a,uint32(az))
if bA!=0{az=bA+16
goto ai
}
*_i32(a,uint32(az))=d
goto N
ag:cS= *_i32(a,uint32(L)+4)
if cS==0{goto k
}
bz= *_i32(a,uint32(L))
if bz==0{goto k
}
Fn38023(m,bz)
a=m.M
k:Fn38023(m,L)
a=m.M
goto ah
}
func Fn10816(m*base.Module,l0 int32)int32{a:=m.M
var Z,aa,ab,b,c,ac,ad,ae,d,af,H,r,e,f,ag,I int32
var ah,ai,aj,ak,t,u,g,h,al,J,am,an,ao,ap,aq,ar int32
var as,v,K,w,i,j,at,L,au,av,aw,ax,x,N,y,k int32
var l,ay,O,az,aA,aB,aC,z,P,A,n,o,aD,Q,aE,aF int32
var aG,aH,B,R,C,p,q,aI,S,aJ,aK,aL,aM,D,T,U int32
var E,V,F,W,aN,aO,aP,aQ,aR,aS,X,aT,aU,aV,aW,aX int32
var aY,aZ,G,a0,a1,Y,a2,a3,s int32
_=a2
Z=m.G0
aa=m.G4
if Z-aa<65536{goto d
}
ab=m.G0
b=ab-16
m.G0=b
c=Fn11243(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(ad)+80)
d=m.T0[ae].(func(*base.Module,int32)int32)(m,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
H= *_i32(a,uint32(l0))
r= *_i32(a,uint32(H)+24)
if r!=0{goto e
}
t=H
f:u= *_i32(a,uint32(t)+28)
if u==0{goto g
}
g=Fn37997(m,u)
a=m.M
h=Fn11462(m,(g+28)&-8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
J=h+20
if g!=0{goto h
}
i:am=0
*_u8(a,uint32(g+J))=uint8(am)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=h
Fn11245(m,c,8785150,8470511,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(ao)+24)
if ap==0{goto j
}
k:Fn13803(m,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(l0))
v=as
K=1
l:w= *_i32(a,uint32(v)+32)
if w!=0{goto m
}
x=v
N=K
n:y= *_i32(a,uint32(x)+36)
if y!=0{goto o
}
z=x
P=N
p:A= *_i32(a,uint32(z)+44)
if A!=0{goto q
}
B=z
R=P
r:C= *_i32(a,uint32(B)+40)
if C!=0{goto s
}
D=B
T=R
t:U= *_i32(a,uint32(D)+48)
if U==0{goto u
}
V=U
v:F=1
if V==F{goto w
}
W=2
x: *_i32(a,uint32(b)+8)=W
Fn11245(m,c,8785150,8671222,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn11245(m,c,8785150,8935673,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(l0))
aQ= *_i32(a,uint32(aP)+48)
if aQ==2{goto y
}
c:Fn11242(m,d,c)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
X= *_i32(a,uint32(c)+24)
aT= *_i32(a,uint32(X))
*_i32(a,uint32(X))=aT-1
aU=Fn11254(m,d,121,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU<0{s=F
goto b
}
aW=Fn11255(m,d,1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW<0{s=F
goto b
}
aY= *_i32(a,uint32(l0))
aZ=1
*_u8(a,uint32(aY)+4)=uint8(aZ)
G=0
Fn11242(m,d,G)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(a1)+12)
if Y==0{s=G
goto b
}
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=base.I64_extend_i32_u(Y)
a2=Fn11214(m,d,4,0,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
s=G
b:m.G0=b+16
return s
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:e=Fn37997(m,r)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
I=f+20
if e!=0{goto z
}
A:ah=0
*_u8(a,uint32(e+I))=uint8(ah)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=f
Fn11245(m,c,8785150,8806685,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn13803(m,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l0))
t=ak
goto f
z:base.MemoryCopy(m,I,r,e)
goto A
g:v=t
K=base.B2i32(r!=0)
goto l
h:base.MemoryCopy(m,J,u,g)
goto i
j:Fn11245(m,c,8785150,8806685,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto k
m:i=Fn37997(m,w)
a=m.M
j=Fn11462(m,(i+28)&-8)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
L=j+20
if i!=0{goto B
}
C:au=0
*_u8(a,uint32(i+L))=uint8(au)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=j
Fn11245(m,c,8785150,8943098,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn13803(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(l0))
x=ax
N=1
goto n
B:base.MemoryCopy(m,L,w,i)
goto C
o:k=Fn37997(m,y)
a=m.M
l=Fn11462(m,(k+28)&-8)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l)+16)=k
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
O=l+20
if k!=0{goto D
}
E:az=0
*_u8(a,uint32(k+O))=uint8(az)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=l
Fn11245(m,c,8785150,8827123,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn13803(m,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l0))
z=aC
P=1
goto p
D:base.MemoryCopy(m,O,y,k)
goto E
q:n=Fn37997(m,A)
a=m.M
o=Fn11462(m,(n+28)&-8)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(o)+16)=n
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
Q=o+20
if n!=0{goto F
}
G:aE=0
*_u8(a,uint32(n+Q))=uint8(aE)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=o
Fn11245(m,c,8785150,8906135,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn13803(m,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(l0))
B=aH
R=1
goto r
F:base.MemoryCopy(m,Q,A,n)
goto G
s:p=Fn37997(m,C)
a=m.M
q=Fn11462(m,(p+28)&-8)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(q)+16)=p
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=94489280513
S=q+20
if p!=0{goto H
}
I:aJ=0
*_u8(a,uint32(p+S))=uint8(aJ)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=q
Fn11245(m,c,8785150,8555932,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn13803(m,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l0))
D=aM
T=1
goto t
H:base.MemoryCopy(m,S,C,p)
goto I
u:if T!=0{goto J
}
E=2
K: *_i32(a,uint32(D)+48)=E
V=E
goto v
J:E=1
goto K
w:W=3
goto x
y: *_i32(a,uint32(b)+8)=3
Fn11245(m,c,8785150,9056788,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto c
goto c
}
func Fn11903(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var K,L,N,b,q,j,r,k,s,O,P,f,Q,R,S,T int32
var t,U,V,W,X,u,d,Y,Z,aa,g,c,ab,ac,ad,ae int32
var af,ag,ah,v,ai,w,aj,x,y,ak,l,n,h,e,z,al int32
var A,B,C,D,am,E,an,F,o,ao,ap,G,aq,ar,as,H int32
var at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,I,aG,aH int32
var aI,aJ,aK,aL,p,aM,aN,aO,aP,aQ,aR,aS,aT int32
var i,J,aU,aV,aW,aX int64
_,_=at,aN
K=m.G0
L=m.G4
if K-L<65536{goto m
}
N=m.G0
b=N-80
m.G0=b
q= *_i32(a,uint32(l1)+8)
if q==0{goto d
}
j=l1+12
r=q
n:k= *_i32(a,uint32(j))
if k!=0{goto o
}
s=r-1
if s!=0{j=j+4
r=s
goto n
}
f=0
g:Q=int32(*_u8(a,uint32(l2)))
if Q!=1{goto e
}
R=int32(*_u8(a,uint32(l2)+16))
if R!=6{goto e
}
S= *_i32(a,uint32(l2)+8)
T= *(*int32)(unsafe.Add(a,_consts[78]))
t=m.T0[T].(func(*base.Module,int32)int32)(m,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l2)+8)=t
V=int32(*_u8(a,uint32(t)+4))
if V&64==0{goto e
}
W=0
*_u8(a,uint32(l2)+17)=uint8(W)
e:X= *_i32(a,uint32(l1)+8)
if X==0{goto d
}
u=0
i=0
p:d= *_i32(a,uint32(l1+12+base.I32_wrap_i64(i)<<2))
if d==0{goto q
}
r:Z=int32(*_u16(a,uint32(d)))
if Z==258{goto s
}
t:g= *_i32(a,uint32(d)+12)
c= *_i32(a,uint32(d)+8)
if f!=0{goto u
}
if g!=0{goto v
}
w: *_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=i
ah=1
*_u8(a,uint32(b)+8)=uint8(ah)
x:v=int32(*_u8(a,uint32(l2)))
if v!=1{goto h
}
ai=int32(*_u8(a,uint32(l2)+17))
if ai==0{goto h
}
w= *_i32(a,uint32(l2)+8)
aj= *_i32(a,uint32(w))
*_i32(a,uint32(w))=aj+1
h:x=int32(*_u16(a,uint32(c)))
if x!=129{goto y
}
y=int32(*_u16(a,uint32(c)+2))
if y==2{goto z
}
if l3==y{goto c
}
Fn13872(m,64,9551447,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
m:base.Wasm_trap_unreachable()
for{}
d:Fn13872(m,64,8459747,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
o:O=int32(*_u16(a,uint32(k)))
if O!=526{f=0
goto g
}
P= *_i32(a,uint32(k)+12)
f=base.B2i32(P!=0)
goto g
a:return
b:Fn13872(m,64,8580464,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
z:Fn13872(m,64,9082604,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:Fn11863(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
A:if p&1==0{goto d
}
if l0!=0{goto B
}
Fn11878(m,l2)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
f:m.G0=b+80
return
j:J=i+1
aU=int64(*_u32(a,uint32(l1)+8))
if uint64(J)<uint64(aU){u=p
i=J
goto p
}
goto A
q:if f==0{p=u
goto j
}
Fn13870(m,64,8488966,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto r
s:Fn13870(m,64,8537450,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto t
u:if g==0{goto C
}
D:ac= *(*int32)(unsafe.Add(a,_consts[79]))
if uint32(b)<=uint32(ac){goto i
}
ad= *(*int32)(unsafe.Add(a,_consts[80]))
Fn11891(m,b+8,g)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn11892(m,ad,b+8,g)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto x
C:Fn13870(m,64,8537392,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto D
v:Fn13870(m,64,8537392,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto w
c:if v==8{goto E
}
E= -101
F:an=int32(*_u16(a,uint32(d)+2))
if an!=0{goto G
}
F=98
H:o=Fn11847(m,b+32,F&255,l2,b+8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=int32(*_u8(a,uint32(o)+24))
if ap==98{goto I
}
J:aq=int32(*_u8(a,uint32(b)+8))
if aq==1{goto K
}
L:as=int32(*_u16(a,uint32(d)+2))
if as!=0{goto M
}
N:av=int32(*_u16(a,uint32(c)))
if av==129{goto O
}
ay=int32(*_u16(a,uint32(d)+2))
if ay!=0{goto P
}
aE=Fn11647(m,b+32)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
I=Fn11653(m,518,c,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *(*int32)(unsafe.Add(a,_consts[79]))
if uint32(b)<=uint32(aH){goto i
}
aI= *(*int32)(unsafe.Add(a,_consts[80]))
Fn11891(m,b+56,I)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn11892(m,aI,b+56,I)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn11878(m,b+56)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
k:p=1
goto j
y:l=x
n=c
h=0
Q:e=l&65535
if uint32(e-512)<2{goto R
}
if e!=257{goto S
}
if h&1==0{goto b
}
goto c
R:z= *_i32(a,uint32(n)+8)
al=int32(*_u16(a,uint32(z)))
l=al
n=z
h=base.B2i32(e==513)|h
goto Q
S:if base.B2i32(e==517)&h!=0{goto c
}
switch e-514{case 0,1,2,36:goto l
case 3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35:goto b
default:}
if uint32(e-768)<3{goto l
}
if e!=256{goto b
}
l:A=l
B=n
T:C=A&65535
switch C-512{case 0,1,3:goto U
case 2:goto b
default:}
switch C-768{case 0,2:case 1:goto b
default:goto c
}
U:D= *_i32(a,uint32(B)+8)
am=int32(*_u16(a,uint32(D)))
A=am
B=D
goto T
E:E=84
goto F
G:F=E
goto H
I:G=2
*_u8(a,uint32(o)+27)=uint8(G)
*_u8(a,uint32(b)+32)=uint8(G)
goto J
K:Fn11910(m,o,b+8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto L
M:H=b+32
at=Fn11847(m,H,140,H,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto N
O:aw=int32(*_u16(a,uint32(c)+2))
Fn11903(m,0,c,b+32,aw,l4)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto k
P:az=Fn11647(m,b+32)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=Fn11653(m,519,c,az)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn11869(m,aB)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto k
B:switch l4{case 0,3:goto V
default:}
W:aV= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(l0)+16)=aV
aW= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(l0)+8)=aW
aX= *_i64(a,uint32(l2))
*_i64(a,uint32(l0))=aX
goto f
V:aM=int32(*_u8(a,uint32(l2)))
if aM!=4{goto W
}
aN=Fn11887(m,l0,31,l2,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto f
goto f
}
func Fn12292(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ae,e,af,o,B,C,ag,j,l,D,E,F,G,b,p,H int32
var ah,ai,aj,ak,q,al,I,am,J,an,ao,f,ap,aq,K,ar int32
var as,L,at,au,av,r,aw,N,ax,O,ay,az,aA,P,aB,Q int32
var aC,aD,aE,R,aF,aG,aH,s,aI,S,aJ,T,aK,aL,aM,aN int32
var g,aO,aP,aQ,aR,aS,U,aT,aU,V,aV,aW,c,h,aX,W int32
var aY,aZ,a0,a1,t,a2,d,a3,a4,u,a5,a6,v,a7,a8,a9 int32
var ba,bb,X,bc,w,bd,k,be,n,bf,x,bg,bh,y,Y,bi int32
var i,bj,Z,bk,bl,bm,bn,z,bo,aa,bp,ab,bq,br,bs,bt int32
var bu,A,bv,ac,bw,ad,bx,by,bz int32
var bA int64
ae=m.G0
e=ae-16
m.G0=e
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(e)+12)=0
af= *_i32(a,uint32(l1)+4)
o=l0+af
B=int32(*_u8(a,uint32(o)+8))
if B==12{goto m
}
j=o
l=B
n:D=l&255
if D==7{goto o
}
if D==10{goto p
}
b=j
p=l
q:H=p&255
if H!=8{goto r
}
f= *_i32(a,uint32(b))
ap= *_i32(a,uint32(f))
*_i32(a,uint32(f))=ap+1
aq= *_i32(a,uint32(l1)+8)
K=l0+aq
ar=int32(*_u8(a,uint32(K)+8))
if ar!=0{goto s
}
Fn12086(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
L=28089048
t:at= *_i32(a,uint32(l1)+32)
Fn12278(m,f,L,l0+at,l1,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(l1)+32)
r=l0+av
aw=int32(*_u8(a,uint32(r)+9))
if aw==0{goto f
}
N= *_i32(a,uint32(r))
ax= *_i32(a,uint32(N))
O=ax-1
*_i32(a,uint32(N))=O
if O!=0{goto f
}
ay= *_i32(a,uint32(r))
Fn13802(m,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
f:aA= *_i32(a,uint32(f))
P=aA-1
*_i32(a,uint32(f))=P
if P!=0{goto b
}
Fn13596(m,f)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
b:bu= *_i32(a,uint32(l1)+4)
A=l0+bu
bv=int32(*_u8(a,uint32(A)+9))
if bv==0{goto g
}
ac= *_i32(a,uint32(A))
bw= *_i32(a,uint32(ac))
ad=bw-1
*_i32(a,uint32(ac))=ad
if ad!=0{goto g
}
bx= *_i32(a,uint32(A))
Fn13802(m,bx)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
g:bz= *_i32(a,uint32(l0))
m.G0=e+16
return bz+56
m:C= *_i32(a,uint32(o))
ag=int32(*_u8(a,uint32(C)+8))
j=C
l=ag
goto n
c:bn= *_i32(a,uint32(l1)+32)
z=l0+bn
bo=int32(*_u8(a,uint32(z)+9))
if bo==0{goto h
}
aa= *_i32(a,uint32(z))
bp= *_i32(a,uint32(aa))
ab=bp-1
*_i32(a,uint32(aa))=ab
if ab!=0{goto h
}
bq= *_i32(a,uint32(z))
Fn13802(m,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
h:bs=int32(*_u8(a,uint32(l1)+27))
if bs==0{goto b
}
bt= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bt)+8)=1
goto b
d:h= *_i32(a,uint32(c))
aX= *_i32(a,uint32(h))
if uint32(aX)<2{goto u
}
W=Fn13279(m,h)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=W
aZ=int32(*_u8(a,uint32(h)+4))
if aZ&64!=0{t=W
goto i
}
a0= *_i32(a,uint32(h))
*_i32(a,uint32(h))=a0-1
a1= *_i32(a,uint32(c))
t=a1
i:a2= *_i32(a,uint32(l1)+8)
d=Fn12284(m,t,l0+a2,l0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if d==0{goto c
}
a4= *_i32(a,uint32(l1)+32)
u=l0+a4
a5=int32(*_u8(a,uint32(d)+9))
if a5==0{k=d
goto j
}
a6=int32(*_u8(a,uint32(d)+8))
if a6==10{goto v
}
w=d
w:bd= *_i32(a,uint32(w))
*_i32(a,uint32(e)+12)=bd
k=w
j:bA= *_i64(a,uint32(u))
be= *_i32(a,uint32(u)+8)
*_i32(a,uint32(k)+8)=be
*_i64(a,uint32(k))=bA
n=k
x:bf=int32(*_u8(a,uint32(l1)+27))
if bf==0{goto k
}
x= *_i32(a,uint32(n))
bg= *_i32(a,uint32(n)+4)
bh= *_i32(a,uint32(l1)+12)
y=l0+bh
Y= *_i32(a,uint32(n)+8)
*_i32(a,uint32(y)+8)=Y
*_i32(a,uint32(y)+4)=bg
*_i32(a,uint32(y))=x
if Y&65280==0{goto k
}
bi= *_i32(a,uint32(x))
*_i32(a,uint32(x))=bi+1
k:i= *_i32(a,uint32(e)+12)
if i==0{goto b
}
bj= *_i32(a,uint32(i))
Z=bj-1
*_i32(a,uint32(i))=Z
if Z==0{goto y
}
bl= *_i32(a,uint32(i)+4)
if bl&-1008!=0{goto b
}
Fn13207(m,i)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto b
o:c=j
goto d
p:E= *_i32(a,uint32(j))
F=E+8
G=int32(*_u8(a,uint32(E)+16))
if G==7{c=F
goto d
}
b=F
p=G
goto q
z:if uint32(p&255)<=2{goto A
}
Fn12279(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
V= *_i32(a,uint32(l1)+8)
aV=int32(*_u8(a,uint32(l0+V)+8))
if aV!=0{goto c
}
Fn12090(m,V,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto c
r:if H!=6{goto z
}
ah= *_i32(a,uint32(l1)+8)
ai= *_i32(a,uint32(l1)+32)
Fn12277(m,b,l0+ah,l0+ai,l1,l0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l1)+32)
q=l0+ak
al=int32(*_u8(a,uint32(q)+9))
if al==0{goto b
}
I= *_i32(a,uint32(q))
am= *_i32(a,uint32(I))
J=am-1
*_i32(a,uint32(I))=J
if J!=0{goto b
}
an= *_i32(a,uint32(q))
Fn13802(m,an)
a=m.M
ao=m.ExcPending
if ao==0{goto b
}
a:return 0
s:L=K
goto t
A:if l&255!=10{goto e
}
Q= *_i32(a,uint32(j))
aC= *_i32(a,uint32(Q)+24)
if aC==0{goto e
}
aD=Fn12087(m,Q)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=0{goto e
}
R= *_i32(a,uint32(l1)+8)
aF=int32(*_u8(a,uint32(l0+R)+8))
if aF==0{goto B
}
C:aH= *_i32(a,uint32(l1)+32)
s=l0+aH
aI=int32(*_u8(a,uint32(s)+9))
if aI==0{goto l
}
S= *_i32(a,uint32(s))
aJ= *_i32(a,uint32(S))
T=aJ-1
*_i32(a,uint32(S))=T
if T!=0{goto l
}
aK= *_i32(a,uint32(s))
Fn13802(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
l:aM=int32(*_u8(a,uint32(l1)+27))
if aM&6==0{goto b
}
aN= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aN)+8)=0
goto b
e:g=Fn13254(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(b))=g
aP=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if aP!=2{c=b
goto d
}
aQ= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aQ+1
Fn13870(m,8192,9041323,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(g))
U=aS-1
*_i32(a,uint32(g))=U
if U!=0{c=b
goto d
}
Fn13315(m,g)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto c
B:Fn12090(m,R,l0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto C
u:t=h
goto i
v:v= *_i32(a,uint32(d))
a7= *_i32(a,uint32(v)+24)
if a7!=0{goto D
}
X=v+8
bc=int32(*_u8(a,uint32(v)+17))
if bc==0{k=X
goto j
}
w=X
goto w
D:a8= *_i32(a,uint32(l0)+12)
a9= *_i32(a,uint32(a8)+4)
ba=Fn12092(m,d,u,2,int32(uint32(a9)>>31),e+12)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
n=ba
goto x
y:Fn13802(m,i)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto b
goto b
}
func Fn12328(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ax,ay,az,f,R,aA,p,S,T,aB,aC,b,U,V,aD,W int32
var c,X,aE,aF,q,aG,r,aH,aI,i,aJ,x,aK,aL,d,y int32
var aM,aN,aO,aP,j,Y,aQ,Z,aR,z,A,aS,aa,B,ab,s int32
var t,ac,aT,aU,ad,C,ae,D,u,af,aV,aW,aX,ag,ah,aY int32
var aZ,E,ai,a0,k,a1,a2,a3,a4,F,a5,a6,G,aj,a7,H int32
var a8,ak,a9,ba,bb,I,al,J,bc,bd,be,g,bf,bg,K,bh int32
var bi,bj,bk,bl,am,bm,L,bn,h,bo,bp,v,N,bq,an,br int32
var o,bs,O,bt,bu,P,ao,bv,l,bw,bx,by,bz,ap,bA,bB int32
var bC,bD,bE,bF,e,bG,aq,ar,as,bH,Q,at,bI,w,bJ,au int32
var bK,n,bL,av,bM,bN,bO,bP int32
var aw,bQ,bR int64
_,_=aO,a2
ax=m.G0
ay=m.G4
if ax-ay<65536{goto p
}
az=m.G0
f=az-16
m.G0=f
*_i32(a,uint32(l0))=l1
R=0
*_i32(a,uint32(f)+12)=R
aA= *_i32(a,uint32(l1)+4)
p=l0+aA
S= *_i32(a,uint32(l1)+32)
T=l0+S
aB=int32(*_u8(a,uint32(T)+8))
if aB==R{goto q
}
b=T
r:U=int32(*_u8(a,uint32(p)+8))
if U!=8{goto s
}
W=p
t:c= *_i32(a,uint32(W))
X= *_i32(a,uint32(c)+16)
aE= *_i32(a,uint32(l0)+40)
aF= *_i32(a,uint32(l1)+16)
q=aE+aF
aG= *_i32(a,uint32(q))
if X!=aG{l=c
goto c
}
r= *_i32(a,uint32(q)+4)
if 16<=r{goto u
}
if r<0{goto v
}
if r&4==0{l=c
goto c
}
H= *_i32(a,uint32(q)+8)
a8= *_i32(a,uint32(H)+28)
if a8&33554431!=0{goto w
}
ak=0
x:a9= *_i32(a,uint32(H))
I=ak
al=a9
y:J=c+al
bc=int32(*_u8(a,uint32(J)+8))
if bc==0{l=c
goto c
}
if I==0{g=J
goto g
}
bd=Fn12308(m,I,J,b,f+12,0,l0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
e=bd
e:bG=int32(*_u8(a,uint32(l1)+27))
if bG==0{goto b
}
if e==0{goto b
}
aq= *_i32(a,uint32(e)+8)
if aq&65280==0{w=e
goto h
}
if aq&255==10{goto z
}
Q=e
A:at= *_i32(a,uint32(Q))
bI= *_i32(a,uint32(at))
*_i32(a,uint32(at))=bI+1
w=Q
h:bR= *_i64(a,uint32(w))
bJ= *_i32(a,uint32(l1)+12)
au=l0+bJ
bK= *_i32(a,uint32(w)+8)
*_i32(a,uint32(au)+8)=bK
*_i64(a,uint32(au))=bR
b:n= *_i32(a,uint32(f)+12)
if n==0{goto d
}
bL= *_i32(a,uint32(n))
av=bL-1
*_i32(a,uint32(n))=av
if av==0{goto B
}
bN= *_i32(a,uint32(n)+4)
if bN&-1008!=0{goto d
}
Fn13207(m,n)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
d:bP= *_i32(a,uint32(l0))
m.G0=f+16
return bP+56
p:base.Wasm_trap_unreachable()
for{}
q:Fn12090(m,S,l0)
a=m.M
aC=m.ExcPending
if aC==0{b=28089048
goto r
}
a:return 0
c:bw= *_i32(a,uint32(l1)+8)
bx= *_i32(a,uint32(bw))
by=int32(*_u8(a,uint32(b)+8))
if by==10{goto C
}
ap=b
D:bA= *_i32(a,uint32(l0)+40)
bB= *_i32(a,uint32(l1)+16)
bC= *_i32(a,uint32(l)+20)
bD= *_i32(a,uint32(bC)+24)
bE=m.T0[bD].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,bx,ap,bA+bB)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
e=bE
goto e
g:bf=int32(*_u8(a,uint32(g)+9))
if bf==0{h=g
goto i
}
bg=int32(*_u8(a,uint32(g)+8))
if bg==10{goto E
}
L=g
F:bn= *_i32(a,uint32(L))
*_i32(a,uint32(f)+12)=bn
h=L
i:bo=int32(*_u8(a,uint32(b)+8))
if bo==10{goto G
}
v=b
H:N= *_i32(a,uint32(v))
bq= *_i32(a,uint32(v)+4)
an= *_i32(a,uint32(v)+8)
*_i32(a,uint32(h)+8)=an
*_i32(a,uint32(h)+4)=bq
*_i32(a,uint32(h))=N
if an&65280==0{o=h
goto j
}
br= *_i32(a,uint32(N))
*_i32(a,uint32(N))=br+1
o=h
j:bs=int32(*_u8(a,uint32(l1)+27))
if bs==0{goto b
}
O= *_i32(a,uint32(o))
bt= *_i32(a,uint32(o)+4)
bu= *_i32(a,uint32(l1)+12)
P=l0+bu
ao= *_i32(a,uint32(o)+8)
*_i32(a,uint32(P)+8)=ao
*_i32(a,uint32(P)+4)=bt
*_i32(a,uint32(P))=O
if ao&65280==0{goto b
}
bv= *_i32(a,uint32(O))
*_i32(a,uint32(O))=bv+1
goto b
k:ba= *_i32(a,uint32(l1)+8)
Fn12307(m,p,ba,l1,l0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
e=28089048
goto e
s:if U!=10{goto k
}
V= *_i32(a,uint32(p))
aD=int32(*_u8(a,uint32(V)+16))
if aD!=8{goto k
}
W=V+8
goto t
u:aH= *_i32(a,uint32(q)+8)
I=aH
al=r
goto y
v:aI= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(aI))
aJ= *_i32(a,uint32(c)+12)
if 1073741824<=uint32(aJ){goto I
}
d=c
y=X
J:aM= *_i32(a,uint32(y)+244)
if aM!=0{goto l
}
aN=int32(*_u8(a,uint32(y)+17))
if aN&128==0{goto l
}
aO=Fn13538(m,d)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
l:j= *_i32(a,uint32(d)+24)
if j!=0{goto K
}
L:af= *_i32(a,uint32(d)+16)
aV= *_i32(a,uint32(af)+244)
if aV!=0{l=d
goto c
}
aW=int32(*_u8(a,uint32(af)+17))
if aW&128==0{l=d
goto c
}
aX=int32(*_u8(a,uint32(b)+8))
if aX==10{goto M
}
aZ=int32(*_u8(a,uint32(b)+9))
if aZ==0{k=b
goto m
}
E=b
N:ai= *_i32(a,uint32(E))
a0= *_i32(a,uint32(ai))
*_i32(a,uint32(ai))=a0+1
k=E
m:a1= *_i32(a,uint32(d)+24)
a2=Fn13285(m,a1,i,k)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=int32(*_u8(a,uint32(l1)+27))
if a4==0{goto b
}
F= *_i32(a,uint32(k))
a5= *_i32(a,uint32(k)+4)
a6= *_i32(a,uint32(l1)+12)
G=l0+a6
aj= *_i32(a,uint32(k)+8)
*_i32(a,uint32(G)+8)=aj
*_i32(a,uint32(G)+4)=a5
*_i32(a,uint32(G))=F
if aj&65280==0{goto b
}
a7= *_i32(a,uint32(F))
*_i32(a,uint32(F))=a7+1
goto b
I:x=Fn13494(m,c)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if x==0{e=28089048
goto e
}
aL= *_i32(a,uint32(x)+16)
d=x
y=aL
goto J
K:Y= *_i32(a,uint32(j))
if 2<=uint32(Y){goto O
}
z=j
P:A= *_i32(a,uint32(z)+16)
aS= *_i32(a,uint32(z)+12)
aw= *_i64(a,uint32(i)+8)
aa= *_i32(a,uint32(A+(aS|base.I32_wrap_i64(aw))<<2))
if aa== -1{goto Q
}
B=aa+A
ab= *_i32(a,uint32(B)+24)
if ab==i{D=B
goto n
}
s=B
t=ab
R:bQ= *_i64(a,uint32(s)+16)
if bQ!=aw{goto f
}
if t==0{goto f
}
ac= *_i32(a,uint32(t)+16)
aT= *_i32(a,uint32(i)+16)
if ac!=aT{goto f
}
aU=Fn37983(m,t+20,i+20,ac)
a=m.M
if aU==0{D=s
goto n
}
f:ad= *_i32(a,uint32(s)+12)
if ad== -1{goto S
}
C=ad+A
ae= *_i32(a,uint32(C)+24)
if ae!=i{s=C
t=ae
goto R
}
D=C
n:u=D
o:if u!=0{g=u
goto g
}
goto L
O:aQ=int32(*_u8(a,uint32(j)+4))
if aQ&64==0{goto T
}
U:Z=Fn13279(m,j)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(d)+24)=Z
z=Z
goto P
T: *_i32(a,uint32(j))=Y-1
goto U
Q:u=0
goto o
S:u=0
goto o
M:ag= *_i32(a,uint32(b))
ah=ag+8
aY=int32(*_u8(a,uint32(ag)+17))
if aY!=0{E=ah
goto N
}
k=ah
goto m
w:ak=H
goto x
E:K= *_i32(a,uint32(g))
bh= *_i32(a,uint32(K)+24)
if bh!=0{goto V
}
am=K+8
bm=int32(*_u8(a,uint32(K)+17))
if bm==0{h=am
goto i
}
L=am
goto F
V:bi= *_i32(a,uint32(l0)+12)
bj= *_i32(a,uint32(bi)+4)
bk=Fn12092(m,g,b,8,int32(uint32(bj)>>31),f+12)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
o=bk
goto j
G:bp= *_i32(a,uint32(b))
v=bp+8
goto H
C:bz= *_i32(a,uint32(b))
ap=bz+8
goto D
z:ar= *_i32(a,uint32(e))
as=ar+8
bH=int32(*_u8(a,uint32(ar)+17))
if bH==0{w=as
goto h
}
Q=as
goto A
B:Fn13802(m,n)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto d
goto d
}
func Fn12785(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aT,l,aU,i,p,aV,b,V,W,aW,aX,X,aY,Y,aZ,Z int32
var aa,q,a0,ab,y,z,d,A,r,a1,B,C,n,ac,D,ad int32
var ae,af,E,a2,ag,ah,ai,a3,j,aj,a4,a5,ak,a6,al,a7 int32
var am,an,s,a8,ao,F,G,a9,ba,bb,H,bc,ap,I,aq,t int32
var u,ar,bd,be,as,J,at,K,L,g,au,bf,N,av,bg,bh int32
var k,bi,O,bj,aw,bk,ax,bl,bm,ay,bn,az,bo,bp,aA,aB int32
var bq,br,bs,aC,aD,bt,e,aE,bu,aF,aG,P,bv,bw,bx,by int32
var bz,bA,bB,bC,bD,f,bE,bF,bG,bH,bI,bJ,h,bK,Q,bL int32
var aH,bM,aI,bN,bO,bP,bQ,aJ,bR,aK,bS,bT,aL,aM,bU,bV int32
var bW,aN,aO,bX,v,bY,bZ,c int32
var o,b0,b1,aP,R,aQ,S,w,x,b2,b3,aR,b4,b5,T,b6 int64
var b7,b8 int64
var U,b9,aS float64
_,_,_,_,_=bo,br,bS,bV,b4
aT=m.G0
l=aT-16
m.G0=l
*_i32(a,uint32(l0))=l1
aU= *_i32(a,uint32(l1)+8)
i=l0+aU
p= *_i32(a,uint32(l1)+4)
aV=int32(*_u8(a,uint32(p)+8))
if aV==7{goto v
}
bF=int32(*_u8(a,uint32(l1)+16))
if bF&1==0{goto w
}
bI=Fn12784(m,p,i,l0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
h=bI
e:bK= *_i32(a,uint32(l1)+8)
Q=l0+bK
bL=int32(*_u8(a,uint32(Q)+9))
if bL==0{goto n
}
aH= *_i32(a,uint32(Q))
bM= *_i32(a,uint32(aH))
aI=bM-1
*_i32(a,uint32(aH))=aI
if aI!=0{goto n
}
bN= *_i32(a,uint32(Q))
Fn13802(m,bN)
a=m.M
bO=m.ExcPending
if bO!=0{goto b
}
n:bP= *(*int32)(unsafe.Add(a,_consts[39]))
if bP!=0{goto x
}
aJ=int32(*_u8(a,uint32(l1)+27))
if aJ!=18{goto y
}
if h!=0{goto z
}
bS=27830836
bT= *(*int32)(unsafe.Add(a,_consts[81]))
aL=bT-1
*(*int32)(unsafe.Add(a,_consts[81]))=aL
aM= *_i32(a,uint32(l1)+36)
if aL==0{goto A
}
B:bU=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if bU==1{v=aM
goto f
}
c=aM
a:m.G0=l+16
return c
f:bY=Fn12112(m,l0,v)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto b
}
c=bY
goto a
v:b= *_i32(a,uint32(p))
V=int32(*_u8(a,uint32(i)+8))
if V!=6{goto C
}
d= *_i32(a,uint32(i))
A=int32(*_i8(a,uint32(d)+20))
if 57<A{goto g
}
r= *_i32(a,uint32(d)+16)
if A<=47{goto D
}
E:B=d+20
C=l+8
n=0
ac=int32(*_u8(a,uint32(B)))
D=base.B2i32(ac==45)
ad=B+D
aP=int64(*_i8(a,uint32(ad)))
if base.B2i32(1<uint32(r))&base.B2i32(aP==48)!=0{j=n
goto d
}
if 19<r-D{j=n
goto d
}
R=aP-48
*_i64(a,uint32(C))=R
if ac==45{goto F
}
ae=1
G:if r!=ae{goto H
}
w=R
I:a3=int32(*_u8(a,uint32(B)))
if a3==45{goto J
}
if w<0{j=n
goto d
}
K:j=1
d:if j==0{goto g
}
x= *_i64(a,uint32(l)+8)
aj=0
a4=int32(*_u8(a,uint32(b)+8))
if a4&4!=0{goto L
}
al= *_i32(a,uint32(b)+16)
a7= *_i32(a,uint32(b)+12)
am= *_i32(a,uint32(al+(a7|base.I32_wrap_i64(x))<<2))
if am== -1{F=aj
goto i
}
an=am
M:s=an+al
b3= *_i64(a,uint32(s)+16)
if b3!=x{goto o
}
a8= *_i32(a,uint32(s)+24)
if a8!=0{goto o
}
G=s
p:g=G
j:au=1
bf=int32(*_u8(a,uint32(l1)+16))
if bf&au==0{goto N
}
if g==0{h=au
goto e
}
e=g
O:aE=int32(*_u8(a,uint32(e)+8))
if aE!=10{goto P
}
bE= *_i32(a,uint32(e))
e=bE+8
goto O
g:aR= *_i64(a,uint32(d)+8)
if aR==0{goto Q
}
T=aR
R:H= *_i32(a,uint32(b)+16)
bc= *_i32(a,uint32(b)+12)
ap= *_i32(a,uint32(H+(bc|base.I32_wrap_i64(T))<<2))
if ap== -1{goto S
}
I=ap+H
aq= *_i32(a,uint32(I)+24)
if aq==d{K=I
goto q
}
t=I
u=aq
T:b6= *_i64(a,uint32(t)+16)
if b6!=T{goto k
}
if u==0{goto k
}
ar= *_i32(a,uint32(u)+16)
bd= *_i32(a,uint32(d)+16)
if ar!=bd{goto k
}
be=Fn37983(m,u+20,d+20,ar)
a=m.M
if be==0{K=t
goto q
}
k:as= *_i32(a,uint32(t)+12)
if as== -1{goto U
}
J=as+H
at= *_i32(a,uint32(J)+24)
if at!=d{t=J
u=at
goto T
}
K=J
q:L=K
r:g=L
goto j
V:a9=Fn12782(m,b,i,l0)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
bb= *(*int32)(unsafe.Add(a,_consts[39]))
if bb==0{g=a9
goto j
}
h=0
goto e
C:if V!=4{goto V
}
o= *_i64(a,uint32(i))
*_i64(a,uint32(l)+8)=o
W=0
aW=int32(*_u8(a,uint32(b)+8))
if aW&4!=0{goto W
}
Y= *_i32(a,uint32(b)+16)
aZ= *_i32(a,uint32(b)+12)
Z= *_i32(a,uint32(Y+(aZ|base.I32_wrap_i64(o))<<2))
if Z== -1{y=W
goto l
}
aa=Z
X:q=aa+Y
b1= *_i64(a,uint32(q)+16)
if b1!=o{goto s
}
a0= *_i32(a,uint32(q)+24)
if a0!=0{goto s
}
z=q
t:g=z
goto j
l:z=y
goto t
W:b0=int64(*_u32(a,uint32(b)+20))
if uint64(o)<uint64(b0){goto Y
}
Z:z=0
goto t
Y:aX= *_i32(a,uint32(b)+16)
X=aX+base.I32_wrap_i64(o)<<4
aY=int32(*_u8(a,uint32(X)+8))
if aY!=0{y=X
goto l
}
goto Z
aa:y=W
goto l
s:ab= *_i32(a,uint32(q)+12)
if ab!= -1{aa=ab
goto X
}
goto aa
D:if A!=45{goto g
}
a1=int32(*_u8(a,uint32(d)+21))
if uint32((a1-58)&255)<246{goto g
}
goto E
F:ae=2
goto G
H:af=D^ -1+r
aQ=R
E=ad+1
ab:a2=int32(*_u8(a,uint32(E)))
ag=a2-48
if 9<uint32(ag&255){j=n
goto d
}
S=aQ*10+base.I64_extend_i32_u(ag)&255
*_i64(a,uint32(C))=S
ah=1
ai=af-ah
if ai!=0{af=ai
aQ=S
E=E+ah
goto ab
}
w=S
goto I
J:if w-1<0{j=n
goto d
}
*_i64(a,uint32(C))=0-w
goto K
i:G=F
goto p
L:b2=int64(*_u32(a,uint32(b)+20))
if uint64(x)<uint64(b2){goto ac
}
ad:G=0
goto p
ac:a5= *_i32(a,uint32(b)+16)
ak=a5+base.I32_wrap_i64(x)<<4
a6=int32(*_u8(a,uint32(ak)+8))
if a6!=0{F=ak
goto i
}
goto ad
ae:F=aj
goto i
o:ao= *_i32(a,uint32(s)+12)
if ao!= -1{an=ao
goto M
}
goto ae
b:return 0
Q:b4=Fn13772(m,d)
a=m.M
b5= *_i64(a,uint32(d)+8)
T=b5
goto R
S:L=0
goto r
U:L=0
goto r
N:N=0
if g==N{k=N
goto m
}
av=int32(*_u8(a,uint32(g)+8))
if uint32(av)<2{k=N
goto m
}
if av!=10{k=1
goto m
}
bg= *_i32(a,uint32(g))
bh=int32(*_u8(a,uint32(bg)+16))
k=base.B2i32(bh!=1)
m:bi= *_i32(a,uint32(l1)+8)
O=l0+bi
bj=int32(*_u8(a,uint32(O)+9))
if bj==0{goto u
}
aw= *_i32(a,uint32(O))
bk= *_i32(a,uint32(aw))
ax=bk-1
*_i32(a,uint32(aw))=ax
if ax!=0{goto u
}
bl= *_i32(a,uint32(O))
Fn13802(m,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
u:ay=int32(*_u8(a,uint32(l1)+27))
if ay!=18{goto af
}
if k!=0{goto ag
}
bo=27830836
bp= *(*int32)(unsafe.Add(a,_consts[81]))
aA=bp-1
*(*int32)(unsafe.Add(a,_consts[81]))=aA
aB= *_i32(a,uint32(l1)+36)
if aA==0{goto ah
}
ai:bq=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if bq==1{v=aB
goto f
}
c=aB
goto a
aj:if k==0{goto ak
}
br=27830836
bs= *(*int32)(unsafe.Add(a,_consts[81]))
aC=bs-1
*(*int32)(unsafe.Add(a,_consts[81]))=aC
aD= *_i32(a,uint32(l1)+36)
if aC==0{goto al
}
am:bt=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if bt==1{v=aD
goto f
}
c=aD
goto a
af:if ay==34{goto aj
}
bn= *_i32(a,uint32(l1)+12)
if k!=0{goto an
}
az=2
ao: *_i32(a,uint32(l0+bn)+8)=az
c=l1+28
goto a
an:az=3
goto ao
ag:c=l1+56
goto a
ah: *(*int32)(unsafe.Add(a,_consts[81]))=65536
m.Gophper.Yield(m)
a=m.M
goto ai
ak:c=l1+56
goto a
al: *(*int32)(unsafe.Add(a,_consts[81]))=65536
m.Gophper.Yield(m)
a=m.M
goto am
P:switch aE-3{case 0:goto h
case 1:goto ap
case 2:goto aq
case 3:goto ar
case 4:goto as
case 5:goto at
case 6:goto au
default:}
av:f=0
c:h=f^1
goto e
au:bD= *_i32(a,uint32(e))
b8= *_i64(a,uint32(bD)+8)
f=base.B2i32(b8!=0)
goto c
at:by= *_i32(a,uint32(e))
bz= *_i32(a,uint32(by)+20)
bA= *_i32(a,uint32(bz)+72)
if bA==3658{goto aw
}
bB=Fn13669(m,e)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
f=bB
goto c
as:bw= *_i32(a,uint32(e))
bx= *_i32(a,uint32(bw)+24)
f=base.B2i32(bx!=0)
goto c
h:f=1
goto c
ar:aF= *_i32(a,uint32(e))
aG= *_i32(a,uint32(aF)+16)
if 1<uint32(aG){goto h
}
P=0
if aG==P{f=P
goto c
}
bv=int32(*_u8(a,uint32(aF)+20))
if bv==48{f=P
goto c
}
goto h
aq:U= *_f64(a,uint32(e))
if base.F64_ne(U,U)!=0{goto ax
}
aS=U
ay:if base.F64_ne(aS,float64(0))!=0{goto h
}
goto av
ap:b7= *_i64(a,uint32(e))
f=base.B2i32(b7!=0)
goto c
ax:Fn13644(m,18)
a=m.M
bu=m.ExcPending
if bu!=0{goto b
}
b9= *_f64(a,uint32(e))
aS=b9
goto ay
aw:f=1
goto c
w:bG=Fn12783(m,p,i,l0)
a=m.M
bH=m.ExcPending
if bH!=0{goto b
}
h=bG
goto e
x:bQ= *_i32(a,uint32(l0))
c=bQ
goto a
az:if h==0{goto aA
}
bV=27830836
bW= *(*int32)(unsafe.Add(a,_consts[81]))
aN=bW-1
*(*int32)(unsafe.Add(a,_consts[81]))=aN
aO= *_i32(a,uint32(l1)+36)
if aN==0{goto aB
}
aC:bX=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if bX!=1{c=aO
goto a
}
v=aO
goto f
y:if aJ==34{goto az
}
bR= *_i32(a,uint32(l1)+12)
if h!=0{goto aD
}
aK=2
aE: *_i32(a,uint32(l0+bR)+8)=aK
c=l1+28
goto a
aD:aK=3
goto aE
z:c=l1+56
goto a
A: *(*int32)(unsafe.Add(a,_consts[81]))=65536
m.Gophper.Yield(m)
a=m.M
goto B
aA:c=l1+56
goto a
aB: *(*int32)(unsafe.Add(a,_consts[81]))=65536
m.Gophper.Yield(m)
a=m.M
goto aC
}
func Fn12841(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aF,aG,aH,g,b,c,aI,t,aJ,aK,E,u,aL,aM,v,aN int32
var aO,aP,F,h,aQ,o,p,k,aR,aS,G,aT,aU,H,w,I int32
var aV,J,K,L,N,i,O,P,q,Q,R,S,T,x,U,V int32
var W,X,y,Y,Z,aa,l,ab,ac,ad,aW,aX,r,ae,af,z int32
var A,ag,ah,ai,aj,ak,d,al,f,am,an,B,aY,aZ,ao,a0 int32
var a1,a2,a3,a4,ap,a5,a6,aq,n,ar,a7,as,a8,at,a9,ba int32
var au,C,bb,bc,bd,e,av,be,aw,ax,bf,bg,bh,ay,bi,bj int32
var bk,bl,bm,j,bn,az,bo,aA,bp,aB,bq,aC,aD,br,bs,D int32
var bt,aE,s int32
var bu,bv,bw,bx int64
_,_,_,_=a3,bd,bf,bj
aF=m.G0
aG=m.G4
if aF-aG<65536{goto l
}
aH=m.G0
g=aH-16
m.G0=g
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0))=l1
aI= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+4)=aI
t= *_i32(a,uint32(c)+4)
if t&536872960==0{goto e
}
if t&2048!=0{goto m
}
E=t
n:u= *(*int32)(unsafe.Add(a,_consts[39]))
if E&536870912==0{v=u
goto f
}
if u!=0{v=u
goto f
}
Fn12069(m,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *(*int32)(unsafe.Add(a,_consts[39]))
v=aM
f:if v==0{goto e
}
aN=int32(*_u8(a,uint32(l1)+27))
if aN&6!=0{goto o
}
p: *_i32(a,uint32(g)+8)=0
q:aq= *_i32(a,uint32(b)+28)
if aq!=0{goto r
}
s:C= *_i32(a,uint32(b)+24)
if C&134479872!=0{goto t
}
*(*int32)(unsafe.Add(a,_consts[83]))=b
b:bm=int32(*_u8(a,uint32(g)+9))
if bm==0{goto c
}
j= *_i32(a,uint32(g))
bn= *_i32(a,uint32(j))
az=bn-1
*_i32(a,uint32(j))=az
if az==0{goto u
}
aA= *_i32(a,uint32(j)+4)
if aA==26{goto v
}
aC=j
aD=aA
w:if aD&-1008!=0{goto c
}
Fn13207(m,aC)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
c:bs= *(*int32)(unsafe.Add(a,_consts[39]))
if bs!=0{goto x
}
s=l1+28
d:m.G0=g+16
return s
l:base.Wasm_trap_unreachable()
for{}
e:aP=int32(*_u8(a,uint32(c)))
if aP==2{goto y
}
*(*int32)(unsafe.Add(a,_consts[84]))=b
*_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(g)+8)=1
a1= *_i32(a,uint32(c)+56)
m.T0[a1].(func(*base.Module,int32,int32))(m,b,g)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=27830836
a4= *(*int32)(unsafe.Add(a,_consts[81]))
ap=a4-1
*(*int32)(unsafe.Add(a,_consts[81]))=ap
if ap==0{goto z
}
A:a5=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if a5==1{goto B
}
C: *(*int32)(unsafe.Add(a,_consts[84]))=l0
goto q
m:Fn12067(m,c)
a=m.M
aJ=m.ExcPending
if aJ==0{aK= *_i32(a,uint32(c)+4)
E=aK
goto n
}
a:return 0
o:aO= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aO)+8)=0
goto p
y: *_i32(a,uint32(b)+32)=l0
*_i64(a,uint32(b)+4)=0
F= *_i32(a,uint32(c)+68)
*_i32(a,uint32(b))=F
h= *_i32(a,uint32(b)+28)
aQ= *_i32(a,uint32(c)+20)
if uint32(aQ)<uint32(h){goto D
}
aX=int32(*_u8(a,uint32(c)+5))
if aX&1!=0{goto g
}
*_i32(a,uint32(b))=F+h*28
g:r= *_i32(a,uint32(c)+60)
if uint32(r)<=uint32(h){goto h
}
ae=b+h<<4+48
af=r-h
z=af&7
if z!=0{goto E
}
aj=ae
ak=af
F:if 4294967288<uint32(h-r){goto h
}
d=aj
al=ak
G:f=0
*_i32(a,uint32(d+120))=f
*_i32(a,uint32(d+104))=f
*_i32(a,uint32(d+88))=f
*_i32(a,uint32(d+72))=f
*_i32(a,uint32(d+56))=f
*_i32(a,uint32(d+40))=f
*_i32(a,uint32(d+24))=f
am=8
*_i32(a,uint32(d+am))=f
an=al-am
if an!=0{d=d+128
al=an
goto G
}
h:B= *_i32(a,uint32(c)+36)
if B&1!=0{goto H
}
ao=B
I: *(*int32)(unsafe.Add(a,_consts[84]))=b
*_i32(a,uint32(b)+40)=ao
a0= *_i32(a,uint32(b))
s=a0|1
goto d
D:o= *_i32(a,uint32(b)+28)
p= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(p)+20)
aR=int32(*_u8(a,uint32(p)+5))
if aR&1==0{goto J
}
K:G=o<<4
aT= *_i32(a,uint32(p)+44)
aU= *_i32(a,uint32(p)+60)
H=aT+aU
if k==H{goto L
}
K=b+G
L=(H-k)<<4
if k+1==o{goto M
}
N=o-k
i=K
O=0
P=N& -2
N:q=i+L
Q=40
R=i+Q
S= *_i32(a,uint32(R))
*_i32(a,uint32(q+Q))=S
T=0
*_i32(a,uint32(R))=T
x=32
bu= *_i64(a,uint32(i+x))
*_i64(a,uint32(q+x))=bu
U=24
V=i+U
W= *_i32(a,uint32(V))
*_i32(a,uint32(q+U))=W
X=16
bv= *_i64(a,uint32(i+X))
*_i64(a,uint32(q+X))=bv
*_i32(a,uint32(V))=T
y=W|(O|S)
Y=i-x
Z=P-2
if Z!=0{i=Y
O=y
P=Z
goto N
}
if N&1==0{ad=y
goto O
}
aa=y
l=Y+32
P:ab=L+l
ac= *_i32(a,uint32(l)+8)
*_i32(a,uint32(ab)+8)=ac
bw= *_i64(a,uint32(l))
*_i64(a,uint32(ab))=bw
*_i32(a,uint32(l)+8)=0
ad=aa|ac
O:if ad&65280==0{goto i
}
Q:aW= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=aW|524288
i:goto g
J:aS= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aS+k*28
goto K
L:w=b+G+41
I=k-o
R:aV=int32(*_u8(a,uint32(w)))
if aV!=0{goto Q
}
J=I+1
if J!=0{w=w-16
I=J
goto R
}
goto i
M:aa=0
l=K+32
goto P
E:A=ae
ag=z
S: *_i32(a,uint32(A+8))=0
ah=A+16
ai=ag-1
if ai!=0{A=ah
ag=ai
goto S
}
aj=ah
ak=r-h-z
goto F
H:aY= *(*int32)(unsafe.Add(a,_consts[85]))
aZ= *_i32(a,uint32(aY+B))
ao=aZ
goto I
z: *(*int32)(unsafe.Add(a,_consts[81]))=65536
m.Gophper.Yield(m)
a=m.M
goto A
B:Fn12099(m,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto C
r:n=b+48
ar=aq
T:a7=int32(*_u8(a,uint32(n+9)))
if a7==0{goto j
}
as= *_i32(a,uint32(n))
a8= *_i32(a,uint32(as))
at=a8-1
*_i32(a,uint32(as))=at
if at!=0{goto j
}
a9= *_i32(a,uint32(n))
Fn13802(m,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
j:au=ar-1
if au!=0{n=n+16
ar=au
goto T
}
goto s
t:if C&134217728!=0{goto U
}
V:if C&262144!=0{goto W
}
*(*int32)(unsafe.Add(a,_consts[83]))=b
goto b
U:bb= *_i32(a,uint32(b)+44)
Fn12107(m,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto V
W:bd=28089384
e= *(*int32)(unsafe.Add(a,_consts[86]))
av= *_i32(a,uint32(e)+8)
*(*int32)(unsafe.Add(a,_consts[86]))=av
bx= *_i64(a,uint32(av))
*(*int64)(unsafe.Add(a,_consts[83]))=bx
be= *_i32(a,uint32(e)+4)
aw=be-e
if aw==16384{goto X
}
ay= *(*int32)(unsafe.Add(a,_consts[87]))
if 31<uint32(ay){goto k
}
bi= *(*int32)(unsafe.Add(a,_consts[88]))
if aw!=bi{goto k
}
bj=28090640
bk= *(*int32)(unsafe.Add(a,_consts[89]))
*_i32(a,uint32(e)+8)=bk
*(*int32)(unsafe.Add(a,_consts[87]))=ay+1
*(*int32)(unsafe.Add(a,_consts[89]))=e
goto b
X:ax= *(*int32)(unsafe.Add(a,_consts[90]))
if uint32(ax)<=31{goto Y
}
Fn11415(m,e)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto b
Y:bf=28090648
bg= *(*int32)(unsafe.Add(a,_consts[91]))
*_i32(a,uint32(e)+8)=bg
*(*int32)(unsafe.Add(a,_consts[90]))=ax+1
*(*int32)(unsafe.Add(a,_consts[91]))=e
goto b
k:Fn11415(m,e)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto b
u:Fn13802(m,j)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto c
v:bp=int32(*_u8(a,uint32(j)+17))
if bp&2==0{goto c
}
aB= *_i32(a,uint32(j)+8)
bq= *_i32(a,uint32(aB)+4)
aC=aB
aD=bq
goto w
x:D= *_i32(a,uint32(l0))
bt=int32(*_u8(a,uint32(D)+24))
if bt==149{s=D
goto d
}
*(*int32)(unsafe.Add(a,_consts[92]))=D
aE=28089832
*_i32(a,uint32(l0))=aE
s=aE
goto d
}
func Fn12990(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aA,e,aB,c,k,t,f,u,aC,D,v,E,l,n,F,aD int32
var aE,G,w,H,x,g,I,aF,J,aG,aH,K,L,aI,aJ,aK int32
var N,O,aL,aM,P,aN,aO,Q,aP,R,aQ,S,T,o,aR,U int32
var y,h,V,aS,W,aT,aU,X,Y,aV,aW,aX,Z,aa,aY,i int32
var z,aZ,ab,A,ac,p,q,ad,a0,a1,ae,B,af,C,j,ag int32
var a2,ah,a3,a4,ai,aj,a5,a6,a7,ak,al,a8,am,a9,r,an int32
var ba,ao,bb,ap,bc,bd,be,aq,bf,bg,ar,as,bh,bi,at,au int32
var bj,av,bk,bl,aw,ax,bm,bn,bo,d,bp,bq,b int32
var ay,br,s,bs,bt,az,bu int64
_,_,_,_,_,_,_,_=aG,aJ,aT,aW,a3,a6,bf,bk
aA=m.G0
e=aA-16
m.G0=e
aB= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(aB))
k= *_i32(a,uint32(l1)+4)
t=int32(*_u8(a,uint32(k)+8))
if t==6{goto p
}
aM= *_i32(a,uint32(l1)+16)
if aM!=0{goto q
}
if uint32(t)<=2{goto r
}
*_i32(a,uint32(l0))=l1
am= *_i32(a,uint32(c)+20)
if am==0{goto c
}
a9= *_i32(a,uint32(c)+16)
r=a9+24
an=am<<5
s:ba=int32(*_u8(a,uint32(r-16)))
if ba==0{goto g
}
ao= *_i32(a,uint32(r))
*_i32(a,uint32(e))=ao
bb= *_i32(a,uint32(ao)+4)
if bb&64!=0{goto t
}
ap=262
u: *_i32(a,uint32(e)+8)=ap
bc=Fn13685(m,k,e)
a=m.M
bd=m.ExcPending
if bd!=0{goto h
}
if bc!=0{goto g
}
be= *(*int32)(unsafe.Add(a,_consts[39]))
if be!=0{goto i
}
aq=int32(*_u8(a,uint32(l1)+27))
if aq==18{goto v
}
if aq==34{goto w
}
bi= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bi)+8)=3
b=l1+28
a:m.G0=e+16
return b
b:bp=Fn12112(m,l0,d)
a=m.M
bq=m.ExcPending
if bq!=0{goto h
}
b=bp
goto a
p:f= *_i32(a,uint32(k))
u= *_i32(a,uint32(c)+16)
aC= *_i32(a,uint32(c)+12)
ay= *_i64(a,uint32(f)+8)
D= *_i32(a,uint32(u+(aC|base.I32_wrap_i64(ay))<<2))
if D== -1{goto x
}
v=D+u
E= *_i32(a,uint32(v)+24)
if E==f{x=v
goto j
}
l=v
n=E
y:br= *_i64(a,uint32(l)+16)
if br!=ay{goto d
}
if n==0{goto d
}
F= *_i32(a,uint32(n)+16)
aD= *_i32(a,uint32(f)+16)
if F!=aD{goto d
}
aE=Fn37983(m,n+20,f+20,F)
a=m.M
if aE==0{x=l
goto j
}
d:G= *_i32(a,uint32(l)+12)
if G== -1{goto z
}
w=G+u
H= *_i32(a,uint32(w)+24)
if H!=f{l=w
n=H
goto y
}
x=w
j:g=x
k:I=int32(*_u8(a,uint32(l1)+27))
if I!=18{goto A
}
if g!=0{goto B
}
aG=27830836
aH= *(*int32)(unsafe.Add(a,_consts[81]))
K=aH-1
*(*int32)(unsafe.Add(a,_consts[81]))=K
L= *_i32(a,uint32(l1)+36)
if K==0{goto C
}
D:aI=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if aI!=1{b=L
goto a
}
d=L
goto b
x:g=0
goto k
z:g=0
goto k
E:if g==0{goto F
}
aJ=27830836
aK= *(*int32)(unsafe.Add(a,_consts[81]))
N=aK-1
*(*int32)(unsafe.Add(a,_consts[81]))=N
O= *_i32(a,uint32(l1)+36)
if N==0{goto G
}
H:aL=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if aL==1{d=O
goto b
}
b=O
goto a
A:if I==34{goto E
}
aF= *_i32(a,uint32(l1)+12)
if g!=0{goto I
}
J=2
J: *_i32(a,uint32(l0+aF)+8)=J
b=l1+28
goto a
I:J=3
goto J
B:b=l1+56
goto a
C: *(*int32)(unsafe.Add(a,_consts[81]))=65536
m.Gophper.Yield(m)
a=m.M
goto D
F:b=l1+56
goto a
G: *(*int32)(unsafe.Add(a,_consts[81]))=65536
m.Gophper.Yield(m)
a=m.M
goto H
i:bo= *_i32(a,uint32(l0))
b=bo
goto a
c:bj= *(*int32)(unsafe.Add(a,_consts[39]))
if bj!=0{goto i
}
av=int32(*_u8(a,uint32(l1)+27))
if av!=18{goto K
}
bk=27830836
bl= *(*int32)(unsafe.Add(a,_consts[81]))
aw=bl-1
*(*int32)(unsafe.Add(a,_consts[81]))=aw
ax= *_i32(a,uint32(l1)+36)
if aw==0{goto L
}
M:bm=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if bm==1{d=ax
goto b
}
b=ax
goto a
N: *_i32(a,uint32(l0))=l1
goto c
q:if t!=4{goto N
}
s= *_i64(a,uint32(k))
P=0
aN=int32(*_u8(a,uint32(c)+8))
if aN&4!=0{goto O
}
R= *_i32(a,uint32(c)+16)
aQ= *_i32(a,uint32(c)+12)
S= *_i32(a,uint32(R+(aQ|base.I32_wrap_i64(s))<<2))
if S== -1{y=P
goto e
}
T=S
P:o=T+R
bt= *_i64(a,uint32(o)+16)
if bt!=s{goto l
}
aR= *_i32(a,uint32(o)+24)
if aR!=0{goto l
}
h=o
m:V=int32(*_u8(a,uint32(l1)+27))
if V!=18{goto Q
}
if h!=0{goto R
}
aT=27830836
aU= *(*int32)(unsafe.Add(a,_consts[81]))
X=aU-1
*(*int32)(unsafe.Add(a,_consts[81]))=X
Y= *_i32(a,uint32(l1)+36)
if X==0{goto S
}
T:aV=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if aV==1{d=Y
goto b
}
b=Y
goto a
e:h=y
goto m
O:bs=int64(*_u32(a,uint32(c)+20))
if uint64(s)<uint64(bs){goto U
}
V:h=0
goto m
U:aO= *_i32(a,uint32(c)+16)
Q=aO+base.I32_wrap_i64(s)<<4
aP=int32(*_u8(a,uint32(Q)+8))
if aP!=0{y=Q
goto e
}
goto V
W:y=P
goto e
l:U= *_i32(a,uint32(o)+12)
if U!= -1{T=U
goto P
}
goto W
X:if h==0{goto Y
}
aW=27830836
aX= *(*int32)(unsafe.Add(a,_consts[81]))
Z=aX-1
*(*int32)(unsafe.Add(a,_consts[81]))=Z
aa= *_i32(a,uint32(l1)+36)
if Z==0{goto Z
}
aa:aY=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if aY==1{d=aa
goto b
}
b=aa
goto a
Q:if V==34{goto X
}
aS= *_i32(a,uint32(l1)+12)
if h!=0{goto ab
}
W=2
ac: *_i32(a,uint32(l0+aS)+8)=W
b=l1+28
goto a
ab:W=3
goto ac
R:b=l1+56
goto a
S: *(*int32)(unsafe.Add(a,_consts[81]))=65536
m.Gophper.Yield(m)
a=m.M
goto T
Y:b=l1+56
goto a
Z: *(*int32)(unsafe.Add(a,_consts[81]))=65536
m.Gophper.Yield(m)
a=m.M
goto aa
r:i= *(*int32)(unsafe.Add(a,_consts[93]))
z= *_i32(a,uint32(c)+16)
aZ= *_i32(a,uint32(c)+12)
az= *_i64(a,uint32(i)+8)
ab= *_i32(a,uint32(z+(aZ|base.I32_wrap_i64(az))<<2))
if ab== -1{goto ad
}
A=ab+z
ac= *_i32(a,uint32(A)+24)
if ac==i{C=A
goto n
}
p=A
q=ac
ae:bu= *_i64(a,uint32(p)+16)
if bu!=az{goto f
}
if q==0{goto f
}
ad= *_i32(a,uint32(q)+16)
a0= *_i32(a,uint32(i)+16)
if ad!=a0{goto f
}
a1=Fn37983(m,q+20,i+20,ad)
a=m.M
if a1==0{C=p
goto n
}
f:ae= *_i32(a,uint32(p)+12)
if ae== -1{goto af
}
B=ae+z
af= *_i32(a,uint32(B)+24)
if af!=i{p=B
q=af
goto ae
}
C=B
n:j=C
o:ag=int32(*_u8(a,uint32(l1)+27))
if ag!=18{goto ag
}
if j!=0{goto ah
}
a3=27830836
a4= *(*int32)(unsafe.Add(a,_consts[81]))
ai=a4-1
*(*int32)(unsafe.Add(a,_consts[81]))=ai
aj= *_i32(a,uint32(l1)+36)
if ai==0{goto ai
}
aj:a5=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if a5==1{d=aj
goto b
}
b=aj
goto a
ad:j=0
goto o
af:j=0
goto o
ak:if j==0{goto al
}
a6=27830836
a7= *(*int32)(unsafe.Add(a,_consts[81]))
ak=a7-1
*(*int32)(unsafe.Add(a,_consts[81]))=ak
al= *_i32(a,uint32(l1)+36)
if ak==0{goto am
}
an:a8=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if a8==1{d=al
goto b
}
b=al
goto a
ag:if ag==34{goto ak
}
a2= *_i32(a,uint32(l1)+12)
if j!=0{goto ao
}
ah=2
ap: *_i32(a,uint32(l0+a2)+8)=ah
b=l1+28
goto a
ao:ah=3
goto ap
ah:b=l1+56
goto a
ai: *(*int32)(unsafe.Add(a,_consts[81]))=65536
m.Gophper.Yield(m)
a=m.M
goto aj
al:b=l1+56
goto a
am: *(*int32)(unsafe.Add(a,_consts[81]))=65536
m.Gophper.Yield(m)
a=m.M
goto an
v:b=l1+56
goto a
g:at=32
au=an-at
if au!=0{r=r+at
an=au
goto s
}
goto c
t:ap=6
goto u
h:return 0
w:bf=27830836
bg= *(*int32)(unsafe.Add(a,_consts[81]))
ar=bg-1
*(*int32)(unsafe.Add(a,_consts[81]))=ar
as= *_i32(a,uint32(l1)+36)
if ar==0{goto aq
}
ar:bh=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if bh==1{d=as
goto b
}
b=as
goto a
aq: *(*int32)(unsafe.Add(a,_consts[81]))=65536
m.Gophper.Yield(m)
a=m.M
goto ar
as:bn= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bn)+8)=2
b=l1+28
goto a
K:if av!=34{goto as
}
b=l1+56
goto a
L: *(*int32)(unsafe.Add(a,_consts[81]))=65536
m.Gophper.Yield(m)
a=m.M
goto M
}
func Fn13656(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,B,C,D,E,f,F,b,G,H,c,q,r,I,d,g int32
var s,h,J,K,t,L,N,O,P,u,Q,R,S,T,U,V int32
var W,X,Y,Z,aa,v,ab,ac,ad,w,ae,af,i,ag,e,ah int32
var j,k,x,ai,aj,l,n,y,ak,al,am,an,o,p,z,ao int64
var ap int64
var aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB float64
A=m.G0
B=m.G4
if A-B<65536{goto j
}
C=m.G0
m.G0=C-32
D=int32(*_u8(a,uint32(l2)+8))
E=int32(*_u8(a,uint32(l1)+8))
f=D|E<<4&240
if f!=68{goto k
}
j= *_i64(a,uint32(l2))
k= *_i64(a,uint32(l1))
x=k+j
if base.B2i32(j<0)!=base.B2i32(x<k){goto l
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=x
e=0
c:ah=m.G0
m.G0=ah+32
return e
j:base.Wasm_trap_unreachable()
for{}
m:Fn13657(m,l0,l1,l2)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
e=0
goto c
e:F=m.G0
b=F-32
m.G0=b
G=int32(*_u8(a,uint32(l1)+8))
if G==10{goto n
}
c=l1
o:q=int32(*_u8(a,uint32(l2)+8))
if q==10{goto p
}
d=l2
g=q
q:s=int32(*_u8(a,uint32(c)+8))
h=(s<<4|g)&255
if h!=68{goto r
}
l= *_i64(a,uint32(d))
n= *_i64(a,uint32(c))
y=n+l
if base.B2i32(l<0)!=base.B2i32(y<n){goto s
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=y
a:i=0
f:m.G0=b+32
e=i
goto c
t:if f==119{goto m
}
goto e
u:at= *_f64(a,uint32(l1))
aj= *_i64(a,uint32(l2))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_add(at,base.F64_convert_i64_s(aj))
e=0
goto c
v:as= *_f64(a,uint32(l2))
ai= *_i64(a,uint32(l1))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_add(as,base.F64_convert_i64_s(ai))
e=0
goto c
w:aq= *_f64(a,uint32(l2))
ar= *_f64(a,uint32(l1))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_add(ar,aq)
e=0
goto c
k:switch f-69{case 0:goto v
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto e
case 15:goto u
case 16:goto w
default:goto t
}
l: *_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_add(base.F64_convert_i64_s(k),base.F64_convert_i64_s(j))
e=0
goto c
n:H= *_i32(a,uint32(l1))
c=H+8
goto o
p:r= *_i32(a,uint32(l2))
I=int32(*_u8(a,uint32(r)+16))
d=r+8
g=I
goto q
x:Fn13657(m,l0,c,d)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
goto a
g:if s!=8{goto h
}
J= *_i32(a,uint32(c))
K= *_i32(a,uint32(J)+20)
t= *_i32(a,uint32(K)+92)
if t==0{goto h
}
L=m.T0[t].(func(*base.Module,int32,int32,int32,int32)int32)(m,1,l0,c,d)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L!=0{goto d
}
goto a
y:if h==119{goto x
}
goto g
z:ax= *_f64(a,uint32(c))
al= *_i64(a,uint32(d))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_add(ax,base.F64_convert_i64_s(al))
goto a
A:aw= *_f64(a,uint32(d))
ak= *_i64(a,uint32(c))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_add(aw,base.F64_convert_i64_s(ak))
goto a
B:au= *_f64(a,uint32(d))
av= *_f64(a,uint32(c))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_add(av,au)
goto a
r:switch h-69{case 0:goto A
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto g
case 15:goto z
case 16:goto B
default:goto y
}
s: *_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_add(base.F64_convert_i64_s(n),base.F64_convert_i64_s(l))
goto a
d:S=int32(*_u8(a,uint32(c)+8))
if S&254==4{goto C
}
U=Fn13658(m,c,b+16)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if U== -1{goto D
}
E:W=int32(*_u8(a,uint32(d)+8))
if W&254==4{goto F
}
Y=Fn13658(m,d,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if Y!= -1{goto i
}
D:Fn13659(m,9510954,c,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
v= -1
if l0==c{i=v
goto f
}
*_i32(a,uint32(l0)+8)=0
i=v
goto f
h:if g&255!=8{goto d
}
O= *_i32(a,uint32(d))
P= *_i32(a,uint32(O)+20)
u= *_i32(a,uint32(P)+92)
if u==0{goto d
}
Q=m.T0[u].(func(*base.Module,int32,int32,int32,int32)int32)(m,1,l0,c,d)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if Q==0{goto a
}
goto d
b:return 0
i:if l0==c{goto G
}
H:ac=int32(*_u8(a,uint32(b)+8))
ad=int32(*_u8(a,uint32(b)+24))
w=ac|ad<<4&240
if w!=68{goto I
}
o= *_i64(a,uint32(b))
p= *_i64(a,uint32(b)+16)
z=p+o
if base.B2i32(o<0)==base.B2i32(z<p){goto J
}
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_add(base.F64_convert_i64_s(p),base.F64_convert_i64_s(o))
goto a
C:am= *_i64(a,uint32(c))
T= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+24)=T
*_i64(a,uint32(b)+16)=am
goto E
F:an= *_i64(a,uint32(d))
X= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=X
*_i64(a,uint32(b))=an
goto i
G:Fn13803(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
goto H
J: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=z
goto a
K:base.Wasm_trap_unreachable()
for{}
L:Fn13657(m,l0,b+16,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
goto a
M: *_i32(a,uint32(l0)+8)=5
aB= *_f64(a,uint32(b)+16)
ap= *_i64(a,uint32(b))
*_f64(a,uint32(l0))=base.F64_add(aB,base.F64_convert_i64_s(ap))
goto a
N: *_i32(a,uint32(l0)+8)=5
aA= *_f64(a,uint32(b))
ao= *_i64(a,uint32(b)+16)
*_f64(a,uint32(l0))=base.F64_add(aA,base.F64_convert_i64_s(ao))
goto a
O: *_i32(a,uint32(l0)+8)=5
ay= *_f64(a,uint32(b)+16)
az= *_f64(a,uint32(b))
*_f64(a,uint32(l0))=base.F64_add(ay,az)
goto a
I:switch w-69{case 0:goto N
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto K
case 15:goto M
case 16:goto O
default:goto L
}
}
func Fn13800(m*base.Module,l0 float64,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,aO,j,aP,e,aQ,R,k,b,aR,d,aS,S,t,aT,T int32
var U,aU,aV,l,n,V,aW,aX,aY,aZ,c,W,X,i,a0,Y int32
var Z,u,aa,v,ab,ac,ad,a1,ae,af,ag,w,ah,x,ai,aj int32
var ak,al,a2,f,am,y,z,an,ao,A,ap,aq,B,ar,as,C int32
var at,D,au,E,av,aw,ax,F,G,ay,H,az,aA,aB,aC,aD int32
var g,o,a3,a4,I,aE,a5,aF,aG,J,aH,K,aI,aJ,aK,L int32
var a6,a7,h,N,O,aL,a8,a9,P,p,Q,aM,ba,bb,bc,q int32
var r,aN,bd,be int32
_,_,_=aQ,aT,aU
s=l2
aO=l3
j=0
aP=m.G0
e=aP-16
m.G0=e
aQ=base.B2i32(l1<j)
if l1<j{goto g
}
R=2
h:if l1<j{goto i
}
k=l1
j:b=Fn13798(m,l0,R,k,e+12,e+11,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto c
}
d= *_i32(a,uint32(e)+12)
if d==9999{goto k
}
aY=int32(*_u8(a,uint32(e)+11))
if aY==1{goto l
}
c=l4
m:if 0<=d{goto n
}
if 4294967292<uint32(d){goto o
}
X=45
i=1-d
p:a0=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(c)+1)=uint8(s)
*_u8(a,uint32(c))=uint8(a0)
Y=int32(*_u8(a,uint32(b)+1))
if Y==0{goto q
}
Z=2
u=c+Z
aa=Y
v=b+Z
r: *_u8(a,uint32(u))=uint8(aa)
ab=1
ac=u+ab
ad=int32(*_u8(a,uint32(v)))
if ad!=0{u=ac
aa=ad
v=v+ab
goto r
}
h=ac
s: *_u8(a,uint32(h)+1)=uint8(X)
*_u8(a,uint32(h))=uint8(aO)
if 10<=uint32(i){goto t
}
bb=0
*_u8(a,uint32(h)+3)=uint8(bb)
bc=i|48
*_u8(a,uint32(h+2))=uint8(bc)
a:q=b-4
r= *_i32(a,uint32(q))
*_i32(a,uint32(b))=r
*_i32(a,uint32(b)+4)=int32(1)<<(uint(r)%32)
if 8<=r{goto u
}
aN=r<<2
bd= *_i32(a,uint32(aN)+uint32(_consts[94]))
*_i32(a,uint32(q))=bd
*_i32(a,uint32(aN)+uint32(_consts[94]))=q
v:be= *(*int32)(unsafe.Add(a,_consts[95]))
if b!=be{goto d
}
w: *(*int32)(unsafe.Add(a,_consts[95]))=0
d:m.G0=e+16
return l4
g:R=j
goto h
i:k=17
goto j
c:return 0
k:aS=int32(*_u8(a,uint32(e)+11))
if aS!=0{goto x
}
S=9844351
y:t=int32(*_u8(a,uint32(b)))
aT=base.B2i32(t==73)
if t==73{goto z
}
T=9844351
A: *_i32(a,uint32(e))=T
if t==73{goto B
}
U=9251903
C: *_i32(a,uint32(e)+4)=U
aU=Fn37958(m,l4,k+1,8606821,e)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
l=b-4
n= *_i32(a,uint32(l))
*_i32(a,uint32(b))=n
*_i32(a,uint32(b)+4)=int32(1)<<(uint(n)%32)
if 8<=n{goto D
}
V=n<<2
aW= *_i32(a,uint32(V)+uint32(_consts[94]))
*_i32(a,uint32(l))=aW
*_i32(a,uint32(V)+uint32(_consts[94]))=l
E:aX= *(*int32)(unsafe.Add(a,_consts[95]))
if b==aX{goto w
}
goto d
x:S=9510599
goto y
z:T=S
goto A
B:U=9285248
goto C
D:Fn38023(m,l)
a=m.M
goto E
l:aZ=45
*_u8(a,uint32(l4))=uint8(aZ)
c=l4+1
goto m
q:a7=48
*_u8(a,uint32(c)+2)=uint8(a7)
h=c+3
goto s
b:a3=int32(*_u8(a,uint32(o)))
if a3==0{L=g
goto e
}
if o==b{goto F
}
I=g
G: *_u8(a,uint32(I))=uint8(s)
aE=I+1
a5= *_i32(a,uint32(e)+12)
aF=b+a5
aG=int32(*_u8(a,uint32(aF)))
if aG==0{L=aE
goto e
}
J=aE
aH=aG
K=aF+1
H: *_u8(a,uint32(J))=uint8(aH)
aI=1
aJ=J+aI
aK=int32(*_u8(a,uint32(K)))
if aK!=0{J=aJ
aH=aK
K=K+aI
goto H
}
L=aJ
e:a6=0
*_u8(a,uint32(L))=uint8(a6)
goto a
f:F=aw
G=ax
ay=W
I:H=int32(*_u8(a,uint32(G)))
if H!=0{goto J
}
az=48
K: *_u8(a,uint32(F))=uint8(az)
aA=1
aB=F+aA
aC=G+base.B2i32(H!=0)
aD=ay-aA
if aD!=0{F=aB
G=aC
ay=aD
goto I
}
g=aB
o=aC
goto b
L:f=c
am=d&2147483644
y=b
M:z=int32(*_u8(a,uint32(y)))
if z!=0{goto N
}
an=48
O: *_u8(a,uint32(f))=uint8(an)
ao=y+base.B2i32(z!=0)
A=int32(*_u8(a,uint32(ao)))
if A!=0{goto P
}
ap=48
Q: *_u8(a,uint32(f+1))=uint8(ap)
aq=ao+base.B2i32(A!=0)
B=int32(*_u8(a,uint32(aq)))
if B!=0{goto R
}
ar=48
S: *_u8(a,uint32(f+2))=uint8(ar)
as=aq+base.B2i32(B!=0)
C=int32(*_u8(a,uint32(as)))
if C!=0{goto T
}
at=48
U: *_u8(a,uint32(f+3))=uint8(at)
D=as+base.B2i32(C!=0)
au=4
E=f+au
av=am-au
if av!=0{f=E
am=av
y=D
goto M
}
if W==0{g=E
o=D
goto b
}
aw=E
ax=D
goto f
o: *_u8(a,uint32(c)+1)=uint8(s)
a1=48
*_u8(a,uint32(c))=uint8(a1)
ae=0-d
if ae!=0{goto V
}
W:af=c-d+2
ag=int32(*_u8(a,uint32(b)))
if ag!=0{goto X
}
al=af
Y:a2=0
*_u8(a,uint32(al))=uint8(a2)
goto a
Z:X=43
i=d-1
goto p
n:if uint32(k)<uint32(d){goto Z
}
if d==0{goto aa
}
W=d&3
if 4<=uint32(d){goto L
}
aw=c
ax=b
goto f
aa:g=c
o=b
goto b
V:base.MemoryFill(m,c+2,int32(48),ae)
goto W
X:w=af
ah=ag
x=b+1
ab: *_u8(a,uint32(w))=uint8(ah)
ai=1
aj=w+ai
ak=int32(*_u8(a,uint32(x)))
if ak!=0{w=aj
ah=ak
x=x+ai
goto ab
}
al=aj
goto Y
N:an=z
goto O
P:ap=A
goto Q
R:ar=B
goto S
T:at=C
goto U
J:az=H
goto K
F:a4=48
*_u8(a,uint32(g))=uint8(a4)
I=g+1
goto G
t:N=h+2
O=i
ac:aL=N+1
a8=base.I32_div_u_s(O,int32(10))
if 99<uint32(O){N=aL
O=a8
goto ac
}
a9=0
*_u8(a,uint32(N+2))=uint8(a9)
P=aL
p=i
ad:Q=10
aM=base.I32_div_u_s(p,Q)
ba=p-aM*Q|48
*_u8(a,uint32(P))=uint8(ba)
if base.B2i32(uint32(p)<uint32(Q))==0{P=P-1
p=aM
goto ad
}
goto a
u:Fn38023(m,q)
a=m.M
goto v
}
func Fn14562(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var a0,a1,a2,a3,a4,V,W,a5,b,F,a6,a7,a8,a9,ba,bb int32
var bc,bd,be,bf,bg,X,G,H,i,Y,t,bh,I,k,bi,bj int32
var bk,J,bl,bm,K,l,o,bn,bo,L,bp,N,Z,bq,aa,br int32
var ab,u,ac,bs,ad,ae,p,af,ag,ah,ai,v,aj,bt,ak,al int32
var w,am,bu,an,O,f,c,bv,bw,bx,by,bz,bA,bB,bC,ao int32
var d,bD,P,bE,bF,ap,bG,bH,bI,bJ,aq,bK,bL,bM,bN,ar int32
var bO,bP,bQ,bR,bS,bT,bU,bV,as,x,at,bW,au,av,q,aw int32
var ax,ay,az,y,aA,bX,aB,aC,z,aD,bY,aE,g,A,Q,r int32
var bZ,b0,b1,R,b2,aF,b3,b4,aG,B,aH,b5,aI,aJ,s,aK int32
var aL,aM,aN,C,aO,b6,aP,aQ,D,aR,b7,aS,h,b8,b9,j int32
var ca,cb,cc,S,cd,aT,ce,aU,cf,cg,e,T,n,E,U,aV int32
var aW,ch,aX,ci,cj,ck,cl,aY,cm,aZ,cn,co int32
a0=m.G0
a1=m.G4
if a0-a1<65536{goto E
}
a2=m.G0
m.G0=a2-32
a3= *_i32(a,uint32(l0)+76)
if a3==0{goto F
}
G:V= *_i32(a,uint32(l0)+68)
W=Fn14735(m,l0,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if W!=0{goto H
}
I:aZ=0
Fn14607(m,l0,l1,aZ,602,aZ)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
j:co=m.G0
m.G0=co+32
return
E:base.Wasm_trap_unreachable()
for{}
F:a4= *_i32(a,uint32(l0)+uint32(_consts[96]))
*_i32(a,uint32(l0)+uint32(_consts[96]))=a4|32
goto G
a:return
H:b=W
J:F= *_i32(a,uint32(b)+28)
a6= *_i32(a,uint32(l1)+28)
if F!=a6{goto m
}
a7= *_i32(a,uint32(b)+44)
if a7!=6{goto m
}
Fn14716(m,l0,b)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(l1)+56)=1
Fn14541(m,l0,l1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto j
m:if F==0{goto K
}
ba= *_i32(a,uint32(F))
switch ba-38{case 0,1:goto L
default:case 10:goto M
}
K:H= *_i32(a,uint32(b)+44)
if 13<uint32(H){goto h
}
if int32(1)<<(uint(H)%32)&7948==0{goto N
}
*_i32(a,uint32(b))=l1
I= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=I
if I==0{goto n
}
*_i32(a,uint32(I)+8)=b
o: *_i32(a,uint32(l1)+16)=b
O:l=1
g:if l!=0{goto b
}
o= *_i32(a,uint32(b)+28)
if o==0{goto k
}
bn= *_i32(a,uint32(o))
if bn!=16{goto k
}
bo= *_i32(a,uint32(b)+44)
if bo!=5{goto k
}
*_i32(a,uint32(b))=l1
L= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=L
bp= *_i32(a,uint32(V)+76)
if L!=0{goto P
}
*_i32(a,uint32(l1)+12)=b
Q: *_i32(a,uint32(l1)+16)=b
N= *_i32(a,uint32(l0)+68)
Z= *_i32(a,uint32(o)+16)
if Z&1!=0{goto R
}
if Z&16!=0{goto p
}
*_i32(a,uint32(N)+16)=0
p:aa= *_i32(a,uint32(o)+20)
if aa==0{goto q
}
*_i32(a,uint32(N)+72)=b
m.T0[aa].(func(*base.Module,int32,int32,int32))(m,l0,b,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
q:if bp==0{goto b
}
if l0==0{goto c
}
ab= *_i32(a,uint32(l0)+12)
if ab==0{goto c
}
u=ab
S:ac= *_i32(a,uint32(u)+28)
if ac!=0{goto T
}
U:ad= *_i32(a,uint32(u)+8)
if ad!=0{u=ad
goto S
}
c:O=0
r:if O==b{goto b
}
f=30
c=27832384
V:bv= *_i32(a,uint32(c-96))
if bv==f{goto W
}
bw= *_i32(a,uint32(c+-64))
if bw==f{goto X
}
bx= *_i32(a,uint32(c-32))
if bx==f{goto Y
}
by= *_i32(a,uint32(c))
if by==f{ao=c
goto s
}
bz= *_i32(a,uint32(c+32))
if bz==f{goto Z
}
bA= *_i32(a,uint32(c- -64))
if bA==f{goto aa
}
bB= *_i32(a,uint32(c+96))
if bB==f{goto ab
}
bC= *_i32(a,uint32(c+128))
if bC==f{goto ac
}
if uint32(c+160)<27837152{c=c+256
goto V
}
d=0
f:bD= *_i32(a,uint32(d))
P=Fn14731(m,l0,bD)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn14607(m,l0,b,P,627,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
ap= *_i32(a,uint32(l0)+uint32(_consts[97]))
bG= *_i32(a,uint32(P)+32)
bH= *_i32(a,uint32(ap))
bI= *_i32(a,uint32(bH)+8)
m.T0[bI].(func(*base.Module,int32,int32))(m,ap,bG)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
aq= *_i32(a,uint32(l0)+uint32(_consts[97]))
bK= *_i32(a,uint32(aq))
bL= *_i32(a,uint32(bK)+8)
m.T0[bL].(func(*base.Module,int32,int32))(m,aq,P)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(b)+60)=1
*_i32(a,uint32(b)+44)=5
bN= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+24)=bN
ar= *_i32(a,uint32(l0)+uint32(_consts[97]))
bO= *_i32(a,uint32(b)+32)
bP= *_i32(a,uint32(ar))
bQ= *_i32(a,uint32(bP)+8)
m.T0[bQ].(func(*base.Module,int32,int32))(m,ar,bO)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(l0)+uint32(_consts[97]))
bT= *_i32(a,uint32(d)+4)
bU=Fn14437(m,bS,bT)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*_i32(a,uint32(b)+32)=bU
if l0==0{goto d
}
as= *_i32(a,uint32(l0)+12)
if as==0{goto d
}
x=as
ad:at= *_i32(a,uint32(x)+28)
if at!=0{goto ae
}
af:au= *_i32(a,uint32(x)+8)
if au!=0{x=au
goto ad
}
d:g=0
t:if g==0{goto b
}
A= *_i32(a,uint32(b)+8)
Q= *_i32(a,uint32(b)+4)
if Q!=0{goto ag
}
ah:if A!=0{goto ai
}
aj:r= *_i32(a,uint32(b))
if r==0{goto u
}
bZ= *_i32(a,uint32(r)+12)
if b==bZ{goto ak
}
al:b0= *_i32(a,uint32(r)+16)
if b0!=b{goto u
}
b1= *_i32(a,uint32(b)+4)
*_i32(a,uint32(r)+16)=b1
u: *_i32(a,uint32(b))=g
*_i32(a,uint32(b)+8)=0
R= *_i32(a,uint32(g)+16)
*_i32(a,uint32(b)+4)=R
if R!=0{goto am
}
*_i32(a,uint32(g)+12)=b
*_i32(a,uint32(g)+16)=b
b:aY=Fn14735(m,l0,0)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if aY!=0{b=aY
goto J
}
goto I
v:Fn14716(m,l0,b)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto b
i:Fn14607(m,l0,l1,b,565,0)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto v
M:if b==0{goto an
}
X= *_i32(a,uint32(b)+44)
if X==5{goto ao
}
G=base.B2i32(X==7)
w:if G==0{goto v
}
goto i
L:Fn14541(m,l0,l1)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(b)+44)
if bc==6{goto ap
}
Fn14607(m,l0,l1,b,601,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(bg)+12)=1
goto j
ap:Fn14607(m,l0,l1,b,565,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn14716(m,l0,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto j
an:G=0
goto w
ao:G=1
goto w
x: *_i32(a,uint32(b))=i
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=t
*_i32(a,uint32(i)+12)=b
goto O
aq: *_i32(a,uint32(i)+16)=b
goto x
n: *_i32(a,uint32(l1)+12)=b
goto o
h:k=0
bi= *_i32(a,uint32(b)+28)
if bi==k{l=k
goto g
}
bj=Fn14580(m,b)
a=m.M
if bj==0{l=k
goto g
}
bk=Fn14583(m,b)
a=m.M
if bk==0{l=k
goto g
}
J= *_i32(a,uint32(b)+28)
if J!=0{goto ar
}
as:bm=int32(*_u8(a,uint32(J)+9))
if bm&224==0{l=k
goto g
}
*_i32(a,uint32(b))=l1
K= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=K
if K==0{goto n
}
*_i32(a,uint32(K)+8)=b
goto o
N:if H!=13{goto h
}
i=l1
at:if i==0{goto h
}
Y= *_i32(a,uint32(i))
if Y!=0{i=Y
goto at
}
t= *_i32(a,uint32(i)+12)
if t==0{goto aq
}
bh= *_i32(a,uint32(t)+44)
if bh==13{goto h
}
*_i32(a,uint32(t)+4)=b
goto x
ar:bl= *_i32(a,uint32(J))
if bl!=0{l=k
goto g
}
goto as
k:if b==0{goto au
}
b2= *_i32(a,uint32(b)+44)
aF=base.B2i32(b2==4)
av:if aF==0{goto aw
}
ax:if l0==0{goto e
}
aG= *_i32(a,uint32(l0)+12)
if aG==0{goto e
}
B=aG
ay:aH= *_i32(a,uint32(B)+28)
if aH!=0{goto az
}
aA:aI= *_i32(a,uint32(B)+8)
if aI!=0{B=aI
goto ay
}
e:h=0
y:if h==0{goto aB
}
if b==0{goto aC
}
cd= *_i32(a,uint32(b)+44)
aT=base.B2i32(cd==4)
aD:if aT!=0{goto aE
}
e=b
aF: *_i32(a,uint32(e))=h
T= *_i32(a,uint32(h)+16)
*_i32(a,uint32(e)+4)=T
if T!=0{goto aG
}
*_i32(a,uint32(h)+12)=e
*_i32(a,uint32(h)+16)=e
n=e
z:E= *_i32(a,uint32(n)+28)
if E==0{goto b
}
U= *_i32(a,uint32(l0)+68)
aV= *_i32(a,uint32(E)+16)
if aV&1!=0{goto aH
}
if aV&16!=0{goto l
}
*_i32(a,uint32(U)+16)=0
l:aX= *_i32(a,uint32(E)+20)
if aX==0{goto b
}
ci= *_i32(a,uint32(n)+44)
if ci==7{goto b
}
*_i32(a,uint32(U)+72)=n
m.T0[aX].(func(*base.Module,int32,int32,int32))(m,l0,n,0)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto b
P: *_i32(a,uint32(L)+8)=b
goto Q
R: *_i32(a,uint32(N)+8)=0
bq= *_i32(a,uint32(o)+20)
if bq!=0{goto p
}
goto q
aI:ae= *_i32(a,uint32(u)+12)
if ae==0{goto c
}
p=ae
aJ:af= *_i32(a,uint32(p)+28)
if af!=0{goto aK
}
aL:ah= *_i32(a,uint32(p)+8)
if ah!=0{p=ah
goto aJ
}
goto c
T:bs= *_i32(a,uint32(ac))
if bs==48{goto aI
}
goto U
aM:ai= *_i32(a,uint32(p)+12)
if ai==0{goto c
}
v=ai
aN:aj= *_i32(a,uint32(v)+28)
if aj!=0{goto aO
}
aP:ak= *_i32(a,uint32(v)+8)
if ak!=0{v=ak
goto aN
}
goto c
aK:ag= *_i32(a,uint32(af))
if ag==16{goto aQ
}
if ag==39{goto aM
}
goto aL
aQ:O=p
goto r
aR:al= *_i32(a,uint32(v)+12)
if al==0{goto c
}
w=al
aS:am= *_i32(a,uint32(w)+28)
if am==0{goto A
}
bu= *_i32(a,uint32(am))
if bu!=16{goto A
}
O=w
goto r
aO:bt= *_i32(a,uint32(aj))
if bt==72{goto aR
}
goto aP
A:an= *_i32(a,uint32(w)+8)
if an!=0{w=an
goto aS
}
goto c
s:d=ao
goto f
W:ao=c-96
goto s
X:d=c+ -64
goto f
Y:d=c-32
goto f
Z:d=c+32
goto f
aa:d=c- -64
goto f
ab:d=c+96
goto f
ac:d=c+128
goto f
aT:av= *_i32(a,uint32(x)+12)
if av==0{goto d
}
q=av
aU:aw= *_i32(a,uint32(q)+28)
if aw!=0{goto aV
}
aW:ay= *_i32(a,uint32(q)+8)
if ay!=0{q=ay
goto aU
}
goto d
ae:bW= *_i32(a,uint32(at))
if bW==48{goto aT
}
goto af
aX:az= *_i32(a,uint32(q)+12)
if az==0{goto d
}
y=az
aY:aA= *_i32(a,uint32(y)+28)
if aA!=0{goto aZ
}
a0:aB= *_i32(a,uint32(y)+8)
if aB!=0{y=aB
goto aY
}
goto d
aV:ax= *_i32(a,uint32(aw))
if ax==16{goto a1
}
if ax==39{goto aX
}
goto aW
a1:g=q
goto t
a2:aC= *_i32(a,uint32(y)+12)
if aC==0{goto d
}
z=aC
a3:aD= *_i32(a,uint32(z)+28)
if aD==0{goto B
}
bY= *_i32(a,uint32(aD))
if bY!=16{goto B
}
g=z
goto t
aZ:bX= *_i32(a,uint32(aA))
if bX==72{goto a2
}
goto a0
B:aE= *_i32(a,uint32(z)+8)
if aE!=0{z=aE
goto a3
}
goto d
ag: *_i32(a,uint32(Q)+8)=A
goto ah
ai: *_i32(a,uint32(A)+4)=Q
goto aj
ak: *_i32(a,uint32(r)+12)=A
goto al
am: *_i32(a,uint32(R)+8)=b
*_i32(a,uint32(g)+16)=b
goto b
au:aF=0
goto av
aw:b3= *_i32(a,uint32(b)+28)
if b3==0{goto i
}
b4= *_i32(a,uint32(b)+44)
if b4==6{goto i
}
goto ax
C: *_i32(a,uint32(l1)+16)=j
n=j
goto z
a4: *_i32(a,uint32(l1)+12)=j
goto C
a5:aJ= *_i32(a,uint32(B)+12)
if aJ==0{goto e
}
s=aJ
a6:aK= *_i32(a,uint32(s)+28)
if aK!=0{goto a7
}
a8:aM= *_i32(a,uint32(s)+8)
if aM!=0{s=aM
goto a6
}
goto e
az:b5= *_i32(a,uint32(aH))
if b5==48{goto a5
}
goto aA
a9:aN= *_i32(a,uint32(s)+12)
if aN==0{goto e
}
C=aN
ba:aO= *_i32(a,uint32(C)+28)
if aO!=0{goto bb
}
bc:aP= *_i32(a,uint32(C)+8)
if aP!=0{C=aP
goto ba
}
goto e
a7:aL= *_i32(a,uint32(aK))
if aL==16{goto bd
}
if aL==39{goto a9
}
goto a8
bd:h=s
goto y
be:aQ= *_i32(a,uint32(C)+12)
if aQ==0{goto e
}
D=aQ
bf:aR= *_i32(a,uint32(D)+28)
if aR==0{goto D
}
b7= *_i32(a,uint32(aR))
if b7!=16{goto D
}
h=D
goto y
bb:b6= *_i32(a,uint32(aO))
if b6==72{goto be
}
goto bc
D:aS= *_i32(a,uint32(D)+8)
if aS!=0{D=aS
goto bf
}
goto e
aB:b8= *_i32(a,uint32(V)+76)
if b8!=0{goto i
}
b9= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(b9)+12)=1
j=Fn14731(m,l0,16)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb= *_i32(a,uint32(l0)+472)
if cb!=0{goto bg
}
bh: *_i32(a,uint32(j))=l1
S= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(j)+4)=S
if S==0{goto a4
}
*_i32(a,uint32(S)+8)=j
goto C
bg:Fn14607(m,l0,l1,j,583,0)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto bh
aC:aT=0
goto aD
aE:ce= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(ce)+12)=1
aU=Fn14731(m,l0,80)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
Fn14607(m,l0,l1,aU,563,0)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
e=aU
goto aF
aG: *_i32(a,uint32(T)+8)=e
*_i32(a,uint32(h)+16)=e
n=e
goto z
aH:aW=0
*_i32(a,uint32(U)+8)=aW
ch= *_i32(a,uint32(E)+20)
if ch==aW{goto b
}
goto l
goto l
}
func Fn15128(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aB,aC,aD,b,A,aE,r,B,C,D,E,s,F,G,aF,aG int32
var aH,H,I,aI,J,l,K,aJ,aK,aL,aM,aN,aO,t,i,L int32
var N,O,P,aP,aQ,Q,R,aR,S,aS,aT,u,T,aU,e,g int32
var j,n,o,aV,aW,aX,U,aY,v,aZ,V,a0,a1,W,a2,X int32
var a3,w,c,a4,Y,Z,aa,d,h,ab,ac,a5,a6,a7,a8,a9 int32
var ba,ad,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,k int32
var ae,af,ag,ah,bo,bp,ai,x,bq,br,bs,aj,bt,ak,p,bu int32
var bv,bw,bx,by,bz,al,am,bA,an,bB,ao,bC,bD,ap,bE,aq int32
var ar,as,y,at,bF,au,bG,bH,av,z,aw,bI,ax,q,bJ,bK int32
var bL,bM,ay,bN,bO,bP,bQ,az,aA,bR,f int32
_,_,_,_=aF,bq,bK,bN
aB=m.G0
aC=m.G4
if aB-aC<65536{goto o
}
aD=m.G0
b=aD-48
m.G0=b
A= -1
if l0==0{f=A
goto b
}
if l1==0{f=A
goto b
}
aE= *_i32(a,uint32(l1)+8)
r= *_i32(a,uint32(l1)+4)
B=aE-r
C=B-base.B2i32(0<B)
*_i32(a,uint32(b)+44)=C
if l2!=0{goto p
}
*_i32(a,uint32(b)+40)=0
bI= *_i32(a,uint32(l1))
ax=bI+r
q= *_i32(a,uint32(l0)+8)
bJ=int32(*_u8(a,uint32(l0)+24))
if bJ&2!=0{goto q
}
if q==0{goto r
}
bM= *_i32(a,uint32(l0)+16)
ay=0
bN=m.T0[q].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,bM,ax,b+44,ay,b+40,ay)
a=m.M
bO=m.ExcPending
if bO!=0{goto c
}
g:bP= *_i32(a,uint32(l1)+4)
bQ= *_i32(a,uint32(b)+44)
az=bP+bQ
*_i32(a,uint32(l1)+4)=az
aA=0
bR= *_i32(a,uint32(l1))
*_u8(a,uint32(bR+az))=uint8(aA)
f=aA
b:m.G0=b+48
return f
o:base.Wasm_trap_unreachable()
for{}
p:D=r
E=C
s=0
s:F= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+40)=F
G=F<<2
if E<=G{goto t
}
I=D
u:aI= *_i32(a,uint32(l1))
J=aI+I
l= *_i32(a,uint32(l0)+8)
K= *_i32(a,uint32(l2))
aJ=int32(*_u8(a,uint32(l0)+24))
if aJ&2!=0{goto v
}
if l==0{goto k
}
aM= *_i32(a,uint32(l0)+16)
aN=m.T0[l].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,aM,J,b+44,K,b+40,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto c
}
t=aN
w:i= *_i32(a,uint32(b)+40)
if l2==0{goto e
}
if i==0{goto e
}
L= *_i32(a,uint32(l2)+4)
if uint32(L)<uint32(i){goto e
}
N=L-i
*_i32(a,uint32(l2)+4)=N
O= *_i32(a,uint32(l2))
P=O+i
aP= *_i32(a,uint32(l2)+12)
if aP==3{goto x
}
Q=N+1
if Q==0{goto e
}
base.MemoryCopy(m,O,P,Q)
e:R= *_i32(a,uint32(b)+44)
aR= *_i32(a,uint32(l1)+4)
S=R+aR
*_i32(a,uint32(l1)+4)=S
aS= *_i32(a,uint32(l1))
aT=0
*_u8(a,uint32(aS+S))=uint8(aT)
u=R+s
T=t&(t>>31)
switch T+3{case 0:ap=u
goto l
case 1:goto y
default:av=T
z=u
}
z:if z!=0{goto A
}
aw=av
B:f=aw
goto b
C:y=0
*_i32(a,uint32(b)+40)=y
*_i32(a,uint32(b)+44)=y
if l2!=y{}
at= *_i32(a,uint32(b)+44)
bF= *_i32(a,uint32(l1)+4)
au=at+bF
*_i32(a,uint32(l1)+4)=au
bG= *_i32(a,uint32(l1))
bH=0
*_u8(a,uint32(bG+au))=uint8(bH)
av= -1
z=at+s
goto z
t:aF=Fn15090(m,l1,G)
a=m.M
aG=m.ExcPending
if aG==0{aH= *_i32(a,uint32(l1)+8)
H= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+44)=aH+(H^ -1)
I=H
goto u
}
c:return 0
k:goto C
v:if l==0{goto k
}
aK=m.T0[l].(func(*base.Module,int32,int32,int32,int32)int32)(m,J,b+44,K,b+40)
a=m.M
aL=m.ExcPending
if aL!=0{goto c
}
t=aK
goto w
x: *_i32(a,uint32(l2))=P
aQ= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=aQ-i
goto e
l:bE= *_i32(a,uint32(l1)+8)
aq= *_i32(a,uint32(l1)+4)
ar=bE-aq
as=ar-base.B2i32(0<ar)
*_i32(a,uint32(b)+44)=as
D=aq
E=as
s=ap
goto s
y:aU= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+12)=aU
e= *_i32(a,uint32(l2))
g=b+12
if e==0{goto m
}
if g==0{goto m
}
j=int32(*_i8(a,uint32(e)))
n=j&255
o= *_i32(a,uint32(g))
if 0<=j{goto D
}
if o<2{goto a
}
aV=int32(*_i8(a,uint32(e)+1))
if-65<aV{goto a
}
if uint32(j)<=4294967263{goto E
}
if o==2{goto a
}
aX=int32(*_i8(a,uint32(e)+2))
if-65<aX{goto a
}
if uint32(j)<=4294967279{goto F
}
if uint32(o)<4{goto a
}
a0=int32(*_i8(a,uint32(e)+3))
if-65<a0{goto a
}
*_i32(a,uint32(g))=4
a1=int32(*_u8(a,uint32(e)+1))
W=n<<18&1835008|a1&63<<12
if uint32(W-1114112)<4293918720{goto a
}
a2=int32(*_u8(a,uint32(e)+3))
X=63
a3=int32(*_u8(a,uint32(e)+2))
c=a2&X|a3&X<<6|W
h:if c<=0{goto G
}
a4=8998
*_u16(a,uint32(b)+16)=uint16(a4)
if uint32(c)<10{goto H
}
Y=2
I:if uint32(c)<=99{d=Y
goto i
}
if uint32(c)<1000{goto J
}
Z=4
K:if uint32(c)<=9999{d=Z
goto i
}
if 999999<uint32(c){d=7
goto i
}
if uint32(c)<100000{goto L
}
aa=6
M:d=aa
i:h=b+16|2+d
ab=10
ac=base.I32_div_u_s(c,ab)
a5=c-ac*ab|48
*_u8(a,uint32(h-1))=uint8(a5)
if uint32(d)<2{goto d
}
a6=base.I32_rem_u_s(ac,int32(10))
a7=a6|48
*_u8(a,uint32(b+16|d))=uint8(a7)
if d==2{goto d
}
a8=base.I32_div_u_s(c,int32(100))
a9=base.I32_rem_u_s(a8,int32(10))
ba=a9|48
*_u8(a,uint32(h-3))=uint8(ba)
if uint32(d)<4{goto d
}
ad=4
bb=base.I32_div_u_s(c,int32(1000))
bc=base.I32_rem_u_s(bb,int32(10))
bd=bc|48
*_u8(a,uint32(h-ad))=uint8(bd)
if d==ad{goto d
}
be=base.I32_div_u_s(c,int32(10000))
bf=base.I32_rem_u_s(be,int32(10))
bg=bf|48
*_u8(a,uint32(h-5))=uint8(bg)
if uint32(d)<6{goto d
}
bh=base.I32_div_u_s(c,int32(100000))
bi=base.I32_rem_u_s(bh,int32(10))
bj=bi|48
*_u8(a,uint32(h-6))=uint8(bj)
if d!=7{goto d
}
bk=base.I32_div_u_s(c,int32(1000000))
bl=base.I32_rem_u_s(bk,int32(10))
bm=bl|48
*_u8(a,uint32(h-7))=uint8(bm)
d:bn=59
*_u8(a,uint32(h))=uint8(bn)
k= *_i32(a,uint32(b)+12)
if l2==0{goto f
}
if k==0{goto f
}
ae= *_i32(a,uint32(l2)+4)
if uint32(ae)<uint32(k){goto f
}
af=ae-k
*_i32(a,uint32(l2)+4)=af
ag= *_i32(a,uint32(l2))
ah=ag+k
bo= *_i32(a,uint32(l2)+12)
if bo==3{goto N
}
ai=af+1
if ai==0{goto f
}
base.MemoryCopy(m,ag,ah,ai)
f:x=d+3
bq=Fn15090(m,l1,x<<2)
a=m.M
br=m.ExcPending
if br!=0{goto c
}
*_i32(a,uint32(b)+40)=x
bs= *_i32(a,uint32(l1)+8)
aj= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+44)=bs+(aj^ -1)
bt= *_i32(a,uint32(l1))
ak=aj+bt
p= *_i32(a,uint32(l0)+8)
bu=int32(*_u8(a,uint32(l0)+24))
if bu&2!=0{goto O
}
if p==0{goto P
}
bx= *_i32(a,uint32(l0)+16)
by=m.T0[p].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,bx,ak,b+44,b+16,b+40,0)
a=m.M
bz=m.ExcPending
if bz!=0{goto c
}
al=by
Q:am= -1
if al<0{f=am
goto b
}
bA= *_i32(a,uint32(b)+40)
if bA!=x{f=am
goto b
}
an= *_i32(a,uint32(b)+44)
bB= *_i32(a,uint32(l1)+4)
ao=an+bB
*_i32(a,uint32(l1)+4)=ao
bC= *_i32(a,uint32(l1))
bD=0
*_u8(a,uint32(bC+ao))=uint8(bD)
ap=an+u
goto l
j:c=w
goto h
n:w= -1
goto j
a: *_i32(a,uint32(g))=0
goto n
m:if g==0{goto n
}
goto a
D:if o<=0{goto a
}
*_i32(a,uint32(g))=1
c=n
goto h
E:if uint32(j)<4294967234{goto a
}
*_i32(a,uint32(g))=2
aW=int32(*_u8(a,uint32(e)+1))
c=n<<6&1984|aW&63
goto h
F: *_i32(a,uint32(g))=3
U=n<<12&61440
aY=int32(*_u8(a,uint32(e)+1))
v=U|aY&63<<6
if uint32(v)<2048{goto a
}
aZ=int32(*_u8(a,uint32(e)+2))
V=v|aZ&63
if uint32(v)<55296{w=V
goto j
}
if uint32(U)<57344{goto a
}
w=V
goto j
G:f= -2
goto b
H:Y=1
goto I
J:Z=3
goto K
L:aa=5
goto M
N: *_i32(a,uint32(l2))=ah
bp= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=bp-k
goto f
O:if p==0{goto R
}
bv=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,ak,b+44,b+16,b+40)
a=m.M
bw=m.ExcPending
if bw!=0{goto c
}
al=bv
goto Q
R:f= -1
goto b
P:f= -1
goto b
A:aw=z
goto B
q:if q==0{goto S
}
bK=m.T0[q].(func(*base.Module,int32,int32,int32,int32)int32)(m,ax,b+44,0,b+40)
a=m.M
bL=m.ExcPending
if bL!=0{goto c
}
goto g
S: *_i32(a,uint32(b)+44)=0
goto g
r: *_i32(a,uint32(b)+44)=0
goto g
}
func Fn15290(m*base.Module,l0 int32){b:=m.M
var ae,d,af,ag,e,ah,c,k,p,ai,aj,C,ak,al,am,an int32
var ao,ap,D,aq,ar,as,at,au,av,aw,ax,ay,E,az,aA,F int32
var aB,aC,aD,q,G,H,r,g,I,J,s,t,u,aE,K,L int32
var v,N,O,aF,l,P,Q,h,w,R,n,o,S,aG,aH,aI int32
var T,aJ,aK,U,aL,x,V,aM,aN,aO,aP,W,aQ,aR,aS,f int32
var X,a,Y,Z,aa,ab,ac,y,aT,aU,ad,aV,aW,aX,z,A int32
var B,i,j,aY int32
ae=m.G0
d=ae-240
m.G0=d
af=Fn15280(m,l0)
b=m.M
ag=m.ExcPending
if ag!=0{goto c
}
if af<0{goto b
}
e= *(*int32)(unsafe.Add(b,uint32(l0)+36))
ah= *(*int32)(unsafe.Add(b,uint32(e)+20))
c= *(*int32)(unsafe.Add(b,uint32(e)+16))
if ah-c<4{goto b
}
k=int32(*(*uint8)(unsafe.Add(b,uint32(c))))
p= *(*int32)(unsafe.Add(b,uint32(e)+52))
if p&1!=0{goto q
}
switch k-239{case 0:goto r
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto b
case 15:goto s
case 16:goto t
default:}
switch k-60{case 0:goto u
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15:goto b
case 16:goto v
default:}
if k!=0{goto b
}
C=int32(*(*uint8)(unsafe.Add(b,uint32(c)+1)))
ak= *(*int32)(unsafe.Add(b,uint32(l0)+32))
if ak!=0{goto i
}
if C&255!=0{goto i
}
al=int32(*(*uint8)(unsafe.Add(b,uint32(c)+2)))
if al!=0{goto b
}
am=int32(*(*uint8)(unsafe.Add(b,uint32(c)+3)))
if am!=60{goto b
}
i=5
j=8
e: *(*int32)(unsafe.Add(b,uint32(e)+52))=j|p
Fn15286(m,l0,i)
b=m.M
aY=m.ExcPending
if aY!=0{goto c
}
b:m.G0=d+240
return
c:return
q:if k!=239{goto b
}
ai=int32(*(*uint8)(unsafe.Add(b,uint32(c)+1)))
if ai!=187{goto b
}
aj=int32(*(*uint8)(unsafe.Add(b,uint32(c)+2)))
if aj!=191{goto b
}
*(*int32)(unsafe.Add(b,uint32(e)+16))=c+3
goto b
f: *(*int32)(unsafe.Add(b,uint32(e)+16))=c+A
i=B
j=z
goto e
r:aW=int32(*(*uint8)(unsafe.Add(b,uint32(c)+1)))
if aW!=187{goto b
}
aX=int32(*(*uint8)(unsafe.Add(b,uint32(c)+2)))
if aX!=191{goto b
}
z=2
A=3
B=1
goto f
s:aV=int32(*(*uint8)(unsafe.Add(b,uint32(c)+1)))
if aV!=255{goto b
}
z=6
A=2
B=3
goto f
t:aU=int32(*(*uint8)(unsafe.Add(b,uint32(c)+1)))
if aU!=254{goto b
}
ad=2
z=4
A=ad
B=ad
goto f
v:at= *(*int32)(unsafe.Add(b,uint32(l0)+32))
if at!=0{goto b
}
au=int32(*(*uint8)(unsafe.Add(b,uint32(c)+1)))
if au!=111{goto b
}
av=int32(*(*uint8)(unsafe.Add(b,uint32(c)+2)))
if av!=167{goto b
}
aw=int32(*(*uint8)(unsafe.Add(b,uint32(c)+3)))
if aw!=148{goto b
}
*(*int32)(unsafe.Add(b,uint32(e)+52))=p|8
ax= *(*int32)(unsafe.Add(b,uint32(l0)+512))
ay= *(*int32)(unsafe.Add(b,uint32(l0)+516))
E=Fn15122(m,9372984,1,ax,ay,d+28)
b=m.M
az=m.ExcPending
if az!=0{goto c
}
if E!=0{f=E
goto g
}
*(*int32)(unsafe.Add(b,uint32(d)+20))=199
aA= *(*int32)(unsafe.Add(b,uint32(e)+20))
F= *(*int32)(unsafe.Add(b,uint32(e)+16))
*(*int32)(unsafe.Add(b,uint32(d)+24))=aA-F
aB= *(*int32)(unsafe.Add(b,uint32(d)+28))
aC=Fn15125(m,aB,d+32,d+20,F,d+24,0)
b=m.M
aD=m.ExcPending
if aD!=0{goto c
}
if aC<0{goto d
}
q= *(*int32)(unsafe.Add(b,uint32(d)+20))
G=0
*(*uint8)(unsafe.Add(b,uint32(q+(d+32))))=uint8(G)
if q<=G{goto d
}
H=q
r=0
w:g=d+32+r
I=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
if I!=101{goto x
}
J=8857443
if g==J{goto j
}
if g==0{goto y
}
s=g
t=J
u=7
z:aE=int32(*(*uint8)(unsafe.Add(b,uint32(s))))
K=int32(*(*uint8)(unsafe.Add(b,uint32(t))))
L=aE-K
if L!=0{N=L
goto A
}
if u==0{goto j
}
v=1
if K!=0{s=s+v
t=t+v
u=u-v
goto z
}
j:N=0
A:O=N
B:if O!=0{goto C
}
l=g+9
D:P=int32(*(*uint8)(unsafe.Add(b,uint32(l-1))))
Q=P-9
if 23<uint32(Q){goto k
}
if int32(1)<<(uint(Q)%32)&8388627==0{goto k
}
l=l+1
goto D
u:ap=int32(*(*uint8)(unsafe.Add(b,uint32(c)+1)))
if ap!=0{goto b
}
D=int32(*(*uint8)(unsafe.Add(b,uint32(c)+2)))
aq= *(*int32)(unsafe.Add(b,uint32(l0)+32))
if aq!=0{goto l
}
if D&255!=0{goto l
}
ar=int32(*(*uint8)(unsafe.Add(b,uint32(c)+3)))
if ar!=0{goto b
}
i=4
j=8
goto e
i:if C&255!=60{goto b
}
an=int32(*(*uint8)(unsafe.Add(b,uint32(c)+2)))
if an!=0{goto b
}
ao=int32(*(*uint8)(unsafe.Add(b,uint32(c)+3)))
if ao!=63{goto b
}
i=3
j=6
goto e
l:if D&255!=63{goto b
}
as=int32(*(*uint8)(unsafe.Add(b,uint32(c)+3)))
if as!=0{goto b
}
i=2
j=4
goto e
g:switch f-1{case 0:goto E
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto F
case 3:goto G
case 4:goto H
case 5:X=8883099
goto I
case 6:goto J
case 7:goto K
case 8:goto L
case 17:goto M
case 18:goto N
case 19:goto O
case 20:goto P
case 22:goto Q
case 23:goto R
case 24:goto S
case 31:goto T
case 32:goto U
case 33:goto V
case 35,36:goto W
case 37:goto X
case 38:goto Y
case 42:goto Z
case 43:goto aa
case 45:goto ab
case 47:goto ac
case 48:goto ad
case 49:goto ae
case 50:goto af
case 51:goto ag
case 53:goto ah
case 54:goto ai
case 55:goto aj
case 56:goto ak
case 58:goto al
case 59:goto am
case 60:goto an
case 61:goto ao
case 63:goto ap
case 66:goto aq
case 68:goto ar
case 69:goto as
case 70:goto at
case 72:goto au
case 73:goto av
case 74:goto aw
case 77:goto ax
case 78:goto ay
case 79:goto az
case 80:goto aA
case 81:goto aB
case 82:goto aC
case 83:goto aD
case 84:goto aE
case 85:goto aF
case 87:goto aG
case 88:goto aH
case 91:goto aI
case 94:goto aJ
case 95:goto aK
case 109:goto aL
case 113:goto aM
case 114:goto m
case 115:goto aN
case 116:goto aO
case 117:goto aP
default:}
switch f-1500{case 0:goto aQ
case 1:goto aR
case 2:goto aS
case 3:goto aT
case 4:goto aU
case 5:goto aV
case 6:goto aW
case 7:goto aX
case 8:goto aY
case 9:goto aZ
case 10:goto a0
case 11:goto a1
case 12:goto a2
case 13:goto a3
case 14:goto a4
case 15:goto m
case 16:goto a5
case 17:goto a6
case 18:goto a7
case 19:goto a8
case 20:goto a9
case 21:goto ba
case 22:goto bb
case 23:goto bc
case 24:goto bd
case 25:goto be
case 26:goto bf
case 27:goto bg
case 28:goto bh
case 29:goto bi
case 30:goto bj
case 31:goto bk
case 32:goto bl
case 33:goto bm
case 34:goto bn
case 35:goto bo
case 36:goto bp
case 37:goto bq
case 38:goto br
case 39:goto bs
case 40:goto bt
case 41:goto bu
case 42:goto bv
case 43:goto bw
case 44:goto bx
case 45:goto by
case 46:goto bz
case 47:goto bA
case 48:goto bB
case 49:goto bC
case 50:goto bD
case 51:goto bE
case 52:goto bF
case 53:goto bG
case 54:goto bH
case 55:goto bI
case 56:goto bJ
case 57:goto bK
default:}
F:X=8965022
I:a=X
a:Y= *(*int32)(unsafe.Add(b,uint32(l0)+32))
*(*int32)(unsafe.Add(b,uint32(d)+4))=9777249
*(*int32)(unsafe.Add(b,uint32(d)))=a
if Y!=0{goto bL
}
Z=1
bM:aa=3
if Y!=0{goto bN
}
ab=aa
bO:if f!=32{goto bP
}
ac=ab
bQ:y=0
Fn15275(m,l0,Z,f,ac,9777249,y,y,y,9740193,d)
b=m.M
aT=m.ExcPending
if aT!=0{goto c
}
goto b
n:aR= *(*int32)(unsafe.Add(b,uint32(d)+28))
Fn15288(m,l0,aR)
b=m.M
aS=m.ExcPending
if aS!=0{goto c
}
goto b
d:aM= *(*int32)(unsafe.Add(b,uint32(d)+28))
Fn15129(m,aM)
b=m.M
aN=m.ExcPending
if aN!=0{goto c
}
aO= *(*int32)(unsafe.Add(b,uint32(l0)+512))
aP= *(*int32)(unsafe.Add(b,uint32(l0)+516))
W=Fn15122(m,9372984,1,aO,aP,d+28)
b=m.M
aQ=m.ExcPending
if aQ!=0{goto c
}
if W!=0{f=W
goto g
}
goto n
o:V=r+1
if V<x{H=x
r=V
goto w
}
goto d
x:if I==62{goto d
}
x=H
goto o
y:O= -1
goto B
C:aF= *(*int32)(unsafe.Add(b,uint32(d)+20))
x=aF
goto o
bR:if P!=61{goto d
}
h=l
bS:w=int32(*(*uint8)(unsafe.Add(b,uint32(h))))
R=w-9
if 23<uint32(R){goto p
}
if int32(1)<<(uint(R)%32)&8388627==0{goto p
}
h=h+1
goto bS
k:goto bR
bT:switch w-34{case 0,5:goto bU
default:goto d
}
p:goto bT
bU:n=h+1
bV:o=int32(*(*uint8)(unsafe.Add(b,uint32(n))))
if uint32((o-48)&255)<10{goto h
}
if uint32((o&-33-65)&255)<26{goto h
}
S=o&255
if uint32(S-45)<2{goto h
}
if S!=95{goto bW
}
h:n=n+1
goto bV
bW:if o&255!=w{goto d
}
aG=0
*(*uint8)(unsafe.Add(b,uint32(n)))=uint8(aG)
aH= *(*int32)(unsafe.Add(b,uint32(d)+28))
Fn15129(m,aH)
b=m.M
aI=m.ExcPending
if aI!=0{goto c
}
T=1
aJ= *(*int32)(unsafe.Add(b,uint32(l0)+512))
aK= *(*int32)(unsafe.Add(b,uint32(l0)+516))
U=Fn15122(m,h+T,T,aJ,aK,d+28)
b=m.M
aL=m.ExcPending
if aL!=0{goto c
}
if U==0{goto n
}
f=U
goto g
bK:a=8787806
goto a
bJ:a=8409473
goto a
bI:a=8901728
goto a
bH:a=8901802
goto a
bG:a=8806164
goto a
bF:a=9045684
goto a
bE:a=9039155
goto a
bD:a=8512433
goto a
bC:a=8647886
goto a
bB:a=8794115
goto a
bA:a=8452425
goto a
bz:a=8647964
goto a
by:a=8647644
goto a
bx:a=8645848
goto a
bw:a=8396465
goto a
bv:a=8807967
goto a
bu:a=8453898
goto a
bt:a=8546509
goto a
bs:a=8808976
goto a
br:a=8778283
goto a
bq:a=8959337
goto a
bp:a=8925436
goto a
bo:a=9027454
goto a
bn:a=8545182
goto a
bm:a=8730351
goto a
bl:a=9032687
goto a
bk:a=8394202
goto a
bj:a=8400999
goto a
bi:a=9035292
goto a
bh:a=8992767
goto a
bg:a=8994910
goto a
bf:a=8954023
goto a
be:a=8645244
goto a
bd:a=8400506
goto a
bc:a=8992791
goto a
bb:a=8778210
goto a
ba:a=8842196
goto a
a9:a=8825046
goto a
a8:a=8572677
goto a
a7:a=8592207
goto a
a6:a=8401125
goto a
a5:a=8644837
goto a
a4:a=8796114
goto a
a3:a=8544986
goto a
a2:a=8959873
goto a
a1:a=8545393
goto a
a0:a=8533453
goto a
aZ:a=8646801
goto a
aY:a=9074315
goto a
aX:a=8586881
goto a
aW:a=9065352
goto a
aV:a=8398486
goto a
aU:a=8965354
goto a
aT:a=8638062
goto a
aS:a=8953029
goto a
aR:a=9067831
goto a
aQ:a=8649245
goto a
L:a=8661031
goto a
T:a=8857146
goto a
aO:a=8396496
goto a
aN:a=8597662
goto a
m:a=8487519
goto a
aM:a=9074777
goto a
aA:a=8856671
goto a
aL:a=8842295
goto a
aK:a=8741849
goto a
aF:a=8807405
goto a
aE:a=9076110
goto a
H:a=8488001
goto a
G:a=8394469
goto a
ax:a=9572346
goto a
ay:a=8938641
goto a
U:a=9599145
goto a
V:a=9581444
goto a
aw:a=9576886
goto a
av:a=9002826
goto a
an:a=9039574
goto a
Q:a=9577189
goto a
aB:a=8926623
goto a
ak:a=9038780
goto a
aj:a=9051539
goto a
al:a=9048598
goto a
aJ:a=9038396
goto a
am:a=8507841
goto a
aP:a=8507981
goto a
aC:a=9038705
goto a
au:a=9576873
goto a
P:a=8507920
goto a
ai:a=9038859
goto a
ah:a=9038897
goto a
ar:a=9038742
goto a
ag:a=9038819
goto a
af:a=8730860
goto a
aq:a=8730820
goto a
ae:a=8730778
goto a
aI:a=9023870
goto a
aD:a=9051353
goto a
ad:a=8731552
goto a
ac:a=8913724
goto a
ap:a=8939402
goto a
ab:a=8937370
goto a
az:a=9525911
goto a
at:a=8845089
goto a
as:a=8845402
goto a
ao:a=8482982
goto a
aa:a=9038962
goto a
Z:a=9038932
goto a
X:a=8580054
goto a
Y:a=9039038
goto a
aG:a=8507878
goto a
W:a=9039009
goto a
aH:a=8690002
goto a
S:a=9577214
goto a
R:a=8938179
goto a
O:a=8836639
goto a
N:a=8836601
goto a
M:a=8487946
goto a
E:a=8647430
goto a
K:a=8884539
goto a
J:a=8883134
goto a
bL:Z=5
goto bM
bN:ab=2
goto bO
bP:ac=aa
goto bQ
}
func Fn17009(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,bx,l,r,by,bz,aA,bA,J,bB,bC,aB,bD,aC,aD,bE int32
var n,aE,c,K,aF,aG,s,aH,o,t,u,i,L,N,O,aI int32
var bF,v,bG,bH,p,bI,bJ,bK,bL,P,Q,R,aJ,aK,w,S int32
var b,T,bM,bN,aL,U,V,bO,aM,aN,W,X,Y,bP,aO,bQ int32
var Z,x,aP,aQ,aR,aa,aS,aT,ab,ac,aU,aV,ad,ae,aW,af int32
var ag,aX,ah,ai,aY,aZ,a0,a1,a2,a3,a4,a5,bR,aj,a6,a7 int32
var ak,a8,al,am,a9,an,ao,ba,ap,aq,bb,bc,y,z,bS,bd int32
var be,bT,q,ar,as,bf,bU,bg,f,e,at,bh,bi,bj,au,av int32
var bV,bW,aw,bk,bl,bm,bn,ax,ay,az,A,B,bo,bX,C,bY int32
var bZ,b0,b1,b2,b3,b4,bp,bq,br,D,b5,E,b6,b7,b8,bs int32
var b9,F,G,H,I,ca,cb,bt,cc,g,h,bu,bv,cd,bw,j int32
var k,ce int32
d=0
bx=m.G0
l=bx-32
m.G0=l
r=Fn37997(m,l2)
a=m.M
if 2147483647<=uint32(r){goto q
}
J=int32(*_u8(a,uint32(l2)))
if uint32((J-48)&255)<=2{goto r
}
Fn17928(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn17929(m,9122547,79,9197195)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
bs=0
Fn17930(m,13,122,bs,bs)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
j=d
k=d
c:Fn17307(m,k)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
m.G0=l+32
return j
q:Fn17928(m)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Fn17929(m,9122547,67,9197195)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
aA=0
Fn17930(m,13,231,aA,aA)
a=m.M
bA=m.ExcPending
if bA==0{j=d
k=d
goto c
}
a:return 0
e:j=0
k=bw
goto c
f:Fn18829(m,bu,9122547,179)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
bw=bv
goto e
b:if g==l{bw=h
goto e
}
bu=g
bv=h
goto f
d:Fn17928(m)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
Fn17929(m,9122547,F,9197195)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
bt=0
Fn17930(m,13,G,bt,bt)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
g=H
h=I
goto b
r:if r<2{goto s
}
if r==2{j=d
k=d
goto c
}
aC=2
aD=J*40-1920
bE=int32(*_u8(a,uint32(l2)+1))
n=d
aE=l2+aC
c=l
K=d
aF=r-aC
aG=bE
s=24
t:switch aG-32{case 0,14:goto u
default:F=93
G=131
H=c
I=K
goto d
}
s:Fn17928(m)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
Fn17929(m,9122547,84,9197195)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
aB=0
Fn17930(m,13,138,aB,aB)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
j=d
k=d
goto c
v:if e==l{j=E
k=b
goto c
}
Fn18829(m,e,9122547,174)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
j=E
k=b
goto c
u:aH=0
o=aH
t=aH
u=aE
i=K
L=aF+1
w:N=int32(*_u8(a,uint32(u)))
switch N-32{case 0,14:goto x
default:}
O=base.I32_extend8_s(N)
if base.B2i32(uint32(O-48)<10)==0{goto y
}
if t!=0{goto g
}
if uint32(o)<429496721{goto g
}
if i!=0{v=i
goto h
}
aI=Fn17308(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if aI!=0{v=aI
goto h
}
g=c
h=0
goto b
i:if n==0{goto z
}
if S!=0{goto j
}
aL=w
A:U=aL
V=0
B:bO=U&127
*_u8(a,uint32(V+c))=uint8(bO)
aM=V+1
aN=int32(uint32(U)>>7)
if aN!=0{U=aN
V=aM
goto B
}
f=aM
e=c
at=s
k:bh=f+n
if l0!=0{goto C
}
E=bh
D:if 0<T{n=E
aE=u+1
c=e
K=b
aF=T
aG=N
s=at
goto t
}
goto v
x:w=o
S=t
b=i
T=L-2
goto i
E:w=P
S=Q
b=R
T=0
goto i
y:F=106
G=130
H=c
I=i
goto d
l:aJ=1
aK=L-aJ
if 2<=uint32(aK){o=P
t=Q
u=u+aJ
i=R
L=aK
goto w
}
goto E
F:P=o*10+O-48
Q=0
R=i
goto l
m:bI=Fn17399(m,p,10)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI==0{g=c
h=p
goto b
}
bK=Fn17397(m,p,O-48)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK==0{g=c
h=p
goto b
}
P=o
Q=1
R=p
goto l
g:if t==0{goto F
}
p=i
goto m
h:bG=Fn17316(m,v,o)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{g=c
h=v
goto b
}
p=v
goto m
j:W=0
X= *_i32(a,uint32(b)+4)
Y=X-1
bP=int32(*_u8(a,uint32(b)+16))
if bP&4!=0{goto G
}
if X==0{goto H
}
bR= *_i32(a,uint32(b))
aj= *_i32(a,uint32(bR+Y<<2))
a6=0
a7=16
ak=int32(uint32(aj)>>(uint(a7)%32))
if ak!=0{goto I
}
a8=a6
J:if ak!=0{goto K
}
al=aj
L:am=int32(uint32(al)>>8)
if am!=0{goto M
}
a9=0
N:if am!=0{goto O
}
an=al
P:ao=int32(uint32(an)>>4)
if ao!=0{goto Q
}
ba=0
R:if ao!=0{goto S
}
ap=an
T:aq=int32(uint32(ap)>>2)
if aq!=0{goto U
}
bb=0
V:if aq!=0{goto W
}
bc=ap
X:y=Y<<5|base.B2i32(aj!=a6)|a8|a9|ba|bb+base.B2i32(1<uint32(bc))
n:z=base.I32_div_s(y+6,int32(7))
if z<=s{q=c
ar=s
goto o
}
if c!=l{goto Y
}
Z:bd=z+32
be=Fn18826(m,bd,9122547,143)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if be!=0{q=be
ar=bd
goto o
}
bu=0
bv=b
goto f
z:if 49<uint32(J){goto aa
}
if!(uint32(w)<=39){F=125
G=147
H=c
I=b
goto d
}
aa:if S==0{aL=w+aD
goto A
}
bM=Fn17397(m,b,aD)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM==0{g=c
h=b
goto b
}
goto j
o:if uint32(y+12)<13{goto ab
}
as=0
ac:bf=Fn17396(m,b,128)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bf== -1{g=q
h=b
goto b
}
*_u8(a,uint32(as+q))=uint8(bf)
bg=as+1
if z!=bg{as=bg
goto ac
}
f=z
e=q
at=ar
goto k
G:aO= *_i32(a,uint32(b)+8)
if 0<aO{goto ad
}
a4=W
ae:if X!=0{goto af
}
a5=0
ag:y=a5
goto n
ad:bQ= *_i32(a,uint32(b))
Z=bQ
x=Y
aP=W
aQ=aO
aR=W
ah:if x!=0{goto ai
}
aa= -1
aj:aS=0
aT=16
ab= *_i32(a,uint32(Z))
ac=int32(uint32(ab)>>(uint(aT)%32))
if ac!=0{goto ak
}
aU=aS
al:aV=0
if ac!=0{goto am
}
ad=ab
an:ae=int32(uint32(ad)>>8)
if ae!=0{goto ao
}
aW=aV
ap:if ae!=0{goto aq
}
af=ad
ar:ag=int32(uint32(af)>>4)
if ag!=0{goto as
}
aX=0
at:if ag!=0{goto au
}
ah=af
av:ai=int32(uint32(ah)>>2)
if ai!=0{goto aw
}
aY=0
ax:if ai!=0{goto ay
}
aZ=ah
az:if x!=0{goto aA
}
a0=aU|base.B2i32(ab!=aV)|aW|aX|aY+base.B2i32(1<uint32(aZ))
aB:a1=(aa^-1)&32+aP+a0
a2=1
a3=aQ-a2
if a3!=0{Z=Z+4
x=x-a2
aP=a1
aQ=a3
aR=aa
goto ah
}
a4=a1
goto ae
ai:aa=aR
goto aj
ak:aU=aT
goto al
am:ad=ac
goto an
ao:aW=8
goto ap
aq:af=ae
goto ar
as:aX=4
goto at
au:ah=ag
goto av
aw:aY=2
goto ax
ay:aZ=ai
goto az
aA:a0=aS
goto aB
af:a5=a4
goto ag
H:y=0
goto n
I:a8=a7
goto J
K:al=ak
goto L
M:a9=8
goto N
O:an=am
goto P
Q:ba=4
goto R
S:ap=ao
goto T
U:bb=2
goto V
W:bc=aq
goto X
Y:Fn18829(m,c,9122547,141)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto Z
ab:f=0
e=q
at=ar
goto k
C:if l1<bh{goto aC
}
if f<2{D=n
goto p
}
bi=(f-1)&3
if bi!=0{goto aD
}
bn=f
ax=n
aE:if uint32(f-2)<3{D=ax
goto p
}
ay=ax
az=bn+4
aF:A=l0+ay
B=az+e
bo=5
bX=int32(*_u8(a,uint32(B-bo)))
C=128
bY=bX|C
*_u8(a,uint32(A))=uint8(bY)
bZ=int32(*_u8(a,uint32(B-6)))
b0=bZ|C
*_u8(a,uint32(A+1))=uint8(b0)
b1=int32(*_u8(a,uint32(B-7)))
b2=b1|C
*_u8(a,uint32(A+2))=uint8(b2)
b3=int32(*_u8(a,uint32(B-8)))
b4=b3|C
*_u8(a,uint32(A+3))=uint8(b4)
bp=4
bq=ay+bp
br=az-bp
if bo<br{ay=bq
az=br
goto aF
}
D=bq
p:b5=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(l0+D))=uint8(b5)
E=D+1
goto D
aC:F=164
G=107
H=e
I=b
goto d
aD:bj=bi
au=f
av=n
aG:bV=int32(*_u8(a,uint32(au+(e-1))))
bW=bV|128
*_u8(a,uint32(l0+av))=uint8(bW)
aw=1
bk=av+aw
bl=au-aw
bm=bj-aw
if bm!=0{bj=bm
au=bl
av=bk
goto aG
}
bn=bl
ax=bk
goto aE
}
func Fn18309(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al int32
var am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB int32
var aC,aD,aE,aF,aG,aH,aI,aJ,c,e,f,d,aK,g,h,aL int32
var i,j,aM,k,l,aN,aO,aP,aQ,aR,aS,aT,n,o,p,q int32
var r,s,t,u,v,w,x,y,z,A,B,b,C,D,E,F int32
var G,H,I,J,K,L,N,O,P,Q,R,S,T,U,V int32
W= *_i32(a,uint32(l1))
X= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l0))=W+X
Y= *_i32(a,uint32(l1)+4)
Z= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(l0)+4)=Y+Z
aa= *_i32(a,uint32(l1)+8)
ab= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l0)+8)=aa+ab
ac= *_i32(a,uint32(l1)+12)
ad= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(l0)+12)=ac+ad
ae= *_i32(a,uint32(l1)+16)
af= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(l0)+16)=ae+af
ag= *_i32(a,uint32(l1)+20)
ah= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(l0)+20)=ag+ah
ai= *_i32(a,uint32(l1)+24)
aj= *_i32(a,uint32(l1)+64)
*_i32(a,uint32(l0)+24)=ai+aj
ak= *_i32(a,uint32(l1)+28)
al= *_i32(a,uint32(l1)+68)
*_i32(a,uint32(l0)+28)=ak+al
am= *_i32(a,uint32(l1)+32)
an= *_i32(a,uint32(l1)+72)
*_i32(a,uint32(l0)+32)=am+an
ao= *_i32(a,uint32(l1)+36)
ap= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(l0)+36)=ao+ap
aq= *_i32(a,uint32(l1)+40)
ar= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+40)=aq-ar
as= *_i32(a,uint32(l1)+44)
at= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+44)=as-at
au= *_i32(a,uint32(l1)+48)
av= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+48)=au-av
aw= *_i32(a,uint32(l1)+52)
ax= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+52)=aw-ax
ay= *_i32(a,uint32(l1)+56)
az= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+56)=ay-az
aA= *_i32(a,uint32(l1)+60)
aB= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+60)=aA-aB
aC= *_i32(a,uint32(l1)+64)
aD= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+64)=aC-aD
aE= *_i32(a,uint32(l1)+68)
aF= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0)+68)=aE-aF
aG= *_i32(a,uint32(l1)+72)
aH= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l0)+72)=aG-aH
aI= *_i32(a,uint32(l1)+76)
aJ= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l0)+76)=aI-aJ
c=80
Fn18302(m,l0+c,l0,l2)
a=m.M
e=40
f=l0+e
Fn18302(m,f,f,l2+e)
a=m.M
d=120
Fn18302(m,l0+d,l2+d,l1+d)
a=m.M
Fn18302(m,l0,l1+c,l2+c)
a=m.M
aK= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l0)+80)
h= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0))=g-h
aL= *_i32(a,uint32(l0)+4)
i= *_i32(a,uint32(l0)+84)
j= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+4)=i-j
aM= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(l0)+88)
l= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+8)=k-l
aN= *_i32(a,uint32(l0)+36)
aO= *_i32(a,uint32(l0)+32)
aP= *_i32(a,uint32(l0)+28)
aQ= *_i32(a,uint32(l0)+24)
aR= *_i32(a,uint32(l0)+20)
aS= *_i32(a,uint32(l0)+16)
aT= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+92)
o= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+12)=n-o
p= *_i32(a,uint32(l0)+96)
q= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+16)=p-q
r= *_i32(a,uint32(l0)+100)
s= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+20)=r-s
t= *_i32(a,uint32(l0)+104)
u= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+24)=t-u
v= *_i32(a,uint32(l0)+108)
w= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l0)+28)=v-w
x= *_i32(a,uint32(l0)+112)
y= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+32)=x-y
z= *_i32(a,uint32(l0)+76)
A= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+72)=x+y
*_i32(a,uint32(l0)+68)=v+w
*_i32(a,uint32(l0)+64)=t+u
*_i32(a,uint32(l0)+60)=r+s
*_i32(a,uint32(l0)+56)=p+q
*_i32(a,uint32(l0)+52)=n+o
*_i32(a,uint32(l0)+48)=k+l
*_i32(a,uint32(l0)+44)=i+j
*_i32(a,uint32(l0)+40)=g+h
*_i32(a,uint32(l0)+76)=z+A
*_i32(a,uint32(l0)+36)=A-z
B= *_i32(a,uint32(l0)+120)
b=1
C=aK<<(uint(b)%32)
*_i32(a,uint32(l0)+80)=B+C
D= *_i32(a,uint32(l0)+124)
E=aL<<(uint(b)%32)
*_i32(a,uint32(l0)+84)=D+E
F= *_i32(a,uint32(l0)+128)
G=aM<<(uint(b)%32)
*_i32(a,uint32(l0)+88)=F+G
H= *_i32(a,uint32(l0)+132)
I=aT<<(uint(b)%32)
*_i32(a,uint32(l0)+92)=H+I
J= *_i32(a,uint32(l0)+136)
K=aS<<(uint(b)%32)
*_i32(a,uint32(l0)+96)=J+K
L= *_i32(a,uint32(l0)+140)
N=aR<<(uint(b)%32)
*_i32(a,uint32(l0)+100)=L+N
O= *_i32(a,uint32(l0)+144)
P=aQ<<(uint(b)%32)
*_i32(a,uint32(l0)+104)=O+P
Q= *_i32(a,uint32(l0)+148)
R=aP<<(uint(b)%32)
*_i32(a,uint32(l0)+108)=Q+R
S= *_i32(a,uint32(l0)+152)
T=aO<<(uint(b)%32)
*_i32(a,uint32(l0)+112)=S+T
*_i32(a,uint32(l0)+120)=C-B
*_i32(a,uint32(l0)+124)=E-D
*_i32(a,uint32(l0)+128)=G-F
*_i32(a,uint32(l0)+132)=I-H
*_i32(a,uint32(l0)+136)=K-J
*_i32(a,uint32(l0)+140)=N-L
*_i32(a,uint32(l0)+144)=P-O
*_i32(a,uint32(l0)+148)=R-Q
*_i32(a,uint32(l0)+152)=T-S
U=aN<<(uint(b)%32)
V= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(l0)+156)=U-V
*_i32(a,uint32(l0)+116)=U+V
return
}
func Fn19938(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,aj,ak,e,b,f,d,al,g,am,an,w,x,ao,y,z int32
var ap,h,A,B,aq,C,i,D,E,F,G,H,ar,j,as,at int32
var au,av,aw,I,ax,k,J,ay,K,az,aA,l,aB,L,N,O int32
var aC,n,aD,P,Q,aE,R,aF,aG,o,aH,S,T,U,aI,p int32
var aJ,V,W,aK,X,aL,aM,q,aN,Y,Z,aa,aO,r,aP,ab int32
var ac,aQ,ad,aR,aS,s,aT,ae,af,ag,aU,aV,t,ah,ai,aW int32
var u,c int32
var aX,aY int64
v=1
if l1==0{c=v
goto b
}
aj= *_i32(a,uint32(l1)+16)
ak= *_i32(a,uint32(l0)+16)
e=aj|ak
if e&16!=0{goto F
}
G:if e&8!=0{c=v
goto b
}
b=e&1
f= *_i32(a,uint32(l1)+24)
d=e&2
if d==0{goto H
}
*_i32(a,uint32(l0)+24)=f
am= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0)+28)=am
aX= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(l0)+32)=aX
an= *_i32(a,uint32(l0)+20)
D=an
I:E=D& -3
*_i32(a,uint32(l0)+20)=E
aY= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=aY
F=E
J:if e&4!=0{goto K
}
H=F
L:ar= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+20)=H|ar
j= *_i32(a,uint32(l1)+40)
if d==0{goto M
}
av=Fn19939(m,l0,j)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{goto N
}
return 0
b:return c
F: *_i32(a,uint32(l0)+16)=0
goto G
c:z= *_i32(a,uint32(l1)+32)
if z!= -1{goto O
}
P:h= *_i32(a,uint32(l1)+36)
if h== -1{goto i
}
if b!=0{C=h
goto Q
}
B=h
R:aq= *_i32(a,uint32(l0)+36)
if aq!= -1{goto i
}
C=B
Q: *_i32(a,uint32(l0)+36)=C
i:i= *_i32(a,uint32(l0)+20)
if i&2!=0{F=i
goto J
}
D=i
goto I
o: *_i32(a,uint32(l0)+28)=y
goto c
p:ao= *_i32(a,uint32(l0)+28)
if ao!=0{goto c
}
y=x
goto o
S:w= *_i32(a,uint32(l1)+28)
if w==0{goto c
}
x=w
goto p
H:if f!=0{goto T
}
U:g= *_i32(a,uint32(l1)+28)
if g==0{goto c
}
if b!=0{y=g
goto o
}
x=g
goto p
T:if b==0{goto V
}
W: *_i32(a,uint32(l0)+24)=f
goto U
V:al= *_i32(a,uint32(l0)+24)
if al!=0{goto S
}
goto W
X:A= *_i32(a,uint32(l1)+36)
if A== -1{goto i
}
B=A
goto R
O:if b==0{goto Y
}
Z: *_i32(a,uint32(l0)+32)=z
goto P
Y:ap= *_i32(a,uint32(l0)+32)
if ap!= -1{goto X
}
goto Z
K:G=0
*_i32(a,uint32(l0)+20)=G
H=G
goto L
d:c=1
goto b
j: *_i32(a,uint32(l0)+72)=u
goto d
q:aW= *_i32(a,uint32(l0)+72)
if aW!=0{goto d
}
u=ai
goto j
aa:ah= *_i32(a,uint32(l1)+72)
if ah==0{goto d
}
ai=ah
goto q
r:t= *_i32(a,uint32(l1)+72)
if t==0{goto d
}
if b==0{ai=t
goto q
}
u=t
goto j
k:s= *_i32(a,uint32(l0)+68)
if s!=0{goto ab
}
ac:Fn19451(m,s,12256)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
ae=0
*_i32(a,uint32(l0)+68)=ae
af= *_i32(a,uint32(l1)+68)
if af!=0{goto ad
}
s:if d==0{goto r
}
aV= *_i32(a,uint32(l1)+72)
u=aV
goto j
e:aR= *_i32(a,uint32(l1)+68)
if aR==0{goto r
}
if b!=0{goto k
}
aS= *_i32(a,uint32(l0)+68)
if aS!=0{goto aa
}
goto k
t: *_i32(a,uint32(l0)+64)=ad
goto e
u:aQ= *_i32(a,uint32(l0)+64)
if aQ!=0{goto e
}
ad=ac
goto t
ae:ab= *_i32(a,uint32(l1)+64)
if ab==0{goto e
}
ac=ab
goto u
af:aP= *_i32(a,uint32(l1)+64)
*_i32(a,uint32(l0)+64)=aP
goto k
v:r= *_i32(a,uint32(l1)+64)
if r==0{goto e
}
if b!=0{ad=r
goto t
}
ac=r
goto u
l:q= *_i32(a,uint32(l0)+60)
if q!=0{goto ag
}
ah:Fn19451(m,q,12256)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Y=0
*_i32(a,uint32(l0)+60)=Y
Z= *_i32(a,uint32(l1)+60)
if Z!=0{goto ai
}
aj:if d!=0{goto af
}
goto v
f:aL= *_i32(a,uint32(l1)+60)
if aL==0{goto v
}
if b!=0{goto l
}
aM= *_i32(a,uint32(l0)+60)
if aM!=0{goto ae
}
goto l
w: *_i32(a,uint32(l0)+56)=X
goto f
x:aK= *_i32(a,uint32(l0)+56)
if aK!=0{goto f
}
X=W
goto w
ak:V= *_i32(a,uint32(l1)+56)
if V==0{goto f
}
W=V
goto x
al:aJ= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(l0)+56)=aJ
goto l
y:p= *_i32(a,uint32(l1)+56)
if p==0{goto f
}
if b!=0{X=p
goto w
}
W=p
goto x
m:o= *_i32(a,uint32(l0)+52)
if o!=0{goto am
}
an:Fn19451(m,o,12256)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
S=0
*_i32(a,uint32(l0)+52)=S
T= *_i32(a,uint32(l1)+52)
if T!=0{goto ao
}
ap:if d!=0{goto al
}
goto y
g:aF= *_i32(a,uint32(l1)+52)
if aF==0{goto y
}
if b!=0{goto m
}
aG= *_i32(a,uint32(l0)+52)
if aG!=0{goto ak
}
goto m
z: *_i32(a,uint32(l0)+48)=R
goto g
A:aE= *_i32(a,uint32(l0)+48)
if aE!=0{goto g
}
R=Q
goto z
aq:P= *_i32(a,uint32(l1)+48)
if P==0{goto g
}
Q=P
goto A
ar:aD= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l0)+48)=aD
goto m
B:n= *_i32(a,uint32(l1)+48)
if n==0{goto g
}
if b!=0{R=n
goto z
}
Q=n
goto A
n:l= *_i32(a,uint32(l0)+44)
if l!=0{goto as
}
at:Fn19451(m,l,12256)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
L=0
*_i32(a,uint32(l0)+44)=L
N= *_i32(a,uint32(l1)+44)
if N!=0{goto au
}
av:if d!=0{goto ar
}
goto B
h:az= *_i32(a,uint32(l1)+44)
if az==0{goto B
}
if b!=0{goto n
}
aA= *_i32(a,uint32(l0)+44)
if aA!=0{goto aq
}
goto n
C: *_i32(a,uint32(l0)+76)=K
goto h
D:ay= *_i32(a,uint32(l0)+76)
if ay!=0{goto h
}
K=J
goto C
E:k= *_i32(a,uint32(l1)+76)
if k==0{goto h
}
if b!=0{K=k
goto C
}
J=k
goto D
N:ax= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(l0)+76)=ax
goto n
aw:I= *_i32(a,uint32(l1)+76)
if I!=0{J=I
goto D
}
goto h
M:if j==0{goto E
}
if b==0{goto ax
}
ay:at=Fn19939(m,l0,j)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{goto E
}
return 0
ax:as= *_i32(a,uint32(l0)+40)
if as!=0{goto aw
}
goto ay
a:return 0
as: *_i32(a,uint32(l)+24)=12255
goto at
au:O=Fn19433(m,N,12257,12256)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(l0)+44)=O
if O==0{c=L
goto b
}
goto av
am: *_i32(a,uint32(o)+24)=12255
goto an
ao:U=Fn19433(m,T,12257,12256)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(l0)+52)=U
if U==0{c=S
goto b
}
goto ap
ag: *_i32(a,uint32(q)+24)=12255
goto ah
ai:aa=Fn19433(m,Z,12257,12256)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(l0)+60)=aa
if aa==0{c=Y
goto b
}
goto aj
ab: *_i32(a,uint32(s)+24)=12255
goto ac
ad:ag=Fn19433(m,af,12257,12256)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(l0)+68)=ag
if ag==0{c=ae
goto b
}
goto s
goto s
}
func Fn20213(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var a1,a2,a3,h,w,a4,P,q,x,y,Q,a5,R,a6,z,S int32
var a7,b,a8,d,e,T,a9,U,i,ba,V,bb,W,bc,X,bd int32
var Y,be,Z,bf,aa,bg,ab,bh,ac,bi,ad,bj,ae,bk,af,bl int32
var ag,bm,ah,bn,bo,bp,ai,bq,br,aj,ak,bs,bt,bu,bv,al int32
var r,A,s,B,am,C,an,D,l,E,F,ao,bw,ap,bx,G int32
var aq,by,c,bz,f,g,ar,bA,as,j,bB,at,bC,au,bD,av int32
var bE,aw,bF,ax,bG,ay,bH,az,bI,aA,bJ,aB,bK,aC,bL,aD int32
var bM,aE,bN,aF,bO,bP,bQ,aG,bR,bS,aH,H,aI,aJ,bT,bU int32
var bV,aK,aL,aM,n,t,k,bW,bX,bY,aN,o,aO,aP,bZ,aQ int32
var b0,b1,I,b2,b3,b4,J,u,b5,b6,b7,aR,aS,b8,aT int32
var K,p,aU,aV,L,v,N,O,b9,ca,aW,cb,cc,aX,aY,aZ int64
var cd,ce,cf,cg,ch,ci,a0,cj,ck,cl,cm,cn,co,cp,cq int64
a1=m.G0
a2=m.G4
if a1-a2<65536{goto f
}
a3=m.G0
h=a3-16
m.G0=h
K= *_i64(a,uint32(l0)+80)
w=int32(uint32(l3)>>4)
p=K+base.I64_extend_i32_u(w)
if w==0{goto c
}
if 4294967295<uint64(p){goto c
}
a4= *_i32(a,uint32(l0)+16)
if a4==0{goto c
}
P=base.I32_clz(int32(uint32(base.I32_wrap_i64(p))>>1))
q=32-P
x= *_i32(a,uint32(l0)+20)
if uint32(x)<uint32(q){goto g
}
h:ak= *_i32(a,uint32(l0)+64)
if ak==0{goto b
}
bs= *_i32(a,uint32(l0)+8)
bt= *_i32(a,uint32(l0)+80)
bu= *_i32(a,uint32(l0)+16)
m.T0[bu].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32))(m,l1,l2,w,bs,bt+1,l0+120,ak,l0+136)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
al=l3& -16
n=l1+al
t=l2+al
d:k=l3&15
if k!=0{goto i
}
j: *_i64(a,uint32(l0)+80)=p
aT=1
k:m.G0=h+16
return aT
f:base.Wasm_trap_unreachable()
for{}
b:aT=0
goto k
c:aU=K+1
if uint64(p)<uint64(aU){n=l1
t=l2
goto d
}
A=l1
B=l2
L=K
N=aU
r=A
s=B
aV=L
v=N
l:if aV&1==0{H=0
goto e
}
am=0
C= -1
O=v
m:an=1
D=am-an
if O&2==0{am=D
C=C-an
O=int64(uint64(O)>>1)
goto m
}
l=0-D
E= *_i32(a,uint32(l0)+20)
if uint32(l)<=uint32(E){H=l
goto e
}
F= *_i32(a,uint32(l0)+24)
if uint32(F)<=uint32(l){goto n
}
o:G=E<<4
aq=C+E
p:by= *_i32(a,uint32(l0)+64)
c=by+G
bz=int32(*_i8(a,uint32(c)))
f=1
g=c+16
ar=int32(*_u8(a,uint32(c)+15))
bA=ar<<(uint(f)%32)
*_u8(a,uint32(g)+15)=uint8(bA)
as=int32(*_u8(a,uint32(c)+14))
j=7
bB=as<<(uint(f)%32)|int32(uint32(ar)>>(uint(j)%32))
*_u8(a,uint32(g)+14)=uint8(bB)
at=int32(*_u8(a,uint32(c)+13))
bC=at<<(uint(f)%32)|int32(uint32(as)>>(uint(j)%32))
*_u8(a,uint32(g)+13)=uint8(bC)
au=int32(*_u8(a,uint32(c)+12))
bD=au<<(uint(f)%32)|int32(uint32(at)>>(uint(j)%32))
*_u8(a,uint32(g)+12)=uint8(bD)
av=int32(*_u8(a,uint32(c)+11))
bE=av<<(uint(f)%32)|int32(uint32(au)>>(uint(j)%32))
*_u8(a,uint32(g)+11)=uint8(bE)
aw=int32(*_u8(a,uint32(c)+10))
bF=aw<<(uint(f)%32)|int32(uint32(av)>>(uint(j)%32))
*_u8(a,uint32(g)+10)=uint8(bF)
ax=int32(*_u8(a,uint32(c)+9))
bG=ax<<(uint(f)%32)|int32(uint32(aw)>>(uint(j)%32))
*_u8(a,uint32(g)+9)=uint8(bG)
ay=int32(*_u8(a,uint32(c)+8))
bH=ay<<(uint(f)%32)|int32(uint32(ax)>>(uint(j)%32))
*_u8(a,uint32(g)+8)=uint8(bH)
az=int32(*_u8(a,uint32(c)+7))
bI=az<<(uint(f)%32)|int32(uint32(ay)>>(uint(j)%32))
*_u8(a,uint32(g)+7)=uint8(bI)
aA=int32(*_u8(a,uint32(c)+6))
bJ=aA<<(uint(f)%32)|int32(uint32(az)>>(uint(j)%32))
*_u8(a,uint32(g)+6)=uint8(bJ)
aB=int32(*_u8(a,uint32(c)+5))
bK=aB<<(uint(f)%32)|int32(uint32(aA)>>(uint(j)%32))
*_u8(a,uint32(g)+5)=uint8(bK)
aC=int32(*_u8(a,uint32(c)+4))
bL=aC<<(uint(f)%32)|int32(uint32(aB)>>(uint(j)%32))
*_u8(a,uint32(g)+4)=uint8(bL)
aD=int32(*_u8(a,uint32(c)+3))
bM=aD<<(uint(f)%32)|int32(uint32(aC)>>(uint(j)%32))
*_u8(a,uint32(g)+3)=uint8(bM)
aE=int32(*_u8(a,uint32(c)+2))
bN=aE<<(uint(f)%32)|int32(uint32(aD)>>(uint(j)%32))
*_u8(a,uint32(g)+2)=uint8(bN)
aF=int32(*_u8(a,uint32(c)+1))
bO=aF<<(uint(f)%32)|int32(uint32(aE)>>(uint(j)%32))
*_u8(a,uint32(g)+1)=uint8(bO)
bP=int32(*_u8(a,uint32(c)))
bQ=bP<<(uint(f)%32)|int32(uint32(aF)>>(uint(j)%32))
*_u8(a,uint32(g))=uint8(bQ)
aG=c+31
bR=int32(*_u8(a,uint32(aG)))
bS=bR^int32(uint32(bz)>>7)&135
*_u8(a,uint32(aG))=uint8(bS)
aH=aq+1
if aH!=0{G=G+16
aq=aH
goto p
}
*_i32(a,uint32(l0)+20)=l
H=l
e:aI= *_i32(a,uint32(l0)+64)
if aI==0{goto b
}
aJ=aI+H<<4
b9= *_i64(a,uint32(aJ))
ca= *_i64(a,uint32(l0)+120)
aW=b9^ca
*_i64(a,uint32(l0)+120)=aW
cb= *_i64(a,uint32(aJ)+8)
cc= *_i64(a,uint32(l0)+128)
aX=cb^cc
*_i64(a,uint32(l0)+128)=aX
aY= *_i64(a,uint32(r)+8)
aZ= *_i64(a,uint32(r))
cd= *_i64(a,uint32(l0)+136)
*_i64(a,uint32(l0)+136)=aZ^cd
ce= *_i64(a,uint32(l0)+144)
*_i64(a,uint32(l0)+144)=aY^ce
*_i64(a,uint32(h))=aW^aZ
*_i64(a,uint32(h)+8)=aY^aX
bT= *_i32(a,uint32(l0)+8)
bU= *_i32(a,uint32(l0))
m.T0[bU].(func(*base.Module,int32,int32,int32))(m,h,h,bT)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
cf= *_i64(a,uint32(l0)+120)
cg= *_i64(a,uint32(h)+8)
ch= *_i64(a,uint32(l0)+128)
*_i64(a,uint32(s)+8)=cg^ch
ci= *_i64(a,uint32(h))
*_i64(a,uint32(s))=cf^ci
aK=16
aL=s+aK
aM=r+aK
a0=v+1
if uint64(a0)<=uint64(p){A=aM
B=aL
L=v
N=a0
r=A
s=B
aV=L
v=N
goto l
}
n=aM
t=aL
goto d
g:y= *_i32(a,uint32(l0)+24)
if uint32(y)<=uint32(q){goto q
}
r:z=x<<4
S=x+P-32
s:a7= *_i32(a,uint32(l0)+64)
b=a7+z
a8=int32(*_i8(a,uint32(b)))
d=1
e=b+16
T=int32(*_u8(a,uint32(b)+15))
a9=T<<(uint(d)%32)
*_u8(a,uint32(e)+15)=uint8(a9)
U=int32(*_u8(a,uint32(b)+14))
i=7
ba=U<<(uint(d)%32)|int32(uint32(T)>>(uint(i)%32))
*_u8(a,uint32(e)+14)=uint8(ba)
V=int32(*_u8(a,uint32(b)+13))
bb=V<<(uint(d)%32)|int32(uint32(U)>>(uint(i)%32))
*_u8(a,uint32(e)+13)=uint8(bb)
W=int32(*_u8(a,uint32(b)+12))
bc=W<<(uint(d)%32)|int32(uint32(V)>>(uint(i)%32))
*_u8(a,uint32(e)+12)=uint8(bc)
X=int32(*_u8(a,uint32(b)+11))
bd=X<<(uint(d)%32)|int32(uint32(W)>>(uint(i)%32))
*_u8(a,uint32(e)+11)=uint8(bd)
Y=int32(*_u8(a,uint32(b)+10))
be=Y<<(uint(d)%32)|int32(uint32(X)>>(uint(i)%32))
*_u8(a,uint32(e)+10)=uint8(be)
Z=int32(*_u8(a,uint32(b)+9))
bf=Z<<(uint(d)%32)|int32(uint32(Y)>>(uint(i)%32))
*_u8(a,uint32(e)+9)=uint8(bf)
aa=int32(*_u8(a,uint32(b)+8))
bg=aa<<(uint(d)%32)|int32(uint32(Z)>>(uint(i)%32))
*_u8(a,uint32(e)+8)=uint8(bg)
ab=int32(*_u8(a,uint32(b)+7))
bh=ab<<(uint(d)%32)|int32(uint32(aa)>>(uint(i)%32))
*_u8(a,uint32(e)+7)=uint8(bh)
ac=int32(*_u8(a,uint32(b)+6))
bi=ac<<(uint(d)%32)|int32(uint32(ab)>>(uint(i)%32))
*_u8(a,uint32(e)+6)=uint8(bi)
ad=int32(*_u8(a,uint32(b)+5))
bj=ad<<(uint(d)%32)|int32(uint32(ac)>>(uint(i)%32))
*_u8(a,uint32(e)+5)=uint8(bj)
ae=int32(*_u8(a,uint32(b)+4))
bk=ae<<(uint(d)%32)|int32(uint32(ad)>>(uint(i)%32))
*_u8(a,uint32(e)+4)=uint8(bk)
af=int32(*_u8(a,uint32(b)+3))
bl=af<<(uint(d)%32)|int32(uint32(ae)>>(uint(i)%32))
*_u8(a,uint32(e)+3)=uint8(bl)
ag=int32(*_u8(a,uint32(b)+2))
bm=ag<<(uint(d)%32)|int32(uint32(af)>>(uint(i)%32))
*_u8(a,uint32(e)+2)=uint8(bm)
ah=int32(*_u8(a,uint32(b)+1))
bn=ah<<(uint(d)%32)|int32(uint32(ag)>>(uint(i)%32))
*_u8(a,uint32(e)+1)=uint8(bn)
bo=int32(*_u8(a,uint32(b)))
bp=bo<<(uint(d)%32)|int32(uint32(ah)>>(uint(i)%32))
*_u8(a,uint32(e))=uint8(bp)
ai=b+31
bq=int32(*_u8(a,uint32(ai)))
br=bq^int32(uint32(a8)>>7)&135
*_u8(a,uint32(ai))=uint8(br)
aj=S+1
if aj!=0{z=z+16
S=aj
goto s
}
*_i32(a,uint32(l0)+20)=q
goto h
q:Q=y+(q-y)&60+4
*_i32(a,uint32(l0)+24)=Q
a5= *_i32(a,uint32(l0)+64)
R=Fn18723(m,a5,Q,16,9134719,113)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if R==0{goto b
}
*_i32(a,uint32(l0)+64)=R
goto r
a:return 0
n:ao=F+(0-(D+F))&-4+4
*_i32(a,uint32(l0)+24)=ao
bw= *_i32(a,uint32(l0)+64)
ap=Fn18723(m,bw,ao,16,9134719,113)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if ap==0{goto b
}
*_i32(a,uint32(l0)+64)=ap
goto o
i:cj= *_i64(a,uint32(l0)+32)
ck= *_i64(a,uint32(l0)+120)
*_i64(a,uint32(l0)+120)=cj^ck
cl= *_i64(a,uint32(l0)+40)
cm= *_i64(a,uint32(l0)+128)
*_i64(a,uint32(l0)+128)=cl^cm
bW= *_i32(a,uint32(l0)+8)
bX= *_i32(a,uint32(l0))
m.T0[bX].(func(*base.Module,int32,int32,int32))(m,l0+120,h,bW)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
aN=0
if k!=1{goto t
}
u=aN
u:b5=int32(*_u8(a,uint32(u+h)))
b6=int32(*_u8(a,uint32(n+u)))
b7=b5^b6
*_u8(a,uint32(t+u))=uint8(b7)
v:aR=h+k
aS=16-k
if aS!=0{goto w
}
x:if k!=0{goto y
}
z:b8=128
*_u8(a,uint32(aR))=uint8(b8)
cn= *_i64(a,uint32(l0)+136)
co= *_i64(a,uint32(h))
*_i64(a,uint32(l0)+136)=cn^co
cp= *_i64(a,uint32(l0)+144)
cq= *_i64(a,uint32(h)+8)
*_i64(a,uint32(l0)+144)=cp^cq
goto j
t:o=aN
A:aO=t+o
aP=o+h
bZ=int32(*_u8(a,uint32(aP)))
aQ=n+o
b0=int32(*_u8(a,uint32(aQ)))
b1=bZ^b0
*_u8(a,uint32(aO))=uint8(b1)
I=1
b2=int32(*_u8(a,uint32(aP+I)))
b3=int32(*_u8(a,uint32(aQ+I)))
b4=b2^b3
*_u8(a,uint32(aO+I))=uint8(b4)
J=o+2
if l3&14!=J{o=J
goto A
}
if l3&1==0{goto v
}
u=J
goto u
w:base.MemoryFill(m,aR,int32(0),aS)
goto x
y:base.MemoryCopy(m,h,n,k)
goto z
}
func Fn20214(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var a0,a1,a2,b,x,a3,S,q,y,z,T,a4,U,a5,A,V int32
var a6,c,a7,e,f,W,a8,X,i,a9,Y,ba,Z,bb,aa,bc int32
var ab,bd,ac,be,ad,bf,ae,bg,af,bh,ag,bi,ah,bj,ai,bk int32
var aj,bl,ak,bm,bn,bo,al,bp,bq,am,an,r,B,s,C,ao int32
var D,ap,E,k,F,G,aq,br,ar,bs,H,as,bt,d,bu,g int32
var h,at,bv,au,j,bw,av,bx,aw,by,ax,bz,ay,bA,az,bB int32
var aA,bC,aB,bD,aC,bE,aD,bF,aE,bG,aF,bH,aG,bI,aH,bJ int32
var bK,bL,aI,bM,bN,aJ,I,aK,aL,bO,bP,bQ,aM,aN,aO,bR int32
var bS,bT,bU,aP,t,l,n,bV,bW,bX,aQ,o,aR,aS,bY,aT int32
var bZ,b0,J,b1,b2,b3,K,u,b4,b5,b6,b7,v int32
var L,p,aU,aV,N,w,O,P,b8,b9,aW,ca,cb,aX,cc,cd int64
var ce,cf,Q,cg,ch,ci,R,cj,aY,ck,cl,cm,cn,aZ,co,cp int64
var cq,cr int64
a0=m.G0
a1=m.G4
if a0-a1<65536{goto g
}
a2=m.G0
b=a2-16
m.G0=b
L= *_i64(a,uint32(l0)+80)
x=int32(uint32(l3)>>4)
p=L+base.I64_extend_i32_u(x)
if x==0{goto b
}
if 4294967295<uint64(p){goto b
}
a3= *_i32(a,uint32(l0)+16)
if a3==0{goto b
}
S=base.I32_clz(int32(uint32(base.I32_wrap_i64(p))>>1))
q=32-S
y= *_i32(a,uint32(l0)+20)
if uint32(y)<uint32(q){goto h
}
i:an= *_i32(a,uint32(l0)+64)
if an!=0{goto j
}
v=0
c:m.G0=b+16
return v
g:base.Wasm_trap_unreachable()
for{}
d:n=l3&15
if n!=0{goto k
}
l: *_i64(a,uint32(l0)+80)=p
v=1
goto c
j:bR= *_i32(a,uint32(l0)+12)
bS= *_i32(a,uint32(l0)+80)
bT= *_i32(a,uint32(l0)+16)
m.T0[bT].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32))(m,l1,l2,x,bR,bS+1,l0+120,an,l0+136)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
aP=l3& -16
t=l1+aP
l=l2+aP
goto d
b:aU=L+1
if uint64(p)<uint64(aU){t=l1
l=l2
goto d
}
B=l1
C=l2
N=L
O=aU
r=B
s=C
aV=N
w=O
m:if aV&1==0{I=0
goto e
}
ao=0
D= -1
P=w
n:ap=1
E=ao-ap
if P&2==0{ao=E
D=D-ap
P=int64(uint64(P)>>1)
goto n
}
k=0-E
F= *_i32(a,uint32(l0)+20)
if uint32(k)<=uint32(F){I=k
goto e
}
G= *_i32(a,uint32(l0)+24)
if uint32(G)<=uint32(k){goto o
}
p:H=F<<4
as=D+F
q:bt= *_i32(a,uint32(l0)+64)
d=bt+H
bu=int32(*_i8(a,uint32(d)))
g=1
h=d+16
at=int32(*_u8(a,uint32(d)+15))
bv=at<<(uint(g)%32)
*_u8(a,uint32(h)+15)=uint8(bv)
au=int32(*_u8(a,uint32(d)+14))
j=7
bw=au<<(uint(g)%32)|int32(uint32(at)>>(uint(j)%32))
*_u8(a,uint32(h)+14)=uint8(bw)
av=int32(*_u8(a,uint32(d)+13))
bx=av<<(uint(g)%32)|int32(uint32(au)>>(uint(j)%32))
*_u8(a,uint32(h)+13)=uint8(bx)
aw=int32(*_u8(a,uint32(d)+12))
by=aw<<(uint(g)%32)|int32(uint32(av)>>(uint(j)%32))
*_u8(a,uint32(h)+12)=uint8(by)
ax=int32(*_u8(a,uint32(d)+11))
bz=ax<<(uint(g)%32)|int32(uint32(aw)>>(uint(j)%32))
*_u8(a,uint32(h)+11)=uint8(bz)
ay=int32(*_u8(a,uint32(d)+10))
bA=ay<<(uint(g)%32)|int32(uint32(ax)>>(uint(j)%32))
*_u8(a,uint32(h)+10)=uint8(bA)
az=int32(*_u8(a,uint32(d)+9))
bB=az<<(uint(g)%32)|int32(uint32(ay)>>(uint(j)%32))
*_u8(a,uint32(h)+9)=uint8(bB)
aA=int32(*_u8(a,uint32(d)+8))
bC=aA<<(uint(g)%32)|int32(uint32(az)>>(uint(j)%32))
*_u8(a,uint32(h)+8)=uint8(bC)
aB=int32(*_u8(a,uint32(d)+7))
bD=aB<<(uint(g)%32)|int32(uint32(aA)>>(uint(j)%32))
*_u8(a,uint32(h)+7)=uint8(bD)
aC=int32(*_u8(a,uint32(d)+6))
bE=aC<<(uint(g)%32)|int32(uint32(aB)>>(uint(j)%32))
*_u8(a,uint32(h)+6)=uint8(bE)
aD=int32(*_u8(a,uint32(d)+5))
bF=aD<<(uint(g)%32)|int32(uint32(aC)>>(uint(j)%32))
*_u8(a,uint32(h)+5)=uint8(bF)
aE=int32(*_u8(a,uint32(d)+4))
bG=aE<<(uint(g)%32)|int32(uint32(aD)>>(uint(j)%32))
*_u8(a,uint32(h)+4)=uint8(bG)
aF=int32(*_u8(a,uint32(d)+3))
bH=aF<<(uint(g)%32)|int32(uint32(aE)>>(uint(j)%32))
*_u8(a,uint32(h)+3)=uint8(bH)
aG=int32(*_u8(a,uint32(d)+2))
bI=aG<<(uint(g)%32)|int32(uint32(aF)>>(uint(j)%32))
*_u8(a,uint32(h)+2)=uint8(bI)
aH=int32(*_u8(a,uint32(d)+1))
bJ=aH<<(uint(g)%32)|int32(uint32(aG)>>(uint(j)%32))
*_u8(a,uint32(h)+1)=uint8(bJ)
bK=int32(*_u8(a,uint32(d)))
bL=bK<<(uint(g)%32)|int32(uint32(aH)>>(uint(j)%32))
*_u8(a,uint32(h))=uint8(bL)
aI=d+31
bM=int32(*_u8(a,uint32(aI)))
bN=bM^int32(uint32(bu)>>7)&135
*_u8(a,uint32(aI))=uint8(bN)
aJ=as+1
if aJ!=0{H=H+16
as=aJ
goto q
}
*_i32(a,uint32(l0)+20)=k
I=k
e:aK= *_i32(a,uint32(l0)+64)
if aK==0{goto f
}
aL=aK+I<<4
b8= *_i64(a,uint32(aL))
b9= *_i64(a,uint32(l0)+120)
aW=b8^b9
*_i64(a,uint32(l0)+120)=aW
ca= *_i64(a,uint32(aL)+8)
cb= *_i64(a,uint32(l0)+128)
aX=ca^cb
*_i64(a,uint32(l0)+128)=aX
cc= *_i64(a,uint32(r))
*_i64(a,uint32(b))=cc^aW
cd= *_i64(a,uint32(r)+8)
*_i64(a,uint32(b)+8)=cd^aX
bO= *_i32(a,uint32(l0)+12)
bP= *_i32(a,uint32(l0)+4)
m.T0[bP].(func(*base.Module,int32,int32,int32))(m,b,b,bO)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
ce= *_i64(a,uint32(b))
cf= *_i64(a,uint32(l0)+120)
Q=ce^cf
cg= *_i64(a,uint32(l0)+136)
*_i64(a,uint32(l0)+136)=Q^cg
ch= *_i64(a,uint32(b)+8)
ci= *_i64(a,uint32(l0)+128)
R=ch^ci
cj= *_i64(a,uint32(l0)+144)
*_i64(a,uint32(l0)+144)=R^cj
*_i64(a,uint32(s)+8)=R
*_i64(a,uint32(s))=Q
*_i64(a,uint32(b))=Q
*_i64(a,uint32(b)+8)=R
aM=16
aN=s+aM
aO=r+aM
aY=w+1
if uint64(aY)<=uint64(p){B=aO
C=aN
N=w
O=aY
r=B
s=C
aV=N
w=O
goto m
}
t=aO
l=aN
goto d
h:z= *_i32(a,uint32(l0)+24)
if uint32(z)<=uint32(q){goto r
}
s:A=y<<4
V=y+S-32
t:a6= *_i32(a,uint32(l0)+64)
c=a6+A
a7=int32(*_i8(a,uint32(c)))
e=1
f=c+16
W=int32(*_u8(a,uint32(c)+15))
a8=W<<(uint(e)%32)
*_u8(a,uint32(f)+15)=uint8(a8)
X=int32(*_u8(a,uint32(c)+14))
i=7
a9=X<<(uint(e)%32)|int32(uint32(W)>>(uint(i)%32))
*_u8(a,uint32(f)+14)=uint8(a9)
Y=int32(*_u8(a,uint32(c)+13))
ba=Y<<(uint(e)%32)|int32(uint32(X)>>(uint(i)%32))
*_u8(a,uint32(f)+13)=uint8(ba)
Z=int32(*_u8(a,uint32(c)+12))
bb=Z<<(uint(e)%32)|int32(uint32(Y)>>(uint(i)%32))
*_u8(a,uint32(f)+12)=uint8(bb)
aa=int32(*_u8(a,uint32(c)+11))
bc=aa<<(uint(e)%32)|int32(uint32(Z)>>(uint(i)%32))
*_u8(a,uint32(f)+11)=uint8(bc)
ab=int32(*_u8(a,uint32(c)+10))
bd=ab<<(uint(e)%32)|int32(uint32(aa)>>(uint(i)%32))
*_u8(a,uint32(f)+10)=uint8(bd)
ac=int32(*_u8(a,uint32(c)+9))
be=ac<<(uint(e)%32)|int32(uint32(ab)>>(uint(i)%32))
*_u8(a,uint32(f)+9)=uint8(be)
ad=int32(*_u8(a,uint32(c)+8))
bf=ad<<(uint(e)%32)|int32(uint32(ac)>>(uint(i)%32))
*_u8(a,uint32(f)+8)=uint8(bf)
ae=int32(*_u8(a,uint32(c)+7))
bg=ae<<(uint(e)%32)|int32(uint32(ad)>>(uint(i)%32))
*_u8(a,uint32(f)+7)=uint8(bg)
af=int32(*_u8(a,uint32(c)+6))
bh=af<<(uint(e)%32)|int32(uint32(ae)>>(uint(i)%32))
*_u8(a,uint32(f)+6)=uint8(bh)
ag=int32(*_u8(a,uint32(c)+5))
bi=ag<<(uint(e)%32)|int32(uint32(af)>>(uint(i)%32))
*_u8(a,uint32(f)+5)=uint8(bi)
ah=int32(*_u8(a,uint32(c)+4))
bj=ah<<(uint(e)%32)|int32(uint32(ag)>>(uint(i)%32))
*_u8(a,uint32(f)+4)=uint8(bj)
ai=int32(*_u8(a,uint32(c)+3))
bk=ai<<(uint(e)%32)|int32(uint32(ah)>>(uint(i)%32))
*_u8(a,uint32(f)+3)=uint8(bk)
aj=int32(*_u8(a,uint32(c)+2))
bl=aj<<(uint(e)%32)|int32(uint32(ai)>>(uint(i)%32))
*_u8(a,uint32(f)+2)=uint8(bl)
ak=int32(*_u8(a,uint32(c)+1))
bm=ak<<(uint(e)%32)|int32(uint32(aj)>>(uint(i)%32))
*_u8(a,uint32(f)+1)=uint8(bm)
bn=int32(*_u8(a,uint32(c)))
bo=bn<<(uint(e)%32)|int32(uint32(ak)>>(uint(i)%32))
*_u8(a,uint32(f))=uint8(bo)
al=c+31
bp=int32(*_u8(a,uint32(al)))
bq=bp^int32(uint32(a7)>>7)&135
*_u8(a,uint32(al))=uint8(bq)
am=V+1
if am!=0{A=A+16
V=am
goto t
}
*_i32(a,uint32(l0)+20)=q
goto i
r:T=z+(q-z)&60+4
*_i32(a,uint32(l0)+24)=T
a4= *_i32(a,uint32(l0)+64)
U=Fn18723(m,a4,T,16,9134719,113)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if U==0{v=0
goto c
}
*_i32(a,uint32(l0)+64)=U
goto s
a:return 0
u:v=0
goto c
f:goto u
o:aq=G+(0-(E+G))&-4+4
*_i32(a,uint32(l0)+24)=aq
br= *_i32(a,uint32(l0)+64)
ar=Fn18723(m,br,aq,16,9134719,113)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if ar==0{goto f
}
*_i32(a,uint32(l0)+64)=ar
goto p
k:ck= *_i64(a,uint32(l0)+32)
cl= *_i64(a,uint32(l0)+120)
*_i64(a,uint32(l0)+120)=ck^cl
cm= *_i64(a,uint32(l0)+40)
cn= *_i64(a,uint32(l0)+128)
*_i64(a,uint32(l0)+128)=cm^cn
bV= *_i32(a,uint32(l0)+8)
bW= *_i32(a,uint32(l0))
m.T0[bW].(func(*base.Module,int32,int32,int32))(m,l0+120,b,bV)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
aQ=0
if n!=1{goto v
}
u=aQ
w:b4=int32(*_u8(a,uint32(u+b)))
b5=int32(*_u8(a,uint32(t+u)))
b6=b4^b5
*_u8(a,uint32(l+u))=uint8(b6)
x:aZ=0
*_i64(a,uint32(b)+8)=aZ
*_i64(a,uint32(b))=aZ
if n!=0{goto y
}
z:b7=128
*_u8(a,uint32(b+n))=uint8(b7)
co= *_i64(a,uint32(l0)+136)
cp= *_i64(a,uint32(b))
*_i64(a,uint32(l0)+136)=co^cp
cq= *_i64(a,uint32(l0)+144)
cr= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+144)=cq^cr
goto l
v:o=aQ
A:aR=l+o
aS=o+b
bY=int32(*_u8(a,uint32(aS)))
aT=t+o
bZ=int32(*_u8(a,uint32(aT)))
b0=bY^bZ
*_u8(a,uint32(aR))=uint8(b0)
J=1
b1=int32(*_u8(a,uint32(aS+J)))
b2=int32(*_u8(a,uint32(aT+J)))
b3=b1^b2
*_u8(a,uint32(aR+J))=uint8(b3)
K=o+2
if l3&14!=K{o=K
goto A
}
if l3&1==0{goto x
}
u=K
goto w
y:base.MemoryCopy(m,b,l,n)
goto z
}
func Fn21053(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var p,ae,af,ag,b,ah,ai,aj,ak,L,al,am,an,q,j,r int32
var i,ao,ap,aq,ar,as,N,at,f,au,av,aw,x,ax,O,P int32
var ay,az,aA,aB,y,Q,z,c,aC,R,aD,aE,A,B,d,aF int32
var S,aG,aH,T,k,U,aI,aJ,aK,aL,aM,V,W,aN,aO,aP int32
var aQ,aR,aS,aT,X,C,D,E,F,aU,aV,Y,aW,g,h,Z int32
var aa,aX,e,aY,aZ,a0,s,t,u,ab,ac,v,a1,a2,a3,a4 int32
var G,H,I,a5,a6,J,a7,ad,l,o,n,a8,a9,ba,bb,K int32
var bc,w int32
var bd int64
p=0
ae=m.G0
af=m.G4
if ae-af<65536{goto k
}
ag=m.G0
b=ag-1104
m.G0=b
ah=Fn17207(m,l0,b+16,24)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=24{goto l
}
*_i32(a,uint32(b)+12)=b+16
am=Fn21051(m,b+12,l3,b+8,b+4)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{w=p
goto e
}
q= *_i32(a,uint32(b)+8)
j= *_i32(a,uint32(b)+4)
r=q+j
i=Fn18826(m,r,9122138,968)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if i==0{w=p
goto e
}
*_i32(a,uint32(b)+12)=i
ap=Fn17207(m,l0,i,r)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=r{goto m
}
*_i32(a,uint32(b)+1100)=i
f=Fn18029(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if f==0{goto n
}
if q==0{goto o
}
if l1!=0{goto p
}
aA=Fn19114(m,b+48,1024,0,l2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
y=aA
q:if y<0{goto r
}
z=0
c=Fn18826(m,j+8,9122138,889)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if c==0{goto s
}
aD=Fn21054(m,b+1072,i,q,b+48,y,l5,l6)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{g=c
h=z
goto b
}
A=i+q
*_i32(a,uint32(b)+1100)=A
if uint32(j)<8{goto t
}
bd= *_i64(a,uint32(A))
*_i64(a,uint32(c))=bd
B=A+8
*_i32(a,uint32(b)+1100)=B
d=Fn18049(m,l5,9389800,l6)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if d==0{goto u
}
aG=Fn18042(m,f,d,b+1072,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{g=c
h=d
goto b
}
T=8
k=c+T
U=j-T
aI=Fn18037(m,f,k,b+44,B,U)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI==0{g=c
h=d
goto b
}
aK= *_i32(a,uint32(b)+44)
aL=Fn18040(m,f,k+aK,b+44)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{g=c
h=d
goto b
}
V= *_i32(a,uint32(k))
if V==843141970{goto c
}
if V==844321604{goto c
}
W=0
*_i32(a,uint32(b)+1084)=W
*_i64(a,uint32(b)+1077)=0
aN=Fn18042(m,f,d,b+1072,W)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{g=c
h=d
goto b
}
aP=Fn18037(m,f,k,b+44,B,U)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{g=c
h=d
goto b
}
aR= *_i32(a,uint32(b)+44)
aS=Fn18040(m,f,k+aR,b+44)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{g=c
h=d
goto b
}
X= *_i32(a,uint32(k))
if X==843141970{goto c
}
if X==844321604{goto c
}
C=c
D=d
E=101
F=925
g:Fn17928(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn17929(m,9122138,F,8413215)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Y=0
Fn17930(m,9,E,Y,Y)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
g=C
h=D
b:l=g
o=h
n=0
d:Fn18030(m,f)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn18028(m,o)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if l==0{K=n
goto h
}
Fn18832(m,b+1072,20)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn18829(m,l,9122138,944)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
K=n
h:Fn18831(m,i,r,9122138,979)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
w=K
e:m.G0=b+1104
return w
k:base.Wasm_trap_unreachable()
for{}
a:return 0
l:Fn17928(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17929(m,9122138,960,8700625)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
L=0
Fn17930(m,9,124,L,L)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
w=p
goto e
m:Fn17928(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17929(m,9122138,973,8700625)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
N=0
Fn17930(m,9,124,N,N)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
K=p
goto h
n:Fn17928(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17929(m,9122138,870,8413215)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
x=0
Fn17930(m,9,524294,x,x)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
O=0
l=x
o=O
n=O
goto d
i:aX=m.G0
e=aX-16
m.G0=e
aY= *_i32(a,uint32(b+1100))
*_i32(a,uint32(e)+12)=aY
aZ=Fn21044(m,e+12,j,e+4,e+8,l3,l4)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ<=0{goto v
}
s= *_i32(a,uint32(e)+8)
t=int32(uint32(s+7)>>3)
u= *_i32(a,uint32(l4))
ab= *_i32(a,uint32(l3))
if ab!=0{goto w
}
if u!=0{v=t+4
goto f
}
ac=4
v=int32(uint32(s+15)>>(uint(ac)%32))*5+t<<1+ac
f:if uint32(j-16)<uint32(v){goto x
}
if ab==0{goto y
}
a3=Fn21047(m,e+12,s,u)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
G=a3
z:if G!=0{ad=G
goto A
}
H=310
I=110
j:Fn17928(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17929(m,9122138,H,8413488)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
J=0
Fn17930(m,9,I,J,J)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
ad=J
A:m.G0=e+16
l=Z
o=aa
n=ad
goto d
o:P=0
Z=P
aa=P
goto i
c: *_i32(a,uint32(b)+1100)=c
Z=c
aa=d
goto i
p:ay=m.T0[l1].(func(*base.Module,int32,int32,int32,int32)int32)(m,b+48,1024,0,l2)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
y=ay
goto q
r:Q=0
C=Q
D=Q
E=104
F=886
goto g
s:R=0
l=R
o=z
n=R
goto d
t:C=c
D=z
E=125
F=897
goto g
u:S=0
l=c
o=S
n=S
goto d
v:H=294
I=122
goto j
w:if u!=0{v=t*3+44
goto f
}
v=t<<1- -64
goto f
x:H=299
I=123
goto j
y:a1=Fn21046(m,e+12,s,u)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
G=a1
goto z
}
func Fn23539(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aq,j,ar,k,as,c,K,at,au,av,aw,ax,ay,az,b,aA int32
var aB,aC,d,r,aD,aE,aF,aG,g,L,s,aH,N,aI,aJ,aK int32
var l,O,t,P,Q,R,u,S,T,U,aL,V,W,X,v,Y int32
var Z,w,aM,aa,ab,x,aN,aO,aP,y,aQ,ac,aR,aS,aT,n int32
var z,aU,aV,aW,aX,h,ad,ae,af,aY,ag,ah,e,A,aZ,B int32
var a0,ai,a1,a2,a3,o,C,a4,a5,a6,a7,i int32
var f,D,aj,p,E,ak,al,F,am,q,G,an,H,ao,I,ap int64
var J int64
_,_,_,_,_,_=aE,aI,aR,aV,a1,a5
aq=m.G0
j=aq-16
m.G0=j
ar= *_i32(a,uint32(l1)+8)
if ar!=0{goto c
}
k= *_i32(a,uint32(l1)+52)
if k==0{goto c
}
as= *_i32(a,uint32(l0)+48)
c=as+1
*_i32(a,uint32(l1)+8)=c
*_i32(a,uint32(l0)+48)=c
K= *_i32(a,uint32(l0)+8)
if K==0{goto g
}
b=K
h:aA= *_i32(a,uint32(k)+12)
aB=Fn23570(m,aA,j+12,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto i
}
aO= *_i32(a,uint32(k)+12)
Fn23480(m,l0,aO,c)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
y= *_i32(a,uint32(b)+108)
aQ= *_i32(a,uint32(b)+112)
if aQ<=y{goto j
}
*_i32(a,uint32(b)+108)=y+1
aT= *_i32(a,uint32(b)+104)
n=aT+y*20
*_i32(a,uint32(n)+16)=0
*_i64(a,uint32(n)+8)=0
*_i32(a,uint32(n)+4)=c
*_i32(a,uint32(n))=13
k:z= *_i32(a,uint32(b)+108)
aU= *_i32(a,uint32(b)+112)
if aU<=z{goto l
}
*_i32(a,uint32(b)+108)=z+1
aX= *_i32(a,uint32(b)+104)
h=aX+z*20
ad=0
*_i32(a,uint32(h)+16)=ad
*_i32(a,uint32(h)+12)=ad
*_i32(a,uint32(h)+8)=l2
*_i32(a,uint32(h)+4)=c
*_i32(a,uint32(h))=17
b:ag= *_i32(a,uint32(k)+16)
if ag==0{goto c
}
ah= *_i32(a,uint32(l0)+48)
e=ah+1
*_i32(a,uint32(l1)+12)=e
A=ah+2
*_i32(a,uint32(l0)+48)=A
Fn23480(m,l0,ag,e)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
B= *_i32(a,uint32(b)+108)
a0= *_i32(a,uint32(b)+112)
if a0<=B{goto m
}
*_i32(a,uint32(b)+108)=B+1
a3= *_i32(a,uint32(b)+104)
o=a3+B*20
*_i32(a,uint32(o)+16)=0
*_i64(a,uint32(o)+8)=0
*_i32(a,uint32(o)+4)=e
*_i32(a,uint32(o))=13
n:C= *_i32(a,uint32(b)+108)
a4= *_i32(a,uint32(b)+112)
if a4<=C{goto o
}
*_i32(a,uint32(b)+108)=C+1
a7= *_i32(a,uint32(b)+104)
i=a7+C*20
*_i32(a,uint32(i)+16)=0
*_i32(a,uint32(i)+12)=e
*_i32(a,uint32(i)+8)=A
*_i32(a,uint32(i)+4)=c
*_i32(a,uint32(i))=162
c:m.G0=j+16
return
g:at= *_i32(a,uint32(l0)+120)
if at!=0{goto d
}
au= *_i32(a,uint32(l0))
av=int32(*_u8(a,uint32(au)+80))
if av&8!=0{goto d
}
aw=int32(*_u16(a,uint32(l0)+27))
ax=aw|128
*_u16(a,uint32(l0)+27)=uint16(ax)
d:ay=Fn23043(m,l0)
a=m.M
az=m.ExcPending
if az==0{b=ay
goto h
}
a:return
e: *_u16(a,uint32(l1)+2)=uint16(af)
aY= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=aY|16384
goto b
p:ae=0
if t<=ae{goto b
}
af=ae
goto e
i:d= *_i32(a,uint32(j)+12)
r= *_i32(a,uint32(b)+108)
aD= *_i32(a,uint32(b)+112)
if aD<=r{goto q
}
*_i32(a,uint32(b)+108)=r+1
aG= *_i32(a,uint32(b)+104)
g=aG+r*20
L=0
*_i32(a,uint32(g)+16)=L
*_i32(a,uint32(g)+12)=L
*_i32(a,uint32(g)+8)=c
*_i32(a,uint32(g)+4)=d
*_i32(a,uint32(g))=73
r:if d==0{goto s
}
if d<0{goto b
}
f=base.I64_extend_i32_u(d)
t=int32(*_i16(a,uint32(l1)+2))
if 8<=uint32(d){goto t
}
if d==1{goto p
}
w=40
H=f
u:ao=H<<1
if uint64(H)<4{w=w-10
H=ao
goto u
}
aM=int32(*_u16(a,uint32(base.I32_wrap_i64(ao)&6<<1)+uint32(_consts[98])))
if t<=base.I32_extend16_s(w+aM-20){goto b
}
aa=40
I=f
v:ap=I<<1
ab=aa-10
if uint64(I)<4{aa=ab
I=ap
goto v
}
x=ab
J=ap
f:aN=int32(*_u16(a,uint32(base.I32_wrap_i64(J)&7<<1)+uint32(_consts[98])))
af=x+aN-10
goto e
q:aE=Fn23055(m,b,73,d,c,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto r
s:s= *_i32(a,uint32(b)+108)
aH= *_i32(a,uint32(b)+112)
if!(aH<=s){*_i32(a,uint32(b)+108)=s+1
aK= *_i32(a,uint32(b)+104)
l=aK+s*20
O=0
*_i32(a,uint32(l)+16)=O
*_i32(a,uint32(l)+12)=O
*_i32(a,uint32(l)+8)=l2
*_i64(a,uint32(l))=9
goto b
}
N=0
aI=Fn23055(m,b,9,N,l2,N)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
t:P=40
if 256<=uint32(d){goto w
}
u=P
p=f
x:if 16<=uint64(p){goto y
}
U=u
al=p
z:aL=int32(*_u16(a,uint32(base.I32_wrap_i64(al)&7<<1)+uint32(_consts[98])))
if t<=base.I32_extend16_s(U+aL-10){goto b
}
V=40
if 256<=uint32(d){goto A
}
v=V
q=f
B:if uint64(q)<16{x=v
J=q
goto f
}
Y=v
G=q
C:an=int64(uint64(G)>>1)
Z=Y+10
if 31<uint64(G){Y=Z
G=an
goto C
}
x=Z
J=an
goto f
w:Q=P
D=f
D:aj=int64(uint64(D)>>4)
R=Q+40
if 4095<uint64(D){Q=R
D=aj
goto D
}
u=R
p=aj
goto x
y:S=u
E=p
E:ak=int64(uint64(E)>>1)
T=S+10
if 31<uint64(E){S=T
E=ak
goto E
}
U=T
al=ak
goto z
A:W=V
F=f
F:am=int64(uint64(F)>>4)
X=W+40
if 4095<uint64(F){W=X
F=am
goto F
}
v=X
q=am
goto B
j:ac=0
aR=Fn23055(m,b,13,c,ac,ac)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto k
l:aV=Fn23055(m,b,17,c,l2,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto b
m:ai=0
a1=Fn23055(m,b,13,e,ai,ai)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto n
o:a5=Fn23055(m,b,162,c,A,e)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto c
goto c
}
func Fn23833(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var I,aq,f,ar,as,h,j,n,o,p,J,at,K,au,q,r int64
var s,L,av int64
var aw,b,N,ax,ay,az,aA,c,aB,O,aC,aD,g,u,aE,aF int32
var P,k,aG,aH,aI,aJ,aK,e,i,aL,aM,Q,l,aN,aO,aP int32
var aQ,aR,d,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad int32
var ae,af,ag,ah,ai,aS,aj,ak,al int32
var v,am,w,x,y,aT,aU,aV,aW,aX,z,A,aY,aZ,a0,a1 float64
var a2,B,C,a3,a4,a5,a6,a7,D,an,a8,a9,ba,bb,bc,E float64
var ao,bd,be,bf,bg,bh,F,ap,bi,bj,bk,bl,bm,bn,bo,t float64
var G,H,bp,bq,br,bs,bt float64
_,_=aJ,aQ
I=0
aw=m.G0
b=aw-32
m.G0=b
N= *_i32(a,uint32(l0)+8)
ax=int32(*_i16(a,uint32(N)+16))
if 0<=ax{goto l
}
aA= *_i32(a,uint32(N)+8)
c=aA
m:aB= *_i32(a,uint32(l2))
O=Fn23035(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto f
}
if c==0{goto a
}
if O==5{goto a
}
aq= *_i64(a,uint32(c)+24)
*_i64(a,uint32(c)+24)=aq-1
aD=int32(*_u8(a,uint32(c)+32))
if aD==0{goto n
}
o:e= *_i32(a,uint32(l2))
i=int32(*_u16(a,uint32(e)+16))
if O==1{goto p
}
if i&8!=0{goto q
}
if i&36!=0{goto r
}
if i&18==0{t=float64(0)
goto c
}
bo=Fn22865(m,e)
a=m.M
aS=m.ExcPending
if aS!=0{goto f
}
t=bo
c:G=base.F64_neg(t)
*_f64(a,uint32(b)+24)=G
H= *_f64(a,uint32(c))
*_f64(a,uint32(b)+16)=H
*_f64(a,uint32(b)+8)=base.F64_add(H,G)
aj=base.F64_gt(base.F64_abs(H),base.F64_abs(G))
if aj!=0{goto s
}
ak=b+24
t:bp= *_f64(a,uint32(ak))
bq= *_f64(a,uint32(c)+8)
if aj!=0{goto u
}
al=b+16
v:br= *_f64(a,uint32(al))
bs= *_f64(a,uint32(b)+8)
*_f64(a,uint32(c)+8)=base.F64_add(bq,base.F64_add(br,base.F64_sub(bp,bs)))
bt= *_f64(a,uint32(b)+8)
*_f64(a,uint32(c))=bt
a:m.G0=b+32
return
l:ay=Fn23012(m,l0,40)
a=m.M
az=m.ExcPending
if az==0{c=ay
goto m
}
f:return
n:f= *_i64(a,uint32(c)+16)
g= *_i32(a,uint32(l2))
u=int32(*_u16(a,uint32(g)+16))
if u&36!=0{goto w
}
if u&8!=0{goto x
}
if u&18==0{j=I
goto d
}
aE= *_i32(a,uint32(g)+8)
if aE==0{j=I
goto d
}
aF=m.G0
P=16
k=aF-P
m.G0=k
*_i64(a,uint32(k)+8)=0
aG= *_i32(a,uint32(g)+8)
aH= *_i32(a,uint32(g)+12)
aI=int32(*_u8(a,uint32(g)+18))
aJ=Fn23037(m,aG,k+8,aH,aI)
a=m.M
as= *_i64(a,uint32(k)+8)
m.G0=k+P
h=as
g:if h!=int64(-9223372036854775807-1){goto y
}
z:if!(0<=f){*_i64(a,uint32(c)+16)=f&9223372036854775807
goto a
}
h:aK=257
*_u16(a,uint32(c)+32)=uint16(aK)
p= *_i64(a,uint32(c)+16)
if uint64(p-4503599627370496)<=18437736874454810624{goto A
}
*_f64(a,uint32(c))=base.F64_convert_i64_s(p)
am=float64(0)
B: *_f64(a,uint32(c)+8)=am
goto o
b: *_i64(a,uint32(c)+16)=f-o
goto a
i:if 0<=f{o=n
goto b
}
if 1-n< -9223372036854775807-f{goto h
}
o=n
goto b
d:if f<=0{o=j
goto b
}
if uint64(0-j)<=uint64(f^9223372036854775807){o=j
goto b
}
goto h
y:if 0<h{n=h
goto i
}
j=h
goto d
w:ar= *_i64(a,uint32(g))
h=ar
goto g
x:v= *_f64(a,uint32(g))
if base.F64_lt(v,float64(-9.223372036854775e+18))!=0{goto z
}
if base.F64_gt(v,float64(9.223372036854775e+18))!=0{n=9223372036854775807
goto i
}
h=base.I64_trunc_sat_f64_s(v)
goto g
A:J=base.I64_rem_s(p,int64(16384))
*_f64(a,uint32(c))=base.F64_convert_i64_s(p-J)
am=base.F64_convert_i64_s(J)
goto B
p:if i&36!=0{goto C
}
if i&8!=0{goto D
}
K=0
if i&18==0{r=K
goto e
}
aL= *_i32(a,uint32(e)+8)
if aL==0{r=K
goto e
}
aM=m.G0
Q=16
l=aM-Q
m.G0=l
*_i64(a,uint32(l)+8)=0
aN= *_i32(a,uint32(e)+8)
aO= *_i32(a,uint32(e)+12)
aP=int32(*_u8(a,uint32(e)+18))
aQ=Fn23037(m,aN,l+8,aO,aP)
a=m.M
au= *_i64(a,uint32(l)+8)
m.G0=l+Q
q=au
j:if q==int64(-9223372036854775807-1){goto k
}
r=q
e:s=0-r
aR=m.G0
d=aR-32
if uint64(s-4503599627370496)<=18437736874454810624{goto E
}
B=base.F64_convert_i64_s(s)
*_f64(a,uint32(d)+24)=B
C= *_f64(a,uint32(c))
*_f64(a,uint32(d)+16)=C
*_f64(a,uint32(d)+8)=base.F64_add(C,B)
X=base.F64_gt(base.F64_abs(C),base.F64_abs(B))
if X!=0{goto F
}
Y=d+24
G:a3= *_f64(a,uint32(Y))
a4= *_f64(a,uint32(c)+8)
if X!=0{goto H
}
Z=d+16
I:a5= *_f64(a,uint32(Z))
a6= *_f64(a,uint32(d)+8)
*_f64(a,uint32(c)+8)=base.F64_add(a4,base.F64_add(a5,base.F64_sub(a3,a6)))
a7= *_f64(a,uint32(d)+8)
*_f64(a,uint32(c))=a7
J:goto a
k: *_i64(a,uint32(b)+24)=4890909195324358640
D= *_f64(a,uint32(c))
*_f64(a,uint32(b)+16)=D
an= *_f64(a,uint32(b)+24)
*_f64(a,uint32(b)+8)=base.F64_add(D,an)
aa=base.F64_gt(base.F64_abs(D),base.F64_abs(an))
if aa!=0{goto K
}
ab=b+24
L:a8= *_f64(a,uint32(ab))
a9= *_f64(a,uint32(c)+8)
if aa!=0{goto M
}
ac=b+16
N:ba= *_f64(a,uint32(ac))
bb= *_f64(a,uint32(b)+8)
*_f64(a,uint32(c)+8)=base.F64_add(a9,base.F64_add(ba,base.F64_sub(a8,bb)))
bc= *_f64(a,uint32(b)+8)
*_f64(a,uint32(c))=bc
*_i64(a,uint32(b)+24)=4670232263827390464
E= *_f64(a,uint32(c))
*_f64(a,uint32(b)+16)=E
ao= *_f64(a,uint32(b)+24)
*_f64(a,uint32(b)+8)=base.F64_add(E,ao)
ad=base.F64_gt(base.F64_abs(E),base.F64_abs(ao))
if ad!=0{goto O
}
ae=b+24
P:bd= *_f64(a,uint32(ae))
be= *_f64(a,uint32(c)+8)
if ad!=0{goto Q
}
af=b+16
R:bf= *_f64(a,uint32(af))
bg= *_f64(a,uint32(b)+8)
*_f64(a,uint32(c)+8)=base.F64_add(be,base.F64_add(bf,base.F64_sub(bd,bg)))
bh= *_f64(a,uint32(b)+8)
*_f64(a,uint32(c))=bh
*_i64(a,uint32(b)+24)=4607182418800017408
F= *_f64(a,uint32(c))
*_f64(a,uint32(b)+16)=F
ap= *_f64(a,uint32(b)+24)
*_f64(a,uint32(b)+8)=base.F64_add(F,ap)
ag=base.F64_gt(base.F64_abs(F),base.F64_abs(ap))
if ag!=0{goto S
}
ah=b+24
T:bi= *_f64(a,uint32(ah))
bj= *_f64(a,uint32(c)+8)
if ag!=0{goto U
}
ai=b+16
V:bk= *_f64(a,uint32(ai))
bl= *_f64(a,uint32(b)+8)
*_f64(a,uint32(c)+8)=base.F64_add(bj,base.F64_add(bk,base.F64_sub(bi,bl)))
bm= *_f64(a,uint32(b)+8)
*_f64(a,uint32(c))=bm
goto a
C:at= *_i64(a,uint32(e))
q=at
goto j
D:w= *_f64(a,uint32(e))
if base.F64_lt(w,float64(-9.223372036854775e+18))!=0{goto k
}
if base.F64_gt(w,float64(9.223372036854775e+18))!=0{r=9223372036854775807
goto e
}
q=base.I64_trunc_sat_f64_s(w)
goto j
E:L=base.I64_rem_s(s,int64(16384))
x=base.F64_convert_i64_s(s-L)
*_f64(a,uint32(d)+24)=x
y= *_f64(a,uint32(c))
*_f64(a,uint32(d)+16)=y
*_f64(a,uint32(d)+8)=base.F64_add(y,x)
R=base.F64_gt(base.F64_abs(y),base.F64_abs(x))
if R!=0{goto W
}
S=d+24
X:aT= *_f64(a,uint32(S))
aU= *_f64(a,uint32(c)+8)
if R!=0{goto Y
}
T=d+16
Z:aV= *_f64(a,uint32(T))
aW= *_f64(a,uint32(d)+8)
*_f64(a,uint32(c)+8)=base.F64_add(aU,base.F64_add(aV,base.F64_sub(aT,aW)))
aX= *_f64(a,uint32(d)+8)
*_f64(a,uint32(c))=aX
z=base.F64_convert_i64_s(L)
*_f64(a,uint32(d)+24)=z
A= *_f64(a,uint32(c))
*_f64(a,uint32(d)+16)=A
*_f64(a,uint32(d)+8)=base.F64_add(A,z)
U=base.F64_gt(base.F64_abs(A),base.F64_abs(z))
if U!=0{goto aa
}
V=d+24
ab:aY= *_f64(a,uint32(V))
aZ= *_f64(a,uint32(c)+8)
if U!=0{goto ac
}
W=d+16
ad:a0= *_f64(a,uint32(W))
a1= *_f64(a,uint32(d)+8)
*_f64(a,uint32(c)+8)=base.F64_add(aZ,base.F64_add(a0,base.F64_sub(aY,a1)))
a2= *_f64(a,uint32(d)+8)
*_f64(a,uint32(c))=a2
goto J
W:S=d+16
goto X
Y:T=d+24
goto Z
aa:V=d+16
goto ab
ac:W=d+24
goto ad
F:Y=d+16
goto G
H:Z=d+24
goto I
K:ab=b+16
goto L
M:ac=b+24
goto N
O:ae=b+16
goto P
Q:af=b+24
goto R
S:ah=b+16
goto T
U:ai=b+24
goto V
q:bn= *_f64(a,uint32(e))
t=bn
goto c
r:av= *_i64(a,uint32(e))
t=base.F64_convert_i64_s(av)
goto c
s:ak=b+16
goto t
u:al=b+24
goto v
}
func Fn23940(m*base.Module,l0 int32,l1 int32){a:=m.M
var T,U,V,c,W,t,u,X,Y,Z,aa,b,ab,ac,ad,ae int32
var v,af,w,ag,x,y,z,ah,j,ai,aj,A,ak,B,al,am int32
var an,f,C,ao,k,h,o,ap,D,aq,E,ar,F,as,at,l int32
var au,av,d,aw,ax,ay,p,az,aA,aB,aC,aD,aE,aF,aG,aH int32
var aI,aJ,G,H,aK,I,aL,aM,aN,aO,aP,aQ,q,aR,aS,aT int32
var aU,aV,aW,aX,aY,aZ,a0,a1,s,a2,a3,a4 int32
var a5,J,a6,a7,K,a8,L,a9,e,g,N,O,i,n,P,ba int64
var r,Q,R,bb,bc,S int64
_,_,_,_=aD,aF,aV,aX
T=m.G0
U=m.G4
if T-U<65536{goto k
}
V=m.G0
c=V-128
m.G0=c
W= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(W)+8)
u= *_i32(a,uint32(l0)+8)
X=int32(*_i16(a,uint32(u)+16))
if 0<=X{goto l
}
aa= *_i32(a,uint32(u)+8)
b=aa
m:if b!=0{goto n
}
if t&16!=0{goto o
}
Fn22991(m,l0,8389919,2,1,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
d:s= *_i32(a,uint32(l0))
a2=74
*_u8(a,uint32(s)+19)=uint8(a2)
a3=int32(*_u16(a,uint32(s)+16))
a4=a3|2048
*_u16(a,uint32(s)+16)=uint16(a4)
e:m.G0=c+128
return
k:base.Wasm_trap_unreachable()
for{}
f:if t&16!=0{goto p
}
G=base.I32_wrap_i64(Q)
H= *_i32(a,uint32(d)+4)
if l1!=0{goto q
}
Fn22991(m,l0,H,G,1,-1)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=int32(*_u8(a,uint32(b)+25))
if aO!=0{goto b
}
bc= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=bc-1
b:if b==d{goto d
}
aP=int32(*_u8(a,uint32(d)+24))
if aP!=0{goto g
}
aQ= *_i32(a,uint32(d)+4)
q=aQ-8
S= *_i64(a,uint32(q))
if 2<=uint64(S){goto r
}
aR= *(*int32)(unsafe.Add(a,_consts[99]))
if aR!=0{goto s
}
t:aZ= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[aZ].(func(*base.Module,int32))(m,q)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
g:a1=1
*_u8(a,uint32(d)+24)=uint8(a1)
*_i64(a,uint32(d)+16)=0
*_i64(a,uint32(d)+8)=100
*_i32(a,uint32(d)+4)=d+26
goto d
h:ao=123
*_u8(a,uint32(C))=uint8(ao)
L=1
a9= *_i64(a,uint32(f)+16)
if 2<=uint64(a9){goto u
}
r=L
v:au= *_i32(a,uint32(f)+4)
av=0
*_u8(a,uint32(au+base.I32_wrap_i64(r)))=uint8(av)
*_i64(a,uint32(f)+16)=r
d=f
Q=r
goto f
i:a8= *_i64(a,uint32(c)+16)
*_i64(a,uint32(c)+16)=a8-1
an= *_i32(a,uint32(c)+4)
f=c
C=an
goto h
l:Y=Fn23012(m,l0,0)
a=m.M
Z=m.ExcPending
if Z==0{b=Y
goto m
}
a:return
n:a5= *_i64(a,uint32(b)+8)
J= *_i64(a,uint32(b)+16)
if uint64(a5)<=uint64(J+2){goto w
}
ac= *_i32(a,uint32(b)+4)
ad=125
*_u16(a,uint32(ac+base.I32_wrap_i64(J)))=uint16(ad)
a6= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=a6+2
x:ae=int32(*_u8(a,uint32(b)+25))
if ae!=0{goto y
}
*_i32(a,uint32(b))=l0
a7= *_i64(a,uint32(b)+16)
K=a7-1
*_i64(a,uint32(b)+16)=K
w= *_i32(a,uint32(b)+4)
ag=int32(*_u8(a,uint32(w)))
if ag==123{d=b
Q=K
goto f
}
if l1!=0{f=b
C=w
goto h
}
*_i64(a,uint32(c)+16)=0
x=c+26
*_i32(a,uint32(c)+4)=x
*_i32(a,uint32(c))=l0
*_i64(a,uint32(c)+8)=100
y=1
*_u16(a,uint32(c)+24)=uint16(y)
z= *_i32(a,uint32(b)+4)
ah= *_i32(a,uint32(b)+16)
j=ah+y
if uint32(j)<=99{goto z
}
Fn23379(m,c,z,j)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=int32(*_u8(a,uint32(c)+25))
if aj==0{goto i
}
A=0
Fn23403(m,c,A,A)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto e
w:Fn23379(m,b,8390771,2)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto x
y: *_i32(a,uint32(b))=l0
v=0
Fn23403(m,b,v,v)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto e
z:if j!=0{goto A
}
B: *_i64(a,uint32(c)+16)=base.I64_extend_i32_u(j)
goto i
A:base.MemoryCopy(m,x,z,j)
goto B
o:B=0
Fn22991(m,l0,24584288,1,B,B)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto d
u:e=L
g=1
k=0
C:h= *_i32(a,uint32(f)+4)
o=int32(*_u8(a,uint32(h+base.I32_wrap_i64(g))))
if o!=92{goto D
}
D=base.I32_wrap_i64(e)
aq=92
*_u8(a,uint32(h+D))=uint8(aq)
E= *_i32(a,uint32(f)+4)
N=g+1
ar=int32(*_u8(a,uint32(E+base.I32_wrap_i64(N))))
*_u8(a,uint32(E+D+1))=uint8(ar)
i=e+2
n=N
l=k
c:P=n+1
ba= *_i64(a,uint32(f)+16)
if uint64(P)<uint64(ba){e=i
g=P
k=l
goto C
}
r=i
goto v
E:if o!=64{goto j
}
if k!=0{goto j
}
F=0
O=g+1
as=int32(*_u8(a,uint32(h+base.I32_wrap_i64(O))))
if as==44{goto F
}
at=int32(*_u8(a,uint32(h+base.I32_wrap_i64(e)-1)))
i=e-base.I64_extend_i32_u(base.B2i32(at==44))
n=g
l=F
goto c
D:if o!=34{goto E
}
ap=34
*_u8(a,uint32(h+base.I32_wrap_i64(e)))=uint8(ap)
i=e+1
n=g
l=base.B2i32(k==0)
goto c
j: *_u8(a,uint32(h+base.I32_wrap_i64(e)))=uint8(o)
i=e+1
n=g
l=k
goto c
F:i=e
n=O
l=F
goto c
p:Fn23408(m,d)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if l1!=0{goto G
}
aJ=int32(*_u8(a,uint32(b)+25))
if aJ!=0{goto b
}
bb= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=bb-1
goto b
G:ax=int32(*_u8(a,uint32(d)+24))
if ax!=0{goto b
}
ay= *_i32(a,uint32(d)+4)
p=ay-8
R= *_i64(a,uint32(p))
if 2<=uint64(R){goto H
}
az= *(*int32)(unsafe.Add(a,_consts[99]))
if az!=0{goto I
}
J:aH= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[aH].(func(*base.Module,int32))(m,p)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
H: *_i64(a,uint32(p))=R-1
goto b
I:aA= *(*int32)(unsafe.Add(a,_consts[101]))
aB=m.T0[aA].(func(*base.Module,int32)int32)(m,p)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=28166848
aE= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=aE-aB
aF=28166884
aG= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=aG-1
goto J
q:aK=int32(*_u8(a,uint32(d)+24))
if aK!=0{goto K
}
I=15566
L:Fn22991(m,l0,H,G,1,I)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=1
*_u8(a,uint32(d)+24)=uint8(aM)
goto b
K:I= -1
goto L
r: *_i64(a,uint32(q))=S-1
goto g
s:aS= *(*int32)(unsafe.Add(a,_consts[101]))
aT=m.T0[aS].(func(*base.Module,int32)int32)(m,q)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=28166848
aW= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=aW-aT
aX=28166884
aY= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=aY-1
goto t
}
func Fn23989(m*base.Module,l0 int32){a:=m.M
var p,f,z,A,B,C,D,E,F,G,H,I,g,J,K,L int32
var N,O,P,Q,R,S,T,b,U,V,W,q,r,X,h,Y int32
var s,Z,i,aa,ab,ac,ad,ae,af,ag,e,ah,ai,aj,ak,al int32
var am,an,ao,ap,aq,ar,as,at,au,d,av,aw,j,ax,ay,az int32
var aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP int32
var aQ,t,c,u,v,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1 int32
var a2,a3,a4,a5,k,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg int32
var l,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,n,br,bs,bt,bu int32
var bv,bw,bx,by,bz,bA,o,w,bB,bC,x int32
var bD,y int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=D,F,O,Q,ad,af,ai,ao,aq,aB,aD,aL,aN,aX,aZ,a4
_,_,_,_,_,_,_=ba,bc,bl,bn,bv,bx,bB
p= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+104)
if f!=0{goto f
}
g:g= *_i32(a,uint32(l0)+116)
if g!=0{goto h
}
i:b= *_i32(a,uint32(l0)+48)
if b==0{goto b
}
U= *_i32(a,uint32(p)+20)
V= *_i32(a,uint32(l0)+24)
if V==5{goto j
}
q=2
k:r=U+q<<2
X= *_i32(a,uint32(r)+32)
if X==0{goto l
}
af=Fn22907(m,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b:e= *_i32(a,uint32(l0)+56)
if e!=0{goto m
}
n:au= *_i32(a,uint32(l0)+24)
if au==2{goto c
}
d= *_i32(a,uint32(l0)+52)
if d==0{goto c
}
av= *_i32(a,uint32(d)+8)
Fn24001(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
j= *_i32(a,uint32(d)+20)
if j!=0{goto o
}
p:aH= *(*int32)(unsafe.Add(a,_consts[99]))
if aH!=0{goto q
}
r:aP= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[aP].(func(*base.Module,int32))(m,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
c:t= *_i32(a,uint32(l0)+100)
if t!=0{goto s
}
t:a3= *_i32(a,uint32(l0)+92)
a4=Fn22907(m,a3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
k= *_i32(a,uint32(l0)+88)
if k!=0{goto u
}
v:bg=int32(*_u8(a,uint32(l0)+60))
if bg&16==0{goto d
}
l= *_i32(a,uint32(l0)+72)
if l!=0{goto w
}
x:n= *_i32(a,uint32(l0)+76)
if n==0{goto d
}
br= *(*int32)(unsafe.Add(a,_consts[99]))
if br!=0{goto y
}
z:bz= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[bz].(func(*base.Module,int32))(m,n)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
d:o= *_i32(a,uint32(p)+16)
w= *_i32(a,uint32(o)+52)
if w!=0{goto A
}
e:x=0
*_i32(a,uint32(o)+44)=x
base.MemoryFill(m,l0+24,x,int32(96))
return
f:z= *(*int32)(unsafe.Add(a,_consts[99]))
if z!=0{goto B
}
C:H= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[H].(func(*base.Module,int32))(m,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto g
B:A= *(*int32)(unsafe.Add(a,_consts[101]))
B=m.T0[A].(func(*base.Module,int32)int32)(m,f)
a=m.M
C=m.ExcPending
if C==0{D=28166848
E= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=E-B
F=28166884
G= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=G-1
goto C
}
a:return
h:J= *(*int32)(unsafe.Add(a,_consts[99]))
if J!=0{goto D
}
E:S= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[S].(func(*base.Module,int32))(m,g)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto i
D:K= *(*int32)(unsafe.Add(a,_consts[101]))
L=m.T0[K].(func(*base.Module,int32)int32)(m,g)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=28166848
P= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=P-L
Q=28166884
R= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=R-1
goto E
j:W= *_i32(a,uint32(l0)+28)
q=base.B2i32(W!=0)
goto k
l:h= *_i32(a,uint32(b))
bD= *_i64(a,uint32(b)+136)
if 0<bD{goto F
}
G:s=Fn22911(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
i=0
*_i32(a,uint32(b)+36)=i
aa=1
*_u8(a,uint32(b)+151)=uint8(aa)
y=0
*_i64(a,uint32(b)+40)=y
ab=65282
*_u16(a,uint32(b)+148)=uint16(ab)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=y
*_i32(a,uint32(b)+48)=i
if s==i{goto H
}
I:ad=Fn22912(m,h,s)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
J: *_i32(a,uint32(r+32))=b
goto b
F:Fn22910(m,h,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto G
H:ac=int32(*_u8(a,uint32(h)+87))
if ac==0{goto J
}
goto I
m:ah= *_i32(a,uint32(e))
ai=Fn22907(m,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *(*int32)(unsafe.Add(a,_consts[99]))
if ak!=0{goto K
}
L:as= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[as].(func(*base.Module,int32))(m,e)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto n
K:al= *(*int32)(unsafe.Add(a,_consts[101]))
am=m.T0[al].(func(*base.Module,int32)int32)(m,e)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=28166848
ap= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=ap-am
aq=28166884
ar= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=ar-1
goto L
o:ax= *(*int32)(unsafe.Add(a,_consts[99]))
if ax!=0{goto M
}
N:aF= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[aF].(func(*base.Module,int32))(m,j)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto p
M:ay= *(*int32)(unsafe.Add(a,_consts[101]))
az=m.T0[ay].(func(*base.Module,int32)int32)(m,j)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=28166848
aC= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=aC-az
aD=28166884
aE= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=aE-1
goto N
q:aI= *(*int32)(unsafe.Add(a,_consts[101]))
aJ=m.T0[aI].(func(*base.Module,int32)int32)(m,d)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=28166848
aM= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=aM-aJ
aN=28166884
aO= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=aO-1
goto r
s:c=t
O:u= *_i32(a,uint32(c)+12)
v= *_i32(a,uint32(c)+8)
if v!=0{goto P
}
Q:aT= *(*int32)(unsafe.Add(a,_consts[99]))
if aT!=0{goto R
}
S:a1= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[a1].(func(*base.Module,int32))(m,c)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if u!=0{c=u
goto O
}
goto t
P:aR= *_i32(a,uint32(c)+4)
m.T0[v].(func(*base.Module,int32))(m,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto Q
R:aU= *(*int32)(unsafe.Add(a,_consts[101]))
aV=m.T0[aU].(func(*base.Module,int32)int32)(m,c)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=28166848
aY= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=aY-aV
aZ=28166884
a0= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=a0-1
goto S
u:a6= *(*int32)(unsafe.Add(a,_consts[99]))
if a6!=0{goto T
}
U:be= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[be].(func(*base.Module,int32))(m,k)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto v
T:a7= *(*int32)(unsafe.Add(a,_consts[101]))
a8=m.T0[a7].(func(*base.Module,int32)int32)(m,k)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=28166848
bb= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=bb-a8
bc=28166884
bd= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=bd-1
goto U
w:bh= *(*int32)(unsafe.Add(a,_consts[99]))
if bh!=0{goto V
}
W:bp= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[bp].(func(*base.Module,int32))(m,l)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto x
V:bi= *(*int32)(unsafe.Add(a,_consts[101]))
bj=m.T0[bi].(func(*base.Module,int32)int32)(m,l)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=28166848
bm= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=bm-bj
bn=28166884
bo= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=bo-1
goto W
y:bs= *(*int32)(unsafe.Add(a,_consts[101]))
bt=m.T0[bs].(func(*base.Module,int32)int32)(m,n)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv=28166848
bw= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=bw-bt
bx=28166884
by= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=by-1
goto z
A: *_i32(a,uint32(o)+52)=0
bB=Fn23062(m,w)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto e
goto e
}
func Fn24061(m*base.Module,l0 int32){a:=m.M
var E,F,G,H,e,b,r,f,I,J,K,L,N,O,P,Q int32
var R,S,g,T,U,V,W,X,Y,Z,aa,ab,ac,h,ad,ae int32
var af,ag,ah,ai,aj,ak,al,am,c,s,t,u,i,v,w,j int32
var an,ao,ap,aq,ar,as,at,au,av,aw,ax,k,x,ay,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,d,y,l,z,A,n,aI,aJ,aK int32
var aL,aM,aN,aO,aP,aQ,aR,aS,o,B,aT,aU,aV,aW,aX,aY int32
var aZ,a0,a1,a2,p,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,C int32
var bd,D,q,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq int32
var br,bs,bt,bu,bv,bw,bx,by int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=N,P,X,Z,ah,aj,ar,at,aC,aE,aM,aO,aX,aZ,a7,a9
_,_,_,_=bi,bk,bs,bu
E=m.G0
F=m.G4
if E-F<65536{goto c
}
G=m.G0
m.G0=G-32
if l0!=0{goto d
}
e:by=m.G0
m.G0=by+32
return
c:base.Wasm_trap_unreachable()
for{}
d:H= *_i32(a,uint32(l0)+52)
if 0<H{goto f
}
g:D=l0+32
q= *_i32(a,uint32(l0)+32)
if q!=0{goto h
}
i: *_i32(a,uint32(D)+8)=0
*_i64(a,uint32(D))=0
bo= *(*int32)(unsafe.Add(a,_consts[99]))
if bo!=0{goto j
}
k:bw= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[bw].(func(*base.Module,int32))(m,l0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto e
f:e=0
l:b=l0+80+e*104
r=b+72
f= *_i32(a,uint32(b)+72)
if f!=0{goto m
}
n: *_i32(a,uint32(r)+8)=0
*_i64(a,uint32(r))=0
g= *_i32(a,uint32(b)+12)
if g!=0{goto o
}
p:h= *_i32(a,uint32(b)+16)
if h!=0{goto q
}
r:c= *_i32(a,uint32(b)+32)
if c==0{goto b
}
s= *_i32(a,uint32(c))
t=1
*_i32(a,uint32(c))=s-t
if t<s{goto b
}
u= *_i32(a,uint32(c)+4)
if 0<u{goto s
}
t:ay= *(*int32)(unsafe.Add(a,_consts[99]))
if ay!=0{goto u
}
v:aG= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[aG].(func(*base.Module,int32))(m,c)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
b:d= *_i32(a,uint32(b)+68)
if d!=0{goto w
}
x:p= *_i32(a,uint32(b)+64)
if p!=0{goto y
}
z:base.MemoryFill(m,b,int32(0),int32(104))
C=e+1
bd= *_i32(a,uint32(l0)+52)
if C<bd{e=C
goto l
}
goto g
m:I= *(*int32)(unsafe.Add(a,_consts[99]))
if I!=0{goto A
}
B:R= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[R].(func(*base.Module,int32))(m,f)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto n
A:J= *(*int32)(unsafe.Add(a,_consts[101]))
K=m.T0[J].(func(*base.Module,int32)int32)(m,f)
a=m.M
L=m.ExcPending
if L==0{N=28166848
O= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=O-K
P=28166884
Q= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=Q-1
goto B
}
a:return
o:T= *(*int32)(unsafe.Add(a,_consts[99]))
if T!=0{goto C
}
D:ab= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[ab].(func(*base.Module,int32))(m,g)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto p
C:U= *(*int32)(unsafe.Add(a,_consts[101]))
V=m.T0[U].(func(*base.Module,int32)int32)(m,g)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=28166848
Y= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=Y-V
Z=28166884
aa= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=aa-1
goto D
q:ad= *(*int32)(unsafe.Add(a,_consts[99]))
if ad!=0{goto E
}
F:al= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[al].(func(*base.Module,int32))(m,h)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto r
E:ae= *(*int32)(unsafe.Add(a,_consts[101]))
af=m.T0[ae].(func(*base.Module,int32)int32)(m,h)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=28166848
ai= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=ai-af
aj=28166884
ak= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=ak-1
goto F
s:i=c+8
v=0
w=u
G:j= *_i32(a,uint32(i))
if j!=0{goto H
}
k=w
I:x=v+1
if x<k{i=i+4
v=x
w=k
goto G
}
goto t
H:an= *(*int32)(unsafe.Add(a,_consts[99]))
if an!=0{goto J
}
K:av= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[av].(func(*base.Module,int32))(m,j)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(c)+4)
k=ax
goto I
J:ao= *(*int32)(unsafe.Add(a,_consts[101]))
ap=m.T0[ao].(func(*base.Module,int32)int32)(m,j)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=28166848
as= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=as-ap
at=28166884
au= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=au-1
goto K
u:az= *(*int32)(unsafe.Add(a,_consts[101]))
aA=m.T0[az].(func(*base.Module,int32)int32)(m,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=28166848
aD= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=aD-aA
aE=28166884
aF= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=aF-1
goto v
w:y= *_i32(a,uint32(d))
if 0<y{goto L
}
M:aT= *(*int32)(unsafe.Add(a,_consts[99]))
if aT!=0{goto N
}
O:a1= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[a1].(func(*base.Module,int32))(m,d)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto x
L:l=d+8
z=0
A=y
P:n= *_i32(a,uint32(l))
if n!=0{goto Q
}
o=A
R:B=z+1
if B<o{l=l+32
z=B
A=o
goto P
}
goto M
Q:aI= *(*int32)(unsafe.Add(a,_consts[99]))
if aI!=0{goto S
}
T:aQ= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[aQ].(func(*base.Module,int32))(m,n)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(d))
o=aS
goto R
S:aJ= *(*int32)(unsafe.Add(a,_consts[101]))
aK=m.T0[aJ].(func(*base.Module,int32)int32)(m,n)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=28166848
aN= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=aN-aK
aO=28166884
aP= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=aP-1
goto T
N:aU= *(*int32)(unsafe.Add(a,_consts[101]))
aV=m.T0[aU].(func(*base.Module,int32)int32)(m,d)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=28166848
aY= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=aY-aV
aZ=28166884
a0= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=a0-1
goto O
y:a3= *(*int32)(unsafe.Add(a,_consts[99]))
if a3!=0{goto U
}
V:bb= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[bb].(func(*base.Module,int32))(m,p)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto z
U:a4= *(*int32)(unsafe.Add(a,_consts[101]))
a5=m.T0[a4].(func(*base.Module,int32)int32)(m,p)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7=28166848
a8= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=a8-a5
a9=28166884
ba= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=ba-1
goto V
h:be= *(*int32)(unsafe.Add(a,_consts[99]))
if be!=0{goto W
}
X:bm= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[bm].(func(*base.Module,int32))(m,q)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto i
W:bf= *(*int32)(unsafe.Add(a,_consts[101]))
bg=m.T0[bf].(func(*base.Module,int32)int32)(m,q)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi=28166848
bj= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=bj-bg
bk=28166884
bl= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=bl-1
goto X
j:bp= *(*int32)(unsafe.Add(a,_consts[101]))
bq=m.T0[bp].(func(*base.Module,int32)int32)(m,l0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs=28166848
bt= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=bt-bq
bu=28166884
bv= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=bv-1
goto k
}
func Fn25530(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var R,aB,z,A,d,aC,S,aD,T,aE,U,V,aF,p,W,f int32
var X,j,Y,Z,q,k,aa,B,r,C,D,ab,s,aG,ac,g int32
var t,c,ad,e,ae,E,aH,af,aI,F,G,aJ,aK,H,ag,u int32
var ah,v,ai,I,l,aL,aM,aj,aN,aO,ak,aP,aQ,al,aR,aS int32
var J,am,w,an,aT,aU,ao,ap,aV,aW,aq,h,ar,aX,as,aY int32
var at,K,L,aZ,a0,N,a1,a2,au,av,i,x,O,b,a3,a4 int32
var a5,aw,a6,ax,a7,y,a8,n,a9,ba,ay,az,bb,bc,P,bd int32
var Q,aA int32
var be,o,bf int64
R=0
aB=m.G0
z=aB-16
m.G0=z
A=z+4
if l3==R{d=R
goto h
}
be= *_i64(a,uint32(l3))
*_i64(a,uint32(A)+4)=be
*_i32(a,uint32(A))=1
d=A
h:aC=int32(*_u8(a,uint32(l0)+1623))
if aC==0{goto i
}
aA= -505
j:m.G0=z+16
return aA
i:if d!=0{goto k
}
l:V=1
m:aF=m.G0
p=aF-16
m.G0=p
W=p+12
f=l0+1332
if l2==0{goto n
}
j= -501
if 214748364<uint32(l2){i=j
goto b
}
Y=l2*20
Z=l2
q=Y
k=l1+16
o:aa=int32(*_u8(a,uint32(k)))
if aa&2==0{goto p
}
r=q
q:if aa&4==0{goto r
}
D=r
s:ab=Z-1
if ab!=0{Z=ab
q=D
k=k+20
goto o
}
s=Fn25565(m,f,D)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(W))=s
if s==0{x= -901
goto c
}
ac=l2
g=Y+s
t=0
t:c=t+s
ad=16
e=t+l1
ae=e+ad
E=int32(*_u8(a,uint32(ae)))
*_u8(a,uint32(c+ad))=uint8(E)
if E&2!=0{goto u
}
F=e+8
G= *_i32(a,uint32(F))
if G!=0{goto v
}
H=0
w: *_i32(a,uint32(c))=g
ag=c+8
*_i32(a,uint32(ag))=H
u=0
*_u8(a,uint32(H+g))=uint8(u)
ah= *_i32(a,uint32(c))
v= *_i32(a,uint32(ag))
if v==u{goto d
}
ai=v&3
if 4<=uint32(v){goto x
}
am=u
y:w=am+ah
an=ai
z:aT=int32(*_u8(a,uint32(w)))
aU=int32(*_u8(a,uint32(aT)+uint32(_consts[104])))
*_u8(a,uint32(w))=uint8(aU)
ao=1
ap=an-ao
if ap!=0{w=w+ao
an=ap
goto z
}
d:aV= *_i32(a,uint32(F))
aW=int32(*_u8(a,uint32(ae)))
aq=aW
h=g+aV+1
A:if aq&4!=0{goto B
}
at=12
K=e+at
L= *_i32(a,uint32(K))
if L!=0{goto C
}
N=0
D: *_i32(a,uint32(c+at))=N
*_i32(a,uint32(c+4))=h
a1=0
*_u8(a,uint32(N+h))=uint8(a1)
a2= *_i32(a,uint32(K))
au=h+a2+1
E:av=ac-1
if av!=0{ac=av
g=au
t=t+20
goto t
}
i=0
b:x=i
c:if x<0{Q=x
goto e
}
O= *_i32(a,uint32(p)+12)
b=Fn25565(m,f,96)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if b==0{goto F
}
o=0
*_i64(a,uint32(b)+85)=o
*_i64(a,uint32(b)+80)=o
*_i64(a,uint32(b)+72)=o
*_i64(a,uint32(b)+64)=o
*_i64(a,uint32(b)+56)=o
if d==0{goto f
}
a5= *_i32(a,uint32(d))
aw=1
if uint32(a5-aw)<=uint32(aw){goto G
}
ax=0
H:if ax==0{goto f
}
a7= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+64)=a7
bf= *_i64(a,uint32(d))
*_i64(a,uint32(b)+56)=bf
f: *_i32(a,uint32(b)+68)=l4
y= *_i32(a,uint32(l0)+1488)
if y<0{goto I
}
*_i32(a,uint32(l0)+1488)=y+2
n=0
*_i32(a,uint32(b)+36)=n
*_i32(a,uint32(b)+32)=l2
*_i32(a,uint32(b)+28)=O
*_i32(a,uint32(b)+12)=n
*_u16(a,uint32(b)+10)=uint16(n)
a9=V|4
*_u8(a,uint32(b)+9)=uint8(a9)
ba=1
*_u8(a,uint32(b)+8)=uint8(ba)
*_i32(a,uint32(b)+4)=y
*_i32(a,uint32(b))=n
ay=b+16
*_i32(a,uint32(ay)+8)=n
*_i64(a,uint32(ay))=68719476736
az=Fn25482(m,l0,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if az==0{Q=y
goto e
}
Fn25447(m,b,f)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
P=az
g:Fn25566(m,f,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Q=P
e:m.G0=p+16
aA=Q
goto j
k:S=0
aD= *_i32(a,uint32(d))
T=1
if uint32(aD-T)<=uint32(T){goto J
}
U=S
K:if U!=0{V=S
goto m
}
goto l
J:aE= *_i32(a,uint32(d)+8)
U=base.B2i32(aE!=0)
goto K
n:X=0
*_i32(a,uint32(W))=X
x=X
goto c
p:B= *_i32(a,uint32(k-8))
if B== -1{i=j
goto b
}
if uint32(-2-B)<uint32(q){i=j
goto b
}
r=B+q+1
goto q
r:C= *_i32(a,uint32(k-4))
if C== -1{i=j
goto b
}
if uint32(-2-C)<uint32(r){i=j
goto b
}
D=r+C+1
goto s
a:return 0
u:aH= *_i32(a,uint32(e))
*_i32(a,uint32(c))=aH
af=8
aI= *_i32(a,uint32(e+af))
*_i32(a,uint32(c+af))=aI
aq=E
h=g
goto A
v:if G!=0{goto L
}
M:aK= *_i32(a,uint32(F))
H=aK
goto w
L:aJ= *_i32(a,uint32(e))
base.MemoryCopy(m,g,aJ,G)
goto M
x:I=u
N:l=I+ah
aL=int32(*_u8(a,uint32(l)))
aM=int32(*_u8(a,uint32(aL)+uint32(_consts[104])))
*_u8(a,uint32(l))=uint8(aM)
aj=l+1
aN=int32(*_u8(a,uint32(aj)))
aO=int32(*_u8(a,uint32(aN)+uint32(_consts[104])))
*_u8(a,uint32(aj))=uint8(aO)
ak=l+2
aP=int32(*_u8(a,uint32(ak)))
aQ=int32(*_u8(a,uint32(aP)+uint32(_consts[104])))
*_u8(a,uint32(ak))=uint8(aQ)
al=l+3
aR=int32(*_u8(a,uint32(al)))
aS=int32(*_u8(a,uint32(aR)+uint32(_consts[104])))
*_u8(a,uint32(al))=uint8(aS)
J=I+4
if v&-4!=J{I=J
goto N
}
if ai==0{goto d
}
am=J
goto y
B:ar=4
aX= *_i32(a,uint32(e+ar))
*_i32(a,uint32(c+ar))=aX
as=12
aY= *_i32(a,uint32(e+as))
*_i32(a,uint32(c+as))=aY
au=h
goto E
C:if L!=0{goto O
}
P:a0= *_i32(a,uint32(K))
N=a0
goto D
O:aZ= *_i32(a,uint32(e+4))
base.MemoryCopy(m,h,aZ,L)
goto P
F:Fn25448(m,O,f)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
P= -901
goto g
G:a6= *_i32(a,uint32(d)+8)
ax=base.B2i32(a6!=0)
goto H
I:Fn25448(m,O,f)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
P= -509
goto g
}
func Fn28540(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,w,d,e,f,g,h,i,o,p,q,r,s,t,x,y float32
var u,v,z,A,B,C,D,E,F,G,H,I,J,K,L,N float32
var O,P,Q,R,b,S,T,U,V,W,X,j,Y,Z,k,l float32
var aa,ab,ac,ad,n,ae,af,ag,ah,ai,aj,ak,al,am,an,ao float32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE float32
var aF,aG,aH,aI,aJ,aK float32
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ int32
c=float32(0)
aL=l2*48
w= *_f32(a,uint32(l0+aL))
aM=l2*40
d= *_f32(a,uint32(l0+aM))
aN=l2*56
e= *_f32(a,uint32(l0+aN))
aO=l2*52
f= *_f32(a,uint32(l0+aO))
aP=l2*44
g= *_f32(a,uint32(l0+aP))
aQ=l2*36
h= *_f32(a,uint32(l0+aQ))
aR=l2*60
i= *_f32(a,uint32(l0+aR))
aS=l2*12
o= *_f32(a,uint32(l0+aS))
aT=l2*20
p= *_f32(a,uint32(l0+aT))
q=base.F32_add(o,p)
aU=l2<<2
r= *_f32(a,uint32(l0+aU))
aV=l2*28
s= *_f32(a,uint32(l0+aV))
t=base.F32_add(r,s)
x=base.F32_add(q,t)
y=base.F32_add(x,x)
aW=l2<<3
u= *_f32(a,uint32(l0+aW))
aX=l2*24
v= *_f32(a,uint32(l0+aX))
z=base.F32_add(u,v)
A=base.F32_add(z,z)
aY=l2<<4
B= *_f32(a,uint32(l0+aY))
C=base.F32_add(B,B)
D= *_f32(a,uint32(l0))
aZ=l2<<5
E= *_f32(a,uint32(l0+aZ))
F=base.F32_add(D,E)
G=base.F32_add(C,F)
H=base.F32_add(A,G)
*_f32(a,uint32(l1))=base.F32_add(y,H)
I=base.F32_sub(D,E)
J=base.F32_sub(base.F32_sub(c,w),w)
K=base.F32_add(I,J)
L=base.F32_sub(base.F32_sub(c,d),e)
N=base.F32_sub(v,u)
O=base.F32_sub(L,N)
P=base.F32_sub(u,v)
Q=base.F32_sub(base.F32_sub(c,e),d)
R=base.F32_add(P,Q)
b=float32(0.707107)
S=base.F32_add(K,base.F32_mul(base.F32_add(O,R),b))
T=base.F32_sub(r,s)
U=base.F32_sub(base.F32_sub(c,f),g)
V=base.F32_add(T,U)
W=base.F32_sub(base.F32_sub(c,g),f)
X=base.F32_sub(s,r)
j=base.F32_sub(W,X)
Y=base.F32_sub(o,p)
Z=base.F32_sub(base.F32_sub(c,i),h)
k=base.F32_add(Y,Z)
l=float32(0.92388)
aa=base.F32_mul(base.F32_add(V,base.F32_mul(base.F32_add(j,k),b)),l)
ab=base.F32_sub(base.F32_sub(c,h),i)
ac=base.F32_sub(p,o)
ad=base.F32_sub(ab,ac)
n=float32(0.382683)
ae=base.F32_mul(base.F32_add(ad,base.F32_mul(base.F32_sub(j,k),b)),n)
*_f32(a,uint32(l1+aU))=base.F32_add(S,base.F32_add(aa,ae))
af=base.F32_sub(F,C)
ag=base.F32_sub(base.F32_sub(e,d),base.F32_sub(d,e))
ah=base.F32_add(af,ag)
ai=base.F32_sub(t,q)
aj=base.F32_sub(f,g)
ak=base.F32_sub(h,i)
al=base.F32_sub(aj,ak)
am=base.F32_add(ai,al)
an=base.F32_sub(i,h)
ao=base.F32_sub(g,f)
ap=base.F32_sub(an,ao)
aq=base.F32_sub(q,t)
ar=base.F32_sub(ap,aq)
*_f32(a,uint32(l1+aW))=base.F32_add(ah,base.F32_mul(base.F32_add(am,ar),b))
as=base.F32_sub(I,J)
at=base.F32_mul(base.F32_sub(base.F32_sub(P,Q),base.F32_add(N,L)),b)
au=base.F32_sub(as,at)
av=base.F32_sub(T,U)
aw=base.F32_sub(Y,Z)
ax=base.F32_add(X,W)
ay=base.F32_mul(base.F32_sub(aw,ax),b)
az=base.F32_mul(base.F32_sub(av,ay),n)
aA=base.F32_add(ac,ab)
aB=base.F32_mul(base.F32_add(ax,aw),b)
aC=base.F32_mul(base.F32_sub(aA,aB),l)
*_f32(a,uint32(l1+aS))=base.F32_add(au,base.F32_add(az,aC))
aD=base.F32_sub(G,A)
aE=base.F32_sub(base.F32_add(ao,an),base.F32_add(aj,ak))
*_f32(a,uint32(l1+aY))=base.F32_add(aD,aE)
aF=base.F32_add(K,base.F32_sub(base.F32_sub(c,base.F32_mul(R,b)),base.F32_mul(O,b)))
aG=base.F32_sub(base.F32_mul(base.F32_add(V,base.F32_sub(base.F32_sub(c,base.F32_mul(k,b)),base.F32_mul(j,b))),n),base.F32_mul(base.F32_add(ad,base.F32_mul(base.F32_sub(k,j),b)),l))
*_f32(a,uint32(l1+aT))=base.F32_sub(aF,aG)
aH=base.F32_sub(af,ag)
aI=base.F32_mul(base.F32_sub(base.F32_sub(ai,al),base.F32_add(aq,ap)),b)
*_f32(a,uint32(l1+aX))=base.F32_sub(aH,aI)
aJ=base.F32_add(as,at)
aK=base.F32_sub(base.F32_mul(base.F32_add(av,ay),l),base.F32_mul(base.F32_add(aA,aB),n))
*_f32(a,uint32(l1+aV))=base.F32_sub(aJ,aK)
*_f32(a,uint32(l1+aZ))=base.F32_sub(H,y)
*_f32(a,uint32(l1+aQ))=base.F32_add(S,base.F32_sub(base.F32_sub(c,aa),ae))
*_f32(a,uint32(l1+aM))=base.F32_add(ah,base.F32_sub(base.F32_sub(c,base.F32_mul(am,b)),base.F32_mul(ar,b)))
*_f32(a,uint32(l1+aP))=base.F32_add(au,base.F32_sub(base.F32_sub(c,az),aC))
*_f32(a,uint32(l1+aL))=base.F32_sub(aD,aE)
*_f32(a,uint32(l1+aO))=base.F32_add(aF,aG)
*_f32(a,uint32(l1+aN))=base.F32_add(aH,aI)
*_f32(a,uint32(l1+aR))=base.F32_add(aJ,aK)
return
}
func Fn29748(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int64)int32{a:=m.M
var e,s,t,at,u,au,v,w,f,h,x,y,d,z,av,b int32
var aw,ax,A,j,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,B int32
var C,aJ,aK,aL,aM,aN,aO,aP,D,aQ,aR,aS,aT,aU,aV,aW int32
var E,F,aX,aY,aZ,a0,a1,G,H,I,a2,a3,a4,a5,a6,a7 int32
var a8,J,a9,ba,bb,bc,bd,be,K,k,bf,g int32
var L,l,c,N,n,bg,O,o,P,Q,R,bh,bi,S,T,bj int64
var U,V,W,X,Y,bk,Z,aa,p,i,ab,ac,q,ad,ae,af int64
var bl,bm,bn,ag,ah,bo,r,ai,aj,ak,bp,bq,al,am,br,bs int64
var an,ao,ap,aq,ar,as,bt,bu,bv,bw int64
e=0
s= *_i32(a,uint32(l1)+uint32(_consts[105]))
t= *_i32(a,uint32(l1)+uint32(_consts[106]))
if t!=0{goto j
}
u=e
k:if s!=0{goto l
}
v=e
m:w=l1+(v+u)<<3
f= *_i32(a,uint32(w)+uint32(_consts[107]))
h= *_i32(a,uint32(w)+uint32(_consts[108]))
if f<h{goto n
}
x=h
o:L=int64(*_i32(a,uint32(l1)+uint32(_consts[109])))
if l7<(base.I64_extend_i32_s(x+l6)*L+256)>>9{goto p
}
d=0
*_i32(a,uint32(l3)+4)=d
z=1
*_u8(a,uint32(l3)+32)=uint8(z)
av= *_i32(a,uint32(l1)+uint32(_consts[110]))
b= *_i32(a,uint32(av))
c=0
*_i64(a,uint32(l3)+24)=c
*_i64(a,uint32(l3)+16)=c
*_i64(a,uint32(l3)+8)=c
*_i64(a,uint32(l4))=c
*_i64(a,uint32(l4)+24)=c
*_i64(a,uint32(l4)+16)=c
*_i64(a,uint32(l4)+8)=c
*_u8(a,uint32(l4)+32)=uint8(z)
*_i32(a,uint32(l3))=l6
aw=int32(*_u8(a,uint32(l0)+uint32(_consts[111])))
ax=int32(*_u8(a,uint32(l2)+uint32(_consts[112])))
A=int32(*_u8(a,uint32(l2)+uint32(_consts[113])))
j=l1+d
ay= *_i32(a,uint32(j))
az= *_i32(a,uint32(j)+24)
aA= *_i32(a,uint32(j)+40)
aB= *_i32(a,uint32(l1+252))
aC= *_i32(a,uint32(l1+268))
Fn27598(m,l1,ax,A,ay,A,az,aA,aB,aC,d,l2,d,d,d,aw)
a=m.M
N=9223372036854775807
if l7==N{goto q
}
n=l7-(L*base.I64_extend_i32_s(l6)+256)>>9
r:aD=int32(*_u8(a,uint32(l1)+uint32(_consts[114])))
if aD!=2{goto b
}
aE=int32(*_u16(a,uint32(b)+155))
aF= *_i32(a,uint32(l1+aE&7<<2)+uint32(_consts[115]))
if aF!=0{goto b
}
Fn29729(m,l0,l1,l4,l2,n)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
s:aI= *_i32(a,uint32(l4))
if aI==2147483647{g=e
goto a
}
B= *_i32(a,uint32(l3))
if B!=2147483647{goto t
}
u:aJ=0
*_u8(a,uint32(l3)+32)=uint8(aJ)
o=9223372036854775807
*_i64(a,uint32(l3)+24)=o
*_i64(a,uint32(l3)+16)=o
*_i64(a,uint32(l3)+8)=o
*_i64(a,uint32(l3))=2147483647
v:bj= *_i64(a,uint32(l3)+8)
U=7
V=int64(*_i32(a,uint32(l1)+uint32(_consts[109])))
aP= *_i32(a,uint32(l3))
W=256
X=9
Y=bj<<(uint(U)%64)+(V*base.I64_extend_i32_s(aP+f)+W)>>(uint(X)%64)
bk= *_i64(a,uint32(l3)+24)
D=l6+h
Z=base.I64_extend_i32_s(D)
aa=bk<<(uint(U)%64)+(V*Z+W)>>(uint(X)%64)
if Y<aa{goto w
}
p=aa
x:if l7<p{g=e
goto a
}
i=0
*_i64(a,uint32(l5)+8)=i
*_i64(a,uint32(l5))=i
*_i64(a,uint32(l5)+16)=i
*_i64(a,uint32(l5)+24)=i
aQ=1
*_u8(a,uint32(l5)+32)=uint8(aQ)
aR= *_i32(a,uint32(l0)+uint32(_consts[116]))
aS=int32(*_u8(a,uint32(aR)+77))
if aS==0{goto y
}
z:a8=int32(*_u8(a,uint32(l3)+32))
J=a8
A:if J&255==0{goto d
}
br= *_i64(a,uint32(l3)+24)
K=0
as=br
B:k=0
*_i32(a,uint32(l4))=k
*_i64(a,uint32(l3)+8)=as
*_i32(a,uint32(l5))=k
bt= *_i64(a,uint32(l4)+24)
*_i64(a,uint32(l4)+8)=bt
bf=1
*_u8(a,uint32(b)+132)=uint8(bf)
*_i32(a,uint32(l3))=D
bu= *_i64(a,uint32(l5)+24)
*_i64(a,uint32(l5)+8)=bu
if K!=0{goto e
}
bv= *_i64(a,uint32(l3+8))
bw=int64(*_i32(a,uint32(l1)+uint32(_consts[109])))
if l7<bv<<7+(bw*Z+256)>>9{g=k
goto a
}
e:g=1
a:return g
j:at=int32(*_u8(a,uint32(t)+132))
u=at
goto k
l:au=int32(*_u8(a,uint32(s)+132))
v=au
goto m
n:x=f
goto o
p:y=0
*_u8(a,uint32(l4)+32)=uint8(y)
l=9223372036854775807
*_i64(a,uint32(l4)+24)=l
*_i64(a,uint32(l4)+16)=l
*_i64(a,uint32(l4)+8)=l
*_i64(a,uint32(l4))=2147483647
return y
q:n=N
goto r
b:Fn29740(m,l0,l1,l4,l2,n)
a=m.M
aH=m.ExcPending
if aH==0{bg=int64(*_u8(a,uint32(b)+133))
O=bg*72340172838076673
*_i64(a,uint32(b)+134)=O
*_i64(a,uint32(b)+142)=O
goto s
}
c:return 0
C:P=2147483647
Q=base.I64_extend_i32_s(C)+base.I64_extend_i32_s(B)
if P<=Q{goto D
}
R=Q
E: *_u32(a,uint32(l3))=uint32(R)
aK= *_i32(a,uint32(l3)+4)
if aK==0{goto F
}
G:bh= *_i64(a,uint32(l3)+8)
bi= *_i64(a,uint32(l4)+8)
*_i64(a,uint32(l3)+8)=bh+bi
S= *_i64(a,uint32(l3)+24)
if S==9223372036854775807{goto f
}
T= *_i64(a,uint32(l4)+24)
if T==9223372036854775807{goto f
}
*_i64(a,uint32(l3)+24)=S+T
f:aM=int32(*_u8(a,uint32(l3)+32))
aN=int32(*_u8(a,uint32(l4)+32))
aO=aM&aN
*_u8(a,uint32(l3)+32)=uint8(aO)
goto v
t:C= *_i32(a,uint32(l4))
if C!=2147483647{goto C
}
goto u
D:R=P
goto E
F:aL= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l3)+4)=aL
goto G
w:p=Y
goto x
d:a9=int32(*_u16(a,uint32(b)+155))
ba= *_i32(a,uint32(l1+a9&7<<2)+uint32(_consts[115]))
if ba==0{goto H
}
g:bd=0
*_u8(a,uint32(b)+132)=uint8(bd)
be= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=be+f
goto e
y:aT= *_i32(a,uint32(l0)+uint32(_consts[117]))
if aT!=0{goto I
}
ab=0
J:if l7!=9223372036854775807{goto K
}
ac=0
L:aU=Fn29743(m,l0,l1,l5,l2,l7-ac)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
if aU==0{g=e
goto a
}
aW= *_i32(a,uint32(l0)+uint32(_consts[118]))
if aW!=0{goto M
}
H= *_i32(a,uint32(l3))
if H!=2147483647{goto N
}
O:a2=0
*_u8(a,uint32(l3)+32)=uint8(a2)
r=9223372036854775807
*_i64(a,uint32(l3)+24)=r
*_i64(a,uint32(l3)+16)=r
*_i64(a,uint32(l3)+8)=r
*_i64(a,uint32(l3))=2147483647
P:goto z
I:ab=p
goto J
K:ac=ab
goto L
M:E= *_i32(a,uint32(l3))
if E!=2147483647{goto Q
}
R:aX=0
*_u8(a,uint32(l3)+32)=uint8(aX)
q=9223372036854775807
*_i64(a,uint32(l3)+24)=q
*_i64(a,uint32(l3)+16)=q
*_i64(a,uint32(l3)+8)=q
*_i64(a,uint32(l3))=2147483647
goto d
S:ad=2147483647
ae=base.I64_extend_i32_s(F)+base.I64_extend_i32_s(E)
if ad<=ae{goto T
}
af=ae
U: *_u32(a,uint32(l3))=uint32(af)
aY= *_i32(a,uint32(l3)+4)
if aY==0{goto V
}
W:bl= *_i64(a,uint32(l3)+8)
bm= *_i64(a,uint32(l5+8))
bn=base.I64_div_s(bm*15,int64(16))
*_i64(a,uint32(l3)+8)=bl+bn
ag= *_i64(a,uint32(l3)+24)
if ag==9223372036854775807{goto h
}
ah= *_i64(a,uint32(l5)+24)
if ah==9223372036854775807{goto h
}
bo=base.I64_div_s(ah*15,int64(16))
*_i64(a,uint32(l3)+24)=bo+ag
h:a0=int32(*_u8(a,uint32(l3)+32))
a1=int32(*_u8(a,uint32(l5)+32))
G=a0&a1
*_u8(a,uint32(l3)+32)=uint8(G)
J=G
goto A
Q:F= *_i32(a,uint32(l5))
if F!=2147483647{goto S
}
goto R
T:af=ad
goto U
V:aZ= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l3)+4)=aZ
goto W
X:ai=2147483647
aj=base.I64_extend_i32_s(I)+base.I64_extend_i32_s(H)
if ai<=aj{goto Y
}
ak=aj
Z: *_u32(a,uint32(l3))=uint32(ak)
a3= *_i32(a,uint32(l3)+4)
if a3==0{goto aa
}
ab:bp= *_i64(a,uint32(l3)+8)
bq= *_i64(a,uint32(l5)+8)
*_i64(a,uint32(l3)+8)=bp+bq
al= *_i64(a,uint32(l3)+24)
if al==9223372036854775807{goto i
}
am= *_i64(a,uint32(l5)+24)
if am==9223372036854775807{goto i
}
*_i64(a,uint32(l3)+24)=al+am
i:a5=int32(*_u8(a,uint32(l3)+32))
a6=int32(*_u8(a,uint32(l5)+32))
a7=a5&a6
*_u8(a,uint32(l3)+32)=uint8(a7)
goto P
N:I= *_i32(a,uint32(l5))
if I!=2147483647{goto X
}
goto O
Y:ak=ai
goto Z
aa:a4= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l3)+4)=a4
goto ab
H:bs= *_i64(a,uint32(l3)+8)
an=7
ao=int64(*_i32(a,uint32(l1)+uint32(_consts[109])))
bb= *_i32(a,uint32(l5))
bc= *_i32(a,uint32(l4))
ap=256
aq=9
ar= *_i64(a,uint32(l3)+24)
if(ao*base.I64_extend_i32_s(h)+ap)>>(uint(aq)%64)+ar<<(uint(an)%64)<=bs<<(uint(an)%64)+(ao*base.I64_extend_i32_s(bb+(bc+f))+ap)>>(uint(aq)%64){K=1
as=ar
goto B
}
goto g
goto g
}
func Fn30620(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aI,l,f,aJ,b,n,A,e,c,B,C,o,aK,aL,aM,aN int32
var aO,aP,k,aQ,D,p,aR,E,q,aS,aT,F,aU,G,H,aV int32
var I,J,K,r,d,aW,g,L,h,aX,aY,aZ,a0,a1,a2,a3 int32
var a4,N,O int32
var a5,i,a6,j,P,a7,Q,R,a8,S,a9,T,s,U,ba,V float32
var bb,W,X,bc,Y,bd,Z,aa,t,ab,ac,ad,ae,af,ag,ah float32
var u,ai,v,aj,ak,al,be,am,an,ao,ap,aq,w,ar,as,at float32
var au,av,aw,ax,x,ay,az,aA,aB,aC,aD,aE,y,aF,z,aG float32
var aH float32
aI=m.G0
l=aI-256
m.G0=l
f= *_i32(a,uint32(l0)+324)
aJ= *_i32(a,uint32(l1)+80)
b=l2
n=0
A=9
b:e=n+aJ
c=n+l
B=int32(*_u16(a,uint32(b+16)))
C=int32(*_u16(a,uint32(b+32)))
if B|C!=0{k=C
goto a
}
o=0
aK=int32(*_u16(a,uint32(b+48)))
if aK!=0{k=o
goto a
}
aL=int32(*_u16(a,uint32(b- -64)))
if aL!=0{k=o
goto a
}
aM=int32(*_u16(a,uint32(b+80)))
if aM!=0{k=o
goto a
}
aN=int32(*_u16(a,uint32(b+96)))
if aN!=0{k=o
goto a
}
aO=int32(*_u16(a,uint32(b+112)))
if aO!=0{k=o
goto a
}
a5= *_f32(a,uint32(e))
aP=int32(*_i16(a,uint32(b)))
i=base.F32_mul(base.F32_mul(a5,float32(0.125)),base.F32_convert_i32_s(aP))
*_f32(a,uint32(c))=i
*_f32(a,uint32(c+192))=i
*_f32(a,uint32(c+160))=i
*_f32(a,uint32(c+128))=i
*_f32(a,uint32(c+96))=i
*_f32(a,uint32(c- -64))=i
*_f32(a,uint32(c+32))=i
al=i
I=224
c: *_f32(a,uint32(l+(I+n)))=al
J=1
K=A-J
if uint32(J)<uint32(K){b=b+2
n=n+4
A=K
goto b
}
r=0
d=l
d:aW= *_i32(a,uint32(r+l3))
g=aW+l4
be= *_f32(a,uint32(d))
am=base.F32_add(be,float32(128.5))
an= *_f32(a,uint32(d+16))
ao=base.F32_add(am,an)
ap= *_f32(a,uint32(d+8))
aq= *_f32(a,uint32(d+24))
w=base.F32_add(ap,aq)
ar=base.F32_add(ao,w)
as= *_f32(a,uint32(d+20))
at= *_f32(a,uint32(d+12))
au=base.F32_add(as,at)
L=4
av= *_f32(a,uint32(d+L))
aw= *_f32(a,uint32(d+28))
ax=base.F32_add(av,aw)
x=base.F32_add(au,ax)
h=1023
aX=int32(*_u8(a,uint32(f+base.I32_trunc_sat_f32_s(base.F32_add(ar,x))&h)))
*_u8(a,uint32(g))=uint8(aX)
aY=int32(*_u8(a,uint32(f+base.I32_trunc_sat_f32_s(base.F32_sub(ar,x))&h)))
*_u8(a,uint32(g)+7)=uint8(aY)
ay=base.F32_sub(am,an)
az=float32(1.4142135)
aA=base.F32_sub(base.F32_mul(base.F32_sub(ap,aq),az),w)
aB=base.F32_add(ay,aA)
aC=base.F32_sub(as,at)
aD=base.F32_sub(av,aw)
aE=base.F32_mul(base.F32_add(aC,aD),float32(1.847759))
y=base.F32_sub(base.F32_add(aE,base.F32_mul(aC,float32(-2.613126))),x)
aZ=int32(*_u8(a,uint32(f+base.I32_trunc_sat_f32_s(base.F32_add(aB,y))&h)))
*_u8(a,uint32(g)+1)=uint8(aZ)
a0=int32(*_u8(a,uint32(f+base.I32_trunc_sat_f32_s(base.F32_sub(aB,y))&h)))
*_u8(a,uint32(g)+6)=uint8(a0)
aF=base.F32_sub(ay,aA)
z=base.F32_sub(base.F32_mul(base.F32_sub(ax,au),az),y)
a1=int32(*_u8(a,uint32(f+base.I32_trunc_sat_f32_s(base.F32_add(aF,z))&h)))
*_u8(a,uint32(g)+2)=uint8(a1)
a2=int32(*_u8(a,uint32(f+base.I32_trunc_sat_f32_s(base.F32_sub(aF,z))&h)))
*_u8(a,uint32(g)+5)=uint8(a2)
aG=base.F32_sub(ao,w)
aH=base.F32_sub(base.F32_add(aE,base.F32_mul(aD,float32(-1.0823922))),z)
a3=int32(*_u8(a,uint32(f+base.I32_trunc_sat_f32_s(base.F32_add(aG,aH))&h)))
*_u8(a,uint32(g)+3)=uint8(a3)
a4=int32(*_u8(a,uint32(f+base.I32_trunc_sat_f32_s(base.F32_sub(aG,aH))&h)))
*_u8(a,uint32(g)+4)=uint8(a4)
N=32
O=r+L
if O!=N{r=O
d=d+N
goto d
}
m.G0=l+256
return
a:a6= *_f32(a,uint32(e))
j=float32(0.125)
aQ=int32(*_i16(a,uint32(b)))
P=base.F32_mul(base.F32_mul(a6,j),base.F32_convert_i32_s(aQ))
D=128
a7= *_f32(a,uint32(e+D))
p= -64
aR=int32(*_i16(a,uint32(b-p)))
Q=base.F32_mul(base.F32_mul(a7,j),base.F32_convert_i32_s(aR))
R=base.F32_add(P,Q)
a8= *_f32(a,uint32(e-p))
S=base.F32_mul(base.F32_mul(a8,j),base.F32_convert_i32_s(base.I32_extend16_s(k)))
E=192
a9= *_f32(a,uint32(e+E))
q=96
aS=int32(*_i16(a,uint32(b+q)))
T=base.F32_mul(base.F32_mul(a9,j),base.F32_convert_i32_s(aS))
s=base.F32_add(S,T)
U=base.F32_add(R,s)
ba= *_f32(a,uint32(e+q))
aT=int32(*_i16(a,uint32(b+48)))
V=base.F32_mul(base.F32_mul(ba,j),base.F32_convert_i32_s(aT))
F=160
bb= *_f32(a,uint32(e+F))
aU=int32(*_i16(a,uint32(b+80)))
W=base.F32_mul(base.F32_mul(bb,j),base.F32_convert_i32_s(aU))
X=base.F32_add(V,W)
G=32
bc= *_f32(a,uint32(e+G))
Y=base.F32_mul(base.F32_mul(bc,j),base.F32_convert_i32_s(base.I32_extend16_s(B)))
H=224
bd= *_f32(a,uint32(e+H))
aV=int32(*_i16(a,uint32(b+112)))
Z=base.F32_mul(base.F32_mul(bd,j),base.F32_convert_i32_s(aV))
aa=base.F32_add(Y,Z)
t=base.F32_add(X,aa)
*_f32(a,uint32(c))=base.F32_add(U,t)
*_f32(a,uint32(c+H))=base.F32_sub(U,t)
ab=base.F32_sub(P,Q)
ac=float32(1.4142135)
ad=base.F32_sub(base.F32_mul(base.F32_sub(S,T),ac),s)
ae=base.F32_add(ab,ad)
af=base.F32_sub(W,V)
ag=base.F32_sub(Y,Z)
ah=base.F32_mul(base.F32_add(af,ag),float32(1.847759))
u=base.F32_sub(base.F32_add(ah,base.F32_mul(af,float32(-2.613126))),t)
*_f32(a,uint32(c+E))=base.F32_sub(ae,u)
*_f32(a,uint32(c+G))=base.F32_add(ae,u)
ai=base.F32_sub(ab,ad)
v=base.F32_sub(base.F32_mul(base.F32_sub(aa,X),ac),u)
*_f32(a,uint32(c+F))=base.F32_sub(ai,v)
*_f32(a,uint32(c-p))=base.F32_add(ai,v)
aj=base.F32_sub(R,s)
ak=base.F32_sub(base.F32_add(ah,base.F32_mul(ag,float32(-1.0823922))),v)
*_f32(a,uint32(c+q))=base.F32_add(aj,ak)
al=base.F32_sub(aj,ak)
I=D
goto c
}
func Fn30718(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aa,ab,ac,e,ad,r,ae,af,ag,ah,s,ai,aj,ak,t,n int32
var j,u,al,am,an,ao,f,o,ap,aq,ar,as,v,w,at,au int32
var x,av,y,aw,ax,ay,z,A,k,az,B,C,aA,aB,i,h int32
var p,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,D,b,aN,aO int32
var E,aP,aQ,F,aR,aS,G,aT,aU,H,aV,aW,I,aX,aY,J int32
var aZ,a0,K,a1,a2,L,a3,a4,N,a5,a6,O,a7,a8,P,a9 int32
var ba,Q,bb,bc,R,bd,be,d,c,q,S,bf,bg,T,U,V int32
var l,bh,W,X,bi,bj,bk,Y,bl,bm,Z,bn int32
var g int64
aa=m.G0
ab=m.G4
if aa-ab<65536{goto h
}
ac=m.G0
m.G0=ac-32
e= *_i32(a,uint32(l0)+444)
ad= *_i32(a,uint32(l0)+276)
if ad!=0{goto i
}
j:av= *_i32(a,uint32(e)+28)
if av== -1{goto c
}
y= *_i32(a,uint32(l0)+400)
aw= *_i32(a,uint32(l0)+404)
if aw<y{goto c
}
ax= *_i32(a,uint32(l1))
ay= *_i32(a,uint32(l0)+332)
z= *_i32(a,uint32(ay)+24)
A=e+z<<2+132
k=y
k:az= *_i32(a,uint32(A))
B=3
C=az+k*B
aA=Fn30722(m,l0,C-B)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{goto c
}
i=C-1
h=k
p=k<<2+25722816
l:aC=Fn30722(m,l0,i-1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==0{goto m
}
aF=Fn30722(m,l0,e+196)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn30722(m,l0,i)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{goto n
}
aJ=Fn30722(m,l0,i)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{goto o
}
aL= *_i32(a,uint32(A))
aM=int32(*_u8(a,uint32(l0+z+260)))
if aM<h{goto p
}
D=189
q:b=aL+D
aN=Fn30722(m,l0,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{d=b
c=2
goto b
}
E=b+1
aP=Fn30722(m,l0,E)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{goto r
}
F=b+2
aR=Fn30722(m,l0,F)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR==0{goto s
}
G=b+3
aT=Fn30722(m,l0,G)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{goto t
}
H=b+4
aV=Fn30722(m,l0,H)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{goto u
}
I=b+5
aX=Fn30722(m,l0,I)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{goto v
}
J=b+6
aZ=Fn30722(m,l0,J)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{goto w
}
K=b+7
a1=Fn30722(m,l0,K)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1==0{goto x
}
L=b+8
a3=Fn30722(m,l0,L)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3==0{goto y
}
N=b+9
a5=Fn30722(m,l0,N)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5==0{goto z
}
O=b+10
a7=Fn30722(m,l0,O)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7==0{goto A
}
P=b+11
a9=Fn30722(m,l0,P)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{goto B
}
Q=b+12
bb=Fn30722(m,l0,Q)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb==0{goto C
}
R=b+13
bd=Fn30722(m,l0,R)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd!=0{goto d
}
d=R
c=16384
b:q=int32(uint32(c)>>1)
S=c
D:bf=Fn30722(m,l0,d+14)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf!=0{goto E
}
T=0
F:U=T|S
V=int32(uint32(q)>>1)
if V!=0{q=V
S=U
goto D
}
l=U
e:bh= *_i32(a,uint32(p))
W=1
if aF!=0{goto G
}
X=l+W
H:bi= *_i32(a,uint32(l0)+412)
bj=X<<(uint(bi)%32)
*_u16(a,uint32(ax+bh<<(uint(W)%32)))=uint16(bj)
bk= *_i32(a,uint32(l0)+404)
if h<bk{k=h+1
goto k
}
c:Z=1
I:bn=m.G0
m.G0=bn+32
return Z
h:base.Wasm_trap_unreachable()
for{}
i:r= *_i32(a,uint32(e)+64)
if r!=0{goto J
}
ae= *_i32(a,uint32(l0)+440)
af= *_i32(a,uint32(ae)+8)
ag=m.T0[af].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{goto K
}
L:ak= *_i32(a,uint32(l0)+328)
if 0<ak{goto M
}
N: *_i32(a,uint32(e)+28)= -16
*_i64(a,uint32(e)+20)=0
au= *_i32(a,uint32(l0)+276)
x=au
O: *_i32(a,uint32(e)+64)=x-1
goto j
J:x=r
goto O
a:return 0
K:s= *_i32(a,uint32(l0))
*_i32(a,uint32(s)+20)=24
ai= *_i32(a,uint32(s))
m.T0[ai].(func(*base.Module,int32))(m,l0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto L
M:t=0
n=l0+332
j=e+48
P:u= *_i32(a,uint32(n))
al= *_i32(a,uint32(l0)+220)
if al!=0{goto Q
}
R:ao= *_i32(a,uint32(u)+20)
f= *_i32(a,uint32(e+68+ao<<2))
g=0
*_i64(a,uint32(f)+56)=g
*_i64(a,uint32(f)+48)=g
*_i64(a,uint32(f)+40)=g
*_i64(a,uint32(f)+32)=g
*_i64(a,uint32(f)+24)=g
*_i64(a,uint32(f)+16)=g
*_i64(a,uint32(f)+8)=g
*_i64(a,uint32(f))=g
o=0
*_i32(a,uint32(j))=o
*_i32(a,uint32(j-16))=o
ap= *_i32(a,uint32(l0)+220)
if ap==o{goto f
}
aq= *_i32(a,uint32(l0)+400)
if aq==0{goto g
}
f:ar= *_i32(a,uint32(u)+24)
as= *_i32(a,uint32(e+132+ar<<2))
base.MemoryFill(m,as,int32(0),int32(256))
g:v=4
w=t+1
at= *_i32(a,uint32(l0)+328)
if w<at{t=w
n=n+v
j=j+v
goto P
}
goto N
Q:am= *_i32(a,uint32(l0)+400)
if am!=0{goto f
}
an= *_i32(a,uint32(l0)+408)
if an!=0{goto g
}
goto R
d:Y= *_i32(a,uint32(l0))
*_i32(a,uint32(Y)+20)=126
bl= *_i32(a,uint32(Y)+4)
m.T0[bl].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(e)+28)= -1
Z=1
goto I
m:aE= *_i32(a,uint32(l0)+404)
if h<aE{i=i+3
h=h+1
p=p+4
goto l
}
goto d
n:l=0
goto e
o:l=1
goto e
p:D=217
goto q
r:d=E
c=4
goto b
s:d=F
c=8
goto b
t:d=G
c=16
goto b
u:d=H
c=32
goto b
v:d=I
c=64
goto b
w:d=J
c=128
goto b
x:d=K
c=256
goto b
y:d=L
c=512
goto b
z:d=N
c=1024
goto b
A:d=O
c=2048
goto b
B:d=P
c=4096
goto b
C:d=Q
c=8192
goto b
E:T=q
goto F
G:X=l^ -1
goto H
}
func Fn30794(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,aw,ax,ay,b,az,c,d,k,q,aA,l,y,z,A,B int32
var r,C,j,aB,aC,s,D,E,F,G,H,I,aD,aE,J,t int32
var K,g,aF,L,aG,e,h,N,O,P,Q,aH,aI,aJ,R,aK int32
var aL,S,aM,T,i,n,U,V,W,aN,X,aO,Y,Z,u,aP int32
var aa,aQ,ab,aR,aS,aT,ac,aU,aV,ad,aW,ae,aX,aY,aZ,a0 int32
var af,a1,ag,ah,ai,aj,ak,a2,al,a3,am,o,an,a4,a5,a6 int32
var ao,a7,a8,ap,aq,a9,ar,ba,p,v,bb,as,bc,at,bd,f int32
var au,av,w int64
_=a8
x=0
aw=m.G0
ax=m.G4
if aw-ax<65536{goto f
}
ay=m.G0
b=ay-48
m.G0=b
if l0==0{goto c
}
if l1==0{goto g
}
az=int32(*_u16(a,uint32(l0)))
if az==0{goto h
}
c= *_i32(a,uint32(l1)+20)
d= *_i32(a,uint32(l1)+16)
k= -1
q=x
i:aA= *_i32(a,uint32(l0)+12)
l=int32(*_u16(a,uint32(aA+q<<1)))
if l<=k{goto c
}
y= *_i32(a,uint32(l0)+4)
z=1
A=k+z
B=3
r=y+A<<(uint(B)%32)
au= *_i64(a,uint32(r))
*_i32(a,uint32(b)+32)=base.I32_wrap_i64(au)<<(uint(d)%32)-c
C=base.I32_wrap_i64(int64(uint64(au)>>32))<<(uint(d)%32)-c
*_i32(a,uint32(b)+36)=C
j=y+l<<(uint(B)%32)
aB= *_i32(a,uint32(j))
aC= *_i32(a,uint32(j)+4)
av= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+40)=av
s= *_i32(a,uint32(l0)+8)
D=s+A
E=int32(*_u8(a,uint32(D)))
if E&z==0{goto j
}
t=r
K=D
g=j
k:aF= *_i32(a,uint32(l1))
L=m.T0[aF].(func(*base.Module,int32,int32)int32)(m,b+32,l2)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
if L!=0{f=L
goto a
}
if uint32(t)<uint32(g){goto l
}
m:bb= *_i32(a,uint32(l1)+4)
as=m.T0[bb].(func(*base.Module,int32,int32)int32)(m,b+32,l2)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
if as!=0{f=as
goto a
}
e:at=q+1
bd=int32(*_u16(a,uint32(l0)))
if uint32(at)<uint32(bd){k=l
q=at
goto i
}
f=0
a:m.G0=b+48
return f
f:base.Wasm_trap_unreachable()
for{}
c:f=20
goto a
g:f=6
goto a
h:f=x
goto a
j:F=aC<<(uint(d)%32)-c
G=aB<<(uint(d)%32)-c
H=int32(*_u8(a,uint32(s+l)))
if H&1!=0{goto n
}
if(E^H)&2!=0{goto c
}
I=2
aD=base.I32_div_s(F+C,I)
*_i32(a,uint32(b)+36)=aD
aE=base.I32_div_s(G+base.I32_wrap_i64(av),I)
*_i32(a,uint32(b)+32)=aE
J=j
o:t=r-8
K=k+s
g=J
goto k
n: *_i32(a,uint32(b)+36)=F
*_i32(a,uint32(b)+32)=G
J=j-8
goto o
b:return 0
l:e=t
h=K
p:N=e+8
O=1
P=int32(*_u8(a,uint32(h)+1))
if P&O!=0{goto q
}
Q=P&2
r:switch Q{case 0:goto s
case 1:goto t
default:}
ae=e+16
if uint32(g)<uint32(ae){goto c
}
aX=int32(*_u8(a,uint32(h)+2))
if aX&3!=2{goto c
}
aY= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+24)=aY<<(uint(d)%32)-c
aZ= *_i32(a,uint32(e)+12)
*_i32(a,uint32(b)+28)=aZ<<(uint(d)%32)-c
a0= *_i32(a,uint32(e)+16)
af=a0<<(uint(d)%32)-c
*_i32(a,uint32(b)+16)=af
a1= *_i32(a,uint32(e)+20)
ag=a1<<(uint(d)%32)-c
*_i32(a,uint32(b)+20)=ag
ah=e+24
if uint32(ah)<=uint32(g){goto u
}
a9= *_i32(a,uint32(l1)+12)
ar=m.T0[a9].(func(*base.Module,int32,int32,int32,int32)int32)(m,b+24,b+16,b+32,l2)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
if ar==0{goto e
}
f=ar
goto a
d:if uint32(p)<uint32(g){e=p
h=v
goto p
}
goto m
s:aL= *_i32(a,uint32(e)+8)
S=aL<<(uint(d)%32)-c
*_i32(a,uint32(b)+40)=S
aM= *_i32(a,uint32(e)+12)
T=aM<<(uint(d)%32)-c
*_i32(a,uint32(b)+44)=T
if uint32(N)<uint32(g){goto v
}
w:aV= *_i32(a,uint32(l1)+8)
ad=m.T0[aV].(func(*base.Module,int32,int32,int32)int32)(m,b+40,b+32,l2)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
if ad==0{goto e
}
f=ad
goto a
t:aH= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+24)=aH<<(uint(d)%32)-c
aI= *_i32(a,uint32(e)+12)
*_i32(a,uint32(b)+28)=aI<<(uint(d)%32)-c
aJ= *_i32(a,uint32(l1)+4)
R=m.T0[aJ].(func(*base.Module,int32,int32)int32)(m,b+24,l2)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if R!=0{f=R
goto a
}
p=N
v=h+1
goto d
q:Q=O
goto r
v:i=e+16
n=h+2
U=S
V=T
x:W=int32(*_u8(a,uint32(n)))
aN= *_i32(a,uint32(i))
X=aN<<(uint(d)%32)-c
*_i32(a,uint32(b)+24)=X
aO= *_i32(a,uint32(i+4))
Y=aO<<(uint(d)%32)-c
*_i32(a,uint32(b)+28)=Y
Z=1
if W&Z!=0{goto y
}
u=W&2
z:if u!=0{goto A
}
ab=2
aR=base.I32_div_s(Y+V,ab)
*_i32(a,uint32(b)+20)=aR
aS=base.I32_div_s(X+U,ab)
*_i32(a,uint32(b)+16)=aS
aT= *_i32(a,uint32(l1)+8)
ac=m.T0[aT].(func(*base.Module,int32,int32,int32)int32)(m,b+40,b+16,l2)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
if ac!=0{f=ac
goto a
}
w= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+40)=w
if uint32(i)<uint32(g){i=i+8
n=n+1
U=base.I32_wrap_i64(w)
V=base.I32_wrap_i64(int64(uint64(w)>>32))
goto x
}
goto w
y:u=Z
goto z
A:if u!=1{goto c
}
aP= *_i32(a,uint32(l1)+8)
aa=m.T0[aP].(func(*base.Module,int32,int32,int32)int32)(m,b+40,b+24,l2)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
if aa==0{p=i
v=n
goto d
}
f=aa
goto a
u:ai=3
aj=h+ai
ak=int32(*_u8(a,uint32(aj)))
a2= *_i32(a,uint32(e)+24)
al=a2<<(uint(d)%32)-c
*_i32(a,uint32(b)+8)=al
a3= *_i32(a,uint32(e)+28)
am=a3<<(uint(d)%32)-c
*_i32(a,uint32(b)+12)=am
o=ak&ai
if o==2{goto B
}
if ak&1==0{goto c
}
C:a6= *_i32(a,uint32(l1)+12)
ao=m.T0[a6].(func(*base.Module,int32,int32,int32,int32)int32)(m,b+24,b+16,b+8,l2)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
if ao!=0{f=ao
goto a
}
a8=base.B2i32(o==2)
if o==2{goto D
}
ap=ah
E:if o==2{goto F
}
aq=aj
G:p=ap
v=aq
goto d
B:an=2
a4=base.I32_div_s(ag+am,an)
*_i32(a,uint32(b)+12)=a4
a5=base.I32_div_s(af+al,an)
*_i32(a,uint32(b)+8)=a5
goto C
D:ap=ae
goto E
F:aq=h+2
goto G
}
func Fn31588(m*base.Module,l0 int32)int32{a:=m.M
var c,e,aP,k,T,U,l,n,V,W,o,p,X,Y,q,r int32
var Z,aa,s,ab,ac,ad,ae,af,t,u,ag,ah,v,w,ai,aj int32
var x,y,ak,al,z,am,an,A,ao,ap,B,aq,C,ar,as,D int32
var f,E,at,d,F,au,av,aQ,G,H,aw,ax,aR,aS,ay,I int32
var g,az,aA,aT,J,K,aB,h,aC,L,aD,N,aE,aF,O,aG int32
var i,aH,aU,aV,aI,aJ,aK,aL,P,Q,aM,j,aN,R,aW,aX int32
var aY,b,aO,S int32
_=aT
c=int32(*_i8(a,uint32(l0)))
if c!=117{goto b
}
e=int32(*_u8(a,uint32(l0)+1))
if e!=110{goto a
}
aP=int32(*_u8(a,uint32(l0)+2))
if aP!=105{goto a
}
k=int32(*_u8(a,uint32(l0)+3))
if uint32((k-71)&255)<250{goto h
}
T=k-55
i:U=k-48
if 9<uint32(U){goto j
}
l=U
k:if 15<uint32(l){goto a
}
n=int32(*_u8(a,uint32(l0)+4))
if uint32((n-71)&255)<250{goto l
}
V=n-55
m:W=n-48
if 9<uint32(W){goto n
}
o=W
o:if 15<uint32(o){goto a
}
p=int32(*_u8(a,uint32(l0)+5))
if uint32((p-71)&255)<250{goto p
}
X=p-55
q:Y=p-48
if 9<uint32(Y){goto r
}
q=Y
s:if 15<uint32(q){goto a
}
r=int32(*_u8(a,uint32(l0)+6))
if uint32((r-71)&255)<250{goto t
}
Z=r-55
u:aa=r-48
if 9<uint32(aa){goto v
}
s=aa
w:if 15<uint32(s){goto a
}
ab=4
ac=s|(q|(l<<8|o<<(uint(ab)%32)))<<(uint(ab)%32)
ad=int32(*_u8(a,uint32(l0+7)))
if ad==0{S=ac
goto d
}
if ad!=46{goto a
}
return ac| -2147483648
x:return f| -2147483648
d:return S
b:d=0
F=c
y:au=F&255
if au==0{goto e
}
if au==46{goto e
}
av=1
aQ=int32(*_u8(a,uint32(l0+d+av)))
d=d+av
F=aQ
goto y
a:if uint32((e-71)&255)<250{goto z
}
ae=e-55
A:af=e-48
if 9<uint32(af){goto B
}
t=af
C:if 15<uint32(t){goto b
}
u=int32(*_u8(a,uint32(l0)+2))
if uint32((u-71)&255)<250{goto D
}
ag=u-55
E:ah=u-48
if 9<uint32(ah){goto F
}
v=ah
G:if 15<uint32(v){goto b
}
w=int32(*_u8(a,uint32(l0)+3))
if uint32((w-71)&255)<250{goto H
}
ai=w-55
I:aj=w-48
if 9<uint32(aj){goto J
}
x=aj
K:if 15<uint32(x){goto b
}
y=int32(*_u8(a,uint32(l0)+4))
if uint32((y-71)&255)<250{goto L
}
ak=y-55
M:al=y-48
if 9<uint32(al){goto N
}
z=al
O:if 15<uint32(z){goto b
}
am=4
an=z|(x|(t<<8|v<<(uint(am)%32)))<<(uint(am)%32)
A=int32(*_u8(a,uint32(l0)+5))
if uint32((A-71)&255)<250{goto P
}
ao=A-55
Q:ap=A-48
if 9<uint32(ap){goto R
}
B=ap
S:if 15<uint32(B){f=an
E=l0+5
goto f
}
aq=B|an<<4
C=int32(*_u8(a,uint32(l0)+6))
if uint32((C-71)&255)<250{goto T
}
ar=C-55
U:as=C-48
if 9<uint32(as){goto V
}
D=as
W:if 15<uint32(D){f=aq
E=l0+6
goto f
}
f=D|aq<<4
E=l0+7
f:at=int32(*_u8(a,uint32(E)))
if at==0{S=f
goto d
}
if at==46{goto x
}
goto b
h:T=16
goto i
j:l=T
goto k
l:V=16
goto m
n:o=V
goto o
p:X=16
goto q
r:q=X
goto s
t:Z=16
goto u
v:s=Z
goto w
z:ae=16
goto A
B:t=ae
goto C
D:ag=16
goto E
F:v=ag
goto G
H:ai=16
goto I
J:x=ai
goto K
L:ak=16
goto M
N:z=ak
goto O
P:ao=16
goto Q
R:B=ao
goto S
T:ar=16
goto U
V:D=ar
goto W
X:if d==0{goto Y
}
G=52
H=0
Z:aw=G+H
ax=aw& -2
aR=int32(*_u8(a,uint32(ax)+uint32(_consts[119])))
aS=int32(*_u8(a,uint32(ax)+uint32(_consts[120])))
ay=aR<<8|aS
I=int32(*_u8(a,uint32(ay)+uint32(_consts[121])))
g=I&127
if g==c{goto aa
}
az=1
aA=int32(uint32(aw)>>(uint(az)%32))
aT=base.B2i32(g<c)
if g<c{goto ab
}
J=H
ac:if g<c{goto ad
}
K=aA
ae:if J<K{G=K
H=J
goto Z
}
b=0
c:if F&255==46{goto af
}
aO=b
ag:S=aO
goto d
e:goto X
Y:return 0
aa:aB=ay+25772800
if d!=1{goto ah
}
j=aB
aN=I
ai:R=0
if base.I32_extend8_s(aN)<R{b=R
goto c
}
aW=int32(*_i8(a,uint32(j)+1))
if 0<=aW{b=R
goto c
}
aX=int32(*_u8(a,uint32(j)+3))
aY=int32(*_u8(a,uint32(j)+2))
b=aX|aY<<8
goto c
ab:J=aA+az
goto ac
ad:K=G
goto ae
ah:h=aB
aC=I
L=l0+1
aj:aD=int32(*_u8(a,uint32(h)+1))
N=aD&127
aE=int32(*_u8(a,uint32(L)))
aF=base.I32_extend8_s(aD)
if base.I32_extend8_s(aC)<0{goto ak
}
O=0
if N==O{b=O
goto c
}
if 0<=aF{goto al
}
aG=4
am:i=h+aG
aH=N+1
an:aU=int32(*_u8(a,uint32(i+1)))
aV=int32(*_u8(a,uint32(i)))
aI=aU|aV<<8
aJ=int32(*_u8(a,uint32(aI)+uint32(_consts[121])))
if aJ&127==aE&255{goto ao
}
aK=1
aL=aH-aK
if aK<aL{i=i+2
aH=aL
goto an
}
b=O
goto c
ap:j=P
aN=Q
goto ai
g:aM=L+1
if l0+d!=aM{h=P
aC=Q
L=aM
goto aj
}
goto ap
aq:b=0
goto c
ak:if aE&255!=N{goto aq
}
P=h+1
Q=aF
goto g
al:aG=2
goto am
ao:P=aI+25772800
Q=aJ
goto g
af:aO=b| -2147483648
goto ag
}
func Fn33451(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var A,j,B,C,k,D,E,o,F,G,f,H,e,p,h,I int32
var g,q,r,i,J,s,t,u,b,c,d,v,w,l,n,K int32
var L,x,y,z,N,O int32
_,_=K,N
A=m.G0
j=A+ -64
m.G0=j
B= *_i32(a,uint32(l4))
if B<=0{goto d
}
e:m.G0=j- -64
return
d:C= *_i32(a,uint32(l3))
k=Fn35512(m,j,C,-1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l2)+4)
o=Fn35250(m,E,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if o!=0{goto f
}
*_i32(a,uint32(l4))=2
*_i32(a,uint32(l1))=0
b:N=Fn35521(m,k)
a=m.M
O=m.ExcPending
if O==0{goto e
}
a:return
g: *_i32(a,uint32(l4))=7
*_i32(a,uint32(l0))=0
goto b
f:G= *_i32(a,uint32(l2)+60)
f=Fn35250(m,G,k)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=f+1
*_i32(a,uint32(l1))=e
if 67108863<uint32(e){goto h
}
p=e<<6|4
i:h=Fn34278(m,p)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if h==0{goto g
}
*_i32(a,uint32(h))=e
g=h+4
if e==0{goto j
}
q=(f+1)&7
if q!=0{goto k
}
u=g
l:if 7<=uint32(f&67108863){goto m
}
c: *_i32(a,uint32(l0))=g
if f<=0{goto b
}
w=f+1
l=o
n=h+68
n:K=Fn35527(m,n,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
x= -64
y=1
z=w-y
if uint32(y)<uint32(z){w=z
l=l-x
n=n-x
goto n
}
goto b
h:p= -1
goto i
j: *_i32(a,uint32(l0))=g
goto b
k:r=q
i=g
o:J=2
*_u16(a,uint32(i+4))=uint16(J)
*_i32(a,uint32(i))=26254004
s=i- -64
t=r-1
if t!=0{r=t
i=s
goto o
}
u=s
goto l
m:b=u
p:c=2
*_u16(a,uint32(b+452))=uint16(c)
d=26254004
*_i32(a,uint32(b+448))=d
*_u16(a,uint32(b+388))=uint16(c)
*_i32(a,uint32(b+384))=d
*_u16(a,uint32(b+324))=uint16(c)
*_i32(a,uint32(b+320))=d
*_u16(a,uint32(b+260))=uint16(c)
*_i32(a,uint32(b+256))=d
*_u16(a,uint32(b+196))=uint16(c)
*_i32(a,uint32(b+192))=d
*_u16(a,uint32(b+132))=uint16(c)
*_i32(a,uint32(b+128))=d
*_u16(a,uint32(b+68))=uint16(c)
*_i32(a,uint32(b- -64))=d
*_u16(a,uint32(b+4))=uint16(c)
*_i32(a,uint32(b))=d
v=b+512
if v!=g+e<<6{b=v
goto p
}
goto c
goto c
}
func Fn35198(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,aZ,a0,a1,b,a2,a3,X,a4,a5,g,h,Y,Z,aa,ab int32
var ac,ad,o,ae,y,a6,z,af,ag,p,A,B,a7,C,D,ah int32
var a8,ai,aj,E,ak,al,am,an,a9,ba,bb,bc,ao,bd,q,be int32
var ap,bf,aq,ar,as,bg,F,G,at,au,r,bh,bi,bj,bk,av int32
var bl,H,I,aw,bm,s,ax,J,ay,bn,i,az,aA,aB,aC,K int32
var bo,bp,bq,br,n,bs,aD,bt,L,N,O,d,bu,bv,bw,bx int32
var by,bz,bA,P,Q,aE,R,aF,aG,aH,aI,bB,S,bC,T,bD int32
var aJ,j,U,aK,t,e,bE,bF,k,aL,aM,bG,aN,aO,bH,aP int32
var bI,bJ,aQ,bK,bL,bM,bN,aR,u,V,aS,aT,W,v,aU,bO int32
var f,aV,aW,aX,aY,l,bP,bQ,bR,w,bS,bT,bU,x int32
var bV int64
c=0
aZ=m.G0
a0=m.G4
if aZ-a0<65536{goto r
}
a1=m.G0
b=a1-192
m.G0=b
a2= *_i32(a,uint32(l3))
if 0<a2{x=c
goto e
}
if 0<=l2{goto s
}
t: *_i32(a,uint32(l3))=1
x=c
e:m.G0=b+192
return x
r:base.Wasm_trap_unreachable()
for{}
k: *_i32(a,uint32(b)+128)=8
*_i32(a,uint32(b)+124)=8420285
bV= *_i64(a,uint32(b)+124)
*_i64(a,uint32(b))=bV
*_i32(a,uint32(b)+188)=0
Fn35300(m,b+132,l0,b,b+188)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
X= *_i32(a,uint32(b)+184)
*_i32(a,uint32(b)+120)=X
a4= *_i32(a,uint32(b)+188)
if 0<a4{goto f
}
if X!=3{goto f
}
a5= *_i32(a,uint32(b)+132)
g=a5
h=3
l:if h<0{goto u
}
if h==0{af=1
goto v
}
Z=1
aa=h-Z
ab=int32(*_u8(a,uint32(g)))
ac=g+Z
if ab==0{g=ac
h=aa
goto l
}
ad=ac
o=ab
ae=aa
w:y=0
if base.I32_extend8_s(o)<y{z=y
goto m
}
a6= *_i32(a,uint32(int32(uint32(o)>>3)&28)+uint32(_consts[122]))
if int32(uint32(a6)>>(uint(o)%32))&1!=0{g=ad
h=ae
goto l
}
z=y
m:af=z
v:if af==0{goto f
}
if 4<=uint32(l2){goto x
}
y:E=3
if l3==0{goto g
}
ak= *_i32(a,uint32(l3))
if 0<ak{goto g
}
if E<l2{goto z
}
if l2==E{goto A
}
am=15
B:an=am
C: *_i32(a,uint32(l3))=an
g:w=E
n:bS=int32(*_u8(a,uint32(b)+140))
if bS==0{x=w
goto e
}
bT= *_i32(a,uint32(b)+132)
Fn34280(m,bT)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
x=w
goto e
s:if l1!=0{goto k
}
if l2==0{goto k
}
goto t
a:return 0
f:Fn34446(m,b- -64,l0,0,l3)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(l3))
if 0<ba{l=c
goto b
}
bb= *_i32(a,uint32(b)+64)
Fn35368(m,28251172)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
ao= *(*int32)(unsafe.Add(a,_consts[123]))
Fn34999(m,13,22834)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if ao!=0{goto D
}
E:bf= *(*int32)(unsafe.Add(a,_consts[124]))
Fn37808(m,bf)
a=m.M
aq= *_i32(a,uint32(b)+64)
ar=95
as=Fn37989(m,aq,ar)
a=m.M
bg=int32(*_u8(a,uint32(as)))
if bg==ar{goto F
}
F=0
G:if F!=0{goto H
}
I:bk= *_i32(a,uint32(b)+116)
if bk!=0{goto J
}
av=2
*_i32(a,uint32(b)+188)=av
aL=av
aM=c
K:bG= *_i32(a,uint32(b)+64)
aN=95
aO=Fn37989(m,bG,aN)
a=m.M
bH=int32(*_u8(a,uint32(aO)))
if bH==aN{goto L
}
aP=0
M:if aP==0{u=aL
V=aM
goto h
}
Fn35311(m,b+8,l0,l3)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
*_i32(a,uint32(l3))= -128
bJ= *_i32(a,uint32(b)+8)
aQ=Fn35198(m,bJ,l1,l2,l3)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL=int32(*_u8(a,uint32(b)+16))
if bL==0{l=aQ
goto b
}
bM= *_i32(a,uint32(b)+8)
Fn34280(m,bM)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
l=aQ
b:bP=int32(*_u8(a,uint32(b)+72))
if bP==0{w=l
goto n
}
bQ= *_i32(a,uint32(b)+64)
Fn34280(m,bQ)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
w=l
goto n
u:Y=int32(*_u8(a,uint32(g)))
if Y==0{z=1
goto m
}
ad=g+1
o=Y
ae=h
goto w
x:ag= *_i32(a,uint32(b)+132)
if ag!=0{goto N
}
O:a7= *_i32(a,uint32(b)+132)
C=a7
D=l1
ah=3
P:a8=int32(*_u8(a,uint32(C)))
*_u16(a,uint32(D))=uint16(a8)
ai=1
aj=ah-ai
if aj!=0{C=C+ai
D=D+2
ah=aj
goto P
}
goto y
N:p=ag
Q:A=int32(*_u8(a,uint32(p)))
if uint32((A-97)&255)<26{goto R
}
B=A
S: *_u8(a,uint32(p))=uint8(B)
if B&255!=0{p=p+1
goto Q
}
goto O
R:B=A-32
goto S
z:al=0
*_u16(a,uint32(l1+6))=uint16(al)
if ak== -124{an=al
goto C
}
goto g
A:am= -124
goto B
o:W= *_i32(a,uint32(b)+120)
if 0<aS{f=W
goto p
}
if l2<=W{f=W
goto p
}
v=0
T:aU=int32(*_u16(a,uint32(aT+v)))
*_u16(a,uint32(l1+v))=uint16(aU)
if aU!=0{v=v+2
goto T
}
bO= *_i32(a,uint32(b)+120)
f=bO
p:if l3==0{goto c
}
if f<0{goto c
}
aV= *_i32(a,uint32(l3))
if 0<aV{goto c
}
if f<l2{goto U
}
if l2==f{goto V
}
aX=15
W:aY=aX
X: *_i32(a,uint32(l3))=aY
c:l=f
goto b
h: *_i32(a,uint32(l3))=u
aS=u
aT=V
goto o
Y:if k!=0{u=k
V=e
goto h
}
aR= *_i32(a,uint32(l3))
if aR!=0{aS=aR
aT=e
goto o
}
u=k
V=e
goto h
J: *_i32(a,uint32(b)+188)=0
K=Fn35679(m,8636814,26244272,b+188)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=Fn35666(m,K,26244289,K,b+188)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(b)+64)
n=Fn35666(m,K,br,bp,b+188)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
aD= *_i32(a,uint32(b)+188)
if 0<aD{t=aD
e=c
goto i
}
if n==0{goto Z
}
bt= *_i32(a,uint32(n)+108)
L=bt
aa:if L<=0{j=c
goto j
}
N=0
O=c
ab:d=Fn35653(m,n,N,0,b+188)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(b)+188)
*_i32(a,uint32(b)+8)=bv
bw=Fn35668(m,d,8676696,0,b+8)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(b)+8)
if 0<by{goto ac
}
P=bw
Q=26244092
ad:aE=int32(*_u16(a,uint32(Q)))
R=int32(*_u16(a,uint32(P)))
if R==0{goto ae
}
aF=2
if aE==R{P=P+aF
Q=Q+aF
goto ad
}
ae:aG=R-aE
if O!=0{goto af
}
aH=1
ag:if aH==0{T=O
goto q
}
aI=Fn35668(m,d,9021539,b+120,b+188)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if aG==0{T=aI
goto q
}
S=aI
ah:if d==0{j=S
goto j
}
Fn35641(m,d)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
j=S
j:U= *_i32(a,uint32(b)+188)
if 0<U{t=U
e=j
goto i
}
if j!=0{t=U
e=j
goto i
}
aK=2
*_i32(a,uint32(b)+188)=aK
t=aK
e=0
i:if n!=0{goto ai
}
k=t
aj:if k<=0{goto Y
}
aL=k
aM=e
goto K
ak:bl= *(*int32)(unsafe.Add(a,_consts[124]))
Fn37808(m,bl)
a=m.M
H=q+4
I=0
al:aw=I+2
bm=int32(*_u16(a,uint32(H+I)))
if bm!=0{I=aw
goto al
}
if(aw-2)>>1<l2{goto am
}
an:J=0
ao:ay=J+2
bn=int32(*_u16(a,uint32(H+J)))
if bn!=0{J=ay
goto ao
}
i=(ay-2)>>1
*_i32(a,uint32(b)+120)=i
if l3==0{goto d
}
if i<0{goto d
}
az= *_i32(a,uint32(l3))
if 0<az{goto d
}
if i<l2{goto ap
}
if l2==i{goto aq
}
aB=15
ar:aC=aB
as: *_i32(a,uint32(l3))=aC
d:l=i
goto b
D:q=ao
at:be=Fn37990(m,bb,q+12)
a=m.M
if be==0{goto ak
}
ap= *_i32(a,uint32(q))
if ap!=0{q=ap
goto at
}
goto E
F:F=as
goto G
H:G=b- -64
at=F-aq
au=0
if au<at{goto au
}
r=au
av:bh= *_i32(a,uint32(G)+52)
if r<bh{goto aw
}
ax:goto I
au:r=at
goto av
aw: *_i32(a,uint32(G)+52)=r
bi= *_i32(a,uint32(G))
bj=0
*_u8(a,uint32(bi+r))=uint8(bj)
goto ax
am:s=0
ay:ax=int32(*_u16(a,uint32(H+s)))
*_u16(a,uint32(l1+s))=uint16(ax)
if ax!=0{s=s+2
goto ay
}
goto an
ap:aA=0
*_u16(a,uint32(l1+i<<1))=uint16(aA)
if az== -124{aC=aA
goto as
}
goto d
aq:aB= -124
goto ar
Z:L=0
goto aa
az:j=T
goto j
q:if d!=0{goto aA
}
aB:aJ=N+1
if L!=aJ{N=aJ
O=T
goto ab
}
goto az
ac:bz=Fn35668(m,d,9021539,b+120,b+188)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
S=bz
goto ah
af:aH=aG
goto ag
aA:Fn35641(m,d)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto aB
ai:Fn35641(m,n)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(b)+188)
k=bF
goto aj
L:aP=aO
goto M
U:aW=0
*_u16(a,uint32(l1+f<<1))=uint16(aW)
if aV== -124{aY=aW
goto X
}
goto c
V:aX= -124
goto W
}
func Fn37054(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var w,az,c,d,aA,b,h,e,U,x,n,aB,y,aC,aD,V int32
var W,aE,aF,aG,X,Y,aH,aI,aJ,Z,aa,aK,aL,aM,H,I int32
var z,J,ab,aN,aO,aP,K,ac,o,ad,ae,A,p,aQ,B,aR int32
var aS,af,ag,aT,aU,aV,ah,ai,aW,aX,aY,aj,ak,aZ,a0,a1 int32
var L,N,C,O,al,a2,a3,a4,P,am,an,a5,q,i,a6,D int32
var a7,a8,a9,ao,ba,r,j,bb,E,bc,bd,be,ap,bf,aq,Q int32
var s,ar,as,R,at,bg,t,au,bh,u,k,bi,F,bj,bk,bl int32
var av,S,aw,T,ax,bm,v,l,bn,G,bo,bp,bq,ay int32
var br,bs,bt,bu,bv,bw,bx,by,f,bz,bA,bB,bC,g,bD,bE int64
var bF,bG int64
w=0
az=m.G0
c=az-496
m.G0=c
d=c+288
aA=m.G0
b=aA-96
m.G0=b
if 65<=uint32(l1){goto d
}
if l0!=0{h=l0
e=l1
goto a
}
if l1!=0{goto e
}
h=l0
e=l1
a: *_i64(a,uint32(c+320))=0
bv= *(*int64)(unsafe.Add(a,_consts[125]))
*_i64(a,uint32(d))=bv
bw= *(*int64)(unsafe.Add(a,_consts[126]))
*_i64(a,uint32(d)+8)=bw
bx= *(*int64)(unsafe.Add(a,_consts[127]))
*_i64(a,uint32(d)+16)=bx
by= *(*int64)(unsafe.Add(a,_consts[128]))
*_i64(a,uint32(d)+24)=by
f=3906369333256140342
*_i64(a,uint32(b)+88)=f
*_i64(a,uint32(b)+80)=f
*_i64(a,uint32(b)+72)=f
*_i64(a,uint32(b)+64)=f
*_i64(a,uint32(b)+56)=f
*_i64(a,uint32(b)+48)=f
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
if e==0{goto b
}
U=e&3
if 4<=uint32(e){goto f
}
I=w
g:z=b+32+I
J=h+I
ab=U
h:aN=int32(*_u8(a,uint32(z)))
aO=int32(*_u8(a,uint32(J)))
aP=aN^aO
*_u8(a,uint32(z))=uint8(aP)
K=1
ac=ab-K
if ac!=0{z=z+K
J=J+K
ab=ac
goto h
}
b:Fn37051(m,d,b+32,64)
a=m.M
o=c+392
*_i64(a,uint32(c+424))=0
bz= *(*int64)(unsafe.Add(a,_consts[125]))
*_i64(a,uint32(o))=bz
bA= *(*int64)(unsafe.Add(a,_consts[126]))
*_i64(a,uint32(o)+8)=bA
bB= *(*int64)(unsafe.Add(a,_consts[127]))
*_i64(a,uint32(o)+16)=bB
bC= *(*int64)(unsafe.Add(a,_consts[128]))
*_i64(a,uint32(o)+24)=bC
g=6655295901103053916
*_i64(a,uint32(b)+88)=g
*_i64(a,uint32(b)+80)=g
*_i64(a,uint32(b)+72)=g
*_i64(a,uint32(b)+64)=g
*_i64(a,uint32(b)+56)=g
*_i64(a,uint32(b)+48)=g
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
if e==0{goto c
}
ad=e&3
ae=0
if 4<=uint32(e){goto i
}
N=ae
j:C=b+32+N
O=h+N
al=ad
k:a2=int32(*_u8(a,uint32(C)))
a3=int32(*_u8(a,uint32(O)))
a4=a2^a3
*_u8(a,uint32(C))=uint8(a4)
P=1
am=al-P
if am!=0{C=C+P
O=O+P
al=am
goto k
}
c:an=b+32
Fn37051(m,o,an,64)
a=m.M
a5=m.G0
q=a5-16
*_i32(a,uint32(q)+12)=an
i=0
l:a6= *_i32(a,uint32(q)+12)
D=0
*_u8(a,uint32(a6+i))=uint8(D)
a7= *_i32(a,uint32(q)+12)
*_u8(a,uint32(a7+i+1))=uint8(D)
a8= *_i32(a,uint32(q)+12)
*_u8(a,uint32(a8+i+2))=uint8(D)
a9= *_i32(a,uint32(q)+12)
*_u8(a,uint32(a9+i+3))=uint8(D)
ao=i+4
if 64!=ao{i=ao
goto l
}
ba=m.G0
r=ba-16
*_i32(a,uint32(r)+12)=b
j=0
m:bb= *_i32(a,uint32(r)+12)
E=0
*_u8(a,uint32(bb+j))=uint8(E)
bc= *_i32(a,uint32(r)+12)
*_u8(a,uint32(bc+j+1))=uint8(E)
bd= *_i32(a,uint32(r)+12)
*_u8(a,uint32(bd+j+2))=uint8(E)
be= *_i32(a,uint32(r)+12)
*_u8(a,uint32(be+j+3))=uint8(E)
ap=j+4
if 32!=ap{j=ap
goto m
}
m.G0=b+96
Fn37051(m,c+288,l2,base.I64_extend_i32_u(l3))
a=m.M
if l5!=0{goto n
}
o:bm=m.G0
v=bm-16
*_i32(a,uint32(v)+12)=c+288
l=0
p:bn= *_i32(a,uint32(v)+12)
G=0
*_u8(a,uint32(bn+l))=uint8(G)
bo= *_i32(a,uint32(v)+12)
*_u8(a,uint32(bo+l+1))=uint8(G)
bp= *_i32(a,uint32(v)+12)
*_u8(a,uint32(bp+l+2))=uint8(G)
bq= *_i32(a,uint32(v)+12)
*_u8(a,uint32(bq+l+3))=uint8(G)
ay=l+4
if 208!=ay{l=ay
goto p
}
m.G0=c+496
return
e:Fn37036(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto q
}
base.Wasm_trap_unreachable()
for{}
d: *_i64(a,uint32(c+320))=0
br= *(*int64)(unsafe.Add(a,_consts[125]))
*_i64(a,uint32(d))=br
bs= *(*int64)(unsafe.Add(a,_consts[126]))
*_i64(a,uint32(d)+8)=bs
bt= *(*int64)(unsafe.Add(a,_consts[127]))
*_i64(a,uint32(d)+16)=bt
bu= *(*int64)(unsafe.Add(a,_consts[128]))
*_i64(a,uint32(d)+24)=bu
Fn37051(m,d,l0,base.I64_extend_i32_u(l1))
a=m.M
Fn37053(m,d,b)
a=m.M
h=b
e=32
goto a
f:x=w
r:n=b+32+x
aB=int32(*_u8(a,uint32(n)))
y=h+x
aC=int32(*_u8(a,uint32(y)))
aD=aB^aC
*_u8(a,uint32(n))=uint8(aD)
V=1
W=n+V
aE=int32(*_u8(a,uint32(W)))
aF=int32(*_u8(a,uint32(y+V)))
aG=aE^aF
*_u8(a,uint32(W))=uint8(aG)
X=2
Y=n+X
aH=int32(*_u8(a,uint32(Y)))
aI=int32(*_u8(a,uint32(y+X)))
aJ=aH^aI
*_u8(a,uint32(Y))=uint8(aJ)
Z=3
aa=n+Z
aK=int32(*_u8(a,uint32(aa)))
aL=int32(*_u8(a,uint32(y+Z)))
aM=aK^aL
*_u8(a,uint32(aa))=uint8(aM)
H=x+4
if e&124!=H{x=H
goto r
}
if U==0{goto b
}
I=H
goto g
i:A=ae
s:p=b+32+A
aQ=int32(*_u8(a,uint32(p)))
B=h+A
aR=int32(*_u8(a,uint32(B)))
aS=aQ^aR
*_u8(a,uint32(p))=uint8(aS)
af=1
ag=p+af
aT=int32(*_u8(a,uint32(ag)))
aU=int32(*_u8(a,uint32(B+af)))
aV=aT^aU
*_u8(a,uint32(ag))=uint8(aV)
ah=2
ai=p+ah
aW=int32(*_u8(a,uint32(ai)))
aX=int32(*_u8(a,uint32(B+ah)))
aY=aW^aX
*_u8(a,uint32(ai))=uint8(aY)
aj=3
ak=p+aj
aZ=int32(*_u8(a,uint32(ak)))
a0=int32(*_u8(a,uint32(B+aj)))
a1=aZ^a0
*_u8(a,uint32(ak))=uint8(a1)
L=A+4
if e&124!=L{A=L
goto s
}
if ad==0{goto c
}
N=L
goto j
q:return
n:aq=w
Q=w
t:s=aq+1
ar=16
as=8
*_i32(a,uint32(c)+76)=int32(uint32((s^base.I32_rotr(s,ar))&-16711936)>>(uint(as)%32))^base.I32_rotr(s,as)
R=c+80
base.MemoryCopy(m,R,c+288,int32(208))
Fn37051(m,R,c+76,4)
a=m.M
at=32
bg=m.G0
t=bg-at
m.G0=t
Fn37053(m,R,t)
a=m.M
au=c+184
Fn37051(m,au,t,32)
a=m.M
Fn37053(m,au,c+at)
a=m.M
bh=m.G0
u=bh-ar
*_i32(a,uint32(u)+12)=t
k=0
u:bi= *_i32(a,uint32(u)+12)
F=0
*_u8(a,uint32(bi+k))=uint8(F)
bj= *_i32(a,uint32(u)+12)
*_u8(a,uint32(bj+k+1))=uint8(F)
bk= *_i32(a,uint32(u)+12)
*_u8(a,uint32(bk+k+2))=uint8(F)
bl= *_i32(a,uint32(u)+12)
*_u8(a,uint32(bl+k+3))=uint8(F)
av=k+4
if 32!=av{k=av
goto u
}
S=32
m.G0=t+S
bD= *_i64(a,uint32(c)+56)
*_i64(a,uint32(c)+24)=bD
bE= *_i64(a,uint32(c)+48)
*_i64(a,uint32(c)+16)=bE
bF= *_i64(a,uint32(c)+40)
*_i64(a,uint32(c)+8)=bF
bG= *_i64(a,uint32(c)+32)
*_i64(a,uint32(c))=bG
aw=l5-Q
if uint32(S)<=uint32(aw){goto v
}
T=aw
w:if T!=0{goto x
}
y:ax=s<<5
if uint32(ax)<uint32(l5){aq=s
Q=ax
goto t
}
goto o
v:T=S
goto w
x:base.MemoryCopy(m,l4+Q,c,T)
goto y
}
func Fn37063(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var cl,f,R,aW,aX,S,cm,g,b,cn,co,aY,r,d,cp,aZ int32
var T,a0,af,s,ag,B,a1,ah,a2,a3,U,V,a4,a5,cq,a6 int32
var t,cr,cs,ct,ai,a7,a8,aj,a9,ak,ba,bb,bc,al,bd,be int32
var cu,n,cv,cw,am,bf,an,ao,bg,bh,bi,bj,ap,bk,W,cx int32
var cy,cz,aq,u,ar,bl,as,at,bm,bn,bo,bp,au,bq,l,cA int32
var cB,cC,cD,av,v,aw,br,ax,ay,bs,bt,bu,bv,az,bw,o int32
var bx,cE,cF,by,aA,C,D,aB,E,h,X,F,w,G,bz,bA int32
var bB,bC,aC,aD,bD,i,Y,H,x,I,bE,bF,bG,bH,aE,bI int32
var bJ,bK,aF,bL,aG,bM,cG,bN,cH,Z,cI,cJ,cK,bO,aH,J int32
var K,aI,L,j,aa,N,y,O,bP,bQ,bR,bS,aJ,aK,bT,k int32
var ab,P,z,Q,bU,bV,bW,bX,aL,bY,bZ,b0,aM,b1,aN,b2 int32
var cL,b3,cM,aO,cN,b4,cO,cP,cQ,cR,b5,cS,b6,cT,cU,cV int32
var cW,b7,aP,aQ,cX,b8,b9,cY,aR,e,cZ,ca,c,A,c0,cb int32
var cc,c1,ac,cd,ad,ae,ce,cf,c2,cg,c3,ch,c4,c5,aS,aT int32
var aU,ci,c6,c7,cj,p,q,c8,c9,ck int32
var aV int64
cl=m.G0
f=cl-80
m.G0=f
if l0==0{goto q
}
R=Fn37997(m,l0)
a=m.M
*_i32(a,uint32(f)+12)=R
*_i32(a,uint32(f)+28)=R
aW=Fn38022(m,R)
a=m.M
*_i32(a,uint32(f)+24)=aW
aX=Fn38022(m,R)
a=m.M
*_i32(a,uint32(f)+8)=aX
S=0
if aW==S{goto r
}
if aX==0{goto s
}
*_i32(a,uint32(f)+20)=l2
*_i32(a,uint32(f)+16)=l1
cm=m.G0
g=cm-16
m.G0=g
b=f+8
cn= *_i32(a,uint32(b)+4)
co= *_i32(a,uint32(b)+20)
switch l3{case 0:goto t
case 1:goto u
case 2:goto v
default:aY=0
}
w:r=aY
h:if r==0{goto x
}
d= -32
cp=int32(*_u8(a,uint32(l0)))
if cp!=36{c=d
goto a
}
aZ=l0+1
T=Fn37997(m,r)
a=m.M
if T==0{goto y
}
a0=int32(*_u8(a,uint32(aZ)))
if a0==0{goto z
}
af=l0+2
s=r
ag=T-1
B=a0
A:a1=int32(*_u8(a,uint32(s)))
if B!=a1{U=s
V=B
goto f
}
if a1==0{U=s
V=B
goto f
}
if ag==0{U=s
V=B
goto f
}
ah=1
a2=s+ah
a3=int32(*_u8(a,uint32(af)))
if a3!=0{af=af+ah
s=a2
ag=ag-ah
B=a3
goto A
}
U=a2
V=0
f:a4=U
a5=V
B:cq=int32(*_u8(a,uint32(a4)))
a6=a5-cq
C:if a6!=0{c=d
goto a
}
*_i32(a,uint32(b)+56)=16
t=T+aZ
cr=int32(*_u8(a,uint32(t)))
if cr!=36{c=d
goto a
}
cs=int32(*_u8(a,uint32(t)+1))
if cs!=118{n=t
goto i
}
ct=int32(*_u8(a,uint32(t)+2))
if ct!=61{n=t
goto i
}
ai=int32(*_u8(a,uint32(t)+3))
if uint32((ai-58)&255)<246{c=d
goto a
}
a7=l0+T
a8=0
aj=a8
a9=ai
ak=a8
D:if 429496729<uint32(aj){c=d
goto a
}
ba=a9&255-48
bb=aj*10
if uint32(bb^-1)<uint32(ba){c=d
goto a
}
bc=bb+ba
al=ak+1
bd=int32(*_u8(a,uint32(ak+a7+5)))
if 245<uint32((bd-58)&255){aj=bc
a9=bd
ak=al
goto D
}
if base.B2i32(ai==48)&base.B2i32(al!=1)!=0{c=d
goto a
}
*_i32(a,uint32(b)+56)=bc
be=a7+al+4
cu=int32(*_u8(a,uint32(be)))
if cu!=36{c=d
goto a
}
n=be
i:cv=int32(*_u8(a,uint32(n)+1))
if cv!=109{c=d
goto a
}
cw=int32(*_u8(a,uint32(n)+2))
if cw!=61{c=d
goto a
}
am=int32(*_u8(a,uint32(n)+3))
if uint32((am-58)&255)<246{c=d
goto a
}
bf=0
an=bf
ao=bf
bg=am
E:if 429496729<uint32(an){c=d
goto a
}
bh=bg&255-48
bi=an*10
if uint32(bi^-1)<uint32(bh){c=d
goto a
}
bj=bi+bh
ap=ao+1
bk=int32(*_u8(a,uint32(ao+n+4)))
if 245<uint32((bk-58)&255){an=bj
ao=ap
bg=bk
goto E
}
if base.B2i32(am==48)&base.B2i32(ap!=1)!=0{c=d
goto a
}
*_i32(a,uint32(b)+44)=bj
W=n+ap
cx=int32(*_u8(a,uint32(W+3)))
if cx!=44{c=d
goto a
}
cy=int32(*_u8(a,uint32(W+4)))
if cy!=116{c=d
goto a
}
cz=int32(*_u8(a,uint32(W+5)))
if cz!=61{c=d
goto a
}
aq=W+6
u=0
ar=int32(*_u8(a,uint32(aq)))
if uint32((ar-58)&255)<246{l=u
goto d
}
bl=ar
as=u
at=u
F:if 429496729<uint32(as){l=u
goto d
}
bm=bl&255-48
bn=as*10
if uint32(bn^-1)<uint32(bm){l=u
goto d
}
bo=bm+bn
bp=1
au=at+bp
bq=int32(*_u8(a,uint32(aq+at+bp)))
if 245<uint32((bq-58)&255){bl=bq
as=bo
at=au
goto F
}
if base.B2i32(ar==48)&base.B2i32(au!=1)!=0{l=u
goto d
}
*_i32(a,uint32(g+12))=bo
l=aq+au
d:if l==0{c=d
goto a
}
cA= *_i32(a,uint32(g)+12)
*_i32(a,uint32(b)+40)=cA
cB=int32(*_u8(a,uint32(l)))
if cB!=44{c=d
goto a
}
cC=int32(*_u8(a,uint32(l)+1))
if cC!=112{c=d
goto a
}
cD=int32(*_u8(a,uint32(l)+2))
if cD!=61{c=d
goto a
}
av=l+3
v=0
aw=int32(*_u8(a,uint32(av)))
if uint32((aw-58)&255)<246{o=v
goto e
}
br=aw
ax=v
ay=v
G:if 429496729<uint32(ax){o=v
goto e
}
bs=br&255-48
bt=ax*10
if uint32(bt^-1)<uint32(bs){o=v
goto e
}
bu=bs+bt
bv=1
az=ay+bv
bw=int32(*_u8(a,uint32(av+ay+bv)))
if 245<uint32((bw-58)&255){br=bw
ax=bu
ay=az
goto G
}
if base.B2i32(aw==48)&base.B2i32(az!=1)!=0{o=v
goto e
}
*_i32(a,uint32(g+12))=bu
o=av+az
e:if o==0{c=d
goto a
}
bx= *_i32(a,uint32(g)+12)
*_i32(a,uint32(b)+48)=bx
*_i32(a,uint32(b)+52)=bx
cE=int32(*_u8(a,uint32(o)))
if cE!=36{c=d
goto a
}
*_i32(a,uint32(g)+12)=co
cF= *_i32(a,uint32(b)+16)
by=g+12
aA=0
C=o+1
D=aA
aB=aA
E=aA
H:h=int32(*_i8(a,uint32(C)))
X=1
F= -1
w=8
G=255
bz=h-65
bA=int32(uint32(h^16336+X^F)>>(uint(w)%32))&63|int32(uint32(h^16340+X^F)>>(uint(w)%32))&62|(h+185)&int32(uint32((h-123)&(h+65439^F))>>(uint(w)%32))&G|(h+4)&int32(uint32((h-58)&(h+65488^F))>>(uint(w)%32))&G|int32(uint32((h-91)&(bz^F))>>(uint(w)%32))&bz&G
bB=int32(uint32((bA-X)&(h^65470+X))>>(uint(w)%32))&G|bA
if bB!=G{goto I
}
bH=C
aE=D
bI=aB
J:bJ=0
if 4<uint32(aE){aF=bJ
goto j
}
bK= -1
if bI&int32(int64(bK<<(uint(aE)%32))^int64(bK))!=0{aF=bJ
goto j
}
*_i32(a,uint32(by))=E
aF=bH
j:Z=aF
K:if Z==0{c=d
goto a
}
cI= *_i32(a,uint32(g)+12)
*_i32(a,uint32(b)+20)=cI
cJ=int32(*_u8(a,uint32(Z)))
if cJ!=36{c=d
goto a
}
*_i32(a,uint32(g)+12)=cn
cK= *_i32(a,uint32(b))
bO=g+12
aH=0
J=Z+1
K=aH
aI=aH
L=aH
L:j=int32(*_i8(a,uint32(J)))
aa=1
N= -1
y=8
O=255
bP=j-65
bQ=int32(uint32(j^16336+aa^N)>>(uint(y)%32))&63|int32(uint32(j^16340+aa^N)>>(uint(y)%32))&62|(j+185)&int32(uint32((j-123)&(j+65439^N))>>(uint(y)%32))&O|(j+4)&int32(uint32((j-58)&(j+65488^N))>>(uint(y)%32))&O|int32(uint32((j-91)&(bP^N))>>(uint(y)%32))&bP&O
bR=int32(uint32((bQ-aa)&(j^65470+aa))>>(uint(y)%32))&O|bQ
if bR!=O{goto M
}
bX=J
aL=K
bY=aI
N:bZ=0
if 4<uint32(aL){aM=bZ
goto k
}
b0= -1
if bY&int32(int64(b0<<(uint(aL)%32))^int64(b0))!=0{aM=bZ
goto k
}
*_i32(a,uint32(bO))=L
aM=bX
k:aO=aM
O:if aO==0{c=d
goto a
}
cN= *_i32(a,uint32(g)+12)
*_i32(a,uint32(b)+4)=cN
b4=0
*_i32(a,uint32(b)+68)=b4
aV=0
*_i64(a,uint32(b)+60)=aV
*_i64(a,uint32(b)+24)=aV
*_i64(a,uint32(b)+32)=aV
if b==b4{goto P
}
cO= *_i32(a,uint32(b))
if cO==0{goto Q
}
cP= *_i32(a,uint32(b)+4)
if uint32(cP)<4{goto R
}
cQ= *_i32(a,uint32(b)+8)
if cQ!=0{goto l
}
cR= *_i32(a,uint32(b)+12)
if cR==0{goto l
}
e= -18
b:if e!=0{c=e
goto a
}
cZ=int32(*_u8(a,uint32(aO)))
if cZ!=0{goto S
}
ca=0
T:c=ca
a:m.G0=g+16
if c!=0{p=c
q=S
goto c
}
A= *_i32(a,uint32(f)+8)
c0= *_i32(a,uint32(f)+12)
cb=Fn38022(m,c0)
a=m.M
*_i32(a,uint32(f)+8)=cb
if cb==0{goto U
}
cc=Fn37062(m,f+8,l3)
a=m.M
c1=m.ExcPending
if c1!=0{goto V
}
if cc!=0{p=cc
q=A
goto c
}
ac= *_i32(a,uint32(f)+12)
if ac!=0{goto W
}
X:p=0
q=A
c:c8= *_i32(a,uint32(f)+24)
Fn38023(m,c8)
a=m.M
c9= *_i32(a,uint32(f)+8)
Fn38023(m,c9)
a=m.M
Fn38023(m,q)
a=m.M
ck=p
Y:m.G0=f+80
return ck
q:ck= -32
goto Y
r:p= -22
q=S
goto c
s:p= -22
q=S
goto c
v:aY=9021124
goto w
u:r=8821380
goto h
t:r=9091247
goto h
x:c= -26
goto a
y:a6=0
goto C
z:a4=r
a5=0
goto B
Z:Z=0
goto K
m:cG= *_i32(a,uint32(by))
if uint32(cG)<=uint32(E){goto Z
}
bN=bL-2
cH=int32(uint32(aG)>>(uint(bN)%32))
*_u8(a,uint32(cF+E))=uint8(cH)
C=bM
D=bN
aB=aG
E=E+1
goto H
aa:bL=bD
aG=bG+aD<<6
bM=C+2
goto m
I:bC=1
aC=C+bC
aD=bB+aB<<6
if uint32(bC)<uint32(D){bL=D
aG=aD
bM=aC
goto m
}
bD=D+6
i=int32(*_i8(a,uint32(aC)))
Y=1
H= -1
x=8
I=255
bE=i-65
bF=int32(uint32(i^16336+Y^H)>>(uint(x)%32))&63|int32(uint32(i^16340+Y^H)>>(uint(x)%32))&62|(i+185)&int32(uint32((i-123)&(i+65439^H))>>(uint(x)%32))&I|(i+4)&int32(uint32((i-58)&(i+65488^H))>>(uint(x)%32))&I|int32(uint32((i-91)&(bE^H))>>(uint(x)%32))&bE&I
bG=int32(uint32((bF-Y)&(i^65470+Y))>>(uint(x)%32))&I|bF
if bG!=I{goto aa
}
bH=aC
aE=bD
bI=aD
goto J
ab:aO=0
goto O
n:cL= *_i32(a,uint32(bO))
if uint32(cL)<=uint32(L){goto ab
}
b3=b1-2
cM=int32(uint32(aN)>>(uint(b3)%32))
*_u8(a,uint32(cK+L))=uint8(cM)
J=b2
K=b3
aI=aN
L=L+1
goto L
ac:b1=bT
aN=bW+aK<<6
b2=J+2
goto n
M:bS=1
aJ=J+bS
aK=bR+aI<<6
if uint32(bS)<uint32(K){b1=K
aN=aK
b2=aJ
goto n
}
bT=K+6
k=int32(*_i8(a,uint32(aJ)))
ab=1
P= -1
z=8
Q=255
bU=k-65
bV=int32(uint32(k^16336+ab^P)>>(uint(z)%32))&63|int32(uint32(k^16340+ab^P)>>(uint(z)%32))&62|(k+185)&int32(uint32((k-123)&(k+65439^P))>>(uint(z)%32))&Q|(k+4)&int32(uint32((k-58)&(k+65488^P))>>(uint(z)%32))&Q|int32(uint32((k-91)&(bU^P))>>(uint(z)%32))&bU&Q
bW=int32(uint32((bV-ab)&(k^65470+ab))>>(uint(z)%32))&Q|bV
if bW!=Q{goto ac
}
bX=aJ
aL=bT
bY=aK
goto N
P:e= -25
goto b
Q:e= -1
goto b
R:e= -2
goto b
l:b5= *_i32(a,uint32(b)+20)
cS= *_i32(a,uint32(b)+16)
if cS==0{goto ad
}
if uint32(b5)<8{goto ae
}
cT= *_i32(a,uint32(b)+24)
if cT!=0{goto o
}
cU= *_i32(a,uint32(b)+28)
if cU==0{goto o
}
e= -20
goto b
ad:if b5!=0{goto af
}
b6= -6
ag:e=b6
goto b
af:b6= -19
goto ag
ae:e= -6
goto b
o:cV= *_i32(a,uint32(b)+32)
if cV!=0{goto ah
}
cW= *_i32(a,uint32(b)+36)
if cW!=0{e= -21
goto b
}
ah:b7= -14
aP= *_i32(a,uint32(b)+44)
if uint32(aP)<8{aR=b7
goto g
}
if 2097152<uint32(aP){goto ai
}
aQ= *_i32(a,uint32(b)+48)
if uint32(aP)<uint32(aQ<<3){aR=b7
goto g
}
cX= *_i32(a,uint32(b)+40)
if cX==0{goto aj
}
if aQ==0{goto ak
}
if 16777215<uint32(aQ){goto al
}
b8= *_i32(a,uint32(b)+52)
if b8==0{goto am
}
if 16777215<uint32(b8){goto an
}
b9= *_i32(a,uint32(b)+64)
cY= *_i32(a,uint32(b)+60)
if cY!=0{goto ao
}
if b9==0{goto p
}
e= -24
goto b
g:e=aR
goto b
ai:e= -15
goto b
aj:e= -12
goto b
ak:e= -16
goto b
al:e= -17
goto b
am:e= -28
goto b
an:e= -29
goto b
p:aR=0
goto g
ao:if b9!=0{goto p
}
e= -23
goto b
S:ca= -32
goto T
U:p= -22
q=A
goto c
V:return 0
W:cd= *_i32(a,uint32(f)+8)
ad=0
if ac!=1{goto ap
}
aU=ad
ci=ad
aq:c6=int32(*_u8(a,uint32(aU+cd)))
c7=int32(*_u8(a,uint32(aU+A)))
cj=ci|(c6^c7)
ar:if(cj-1)&256==0{p= -35
q=A
goto c
}
goto X
ap:ae=ad
ce=ad
as:cf=ae+cd
c2=int32(*_u8(a,uint32(cf)))
cg=ae+A
c3=int32(*_u8(a,uint32(cg)))
ch=1
c4=int32(*_u8(a,uint32(cf+ch)))
c5=int32(*_u8(a,uint32(cg+ch)))
aS=ce|(c2^c3)|(c4^c5)
aT=ae+2
if ac&-2!=aT{ae=aT
ce=aS
goto as
}
if ac&1==0{cj=aS
goto ar
}
aU=aT
ci=aS
goto aq
}
func Fn37092(m*base.Module,l0 int32,l1 int32){a:=m.M
var br,bs,bt,ak,al,bu,am,an,bv,ao,E,ap,F,G,aq,bw int32
var ar,p,H,as,I,J,at,bx,au,q,av,c,b,i,aw,by int32
var bz,bA,bB,r,bC,ax,K,h,bD,s,bE,ay,t,az,u,bF int32
var aA,aB,L,aC,bG,bH,aD,bI,bJ,bK,aE,bL,aF,N,aG,O int32
var P,aH,bM,aI,v,aJ,Q,aK,R,S,aL,bN,aM,w,bO,bP int32
var T,aN,bQ,aO,aP,x,bR,aQ,k,f,y,aR,aS,aT,U,aU int32
var aV,bS,V,bT,W,X,Y,aW,bU,aX,l,bV,Z,aY,aZ,bW int32
var a0,bX,bY,bZ,j,a1,a2,aa,a3,b0,a4,a5,a6,a7,n,ab int32
var b1,b2,b3,b4,a8,b5,a9,z,ba,A,b6,bb,bc,ac,bd,b7 int32
var b8,b9,ca,cb,d,cc,be,cd,ad,bf,ae,af,bg,ce,bh,B int32
var cf,C,bi,ag,ah,ai,aj,bj,cg,bk,o,bl,bm,g,bn,e int32
var bo,bp,D,ch,bq,ci,cj,ck int32
br=m.G0
bs=m.G4
if br-bs<65536{goto A
}
bt=m.G0
m.G0=bt-32
if l1==0{goto i
}
ak= *_i32(a,uint32(l1)+32)
if ak==0{goto j
}
al= *_i32(a,uint32(l0)+184)
if al==0{goto j
}
bu= *_i32(a,uint32(ak)+80)
if bu!=al{goto j
}
am=1
an=0
B:bv= *_i32(a,uint32(l1)+4)
if bv!=1{goto k
}
ao= *_i32(a,uint32(l1)+36)
if ao==0{goto k
}
E= *_i32(a,uint32(ao)+8)
ap=8772801
if E==ap{goto C
}
if E==0{goto D
}
F=E
G=ap
E:aq=int32(*_u8(a,uint32(F)))
bw=int32(*_u8(a,uint32(G)))
if aq!=bw{goto F
}
ar=1
if aq!=0{F=F+ar
G=G+ar
goto E
}
p=1
l:if p==0{goto k
}
H= *_i32(a,uint32(l1)+8)
as=8515744
if H==as{goto G
}
if H==0{goto H
}
I=H
J=as
I:at=int32(*_u8(a,uint32(I)))
bx=int32(*_u8(a,uint32(J)))
if at!=bx{goto J
}
au=1
if at!=0{I=I+au
J=J+au
goto I
}
q=1
m:if q!=0{av=l1
goto K
}
k:av=0
K:c=l0
b=l1
i=0
aw=av
by=am
bz=an
n:if i!=0{goto L
}
M:r=0
bC= *_i32(a,uint32(b)+4)
switch bC-1{case 0:goto N
default:e=b
case 2:goto O
case 3:g=r
goto b
}
e:bo= *_i32(a,uint32(b)+24)
if bo!=0{b=bo
i=e
goto n
}
bp=b
P:D= *_i32(a,uint32(bp)+20)
if D==0{goto t
}
ch= *_i32(a,uint32(c)+16)
if D==ch{goto t
}
bq= *_i32(a,uint32(D)+24)
if bq==0{bp=D
goto P
}
b=bq
i=e
goto n
A:base.Wasm_trap_unreachable()
for{}
Q:ck=m.G0
m.G0=ck+32
return
i:goto Q
j: *_i32(a,uint32(l0)+200)=0
am=0
an=1
goto B
C:p=1
goto l
D:p=0
goto l
F:p=0
goto l
G:q=1
goto m
H:q=0
goto m
J:q=0
goto m
R:if e==0{goto i
}
Fn15401(m,e)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
Fn15359(m,e)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto i
L:Fn15401(m,i)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn15359(m,i)
a=m.M
bB=m.ExcPending
if bB==0{goto M
}
a:return
b:bn= *_i32(a,uint32(b)+12)
if bn!=0{b=bn
i=g
goto n
}
e=g
goto e
c:cc= *_i32(a,uint32(b)+4)
if cc!=1{g=d
goto b
}
if aw==0{g=d
goto b
}
be= *_i32(a,uint32(b)+36)
if be==0{g=d
goto b
}
cd= *_i32(a,uint32(b)+20)
if cd!=aw{g=d
goto b
}
ad= *_i32(a,uint32(be)+8)
bf=8772801
if ad==bf{goto S
}
if ad==0{goto T
}
ae=ad
af=bf
U:bg=int32(*_u8(a,uint32(ae)))
ce=int32(*_u8(a,uint32(af)))
if bg!=ce{goto V
}
bh=1
if bg!=0{ae=ae+bh
af=af+bh
goto U
}
B=1
o:if B!=0{g=d
goto b
}
cf= *_i32(a,uint32(b)+36)
C= *_i32(a,uint32(cf)+8)
if c==0{goto p
}
if C==0{goto p
}
bi= *_i32(a,uint32(c)+88)
if bi==0{goto p
}
ag=bi
W:ah= *_i32(a,uint32(ag)+8)
if C==ah{goto X
}
if C==0{goto Y
}
if ah==0{goto Z
}
ai=C
aj=ah
aa:bj=int32(*_u8(a,uint32(ai)))
cg=int32(*_u8(a,uint32(aj)))
if bj!=cg{goto ab
}
bk=1
if bj!=0{ai=ai+bk
aj=aj+bk
goto aa
}
o=1
f:if o!=0{bm=1
goto ac
}
bl= *_i32(a,uint32(ag))
if bl!=0{ag=bl
goto W
}
p:bm=0
ac:if bm==0{e=d
goto e
}
g=d
goto b
O:n= *_i32(a,uint32(b)+40)
if n==0{goto u
}
ab=n
ad:b1=int32(*_u8(a,uint32(ab)))
switch b1{case 0:goto u
default:case 9,10,13,32:goto ae
}
if by==0{d=r
goto c
}
b5= *_i32(a,uint32(c)+184)
a9= -1
if n==0{ac=a9
goto v
}
z=b5
af:if z==0{ac=a9
goto v
}
ba= *_i32(a,uint32(z)+16)
if ba!=0{goto ag
}
ah:bc= *_i32(a,uint32(z)+20)
if bc!=0{z=bc
goto af
}
ac=0
v:bd=ac
ai:if bd!=0{d=r
goto c
}
b7= *_i32(a,uint32(c)+184)
b8= *_i32(a,uint32(b)+40)
b9=Fn15102(m,b7,b8,-1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
Fn15427(m,b,0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
*_i32(a,uint32(b)+40)=b9
d=r
goto c
N:if bz!=0{goto w
}
ax= *_i32(a,uint32(b)+44)
if ax==0{goto w
}
K=ax
aj:h= *_i32(a,uint32(K)+12)
if h==0{goto d
}
bD= *_i32(a,uint32(h)+4)
if bD!=3{goto d
}
s= *_i32(a,uint32(h)+40)
if s==0{goto d
}
bE= *_i32(a,uint32(c)+184)
ay= -1
if s==0{L=ay
goto x
}
t=bE
ak:if t==0{L=ay
goto x
}
az= *_i32(a,uint32(t)+16)
if az!=0{goto al
}
am:aB= *_i32(a,uint32(t)+20)
if aB!=0{t=aB
goto ak
}
L=0
x:aC=L
an:if aC!=0{goto d
}
bG= *_i32(a,uint32(c)+184)
bH= *_i32(a,uint32(h)+40)
aD=Fn15102(m,bG,bH,-1)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(h)+40)
if aD==bJ{goto d
}
Fn15427(m,h,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
*_i32(a,uint32(h)+40)=aD
d:aE= *_i32(a,uint32(K)+24)
if aE!=0{K=aE
goto aj
}
bL= *_i32(a,uint32(b)+4)
if bL!=1{goto q
}
w:aF= *_i32(a,uint32(b)+36)
if aF==0{goto q
}
N= *_i32(a,uint32(aF)+8)
aG=8772801
if N==aG{goto ao
}
if N==0{goto ap
}
O=N
P=aG
aq:aH=int32(*_u8(a,uint32(O)))
bM=int32(*_u8(a,uint32(P)))
if aH!=bM{goto ar
}
aI=1
if aH!=0{O=O+aI
P=P+aI
goto aq
}
v=1
r:if v==0{goto q
}
aJ=0
Q= *_i32(a,uint32(b)+8)
aK=8451051
if Q==aK{goto as
}
if Q==0{goto at
}
R=Q
S=aK
au:aL=int32(*_u8(a,uint32(R)))
bN=int32(*_u8(a,uint32(S)))
if aL!=bN{goto av
}
aM=1
if aL!=0{R=R+aM
S=S+aM
goto au
}
w=1
s:if w==0{T=aJ
goto y
}
e=aJ
goto e
y:aN= *_i32(a,uint32(b)+48)
if aN==0{goto g
}
bQ= *_i32(a,uint32(c)+160)
if bQ<=0{goto g
}
aO= *_i32(a,uint32(b)+32)
if aO==0{goto z
}
aP= *_i32(a,uint32(aO)+12)
if aP==0{goto z
}
x=aP
aw:bR= *_i32(a,uint32(x)+4)
if bR==1{goto ax
}
aQ= *_i32(a,uint32(x)+24)
if aQ!=0{x=aQ
goto aw
}
z:k=0
ay:if k==0{goto g
}
if b==k{goto g
}
f=aN
y=0
az:aR= *_i32(a,uint32(f))
aS= *_i32(a,uint32(c)+160)
if 0<aS{goto aA
}
aB:a0=f
aC:if aR!=0{f=aR
y=a0
goto az
}
g:if T<=0{goto aD
}
bX= *_i32(a,uint32(b)+12)
Fn37092(m,c,bX)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *_i32(a,uint32(c)+160)
j=bZ
a1=T+1
aE:if 0<j{goto aF
}
a5=j
aG:a6=1
a7=a1-a6
if a6<a7{j=a5
a1=a7
goto aE
}
e=0
goto e
q:bO=Fn37090(m,c,b,0)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
T=bO
goto y
al:u=az
aH:if uint32(s)<uint32(u+20){goto aI
}
bF= *_i32(a,uint32(u)+4)
if!(uint32(bF)<uint32(s)){aC=1
goto an
}
aI:aA= *_i32(a,uint32(u))
if aA!=0{u=aA
goto aH
}
goto am
ao:v=1
goto r
ap:v=0
goto r
ar:v=0
goto r
as:w=1
goto s
at:w=0
goto s
av:w=0
goto s
ax:k=x
goto ay
aJ:aZ= *_i32(a,uint32(f))
if y==0{goto aK
}
*_i32(a,uint32(y))=aZ
aL:bW= *_i32(a,uint32(k)+48)
*_i32(a,uint32(f))=bW
*_i32(a,uint32(k)+48)=f
a0=y
goto aC
aA:aT=0
U=aT
aU=aT
aV=aS
aM:bS= *_i32(a,uint32(f)+12)
if bS!=0{goto aN
}
Z=aV
aO:aY=aU+1
if aY<Z{U=U+4
aU=aY
aV=Z
goto aM
}
goto aB
aN:V= *_i32(a,uint32(f)+8)
bT= *_i32(a,uint32(c)+156)
W= *_i32(a,uint32(bT+U))
if V==W{goto aP
}
if V==0{goto aQ
}
if W==0{goto aR
}
X=V
Y=W
aS:aW=int32(*_u8(a,uint32(X)))
bU=int32(*_u8(a,uint32(Y)))
if aW!=bU{goto aT
}
aX=1
if aW!=0{X=X+aX
Y=Y+aX
goto aS
}
l=1
h:if l!=0{goto aJ
}
bV= *_i32(a,uint32(c)+160)
Z=bV
goto aO
aP:l=1
goto h
aQ:l=0
goto h
aR:l=0
goto h
aT:l=0
goto h
aK: *_i32(a,uint32(b)+48)=aZ
goto aL
aD:d=0
goto c
aF:a2=1
aa=j-a2
*_i32(a,uint32(c)+160)=aa
a3= *_i32(a,uint32(c)+156)
if j!=a2{goto aU
}
a4=0
aV: *_i32(a,uint32(c)+152)=a4
*_i32(a,uint32(a3+aa<<2))=0
a5=aa
goto aG
aU:b0= *_i32(a,uint32(a3+j<<2-8))
a4=b0
goto aV
u:b2= *_i32(a,uint32(b)+20)
b3=Fn15423(m,b2)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3!=1{goto aW
}
a8=0
aX:d=a8
goto c
ae:ab=ab+1
goto ad
aW:a8=b
goto aX
ag:A=ba
aY:if uint32(n)<uint32(A+20){goto aZ
}
b6= *_i32(a,uint32(A)+4)
if!(uint32(b6)<uint32(n)){bd=1
goto ai
}
aZ:bb= *_i32(a,uint32(A))
if bb!=0{A=bb
goto aY
}
goto ah
S:B=1
goto o
T:B=0
goto o
V:B=0
goto o
X:o=1
goto f
Y:o=0
goto f
Z:o=0
goto f
ab:o=0
goto f
t:goto R
}
func Fn37337(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,e,f,V,W,X,Y,Z,aa,ab,b,ac,ad,ae,af,s int32
var t,u,ag,ah,ai,v,aj,c,d,ak,al,w,x,y,z,A int32
var B,k,C,am,D,E,an,F,G,g,ao,ap,H,aq,l,ar int32
var as,h,at,au,I,av,n,aw,ax,J,K,i,ay,az,L,aA int32
var o,aB,aC,j,aD,aE,N,aF,p,aG,aH,O,P,aI,Q,R int32
var aJ,q int32
var S int64
var aK,aL,T,U float64
r=0
e= *_i32(a,uint32(l0))
if e&-8!=8{q=r
goto b
}
f= *_i32(a,uint32(l1))
if f&-8!=8{q=r
goto b
}
if e==f{goto d
}
if uint32(e)<uint32(f){goto k
}
if f&1==0{goto l
}
m:if f&2==0{goto n
}
o:if f&4==0{goto p
}
q: *_i32(a,uint32(l0))=f
d:ab= *(*int32)(unsafe.Add(a,_consts[129]))
b=m.T0[ab].(func(*base.Module,int32)int32)(m,16)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if b==0{goto r
}
S=0
*_i64(a,uint32(b)+8)=S
*_i64(a,uint32(b))=S
s= *_i32(a,uint32(l0))
if s!=8{goto s
}
if l2!=0{goto c
}
t:t= *_i32(a,uint32(l0)+4)
if 4116010327<=uint32(t-89478485){goto u
}
v:ag= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[ag].(func(*base.Module,int32))(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
return 0
b:return q
k:if e&1==0{goto w
}
x:if e&2==0{goto y
}
z:if e&4==0{goto A
}
B: *_i32(a,uint32(l1))=e
goto d
w: *_i64(a,uint32(l1)+16)=0
V= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=V& -1048065
goto x
y:W= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=W&-497|16
goto z
A:X= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=X&-16|1
goto B
l: *_i64(a,uint32(l0)+16)=0
Y= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=Y& -1048065
goto m
n:Z= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=Z&-497|16
goto o
p:aa= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=aa&-16|1
goto q
a:return 0
r:ad= *(*int32)(unsafe.Add(a,_consts[131]))
ae= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[ae].(func(*base.Module,int32,int32,int32))(m,ad,9722426,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
return 0
e:q=b
goto b
c:c= *_i32(a,uint32(l0)+4)
if 4289091827<=uint32(c-2937735){goto C
}
D:ak= *(*int32)(unsafe.Add(a,_consts[130]))
m.T0[ak].(func(*base.Module,int32))(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
return 0
s:if l2!=0{goto c
}
if s==12{goto t
}
goto c
E:ai= *_i32(a,uint32(l1)+8)
v=15
aj= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b))=(u-t)*12+ai&v-aj&v
goto e
u:u= *_i32(a,uint32(l1)+4)
if 4116010326<uint32(u-89478485){goto E
}
goto v
F:aK= *_f64(a,uint32(l1)+16)
w= *_i32(a,uint32(l1)+8)
x=9
y=31
z=3600
A=14
B=63
k=60
aL= *_f64(a,uint32(l0)+16)
C= *_i32(a,uint32(l0)+8)
T=base.F64_sub(base.F64_add(aK,base.F64_convert_i32_u(int32(uint32(w)>>(uint(x)%32))&y*z+int32(uint32(w)>>(uint(A)%32))&B*k)),base.F64_add(aL,base.F64_convert_i32_u(int32(uint32(C)>>(uint(x)%32))&y*z+int32(uint32(C)>>(uint(A)%32))&B*k)))
*_f64(a,uint32(b)+8)=T
am=int32(*_u16(a,uint32(l0)+24))
D=3
E=4
an=int32(*_u16(a,uint32(l1)+24))
U=base.F64_add(T,base.F64_convert_i32_s((base.I32_extend16_s(am<<(uint(D)%32))>>(uint(E)%32)-base.I32_extend16_s(an<<(uint(D)%32))>>(uint(E)%32))*k))
F=base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_div(U,float64(86400))))
*_f64(a,uint32(b)+8)=base.F64_sub(U,base.F64_convert_i32_s(F*86400))
if d<=0{goto G
}
h=d-1
at=base.I32_div_u_s(h,int32(100))
au=base.I32_div_u_s(h,int32(400))
if d&3==0{goto H
}
I:n=26754208
f:aw= *_i32(a,uint32(l1)+8)
ax= *_i32(a,uint32(n+aw&15<<2-4))
J=int32(uint32(h)>>2)-at+au+h*365+ax
J:if c<=0{goto K
}
j=c-1
aD=base.I32_div_u_s(j,int32(100))
aE=base.I32_div_u_s(j,int32(400))
if c&3==0{goto L
}
g:p=26754208
h:aG= *_i32(a,uint32(l0)+8)
aH= *_i32(a,uint32(p+aG&15<<2-4))
O=int32(uint32(j)>>2)-aD+aE+j*365+aH
M:P=J-O
*_i32(a,uint32(b)+4)=P
aI= *_i32(a,uint32(l1)+8)
Q=4
R=31
aJ= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+4)=P+F+int32(uint32(aI)>>(uint(Q)%32))&R-int32(uint32(aJ)>>(uint(Q)%32))&R
goto e
C:d= *_i32(a,uint32(l1)+4)
if 4289091826<uint32(d-2937735){goto F
}
goto D
G:G=0
g=G-d
ao=base.I32_div_u_s(g,int32(400))
ap=base.I32_div_u_s(g,int32(100))
if d&3==G{goto N
}
O:l=26754208
i:ar= *_i32(a,uint32(l1)+8)
as= *_i32(a,uint32(l+ar&15<<2-4))
J=as+(d*365-(ao+int32(uint32(g)>>2))+ap)-366
goto J
N:H=26754160
aq=base.I32_rem_u_s(g,int32(25))
if aq!=0{l=H
goto i
}
if d&12==0{l=H
goto i
}
goto O
H:I=26754160
av=base.I32_rem_u_s(d,int32(25))
if av!=0{n=I
goto f
}
if d&12==0{n=I
goto f
}
goto I
K:K=0
i=K-c
ay=base.I32_div_u_s(i,int32(400))
az=base.I32_div_u_s(i,int32(100))
if c&3==K{goto P
}
Q:o=26754208
j:aB= *_i32(a,uint32(l0)+8)
aC= *_i32(a,uint32(o+aB&15<<2-4))
O=aC+(c*365-(ay+int32(uint32(i)>>2))+az)-366
goto M
P:L=26754160
aA=base.I32_rem_u_s(i,int32(25))
if aA!=0{o=L
goto j
}
if c&12==0{o=L
goto j
}
goto Q
L:N=26754160
aF=base.I32_rem_u_s(c,int32(25))
if aF!=0{p=N
goto h
}
if c&12==0{p=N
goto h
}
goto g
goto g
}
func Fn37507(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32)int64{a:=m.M
var e,G,ag,ah,k,H,I,ai,J,l,r,K,L,N,O,s int64
var P,t,aj,ak,Q,R,u,al,n,am,S,an,ao,v,ap,aq int64
var ar,T,as,U,at,au,av,f,w,aw,d,ax,ay,az,aA,aB int64
var aC,o,aD,aE,aF,aG,p,aH,aI,aJ,aK,aL,aM,aN,aO,x int64
var b int64
var aP,y,V,aQ,aR,W,q,aS,X,aT,aU,g,Y,aV,aW,Z int32
var z,aX,aY,aZ,a0,h,aa,a1,a2,ab,a3,A,a4,B,a5,C int32
var a6,a7,a8,i,ac,a9,ba,ad,bb,j,ae,bc,bd,af,D,be int32
var bf,bg,c,bh,bi,bj,bk,bl,bm,E,F,bn,bo,bp int32
_=be
e=0
aP=m.G0
y=aP+ -8192
m.G0=y
switch l4{case 0:goto m
case 1:goto n
case 2:b=e
goto a
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
case 7:goto s
default:case 14:goto t
case 19:goto u
case 21:goto v
}
aO=Fn37489(m,l0,l2,l3,l4)
a=m.M
bp=m.ExcPending
if bp!=0{goto b
}
b=aO
a:m.G0=y- -8192
return b
c: *_i64(a,uint32(l1)+32)=x
b=e
goto a
s:aM= *_i64(a,uint32(l1)+32)
aN= *_i64(a,uint32(l1))
b=aM-aN
goto a
t:aL= *_i64(a,uint32(l1)+160)
b=aL
goto a
v:if uint64(l3)<=3{goto w
}
bn=int32(*_u8(a,uint32(l1)+140))
if bn!=1{b=e
goto a
}
bo= *_i32(a,uint32(l1)+136)
*_i32(a,uint32(l2))=bo
b=4
goto a
u:if uint64(l3)<=23{goto x
}
aI= *_i64(a,uint32(l1)+128)
*_i64(a,uint32(l2)+16)=aI
aJ= *_i64(a,uint32(l1)+120)
*_i64(a,uint32(l2)+8)=aJ
aK= *_i64(a,uint32(l1)+112)
*_i64(a,uint32(l2))=aK
b=24
goto a
o:c=l1+40
d= *_i64(a,uint32(c))
if d&2!=0{goto y
}
z:if d&4!=0{goto A
}
B:if d&8!=0{goto C
}
D:if d&16!=0{goto E
}
F:if d&32!=0{goto G
}
H:if d&64!=0{goto I
}
J:if d&128!=0{goto K
}
L:if d&256!=0{goto M
}
N:aB= *_i64(a,uint32(l2))
*_i64(a,uint32(l2))=aB|d
bl=int32(*_u8(a,uint32(c)))
if bl&4!=0{goto O
}
o= *_i64(a,uint32(l2))
bm=int32(*_u8(a,uint32(l1)+16))
if bm==1{goto P
}
if o&4==0{p=o
goto d
}
aF= *_i64(a,uint32(l2)+24)
aG= *_i64(a,uint32(l1))
*_i64(a,uint32(l2)+24)=aF-aG
p=o
d:aH= *_i64(a,uint32(l1)+104)
*_i64(a,uint32(l2))=p&(aH^ -1)
b=e
goto a
r:a5=int32(*_u8(a,uint32(l1)+16))
if a5!=0{goto g
}
if uint64(l3)<=15{goto Q
}
if l2==0{goto R
}
a6= *_i32(a,uint32(l2)+8)
if a6!=2{goto g
}
ao= *_i64(a,uint32(l2))
a7=Fn37499(m,l0,ao,2)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
if a7<0{goto S
}
v=Fn37504(m,l0)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
if v<0{goto T
}
ap= *_i64(a,uint32(l1))
if uint64(v)<uint64(ap){goto U
}
*_i64(a,uint32(l1)+32)=v
b=e
goto a
n:aX=int32(*_u8(a,uint32(l1)+16))
if aX==1{goto V
}
u=l3
W:if u==0{b=e
goto a
}
aY=int32(*_u8(a,uint32(l1)+168))
if aY!=1{goto h
}
al= *_i64(a,uint32(l1)+32)
aZ=Fn37499(m,l0,al,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
if 0<=aZ{goto h
}
h=l1+144
if l0==0{goto X
}
aa=Fn37471(m,l0)
a=m.M
if h==0{goto i
}
a1= *_i32(a,uint32(aa))
*_i32(a,uint32(h))=a1
a2= *_i32(a,uint32(aa)+4)
ab=a2
Y: *_i32(a,uint32(h)+4)=ab
i:b= -1
goto a
m:W= *_i32(a,uint32(l1)+20)
if W==0{goto Z
}
ah= *_i64(a,uint32(l1)+24)
q=l1+144
k=Fn37416(m,W,ah,q)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
if k==0{goto aa
}
H= *_i64(a,uint32(l1)+8)
if uint64(H^-1)<uint64(k){goto ab
}
*_i32(a,uint32(l1)+20)=0
*_i64(a,uint32(l1)+8)=k+H
ai= *_i64(a,uint32(l1))
J=ai+k
*_i64(a,uint32(l1))=J
l=J
ac:aT=int32(*_u8(a,uint32(l1)+168))
if aT!=0{x=l
goto c
}
if l==0{goto ad
}
r=0
K=l
ae:L=8192
N=K-r
if uint64(L)<=uint64(N){goto af
}
O=N
ag:s=Fn37497(m,l0,y,O)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
if s<0{goto ah
}
if s!=0{goto ai
}
z=l1+144
if z!=0{goto aj
}
ak:b= -1
goto a
q:Fn38023(m,l1)
a=m.M
b=e
goto a
p:V=l1+144
if 8<=uint64(l3){goto al
}
G= -1
am:b=G
goto a
al:aQ= *_i32(a,uint32(V))
*_i32(a,uint32(l2))=aQ
aR= *_i32(a,uint32(V)+4)
*_i32(a,uint32(l2)+4)=aR
G=8
goto am
Z:ag= *_i64(a,uint32(l1))
l=ag
goto ac
b:return 0
aa:b= -1
goto a
ab:I= *_i64(a,uint32(l1)+24)
if 8388607<uint64(I){goto an
}
X=base.I32_wrap_i64(I)<<8|4
ao:if q!=0{goto ap
}
aq:b= -1
goto a
an:X=2147483396
goto ao
ap: *_i32(a,uint32(q)+4)=X
*_i32(a,uint32(q))=21
goto aq
ad:x=0
goto c
af:O=L
goto ag
ah:g=l1+144
if l0==0{goto ar
}
Y=Fn37471(m,l0)
a=m.M
if g==0{goto j
}
aV= *_i32(a,uint32(Y))
*_i32(a,uint32(g))=aV
aW= *_i32(a,uint32(Y)+4)
Z=aW
as: *_i32(a,uint32(g)+4)=Z
j:b= -1
goto a
ar:if g==0{goto j
}
*_i32(a,uint32(g))=18
Z=0
goto as
ai:P=r+s
t= *_i64(a,uint32(l1))
if uint64(t)<=uint64(P){x=t
goto c
}
r=P
K=t
goto ae
aj: *_i32(a,uint32(z)+4)=0
*_i32(a,uint32(z))=17
goto ak
V:aj= *_i64(a,uint32(l1)+8)
ak= *_i64(a,uint32(l1)+32)
Q=aj-ak
if uint64(l3)<uint64(Q){goto at
}
R=Q
au:u=R
goto W
at:R=l3
goto au
h:n=Fn37497(m,l0,l2,u)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
if n<0{goto av
}
am= *_i64(a,uint32(l1)+32)
S=am+n
*_i64(a,uint32(l1)+32)=S
if n!=0{b=n
goto a
}
a4=int32(*_u8(a,uint32(l1)+16))
if a4!=1{goto aw
}
an= *_i64(a,uint32(l1)+8)
if uint64(an)<=uint64(S){b=0
goto a
}
B=l1+144
if B!=0{goto ax
}
ay:b= -1
goto a
X:if h==0{goto i
}
*_i32(a,uint32(h))=18
ab=0
goto Y
av:A=l1+144
if A!=0{goto az
}
aA:b= -1
goto a
az: *_i32(a,uint32(A)+4)=0
*_i32(a,uint32(A))=17
goto aA
aw:b=0
goto a
ax: *_i32(a,uint32(B)+4)=0
*_i32(a,uint32(B))=17
goto ay
g:ar= *_i64(a,uint32(l1)+32)
T= *_i64(a,uint32(l1))
as= *_i64(a,uint32(l1)+8)
U=as-T
if uint64(l3)<16{goto e
}
if l2==0{goto aB
}
bg= *_i32(a,uint32(l2)+8)
switch bg{case 0:goto aC
case 1:goto aD
case 2:goto aE
default:}
e:Fn37398(m,l1+144,18,0)
a=m.M
aB:w= -1
aF:if w<0{goto aG
}
aw= *_i64(a,uint32(l1))
*_i64(a,uint32(l1)+32)=aw+w
b=e
goto a
Q:C=l1+144
if C!=0{goto aH
}
aI:b= -1
goto a
aH: *_i32(a,uint32(C)+4)=0
*_i32(a,uint32(C))=18
goto aI
R:b= -1
goto a
S:i=l1+144
if l0==0{goto aJ
}
ac=Fn37471(m,l0)
a=m.M
if i==0{goto k
}
a9= *_i32(a,uint32(ac))
*_i32(a,uint32(i))=a9
ba= *_i32(a,uint32(ac)+4)
ad=ba
aK: *_i32(a,uint32(i)+4)=ad
k:b= -1
goto a
aJ:if i==0{goto k
}
*_i32(a,uint32(i))=18
ad=0
goto aK
T:j=l1+144
if l0==0{goto aL
}
ae=Fn37471(m,l0)
a=m.M
if j==0{goto l
}
bc= *_i32(a,uint32(ae))
*_i32(a,uint32(j))=bc
bd= *_i32(a,uint32(ae)+4)
af=bd
aM: *_i32(a,uint32(j)+4)=af
l:b= -1
goto a
aL:if j==0{goto l
}
*_i32(a,uint32(j))=18
af=0
goto aM
U:D=l1+144
if D!=0{goto aN
}
aO:aq= *_i64(a,uint32(l1)+32)
be=Fn37499(m,l0,aq,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
b= -1
goto a
aN: *_i32(a,uint32(D)+4)=0
*_i32(a,uint32(D))=18
goto aO
f:if f<0{goto e
}
if uint64(f)<=uint64(U){w=f
goto aF
}
goto e
aC:av= *_i64(a,uint32(l2))
f=av
goto f
aE:au= *_i64(a,uint32(l2))
f=au+U
goto f
aD:at= *_i64(a,uint32(l2))
f=at+(ar-T)
goto f
aG:b= -1
goto a
y:ax= *_i64(a,uint32(c)+16)
*_i64(a,uint32(l2)+16)=ax
goto z
A:ay= *_i64(a,uint32(c)+24)
*_i64(a,uint32(l2)+24)=ay
goto B
C:az= *_i64(a,uint32(c)+32)
*_i64(a,uint32(l2)+32)=az
goto D
E:aA= *_i64(a,uint32(c)+40)
*_i64(a,uint32(l2)+40)=aA
goto F
G:bh= *_i32(a,uint32(c)+48)
*_i32(a,uint32(l2)+48)=bh
goto H
I:bi=int32(*_u16(a,uint32(c)+52))
*_u16(a,uint32(l2)+52)=uint16(bi)
goto J
K:bj=int32(*_u16(a,uint32(c)+54))
*_u16(a,uint32(l2)+54)=uint16(bj)
goto L
M:bk= *_i32(a,uint32(c)+56)
*_i32(a,uint32(l2)+56)=bk
goto N
O:aC= *_i64(a,uint32(l2))
p=aC
goto d
P:aD= *_i64(a,uint32(l1)+8)
aE= *_i64(a,uint32(l1))
*_i64(a,uint32(l2)+24)=aD-aE
p=o|4
goto d
x:E=l1+144
if E!=0{goto aP
}
aQ:b= -1
goto a
aP: *_i32(a,uint32(E)+4)=0
*_i32(a,uint32(E))=18
goto aQ
w:F=l1+144
if F!=0{goto aR
}
aS:b= -1
goto a
aR: *_i32(a,uint32(F)+4)=0
*_i32(a,uint32(F))=18
goto aS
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
