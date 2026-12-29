//go:build !arm64 && !amd64

package p162
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p161"
"math"
"unsafe"
)
func Fn177(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var w,e,b,i,P,aO,y,aP,Q,aQ,aR,d,z,R,S,T int32
var aS,aT,g,A,U,V,W,aU,aV,f,B,X,Y,Z,aW,aX int32
var h,C,D,E,aa,ab,ac,aY,aZ,j,F,ad,ae,af,a0,a1 int32
var k,l,n,ag,ah,ai,aj,a2,o,p,q,r,s,c,a3,G int32
var a4,t,a5,a6,H,ak,al,a7,a8,a9,I,ba,J,bb,u,bc int32
var bd,be,am,bf,an,bg,bh,ao,bi int32
var bj,bk,bl,bm,bn,bo,ap,aq,ar,K,L,as,at,au,av,aw int64
var N,ax,ay,az,v,bp,bq,aA,br,O,bs,bt,aB,aC,aD,aE int64
var aF,aG,aH,bu,aI,aJ,aK,bv,bw,bx,by,bz,bA,x,aL,aM int64
var aN,bB int64
_,_=a5,bc
w=0
e=m.G0
b=e+ -64
m.G0=b
i= *_i32(a,uint32(l0)+28)
if uint32(i-7)<=4294967289{goto k
}
y=l0+48
aP=int32(*_u8(a,uint32(l0)+56))
if aP==4{goto l
}
Q=1
aQ=Fn11526(m,y,e+-24,Q)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=0{goto e
}
k=y
l=w
n=Q
c:ag=9
ah=k
ai=l
aj=n
m:Fn11503(m,ag,aj,0,ai,ah)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
d:m.G0=b- -64
return
b:c=Fn368(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if l2!=0{goto n
}
I=Fn166(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if I==0{goto d
}
*_i32(a,uint32(c)+216)=3
*_i32(a,uint32(c)+64)=I
J=e+ -16
bb=m.G0
u=bb-16
m.G0=u
if J!=0{goto o
}
p:m.G0=u+16
bv= *_i64(a,uint32(b)+48)
Fn391(m,c,bv)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
am=I
q:bw= *_i64(a,uint32(b)+40)
*_i64(a,uint32(c)+24)=bw
if r==0{goto r
}
s:if p==0{goto t
}
u:if o==0{goto v
}
w:if q==0{goto x
}
y:if s==0{goto z
}
A:Fn387(m,c,am)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
an=e+ -16
if an!=0{goto B
}
C:bB= *_i64(a,uint32(c)+176)
bg= *_i32(a,uint32(b)+48)
Fn369(m,c)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg!=0{goto D
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=bB
goto d
E:o=h
p=f
q=j
r=g
s=0
goto b
k:P=1
Fn11502(m,P,6)
a=m.M
aO=m.ExcPending
if aO==0{ag=P
ah=w
ai=w
aj=w
goto m
}
a:return
e:d=1
if i==d{o=d
p=d
q=d
r=d
s=d
goto b
}
z=l0- -64
R=int32(*_u8(a,uint32(l0)+72))
if R!=4{goto F
}
bk= *_i64(a,uint32(z))
*_i64(a,uint32(b)+32)=bk
g=0
f:if uint32(i)<3{goto G
}
A=l0+80
U=int32(*_u8(a,uint32(l0)+88))
if U!=4{goto H
}
bl= *_i64(a,uint32(A))
*_i64(a,uint32(b)+24)=bl
f=0
g:if i==3{goto I
}
B=l0+96
X=int32(*_u8(a,uint32(l0)+104))
if X!=4{goto J
}
bm= *_i64(a,uint32(B))
*_i64(a,uint32(b)+16)=bm
h=0
h:if 5<=uint32(i){goto K
}
C=h
D=f
i:o=C
p=D
q=d
r=g
s=1
goto b
l:bj= *_i64(a,uint32(y))
*_i64(a,uint32(b)+40)=bj
goto e
L:T=2
aS=Fn11526(m,z,e+-32,T)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{k=z
l=S
n=T
goto c
}
g=0
goto f
F:S=1
if R!=S{goto L
}
*_i64(a,uint32(b)+32)=0
g=1
goto f
K:E=l0+112
aa=int32(*_u8(a,uint32(l0)+120))
if aa!=4{goto M
}
bn= *_i64(a,uint32(E))
*_i64(a,uint32(b)+8)=bn
j=0
j:if i!=6{o=h
p=f
q=j
r=g
s=1
goto b
}
F=l0+128
ad=int32(*_u8(a,uint32(l0)+136))
if ad!=4{goto N
}
bo= *_i64(a,uint32(F))
*_i64(a,uint32(b))=bo
o=h
p=f
q=j
r=g
s=0
goto b
G:C=d
D=d
goto i
O:W=3
aU=Fn11526(m,A,e+-40,W)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{k=A
l=V
n=W
goto c
}
f=0
goto g
H:V=1
if U!=V{goto O
}
*_i64(a,uint32(b)+24)=0
f=1
goto g
I:C=d
D=f
goto i
P:Z=4
aW=Fn11526(m,B,e+-48,Z)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{k=B
l=Y
n=Z
goto c
}
h=0
goto h
J:Y=1
if X!=Y{goto P
}
*_i64(a,uint32(b)+16)=0
h=1
goto h
Q:ac=5
aY=Fn11526(m,E,e+-56,ac)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{k=E
l=ab
n=ac
goto c
}
j=0
goto j
M:ab=1
if aa!=ab{goto Q
}
*_i64(a,uint32(b)+8)=0
j=1
goto j
R:af=6
a0=Fn11526(m,F,b,af)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0!=0{goto E
}
k=F
l=ae
n=af
goto c
N:ae=1
if ad!=ae{goto R
}
*_i64(a,uint32(b))=0
o=h
p=f
q=j
r=g
s=1
goto b
n:G=e+ -16
a4=m.G0
t=a4-16
m.G0=t
if G!=0{goto S
}
T:m.G0=t+16
K= *_i64(a,uint32(b)+48)
H=0
*_i32(a,uint32(c)+212)=H
*_i64(a,uint32(c)+204)=4294967297
*_i64(a,uint32(c)+176)=K
*_i32(a,uint32(c)+68)=H
*_i32(a,uint32(c)+56)=H
L=86400
as=base.I64_div_s(K,L)
at=K-as*L
au=at>>63
av=au&L+at
ak=base.I32_wrap_i64(av)
al=60
a7=base.I32_rem_u_s(ak,al)
*_i64(a,uint32(c)+40)=base.I64_extend_i32_u(a7)
a8=base.I32_div_u_s(ak,int32(3600))
aw=base.I64_extend_i32_u(a8)
*_i64(a,uint32(c)+24)=aw
a9=base.I32_div_s(base.I32_wrap_i64(aw*4294963696+av),al)
*_i64(a,uint32(c)+32)=base.I64_extend_i32_s(a9)
N=as+au
ax=N+719468
if N< -719468{goto U
}
ay=ax
V:az=base.I64_div_s(ay,int64(146097))
v=az*-146097+ax
bp=base.I64_div_u_s(v,int64(36524))
bq=base.I64_div_u_s(v,int64(146096))
aA=1460
br=base.I64_div_u_s(v,aA)
O=v+bp-(bq+br)
bs=base.I64_div_u_s(O,aA)
bt=base.I64_div_u_s(O,int64(36500))
aB=base.I64_div_u_s(O,int64(365))
aC=v-bs+bt+aB*-365
aD=aC*5+2
if uint64(aD)<1530{goto W
}
aE= -9
X:aF=153
aG=base.I64_div_u_s(aD,aF)
aH=aE+aG
*_i64(a,uint32(c)+8)=aH
bu=base.I64_div_u_s(aG*aF+2,int64(5))
*_i64(a,uint32(c)+16)=aC-bu+1
*_i64(a,uint32(c))=base.I64_extend_i32_u(base.B2i32(aH<3))+(aB+az*400)
am=0
goto q
S: *_i64(a,uint32(t)+8)=0
a5=Fn37745(m,0,1000,t+8)
a=m.M
ap= *_i64(a,uint32(t)+8)
aq=1000000000
ar=base.I64_div_u_s(ap,aq)
*_i64(a,uint32(G))=ar
a6=base.I32_div_u_s(base.I32_wrap_i64(ap-ar*aq),int32(1000))
*_i64(a,uint32(G)+8)=base.I64_extend_i32_u(a6)
goto T
U:ay=N+573372
goto V
W:aE=3
goto X
o: *_i64(a,uint32(u)+8)=0
bc=Fn37745(m,0,1000,u+8)
a=m.M
aI= *_i64(a,uint32(u)+8)
aJ=1000000000
aK=base.I64_div_u_s(aI,aJ)
*_i64(a,uint32(J))=aK
bd=base.I32_div_u_s(base.I32_wrap_i64(aI-aK*aJ),int32(1000))
*_i64(a,uint32(J)+8)=base.I64_extend_i32_u(bd)
goto p
r:bx= *_i64(a,uint32(b)+32)
*_i64(a,uint32(c)+32)=bx
goto s
t:by= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+40)=by
goto u
v:bz= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+8)=bz
goto w
x:bA= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+16)=bA
goto y
z:x= *_i64(a,uint32(b))
if uint64(x)<70{goto Y
}
if 100<uint64(x){aN=x
goto Z
}
aL=1900
aa:aM=x+aL
*_i64(a,uint32(b))=aM
aN=aM
Z: *_i64(a,uint32(c))=aN
goto A
Y:aL=2000
goto aa
B: *_i32(a,uint32(an))=0
goto C
D:ao=0
Fn10898(m,ao,2,8668918,ao)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
}
func Fn766(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,P,b,y,k,o,l,g,z,A,Q,i,R,B,S,j int32
var T,C,U,p,V,W,X,D,E,c,d,e,q,F,Y,n int32
var Z,aa,r,ab,ac,s,G,ad,ae,H,af,f,t,ag,ah,ai int32
var aj,ak,I,al,am,u,an,ao,v,ap,aq,J,K,w,L,N int32
var ar,x,as,at,au,av,aw,O int32
var ax int64
_=W
h=0
P=m.G0
b=P-256
m.G0=b
y=b+224
k=h
o=h
l=h
g=h
z= -1
A=h
d:if z!=1{goto e
}
c=k
d=o
e=l
q=A
f:if q==0{goto g
}
f=g
h: *(*int32)(unsafe.Add(a,_consts[0]))=c
t= *_i32(a,uint32(e))
if t!=0{goto i
}
j: *_i32(a,uint32(b)+244)=c
*_i32(a,uint32(b)+240)=f
*_i32(a,uint32(b)+248)=e
*_i32(a,uint32(b)+252)=d
Fn13803(m,b+208)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(b)+244)=c
*_i32(a,uint32(b)+240)=f
*_i32(a,uint32(b)+248)=e
*_i32(a,uint32(b)+252)=d
Fn13803(m,d)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if q!=0{goto k
}
I=0
al= *(*int32)(unsafe.Add(a,_consts[1]))
if al!=0{v=I
goto b
}
am=int32(*_u8(a,uint32(b)+200))
if am!=4{goto l
}
ao= *_i32(a,uint32(b)+192)
v=ao
b: *_i32(a,uint32(b)+244)=c
*_i32(a,uint32(b)+240)=f
*_i32(a,uint32(b)+248)=e
*_i32(a,uint32(b)+252)=d
Fn13803(m,b+192)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
O=v
m:m.G0=b+256
return O
a:aq=int32(m.ExcTag)
ax=int64(m.ExcVals[0])
m.ExcPending=0
if aq==0{goto n
}
m.ExcPending=1
o:return 0
e:Q= *(*int32)(unsafe.Add(a,_consts[1]))
if Q!=0{goto p
}
*_i32(a,uint32(b)+244)=k
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=l
*_i32(a,uint32(b)+252)=o
i=Fn11462(m,(l1+28)&-8)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(i)+16)=l1
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
B=i+20
if l1!=0{goto q
}
r:S=0
*_u8(a,uint32(l1+B))=uint8(S)
*_i32(a,uint32(b)+216)=262
*_i32(a,uint32(b)+208)=i
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+244)=k
*_i32(a,uint32(b)+248)=l
*_i32(a,uint32(b)+252)=y
j=Fn11462(m,(l3+28)&-8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(j)+16)=l3
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
C=j+20
if l3!=0{goto s
}
t:U=0
*_u8(a,uint32(l3+C))=uint8(U)
*_i32(a,uint32(b)+232)=262
*_i32(a,uint32(b)+224)=j
p= *_i32(a,uint32(l0)+28)
if p!=0{goto u
}
v:W=28089328
X= *(*int32)(unsafe.Add(a,_consts[0]))
*(*int32)(unsafe.Add(a,_consts[0]))=b+16
D=b+16
E=b+12
if E==0{goto w
}
*_i32(a,uint32(D)+4)=1
*_i32(a,uint32(D))=E
c=X
d=y
e=l0+28
q=0
goto f
p:O=0
goto m
q:base.MemoryCopy(m,B,l2,l1)
goto r
s:base.MemoryCopy(m,C,l4,l3)
goto t
u:V= *_i32(a,uint32(p))
*_i32(a,uint32(p))=V+1
goto v
w:base.Wasm_trap_unreachable()
for{}
g:F= *_i32(a,uint32(l0)+8)
Y=int32(*_u8(a,uint32(F)+6))
if Y&4!=0{goto x
}
s=g
G=F
y: *_i32(a,uint32(b)+240)=s
*_i32(a,uint32(b)+244)=c
*_i32(a,uint32(b)+248)=e
*_i32(a,uint32(b)+252)=d
ad= *_i32(a,uint32(l0)+20)
ae= *_i32(a,uint32(l0)+16)
H=0
Fn12023(m,G,ad,ae,b+192,2,b+208,H,H)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
f=s
goto h
x: *_i32(a,uint32(b)+244)=c
*_i32(a,uint32(b)+240)=g
*_i32(a,uint32(b)+248)=e
*_i32(a,uint32(b)+252)=d
n=Fn11446(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,n,aa,int32(156))
r= *_i32(a,uint32(n)+8)
ab=int32(*_u8(a,uint32(r)+4))
if ab&64==0{goto z
}
A:s=n
G=n
goto y
z:ac= *_i32(a,uint32(r))
*_i32(a,uint32(r))=ac+1
goto A
i:ag= *_i32(a,uint32(t))
*_i32(a,uint32(t))=ag-1
goto j
k: *_i32(a,uint32(b)+244)=c
*_i32(a,uint32(b)+240)=f
*_i32(a,uint32(b)+248)=e
*_i32(a,uint32(b)+252)=d
Fn13803(m,b+192)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(b)+244)=c
*_i32(a,uint32(b)+240)=f
*_i32(a,uint32(b)+248)=e
*_i32(a,uint32(b)+252)=d
Fn13860(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l: *_i32(a,uint32(b)+244)=c
*_i32(a,uint32(b)+240)=f
*_i32(a,uint32(b)+248)=e
*_i32(a,uint32(b)+252)=d
u=0
Fn743(m,u,u,9478058,u)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
v=I
goto b
n:J=int32(ax)
m.G0=b
K= *_i32(a,uint32(J+4))
w= *_i32(a,uint32(J))
L=b+12
N= *_i32(a,uint32(w)+4)
if N==0{goto c
}
if L==0{goto c
}
ar= *_i32(a,uint32(w))
if ar==L{goto B
}
x=0
C:if x!=0{goto D
}
Fn14365(m,w,K)
a=m.M
aw=m.ExcPending
if aw!=0{goto o
}
base.Wasm_trap_unreachable()
for{}
c:base.Wasm_trap_unreachable()
for{}
B:x=N
goto C
D:as= *_i32(a,uint32(b)+252)
at= *_i32(a,uint32(b)+248)
au= *_i32(a,uint32(b)+244)
av= *_i32(a,uint32(b)+240)
k=au
o=as
l=at
g=av
z=x
A=K
goto d
}
func Fn1627(m*base.Module,l0 int32,l1 int32){a:=m.M
var aQ,g,aR,ae,aS,l,aT,n,e,aU,aV,o,aW,af,aX,x int32
var y,ag,ah,ai,p,aj,q,ak,aY,z,aZ,a0,a1,A,al,am int32
var a2,a3,a4,an,ao,a5,a6,a7,b,d,ap,B,aq,ar,as,C int32
var a8,a9,ba,at,bb,bc,c,D,bd,be,E,bf,au,r,F,bg int32
var bh,av,G,H,bi,bj,aw,ax,I,ay,i,J,bk,bl,K,bm int32
var az,s,L,bn,bo,aA,N,O,bp,bq,aB,aC,P,aD,t,br int32
var aE,Q,aF,R,aG,bs,j,S,bt,bu,T,bv,aH,u,U,bw int32
var bx,aI,V,W,by,bz,aJ,aK,X,aL,bA,bB,bC,v,bD,bE int32
var bF,aM,bG,aN,k,bH,bI,bJ,bK,Y,bL,bM,Z,f,aa,w int32
var aO,bN,bO,bP,bQ,bR,ab,bS,bT,ac,bU,bV,bW,h,ad,bX int32
var aP,bY,bZ int32
_=bb
aQ=m.G0
g=aQ-32
m.G0=g
aR= *_i32(a,uint32(l0)+28)
if aR!=1{goto u
}
n=l0+48
e= *(*int32)(unsafe.Add(a,_consts[2]))
aU=int32(*_u8(a,uint32(l0)+56))
if aU==8{goto v
}
z=e
w:if z==0{goto x
}
a0= *_i32(a,uint32(z)+4)
Fn11503(m,3,1,a0+20,0,n)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
b:m.G0=g+32
return
u:ae=1
Fn11502(m,ae,ae)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
l=0
Fn11503(m,1,l,l,l,l)
a=m.M
aT=m.ExcPending
if aT==0{goto b
}
a:return
e:A= *_i32(a,uint32(l0)+16)
al=A-16
am= *_i32(a,uint32(al))
if am==0{goto y
}
an= *_i32(a,uint32(n))
ao= *_i32(a,uint32(an-16))
if ao==0{goto z
}
b= *_i32(a,uint32(ao))
d= *_i32(a,uint32(am))
ap= *_i32(a,uint32(d)+4)
if(base.B2i32(14<uint32(ap))|int32(base.Ui32(int32(10855))>>(uint(ap)%32)))&1==0{goto A
}
B=A-12
aq= *_i32(a,uint32(B))
if aq!=0{goto B
}
C:as=10401464
D:C=int32(*_u8(a,uint32(as)+9))
a8=Fn1619(m,d,b,C,1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8==0{goto E
}
ba= *_i32(a,uint32(b)+32)
if ba!=0{goto c
}
at= *_i32(a,uint32(d)+32)
if at==0{goto c
}
bb=Fn15390(m,b,at)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
c= *_i32(a,uint32(B))
if c==0{goto c
}
D=Fn1729(m,b)
a=m.M
if D!=0{goto F
}
G:E=1
bf= *_i32(a,uint32(b)+4)
if bf!=E{I=E
goto i
}
au= *_i32(a,uint32(b)+44)
if au==0{I=E
goto i
}
r=au
H:F=Fn1729(m,r)
a=m.M
if F==0{goto j
}
bg= *_i32(a,uint32(F)+4)
if bg!=0{goto j
}
*_i32(a,uint32(F)+4)=c
bh= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bh+1
j:av= *_i32(a,uint32(r)+12)
if av!=0{goto I
}
J:ax= *_i32(a,uint32(r)+24)
if ax!=0{r=ax
goto H
}
I=1
i:ay=I
K:if ay==0{goto c
}
i= *_i32(a,uint32(b)+12)
if i==0{goto c
}
J=Fn1729(m,i)
a=m.M
if J!=0{goto L
}
M:K=1
bm= *_i32(a,uint32(i)+4)
if bm!=K{P=K
goto k
}
az= *_i32(a,uint32(i)+44)
if az==0{P=K
goto k
}
s=az
N:L=Fn1729(m,s)
a=m.M
if L==0{goto l
}
bn= *_i32(a,uint32(L)+4)
if bn!=0{goto l
}
*_i32(a,uint32(L)+4)=c
bo= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bo+1
l:aA= *_i32(a,uint32(s)+12)
if aA!=0{goto O
}
P:aC= *_i32(a,uint32(s)+24)
if aC!=0{s=aC
goto N
}
P=1
k:aD=P
Q:if aD==0{goto c
}
t=i
R:br= *_i32(a,uint32(t)+4)
if br==1{goto S
}
T:Q=t
U:aF= *_i32(a,uint32(Q)+24)
if aF!=0{j=aF
goto m
}
R= *_i32(a,uint32(Q)+20)
if R==b{goto c
}
if R!=0{Q=R
goto U
}
aG=0
Fn13876(m,aG,9479599,aG)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
c:bA= *_i32(a,uint32(b)+20)
if bA!=0{goto V
}
W:bC= *_i32(a,uint32(b)+4)
switch bC-2{case 0:goto X
case 1:goto Y
default:case 9:goto Z
case 12:goto aa
}
n:ac=Fn15399(m,d,b)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if ac==0{goto f
}
bV= *_i32(a,uint32(d)+32)
Fn1775(m,bV,ac)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
h=ac
d:ad= *_i32(a,uint32(B))
if ad==0{goto o
}
bX= *_i32(a,uint32(ad)+8)
aP=bX+1
if aP==0{goto o
}
*_i32(a,uint32(ad)+8)=aP
o:Fn1735(m,h,l1,al)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto b
v:if e==0{goto e
}
aV= *_i32(a,uint32(n))
o= *_i32(a,uint32(aV)+16)
if o==e{goto e
}
aW=int32(*_u8(a,uint32(e)+16))
if aW&1!=0{goto ab
}
ai=o
ac:p= *_i32(a,uint32(ai)+8)
aj=base.B2i32(p==e)
if p==e{q=aj
goto g
}
if p!=0{ai=p
goto ac
}
q=aj
g:ak=q
ad:if ak!=0{goto e
}
aY= *(*int32)(unsafe.Add(a,_consts[2]))
z=aY
goto w
ab:af= *_i32(a,uint32(o)+312)
if af==0{goto ae
}
aX= *_i32(a,uint32(o)+328)
x=aX
y=af-1
af:ag= *_i32(a,uint32(x))
ah=base.B2i32(ag==e)
if ag==e{q=ah
goto g
}
if y!=0{x=x+4
y=y-1
goto af
}
q=ah
goto g
ae:ak=0
goto ad
x:Fn11503(m,9,1,0,18,n)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
y:a2= *_i32(a,uint32(A)+16)
a3= *_i32(a,uint32(a2)+4)
*_i32(a,uint32(g))=a3
Fn13876(m,0,9202913,g)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
z:a5= *_i32(a,uint32(an)+16)
a6= *_i32(a,uint32(a5)+4)
*_i32(a,uint32(g)+16)=a6
Fn13876(m,0,9202913,g+16)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto b
A: *_i32(a,uint32(l1)+8)=2
goto b
B:ar= *_i32(a,uint32(aq)+4)
if ar!=0{as=ar
goto D
}
goto C
E: *_i32(a,uint32(l1)+8)=2
goto b
F:bd= *_i32(a,uint32(D)+4)
if bd==0{*_i32(a,uint32(D)+4)=c
be= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=be+1
goto G
}
ay=0
goto K
I:G=av
ag:H=Fn1729(m,G)
a=m.M
if H==0{goto p
}
bi= *_i32(a,uint32(H)+4)
if bi!=0{goto p
}
*_i32(a,uint32(H)+4)=c
bj= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bj+1
p:aw= *_i32(a,uint32(G)+24)
if aw!=0{G=aw
goto ag
}
goto J
L:bk= *_i32(a,uint32(J)+4)
if bk==0{*_i32(a,uint32(J)+4)=c
bl= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bl+1
goto M
}
aD=0
goto Q
O:N=aA
ah:O=Fn1729(m,N)
a=m.M
if O==0{goto q
}
bp= *_i32(a,uint32(O)+4)
if bp!=0{goto q
}
*_i32(a,uint32(O)+4)=c
bq= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bq+1
q:aB= *_i32(a,uint32(N)+24)
if aB!=0{N=aB
goto ah
}
goto P
m:S=Fn1729(m,j)
a=m.M
if S!=0{goto ai
}
aj:T=1
bv= *_i32(a,uint32(j)+4)
if bv!=T{X=T
goto r
}
aH= *_i32(a,uint32(j)+44)
if aH==0{X=T
goto r
}
u=aH
ak:U=Fn1729(m,u)
a=m.M
if U==0{goto s
}
bw= *_i32(a,uint32(U)+4)
if bw!=0{goto s
}
*_i32(a,uint32(U)+4)=c
bx= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bx+1
s:aI= *_i32(a,uint32(u)+12)
if aI!=0{goto al
}
am:aK= *_i32(a,uint32(u)+24)
if aK!=0{u=aK
goto ak
}
X=1
r:aL=X
an:if aL!=0{t=j
goto R
}
goto c
S:aE= *_i32(a,uint32(t)+12)
if aE!=0{j=aE
goto m
}
goto T
ai:bt= *_i32(a,uint32(S)+4)
if bt==0{*_i32(a,uint32(S)+4)=c
bu= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bu+1
goto aj
}
aL=0
goto an
al:V=aI
ao:W=Fn1729(m,V)
a=m.M
if W==0{goto t
}
by= *_i32(a,uint32(W)+4)
if by!=0{goto t
}
*_i32(a,uint32(W)+4)=c
bz= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bz+1
t:aJ= *_i32(a,uint32(V)+24)
if aJ!=0{V=aJ
goto ao
}
goto am
V:Fn15401(m,b)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto W
f:Fn1428(m,11,C)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
aa:bP= *_i32(a,uint32(d)+32)
bQ= *_i32(a,uint32(bP)+44)
if bQ!=0{goto ap
}
ab=Fn15399(m,d,b)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if ab==0{goto f
}
bT= *_i32(a,uint32(d)+32)
*_i32(a,uint32(bT)+44)=ab
h=ab
goto d
Z:Z= *_i32(a,uint32(b)+16)
f= *_i32(a,uint32(b)+12)
if f!=0{goto aq
}
ar:bN= *_i32(a,uint32(d)+32)
Fn1776(m,bN,f,Z)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
h=f
goto d
X:bF= *_i32(a,uint32(b)+8)
aM= *_i32(a,uint32(b)+36)
if aM!=0{goto as
}
aN=0
at:k=Fn15437(m,d,bF,aN)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if k==0{goto h
}
if b==k{goto h
}
bI= *_i32(a,uint32(k)+4)
if bI==16{goto h
}
Fn15401(m,k)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
Fn447(m,k)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
h:Y=Fn15399(m,d,b)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if Y==0{goto f
}
Fn1582(m,Y)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
h=Y
goto d
Y:v= *_i32(a,uint32(d)+16)
if v==0{goto n
}
bD= *_i32(a,uint32(v)+4)
if bD!=3{goto n
}
*_i32(a,uint32(b)+20)=d
bE= *_i32(a,uint32(d)+12)
if bE!=0{*_i32(a,uint32(b)+28)=v
*_i32(a,uint32(v)+24)=b
*_i32(a,uint32(d)+16)=b
h=b
goto d
}
*_i32(a,uint32(d)+16)=b
*_i32(a,uint32(d)+12)=b
h=b
goto d
as:bG= *_i32(a,uint32(aM)+8)
aN=bG
goto at
aq:aa= *_i32(a,uint32(d)+16)
if aa==0{goto au
}
*_i32(a,uint32(aa)+24)=f
av: *_i32(a,uint32(d)+16)=Z
*_i32(a,uint32(f)+28)=aa
w=f
aw: *_i32(a,uint32(w)+20)=d
if w==Z{goto ax
}
aO= *_i32(a,uint32(w)+24)
if aO!=0{w=aO
goto aw
}
ax: *_i64(a,uint32(b)+12)=0
goto ar
au: *_i32(a,uint32(d)+12)=f
goto av
ap:Fn1427(m,3,8918424,C)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn2329(m*base.Module,l0 int32,l1 int64,l2 int64,l3 int32){a:=m.M
var u,d,e,v,b,w,i,x,y,z,A,j,B,C,D,E int32
var F,G,H,g,c,I,J,K,L,k,N,O,P,l,Q,n int32
var R,o,S,p,T,U,V,W,q,X,f,h,Y,r,Z int32
var s,t,aa,ab int64
_,_,_=F,O,U
u=m.G0
d=u-32
m.G0=d
e=d+20
s=l1-513
if 10<uint64(s){goto f
}
switch base.I32_wrap_i64(s)-1{case 0:goto g
case 1:goto h
case 2:goto i
case 3:goto j
case 4:goto k
case 5:goto l
case 6:goto m
case 7:goto e
case 8:goto n
case 9:goto o
default:}
b=21237932
a:w= *_i32(a,uint32(b)+8)
*_i32(a,uint32(e)+8)=w
ab= *_i64(a,uint32(b))
*_i64(a,uint32(e))=ab
p:i= *_i32(a,uint32(d)+24)
x= *_i32(a,uint32(d)+28)
y= *_i32(a,uint32(d)+20)
z=int32(*_u8(a,uint32(l0)+8))
switch z-6{case 0:goto q
default:case 2:goto r
}
s:Fn13646(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
q:if i!=0{goto t
}
g=1520
u:if l2&268435456!=0{goto v
}
U=m.T0[g].(func(*base.Module,int32,int64,int32,int32)int32)(m,l0,l2,l3,0)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
d:if l3==0{goto b
}
W=int32(*_u8(a,uint32(l3)+8))
if W!=7{goto b
}
q=int32(*_u8(a,uint32(l0)+8))
if l2&134217728!=0{goto w
}
if q&255!=2{goto b
}
x:X= *_i32(a,uint32(l3))
f=Fn13251(m,X,8497425,7)
a=m.M
if f==0{goto b
}
h= *_i32(a,uint32(f))
Y= *_i32(a,uint32(f)+4)
r= *_i32(a,uint32(f)+8)
*_i32(a,uint32(l0)+8)=r
*_i32(a,uint32(l0)+4)=Y
*_i32(a,uint32(l0))=h
if r&65280==0{goto b
}
Z= *_i32(a,uint32(h))
*_i32(a,uint32(h))=Z+1
b:m.G0=d+32
return
g:b=21237956
goto a
h:b=21237968
goto a
n:b=21237980
goto a
i:b=21237992
goto a
j:b=21238004
goto a
k:b=21238016
goto a
l:b=21238028
goto a
m:b=21238040
goto a
o:b=21238052
goto a
e:v= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(e)+8)=v
aa= *(*int64)(unsafe.Add(a,_consts[4]))
*_i64(a,uint32(e))=aa
goto p
f:t=l1-257
if 20<uint64(t){goto y
}
switch base.I32_wrap_i64(t)-1{case 0:goto z
case 1:goto A
case 2,3,4,5,6,7,8,9,10,11,12,13:goto e
case 14:goto B
case 15:goto C
case 16:goto D
case 17:goto E
case 18:goto F
case 19:goto G
default:b=21237824
goto a
}
y:if l1!=1024{goto e
}
b=21238064
goto a
F:b=21237920
goto a
E:b=21237908
goto a
D:b=21237896
goto a
C:b=21237884
goto a
G:b=21237872
goto a
B:b=21237860
goto a
A:b=21237848
goto a
z:b=21237836
goto a
r:A= *_i32(a,uint32(l0))
j= *_i32(a,uint32(A)+16)
B= *_i32(a,uint32(j)+264)
if B!=0{goto s
}
Fn13803(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
if l2&268435456!=0{goto H
}
if l2&134217728!=0{goto I
}
*_i32(a,uint32(l0)+8)=2
goto d
c:return
H:D= *_i32(a,uint32(j)+4)
*_i32(a,uint32(d)+16)=D+20
E= *(*int32)(unsafe.Add(a,_consts[5]))
F=Fn11991(m,E,0,9001549,d+16)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
*_i32(a,uint32(l0)+8)=1
goto b
I: *_i32(a,uint32(l0)+8)=1
goto d
t:g=x
goto u
v:c= *_i32(a,uint32(l0))
I=int32(*_u8(a,uint32(c)+4))
if I&64==0{goto J
}
K:K=m.T0[g].(func(*base.Module,int32,int64,int32,int32)int32)(m,l0,l2,l3,0)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
if K== -1{goto L
}
o= *_i32(a,uint32(c)+4)
if o&64!=0{goto d
}
S= *_i32(a,uint32(c))
p=S-1
*_i32(a,uint32(c))=p
if p!=0{goto d
}
if o&128!=0{goto M
}
Fn11415(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
goto d
J:J= *_i32(a,uint32(c))
*_i32(a,uint32(c))=J+1
goto K
L:if i!=0{goto N
}
k=8436966
O: *_i32(a,uint32(d))=k
*_i32(a,uint32(d)+4)=c+20
N= *(*int32)(unsafe.Add(a,_consts[5]))
O=Fn11991(m,N,0,9563949,d)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
l= *_i32(a,uint32(c)+4)
if l&64!=0{goto b
}
Q= *_i32(a,uint32(c))
n=Q-1
*_i32(a,uint32(c))=n
if n!=0{goto b
}
if l&128!=0{goto P
}
Fn11415(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
goto b
N:k=y
goto O
P:Fn38023(m,c)
a=m.M
goto b
M:Fn38023(m,c)
a=m.M
goto d
w:if q&255==1{goto x
}
goto b
goto b
}
func Fn2344(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ar,b,H,I,w,j,h,n,as,at,o,J,x,au,y,av int32
var aw,K,ax,L,p,N,O,z,ay,az,aA,P,aB,Q,R,aC int32
var A,S,T,B,aD,U,V,q,W,r,aE,aF,aG,X,aH,Y int32
var Z,aa,s,aI,aJ,aK,aL,ab,aM,ac,d,t,ad,C,aN,aO int32
var ae,aP,aQ,aR,u,af,D,aS,E,aT,aU,ag,aV,ah,ai,aj int32
var aW,aX,F,G,aY,k,c,e,aZ,a0,a1,l,a2,a3,i,a4 int32
var ak,al,am,an,a5,a6,a7,f,g,ao int32
var a8,v,ap,aq int64
_,_,_,_,_=av,az,aF,aJ,aT
ar=m.G0
b=ar-48
m.G0=b
*_i64(a,uint32(b)+8)=0
H= *_i32(a,uint32(l0))
I= *_i32(a,uint32(H)+16)
if I!=0{goto e
}
ao=1
f:m.G0=b+48
return ao
e:w=H+20
j=0
h=w
n=w
g:as=int32(*_u8(a,uint32(h)))
at=int32(*_u8(a,uint32(l1+as)))
if at!=0{goto h
}
d=j
t=n
i:ad= *(*int32)(unsafe.Add(a,_consts[6]))
if ad==0{goto j
}
if d!=0{goto k
}
l: *_i32(a,uint32(b)+12)=0
Fn13803(m,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *(*int32)(unsafe.Add(a,_consts[7]))
f=aR
g=6
b: *_i32(a,uint32(l0)+8)=g
*_i32(a,uint32(l0))=f
ao=base.B2i32(ad==0)
goto f
m:u=C-t
if d!=0{goto n
}
E=u
o:aT=Fn13743(m,b+8,E,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
ag= *_i32(a,uint32(b)+8)
aV= *_i32(a,uint32(ag)+16)
ah=aV
ai=ag
aj=E
p:if u!=0{goto q
}
r:aW= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aW)+16)=aj
Fn13803(m,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
F= *_i32(a,uint32(b)+8)
if F!=0{goto s
}
a7= *(*int32)(unsafe.Add(a,_consts[7]))
f=a7
g=262
goto b
h:o=h-n
if j!=0{goto t
}
y=o
u:av=Fn13743(m,b+8,y,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
K= *_i32(a,uint32(b)+8)
ax= *_i32(a,uint32(K)+16)
L=K
p=y
N=ax
v:if o!=0{goto w
}
x:O= *_i32(a,uint32(b)+8)
*_i32(a,uint32(O)+16)=p
z=p+2
ay= *_i32(a,uint32(b)+12)
if uint32(ay)<=uint32(z){goto y
}
Q=O
R=p
z:aC=8998
*_u16(a,uint32(R+Q)+20)=uint16(aC)
A= *_i32(a,uint32(b)+8)
*_i32(a,uint32(A)+16)=z
a8=int64(*_u8(a,uint32(h)))
S=0
*_u8(a,uint32(b)+47)=uint8(S)
T=S
B=b+16
v=a8
A:ap=10
aq=base.I64_div_u_s(v,ap)
aD=base.I32_wrap_i64(v-aq*ap)|48
*_u8(a,uint32(B+30))=uint8(aD)
U=1
V=B-U
q=T+U
if 9<uint64(v){T=q
B=V
v=aq
goto A
}
W= *_i32(a,uint32(A)+16)
r=W+q
aE= *_i32(a,uint32(b)+12)
if uint32(aE)<=uint32(r){goto B
}
Y=A
Z=W
C:if q!=0{goto D
}
E:aa= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aa)+16)=r
s=r+1
aI= *_i32(a,uint32(b)+12)
if uint32(aI)<=uint32(s){goto F
}
ab=aa
G:aM=59
*_u8(a,uint32(ab+s+19))=uint8(aM)
ac= *_i32(a,uint32(b)+8)
*_i32(a,uint32(ac)+16)=s
d=ac
t=h+1
goto i
t:J= *_i32(a,uint32(j)+16)
x=J+o
au= *_i32(a,uint32(b)+12)
if uint32(x)<uint32(au){L=j
p=x
N=J
goto v
}
y=x
goto u
a:return 0
w:base.MemoryCopy(m,L+N+20,n,o)
goto x
y:az=Fn13743(m,b+8,z,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
P= *_i32(a,uint32(b)+8)
aB= *_i32(a,uint32(P)+16)
Q=P
R=aB
goto z
B:aF=Fn13743(m,b+8,r,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
X= *_i32(a,uint32(b)+8)
aH= *_i32(a,uint32(X)+16)
Y=X
Z=aH
goto C
D:base.MemoryCopy(m,Y+Z+20,V+31,q)
goto E
F:aJ=Fn13743(m,b+8,s,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(b)+8)
ab=aL
goto G
j:C=h+1
if uint32(w+I)<=uint32(C){goto m
}
j=d
h=C
n=t
goto g
k:aN=int32(*_u8(a,uint32(d)+4))
if aN&64!=0{goto c
}
aO= *_i32(a,uint32(d))
ae=aO-1
*_i32(a,uint32(d))=ae
if ae!=0{goto c
}
Fn11415(m,d)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
c: *_i32(a,uint32(b)+8)=0
goto l
n:af= *_i32(a,uint32(d)+16)
D=af+u
aS= *_i32(a,uint32(b)+12)
if uint32(D)<uint32(aS){ah=af
ai=d
aj=D
goto p
}
E=D
goto o
q:base.MemoryCopy(m,ah+ai+20,t,u)
goto r
s:G=0
aY= *_i32(a,uint32(F)+16)
*_u8(a,uint32(F+aY)+20)=uint8(G)
k=262
c= *_i32(a,uint32(b)+8)
if c==G{f=G
g=k
goto b
}
e= *_i32(a,uint32(c)+16)
aZ= *_i32(a,uint32(b)+12)
if uint32(aZ)<=uint32(e){goto H
}
a0=int32(*_u8(a,uint32(c)+4))
if a0&64!=0{goto d
}
a1= *_i32(a,uint32(c))
if a1!=1{goto d
}
l=Fn11467(m,c,1,e,24)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i64(a,uint32(l)+8)=0
*_i32(a,uint32(l)+16)=e
a3= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=a3& -513
f=l
g=k
goto b
H:f=c
g=k
goto b
d:i=Fn11462(m,(e+28)&-8)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(i)+16)=e
*_i64(a,uint32(i))=94489280513
*_i64(a,uint32(i)+8)=0
ak= *_i32(a,uint32(c)+16)
if uint32(e)<uint32(ak){goto I
}
al=ak
J:am=al+1
if am!=0{goto K
}
L:a5=int32(*_u8(a,uint32(c)+4))
if a5&64!=0{f=i
g=k
goto b
}
a6= *_i32(a,uint32(c))
*_i32(a,uint32(c))=a6-1
f=i
g=k
goto b
I:al=e
goto J
K:an=20
base.MemoryCopy(m,i+an,c+an,am)
goto L
}
func Fn2466(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var N,O,P,b,s,Q,R,S,T,U,V,W,t,e,X,Y int32
var u,Z,aa,v,c,ab,w,ac,x,ad,ae,y,af,ag,o,ah int32
var ai,g,aj,ak,al,z,am,A,an,ao,ap,aq,ar,as,at,au int32
var av,j,aw,ax,ay,az,B,aA,h,aB,aC,aD,aE,f,p,aF int32
var aG,aH,aI,k,aJ,aK,aL,aM,aN,C,aO,D,aP,E,aQ,F int32
var d,G,H,aR,aS,q,I,aT,aU,J,K,aV,aW,i,aX,l int32
var aY,aZ,a0,a1,a2,L,a3,a4,r,a5,a6,a7,n,a8,a9,ba int32
var bb,bc,bd,be,bf,bg,bh int32
var bi,bj int64
_,_,_,_=a6,a8,bb,bg
N=m.G0
O=m.G4
if N-O<65536{goto k
}
P=m.G0
b=P-128
m.G0=b
*_i32(a,uint32(b)+84)=0
s= *_i32(a,uint32(l0)+28)
if l2==10{goto l
}
*_i32(a,uint32(b)+68)=b+120
*_i32(a,uint32(b)+64)=b+124
U=Fn11538(m,s,8696614,b- -64)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U== -1{goto b
}
m:W= *_i32(a,uint32(b)+124)
t=0
e=Fn11241(m,W,9137603,8,t,t)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if e==0{goto n
}
Y= *_i32(a,uint32(e))
if Y==27830688{goto o
}
v=0
if base.B2i32(l5==v)&base.B2i32(l2!=10)==v{goto p
}
h=0
aB=Fn11115(m,e,h,h,h)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{f=h
goto c
}
aD=Fn11115(m,e,-2147483648,b+84,8)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD== -1{goto d
}
f=h
c:if f!=0{n=f
goto f
}
p= *_i32(a,uint32(b)+84)
if p==0{n=f
goto f
}
switch l2-3{case 0:goto q
default:case 7:goto r
}
a3=m.T0[l4].(func(*base.Module,int32)int32)(m,p)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
r=a3
g:a5= *_i32(a,uint32(b)+84)
a6=Fn37926(m,a5)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
n=r
f:if n!=0{goto s
}
be= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b))=be
*_i32(a,uint32(b)+4)=l3
Fn10898(m,0,2,8944953,b)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
d:bg=Fn11207(m,e,3)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+128
return
k:base.Wasm_trap_unreachable()
for{}
l: *_i32(a,uint32(b+52))=b+88
*_i32(a,uint32(b+48))=b+96
*_i32(a,uint32(b)+44)=b+104
*_i32(a,uint32(b)+40)=b+112
*_i32(a,uint32(b)+36)=b+120
*_i32(a,uint32(b)+32)=b+124
Q=Fn11538(m,s,8794535,b+32)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q== -1{goto b
}
bi= *_i64(a,uint32(b)+96)
if bi<=0{goto t
}
bj= *_i64(a,uint32(b)+88)
if 0<bj{goto m
}
Fn11511(m,5,9426023,0)
a=m.M
T=m.ExcPending
if T==0{goto b
}
a:return
t:Fn11511(m,4,9426023,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
n: *_i32(a,uint32(l1)+8)=2
goto b
o:u=0
Z=Fn11115(m,e,u,b+84,8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!= -1{f=u
goto c
}
goto d
p:c=Fn11229(m,e,-1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if c==0{goto u
}
x= *_i32(a,uint32(c)+16)
if x<0{goto v
}
o=Fn11473(m,c+20,x)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(c)+16)
g=Fn2629(m,ai,o,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if g==0{goto w
}
if l2==10{goto x
}
au=m.T0[l5].(func(*base.Module,int32)int32)(m,g)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
j=au
y:aw= *_i32(a,uint32(g)+24)
m.T0[aw].(func(*base.Module,int32))(m,g)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn38023(m,o)
a=m.M
ay=int32(*_u8(a,uint32(c)+4))
if ay&64!=0{f=j
goto c
}
az= *_i32(a,uint32(c))
B=az-1
*_i32(a,uint32(c))=B
if B!=0{f=j
goto c
}
Fn11415(m,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
f=j
goto c
u:w=0
Fn10898(m,w,2,9146590,w)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto d
v:ad=int32(*_u8(a,uint32(c)+4))
if ad&64!=0{goto h
}
ae= *_i32(a,uint32(c))
y=ae-1
*_i32(a,uint32(c))=y
if y!=0{goto h
}
Fn11415(m,c)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
h: *_i32(a,uint32(b)+16)=2147483647
Fn10898(m,0,2,8583460,b+16)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto d
w:Fn38023(m,o)
a=m.M
ak=int32(*_u8(a,uint32(c)+4))
if ak&64!=0{goto i
}
al= *_i32(a,uint32(c))
z=al-1
*_i32(a,uint32(c))=z
if z!=0{goto i
}
Fn11415(m,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
i:A=0
Fn10898(m,A,2,8449913,A)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto d
x:ao= *_i32(a,uint32(b)+112)
ap= *_i32(a,uint32(b)+104)
aq= *_i32(a,uint32(b)+96)
ar= *_i32(a,uint32(b)+88)
as=Fn2591(m,g,ao,ap,aq,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
j=as
goto y
q:aO= *(*int32)(unsafe.Add(a,_consts[8]))
D=Fn13251(m,aO,8852266,22)
a=m.M
if D==0{goto z
}
aP= *_i32(a,uint32(D))
E= *_i32(a,uint32(20+aP))
aQ= *(*int32)(unsafe.Add(a,_consts[7]))
if E!=0{goto A
}
F=aQ
B:d=F
C:if d==0{goto D
}
G= *_i32(a,uint32(d)+16)
if G==4{goto E
}
q=G
F:if q==3{goto G
}
J=q
H:if J!=2{goto j
}
K=2
aV=Fn13678(m,d+20,K,8746113,K)
a=m.M
if aV!=0{goto j
}
i=1
e:aX= *_i32(a,uint32(b)+84)
l=Fn2638(m,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if l==0{L=0
goto I
}
aZ=Fn2665(m,l,i)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(l)+24)
m.T0[a1].(func(*base.Module,int32))(m,l)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
L=aZ
I:r=L
goto g
r:aF= *_i32(a,uint32(b)+112)
aG= *_i32(a,uint32(b)+104)
aH= *_i32(a,uint32(b)+96)
aI= *_i32(a,uint32(b)+88)
k=Fn2638(m,p)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if k==0{C=0
goto J
}
aK=Fn2591(m,k,aF,aG,aH,aI)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(k)+24)
m.T0[aM].(func(*base.Module,int32))(m,k)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
C=aK
J:r=C
goto g
z:d=0
goto C
A:F=E
goto B
D:i=0
goto e
E:H=4
aR=Fn13678(m,d+20,H,8879606,H)
a=m.M
if aR!=0{aS= *_i32(a,uint32(d)+16)
q=aS
goto F
}
i=1
goto e
j:aW=Fn37968(m,d+20)
a=m.M
i=base.B2i32(aW!=0)
goto e
G:I=3
aT=Fn13678(m,d+20,I,8578816,I)
a=m.M
if aT!=0{aU= *_i32(a,uint32(d)+16)
J=aU
goto H
}
i=1
goto e
s:a8=Fn11207(m,e,3)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *(*int32)(unsafe.Add(a,_consts[9]))
bb=Fn11547(m,l1,ba)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(l1))
*_i32(a,uint32(bd-8))=n
goto b
}
func Fn2548(m*base.Module,l0 int32,l1 int32){a:=m.M
var aU,aV,aW,d,aX,V,aY,j,aZ,k,c,a0,a1,l,a2,W int32
var a3,w,x,X,Y,Z,n,aa,o,ab,a4,y,a5,z,a6,a7 int32
var a8,ac,a9,ba,bb,A,bc,bd,be,ad,bf,ae,bg,b,af,bh int32
var ag,bi,B,ah,p,q,f,bj,bk,C,r,bl,bm,bn,bo,g int32
var ai,aj,ak,s,t,u,al,bp,h,D,E,bq,am,F,i,an int32
var G,H,br,ao,e,I,J,v,K,bs,bt,ap,bu,aq,bv,ar int32
var bw,as,at,au,av,aw,ax,L,ay,az,N,aA,aB,aC,bx,aD int32
var O,aE,aF,aG int32
var by,aH,bz,aI int64
var aJ,aK,P,aL,Q,aM,aN,R,aO,S,aP,aQ,T,aR,U,aS float64
var aT float64
aU=m.G0
aV=m.G4
if aU-aV<65536{goto g
}
aW=m.G0
d=aW-16
m.G0=d
aX= *_i32(a,uint32(l0)+28)
if aX!=3{goto h
}
k=l0+48
c= *(*int32)(unsafe.Add(a,_consts[9]))
a0=int32(*_u8(a,uint32(l0)+56))
if a0==8{goto i
}
y=c
j:if y!=0{goto k
}
Fn11503(m,9,1,0,18,k)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
b:m.G0=d+16
return
g:base.Wasm_trap_unreachable()
for{}
h:V=3
Fn11502(m,V,V)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
j=0
Fn11503(m,1,j,j,j,j)
a=m.M
aZ=m.ExcPending
if aZ==0{goto b
}
a:return
e:A=l0+80
bc=int32(*_u8(a,uint32(l0)+88))
if bc==4{goto l
}
bd=Fn11526(m,A,d+8,3)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd==0{goto m
}
bz= *_i64(a,uint32(d)+8)
aI=bz
n:ae=0
bg= *_i32(a,uint32(k))
b= *_i32(a,uint32(bg-8))
if b==ae{aF=ae
goto o
}
af= *_i32(a,uint32(b)+8)
if 0<af{goto p
}
q:aF=1
o:if aF==1{goto r
}
aG=2
s: *_i32(a,uint32(l1)+8)=aG
goto b
k:ba= *_i32(a,uint32(y)+4)
Fn11503(m,3,1,ba+20,0,k)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto b
c:z=l0- -64
a6=int32(*_u8(a,uint32(l0)+72))
if a6==4{goto t
}
a7=Fn11526(m,z,d,2)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7!=0{goto e
}
ac=0
Fn11503(m,9,2,ac,ac,z)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto b
i:if c==0{goto c
}
a1= *_i32(a,uint32(k))
l= *_i32(a,uint32(a1)+16)
if l==c{goto c
}
a2=int32(*_u8(a,uint32(c)+16))
if a2&1!=0{goto u
}
Z=l
v:n= *_i32(a,uint32(Z)+8)
aa=base.B2i32(n==c)
if n==c{o=aa
goto d
}
if n!=0{Z=n
goto v
}
o=aa
d:ab=o
w:if ab!=0{goto c
}
a4= *(*int32)(unsafe.Add(a,_consts[9]))
y=a4
goto j
u:W= *_i32(a,uint32(l)+312)
if W==0{goto x
}
a3= *_i32(a,uint32(l)+328)
w=a3
x=W-1
y:X= *_i32(a,uint32(w))
Y=base.B2i32(X==c)
if X==c{o=Y
goto d
}
if x!=0{w=w+4
x=x-1
goto y
}
o=Y
goto d
x:ab=0
goto w
t:by= *_i64(a,uint32(z))
*_i64(a,uint32(d))=by
goto e
l:aH= *_i64(a,uint32(A))
*_i64(a,uint32(d)+8)=aH
aI=aH
goto n
m:ad=0
Fn11503(m,9,3,ad,ad,A)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto b
p:bh= *_i32(a,uint32(b)+uint32(_consts[10]))
if bh!=0{goto z
}
ag=1752
A:aJ=float64(100)
aK=base.F64_div(base.F64_sub(aJ,base.F64_convert_i32_s(base.I32_wrap_i64(aI))),aJ)
P=base.F64_mul(aK,aK)
bi= *_i32(a,uint32(b)+4)
B=bi
ah=af
p=0
B:if 0<B{goto C
}
aD=B
O=ah
D:aE=p+1
if aE<O{B=aD
ah=O
p=aE
goto B
}
goto q
z:ag=1751
goto A
C:q=0
E:f=m.T0[ag].(func(*base.Module,int32,int32,int32)int32)(m,b,q,p)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(b)+uint32(_consts[10]))
if bk!=0{goto F
}
r=f<<2
bl= *_i32(a,uint32(b+6200+r))
bm= *_i32(a,uint32(r+(b+2064)))
bn= *_i32(a,uint32(r+(b+1040)))
bo= *_i32(a,uint32(r+(b+16)))
g=bl
ai=bm
aj=bn
ak=bo
G:aL=float64(255)
Q=base.F64_mul(base.F64_add(base.F64_mul(P,base.F64_add(base.F64_div(base.F64_convert_i32_s(ak),aL),float64(-0.5))),float64(0.5)),aL)
if base.F64_lt(Q,float64(0))!=0{goto H
}
aM=Q
I:if base.F64_gt(Q,float64(255))!=0{goto J
}
aN=aM
K:s=base.I32_trunc_sat_f64_s(aN)
R=float64(255)
aO=float64(0)
S=base.F64_mul(base.F64_add(base.F64_mul(P,base.F64_add(base.F64_div(base.F64_convert_i32_s(aj),R),float64(-0.5))),float64(0.5)),R)
if base.F64_lt(S,aO)!=0{goto L
}
aP=S
M:if base.F64_gt(S,float64(255))!=0{goto N
}
aQ=aP
O:t=base.I32_trunc_sat_f64_s(aQ)
T=float64(255)
aR=float64(0)
U=base.F64_mul(base.F64_add(base.F64_mul(P,base.F64_add(base.F64_div(base.F64_convert_i32_s(ai),T),float64(-0.5))),float64(0.5)),T)
if base.F64_lt(U,aR)!=0{goto P
}
aS=U
Q:if base.F64_gt(U,float64(255))!=0{goto R
}
aT=aS
S:u=base.I32_trunc_sat_f64_s(aT)
al=0
bp= *_i32(a,uint32(b)+uint32(_consts[10]))
if bp==al{goto T
}
G=t<<8+s<<16+u+g<<24
U:if G== -1{goto V
}
aA=G
W:Fn2721(m,b,q,p,aA)
a=m.M
aB=q+1
aC= *_i32(a,uint32(b)+4)
if aB<aC{q=aB
goto E
}
bx= *_i32(a,uint32(b)+8)
aD=aC
O=bx
goto D
F:C=255
g=int32(uint32(f)>>24)&127
ai=f&C
aj=int32(uint32(f)>>8)&C
ak=int32(uint32(f)>>16)&C
goto G
H:aM=float64(0)
goto I
J:aN=float64(255)
goto K
L:aP=aO
goto M
N:aQ=R
goto O
P:aS=aR
goto Q
R:aT=T
goto S
T:h= *_i32(a,uint32(b)+12)
if 0<h{goto X
}
Y: *_i32(a,uint32(b)+12)=h+1
F=h
Z:i=b+F<<2
*_i32(a,uint32(i+1040))=t
*_i32(a,uint32(i+16))=s
*_i32(a,uint32(i+2064))=u
*_i32(a,uint32(i)+uint32(_consts[11]))=g
*_i32(a,uint32(i+3088))=0
an=F
aa:G=an
goto U
X:D=b+3088
E=al
ab:bq= *_i32(a,uint32(D))
if bq!=0{goto ac
}
am=E+1
if h!=am{D=D+4
E=am
goto ab
}
if h==256{an= -1
goto aa
}
goto Y
ac:F=E
goto Z
V:H=0
br= *_i32(a,uint32(b)+uint32(_consts[10]))
if br==H{goto ad
}
N=t<<8+s<<16+u+g<<24
f:aA=N
goto W
ae:e=b+6200
I=1
J= -1
v=H
K=H
af:bs= *_i32(a,uint32(e-3112))
if bs==0{goto ag
}
ax=I
L=J
ay=v
ah:az=K+1
if ao!=az{e=e+4
I=ax
J=L
v=ay
K=az
goto af
}
N=L
goto f
ad:ao= *_i32(a,uint32(b)+12)
if 0<ao{goto ae
}
N= -1
goto f
ag:bt= *_i32(a,uint32(e-5160))
ap=bt-t
bu= *_i32(a,uint32(e-6184))
aq=bu-s
bv= *_i32(a,uint32(e-4136))
ar=bv-u
bw= *_i32(a,uint32(e))
as=bw-g
at=ap*ap+aq*aq+ar*ar+as*as
au=I|base.B2i32(at<v)
if au!=0{goto ai
}
av=v
aj:if au!=0{goto ak
}
aw=J
al:ax=0
L=aw
ay=av
goto ah
ai:av=at
goto aj
ak:aw=K
goto al
r:aG=3
goto s
}
func Fn2870(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aw,b,d,f,v,U,V,W,ax,g,X,w,ay,Y,x,h int32
var y,Z,z,i,az,A,aa,B,j,aA,C,k,ab,D,aB,E int32
var l,ac,F,aC,G,ad,aD,ae,af,n,e,o,ag,c,ah,ai int32
var aE,p,aj,H,aF,ak,I,q,J,al,K,r,aG,L,am,N int32
var s,aH,O,t,an,P,aI,Q,u,ao,R,aJ,S,ap,aK,aq int32
var ar,as,at,au,av,T int32
var aL int64
aw=m.G0
b=aw-32
m.G0=b
aL= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(l0)+64)=aL+base.I64_extend_i32_u(l2)<<3
d=int32(*_u8(a,uint32(l0)+72))
f=l2+d
if uint32(f)<=31{if l2==0{T=f
}else{base.MemoryCopy(m,l0+d+73,l1,l2)
T=f
}
}else{if d==0{n=0
}else{v=32-d
if v!=0{base.MemoryCopy(m,l0+73+d,l1,v)
}else{}
U= *_i32(a,uint32(l0)+32)
V= *_i32(a,uint32(l0)+73)
W=U+V
*_i32(a,uint32(l0)+32)=W
ax= *_i32(a,uint32(l0)+36)
g= *_i32(a,uint32(l0)+77)
X=base.B2i32(uint32(W)<uint32(U))
w=ax+(g+X)
*_i32(a,uint32(l0)+36)=w
ay= *_i32(a,uint32(l0)+40)
if g==w{Y=X
}else{Y=0
}
if uint32(w)<uint32(g){x=1
}else{x=Y
}
h= *_i32(a,uint32(l0)+81)
y=ay+(x+h)
*_i32(a,uint32(l0)+40)=y
if h==y{Z=x
}else{Z=0
}
if uint32(y)<uint32(h){z=1
}else{z=Z
}
i= *_i32(a,uint32(l0)+85)
az= *_i32(a,uint32(l0)+44)
A=z+(i+az)
*_i32(a,uint32(l0)+44)=A
if i==A{aa=z
}else{aa=0
}
if uint32(A)<uint32(i){B=1
}else{B=aa
}
j= *_i32(a,uint32(l0)+89)
aA= *_i32(a,uint32(l0)+48)
C=B+(j+aA)
*_i32(a,uint32(l0)+48)=C
*_i32(a,uint32(b))=V
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b)+8)=h
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+16)=j
k= *_i32(a,uint32(l0)+93)
*_i32(a,uint32(b)+20)=k
if j==C{ab=B
}else{ab=0
}
if uint32(C)<uint32(j){D=1
}else{D=ab
}
aB= *_i32(a,uint32(l0)+52)
E=D+(k+aB)
*_i32(a,uint32(l0)+52)=E
l= *_i32(a,uint32(l0)+97)
*_i32(a,uint32(b)+24)=l
if k==E{ac=D
}else{ac=0
}
if uint32(E)<uint32(k){F=1
}else{F=ac
}
aC= *_i32(a,uint32(l0)+56)
G=F+(l+aC)
*_i32(a,uint32(l0)+56)=G
ad= *_i32(a,uint32(l0)+101)
*_i32(a,uint32(b)+28)=ad
aD= *_i32(a,uint32(l0)+60)
if G==l{ae=F
}else{ae=0
}
if uint32(G)<uint32(l){af=1
}else{af=ae
}
*_i32(a,uint32(l0)+60)=ad+aD+af
Fn2871(m,l0,b)
a=m.M
n=v
}
e=f&31
if uint32(n+32)<=uint32(l2){o=n
for{ag= *_i32(a,uint32(l0)+32)
c=l1+o
ah= *_i32(a,uint32(c))
ai=ag+ah
*_i32(a,uint32(l0)+32)=ai
aE= *_i32(a,uint32(l0)+36)
p= *_i32(a,uint32(c+4))
aj=base.B2i32(uint32(ai)<uint32(ag))
H=aE+(p+aj)
*_i32(a,uint32(l0)+36)=H
aF= *_i32(a,uint32(l0)+40)
if p==H{ak=aj
}else{ak=0
}
if uint32(H)<uint32(p){I=1
}else{I=ak
}
q= *_i32(a,uint32(c+8))
J=aF+(I+q)
*_i32(a,uint32(l0)+40)=J
if q==J{al=I
}else{al=0
}
if uint32(J)<uint32(q){K=1
}else{K=al
}
r= *_i32(a,uint32(c+12))
aG= *_i32(a,uint32(l0)+44)
L=K+(r+aG)
*_i32(a,uint32(l0)+44)=L
if r==L{am=K
}else{am=0
}
if uint32(L)<uint32(r){N=1
}else{N=am
}
s= *_i32(a,uint32(c+16))
aH= *_i32(a,uint32(l0)+48)
O=N+(s+aH)
*_i32(a,uint32(l0)+48)=O
*_i32(a,uint32(b))=ah
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b)+8)=q
*_i32(a,uint32(b)+12)=r
*_i32(a,uint32(b)+16)=s
t= *_i32(a,uint32(c+20))
*_i32(a,uint32(b)+20)=t
if s==O{an=N
}else{an=0
}
if uint32(O)<uint32(s){P=1
}else{P=an
}
aI= *_i32(a,uint32(l0)+52)
Q=P+(t+aI)
*_i32(a,uint32(l0)+52)=Q
u= *_i32(a,uint32(c+24))
*_i32(a,uint32(b)+24)=u
if t==Q{ao=P
}else{ao=0
}
if uint32(Q)<uint32(t){R=1
}else{R=ao
}
aJ= *_i32(a,uint32(l0)+56)
S=R+(u+aJ)
*_i32(a,uint32(l0)+56)=S
ap= *_i32(a,uint32(c+28))
*_i32(a,uint32(b)+28)=ap
aK= *_i32(a,uint32(l0)+60)
if S==u{aq=R
}else{aq=0
}
if uint32(S)<uint32(u){ar=1
}else{ar=aq
}
*_i32(a,uint32(l0)+60)=ap+aK+ar
Fn2871(m,l0,b)
a=m.M
as=o+32
if uint32(o- -64)<=uint32(l2){o=as
continue
}
break
break
}
at=as
}else{at=n
}
au=l0+73
if e!=0{base.MemoryCopy(m,au,l1+at,e)
}else{}
av=32-e
if av!=0{base.MemoryFill(m,au+e,int32(0),av)
}else{}
T=e
}
*_u8(a,uint32(l0)+72)=uint8(T)
m.G0=b+32
return
}
func Fn2985(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,A,B,C,D,e,f,b,g,aq,E,u,ar,F,v,G int64
var as,H,I,h,J,K,at,L,N,w,au,i,av,x,O,aw int64
var P,ax,Q,R,S,j,T,c,k,U,V,W,X,Y,Z,aa int64
var ab,l,ac,n,y,ad,o,ae,af,ag,z,ah,ai,p,q,aj int32
var d,r,ak,al,am,s,an,ao,ap int32
t= *_i64(a,uint32(l1))
if 32<=uint64(t){goto b
}
aq= *_i64(a,uint32(l1)+24)
E=aq+2870177450012600261
c:ab=l1+40
u=E+t
l=base.I32_wrap_i64(t)&31
if 8<=uint32(l){goto d
}
N=u
ah=ab
ai=l
e:w=N
p=ah
q=ai
f:if uint32(q)<4{goto g
}
aj=4
au=int64(*_u32(a,uint32(p)))
i=base.I64_rotl(au*-7046029288634856825^w,int64(23))*-4417276706812531889+1609587929392839161
d=q-aj
r=p+aj
h:if d==0{j=i
goto a
}
if d&1==0{goto i
}
ak=1
av=int64(*_u8(a,uint32(r)))
x=base.I64_rotl(av*2870177450012600261^i,int64(11))* -7046029288634856825
al=r+ak
am=d-ak
j:if d==1{j=x
goto a
}
O=x
s=al
an=am
k:aw=int64(*_u8(a,uint32(s+1)))
P=2870177450012600261
ax=int64(*_u8(a,uint32(s)))
Q=11
R= -7046029288634856825
S=base.I64_rotl(aw*P^base.I64_rotl(ax*P^O,Q)*R,Q)*R
ao=2
ap=an-ao
if ap!=0{O=S
s=s+ao
an=ap
goto k
}
j=S
a:T=(int64(uint64(j)>>33)^j)* -4417276706812531889
c=(int64(uint64(T)>>29)^T)*1609587929392839161
k=int64(uint64(c)>>32)^c
U=56
V=65280
W=40
X=16711680
Y=24
Z=4278190080
aa=8
*_i64(a,uint32(l0))=k<<(uint(U)%64)|k&V<<(uint(W)%64)|(k&X<<(uint(Y)%64)|k&Z<<(uint(aa)%64))|(int64(uint64(c)>>(uint(aa)%64))&Z|int64(uint64(c)>>(uint(Y)%64))&X|(int64(uint64(c)>>(uint(W)%64))&V|int64(uint64(c)>>(uint(U)%64))))
return
b:A= *_i64(a,uint32(l1)+16)
B= *_i64(a,uint32(l1)+8)
C= *_i64(a,uint32(l1)+24)
D= *_i64(a,uint32(l1)+32)
e= -4417276706812531889
f=31
b= -7046029288634856825
g=8796714831421723037
E=((((base.I64_rotl(A,int64(7))+base.I64_rotl(B,int64(1))+base.I64_rotl(C,int64(12))+base.I64_rotl(D,int64(18))^base.I64_rotl(B*e,f)*b)*b-g^base.I64_rotl(A*e,f)*b)*b-g^base.I64_rotl(C*e,f)*b)*b-g^base.I64_rotl(D*e,f)*b)*b-g
goto c
d:ac=8
n=l-ac
if n&ac==0{goto l
}
v=u
y=ab
ad=l
m:if uint32(n)<8{w=v
p=y
q=n
goto f
}
G=v
o=y
ae=ad
n:as= *_i64(a,uint32(o))
H= -4417276706812531889
I=31
h= -7046029288634856825
J=27
K=8796714831421723037
at= *_i64(a,uint32(o+8))
L=base.I64_rotl(base.I64_rotl(base.I64_rotl(as*H,I)*h^G,J)*h-K^base.I64_rotl(at*H,I)*h,J)*h-K
af=16
ag=o+af
z=ae-af
if 7<uint32(z){G=L
o=ag
ae=z
goto n
}
N=L
ah=ag
ai=z
goto e
l:ar= *_i64(a,uint32(l1)+40)
F= -7046029288634856825
v=base.I64_rotl(base.I64_rotl(ar*-4417276706812531889,int64(31))*F^u,int64(27))*F-8796714831421723037
y=l1+48
ad=n
goto m
g:i=w
d=q
r=p
goto h
i:x=i
al=r
am=d
goto j
}
func Fn3710(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,H,b,I,J,K,L,N,O,r,n,s,P,t,u,Q int32
var R,c,e,v,w,S,x,f,y,T,h,U,V,W,X,z int32
var Y,Z,d,g,aa,A,ab,o,ac,ad,ae,af,ag,ah,ai,i int32
var aj,B,ak,C,al,j,am,an,ao,ap,aq,ar,as,at,D,au int32
var av,aw,k,ax,ay,az,p,E,F,q,aA,G,aB int32
l=0
H=m.G0
b=H-96
m.G0=b
*_i32(a,uint32(b)+72)=l
I= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+40))=b+68
J= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(b)+20)=J
*_i32(a,uint32(b+32))=b+84
*_i32(a,uint32(b+36))=b+76
*_i32(a,uint32(b+44))=b- -64
*_i32(a,uint32(b+48))=b+72
*_i32(a,uint32(b)+16)=b+92
*_i32(a,uint32(b)+24)=b+88
*_i32(a,uint32(b)+28)=b+80
K=Fn11538(m,I,9600755,b+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto b
}
N= *_i32(a,uint32(b)+92)
O= *_i32(a,uint32(N))
r=O-24
n= *_i32(a,uint32(r))
if n==0{goto j
}
t= *_i32(a,uint32(b)+72)
if t==0{goto k
}
u=Fn3674(m,n,t,5)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if u==0{goto l
}
R= *_i32(a,uint32(r))
c=R
e=u
m:v= *_i32(a,uint32(b)+88)
w= *_i32(a,uint32(b)+84)
S=m.G0
x=16
f=S-x
m.G0=f
y=f+12
T=m.G0
h=T-x
m.G0=h
U=int32(*(*uint8)(unsafe.Add(a,_consts[13])))
if U&1!=0{goto n
}
o:if c!=0{goto p
}
Fn37790(m,9260851,9131565,111,8451374)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+96
return
a:return
j:s=0
Fn13876(m,s,9048938,s)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
l: *_i32(a,uint32(l1)+8)=2
goto b
k:c=n
e=0
goto m
c:m.G0=f+16
switch k-5{case 0:goto q
case 1:p=3
goto d
default:}
ax=Fn35913(m,k)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(b))=ax
Fn10898(m,0,2,8627008,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i64(a,uint32(l1))= -1
p=4
d: *_i32(a,uint32(l1)+8)=p
if e==0{goto b
}
E= *_i32(a,uint32(e))
if E!=0{goto r
}
e:Fn11415(m,e)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
s:if j!=0{k=j
goto c
}
ar= *_i32(a,uint32(f)+12)
as=Fn35910(m,c,ar,0,f+8)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!= -1{goto t
}
u:au= *_i32(a,uint32(c)+4)
k=au
goto c
n:Fn36001(m,1,9760140,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto o
v:Fn37790(m,9260558,9131565,115,8451374)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
w:Fn37790(m,9260445,9131565,114,8451374)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
x:Fn37790(m,9260634,9131565,113,8451374)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
y:Fn37790(m,9560263,9131565,112,8451374)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
p:W= *_i32(a,uint32(c))
X=int32(*_u16(a,uint32(W)+48))
if X!=2{goto y
}
if v==0{goto x
}
if w==0{goto w
}
if y==0{goto v
}
z=Fn35922(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if z!=0{j=z
goto f
}
Z=m.G0
d=Z-32
m.G0=d
g=Fn35964(m,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if g==0{i=l
goto g
}
A= *_i32(a,uint32(c))
ab= *_i32(a,uint32(A)+8)
o=ab+1
*_i32(a,uint32(A)+8)=o
*_i32(a,uint32(h+12))=o
*_i32(a,uint32(d+16))=b- -64
*_i32(a,uint32(d)+12)=w
*_i32(a,uint32(d)+8)=v
*_i32(a,uint32(d)+4)=110
*_i32(a,uint32(d))=o
ac=Fn36067(m,g,8390463,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac== -1{goto h
}
ae=Fn35917(m,c,e,g)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{goto i
}
ag=Fn36067(m,g,8390571,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag== -1{goto h
}
i=g
g:m.G0=d+32
if i!=0{goto z
}
A:al= *_i32(a,uint32(c)+4)
j=al
f:m.G0=h+16
goto s
i:Fn36070(m,g,1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
i=l
goto g
h: *_i32(a,uint32(c)+4)= -3
goto i
z:aj= *_i32(a,uint32(h)+12)
B=Fn35965(m,c,i,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(y))=B
C=0
if C<=B{j=C
goto f
}
goto A
B:av=Fn35914(m,c,D,1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
k=av
goto c
t:D= *_i32(a,uint32(f)+8)
if D!=0{goto B
}
goto u
q:p=2
goto d
r:F=E
q=e+4
C:Fn35919(m,F)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
G= *_i32(a,uint32(q))
if G!=0{F=G
q=q+4
goto C
}
goto e
goto e
}
func Fn3953(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,t,u,af,i,v,ag,w,x,y,z,ah,ai,aj,ak,A int32
var B,C,al,D,E,F,G,j,b,d,f,H,I,am,g,c int32
var k,h,l,n,J,an,K,L,N,ao,ap,aq,O,ar,P,o int32
var Q,R,p,S,T,U,V,W,as,at,au,q,X,Y,Z,aa int32
var av,aw,ax,r,ab,ac,ad,ae,ay,az,aA,aB,s int32
e=0
*_i32(a,uint32(l0)+36)=e
t= *_i32(a,uint32(l0)+40)
if t!=0{goto e
}
f:D=e
E=e
F=e
G=0
g:j=G
b=D
d=E
f=F
H=t
c:if j==0{goto h
}
*_i32(a,uint32(l1))=d+1
R=int32(*_u8(a,uint32(d)))
p=base.I32_extend8_s(R)
S=R-65
if 190<=uint32(S){goto i
}
q=H&255*190+S-24510
*_i32(a,uint32(l0)+24)=q
if 23750<=uint32(q){goto j
}
r= *_i32(a,uint32(q<<2)+uint32(_consts[14]))
*_i32(a,uint32(l0)+24)=r
if r==2097151{goto k
}
*_i32(a,uint32(l0)+12)=b+1
aB= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aB+b<<2))=r
a:j=0
goto c
b:return s
l:ak= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(ak){goto m
}
B= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(l0)+8)
if uint32(C)<=uint32(B){goto n
}
*_i32(a,uint32(l0)+40)=0
al= *_i32(a,uint32(l1))
D=B
E=al
F=C
G=1
goto g
e:u=1
af=int32(*_u8(a,uint32(l0)+33))
if af!=u{goto l
}
i=0
*_i32(a,uint32(l0)+40)=i
*_u8(a,uint32(l0)+33)=uint8(i)
v= *_i32(a,uint32(l0)+16)
if v==i{s=u
goto b
}
ag= *_i32(a,uint32(l0)+8)
w= *_i32(a,uint32(l0)+20)
x= *_i32(a,uint32(l0)+12)
if uint32(ag)<uint32(w+x){goto o
}
z=w<<2
if z!=0{goto p
}
q:ai= *_i32(a,uint32(l0)+12)
aj= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=ai+aj
goto f
o:y=1
*_i32(a,uint32(l0)+40)=y
*_u8(a,uint32(l0)+33)=uint8(y)
return 15
p:ah= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,ah+x<<2,v,z)
goto q
m:A=14
*_i32(a,uint32(l0)+36)=A
s=A
goto b
n:return 15
h:I= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(I){goto r
}
am= *_i32(a,uint32(l0)+12)
g=I
c=am
s:k= *_i32(a,uint32(l0)+8)
if uint32(k)<=uint32(c){s=15
goto b
}
h=g+1
*_i32(a,uint32(l1))=h
l=int32(*_u8(a,uint32(g)))
n=base.I32_extend8_s(l)
if 0<=n{goto t
}
if uint32((n+1)&255)<=129{goto u
}
if l2==h{goto v
}
j=1
b=c
d=h
f=k
H=n
goto c
r:return 0
w:return 0
d:if uint32(o)<uint32(l2){g=o
c=Q
goto s
}
goto w
t:J=c+1
*_i32(a,uint32(l0)+12)=J
an= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(an+c<<2))=l
o=h
Q=J
goto d
u:K= *_i32(a,uint32(l0)+16)
if K==0{goto x
}
L= *_i32(a,uint32(l0)+20)
if uint32(k)<uint32(L+c){goto y
}
N=L<<2
if N!=0{goto z
}
A:ap= *_i32(a,uint32(l0)+12)
aq= *_i32(a,uint32(l0)+20)
O=ap+aq
*_i32(a,uint32(l0)+12)=O
ar= *_i32(a,uint32(l1))
o=ar
Q=O
goto d
x:return 1
y: *_i32(a,uint32(l1))=g
return 15
z:ao= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,ao+c<<2,K,N)
goto A
v:P=14
*_i32(a,uint32(l0)+36)=P
*_i32(a,uint32(l0)+40)=l
return P
i:if 0<=p{goto B
}
C:T= *_i32(a,uint32(l0)+16)
if T==0{goto D
}
U= *_i32(a,uint32(l0)+20)
if uint32(f)<uint32(U+b){goto E
}
W=U<<2
if W!=0{goto F
}
G:at= *_i32(a,uint32(l0)+12)
au= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=at+au
goto a
B: *_i32(a,uint32(l1))=d
goto C
D:return 1
E:V=1
*_i32(a,uint32(l0)+40)=V
*_u8(a,uint32(l0)+33)=uint8(V)
return 15
F:as= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,as+b<<2,T,W)
goto G
j:if 0<=p{goto H
}
I:X= *_i32(a,uint32(l0)+16)
if X==0{goto J
}
Y= *_i32(a,uint32(l0)+20)
if uint32(f)<uint32(Y+b){goto K
}
aa=Y<<2
if aa!=0{goto L
}
M:aw= *_i32(a,uint32(l0)+12)
ax= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=aw+ax
goto a
H: *_i32(a,uint32(l1))=d
goto I
J:return 1
K:Z=1
*_i32(a,uint32(l0)+40)=Z
*_u8(a,uint32(l0)+33)=uint8(Z)
return 15
L:av= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,av+b<<2,X,aa)
goto M
k:if 0<=p{goto N
}
O:ab= *_i32(a,uint32(l0)+16)
if ab==0{goto P
}
ac= *_i32(a,uint32(l0)+20)
if uint32(f)<uint32(ac+b){goto Q
}
ae=ac<<2
if ae!=0{goto R
}
S:az= *_i32(a,uint32(l0)+12)
aA= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=az+aA
goto a
N: *_i32(a,uint32(l1))=d
goto O
P:return 1
Q:ad=1
*_i32(a,uint32(l0)+40)=ad
*_u8(a,uint32(l0)+33)=uint8(ad)
return 15
R:ay= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,ay+b<<2,ab,ae)
goto S
}
func Fn4313(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aB,c,d,aC,j,v,w,k,aD,l,x,n,y,z,aE,aF int32
var A,B,aG,C,o,aH,p,D,q,E,F,aI,G,H,aJ,e int32
var aK,aL,I,J,K,L,N,aM,O,P,r,Q,h,aN,aO,R int32
var S,T,U,V,aP,W,aQ,aR,aS,aT,aU,i,aV,aW,X,Y int32
var Z,aa,ab,aX,ac,aY,aZ,a0,a1,ad,ae,s,a2,t,af,u int32
var ag,ah,a3,a4,ai,aj,a5,f,a6,a7,ak,al,am,an,ao,a8 int32
var ap,aq,g,a9,ba,ar,as,at,au,av,bb,aw,ax,ay,az,aA int32
var bc,bd,be,b int32
var bf,bg,bh,bi,bj int64
aB=m.G0
c=aB-48
m.G0=c
d= *_i32(a,uint32(l1)+40)
aC=int32(*_u8(a,uint32(l1)+44))
if aC&1!=0{goto o
}
r=d-179
if 10<uint32(r){goto e
}
Q=int32(1)<<(uint(r)%32)
if Q&161!=0{goto f
}
if Q&66==0{goto p
}
Fn4265(m,l0,l1,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
q:i= *_i32(a,uint32(l0)+16)
aV= *_i32(a,uint32(i))
aW= *_i32(a,uint32(i)+8)
X= *_i32(a,uint32(aV+aW<<2-4))
Y= *_i32(a,uint32(X)+4)
Z=Y-179
if int32(1)<<(uint(Z)%32)&165!=0{goto r
}
aa=0
s:ab=0
if base.B2i32(aa==ab)&base.B2i32(Y!=101)==ab{goto t
}
u:ac= *_i32(a,uint32(i)+8)
if ac==0{goto v
}
*_i32(a,uint32(i)+8)=ac-1
v:goto q
a:m.G0=c+48
return b
c:bd=Fn4315(m,l0,l1)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
b=bd
goto a
d:aA=1
Fn4265(m,l0,l1,aA)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
b=aA
goto a
g:ay=d-31
if int32(1)<<(uint(ay)%32)&1553!=0{goto w
}
az=0
x:if az!=0{goto d
}
if d!=101{goto c
}
goto d
h:b=0
goto a
i:g= *_i32(a,uint32(l0)+16)
a9= *_i32(a,uint32(g))
ba= *_i32(a,uint32(g)+8)
ar= *_i32(a,uint32(a9+ba<<2-4))
as= *_i32(a,uint32(ar)+4)
at=as-179
if int32(1)<<(uint(at)%32)&165!=0{goto y
}
au=0
z:av=0
if base.B2i32(au==av)&base.B2i32(as!=101)==av{goto A
}
B:aw= *_i32(a,uint32(g)+8)
if aw==0{goto C
}
*_i32(a,uint32(g)+8)=aw-1
C:goto i
o:j=d-178
if 11<uint32(j){goto g
}
v=int32(1)<<(uint(j)%32)
if v&322==0{goto D
}
C= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(C)+8)
if o==0{goto j
}
aH= *_i32(a,uint32(C))
p=aH+o<<2-4
D=o
E:q= *_i32(a,uint32(p))
E= *_i32(a,uint32(q)+12)
F= *_i32(a,uint32(q)+4)
if base.B2i32(d==F)&base.B2i32(E==2)!=0{H=q
goto F
}
aI=Fn4148(m,F,E,64)
a=m.M
if aI!=0{goto j
}
G=D-1
if G!=0{p=p-4
D=G
goto E
}
j:H=0
F:if H==0{goto G
}
H:e= *_i32(a,uint32(l0)+16)
aK= *_i32(a,uint32(e))
aL= *_i32(a,uint32(e)+8)
I= *_i32(a,uint32(aK+aL<<2-4))
J= *_i32(a,uint32(I)+4)
K=J-179
if int32(1)<<(uint(K)%32)&165!=0{goto I
}
L=0
J:N=0
if base.B2i32(L==N)&base.B2i32(J!=101)==N{goto K
}
L:O= *_i32(a,uint32(e)+8)
if O==0{goto M
}
*_i32(a,uint32(e)+8)=O-1
M:goto H
D:if v&2180!=0{goto d
}
if j!=0{goto g
}
w= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(w)+8)
if k==0{goto k
}
aD= *_i32(a,uint32(w))
l=aD+k<<2-4
x=k
N:n= *_i32(a,uint32(l))
y= *_i32(a,uint32(n)+4)
z=y-179
if 7<uint32(z){goto l
}
if int32(1)<<(uint(z)%32)&161==0{goto l
}
aE= *_i32(a,uint32(n)+12)
if aE==2{B=n
goto O
}
l:aF=Fn4148(m,y,2,64)
a=m.M
if aF!=0{goto k
}
A=x-1
if A!=0{l=l-4
x=A
goto N
}
k:B=0
O:if B!=0{goto i
}
Fn4265(m,l0,l1,25)
a=m.M
aG=m.ExcPending
if aG==0{b=1
goto a
}
b:return 0
G:Fn4265(m,l0,l1,25)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
b=1
goto a
P:P= *_i32(a,uint32(e)+8)
if P==0{goto Q
}
*_i32(a,uint32(e)+8)=P-1
Q: *_i32(a,uint32(l0)+48)=3190
b=1
goto a
I:L=base.B2i32(uint32(K)<=7)
goto J
K:aM= *_i32(a,uint32(I)+12)
if aM==2{goto P
}
goto L
f:ae= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(ae)+8)
if s==0{goto m
}
a2= *_i32(a,uint32(ae))
t=a2+s<<2-4
af=s
R:u= *_i32(a,uint32(t))
ag= *_i32(a,uint32(u)+4)
ah=ag-179
if 7<uint32(ah){goto n
}
if int32(1)<<(uint(ah)%32)&161==0{goto n
}
a3= *_i32(a,uint32(u)+12)
if a3==2{aj=u
goto S
}
n:a4=Fn4148(m,ag,2,64)
a=m.M
if a4!=0{goto m
}
ai=af-1
if ai!=0{t=t-4
af=ai
goto R
}
m:aj=0
S:if aj==0{goto T
}
U:f= *_i32(a,uint32(l0)+16)
a6= *_i32(a,uint32(f))
a7= *_i32(a,uint32(f)+8)
ak= *_i32(a,uint32(a6+a7<<2-4))
al= *_i32(a,uint32(ak)+4)
am=al-179
if int32(1)<<(uint(am)%32)&165!=0{goto V
}
an=0
W:ao=0
if base.B2i32(an==ao)&base.B2i32(al!=101)==ao{goto X
}
Y:ap= *_i32(a,uint32(f)+8)
if ap==0{goto Z
}
*_i32(a,uint32(f)+8)=ap-1
Z:goto U
e:ad=d-35
if 6<uint32(ad){goto c
}
if int32(1)<<(uint(ad)%32)&97==0{goto c
}
goto f
p:if r!=10{goto e
}
aa:h= *_i32(a,uint32(l0)+16)
aN= *_i32(a,uint32(h))
aO= *_i32(a,uint32(h)+8)
R= *_i32(a,uint32(aN+aO<<2-4))
S= *_i32(a,uint32(R)+4)
T=S-179
if int32(1)<<(uint(T)%32)&165!=0{goto ab
}
U=0
ac:V=0
if base.B2i32(U==V)&base.B2i32(S!=101)==V{goto ad
}
ae:W= *_i32(a,uint32(h)+8)
if W==0{goto af
}
*_i32(a,uint32(h)+8)=W-1
af:goto aa
ag:aQ=Fn4268(m,l0,l1,2)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
if aQ==0{goto ah
}
*_i32(a,uint32(l0)+48)=3186
b=1
goto a
ab:U=base.B2i32(uint32(T)<=7)
goto ac
ad:aP= *_i32(a,uint32(R)+12)
if aP==2{goto ag
}
goto ae
ah: *_i32(a,uint32(l0)+60)=2
aS= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aS)+8)=0
aT= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aT)+144)=3
b=1
goto a
ai:bf= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(c)+40)=bf
*_i64(a,uint32(c)+24)=0
bg= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(c)+32)=bg
bh= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(c)+16)=bh
bi= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(c)+8)=bi
bj= *_i64(a,uint32(l1))
*_i64(a,uint32(c))=bj
*_i32(a,uint32(c)+40)=189
aY=Fn4268(m,l0,c,2)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
if aY==0{goto aj
}
*_i32(a,uint32(l0)+48)=3186
b=0
goto a
r:aa=base.B2i32(uint32(Z)<=7)
goto s
t:aX= *_i32(a,uint32(X)+12)
if aX==2{goto ai
}
goto u
aj: *_i32(a,uint32(l0)+60)=2
a0= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(a0)+8)=0
a1= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(a1)+144)=3
b=1
goto a
T:Fn4265(m,l0,l1,25)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
b=1
goto a
ak:aq= *_i32(a,uint32(f)+8)
if aq==0{goto al
}
*_i32(a,uint32(f)+8)=aq-1
al: *_i32(a,uint32(l0)+48)=3190
goto h
V:an=base.B2i32(uint32(am)<=7)
goto W
X:a8= *_i32(a,uint32(ak)+12)
if a8==2{goto ak
}
goto Y
am:ax= *_i32(a,uint32(g)+8)
if ax==0{goto an
}
*_i32(a,uint32(g)+8)=ax-1
an: *_i32(a,uint32(l0)+48)=3190
goto h
y:au=base.B2i32(uint32(at)<=7)
goto z
A:bb= *_i32(a,uint32(ar)+12)
if bb==2{goto am
}
goto B
w:az=base.B2i32(uint32(ay)<=10)
goto x
}
func Fn5599(m*base.Module,l0 int32,l1 int32){a:=m.M
var ap,e,B,o,aq,ar,C,D,as,h,c,at,au,i,av,E int32
var aw,p,q,F,G,H,j,I,k,J,ax,r,ay,az,aA,s int32
var aB,aC,K,aD,aE,aF,L,N,aG,aH,aI,O,P,aJ,Q,R int32
var aK,S,T,U,aL,V,W,aM,aN,X,b,Y,aO,aP,Z,aQ int32
var aa,aR,ab,aS,ac,aT,aU,g,aV,ad,l,t,u,aW,aX,aY int32
var ae,aZ,a0,v,a1,a2,d,a3,af,ag,a4,a5,ah,w,x,ai int32
var y,aj,n,a6,ak,a7,al,a8,a9,ba,z,f,bb,bc,am,bd int32
var an,be,bf,bg,bh,bi,A,bj,ao,bk int32
_=bh
ap=m.G0
e=ap-16
m.G0=e
B= *_i32(a,uint32(l0)+28)
if B!=3{goto o
}
h=l0+48
c= *(*int32)(unsafe.Add(a,_consts[15]))
at=int32(*_u8(a,uint32(l0)+56))
if at==8{goto p
}
r=c
q:if r==0{goto r
}
az= *_i32(a,uint32(r)+4)
Fn11503(m,3,1,az+20,0,h)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b:m.G0=e+16
return
s:ao=0
Fn10898(m,ao,8,8971465,ao)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:if l!=0{goto t
}
u:Fn11415(m,g)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if 7<uint32(w){goto h
}
if int32(1)<<(uint(w)%32)&225==0{goto h
}
if b==0{goto v
}
a9= *_i32(a,uint32(b)+892)
if a9==0{goto w
}
ba= *_i32(a,uint32(b)+884)
z=ba
i:f=Fn5583(m,z)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(e))=f+20
Fn10898(m,0,2,8628983,e)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
am= *_i32(a,uint32(f)+4)
if am&64!=0{goto d
}
bd= *_i32(a,uint32(f))
an=bd-1
*_i32(a,uint32(f))=an
if an!=0{goto d
}
if am&128!=0{goto x
}
Fn11415(m,f)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
d:Fn36628(m,d)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
y:if b==0{goto z
}
a5= *_i32(a,uint32(b)+256)
ah=a5
A:w=ah
goto g
B:ag=0
Fn13876(m,ag,8505735,ag)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
j:aO=Fn36676(m,b,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO!=0{goto s
}
Z=Fn36648(m,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if Z!=0{goto C
}
D:aU= *_i32(a,uint32(X))
g=Fn5600(m,aU,e+12)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if g==0{goto b
}
ad=Y+20
l= *_i32(a,uint32(e)+12)
t=0
u=Fn36652(m,b,ad,l,t,g,t,t)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if aX&2==0{d=u
goto k
}
if b==0{goto E
}
aY= *_i32(a,uint32(b)+256)
ae=aY
F:if ae==0{d=u
goto k
}
Fn36628(m,u)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn36614(m,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
v=0
a1=Fn36652(m,b,ad,l,v,g,v,v)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
d=a1
k:if d==0{goto y
}
if d==0{goto G
}
a3= *_i32(a,uint32(d)+28)
af=a3
H:w=af
goto g
I:V= *(*int32)(unsafe.Add(a,_consts[17]))
W=0
Fn10898(m,W,8192,9042920,W)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if V==0{goto B
}
aN= *_i32(a,uint32(V-16))
X=R
b=aN
Y=Q
goto j
l:Fn11503(m,9,T,0,U,S)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
m:R=l0- -64
aK=int32(*_u8(a,uint32(l0)+72))
if aK==7{goto I
}
S=R
T=2
U=6
goto l
n:N=l0+80
aG=int32(*_u8(a,uint32(l0)+88))
if aG!=7{goto J
}
aI= *_i32(a,uint32(h))
O= *_i32(a,uint32(aI-16))
if O!=0{X=N
b=O
Y=L
goto j
}
P=0
Fn13876(m,P,9048978,P)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
K:Fn11502(m,2,3)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
o:if B!=2{goto K
}
o=l0+48
aq=int32(*_u8(a,uint32(l0)+56))
if aq==6{goto L
}
C=1
D=Fn11520(m,o,C)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if D!=0{Q=D
goto m
}
S=o
T=C
U=4
goto l
L:ar= *_i32(a,uint32(o))
Q=ar
goto m
a:return
e:s=l0- -64
aB=int32(*_u8(a,uint32(l0)+72))
if aB==6{goto M
}
K=Fn11520(m,s,2)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if K!=0{L=K
goto n
}
Fn11503(m,9,2,0,4,s)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
p:if c==0{goto e
}
au= *_i32(a,uint32(h))
i= *_i32(a,uint32(au)+16)
if i==c{goto e
}
av=int32(*_u8(a,uint32(c)+16))
if av&1!=0{goto N
}
H=i
O:j= *_i32(a,uint32(H)+8)
I=base.B2i32(j==c)
if j==c{k=I
goto f
}
if j!=0{H=j
goto O
}
k=I
f:J=k
P:if J!=0{goto e
}
ax= *(*int32)(unsafe.Add(a,_consts[15]))
r=ax
goto q
N:E= *_i32(a,uint32(i)+312)
if E==0{goto Q
}
aw= *_i32(a,uint32(i)+328)
p=aw
q=E-1
R:F= *_i32(a,uint32(p))
G=base.B2i32(F==c)
if F==c{k=G
goto f
}
if q!=0{p=p+4
q=q-1
goto R
}
k=G
goto f
Q:J=0
goto P
r:Fn11503(m,9,1,0,18,h)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
M:aC= *_i32(a,uint32(s))
L=aC
goto n
J:Fn11503(m,9,3,0,6,N)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
C:aa=Z
S:Fn36628(m,aa)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
ab=Fn36648(m,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if ab!=0{aa=ab
goto S
}
ac=0
Fn10898(m,ac,8,8454520,ac)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto D
E:ae=1
goto F
G:af=7
goto H
z:ah=1
goto A
t:x=g
ai=l
T:y= *_i32(a,uint32(x))
if y==0{goto c
}
aj= *_i32(a,uint32(y-16))
if aj&64!=0{goto c
}
n=y-20
a6= *_i32(a,uint32(n))
ak=a6-1
*_i32(a,uint32(n))=ak
if ak!=0{goto c
}
if aj&128!=0{goto U
}
Fn11415(m,n)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
c:al=ai-1
if al!=0{x=x+4
ai=al
goto T
}
goto u
U:Fn38023(m,n)
a=m.M
goto c
h:if d!=0{goto V
}
Fn36628(m,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
v:z=9775526
goto i
w:z=9722635
goto i
x:Fn38023(m,f)
a=m.M
goto d
V:bg= *(*int32)(unsafe.Add(a,_consts[18]))
bh=Fn11547(m,l1,bg)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
A= *_i32(a,uint32(l1))
*_i32(a,uint32(A-8))=0
*_i32(a,uint32(A-12))=d
*_i32(a,uint32(A-16))=b
goto b
}
func Fn5602(m*base.Module,l0 int32,l1 int32){a:=m.M
var ap,e,z,o,aq,ar,A,B,as,h,c,at,au,i,av,C int32
var aw,p,q,D,E,F,j,G,k,H,ax,r,ay,az,aA,s int32
var aB,aC,I,aD,aE,aF,J,K,aG,aH,aI,L,N,aJ,O,P int32
var aK,Q,R,S,aL,T,U,aM,aN,V,b,W,aO,aP,X,aQ int32
var Y,aR,Z,aS,aa,aT,aU,g,aV,ab,l,ac,t,aW,aX,aY int32
var ad,aZ,a0,ae,a1,a2,d,a3,af,ag,a4,a5,ah,u,v,ai int32
var w,aj,n,a6,ak,a7,al,a8,a9,ba,x,f,bb,bc,am,bd int32
var an,be,bf,bg,bh,bi,y,bj,ao,bk int32
_=bh
ap=m.G0
e=ap-16
m.G0=e
z= *_i32(a,uint32(l0)+28)
if z!=3{goto o
}
h=l0+48
c= *(*int32)(unsafe.Add(a,_consts[15]))
at=int32(*_u8(a,uint32(l0)+56))
if at==8{goto p
}
r=c
q:if r==0{goto r
}
az= *_i32(a,uint32(r)+4)
Fn11503(m,3,1,az+20,0,h)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b:m.G0=e+16
return
s:ao=0
Fn10898(m,ao,8,8971465,ao)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:if l!=0{goto t
}
u:Fn11415(m,g)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if 7<uint32(u){goto h
}
if int32(1)<<(uint(u)%32)&225==0{goto h
}
if b==0{goto v
}
a9= *_i32(a,uint32(b)+892)
if a9==0{goto w
}
ba= *_i32(a,uint32(b)+884)
x=ba
i:f=Fn5583(m,x)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(e))=f+20
Fn10898(m,0,2,8628983,e)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
am= *_i32(a,uint32(f)+4)
if am&64!=0{goto d
}
bd= *_i32(a,uint32(f))
an=bd-1
*_i32(a,uint32(f))=an
if an!=0{goto d
}
if am&128!=0{goto x
}
Fn11415(m,f)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
d:Fn36628(m,d)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
y:if b==0{goto z
}
a5= *_i32(a,uint32(b)+256)
ah=a5
A:u=ah
goto g
B:ag=0
Fn13876(m,ag,8505735,ag)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
j:aO=Fn36676(m,b,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO!=0{goto s
}
X=Fn36648(m,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if X!=0{goto C
}
D:aU= *_i32(a,uint32(V))
g=Fn5600(m,aU,e+12)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if g==0{goto b
}
ab=W+20
l= *_i32(a,uint32(e)+12)
ac=0
t=Fn36654(m,b,ab,l,g,ac,ac)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if aX&2==0{d=t
goto k
}
if b==0{goto E
}
aY= *_i32(a,uint32(b)+256)
ad=aY
F:if ad==0{d=t
goto k
}
Fn36628(m,t)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn36614(m,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
ae=0
a1=Fn36654(m,b,ab,l,g,ae,ae)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
d=a1
k:if d==0{goto y
}
if d==0{goto G
}
a3= *_i32(a,uint32(d)+28)
af=a3
H:u=af
goto g
I:T= *(*int32)(unsafe.Add(a,_consts[17]))
U=0
Fn10898(m,U,8192,9042920,U)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if T==0{goto B
}
aN= *_i32(a,uint32(T-16))
V=P
b=aN
W=O
goto j
l:Fn11503(m,9,R,0,S,Q)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
m:P=l0- -64
aK=int32(*_u8(a,uint32(l0)+72))
if aK==7{goto I
}
Q=P
R=2
S=6
goto l
n:K=l0+80
aG=int32(*_u8(a,uint32(l0)+88))
if aG!=7{goto J
}
aI= *_i32(a,uint32(h))
L= *_i32(a,uint32(aI-16))
if L!=0{V=K
b=L
W=J
goto j
}
N=0
Fn13876(m,N,9048978,N)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
K:Fn11502(m,2,3)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
o:if z!=2{goto K
}
o=l0+48
aq=int32(*_u8(a,uint32(l0)+56))
if aq==6{goto L
}
A=1
B=Fn11520(m,o,A)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if B!=0{O=B
goto m
}
Q=o
R=A
S=4
goto l
L:ar= *_i32(a,uint32(o))
O=ar
goto m
a:return
e:s=l0- -64
aB=int32(*_u8(a,uint32(l0)+72))
if aB==6{goto M
}
I=Fn11520(m,s,2)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if I!=0{J=I
goto n
}
Fn11503(m,9,2,0,4,s)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
p:if c==0{goto e
}
au= *_i32(a,uint32(h))
i= *_i32(a,uint32(au)+16)
if i==c{goto e
}
av=int32(*_u8(a,uint32(c)+16))
if av&1!=0{goto N
}
F=i
O:j= *_i32(a,uint32(F)+8)
G=base.B2i32(j==c)
if j==c{k=G
goto f
}
if j!=0{F=j
goto O
}
k=G
f:H=k
P:if H!=0{goto e
}
ax= *(*int32)(unsafe.Add(a,_consts[15]))
r=ax
goto q
N:C= *_i32(a,uint32(i)+312)
if C==0{goto Q
}
aw= *_i32(a,uint32(i)+328)
p=aw
q=C-1
R:D= *_i32(a,uint32(p))
E=base.B2i32(D==c)
if D==c{k=E
goto f
}
if q!=0{p=p+4
q=q-1
goto R
}
k=E
goto f
Q:H=0
goto P
r:Fn11503(m,9,1,0,18,h)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
M:aC= *_i32(a,uint32(s))
J=aC
goto n
J:Fn11503(m,9,3,0,6,K)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
C:Y=X
S:Fn36628(m,Y)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Z=Fn36648(m,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if Z!=0{Y=Z
goto S
}
aa=0
Fn10898(m,aa,8,8454520,aa)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto D
E:ad=1
goto F
G:af=7
goto H
z:ah=1
goto A
t:v=g
ai=l
T:w= *_i32(a,uint32(v))
if w==0{goto c
}
aj= *_i32(a,uint32(w-16))
if aj&64!=0{goto c
}
n=w-20
a6= *_i32(a,uint32(n))
ak=a6-1
*_i32(a,uint32(n))=ak
if ak!=0{goto c
}
if aj&128!=0{goto U
}
Fn11415(m,n)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
c:al=ai-1
if al!=0{v=v+4
ai=al
goto T
}
goto u
U:Fn38023(m,n)
a=m.M
goto c
h:if d!=0{goto V
}
Fn36628(m,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
v:x=9775526
goto i
w:x=9722635
goto i
x:Fn38023(m,f)
a=m.M
goto d
V:bg= *(*int32)(unsafe.Add(a,_consts[18]))
bh=Fn11547(m,l1,bg)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
y= *_i32(a,uint32(l1))
*_i32(a,uint32(y-8))=0
*_i32(a,uint32(y-12))=d
*_i32(a,uint32(y-16))=b
goto b
}
func Fn5673(m*base.Module,l0 int32,l1 int32){a:=m.M
var ap,h,aq,E,ar,i,as,j,d,at,au,k,av,F,aw,r int32
var s,G,H,I,l,J,n,K,ax,t,ay,az,aA,u,aB,aC int32
var L,aD,aE,N,O,aF,aG,aH,b,P,aI,v,aJ,aK,g,aL int32
var aM,Q,aN,R,aO,aP,S,aQ,aR,c,aS,T,e,U,aT,aU int32
var V,w,x,W,o,aV,X,aW,Y,aX,aY,aZ,Z,y,z,aa int32
var p,a0,ab,a1,ac,a2,a3,a4,ad,a5,ae,a6,a7,af,A,B int32
var ag,q,a8,ah,a9,ai,ba,C,bb,aj,bc,f,ak,al,am,an int32
var bd,be,bf,ao,bg,D int32
ap=m.G0
h=ap-16
m.G0=h
aq= *_i32(a,uint32(l0)+28)
if aq!=3{goto o
}
j=l0+48
d= *(*int32)(unsafe.Add(a,_consts[15]))
at=int32(*_u8(a,uint32(l0)+56))
if at==8{goto p
}
t=d
q:if t==0{goto r
}
az= *_i32(a,uint32(t)+4)
Fn11503(m,3,1,az+20,0,j)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b:m.G0=h+16
return
o:E=3
Fn11502(m,E,E)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
i=0
Fn11503(m,1,i,i,i,i)
a=m.M
as=m.ExcPending
if as==0{goto b
}
a:return
f:u=l0- -64
aB=int32(*_u8(a,uint32(l0)+72))
if aB==6{goto s
}
L=Fn11520(m,u,2)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if L!=0{N=L
goto j
}
Fn11503(m,9,2,0,4,u)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
p:if d==0{goto f
}
au= *_i32(a,uint32(j))
k= *_i32(a,uint32(au)+16)
if k==d{goto f
}
av=int32(*_u8(a,uint32(d)+16))
if av&1!=0{goto t
}
I=k
u:l= *_i32(a,uint32(I)+8)
J=base.B2i32(l==d)
if l==d{n=J
goto g
}
if l!=0{I=l
goto u
}
n=J
g:K=n
v:if K!=0{goto f
}
ax= *(*int32)(unsafe.Add(a,_consts[15]))
t=ax
goto q
t:F= *_i32(a,uint32(k)+312)
if F==0{goto w
}
aw= *_i32(a,uint32(k)+328)
r=aw
s=F-1
x:G= *_i32(a,uint32(r))
H=base.B2i32(G==d)
if G==d{n=H
goto g
}
if s!=0{r=r+4
s=s-1
goto x
}
n=H
goto g
w:K=0
goto v
r:Fn11503(m,9,1,0,18,j)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
j:O=l0+80
aF=int32(*_u8(a,uint32(l0)+88))
if aF!=7{goto y
}
aH= *_i32(a,uint32(j))
b= *_i32(a,uint32(aH-16))
if b==0{goto z
}
v=0
if b==v{g=v
goto k
}
aJ= *_i32(a,uint32(b)+256)
if aJ==1{g=v
goto k
}
aK=int32(*_u8(a,uint32(b)+275))
g=aK
k:if g!=0{goto l
}
aL=Fn36676(m,b,1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!= -1{goto l
}
Q=0
Fn10898(m,Q,8,8971395,Q)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
s:aC= *_i32(a,uint32(u))
N=aC
goto j
y:Fn11503(m,9,3,0,6,O)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
z:P=0
Fn13876(m,P,9048978,P)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
l:R=Fn36648(m,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if R!=0{goto A
}
B:aR= *_i32(a,uint32(O))
c=Fn5600(m,aR,h+12)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if c==0{goto b
}
T=N+20
e= *_i32(a,uint32(h)+12)
U=0
aT=Fn36644(m,b,T,e,c,U,U)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto C
}
if g!=0{goto D
}
a3=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if a3&2==0{goto m
}
if b==0{goto E
}
a4= *_i32(a,uint32(b)+256)
ad=a4
F:if ad==0{goto m
}
Fn36614(m,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
m:ae=0
a6=Fn36644(m,b,T,e,c,ae,ae)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6!=0{goto h
}
if e!=0{goto G
}
H:Fn11415(m,c)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
A:Fn36628(m,R)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
S=0
Fn10898(m,S,8,9293986,S)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto B
i:switch D+1{case 0:goto I
case 1:goto J
default:}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto b
h:C=Fn36678(m,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
switch C+1{case 0:goto K
case 1:goto n
default:}
aj=10000
bc=m.G0
f=bc-16
m.G0=f
*_i32(a,uint32(f)+12)=0
ak=1000000
al=base.I32_div_u_s(aj,ak)
*_i64(a,uint32(f))=base.I64_extend_i32_u(al)
*_i32(a,uint32(f)+8)=(aj-al*ak)*1000
am=Fn37735(m,f)
a=m.M
if am!=0{goto L
}
M:m.G0=f+16
goto h
C:if e!=0{goto N
}
O:Fn11415(m,c)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if g==0{goto h
}
aY=Fn36678(m,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
D=aY
goto i
N:V=e
w=c
P:x= *_i32(a,uint32(w))
if x==0{goto c
}
W= *_i32(a,uint32(x-16))
if W&64!=0{goto c
}
o=x-20
aV= *_i32(a,uint32(o))
X=aV-1
*_i32(a,uint32(o))=X
if X!=0{goto c
}
if W&128!=0{goto Q
}
Fn11415(m,o)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
c:Y=V-1
if Y!=0{V=Y
w=w+4
goto P
}
goto O
Q:Fn38023(m,o)
a=m.M
goto c
D:if e!=0{goto R
}
S:Fn11415(m,c)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
R:Z=e
y=c
T:z= *_i32(a,uint32(y))
if z==0{goto d
}
aa= *_i32(a,uint32(z-16))
if aa&64!=0{goto d
}
p=z-20
a0= *_i32(a,uint32(p))
ab=a0-1
*_i32(a,uint32(p))=ab
if ab!=0{goto d
}
if aa&128!=0{goto U
}
Fn11415(m,p)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
d:ac=Z-1
if ac!=0{Z=ac
y=y+4
goto T
}
goto S
U:Fn38023(m,p)
a=m.M
goto d
E:ad=1
goto F
G:af=e
A=c
V:B= *_i32(a,uint32(A))
if B==0{goto e
}
ag= *_i32(a,uint32(B-16))
if ag&64!=0{goto e
}
q=B-20
a8= *_i32(a,uint32(q))
ah=a8-1
*_i32(a,uint32(q))=ah
if ah!=0{goto e
}
if ag&128!=0{goto W
}
Fn11415(m,q)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
e:ai=af-1
if ai!=0{af=ai
A=A+4
goto V
}
goto H
W:Fn38023(m,q)
a=m.M
goto e
n:be=Fn36676(m,b,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be==0{D=C
goto i
}
ao=0
Fn10898(m,ao,8,8971465,ao)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
D=C
goto i
K:an=0
Fn10898(m,an,8,8671022,an)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto n
L: *(*int32)(unsafe.Add(a,_consts[19]))=am
goto M
I: *_i32(a,uint32(l1)+8)=2
goto b
J: *_i32(a,uint32(l1)+8)=3
goto b
}
func Fn5901(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var x,an,b,ao,J,K,ap,L,y,aq,ar,as,N,z,A,h int32
var f,B,at,au,av,c,e,aw,O,P,Q,ax,R,S,ay,az int32
var T,U,V,s,t,aA,W,X,q,C,aB,aC,aD,aE,aF,Y int32
var Z,u,aa,ab,ac,l,n,aG,ad,ae,aH,i,aI,aJ,af,aK int32
var aL,aM,aN,aO,aP,aQ,aR,j,aS,D,v,aT,aU,aV,aW,E int32
var ag,ah,g,aX,aY,aZ,r,o,a0,F,ai,G,aj,a1,H,a2 int32
var ak,a3,al,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg int32
var d,I,bh,am,bi,bj,k int32
var p,w,bk,bl,bm,bn,bo,bp,bq int64
_,_,_,_,_,_=aA,aK,aQ,a2,a8,bb
x=0
an=m.G0
b=an-160
m.G0=b
*_i32(a,uint32(b)+136)=l2
*_i32(a,uint32(b)+140)=l1
if l2!=0{goto o
}
J=x
p:K=l0+20
ap= *_i32(a,uint32(l0)+16)
L=0
y=Fn5892(m,K,ap,L,L,l5)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(b)+52)=y
if y==0{k=x
goto c
}
ar=Fn5893(m,b+60,l0,l1,l2,l3,l4,l5,1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar== -1{k=x
goto c
}
N= *_i32(a,uint32(b)+60)
if N!=0{k=N
goto c
}
z=b+140
A=b+136
h=b+56
f= *_i32(a,uint32(z))
B= *_i32(a,uint32(A))
switch B-1{case 0:goto q
case 1:goto r
default:}
g:c=f
d:e=int32(*_u8(a,uint32(c)))
if uint32(e)<=91{goto s
}
if 236<uint32(e){goto t
}
if 193<uint32(e){goto u
}
if e==92{goto v
}
if base.I32_extend8_s(e)<0{goto b
}
h:c=c+1
goto d
o:ao=int32(*_u8(a,uint32(l1+l2-1)))
J=base.B2i32(ao==47)
goto p
a:return 0
c:m.G0=b+160
return k
e:if 2<=uint32(i){goto w
}
aM=int32(*_u8(a,uint32(y)+269))
if aM&1==0{goto k
}
aN=Fn5895(m,b+52)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN!= -1{goto k
}
aP= *_i32(a,uint32(b)+140)
*_i32(a,uint32(b)+32)=aP
*_i32(a,uint32(b)+36)=K
aQ=Fn13850(m,l5,4096,8955730,b+32)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
k=0
goto c
r:au=int32(*_u8(a,uint32(f)))
if au!=46{goto g
}
av=int32(*_u8(a,uint32(f)+1))
if av!=46{goto g
}
*_i32(a,uint32(h))=8989741
i=3
goto e
q:at=int32(*_u8(a,uint32(f)))
if at!=46{goto g
}
*_i32(a,uint32(h))=8989713
i=4
goto e
x: *_i32(a,uint32(h))=8660619
i=7
goto e
b:goto x
l:ae=ad+c
aH=int32(*_i8(a,uint32(ae)+1))
if-64<=aH{goto b
}
c=ae+2
goto d
i:aG=int32(*_i8(a,uint32(c)+2))
if-64<=aG{goto b
}
ad=2
goto l
j:ad=1
goto l
f: *_i32(a,uint32(h))=n
i=l
goto e
y:Y=4
Z=8989713
u=int32(*_u8(a,uint32(c)+2))
if u==0{l=Y
n=Z
goto f
}
if uint32(u)<46{c=q
goto d
}
if u!=46{goto z
}
aa=3
ab=8989741
ac=int32(*_u8(a,uint32(c)+3))
if ac==47{l=aa
n=ab
goto f
}
if ac!=0{c=q
goto d
}
l=aa
n=ab
goto f
A:aF=int32(*_i8(a,uint32(c)+1))
if-64<=aF{goto b
}
goto i
B:aE=int32(*_u8(a,uint32(c)+1))
if 48<=uint32((aE+112)&255){goto b
}
goto i
C:aD=int32(*_i8(a,uint32(c)+1))
if-96<=aD{goto b
}
goto j
m:aC=int32(*_i8(a,uint32(c)+1))
if-64<=aC{goto b
}
goto j
D:aB=int32(*_i8(a,uint32(c)+1))
if-64<=aB{goto b
}
c=c+2
goto d
E:q=c+1
C=int32(*_u8(a,uint32(c)+1))
if uint32(C)<46{c=q
goto d
}
if C==46{goto y
}
if 48<=uint32(C){c=q
goto d
}
*_i32(a,uint32(h))=8829350
i=2
goto e
F:az=int32(*_u8(a,uint32(f)))
if az==47{goto G
}
s=f
t=B
H:aA=base.B2i32(s^-1+(c+1)==t)
if s^-1+(c+1)==t{goto I
}
W=8660619
J: *_i32(a,uint32(h))=W
if s^-1+(c+1)==t{goto K
}
X=7
L:i=X
goto e
t:if uint32(e)<=240{goto M
}
if uint32(e)<244{goto A
}
R=7
S=8660619
if e!=244{l=R
n=S
goto f
}
ay=int32(*_i8(a,uint32(c)+1))
if-112<=ay{l=R
n=S
goto f
}
goto i
u:if uint32(e)<224{goto D
}
if e!=224{goto m
}
ax=int32(*_u8(a,uint32(c)+1))
if ax&224!=160{goto b
}
goto j
s:if uint32(e)<=41{goto N
}
if uint32(e)<=47{goto O
}
if e!=63{goto h
}
aw=int32(*_u8(a,uint32(f)))
if aw==47{goto P
}
P=f
Q: *_i32(a,uint32(A))=P^ -1+(c+1)
Q=0
*_i32(a,uint32(h))=Q
i=Q
goto e
N:if uint32(e)<=12{goto R
}
if uint32(e)<26{goto b
}
goto h
R:if e==0{goto F
}
goto b
O:switch e-42{case 0:l=6
n=8682449
goto f
default:goto h
case 5:goto E
}
P:O=f+1
*_i32(a,uint32(z))=O
P=O
goto Q
v: *_i32(a,uint32(h))=8829299
i=5
goto e
M:switch e-237{case 0:goto C
default:goto m
case 3:goto B
}
G:T=1
U=B-T
*_i32(a,uint32(A))=U
V=f+T
*_i32(a,uint32(z))=V
s=V
t=U
goto H
I:W=0
goto J
K:X=1
goto L
z:if 48<=uint32(u){c=q
goto d
}
l=Y
n=Z
goto f
w:aI= *_i32(a,uint32(b)+140)
*_i32(a,uint32(b))=aI
aJ= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+4)=aJ
af=0
aK=Fn13850(m,l5,af,8611992,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
k=af
goto c
k:j=Fn11437(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
p=0
*_i64(a,uint32(b)+128)=p
*_i64(a,uint32(b)+120)=p
*_i64(a,uint32(b)+112)=p
*_i64(a,uint32(b)+80)=p
*_i64(a,uint32(b)+88)=p
*_i64(a,uint32(b)+96)=p
D=0
*_i32(a,uint32(b)+104)=D
*_i64(a,uint32(b)+64)=p
*_u8(a,uint32(b)+72)=uint8(D)
v=Fn11160(m,D)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if v==0{goto S
}
E= *_i32(a,uint32(b)+136)
if base.B2i32(E!=0)&J!=0{goto T
}
ah=E
U:g= *_i32(a,uint32(b)+52)
aX= *_i32(a,uint32(b)+140)
Fn5902(m,g,aX,ah)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(b)+140)
r= *_i32(a,uint32(b)+136)
o=Fn11462(m,(r+28)&-8)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(o)+16)=r
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
F=o+20
if r!=0{goto V
}
W:ai=0
*_u8(a,uint32(r+F))=uint8(ai)
G=int32(*_u16(a,uint32(g)+268))
*_i32(a,uint32(b)+152)=13
*_i32(a,uint32(b)+144)=ai
aj=Fn13284(m,g+40,o,b+144)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if aj!=0{goto X
}
a8=Fn11207(m,v,3)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(g))
*_i32(a,uint32(b)+16)=F
*_i32(a,uint32(b)+20)=ba+20
bb=Fn13850(m,l5,0,9587009,b+16)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn11415(m,j)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn11415(m,o)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
k=0
goto c
S:aU=Fn11471(m,8944369)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(l5))=aU
Fn11415(m,j)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
k=0
goto c
T:ag=E-1
*_i32(a,uint32(b)+136)=ag
ah=ag
goto U
V:base.MemoryCopy(m,F,aZ,r)
goto W
n: *_i32(a,uint32(aj))=d
*_i32(a,uint32(d)+20)=H
*_i32(a,uint32(d)+16)=H
w=0
*_i64(a,uint32(d)+8)=w
*_i32(a,uint32(d)+4)=l6
I=0
*_i32(a,uint32(d))=I
bk= *_i64(a,uint32(b)+112)
*_i64(a,uint32(d)+24)=bk
bl= *_i64(a,uint32(b)+120)
*_i64(a,uint32(d)+32)=bl
bm= *_i64(a,uint32(b)+128)
*_i64(a,uint32(d)+40)=bm
*_i32(a,uint32(d)+48)=o
bn= *_i64(a,uint32(b)+80)
*_i64(a,uint32(d)+52)=bn
bo= *_i64(a,uint32(b)+88)
*_i64(a,uint32(d)+60)=bo
bp= *_i64(a,uint32(b)+96)
*_i64(a,uint32(d)+68)=bp
bh= *_i32(a,uint32(b)+104)
*_i32(a,uint32(d)+76)=bh
*_u8(a,uint32(d)+112)=uint8(a3)
*_i32(a,uint32(d)+108)=I
*_i32(a,uint32(d)+104)=g
*_i64(a,uint32(d)+96)=w
am=1
*_i32(a,uint32(d)+92)=am
*_i64(a,uint32(d)+84)=8589934592
*_i32(a,uint32(d)+80)=v
*_u16(a,uint32(d)+122)=uint16(a4)
*_i32(a,uint32(d)+124)=I
bi=int32(*_u8(a,uint32(b)+72))
*_u8(a,uint32(d)+121)=uint8(bi)
bq= *_i64(a,uint32(b)+64)
*_i64(a,uint32(d)+113)=bq
bj= *_i32(a,uint32(g)+216)
*_i32(a,uint32(g)+216)=bj+am
*_i32(a,uint32(j)+4)=v
*_i32(a,uint32(j))=g
*_i32(a,uint32(j)+24)=d
*_i64(a,uint32(j)+8)=w
*_i64(a,uint32(j)+16)=w
k=j
goto c
Y:bf=Fn11445(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
d=bf
goto n
X:if l4==2{goto Z
}
H=438
aa:a2=base.B2i32(l4==2)
if l4==2{goto ab
}
ak=48
ac:a3=G<<25>>31&ak
if l4==2{goto ad
}
al=3
ae:a4=G&64|(G<<2&128|al)
a5=int32(*_u8(a,uint32(g)+44))
if a5&128==0{goto Y
}
a6=Fn11413(m,128)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
d=a6
goto n
Z:H=511
goto aa
ab:ak=53
goto ac
ad:al=11
goto ae
}
func Fn6387(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var W,aP,X,b,s,f,aQ,t,u,v,w,l,aR,Y,Z,x int32
var aS,aa,aT,ab,n,y,d,aU,z,g,aV,aW,ac,ad,aX,c int32
var A,B,aY,aZ,a0,h,i,j,k,a1,a2,ae,a3,af,a4,C int32
var ag,ah,D,E,ai,a5,aj,a6,ak,F,al,G,a7,am,an,ao int32
var H,I,ap,a8,aq,a9,ar,J,as,K,at,ba,o,au,L,N int32
var av,bb,aw,bc,ax,O,ay,P,bd,az,Q,R,aA,be,aB,bf int32
var aC,S,aD,T,aE,bg,bh,aF,bi,bj,bk,bl,bm,aG,bn,bo int32
var p,aH,q,bp,bq,aI,aJ,U,aK,br,bs,bt,r,aL,bu,bv int32
var bw,aM,bx,by,e int32
var bz,V,aN,aO float64
var bA,bB,bC,bD,bE,bF int64
W=0
aP=m.G0
X=32
b=aP-X
m.G0=b
*_i32(a,uint32(b)+24)=W
*_i64(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=1
s=int32(*_i8(a,uint32(l2)))
if uint32(s-65)<26{goto o
}
f=s
p:aQ=base.B2i32(f==98)
if f==98{goto q
}
t=3
r:u=int32(*_i8(a,uint32(l2+aQ)))
if uint32(u-65)<26{goto s
}
v=u
t:w= *_i32(a,uint32(l0)+28)
if f==98{goto u
}
l=2
v:if base.B2i32(uint32(l)<=uint32(w))&base.B2i32(uint32(w)<=uint32(t))==0{goto w
}
if f!=98{goto x
}
Z=48
x=l0+Z
aS=int32(*_u8(a,uint32(l0)+56))
if aS==5{goto y
}
aa=1
V=Fn11529(m,x,aa)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if base.F64_eq(V,V)!=0{aN=V
goto g
}
h=x
i=aa
j=9
k=20
c:Fn11503(m,j,i,0,k,h)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
e= -1
b:m.G0=b+32
return e
o:f=s|X
goto p
q:t=4
goto r
s:v=u|32
goto t
f:a2= *_i32(a,uint32(g)+24)
if a2==0{goto z
}
bB= *_i64(a,uint32(b)+8)
if bB<=0{goto A
}
C= *_i32(a,uint32(c)+16)
if v!=122{goto B
}
if C!=3{goto h
}
o=c+20
au=9249447
if o==au{goto C
}
L=o
N=au
av=3
D:bb=int32(*_u8(a,uint32(L)))
aw=int32(*_u8(a,uint32(bb)+uint32(_consts[20])))
bc=int32(*_u8(a,uint32(N)))
ax=int32(*_u8(a,uint32(bc)+uint32(_consts[20])))
if aw==ax{goto E
}
P=aw-ax
i:if P==0{goto d
}
bd= *_i32(a,uint32(c)+16)
if bd!=3{goto h
}
az=9176236
if o==az{goto F
}
Q=o
R=az
aA=3
G:be=int32(*_u8(a,uint32(Q)))
aB=int32(*_u8(a,uint32(be)+uint32(_consts[20])))
bf=int32(*_u8(a,uint32(R)))
aC=int32(*_u8(a,uint32(bf)+uint32(_consts[20])))
if aB==aC{goto H
}
T=aB-aC
j:if T==0{goto d
}
h:aE=0
Fn10898(m,aE,2,9575908,aE)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
e= -1
goto b
u:l=3
goto v
w:Fn11502(m,l,t)
a=m.M
aR=m.ExcPending
if aR==0{Y=0
h=Y
i=W
j=1
k=Y
goto c
}
a:return 0
k:y=9
d=l0+ab
aU=int32(*_u8(a,uint32(d)+24))
if aU!=7{goto I
}
z=d+32
g= *_i32(a,uint32(d)+16)
aV=int32(*_u8(a,uint32(d)+40))
if aV==6{goto J
}
ac=n+1
ad=Fn11520(m,z,ac)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if ad!=0{c=ad
goto l
}
h=z
i=ac
j=y
k=4
goto c
x:ab=32
aO=float64(0)
n=1
goto k
g:ab=Z
aO=aN
n=2
goto k
y:bz= *_f64(a,uint32(x))
aN=bz
goto g
I:h=d+16
i=n
j=y
k=6
goto c
l:A=n+2
if uint32(w)<uint32(A){goto f
}
B=d+48
aY=int32(*_u8(a,uint32(d)+56))
if aY==4{goto K
}
aZ=Fn11526(m,B,b+8,A)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ!=0{goto f
}
h=B
i=A
j=y
k=0
goto c
J:aW= *_i32(a,uint32(z))
c=aW
goto l
K:bA= *_i64(a,uint32(B))
*_i64(a,uint32(b)+8)=bA
goto f
z:ae=0
Fn10898(m,ae,2,8415941,ae)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
e= -1
goto b
A:af=0
Fn10898(m,af,2,9435903,af)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
e= -1
goto b
d:bh= *_i32(a,uint32(g)+24)
bC= *_i64(a,uint32(b)+8)
if bC!=1{goto L
}
aF=0
M:bi=Fn37997(m,l2)
a=m.M
Fn6483(m,b+16,bh+l+aF,l2,bi)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if f==98{goto N
}
O:bD=int64(*_u32(a,uint32(g)+24))
Fn6521(m,b+16,bD)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if l5!=0{goto P
}
Q:aG= *_i32(a,uint32(g)+20)
if aG!=0{goto R
}
S:Fn6524(m,b+16,c)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bE= *_i64(a,uint32(b)+8)
if bE!=1{goto T
}
U:if v==122{goto V
}
aM=0
W: *_i32(a,uint32(l6))=aM
bx= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l4))=bx
by= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l3))=by
e=0
goto b
B:if C==4{goto X
}
am=C
Y:if am==5{goto Z
}
aa:at=0
Fn10898(m,at,2,9576127,at)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
e= -1
goto b
X:ag=c+20
ah=9194104
if ag==ah{goto ab
}
D=ag
E=ah
ai=4
ac:a5=int32(*_u8(a,uint32(D)))
aj=int32(*_u8(a,uint32(a5)+uint32(_consts[20])))
a6=int32(*_u8(a,uint32(E)))
ak=int32(*_u8(a,uint32(a6)+uint32(_consts[20])))
if aj==ak{goto ad
}
G=aj-ak
m:if G==0{goto d
}
a7= *_i32(a,uint32(c)+16)
am=a7
goto Y
ab:G=0
goto m
ae:G=0
goto m
ad:F=1
al=ai-F
if al!=0{D=D+F
E=E+F
ai=al
goto ac
}
goto ae
Z:an=c+20
ao=9193909
if an==ao{goto af
}
H=an
I=ao
ap=5
ag:a8=int32(*_u8(a,uint32(H)))
aq=int32(*_u8(a,uint32(a8)+uint32(_consts[20])))
a9=int32(*_u8(a,uint32(I)))
ar=int32(*_u8(a,uint32(a9)+uint32(_consts[20])))
if aq==ar{goto ah
}
K=aq-ar
n:if K==0{goto d
}
goto aa
af:K=0
goto n
ai:K=0
goto n
ah:J=1
as=ap-J
if as!=0{H=H+J
I=I+J
ap=as
goto ag
}
goto ai
C:P=0
goto i
aj:P=0
goto i
E:O=1
ay=av-O
if ay!=0{L=L+O
N=N+O
av=ay
goto D
}
goto aj
F:T=0
goto j
ak:T=0
goto j
H:S=1
aD=aA-S
if aD!=0{Q=Q+S
R=R+S
aA=aD
goto G
}
goto ak
L:aF=2
goto M
N:Fn6519(m,b+16,aO)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto O
P:bm=65535
*_u16(a,uint32(l5))=uint16(bm)
goto Q
R:bn= *_i32(a,uint32(g)+8)
bo= *_i32(a,uint32(g)+16)
p=bo
aH=aG
q=65535
al:bp=int32(*_u8(a,uint32(p+8)))
if bp==0{r=q
goto e
}
Fn6527(m,b+16,p,l1,l5)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if l5==0{r=q
goto e
}
aI=65535
aJ=q&aI
U=int32(*_u16(a,uint32(l5)))
if aJ==aI{r=U
goto e
}
if U&65535==aJ{r=U
goto e
}
aK=0
Fn10898(m,aK,2,8476466,aK)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(b)+16)
Fn11415(m,bs)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
e= -1
goto b
e:aL=aH-1
if aL!=0{p=p+(32-bn<<2&16)
aH=aL
q=r
goto al
}
goto S
T:Fn6484(m,b+16,9187542,5)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bF= *_i64(a,uint32(b)+8)
Fn6521(m,b+16,bF)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto U
V:aM= -559038242
goto W
}
func Fn6883(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b7,b8,b9,d,B,c,ca,g,cb,aJ,cc,F,aK,aL,G int32
var H,aM,aN,cd,aO,aP,aQ,aR,aS,aT,aU,e,f,aV,aW,ce int32
var aX,aY,cf,aZ,a0,cg,a1,a2,ch,a3,a4,I,l,a5,ci,cj int32
var ck,a6,cl,C,cm,cn,co,cp,b,cq,a7,a8,Z,n,aa,o int32
var ab,cr,cs,ac,a9,ba,bb,J,K,ct,cu,cv,bc,bd,ad,p int32
var ae,q,af,cw,cx,ag,be,bf,bg,L,N,cy,cz,cA,bh,bi int32
var bj,ah,r,ai,s,aj,cB,cC,ak,bk,bl,bm,O,P,cD,cE int32
var cF,bn,bo,al,t,am,u,an,cG,cH,ao,bp,bq,br,Q,R int32
var cI,cJ,cK,bs,bt,bu,ap,v,aq,w,ar,cL,cM,as,bv,bw int32
var bx,S,T,cN,cO,cP,by,bz,at,x,au,y,av,cQ,cR,aw int32
var bA,bB,bC,U,V,cS,cT,cU,bD,bE,ax,z,ay,A,az,cV int32
var cW,aA,bF,bG,bH,W,X,cX,cY,cZ,h,c0,bI,bJ,bK,aB int32
var aC,bL,c1,bM,c2,bN,aD,bO,aE,c3,bP,bQ,bR,aF,aG,bS int32
var c4,bT,c5,bU,aH,bV,aI,bW,Y,bX,c6,bY,c7,D,bZ,c8 int32
var E,c9,da,db,dc,i,dd,b0,de,b1,df,b2,b3,dg,dh,b4 int32
var di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds,j,dt,du,dv,b5 int32
var dw,b6,dx,dy,dz,dA int32
var dB,dC,dD,dE,dF int64
_=dn
k=0
b7=m.G0
b8=m.G4
if b7-b8<65536{goto u
}
b9=m.G0
d=b9-16
m.G0=d
B= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
c= *_i32(a,uint32(l0)+28)
if c<=1{goto v
}
g=Fn11462(m,c<<4)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
aJ= *(*int32)(unsafe.Add(a,_consts[21]))
cc= *_i32(a,uint32(aJ)+28)
if uint32(cc)<uint32(c){I= -1
goto d
}
F=0
if c==F{I=F
goto d
}
aK=aJ+48
aL=c&3
if aL==0{goto w
}
G=g
H=aK
aM=aL
x:dB= *_i64(a,uint32(H))
aN=8
cd= *_i32(a,uint32(H+aN))
*_i32(a,uint32(G+aN))=cd
*_i64(a,uint32(G))=dB
aO=16
aP=H+aO
aQ=G+aO
aR=aM-1
if aR!=0{G=aQ
H=aP
aM=aR
goto x
}
aS=aQ
aT=aP
aU=c& -4
y:if uint32(c)<4{I=F
goto d
}
e=aS
f=aT
aV=aU
z:dC= *_i64(a,uint32(f))
aW=8
ce= *_i32(a,uint32(f+aW))
*_i32(a,uint32(e+aW))=ce
*_i64(a,uint32(e))=dC
aX=16
dD= *_i64(a,uint32(f+aX))
aY=24
cf= *_i32(a,uint32(f+aY))
*_i32(a,uint32(e+aY))=cf
*_i64(a,uint32(e+aX))=dD
aZ=32
dE= *_i64(a,uint32(f+aZ))
a0=40
cg= *_i32(a,uint32(f+a0))
*_i32(a,uint32(e+a0))=cg
*_i64(a,uint32(e+aZ))=dE
a1=48
dF= *_i64(a,uint32(f+a1))
a2=56
ch= *_i32(a,uint32(f+a2))
*_i32(a,uint32(e+a2))=ch
*_i64(a,uint32(e+a1))=dF
a3= -64
a4=aV-4
if a4!=0{e=e-a3
f=f-a3
aV=a4
goto z
}
I=F
d:if I!= -1{goto A
}
B:Fn11415(m,g)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
e:m.G0=d+16
return
u:base.Wasm_trap_unreachable()
for{}
v:Fn11495(m)
a=m.M
ca=m.ExcPending
if ca==0{goto e
}
a:return
C:Fn6483(m,d,c-1,9263620,3)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
a6=g+16
cl=int32(*_u8(a,uint32(g)+24))
if cl==6{goto D
}
co=Fn13655(m,a6)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
b=co
o:cq= *_i32(a,uint32(b)+16)
switch cq-3{case 0:goto E
case 1:goto F
case 2:goto G
case 3:goto H
case 4:goto I
default:}
c:h=1
b:Fn6524(m,d,b)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
bI= *_i32(a,uint32(b)+16)
if bI==7{goto J
}
bP=bI
K:if bP!=3{Y=4992
goto p
}
bQ=b+20
bR=9278175
if bQ==bR{goto L
}
aF=bQ
aG=bR
bS=3
M:c4=int32(*_u8(a,uint32(aF)))
bT=int32(*_u8(a,uint32(c4)+uint32(_consts[20])))
c5=int32(*_u8(a,uint32(aG)))
bU=int32(*_u8(a,uint32(c5)+uint32(_consts[20])))
if bT==bU{goto N
}
aI=bT-bU
q:if aI!=0{goto O
}
bW=5010
P:Y=bW
p:bX= *_i32(a,uint32(b)+4)
if bX&64!=0{goto f
}
c6= *_i32(a,uint32(b))
bY=c6-1
*_i32(a,uint32(b))=bY
if bY!=0{goto f
}
if bX&128!=0{goto Q
}
Fn11415(m,b)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
f:if c!=2{goto R
}
S:b3=int32(uint32(a5&32768)>>15)
if h!=0{goto T
}
dg= *_i32(a,uint32(l))
dh=int32(*_u16(a,uint32(dg)+148))
b4=base.B2i32(dh!=1)
U: *_u16(a,uint32(B-83304))=uint16(b4)
di= *_i32(a,uint32(d))
dj= *_i32(a,uint32(d)+4)
dk=Fn6956(m,l,b3,di,dj,-1)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if dk<0{goto V
}
dq= *_i32(a,uint32(l))
dr=int32(*_u16(a,uint32(dq)+148))
if dr!=1{goto W
}
j=Fn11436(m)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
*_i64(a,uint32(j)+8)=0
*_u16(a,uint32(j)+4)=uint16(b3)
*_i32(a,uint32(j))=Y
du= *_i32(a,uint32(l))
dv=int32(*_u8(a,uint32(du)+200))
*_u8(a,uint32(j)+16)=uint8(dv)
b5=B-17756
dw= *_i32(a,uint32(b5))
if dw==0{goto X
}
b6=B-17752
dx= *_i32(a,uint32(b6))
*_i32(a,uint32(dx)+12)=j
*_i32(a,uint32(b6))=j
r:dy= *_i32(a,uint32(d))
Fn11415(m,dy)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
Fn11415(m,g)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
goto e
w:aS=g
aT=aK
aU=c
goto y
A:l=B-83320
a5=Fn6884(m,l,g)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if 0<=a5{goto C
}
goto B
D:C= *_i32(a,uint32(a6))
cm=int32(*_u8(a,uint32(C)+4))
if cm&64!=0{b=C
goto o
}
cn= *_i32(a,uint32(C))
*_i32(a,uint32(C))=cn+1
b=C
goto o
H:bD=9271687
bE=int32(*_u8(a,uint32(b+20)))
if bE!=0{goto Y
}
bH=bD
Z:W=bH
X=0
g:cX=Fn37838(m,X)
a=m.M
cY=int32(*_u8(a,uint32(W)))
cZ=Fn37838(m,cY)
a=m.M
if cX-cZ!=0{goto c
}
h=k
goto b
E:bs=b+20
bt=9198132
bu=int32(*_u8(a,uint32(bs)))
if bu!=0{goto aa
}
bx=bt
ab:S=bx
T=0
h:cN=Fn37838(m,T)
a=m.M
cO=int32(*_u8(a,uint32(S)))
cP=Fn37838(m,cO)
a=m.M
if cN-cP==0{h=k
goto b
}
by=9278175
bz=int32(*_u8(a,uint32(bs)))
if bz!=0{goto ac
}
bC=by
ad:U=bC
V=0
i:cS=Fn37838(m,V)
a=m.M
cT=int32(*_u8(a,uint32(U)))
cU=Fn37838(m,cT)
a=m.M
if cS-cU==0{h=k
goto b
}
goto c
I:bh=b+20
bi=9231807
bj=int32(*_u8(a,uint32(bh)))
if bj!=0{goto ae
}
bm=bi
af:O=bm
P=0
j:cD=Fn37838(m,P)
a=m.M
cE=int32(*_u8(a,uint32(O)))
cF=Fn37838(m,cE)
a=m.M
if cD-cF==0{h=k
goto b
}
bn=9208301
bo=int32(*_u8(a,uint32(bh)))
if bo!=0{goto ag
}
br=bn
ah:Q=br
R=0
k:cI=Fn37838(m,R)
a=m.M
cJ=int32(*_u8(a,uint32(Q)))
cK=Fn37838(m,cJ)
a=m.M
if cI-cK!=0{goto c
}
h=k
goto b
G:bc=9209640
bd=int32(*_u8(a,uint32(b+20)))
if bd!=0{goto ai
}
bg=bc
aj:L=bg
N=0
l:cy=Fn37838(m,N)
a=m.M
cz=int32(*_u8(a,uint32(L)))
cA=Fn37838(m,cz)
a=m.M
if cy-cA!=0{goto c
}
h=k
goto b
F:a7=9183177
a8=int32(*_u8(a,uint32(b+20)))
if a8!=0{goto ak
}
bb=a7
al:J=bb
K=0
m:ct=Fn37838(m,K)
a=m.M
cu=int32(*_u8(a,uint32(J)))
cv=Fn37838(m,cu)
a=m.M
if ct-cv!=0{goto c
}
h=k
goto b
ak:Z=b+21
n=a7
aa=3
o=a8
am:ab=int32(*_u8(a,uint32(n)))
if ab==0{J=n
K=o
goto m
}
if aa==0{J=n
K=o
goto m
}
if o!=ab{goto an
}
ao:ac=1
a9=n+ac
ba=int32(*_u8(a,uint32(Z)))
if ba!=0{Z=Z+ac
n=a9
aa=aa-ac
o=ba
goto am
}
bb=a9
goto al
an:cr=Fn37838(m,o)
a=m.M
cs=Fn37838(m,ab)
a=m.M
if cr!=cs{J=n
K=o
goto m
}
goto ao
ai:ad=b+21
p=bc
ae=4
q=bd
ap:af=int32(*_u8(a,uint32(p)))
if af==0{L=p
N=q
goto l
}
if ae==0{L=p
N=q
goto l
}
if q!=af{goto aq
}
ar:ag=1
be=p+ag
bf=int32(*_u8(a,uint32(ad)))
if bf!=0{ad=ad+ag
p=be
ae=ae-ag
q=bf
goto ap
}
bg=be
goto aj
aq:cw=Fn37838(m,q)
a=m.M
cx=Fn37838(m,af)
a=m.M
if cw!=cx{L=p
N=q
goto l
}
goto ar
ae:ah=b+21
r=bi
ai=6
s=bj
as:aj=int32(*_u8(a,uint32(r)))
if aj==0{O=r
P=s
goto j
}
if ai==0{O=r
P=s
goto j
}
if s!=aj{goto at
}
au:ak=1
bk=r+ak
bl=int32(*_u8(a,uint32(ah)))
if bl!=0{ah=ah+ak
r=bk
ai=ai-ak
s=bl
goto as
}
bm=bk
goto af
at:cB=Fn37838(m,s)
a=m.M
cC=Fn37838(m,aj)
a=m.M
if cB!=cC{O=r
P=s
goto j
}
goto au
ag:al=b+21
t=bn
am=6
u=bo
av:an=int32(*_u8(a,uint32(t)))
if an==0{Q=t
R=u
goto k
}
if am==0{Q=t
R=u
goto k
}
if u!=an{goto aw
}
ax:ao=1
bp=t+ao
bq=int32(*_u8(a,uint32(al)))
if bq!=0{al=al+ao
t=bp
am=am-ao
u=bq
goto av
}
br=bp
goto ah
aw:cG=Fn37838(m,u)
a=m.M
cH=Fn37838(m,an)
a=m.M
if cG!=cH{Q=t
R=u
goto k
}
goto ax
aa:ap=b+21
v=bt
aq=2
w=bu
ay:ar=int32(*_u8(a,uint32(v)))
if ar==0{S=v
T=w
goto h
}
if aq==0{S=v
T=w
goto h
}
if w!=ar{goto az
}
aA:as=1
bv=v+as
bw=int32(*_u8(a,uint32(ap)))
if bw!=0{ap=ap+as
v=bv
aq=aq-as
w=bw
goto ay
}
bx=bv
goto ab
az:cL=Fn37838(m,w)
a=m.M
cM=Fn37838(m,ar)
a=m.M
if cL!=cM{S=v
T=w
goto h
}
goto aA
ac:at=b+21
x=by
au=2
y=bz
aB:av=int32(*_u8(a,uint32(x)))
if av==0{U=x
V=y
goto i
}
if au==0{U=x
V=y
goto i
}
if y!=av{goto aC
}
aD:aw=1
bA=x+aw
bB=int32(*_u8(a,uint32(at)))
if bB!=0{at=at+aw
x=bA
au=au-aw
y=bB
goto aB
}
bC=bA
goto ad
aC:cQ=Fn37838(m,y)
a=m.M
cR=Fn37838(m,av)
a=m.M
if cQ!=cR{U=x
V=y
goto i
}
goto aD
Y:ax=b+21
z=bD
ay=5
A=bE
aE:az=int32(*_u8(a,uint32(z)))
if az==0{W=z
X=A
goto g
}
if ay==0{W=z
X=A
goto g
}
if A!=az{goto aF
}
aG:aA=1
bF=z+aA
bG=int32(*_u8(a,uint32(ax)))
if bG!=0{ax=ax+aA
z=bF
ay=ay-aA
A=bG
goto aE
}
bH=bF
goto Z
aF:cV=Fn37838(m,A)
a=m.M
cW=Fn37838(m,az)
a=m.M
if cV!=cW{W=z
X=A
goto g
}
goto aG
J:bJ=b+20
bK=9231807
if bJ==bK{goto aH
}
aB=bJ
aC=bK
bL=7
aI:c1=int32(*_u8(a,uint32(aB)))
bM=int32(*_u8(a,uint32(c1)+uint32(_consts[20])))
c2=int32(*_u8(a,uint32(aC)))
bN=int32(*_u8(a,uint32(c2)+uint32(_consts[20])))
if bM==bN{goto aJ
}
aE=bM-bN
s:if aE==0{Y=5009
goto p
}
c3= *_i32(a,uint32(b)+16)
bP=c3
goto K
aH:aE=0
goto s
aK:aE=0
goto s
aJ:aD=1
bO=bL-aD
if bO!=0{aB=aB+aD
aC=aC+aD
bL=bO
goto aI
}
goto aK
L:aI=0
goto q
aL:aI=0
goto q
N:aH=1
bV=bS-aH
if bV!=0{aF=aF+aH
aG=aG+aH
bS=bV
goto M
}
goto aL
O:bW=4992
goto P
Q:Fn38023(m,b)
a=m.M
goto f
R:D=g+32
bZ=c-2
aM:c8=int32(*_u8(a,uint32(D+8)))
if c8==6{goto aN
}
db=Fn13655(m,D)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
i=db
t:Fn6524(m,d,i)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
b0= *_i32(a,uint32(i)+4)
if b0&64!=0{goto n
}
de= *_i32(a,uint32(i))
b1=de-1
*_i32(a,uint32(i))=b1
if b1!=0{goto n
}
if b0&128!=0{goto aO
}
Fn11415(m,i)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
n:b2=bZ-1
if b2!=0{D=D+16
bZ=b2
goto aM
}
goto S
aN:E= *_i32(a,uint32(D))
c9=int32(*_u8(a,uint32(E)+4))
if c9&64!=0{i=E
goto t
}
da= *_i32(a,uint32(E))
*_i32(a,uint32(E))=da+1
i=E
goto t
aO:Fn38023(m,i)
a=m.M
goto n
T:b4=0
goto U
V:dm= *(*int32)(unsafe.Add(a,_consts[22]))
dn=Fn11970(m,dm,9008193,0)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
Fn11415(m,g)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto e
W:m.T0[Y].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l,0)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
goto r
X: *_i32(a,uint32(b5))=j
*_i32(a,uint32(B-17752))=j
goto r
}
func Fn7708(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,ai,b,l,aj,v,ak,al,B,C,am,e,w,an,ao,D int32
var E,ap,f,n,k,F,G,H,I,J,aq,g,o,K,L,N int32
var ar,as,at,h,c,i,au,av,aw,ax,O,P,ay,az,x,aA int32
var aB,Q,R,S,aC,aD,y,aE,aF,T,U,V,aG,aH,p,z int32
var aI,W,aJ,X,Y,Z,aK,aL,aa,j,aM,ab,ac,aN,aO,q int32
var aP,aQ,aR,ad,ae,aS,aT,A,aU,af,ag,r,s,t,u,aV int32
var aW,ah int64
d=0
ai=m.G0
b=ai-16
m.G0=b
*_i32(a,uint32(b)+12)=d
l= *_i32(a,uint32(l0)+28)
if uint32(l-6)<=4294967291{goto h
}
v=l0+48
ak=int32(*_u8(a,uint32(l0)+56))
if ak==6{goto i
}
B=1
C=Fn11520(m,v,B)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if C==0{af=v
ag=B
goto e
}
e=C
j:w=l0- -64
an=int32(*_u8(a,uint32(l0)+72))
if an==6{goto k
}
D=2
E=Fn11520(m,w,D)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if E==0{af=w
ag=D
goto e
}
f=E
l:n=1
if l==2{goto m
}
k=l0+80
if uint32(l)<4{goto n
}
F=int32(*_u8(a,uint32(l0)+104))
if F==3{g=1
goto f
}
G=2
if F!=G{goto o
}
g=0
f:if l!=5{h=g
c=k
i=n
goto c
}
o=l0+112
K=int32(*_u8(a,uint32(l0)+120))
if K!=6{goto p
}
at= *_i32(a,uint32(o))
*_i32(a,uint32(b)+12)=at
q:h=g
c=k
i=0
c:au= *_i32(a,uint32(e)+16)
if au==0{goto r
}
aw= *_i32(a,uint32(f)+16)
if aw==0{goto s
}
O= *_i32(a,uint32(l0)+16)
P=O+32
ay=int32(*_u8(a,uint32(O)+40))
if ay==10{goto t
}
x=P
u: *_i32(a,uint32(x))=e
aA=int32(*_u8(a,uint32(e)+4))
if aA&64!=0{goto v
}
aB= *_i32(a,uint32(e))
*_i32(a,uint32(e))=aB+1
Q=262
w: *_i32(a,uint32(x)+8)=Q
R= *_i32(a,uint32(l0)+16)
S=R+48
aC=int32(*_u8(a,uint32(R)+56))
if aC==10{goto x
}
y=S
y: *_i32(a,uint32(y))=f
aE=int32(*_u8(a,uint32(f)+4))
if aE&64!=0{goto z
}
aF= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aF+1
T=262
A: *_i32(a,uint32(y)+8)=T
if c==0{goto g
}
U= *_i32(a,uint32(l0)+16)
V=U- -64
aG=int32(*_u8(a,uint32(U)+72))
if aG==10{goto B
}
p=V
C:z= *_i32(a,uint32(c))
aI= *_i32(a,uint32(c)+4)
W= *_i32(a,uint32(c)+8)
*_i32(a,uint32(p)+8)=W
*_i32(a,uint32(p)+4)=aI
*_i32(a,uint32(p))=z
if W&65280==0{goto g
}
aJ= *_i32(a,uint32(z))
*_i32(a,uint32(z))=aJ+1
g:if h!=0{goto D
}
X=2
E:Y= *_i32(a,uint32(l0)+16)
Z=Y+80
aK=int32(*_u8(a,uint32(Y)+88))
if aK==10{goto F
}
aa=Z
G: *_i32(a,uint32(aa)+8)=X
j= *_i32(a,uint32(b)+12)
if j!=0{goto H
}
if i!=0{goto b
}
ah= *_i64(a,uint32(b))
if uint64(ah-1)<=2{goto I
}
Fn11511(m,5,9230449,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
b:m.G0=b+16
return
d:Fn11503(m,u,t,0,s,r)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
h:Fn11502(m,2,5)
a=m.M
aj=m.ExcPending
if aj==0{r=0
s=d
t=d
u=1
goto d
}
a:return
e:r=af
s=4
t=ag
u=9
goto d
i:al= *_i32(a,uint32(v))
e=al
goto j
k:ao= *_i32(a,uint32(w))
f=ao
goto l
m:h=d
c=d
i=n
goto c
n:h=d
c=k
i=n
goto c
o:H=4
I=l0+96
J=Fn11523(m,I,H)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if J==2{r=I
s=G
t=H
u=9
goto d
}
g=base.B2i32(J!=0)
goto f
p:switch K-1{case 0:goto J
default:case 3:goto K
}
N=5
ar=Fn11533(m,o,b+12,b,N)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto q
}
r=o
s=29
t=N
u=9
goto d
J: *_i32(a,uint32(b)+12)=0
h=g
c=k
i=n
goto c
K:L=0
*_i32(a,uint32(b)+12)=L
aW= *_i64(a,uint32(o))
*_i64(a,uint32(b))=aW
h=g
c=k
i=L
goto c
r:Fn11516(m,1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
s:Fn11516(m,2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
t:az= *_i32(a,uint32(P))
x=az+8
goto u
v:Q=6
goto w
x:aD= *_i32(a,uint32(S))
y=aD+8
goto y
z:T=6
goto A
B:aH= *_i32(a,uint32(V))
p=aH+8
goto C
D:X=3
goto E
F:aL= *_i32(a,uint32(Z))
aa=aL+8
goto G
H:aM= *_i32(a,uint32(j)+16)
if 3<=uint32(aM){goto L
}
Fn11511(m,5,8554315,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
L:ab= *_i32(a,uint32(l0)+16)
ac=ab+96
aN=int32(*_u8(a,uint32(ab)+104))
if aN==10{goto M
}
q=ac
N: *_i32(a,uint32(q))=j
aP=int32(*_u8(a,uint32(j)+4))
if aP&64!=0{goto O
}
aQ= *_i32(a,uint32(j))
*_i32(a,uint32(j))=aQ+1
*_i32(a,uint32(q)+8)=262
goto b
M:aO= *_i32(a,uint32(ac))
q=aO+8
goto N
O: *_i32(a,uint32(q)+8)=6
goto b
I:ad= *_i32(a,uint32(l0)+16)
ae=ad+96
aS=int32(*_u8(a,uint32(ad)+104))
if aS==10{goto P
}
A=ae
Q: *_i32(a,uint32(A)+8)=4
*_i64(a,uint32(A))=ah
goto b
P:aT= *_i32(a,uint32(ae))
A=aT+8
goto Q
}
func Fn8845(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,ar,b,e,F,as,G,at,au,q,av,aw,ax,ay,H,I int32
var J,K,L,d,N,r,s,O,P,Q,az,aA,c,t,aB,aC int32
var R,S,aD,g,T,u,aE,aF,U,V,aG,aH,v,aI,w,aJ int32
var aK,W,X,aL,Y,Z,aa,ab,ac,h,i,j,k,aM,f,aN int32
var aO,x,y,ad,aP,aQ,l,n,o,ae,aR,aS,z,A,B,C int32
var aT,aU,af,ag,aV,aW,D,aX,aY,aZ,a0,a1,ah,a2,ai,a3 int32
var a4,aj,a5,a6,a7,ak int32
var a8,al,E,am,an,ao,ap,aq int64
_=a6
p=0
ar=m.G0
b=ar-48
m.G0=b
*_i64(a,uint32(b)+24)=0
e= *_i32(a,uint32(l0)+28)
if uint32(e-6)<=4294967290{goto n
}
G=l0+48
at=int32(*_u8(a,uint32(l0)+56))
if at==9{goto o
}
p:H=1
I= *(*int32)(unsafe.Add(a,_consts[1]))
if I!=0{goto q
}
J=9
r:if I!=0{goto s
}
K=14
t:h=J
i=G
j=K
k=H
d:Fn11503(m,h,k,0,j,i)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
b:m.G0=b+48
return
e:if B==0{goto u
}
v: *_i64(a,uint32(b)+24)= -1
w:Fn11185(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
E= *_i64(a,uint32(b)+24)
if E<0{goto x
}
am=4026531840
if uint64(am)<=uint64(E){goto y
}
an=E
z:D=Fn11462(m,base.I32_wrap_i64(an)+1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
ao=4026531840
ap= *_i64(a,uint32(b)+24)
if ao<=ap{goto A
}
aq=ap
B:aY=Fn11221(m,d,D,base.I32_wrap_i64(aq)+1,b+20)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY!=0{ah=D
goto g
}
Fn11415(m,D)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn11188(m,d)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
c:ae=0
Fn10898(m,ae,8192,8962842,ae)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *(*int32)(unsafe.Add(a,_consts[1]))
if aS!=0{goto b
}
z=l
A=n
B=o
C=92
goto e
C:if aI!=1{goto D
}
x=int32(*_u8(a,uint32(g)+20))
y=int32(*_u8(a,uint32(v)+20))
if f==0{l=x
n=y
o=c
goto c
}
ad= *_i32(a,uint32(f)+16)
if 2<=uint32(ad){goto E
}
if ad==0{z=x
A=y
B=c
C= -1
goto e
}
aQ=int32(*_u8(a,uint32(f)+20))
z=x
A=y
B=c
C=aQ
goto e
h:Fn11511(m,3,8660953,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
f:if T==1{goto C
}
goto h
n:F=1
Fn11502(m,F,5)
a=m.M
as=m.ExcPending
if as==0{h=F
i=p
j=p
k=p
goto d
}
a:return
i:L=1
d= *_i32(a,uint32(q)+20)
N=44
r=34
if e==L{l=N
n=r
o=L
goto c
}
s=l0- -64
O=int32(*_u8(a,uint32(l0)+72))
if O!=4{goto F
}
a8= *_i64(a,uint32(s))
*_i64(a,uint32(b)+24)=a8
c=0
j:if uint32(e)<3{l=N
n=r
o=c
goto c
}
t=l0+80
aB=int32(*_u8(a,uint32(l0)+88))
if aB==6{goto G
}
R=3
S=Fn11520(m,t,R)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if S==0{Y=t
Z=R
goto k
}
g=S
H:T= *_i32(a,uint32(g)+16)
if e!=3{goto I
}
if T!=1{goto h
}
aH=int32(*_u8(a,uint32(g)+20))
l=aH
n=r
o=c
goto c
o:au= *(*int32)(unsafe.Add(a,_consts[23]))
q= *_i32(a,uint32(G))
av= *_i32(a,uint32(q)+16)
if au==av{goto i
}
aw= *(*int32)(unsafe.Add(a,_consts[24]))
ax= *_i32(a,uint32(q)+16)
if aw==ax{goto i
}
Fn11510(m,1,8987137,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto p
q:J=H
goto r
s:K=0
goto t
l:h=9
i=aa
j=ab
k=ac
goto d
J:Q=2
az=Fn11526(m,s,b+24,Q)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{aa=s
ab=P
ac=Q
goto l
}
c=0
goto j
F:P=1
if O!=P{goto J
}
*_i64(a,uint32(b)+24)=0
c=1
goto j
k:aa=Y
ab=4
ac=Z
goto l
G:aC= *_i32(a,uint32(t))
g=aC
goto H
m:aI= *_i32(a,uint32(v)+16)
if e!=5{goto K
}
w=l0+112
aJ=int32(*_u8(a,uint32(l0)+120))
if aJ==6{goto L
}
W=5
X=Fn11520(m,w,W)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if X!=0{f=X
goto f
}
Y=w
Z=W
goto k
I:u=l0+96
aE=int32(*_u8(a,uint32(l0)+104))
if aE==6{goto M
}
U=4
V=Fn11520(m,u,U)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if V!=0{v=V
goto m
}
h=9
i=u
j=4
k=U
goto d
M:aF= *_i32(a,uint32(u))
v=aF
goto m
K:f=0
goto f
L:aK= *_i32(a,uint32(w))
f=aK
goto f
D:Fn11511(m,4,8660953,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
E:Fn11511(m,5,8660899,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
N:if uint64(al)<9223372036854775807{goto w
}
*_i64(a,uint32(b))=9223372036854775806
Fn11511(m,2,9012537,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
u:al= *_i64(a,uint32(b)+24)
if al!=0{goto N
}
goto v
g:a2= *_i32(a,uint32(b)+20)
ai=Fn8846(m,d,base.I32_extend8_s(z),base.I32_extend8_s(A),C,a2,ah)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn11188(m,d)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if ai==0{goto O
}
ak=ai
P: *_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ak
goto b
x:af=0
ag=Fn11221(m,d,af,af,b+20)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if ag!=0{ah=ag
goto g
}
Fn11188(m,d)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
y:an=am
goto z
A:aq=ao
goto B
O:aj=Fn13254(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(b)+40)=1
a6=Fn13302(m,aj,b+32)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
ak=aj
goto P
}
func Fn9078(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var Y,Z,aa,b,ab,d,l,n,u,o,v,i,e,j,ac,ad int32
var w,x,y,z,ae,af,ag,ah,f,A,p,B,q,ai,r,aj int32
var ak,C,al,D,k,E,F,G,g,am,an,ao,H,ap,I,J int32
var aq,K,s,h,ar,as,at,L,au,N,O,P,t,av,aw,ax int32
var Q,ay,R,S,az,aA,aB,T,U,aC,V,W,aD,aE,aF,X int32
var c,aG,aH int32
_,_,_,_=aj,an,as,aw
Y=m.G0
Z=m.G4
if Y-Z<65536{goto g
}
aa=m.G0
b=aa-96
m.G0=b
ab=int32(*_u8(a,uint32(l2)+8))
switch ab-6{case 0:goto h
case 1:goto i
default:}
T=int32(*_u8(a,uint32(l2)+8))
if T==10{goto j
}
V=l2
W=T
k:switch W&255-2{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
case 7:goto s
case 8,9,13,15:goto t
case 10:goto u
case 11:goto v
case 12:goto w
case 14:goto x
case 16:goto y
case 17:goto z
default:X=8793884
}
A:c=X
a: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=l1
Fn13878(m,8756187,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
c:m.G0=b+96
return
g:base.Wasm_trap_unreachable()
for{}
i:Fn9079(m,l0,l1,l2)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
goto c
h:d= *_i32(a,uint32(l1)+16)
if d!=0{goto B
}
C:o= *_i32(a,uint32(l2))
v=o+20
i= *_i32(a,uint32(o)+16)
if i!=0{goto D
}
E:p= *_i32(a,uint32(l0))
if p!=0{goto F
}
r=d
G:aj=Fn13743(m,l0,r,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
C= *_i32(a,uint32(l0))
al= *_i32(a,uint32(C)+16)
D=al
k=r
E=C
H:if d!=0{goto I
}
J:G= *_i32(a,uint32(l0))
*_i32(a,uint32(G)+16)=k
g=k+2
am= *_i32(a,uint32(l0)+4)
if uint32(am)<=uint32(g){goto K
}
I=G
J=k
L:aq=8250
*_u16(a,uint32(I+J)+20)=uint16(aq)
K= *_i32(a,uint32(l0))
*_i32(a,uint32(K)+16)=g
s= *_i32(a,uint32(o)+16)
h=s+g
ar= *_i32(a,uint32(l0)+4)
if uint32(ar)<=uint32(h){goto M
}
N=g
O=K
N:if s!=0{goto O
}
P:P= *_i32(a,uint32(l0))
*_i32(a,uint32(P)+16)=h
t=h+2
av= *_i32(a,uint32(l0)+4)
if uint32(av)<=uint32(t){goto Q
}
R=P
S=h
R:az=2573
*_u16(a,uint32(R+S)+20)=uint16(az)
aA= *_i32(a,uint32(l0))
*_i32(a,uint32(aA)+16)=t
goto c
e: *_i32(a,uint32(b)+80)=l1
Fn13880(m,8553551,b+80)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
goto c
B:l=0
S:n=int32(*_i8(a,uint32(l1+l+20)))
if n<33{goto e
}
if n==58{goto e
}
if n&255==127{goto e
}
u=l+1
if d!=u{l=u
goto S
}
goto C
D:e=0
T:j=e+v
ac=int32(*_u8(a,uint32(j)))
switch ac{case 0:goto U
default:f=1
case 10:goto V
case 13:goto W
}
d:A=e+f
if uint32(A)<uint32(i){e=A
goto T
}
goto E
U: *_i32(a,uint32(b)+64)=l1
Fn13880(m,8678337,b- -64)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
goto c
f: *_i32(a,uint32(b)+16)=l1
Fn13880(m,8678477,b+16)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
goto c
X: *_i32(a,uint32(b)+32)=l1
Fn13880(m,8678268,b+32)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
goto c
V:if 2<=uint32(i-e){goto Y
}
Z: *_i32(a,uint32(b)+48)=l1
Fn13880(m,8678408,b+48)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
goto c
W:ad=int32(*_u8(a,uint32(j)+1))
if ad!=10{goto X
}
if uint32(i-e)<3{goto f
}
w=3
x=int32(*_u8(a,uint32(j)+2))
if x==32{f=w
goto d
}
if x!=9{goto f
}
f=w
goto d
Y:y=2
z=int32(*_u8(a,uint32(j)+1))
if z==9{f=y
goto d
}
if z==32{f=y
goto d
}
goto Z
b:return
F:B= *_i32(a,uint32(p)+16)
q=B+d
ai= *_i32(a,uint32(l0)+4)
if uint32(q)<uint32(ai){D=B
k=q
E=p
goto H
}
r=q
goto G
I:F=20
base.MemoryCopy(m,D+E+F,l1+F,d)
goto J
K:an=Fn13743(m,l0,g,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
H= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(H)+16)
I=H
J=ap
goto L
M:as=Fn13743(m,l0,h,0)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
L= *_i32(a,uint32(l0))
au= *_i32(a,uint32(L)+16)
N=au
O=L
goto N
O:base.MemoryCopy(m,N+O+20,v,s)
goto P
Q:aw=Fn13743(m,l0,t,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
Q= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(Q)+16)
R=Q
S=ay
goto R
y:X=8787396
goto A
m:c=8879606
goto a
l:c=8905609
goto a
t:base.Wasm_trap_unreachable()
for{}
z:c=8524527
goto a
x:c=9023364
goto a
w:c=9017202
goto a
q:c=8423666
goto a
v:c=8952703
goto a
u:c=8952984
goto a
s:c=8987399
goto a
p:c=8850815
goto a
o:c=8524692
goto a
n:c=8482294
goto a
r:aD= *_i32(a,uint32(V))
aE= *_i32(a,uint32(aD)+16)
aF= *_i32(a,uint32(aE)+4)
c=aF+20
goto a
j:U= *_i32(a,uint32(l2))
aC=int32(*_u8(a,uint32(U)+16))
V=U+8
W=aC
goto k
}
func Fn9079(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,w,c,g,j,x,d,k,l,y,z,f,n,h,A,o int32
var B,e,p,q,r,C,s,t,D,E,F,u,b,G,H,v int32
i=0
w=m.G0
c=w-32
m.G0=c
g= *_i32(a,uint32(l2))
j= *_i32(a,uint32(g)+20)
if j==i{goto b
}
x= *_i32(a,uint32(g)+16)
d=x
k=i
l=j
d:y=int32(*_u8(a,uint32(g)+8))
if y&4!=0{goto e
}
z= *_i32(a,uint32(d)+24)
f=z
n=d+32
f:h=int32(*_u8(a,uint32(d)+8))
if h!=0{goto g
}
h:v=l-1
if v!=0{d=n
k=f
l=v
goto d
}
b:m.G0=c+32
return
e:f=k
n=d+16
goto f
g:if f!=0{goto i
}
if h==10{goto j
}
e=d
p=h
k:if p&255!=6{goto l
}
Fn9078(m,l0,l1,e)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
goto h
i: *_i32(a,uint32(c)+20)=f
*_i32(a,uint32(c)+16)=l1
Fn13878(m,9005510,c+16)
a=m.M
A=m.ExcPending
if A==0{goto b
}
c:return
j:o= *_i32(a,uint32(d))
B=int32(*_u8(a,uint32(o)+16))
e=o+8
p=B
goto k
l:q=int32(*_u8(a,uint32(e)+8))
if q==10{goto m
}
s=e
t=q
n:switch t&255-2{case 0:goto o
case 1:goto p
case 2:goto q
case 3:goto r
case 4:goto s
case 5:goto t
case 6:goto u
case 7:goto v
case 8,9,13,15:goto w
case 10:goto x
case 11:goto y
case 12:goto z
case 14:goto A
case 16:goto B
case 17:goto C
default:u=8793884
}
D:b=u
a: *_i32(a,uint32(c)+4)=b
*_i32(a,uint32(c))=l1
Fn13878(m,9003358,c)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
goto b
B:u=8787396
goto D
p:b=8879606
goto a
o:b=8905609
goto a
w:base.Wasm_trap_unreachable()
for{}
C:b=8524527
goto a
A:b=9023364
goto a
z:b=9017202
goto a
t:b=8423666
goto a
y:b=8952703
goto a
x:b=8952984
goto a
v:b=8987399
goto a
s:b=8850815
goto a
r:b=8524692
goto a
q:b=8482294
goto a
u:D= *_i32(a,uint32(s))
E= *_i32(a,uint32(D)+16)
F= *_i32(a,uint32(E)+4)
b=F+20
goto a
m:r= *_i32(a,uint32(e))
C=int32(*_u8(a,uint32(r)+16))
s=r+8
t=C
goto n
}
func Fn9430(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,K,ay,L,az,w,aA,aB,N,O,aC,P,Q,R,S,aD int32
var x,y,r,T,b,aE,d,j,s,e,z,U,t,aF,u,c int32
var V,k,i,aG,W,X,aH,Y,Z,aI,aa,ab,aJ,ac,ad,aK int32
var ae,af,A,aL,ag,ah,B,C,f,ai,aM,l,D,E,aj,aN int32
var g,h,ak,F,G,aO,al,am,aP,an,aQ,ao,ap,aR,aS,aT int32
var aq,ar,aU,as,at,H,v,au,aV,n,aW,aX,o,aY,aZ,p int32
var a0,a1,q,a2,av,a3,a4,I,a5,aw int32
var ax float64
J=0
K=1
ay= *_i32(a,uint32(l0)+28)
if ay!=K{goto g
}
w=l0+48
aA=int32(*_u8(a,uint32(l0)+56))
if aA==6{goto h
}
N=1
O=Fn11520(m,w,N)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if O!=0{x=O
goto b
}
P=9
Q=N
R=w
S=4
i:Fn11503(m,P,Q,0,S,R)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
return
b:y=x+20
r= *_i32(a,uint32(x)+16)
T=int32(uint32(r)>>1)
b=Fn11465(m,T,3,72)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
*_i32(a,uint32(b)+16)=T*3+46
d=y+r
j=b+20
if 4<=uint32(r){goto j
}
if r==0{n=j
goto c
}
D=j
E=y
k:aj=d-E
aN=aj&63+32
*_u8(a,uint32(D))=uint8(aN)
g=D+1
h=E
ak=0
F=aj
l:G=96
aO=int32(*_u8(a,uint32(h)))
al=int32(uint32(aO)>>2)
if al!=0{goto m
}
am=G
n: *_u8(a,uint32(g))=uint8(am)
aP=int32(*_u8(a,uint32(h)))
an=4
aQ=int32(*_u8(a,uint32(h)+1))
ao=aP<<(uint(an)%32)&48|int32(uint32(aQ)>>(uint(an)%32))
if ao!=0{goto o
}
ap=96
p: *_u8(a,uint32(g)+1)=uint8(ap)
if F<=1{goto q
}
aS=int32(*_u8(a,uint32(h)+1))
aT=int32(*_u8(a,uint32(h)+2))
aq=aS<<2&60|int32(uint32(aT)>>6)
if aq!=0{goto r
}
ar=96
s: *_u8(a,uint32(g)+2)=uint8(ar)
if F==2{H=G
goto d
}
aU=int32(*_u8(a,uint32(h)+2))
as=aU&63
if as!=0{goto t
}
at=96
u:H=at
d: *_u8(a,uint32(g)+3)=uint8(H)
v=g+4
au=ak
v:if 44<uint32(au){n=v
goto c
}
aV=10
*_u8(a,uint32(v))=uint8(aV)
n=v+1
c:aW=0
*_u8(a,uint32(n)+2)=uint8(aW)
aX=2656
*_u16(a,uint32(n))=uint16(aX)
o=n+2-j
aY=int32(*_u8(a,uint32(b)+4))
if aY&64!=0{goto e
}
aZ= *_i32(a,uint32(b))
if aZ!=1{goto e
}
p=Fn11467(m,b,1,o,24)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i64(a,uint32(p)+8)=0
*_i32(a,uint32(p)+16)=o
a1= *_i32(a,uint32(p)+4)
*_i32(a,uint32(p)+4)=a1& -513
I=p
w: *_i32(a,uint32(l1))=I
a5= *_i32(a,uint32(I)+4)
if a5&64!=0{goto x
}
aw=262
y: *_i32(a,uint32(l1)+8)=aw
return
g:L=1
Fn11502(m,L,L)
a=m.M
az=m.ExcPending
if az==0{P=K
Q=J
R=J
S=0
goto i
}
a:return
h:aB= *_i32(a,uint32(w))
x=aB
goto b
j:s=j
e=y
z=45
z:U=e+z
if uint32(U)<=uint32(d){u=U
c=z
goto f
}
t=d-e
aF=base.I32_rem_u_s(t,int32(3))
if aF==0{goto A
}
ax=float64(3)
u=e+base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_floor(base.F64_div(base.F64_convert_i32_u(t),ax)),ax))
c=t
f:if c!=0{goto B
}
V=96
C: *_u8(a,uint32(s))=uint8(V)
if uint32(e)<uint32(u){goto D
}
C=s
f=e
E:ai=C+1
if c!=45{goto F
}
aM=10
*_u8(a,uint32(ai))=uint8(aM)
l=C+2
G:if uint32(f+3)<uint32(d){s=l
e=f
z=c
goto z
}
if uint32(d)<=uint32(f){v=l
au=c
goto v
}
if c==45{D=l
E=f
goto k
}
g=l
h=f
ak=c
F=d-f
goto l
A:u=d
c=t
goto f
B:V=c&63+32
goto C
D:k=s
i=e
H:aG=int32(*_u8(a,uint32(i)))
W=int32(uint32(aG)>>2)
if W!=0{goto I
}
X=96
J: *_u8(a,uint32(k+1))=uint8(X)
aH=int32(*_u8(a,uint32(i)))
Y=4
Z=i+1
aI=int32(*_u8(a,uint32(Z)))
aa=aH<<(uint(Y)%32)&48|int32(uint32(aI)>>(uint(Y)%32))
if aa!=0{goto K
}
ab=96
L: *_u8(a,uint32(k+2))=uint8(ab)
aJ=int32(*_u8(a,uint32(Z)))
ac=2
ad=i+ac
aK=int32(*_u8(a,uint32(ad)))
ae=aJ<<(uint(ac)%32)&60|int32(uint32(aK)>>6)
if ae!=0{goto M
}
af=96
N: *_u8(a,uint32(k+3))=uint8(af)
A=k+4
aL=int32(*_u8(a,uint32(ad)))
ag=aL&63
if ag!=0{goto O
}
ah=96
P: *_u8(a,uint32(A))=uint8(ah)
B=i+3
if uint32(B)<uint32(u){k=A
i=B
goto H
}
C=A
f=B
goto E
I:X=W+32
goto J
K:ab=aa+32
goto L
M:af=ae+32
goto N
O:ah=ag+32
goto P
F:l=ai
goto G
m:am=al+32
goto n
o:ap=ao+32
goto p
q:aR=96
*_u8(a,uint32(g)+2)=uint8(aR)
H=G
goto d
r:ar=aq+32
goto s
t:at=as+32
goto u
e:q=Fn11462(m,(o+28)&-8)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(q)+16)=o
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=94489280513
av=o+1
if av!=0{goto Q
}
R:a3=int32(*_u8(a,uint32(b)+4))
if a3&64==0{goto S
}
T:I=q
goto w
Q:base.MemoryCopy(m,q+20,j,av)
goto R
S:a4= *_i32(a,uint32(b))
*_i32(a,uint32(b))=a4-1
goto T
x:aw=6
goto y
}
func Fn12291(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var U,f,V,p,y,z,W,k,n,A,B,C,D,b,q,E int32
var X,Y,Z,g,aa,ab,F,ac,ad,G,ae,af,ag,H,ah,I int32
var ai,aj,ak,J,al,am,an,ao,h,ap,aq,ar,as,at,K,au int32
var av,L,aw,ax,c,i,ay,N,az,aA,aB,aC,r,aD,d,aE int32
var o,aF,aG,s,aH,aI,aJ,aK,aL,O,aM,t,aN,e,u,aO int32
var P,aP,l,aQ,v,aR,aS,w,Q,aT,j,aU,R,aV,aW,aX int32
var aY,aZ,a0,x,a1,S,a2,T,a3,a4,a5 int32
U=m.G0
f=U-16
m.G0=f
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(f)+12)=0
V= *_i32(a,uint32(l1)+4)
p=l0+V
y=int32(*_u8(a,uint32(p)+8))
if y==12{goto k
}
k=p
n=y
l:A=n&255
if A==7{goto m
}
if A==10{goto n
}
b=k
q=n
o:E=q&255
if E!=8{goto p
}
g= *_i32(a,uint32(b))
aa= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aa+1
ab= *_i32(a,uint32(l1)+8)
F=l0+ab
ac=int32(*_u8(a,uint32(F)+8))
if ac!=0{goto q
}
Fn12086(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
G=28089048
r:ae= *_i32(a,uint32(l1)+32)
Fn12278(m,g,G,ae,l1,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(g))
H=ag-1
*_i32(a,uint32(g))=H
if H!=0{goto b
}
Fn13596(m,g)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b:a0= *_i32(a,uint32(l1)+4)
x=l0+a0
a1=int32(*_u8(a,uint32(x)+9))
if a1==0{goto f
}
S= *_i32(a,uint32(x))
a2= *_i32(a,uint32(S))
T=a2-1
*_i32(a,uint32(S))=T
if T!=0{goto f
}
a3= *_i32(a,uint32(x))
Fn13802(m,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
f:a5= *_i32(a,uint32(l0))
m.G0=f+16
return a5+56
k:z= *_i32(a,uint32(p))
W=int32(*_u8(a,uint32(z)+8))
k=z
n=W
goto l
c:aY=int32(*_u8(a,uint32(l1)+27))
if aY==0{goto b
}
aZ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aZ)+8)=1
goto b
d:i= *_i32(a,uint32(c))
ay= *_i32(a,uint32(i))
if uint32(ay)<2{goto s
}
N=Fn13279(m,i)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=N
aA=int32(*_u8(a,uint32(i)+4))
if aA&64!=0{r=N
goto g
}
aB= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aB-1
aC= *_i32(a,uint32(c))
r=aC
g:aD= *_i32(a,uint32(l1)+8)
d=Fn12284(m,r,l0+aD,l0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if d==0{goto c
}
o= *_i32(a,uint32(l1)+32)
aF=int32(*_u8(a,uint32(d)+9))
if aF==0{e=d
goto h
}
aG=int32(*_u8(a,uint32(d)+8))
if aG==10{goto t
}
t=d
u:aN= *_i32(a,uint32(t))
*_i32(a,uint32(f)+12)=aN
e=t
h:u= *_i32(a,uint32(o))
aO= *_i32(a,uint32(o)+4)
P= *_i32(a,uint32(o)+8)
*_i32(a,uint32(e)+8)=P
*_i32(a,uint32(e)+4)=aO
*_i32(a,uint32(e))=u
if P&65280==0{l=e
goto i
}
aP= *_i32(a,uint32(u))
*_i32(a,uint32(u))=aP+1
l=e
i:aQ=int32(*_u8(a,uint32(l1)+27))
if aQ==0{goto j
}
v= *_i32(a,uint32(l))
aR= *_i32(a,uint32(l)+4)
aS= *_i32(a,uint32(l1)+12)
w=l0+aS
Q= *_i32(a,uint32(l)+8)
*_i32(a,uint32(w)+8)=Q
*_i32(a,uint32(w)+4)=aR
*_i32(a,uint32(w))=v
if Q&65280==0{goto j
}
aT= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aT+1
j:j= *_i32(a,uint32(f)+12)
if j==0{goto b
}
aU= *_i32(a,uint32(j))
R=aU-1
*_i32(a,uint32(j))=R
if R==0{goto v
}
aW= *_i32(a,uint32(j)+4)
if aW&-1008!=0{goto b
}
Fn13207(m,j)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
m:c=k
goto d
n:B= *_i32(a,uint32(k))
C=B+8
D=int32(*_u8(a,uint32(B)+16))
if D==7{c=C
goto d
}
b=C
q=D
goto o
w:if uint32(q&255)<=2{goto x
}
Fn12279(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
L= *_i32(a,uint32(l1)+8)
aw=int32(*_u8(a,uint32(l0+L)+8))
if aw!=0{goto c
}
Fn12090(m,L,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto c
p:if E!=6{goto w
}
X= *_i32(a,uint32(l1)+8)
Y= *_i32(a,uint32(l1)+32)
Fn12277(m,b,l0+X,Y,l1,l0)
a=m.M
Z=m.ExcPending
if Z==0{goto b
}
a:return 0
q:G=F
goto r
x:if n&255!=10{goto e
}
I= *_i32(a,uint32(k))
ai= *_i32(a,uint32(I)+24)
if ai==0{goto e
}
aj=Fn12087(m,I)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto e
}
J= *_i32(a,uint32(l1)+8)
al=int32(*_u8(a,uint32(l0+J)+8))
if al==0{goto y
}
z:an=int32(*_u8(a,uint32(l1)+27))
if an&6==0{goto b
}
ao= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ao)+8)=0
goto b
e:h=Fn13254(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(b))=h
aq=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if aq!=2{c=b
goto d
}
ar= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ar+1
Fn13870(m,8192,9041323,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(h))
K=at-1
*_i32(a,uint32(h))=K
if K!=0{c=b
goto d
}
Fn13315(m,h)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto c
y:Fn12090(m,J,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto z
s:r=i
goto g
t:s= *_i32(a,uint32(d))
aH= *_i32(a,uint32(s)+24)
if aH!=0{goto A
}
O=s+8
aM=int32(*_u8(a,uint32(s)+17))
if aM==0{e=O
goto h
}
t=O
goto u
A:aI= *_i32(a,uint32(l0)+12)
aJ= *_i32(a,uint32(aI)+4)
aK=Fn12092(m,d,o,1,int32(uint32(aJ)>>31),f+12)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
l=aK
goto i
v:Fn13802(m,j)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
goto b
}
func Fn12299(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,f,S,k,o,A,B,C,b,p,T,U,V,g,W,X int32
var D,r,Y,Z,aa,s,ab,ac,E,ad,F,ae,af,ag,ah,ai int32
var h,aj,ak,al,am,an,G,ao,ap,c,i,aq,H,ar,as,at int32
var au,t,av,d,aw,I,J,ax,ay,l,az,aA,u,aB,aC,aD int32
var aE,aF,K,aG,v,aH,e,aI,aJ,q,w,aK,L,aL,n,aM int32
var x,aN,aO,y,N,aP,j,aQ,O,aR,aS,aT,aU,aV,aW,z int32
var aX,P,aY,Q,aZ,a0,a1 int32
R=m.G0
f=R-16
m.G0=f
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(f)+12)=0
S= *_i32(a,uint32(l1)+4)
k=l0+S
o=int32(*_u8(a,uint32(k)+8))
if o==7{goto l
}
if o==10{goto m
}
b=k
p=o
n:if p!=8{goto o
}
g= *_i32(a,uint32(b))
W= *_i32(a,uint32(g))
*_i32(a,uint32(g))=W+1
X= *_i32(a,uint32(l1)+8)
D= *_i32(a,uint32(l1)+32)
r=l0+D
Y=int32(*_u8(a,uint32(r)+8))
switch Y{case 0:goto p
default:s=r
case 10:goto q
}
f:Fn12278(m,g,l0+X,s,l1,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(g))
E=ac-1
*_i32(a,uint32(g))=E
if E!=0{goto b
}
Fn13596(m,g)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b:aW= *_i32(a,uint32(l1)+8)
z=l0+aW
aX=int32(*_u8(a,uint32(z)+9))
if aX==0{goto g
}
P= *_i32(a,uint32(z))
aY= *_i32(a,uint32(P))
Q=aY-1
*_i32(a,uint32(P))=Q
if Q!=0{goto g
}
aZ= *_i32(a,uint32(z))
Fn13802(m,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
g:a1= *_i32(a,uint32(l0))
m.G0=f+16
return a1+56
d:aU=int32(*_u8(a,uint32(l1)+27))
if aU==0{goto b
}
aV= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aV)+8)=1
goto b
c:i= *_i32(a,uint32(c))
aq= *_i32(a,uint32(i))
if uint32(aq)<2{goto r
}
H=Fn13279(m,i)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=H
as=int32(*_u8(a,uint32(i)+4))
if as&64!=0{t=H
goto h
}
at= *_i32(a,uint32(i))
*_i32(a,uint32(i))=at-1
au= *_i32(a,uint32(c))
t=au
h:av= *_i32(a,uint32(l1)+8)
d=Fn12284(m,t,l0+av,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if d==0{goto d
}
I= *_i32(a,uint32(l1)+32)
J=l0+I
ax=int32(*_u8(a,uint32(J)+8))
if ax==0{goto s
}
l=J
t:az=int32(*_u8(a,uint32(d)+9))
if az==0{e=d
goto i
}
aA=int32(*_u8(a,uint32(d)+8))
if aA==10{goto u
}
v=d
v:aH= *_i32(a,uint32(v))
*_i32(a,uint32(f)+12)=aH
e=v
i:aI=int32(*_u8(a,uint32(l)+8))
if aI==10{goto w
}
q=l
x:w= *_i32(a,uint32(q))
aK= *_i32(a,uint32(q)+4)
L= *_i32(a,uint32(q)+8)
*_i32(a,uint32(e)+8)=L
*_i32(a,uint32(e)+4)=aK
*_i32(a,uint32(e))=w
if L&65280==0{n=e
goto j
}
aL= *_i32(a,uint32(w))
*_i32(a,uint32(w))=aL+1
n=e
j:aM=int32(*_u8(a,uint32(l1)+27))
if aM==0{goto k
}
x= *_i32(a,uint32(n))
aN= *_i32(a,uint32(n)+4)
aO= *_i32(a,uint32(l1)+12)
y=l0+aO
N= *_i32(a,uint32(n)+8)
*_i32(a,uint32(y)+8)=N
*_i32(a,uint32(y)+4)=aN
*_i32(a,uint32(y))=x
if N&65280==0{goto k
}
aP= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aP+1
k:j= *_i32(a,uint32(f)+12)
if j==0{goto b
}
aQ= *_i32(a,uint32(j))
O=aQ-1
*_i32(a,uint32(j))=O
if O==0{goto y
}
aS= *_i32(a,uint32(j)+4)
if aS&-1008!=0{goto b
}
Fn13207(m,j)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
l:c=k
goto c
m:A= *_i32(a,uint32(k))
B=A+8
C=int32(*_u8(a,uint32(A)+16))
if C==7{c=B
goto c
}
b=B
p=C
goto n
z:if uint32(p)<=2{goto A
}
Fn12279(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto d
o:if p!=6{goto z
}
T= *_i32(a,uint32(l1)+8)
U= *_i32(a,uint32(l1)+32)
Fn12277(m,b,l0+T,l0+U,l1,l0)
a=m.M
V=m.ExcPending
if V==0{goto b
}
a:return 0
q:aa= *_i32(a,uint32(r))
s=aa+8
goto f
p:Fn12090(m,D,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
s=28089048
goto f
A:if o!=10{goto e
}
F= *_i32(a,uint32(k))
ae= *_i32(a,uint32(F)+24)
if ae==0{goto e
}
af=Fn12087(m,F)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto e
}
ah=int32(*_u8(a,uint32(l1)+27))
if ah&6==0{goto b
}
ai= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ai)+8)=0
goto b
e:h=Fn13254(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(b))=h
ak=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if ak!=2{c=b
goto c
}
al= *_i32(a,uint32(h))
*_i32(a,uint32(h))=al+1
Fn13870(m,8192,9041323,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(h))
G=an-1
*_i32(a,uint32(h))=G
if G!=0{c=b
goto c
}
Fn13315(m,h)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto d
r:t=i
goto h
s:Fn12090(m,I,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
l=28089048
goto t
u:u= *_i32(a,uint32(d))
aB= *_i32(a,uint32(u)+24)
if aB!=0{goto B
}
K=u+8
aG=int32(*_u8(a,uint32(u)+17))
if aG==0{e=K
goto i
}
v=K
goto v
B:aC= *_i32(a,uint32(l0)+12)
aD= *_i32(a,uint32(aC)+4)
aE=Fn12092(m,d,l,8,int32(uint32(aD)>>31),f+12)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
n=aE
goto j
w:aJ= *_i32(a,uint32(l))
q=aJ+8
goto x
y:Fn13802(m,j)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
goto b
}
func Fn12318(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var al,am,an,e,ao,b,c,O,ap,aq,n,ar,o,as,at,g int32
var au,u,av,aw,d,v,ax,ay,az,aA,h,P,aB,Q,aC,w int32
var x,aD,R,y,S,p,q,T,aE,aF,U,z,V,A,r,W int32
var aG,aH,aI,aJ,aK,aL,B,aM,aN,C,X,aO,D,aP,Y,aQ int32
var aR,E,Z,F,aS,aT,aU,f,aV,aW,G,aX,aY,aZ,a0,a1 int32
var aa,a2,H,a3,k,a4,s,a5,I,a6,a7,J,ab,a8,i,a9 int32
var ba,bb,bc,bd,be,bf,bg,K,bh,l,ac,ad,ae,bi,L,af int32
var bj,t,bk,ag,bl,bm,N,bn,ah,bo,ai,bp,bq,j,br,aj int32
var bs,bt,bu,bv int32
var ak,bw,bx,by int64
_,_=az,aJ
al=m.G0
am=m.G4
if al-am<65536{goto m
}
an=m.G0
e=an-16
m.G0=e
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(e)+12)=0
ao= *_i32(a,uint32(l1)+32)
b=l0+ao
c= *_i32(a,uint32(l0)+16)
O= *_i32(a,uint32(c)+16)
ap= *_i32(a,uint32(l0)+40)
aq= *_i32(a,uint32(l1)+16)
n=ap+aq
ar= *_i32(a,uint32(n))
if O!=ar{i=c
goto c
}
o= *_i32(a,uint32(n)+4)
if 16<=o{goto n
}
if o<0{goto o
}
if o&4==0{i=c
goto c
}
D= *_i32(a,uint32(n)+8)
aP= *_i32(a,uint32(D)+28)
if aP&33554431!=0{goto p
}
Y=0
q:aQ= *_i32(a,uint32(D))
E=Y
Z=aQ
r:F=c+Z
aS=int32(*_u8(a,uint32(F)+8))
if aS==0{i=c
goto c
}
if E==0{f=F
goto g
}
aT=Fn12308(m,E,F,b,e+12,0,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
K=aT
s:bh=int32(*_u8(a,uint32(l1)+27))
if bh==0{goto e
}
if K==0{goto e
}
l=K
t:ac= *_i32(a,uint32(l)+8)
if ac&65280==0{t=l
goto h
}
if ac&255==10{goto u
}
L=l
v:af= *_i32(a,uint32(L))
bj= *_i32(a,uint32(af))
*_i32(a,uint32(af))=bj+1
t=L
h:by= *_i64(a,uint32(t))
bk= *_i32(a,uint32(l1)+12)
ag=l0+bk
bl= *_i32(a,uint32(t)+8)
*_i32(a,uint32(ag)+8)=bl
*_i64(a,uint32(ag))=by
e:bm= *_i32(a,uint32(l1)+32)
N=l0+bm
bn=int32(*_u8(a,uint32(N)+9))
if bn==0{goto b
}
ah= *_i32(a,uint32(N))
bo= *_i32(a,uint32(ah))
ai=bo-1
*_i32(a,uint32(ah))=ai
if ai!=0{goto b
}
bp= *_i32(a,uint32(N))
Fn13802(m,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
b:j= *_i32(a,uint32(e)+12)
if j==0{goto d
}
br= *_i32(a,uint32(j))
aj=br-1
*_i32(a,uint32(j))=aj
if aj==0{goto w
}
bt= *_i32(a,uint32(j)+4)
if bt&-1008!=0{goto d
}
Fn13207(m,j)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
d:bv= *_i32(a,uint32(l0))
m.G0=e+16
return bv+56
m:base.Wasm_trap_unreachable()
for{}
c:a9= *_i32(a,uint32(l1)+8)
ba= *_i32(a,uint32(a9))
bb= *_i32(a,uint32(l0)+40)
bc= *_i32(a,uint32(l1)+16)
bd= *_i32(a,uint32(i)+20)
be= *_i32(a,uint32(bd)+24)
bf=m.T0[be].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,ba,b,bb+bc)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
K=bf
goto s
g:aV=int32(*_u8(a,uint32(f)+9))
if aV==0{k=f
goto i
}
aW=int32(*_u8(a,uint32(f)+8))
if aW==10{goto x
}
H=f
y:a3= *_i32(a,uint32(H))
*_i32(a,uint32(e)+12)=a3
k=H
i:bx= *_i64(a,uint32(b))
a4= *_i32(a,uint32(b)+8)
*_i32(a,uint32(k)+8)=a4
*_i64(a,uint32(k))=bx
s=k
z:a5=int32(*_u8(a,uint32(l1)+27))
if a5==0{goto b
}
I= *_i32(a,uint32(s))
a6= *_i32(a,uint32(s)+4)
a7= *_i32(a,uint32(l1)+12)
J=l0+a7
ab= *_i32(a,uint32(s)+8)
*_i32(a,uint32(J)+8)=ab
*_i32(a,uint32(J)+4)=a6
*_i32(a,uint32(J))=I
if ab&65280==0{goto b
}
a8= *_i32(a,uint32(I))
*_i32(a,uint32(I))=a8+1
goto b
n:as= *_i32(a,uint32(n)+8)
E=as
Z=o
goto r
A:aR=int32(*_u8(a,uint32(l1)+27))
if aR==0{goto e
}
l=28089048
goto t
o:at= *_i32(a,uint32(l1)+8)
g= *_i32(a,uint32(at))
au= *_i32(a,uint32(c)+12)
if 1073741824<=uint32(au){goto B
}
d=c
v=O
C:ax= *_i32(a,uint32(v)+244)
if ax!=0{goto j
}
ay=int32(*_u8(a,uint32(v)+17))
if ay&128==0{goto j
}
az=Fn13538(m,d)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
j:h= *_i32(a,uint32(d)+24)
if h!=0{goto D
}
E:W= *_i32(a,uint32(d)+16)
aG= *_i32(a,uint32(W)+244)
if aG!=0{i=d
goto c
}
aH=int32(*_u8(a,uint32(W)+17))
if aH&128==0{i=d
goto c
}
aI= *_i32(a,uint32(d)+24)
aJ=Fn13285(m,aI,g,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=int32(*_u8(a,uint32(l1)+27))
if aL==0{goto b
}
B= *_i32(a,uint32(b))
aM= *_i32(a,uint32(b)+4)
aN= *_i32(a,uint32(l1)+12)
C=l0+aN
X= *_i32(a,uint32(b)+8)
*_i32(a,uint32(C)+8)=X
*_i32(a,uint32(C)+4)=aM
*_i32(a,uint32(C))=B
if X&65280==0{goto b
}
aO= *_i32(a,uint32(B))
*_i32(a,uint32(B))=aO+1
goto b
B:u=Fn13494(m,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if u==0{goto A
}
aw= *_i32(a,uint32(u)+16)
d=u
v=aw
goto C
a:return 0
D:P= *_i32(a,uint32(h))
if 2<=uint32(P){goto F
}
w=h
G:x= *_i32(a,uint32(w)+16)
aD= *_i32(a,uint32(w)+12)
ak= *_i64(a,uint32(g)+8)
R= *_i32(a,uint32(x+(aD|base.I32_wrap_i64(ak))<<2))
if R== -1{goto H
}
y=R+x
S= *_i32(a,uint32(y)+24)
if S==g{A=y
goto k
}
p=y
q=S
I:bw= *_i64(a,uint32(p)+16)
if bw!=ak{goto f
}
if q==0{goto f
}
T= *_i32(a,uint32(q)+16)
aE= *_i32(a,uint32(g)+16)
if T!=aE{goto f
}
aF=Fn37983(m,q+20,g+20,T)
a=m.M
if aF==0{A=p
goto k
}
f:U= *_i32(a,uint32(p)+12)
if U== -1{goto J
}
z=U+x
V= *_i32(a,uint32(z)+24)
if V!=g{p=z
q=V
goto I
}
A=z
k:r=A
l:if r!=0{f=r
goto g
}
goto E
F:aB=int32(*_u8(a,uint32(h)+4))
if aB&64==0{goto K
}
L:Q=Fn13279(m,h)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(d)+24)=Q
w=Q
goto G
K: *_i32(a,uint32(h))=P-1
goto L
H:r=0
goto l
J:r=0
goto l
p:Y=D
goto q
x:G= *_i32(a,uint32(f))
aX= *_i32(a,uint32(G)+24)
if aX!=0{goto M
}
aa=G+8
a2=int32(*_u8(a,uint32(G)+17))
if a2==0{k=aa
goto i
}
H=aa
goto y
M:aY= *_i32(a,uint32(l0)+12)
aZ= *_i32(a,uint32(aY)+4)
a0=Fn12092(m,f,b,2,int32(uint32(aZ)>>31),e+12)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
s=a0
goto z
u:ad= *_i32(a,uint32(l))
ae=ad+8
bi=int32(*_u8(a,uint32(ad)+17))
if bi==0{t=ae
goto h
}
L=ae
goto v
w:Fn13802(m,j)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto d
goto d
}
func Fn12824(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var O,P,Q,j,R,d,s,t,u,S,v,w,T,U,V,x int32
var b,W,X,y,Y,Z,n,aa,z,ab,A,ac,ad,ae,af,ag int32
var e,ah,f,B,ai,o,aj,ak,al,p,am,an,ao,k,ap,aq int32
var ar,as,at,au,av,g,aw,h,i,C,ax,ay,az,D,aA,aB int32
var aC,aD,l,aE,aF,E,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP int32
var F,G,aQ,aR,aS,aT,aU,aV,aW,aX,q,aY,H,aZ,I,a0 int32
var a1,a2,a3,a4,a5,J,K,a6,a7,a8,L,N,a9,r,ba,bb int32
var c int32
var bc,bd int64
_,_,_,_=as,aO,a4,a7
O=m.G0
P=m.G4
if O-P<65536{goto i
}
Q=m.G0
j=Q-16
m.G0=j
*_i32(a,uint32(l0))=l1
R= *_i32(a,uint32(l1)+4)
d=l0+R
s=int32(*_u8(a,uint32(d)+8))
if s!=7{goto j
}
ag= *_i32(a,uint32(l1)+12)
e=Fn11437(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
*_i64(a,uint32(e))=111669149697
*_i32(a,uint32(e)+24)=0
f= *_i32(a,uint32(d))
bc= *_i64(a,uint32(d)+4)
B=l0+ag
*_i32(a,uint32(B))=e
*_i32(a,uint32(B)+8)=778
*_i64(a,uint32(e)+12)=bc
*_i32(a,uint32(e)+8)=f
ai= *_i32(a,uint32(f))
if uint32(ai)<2{goto k
}
o=Fn13279(m,f)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
*_i32(a,uint32(e)+16)=775
*_i32(a,uint32(e)+8)=o
ak=int32(*_u8(a,uint32(f)+4))
if ak&64!=0{p=o
goto e
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al-1
p=o
e:am=Fn13275(m,p,0)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
ao= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ao)+12)=am
c=l1+28
c:m.G0=j+16
return c
i:base.Wasm_trap_unreachable()
for{}
d:ba=Fn12112(m,l0,r)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
c=ba
goto c
l:a7=27830836
a8= *(*int32)(unsafe.Add(a,_consts[25]))
L=a8-1
*(*int32)(unsafe.Add(a,_consts[25]))=L
N= *_i32(a,uint32(l1)+8)
if L==0{goto m
}
n:a9=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
if a9!=1{c=N
goto c
}
r=N
goto d
o:k= *_i32(a,uint32(d))
ap= *_i32(a,uint32(k)+16)
aq= *_i32(a,uint32(ap)+296)
if aq==0{goto p
}
aV=Fn12562(m,d,1,l1,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
aX= *_i32(a,uint32(l1)+4)
q=l0+aX
aY=int32(*_u8(a,uint32(q)+9))
if aY==0{goto f
}
H= *_i32(a,uint32(q))
aZ= *_i32(a,uint32(H))
I=aZ-1
*_i32(a,uint32(H))=I
if I!=0{goto f
}
a0= *_i32(a,uint32(q))
Fn13802(m,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
f:a2= *(*int32)(unsafe.Add(a,_consts[1]))
if a2!=0{goto q
}
if aV!=0{goto r
}
c=l1+28
goto c
j:if s==8{goto o
}
t=int32(*_u8(a,uint32(d)+8))
if t==10{goto s
}
v=d
w=t
t:switch w&255-2{case 0:goto u
case 1:goto v
case 2:goto w
case 3:goto x
case 4:goto y
case 5:goto z
case 6:goto A
case 7:goto B
case 8,9,13,15:goto C
case 10:goto D
case 11:goto E
case 12:goto F
case 14:goto G
case 16:goto H
case 17:goto I
default:x=8793884
}
J:b=x
a: *_i32(a,uint32(j))=b
Fn13870(m,2,8753679,j)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
X= *_i32(a,uint32(l1)+12)
y=0
*_i32(a,uint32(l0+X)+8)=y
Y= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+Y)+12)= -1
Z= *_i32(a,uint32(l1)+4)
n=l0+Z
aa=int32(*_u8(a,uint32(n)+9))
if aa==y{goto g
}
z= *_i32(a,uint32(n))
ab= *_i32(a,uint32(z))
A=ab-1
*_i32(a,uint32(z))=A
if A!=0{goto g
}
ac= *_i32(a,uint32(n))
Fn13802(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
g:ae= *(*int32)(unsafe.Add(a,_consts[1]))
if ae==0{goto l
}
af= *_i32(a,uint32(l0))
c=af
goto c
H:x=8787396
goto J
v:b=8879606
goto a
u:b=8905609
goto a
C:base.Wasm_trap_unreachable()
for{}
I:b=8524527
goto a
G:b=9023364
goto a
F:b=9017202
goto a
z:b=8423666
goto a
E:b=8952703
goto a
D:b=8952984
goto a
B:b=8987399
goto a
y:b=8850815
goto a
x:b=8524692
goto a
w:b=8482294
goto a
A:T= *_i32(a,uint32(v))
U= *_i32(a,uint32(T)+16)
V= *_i32(a,uint32(U)+4)
b=V+20
goto a
s:u= *_i32(a,uint32(d))
S=int32(*_u8(a,uint32(u)+16))
v=u+8
w=S
goto t
b:return 0
k:p=f
goto e
p:ar= *_i32(a,uint32(k)+12)
if 1073741824<=uint32(ar){goto K
}
g=k
L:aw= *_i32(a,uint32(l1)+12)
h=l0+aw
bd= *_i64(a,uint32(d)+4)
*_i64(a,uint32(h)+4)=bd
*_i32(a,uint32(h))=g
i= *_i32(a,uint32(g)+24)
if i==0{l=g
goto h
}
C= *_i32(a,uint32(i))
if uint32(C)<2{l=g
goto h
}
ax=int32(*_u8(a,uint32(i)+4))
if ax&64!=0{goto M
}
*_i32(a,uint32(i))=C-1
ay= *_i32(a,uint32(h))
az= *_i32(a,uint32(ay)+24)
D=az
N:aA=Fn13279(m,D)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
aC= *_i32(a,uint32(h))
*_i32(a,uint32(aC)+24)=aA
aD= *_i32(a,uint32(h))
l=aD
h:aE= *_i32(a,uint32(l)+20)
aF= *_i32(a,uint32(aE)+56)
E=m.T0[aF].(func(*base.Module,int32)int32)(m,l)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
aH= *_i32(a,uint32(E)+24)
if aH!=0{goto O
}
aI= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aI)+12)= -1
aJ= *(*int32)(unsafe.Add(a,_consts[1]))
if aJ==0{goto P
}
aK= *_i32(a,uint32(l0))
c=aK
goto c
O:aR=Fn13275(m,E,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
aT= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aT)+12)=aR
aU= *_i32(a,uint32(l0))
c=aU+28
goto c
P:aO=27830836
aP= *(*int32)(unsafe.Add(a,_consts[25]))
F=aP-1
*(*int32)(unsafe.Add(a,_consts[25]))=F
G= *_i32(a,uint32(l1)+8)
if F==0{goto Q
}
R:aQ=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
if aQ==1{r=G
goto d
}
c=G
goto c
S:aL=int32(*_u8(a,uint32(l1)+27))
if aL&6!=0{goto T
}
U:aN= *_i32(a,uint32(l0))
c=aN
goto c
K:as=Fn13494(m,k)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
au= *(*int32)(unsafe.Add(a,_consts[1]))
if au!=0{goto S
}
av= *_i32(a,uint32(d))
g=av
goto L
M:D=i
goto N
T:aM= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aM)+8)=0
goto U
Q: *(*int32)(unsafe.Add(a,_consts[25]))=65536
m.Gophper.Yield(m)
a=m.M
goto R
q:a3= *_i32(a,uint32(l0))
c=a3
goto c
r:a4=27830836
a5= *(*int32)(unsafe.Add(a,_consts[25]))
J=a5-1
*(*int32)(unsafe.Add(a,_consts[25]))=J
K= *_i32(a,uint32(l1)+8)
if J==0{goto V
}
W:a6=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
if a6==1{r=K
goto d
}
c=K
goto c
V: *(*int32)(unsafe.Add(a,_consts[25]))=65536
m.Gophper.Yield(m)
a=m.M
goto W
m: *(*int32)(unsafe.Add(a,_consts[25]))=65536
m.Gophper.Yield(m)
a=m.M
goto n
}
func Fn12981(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var X,v,l,Y,Z,n,aa,j,ab,w,x,ac,o,b,ad,y int32
var c,ae,d,af,k,ag,i,p,ah,ai,q,aj,ak,al,e,r int32
var am,z,an,ao,ap,s,aq,A,ar,B,as,at,C,au,f,av int32
var D,aw,E,ax,F,ay,G,H,az,I,aA,aB,g,aC,J,aD int32
var K,aE,L,aF,N,O,aG,aH,aI,aJ,t,aK,P,aL,Q,aM int32
var aN,aO,h,aP,R,aQ,S,aR,T,aS,U,V,aT,u,aU,W int32
var aV,aW int32
var aX int64
X= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0))=l1
v= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(v)+72)
if l&1!=0{goto i
}
n=l
j:if n!=0{o=n
goto h
}
aa= *_i32(a,uint32(v)+76)
j=Fn13279(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(w)+72)
if x&1!=0{goto k
}
*_i32(a,uint32(w)+72)=j
o=j
h:b=l0+X
ad= *_i32(a,uint32(o)+16)
y= *_i32(a,uint32(l1)+16)
c=ad+y&-8
if y&1!=0{goto l
}
aO=int32(*_u8(a,uint32(b)+9))
if aO==0{goto d
}
h= *_i32(a,uint32(b))
aP= *_i32(a,uint32(h))
R=aP-1
*_i32(a,uint32(h))=R
if R==0{goto m
}
S= *_i32(a,uint32(h)+4)
if S==26{goto n
}
U=h
V=S
o:if V&-1008!=0{goto d
}
Fn13207(m,U)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
d:u= *_i32(a,uint32(c))
aU= *_i32(a,uint32(c)+4)
W= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=W
*_i32(a,uint32(b)+4)=aU
*_i32(a,uint32(b))=u
if W&65280==0{goto b
}
aV= *_i32(a,uint32(u))
*_i32(a,uint32(u))=aV+1
b:aW= *_i32(a,uint32(l0))
return aW+28
i:Y= *(*int32)(unsafe.Add(a,_consts[27]))
Z= *_i32(a,uint32(Y+l))
n=Z
goto j
a:return 0
k:ac= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(ac+x))=j
o=j
goto h
l:ae=int32(*_u8(a,uint32(c)+8))
if ae!=10{goto p
}
I= *_i32(a,uint32(c))
aA= *_i32(a,uint32(I))
*_i32(a,uint32(I))=aA+1
aB=int32(*_u8(a,uint32(b)+9))
if aB==0{goto e
}
g= *_i32(a,uint32(b))
aC= *_i32(a,uint32(g))
J=aC-1
*_i32(a,uint32(g))=J
if J==0{goto q
}
K= *_i32(a,uint32(g)+4)
if K==26{goto r
}
N=g
O=K
s:if O&-1008!=0{goto e
}
Fn13207(m,N)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
e:aH= *_i32(a,uint32(c))
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=aH
aI=int32(*_u8(a,uint32(l1)+26))
if aI&6==0{goto b
}
aJ= *_i32(a,uint32(l1)+8)
t=l0+aJ
aK=int32(*_u8(a,uint32(t)+9))
if aK==0{goto b
}
P= *_i32(a,uint32(t))
aL= *_i32(a,uint32(P))
Q=aL-1
*_i32(a,uint32(P))=Q
if Q!=0{goto b
}
aM= *_i32(a,uint32(t))
Fn13802(m,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
p:d=Fn11437(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i64(a,uint32(d))=111669149698
k=int32(*_u8(a,uint32(l1)+26))
if k==0{goto t
}
i= *_i32(a,uint32(l1)+8)
if k&6!=0{goto u
}
if k==1{goto v
}
q=l0+i
aj=int32(*_u8(a,uint32(q)+8))
switch aj{case 0:goto w
default:e=q
case 10:goto x
}
c:r= *_i32(a,uint32(e))
am= *_i32(a,uint32(e)+4)
z= *_i32(a,uint32(e)+8)
*_i32(a,uint32(d)+16)=z
*_i32(a,uint32(d)+12)=am
*_i32(a,uint32(d)+8)=r
if z&65280!=0{goto y
}
z:ao=int32(*_u8(a,uint32(l1)+26))
if ao&6==0{goto f
}
ap= *_i32(a,uint32(l1)+8)
s=l0+ap
aq=int32(*_u8(a,uint32(s)+9))
if aq==0{goto f
}
A= *_i32(a,uint32(s))
ar= *_i32(a,uint32(A))
B=ar-1
*_i32(a,uint32(A))=B
if B!=0{goto f
}
as= *_i32(a,uint32(s))
Fn13802(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
f:C=0
*_i32(a,uint32(d)+24)=C
*_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=d
au=int32(*_u8(a,uint32(b)+9))
if au==C{goto g
}
f= *_i32(a,uint32(b))
av= *_i32(a,uint32(f))
D=av-1
*_i32(a,uint32(f))=D
if D==0{goto A
}
E= *_i32(a,uint32(f)+4)
if E==26{goto B
}
G=f
H=E
C:if H&-1008!=0{goto g
}
Fn13207(m,G)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
g: *_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=d
goto b
t:aX= *_i64(a,uint32(c))
ag= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+16)=ag
*_i64(a,uint32(d)+8)=aX
goto f
u:if k==2{goto D
}
p=l0+i
ah=int32(*_u8(a,uint32(p)+8))
if ah!=10{e=p
goto c
}
ai= *_i32(a,uint32(p))
e=ai+8
goto c
D:e=l0+i
goto c
v:e=i
goto c
x:al= *_i32(a,uint32(q))
e=al+8
goto c
w:Fn12090(m,i,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
e=28089048
goto c
y:an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto z
A:Fn13802(m,f)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto g
B:ax=int32(*_u8(a,uint32(f)+17))
if ax&2==0{goto g
}
F= *_i32(a,uint32(f)+8)
ay= *_i32(a,uint32(F)+4)
G=F
H=ay
goto C
q:Fn13802(m,g)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto e
r:aE=int32(*_u8(a,uint32(g)+17))
if aE&2==0{goto e
}
L= *_i32(a,uint32(g)+8)
aF= *_i32(a,uint32(L)+4)
N=L
O=aF
goto s
m:Fn13802(m,h)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto d
n:aR=int32(*_u8(a,uint32(h)+17))
if aR&2==0{goto d
}
T= *_i32(a,uint32(h)+8)
aS= *_i32(a,uint32(T)+4)
U=T
V=aS
goto o
}
func Fn13646(m*base.Module,l0 int32){a:=m.M
var K,L,N,b,t,O,P,Q,R,S,T,u,U,k,V,l int32
var W,X,v,n,Y,o,e,d,Z,w,aa,p,ab,x,y,z int32
var A,ac,ad,f,c,ae,B,af,ag,ah,C,ai,aj,ak,al,am int32
var D,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,g,E int32
var aA,aB,q,r,aC,F,aD,aE int32
var aF,h,i,G,H,j,I,J,aG,aH int64
var s float64
_=ac
K=m.G0
L=m.G4
if K-L<65536{goto d
}
N=m.G0
b=N-1120
m.G0=b
c:t=int32(*_u8(a,uint32(l0)+8))
if t!=10{goto e
}
g= *_i32(a,uint32(l0))
E= *_i32(a,uint32(g))
if E==1{goto f
}
*_i32(a,uint32(g))=E-1
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q)+8)
aC= *_i32(a,uint32(q)+12)
F= *_i32(a,uint32(q)+16)
*_i32(a,uint32(l0)+8)=F
*_i32(a,uint32(l0)+4)=aC
*_i32(a,uint32(l0))=r
if F&65280==0{goto c
}
aD= *_i32(a,uint32(r))
*_i32(a,uint32(r))=aD+1
goto c
d:base.Wasm_trap_unreachable()
for{}
b:m.G0=b+1120
return
g: *_i32(a,uint32(l0)+8)=6
aE= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(l0))=aE
goto b
e:switch t-3{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto b
case 4:goto k
case 5:case 6:goto l
default:goto g
}
D= *_i32(a,uint32(l0))
an= *_i32(a,uint32(D)+20)
ao= *_i32(a,uint32(an)+72)
ap=m.T0[ao].(func(*base.Module,int32,int32,int32)int32)(m,D,b+32,6)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{goto m
}
at= *(*int32)(unsafe.Add(a,_consts[1]))
if at==0{goto n
}
o:Fn13803(m,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(l0))=az
*_i32(a,uint32(l0)+8)=6
goto b
k:Fn13870(m,2,8740037,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn13803(m,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *(*int32)(unsafe.Add(a,_consts[28]))
am= *_i32(a,uint32(al)+208)
*_i32(a,uint32(l0)+8)=6
*_i32(a,uint32(l0))=am
goto b
j:s= *_f64(a,uint32(l0))
y=1
z= *(*int32)(unsafe.Add(a,_consts[29]))
if uint32(z)<=uint32(y){goto p
}
A=z
q:ac=Fn13800(m,s,A,46,69,b+32)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f=Fn37997(m,b+32)
a=m.M
c=Fn11462(m,(f+28)&-8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
B=c+20
if f!=0{goto r
}
s:af=0
*_u8(a,uint32(f+B))=uint8(af)
if base.F64_ne(s,s)!=0{goto t
}
C=534
u: *_i32(a,uint32(c)+4)=C
Fn13803(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=c
goto b
i:h= *_i64(a,uint32(l0))
if uint64(h)<=9{goto v
}
u=b+52
if h<0{goto w
}
X=0
*_u8(a,uint32(b)+52)=uint8(X)
v=u
j=h
x:n=v-1
I=10
J=base.I64_div_u_s(j,I)
Y=base.I32_wrap_i64(j-J*I)|48
*_u8(a,uint32(n))=uint8(Y)
if 9<uint64(j){v=n
j=J
goto x
}
o=n
y:e=u-o
d=Fn11462(m,(e+28)&-8)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(d)+16)=e
*_i64(a,uint32(d)+8)=0
*_i32(a,uint32(d))=1
w=d+20
if e!=0{goto z
}
A: *_i32(a,uint32(d)+4)=534
aa=0
*_u8(a,uint32(e+w))=uint8(aa)
p=d
B: *_i32(a,uint32(l0))=p
ab= *_i32(a,uint32(p)+4)
if ab&64!=0{goto C
}
x=262
D: *_i32(a,uint32(l0)+8)=x
goto b
l:P= *_i32(a,uint32(l0))
aF= *_i64(a,uint32(P)+8)
*_i64(a,uint32(b))=aF
Q=Fn13852(m,0,9011088,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn13803(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=Q
goto b
h:O= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(l0)+8)=6
*_i32(a,uint32(l0))=O
goto b
a:return
v:T= *_i32(a,uint32(base.I32_wrap_i64(h)<<2)+uint32(_consts[31]))
p=T
goto B
w:U=0
*_u8(a,uint32(b)+52)=uint8(U)
k=b+51
i=0-h
E:G=10
H=base.I64_div_u_s(i,G)
V=base.I32_wrap_i64(i-H*G)|48
*_u8(a,uint32(k))=uint8(V)
l=k-1
if 9<uint64(i){k=l
i=H
goto E
}
W=45
*_u8(a,uint32(l))=uint8(W)
o=l
goto y
z:base.MemoryCopy(m,w,o,e)
goto A
C:x=6
goto D
p:A=y
goto q
r:base.MemoryCopy(m,B,b+32,f)
goto s
t:Fn13644(m,6)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(c)+4)
C=ah|512
goto u
m:Fn13803(m,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
aG= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l0))=aG
as= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l0)+8)=as
goto b
n:au= *_i32(a,uint32(l0))
av= *_i32(a,uint32(au)+16)
aw= *_i32(a,uint32(av)+4)
*_i32(a,uint32(b)+16)=aw
Fn13876(m,0,8848395,b+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto o
f:aH= *_i64(a,uint32(g)+8)
aA= *_i32(a,uint32(g)+16)
*_i32(a,uint32(l0)+8)=aA
*_i64(a,uint32(l0))=aH
Fn11458(m,g)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto c
goto c
}
func Fn13795(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,x,y,aa,ab,z,A,B,C,ac,ad,D int64
var E,h,F,c,G,H,l,I,n,o,ae,J,i,K,j,p int32
var L,N,af,ag,q,r,ah,O,P,d,e,b,Q,f,R,S int32
var T,k,s,U,V,W,X,ai,t,u,aj,Y,Z,v,g int32
w=0
E= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(l1)+16)
if E<h{g=0
goto a
}
F=1
c=h-F
G=c<<2
H=l0+G
l=20
I= *_i32(a,uint32(H+l))
n=l1+l
o=n+G
ae= *_i32(a,uint32(o))
J=ae+F
i=base.I32_div_u_s(I,J)
K=l0+l
if uint32(I)<uint32(J){e=E
b=c
goto b
}
j=K
p=n
x=w
y=w
f:aa=int64(*_u32(a,uint32(j)))
ab=int64(*_u32(a,uint32(p)))
z=ab*base.I64_extend_i32_u(i)+y
A=aa-(x+z&4294967295)
*_u32(a,uint32(j))=uint32(A)
L=4
B=32
N=p+L
if uint32(N)<=uint32(o){j=j+L
p=N
x=int64(uint64(A)>>(uint(B)%64))&1
y=int64(uint64(z)>>(uint(B)%64))
goto f
}
af= *_i32(a,uint32(H+20))
if af!=0{goto g
}
if h<3{goto h
}
q=c
r=h<<2+16
i:ah= *_i32(a,uint32(l0+r-4))
if ah!=0{d=q
goto c
}
O=q-1
P=r-4
if 24<P{q=O
r=P
goto i
}
d=O
c: *_i32(a,uint32(l0)+16)=d
e=d
b=d
b:Q= *_i32(a,uint32(l1)+16)
if Q==e{goto j
}
if e<Q{g=i
goto a
}
d:k=K
C=0
s=n
k:ac=int64(*_u32(a,uint32(k)))
ad=int64(*_u32(a,uint32(s)))
D=ac-(C+ad)
*_u32(a,uint32(k))=uint32(D)
U=4
V=s+U
if uint32(V)<=uint32(o){k=k+U
C=int64(uint64(D)>>32)&1
s=V
goto k
}
W=i+1
X=b<<2
ai= *_i32(a,uint32(l0+X+20))
if ai!=0{g=W
goto a
}
if b<2{v=b
goto e
}
t=X+20
u=b
l:aj= *_i32(a,uint32(l0+t-4))
if aj!=0{v=u
goto e
}
Y=u-1
Z=t-4
if 24<Z{t=Z
u=Y
goto l
}
v=Y
e: *_i32(a,uint32(l0)+16)=v
g=W
a:return g
g:ag= *_i32(a,uint32(l0)+16)
e=ag
b=c
goto b
h:d=c
goto c
j:f=e<<2+16
m:R= *_i32(a,uint32(l0+f))
S= *_i32(a,uint32(l1+f))
if R!=S{goto n
}
T=4
if 24<f+T{f=f-T
goto m
}
goto d
n:if uint32(S)<=uint32(R){goto d
}
g=i
goto a
}
func Fn14194(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var aW,aX,b,c,G,H,I,aY,J,K,l,L,N,aZ,a0,O int32
var P,Q,r,n,R,a1,S,f,s,t,u,T,e,U,V,W int32
var X,Y,Z,aa,ab,ac,a2,a3,ad,v,o,w,ae,af,a4,ag int32
var a5,a6,a7,a8,ah,a9,ai,x,aj,ak,ba,bb,al,bc,bd,am int32
var an,ao,ap,aq,be,ar,bf,bg,as,bh,at,bi,au,g,av,aw int32
var bj,bk,y,z,ax,ay,az,aA,aB,h,p,bl,bm,bn int32
var aC,bo,aD,aE,aF,aG,i,A,bp,B,C,aH,aI,bq,aJ,aK int64
var br,bs,bt,bu int64
var bv,aL,q,bw,bx,aM,aN,j,D,by,bz,bA,bB,bC,bD,E float64
var aO,aP,F,aQ,k,aR,aS,aT,aU,aV,d float64
aW=m.G0
aX=m.G4
if aW-aX<65536{goto k
}
b=m.G0
c=b+ -64
m.G0=c
G= *_i32(a,uint32(l1))
if G==0{goto l
}
H=G-1
I=H*28
aY= *_i32(a,uint32(l1)+12)
J= *_i32(a,uint32(aY+H<<2))
if J!=0{goto m
}
K=I
n:l=K
o:aC=base.I64_extend_i32_s(l)
if uint64(aC)<=uint64(l2){goto p
}
Fn14153(m,b+-44,b+-60)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
bo=base.I64_div_u_s(aC-1,l2)
O=base.I32_wrap_i64(bo)
if O<=39{goto q
}
ad=1
v=int32(uint32(O+ad)>>(uint(ad)%32))-2
aI=l2*base.I64_extend_i32_u(v)
bq=int64(*_i32(a,uint32(l1)))
if uint64(bq*28)<=uint64(aI){goto r
}
ag=Fn31603(m,l1,base.I32_wrap_i64(aI),b+-44,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if ag==0{goto f
}
if ag!= -2{goto c
}
Fn14149(m,9722699)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
k:base.Wasm_trap_unreachable()
for{}
c:Fn14151(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:m.G0=c- -64
return
e:am=268435455
an=base.I32_wrap_i64(l2)&am
ao=base.I32_wrap_i64(int64(uint64(l2)>>28))&am
if ao!=0{goto s
}
ap=base.B2i32(an!=0)
t:aJ=int64(uint64(l2)>>56)
if aJ==0{goto u
}
aq=3
v:aK=l2-1
w:Fn14186(m,b+-44,l0,aK)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
ar=b+ -44
Fn14154(m,ar,0,l1,ar)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn14202(m,b+-60,l0,aK)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
as=b+ -60
Fn14156(m,as,as,b+-44)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(c)+60)=base.I32_wrap_i64(aJ)
*_i32(a,uint32(c)+56)=ao
*_i32(a,uint32(c)+52)=an
*_i64(a,uint32(c)+40)=3
*_i32(a,uint32(c)+36)=aq
*_i32(a,uint32(c)+48)=b+ -12
at=b+ -60
Fn14154(m,at,0,at,b+-28)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
au=b+ -60
g= *_i32(a,uint32(au))
av= *_i32(a,uint32(l0))
if av<g{goto x
}
if g<av{goto y
}
if 0<g{goto z
}
A:h=0
d:if h!= -1{goto B
}
p=b+ -60
br= *_i64(a,uint32(l0)+8)
bs= *_i64(a,uint32(p)+8)
*_i64(a,uint32(l0)+8)=bs
bt= *_i64(a,uint32(l0))
bu= *_i64(a,uint32(p))
*_i64(a,uint32(l0))=bu
*_i64(a,uint32(p))=bt
*_i64(a,uint32(p)+8)=br
goto w
f:Fn14194(m,l0,b+-44,l2)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
ah=0
*_i32(a,uint32(c)+60)=ah
*_i64(a,uint32(c)+52)=1
*_i32(a,uint32(c)+44)=ah
*_i64(a,uint32(c)+36)=12884901889
*_i32(a,uint32(c)+48)=b+ -12
Fn14156(m,l0,l0,b+-28)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ai= *_i32(a,uint32(l0))
if ai==0{goto C
}
bb=base.I32_div_u_s(v,int32(28))
if uint64(base.I64_extend_i32_s(ai)+base.I64_extend_i32_u(bb)-76695842)<=18446744073632855772{goto c
}
al=Fn31619(m,l0,v,l0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if al==0{goto e
}
if al!= -2{goto c
}
Fn14149(m,9722699)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
D:Fn14149(m,9722699)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l:l=0
goto o
m:K=I-base.I32_clz(J)+32
goto n
p:L=0
*_i32(a,uint32(c)+28)=L
*_i64(a,uint32(c)+20)=1
*_i32(a,uint32(c)+44)=L
*_i64(a,uint32(c)+36)=12884901889
*_i32(a,uint32(c)+48)=b+ -44
N=Fn31601(m,b+-28,l0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if N==0{goto g
}
if N== -2{goto D
}
goto c
a:return
q:P=64
if l<=P{goto E
}
Q=l
F:r=Q+ -64
n=base.I32_div_u_s(r,int32(28))
R= *_i32(a,uint32(l1))
if n<R{goto G
}
aL=math.Float64frombits(uint64(0xfff0000000000000))
H: *_i64(a,uint32(c)+40)=3
q=base.F64_div(base.F64_add(aL,base.F64_convert_i32_u(r)),base.F64_convert_i64_u(l2))
i=base.I64_reinterpret_f64(q)
e=base.I32_wrap_i64(int64(uint64(i)>>52))&2047
if 63<=uint32(e-969){goto I
}
V=e
J:aM= *(*float64)(unsafe.Add(a,_consts[32]))
aN=base.F64_add(q,aM)
j=base.F64_sub(q,base.F64_sub(aN,aM))
D=base.F64_mul(j,j)
by= *(*float64)(unsafe.Add(a,_consts[33]))
bz= *(*float64)(unsafe.Add(a,_consts[34]))
bA= *(*float64)(unsafe.Add(a,_consts[35]))
bB= *(*float64)(unsafe.Add(a,_consts[36]))
bC= *(*float64)(unsafe.Add(a,_consts[37]))
A=base.I64_reinterpret_f64(aN)
W=base.I32_wrap_i64(A)<<4&2032
bD= *_f64(a,uint32(W)+uint32(_consts[38]))
E=base.F64_add(base.F64_mul(base.F64_mul(D,D),base.F64_add(base.F64_mul(j,by),bz)),base.F64_add(base.F64_mul(D,base.F64_add(base.F64_mul(j,bA),bB)),base.F64_add(base.F64_mul(j,bC),bD)))
bp= *_i64(a,uint32(W)+uint32(_consts[39]))
B=bp+A<<45
if V==0{goto K
}
aV=base.F64_reinterpret_i64(B)
d=base.F64_add(base.F64_mul(aV,E),aV)
b:C=base.I64_trunc_sat_f64_u(base.F64_mul(d,float64(1.0000000000009095)))+1
X=268435455
Y=base.I32_wrap_i64(C)&X
*_i32(a,uint32(c)+52)=Y
Z=base.I32_wrap_i64(int64(uint64(C)>>28))&X
*_i32(a,uint32(c)+56)=Z
aH=int64(uint64(C)>>56)
*_u32(a,uint32(c)+60)=uint32(aH)
if Z!=0{goto L
}
aa=base.B2i32(Y!=0)
M:if aH==0{goto N
}
ab=3
O: *_i32(a,uint32(c)+36)=ab
*_i32(a,uint32(c)+48)=b+ -12
ac=Fn31601(m,b+-28,l0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if ac==0{goto e
}
if ac!= -2{goto c
}
Fn14149(m,9722699)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
E:Q=P
goto F
G:a1= *_i32(a,uint32(l1)+12)
S=r-n*28
f=0-S
aD=0
s=a1+n<<2
t=n+1
u=S
P:aE=int64(*_u32(a,uint32(s)))
if f<0{goto Q
}
aF=aE<<(uint(base.I64_extend_i32_u(f))%64)
R:aG=aF|aD
if f<=35{goto S
}
T:bv=Fn37884(m,base.F64_convert_i64_u(aG))
a=m.M
aL=bv
goto H
Q:aF=int64(uint64(aE)>>(uint(base.I64_extend_i32_u(u))%64))
goto R
S:T=28
if t<R{f=f+T
aD=aG
s=s+4
t=t+1
u=u-T
goto P
}
goto T
I:if uint32(e)<969{goto U
}
if uint32(e)<1033{goto h
}
if i== -4503599627370496{goto V
}
if e==2047{goto W
}
if 0<=i{goto X
}
if uint64(i)<13875814752300564480{goto h
}
bx=Fn37870(m,0)
a=m.M
d=bx
goto b
U:d=float64(1)
goto b
h:if uint64(i<<1)<=9302747980287180800{goto Y
}
U=0
Z:V=U
goto J
V:d=float64(0)
goto b
W:d=base.F64_add(q,float64(1))
goto b
X:bw=Fn37871(m,0)
a=m.M
d=bw
goto b
Y:U=e
goto Z
K:if A&2147483648==0{goto aa
}
F=base.F64_reinterpret_i64(B+4602678819172646912)
aQ=base.F64_mul(F,E)
k=base.F64_add(aQ,F)
if base.F64_lt(k,float64(1))!=0{goto ab
}
aT=k
ac:aU=base.F64_mul(aT,float64(2.2250738585072014e-308))
ad:d=aU
goto b
aa:aO=base.F64_reinterpret_i64(B-4503599627370496)
aP=base.F64_add(base.F64_mul(aO,E),aO)
aU=base.F64_add(aP,aP)
goto ad
ab:aR=float64(1)
aS=base.F64_add(k,aR)
aT=base.F64_add(base.F64_add(aS,base.F64_add(base.F64_add(aQ,base.F64_sub(F,k)),base.F64_add(k,base.F64_sub(aR,aS)))),float64(-1))
goto ac
L:aa=2
goto M
N:ab=aa
goto O
r:o=b+ -44
w=0
*_i32(a,uint32(o))=w
*_i32(a,uint32(o)+8)=w
ae= *_i32(a,uint32(o)+4)
if ae<=w{goto i
}
af=ae<<2
if af==0{goto i
}
a4= *_i32(a,uint32(o)+12)
base.MemoryFill(m,a4,int32(0),af)
i:goto f
C:x=0
*_i32(a,uint32(l0))=x
*_i32(a,uint32(l0)+8)=x
aj= *_i32(a,uint32(l0)+4)
if aj<=x{goto j
}
ak=aj<<2
if ak==0{goto j
}
ba= *_i32(a,uint32(l0)+12)
base.MemoryFill(m,ba,int32(0),ak)
j:goto e
s:ap=2
goto t
u:aq=ap
goto v
B:Fn31597(m,b+-44)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn31597(m,b+-60)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto g
x:h=1
goto d
y:h= -1
goto d
z:aw=g<<2-4
bj= *_i32(a,uint32(au)+12)
bk= *_i32(a,uint32(l0)+12)
y=aw+bj
z=bk+aw
ax=g
ae:ay= *_i32(a,uint32(y))
az= *_i32(a,uint32(z))
if uint32(az)<uint32(ay){goto af
}
if uint32(ay)<uint32(az){goto ag
}
aA=4
aB=ax-1
if aB!=0{y=y-aA
z=z-aA
ax=aB
goto ae
}
goto A
af:h=1
goto d
ag:h= -1
goto d
}
func Fn14205(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var a4,a5,c,b,af,ag,ah,a6,ai,aj,j,ak,al,am,A,e int32
var a7,p,a8,a9,ba,bb,bc,an,ao,ap,B,bd,g,aq,k,ar int32
var u,as,at,au,av,aw,ax,q,ay,C,az,aA,D,be,aB,aC int32
var d,aD,l,h,E,F,aE,G,H,aF,v,I,aG,J,K,aH int32
var w,aI,L,aJ,N,O,aK,i,P,bf,aL,bg,bh,bi,x,Q int32
var aM,bj,aN,aO,bk,bl,bm,y,aP,R,aQ,aR,bn,z,bo,bp int32
var bq,br int32
var n,aS,aT,bs,bt,aU,aV,bu,aW,aX,bv,S,aY,bw,aZ,bx int64
var a0,o,f,T,a1,U,by,r,V,W,X,a2,Y,bz,s,Z int64
var aa,ab,a3,ac,bA,t,ad,ae,bB,bC,bD,bE int64
a4=m.G0
a5=m.G4
if a4-a5<65536{goto h
}
c=m.G0
b=c+ -64
m.G0=b
af= *_i32(a,uint32(l1))
if af==0{goto i
}
ag=af-1
ah=ag*28
a6= *_i32(a,uint32(l1)+12)
ai= *_i32(a,uint32(a6+ag<<2))
if ai!=0{goto j
}
aj=ah
k:j=aj
l:ak=4000
if ak<=j{goto m
}
al=j
n:am=200
if j<=am{goto o
}
A=j
p:if 8000<=A{goto q
}
e=A
r:a7= *(*int32)(unsafe.Add(a,_consts[40]))
p=m.T0[a7].(func(*base.Module,int32)int32)(m,e)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn14153(m,c+-44,c+-60)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(l1))
if 0<ba{goto s
}
ao=1
t: *_i64(a,uint32(b)+56)=0
*_i32(a,uint32(b)+52)=ao
ap=0
*_i32(a,uint32(b)+44)=ap
*_i64(a,uint32(b)+36)=12884901889
*_i32(a,uint32(b)+48)=c+ -12
if l2==ap{goto u
}
v:if j<200{goto w
}
B=al*10
x:Fn14156(m,c+-44,l1,c+-28)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
y:if e!=0{goto z
}
A:if base.B2i32(uint32(B)<4)==0{goto B
}
C:bf=int32(*_u8(a,uint32(p)))
if bf==0{goto D
}
E:x=1
Q=2
F:aM=0
bj=int32(*_u8(a,uint32(x+p)))
if bj==aM{goto G
}
y=aM
H:aP=x+1
if uint32(e)<=uint32(aP){R=y
goto f
}
if y==0{x=aP
Q=Q+2
goto F
}
R=y
f: *_i64(a,uint32(b)+56)=0
*_i32(a,uint32(b)+52)=e<<1
aQ=0
*_i32(a,uint32(b)+44)=aQ
*_i64(a,uint32(b)+36)=12884901889
*_i32(a,uint32(b)+48)=c+ -12
if l2==aQ{goto I
}
J:aR=c+ -44
Fn14156(m,aR,aR,c+-28)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if R==0{goto y
}
z=c+ -60
bB= *_i64(a,uint32(l0)+8)
bC= *_i64(a,uint32(z)+8)
*_i64(a,uint32(l0)+8)=bC
bD= *_i64(a,uint32(l0))
bE= *_i64(a,uint32(z))
*_i64(a,uint32(l0))=bE
*_i64(a,uint32(z))=bD
*_i64(a,uint32(z)+8)=bB
Fn31597(m,c+-44)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn31597(m,c+-60)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *(*int32)(unsafe.Add(a,_consts[41]))
m.T0[bq].(func(*base.Module,int32,int32))(m,p,e)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
m.G0=b- -64
return
h:base.Wasm_trap_unreachable()
for{}
i:j=0
goto l
j:aj=ah-base.I32_clz(ai)+32
goto k
m:al=ak
goto n
o:A=am
goto p
q:e=8000
goto r
a:return
s:bb= *_i32(a,uint32(l1)+12)
bc= *_i32(a,uint32(bb))
an=1
ao=bc&an+an
goto t
u: *_i32(a,uint32(b)+44)=1
goto v
w:B=400
goto x
z:base.MemoryFill(m,p,int32(0),e)
goto A
B:g= *_i32(a,uint32(b)+20)
aq= *_i32(a,uint32(b)+32)
k=3
K:ar=0
if g<=ar{goto L
}
n=base.I64_extend_i32_u(k)
aS=0
if g!=1{goto M
}
aY=aS
ax=g
N:bw=int64(*_u32(a,uint32(aq+ax<<2-4)))
aZ=bw|aY<<28
bx=base.I64_div_u_s(aZ,n)
a0=aZ-bx&4294967295*n
O:q=base.I32_wrap_i64(a0)
P:if q!=0{goto Q
}
ay=q
R:if l2!=0{goto S
}
C=q
T:az=1
aA=int32(uint32((ar-C&az)&k+C)>>(uint(az)%32))
if uint32(aA)<uint32(e){goto U
}
V:aC=k
W:d=aC+1
if uint32(d)<2{goto c
}
aD=1
if base.B2i32(d&aD==0)&base.B2i32(d!=2)!=0{goto c
}
if d==2{i=aD
goto b
}
l=d-1
o=base.I64_extend_i32_u(l)
f=base.I64_extend_i32_u(d)
h=base.I32_ctz(l)
E=int32(uint32(l)>>(uint(h)%32))
T=1
F=E
a1=2
X:U=base.I64_rem_u_s(a1,f)
if F&1!=0{goto Y
}
r=T
Z:aE=int32(uint32(F)>>1)
if aE!=0{T=r
F=aE
a1=U*U
goto X
}
G=base.B2i32(l==base.I32_wrap_i64(r))|base.B2i32(r==1)
if uint32(h)<2{v=G
goto d
}
if G!=0{v=G
goto d
}
V=r
H=2
aa:W=base.I64_rem_u_s(V*V,f)
aF=base.B2i32(W==o)
if uint32(h)<=uint32(H){v=aF
goto d
}
if W!=o{V=W
H=H+1
goto aa
}
v=aF
d:if v==0{goto c
}
if d==7{goto ab
}
X=1
I=E
a2=7
ac:Y=base.I64_rem_u_s(a2,f)
if I&1!=0{goto ad
}
s=X
ae:aG=int32(uint32(I)>>1)
if aG!=0{X=s
I=aG
a2=Y*Y
goto ac
}
J=base.B2i32(l==base.I32_wrap_i64(s))|base.B2i32(s==1)
if uint32(h)<2{w=J
goto e
}
if J!=0{w=J
goto e
}
Z=s
K=2
af:aa=base.I64_rem_u_s(Z*Z,f)
aH=base.B2i32(aa==o)
if uint32(h)<=uint32(K){w=aH
goto e
}
if aa!=o{Z=aa
K=K+1
goto af
}
w=aH
e:aI=0
if w==aI{i=aI
goto b
}
if d==61{goto ag
}
ab=1
a3=61
L=E
ah:ac=base.I64_rem_u_s(a3,f)
if L&1!=0{goto ai
}
t=ab
aj:aJ=int32(uint32(L)>>1)
if aJ!=0{ab=t
a3=ac*ac
L=aJ
goto ah
}
N=base.B2i32(l==base.I32_wrap_i64(t))|base.B2i32(t==1)
if uint32(h)<2{i=N
goto b
}
if N!=0{i=N
goto b
}
O=2
ad=t
ak:ae=base.I64_rem_u_s(ad*ad,f)
aK=base.B2i32(ae==o)
if uint32(h)<=uint32(O){i=aK
goto b
}
if ae!=o{O=O+1
ad=ae
goto ak
}
i=aK
b:P=i
g:if P==0{aC=d
goto W
}
if uint32(d)<uint32(B){k=d
goto K
}
goto C
L:q=0
goto P
M:u=aq+g<<2-8
aT=aS
as=g
at=g&2147483646
al:bs=int64(*_u32(a,uint32(u)))
bt=int64(*_u32(a,uint32(u+4)))
aU=28
aV=bt|aT<<(uint(aU)%64)
bu=base.I64_div_u_s(aV,n)
aW=4294967295
aX=bs|(aV-bu&aW*n)<<(uint(aU)%64)
bv=base.I64_div_u_s(aX,n)
S=aX-bv&aW*n
au=2
av=as-au
aw=at-au
if aw!=0{u=u-8
aT=S
as=av
at=aw
goto al
}
if g&1==0{a0=S
goto O
}
aY=S
ax=av
goto N
Q:ay=k-q
goto R
S:C=ay
goto T
U:D=aA
am:be=1
*_u8(a,uint32(D+p))=uint8(be)
aB=D+k
if uint32(aB)<uint32(e){D=aB
goto am
}
goto V
c:i=0
goto b
Y:by=base.I64_rem_u_s(T*U,f)
r=by
goto Z
ab:P=1
goto g
ad:bz=base.I64_rem_u_s(X*Y,f)
s=bz
goto ae
ag:P=1
goto g
ai:bA=base.I64_rem_u_s(ab*ac,f)
t=bA
goto aj
D:aL=0
*_i32(a,uint32(b)+60)=aL
*_i64(a,uint32(b)+52)=0
*_i32(a,uint32(b)+44)=aL
*_i64(a,uint32(b)+36)=12884901888
*_i32(a,uint32(b)+48)=c+ -12
Fn14156(m,c+-60,c+-44,b+36)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=Fn14197(m,c+-60)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh!=0{R=1
goto f
}
goto E
G: *_i32(a,uint32(b)+60)=0
*_i32(a,uint32(b)+52)=Q
*_i64(a,uint32(b)+40)=3
aN=int32(uint32(x)>>27)
*_i32(a,uint32(b)+56)=aN
if aN!=0{goto an
}
aO=1
ao: *_i32(a,uint32(b)+36)=aO
*_i32(a,uint32(b)+48)=c+ -12
if l2==0{goto ap
}
aq:Fn14156(m,c+-60,c+-44,c+-28)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=Fn14197(m,c+-60)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
y=bl
goto H
an:aO=2
goto ao
ap: *_i32(a,uint32(b)+44)=1
goto aq
I: *_i32(a,uint32(b)+44)=1
goto J
}
func Fn14485(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var S,aN,f,F,d,T,aO,U,aP,V,u,j,G,W,aQ,X int32
var Y,i,H,Z,aR,I,J,aa,h,aS,aT,ab,aU,v,ac,aV int32
var k,aW,ad,ae,w,af,ag,ah,ai,x,K,aj,ak,al,l,e int32
var y,aX,aY,am,an,ao,aZ,a0,a1,a2,ap,aq,ar,a3,a4,a5 int32
var L,b,a6,a7,a8,a9,ba,bb,bc,bd,as,be,n,z,at,bf int32
var o,bg,au,av,A,N,aw,ax,ay,az,O,B,bh,bi,bj,p int32
var P,aA,aB,aC,aD,aE,aF,Q,q,g,C,r,aG,bk,D,bl int32
var aH,aI,s,t,aJ,bm,aK,E,R,bn,bo,aL,bp,bq,br,bs int32
var c,aM int32
_=bl
S=0
aN=m.G0
f=aN-16
m.G0=f
F= *_i32(a,uint32(l3)+40)
d= *_i32(a,uint32(l3)+36)
*_i32(a,uint32(f)+12)=S
T=l1&18
if T==S{l=d
e=F
goto e
}
aO= *_i32(a,uint32(l0)+68)
U= -1
if l3==0{goto o
}
aP= *_i32(a,uint32(l3)+44)
V=base.B2i32(aP==4)
p:if V==0{h=U
goto f
}
u= *_i32(a,uint32(l3)+40)
j= *_i32(a,uint32(l3)+36)
if uint32(u)<=uint32(j){h=U
goto f
}
G= *_i32(a,uint32(aO)+84)
W=u-1
if uint32(W)<=uint32(j){goto q
}
Y=1
i=u
r:H=int32(*_u8(a,uint32(i+(G-Y))))
Z=H-9
if 23<uint32(Z){I=i
J=H
goto i
}
if int32(1)<<(uint(Z)%32)&8388625==0{I=i
J=H
goto i
}
if uint32(j)<uint32(i-2){i=i-1
goto r
}
aR=int32(*_u8(a,uint32(j+G)))
I=j+Y
J=aR
i:if J&255!=10{goto s
}
aa=u-I
t:h=aa
f:aS= *_i32(a,uint32(l0)+68)
if l3==0{goto u
}
aT= *_i32(a,uint32(l3)+44)
ab=base.B2i32(aT==4)
v:if ab==0{goto w
}
x:v= *_i32(a,uint32(l3)+40)
if uint32(v)<=uint32(d){goto c
}
ac= *_i32(a,uint32(l3)+36)
if uint32(v)<=uint32(ac){goto c
}
if uint32(d)<uint32(ac){goto c
}
aV= *_i32(a,uint32(aS)+84)
k=d
y:aW=int32(*_u8(a,uint32(k+aV)))
ad=aW-9
if 23<uint32(ad){w=k
goto j
}
if int32(1)<<(uint(ad)%32)&8388625==0{w=k
goto j
}
ae=k+1
if v!=ae{k=ae
goto y
}
w=v
j:if uint32(d)<uint32(w){goto z
}
c:af=0
if af<h{goto A
}
ag=af
B:l=d
e=F-ag
e:if uint32(l)<uint32(e){goto C
}
D:m.G0=f+16
return
o:V=0
goto p
q:aQ=int32(*_u8(a,uint32(W+G)))
if aQ!=10{goto E
}
X=0
F:h=X
goto f
E:X= -1
goto F
s:aa= -1
goto t
z:ah=0
if ah<h{goto G
}
ai=ah
H:x=F-ai
K=w-d
if K<=0{l=d
e=x
goto e
}
if uint32(K)<uint32(l2){goto I
}
aj=l2
J:ak=aj+d
if uint32(ak)<uint32(x){goto K
}
al=x
L:l=al
e=x
goto e
u:ab=0
goto v
w:aU= *_i32(a,uint32(l3)+44)
if(aU-10)&-3!=0{goto c
}
goto x
A:ag=h
goto B
G:ai=h
goto H
I:aj=K
goto J
K:al=ak
goto L
C:y=l
M:aX= *_i32(a,uint32(l0)+444)
aY= *_i32(a,uint32(l0)+uint32(_consts[42]))
am= *_i32(a,uint32(l0)+uint32(_consts[43]))
an=0
if an<am{goto N
}
ao=an
O:if uint32(aY+ao)<uint32(aX){goto k
}
Fn14483(m,l0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
a0= *_i32(a,uint32(l0)+uint32(_consts[43]))
if 0<=a0{goto k
}
*_i32(a,uint32(l0)+uint32(_consts[43]))=l2
k:a1= *_i32(a,uint32(l0)+68)
a2= *_i32(a,uint32(a1)+84)
ap=a2+y
aq=int32(*_i8(a,uint32(ap)))
ar=aq&255
*_i32(a,uint32(f)+12)=ar
if aq<0{goto P
}
L=ar
b=y
Q:if L!=38{goto R
}
az= *_i32(a,uint32(l0)+128)
O= *_i32(a,uint32(l0)+68)
B= *_i32(a,uint32(O)+36)
bh= *_i32(a,uint32(l0)+472)
if bh!=0{goto l
}
bi= *_i32(a,uint32(O)+28)
if bi!=0{goto l
}
p=0
S:P=0
aA=base.B2i32(B&8188!=P)|base.B2i32(uint32(az-3)<2)
if aA!=0{goto T
}
aB=base.B2i32(az&-3==P)
U:if B==0{goto V
}
if base.B2i32(B!=393216)|p!=0{goto W
}
aK=131072
X:E=aK
g:if E!=131072{goto d
}
R=b+1
if R==e{goto m
}
if uint32(e)<=uint32(R){goto d
}
bn= *_i32(a,uint32(l0)+68)
bo= *_i32(a,uint32(bn)+84)
aL=int32(*_u8(a,uint32(bo+R)))
if uint32(aL-9)<5{goto m
}
if aL!=32{goto d
}
m:bp= *_i32(a,uint32(f)+12)
Fn14500(m,l0,bp,l1|16)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
c=b
a:aM=c+1
if uint32(aM)<uint32(e){y=aM
goto M
}
goto D
N:ao=am
goto O
b:return
P:a3=Fn14453(m,ap,f+12)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
a5= *_i32(a,uint32(f)+12)
L=a5
b=a3+y
goto Q
d:br= *_i32(a,uint32(f)+12)
Fn14500(m,l0,br,l1)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
c=b
goto a
R:if L!=10{goto d
}
a6= *_i32(a,uint32(l0)+uint32(_consts[42]))
if a6!=0{goto Y
}
Z:a8= *_i32(a,uint32(l0)+uint32(_consts[44]))
Fn14471(m,10,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
ba= *_i32(a,uint32(l0)+uint32(_consts[45]))
*_i32(a,uint32(l0)+uint32(_consts[45]))=ba+1
bb= *_i32(a,uint32(l0)+uint32(_consts[43]))
if l2!=bb{goto aa
}
ab:if T==0{c=b
goto a
}
bc= *_i32(a,uint32(l0)+68)
if l3==0{goto ac
}
bd= *_i32(a,uint32(l3)+44)
as=base.B2i32(bd==4)
ad:if as==0{goto ae
}
af:n=b+1
z= *_i32(a,uint32(l3)+40)
if uint32(z)<=uint32(n){c=b
goto a
}
at= *_i32(a,uint32(l3)+36)
if uint32(z)<=uint32(at){c=b
goto a
}
if uint32(n)<uint32(at){c=b
goto a
}
bf= *_i32(a,uint32(bc)+84)
o=n
ag:bg=int32(*_u8(a,uint32(o+bf)))
au=bg-9
if 23<uint32(au){A=o
goto n
}
if int32(1)<<(uint(au)%32)&8388625==0{A=o
goto n
}
av=o+1
if z!=av{o=av
goto ag
}
A=z
n:if uint32(A)<=uint32(n){c=b
goto a
}
N=A-n
if N<=0{c=b
goto a
}
if uint32(N)<uint32(l2){goto ah
}
aw=l2
ai:ax=aw+b
if uint32(ax)<uint32(e){goto aj
}
ay=e
ak:c=ay
goto a
Y:Fn14482(m,l0)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
goto Z
aa: *_i32(a,uint32(l0)+uint32(_consts[43]))=l2
goto ab
ac:as=0
goto ad
ae:be= *_i32(a,uint32(l3)+44)
if(be-10)&-3!=0{c=b
goto a
}
goto af
ah:aw=N
goto ai
aj:ay=ax
goto ak
l:bj= *_i32(a,uint32(l0)+204)
p=base.B2i32(bj==0)
goto S
T:aB=P
goto U
V:aC=131072
if p!=0{goto al
}
aD=aC
am:if B!=0{goto an
}
aE=aD
ao:E=aE
goto g
al:aD=262144
goto am
an:aE=aC
goto ao
W:aF= *_i32(a,uint32(O)+32)
if aB&p==0{goto ap
}
if aF&393216==262144{E=262144
goto g
}
ap:Q=0
q=Q
g=Q
C=24027152
r=Q
aq:if int32(1)<<(uint(q)%32)&659455!=0{goto ar
}
aG=0
as:if aG!=0{s=g
t=r
goto h
}
if aA&base.B2i32(uint32(q-17)<4294967285)!=0{s=g
t=r
goto h
}
bk= *_i32(a,uint32(C+4))
if bk&aF==0{s=g
t=r
goto h
}
D= *_i32(a,uint32(C))
bl=base.B2i32(uint32(g-1)<uint32(D))
if uint32(g-1)<uint32(D){goto at
}
aH=q
au:if uint32(g-1)<uint32(D){goto av
}
aI=D
aw:s=aI
t=aH
h:aJ=q+1
if aJ!=19{q=aJ
g=s
C=C+28
r=t
goto aq
}
if s==0{goto ax
}
bm= *_i32(a,uint32(t*28)+uint32(_consts[46]))
aK=bm
goto X
ar:aG=p
goto as
at:aH=r
goto au
av:aI=g
goto aw
ax:E=0
goto g
}
func Fn14760(m*base.Module,l0 int32,l1 int32){a:=m.M
var bh,bi,bj,x,ag,ah,ai,aj,y,ak,al,z,am,an,c,b int32
var j,k,l,n,o,p,ao,A,B,bk,ap,aq,bl,bm,ar,C int32
var as,at,bn,D,au,av,aw,ax,bo,ay,az,bp,bq,br,aA,E int32
var aB,e,aC,g,aD,bs,h,bt,aE,F,aF,G,H,I,aG,J int32
var K,aH,aI,L,aJ,aK,aL,aM,N,aN,aO,O,q,aP,aQ,P int32
var aR,bu,t,aS,aT,bv,d,r,aU,bw,aV,aW,bx,aX,i,by int32
var aY,Q,aZ,R,S,T,a0,U,V,a1,a2,W,a3,a4,a5,a6 int32
var X,a7,a8,Y,a9,u,ba,Z,bb,bz,v,bc,bd,bA,f,s int32
var bB,be,bC,bD,bE,w,aa,ab,ac,ad,ae,af,bf,bF,bg,bG int32
bh=m.G0
bi=m.G4
if bh-bi<65536{goto q
}
bj=m.G0
m.G0=bj-32
x= *_i32(a,uint32(l0)+396)
if x!=0{goto r
}
ag=597
s:ah= *_i32(a,uint32(l0)+68)
ai= *_i32(a,uint32(ah)+40)
aj= *_i32(a,uint32(ah)+36)
if ai!=0{goto t
}
y=aj
u:ak=y&393508
if ak!=0{goto v
}
al=597
w:z=aj&393216
if z!=0{goto x
}
am=al
y:if ak!=0{goto z
}
an=570
A:c=l0
b=l1
j=x
k=z
l=y
n=am
o=an
p=x|base.B2i32(z!=0)
B:if b==0{goto C
}
ao= *_i32(a,uint32(b)+44)
if ao==5{goto D
}
A=base.B2i32(ao==7)
g:if A==0{goto a
}
B= *_i32(a,uint32(b)+28)
if B==0{goto a
}
bk= *_i32(a,uint32(c)+484)
if bk!=0{goto a
}
ap= *_i32(a,uint32(B)+8)
if j==0{goto h
}
if ap&l!=0{goto h
}
aq=0
Fn14607(m,c,aq,b,o,aq)
a=m.M
bl=m.ExcPending
if bl!=0{goto d
}
a:if b==0{goto E
}
aA= *_i32(a,uint32(b)+44)
if aA==5{goto F
}
E=base.B2i32(aA==7)
i:if E==0{w=c
aa=j
ab=k
ac=l
ad=n
ae=o
af=p
goto j
}
aB= *_i32(a,uint32(b)+20)
if aB==0{w=c
aa=j
ab=k
ac=l
ad=n
ae=o
af=p
goto j
}
e=aB
G:aC= *_i32(a,uint32(e))
g=0
if b==g{d=g
goto b
}
if e==0{d=g
goto b
}
aD= *_i32(a,uint32(b)+28)
if aD==0{d=g
goto b
}
bs= *_i32(a,uint32(aD)+8)
if bs&401407==0{d=g
goto b
}
h= *_i32(a,uint32(e)+20)
if h!=0{goto H
}
I:q=1
aP= *_i32(a,uint32(e)+4)
if aP==0{d=q
goto b
}
aQ= *_i32(a,uint32(b)+28)
if aQ==0{d=q
goto b
}
P= *_i32(a,uint32(aQ)+12)
if P==0{d=q
goto b
}
aR= *_i32(a,uint32(P))
if aR==0{d=q
goto b
}
bu= *_i32(a,uint32(aP))
t=P+4
aS=aR
J:if aS!=bu{goto K
}
bv= *_i32(a,uint32(t))
d=base.B2i32(bv&401407==0)
b:if p!=0{goto L
}
if d==0{goto f
}
M:bB= *_i32(a,uint32(c)+424)
if bB==0{goto N
}
be=623
O:Fn14611(m,c,b,e,be)
a=m.M
bC=m.ExcPending
if bC!=0{goto d
}
N:bD= *_i32(a,uint32(c)+140)
if bD==0{goto f
}
Fn14722(m,c,b,e)
a=m.M
bE=m.ExcPending
if bE!=0{goto d
}
f:if aC!=0{e=aC
goto G
}
w=c
aa=j
ab=k
ac=l
ad=n
ae=o
af=p
j:bf= *_i32(a,uint32(b)+12)
if bf!=0{goto P
}
k:bg= *_i32(a,uint32(b)+8)
if bg!=0{c=w
b=bg
j=aa
k=ab
l=ac
n=ad
o=ae
p=af
goto B
}
bG=m.G0
m.G0=bG+32
return
q:base.Wasm_trap_unreachable()
for{}
r:ag=596
goto s
t:y=ai
goto u
v:al=596
goto w
x:am=ag
goto y
z:an=569
goto A
C:A=0
goto g
D:A=1
goto g
h:if ap&57344==0{goto a
}
bm= *_i32(a,uint32(c)+264)
if bm!=0{goto Q
}
R:C= *_i32(a,uint32(b)+32)
if C!=0{goto S
}
av=0
T:if av!=0{goto U
}
aw=0
V:if aw==0{goto W
}
X:ay= *_i32(a,uint32(b)+28)
if ay==0{goto a
}
az= *_i32(a,uint32(ay))
switch az-59{case 0:goto Y
case 1,2,3,4,5,6,7,8,9,10:goto a
case 11:goto Z
default:}
if az!=99{goto a
}
bq= *_i32(a,uint32(c)+uint32(_consts[47]))
*_i32(a,uint32(c)+uint32(_consts[47]))=bq|1
goto a
d:return
Q:ar= *_i32(a,uint32(B))
if ar==70{goto a
}
if ar==120{goto a
}
goto R
S:as=45
at=Fn37989(m,C,as)
a=m.M
bn=int32(*_u8(a,uint32(at)))
if bn==as{goto aa
}
D=0
ab:au=0
av=base.B2i32(D!=au)&base.B2i32(au<D-C)
goto T
aa:D=at
goto ab
U:aw=k
goto V
W:ax=0
Fn14607(m,c,ax,b,624,ax)
a=m.M
bo=m.ExcPending
if bo!=0{goto d
}
goto X
Z:br= *_i32(a,uint32(c)+uint32(_consts[47]))
*_i32(a,uint32(c)+uint32(_consts[47]))=br|4
goto a
Y:bp= *_i32(a,uint32(c)+uint32(_consts[47]))
*_i32(a,uint32(c)+uint32(_consts[47]))=bp|2
goto a
E:E=0
goto i
F:E=1
goto i
H:bt=9510238
aE=5
if h==0{goto ac
}
F=int32(*_u8(a,uint32(h)))
aF=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
if F==aF{goto ad
}
aJ=aE
aK=aF
aL=F
ae:if aJ==0{goto af
}
if base.I32_extend8_s(aK)<base.I32_extend8_s(aL){goto ag
}
aM= -1
ah:N=aM
l:O=N
m:if O==0{d=g
goto b
}
goto I
ac:if h!=0{goto ai
}
aN= -1
aj:if h!=bt{goto ak
}
aO=0
al:O=aO
goto m
ad:G=h+1
H=9510239
I=aE
aG=F
am:J=0
if aG==J{N=J
goto l
}
if I==0{N=J
goto l
}
K=1
aH=I-K
aI=int32(*_u8(a,uint32(H)))
L=int32(*_u8(a,uint32(G)))
if aI==L{G=G+K
H=H+K
I=aH
aG=L
goto am
}
aJ=aH
aK=aI
aL=L
goto ae
af:O=0
goto m
ag:aM=1
goto ah
ai:aN=1
goto aj
ak:aO=aN
goto al
K:aT= *_i32(a,uint32(t+4))
if aT!=0{t=t+8
aS=aT
goto J
}
d=q
goto b
L:r=0
if b==r{s=r
goto e
}
if e==0{s=r
goto e
}
aU= *_i32(a,uint32(b)+28)
if aU==0{s=r
goto e
}
bw= *_i32(a,uint32(aU)+8)
if bw&401407==0{s=r
goto e
}
aV= *_i32(a,uint32(c)+68)
aW= *_i32(a,uint32(aV)+40)
if aW==0{goto an
}
aX=aW
ao:i= *_i32(a,uint32(e)+20)
if i==0{goto n
}
by=9510238
aY=5
if i==0{goto ap
}
Q=int32(*_u8(a,uint32(i)))
aZ=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
if Q==aZ{goto aq
}
a3=aY
a4=aZ
a5=Q
ar:if a3==0{goto as
}
if base.I32_extend8_s(a4)<base.I32_extend8_s(a5){goto at
}
a6= -1
au:X=a6
o:Y=X
p:if Y!=0{goto n
}
f=393216
c:s=base.B2i32(f&aX==0)
e:if d!=0{goto M
}
if s!=0{be=n
goto O
}
goto f
an:bx= *_i32(a,uint32(aV)+36)
aX=bx
goto ao
n:a9= *_i32(a,uint32(e)+4)
if a9==0{goto av
}
u=57344
ba= *_i32(a,uint32(b)+28)
if ba==0{f=u
goto c
}
Z= *_i32(a,uint32(ba)+12)
if Z==0{f=u
goto c
}
bb= *_i32(a,uint32(Z))
if bb==0{f=u
goto c
}
bz= *_i32(a,uint32(a9))
v=Z+4
bc=bb
aw:if bc!=bz{goto ax
}
bA= *_i32(a,uint32(v))
f=bA
goto c
ap:if i!=0{goto ay
}
a7= -1
az:if i!=by{goto aA
}
a8=0
aB:Y=a8
goto p
aq:R=i+1
S=9510239
T=aY
a0=Q
aC:U=0
if a0==U{X=U
goto o
}
if T==0{X=U
goto o
}
V=1
a1=T-V
a2=int32(*_u8(a,uint32(S)))
W=int32(*_u8(a,uint32(R)))
if a2==W{R=R+V
S=S+V
T=a1
a0=W
goto aC
}
a3=a1
a4=a2
a5=W
goto ar
as:Y=0
goto p
at:a6=1
goto au
ay:a7=1
goto az
aA:a8=a7
goto aB
av:f=0
goto c
ax:bd= *_i32(a,uint32(v+4))
if bd!=0{v=v+8
bc=bd
goto aw
}
f=u
goto c
P:Fn14760(m,w,bf)
a=m.M
bF=m.ExcPending
if bF!=0{goto d
}
goto k
goto k
}
func Fn14857(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Y,L,w,b,bc,Z,aa,bd,N,be,ab,bf,ac,d,ad,C int32
var ae,bg,af,g,ag,ah,bh,ai,aj,ak,al,am,an,ao,ap,aq int32
var ar,h,i,D,O,as,bi,bj,at,au,E,av,P,aw,ax,ay int32
var j,x,bk,bl,az,k,Q,bm,bn,aA,l,n,F,aB,e,o int32
var bo,bp,aC,aD,G,R,aE,S,bq,aF,aG,aH,aI,br,c,bs int32
var y,T,H,U,bt,z,aJ,I,aK,aL,aM,p,aN,aO,aP,aQ int32
var aR,A,q,bu,bv,aS,V,r,bw,bx,aT,f,J,aU,aV,aW int32
var aX,aY,s,aZ,a0,a1,a2,a3,B,t,by,bz,a4,W,u,bA int32
var bB,a5,X,a6,K,v,a7,a8,a9 int32
var ba,bC,bD,bb int64
Y= *_i32(a,uint32(l0)+188)
L= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(l0)+4)
b=l1-w
bc= *_i32(a,uint32(l0)+184)
Z=int32(1)<<(uint(bc)%32)
if uint32(Z)<uint32(b-L){goto m
}
aa=L
n:bd= *_i32(a,uint32(l0)+24)
if bd!=0{goto o
}
N=aa
p:be= *_i32(a,uint32(l0)+196)
ab= *_i32(a,uint32(l0)+12)
bf= *_i32(a,uint32(l0)+192)
ba=base.I64_extend_i32_u(64-bf)
ac= *_i32(a,uint32(l0)+92)
d= *_i32(a,uint32(l0)+180)
ad= *_i32(a,uint32(l0)+100)
C= *_i32(a,uint32(l0)+28)
if uint32(b)<=uint32(C){goto d
}
ae= -1
bg= *_i32(a,uint32(l0)+220)
if uint32(b)<uint32(C){goto q
}
af=b
r:g=C
s:ag=2
bC= *_i64(a,uint32(g+w))
ah=ac+base.I32_wrap_i64(int64(uint64(bC*-3523014627271114752)>>(uint(ba)%64)))<<(uint(ag)%32)
bh= *_i32(a,uint32(ah))
*_i32(a,uint32(ad+g&int32(int64(ae<<(uint(Y)%32))^int64(ae))<<(uint(ag)%32)))=bh
*_i32(a,uint32(ah))=g
if bg!=0{goto d
}
if g!=af-1{g=g+1
goto s
}
d:ai=int32(1)<<(uint(be)%32)
*_i32(a,uint32(l0)+28)=b
aj=3
bD= *_i64(a,uint32(l1))
bb=bD* -3523014627271114752
ak= *_i32(a,uint32(ac+base.I32_wrap_i64(int64(uint64(bb)>>(uint(ba)%64)))<<2))
if uint32(ak)<uint32(N){e=aj
o=ai
goto a
}
al=int32(1)<<(uint(Y)%32)
am=b-al
if uint32(am)<=uint32(b){goto t
}
an=0
u:ao=1
ap=4
aq=3
ar=l2-aq
h=aj
i=ak
D=ai
v:O=i+w
as=3
bi= *_i32(a,uint32(O+h-as))
bj= *_i32(a,uint32(l1+h-as))
if bi!=bj{n=h
goto b
}
if uint32(ar)<=uint32(l1){goto w
}
at= *_i32(a,uint32(O))
au= *_i32(a,uint32(l1))
if at==au{goto x
}
l=int32(uint32(base.I32_ctz(at^au))>>3)
e:if uint32(l)<=uint32(h){n=h
goto b
}
*_i32(a,uint32(l3))=b+aq-i
if l1+l!=l2{n=l
goto b
}
e=l
o=D
a:if o==0{goto y
}
bo= *_i32(a,uint32(d)+92)
bp= *_i32(a,uint32(d)+192)
aC= *_i32(a,uint32(bo+base.I32_wrap_i64(int64(uint64(bb)>>(uint(base.I64_extend_i32_u(64-bp))%64)))<<2))
aD= *_i32(a,uint32(d)+12)
if uint32(aC)<uint32(aD){goto z
}
G=w+ab
R= *_i32(a,uint32(d))
aE= *_i32(a,uint32(d)+4)
S=R-aE
bq= *_i32(a,uint32(d)+188)
aF=int32(1)<<(uint(bq)%32)
aG=S-aF
if uint32(aG)<=uint32(S){goto A
}
aH=0
B:aI=1
br= *_i32(a,uint32(d)+100)
c=l1+4
bs= *_i32(a,uint32(l1))
y=aC
T=o-aI
H=e
C:U=y+aE
bt= *_i32(a,uint32(U))
if bt!=bs{v=H
goto f
}
z=U+4
aJ=c+(R-z)
if uint32(aJ)<uint32(l2){goto D
}
I=l2
E:aK=I-3
if uint32(c)<uint32(aK){goto F
}
A=z
q=c
G:if uint32(I-1)<=uint32(q){V=A
r=q
goto g
}
bu=int32(*_u16(a,uint32(A)))
bv=int32(*_u16(a,uint32(q)))
if bu!=bv{V=A
r=q
goto g
}
aS=2
V=A+aS
r=q+aS
g:if uint32(r)<uint32(I){goto H
}
aT=r
I:f=aT-c
h:if R==f+z{goto J
}
a6=f
K:K=a6+4
if uint32(K)<=uint32(H){v=H
goto f
}
*_i32(a,uint32(l3))=S+b+3-(y+ab)
if l1+K==l2{a8=K
goto L
}
v=K
f:if uint32(y)<=uint32(aH){goto M
}
if T==0{goto N
}
a7= *_i32(a,uint32(br+(aF-aI)&y<<2))
if uint32(aD)<=uint32(a7){y=a7
T=T-1
H=v
goto C
}
a8=v
L:return a8
m:aa=b-Z
goto n
o:N=L
goto p
q:af=C
goto r
t:an=am
goto u
O:e=n
o=F
goto a
b:if uint32(i)<=uint32(an){e=n
o=D
goto a
}
F=D-1
if F==0{e=n
o=F
goto a
}
aB= *_i32(a,uint32(ad+i&(al-ao)<<2))
if uint32(N)<=uint32(aB){h=n
i=aB
D=F
goto v
}
goto O
i:if uint32(l2-ao)<=uint32(j){k=j
Q=x
goto j
}
bk=int32(*_u16(a,uint32(x)))
bl=int32(*_u16(a,uint32(j)))
if bk!=bl{k=j
Q=x
goto j
}
az=2
k=j+az
Q=x+az
j:if uint32(k)<uint32(l2){goto P
}
aA=k
Q:l=aA-l1
goto e
w:j=l1
x=O
goto i
x:E=0
R:av=i+(w+ap)+E
P=E+(l1+ap)
if uint32(ar)<=uint32(P){j=P
x=av
goto i
}
aw=E+4
ax= *_i32(a,uint32(av))
ay= *_i32(a,uint32(P))
if ax==ay{E=aw
goto R
}
l=int32(uint32(base.I32_ctz(ay^ax))>>3)+aw
goto e
P:bm=int32(*_u8(a,uint32(Q)))
bn=int32(*_u8(a,uint32(k)))
aA=k+base.B2i32(bm==bn)
goto Q
y:return e
z:return e
A:aH=aG
goto B
S:f=int32(uint32(base.I32_ctz(aL^aM))>>3)
goto h
D:I=aJ
goto E
F:aL= *_i32(a,uint32(z))
aM= *_i32(a,uint32(c))
if aL!=aM{goto S
}
a9=8
p=0
T:aN=p+(l1+a9)
if uint32(aK)<=uint32(aN){goto U
}
aO=p+4
aP= *_i32(a,uint32(p+(U+a9)))
aQ= *_i32(a,uint32(aN))
if aP==aQ{p=aO
goto T
}
f=int32(uint32(base.I32_ctz(aQ^aP))>>3)+aO
goto h
U:aR=4
A=z+p+aR
q=c+p+aR
goto G
H:bw=int32(*_u8(a,uint32(V)))
bx=int32(*_u8(a,uint32(r)))
aT=r+base.B2i32(bw==bx)
goto I
J:J=c+f
aU=l2-3
if uint32(aU)<=uint32(J){goto V
}
aV= *_i32(a,uint32(G))
aW= *_i32(a,uint32(J))
if aV!=aW{goto W
}
aX=4
aY=c+f
s=0
X:aZ=aY+aX+s
if uint32(aU)<=uint32(aZ){goto Y
}
a0=s+4
a1= *_i32(a,uint32(s+(G+aX)))
a2= *_i32(a,uint32(aZ))
if a1==a2{s=a0
goto X
}
X=int32(uint32(base.I32_ctz(a1^a2))>>3)+a0
k:a6=X+f
goto K
W:X=int32(uint32(base.I32_ctz(aV^aW))>>3)
goto k
c:if uint32(u)<uint32(l2){goto Z
}
a5=u
aa:X=a5-J
goto k
l:if uint32(l2-1)<=uint32(t){W=B
u=t
goto c
}
by=int32(*_u16(a,uint32(B)))
bz=int32(*_u16(a,uint32(t)))
if by!=bz{W=B
u=t
goto c
}
a4=2
W=B+a4
u=t+a4
goto c
V:B=G
t=J
goto l
Y:a3=4
B=G+s+a3
t=aY+s+a3
goto l
Z:bA=int32(*_u8(a,uint32(W)))
bB=int32(*_u8(a,uint32(u)))
a5=u+base.B2i32(bA==bB)
goto aa
M:return v
N:return v
}
func Fn14858(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Y,L,w,b,bc,Z,aa,bd,N,be,ab,bf,ac,d,ad,C int32
var ae,bg,af,g,ag,ah,bh,ai,aj,ak,al,am,an,ao,ap,aq int32
var ar,h,i,D,O,as,bi,bj,at,au,E,av,P,aw,ax,ay int32
var j,x,bk,bl,az,k,Q,bm,bn,aA,l,n,F,aB,e,o int32
var bo,bp,aC,aD,G,R,aE,S,bq,aF,aG,aH,aI,br,c,bs int32
var y,T,H,U,bt,z,aJ,I,aK,aL,aM,p,aN,aO,aP,aQ int32
var aR,A,q,bu,bv,aS,V,r,bw,bx,aT,f,J,aU,aV,aW int32
var aX,aY,s,aZ,a0,a1,a2,a3,B,t,by,bz,a4,W,u,bA int32
var bB,a5,X,a6,K,v,a7,a8,a9 int32
var ba,bC,bD,bb int64
Y= *_i32(a,uint32(l0)+188)
L= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(l0)+4)
b=l1-w
bc= *_i32(a,uint32(l0)+184)
Z=int32(1)<<(uint(bc)%32)
if uint32(Z)<uint32(b-L){goto m
}
aa=L
n:bd= *_i32(a,uint32(l0)+24)
if bd!=0{goto o
}
N=aa
p:be= *_i32(a,uint32(l0)+196)
ab= *_i32(a,uint32(l0)+12)
bf= *_i32(a,uint32(l0)+192)
ba=base.I64_extend_i32_u(64-bf)
ac= *_i32(a,uint32(l0)+92)
d= *_i32(a,uint32(l0)+180)
ad= *_i32(a,uint32(l0)+100)
C= *_i32(a,uint32(l0)+28)
if uint32(b)<=uint32(C){goto d
}
ae= -1
bg= *_i32(a,uint32(l0)+220)
if uint32(b)<uint32(C){goto q
}
af=b
r:g=C
s:ag=2
bC= *_i64(a,uint32(g+w))
ah=ac+base.I32_wrap_i64(int64(uint64(bC*-3523014627193847808)>>(uint(ba)%64)))<<(uint(ag)%32)
bh= *_i32(a,uint32(ah))
*_i32(a,uint32(ad+g&int32(int64(ae<<(uint(Y)%32))^int64(ae))<<(uint(ag)%32)))=bh
*_i32(a,uint32(ah))=g
if bg!=0{goto d
}
if g!=af-1{g=g+1
goto s
}
d:ai=int32(1)<<(uint(be)%32)
*_i32(a,uint32(l0)+28)=b
aj=3
bD= *_i64(a,uint32(l1))
bb=bD* -3523014627193847808
ak= *_i32(a,uint32(ac+base.I32_wrap_i64(int64(uint64(bb)>>(uint(ba)%64)))<<2))
if uint32(ak)<uint32(N){e=aj
o=ai
goto a
}
al=int32(1)<<(uint(Y)%32)
am=b-al
if uint32(am)<=uint32(b){goto t
}
an=0
u:ao=1
ap=4
aq=3
ar=l2-aq
h=aj
i=ak
D=ai
v:O=i+w
as=3
bi= *_i32(a,uint32(O+h-as))
bj= *_i32(a,uint32(l1+h-as))
if bi!=bj{n=h
goto b
}
if uint32(ar)<=uint32(l1){goto w
}
at= *_i32(a,uint32(O))
au= *_i32(a,uint32(l1))
if at==au{goto x
}
l=int32(uint32(base.I32_ctz(at^au))>>3)
e:if uint32(l)<=uint32(h){n=h
goto b
}
*_i32(a,uint32(l3))=b+aq-i
if l1+l!=l2{n=l
goto b
}
e=l
o=D
a:if o==0{goto y
}
bo= *_i32(a,uint32(d)+92)
bp= *_i32(a,uint32(d)+192)
aC= *_i32(a,uint32(bo+base.I32_wrap_i64(int64(uint64(bb)>>(uint(base.I64_extend_i32_u(64-bp))%64)))<<2))
aD= *_i32(a,uint32(d)+12)
if uint32(aC)<uint32(aD){goto z
}
G=w+ab
R= *_i32(a,uint32(d))
aE= *_i32(a,uint32(d)+4)
S=R-aE
bq= *_i32(a,uint32(d)+188)
aF=int32(1)<<(uint(bq)%32)
aG=S-aF
if uint32(aG)<=uint32(S){goto A
}
aH=0
B:aI=1
br= *_i32(a,uint32(d)+100)
c=l1+4
bs= *_i32(a,uint32(l1))
y=aC
T=o-aI
H=e
C:U=y+aE
bt= *_i32(a,uint32(U))
if bt!=bs{v=H
goto f
}
z=U+4
aJ=c+(R-z)
if uint32(aJ)<uint32(l2){goto D
}
I=l2
E:aK=I-3
if uint32(c)<uint32(aK){goto F
}
A=z
q=c
G:if uint32(I-1)<=uint32(q){V=A
r=q
goto g
}
bu=int32(*_u16(a,uint32(A)))
bv=int32(*_u16(a,uint32(q)))
if bu!=bv{V=A
r=q
goto g
}
aS=2
V=A+aS
r=q+aS
g:if uint32(r)<uint32(I){goto H
}
aT=r
I:f=aT-c
h:if R==f+z{goto J
}
a6=f
K:K=a6+4
if uint32(K)<=uint32(H){v=H
goto f
}
*_i32(a,uint32(l3))=S+b+3-(y+ab)
if l1+K==l2{a8=K
goto L
}
v=K
f:if uint32(y)<=uint32(aH){goto M
}
if T==0{goto N
}
a7= *_i32(a,uint32(br+(aF-aI)&y<<2))
if uint32(aD)<=uint32(a7){y=a7
T=T-1
H=v
goto C
}
a8=v
L:return a8
m:aa=b-Z
goto n
o:N=L
goto p
q:af=C
goto r
t:an=am
goto u
O:e=n
o=F
goto a
b:if uint32(i)<=uint32(an){e=n
o=D
goto a
}
F=D-1
if F==0{e=n
o=F
goto a
}
aB= *_i32(a,uint32(ad+i&(al-ao)<<2))
if uint32(N)<=uint32(aB){h=n
i=aB
D=F
goto v
}
goto O
i:if uint32(l2-ao)<=uint32(j){k=j
Q=x
goto j
}
bk=int32(*_u16(a,uint32(x)))
bl=int32(*_u16(a,uint32(j)))
if bk!=bl{k=j
Q=x
goto j
}
az=2
k=j+az
Q=x+az
j:if uint32(k)<uint32(l2){goto P
}
aA=k
Q:l=aA-l1
goto e
w:j=l1
x=O
goto i
x:E=0
R:av=i+(w+ap)+E
P=E+(l1+ap)
if uint32(ar)<=uint32(P){j=P
x=av
goto i
}
aw=E+4
ax= *_i32(a,uint32(av))
ay= *_i32(a,uint32(P))
if ax==ay{E=aw
goto R
}
l=int32(uint32(base.I32_ctz(ay^ax))>>3)+aw
goto e
P:bm=int32(*_u8(a,uint32(Q)))
bn=int32(*_u8(a,uint32(k)))
aA=k+base.B2i32(bm==bn)
goto Q
y:return e
z:return e
A:aH=aG
goto B
S:f=int32(uint32(base.I32_ctz(aL^aM))>>3)
goto h
D:I=aJ
goto E
F:aL= *_i32(a,uint32(z))
aM= *_i32(a,uint32(c))
if aL!=aM{goto S
}
a9=8
p=0
T:aN=p+(l1+a9)
if uint32(aK)<=uint32(aN){goto U
}
aO=p+4
aP= *_i32(a,uint32(p+(U+a9)))
aQ= *_i32(a,uint32(aN))
if aP==aQ{p=aO
goto T
}
f=int32(uint32(base.I32_ctz(aQ^aP))>>3)+aO
goto h
U:aR=4
A=z+p+aR
q=c+p+aR
goto G
H:bw=int32(*_u8(a,uint32(V)))
bx=int32(*_u8(a,uint32(r)))
aT=r+base.B2i32(bw==bx)
goto I
J:J=c+f
aU=l2-3
if uint32(aU)<=uint32(J){goto V
}
aV= *_i32(a,uint32(G))
aW= *_i32(a,uint32(J))
if aV!=aW{goto W
}
aX=4
aY=c+f
s=0
X:aZ=aY+aX+s
if uint32(aU)<=uint32(aZ){goto Y
}
a0=s+4
a1= *_i32(a,uint32(s+(G+aX)))
a2= *_i32(a,uint32(aZ))
if a1==a2{s=a0
goto X
}
X=int32(uint32(base.I32_ctz(a1^a2))>>3)+a0
k:a6=X+f
goto K
W:X=int32(uint32(base.I32_ctz(aV^aW))>>3)
goto k
c:if uint32(u)<uint32(l2){goto Z
}
a5=u
aa:X=a5-J
goto k
l:if uint32(l2-1)<=uint32(t){W=B
u=t
goto c
}
by=int32(*_u16(a,uint32(B)))
bz=int32(*_u16(a,uint32(t)))
if by!=bz{W=B
u=t
goto c
}
a4=2
W=B+a4
u=t+a4
goto c
V:B=G
t=J
goto l
Y:a3=4
B=G+s+a3
t=aY+s+a3
goto l
Z:bA=int32(*_u8(a,uint32(W)))
bB=int32(*_u8(a,uint32(u)))
a5=u+base.B2i32(bA==bB)
goto aa
M:return v
N:return v
}
func Fn15533(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bT,bU,bV,c,d,b,q,bW,w,bX,aq,ar,e,x,u,as int32
var at,bY,au,av,r,j,aw,ax,ay,az,aA,aB,C,aC,aD,D int32
var aE,aF,E,aG,aH,aI,aJ,F,G,H,I,aK,aL,J,aM,aN int32
var aO,g,aP,K,aQ,bZ,b0,b1,b2,b3,b4,aR,L,N,aS,b5 int32
var k,aT,aU,aV,b6,b7,O,P,aW,b8,b9,ca,cb,aX,s,l int32
var aY,aZ,a0,a1,a2,a3,Q,a4,a5,R,a6,a7,S,a8,a9,ba int32
var bb,T,U,V,W,bc,bd,X,be,bf,bg,h,bh,Y,bi,cc int32
var cd,ce,cf,cg,ch,bj,Z,aa,bk,ci,n,cj,bl,ab,ck,cl int32
var y,cm,bm,bn,f,v,z,bo,bp,cn,bq,br,t,o,bs,bt int32
var bu,bv,bw,bx,ac,by,bz,ad,bA,bB,ae,bC,bD,bE,bF,af int32
var ag,ah,ai,bG,bH,aj,bI,bJ,bK,i,bL,ak,bM,co,cp,cq int32
var cr,cs,ct,bN,al,am,bO,cu,p,cv,bP,an,cw,cx,ao,ap int32
var bQ,cy,cz,cA,cB,cC,cD,bR,cE,cF,cG,A,cH,cI,cJ,cK int32
var bS,cL,cM,cN,B,cO int32
_,_,_=b6,ck,cw
bT=m.G0
bU=m.G4
if bT-bU<65536{goto u
}
bV=m.G0
c=bV-48
m.G0=c
if l0==0{goto b
}
d= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(l1))
q= *_i32(a,uint32(l0)+8)
if q==0{goto v
}
cb= *_i32(a,uint32(q)+40)
switch cb-3{case 0:goto w
case 1:goto x
default:}
b:m.G0=c+48
return 1
u:base.Wasm_trap_unreachable()
for{}
y:if b!=0{goto z
}
B=0
Fn15147(m,B,B,B,23,B)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
goto b
v:bW= *_i32(a,uint32(l0)+12)
if bW==0{goto b
}
w=Fn15578(m,d)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if w==0{goto y
}
aq=int32(*_u8(a,uint32(w)))
if aq==0{goto f
}
ar=aq
e=w
A:x=ar
u=e
B:as=x&255
switch as{case 0,9,10,13,32:goto C
default:}
at=u+1
bY=int32(*_u8(a,uint32(at)))
x=bY
u=at
goto B
a:return 0
f:b9= *(*int32)(unsafe.Add(a,_consts[49]))
m.T0[b9].(func(*base.Module,int32))(m,w)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto b
D:au=0
*_u8(a,uint32(u))=uint8(au)
av= *_i32(a,uint32(b)+32)
if av==au{goto o
}
r= *_i32(a,uint32(av)+64)
if r==0{goto o
}
j=0
if r==j{k=j
goto c
}
if e==0{k=j
goto c
}
aw= *_i32(a,uint32(r)+4)
if aw==0{k=j
goto c
}
ax= *_i32(a,uint32(r)+16)
ay=base.I32_rotl(ax,int32(15))
az=ax^15104
aA=int32(*_u8(a,uint32(e)))
if aA!=0{goto E
}
E=az
aG=ay
F:aH= *_i32(a,uint32(r))
aI=E*81
aJ=7
F=5
G=base.I32_rotl(aI+base.I32_rotl(aG+E*9,aJ)*F,aJ)*F
H=G^aI+base.I32_rotl(G,int32(14))
I=H^G+base.I32_rotl(H,int32(26))
aK=I^H+base.I32_rotl(I,F)
aL=aK^I+base.I32_rotl(aK,int32(24))
J=aw-1
aM=aL&J
aN=aH+aM*20
aO= *_i32(a,uint32(aN))
if aO==0{k=j
goto c
}
g=aN
aP=aO
K=0
G:if aP!=aL|-2147483648{goto g
}
aQ= *_i32(a,uint32(g)+4)
bZ= *_i32(a,uint32(r)+12)
if bZ==0{goto h
}
if e!=aQ{goto h
}
b0= *_i32(a,uint32(g)+8)
if b0!=0{goto h
}
b1= *_i32(a,uint32(g)+12)
if b1==0{goto p
}
h:b2=Fn37990(m,aQ,e)
a=m.M
if b2!=0{goto g
}
b3= *_i32(a,uint32(g)+8)
if b3!=0{goto g
}
b4= *_i32(a,uint32(g)+12)
if b4==0{goto p
}
g:aR=K+(aM+1)
if aR&J!=0{goto H
}
L=aH
I:N= *_i32(a,uint32(L))
if N==0{k=j
goto c
}
aS=K+1
if uint32(aS)<=uint32((aR-N)&J){g=L
aP=N
K=aS
goto G
}
k=j
c:if k!=0{goto J
}
o:aT= *_i32(a,uint32(l0)+12)
aU= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c)+8)=e
*_i32(a,uint32(c)+4)=aU
*_i32(a,uint32(c))=aT
aV=0
b6=Fn15486(m,b,aV,536,2,aT,e,aV,aU,9829977,c)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_i32(a,uint32(b)+36)=0
J:if as==0{goto f
}
*_u8(a,uint32(u))=uint8(x)
O=x
P=u
K:switch O&255{case 0:goto f
default:ar=O
e=P
goto A
case 9,10,13,32:goto L
}
C:goto D
E:aB=aA
C=e+1
aC=az
aD=ay
M:D=(aC+aB&255)*9
aE=base.I32_rotl(D+aD,int32(7))*5
aF=int32(*_u8(a,uint32(C)))
if aF!=0{aB=aF
C=C+1
aC=D
aD=aE
goto M
}
E=D
aG=aE
goto F
N:b5= *_i32(a,uint32(g)+16)
k=b5
goto c
p:goto N
H:L=g+20
goto I
L:aW=P+1
b8=int32(*_u8(a,uint32(aW)))
O=b8
P=aW
goto K
x:y=Fn15578(m,d)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if y!=0{goto O
}
if b!=0{goto P
}
A=0
Fn15147(m,A,A,A,23,A)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
q: *_i32(a,uint32(b)+36)=0
goto b
w:if d==0{goto i
}
aX= *_i32(a,uint32(b)+32)
if aX==0{goto i
}
s= *_i32(a,uint32(aX)+64)
if s==0{goto i
}
l=0
if s==l{n=l
goto d
}
if d==0{n=l
goto d
}
aY= *_i32(a,uint32(s)+4)
if aY==0{n=l
goto d
}
aZ= *_i32(a,uint32(s)+16)
a0=base.I32_rotl(aZ,int32(15))
a1=aZ^15104
a2=int32(*_u8(a,uint32(d)))
if a2!=0{goto Q
}
S=a1
a8=a0
R:a9= *_i32(a,uint32(s))
ba=S*81
bb=7
T=5
U=base.I32_rotl(ba+base.I32_rotl(a8+S*9,bb)*T,bb)*T
V=U^ba+base.I32_rotl(U,int32(14))
W=V^U+base.I32_rotl(V,int32(26))
bc=W^V+base.I32_rotl(W,T)
bd=bc^W+base.I32_rotl(bc,int32(24))
X=aY-1
be=bd&X
bf=a9+be*20
bg= *_i32(a,uint32(bf))
if bg==0{n=l
goto d
}
h=bf
bh=bg
Y=0
S:if bh!=bd|-2147483648{goto j
}
bi= *_i32(a,uint32(h)+4)
cc= *_i32(a,uint32(s)+12)
if cc==0{goto k
}
if d!=bi{goto k
}
cd= *_i32(a,uint32(h)+8)
if cd!=0{goto k
}
ce= *_i32(a,uint32(h)+12)
if ce==0{goto r
}
k:cf=Fn37990(m,bi,d)
a=m.M
if cf!=0{goto j
}
cg= *_i32(a,uint32(h)+8)
if cg!=0{goto j
}
ch= *_i32(a,uint32(h)+12)
if ch==0{goto r
}
j:bj=Y+(be+1)
if bj&X!=0{goto T
}
Z=a9
U:aa= *_i32(a,uint32(Z))
if aa==0{n=l
goto d
}
bk=Y+1
if uint32(bk)<=uint32((bj-aa)&X){h=Z
bh=aa
Y=bk
goto S
}
n=l
d:if n!=0{goto b
}
i:cj= *_i32(a,uint32(q)+20)
bl= *_i32(a,uint32(q)+8)
ab=0
*_i32(a,uint32(c)+24)=ab
*_i32(a,uint32(c)+20)=d
*_i32(a,uint32(c)+16)=bl
ck=Fn15486(m,b,cj,536,2,bl,d,ab,ab,9829927,c+16)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
*_i32(a,uint32(b)+36)=0
goto b
Q:a3=a2
Q=d+1
a4=a1
a5=a0
V:R=(a4+a3&255)*9
a6=base.I32_rotl(R+a5,int32(7))*5
a7=int32(*_u8(a,uint32(Q)))
if a7!=0{a3=a7
Q=Q+1
a4=R
a5=a6
goto V
}
S=R
a8=a6
goto R
W:ci= *_i32(a,uint32(h)+16)
n=ci
goto d
r:goto W
T:Z=h+20
goto U
O:bm=int32(*_u8(a,uint32(y)))
if bm==0{goto l
}
bn=bm
f=y
X:v=f
z=bn
Y:bo=z&255
switch bo{case 0,9,10,13,32:goto Z
default:}
bp=v+1
cn=int32(*_u8(a,uint32(bp)))
v=bp
z=cn
goto Y
l:cz= *(*int32)(unsafe.Add(a,_consts[49]))
m.T0[cz].(func(*base.Module,int32))(m,y)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
goto b
aa:bq=0
*_u8(a,uint32(v))=uint8(bq)
br= *_i32(a,uint32(b)+32)
if br==bq{goto s
}
t= *_i32(a,uint32(br)+64)
if t==0{goto s
}
o=0
if t==o{p=o
goto e
}
if f==0{p=o
goto e
}
bs= *_i32(a,uint32(t)+4)
if bs==0{p=o
goto e
}
bt= *_i32(a,uint32(t)+16)
bu=base.I32_rotl(bt,int32(15))
bv=bt^15104
bw=int32(*_u8(a,uint32(f)))
if bw!=0{goto ab
}
ae=bv
bC=bu
ac:bD= *_i32(a,uint32(t))
bE=ae*81
bF=7
af=5
ag=base.I32_rotl(bE+base.I32_rotl(bC+ae*9,bF)*af,bF)*af
ah=ag^bE+base.I32_rotl(ag,int32(14))
ai=ah^ag+base.I32_rotl(ah,int32(26))
bG=ai^ah+base.I32_rotl(ai,af)
bH=bG^ai+base.I32_rotl(bG,int32(24))
aj=bs-1
bI=bH&aj
bJ=bD+bI*20
bK= *_i32(a,uint32(bJ))
if bK==0{p=o
goto e
}
i=bJ
bL=bK
ak=0
ad:if bL!=bH|-2147483648{goto m
}
bM= *_i32(a,uint32(i)+4)
co= *_i32(a,uint32(t)+12)
if co==0{goto n
}
if f!=bM{goto n
}
cp= *_i32(a,uint32(i)+8)
if cp!=0{goto n
}
cq= *_i32(a,uint32(i)+12)
if cq==0{goto t
}
n:cr=Fn37990(m,bM,f)
a=m.M
if cr!=0{goto m
}
cs= *_i32(a,uint32(i)+8)
if cs!=0{goto m
}
ct= *_i32(a,uint32(i)+12)
if ct==0{goto t
}
m:bN=ak+(bI+1)
if bN&aj!=0{goto ae
}
al=bD
af:am= *_i32(a,uint32(al))
if am==0{p=o
goto e
}
bO=ak+1
if uint32(bO)<=uint32((bN-am)&aj){i=al
bL=am
ak=bO
goto ad
}
p=o
e:if p!=0{goto ag
}
s:cv= *_i32(a,uint32(q)+20)
bP= *_i32(a,uint32(q)+8)
an=0
*_i32(a,uint32(c)+40)=an
*_i32(a,uint32(c)+36)=f
*_i32(a,uint32(c)+32)=bP
cw=Fn15486(m,b,cv,536,2,bP,f,an,an,9829876,c+32)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
*_i32(a,uint32(b)+36)=0
ag:if bo==0{goto l
}
*_u8(a,uint32(v))=uint8(z)
ao=z
ap=v
ah:switch ao&255{case 0:goto l
default:bn=ao
f=ap
goto X
case 9,10,13,32:goto ai
}
Z:goto aa
ab:bx=bw
ac=f+1
by=bv
bz=bu
aj:ad=(by+bx&255)*9
bA=base.I32_rotl(ad+bz,int32(7))*5
bB=int32(*_u8(a,uint32(ac)))
if bB!=0{bx=bB
ac=ac+1
by=ad
bz=bA
goto aj
}
ae=ad
bC=bA
goto ac
ak:cu= *_i32(a,uint32(i)+16)
p=cu
goto e
t:goto ak
ae:al=i+20
goto af
ai:bQ=ap+1
cy=int32(*_u8(a,uint32(bQ)))
ao=cy
ap=bQ
goto ah
P:cB=int32(*_u8(a,uint32(b)+28))
if cB&2!=0{goto al
}
bR=0
cE= *_i32(a,uint32(b)+4)
cF= *_i32(a,uint32(b))
Fn15147(m,bR,cE,cF,23,bR)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto q
al:cC= *_i32(a,uint32(b))
Fn15273(m,cC)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto q
z:cI=int32(*_u8(a,uint32(b)+28))
if cI&2!=0{goto am
}
bS=0
cL= *_i32(a,uint32(b)+4)
cM= *_i32(a,uint32(b))
Fn15147(m,bS,cL,cM,23,bS)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto b
am:cJ= *_i32(a,uint32(b))
Fn15273(m,cJ)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto b
goto b
}
func Fn15702(m*base.Module,l0 int32)int32{a:=m.M
var Y,n,d,A,o,Z,B,C,aa,ab,ac,ad,D,ae,af,p int32
var ag,q,ah,ai,aj,ak,E,al,am,an,r,ao,ap,F,j,b int32
var aq,t,ar,G,u,as,H,v,w,at,I,J,au,av,aw,ax int32
var K,L,N,ay,az,aA,aB,aC,x,aD,O,aE,P,Q,s,R int32
var f,S,aF,aG,e,T,aH,aI,U,y,aJ,aK,aL,aM,aN,aO int32
var aP,aQ,g,h,k,c,aR,aS,z,aT,aU,aV,aW,aX,V,W int32
var aY,aZ,l,X,a0,i int32
Y=m.G0
n=Y+ -64
m.G0=n
d= *_i32(a,uint32(l0)+64)
A= *_i32(a,uint32(l0)+8)
if A==1{goto m
}
F=A
n:j=0
if F!=2{i=j
goto b
}
b= *_i32(a,uint32(l0)+120)
if b==0{i=j
goto b
}
aq= *_i32(a,uint32(l0)+132)
if aq!=0{i=j
goto b
}
t= -1
if b==0{s=t
goto h
}
if d==0{s=t
goto h
}
ar= *_i32(a,uint32(b)+84)
if ar==0{goto o
}
p:aw= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+104)=d
ax= *_i32(a,uint32(b)+100)
*_i32(a,uint32(b)+100)=0
K= *_i32(a,uint32(d)+8)
L= *_i32(a,uint32(b)+84)
N= *_i32(a,uint32(d)+36)
if N!=0{goto q
}
aB=Fn15741(m,L,K,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
x=aB
r:if x<0{goto s
}
P=0
Q= *_i32(a,uint32(b)+100)
if Q==P{f=P
goto c
}
if Q<0{R= -1
goto i
}
s=1
h:f=s
c:if f==0{goto t
}
X=f
u:if X!=1{goto d
}
i=j
b:m.G0=n- -64
return i
m:o= *_i32(a,uint32(l0)+20)
if o==0{goto e
}
Z= *_i32(a,uint32(o)+104)
if Z!=1{goto e
}
B= *_i32(a,uint32(d)+36)
if B!=0{goto v
}
w:aa= *_i32(a,uint32(o)+8)
ab= *_i32(a,uint32(d)+8)
ac=Fn15524(m,o+108,aa,d,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
D= *_i32(a,uint32(l0)+20)
ae= *_i32(a,uint32(D)+100)
*_i32(a,uint32(D)+100)=ac&ae
e:ap= *_i32(a,uint32(l0)+8)
F=ap
goto n
x:af= *_i32(a,uint32(d)+8)
p=Fn15346(m,af,C,n,50)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
q= *_i32(a,uint32(l0)+20)
if p==0{goto y
}
ai= *_i32(a,uint32(q)+8)
aj=Fn15524(m,q+108,ai,d,p)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
E= *_i32(a,uint32(l0)+20)
al= *_i32(a,uint32(E)+100)
*_i32(a,uint32(E)+100)=aj&al
if p==n{goto e
}
am= *(*int32)(unsafe.Add(a,_consts[49]))
m.T0[am].(func(*base.Module,int32))(m,p)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto e
v:C= *_i32(a,uint32(B)+12)
if C!=0{goto x
}
goto w
a:return 0
j: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
i= -1
goto b
z:r=0
Fn15147(m,r,r,r,1,r)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto j
y:if q==0{goto z
}
Fn15273(m,q)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto j
d:a0= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=a0+1
i=j
goto b
A: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
goto d
i: *_i32(a,uint32(b)+100)=ax
*_i32(a,uint32(b)+104)=aw
f=R
goto c
o:G= *_i32(a,uint32(b)+20)
if G==0{goto B
}
H= *_i32(a,uint32(G)+4)
if H!=0{goto C
}
D:w=0
Fn15828(m,b,34,w,w,w)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
f= -1
goto c
B:u=0
Fn15828(m,b,34,u,u,u)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
f= -1
goto c
E:I= *_i32(a,uint32(v)+52)
if I==0{goto F
}
J=Fn15739(m,I,10416,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if J==0{s=t
goto h
}
Fn15830(m,b,J)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto p
C:v= *_i32(a,uint32(H)+12)
if v!=0{goto E
}
goto D
F: *_i32(a,uint32(b)+108)=v
f=0
goto c
q:ay= *_i32(a,uint32(N)+8)
az=Fn15745(m,L,K,ay,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
x=az
goto r
s:aD= *_i32(a,uint32(d)+8)
O=0
Fn15828(m,b,38,aD,O,O)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
R=x
goto i
t:S= *_i32(a,uint32(l0)+64)
if S==0{goto d
}
aF= *_i32(a,uint32(l0)+20)
aG= *_i32(a,uint32(l0)+4)
if aG!=0{h=S
goto k
}
if aF==0{goto d
}
G:e= *_i32(a,uint32(l0)+64)
T= *_i32(a,uint32(l0)+20)
aH= *_i32(a,uint32(T)+212)
if 1<aH{g=e
goto f
}
if e==0{goto l
}
aI= *_i32(a,uint32(e)+24)
if aI!=0{h=e
goto k
}
U=e
H:y= *_i32(a,uint32(U)+20)
if y==0{goto l
}
aJ= *_i32(a,uint32(y)+24)
if aJ==0{U=y
goto H
}
g=e
f:if g==0{goto d
}
h=g
k:k= -1
c= *_i32(a,uint32(l0)+120)
if c==0{l=k
goto g
}
if h==0{l=k
goto g
}
aR= *_i32(a,uint32(c)+108)
if aR==0{l=k
goto g
}
aS= *_i32(a,uint32(h)+20)
z=Fn15834(m,c,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if z==0{l=k
goto g
}
*_i32(a,uint32(c)+60)=z
*_i32(a,uint32(z)+4)=h
*_i32(a,uint32(c)+40)=0
aU= *_i32(a,uint32(c)+108)
aV=Fn15841(m,c,aU)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{goto I
}
W=k
J:aY= *_i32(a,uint32(c)+60)
Fn15837(m,c,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(c)+60)=0
l=W
g: *_i32(a,uint32(l0)+132)=h
X=l
goto u
K:aQ= *_i32(a,uint32(l0)+64)
g=aQ
goto f
l:aK= *_i32(a,uint32(T)+56)
aL= *_i32(a,uint32(l0)+72)
if aK<aL{g=e
goto f
}
aM= *_i32(a,uint32(l0))
if aM==3{g=e
goto f
}
aN=Fn15695(m,l0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN<0{goto A
}
aP= *_i32(a,uint32(l0))
if aP!=3{goto G
}
goto K
I:aX= *_i32(a,uint32(c)+40)
if aX!=0{goto L
}
V=1
M:W=V
goto J
L:V= -1
goto M
}
func Fn15808(m*base.Module,l0 int32)int32{a:=m.M
var f,ae,i,j,D,r,af,s,E,t,u,ag,F,ah,G,g int32
var k,ai,aj,H,ak,al,I,am,an,ao,v,ap,aq,ar,as,J int32
var at,K,L,au,w,av,aw,N,ax,e,ay,l,O,az,P,aA int32
var aB,aC,aD,Q,aE,x,aF,aG,n,aH,R,o,aI,aJ,aK,aL int32
var aM,b,S,p,aN,T,y,U,aO,aP,aQ,aR,aS,V,q,aT int32
var W,z,X,Y,aU,aV,aW,c,aX,aY,aZ,Z,aa,a0,a1,a2 int32
var ab,a3,ac,A,a4,h,a5,B,a6,a7,C,a8,a9,ad,ba,bb int32
var bc,d int32
var bd int64
_=a8
f=0
ae=m.G0
i=ae-16
m.G0=i
j=9193209
Fn37763(m)
a=m.M
D=Fn37989(m,j,61)
a=m.M
if j==D{goto k
}
r=D-j
af=int32(*_u8(a,uint32(r)+uint32(_consts[50])))
if af!=0{g=f
goto c
}
s= *(*int32)(unsafe.Add(a,_consts[51]))
if s==0{g=f
goto c
}
E= *_i32(a,uint32(s))
if E==0{g=f
goto c
}
t=E
u=s+4
l:ag=Fn38000(m,j,t,r)
a=m.M
if ag==0{goto m
}
n:G= *_i32(a,uint32(u))
if G!=0{t=G
u=u+4
goto l
}
g=f
c:k=g
o:Fn15344(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
if aj==0{goto p
}
q:if l0==0{d=f
goto b
}
ao= *_i32(a,uint32(l0)+128)
if ao!=0{goto d
}
*_i32(a,uint32(l0)+128)=1000
if k==0{goto d
}
*(*int32)(unsafe.Add(a,_consts[19]))=0
v=Fn37980(m,k,i+12,10)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *(*int32)(unsafe.Add(a,_consts[19]))
if aq!=0{goto f
}
ar= *_i32(a,uint32(i)+12)
as=int32(*_u8(a,uint32(ar)))
if as!=0{goto f
}
if 0<=v{goto r
}
f:J=0
Fn15809(m,l0,J,1065,9739351,k,J)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d=f
b:m.G0=i+16
return d
k:k=0
goto o
s:g=F+1
goto c
m:F=t+r
ah=int32(*_u8(a,uint32(F)))
if ah==61{goto s
}
goto n
a:return 0
p:H=Fn15163(m,10)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[53]))=H
if H==0{goto t
}
Fn15799(m,8588037,10404,10405,10406,10407,10408)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
I=0
Fn15799(m,9433137,10409,10410,10411,I,I)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=1
*(*uint8)(unsafe.Add(a,_consts[52]))=uint8(an)
t:goto q
d:K= *_i32(a,uint32(l0)+68)
if K!=0{goto u
}
N= *_i32(a,uint32(l0)+88)
if N!=0{goto v
}
R= *_i32(a,uint32(l0)+72)
if R!=0{b=R
goto e
}
o=0
Fn15809(m,l0,o,1022,9759753,o,o)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
d=o
goto b
r:if v==0{goto d
}
*_i32(a,uint32(l0)+128)=v
goto d
e: *_i32(a,uint32(l0)+72)=b
if b==0{goto g
}
S= *_i32(a,uint32(b)+12)
if S==0{goto g
}
p=S
w:aN= *_i32(a,uint32(p)+4)
if aN==1{goto x
}
T= *_i32(a,uint32(p)+24)
if T!=0{p=T
goto w
}
g:y=0
y:if y==0{goto z
}
Fn15811(m,l0,y)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if b==0{goto h
}
V= *_i32(a,uint32(b)+12)
if V==0{goto h
}
q=V
A:aT= *_i32(a,uint32(q)+4)
if aT==1{goto B
}
W= *_i32(a,uint32(q)+24)
if W!=0{q=W
goto A
}
h:z=0
C:if z==0{goto D
}
c=Fn15812(m,l0,z)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if c==0{goto E
}
aa= *_i32(a,uint32(l0)+56)
if aa!=0{goto F
}
G:a1= *_i32(a,uint32(l0)+36)
if 0<a1{goto H
}
ac= *_i32(a,uint32(c)+4)
if ac==0{goto i
}
A= *_i32(a,uint32(ac)+12)
if A==0{goto i
}
a4= *_i32(a,uint32(A))
if a4==20{C=A
goto j
}
h=Fn15814(m,l0,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
B= *_i32(a,uint32(c)+4)
if h==0{goto I
}
*_i32(a,uint32(h))=20
a7= *_i32(a,uint32(B)+12)
*_i32(a,uint32(B)+12)=h
*_i32(a,uint32(h)+24)=a7
C=h
j:a8=Fn15815(m,l0,C)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
i:ad=0
*_i32(a,uint32(l0)+72)=ad
*_i32(a,uint32(c)+8)=b
bd= *_i64(a,uint32(l0)+60)
*_i64(a,uint32(l0)+60)=0
*_i64(a,uint32(c)+24)=bd
ba= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(c)+32)=ba
bb= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=ad
*_i32(a,uint32(c)+36)=bb
bc= *_i32(a,uint32(l0)+132)
if bc!=1{d=c
goto b
}
*_i32(a,uint32(c)+12)=1
d=c
goto b
u:L=Fn15810(m,l0,K)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if L!=0{b=L
goto e
}
w=0
av= *_i32(a,uint32(l0)+68)
Fn15809(m,l0,w,1065,9739120,av,w)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d=w
goto b
J:aJ=Fn15578(m,8669354)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(x)+72)=aJ
aL=Fn15578(m,8669354)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(l0)+68)=aL
b=x
goto e
v:ax= *_i32(a,uint32(l0)+92)
e=Fn15305(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
l= *_i32(a,uint32(l0)+12)
if e==0{goto K
}
if l!=0{goto L
}
M:Q= *_i32(a,uint32(l0)+152)
if Q!=0{goto N
}
O:x=Fn15269(m,e,N,ax,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn15304(m,e)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if x!=0{goto J
}
P:n=0
Fn15809(m,l0,n,1065,9732144,n,n)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
d=n
goto b
K:O=0
if l==O{goto Q
}
P=O
R:aA= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=aA+1
aB= *_i32(a,uint32(l0))
Fn15147(m,l,P,aB,18,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto P
Q:az= *_i32(a,uint32(l0)+4)
P=az
goto R
L:aD= *_i32(a,uint32(l0))
if e!=0{goto S
}
T:goto M
S: *_i32(a,uint32(e)+500)=aD
*_i32(a,uint32(e)+496)=l
goto T
N:aE= *_i32(a,uint32(l0)+156)
if e!=0{goto U
}
V:goto O
U: *_i32(a,uint32(e)+508)=aE
*_i32(a,uint32(e)+504)=Q
goto V
x:y=p
goto y
z:U=0
aO= *_i32(a,uint32(l0)+68)
Fn15809(m,l0,b,1022,9721324,aO,U)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l0)+72)
Fn15366(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(l0)+72)=0
d=U
goto b
B:z=q
goto C
D:X= *_i32(a,uint32(l0)+68)
if X!=0{goto W
}
Y=8602592
X:Fn15809(m,l0,b,1022,9721324,Y,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(l0)+72)
Fn15366(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(l0)+72)=0
d=0
goto b
W:Y=X
goto X
E:aY= *_i32(a,uint32(l0)+72)
Fn15366(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Z=0
*_i32(a,uint32(l0)+72)=Z
d=Z
goto b
F:Fn15180(m,aa,10413,l0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto G
H:Fn15790(m,c)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
ab=0
*_i32(a,uint32(l0)+72)=ab
Fn15366(m,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
d=ab
goto b
I:a6= *_i32(a,uint32(B)+12)
C=a6
goto j
}
func Fn15823(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,aL,aM,aN,aO,aP,aQ,aR,aS,aT,O,x,aU,aV,aW,P int32
var y,Q,R,S,z,T,U,q,aX,V,W,aY,X,Y,b,aZ int32
var Z,aa,ab,ac,ad,f,a0,c,a1,ae,af,a2,ag,a3,a4,a5 int32
var a6,a7,d,A,ah,g,B,C,r,a8,ai,aj,ak,s,D,a9 int32
var ba,bb,j,E,bc,bd,be,al,bf,bg,bh,am,an,bi,bj,n int32
var ao,ap,k,aq,ar,o,t,as,bk,F,l,u,G,bl,H,at int32
var au,h,I,J,p,bm,av,K,bn,bo,bp,L,aw,ax,ay,az int32
var aA,aB,aC,i,aD,v,aE,bq,br,aF,w,aG,aH,bs,bt,aI int32
var bu,bv,N,aJ,aK,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG int32
var bH int32
e=0
aL=m.G0
aM=m.G4
if aL-aM<65536{goto q
}
aN=m.G0
m.G0=aN-32
if l1==0{goto d
}
aO= *_i32(a,uint32(l1))
if aO!=17{goto d
}
aP=int32(*_u8(a,uint32(l1)+50))
if aP&32!=0{goto d
}
aQ= *_i32(a,uint32(l0)+36)
if aQ!=0{goto d
}
aR=m.G0
aS=m.G4
if aR-aS<65536{goto r
}
aT=m.G0
m.G0=aT-32
if l1==0{b= -1
goto b
}
O=1
x=int32(*_u16(a,uint32(l1)+50))
if x&O!=0{b=O
goto b
}
if x&2!=0{b=0
goto b
}
aU= *_i32(a,uint32(l1))
switch aU+1{case 0,11,12,13,14,17:goto s
case 1,4:V=x
goto j
case 2,3,5,6,7,8,9,10:goto e
default:b= -1
case 18:goto t
case 19,20,21:goto u
}
b:aZ=m.G0
m.G0=aZ+32
Z= *_i32(a,uint32(l1)+24)
if Z!=0{goto v
}
f=e
w:a0= *(*int32)(unsafe.Add(a,_consts[54]))
c=m.T0[a0].(func(*base.Module,int32)int32)(m,f<<2)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if c==0{goto x
}
if b==0{goto y
}
d=e
A=e
z:ah= *_i32(a,uint32(l1)+24)
if ah!=0{goto A
}
ar=A
B:if f!=0{goto C
}
bq= *(*int32)(unsafe.Add(a,_consts[49]))
m.T0[bq].(func(*base.Module,int32))(m,c)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
k:if ar==1{goto D
}
if d==0{goto l
}
Fn15165(m,d,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
l:bF=int32(*_u16(a,uint32(l1)+50))
bG=bF|32
*_u16(a,uint32(l1)+50)=uint16(bG)
d:bH=m.G0
m.G0=bH+32
return
q:base.Wasm_trap_unreachable()
for{}
r:base.Wasm_trap_unreachable()
for{}
m: *_u16(a,uint32(l1)+50)=uint16(Y)
b=X
goto b
e:aY=int32(*_u16(a,uint32(l1)+50))
X=0
Y=aY|2
goto m
j:W=1
X=W
Y=V|W
goto m
h:switch q{case 0:goto e
case 1:goto E
default:b=q
goto b
}
u:S= *_i32(a,uint32(l1)+24)
if S==0{b=1
goto b
}
z=S
F:T=Fn15862(m,z)
a=m.M
if T!=1{q=T
goto h
}
U= *_i32(a,uint32(z)+32)
if U!=0{z=U
goto F
}
b=1
goto b
t:P= *_i32(a,uint32(l1)+24)
if P==0{goto e
}
y=P
G:Q=Fn15862(m,y)
a=m.M
if Q!=0{q=Q
goto h
}
R= *_i32(a,uint32(y)+32)
if R!=0{y=R
goto G
}
goto e
s:aV= *_i32(a,uint32(l1)+24)
aW=Fn15862(m,aV)
a=m.M
q=aW
goto h
E:aX=int32(*_u16(a,uint32(l1)+50))
V=aX
goto j
v:aa=Z
ab=e
H:ac=ab+1
ad= *_i32(a,uint32(aa)+32)
if ad!=0{aa=ad
ab=ac
goto H
}
f=ac
goto w
a:return
x:ae=0
af= *_i32(a,uint32(l0)+12)
if af==ae{goto I
}
ag=ae
J:a3= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=a3+1
a4= *_i32(a,uint32(l0))
Fn15147(m,af,ag,a4,18,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto d
I:a2= *_i32(a,uint32(l0)+4)
ag=a2
goto J
y:a6=Fn15163(m,10)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
d=a6
A=1
goto z
A:g=ah
B=e
C=A
K:r=Fn15824(m,l0,g,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(c+B<<2))=r
ai=0
if r==ai{k=ai
goto f
}
aj=0
ak= *_i32(a,uint32(r))
if ak==aj{k=aj
goto f
}
if C!=1{k=C
goto f
}
s=ak
D=r+4
L:a9= *_i32(a,uint32(s))
switch a9-3{case 0:goto M
case 1:goto N
default:}
k= -1
f:aq= *_i32(a,uint32(g)+32)
if aq!=0{g=aq
B=B+1
C=k
goto K
}
ar=k
goto B
O:if n!=0{goto P
}
ap=1
Q:k=ap
goto f
g:if n==0{goto R
}
S:goto O
N:j= *_i32(a,uint32(s)+12)
E= *_i32(a,uint32(s)+8)
if E!=0{goto T
}
if j!=0{goto U
}
an=0
V:bi=Fn15173(m,d,8406260,an,g)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
n=bi
goto g
M:ba=Fn15173(m,d,8450980,0,g)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
n=ba
goto g
T:if j==0{goto W
}
be=int32(*_u8(a,uint32(j)))
if be!=0{goto X
}
al=0
Y:bf=Fn15173(m,d,E,al,g)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
n=bf
goto g
W:bc=Fn15173(m,d,E,0,g)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
n=bc
goto g
X:al=j
goto Y
U:bh=int32(*_u8(a,uint32(j)))
if bh!=0{goto Z
}
am=0
aa:an=am
goto V
Z:am=j
goto aa
R:ao= *_i32(a,uint32(D))
if ao!=0{s=ao
D=D+4
goto L
}
goto S
P:ap= -1
goto Q
ab:aF=0
if f!=1{goto ac
}
aJ=aF
ad:aK= *_i32(a,uint32(c+aJ<<2))
if aK==0{goto n
}
bw= *(*int32)(unsafe.Add(a,_consts[49]))
m.T0[bw].(func(*base.Module,int32))(m,aK)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
n:by= *(*int32)(unsafe.Add(a,_consts[49]))
m.T0[by].(func(*base.Module,int32))(m,c)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if v==0{goto k
}
bA=int32(*_u16(a,uint32(l1)+50))
bB=bA|4
*_u16(a,uint32(l1)+50)=uint16(bB)
goto k
C:o=e
t=e
ae:as=c+o<<2
bk= *_i32(a,uint32(as))
if bk==0{v=t
goto i
}
if o==0{v=t
goto i
}
F=0
l=t
af:u= *_i32(a,uint32(c+F<<2))
if u==0{i=l
goto c
}
G= *_i32(a,uint32(as))
if G==0{i=l
goto c
}
bl= *_i32(a,uint32(G))
if bl==0{i=l
goto c
}
H= *_i32(a,uint32(u))
if H==0{i=l
goto c
}
at=u+4
if H!=0{goto ag
}
au=0
ah:h=G
I=H
J=au
p=at
o:if J==0{goto ai
}
bn= *_i32(a,uint32(h))
bo=Fn15825(m,bn,I)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo==0{goto aj
}
L= *_i32(a,uint32(p))
aw=p+4
if L==0{aA=h
aB=L
aC=aw
goto p
}
ax=h
ay=L
az=aw
ak:h=ax
I=ay
J=1
p=az
goto o
i:aE=o+1
if f!=aE{o=aE
t=v
goto ae
}
goto ab
al:v=i
goto i
c:aD=F+1
if aD!=o{F=aD
l=i
goto af
}
goto al
ag:au=1
goto ah
p:h=aA
I=aB
J=0
p=aC
goto o
aj:i=1
goto c
ai:bm= *_i32(a,uint32(h)+4)
if bm==0{i=l
goto c
}
av=h+4
K= *_i32(a,uint32(u))
if K==0{aA=av
aB=K
aC=p
goto p
}
ax=av
ay=K
az=at
goto ak
ac:w=c
aG=aF
am:aH= *_i32(a,uint32(w))
if aH!=0{goto an
}
ao:aI= *_i32(a,uint32(w+4))
if aI!=0{goto ap
}
aq:N=aG+2
if f&-2!=N{w=w+8
aG=N
goto am
}
if f&1==0{goto n
}
aJ=N
goto ad
an:bs= *(*int32)(unsafe.Add(a,_consts[49]))
m.T0[bs].(func(*base.Module,int32))(m,aH)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto ao
ap:bu= *(*int32)(unsafe.Add(a,_consts[49]))
m.T0[bu].(func(*base.Module,int32))(m,aI)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto aq
D: *_i32(a,uint32(l1)+20)=d
bC=int32(*_u16(a,uint32(l1)+50))
bD=bC|16
*_u16(a,uint32(l1)+50)=uint16(bD)
goto l
}
func Fn16931(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aO,e,W,f,aP,X,Y,Z,r,aa,ab,aQ,aR,aS,ac,ad int32
var k,ae,af,ag,ah,n,L,l,aT,ai,aU,aV,N,aj,aW,aX int32
var aY,d,aZ,ak,a0,a1,b,a2,s,al,am,a3,a4,a5,a6,a7 int32
var an,ao,a8,a9,ba,bb,bc,bd,be,o,t,bf,ap,bg,aq,bh int32
var ar,bi,bj,O,as,bk,bl,bm,at,au,av,aw,ax,P,bn,bo int32
var ay,az,bp,aA,aB,aC,aD,bq,aE,br,bs,bt,Q,R,S,bu int32
var bv,T,bw,aF,bx,c,by,bz,U,u,aG,v,aH,w,aI,V int32
var aJ,p,bA,bB,bC,bD,bE,q int32
var bF,bG,bH,bI,bJ,bK,bL,bM,g,x,y,z,A,B,C,D int64
var aK,h,aL,i,E,F,G,H,I,J,K,aM,j,aN int64
aO=m.G0
e=aO-272
m.G0=e
W= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(l1)+16)
aP= *_i32(a,uint32(l1)+12)
if uint32(W)<uint32(f+aP){goto b
}
X=17740
Y= *_i32(a,uint32(l0)+2028)
if uint32(Y)<=uint32(X){goto l
}
Z=Y
m:if uint32(Z)<uint32(W){goto b
}
r= -3
if f==0{q=r
goto c
}
*_i64(a,uint32(e)+264)=0
aa=int32(*_u16(a,uint32(l1)+8))
ab=8
aQ=aa<<(uint(ab)%32)|int32(uint32(aa)>>(uint(ab)%32))
*_u16(a,uint32(e)+270)=uint16(aQ)
aR= *_i32(a,uint32(l0)+940)
aS= *_i32(a,uint32(aR)+272)
ac=e+264
ad= *_i32(a,uint32(aS))
if ad==0{goto n
}
k=ad
o:ae=0
af= *_i32(a,uint32(k)+12)
if af==ae{ag=ae
goto p
}
bF= *_i64(a,uint32(k))
bG= *_i64(a,uint32(ac))
if bF!=bG{k=af
goto o
}
ag=k
p:bH= *_i64(a,uint32(k))
bI= *_i64(a,uint32(ac))
if bH==bI{goto q
}
ah=ag
r:n=ah
s:if n==0{goto t
}
ak= *_i32(a,uint32(n)+8)
a0= *_i32(a,uint32(ak)+4)
a1= *_i32(a,uint32(l1)+4)
if a0!=a1{goto b
}
b=ak
u:a2= *_i32(a,uint32(b)+36)
if a2==0{goto v
}
ao=0
a8= *_i32(a,uint32(b)+32)
a9= *_i32(a,uint32(l1)+12)
ba= *_i32(a,uint32(l0)+12)
bb= *_i32(a,uint32(ba)+72)
bc=m.T0[bb].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,22,ao,a8+a9,f,ao,e+260)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc<=0{goto d
}
be= *_i32(a,uint32(e)+260)
if be!=f{goto d
}
o= *_i32(a,uint32(l1)+12)
if f<=8{goto w
}
bj= *_i32(a,uint32(b)+36)
O=3
as=bj+o>>(uint(O)%32)
bk=int32(*_u8(a,uint32(as)))
bl=int32(*_u8(a,uint32(o&7)+uint32(_consts[55])))
bm=bk|bl
*_u8(a,uint32(as))=uint8(bm)
at= *_i32(a,uint32(l1)+12)
au=1
av=at>>(uint(O)%32)+au
aw=f+at
ax=(aw-au)>>(uint(O)%32)
if av<ax{goto x
}
aC=aw
aD=ax
y:bq= *_i32(a,uint32(b)+36)
aE=bq+aD
br=int32(*_u8(a,uint32(aE)))
bs=int32(*_u8(a,uint32(aC&7)+uint32(_consts[56])))
bt=br|bs
*_u8(a,uint32(aE))=uint8(bt)
g:Q= *_i32(a,uint32(l1)+4)
if Q==0{goto d
}
R= *_i32(a,uint32(b)+36)
S=(Q-1)>>3
bu=int32(*_u8(a,uint32(R+S)))
bv=int32(*_u8(a,uint32(Q&7)+uint32(_consts[56])))
if bu!=bv{goto h
}
if 0<S{goto z
}
A:Fn18829(m,R,9123273,690)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(b)+36)=0
h:if n!=0{q=r
goto c
}
c=Fn16304(m,e+264,b)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if c!=0{goto B
}
C:if b!=0{goto i
}
b:q= -1
c:m.G0=e+272
return q
l:Z=X
goto m
n:n=0
goto s
q:ah=k
goto r
t:L= *_i32(a,uint32(l1)+4)
l=Fn18827(m,40,9123273,76)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if l==0{d=0
goto f
}
if L==0{N=0
goto j
}
ai=Fn18826(m,L,9123273,80)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if ai!=0{N=ai
goto j
}
Fn18829(m,l,9123273,81)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
d=0
f:if d==0{goto b
}
bJ= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(d)+8)=bJ
bK= *_i64(a,uint32(l1))
*_i64(a,uint32(d))=bK
bL= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(d)+16)=bL
bM= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(d)+24)=bM
*_i32(a,uint32(d)+12)=0
aZ= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+16)=aZ
b=d
goto u
a:return 0
j: *_i32(a,uint32(l)+32)=N
aj=Fn18827(m,int32(uint32(L+7)>>3),9123273,91)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aj!=0{*_i32(a,uint32(l)+36)=aj
d=l
goto f
}
Fn18829(m,N,9123273,93)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn18829(m,l,9123273,94)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
d=0
goto f
i:bA= *_i32(a,uint32(b)+32)
Fn18829(m,bA,9123273,109)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *_i32(a,uint32(b)+36)
Fn18829(m,bC,9123273,110)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Fn18829(m,b,9123273,111)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto b
d:if n!=0{goto b
}
if b==0{goto b
}
goto i
v:s=f
D:al=256
if uint32(al)<=uint32(s){goto E
}
am=s
F:a3= *_i32(a,uint32(l0)+12)
a4= *_i32(a,uint32(a3)+72)
a5=m.T0[a4].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,22,0,e,am,0,e+260)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5<=0{goto d
}
a7= *_i32(a,uint32(e)+260)
an=s-a7
if an!=0{s=an
goto D
}
q=r
goto c
E:am=al
goto F
w:if o+f<=o{goto g
}
t=o
G:bf= *_i32(a,uint32(b)+36)
ap=bf+t>>3
bg=int32(*_u8(a,uint32(ap)))
aq=1
bh=int32(int64(bg)|int64(aq<<(uint(t&7)%32)))
*_u8(a,uint32(ap))=uint8(bh)
ar=t+aq
bi= *_i32(a,uint32(l1)+12)
if ar<bi+f{t=ar
goto G
}
goto g
x:P=av
H:bn= *_i32(a,uint32(b)+36)
bo=255
*_u8(a,uint32(bn+P))=uint8(bo)
ay=1
az=P+ay
bp= *_i32(a,uint32(l1)+12)
aA=bp+f
aB=(aA-ay)>>3
if az<aB{P=az
goto H
}
aC=aA
aD=aB
goto y
z:T=S+1
I:bw=int32(*_u8(a,uint32(T+R-2)))
if bw!=255{goto h
}
aF=T-1
if 2<=aF{T=aF
goto I
}
goto A
B:bz= *_i32(a,uint32(l0)+940)
U= *_i32(a,uint32(bz)+272)
u= *_i32(a,uint32(U))
if u!=0{goto J
}
*_i32(a,uint32(U))=c
p=c
e:if p!=0{q=r
goto c
}
goto C
K: *_i32(a,uint32(c)+12)=0
*_i32(a,uint32(v)+12)=c
p=c
goto e
k: *_i32(a,uint32(c)+12)=aJ
if V==0{goto L
}
*_i32(a,uint32(V)+12)=c
p=c
goto e
M:v=u
aH=aG
N:if aH==0{goto O
}
w= *_i32(a,uint32(v)+12)
if w==0{goto K
}
i= *_i64(a,uint32(w))
E=56
F=65280
G=40
H=16711680
I=24
J=4278190080
K=8
aM=i<<(uint(E)%64)|i&F<<(uint(G)%64)|(i&H<<(uint(I)%64)|i&J<<(uint(K)%64))|(int64(uint64(i)>>(uint(K)%64))&J|int64(uint64(i)>>(uint(I)%64))&H|(int64(uint64(i)>>(uint(G)%64))&F|int64(uint64(i)>>(uint(E)%64))))
j= *_i64(a,uint32(c))
aN=j<<(uint(E)%64)|j&F<<(uint(G)%64)|(j&H<<(uint(I)%64)|j&J<<(uint(K)%64))|(int64(uint64(j)>>(uint(K)%64))&J|int64(uint64(j)>>(uint(I)%64))&H|(int64(uint64(j)>>(uint(G)%64))&F|int64(uint64(j)>>(uint(E)%64))))
aI=base.B2i32(uint64(aN)<uint64(aM))-base.B2i32(uint64(aM)<uint64(aN))
if aI<=0{v=w
aH=aI
goto N
}
V=v
aJ=w
goto k
J:g= *_i64(a,uint32(u))
x=56
y=65280
z=40
A=16711680
B=24
C=4278190080
D=8
aK=g<<(uint(x)%64)|g&y<<(uint(z)%64)|(g&A<<(uint(B)%64)|g&C<<(uint(D)%64))|(int64(uint64(g)>>(uint(D)%64))&C|int64(uint64(g)>>(uint(B)%64))&A|(int64(uint64(g)>>(uint(z)%64))&y|int64(uint64(g)>>(uint(x)%64))))
h= *_i64(a,uint32(c))
aL=h<<(uint(x)%64)|h&y<<(uint(z)%64)|(h&A<<(uint(B)%64)|h&C<<(uint(D)%64))|(int64(uint64(h)>>(uint(D)%64))&C|int64(uint64(h)>>(uint(B)%64))&A|(int64(uint64(h)>>(uint(z)%64))&y|int64(uint64(h)>>(uint(x)%64))))
aG=base.B2i32(uint64(aL)<uint64(aK))-base.B2i32(uint64(aK)<uint64(aL))
if aG<=0{goto M
}
V=0
aJ=u
goto k
O:p=0
goto e
L: *_i32(a,uint32(U))=c
p=c
goto e
}
func Fn17835(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,h,K int32
var q,g,av,v,aw,b,L,ax,f,ay,i,az,n,aA,k,aB int32
var l,aC,j,aD,o,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO int32
var aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4 int32
var a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk int32
var bl,bm,N,bn,O,w,bo,r,P,s,x,y,Q,R,bp,bq int32
var z,A,B,S,br,bs,C,bt,bu,T,U,bv,bw,V,W,bx int32
var by,bz,bA,X,bB,bC,bD,bE,bF,bG,bH,Y,bI,bJ,bK,bL int32
var bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1 int32
var b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,Z,cf,cg int32
var ch,ci,cj,c,d,aa,ck,ab,D,cl,t,ac,u,E,F,ad int32
var ae,cm,cn,G,H,I,af,co,cp,J,cq,cr,ag,ah,cs,p int32
var ct int32
e=0
ai=m.G0
aj=m.G4
if ai-aj<65536{goto l
}
ak=m.G0
m.G0=ak-32
if l2==l3{goto m
}
an=Fn17777(m,l0,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto n
}
ar=Fn17777(m,l0,l3)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto o
}
h= *_i32(a,uint32(l0)+40)
K= *_i32(a,uint32(l0))
q= *_i32(a,uint32(K)+132)
g= *_i32(a,uint32(K)+128)
if l4!=0{b=l4
L=0
goto d
}
av= *_i32(a,uint32(l0)+104)
v=Fn17281(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if v!=0{b=v
L=v
goto d
}
p=0
c:ct=m.G0
m.G0=ct+32
return p
l:base.Wasm_trap_unreachable()
for{}
m:al=Fn17779(m,l0,l1,l2,l4)
a=m.M
am=m.ExcPending
if am==0{p=al
goto c
}
a:return 0
n:ap=Fn17760(m,l1,l3)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
p=ap
goto c
o:at=Fn17760(m,l1,l2)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
p=at
goto c
d:Fn17286(m,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
f=Fn17288(m,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
i=Fn17288(m,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
n=Fn17288(m,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
k=Fn17288(m,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
l=Fn17288(m,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
j=Fn17288(m,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
o=Fn17288(m,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if o==0{c=b
d=e
goto b
}
aF= *_i32(a,uint32(l3)+20)
if aF!=0{goto p
}
aM= *_i32(a,uint32(l3)+16)
aN=m.T0[q].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,f,aM,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{c=b
d=e
goto b
}
aP= *_i32(a,uint32(l2)+8)
aQ=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,i,aP,f,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{c=b
d=e
goto b
}
aS= *_i32(a,uint32(l3)+16)
aT=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,f,f,aS,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{c=b
d=e
goto b
}
aV= *_i32(a,uint32(l2)+12)
aW=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,n,aV,f,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{c=b
d=e
goto b
}
q:aY= *_i32(a,uint32(l2)+20)
if aY!=0{goto r
}
a5= *_i32(a,uint32(l2)+16)
a6=m.T0[q].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,f,a5,b)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6==0{c=b
d=e
goto b
}
a8= *_i32(a,uint32(l3)+8)
a9=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,k,a8,f,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{c=b
d=e
goto b
}
bb= *_i32(a,uint32(l2)+16)
bc=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,f,f,bb,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc==0{c=b
d=e
goto b
}
be= *_i32(a,uint32(l3)+12)
bf=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l,be,f,b)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf==0{c=b
d=e
goto b
}
s:bh=Fn17358(m,j,i,k,h)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh==0{c=b
d=e
goto b
}
bj=Fn17358(m,o,n,l,h)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{c=b
d=e
goto b
}
bl= *_i32(a,uint32(j)+4)
if bl==0{goto t
}
bx=Fn17355(m,i,i,k,h)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx==0{c=b
d=e
goto b
}
bz=Fn17355(m,n,n,l,h)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz==0{c=b
d=e
goto b
}
X= *_i32(a,uint32(l3)+20)
bB= *_i32(a,uint32(l2)+20)
if bB!=0{goto u
}
Y= *_i32(a,uint32(l2)+16)
if X!=0{goto v
}
bK= *_i32(a,uint32(l3)+16)
bL=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,f,Y,bK,b)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL==0{c=b
d=e
goto b
}
e:bN= *_i32(a,uint32(l1)+16)
bO=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,bN,f,j,b)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO==0{c=b
d=e
goto b
}
w: *_i32(a,uint32(l1)+20)=0
bQ=m.T0[q].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,f,o,b)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ==0{c=b
d=e
goto b
}
bS=m.T0[q].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l,j,b)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS==0{c=b
d=e
goto b
}
bU=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,k,i,l,b)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bU==0{c=b
d=e
goto b
}
bW= *_i32(a,uint32(l1)+8)
bX=Fn17358(m,bW,f,k,h)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX==0{c=b
d=e
goto b
}
bZ= *_i32(a,uint32(l1)+8)
b0=Fn17361(m,f,bZ,h)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if b0==0{c=b
d=e
goto b
}
b2=Fn17358(m,f,k,f,h)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2==0{c=b
d=e
goto b
}
b4=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,f,f,o,b)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4==0{c=b
d=e
goto b
}
b6=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,j,l,j,b)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6==0{c=b
d=e
goto b
}
b8=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,i,n,j,b)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8==0{c=b
d=e
goto b
}
ca=Fn17358(m,f,f,i,h)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ca==0{c=b
d=e
goto b
}
cc= *_i32(a,uint32(f)+4)
if cc<=0{goto x
}
cd= *_i32(a,uint32(f))
ce= *_i32(a,uint32(cd))
Z=ce&1
y:if Z!=0{goto z
}
A:ch= *_i32(a,uint32(l1)+12)
ci=Fn17386(m,ch,f)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
c=b
d=base.B2i32(ci!=0)
b:if c!=0{goto B
}
f:Fn17285(m,L)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
p=d
goto c
p:aG= *_i32(a,uint32(l2)+8)
aH=Fn17312(m,i,aG)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{c=b
d=e
goto b
}
aJ= *_i32(a,uint32(l2)+12)
aK=Fn17312(m,n,aJ)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK!=0{goto q
}
c=b
d=e
goto b
r:aZ= *_i32(a,uint32(l3)+8)
a0=Fn17312(m,k,aZ)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{c=b
d=e
goto b
}
a2= *_i32(a,uint32(l3)+12)
a3=Fn17312(m,l,a2)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!=0{goto s
}
c=b
d=e
goto b
t:bm= *_i32(a,uint32(o)+4)
if bm!=0{V= *_i32(a,uint32(l1)+16)
W=0
*_i32(a,uint32(V)+4)=W
*_i32(a,uint32(V)+12)=W
*_i32(a,uint32(l1)+20)=0
c=b
d=1
goto b
}
if b!=0{goto C
}
g:bv=Fn17779(m,l0,l1,l2,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
c=0
d=bv
goto b
C:N= *_i32(a,uint32(b)+36)
if N!=0{goto D
}
bn= *_i32(a,uint32(b)+24)
O=bn-1
*_i32(a,uint32(b)+24)=O
w= *_i32(a,uint32(b)+32)
bo= *_i32(a,uint32(b)+20)
r= *_i32(a,uint32(bo+O<<2))
if uint32(w)<=uint32(r){goto h
}
P= *_i32(a,uint32(b)+12)
s=w-r
*_i32(a,uint32(b)+12)=P-s
x=1
y=(P-x)&15
if s&x==0{z=s
A=y
goto i
}
Q=1
R=s-Q
if y!=0{z=R
A=y-Q
goto i
}
bp= *_i32(a,uint32(b)+4)
bq= *_i32(a,uint32(bp)+320)
*_i32(a,uint32(b)+4)=bq
z=R
A=15
i:if w==r+x{goto h
}
B=A
S=z
E:if B==0{goto F
}
C=B-1
G:if C!=0{goto H
}
bt= *_i32(a,uint32(b)+4)
bu= *_i32(a,uint32(bt)+320)
*_i32(a,uint32(b)+4)=bu
T=15
I:U=S-2
if U!=0{B=T
S=U
goto E
}
h: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=r
goto g
D: *_i32(a,uint32(b)+36)=N-1
goto g
F:br= *_i32(a,uint32(b)+4)
bs= *_i32(a,uint32(br)+320)
*_i32(a,uint32(b)+4)=bs
C=15
goto G
H:T=C-1
goto I
u:if X!=0{goto J
}
bF= *_i32(a,uint32(l3)+16)
bG=Fn17312(m,f,bF)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG!=0{goto e
}
c=b
d=e
goto b
J:bC= *_i32(a,uint32(l1)+16)
bD=Fn17312(m,bC,j)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD!=0{goto w
}
c=b
d=e
goto b
v:bI=Fn17312(m,f,Y)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI!=0{goto e
}
c=b
d=e
goto b
x:Z=0
goto y
z:cf=Fn17348(m,f,f,h)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf==0{c=b
d=e
goto b
}
goto A
B:aa= *_i32(a,uint32(c)+36)
if aa!=0{goto K
}
ck= *_i32(a,uint32(c)+24)
ab=ck-1
*_i32(a,uint32(c)+24)=ab
D= *_i32(a,uint32(c)+32)
cl= *_i32(a,uint32(c)+20)
t= *_i32(a,uint32(cl+ab<<2))
if uint32(D)<=uint32(t){goto j
}
ac= *_i32(a,uint32(c)+12)
u=D-t
*_i32(a,uint32(c)+12)=ac-u
E=1
F=(ac-E)&15
if u&E==0{G=u
H=F
goto k
}
ad=1
ae=u-ad
if F!=0{G=ae
H=F-ad
goto k
}
cm= *_i32(a,uint32(c)+4)
cn= *_i32(a,uint32(cm)+320)
*_i32(a,uint32(c)+4)=cn
G=ae
H=15
k:if D==t+E{goto j
}
I=H
af=G
L:if I==0{goto M
}
J=I-1
N:if J!=0{goto O
}
cq= *_i32(a,uint32(c)+4)
cr= *_i32(a,uint32(cq)+320)
*_i32(a,uint32(c)+4)=cr
ag=15
P:ah=af-2
if ah!=0{I=ag
af=ah
goto L
}
j: *_i32(a,uint32(c)+40)=0
*_i32(a,uint32(c)+32)=t
goto f
K: *_i32(a,uint32(c)+36)=aa-1
goto f
M:co= *_i32(a,uint32(c)+4)
cp= *_i32(a,uint32(co)+320)
*_i32(a,uint32(c)+4)=cp
J=15
goto N
O:ag=J-1
goto P
}
func Fn18134(m*base.Module,l0 int32)int32{a:=m.M
var c2,C,d,c3,a3,k,c4,ad,ae,af,c5,a4,c6,ag,D,a5 int32
var a6,a7,ah,a8,a9,ai,aj,ba,bb,ak,al,bc,am,an,bd,ao int32
var ap,be,bf,bg,bh,bi,bj,bk,bl,c7,aq,bm,bn,ar,bo,as int32
var at,bp,au,av,bq,aw,ax,br,bs,ay,c8,c9,bt,da,db,dc int32
var q,dd,b,de,df,e,dg,r,dh,i,l,az,di,c,bu,bv int32
var E,F,dj,dk,n,o,f,aA,bw,aB,bx,s,t,by,bz,aC int32
var bA,bB,aD,bC,bD,bE,bF,bG,G,dl,bH,aE,bI,aF,bJ,aG int32
var bK,bL,bM,bN,bO,H,bP,dm,I,bQ,bR,aH,aI,J,bS,bT int32
var dn,K,bU,bV,do,L,bW,bX,bY,bZ,u,b0,dp,N,b1,aJ int32
var aK,O,b2,b3,dq,P,b4,b5,dr,Q,b6,b7,b8,j,b9,v int32
var ds,ca,aL,R,dt,w,cb,cc,cd,du,dv,aM,aN,ce,cf,cg int32
var ch,ci,S,T,x,y,cj,ck,aO,U,dw,z,cl,cm,cn,dx int32
var dy,aP,aQ,co,cp,cq,cr,cs,V,W,dz,dA,dB,dC,dD,ct int32
var dE,dF,dG,dH,aR,dI,dJ,cu,dK,dL,dM,dN,dO,dP,cv,dQ int32
var dR,dS,dT,aS,dU,p,cw,cx,aT,X,dV,A,cy,cz,cA,dW int32
var dX,aU,aV,cB,cC,cD,cE,cF,Y,Z,cG,dY,aa,dZ,cH,d0 int32
var d1,d2,d3,d4,cI,d5,cJ,d6,g,cK,d7,cL,aW,d8,ab,cM int32
var ac,aX,aY,cN,cO,d9,ea,aZ,a0,a1,cP,eb,ec,a2,ed,ee int32
var cQ,cR,ef,B,h,eg,eh,cS,ei,ej,ek,cT,el,em,en,cU int32
var eo,ep,eq,cV,er,es,et,cW,eu,ev,ew,cX,ex,ey,ez,cY int32
var eA,eB,eC,cZ,eD,eE,eF,c0,eG,c1 int32
_=ds
c2=m.G0
C=c2-16
m.G0=C
d=C+12
if l0==0{goto x
}
c3= *_i32(a,uint32(l0)+36)
a3=c3
y: *_i32(a,uint32(d))=0
k= *_i32(a,uint32(l0)+8)
if k!=0{goto z
}
A: *_i32(a,uint32(d))=9
B=1
d:if B!=0{goto B
}
c1=0
C:m.G0=C+16
return c1
x:a3=0
goto y
D:if a3!=0{B=1
goto d
}
ad=0
ae= *_i32(a,uint32(k)+4)
af=ae-1
c5=int32(*_u8(a,uint32(k)+16))
if c5&4!=0{goto E
}
if ae==0{goto F
}
c7= *_i32(a,uint32(k))
aq= *_i32(a,uint32(c7+af<<2))
bm=0
bn=16
ar=int32(uint32(aq)>>(uint(bn)%32))
if ar!=0{goto G
}
bo=bm
H:if ar!=0{goto I
}
as=aq
J:at=int32(uint32(as)>>8)
if at!=0{goto K
}
bp=0
L:if at!=0{goto M
}
au=as
N:av=int32(uint32(au)>>4)
if av!=0{goto O
}
bq=0
P:if av!=0{goto Q
}
aw=au
R:ax=int32(uint32(aw)>>2)
if ax!=0{goto S
}
br=0
T:if ax!=0{goto U
}
bs=aw
V:ay=af<<5|base.B2i32(aq!=bm)|bo|bp|bq|br+base.B2i32(1<uint32(bs))
l:if 32769<=ay{goto W
}
db=Fn18133(m,l0,d)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if db==0{B=0
goto d
}
q=0
dd= *_i32(a,uint32(l0)+96)
b=Fn17281(m,dd)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if b==0{g=q
goto b
}
Fn17286(m,b)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
e=Fn17288(m,b)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
r=Fn17288(m,b)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if r==0{g=q
goto b
}
i= *_i32(a,uint32(l0)+12)
if i==0{goto h
}
l= *_i32(a,uint32(l0)+8)
az=0
di=m.G0
c=di-16
if i!=0{goto X
}
bu=az
Y:if bu==0{goto Z
}
E= *_i32(a,uint32(i))
F= *_i32(a,uint32(l))
dj=int32(*_u8(a,uint32(l)+16))
if dj&4==0{goto aa
}
ab:n= *_i32(a,uint32(l)+4)
o= *_i32(a,uint32(i)+4)
if n<o{goto ac
}
f=o
ad:if f<=0{H=az
goto ae
}
aA=F
bw=az
aB=E
bx=f
af:s= *_i32(a,uint32(aA))
t= *_i32(a,uint32(aB))
by=s^t
bz=31
aC=(s-t^t|by^s)>>(uint(bz)%32)
*_i32(a,uint32(c)+12)=aC
bA= -1
bB=aC^bA
*_i32(a,uint32(c)+12)=bB
aD=(t^(s^(t-s)|by))>>(uint(bz)%32)
*_i32(a,uint32(c)+12)=aD
bC=aD^bA
*_i32(a,uint32(c)+12)=bC
bD=1
bE=bC&(aC|bw&bB)|aD&bD
bF=4
bG=bx-bD
if bG!=0{aA=aA+bF
bw=bE
aB=aB+bF
bx=bG
goto af
}
H=bE
ae:if n<=o{u=H
goto m
}
bP=n-f
if bP&1!=0{goto ag
}
aH=H
aI=f
ah:if bP==1{u=aH
goto m
}
J=F+aI<<2
bS=n-aI
bT=aH
ai:dn= *_i32(a,uint32(J))
if dn!=0{goto aj
}
K= -1
ak: *_i32(a,uint32(c)+12)=K
bU= -1
bV=K^bU
*_i32(a,uint32(c)+12)=bV
do= *_i32(a,uint32(J+4))
if do!=0{goto al
}
L=bU
am: *_i32(a,uint32(c)+12)=L
bW=L^ -1
*_i32(a,uint32(c)+12)=bW
bX=1
bY=bW&bX|L&(bV&bX|bT&K)
bZ=bS-2
if bZ!=0{J=J+8
bS=bZ
bT=bY
goto ai
}
u=bY
m:if o<=n{j=u
goto c
}
b0=o-f
if b0&1!=0{goto an
}
aJ=u
aK=f
ao:if b0==1{j=aJ
goto c
}
O=E+aK<<2
b2=o-aK
b3=aJ
ap:dq= *_i32(a,uint32(O))
if dq!=0{goto aq
}
P= -1
ar: *_i32(a,uint32(c)+12)=P
b4= -1
b5=P^b4
*_i32(a,uint32(c)+12)=b5
dr= *_i32(a,uint32(O+4))
if dr!=0{goto as
}
Q=b4
at: *_i32(a,uint32(c)+12)=Q
b6=Q^ -1
*_i32(a,uint32(c)+12)=b6
b7=b6|Q&(b5|b3&P)
b8=b2-2
if b8!=0{O=O+8
b2=b8
b3=b7
goto ap
}
j=b7
c:b9=j
au:if b9<=0{goto av
}
v= *_i32(a,uint32(l0)+16)
ds=24142280
if v==0{goto aw
}
aL= *_i32(a,uint32(v)+12)
if aL!=0{goto ax
}
R=1
ay:dt= *(*int32)(unsafe.Add(a,_consts[57]))
if aL!=dt{S=R
goto e
}
w= *_i32(a,uint32(v)+4)
cb= *(*int32)(unsafe.Add(a,_consts[58]))
if cb<w{S=R
goto e
}
if aL!=0{goto az
}
cc= -1
aA:if w<cb{goto n
}
if w<=0{goto aB
}
cd=w<<2-4
du= *_i32(a,uint32(v))
dv= *(*int32)(unsafe.Add(a,_consts[59]))
aM=cd+du
aN=dv+cd
ce=w+1
aC:cf= *_i32(a,uint32(aM))
cg= *_i32(a,uint32(aN))
if uint32(cg)<uint32(cf){S=R
goto e
}
if uint32(cf)<uint32(cg){goto n
}
ch=4
ci=ce-1
if 2<=ci{aM=aM-ch
aN=aN-ch
ce=ci
goto aC
}
T=0
i:if T<=0{goto o
}
x= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(l0)+8)
if y!=0{goto aD
}
cj=0
aE:if cj==0{goto aF
}
aO= *_i32(a,uint32(x)+12)
if aO!=0{goto aG
}
U=1
aH:dw= *_i32(a,uint32(y)+12)
if aO!=dw{V=U
goto f
}
z= *_i32(a,uint32(x)+4)
cl= *_i32(a,uint32(y)+4)
if cl<z{V=U
goto f
}
if aO!=0{goto aI
}
cm= -1
aJ:if z<cl{goto p
}
if z<=0{goto aK
}
cn=z<<2-4
dx= *_i32(a,uint32(x))
dy= *_i32(a,uint32(y))
aP=cn+dx
aQ=dy+cn
co=z+1
aL:cp= *_i32(a,uint32(aP))
cq= *_i32(a,uint32(aQ))
if uint32(cq)<uint32(cp){V=U
goto f
}
if uint32(cp)<uint32(cq){goto p
}
cr=4
cs=co-1
if 2<=cs{aP=aP-cr
aQ=aQ-cr
co=cs
goto aL
}
W=0
j:if 0<=W{goto o
}
dz= *_i32(a,uint32(l0)+16)
dA= *_i32(a,uint32(l0)+12)
dB= *_i32(a,uint32(l0)+8)
dC=Fn17298(m,e,dz,dA,dB,b)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if dC==0{g=q
goto b
}
ct=0
dE= *_i32(a,uint32(e)+4)
if dE!=1{aR=ct
goto q
}
dF= *_i32(a,uint32(e))
dG= *_i32(a,uint32(dF))
if dG!=1{aR=ct
goto q
}
dH= *_i32(a,uint32(e)+12)
aR=base.B2i32(dH==0)
q:if aR!=0{goto aM
}
o:dI= *_i32(a,uint32(d))
*_i32(a,uint32(d))=dI|8
aM:dJ= *_i32(a,uint32(l0)+12)
cu=Fn18132(m,dJ,b,0)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if cu<0{g=q
goto b
}
if cu==0{goto aN
}
aO:dM= *_i32(a,uint32(l0)+8)
dN= *_i32(a,uint32(l0)+12)
dO=Fn17297(m,e,r,dM,dN,b)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
if dO==0{g=q
goto b
}
cv=0
dQ= *_i32(a,uint32(r)+4)
if dQ!=1{aS=cv
goto r
}
dR= *_i32(a,uint32(r))
dS= *_i32(a,uint32(dR))
if dS!=1{aS=cv
goto r
}
dT= *_i32(a,uint32(r)+12)
aS=base.B2i32(dT==0)
r:if aS==0{goto aP
}
aQ:p= *_i32(a,uint32(l0)+20)
if p==0{goto h
}
if e!=0{goto aR
}
cw=0
aS:if cw==0{goto aT
}
aT= *_i32(a,uint32(p)+12)
if aT!=0{goto aU
}
X=1
aV:dV= *_i32(a,uint32(e)+12)
if aT!=dV{Y=X
goto g
}
A= *_i32(a,uint32(p)+4)
cy= *_i32(a,uint32(e)+4)
if cy<A{Y=X
goto g
}
if aT!=0{goto aW
}
cz= -1
aX:if A<cy{goto s
}
if A<=0{goto aY
}
cA=A<<2-4
dW= *_i32(a,uint32(p))
dX= *_i32(a,uint32(e))
aU=cA+dW
aV=dX+cA
cB=A+1
aZ:cC= *_i32(a,uint32(aU))
cD= *_i32(a,uint32(aV))
if uint32(cD)<uint32(cC){Y=X
goto g
}
if uint32(cC)<uint32(cD){goto s
}
cE=4
cF=cB-1
if 2<=cF{aU=aU-cE
aV=aV-cE
cB=cF
goto aZ
}
Z=0
k:if Z==0{goto h
}
cG=64
a0:dY= *_i32(a,uint32(d))
*_i32(a,uint32(d))=cG|dY
h:aa=0
dZ= *_i32(a,uint32(l0)+8)
cH=Fn18132(m,dZ,b,aa)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if cH<0{g=aa
goto b
}
if cH!=0{goto a1
}
cJ=1
a2:d6= *_i32(a,uint32(d))
*_i32(a,uint32(d))=cJ|d6
a3:g=1
b:if b!=0{goto a4
}
t:Fn17285(m,b)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
B=g
goto d
z:c4= *_i32(a,uint32(l0)+16)
if c4!=0{goto D
}
goto A
E:a4= *_i32(a,uint32(k)+8)
if 0<a4{goto a5
}
bk=ad
a6:if ae!=0{goto a7
}
bl=0
a8:ay=bl
goto l
a5:c6= *_i32(a,uint32(k))
ag=c6
D=af
a5=ad
a6=a4
a7=ad
a9:if D!=0{goto ba
}
ah= -1
bb:a8=0
a9=16
ai= *_i32(a,uint32(ag))
aj=int32(uint32(ai)>>(uint(a9)%32))
if aj!=0{goto bc
}
ba=a8
bd:bb=0
if aj!=0{goto be
}
ak=ai
bf:al=int32(uint32(ak)>>8)
if al!=0{goto bg
}
bc=bb
bh:if al!=0{goto bi
}
am=ak
bj:an=int32(uint32(am)>>4)
if an!=0{goto bk
}
bd=0
bl:if an!=0{goto bm
}
ao=am
bn:ap=int32(uint32(ao)>>2)
if ap!=0{goto bo
}
be=0
bp:if ap!=0{goto bq
}
bf=ao
br:if D!=0{goto bs
}
bg=ba|base.B2i32(ai!=bb)|bc|bd|be+base.B2i32(1<uint32(bf))
bt:bh=(ah^-1)&32+a5+bg
bi=1
bj=a6-bi
if bj!=0{ag=ag+4
D=D-bi
a5=bh
a6=bj
a7=ah
goto a9
}
bk=bh
goto a6
ba:ah=a7
goto bb
bc:ba=a9
goto bd
be:ak=aj
goto bf
bg:bc=8
goto bh
bi:am=al
goto bj
bk:bd=4
goto bl
bm:ao=an
goto bn
bo:be=2
goto bp
bq:bf=ap
goto br
bs:bg=a8
goto bt
a7:bl=bk
goto a8
F:ay=0
goto l
G:bo=bn
goto H
I:as=ar
goto J
K:bp=8
goto L
M:au=at
goto N
O:bq=4
goto P
Q:aw=av
goto R
S:br=2
goto T
U:bs=ax
goto V
W:Fn17928(m)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
Fn17929(m,9128153,171,8810477)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
bt=0
Fn17930(m,5,103,bt,bt)
a=m.M
da=m.ExcPending
if da==0{*_i32(a,uint32(d))=257
B=0
goto d
}
a:return 0
X:bu=l
goto Y
Z:bv=0
b9=base.B2i32(i==bv)-base.B2i32(l==bv)
goto au
bu:G= *_i32(a,uint32(l)+4)
dl= *_i32(a,uint32(i)+4)
bH=G-dl
if bH!=0{j=bH
goto c
}
aE=0
if G<=aE{j=aE
goto c
}
bI=G<<2-4
aF=bI+E
bJ=G+1
aG=F+bI
bv:bK= *_i32(a,uint32(aG))
bL= *_i32(a,uint32(aF))
if bK==bL{goto bw
}
if uint32(bL)<uint32(bK){goto bx
}
bO= -1
by:j=bO
goto c
aa:dk=int32(*_u8(a,uint32(i)+16))
if dk&4==0{goto bu
}
goto ab
ac:f=n
goto ad
bw:bM=4
bN=bJ-1
if 2<=bN{aF=aF-bM
bJ=bN
aG=aG-bM
goto bv
}
j=aE
goto c
bx:bO=1
goto by
ag:dm= *_i32(a,uint32(F+f<<2))
if dm!=0{goto bz
}
I= -1
bA: *_i32(a,uint32(c)+12)=I
bQ=I^ -1
*_i32(a,uint32(c)+12)=bQ
bR=1
aH=bQ&bR|I&H
aI=f+bR
goto ah
bz:I=0
goto bA
aj:K=0
goto ak
al:L=0
goto am
an:dp= *_i32(a,uint32(E+f<<2))
if dp!=0{goto bB
}
N= -1
bC: *_i32(a,uint32(c)+12)=N
b1=N^ -1
*_i32(a,uint32(c)+12)=b1
aJ=b1|N&u
aK=f+1
goto ao
bB:N=0
goto bC
aq:P=0
goto ar
as:Q=0
goto at
av:cG=32
goto a0
aw:if v!=0{goto bD
}
ca=1
bE:T=ca
goto i
bD:ca= -1
goto bE
ax:R= -1
goto ay
e:T=S
goto i
az:cc=1
goto aA
n:S=cc
goto e
aB:T=0
goto i
aD:cj=x
goto aE
aF:if x!=0{goto bF
}
ck=base.B2i32(y!=0)
bG:W=ck
goto j
bF:ck= -1
goto bG
aG:U= -1
goto aH
f:W=V
goto j
aI:cm=1
goto aJ
p:V=cm
goto f
aK:W=0
goto j
aN:dL= *_i32(a,uint32(d))
*_i32(a,uint32(d))=dL|16
goto aO
aP:dU= *_i32(a,uint32(d))
*_i32(a,uint32(d))=dU|32
goto aQ
aR:cw=p
goto aS
aT:if p!=0{goto bH
}
cx=base.B2i32(e!=0)
bI:Z=cx
goto k
bH:cx= -1
goto bI
aU:X= -1
goto aV
g:Z=Y
goto k
aW:cz=1
goto aX
s:Y=cz
goto g
aY:Z=0
goto k
a1:d1= *_i32(a,uint32(l0)+12)
if d1!=0{goto a3
}
d2= *_i32(a,uint32(l0)+8)
d3=Fn17386(m,e,d2)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if d3==0{g=aa
goto b
}
cI=Fn18132(m,e,b,0)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if cI<0{g=aa
goto b
}
if cI!=0{g=1
goto b
}
cJ=2
goto a2
a4:cK= *_i32(a,uint32(b)+36)
if cK!=0{goto bJ
}
d7= *_i32(a,uint32(b)+24)
cL=d7-1
*_i32(a,uint32(b)+24)=cL
aW= *_i32(a,uint32(b)+32)
d8= *_i32(a,uint32(b)+20)
ab= *_i32(a,uint32(d8+cL<<2))
if uint32(aW)<=uint32(ab){goto u
}
cM= *_i32(a,uint32(b)+12)
ac=aW-ab
*_i32(a,uint32(b)+12)=cM-ac
aX=1
aY=(cM-aX)&15
if ac&aX==0{aZ=ac
a0=aY
goto v
}
cN=1
cO=ac-cN
if aY!=0{aZ=cO
a0=aY-cN
goto v
}
d9= *_i32(a,uint32(b)+4)
ea= *_i32(a,uint32(d9)+320)
*_i32(a,uint32(b)+4)=ea
aZ=cO
a0=15
v:if aW==ab+aX{goto u
}
a1=a0
cP=aZ
bK:if a1==0{goto bL
}
a2=a1-1
bM:if a2!=0{goto bN
}
ed= *_i32(a,uint32(b)+4)
ee= *_i32(a,uint32(ed)+320)
*_i32(a,uint32(b)+4)=ee
cQ=15
bO:cR=cP-2
if cR!=0{a1=cQ
cP=cR
goto bK
}
u: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=ab
goto t
bJ: *_i32(a,uint32(b)+36)=cK-1
goto t
bL:eb= *_i32(a,uint32(b)+4)
ec= *_i32(a,uint32(eb)+320)
*_i32(a,uint32(b)+4)=ec
a2=15
goto bM
bN:cQ=a2-1
goto bO
B:h= *_i32(a,uint32(C)+12)
if h&8!=0{goto bP
}
bQ:if h&16!=0{goto bR
}
bS:if h&32!=0{goto bT
}
bU:if h&64!=0{goto bV
}
bW:if h&4!=0{goto bX
}
bY:if h&1!=0{goto bZ
}
b0:if h&2!=0{goto b1
}
b2:if h&128!=0{goto b3
}
b4:if h&256!=0{goto b5
}
w:c1=base.B2i32(h==0)
goto C
bP:Fn17928(m)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
Fn17929(m,9128153,128,8430252)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
cS=0
Fn17930(m,5,120,cS,cS)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
goto bQ
bR:Fn17928(m)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
Fn17929(m,9128153,130,8430252)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
cT=0
Fn17930(m,5,119,cT,cT)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
goto bS
bT:Fn17928(m)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
Fn17929(m,9128153,132,8430252)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
cU=0
Fn17930(m,5,116,cU,cU)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
goto bU
bV:Fn17928(m)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
Fn17929(m,9128153,134,8430252)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
cV=0
Fn17930(m,5,115,cV,cV)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
goto bW
bX:Fn17928(m)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
Fn17929(m,9128153,136,8430252)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
cW=0
Fn17930(m,5,121,cW,cW)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
goto bY
bZ:Fn17928(m)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
Fn17929(m,9128153,138,8430252)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
cX=0
Fn17930(m,5,117,cX,cX)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
goto b0
b1:Fn17928(m)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
Fn17929(m,9128153,140,8430252)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
cY=0
Fn17930(m,5,118,cY,cY)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
goto b2
b3:Fn17928(m)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
Fn17929(m,9128153,142,8430252)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
cZ=0
Fn17930(m,5,126,cZ,cZ)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
goto b4
b5:Fn17928(m)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
Fn17929(m,9128153,144,8430252)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
c0=0
Fn17930(m,5,103,c0,c0)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
goto w
goto w
}
func Fn21623(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ak,b,al,am,an,E,s,ao,ap,t,aq,F,ar,as,at,G int32
var H,au,av,u,aw,v,ax,ay,w,az,e,l,aA,aB,I,J int32
var aC,K,aD,g,aE,i,aF,f,aG,L,aH,aI,aJ,n,aK,aL int32
var x,aM,aN,aO,aP,aQ,N,O,y,j,P,Q,R,aR,S,z int32
var k,A,T,U,aS,aT,V,W,X,Y,Z,d,aa,o,ab,ac int32
var aU,ad,aV,aW,ae,aX,aY,aZ,B,C,af,a0,a1,a2,ag,a3 int32
var a4,ah,h,a5,D,a6,a7,a8,a9,ba,bb,bc,bd,p,q,r int32
var be,bf,ai,bg,bh,bi,bj,c int32
var aj,bk,bl,bm,bn int64
ak=m.G0
b=ak-128
m.G0=b
al=Fn21624(m,l0,l3)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{c=0
goto b
}
an= *_i32(a,uint32(l0))
if an!=0{}
E=l0+4
s= *_i32(a,uint32(E))
if s==0{goto j
}
F= *_i32(a,uint32(E))
if F==0{goto g
}
ar= *_i32(a,uint32(l0)+12)
if ar==0{goto k
}
as= *_i32(a,uint32(F)+8)
at= *_i32(a,uint32(l0)+16)
if as==at{goto g
}
G=183
H=105
l:Fn17928(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn17929(m,9130689,G,8413420)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
u=0
Fn17930(m,57,H,u,u)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c=u
b:m.G0=b+128
return c
a:return 0
j:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9130689,204,8877560)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
t=0
Fn17930(m,57,155,t,t)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c=t
goto b
g:v= *_i32(a,uint32(l0)+20)
if v==0{goto m
}
e=0
if l1==e{c=e
goto b
}
if l2<0{c=e
goto b
}
l= *_i32(a,uint32(l0)+44)
if 7<uint32(l){c=e
goto b
}
aA= *_i32(a,uint32(l0)+40)
aB= *_i32(a,uint32(l0)+36)
I= *_i32(a,uint32(l0)+32)
J= *_i32(a,uint32(l0)+28)
aC= *_i32(a,uint32(l0)+12)
K=int32(1)<<(uint(l)%32)
if K&73==0{goto n
}
aD= *_i32(a,uint32(s)+8)
g=aD
h:if l2<g{c=e
goto b
}
aj=0
*_i64(a,uint32(b)+40)=aj
*_i64(a,uint32(b)+32)=aj
aE=0
*_u16(a,uint32(b)+14)=uint16(aE)
bk= *_i64(a,uint32(v))
*_i64(a,uint32(b))=bk
bl= *_i64(a,uint32(v)+6)
*_i64(a,uint32(b)+6)=bl
i=Fn17308(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
f=Fn17308(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if f!=0{goto o
}
L=0
p:if L==0{goto q
}
aJ=int32(*_u8(a,uint32(l)+uint32(_consts[60])))
if aJ!=0{goto r
}
n=4
s:if J==0{goto c
}
if I==0{goto c
}
if aB==0{goto c
}
if I<n{goto t
}
aN=Fn17317(m,J,n,i)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{goto i
}
aP=Fn17389(m,f,i,aA)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{goto i
}
N=b+32
O=0
y=Fn17304(m,f)
a=m.M
j=base.I32_div_s(y+7,int32(8))
P= *_i32(a,uint32(f)+8)
if P==O{goto u
}
if uint32(y+14)<15{goto v
}
Q=1
R=0
aR= *_i32(a,uint32(f)+4)
S=2
z=R-aR<<(uint(S)%32)
k=R
A=j
T=O
w:U=31
aS= *_i32(a,uint32(f))
aT= *_i32(a,uint32(aS+k&-4))
V=255
W=z>>(uint(U)%32)&int32(uint32(aT)>>(uint(k<<3)%32))&V
X=W+T
*_u8(a,uint32(A+(N-Q)))=uint8(X)
Y=1
Z=A-Y
if Z!=0{z=z+Y
k=int32(uint32(k+(Q-P<<(uint(S)%32)))>>(uint(U)%32))+k
A=Z
T=base.B2i32(uint32(X&V)<uint32(W))
goto w
}
x:d=j
d:if d<=0{goto c
}
if d!=1{goto y
}
C=1
z:af=b-C+14
a0=int32(*_u8(a,uint32(af)))
a1=int32(*_u8(a,uint32(b+32+(d-C))))
a2=a0^a1
*_u8(a,uint32(af))=uint8(a2)
c:bm= *_i64(a,uint32(b))
*_i64(a,uint32(b)+16)=bm
bn= *_i64(a,uint32(b)+6)
*_i64(a,uint32(b)+22)=bn
ag=b-n+29
a3=int32(*_u8(a,uint32(ag)))
a4=a3^l
*_u8(a,uint32(ag))=uint8(a4)
ah=0
*_u16(a,uint32(b)+30)=uint16(ah)
if g!=0{goto A
}
B:h=Fn18029(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if h==0{goto C
}
D=0
a6=Fn18041(m,h,s,aC,b+16)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6<=0{p=D
goto e
}
a8=Fn18044(m,h)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8<=0{p=D
goto e
}
ba=Fn18036(m,h,l1,b+124,b+48,g)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba<=0{p=D
goto e
}
bc=Fn18039(m,h,l1,b+124)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
p=base.B2i32(0<bc)
e:q=p
r=h
f:Fn18030(m,r)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn18832(m,b+32,16)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
ai=16
Fn18832(m,b+ai,ai)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn18832(m,b,16)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn17305(m,i)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn17305(m,f)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
c=q
goto b
k:G=179
H=128
goto l
m:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9130689,210,8877560)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
w=0
Fn17930(m,57,131,w,w)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
c=w
goto b
D:g=14
goto h
n:if K&164!=0{goto D
}
g=20
goto h
o:L=i
goto p
q:Fn17307(m,i)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17307(m,f)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
c=e
goto b
r:n=6
goto s
i:q=e
r=0
goto f
t:Fn17928(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn17929(m,9130689,457,9286544)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
x=0
Fn17930(m,57,259,x,x)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
q=e
r=x
goto f
u:if uint32(y+14)<15{goto E
}
if j==0{goto x
}
base.MemoryFill(m,N,int32(0),j)
d=j
goto d
E:d=0
goto d
v:d=0
goto d
y:aa=0
o=aa
F:ab=o+b
ac=ab+13
aU=int32(*_u8(a,uint32(ac)))
ad=o+(b+d+30)
aV=int32(*_u8(a,uint32(ad+1)))
aW=aU^aV
*_u8(a,uint32(ac))=uint8(aW)
ae=ab+12
aX=int32(*_u8(a,uint32(ae)))
aY=int32(*_u8(a,uint32(ad)))
aZ=aX^aY
*_u8(a,uint32(ae))=uint8(aZ)
B=o-2
if aa-d&2147483646!=B{o=B
goto F
}
if d&1==0{goto c
}
C=1-B
goto z
A:base.MemoryFill(m,b+48,int32(0),g)
goto B
C:q=0
r=ah
goto f
}
func Fn22006(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,Y,N,Q,d,b,l,n,o,p,q,r,s,t,u,v int32
var w,x,y,z,Z,aa,ab,ac,ad,ae,af,R,S,ag,O,T int32
var ah,U,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,I,at,au int32
var av,A,B,C,D,E,F,G,e,f,g,h,i,j,k,V int32
var W,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK int32
var aL,J,K,L,aM,P,aN,aO,aP,aQ,X,aR,aS,aT,aU,aV int32
var aW,H int32
c=0
Y=m.G0
N=Y-16
m.G0=N
if l0==c{H=c
goto d
}
if l1==0{J=c
K=c
L=c
goto f
}
Q= *_i32(a,uint32(l1))
if Q==0{J=c
K=c
L=c
goto f
}
d=l1
b=Q
l=c
n=c
o=c
p=c
q=c
r=c
s=c
t=c
u=c
v=c
w=c
x=c
y=c
z=c
k:Z=int32(*_u8(a,uint32(b)))
switch Z-98{case 0:goto l
default:A=l
B=n
C=o
D=p
E=q
F=r
G=s
e=t
f=u
g=v
h=w
i=x
j=y
k=z
case 11:goto m
case 14:goto n
case 17:goto o
}
b:V=d+20
W= *_i32(a,uint32(V))
if W!=0{d=V
b=W
l=A
n=B
o=C
p=D
q=E
r=F
s=G
t=e
u=f
v=g
w=h
x=i
y=j
z=k
goto k
}
if e==0{goto i
}
aw= *_i32(a,uint32(l0)+144)
ax= *_i32(a,uint32(aw)+12)
ay=Fn18902(m,e,ax<<1<<3)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
if ay!=0{goto i
}
H=0
d:m.G0=N+16
return H
f:aM= *_i32(a,uint32(l0)+140)
if aM!=0{goto p
}
P=0
q:if P==0{goto g
}
if K==0{goto g
}
aN= *_i32(a,uint32(l0)+144)
aO= *_i32(a,uint32(aN)+12)
aP=Fn18917(m,K,P,aO<<2)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto c
}
if aP!=0{goto g
}
H=0
goto d
a:A=l
B=n
C=o
D=p
E=q
F=r
G=s
e=t
f=u
g=v
h=w
i=x
j=y
k=z
goto b
e:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto c
}
Fn17929(m,9109928,I,8676300)
a=m.M
au=m.ExcPending
if au!=0{goto c
}
*_i32(a,uint32(N))=b
Fn17930(m,57,252,9040380,N)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
H=0
goto d
o:ai=int32(*_u8(a,uint32(b)+1))
if ai!=101{goto a
}
aj=int32(*_u8(a,uint32(b)+2))
if aj!=99{goto a
}
ak=int32(*_u8(a,uint32(b)+3))
if ak!=117{goto a
}
al=int32(*_u8(a,uint32(b)+4))
if al!=114{goto a
}
am=int32(*_u8(a,uint32(b)+5))
if am!=105{goto a
}
an=int32(*_u8(a,uint32(b)+6))
if an!=116{goto a
}
ao=int32(*_u8(a,uint32(b)+7))
if ao!=121{goto a
}
ap=int32(*_u8(a,uint32(b)+8))
if ap!=45{goto a
}
aq=int32(*_u8(a,uint32(b)+9))
switch aq-98{case 0:goto r
case 1:goto s
default:A=l
B=n
C=o
D=p
E=q
F=r
G=s
e=t
f=u
g=v
h=w
i=x
j=y
k=z
goto b
}
n:af=int32(*_u8(a,uint32(b)+1))
switch af-114{case 0:goto t
default:A=l
B=n
C=o
D=p
E=q
F=r
G=s
e=t
f=u
g=v
h=w
i=x
j=y
k=z
goto b
case 3:goto u
}
m:ab=int32(*_u8(a,uint32(b)+1))
if ab!=97{goto a
}
ac=int32(*_u8(a,uint32(b)+2))
switch ac-110{case 0:goto v
default:A=l
B=n
C=o
D=p
E=q
F=r
G=s
e=t
f=u
g=v
h=w
i=x
j=y
k=z
goto b
case 10:goto w
}
l:aa=Fn37990(m,8541645,b+1)
a=m.M
if aa!=0{goto a
}
if l==0{A=d
B=n
C=o
D=p
E=q
F=r
G=s
e=d
f=u
g=v
h=w
i=x
j=y
k=z
goto b
}
I=114
goto e
w:ae=Fn37990(m,8870724,b+3)
a=m.M
if ae!=0{goto a
}
if q==0{A=l
B=n
C=o
D=p
E=d
F=r
G=s
e=t
f=u
g=d
h=w
i=x
j=y
k=z
goto b
}
I=144
goto e
v:ad=Fn37990(m,8464458,b+3)
a=m.M
if ad!=0{goto a
}
if r==0{A=l
B=n
C=o
D=p
E=q
F=d
G=s
e=t
f=d
g=v
h=w
i=x
j=y
k=z
goto b
}
I=133
goto e
u:T=int32(*_u8(a,uint32(b)+2))
if T!=98{goto x
}
ah=int32(*_u8(a,uint32(b)+3))
U=ah
y:if U!=0{goto a
}
if p==0{A=l
B=n
C=o
D=d
E=q
F=r
G=s
e=t
f=u
g=v
h=w
i=d
j=y
k=z
goto b
}
I=172
goto e
t:R=int32(*_u8(a,uint32(b)+2))
if R!=105{goto z
}
S=int32(*_u8(a,uint32(b)+3))
if S!=118{goto A
}
ag=int32(*_u8(a,uint32(b)+4))
O=ag
j:if O!=0{goto a
}
if s==0{A=l
B=n
C=o
D=p
E=q
F=r
G=d
e=t
f=u
g=v
h=d
i=x
j=y
k=z
goto b
}
I=161
goto e
z:O=105-R
goto j
A:O=118-S
goto j
x:U=98-T
goto y
s:as=Fn37990(m,8404101,b+10)
a=m.M
if as!=0{goto a
}
if n==0{A=l
B=d
C=o
D=p
E=q
F=r
G=s
e=t
f=u
g=v
h=w
i=x
j=y
k=d
goto b
}
I=231
goto e
r:ar=Fn37990(m,8541645,b+10)
a=m.M
if ar!=0{goto a
}
if o==0{A=l
B=n
C=d
D=p
E=q
F=r
G=s
e=t
f=u
g=v
h=w
i=x
j=d
k=z
goto b
}
I=220
goto e
c:return 0
i:if j==0{goto B
}
aA= *_i32(a,uint32(l0)+144)
aB= *_i32(a,uint32(aA)+12)
aC=Fn18902(m,j,aB<<3)
a=m.M
aD=m.ExcPending
if aD!=0{goto c
}
if aC==0{H=0
goto d
}
B:if g==0{goto C
}
aE= *_i32(a,uint32(l0)+144)
aF= *_i32(a,uint32(aE)+48)
aG=Fn18902(m,g,aF)
a=m.M
aH=m.ExcPending
if aH!=0{goto c
}
if aG==0{H=0
goto d
}
C:if k==0{J=f
K=h
L=i
goto f
}
aI= *_i32(a,uint32(l0)+144)
aJ= *_i32(a,uint32(aI)+40)
aK=Fn18897(m,k,aJ)
a=m.M
aL=m.ExcPending
if aL!=0{goto c
}
if aK!=0{J=f
K=h
L=i
goto f
}
H=0
goto d
g:X= *_i32(a,uint32(l0)+128)
if X==0{goto h
}
if L==0{goto h
}
aR= *_i32(a,uint32(l0)+144)
aS= *_i32(a,uint32(aR)+12)
aT=Fn18917(m,L,X,aS<<1)
a=m.M
aU=m.ExcPending
if aU!=0{goto c
}
if aT!=0{goto h
}
H=0
goto d
p:P=l0
goto q
h:if J==0{goto D
}
aV=Fn18915(m,J,9844351)
a=m.M
aW=m.ExcPending
if aW!=0{goto c
}
if aV==0{H=0
goto d
}
D:H=1
goto d
}
func Fn22153(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ac,i,c,B,ad,o,C,D,ae,af,E,ag,p,F,q,ah int32
var ai,j,k,g,aj,G,r,l,s,ak,t,al,H,I,am,J int32
var an,ao,K,ap,aq,ar,n,as,at,au,av,aw,ax,ay,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,L,aI,b,N,aJ,aK,u,aL,v int32
var O,P,aM,w,aN,Q,aO,R,S,T,U,V,W,aP,X,aQ int32
var aR,aS,aT,Y,aU,aV,aW,Z,x,aX,aa,aY,aZ,a0,y,a1 int32
var z,a2,a3,h,a4,a5,e,f,a6,a7,A,a8,a9,ba,bb,bc int32
var d int32
var ab int64
ac=m.G0
i=ac-16
m.G0=i
c= *_i32(a,uint32(l0)+140)
B= *_i32(a,uint32(l0)+4)
if B==0{goto j
}
ad= *_i32(a,uint32(B)+4)
o=ad
k:C=1
D= *_i32(a,uint32(l1)+8)
if D==0{p=C
goto e
}
ae=Fn18895(m,D,i+12)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{p=C
goto e
}
E=0
ag= *_i32(a,uint32(i)+12)
*_i32(a,uint32(c)+24)=base.B2i32(ag!=E)
p=E
e:F=8496992
q= *_i32(a,uint32(l1))
if q==0{j=F
goto f
}
ah= *_i32(a,uint32(q)+4)
if ah!=4{j=F
goto f
}
ai= *_i32(a,uint32(q)+8)
j=ai
f:k= *_i32(a,uint32(l1)+4)
if k!=0{goto l
}
if p!=0{goto d
}
m:b= *_i32(a,uint32(l0)+140)
N= *_i32(a,uint32(b)+16)
if N==0{goto n
}
v= *_i32(a,uint32(N)+8)
*_i32(a,uint32(b)+20)=v
O= *_i32(a,uint32(b))
if O==0{goto o
}
w=O
p:aN= *_i32(a,uint32(b)+4)
if aN==0{goto q
}
if w!=0{U=w
goto g
}
e=587
f=524294
c:Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17929(m,9123900,e,8498988)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
A=0
Fn17930(m,57,f,A,A)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(b))
Fn18030(m,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(b)+4)
Fn18030(m,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i64(a,uint32(b))=0
d=A
b:m.G0=i+16
return d
j:o=0
goto k
a:return 0
d:a4=Fn22142(m,l0,l1)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
d=a4
goto b
l:g=0
aj= *_i32(a,uint32(k)+4)
if aj!=4{d=g
goto b
}
G= *_i32(a,uint32(k)+12)
if uint32(G)<3{d=g
goto b
}
r= *_i32(a,uint32(k)+8)
l=9224101
s=r+G-3
r:ak=int32(*_i8(a,uint32(l)))
t=Fn18778(m,ak)
a=m.M
al=int32(*_i8(a,uint32(s)))
H=Fn18778(m,al)
a=m.M
if t!=H{J=H
goto s
}
I=1
am=int32(*_u8(a,uint32(l)))
if am!=0{l=l+I
s=s+I
goto r
}
J=t
s:if t-J!=0{goto t
}
aq= *_i32(a,uint32(l1)+4)
ar= *_i32(a,uint32(aq)+12)
n=Fn18841(m,r,ar,9123900,771)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if n==0{d=g
goto b
}
at= *_i32(a,uint32(l1)+4)
au= *_i32(a,uint32(at)+12)
*_i32(a,uint32(n+au-3))=4342597
av= *_i32(a,uint32(c)+12)
Fn18028(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(c)+16)
Fn18028(m,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i64(a,uint32(c)+12)=0
az=Fn18049(m,o,r,j)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(c)+16)=az
aB=Fn18049(m,o,n,j)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(c)+12)=aB
Fn18829(m,n,9123900,785)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(c)+16)
if aE!=0{goto u
}
v:Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9123900,787,9067417)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
L=0
Fn17930(m,57,207,L,L)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
d=g
goto b
t:Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9123900,768,9067417)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
K=0
Fn17930(m,57,206,K,K)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
d=g
goto b
u:aF= *_i32(a,uint32(c)+12)
if aF!=0{goto m
}
goto v
n:Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17929(m,9123900,578,8498988)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
u=0
Fn17930(m,57,155,u,u)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
d=u
goto b
o:P=Fn18029(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(b))=P
w=P
goto p
g:V=208
W=595
aP= *_i32(a,uint32(b)+12)
X=0
aQ=Fn18031(m,U,aP,X,X,1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{e=W
f=V
goto c
}
aS= *_i32(a,uint32(b)+4)
aT= *_i32(a,uint32(b)+16)
Y=0
aU=Fn18031(m,aS,aT,Y,Y,1)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{e=W
f=V
goto c
}
*_i32(a,uint32(l0)+132)=v+16
*_i32(a,uint32(l0)+64)=v<<3
aW= *_i32(a,uint32(b)+24)
if aW==0{goto h
}
Z= *_i32(a,uint32(b)+8)
if Z!=0{aa=Z
goto i
}
x=Fn18029(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(b)+8)=x
if x!=0{aa=x
goto i
}
e=626
f=524294
goto c
q:Q=Fn18029(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(b)+4)=Q
R=524294
S=587
T= *_i32(a,uint32(b))
if T==0{e=S
f=R
goto c
}
if Q==0{e=S
f=R
goto c
}
U=T
goto g
h: *_i32(a,uint32(l0)+68)=65536
y= *_i32(a,uint32(l0)+140)
a1= *_i32(a,uint32(y)+24)
if a1!=0{goto w
}
a2= *_i32(a,uint32(y)+20)
if a2!=0{goto x
}
h=2147483647
y: *_i32(a,uint32(l0)+92)=h
*_i32(a,uint32(l0)+88)=h
*_i64(a,uint32(l0)+80)=0
*_i32(a,uint32(l0)+76)=h
*_i32(a,uint32(l0)+72)=h
goto d
i:aY= *_i32(a,uint32(b)+12)
aZ=Fn18031(m,aa,aY,24503552,0,1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ!=0{goto h
}
e=632
f=205
goto c
w: *_i64(a,uint32(l0)+88)=9223372034707292159
ab=9223372032559808512
*_i64(a,uint32(l0)+80)=ab
*_i64(a,uint32(l0)+72)=ab
z= *_i32(a,uint32(y)+20)
if z==0{goto d
}
*_i32(a,uint32(l0)+72)=z
*_i32(a,uint32(l0)+80)=int32(uint32(z)>>1)
goto d
x:a3= *_i32(a,uint32(l0)+132)
h=a3
goto y
}
func Fn23795(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var X,aG,aH,aI,o,y,Y,aJ,aK,aL,aM,c,e,p,aN,aO int32
var Z,aP,aQ,aR,b,k,aa,ab,aS,aT,aU,aV,f,ac,z,ad int32
var ae,af,aW,ag,A,ah,ai,B,C,aj,aX,aY,aZ,q,a0,a1 int32
var a2,ak,g,D,al,a3,am,E,a4,r,an,a5,l,F,G,a6 int32
var ao,s,t,H,I,ap,n,a7,J,K,L,aq,ar,as,N,at int32
var O,au,av,aw,ax,h,d,u,P,Q,ay,v,R,a8,S,T int32
var U,az,aA,aB,V,aC,W,aD,aE,i,j,a9,ba,bb,bc,bd int32
var be,bf,bg,bh,bi,w,x,bj,bk int32
var aF,bl int64
_,_,_=aY,bd,bf
X=0
aG=m.G0
aH=m.G4
if aG-aH<65536{goto l
}
aI=m.G0
m.G0=aI-32
o= *_i32(a,uint32(l2))
y=int32(*_u16(a,uint32(o)+16))
if int64(1)<<(uint(base.I64_extend_i32_u(y))%64)&-6148914691236517206!=0{goto a
}
Y=514
if y&Y!=Y{goto f
}
aJ=int32(*_u8(a,uint32(o)+18))
if aJ!=1{goto f
}
aK= *_i32(a,uint32(o)+8)
c=aK
m:if c==0{goto a
}
e= *_i32(a,uint32(l2))
p=int32(*_u16(a,uint32(e)+16))
if p&2==0{goto g
}
aN=int32(*_u8(a,uint32(e)+18))
if aN!=1{goto g
}
aO= *_i32(a,uint32(e)+12)
b=aO
c:if l1==1{goto n
}
k= *_i32(a,uint32(l2)+4)
if k==0{goto a
}
aa=int32(*_u16(a,uint32(k)+16))
ab=514
if aa&ab!=ab{goto h
}
aS=int32(*_u8(a,uint32(k)+18))
if aS!=1{goto h
}
aT= *_i32(a,uint32(k)+8)
f=aT
o:if f==0{goto a
}
ac=int32(*_u8(a,uint32(f)))
if ac==0{goto p
}
z=f
ad=ac
ae=0
q:if uint32(ad&255)<192{goto r
}
ag=z
s:A=ag+1
ah=int32(*_i8(a,uint32(A)))
if ah< -64{ag=A
goto s
}
ai=A
B=ah
t:C=ae+1
if B&255!=0{z=ai
ad=B
ae=C
goto q
}
aF=base.I64_extend_i32_u(C)<<3
aj= *_i32(a,uint32(l0))
aX= *_i32(a,uint32(aj)+20)
bl=int64(*_i32(a,uint32(aX)+120))
if bl<aF{goto u
}
q=Fn22859(m,aF)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
if q==0{goto v
}
a2=int32(*_u8(a,uint32(f)))
if a2==0{goto w
}
ak=q+C<<2
g=f
D=X
x:al=D<<2
*_i32(a,uint32(q+al))=g
a3=int32(*_u8(a,uint32(g)))
if uint32(a3)<192{goto y
}
am=g
z:E=am+1
a4=int32(*_i8(a,uint32(E)))
if a4< -64{am=E
goto z
}
r=E
A: *_i32(a,uint32(al+ak))=r-g
an=D+1
a5=int32(*_u8(a,uint32(r)))
if a5!=0{g=r
D=an
goto x
}
l=q
F=an
G=ak
B:a6= *_i32(a,uint32(l0)+4)
ao= *_i32(a,uint32(a6)+8)
if ao&1==0{h=b
d=c
goto i
}
if b==0{h=b
d=c
goto i
}
s=b
t=c
C:H=G
I=l
ap=F
D:n= *_i32(a,uint32(H))
if uint32(n)<=uint32(s){goto E
}
F:au=4
av=ap-1
if av!=0{H=H+au
I=I+au
ap=av
goto D
}
h=s
d=t
i:if ao&2==0{goto G
}
if h==0{goto H
}
u=h
I:P=G
Q=l
ay=F
J:v= *_i32(a,uint32(P))
if uint32(v)<=uint32(u){goto K
}
L:aD=4
aE=ay-1
if aE!=0{P=P+aD
Q=Q+aD
ay=aE
goto J
}
i=u
j=d
d:if l1==1{w=i
x=j
goto e
}
a9= *(*int32)(unsafe.Add(a,_consts[61]))
if a9!=0{goto M
}
N:bh= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[bh].(func(*base.Module,int32))(m,l)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
w=i
x=j
e:Fn22991(m,l0,x,w,1,-1)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
a:bk=m.G0
m.G0=bk+32
return
l:base.Wasm_trap_unreachable()
for{}
f:if y&1!=0{goto a
}
aL=Fn22866(m,o,1)
a=m.M
aM=m.ExcPending
if aM==0{c=aL
goto m
}
b:return
g:if p&16!=0{goto O
}
if p&1!=0{b=0
goto c
}
aQ=Fn22983(m,e,1)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
b=aQ
goto c
O:Z= *_i32(a,uint32(e)+12)
if p&1024==0{b=Z
goto c
}
aP= *_i32(a,uint32(e))
b=aP+Z
goto c
n:l=24584084
F=1
G=24584080
goto B
h:if aa&1!=0{goto a
}
aU=Fn22866(m,k,1)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
f=aU
goto o
p:w=b
x=c
goto e
r:af=z+1
aW=int32(*_u8(a,uint32(af)))
ai=af
B=aW
goto t
u: *_i32(a,uint32(l0)+20)=18
aY=Fn22917(m,aj,8861223,-1,1,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
goto a
v:Fn22993(m,l0)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
goto a
w:w=b
x=c
goto e
y:r=g+1
goto A
P:i=X
j=aw
goto d
Q:aw=n+t
ax=s-n
if ax!=0{s=ax
t=aw
goto C
}
goto P
E:a7= *_i32(a,uint32(I))
J=0
if n==J{O=J
goto j
}
K=t
L=a7
aq=n
R:ar=int32(*_u8(a,uint32(K)))
as=int32(*_u8(a,uint32(L)))
if ar==as{goto S
}
O=ar-as
j:if O==0{goto Q
}
goto F
S:N=1
at=aq-N
if at!=0{K=K+N
L=L+N
aq=at
goto R
}
O=J
goto j
G:i=h
j=d
goto d
H:i=h
j=d
goto d
T:i=0
j=d
goto d
U:if R!=0{u=R
goto I
}
goto T
K:R=u-v
a8= *_i32(a,uint32(Q))
S=0
if v==S{W=S
goto k
}
T=d+R
U=a8
az=v
V:aA=int32(*_u8(a,uint32(T)))
aB=int32(*_u8(a,uint32(U)))
if aA==aB{goto W
}
W=aA-aB
k:if W==0{goto U
}
goto L
W:V=1
aC=az-V
if aC!=0{T=T+V
U=U+V
az=aC
goto V
}
W=S
goto k
M:ba= *(*int32)(unsafe.Add(a,_consts[63]))
bb=m.T0[ba].(func(*base.Module,int32)int32)(m,l)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
bd=28166848
be= *(*int32)(unsafe.Add(a,_consts[64]))
*(*int32)(unsafe.Add(a,_consts[64]))=be-bb
bf=28166884
bg= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=bg-1
goto N
}
func Fn23827(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var O,i,aq,ar,P,Q,as,at,au,av,j,e,r,aw,ax,R int32
var ay,az,aA,b,k,S,T,aB,aC,aD,aE,l,aF,aG,f,s int32
var aH,aI,U,aJ,aK,aL,c,n,V,W,aM,aN,aO,aP,x,g int32
var t,aQ,aR,X,aS,aT,aU,d,Y,aV,aW,aX,aY,y,aZ,a0 int32
var z,Z,h,u,o,p,aa,ab,a1,A,B,C,ac,ad,ae,D int32
var af,E,a2,a3,a4,F,ag,a5,a6,a7,ah,G,ai,H,I,aj int32
var J,ak,v,K,L,N,al,a8,a9 int32
var am,w,ba,q,an,ao,ap int64
_,_=aX,a3
O=0
i= *_i32(a,uint32(l2))
if i==O{goto b
}
aq= *_i32(a,uint32(l0))
ar= *_i32(a,uint32(aq)+20)
P=int32(*_u16(a,uint32(i)+16))
Q=514
if P&Q!=Q{goto f
}
as=int32(*_u8(a,uint32(i)+18))
if as!=1{goto f
}
at= *_i32(a,uint32(i)+8)
j=at
o:if j==0{goto b
}
e= *_i32(a,uint32(l2))
r=int32(*_u16(a,uint32(e)+16))
if r&2==0{goto g
}
aw=int32(*_u8(a,uint32(e)+18))
if aw!=1{goto g
}
ax= *_i32(a,uint32(e)+12)
b=ax
c:k= *_i32(a,uint32(l2)+4)
if k==0{goto b
}
S=int32(*_u16(a,uint32(k)+16))
T=514
if S&T!=T{goto h
}
aB=int32(*_u8(a,uint32(k)+18))
if aB!=1{goto h
}
aC= *_i32(a,uint32(k)+8)
l=aC
p:if l==0{goto b
}
aF=int32(*_u8(a,uint32(l)))
if aF==0{goto q
}
f= *_i32(a,uint32(l2)+4)
s=int32(*_u16(a,uint32(f)+16))
if s&2==0{goto i
}
aH=int32(*_u8(a,uint32(f)+18))
if aH!=1{goto i
}
aI= *_i32(a,uint32(f)+12)
c=aI
d:n= *_i32(a,uint32(l2)+8)
if n==0{goto b
}
V=int32(*_u16(a,uint32(n)+16))
W=514
if V&W!=W{goto j
}
aM=int32(*_u8(a,uint32(n)+18))
if aM!=1{goto j
}
aN= *_i32(a,uint32(n)+8)
x=aN
r:if x==0{goto b
}
g= *_i32(a,uint32(l2)+8)
t=int32(*_u16(a,uint32(g)+16))
if t&2==0{goto k
}
aQ=int32(*_u8(a,uint32(g)+18))
if aQ!=1{goto k
}
aR= *_i32(a,uint32(g)+12)
d=aR
e:Y= *_i32(a,uint32(l0))
aV= *_i32(a,uint32(Y)+20)
aW= *_i32(a,uint32(aV)+120)
if aW<=b{goto s
}
am=base.I64_extend_i32_s(b+1)
y=Fn22859(m,am)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if y==0{goto t
}
z=0
Z=b-c
if Z<z{goto u
}
h=y
u=z
o=0
w=am
p=O
v:aa=u+j
ab=int32(*_u8(a,uint32(aa)))
a1=int32(*_u8(a,uint32(l)))
if ab==a1{goto w
}
x: *_u8(a,uint32(h+o))=uint8(ab)
H=h
I=o+1
ap=w
aj=p
J=u
y:ak=J+1
if J<Z{h=H
u=ak
o=I
w=ap
p=aj
goto v
}
v=H
K=ak
L=I
z:N=b-K
if N!=0{goto A
}
B:al=L+N
a8=0
*_u8(a,uint32(v+al))=uint8(a8)
Fn22991(m,l0,v,al,1,15565)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
b:return
f:if P&1!=0{goto b
}
au=Fn22866(m,i,1)
a=m.M
av=m.ExcPending
if av==0{j=au
goto o
}
a:return
g:if r&16!=0{goto C
}
if r&1!=0{b=0
goto c
}
az=Fn22983(m,e,1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b=az
goto c
C:R= *_i32(a,uint32(e)+12)
if r&1024==0{b=R
goto c
}
ay= *_i32(a,uint32(e))
b=ay+R
goto c
h:if S&1!=0{goto b
}
aD=Fn22866(m,k,1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
l=aD
goto p
q:Fn22991(m,l0,j,b,1,-1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
return
i:if s&16!=0{goto D
}
if s&1!=0{c=0
goto d
}
aK=Fn22983(m,f,1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
c=aK
goto d
D:U= *_i32(a,uint32(f)+12)
if s&1024==0{c=U
goto d
}
aJ= *_i32(a,uint32(f))
c=aJ+U
goto d
j:if V&1!=0{goto b
}
aO=Fn22866(m,n,1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
x=aO
goto r
k:if t&16!=0{goto E
}
if t&1!=0{d=0
goto e
}
aT=Fn22983(m,g,1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
d=aT
goto e
E:X= *_i32(a,uint32(g)+12)
if t&1024==0{d=X
goto e
}
aS= *_i32(a,uint32(g))
d=aS+X
goto e
s: *_i32(a,uint32(l0)+20)=18
aX=Fn22917(m,Y,8861223,-1,1,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
return
t:Fn22993(m,l0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
return
u:v=y
K=z
L=0
goto z
F:if d<=c{an=w
ah=p
goto l
}
ba=int64(*_i32(a,uint32(ar)+120))
q=w+base.I64_extend_i32_u(d-c)
if ba<q-1{goto G
}
F=p+1
if p&F!=0{an=q
ah=F
goto l
}
ag=Fn22861(m,h,base.I64_extend32_s(q)+(q+base.I64_extend_i32_s(b^-1)))
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if ag!=0{G=ag
ao=q
ai=F
goto m
}
Fn22993(m,l0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
H:Fn22860(m,h)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto b
w:A=0
if c==A{E=A
goto n
}
B=aa
C=l
ac=c
I:ad=int32(*_u8(a,uint32(B)))
ae=int32(*_u8(a,uint32(C)))
if ad==ae{goto J
}
E=ad-ae
n:if E==0{goto F
}
goto x
J:D=1
af=ac-D
if af!=0{B=B+D
C=C+D
ac=af
goto I
}
E=A
goto n
m:if d!=0{goto K
}
L:H=G
I=o+d
ap=ao
aj=ai
J=u+(c-1)
goto y
l:G=h
ao=an
ai=ah
goto m
G: *_i32(a,uint32(l0)+20)=18
a2= *_i32(a,uint32(l0))
a3=Fn22917(m,a2,8861223,-1,1,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto H
K:base.MemoryCopy(m,o+G,x,d)
goto L
A:base.MemoryCopy(m,v+L,K+j,N)
goto B
}
func Fn24000(m*base.Module,l0 int32)int32{a:=m.M
var T,U,V,j,n,W,X,Y,x,y,Z,o,aa,p,k,z int32
var ab,ac,ad,ae,A,B,q,af,d,ag,ah,ai,b,C,aj,r int32
var ak,al,am,an,ao,g,ap,aq,s,ar,as,f,at,au,D,E int32
var F,av,G,aw,H,t,u,h,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,i,aK,aL,aM,aN,aO,I,c,v,aP,J int32
var K,aQ,w,aR,aS,aT,L,aU,aV,aW,aX,aY,aZ,a0,e int32
var N,l,O,P,a1,Q,R,a2,S int64
T=m.G0
U=m.G4
if T-U<65536{goto l
}
V=m.G0
j=V-16
m.G0=j
n= *_i32(a,uint32(l0)+24)
if n==1{goto m
}
n:if 2<n{goto o
}
f:q=0
af=int32(*_u8(a,uint32(l0)+60))
if af&32==q{H=q
t=q
goto g
}
d= *_i32(a,uint32(l0)+52)
ag= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d)+12)=ag
ah= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(ah)+16)
*_i32(a,uint32(d))=ai
N= *_i64(a,uint32(l0)+40)
b= *_i32(a,uint32(d)+8)
l= *_i64(a,uint32(b)+24)
C=Fn24002(m,d,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if C!=0{f=C
goto c
}
r=0
ak= *_i32(a,uint32(b)+4)
if ak!=0{g=r
goto d
}
O= *_i64(a,uint32(b)+24)
al= *_i32(a,uint32(d)+12)
if al==0{goto p
}
if O<=l{g=r
goto d
}
q:am= *_i32(a,uint32(b)+16)
an=m.T0[am].(func(*base.Module,int32,int32,int32,int64)int32)(m,d,b,1,l)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
g=an
d:ap= *_i32(a,uint32(b)+8)
if ap==0{f=g
goto c
}
if g!=0{f=g
goto c
}
r:aq= *_i32(a,uint32(b)+16)
s=m.T0[aq].(func(*base.Module,int32,int32,int32,int64)int32)(m,d,b,0,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b)+8)
if as==0{f=s
goto c
}
if s==0{goto r
}
f=s
c:P= *_i64(a,uint32(b)+24)
at= *_i32(a,uint32(d)+12)
if at==0{goto s
}
if N<=P{goto h
}
t: *_i32(a,uint32(b)+4)=1
h:au= *_i32(a,uint32(l0)+52)
D= *_i32(a,uint32(au)+8)
E=0
if f==E{goto u
}
F=E
v:av= *_i32(a,uint32(l0)+60)
G=av& -111
*_i32(a,uint32(l0)+60)=G|78
aw= *_i32(a,uint32(D)+4)
if aw==0{H=F
t=f
goto g
}
*_i32(a,uint32(l0)+60)=G|79
e=f
b:m.G0=j+16
return e
l:base.Wasm_trap_unreachable()
for{}
o:switch n-3{case 0:goto w
case 1:goto x
default:}
aJ= *_i32(a,uint32(l0))
i= *_i32(a,uint32(aJ)+12)
aK= *_i32(a,uint32(i)+108)
*_i32(a,uint32(i)+108)=aK+1
aL= *_i32(a,uint32(l0)+48)
aM=Fn22901(m,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(i)+108)
*_i32(a,uint32(i)+108)=aO-1
I= *_i32(a,uint32(l0)+60)
if aM!=100{goto y
}
*_i32(a,uint32(l0)+60)=I|4
i:e=0
goto b
m:W= *_i32(a,uint32(l0))
X= *_i32(a,uint32(W)+12)
Y= *_i32(a,uint32(X)+60)
if Y==0{goto f
}
x= *_i32(a,uint32(l0)+52)
y= *_i32(a,uint32(x)+16)
if y<=0{goto f
}
Z= *_i32(a,uint32(x)+20)
o=0
z:aa= *_i32(a,uint32(Z+o<<2))
p=aa+20
A:k= *_i32(a,uint32(p)+16)
if k==0{goto e
}
z= *_i32(a,uint32(k)+24)
if z==0{goto e
}
ab= *_i32(a,uint32(k)+52)
if ab!=0{goto B
}
C: *_i64(a,uint32(z)+8)=0
e:A= *_i32(a,uint32(p)+20)
if A!=0{p=A
goto A
}
B=o+1
if B!=y{o=B
goto z
}
goto n
B:ac= *_i32(a,uint32(k)+28)
ad= *_i32(a,uint32(ac))
ae= *_i32(a,uint32(ad)+68)
if ae==0{goto e
}
goto C
g:if H|t!=0{e=t
goto b
}
Q= *_i64(a,uint32(l0)+40)
u= *_i32(a,uint32(l0)+52)
h= *_i32(a,uint32(u)+8)
D:ax= *_i32(a,uint32(h)+16)
ay=m.T0[ax].(func(*base.Module,int32,int32,int32,int64)int32)(m,u,h,0,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(h)+8)
if aA!=0{goto D
}
R= *_i64(a,uint32(h)+24)
aB= *_i32(a,uint32(u)+12)
if aB==0{goto E
}
if Q<=R{goto j
}
F: *_i32(a,uint32(h)+4)=1
j:aC= *_i32(a,uint32(l0)+52)
aD= *_i32(a,uint32(aC)+8)
aE= *_i32(a,uint32(aD)+4)
aF= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=aE|aF|78
e=ay
goto b
a:return 0
p:if O<l{goto q
}
g=r
goto d
s:if N<P{goto t
}
goto h
u:a1= *_i64(a,uint32(D)+24)
F=base.B2i32(l!=a1)
goto v
E:if Q<R{goto F
}
goto j
x:aH=Fn24003(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
e=aH
goto b
w:aG= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=aG|1
goto i
y: *_i32(a,uint32(l0)+60)=I|1
c= *_i32(a,uint32(l0)+48)
if c==0{goto i
}
v= *_i32(a,uint32(c))
a2= *_i64(a,uint32(c)+136)
if 0<a2{goto G
}
H:J=0
K=Fn22911(m,c)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
w=0
*_i32(a,uint32(c)+36)=w
aR=1
*_u8(a,uint32(c)+151)=uint8(aR)
S=0
*_i64(a,uint32(c)+40)=S
aS=65282
*_u16(a,uint32(c)+148)=uint16(aS)
*_i64(a,uint32(c)+28)= -4294967295
*_i64(a,uint32(c)+64)=S
*_i32(a,uint32(c)+48)=w
if K==w{goto I
}
k:L=Fn22912(m,v,K)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if L==0{e=J
goto b
}
aV= *_i32(a,uint32(i))
aW=Fn22924(m,aV)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(j))=aW
aY=Fn22877(m,8635152,j)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(l0))
*_i32(a,uint32(a0)+8)=aY
e=L
goto b
G:Fn22910(m,v,c)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto H
I:aT=int32(*_u8(a,uint32(v)+87))
if aT==0{e=J
goto b
}
goto k
goto k
}
func Fn24065(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,ae,j,af,G,H,ag,f,ah,ai,b,aj,ak,al,I,k int32
var J,l,q,r,n,K,am,L,s,N,O,t,an,u,ao,o int32
var P,v,w,x,Q,ap,aq,R,S,g,ar,as,c,at,au,T int32
var av,d,aw,U,y,z,A,V,W,e,B,X,p,Y,ax,Z int32
var C,h,aa,ab,ac,ad,i,ay,az,aA,aB,aC,aD,aE,aF,aG int32
var aH,D,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,E int32
var aS,aT int64
_,_,_,_=aC,aE,aM,aO
F=0
ae=m.G0
j=ae-16
m.G0=j
af= *_i32(a,uint32(l0)+8)
if af!=0{goto c
}
G= *_i32(a,uint32(l2))
H= *_i32(a,uint32(l2)+4)
if H<0{goto n
}
f=H
o:ah=Fn22857(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{goto p
}
q: *_i32(a,uint32(l0)+8)=7
c:D=0
if l1==D{E=D
goto d
}
aI= *(*int32)(unsafe.Add(a,_consts[61]))
if aI!=0{goto r
}
s:aQ= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[aQ].(func(*base.Module,int32))(m,l1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
E=D
d:m.G0=j+16
return E
n:ag=Fn37997(m,G)
a=m.M
f=ag
goto o
t:if f!=0{goto u
}
v:ak=0
*_u8(a,uint32(f+b))=uint8(ak)
al= *_i32(a,uint32(l0)+8)
if al!=0{goto c
}
I= *_i32(a,uint32(l0))
k=int32(*_u8(a,uint32(b)))
switch k-34{case 0,5:goto e
case 1,2,3,4:goto f
default:}
switch k-91{case 0,5:goto e
default:}
f:u= *_i32(a,uint32(I)+16)
if u<=0{goto w
}
ao= *_i32(a,uint32(I)+20)
o=0
x:P= *_i32(a,uint32(ao+o<<2))
if P==0{goto g
}
v=P
w=b
y:x=int32(*_u8(a,uint32(v)))
Q=int32(*_u8(a,uint32(w)))
if x==Q{goto z
}
ap=int32(*_u8(a,uint32(x)+uint32(_consts[66])))
aq=int32(*_u8(a,uint32(Q)+uint32(_consts[66])))
if ap!=aq{goto g
}
A:R=1
v=v+R
w=w+R
goto y
a:return 0
p:b=Fn22859(m,base.I64_extend_i32_s(f)+1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if b!=0{goto t
}
goto q
u:base.MemoryCopy(m,b,G,f)
goto v
e:J=int32(*_u8(a,uint32(b)+1))
if J==0{t=F
goto h
}
if k==91{goto B
}
l=k
C:q=J
r=1
n=F
D:K=r+1
if l!=q&255{goto E
}
am=int32(*_u8(a,uint32(b+K)))
if am!=l{t=n
goto h
}
L=l
s=r+2
F: *_u8(a,uint32(n+b))=uint8(L)
N=n+1
O=int32(*_u8(a,uint32(s+b)))
if O!=0{q=O
r=s
n=N
goto D
}
t=N
h:an=0
*_u8(a,uint32(t+b))=uint8(an)
goto f
B:l=93
goto C
E:L=q
s=K
goto F
b:ay= *(*int32)(unsafe.Add(a,_consts[61]))
if ay!=0{goto G
}
H:aG= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[aG].(func(*base.Module,int32))(m,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if i!=0{E=i
goto d
}
goto c
i:at=Fn22857(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto I
}
J: *_i32(a,uint32(l0)+8)=7
i=0
goto b
K:as= *_i32(a,uint32(l1))
c=as
goto i
j: *_i32(a,uint32(j))=b
Fn24062(m,l0,8625481,j)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
i=0
goto b
k:if g==u{goto j
}
if l1!=0{goto K
}
c=0
goto i
w:g=0
goto k
g:S=o+1
if S!=u{o=S
goto x
}
goto j
z:if x==0{g=o
goto k
}
goto A
L:U=d+4
y=0
if c<=y{e=y
goto l
}
z=U
A=y
M:V= *_i32(a,uint32(z))
if V==g{i=d
goto b
}
if g<V{e=A
goto l
}
W=A+1
if c!=W{z=z+4
A=W
goto M
}
e=c
l:if c<=e{goto m
}
B=(c-e)&3
if B!=0{goto N
}
C=c
O:if 4294967292<uint32(e-c){goto m
}
h=C<<2+d+4
aa=C
P:ab=4
aS= *_i64(a,uint32(h-8))
*_i64(a,uint32(h-ab))=aS
ac=h-16
aT= *_i64(a,uint32(ac))
*_i64(a,uint32(h-12))=aT
ad=aa-ab
if e<ad{h=ac
aa=ad
goto P
}
m: *_i32(a,uint32(d))=c+1
*_i32(a,uint32(U+e<<2))=g
i=d
goto b
I:T=3
av=base.I32_div_s(c+T,int32(2))
d=Fn22861(m,l1,base.I64_extend_i32_u(av<<(uint(T)%32)))
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if d!=0{goto L
}
goto J
N:X=B
p=d+c<<2
Q:Y=4
ax= *_i32(a,uint32(p))
*_i32(a,uint32(p+Y))=ax
Z=X-1
if Z!=0{X=Z
p=p-Y
goto Q
}
C=c-B
goto O
G:az= *(*int32)(unsafe.Add(a,_consts[63]))
aA=m.T0[az].(func(*base.Module,int32)int32)(m,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=28166848
aD= *(*int32)(unsafe.Add(a,_consts[64]))
*(*int32)(unsafe.Add(a,_consts[64]))=aD-aA
aE=28166884
aF= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=aF-1
goto H
r:aJ= *(*int32)(unsafe.Add(a,_consts[63]))
aK=m.T0[aJ].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=28166848
aN= *(*int32)(unsafe.Add(a,_consts[64]))
*(*int32)(unsafe.Add(a,_consts[64]))=aN-aK
aO=28166884
aP= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=aP-1
goto s
}
func Fn24255(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aJ,t,D,E,i,j,F,u,f,v,w,x,y,aK,aL,G int32
var aM,b,H,I,J,d,K,k,L,N,e,O,P,z,A,Q int32
var B,R,S,l,n,T,U,aN,aO,aP,aQ,V,W,o,p,X int32
var Y,Z,aa,q,g,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al int32
var r,h,am,an,ao,ap,aq,aR,s,ar,as,C,at,au,aS,av int32
var c,aT,aU,aV,aW,aX,aY,aZ,a0,aw,ax,ay,az,aA,aB,aC int64
var a1,a2,a3,a4,aD,aE,aF,aG,aH,aI float32
aJ=m.G0
t=aJ-48
D= *_i32(a,uint32(l1))
if D==0{goto c
}
E=12
i=l2+E
j=t+E
u=l1
v=D
x=1
F=u
f=v
w=x
f:y= *_i32(a,uint32(f)+24)
aK=int32(*_u8(a,uint32(y)+2))
aL=int32(*_u8(a,uint32(y)+3))
G=aK<<8|aL
if G==0{goto d
}
c= *_i64(a,uint32(F)+8)
aM=int32(*_u8(a,uint32(l0)+23))
b=y
H=G
g:aT=int64(*_u8(a,uint32(b+11)))
aU=int64(*_u8(a,uint32(b+5)))
I=b+4
aV=int64(*_u8(a,uint32(I)))
aW=int64(*_u8(a,uint32(b+6)))
aX=int64(*_u8(a,uint32(b+7)))
aY=int64(*_u8(a,uint32(b+8)))
aZ=int64(*_u8(a,uint32(b+9)))
a0=int64(*_u8(a,uint32(b+10)))
if c!=aT+(aU<<48|aV<<56|aW<<40|aX<<32|aY<<24|aZ<<16|a0<<8){goto h
}
d=int32(*_u8(a,uint32(l0)+21))
K=0
k=K
L=K
i:N=k+t
e=8
O=b+k
P=12
z= *_i32(a,uint32(O+P))
A=16
Q= -16711936
*_i32(a,uint32(N+e))=int32(uint32((z^base.I32_rotr(z,A))&Q)>>(uint(e)%32))^base.I32_rotr(z,e)
B= *_i32(a,uint32(O+A))
*_i32(a,uint32(N+P))=int32(uint32((B^base.I32_rotr(B,A))&Q)>>(uint(e)%32))^base.I32_rotr(B,e)
R=L+2
if uint32(R)<uint32(d){k=k+e
L=R
goto i
}
S=int32(*_u8(a,uint32(l0)+22))
if S!=1{goto j
}
if d==0{goto a
}
l=i
n=j
T=0
k:U=4
aN= *_i32(a,uint32(l-U))
aO= *_i32(a,uint32(n-U))
if aN<aO{goto b
}
aP= *_i32(a,uint32(l))
aQ= *_i32(a,uint32(n))
if aQ<aP{goto b
}
V=8
W=T+2
if uint32(W)<uint32(d){l=l+V
n=n+V
T=W
goto k
}
a:av= *_i32(a,uint32(f))
if av==0{goto c
}
if base.B2i32(w==100)==0{u=f
v=av
x=w+1
F=u
f=v
w=x
goto f
}
d:return 267
c:return 0
h:J=H-1
if J!=0{b=aM+b
H=J
goto g
}
goto d
b:if S!=0{goto l
}
r=i
h=j
am=0
m:aD= *_f32(a,uint32(h))
aE= *_f32(a,uint32(r))
if base.F32_gt(aD,aE)!=0{goto n
}
aF=aE
o: *_f32(a,uint32(h))=aF
an=4
ao=h-an
aG= *_f32(a,uint32(ao))
aH= *_f32(a,uint32(r-an))
if base.F32_lt(aG,aH)!=0{goto p
}
aI=aH
q: *_f32(a,uint32(ao))=aI
ap=8
aq=am+2
if uint32(aq)<uint32(d){r=r+ap
h=h+ap
am=aq
goto m
}
r:aw=56
ax=65280
ay=40
az=16711680
aA=24
aB=4278190080
aC=8
*_i64(a,uint32(I))=c<<(uint(aw)%64)|c&ax<<(uint(ay)%64)|(c&az<<(uint(aA)%64)|c&aB<<(uint(aC)%64))|(int64(uint64(c)>>(uint(aC)%64))&aB|int64(uint64(c)>>(uint(aA)%64))&az|(int64(uint64(c)>>(uint(ay)%64))&ax|int64(uint64(c)>>(uint(aw)%64))))
aR=int32(*_u8(a,uint32(l0)+21))
if aR!=0{goto s
}
e: *_i32(a,uint32(f)+20)=1
goto a
t:o=i
p=j
X=0
u:Y=4
a1= *_f32(a,uint32(o-Y))
a2= *_f32(a,uint32(p-Y))
if base.F32_lt(a1,a2)!=0{goto b
}
a3= *_f32(a,uint32(o))
a4= *_f32(a,uint32(p))
if base.F32_gt(a3,a4)!=0{goto b
}
Z=8
aa=X+2
if uint32(aa)<uint32(d){o=o+Z
p=p+Z
X=aa
goto u
}
goto a
j:if d==0{goto a
}
goto t
l:q=i
g=j
ab=0
v:ac= *_i32(a,uint32(g))
ad= *_i32(a,uint32(q))
if ad<ac{goto w
}
ae=ad
x: *_i32(a,uint32(g))=ae
af=4
ag=g-af
ah= *_i32(a,uint32(ag))
ai= *_i32(a,uint32(q-af))
if ah<ai{goto y
}
aj=ai
z: *_i32(a,uint32(ag))=aj
ak=8
al=ab+2
if uint32(al)<uint32(d){q=q+ak
g=g+ak
ab=al
goto v
}
goto r
w:ae=ac
goto x
y:aj=ah
goto z
n:aF=aD
goto o
p:aI=aG
goto q
s:s=8
ar=0
A:as=4
C= *_i32(a,uint32(s+t))
at=8
*_i32(a,uint32(b+s+as))=int32(uint32((C^base.I32_rotr(C,int32(16)))&-16711936)>>(uint(at)%32))^base.I32_rotr(C,at)
au=ar+1
aS=int32(*_u8(a,uint32(l0)+21))
if uint32(au)<uint32(aS){s=s+as
ar=au
goto A
}
goto e
goto e
}
func Fn24800(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,f,J,b,g,o,p,K,L,q,N,r,s,O,t,P int32
var i,Q,R,S,u,T,v,U,V,W,w,X,Y,Z,j,k int32
var x,y,aa,ab,ac,ad,ae,z,af,ag,A,B,ah,C,D,E int32
var F,ai,aj,ak,al,l,am,G,H,n,an,ao,ap,aq,c,ar int32
var as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH int32
var aI,I int32
var d,aJ,e int64
_=ab
h=l2
f=0
J=m.G0
b=J-160
m.G0=b
*_i32(a,uint32(b)+100)=f
*_i32(a,uint32(b)+96)=f
*_i32(a,uint32(b)+92)=f
g= *_i32(a,uint32(l4))
if g==f{goto d
}
*_i32(a,uint32(l4))=0
o= *_i32(a,uint32(g)+12)
if o!=0{goto g
}
h:K= *(*int32)(unsafe.Add(a,_consts[68]))
m.T0[K].(func(*base.Module,int32))(m,g)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d:d=0
*_i64(a,uint32(b)+148)=d
*_i64(a,uint32(b)+140)=d
*_i64(a,uint32(b)+132)=d
*_i64(a,uint32(b)+124)=d
*_i64(a,uint32(b)+116)=d
*_i64(a,uint32(b)+108)=d
q=Fn25201(m,l0,1,b+96,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if q!=0{goto i
}
P= *_i32(a,uint32(b)+96)
i=Fn24954(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+104)=i
if i==0{goto j
}
v=27
U=Fn25201(m,l0,5,b+92,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
switch U{case 0:goto k
default:c=v
case 14:goto l
}
b:ar= *_i32(a,uint32(b)+132)
as= *(*int32)(unsafe.Add(a,_consts[68]))
m.T0[as].(func(*base.Module,int32))(m,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(b)+136)
av= *(*int32)(unsafe.Add(a,_consts[68]))
m.T0[av].(func(*base.Module,int32))(m,au)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(b)+140)
ay= *(*int32)(unsafe.Add(a,_consts[68]))
m.T0[ay].(func(*base.Module,int32))(m,ax)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b)+152)=0
e=0
*_i64(a,uint32(b)+144)=e
*_i64(a,uint32(b)+136)=e
*_i64(a,uint32(b)+128)=e
*_i64(a,uint32(b)+120)=e
*_i64(a,uint32(b)+112)=e
*_i64(a,uint32(b)+104)=e
aA= *_i32(a,uint32(b)+96)
aB= *(*int32)(unsafe.Add(a,_consts[68]))
m.T0[aB].(func(*base.Module,int32))(m,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(b)+92)
aE= *(*int32)(unsafe.Add(a,_consts[68]))
m.T0[aE].(func(*base.Module,int32))(m,aD)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(b)+100)
aH= *(*int32)(unsafe.Add(a,_consts[68]))
m.T0[aH].(func(*base.Module,int32))(m,aG)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
I=c
m:m.G0=b+160
return I
g:p=o-1
*_i32(a,uint32(g)+12)=p
if p!=0{goto d
}
goto h
a:return 0
i:r=3
s=q-5
if uint32(s)<=uint32(r){goto n
}
t=r
o:I=t
goto m
n:O=int32(*_u8(a,uint32(s)+uint32(_consts[67])))
t=O
goto o
j:R= *_i32(a,uint32(l1)+2164)
S= *_i32(a,uint32(b)+96)
*_i32(a,uint32(b))=S
if R&4!=0{goto p
}
u=9844351
q: *_i32(a,uint32(b)+4)=u
Fn24486(m,l1,8606937,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c=1
goto b
p:u=9516486
goto q
e:if j!=0{goto r
}
k=9844351
s: *_i32(a,uint32(b)+108)=k
x=Fn37997(m,k)
a=m.M
*_i32(a,uint32(b)+112)=x
if x!=0{goto t
}
aJ= *_i64(a,uint32(b)+108)
*_i64(a,uint32(b)+116)=aJ
u:if h!=0{goto v
}
z=b+148
af=int32(*_u8(a,uint32(l0)+38))
if af&1!=0{goto w
}
A= *_i32(a,uint32(l0))
if A==0{goto f
}
B=Fn24954(m,A)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if B==0{goto f
}
C=int32(*_u16(a,uint32(B)+28))
if C!=0{D=C
E=0
goto x
}
f:D=0
E=15
x: *_u16(a,uint32(z))=uint16(D)
F=E
y:switch F{case 0:goto c
default:case 7:c=27
goto b
}
ai= *_i32(a,uint32(b)+104)
aj=int32(*_u8(a,uint32(ai)+24))
if aj&16!=0{goto c
}
c=3
goto b
z:Z= *_i32(a,uint32(b)+92)
j=Z
goto e
k:w= *_i32(a,uint32(b)+92)
X=Fn37997(m,w)
a=m.M
if uint32(X)<65536{j=w
goto e
}
*_i32(a,uint32(b)+16)=65535
Fn24486(m,l1,9537866,b+16)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c=3
goto b
l:W=int32(*_u8(a,uint32(i)+24))
if W&16!=0{goto z
}
c=v
goto b
r:k=j
goto s
t:y=Fn24794(m,l1,b+104,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if y==0{goto u
}
c=y
goto b
c:if l3!=0{goto A
}
ak=Fn25201(m,l0,10,b+100,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==7{c=27
goto b
}
l= *_i32(a,uint32(b)+100)
if l==0{goto B
}
*_i32(a,uint32(b)+124)=l
am=Fn37997(m,l)
a=m.M
G=am
H=b+128
C: *_i32(a,uint32(H))=G
B:n=Fn24795(m,b+104,l4)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if n==0{goto D
}
*_i32(a,uint32(b)+32)=n
ao= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+36)=ao
ap=int32(*_u16(a,uint32(b)+148))
*_i32(a,uint32(b)+40)=ap
Fn24486(m,l1,8444233,b+32)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c=n
goto b
v: *_i32(a,uint32(b)+48)=h
ab=Fn24725(m,b- -64,16,9106399,b+48)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn25203(m,l0,6,b- -64,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{c=27
goto b
}
*_u16(a,uint32(b)+148)=uint16(h)
goto c
w:ag=int32(*_u16(a,uint32(l0)+36))
*_u16(a,uint32(z))=uint16(ag)
F=0
goto y
A:G=l3
H=b+144
goto C
D:c=0
goto b
}
func Fn25358(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var J,an,b,ao,ap,K,aq,ar,as,at,au,av,L,j,N,k int32
var O,aw,l,ax,s,ay,P,t,u,Q,v,w,R,S,T,x int32
var U,y,az,V,W,X,z,A,e,d,aA,h,aB,aC,n,aD int32
var B,aE,Y,C,D,Z,E,F,aa,ab,ac,G,ad,H,aF,I int32
var aG,ae,aH,aI,o,aJ,af,aK,aL,aM,aN,p,aO,q,aP,aQ int32
var r,aR,aS,ag,ah,aT,ai,aU,aj,i,ak,aV,aW,aX,f,al int32
var aY,g,aZ,am,a0,a1,a2,a3,c int32
var a4,a5,a6,a7,a8,a9,ba,bb int64
J=0
an=m.G0
b=an-80
m.G0=b
*_i32(a,uint32(l4))=J
ao= *_i32(a,uint32(l1))
if ao!=922961{c=43
goto a
}
if l0==0{goto d
}
ap=int32(*_u8(a,uint32(l0)+1075))
if ap&64==0{goto d
}
K= *_i32(a,uint32(l0)+2064)
if K!=0{goto o
}
as= *(*int32)(unsafe.Add(a,_consts[69]))
if as<=0{goto d
}
p:at= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+36)=at
*_i32(a,uint32(b)+32)=l2
Fn24500(m,l0,8534650,b+32)
a=m.M
au=m.ExcPending
if au!=0{goto e
}
d:av= *_i32(a,uint32(l1)+8)
if av==0{goto h
}
L=J
j=0
q:N= *_i32(a,uint32(l1)+4)
k=N+j
O= *_i32(a,uint32(k))
if O==0{goto c
}
aw=Fn37990(m,l2,O)
a=m.M
if aw!=0{goto c
}
l= *_i32(a,uint32(k+4))
if l3==0{goto r
}
s= *_i32(a,uint32(l3)+12)
if l==0{goto i
}
if s==0{goto i
}
ay=Fn37990(m,l,s)
a=m.M
P=base.B2i32(ay==0)
s:if P==0{goto c
}
t= *_i32(a,uint32(k+8))
u= *_i32(a,uint32(l3)+48)
Q=0
if t==Q{goto j
}
if u==0{goto j
}
v=t
w=u
R=Q
t:S=int32(*_u8(a,uint32(w)))
T=int32(*_u8(a,uint32(v)))
x=R|base.I32_extend8_s(S^T)
if T==0{y=x
goto k
}
U=1
if S!=0{v=v+U
w=w+U
R=x
goto t
}
y=x
k:if y!=0{goto c
}
az= *_i32(a,uint32(l1)+4)
V=az
u: *_i32(a,uint32(l4))=j+V
c=0
a:m.G0=b+80
return c
o:aq= *_i32(a,uint32(K)+4)
if aq<=0{goto d
}
ar= *(*int32)(unsafe.Add(a,_consts[69]))
if 0<ar{goto p
}
goto d
e:return 0
h:g=0
if l0==g{c=g
goto a
}
aZ=int32(*_u8(a,uint32(l0)+1075))
if aZ&64==0{c=g
goto a
}
am= *_i32(a,uint32(l0)+2064)
if am!=0{goto v
}
a2= *(*int32)(unsafe.Add(a,_consts[69]))
if a2<=0{c=g
goto a
}
w: *_i32(a,uint32(b))=l2
Fn24500(m,l0,8613420,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto e
}
c=g
goto a
x:if X==0{goto h
}
z=0
A=z
e=z
d=z
y:aA= *_i32(a,uint32(l1)+4)
h=aA+e
aB= *_i32(a,uint32(h))
if aB!=0{f=d
goto b
}
aC=int32(*_u8(a,uint32(h+108)))
if aC&1==0{f=d
goto b
}
n= *_i32(a,uint32(h+4))
if l3==0{goto z
}
B= *_i32(a,uint32(l3)+12)
if n==0{goto l
}
if B==0{goto l
}
aE=Fn37990(m,n,B)
a=m.M
Y=base.B2i32(aE==0)
A:if Y==0{f=d
goto b
}
C= *_i32(a,uint32(h+8))
D= *_i32(a,uint32(l3)+48)
Z=0
if C==Z{goto m
}
if D==0{goto m
}
E=C
F=D
aa=Z
B:ab=int32(*_u8(a,uint32(F)))
ac=int32(*_u8(a,uint32(E)))
G=aa|base.I32_extend8_s(ab^ac)
if ac==0{H=G
goto n
}
ad=1
if ab!=0{E=E+ad
F=F+ad
aa=G
goto B
}
H=G
n:if H!=0{f=d
goto b
}
C:if d==0{goto D
}
I=d
E:aG= *_i32(a,uint32(l1)+4)
ae=Fn24649(m,aG+e+36,32,l2,I,b+48)
a=m.M
aH=m.ExcPending
if aH!=0{goto e
}
if ae!=0{c=ae
goto a
}
aI= *_i32(a,uint32(l1)+4)
o=aI+e
a4= *_i64(a,uint32(o+68))
a5= *_i64(a,uint32(b)+48)
a6= *_i64(a,uint32(o+76))
a7= *_i64(a,uint32(b)+56)
a8= *_i64(a,uint32(o+84))
a9= *_i64(a,uint32(b- -64))
ba= *_i64(a,uint32(o+92))
bb= *_i64(a,uint32(b+72))
if a4^a5|(a6^a7)|(a8^a9|(ba^bb))!=0{f=I
goto b
}
if l0==0{goto f
}
aJ=int32(*_u8(a,uint32(l0)+1075))
if aJ&64==0{goto f
}
af= *_i32(a,uint32(l0)+2064)
if af!=0{goto F
}
aM= *(*int32)(unsafe.Add(a,_consts[69]))
if aM<=0{goto f
}
G: *_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+16)=A
Fn24500(m,l0,8628835,b+16)
a=m.M
aN=m.ExcPending
if aN!=0{goto e
}
f:p=0
aO= *(*int32)(unsafe.Add(a,_consts[70]))
q=m.T0[aO].(func(*base.Module,int32)int32)(m,l2)
a=m.M
aP=m.ExcPending
if aP!=0{goto e
}
aQ= *_i32(a,uint32(l1)+4)
r=aQ+e
*_i32(a,uint32(r))=q
if q==0{goto H
}
aR= *_i32(a,uint32(r+4))
if aR!=0{i=p
goto g
}
aS= *_i32(a,uint32(r+8))
if aS!=0{i=p
goto g
}
ag=Fn37997(m,q)
a=m.M
if uint32(ag)<3{i=p
goto g
}
ah=q+ag
aT=int32(*_u8(a,uint32(ah-1)))
if aT!=71{i=p
goto g
}
ai=2
aU=int32(*_u8(a,uint32(ah-ai)))
if aU==58{goto I
}
aj=0
J:i=aj
g:ak=r+108
aV=int32(*_u8(a,uint32(ak)))
aW=aV&253|i
*_u8(a,uint32(ak))=uint8(aW)
aX= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l4))=aX+e
c=0
goto a
c:W=L+1
X= *_i32(a,uint32(l1)+8)
if uint32(W)<uint32(X){L=W
j=j+112
goto q
}
goto x
r:if l!=0{goto c
}
ax= *_i32(a,uint32(k+8))
if ax!=0{goto c
}
V=N
goto u
i:P=base.B2i32(l|s==0)
goto s
j:y=base.B2i32(t|u!=0)
goto k
b:al=A+1
aY= *_i32(a,uint32(l1)+8)
if uint32(al)<uint32(aY){A=al
e=e+112
d=f
goto y
}
goto h
z:if n!=0{f=d
goto b
}
aD= *_i32(a,uint32(h+8))
if aD!=0{f=d
goto b
}
goto C
l:Y=base.B2i32(n|B==0)
goto A
m:H=base.B2i32(C|D!=0)
goto n
D:aF=Fn37997(m,l2)
a=m.M
I=aF
goto E
F:aK= *_i32(a,uint32(af)+4)
if aK<=0{goto f
}
aL= *(*int32)(unsafe.Add(a,_consts[69]))
if 0<aL{goto G
}
goto f
H:c=27
goto a
I:aj=ai
goto J
v:a0= *_i32(a,uint32(am)+4)
if a0<=0{c=g
goto a
}
a1= *(*int32)(unsafe.Add(a,_consts[69]))
if 0<a1{goto w
}
c=g
goto a
}
func Fn25982(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64,l5 int32)int32{a:=m.M
var aq,b,ar,u,K,L,i,N,as,v,O,w,n,x,o,y int32
var p,z,at,c,h,P,au,Q,R,av,A,aw,B,S,C,T int32
var U,ax,V,W,ay,X,Y,q,az,aA,j,Z,D,aa,ab,aB int32
var aC,aD,E,aE,aF,e,aG,ac,aH,ad,F,r,ae,s,aI,aJ int32
var k,af,G,ag,ah,aK,aL,aM,H,aN,aO,f,aP,aQ,ai,aj int32
var ak,aR,al,t,aS,aT,l,am,I,an,ao,aU,aV,aW,J,aX int32
var aY,g,aZ,a0,a1,d int32
var a2,ap int64
aq=m.G0
b=aq-48
m.G0=b
if l4==0{goto e
}
a2=int64(*_u32(a,uint32(l1)+12))
if uint64(a2)<=uint64(l4){goto e
}
Fn25952(m,l5,9146837,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
d=9
a:m.G0=b+48
return d
e:ap=0
*_i64(a,uint32(b)+40)=ap
*_i64(a,uint32(b)+32)=ap
u= *_i32(a,uint32(l1)+100)
if u==0{goto m
}
K=b+32
L= *_i32(a,uint32(l1)+92)
i=L
N=u
n:as= *_i32(a,uint32(i))
v=base.B2i32(as!=2020356449)
if v==0{goto o
}
O=N-1
if O!=0{i=i+72
N=O
goto n
}
c=0
d:h=L
P=u
p:au= *_i32(a,uint32(h))
if au!=1818588012{goto q
}
R=0
if v==R{goto r
}
A=R
s: *_i32(a,uint32(l1)+176)=A
aw=int32(*_u16(a,uint32(h+8)))
if aw==65535{goto t
}
*_i32(a,uint32(l0)+16)=1
if c==0{goto u
}
B=int32(*_u16(a,uint32(h+8)))
if uint32(c)<=uint32(B){goto v
}
S=0
C=S
T=S
w:U=255
ax= *_i32(a,uint32(b+32+C&U<<2))
V=ax+T
W=C+1
if uint32(W&U)<=uint32(B){C=W
T=V
goto w
}
X=V
x:Y=0
q= *_i32(a,uint32(l0)+8)
az= *_i32(a,uint32(l0)+12)
if q==az{goto y
}
E=q
z: *_i32(a,uint32(l0)+8)=E+1
aE= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(l0)+4)
e=aE+aF*E
f:if e==0{goto A
}
*_i32(a,uint32(e)+32)=X
*_i64(a,uint32(e)+24)=0
aG= *_i32(a,uint32(l1))
*_i32(a,uint32(e)+16)=aG
ac=int32(*_u16(a,uint32(h+8)))
if 3<uint32(ac){goto B
}
*_i32(a,uint32(e)+40)=1
*_u8(a,uint32(e)+36)=uint8(ac)
g:d=0
goto a
c:return 0
b:al=0
t= *_i32(a,uint32(l0)+8)
aS= *_i32(a,uint32(l0)+12)
if t==aS{goto C
}
J=t
D: *_i32(a,uint32(l0)+8)=J+1
aX= *_i32(a,uint32(l0))
aY= *_i32(a,uint32(l0)+4)
g=aX+aY*J
h:if g==0{goto E
}
*_i64(a,uint32(g)+24)=0
*_i32(a,uint32(g)+40)=1
aZ=255
*_u8(a,uint32(g)+36)=uint8(aZ)
a0= *_i32(a,uint32(l1))
*_i32(a,uint32(g)+16)=a0
a1= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(g)+32)=a1
goto g
m: *_i32(a,uint32(l1)+176)=0
goto b
o:w= *_i32(a,uint32(l1)+12)
n= *_i32(a,uint32(i+8))
if n==0{goto F
}
if uint32(w)<=uint32(n){z=0
goto i
}
*_i32(a,uint32(b)+32)=n
x=w-n
o= *_i32(a,uint32(i+12))
if o==0{goto G
}
if uint32(x)<=uint32(o){z=1
goto i
}
*_i32(a,uint32(b)+36)=o
y=x-o
p= *_i32(a,uint32(i+16))
if p==0{goto H
}
if uint32(p)<uint32(y){goto I
}
z=2
i: *_i32(a,uint32(b)+16)=z
Fn25952(m,l5,8871608,b+16)
a=m.M
at=m.ExcPending
if at!=0{goto c
}
d=9
goto a
F: *_i32(a,uint32(b+32))=w
c=1
goto d
I: *_i32(a,uint32(b)+40)=p
*_i32(a,uint32(b)+44)=y-p
c=4
goto d
G: *_i32(a,uint32(K|4))=x
c=2
goto d
H: *_i32(a,uint32(K|8))=y
c=3
goto d
v: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=B
Fn25952(m,l5,9517201,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto c
}
d=9
goto a
j:if l3==0{goto k
}
if uint32(c)<=uint32(l3){goto k
}
Fn25952(m,l5,9528204,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto c
}
d=9
goto a
J: *_i32(a,uint32(l1)+176)=1
if l2==0{goto b
}
goto j
t:if l2==0{goto b
}
if A==0{goto b
}
goto j
u:ay= *_i32(a,uint32(l1)+12)
X=ay
goto x
K:if v==0{goto J
}
*_i32(a,uint32(l1)+176)=0
goto b
q:Q=P-1
if Q!=0{h=h+72
P=Q
goto p
}
goto K
r:av=int32(*_u16(a,uint32(h+8)))
A=base.B2i32(av==65535)
goto s
y:aA= *_i32(a,uint32(l0)+4)
j=aA*q
if j|q<0{e=Y
goto f
}
Z= *_i32(a,uint32(l0))
D=Fn25953(m,j<<1)
a=m.M
if D==0{e=Y
goto f
}
*_i32(a,uint32(l0))=D
aa=0
ab=base.B2i32(j==aa)
if ab==aa{goto L
}
M:if ab==0{goto N
}
O:aC= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=aC<<1
Fn38023(m,Z)
a=m.M
aD= *_i32(a,uint32(l0)+8)
E=aD
goto z
L:base.MemoryFill(m,j+D,int32(0),j)
goto M
N:aB= *_i32(a,uint32(l0))
base.MemoryCopy(m,aB,Z,j)
goto O
A:d=26
goto a
B:d=29
goto a
k: *_i32(a,uint32(l0)+16)=1
if c==0{goto g
}
ad=0
F=ad
r=ad
P:ae=0
s= *_i32(a,uint32(l0)+8)
aI= *_i32(a,uint32(l0)+12)
if s==aI{goto Q
}
H=s
R: *_i32(a,uint32(l0)+8)=H+1
aN= *_i32(a,uint32(l0))
aO= *_i32(a,uint32(l0)+4)
f=aN+aO*H
l:if f==0{goto S
}
aP=255
*_u8(a,uint32(f)+36)=uint8(aP)
*_i64(a,uint32(f)+24)=base.I64_extend_i32_u(F)
aQ= *_i32(a,uint32(l1))
*_i32(a,uint32(f)+16)=aQ
ai=0
*_i32(a,uint32(f)+40)=base.B2i32(r==ai)
aj= *_i32(a,uint32(b+32+r))
*_i32(a,uint32(f)+32)=aj
ak=r+4
if c<<2!=ak{F=F+aj
r=ak
goto P
}
d=ai
goto a
Q:aJ= *_i32(a,uint32(l0)+4)
k=aJ*s
if k|s<0{f=ae
goto l
}
af= *_i32(a,uint32(l0))
G=Fn25953(m,k<<1)
a=m.M
if G==0{f=ae
goto l
}
*_i32(a,uint32(l0))=G
ag=0
ah=base.B2i32(k==ag)
if ah==ag{goto T
}
U:if ah==0{goto V
}
W:aL= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=aL<<1
Fn38023(m,af)
a=m.M
aM= *_i32(a,uint32(l0)+8)
H=aM
goto R
T:base.MemoryFill(m,k+G,int32(0),k)
goto U
V:aK= *_i32(a,uint32(l0))
base.MemoryCopy(m,aK,af,k)
goto W
S:d=26
goto a
C:aT= *_i32(a,uint32(l0)+4)
l=aT*t
if l|t<0{g=al
goto h
}
am= *_i32(a,uint32(l0))
I=Fn25953(m,l<<1)
a=m.M
if I==0{g=al
goto h
}
*_i32(a,uint32(l0))=I
an=0
ao=base.B2i32(l==an)
if ao==an{goto X
}
Y:if ao==0{goto Z
}
aa:aV= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=aV<<1
Fn38023(m,am)
a=m.M
aW= *_i32(a,uint32(l0)+8)
J=aW
goto D
X:base.MemoryFill(m,l+I,int32(0),l)
goto Y
Z:aU= *_i32(a,uint32(l0))
base.MemoryCopy(m,aU,am,l)
goto aa
E:d=26
goto a
}
func Fn26998(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var K,by,x,L,N,y,ao,ap,bz,p,aq,T,q,bA,U,h int32
var k,z,A,B,bB,ar,as,bC,r,bD,bE,bF,bG,at,bH,au int32
var bI,av,aw,bJ,bK,ax,bL,bM,bN,ay,az,bO,V,W,X,Y int32
var Z,aa,ab,bP,bQ,aA,aB,aC,bR,aD,bS,aE,aF,bT,bU,aG int32
var bV,bW,bX,aH,aI,aJ,aK,aL,c,e,i,s,O,aM,bY,t int32
var bZ,aN,j,l,C,D,E,b0,aO,aP,b1,u,b2,b3,b4,b5 int32
var aQ,b6,aR,b7,aS,aT,b8,b9,aU,ca,cb,cc,aV,aW,cd,ac int32
var ad,ae,af,aX,aY,P,ce,cf,aZ,a0,cg,a1,ch,a2,a3,ci int32
var cj,a4,ck,cl,cm,a5,a6,b,d,g,F,cn,G,co,cp,a7 int32
var a8,a9,cq,ba,cr,bb,bc,cs,ct,bd,cu,cv,cw,be,bf,n int32
var v,f,H,bg,I,cx,cy,bh,bi,ag,bj,ah,w,Q,bk,ai int32
var aj,ak,cz,al,cA,am,cB,cC,cD,bl,bm,R,bn,an,cE,bo int32
var cF,cG,bp,cH,cI,cJ,S,cK,J,cL,cM,bq,cN,br,cO,bs int32
var bt,cP,cQ,bu,cR,cS,cT,bv,bw,bx,o int32
K=0
by=m.G0
x=by-16
m.G0=x
L= *_i32(a,uint32(l1)+4)
N= *_i32(a,uint32(l1))
y= *_i32(a,uint32(l1)+8)
ao=int32(*_u8(a,uint32(l1)+4053))
ap= *_i32(a,uint32(l1)+4048)
bz= *_i32(a,uint32(ap))
p=int32(*_u8(a,uint32(bz)+16))
aq=int32(*_u8(a,uint32(l1)+4052))
if aq!=1{goto l
}
T=int32(*_u8(a,uint32(l1)+uint32(_consts[71])))
q= *_i32(a,uint32(ap-y<<2))
bA=int32(*_u8(a,uint32(q)))
U=int32(*_u8(a,uint32(bA)+uint32(_consts[72])))
if uint32(U)<uint32(T){goto m
}
Z=base.I32_rem_s(L,U)
aa=base.B2i32(Z<=0)
ab=base.B2i32(U-Z<=T)
bP=int32(*_u8(a,uint32(q)+16))
if bP!=p{c=l2
e=l3
i=K
s=aa
O=ab
goto e
}
bQ=int32(*_u8(a,uint32(q)+17))
if bQ!=255{c=l2
e=l3
i=K
s=aa
O=ab
goto e
}
aA=1
aB=0
aC=int32(*_u8(a,uint32(q)))
bR=int32(*_u8(a,uint32(aC)+uint32(_consts[73])))
aD=2
bS=base.I32_div_s(base.I32_extend16_s(-1*bR),aD)
aE=3
aF=8
*_i32(a,uint32(l2)+4)=aB+base.I32_extend16_s(bS)<<(uint(aE)%32)-aF
bT=int32(*_u8(a,uint32(aC)+uint32(_consts[74])))
bU=base.I32_div_s(base.I32_extend16_s(aA*bT),aD)
aG=(aB-Z)<<5+base.I32_extend16_s(bU)<<(uint(aE)%32)-aF
*_i32(a,uint32(l2))=aG
bV=int32(*_i16(a,uint32(q)+10))
*_i32(a,uint32(l3))=aG+bV
bW= *_i32(a,uint32(l2)+4)
bX=int32(*_i16(a,uint32(q)+8))
*_i32(a,uint32(l3)+4)=bW+bX
aH=8
c=l2+aH
e=l3+aH
i=aA
s=aa
O=ab
e:if ao&1==0{b=c
d=e
g=i
F=s
goto b
}
aM=int32(*_u8(a,uint32(l1)+uint32(_consts[75])))
bY= *_i32(a,uint32(l1)+4048)
t= *_i32(a,uint32(bY-4))
bZ=int32(*_u8(a,uint32(t)))
aN=int32(*_u8(a,uint32(bZ)+uint32(_consts[76])))
if uint32(aN)<uint32(aM){goto n
}
aX=0
aY=base.I32_rem_s(N,aN)
if aY<=aX{goto o
}
P=aX
p:ce=int32(*_u8(a,uint32(t)+16))
if ce!=p{b=c
d=e
g=i
F=P
goto b
}
cf=int32(*_u8(a,uint32(t)+17))
if cf!=255{b=c
d=e
g=i
F=P
goto b
}
aZ=0
a0=int32(*_u8(a,uint32(t)))
cg=int32(*_u8(a,uint32(a0)+uint32(_consts[73])))
a1=2
ch=base.I32_div_s(base.I32_extend16_s(1*cg),a1)
a2=3
a3=8
*_i32(a,uint32(c)+4)=(aZ-aY)<<5+base.I32_extend16_s(ch)<<(uint(a2)%32)-a3
ci=int32(*_u8(a,uint32(a0)+uint32(_consts[74])))
cj=base.I32_div_s(base.I32_extend16_s(-1*ci),a1)
a4=aZ+base.I32_extend16_s(cj)<<(uint(a2)%32)-a3
*_i32(a,uint32(c))=a4
ck=int32(*_i16(a,uint32(t)+10))
*_i32(a,uint32(e))=a4+ck
cl= *_i32(a,uint32(c)+4)
cm=int32(*_i16(a,uint32(t)+8))
*_i32(a,uint32(e)+4)=cl+cm
a5=i+1
if 8<=uint32(a5&255){goto c
}
a6=8
b=c+a6
d=e+a6
g=a5
F=P
b:if ao&aq==0{n=b
v=d
f=g
goto d
}
if F==0{n=b
v=d
f=g
goto d
}
cn= *_i32(a,uint32(l1)+4048)
G= *_i32(a,uint32(cn+(y^-1)<<2))
co=int32(*_u8(a,uint32(G)+16))
if co!=p{n=b
v=d
f=g
goto d
}
cp=int32(*_u8(a,uint32(G)+17))
if cp!=255{n=b
v=d
f=g
goto d
}
a7=0
a8= -1
a9=int32(*_u8(a,uint32(G)))
cq=int32(*_u8(a,uint32(a9)+uint32(_consts[73])))
ba=2
cr=base.I32_div_s(base.I32_extend16_s(a8*cq),ba)
bb=3
bc=8
*_i32(a,uint32(b)+4)=a7+base.I32_extend16_s(cr)<<(uint(bb)%32)-bc
cs=int32(*_u8(a,uint32(a9)+uint32(_consts[74])))
ct=base.I32_div_s(base.I32_extend16_s(a8*cs),ba)
bd=a7+base.I32_extend16_s(ct)<<(uint(bb)%32)-bc
*_i32(a,uint32(b))=bd
cu=int32(*_i16(a,uint32(G)+10))
*_i32(a,uint32(d))=bd+cu
cv= *_i32(a,uint32(b)+4)
cw=int32(*_i16(a,uint32(G)+8))
*_i32(a,uint32(d)+4)=cv+cw
be=g+1
if 7<uint32(be&255){goto c
}
bf=8
n=b+bf
v=d+bf
f=be
d:if O==0{o=f
goto a
}
H=int32(*_u8(a,uint32(l1)+uint32(_consts[71])))
bg=int32(*_u8(a,uint32(l1)+uint32(_consts[75])))
if uint32(bg)<uint32(H){goto q
}
I=bg
r:if uint32(I)<=16{goto s
}
bm=0
t:if bm==0{o=f
goto a
}
*_i32(a,uint32(x)+12)=H
*_i32(a,uint32(x)+8)= -1
R=l1+4024
bn=x+8
an=0
cE= *_i32(a,uint32(bn))
bo=cE+N
cF= *_i32(a,uint32(R))
if bo<cF{S=an
goto f
}
cG= *_i32(a,uint32(bn)+4)
bp=cG+L
cH= *_i32(a,uint32(R)+8)
if bp<cH{S=an
goto f
}
cI= *_i32(a,uint32(R)+4)
if cI<=bo{S=an
goto f
}
cJ= *_i32(a,uint32(R)+12)
S=base.B2i32(bp<cJ)
f:if S==0{o=f
goto a
}
cK= *_i32(a,uint32(l1)+4048)
J= *_i32(a,uint32(cK+(H-y)<<2))
cL=int32(*_u8(a,uint32(J)+16))
if cL!=p{o=f
goto a
}
cM=int32(*_u8(a,uint32(J)+17))
if cM!=255{o=f
goto a
}
bq=int32(*_u8(a,uint32(J)))
cN=int32(*_u8(a,uint32(bq)+uint32(_consts[73])))
br=2
cO=base.I32_div_s(base.I32_extend16_s(-1*cN),br)
bs=3
bt=8
*_i32(a,uint32(n)+4)=0+base.I32_extend16_s(cO)<<(uint(bs)%32)-bt
cP=int32(*_u8(a,uint32(bq)+uint32(_consts[74])))
cQ=base.I32_div_s(base.I32_extend16_s(1*cP),br)
bu=H<<5+base.I32_extend16_s(cQ)<<(uint(bs)%32)-bt
*_i32(a,uint32(n))=bu
cR=int32(*_i16(a,uint32(J)+10))
*_i32(a,uint32(v))=bu+cR
cS= *_i32(a,uint32(n)+4)
cT=int32(*_i16(a,uint32(J)+8))
*_i32(a,uint32(v)+4)=cS+cT
bv=8
bw=(f+1)&255
if uint32(bv)<=uint32(bw){goto u
}
bx=bw
v:o=bx
a:m.G0=x+16
return o&255
c:o=8
goto a
g:c=aI
e=aJ
i=aK
s=1
O=aL
goto e
l:aI=l2
aJ=l3
aK=K
aL=1
goto g
m:h=l2
k=l3
z=0
A=K
B=T
w:bB= *_i32(a,uint32(l0)+484)
ar=bB-L
if ar<B{goto x
}
as=B
y:if as<=z{aI=h
aJ=k
aK=A
aL=1
goto g
}
bC= *_i32(a,uint32(l1)+4048)
r= *_i32(a,uint32(bC+(z-y)<<2))
bD=int32(*_u8(a,uint32(r)))
bE=int32(*_u8(a,uint32(bD)+uint32(_consts[72])))
bF=int32(*_u8(a,uint32(r)+16))
if bF!=p{V=h
W=k
X=A
Y=B
goto h
}
bG=int32(*_u8(a,uint32(r)+17))
if bG!=255{V=h
W=k
X=A
Y=B
goto h
}
at=int32(*_u8(a,uint32(r)))
bH=int32(*_u8(a,uint32(at)+uint32(_consts[73])))
au=2
bI=base.I32_div_s(base.I32_extend16_s(-1*bH),au)
av=3
aw=8
*_i32(a,uint32(h)+4)=0+base.I32_extend16_s(bI)<<(uint(av)%32)-aw
bJ=int32(*_u8(a,uint32(at)+uint32(_consts[74])))
bK=base.I32_div_s(base.I32_extend16_s(1*bJ),au)
ax=z<<5+base.I32_extend16_s(bK)<<(uint(av)%32)-aw
*_i32(a,uint32(h))=ax
bL=int32(*_i16(a,uint32(r)+10))
*_i32(a,uint32(k))=ax+bL
bM= *_i32(a,uint32(h)+4)
bN=int32(*_i16(a,uint32(r)+8))
*_i32(a,uint32(k)+4)=bM+bN
ay=A+1
if 7<uint32(ay&255){goto c
}
az=8
bO=int32(*_u8(a,uint32(l1)+uint32(_consts[71])))
V=h+az
W=k+az
X=ay
Y=bO
h:h=V
k=W
z=z+bE
A=X
B=Y
goto w
x:as=ar
goto y
n:j=c
l=e
C=0
D=i
E=aM
z:b0= *_i32(a,uint32(l0)+480)
aO=b0-N
if aO<E{goto A
}
aP=E
B:if aP<=C{b=j
d=l
g=D
F=s
goto b
}
b1= *_i32(a,uint32(l1)+4048)
u= *_i32(a,uint32(b1+C*y<<2-4))
b2=int32(*_u8(a,uint32(u)))
b3=int32(*_u8(a,uint32(b2)+uint32(_consts[76])))
b4=int32(*_u8(a,uint32(u)+16))
if b4!=p{ac=j
ad=l
ae=D
af=E
goto i
}
b5=int32(*_u8(a,uint32(u)+17))
if b5!=255{ac=j
ad=l
ae=D
af=E
goto i
}
aQ=int32(*_u8(a,uint32(u)))
b6=int32(*_u8(a,uint32(aQ)+uint32(_consts[73])))
aR=2
b7=base.I32_div_s(base.I32_extend16_s(1*b6),aR)
aS=3
aT=8
*_i32(a,uint32(j)+4)=C<<5+base.I32_extend16_s(b7)<<(uint(aS)%32)-aT
b8=int32(*_u8(a,uint32(aQ)+uint32(_consts[74])))
b9=base.I32_div_s(base.I32_extend16_s(-1*b8),aR)
aU=0+base.I32_extend16_s(b9)<<(uint(aS)%32)-aT
*_i32(a,uint32(j))=aU
ca=int32(*_i16(a,uint32(u)+10))
*_i32(a,uint32(l))=aU+ca
cb= *_i32(a,uint32(j)+4)
cc=int32(*_i16(a,uint32(u)+8))
*_i32(a,uint32(l)+4)=cb+cc
aV=D+1
if 7<uint32(aV&255){goto c
}
aW=8
cd=int32(*_u8(a,uint32(l1)+uint32(_consts[75])))
ac=j+aW
ad=l+aW
ae=aV
af=cd
i:j=ac
l=ad
C=C+b3
D=ae
E=af
goto z
A:aP=aO
goto B
o:P=s
goto p
q:I=H
goto r
s:cx= *_i32(a,uint32(l0)+uint32(_consts[77]))
cy=int32(*_u8(a,uint32(cx)+28))
bh=int32(*_u8(a,uint32(cy)+uint32(_consts[72])))
bi=bh-1
ag=bi&N
bj=0
ah=L&bi
w=I
j:if bh<=w{goto k
}
if ah&w==0{goto k
}
Q=w<<1
bk=0
if ah&Q==bk{w=Q
goto j
}
if Q&ag==0{w=Q
goto j
}
ai=bk
C:aj=int32(*_u8(a,uint32(l1)+uint32(_consts[71])))
ak=int32(*_u8(a,uint32(l1)+uint32(_consts[75])))
if uint32(aj)<uint32(ak){goto D
}
al=ai
E:if uint32(ak)<uint32(aj){goto F
}
am=al
G:cB= *_i32(a,uint32(l1)+4048)
cC= *_i32(a,uint32(cB))
cD=int32(*_u8(a,uint32(cC)+1))
if cD==6{goto H
}
bl=am
I:bm=bl&1
goto t
J:ai=base.B2i32(ag&I==bj)|base.B2i32(ah&I==bj)
goto C
k:goto J
D:cz=int32(*_u8(a,uint32(l1)+uint32(_consts[78])))
al=cz^1|ai
goto E
F:cA=int32(*_u8(a,uint32(l1)+uint32(_consts[79])))
am=cA&al
goto G
H:bl=(base.B2i32(w&ag==0)|base.B2i32(ak!=aj))&am
goto I
u:bx=bv
goto v
}
func Fn29344(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var ad,b,ae,l,C,o,af,ag,ah,ai,D,E,p,F,aj,q int32
var G,c,r,ak,al,d,e,f,s,am,H,an,ao,I,t,J int32
var g,h,ap,aq,ar,as,u,at,au,av,K,aw,ax,L,N,v int32
var w,x,ay,az,aA,aB,y,O,aC,aD,P,Q,R,S,n,aE int32
var T,aF,aG,U,aH,aI,V,W,aJ,i,j,z,aK,aL,aM,X int32
var aN,Y,Z,A,aO,aa,aP,aQ,aR,aS,aT,aU,aV,aW,aX,B int32
var aY,aZ,ab,a0,a1,ac,k,a2,a3,a4,a5,a6,a7,a8,a9 int32
var ba,bb,bc,bd,be,bf,bg,bh,bi,bj int64
ad=m.G0
b=ad-400
m.G0=b
ae= *_i32(a,uint32(l1)+uint32(_consts[80]))
l= *_i32(a,uint32(ae))
C=16
o=int32(*_i8(a,uint32(l+l8+C)))
af= *_i32(a,uint32(l0)+uint32(_consts[81]))
ag=int32(*_u8(a,uint32(af)+77))
ah=int32(*_u16(a,uint32(l)+155))
ai=int32(*_u8(a,uint32(l)+2))
Fn27629(m,b+396,l8,l+C,int32(uint32(ah)>>4)&3+base.B2i32(uint32((ai-21)&255)<2),l1+11376)
a=m.M
D= *_i32(a,uint32(l1)+uint32(_consts[82]))
E=0
p= *_i32(a,uint32(l0+o<<2)+uint32(_consts[83]))
if 7<uint32((o-1)&255){q=E
goto c
}
F= *_i32(a,uint32(l0+o&255<<2)+uint32(_consts[84]))
if F== -1{q=0
goto c
}
aj= *_i32(a,uint32(l0+F<<2)+uint32(_consts[85]))
q=aj
c:if q!=p{goto h
}
G=E
i:if p!=0{goto j
}
c=0
k:if l8!=0{goto l
}
m:if ag!=0{goto n
}
d=3
o:if c!=0{goto p
}
q:L=int32(*_u8(a,uint32(l2)+uint32(_consts[86])))
N=int32(*_u8(a,uint32(l2)+uint32(_consts[87])))
if uint32(L)<uint32(N){goto r
}
v=N
s:w=int32(*_u8(a,uint32(l0)+uint32(_consts[88])))
x= *_i32(a,uint32(l0)+uint32(_consts[89]))
if uint32(x-1)<=2{goto t
}
if x!=4{goto a
}
if uint32(v)<16{goto a
}
az= *_i32(a,uint32(l1)+uint32(_consts[92]))
if 3<uint32(az){goto a
}
aA= *_i32(a,uint32(l1)+uint32(_consts[93]))
if 191<aA{goto a
}
u:if 8<uint32(w){y=0
goto d
}
aB=int32(*_u8(a,uint32(w)+uint32(_consts[91])))
y=aB
d:O=y&255
aC=Fn29340(m,l0,l1,O)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
P=b+148
Q=int32(*_i16(a,uint32(l3)))
R= -1
S=31
n=3
aE=int32(uint32(Q+int32(uint32(Q^R)>>(uint(S)%32))+n)>>(uint(n)%32))
*_u16(a,uint32(P))=uint16(aE)
T=int32(*_i16(a,uint32(l3)+2))
aF=int32(uint32(T+int32(uint32(T^R)>>(uint(S)%32))+n)>>(uint(n)%32))
*_u16(a,uint32(P)+2)=uint16(aF)
aG= *_i32(a,uint32(b)+148)
*_i32(a,uint32(b)+20)=aG
U=0
Fn29256(m,b+164,l0,l1,l2,b+396,b+20,aC,O,U)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
*_i32(a,uint32(b)+192)=l8
*_i32(a,uint32(b)+188)=l6
*_i32(a,uint32(b)+184)=l5
*_i32(a,uint32(b)+180)=l4
aI= *_i32(a,uint32(b)+148)
*_i32(a,uint32(b)+16)=aI
V=0
W=Fn29272(m,b+16,b+164,5,V,b+308,b+152,V)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
if c==0{goto e
}
i=l1+272
j=b+336
z=d
v:if z==0{goto e
}
aK= *_i32(a,uint32(j)+16)
*_i32(a,uint32(i)+16)=aK
bg= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=bg
bh= *_i64(a,uint32(j))
*_i64(a,uint32(i))=bh
i=i+1336
j=j+20
z=z-1
goto v
h:G=p+1228
goto i
j:c=G
goto k
l:ba= *_i64(a,uint32(l1)+272)
r=l1+272+l8*20
bb= *_i64(a,uint32(r))
*_i64(a,uint32(l1)+272)=bb
bc= *_i64(a,uint32(l1)+280)
bd= *_i64(a,uint32(r)+8)
*_i64(a,uint32(l1)+280)=bd
ak= *_i32(a,uint32(l1)+288)
al= *_i32(a,uint32(r)+16)
*_i32(a,uint32(l1)+288)=al
*_i32(a,uint32(b)+328)=ak
*_i64(a,uint32(b)+320)=bc
*_i64(a,uint32(b)+312)=ba
goto m
n:d=1
goto o
p:e=l8*20+l1+272
f=b+336
s=d
w:if s!=0{goto x
}
H=0
an= *_i32(a,uint32(l1)+224)
ao= *_i32(a,uint32(l1)+228)
if c==H{goto f
}
I=0
if I<d{goto y
}
t=I
z:if 3<=t{goto A
}
J=t
B:g=0
h=l1+248
C:if g==J<<2{goto f
}
ap= *_i32(a,uint32(l1)+uint32(_consts[80]))
aq= *_i32(a,uint32(ap))
ar=int32(*_u8(a,uint32(aq)))
as= *_i32(a,uint32(g+(c+40)))
u=base.B2i32(g!=0)<<2
at= *_i32(a,uint32(c+16+u))
au= *_i32(a,uint32(u+(c+24)))
av= *_i32(a,uint32(u+(c+32)))
K=4
aw= *_i32(a,uint32(h-K))
ax= *_i32(a,uint32(h))
Fn26793(m,h+24,ar,as,at,au,av,an,ao,H,aw,ax)
a=m.M
g=g+K
h=h+1336
goto C
x:am= *_i32(a,uint32(e)+16)
*_i32(a,uint32(f)+16)=am
be= *_i64(a,uint32(e)+8)
*_i64(a,uint32(f)+8)=be
bf= *_i64(a,uint32(e))
*_i64(a,uint32(f))=bf
e=e+1336
f=f+20
s=s-1
goto w
f:goto q
y:t=d
goto z
A:J=3
goto B
r:v=L
goto s
a:y=w
goto d
t:ay= *_i32(a,uint32(x<<2)+uint32(_consts[90]))
if v<ay{goto a
}
goto u
b:return
e:if l8!=0{goto D
}
X=U
E:aN=int32(*_u8(a,uint32(l0)+uint32(_consts[94])))
if aN==0{goto F
}
aW=int32(*_u16(a,uint32(b)+308))
aX=int32(*_u16(a,uint32(b)+310))
*_i32(a,uint32(b)+308)=aW<<3&65528|aX<<19
B=W
g:if l8!=0{goto G
}
H:if B!=2147483647{goto I
}
J: *_i32(a,uint32(l7))=0
ab=b+396
a0= *_i32(a,uint32(D)+uint32(_consts[95]))
a1=m.G0
ac=16
k=a1-ac
m.G0=k
a2=int32(*_u16(a,uint32(l3)))
a3=int32(*_u16(a,uint32(ab)))
a4=a2-a3
*_u16(a,uint32(k)+12)=uint16(a4)
a5=int32(*_u16(a,uint32(l3)+2))
a6=int32(*_u16(a,uint32(ab)+2))
a7=a5-a6
*_u16(a,uint32(k)+14)=uint16(a7)
a8=Fn29264(m,k+12,D,a0)
a=m.M
m.G0=k+ac
a9= *_i32(a,uint32(l7))
*_i32(a,uint32(l7))=(a8*108- -64)>>7+a9
m.G0=b+400
return
D:aL= *_i32(a,uint32(l1)+uint32(_consts[96]))
aM= *_i32(a,uint32(l1+4320+l8<<2))
*_i32(a,uint32(l1)+uint32(_consts[96]))=aM
X=aL
goto E
F:Y=2147483647
if W==Y{B=Y
goto g
}
Z=b+28
A=0
Fn29261(m,Z,l0,l1,l2,b+396,A)
a=m.M
*_i32(a,uint32(b)+120)=l8
*_i32(a,uint32(b)+116)=l6
*_i32(a,uint32(b)+112)=l5
*_i32(a,uint32(b)+108)=l4
*_u8(a,uint32(b)+36)=uint8(A)
aO=int32(*_u16(a,uint32(b)+308))
aa=3
aP=aO<<(uint(aa)%32)
*_u16(a,uint32(b)+24)=uint16(aP)
aQ=int32(*_u16(a,uint32(b)+310))
aR=aQ<<(uint(aa)%32)
*_u16(a,uint32(b)+26)=uint16(aR)
aS= *_i32(a,uint32(l0)+uint32(_consts[97]))
aT= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+12)=aT
aU=m.T0[aS].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l1+224,l0+243744,Z,b+12,b+152,b+308,b+144,b+140,A)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
B=aU
goto g
G:aY= *_i32(a,uint32(b)+328)
*_i32(a,uint32(l1)+288)=aY
bi= *_i64(a,uint32(b)+320)
*_i64(a,uint32(l1)+280)=bi
bj= *_i64(a,uint32(b)+312)
*_i64(a,uint32(l1)+272)=bj
*_i32(a,uint32(l1)+uint32(_consts[96]))=X
goto H
I:aZ= *_i32(a,uint32(b)+308)
*_i32(a,uint32(l3))=aZ
goto J
}
func Fn29736(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int64,l13 int32){a:=m.M
var cl,cm,cn,d,U,V,W,co,X,Y,Z,aa,cp,ab,ac,cq int32
var ad,cr,cs,ct,cu,ae,af,ag,ah,cv,cw,cx,cy,ai,aj,ak int32
var r,s,cz,al,am,t,u,cA,cB,cC,an,e,b,c,f,cD int32
var ao,cE,cF,cG,cH,ap,cI,aq,ar,as,cJ,at,au,cK,av,aw int32
var ax,cL,cM,ay,v,az,aA,aB,aC,cN,cO,aD,aE,cP,aF,cQ int32
var cR,aG,aH,aI,cS,cT,aJ,aK,cU,aL,w,cV,cW,aM,aN,aO int32
var x,cX,cY,aP,aQ,cZ,aR,c0,c1,c2,c3,aS,aT,aU,c4,c5 int32
var c6,c7,aV,aW,c8,aX,y,c9,da,aY,aZ,a0,z,db,dc,a1 int32
var a2,dd,a3,A,a4,de,a5,a6,a7,B,a8,df,a9,ba,bb,bc int32
var bd,be,bf,bg,dg,bh,bi,bj,C,bk,bl,bm,D,dh,di,bn int32
var bo,bp,E,bq,F,dj,dk,br,bs,dl,dm,G,bt,bu,dn,bv int32
var bw,bx,by,H,bz,do,bA,bB,bC,bD,bE,bF,bG,bH,bI,dp int32
var g,dq,I,dr,ds,J,dt,h,du,bJ,bK,dv,bL,bM,dw,dx int32
var K,L,j,dy,dz,dA,dB,dC,bN,bO,bP,bQ,bR,dD,dE,bS int32
var dF,dG,N,O,bT,P,Q,bU,bV,bW,bX,bY,bZ,b0,b1,b2 int32
var b3,b4,b5,R,b6,k,l,n,dH,dI,b7,i,b8,b9,dJ,dK int32
var dL,dM,dN,dO,dP,dQ,dR int32
var o,dS,ca,cb,dT,cc,cd,ce,cf,p,q,S,cg,ch,ci,dU int64
var dV,cj,ck,dW,dX,T int64
cl=m.G0
cm=m.G4
if cl-cm<65536{goto j
}
cn=m.G0
d=cn-48
m.G0=d
U=l1+224
V=int32(*_u8(a,uint32(l6)+uint32(_consts[98])))
W= *_i32(a,uint32(l1)+uint32(_consts[99]))
if W<0{goto k
}
X=V
l:Y=X>>2
Z=int32(*_u8(a,uint32(l6)+uint32(_consts[100])))
aa= *_i32(a,uint32(l1)+uint32(_consts[101]))
if aa<0{goto m
}
ab=Z
n:ac=ab>>2
if Y<=l2{goto a
}
if ac<=l3{goto a
}
cq= *_i32(a,uint32(l1)+uint32(_consts[80]))
ad= *_i32(a,uint32(cq))
cr=int32(*_u8(a,uint32(l6)+uint32(_consts[102])))
cs=int32(*_u8(a,uint32(l6)+uint32(_consts[103])))
ct=int32(*_u8(a,uint32(l6)+uint32(_consts[104])))
cu=int32(*_u8(a,uint32(ad+int32(int64(l2>>(uint(cr)%32)<<(uint(cs)%32))+int64(l3>>(uint(ct)%32)))+134)))
ae=l3+l10
af=l2+l11
ag=int32(*_u8(a,uint32(ad)))
if l5==0{goto o
}
ah=l5<<2
cv=int32(*_u8(a,uint32(ah)+uint32(_consts[105])))
cw=int32(*_u8(a,uint32(af)))
cx=int32(*_u8(a,uint32(ah)+uint32(_consts[106])))
cy=int32(*_u8(a,uint32(ae)))
ai=63
aj=int32(*_u8(a,uint32(ag)+uint32(_consts[100])))
ak=int32(*_u8(a,uint32(ag)+uint32(_consts[98])))
if uint32(ak)<uint32(aj){goto p
}
r=ak
q:if base.I32_popcnt(r)!=1{t=ai
goto d
}
s=base.I32_ctz(r)-3
if 4<uint32(s){t=ai
goto d
}
cz=int32(*_u8(a,uint32(l5)+uint32(_consts[107])))
al=3
am=base.I32_wrap_i64(int64(base.Ui64(int64(17247175169))>>(uint(base.I64_extend_i32_u(s<<(uint(al)%32)))%64)))
t=((base.B2i32(s!=0)&base.B2i32(cz!=am&7)-am<<1)*al+24)&255
d:u=base.B2i32(uint32(cy)<uint32(cx))+base.B2i32(uint32(cw)<uint32(cv))+t
r:o=0
*_i64(a,uint32(l13)+8)=o
*_i64(a,uint32(l13))=o
*_i64(a,uint32(l13)+16)=o
*_i64(a,uint32(l13)+24)=o
cA=1
*_u8(a,uint32(l13)+32)=uint8(cA)
if l5==cu{goto s
}
bV=l5<<2
bW= *_i32(a,uint32(bV)+uint32(_consts[108]))
bX=ac-l3
if bW<bX{goto t
}
bY=bX
u:bZ= *_i32(a,uint32(bV)+uint32(_consts[109]))
b0=Y-l2
if bZ<b0{goto v
}
b1=b0
w:b2=int32(*_u8(a,uint32(l5)+uint32(_consts[110])))
b3=b2<<2
b4= *_i32(a,uint32(b3)+uint32(_consts[109]))
b5= *_i32(a,uint32(b3)+uint32(_consts[108]))
R=d+16
b6=l4
cf=0
k=0
x:if b1<=k{goto y
}
l=b6
n=0
p=cf
z:if n<bY{goto A
}
b6=l
cf=p
k=k+b4
goto x
j:base.Wasm_trap_unreachable()
for{}
k:co= *_i32(a,uint32(U)+24)
X=W>>(uint(co+3)%32)+V
goto l
m:cp= *_i32(a,uint32(U)+20)
ab=aa>>(uint(cp+3)%32)+Z
goto n
a:m.G0=d+48
return
o:u=0
goto r
p:r=aj
goto q
s:cB=int32(*_u8(a,uint32(l5)+uint32(_consts[111])))
cC=int32(*_u8(a,uint32(l5)+uint32(_consts[107])))
an=1
e=0
b=l3+l8
c=l2+l9
f=d+8
switch l5{case 0:goto B
case 1:goto C
case 2:goto D
case 3:goto E
default:}
bh=1
bi=l5<<2
bj= *_i32(a,uint32(bi)+uint32(_consts[108]))
if bj<=bh{goto F
}
C=bj
G:bk= *_i32(a,uint32(bi)+uint32(_consts[109]))
bl=0
bm=bl
D=bl
H:dh=int32(*_u8(a,uint32(b+D)))
di=int32(*_i8(a,uint32(int32(uint32(dh)>>3))+uint32(_consts[112])))
bn=bm+di
bo=D+1
if C!=bo{bm=bn
D=bo
goto H
}
bp=1
if bk<=bp{goto I
}
E=bk
J:bq=bn
F=0
K:dj=int32(*_u8(a,uint32(c+F)))
dk=int32(*_i8(a,uint32(int32(uint32(dj)>>3))+uint32(_consts[112])))
br=bq+dk
bs=F+1
if E!=bs{bq=br
F=bs
goto K
}
dl=int32(*_i8(a,uint32(br)+uint32(_consts[113])))
*_i32(a,uint32(f)+4)=dl
dm=int32(*_u8(a,uint32(l5)+uint32(_consts[114])))
if l6==dm{goto b
}
G=b
bt=0
bu=C
L:dn=int32(*_u8(a,uint32(G)))
bv=bt|dn
bw=1
bx=bu-bw
if bx!=0{G=G+bw
bt=bv
bu=bx
goto L
}
by=0
H=c
bz=E
M:do=int32(*_u8(a,uint32(H)))
bA=by|do
bB=1
bC=bz-bB
if bC!=0{by=bA
H=H+bB
bz=bC
goto M
}
bD=4
bE=bv&7
if uint32(bD)<=uint32(bE){goto N
}
bF=bE
O:bG=4
bH=bA&7
if uint32(bG)<=uint32(bH){goto P
}
bI=bH
Q:dp=int32(*_u8(a,uint32(bF*5+bI)+uint32(_consts[115])))
g=dp
c: *_i32(a,uint32(f))=g
dq= *_i32(a,uint32(d)+8)
I= *_i32(a,uint32(l1+int32(uint32(cB+cC+an)>>(uint(an)%32))*7552+dq<<3)+uint32(_consts[116]))
*_i32(a,uint32(l13)+4)=I
Fn29750(m,l0,l1,l5,l2,l3,l4,l6,d+8,l13,0,l12)
a=m.M
dr=m.ExcPending
if dr!=0{goto e
}
dS= *_i64(a,uint32(l13)+8)
ca=7
cb=int64(*_i32(a,uint32(l1)+uint32(_consts[117])))
dT=int64(*_i32(a,uint32(l13)))
cc=256
cd=9
ce= *_i64(a,uint32(l13)+24)
if dS<<(uint(ca)%64)+(cb*dT+cc)>>(uint(cd)%64)<(cb*base.I64_extend_i32_s(I)+cc)>>(uint(cd)%64)+ce<<(uint(ca)%64){goto R
}
S:J=1
*_u8(a,uint32(l13)+32)=uint8(J)
*_i64(a,uint32(l13)+8)=ce
*_i32(a,uint32(l13))=I
dt= *_i32(a,uint32(l1)+16)
h=0
*_u16(a,uint32(dt+l4<<(uint(J)%32)))=uint16(h)
du= *_i32(a,uint32(l1)+20)
*_u8(a,uint32(du+l4))=uint8(h)
bJ= *_i32(a,uint32(l1)+uint32(_consts[118]))
bK=bJ*l2
dv= *_i32(a,uint32(l1)+uint32(_consts[119]))
*_u8(a,uint32(bK+dv+l3))=uint8(h)
if J<<(uint(l5)%32)&399376==h{goto f
}
bL=2
bM=l5<<(uint(bL)%32)
dw= *_i32(a,uint32(bM)+uint32(_consts[109]))
dx= *_i32(a,uint32(bM)+uint32(_consts[108]))
K=l3+bK
L=0
T:if dw<=L{goto f
}
j=0
U:if dx<=j{goto V
}
dy= *_i32(a,uint32(l1)+uint32(_consts[119]))
*_u8(a,uint32(dy+K+j))=uint8(h)
j=j+4
goto U
b:g=0
goto c
E:aX=e
y=e
W:c9=int32(*_u8(a,uint32(b+y)))
da=int32(*_i8(a,uint32(int32(uint32(c9)>>3))+uint32(_consts[112])))
aY=aX+da
aZ=y+1
if aZ!=8{aX=aY
y=aZ
goto W
}
a0=aY
z=0
X:db=int32(*_u8(a,uint32(c+z)))
dc=int32(*_i8(a,uint32(int32(uint32(db)>>3))+uint32(_consts[112])))
a1=a0+dc
a2=z+1
if a2!=8{a0=a1
z=a2
goto X
}
dd=int32(*_i8(a,uint32(a1)+uint32(_consts[113])))
*_i32(a,uint32(f)+4)=dd
if l6==9{goto b
}
a3=0
A=a3
a4=a3
Y:de=int32(*_u8(a,uint32(b+A)))
a5=a4|de
a6=A+1
if a6!=8{A=a6
a4=a5
goto Y
}
a7=0
B=a7
a8=a7
Z:df=int32(*_u8(a,uint32(B+c)))
a9=a8|df
ba=B+1
if ba!=8{B=ba
a8=a9
goto Z
}
bb=4
bc=a5&7
if uint32(bb)<=uint32(bc){goto aa
}
bd=bc
ab:be=4
bf=a9&7
if uint32(be)<=uint32(bf){goto ac
}
bg=bf
ad:dg=int32(*_u8(a,uint32(bd*5+bg)+uint32(_consts[115])))
g=dg
goto c
D:aL=e
w=e
ae:cV=int32(*_u8(a,uint32(b+w)))
cW=int32(*_i8(a,uint32(int32(uint32(cV)>>3))+uint32(_consts[112])))
aM=aL+cW
aN=w+1
if aN!=4{aL=aM
w=aN
goto ae
}
aO=aM
x=0
af:cX=int32(*_u8(a,uint32(c+x)))
cY=int32(*_i8(a,uint32(int32(uint32(cX)>>3))+uint32(_consts[112])))
aP=aO+cY
aQ=x+1
if aQ!=4{aO=aP
x=aQ
goto af
}
cZ=int32(*_i8(a,uint32(aP)+uint32(_consts[113])))
*_i32(a,uint32(f)+4)=cZ
if l6==6{goto b
}
aR=4
c0=int32(*_u8(a,uint32(b)+3))
c1=int32(*_u8(a,uint32(b)+2))
c2=int32(*_u8(a,uint32(b)+1))
c3=int32(*_u8(a,uint32(b)))
aS=(c0|(c1|(c2|c3)))&7
if uint32(aR)<=uint32(aS){goto ag
}
aT=aS
ah:aU=4
c4=int32(*_u8(a,uint32(c)+3))
c5=int32(*_u8(a,uint32(c)+2))
c6=int32(*_u8(a,uint32(c)+1))
c7=int32(*_u8(a,uint32(c)))
aV=(c4|(c5|(c6|c7)))&7
if uint32(aU)<=uint32(aV){goto ai
}
aW=aV
aj:c8=int32(*_u8(a,uint32(aT*5+aW)+uint32(_consts[115])))
g=c8
goto c
C:av=e
aw=1
ax=e
ak:cL=int32(*_u8(a,uint32(b+ax)))
cM=int32(*_i8(a,uint32(int32(uint32(cL)>>3))+uint32(_consts[112])))
ay=av+cM
v=1
az=0
if aw&v!=0{av=ay
aw=az
ax=v
goto ak
}
aA=ay
aB=az
aC=v
al:cN=int32(*_u8(a,uint32(c+aB)))
cO=int32(*_i8(a,uint32(int32(uint32(cN)>>3))+uint32(_consts[112])))
aD=aA+cO
aE=1
if aC&aE!=0{aA=aD
aB=aE
aC=0
goto al
}
cP=int32(*_i8(a,uint32(aD)+uint32(_consts[113])))
*_i32(a,uint32(f)+4)=cP
if l6==3{goto b
}
aF=4
cQ=int32(*_u8(a,uint32(b)+1))
cR=int32(*_u8(a,uint32(b)))
aG=(cQ|cR)&7
if uint32(aF)<=uint32(aG){goto am
}
aH=aG
an:aI=4
cS=int32(*_u8(a,uint32(c)+1))
cT=int32(*_u8(a,uint32(c)))
aJ=(cS|cT)&7
if uint32(aI)<=uint32(aJ){goto ao
}
aK=aJ
ap:cU=int32(*_u8(a,uint32(aH*5+aK)+uint32(_consts[115])))
g=cU
goto c
B:cD=int32(*_u8(a,uint32(b)))
ao=3
cE=int32(*_i8(a,uint32(int32(uint32(cD)>>(uint(ao)%32)))+uint32(_consts[112])))
cF=int32(*_u8(a,uint32(c)))
cG=int32(*_i8(a,uint32(int32(uint32(cF)>>(uint(ao)%32)))+uint32(_consts[112])))
cH=int32(*_i8(a,uint32(cE+cG)+uint32(_consts[113])))
*_i32(a,uint32(f)+4)=cH
if l6==0{goto b
}
ap=4
cI=int32(*_u8(a,uint32(b)))
aq=cI&7
if uint32(ap)<=uint32(aq){goto aq
}
ar=aq
ar:as=4
cJ=int32(*_u8(a,uint32(c)))
at=cJ&7
if uint32(as)<=uint32(at){goto as
}
au=at
at:cK=int32(*_u8(a,uint32(ar*5+au)+uint32(_consts[115])))
g=cK
goto c
aq:ar=ap
goto ar
as:au=as
goto at
am:aH=aF
goto an
ao:aK=aI
goto ap
ag:aT=aR
goto ah
ai:aW=aU
goto aj
aa:bd=bb
goto ab
ac:bg=be
goto ad
F:C=bh
goto G
I:E=bp
goto J
N:bF=bD
goto O
P:bI=bG
goto Q
e:return
g:if l5==0{goto h
}
if 1<l7{goto h
}
dA= *_i32(a,uint32(l13))
dB= *_i32(a,uint32(l1+u<<3)+uint32(_consts[120]))
*_i32(a,uint32(l13))=dA+dB
h:dC= *_i32(a,uint32(l1)+20)
bN=int32(*_u8(a,uint32(dC+l4)))
bO=l5<<2
bP= *_i32(a,uint32(bO)+uint32(_consts[108]))
if bP!=0{goto au
}
av:bQ= *_i32(a,uint32(bO)+uint32(_consts[109]))
if bQ!=0{goto aw
}
ax:bR=l5<<2
dD= *_i32(a,uint32(bR)+uint32(_consts[105]))
dE= *_i32(a,uint32(bR)+uint32(_consts[106]))
bS=int32(*_u8(a,uint32(l5)+uint32(_consts[114])))
dF=int32(*_u8(a,uint32(bS)+uint32(_consts[121])))
dG=int32(*_u8(a,uint32(bS)+uint32(_consts[122])))
N=af
O=dG
ay:if O!=0{goto az
}
P=ae
Q=dF
aA:if Q!=0{goto aB
}
goto a
aC:dz=0
*_u8(a,uint32(l13)+32)=uint8(dz)
goto g
R:ds=int32(*_u8(a,uint32(l13)+32))
if ds!=1{goto aC
}
goto S
f:goto g
V:K=K+bJ<<(uint(bL)%32)
L=L+4
goto T
au:base.MemoryFill(m,b,bN,bP)
goto av
aw:base.MemoryFill(m,c,bN,bQ)
goto ax
az: *_u8(a,uint32(N))=uint8(dD)
bT=1
N=N+bT
O=O-bT
goto ay
aB: *_u8(a,uint32(P))=uint8(dE)
bU=1
P=P+bU
Q=Q-bU
goto aA
t:bY=bW
goto u
v:b1=bZ
goto w
y:if l5==0{goto a
}
if 1<l7{goto a
}
dQ= *_i32(a,uint32(l13))
dR= *_i32(a,uint32(l1+u<<3)+uint32(_consts[123]))
*_i32(a,uint32(l13))=dQ+dR
goto a
aD:dP=0
*_u8(a,uint32(l13)+32)=uint8(dP)
T=9223372036854775807
*_i64(a,uint32(l13)+24)=T
*_i64(a,uint32(l13)+16)=T
*_i64(a,uint32(l13)+8)=T
*_i64(a,uint32(l13))=2147483647
goto a
A:q=0
*_i64(a,uint32(R))=q
*_i64(a,uint32(R)+8)=q
*_i64(a,uint32(R)+16)=q
*_i64(a,uint32(d)+8)=q
dH=1
*_u8(a,uint32(d)+40)=uint8(dH)
Fn29736(m,l0,l1,l2+k,l3+n,l,b2,l6,l7+1,l8,l9,l10,l11,l12-p,d+8)
a=m.M
dI=m.ExcPending
if dI!=0{goto e
}
b7= *_i32(a,uint32(d)+8)
if b7==2147483647{goto aD
}
i=d+8
b8= *_i32(a,uint32(l13))
if b8!=2147483647{goto aE
}
aF:dJ=0
*_u8(a,uint32(l13)+32)=uint8(dJ)
S=9223372036854775807
*_i64(a,uint32(l13)+24)=S
*_i64(a,uint32(l13)+16)=S
*_i64(a,uint32(l13)+8)=S
*_i64(a,uint32(l13))=2147483647
aG:dW= *_i64(a,uint32(d)+16)
dX=int64(*_i32(a,uint32(l1)+uint32(_consts[117])))
l=l+b4*b5
n=n+b5
p=dW<<7+p+(dX*base.I64_extend_i32_s(b7)+256)>>9
goto z
aH:cg=2147483647
ch=base.I64_extend_i32_s(b9)+base.I64_extend_i32_s(b8)
if cg<=ch{goto aI
}
ci=ch
aJ: *_u32(a,uint32(l13))=uint32(ci)
dK= *_i32(a,uint32(l13)+4)
if dK==0{goto aK
}
aL:dU= *_i64(a,uint32(l13)+8)
dV= *_i64(a,uint32(i)+8)
*_i64(a,uint32(l13)+8)=dU+dV
cj= *_i64(a,uint32(l13)+24)
if cj==9223372036854775807{goto i
}
ck= *_i64(a,uint32(i)+24)
if ck==9223372036854775807{goto i
}
*_i64(a,uint32(l13)+24)=cj+ck
i:dM=int32(*_u8(a,uint32(l13)+32))
dN=int32(*_u8(a,uint32(i)+32))
dO=dM&dN
*_u8(a,uint32(l13)+32)=uint8(dO)
goto aG
aE:b9= *_i32(a,uint32(i))
if b9!=2147483647{goto aH
}
goto aF
aI:ci=cg
goto aJ
aK:dL= *_i32(a,uint32(i)+4)
*_i32(a,uint32(l13)+4)=dL
goto aL
}
func Fn30121(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){c:=m.M
var l,d,x,y,K,z,n,a,b,L,k,o,N,O,f,A int32
var B,C,g,D,p,E,F,G,q,H,P,aD,aE,Q,h,R int32
var I,e,J,i,j,r,S,T,U,V,s,W,X,t,Y,u int32
var Z,aa,ab,ac,v,ad,ae,af,ag,w,ah,ai,aj,ak,al,am int32
var an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC int32
l=0
d=l0<<2
x=l5+d
y=base.B2i32(d==l)
if y==l{goto c
}
d:K=d+x
if y==0{goto e
}
f:z=2
n=1
a=n<<(uint(l4)%32)
b=0-a
L= -1
k=L<<(uint(l4)%32)
o=int32(uint32(int32(int64(k)^int64(L)))>>(uint(n)%32))
N=l3<<(uint(z)%32)
O=(l0-n)<<(uint(z)%32)
A=l2
C=l5
D=l6
E=K
G=x
H=l
f=A
B=C
g=D
p=E
F=G
q=H
g:if q!=l1-n{goto h
}
P=0
i:if P==0{goto j
}
if y==0{goto k
}
l:aD= *(*int32)(unsafe.Add(c,uint32(f)))
*(*int32)(unsafe.Add(c,uint32(g)))=aD
aE= *(*int32)(unsafe.Add(c,uint32(f+O)))
*(*int32)(unsafe.Add(c,uint32(g+O)))=aE
if l0<3{goto b
}
Q=4
h=0
R=l0-z
m:I=h+F
e= *(*int32)(unsafe.Add(c,uint32(I+4)))
J=255
i=int32(uint32(e)>>8)&J
j=e&J
r= *(*int32)(unsafe.Add(c,uint32(I)))
S=j-r&J
if a<=S{goto a
}
if S<=b{goto a
}
T=i-int32(uint32(r)>>8)&255
if a<=T{goto a
}
if T<=b{goto a
}
U=16
V=255
s=int32(uint32(e)>>(uint(U)%32))&V
W=s-int32(uint32(r)>>(uint(U)%32))&V
if a<=W{goto a
}
if W<=b{goto a
}
X=24
t=int32(uint32(e)>>(uint(X)%32))
Y=t-int32(uint32(r)>>(uint(X)%32))
if a<=Y{goto a
}
if Y<=b{goto a
}
u= *(*int32)(unsafe.Add(c,uint32(I+8)))
Z=j-u&255
if a<=Z{goto a
}
if Z<=b{goto a
}
aa=i-int32(uint32(u)>>8)&255
if a<=aa{goto a
}
if aa<=b{goto a
}
ab=s-int32(uint32(u)>>16)&255
if a<=ab{goto a
}
if ab<=b{goto a
}
ac=t-int32(uint32(u)>>24)
if a<=ac{goto a
}
if ac<=b{goto a
}
v= *(*int32)(unsafe.Add(c,uint32(h+(B+Q))))
ad=j-v&255
if a<=ad{goto a
}
if ad<=b{goto a
}
ae=i-int32(uint32(v)>>8)&255
if a<=ae{goto a
}
if ae<=b{goto a
}
af=s-int32(uint32(v)>>16)&255
if a<=af{goto a
}
if af<=b{goto a
}
ag=t-int32(uint32(v)>>24)
if a<=ag{goto a
}
if ag<=b{goto a
}
w= *(*int32)(unsafe.Add(c,uint32(h+(p+Q))))
ah=j-w&255
if a<=ah{goto a
}
if ah<=b{goto a
}
ai=i-int32(uint32(w)>>8)&255
if a<=ai{goto a
}
if ai<=b{goto a
}
aj=s-int32(uint32(w)>>16)&255
if a<=aj{goto a
}
if aj<=b{goto a
}
ak=t-int32(uint32(w)>>24)
if a<=ak{goto a
}
if b<ak{az=e
goto n
}
a:al=24
am=int32(uint32(e)>>(uint(al)%32))
an=am+o+int32(uint32(am)>>(uint(l4)%32))&1
if 255<uint32(an){goto o
}
ao=an&k<<(uint(al)%32)
p:ap=255
aq=j+o+int32(uint32(j)>>(uint(l4)%32))&1
if uint32(ap)<uint32(aq){goto q
}
ar=aq&k
r:as=16
at=255
au=int32(uint32(e)>>(uint(as)%32))&at
av=au+o+int32(uint32(au)>>(uint(l4)%32))&1
if uint32(at)<uint32(av){goto s
}
aw=av&k<<(uint(as)%32)
t:ax=i+o+int32(uint32(i)>>(uint(l4)%32))&1
if 255<uint32(ax){goto u
}
ay=ax&k<<8
v:az=ao|ar|aw|ay
n:aA=4
*(*int32)(unsafe.Add(c,uint32(h+g+aA)))=az
aB=R-1
if aB!=0{h=h+aA
R=aB
goto m
}
b:aC=q+1
if aC!=l1{A=f+N
C=F
D=g+d
E=B
G=p
H=aC
f=A
B=C
g=D
p=E
F=G
q=H
goto g
}
return
c:base.MemoryCopy(m,x,l2,d)
goto d
e:base.MemoryCopy(m,K,l2+l3<<2,d)
goto f
h:P=q
goto i
j:if d==l{goto b
}
base.MemoryCopy(m,g,f,d)
goto b
k:base.MemoryCopy(m,p,f+N,d)
goto l
o:ao= -16777216
goto p
q:ar=ap
goto r
s:aw=16711680
goto t
u:ay=65280
goto v
}
func Fn30397(m*base.Module,l0 int32){a:=m.M
var ag,ah,ai,s,l,aj,ak,t,al,am,an,ao,u,ap,aq,n int32
var v,ar,as,at,w,au,x,y,f,d,b,g,h,e,av,aw int32
var z,A,ax,B,C,ay,D,az,aA,E,F,G,H,I,J,K int32
var L,i,j,N,O,P,Q,R,S,T,o,aB,aC,c,U,aD int32
var V,W,X,Y,aE,aF,aG,Z,aa,ab,p,ac,q,aH,k,aI int32
var ad,aJ,aK,aL,aM,aN,ae,aO,aP,aQ,r,af,aR,aS,aT,aU int32
var aV,aW,aX,aY,aZ,a0 int32
ag=m.G0
ah=m.G4
if ag-ah<65536{goto e
}
ai=m.G0
m.G0=ai-32
s=1
l= *_i32(a,uint32(l0)+328)
if l!=s{goto f
}
c= *_i32(a,uint32(l0)+332)
U=1
*_i32(a,uint32(c)+60)=U
*_i64(a,uint32(c)+52)=4294967297
*_i32(a,uint32(c)+68)=U
aD= *_i32(a,uint32(c)+36)
*_i32(a,uint32(c)+64)=aD
V= *_i32(a,uint32(c)+32)
W= *_i32(a,uint32(c)+12)
X=base.I32_rem_u_s(V,W)
if X!=0{goto g
}
Y=W
h: *_i32(a,uint32(c)+72)=Y
aE= *_i32(a,uint32(c)+28)
*_i32(a,uint32(l0)+360)=0
*_i32(a,uint32(l0)+356)=1
*_i32(a,uint32(l0)+348)=aE
*_i32(a,uint32(l0)+352)=V
aF= *_i32(a,uint32(l0)+420)
aG= *_i32(a,uint32(aF)+12)
if aG!=0{goto b
}
Z=s
i:aa=l0+164
ab=Z
p=l0+332
ac=0
j:q= *_i32(a,uint32(p))
aH= *_i32(a,uint32(q)+76)
if aH==0{goto k
}
r=ab
l:af=ac+1
if af<r{ab=r
p=p+4
ac=af
goto j
}
b:aR= *_i32(a,uint32(l0)+444)
aS= *_i32(a,uint32(aR))
m.T0[aS].(func(*base.Module,int32))(m,l0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l0)+428)
aV= *_i32(a,uint32(aU))
m.T0[aV].(func(*base.Module,int32))(m,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(l0)+436)
aY= *_i32(a,uint32(l0)+428)
aZ= *_i32(a,uint32(aY)+4)
*_i32(a,uint32(aX))=aZ
a0=m.G0
m.G0=a0+32
return
e:base.Wasm_trap_unreachable()
for{}
f:aj= *_i32(a,uint32(l0)+420)
ak= *_i32(a,uint32(aj)+12)
if uint32(l-5)<=4294967291{goto m
}
n:u=0
ap= *_i32(a,uint32(l0)+28)
aq= *_i32(a,uint32(l0)+308)
if ak!=0{goto o
}
n=3
p:v=aq<<(uint(n)%32)
ar=base.I32_div_s(int32(int64(ap)+int64(v))-1,v)
*_i32(a,uint32(l0)+348)=ar
as= *_i32(a,uint32(l0)+32)
at= *_i32(a,uint32(l0)+312)
w=at<<(uint(n)%32)
au=base.I32_div_s(int32(int64(as)+int64(w))-1,w)
x=0
*_i32(a,uint32(l0)+356)=x
*_i32(a,uint32(l0)+352)=au
y= *_i32(a,uint32(l0)+328)
if x<y{goto q
}
o=y
r:aB= *_i32(a,uint32(l0)+420)
aC= *_i32(a,uint32(aB)+12)
if aC!=0{goto b
}
if 0<o{Z=o
goto i
}
goto b
m:t= *_i32(a,uint32(l0))
*_i32(a,uint32(t)+24)=l
*_i32(a,uint32(t)+20)=26
al= *_i32(a,uint32(l0))
*_i32(a,uint32(al)+28)=4
am= *_i32(a,uint32(l0))
an= *_i32(a,uint32(am))
m.T0[an].(func(*base.Module,int32))(m,l0)
a=m.M
ao=m.ExcPending
if ao==0{goto n
}
a:return
o:n=u
goto p
q:f=l0+360
d=u
s:b= *_i32(a,uint32(l0+332+d<<2))
g= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+52)=g
h= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+56)=h
e=g*h
*_i32(a,uint32(b)+60)=e
av= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+64)=g*av
aw= *_i32(a,uint32(b)+28)
z=base.I32_rem_u_s(aw,g)
if z!=0{goto t
}
A=g
u: *_i32(a,uint32(b)+68)=A
ax= *_i32(a,uint32(b)+32)
B=base.I32_rem_u_s(ax,h)
if B!=0{goto v
}
C=h
w: *_i32(a,uint32(b)+72)=C
ay= *_i32(a,uint32(l0)+356)
if 11<=ay+e{goto x
}
y:if e<=0{goto c
}
E=e&3
if E!=0{goto z
}
J=e
A:if uint32(e)<4{goto c
}
K=J+4
B:L= *_i32(a,uint32(l0)+356)
i=1
*_i32(a,uint32(l0)+356)=L+i
j=2
*_i32(a,uint32(f+L<<(uint(j)%32)))=d
N= *_i32(a,uint32(l0)+356)
*_i32(a,uint32(l0)+356)=N+i
*_i32(a,uint32(f+N<<(uint(j)%32)))=d
O= *_i32(a,uint32(l0)+356)
*_i32(a,uint32(l0)+356)=O+i
*_i32(a,uint32(f+O<<(uint(j)%32)))=d
P= *_i32(a,uint32(l0)+356)
*_i32(a,uint32(l0)+356)=P+i
*_i32(a,uint32(f+P<<(uint(j)%32)))=d
Q=4
R=K-Q
if Q<R{K=R
goto B
}
c:S=d+1
T= *_i32(a,uint32(l0)+328)
if S<T{d=S
goto s
}
o=T
goto r
t:A=z
goto u
v:C=B
goto w
x:D= *_i32(a,uint32(l0))
*_i32(a,uint32(D)+20)=13
az= *_i32(a,uint32(D))
m.T0[az].(func(*base.Module,int32))(m,l0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto y
z:F=E
C:G= *_i32(a,uint32(l0)+356)
H=1
*_i32(a,uint32(l0)+356)=G+H
*_i32(a,uint32(f+G<<2))=d
I=F-H
if I!=0{F=I
goto C
}
J=e& -4
goto A
g:Y=X
goto h
k:k= *_i32(a,uint32(q)+16)
if uint32(k)<=3{goto D
}
d:ad= *_i32(a,uint32(l0))
*_i32(a,uint32(ad)+24)=k
*_i32(a,uint32(ad)+20)=52
aJ= *_i32(a,uint32(l0))
aK= *_i32(a,uint32(aJ))
m.T0[aK].(func(*base.Module,int32))(m,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
E:aM= *_i32(a,uint32(l0)+4)
aN= *_i32(a,uint32(aM))
ae=m.T0[aN].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,132)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(aa+k<<2))
base.MemoryCopy(m,ae,aP,int32(132))
*_i32(a,uint32(q)+76)=ae
aQ= *_i32(a,uint32(l0)+328)
r=aQ
goto l
D:aI= *_i32(a,uint32(aa+k<<2))
if aI!=0{goto E
}
goto d
goto d
}
func Fn30653(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ah,t,ai,i,aj,ak,al,y,d,am,g,b,z,e,h,A int32
var B,l,an,ao,ap,aq,ar,as,n,j,u,at,au,av,C,aw int32
var ax,D,E,F,ay,az,G,aA,aB,H,aC,aD,I,J,aE,K int32
var L,o,N,O,P,Q,R,S,v,w,aF,f,c,x,T,p int32
var aG,aH,aI,aJ,aK,q,k,aL,U,aM,V,W,X,Y,Z,aa int32
var ab,r,s,aN,aO,ac,ad,aP,aQ,ae,af,ag int32
ah=m.G0
t=ah-128
ai= *_i32(a,uint32(l0)+324)
i=ai+4096
aj= *_i32(a,uint32(l0)+420)
ak= *_i32(a,uint32(aj)+124)
if ak==8{goto c
}
d=1
d:am= *_i32(a,uint32(l1)+80)
g=0
b=l2
z=9
e:if g!=16{goto f
}
g:R=1
S=z-R
if uint32(R)<uint32(S){g=g+4
b=b+2
z=S
goto e
}
v=0
w=l3
h:aF= *_i32(a,uint32(w))
f=aF+l4<<1
c=v+t
x= *_i32(a,uint32(c+4))
T= *_i32(a,uint32(c+8))
if x|T!=0{k=T
goto a
}
p=0
aG= *_i32(a,uint32(c+12))
if aG!=0{k=p
goto a
}
aH= *_i32(a,uint32(c+20))
if aH!=0{k=p
goto a
}
aI= *_i32(a,uint32(c+24))
if aI!=0{k=p
goto a
}
aJ= *_i32(a,uint32(c+28))
if aJ!=0{k=p
goto a
}
aK= *_i32(a,uint32(c))
q=int32(*_u16(a,uint32(i+int32(uint32(aK+8)>>3)&32766)))
*_u16(a,uint32(f)+4)=uint16(q)
*_u16(a,uint32(f)+2)=uint16(q)
*_u16(a,uint32(f))=uint16(q)
ae=q
af=6
i: *_u16(a,uint32(f+af))=uint16(ae)
ag=v+32
if ag!=128{v=ag
w=w+4
goto h
}
return
c:al= *_i32(a,uint32(l0)+212)
if al==12{goto j
}
y=1
k:d=y
goto d
j:y=16
goto k
f:e=g+am
h=g+t
A=int32(*_i16(a,uint32(b+16)))
B=int32(*_u16(a,uint32(b+32)))
if(A|B)&65535!=0{j=B
goto b
}
l=0
an=int32(*_u16(a,uint32(b+48)))
if an!=0{j=l
goto b
}
ao=int32(*_u16(a,uint32(b+80)))
if ao!=0{j=l
goto b
}
ap=int32(*_u16(a,uint32(b+96)))
if ap!=0{j=l
goto b
}
aq=int32(*_u16(a,uint32(b+112)))
if aq!=0{j=l
goto b
}
ar= *_i32(a,uint32(e))
as=int32(*_i16(a,uint32(b)))
n=ar*(d<<1*as)
*_i32(a,uint32(h))=n
*_i32(a,uint32(h- -64))=n
*_i32(a,uint32(h+32))=n
P=n
Q=96
l: *_i32(a,uint32(t+(Q+g)))=P
goto g
b:u=96
at=int32(*_i16(a,uint32(b+u)))
au= *_i32(a,uint32(e+192))
av= *_i32(a,uint32(e- -64))
C=(at*au*-6270+av*base.I32_extend16_s(j)*15137)*d
aw= *_i32(a,uint32(e))
ax=int32(*_i16(a,uint32(b)))
D=aw*(d<<14*ax)
E=4096
F=C+D+E
ay= *_i32(a,uint32(e+160))
az=int32(*_i16(a,uint32(b+80)))
G=ay*(d*az)
aA= *_i32(a,uint32(e+224))
aB=int32(*_i16(a,uint32(b+112)))
H=aA*(d*aB)
aC= *_i32(a,uint32(e+u))
aD=int32(*_i16(a,uint32(b+48)))
I=aC*(d*aD)
J=32
aE= *_i32(a,uint32(e+J))
K=aE*(d*A)
L=G*-4926+H*-4176+I*7373+K*20995
o=13
*_i32(a,uint32(h))=(F+L)>>(uint(o)%32)
*_i32(a,uint32(h+u))=(F-L)>>(uint(o)%32)
N=D-C+E
O=G*11893+H*-1730+I*-17799+K*8697
*_i32(a,uint32(h+J))=(N+O)>>(uint(o)%32)
P=(N-O)>>(uint(o)%32)
Q=64
goto l
a:aL= *_i32(a,uint32(c+24))
U=aL*-6270+k*15137
aM= *_i32(a,uint32(c))
V=aM<<14
W=131072
X=U+V+W
Y= *_i32(a,uint32(c+28))
Z= *_i32(a,uint32(c+20))
aa= *_i32(a,uint32(c+12))
ab=Y*-4176+x*20995+Z*-4926+aa*7373
r=17
s=32766
aN=int32(*_u16(a,uint32(i+int32(uint32(X+ab)>>(uint(r)%32))&s)))
*_u16(a,uint32(f))=uint16(aN)
aO=int32(*_u16(a,uint32(i+int32(uint32(X-ab)>>(uint(r)%32))&s)))
*_u16(a,uint32(f)+6)=uint16(aO)
ac=V-U+W
ad=Y*-1730+x*8697+Z*11893+aa*-17799
aP=int32(*_u16(a,uint32(i+int32(uint32(ac+ad)>>(uint(r)%32))&s)))
*_u16(a,uint32(f)+2)=uint16(aP)
aQ=int32(*_u16(a,uint32(i+int32(uint32(ac-ad)>>(uint(r)%32))&s)))
ae=aQ
af=4
goto i
}
func Fn30684(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var q,i,d,b,c,r,G,ay,az,H,aA,I,s,J,t,K int32
var L,aB,N,aC,aD,aE,O,e,P,Q,aF,aG,u,R,S,T int32
var U,V,W,X,aH,aI,v,k,w,x,Y,Z,aa,ab,y,aJ int32
var j,aK,ac,ad,aL,aM,aN,l,ae,af,ag,ah,ai,aj,n,ak int32
var al,z,aO,am,A,f,an,aP,g,o,aQ,aR,aS,B,ao,C int32
var ap,aT,aq,ar,D,h,as,aU,p,aV,at,aW,aX,E,au,F int32
var av,aY,aw,ax int32
q=0
if l3<=q{goto a
}
i= *_i32(a,uint32(l0)+112)
d=i<<1
b= *_i32(a,uint32(l0)+460)
c= *_i32(a,uint32(l0)+120)
if c<=0{goto c
}
if i!=0{goto d
}
ai=b+72
aj=b+84
n=c&3
ak=c&2147483644
al=base.B2i32(uint32(c)<4)
z=q
e:aO= *_i32(a,uint32(l2+z<<2))
if d!=0{goto f
}
g:am= *_i32(a,uint32(b)+88)
if am!=0{goto h
}
D=0
if al==D{goto i
}
au=D
j:F=ai+au<<2
av=n
k:aY= *_i32(a,uint32(F))
*_i32(a,uint32(aY))=0
aw=av-1
if aw!=0{F=F+4
av=aw
goto k
}
b: *_i32(a,uint32(b)+88)=base.B2i32(am==0)
ax=z+1
if ax!=l3{z=ax
goto e
}
a:return
c:r=l2
G=l3
l:ay= *_i32(a,uint32(r))
if d!=0{goto m
}
n:az= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+88)=base.B2i32(az==0)
H=G-1
if H!=0{r=r+4
G=H
goto l
}
goto a
m:base.MemoryFill(m,ay,int32(0),d)
goto n
d:aA= *_i32(a,uint32(l0)+324)
I=b+72
s=1
J=i-s
t=q
o:K=t<<2
L=l2+K
aB= *_i32(a,uint32(L))
if d!=0{goto p
}
q:N= *_i32(a,uint32(L))
aC= *_i32(a,uint32(K+l1))
aD= *_i32(a,uint32(b)+20)
aE= *_i32(a,uint32(b)+28)
O= *_i32(a,uint32(b)+88)
e=0
r:P=aC+e<<1
if O!=0{goto s
}
aG= *_i32(a,uint32(I+e<<2))
u=1
R=aG
S=P
T=c
U=N
t:V=1
W=2
X=e<<(uint(W)%32)
aH= *_i32(a,uint32(aD+X))
aI= *_i32(a,uint32(X+aE))
v=0
k=U
w=R
x=S
Y=v
Z=v
aa=v
ab=i
u:y=w+u<<(uint(W)%32)
aJ= *_i32(a,uint32(y))
j=1
aK=int32(*_i16(a,uint32(x)))
ac=int32(*_i16(a,uint32(aA+(aa+aJ+8)>>4<<(uint(j)%32)+aK<<(uint(j)%32))))
ad=int32(*_i16(a,uint32(aI+ac<<(uint(j)%32))))
aL=int32(*_u16(a,uint32(k)))
aM=ad+aL
*_u16(a,uint32(k))=uint16(aM)
aN=int32(*_i16(a,uint32(aH+ad<<(uint(j)%32))))
l=ac-aN
*_i32(a,uint32(w))=l*3+Y
ae=l*5+Z
af=ab-j
if af!=0{k=k+u<<(uint(V)%32)
w=y
x=x+T<<(uint(V)%32)
Y=ae
Z=l
aa=l*7
ab=af
goto u
}
*_i32(a,uint32(y))=ae
ag=e+1
if ag!=c{e=ag
goto r
}
*_i32(a,uint32(b)+88)=base.B2i32(O==0)
ah=t+1
if ah!=l3{t=ah
goto o
}
goto a
p:base.MemoryFill(m,aB,int32(0),d)
goto q
s:Q=2
aF= *_i32(a,uint32(I+e<<(uint(Q)%32)))
u= -1
R=aF+i<<(uint(Q)%32)+4
S=P+J*c<<(uint(s)%32)
T=0-c
U=N+J<<(uint(s)%32)
goto t
f:base.MemoryFill(m,aO,int32(0),d)
goto g
h:A=0
if al==A{goto v
}
ao=A
w:C=ai+ao<<2
ap=n
x:aT= *_i32(a,uint32(C))
aq=4
*_i32(a,uint32(aT+aq))=0
ar=ap-1
if ar!=0{C=C+aq
ap=ar
goto x
}
goto b
v:f=aj
an=A
y:aP= *_i32(a,uint32(f-12))
g=4
o=0
*_i32(a,uint32(aP+g))=o
aQ= *_i32(a,uint32(f-8))
*_i32(a,uint32(aQ+g))=o
aR= *_i32(a,uint32(f-g))
*_i32(a,uint32(aR+g))=o
aS= *_i32(a,uint32(f))
*_i32(a,uint32(aS+g))=o
B=an+g
if ak!=B{f=f+16
an=B
goto y
}
if n==0{goto b
}
ao=B
goto w
i:h=aj
as=D
z:aU= *_i32(a,uint32(h-12))
p=0
*_i32(a,uint32(aU))=p
aV= *_i32(a,uint32(h-8))
*_i32(a,uint32(aV))=p
at=4
aW= *_i32(a,uint32(h-at))
*_i32(a,uint32(aW))=p
aX= *_i32(a,uint32(h))
*_i32(a,uint32(aX))=p
E=as+at
if ak!=E{h=h+16
as=E
goto z
}
if n==0{goto b
}
au=E
goto j
}
func Fn32547(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var a3,a4,b,a5,a6,a7,a8,g,a9,ba,bb,y,bc,bd,be,bf int32
var bg,aa,bh,ab,ac,bi,h,bj,bk,bl,z,bm,bn,bo,bp,bq int32
var ad,br,ae,af,bs,i,bt,bu,bv,bw,bx,by,bz,ag,bA,bB int32
var bC,bD,bE,bF,bG,bH,bI,bJ,bK,j,bL,bM,bN,bO,bP,bQ int32
var bR,bS,bT,bU,bV,bW,bX,bY,bZ,A,t,b0,c,b1,ah,ai int32
var k,J,aj,K,ak,b2,L,N,b3,al,b4,b5,am,an,b6,ao int32
var ap,B,b7,b8,b9,aq,C,ar,as,l,u,ca,d,cb,at,au int32
var n,O,av,P,aw,cc,Q,R,cd,ax,ce,cf,ay,az,cg,aA int32
var aB,D,ch,ci,cj,aC,E,aD,aE,o,v,ck,e,cl,aF,aG int32
var p,S,aH,T,aI,cm,U,V,cn,aJ,co,cp,aK,aL,cq,aM int32
var aN,F,cr,cs,ct,aO,G,aP,aQ,q,w,cu,f,cv,aR,aS int32
var r,W,aT,X,aU,cw,Y,Z,cx,aV,cy,cz,aW,aX,cA,aY int32
var aZ,H,cB,cC,cD,a0,I,a1,a2,s,cE,x,cF,cG,cH,cI int32
var cJ,cK,cL,cM,cN,cO int32
var cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1 int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ba,bd,bk,bn,bu,bx,bF,bH,bJ,bM,bP,bU,bW,bY,cH,cJ
_,_=cL,cN
a3=0
a4=m.G0
b=a4-432
m.G0=b
*_u8(a,uint32(l0)+262)=uint8(a3)
Fn32355(m,b+360,l1+456)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn32355(m,b+296,l1+584)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn32355(m,b+232,l1+108)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn32355(m,b+168,l1+236)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
g=l1+520
a9=int32(*_u8(a,uint32(l1)+460))
if a9&1==0{goto w
}
y=l0+4
bc=int32(*_u8(a,uint32(l1)+524))
if bc&1==0{goto x
}
bf=int32(*_u8(a,uint32(y)+4))
if bf&1!=0{goto y
}
z:aa=0
*_i32(a,uint32(b)+108)=aa
*_i32(a,uint32(b)+104)=25857010
bh= *_i32(a,uint32(l0)+12)
ab=int32(*_i16(a,uint32(l0)+8))
cP= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+32)=cP
if ab<aa{goto A
}
ac=ab>>5
B:Fn35559(m,y,ac,b+32)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
l:h=l1+648
bj=int32(*_u8(a,uint32(l1)+588))
if bj&1==0{goto C
}
z=l0+68
bm=int32(*_u8(a,uint32(l1)+652))
if bm&1==0{goto D
}
bp=int32(*_u8(a,uint32(z)+4))
if bp&1!=0{goto E
}
F:ad=0
*_i32(a,uint32(b)+108)=ad
*_i32(a,uint32(b)+104)=25857010
br= *_i32(a,uint32(l0)+76)
ae=int32(*_i16(a,uint32(l0)+72))
cQ= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+24)=cQ
if ae<ad{goto G
}
af=ae>>5
H:Fn35559(m,z,af,b+24)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
m:i=l1+172
bt=int32(*_u8(a,uint32(l1)+112))
if bt&1==0{goto I
}
bw=int32(*_u8(a,uint32(l1)+176))
if bw&1==0{goto J
}
bz=int32(*_u16(a,uint32(l1)+524))
ag=bz&1
if ag!=0{goto K
}
*_i32(a,uint32(b)+108)=1
*_i32(a,uint32(b)+104)=25857012
bC=2
*_u16(a,uint32(b)+44)=uint16(bC)
*_i32(a,uint32(b)+40)=26254004
cS= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+8)=cS
Fn35561(m,b+40,b+8)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Fn35501(m,b+104,b+40,g)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
L:bF=Fn35529(m,l0+132,b+104)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=Fn35521(m,b+104)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if ag!=0{goto k
}
bJ=Fn35521(m,b+40)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
k:j=l1+300
bL=int32(*_u8(a,uint32(l1)+240))
if bL&1==0{goto M
}
bO=int32(*_u8(a,uint32(l1)+304))
if bO&1==0{goto N
}
bR=int32(*_u8(a,uint32(l1)+652))
if bR&1!=0{goto O
}
bU=Fn35514(m,b+104,h)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
P:bW=Fn35527(m,l0+196,b+104)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY=Fn35521(m,b+104)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
n:A=1
t=0
b0=m.G0
c=b0-48
m.G0=c
b1= *_i32(a,uint32(g)+8)
ah=int32(*_i16(a,uint32(g)+4))
if ah<t{goto Q
}
ai=ah>>5
R:if ai==0{l=t
goto b
}
k=0
J=t
aj=t
K=t
ak=t
S:if k!=0{goto T
}
b6= *_i32(a,uint32(g)+8)
ao=int32(*_i16(a,uint32(g)+4))
if ao<0{goto U
}
ap=ao>>5
V:if ap<=0{l=J
goto b
}
f: *_i32(a,uint32(c)+20)=ak
*_i32(a,uint32(c)+16)=k
*_i32(a,uint32(c)+28)=aj
*_i32(a,uint32(c)+24)=K
cU= *_i64(a,uint32(c)+16)
*_i64(a,uint32(c))=cU
cV= *_i64(a,uint32(c)+24)
*_i64(a,uint32(c)+8)=cV
Fn32357(m,c+32,c,g,l2)
a=m.M
B=0
b7= *_i32(a,uint32(l2))
if B<b7{l=B
goto b
}
b8= *_i32(a,uint32(c)+40)
b9= *_i32(a,uint32(c)+36)
aq= *_i32(a,uint32(c)+32)
C= *_i32(a,uint32(c)+44)
if 0<=C{goto o
}
ar=5
if uint32(C+ar)<uint32(ar){goto o
}
as=C+15
if 9<uint32(as){goto p
}
if int32(1)<<(uint(as)%32)&993==0{goto p
}
l=1
b:m.G0=c+48
if l!=0{x=A
goto j
}
u=0
ca=m.G0
d=ca-48
m.G0=d
cb= *_i32(a,uint32(h)+8)
at=int32(*_i16(a,uint32(h)+4))
if at<u{goto W
}
au=at>>5
X:if au==0{o=u
goto c
}
n=0
O=u
av=u
P=u
aw=u
Y:if n!=0{goto Z
}
cg= *_i32(a,uint32(h)+8)
aA=int32(*_i16(a,uint32(h)+4))
if aA<0{goto aa
}
aB=aA>>5
ab:if aB<=0{o=O
goto c
}
g: *_i32(a,uint32(d)+20)=aw
*_i32(a,uint32(d)+16)=n
*_i32(a,uint32(d)+28)=av
*_i32(a,uint32(d)+24)=P
cW= *_i64(a,uint32(d)+16)
*_i64(a,uint32(d))=cW
cX= *_i64(a,uint32(d)+24)
*_i64(a,uint32(d)+8)=cX
Fn32357(m,d+32,d,h,l2)
a=m.M
D=0
ch= *_i32(a,uint32(l2))
if D<ch{o=D
goto c
}
ci= *_i32(a,uint32(d)+40)
cj= *_i32(a,uint32(d)+36)
aC= *_i32(a,uint32(d)+32)
E= *_i32(a,uint32(d)+44)
if 0<=E{goto q
}
aD=5
if uint32(E+aD)<uint32(aD){goto q
}
aE=E+15
if 9<uint32(aE){goto r
}
if int32(1)<<(uint(aE)%32)&993==0{goto r
}
o=1
c:m.G0=d+48
if o!=0{x=A
goto j
}
v=0
ck=m.G0
e=ck-48
m.G0=e
cl= *_i32(a,uint32(i)+8)
aF=int32(*_i16(a,uint32(i)+4))
if aF<v{goto ac
}
aG=aF>>5
ad:if aG==0{q=v
goto d
}
p=0
S=v
aH=v
T=v
aI=v
ae:if p!=0{goto af
}
cq= *_i32(a,uint32(i)+8)
aM=int32(*_i16(a,uint32(i)+4))
if aM<0{goto ag
}
aN=aM>>5
ah:if aN<=0{q=S
goto d
}
h: *_i32(a,uint32(e)+20)=aI
*_i32(a,uint32(e)+16)=p
*_i32(a,uint32(e)+28)=aH
*_i32(a,uint32(e)+24)=T
cY= *_i64(a,uint32(e)+16)
*_i64(a,uint32(e))=cY
cZ= *_i64(a,uint32(e)+24)
*_i64(a,uint32(e)+8)=cZ
Fn32357(m,e+32,e,i,l2)
a=m.M
F=0
cr= *_i32(a,uint32(l2))
if F<cr{q=F
goto d
}
cs= *_i32(a,uint32(e)+40)
ct= *_i32(a,uint32(e)+36)
aO= *_i32(a,uint32(e)+32)
G= *_i32(a,uint32(e)+44)
if 0<=G{goto s
}
aP=5
if uint32(G+aP)<uint32(aP){goto s
}
aQ=G+15
if 9<uint32(aQ){goto t
}
if int32(1)<<(uint(aQ)%32)&993==0{goto t
}
q=1
d:m.G0=e+48
if q!=0{x=A
goto j
}
w=0
cu=m.G0
f=cu-48
m.G0=f
cv= *_i32(a,uint32(j)+8)
aR=int32(*_i16(a,uint32(j)+4))
if aR<w{goto ai
}
aS=aR>>5
aj:if aS==0{s=w
goto e
}
r=0
W=w
aT=w
X=w
aU=w
ak:if r!=0{goto al
}
cA= *_i32(a,uint32(j)+8)
aY=int32(*_i16(a,uint32(j)+4))
if aY<0{goto am
}
aZ=aY>>5
an:if aZ<=0{s=W
goto e
}
i: *_i32(a,uint32(f)+20)=aU
*_i32(a,uint32(f)+16)=r
*_i32(a,uint32(f)+28)=aT
*_i32(a,uint32(f)+24)=X
c0= *_i64(a,uint32(f)+16)
*_i64(a,uint32(f))=c0
c1= *_i64(a,uint32(f)+24)
*_i64(a,uint32(f)+8)=c1
Fn32357(m,f+32,f,j,l2)
a=m.M
H=0
cB= *_i32(a,uint32(l2))
if H<cB{s=H
goto e
}
cC= *_i32(a,uint32(f)+40)
cD= *_i32(a,uint32(f)+36)
a0= *_i32(a,uint32(f)+32)
I= *_i32(a,uint32(f)+44)
if 0<=I{goto u
}
a1=5
if uint32(I+a1)<uint32(a1){goto u
}
a2=I+15
if 9<uint32(a2){goto v
}
if int32(1)<<(uint(a2)%32)&993==0{goto v
}
s=1
e:m.G0=f+48
if s!=0{x=A
goto j
}
cE=int32(*_u8(a,uint32(l1)+47))
x=cE
j:cF=x&1
*_u8(a,uint32(l0)+260)=uint8(cF)
cG=int32(*_u8(a,uint32(l1)+47))
*_u8(a,uint32(l0)+261)=uint8(cG)
cH=Fn35521(m,b+168)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ=Fn35521(m,b+232)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
cL=Fn35521(m,b+296)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN=Fn35521(m,b+360)
a=m.M
cO=m.ExcPending
if cO==0{m.G0=b+432
return
}
a:return
w:ba=Fn35527(m,l0+4,b+360)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto l
x:bd=Fn35527(m,y,g)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto l
y:bg=2
*_u16(a,uint32(y)+4)=uint16(bg)
goto z
A:ac=bh
goto B
C:bk=Fn35527(m,l0+68,b+296)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto m
D:bn=Fn35527(m,z,h)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto m
E:bq=2
*_u16(a,uint32(z)+4)=uint16(bq)
goto F
G:af=br
goto H
I:bu=Fn35527(m,l0+132,b+232)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto k
J:bx=Fn35527(m,l0+132,i)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto k
K: *_i32(a,uint32(b)+44)=1
*_i32(a,uint32(b)+40)=25857012
bA=2
*_u16(a,uint32(b)+108)=uint16(bA)
*_i32(a,uint32(b)+104)=26254004
cR= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+16)=cR
Fn35561(m,b+104,b+16)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto L
M:bM=Fn35527(m,l0+196,b+168)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto n
N:bP=Fn35527(m,l0+196,j)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto n
O: *_i32(a,uint32(b)+428)=0
*_i32(a,uint32(b)+424)=25857010
bS=2
*_u16(a,uint32(b)+108)=uint16(bS)
*_i32(a,uint32(b)+104)=26254004
cT= *_i64(a,uint32(b)+424)
*_i64(a,uint32(b))=cT
Fn35561(m,b+104,b)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto P
Q:ai=b1
goto R
ao:l=B
goto b
T:switch K{case 0:default:goto f
case 2:goto ap
}
b5= *_i32(a,uint32(g)+8)
am=int32(*_i16(a,uint32(g)+4))
if am<0{goto aq
}
an=am>>5
ar:if k<an{goto f
}
l=J
goto b
ap:b2= *_i32(a,uint32(g)+8)
L=int32(*_i16(a,uint32(g)+4))
if L<0{goto as
}
N=L>>5
at:if uint32(N)<=uint32(k){goto f
}
if k!=N-1{goto f
}
b3= *_i32(a,uint32(g)+16)
if L&2!=0{goto au
}
al=b3
av:b4=int32(*_u16(a,uint32(k<<1+al)))
if b4!=39{goto f
}
l=0
goto b
as:N=b2
goto at
au:al=l1+526
goto av
aq:an=b5
goto ar
U:ap=b6
goto V
o:if 0<=aq{k=aq
J=B
aj=C
K=b8
ak=b9
goto S
}
goto ao
p:base.Wasm_trap_unreachable()
for{}
W:au=cb
goto X
aw:o=D
goto c
Z:switch P{case 0:default:goto g
case 2:goto ax
}
cf= *_i32(a,uint32(h)+8)
ay=int32(*_i16(a,uint32(h)+4))
if ay<0{goto ay
}
az=ay>>5
az:if n<az{goto g
}
o=O
goto c
ax:cc= *_i32(a,uint32(h)+8)
Q=int32(*_i16(a,uint32(h)+4))
if Q<0{goto aA
}
R=Q>>5
aB:if uint32(R)<=uint32(n){goto g
}
if n!=R-1{goto g
}
cd= *_i32(a,uint32(h)+16)
if Q&2!=0{goto aC
}
ax=cd
aD:ce=int32(*_u16(a,uint32(n<<1+ax)))
if ce!=39{goto g
}
o=0
goto c
aA:R=cc
goto aB
aC:ax=l1+654
goto aD
ay:az=cf
goto az
aa:aB=cg
goto ab
q:if 0<=aC{n=aC
O=D
av=E
P=ci
aw=cj
goto Y
}
goto aw
r:base.Wasm_trap_unreachable()
for{}
ac:aG=cl
goto ad
aE:q=F
goto d
af:switch T{case 0:default:goto h
case 2:goto aF
}
cp= *_i32(a,uint32(i)+8)
aK=int32(*_i16(a,uint32(i)+4))
if aK<0{goto aG
}
aL=aK>>5
aH:if p<aL{goto h
}
q=S
goto d
aF:cm= *_i32(a,uint32(i)+8)
U=int32(*_i16(a,uint32(i)+4))
if U<0{goto aI
}
V=U>>5
aJ:if uint32(V)<=uint32(p){goto h
}
if p!=V-1{goto h
}
cn= *_i32(a,uint32(i)+16)
if U&2!=0{goto aK
}
aJ=cn
aL:co=int32(*_u16(a,uint32(p<<1+aJ)))
if co!=39{goto h
}
q=0
goto d
aI:V=cm
goto aJ
aK:aJ=l1+178
goto aL
aG:aL=cp
goto aH
ag:aN=cq
goto ah
s:if 0<=aO{p=aO
S=F
aH=G
T=cs
aI=ct
goto ae
}
goto aE
t:base.Wasm_trap_unreachable()
for{}
ai:aS=cv
goto aj
aM:s=H
goto e
al:switch X{case 0:default:goto i
case 2:goto aN
}
cz= *_i32(a,uint32(j)+8)
aW=int32(*_i16(a,uint32(j)+4))
if aW<0{goto aO
}
aX=aW>>5
aP:if r<aX{goto i
}
s=W
goto e
aN:cw= *_i32(a,uint32(j)+8)
Y=int32(*_i16(a,uint32(j)+4))
if Y<0{goto aQ
}
Z=Y>>5
aR:if uint32(Z)<=uint32(r){goto i
}
if r!=Z-1{goto i
}
cx= *_i32(a,uint32(j)+16)
if Y&2!=0{goto aS
}
aV=cx
aT:cy=int32(*_u16(a,uint32(r<<1+aV)))
if cy!=39{goto i
}
s=0
goto e
aQ:Z=cw
goto aR
aS:aV=l1+306
goto aT
aO:aX=cz
goto aP
am:aZ=cA
goto an
u:if 0<=a0{r=a0
W=H
aT=I
X=cC
aU=cD
goto ak
}
goto aM
v:base.Wasm_trap_unreachable()
for{}
}
func Fn32942(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32)int32{a:=m.M
var h,T,U,V,b,W,r,X,Y,Z,s,aa,ab,ac,t,ad int32
var ae,af,ag,ah,u,ai,aj,ak,al,v,am,an,ao,ap,aq,ar int32
var j,as,e,i,w,x,c,y,at,z,k,au,av,A,B,aw int32
var ax,ay,C,az,D,f,aA,g,aB,E,l,aC,aD,F,G,H int32
var aE,aF,I,aG,J,aH,K,n,aI,o,L,N,aJ,O,aK,aL int32
var P,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0 int32
var a1,a2,a3,a4,Q,a5,a6,a7,a8,d int32
var a9,ba,R,S float64
var bb,bc,bd,be,bf,p,bg,bh,bi,bj,bk,q int64
_,_=a5,a7
h=0
T=m.G0
U=m.G4
if T-U<65536{goto i
}
V=m.G0
b=V-144
m.G0=b
*_i32(a,uint32(b)+140)=0
W= *_i32(a,uint32(l0)+148)
if W==2{goto d
}
r=l0+148
X=Fn35370(m,r)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto d
}
Fn32940(m,l0,b+140)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
s= *_i32(a,uint32(b)+140)
*_i32(a,uint32(l0)+152)=s
Fn35371(m,r)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
t=s
j:if 0<t{d=h
goto b
}
ad= *_i32(a,uint32(l0)+100)
if ad==0{goto e
}
if l2==0{goto f
}
ae= *_i32(a,uint32(l0)+132)
a9= *_f64(a,uint32(ae)+8)
if base.F64_ne(l1,a9)!=0{goto f
}
af= *_i32(a,uint32(l0)+132)
Fn33787(m,l3,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
d=1
b:m.G0=b+144
return d
i:base.Wasm_trap_unreachable()
for{}
d:ab= *_i32(a,uint32(l0)+152)
if 0<ab{d=h
goto b
}
ac= *_i32(a,uint32(b)+140)
t=ac
goto j
a:return 0
e:j= *_i32(a,uint32(l0)+136)
if j==0{d=h
goto b
}
as=int32(*_u16(a,uint32(l0)+72))
e=int32(*_i16(a,uint32(l0)+70))
i=int32(*_i16(a,uint32(l0)+68))
w=int32(*_i16(a,uint32(l0)+128))
x=as+(e+i)
k:c=base.I32_extend16_s(x-1)
if c<w{d=h
goto b
}
y=base.B2i32(i<=c)
if y==0{goto l
}
k=base.I32_extend16_s(c-i)
if k<e{goto m
}
av= *_i32(a,uint32(l0)+84)
A=av+base.I32_extend16_s(k-e)<<3
be=int64(*_u32(a,uint32(A)))
bf=int64(*_u32(a,uint32(A+4)))
p=be<<32|bf
g:R=base.F64_mul(base.F64_convert_i64_s(p),float64(1000))
B=0
if base.B2i32(base.F64_gt(l1,R)==B)&(base.B2i32(l2==B)|base.F64_ne(l1,R))!=0{x=c
goto k
}
if c==w{goto n
}
ay= *_i32(a,uint32(l0)+96)
C=ay+c
az=int32(*_u8(a,uint32(C)))
D=2
f= *_i32(a,uint32(j+az<<(uint(D)%32)))
aA=int32(*_u8(a,uint32(C-1)))
g= *_i32(a,uint32(j+aA<<(uint(D)%32)))
if y==0{goto o
}
l=base.I32_extend16_s(c-i)
if l<e{goto p
}
aD= *_i32(a,uint32(l0)+84)
F=aD+base.I32_extend16_s(l-e)<<3
bj=int64(*_u32(a,uint32(F)))
bk=int64(*_u32(a,uint32(F+4)))
q=bj<<32|bk
h:G=2
*_u16(a,uint32(b)+80)=uint16(G)
H=26254004
*_i32(a,uint32(b)+76)=H
*_u16(a,uint32(b)+16)=uint16(G)
*_i32(a,uint32(b)+12)=H
Fn33748(m,g,b+76)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn33748(m,f,b+12)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
S=base.F64_mul(base.F64_convert_i64_s(q),float64(1000))
I=int32(*_u16(a,uint32(b)+80))
if I&1!=0{goto q
}
J=int32(*_u16(a,uint32(b)+16))
if J&1!=0{goto c
}
aH= *_i32(a,uint32(b)+84)
K=base.I32_extend16_s(I)
if K<0{goto r
}
n=K>>5
s:aI= *_i32(a,uint32(b)+20)
o=base.I32_extend16_s(J)
if o<0{goto t
}
L=o>>5
u:if n!=L{goto c
}
N=b+76
aJ= *_i32(a,uint32(b)+28)
if o&2!=0{goto v
}
O=aJ
w:aK= *_i32(a,uint32(N)+16)
aL=int32(*_u16(a,uint32(N)+4))
if aL&2!=0{goto x
}
P=aK
y:aM=Fn37983(m,P,O,n<<1)
a=m.M
if base.B2i32(aM==0)==0{goto c
}
z:aN= *_i32(a,uint32(g)+68)
aO= *_i32(a,uint32(f)+68)
if aN!=aO{goto c
}
aP= *_i32(a,uint32(g)+72)
aQ= *_i32(a,uint32(f)+72)
if aP!=aQ{goto c
}
aR= *_i32(a,uint32(l0))
aS= *_i32(a,uint32(aR)+60)
aT=m.T0[aS].(func(*base.Module,int32,float64,int32,int32)int32)(m,l0,S,0,l3)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Q=aT
A:a5=Fn35521(m,b+12)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7=Fn35521(m,b+76)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
d=Q
goto b
f:ah= *_i32(a,uint32(l0)+132)
ba= *_f64(a,uint32(ah)+8)
if base.F64_gt(l1,ba)==0{goto e
}
u= *_i32(a,uint32(l0)+100)
ai= *_i32(a,uint32(u))
aj= *_i32(a,uint32(ai)+36)
ak=m.T0[aj].(func(*base.Module,int32)int32)(m,u)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{goto B
}
aq= *_i32(a,uint32(l0)+132)
Fn33787(m,l3,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d=1
goto b
B:v= *_i32(a,uint32(l0)+144)
am= *_i32(a,uint32(v))
an= *_i32(a,uint32(am)+60)
ao=m.T0[an].(func(*base.Module,int32,float64,int32,int32)int32)(m,v,l1,l2,l3)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
d=ao
goto b
l:at= *_i32(a,uint32(l0)+76)
z=at+c<<3
bb=int64(*_u32(a,uint32(z)))
bc=int64(*_u32(a,uint32(z+4)))
p=bb<<32|bc
goto g
m:au= *_i32(a,uint32(l0)+80)
bd=int64(*_i32(a,uint32(au+k<<2)))
p=bd
goto g
n:aw= *_i32(a,uint32(l0)+124)
Fn33787(m,l3,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
d=1
goto b
o:aB= *_i32(a,uint32(l0)+76)
E=aB+c<<3
bg=int64(*_u32(a,uint32(E)))
bh=int64(*_u32(a,uint32(E+4)))
q=bg<<32|bh
goto h
p:aC= *_i32(a,uint32(l0)+80)
bi=int64(*_i32(a,uint32(aC+l<<2)))
q=bi
goto h
c: *_f64(a,uint32(l3)+8)=S
aV= *_i32(a,uint32(g))
aW= *_i32(a,uint32(aV)+12)
aX=m.T0[aW].(func(*base.Module,int32)int32)(m,g)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn33790(m,l3,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(f))
a1= *_i32(a,uint32(a0)+12)
a2=m.T0[a1].(func(*base.Module,int32)int32)(m,f)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn33791(m,l3,a2)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Q=1
goto A
q:aG=int32(*_u16(a,uint32(b)+16))
if aG&1!=0{goto z
}
goto c
r:n=aH
goto s
t:L=aI
goto u
v:O=b+18
goto w
x:P=b+82
goto y
}
func Fn33062(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var X,Y,Z,g,o,p,aa,w,c,i,x,y,q,ab,j,z int32
var e,r,ac,A,s,B,C,ad,ae,af,ag,D,t,E,ah,F int32
var ai,aj,k,ak,l,G,al,b,H,am,an,I,f,ao,ap,aq int32
var ar,J,as,at,au,K,av,aw,h,n,u,L,ax,ay,v,N int32
var O,P,az,aA,aB,Q,aC,aD,R,aE int32
var aF,S,T,U,V,aG,W,d int64
X=m.G0
Y=m.G4
if X-Y<65536{goto g
}
Z=m.G0
g=Z-16
m.G0=g
o= *_i32(a,uint32(l0)+360)
p= *_i32(a,uint32(l0)+16)
if o<p{goto h
}
if 40<=p{goto i
}
F=p
j: *_i32(a,uint32(l0)+16)=F+1
ai= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(ai)+32)
k=m.T0[aj].(func(*base.Module,int32,int32,int32)int32)(m,l0,g+12,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
l=k&255
if uint32(l)<=191{goto k
}
if l==192{goto l
}
ay= *_i32(a,uint32(l0)+8)
v=k
N=l
O=ay
m:if N==193{goto n
}
aA= *_i32(a,uint32(g)+12)
aB= *_i32(a,uint32(l0)+16)
Q=1
*_i32(a,uint32(l0)+16)=aB-Q
Fn33038(m,l0,O,aA,v,Q,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
aD= *_i32(a,uint32(l1))
if aD<=0{goto o
}
W=1
p:d=W
a:m.G0=g+16
return d
g:base.Wasm_trap_unreachable()
for{}
h: *_i32(a,uint32(l0)+360)=o+1
aa= *_i32(a,uint32(l0)+24)
aF= *_i64(a,uint32(aa+o<<3))
d=aF
goto a
i:w=1
c=l0+16
i= *_i32(a,uint32(c))
x=i+w
y= *_i32(a,uint32(c)+12)
if x<=y{t=w
goto d
}
q=0
ab= *_i32(a,uint32(l1))
if q<ab{t=q
goto d
}
j=y
q:if j<1000{goto r
}
z=1
s:e=j<<(uint(z)%32)
if e<x{j=e
goto q
}
if j<=0{goto e
}
r=Fn34278(m,e<<3)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if r==0{goto e
}
if i<=0{goto f
}
A= *_i32(a,uint32(c)+12)
if i<A{goto t
}
s=A
u:if s<e{goto v
}
B=e
w:C=B<<3
if C==0{goto f
}
ad= *_i32(a,uint32(c)+8)
base.MemoryCopy(m,r,ad,C)
f:ae=int32(*_u8(a,uint32(c)+16))
if ae!=0{goto x
}
y:D=1
*_u8(a,uint32(c)+16)=uint8(D)
*_i32(a,uint32(c)+12)=e
*_i32(a,uint32(c)+8)=r
E=D
z:if E==0{goto A
}
ah= *_i32(a,uint32(c))
F=ah
goto j
d:E=t
goto z
r:z=2
goto s
e: *_i32(a,uint32(l1))=7
t=q
goto d
b:return 0
t:s=i
goto u
v:B=s
goto w
x:af= *_i32(a,uint32(c)+8)
Fn34280(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
goto y
A:d=4311744768
goto a
k:G= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=G+1
al= *_i32(a,uint32(l0)+24)
S=base.I64_extend_i32_u(l<<8)|(base.I64_extend_i32_u(k<<16&-16777216)|base.I64_extend_i32_u(k&-65536)<<32)
*_i64(a,uint32(al+G<<3))=S
d=S
goto a
l:b= *_i32(a,uint32(g)+12)
if b<0{goto B
}
an= *_i32(a,uint32(l0)+8)
I= *_i32(a,uint32(an)+16)
f= *_i32(a,uint32(I))
ao= *_i32(a,uint32(f)+8)
if uint32(b)<=55295{goto C
}
if uint32(b)<=65535{goto D
}
if 1114111<uint32(b){h=128
goto c
}
at= *_i32(a,uint32(f)+32)
if at<=b{goto E
}
K= *_i32(a,uint32(f))
av=int32(*_u16(a,uint32(K+int32(uint32(b)>>10)&4194302)+uint32(_consts[124])))
aw=int32(*_u16(a,uint32(K+int32(uint32(b)>>4)&126+av<<1)))
h=b&31+aw<<2
c:n= *_i32(a,uint32(ao+h<<2))
u=n&255
if 191<uint32(u){v=n
N=u
O=I
goto m
}
L= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=L+1
ax= *_i32(a,uint32(l0)+24)
U=base.I64_extend_i32_u(u<<8)|(base.I64_extend_i32_u(n<<16&-16777216)|base.I64_extend_i32_u(n&-65536)<<32)
*_i64(a,uint32(ax+L<<3))=U
d=U
goto a
B:H= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=H+1
T=4311744768
am= *_i32(a,uint32(l0)+24)
*_i64(a,uint32(am+H<<3))=T
d=T
goto a
C:ap= *_i32(a,uint32(f))
aq=int32(*_u16(a,uint32(ap+int32(uint32(b)>>4)&268435454)))
h=b&31+aq<<2
goto c
D:ar= *_i32(a,uint32(f))
if uint32(b)<56320{goto F
}
J=0
G:as=int32(*_u16(a,uint32(ar+J+int32(uint32(b)>>4)&268435454)))
h=b&31+as<<2
goto c
F:J=640
goto G
E:au= *_i32(a,uint32(f)+36)
h=au
goto c
n:P= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=P+1
az= *_i32(a,uint32(l0)+24)
V=base.I64_extend_i32_u(v-193)<<32|83887360
*_i64(a,uint32(az+P<<3))=V
d=V
goto a
o:R= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+360)=R+1
aE= *_i32(a,uint32(l0)+24)
aG= *_i64(a,uint32(aE+R<<3))
W=aG
goto p
}
func Fn33625(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aO,k,aP,l,d,aQ,aR,n,aS,o,W,aT,E,p,X,Y int32
var F,Z,aa,ab,q,r,aU,ac,ad,G,H,s,ae,aV,I,t int32
var af,f,aW,b,ag,J,c,aX,ah,aY,ai,aj,aZ,ak,al,a0 int32
var am,an,a1,ao,ap,a2,aq,ar,e,g,a3,u,K,a4,as,a5 int32
var at,a6,au,a7,av,aw,a8,ax,ay,a9,az,aA,h,j,ba,bb int32
var bc,L,N,bd,be,bf,aB,v,O,bg,w,i,bh,P,bi,x int32
var bj,y,aC,bk,Q,z,aD,aE,R,aF,aG,aH,A,B,bl,aI int32
var aJ,S,T,C,aK,bm,U,D,aL,V,aM,aN int32
aO=m.G0
k=aO-16
m.G0=k
aP= *_i32(a,uint32(l0)+688)
l=int32(*_i16(a,uint32(l0)+684))
if l<0{goto i
}
d=l>>5
j:if 0<d{goto k
}
l:f=0
aW=m.G0
b=aW-32
m.G0=b
ag=k+12
*_i32(a,uint32(ag))=f
*_i32(a,uint32(b)+28)=f
*_i32(a,uint32(b)+24)=f
*_i32(a,uint32(b)+20)=f
J=1
c=l2+d
aX= *_i32(a,uint32(l0)+812)
ah=Fn33629(m,l0,l1,c,aX,f,b+28,b+24,b+20)
a=m.M
if f<ah{e=ah
g=J
goto a
}
aY= *_i32(a,uint32(l0)+820)
ai=0
aj=Fn33629(m,l0,l1,c,aY,ai,b+28,b+24,b+20)
a=m.M
if ai<aj{goto m
}
aZ= *_i32(a,uint32(l0)+808)
ak=0
al=Fn33629(m,l0,l1,c,aZ,ak,b+28,b+24,b+20)
a=m.M
if ak<al{e=al
g=J
goto a
}
a0= *_i32(a,uint32(l0)+816)
am=0
an=Fn33629(m,l0,l1,c,a0,am,b+28,b+24,b+20)
a=m.M
if am<an{goto n
}
a1= *_i32(a,uint32(l0)+824)
ao=0
ap=Fn33629(m,l0,l1,c,a1,ao,b+28,b+24,b+20)
a=m.M
if ao<ap{e=ap
g=J
goto a
}
a2= *_i32(a,uint32(l0)+828)
aq=0
ar=Fn33629(m,l0,l1,c,a2,aq,b+28,b+24,b+20)
a=m.M
if ar<=aq{v=f
goto o
}
e=ar
g= -1
a:a3=int32(*_u8(a,uint32(l0)+832))
if a3==0{L=e
N=g
goto f
}
u=0
*_i32(a,uint32(b)+16)=u
*_i32(a,uint32(b)+12)=u
*_i32(a,uint32(b)+8)=u
K=1
a4= *_i32(a,uint32(l0)+812)
as=Fn33629(m,l0,l1,c,a4,K,b+16,b+12,b+8)
a=m.M
if u<as{h=as
j=K
goto b
}
a5= *_i32(a,uint32(l0)+820)
at=Fn33629(m,l0,l1,c,a5,1,b+16,b+12,b+8)
a=m.M
if 0<at{goto p
}
a6= *_i32(a,uint32(l0)+808)
au=Fn33629(m,l0,l1,c,a6,1,b+16,b+12,b+8)
a=m.M
if 0<au{h=au
j=K
goto b
}
a7= *_i32(a,uint32(l0)+816)
av=Fn33629(m,l0,l1,c,a7,1,b+16,b+12,b+8)
a=m.M
if 0<av{h=av
j= -1
goto b
}
aw=1
a8= *_i32(a,uint32(l0)+824)
ax=Fn33629(m,l0,l1,c,a8,aw,b+16,b+12,b+8)
a=m.M
if 0<ax{h=ax
j=aw
goto b
}
ay=1
a9= *_i32(a,uint32(l0)+828)
az=Fn33629(m,l0,l1,c,a9,ay,b+16,b+12,b+8)
a=m.M
if az<=0{goto q
}
aA= -1
r:h=az
j=aA
b:if h<=e{L=e
N=g
goto f
}
ba= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+28)=ba
bb= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+24)=bb
bc= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+20)=bc
L=h
N=j
f: *_i32(a,uint32(ag))=L
bd= *_i32(a,uint32(b)+20)
be= *_i32(a,uint32(b)+24)
bf= *_i32(a,uint32(b)+28)
aB=60
v=N*(bd+(be+bf*aB)*aB)*1000
o:m.G0=b+32
O= *_i32(a,uint32(k)+12)
if O==0{V=v
goto c
}
bg= *_i32(a,uint32(l0)+752)
w=int32(*_i16(a,uint32(l0)+748))
if w<0{goto s
}
i=w>>5
t:if 0<i{goto u
}
v:aM=v
aN=d+O+i
w: *_i32(a,uint32(l3))=aN
m.G0=k+16
return aM
c:aM=V
aN=0
goto w
i:d=aP
goto j
k:if l&1!=0{goto x
}
aR= *_i32(a,uint32(l0)+696)
if l&2!=0{goto y
}
n=aR
z:aS=m.G0
o=aS-16
m.G0=o
W=int32(*_u16(a,uint32(l1)+4))
if W&1!=0{t=255
goto d
}
aT= *_i32(a,uint32(l1)+8)
E=base.I32_extend16_s(W)
if E<0{goto A
}
p=E>>5
B:if l2<p{goto C
}
X=p
D:Y=0
if Y<=l2{goto E
}
F=Y
F:Z=p-F
if d<Z{goto G
}
aa=Z
H:ab=0
if ab<=d{goto I
}
q=ab
J:if n!=0{goto K
}
r=0
L:aU= *_i32(a,uint32(l1)+16)
if E&2!=0{goto M
}
ac=aU
N:ad=F<<1+ac
if n!=0{goto O
}
G=0
P:H=n+G<<1
if ad!=H{goto Q
}
if r<0{goto R
}
I=r
S:if q==I{goto g
}
t=int32(uint32(q-I)>>24)|1
d:m.G0=o+16
af=base.I32_extend8_s(t)
T:if af!=0{V=0
goto c
}
goto l
x:aQ=int32(*_u8(a,uint32(l1)+4))
af=(aQ^ -1)&1
goto T
y:n=l0+686
goto z
A:p=aT
goto B
C:X=l2
goto D
E:F=X
goto F
G:aa=d
goto H
I:q=aa
goto J
K:r=d
goto L
g:t=0
goto d
M:ac=l1+6
goto N
O:G=0
goto P
Q:s=0
*_i32(a,uint32(o)+12)=s
ae=Fn35747(m,ad,q,H,r,65536,s,s,o+12)
a=m.M
if ae==s{goto g
}
t=int32(uint32(ae)>>24)|1
goto d
R:aV=Fn35766(m,H+G<<1)
a=m.M
I=aV
goto S
m:e=aj
g= -1
goto a
n:e=an
g= -1
goto a
p:h=at
j= -1
goto b
q:aA=ay
goto r
s:i=bg
goto t
u:if w&1!=0{goto U
}
P=c+O
bi= *_i32(a,uint32(l0)+760)
if w&2!=0{goto V
}
x=bi
W:bj=m.G0
y=bj-16
m.G0=y
aC=int32(*_u16(a,uint32(l1)+4))
if aC&1!=0{D=255
goto e
}
bk= *_i32(a,uint32(l1)+8)
Q=base.I32_extend16_s(aC)
if Q<0{goto X
}
z=Q>>5
Y:if P<z{goto Z
}
aD=z
aa:aE=0
if aE<=P{goto ab
}
R=aE
ac:aF=z-R
if i<aF{goto ad
}
aG=aF
ae:aH=0
if aH<=i{goto af
}
A=aH
ag:if x!=0{goto ah
}
B=0
ai:bl= *_i32(a,uint32(l1)+16)
if Q&2!=0{goto aj
}
aI=bl
ak:aJ=R<<1+aI
if x!=0{goto al
}
S=0
am:T=x+S<<1
if aJ!=T{goto an
}
if B<0{goto ao
}
U=B
ap:if A==U{goto h
}
D=int32(uint32(A-U)>>24)|1
e:m.G0=y+16
aL=base.I32_extend8_s(D)
aq:if aL!=0{V=v
goto c
}
goto v
U:bh=int32(*_u8(a,uint32(l1)+4))
aL=(bh^ -1)&1
goto aq
V:x=l0+750
goto W
X:z=bk
goto Y
Z:aD=P
goto aa
ab:R=aD
goto ac
ad:aG=i
goto ae
af:A=aG
goto ag
ah:B=i
goto ai
h:D=0
goto e
aj:aI=l1+6
goto ak
al:S=0
goto am
an:C=0
*_i32(a,uint32(y)+12)=C
aK=Fn35747(m,aJ,A,T,B,65536,C,C,y+12)
a=m.M
if aK==C{goto h
}
D=int32(uint32(aK)>>24)|1
goto e
ao:bm=Fn35766(m,T+S<<1)
a=m.M
U=bm
goto ap
}
func Fn34206(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,aw,b,ax,ay,az,L,N,O,P,i,aA,aB,j,aC,d int32
var aD,aE,aF,aG,Q,R,e,S,aH,T,U,aI,aJ,aK,V,B int32
var aL,aM,W,X,Y,Z,C,aa,ab,r,s,t,ac,u,aN,ad int32
var v,aO,ae,D,af,ag,k,w,aP,ah,ai,aj,ak,x,y,al int32
var z,aQ,am,A,aR,an,E,ao,ap,aS,l,n,aT,aU,F,aV int32
var aW,aX,g,aY,aZ,h,a0,c,a1,a2,G,a3,a4,f,aq,a5 int32
var a6,a7,a8,a9,ba,bb,bc,bd,be,ar,as,bf,at,bg,bh,bi int32
var H,au,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,q,I,av,bt int32
var bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,J,bF,o,bG,bH int32
var bI int32
var K int64
_,_,_,_,_=aL,bk,bm,bu,bw
p=0
aw=m.G0
b=aw-592
m.G0=b
*_i32(a,uint32(b)+332)=p
*_i32(a,uint32(b)+328)=p
*_i32(a,uint32(b)+280)=40
*_i32(a,uint32(b)+276)=b+285
*_u16(a,uint32(b)+284)=uint16(p)
ax= *_i32(a,uint32(l2))
if p<ax{o=p
goto c
}
base.MemoryFill(m,b+160,int32(0),int32(112))
base.MemoryFill(m,b+48,int32(0),int32(112))
ay=int32(*_u8(a,uint32(l0)+4))
switch ay{case 0:O=9844351
goto g
case 1:goto p
case 2:goto q
default:}
base.Wasm_trap_unreachable()
for{}
c:bG=int32(*_u8(a,uint32(b)+284))
if bG!=0{goto r
}
h:m.G0=b+592
return o
i:i=Fn35678(m,8636404,P,l2)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(l2))
if 0<aB{goto s
}
j=Fn35660(m,i,8595796,b+160,l2)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
d=Fn35660(m,j,l1,b+48,l2)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if l2!=0{goto t
}
u:e=0
j:S= *_i32(a,uint32(l2))
aH= *_i32(a,uint32(b)+272)
if 256<=uint32(aH){goto v
}
if 0<S{l=d
n=j
goto d
}
if e==0{l=d
n=j
goto d
}
U=0
if l2==U{goto w
}
aI= *_i32(a,uint32(l2))
if aI<=0{goto x
}
V=U
y:B=V
k:aL=Fn34270(m,b+276,B,-1,l2)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
W=46
X=int32(*_u16(a,uint32(e)))
if X==W{ab=e
goto z
}
Y=e
Z=X
A:if Z==0{goto B
}
C=Y+2
aa=int32(*_u16(a,uint32(C)))
if aa!=W{Y=C
Z=aa
goto A
}
ab=C
z:r=ab
C:if r!=0{goto D
}
ap=0
E:aS=0
*_u8(a,uint32(b+336+ap))=uint8(aS)
l=d
n=j
d:Fn35641(m,n)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn35641(m,l)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
F=Fn35220(m,b+332,b+336,l2)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(l2))
if 0<aW{goto F
}
g=Fn34278(m,304)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if g==0{goto l
}
aZ=Fn38006(m,l1,8906206)
a=m.M
h=Fn34656(m,g,l2)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
c=Fn34278(m,104)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if c!=0{goto G
}
at=0
*_i32(a,uint32(h)+224)=at
bg= *_i32(a,uint32(l2))
if at<bg{goto e
}
H: *_i32(a,uint32(l2))=7
e: *_u8(a,uint32(h)+296)=uint8(base.B2i32(aZ!=0))
bh= *_i32(a,uint32(l2))
if 0<bh{goto l
}
bi= *_i32(a,uint32(b)+276)
H=0
au=Fn34401(m,b+12,bi,H,H,H)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=Fn34405(m,h+4,au)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm=Fn34397(m,au)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if l2==0{goto I
}
bo= *_i32(a,uint32(l2))
if bo<=0{goto J
}
K:q=0
f:I=0
av=Fn34401(m,b+12,q,I,I,I)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu=Fn34405(m,h+40,av)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=Fn34397(m,av)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn34404(m,h+76,l0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
l:Fn35641(m,i)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if g==0{goto m
}
bA= *_i32(a,uint32(l2))
if bA<=0{goto m
}
bB= *_i32(a,uint32(g))
bC= *_i32(a,uint32(bB)+4)
m.T0[bC].(func(*base.Module,int32))(m,g)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
o=0
goto c
g:P=O
goto i
p:O=l0+19
goto g
q:az= *_i32(a,uint32(l0)+28)
L= *_i32(a,uint32(az)+4)
if L!=0{goto L
}
N=9844351
M:P=N
goto i
L:N=L
goto M
a:return 0
s:l=b+48
n=b+160
goto d
t:aE= *_i32(a,uint32(l2))
if 0<aE{e=0
goto j
}
if d!=0{goto N
}
R=1
O: *_i32(a,uint32(l2))=R
goto u
N:aF= *_i32(a,uint32(d)+4)
aG= *_i32(a,uint32(d)+88)
Q=Fn35694(m,aF+20,aG,b+272)
a=m.M
if Q!=0{e=Q
goto j
}
R=17
goto O
v:T=0
*_i32(a,uint32(b)+272)=T
if T<S{l=d
n=j
goto d
}
*_i32(a,uint32(l2))=15
l=d
n=j
goto d
w:B=0
goto k
x:if d!=0{aJ= *_i32(a,uint32(d)+4)
aK= *_i32(a,uint32(aJ))
V=aK
goto y
}
*_i32(a,uint32(l2))=1
B=0
goto k
B:r=0
goto C
D:s=r+2
t=b+332
ac=6
P:u=int32(*_u16(a,uint32(s)))
if uint32(u)<=127{goto Q
}
R:ad=0
S: *_u8(a,uint32(t))=uint8(ad)
v=int32(*_u16(a,uint32(s+2)))
if uint32(v)<=127{goto T
}
U:ae=0
V: *_u8(a,uint32(t+1))=uint8(ae)
D=2
af=ac-D
if D<af{s=s+4
t=t+D
ac=af
goto P
}
ag=b+336
k=(r-e)>>1
if k<=0{goto n
}
if k&1!=0{goto W
}
ai=e
aj=ag
ak=k
X:if k==1{goto n
}
x=ai
y=aj
al=ak+2
Y:z=int32(*_u16(a,uint32(x)))
if uint32(z)<=127{goto Z
}
aa:am=0
ab: *_u8(a,uint32(y))=uint8(am)
A=int32(*_u16(a,uint32(x+2)))
if uint32(A)<=127{goto ac
}
ad:an=0
ae: *_u8(a,uint32(y+1))=uint8(an)
E=2
ao=al-E
if E<ao{x=x+4
y=y+E
al=ao
goto Y
}
n:ap=k
goto E
Q:aN= *_i32(a,uint32(int32(uint32(u)>>3)&8188)+uint32(_consts[125]))
if int32(uint32(aN)>>(uint(u)%32))&1!=0{ad=u
goto S
}
goto R
T:aO= *_i32(a,uint32(int32(uint32(v)>>3)&8188)+uint32(_consts[125]))
if int32(uint32(aO)>>(uint(v)%32))&1!=0{ae=v
goto V
}
goto U
W:w=int32(*_u16(a,uint32(e)))
if uint32(w)<=127{goto af
}
ag:ah=0
ah: *_u8(a,uint32(ag))=uint8(ah)
ai=e+2
aj=b+337
ak=k-1
goto X
af:aP= *_i32(a,uint32(int32(uint32(w)>>3)&8188)+uint32(_consts[125]))
if int32(uint32(aP)>>(uint(w)%32))&1!=0{ah=w
goto ah
}
goto ag
Z:aQ= *_i32(a,uint32(int32(uint32(z)>>3)&8188)+uint32(_consts[125]))
if int32(uint32(aQ)>>(uint(z)%32))&1!=0{am=z
goto ab
}
goto aa
ac:aR= *_i32(a,uint32(int32(uint32(A)>>3)&8188)+uint32(_consts[125]))
if int32(uint32(aR)>>(uint(A)%32))&1!=0{an=A
goto ae
}
goto ad
F:Fn35641(m,i)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
o=0
goto c
G:K=0
*_i64(a,uint32(c))=K
a2=2
*_u16(a,uint32(c)+40)=uint16(a2)
*_i64(a,uint32(c)+8)=K
G=0
*_i32(a,uint32(c)+16)=G
*_i64(a,uint32(c)+24)=K
*_i32(a,uint32(c)+32)=G
a3=1
*_u8(a,uint32(c)+100)=uint8(a3)
*_i32(a,uint32(c)+36)=26254004
a4= *_i32(a,uint32(l2))
if a4<=G{goto ai
}
o: *_i32(a,uint32(h)+224)=c
bd= *_i32(a,uint32(l2))
if 0<bd{goto e
}
be= *_i32(a,uint32(c)+4)
ar= *_i32(a,uint32(be)+12)
if ar==0{goto e
}
as=Fn34278(m,ar<<2)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(h)+292)=as
if as!=0{goto e
}
goto H
ai:f= *_i32(a,uint32(F)+4)
aq=int32(*_u16(a,uint32(f)))
if uint32(aq)<20{goto b
}
a5=int32(*_u8(a,uint32(f)+8))
if a5!=0{goto b
}
a6=int32(*_u8(a,uint32(f)+9))
if a6!=0{goto b
}
a7=int32(*_u8(a,uint32(f)+12))
if a7!=66{goto b
}
a8=int32(*_u8(a,uint32(f)+13))
if a8!=114{goto b
}
a9=int32(*_u8(a,uint32(f)+14))
if a9!=107{goto b
}
ba=int32(*_u8(a,uint32(f)+15))
if ba!=32{goto b
}
bb=int32(*_u8(a,uint32(f)+16))
if bb==6{goto aj
}
b: *_i32(a,uint32(l2))=3
goto o
aj:Fn34697(m,c,f+aq,l2)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(c)+32)=F
goto o
I:q=0
goto f
J:if i==0{goto ak
}
switch int32(1){case 0:goto al
case 1:goto am
default:}
*_i32(a,uint32(l2))=1
goto K
ak: *_i32(a,uint32(l2))=1
q=0
goto f
am:br= *_i32(a,uint32(i)+12)
bs= *_i32(a,uint32(br))
q=bs
goto f
al:bp= *_i32(a,uint32(i)+4)
bq= *_i32(a,uint32(bp))
q=bq
goto f
m:if g!=0{o=g
goto c
}
Fn35230(m,F)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
J=0
bF= *_i32(a,uint32(l2))
if J<bF{o=J
goto c
}
*_i32(a,uint32(l2))=7
o=J
goto c
r:bH= *_i32(a,uint32(b)+276)
Fn34280(m,bH)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto h
goto h
}
func Fn34816(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,L,f,N,b,O,P,Q,R,d,S,r,T,k,U,V int32
var W,s,t,X,l,Y,Z,u,aa,v,ab,ac,w,g,ad,ae int32
var x,af,ag,c,ah,y,ai,n,aj,ak,al,z,am,an,ao,ap int32
var A,h,aq,B,ar,i,as,C,at,o,D,E,au,F,av,aw int32
var p,ax,ay,az,aA,aB,aC,G,aD,aE,H,aF,aG,aH,aI,I int32
var aJ,aK,J,aL,aM,aN,aO,j,aP,aQ,aR,aS,e,K int32
var aT int64
_,_,_=am,ay,aB
q=0
L= *_i32(a,uint32(l1))
if L<=q{goto i
}
K=0
j:return K
i:f=l0+72
N=m.G0
b=N-144
m.G0=b
*_i32(a,uint32(b)+132)=0
O= *(*int32)(unsafe.Add(a,_consts[126]))
if O==2{goto c
}
P=Fn35370(m,28250060)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto c
}
Fn34999(m,4,22366)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=Fn34278(m,56)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if d!=0{goto k
}
u=0
*(*int32)(unsafe.Add(a,_consts[127]))=u
aa= *_i32(a,uint32(b)+132)
if u<aa{goto d
}
*_i32(a,uint32(b)+132)=7
e:ab= *_i32(a,uint32(b)+132)
*(*int32)(unsafe.Add(a,_consts[128]))=ab
Fn35371(m,28250060)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f:w=0
g= *(*int32)(unsafe.Add(a,_consts[127]))
if g==w{e=w
goto b
}
Fn35368(m,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(g))
x=Fn35250(m,ae,f)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *(*int32)(unsafe.Add(a,_consts[129]))
Fn37808(m,ag)
a=m.M
if x!=0{e=x
goto b
}
c=Fn34278(m,56)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if c==0{e=0
goto b
}
y=0
*_i32(a,uint32(c))=y
ai= *_i32(a,uint32(b)+132)
if y<ai{goto l
}
n=c+4
Fn35243(m,n,20637,20638,0,b+132)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(b)+132)
if 0<ak{goto m
}
*_i32(a,uint32(c))=n
*_i32(a,uint32(n)+16)=20621
al= *_i32(a,uint32(b)+132)
if 0<al{goto n
}
z=0
*_i32(a,uint32(b)+128)=z
*_i32(a,uint32(b)+80)=40
*_u16(a,uint32(b)+84)=uint16(z)
*_i32(a,uint32(b)+76)=b+85
am=Fn34276(m,b+76,f,b+132)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b)+76)
ap= *_i32(a,uint32(b)+128)
if ap!=0{goto o
}
A=0
p:h=Fn35681(m,A,b+132)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
B=Fn35237(m,h,0,b+132)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if B!=0{goto q
}
r:aE= *_i32(a,uint32(b)+132)
if 0<aE{goto s
}
Fn35368(m,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(g))
I=Fn35250(m,aI,f)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if I!=0{goto t
}
Fn31904(m,g,f,c,b+132)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *(*int32)(unsafe.Add(a,_consts[129]))
Fn37808(m,aO)
a=m.M
j=c
g:if h!=0{goto u
}
h:aQ=int32(*_u8(a,uint32(b)+84))
if aQ==0{e=j
goto b
}
aR= *_i32(a,uint32(b)+76)
Fn34280(m,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
e=j
b:m.G0=b+144
K=e
goto j
d: *(*int32)(unsafe.Add(a,_consts[127]))=0
goto e
c:v= *(*int32)(unsafe.Add(a,_consts[128]))
if v<=0{goto f
}
*_i32(a,uint32(b)+132)=v
goto f
a:return 0
v: *_i32(a,uint32(t)+20)=22126
goto e
k:r=0
*_i32(a,uint32(d))=r
T= *_i32(a,uint32(b)+132)
if T<=r{goto w
}
s=q
x: *(*int32)(unsafe.Add(a,_consts[127]))=d
l=s
y:if l!=0{goto z
}
A:Fn33742(m,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto d
B: *_i32(a,uint32(d))=k
*_i32(a,uint32(k)+16)=20621
*(*int32)(unsafe.Add(a,_consts[127]))=d
t= *_i32(a,uint32(d))
X= *_i32(a,uint32(b)+132)
if X<=0{goto v
}
l=t
goto y
w:k=d+4
Fn35243(m,k,20637,20638,0,b+132)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+132)
if V<=0{goto B
}
W= *_i32(a,uint32(d))
s=W
goto x
z:Fn35245(m,l)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto A
l:e=c
goto b
m:e=c
goto b
n:e=c
goto b
o:A=ao
goto p
q:i=B
C:as=2
*_u16(a,uint32(b)+16)=uint16(as)
*_i32(a,uint32(b)+12)=26254004
C=0
at=int32(*_u16(a,uint32(i)))
if at!=0{goto D
}
F=C
E: *_i32(a,uint32(b)+140)=F
*_i32(a,uint32(b)+136)=i
aT= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b))=aT
Fn35561(m,b+12,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(c))
p=Fn34278(m,64)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if p!=0{goto F
}
G:Fn35252(m,aw,p,c,b+132)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=Fn35521(m,b+12)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
G=Fn35237(m,h,0,b+132)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if G!=0{i=G
goto C
}
goto r
D:o=i+2
D=C
H:E=D+1
au=int32(*_u16(a,uint32(o)))
if au!=0{o=o+2
D=E
goto H
}
F=E
goto E
F:ay=Fn35514(m,p,b+12)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto G
s:H= *_i32(a,uint32(c))
if H!=0{goto I
}
J:Fn33742(m,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
j=0
goto g
I:Fn35245(m,H)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto J
t:aK= *(*int32)(unsafe.Add(a,_consts[129]))
Fn37808(m,aK)
a=m.M
J= *_i32(a,uint32(c))
if J!=0{goto K
}
L:Fn33742(m,c)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
j=I
goto g
K:Fn35245(m,J)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto L
u:Fn35233(m,h)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto h
goto h
}
func Fn35856(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var y,ao,ap,K,aq,z,ar,L,N,O,as,at,P,d,Q,au int32
var R,av,b,c,i,q,g,aw,ax,S,T,ay,az,aA,aB,e int32
var aC,aD,r,aE,U,j,aF,k,s,aG,A,B,V,t,W,aH int32
var X,aI,aJ,aK,Y,aL,Z,aM,aN,C,aa,ab,f,ac,D,aO int32
var E,ad,h,l,F,ae,n,af,ag,u,ah,ai,G,H,aP,aj int32
var ak,aQ,aR,aS,v,aT,al,o,aU,p,w,aV,I,J,am,x int32
var an,aW int32
y=0
ao= *_i32(a,uint32(l6))
if y<ao{goto q
}
K=int32(*_u16(a,uint32(l1)+4))
if K&17!=0{goto i
}
if l1==l4{goto i
}
aq= *_i32(a,uint32(l1)+16)
if K&2!=0{goto r
}
z=aq
s:if z!=0{goto t
}
i: *_i32(a,uint32(l6))=1
Fn35503(m,l4)
a=m.M
ar=m.ExcPending
if ar!=0{goto e
}
return l4
q:Fn35503(m,l4)
a=m.M
ap=m.ExcPending
if ap==0{return l4
}
e:return 0
t:L=int32(*_u16(a,uint32(l4)+4))
if L&1!=0{goto u
}
N=L&30
v: *_u16(a,uint32(l4)+4)=uint16(N)
O=0
*_u16(a,uint32(l5)+8)=uint16(O)
*_i64(a,uint32(l5))=0
as=1
*_u8(a,uint32(l5)+10)=uint8(as)
at= *_i32(a,uint32(l1)+8)
P=int32(*_i16(a,uint32(l1)+4))
if P<O{goto w
}
d=P>>5
x:if d==0{goto y
}
Q=Fn35525(m,l4,d)
a=m.M
au=m.ExcPending
if au!=0{goto e
}
if Q==0{goto z
}
R=2
av= *_i32(a,uint32(l0)+8)
b=y
c=y
i=z+R
q=Q
A:g=int32(*_u16(a,uint32(i-2)))
if 127<uint32(g){e=b
goto b
}
if uint32((g-65)&65535)<=25{goto B
}
ax=int32(*_i8(a,uint32(g)+uint32(_consts[130])))
S=0
if av&R!=0{goto C
}
T=S
D:if T!=0{e=b
goto b
}
*_u16(a,uint32(q))=uint16(g)
switch g-45{case 0:goto E
case 1:goto F
default:f=c
}
c:ac=2
D=b+1
if D!=d{b=D
c=f
i=i+ac
q=q+ac
goto A
}
if l3==0{goto d
}
if 64<=d-f{goto G
}
H:if l2!=0{goto d
}
aj=D-1
if uint32(aj)<253{goto d
}
ak=253
if base.B2i32(uint32(aj)<=uint32(ak))&base.B2i32(ak<f)!=0{goto d
}
aQ= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=aQ|4
d:aR= *_i32(a,uint32(l5))
aS= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5))=aR|aS
if d< -1{goto j
}
v=int32(*_u16(a,uint32(l4)+4))
if v&16==0{goto j
}
aT= *_i32(a,uint32(l4)+12)
al=v&2
if al!=0{goto I
}
o=aT
J:if d== -1{goto K
}
if d<o{goto L
}
am=o
M:x=am
N:if x<=1023{goto O
}
*_i32(a,uint32(l4)+8)=x
an=v| -32
P:aW=an&65519
*_u16(a,uint32(l4)+4)=uint16(aW)
j:return l4
r:z=l1+6
goto s
u:N=2
goto v
w:d=at
goto x
y: *_i32(a,uint32(l5))=1
return l4
z: *_i32(a,uint32(l6))=7
return l4
a:return l4
k: *_i32(a,uint32(l5))=Y|2048
goto a
f:if H!=0{goto a
}
goto k
g:ad=0
h=ad
l=ad
F=E-2
Q:ae=F+2
n=int32(*_u16(a,uint32(ae)))
if n==46{goto R
}
if h==l{goto S
}
if 32<uint32(n){u=l
goto h
}
ag=0
if 27<uint32(n){G=ag
goto l
}
if uint32((n-9)&65535)<5{G=ag
goto l
}
u=l
h:ah=1
ai=h+ah
if c!=ai{h=ai
l=u
F=ae
goto Q
}
G=ah
l:H=G
goto f
T:aO= *_i32(a,uint32(X)+16)
E=aO
goto g
U:aM= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=0
aN= *_i32(a,uint32(l5))
C=aM|base.B2i32(b==c)
if 63<b-c{goto V
}
aa=C
W:if l3!=0{goto X
}
ab=C
Y: *_i32(a,uint32(l5))=aN|ab
f=b+1
goto c
b:aC= *_i32(a,uint32(l5))
aD= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5))=aC|aD
if e< -1{goto m
}
r=int32(*_u16(a,uint32(l4)+4))
if r&16==0{goto m
}
aE= *_i32(a,uint32(l4)+12)
U=r&2
if U!=0{goto Z
}
j=aE
aa:if e== -1{goto ab
}
if e<j{goto ac
}
V=j
ad:t=V
ae:if t<=1023{goto af
}
*_i32(a,uint32(l4)+8)=t
W=r| -32
ag:aH=W&65519
*_u16(a,uint32(l4)+4)=uint16(aH)
m:X=Fn35857(m,l0,l1,c,e,l2,l3,l4,l5,l6)
a=m.M
aI=m.ExcPending
if aI!=0{goto e
}
aJ=int32(*_u8(a,uint32(l5)+9))
if aJ==0{goto a
}
aK= *_i32(a,uint32(l6))
if 0<aK{goto a
}
Y= *_i32(a,uint32(l5))
if Y&1984!=0{goto a
}
aL=int32(*_u8(a,uint32(l5)+10))
if aL==0{goto k
}
if c<=0{goto a
}
Z=int32(*_u16(a,uint32(l4)+4))
if Z&17!=0{E=0
goto g
}
if Z&2==0{goto T
}
E=X+6
goto g
B:aw=g|32
*_u16(a,uint32(q))=uint16(aw)
f=c
goto c
C:T=base.B2i32(ax<S)
goto D
F:if l2==0{goto U
}
e=b+1
goto b
E:if b!=c+3{goto ah
}
ay=int32(*_u16(a,uint32(i-4)))
if ay==45{e=b+1
goto b
}
ah:if b==c{goto ai
}
aj:if b!=d-1{goto ak
}
al:aB= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=aB|16
f=c
goto c
ai:az= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=az|8
goto aj
ak:aA=int32(*_u16(a,uint32(i)))
if aA!=46{f=c
goto c
}
goto al
Z:j=29
goto aa
ab:aF= *_i32(a,uint32(l4)+16)
if U!=0{goto am
}
k=aF
an:if j<=0{B=k
goto n
}
s=k
ao:aG=int32(*_u16(a,uint32(s)))
if aG==0{B=s
goto n
}
A=s+2
if uint32(A)<uint32(k+j<<1){s=A
goto ao
}
B=A
n:t=(B-k)>>1
goto ae
am:k=l4+6
goto an
ac:V=e
goto ad
af:W=r&31|t<<5
goto ag
V:aa=C|2
goto W
X:ab=aa
goto Y
R:if h<=l{goto o
}
af=int32(*_u16(a,uint32(F)))
if uint32((af-97)&65535)<26{goto o
}
if!(uint32((af-48)&65535)<=9){H=0
goto f
}
o:u=h+1
goto h
S:if uint32((n-97)&65535)<26{u=h
goto h
}
H=0
goto f
G:aP= *_i32(a,uint32(l5)+4)
*_i32(a,uint32(l5)+4)=aP|2
goto H
I:o=29
goto J
K:aU= *_i32(a,uint32(l4)+16)
if al!=0{goto ap
}
p=aU
aq:if o<=0{J=p
goto p
}
w=p
ar:aV=int32(*_u16(a,uint32(w)))
if aV==0{J=w
goto p
}
I=w+2
if uint32(I)<uint32(p+o<<1){w=I
goto ar
}
J=I
p:x=(J-p)>>1
goto N
ap:p=l4+6
goto aq
L:am=d
goto M
O:an=v&31|x<<5
goto P
}
func Fn37130(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var az,n,T,aA,h,i,x,aB,o,p,aC,q,aD,U,V,W int32
var X,y,Y,Z,aa,z,ab,ac,ad,ae,r,A,af,B,ag,ah int32
var ai,C,aj,ak,D,E,F,al,am,G,H,I,an,aE,aF,aG int32
var j,aH,ao,aI,aJ,aK,aL,ap,aM,aq,aN,aO,aP,aQ,aR,ar int32
var aS,as,J,b,s,aT,aU,aV,aW,aX,aY,at,aZ,K,a0,a1 int32
var L,d,g,k,N,a2,a3,a4,l,a5,t,a6,a7,au,a8,a9 int32
var ba,bb,e,bc,bd,be,O,u,P,c,v,Q,w,bf,bg,bh int32
var R,bi,bj,S,av,bk,f,bl,bm,bn,bo int32
var aw,ax,bp,bq,ay,br,bs float32
_,_=aK,bd
az=m.G0
n=az-16
m.G0=n
if l0==0{goto b
}
if l1==0{goto b
}
T= *_i32(a,uint32(l1))
if T!=0{goto k
}
l:h= *_i32(a,uint32(l1)+16)
if h!=0{goto m
}
n:ap= *_i32(a,uint32(l1)+8)
if ap==0{goto o
}
aw= *_f32(a,uint32(l1)+12)
aQ= *_i32(a,uint32(l0)+16)
aR= *_i32(a,uint32(l1)+36)
ar=Fn37126(m,ap,aQ,aR,l0,1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if ar==0{goto b
}
as=l0+52
J=0
b=ar
p: *_i32(a,uint32(b)+20)=l1
s= *_i32(a,uint32(b))
*_i32(a,uint32(b))=0
if l2!=0{goto q
}
r:if l3!=0{goto s
}
t:if base.F32_ne(aw,float32(-1.2345789e+07))!=0{goto u
}
v:at= *_i32(a,uint32(b)+48)
aZ= *_i32(a,uint32(at))
switch aZ{case 0,14:goto w
case 1:goto x
case 2,13:goto y
case 3:L=l0+56
goto h
case 4,5,6,8,9:c=as
goto d
case 7:goto z
case 10:goto A
case 11:goto B
case 12:goto C
default:P=J
}
D:if P==0{goto e
}
c=P
d:v= *_i32(a,uint32(c))
if v==0{goto E
}
ay= *_f32(a,uint32(b)+4)
br= *_f32(a,uint32(v)+4)
if base.F32_ge(ay,br)!=0{goto F
}
Q=v
G:w= *_i32(a,uint32(Q))
if w!=0{goto H
}
i: *_i32(a,uint32(b))=w
*_i32(a,uint32(Q))=b
f=c
c:if s!=0{J=f
b=s
goto p
}
b:m.G0=n+16
return
k:aA= *_i32(a,uint32(T)+76)
*_i32(a,uint32(l1)+76)=aA+1
goto l
I:bl= *_i32(a,uint32(l1)+36)
bm= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(n))=bm
Fn37099(m,0,l0,bl,9827204,n)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=bo+1
goto b
m:i= *_i32(a,uint32(l0)+216)
if i==0{goto J
}
o= *_i32(a,uint32(l1)+20)
p=0
aC=m.G0
q=aC-16
m.G0=q
if i==p{j=p
goto f
}
if h==0{j=p
goto f
}
aD= *_i32(a,uint32(i)+4)
if aD==0{j=p
goto f
}
U= *_i32(a,uint32(i)+16)
V=base.I32_rotl(U,int32(15))
W=U^15104
X=int32(*_u8(a,uint32(h)))
if X!=0{goto K
}
ad=V
ae=W
L:r=ae*9
A=base.I32_rotl(ad+r,int32(7))*5
if o==0{D=A
E=r
goto j
}
af=int32(*_u8(a,uint32(o)))
if af==0{D=A
E=r
goto j
}
B=o+1
ag=af
ah=A
ai=r
M:C=(ai+ag&255)*9
aj=base.I32_rotl(C+ah,int32(7))*5
ak=int32(*_u8(a,uint32(B)))
if ak!=0{B=B+1
ag=ak
ah=aj
ai=C
goto M
}
D=aj
E=C
j:F=0
al=E*9
am=5
G=base.I32_rotl(D+al,int32(7))*am
H=G^al+base.I32_rotl(G,int32(14))
I=H^G+base.I32_rotl(H,int32(26))
an=I^H+base.I32_rotl(I,am)
aE=Fn15170(m,i,h,o,F,an^I+base.I32_rotl(an,int32(24)),q+12)
a=m.M
aF= *_i32(a,uint32(q)+12)
if aF==F{j=F
goto f
}
aG= *_i32(a,uint32(aE)+16)
j=aG
f:m.G0=q+16
if j!=0{goto I
}
aH= *_i32(a,uint32(l0)+216)
ao=aH
N:aI= *_i32(a,uint32(l1)+16)
aJ= *_i32(a,uint32(l1)+20)
aK=Fn15173(m,ao,aI,aJ,l1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto n
J:x=Fn15163(m,10)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l0)+216)=x
if x!=0{ao=x
goto N
}
goto b
a:return
K:y=h+1
Y=X
Z=V
aa=W
O:z=(aa+Y&255)*9
ab=base.I32_rotl(z+Z,int32(7))*5
ac=int32(*_u8(a,uint32(y)))
if ac!=0{y=y+1
Y=ac
Z=ab
aa=z
goto O
}
ad=ab
ae=z
goto L
o:aM= *_i32(a,uint32(l1)+16)
if aM!=0{goto b
}
aq=0
aN= *_i32(a,uint32(l1)+36)
Fn37099(m,aq,l0,aN,9759261,aq)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=aP+1
goto b
q:aT= *_i32(a,uint32(l0)+184)
aU=Fn15102(m,aT,l2,-1)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(b)+12)=aU
goto r
s:aW= *_i32(a,uint32(l0)+184)
aX=Fn15102(m,aW,l3,-1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(b)+16)=aX
goto t
u: *_f32(a,uint32(b)+4)=aw
goto v
e:R=0
Fn37099(m,R,l0,R,9744143,R)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn37119(m,b)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if s==0{goto b
}
S=s
P:av= *_i32(a,uint32(S))
Fn37119(m,S)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if av!=0{S=av
goto P
}
goto b
Q:bf= *_i32(a,uint32(l0)+40)
bg=Fn15174(m,bf,d,l2,l3,b)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if 0<=bg{f=g
goto c
}
goto e
h:d= *_i32(a,uint32(at)+4)
if d!=0{goto R
}
g=L
S:if d==0{P=g
goto D
}
k= *_i32(a,uint32(l0)+40)
if k==0{goto T
}
l=0
a5=m.G0
t=a5-16
m.G0=t
if k==l{e=l
goto g
}
if d==0{e=l
goto g
}
a6= *_i32(a,uint32(k)+4)
if a6==0{e=l
goto g
}
a7= *_i32(a,uint32(k)+16)
au=0
a8=Fn15169(m,a7,d,l2,l3,au)
a=m.M
a9=Fn15170(m,k,d,l2,l3,a8,t+12)
a=m.M
ba= *_i32(a,uint32(t)+12)
if ba==au{e=l
goto g
}
bb= *_i32(a,uint32(a9)+16)
e=bb
g:m.G0=t+16
if e==0{goto Q
}
ax= *_f32(a,uint32(b)+4)
bp= *_f32(a,uint32(e)+4)
if base.F32_ge(ax,bp)!=0{goto U
}
O=e
V:u= *_i32(a,uint32(O))
if u!=0{goto W
}
X: *_i32(a,uint32(b))=u
*_i32(a,uint32(O))=b
f=g
goto c
y:L=as
goto h
C:c=l0- -64
goto d
B:c=l0+72
goto d
A:L=l0+68
goto h
w:K=0
Fn37099(m,K,l0,K,9744143,K)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn37119(m,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
z:c=l0+48
goto d
x:c=l0+44
goto d
R:g=J
goto S
T:N=Fn15163(m,1024)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(l0)+40)=N
if N==0{goto e
}
a3=Fn15174(m,N,d,l2,l3,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if 0<=a3{f=g
goto c
}
goto e
U: *_i32(a,uint32(b))=e
bc= *_i32(a,uint32(l0)+40)
bd=Fn15168(m,bc,d,l2,l3,b,0,1)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
f=g
goto c
W:bq= *_f32(a,uint32(u)+4)
if base.F32_le(bq,ax)==0{O=u
goto V
}
goto X
E: *_i32(a,uint32(c))=b
*_i32(a,uint32(b))=0
f=c
goto c
F: *_i32(a,uint32(b))=v
*_i32(a,uint32(c))=b
f=c
goto c
H:bs= *_f32(a,uint32(w)+4)
if base.F32_le(bs,ay)==0{Q=w
goto G
}
goto i
goto i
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
