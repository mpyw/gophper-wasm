//go:build !arm64 && !amd64

package p142
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p141"
"unsafe"
)
func Fn609(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,o,a2,F,X,Y,Z,a3,a4,u,k,v,aa,ab,ac,ad int64
var ae,af,ag,a5,G,w,ah,ai,x,a6,l,y,H,aj,ak,a7 int64
var h,n,al,a8,am,a9,an,ba,ao,bb int64
var bc,bd,be,c,b,bf,p,ap,bg,q,I,bh,bi,bj,bk,aq int32
var J,bl,r,bm,bn,i,K,L,N,O,bo,s,bp,bq,br,bs int32
var bt,bu,bv,bw,bx,ar,as,by,at,bz,bA,bB,bC,bD,bE,bF int32
var g,bG,f,bH,au,av,z,bI,bJ,bK,aw,ax,ay,bL,bM,az int32
var A,bN,bO,bP,aA,aB,aC,bQ,bR,aD,bS,bT,bU,P,d,Q int32
var bV,bW,aE,R,bX,aF,B,bY,aG,aH,S,aI,bZ,b0,b1,aJ int32
var T,b2,b3,aK,aL,b4,aM,aN,aO,b5,b6,b7,aP,aQ,aR,b8 int32
var b9,aS,aT,ca,aU,aV,cb,cc,cd,aW,aX,ce,cf,C,j,aY int32
var U,t,cg,ch,aZ,V,ci,cj,ck,W,cl,cm,cn,co,D,a0 int32
var a1,cp,cq,cr,cs,ct,cu,E int32
_,_,_,_,_,_,_,_,_,_=bm,bp,bA,bW,bX,bY,b5,b8,cb,ce
e=0
bc=m.G0
bd=m.G4
if bc-bd<65536{goto u
}
be=m.G0
c=be-48
m.G0=c
b= *_i32(a,uint32(l1)+4)
bf= *_i32(a,uint32(b)+64)
if bf!=0{goto v
}
if l0!=0{goto w
}
cs= *(*int32)(unsafe.Add(a,_consts[0]))
ct=m.T0[cs].(func(*base.Module,int32,int32,int32)int32)(m,l1,l2,l3)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
E=ct
e:m.G0=c+48
return E
u:base.Wasm_trap_unreachable()
for{}
v:p=int32(*_u8(a,uint32(b)+4))
ap=1
bg=int32(*_u16(a,uint32(l1)+80))
q=bg&128
I=p^ap|int32(uint32(q)>>7)
if I&ap==0{goto m
}
if q!=0{goto m
}
u=e
k=e
v=e
i=0
f:if uint32(l3)<2147483647{goto x
}
K=2147483647
y:L=0
aa=u
ab=e
N=base.B2i32(q==L)
ac=e
ad=e
z:if i==0{l=aa
y=ad
goto g
}
O=c+8
bo=m.G0
s=bo-16
m.G0=s
if O!=0{goto A
}
B:m.G0=s+16
a5= *_i64(a,uint32(c)+8)
G= *_i64(a,uint32(c)+16)
br=base.B2i32(G<k)
w=a5-v-base.I64_extend_i32_u(br)
ah= *_i64(a,uint32(b)+8)
if w<=ah{goto C
}
D:if p&1==0{goto n
}
bs= *_i32(a,uint32(b))
bt=Fn10951(m,bs,1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt!=0{goto n
}
bv=1
*_u8(a,uint32(b)+4)=uint8(bv)
n:bw=1
*_u8(a,uint32(b)+5)=uint8(bw)
E= -1
goto e
m:bh= *_i32(a,uint32(b))
bi=Fn10951(m,bh,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi!=0{goto E
}
aq=0
*_u8(a,uint32(b)+4)=uint8(aq)
if I&1!=0{u=e
k=e
v=e
i=aq
goto f
}
F:o= *_i64(a,uint32(b)+8)
if 0<o{goto o
}
if o!=0{F=o
goto p
}
a2= *_i64(a,uint32(b)+16)
if a2!=0{goto o
}
F=o
p:u=F
k=e
v=e
i=0
goto f
o:J=c+24
bl=m.G0
r=bl-16
m.G0=r
if J!=0{goto G
}
H:m.G0=r+16
a3= *_i64(a,uint32(c)+32)
a4= *_i64(a,uint32(c)+24)
u=o
k=a3
v=a4
i=1
goto f
a:return 0
E:bk=int32(*_u8(a,uint32(b)+4))
if(I|bk)&1==0{goto F
}
F=e
goto p
G: *_i64(a,uint32(r)+8)=0
bm=Fn37745(m,0,1000,r+8)
a=m.M
X= *_i64(a,uint32(r)+8)
Y=1000000000
Z=base.I64_div_u_s(X,Y)
*_i64(a,uint32(J))=Z
bn=base.I32_div_u_s(base.I32_wrap_i64(X-Z*Y),int32(1000))
*_i64(a,uint32(J)+8)=base.I64_extend_i32_u(bn)
goto H
x:K=l3
goto y
h:a0=0
if a0<D{goto I
}
a1=a0
J:E=a1
goto e
q:cl= *_i32(a,uint32(b))
cm=Fn10951(m,cl,1)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if cm!=0{D=W
goto h
}
co=1
*_u8(a,uint32(b)+4)=uint8(co)
D=W
goto h
K:if 0<j{goto L
}
if l0==0{goto c
}
if q==0{goto c
}
ck= *_i32(a,uint32(b)+68)
if ck!=1{goto c
}
*_i32(a,uint32(b)+68)=0
c:if p&1==0{D=j
goto h
}
W=j
goto q
g:Fn17914(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(b)+68)=0
ar= *_i32(a,uint32(b)+32)
if l0!=0{goto M
}
bE=Fn16460(m,ar,l2,K)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
g=bE
r:if i!=0{goto N
}
h=ab
n=ac
O:f= *_i32(a,uint32(b)+32)
if f!=0{goto P
}
d=base.B2i32(g<=0)
b:if g<=0{goto Q
}
if d==0{j=g
goto i
}
if p&1!=0{goto R
}
switch d-2{case 0:goto S
case 1:goto T
default:C=N
}
j:if C!=0{aa=l
ab=h
N=1
ac=n
ad=y
goto z
}
j=g
i:goto K
A: *_i64(a,uint32(s)+8)=0
bp=Fn37745(m,0,1000,s+8)
a=m.M
ae= *_i64(a,uint32(s)+8)
af=1000000000
ag=base.I64_div_u_s(ae,af)
*_i64(a,uint32(O))=ag
bq=base.I32_div_u_s(base.I32_wrap_i64(ae-ag*af),int32(1000))
*_i64(a,uint32(O)+8)=base.I64_extend_i32_u(bq)
goto B
C:ai=G-k
if G<k{goto U
}
x=ai
V:if ah!=w{l=x
y=w
goto g
}
a6= *_i64(a,uint32(b)+16)
if x<=a6{l=x
y=w
goto g
}
goto D
U:x=ai+1000000
goto V
M:as=Fn16457(m,ar,l2,K)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
at= *_i32(a,uint32(b)+76)
if at==0{g=as
goto r
}
bz= *_i32(a,uint32(at)+28)
if bz==0{g=as
goto r
}
bA=Fn11256(m,l1,3)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC=int32(*_u16(a,uint32(l1)+80))
bD=bC|8
*_u16(a,uint32(l1)+80)=uint16(bD)
j=0
goto i
N:H= *_i64(a,uint32(b)+16)
aj=H-l
bG=base.B2i32(H<l)
if H<l{goto W
}
ak=aj
X:a7= *_i64(a,uint32(b)+8)
h=a7-y-base.I64_extend_i32_u(bG)
n=ak
goto O
W:ak=aj+1000000
goto X
P:if 0<g{P=0
goto k
}
bH= *_i32(a,uint32(f))
if bH!=0{goto Y
}
au= *_i32(a,uint32(f)+124)
switch au-1{case 0:P=au
goto k
case 1:goto l
default:}
av= *_i32(a,uint32(f)+52)
if av==3{goto Z
}
az=av
aa:if az==2{goto ab
}
ac:bR= *_i32(a,uint32(f)+52)
aD=bR-4
if uint32(aD)<5{goto ad
}
s:bS=int32(*_u8(a,uint32(f)+72))
if bS&2==0{goto l
}
bT= *_i32(a,uint32(f)+304)
if bT!=0{goto l
}
d=6
goto b
k:d=P
goto b
Y:d=1
goto b
ad:bU=int32(*_u8(a,uint32(aD)+uint32(_consts[1])))
P=bU
goto k
l:d=5
goto b
Z:z= *_i32(a,uint32(f)+40)
bI=Fn17203(m,z,1)
a=m.M
if bI!=0{goto ae
}
bJ=Fn17203(m,z,2)
a=m.M
if bJ!=0{goto af
}
bK=Fn17203(m,z,4)
a=m.M
if bK!=0{goto ag
}
bL= *_i32(a,uint32(f))
if bL!=0{goto s
}
bM= *_i32(a,uint32(f)+52)
az=bM
goto aa
ae:d=2
goto b
af:d=3
goto b
ag:aw= *_i32(a,uint32(z)+32)
if aw==3{goto ah
}
ax=5
ai:if aw==2{goto aj
}
ay=ax
ak:d=ay
goto b
ah:ax=8
goto ai
aj:ay=7
goto ak
ab:A= *_i32(a,uint32(f)+44)
bN=Fn17203(m,A,2)
a=m.M
if bN!=0{goto al
}
bO=Fn17203(m,A,1)
a=m.M
if bO!=0{goto am
}
bP=Fn17203(m,A,4)
a=m.M
if bP!=0{goto an
}
bQ= *_i32(a,uint32(f))
if bQ!=0{goto s
}
goto ac
al:d=3
goto b
am:d=2
goto b
an:aA= *_i32(a,uint32(A)+32)
if aA==3{goto ao
}
aB=5
ap:if aA==2{goto aq
}
aC=aB
ar:d=aC
goto b
ao:aB=8
goto ap
aq:aC=7
goto ar
Q:Q=Fn616(m,l1,g,0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW=base.B2i32(d==2)
if d==2{goto as
}
aE=Q
at:R= *(*int32)(unsafe.Add(a,_consts[2]))
bX=base.B2i32(R==6)
if R==6{goto au
}
aF=Q
av:if l0!=0{goto aw
}
B=Q
ax:bY=base.B2i32(d==3)
if d==3{goto ay
}
aG=B
az:if R==6{goto aA
}
aH=B
aB:if l0!=0{goto aC
}
S=aH
aD:if l0!=0{goto aE
}
aF:if base.B2i32(p==L)|base.B2i32(q!=L)!=0{j=g
goto i
}
if S==0{W=g
goto q
}
aK=i&base.B2i32(uint64(h)<2147483)
aL= *_i32(a,uint32(b))
if l0!=0{goto aG
}
b7=0
*_u16(a,uint32(c)+46)=uint16(b7)
*_i32(a,uint32(c)+40)=aL
if d==2{goto aH
}
aP=514
aI: *_u16(a,uint32(c)+44)=uint16(aP)
if aK!=0{goto aJ
}
aQ= -1
aK:aR=1
b8=Fn14047(m,c+40,aR,aQ)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
C=aR
goto j
as:aE=1
goto at
au:aF=aE
goto av
aw:B=aF
goto ax
ay:aG=1
goto az
aA:aH=aG
goto aB
aC:S=B
goto aD
aE:aI=0
if S!=0{T=aI
goto t
}
if 4294967293<uint32(d-4){T=aI
goto t
}
bZ= *_i32(a,uint32(b)+32)
b0=Fn16442(m,bZ)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if b0!=0{goto aL
}
aJ=8
aM:T=aJ
t:b2=int32(*_u16(a,uint32(l1)+80))
b3=b2&65527|T
*_u16(a,uint32(l1)+80)=uint16(b3)
goto aF
aL:aJ=0
goto aM
aG:b4=0
*_u16(a,uint32(c)+46)=uint16(b4)
*_i32(a,uint32(c)+40)=aL
if d==3{goto aN
}
aM=513
aO: *_u16(a,uint32(c)+44)=uint16(aM)
if aK!=0{goto aP
}
aN= -1
aQ:aO=1
b5=Fn14047(m,c+40,aO,aN)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
C=aO
goto j
aN:aM=514
goto aO
aP:al=1000
a8=base.I64_div_s(n,al)
aN=base.I32_wrap_i64(h*al+a8)
goto aQ
aH:aP=513
goto aI
aJ:am=1000
a9=base.I64_div_s(n,am)
aQ=base.I32_wrap_i64(h*am+a9)
goto aK
d:C=N
goto j
R:aS=i&base.B2i32(uint64(h)<2147483)
aT= *_i32(a,uint32(b))
if l0!=0{goto aR
}
cd=0
*_u16(a,uint32(c)+46)=uint16(cd)
*_i32(a,uint32(c)+40)=aT
if d==2{goto aS
}
aW=514
aT: *_u16(a,uint32(c)+44)=uint16(aW)
if aS!=0{goto aU
}
aX= -1
aV:ce=Fn14047(m,c+40,1,aX)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto d
aR:ca=0
*_u16(a,uint32(c)+46)=uint16(ca)
*_i32(a,uint32(c)+40)=aT
if d==3{goto aW
}
aU=513
aX: *_u16(a,uint32(c)+44)=uint16(aU)
if aS!=0{goto aY
}
aV= -1
aZ:cb=Fn14047(m,c+40,1,aV)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto d
aW:aU=514
goto aX
aY:an=1000
ba=base.I64_div_s(n,an)
aV=base.I32_wrap_i64(h*an+ba)
goto aZ
aS:aW=513
goto aT
aU:ao=1000
bb=base.I64_div_s(n,ao)
aX=base.I32_wrap_i64(h*ao+bb)
goto aV
S: *_i32(a,uint32(b)+68)=1
goto d
T: *_i32(a,uint32(b)+68)=2
goto d
L:aY= *_i32(a,uint32(l1)+116)
if aY==0{goto c
}
U= *_i32(a,uint32(aY)+20)
if U==0{goto c
}
t= *_i32(a,uint32(U))
if t==0{goto c
}
cg=int32(*_u8(a,uint32(t)+12))
if cg&1==0{goto c
}
ch= *_i32(a,uint32(t)+16)
aZ=ch+j
*_i32(a,uint32(t)+16)=aZ
V=0
ci= *_i32(a,uint32(t)+20)
Fn11210(m,U,7,V,V,V,aZ,ci)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto c
I:a1=D
goto J
w:cp= *(*int32)(unsafe.Add(a,_consts[3]))
cq=m.T0[cp].(func(*base.Module,int32,int32,int32)int32)(m,l1,l2,l3)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
E=cq
goto e
}
func Fn2561(m*base.Module,l0 int32,l1 int32){a:=m.M
var ap,b,aq,I,ar,p,as,q,g,at,au,r,av,J,aw,A int32
var B,K,L,N,s,O,t,P,ax,C,ay,az,aA,j,aB,aC int32
var aD,Q,aE,u,aF,aG,aH,k,aI,aJ,R,S,aK,T,U,aL int32
var aM,aN,V,c,aO,aP,aQ,D,aR,v,aS,aT,aU,l,aV,aW int32
var W,X,aX,Y,Z,aY,aZ,a0,aa,d,a1,a2,a3,E,a4,w int32
var a5,a6,a7,n,a8,a9,ab,ac,ba,ad,ae,bb,bc,bd,af,e int32
var be,bf,bg,F,bh,x,bi,bj,bk,o,bl,bm,ag,ah,bn,ai int32
var aj,bo,bp,bq,ak,f,br,bs,bt,G,bu,bv,bw,bx,i,al int32
var am,by,bz,bA,bB,bC,h,bD,H,bE,bF,bG,bH,bI,bJ,bK int32
var bL int32
var an,ao,y,z int64
_=bJ
ap=m.G0
b=ap-144
m.G0=b
aq= *_i32(a,uint32(l0)+28)
if aq!=2{goto k
}
q=l0+48
g= *(*int32)(unsafe.Add(a,_consts[4]))
at=int32(*_u8(a,uint32(l0)+56))
if at==8{goto l
}
C=g
m:if C==0{goto n
}
az= *_i32(a,uint32(C)+4)
Fn11503(m,3,1,az+20,0,q)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b:m.G0=b+144
return
k:I=2
Fn11502(m,I,I)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
p=0
Fn11503(m,1,p,p,p,p)
a=m.M
as=m.ExcPending
if as==0{goto b
}
a:return
g:j=l0- -64
aB=int32(*_u8(a,uint32(l0)+72))
if aB!=7{goto o
}
aD= *_i32(a,uint32(q))
Q= *_i32(a,uint32(aD-8))
aE= *_i32(a,uint32(j))
u=Fn13251(m,aE,8433110,1)
a=m.M
if u!=0{goto p
}
Fn11511(m,2,8417861,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
l:if g==0{goto g
}
au= *_i32(a,uint32(q))
r= *_i32(a,uint32(au)+16)
if r==g{goto g
}
av=int32(*_u8(a,uint32(g)+16))
if av&1!=0{goto q
}
N=r
r:s= *_i32(a,uint32(N)+8)
O=base.B2i32(s==g)
if s==g{t=O
goto h
}
if s!=0{N=s
goto r
}
t=O
h:P=t
s:if P!=0{goto g
}
ax= *(*int32)(unsafe.Add(a,_consts[4]))
C=ax
goto m
q:J= *_i32(a,uint32(r)+312)
if J==0{goto t
}
aw= *_i32(a,uint32(r)+328)
A=aw
B=J-1
u:K= *_i32(a,uint32(A))
L=base.B2i32(K==g)
if K==g{t=L
goto h
}
if B!=0{A=A+4
B=B-1
goto u
}
t=L
goto h
t:P=0
goto s
n:Fn11503(m,9,1,0,18,q)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
o:Fn11503(m,9,2,0,6,j)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
v:D=base.I32_wrap_i64(an)
*_i32(a,uint32(b)+124)=D
aR= *_i32(a,uint32(j))
v=Fn13251(m,aR,8424937,1)
a=m.M
if v!=0{goto w
}
Fn11511(m,2,8417841,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
p:aF=0
*_u8(a,uint32(b)+143)=uint8(aF)
aG=int32(*_u8(a,uint32(u)+8))
if aG==10{goto x
}
k=u
y:an=Fn13638(m,k,b+143)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=int32(*_u8(a,uint32(b)+143))
if aJ==1{goto z
}
if 18446744069414584319<uint64(an-2147483648){goto v
}
*_i64(a,uint32(b)+20)=9223372034707292160
*_i32(a,uint32(b)+16)=8433110
Fn11511(m,2,9101297,b+16)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
x:aH= *_i32(a,uint32(u))
k=aH+8
goto y
z:R=int32(*_u8(a,uint32(k)+8))
if R==10{goto A
}
T=k
U=R
B:switch U&255-2{case 0,1,16:goto C
case 2:goto D
case 3:goto E
case 4:goto F
case 5:goto G
case 6:goto H
case 7:goto I
case 8,9,13,15:goto J
case 10:goto K
case 11:goto L
case 12:goto M
case 14:goto N
case 17:goto O
default:V=8793884
}
P:c=V
c: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=8433110
Fn11510(m,2,8752540,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
C:V=8787396
goto P
J:base.Wasm_trap_unreachable()
for{}
O:c=8524527
goto c
N:c=9023364
goto c
M:c=9017202
goto c
G:c=8423666
goto c
L:c=8952703
goto c
K:c=8952984
goto c
I:c=8987399
goto c
F:c=8850815
goto c
E:c=8524692
goto c
D:c=8482294
goto c
H:aL= *_i32(a,uint32(T))
aM= *_i32(a,uint32(aL)+16)
aN= *_i32(a,uint32(aM)+4)
c=aN+20
goto c
A:S= *_i32(a,uint32(k))
aK=int32(*_u8(a,uint32(S)+16))
T=S+8
U=aK
goto B
Q:E=base.I32_wrap_i64(ao)
*_i32(a,uint32(b)+128)=E
a4= *_i32(a,uint32(j))
w=Fn13251(m,a4,8826803,5)
a=m.M
if w!=0{goto R
}
Fn11511(m,2,8418255,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto b
w:aS=0
*_u8(a,uint32(b)+143)=uint8(aS)
aT=int32(*_u8(a,uint32(v)+8))
if aT==10{goto S
}
l=v
T:ao=Fn13638(m,l,b+143)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=int32(*_u8(a,uint32(b)+143))
if aW==1{goto U
}
if 18446744069414584319<uint64(ao-2147483648){goto Q
}
*_i64(a,uint32(b)+52)=9223372034707292160
*_i32(a,uint32(b)+48)=8424937
Fn11511(m,2,9101297,b+48)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
S:aU= *_i32(a,uint32(v))
l=aU+8
goto T
U:W=int32(*_u8(a,uint32(l)+8))
if W==10{goto V
}
Y=l
Z=W
W:switch Z&255-2{case 0,1,16:goto X
case 2:goto Y
case 3:goto Z
case 4:goto aa
case 5:goto ab
case 6:goto ac
case 7:goto ad
case 8,9,13,15:goto ae
case 10:goto af
case 11:goto ag
case 12:goto ah
case 14:goto ai
case 17:goto aj
default:aa=8793884
}
ak:d=aa
d: *_i32(a,uint32(b)+36)=d
*_i32(a,uint32(b)+32)=8424937
Fn11510(m,2,8752540,b+32)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
X:aa=8787396
goto ak
ae:base.Wasm_trap_unreachable()
for{}
aj:d=8524527
goto d
ai:d=9023364
goto d
ah:d=9017202
goto d
ab:d=8423666
goto d
ag:d=8952703
goto d
af:d=8952984
goto d
ad:d=8987399
goto d
aa:d=8850815
goto d
Z:d=8524692
goto d
Y:d=8482294
goto d
ac:aY= *_i32(a,uint32(Y))
aZ= *_i32(a,uint32(aY)+16)
a0= *_i32(a,uint32(aZ)+4)
d=a0+20
goto d
V:X= *_i32(a,uint32(l))
aX=int32(*_u8(a,uint32(X)+16))
Y=X+8
Z=aX
goto W
al:F=base.I32_wrap_i64(y)
*_i32(a,uint32(b)+132)=F
bh= *_i32(a,uint32(j))
x=Fn13251(m,bh,8504552,6)
a=m.M
if x!=0{goto am
}
Fn11511(m,2,8417940,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto b
R:a5=0
*_u8(a,uint32(b)+143)=uint8(a5)
a6=int32(*_u8(a,uint32(w)+8))
if a6==10{goto an
}
n=w
ao:y=Fn13638(m,n,b+143)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=int32(*_u8(a,uint32(b)+143))
if a9==1{goto ap
}
if 18446744069414584319<uint64(y-2147483648){goto al
}
*_i64(a,uint32(b)+84)=9223372034707292160
*_i32(a,uint32(b)+80)=8826803
Fn11511(m,2,9101297,b+80)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto b
an:a7= *_i32(a,uint32(w))
n=a7+8
goto ao
ap:ab=int32(*_u8(a,uint32(n)+8))
if ab==10{goto aq
}
ad=n
ae=ab
ar:switch ae&255-2{case 0,1,16:goto as
case 2:goto at
case 3:goto au
case 4:goto av
case 5:goto aw
case 6:goto ax
case 7:goto ay
case 8,9,13,15:goto az
case 10:goto aA
case 11:goto aB
case 12:goto aC
case 14:goto aD
case 17:goto aE
default:af=8793884
}
aF:e=af
e: *_i32(a,uint32(b)+68)=e
*_i32(a,uint32(b)+64)=8826803
Fn11510(m,2,8752540,b- -64)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
as:af=8787396
goto aF
az:base.Wasm_trap_unreachable()
for{}
aE:e=8524527
goto e
aD:e=9023364
goto e
aC:e=9017202
goto e
aw:e=8423666
goto e
aB:e=8952703
goto e
aA:e=8952984
goto e
ay:e=8987399
goto e
av:e=8850815
goto e
au:e=8524692
goto e
at:e=8482294
goto e
ax:bb= *_i32(a,uint32(ad))
bc= *_i32(a,uint32(bb)+16)
bd= *_i32(a,uint32(bc)+4)
e=bd+20
goto e
aq:ac= *_i32(a,uint32(n))
ba=int32(*_u8(a,uint32(ac)+16))
ad=ac+8
ae=ba
goto ar
aG:G=base.I32_wrap_i64(z)
*_i32(a,uint32(b)+136)=G
if 0<y{goto aH
}
if y==0{goto i
}
if-2147483648-F<=D{goto i
}
Fn11511(m,2,8528796,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto b
am:bi=0
*_u8(a,uint32(b)+143)=uint8(bi)
bj=int32(*_u8(a,uint32(x)+8))
if bj==10{goto aI
}
o=x
aJ:z=Fn13638(m,o,b+143)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm=int32(*_u8(a,uint32(b)+143))
if bm==1{goto aK
}
if 18446744069414584319<uint64(z-2147483648){goto aG
}
*_i64(a,uint32(b)+116)=9223372034707292160
*_i32(a,uint32(b)+112)=8504552
Fn11511(m,2,9101297,b+112)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto b
aI:bk= *_i32(a,uint32(x))
o=bk+8
goto aJ
aK:ag=int32(*_u8(a,uint32(o)+8))
if ag==10{goto aL
}
ai=o
aj=ag
aM:switch aj&255-2{case 0,1,16:goto aN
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
case 17:goto aZ
default:ak=8793884
}
a0:f=ak
f: *_i32(a,uint32(b)+100)=f
*_i32(a,uint32(b)+96)=8504552
Fn11510(m,2,8752540,b+96)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto b
aN:ak=8787396
goto a0
aU:base.Wasm_trap_unreachable()
for{}
aZ:f=8524527
goto f
aY:f=9023364
goto f
aX:f=9017202
goto f
aR:f=8423666
goto f
aW:f=8952703
goto f
aV:f=8952984
goto f
aT:f=8987399
goto f
aQ:f=8850815
goto f
aP:f=8524692
goto f
aO:f=8482294
goto f
aS:bo= *_i32(a,uint32(ai))
bp= *_i32(a,uint32(bo)+16)
bq= *_i32(a,uint32(bp)+4)
f=bq+20
goto f
aL:ah= *_i32(a,uint32(o))
bn=int32(*_u8(a,uint32(ah)+16))
ai=ah+8
aj=bn
goto aM
i:if 0<z{goto a1
}
if z==0{goto j
}
if-2147483648-G<=E{goto j
}
Fn11511(m,2,8528724,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto b
aH:if D<=F^2147483647{goto i
}
Fn11511(m,2,8528761,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto b
j:i=b+124
al= *_i32(a,uint32(i)+12)
am= *_i32(a,uint32(i)+8)
by= *_i32(a,uint32(Q)+uint32(_consts[5]))
if by!=0{goto a2
}
bB=Fn2711(m,am,al)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
h=bB
a3:if h!=0{goto a4
}
a5:if h==0{goto a6
}
bI= *(*int32)(unsafe.Add(a,_consts[4]))
bJ=Fn11547(m,l1,bI)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(l1))
*_i32(a,uint32(bL-8))=h
goto b
a1:if E<=G^2147483647{goto j
}
Fn11511(m,2,8528688,0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto b
a2:bz=Fn2712(m,am,al)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
h=bz
goto a3
a4:bD= *_i32(a,uint32(h)+uint32(_consts[6]))
H=0
*_i32(a,uint32(h)+uint32(_consts[6]))=H
bE= *_i32(a,uint32(i))
bF= *_i32(a,uint32(i)+4)
bG= *_i32(a,uint32(i)+8)
bH= *_i32(a,uint32(i)+12)
Fn2740(m,h,Q,H,H,bE,bF,bG,bH)
a=m.M
*_i32(a,uint32(h)+uint32(_consts[6]))=bD
goto a5
a6: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn4160(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,az,o,K,L,N,O,r,P,Q,R,A,s,S,T,p int32
var U,t,u,e,v,n,V,aA,W,aB,X,Y,aC,B,Z,aa int32
var ab,aD,C,ac,aE,ad,aF,D,ae,af,f,aG,aH,g,w,d int32
var j,ag,ah,aI,b,x,ai,aj,aJ,aK,aL,aM,ak,aN,al,E int32
var am,an,k,l,aO,aP,c,ao,F,aQ,h,y,aR,q,aS,ap int32
var aT,aq,G,ar,as,z,at,aU,au,av,aV,H,aw,ax,I,J int32
var aW,ay int32
i=l1+l2
az=int32(*_u8(a,uint32(l0)+120))
if az&8==0{goto e
}
o= *_i32(a,uint32(l0)+136)
if o==0{w=l1
goto h
}
K=int32(*_u8(a,uint32(l0)+129))
L=K&240
if L!=224{goto k
}
N=3
l:O=K&224
if O==192{goto m
}
r=N
n:P=0
Q=base.B2i32(l2!=P)
R=l0+129
if l2==P{goto o
}
if uint32(r)<=uint32(o){goto p
}
A=o
s=l1
q:S=int32(*_i8(a,uint32(s)))
if-65<S{g=s
goto b
}
T=1
*_i32(a,uint32(l0)+136)=A+T
*_u8(a,uint32(A+R))=uint8(S)
p=s+T
U=base.B2i32(uint32(p)<uint32(i))
t= *_i32(a,uint32(l0)+136)
if uint32(r)<=uint32(t){u=t
e=p
v=U
goto f
}
if uint32(p)<uint32(i){A=t
s=p
goto q
}
u=t
e=p
v=U
f:if u!=r{goto r
}
n=int32(*_u8(a,uint32(R)))
if n&224==192{goto s
}
if O==192{g=e
goto b
}
if n&240==224{goto t
}
if L==224{g=e
goto b
}
if n&248!=240{g=e
goto b
}
ab=6
aD=int32(*_u8(a,uint32(l0)+130))
C=63
ac=n<<18&1835008|aD&C<<12
aE=int32(*_u8(a,uint32(l0)+131))
ad=ac|aE&C<<(uint(ab)%32)
aF=int32(*_u8(a,uint32(l0)+132))
D=ad|aF&C
if D&2097120==128{f=ab
goto c
}
if ad&2095104==55296{goto u
}
ae=36
if uint32(D-64976)<32{f=ae
goto c
}
af=65534
if D&af!=af{g=e
goto b
}
if 1114111<uint32(ac){g=e
goto b
}
f=ae
c:aG= *_i32(a,uint32(l0)+44)
Fn3912(m,aG,l1,f)
a=m.M
aH=m.ExcPending
if aH!=0{goto g
}
g=e
b: *_i32(a,uint32(l0)+136)=0
w=g
h:if uint32(i)<=uint32(w){goto e
}
d=w
v:j=int32(*_u8(a,uint32(d)))
ag=base.I32_extend8_s(j)
if 0<=ag{goto w
}
if j&224==192{b=2
goto i
}
if j&240==224{b=3
goto i
}
if j&248!=240{c=1
goto a
}
b=4
i:x=i-d
if uint32(x)<uint32(b){goto x
}
switch j-237{case 0:goto y
case 1:goto j
case 2:goto z
default:}
if j!=194{goto j
}
ai=int32(*_u8(a,uint32(d)+1))
if 159<uint32(ai){c=b
goto a
}
if ai&32!=0{c=b
goto a
}
k=6
l=b
d:aO= *_i32(a,uint32(l0)+44)
Fn3912(m,aO,d,k)
a=m.M
aP=m.ExcPending
if aP!=0{goto g
}
c=l
a:ao=d+c
if uint32(ao)<uint32(i){d=ao
goto v
}
e:F=0
*_i32(a,uint32(l0)+124)=F
*_u8(a,uint32(l0)+128)=uint8(F)
*_i32(a,uint32(l0)+80)=i
if l2!=0{goto A
}
ay=F
B:return ay
k:N=4
goto l
m:r=2
goto n
r:if v==0{goto e
}
w=e
goto h
o:u=o
e=l1
v=Q
goto f
p:u=o
e=l1
v=Q
goto f
s:V=6
aA=int32(*_u8(a,uint32(l0)+130))
if n<<(uint(V)%32)&1984|aA&32==128{f=V
goto c
}
g=e
goto b
t:W=6
aB=int32(*_u8(a,uint32(l0)+130))
X=63
Y=n<<12&61440|aB&X<<(uint(W)%32)
aC=int32(*_u8(a,uint32(l0)+131))
B=Y|aC&X
if B&65504==128{f=W
goto c
}
if Y&63488==55296{goto C
}
Z=36
if uint32(B-64976)<32{f=Z
goto c
}
aa=65534
if B&aa==aa{f=Z
goto c
}
g=e
goto b
C:f=40
goto c
u:f=40
goto c
g:return 0
w:ah=1
aI=int32(*_u8(a,uint32(j)+uint32(_consts[7])))
if aI==0{c=ah
goto a
}
k=6
l=ah
goto d
x:if x!=0{goto D
}
E: *_i32(a,uint32(l0)+136)=x
goto e
D:base.MemoryCopy(m,l0+129,d,x)
goto E
j:if 4<uint32((ag+16)&255){c=b
goto a
}
aM=int32(*_u8(a,uint32(d)+2))
if aM!=191{c=b
goto a
}
ak=int32(*_u8(a,uint32(d)+3))
if ak&254!=190{c=b
goto a
}
aN=int32(*_u8(a,uint32(d)+1))
al=j<<18&1835008|aN&63<<12
E=al|ak|4032
if E&2095104==55296{goto F
}
am=36
if uint32(E-64976)<32{k=am
l=b
goto d
}
an=65534
if E&an!=an{c=b
goto a
}
if 1114111<uint32(al){c=b
goto a
}
k=am
l=b
goto d
z:aJ=int32(*_u8(a,uint32(d)+1))
switch aJ-183{case 0:goto G
default:c=b
goto a
case 8:goto H
}
y:aj=int32(*_u8(a,uint32(d)+1))
if uint32(aj)<160{c=b
goto a
}
if aj&32==0{c=b
goto a
}
k=40
l=b
goto d
H:aL=int32(*_u8(a,uint32(d)+2))
if aL&254!=190{c=b
goto a
}
k=36
l=b
goto d
G:aK=int32(*_u8(a,uint32(d)+2))
if 32<=uint32((aK+112)&255){c=b
goto a
}
k=36
l=b
goto d
F:k=40
l=b
goto d
A:aQ= *_i32(a,uint32(l0)+88)
h=l1
y=aQ
I:aR= *_i32(a,uint32(l0))
q=m.T0[aR].(func(*base.Module,int32,int32,int32)int32)(m,l0,h,i)
a=m.M
aS=m.ExcPending
if aS!=0{goto g
}
if uint32(h)<uint32(q){goto J
}
I=h
J=y
K: *_i32(a,uint32(l0)+88)=J
if uint32(I)<uint32(i){h=I
y=J
goto I
}
aW= *_i32(a,uint32(l0)+124)
ay=aW
goto B
J:if(q-h)&1!=0{goto L
}
G=y
ar=h
M:if h!=q-1{goto N
}
ax=G
O:I=q
J=ax
goto K
L:ap=int32(*_i8(a,uint32(h)))
if ap!=10{goto P
}
aT= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=aT+1
aq=0
Q:G=aq
ar=h+1
goto M
P:aq=y+base.B2i32(-65<ap)
goto Q
N:as=G
z=ar
R:at=int32(*_i8(a,uint32(z)))
if at==10{goto S
}
au=as+base.B2i32(-65<at)
T:av=int32(*_i8(a,uint32(z+1)))
if av!=10{goto U
}
aV= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=aV+1
H=0
V:aw=z+2
if aw!=q{as=H
z=aw
goto R
}
ax=H
goto O
S:aU= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=aU+1
au=0
goto T
U:H=au+base.B2i32(-65<av)
goto V
}
func Fn4616(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,K,L,t,N,h,u,l,O,i,v,w,n,j,k,P int32
var Q,x,e,f,R,S,T,U,y,V,W,g,z,A,B,C int32
var D,o,X,E,Y,Z,aa,ab,p,ac,ad,ae,af,ag,ah,ai int32
var aj,ak,al,am,an,ao,ap,aq,ar,d,as,at,au,av,aw,ax int32
var ay,az,aA,c,aB,F,aC,aD,aE,aF,q,aG,aH,aI,aJ,aK int32
var aL,aM,aN,aO,aP,aQ,aR,G,aS,aT,aU,aV,aW,aX,aY,aZ int32
var a0,a1,r,a2,H,a3,a4,a5,a6,s,a7,a8,a9,ba,bb,bc int32
var bd,be,bf,bg,bh,bi,bj,bk,bl,bm,b,I,bn int32
J=m.G0
K=m.G4
if J-K<65536{goto p
}
L=m.G0
m.G0=L-32
if uint32(l0)<=1119{h=l0<<1+22603168
goto g
}
if l0==8254{goto q
}
if uint32(l0+-8192)<=4351{h=l0<<1+22589024
goto g
}
if uint32(l0-19968)<=20991{h=l0<<1+22574176
goto g
}
t= *(*int32)(unsafe.Add(a,_consts[8]))
if l0<t{goto k
}
N= *(*int32)(unsafe.Add(a,_consts[9]))
if N<=l0{goto k
}
h=(l0-t)<<1+22656096
g:u=int32(*_u16(a,uint32(h)))
if u!=0{i=u
goto l
}
r:if l0<=65339{goto s
}
switch l0-65504{case 0:goto t
case 1:goto u
case 2:goto v
default:}
if l0!=65340{goto h
}
c=8512
d:aB= *_i32(a,uint32(l1)+28)
F=aB&65280
if F==1280{goto w
}
if F==512{goto x
}
y:q= -1
aG= *_i32(a,uint32(l1)+24)
aH= *_i32(a,uint32(l1)+16)
aI=m.T0[aH].(func(*base.Module,int32,int32)int32)(m,27,aG)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI<0{b=q
goto b
}
aK= *_i32(a,uint32(l1)+24)
aL= *_i32(a,uint32(l1)+16)
aM=m.T0[aL].(func(*base.Module,int32,int32)int32)(m,36,aK)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM<0{b=q
goto b
}
aO= *_i32(a,uint32(l1)+24)
aP= *_i32(a,uint32(l1)+16)
aQ=m.T0[aP].(func(*base.Module,int32,int32)int32)(m,66,aO)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ<0{b=q
goto b
}
*_i32(a,uint32(l1)+28)=512
x:G= -1
aS= *_i32(a,uint32(l1)+24)
aT= *_i32(a,uint32(l1)+16)
aU=m.T0[aT].(func(*base.Module,int32,int32)int32)(m,int32(uint32(c)>>8),aS)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU<0{b=G
goto b
}
aW= *_i32(a,uint32(l1)+24)
aX= *_i32(a,uint32(l1)+16)
aY=m.T0[aX].(func(*base.Module,int32,int32)int32)(m,c&255,aW)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY<0{b=G
goto b
}
e:I=0
z:bn=m.G0
m.G0=bn+32
return I
p:base.Wasm_trap_unreachable()
for{}
b:I=b
goto z
c:b= -1
goto b
i:a2= *_i32(a,uint32(l1)+28)
H=a2&65280
if H==1280{goto A
}
if H==1024{goto B
}
C:s= -1
a7= *_i32(a,uint32(l1)+24)
a8= *_i32(a,uint32(l1)+16)
a9=m.T0[a8].(func(*base.Module,int32,int32)int32)(m,27,a7)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9<0{b=s
goto b
}
bb= *_i32(a,uint32(l1)+24)
bc= *_i32(a,uint32(l1)+16)
bd=m.T0[bc].(func(*base.Module,int32,int32)int32)(m,40,bb)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd<0{b=s
goto b
}
bf= *_i32(a,uint32(l1)+24)
bg= *_i32(a,uint32(l1)+16)
bh=m.T0[bg].(func(*base.Module,int32,int32)int32)(m,74,bf)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh<0{b=s
goto b
}
B: *_i32(a,uint32(l1)+28)=1024
bj= *_i32(a,uint32(l1)+24)
bk= *_i32(a,uint32(l1)+16)
bl=m.T0[bk].(func(*base.Module,int32,int32)int32)(m,r&127,bj)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if 0<=bl{goto e
}
goto c
D:if 65535<uint32(d){r=d
goto i
}
a0=Fn4752(m,l0,l1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if 0<=a0{goto e
}
goto c
m:if uint32(d-160)<=63{goto E
}
if 37502<uint32(d){goto D
}
c=d
goto d
j:X=int32(*_u8(a,uint32(l1)+29))
E=X<<8
if E!=0{goto F
}
G:ao= *_i32(a,uint32(l1)+24)
ap= *_i32(a,uint32(l1)+16)
aq=m.T0[ap].(func(*base.Module,int32,int32)int32)(m,o,ao)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if 0<=aq{goto e
}
goto c
h:j=22656560
k=1
H:P=int32(*_u16(a,uint32(j)))
if P==l0{goto I
}
Q=int32(*_u16(a,uint32(j+2)))
if l0==Q{C=k
goto n
}
x=k+2
if x!=95{j=j+4
k=x
goto H
}
e=22657088
f=3
J:R=int32(*_u16(a,uint32(e)))
if R==l0{goto K
}
S=int32(*_u16(a,uint32(e+2)))
if l0==S{goto L
}
T=int32(*_u16(a,uint32(e+4)))
if l0==T{goto M
}
U=int32(*_u16(a,uint32(e+6)))
if l0==U{g=f
goto f
}
y=f+4
if y!=379{e=e+8
f=y
goto J
}
if l0==0{goto N
}
V=Fn4752(m,l0,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if 0<=V{goto e
}
goto c
l:v=0
if i&128!=0{goto O
}
w=v
P:if w!=0{goto h
}
n=i&65535
if 127<uint32(n){d=n
goto m
}
o=n
goto j
k:l=l0-57344
if 1879<uint32(l){goto r
}
O=base.I32_div_u_s(l&65535,int32(94))
i=O*162+l+32545
goto l
q:r=65662
goto i
O:w=base.B2i32(base.I32_extend16_s(i)<v)
goto P
v:c=8780
goto d
u:c=8562
goto d
t:c=8561
goto d
Q:c=8514
goto d
s:if l0==165{goto R
}
if l0==8741{goto Q
}
if l0!=65293{goto h
}
c=8541
goto d
R:r=65628
goto i
o:if l0!=0{d=D
goto m
}
o=0
goto j
n:D=C+11553
goto o
I:C=k-1
goto n
f:z=65535
A=94
B=base.I32_div_u_s(g&z,A)
D=(g-B*A+B<<8+31009)&z
goto o
L:g=f-2
goto f
M:g=f-1
goto f
K:g=f-3
goto f
N:o=0
goto j
a:return 0
F:if E==1280{goto S
}
p= -1
ac= *_i32(a,uint32(l1)+24)
ad= *_i32(a,uint32(l1)+16)
ae=m.T0[ad].(func(*base.Module,int32,int32)int32)(m,27,ac)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae<0{b=p
goto b
}
ag= *_i32(a,uint32(l1)+24)
ah= *_i32(a,uint32(l1)+16)
ai=m.T0[ah].(func(*base.Module,int32,int32)int32)(m,40,ag)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai<0{b=p
goto b
}
ak= *_i32(a,uint32(l1)+24)
al= *_i32(a,uint32(l1)+16)
am=m.T0[al].(func(*base.Module,int32,int32)int32)(m,66,ak)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am<0{b=p
goto b
}
T: *_i32(a,uint32(l1)+28)=0
goto G
S:Y= *_i32(a,uint32(l1)+24)
Z= *_i32(a,uint32(l1)+16)
aa=m.T0[Z].(func(*base.Module,int32,int32)int32)(m,15,Y)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if 0<=aa{goto T
}
goto c
E:as=int32(*_u8(a,uint32(l1)+29))
if as<<8!=1280{goto U
}
V:ax= *_i32(a,uint32(l1)+24)
ay= *_i32(a,uint32(l1)+16)
az=m.T0[ay].(func(*base.Module,int32,int32)int32)(m,d-128,ax)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if 0<=az{goto e
}
goto c
U:at= *_i32(a,uint32(l1)+24)
au= *_i32(a,uint32(l1)+16)
av=m.T0[au].(func(*base.Module,int32,int32)int32)(m,14,at)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av<0{goto c
}
*_i32(a,uint32(l1)+28)=1280
goto V
w:aC= *_i32(a,uint32(l1)+24)
aD= *_i32(a,uint32(l1)+16)
aE=m.T0[aD].(func(*base.Module,int32,int32)int32)(m,15,aC)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE<0{goto c
}
*_i32(a,uint32(l1)+28)=0
goto y
A:a3= *_i32(a,uint32(l1)+24)
a4= *_i32(a,uint32(l1)+16)
a5=m.T0[a4].(func(*base.Module,int32,int32)int32)(m,15,a3)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5<0{goto c
}
*_i32(a,uint32(l1)+28)=0
goto C
}
func Fn4718(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,H,I,q,r,k,J,K,L,N,O,P,Q,R,S,T int32
var s,t,U,V,u,W,X,b,v,w,Y,Z,aa,x,ab,l int32
var n,e,f,y,ac,ad,ae,af,ag,ah,ai,aj,z,ak,al,am int32
var an,ao,ap,aq,ar,as,at,au,av,aw,ax,o,p,g,h,A int32
var ay,az,aA,aB,aC,aD,aE,aF,B,aG,aH,aI,aJ,aK,aL,aM int32
var aN,aO,aP,aQ,aR,aS,C,i,j,D,aT,aU,aV,aW,aX,aY int32
var aZ,a0,E,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,F int32
var bd,be,d,c,bf int32
_,_,_,_,_,_,_=N,ae,aq,aA,aM,aV,a7
G=m.G0
H=m.G4
if G-H<65536{goto h
}
I=m.G0
m.G0=I-32
q= *_i32(a,uint32(l1)+28)
if q!=0{goto i
}
if l0==43{goto j
}
v= *_i32(a,uint32(l1)+24)
w= *_i32(a,uint32(l1)+16)
if 127<uint32(l0){goto k
}
Y=m.T0[w].(func(*base.Module,int32,int32)int32)(m,l0,v)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if 0<=Y{goto a
}
c= -1
c:bf=m.G0
m.G0=bf+32
return c
h:base.Wasm_trap_unreachable()
for{}
d:c=d
goto c
a:d=0
goto d
k:F= -1
bd=m.T0[w].(func(*base.Module,int32,int32)int32)(m,F,v)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
if bd<0{d=F
goto d
}
goto a
l: *_i32(a,uint32(l1)+28)=2
C= *_i32(a,uint32(l1)+32)
i=C&268369920
j=C&65535|b
D=j& -1024
if D!=56320{goto m
}
if i!=0{goto n
}
E= -1
a1= *_i32(a,uint32(l1)+24)
a2= *_i32(a,uint32(l1)+16)
a3=m.T0[a2].(func(*base.Module,int32,int32)int32)(m,E,a1)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if a3<0{d=E
goto d
}
*_i32(a,uint32(l1)+32)=0
goto a
o: *_i32(a,uint32(l1)+28)=9
aS= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=aS|b<<6
goto a
p: *_i32(a,uint32(l1)+28)=8
o= *_i32(a,uint32(l1)+32)
p=o&65535|int32(uint32(b)>>4)
g=o&268369920
h=b<<12&61440
A=o&64512
if A!=56320{goto q
}
if g!=0{goto r
}
B= -1
aG= *_i32(a,uint32(l1)+24)
aH= *_i32(a,uint32(l1)+16)
aI=m.T0[aH].(func(*base.Module,int32,int32)int32)(m,B,aG)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
if aI<0{d=B
goto d
}
*_i32(a,uint32(l1)+32)=h
goto a
s: *_i32(a,uint32(l1)+28)=7
ax= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=ax|b<<2
goto a
t: *_i32(a,uint32(l1)+28)=6
aw= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=aw|b<<8
goto a
u: *_i32(a,uint32(l1)+28)=5
l= *_i32(a,uint32(l1)+32)
n=l&65535|int32(uint32(b)>>2)
e=l&268369920
f=b<<14&49152
y=l&64512
if y!=56320{goto v
}
if e!=0{goto w
}
z= -1
ak= *_i32(a,uint32(l1)+24)
al= *_i32(a,uint32(l1)+16)
am=m.T0[al].(func(*base.Module,int32,int32)int32)(m,z,ak)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if am<0{d=z
goto d
}
*_i32(a,uint32(l1)+32)=f
goto a
x:x=4
*_i32(a,uint32(l1)+28)=x
ab= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=ab|b<<(uint(x)%32)
goto a
y: *_i32(a,uint32(l1)+28)=3
aa= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=aa|b<<10
goto a
i:r=255
k=l0&r
if uint32((l0-65)&r)<=25{goto z
}
if uint32((l0-97)&255)<=25{goto A
}
if uint32((l0-48)&255)<=9{goto B
}
switch l0&255-43{case 0:b=62
goto e
default:case 4:goto C
}
J= *_i32(a,uint32(l1)+32)
if J!=0{goto D
}
E:if l0==45{goto F
}
s= *_i32(a,uint32(l1)+24)
t= *_i32(a,uint32(l1)+16)
if uint32(l0)<=127{goto G
}
u= -1
W=m.T0[t].(func(*base.Module,int32,int32)int32)(m,u,s)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if W<0{d=u
goto d
}
f: *_i64(a,uint32(l1)+28)=0
goto a
e:switch q-3{case 0:goto x
case 1:goto u
case 2:goto t
case 3:goto s
case 4:goto p
case 5:goto o
case 6:goto l
default:goto y
}
z:b=k-65
goto e
A:b=k-71
goto e
B:b=k+4
goto e
C:b=63
goto e
D:K= *_i32(a,uint32(l1)+24)
L= *_i32(a,uint32(l1)+16)
N=m.T0[L].(func(*base.Module,int32,int32)int32)(m,-1,K)
a=m.M
O=m.ExcPending
if O==0{goto E
}
b:return 0
F:P= *_i32(a,uint32(l1)+28)
if P!=1{goto f
}
Q= *_i32(a,uint32(l1)+24)
R= *_i32(a,uint32(l1)+16)
S=m.T0[R].(func(*base.Module,int32,int32)int32)(m,43,Q)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if 0<=S{goto f
}
c= -1
goto c
G:U=m.T0[t].(func(*base.Module,int32,int32)int32)(m,l0,s)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if 0<=U{goto f
}
c= -1
goto c
j: *_i32(a,uint32(l1)+28)=1
goto a
H:if e!=0{goto I
}
J: *_i32(a,uint32(l1)+32)=f
as= *_i32(a,uint32(l1)+24)
at= *_i32(a,uint32(l1)+16)
au=m.T0[at].(func(*base.Module,int32,int32)int32)(m,n,as)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
if 0<=au{goto a
}
c= -1
goto c
v:if y!=55296{goto H
}
if e!=0{goto K
}
L: *_i32(a,uint32(l1)+32)=n<<16&67043328|f+4194304
goto a
K:ac= *_i32(a,uint32(l1)+24)
ad= *_i32(a,uint32(l1)+16)
ae=m.T0[ad].(func(*base.Module,int32,int32)int32)(m,-1,ac)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
goto L
w: *_i32(a,uint32(l1)+32)=f
ag= *_i32(a,uint32(l1)+24)
ah= *_i32(a,uint32(l1)+16)
ai=m.T0[ah].(func(*base.Module,int32,int32)int32)(m,n&1023|int32(uint32(e)>>6),ag)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if 0<=ai{goto a
}
c= -1
goto c
I:ao= *_i32(a,uint32(l1)+24)
ap= *_i32(a,uint32(l1)+16)
aq=m.T0[ap].(func(*base.Module,int32,int32)int32)(m,-1,ao)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
goto J
M:if g!=0{goto N
}
O: *_i32(a,uint32(l1)+32)=h
aO= *_i32(a,uint32(l1)+24)
aP= *_i32(a,uint32(l1)+16)
aQ=m.T0[aP].(func(*base.Module,int32,int32)int32)(m,p,aO)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
if 0<=aQ{goto a
}
c= -1
goto c
q:if A!=55296{goto M
}
if g!=0{goto P
}
Q: *_i32(a,uint32(l1)+32)=p<<16&67043328|h+4194304
goto a
P:ay= *_i32(a,uint32(l1)+24)
az= *_i32(a,uint32(l1)+16)
aA=m.T0[az].(func(*base.Module,int32,int32)int32)(m,-1,ay)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
goto Q
r: *_i32(a,uint32(l1)+32)=h
aC= *_i32(a,uint32(l1)+24)
aD= *_i32(a,uint32(l1)+16)
aE=m.T0[aD].(func(*base.Module,int32,int32)int32)(m,p&1023|int32(uint32(g)>>6),aC)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
if 0<=aE{goto a
}
c= -1
goto c
N:aK= *_i32(a,uint32(l1)+24)
aL= *_i32(a,uint32(l1)+16)
aM=m.T0[aL].(func(*base.Module,int32,int32)int32)(m,-1,aK)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
goto O
R:if i!=0{goto S
}
g: *_i32(a,uint32(l1)+32)=0
a9= *_i32(a,uint32(l1)+24)
ba= *_i32(a,uint32(l1)+16)
bb=m.T0[ba].(func(*base.Module,int32,int32)int32)(m,j,a9)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
if 0<=bb{goto a
}
c= -1
goto c
m:if D!=55296{goto R
}
if i!=0{goto T
}
U: *_i32(a,uint32(l1)+32)=j<<16&67043328+4194304
goto a
T:aT= *_i32(a,uint32(l1)+24)
aU= *_i32(a,uint32(l1)+16)
aV=m.T0[aU].(func(*base.Module,int32,int32)int32)(m,-1,aT)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
goto U
n: *_i32(a,uint32(l1)+32)=0
aX= *_i32(a,uint32(l1)+24)
aY= *_i32(a,uint32(l1)+16)
aZ=m.T0[aY].(func(*base.Module,int32,int32)int32)(m,j&1023|int32(uint32(i)>>6),aX)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
if 0<=aZ{goto a
}
c= -1
goto c
S:a5= *_i32(a,uint32(l1)+24)
a6= *_i32(a,uint32(l1)+16)
a7=m.T0[a6].(func(*base.Module,int32,int32)int32)(m,-1,a5)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
goto g
goto g
}
func Fn4735(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var x,y,aw,ax,ay,az,aA,aB,P,bs,bt,aC,aD,aE,aF,t int32
var C,e,f,d,b,c,bu,aG,aH,bv,Q,R,S,T,aI,U int32
var aJ,V,W,X,aK,Y,Z,aL,aa,aM,ab,ac,ad,aN,ae,af int32
var aO,ag,aP,ah,ai,aj,ak,g,h,i,j,k,l,bw,D,z int32
var n,E,F,G,al,aQ,aR,aS,aT,aU,aV,am,bx,by,aW,aX int32
var H,aY,bz,bA,I,J,A,aZ,an,K,ao,a0,a1,a2,a3,a4 int32
var a5,ap,bB,bC,a6,a7,B,a8,a9,ba,bD,bE,bF,aq,L,u int32
var ar,bb,bc,bd,be,bf,bg,as,bG,bH,bh,bi,v,bj,at,au int32
var bI,bJ,bK,bL,bM,N,O,bk,bl,bm,bn,bo,bp,av,bN,bO int32
var bq,br,w,o,p,q,r,s int32
x= *_i32(a,uint32(l2)+4)
y= *_i32(a,uint32(l2))
if uint32(x-y)<uint32(l1){goto k
}
if l1==0{r=y
s=x
goto b
}
aE=y
aF=x
l:t=l0
C=l1
e=aE
f=aF
m:d=t+4
b=C-1
c= *_i32(a,uint32(t))
if uint32(c)<=1114111{goto n
}
*_i32(a,uint32(l2)+4)=f
*_i32(a,uint32(l2))=e
Fn4757(m,c,3528,l2)
a=m.M
bM=m.ExcPending
if bM!=0{goto c
}
N= *_i32(a,uint32(l2)+4)
O= *_i32(a,uint32(l2))
if uint32(b)<=uint32(N-O){w=d
o=b
p=O
q=N
goto d
}
bk= *_i32(a,uint32(l2)+24)
bl=1
bm=N-bk-20
bn=int32(uint32(bm)>>(uint(bl)%32))
if uint32(b)<uint32(bn){goto o
}
bo=b
p:bp=bo+bm
av=Fn11479(m,bk,bl,bp,21)
a=m.M
bN=m.ExcPending
if bN!=0{goto c
}
if av==0{r=O
s=N
goto b
}
bO= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=av
bq=20
br=av+bq
w=d
o=b
p=br+(O-bO)-bq
q=bp+br
d:if o!=0{t=w
C=o
e=p
f=q
goto m
}
r=p
s=q
b: *_i32(a,uint32(l2)+4)=s
*_i32(a,uint32(l2))=r
return
k:aw= *_i32(a,uint32(l2)+24)
ax=1
ay=x-aw-20
az=int32(uint32(ay)>>(uint(ax)%32))
if uint32(l1)<uint32(az){goto q
}
aA=l1
r:aB=aA+ay
P=Fn11479(m,aw,ax,aB,21)
a=m.M
bs=m.ExcPending
if bs!=0{goto c
}
if P==0{r=y
s=x
goto b
}
bt= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=P
aC=20
aD=P+aC
aE=aD+(y-bt)-aC
aF=aB+aD
goto l
q:aA=az
goto r
c:return
n:if c!=35{goto s
}
aH=35
if b==0{goto t
}
bv= *_i32(a,uint32(t)+4)
if bv!=8419{E=d
F=b
G=aH
goto e
}
h=t+8
i=C-2
j= -10578
k=23248514
l=10596
a:bw=int32(*_u16(a,uint32(k)+4))
D=h
z=i
n=bw+(j+l)
u:if 127<uint32(n){goto v
}
E=D
F=z
G=n
e: *_u8(a,uint32(e))=uint8(G)
w=E
o=F
p=e+1
q=f
goto d
f:ar=L+4
if uint32(f-e)<uint32(ar){goto w
}
v=e
bj=f
x:at=63
au=128
bI=u&at|au
*_u8(a,uint32(v)+3)=uint8(bI)
bJ=int32(uint32(u)>>6)&at|au
*_u8(a,uint32(v)+2)=uint8(bJ)
bK=int32(uint32(u)>>12)&at|au
*_u8(a,uint32(v)+1)=uint8(bK)
bL=int32(uint32(u)>>18)&7|240
*_u8(a,uint32(v))=uint8(bL)
w=aq
o=L
p=v+4
q=bj
goto d
h:ao=an+3
if uint32(f-e)<uint32(ao){goto y
}
B=e
a8=f
z:a9=63
ba=128
bD=K&a9|ba
*_u8(a,uint32(B)+2)=uint8(bD)
bE=int32(uint32(K)>>12)|224
*_u8(a,uint32(B))=uint8(bE)
bF=int32(uint32(K)>>6)&a9|ba
*_u8(a,uint32(B)+1)=uint8(bF)
w=aZ
o=an
p=B+3
q=a8
goto d
g:if 65535<uint32(A){aq=I
L=J
u=A
goto f
}
aZ=I
an=J
K=A
goto h
v:if 2047<uint32(n){I=D
J=z
A=n
goto g
}
al=z+2
if uint32(f-e)<uint32(al){goto A
}
H=e
aY=f
B:bz=n&63|128
*_u8(a,uint32(H)+1)=uint8(bz)
bA=int32(uint32(n)>>6)|192
*_u8(a,uint32(H))=uint8(bA)
w=D
o=z
p=H+2
q=aY
goto d
i:Q= -10578
R=23248514
switch c-169{case 0:h=d
i=b
j=Q
k=R
l=10677
goto a
default:case 5:goto C
}
if uint32(c-8252)<=4701{goto D
}
if uint32(c-127359)<=1340{goto E
}
if 1542<uint32(c-1042477){D=d
z=b
n=c
goto u
}
aN=c-983040
ae=36
af=0
F:aO=ae+af
ag=int32(uint32(aO)>>1)
aP=int32(*_u16(a,uint32(aO&-2)+uint32(_consts[10])))
if aN<aP{goto G
}
if uint32(aN)<=uint32(aP){aj=ag
goto H
}
ah=ae
ai=ag+1
I:if ai<=ah{ae=ah
af=ai
goto F
}
aj= -1
H:if aj<0{aq=d
L=b
u=c
goto f
}
ak=aj<<1+23249568
j:g=int32(*_u16(a,uint32(ak)))
if uint32(g)<10434{I=d
J=b
A=c
goto g
}
if uint32(g)<10544{goto J
}
if uint32(g)<10549{goto K
}
if uint32(g)<10578{goto L
}
if 10715<uint32(g){I=d
J=b
A=c
goto g
}
h=d
i=b
j=Q
k=R
l=g
goto a
s:if b==0{goto i
}
if 10<=uint32(c-48){goto i
}
bu= *_i32(a,uint32(d))
if bu!=8419{E=d
F=b
G=c
goto e
}
if c==48{goto M
}
aG=c+10549
N:h=t+8
i=C-2
j= -10578
k=23248514
l=aG
goto a
M:aG=10607
goto N
t:E=d
F=0
G=aH
goto e
C:h=d
i=b
j=Q
k=R
l=10682
goto a
D:S=62
T=0
O:aI=S+T
U=int32(uint32(aI)>>1)
aJ=int32(*_u16(a,uint32(aI&-2)+uint32(_consts[11])))
if c<aJ{goto P
}
if uint32(c)<=uint32(aJ){X=U
goto Q
}
V=S
W=U+1
R:if W<=V{S=V
T=W
goto O
}
X= -1
Q:if X<0{aZ=d
an=b
K=c
goto h
}
ak=X<<1+23248656
goto j
P:V=U-1
W=T
goto R
E:aK=c-65536
Y=168
Z=0
S:aL=Y+Z
aa=int32(uint32(aL)>>1)
aM=int32(*_u16(a,uint32(aL&-2)+uint32(_consts[12])))
if aK<aM{goto T
}
if uint32(aK)<=uint32(aM){ad=aa
goto U
}
ab=Y
ac=aa+1
V:if ac<=ab{Y=ab
Z=ac
goto S
}
ad= -1
U:if ad<0{aq=d
L=b
u=c
goto f
}
ak=ad<<1+23249136
goto j
T:ab=aa-1
ac=Z
goto V
G:ah=ag-1
ai=af
goto I
J:h=d
i=b
j= -10434
k=23248496
l=g
goto a
K:h=d
i=b
j= -10544
k=23248502
l=g
goto a
L:h=d
i=b
j= -10549
k=23248508
l=g
goto a
A:aQ= *_i32(a,uint32(l2)+24)
aR=1
aS=f-aQ-20
aT=int32(uint32(aS)>>(uint(aR)%32))
if uint32(al)<uint32(aT){goto W
}
aU=al
X:aV=aU+aS
am=Fn11479(m,aQ,aR,aV,21)
a=m.M
bx=m.ExcPending
if bx!=0{goto c
}
if am==0{r=e
s=f
goto b
}
by= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=am
aW=20
aX=am+aW
H=aX+(e-by)-aW
aY=aX+aV
goto B
W:aU=aT
goto X
y:a0= *_i32(a,uint32(l2)+24)
a1=1
a2=f-a0-20
a3=int32(uint32(a2)>>(uint(a1)%32))
if uint32(ao)<uint32(a3){goto Y
}
a4=ao
Z:a5=a4+a2
ap=Fn11479(m,a0,a1,a5,21)
a=m.M
bB=m.ExcPending
if bB!=0{goto c
}
if ap==0{r=e
s=f
goto b
}
bC= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ap
a6=20
a7=ap+a6
B=a7+(e-bC)-a6
a8=a7+a5
goto z
Y:a4=a3
goto Z
w:bb= *_i32(a,uint32(l2)+24)
bc=1
bd=f-bb-20
be=int32(uint32(bd)>>(uint(bc)%32))
if uint32(ar)<uint32(be){goto aa
}
bf=ar
ab:bg=bf+bd
as=Fn11479(m,bb,bc,bg,21)
a=m.M
bG=m.ExcPending
if bG!=0{goto c
}
if as==0{r=e
s=f
goto b
}
bH= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=as
bh=20
bi=as+bh
v=bi+(e-bH)-bh
bj=bi+bg
goto x
aa:bf=be
goto ab
o:bo=bn
goto p
}
func Fn4806(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,aT,b,l,aU,t,aV,aW,I,J,aX,aY,u,aZ,a0,K int32
var L,a1,n,v,w,N,a2,a3,a4,O,P,Q,R,S,T,U int32
var a5,o,x,a6,a7,V,W,a8,p,y,z,a9,X,ba,bb,Y int32
var Z,aa,ab,d,h,i,A,f,ac,ad,bc,j,ae,af,ag,q int32
var ah,ai,bd,k,be,bf,B,bg,bh,aj,bi,bj,r,C,ak,bk int32
var al,am,D,an,ao,ap,aq,bl,bm,bn,ar,bo,bp,bq,br,as int32
var at,bs,c,bt,au,bu,av,aw,bv,ax,bw,ay,E,bx,by,bz int32
var bA,bB,bC,az,aA,aB,bD,bE,bF,bG,F,aC,aD,bH,aE,bI int32
var aF,G,aG,bJ,H,aH,aI,aJ,aK,aL,aM,aN,aO,aP,bK int32
var bL,bM,bN,aQ,bO,s,g,aR,bP,bQ,bR int64
var aS float64
e=0
aT=m.G0
b=aT-32
m.G0=b
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=e
l= *_i32(a,uint32(l0)+28)
if l2!=0{goto t
}
if uint32(l-5)<=4294967293{goto u
}
u=l0- -64
aZ=int32(*_u8(a,uint32(l0)+72))
if aZ==6{goto v
}
K=2
L=Fn11520(m,u,K)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if L!=0{n=L
goto j
}
O=u
P=K
Q=4
w:R=O
S=P
T=Q
U=9
x:Fn11503(m,U,S,0,T,R)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
b:m.G0=b+32
return
k:Fn11503(m,aP,aO,0,aN,aM)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto b
l:aM=aJ
aN=aL
aO=aK
aP=9
goto k
m:aJ=aH
aK=aI
aL=4
goto l
d:A= *_i32(a,uint32(l0)+16)
f=A-16
ac= *_i32(a,uint32(f))
if ac==0{goto y
}
if ac!=0{}
j=A-8
*_i64(a,uint32(j))=0
ae= *_i32(a,uint32(d)+16)
if ae==0{goto e
}
af=250
ag= *_i32(a,uint32(f))
q=b+28
if ag==0{goto z
}
if q!=0{goto A
}
B:ai= *_i32(a,uint32(ag)+544)
if ai==0{goto C
}
bd=Fn1794(m,ai)
a=m.M
k=bd
g:be= *_i32(a,uint32(b)+28)
if be!=0{B=af
goto n
}
if k==0{B=af
goto n
}
bf=Fn37997(m,k)
a=m.M
B=250-bf
n:if uint32(B)<uint32(ae){goto e
}
bg= *_i32(a,uint32(f))
bM=Fn36448(m,bg,18)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bM==0{goto D
}
bl= *_i32(a,uint32(d)+16)
bm=Fn37982(m,d+20,10,bl)
a=m.M
if bm==0{goto f
}
e: *_i32(a,uint32(j))=33
*_i32(a,uint32(l1)+8)=2
goto b
o:bL= *_i64(a,uint32(Y))
*_i64(a,uint32(b)+16)=bL
d=Z
h=aa
i=ab
goto d
p:x=l0+80
a6=int32(*_u8(a,uint32(l0)+88))
if a6==6{goto E
}
V=3
W=Fn11520(m,x,V)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if W==0{aH=x
aI=V
goto m
}
p=W
F:y=l0+96
if l==4{d=p
h=o
i=y
goto d
}
z=l0+112
a9=int32(*_u8(a,uint32(l0)+120))
if a9==4{Y=z
Z=p
aa=o
ab=y
goto o
}
X=5
ba=Fn11526(m,z,b+16,X)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba!=0{d=p
h=o
i=y
goto d
}
aJ=z
aK=X
aL=0
goto l
t:if uint32(l-6)<=4294967293{goto G
}
t=l0- -64
aV=int32(*_u8(a,uint32(l0)+72))
if aV==6{goto H
}
I=2
J=Fn11520(m,t,I)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if J!=0{o=J
goto p
}
aH=t
aI=I
goto m
G:Fn11502(m,4,5)
a=m.M
aU=m.ExcPending
if aU==0{aM=e
aN=0
aO=e
aP=1
goto k
}
a:return
H:aW= *_i32(a,uint32(t))
o=aW
goto p
u:Fn11502(m,3,4)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
R=e
S=e
T=e
U=1
goto x
j:v=l0+80
if l==3{d=n
h=e
i=v
goto d
}
w=l0+96
N=4
a2=int32(*_u8(a,uint32(l0)+104))
if a2==N{Y=w
Z=n
aa=e
ab=v
goto o
}
a3=Fn11526(m,w,b+16,4)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!=0{d=n
h=e
i=v
goto d
}
O=w
P=N
Q=e
goto w
v:a0= *_i32(a,uint32(u))
n=a0
goto j
E:a7= *_i32(a,uint32(x))
p=a7
goto F
y:ad=0
Fn13876(m,ad,9058008,ad)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
f:aQ=0
bn=int32(*_u8(a,uint32(l0)+56))
switch bn-4{case 0:goto I
case 1:goto J
case 2:goto K
default:g=aQ
}
c:c=Fn4807(m,f,i,b+12)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if c==0{goto L
}
au= *_i32(a,uint32(f))
if au==0{goto M
}
bu= *_i32(a,uint32(au)+104)
av=bu
N:aR= *_i64(a,uint32(av)+48)
if aR==0{goto q
}
bP=int64(*_u32(a,uint32(c)+16))
if bP<=aR{goto q
}
*_i32(a,uint32(j))=37
aw= *_i32(a,uint32(c)+4)
if aw&64!=0{goto h
}
bv= *_i32(a,uint32(c))
ax=bv-1
*_i32(a,uint32(c))=ax
if ax!=0{goto h
}
if aw&128!=0{goto O
}
Fn11415(m,c)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
goto b
P:k=ah
goto g
z:ah=0
if q==ah{goto P
}
*_i32(a,uint32(q))=38
k=0
goto g
A: *_i32(a,uint32(q))=0
goto B
C:k=0
goto g
D:aj=d+20
bi= *_i32(a,uint32(f))
bN=Fn36448(m,bi,13)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
r= *_i32(a,uint32(d)+16)
if bN!=0{goto Q
}
if r==0{goto f
}
D=aj
an=r
R:ao=int32(*_i8(a,uint32(D)))
if ao==32{goto e
}
if 4294967291<=uint32(ao-14){goto e
}
ap=1
aq=an-ap
if aq!=0{D=D+ap
an=aq
goto R
}
goto f
S:C=aj
ak=r
T:bk=int32(*_i8(a,uint32(C)))
if 94<=uint32(bk-33){goto e
}
al=1
am=ak-al
if am!=0{C=C+al
ak=am
goto T
}
goto f
Q:if r==0{goto f
}
goto S
K:ar=0
*(*int32)(unsafe.Add(a,_consts[2]))=ar
bo= *_i32(a,uint32(l0)+48)
s=Fn37978(m,bo+20,b+28,ar)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(b)+28)
br=int32(*_u8(a,uint32(bq)))
if br!=0{goto r
}
as= *(*int32)(unsafe.Add(a,_consts[2]))
if base.B2i32(as==68)&base.B2i32(s== -1)!=0{goto r
}
if as==0{g=s
goto c
}
if s!=0{g=s
goto c
}
r:at=0
Fn10898(m,at,1,8763687,at)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
g=0
goto c
J:aS= *_f64(a,uint32(l0)+48)
if base.F64_lt(aS,float64(0))!=0{g=aQ
goto c
}
g=base.I64_trunc_sat_f64_u(aS)
goto c
I:bO= *_i64(a,uint32(l0)+48)
g=bO
goto c
L: *_i32(a,uint32(j))= -1001
*_i32(a,uint32(l1)+8)=2
goto b
q:ay= *_i32(a,uint32(f))
if l2!=0{goto U
}
az=20
aA=d+az
aB= *_i32(a,uint32(d)+16)
bD= *_i32(a,uint32(c)+16)
bR= *_i64(a,uint32(b)+16)
bE= *_i32(a,uint32(b)+12)
bF=Fn36552(m,ay,aA,aB,aA,aB,c+az,bD,bR,bE,g,5)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
F=bF
V:aC=A-4
aD= *_i32(a,uint32(c)+4)
if aD&64!=0{goto i
}
bH= *_i32(a,uint32(c))
aE=bH-1
*_i32(a,uint32(c))=aE
if aE!=0{goto i
}
if aD&128!=0{goto W
}
Fn11415(m,c)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
i: *_i32(a,uint32(aC))=0
*_i32(a,uint32(j))=F
switch F{case 0,15,21,22,24,32:goto X
default:}
aF= *_i32(a,uint32(f))
G=0
if aF==G{H=G
goto s
}
aG= *_i32(a,uint32(aF)+540)
if aG==0{H=G
goto s
}
bJ= *_i32(a,uint32(aG)+24)
H=bJ
s: *_i32(a,uint32(aC))=H
*_i32(a,uint32(l1)+8)=2
goto b
M:av=0
goto N
O:Fn38023(m,c)
a=m.M
goto h
U:E=20
bx= *_i32(a,uint32(h)+16)
by= *_i32(a,uint32(d)+16)
bz= *_i32(a,uint32(c)+16)
bQ= *_i64(a,uint32(b)+16)
bA= *_i32(a,uint32(b)+12)
bB=Fn36552(m,ay,h+E,bx,d+E,by,c+E,bz,bQ,bA,g,5)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
F=bB
goto V
W:Fn38023(m,c)
a=m.M
goto i
X: *_i32(a,uint32(l1)+8)=3
goto b
}
func Fn5859(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,ae,af,ag,b,D,d,e,c,E,u,ah,ai,aj,l,v int32
var w,s,ak,F,t,G,H,x,I,J,al,n,y,am,an,h int32
var ao,ap,i,aq,j,ar,as,at,au,av,o,K,aw,L,ax,ay int32
var k,N,az,O,aA,aB,aC,P,Q,aD,aE,R,aF,aG,aH,aI int32
var aJ,aK,aL,aM,aN,aO,g,aP,aQ,S,T,f,p,z,U,aR int32
var V,aS,W,A,X,aT,Y,aU,aV,aW,Z,aa,B,ab,ac,aX int32
var C,aY,aZ,a0,a1,ad int32
var q,a2,a3,a4,a5,a6,a7 int64
_,_,_=aK,aN,aP
r=0
ae=m.G0
af=m.G4
if ae-af<65536{goto j
}
ag=m.G0
b=ag-240
m.G0=b
D= -1
d=r
e=r
c=r
E=r
k:if D==1{goto l
}
if l0!=0{goto m
}
n: *_i32(a,uint32(b)+228)=c
*_i32(a,uint32(b)+232)=d
*_i32(a,uint32(b)+236)=e
ah= *(*int32)(unsafe.Add(a,_consts[13]))
ai=m.T0[ah].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ad=ai
o:m.G0=b+240
return ad
j:base.Wasm_trap_unreachable()
for{}
p:base.Wasm_trap_unreachable()
for{}
q:goto p
a:aW=int32(m.ExcTag)
a7=int64(m.ExcVals[0])
m.ExcPending=0
if aW==0{goto r
}
m.ExcPending=1
s:return 0
g:U=0
if z==U{goto t
}
W=U
A=c
u: *(*int32)(unsafe.Add(a,_consts[14]))=p
if f==0{goto c
}
X= *_i32(a,uint32(f)+4)
if X&64!=0{goto c
}
aT= *_i32(a,uint32(f))
Y=aT-1
*_i32(a,uint32(f))=Y
if Y!=0{goto c
}
if X&128!=0{goto v
}
*_i32(a,uint32(b)+232)=p
*_i32(a,uint32(b)+228)=A
*_i32(a,uint32(b)+236)=f
Fn11415(m,f)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
c:if z==0{ad=W
goto o
}
*_i32(a,uint32(b)+232)=p
*_i32(a,uint32(b)+228)=A
*_i32(a,uint32(b)+236)=f
Fn13860(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto q
l:f=e
p=d
z=E
goto g
w: *_i32(a,uint32(b)+228)=c
*_i32(a,uint32(b)+232)=d
*_i32(a,uint32(b)+236)=e
l=u+20
v= *_i32(a,uint32(u)+16)
w=0
if v==w{t=w
goto h
}
s=v
x:ak=int32(*_u8(a,uint32(s+(l-1))))
if 47!=ak{goto y
}
t=l+s-1
h:if t!=0{goto z
}
G=l
A:H=G
B: *_i32(a,uint32(b)+232)=d
*_i32(a,uint32(b)+228)=c
*_i32(a,uint32(b)+236)=e
x=Fn38006(m,H,8683154)
a=m.M
I=0
if x==I{goto C
}
J=int32(*_u8(a,uint32(x)+5))
if J!=46{goto D
}
E: *_i32(a,uint32(b)+232)=d
*_i32(a,uint32(b)+228)=c
*_i32(a,uint32(b)+236)=e
al=Fn38006(m,l,9439340)
a=m.M
n=0
if al!=0{g=n
goto b
}
*_i32(a,uint32(b)+232)=d
*_i32(a,uint32(b)+228)=c
*_i32(a,uint32(b)+236)=e
y=0
am=Fn5825(m,l,v,y,y,b+224,y)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{g=n
goto b
}
h= *_i32(a,uint32(b)+224)
ao=int32(*_u8(a,uint32(h)+268))
if ao&96!=0{goto F
}
aE=int32(*_u8(a,uint32(h)+210))
if aE&240==0{g=n
goto b
}
R=0
*_i32(a,uint32(l0)+16)=R
*_i32(a,uint32(l0)+8)=4419
*_i32(a,uint32(l0))=h
*_i32(a,uint32(l0)+12)=4420
*_i32(a,uint32(l0)+4)=R
aF=2
*_u8(a,uint32(l0)+28)=uint8(aF)
aG=int32(*_u8(a,uint32(h)+269))
if aG&1!=0{goto G
}
*_i32(a,uint32(b)+228)=c
*_i32(a,uint32(b)+232)=d
*_i32(a,uint32(b)+236)=e
aM= *_i32(a,uint32(h)+220)
aN=Fn11225(m,aM,0,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
g=n
b:aP=28089328
aQ= *(*int32)(unsafe.Add(a,_consts[14]))
*(*int32)(unsafe.Add(a,_consts[14]))=b+16
S=b+16
T=b+12
if T==0{goto H
}
*_i32(a,uint32(S)+4)=1
*_i32(a,uint32(S))=T
f=g
p=aQ
z=I
goto g
m:u= *_i32(a,uint32(l0)+20)
if u!=0{goto w
}
goto n
y:F=s-1
if F!=0{s=F
goto x
}
t=w
goto h
z:G=t+1
goto A
C:g=0
goto b
D:if J!=0{H=x+5
goto B
}
goto E
F: *_i32(a,uint32(b)+228)=c
*_i32(a,uint32(b)+232)=d
*_i32(a,uint32(b)+236)=e
ap= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+4)=8693447
*_i32(a,uint32(b))=ap
i=Fn13852(m,4096,8609651,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(b)+232)=d
*_i32(a,uint32(b)+228)=c
*_i32(a,uint32(b)+236)=e
j=b+184
q=0
*_i64(a,uint32(j)+32)=q
*_i64(a,uint32(j)+24)=q
*_i64(a,uint32(j)+16)=q
*_i64(a,uint32(j)+8)=q
*_i64(a,uint32(j))=q
ar=int32(*_u8(a,uint32(i)+4))
if ar&64==0{goto I
}
J: *_i32(a,uint32(j)+20)=i
*_i32(a,uint32(b)+228)=c
*_i32(a,uint32(b)+232)=d
*_i32(a,uint32(b)+236)=e
at= *(*int32)(unsafe.Add(a,_consts[15]))
au=m.T0[at].(func(*base.Module,int32)int32)(m,b+184)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{g=i
goto b
}
o= *_i32(a,uint32(b)+204)
K= *_i32(a,uint32(o)+4)
if K&64!=0{goto e
}
aw= *_i32(a,uint32(o))
L=aw-1
*_i32(a,uint32(o))=L
if L!=0{goto e
}
if K&128!=0{goto K
}
*_i32(a,uint32(b)+232)=d
*_i32(a,uint32(b)+228)=c
*_i32(a,uint32(b)+236)=e
Fn11415(m,o)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
e:ay= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+204)=ay
k= *_i32(a,uint32(b)+208)
if k==0{goto d
}
N= *_i32(a,uint32(k)+4)
if N&64!=0{goto d
}
az= *_i32(a,uint32(k))
O=az-1
*_i32(a,uint32(k))=O
if O!=0{goto d
}
if N&128!=0{goto L
}
*_i32(a,uint32(b)+232)=d
*_i32(a,uint32(b)+228)=c
*_i32(a,uint32(b)+236)=e
Fn11415(m,k)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
d:aB= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+208)=aB
aC=int32(*_u8(a,uint32(l0)+28))
if aC!=2{goto f
}
P= *_i32(a,uint32(l0)+16)
if P==0{goto f
}
Q= *_i32(a,uint32(l0))
if Q==0{goto f
}
*_i32(a,uint32(b)+232)=d
*_i32(a,uint32(b)+228)=c
*_i32(a,uint32(b)+236)=e
m.T0[P].(func(*base.Module,int32))(m,Q)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
f:a2= *_i64(a,uint32(b)+216)
*_i64(a,uint32(l0)+32)=a2
a3= *_i64(a,uint32(b)+208)
*_i64(a,uint32(l0)+24)=a3
a4= *_i64(a,uint32(b)+200)
*_i64(a,uint32(l0)+16)=a4
a5= *_i64(a,uint32(b)+192)
*_i64(a,uint32(l0)+8)=a5
a6= *_i64(a,uint32(b)+184)
*_i64(a,uint32(l0))=a6
g=i
goto b
I:as= *_i32(a,uint32(i))
*_i32(a,uint32(i))=as+1
goto J
K:Fn38023(m,o)
a=m.M
goto e
L:Fn38023(m,k)
a=m.M
goto d
G: *_i32(a,uint32(b)+228)=c
*_i32(a,uint32(b)+232)=d
*_i32(a,uint32(b)+236)=e
aH= *(*int32)(unsafe.Add(a,_consts[16]))
aI= *_i32(a,uint32(h)+264)
aJ= *_i32(a,uint32(aH+aI*12))
aK=Fn11225(m,aJ,0,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
g=n
goto b
H:base.Wasm_trap_unreachable()
for{}
t: *(*int32)(unsafe.Add(a,_consts[17]))=0
*_i32(a,uint32(b)+228)=c
*_i32(a,uint32(b)+232)=p
*_i32(a,uint32(b)+236)=f
aR= *(*int32)(unsafe.Add(a,_consts[13]))
V=m.T0[aR].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
W=V
A=V
goto u
v:Fn38023(m,f)
a=m.M
goto c
r:Z=int32(a7)
m.G0=b
aa= *_i32(a,uint32(Z+4))
B= *_i32(a,uint32(Z))
ab=b+12
ac= *_i32(a,uint32(B)+4)
if ac==0{goto i
}
if ab==0{goto i
}
aX= *_i32(a,uint32(B))
if aX==ab{goto M
}
C=0
N:if C!=0{goto O
}
Fn14365(m,B,aa)
a=m.M
a1=m.ExcPending
if a1!=0{goto s
}
base.Wasm_trap_unreachable()
for{}
i:base.Wasm_trap_unreachable()
for{}
M:C=ac
goto N
O:aY= *_i32(a,uint32(b)+236)
aZ= *_i32(a,uint32(b)+232)
a0= *_i32(a,uint32(b)+228)
D=C
d=aZ
e=aY
c=a0
E=aa
goto k
}
func Fn7553(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,aW,b,c,aX,aY,P,Q,aZ,a0,R,a1,S,a2,T,U int32
var i,a3,V,w,j,d,k,a4,f,W,a5,a6,X,x,a7,Y int32
var Z,a8,a9,ba,bb,aa,ab,y,l,bc,bd,be,ac,bf,ad,ae int32
var af,bg,bh,bi,bj,bk,bl,ag,bm,ah,ai,bn,z,bo,A,bp int32
var bq,aj,B,br,C,ak,D,n,bs,bt,bu,al,bv,am,an,ao int32
var bw,ap,bx,by,aq,bz,bA,ar,e,as,bB,E,bC,bD,at,o int32
var bE,au,av,bF,bG,bH,bI,aw,ax,F,p,bJ,bK,bL,ay,bM int32
var az,aA,aB,bN,bO,bP,bQ,bR,bS,aC,bT,aD,aE,bU,G,bV int32
var H,bW,bX,aF,I,bY,J,aG,K,q,bZ,b0,b1,aH,b2,aI int32
var aJ,aK,b3,aL,b4,b5,b6,b7,aM,b8,b9,ca,cb,g,cc,cd int32
var aN,ce,cf,cg,ch,L int32
var h,ci,cj,N,r,aO,aP,s,aQ,aR,O,t,aS,aT,u,aU int64
var aV int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=a8,bd,bi,bk,bt,bx,bz,bF,bK,bP,bR,b0,b6,ca,cg
v=0
aW=m.G0
b=aW-48
m.G0=b
c= *(*int32)(unsafe.Add(a,_consts[18]))
if c==v{L=v
goto e
}
aX=int32(*_u8(a,uint32(l0)+8))
if aX==8{goto j
}
P=l0
k:h=base.I64_extend_i32_u(P)
Q=0
aZ=int32(*_u8(a,uint32(c)+8))
if aZ&4!=0{goto l
}
S= *_i32(a,uint32(c)+16)
a2= *_i32(a,uint32(c)+12)
T= *_i32(a,uint32(S+(a2|base.I32_wrap_i64(h))<<2))
if T== -1{w=Q
goto c
}
U=T
m:i=U+S
cj= *_i64(a,uint32(i)+16)
if cj!=h{goto f
}
a3= *_i32(a,uint32(i)+24)
if a3!=0{goto f
}
j=i
g:if j!=0{goto n
}
cf= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=l1
cg=Fn13303(m,cf,h,b+16)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
L=v
e:m.G0=b+48
return L
j:aY= *_i32(a,uint32(l0))
P=aY
goto k
c:j=w
goto g
l:ci=int64(*_u32(a,uint32(c)+20))
if uint64(h)<uint64(ci){goto o
}
p:j=0
goto g
o:a0= *_i32(a,uint32(c)+16)
R=a0+base.I32_wrap_i64(h)<<4
a1=int32(*_u8(a,uint32(R)+8))
if a1!=0{w=R
goto c
}
goto p
q:w=Q
goto c
f:V= *_i32(a,uint32(i)+12)
if V!= -1{U=V
goto m
}
goto q
n:d= *_i32(a,uint32(j))
k= *_i32(a,uint32(d)+44)
*_i64(a,uint32(b)+8)=0
if l1==d{goto b
}
a4= *(*int32)(unsafe.Add(a,_consts[19]))
if a4==1{goto r
}
ar=8856155
if k!=0{goto s
}
t:o=0
h:if o!=0{goto u
}
bP=27997832
bQ= *(*int32)(unsafe.Add(a,_consts[20]))
*(*int32)(unsafe.Add(a,_consts[20]))=bQ+1
bR=Fn13743(m,b+8,4,0)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
aC= *_i32(a,uint32(b)+8)
bT= *_i32(a,uint32(aC)+16)
*_i32(a,uint32(aC+bT)+20)=1717924387
aD= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aD)+16)=4
aE=b+47
O=int64(*(*int32)(unsafe.Add(a,_consts[20])))
if O<0{goto v
}
bX=0
*_u8(a,uint32(b)+47)=uint8(bX)
aF=aE
u=O
w:I=aF-1
aU=10
aV=base.I64_div_u_s(u,aU)
bY=base.I32_wrap_i64(u-aV*aU)|48
*_u8(a,uint32(I))=uint8(bY)
if 9<uint64(u){aF=I
u=aV
goto w
}
J=I
x:aG=4
K=aE-J
q=K+aG
bZ= *_i32(a,uint32(b)+12)
if uint32(bZ)<=uint32(q){goto y
}
aI=aD
aJ=aG
z:if K!=0{goto A
}
B:aK= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aK)+16)=q
b3=0
*_u8(a,uint32(aK+q)+20)=uint8(b3)
aL= *_i32(a,uint32(b)+8)
b4=Fn7534(m,d,8856155)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6=Fn15420(m,d,b4,9021539,aL+21)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
aM=aL
C:b8=Fn7534(m,l1,8856155)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca=Fn15420(m,l1,b8,8867817,aM+20)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
D:g= *_i32(a,uint32(b)+8)
if g==0{goto b
}
cc=int32(*_u8(a,uint32(g)+4))
if cc&64!=0{goto b
}
cd= *_i32(a,uint32(g))
aN=cd-1
*_i32(a,uint32(g))=aN
if aN!=0{goto b
}
Fn11415(m,g)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
b:L=base.B2i32(l1!=d)
goto e
r:if k!=0{goto E
}
F:x=0
G:if x!=0{goto H
}
bi=27997832
bj= *(*int32)(unsafe.Add(a,_consts[20]))
*(*int32)(unsafe.Add(a,_consts[20]))=bj+1
bk=Fn13743(m,b+8,4,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
ag= *_i32(a,uint32(b)+8)
bm= *_i32(a,uint32(ag)+16)
*_i32(a,uint32(ag+bm)+20)=1717924387
ah= *_i32(a,uint32(b)+8)
*_i32(a,uint32(ah)+16)=4
ai=b+47
N=int64(*(*int32)(unsafe.Add(a,_consts[20])))
if N<0{goto I
}
bq=0
*_u8(a,uint32(b)+47)=uint8(bq)
aj=ai
s=N
J:B=aj-1
aQ=10
aR=base.I64_div_u_s(s,aQ)
br=base.I32_wrap_i64(s-aR*aQ)|48
*_u8(a,uint32(B))=uint8(br)
if 9<uint64(s){aj=B
s=aR
goto J
}
C=B
K:ak=4
D=ai-C
n=D+ak
bs= *_i32(a,uint32(b)+12)
if uint32(bs)<=uint32(n){goto L
}
am=ah
an=ak
M:if D!=0{goto N
}
O:ao= *_i32(a,uint32(b)+8)
*_i32(a,uint32(ao)+16)=n
bw=0
*_u8(a,uint32(ao+n)+20)=uint8(bw)
ap= *_i32(a,uint32(b)+8)
bx=Fn15442(m,d,9021539,ap+21)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
aq=ap
P:bz=Fn15442(m,l1,8867711,aq+20)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto D
E:f=k
Q:W= *_i32(a,uint32(f)+8)
if W==0{goto i
}
a5=Fn37990(m,W,9021539)
a=m.M
if a5!=0{goto i
}
a6= *_i32(a,uint32(f)+36)
if 0|a6==0{x=f
goto G
}
i:X= *_i32(a,uint32(f)+24)
if X!=0{f=X
goto Q
}
goto F
H:a7= *_i32(a,uint32(x)+12)
Y= *_i32(a,uint32(a7)+40)
Z=1
a8=Fn13743(m,b+8,Z,0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(b)+8)
bb=35
*_u8(a,uint32(ba+20))=uint8(bb)
aa= *_i32(a,uint32(b)+8)
ab=1
*_i32(a,uint32(aa)+16)=ab
y=Fn37997(m,Y)
a=m.M
l=y+ab
bc= *_i32(a,uint32(b)+12)
if uint32(bc)<=uint32(l){goto R
}
ad=Z
ae=aa
S:if y!=0{goto T
}
U:af= *_i32(a,uint32(b)+8)
*_i32(a,uint32(af)+16)=l
bg=0
*_u8(a,uint32(l+af)+20)=uint8(bg)
bh= *_i32(a,uint32(b)+8)
aq=bh
goto P
a:return 0
R:bd=Fn13743(m,b+8,l,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
ac= *_i32(a,uint32(b)+8)
bf= *_i32(a,uint32(ac)+16)
ad=bf
ae=ac
goto S
T:base.MemoryCopy(m,ad+ae+20,Y,y)
goto U
I:bn=0
*_u8(a,uint32(b)+47)=uint8(bn)
z=b+46
r=0-N
V:aO=10
aP=base.I64_div_u_s(r,aO)
bo=base.I32_wrap_i64(r-aP*aO)|48
*_u8(a,uint32(z))=uint8(bo)
A=z-1
if 9<uint64(r){z=A
r=aP
goto V
}
bp=45
*_u8(a,uint32(A))=uint8(bp)
C=A
goto K
L:bt=Fn13743(m,b+8,n,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
al= *_i32(a,uint32(b)+8)
bv= *_i32(a,uint32(al)+16)
am=al
an=bv
goto M
N:base.MemoryCopy(m,am+an+20,C,D)
goto O
s:e=k
W:as= *_i32(a,uint32(e)+8)
if as==0{goto d
}
bB=Fn37990(m,as,9021539)
a=m.M
if bB!=0{goto d
}
E= *_i32(a,uint32(e)+36)
if E==0{goto X
}
bC= *_i32(a,uint32(E)+8)
bD=Fn37990(m,bC,ar)
a=m.M
if bD==0{o=e
goto h
}
d:at= *_i32(a,uint32(e)+24)
if at!=0{e=at
goto W
}
goto t
X:if ar|E!=0{goto d
}
o=e
goto h
u:bE= *_i32(a,uint32(o)+12)
au= *_i32(a,uint32(bE)+40)
av=1
bF=Fn13743(m,b+8,av,0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(b)+8)
bI=35
*_u8(a,uint32(bH+20))=uint8(bI)
aw= *_i32(a,uint32(b)+8)
ax=1
*_i32(a,uint32(aw)+16)=ax
F=Fn37997(m,au)
a=m.M
p=F+ax
bJ= *_i32(a,uint32(b)+12)
if uint32(bJ)<=uint32(p){goto Y
}
az=av
aA=aw
Z:if F!=0{goto aa
}
ab:aB= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aB)+16)=p
bN=0
*_u8(a,uint32(p+aB)+20)=uint8(bN)
bO= *_i32(a,uint32(b)+8)
aM=bO
goto C
Y:bK=Fn13743(m,b+8,p,0)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
ay= *_i32(a,uint32(b)+8)
bM= *_i32(a,uint32(ay)+16)
az=bM
aA=ay
goto Z
aa:base.MemoryCopy(m,az+aA+20,au,F)
goto ab
v:bU=0
*_u8(a,uint32(b)+47)=uint8(bU)
G=b+46
t=0-O
ac:aS=10
aT=base.I64_div_u_s(t,aS)
bV=base.I32_wrap_i64(t-aT*aS)|48
*_u8(a,uint32(G))=uint8(bV)
H=G-1
if 9<uint64(t){G=H
t=aT
goto ac
}
bW=45
*_u8(a,uint32(H))=uint8(bW)
J=H
goto x
y:b0=Fn13743(m,b+8,q,0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
aH= *_i32(a,uint32(b)+8)
b2= *_i32(a,uint32(aH)+16)
aI=aH
aJ=b2
goto z
A:base.MemoryCopy(m,aI+aJ+20,J,K)
goto B
}
func Fn7674(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bJ,bK,bL,b,ar,k,as,bM,bN,at,C,bO,bP,L,bQ,au int32
var N,bR,av,bS,bT,bU,bV,aw,ax,l,ay,bW,bX,az,n,bY int32
var bZ,b0,b1,o,b2,b3,b4,b5,c,b6,b7,b8,aA,b9,aB,aC int32
var p,aD,ca,cb,aE,O,cc,aF,aG,aH,P,g,Q,q,aI,R int32
var aJ,aK,D,E,aL,aM,cd,aN,aO,aP,aQ,r,aR,ce,cf,aS int32
var S,cg,ch,aT,ci,aU,aV,s,aW,cj,ck,aX,T,cl,t,aY int32
var aZ,U,h,V,u,a0,W,a1,a2,F,G,a3,a4,cm,a5,a6 int32
var X,i,Y,v,a7,Z,a8,a9,H,I,ba,bb,cn,co,cp,bc int32
var w,bd,cq,cr,be,aa,cs,ct,cu,cv,cw,bf,x,bg,cx,cy int32
var bh,ab,cz,cA,cB,j,cC,cD,bi,cE,cF,cG,cH,cI,cJ,cK int32
var bj,e,y,cL,cM,d,cN,bk,cO,bl,cP,ac,J,ad,bm,ae int32
var cQ,af,cR,cS,bn,cT,ag,bo,bp,bq,z,cU,cV,cW,cX,br int32
var cY,bs,bt,cZ,ah,ai,aj,c0,K,ak,bu,al,am,c1,bv,an int32
var bw,c2,c3,bx,c4,ao,by,ap,bz,bA,bB,c5,A,c6,c7,c8 int32
var bC,c9,bD,da,bE,db,dc,dd,de,B,df,dg,bF,dh,di,dj int32
var dk,dl,bG,bH,dm,f,bI int32
var aq int64
_,_,_=cR,cV,c2
bJ=m.G0
bK=m.G4
if bJ-bK<65536{goto r
}
bL=m.G0
b=bL-80
m.G0=b
ar= *_i32(a,uint32(l1)+44)
if ar!=0{goto s
}
t:C=0
u:if C==0{goto v
}
w:bP= *_i32(a,uint32(C)+12)
L= *_i32(a,uint32(bP)+40)
bQ=Fn37997(m,L)
a=m.M
au=Fn37984(m,L,58,bQ+1)
a=m.M
if au!=0{goto x
}
N=L
y:bR=Fn37997(m,N)
a=m.M
av=Fn13251(m,l0- -64,N,bR)
a=m.M
if av!=0{goto z
}
bT= *_i32(a,uint32(C)+12)
bU= *_i32(a,uint32(bT)+40)
*_i32(a,uint32(b)+48)=bU
Fn13870(m,1,9568958,b+48)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
aw=0
A:ax= *_i32(a,uint32(l1)+44)
if ax!=0{goto B
}
C:n=0
D:if n==0{goto E
}
F:bZ= *_i32(a,uint32(aw)+12)
b0= *_i32(a,uint32(n)+12)
b1= *_i32(a,uint32(b0)+40)
o=Fn7690(m,bZ,8472201,b1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if o==0{goto G
}
H:c=Fn11437(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
aq=0
*_i64(a,uint32(c)+20)=aq
*_i64(a,uint32(c)+12)=aq
*_i64(a,uint32(c)+4)=aq
b7= *_i32(a,uint32(n)+12)
b8= *_i32(a,uint32(b7)+40)
aA=Fn11471(m,b8)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i32(a,uint32(c))=aA
aB=0
aC= *_i32(a,uint32(l1)+44)
if aC!=0{goto I
}
J:O=0
K:if O==0{goto h
}
cc= *_i32(a,uint32(O)+12)
aF= *_i32(a,uint32(cc)+40)
aG=9073226
aH=int32(*_u8(a,uint32(aF)))
if aH==0{goto L
}
P=aF+1
g=aG
Q=7
q=aH
M:aI=int32(*_u8(a,uint32(g)))
if q!=aI{D=g
E=q
goto e
}
if aI==0{D=g
E=q
goto e
}
if Q==0{D=g
E=q
goto e
}
R=1
aJ=g+R
aK=int32(*_u8(a,uint32(P)))
if aK!=0{P=P+R
g=aJ
Q=Q-R
q=aK
goto M
}
D=aJ
E=0
e:aL=D
aM=E
N:cd=int32(*_u8(a,uint32(aL)))
if aM-cd!=0{goto h
}
aN=1
aO=aN
aP=aN
O: *_i32(a,uint32(c)+8)=aP
aQ= *_i32(a,uint32(l1)+44)
if aQ!=0{goto P
}
Q:S=0
R:if S!=0{goto S
}
aU=1
T:if aO==0{goto c
}
aV= *_i32(a,uint32(l1)+44)
if aV!=0{goto U
}
V:T=0
W:if T!=0{goto X
}
Fn13870(m,1,8941387,0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
c:bc= *_i32(a,uint32(o)+44)
if bc!=0{goto Y
}
Z:aa=0
aa:if aa!=0{goto ab
}
bf= *_i32(a,uint32(o)+44)
if bf!=0{goto ac
}
ad:ab=0
ae:if ab==0{goto d
}
cz= *_i32(a,uint32(l0))
cA= *_i32(a,uint32(ab)+12)
cB= *_i32(a,uint32(cA)+40)
j=Fn7673(m,cz,o,cB)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
*_i32(a,uint32(c)+16)=j
if j==0{goto d
}
cD= *_i32(a,uint32(j)+28)
*_i32(a,uint32(c)+20)=cD
if aU==0{goto i
}
bi= *_i32(a,uint32(j)+12)
if bi==0{goto i
}
cE=Fn11471(m,bi)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*_i32(a,uint32(c)+4)=cE
i:cG= *_i32(a,uint32(j)+8)
if cG==0{goto d
}
Fn11415(m,aA)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI= *_i32(a,uint32(j)+8)
cJ=Fn11471(m,cI)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
*_i32(a,uint32(c))=cJ
d:if l3!=0{goto j
}
bj= *_i32(a,uint32(l1)+12)
if bj==0{goto j
}
e=bj
y=0
af:cL=Fn7686(m,e,8496653,l2)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL!=0{goto ag
}
di=Fn7663(m,e)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if di==0{f=y
goto b
}
dk=Fn7686(m,e,8727533,0)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if dk!=0{f=y
goto b
}
bG= *_i32(a,uint32(e)+8)
if bG!=0{goto ah
}
bH=9844351
ai: *_i32(a,uint32(b))=bH
Fn13870(m,1,9336726,b)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
f=y
b:bI= *_i32(a,uint32(e)+24)
if bI!=0{e=bI
y=f
goto af
}
j:m.G0=b+80
return c
r:base.Wasm_trap_unreachable()
for{}
s:k=ar
aj:as= *_i32(a,uint32(k)+8)
if as==0{goto k
}
bM=Fn37990(m,as,8965495)
a=m.M
if bM!=0{goto k
}
bN= *_i32(a,uint32(k)+36)
if 0|bN==0{C=k
goto u
}
k:at= *_i32(a,uint32(k)+24)
if at!=0{k=at
goto aj
}
goto t
v:Fn13870(m,1,9337806,0)
a=m.M
bO=m.ExcPending
if bO==0{goto w
}
a:return 0
x:N=au+1
goto y
z:bS= *_i32(a,uint32(av))
aw=bS
goto A
B:l=ax
ak:ay= *_i32(a,uint32(l)+8)
if ay==0{goto l
}
bW=Fn37990(m,ay,8472201)
a=m.M
if bW!=0{goto l
}
bX= *_i32(a,uint32(l)+36)
if 0|bX==0{n=l
goto D
}
l:az= *_i32(a,uint32(l)+24)
if az!=0{l=az
goto ak
}
goto C
E:Fn13870(m,1,9337744,0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto F
G:b3= *_i32(a,uint32(n)+12)
b4= *_i32(a,uint32(b3)+40)
*_i32(a,uint32(b)+32)=b4
Fn13870(m,1,9342223,b+32)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto H
h:aO=aB
aP=2
goto O
I:p=aC
al:aD= *_i32(a,uint32(p)+8)
if aD==0{goto m
}
ca=Fn37990(m,aD,8901943)
a=m.M
if ca!=0{goto m
}
cb= *_i32(a,uint32(p)+36)
if aB|cb==0{O=p
goto K
}
m:aE= *_i32(a,uint32(p)+24)
if aE!=0{p=aE
goto al
}
goto J
L:aL=aG
aM=0
goto N
P:r=aQ
am:aR= *_i32(a,uint32(r)+8)
if aR==0{goto n
}
ce=Fn37990(m,aR,8994363)
a=m.M
if ce!=0{goto n
}
cf= *_i32(a,uint32(r)+36)
if 0|cf==0{S=r
goto R
}
n:aS= *_i32(a,uint32(r)+24)
if aS!=0{r=aS
goto am
}
goto Q
S:cg= *_i32(a,uint32(S)+12)
ch= *_i32(a,uint32(cg)+40)
aT=Fn11471(m,ch)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
*_i32(a,uint32(c)+4)=aT
aU=base.B2i32(aT==0)
goto T
U:s=aV
an:aW= *_i32(a,uint32(s)+8)
if aW==0{goto o
}
cj=Fn37990(m,aW,8941425)
a=m.M
if cj!=0{goto o
}
ck= *_i32(a,uint32(s)+36)
if 0|ck==0{T=s
goto W
}
o:aX= *_i32(a,uint32(s)+24)
if aX!=0{s=aX
goto an
}
goto V
X:cl= *_i32(a,uint32(T)+12)
t= *_i32(a,uint32(cl)+40)
aY=9437421
aZ=int32(*_u8(a,uint32(t)))
if aZ==0{goto ao
}
U=t+1
h=aY
V=41
u=aZ
ap:a0=int32(*_u8(a,uint32(h)))
if u!=a0{F=h
G=u
goto f
}
if a0==0{F=h
G=u
goto f
}
if V==0{F=h
G=u
goto f
}
W=1
a1=h+W
a2=int32(*_u8(a,uint32(U)))
if a2!=0{U=U+W
h=a1
V=V-W
u=a2
goto ap
}
F=a1
G=0
f:a3=F
a4=G
aq:cm=int32(*_u8(a,uint32(a3)))
if a4-cm==0{goto ar
}
a5=8856155
a6=int32(*_u8(a,uint32(t)))
if a6==0{goto as
}
X=t+1
i=a5
Y=39
v=a6
at:a7=int32(*_u8(a,uint32(i)))
if v!=a7{H=i
I=v
goto g
}
if a7==0{H=i
I=v
goto g
}
if Y==0{H=i
I=v
goto g
}
Z=1
a8=i+Z
a9=int32(*_u8(a,uint32(X)))
if a9!=0{X=X+Z
i=a8
Y=Y-Z
v=a9
goto at
}
H=a8
I=0
g:ba=H
bb=I
au:cn=int32(*_u8(a,uint32(ba)))
if bb-cn==0{goto av
}
*_i32(a,uint32(b)+16)=t
Fn13870(m,1,9569144,b+16)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto c
ao:a3=aY
a4=0
goto aq
ar: *_i32(a,uint32(c)+12)=1
goto c
as:ba=a5
bb=0
goto au
av: *_i32(a,uint32(c)+12)=2
goto c
Y:w=bc
aw:bd= *_i32(a,uint32(w)+8)
if bd==0{goto p
}
cq=Fn37990(m,bd,8922776)
a=m.M
if cq!=0{goto p
}
cr= *_i32(a,uint32(w)+36)
if 0|cr==0{aa=w
goto aa
}
p:be= *_i32(a,uint32(w)+24)
if be!=0{w=be
goto aw
}
goto Z
ab:cs= *_i32(a,uint32(l0))
ct= *_i32(a,uint32(aa)+12)
cu= *_i32(a,uint32(ct)+40)
cv=Fn7635(m,cs,o,cu)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
*_i32(a,uint32(c)+20)=cv
goto d
ac:x=bf
ax:bg= *_i32(a,uint32(x)+8)
if bg==0{goto q
}
cx=Fn37990(m,bg,8492641)
a=m.M
if cx!=0{goto q
}
cy= *_i32(a,uint32(x)+36)
if 0|cy==0{ab=x
goto ae
}
q:bh= *_i32(a,uint32(x)+24)
if bh!=0{x=bh
goto ax
}
goto ad
ag:d=Fn7674(m,l0,e,l2,1)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
*_i64(a,uint32(b)+56)=0
if y==0{goto ay
}
az:ac= *_i32(a,uint32(d)+4)
if ac!=0{goto aA
}
ah= *_i32(a,uint32(d))
ai=Fn37997(m,ah)
a=m.M
aj= *_i32(a,uint32(b)+56)
if aj==0{goto aB
}
c0= *_i32(a,uint32(aj)+16)
K=ai
ak=c0
bu=aj
al=ah
aC:am=K+ak
c1= *_i32(a,uint32(b)+60)
if uint32(am)<uint32(c1){ao=K
by=ak
ap=am
bz=bu
bA=al
goto aD
}
bv=K
an=am
bw=al
aE:c2=Fn13743(m,b+56,an,0)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
bx= *_i32(a,uint32(b)+56)
c4= *_i32(a,uint32(bx)+16)
ao=bv
by=c4
ap=an
bz=bx
bA=bw
aD:if ao!=0{goto aF
}
aG:bB= *_i32(a,uint32(b)+56)
c5=0
*_u8(a,uint32(bB+ap)+20)=uint8(c5)
*_i32(a,uint32(bB)+16)=ap
A= *_i32(a,uint32(c)+24)
c6= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+72)=13
*_i32(a,uint32(b)+64)=d
c7=Fn13284(m,A,c6,b- -64)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
if c7==0{goto aH
}
aI:B= *_i32(a,uint32(b)+56)
if B==0{f=A
goto b
}
df=int32(*_u8(a,uint32(B)+4))
if df&64!=0{f=A
goto b
}
dg= *_i32(a,uint32(B))
bF=dg-1
*_i32(a,uint32(B))=bF
if bF!=0{f=A
goto b
}
Fn11415(m,B)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
f=A
goto b
ay:bk=Fn11440(m)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
*_i32(a,uint32(c)+24)=bk
bl=0
Fn13253(m,bk,bl,5794,bl)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
goto az
aA:J=Fn37997(m,ac)
a=m.M
ad= *_i32(a,uint32(b)+56)
if ad!=0{goto aJ
}
af=J
aK:cR=Fn13743(m,b+56,af,0)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
bn= *_i32(a,uint32(b)+56)
cT= *_i32(a,uint32(bn)+16)
ag=af
bo=bn
bp=cT
aL:if J!=0{goto aM
}
aN:bq= *_i32(a,uint32(b)+56)
*_i32(a,uint32(bq)+16)=ag
z=ag+1
cU= *_i32(a,uint32(b)+60)
if uint32(cU)<=uint32(z){goto aO
}
br=bq
aP:cY=58
*_u8(a,uint32(br+z+19))=uint8(cY)
bs= *_i32(a,uint32(b)+56)
*_i32(a,uint32(bs)+16)=z
bt= *_i32(a,uint32(d))
cZ=Fn37997(m,bt)
a=m.M
K=cZ
ak=z
bu=bs
al=bt
goto aC
aJ:bm= *_i32(a,uint32(ad)+16)
ae=bm+J
cQ= *_i32(a,uint32(b)+60)
if uint32(ae)<uint32(cQ){ag=ae
bo=ad
bp=bm
goto aL
}
af=ae
goto aK
aM:base.MemoryCopy(m,bo+bp+20,ac,J)
goto aN
aO:cV=Fn13743(m,b+56,z,0)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
cX= *_i32(a,uint32(b)+56)
br=cX
goto aP
aB:bv=ai
an=ai
bw=ah
goto aE
aF:base.MemoryCopy(m,by+bz+20,bA,ao)
goto aG
aH:bC= *_i32(a,uint32(d))
if bC!=0{goto aQ
}
aR:bD= *_i32(a,uint32(d)+4)
if bD!=0{goto aS
}
aT:bE= *_i32(a,uint32(d)+24)
if bE!=0{goto aU
}
aV:Fn11415(m,d)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto aI
aQ:Fn11415(m,bC)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto aR
aS:Fn11415(m,bD)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
goto aT
aU:Fn13313(m,bE)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc= *_i32(a,uint32(d)+24)
Fn11415(m,dc)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
goto aV
ah:bH=bG
goto ai
}
func Fn8602(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,a4,b,Q,a5,z,A,a6,R,a7,al,a8,a9,ba,bb,S int32
var am,an,ao,bc,bd,T,ap,aq,ar,as,at,be,p,bf,au,av int32
var aw,U,ax,bg,B,c,d,ay,bh,az,aA,aB,C,aC,bi,aD int32
var aE,e,D,bj,f,E,bk,i,q,r,bl,aF,bm,j,V,bn int32
var bo,bp,aG,aH,W,aI,aJ,bq,F,aK,br,G,bs,bt,k,bu int32
var bv,l,X,bw,Y,bx,aL,by,Z,aa,aM,aN,aO,H,aP,bz int32
var aQ,aR,s,aS,g,bA,ab,aT,bB,bC,bD,bE,bF,bG,h,bH int32
var n,ac,bI,ad,bJ,aU,bK,ae,af,aV,t,u,v,w,bL int32
var bM,bN,aW,o,I,aX,aY,ag,J,K,ah,ai,x,L,aZ,bO int64
var aj,bP,bQ,a0,N,ak,bR,a1,O,a2,P,bS,bT,a3 int64
y=0
a4=m.G0
b=a4-16
m.G0=b
*_i64(a,uint32(b))=0
Q= *_i32(a,uint32(l0)+28)
if uint32(Q-5)<=4294967292{goto p
}
z=l0+48
A=9
a6=int32(*_u8(a,uint32(l0)+56))
if a6!=7{goto q
}
R=l0- -64
a7=int32(*_u8(a,uint32(l0)+72))
if a7==4{goto r
}
al=2
a8=Fn11526(m,R,b+8,al)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8!=0{goto g
}
t=R
u=al
v=y
w=A
c:Fn11503(m,w,u,0,v,t)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
b:m.G0=b+16
return
p:Fn11502(m,2,4)
a=m.M
a5=m.ExcPending
if a5==0{t=y
u=y
v=y
w=1
goto c
}
a:return
q:t=z
u=1
v=6
w=A
goto c
g:if Q==2{goto s
}
S=l0+80
am=int32(*_u8(a,uint32(l0)+88))
if am!=4{goto t
}
bN= *_i64(a,uint32(S))
*_i64(a,uint32(b))=bN
T=0
h:if Q!=4{p=0
goto d
}
ap=int32(*_u8(a,uint32(l0)+104))
if ap==3{p=1
goto d
}
aq=2
if ap!=aq{goto u
}
p=0
d:bf= *_i32(a,uint32(z))
au= *_i32(a,uint32(bf)+24)
if T!=0{av=au
aw=p
goto i
}
o=base.I64_extend_i32_u(au)
U=p
v:I= *_i64(a,uint32(b)+8)
if o<I{goto w
}
if I<0{goto x
}
J=I
y:K= *_i64(a,uint32(b))
if K<0{goto z
}
if uint64(J+K)<=uint64(o){ai=K
goto A
}
ah=o-J
B: *_i64(a,uint32(b))=ah
ai=ah
A:if ai<=0{goto C
}
ax=Fn13257(m,base.I32_wrap_i64(ai))
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ax
B= *_i32(a,uint32(z))
c= *_i32(a,uint32(B)+16)
d= *_i32(a,uint32(B)+20)
ay= *_i32(a,uint32(B)+24)
x= *_i64(a,uint32(b)+8)
bh=int32(*_u8(a,uint32(B)+8))
if bh&4!=0{goto D
}
if ay==d{goto E
}
aN=d<<5
aO=c+aN
if d==0{s=aO
goto e
}
H=c
O=0
aP=aN
F:bz=int32(*_u8(a,uint32(H+8)))
if bz!=0{goto G
}
a2=O
H:aQ=32
aR=aP-aQ
if aR!=0{H=H+aQ
O=a2
aP=aR
goto F
}
s=aO
e:aS=c+d<<5
if s==aS{goto b
}
g=s
P=0
I:bA=int32(*_u8(a,uint32(g+8)))
if bA!=0{goto J
}
a3=P
K:aV=g+32
if aV!=aS{g=aV
P=a3
goto I
}
goto b
r:bM= *_i64(a,uint32(R))
*_i64(a,uint32(b)+8)=bM
goto g
i:aW=base.I64_extend_i32_u(av)
*_i64(a,uint32(b))=aW
o=aW
U=aw
goto v
s:ba= *_i32(a,uint32(z))
bb= *_i32(a,uint32(ba)+24)
av=bb
aw=0
goto i
L:ao=3
bc=Fn11526(m,S,b,ao)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc==0{t=S
u=ao
v=an
w=A
goto c
}
T=0
goto h
t:an=1
if am!=an{goto L
}
*_i64(a,uint32(b))=0
T=1
goto h
u:ar=4
as=l0+96
at=Fn11523(m,as,ar)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if at==2{t=as
u=ar
v=aq
w=A
goto c
}
p=base.B2i32(at!=0)
goto d
w: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
x:aX=o+I
aY=0
if aY<aX{goto M
}
ag=aY
N: *_i64(a,uint32(b)+8)=ag
J=ag
goto y
M:ag=aX
goto N
z:ah=o-J+K
goto B
C: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
D:az=base.B2i32(ay!=d)
if az==0{goto O
}
aA=d<<4
aB=c+aA
if d==0{e=aB
goto f
}
C=c
L=0
aC=aA
P:bi=int32(*_u8(a,uint32(C+8)))
if bi!=0{goto Q
}
aZ=L
R:aD=16
aE=aC-aD
if aE!=0{C=C+aD
L=aZ
aC=aE
goto P
}
e=aB
f:D=c+d<<4
if U&(base.B2i32(x!=0)|az)==0{goto S
}
if e==D{goto b
}
G=e
N=0
ak=base.I64_extend_i32_s((e-c)>>4)
T:bs=int32(*_u8(a,uint32(G+8)))
if bs!=0{goto U
}
a1=N
V:aM=G+16
if aM!=D{G=aM
N=a1
ak=ak+1
goto T
}
goto b
O:e=c+base.I32_wrap_i64(x)<<4
goto f
Q:if!(x<=L){aZ=L+1
goto R
}
e=C
goto f
S:Fn13263(m,ax)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
f= *_i32(a,uint32(l1))
E= *_i32(a,uint32(f)+20)
if e==D{goto W
}
bk= *_i32(a,uint32(f)+16)
bO= *_i64(a,uint32(b))
i=e
q=bk+E<<4
aj=bO
r=E
X:if base.I64_extend_i32_u(r)<aj{goto Y
}
aJ=r
Z:bq= *_i32(a,uint32(f)+20)
F=aJ
aK=bq
aa: *_i32(a,uint32(f)+20)=F
*_i32(a,uint32(f)+32)=0
*_i64(a,uint32(f)+40)=base.I64_extend_i32_u(F)
br= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+24)=br+(F-aK)
goto b
W:F=E
aK=E
goto aa
Y:bl=int32(*_u8(a,uint32(i+8)))
switch bl{case 0:aH=q
a0=aj
W=r
goto ab
default:j=i
case 10:goto ac
}
j:V= *_i32(a,uint32(j))
bn=int32(*_u8(a,uint32(j)+9))
if bn!=0{goto ad
}
aG=V
ae:bP= *_i64(a,uint32(j)+4)
*_i64(a,uint32(q)+4)=bP
*_i32(a,uint32(q))=aG
bQ= *_i64(a,uint32(b))
aH=q+16
a0=bQ
W=r+1
ab:aI=i+16
if aI!=D{i=aI
q=aH
aj=a0
r=W
goto X
}
aJ=W
goto Z
ac:aF= *_i32(a,uint32(i))
bm= *_i32(a,uint32(aF))
if bm!=1{j=i
goto j
}
j=aF+8
goto j
ad:bo= *_i32(a,uint32(V))
*_i32(a,uint32(V))=bo+1
bp= *_i32(a,uint32(j))
aG=bp
goto ae
U:bR= *_i64(a,uint32(b))
if bR<=N{goto b
}
bt= *_i32(a,uint32(l1))
k=Fn13300(m,bt,ak,G)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv=int32(*_u8(a,uint32(k)+9))
if bv==0{goto k
}
l= *_i32(a,uint32(k))
X= *_i32(a,uint32(l))
bw=int32(*_u8(a,uint32(k)+8))
if bw!=10{goto af
}
if X!=1{goto ag
}
Y= *_i32(a,uint32(l)+8)
bx= *_i32(a,uint32(l)+12)
aL= *_i32(a,uint32(l)+16)
*_i32(a,uint32(k)+8)=aL
*_i32(a,uint32(k)+4)=bx
*_i32(a,uint32(k))=Y
if aL&65280==0{goto k
}
by= *_i32(a,uint32(Y))
Z=by
aa=Y
l: *_i32(a,uint32(aa))=Z+1
k:a1=N+1
goto V
af:Z=X
aa=l
goto l
ag:Z=X
aa=l
goto l
E:s=c+base.I32_wrap_i64(x)<<5
goto e
G:if!(x<=O){a2=O+1
goto H
}
s=H
goto e
J:bS= *_i64(a,uint32(b))
if bS<=P{goto b
}
ab= *_i32(a,uint32(l1))
aT= *_i32(a,uint32(g+24))
if aT!=0{goto ah
}
if U!=0{goto ai
}
bF=Fn13302(m,ab,g)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
h=bF
m:bH=int32(*_u8(a,uint32(h)+9))
if bH==0{goto n
}
n= *_i32(a,uint32(h))
ac= *_i32(a,uint32(n))
bI=int32(*_u8(a,uint32(h)+8))
if bI!=10{goto aj
}
if ac!=1{goto ak
}
ad= *_i32(a,uint32(n)+8)
bJ= *_i32(a,uint32(n)+12)
aU= *_i32(a,uint32(n)+16)
*_i32(a,uint32(h)+8)=aU
*_i32(a,uint32(h)+4)=bJ
*_i32(a,uint32(h))=ad
if aU&65280==0{goto n
}
bK= *_i32(a,uint32(ad))
ae=bK
af=ad
o: *_i32(a,uint32(af))=ae+1
n:a3=P+1
goto K
ah:bB=Fn13285(m,ab,aT,g)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
h=bB
goto m
ai:bT= *_i64(a,uint32(g+16))
bD=Fn13300(m,ab,bT,g)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
h=bD
goto m
aj:ae=ac
af=n
goto o
ak:ae=ac
af=n
goto o
}
func Fn8902(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ag,aD,bz,bA,bB,bC,bD,bE,bF,b,bG,bH,bI,bJ,ah,ai int32
var aj,ak,al,am,an,aE,bK,r,s,t,u,v,w,x,j,k int32
var n,p,y,z,q,l,aF,aG,bL,bM,J,aH,aI,aJ,A,N int32
var bN,bO,aK,bP,bQ,aL,bR,bS,aM,bT,bU,O,aN,aO,aP,ao int32
var ap,aQ,bV,bW,aq,aR,aS,aT,bX,aU,aV,aW,aX,aY,aZ,a0 int32
var E,F,G,H,B,I,C,c,d,g,e,h,f,i,ar,bY int32
var bZ,b0,o,b1,b2,b3,a1,as,b4,b5,b6,a2,P,a3,Q,R int32
var at,au,b7,a4,b8,a5,av,a6,aw,ax,a7,a8,a9,ba,bb,b9 int32
var ca,cb,cc,bc,ay,cd,ce,cf,K,S,T,az,bd,be,bf,cg int32
var ch,ci,bg,aA,cj,ck,cl,D,L,U,cm,cn,co,aB,bh,bi int32
var bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by int32
var V,W,X,Y,Z,aa,ab,ac,ad,ae,af,aC int32
ag=0
if l1==ag{aC=ag
goto e
}
if l2==0{aC=ag
goto e
}
aD= *_i32(a,uint32(l0)+20)
bz= *_i32(a,uint32(l4))
bA= *_i32(a,uint32(l3))
bB= *_i32(a,uint32(l2))
bC= *_i32(a,uint32(l1))
bD= *_i32(a,uint32(l0)+24)
bE= *_i32(a,uint32(l0)+40)
bF= *_i32(a,uint32(l0)+44)
b=l0
bG=l1
bH=l2
bI=l3
bJ=l4
ah=bA
ai=bz
aj=bB
ak=bD
al=bE
am=bC
an=bF
aE=aD&1
bK=aD&2
h:r=ah
s=ai
t=aj
u=ak
v=al
w=am
x=an
j=0
a:if aE!=0{E=r
F=s
G=t
H=u
B=v
I=w
C=x
goto b
}
k=r
n=s
p=t
y=u
z=v
q=w
l=x
q:aF= *_i32(a,uint32(b)+12)
if aF==0{E=k
F=n
G=p
H=y
B=z
I=q
C=l
goto b
}
aG= *_i32(a,uint32(b)+16)
if aG==0{E=k
F=n
G=p
H=y
B=z
I=q
C=l
goto b
}
if p==0{E=k
F=n
G=p
H=y
B=z
I=q
C=l
goto b
}
bL=int32(*_u8(a,uint32(q)))
bM=int32(*_i8(a,uint32(aF+l)))
if bL!=bM{c=k
d=n
g=p
e=y
h=z
f=q
i=l
goto f
}
J=l+1
if uint32(J)<uint32(aG){goto r
}
if uint32(n)<uint32(J){Y=k
Z=n
aa=p
ab=y
ac=z
ad=q
ae=l
af=2
goto c
}
aH=3
aI=J&aH
aJ=0
if uint32(aH)<=uint32(l){goto s
}
aO=k
aP=aJ
t:ao=aO
ap=aP
aQ=aI
u:bV= *_i32(a,uint32(b)+12)
bW=int32(*_u8(a,uint32(bV+ap)))
*_u8(a,uint32(ao))=uint8(bW)
aq=1
aR=ao+aq
aS=aQ-aq
if aS!=0{ao=aR
ap=ap+aq
aQ=aS
goto u
}
aT=aR
v:bX= *_i32(a,uint32(b)+28)
aU=0
aV=aT
aW=n+(l^ -1)
aX=bX
aY=aU
aZ=aU
w:a0=1
k=aV
n=aW
p=p-a0
y=aX
z=aY
q=q+a0
l=aZ
goto q
e:return aC
c: *_i32(a,uint32(bH))=aa
*_i32(a,uint32(bG))=ad
*_i32(a,uint32(b)+44)=ae
*_i32(a,uint32(b)+40)=ac
*_i32(a,uint32(b)+24)=ab
*_i32(a,uint32(bJ))=Z
*_i32(a,uint32(bI))=Y
aC=af
goto e
d:Y=V
Z=W
aa=g
ab=X
ac=h
ad=f
ae=i
af=2
goto c
x:Y=bx
Z=0
aa=g
ab=by
ac=h
ad=f
ae=i
af=2
goto c
i:goto x
j:r=bt
s=bu
t=g
u=bv
v=h+1
w=f
x=i
j=bw
goto a
y:bs=0
Y=E
Z=F
aa=bs
ab=H
ac=B
ad=I
ae=C
af=bs
goto c
f:ar=base.B2i32(uint32(i)<=uint32(h))
if ar==0{goto z
}
b0=int32(*_u8(a,uint32(f)))
o=b0
A:if j|aE!=0{goto k
}
if base.B2i32(o!=32)&base.B2i32(o!=9)!=0{goto k
}
if 1<uint32(e){goto l
}
b1= *_i32(a,uint32(b)+12)
if b1==0{goto l
}
b2= *_i32(a,uint32(b)+16)
if uint32(d)<uint32(b2+1){V=c
W=d
X=e
goto d
}
b3=61
*_u8(a,uint32(c))=uint8(b3)
a1=c+1
as= *_i32(a,uint32(b)+16)
if as!=0{goto B
}
C:b5= *_i32(a,uint32(b)+16)
b6= *_i32(a,uint32(b)+28)
ah=as+a1
ai=d+(b5^ -1)
aj=g
ak=b6
al=h
am=f
an=i
goto h
b:if uint32(B)<uint32(C){c=E
d=F
g=G
e=H
h=B
f=I
i=C
goto f
}
if G==0{goto y
}
c=E
d=F
g=G
e=H
h=B
f=I
i=C
goto f
r:aV=k
aW=n
aX=y
aY=z
aZ=J
goto w
s:A=aJ
D:N=k+A
bN= *_i32(a,uint32(b)+12)
bO=int32(*_u8(a,uint32(bN+A)))
*_u8(a,uint32(N))=uint8(bO)
aK=1
bP= *_i32(a,uint32(b)+12)
bQ=int32(*_u8(a,uint32(bP+A+aK)))
*_u8(a,uint32(N+aK))=uint8(bQ)
aL=2
bR= *_i32(a,uint32(b)+12)
bS=int32(*_u8(a,uint32(bR+A+aL)))
*_u8(a,uint32(N+aL))=uint8(bS)
aM=3
bT= *_i32(a,uint32(b)+12)
bU=int32(*_u8(a,uint32(bT+A+aM)))
*_u8(a,uint32(N+aM))=uint8(bU)
O=A+4
if J&-4!=O{A=O
goto D
}
aN=k+O
if aI==0{aT=aN
goto v
}
aO=aN
aP=O
goto t
z:bY= *_i32(a,uint32(b)+12)
bZ=int32(*_i8(a,uint32(bY+h)))
o=bZ
goto A
k:if bK!=0{goto E
}
F:if base.B2i32(64<uint32(o-62))&base.B2i32(28<=uint32(o-33))!=0{goto m
}
if 1<uint32(e){K=c
S=d
T=e
goto n
}
ca= *_i32(a,uint32(b)+12)
if ca==0{K=c
S=d
T=e
goto n
}
cb= *_i32(a,uint32(b)+16)
if uint32(d)<uint32(cb+1){V=c
W=d
X=e
goto d
}
cc=61
*_u8(a,uint32(c))=uint8(cc)
bc=c+1
ay= *_i32(a,uint32(b)+16)
if ay!=0{goto G
}
H:ce= *_i32(a,uint32(b)+16)
cf= *_i32(a,uint32(b)+28)
K=bc+ay
S=d+(ce^ -1)
T=cf
n:if S==0{bx=K
by=T
goto i
}
*_u8(a,uint32(K))=uint8(o)
az=1
bd=T-az
be=S-az
bf=K+az
if uint32(i)<=uint32(h){bm=bf
bn=be
bo=bd
bp=j
goto o
}
bt=bf
bu=be
bv=bd
bw=j
goto j
l:if d==0{bx=c
by=e
goto i
}
a2= *_i32(a,uint32(b)+12)
if a2==0{goto g
}
P=1
if g==P{r=c
s=d
t=P
u=e
v=h
w=f
x=i
j=P
goto a
}
a3=0
Q=a3
R=P
at=a3
I:au=int32(*_u8(a,uint32(f+at)))
b7=int32(*_i8(a,uint32(Q+a2)))
if au==b7{goto J
}
if Q!=0{goto g
}
if base.B2i32(au!=32)&base.B2i32(au!=9)!=0{goto g
}
a5=0
av=R+1
K:a6=at+1
if g-1!=a6{Q=a5
R=av
at=a6
goto I
}
aw=av
L:if aw!=0{r=c
s=d
t=g
u=e
v=h
w=f
x=i
j=aw
goto a
}
g: *_u8(a,uint32(c))=uint8(o)
ax=1
a7=e-ax
a8=d-ax
a9=c+ax
if ar==0{goto M
}
ba=1
bb=0
ah=a9
ai=a8
aj=g-ba
ak=a7
al=bb
am=f+ba
an=bb
goto h
B:b4= *_i32(a,uint32(b)+12)
base.MemoryCopy(m,a1,b4,as)
goto C
J:a4=Q+1
b8= *_i32(a,uint32(b)+16)
if uint32(a4)<uint32(b8){a5=a4
av=R
goto K
}
aw=R
goto L
M:r=a9
s=a8
t=g
u=a7
v=h+1
w=f
x=i
j=0
goto a
o:bq=1
br=0
r=bm
s=bn
t=g-bq
u=bo
v=br
w=f+bq
x=br
j=bp
goto a
m:if 3<uint32(e){D=c
L=d
U=e
goto p
}
cg= *_i32(a,uint32(b)+12)
if cg==0{D=c
L=d
U=e
goto p
}
ch= *_i32(a,uint32(b)+16)
if uint32(d)<uint32(ch+1){V=c
W=d
X=e
goto d
}
ci=61
*_u8(a,uint32(c))=uint8(ci)
bg=c+1
aA= *_i32(a,uint32(b)+16)
if aA!=0{goto N
}
O:ck= *_i32(a,uint32(b)+16)
cl= *_i32(a,uint32(b)+28)
D=bg+aA
L=d+(ck^ -1)
U=cl
p:if uint32(L)<3{V=D
W=L
X=U
goto d
}
cm=61
*_u8(a,uint32(D))=uint8(cm)
cn=int32(*_u8(a,uint32(o&15)+uint32(_consts[21])))
*_u8(a,uint32(D)+2)=uint8(cn)
co=int32(*_u8(a,uint32(int32(uint32(o)>>4))+uint32(_consts[21])))
*_u8(a,uint32(D)+1)=uint8(co)
aB=3
bh=U-aB
bi=L-aB
bj=D+aB
bk=0
bl=j-base.B2i32(j!=bk)
if ar==bk{bt=bj
bu=bi
bv=bh
bw=bl
goto j
}
bm=bj
bn=bi
bo=bh
bp=bl
goto o
E:b9= *_i32(a,uint32(b)+28)
if uint32(b9)<=uint32(e){goto m
}
goto F
G:cd= *_i32(a,uint32(b)+12)
base.MemoryCopy(m,bc,cd,ay)
goto H
N:cj= *_i32(a,uint32(b)+12)
base.MemoryCopy(m,bg,cj,aA)
goto O
}
func Fn9461(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var x,aC,b,k,aD,aE,u,F,G,aF,i,H,I,J,aG,K int32
var L,aH,aI,aJ,N,d,aK,aL,aM,h,aN,aO,aP,aQ,O,P int32
var aR,aS,y,Q,aT,aU,o,R,S,T,aV,n,U,V,W,aW int32
var X,Y,aX,aY,aZ,Z,e,a0,z,a1,a2,p,g,aa,A,B int32
var ab,a3,ac,ad,ae,af,a4,a5,a6,ag,a7,q,a8,a9,ba,bb int32
var bc,ah,bd,be,bf,ai,bg,aj,l,v,ak,al,bh,r,am,an int32
var ao,bi,ap,aq,bj,bk,bl,ar,f,bm,bn,j,bo,bp,bq,s int32
var as,br,bs,bt,bu,bv,bw,bx,at,by,bz,bA,C,bB,au,bC int32
var bD,w,av,bE,aw,bF,ax,ay,bG,c,bH,bI,bJ,bK,bL,bM int32
var bN,bO,t,az,bP,bQ,D,E,bR,aA,bS int32
var bT,bU,aB,bV int64
_=a9
x=0
aC=m.G0
b=aC-112
m.G0=b
*_i32(a,uint32(b)+108)=l1
k=Fn9432(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(b)+104)=k
aE= *_i32(a,uint32(k)+12)
bT= *_i64(a,uint32(k)+32)
bU= *_i64(a,uint32(k)+24)
if l3!=0{goto o
}
j=0
p:bo= *(*int32)(unsafe.Add(a,_consts[22]))
if 2<=uint32(bo){goto q
}
s=l0
r:as=l1+l2
br=Fn9440(m,s,b+108,as,b+104)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br==0{goto s
}
at= *_i32(a,uint32(b)+108)
if uint32(as)<=uint32(at){goto j
}
by= *(*int32)(unsafe.Add(a,_consts[23]))
if by!=0{goto j
}
*_i32(a,uint32(b)+24)=l2
*_i64(a,uint32(b)+16)=base.I64_extend_i32_s(at-l1)
Fn10898(m,0,2,8582930,b+16)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
j:bA= *(*int32)(unsafe.Add(a,_consts[22]))
if 2<=uint32(bA){goto t
}
bD=int32(*_u8(a,uint32(l0)+9))
if bD==0{c=j
goto b
}
w= *_i32(a,uint32(l0))
av= *_i32(a,uint32(w)+4)
if av==26{goto u
}
ax=w
ay=av
v:if ay&-1008!=0{c=j
goto b
}
Fn13207(m,ax)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
c=j
b:if c==0{goto k
}
Fn13313(m,c)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
Fn11459(m,c)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
k:bJ= *_i32(a,uint32(b)+104)
*_i32(a,uint32(bJ)+12)=aE
bK= *_i32(a,uint32(b)+104)
*_i64(a,uint32(bK)+32)=bT
bL= *_i32(a,uint32(b)+104)
*_i64(a,uint32(bL)+24)=bU
bM= *_i32(a,uint32(b)+104)
Fn9433(m,bM)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=int32(*_u8(a,uint32(l0)+8))
if bO!=10{goto g
}
t= *_i32(a,uint32(l0))
az= *_i32(a,uint32(t))
if az==1{goto w
}
*_i32(a,uint32(t))=az-1
D= *_i32(a,uint32(l0))
E= *_i32(a,uint32(D)+8)
bR= *_i32(a,uint32(D)+12)
aA= *_i32(a,uint32(D)+16)
*_i32(a,uint32(l0)+8)=aA
*_i32(a,uint32(l0)+4)=bR
*_i32(a,uint32(l0))=E
if aA&65280==0{goto g
}
bS= *_i32(a,uint32(E))
*_i32(a,uint32(E))=bS+1
g:m.G0=b+112
return
a:return
o:u=Fn13251(m,l3,8586935,15)
a=m.M
if u==0{l=x
goto h
}
F=int32(*_u8(a,uint32(u)+8))
if F==10{goto x
}
i=u
H=F
y:switch H&255-2{case 0,1:goto z
default:case 5:goto l
}
I=int32(*_u8(a,uint32(i)+8))
if I==10{goto A
}
K=i
L=I
B:switch L&255-2{case 0:goto C
case 1:goto D
case 2:goto E
case 3:goto F
case 4:goto G
case 5:goto H
case 6:goto I
case 7:goto J
case 8,9,13,15:goto K
case 10:goto L
case 11:goto M
case 12:goto N
case 14:goto O
case 16:goto P
case 17:goto Q
default:N=8793884
}
R:d=N
c: *_i32(a,uint32(b)+68)=d
*_i32(a,uint32(b)+64)=l4
Fn13878(m,8755151,b- -64)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto k
h: *_i32(a,uint32(k)+12)=l
v=Fn13251(m,l3,8822256,9)
a=m.M
if v!=0{goto S
}
T:j=l
goto p
l:h=Fn11440(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=int32(*_u8(a,uint32(i)+8))
if aO==7{goto U
}
O=0
V:P=0
Fn13253(m,h,O,P,P)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if h==0{l=x
goto h
}
aS=int32(*_u8(a,uint32(i)+8))
if aS!=7{goto i
}
y= *_i32(a,uint32(i))
Q= *_i32(a,uint32(y)+20)
if Q==0{goto i
}
aT= *_i32(a,uint32(y)+8)
aU= *_i32(a,uint32(y)+16)
o=aU
R=Q
W:S=int32(*_u8(a,uint32(o+8)))
switch S{case 0:goto f
default:n=o
U=S
case 10:goto X
}
Y:switch U&255-6{case 0:goto Z
default:case 2:goto aa
}
V=int32(*_u8(a,uint32(n)+8))
if V==10{goto ab
}
X=n
Y=V
ac:switch Y&255-2{case 0:goto ad
case 1:goto ae
case 2:goto af
case 3:goto ag
case 4:goto ah
case 5:goto ai
case 6:goto aj
case 7:goto ak
case 8,9,13,15:goto al
case 10:goto am
case 11:goto an
case 12:goto ao
case 14:goto ap
case 16:goto aq
case 17:goto ar
default:Z=8793884
}
as:e=Z
d: *_i32(a,uint32(b)+84)=e
*_i32(a,uint32(b)+80)=l4
Fn13878(m,8754197,b+80)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
c=h
goto b
z:aL=Fn13668(m,i)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!=0{l=x
goto h
}
goto l
x:G= *_i32(a,uint32(u))
aF=int32(*_u8(a,uint32(G)+16))
i=G+8
H=aF
goto y
P:N=8787396
goto R
D:d=8879606
goto c
C:d=8905609
goto c
K:base.Wasm_trap_unreachable()
for{}
Q:d=8524527
goto c
O:d=9023364
goto c
N:d=9017202
goto c
H:d=8423666
goto c
M:d=8952703
goto c
L:d=8952984
goto c
J:d=8987399
goto c
G:d=8850815
goto c
F:d=8524692
goto c
E:d=8482294
goto c
I:aH= *_i32(a,uint32(K))
aI= *_i32(a,uint32(aH)+16)
aJ= *_i32(a,uint32(aI)+4)
d=aJ+20
goto c
A:J= *_i32(a,uint32(i))
aG=int32(*_u8(a,uint32(J)+16))
K=J+8
L=aG
goto B
U:aP= *_i32(a,uint32(i))
aQ= *_i32(a,uint32(aP)+24)
O=aQ
goto V
i:l=h
goto h
f:aj=R-1
if aj!=0{o=o+(32-aT<<2&16)
R=aj
goto W
}
goto i
X:T= *_i32(a,uint32(o))
aV=int32(*_u8(a,uint32(T)+16))
n=T+8
U=aV
goto Y
m:aa= *_i32(a,uint32(p)+16)
if aa==0{goto at
}
A=p+20
B=aa-1
au:ab=int32(*_u8(a,uint32(A)))
a3= *_i32(a,uint32(int32(uint32(ab)>>3)&28)+uint32(_consts[24]))
ac=int32(1)<<(uint(ab)%32)&a3
ad=0
if ac==ad{goto av
}
ae=1
if B!=0{A=A+ae
B=B-ae
goto au
}
av:af=base.B2i32(ac!=ad)
aw:if af==0{goto ax
}
q=Fn13712(m,p,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=Fn13298(m,h,q)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=int32(*_u8(a,uint32(q)+4))
if bb&64!=0{goto n
}
bc= *_i32(a,uint32(q))
ah=bc-1
*_i32(a,uint32(q))=ah
if ah!=0{goto n
}
Fn11415(m,q)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
n:if g==0{goto f
}
be=int32(*_u8(a,uint32(g)+4))
if be&64!=0{goto f
}
bf= *_i32(a,uint32(g))
ai=bf-1
*_i32(a,uint32(g))=ai
if ai!=0{goto f
}
Fn11415(m,g)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto f
Z:a2= *_i32(a,uint32(n))
p=a2
g=0
goto m
aa:z=Fn13649(m,n)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if z!=0{p=z
g=z
goto m
}
c=h
goto b
aq:Z=8787396
goto as
ae:e=8879606
goto d
ad:e=8905609
goto d
al:base.Wasm_trap_unreachable()
for{}
ar:e=8524527
goto d
ap:e=9023364
goto d
ao:e=9017202
goto d
ai:e=8423666
goto d
an:e=8952703
goto d
am:e=8952984
goto d
ak:e=8987399
goto d
ah:e=8850815
goto d
ag:e=8524692
goto d
af:e=8482294
goto d
aj:aX= *_i32(a,uint32(X))
aY= *_i32(a,uint32(aX)+16)
aZ= *_i32(a,uint32(aY)+4)
e=aZ+20
goto d
ab:W= *_i32(a,uint32(n))
aW=int32(*_u8(a,uint32(W)+16))
X=W+8
Y=aW
goto ac
at:af=1
goto aw
ax: *_i32(a,uint32(b)+100)=p
*_i32(a,uint32(b)+96)=l4
Fn13880(m,8760356,b+96)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if g==0{c=h
goto b
}
a5=int32(*_u8(a,uint32(g)+4))
if a5&64!=0{c=h
goto b
}
a6= *_i32(a,uint32(g))
ag=a6-1
*_i32(a,uint32(g))=ag
if ag!=0{c=h
goto b
}
Fn11415(m,g)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
c=h
goto b
S:ak=int32(*_u8(a,uint32(v)+8))
if ak==10{goto ay
}
r=v
am=ak
az:if am&255!=4{goto aA
}
aB= *_i64(a,uint32(r))
if aB<0{goto aB
}
*_i64(a,uint32(k)+32)=aB
*_i64(a,uint32(k)+24)=0
goto T
ay:al= *_i32(a,uint32(v))
bh=int32(*_u8(a,uint32(al)+16))
r=al+8
am=bh
goto az
aA:an=int32(*_u8(a,uint32(r)+8))
if an==10{goto aC
}
ap=r
aq=an
aD:switch aq&255-2{case 0:goto aE
case 1:goto aF
case 2:goto aG
case 3:goto aH
case 4:goto aI
case 5:goto aJ
case 6:goto aK
case 7:goto aL
case 8,9,13,15:goto aM
case 10:goto aN
case 11:goto aO
case 12:goto aP
case 14:goto aQ
case 16:goto aR
case 17:goto aS
default:ar=8793884
}
aT:f=ar
e: *_i32(a,uint32(b)+52)=f
*_i32(a,uint32(b)+48)=l4
Fn13878(m,8753352,b+48)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
c=l
goto b
aR:ar=8787396
goto aT
aF:f=8879606
goto e
aE:f=8905609
goto e
aM:base.Wasm_trap_unreachable()
for{}
aS:f=8524527
goto e
aQ:f=9023364
goto e
aP:f=9017202
goto e
aJ:f=8423666
goto e
aO:f=8952703
goto e
aN:f=8952984
goto e
aL:f=8987399
goto e
aI:f=8850815
goto e
aH:f=8524692
goto e
aG:f=8482294
goto e
aK:bj= *_i32(a,uint32(ap))
bk= *_i32(a,uint32(bj)+16)
bl= *_i32(a,uint32(bk)+4)
f=bl+20
goto e
aC:ao= *_i32(a,uint32(r))
bi=int32(*_u8(a,uint32(ao)+16))
ap=ao+8
aq=bi
goto aD
aB: *_i32(a,uint32(b)+32)=l4
Fn13880(m,9434686,b+32)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
c=l
goto b
q:bp=Fn9439(m,b+104)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
s=bp
goto r
s:bt= *(*int32)(unsafe.Add(a,_consts[23]))
if bt==0{goto aU
}
aV:bw= *(*int32)(unsafe.Add(a,_consts[22]))
if uint32(bw)<=1{goto aW
}
aX: *_i32(a,uint32(l0)+8)=2
c=j
goto b
aU: *_i32(a,uint32(b)+8)=l2
bu= *_i32(a,uint32(b)+108)
*_i64(a,uint32(b))=base.I64_extend_i32_s(bu-l1)
Fn10898(m,0,2,8582896,b)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto aV
aW:Fn13803(m,l0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto aX
t:C= *_i32(a,uint32(s))
bB= *_i32(a,uint32(s)+4)
au= *_i32(a,uint32(s)+8)
*_i32(a,uint32(l0)+8)=au
*_i32(a,uint32(l0)+4)=bB
*_i32(a,uint32(l0))=C
if au&65280==0{c=j
goto b
}
bC= *_i32(a,uint32(C))
*_i32(a,uint32(C))=bC+1
c=j
goto b
u:bE=int32(*_u8(a,uint32(w)+17))
if bE&2==0{c=j
goto b
}
aw= *_i32(a,uint32(w)+8)
bF= *_i32(a,uint32(aw)+4)
ax=aw
ay=bF
goto v
w:bV= *_i64(a,uint32(t)+8)
bP= *_i32(a,uint32(t)+16)
*_i32(a,uint32(l0)+8)=bP
*_i64(a,uint32(l0))=bV
Fn11458(m,t)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto g
goto g
}
func Fn10033(m*base.Module,l0 int32,l1 int32){a:=m.M
var aC,bI,b,aD,bJ,f,j,bK,bL,bM,bN,aE,z,k,O,aF int32
var P,bO,aG,aH,aI,bP,bQ,bR,bS,bT,bU,Q,A,aJ,R,bV int32
var aK,S,n,aL,bW,bX,bY,aM,bZ,b0,b1,aN,T,b2,o,c int32
var B,b3,aO,b4,aP,b5,U,C,V,p,b6,b7,b8,aQ,d,b9 int32
var ca,cb,cc,h,cd,ce,cf,cg,ch,ci,aR,cj,W,ck,cl,cm int32
var aS,cn,q,co,cp,cq,aT,cr,X,Y,aU,cs,ct,Z,cu,r int32
var cv,cw,cx,aV,cy,aa,ab,ac,cz,aW,cA,ad,cB,cC,cD,aX int32
var cE,cF,ae,cG,cH,cI,cJ,cK,cL,aY,cM,cN,s,aZ,D,l int32
var af,a0,ag,cO,a1,a2,a3,cP,cQ,cR,cS,cT,cU,ah,E,a4 int32
var ai,cV,a5,aj,t,a6,cW,cX,cY,a7,cZ,c0,c1,a8,ak,F int32
var c2,a9,c3,c4,al,u,c5,c6,c7,i,c8,c9,da,am,db,ba int32
var dc,bb,an,bc,bd,dd,de,be,df,bf,dg,dh,di,dj,e,dk int32
var dl,dm,dn,G,v,ao,bg,ap,do,bh,bi,bj,dp,dq,dr,ds int32
var dt,du,aq,H,bk,ar,dv,bl,as,w,bm,dw,dx,dy,bn,dz int32
var dA,dB,bo,at,dC,dD,bp,bq,dE,dF,dG,dH,dI,br,dJ,dK int32
var dL,g,bs,dM,I,dN,J,dO,K,bt,au,dP,bu,bv,bw,dQ int32
var dR,dS,dT,dU,dV,av,L,bx,aw,dW,by,ax,x,bz,dX,dY int32
var dZ,bA,d0,d1,d2,bB,ay,d3,bC,N,d4,d5,d6,d7,az,d8 int32
var d9,ea int32
var y,eb,ec,ed,bD,aA,bE,ee,aB,bF,bG,ef,bH,eg,eh int64
_,_=cH,dF
aC=0
bI=m.G0
b=bI-32
m.G0=b
aD= *_i32(a,uint32(l0)+4)
bJ= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l1))
j=Fn11470(m,1,16)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL=Fn13254(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(j)+8)=775
*_i32(a,uint32(j))=bL
bN= *_i32(a,uint32(f)+4)
if bN!=0{goto k
}
l:g= *_i32(a,uint32(f))
bs=0
dM=m.G0
I=dM-16
m.G0=I
dN=int32(*_u8(a,uint32(g)))
if dN==123{N=bs
goto f
}
J=Fn37997(m,g)
a=m.M
dO=int32(*_u8(a,uint32(g+J-1)))
if dO!=125{N=bs
goto f
}
K= *(*int32)(unsafe.Add(a,_consts[25]))
if g!=0{goto m
}
dT= *_i32(a,uint32(K))
dU= *_i32(a,uint32(K)+12)
dV=base.I32_rem_u_s(int32(-1237862857),dU)
av=0
L=0
bx=dT+dV<<2
n:aw=0
dW= *_i32(a,uint32(bx))
by= *_i32(a,uint32(dW))
if by==aw{ay=aw
goto g
}
ax=by
o:x= *_i32(a,uint32(ax))
bz= *_i32(a,uint32(x)+12)
if g==0{goto p
}
if bz==1{goto b
}
dY= *_i32(a,uint32(x)+8)
if av!=dY{goto b
}
dZ=int32(*_u8(a,uint32(L)))
bA= *_i32(a,uint32(x)+4)
d0=int32(*_u8(a,uint32(bA)))
if dZ!=d0{goto b
}
d1=Fn37983(m,L,bA,av)
a=m.M
if d1!=0{goto b
}
q:d2= *_i32(a,uint32(x))
*_i32(a,uint32(I+12))=d2
ay=1
g:d3= *_i32(a,uint32(I)+12)
if ay!=0{goto r
}
bC=0
s:N=bC
f:m.G0=I+16
if N!=0{goto t
}
d7= *_i32(a,uint32(f))
az=d7
u:d8=Fn37997(m,az)
a=m.M
Fn11557(m,bJ,az,d8,j)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
Fn11415(m,j)
a=m.M
ea=m.ExcPending
if ea==0{m.G0=b+32
return
}
a:return
k:aE=0
*_i32(a,uint32(b)+20)=aE
z= *_i32(a,uint32(aD)+16)
k= *_i32(a,uint32(f))
O=Fn37997(m,k)
a=m.M
if k!=0{goto v
}
bS= *_i32(a,uint32(z))
bT= *_i32(a,uint32(z)+12)
bU=base.I32_rem_u_s(int32(-1237862857),bT)
Q=0
A=aE
aJ=bS+bU<<2
w:R=0
bV= *_i32(a,uint32(aJ))
aK= *_i32(a,uint32(bV))
if aK==R{T=R
goto h
}
S=aK
x:n= *_i32(a,uint32(S))
aL= *_i32(a,uint32(n)+12)
if k==0{goto y
}
if aL==1{goto c
}
bX= *_i32(a,uint32(n)+8)
if Q!=bX{goto c
}
bY=int32(*_u8(a,uint32(A)))
aM= *_i32(a,uint32(n)+4)
bZ=int32(*_u8(a,uint32(aM)))
if bY!=bZ{goto c
}
b0=Fn37983(m,A,aM,Q)
a=m.M
if b0!=0{goto c
}
z:b1= *_i32(a,uint32(n))
*_i32(a,uint32(b+20))=b1
T=1
h:if T==0{goto A
}
b2= *_i32(a,uint32(b)+20)
o=b2
B:c= *_i32(a,uint32(f)+4)
B=Fn11470(m,1,16)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
aO=Fn13254(m)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(B)+8)=775
*_i32(a,uint32(B))=aO
aP= *_i32(a,uint32(c)+8)
b5= *_i32(a,uint32(aP))
if b5!=0{goto C
}
D:Fn11557(m,j,8596392,8,B)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
Fn11415(m,B)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
s= *_i32(a,uint32(f)+4)
aZ=0
*_i32(a,uint32(b)+28)=aZ
D= *_i32(a,uint32(aD)+16)
l= *_i32(a,uint32(f))
af=Fn37997(m,l)
a=m.M
if l!=0{goto E
}
cS= *_i32(a,uint32(D))
cT= *_i32(a,uint32(D)+12)
cU=base.I32_rem_u_s(int32(-1237862857),cT)
ah=0
E=aZ
a4=cS+cU<<2
F:ai=0
cV= *_i32(a,uint32(a4))
a5= *_i32(a,uint32(cV))
if a5==ai{ak=ai
goto i
}
aj=a5
G:t= *_i32(a,uint32(aj))
a6= *_i32(a,uint32(t)+12)
if l==0{goto H
}
if a6==1{goto d
}
cX= *_i32(a,uint32(t)+8)
if ah!=cX{goto d
}
cY=int32(*_u8(a,uint32(E)))
a7= *_i32(a,uint32(t)+4)
cZ=int32(*_u8(a,uint32(a7)))
if cY!=cZ{goto d
}
c0=Fn37983(m,E,a7,ah)
a=m.M
if c0!=0{goto d
}
I:c1= *_i32(a,uint32(t))
*_i32(a,uint32(b+28))=c1
ak=1
i:if ak==0{goto J
}
K:F=Fn11470(m,1,16)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
a9=Fn13254(m)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
*_i32(a,uint32(F)+8)=775
*_i32(a,uint32(F))=a9
c4= *_i32(a,uint32(s)+24)
if c4!=0{goto L
}
M:Fn11557(m,j,8574820,5,F)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
Fn11415(m,F)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
goto l
v:if O==0{goto N
}
aF=5381
P=k
O:bO=int32(*_i8(a,uint32(P)))
aG=bO^aF*33
aH=P+1
if uint32(aH)<uint32(k+O){aF=aG
P=aH
goto O
}
aI=aG
P:bP= *_i32(a,uint32(z))
bQ= *_i32(a,uint32(z)+12)
bR=base.I32_rem_u_s(aI,bQ)
Q=O
A=k
aJ=bP+bR<<2
goto w
N:aI=5381
goto P
Q:T=R
goto h
c:aN= *_i32(a,uint32(S)+8)
if aN!=0{S=aN
goto x
}
goto Q
y:if aL==0{goto c
}
bW= *_i32(a,uint32(n)+4)
if bW==A{goto z
}
goto c
A: *_i32(a,uint32(b)+20)=0
o=aC
goto B
C:U=aP
C=16
V=aC
y=0
R:p=base.I32_wrap_i64(y)
b6= *_i32(a,uint32(U))
if uint32(p)<uint32(b6){goto S
}
aQ=0
T:if aQ!=0{goto U
}
V:bH=y+1
aY= *_i32(a,uint32(c)+8)
eg=int64(*_u32(a,uint32(aY)))
if uint64(bH)<uint64(eg){U=aY
C=C+272
V=V+1
y=bH
goto R
}
goto D
S:b7= *_i32(a,uint32(U)+4)
b8=int32(*_u8(a,uint32(b7+int32(uint32(p)>>3))))
aQ=b8&(int32(1)<<(uint(p&7)%32))
goto T
U:d=Fn11470(m,1,16)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca=Fn13254(m)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
*_i32(a,uint32(d)+8)=775
*_i32(a,uint32(d))=ca
Fn11550(m,d,8471476,8,y)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
h=p*272
cd= *_i32(a,uint32(c)+16)
eb=int64(*_u32(a,uint32(h+cd)+8))
Fn11550(m,d,9007045,6,eb)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf= *_i32(a,uint32(c)+16)
ec=int64(*_u32(a,uint32(cf+h)))
Fn11550(m,d,8471518,10,ec)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *_i32(a,uint32(c)+16)
ed=int64(*_u32(a,uint32(ch+h)+4))
Fn11550(m,d,9007052,8,ed)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if o!=0{goto W
}
bD=0
X:Fn11550(m,d,8501351,3,bD)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
q=Fn11470(m,1,16)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp=Fn13254(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*_i32(a,uint32(q)+8)=775
*_i32(a,uint32(q))=cp
aT= *_i32(a,uint32(c)+16)
cr= *_i32(a,uint32(aT+h)+12)
if cr!=0{goto Y
}
Z:Fn11557(m,d,8454022,3,q)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
r=Fn11470(m,1,16)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw=Fn13254(m)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
*_i32(a,uint32(r)+8)=775
*_i32(a,uint32(r))=cw
aV= *_i32(a,uint32(c)+16)
cy= *_i32(a,uint32(aV+h)+12)
if cy!=0{goto aa
}
ab:Fn11557(m,d,8501347,7,r)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH=Fn13303(m,aO,y,d)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
Fn11415(m,r)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
Fn11415(m,q)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
Fn11415(m,d)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
goto V
W:aR= *_i32(a,uint32(o)+12)
cj= *_i32(a,uint32(c)+20)
W=(cj+1)*p
ck= *_i32(a,uint32(aR))
if uint32(W)<uint32(ck){goto ac
}
aS=0
ad:bD=base.I64_extend_i32_s(aS)
goto X
ac:cl= *_i32(a,uint32(aR)+4)
cm=int32(*_u8(a,uint32(cl+int32(uint32(W)>>3))))
aS=cm&(int32(1)<<(uint(W&7)%32))
goto ad
Y:X=C
Y=aT
aA=0
ae:aU= *_i32(a,uint32(X+Y))
if aU!=0{goto af
}
Z=Y
ag:bE=aA+1
ee=int64(*_u32(a,uint32(Z+h)+12))
if uint64(bE)<uint64(ee){X=X+4
Y=Z
aA=bE
goto ae
}
goto Z
af:Fn11558(m,q,aA,base.I64_extend_i32_s(aU))
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct= *_i32(a,uint32(c)+16)
Z=ct
goto ag
aa:aa=C
ab=aV
ac=1
aB=0
ah:cz= *_i32(a,uint32(aa+ab))
if cz!=0{goto ai
}
ae=ab
aj:bG=aB+1
ef=int64(*_u32(a,uint32(ae+h)+12))
if uint64(bG)<uint64(ef){aa=aa+4
ab=ae
ac=ac+1
aB=bG
goto ah
}
goto ab
ai:if o!=0{goto ak
}
bF=0
al:Fn11558(m,r,aB,bF)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
cF= *_i32(a,uint32(c)+16)
ae=cF
goto aj
ak:aW= *_i32(a,uint32(o)+12)
cA= *_i32(a,uint32(c)+20)
ad=ac+V*(cA+1)
cB= *_i32(a,uint32(aW))
if uint32(ad)<uint32(cB){goto am
}
aX=0
an:bF=base.I64_extend_i32_s(aX)
goto al
am:cC= *_i32(a,uint32(aW)+4)
cD=int32(*_u8(a,uint32(cC+int32(uint32(ad)>>3))))
aX=cD&(int32(1)<<(uint(ad&7)%32))
goto an
E:if af==0{goto ao
}
a0=5381
ag=l
ap:cO=int32(*_i8(a,uint32(ag)))
a1=cO^a0*33
a2=ag+1
if uint32(a2)<uint32(l+af){a0=a1
ag=a2
goto ap
}
a3=a1
aq:cP= *_i32(a,uint32(D))
cQ= *_i32(a,uint32(D)+12)
cR=base.I32_rem_u_s(a3,cQ)
ah=af
E=l
a4=cP+cR<<2
goto F
ao:a3=5381
goto aq
ar:ak=ai
goto i
d:a8= *_i32(a,uint32(aj)+8)
if a8!=0{aj=a8
goto G
}
goto ar
H:if a6==0{goto d
}
cW= *_i32(a,uint32(t)+4)
if cW==E{goto I
}
goto d
J: *_i32(a,uint32(b)+28)=0
goto K
L:al=0
as:u=Fn11470(m,1,16)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6=Fn13254(m)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
*_i32(a,uint32(u)+8)=775
*_i32(a,uint32(u))=c6
i=Fn11470(m,1,16)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
c9=Fn13254(m)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
*_i32(a,uint32(i)+8)=775
*_i32(a,uint32(i))=c9
am=al<<2
db= *_i32(a,uint32(s)+32)
ba= *_i32(a,uint32(am+db))
dc= *_i32(a,uint32(ba))
if dc!=0{goto at
}
au:Fn11557(m,i,8827907,4,u)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
di= *_i32(a,uint32(b)+28)
if di!=0{goto av
}
Fn11550(m,i,8501351,3,0)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
aw:dF=Fn13301(m,a9,i)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
Fn11415(m,i)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
Fn11415(m,u)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
br=al+1
dJ= *_i32(a,uint32(s)+24)
if uint32(br)<uint32(dJ){al=br
goto as
}
goto M
at:bb=0
an=bb
bc=ba
bd=bb
ax:dd= *_i32(a,uint32(bc)+8)
eh=int64(*_u32(a,uint32(dd+an)))
Fn11565(m,u,eh)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
be=bd+1
df= *_i32(a,uint32(s)+32)
bf= *_i32(a,uint32(df+am))
dg= *_i32(a,uint32(bf))
if uint32(be)<uint32(dg){an=an+4
bc=bf
bd=be
goto ax
}
goto au
av:dj=0
e=Fn38022(m,20)
a=m.M
*_u8(a,uint32(e)+16)=uint8(dj)
*_i64(a,uint32(e)+8)=4294967296
*_i64(a,uint32(e))=0
dk= *_i32(a,uint32(s)+32)
dl= *_i32(a,uint32(dk+am))
Fn10016(m,dl,e)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn= *_i32(a,uint32(b)+28)
G= *_i32(a,uint32(dn)+8)
v= *_i32(a,uint32(e)+8)
ao= *_i32(a,uint32(e))
if v!=0{goto ay
}
ds= *_i32(a,uint32(G))
dt= *_i32(a,uint32(G)+12)
du=base.I32_rem_u_s(int32(-1237862857),dt)
aq=0
H=0
bk=ds+du<<2
az:ar=0
dv= *_i32(a,uint32(bk))
bl= *_i32(a,uint32(dv))
if bl==ar{at=ar
goto j
}
as=bl
aA:w= *_i32(a,uint32(as))
bm= *_i32(a,uint32(w)+12)
if v==0{goto aB
}
if bm==1{goto e
}
dx= *_i32(a,uint32(w)+8)
if aq!=dx{goto e
}
dy=int32(*_u8(a,uint32(H)))
bn= *_i32(a,uint32(w)+4)
dz=int32(*_u8(a,uint32(bn)))
if dy!=dz{goto e
}
dA=Fn37983(m,H,bn,aq)
a=m.M
if dA!=0{goto e
}
aC:dB= *_i32(a,uint32(w))
*_i32(a,uint32(b+24))=dB
at=1
j:Fn11550(m,i,8501351,3,base.I64_extend_i32_s(at))
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
dD= *_i32(a,uint32(e)+12)
bp=dD-1
*_i32(a,uint32(e)+12)=bp
if bp==0{goto aD
}
aE:goto aw
ay:if ao==0{goto aF
}
bg=5381
ap=v
aG:do=int32(*_i8(a,uint32(ap)))
bh=do^bg*33
bi=ap+1
if uint32(bi)<uint32(v+ao){bg=bh
ap=bi
goto aG
}
bj=bh
aH:dp= *_i32(a,uint32(G))
dq= *_i32(a,uint32(G)+12)
dr=base.I32_rem_u_s(bj,dq)
aq=ao
H=v
bk=dp+dr<<2
goto az
aF:bj=5381
goto aH
aI:at=ar
goto j
e:bo= *_i32(a,uint32(as)+8)
if bo!=0{as=bo
goto aA
}
goto aI
aB:if bm==0{goto e
}
dw= *_i32(a,uint32(w)+4)
if dw==H{goto aC
}
goto e
aD:bq= *_i32(a,uint32(e)+8)
if bq!=0{goto aJ
}
aK:Fn38023(m,e)
a=m.M
goto aE
aJ:Fn38023(m,bq)
a=m.M
goto aK
m:if J==0{goto aL
}
bt=5381
au=g
aM:dP=int32(*_i8(a,uint32(au)))
bu=dP^bt*33
bv=au+1
if uint32(bv)<uint32(g+J){bt=bu
au=bv
goto aM
}
bw=bu
aN:dQ= *_i32(a,uint32(K))
dR= *_i32(a,uint32(K)+12)
dS=base.I32_rem_u_s(bw,dR)
av=J
L=g
bx=dQ+dS<<2
goto n
aL:bw=5381
goto aN
aO:ay=aw
goto g
b:bB= *_i32(a,uint32(ax)+8)
if bB!=0{ax=bB
goto o
}
goto aO
p:if bz==0{goto b
}
dX= *_i32(a,uint32(x)+4)
if dX==L{goto q
}
goto b
r:bC=d3
goto s
t:d4= *_i32(a,uint32(f))
*_i32(a,uint32(b)+4)=d4
*_i32(a,uint32(b))=N+20
d5=Fn9949(m,8607260,b)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
az=d5
goto u
}
func Fn10036(m*base.Module,l0 int32){a:=m.M
var bV,b,y,bW,bX,bY,bZ,ay,r,az,P,aA,z,aB,aC,aD int32
var b0,b1,s,aE,i,aF,b2,aG,b3,j,aH,b4,aI,b5,k,aJ int32
var b6,aK,b7,aL,aM,d,b8,c,b9,ca,aN,cb,A,Q,aO,R int32
var cc,aP,aQ,aR,cd,ce,cf,cg,ch,ci,S,B,aS,T,cj,aT int32
var U,t,aU,ck,cl,cm,aV,cn,co,cp,aW,V,cq,C,W,aX int32
var X,cr,aY,aZ,a0,cs,ct,cu,cv,cw,cx,Y,D,a1,Z,cy int32
var a2,aa,u,a3,cz,cA,cB,a4,cC,cD,cE,a5,ab,a6,l,cF int32
var cG,a7,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,n,a8,cR,cS int32
var cT,a9,cU,f,cV,o,cW,ac,h,cX,ba,cY,v,cZ,c0,ad int32
var bb,bc,c1,bd,be,E,w,c2,c3,c4,c5,c6,c7,bf,c8,bg int32
var c9,da,db,bh,F,ae,dc,dd,bi,bj,bk,G,bl,bm,de,bn int32
var af,ag,bo,bp,bq,br,df,dg,p,dh,bs,bt,ah,H,di,ai int32
var bu,bv,bw,bx,aj,by,I,dj,bz,dk,dl,dm,dn,do,ak,al int32
var am,bA,dp,an,bB,dq,ao,dr,g,ds,J,ap,bC,aq,dt,bD int32
var bE,bF,du,dv,dw,dx,dy,dz,ar,K,bG,as,dA,bH,at,x int32
var bI,dB,dC,dD,bJ,dE,dF,dG,bK,au,dH,dI,dJ,dK,e,av int32
var dL,dM,bL,dN,bM,dO,bN,bO,dP,dQ,dR,dS,dT,dU,q,dV int32
var L,N,dW,aw,bP,bQ,bR,bS,ax,bT,O,dX,bU,dY,dZ,d0 int32
var d1,d2 int32
var d3,d4 int64
_,_=cO,dS
bV=m.G0
b=bV-1056
m.G0=b
y= *_i32(a,uint32(l0)+12)
bW= *_i32(a,uint32(y)+68)
bX= *_i32(a,uint32(l0))
Fn10026(m,b+1032,y)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *_i32(a,uint32(b)+1048)
switch bZ-1{case 0:goto w
default:case 2:goto x
}
k:b1=63
*_u8(a,uint32(b))=uint8(b1)
s=1
e:aE=0
*_u8(a,uint32(s+b))=uint8(aE)
i= *_i32(a,uint32(b)+1032)
if i==aE{goto f
}
aF= *_i32(a,uint32(i)+4)
if aF&64!=0{goto f
}
b2= *_i32(a,uint32(i))
aG=b2-1
*_i32(a,uint32(i))=aG
if aG!=0{goto f
}
if aF&128!=0{goto y
}
Fn11415(m,i)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
f:j= *_i32(a,uint32(b)+1036)
if j==0{goto g
}
aH= *_i32(a,uint32(j)+4)
if aH&64!=0{goto g
}
b4= *_i32(a,uint32(j))
aI=b4-1
*_i32(a,uint32(j))=aI
if aI!=0{goto g
}
if aH&128!=0{goto z
}
Fn11415(m,j)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
g:k= *_i32(a,uint32(b)+1040)
if k==0{goto h
}
aJ= *_i32(a,uint32(k)+4)
if aJ&64!=0{goto h
}
b6= *_i32(a,uint32(k))
aK=b6-1
*_i32(a,uint32(k))=aK
if aK!=0{goto h
}
if aJ&128!=0{goto A
}
Fn11415(m,k)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
h:aL= *_i32(a,uint32(y)+104)
aM=28
d=base.I32_div_s(bX-bW,aM)
b8=m.G0
c=b8-32
m.G0=c
*_i32(a,uint32(c)+24)=0
b9=Fn10018(m,aL,c+aM)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9==0{goto i
}
aN= *_i32(a,uint32(c)+28)
cb= *_i32(a,uint32(aN)+20)
if cb==0{goto i
}
A= *_i32(a,uint32(aN)+8)
Q=Fn37997(m,b)
a=m.M
if b!=0{goto B
}
cg= *_i32(a,uint32(A))
ch= *_i32(a,uint32(A)+12)
ci=base.I32_rem_u_s(int32(-1237862857),ch)
S=0
B=0
aS=cg+ci<<2
C:T=0
cj= *_i32(a,uint32(aS))
aT= *_i32(a,uint32(cj))
if aT==T{V=T
goto l
}
U=aT
D:t= *_i32(a,uint32(U))
aU= *_i32(a,uint32(t)+12)
if b==0{goto E
}
if aU==1{goto b
}
cl= *_i32(a,uint32(t)+8)
if S!=cl{goto b
}
cm=int32(*_u8(a,uint32(B)))
aV= *_i32(a,uint32(t)+4)
cn=int32(*_u8(a,uint32(aV)))
if cm!=cn{goto b
}
co=Fn37983(m,B,aV,S)
a=m.M
if co!=0{goto b
}
F:cp= *_i32(a,uint32(t))
*_i32(a,uint32(c+24))=cp
V=1
l:if V==0{goto i
}
cq= *_i32(a,uint32(c)+28)
C= *_i32(a,uint32(cq)+16)
W=Fn37997(m,b)
a=m.M
if b!=0{goto G
}
cv= *_i32(a,uint32(C))
cw= *_i32(a,uint32(C)+12)
cx=base.I32_rem_u_s(int32(-1237862857),cw)
Y=0
D=0
a1=cv+cx<<2
H:Z=0
cy= *_i32(a,uint32(a1))
a2= *_i32(a,uint32(cy))
if a2==Z{ab=Z
goto m
}
aa=a2
I:u= *_i32(a,uint32(aa))
a3= *_i32(a,uint32(u)+12)
if b==0{goto J
}
if a3==1{goto c
}
cA= *_i32(a,uint32(u)+8)
if Y!=cA{goto c
}
cB=int32(*_u8(a,uint32(D)))
a4= *_i32(a,uint32(u)+4)
cC=int32(*_u8(a,uint32(a4)))
if cB!=cC{goto c
}
cD=Fn37983(m,D,a4,Y)
a=m.M
if cD!=0{goto c
}
K:cE= *_i32(a,uint32(u))
*_i32(a,uint32(c+20))=cE
ab=1
m:if ab==0{goto L
}
M:cQ= *_i32(a,uint32(c)+24)
n= *_i32(a,uint32(cQ)+4)
if d==0{goto n
}
a8= *_i32(a,uint32(n)+4)
cR= *_i32(a,uint32(a8))
if uint32(d)<uint32(cR){goto N
}
a9=0
O:if a9==0{goto n
}
cU=m.G0
f=cU-32
m.G0=f
cV= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(f)+24)=cV
d3= *(*int64)(unsafe.Add(a,_consts[27]))
*_i64(a,uint32(f)+16)=d3
d4= *(*int64)(unsafe.Add(a,_consts[28]))
*_i64(a,uint32(f)+8)=d4
o= *(*int32)(unsafe.Add(a,_consts[29]))
cW= *(*int32)(unsafe.Add(a,_consts[30]))
ac= *_i32(a,uint32(cW)+4)
h= *_i32(a,uint32(o)+4)
if uint32(ac)<uint32(h){goto P
}
ba=ac+32
*_i32(a,uint32(o)+4)=ba
cY= *_i32(a,uint32(o)+8)
v=Fn38025(m,cY,ba<<2)
a=m.M
*_i32(a,uint32(o)+8)=v
cZ= *(*int32)(unsafe.Add(a,_consts[31]))
if uint32(h)<uint32(cZ){goto Q
}
R:bd= *_i32(a,uint32(o)+4)
if uint32(bd)<=uint32(h){E=v
goto j
}
be=(bd-h)<<2
if be==0{E=v
goto j
}
base.MemoryFill(m,v+h<<2,int32(0),be)
E=v
j:w= *_i32(a,uint32(E+ac<<2))
if w!=0{goto S
}
T:m.G0=f+32
Fn10023(m,y)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
n:bg= *_i32(a,uint32(n)+8)
c9= *_i32(a,uint32(bg))
if uint32(d)<uint32(c9){goto U
}
bh=0
V:if bh==0{goto i
}
F= *(*int32)(unsafe.Add(a,_consts[30]))
ae= *_i32(a,uint32(F)+4)
if ae!=0{goto W
}
bi=0
X:bj= -1
bk= *(*int32)(unsafe.Add(a,_consts[32]))
G= *_i32(a,uint32(bk+ae<<2))
if G==bj{ao=bj
goto o
}
bl= *_i32(a,uint32(n)+16)
bm=bl+G*272
de= *_i32(a,uint32(bm)+12)
if de==0{goto Y
}
bn=G
af=16
ag=0
bo=bm
bp=F
bq=bk
br=bl
Z:df= *_i32(a,uint32(af+bo))
if d==df{goto aa
}
ak=bp
al=bq
am=br
ab:bA=ag+1
dp= *_i32(a,uint32(ak)+4)
an= *_i32(a,uint32(al+dp<<2))
bB=am+an*272
dq= *_i32(a,uint32(bB)+12)
if uint32(bA)<uint32(dq){bn=an
af=af+4
ag=bA
bo=bB
bp=ak
bq=al
br=am
goto Z
}
ao=an
o:dr= *_i32(a,uint32(bi)+24)
*_i32(a,uint32(c)+8)=dr
*_i32(a,uint32(c)+4)=ao
*_i32(a,uint32(c))=d
g=Fn9949(m,9094975,c)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[33]))
ap=Fn37997(m,g)
a=m.M
if g!=0{goto ac
}
dx= *_i32(a,uint32(J))
dy= *_i32(a,uint32(J)+12)
dz=base.I32_rem_u_s(int32(-1237862857),dy)
ar=0
K=0
bG=dx+dz<<2
ad:as=0
dA= *_i32(a,uint32(bG))
bH= *_i32(a,uint32(dA))
if bH==as{au=as
goto p
}
at=bH
ae:x= *_i32(a,uint32(at))
bI= *_i32(a,uint32(x)+12)
if g==0{goto af
}
if bI==1{goto d
}
dC= *_i32(a,uint32(x)+8)
if ar!=dC{goto d
}
dD=int32(*_u8(a,uint32(K)))
bJ= *_i32(a,uint32(x)+4)
dE=int32(*_u8(a,uint32(bJ)))
if dD!=dE{goto d
}
dF=Fn37983(m,K,bJ,ar)
a=m.M
if dF!=0{goto d
}
ag:dG= *_i32(a,uint32(x))
*_i32(a,uint32(c+16))=dG
au=1
p:if au==0{goto ah
}
ai:Fn38023(m,g)
a=m.M
dU= *_i32(a,uint32(c)+20)
q= *_i32(a,uint32(dU)+12)
dV= *_i32(a,uint32(n)+20)
L=(dV+1)*d
N= *_i32(a,uint32(q))
if uint32(L)<uint32(N){goto q
}
dW=int32(*_u8(a,uint32(q)+8))
if dW==0{goto q
}
aw=L+1
bP=3
bQ=7
bR=0
bS=int32(uint32(aw)>>(uint(bP)%32))+base.B2i32(aw&bQ!=bR)
ax=int32(uint32(N)>>(uint(bP)%32))+base.B2i32(N&bQ!=bR)
if bS!=ax{goto aj
}
ak: *_i32(a,uint32(q))=aw
q:dX= *_i32(a,uint32(q)+4)
bU=dX+int32(uint32(L)>>3)
dY=int32(*_u8(a,uint32(bU)))
dZ=int32(int64(dY)|int64(int32(1)<<(uint(L&7)%32)))
*_u8(a,uint32(bU))=uint8(dZ)
d0= *(*int32)(unsafe.Add(a,_consts[32]))
d1= *(*int32)(unsafe.Add(a,_consts[30]))
d2= *_i32(a,uint32(d1)+4)
*_i32(a,uint32(d0+d2<<2))=d
i:m.G0=c+32
m.G0=b+1056
return
a:return
x:az= *_i32(a,uint32(b)+1040)
P= *_i32(a,uint32(az)+16)
aA= *_i32(a,uint32(b)+1032)
z= *_i32(a,uint32(aA)+16)
aB=P+z
if uint32(aB-1022)<4294966271{goto k
}
if z!=0{goto al
}
am:aC=aB+2
aD=z+b
b0=15917
*_u16(a,uint32(aD))=uint16(b0)
if P==0{s=aC
goto e
}
base.MemoryCopy(m,aD+2,az+20,P)
s=aC
goto e
w:ay= *_i32(a,uint32(b)+1040)
r= *_i32(a,uint32(ay)+16)
if uint32(r-1024)<4294966271{goto k
}
if r==0{s=r
goto e
}
base.MemoryCopy(m,b,ay+20,r)
s=r
goto e
al:base.MemoryCopy(m,b,aA+20,z)
goto am
y:Fn38023(m,i)
a=m.M
goto f
z:Fn38023(m,j)
a=m.M
goto g
A:Fn38023(m,k)
a=m.M
goto h
B:if Q==0{goto an
}
aO=5381
R=b
ao:cc=int32(*_i8(a,uint32(R)))
aP=cc^aO*33
aQ=R+1
if uint32(aQ)<uint32(b+Q){aO=aP
R=aQ
goto ao
}
aR=aP
ap:cd= *_i32(a,uint32(A))
ce= *_i32(a,uint32(A)+12)
cf=base.I32_rem_u_s(aR,ce)
S=Q
B=b
aS=cd+cf<<2
goto C
an:aR=5381
goto ap
aq:V=T
goto l
b:aW= *_i32(a,uint32(U)+8)
if aW!=0{U=aW
goto D
}
goto aq
E:if aU==0{goto b
}
ck= *_i32(a,uint32(t)+4)
if ck==B{goto F
}
goto b
G:if W==0{goto ar
}
aX=5381
X=b
as:cr=int32(*_i8(a,uint32(X)))
aY=cr^aX*33
aZ=X+1
if uint32(aZ)<uint32(b+W){aX=aY
X=aZ
goto as
}
a0=aY
at:cs= *_i32(a,uint32(C))
ct= *_i32(a,uint32(C)+12)
cu=base.I32_rem_u_s(a0,ct)
Y=W
D=b
a1=cs+cu<<2
goto H
ar:a0=5381
goto at
au:ab=Z
goto m
c:a5= *_i32(a,uint32(aa)+8)
if a5!=0{aa=a5
goto I
}
goto au
J:if a3==0{goto c
}
cz= *_i32(a,uint32(u)+4)
if cz==D{goto K
}
goto c
L:a6= *_i32(a,uint32(c)+24)
l=Fn38022(m,16)
a=m.M
cF=Fn37993(m,b)
a=m.M
*_i32(a,uint32(l)+4)=a6
*_i32(a,uint32(l))=cF
cG=Fn9884(m,128,0)
a=m.M
*_i32(a,uint32(l)+8)=cG
a7= *_i32(a,uint32(a6)+4)
cH= *_i32(a,uint32(a7)+20)
cI= *_i32(a,uint32(a7)+8)
cJ= *_i32(a,uint32(cI))
cK=Fn9934(m,(cH+1)*cJ)
a=m.M
*_i32(a,uint32(l)+12)=cK
*_i32(a,uint32(c)+20)=l
cL= *_i32(a,uint32(c)+28)
cM= *_i32(a,uint32(cL)+16)
cN=Fn37997(m,b)
a=m.M
cO=Fn9887(m,cM,b,cN,l)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
goto M
N:cS= *_i32(a,uint32(a8)+4)
cT=int32(*_u8(a,uint32(cS+int32(uint32(d)>>3))))
a9=cT&(int32(1)<<(uint(d&7)%32))
goto O
P:cX= *_i32(a,uint32(o)+8)
E=cX
goto j
Q:c0= *(*int32)(unsafe.Add(a,_consts[32]))
ad=c0+h<<2
bb=h
av: *_i32(a,uint32(ad))= -1
bc=bb+1
c1= *(*int32)(unsafe.Add(a,_consts[31]))
if uint32(bc)<uint32(c1){ad=ad+4
bb=bc
goto av
}
goto R
S:c2= *_i32(a,uint32(w)+8)
if c2!=0{goto aw
}
ax:bf= *_i32(a,uint32(w)+8)
if bf!=0{goto ay
}
az:Fn38023(m,w)
a=m.M
goto T
aw:Fn10016(m,w,f+8)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4= *_i32(a,uint32(f)+16)
c5= *_i32(a,uint32(f)+8)
Fn10019(m,aL,b,c4,c5)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
c7= *_i32(a,uint32(f)+16)
Fn38023(m,c7)
a=m.M
goto ax
ay:Fn38023(m,bf)
a=m.M
goto az
U:da= *_i32(a,uint32(bg)+4)
db=int32(*_u8(a,uint32(da+int32(uint32(d)>>3))))
bh=db&(int32(1)<<(uint(d&7)%32))
goto V
W:dc= *_i32(a,uint32(F)+12)
dd= *_i32(a,uint32(F)+8)
bi=dc+dd*(ae-1)
goto X
Y:ao=G
goto o
aa:dg= *_i32(a,uint32(c)+20)
p= *_i32(a,uint32(dg)+12)
dh= *_i32(a,uint32(n)+20)
bs=1
bt=ag+(dh+bs)*bn
ah=bt+bs
H= *_i32(a,uint32(p))
if uint32(ah)<uint32(H){goto r
}
di=int32(*_u8(a,uint32(p)+8))
if di==0{goto r
}
ai=bt+2
bu=3
bv=7
bw=0
bx=int32(uint32(ai)>>(uint(bu)%32))+base.B2i32(ai&bv!=bw)
aj=int32(uint32(H)>>(uint(bu)%32))+base.B2i32(H&bv!=bw)
if bx!=aj{goto aA
}
aB: *_i32(a,uint32(p))=ai
r:dj= *_i32(a,uint32(p)+4)
bz=dj+int32(uint32(ah)>>3)
dk=int32(*_u8(a,uint32(bz)))
dl=int32(int64(dk)|int64(int32(1)<<(uint(ah&7)%32)))
*_u8(a,uint32(bz))=uint8(dl)
dm= *(*int32)(unsafe.Add(a,_consts[32]))
dn= *_i32(a,uint32(n)+16)
do= *(*int32)(unsafe.Add(a,_consts[30]))
ak=do
al=dm
am=dn
goto ab
aA:by=Fn38024(m,1,bx)
a=m.M
I= *_i32(a,uint32(p)+4)
if H!=0{goto aC
}
if I==0{goto s
}
t:Fn38023(m,I)
a=m.M
s: *_i32(a,uint32(p)+4)=by
goto aB
aC:if I==0{goto s
}
if aj==0{goto t
}
base.MemoryCopy(m,by,I,aj)
goto t
ac:if ap==0{goto aD
}
bC=5381
aq=g
aE:dt=int32(*_i8(a,uint32(aq)))
bD=dt^bC*33
bE=aq+1
if uint32(bE)<uint32(g+ap){bC=bD
aq=bE
goto aE
}
bF=bD
aF:du= *_i32(a,uint32(J))
dv= *_i32(a,uint32(J)+12)
dw=base.I32_rem_u_s(bF,dv)
ar=ap
K=g
bG=du+dw<<2
goto ad
aD:bF=5381
goto aF
aG:au=as
goto p
d:bK= *_i32(a,uint32(at)+8)
if bK!=0{at=bK
goto ae
}
goto aG
af:if bI==0{goto d
}
dB= *_i32(a,uint32(x)+4)
if dB==K{goto ag
}
goto d
ah:dH= *(*int32)(unsafe.Add(a,_consts[29]))
dI= *_i32(a,uint32(dH)+8)
dJ= *(*int32)(unsafe.Add(a,_consts[30]))
dK= *_i32(a,uint32(dJ)+4)
e= *_i32(a,uint32(dI+dK<<2))
if e!=0{goto aH
}
aI:dQ= *(*int32)(unsafe.Add(a,_consts[33]))
dR=Fn37997(m,g)
a=m.M
dS=Fn9887(m,dQ,g,dR,0)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
goto ai
aH:av= *_i32(a,uint32(e))
dL= *_i32(a,uint32(e)+4)
if av!=dL{goto aJ
}
bL=av+32
*_i32(a,uint32(e)+4)=bL
dN= *_i32(a,uint32(e)+8)
bM=Fn38025(m,dN,bL<<2)
a=m.M
*_i32(a,uint32(e)+8)=bM
dO= *_i32(a,uint32(e))
bN=bM
bO=dO
aK: *_i32(a,uint32(bN+bO<<2))=d
dP= *_i32(a,uint32(e))
*_i32(a,uint32(e))=dP+1
goto aI
aJ:dM= *_i32(a,uint32(e)+8)
bN=dM
bO=av
goto aK
aj:bT=Fn38024(m,1,bS)
a=m.M
O= *_i32(a,uint32(q)+4)
if N!=0{goto aL
}
if O==0{goto u
}
v:Fn38023(m,O)
a=m.M
u: *_i32(a,uint32(q)+4)=bT
goto ak
aL:if O==0{goto u
}
if ax==0{goto v
}
base.MemoryCopy(m,bT,O,ax)
goto v
}
func Fn10432(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var t,b,u,X,J,j,K,Y,aT,Z,h,d,aU,aa,ab,v int32
var ac,aV,ad,L,p,aW,ae,af,w,ag,aX,ah,N,g,r,ai int32
var aj,x,ak,al,am,i,an,O,ao,aY,ap,k,e,aZ,y,aq int32
var ar,z,a0,as,at,l,a1,A,au,B,av,a2,aw,ax,q,a3 int32
var P,C,a4,Q,n,ay,D,az,aA,aB,aC,f,aD,R,aE,E int32
var aF,aG,aH,aI,S,T,U,F,aJ,a5,aK,V,s,a6,G,aL int32
var aM,H,a7,aN,aO,o,aP,I,aQ,aR,aS,W,a int32
t=0
if l0==t{a=t
goto a
}
if l1==0{a=t
goto a
}
b=l0+l1
u=l0
j:X=int32(*(*uint8)(unsafe.Add(c,uint32(u))))
if base.B2i32(X!=32)&base.B2i32(X!=9)==0{goto k
}
j=u
l:if uint32(b)<=uint32(j){a=t
goto a
}
K=0
m:Y=K+j
aT=int32(*(*uint8)(unsafe.Add(c,uint32(Y))))
if 9<uint32((aT-48)&255){h=Y
goto n
}
Z=K+1
if b-j!=Z{K=Z
goto m
}
h=b
n:d=0
if j==h{a=d
goto a
}
if h==b{a=d
goto a
}
if h-j!=4{a=d
goto a
}
aU=int32(*(*uint8)(unsafe.Add(c,uint32(h))))
if aU!=45{a=d
goto a
}
if uint32(b)<=uint32(h+1){a=d
goto a
}
aa=l0+l1
ab=aa-h
v=1
o:ac=v+h
aV=int32(*(*uint8)(unsafe.Add(c,uint32(ac))))
if 9<uint32((aV-48)&255){L=v
p=ac
goto p
}
ad=v+1
if ab!=ad{v=ad
goto o
}
L=ab
p=aa
p:if L==1{a=d
goto a
}
if b==p{a=d
goto a
}
if 3<uint32(L){a=d
goto a
}
aW=int32(*(*uint8)(unsafe.Add(c,uint32(p))))
if aW!=45{a=d
goto a
}
if uint32(b)<=uint32(p+1){a=d
goto a
}
ae=l0+l1
af=ae-p
w=1
q:ag=w+p
aX=int32(*(*uint8)(unsafe.Add(c,uint32(ag))))
if 9<uint32((aX-48)&255){N=w
g=ag
goto r
}
ah=w+1
if af!=ah{w=ah
goto q
}
N=af
g=ae
r:if N==1{a=d
goto a
}
if 3<uint32(N){a=d
goto a
}
if g==b{goto s
}
r=int32(*(*uint8)(unsafe.Add(c,uint32(g))))
if uint32(r)<=83{goto t
}
if base.B2i32(r!=116)&base.B2i32(r!=84)!=0{a=d
goto a
}
i=g+1
b:if uint32(b)<=uint32(i){a=d
goto a
}
an=l0+l1
O=0
u:ao=O+i
aY=int32(*(*uint8)(unsafe.Add(c,uint32(ao))))
if 9<uint32((aY-48)&255){k=ao
goto v
}
ap=O+1
if an-i!=ap{O=ap
goto u
}
k=an
v:e=0
if k==i{a=e
goto a
}
if k==b{a=e
goto a
}
if 2<k-i{a=e
goto a
}
aZ=int32(*(*uint8)(unsafe.Add(c,uint32(k))))
if aZ!=58{a=e
goto a
}
y=k+1
if uint32(b)<=uint32(y){l=y
goto d
}
aq=l0+l1
ar=aq+(k^ -1)
z=y
w:a0=int32(*(*uint8)(unsafe.Add(c,uint32(z))))
if 9<uint32((a0-48)&255){l=z
goto d
}
as=1
at=ar-as
if at!=0{ar=at
z=z+as
goto w
}
l=aq
d:if l==b{a=e
goto a
}
if l-y!=2{a=e
goto a
}
a1=int32(*(*uint8)(unsafe.Add(c,uint32(l))))
if a1!=58{a=e
goto a
}
A=l+1
if uint32(b)<=uint32(A){q=A
goto e
}
au=l0+l1
B=A
av=au+(l^ -1)
x:a2=int32(*(*uint8)(unsafe.Add(c,uint32(B))))
if 9<uint32((a2-48)&255){q=B
goto e
}
aw=1
ax=av-aw
if ax!=0{B=B+aw
av=ax
goto x
}
q=au
e:if q==b{goto y
}
a3=int32(*(*uint8)(unsafe.Add(c,uint32(q))))
if a3!=46{n=q
goto c
}
P=q+1
if uint32(b)<=uint32(P){n=P
goto c
}
C=P
z:a4=int32(*(*uint8)(unsafe.Add(c,uint32(C))))
if 10<=uint32((a4-48)&255){n=C
goto c
}
Q=C+1
if uint32(Q)<uint32(b){C=Q
goto z
}
n=Q
c:if uint32(b)<=uint32(n){f=n
goto f
}
ay=l0+l1
D=n
az=ay-n
A:aA=int32(*(*uint8)(unsafe.Add(c,uint32(D))))
if base.B2i32(aA!=32)&base.B2i32(aA!=9)!=0{f=D
goto f
}
aB=1
aC=az-aB
if aC!=0{D=D+aB
az=aC
goto A
}
f=ay
f:if f==b{goto B
}
aD=int32(*(*uint8)(unsafe.Add(c,uint32(f))))
switch aD-43{case 0,2:goto C
case 1:a=e
goto a
default:}
if aD!=90{a=e
goto a
}
R=f+1
if uint32(b)<=uint32(R){S=R
goto g
}
aE=l0+l1-f
E=R
aF=aE-1
D:aG=int32(*(*uint8)(unsafe.Add(c,uint32(E))))
if base.B2i32(aG!=32)&base.B2i32(aG!=9)!=0{S=E
goto g
}
aH=1
aI=aF-aH
if aI!=0{E=E+aH
aF=aI
goto D
}
S=f+aE
g:return base.B2i32(S==b)
a:return a
k:J=u+1
if uint32(J)<uint32(b){u=J
goto j
}
j=J
goto l
s:return base.B2i32(g-j==10)
t:if base.B2i32(r!=9)&base.B2i32(r!=32)!=0{a=d
goto a
}
if uint32(b)<=uint32(g){i=g
goto b
}
ai=l0+l1
aj=ai-g
x=g
E:ak=int32(*(*uint8)(unsafe.Add(c,uint32(x))))
if base.B2i32(ak!=32)&base.B2i32(ak!=9)!=0{i=x
goto b
}
al=1
am=aj-al
if am!=0{aj=am
x=x+al
goto E
}
i=ai
goto b
y:return base.B2i32(b-A==2)
B:return 1
C:if uint32(b)<=uint32(f+1){a=e
goto a
}
T=l0+l1
U=T-f
F=1
F:aJ=f+F
a5=int32(*(*uint8)(unsafe.Add(c,uint32(aJ))))
if 9<uint32((a5-48)&255){V=F
s=aJ
goto G
}
aK=F+1
if U!=aK{F=aK
goto F
}
V=U
s=f+U
G:switch V-1{case 0,3:a=e
goto a
default:}
if 5<uint32(V){a=e
goto a
}
if b==s{goto H
}
a6=int32(*(*uint8)(unsafe.Add(c,uint32(s))))
if a6!=58{a=e
goto a
}
G=s+1
if uint32(b)<=uint32(G){o=G
goto h
}
aL=l0+l1
aM=aL+(s^ -1)
H=G
I:a7=int32(*(*uint8)(unsafe.Add(c,uint32(H))))
if 9<uint32((a7-48)&255){o=H
goto h
}
aN=1
aO=aM-aN
if aO!=0{aM=aO
H=H+aN
goto I
}
o=aL
h:if o-G!=2{a=e
goto a
}
if uint32(b)<=uint32(o){W=o
goto i
}
aP=T-o
I=o
J:aQ=int32(*(*uint8)(unsafe.Add(c,uint32(I))))
if base.B2i32(aQ!=32)&base.B2i32(aQ!=9)!=0{W=I
goto i
}
aR=1
aS=aP-aR
if aS!=0{aP=aS
I=I+aR
goto J
}
W=T
i:a=base.B2i32(W==b)
goto a
H:return 1
}
func Fn11009(m*base.Module,l0 int32){a:=m.M
var an,ao,ap,b,d,aq,E,h,l,F,ar,G,f,H,n,as int32
var p,q,r,I,at,J,au,K,s,L,t,N,o,av,u,v int32
var w,O,aw,P,ax,Q,x,R,y,ay,az,j,aA,aB,aC,aD int32
var S,aE,T,aF,U,z,g,aG,aH,aI,V,aJ,aK,aL,aM,W int32
var aN,X,aO,A,aP,aQ,aR,aS,aT,Y,aU,aV,aW,aX,Z,aY int32
var aZ,c,a0,B,a1,aa,i,a2,C,a3,ab,e,ac,a4,a5,a6 int32
var ad,ae,a7,a8,a9,k,ba,bb,bc,bd,af,be,bf,bg,ag,bh int32
var ah,bi,bj,bk,ai,bl,bm,bn,bo,aj,ak,D,bp,bq,br,bs int32
var bt,al,am,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG int32
var bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW int32
var bX int32
var bY int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aB,aJ,aL,aP,aR,a5,bc,bf,bn,bs,bx,bA,bD,bG,bJ
an=m.G0
ao=m.G4
if an-ao<65536{goto l
}
ap=m.G0
b=ap-112
m.G0=b
d= *_i32(a,uint32(l0))
aq=Fn37997(m,d)
a=m.M
E=Fn37984(m,d,47,aq+1)
a=m.M
if E!=0{goto m
}
h=d
n:l=Fn37997(m,h)
a=m.M
if 4<=uint32(l){goto o
}
f=l
p:H=8958072
n=7
if h==H{goto q
}
as=base.B2i32(uint32(f)<uint32(n))
if uint32(f)<uint32(n){goto r
}
p=n
s:if p==0{goto e
}
q=h
r=H
I=p
t:at=int32(*_u8(a,uint32(q)))
J=int32(*_u8(a,uint32(at)+uint32(_consts[34])))
au=int32(*_u8(a,uint32(r)))
K=int32(*_u8(a,uint32(au)+uint32(_consts[34])))
if J==K{goto u
}
t=J-K
f:if t==0{goto c
}
N=8835655
o=6
if h==N{goto v
}
av=base.B2i32(uint32(f)<uint32(o))
if uint32(f)<uint32(o){goto w
}
u=o
x:if u==0{goto g
}
v=h
w=N
O=u
y:aw=int32(*_u8(a,uint32(v)))
P=int32(*_u8(a,uint32(aw)+uint32(_consts[34])))
ax=int32(*_u8(a,uint32(w)))
Q=int32(*_u8(a,uint32(ax)+uint32(_consts[34])))
if P==Q{goto z
}
y=P-Q
h:if y==0{goto c
}
ay=int32(*_u8(a,uint32(d)))
if ay==47{goto A
}
aD= *(*int32)(unsafe.Add(a,_consts[35]))
S=Fn13251(m,aD,8651755,13)
a=m.M
if S!=0{goto B
}
z=0
C:if z!=0{goto D
}
g=0
E:if g==0{goto d
}
aG=int32(*_u8(a,uint32(g)))
if aG==0{goto d
}
aH=Fn37997(m,g)
a=m.M
aI=int32(*_u8(a,uint32(aH+g-1)))
if aI!=47{goto d
}
*_i32(a,uint32(b)+84)=d
*_i32(a,uint32(b)+80)=g
V=0
aJ=Fn13850(m,b+108,V,8606821,b+80)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
W=V
F:aN= *_i32(a,uint32(b)+108)
X=Fn8786(m,aN,b+104)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if X==0{goto G
}
Z=X
H:aY= *_i32(a,uint32(b)+108)
aZ=m.G0
c=aZ-208
m.G0=c
a0=Fn37990(m,8702190,8573104)
a=m.M
if a0!=0{goto I
}
B=10087
J:if B==0{goto K
}
i=B
L:a2=Fn37990(m,8399063,8573104)
a=m.M
if a2!=0{goto M
}
C=10087
N:if C==0{goto O
}
e=C
P:if e!=0{goto Q
}
ac=0
R:if ac==0{goto S
}
ad= *_i32(a,uint32(i))
if ad==420261112{goto i
}
ae= *_i32(a,uint32(e)+64)
if ae!=0{goto T
}
k=ad
U:if 420261113<=k{goto V
}
if k==420261112{goto j
}
bY= *_i64(a,uint32(e)+8)
af= *_i32(a,uint32(e))
*_i32(a,uint32(c+84))=af
*_i32(a,uint32(c)+68)=k
*_i32(a,uint32(c)+72)=420261112
*_i64(a,uint32(c)+76)=bY
*_i32(a,uint32(c)+64)=af
be= *(*int32)(unsafe.Add(a,_consts[36]))
bf=Fn37939(m,be,9841995,c- -64)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
b:m.G0=c+208
bL= *_i32(a,uint32(b)+108)
Fn11415(m,bL)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
c:m.G0=b+112
return
l:base.Wasm_trap_unreachable()
for{}
m:h=E+1
goto n
o:F=l-3
ar=Fn37990(m,F+h,8698065)
a=m.M
if ar!=0{goto W
}
G=F
X:f=G
goto p
W:G=l
goto X
q:t=0
goto f
e:t=base.B2i32(uint32(n)<uint32(f))-as
goto f
r:p=f
goto s
u:s=1
L=I-s
if L!=0{q=q+s
r=r+s
I=L
goto t
}
goto e
v:y=0
goto h
g:y=base.B2i32(uint32(o)<uint32(f))-av
goto h
w:u=f
goto x
z:x=1
R=O-x
if R!=0{v=v+x
w=w+x
O=R
goto y
}
goto g
A:az=m.G0
j=az-16
m.G0=j
*_i32(a,uint32(j)+4)=9075999
*_i32(a,uint32(j))=d
aA= *(*int32)(unsafe.Add(a,_consts[36]))
aB=Fn37939(m,aA,9742041,j)
a=m.M
aC=m.ExcPending
if aC==0{m.G0=j+16
goto c
}
a:return
d: *_i32(a,uint32(b)+72)=d
*_i32(a,uint32(b)+68)=47
*_i32(a,uint32(b)+64)=g
aL=Fn13850(m,b+108,0,8607028,b- -64)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
W=1
goto F
B:aE= *_i32(a,uint32(S))
T= *_i32(a,uint32(aE+20))
aF= *(*int32)(unsafe.Add(a,_consts[37]))
if T!=0{goto Y
}
U=aF
Z:z=U
goto C
Y:U=T
goto Z
D:g=z+20
goto E
aa:bN= *_i32(a,uint32(b)+100)
*_i32(a,uint32(b+16))=bN
*_i32(a,uint32(b))=d
*_i32(a,uint32(b)+4)=A
bO= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+8)=bO
bP= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+12)=bP
Fn13870(m,32,9549311,b)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn11415(m,A)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(b)+104)
Fn11415(m,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *_i32(a,uint32(b)+108)
Fn11415(m,bU)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *_i32(a,uint32(b)+100)
Fn11415(m,bW)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto c
G:A= *_i32(a,uint32(b)+108)
if W==0{goto ab
}
*_i32(a,uint32(b)+40)=d
*_i32(a,uint32(b)+36)=47
*_i32(a,uint32(b)+32)=g
aR=Fn13850(m,b+108,0,8698059,b+32)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
ac:aT= *_i32(a,uint32(b)+108)
Y=Fn8786(m,aT,b+100)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if Y==0{goto aa
}
Fn11415(m,A)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(b)+104)
Fn11415(m,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Z=Y
goto H
ab: *_i32(a,uint32(b)+52)=d
*_i32(a,uint32(b)+48)=g
aP=Fn13850(m,b+108,0,8698051,b+48)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto ac
I:B=0
goto J
K:a1=Fn37990(m,8702189,8573104)
a=m.M
if a1!=0{goto ad
}
aa=10087
ae:i=aa
goto L
ad:aa=0
goto ae
M:C=0
goto N
O:a3=Fn37990(m,8399062,8573104)
a=m.M
if a3!=0{goto af
}
ab=10087
ag:e=ab
goto P
af:ab=0
goto ag
Q:ac=i
goto R
S: *_i32(a,uint32(c)+96)=aY
a4= *(*int32)(unsafe.Add(a,_consts[36]))
a5=Fn37939(m,a4,9745514,c+96)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
j:al=104
am=c+al
base.MemoryCopy(m,am,e,al)
*_i32(a,uint32(c))=1
*_i32(a,uint32(c)+200)=Z
*_i32(a,uint32(c)+4)=am
Fn13524(m,c)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Fn13516(m,28093036,c+104)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *_i32(a,uint32(c)+160)
if bw!=0{goto ah
}
ai:bz= *_i32(a,uint32(c)+164)
if bz!=0{goto aj
}
ak:bC= *_i32(a,uint32(c)+144)
if bC!=0{goto al
}
am:bF= *_i32(a,uint32(c)+176)
if bF!=0{goto an
}
ao:bI= *_i32(a,uint32(c)+180)
if bI!=0{goto ap
}
aq:goto b
i:ag= *_i32(a,uint32(i)+4)
bh=Fn37990(m,9206800,ag)
a=m.M
if bh==0{goto k
}
ah= *_i32(a,uint32(e)+68)
if ah!=0{goto ar
}
ai=ag
as:bl= *_i32(a,uint32(e))
*_i32(a,uint32(c)+40)=9206800
*_i32(a,uint32(c)+36)=ai
*_i32(a,uint32(c)+32)=bl
bm= *(*int32)(unsafe.Add(a,_consts[36]))
bn=Fn37939(m,bm,9735833,c+32)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto b
T:a7=m.T0[ae].(func(*base.Module,int32)int32)(m,420261112)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7==0{goto i
}
a9= *_i32(a,uint32(i))
k=a9
goto U
V:ba= *_i32(a,uint32(e))
*_i32(a,uint32(c)+56)=420261112
*_i32(a,uint32(c)+52)=k
*_i32(a,uint32(c)+48)=ba
bb= *(*int32)(unsafe.Add(a,_consts[36]))
bc=Fn37939(m,bb,9842686,c+48)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto b
k:aj= *_i32(a,uint32(e))
ak=28093036
at:D= *_i32(a,uint32(ak))
if D==0{goto j
}
bp= *_i32(a,uint32(D)+8)
bq=Fn37990(m,bp,aj)
a=m.M
if bq!=0{ak=D
goto at
}
*_i32(a,uint32(c)+16)=aj
br= *(*int32)(unsafe.Add(a,_consts[36]))
bs=Fn37939(m,br,9769547,c+16)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto b
ar:bi=m.T0[ah].(func(*base.Module,int32)int32)(m,9206800)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi==0{goto k
}
bk= *_i32(a,uint32(i)+4)
ai=bk
goto as
ah:bx=28093024
by= *(*int32)(unsafe.Add(a,_consts[38]))
*(*int32)(unsafe.Add(a,_consts[38]))=by|1
goto ai
aj:bA=28093024
bB= *(*int32)(unsafe.Add(a,_consts[38]))
*(*int32)(unsafe.Add(a,_consts[38]))=bB|2
goto ak
al:bD=28093024
bE= *(*int32)(unsafe.Add(a,_consts[38]))
*(*int32)(unsafe.Add(a,_consts[38]))=bE|4
goto am
an:bG=28093024
bH= *(*int32)(unsafe.Add(a,_consts[38]))
*(*int32)(unsafe.Add(a,_consts[38]))=bH|8
goto ao
ap:bJ=28093024
bK= *(*int32)(unsafe.Add(a,_consts[38]))
*(*int32)(unsafe.Add(a,_consts[38]))=bK|16
goto aq
}
func Fn11046(m*base.Module,l0 int32)int32{a:=m.M
var aF,aG,aH,b,y,O,P,aI,Q,R,S,aJ,T,aK,U,aL int32
var V,aM,aN,W,aO,X,aP,aQ,d,z,g,h,aR,Y,Z,aS int32
var i,aT,aU,aV,aW,aX,aa,aY,A,j,k,aZ,ab,ac,a0,l int32
var a1,a2,a3,a4,a5,ad,a6,B,n,o,a7,ae,af,a8,p,a9 int32
var ba,bb,bc,bd,ag,be,bf,bg,q,bh,bi,bj,bk,bl,ah,bm int32
var bn,r,bo,bp,bq,br,bs,ai,bt,bu,bv,bw,s,C,bx,aj int32
var D,ak,u,v,al,by,bz,am,E,an,F,e,bA,ao,bB,ap int32
var bC,bD,t,G,bE,aq,H,ar,w,x,as,bF,bG,at,I,au int32
var J,f,bH,av,bI,K,aw,bJ,bK,bL,bM,bN,bO,bP,bQ,bR int32
var bS,bT,bU,bV,bW,bX,bY,ax,bZ,ay,b0,b1,az,b2,b3,b4 int32
var b5,b6,b7,aA,b8 int32
var b9,c,aB,L,aC float64
var N,aD,ca,aE,cb int64
_,_,_,_,_,_,_,_,_,_=aU,a2,ba,bi,bp,bv,bC,bN,bS,b6
aF=m.G0
aG=m.G4
if aF-aG<65536{goto r
}
aH=m.G0
b=aH-16
m.G0=b
y= *(*int32)(unsafe.Add(a,_consts[39]))
if y==0{goto h
}
O=83
P=Fn37989(m,y,O)
a=m.M
aI=int32(*_u8(a,uint32(P)))
if aI==O{goto s
}
Q=0
t:if Q==0{goto u
}
v:aK=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if aK==0{goto i
}
U= *(*int32)(unsafe.Add(a,_consts[41]))
aL= *_i32(a,uint32(U))
V=aL-1
*_i32(a,uint32(U))=V
if V!=0{goto i
}
aM= *(*int32)(unsafe.Add(a,_consts[41]))
Fn13802(m,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
i:W=Fn13254(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[42]))=775
*(*int32)(unsafe.Add(a,_consts[41]))=W
X= *(*int32)(unsafe.Add(a,_consts[43]))
if X!=0{goto w
}
d=W
x:z= *(*int32)(unsafe.Add(a,_consts[44]))
if z==0{goto c
}
g=Fn37997(m,z)
a=m.M
h=Fn11462(m,(g+28)&-8)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
Y=h+20
if g!=0{goto y
}
z:Z=0
*_u8(a,uint32(g+Y))=uint8(Z)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=h
aS= *(*int32)(unsafe.Add(a,_consts[45]))
i=m.T0[aS].(func(*base.Module,int32,int32,int32)int32)(m,9231732,13,Z)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=Fn13287(m,d,i,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=int32(*_u8(a,uint32(i)+4))
if aW&64!=0{goto c
}
aX= *_i32(a,uint32(i))
aa=aX-1
*_i32(a,uint32(i))=aa
if aa!=0{goto c
}
Fn11415(m,i)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
c:A= *(*int32)(unsafe.Add(a,_consts[46]))
if A==0{goto d
}
j=Fn37997(m,A)
a=m.M
k=Fn11462(m,(j+28)&-8)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
ab=k+20
if j!=0{goto A
}
B:ac=0
*_u8(a,uint32(j+ab))=uint8(ac)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=k
a0= *(*int32)(unsafe.Add(a,_consts[45]))
l=m.T0[a0].(func(*base.Module,int32,int32,int32)int32)(m,9176928,11,ac)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=Fn13287(m,d,l,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=int32(*_u8(a,uint32(l)+4))
if a4&64!=0{goto d
}
a5= *_i32(a,uint32(l))
ad=a5-1
*_i32(a,uint32(l))=ad
if ad!=0{goto d
}
Fn11415(m,l)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
d:B= *(*int32)(unsafe.Add(a,_consts[47]))
if B==0{goto e
}
n=Fn37997(m,B)
a=m.M
o=Fn11462(m,(n+28)&-8)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(o)+16)=n
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
ae=o+20
if n!=0{goto C
}
D:af=0
*_u8(a,uint32(n+ae))=uint8(af)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=o
a8= *(*int32)(unsafe.Add(a,_consts[45]))
p=m.T0[a8].(func(*base.Module,int32,int32,int32)int32)(m,9183591,15,af)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=Fn13287(m,d,p,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc=int32(*_u8(a,uint32(p)+4))
if bc&64!=0{goto e
}
bd= *_i32(a,uint32(p))
ag=bd-1
*_i32(a,uint32(p))=ag
if ag!=0{goto e
}
Fn11415(m,p)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
e:b9=Fn11081(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(b)+8)=5
*_f64(a,uint32(b))=b9
bg= *(*int32)(unsafe.Add(a,_consts[45]))
q=m.T0[bg].(func(*base.Module,int32,int32,int32)int32)(m,9197748,18,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi=Fn13287(m,d,q,b)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=int32(*_u8(a,uint32(q)+4))
if bk&64!=0{goto j
}
bl= *_i32(a,uint32(q))
ah=bl-1
*_i32(a,uint32(q))=ah
if ah!=0{goto j
}
Fn11415(m,q)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
j:c= *_f64(a,uint32(b))
if 18437736874454810623<uint64(base.I64_reinterpret_f64(c)<<1){N=0
goto k
}
if base.F64_lt(c,float64(-9.223372036854776e+18))|base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto E
}
N=base.I64_trunc_sat_f64_s(c)
k: *_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=N
bn= *(*int32)(unsafe.Add(a,_consts[45]))
r=m.T0[bn].(func(*base.Module,int32,int32,int32)int32)(m,9298756,12,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=Fn13287(m,d,r,b)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br=int32(*_u8(a,uint32(r)+4))
if br&64!=0{goto l
}
bs= *_i32(a,uint32(r))
ai=bs-1
*_i32(a,uint32(r))=ai
if ai!=0{goto l
}
Fn11415(m,r)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
l:bu= *(*int32)(unsafe.Add(a,_consts[48]))
if bu!=0{goto F
}
bU=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if bU!=1{goto b
}
Fn13870(m,8192,8866859,0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *(*int32)(unsafe.Add(a,_consts[50]))
Fn11042(m,bW,28086408)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
b:b4= *(*int32)(unsafe.Add(a,_consts[41]))
Fn11050(m,b4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6=Fn13286(m,28089216,l0,28086408)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
aA= *(*int32)(unsafe.Add(a,_consts[41]))
b8= *_i32(a,uint32(aA))
*_i32(a,uint32(aA))=b8+1
m.G0=b+16
return 0
r:base.Wasm_trap_unreachable()
for{}
h:bY=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if bY==0{goto m
}
ax= *(*int32)(unsafe.Add(a,_consts[41]))
bZ= *_i32(a,uint32(ax))
ay=bZ-1
*_i32(a,uint32(ax))=ay
if ay!=0{goto m
}
b0= *(*int32)(unsafe.Add(a,_consts[41]))
Fn13802(m,b0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
m:az=Fn13254(m)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[42]))=775
*(*int32)(unsafe.Add(a,_consts[41]))=az
Fn13265(m,az)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto b
s:Q=P
goto t
u:R=115
S=Fn37989(m,y,R)
a=m.M
aJ=int32(*_u8(a,uint32(S)))
if aJ==R{goto G
}
T=0
H:if T==0{goto h
}
goto v
G:T=S
goto H
a:return 0
w:m.T0[X].(func(*base.Module,int32))(m,28086408)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *(*int32)(unsafe.Add(a,_consts[41]))
d=aQ
goto x
y:base.MemoryCopy(m,Y,z,g)
goto z
A:base.MemoryCopy(m,ab,A,j)
goto B
C:base.MemoryCopy(m,ae,B,n)
goto D
E:aB=float64(1.8446744073709552e+19)
L=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),aB)),c)
if base.F64_lt(L,float64(0))!=0{goto I
}
aC=L
J:N=base.I64_trunc_sat_f64_u(aC)
goto k
I:aC=base.F64_add(L,aB)
goto J
F:bv=28089216
bw= *(*int32)(unsafe.Add(a,_consts[51]))
s= *_i32(a,uint32(bw)+204)
C= *(*int32)(unsafe.Add(a,_consts[52]))
bx= *(*int32)(unsafe.Add(a,_consts[53]))
aD= *_i64(a,uint32(s)+8)
aj= *_i32(a,uint32(C+(bx|base.I32_wrap_i64(aD))<<2))
if aj== -1{goto K
}
D=aj+C
ak= *_i32(a,uint32(D)+24)
if ak==s{F=D
goto n
}
u=D
v=ak
L:ca= *_i64(a,uint32(u)+16)
if ca!=aD{goto f
}
if v==0{goto f
}
al= *_i32(a,uint32(v)+16)
by= *_i32(a,uint32(s)+16)
if al!=by{goto f
}
bz=Fn37983(m,v+20,s+20,al)
a=m.M
if bz==0{F=u
goto n
}
f:am= *_i32(a,uint32(u)+12)
if am== -1{goto M
}
E=am+C
an= *_i32(a,uint32(E)+24)
if an!=s{u=E
v=an
goto L
}
F=E
n:e=F
o:if e==0{goto b
}
bA=int32(*_u8(a,uint32(e)+8))
if bA==12{goto N
}
ap=e
O:bC=28089216
bD= *(*int32)(unsafe.Add(a,_consts[51]))
t= *_i32(a,uint32(bD)+200)
G= *(*int32)(unsafe.Add(a,_consts[52]))
bE= *(*int32)(unsafe.Add(a,_consts[53]))
aE= *_i64(a,uint32(t)+8)
aq= *_i32(a,uint32(G+(bE|base.I32_wrap_i64(aE))<<2))
if aq== -1{goto P
}
H=aq+G
ar= *_i32(a,uint32(H)+24)
if ar==t{J=H
goto p
}
w=H
x=ar
Q:cb= *_i64(a,uint32(w)+16)
if cb!=aE{goto g
}
if x==0{goto g
}
as= *_i32(a,uint32(x)+16)
bF= *_i32(a,uint32(t)+16)
if as!=bF{goto g
}
bG=Fn37983(m,x+20,t+20,as)
a=m.M
if bG==0{J=w
goto p
}
g:at= *_i32(a,uint32(w)+12)
if at== -1{goto R
}
I=at+G
au= *_i32(a,uint32(I)+24)
if au!=t{w=I
x=au
goto Q
}
J=I
p:f=J
q:if f==0{goto b
}
bH=int32(*_u8(a,uint32(f)+8))
if bH==12{goto S
}
K=f
T:aw= *_i32(a,uint32(K))
bJ= *_i32(a,uint32(aw))
*_i32(a,uint32(aw))=bJ+1
bK= *(*int32)(unsafe.Add(a,_consts[41]))
bL= *(*int32)(unsafe.Add(a,_consts[51]))
bM= *_i32(a,uint32(bL)+200)
bN=Fn13286(m,bK,bM,K)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *(*int32)(unsafe.Add(a,_consts[41]))
bQ= *(*int32)(unsafe.Add(a,_consts[51]))
bR= *_i32(a,uint32(bQ)+204)
bS=Fn13286(m,bP,bR,ap)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto b
K:e=0
goto o
M:e=0
goto o
N:ao= *_i32(a,uint32(e))
bB=int32(*_u8(a,uint32(ao)+8))
if bB==0{goto b
}
ap=ao
goto O
P:f=0
goto q
R:f=0
goto q
S:av= *_i32(a,uint32(f))
bI=int32(*_u8(a,uint32(av)+8))
if bI==0{goto b
}
K=av
goto T
}
func Fn11288(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var am,d,l,c,u,n,an,v,w,ao,ap,aq,ar,x,y,as int32
var z,A,at,au,B,av,aw,C,ax,ay,az,aA,D,aB,aC,aD int32
var h,aE,aF,E,aG,F,aH,aI,aJ,aK,aL,aM,o,aN,G,H int32
var aO,e,I,J,aP,aQ,aR,aS,K,p,aT,L,N,aU,f,O int32
var P,aV,aW,aX,aY,Q,R,S,aZ,T,a0,U,V,a1,a2,a3 int32
var a4,q,W,a5,X,Y,a6,a7,a8,Z,aa,ab,ac,r,ad,ae int32
var i,af,j,ag,a9,g,ba,s,bb,ah,bc,bd,ai,be,bf,bg int32
var k,bh,bi,bj,bk,bl,b int32
var aj,bm,bn,bo,ak,t,al,bp,bq int64
am=m.G0
d=am-288
m.G0=d
l= -2
c= *_i32(a,uint32(l0)+4)
if c==0{b=l
goto b
}
switch l1-1{case 0:goto e
default:b=l
case 3:goto f
case 6:goto g
case 10:goto h
case 11:goto i
}
b:m.G0=d+288
return b
d:b=0
goto b
g:aD= *_i32(a,uint32(l3))
switch aD-2{case 0:goto j
default:b=l
goto b
case 3:goto k
case 4:goto l
case 5:goto m
case 6:goto n
case 7:goto o
}
h:ax=int32(*_u8(a,uint32(c)+5))
Fn11552(m,l3,8453756,9,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=int32(*_u8(a,uint32(c)+4))
Fn11552(m,l3,9067409,7,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
D=3
aB=int32(*_u16(a,uint32(l0)+80))
Fn11552(m,l3,8864804,D,int32(uint32(aB&8)>>(uint(D)%32)))
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto d
f:bp= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(c)+16)=bp
bq= *_i64(a,uint32(l3))
*_i64(a,uint32(c)+8)=bq
C=0
*_u8(a,uint32(c)+5)=uint8(C)
b=C
goto b
e:at=int32(*_u8(a,uint32(c)+4))
au= *_i32(a,uint32(c))
B=base.B2i32(l2!=0)
av=Fn10951(m,au,B)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{b= -1
goto b
}
*_u8(a,uint32(c)+4)=uint8(B)
b=at
goto b
i:if l2== -1{goto p
}
ak=base.I64_extend_i32_s(l2)
q:t=ak
al=0
r:u= -1
n= *_i32(a,uint32(c))
if n==u{b=u
goto b
}
if l2==0{goto s
}
t: *_i32(a,uint32(d)+36)=12801
*_i32(a,uint32(d)+32)=n
v=0
if 2147483<=uint64(t){goto u
}
w=base.I32_wrap_i64(t*1000+al)
v:ao=Fn14047(m,d+32,1,w)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao<=0{b=v
goto b
}
aq=int32(*_i16(a,uint32(d)+38))
if aq<=0{b=v
goto b
}
ar= *_i32(a,uint32(c))
x=ar
w:y=Fn14031(m,x,d+32,1,65)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if y==0{b= -1
goto b
}
z=0
if z<=y{b=z
goto b
}
A= *(*int32)(unsafe.Add(a,_consts[2]))
b=0-base.B2i32(A!=6)&base.B2i32(A!=35)
goto b
p:aj= *_i64(a,uint32(c)+8)
if aj!= -1{bn= *_i64(a,uint32(c)+16)
bo=base.I64_div_s(bn,int64(1000))
t=aj
al=bo
goto r
}
bm= *(*int64)(unsafe.Add(a,_consts[54]))
ak=bm
goto q
s:an=int32(*_u8(a,uint32(l0)+101))
if an&4==0{x=n
goto w
}
goto t
u:w= -1
goto v
a:return 0
o:bh= *_i32(a,uint32(c))
bi=int32(*_u8(a,uint32(l3)+4))
bj= *_i32(a,uint32(int32(uint32(bi)>>1)&12)+uint32(_consts[55]))
bk=Fn14041(m,bh,bj)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(l3)+64)=bk
goto d
m:Z=0
aa= *_i32(a,uint32(l3)+24)
ab= *_i32(a,uint32(l3)+28)
ac= *_i32(a,uint32(l3)+40)
r=1
ad=ac<<4&16|int32(uint32(ac)>>(uint(r)%32))&r
ae=int32(*_u8(a,uint32(l3)+4))
i=(l3+56)&(ae<<30>>31)
af=Z-ae&r
j=af&(l3+48)
ag=af&(l3+52)
a9=m.G0
g=a9-144
m.G0=g
if i|j!=0{goto x
}
be= *_i32(a,uint32(c))
bf=Fn14031(m,be,aa,ab,ad)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
k=bf
c:m.G0=g+144
*_i32(a,uint32(l3)+64)=k
b=Z
goto b
n:R= *_i32(a,uint32(l3)+24)
S= *_i32(a,uint32(l3)+28)
aZ= *_i32(a,uint32(l3)+40)
T=aZ<<4&16
a0= *_i32(a,uint32(l3)+32)
U= *_i32(a,uint32(c))
V= *_i32(a,uint32(l3)+20)
if V!=0{goto y
}
a3=Fn14035(m,U,R,S,T)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
q=a3
z: *_i32(a,uint32(l3)+64)=q
W=0
if q!= -1{b=W
goto b
}
a5= *(*int32)(unsafe.Add(a,_consts[2]))
X=0
Y=Fn10949(m,a5,X,X)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(d)+16)=Y
Fn11193(m,l0,0,2,1,54,8635152,d+16)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn11415(m,Y)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
b=W
goto b
l:p=0
aT= *_i32(a,uint32(c))
L=int32(*_u8(a,uint32(l3)+4))
N=p-L&1
aU=m.G0
f=aU-144
m.G0=f
O=128
*_i32(a,uint32(f)+12)=O
P=f+16
base.MemoryFill(m,P,p,O)
aV=Fn14028(m,aT,P,f+12)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{goto A
}
Q= -1
B:m.G0=f+144
*_i32(a,uint32(l3)+64)=Q
b=p
goto b
k:o=0
aN= *_i32(a,uint32(c))
G=int32(*_u8(a,uint32(l3)+4))
H=o-G&1
aO=m.G0
e=aO-144
m.G0=e
I=128
*_i32(a,uint32(e)+12)=I
J=e+16
base.MemoryFill(m,J,o,I)
aP=Fn14026(m,aN,J,e+12)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{goto C
}
K= -1
D:m.G0=e+144
*_i32(a,uint32(l3)+64)=K
b=o
goto b
j:h=0
aE= *_i32(a,uint32(c))
aF= *_i32(a,uint32(l3)+36)
E=Fn14021(m,aE,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if E!=0{goto E
}
F=h
F: *_i32(a,uint32(l3)+64)=F
if E==0{b=h
goto b
}
aH=int32(*_u8(a,uint32(l3)+4))
if aH&4==0{b=h
goto b
}
aI= *(*int32)(unsafe.Add(a,_consts[2]))
aJ=Fn10949(m,aI,d+32,256)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(d))=aJ
aL=Fn13852(m,0,8635152,d)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(l3)+60)=aL
b=h
goto b
E:F= -1
goto F
C:aR= *_i32(a,uint32(e)+12)
Fn10945(m,e+16,aR,(l3+56)&(G<<30>>31),H&(l3+48),H&(l3+52))
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
K=0
goto D
A:aX= *_i32(a,uint32(f)+12)
Fn10945(m,f+16,aX,(l3+56)&(L<<30>>31),N&(l3+48),N&(l3+52))
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Q=0
goto B
y:a1=Fn14039(m,U,R,S,T,V,a0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
q=a1
goto z
x: *_i32(a,uint32(g)+12)=128
ba= *_i32(a,uint32(c))
s=Fn14038(m,ba,aa,ab,ad,g+16,g+12)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
ah= *_i32(a,uint32(g)+12)
if ah!=0{goto G
}
if i!=0{goto H
}
I:if j==0{k=s
goto c
}
ai=0
*_i32(a,uint32(ag))=ai
*_i32(a,uint32(j))=ai
k=s
goto c
G:Fn10945(m,g+16,ah,i,j,ag)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
k=s
goto c
H:bd= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(i))=bd
goto I
}
func Fn11389(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,aP,aQ,ca,r,cb,cc,cd,ce,cf,cg,aR,d,aS,Y,ch int32
var aT,Z,aU,x,y,aV,ci,cj,aW,aa,aX,ab,z,ck,aY,ac int32
var cl,aZ,ad,a0,A,B,a1,cm,cn,a2,ae,a3,af,s,n,co int32
var cp,cq,cr,cs,ct,cu,a4,cv,cw,cx,cy,a5,cz,a6,cA,ag int32
var a7,h,ah,cB,a8,ai,a9,C,D,ba,cC,cD,bb,aj,bc,ak int32
var E,cE,bd,i,al,cF,be,am,bf,F,G,bg,cG,cH,bh,an int32
var bi,ao,t,o,cI,cJ,cK,cL,cM,cN,cO,bj,cP,H,bk,cQ int32
var cR,cS,bl,cT,cU,cV,cW,cX,ap,cY,I,bm,cZ,c0,aq,c1 int32
var bn,p,c2,c3,c4,c5,c6,c7,bo,u,bp,bq,c8,ar,br,c9 int32
var da,f,as,db,J,bs,dc,at,au,bt,dd,de,df,bu,j,av int32
var dg,bv,aw,bw,K,L,bx,dh,di,by,ax,bz,ay,N,O,bA int32
var dj,dk,dl,dm,bB,bC,bD,dn,bE,az,bF,do,aA,dp,bG,dq int32
var bH,k,aB,dr,bI,aC,bJ,P,Q,bK,ds,dt,bL,aD,bM,aE int32
var R,l,bN,du,dv,bO,dw,dx,dy,dz,dA,bP,dB,S,dC,bQ int32
var dD,bR,bS,dE,dF,v,T,bT,dG,U,dH,bU,dI,dJ,dK,dL int32
var e,dM,bV,bW,dN,dO,dP,dQ,dR,dS,aF,dT,V,bX,dU,dV int32
var aG,dW,bY,q,dX,dY,dZ,d0,d1,d2,bZ,w,b0,b1,d3,aH int32
var b2,d4,d5,g,aI,W,d6,b3,d7,X,d8,d9,b int32
var b4,ea,eb,aJ,ec,b5,ed,ee,aK,ef,b6,eg,eh,aL,ei,b7 int64
var ej,ek,aM,el,b8,em,en,aN,eo,b9,ep,eq,aO,er int64
_,_,_,_,_,_=ea,ed,eg,ej,em,ep
c=0
*_u8(a,uint32(l3))=uint8(c)
aP=int32(*_u8(a,uint32(l2)+24))
switch aP-59{case 0,10:goto H
case 1,3,4,5,6,7,8,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52:b=c
goto a
case 2:goto I
case 9:goto J
case 53:goto K
case 54:goto L
default:}
if aP!=209{b=c
goto a
}
aQ= *_i32(a,uint32(l1)+12)
ca=int32(*_u8(a,uint32(aQ)+16))
if ca&8==0{b=c
goto a
}
r= *_i32(a,uint32(aQ)+8)
if r==0{b=c
goto a
}
cb=int32(*_u8(a,uint32(l1)+7))
if cb&2==0{goto M
}
cc= *_i32(a,uint32(l2)+4)
bP=cc
N:dB= *_i32(a,uint32(l2)+8)
S= *_i32(a,uint32(bP))
dC=m.G0
bQ=dC-16
m.G0=bQ
dD= *_i32(a,uint32(r)+128)
if dD!=0{goto O
}
P:bS=0
dE=int32(*_u8(a,uint32(S)+20))
if dE!=0{e=bS
goto e
}
dF= *_i32(a,uint32(S)+16)
if dF==0{e=bS
goto e
}
e= -1
e:m.G0=bQ+16
if 4294967293<uint32(e-1){b=c
goto a
}
dM=int32(*_u8(a,uint32(e)+4))
if dM&4!=0{b=c
goto a
}
bV= *_i32(a,uint32(e)+36)
if bV==0{b=c
goto a
}
bW= *_i32(a,uint32(bV+dB<<2))
if bW==0{b=c
goto a
}
dN=0
*_u8(a,uint32(l3))=uint8(dN)
return bW
b:return 0
a:return b
J:dO=int32(*_u8(a,uint32(l2)+25))
switch dO{case 0:goto Q
case 1:goto R
default:b=c
goto a
}
M:dz= *_i32(a,uint32(l1)+124)
dA= *_i32(a,uint32(l2)+4)
bP=dz+dA<<4
goto N
K:dl=int32(*_u8(a,uint32(l2)+25))
if dl!=0{b=c
goto a
}
dm=int32(*_u8(a,uint32(l2)+26))
if dm!=1{b=c
goto a
}
bB= *_i32(a,uint32(l1)+4)
bC=bB&33554432
if bC!=0{goto S
}
dn= *_i32(a,uint32(l1)+124)
bE= *_i32(a,uint32(l2)+8)
az=bE
bF=dn+bE<<4
T:do=int32(*_u8(a,uint32(bF)+8))
if do!=6{b=c
goto a
}
if bB&1048576!=0{b=c
goto a
}
aA= *_i32(a,uint32(l1)+12)
if aA==0{b=c
goto a
}
dp=int32(*_u8(a,uint32(aA)+16))
if dp&2!=0{b=c
goto a
}
bG=aA+48
if bC!=0{goto U
}
dq= *_i32(a,uint32(l1)+124)
bH=dq+az<<4
V:k= *_i32(a,uint32(bH)+16)
b9= *_i64(a,uint32(k)+8)
if b9==0{goto W
}
aO=b9
X:aB= *_i32(a,uint32(bG)+16)
dr= *_i32(a,uint32(bG)+12)
bI= *_i32(a,uint32(aB+(dr|base.I32_wrap_i64(aO))<<2))
if bI== -1{goto Y
}
aC=bI+aB
bJ= *_i32(a,uint32(aC)+24)
if bJ==k{aE=aC
goto q
}
P=aC
Q=bJ
Z:er= *_i64(a,uint32(P)+16)
if er!=aO{goto f
}
if Q==0{goto f
}
bK= *_i32(a,uint32(Q)+16)
ds= *_i32(a,uint32(k)+16)
if bK!=ds{goto f
}
dt=Fn37983(m,Q+20,k+20,bK)
a=m.M
if dt==0{aE=P
goto q
}
f:bL= *_i32(a,uint32(P)+12)
if bL== -1{goto aa
}
aD=bL+aB
bM= *_i32(a,uint32(aD)+24)
if bM!=k{P=aD
Q=bM
goto Z
}
aE=aD
q:R=aE
r:if R==0{b=c
goto a
}
l= *_i32(a,uint32(R))
bN= *_i32(a,uint32(l)+4)
if bN&4!=0{goto ab
}
if bN&32!=0{b=l
goto a
}
dw= *_i32(a,uint32(l)+12)
dx=int32(*_u8(a,uint32(dw)+16))
if dx&32!=0{b=l
goto a
}
dy=1
*_u8(a,uint32(l3))=uint8(dy)
return l
L:cP=int32(*_u8(a,uint32(l2)+26))
if cP!=1{b=c
goto a
}
H= *_i32(a,uint32(l1)+4)
bk=H&33554432
if bk!=0{goto ac
}
cR= *_i32(a,uint32(l1)+124)
cS= *_i32(a,uint32(l2)+8)
bl=cR+cS<<4
ad:cT=int32(*_u8(a,uint32(bl)+8))
if cT!=6{b=c
goto a
}
cU=int32(*_u8(a,uint32(l2)+25))
switch cU{case 0:goto ae
case 1:goto af
default:goto b
}
H:cv=int32(*_u8(a,uint32(l2)+26))
if cv!=1{b=c
goto a
}
cw=int32(*_u8(a,uint32(l1)+7))
if cw&2==0{goto ag
}
a6= *_i32(a,uint32(l2)+8)
cA=int32(*_u8(a,uint32(a6)+8))
if cA!=6{b=c
goto a
}
ag=a6
ah:if l0==0{goto s
}
a7=l0+160
h= *_i32(a,uint32(ag)+16)
b6= *_i64(a,uint32(h)+8)
if b6==0{goto ai
}
aL=b6
aj:ah= *_i32(a,uint32(a7)+16)
cB= *_i32(a,uint32(a7)+12)
a8= *_i32(a,uint32(ah+(cB|base.I32_wrap_i64(aL))<<2))
if a8== -1{goto ak
}
ai=a8+ah
a9= *_i32(a,uint32(ai)+24)
if a9==h{ak=ai
goto t
}
C=ai
D=a9
al:ei= *_i64(a,uint32(C)+16)
if ei!=aL{goto g
}
if D==0{goto g
}
ba= *_i32(a,uint32(D)+16)
cC= *_i32(a,uint32(h)+16)
if ba!=cC{goto g
}
cD=Fn37983(m,D+20,h+20,ba)
a=m.M
if cD==0{ak=C
goto t
}
g:bb= *_i32(a,uint32(C)+12)
if bb== -1{goto am
}
aj=bb+ah
bc= *_i32(a,uint32(aj)+24)
if bc!=h{C=aj
D=bc
goto al
}
ak=aj
t:E=ak
u:if E==0{goto s
}
cE= *_i32(a,uint32(E))
return cE
I:cd=int32(*_u8(a,uint32(l1)+7))
if cd&2!=0{goto an
}
cf= *_i32(a,uint32(l1)+124)
cg= *_i32(a,uint32(l2)+8)
aR=cf+cg<<4
ao:d= *_i32(a,uint32(aR))
if l0==0{goto v
}
aS=l0+160
b4= *_i64(a,uint32(d)+8)
if b4==0{goto ap
}
aJ=b4
aq:Y= *_i32(a,uint32(aS)+16)
ch= *_i32(a,uint32(aS)+12)
aT= *_i32(a,uint32(Y+(ch|base.I32_wrap_i64(aJ))<<2))
if aT== -1{goto ar
}
Z=aT+Y
aU= *_i32(a,uint32(Z)+24)
if aU==d{ab=Z
goto w
}
x=Z
y=aU
as:ec= *_i64(a,uint32(x)+16)
if ec!=aJ{goto h
}
if y==0{goto h
}
aV= *_i32(a,uint32(y)+16)
ci= *_i32(a,uint32(d)+16)
if aV!=ci{goto h
}
cj=Fn37983(m,y+20,d+20,aV)
a=m.M
if cj==0{ab=x
goto w
}
h:aW= *_i32(a,uint32(x)+12)
if aW== -1{goto at
}
aa=aW+Y
aX= *_i32(a,uint32(aa)+24)
if aX!=d{x=aa
y=aX
goto as
}
ab=aa
w:z=ab
x:if z==0{goto v
}
ck= *_i32(a,uint32(z))
return ck
an:ce= *_i32(a,uint32(l2)+8)
aR=ce
goto ao
v:aY= *(*int32)(unsafe.Add(a,_consts[56]))
b5= *_i64(a,uint32(d)+8)
if b5==0{goto au
}
aK=b5
av:ac= *_i32(a,uint32(aY)+16)
cl= *_i32(a,uint32(aY)+12)
aZ= *_i32(a,uint32(ac+(cl|base.I32_wrap_i64(aK))<<2))
if aZ== -1{goto aw
}
ad=aZ+ac
a0= *_i32(a,uint32(ad)+24)
if a0==d{af=ad
goto y
}
A=ad
B=a0
ax:ef= *_i64(a,uint32(A)+16)
if ef!=aK{goto i
}
if B==0{goto i
}
a1= *_i32(a,uint32(B)+16)
cm= *_i32(a,uint32(d)+16)
if a1!=cm{goto i
}
cn=Fn37983(m,B+20,d+20,a1)
a=m.M
if cn==0{af=A
goto y
}
i:a2= *_i32(a,uint32(A)+12)
if a2== -1{goto ay
}
ae=a2+ac
a3= *_i32(a,uint32(ae)+24)
if a3!=d{A=ae
B=a3
goto ax
}
af=ae
y:s=af
z:if s==0{goto b
}
n= *_i32(a,uint32(s))
co=int32(*_u8(a,uint32(n)))
switch co-1{case 0:b=n
goto a
case 1:goto az
default:goto b
}
ap:ea=Fn13772(m,d)
a=m.M
eb= *_i64(a,uint32(d)+8)
aJ=eb
goto aq
ar:z=0
goto x
at:z=0
goto x
au:ed=Fn13772(m,d)
a=m.M
ee= *_i64(a,uint32(d)+8)
aK=ee
goto av
aw:s=0
goto z
ay:s=0
goto z
az:cp= *_i32(a,uint32(l1)+104)
cq=int32(*_u8(a,uint32(n)+5))
if cq&4!=0{goto aA
}
aB:a4= *_i32(a,uint32(n)+104)
if a4==0{goto b
}
if a4==cp{b=n
goto a
}
goto b
aA:cr=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
if cr&16!=0{goto b
}
cs= *(*int32)(unsafe.Add(a,_consts[58]))
ct= *(*int32)(unsafe.Add(a,_consts[56]))
cu= *_i32(a,uint32(ct)+16)
if uint32((s-cu)>>5)<uint32(cs){b=n
goto a
}
goto aB
ag:cx= *_i32(a,uint32(l1)+124)
cy= *_i32(a,uint32(l2)+8)
a5=cx+cy<<4
cz=int32(*_u8(a,uint32(a5)+8))
if cz==6{ag=a5
goto ah
}
b=c
goto a
s:bd= *(*int32)(unsafe.Add(a,_consts[56]))
i= *_i32(a,uint32(ag)+16)
b7= *_i64(a,uint32(i)+8)
if b7==0{goto aC
}
aM=b7
aD:al= *_i32(a,uint32(bd)+16)
cF= *_i32(a,uint32(bd)+12)
be= *_i32(a,uint32(al+(cF|base.I32_wrap_i64(aM))<<2))
if be== -1{goto aE
}
am=be+al
bf= *_i32(a,uint32(am)+24)
if bf==i{ao=am
goto A
}
F=am
G=bf
aF:el= *_i64(a,uint32(F)+16)
if el!=aM{goto j
}
if G==0{goto j
}
bg= *_i32(a,uint32(G)+16)
cG= *_i32(a,uint32(i)+16)
if bg!=cG{goto j
}
cH=Fn37983(m,G+20,i+20,bg)
a=m.M
if cH==0{ao=F
goto A
}
j:bh= *_i32(a,uint32(F)+12)
if bh== -1{goto aG
}
an=bh+al
bi= *_i32(a,uint32(an)+24)
if bi!=i{F=an
G=bi
goto aF
}
ao=an
A:t=ao
B:if t==0{goto b
}
o= *_i32(a,uint32(t))
cI=int32(*_u8(a,uint32(o)))
switch cI-1{case 0:b=o
goto a
case 1:goto aH
default:goto b
}
ai:eg=Fn13772(m,h)
a=m.M
eh= *_i64(a,uint32(h)+8)
aL=eh
goto aj
ak:E=0
goto u
am:E=0
goto u
aC:ej=Fn13772(m,i)
a=m.M
ek= *_i64(a,uint32(i)+8)
aM=ek
goto aD
aE:t=0
goto B
aG:t=0
goto B
aH:cJ= *_i32(a,uint32(l1)+104)
cK=int32(*_u8(a,uint32(o)+5))
if cK&4!=0{goto aI
}
aJ:bj= *_i32(a,uint32(o)+104)
if bj==0{goto b
}
if bj!=cJ{goto b
}
b=o
goto a
aI:cL=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
if cL&16!=0{goto b
}
cM= *(*int32)(unsafe.Add(a,_consts[58]))
cN= *(*int32)(unsafe.Add(a,_consts[56]))
cO= *_i32(a,uint32(cN)+16)
if uint32((t-cO)>>5)<uint32(cM){b=o
goto a
}
goto aJ
ac:cQ= *_i32(a,uint32(l2)+8)
bl=cQ
goto ad
k:bt=at+48
if au&33554432!=0{goto aK
}
de= *_i32(a,uint32(l1)+124)
df= *_i32(a,uint32(l2)+8)
bu=de+df<<4
aL:j= *_i32(a,uint32(bu)+16)
b8= *_i64(a,uint32(j)+8)
if b8==0{goto aM
}
aN=b8
aN:av= *_i32(a,uint32(bt)+16)
dg= *_i32(a,uint32(bt)+12)
bv= *_i32(a,uint32(av+(dg|base.I32_wrap_i64(aN))<<2))
if bv== -1{goto aO
}
aw=bv+av
bw= *_i32(a,uint32(aw)+24)
if bw==j{ay=aw
goto C
}
K=aw
L=bw
aP:eo= *_i64(a,uint32(K)+16)
if eo!=aN{goto l
}
if L==0{goto l
}
bx= *_i32(a,uint32(L)+16)
dh= *_i32(a,uint32(j)+16)
if bx!=dh{goto l
}
di=Fn37983(m,L+20,j+20,bx)
a=m.M
if di==0{ay=K
goto C
}
l:by= *_i32(a,uint32(K)+12)
if by== -1{goto aQ
}
ax=by+av
bz= *_i32(a,uint32(ax)+24)
if bz!=j{K=ax
L=bz
goto aP
}
ay=ax
C:N=ay
D:if N==0{goto b
}
O= *_i32(a,uint32(N))
bA= *_i32(a,uint32(O)+4)
if bA&64!=0{goto b
}
if bA&1!=0{b=O
goto a
}
dj= *_i32(a,uint32(O)+12)
dk= *_i32(a,uint32(l1)+12)
if dj!=dk{goto b
}
b=O
goto a
ae:if H&1048576!=0{goto b
}
J= *_i32(a,uint32(l1)+12)
if J==0{goto b
}
bs= *_i32(a,uint32(J)+16)
if bs&2!=0{goto b
}
dc= *_i32(a,uint32(l2)+4)
switch dc&15-1{case 0:at=J
au=H
goto k
default:goto b
case 2:goto aR
}
af:if bk!=0{goto aS
}
cW= *_i32(a,uint32(l1)+124)
cX= *_i32(a,uint32(l2)+4)
ap=cW+cX<<4
aT:cY=int32(*_u8(a,uint32(ap)+8))
if cY!=6{goto b
}
I= *_i32(a,uint32(ap)+16)
if l0==0{goto E
}
bm=Fn13325(m,l0+216,I)
a=m.M
if bm==0{goto E
}
cZ= *_i32(a,uint32(bm))
as=cZ
aU:if as==0{goto b
}
db= *_i32(a,uint32(l1)+4)
at=as
au=db
goto k
aS:cV= *_i32(a,uint32(l2)+4)
ap=cV
goto aT
E:c0= *(*int32)(unsafe.Add(a,_consts[59]))
aq=Fn13325(m,c0,I)
a=m.M
if aq==0{goto m
}
if l1!=0{goto aV
}
bn=0
aW:p= *_i32(a,uint32(aq))
c2=int32(*_u8(a,uint32(p)+17))
if c2&4!=0{goto aX
}
aY:c7=int32(*_u8(a,uint32(p)))
if c7!=2{f=p
goto c
}
bo= *_i32(a,uint32(p)+360)
if bo==0{goto m
}
if bo==bn{f=p
goto c
}
m:u=0
if l1==u{f=u
goto c
}
bp= *_i32(a,uint32(l1)+12)
if bp==0{f=u
goto c
}
bq= *_i32(a,uint32(bp)+4)
c8= *_i32(a,uint32(bq)+16)
ar= *_i32(a,uint32(I)+16)
if c8!=ar{f=u
goto c
}
br=20
c9=Fn13678(m,bq+br,ar,I+br,ar)
a=m.M
if c9!=0{f=u
goto c
}
da= *_i32(a,uint32(l1)+12)
f=da
c:as=f
goto aU
aV:c1= *_i32(a,uint32(l1)+104)
bn=c1
goto aW
aX:c3=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
if c3&16!=0{goto m
}
c4= *(*int32)(unsafe.Add(a,_consts[60]))
c5= *(*int32)(unsafe.Add(a,_consts[61]))
c6= *_i32(a,uint32(c5)+16)
if uint32((aq-c6)>>5)<uint32(c4){f=p
goto c
}
goto aY
aR:if bs&32==0{goto b
}
at=J
au=H
goto k
aK:dd= *_i32(a,uint32(l2)+8)
bu=dd
goto aL
aM:em=Fn13772(m,j)
a=m.M
en= *_i64(a,uint32(j)+8)
aN=en
goto aN
aO:N=0
goto D
aQ:N=0
goto D
S:bD= *_i32(a,uint32(l2)+8)
az=bD
bF=bD
goto T
U:bH=az
goto V
W:ep=Fn13772(m,k)
a=m.M
eq= *_i64(a,uint32(k)+8)
aO=eq
goto X
Y:R=0
goto r
aa:R=0
goto r
ab:du= *_i32(a,uint32(l)+12)
dv= *_i32(a,uint32(l1)+12)
if du==dv{goto aZ
}
bO=0
a0:return bO
aZ:bO=l
goto a0
a1:v= *_i32(a,uint32(bR))
T= *_i32(a,uint32(v)+4)
if T&14==0{goto n
}
bT= *(*int32)(unsafe.Add(a,_consts[62]))
if bT==0{goto a2
}
U=bT
a3:dH= *_i32(a,uint32(v)+20)
if dH==U{goto n
}
if T&8!=0{goto a4
}
a5:if T&4!=0{goto a6
}
dJ= *_i32(a,uint32(v)+32)
dK= *_i32(a,uint32(dJ)+20)
dL=Fn13547(m,dK,U)
a=m.M
if dL==0{goto F
}
n:e=v
goto e
O:bR=Fn13325(m,r+104,S)
a=m.M
if bR!=0{goto a1
}
goto P
F:e= -1
goto e
a2:dG=Fn12017(m)
a=m.M
U=dG
goto a3
a4:bU=Fn13546(m,U,r,S)
a=m.M
if bU!=0{goto a7
}
if T&1!=0{goto n
}
goto a5
a7:e=bU
goto e
a6:dI= *_i32(a,uint32(v)+20)
if dI!=r{e=0
goto e
}
goto F
o:d8=int32(*_u8(a,uint32(X)))
if d8!=2{b=c
goto a
}
d9= *_i32(a,uint32(X)+228)
b=d9
goto a
Q:W= *_i32(a,uint32(l1)+12)
if W==0{b=c
goto a
}
d6=int32(*_u8(a,uint32(l1)+6))
if d6&16!=0{b=c
goto a
}
b3= *_i32(a,uint32(W)+16)
if b3&2!=0{b=c
goto a
}
d7= *_i32(a,uint32(l2)+4)
switch d7&15-1{case 0:X=W
goto o
default:b=c
goto a
case 2:goto a8
}
R:dP=int32(*_u8(a,uint32(l1)+7))
if dP&2!=0{goto a9
}
dR= *_i32(a,uint32(l1)+124)
dS= *_i32(a,uint32(l2)+4)
aF=dR+dS<<4
ba:dT=int32(*_u8(a,uint32(aF)+8))
if dT!=6{b=c
goto a
}
V= *_i32(a,uint32(aF)+16)
if l0==0{goto G
}
bX=Fn13325(m,l0+216,V)
a=m.M
if bX==0{goto G
}
dU= *_i32(a,uint32(bX))
aI=dU
bb:if aI!=0{X=aI
goto o
}
b=c
goto a
a9:dQ= *_i32(a,uint32(l2)+4)
aF=dQ
goto ba
G:dV= *(*int32)(unsafe.Add(a,_consts[59]))
aG=Fn13325(m,dV,V)
a=m.M
if aG==0{goto p
}
if l1!=0{goto bc
}
bY=0
bd:q= *_i32(a,uint32(aG))
dX=int32(*_u8(a,uint32(q)+17))
if dX&4!=0{goto be
}
bf:d2=int32(*_u8(a,uint32(q)))
if d2!=2{g=q
goto d
}
bZ= *_i32(a,uint32(q)+360)
if bZ==0{goto p
}
if bZ==bY{g=q
goto d
}
p:w=0
if l1==w{g=w
goto d
}
b0= *_i32(a,uint32(l1)+12)
if b0==0{g=w
goto d
}
b1= *_i32(a,uint32(b0)+4)
d3= *_i32(a,uint32(b1)+16)
aH= *_i32(a,uint32(V)+16)
if d3!=aH{g=w
goto d
}
b2=20
d4=Fn13678(m,b1+b2,aH,V+b2,aH)
a=m.M
if d4!=0{g=w
goto d
}
d5= *_i32(a,uint32(l1)+12)
g=d5
d:aI=g
goto bb
bc:dW= *_i32(a,uint32(l1)+104)
bY=dW
goto bd
be:dY=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
if dY&16!=0{goto p
}
dZ= *(*int32)(unsafe.Add(a,_consts[60]))
d0= *(*int32)(unsafe.Add(a,_consts[61]))
d1= *_i32(a,uint32(d0)+16)
if uint32((aG-d1)>>5)<uint32(dZ){g=q
goto d
}
goto bf
a8:if b3&32==0{b=c
goto a
}
X=W
goto o
}
func Fn12843(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aL,aM,aN,h,b,c,aO,v,aP,w,aQ,aR,H,x,aS,aT int32
var n,I,aU,aV,J,aW,aX,aY,K,L,i,aZ,o,p,g,a0 int32
var a1,N,a2,a3,O,y,P,a4,Q,R,S,T,e,U,V,q int32
var W,X,Y,Z,z,aa,ab,ac,ad,A,ae,af,ag,j,ah,ai int32
var aj,a5,a6,ak,B,al,am,C,a7,a8,an,a9,D,ba,r,bb int32
var bc,ao,bd,ap,be,aq,bf,bg,bh,bi,k,E,bj,s,bk,bl int32
var ar,bm,as,bn,at,bo,bp,bq,br,bs,bt,au,bu,bv,bw,av int32
var bx,by,t,aw,l,ax,bz,ay,bA,az,bB,bC,aA,F,bD,bE int32
var bF,d,aB,bG,aC,aD,bH,bI,aE,bJ,bK,bL,bM,bN,bO,f int32
var bP,aF,bQ,aG,bR,aH,bS,aI,aJ,bT,bU,G,bV,aK,u int32
var bW,bX,bY,bZ int64
_,_,_,_=bv,bF,bH,bK
aL=m.G0
aM=m.G4
if aL-aM<65536{goto n
}
aN=m.G0
h=aN-16
m.G0=h
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0))=l1
aO= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+4)=aO
v= *_i32(a,uint32(c)+4)
aP=int32(*_u8(a,uint32(l1)+27))
if aP!=0{goto o
}
w=536870912
p:if v&(w|2048)==0{goto g
}
if v&2048!=0{goto q
}
H=v
r:x= *(*int32)(unsafe.Add(a,_consts[23]))
if H&w==0{n=x
goto h
}
if x!=0{n=x
goto h
}
Fn12069(m,c)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *(*int32)(unsafe.Add(a,_consts[23]))
n=aT
h:if n==0{goto g
}
I=int32(*_u8(a,uint32(l1)+27))
if I&6!=0{goto s
}
J=I
t:if J&255!=0{t=n
goto i
}
*_i32(a,uint32(h)+8)=0
t=h
i:aw= *_i32(a,uint32(b)+28)
if aw!=0{goto u
}
v:F= *_i32(a,uint32(b)+24)
if F&134479872!=0{goto w
}
*(*int32)(unsafe.Add(a,_consts[63]))=b
c:bN=int32(*_u8(a,uint32(l1)+27))
if bN!=0{goto b
}
bO=int32(*_u8(a,uint32(t)+9))
if bO==0{goto b
}
f= *_i32(a,uint32(t))
bP= *_i32(a,uint32(f))
aF=bP-1
*_i32(a,uint32(f))=aF
if aF==0{goto x
}
aG= *_i32(a,uint32(f)+4)
if aG==26{goto y
}
aI=f
aJ=aG
z:if aJ&-1008!=0{goto b
}
Fn13207(m,aI)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
b:bU= *(*int32)(unsafe.Add(a,_consts[23]))
if bU!=0{goto A
}
u=l1+28
d:m.G0=h+16
return u
n:base.Wasm_trap_unreachable()
for{}
g:aW=int32(*_u8(a,uint32(c)))
if aW==2{goto B
}
*(*int32)(unsafe.Add(a,_consts[64]))=b
*_i32(a,uint32(b)+32)=l0
bh=int32(*_u8(a,uint32(l1)+27))
if bh!=0{goto C
}
k=h
D: *_i32(a,uint32(k)+8)=1
E= *_i32(a,uint32(b)+12)
bj=int32(*_u16(a,uint32(E)+6))
if bj&260!=0{goto e
}
s= *_i32(a,uint32(E)+36)
if s==0{goto e
}
if s&1!=0{goto E
}
ar=s
F:bm=int32(*_u8(a,uint32(E)))
if bm==1{goto G
}
as=28094504
H:bn= *_i32(a,uint32(as))
at=ar+bn<<2
bo= *_i32(a,uint32(at))
if bo==3{goto e
}
Fn13607(m,b,at)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
e:bq= *_i32(a,uint32(c)+56)
m.T0[bq].(func(*base.Module,int32,int32))(m,b,k)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *(*int32)(unsafe.Add(a,_consts[65]))
if bs==b{goto I
}
J:bv=27830836
bw= *(*int32)(unsafe.Add(a,_consts[66]))
av=bw-1
*(*int32)(unsafe.Add(a,_consts[66]))=av
if av==0{goto K
}
L:bx=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if bx==1{goto M
}
N: *(*int32)(unsafe.Add(a,_consts[64]))=l0
t=k
goto i
o:w=0
goto p
q:Fn12067(m,c)
a=m.M
aQ=m.ExcPending
if aQ==0{aR= *_i32(a,uint32(c)+4)
H=aR
goto r
}
a:return 0
s:aU= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aU)+8)=0
aV=int32(*_u8(a,uint32(l1)+27))
J=aV
goto t
B:aX=int32(*_u8(a,uint32(l1)+27))
if aX!=0{goto O
}
K=0
P: *_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(b)+8)=K
*_i32(a,uint32(b)+4)=0
L= *_i32(a,uint32(c)+68)
*_i32(a,uint32(b))=L
i= *_i32(a,uint32(b)+28)
aZ= *_i32(a,uint32(c)+20)
if uint32(aZ)<uint32(i){goto Q
}
a6=int32(*_u8(a,uint32(c)+5))
if a6&1!=0{goto j
}
*_i32(a,uint32(b))=L+i*28
j:ak= *_i32(a,uint32(c)+60)
if uint32(i)<uint32(ak){goto R
}
S:C= *_i32(a,uint32(c)+36)
if C&1!=0{goto T
}
an=C
U: *(*int32)(unsafe.Add(a,_consts[64]))=b
*_i32(a,uint32(b)+40)=an
a9= *_i32(a,uint32(b))
D= *_i32(a,uint32(b)+12)
ba=int32(*_u16(a,uint32(D)+6))
if ba&260!=0{goto f
}
r= *_i32(a,uint32(D)+36)
if r==0{goto f
}
if r&1!=0{goto V
}
ao=r
W:bd=int32(*_u8(a,uint32(D)))
if bd==1{goto X
}
ap=28094504
Y:be= *_i32(a,uint32(ap))
aq=ao+be<<2
bf= *_i32(a,uint32(aq))
if bf==3{goto f
}
Fn13607(m,b,aq)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
f:u=a9|1
goto d
O:aY= *_i32(a,uint32(l1)+12)
K=l0+aY
goto P
Q:o= *_i32(a,uint32(b)+28)
p= *_i32(a,uint32(b)+12)
g= *_i32(a,uint32(p)+20)
a0=int32(*_u8(a,uint32(p)+5))
if a0&1==0{goto Z
}
aa:N=o<<4
a2= *_i32(a,uint32(p)+44)
a3= *_i32(a,uint32(p)+60)
O=a2+a3
if g==O{goto ab
}
R=b+N
S=(O-g)<<4
if g+1==o{goto ac
}
T=o-g
e=R
U=0
V=T& -2
ad:q=e+S
W=40
X=e+W
Y= *_i32(a,uint32(X))
*_i32(a,uint32(q+W))=Y
Z=0
*_i32(a,uint32(X))=Z
z=32
bW= *_i64(a,uint32(e+z))
*_i64(a,uint32(q+z))=bW
aa=24
ab=e+aa
ac= *_i32(a,uint32(ab))
*_i32(a,uint32(q+aa))=ac
ad=16
bX= *_i64(a,uint32(e+ad))
*_i64(a,uint32(q+ad))=bX
*_i32(a,uint32(ab))=Z
A=ac|(U|Y)
ae=e-z
af=V-2
if af!=0{e=ae
U=A
V=af
goto ad
}
if T&1==0{aj=A
goto ae
}
ag=A
j=ae+32
af:ah=S+j
ai= *_i32(a,uint32(j)+8)
*_i32(a,uint32(ah)+8)=ai
bY= *_i64(a,uint32(j))
*_i64(a,uint32(ah))=bY
*_i32(a,uint32(j)+8)=0
aj=ag|ai
ae:if aj&65280==0{goto k
}
ag:a5= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=a5|524288
k:goto j
Z:a1= *_i32(a,uint32(b))
*_i32(a,uint32(b))=a1+g*28
goto aa
ab:y=b+N+41
P=g-o
ah:a4=int32(*_u8(a,uint32(y)))
if a4!=0{goto ag
}
Q=P+1
if Q!=0{y=y-16
P=Q
goto ah
}
goto k
ac:ag=0
j=R+32
goto af
R:B=i<<4+b+56
al=i-ak
ai: *_i32(a,uint32(B))=0
am=al+1
if am!=0{B=B+16
al=am
goto ai
}
goto S
T:a7= *(*int32)(unsafe.Add(a,_consts[68]))
a8= *_i32(a,uint32(a7+C))
an=a8
goto U
V:bb= *(*int32)(unsafe.Add(a,_consts[68]))
bc= *_i32(a,uint32(bb+r))
ao=bc
goto W
X:ap=28094508
goto Y
C:bi= *_i32(a,uint32(l1)+12)
k=l0+bi
goto D
E:bk= *(*int32)(unsafe.Add(a,_consts[68]))
bl= *_i32(a,uint32(bk+s))
ar=bl
goto F
G:as=28094508
goto H
I:bt= *(*int32)(unsafe.Add(a,_consts[23]))
if bt!=0{goto aj
}
au=k
ak:Fn13609(m,b,au)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto J
aj:au=0
goto ak
K: *(*int32)(unsafe.Add(a,_consts[66]))=65536
m.Gophper.Yield(m)
a=m.M
goto L
M:Fn12099(m,b)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto N
u:l=b+48
ax=aw
al:bz=int32(*_u8(a,uint32(l+9)))
if bz==0{goto l
}
ay= *_i32(a,uint32(l))
bA= *_i32(a,uint32(ay))
az=bA-1
*_i32(a,uint32(ay))=az
if az!=0{goto l
}
bB= *_i32(a,uint32(l))
Fn13802(m,bB)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
l:aA=ax-1
if aA!=0{l=l+16
ax=aA
goto al
}
goto v
w:if F&134217728!=0{goto am
}
an:if F&262144!=0{goto ao
}
*(*int32)(unsafe.Add(a,_consts[63]))=b
goto c
am:bD= *_i32(a,uint32(b)+44)
Fn12107(m,bD)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto an
ao:bF=28089384
d= *(*int32)(unsafe.Add(a,_consts[69]))
aB= *_i32(a,uint32(d)+8)
*(*int32)(unsafe.Add(a,_consts[69]))=aB
bZ= *_i64(a,uint32(aB))
*(*int64)(unsafe.Add(a,_consts[63]))=bZ
bG= *_i32(a,uint32(d)+4)
aC=bG-d
if aC==16384{goto ap
}
aE= *(*int32)(unsafe.Add(a,_consts[70]))
if 31<uint32(aE){goto m
}
bJ= *(*int32)(unsafe.Add(a,_consts[71]))
if aC==bJ{bK=28090640
bL= *(*int32)(unsafe.Add(a,_consts[72]))
*_i32(a,uint32(d)+8)=bL
*(*int32)(unsafe.Add(a,_consts[70]))=aE+1
*(*int32)(unsafe.Add(a,_consts[72]))=d
goto c
}
m:Fn11415(m,d)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto c
ap:aD= *(*int32)(unsafe.Add(a,_consts[73]))
if 31<uint32(aD){goto m
}
bH=28090648
bI= *(*int32)(unsafe.Add(a,_consts[74]))
*_i32(a,uint32(d)+8)=bI
*(*int32)(unsafe.Add(a,_consts[73]))=aD+1
*(*int32)(unsafe.Add(a,_consts[74]))=d
goto c
x:Fn13802(m,f)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto b
y:bR=int32(*_u8(a,uint32(f)+17))
if bR&2==0{goto b
}
aH= *_i32(a,uint32(f)+8)
bS= *_i32(a,uint32(aH)+4)
aI=aH
aJ=bS
goto z
A:G= *_i32(a,uint32(l0))
bV=int32(*_u8(a,uint32(G)+24))
if bV==149{u=G
goto d
}
*(*int32)(unsafe.Add(a,_consts[75]))=G
aK=28089832
*_i32(a,uint32(l0))=aK
u=aK
goto d
}
func Fn14053(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,e,b,aS,aT,aU,aV,h,i,g,j,aa,ab,ac,ad,aW int32
var ae,D,E,k,aX,af,aY,aZ,a0,ag,o,ah,a1,ai,a2,aj int32
var ak,al,F,am,p,q,an,G,a3,H,I,J,a4,a5,a6,K int32
var L,ao,N,O,ap,P,aq,ar,r,s,a7,l,a8,as,w,a9 int32
var n,x,at,au,ba,av,Q,aw,ax,ay,R,bb,t,bc,az,bd int32
var S,be,bf,aA,y,aB,aC,z,aD,bg,bh,bi,u,aE,bj,A int32
var aF,aG,bk,bl,T,c,bm,aH,bn,bo,aI,aJ,B,aK,bp,aL int32
var aM,aN,aO,U,aP,V,bq,v,br,aQ,bs,W,bt,bu,aR,C int32
var X,bv,Y,Z,d int32
var bw,bx,by int64
f=0
e=m.G0
b=e+ -64
m.G0=b
if l2!=0{goto s
}
h=f
i=f
g=f
j=f
t:aa=0
*_i32(a,uint32(b)+60)=aa
if l0|l1==aa{goto u
}
if g&-1088!=0{goto v
}
if 2<uint32(j){goto w
}
switch h{case 0:goto x
default:case 5,6:goto y
}
if l1!=0{goto z
}
*_i32(a,uint32(b)+36)=i
*_i32(a,uint32(b)+32)=h
p=f
q=1
b:an=0
*_i32(a,uint32(b)+12)=an
if l0==an{goto A
}
J=int32(uint32(g&8)>>3)&base.B2i32(j==2)
a4=Fn14054(m,l0,e+-48,e+-52)
a=m.M
a5=m.ExcPending
if a5!=0{goto c
}
if a4==0{goto B
}
a6=Fn37997(m,l0)
a=m.M
K=a6+1
L=Fn38022(m,K)
a=m.M
if L==0{goto g
}
if K==0{goto g
}
base.MemoryCopy(m,L,l0,K)
g:ao=J
N=L
C:if N!=0{n=N
x=ao
goto h
}
d= -10
a:m.G0=b- -64
return d
s:aS= *_i32(a,uint32(l2))
aT= *_i32(a,uint32(l2)+12)
aU= *_i32(a,uint32(l2)+4)
aV= *_i32(a,uint32(l2)+8)
h=aV
i=aT
g=aS
j=aU
goto t
u:d= -2
goto a
v:d= -1
goto a
w:d= -6
goto a
d:if l1==0{p=f
q=k
goto b
}
aX=int32(*_u8(a,uint32(l1)))
if aX==0{p=f
q=k
goto b
}
af=Fn37981(m,l1,e+-48,10)
a=m.M
aY=m.ExcPending
if aY!=0{goto c
}
aZ= *_i32(a,uint32(b)+16)
a0=int32(*_u8(a,uint32(aZ)))
if base.B2i32(a0==0)&base.B2i32(uint32(af)<65536)!=0{p=af
q=k
goto b
}
if uint32(g)<=1023{goto D
}
E:d= -8
goto a
i: *_i32(a,uint32(b)+36)=D
*_i32(a,uint32(b)+32)=h
E=h
k=1
goto d
y:ae=6
if h==ae{goto F
}
D=17
G:if i==0{goto i
}
if D==i{goto i
}
d= -8
goto a
x:if i==17{goto H
}
*_i64(a,uint32(b)+32)=25769803782
ab=6
if i==ab{E=ab
k=1
goto d
}
ac=2
ad=e+ -32|8
I: *_i64(a,uint32(ad))=73014444037
aW= *_i32(a,uint32(b)+32)
E=aW
k=ac
goto d
H:ac=1
ad=e+ -32
goto I
F:D=ae
goto G
z:d= -8
goto a
c:return 0
J: *(*int32)(unsafe.Add(a,_consts[76]))=28119952
*(*int32)(unsafe.Add(a,_consts[77]))=ah
ak=int32(*_u16(a,uint32(o)+uint32(_consts[78])))
*(*int32)(unsafe.Add(a,_consts[79]))=ai
al=8
F=(ak<<(uint(al)%32)|int32(uint32(ak)>>(uint(al)%32)))&65535
*(*int32)(unsafe.Add(a,_consts[80]))=F
am=8
p=(F<<(uint(am)%32)|int32(uint32(F)>>(uint(am)%32)))&65535
q=k
goto b
D:if E==5{goto K
}
ag=8694144
L:o= -576
M:ah= *_i32(a,uint32(o)+uint32(_consts[81]))
a1=Fn37990(m,ah,l1)
a=m.M
if a1==0{goto N
}
O:aj=o+12
if aj!=0{o=aj
goto M
}
goto E
K:ag=8694027
goto L
N:ai= *_i32(a,uint32(o)+uint32(_consts[82]))
a2=Fn37990(m,ai,ag)
a=m.M
if a2==0{goto J
}
goto O
h:if x==0{Q=x
goto j
}
if g&16!=0{Q=x
goto j
}
at=58
au=Fn37989(m,n,at)
a=m.M
ba=int32(*_u8(a,uint32(au)))
if ba==at{goto P
}
av=0
Q:Q=base.B2i32(av==0)
j:aw=9843598
ax=0
if n==ax{goto R
}
R=n
S:bb=Fn38005(m,R,aw)
a=m.M
t=bb+R
bc=int32(*_u8(a,uint32(t)))
if bc==0{goto T
}
bd=Fn37992(m,t,aw)
a=m.M
S=bd+t
be=int32(*_u8(a,uint32(S)))
if be!=0{goto U
}
*(*int32)(unsafe.Add(a,_consts[83]))=0
aA=t
V:y=aA
k:if y!=0{goto W
}
X:Fn38023(m,n)
a=m.M
X= *_i32(a,uint32(b)+60)
if X==0{goto Y
}
if l0==0{goto l
}
if g&2==0{goto l
}
bv=Fn37997(m,l0)
a=m.M
Y=bv+1
Z=Fn38022(m,Y)
a=m.M
if Z==0{goto m
}
if Y==0{goto m
}
base.MemoryCopy(m,Z,l0,Y)
m: *_i32(a,uint32(X)+24)=Z
l: *_i32(a,uint32(l3))=X
d=0
goto a
B:if g&4!=0{goto Z
}
O=0
*_i32(a,uint32(b)+8)=O
ap=e+ -56
if J!=0{goto aa
}
P=j
ab:if P==1{goto ac
}
aq=O
ad:if P==2{goto ae
}
ar=aq
af:r=1024
ag:s=Fn38022(m,r+1)
a=m.M
if s==0{goto ah
}
a7=Fn37997(m,l0)
a=m.M
l=m.Gophper.Dns_lookup(m,l0,a7,ar,s,r)
a=m.M
if l<0{goto n
}
if r<l{goto n
}
a8=0
*_u8(a,uint32(l+s))=uint8(a8)
w=s
o:if w!=0{n=w
x=J
goto h
}
a9= *_i32(a,uint32(b)+8)
d=a9
goto a
A:if g&1!=0{goto ai
}
G=9421361
aj:a3=Fn37997(m,G)
a=m.M
H=a3+1
I=Fn38022(m,H)
a=m.M
if I==0{goto p
}
if H==0{goto p
}
base.MemoryCopy(m,I,G,H)
p:ao=f
N=I
goto C
ai:G=9362330
goto aj
Z:d= -2
goto a
aa:P=O
goto ab
ac:aq=4
goto ad
ae:ar=6
goto af
ak:if l== -1{goto al
}
as= -4
am: *_i32(a,uint32(ap))=as
w=0
goto o
ah: *_i32(a,uint32(ap))= -10
w=0
goto o
n:Fn38023(m,s)
a=m.M
if r<l{r=l
goto ag
}
goto ak
al:as= -2
goto am
P:av=au
goto Q
R:ay= *(*int32)(unsafe.Add(a,_consts[83]))
if ay==0{aA=ax
goto V
}
R=ay
goto S
T:az=0
*(*int32)(unsafe.Add(a,_consts[83]))=az
y=az
goto k
U: *(*int32)(unsafe.Add(a,_consts[83]))=S+1
bf=0
*_u8(a,uint32(S))=uint8(bf)
y=t
goto k
W:aB=p&65535
aC=y
z=e+ -4
an:aD=Fn14054(m,aC,e+-48,e+-52)
a=m.M
bg=m.ExcPending
if bg!=0{goto c
}
if Q&base.B2i32(aD==1)!=0{goto ao
}
u=aD
ap:if u==0{U=z
goto e
}
aE=0
if base.B2i32(j==aE)|base.B2i32(j==u)==aE{U=z
goto e
}
bj= *_i32(a,uint32(b)+12)
A=e+ -32
aF=q
aG=z
aq:bk= *_i32(a,uint32(A+4))
bl= *_i32(a,uint32(A))
T=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(160)))
c=Fn38022(m,T)
a=m.M
if c==0{goto f
}
bm=int32(*_u8(a,uint32(c-4)))
if bm&3==0{goto f
}
if T==0{goto f
}
base.MemoryFill(m,c,int32(0),T)
f:if c!=0{goto ar
}
Fn38023(m,n)
a=m.M
aI= -10
aJ= *_i32(a,uint32(b)+60)
if aJ==0{d=aI
goto a
}
B=aJ
as:aK= *_i32(a,uint32(B)+28)
bp= *_i32(a,uint32(B)+24)
Fn38023(m,bp)
a=m.M
Fn38023(m,B)
a=m.M
if aK!=0{B=aK
goto as
}
d=aI
goto a
ao:bh= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+28)=bh
bw= *(*int64)(unsafe.Add(a,_consts[84]))
*_i64(a,uint32(b)+16)=bw
bi= *(*int32)(unsafe.Add(a,_consts[85]))
*_i32(a,uint32(b)+24)=bi
u=2
goto ap
e:aP=9843598
V= *(*int32)(unsafe.Add(a,_consts[83]))
if V==0{aR=0
goto at
}
bq=Fn38005(m,V,aP)
a=m.M
v=bq+V
br=int32(*_u8(a,uint32(v)))
if br==0{goto au
}
bs=Fn37992(m,v,aP)
a=m.M
W=bs+v
bt=int32(*_u8(a,uint32(W)))
if bt!=0{goto av
}
*(*int32)(unsafe.Add(a,_consts[83]))=0
aR=v
at:C=aR
q:if C!=0{aC=C
z=U
goto an
}
goto X
aw:U=aN
goto e
r: *_u16(a,uint32(c)+34)=uint16(bn)
*_u16(a,uint32(c)+32)=uint16(aL)
*_i32(a,uint32(c)+16)=aM
*_i32(a,uint32(aG))=c
aN=c+28
aO=aF-1
if aO!=0{A=A+8
aF=aO
aG=aN
goto aq
}
goto aw
ax:bx= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+48)=bx
by= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+40)=by
*_i32(a,uint32(c)+56)=bj
aL=2
aM=32
goto r
ar: *_i32(a,uint32(c)+12)=bk
*_i32(a,uint32(c)+8)=bl
*_i32(a,uint32(c)+4)=u
*_i32(a,uint32(c)+20)=c+32
aH=8
bn=(aB<<(uint(aH)%32)|int32(uint32(aB)>>(uint(aH)%32)))&65535
if u==2{goto ax
}
bo= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c)+36)=bo
aL=1
aM=16
goto r
au:aQ=0
*(*int32)(unsafe.Add(a,_consts[83]))=aQ
C=aQ
goto q
av: *(*int32)(unsafe.Add(a,_consts[83]))=W+1
bu=0
*_u8(a,uint32(W))=uint8(bu)
C=v
goto q
Y:d= -2
goto a
}
func Fn14788(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,h,D,o,b,V,W,p,d,X,f,Y,q,Z,aU,aa int32
var ab,r,u,E,F,ac,ad,ae,aV,aW,l,af,ag,ah,aX,ai int32
var v,i,w,G,aj,ak,x,al,s,am,H,an,I,J,ao,ap int32
var y,t,K,aq,ar,as,L,at,g,au,av,aw,N,ax,ay,az int32
var aA,z,O,aB,aY,aZ,aC,aD,P,A,aE,a0,j,aF,aG,a1 int32
var aH,a2,aI,aJ,a3,a4,Q,R,a5,B,aK,aL,a6,a7,aM,aN int32
var aO,S,k,n,aP,T,aQ,C,aR,U,aS int32
var aT,c int64
e=l2
h=l3
D=e+2
aT=1
if uint64(base.I64_extend_i32_u(l5))<uint64((base.I64_extend_i32_u(D)+aT<<(uint(base.I64_extend_i32_u(h))%64))<<(uint(aT)%64)&-4+8){goto d
}
o=1
b=o<<(uint(h)%32)
V=3
W=int32(uint32(b)>>(uint(o)%32))
p=int32(uint32(b)>>(uint(V)%32))+W+V
d=b-o
X=l4+e<<(uint(o)%32)
f=X+4
*_u16(a,uint32(l0)+2)=uint16(e)
*_u16(a,uint32(l0))=uint16(h)
Y=0
*_u16(a,uint32(l4))=uint16(Y)
q=e+o
if q==Y{goto e
}
aa=2
if uint32(D)<=uint32(aa){goto f
}
ab=D
g:r=l4
u=d
E=l1
F=0
h:ac=int32(*_u16(a,uint32(r)))
ad=int32(*_u16(a,uint32(E)))
if ad==65535{goto i
}
aW=ad+ac
*_u16(a,uint32(r+2))=uint16(aW)
l=u
j:af=2
ag=F+1
if ab-1!=ag{r=r+af
u=l
E=E+af
F=ag
goto h
}
ah=1
aX=int32(int64(b)+int64(ah))
*_u16(a,uint32(l4+q<<(uint(ah)%32)))=uint16(aX)
if l!=d{goto k
}
ao=l4+int32(int64(b)+int64(e<<1))
ap=0
y=ap
c=0
t=ap
l: *_i64(a,uint32(t+int32(int64(b)+int64(f))))=c
K=int32(*_i16(a,uint32(l1+y<<1)))
if K<9{goto a
}
aq=K-9
ar=int32(uint32(aq)>>3)+1
as=ar&7
if 56<=uint32(aq){goto m
}
aw=8
n:N=ao+4+(aw+t)
ax=as
o: *_i64(a,uint32(N))=c
ay=ax-1
if ay!=0{N=N+8
ax=ay
goto o
}
a:if e!=y{y=y+1
c=c+72340172838076673
t=t+K
goto l
}
p:az=1
aA=0
z=aA
O=aA
q:aB=O+(l4+int32(int64(b)+int64(e<<(uint(az)%32))))
aY=int32(*_u8(a,uint32(aB+4)))
*_u8(a,uint32(f+z&d))=uint8(aY)
aZ=int32(*_u8(a,uint32(aB+5)))
*_u8(a,uint32(f+(z+p)&d))=uint8(aZ)
aC=O+2
if uint32(aC)<uint32(b){z=(z+p<<(uint(az)%32))&d
O=aC
goto q
}
r:if h!=0{goto s
}
aD=1
t:P=l0+4
if d==0{goto u
}
A=0
v:aE=A+X
a0=int32(*_u8(a,uint32(aE+4)))
j=1
aF=l4+a0<<(uint(j)%32)
aG=int32(*_u16(a,uint32(aF)))
a1=aG+j
*_u16(a,uint32(aF))=uint16(a1)
aH=int32(int64(A)+int64(b))
*_u16(a,uint32(P+aG<<(uint(j)%32)))=uint16(aH)
a2=int32(*_u8(a,uint32(aE+5)))
aI=l4+a2<<(uint(j)%32)
aJ=int32(*_u16(a,uint32(aI)))
a3=aJ+j
*_u16(a,uint32(aI))=uint16(a3)
a4=aH+j
*_u16(a,uint32(P+aJ<<(uint(j)%32)))=uint16(a4)
Q=A+2
if b&-2!=Q{A=Q
goto v
}
if h!=0{goto w
}
R=Q
x:a5=int32(*_u8(a,uint32(R+f)))
B=1
aK=l4+a5<<(uint(B)%32)
aL=int32(*_u16(a,uint32(aK)))
a6=aL+B
*_u16(a,uint32(aK))=uint16(a6)
a7=R+B
*_u16(a,uint32(P+aL<<(uint(B)%32)))=uint16(a7)
w:aM=1
if uint32(q)<=uint32(aM){goto y
}
aN=q
z:aO=h<<16-b
S=l1
k=aD<<2+l0+8
n=0
aP=aN
A:T=int32(*_u16(a,uint32(S)))
switch T{case 0:goto B
case 1:goto C
default:}
if T!=65535{goto D
}
C: *_i32(a,uint32(k))=aO
aQ=1
*_i32(a,uint32(k-4))=n-aQ
U=n+aQ
b:aS=aP-1
if aS!=0{S=S+2
k=k+8
n=U
aP=aS
goto A
}
return 0
d:return-44
e:Z=1
aU=int32(int64(b)+int64(Z))
*_u16(a,uint32(l4+q<<(uint(Z)%32)))=uint16(aU)
goto p
f:ab=aa
goto g
i:ae=1
aV=ac+ae
*_u16(a,uint32(r+2))=uint16(aV)
*_u8(a,uint32(u+f))=uint8(F)
l=u-ae
goto j
k:ai=0
v=ai
i=ai
E:w=int32(*_i16(a,uint32(l1+i<<1)))
if w<=0{J=v
goto c
}
if w!=1{goto F
}
H=v
G: *_u8(a,uint32(H+f))=uint8(i)
an=H
H:I=(an+p)&d
if uint32(l)<uint32(I){an=I
goto H
}
J=I
c:if e!=i{v=J
i=i+1
goto E
}
goto r
F:G=v
aj=0
I: *_u8(a,uint32(G+f))=uint8(i)
ak=G
J:x=(ak+p)&d
if uint32(l)<uint32(x){ak=x
goto J
}
*_u8(a,uint32(x+f))=uint8(i)
al=x
K:s=(al+p)&d
if uint32(l)<uint32(s){al=s
goto K
}
am=aj+2
if am!=w&32766{G=s
aj=am
goto I
}
if w&1==0{J=s
goto c
}
H=s
goto G
m:L=0
at=ar&1073741816
L:g=L+(t+ao)
*_i64(a,uint32(g+68))=c
*_i64(a,uint32(g+60))=c
*_i64(a,uint32(g+52))=c
*_i64(a,uint32(g+44))=c
*_i64(a,uint32(g+36))=c
*_i64(a,uint32(g+28))=c
*_i64(a,uint32(g+20))=c
*_i64(a,uint32(g+12))=c
au=L- -64
av=at-8
if av!=0{L=au
at=av
goto L
}
if as==0{goto a
}
aw=au+8
goto n
s:aD=W
goto t
u:R=0
goto x
y:aN=aM
goto z
D:C=base.I32_extend16_s(T)
*_i32(a,uint32(k-4))=n-C
aR=h-31+base.I32_clz(C-1)
*_i32(a,uint32(k))=aR<<16-C<<(uint(aR)%32)
U=n+C
goto b
B: *_i32(a,uint32(k))=aO+65536
U=n
goto b
}
func Fn14955(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var S,bh,C,D,T,x,U,bi,an,ao,V,b,W,bj,ap,aq int32
var bk,E,bl,bm,bn,ar,as,at,au,bo,av,aw,ax,ay,az,aA int32
var aB,F,bp,j,e,k,bq,br,y,bs,bt,aC,aD,aE,G,aF int32
var X,aG,aH,aI,l,z,bu,bv,aJ,n,Y,bw,bx,aK,Z,A int32
var aL,aa,o,p,ab,aM,aN,aO,ac,ad,ae,aP,af,aQ,ag,aR int32
var aS,aT,aU,aV,H,c,I,J,aW,q,r,K,ah,aX,s,aY int32
var L,aZ,a0,N,a1,ai,a2,a3,a4,B,t,by,bz,a5,aj,u int32
var bA,bB,a6,ak,d,a7,O,al,v,w,a8,am,bC,bD,a9,ba int32
var bb,P,Q,bc,bd,be,f,g,h,i,bf,R int32
var bg int64
S=0
bh=m.G0
C=bh-16
m.G0=C
D= *_i32(a,uint32(l1)+4)
T= *_i32(a,uint32(l1)+28)
if uint32(l3)<uint32(D+T){R=S
goto c
}
x=l3-D
if uint32(x)<=uint32(T){goto k
}
U=T
l:bi=Fn14939(m,l1,U+D,l4,x,5,0)
a=m.M
an=bi+U
if uint32(an)<uint32(x){U=an
goto l
}
ao= *_i32(a,uint32(l1)+4)
V=ao
b=l3-ao
m: *_i32(a,uint32(l1)+28)=x
W= *_i32(a,uint32(l1)+16)
bj= *_i32(a,uint32(l1)+184)
ap=int32(1)<<(uint(bj)%32)
if uint32(ap)<uint32(b-W){goto n
}
aq=W
o:bk= *_i32(a,uint32(l1)+24)
if bk!=0{goto p
}
E=aq
q:bl= *_i32(a,uint32(l1)+188)
bm= *_i32(a,uint32(l1)+92)
bg= *_i64(a,uint32(l3))
bn= *_i32(a,uint32(l1)+192)
ar=bm+base.I32_wrap_i64(int64(uint64(bg*-3523014627271114752)>>(uint(base.I64_extend_i32_u(64-bn))%64)))<<2
as= *_i32(a,uint32(ar))
at=l7-1
au= *_i32(a,uint32(l1)+100)
bo= *_i32(a,uint32(l1)+196)
if 4294967292<uint32(l6){goto r
}
av=4095
aw= *_i32(a,uint32(l1)+204)
if uint32(av)<=uint32(aw){goto s
}
ax=aw
t:ay=base.I32_wrap_i64(int64(uint64(bg)>>32))
az=l3+8
aA=1
aB=l4-3
F=l3+4
bp= *_i32(a,uint32(l1)+12)
j=l6
e=S
k=at
u:if j==3{goto v
}
br= *_i32(a,uint32(l5+j<<2))
y=br
w:if uint32(b-bp)<=uint32(y-1){o=e
p=k
goto b
}
if uint32(b-y)<uint32(E){o=e
p=k
goto b
}
bs= *_i32(a,uint32(l3))
bt= *_i32(a,uint32(l3-y))
if bs!=bt{o=e
p=k
goto b
}
aC=0-y
aD=F+aC
if uint32(aB)<=uint32(F){goto x
}
aE= *_i32(a,uint32(aD))
if ay==aE{goto y
}
Z=int32(uint32(base.I32_ctz(aE^ay))>>3)
d:A=Z+4
if uint32(A)<=uint32(k){o=e
p=k
goto b
}
aL=l0+e<<3
*_i32(a,uint32(aL)+4)=A
*_i32(a,uint32(aL))=j+(aA-l6)
aa=e+1
if uint32(ax)<uint32(A){R=aa
goto c
}
if A+l3==l4{R=aa
goto c
}
o=aa
p=A
b:if j!=l6+2{j=j+1
e=o
k=p
goto u
}
ab=o
aM=p
z:aN=b+9
aO= -1
ac=1
ad=int32(int64(aO<<(uint(bl-ac)%32))^int64(aO))
ae=au+b&ad<<3
aP=ae+4
*_i32(a,uint32(ar))=b
if uint32(E)<=uint32(ac){goto A
}
af=E
B:if uint32(as)<uint32(af){f=ab
g=aN
h=aP
i=ae
goto a
}
aQ=b-ad
if uint32(aQ)<=uint32(b){goto C
}
ag=0
D:aR=1
aS=4
aT=3
aU=l4-aT
aV=0
H=aV
c=as
I=ab
J=aN
aW=aR<<(uint(bo)%32)
q=aP
r=ae
K=aV
ah=aM
E:aX=c+V
if uint32(H)<uint32(K){goto F
}
s=K
G:aY=aX+s
L=l3+s
if uint32(aU)<=uint32(L){goto H
}
aZ= *_i32(a,uint32(aY))
a0= *_i32(a,uint32(L))
if aZ==a0{goto I
}
ak=int32(uint32(base.I32_ctz(aZ^a0))>>3)
e:d=ak+s
if uint32(ah)<uint32(d){goto J
}
v=I
w=J
a8=ah
K:am=au+c&ad<<3
bC=int32(*_u8(a,uint32(d+aX)))
bD=int32(*_u8(a,uint32(d+l3)))
if uint32(bC)<uint32(bD){goto L
}
*_i32(a,uint32(q))=c
if uint32(ag)<uint32(c){goto M
}
f=v
g=w
h=C+12
i=r
a:bf=0
*_i32(a,uint32(h))=bf
*_i32(a,uint32(i))=bf
*_i32(a,uint32(l1)+28)=g-8
R=f
c:m.G0=C+16
return R
k:V=D
b=x
goto m
n:aq=b-ap
goto o
p:E=W
goto q
r:ab=S
aM=at
goto z
s:ax=av
goto t
v:bq= *_i32(a,uint32(l5))
y=bq-1
goto w
f:if uint32(l4-aA)<=uint32(l){n=l
Y=z
goto g
}
bu=int32(*_u16(a,uint32(z)))
bv=int32(*_u16(a,uint32(l)))
if bu!=bv{n=l
Y=z
goto g
}
aJ=2
n=l+aJ
Y=z+aJ
g:if uint32(n)<uint32(l4){goto N
}
aK=n
O:Z=aK-F
goto d
x:l=F
z=aD
goto f
y:G=0
P:aF=G+(aC+az)
X=G+az
if uint32(aB)<=uint32(X){l=X
z=aF
goto f
}
aG=G+4
aH= *_i32(a,uint32(aF))
aI= *_i32(a,uint32(X))
if aH==aI{G=aG
goto P
}
Z=int32(uint32(base.I32_ctz(aI^aH))>>3)+aG
goto d
N:bw=int32(*_u8(a,uint32(Y)))
bx=int32(*_u8(a,uint32(n)))
aK=n+base.B2i32(bw==bx)
goto O
A:af=ac
goto B
C:ag=aQ
goto D
Q:f=v
g=w
h=P
i=Q
goto a
F:s=H
goto G
h:if uint32(l4-aR)<=uint32(t){aj=B
u=t
goto i
}
by=int32(*_u16(a,uint32(B)))
bz=int32(*_u16(a,uint32(t)))
if by!=bz{aj=B
u=t
goto i
}
a5=2
aj=B+a5
u=t+a5
i:if uint32(u)<uint32(l4){goto R
}
a6=u
S:ak=a6-L
goto e
H:B=aY
t=L
goto h
I:N=0
T:a1=N+(V+aS+(c+s))
ai=N+(s+(l3+aS))
if uint32(aU)<=uint32(ai){B=a1
t=ai
goto h
}
a2=N+4
a3= *_i32(a,uint32(a1))
a4= *_i32(a,uint32(ai))
if a3==a4{N=a2
goto T
}
ak=int32(uint32(base.I32_ctz(a3^a4))>>3)+a2
goto e
R:bA=int32(*_u8(a,uint32(aj)))
bB=int32(*_u8(a,uint32(u)))
a6=u+base.B2i32(bA==bB)
goto S
J:a7=l0+I<<3
*_i32(a,uint32(a7)+4)=d
*_i32(a,uint32(a7))=b+aT-c
if uint32(J-c)<uint32(d){goto U
}
O=J
V:al=I+1
if 4096<uint32(d){f=al
g=O
h=q
i=r
goto a
}
if d+l3==l4{f=al
g=O
h=q
i=r
goto a
}
v=al
w=O
a8=d
goto K
U:O=d+c
goto V
j:bd=aW-1
if bd==0{f=v
g=w
h=P
i=Q
goto a
}
be= *_i32(a,uint32(ba))
if uint32(af)<=uint32(be){H=bb
c=be
I=v
J=w
aW=bd
q=P
r=Q
K=bc
ah=a8
goto E
}
goto Q
W:a9=am+4
ba=a9
bb=d
P=q
Q=a9
bc=K
goto j
L: *_i32(a,uint32(r))=c
if uint32(ag)<uint32(c){goto W
}
f=v
g=w
h=q
i=C+12
goto a
M:ba=am
bb=H
P=am
Q=r
bc=d
goto j
}
func Fn14956(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var S,bh,C,D,T,x,U,bi,an,ao,V,b,W,bj,ap,aq int32
var bk,E,bl,bm,bn,ar,as,at,au,bo,av,aw,ax,ay,az,aA int32
var aB,F,bp,j,e,k,bq,br,y,bs,bt,aC,aD,aE,G,aF int32
var X,aG,aH,aI,l,z,bu,bv,aJ,n,Y,bw,bx,aK,Z,A int32
var aL,aa,o,p,ab,aM,aN,aO,ac,ad,ae,aP,af,aQ,ag,aR int32
var aS,aT,aU,aV,H,c,I,J,aW,q,r,K,ah,aX,s,aY int32
var L,aZ,a0,N,a1,ai,a2,a3,a4,B,t,by,bz,a5,aj,u int32
var bA,bB,a6,ak,d,a7,O,al,v,w,a8,am,bC,bD,a9,ba int32
var bb,P,Q,bc,bd,be,f,g,h,i,bf,R int32
var bg int64
S=0
bh=m.G0
C=bh-16
m.G0=C
D= *_i32(a,uint32(l1)+4)
T= *_i32(a,uint32(l1)+28)
if uint32(l3)<uint32(D+T){R=S
goto c
}
x=l3-D
if uint32(x)<=uint32(T){goto k
}
U=T
l:bi=Fn14939(m,l1,U+D,l4,x,6,0)
a=m.M
an=bi+U
if uint32(an)<uint32(x){U=an
goto l
}
ao= *_i32(a,uint32(l1)+4)
V=ao
b=l3-ao
m: *_i32(a,uint32(l1)+28)=x
W= *_i32(a,uint32(l1)+16)
bj= *_i32(a,uint32(l1)+184)
ap=int32(1)<<(uint(bj)%32)
if uint32(ap)<uint32(b-W){goto n
}
aq=W
o:bk= *_i32(a,uint32(l1)+24)
if bk!=0{goto p
}
E=aq
q:bl= *_i32(a,uint32(l1)+188)
bm= *_i32(a,uint32(l1)+92)
bg= *_i64(a,uint32(l3))
bn= *_i32(a,uint32(l1)+192)
ar=bm+base.I32_wrap_i64(int64(uint64(bg*-3523014627193847808)>>(uint(base.I64_extend_i32_u(64-bn))%64)))<<2
as= *_i32(a,uint32(ar))
at=l7-1
au= *_i32(a,uint32(l1)+100)
bo= *_i32(a,uint32(l1)+196)
if 4294967292<uint32(l6){goto r
}
av=4095
aw= *_i32(a,uint32(l1)+204)
if uint32(av)<=uint32(aw){goto s
}
ax=aw
t:ay=base.I32_wrap_i64(int64(uint64(bg)>>32))
az=l3+8
aA=1
aB=l4-3
F=l3+4
bp= *_i32(a,uint32(l1)+12)
j=l6
e=S
k=at
u:if j==3{goto v
}
br= *_i32(a,uint32(l5+j<<2))
y=br
w:if uint32(b-bp)<=uint32(y-1){o=e
p=k
goto b
}
if uint32(b-y)<uint32(E){o=e
p=k
goto b
}
bs= *_i32(a,uint32(l3))
bt= *_i32(a,uint32(l3-y))
if bs!=bt{o=e
p=k
goto b
}
aC=0-y
aD=F+aC
if uint32(aB)<=uint32(F){goto x
}
aE= *_i32(a,uint32(aD))
if ay==aE{goto y
}
Z=int32(uint32(base.I32_ctz(aE^ay))>>3)
d:A=Z+4
if uint32(A)<=uint32(k){o=e
p=k
goto b
}
aL=l0+e<<3
*_i32(a,uint32(aL)+4)=A
*_i32(a,uint32(aL))=j+(aA-l6)
aa=e+1
if uint32(ax)<uint32(A){R=aa
goto c
}
if A+l3==l4{R=aa
goto c
}
o=aa
p=A
b:if j!=l6+2{j=j+1
e=o
k=p
goto u
}
ab=o
aM=p
z:aN=b+9
aO= -1
ac=1
ad=int32(int64(aO<<(uint(bl-ac)%32))^int64(aO))
ae=au+b&ad<<3
aP=ae+4
*_i32(a,uint32(ar))=b
if uint32(E)<=uint32(ac){goto A
}
af=E
B:if uint32(as)<uint32(af){f=ab
g=aN
h=aP
i=ae
goto a
}
aQ=b-ad
if uint32(aQ)<=uint32(b){goto C
}
ag=0
D:aR=1
aS=4
aT=3
aU=l4-aT
aV=0
H=aV
c=as
I=ab
J=aN
aW=aR<<(uint(bo)%32)
q=aP
r=ae
K=aV
ah=aM
E:aX=c+V
if uint32(H)<uint32(K){goto F
}
s=K
G:aY=aX+s
L=l3+s
if uint32(aU)<=uint32(L){goto H
}
aZ= *_i32(a,uint32(aY))
a0= *_i32(a,uint32(L))
if aZ==a0{goto I
}
ak=int32(uint32(base.I32_ctz(aZ^a0))>>3)
e:d=ak+s
if uint32(ah)<uint32(d){goto J
}
v=I
w=J
a8=ah
K:am=au+c&ad<<3
bC=int32(*_u8(a,uint32(d+aX)))
bD=int32(*_u8(a,uint32(d+l3)))
if uint32(bC)<uint32(bD){goto L
}
*_i32(a,uint32(q))=c
if uint32(ag)<uint32(c){goto M
}
f=v
g=w
h=C+12
i=r
a:bf=0
*_i32(a,uint32(h))=bf
*_i32(a,uint32(i))=bf
*_i32(a,uint32(l1)+28)=g-8
R=f
c:m.G0=C+16
return R
k:V=D
b=x
goto m
n:aq=b-ap
goto o
p:E=W
goto q
r:ab=S
aM=at
goto z
s:ax=av
goto t
v:bq= *_i32(a,uint32(l5))
y=bq-1
goto w
f:if uint32(l4-aA)<=uint32(l){n=l
Y=z
goto g
}
bu=int32(*_u16(a,uint32(z)))
bv=int32(*_u16(a,uint32(l)))
if bu!=bv{n=l
Y=z
goto g
}
aJ=2
n=l+aJ
Y=z+aJ
g:if uint32(n)<uint32(l4){goto N
}
aK=n
O:Z=aK-F
goto d
x:l=F
z=aD
goto f
y:G=0
P:aF=G+(aC+az)
X=G+az
if uint32(aB)<=uint32(X){l=X
z=aF
goto f
}
aG=G+4
aH= *_i32(a,uint32(aF))
aI= *_i32(a,uint32(X))
if aH==aI{G=aG
goto P
}
Z=int32(uint32(base.I32_ctz(aI^aH))>>3)+aG
goto d
N:bw=int32(*_u8(a,uint32(Y)))
bx=int32(*_u8(a,uint32(n)))
aK=n+base.B2i32(bw==bx)
goto O
A:af=ac
goto B
C:ag=aQ
goto D
Q:f=v
g=w
h=P
i=Q
goto a
F:s=H
goto G
h:if uint32(l4-aR)<=uint32(t){aj=B
u=t
goto i
}
by=int32(*_u16(a,uint32(B)))
bz=int32(*_u16(a,uint32(t)))
if by!=bz{aj=B
u=t
goto i
}
a5=2
aj=B+a5
u=t+a5
i:if uint32(u)<uint32(l4){goto R
}
a6=u
S:ak=a6-L
goto e
H:B=aY
t=L
goto h
I:N=0
T:a1=N+(V+aS+(c+s))
ai=N+(s+(l3+aS))
if uint32(aU)<=uint32(ai){B=a1
t=ai
goto h
}
a2=N+4
a3= *_i32(a,uint32(a1))
a4= *_i32(a,uint32(ai))
if a3==a4{N=a2
goto T
}
ak=int32(uint32(base.I32_ctz(a3^a4))>>3)+a2
goto e
R:bA=int32(*_u8(a,uint32(aj)))
bB=int32(*_u8(a,uint32(u)))
a6=u+base.B2i32(bA==bB)
goto S
J:a7=l0+I<<3
*_i32(a,uint32(a7)+4)=d
*_i32(a,uint32(a7))=b+aT-c
if uint32(J-c)<uint32(d){goto U
}
O=J
V:al=I+1
if 4096<uint32(d){f=al
g=O
h=q
i=r
goto a
}
if d+l3==l4{f=al
g=O
h=q
i=r
goto a
}
v=al
w=O
a8=d
goto K
U:O=d+c
goto V
j:bd=aW-1
if bd==0{f=v
g=w
h=P
i=Q
goto a
}
be= *_i32(a,uint32(ba))
if uint32(af)<=uint32(be){H=bb
c=be
I=v
J=w
aW=bd
q=P
r=Q
K=bc
ah=a8
goto E
}
goto Q
W:a9=am+4
ba=a9
bb=d
P=q
Q=a9
bc=K
goto j
L: *_i32(a,uint32(r))=c
if uint32(ag)<uint32(c){goto W
}
f=v
g=w
h=q
i=C+12
goto a
M:ba=am
bb=H
P=am
Q=r
bc=d
goto j
}
func Fn15691(m*base.Module,l0 int32){a:=m.M
var ae,af,x,B,ag,ah,ai,aj,ak,r,C,al,am,an,bc,g int32
var ao,bd,d,ap,aq,ar,as,at,au,be,D,k,E,av,aw,ax int32
var ay,bf,F,b,az,aA,bg,bh,bi,bj,c,bk,aB,bl,i,aC int32
var s,bm,aD,G,bn,bo,H,bp,bq,br,I,J,aE,aF,aG,bs int32
var bt,bu,K,aH,aI,aJ,j,aK,t,bv,aL,L,bw,bx,N,by int32
var bz,O,aM,P,Q,R,u,aN,S,aO,aP,bA,v,h,aQ,bB int32
var e,aR,aS,aT,aU,aV,bC,T,l,U,aW,aX,aY,aZ,bD,V int32
var f,a0,a1,bE,bF,bG,bH,a2,o,bI,bJ,bK,bL,bM,a3,bN int32
var bO,W,bP,y,z,bQ,X,Y,Z,a4,bR,a5,w,bS,a6,bT int32
var a7,bU,bV,bW,bX,aa,bY,a8,ab,A,bZ,b0,b1,n,b2,b3 int32
var b4,b5,a9,b6,ba,b7,b8,b9,ca,cb,cc,ac,ad,bb,cd,ce int32
var cf,cg,p,q,ch,ci,cj,ck,cl,cm,cn,co int32
ae=0
af= *_i32(a,uint32(l0))
x=af
B=af
u:ag=int32(*_u8(a,uint32(x)))
ah=ag-9
if int32(1)<<(uint(ah)%32)&8388627!=0{goto v
}
ai=0
w:if ai!=0{goto x
}
r=x+1
C=B
al=ag
y:am=al&255-9
if 23<uint32(am){goto j
}
if int32(1)<<(uint(am)%32)&8388627==0{goto j
}
*_i32(a,uint32(l0))=r
an=1
bc=int32(*_u8(a,uint32(r)))
r=r+an
C=C+an
al=bc
goto y
b:return
e:if p==0{goto k
}
ch= *_i32(a,uint32(l0)+16)
ci= *_i32(a,uint32(ch)+4)
if ci!=0{goto k
}
cj= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[cj].(func(*base.Module,int32))(m,p)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
k:if q==0{goto b
}
cl= *_i32(a,uint32(l0)+16)
cm= *_i32(a,uint32(cl)+4)
if cm!=0{goto b
}
cn= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[cn].(func(*base.Module,int32))(m,q)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto b
l: *_i32(a,uint32(l0)+8)=bb
cd= *_i32(a,uint32(l0)+16)
ce= *_i32(a,uint32(cd)+4)
if ce!=0{p=ac
q=ad
goto e
}
cf= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[cf].(func(*base.Module,int32))(m,c)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
p=ac
q=ad
goto e
m:u=b+2
aN=aI
S=aH
z:aO=aN&255-9
if 23<uint32(aO){goto n
}
if int32(1)<<(uint(aO)%32)&8388627==0{goto n
}
*_i32(a,uint32(l0))=u
aP=1
bA=int32(*_u8(a,uint32(u)))
u=u+aP
aN=bA
S=S+aP
goto z
A: *_i32(a,uint32(l0)+8)= -1
return
v:ai=base.B2i32(uint32(ah)<=23)
goto w
x:aj=1
ak=x+aj
*_i32(a,uint32(l0))=ak
x=ak
B=B+aj
goto u
o:goto A
B:g=r-1
ao=50000
bd=m.G0
d=bd-16
m.G0=d
ap=58
aq=int32(*_i8(a,uint32(g)))
if aq<0{goto C
}
as=aq&255
if ap==as{b=g
goto c
}
*_i32(a,uint32(d)+12)=1
at=as
D:au=0
be=Fn15206(m,at,au)
a=m.M
if be==0{b=g
goto c
}
D= *_i32(a,uint32(d)+12)
if uint32(ao)<uint32(D){goto p
}
k=g+D
E=ao-D
E:av=int32(*_i8(a,uint32(k)))
if 0<=av{goto F
}
*_i32(a,uint32(d)+12)=4
ax=Fn15595(m,k,d+12)
a=m.M
if ax<0{b=k
goto c
}
ay=ax
G:bf=Fn15205(m,ay,au)
a=m.M
if bf==0{b=k
goto c
}
F= *_i32(a,uint32(d)+12)
if uint32(E)<uint32(F){goto p
}
k=k+F
E=E-F
goto E
j:goto B
H: *_i32(a,uint32(l0))=b
bt= *_i32(a,uint32(l0)+8)
if bt<0{goto b
}
bu=int32(*_u8(a,uint32(b)))
if bu==58{goto I
}
j= *_i32(a,uint32(l0)+16)
aK= *_i32(a,uint32(j)+20)
t= *_i32(a,uint32(j)+24)
if aK<t{goto J
}
if t<=0{goto K
}
if 178956970<uint32(t){goto L
}
aL=1
L=int32(uint32(t+aL)>>(uint(aL)%32))+t
M:bw= *_i32(a,uint32(j)+28)
bx= *(*int32)(unsafe.Add(a,_consts[87]))
N=m.T0[bx].(func(*base.Module,int32,int32)int32)(m,bw,L*12)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if N==0{goto N
}
*_i32(a,uint32(j)+24)=L
*_i32(a,uint32(j)+28)=N
bz= *_i32(a,uint32(j)+20)
O=bz
aM=N
O: *_i32(a,uint32(j)+20)=O+1
P=aM+O*12
*_i32(a,uint32(P)+8)=0
*_i32(a,uint32(P)+4)=c
*_i32(a,uint32(P))=4
return
q:bk= *_i32(a,uint32(l0)+8)
if bk<0{goto b
}
aB= *_i32(a,uint32(l0))
bl=int32(*_u8(a,uint32(aB)))
if bl==42{goto P
}
*_i32(a,uint32(l0)+8)=1
return
Q:if b==0{goto q
}
if b==g{goto q
}
az=b-C
aA= *_i32(a,uint32(l0)+12)
if aA!=0{goto R
}
bi=Fn15577(m,g,az)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
c=bi
S:if c!=0{goto H
}
*_i32(a,uint32(l0))=b
*_i32(a,uint32(l0)+8)= -1
return
c:m.G0=d+16
goto Q
C: *_i32(a,uint32(d)+12)=4
ar=Fn15595(m,g,d+12)
a=m.M
if 0<=ar{at=ar
goto D
}
b=g
goto c
p:b=0
goto c
F:aw=av&255
if ap==aw{b=k
goto c
}
*_i32(a,uint32(d)+12)=1
ay=aw
goto G
R:bg=Fn15102(m,aA,g,az)
a=m.M
bh=m.ExcPending
if bh==0{c=bg
goto S
}
a:return
P:i= *_i32(a,uint32(l0)+16)
aC= *_i32(a,uint32(i)+20)
s= *_i32(a,uint32(i)+24)
if aC<s{goto T
}
if s<=0{goto U
}
if 178956970<uint32(s){goto o
}
aD=1
G=int32(uint32(s+aD)>>(uint(aD)%32))+s
V:bn= *_i32(a,uint32(i)+28)
bo= *(*int32)(unsafe.Add(a,_consts[87]))
H=m.T0[bo].(func(*base.Module,int32,int32)int32)(m,bn,G*12)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if H==0{goto o
}
*_i32(a,uint32(i)+24)=G
*_i32(a,uint32(i)+28)=H
bq= *_i32(a,uint32(l0))
br= *_i32(a,uint32(i)+20)
I=bq
J=br
aE=H
W: *_i32(a,uint32(i)+20)=J+1
aF=aE+J*12
aG=0
*_i32(a,uint32(aF)+8)=aG
*_i64(a,uint32(aF))=4
bs=int32(*_u8(a,uint32(I)))
if bs==aG{goto b
}
*_i32(a,uint32(l0))=I+1
return
T:bm= *_i32(a,uint32(i)+28)
I=aB
J=aC
aE=bm
goto W
U:G=10
goto V
h:ac=0
ad=Q
bb=R
goto l
X:if int32(base.Ui32(int32(8388627))>>(uint(aJ)%32))&1==0{goto m
}
Q=0
R=K
goto h
I:K=1
aH=b+K
*_i32(a,uint32(l0))=aH
aI=int32(*_u8(a,uint32(b)+1))
aJ=(aI-9)&255
if uint32(aJ)<24{goto X
}
goto m
J:bv= *_i32(a,uint32(j)+28)
O=aK
aM=bv
goto O
K:L=10
goto M
L:Q=ae
R= -1
goto h
N:Q=ae
R= -1
goto h
Y:v=0
h=u-1
aQ=50000
bB=m.G0
e=bB-16
m.G0=e
aR=int32(*_i8(a,uint32(h)))
if aR<v{goto Z
}
aT=aR&255
if v==aT{f=h
goto d
}
*_i32(a,uint32(e)+12)=1
aU=aT
aa:aV=0
bC=Fn15206(m,aU,aV)
a=m.M
if bC==0{f=h
goto d
}
T= *_i32(a,uint32(e)+12)
if uint32(aQ)<uint32(T){goto r
}
l=h+T
U=aQ-T
ab:aW=int32(*_i8(a,uint32(l)))
if 0<=aW{goto ac
}
*_i32(a,uint32(e)+12)=4
aY=Fn15595(m,l,e+12)
a=m.M
if aY<0{f=l
goto d
}
aZ=aY
ad:bD=Fn15205(m,aZ,aV)
a=m.M
if bD==0{f=l
goto d
}
V= *_i32(a,uint32(e)+12)
if uint32(U)<uint32(V){goto r
}
l=l+V
U=U-V
goto ab
n:goto Y
i:bI=int32(*_u8(a,uint32(c)))
if bI!=120{goto f
}
bJ=int32(*_u8(a,uint32(c)+1))
if bJ!=109{goto f
}
bK=int32(*_u8(a,uint32(c)+2))
if bK!=108{goto f
}
bL=int32(*_u8(a,uint32(c)+3))
if bL!=0{goto f
}
bM= *_i32(a,uint32(l0)+16)
a3= *_i32(a,uint32(bM)+4)
if a3==0{goto ae
}
bN=Fn15102(m,a3,8994066,-1)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
n=bN
s:b2= *_i32(a,uint32(l0)+16)
b3= *_i32(a,uint32(b2)+4)
if b3==0{goto af
}
ag:if o==0{goto ah
}
ca= *_i32(a,uint32(l0)+16)
cb=Fn15690(m,l0,ca,4,o,n)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb!=0{p=n
q=o
goto e
}
goto b
ai:if f==0{o=v
goto i
}
if f==h{o=v
goto i
}
a0=f-S
a1= *_i32(a,uint32(l0)+12)
if a1!=0{goto aj
}
bG=Fn15577(m,h,a0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
a2=bG
ak: *_i32(a,uint32(l0))=f
o=a2
goto i
d:m.G0=e+16
goto ai
Z: *_i32(a,uint32(e)+12)=4
aS=Fn15595(m,h,e+12)
a=m.M
if 0<=aS{aU=aS
goto aa
}
f=h
goto d
r:f=0
goto d
ac:aX=aW&255
if v==aX{f=l
goto d
}
*_i32(a,uint32(e)+12)=1
aZ=aX
goto ad
aj:bE=Fn15102(m,a1,h,a0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
a2=bE
goto ak
ae:b0=Fn15578(m,8994066)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
n=b0
goto s
f:W=0
bP= *_i32(a,uint32(l0)+28)
if W<bP{goto al
}
a8=W
am:ab=a8
A=0
t:bZ= *_i32(a,uint32(l0)+28)
if ab<bZ{n=A
goto s
}
ac=A
ad=o
bb=K
goto l
al:y=0
z=W
an:bQ= *_i32(a,uint32(l0)+24)
X= *_i32(a,uint32(bQ+y+4))
if X==c{goto ao
}
if X==0{goto ap
}
if c==0{goto aq
}
Y=X
Z=c
ar:a4=int32(*_u8(a,uint32(Y)))
bR=int32(*_u8(a,uint32(Z)))
if a4!=bR{goto as
}
a5=1
if a4!=0{Y=Y+a5
Z=Z+a5
goto ar
}
w=1
g:if w!=0{goto at
}
aa=z+1
bY= *_i32(a,uint32(l0)+28)
if aa<bY{y=y+8
z=aa
goto an
}
a8=aa
goto am
ao:w=1
goto g
ap:w=0
goto g
aq:w=0
goto g
as:w=0
goto g
at:bS= *_i32(a,uint32(l0)+24)
a6= *_i32(a,uint32(bS+y))
bT= *_i32(a,uint32(l0)+16)
a7= *_i32(a,uint32(bT)+4)
if a7!=0{goto au
}
bW=Fn15578(m,a6)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
ab=z
A=bW
goto t
au:bU=Fn15102(m,a7,a6,-1)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
ab=z
A=bU
goto t
af:b4= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[b4].(func(*base.Module,int32))(m,c)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto ag
ah:a9= *_i32(a,uint32(l0))
b6=int32(*_u8(a,uint32(a9)))
if b6!=42{*_i32(a,uint32(l0)+8)=1
p=n
q=0
goto e
}
*_i32(a,uint32(l0))=a9+1
ba=0
b7= *_i32(a,uint32(l0)+16)
b8=Fn15690(m,l0,b7,4,ba,n)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8!=0{p=n
q=ba
goto e
}
goto b
goto b
}
func Fn15813(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,a3,a4,a5,a6,W,X,Y,Z,aa,ab,ac,a7,d,a8,ad int32
var i,n,ae,x,a9,y,ba,bb,bc,bd,be,bf,bg,bh,af,ag int32
var ah,e,ai,bi,b,bj,bk,bl,aj,z,A,c,B,ak,al,C int32
var q,bm,D,am,an,f,E,o,F,bn,ao,G,bo,bp,bq,H int32
var ap,aq,ar,as,br,at,bs,au,av,aw,I,bt,r,bu,J,ax int32
var ay,g,K,p,L,bv,az,N,bw,bx,by,O,aA,aB,aC,aD int32
var bz,aE,bA,aF,aG,aH,aI,P,Q,aJ,j,s,R,bB,bC,bD int32
var bE,aK,k,t,bF,bG,bH,aL,aM,bI,bJ,bK,aN,bL,bM,aO int32
var bN,bO,bP,aP,bQ,bR,bS,bT,bU,S,bV,bW,aQ,aR,h,aS int32
var aT,u,aU,bX,bY,T,v,bZ,aV,aW,aX,b0,aY,b1,b2,b3 int32
var U,w,aZ,V,a0,b4,b5,b6,a1,b7,b8,a2,b9,ca,cb int32
l=0
a3=m.G0
a4=m.G4
if a3-a4<65536{goto o
}
a5=m.G0
m.G0=a5-32
a6= *_i32(a,uint32(l1)+36)
if a6!=0{goto d
}
W=0
X= *_i32(a,uint32(l0)+24)
if X!=0{goto p
}
ac=W
q:a7= *(*int32)(unsafe.Add(a,_consts[88]))
d=m.T0[a7].(func(*base.Module,int32)int32)(m,ac)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if d==0{aV=l
goto f
}
ad= *_i32(a,uint32(l0)+24)
if ad==0{goto r
}
i=ad
n=d
ae=l
x=l
s:a9= *(*int32)(unsafe.Add(a,_consts[88]))
y=m.T0[a9].(func(*base.Module,int32)int32)(m,12)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(n))=y
if y==0{T=x
goto g
}
*_i32(a,uint32(y))=i
bb= *_i32(a,uint32(i))
bc=Fn15824(m,l1,i,2)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(n))
*_i32(a,uint32(be)+4)=bc
bf=Fn15824(m,l1,i,1)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(n))
*_i32(a,uint32(bh)+8)=bf
af=x+1
ag=ae+base.B2i32(bb==3)
ah= *_i32(a,uint32(i)+32)
if ah!=0{i=ah
n=n+4
ae=ag
x=af
goto s
}
e=af
ai=base.B2i32(ag==0)
t:bi= *(*int32)(unsafe.Add(a,_consts[88]))
b=m.T0[bi].(func(*base.Module,int32)int32)(m,16)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if b==0{T=e
goto g
}
*_i32(a,uint32(b)+12)=0
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(b))=e
bk=Fn15163(m,e)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(b)+4)=bk
if e==0{goto u
}
aj=1
z=l
v:A= *_i32(a,uint32(d+z<<2))
c=z+1
if uint32(c)<uint32(e){goto w
}
x:P=0
Q= *_i32(a,uint32(A)+4)
if Q==P{u=P
goto h
}
aJ= *_i32(a,uint32(Q))
if aJ==0{u=P
goto h
}
j=aj
s=aJ
R=Q
y:bB= *_i32(a,uint32(s))
switch bB-3{case 0:goto z
case 1:goto A
default:h= -1
}
e:aS=R+4
aT= *_i32(a,uint32(aS))
if aT!=0{j=h
s=aT
R=aS
goto y
}
u=h
h:if e!=c{aj=u
z=c
goto v
}
aU=u
B: *_i32(a,uint32(l0)+20)=b
*_i32(a,uint32(b)+12)=d
if ai==0{goto C
}
D:switch aU-1{case 0:goto E
case 1:goto F
default:}
d:cb=m.G0
m.G0=cb+32
return
o:base.Wasm_trap_unreachable()
for{}
p:Y=W
Z=X
G:aa=Y+4
ab= *_i32(a,uint32(Z)+32)
if ab!=0{Y=aa
Z=ab
goto G
}
ac=aa
goto q
i:if U!=0{goto H
}
I:b9= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[b9].(func(*base.Module,int32))(m,d)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto d
f:aW=0
aX= *_i32(a,uint32(l1)+12)
if aX==aW{goto J
}
aY=aW
K:b1= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=b1+1
b2= *_i32(a,uint32(l1))
Fn15147(m,aX,aY,b2,18,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if d==0{goto d
}
U=aV
goto i
a:return
g:if l1!=0{aV=T
goto f
}
v=0
Fn15147(m,v,v,v,18,v)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
U=T
goto i
r:e=l
ai=1
goto t
u:aU=1
goto B
w:B=c
L:ak=d+B<<2
al= *_i32(a,uint32(ak))
if al==0{goto b
}
C= *_i32(a,uint32(A)+4)
if C==0{goto c
}
q= *_i32(a,uint32(al)+4)
if q==0{goto c
}
bm= *_i32(a,uint32(C))
if bm==0{goto c
}
D= *_i32(a,uint32(q))
if D==0{goto c
}
am=q+4
if D!=0{goto M
}
an=0
N:f=C
E=D
o=am
F=an
j:if F==0{goto O
}
bo= *_i32(a,uint32(f))
bp=Fn15825(m,bo,E)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp==0{goto P
}
H= *_i32(a,uint32(o))
ap=o+4
if H==0{au=f
av=H
aw=ap
goto k
}
aq=f
ar=H
as=ap
Q:f=aq
E=ar
o=as
F=1
goto j
b:aI=B+1
if aI!=e{B=aI
goto L
}
goto x
c:I= *_i32(a,uint32(A)+8)
if I==0{goto b
}
bt= *_i32(a,uint32(ak))
r= *_i32(a,uint32(bt)+8)
if r==0{goto b
}
bu= *_i32(a,uint32(I))
if bu==0{goto b
}
J= *_i32(a,uint32(r))
if J==0{goto b
}
ax=r+4
if J!=0{goto R
}
ay=0
S:g=I
K=J
p=ax
L=ay
l:if L==0{goto T
}
bw= *_i32(a,uint32(g))
bx=Fn15825(m,bw,K)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx==0{goto U
}
O= *_i32(a,uint32(p))
aA=p+4
if O==0{aF=g
aG=O
aH=aA
goto m
}
aB=g
aC=O
aD=aA
V:g=aB
K=aC
p=aD
L=1
goto l
M:an=1
goto N
k:f=au
E=av
o=aw
F=0
goto j
P:br= *_i32(a,uint32(l0)+4)
at=0
Fn15809(m,l1,br,1021,9757571,at,at)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto c
O:bn= *_i32(a,uint32(f)+4)
if bn==0{goto c
}
ao=f+4
G= *_i32(a,uint32(q))
if G==0{au=ao
av=G
aw=o
goto k
}
aq=ao
ar=G
as=am
goto Q
R:ay=1
goto S
m:g=aF
K=aG
p=aH
L=0
goto l
U:bz= *_i32(a,uint32(l0)+4)
aE=0
Fn15809(m,l1,bz,1001,9757612,aE,aE)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto b
T:bv= *_i32(a,uint32(g)+4)
if bv==0{goto b
}
az=g+4
N= *_i32(a,uint32(r))
if N==0{aF=az
aG=N
aH=p
goto m
}
aB=az
aC=N
aD=ax
goto V
A:k= *_i32(a,uint32(s)+12)
t= *_i32(a,uint32(s)+8)
if t!=0{goto W
}
if k==0{goto X
}
aP= *_i32(a,uint32(b)+4)
bQ=int32(*_u8(a,uint32(k)))
if bQ==0{goto Y
}
bT=Fn15173(m,aP,8406260,k,c)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
S=bT
n:bV= *_i32(a,uint32(R))
bW= *_i32(a,uint32(bV)+40)
if bW!=0{goto Z
}
aQ=j
aa:if S!=0{goto ab
}
aR=aQ
ac:h=aR
goto e
z:bC= *_i32(a,uint32(b)+4)
bD=Fn15173(m,bC,8450980,0,c)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD!=0{goto ad
}
aK=j
ae:h=aK
goto e
ad:aK= -1
goto ae
W:if k==0{goto af
}
aM= *_i32(a,uint32(b)+4)
bI=int32(*_u8(a,uint32(k)))
if bI==0{goto ag
}
bL=Fn15173(m,aM,t,k,c)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL!=0{goto ah
}
aO=j
ai:h=aO
goto e
af:bF= *_i32(a,uint32(b)+4)
bG=Fn15173(m,bF,t,0,c)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG!=0{goto aj
}
aL=j
ak:h=aL
goto e
aj:aL= -1
goto ak
ag:bJ=Fn15173(m,aM,t,0,c)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ!=0{goto al
}
aN=j
am:h=aN
goto e
al:aN= -1
goto am
ah:aO= -1
goto ai
X:bN= *_i32(a,uint32(b)+4)
bO=Fn15173(m,bN,8406260,0,c)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
S=bO
goto n
Y:bR=Fn15173(m,aP,8406260,0,c)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
S=bR
goto n
Z:aQ=2
goto aa
ab:aR= -1
goto ac
C:bX=int32(*_u16(a,uint32(l0)+50))
bY=bX|8
*_u16(a,uint32(l0)+50)=uint16(bY)
goto D
F: *_i32(a,uint32(b)+8)=3
goto d
E: *_i32(a,uint32(b)+8)=1
goto d
J:b0= *_i32(a,uint32(l1)+4)
aY=b0
goto K
H:w=d
aZ=U
an:V= *_i32(a,uint32(w))
if V!=0{goto ao
}
ap:a2=aZ-1
if a2!=0{w=w+4
aZ=a2
goto an
}
goto I
ao:a0= *_i32(a,uint32(V)+4)
if a0!=0{goto aq
}
a1=V
ar:b7= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[b7].(func(*base.Module,int32))(m,a1)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto ap
aq:b4= *(*int32)(unsafe.Add(a,_consts[86]))
m.T0[b4].(func(*base.Module,int32))(m,a0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *_i32(a,uint32(w))
a1=b6
goto ar
}
func Fn16929(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ar,as,at,f,au,av,aw,ax,ay,l,az,D,aA,aB,n,E int32
var F,aC,aD,aE,aF,aG,aH,aI,aJ,aK,o,aL,G,aM,H,k int32
var p,q,I,aN,aO,i,aP,J,aQ,aR,aS,K,r,L,aT,N int32
var O,aU,aV,P,s,Q,t,R,S,aW,T,U,V,aX,W,h int32
var c,aY,aZ,a0,u,v,a1,X,a2,w,x,a3,e,a4,a5,a6 int32
var y,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl int32
var bm,bn,bo,Y,bp,bq,Z,br,z,bs,aa,bt,bu,A,ab,ac int32
var bv,bw,bx,by,bz,bA,bB,g,bC,bD,bE,bF,d,bG,bH,bI int32
var bJ,ad,bK,bL,bM,bN,ae,bO,bP,bQ,bR,bS,af,ag,ah,bT int32
var bU,bV,j,ai,aj,bW,bX,bY,bZ,b0,b1,ak,al,b2,am,an int32
var B,ao,ap,b int32
var b3,b4,aq,b5,C int64
ar=m.G0
as=m.G4
if ar-as<65536{goto o
}
at=m.G0
f=at-16
m.G0=f
au= *_i32(a,uint32(l0)+32)
av=Fn16288(m,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if av==0{goto p
}
ax= *_i32(a,uint32(l0)+940)
ay= *_i32(a,uint32(ax)+284)
l=0
if l0==l{n=l
goto f
}
az= *_i32(a,uint32(l0))
if az!=0{n=l
goto f
}
D= *_i32(a,uint32(l0)+48)
if D!=0{goto q
}
aB= *_i32(a,uint32(l0)+44)
n=aB
f:E=n
r:F=0
aC=Fn17205(m,E,49,F,F)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if uint32(ay)<uint32(256-aC){goto s
}
if l1!=22{goto c
}
aE= *_i32(a,uint32(l0)+184)
if aE!=0{goto c
}
aF= *_i32(a,uint32(l0)+180)
aG= *_i32(a,uint32(l0)+940)
aH= *_i32(a,uint32(aG)+292)
if aF==aH+12{goto c
}
b= -1
a:m.G0=f+16
return b
o:base.Wasm_trap_unreachable()
for{}
b:return 0
p:b= -1
goto a
q:aA=Fn14761(m,D)
a=m.M
E=aA
goto r
s:b= -1
goto a
c:aI= *_i32(a,uint32(l0)+2732)
aJ= *_i32(a,uint32(l0)+2724)
aK= *_i32(a,uint32(aJ)+84)
o=m.T0[aK].(func(*base.Module,int32)int32)(m,aI)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
*_i32(a,uint32(l0)+52)=1
G= *_i32(a,uint32(l0)+180)
if G!=0{goto t
}
u:b=0
goto a
t:aM=base.B2i32(l1!=22)
H=G
k=0
p=1
v:if l1!=22{i=k
goto d
}
q= *_i32(a,uint32(l0)+184)
if q==0{i=k
goto d
}
if k!=0{goto w
}
aN= *_i32(a,uint32(l0)+940)
aO= *_i32(a,uint32(aN)+300)
i=aO
d:aP= *_i32(a,uint32(l0)+44)
J=0
aQ=Fn17205(m,aP,13,J,J)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
aS= *_i32(a,uint32(l0)+940)
K= *_i32(a,uint32(aS)+284)
r=K-(aQ+o)
if uint32(r)<=uint32(K){goto x
}
L=0
y:if uint32(L)<=12{goto z
}
s=r
A:Q= *_i32(a,uint32(l0)+180)
if uint32(Q)<uint32(s){goto B
}
t=s
C:R= *_i32(a,uint32(l0)+1896)
if R==0{goto g
}
S=int32(*_u8(a,uint32(R)+768))
if 3<uint32((S-1)&255){goto g
}
T=int32(256)<<(uint(S)%32)
D:if uint32(T)<uint32(t){goto E
}
h=t
F:if aM==0{goto G
}
H:bj= *_i32(a,uint32(l0)+172)
bk= *_i32(a,uint32(bj)+4)
bl= *_i32(a,uint32(l0)+184)
bm=Fn16661(m,l0,l1,bk+bl,h,f+12)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
if l1!=22{goto e
}
bo= *_i32(a,uint32(l0)+944)
if bo==0{goto e
}
Y= *_i32(a,uint32(l0)+184)
if Y==0{goto e
}
bp= *_i32(a,uint32(l0)+172)
bq= *_i32(a,uint32(bp)+4)
Z=bq+Y
br= *_i32(a,uint32(f)+8)
*_i32(a,uint32(Z)+8)=br
b4= *_i64(a,uint32(f))
*_i64(a,uint32(Z))=b4
e:if bm<=0{goto I
}
bB= *_i32(a,uint32(f)+12)
if bB!=h{goto J
}
if l1!=22{j=h
goto h
}
g= *_i32(a,uint32(l0)+940)
bC= *_i32(a,uint32(g)+372)
if bC!=0{j=h
goto h
}
bD= *_i32(a,uint32(l0)+172)
bE= *_i32(a,uint32(bD)+4)
bF= *_i32(a,uint32(l0)+184)
d=bE+bF
if i!=0{goto i
}
bG= *_i32(a,uint32(l0)+36)
if bG==256{goto i
}
bH=int32(*_u8(a,uint32(g)+288))
*_u8(a,uint32(d))=uint8(bH)
bI=int32(*_u16(a,uint32(g)+294))
*_u8(a,uint32(d)+1)=uint8(bI)
bJ= *_i32(a,uint32(g)+292)
ad=8
bK=int32(uint32(bJ)>>(uint(ad)%32))
*_u8(a,uint32(d)+2)=uint8(bK)
bL= *_i32(a,uint32(g)+292)
*_u8(a,uint32(d)+3)=uint8(bL)
bM=int32(*_u8(a,uint32(g)+297))
*_u8(a,uint32(d)+4)=uint8(bM)
bN=int32(*_u8(a,uint32(g)+296))
ae=0
*_u8(a,uint32(d)+8)=uint8(ae)
*_u16(a,uint32(d)+6)=uint16(ae)
*_u8(a,uint32(d)+5)=uint8(bN)
bO=int32(*_u16(a,uint32(g)+294))
*_u8(a,uint32(d)+9)=uint8(bO)
bP= *_i32(a,uint32(g)+292)
bQ=int32(uint32(bP)>>(uint(ad)%32))
*_u8(a,uint32(d)+10)=uint8(bQ)
bR= *_i32(a,uint32(g)+292)
*_u8(a,uint32(d)+11)=uint8(bR)
bS= *_i32(a,uint32(f)+12)
ag=d
ah=bS
K:bT=Fn16316(m,l0,ag,ah)
a=m.M
bU=m.ExcPending
if bU!=0{goto b
}
if bT==0{goto L
}
bV= *_i32(a,uint32(f)+12)
j=bV
h:ai= *_i32(a,uint32(l0)+180)
if j==ai{goto M
}
ak=ai-j
*_i32(a,uint32(l0)+180)=ak
al= *_i32(a,uint32(l0)+940)
*_i32(a,uint32(al)+304)=0
b2= *_i32(a,uint32(l0)+184)
*_i32(a,uint32(l0)+184)=b2+j
am=j-12
*_i32(a,uint32(f)+12)=am
an=am+i
*_i32(a,uint32(al)+300)=an
B=ak
ao=an
ap=p
N:if B!=0{H=B
k=ao
p=ap
goto v
}
goto u
w:if!(uint32(q)<13){I=12
*_i32(a,uint32(l0)+180)=H+I
*_i32(a,uint32(l0)+184)=q-I
i=k
goto d
}
b= -1
goto a
x:L=r
goto y
z:aT= *_i32(a,uint32(l0)+44)
N=0
O=Fn17205(m,aT,11,N,N)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
if O<=0{goto O
}
aV= *_i32(a,uint32(l0)+940)
P= *_i32(a,uint32(aV)+284)
if uint32(P)<=uint32(o+12){goto P
}
s=P-o
goto A
O: *_i32(a,uint32(l0)+52)=2
b=O
goto a
P:b= -1
goto a
B:t=Q
goto C
g:aW= *_i32(a,uint32(l0)+2044)
T=aW
goto D
E:U= *_i32(a,uint32(l0)+1896)
if U==0{goto j
}
V=int32(*_u8(a,uint32(U)+768))
if 3<uint32((V-1)&255){goto j
}
W=int32(256)<<(uint(V)%32)
Q:h=W
goto F
j:aX= *_i32(a,uint32(l0)+2044)
W=aX
goto Q
G:if uint32(h)<12{goto R
}
c= *_i32(a,uint32(l0)+940)
*_i32(a,uint32(c)+304)=h-12
*_i32(a,uint32(c)+300)=i
aY= *_i32(a,uint32(l0)+944)
if aY==0{goto S
}
u= *_i32(a,uint32(l0)+172)
v= *_i32(a,uint32(l0)+184)
if v==0{goto T
}
a1= *_i32(a,uint32(u)+4)
X=a1+v
b3= *_i64(a,uint32(X))
*_i64(a,uint32(f))=b3
a2= *_i32(a,uint32(X)+8)
*_i32(a,uint32(f)+8)=a2
w=v
x=u
k:a3= *_i32(a,uint32(x)+4)
e=a3+w
a4=int32(*_u8(a,uint32(c)+288))
*_u8(a,uint32(e))=uint8(a4)
a5=int32(*_u16(a,uint32(c)+294))
*_u8(a,uint32(e)+1)=uint8(a5)
a6= *_i32(a,uint32(c)+292)
y=8
a7=int32(uint32(a6)>>(uint(y)%32))
*_u8(a,uint32(e)+2)=uint8(a7)
a8= *_i32(a,uint32(c)+292)
*_u8(a,uint32(e)+3)=uint8(a8)
a9=int32(*_u8(a,uint32(c)+297))
*_u8(a,uint32(e)+4)=uint8(a9)
ba=int32(*_u8(a,uint32(c)+296))
*_u8(a,uint32(e)+5)=uint8(ba)
bb=int32(*_u16(a,uint32(c)+302))
*_u8(a,uint32(e)+6)=uint8(bb)
bc= *_i32(a,uint32(c)+300)
bd=int32(uint32(bc)>>(uint(y)%32))
*_u8(a,uint32(e)+7)=uint8(bd)
be= *_i32(a,uint32(c)+300)
*_u8(a,uint32(e)+8)=uint8(be)
bf=int32(*_u16(a,uint32(c)+306))
*_u8(a,uint32(e)+9)=uint8(bf)
bg= *_i32(a,uint32(c)+304)
bh=int32(uint32(bg)>>(uint(y)%32))
*_u8(a,uint32(e)+10)=uint8(bh)
bi= *_i32(a,uint32(c)+304)
*_u8(a,uint32(e)+11)=uint8(bi)
goto H
R:b= -1
goto a
S:aZ= *_i32(a,uint32(l0)+184)
a0= *_i32(a,uint32(l0)+172)
w=aZ
x=a0
goto k
T:w=0
x=u
goto k
I:if p==0{goto U
}
z=0
if l0==z{A=z
goto l
}
bs= *_i32(a,uint32(l0))
if bs!=0{A=z
goto l
}
aa= *_i32(a,uint32(l0)+48)
if aa!=0{goto V
}
bu= *_i32(a,uint32(l0)+44)
A=bu
l:ab=A
W:ac=0
bv=Fn17205(m,ab,43,ac,ac)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
if bv<=0{goto X
}
aq=0
if l0==0{C=aq
goto m
}
bx= *_i32(a,uint32(l0))
if bx!=0{C=aq
goto m
}
b5= *_i64(a,uint32(l0)+2008)
C=b5
m:if C&4096!=0{goto Y
}
by=Fn16288(m,l0)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
if by==0{goto Z
}
bA= *_i32(a,uint32(l0)+180)
B=bA
ao=i
ap=0
goto N
U:b= -1
goto a
V:bt=Fn14761(m,aa)
a=m.M
ab=bt
goto W
X:b= -1
goto a
Y:b= -1
goto a
Z:b= -1
goto a
J:b= -1
goto a
i:af=12
ag=d+af
ah=h-af
goto K
L:b= -1
goto a
M:aj= *_i32(a,uint32(l0)+944)
if aj!=0{goto aa
}
n: *_i64(a,uint32(l0)+180)=0
b=1
goto a
aa:bW= *_i32(a,uint32(l0)+36)
bX= *_i32(a,uint32(l0)+172)
bY= *_i32(a,uint32(bX)+4)
bZ= *_i32(a,uint32(l0)+184)
b0= *_i32(a,uint32(l0)+948)
m.T0[aj].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,1,bW,l1,bY,bZ+j,au,b0)
a=m.M
b1=m.ExcPending
if b1!=0{goto b
}
goto n
goto n
}
func Fn17297(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var E,d4,d5,d6,bF,d7,d8,d9,ea,eb,ec,bG,ed,ee,ef,eg int32
var r,F,eh,c,ei,d,ej,ek,el,av,s,aw,bH,bI,ax,bJ int32
var ay,az,bK,aA,aB,bL,aC,aD,bM,bN,bO,bP,aE,t,bQ,bR int32
var bS,u,bT,bU,bV,bW,bX,bY,aF,bZ,b0,b1,em,en,eo,b int32
var G,aG,ep,eq,b2,er,aH,es,b3,b4,g,v,et,eu,b5,ev int32
var ew,w,ex,ey,b6,b7,b8,b9,aI,f,ca,cb,cc,cd,aJ,x int32
var ce,H,I,h,cf,cg,i,j,ch,J,ci,cj,ck,cl,cm,K int32
var aK,aL,aM,L,cn,aN,aO,co,N,cp,O,P,aP,cq,cr,cs int32
var ct,aQ,e,aR,k,l,n,cu,aS,cv,cw,cx,cy,Q,cz,aT int32
var cA,aU,cB,aV,cC,aW,cD,aX,cE,aY,aZ,cF,cG,cH,R,S int32
var T,U,y,V,cI,cJ,cK,a0,cL,cM,cN,a1,cO,W,X,Y int32
var a2,cP,cQ,cR,cS,a3,cT,cU,cV,cW,cX,a4,cY,a5,a6,Z int32
var aa,z,cZ,ab,c0,ac,ad,ez,a7,eA,c1,eB,c2,eC,a8,c3 int32
var c4,a9,c5,ba,eD,c6,c7,c8,o,p,q,c9,A,bb,bc,bd int32
var da,db,dc,ae,be,bf,bg,bh,B,dd,af,bi,de,df,C,ag int32
var ah,ai,aj,bj,bk,dg,dh,eE,di,dj,dk,eF,eG,bl,dl,eH int32
var dm,bm,eI,ak,dn,al,bn,bo,do,dp,eJ,eK,bp,bq,br,dq int32
var eL,eM,bs,eN,eO,dr,ds,am,eP,an,bt,eQ,dt,bu,du,ao int32
var eR,ap,bv,eS,dv,bw,dw int32
var eT,bx,eU,by,dx,dy,dz,dA,aq,dB,eV,dC,eW,ar,dD,eX int64
var dE,eY,dF,bz,dG,D,dH,eZ,dI,bA,dJ,e0,dK,e1,as,dL int64
var e2,dM,e3,dN,dO,bB,dP,dQ,e4,e5,dR,e6,e7,at,dS,e8 int64
var e9,dT,fa,fb,dU,bC,dV,dW,fc,fd,dX,bD,dY,fe,ff,dZ int64
var fg,fh,au,d0,fi,fj,d1,fk,fl,d2,d3,bE int64
E=0
d4= *_i32(a,uint32(l3)+4)
if d4==E{goto m
}
d8= *_i32(a,uint32(l3))
d9= *_i32(a,uint32(l3)+4)
ea= *_i32(a,uint32(d8+d9<<2-4))
if ea==0{goto n
}
Fn17286(m,l4)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
if l0==0{goto o
}
r=l0
p:F=Fn17288(m,l4)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
c=Fn17288(m,l4)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
d=Fn17288(m,l4)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
if d==0{goto b
}
ek=Fn17312(m,d,l3)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
if ek==0{goto b
}
av= *_i32(a,uint32(d))
s= *_i32(a,uint32(d)+4)
aw= *_i32(a,uint32(av+s<<2-4))
bH=0
bI=16
ax=int32(uint32(aw)>>(uint(bI)%32))
if ax!=0{goto q
}
bJ=bH
r:if ax!=0{goto s
}
ay=aw
t:az=int32(uint32(ay)>>8)
if az!=0{goto u
}
bK=0
v:if az!=0{goto w
}
aA=ay
x:aB=int32(uint32(aA)>>4)
if aB!=0{goto y
}
bL=0
z:if aB!=0{goto A
}
aC=aA
B:aD=int32(uint32(aC)>>2)
if aD!=0{goto C
}
bM=0
D:if aD!=0{goto E
}
bN=aC
F:bO=base.B2i32(aw!=bH)|bJ|bK|bL|bM+base.B2i32(1<uint32(bN))
bP=32
aE=base.I32_rem_s(bO,bP)
t=bP-bO
if s<=0{goto d
}
if s!=1{goto G
}
bZ=0
b0=E
H:b1=av+bZ<<2
em= *_i32(a,uint32(b1))
*_i32(a,uint32(b1))=int32(int64(em<<(uint(t)%32))|int64(b0))
d: *_i32(a,uint32(d)+12)=0
en=Fn17388(m,c,l2,t)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if en==0{goto b
}
b= *_i32(a,uint32(d)+4)
G= *_i32(a,uint32(c)+4)
if b<G{goto I
}
aG=b+1
ep=Fn17313(m,c,aG)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
if ep==0{goto b
}
b2=(b-G)<<2+4
if b2!=0{goto J
}
K: *_i32(a,uint32(c)+4)=aG
aH=aG
L:es= *_i32(a,uint32(d))
b3=es+b<<2
if b!=1{goto M
}
bx=0
N:b4= *_i32(a,uint32(c))
g= *_i32(a,uint32(b3-4))
v=aH-b
et=Fn17313(m,r,v)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if et==0{goto b
}
*_i32(a,uint32(r)+4)=v
b5= *_i32(a,uint32(l2)+12)
ev= *_i32(a,uint32(l3)+12)
*_i32(a,uint32(r)+12)=b5^ev
ew= *_i32(a,uint32(r))
w=b+1
ex=Fn17313(m,F,w)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
if ex==0{goto b
}
if 0<v{goto O
}
P: *_i32(a,uint32(c)+4)=b
*_i32(a,uint32(c)+12)=b5
dk=1
if l1==0{bl=dk
goto e
}
eF=Fn17390(m,l1,c,t)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
if eF!=0{bl=dk
goto e
}
b:bl=0
e:if l4!=0{goto Q
}
f:if bl==0{goto R
}
if l0!=0{goto S
}
T:if l1!=0{goto U
}
V:return 1
m:Fn17928(m)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
Fn17929(m,9120718,217,8438232)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
bF=0
Fn17930(m,3,103,bF,bF)
a=m.M
d7=m.ExcPending
if d7==0{return 0
}
a:return 0
n:Fn17928(m)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
Fn17929(m,9120718,227,8438232)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
bG=0
Fn17930(m,3,107,bG,bG)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
return 0
o:ef=Fn17288(m,l4)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
r=ef
goto p
q:bJ=bI
goto r
s:ay=ax
goto t
u:bK=8
goto v
w:aA=az
goto x
y:bL=4
goto z
A:aC=aB
goto B
C:bM=2
goto D
E:bN=aD
goto F
G:bQ=0
bR=bQ-aE
bS=int32(uint32(bR)>>8)|bR
u=av
bT=bQ
bU=E
W:bV= *_i32(a,uint32(u))
*_i32(a,uint32(u))=int32(int64(bV<<(uint(t)%32))|int64(bU))
bW=u+4
bX= *_i32(a,uint32(bW))
*_i32(a,uint32(bW))=int32(int64(int32(uint32(bV)>>(uint(aE)%32))&bS)|int64(bX<<(uint(t)%32)))
bY=int32(uint32(bX)>>(uint(aE)%32))&bS
aF=bT+2
if s&2147483646!=aF{u=u+8
bT=aF
bU=bY
goto W
}
if s&1==0{goto d
}
bZ=aF
b0=bY
goto H
I:aH=G
goto L
J:er= *_i32(a,uint32(c))
base.MemoryFill(m,er+G<<2,int32(0),b2)
goto K
M:eT=int64(*_u32(a,uint32(b3-8)))
bx=eT
goto N
O:b6=2
b7=4
b8=v<<(uint(b6)%32)
b9=b&3
aI=b4+b8
f=b4+aH<<(uint(b6)%32)-b7
ca=E
cb=ew+b8
X:cc=f-4
cd= *_i32(a,uint32(f))
if cd==g{h= -1
goto c
}
aJ= *_i32(a,uint32(cc))
if aI==f{goto Y
}
eU=int64(*_u32(a,uint32(f-8)))
by=eU
Z:x=Fn17291(m,cd,aJ,g)
a=m.M
dx=bx*base.I64_extend_i32_u(x)
if uint64(dx)<=uint64(base.I64_extend_i32_u(aJ-x*g)<<32|by){h=x
goto c
}
ce=1
H=aJ+g*(ce-x)
I=x-ce
dy=dx
aa:if uint32(H)<uint32(g){h=I
goto c
}
dz=dy-bx
if uint64(base.I64_extend_i32_u(H)<<32|by)<uint64(dz){H=H+g
I=I-1
dy=dz
goto aa
}
h=I
c:cf= *_i32(a,uint32(F))
cg= *_i32(a,uint32(d))
dA=0
if b<=0{goto ab
}
if 4<=uint32(b){goto ac
}
aK=cf
aL=cg
aM=b
dG=dA
ad:D=base.I64_extend_i32_u(h)
L=0
dH=dG
cn=aM
ae:eZ=int64(*_u32(a,uint32(aL+L)))
dI=eZ*D+dH
*_u32(a,uint32(aK+L))=uint32(dI)
aN=L+4
bA=int64(uint64(dI)>>32)
aO=cn-1
if aO!=0{L=aN
dH=bA
cn=aO
goto ae
}
if uint32(aM)<4{bB=bA
goto g
}
co=0
N=co
cp=co
dJ=bA
af:O=N+(aK+aN)
P=N+(aL+aN)
e0=int64(*_u32(a,uint32(P)))
dK=e0*D+dJ
*_u32(a,uint32(O))=uint32(dK)
aP=4
e1=int64(*_u32(a,uint32(P+aP)))
as=32
dL=e1*D+int64(uint64(dK)>>(uint(as)%64))
*_u32(a,uint32(O+aP))=uint32(dL)
cq=8
e2=int64(*_u32(a,uint32(P+cq)))
dM=e2*D+int64(uint64(dL)>>(uint(as)%64))
*_u32(a,uint32(O+cq))=uint32(dM)
cr=12
e3=int64(*_u32(a,uint32(P+cr)))
dN=e3*D+int64(uint64(dM)>>(uint(as)%64))
*_u32(a,uint32(O+cr))=uint32(dN)
dO=int64(uint64(dN)>>(uint(as)%64))
cs=cp+aP
if aO!=cs{N=N+16
cp=cs
dJ=dO
goto af
}
bB=dO
g:ct=base.I32_wrap_i64(bB)
ag:aQ= *_i32(a,uint32(F))
*_i32(a,uint32(aQ+b<<2))=ct
e=aI-4
aR=0
if w<=aR{goto ah
}
if 4<=uint32(w){goto ai
}
S=e
T=e
U=aQ
y=w
V=aR
aj:if y&1!=0{goto ak
}
cL=S
cM=T
cN=U
a1=V
cO=y
al:if y==1{a5=a1
goto h
}
W=cL
X=cM
Y=cN
a2=a1
cP=cO
am:cQ= *_i32(a,uint32(X))
cR=cQ-a2
cS= *_i32(a,uint32(Y))
*_i32(a,uint32(W))=cR-cS
a3=4
cT= *_i32(a,uint32(X+a3))
cU=base.B2i32(uint32(cR)<uint32(cS))+base.B2i32(uint32(cQ)<uint32(a2))
cV=cT-cU
cW= *_i32(a,uint32(Y+a3))
*_i32(a,uint32(W+a3))=cV-cW
cX=base.B2i32(uint32(cV)<uint32(cW))+base.B2i32(uint32(cT)<uint32(cU))
a4=8
cY=cP-2
if cY!=0{W=W+a4
X=X+a4
Y=Y+a4
a2=cX
cP=cY
goto am
}
a5=cX
h:a6=a5
an:Z= *_i32(a,uint32(F))
if b<=0{goto i
}
aa=0
z=aa-a6
cZ= *_i32(a,uint32(d))
if base.B2i32(uint32(b)<uint32(b7))==aa{goto ao
}
c3=aa
ap:c4=c3<<2
a9=cZ+c4
c5=b9
ba=c4+Z
aq:eD= *_i32(a,uint32(a9))
*_i32(a,uint32(ba))=eD&z
c6=4
c7=c5-1
if c7!=0{a9=a9+c6
c5=c7
ba=ba+c6
goto aq
}
i:dP=0
c8=0
if b<=c8{goto ar
}
if 4<=uint32(b){goto as
}
be=e
bf=e
bg=Z
bh=b
dV=dP
at:dW=dV
B=c8
dd=bh
au:fc=int64(*_u32(a,uint32(bg+B)))
fd=int64(*_u32(a,uint32(bf+B)))
dX=fc+(dW+fd)
*_u32(a,uint32(be+B))=uint32(dX)
bD=int64(uint64(dX)>>32)
af=B+4
bi=dd-1
if bi!=0{dW=bD
B=af
dd=bi
goto au
}
if uint32(bh)<4{bE=bD
goto j
}
de=0
df=de
dY=bD
C=de
av:ag=C+(be+af)
ah=C+(bg+af)
fe=int64(*_u32(a,uint32(ah)))
ai=C+(bf+af)
ff=int64(*_u32(a,uint32(ai)))
dZ=fe+(dY+ff)
*_u32(a,uint32(ag))=uint32(dZ)
aj=4
fg=int64(*_u32(a,uint32(ah+aj)))
fh=int64(*_u32(a,uint32(ai+aj)))
au=32
d0=fg+(fh+int64(uint64(dZ)>>(uint(au)%64)))
*_u32(a,uint32(ag+aj))=uint32(d0)
bj=8
fi=int64(*_u32(a,uint32(ah+bj)))
fj=int64(*_u32(a,uint32(ai+bj)))
d1=fi+(fj+int64(uint64(d0)>>(uint(au)%64)))
*_u32(a,uint32(ag+bj))=uint32(d1)
bk=12
fk=int64(*_u32(a,uint32(ah+bk)))
fl=int64(*_u32(a,uint32(ai+bk)))
d2=fk+(fl+int64(uint64(d1)>>(uint(au)%64)))
*_u32(a,uint32(ag+bk))=uint32(d2)
d3=int64(uint64(d2)>>(uint(au)%64))
dg=df+aj
if bi!=dg{df=dg
dY=d3
C=C+16
goto av
}
bE=d3
j:dh=base.I32_wrap_i64(bE)
aw:eE= *_i32(a,uint32(f))
*_i32(a,uint32(f))=dh+eE
di=cb-4
*_i32(a,uint32(di))=h-a6
dj=ca+1
if dj!=v{aI=e
f=cc
ca=dj
cb=di
goto X
}
goto P
Y:by=0
goto Z
ab:ct=0
goto ag
ac:aq=base.I64_extend_i32_u(h)
i=cf
j=cg
ch=b
dB=dA
ax:eV=int64(*_u32(a,uint32(j)))
dC=eV*aq+dB
*_u32(a,uint32(i))=uint32(dC)
J=4
eW=int64(*_u32(a,uint32(j+J)))
ar=32
dD=eW*aq+int64(uint64(dC)>>(uint(ar)%64))
*_u32(a,uint32(i+J))=uint32(dD)
ci=8
eX=int64(*_u32(a,uint32(j+ci)))
dE=eX*aq+int64(uint64(dD)>>(uint(ar)%64))
*_u32(a,uint32(i+ci))=uint32(dE)
cj=12
eY=int64(*_u32(a,uint32(j+cj)))
dF=eY*aq+int64(uint64(dE)>>(uint(ar)%64))
*_u32(a,uint32(i+cj))=uint32(dF)
bz=int64(uint64(dF)>>(uint(ar)%64))
ck=16
cl=i+ck
cm=j+ck
K=ch-J
if uint32(J)<=uint32(K){i=cl
j=cm
ch=K
dB=bz
goto ax
}
if K==0{bB=bz
goto g
}
aK=cl
aL=cm
aM=K
dG=bz
goto ad
ah:a6=0
goto an
ai:k=e
l=e
n=aQ
cu=w
aS=aR
ay:cv= *_i32(a,uint32(l))
cw=cv-aS
cx= *_i32(a,uint32(n))
*_i32(a,uint32(k))=cw-cx
if uint32(cv)<uint32(aS){goto az
}
cy=0
aA:Q=4
cz= *_i32(a,uint32(l+Q))
aT=cy-base.B2i32(uint32(cw)<uint32(cx))+cz
cA= *_i32(a,uint32(n+Q))
*_i32(a,uint32(k+4))=aT-cA
aU=8
cB= *_i32(a,uint32(l+aU))
aV=cB-base.B2i32(uint32(aT)<uint32(cA))-base.B2i32(uint32(cz)<uint32(aT))
cC= *_i32(a,uint32(n+aU))
*_i32(a,uint32(k+aU))=aV-cC
aW=12
cD= *_i32(a,uint32(l+aW))
aX=cD-base.B2i32(uint32(aV)<uint32(cC))-base.B2i32(uint32(cB)<uint32(aV))
cE= *_i32(a,uint32(n+aW))
*_i32(a,uint32(k+aW))=aX-cE
aY=base.B2i32(uint32(aX)<uint32(cE))+base.B2i32(uint32(cD)<uint32(aX))
aZ=16
cF=k+aZ
cG=n+aZ
cH=l+aZ
R=cu-Q
if uint32(Q)<=uint32(R){k=cF
l=cH
n=cG
cu=R
aS=aY
goto ay
}
if R==0{a5=aY
goto h
}
S=cF
T=cH
U=cG
y=R
V=aY
goto aj
az:cy= -1
goto aA
ak:cI= *_i32(a,uint32(T))
cJ=cI-V
cK= *_i32(a,uint32(U))
*_i32(a,uint32(S))=cJ-cK
a0=4
cL=S+a0
cM=T+a0
cN=U+a0
a1=base.B2i32(uint32(cJ)<uint32(cK))+base.B2i32(uint32(cI)<uint32(V))
cO=y-1
goto al
ao:ab=0
c0=aa
aB:ac=ab+Z
ad=ab+cZ
ez= *_i32(a,uint32(ad))
*_i32(a,uint32(ac))=ez&z
a7=4
eA= *_i32(a,uint32(ad+a7))
*_i32(a,uint32(ac+a7))=eA&z
c1=8
eB= *_i32(a,uint32(ad+c1))
*_i32(a,uint32(ac+c1))=eB&z
c2=12
eC= *_i32(a,uint32(ad+c2))
*_i32(a,uint32(ac+c2))=eC&z
a8=c0+a7
if b&2147483644!=a8{ab=ab+16
c0=a8
goto aB
}
if b9==0{goto i
}
c3=a8
goto ap
ar:dh=0
goto aw
as:o=e
p=e
q=Z
c9=b
dQ=dP
aC:e4=int64(*_u32(a,uint32(q)))
e5=int64(*_u32(a,uint32(p)))
dR=e4+(dQ+e5)
*_u32(a,uint32(o))=uint32(dR)
A=4
e6=int64(*_u32(a,uint32(q+A)))
e7=int64(*_u32(a,uint32(p+A)))
at=32
dS=e6+e7+int64(uint64(dR)>>(uint(at)%64))
*_u32(a,uint32(o+A))=uint32(dS)
bb=8
e8=int64(*_u32(a,uint32(q+bb)))
e9=int64(*_u32(a,uint32(p+bb)))
dT=e8+e9+int64(uint64(dS)>>(uint(at)%64))
*_u32(a,uint32(o+bb))=uint32(dT)
bc=12
fa=int64(*_u32(a,uint32(q+bc)))
fb=int64(*_u32(a,uint32(p+bc)))
dU=fa+fb+int64(uint64(dT)>>(uint(at)%64))
*_u32(a,uint32(o+bc))=uint32(dU)
bC=int64(uint64(dU)>>(uint(at)%64))
bd=16
da=o+bd
db=q+bd
dc=p+bd
ae=c9-A
if uint32(A)<=uint32(ae){o=da
p=dc
q=db
c9=ae
dQ=bC
goto aC
}
if ae==0{bE=bC
goto j
}
be=da
bf=dc
bg=db
bh=ae
dV=bC
goto at
Q:dl= *_i32(a,uint32(l4)+36)
if dl!=0{goto aD
}
eH= *_i32(a,uint32(l4)+24)
dm=eH-1
*_i32(a,uint32(l4)+24)=dm
bm= *_i32(a,uint32(l4)+32)
eI= *_i32(a,uint32(l4)+20)
ak= *_i32(a,uint32(eI+dm<<2))
if uint32(bm)<=uint32(ak){goto k
}
dn= *_i32(a,uint32(l4)+12)
al=bm-ak
*_i32(a,uint32(l4)+12)=dn-al
bn=1
bo=(dn-bn)&15
if al&bn==0{bp=al
bq=bo
goto l
}
do=1
dp=al-do
if bo!=0{bp=dp
bq=bo-do
goto l
}
eJ= *_i32(a,uint32(l4)+4)
eK= *_i32(a,uint32(eJ)+320)
*_i32(a,uint32(l4)+4)=eK
bp=dp
bq=15
l:if bm==ak+bn{goto k
}
br=bq
dq=bp
aE:if br==0{goto aF
}
bs=br-1
aG:if bs!=0{goto aH
}
eN= *_i32(a,uint32(l4)+4)
eO= *_i32(a,uint32(eN)+320)
*_i32(a,uint32(l4)+4)=eO
dr=15
aI:ds=dq-2
if ds!=0{br=dr
dq=ds
goto aE
}
k: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=ak
goto f
aD: *_i32(a,uint32(l4)+36)=dl-1
goto f
aF:eL= *_i32(a,uint32(l4)+4)
eM= *_i32(a,uint32(eL)+320)
*_i32(a,uint32(l4)+4)=eM
bs=15
goto aG
aH:dr=bs-1
goto aI
R:return 0
S:am= *_i32(a,uint32(l0)+4)
if 0<am{goto aJ
}
du=am
aK:if du==0{goto aL
}
aM:goto T
aJ:eP= *_i32(a,uint32(l0))
an=am
bt=eP+am<<2-4
aN:eQ= *_i32(a,uint32(bt))
if eQ!=0{bu=an
goto aO
}
dt=1
if dt<an{an=an-dt
bt=bt-4
goto aN
}
bu=0
aO: *_i32(a,uint32(l0)+4)=bu
du=bu
goto aK
aL: *_i32(a,uint32(l0)+12)=0
goto aM
U:ao= *_i32(a,uint32(l1)+4)
if 0<ao{goto aP
}
dw=ao
aQ:if dw==0{goto aR
}
aS:goto V
aP:eR= *_i32(a,uint32(l1))
ap=ao
bv=eR+ao<<2-4
aT:eS= *_i32(a,uint32(bv))
if eS!=0{bw=ap
goto aU
}
dv=1
if dv<ap{ap=ap-dv
bv=bv-4
goto aT
}
bw=0
aU: *_i32(a,uint32(l1)+4)=bw
dw=bw
goto aQ
aR: *_i32(a,uint32(l1)+12)=0
goto aS
}
func Fn19639(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var D,E,F,b,G,p,q,c,n,o,h,H,I,k,J,K int32
var L,d,N,r,i,O,P,l,Q,R,S,e,T,U,V,W int32
var X,Y,Z,aa,ab,ac,ad,ae,af,g,ag,ah,ai,aj,ak,j int32
var al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ int32
var aR,aS,aT,aU,aV,f,aW,aX,s,aY,aZ,a0,a1,a2,a3,a4 int32
var a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk int32
var t,u,bl,v,bm,bn,bo,bp,w,bq,x,br,bs,bt,bu,bv int32
var bw,bx,by,y,bz,z,A,bA,B int32
var C int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=H,O,U,X,Z,ac,ae,ag,aj,am,ap,ar,at,av,az,aC
_,_,_,_,_,_,_,_,_,_,_,_,_,_=aH,aJ,aM,aP,aR,aU,a2,a5,a8,ba,bh,br,bv,bx
D=m.G0
E=m.G4
if D-E<65536{goto g
}
F=m.G0
b=F-288
m.G0=b
if l1==0{goto h
}
G= *_i32(a,uint32(l1))
p=G
i:if 0<p{goto j
}
k:m.G0=b+288
return 1
g:base.Wasm_trap_unreachable()
for{}
h:p= -1
goto i
j:q=l3+12
c=l3+8
n=l3+6
o=l3+4
h=0
l: *_i32(a,uint32(b)+260)=9844351
*_i32(a,uint32(b)+256)=l3
H=Fn17237(m,l2,9791666,b+256)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
k=0
if l1==k{d=k
goto e
}
if h<0{d=k
goto e
}
J= *_i32(a,uint32(l1))
if J<=h{d=k
goto e
}
K= *_i32(a,uint32(l1)+4)
L= *_i32(a,uint32(K+h<<2))
d=L
e:if d==0{goto m
}
N= *_i32(a,uint32(d))
r=N
n:if 0<r{goto o
}
p:A=h+1
if l1==0{goto q
}
bA= *_i32(a,uint32(l1))
B=bA
r:if A<B{h=A
goto l
}
goto k
a:return 0
m:r= -1
goto n
o:i=0
s: *_i32(a,uint32(b)+244)=9844351
*_i32(a,uint32(b)+240)=l3+2
O=Fn17237(m,l2,9791579,b+240)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
l=0
if d==l{e=l
goto f
}
if i<0{e=l
goto f
}
Q= *_i32(a,uint32(d))
if Q<=i{e=l
goto f
}
R= *_i32(a,uint32(d)+4)
S= *_i32(a,uint32(R+i<<2))
e=S
f:T= *_i32(a,uint32(e))
switch T{case 0:goto t
case 1:goto u
case 2:goto v
default:}
w:y=i+1
if d==0{goto x
}
bz= *_i32(a,uint32(d))
z=bz
y:if y<z{i=y
goto s
}
goto p
b:bx=Fn17213(m,l2,9843598)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto w
v: *_i32(a,uint32(b)+228)=9844351
*_i32(a,uint32(b)+224)=o
ae=Fn17237(m,l2,9791445,b+224)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
g= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+212)=9844351
*_i32(a,uint32(b)+208)=n
ag=Fn17237(m,l2,8605332,b+208)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(g))
if ai==0{goto c
}
aj=Fn17213(m,l2,9792463)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
j= *_i32(a,uint32(g))
al= *_i32(a,uint32(j))
if al!=0{goto z
}
*_i32(a,uint32(b)+180)=9844351
*_i32(a,uint32(b)+176)=c
at=Fn17237(m,l2,9783731,b+176)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
A: *_i32(a,uint32(b)+164)=9844351
*_i32(a,uint32(b)+160)=c
av=Fn17237(m,l2,9613527,b+160)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn17067(m,l2,j+4)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax<=0{goto c
}
az=Fn17213(m,l2,9843598)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(j)+20)
if aB!=0{goto B
}
*_i32(a,uint32(b)+132)=9844351
*_i32(a,uint32(b)+128)=c
aJ=Fn17237(m,l2,9783756,b+128)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c:aL= *_i32(a,uint32(g)+4)
if aL!=0{goto C
}
D:aT= *_i32(a,uint32(g)+8)
if aT==0{goto b
}
*_i32(a,uint32(b)+100)=9844351
*_i32(a,uint32(b)+96)=n
aU=Fn17237(m,l2,9792357,b+96)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
f= *_i32(a,uint32(g)+8)
*_i64(a,uint32(b)+280)=0
if f==0{goto E
}
aZ=Fn17005(m,b+280,f)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{goto b
}
C= *_i64(a,uint32(b)+280)
if uint64(C)<=2{goto F
}
G:a4= *_i32(a,uint32(f)+16)
if a4!=0{goto H
}
I: *_i32(a,uint32(b)+52)=9844351
*_i32(a,uint32(b)+48)=c
bc=Fn17237(m,l2,9613464,b+48)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc<=0{goto b
}
be= *_i32(a,uint32(f)+20)
bf=Fn17011(m,l2,be)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf<=0{goto b
}
bh=Fn17213(m,l2,9843598)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(b)+36)=9844351
*_i32(a,uint32(b)+32)=c
bj=Fn17237(m,l2,9613770,b+32)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj<=0{goto b
}
t=f+28
u=f+20
bl= *_i32(a,uint32(u))
v=Fn19065(m,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if v==0{goto d
}
bn=Fn19074(m,v,b+272,b+276)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{goto d
}
bp= *_i32(a,uint32(b)+276)
w=Fn18383(m,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if w==0{goto d
}
x= *_i32(a,uint32(w)+84)
if x==0{goto d
}
br=m.T0[x].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l2,u,t,q,0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto b
u: *_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=o
Z=Fn17237(m,l2,9613061,b+16)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(e)+4)
ac=Fn19745(m,l2,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
t: *_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=o
U=Fn17237(m,l2,9613974,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(e)+4)
X=Fn19745(m,l2,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
z: *_i32(a,uint32(b)+196)=9844351
*_i32(a,uint32(b)+192)=c
am=Fn17237(m,l2,9792028,b+192)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(j))
ap=Fn19803(m,l2,ao,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn17213(m,l2,9843598)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto A
B: *_i32(a,uint32(b)+148)=9844351
*_i32(a,uint32(b)+144)=c
aC=Fn17237(m,l2,9614650,b+144)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(j)+20)
aF=Fn19628(m,l2,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF<=0{goto c
}
aH=Fn17213(m,l2,9843598)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto c
C: *_i32(a,uint32(b)+116)=9844351
*_i32(a,uint32(b)+112)=n
aM=Fn17237(m,l2,9613974,b+112)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(g)+4)
aP=Fn19745(m,l2,aO)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=Fn17213(m,l2,9843598)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto D
E:Fn17928(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn17929(m,9122295,117,9241706)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
s=0
Fn17930(m,13,786690,s,s)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
F: *_i32(a,uint32(b)+84)=9844351
*_i32(a,uint32(b)+80)=c
a1= *_i32(a,uint32(base.I32_wrap_i64(C)<<2)+uint32(_consts[89]))
a2=Fn17237(m,l2,a1,b+80)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto G
H: *_i32(a,uint32(b)+68)=9844351
*_i32(a,uint32(b)+64)=c
a5=Fn17237(m,l2,9612929,b- -64)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(f)+16)
a8=Fn17011(m,l2,a7)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=Fn17213(m,l2,9843598)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto I
d:bt=Fn17210(m,l2,9843598,1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt!=1{goto b
}
bv=Fn19526(m,l2,t,q)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto b
x:z= -1
goto y
q:B= -1
goto r
}
func Fn20081(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,ax,g,ay,az,aA,c,h,aB,aC,B,aD,aE,aF,C,aG int32
var aH,aI,D,aJ,b,aK,aL,aM,aN,aO,aP,aQ,E,aR,aS,F int32
var aT,r,aU,aV,aW,aX,G,aY,H,aZ,a0,a1,a2,a3,s,a4 int32
var a5,t,a6,a7,a8,u,a9,e,ba,bb,I,bc,bd,be,bf,bg int32
var J,bh,K,L,N,O,bi,bj,P,k,Q,l,bk,R,bl,S int32
var bm,T,bn,U,v,V,W,X,w,Y,Z,bo,aa,ab,ac,ad int32
var ae,x,af,ag,n,ah,ai,bp,aj,ak,al,am,an,ao,i,o int32
var j,ap,bq,aq,br,ar,bs,y,bt,bu,bv,as,at,z,au,bw int32
var bx,by,av,aw,bz,bA,A,bB,p,q,d int32
f=0
ax=m.G0
g=ax-16
m.G0=g
ay= *_i32(a,uint32(l0)+4)
az= *_i32(a,uint32(ay)+16)
aA=Fn17304(m,az)
a=m.M
c=base.I32_div_s(aA+7,int32(8))
h= *_i32(a,uint32(l0)+8)
if h==7{goto e
}
if l1==0{goto f
}
if uint32(l3)<uint32(c){goto g
}
if h!=4{goto h
}
i:b=Fn18826(m,c,9133150,276)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if b==0{d=f
goto b
}
aL= *_i32(a,uint32(l0)+4)
aM=Fn19364(m,l5,l4,b,aL,3)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=c{goto j
}
aS= *_i32(a,uint32(l0)+8)
if aS==4{goto k
}
s= *_i32(a,uint32(l0)+32)
if s==0{goto l
}
a8= *_i32(a,uint32(l0))
u= *_i32(a,uint32(l0)+36)
a9=m.G0
e=a9+ -64
m.G0=e
if base.B2i32(58<uint32(c))&base.B2i32(48<=uint32(l3))==0{goto m
}
bd=Fn19278(m,a8,e,48,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd<=0{goto n
}
K=c-51
L=3
N=K&L
O=0
bi=int32(*_u8(a,uint32(b)))
bj=int32(*_u8(a,uint32(b)+1))
P=O-base.B2i32(bi==O)&base.B2i32(bj==2)
if uint32(L)<=uint32(c-52){goto o
}
W=P
X=2
p:w=X+b
Y=W
Z=N
q:bo=int32(*_u8(a,uint32(w)))
if bo!=0{goto r
}
aa= -256
s:ab=aa&Y
ac=1
ad=Z-ac
if ad!=0{w=w+ac
Y=ab
Z=ad
goto q
}
ae=ab
t:x=b+c
af=x-48
ag=int32(*_u8(a,uint32(af)))
n=255
ah=int32(*_u8(a,uint32(x-47)))
ai=base.B2i32(ag==int32(uint32(s)>>8)&n)&base.B2i32(ah==s&n)
bp=int32(*_u8(a,uint32(x-49)))
aj=0
if bp&n!=0{goto u
}
ak=n
v:al=0
if al<u{goto w
}
an=ai
x:if an!=0{goto y
}
ao=al
z:i=ao&ae
o=i^ -1
j=aj
A:ap=j+af
bq=int32(*_u8(a,uint32(ap)))
aq=j+e
br=int32(*_u8(a,uint32(aq)))
*_i32(a,uint32(e)+60)=i
*_i32(a,uint32(e)+60)=o
ar=j+l1
bs=br&o|bq&i
*_u8(a,uint32(ar))=uint8(bs)
y=1
bt=int32(*_u8(a,uint32(aq+y)))
bu=int32(*_u8(a,uint32(ap+y)))
*_i32(a,uint32(e)+60)=i
*_i32(a,uint32(e)+60)=o
bv=bt&o|bu&i
*_u8(a,uint32(ar+y))=uint8(bv)
as=48
at=j+2
if at!=as{j=at
goto A
}
z=as
c:m.G0=e- -64
au=z
B:Fn18829(m,b,9133150,315)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
A=au
C:bB= *_i32(a,uint32(l2))
p=A>>31
*_i32(a,uint32(g)+12)=p
q=p^ -1
*_i32(a,uint32(g)+12)=q
*_i32(a,uint32(l2))=q&A|bB&p
*_i32(a,uint32(g)+12)=p
*_i32(a,uint32(g)+12)=q
d=q&1
b:m.G0=g+16
return d
h:bx= *_i32(a,uint32(l0)+4)
by= *_i32(a,uint32(l0)+40)
if by!=0{goto D
}
av=8
E:if h==1{goto F
}
aw=h
G:bz=Fn19364(m,l5,l4,l1,bx,aw)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
A=bz
goto C
e:if l1==0{goto H
}
if 47<uint32(l3){goto i
}
Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9133150,253,8473928)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
B=0
Fn17930(m,57,142,B,B)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
d=f
goto b
H: *_i32(a,uint32(l2))=48
d=1
goto b
a:return 0
f:if c!=0{*_i32(a,uint32(l2))=c
d=1
goto b
}
Fn17928(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn17929(m,9133150,259,8473928)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
C=0
Fn17930(m,57,158,C,C)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
d=f
goto b
g:Fn17928(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17929(m,9133150,267,8473928)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
D=0
Fn17930(m,57,142,D,D)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
d=f
goto b
j:Fn18829(m,b,9133150,285)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn17928(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn17929(m,9133150,286,8473928)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
E=0
Fn17930(m,57,162,E,E)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
d=f
goto b
k:F= *_i32(a,uint32(l0)+16)
if F!=0{H=F
goto d
}
aT= *_i32(a,uint32(l0))
r=Fn18003(m,aT,9425641,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(l0)+16)=r
if r!=0{H=r
goto d
}
Fn18829(m,b,9133150,293)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17928(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn17929(m,9133150,294,8473928)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
G=0
Fn17930(m,57,786691,G,G)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
d=f
goto b
d:aZ= *_i32(a,uint32(l0)+24)
a0= *_i32(a,uint32(l0)+28)
a1= *_i32(a,uint32(l0)+20)
a2=Fn19398(m,l1,l3,b,c,c,aZ,a0,H,a1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
au=a2
goto B
l:Fn17928(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn17929(m,9133150,307,8473928)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
t=0
Fn17930(m,57,161,t,t)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn18829(m,b,9133150,308)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
d=t
goto b
m:Fn17928(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn17929(m,9135599,561,9213074)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
I=0
Fn17930(m,4,159,I,I)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
z= -1
goto c
n:Fn17928(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn17929(m,9135599,572,9213074)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
J=0
Fn17930(m,4,786691,J,J)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
z= -1
goto c
o:k=0
Q=P
I:l=k+b
bk=int32(*_u8(a,uint32(l+5)))
if bk!=0{goto J
}
R= -256
K:bl=int32(*_u8(a,uint32(l+2)))
if bl!=0{goto L
}
S= -256
M:bm=int32(*_u8(a,uint32(l+3)))
if bm!=0{goto N
}
T= -256
O:bn=int32(*_u8(a,uint32(l+4)))
if bn!=0{goto P
}
U= -256
Q:v=R&(S&Q&T&U)
V=k+4
if K&-4!=V{k=V
Q=v
goto I
}
if N==0{ae=v
goto t
}
W=v
X=k+6
goto p
J:R= -1
goto K
L:S= -1
goto M
N:T= -1
goto O
P:U= -1
goto Q
r:aa= -1
goto s
u:ak=aj
goto v
w:am=255
an=ai|base.B2i32(ag==int32(uint32(u)>>8)&am)&base.B2i32(ah==u&am)
goto x
y:ao=ak
goto z
D:av=h
goto E
F:aw=av
goto G
}
func Fn21658(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,al,b,H,g,e,c,am,an,ao,ap,aq,ar,as,at,au int32
var av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,I,aJ int32
var J,aK,aL,aM,d,K,L,p,N,aN,h,aO,aP,aQ,q,u int32
var aR,v,aS,O,P,aT,Q,w,x,aU,aV,y,aW,aX,aY,aZ int32
var r,R,a0,a1,S,a2,a3,T,a4,U,V,a5,a6,W,a7,a8 int32
var a9,ba,s,X,bb,bc,bd,z,be,bf,bg,A,B,C,Y,i int32
var j,D,E,bh,bi,Z,aa,bj,bk,bl,ab,k,l,F,ac,ad int32
var bm,ae,bn,bo,G,t,af,ag,ah,bp,bq,br,bs,ai,aj,ak int32
var f int32
var n int64
o=0
al=m.G0
b=al-160
m.G0=b
if l0==o{goto c
}
n=0
*_i64(a,uint32(b)+152)=n
*_i64(a,uint32(b)+144)=n
*_i64(a,uint32(b)+136)=n
*_i64(a,uint32(b)+128)=n
*_i64(a,uint32(b)+120)=n
if l1==0{goto e
}
H= *_i32(a,uint32(l1))
if H==0{goto e
}
g=l1
e=H
c=o
i:am=int32(*_u8(a,uint32(e)))
switch am-100{case 0:goto j
default:d=c
case 12:goto k
case 15:goto l
}
b:K=g+20
L= *_i32(a,uint32(K))
if L!=0{g=K
e=L
c=d
goto i
}
*_i32(a,uint32(b)+156)=d
p= *_i32(a,uint32(b)+120)
N= *_i32(a,uint32(l0))
if N==0{goto m
}
aN= *_i32(a,uint32(N)+4)
h=aN
n:if p==0{s=d
goto f
}
aO=Fn18929(m,p,b- -64)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{goto c
}
aQ= *_i32(a,uint32(b)+64)
q=aQ
u=9420194
o:aR=int32(*_i8(a,uint32(q)))
v=Fn18778(m,aR)
a=m.M
aS=int32(*_i8(a,uint32(u)))
O=Fn18778(m,aS)
a=m.M
if v!=O{Q=O
goto p
}
P=1
aT=int32(*_u8(a,uint32(q)))
if aT!=0{q=q+P
u=u+P
goto o
}
Q=v
p:if v-Q==0{goto q
}
aY= *_i32(a,uint32(l0)+8)
Fn18459(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
r=0
*_i32(a,uint32(l0)+8)=r
R= *_i32(a,uint32(b)+124)
a0=Fn20073(m,l0+4,r,r,p,R,9324027,r,h)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{goto c
}
S=R
r: *_i64(a,uint32(b)+96)=0
a2=Fn20070(m,b+96,p,S,h)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==0{goto c
}
T= *_i32(a,uint32(b+96))
if T==0{goto s
}
a4= *_i32(a,uint32(T)+12)
U=1
V=int32(uint32(a4)>>(uint(U)%32))&U
t:if V!=0{goto u
}
Fn20067(m,b+96)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
s=d
f:X= *_i32(a,uint32(b)+128)
if X!=0{goto v
}
w:if s<=0{f=1
goto d
}
bg= *_i32(a,uint32(l0)+24)
A=b- -64
B=b+132
C=b+96
Y=s
i=bg
j=o
x:D=0
*_i32(a,uint32(A))=D
*_i32(a,uint32(C))=D
E= *_i32(a,uint32(B))
bh= *_i32(a,uint32(E)+12)
if bh==D{k=i
l=j
goto g
}
bi= *_i32(a,uint32(E)+8)
if bi==0{k=i
l=j
goto g
}
Z=j<<2
aa=b- -64+Z
bj=Fn18931(m,E,Z+(b+96),aa)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{goto c
}
bl= *_i32(a,uint32(aa))
ab=i+bl
if uint32(ab)<uint32(i){goto c
}
k=ab
l=j+1
g:F=4
ac=Y-1
if ac!=0{A=A+F
B=B+F
C=C+F
Y=ac
i=k
j=l
goto x
}
ad= *_i32(a,uint32(l0)+24)
if k==ad{goto h
}
bm= *_i32(a,uint32(l0)+20)
ae=Fn18830(m,bm,ad,k,9130394,405)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if ae==0{goto c
}
*_i32(a,uint32(l0)+20)=ae
if l<=0{goto h
}
bo= *_i32(a,uint32(l0)+24)
G=b+96
t=b- -64
af=bo
ag=l
y:ah= *_i32(a,uint32(t))
if ah!=0{goto z
}
A:br= *_i32(a,uint32(l0)+24)
bs= *_i32(a,uint32(t))
ai=br+bs
*_i32(a,uint32(l0)+24)=ai
aj=4
ak=ag-1
if ak!=0{G=G+aj
t=t+aj
af=ai
ag=ak
goto y
}
h:f=1
d:m.G0=b+160
return f
c:f=0
goto d
e:ba= *_i32(a,uint32(l0))
if ba!=0{}
s=o
goto f
l:aC=int32(*_u8(a,uint32(e)+1))
if aC!=101{d=c
goto b
}
aD=int32(*_u8(a,uint32(e)+2))
switch aD-99{case 0:goto B
default:d=c
goto b
case 2:goto C
}
k:ax=Fn37990(m,8594314,e+1)
a=m.M
if ax!=0{d=c
goto b
}
ay= *_i32(a,uint32(b)+124)
if ay!=0{goto D
}
*_i32(a,uint32(b)+124)=g
d=c
goto b
j:an=int32(*_u8(a,uint32(e)+1))
if an!=105{d=c
goto b
}
ao=int32(*_u8(a,uint32(e)+2))
if ao!=103{d=c
goto b
}
ap=int32(*_u8(a,uint32(e)+3))
if ap!=101{d=c
goto b
}
aq=int32(*_u8(a,uint32(e)+4))
if aq!=115{d=c
goto b
}
ar=int32(*_u8(a,uint32(e)+5))
if ar!=116{d=c
goto b
}
as=int32(*_u8(a,uint32(e)+6))
if as!=0{d=c
goto b
}
at= *_i32(a,uint32(b)+120)
if at==0{*_i32(a,uint32(b)+120)=g
d=c
goto b
}
Fn17928(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn17929(m,9111667,102,8673336)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b))=e
Fn17930(m,57,252,9040380,b)
a=m.M
aw=m.ExcPending
if aw==0{f=0
goto d
}
a:return 0
D:Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9111667,144,8673336)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(b)+48)=e
Fn17930(m,57,252,9040380,b+48)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
f=0
goto d
C:I=int32(*_u8(a,uint32(e)+3))
if I!=100{goto E
}
aJ=int32(*_u8(a,uint32(e)+4))
J=aJ
F:if J!=0{d=c
goto b
}
if 6<=c{goto G
}
*_i32(a,uint32(b+132+c<<2))=g
d=c+1
goto b
B:aE=Fn37990(m,8510802,e+3)
a=m.M
if aE!=0{d=c
goto b
}
aF= *_i32(a,uint32(b)+128)
if aF==0{*_i32(a,uint32(b)+128)=g
d=c
goto b
}
Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9111667,163,8673336)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(b)+16)=e
Fn17930(m,57,252,9040380,b+16)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
f=0
goto d
E:J=100-I
goto F
G:Fn17928(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn17929(m,9111667,174,8673336)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(b)+36)=6
*_i32(a,uint32(b)+32)=e
Fn17930(m,57,126,8590149,b+32)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto c
m:h=0
goto n
q:w=0
x= *_i32(a,uint32(b)+124)
aU=Fn20073(m,l0+4,w,w,w,x,9324027,9385462,h)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{goto c
}
y=0
aW=Fn20073(m,l0+8,y,y,y,x,9324027,9420218,h)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{goto c
}
S=x
goto r
s:V=0
goto t
u:Fn17928(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17929(m,9130394,348,8568058)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
W=0
Fn17930(m,57,183,W,W)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn20067(m,b+96)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
f=0
goto d
v:bb= *_i32(a,uint32(l0)+12)
bc= *_i32(a,uint32(l0)+16)
Fn18831(m,bb,bc,9130394,364)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
z=0
*_i32(a,uint32(l0)+12)=z
be=Fn18914(m,X,l0+12,z,l0+16)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be==0{f=z
goto d
}
goto w
z:bp= *_i32(a,uint32(l0)+20)
bq= *_i32(a,uint32(G))
base.MemoryCopy(m,bp+af,bq,ah)
goto A
}
func Fn21778(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,am,I,Q,R,G,H,g,h,i,j,k,l,n,o,p int32
var q,r,s,t,u,v,an,ao,ap,S,aq,ar,as,at,T,au int32
var U,V,av,N,W,aw,X,ax,ay,az,aA,aB,aC,aD,aE,aF int32
var aG,aH,aI,Y,aJ,Z,b,c,d,e,f,w,x,y,z,A int32
var B,C,D,E,F,aa,ab,ac,aK,ad,aL,aM,ae,af,aN,aO int32
var aP,aQ,aR,O,aS,aT,aU,aV,aW,aX,aY,aZ,ag,a0,a1,P int32
var a2,a3,a4,a5,ah,ai,aj,a6,a7,ak,a8,a9,al,ba,bb,K int32
var bc,bd,be,L int32
J=0
am=m.G0
I=am-96
m.G0=I
if l0==J{goto k
}
Q=0
base.MemoryFill(m,I+4,Q,int32(84))
if l1==Q{goto e
}
R= *_i32(a,uint32(l1))
if R==0{goto e
}
G=l1
H=R
g=J
h=J
i=J
j=J
k=J
l=J
n=J
o=J
p=J
q=J
r=J
s=J
t=J
u=J
v=J
l:an=int32(*_u8(a,uint32(H)))
switch an-98{case 0:goto m
default:b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
case 2:goto n
case 5:goto o
case 6:goto p
case 8:goto q
case 11:goto r
case 14:goto s
case 15:goto t
case 17:goto u
}
a:aa=G+20
ab= *_i32(a,uint32(aa))
if ab!=0{G=aa
H=ab
g=b
h=c
i=d
j=e
k=f
l=w
n=x
o=y
p=z
q=A
r=B
s=C
t=D
u=E
v=F
goto l
}
if b==0{goto f
}
ac= *_i32(a,uint32(l0)+8)
if ac==0{goto v
}
aK=Fn17304(m,ac)
a=m.M
ad=aK
w:aL=Fn18897(m,b,ad)
a=m.M
aM=m.ExcPending
if aM!=0{goto c
}
if aL!=0{goto f
}
L=0
d:m.G0=I+96
return L
k:L=0
goto d
b:Fn17928(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto c
}
Fn17929(m,9109980,K,8676304)
a=m.M
bd=m.ExcPending
if bd!=0{goto c
}
*_i32(a,uint32(I))=H
Fn17930(m,57,252,9040380,I)
a=m.M
be=m.ExcPending
if be!=0{goto c
}
L=0
goto d
e:P=0
a2=Fn18679(m,l0+8,0,I+4)
a=m.M
a3=m.ExcPending
if a3!=0{goto c
}
if a2==0{L=P
goto d
}
a4= *_i32(a,uint32(I)+80)
a5= *_i32(a,uint32(I)+84)
ah=0
*_i32(a,uint32(I)+92)=ah
*_i32(a,uint32(I)+88)=ah
ai=I+88
aj=I+92
if ai!=0{goto x
}
y:if aj!=0{goto z
}
A:ak= *_i32(a,uint32(I)+92)
if ak!=0{goto B
}
C:al= *_i32(a,uint32(I)+88)
if al!=0{goto D
}
g:L=1
goto d
u:ay=int32(*_u8(a,uint32(H)+1))
if ay!=101{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
az=int32(*_u8(a,uint32(H)+2))
switch az-99{case 0:goto E
default:b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
case 2:goto F
}
t:ax=int32(*_u8(a,uint32(H)+1))
if ax!=0{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
if u!=0{goto G
}
*_i32(a,uint32(I)+8)=G
b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=G
F=v
goto a
s:T=int32(*_u8(a,uint32(H)+1))
switch T-99{case 0:goto H
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,16,17:b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
case 15:goto I
case 18:goto J
default:}
if T!=0{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
if q==0{goto K
}
K=186
goto b
r:at=Fn37990(m,8870586,H+1)
a=m.M
if at!=0{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
if i!=0{goto L
}
*_i32(a,uint32(I)+68)=G
b=g
c=h
d=G
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
q:as=int32(*_u8(a,uint32(H)+1))
if as!=0{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
if p!=0{goto M
}
*_i32(a,uint32(I)+16)=G
b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=G
A=q
B=r
C=s
D=t
E=u
F=v
goto a
p:ar=Fn37990(m,8428798,H+1)
a=m.M
if ar!=0{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
if o!=0{goto N
}
*_i32(a,uint32(I)+28)=G
b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=G
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
o:S=int32(*_u8(a,uint32(H)+1))
if S!=0{goto O
}
if n!=0{goto P
}
*_i32(a,uint32(I)+12)=G
b=g
c=h
d=i
e=j
f=k
w=l
x=G
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
n:ap=Fn37990(m,8464473,H+1)
a=m.M
if ap!=0{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
if h!=0{goto Q
}
*_i32(a,uint32(I)+76)=G
b=g
c=G
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
m:ao=Fn37990(m,8541645,H+1)
a=m.M
if ao!=0{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
if g==0{*_i32(a,uint32(I)+60)=G
b=G
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
K=70
goto b
Q:K=81
goto b
O:if S!=105{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
aq=Fn37990(m,8429099,H+2)
a=m.M
if aq!=0{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
if l==0{*_i32(a,uint32(I)+20)=G
b=g
c=h
d=i
e=j
f=k
w=G
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
K=96
goto b
P:K=105
goto b
N:K=116
goto b
M:K=129
goto b
L:K=140
goto b
K: *_i32(a,uint32(I)+4)=G
b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=G
B=r
C=s
D=t
E=u
F=v
goto a
J:W=int32(*_u8(a,uint32(H)+2))
if W!=98{goto R
}
aw=int32(*_u8(a,uint32(H)+3))
X=aw
S:if X!=0{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
if t!=0{goto T
}
*_i32(a,uint32(I)+84)=G
b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=G
E=u
F=v
goto a
I:U=int32(*_u8(a,uint32(H)+2))
if U!=105{goto U
}
V=int32(*_u8(a,uint32(H)+3))
if V!=118{goto V
}
av=int32(*_u8(a,uint32(H)+4))
N=av
h:if N!=0{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
if s!=0{goto W
}
*_i32(a,uint32(I)+80)=G
b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=G
D=t
E=u
F=v
goto a
H:au=Fn37990(m,8657191,H+2)
a=m.M
if au!=0{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
if r==0{*_i32(a,uint32(I)+24)=G
b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=G
C=s
D=t
E=u
F=v
goto a
}
K=155
goto b
U:N=105-U
goto h
V:N=118-V
goto h
W:K=166
goto b
R:X=98-W
goto S
T:K=177
goto b
G:K=199
goto b
F:Y=int32(*_u8(a,uint32(H)+3))
if Y!=100{goto X
}
aJ=int32(*_u8(a,uint32(H)+4))
Z=aJ
Y:if Z!=0{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
if v!=0{goto Z
}
*_i32(a,uint32(I)+32)=G
b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=G
goto a
E:aA=int32(*_u8(a,uint32(H)+3))
if aA!=117{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
aB=int32(*_u8(a,uint32(H)+4))
if aB!=114{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
aC=int32(*_u8(a,uint32(H)+5))
if aC!=105{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
aD=int32(*_u8(a,uint32(H)+6))
if aD!=116{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
aE=int32(*_u8(a,uint32(H)+7))
if aE!=121{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
aF=int32(*_u8(a,uint32(H)+8))
if aF!=45{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
aG=int32(*_u8(a,uint32(H)+9))
switch aG-98{case 0:goto aa
case 1:default:b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
aI=Fn37990(m,8404101,H+10)
a=m.M
if aI!=0{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
if k!=0{goto ab
}
*_i32(a,uint32(I)+72)=G
b=g
c=h
d=i
e=j
f=G
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
aa:aH=Fn37990(m,8541645,H+10)
a=m.M
if aH!=0{b=g
c=h
d=i
e=j
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
if j==0{*_i32(a,uint32(I)+64)=G
b=g
c=h
d=i
e=G
f=k
w=l
x=n
y=o
z=p
A=q
B=r
C=s
D=t
E=u
F=v
goto a
}
K=246
goto b
ab:K=257
goto b
X:Z=100-Y
goto Y
Z:K=275
goto b
f:if e==0{goto i
}
ae= -1
af= *_i32(a,uint32(l0)+8)
if af==0{O=ae
goto j
}
aN= *_i32(a,uint32(l0)+12)
if aN==0{O=ae
goto j
}
aO=Fn17304(m,af)
a=m.M
aP= *_i32(a,uint32(l0)+12)
aQ=Fn17304(m,aP)
a=m.M
aR=Fn17334(m,aO,aQ)
a=m.M
O=aR
j:aS=Fn18897(m,e,O)
a=m.M
aT=m.ExcPending
if aT!=0{goto c
}
if aS!=0{goto i
}
L=0
goto d
v:ad= -1
goto w
c:return 0
i:if d==0{goto ac
}
aU=Fn18216(m,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
aW=Fn18897(m,d,aU)
a=m.M
aX=m.ExcPending
if aX!=0{goto c
}
if aW==0{L=0
goto d
}
ac:if c==0{goto ad
}
aY=Fn18915(m,c,9380371)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto c
}
if aY==0{L=0
goto d
}
ad:if f==0{goto e
}
ag=0
a0=Fn18897(m,f,ag)
a=m.M
a1=m.ExcPending
if a1!=0{goto c
}
if a0==0{L=ag
goto d
}
goto e
x:a6= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(ai))=a6
goto y
z:a7= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(aj))=a7
goto A
B:a8=Fn18891(m,0,a4,8438167,ak)
a=m.M
a9=m.ExcPending
if a9!=0{goto c
}
if a8==0{L=P
goto d
}
goto C
D:ba=Fn18891(m,0,a5,9137268,al)
a=m.M
bb=m.ExcPending
if bb!=0{goto c
}
if ba==0{L=P
goto d
}
goto g
goto g
}
func Fn22638(m*base.Module,l0 int32,l1 int32){a:=m.M
var X,Y,Z,aa,ab,G,ac,ad,i,c,d,ae,e,b,af,f int32
var ag,g,ah,H,ai,aj,j,ak,al,am,an,I,ao,k,ap,aq int32
var ar,as,J,at,au,l,av,aw,ax,ay,K,az,aA,n,aB,aC int32
var aD,aE,L,aF,o,aG,aH,aI,aJ,N,aK,aL,p,aM,aN,aO int32
var aP,O,aQ,aR,q,aS,aT,aU,aV,P,aW,r,aX,aY,aZ,a0 int32
var Q,a1,a2,s,a3,a4,a5,a6,R,a7,a8,t,a9,ba,bb,bc int32
var E,bd,u,be,bf,bg,bh,F,bi,bj,bk,bl,v,w,x,bm int32
var y,h,bn,z,bo,A,bp,S,bq,br,B,bs,bt,bu,bv,T int32
var bw,C,bx,by,bz,bA,U,bB,bC,D,bD,bE,bF,bG,V,W int32
X= *_i32(a,uint32(l1)+88)
Y= *_i32(a,uint32(l1)+64)
Z= *_i32(a,uint32(l1)+40)
aa= *_i32(a,uint32(l1)+16)
ab= *_i32(a,uint32(l0))
G= *_i32(a,uint32(l0)+4)
ac= *_i32(a,uint32(l1))
ad= *_i32(a,uint32(l1)+4)
i=base.I32_rotl(G+ac,ad)
c=255
d=2
ae= *_i32(a,uint32(i&c<<(uint(d)%32))+uint32(_consts[90]))
e=6
b=1020
af= *_i32(a,uint32(int32(uint32(i)>>(uint(e)%32))&b)+uint32(_consts[91]))
f=22
ag= *_i32(a,uint32(int32(uint32(i)>>(uint(f)%32))&b)+uint32(_consts[92]))
g=14
ah= *_i32(a,uint32(int32(uint32(i)>>(uint(g)%32))&b)+uint32(_consts[93]))
H=ab^(ae^af-ag+ah)
ai= *_i32(a,uint32(l1)+8)
aj= *_i32(a,uint32(l1)+12)
j=base.I32_rotl(H^ai,aj)
ak= *_i32(a,uint32(int32(uint32(j)>>(uint(g)%32))&b)+uint32(_consts[93]))
al= *_i32(a,uint32(int32(uint32(j)>>(uint(f)%32))&b)+uint32(_consts[92]))
am= *_i32(a,uint32(int32(uint32(j)>>(uint(e)%32))&b)+uint32(_consts[91]))
an= *_i32(a,uint32(j&c<<(uint(d)%32))+uint32(_consts[90]))
I=ak^(al+(am-an))^G
ao= *_i32(a,uint32(l1)+20)
k=base.I32_rotl(aa-I,ao)
ap= *_i32(a,uint32(k&c<<(uint(d)%32))+uint32(_consts[90]))
aq= *_i32(a,uint32(int32(uint32(k)>>(uint(e)%32))&b)+uint32(_consts[91]))
ar= *_i32(a,uint32(int32(uint32(k)>>(uint(f)%32))&b)+uint32(_consts[92]))
as= *_i32(a,uint32(int32(uint32(k)>>(uint(g)%32))&b)+uint32(_consts[93]))
J=ap+aq^ar-as^H
at= *_i32(a,uint32(l1)+24)
au= *_i32(a,uint32(l1)+28)
l=base.I32_rotl(J+at,au)
av= *_i32(a,uint32(l&c<<(uint(d)%32))+uint32(_consts[90]))
aw= *_i32(a,uint32(int32(uint32(l)>>(uint(e)%32))&b)+uint32(_consts[91]))
ax= *_i32(a,uint32(int32(uint32(l)>>(uint(f)%32))&b)+uint32(_consts[92]))
ay= *_i32(a,uint32(int32(uint32(l)>>(uint(g)%32))&b)+uint32(_consts[93]))
K=av^aw-ax+ay^I
az= *_i32(a,uint32(l1)+32)
aA= *_i32(a,uint32(l1)+36)
n=base.I32_rotl(K^az,aA)
aB= *_i32(a,uint32(int32(uint32(n)>>(uint(g)%32))&b)+uint32(_consts[93]))
aC= *_i32(a,uint32(int32(uint32(n)>>(uint(f)%32))&b)+uint32(_consts[92]))
aD= *_i32(a,uint32(int32(uint32(n)>>(uint(e)%32))&b)+uint32(_consts[91]))
aE= *_i32(a,uint32(n&c<<(uint(d)%32))+uint32(_consts[90]))
L=aB^(aC+(aD-aE))^J
aF= *_i32(a,uint32(l1)+44)
o=base.I32_rotl(Z-L,aF)
aG= *_i32(a,uint32(o&c<<(uint(d)%32))+uint32(_consts[90]))
aH= *_i32(a,uint32(int32(uint32(o)>>(uint(e)%32))&b)+uint32(_consts[91]))
aI= *_i32(a,uint32(int32(uint32(o)>>(uint(f)%32))&b)+uint32(_consts[92]))
aJ= *_i32(a,uint32(int32(uint32(o)>>(uint(g)%32))&b)+uint32(_consts[93]))
N=aG+aH^aI-aJ^K
aK= *_i32(a,uint32(l1)+48)
aL= *_i32(a,uint32(l1)+52)
p=base.I32_rotl(N+aK,aL)
aM= *_i32(a,uint32(p&c<<(uint(d)%32))+uint32(_consts[90]))
aN= *_i32(a,uint32(int32(uint32(p)>>(uint(e)%32))&b)+uint32(_consts[91]))
aO= *_i32(a,uint32(int32(uint32(p)>>(uint(f)%32))&b)+uint32(_consts[92]))
aP= *_i32(a,uint32(int32(uint32(p)>>(uint(g)%32))&b)+uint32(_consts[93]))
O=aM^aN-aO+aP^L
aQ= *_i32(a,uint32(l1)+56)
aR= *_i32(a,uint32(l1)+60)
q=base.I32_rotl(O^aQ,aR)
aS= *_i32(a,uint32(int32(uint32(q)>>(uint(g)%32))&b)+uint32(_consts[93]))
aT= *_i32(a,uint32(int32(uint32(q)>>(uint(f)%32))&b)+uint32(_consts[92]))
aU= *_i32(a,uint32(int32(uint32(q)>>(uint(e)%32))&b)+uint32(_consts[91]))
aV= *_i32(a,uint32(q&c<<(uint(d)%32))+uint32(_consts[90]))
P=aS^(aT+(aU-aV))^N
aW= *_i32(a,uint32(l1)+68)
r=base.I32_rotl(Y-P,aW)
aX= *_i32(a,uint32(r&c<<(uint(d)%32))+uint32(_consts[90]))
aY= *_i32(a,uint32(int32(uint32(r)>>(uint(e)%32))&b)+uint32(_consts[91]))
aZ= *_i32(a,uint32(int32(uint32(r)>>(uint(f)%32))&b)+uint32(_consts[92]))
a0= *_i32(a,uint32(int32(uint32(r)>>(uint(g)%32))&b)+uint32(_consts[93]))
Q=aX+aY^aZ-a0^O
a1= *_i32(a,uint32(l1)+72)
a2= *_i32(a,uint32(l1)+76)
s=base.I32_rotl(Q+a1,a2)
a3= *_i32(a,uint32(s&c<<(uint(d)%32))+uint32(_consts[90]))
a4= *_i32(a,uint32(int32(uint32(s)>>(uint(e)%32))&b)+uint32(_consts[91]))
a5= *_i32(a,uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[92]))
a6= *_i32(a,uint32(int32(uint32(s)>>(uint(g)%32))&b)+uint32(_consts[93]))
R=a3^a4-a5+a6^P
a7= *_i32(a,uint32(l1)+80)
a8= *_i32(a,uint32(l1)+84)
t=base.I32_rotl(R^a7,a8)
a9= *_i32(a,uint32(int32(uint32(t)>>(uint(g)%32))&b)+uint32(_consts[93]))
ba= *_i32(a,uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[92]))
bb= *_i32(a,uint32(int32(uint32(t)>>(uint(e)%32))&b)+uint32(_consts[91]))
bc= *_i32(a,uint32(t&c<<(uint(d)%32))+uint32(_consts[90]))
E=a9^(ba+(bb-bc))^Q
bd= *_i32(a,uint32(l1)+92)
u=base.I32_rotl(X-E,bd)
be= *_i32(a,uint32(u&c<<(uint(d)%32))+uint32(_consts[90]))
bf= *_i32(a,uint32(int32(uint32(u)>>(uint(e)%32))&b)+uint32(_consts[91]))
bg= *_i32(a,uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[92]))
bh= *_i32(a,uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[93]))
F=be+bf^bg-bh^R
bi= *_i32(a,uint32(l1)+128)
if bi!=0{V=E
W=F
}else{bj= *_i32(a,uint32(l1)+112)
bk= *_i32(a,uint32(l1)+96)
bl= *_i32(a,uint32(l1)+100)
v=base.I32_rotl(bk+F,bl)
w=255
x=2
bm= *_i32(a,uint32(v&w<<(uint(x)%32))+uint32(_consts[90]))
y=6
h=1020
bn= *_i32(a,uint32(int32(uint32(v)>>(uint(y)%32))&h)+uint32(_consts[91]))
z=22
bo= *_i32(a,uint32(int32(uint32(v)>>(uint(z)%32))&h)+uint32(_consts[92]))
A=14
bp= *_i32(a,uint32(int32(uint32(v)>>(uint(A)%32))&h)+uint32(_consts[93]))
S=bm^bn-bo+bp^E
bq= *_i32(a,uint32(l1)+104)
br= *_i32(a,uint32(l1)+108)
B=base.I32_rotl(S^bq,br)
bs= *_i32(a,uint32(int32(uint32(B)>>(uint(A)%32))&h)+uint32(_consts[93]))
bt= *_i32(a,uint32(int32(uint32(B)>>(uint(z)%32))&h)+uint32(_consts[92]))
bu= *_i32(a,uint32(int32(uint32(B)>>(uint(y)%32))&h)+uint32(_consts[91]))
bv= *_i32(a,uint32(B&w<<(uint(x)%32))+uint32(_consts[90]))
T=bs^(bt+(bu-bv))^F
bw= *_i32(a,uint32(l1)+116)
C=base.I32_rotl(bj-T,bw)
bx= *_i32(a,uint32(C&w<<(uint(x)%32))+uint32(_consts[90]))
by= *_i32(a,uint32(int32(uint32(C)>>(uint(y)%32))&h)+uint32(_consts[91]))
bz= *_i32(a,uint32(int32(uint32(C)>>(uint(z)%32))&h)+uint32(_consts[92]))
bA= *_i32(a,uint32(int32(uint32(C)>>(uint(A)%32))&h)+uint32(_consts[93]))
U=bx+by^bz-bA^S
bB= *_i32(a,uint32(l1)+120)
bC= *_i32(a,uint32(l1)+124)
D=base.I32_rotl(U+bB,bC)
bD= *_i32(a,uint32(D&w<<(uint(x)%32))+uint32(_consts[90]))
bE= *_i32(a,uint32(int32(uint32(D)>>(uint(y)%32))&h)+uint32(_consts[91]))
bF= *_i32(a,uint32(int32(uint32(D)>>(uint(z)%32))&h)+uint32(_consts[92]))
bG= *_i32(a,uint32(int32(uint32(D)>>(uint(A)%32))&h)+uint32(_consts[93]))
V=U
W=bD^bE-bF+bG^T
}
*_i32(a,uint32(l0))=W
*_i32(a,uint32(l0)+4)=V
return
}
func Fn22850(m*base.Module,l0 int32){a:=m.M
var o,p,q,b,i,r,s,d,t,u,v,w,x,y,z,A int32
var B,C,D,E,F,G,H,I,J,j,c,k,K,L,N,O int32
var P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae int32
var af,ag,ah,ai,e,aj,ak,al,am,an,ao,ap,aq,ar,as,at int32
var au,av,aw,ax,ay,az,f,aA,aB,aC,aD,aE,aF,aG,aH,aI int32
var aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,g,aU,aV,aW,aX int32
var aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,l,n,h int32
var bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq int32
var br int32
_,_,_,_,_,_,_,_,_,_,_,_=E,G,Z,ab,au,aw,aL,aN,a5,a7,bl,bn
o=m.G0
p=m.G4
if o-p<65536{goto p
}
q=m.G0
m.G0=q-32
b= *_i32(a,uint32(l0))
i= *_i32(a,uint32(l0)+116)
if i==0{goto b
}
r=int32(*_u16(a,uint32(l0)+146))
Fn22855(m,i,r*5)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
d= *_i32(a,uint32(l0)+116)
t= *_i32(a,uint32(b)+356)
if uint32(t)<=uint32(d){goto h
}
u= *_i32(a,uint32(b)+348)
if uint32(u)<=uint32(d){goto q
}
w= *_i32(a,uint32(b)+352)
if uint32(d)<uint32(w){goto h
}
x= *_i32(a,uint32(b)+336)
*_i32(a,uint32(d))=x
*_i32(a,uint32(b)+336)=d
b:j= *_i32(a,uint32(l0)+224)
if j!=0{goto r
}
s:af=int32(*_u8(a,uint32(l0)+151))
if af==0{goto c
}
ag= *_i32(a,uint32(l0)+100)
ah=int32(*_i16(a,uint32(l0)+16))
Fn22855(m,ag,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
e= *_i32(a,uint32(l0)+128)
if e==0{goto d
}
aj= *_i32(a,uint32(b)+356)
if uint32(aj)<=uint32(e){goto i
}
ak= *_i32(a,uint32(b)+348)
if uint32(ak)<=uint32(e){goto t
}
am= *_i32(a,uint32(b)+352)
if uint32(e)<uint32(am){goto i
}
an= *_i32(a,uint32(b)+336)
*_i32(a,uint32(e))=an
*_i32(a,uint32(b)+336)=e
d:f= *_i32(a,uint32(l0)+204)
if f==0{goto c
}
aA= *_i32(a,uint32(b)+356)
if uint32(aA)<=uint32(f){goto j
}
aB= *_i32(a,uint32(b)+348)
if uint32(aB)<=uint32(f){goto u
}
aD= *_i32(a,uint32(b)+352)
if uint32(f)<uint32(aD){goto j
}
aE= *_i32(a,uint32(b)+336)
*_i32(a,uint32(f))=aE
*_i32(a,uint32(b)+336)=f
c:aR= *_i32(a,uint32(l0)+104)
aS= *_i32(a,uint32(l0)+108)
Fn22856(m,b,aR,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
g= *_i32(a,uint32(l0)+200)
if g==0{goto e
}
aU= *_i32(a,uint32(b)+356)
if uint32(aU)<=uint32(g){goto k
}
aV= *_i32(a,uint32(b)+348)
if uint32(aV)<=uint32(g){goto v
}
aX= *_i32(a,uint32(b)+352)
if uint32(g)<uint32(aX){goto k
}
aY= *_i32(a,uint32(b)+336)
*_i32(a,uint32(g))=aY
*_i32(a,uint32(b)+336)=g
e:l= *_i32(a,uint32(b)+528)
if l!=0{goto l
}
n= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(n))=h
if h==0{goto l
}
*_i32(a,uint32(h)+4)=n
l:bb= *_i32(a,uint32(b)+356)
if uint32(bb)<=uint32(l0){goto m
}
bc= *_i32(a,uint32(b)+348)
if uint32(bc)<=uint32(l0){goto w
}
be= *_i32(a,uint32(b)+352)
if uint32(l0)<uint32(be){goto m
}
bf= *_i32(a,uint32(b)+336)
*_i32(a,uint32(l0))=bf
*_i32(a,uint32(b)+336)=l0
f:br=m.G0
m.G0=br+32
return
p:base.Wasm_trap_unreachable()
for{}
a:return
h:y= *_i32(a,uint32(b)+528)
if y!=0{goto x
}
if d==0{goto b
}
A= *(*int32)(unsafe.Add(a,_consts[94]))
if A!=0{goto y
}
z:I= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[I].(func(*base.Module,int32))(m,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
q:v= *_i32(a,uint32(b)+344)
*_i32(a,uint32(d))=v
*_i32(a,uint32(b)+344)=d
goto b
x:Fn22852(m,b,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
y:B= *(*int32)(unsafe.Add(a,_consts[96]))
C=m.T0[B].(func(*base.Module,int32)int32)(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=28166848
F= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[97]))=F-C
G=28166884
H= *(*int32)(unsafe.Add(a,_consts[98]))
*(*int32)(unsafe.Add(a,_consts[98]))=H-1
goto z
r:c=j
A:k= *_i32(a,uint32(c)+24)
K= *_i32(a,uint32(c))
L= *_i32(a,uint32(c)+4)
Fn22856(m,b,K,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if b==0{goto n
}
O= *_i32(a,uint32(b)+356)
if uint32(O)<=uint32(c){goto o
}
P= *_i32(a,uint32(b)+348)
if uint32(P)<=uint32(c){goto B
}
R= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(R){goto o
}
S= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c))=S
*_i32(a,uint32(b)+336)=c
g:if k!=0{c=k
goto A
}
goto s
n:V= *(*int32)(unsafe.Add(a,_consts[94]))
if V!=0{goto C
}
D:ad= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[ad].(func(*base.Module,int32))(m,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto g
o:T= *_i32(a,uint32(b)+528)
if T==0{goto n
}
Fn22852(m,b,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto g
B:Q= *_i32(a,uint32(b)+344)
*_i32(a,uint32(c))=Q
*_i32(a,uint32(b)+344)=c
goto g
C:W= *(*int32)(unsafe.Add(a,_consts[96]))
X=m.T0[W].(func(*base.Module,int32)int32)(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=28166848
aa= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[97]))=aa-X
ab=28166884
ac= *(*int32)(unsafe.Add(a,_consts[98]))
*(*int32)(unsafe.Add(a,_consts[98]))=ac-1
goto D
i:ao= *_i32(a,uint32(b)+528)
if ao!=0{goto E
}
aq= *(*int32)(unsafe.Add(a,_consts[94]))
if aq!=0{goto F
}
G:ay= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[ay].(func(*base.Module,int32))(m,e)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto d
t:al= *_i32(a,uint32(b)+344)
*_i32(a,uint32(e))=al
*_i32(a,uint32(b)+344)=e
goto d
E:Fn22852(m,b,e)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto d
F:ar= *(*int32)(unsafe.Add(a,_consts[96]))
as=m.T0[ar].(func(*base.Module,int32)int32)(m,e)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=28166848
av= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[97]))=av-as
aw=28166884
ax= *(*int32)(unsafe.Add(a,_consts[98]))
*(*int32)(unsafe.Add(a,_consts[98]))=ax-1
goto G
j:aF= *_i32(a,uint32(b)+528)
if aF!=0{goto H
}
aH= *(*int32)(unsafe.Add(a,_consts[94]))
if aH!=0{goto I
}
J:aP= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[aP].(func(*base.Module,int32))(m,f)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto c
u:aC= *_i32(a,uint32(b)+344)
*_i32(a,uint32(f))=aC
*_i32(a,uint32(b)+344)=f
goto c
H:Fn22852(m,b,f)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto c
I:aI= *(*int32)(unsafe.Add(a,_consts[96]))
aJ=m.T0[aI].(func(*base.Module,int32)int32)(m,f)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=28166848
aM= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[97]))=aM-aJ
aN=28166884
aO= *(*int32)(unsafe.Add(a,_consts[98]))
*(*int32)(unsafe.Add(a,_consts[98]))=aO-1
goto J
k:aZ= *_i32(a,uint32(b)+528)
if aZ!=0{goto K
}
a1= *(*int32)(unsafe.Add(a,_consts[94]))
if a1!=0{goto L
}
M:a9= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[a9].(func(*base.Module,int32))(m,g)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto e
v:aW= *_i32(a,uint32(b)+344)
*_i32(a,uint32(g))=aW
*_i32(a,uint32(b)+344)=g
goto e
K:Fn22852(m,b,g)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto e
L:a2= *(*int32)(unsafe.Add(a,_consts[96]))
a3=m.T0[a2].(func(*base.Module,int32)int32)(m,g)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=28166848
a6= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[97]))=a6-a3
a7=28166884
a8= *(*int32)(unsafe.Add(a,_consts[98]))
*(*int32)(unsafe.Add(a,_consts[98]))=a8-1
goto M
m:if l!=0{goto N
}
bh= *(*int32)(unsafe.Add(a,_consts[94]))
if bh!=0{goto O
}
P:bp= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[bp].(func(*base.Module,int32))(m,l0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto f
w:bd= *_i32(a,uint32(b)+344)
*_i32(a,uint32(l0))=bd
*_i32(a,uint32(b)+344)=l0
goto f
N:Fn22852(m,b,l0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto f
O:bi= *(*int32)(unsafe.Add(a,_consts[96]))
bj=m.T0[bi].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=28166848
bm= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[97]))=bm-bj
bn=28166884
bo= *(*int32)(unsafe.Add(a,_consts[98]))
*(*int32)(unsafe.Add(a,_consts[98]))=bo-1
goto P
}
func Fn23179(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aH,aI,aJ,c,h,N,r,aK,aL,O,aM,z,aN,aO,aP,P int32
var aQ,Q,R,b,aR,A,aS,S,aT,k,i,B,T,U,aU,V int32
var W,X,Y,Z,aa,C,ab,aV,ac,aW,D,ad,E,ae,aX,af int32
var ag,ah,F,ai,aY,aj,ak,G,al,am,v,w,an,aZ,a0,a1 int32
var a2,ao,ap,H,a3,aq,a4,ar,a5,a6,as,a7,a8,a9,l,ba int32
var s,x,bb,bc,d,bd,be,t,bf,at,n,I,bg,J,bh,g int32
var o,au,av,aw,bi,ax,bj,bk,ay,bl,az,bm,bn,bo,aA,bp int32
var bq,br,f,y,aB,bs,j,K,bt,bu,bv,bw,p,q,L,aC int32
var bx,by,bz,bA,bB,e int32
var bC,bD,bE,bF,aD,u,bG,aE,bH,bI,aF,bJ,bK,bL,aG,bM int64
var bN int64
aH=m.G0
aI=m.G4
if aH-aI<65536{goto m
}
aJ=m.G0
c=aJ-16
m.G0=c
h= *_i32(a,uint32(l0)+224)
if l3!=0{goto n
}
N=72
o:r= *_i32(a,uint32(l0+N))
bC= *_i64(a,uint32(l1))
aK= *_i32(a,uint32(r))
aL= *_i32(a,uint32(aK)+8)
O=m.T0[aL].(func(*base.Module,int32,int32,int32,int64)int32)(m,r,c+12,4,bC)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
if O!=0{e=O
goto a
}
z= *_i32(a,uint32(c)+12)
aN= *_i32(a,uint32(l0)+168)
bD= *_i64(a,uint32(l1))
aO= *_i32(a,uint32(r))
aP= *_i32(a,uint32(aO)+8)
P=m.T0[aP].(func(*base.Module,int32,int32,int32,int64)int32)(m,r,h,aN,bD+4)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
if P!=0{e=P
goto a
}
bE= *_i64(a,uint32(l1))
bF= *_i64(a,uint32(l0)+168)
aD=bE+(bF+base.I64_extend_i32_u(l3<<2+4))
*_i64(a,uint32(l1))=aD
Q=101
R=8
b=int32(uint32((z^base.I32_rotr(z,int32(16)))&-16711936)>>(uint(R)%32))^base.I32_rotr(z,R)
if b==0{e=Q
goto a
}
aR= *_i32(a,uint32(l0)+164)
if b==aR{e=Q
goto a
}
A=0
aS= *_i32(a,uint32(l0)+28)
if uint32(aS)<uint32(b){e=A
goto a
}
if l2==0{goto c
}
S=b-1
aT= *_i32(a,uint32(l2))
if uint32(aT)<=uint32(S){goto c
}
k=l2
i=S
p:B= *_i32(a,uint32(k)+8)
if B!=0{goto q
}
aU= *_i32(a,uint32(k))
if 4001<=uint32(aU){goto r
}
aV=int32(*_u8(a,uint32(k+int32(uint32(i)>>3))+12))
if int32(uint32(aV)>>(uint(i&7)%32))&1!=0{e=A
goto a
}
c:if l3==0{goto h
}
ac=Fn23180(m,r,aD-4,c+4)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
if ac!=0{e=ac
goto a
}
if l4!=0{goto h
}
D= *_i32(a,uint32(l0)+52)
ad= *_i32(a,uint32(l0)+168)
E=ad-200
if E<=0{H=D
goto i
}
ae=ad-201
aX=base.I32_div_u_s(ae,int32(200))
af=(aX+1)&3
if af!=0{goto s
}
G=D
al=E
t:if uint32(ae)<600{H=G
goto i
}
am=G
v=al-600
u:w=v+h
an=600
aZ=int32(*_u8(a,uint32(w+an)))
a0=int32(*_u8(a,uint32(w+400)))
a1=int32(*_u8(a,uint32(w+200)))
a2=int32(*_u8(a,uint32(w)))
ao=am+aZ+a0+a1+a2
ap=800
if ap<v+an{am=ao
v=v-ap
goto u
}
H=ao
i:a3= *_i32(a,uint32(c)+4)
if H!=a3{e=101
goto a
}
h:if l2!=0{goto v
}
w:if b!=1{goto j
}
ar=int32(*_u8(a,uint32(h)+20))
a5=int32(*_i16(a,uint32(l0)+150))
if ar==a5{goto j
}
*_u16(a,uint32(l0)+150)=uint16(ar)
j:a6= *_i32(a,uint32(l0)+232)
if a6==0{goto x
}
I=0
*_i32(a,uint32(c)+8)=I
if l3!=0{J=I
goto k
}
g=I
o=1
d:au= *_i32(a,uint32(l0)+64)
av= *_i32(a,uint32(au))
if av==0{goto g
}
aw=int32(*_u8(a,uint32(l0)+17))
if uint32(aw)<=3{goto y
}
if o==0{goto g
}
z:aG= *_i64(a,uint32(l0)+168)
bi= *_i32(a,uint32(av)+12)
ax=m.T0[bi].(func(*base.Module,int32,int32,int32,int64)int32)(m,au,h,base.I32_wrap_i64(aG),aG*base.I64_extend_i32_u(b-1))
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
bk= *_i32(a,uint32(l0)+36)
if uint32(bk)<uint32(b){goto A
}
B:ay= *_i32(a,uint32(l0)+96)
if ay==0{p=g
q=ax
goto e
}
Fn23181(m,ay,b,h)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
p=g
q=ax
e:if p==0{e=q
goto a
}
L= *_i32(a,uint32(p)+4)
aC= *_i32(a,uint32(l0)+168)
if aC!=0{goto C
}
D:bx= *_i32(a,uint32(c)+8)
by= *_i32(a,uint32(l0)+216)
m.T0[by].(func(*base.Module,int32))(m,bx)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
if b==1{goto E
}
F:bA= *_i32(a,uint32(c)+8)
Fn22906(m,bA)
a=m.M
bB=m.ExcPending
if bB!=0{goto b
}
e=q
a:m.G0=c+16
return e
m:base.Wasm_trap_unreachable()
for{}
n:N=68
goto o
b:return 0
q:T=base.I32_div_u_s(i,B)
U= *_i32(a,uint32(k+T<<2)+12)
if U!=0{k=U
i=i-T*B
goto p
}
goto c
r:V=k+12
W=base.I32_rem_u_s(i,int32(125))
X= *_i32(a,uint32(V+W<<2))
if X==0{goto c
}
Y=X
Z=W
G:if Y==i+1{e=A
goto a
}
aa=Z+1
if aa!=125{goto H
}
C=0
I:ab= *_i32(a,uint32(V+C<<2))
if ab!=0{Y=ab
Z=C
goto G
}
goto c
H:C=aa
goto I
s:ag=af
ah=D
F=E
J:ai=F-200
aY=int32(*_u8(a,uint32(F+h)))
aj=ah+aY
ak=ag-1
if ak!=0{ag=ak
ah=aj
F=ai
goto J
}
G=aj
al=ai
goto t
v:aq=Fn23115(m,l2,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if aq!=0{e=aq
goto a
}
goto w
k:bh=int32(*_u8(a,uint32(l0)+7))
if bh!=0{g=J
o=1
goto d
}
bK= *_i64(a,uint32(l1))
bL= *_i64(a,uint32(l0)+88)
g=J
o=base.B2i32(bK<=bL)
goto d
K:if n==0{goto L
}
bg=int32(*_u8(a,uint32(n)+28))
g=n
o=base.B2i32(bg&8==0)
goto d
x:as=0
a7= *_i32(a,uint32(l0)+228)
a8= *_i32(a,uint32(a7)+52)
a9= *(*int32)(unsafe.Add(a,_consts[99]))
l=m.T0[a9].(func(*base.Module,int32,int32,int32)int32)(m,a8,b,as)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
if l!=0{goto M
}
at=as
N:n=at
O: *_i32(a,uint32(c)+8)=n
if l3==0{goto K
}
J=n
goto k
M:s= *_i32(a,uint32(l0)+228)
x= *_i32(a,uint32(l)+4)
bb= *_i32(a,uint32(x))
if bb!=0{bI= *_i64(a,uint32(s)+16)
aF=1
*_i64(a,uint32(s)+16)=bI+aF
bJ= *_i64(a,uint32(x)+32)
*_i64(a,uint32(x)+32)=bJ+aF
at=x
goto N
}
bc= *_i32(a,uint32(l)+4)
d=bc
P:u=0
*_i64(a,uint32(d)+40)=u
*_i64(a,uint32(d)+32)=u
*_i64(a,uint32(d)+24)=u
*_i64(a,uint32(d)+16)=u
bd= *_i32(a,uint32(l))
*_i64(a,uint32(d)+48)=u
*_i32(a,uint32(d))=l
*_i32(a,uint32(d)+12)=s
*_i32(a,uint32(d)+8)=d+48
be=1
*_u16(a,uint32(d)+28)=uint16(be)
*_i32(a,uint32(d)+24)=b
*_i32(a,uint32(d)+4)=bd
t= *_i32(a,uint32(l)+4)
bf= *_i32(a,uint32(t))
if bf==0{d=t
goto P
}
bG= *_i64(a,uint32(s)+16)
aE=1
*_i64(a,uint32(s)+16)=bG+aE
bH= *_i64(a,uint32(t)+32)
*_i64(a,uint32(t)+32)=bH+aE
n=t
goto O
L:g=0
o=1
goto d
g:az=0
if l3!=0{p=g
q=az
goto e
}
if g!=0{p=g
q=az
goto e
}
bm=int32(*_u8(a,uint32(l0)+21))
bn=bm|2
*_u8(a,uint32(l0)+21)=uint8(bn)
bo= *_i32(a,uint32(l0)+220)
aA=m.T0[bo].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,c+8,1)
a=m.M
bp=m.ExcPending
if bp!=0{goto b
}
bq=int32(*_u8(a,uint32(l0)+21))
br=bq&253
*_u8(a,uint32(l0)+21)=uint8(br)
if aA!=0{e=aA
goto a
}
f= *_i32(a,uint32(c)+8)
y=int32(*_u16(a,uint32(f)+28))
if y&17==0{goto f
}
aB=y&65519
*_u16(a,uint32(f)+28)=uint16(aB)
if y&1==0{goto f
}
*_i32(a,uint32(f)+44)=0
bs=aB^3
*_u16(a,uint32(f)+28)=uint16(bs)
j= *_i32(a,uint32(f)+12)
K= *_i32(a,uint32(j))
*_i32(a,uint32(f)+40)=K
if K!=0{goto Q
}
*_i32(a,uint32(j)+4)=f
bt=int32(*_u8(a,uint32(j)+40))
if bt==0{goto l
}
bu=1
*_u8(a,uint32(j)+41)=uint8(bu)
l: *_i32(a,uint32(j))=f
if y&8!=0{goto f
}
bv= *_i32(a,uint32(j)+8)
if bv!=0{goto f
}
*_i32(a,uint32(j)+8)=f
f:bw= *_i32(a,uint32(c)+8)
p=bw
q=0
goto e
y:if base.B2i32(aw==0)&o!=0{goto z
}
goto g
A: *_i32(a,uint32(l0)+36)=b
goto B
Q: *_i32(a,uint32(K)+44)=f
goto l
C:base.MemoryCopy(m,L,h,aC)
goto D
E:bM= *_i64(a,uint32(L)+32)
*_i64(a,uint32(l0)+120)=bM
bN= *_i64(a,uint32(L)+24)
*_i64(a,uint32(l0)+112)=bN
goto F
}
func Fn24182(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var au,av,aw,b,f,e,A,p,ax,B,C,ay,q,az,aA,D int32
var aB,E,F,d,g,aC,G,H,I,J,aD,K,aE,L,aF,h int32
var r,aG,aH,N,aI,O,i,aJ,aK,P,s,aL,aM,Q,aN,R int32
var t,j,n,S,T,U,V,aO,W,aP,X,aQ,Y,aR,Z,aS int32
var aT,aU,u,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,aa,ab,a5 int32
var ac,a6,v,a7,c,a8,a9,ad,ae,af,ag,ah,ba,ai,bb,aj int32
var bc,ak,w,k,x,bd,be,al,bf,am,y,o,an,ao,ap,aq int32
var bg,ar,bh,as,bi,at,z,l int32
au=m.G0
av=m.G4
if au-av<65536{goto r
}
aw=m.G0
b=aw-144
m.G0=b
f=0
if l1&1!=0{l=f
goto c
}
e= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=e+1
A= *_i32(a,uint32(l0)+4)
if A<0{goto d
}
if A<e{l=f
goto c
}
p= *_i32(a,uint32(l0))
if e<p{l=f
goto c
}
if p==0{goto d
}
if e!=p{goto d
}
*_i32(a,uint32(l0)+56)=l4
d:ax= *_i32(a,uint32(l0)+60)
if ax==0{goto s
}
B= *_i32(a,uint32(l0)+44)
if B<e{goto t
}
u:ay= *_i32(a,uint32(l0)+56)
if l4<=ay{d=f
g=0
goto e
}
q= *_i32(a,uint32(l0)+12)
if q!=0{goto v
}
F=f
w: *_i32(a,uint32(l0)+60)=0
d=F
g=1
e:aC= *_i32(a,uint32(l0)+44)
if e!=aC{goto h
}
if g==0{goto h
}
if d!=0{h=d
goto f
}
G= *_i32(a,uint32(l0)+16)
if G==0{h=d
goto f
}
H= *_i32(a,uint32(l0)+56)
I=G+H
J=l4-H
if J<0{goto x
}
K=J
y:aE= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+88)=I
*_i32(a,uint32(b)+84)=K
*_i32(a,uint32(b)+80)=aE
L=Fn22877(m,8604520,b+80)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l0)+64)=L
if L!=0{h=0
goto f
}
i=7
g: *_i32(a,uint32(l0)+60)=1
*_i32(a,uint32(l0)+56)=l4
aJ= *_i32(a,uint32(l0)+48)
if e!=aJ{c=i
goto b
}
j=i
n=l0+48
i:if j!=0{goto j
}
S= *_i32(a,uint32(l0)+16)
if S==0{goto j
}
T= *_i32(a,uint32(l0)+56)
U=S+T
V=l5-T
if V<0{goto z
}
W=V
A:aP= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+56)=U
*_i32(a,uint32(b)+52)=W
*_i32(a,uint32(b)+48)=aP
X=Fn22877(m,8604520,b+48)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(l0)+56)=l5
*_i32(a,uint32(l0)+64)=X
if X!=0{goto k
}
c=7
b:a8= *_i32(a,uint32(l0)+4)
if e!=a8{l=c
goto c
}
a9= *_i32(a,uint32(l0)+60)
if a9!=0{goto B
}
o=c
C:if o!=0{z=o
goto l
}
an= *_i32(a,uint32(l0)+16)
if an==0{z=o
goto l
}
ao= *_i32(a,uint32(l0)+56)
ap=an+ao
aq=l5-ao
if aq<0{goto D
}
ar=aq
E:bh= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+8)=ap
*_i32(a,uint32(b)+4)=ar
*_i32(a,uint32(b))=bh
as=Fn22877(m,8604520,b)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(l0)+64)=as
if as!=0{goto F
}
at=7
G:z=at
l: *_i32(a,uint32(l0)+56)=l5
l=z
c:m.G0=b+144
return l
r:base.Wasm_trap_unreachable()
for{}
s:d=f
g=1
goto e
t:C=0
if C<=B{d=f
g=C
goto e
}
goto u
v:az=Fn37997(m,q)
a=m.M
aA= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+120)=q
*_i32(a,uint32(b)+116)=az
*_i32(a,uint32(b)+112)=aA
D=Fn22877(m,8604520,b+112)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l0)+64)=D
if D!=0{goto H
}
E=7
I:F=E
goto w
a:return 0
H:E=0
goto I
h:aK= *_i32(a,uint32(l0)+48)
if e!=aK{c=d
goto b
}
P=l0+48
if g==0{j=d
n=P
goto i
}
if d!=0{t=d
goto m
}
s= *_i32(a,uint32(l0)+8)
if s==0{t=d
goto m
}
aL=Fn37997(m,s)
a=m.M
aM= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+104)=s
*_i32(a,uint32(b)+100)=aL
*_i32(a,uint32(b)+96)=aM
Q=Fn22877(m,8604520,b+96)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(l0)+64)=Q
if Q!=0{goto J
}
R=7
K:t=R
m: *_i32(a,uint32(l0)+60)=1
j=t
n=P
goto i
f:if h!=0{i=h
goto g
}
r= *_i32(a,uint32(l0)+8)
if r==0{i=h
goto g
}
aG=Fn37997(m,r)
a=m.M
aH= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+72)=r
*_i32(a,uint32(b)+68)=aG
*_i32(a,uint32(b)+64)=aH
N=Fn22877(m,8604520,b- -64)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(l0)+64)=N
if N!=0{goto L
}
O=7
M:i=O
goto g
x:aD=Fn37997(m,I)
a=m.M
K=aD
goto y
L:O=0
goto M
J:R=0
goto K
k: *_i64(a,uint32(l0)+44)= -1
Y= *_i32(a,uint32(l0)+36)
aR= *_i32(a,uint32(l0)+40)
if Y<aR{goto N
}
O:c=0
goto b
j: *_i32(a,uint32(l0)+56)=l5
if j!=0{c=j
goto b
}
goto k
z:aO=Fn37997(m,U)
a=m.M
W=aO
goto A
N:Z=Y
P:aS= *_i32(a,uint32(l0)+28)
aT= *_i32(a,uint32(l0)+24)
aU= *_i32(a,uint32(aT)+36)
u=m.T0[aU].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,aS,Z,b+140,b+136,b+132)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if u!=0{c=u
goto b
}
aW= *_i32(a,uint32(b)+136)
aX= *_i32(a,uint32(l0)+32)
if aW!=aX{goto n
}
aY= *_i32(a,uint32(b)+132)
aZ= *_i32(a,uint32(l0)+28)
a0= *_i32(a,uint32(b)+140)
a1= *_i32(a,uint32(l0)+24)
a2= *_i32(a,uint32(a1)+28)
a3=m.T0[a2].(func(*base.Module,int32,int32)int32)(m,aZ,a0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
aa=aY+a3-1
ab= *_i32(a,uint32(b)+132)
a5= *_i32(a,uint32(l0)+44)
if a5<0{goto Q
}
ac= *_i32(a,uint32(n))
if ac<ab{c=u
goto b
}
if aa<=ac{goto n
}
R: *_i32(a,uint32(n))=aa
n:a6= *_i32(a,uint32(l0)+36)
v=a6+1
*_i32(a,uint32(l0)+36)=v
a7= *_i32(a,uint32(l0)+40)
if v<a7{Z=v
goto P
}
goto O
Q: *_i32(a,uint32(l0)+44)=ab
goto R
B:ad= *_i32(a,uint32(l0)+44)
if ad<0{k=c
goto o
}
if e<ad{k=c
goto o
}
if c!=0{w=c
goto p
}
ae= *_i32(a,uint32(l0)+16)
if ae==0{w=c
goto p
}
af= *_i32(a,uint32(l0)+56)
ag=ae+af
ah=l5-af
if ah<0{goto S
}
ai=ah
T:bb= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+40)=ag
*_i32(a,uint32(b)+36)=ai
*_i32(a,uint32(b)+32)=bb
aj=Fn22877(m,8604520,b+32)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(l0)+64)=aj
if aj!=0{goto U
}
ak=7
V:w=ak
p: *_i32(a,uint32(l0)+56)=l5
k=w
o:if k!=0{y=k
goto q
}
x= *_i32(a,uint32(l0)+12)
if x==0{y=k
goto q
}
bd=Fn37997(m,x)
a=m.M
be= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+24)=x
*_i32(a,uint32(b)+20)=bd
*_i32(a,uint32(b)+16)=be
al=Fn22877(m,8604520,b+16)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(l0)+64)=al
if al!=0{goto W
}
am=7
X:y=am
q: *_i32(a,uint32(l0)+60)=0
o=y
goto C
S:ba=Fn37997(m,ag)
a=m.M
ai=ba
goto T
U:ak=0
goto V
W:am=0
goto X
D:bg=Fn37997(m,ap)
a=m.M
ar=bg
goto E
F:at=0
goto G
}
func Fn25595(m*base.Module,l0 int32)int32{a:=m.M
var ak,b,al,J,e,K,l,n,L,o,N,p,q,am,an,ao int32
var O,ap,r,aq,ar,as,at,au,av,aw,P,c,Q,ax,s,ay int32
var az,f,aA,aB,aC,aD,g,h,aE,R,aF,S,aG,t,u,aH int32
var T,aI,v,w,aJ,U,aK,x,y,aL,V,aM,aN,aO,W,z int32
var aP,aQ,aR,aS,aT,aU,A,aV,aW,aX,aY,aZ,X,a0,a1,B int32
var a2,a3,a4,C,Y,a5,a6,D,Z,a7,a8,E,aa,a9,ba,F int32
var ab,bb,bc,bd,be,bf,bg,bh,ac,bi,G,ad,bj,bk,bl,bm int32
var bn,bo,bp,bq,br,bs,ae,bt,bu,af,bv,bw,ag,ah,bx,by int32
var bz,i,j,k,bA,bB,H,bC,I,ai,bD,bE,bF,bG,bH,bI int32
var bJ,bK,bL,bM,aj,d int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_=an,as,aB,aQ,aS,aW,aY,a0,a3,bj,bl,bn,bp,br
ak=m.G0
b=ak-16
m.G0=b
al= *_i32(a,uint32(l0)+uint32(_consts[100]))
switch al{case 0:goto g
default:case 2:goto d
case 3:goto e
}
b:ae= *_i32(a,uint32(l0)+uint32(_consts[101]))
if ae!=0{goto h
}
i:af= *_i32(a,uint32(l0)+uint32(_consts[102]))
if af!=0{goto j
}
k:ag= *_i32(a,uint32(l0)+uint32(_consts[103]))
if ag!=0{goto l
}
m:aj=0
*_i32(a,uint32(l0)+uint32(_consts[100]))=aj
d=aj
c:m.G0=b+16
return d
e:aU= *_i32(a,uint32(l0)+uint32(_consts[102]))
A=Fn25735(m,l0,24637590,l0+79764,l0+79768,1,aU+12,4,l0+79744)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if A!=0{goto n
}
X= *_i32(a,uint32(l0)+uint32(_consts[104]))
if X==0{goto o
}
B= *_i32(a,uint32(l0)+uint32(_consts[101]))
a2=int32(*_u8(a,uint32(B)))
switch a2-91{case 0:goto p
case 1:goto q
default:goto b
}
d:aN= *_i32(a,uint32(l0)+uint32(_consts[102]))
aO= *_i32(a,uint32(l0)+uint32(_consts[105]))
W=0
z=Fn25764(m,l0,aN,aO,W,W)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if z!=0{goto r
}
*_i32(a,uint32(l0)+uint32(_consts[100]))=3
goto e
g: *_i32(a,uint32(l0)+uint32(_consts[101]))=0
*_i64(a,uint32(l0)+uint32(_consts[103]))=0
*_i32(a,uint32(l0)+uint32(_consts[105]))=24
J= *_i32(a,uint32(l0)+340)
e=l0+332
K= *_i32(a,uint32(e)+4)
if K!=0{goto s
}
p=J
t: *_i32(a,uint32(l0)+uint32(_consts[106]))=p
*_i64(a,uint32(l0)+uint32(_consts[107]))=0
*_i32(a,uint32(l0)+340)=p+1
q=Fn25725(m,l0,648)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[103]))=q
if q==0{goto u
}
O=7
*_i32(a,uint32(q)+16)=O
ap= *_i32(a,uint32(l0)+4)
r=m.T0[ap].(func(*base.Module,int32,int32)int32)(m,O,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l0)+uint32(_consts[103]))
*_i32(a,uint32(ar)+12)=r
if r==0{goto v
}
base.MemoryCopy(m,r,int32(8737654),int32(7))
c= *_i32(a,uint32(l0)+uint32(_consts[103]))
Q=2097152
*_i32(a,uint32(c)+56)=Q
ax= *_i32(a,uint32(l0)+uint32(_consts[106]))
*_i32(a,uint32(c)+28)=ax
*_i32(a,uint32(c)+76)=l0
*_i32(a,uint32(c)+60)=32768
*_i32(a,uint32(c)+52)=Q
*_i32(a,uint32(c))=0
*_i32(a,uint32(c)+8)=e
s= *_i32(a,uint32(e))
*_i32(a,uint32(e))=c
*_i32(a,uint32(c)+4)=s
if s!=0{goto w
}
*_i32(a,uint32(e)+4)=c
x:ay= *_i32(a,uint32(l0)+uint32(_consts[105]))
az= *_i32(a,uint32(l0)+4)
f=m.T0[az].(func(*base.Module,int32,int32)int32)(m,ay,l0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[102]))=f
*_i32(a,uint32(b)+12)=f
if f==0{goto y
}
*_i32(a,uint32(b)+12)=f+1
aD=90
*_u8(a,uint32(f))=uint8(aD)
g=b+12
h=7
aE= *_i32(a,uint32(g))
R=8
*_i32(a,uint32(aE))=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(R)%32))^base.I32_rotr(h,R)
aF= *_i32(a,uint32(g))
S=aF+4
*_i32(a,uint32(g))=S
base.MemoryCopy(m,S,int32(8737654),h)
aG= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aG+h
t=b+12
u= *_i32(a,uint32(l0)+uint32(_consts[106]))
aH= *_i32(a,uint32(t))
T=8
*_i32(a,uint32(aH))=int32(uint32((u^base.I32_rotr(u,int32(16)))&-16711936)>>(uint(T)%32))^base.I32_rotr(u,T)
aI= *_i32(a,uint32(t))
*_i32(a,uint32(t))=aI+4
v=b+12
w=2097152
aJ= *_i32(a,uint32(v))
U=8
*_i32(a,uint32(aJ))=int32(uint32((w^base.I32_rotr(w,int32(16)))&-16711936)>>(uint(U)%32))^base.I32_rotr(w,U)
aK= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aK+4
x=b+12
y=32768
aL= *_i32(a,uint32(x))
V=8
*_i32(a,uint32(aL))=int32(uint32((y^base.I32_rotr(y,int32(16)))&-16711936)>>(uint(V)%32))^base.I32_rotr(y,V)
aM= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aM+4
*_i32(a,uint32(l0)+uint32(_consts[100]))=2
goto d
s:l=J
n=K
z:L= *_i32(a,uint32(n)+28)
if uint32(l)<uint32(L){goto A
}
o=l
B:N= *_i32(a,uint32(n))
if N!=0{l=o
n=N
goto z
}
p=o
goto t
A:o=L
goto B
a:return 0
u:an=Fn25714(m,l0,-6,9145866)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
d=0
goto c
v:as=Fn25714(m,l0,-6,8938853)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(l0)+uint32(_consts[103]))
av= *_i32(a,uint32(l0)+12)
m.T0[av].(func(*base.Module,int32,int32))(m,au,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
P=0
*_i32(a,uint32(l0)+uint32(_consts[103]))=P
d=P
goto c
w: *_i32(a,uint32(s))=c
goto x
y:aB=Fn25714(m,l0,-6,8513731)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
r:if z== -37{goto C
}
aS=Fn25714(m,l0,z,8462768)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
C:aQ=Fn25714(m,l0,-37,8462727)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
d=0
goto c
n:if A== -37{goto D
}
aY=Fn25714(m,l0,A,8648897)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
D:aW=Fn25714(m,l0,-37,8809551)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
d=0
goto c
o:a0=Fn25714(m,l0,-14,8871356)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
q:G= *_i32(a,uint32(B+5))
ad=8
switch int32(uint32((G^base.I32_rotr(G,int32(16)))&-16711936)>>(uint(ad)%32))^base.I32_rotr(G,ad)-1{case 0:goto E
case 1:goto F
case 2:goto G
case 3:goto H
default:}
br=Fn25714(m,l0,-21,8911393)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto b
p:if uint32(X)<=16{goto I
}
C= *_i32(a,uint32(B+5))
Y=8
a5= *_i32(a,uint32(l0)+uint32(_consts[103]))
*_i32(a,uint32(a5)+48)=int32(uint32((C^base.I32_rotr(C,int32(16)))&-16711936)>>(uint(Y)%32))^base.I32_rotr(C,Y)
a6= *_i32(a,uint32(l0)+uint32(_consts[101]))
D= *_i32(a,uint32(a6+9))
Z=8
a7= *_i32(a,uint32(l0)+uint32(_consts[103]))
*_i32(a,uint32(a7)+36)=int32(uint32((D^base.I32_rotr(D,int32(16)))&-16711936)>>(uint(Z)%32))^base.I32_rotr(D,Z)
a8= *_i32(a,uint32(l0)+uint32(_consts[101]))
E= *_i32(a,uint32(a8+9))
aa=8
a9= *_i32(a,uint32(l0)+uint32(_consts[103]))
*_i32(a,uint32(a9)+32)=int32(uint32((E^base.I32_rotr(E,int32(16)))&-16711936)>>(uint(aa)%32))^base.I32_rotr(E,aa)
ba= *_i32(a,uint32(l0)+uint32(_consts[101]))
F= *_i32(a,uint32(ba+13))
ab=8
bb= *_i32(a,uint32(l0)+uint32(_consts[103]))
*_i32(a,uint32(bb)+40)=int32(uint32((F^base.I32_rotr(F,int32(16)))&-16711936)>>(uint(ab)%32))^base.I32_rotr(F,ab)
bc= *_i32(a,uint32(l0)+uint32(_consts[102]))
bd= *_i32(a,uint32(l0)+12)
m.T0[bd].(func(*base.Module,int32,int32))(m,bc,l0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[102]))=0
bf= *_i32(a,uint32(l0)+uint32(_consts[101]))
bg= *_i32(a,uint32(l0)+12)
m.T0[bg].(func(*base.Module,int32,int32))(m,bf,l0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
ac=0
*_i32(a,uint32(l0)+uint32(_consts[100]))=ac
*_i32(a,uint32(l0)+uint32(_consts[101]))=ac
bi= *_i32(a,uint32(l0)+uint32(_consts[103]))
d=bi
goto c
I:a3=Fn25714(m,l0,-14,8871356)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
H:bp=Fn25714(m,l0,-21,9529835)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto b
G:bn=Fn25714(m,l0,-21,9529133)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto b
F:bl=Fn25714(m,l0,-21,9533681)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto b
E:bj=Fn25714(m,l0,-21,9533214)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto b
h:bt= *_i32(a,uint32(l0)+12)
m.T0[bt].(func(*base.Module,int32,int32))(m,ae,l0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[101]))=0
goto i
j:bv= *_i32(a,uint32(l0)+12)
m.T0[bv].(func(*base.Module,int32,int32))(m,af,l0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[102]))=0
goto k
l:ah=l0+79764
bx= *_i32(a,uint32(ag)+12)
by= *_i32(a,uint32(l0)+12)
m.T0[by].(func(*base.Module,int32,int32))(m,bx,l0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
i= *_i32(a,uint32(l0)+uint32(_consts[103]))
j= *_i32(a,uint32(i))
k= *_i32(a,uint32(i)+4)
if k!=0{goto J
}
bA= *_i32(a,uint32(i)+8)
*_i32(a,uint32(bA)+4)=j
K:if j!=0{goto L
}
bB= *_i32(a,uint32(i)+8)
*_i32(a,uint32(bB))=k
M:H=8
bC= *_i32(a,uint32(l0)+uint32(_consts[103]))
I= *_i32(a,uint32(bC)+28)
*_i32(a,uint32(b+H))=int32(uint32((I^base.I32_rotr(I,int32(16)))&-16711936)>>(uint(H)%32))^base.I32_rotr(I,H)
ai=l0+79768
N:bD=Fn25733(m,l0,94,ah,ai,1,b+8,4)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD<0{goto O
}
f:bH= *_i32(a,uint32(l0)+uint32(_consts[101]))
bI= *_i32(a,uint32(l0)+12)
m.T0[bI].(func(*base.Module,int32,int32))(m,bH,l0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[101]))=0
goto N
J: *_i32(a,uint32(k))=j
goto K
L: *_i32(a,uint32(j)+4)=k
goto M
P:bK= *_i32(a,uint32(l0)+uint32(_consts[103]))
bL= *_i32(a,uint32(l0)+12)
m.T0[bL].(func(*base.Module,int32,int32))(m,bK,l0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[103]))=0
goto m
O:bF=Fn25733(m,l0,95,ah,ai,1,b+8,4)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF<0{goto P
}
goto f
goto f
}
func Fn25762(m*base.Module,l0 int32)int32{a:=m.M
var b,d,aA,aB,O,P,Q,R,n,aC,aD,aE,aF,S,v,T int32
var aG,w,U,x,aH,aI,aJ,k,aK,aL,aM,V,c,W,X,Y int32
var o,y,Z,aN,aO,aP,z,aa,ab,ac,aQ,aR,aS,aT,ad,aU int32
var aV,p,q,aW,aX,ae,aY,aZ,a0,A,a1,af,a2,a3,a4,ag int32
var ah,a5,a6,a7,ai,aj,a8,a9,ba,bb,bc,bd,be,bf,l,bg int32
var bh,bi,ak,bj,bk,B,bl,al,am,an,C,bm,bn,ao,e,D int32
var ap,E,aq,r,bo,bp,bq,br,bs,bt,F,G,H,bu,j,g int32
var bv,bw,I,ar,J,bx,as,at,K,by,au,bz,f,bA,bB,bC int32
var L,av,bD,bE,bF,bG,bH,aw,ax,h,bI,ay,s,t,bJ,bK int32
var bL,bM,i,u,N int32
var az,bN,bO int64
_,_=aK,bn
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b)+76)
aA= *_i32(a,uint32(l0)+104)
switch aA-3{case 0:goto k
case 1:goto l
default:}
m:P= -37
Q=l0+44
R= *_i32(a,uint32(l0)+56)
n=Fn25599(m,b,Q+R,9-R)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if n== -37{i=P
goto b
}
if n<0{goto n
}
aF= *_i32(a,uint32(l0)+56)
S=aF+n
*_i32(a,uint32(l0)+56)=S
if S!=9{i=P
goto b
}
v= *_i32(a,uint32(Q))
T=8
*_i32(a,uint32(l0)+64)=int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(T)%32))^base.I32_rotr(v,T)
aG=int32(*_u8(a,uint32(l0)+48))
w= *_i32(a,uint32(l0+49))
U=8
x= *_i32(a,uint32(l0)+64)
if 262145<=uint32(x){goto o
}
if 4<uint32(x){goto g
}
bd=Fn25714(m,d,-6,8871379)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
return bd
p: *_i32(a,uint32(f)+20)=H
*_i32(a,uint32(f)+16)=e
*_i32(a,uint32(f)+12)=J
u=l0+16
*_i32(a,uint32(f))=0
*_i32(a,uint32(f)+8)=u
N= *_i32(a,uint32(u))
*_i32(a,uint32(u))=f
*_i32(a,uint32(f)+4)=N
if N!=0{goto q
}
*_i32(a,uint32(u)+4)=f
r:return g
b:return i
d:D= *_i32(a,uint32(l0)+64)
ap= *_i32(a,uint32(l0)+68)
if uint32(ap)<uint32(D){goto s
}
H=D
t: *_i32(a,uint32(l0)+60)=0
if 5<=uint32(H){goto u
}
av= -41
v:bD= *_i32(a,uint32(d)+12)
m.T0[bD].(func(*base.Module,int32,int32))(m,e,d)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
return av
h:if b==0{goto w
}
bl= *_i32(a,uint32(b)+56)
al=bl
x:am= *_i32(a,uint32(l0)+64)
if uint32(am)<=uint32(al){e=B
goto d
}
an=1
C=Fn25598(m,b,am<<(uint(an)%32),an)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=base.B2i32(C== -37)
if C== -37{goto y
}
ao=0
z: *_i32(a,uint32(l0)+104)=ao
if C== -37{i= -37
goto b
}
e=B
goto d
l: *_i32(a,uint32(l0)+104)=0
O= *_i32(a,uint32(l0)+60)
if O!=0{e=O
goto d
}
goto m
k: *_i32(a,uint32(l0)+104)=0
aB= *_i32(a,uint32(l0)+60)
B=aB
goto h
a:return 0
n:aD=Fn25714(m,d,n,9090011)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
return aD
g:bf= *_i32(a,uint32(d)+4)
l=m.T0[bf].(func(*base.Module,int32,int32)int32)(m,x,d)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if l==0{goto A
}
*_i32(a,uint32(l0)+68)=5
*_i32(a,uint32(l0)+60)=l
*_i32(a,uint32(l0)+56)=0
ak=l0+48
bj=int32(*_u8(a,uint32(ak)+4))
*_u8(a,uint32(l)+4)=uint8(bj)
bk= *_i32(a,uint32(ak))
*_i32(a,uint32(l))=bk
B=l
goto h
o:aH= *_i32(a,uint32(l0)+124)
if aH==0{goto i
}
aI= *_i32(a,uint32(l0)+132)
if aI!=int32(uint32((w^base.I32_rotr(w,int32(16)))&-16711936)>>(uint(U)%32))^base.I32_rotr(w,U){goto i
}
if aG&255==104{goto g
}
i:if b==0{goto e
}
aJ=m.G0
k=aJ-16
m.G0=k
*_i64(a,uint32(k)+8)=0
az=1000000000
aK=Fn37745(m,0,az,k+8)
a=m.M
bN= *_i64(a,uint32(k)+8)
bO=base.I64_div_u_s(bN,az)
m.G0=k+16
B:aL= *_i32(a,uint32(b)+480)
if aL==0{goto C
}
D:a0= *_i32(a,uint32(b)+72)
A= *_i32(a,uint32(b)+488)
*_i32(a,uint32(b)+72)=a0-A
a1= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=a1-A
af= *_i32(a,uint32(b)+484)
if af!=0{goto E
}
ag=A
F: *_i32(a,uint32(b)+480)=0
ah=ag
G:ai=ah
H:if ai== -37{goto I
}
e: *_i32(a,uint32(l0)+56)=0
bb=Fn25714(m,d,-25,8959374)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
return bb
J: *_i32(a,uint32(b)+480)=0
a5= *_i32(a,uint32(b)+76)
a6=Fn25714(m,a5,-14,8824813)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
ai=a6
goto H
C:aM= *_i32(a,uint32(b)+76)
V= *_i32(a,uint32(aM+324)+4)
*_i64(a,uint32(b)+484)=0
if V!=0{goto K
}
L: *_i32(a,uint32(b)+480)=2
goto D
K:c=V
M:W= *_i32(a,uint32(c))
X= *_i32(a,uint32(c)+16)
if X==0{goto c
}
if uint32(X)<5{goto c
}
Y= *_i32(a,uint32(c)+12)
o=int32(*_u8(a,uint32(Y)))
if o&-2!=94{goto c
}
y= *_i32(a,uint32(Y+1))
Z=8
aN= *_i32(a,uint32(b)+28)
if int32(uint32((y^base.I32_rotr(y,int32(16)))&-16711936)>>(uint(Z)%32))^base.I32_rotr(y,Z)!=aN{goto c
}
if o!=94{goto N
}
ab=0
O:if o==95{goto P
}
if o!=94{goto c
}
Q:ac= *_i32(a,uint32(c)+16)
aQ= *_i32(a,uint32(b)+484)
*_i32(a,uint32(b)+484)=ac+aQ-13
aR= *_i32(a,uint32(b)+488)
aS= *_i32(a,uint32(c)+20)
*_i32(a,uint32(b)+488)=aR+(ac-aS)
aT= *_i32(a,uint32(c)+12)
ad= *_i32(a,uint32(b)+76)
aU= *_i32(a,uint32(ad)+12)
m.T0[aU].(func(*base.Module,int32,int32))(m,aT,ad)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
p= *_i32(a,uint32(c))
q= *_i32(a,uint32(c)+4)
if q!=0{goto R
}
aW= *_i32(a,uint32(c)+8)
*_i32(a,uint32(aW)+4)=p
S:if p!=0{goto T
}
aX= *_i32(a,uint32(c)+8)
*_i32(a,uint32(aX))=q
U:ae= *_i32(a,uint32(b)+76)
aY= *_i32(a,uint32(ae)+12)
m.T0[aY].(func(*base.Module,int32,int32))(m,c,ae)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
c:if W!=0{c=W
goto M
}
goto L
N:aO= *_i32(a,uint32(c)+16)
if uint32(aO)<9{goto J
}
aP= *_i32(a,uint32(c)+12)
z= *_i32(a,uint32(aP+5))
aa=8
ab=int32(uint32((z^base.I32_rotr(z,int32(16)))&-16711936)>>(uint(aa)%32))^base.I32_rotr(z,aa)
goto O
P:if ab==0{goto Q
}
goto c
R: *_i32(a,uint32(q))=p
goto S
T: *_i32(a,uint32(p)+4)=q
goto U
E:a2=Fn25598(m,b,af,1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2== -37{ah= -37
goto G
}
a4= *_i32(a,uint32(b)+488)
ag=a4
goto F
I:aj= *_i32(a,uint32(b)+76)
a8= *_i32(a,uint32(aj)+96)
if a8==0{goto e
}
a9=Fn25744(m,aj,bO)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{goto B
}
goto e
A:bh=Fn25714(m,d,-6,8514420)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
return bh
w:al=0
goto x
y:ao=3
goto z
s:E=ap
aq=D
V:r=Fn25599(m,b,E+e,aq-E)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if r== -37{goto W
}
if r<0{goto X
}
bt= *_i32(a,uint32(l0)+68)
F=bt+r
*_i32(a,uint32(l0)+68)=F
G= *_i32(a,uint32(l0)+64)
if uint32(F)<uint32(G){E=F
aq=G
goto V
}
H=G
goto t
W: *_i32(a,uint32(l0)+104)=4
return-37
X:bp= *_i32(a,uint32(d)+12)
m.T0[bp].(func(*base.Module,int32,int32))(m,e,d)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(l0)+60)=0
br=Fn25714(m,d,r,8514390)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
return br
Y:bF= *_i32(a,uint32(j)+12)
m.T0[bF].(func(*base.Module,int32,int32))(m,e,j)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(l0))
aw= *_i32(a,uint32(bH)+76)
ax= *_i32(a,uint32(as)+4)
if ax==0{i=g
goto b
}
h=ax
Z:bI= *_i32(a,uint32(h)+12)
if J!=bI{goto aa
}
s= *_i32(a,uint32(h))
t= *_i32(a,uint32(h)+4)
if t!=0{goto ab
}
bJ= *_i32(a,uint32(h)+8)
*_i32(a,uint32(bJ)+4)=s
ac:if s!=0{goto ad
}
bK= *_i32(a,uint32(h)+8)
*_i32(a,uint32(bK))=t
ae:bL= *_i32(a,uint32(aw)+12)
m.T0[bL].(func(*base.Module,int32,int32))(m,h,aw)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
i=g
goto b
u:bu= *_i32(a,uint32(l0))
j= *_i32(a,uint32(bu)+76)
g=int32(*_u8(a,uint32(e)))
if uint32(g-1)<20{goto f
}
if uint32(g-101)<5{goto f
}
if uint32(g-200)<2{goto f
}
*_i32(a,uint32(l0)+40)=0
bv=Fn25714(m,j,-31,9010100)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
L=bv
af:if L==0{i=g
goto b
}
av=L
goto v
f:I= *_i32(a,uint32(e+1))
ar=8
J=int32(uint32((I^base.I32_rotr(I,int32(16)))&-16711936)>>(uint(ar)%32))^base.I32_rotr(I,ar)
bx=int32(*_u8(a,uint32(e)))
switch bx-101{case 0,2:goto ag
default:}
j:bz= *_i32(a,uint32(j)+4)
f=m.T0[bz].(func(*base.Module,int32,int32)int32)(m,24,j)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if f!=0{goto p
}
bB=Fn25714(m,j,-6,8514345)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
L=bB
goto af
ag:as=l0+24
at= *_i32(a,uint32(as)+4)
if at==0{goto j
}
K=at
ah:by= *_i32(a,uint32(K)+12)
if by==J{goto Y
}
au= *_i32(a,uint32(K))
if au!=0{K=au
goto ah
}
goto j
aa:ay= *_i32(a,uint32(h))
if ay!=0{h=ay
goto Z
}
i=g
goto b
ab: *_i32(a,uint32(t))=s
goto ac
ad: *_i32(a,uint32(s)+4)=t
goto ae
q: *_i32(a,uint32(N))=f
goto r
}
func Fn29843(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var a4,a5,a6,q,r,D,E,a7,F,a8,aa,G,a9,ba,bb,bc int32
var bd,h,s,be,ab,i,bf,ac,bg,H,ad,I,t,J,f,u int32
var bh,K,bi,ae,L,bj,bk,bl,bm,bn,j,v,af,ag,k,bo int32
var ah,bp,l,ai,N,aj,ak,bq,O,P,br,al,Q,bs,bt,bu int32
var bv,bw,n,w,am,an,o,bx,ao,by,ap,aq,bz,bA,x,ar int32
var as,R,bB,S,bC,bD,bE,bF,bG,y,g,at,au,av,z,aw int32
var bH,bI,bJ,T int32
var bK,ax,b,ay,az,aA,aB,aC,U,bL,bM,bN,A,V,aD,aE int64
var W,aF,c,aG,aH,aI,aJ,aK,X,aL,bO,bP,bQ,bR,p,aM int64
var aN,B,aO,d,aP,aQ,aR,aS,aT,Y,aU,bS,bT,bU,bV,C int64
var aV,bW,aW,e,aX,aY,aZ,a0,a1,Z,bX,bY,bZ,a2,a3 int64
if l4<=15{goto j
}
k:T=16
a:return T
j:a4= *_i32(a,uint32(l1+l4<<2))
a5= *_i32(a,uint32(l0)+12)
a6= *_i32(a,uint32(l0)+8)
q=a5
r=l4
D=a6
E=a4+l2*11
l:a7=int32(*_u8(a,uint32(E)))
if 0<=q{h=q
goto b
}
F= *_i32(a,uint32(l0)+16)
a8= *_i32(a,uint32(l0)+24)
if uint32(F)<uint32(a8){goto m
}
G= *_i32(a,uint32(l0)+16)
a9= *_i32(a,uint32(l0)+20)
if uint32(G)<uint32(a9){goto n
}
bb= *_i32(a,uint32(l0)+28)
if bb==0{goto o
}
*_i32(a,uint32(l0)+12)=0
c:bd= *_i32(a,uint32(l0)+12)
h=bd
b:s=int32(uint32(a7*D)>>8)
A= *_i64(a,uint32(l0))
V=base.I64_extend_i32_u(h)
be=base.B2i32(uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(V)%64))))<=uint32(s))
if be==0{goto p
}
i=s
aE=A
q:if uint32(i)<=126{goto r
}
H=i
ad=h
s: *_i32(a,uint32(l0)+8)=H
if uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(V)%64))))<=uint32(s){T=r
goto a
}
I=H
t=ad
W=aE
J=l1+4+r<<2
f=r
u=E
t:bh=int32(*_u8(a,uint32(u)+1))
if 0<=t{j=t
p=W
goto d
}
K= *_i32(a,uint32(l0)+16)
bi= *_i32(a,uint32(l0)+24)
if uint32(K)<uint32(bi){goto u
}
L= *_i32(a,uint32(l0)+16)
bj= *_i32(a,uint32(l0)+20)
if uint32(L)<uint32(bj){goto v
}
bl= *_i32(a,uint32(l0)+28)
if bl==0{goto w
}
*_i32(a,uint32(l0)+12)=0
e:bR= *_i64(a,uint32(l0))
bn= *_i32(a,uint32(l0)+12)
j=bn
p=bR
d:v=int32(uint32(I*bh)>>8)
aM=base.I64_extend_i32_u(j)
af=base.I32_wrap_i64(int64(uint64(p)>>(uint(aM)%64)))
if uint32(af)<=uint32(v){goto x
}
ag=v+1
aN=p-base.I64_extend_i32_u(ag)<<(uint(aM)%64)
*_i64(a,uint32(l0))=aN
B=aN
k=I-ag
y:if uint32(k)<=126{goto z
}
l=k
ai=j
A: *_i32(a,uint32(l0)+8)=l
N= *_i32(a,uint32(J))
if uint32(af)<=uint32(v){goto B
}
bq=int32(*_u8(a,uint32(u)+2))
O= *_i32(a,uint32(l0)+12)
if 0<=O{C=B
n=O
goto f
}
P= *_i32(a,uint32(l0)+16)
br= *_i32(a,uint32(l0)+24)
if uint32(P)<uint32(br){goto C
}
Q= *_i32(a,uint32(l0)+16)
bs= *_i32(a,uint32(l0)+20)
if uint32(Q)<uint32(bs){goto D
}
bu= *_i32(a,uint32(l0)+28)
if bu==0{goto E
}
*_i32(a,uint32(l0)+12)=0
g:bV= *_i64(a,uint32(l0))
bw= *_i32(a,uint32(l0)+12)
C=bV
n=bw
f:w=int32(uint32(l*bq)>>8)
aV=base.I64_extend_i32_u(n)
am=base.I32_wrap_i64(int64(uint64(C)>>(uint(aV)%64)))
if uint32(w)<uint32(am){goto F
}
o=w
G:if uint32(o)<=126{goto H
}
ap=n
aq=o
I: *_i32(a,uint32(l0)+8)=aq
if uint32(am)<=uint32(w){goto J
}
bz=Fn29847(m,l0,u)
a=m.M
bA= *_i32(a,uint32(l0)+12)
x=bA
ar=bz
as=N+22
K:if 0<=x{y=x
goto h
}
R= *_i32(a,uint32(l0)+16)
bB= *_i32(a,uint32(l0)+24)
if uint32(R)<uint32(bB){goto L
}
S= *_i32(a,uint32(l0)+16)
bC= *_i32(a,uint32(l0)+20)
if uint32(S)<uint32(bC){goto M
}
bE= *_i32(a,uint32(l0)+28)
if bE==0{goto N
}
*_i32(a,uint32(l0)+12)=0
i:bG= *_i32(a,uint32(l0)+12)
y=bG
h:g=1
at=y-g
*_i32(a,uint32(l0)+12)=at
au= *_i32(a,uint32(l0)+8)
av=int32(uint32(au)>>(uint(g)%32))
a2= *_i64(a,uint32(l0))
a3=base.I64_extend_i32_u(y)
z=(av-base.I32_wrap_i64(int64(uint64(a2)>>(uint(a3)%64))))>>31
aw=z+au|g
*_i32(a,uint32(l0)+8)=aw
*_i64(a,uint32(l0))=a2-base.I64_extend_i32_u(z&(av+g))<<(uint(a3)%64)
bH=int32(*_u8(a,uint32(f)+uint32(_consts[108])))
bI= *_i32(a,uint32(l3+base.B2i32(0<f)<<2))
bJ=bI*(z^ar-z)
*_u16(a,uint32(l5+bH<<(uint(g)%32)))=uint16(bJ)
if f<15{q=at
r=f+g
D=aw
E=as
goto l
}
goto k
m: *_i32(a,uint32(l0)+16)=F+7
aa=q+56
*_i32(a,uint32(l0)+12)=aa
bK= *_i64(a,uint32(l0))
ax=56
b= *_i64(a,uint32(F))
ay=65280
az=40
aA=16711680
aB=24
aC=4278190080
U=8
*_i64(a,uint32(l0))=bK<<(uint(ax)%64)|int64(uint64(b<<(uint(ax)%64)|b&ay<<(uint(az)%64)|(b&aA<<(uint(aB)%64)|b&aC<<(uint(U)%64))|(int64(uint64(b)>>(uint(az)%64))&ay|(int64(uint64(b)>>(uint(U)%64))&aC|int64(uint64(b)>>(uint(aB)%64))&aA)))>>(uint(U)%64))
h=aa
goto b
n: *_i32(a,uint32(l0)+16)=G+1
ba= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=ba+8
bL=int64(*_u8(a,uint32(G)))
bM= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=bL|bM<<8
goto c
o: *_i32(a,uint32(l0)+28)=1
bN= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=bN<<8
bc= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=bc+8
goto c
p:ab=s+1
aD=A-base.I64_extend_i32_u(ab)<<(uint(V)%64)
*_i64(a,uint32(l0))=aD
i=D-ab
aE=aD
goto q
r:bf=int32(*_u8(a,uint32(i)+uint32(_consts[109])))
ac=h-bf
*_i32(a,uint32(l0)+12)=ac
bg=int32(*_u8(a,uint32(i)+uint32(_consts[110])))
H=bg
ad=ac
goto s
u: *_i32(a,uint32(l0)+16)=K+7
ae=t+56
*_i32(a,uint32(l0)+12)=ae
aF=56
c= *_i64(a,uint32(K))
aG=65280
aH=40
aI=16711680
aJ=24
aK=4278190080
X=8
aL=W<<(uint(aF)%64)|int64(uint64(c<<(uint(aF)%64)|c&aG<<(uint(aH)%64)|(c&aI<<(uint(aJ)%64)|c&aK<<(uint(X)%64))|(int64(uint64(c)>>(uint(aH)%64))&aG|(int64(uint64(c)>>(uint(X)%64))&aK|int64(uint64(c)>>(uint(aJ)%64))&aI)))>>(uint(X)%64))
*_i64(a,uint32(l0))=aL
j=ae
p=aL
goto d
v: *_i32(a,uint32(l0)+16)=L+1
bk= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=bk+8
bO=int64(*_u8(a,uint32(L)))
bP= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=bO|bP<<8
goto e
w: *_i32(a,uint32(l0)+28)=1
bQ= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=bQ<<8
bm= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=bm+8
goto e
x:B=p
k=v
goto y
z:bo=int32(*_u8(a,uint32(k)+uint32(_consts[109])))
ah=j-bo
*_i32(a,uint32(l0)+12)=ah
bp=int32(*_u8(a,uint32(k)+uint32(_consts[110])))
l=bp
ai=ah
goto A
B:aj=16
ak=f+1
if ak!=aj{I=l
t=ai
W=B
J=J+4
f=ak
u=N
goto t
}
T=aj
goto a
C: *_i32(a,uint32(l0)+16)=P+7
al=O+56
*_i32(a,uint32(l0)+12)=al
aO=56
d= *_i64(a,uint32(P))
aP=65280
aQ=40
aR=16711680
aS=24
aT=4278190080
Y=8
aU=B<<(uint(aO)%64)|int64(uint64(d<<(uint(aO)%64)|d&aP<<(uint(aQ)%64)|(d&aR<<(uint(aS)%64)|d&aT<<(uint(Y)%64))|(int64(uint64(d)>>(uint(aQ)%64))&aP|(int64(uint64(d)>>(uint(Y)%64))&aT|int64(uint64(d)>>(uint(aS)%64))&aR)))>>(uint(Y)%64))
*_i64(a,uint32(l0))=aU
C=aU
n=al
goto f
D: *_i32(a,uint32(l0)+16)=Q+1
bt= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=bt+8
bS=int64(*_u8(a,uint32(Q)))
bT= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=bS|bT<<8
goto g
E: *_i32(a,uint32(l0)+28)=1
bU= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=bU<<8
bv= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=bv+8
goto g
F:an=w+1
*_i64(a,uint32(l0))=C-base.I64_extend_i32_u(an)<<(uint(aV)%64)
o=l-an
goto G
H:bx=int32(*_u8(a,uint32(o)+uint32(_consts[109])))
ao=n-bx
*_i32(a,uint32(l0)+12)=ao
by=int32(*_u8(a,uint32(o)+uint32(_consts[110])))
ap=ao
aq=by
goto I
J:x=ap
ar=1
as=N+11
goto K
L: *_i32(a,uint32(l0)+16)=R+7
bW= *_i64(a,uint32(l0))
aW=56
e= *_i64(a,uint32(R))
aX=65280
aY=40
aZ=16711680
a0=24
a1=4278190080
Z=8
*_i64(a,uint32(l0))=bW<<(uint(aW)%64)|int64(uint64(e<<(uint(aW)%64)|e&aX<<(uint(aY)%64)|(e&aZ<<(uint(a0)%64)|e&a1<<(uint(Z)%64))|(int64(uint64(e)>>(uint(aY)%64))&aX|(int64(uint64(e)>>(uint(Z)%64))&a1|int64(uint64(e)>>(uint(a0)%64))&aZ)))>>(uint(Z)%64))
y=x+56
goto h
M: *_i32(a,uint32(l0)+16)=S+1
bD= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=bD+8
bX=int64(*_u8(a,uint32(S)))
bY= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=bX|bY<<8
goto i
N: *_i32(a,uint32(l0)+28)=1
bZ= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=bZ<<8
bF= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=bF+8
goto i
}
func Fn30603(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var L,ao,ap,aq,ar,N,O,s,as,t,b,at,u,bo,au,bp int32
var v,bq,br,d,P,w,bs,Q,h,bt,bu,av,bv,aw,bw,bx int32
var x,by,bz,R,bA,S,bB,bC,bD,ax,y,ay,z,T,U,V int32
var k,l,bE,c,bF,az,e,bG,bH,W,A,bI,n,bJ,aA,aB int32
var bK,bL,aC,aD,aE,aF,bM,aG,bN,aH,aI,X,aJ,aK,aL,Y int32
var aM,B,C,Z,aN,o,aO,aP,bO,bP,aa,ab,D,aQ,i,bQ int32
var E,aR,bR,ac,bS,bT,aS,aT,bU,ad,bV,aU,ae,aV,aW,aX int32
var F,aY,g,bW,aZ,bX,p,bY,bZ,f,b0,b1,G,b2,q,b3 int32
var a0,b4,b5,a1,a2,a3,a4,b6,a5,b7,a6,a7,a8,af,a9,ag int32
var ba,bb,H,bc,I,ah,r,bd,be,b8,b9,ai,aj,J,bf,j int32
var ca,K,bg,cb,ak,cc,cd,bh,bi,ce,al,cf,bj,bk,am,bl int32
var bm,an,cg,bn,ch int32
L=0
ao= *_i32(a,uint32(l0)+312)
if ao<=L{}else{ap= *_i32(a,uint32(l3))
aq=1
ar=int32(uint32(ao-aq)>>(uint(aq)%32))
N= *_i32(a,uint32(l1)+40)
O=N-2
if O==0{s=l2-4
as=ar+1
t=ap
for{b=4
at=s+b
u= *_i32(a,uint32(at))
bo=int32(*_i16(a,uint32(u)))
au= *_i32(a,uint32(s))
bp=int32(*_i16(a,uint32(au)))
v= *_i32(a,uint32(t))
bq=int32(*_i16(a,uint32(au)+2))
br=int32(*_i16(a,uint32(u)+2))
d=3
P=bq+br*d
w=2
bs=int32(uint32(P<<(uint(w)%32)+b)>>(uint(b)%32))
*_u16(a,uint32(v)+6)=uint16(bs)
Q=bp+bo*d
h=8
bt=int32(uint32(Q<<(uint(w)%32)+h)>>(uint(b)%32))
*_u16(a,uint32(v))=uint16(bt)
bu=int32(uint32(Q+P*d+h)>>(uint(b)%32))
*_u16(a,uint32(v)+4)=uint16(bu)
av=7
bv=int32(uint32(Q*d+P+av)>>(uint(b)%32))
*_u16(a,uint32(v)+2)=uint16(bv)
aw= *_i32(a,uint32(s+h))
bw=int32(*_i16(a,uint32(aw)+2))
bx=int32(*_i16(a,uint32(u)+2))
x= *_i32(a,uint32(t+b))
by=int32(*_i16(a,uint32(aw)))
bz=int32(*_i16(a,uint32(u)))
R=by+bz*d
bA=int32(uint32(R<<(uint(w)%32)+h)>>(uint(b)%32))
*_u16(a,uint32(x))=uint16(bA)
S=bw+bx*d
bB=int32(uint32(S<<(uint(w)%32)+b)>>(uint(b)%32))
*_u16(a,uint32(x)+6)=uint16(bB)
bC=int32(uint32(R*d+S+av)>>(uint(b)%32))
*_u16(a,uint32(x)+2)=uint16(bC)
bD=int32(uint32(R+S*d+h)>>(uint(b)%32))
*_u16(a,uint32(x)+4)=uint16(bD)
ax=as-1
if ax!=0{s=at
as=ax
t=t+h
continue
}
break
break
}
}else{y=N-3
ay=N&1
z=L
T=L
for{U=2
V=l2+z<<(uint(U)%32)
k=4
l= *_i32(a,uint32(V-k))
bE=int32(*_i16(a,uint32(l)+2))
c= *_i32(a,uint32(V))
bF=int32(*_i16(a,uint32(c)+2))
az=ap+T<<(uint(U)%32)
e= *_i32(a,uint32(az))
bG=int32(*_i16(a,uint32(l)))
bH=int32(*_i16(a,uint32(c)))
W=3
A=bG+bH*W
bI=int32(uint32(A<<(uint(U)%32)+8)>>(uint(k)%32))
*_u16(a,uint32(e))=uint16(bI)
n=bE+bF*W
bJ=int32(uint32(n+A*W+7)>>(uint(k)%32))
*_u16(a,uint32(e)+2)=uint16(bJ)
aA=e+k
aB=c+k
if ay==0{aI=l+4
X=n
aJ=A
aK=O
aL=e
Y=aA
aM=aB
}else{bK=int32(*_i16(a,uint32(l)+4))
bL=int32(*_i16(a,uint32(c)+4))
aC=3
aD=n*aC
aE=8
aF=4
bM=int32(uint32(A+aD+aE)>>(uint(aF)%32))
*_u16(a,uint32(e)+4)=uint16(bM)
aG=bK+bL*aC
bN=int32(uint32(aD+aG+7)>>(uint(aF)%32))
*_u16(a,uint32(e)+6)=uint16(bN)
aH=6
aI=l+aH
X=aG
aJ=n
aK=y
aL=aA
Y=e+aE
aM=c+aH
}
if y!=0{B=aM
C=aI
Z=X
aN=aJ
o=Y-8
aO=aK
aP=aL
for{bO=int32(*_i16(a,uint32(C)))
bP=int32(*_i16(a,uint32(B)))
aa=8
ab=o+aa
D=3
aQ=Z*D
i=4
bQ=int32(uint32(aN+aQ+aa)>>(uint(i)%32))
*_u16(a,uint32(ab))=uint16(bQ)
E=bO+bP*D
aR=7
bR=int32(uint32(aQ+E+aR)>>(uint(i)%32))
*_u16(a,uint32(aP)+6)=uint16(bR)
ac=2
bS=int32(*_i16(a,uint32(C+ac)))
bT=int32(*_i16(a,uint32(B+ac)))
aS=o+12
aT=E*D
bU=int32(uint32(Z+aT+aa)>>(uint(i)%32))
*_u16(a,uint32(aS))=uint16(bU)
ad=bS+bT*D
bV=int32(uint32(aT+ad+aR)>>(uint(i)%32))
*_u16(a,uint32(o+14))=uint16(bV)
aU=aO-ac
if aU!=0{B=B+i
C=C+i
Z=ad
aN=E
o=ab
aO=aU
aP=aS
continue
}
break
break
}
ae=ad
aV=E
aW=ab
aX=o+16
}else{ae=X
aV=n
aW=e
aX=Y
}
F=3
aY=8
g=4
bW=int32(uint32(aV+ae*F+aY)>>(uint(g)%32))
*_u16(a,uint32(aX))=uint16(bW)
aZ=2
bX=int32(uint32(ae<<(uint(aZ)%32)+g)>>(uint(g)%32))
*_u16(a,uint32(aW)+10)=uint16(bX)
p= *_i32(a,uint32(V+g))
bY=int32(*_i16(a,uint32(p)+2))
bZ=int32(*_i16(a,uint32(c)+2))
f= *_i32(a,uint32(az)+4)
b0=int32(*_i16(a,uint32(p)))
b1=int32(*_i16(a,uint32(c)))
G=b0+b1*F
b2=int32(uint32(G<<(uint(aZ)%32)+aY)>>(uint(g)%32))
*_u16(a,uint32(f))=uint16(b2)
q=bY+bZ*F
b3=int32(uint32(q+G*F+7)>>(uint(g)%32))
*_u16(a,uint32(f)+2)=uint16(b3)
a0=f+g
if ay==0{a7=aB
a8=G
af=q
a9=f
ag=a0
ba=O
bb=p+4
}else{b4=int32(*_i16(a,uint32(p)+4))
b5=int32(*_i16(a,uint32(c)+4))
a1=3
a2=q*a1
a3=8
a4=4
b6=int32(uint32(G+a2+a3)>>(uint(a4)%32))
*_u16(a,uint32(f)+4)=uint16(b6)
a5=b4+b5*a1
b7=int32(uint32(a2+a5+7)>>(uint(a4)%32))
*_u16(a,uint32(f)+6)=uint16(b7)
a6=6
a7=c+a6
a8=q
af=a5
a9=a0
ag=f+a3
ba=y
bb=p+a6
}
if y!=0{H=a7
bc=a8
I=bb
ah=af
r=ag-8
bd=a9
be=ba
for{b8=int32(*_i16(a,uint32(I)))
b9=int32(*_i16(a,uint32(H)))
ai=8
aj=r+ai
J=3
bf=ah*J
j=4
ca=int32(uint32(bc+bf+ai)>>(uint(j)%32))
*_u16(a,uint32(aj))=uint16(ca)
K=b8+b9*J
bg=7
cb=int32(uint32(bf+K+bg)>>(uint(j)%32))
*_u16(a,uint32(bd)+6)=uint16(cb)
ak=2
cc=int32(*_i16(a,uint32(I+ak)))
cd=int32(*_i16(a,uint32(H+ak)))
bh=r+12
bi=K*J
ce=int32(uint32(ah+bi+ai)>>(uint(j)%32))
*_u16(a,uint32(bh))=uint16(ce)
al=cc+cd*J
cf=int32(uint32(bi+al+bg)>>(uint(j)%32))
*_u16(a,uint32(r+14))=uint16(cf)
bj=be-ak
if bj!=0{H=H+j
bc=K
I=I+j
ah=al
r=aj
bd=bh
be=bj
continue
}
break
break
}
bk=K
am=al
bl=aj
bm=r+16
}else{bk=q
am=af
bl=f
bm=ag
}
an=4
cg=int32(uint32(bk+am*3+8)>>(uint(an)%32))
*_u16(a,uint32(bm))=uint16(cg)
bn=2
ch=int32(uint32(am<<(uint(bn)%32)+an)>>(uint(an)%32))
*_u16(a,uint32(bl)+10)=uint16(ch)
if z!=ar{z=z+1
T=T+bn
continue
}
break
break
}
}
}
return
}
func Fn30609(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var L,ao,ap,aq,ar,N,O,s,as,t,b,at,u,bo,au,bp int32
var v,bq,br,d,P,w,bs,Q,h,bt,bu,av,bv,aw,bw,bx int32
var x,by,bz,R,bA,S,bB,bC,bD,ax,y,ay,z,T,U,V int32
var k,l,bE,c,bF,az,e,bG,bH,W,A,bI,n,bJ,aA,aB int32
var bK,bL,aC,aD,aE,aF,bM,aG,bN,aH,aI,X,aJ,aK,aL,Y int32
var aM,B,C,Z,aN,o,aO,aP,bO,bP,aa,ab,D,aQ,i,bQ int32
var E,aR,bR,ac,bS,bT,aS,aT,bU,ad,bV,aU,ae,aV,aW,aX int32
var F,aY,g,bW,aZ,bX,p,bY,bZ,f,b0,b1,G,b2,q,b3 int32
var a0,b4,b5,a1,a2,a3,a4,b6,a5,b7,a6,a7,a8,af,a9,ag int32
var ba,bb,H,bc,I,ah,r,bd,be,b8,b9,ai,aj,J,bf,j int32
var ca,K,bg,cb,ak,cc,cd,bh,bi,ce,al,cf,bj,bk,am,bl int32
var bm,an,cg,bn,ch int32
L=0
ao= *_i32(a,uint32(l0)+312)
if ao<=L{}else{ap= *_i32(a,uint32(l3))
aq=1
ar=int32(uint32(ao-aq)>>(uint(aq)%32))
N= *_i32(a,uint32(l1)+40)
O=N-2
if O==0{s=l2-4
as=ar+1
t=ap
for{b=4
at=s+b
u= *_i32(a,uint32(at))
bo=int32(*_u16(a,uint32(u)))
au= *_i32(a,uint32(s))
bp=int32(*_u16(a,uint32(au)))
v= *_i32(a,uint32(t))
bq=int32(*_u16(a,uint32(au)+2))
br=int32(*_u16(a,uint32(u)+2))
d=3
P=bq+br*d
w=2
bs=int32(uint32(P<<(uint(w)%32)+b)>>(uint(b)%32))
*_u16(a,uint32(v)+6)=uint16(bs)
Q=bp+bo*d
h=8
bt=int32(uint32(Q<<(uint(w)%32)+h)>>(uint(b)%32))
*_u16(a,uint32(v))=uint16(bt)
bu=int32(uint32(Q+P*d+h)>>(uint(b)%32))
*_u16(a,uint32(v)+4)=uint16(bu)
av=7
bv=int32(uint32(Q*d+P+av)>>(uint(b)%32))
*_u16(a,uint32(v)+2)=uint16(bv)
aw= *_i32(a,uint32(s+h))
bw=int32(*_u16(a,uint32(aw)+2))
bx=int32(*_u16(a,uint32(u)+2))
x= *_i32(a,uint32(t+b))
by=int32(*_u16(a,uint32(aw)))
bz=int32(*_u16(a,uint32(u)))
R=by+bz*d
bA=int32(uint32(R<<(uint(w)%32)+h)>>(uint(b)%32))
*_u16(a,uint32(x))=uint16(bA)
S=bw+bx*d
bB=int32(uint32(S<<(uint(w)%32)+b)>>(uint(b)%32))
*_u16(a,uint32(x)+6)=uint16(bB)
bC=int32(uint32(R*d+S+av)>>(uint(b)%32))
*_u16(a,uint32(x)+2)=uint16(bC)
bD=int32(uint32(R+S*d+h)>>(uint(b)%32))
*_u16(a,uint32(x)+4)=uint16(bD)
ax=as-1
if ax!=0{s=at
as=ax
t=t+h
continue
}
break
break
}
}else{y=N-3
ay=N&1
z=L
T=L
for{U=2
V=l2+z<<(uint(U)%32)
k=4
l= *_i32(a,uint32(V-k))
bE=int32(*_u16(a,uint32(l)+2))
c= *_i32(a,uint32(V))
bF=int32(*_u16(a,uint32(c)+2))
az=ap+T<<(uint(U)%32)
e= *_i32(a,uint32(az))
bG=int32(*_u16(a,uint32(l)))
bH=int32(*_u16(a,uint32(c)))
W=3
A=bG+bH*W
bI=int32(uint32(A<<(uint(U)%32)+8)>>(uint(k)%32))
*_u16(a,uint32(e))=uint16(bI)
n=bE+bF*W
bJ=int32(uint32(n+A*W+7)>>(uint(k)%32))
*_u16(a,uint32(e)+2)=uint16(bJ)
aA=e+k
aB=c+k
if ay==0{aI=l+4
X=n
aJ=A
aK=O
aL=e
Y=aA
aM=aB
}else{bK=int32(*_u16(a,uint32(l)+4))
bL=int32(*_u16(a,uint32(c)+4))
aC=3
aD=n*aC
aE=8
aF=4
bM=int32(uint32(A+aD+aE)>>(uint(aF)%32))
*_u16(a,uint32(e)+4)=uint16(bM)
aG=bK+bL*aC
bN=int32(uint32(aD+aG+7)>>(uint(aF)%32))
*_u16(a,uint32(e)+6)=uint16(bN)
aH=6
aI=l+aH
X=aG
aJ=n
aK=y
aL=aA
Y=e+aE
aM=c+aH
}
if y!=0{B=aM
C=aI
Z=X
aN=aJ
o=Y-8
aO=aK
aP=aL
for{bO=int32(*_u16(a,uint32(C)))
bP=int32(*_u16(a,uint32(B)))
aa=8
ab=o+aa
D=3
aQ=Z*D
i=4
bQ=int32(uint32(aN+aQ+aa)>>(uint(i)%32))
*_u16(a,uint32(ab))=uint16(bQ)
E=bO+bP*D
aR=7
bR=int32(uint32(aQ+E+aR)>>(uint(i)%32))
*_u16(a,uint32(aP)+6)=uint16(bR)
ac=2
bS=int32(*_u16(a,uint32(C+ac)))
bT=int32(*_u16(a,uint32(B+ac)))
aS=o+12
aT=E*D
bU=int32(uint32(Z+aT+aa)>>(uint(i)%32))
*_u16(a,uint32(aS))=uint16(bU)
ad=bS+bT*D
bV=int32(uint32(aT+ad+aR)>>(uint(i)%32))
*_u16(a,uint32(o+14))=uint16(bV)
aU=aO-ac
if aU!=0{B=B+i
C=C+i
Z=ad
aN=E
o=ab
aO=aU
aP=aS
continue
}
break
break
}
ae=ad
aV=E
aW=ab
aX=o+16
}else{ae=X
aV=n
aW=e
aX=Y
}
F=3
aY=8
g=4
bW=int32(uint32(aV+ae*F+aY)>>(uint(g)%32))
*_u16(a,uint32(aX))=uint16(bW)
aZ=2
bX=int32(uint32(ae<<(uint(aZ)%32)+g)>>(uint(g)%32))
*_u16(a,uint32(aW)+10)=uint16(bX)
p= *_i32(a,uint32(V+g))
bY=int32(*_u16(a,uint32(p)+2))
bZ=int32(*_u16(a,uint32(c)+2))
f= *_i32(a,uint32(az)+4)
b0=int32(*_u16(a,uint32(p)))
b1=int32(*_u16(a,uint32(c)))
G=b0+b1*F
b2=int32(uint32(G<<(uint(aZ)%32)+aY)>>(uint(g)%32))
*_u16(a,uint32(f))=uint16(b2)
q=bY+bZ*F
b3=int32(uint32(q+G*F+7)>>(uint(g)%32))
*_u16(a,uint32(f)+2)=uint16(b3)
a0=f+g
if ay==0{a7=aB
a8=G
af=q
a9=f
ag=a0
ba=O
bb=p+4
}else{b4=int32(*_u16(a,uint32(p)+4))
b5=int32(*_u16(a,uint32(c)+4))
a1=3
a2=q*a1
a3=8
a4=4
b6=int32(uint32(G+a2+a3)>>(uint(a4)%32))
*_u16(a,uint32(f)+4)=uint16(b6)
a5=b4+b5*a1
b7=int32(uint32(a2+a5+7)>>(uint(a4)%32))
*_u16(a,uint32(f)+6)=uint16(b7)
a6=6
a7=c+a6
a8=q
af=a5
a9=a0
ag=f+a3
ba=y
bb=p+a6
}
if y!=0{H=a7
bc=a8
I=bb
ah=af
r=ag-8
bd=a9
be=ba
for{b8=int32(*_u16(a,uint32(I)))
b9=int32(*_u16(a,uint32(H)))
ai=8
aj=r+ai
J=3
bf=ah*J
j=4
ca=int32(uint32(bc+bf+ai)>>(uint(j)%32))
*_u16(a,uint32(aj))=uint16(ca)
K=b8+b9*J
bg=7
cb=int32(uint32(bf+K+bg)>>(uint(j)%32))
*_u16(a,uint32(bd)+6)=uint16(cb)
ak=2
cc=int32(*_u16(a,uint32(I+ak)))
cd=int32(*_u16(a,uint32(H+ak)))
bh=r+12
bi=K*J
ce=int32(uint32(ah+bi+ai)>>(uint(j)%32))
*_u16(a,uint32(bh))=uint16(ce)
al=cc+cd*J
cf=int32(uint32(bi+al+bg)>>(uint(j)%32))
*_u16(a,uint32(r+14))=uint16(cf)
bj=be-ak
if bj!=0{H=H+j
bc=K
I=I+j
ah=al
r=aj
bd=bh
be=bj
continue
}
break
break
}
bk=K
am=al
bl=aj
bm=r+16
}else{bk=q
am=af
bl=f
bm=ag
}
an=4
cg=int32(uint32(bk+am*3+8)>>(uint(an)%32))
*_u16(a,uint32(bm))=uint16(cg)
bn=2
ch=int32(uint32(am<<(uint(bn)%32)+an)>>(uint(an)%32))
*_u16(a,uint32(bl)+10)=uint16(ch)
if z!=ar{z=z+1
T=T+bn
continue
}
break
break
}
}
}
return
}
func Fn30888(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,bM,g,aA,n,aB,bN,bO,b,bP,aC,aD,bQ,bR,w,aE int32
var bS,T,U,aF,bT,bU,aG,aH,x,V,bV,aI,bW,bX,aJ,bY int32
var bZ,b0,aK,b1,aL,b2,aM,b3,b4,i,aN,aO,y,aP,b5,b6 int32
var W,o,aQ,d,p,j,aR,X,Y,Z,z,A,b7,aa,ab,aS int32
var ac,aT,aU,ad,B,C,b8,ae,af,aV,ag,aW,aX,q,aY,ah int32
var b9,ai,aZ,a0,r,a1,a2,D,E,F,ca,a3,cb,a4,cc,a5 int32
var cd,a6,a7,a8,aj,ak,a9,ce,ba,bb,s,cf,G,bc,al,c int32
var k,am,cg,bd,ch,be,ci,cj,ck,cl,an,t,e,bf,u,l int32
var ao,ap,aq,H,I,cm,ar,as,bg,at,bh,bi,au,J,K,cn int32
var av,aw,bj,ax,bk,bl,v,bm,ay,bn,bo,L,co,bp,cp,cq int32
var cr,N,O,cs,bq,az,br,ct,h int32
var bs,P,bt,bu,bv,bw,cu,bx,Q,by,bz,bA,bB,cv,bC,R int64
var bD,bE,bF,bG,cw,bH,S,bI,bJ,bK,bL,cx int64
_,_,_,_=b7,b8,cm,cn
f=0
bM=m.G0
g=bM-16
m.G0=g
aA= *_i32(a,uint32(l0)+784)
if aA==f{h=f
goto a
}
n= *_i32(a,uint32(aA)+8)
if n==0{h=f
goto a
}
aB=65535
if base.B2i32(l2==aB)&base.B2i32(l3==aB)!=0{h=f
goto a
}
bN= *_i32(a,uint32(l1))
if uint32(bN)<=uint32(l2){h=f
goto a
}
bO= *_i32(a,uint32(l1)+4)
b=bO+l2*20
bP= *_i32(a,uint32(b))
if uint32(bP)<=uint32(l3){h=f
goto a
}
aC= *_i32(a,uint32(b)+4)
if aC==0{h=f
goto a
}
aD=int32(*_u8(a,uint32(b)+18))
bQ=int32(*_u16(a,uint32(b)+16))
bR= *_i32(a,uint32(b)+12)
w= *_i32(a,uint32(l1)+20)
if w!=0{goto k
}
x= *_i32(a,uint32(l0)+100)
V=0
*_i32(a,uint32(g)+12)=V
bV= *_i32(a,uint32(l1)+12)
aI=Fn30786(m,x,4,V,bV,V,g+12)
a=m.M
bW=m.ExcPending
if bW!=0{goto b
}
*_i32(a,uint32(l1)+20)=aI
bX= *_i32(a,uint32(g)+12)
if bX==0{goto l
}
aL=aI
m:Fn30730(m,x,aL)
a=m.M
b2=m.ExcPending
if b2!=0{goto b
}
aM=0
*_i32(a,uint32(l1)+20)=aM
b3= *_i32(a,uint32(l1)+24)
Fn30730(m,x,b3)
a=m.M
b4=m.ExcPending
if b4!=0{goto b
}
*_i32(a,uint32(l1)+24)=0
s=aM
c:cf= *_i32(a,uint32(b)+4)
if cf!=0{G=s
goto d
}
h=0
a:m.G0=g+16
return h
d:if aD!=0{goto n
}
bc=1
o:al=0
c=bR+(aC+bQ)<<(uint(base.B2i32(aD!=al))%32)*l3
k=al
am=al
p:cg= *_i32(a,uint32(b)+8)
bd= *_i32(a,uint32(cg+k<<2))
if G!=0{goto q
}
be=int32(*_u16(a,uint32(l1)+8))
if be==0{goto r
}
ci= *_i32(a,uint32(l0)+784)
cj= *_i32(a,uint32(ci)+8)
ck= *_i32(a,uint32(l1)+16)
cl= *_i32(a,uint32(ck+bd<<2))
an=cj
t=cl
e=65536
bf=be
s:u= *_i32(a,uint32(t+4))
l= *_i32(a,uint32(an))
if u==l{v=e
goto e
}
if u==0{v=e
goto e
}
ao= *_i32(a,uint32(t))
if l<=ao{goto f
}
ap= *_i32(a,uint32(t+8))
if ap<=l{goto f
}
if l<u{goto t
}
au=ap-l
J=ap-u
K=0
bH=base.I64_extend_i32_s(J)
cn=base.B2i32(J<K)
if J<K{goto u
}
S=bH
v:if S==0{goto w
}
bI=base.I64_extend_i32_s(au)
if au<0{goto x
}
bJ=bI
y:bK=base.I64_extend_i32_s(e)
if e<0{goto z
}
bL=bK
A:cx=base.I64_div_u_s(bJ*bL+int64(uint64(S)>>1),S)
av=base.I32_wrap_i64(cx)
B:aw=0
bj=e>>31|1
if au<aw{goto C
}
ax=bj
D:if J<K{goto E
}
bk=ax
F:if bk<0{goto G
}
bl=av
H:v=bl
e:bm=bf-1
if bm!=0{an=an+4
t=t+12
e=v
bf=bm
goto s
}
ay=v
I:if ay==0{goto f
}
bn=ay
J:bo=int32(*_u16(a,uint32(b)+16))
L=int32(*_u8(a,uint32(c)))
co=int32(*_u8(a,uint32(b)+18))
if co!=0{goto K
}
if uint32(k)<uint32(bo){goto L
}
N=base.I32_extend8_s(L)
O=c+1
g:bq=O
az=N*bn+am
M:br=k+1
ct= *_i32(a,uint32(b)+4)
if uint32(br)<uint32(ct){c=bq
k=br
am=az
goto p
}
h=(az+32768)>>16
goto a
i:if i==0{goto N
}
aN= *_i32(a,uint32(l1)+12)
if aN!=0{goto O
}
P:r=int32(*_u16(a,uint32(l1)+8))
if r==0{s=i
goto c
}
a1=r&3
a2= *_i32(a,uint32(l1)+24)
if 4<=uint32(r){goto Q
}
a7=0
R:a8=a7<<2
aj=a8+a2
ak=n+a8
a9=a1
S:ce= *_i32(a,uint32(ak))
*_i32(a,uint32(aj))=ce
ba=4
bb=a9-1
if bb!=0{aj=aj+ba
ak=ak+ba
a9=bb
goto S
}
s=i
goto c
k:aE=int32(*_u16(a,uint32(l1)+8))
if aE==0{G=w
goto d
}
bS= *_i32(a,uint32(l1)+24)
T=n
U=bS
aF=aE
T:bT= *_i32(a,uint32(U))
bU= *_i32(a,uint32(T))
if bT!=bU{*_i32(a,uint32(g)+12)=0
i=w
goto i
}
aG=4
aH=aF-1
if aH!=0{T=T+aG
U=U+aG
aF=aH
goto T
}
G=w
goto d
b:return 0
l:aJ=0
bY=int32(*_u16(a,uint32(l1)+8))
bZ=Fn30786(m,x,4,aJ,bY,aJ,g+12)
a=m.M
b0=m.ExcPending
if b0!=0{goto b
}
*_i32(a,uint32(l1)+24)=bZ
aK= *_i32(a,uint32(l1)+20)
b1= *_i32(a,uint32(g)+12)
if b1==0{i=aK
goto i
}
aL=aK
goto m
N:s=0
goto c
O:aO=aN
y=f
U:aP=int32(*_u16(a,uint32(l1)+8))
if aP==0{goto V
}
b5= *_i32(a,uint32(l1)+16)
b6= *_i32(a,uint32(b5+y<<2))
W=n
o=b6
aQ=aP
d=65536
W:p= *_i32(a,uint32(o+4))
j= *_i32(a,uint32(W))
if p==j{q=d
goto h
}
if p==0{q=d
goto h
}
aR=0
X= *_i32(a,uint32(o))
if j<=X{ah=aR
goto j
}
Y= *_i32(a,uint32(o+8))
if Y<=j{ah=aR
goto j
}
if j<p{goto X
}
ad=Y-j
B=Y-p
C=0
bx=base.I64_extend_i32_s(B)
b8=base.B2i32(B<C)
if B<C{goto Y
}
Q=bx
Z:if Q==0{goto aa
}
by=base.I64_extend_i32_s(ad)
if ad<0{goto ab
}
bz=by
ac:bA=base.I64_extend_i32_s(d)
if d<0{goto ad
}
bB=bA
ae:cv=base.I64_div_u_s(bz*bB+int64(uint64(Q)>>1),Q)
ae=base.I32_wrap_i64(cv)
af:af=0
aV=d>>31|1
if ad<af{goto ag
}
ag=aV
ah:if B<C{goto ai
}
aW=ag
aj:if aW<0{goto ak
}
aX=ae
al:q=aX
h:aY=aQ-1
if aY!=0{W=W+4
o=o+12
aQ=aY
d=q
goto W
}
ah=q
j:b9= *_i32(a,uint32(l1)+12)
ai=b9
aZ=ah
am: *_i32(a,uint32(i+y<<2))=aZ
a0=y+1
if uint32(a0)<uint32(ai){aO=ai
y=a0
goto U
}
goto P
V:ai=aO
aZ=65536
goto am
X:Z=j-X
z=p-X
A=0
bs=base.I64_extend_i32_s(z)
b7=base.B2i32(z<A)
if z<A{goto an
}
P=bs
ao:if P==0{goto ap
}
bt=base.I64_extend_i32_s(Z)
if Z<0{goto aq
}
bu=bt
ar:bv=base.I64_extend_i32_s(d)
if d<0{goto as
}
bw=bv
at:cu=base.I64_div_u_s(bu*bw+int64(uint64(P)>>1),P)
aa=base.I32_wrap_i64(cu)
au:ab=0
aS=d>>31|1
if Z<ab{goto av
}
ac=aS
aw:if z<A{goto ax
}
aT=ac
ay:if aT<0{goto az
}
aU=aa
aA:q=aU
goto h
an:P=0-bs
goto ao
ap:aa=2147483647
goto au
aq:bu=0-bt
goto ar
as:bw=0-bv
goto at
av:ac=ab-aS
goto aw
ax:aT=ab-ac
goto ay
az:aU=A-aa
goto aA
Y:Q=0-bx
goto Z
aa:ae=2147483647
goto af
ab:bz=0-by
goto ac
ad:bB=0-bA
goto ae
ag:ag=af-aV
goto ah
ai:aW=af-ag
goto aj
ak:aX=C-ae
goto al
Q:D=0
aB:E=D+a2
F=D+n
ca= *_i32(a,uint32(F))
*_i32(a,uint32(E))=ca
a3=4
cb= *_i32(a,uint32(F+a3))
*_i32(a,uint32(E+a3))=cb
a4=8
cc= *_i32(a,uint32(F+a4))
*_i32(a,uint32(E+a4))=cc
a5=12
cd= *_i32(a,uint32(F+a5))
*_i32(a,uint32(E+a5))=cd
a6=D+16
if r<<2&262128!=a6{D=a6
goto aB
}
if a1==0{s=i
goto c
}
a7=r&65532
goto R
n:bc=2
goto o
f:cs=int32(*_u16(a,uint32(b)+16))
bq=int32(int64(c)+int64(bc<<(uint(base.B2i32(uint32(k)<uint32(cs)))%32)))
az=am
goto M
q:ch= *_i32(a,uint32(G+bd<<2))
ay=ch
goto I
r:bn=65536
goto J
t:aq=l-ao
H=u-ao
I=0
bC=base.I64_extend_i32_s(H)
cm=base.B2i32(H<I)
if H<I{goto aC
}
R=bC
aD:if R==0{goto aE
}
bD=base.I64_extend_i32_s(aq)
if aq<0{goto aF
}
bE=bD
aG:bF=base.I64_extend_i32_s(e)
if e<0{goto aH
}
bG=bF
aI:cw=base.I64_div_u_s(bE*bG+int64(uint64(R)>>1),R)
ar=base.I32_wrap_i64(cw)
aJ:as=0
bg=e>>31|1
if aq<as{goto aK
}
at=bg
aL:if H<I{goto aM
}
bh=at
aN:if bh<0{goto aO
}
bi=ar
aP:v=bi
goto e
aC:R=0-bC
goto aD
aE:ar=2147483647
goto aJ
aF:bE=0-bD
goto aG
aH:bG=0-bF
goto aI
aK:at=as-bg
goto aL
aM:bh=as-at
goto aN
aO:bi=I-ar
goto aP
u:S=0-bH
goto v
w:av=2147483647
goto B
x:bJ=0-bI
goto y
z:bL=0-bK
goto A
C:ax=aw-bj
goto D
E:bk=aw-ax
goto F
G:bl=K-av
goto H
K:bp=int32(*_u8(a,uint32(c)+1))
if!(uint32(k)<uint32(bo)){N=base.I32_extend16_s(L<<8|bp)
O=c+2
goto g
}
cp=int32(*_u8(a,uint32(c)+3))
cq=int32(*_u8(a,uint32(c)+2))
N=cp|(bp<<16|L<<24|cq<<8)
O=c+4
goto g
L:cr=int32(*_u8(a,uint32(c)+1))
N=base.I32_extend16_s(cr|L<<8)
O=c+2
goto g
}
func Fn31151(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,as,at,au,v,w,c,av,aw,i,I,J,ax,x,ay,az int32
var y,K,aA,aB,aC,aD,aE,j,L,n,aF,N,aG,aH,aI,aJ int32
var aK,z,k,aL,o,aM,aN,aO,O,aP,p,aQ,aR,aS,P,aT int32
var l,aU,aV,Q,aW,aX,aY,R,e,d,f,g,S,T,aZ,a0 int32
var a1,a2,a3,U,a4,q,V,a5,W,X,A,Y,a6,Z,a7,B int32
var a8,a9,ba,bb,bc,bd,aa,ab,ac,C,D,be,bf,bg,bh,ad int32
var bi,bj,bk,ae,af,bl,ag,bm,bn,bo,bp,E,bq,F,G,H int32
var br,bs,ah,r,h,s,bt,ai,bu,bv,bw,bx,aj,by,bz,bA int32
var bB,bC,bD,ak,bE,al,t,bF,bG,bH,bI,bJ,am,bK,bL,bM int32
var bN,bO,bP,an,bQ,bR,bS,bT,bU,bV,ao,bW,bX,bY,bZ,b0 int32
var b1,ap,b2,b3,b4,b5,b6,b7,aq,b8,b9,ca,cb,cc,cd,ar int32
var ce,b,cf int32
_=bj
u=0
as=m.G0
at=m.G4
if as-at<65536{goto g
}
au=m.G0
m.G0=au-32
v= *_i32(a,uint32(l0)+492)
w= *_i32(a,uint32(l1)+16)
c= *_i32(a,uint32(l1)+8)
av= *_i32(a,uint32(l1)+28)
m.T0[av].(func(*base.Module,int32))(m,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
i=3
I= *_i32(a,uint32(l1))
if uint32(c)<=uint32(I){b=i
goto b
}
J=int32(*_u8(a,uint32(I)))
if uint32((J-48)&255)<=9{goto h
}
if J&255!=60{b=i
goto b
}
aA= *_i32(a,uint32(l1)+32)
m.T0[aA].(func(*base.Module,int32))(m,l1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l1)+12)
if aC!=0{goto c
}
aD= *_i32(a,uint32(l1)+28)
m.T0[aD].(func(*base.Module,int32))(m,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
j= *_i32(a,uint32(l1))
if uint32(c)<=uint32(j){goto i
}
L=j
n=u
j:aF=int32(*_u8(a,uint32(L)))
switch aF-47{case 0:goto k
default:N=n
case 15:goto l
}
m:aG= *_i32(a,uint32(l1)+32)
m.T0[aG].(func(*base.Module,int32))(m,l1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(l1)+12)
if aI!=0{goto c
}
aJ= *_i32(a,uint32(l1)+28)
m.T0[aJ].(func(*base.Module,int32))(m,l1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
z= *_i32(a,uint32(l1))
if uint32(z)<uint32(c){L=z
n=N
goto j
}
k=z
d:if uint32(c)<=uint32(k){b=i
goto b
}
aL= *_i32(a,uint32(l1)+252)
if aL!=0{b=i
goto b
}
o=l1+192
aM= *_i32(a,uint32(l1)+140)
aN= *_i32(a,uint32(v))
aO= *_i32(a,uint32(aN))
O=m.T0[aO].(func(*base.Module,int32,int32,int32)int32)(m,o,aM,w)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if O!=0{b=O
goto b
}
p=l1+144
aQ= *_i32(a,uint32(l1)+140)
aR= *_i32(a,uint32(v))
aS= *_i32(a,uint32(aR))
P=m.T0[aS].(func(*base.Module,int32,int32,int32)int32)(m,p,aQ,w)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if P!=0{b=P
goto b
}
l=l1+240
aU= *_i32(a,uint32(v))
aV= *_i32(a,uint32(aU))
Q=m.T0[aV].(func(*base.Module,int32,int32,int32)int32)(m,l,4,w)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if Q!=0{b=Q
goto b
}
aX= *_i32(a,uint32(l1)+28)
m.T0[aX].(func(*base.Module,int32))(m,l1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
R= *_i32(a,uint32(l1))
if uint32(c)<=uint32(R){goto n
}
e=R
d=0
f=u
g=u
o:S=int32(*_u8(a,uint32(e)))
if S!=101{goto p
}
T=e+3
if uint32(c)<=uint32(T){goto e
}
aZ=int32(*_u8(a,uint32(e)+1))
if aZ!=110{goto e
}
a0=int32(*_u8(a,uint32(e)+2))
if a0!=100{goto e
}
a1=int32(*_u8(a,uint32(T)))
switch a1{case 0,9,10,12,13,32:r=d
h=f
s=g
goto f
default:}
e:a2= *_i32(a,uint32(l1)+32)
m.T0[a2].(func(*base.Module,int32))(m,l1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
U= *_i32(a,uint32(l1))
if uint32(c)<=uint32(U){goto q
}
a4= *_i32(a,uint32(l1)+12)
if a4!=0{goto c
}
q=int32(*_u8(a,uint32(e)))
switch q-40{case 0,7:goto r
default:F=d
G=f
H=g
}
s:br= *_i32(a,uint32(l1)+28)
m.T0[br].(func(*base.Module,int32))(m,l1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
ah= *_i32(a,uint32(l1))
if uint32(ah)<uint32(c){e=ah
d=F
f=G
g=H
goto o
}
r=F
h=G
s=H
f: *_i32(a,uint32(l1)+140)=r
if s&255==0{goto t
}
bt= *_i32(a,uint32(l1)+164)
ai= *_i32(a,uint32(bt))
bu=Fn37990(m,8867835,ai)
a=m.M
if bu==0{goto c
}
bv= *_i32(a,uint32(l1)+168)
bw= *_i32(a,uint32(bv))
bx= *_i32(a,uint32(l1)+280)
aj=m.T0[bx].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,0,ai,bw)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if aj!=0{b=aj
goto b
}
bz= *_i32(a,uint32(l1)+212)
bA= *_i32(a,uint32(bz))
bB= *_i32(a,uint32(l1)+216)
bC= *_i32(a,uint32(bB))
bD= *_i32(a,uint32(l1)+280)
ak=m.T0[bD].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,1,bA,bC)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if ak!=0{b=ak
goto b
}
al=2
t=h<<(uint(al)%32)
bF= *_i32(a,uint32(l1)+164)
bG= *_i32(a,uint32(t+bF))
bH= *_i32(a,uint32(l1)+168)
bI= *_i32(a,uint32(bH+t))
bJ= *_i32(a,uint32(l1)+280)
am=m.T0[bJ].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,al,bG,bI)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if am!=0{b=am
goto b
}
bL= *_i32(a,uint32(l1)+212)
bM= *_i32(a,uint32(bL+t))
bN= *_i32(a,uint32(l1)+216)
bO= *_i32(a,uint32(bN+t))
bP= *_i32(a,uint32(l1)+280)
an=m.T0[bP].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,3,bM,bO)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if an!=0{b=an
goto b
}
bR= *_i32(a,uint32(l1)+260)
bS= *_i32(a,uint32(bR))
bT= *_i32(a,uint32(l1)+264)
bU= *_i32(a,uint32(bT))
bV= *_i32(a,uint32(l1)+184)
ao=m.T0[bV].(func(*base.Module,int32,int32,int32,int32)int32)(m,p,h,bS,bU)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if ao!=0{b=ao
goto b
}
bX= *_i32(a,uint32(l1)+260)
bY= *_i32(a,uint32(bX)+4)
bZ= *_i32(a,uint32(l1)+264)
b0= *_i32(a,uint32(bZ)+4)
b1= *_i32(a,uint32(l1)+232)
ap=m.T0[b1].(func(*base.Module,int32,int32,int32,int32)int32)(m,o,h,bY,b0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if ap!=0{b=ap
goto b
}
b3= *_i32(a,uint32(l1)+260)
b4= *_i32(a,uint32(b3)+8)
b5= *_i32(a,uint32(l1)+264)
b6= *_i32(a,uint32(b5)+8)
b7= *_i32(a,uint32(l1)+184)
aq=m.T0[b7].(func(*base.Module,int32,int32,int32,int32)int32)(m,p,0,b4,b6)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if aq!=0{b=aq
goto b
}
b9= *_i32(a,uint32(l1)+260)
ca= *_i32(a,uint32(b9)+12)
cb= *_i32(a,uint32(l1)+264)
cc= *_i32(a,uint32(cb)+12)
cd= *_i32(a,uint32(l1)+232)
ar=m.T0[cd].(func(*base.Module,int32,int32,int32,int32)int32)(m,o,0,ca,cc)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if ar==0{goto c
}
b=ar
b: *_i32(a,uint32(l1)+12)=b
c:cf=m.G0
m.G0=cf+32
return
g:base.Wasm_trap_unreachable()
for{}
a:return
h:ax= *_i32(a,uint32(l1)+36)
x=m.T0[ax].(func(*base.Module,int32)int32)(m,l1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l1)+140)=x
az= *_i32(a,uint32(l1)+12)
if az!=0{goto c
}
if x<0{b=i
goto b
}
y= *_i32(a,uint32(l1))
K=(c-y)>>2
if x<=K{k=y
goto d
}
*_i32(a,uint32(l1)+140)=K
k=y
goto d
i:k=j
goto d
k:N=n+1
goto m
l: *_i32(a,uint32(l1))=j
*_i32(a,uint32(l1)+140)=n
k=j
goto d
n: *_i32(a,uint32(l1)+140)=0
b=3
goto b
p:if S==62{r=d
h=f
s=g
goto f
}
goto e
q:b=3
goto b
r:V=3
a5=base.B2i32(q==40)
if q==40{goto u
}
W=2
v:if uint32(c)<=uint32(e+W){b=V
goto b
}
X=1
A=e+X
Y=U-A-a5
a6= *_i32(a,uint32(l1)+184)
Z=m.T0[a6].(func(*base.Module,int32,int32,int32,int32)int32)(m,p,d,A,Y+X)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if Z!=0{b=Z
goto b
}
B=d<<2
a8= *_i32(a,uint32(l1)+164)
a9= *_i32(a,uint32(B+a8))
ba=0
*_u8(a,uint32(a9+Y))=uint8(ba)
bb=int32(*_u8(a,uint32(A)))
if bb==46{goto w
}
C=f
D=g
x:be= *_i32(a,uint32(l1)+28)
m.T0[be].(func(*base.Module,int32))(m,l1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if q==40{goto y
}
z:ad= *_i32(a,uint32(l1))
bi= *_i32(a,uint32(l1)+36)
bj=m.T0[bi].(func(*base.Module,int32)int32)(m,l1)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
ae= *_i32(a,uint32(l1))
if uint32(c)<=uint32(ae){b=3
goto b
}
af=ae-ad
bl= *_i32(a,uint32(l1)+232)
ag=m.T0[bl].(func(*base.Module,int32,int32,int32,int32)int32)(m,o,d,ad,af+1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if ag!=0{b=ag
goto b
}
bn= *_i32(a,uint32(l1)+212)
bo= *_i32(a,uint32(bn+B))
bp=0
*_u8(a,uint32(bo+af))=uint8(bp)
E=d+1
bq= *_i32(a,uint32(l1)+140)
if bq<=E{r=E
h=C
s=D
goto f
}
F=E
G=C
H=D
goto s
u:W=V
goto v
w:bc= *_i32(a,uint32(l1)+164)
bd= *_i32(a,uint32(bc+B))
aa=Fn37990(m,8867835,bd)
a=m.M
if aa!=0{goto A
}
ab=1
B:if aa!=0{goto C
}
ac=d
D:C=ac
D=ab
goto x
A:ab=g
goto B
C:ac=f
goto D
y:bg= *_i32(a,uint32(l1)+32)
m.T0[bg].(func(*base.Module,int32))(m,l1)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto z
t:b=3
goto b
}
func Fn32458(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,ai,b,aj,p,ak,al,L,am,an,ao,N,q,l,r,O int32
var f,P,ap,aq,s,Q,R,S,t,ar,u,as,v,T,at,au int32
var av,aw,ax,w,U,ay,az,aA,aB,aC,x,V,aD,aE,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,aP,y,W,aQ,aR,aS,aT,aU int32
var z,X,aV,aW,aX,aY,aZ,e,a0,A,a1,c,g,Y,Z,B int32
var C,aa,a2,n,ab,a3,a4,a5,a6,a7,a8,D,ac,a9,E,ad int32
var ba,F,G,bb,bc,bd,be,bf,h,i,d,bg,bh,bi,bj,ae int32
var o,H,bk,bl,bm,bn,bo,bp,bq,I,br,bs,bt,bu,bv,af int32
var bw,ag,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK int32
var j,bL,bM,bN,bO,bP,J,bQ,bR,bS,K,bT,bU,bV,bW,bX int32
var bY,ah,bZ,b0 int64
_,_,_,_,_,_,_,_,_,_,_,_=aw,aB,aG,aL,aT,aY,a6,bd,bn,bu,bA,bF
k=0
ai=m.G0
b=ai-160
m.G0=b
aj= *_i32(a,uint32(l1))
if k<aj{goto c
}
p= *_i32(a,uint32(l0)+4)
if p==0{goto k
}
l:ak= *_i32(a,uint32(l0))
if ak==1{goto m
}
N=p
n:q=0
*_i32(a,uint32(b)+156)=q
*_i32(a,uint32(b)+108)=40
*_u16(a,uint32(b)+112)=uint16(q)
*_i32(a,uint32(b)+104)=b+113
if q<N{goto o
}
p:bZ= *_i64(a,uint32(l0)+56)
if bZ==0{goto e
}
ag=9510128
*_i32(a,uint32(b))=ag
bx=Fn37997(m,ag)
a=m.M
*_i32(a,uint32(b)+4)=bx
by= *_i32(a,uint32(b))
bz= *_i32(a,uint32(b)+4)
bA=Fn34270(m,b+104,by,bz,l1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
b0= *_i64(a,uint32(l0)+56)
Fn32462(m,b+24,b0,l1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(b)+24)
bE= *_i32(a,uint32(b)+76)
bF=Fn34270(m,b+104,bD,bE,l1)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=int32(*_u8(a,uint32(b)+32))
if bH==0{goto e
}
bI= *_i32(a,uint32(b)+24)
Fn34280(m,bI)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
e:bK= *_i32(a,uint32(l1))
if 0<bK{goto d
}
j= *_i32(a,uint32(b)+156)
if j==0{goto q
}
bN= *_i32(a,uint32(b)+104)
bO= *_i32(a,uint32(l0)+52)
Fn33742(m,bO)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
J=Fn34278(m,j+1)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i32(a,uint32(l0)+52)=J
if J!=0{goto r
}
s:bR= *_i32(a,uint32(b)+156)
if bR!=0{goto i
}
d:bV=int32(*_u8(a,uint32(b)+112))
if bV==0{goto c
}
bW= *_i32(a,uint32(b)+104)
Fn34280(m,bW)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
c:m.G0=b+160
return
k:bY= *_i64(a,uint32(l0)+56)
if bY==0{goto c
}
goto l
m:al= *_i32(a,uint32(l0)+8)
L=0
Fn34868(m,al,p,4,20938,L,L,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l1))
if 0<an{goto c
}
ao= *_i32(a,uint32(l0)+4)
N=ao
goto n
a:return
o:l=0
r=k
O=1
f=k
P=k
t:ap= *_i32(a,uint32(l0)+8)
aq= *_i32(a,uint32(ap+l))
s= *_i32(a,uint32(aq)+8)
if O==0{goto u
}
R=0
S=base.B2i32(R<=s)
t=base.B2i32(s<R)|r
v:ar= *_i32(a,uint32(l1))
if 0<ar{goto d
}
u= *_i32(a,uint32(b)+156)
as= *_i32(a,uint32(l0))
if as==2{goto w
}
if t&1!=0{goto x
}
if u==0{e=f
goto b
}
z=b+8
X=9510599
*_i32(a,uint32(z))=X
aV=Fn37997(m,X)
a=m.M
*_i32(a,uint32(z)+4)=aV
aW= *_i32(a,uint32(z))
aX= *_i32(a,uint32(b)+12)
aY=Fn34270(m,b+104,aW,aX,l1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
e=f
b:a0= *_i32(a,uint32(l0)+8)
A= *_i32(a,uint32(a0+l))
a1=m.G0
c=a1-48
m.G0=c
g=b+104
Y= *_i32(a,uint32(A)+8)
Z=Y>>31
B=Y^Z-Z
switch B-1{case 0:goto j
case 1:goto y
case 2:goto z
default:}
if uint32(B)<=15{goto A
}
*_i32(a,uint32(l1))=1
f:m.G0=c+48
af=P+1
bw= *_i32(a,uint32(l0)+4)
if af<bw{l=l+4
r=t
O=S
f=e
P=af
goto t
}
if e!=0{goto e
}
goto p
u:Q=0
S=Q
t=base.B2i32(Q<=s)&r
goto v
w:if u==0{e=f
goto b
}
v=b+96
T=9510219
*_i32(a,uint32(v))=T
at=Fn37997(m,T)
a=m.M
*_i32(a,uint32(v)+4)=at
au= *_i32(a,uint32(v))
av= *_i32(a,uint32(b)+100)
aw=Fn34270(m,b+104,au,av,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
e=f
goto b
x:if u==0{goto B
}
x=b+80
V=9510128
*_i32(a,uint32(x))=V
aD=Fn37997(m,V)
a=m.M
*_i32(a,uint32(x)+4)=aD
aE= *_i32(a,uint32(x))
aF= *_i32(a,uint32(b)+84)
aG=Fn34270(m,b+104,aE,aF,l1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
C:ah= *_i64(a,uint32(l0)+56)
if ah==0{e=f
goto b
}
Fn32462(m,b+24,ah,l1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(b)+24)
aK= *_i32(a,uint32(b)+76)
aL=Fn34270(m,b+104,aJ,aK,l1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=int32(*_u8(a,uint32(b)+32))
if aN!=0{goto D
}
E:y=b+16
W=9510599
*_i32(a,uint32(y))=W
aQ=Fn37997(m,W)
a=m.M
*_i32(a,uint32(y)+4)=aQ
aR= *_i32(a,uint32(y))
aS= *_i32(a,uint32(b)+20)
aT=Fn34270(m,b+104,aR,aS,l1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
e=1
goto b
B:w=b+88
U=9510129
*_i32(a,uint32(w))=U
ay=Fn37997(m,U)
a=m.M
*_i32(a,uint32(w)+4)=ay
az= *_i32(a,uint32(w))
aA= *_i32(a,uint32(b)+92)
aB=Fn34270(m,b+104,az,aA,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto C
D:aO= *_i32(a,uint32(b)+24)
Fn34280(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto E
j:bf= *_i32(a,uint32(l1))
if 0<bf{goto f
}
h= *_i32(a,uint32(A)+4)
if h!=30{goto F
}
G:bp= *(*int32)(unsafe.Add(a,_consts[111]))
bq= *_i32(a,uint32(A))
I= *_i32(a,uint32(bp+bq<<2))
*_i32(a,uint32(c))=I
if I==0{goto H
}
br=Fn37997(m,I)
a=m.M
*_i32(a,uint32(c)+4)=br
I:bs= *_i32(a,uint32(c))
bt= *_i32(a,uint32(c)+4)
bu=Fn34270(m,g,bs,bt,l1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto f
g:bb= *_i32(a,uint32(G))
bc= *_i32(a,uint32(F))
bd=Fn34270(m,g,bb,bc,l1)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto j
y:E=c+40
ad=9510211
*_i32(a,uint32(E))=ad
ba=Fn37997(m,ad)
a=m.M
*_i32(a,uint32(E)+4)=ba
F=c+44
G=E
goto g
z:C=c+32
aa=9510231
*_i32(a,uint32(C))=aa
a2=Fn37997(m,aa)
a=m.M
*_i32(a,uint32(C)+4)=a2
F=c+36
G=C
goto g
A:n=c+24
ab=8434559
*_i32(a,uint32(n))=ab
a3=Fn37997(m,ab)
a=m.M
*_i32(a,uint32(n)+4)=a3
a4= *_i32(a,uint32(n))
a5= *_i32(a,uint32(n)+4)
a6=Fn34270(m,g,a4,a5,l1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn34274(m,g,base.I64_extend_i32_u(B),l1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
D=c+16
ac=9510599
*_i32(a,uint32(D))=ac
a9=Fn37997(m,ac)
a=m.M
*_i32(a,uint32(D)+4)=a9
F=c+20
G=D
goto g
J: *_i32(a,uint32(l1))=16
goto f
F:i=c+8
d=0
K:bg= *_i32(a,uint32(d)+uint32(_consts[112]))
if h!=bg{goto L
}
o=d+25855520
h:H= *_i32(a,uint32(o))
*_i32(a,uint32(i))=H
if H==0{goto M
}
bk=Fn37997(m,H)
a=m.M
*_i32(a,uint32(i)+4)=bk
N:bl= *_i32(a,uint32(i))
bm= *_i32(a,uint32(i)+4)
bn=Fn34270(m,g,bl,bm,l1)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto G
O:o=d+25855528
goto h
P:o=d+25855536
goto h
Q:o=d+25855544
goto h
L:bh= *_i32(a,uint32(d)+uint32(_consts[113]))
if bh==h{goto O
}
bi= *_i32(a,uint32(d)+uint32(_consts[114]))
if bi==h{goto P
}
bj= *_i32(a,uint32(d)+uint32(_consts[115]))
if bj==h{goto Q
}
ae=d+32
if ae!=256{d=ae
goto K
}
goto J
M: *_i32(a,uint32(i)+4)=0
goto N
H: *_i32(a,uint32(c)+4)=0
goto I
i: *_i32(a,uint32(l1))=7
goto d
r:if j!=0{goto R
}
S:bS= *_i32(a,uint32(l0)+52)
K=0
*_u8(a,uint32(bS+j))=uint8(K)
bT= *_i32(a,uint32(l0)+52)
bU= *_i32(a,uint32(b)+156)
if base.B2i32(bT==K)^base.B2i32(bU!=K)!=0{goto d
}
goto i
q:bL= *_i32(a,uint32(l0)+52)
Fn33742(m,bL)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(l0)+52)=0
goto s
R:base.MemoryCopy(m,J,bN,j)
goto S
}
func Fn33578(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,ag,b,ah,C,D,ai,aj,ak,al,am,an,ao,E,ap,aq int32
var ar,as,at,au,av,aw,F,ax,ay,az,aA,aB,aC,aD,aE,G int32
var aF,aG,l,n,u,aH,v,aI,H,aJ,I,aK,aL,w,h,f int32
var i,J,K,aM,L,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,N int32
var O,P,Q,x,y,k,o,R,S,T,U,V,W,X,Y,Z int32
var aa,p,q,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,ab,ac,a7 int32
var a8,a9,z,ad,r,s,A,ba,bb,ae,bc,t,B,bd,be,j int32
var bf,bg,c,bh,bi,bj,af,d,bk,bl,bm,g int32
_,_,_=aU,a8,ba
e=0
ag=m.G0
b=ag-96
m.G0=b
ah= *_i32(a,uint32(l3))
if e<ah{g=e
goto b
}
C=b+84
D=0
*_i32(a,uint32(C))=D
ai= *_i32(a,uint32(l3))
if ai<=D{goto q
}
u=e
r:aH= *_i32(a,uint32(l3))
if 0<aH{g=e
goto b
}
if l1|l2!=0{goto s
}
t:c=Fn34278(m,124)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if c==0{goto g
}
bi= *_i32(a,uint32(b)+84)
*_i32(a,uint32(c)+104)=32
bj=2
*_u16(a,uint32(c)+8)=uint16(bj)
*_i32(a,uint32(c)+100)=c+68
*_i32(a,uint32(c)+4)=26254004
*_i32(a,uint32(c))=26274720
af=0
*_i32(a,uint32(c)+120)=af
*_i32(a,uint32(c))=25885296
*_i32(a,uint32(c)+116)=bi
*_i32(a,uint32(c)+112)=af
*_i32(a,uint32(c)+108)=u
g=c
b:m.G0=b+96
return g
q:switch l0{case 0:goto u
case 1:goto v
case 2:goto w
default:}
*_i32(a,uint32(l3))=1
l=e
n=0
c: *_i32(a,uint32(C))=n
u=l
goto r
w:az= *(*int32)(unsafe.Add(a,_consts[116]))
if az==2{goto h
}
aA=Fn35370(m,28248892)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{goto h
}
Fn33581(m,2,l3)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l3))
*(*int32)(unsafe.Add(a,_consts[117]))=aD
Fn35371(m,28248892)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
i:aF= *(*int32)(unsafe.Add(a,_consts[118]))
aG= *(*int32)(unsafe.Add(a,_consts[119]))
l=aF
n=aG
goto c
v:ar= *(*int32)(unsafe.Add(a,_consts[120]))
if ar==2{goto j
}
as=Fn35370(m,28248884)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto j
}
Fn33581(m,1,l3)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(l3))
*(*int32)(unsafe.Add(a,_consts[121]))=av
Fn35371(m,28248884)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
k:ax= *(*int32)(unsafe.Add(a,_consts[122]))
ay= *(*int32)(unsafe.Add(a,_consts[123]))
l=ax
n=ay
goto c
u:aj= *(*int32)(unsafe.Add(a,_consts[124]))
if aj==2{goto l
}
ak=Fn35370(m,28248876)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{goto l
}
Fn33581(m,0,l3)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l3))
*(*int32)(unsafe.Add(a,_consts[125]))=an
Fn35371(m,28248876)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
m:ap= *(*int32)(unsafe.Add(a,_consts[126]))
aq= *(*int32)(unsafe.Add(a,_consts[127]))
l=ap
n=aq
goto c
l:E= *(*int32)(unsafe.Add(a,_consts[125]))
if E<=0{goto m
}
*_i32(a,uint32(l3))=E
goto m
a:return 0
j:F= *(*int32)(unsafe.Add(a,_consts[121]))
if F<=0{goto k
}
*_i32(a,uint32(l3))=F
goto k
h:G= *(*int32)(unsafe.Add(a,_consts[117]))
if G<=0{goto i
}
*_i32(a,uint32(l3))=G
goto i
x:if j!=0{goto y
}
n:g=e
goto b
g: *_i32(a,uint32(l3))=7
g=e
goto b
z:d=Fn34278(m,124)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if d==0{goto g
}
*_i32(a,uint32(d)+104)=32
bl=2
*_u16(a,uint32(d)+8)=uint16(bl)
*_i32(a,uint32(d)+100)=d+68
*_i32(a,uint32(d)+4)=26254004
*_i32(a,uint32(d))=26274720
*_i32(a,uint32(d)+120)=0
*_i32(a,uint32(d))=25885296
*_i32(a,uint32(d)+116)=B
*_i32(a,uint32(d)+112)=j
*_i32(a,uint32(d)+108)=j
g=d
goto b
s:v=Fn34278(m,32)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if v==0{goto A
}
H=Fn35679(m,0,9393026,l3)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
I=Fn35666(m,H,8591141,H,l3)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(b)+84)
if aL<=0{t=v
B=e
goto o
}
w=u
h=v
f=e
i=8
J=e
B:K= *_i32(a,uint32(w))
aM=2
*_u16(a,uint32(b)+24)=uint16(aM)
*_i32(a,uint32(b)+20)=26254004
*_i32(a,uint32(b)+92)=0
L=Fn35656(m,I,K,b+92,l3)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(b)+16)=L
aO= *_i32(a,uint32(l3))
if aO<=0{goto C
}
Fn35503(m,b+20)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
D:aT= *_i32(a,uint32(l3))
if 0<aT{goto d
}
if l1!=0{goto E
}
F:if l2!=0{goto G
}
H:if f<i{goto I
}
ab=i+8
ac=Fn34279(m,h,ab<<2)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if ac!=0{z=ac
ad=ab
goto p
}
*_i32(a,uint32(l3))=7
d:a8=Fn35521(m,b+20)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
t=h
B=f
o:bd= *_i32(a,uint32(l3))
if 0<bd{goto J
}
j=t
K:Fn35641(m,I)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(l3))
if 0<bg{goto x
}
if j!=0{goto z
}
goto t
A: *_i32(a,uint32(l3))=7
g=e
goto b
L:t=r
B=s
goto o
C: *_i32(a,uint32(b)+88)=L
aP= *_i32(a,uint32(b)+92)
Fn35513(m,b+20,1,b+88,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+12)=aR
goto D
e:ba=Fn35521(m,b+20)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
ae=J+1
bc= *_i32(a,uint32(b)+84)
if ae<bc{w=w+4
h=r
f=s
i=A
J=ae
goto B
}
goto L
p: *_i32(a,uint32(z+f<<2))=K
r=z
s=f+1
A=ad
goto e
E:aU=Fn33579(m,b+20,b+92,4,l3)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(l3))
if 0<aW{goto d
}
N=b+92
if N==0{goto M
}
if l1==0{goto N
}
P=int32(*_u8(a,uint32(l1)))
Q=int32(*_u8(a,uint32(N)))
if Q!=0{goto O
}
Y=P
P:if Y&255!=0{goto Q
}
Z=0
R:aa=Z
S:p=aa
f:if p!=0{r=h
s=f
A=i
goto e
}
goto F
M:if l1!=0{goto T
}
O=0
U:p=O
goto f
T:O= -1
goto U
N:p=1
goto f
O:x=b+93
y=l1+1
k=P
o=Q
V:if k&255==0{goto W
}
if uint32((o-65)&255)<26{goto X
}
R=o
Y:S=255
if uint32((k-65)&S)<26{goto Z
}
T=k
aa:U=R&S-T&255
if U!=0{aa=U
goto S
}
V=int32(*_u8(a,uint32(y)))
W=int32(*_u8(a,uint32(x)))
X=1
if W!=0{x=x+X
y=y+X
k=V
o=W
goto V
}
Y=V
goto P
W:p=1
goto f
X:R=o|32
goto Y
Z:T=k|32
goto aa
Q:Z= -1
goto R
G:q=Fn33568(m,b+20,l3)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(l3))
if 0<aY{goto d
}
aZ= *_i32(a,uint32(q))
a0= *_i32(a,uint32(aZ)+32)
a1=m.T0[a0].(func(*base.Module,int32)int32)(m,q)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(q))
a4= *_i32(a,uint32(a3)+4)
m.T0[a4].(func(*base.Module,int32))(m,q)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(l2))
if a1!=a6{r=h
s=f
A=i
goto e
}
goto H
I:z=h
ad=i
goto p
J:Fn34280(m,t)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
j=0
goto K
y:Fn34280(m,j)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto n
goto n
}
func Fn33737(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,aV,d,aW,aX,aY,aZ,ah,a0,ai,a1,a2,aj,a3,ak,v int32
var a4,al,am,a5,w,p,a6,j,a7,O,a8,x,a9,ba,bb,bc int32
var an,P,bd,y,q,ao,be,ap,z,bf,Q,bg,bh,R,bi,aq int32
var bj,A,bk,bl,ar,bm,S,bn,bo,bp,as,r,bq,br,T,at int32
var U,au,bs,B,bt,V,C,W,av,aw,ax,D,bu,ay,bv,az int32
var aA,bw,aB,X,s,bx,b,by,Y,E,bz,bA,i,bB,bC,bD int32
var Z,bE,bF,aC,aD,bG,bH,bI,bJ,bK,F,bL,bM,aE,bN,e int32
var aa,k,bO,aF,ab,G,ac,bP,bQ,bR,t,bS,u,H,bT,aG int32
var aH,aI,aJ,aK,I,J,aL,K,bU,aM,L,bV,aN,ad,aO,bW int32
var bX,bY,aP,f,g,l,bZ,b0,b1,ae,af,aQ,b2,b3,aR,b4 int32
var n,b5,c,aS,b6,b7,aT,b8,b9,ca,cb,cc,cd,ce,cf,N int32
var cg,aU,ag,ch,o int32
_=a9
h=0
aV=m.G0
d=aV-432
m.G0=d
aW= *_i32(a,uint32(l1))
if h<aW{o=h
goto c
}
aX= *(*int32)(unsafe.Add(a,_consts[128]))
if aX==2{goto h
}
aY=Fn35370(m,28249204)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{goto h
}
ah=Fn35240(m,21777,21778,0,l1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[129]))=ah
ai= *_i32(a,uint32(l1))
if 0<ai{goto n
}
*_i32(a,uint32(ah)+20)=21817
Fn33793(m,16,21818)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(l1))
aj=a2
o: *(*int32)(unsafe.Add(a,_consts[130]))=aj
Fn35371(m,28249204)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
p:v=0
a4= *_i32(a,uint32(l1))
if v<a4{o=v
goto c
}
*_i32(a,uint32(d)+156)=d+160
al=d+156
am=128
a5= *_i32(a,uint32(l0)+8)
w=int32(*_i16(a,uint32(l0)+4))
if w<0{goto q
}
p=w>>5
r:a6= *_i32(a,uint32(l1))
if a6<=0{goto s
}
i:ba= *_i32(a,uint32(d)+156)
*_i32(a,uint32(d)+12)=ba
bb= *_i32(a,uint32(l1))
if 0<bb{o=v
goto c
}
bc= *_i32(a,uint32(l0)+8)
an=int32(*_i16(a,uint32(l0)+4))
if an<0{goto t
}
P=an>>5
u:bd=0
*_u16(a,uint32(d+160+P<<1))=uint16(bd)
y=d+160
q=P
v:if q<0{goto w
}
if q==0{goto x
}
be=int32(*_u16(a,uint32(y)))
ap=q-1
z=be
y:if uint32(z)<=127{goto z
}
A:Q=0
j:if Q==0{goto B
}
Fn35368(m,28249128)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *(*int32)(unsafe.Add(a,_consts[129]))
R=Fn35250(m,bh,d+160)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if R==0{goto C
}
if R!=25886724{goto D
}
aU=0
E:ag=aU
k:ch= *(*int32)(unsafe.Add(a,_consts[131]))
Fn37808(m,ch)
a=m.M
o=ag
c:m.G0=d+432
return o
h:ak= *(*int32)(unsafe.Add(a,_consts[130]))
if ak<=0{goto p
}
*_i32(a,uint32(l1))=ak
o=0
goto c
a:return 0
n: *(*int32)(unsafe.Add(a,_consts[129]))=0
aj=ai
goto o
q:p=a5
goto r
s:if w&1!=0{goto F
}
j= *_i32(a,uint32(al))
if j!=0{goto G
}
F: *_i32(a,uint32(l1))=1
goto i
G:if p<=0{x=j
goto e
}
if am<p{x=j
goto e
}
a7= *_i32(a,uint32(l0)+16)
if w&2!=0{goto H
}
O=a7
I:if O==j{x=j
goto e
}
Fn35776(m,j,O,p)
a=m.M
a8= *_i32(a,uint32(al))
x=a8
e:a9=Fn35780(m,x,am,p,l1)
a=m.M
goto i
H:O=l0+6
goto I
t:P=bc
goto u
w:ao=int32(*_u16(a,uint32(y)))
if ao!=0{ap=q
z=ao
goto y
}
Q=1
goto j
x:Q=1
goto j
z:bf= *_i32(a,uint32(int32(uint32(z)>>3)&8188)+uint32(_consts[132]))
if int32(uint32(bf)>>(uint(z)%32))&1!=0{y=y+2
q=ap
goto v
}
goto A
B: *_i32(a,uint32(l1))=1
o=v
goto c
C:aq=Fn35679(m,8926265,8591129,l1)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
A=Fn35666(m,aq,25886712,aq,l1)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *_i32(a,uint32(l1))
if 0<bl{goto f
}
ar=int32(*_u16(a,uint32(l0)+4))
if uint32(ar)<=31{goto J
}
S=0
bn=int32(*(*uint8)(unsafe.Add(a,_consts[133])))
*_u8(a,uint32(d)+20)=uint8(bn)
bo= *(*int32)(unsafe.Add(a,_consts[134]))
*_i32(a,uint32(d)+16)=bo
bp= *_i32(a,uint32(l0)+8)
as=base.I32_extend16_s(ar)
if as<S{goto K
}
r=as>>5
L:if uint32(r-124)<=4294967165{goto M
}
T=0
at=16
U=d+at|5
au=124
bs=m.G0
B=bs-at
m.G0=B
if U==0{az=T
goto N
}
bt= *_i32(a,uint32(l0)+8)
V=int32(*_i16(a,uint32(l0)+4))
if V<0{goto O
}
C=V>>5
P:if T<C{goto Q
}
W=C
R:av=C-W
if r<av{goto S
}
aw=av
T:ax=0
if ax<=r{goto U
}
D=ax
V:if D<=au{goto W
}
X: *_i32(a,uint32(B)+12)=0
bv=Fn35781(m,U,au,D,B+12)
a=m.M
az=bv
N:m.G0=B+16
aA=0
*_u8(a,uint32(az+d+21))=uint8(aA)
bw= *_i32(a,uint32(l1))
if aA<bw{N=S
goto g
}
Y:aB=16
X=d+aB
s=0
bx=m.G0
b=bx-aB
m.G0=b
if A==s{c=h
goto b
}
if X==0{c=h
goto b
}
by=int32(*_u8(a,uint32(X)))
if by==0{c=h
goto b
}
Y=0
*_i32(a,uint32(b)+12)=Y
*_i32(a,uint32(b)+8)=Y
E=Fn35666(m,A,X,Y,b+12)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(b)+12)
if 0<bA{c=h
goto b
}
i=Fn34278(m,8)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if i==0{c=h
goto b
}
*_i32(a,uint32(b)+12)=0
bC=Fn35668(m,E,8549570,b+8,b+12)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Z=0
bE= *_i32(a,uint32(b)+8)
bF= *_i32(a,uint32(b)+12)
aC=base.B2i32(bE!=Z)&base.B2i32(bF<=Z)
if aC!=0{goto Z
}
aD=Z
aa: *_i32(a,uint32(i))=aD
*_i32(a,uint32(b)+12)=0
bG=Fn35668(m,E,8997911,b+8,b+12)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(b)+12)
if 0<bI{goto l
}
bJ= *_i32(a,uint32(b)+8)
if bJ==0{goto l
}
*_i32(a,uint32(i)+4)=bG
ab:F=Fn35666(m,E,8565318,0,b+12)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *_i32(a,uint32(b)+12)
if 0<bM{goto ac
}
aE=1
if F==0{goto ad
}
bN= *_i32(a,uint32(F)+108)
e=bN
ae:if e<=0{f=s
g=e
l=aE
goto d
}
aa=e<<2
k=Fn34278(m,aa)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if k==0{f=s
g=e
l=aE
goto d
}
if aa!=0{goto af
}
ag:aF=0
ab=s
G=k
ah: *_i32(a,uint32(b)+12)=0
ac=Fn35656(m,F,ab,b+8,b+12)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *_i32(a,uint32(b)+12)
if 0<bQ{goto ai
}
bR= *_i32(a,uint32(b)+8)
t=Fn34278(m,bR+1)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(G))=t
if t==0{goto aj
}
u= *_i32(a,uint32(b)+8)
if u<=0{goto m
}
if u&1!=0{goto ak
}
aI=ac
aJ=t
aK=u
al:if u==1{goto m
}
I=aI
J=aJ
aL=aK+2
am:K=int32(*_u16(a,uint32(I)))
if uint32(K)<=127{goto an
}
ao:aM=0
ap: *_u8(a,uint32(J))=uint8(aM)
L=int32(*_u16(a,uint32(I+2)))
if uint32(L)<=127{goto aq
}
ar:aN=0
as: *_u8(a,uint32(J+1))=uint8(aN)
ad=2
aO=aL-ad
if ad<aO{I=I+4
J=J+ad
aL=aO
goto am
}
m:bW= *_i32(a,uint32(G))
bX= *_i32(a,uint32(b)+8)
bY=0
*_u8(a,uint32(bW+bX))=uint8(bY)
aP=ab+1
if e!=aP{ab=aP
G=G+4
goto ah
}
f=k
g=e
l=1
d:Fn35641(m,F)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn35641(m,E)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if l==0{goto at
}
n=Fn34278(m,16)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if n==0{goto au
}
*_i32(a,uint32(n)+12)=g
*_i32(a,uint32(n)+8)=f
*_i32(a,uint32(n)+4)=i
*_i32(a,uint32(n))=25886808
c=n
b:m.G0=b+16
aS=Fn34203(m,l0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if aS!=0{goto av
}
if c==0{goto f
}
cd= *_i32(a,uint32(c))
ce= *_i32(a,uint32(cd)+4)
m.T0[ce].(func(*base.Module,int32))(m,c)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
f:N=0
g:Fn35641(m,A)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ag=N
goto k
J:bm=0
*_u8(a,uint32(d)+16)=uint8(bm)
goto Y
K:r=bp
goto L
M: *_i32(a,uint32(l1))=5
bq=0
*_u8(a,uint32(d)+16)=uint8(bq)
Fn35641(m,A)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
ag=S
goto k
O:C=bt
goto P
Q:W=T
goto R
S:aw=r
goto T
U:D=aw
goto V
W:bu= *_i32(a,uint32(l0)+16)
if V&2!=0{goto aw
}
ay=bu
ax:Fn35272(m,W<<1+ay,U,D)
a=m.M
goto X
aw:ay=l0+6
goto ax
Z:aD=bC
goto aa
l: *_i32(a,uint32(i)+4)=0
if aC!=0{goto ab
}
Fn34280(m,i)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
c=0
goto b
ac:f=s
g=0
l=1
goto d
ad:e=0
goto ae
af:base.MemoryFill(m,k,int32(0),aa)
goto ag
ai:f=k
g=e
l=aF
goto d
aj:f=k
g=e
l=aF
goto d
ak:H=int32(*_u16(a,uint32(ac)))
if uint32(H)<=127{goto ay
}
az:aG=0
aA: *_u8(a,uint32(t))=uint8(aG)
aH=1
aI=ac+2
aJ=t+aH
aK=u-aH
goto al
ay:bT= *_i32(a,uint32(int32(uint32(H)>>3)&8188)+uint32(_consts[132]))
if int32(uint32(bT)>>(uint(H)%32))&1!=0{aG=H
goto aA
}
goto az
an:bU= *_i32(a,uint32(int32(uint32(K)>>3)&8188)+uint32(_consts[132]))
if int32(uint32(bU)>>(uint(K)%32))&1!=0{aM=K
goto ap
}
goto ao
aq:bV= *_i32(a,uint32(int32(uint32(L)>>3)&8188)+uint32(_consts[132]))
if int32(uint32(bV)>>(uint(L)%32))&1!=0{aN=L
goto as
}
goto ar
at:Fn34280(m,i)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
ae=0
if f==ae{c=ae
goto b
}
if 0<g{goto aB
}
aC:Fn34280(m,f)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
c=ae
goto b
aB:af=f
aQ=g
aD:b2= *_i32(a,uint32(af))
Fn34280(m,b2)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
aR=aQ-1
if aR!=0{af=af+4
aQ=aR
goto aD
}
goto aC
au:c=0
goto b
av:b7= *(*int32)(unsafe.Add(a,_consts[129]))
if c!=0{goto aE
}
aT=25886724
aF:Fn35252(m,b7,aS,aT,l1)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if c==0{N=c
goto g
}
b9= *_i32(a,uint32(l1))
if b9<=0{N=c
goto g
}
ca= *_i32(a,uint32(c))
cb= *_i32(a,uint32(ca)+4)
m.T0[cb].(func(*base.Module,int32))(m,c)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto f
aE:aT=c
goto aF
D:aU=R
goto E
}
func Fn34839(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e2,e3,e4,b,e5,e6,e7,e8,i,b2,e9,b3,j,b4,aC,fa int32
var fb,v,fc,b5,aD,fd,fe,k,w,b6,aE,b7,ff,b8,fg,fh int32
var b9,ca,cb,fi,fj,fk,fl,fm,fn,l,cc,fo,cd,n,ce,aF int32
var fp,fq,x,fr,cf,aG,fs,ft,o,y,cg,aH,ch,fu,ci,fv int32
var fw,cj,ck,cl,fx,cm,fy,fz,fA,fB,fC,cn,co,g,aI,fD int32
var cp,aJ,cq,cr,fE,cs,fF,fG,ct,fH,fI,fJ,fK,c,d,fL int32
var z,fM,fN,fO,fP,fQ,h,A,cu,fR,fS,cv,aK,fT,cw,B int32
var fU,cx,aL,fV,cy,C,aM,cz,fW,aN,cA,cB,cC,aO,cD,D int32
var fX,cE,cF,E,cG,aP,fY,fZ,f0,cH,aQ,f1,cI,F,f2,cJ int32
var aR,f3,cK,G,aS,cL,f4,aT,cM,cN,cO,aU,cP,H,f5,cQ int32
var cR,I,cS,aV,f6,f7,f8,cT,aW,f9,cU,J,ga,cV,aX,gb int32
var cW,K,aY,cX,gc,aZ,cY,cZ,c0,a0,c1,L,gd,c2,c3,N int32
var c4,a1,ge,gf,gg,c5,a2,gh,c6,O,gi,c7,a3,gj,c8,P int32
var a4,c9,gk,a5,da,db,dc,a6,dd,Q,gl,de,df,R,dg,a7 int32
var gm,gn,gp,dh,a8,gq,di,S,gr,dj,a9,gs,dk,T,ba,dl int32
var gt,bb,dm,dn,do,bc,dp,U,gu,dq,dr,V,ds,bd,gv,gw int32
var gx,dt,be,gy,du,W,gz,dv,bf,gA,dw,X,bg,dx,gB,bh int32
var dy,dz,dA,bi,dB,Y,gC,dC,dD,Z,dE,bj,gD,gE,gF,dF int32
var bk,gG,dG,aa,gH,dH,bl,gI,dI,ab,bm,dJ,gJ,bn,dK,dL int32
var dM,bo,dN,ac,gK,dO,dP,ad,dQ,bp,gL,gM,gN,dR,bq,gO int32
var dS,ae,gP,dT,br,gQ,dU,af,bs,dV,gR,bt,dW,dX,dY,bu int32
var dZ,ag,gS,d0,d1,ah,d2,bv,gT,gU,gV,d3,bw,gW,d4,ai int32
var gX,d5,bx,gY,d6,aj,by,d7,gZ,bz,d8,d9,ea,bA,eb,ak int32
var g0,ec,ed,al,ee,bB,g1,g2,g3,ef,bC,g4,eg,am,g5,eh int32
var bD,g6,ei,an,bE,ej,g7,bF,ek,el,em,bG,en,ao,g8,eo int32
var ep,ap,eq,bH,g9,ha,hb,er,bI,hc,es,aq,hd,et,bJ,he int32
var eu,ar,bK,ev,hf,bL,ew,ex,ey,bM,ez,as,hg,eA,eB,at int32
var eC,hh,eD,bN,hi,eE,au,hj,eF,bO,hk,eG,av,bP,eH,hl int32
var bQ,eI,eJ,eK,bR,eL,aw,hm,eM,eN,ax,eO,hn,ho,hp,hq int32
var eP,hr,hs,ht,p,e,bS,hu,eQ,q,eR,bT,hv,hw,ay,hx int32
var bU,hy,hz,r,az,eS,bV,eT,hA,eU,hB,hC,eV,bW,s,f int32
var bX,hD,eW,t,eX,bY,hE,hF,aA,hG,bZ,hH,hI,u,aB,eY int32
var b0,eZ,hJ,e0,hK,hL,e1,b1 int32
_,_,_,_,_,_,_,_,_,_,_,_=fZ,f7,gf,gn,gw,gE,gM,gU,g2,ha,hp,hs
e2=m.G0
e3=m.G4
if e2-e3<65536{goto A
}
e4=m.G0
b=e4-144
m.G0=b
*_i32(a,uint32(b)+132)=l1
e5= *_i32(a,uint32(l2))
e6= *_i32(a,uint32(e5)+44)
m.T0[e6].(func(*base.Module,int32,int32,int32))(m,b+108,l2,l4)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
e8= *_i32(a,uint32(l4))
if 0<e8{goto c
}
i=b+108
b2=0
e9= *_i32(a,uint32(i)+16)
if e9<=b2{ca=b2
goto B
}
b3= *_i32(a,uint32(i))
if b3!=0{goto C
}
v= *_i32(a,uint32(l2)+4)
fc= *_i32(a,uint32(i)+4)
b5=0
aD= *_i32(a,uint32(fc+b5))
if b5<=aD{goto D
}
fe= *_i32(a,uint32(v)+12)
k=v
w=fe+aD&2147483647
d: *_i32(a,uint32(b+132))=w
b6= *_i32(a,uint32(i)+8)
if b6!=0{goto E
}
fg= *_i32(a,uint32(i)+12)
fh= *_i32(a,uint32(fg+0))
b9=fh
F: *_i32(a,uint32(l2)+12)=b9
ca=1
B:if ca==0{goto c
}
cb=0
G:fi= *_i32(a,uint32(b)+132)
fj=Fn37990(m,fi,8897176)
a=m.M
if fj==0{goto i
}
fk= *_i32(a,uint32(l2))
fl= *_i32(a,uint32(fk)+44)
m.T0[fl].(func(*base.Module,int32,int32,int32))(m,b+84,l2,l4)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
fn= *_i32(a,uint32(l4))
if 0<fn{goto c
}
l=b+84
cc=0
fo= *_i32(a,uint32(l)+16)
if fo<=cc{ck=cc
goto H
}
cd= *_i32(a,uint32(l))
if cd!=0{goto I
}
x= *_i32(a,uint32(l2)+4)
fr= *_i32(a,uint32(l)+4)
cf=0
aG= *_i32(a,uint32(fr+cf))
if cf<=aG{goto J
}
ft= *_i32(a,uint32(x)+12)
o=x
y=ft+aG&2147483647
e: *_i32(a,uint32(b+132))=y
cg= *_i32(a,uint32(l)+8)
if cg!=0{goto K
}
fv= *_i32(a,uint32(l)+12)
fw= *_i32(a,uint32(fv+0))
cj=fw
L: *_i32(a,uint32(l2)+12)=cj
ck=1
H:if ck==0{goto i
}
cl=0
M:fx= *_i32(a,uint32(b)+132)
cm=Fn37990(m,fx,8493471)
a=m.M
fy= *_i32(a,uint32(l2))
fz= *_i32(a,uint32(fy)+40)
m.T0[fz].(func(*base.Module,int32,int32,int32))(m,b+68,l2,l4)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
fB= *_i32(a,uint32(l4))
if 0<fB{goto c
}
fC= *_i32(a,uint32(b)+76)
if fC<=0{goto N
}
if cm!=0{goto O
}
cn=28250700
P:if cm!=0{goto Q
}
co=28250704
R:g=0
S:aI=b+68
if g<0{goto j
}
fD= *_i32(a,uint32(aI)+8)
if fD<=g{goto j
}
cp= *_i32(a,uint32(aI))
if cp!=0{goto T
}
fF= *_i32(a,uint32(aI)+4)
fG= *_i32(a,uint32(fF+g<<2))
ct=fG
U: *_i32(a,uint32(l2)+12)=ct
j: *_i32(a,uint32(b)+140)=0
fH= *_i32(a,uint32(l2))
fI= *_i32(a,uint32(fH)+16)
fJ=m.T0[fI].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+140,l4)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
*_i32(a,uint32(b)+136)=fJ
c=b+4
d= *_i32(a,uint32(b)+140)
fL=8
*_u16(a,uint32(c)+4)=uint16(fL)
*_i32(a,uint32(c))=26254004
z= *_i32(a,uint32(b+136))
if z==0{goto V
}
if d< -1{goto f
}
if 0&base.B2i32(d== -1)!=0{goto f
}
if d== -1{goto W
}
fN=int32(*_u16(a,uint32(z+d<<1)))
if fN!=0{goto f
}
h=d
A=8
k:if h<=1023{goto X
}
*_i32(a,uint32(c)+8)=h
cu=A| -32
Y: *_i32(a,uint32(c)+16)=z
*_u16(a,uint32(c)+4)=uint16(cu)
*_i32(a,uint32(c)+12)=h+1
l:fR= *_i32(a,uint32(b)+136)
*_i32(a,uint32(b))=fR
fS= *_i32(a,uint32(l4))
if 0<fS{goto Z
}
cv=46
aK=0
fT= *_i32(a,uint32(b)+12)
cw=int32(*_i16(a,uint32(b)+8))
if cw<aK{goto aa
}
B=cw>>5
ab:fU= *_i32(a,uint32(c)+16)
cx=int32(*_u16(a,uint32(c)+4))
if cx&2!=0{goto ac
}
aL=fU
ad:fV= *_i32(a,uint32(c)+8)
cy=base.I32_extend16_s(cx)
if cy<0{goto ae
}
C=cy>>5
af:if aK<C{goto ag
}
aM=C
ah:cz=0
fW=m.G0
aN=fW-16
m.G0=aN
*_u16(a,uint32(aN)+14)=uint16(cv)
cA=C-aM
if B<cA{goto ai
}
cB=cA
aj:cC=0
if cC<=B{goto ak
}
aO=cC
al:if aO<=0{E=cz
goto m
}
cD=aO<<1
D=aL+aM<<1
am:fX=int32(*_u16(a,uint32(D)))
if cv==fX{goto an
}
cE=2
cF=cD-cE
if cF!=0{cD=cF
D=D+cE
goto am
}
E=cz
m:m.G0=aN+16
if E!=0{goto ao
}
cG= -1
ap:if cG!= -1{goto aq
}
cH=44
aQ=0
f1= *_i32(a,uint32(b)+12)
cI=int32(*_i16(a,uint32(b)+8))
if cI<aQ{goto ar
}
F=cI>>5
as:f2= *_i32(a,uint32(c)+16)
cJ=int32(*_u16(a,uint32(c)+4))
if cJ&2!=0{goto at
}
aR=f2
au:f3= *_i32(a,uint32(c)+8)
cK=base.I32_extend16_s(cJ)
if cK<0{goto av
}
G=cK>>5
aw:if aQ<G{goto ax
}
aS=G
ay:cL=0
f4=m.G0
aT=f4-16
m.G0=aT
*_u16(a,uint32(aT)+14)=uint16(cH)
cM=G-aS
if F<cM{goto az
}
cN=cM
aA:cO=0
if cO<=F{goto aB
}
aU=cO
aC:if aU<=0{I=cL
goto n
}
cP=aU<<1
H=aR+aS<<1
aD:f5=int32(*_u16(a,uint32(H)))
if cH==f5{goto aE
}
cQ=2
cR=cP-cQ
if cR!=0{cP=cR
H=H+cQ
goto aD
}
I=cL
n:m.G0=aT+16
if I!=0{goto aF
}
cS= -1
aG:if cS!= -1{goto aH
}
cT=43
aW=0
f9= *_i32(a,uint32(b)+12)
cU=int32(*_i16(a,uint32(b)+8))
if cU<aW{goto aI
}
J=cU>>5
aJ:ga= *_i32(a,uint32(c)+16)
cV=int32(*_u16(a,uint32(c)+4))
if cV&2!=0{goto aK
}
aX=ga
aL:gb= *_i32(a,uint32(c)+8)
cW=base.I32_extend16_s(cV)
if cW<0{goto aM
}
K=cW>>5
aN:if aW<K{goto aO
}
aY=K
aP:cX=0
gc=m.G0
aZ=gc-16
m.G0=aZ
*_u16(a,uint32(aZ)+14)=uint16(cT)
cY=K-aY
if J<cY{goto aQ
}
cZ=cY
aR:c0=0
if c0<=J{goto aS
}
a0=c0
aT:if a0<=0{N=cX
goto o
}
c1=a0<<1
L=aX+aY<<1
aU:gd=int32(*_u16(a,uint32(L)))
if cT==gd{goto aV
}
c2=2
c3=c1-c2
if c3!=0{c1=c3
L=L+c2
goto aU
}
N=cX
o:m.G0=aZ+16
if N!=0{goto aW
}
c4= -1
aX:if c4!= -1{goto aY
}
c5=45
a2=0
gh= *_i32(a,uint32(b)+12)
c6=int32(*_i16(a,uint32(b)+8))
if c6<a2{goto aZ
}
O=c6>>5
a0:gi= *_i32(a,uint32(c)+16)
c7=int32(*_u16(a,uint32(c)+4))
if c7&2!=0{goto a1
}
a3=gi
a2:gj= *_i32(a,uint32(c)+8)
c8=base.I32_extend16_s(c7)
if c8<0{goto a3
}
P=c8>>5
a4:if a2<P{goto a5
}
a4=P
a6:c9=0
gk=m.G0
a5=gk-16
m.G0=a5
*_u16(a,uint32(a5)+14)=uint16(c5)
da=P-a4
if O<da{goto a7
}
db=da
a8:dc=0
if dc<=O{goto a9
}
a6=dc
ba:if a6<=0{R=c9
goto p
}
dd=a6<<1
Q=a3+a4<<1
bb:gl=int32(*_u16(a,uint32(Q)))
if c5==gl{goto bc
}
de=2
df=dd-de
if df!=0{dd=df
Q=Q+de
goto bb
}
R=c9
p:m.G0=a5+16
if R!=0{goto bd
}
dg= -1
be:if dg!= -1{goto bf
}
dh=36
a8=0
gq= *_i32(a,uint32(b)+12)
di=int32(*_i16(a,uint32(b)+8))
if di<a8{goto bg
}
S=di>>5
bh:gr= *_i32(a,uint32(c)+16)
dj=int32(*_u16(a,uint32(c)+4))
if dj&2!=0{goto bi
}
a9=gr
bj:gs= *_i32(a,uint32(c)+8)
dk=base.I32_extend16_s(dj)
if dk<0{goto bk
}
T=dk>>5
bl:if a8<T{goto bm
}
ba=T
bn:dl=0
gt=m.G0
bb=gt-16
m.G0=bb
*_u16(a,uint32(bb)+14)=uint16(dh)
dm=T-ba
if S<dm{goto bo
}
dn=dm
bp:do=0
if do<=S{goto bq
}
bc=do
br:if bc<=0{V=dl
goto q
}
dp=bc<<1
U=a9+ba<<1
bs:gu=int32(*_u16(a,uint32(U)))
if dh==gu{goto bt
}
dq=2
dr=dp-dq
if dr!=0{dp=dr
U=U+dq
goto bs
}
V=dl
q:m.G0=bb+16
if V!=0{goto bu
}
ds= -1
bv:if ds!= -1{goto bw
}
dt=163
be=0
gy= *_i32(a,uint32(b)+12)
du=int32(*_i16(a,uint32(b)+8))
if du<be{goto bx
}
W=du>>5
by:gz= *_i32(a,uint32(c)+16)
dv=int32(*_u16(a,uint32(c)+4))
if dv&2!=0{goto bz
}
bf=gz
bA:gA= *_i32(a,uint32(c)+8)
dw=base.I32_extend16_s(dv)
if dw<0{goto bB
}
X=dw>>5
bC:if be<X{goto bD
}
bg=X
bE:dx=0
gB=m.G0
bh=gB-16
m.G0=bh
*_u16(a,uint32(bh)+14)=uint16(dt)
dy=X-bg
if W<dy{goto bF
}
dz=dy
bG:dA=0
if dA<=W{goto bH
}
bi=dA
bI:if bi<=0{Z=dx
goto r
}
dB=bi<<1
Y=bf+bg<<1
bJ:gC=int32(*_u16(a,uint32(Y)))
if dt==gC{goto bK
}
dC=2
dD=dB-dC
if dD!=0{dB=dD
Y=Y+dC
goto bJ
}
Z=dx
r:m.G0=bh+16
if Z!=0{goto bL
}
dE= -1
bM:if dE!= -1{goto bN
}
dF=8377
bk=0
gG= *_i32(a,uint32(b)+12)
dG=int32(*_i16(a,uint32(b)+8))
if dG<bk{goto bO
}
aa=dG>>5
bP:gH= *_i32(a,uint32(c)+16)
dH=int32(*_u16(a,uint32(c)+4))
if dH&2!=0{goto bQ
}
bl=gH
bR:gI= *_i32(a,uint32(c)+8)
dI=base.I32_extend16_s(dH)
if dI<0{goto bS
}
ab=dI>>5
bT:if bk<ab{goto bU
}
bm=ab
bV:dJ=0
gJ=m.G0
bn=gJ-16
m.G0=bn
*_u16(a,uint32(bn)+14)=uint16(dF)
dK=ab-bm
if aa<dK{goto bW
}
dL=dK
bX:dM=0
if dM<=aa{goto bY
}
bo=dM
bZ:if bo<=0{ad=dJ
goto s
}
dN=bo<<1
ac=bl+bm<<1
b0:gK=int32(*_u16(a,uint32(ac)))
if dF==gK{goto b1
}
dO=2
dP=dN-dO
if dP!=0{dN=dP
ac=ac+dO
goto b0
}
ad=dJ
s:m.G0=bn+16
if ad!=0{goto b2
}
dQ= -1
b3:if dQ!= -1{goto b4
}
dR=165
bq=0
gO= *_i32(a,uint32(b)+12)
dS=int32(*_i16(a,uint32(b)+8))
if dS<bq{goto b5
}
ae=dS>>5
b6:gP= *_i32(a,uint32(c)+16)
dT=int32(*_u16(a,uint32(c)+4))
if dT&2!=0{goto b7
}
br=gP
b8:gQ= *_i32(a,uint32(c)+8)
dU=base.I32_extend16_s(dT)
if dU<0{goto b9
}
af=dU>>5
ca:if bq<af{goto cb
}
bs=af
cc:dV=0
gR=m.G0
bt=gR-16
m.G0=bt
*_u16(a,uint32(bt)+14)=uint16(dR)
dW=af-bs
if ae<dW{goto cd
}
dX=dW
ce:dY=0
if dY<=ae{goto cf
}
bu=dY
cg:if bu<=0{ah=dV
goto t
}
dZ=bu<<1
ag=br+bs<<1
ch:gS=int32(*_u16(a,uint32(ag)))
if dR==gS{goto ci
}
d0=2
d1=dZ-d0
if d1!=0{dZ=d1
ag=ag+d0
goto ch
}
ah=dV
t:m.G0=bt+16
if ah!=0{goto cj
}
d2= -1
ck:if d2!= -1{goto cl
}
d3=8361
bw=0
gW= *_i32(a,uint32(b)+12)
d4=int32(*_i16(a,uint32(b)+8))
if d4<bw{goto cm
}
ai=d4>>5
cn:gX= *_i32(a,uint32(c)+16)
d5=int32(*_u16(a,uint32(c)+4))
if d5&2!=0{goto co
}
bx=gX
cp:gY= *_i32(a,uint32(c)+8)
d6=base.I32_extend16_s(d5)
if d6<0{goto cq
}
aj=d6>>5
cr:if bw<aj{goto cs
}
by=aj
ct:d7=0
gZ=m.G0
bz=gZ-16
m.G0=bz
*_u16(a,uint32(bz)+14)=uint16(d3)
d8=aj-by
if ai<d8{goto cu
}
d9=d8
cv:ea=0
if ea<=ai{goto cw
}
bA=ea
cx:if bA<=0{al=d7
goto u
}
eb=bA<<1
ak=bx+by<<1
cy:g0=int32(*_u16(a,uint32(ak)))
if d3==g0{goto cz
}
ec=2
ed=eb-ec
if ed!=0{eb=ed
ak=ak+ec
goto cy
}
al=d7
u:m.G0=bz+16
if al!=0{goto cA
}
ee= -1
cB:if ee!= -1{goto cC
}
ef=37
bC=0
g4= *_i32(a,uint32(b)+12)
eg=int32(*_i16(a,uint32(b)+8))
if eg<bC{goto cD
}
am=eg>>5
cE:g5= *_i32(a,uint32(c)+16)
eh=int32(*_u16(a,uint32(c)+4))
if eh&2!=0{goto cF
}
bD=g5
cG:g6= *_i32(a,uint32(c)+8)
ei=base.I32_extend16_s(eh)
if ei<0{goto cH
}
an=ei>>5
cI:if bC<an{goto cJ
}
bE=an
cK:ej=0
g7=m.G0
bF=g7-16
m.G0=bF
*_u16(a,uint32(bF)+14)=uint16(ef)
ek=an-bE
if am<ek{goto cL
}
el=ek
cM:em=0
if em<=am{goto cN
}
bG=em
cO:if bG<=0{ap=ej
goto v
}
en=bG<<1
ao=bD+bE<<1
cP:g8=int32(*_u16(a,uint32(ao)))
if ef==g8{goto cQ
}
eo=2
ep=en-eo
if ep!=0{en=ep
ao=ao+eo
goto cP
}
ap=ej
v:m.G0=bF+16
if ap!=0{goto cR
}
eq= -1
cS:if eq!= -1{goto cT
}
er=8240
bI=0
hc= *_i32(a,uint32(b)+12)
es=int32(*_i16(a,uint32(b)+8))
if es<bI{goto cU
}
aq=es>>5
cV:hd= *_i32(a,uint32(c)+16)
et=int32(*_u16(a,uint32(c)+4))
if et&2!=0{goto cW
}
bJ=hd
cX:he= *_i32(a,uint32(c)+8)
eu=base.I32_extend16_s(et)
if eu<0{goto cY
}
ar=eu>>5
cZ:if bI<ar{goto c0
}
bK=ar
c1:ev=0
hf=m.G0
bL=hf-16
m.G0=bL
*_u16(a,uint32(bL)+14)=uint16(er)
ew=ar-bK
if aq<ew{goto c2
}
ex=ew
c3:ey=0
if ey<=aq{goto c4
}
bM=ey
c5:if bM<=0{at=ev
goto w
}
ez=bM<<1
as=bJ+bK<<1
c6:hg=int32(*_u16(a,uint32(as)))
if er==hg{goto c7
}
eA=2
eB=ez-eA
if eB!=0{ez=eB
as=as+eA
goto c6
}
at=ev
w:m.G0=bL+16
if at!=0{goto c8
}
eC= -1
c9:if eC!= -1{goto da
}
eD=8217
bN=0
hi= *_i32(a,uint32(b)+12)
eE=int32(*_i16(a,uint32(b)+8))
if eE<bN{goto db
}
au=eE>>5
dc:hj= *_i32(a,uint32(c)+16)
eF=int32(*_u16(a,uint32(c)+4))
if eF&2!=0{goto dd
}
bO=hj
de:hk= *_i32(a,uint32(c)+8)
eG=base.I32_extend16_s(eF)
if eG<0{goto df
}
av=eG>>5
dg:if bN<av{goto dh
}
bP=av
di:eH=0
hl=m.G0
bQ=hl-16
m.G0=bQ
*_u16(a,uint32(bQ)+14)=uint16(eD)
eI=av-bP
if au<eI{goto dj
}
eJ=eI
dk:eK=0
if eK<=au{goto dl
}
bR=eK
dm:if bR<=0{ax=eH
goto x
}
eL=bR<<1
aw=bO+bP<<1
dn:hm=int32(*_u16(a,uint32(aw)))
if eD==hm{goto do
}
eM=2
eN=eL-eM
if eN!=0{eL=eN
aw=aw+eM
goto dn
}
ax=eH
x:m.G0=bQ+16
if ax!=0{goto dp
}
eO= -1
dq:if eO== -1{goto b
}
Fn34840(m,7,c,l4)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
b:ho= *_i32(a,uint32(l4))
hp=Fn35521(m,c)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
if 0<ho{goto c
}
eP=g+1
hr= *_i32(a,uint32(b)+76)
if eP<hr{g=eP
goto S
}
N:p=b+84
e=cl+1
bS=0
if e<bS{bW=bS
goto y
}
hu= *_i32(a,uint32(p)+16)
if hu<=e{bW=bS
goto y
}
eQ= *_i32(a,uint32(p))
if eQ!=0{goto dr
}
ay= *_i32(a,uint32(l2)+4)
hx= *_i32(a,uint32(p)+4)
bU= *_i32(a,uint32(hx+e<<2))
if 0<=bU{goto ds
}
hz= *_i32(a,uint32(ay)+12)
r=ay
az=hz+bU&2147483647
g: *_i32(a,uint32(b+132))=az
eS= *_i32(a,uint32(p)+8)
if eS!=0{goto dt
}
hB= *_i32(a,uint32(p)+12)
hC= *_i32(a,uint32(hB+e<<2))
eV=hC
du: *_i32(a,uint32(l2)+12)=eV
bW=1
y:if bW!=0{cl=e
goto M
}
i:s=b+108
f=cb+1
bX=0
if f<bX{b1=bX
goto z
}
hD= *_i32(a,uint32(s)+16)
if hD<=f{b1=bX
goto z
}
eW= *_i32(a,uint32(s))
if eW!=0{goto dv
}
aA= *_i32(a,uint32(l2)+4)
hG= *_i32(a,uint32(s)+4)
bZ= *_i32(a,uint32(hG+f<<2))
if 0<=bZ{goto dw
}
hI= *_i32(a,uint32(aA)+12)
u=aA
aB=hI+bZ&2147483647
h: *_i32(a,uint32(b+132))=aB
eY= *_i32(a,uint32(s)+8)
if eY!=0{goto dx
}
hK= *_i32(a,uint32(s)+12)
hL= *_i32(a,uint32(hK+f<<2))
e1=hL
dy: *_i32(a,uint32(l2)+12)=e1
b1=1
z:if b1!=0{cb=f
goto G
}
c:m.G0=b+144
return
A:base.Wasm_trap_unreachable()
for{}
a:return
C:j= *_i32(a,uint32(l2)+4)
b4= *_i32(a,uint32(j)+20)
aC=int32(*_u16(a,uint32(b3+0)))
if!(aC<b4){fb= *_i32(a,uint32(j)+12)
k=j
w=fb+aC-b4
goto d
}
fa= *_i32(a,uint32(j)+4)
k=j
w=fa+aC
goto d
D:fd= *_i32(a,uint32(v)+4)
k=v
w=fd+aD
goto d
E:aE=int32(*_u16(a,uint32(b6+0)))
b7= *_i32(a,uint32(k)+32)
if b7<=aE{goto dz
}
b8=aE
dA:b9=b8|1610612736
goto F
dz:ff= *_i32(a,uint32(k)+28)
b8=ff+(aE-b7)
goto dA
I:n= *_i32(a,uint32(l2)+4)
ce= *_i32(a,uint32(n)+20)
aF=int32(*_u16(a,uint32(cd+0)))
if!(aF<ce){fq= *_i32(a,uint32(n)+12)
o=n
y=fq+aF-ce
goto e
}
fp= *_i32(a,uint32(n)+4)
o=n
y=fp+aF
goto e
J:fs= *_i32(a,uint32(x)+4)
o=x
y=fs+aG
goto e
K:aH=int32(*_u16(a,uint32(cg+0)))
ch= *_i32(a,uint32(o)+32)
if ch<=aH{goto dB
}
ci=aH
dC:cj=ci|1610612736
goto L
dB:fu= *_i32(a,uint32(o)+28)
ci=fu+(aH-ch)
goto dC
O:cn=28250708
goto P
Q:co=28250712
goto R
Z:hs=Fn35521(m,c)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
goto c
T:aJ=int32(*_u16(a,uint32(cp+g<<1)))
cq= *_i32(a,uint32(l2)+4)
cr= *_i32(a,uint32(cq)+32)
if cr<=aJ{goto dD
}
cs=aJ
dE:ct=cs|1610612736
goto U
dD:fE= *_i32(a,uint32(cq)+28)
cs=fE+(aJ-cr)
goto dE
V:fM=2
*_u16(a,uint32(c)+4)=uint16(fM)
goto l
W:if d!= -1{h=d
A=8
goto k
}
fP=Fn35766(m,z)
a=m.M
fQ=int32(*_u16(a,uint32(c)+4))
h=fP
A=fQ
goto k
f:fO=1
*_u16(a,uint32(c)+4)=uint16(fO)
*_i64(a,uint32(c)+12)=0
goto l
X:cu=A&31|h<<5
goto Y
aa:B=fT
goto ab
ac:aL=b+10
goto ad
ae:C=fV
goto af
ag:aM=aK
goto ah
ai:cB=B
goto aj
ak:aO=cB
goto al
an:E=D
goto m
ao:cG=(E-aL)>>1
goto ap
aq:aP=Fn34278(m,152)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
if aP!=0{goto dF
}
dG: *_i32(a,uint32(co))=aP
goto b
dF:fZ=Fn35481(m,aP,c,l4)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
goto dG
ar:F=f1
goto as
at:aR=b+10
goto au
av:G=f3
goto aw
ax:aS=aQ
goto ay
az:cN=F
goto aA
aB:aU=cN
goto aC
aE:I=H
goto n
aF:cS=(I-aR)>>1
goto aG
aH:aV=Fn34278(m,152)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
if aV!=0{goto dH
}
dI: *_i32(a,uint32(cn))=aV
goto b
dH:f7=Fn35481(m,aV,c,l4)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
goto dI
aI:J=f9
goto aJ
aK:aX=b+10
goto aL
aM:K=gb
goto aN
aO:aY=aW
goto aP
aQ:cZ=J
goto aR
aS:a0=cZ
goto aT
aV:N=L
goto o
aW:c4=(N-aX)>>1
goto aX
aY:a1=Fn34278(m,152)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
if a1!=0{goto dJ
}
dK: *(*int32)(unsafe.Add(a,_consts[135]))=a1
goto b
dJ:gf=Fn35481(m,a1,c,l4)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
goto dK
aZ:O=gh
goto a0
a1:a3=b+10
goto a2
a3:P=gj
goto a4
a5:a4=a2
goto a6
a7:db=O
goto a8
a9:a6=db
goto ba
bc:R=Q
goto p
bd:dg=(R-a3)>>1
goto be
bf:a7=Fn34278(m,152)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
if a7!=0{goto dL
}
dM: *(*int32)(unsafe.Add(a,_consts[136]))=a7
goto b
dL:gn=Fn35481(m,a7,c,l4)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
goto dM
bg:S=gq
goto bh
bi:a9=b+10
goto bj
bk:T=gs
goto bl
bm:ba=a8
goto bn
bo:dn=S
goto bp
bq:bc=dn
goto br
bt:V=U
goto q
bu:ds=(V-a9)>>1
goto bv
bw:bd=Fn34278(m,152)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
if bd!=0{goto dN
}
dO: *(*int32)(unsafe.Add(a,_consts[137]))=bd
goto b
dN:gw=Fn35481(m,bd,c,l4)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
goto dO
bx:W=gy
goto by
bz:bf=b+10
goto bA
bB:X=gA
goto bC
bD:bg=be
goto bE
bF:dz=W
goto bG
bH:bi=dz
goto bI
bK:Z=Y
goto r
bL:dE=(Z-bf)>>1
goto bM
bN:bj=Fn34278(m,152)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
if bj!=0{goto dP
}
dQ: *(*int32)(unsafe.Add(a,_consts[138]))=bj
goto b
dP:gE=Fn35481(m,bj,c,l4)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
goto dQ
bO:aa=gG
goto bP
bQ:bl=b+10
goto bR
bS:ab=gI
goto bT
bU:bm=bk
goto bV
bW:dL=aa
goto bX
bY:bo=dL
goto bZ
b1:ad=ac
goto s
b2:dQ=(ad-bl)>>1
goto b3
b4:bp=Fn34278(m,152)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
if bp!=0{goto dR
}
dS: *(*int32)(unsafe.Add(a,_consts[139]))=bp
goto b
dR:gM=Fn35481(m,bp,c,l4)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
goto dS
b5:ae=gO
goto b6
b7:br=b+10
goto b8
b9:af=gQ
goto ca
cb:bs=bq
goto cc
cd:dX=ae
goto ce
cf:bu=dX
goto cg
ci:ah=ag
goto t
cj:d2=(ah-br)>>1
goto ck
cl:bv=Fn34278(m,152)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
if bv!=0{goto dT
}
dU: *(*int32)(unsafe.Add(a,_consts[140]))=bv
goto b
dT:gU=Fn35481(m,bv,c,l4)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
goto dU
cm:ai=gW
goto cn
co:bx=b+10
goto cp
cq:aj=gY
goto cr
cs:by=bw
goto ct
cu:d9=ai
goto cv
cw:bA=d9
goto cx
cz:al=ak
goto u
cA:ee=(al-bx)>>1
goto cB
cC:bB=Fn34278(m,152)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
if bB!=0{goto dV
}
dW: *(*int32)(unsafe.Add(a,_consts[141]))=bB
goto b
dV:g2=Fn35481(m,bB,c,l4)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
goto dW
cD:am=g4
goto cE
cF:bD=b+10
goto cG
cH:an=g6
goto cI
cJ:bE=bC
goto cK
cL:el=am
goto cM
cN:bG=el
goto cO
cQ:ap=ao
goto v
cR:eq=(ap-bD)>>1
goto cS
cT:bH=Fn34278(m,152)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
if bH!=0{goto dX
}
dY: *(*int32)(unsafe.Add(a,_consts[142]))=bH
goto b
dX:ha=Fn35481(m,bH,c,l4)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
goto dY
cU:aq=hc
goto cV
cW:bJ=b+10
goto cX
cY:ar=he
goto cZ
c0:bK=bI
goto c1
c2:ex=aq
goto c3
c4:bM=ex
goto c5
c7:at=as
goto w
c8:eC=(at-bJ)>>1
goto c9
da:Fn34840(m,14,c,l4)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
goto b
db:au=hi
goto dc
dd:bO=b+10
goto de
df:av=hk
goto dg
dh:bP=bN
goto di
dj:eJ=au
goto dk
dl:bR=eJ
goto dm
do:ax=aw
goto x
dp:eO=(ax-bO)>>1
goto dq
dr:q= *_i32(a,uint32(l2)+4)
eR= *_i32(a,uint32(q)+20)
bT=int32(*_u16(a,uint32(eQ+e<<1)))
if!(bT<eR){hw= *_i32(a,uint32(q)+12)
r=q
az=hw+bT-eR
goto g
}
hv= *_i32(a,uint32(q)+4)
r=q
az=hv+bT
goto g
ds:hy= *_i32(a,uint32(ay)+4)
r=ay
az=hy+bU
goto g
dt:bV=int32(*_u16(a,uint32(eS+e<<1)))
eT= *_i32(a,uint32(r)+32)
if eT<=bV{goto dZ
}
eU=bV
d0:eV=eU|1610612736
goto du
dZ:hA= *_i32(a,uint32(r)+28)
eU=hA+(bV-eT)
goto d0
dv:t= *_i32(a,uint32(l2)+4)
eX= *_i32(a,uint32(t)+20)
bY=int32(*_u16(a,uint32(eW+f<<1)))
if!(bY<eX){hF= *_i32(a,uint32(t)+12)
u=t
aB=hF+bY-eX
goto h
}
hE= *_i32(a,uint32(t)+4)
u=t
aB=hE+bY
goto h
dw:hH= *_i32(a,uint32(aA)+4)
u=aA
aB=hH+bZ
goto h
dx:b0=int32(*_u16(a,uint32(eY+f<<1)))
eZ= *_i32(a,uint32(u)+32)
if eZ<=b0{goto d1
}
e0=b0
d2:e1=e0|1610612736
goto dy
d1:hJ= *_i32(a,uint32(u)+28)
e0=hJ+(b0-eZ)
goto d2
}
func Fn37573(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var N,a0,O,a1,a2,a3,a4,d,f,x,b,P,i,y,j,Q int32
var R,S,T,U,V,W,X,Y,g,Z,aa,ab,c,ac,ad,l int32
var n,ae,af,ag,ah,ai,aj,e,ak,al,z,am,an,ao,ap,aq int32
var A,ar,s,as,at,au,av,B,aw,ax,ay,az,aA,aB,aC,aD int32
var aE,aF,aG,o,aH,p,aI,aJ,C,D,E,aK,t,aL,aM,aN int32
var aO,F,u,k,G,v,H,q,r,I,aP,J,aQ,w,aR,h int32
var aS,K,aT,aU,aV,aW,aX,L,aY,aZ,a5,a6,a7 int32
var a8 int64
N=7
a0= *_i32(a,uint32(l0)+484)
if uint32(a0)<uint32(N){O=N
}else{O=10
}
*_i32(a,uint32(l0)+484)=O
a1=int32(*_u8(a,uint32(l0)+2704))
Fn37572(m,l0,l0+28932,l1,l3,a1)
a=m.M
if uint32(l2)<=8191{a2=int32(*_u8(a,uint32(l2)+uint32(_consts[143])))
d=a2
}else{if uint32(l2)<=33554431{a3=int32(*_u8(a,uint32(int32(uint32(l2)>>12))+uint32(_consts[143])))
d=a3+24
}else{a4=int32(*_u8(a,uint32(int32(uint32(l2)>>24))+uint32(_consts[143])))
d=a4+48
}
}
f= *_i32(a,uint32(l0)+32)
x=f+6
*_i32(a,uint32(l0)+32)=x
b=l0+40
P=2
i=f<<(uint(P)%32)
y=5
j=1
Q=int32(uint32(d)>>(uint(y)%32))&j
*_i32(a,uint32(b+i))=Q
R=4
S=i+R
T=int32(uint32(d)>>(uint(R)%32))&j
*_i32(a,uint32(b+S))=T
U=i+8
V=int32(uint32(d)>>3)&j
*_i32(a,uint32(b+U))=V
W=i+12
X=int32(uint32(d)>>(uint(P)%32))&j
*_i32(a,uint32(b+W))=X
Y=i+16
g=int32(uint32(d)>>(uint(j)%32))
Z=g&j
*_i32(a,uint32(b+Y))=Z
aa=i+20
ab=d&j
*_i32(a,uint32(b+aa))=ab
c=l0+252
if uint32(y)<=uint32(l3){ac=y
}else{ac=l3
}
ad=l0+ac<<7
*_i32(a,uint32(c+i))=ad+27906
l=ad+27904
n=1
ae=4
af=Q<<(uint(n)%32)|ae
*_i32(a,uint32(c+S))=l+af
ag=(af|T)<<(uint(n)%32)
*_i32(a,uint32(c+U))=l+ag
ah=(ag|V)<<(uint(n)%32)
*_i32(a,uint32(c+W))=l+ah
ai=ah|X
*_i32(a,uint32(c+Y))=l+ai<<(uint(n)%32)
*_i32(a,uint32(c+aa))=l+Z<<(uint(n)%32)+ai<<2
if uint32(d)<uint32(ae){}else{aj=(ab|2)<<(uint(g-1)%32)
e=l2-aj
if uint32(d)<=13{ak=2
al=x<<(uint(ak)%32)
z=1
am=e&z
*_i32(a,uint32(b+al))=am
an=l0+aj<<(uint(z)%32)-d<<(uint(z)%32)
*_i32(a,uint32(al+c))=an+28672
ao=f+7
if g==ak{o=ao
}else{ap=2
aq=ao<<(uint(ap)%32)
A=1
ar=int32(uint32(e)>>(uint(A)%32))&A
*_i32(a,uint32(b+aq))=ar
s=an+28670
as=am|ap
*_i32(a,uint32(aq+c))=s+as<<(uint(A)%32)
at=f+8
if g==3{o=at
}else{au=2
av=at<<(uint(au)%32)
B=1
aw=int32(uint32(e)>>(uint(au)%32))&B
*_i32(a,uint32(b+av))=aw
ax=(as<<(uint(B)%32)|ar)<<(uint(B)%32)
*_i32(a,uint32(av+c))=s+ax
ay=f+9
if g==4{o=ay
}else{az=ay<<2
aA=1
aB=int32(uint32(e)>>3)&aA
*_i32(a,uint32(b+az))=aB
aC=ax|aw
*_i32(a,uint32(az+c))=s+aC<<(uint(aA)%32)
aD=f+10
if g==5{o=aD
}else{aE=2
aF=aD<<(uint(aE)%32)
aG=1
*_i32(a,uint32(b+aF))=int32(uint32(e)>>4)&aG
*_i32(a,uint32(aF+c))=s+aC<<(uint(aE)%32)+aB<<(uint(aG)%32)
o=f+11
}
}
}
}
*_i32(a,uint32(l0)+32)=o
}else{aH=g-6
p=int32(uint32(e)>>4)
aI=g-5
aJ=aI&3
if aJ!=0{C=aH
D=f<<2+l0- -64
E=f+5
aK=aJ
for{t=1
*_i32(a,uint32(D))=int32(uint32(p)>>(uint(C)%32))&t|2
aL=C-t
aM=E+t
aN=aK-t
if aN!=0{C=aL
D=D+4
E=aM
aK=aN
continue
}
break
break
}
aO=aM
F=aL+1
u=E+2
}else{aO=g
F=aI
u=x
}
if 3<=uint32(aH){k=u<<2+l0+40
G=0
for{v=G+F
H=4
q=1
r=2
*_i32(a,uint32(k+12))=int32(uint32(p)>>(uint(v-H)%32))&q|r
*_i32(a,uint32(k+8))=int32(uint32(p)>>(uint(v-3)%32))&q|r
*_i32(a,uint32(k+H))=int32(uint32(p)>>(uint(v-r)%32))&q|r
*_i32(a,uint32(k))=int32(uint32(p)>>(uint(v-q)%32))&q|r
I=G-H
if F+I!=0{k=k+16
G=I
continue
}
break
break
}
aP=u-I
J=aP-1
aQ=aP
}else{J=aO
aQ=u
}
w=2
aR=aQ<<(uint(w)%32)
h=1
aS=e&h
*_i32(a,uint32(b+aR))=aS
*_i32(a,uint32(aR+c))=l0+28902
K=J<<(uint(w)%32)
aT=K+8
aU=int32(uint32(e)>>(uint(h)%32))&h
*_i32(a,uint32(b+aT))=aU
aV=K+12
aW=int32(uint32(e)>>(uint(w)%32))&h
*_i32(a,uint32(b+aV))=aW
aX=K+16
*_i32(a,uint32(b+aX))=int32(uint32(e)>>3)&h
*_i32(a,uint32(l0)+32)=J+5
L=l0+28900
aY=aS<<(uint(h)%32)|4
*_i32(a,uint32(aT+c))=L+aY
aZ=aY|aU
*_i32(a,uint32(c+aV))=L+aZ<<(uint(h)%32)
a5= *_i32(a,uint32(l0)+uint32(_consts[144]))
*_i32(a,uint32(l0)+uint32(_consts[144]))=a5+h
*_i32(a,uint32(c+aX))=L+aZ<<(uint(w)%32)+aW<<(uint(h)%32)
}
}
a6= *_i32(a,uint32(l0)+496)
*_i32(a,uint32(l0)+500)=a6
a8= *_i64(a,uint32(l0)+488)
*_i64(a,uint32(l0)+492)=a8
*_i32(a,uint32(l0)+488)=l2
a7= *_i32(a,uint32(l0)+uint32(_consts[145]))
*_i32(a,uint32(l0)+uint32(_consts[145]))=a7+1
return
}
func Fn37666(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,B,j,C,k,D,E,F,l,d,G,H,I,J,n,K int32
var ay,L,o,N,O,P,e,p,Q,f,R,q,S,r,T,U int32
var V,W,X,g,h,Y,s,Z,aa,t,ab,ac,u,ad,ae,v int32
var af,ag,w,ah,ai,aj,b,x,y,ak,al,z,am,an int32
var ao,ap,aq,ar,as,at,au,i,c,av,aw,ax int64
A= -1
B= *_i32(a,uint32(l1)+20)
j=A<<(uint(B)%32)
C= *_i32(a,uint32(l1)+16)
k= *_i32(a,uint32(l1)+12)
D=C+k
if 23<uint32(D){goto a
}
E=1
F=int32(768)<<(uint(D)%32)
if uint32(F)<=uint32(E){goto b
}
l=F
c:d=l0
G=l& -256
d:ao=288234774265332736
*_i64(a,uint32(d))=ao
H=8
*_i64(a,uint32(d+H))=ao
I=d+16
J=G-H
if J!=0{d=I
G=J
goto d
}
if l&1==0{goto a
}
n=I
K=1
e:ay=1024
*_u16(a,uint32(n))=uint16(ay)
L=K-1
if L!=0{n=n+2
K=L
goto e
}
a: *_i32(a,uint32(l0)+uint32(_consts[146]))=k
ap=0
*_i64(a,uint32(l0)+uint32(_consts[147]))=ap
*_i64(a,uint32(l0)+uint32(_consts[148]))=ap
o=0
*_i32(a,uint32(l0)+uint32(_consts[149]))=o
*_i32(a,uint32(l0)+uint32(_consts[150]))=int32(int64(j)^int64(A))
*_i32(a,uint32(l0)+uint32(_consts[151]))=5
*_i64(a,uint32(l0)+uint32(_consts[152]))=4294967295
N=256
*_i32(a,uint32(l0)+uint32(_consts[153]))=N<<(uint(C)%32)-int32(uint32(N)>>(uint(k)%32))
O=o-j
P=O&3
e=l0
p=o
f:Q=0
if uint32(j)<=4294967292{goto g
}
S=Q
h:r=S<<1
T=P
i:U=r+e
V=1024
*_u16(a,uint32(U)+uint32(_consts[155]))=uint16(V)
*_u16(a,uint32(U)+uint32(_consts[154]))=uint16(V)
W=T-1
if W!=0{r=r+2
T=W
goto i
}
j:X=1
g=p<<(uint(X)%32)
h=1024
*_u16(a,uint32(l0+24984+g))=uint16(h)
*_u16(a,uint32(g+(l0+24960)))=uint16(h)
*_u16(a,uint32(g+(l0+25008)))=uint16(h)
*_u16(a,uint32(g+(l0+25032)))=uint16(h)
Y=p+X
if Y!=12{e=e+32
p=Y
goto f
}
s= -128
k:Z=l0+s
ar=288234774265332736
*_i64(a,uint32(Z)+uint32(_consts[156]))=ar
*_i64(a,uint32(Z)+uint32(_consts[157]))=ar
aa=s+16
if aa!=0{s=aa
goto k
}
t= -128
l:ab=l0+t
as=288234774265332736
*_i64(a,uint32(ab)+uint32(_consts[158]))=as
*_i64(a,uint32(ab)+uint32(_consts[159]))=as
ac=t+16
if ac!=0{t=ac
goto l
}
u= -128
m:ad=l0+u
at=288234774265332736
*_i64(a,uint32(ad)+uint32(_consts[160]))=at
*_i64(a,uint32(ad)+uint32(_consts[161]))=at
ae=u+16
if ae!=0{u=ae
goto m
}
v= -128
n:af=l0+v
au=288234774265332736
*_i64(a,uint32(af)+uint32(_consts[162]))=au
*_i64(a,uint32(af)+uint32(_consts[163]))=au
ag=v+16
if ag!=0{v=ag
goto n
}
w= -228
o:ah=l0+w
*_i32(a,uint32(ah)+uint32(_consts[164]))=67109888
*_i64(a,uint32(ah)+uint32(_consts[165]))=288234774265332736
ai=w+12
if ai!=0{w=ai
goto o
}
aj=67109888
*_i32(a,uint32(l0)+uint32(_consts[166]))=aj
*_i32(a,uint32(l0)+uint32(_consts[167]))=aj
i=288234774265332736
*_i64(a,uint32(l0)+uint32(_consts[168]))=i
*_i64(a,uint32(l0)+uint32(_consts[169]))=i
*_i64(a,uint32(l0)+uint32(_consts[164]))=i
*_i64(a,uint32(l0)+uint32(_consts[165]))=i
b=l0
x=1
p:c=288234774265332736
*_i64(a,uint32(b)+uint32(_consts[170]))=c
*_i64(a,uint32(b)+uint32(_consts[171]))=c
*_i64(a,uint32(b)+uint32(_consts[172]))=c
*_i64(a,uint32(b)+uint32(_consts[173]))=c
*_i64(a,uint32(b)+uint32(_consts[174]))=c
*_i64(a,uint32(b)+uint32(_consts[175]))=c
*_i64(a,uint32(b)+uint32(_consts[176]))=c
*_i64(a,uint32(b)+uint32(_consts[177]))=c
if int32(uint32(x)>>(uint(B)%32))==0{b=b+16
x=x+1
goto p
}
y= -512
q:ak=l0+y
av=288234774265332736
*_i64(a,uint32(ak)+uint32(_consts[178]))=av
*_i64(a,uint32(ak)+uint32(_consts[166]))=av
al=y+16
if al!=0{y=al
goto q
}
z= -512
r:am=l0+z
aw=288234774265332736
*_i64(a,uint32(am)+uint32(_consts[151]))=aw
*_i64(a,uint32(am)+uint32(_consts[152]))=aw
an=z+16
if an!=0{z=an
goto r
}
ax=0
*_i64(a,uint32(l0)+uint32(_consts[179]))=ax
*_i32(a,uint32(l0)+uint32(_consts[180]))=1
*_i64(a,uint32(l0)+uint32(_consts[181]))=ax
*_i32(a,uint32(l0)+uint32(_consts[182]))=0
return
b:l=E
goto c
g:f=e
R=Q
s:aq=288234774265332736
*_i64(a,uint32(f)+uint32(_consts[154]))=aq
*_i64(a,uint32(f)+uint32(_consts[155]))=aq
q=R+4
if O&-4!=q{f=f+8
R=q
goto s
}
if P==0{goto j
}
S=q
goto h
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
