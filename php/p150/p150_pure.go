//go:build !arm64 && !amd64

package p150
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p149"
"unsafe"
)
func Fn174(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,bj,d,ab,ac,bk,u,bl,bm,ad,ae,bn,o,v,w,af int32
var ag,ah,bo,bp,ai,aj,ak,al,am,an,ao,bq,br,x,bs,ap int32
var bt,aq,y,bu,i,bv,bw,bx,by,f,b,bz,bA,bB,bC,bD int32
var j,bE,ar,bF,bG,bH,bI,h,bJ,as,bK,at,bL,z,au,av int32
var A,aw,ax,bM,ay,az,bN,bO,bP,bQ,bR,k,B,p,aA,q int32
var C,aB,aC,aD,aE,aF,bS,aG,D,bT,aH,E,F,g,aI,aJ int32
var G,bU,bV,aK,H,bW,aL,I,bX,aM,J,bY,bZ,aN,K,L int32
var b0,b1,b2,b3,aO,b4,b5,aP,b6,aQ,b7,b8,b9,ca,cb,cc int32
var c,aR,cd,ce,aS,cf int32
var cg,ch,aT,aU,aV,aW,aX,ci,e,aY,aZ,r,cj,ck,s,cl int64
var cm,cn,co,a0,a1,l,n,cp,N,O,a2,a3,P,a4,a5,cq int64
var a6,cr,a7,a8,a9,Q,cs,ct,R,S,T,cu,U,ba,bb,bc int64
var bd,V,cv,cw,W,X,cx,Y,be,bf,bg,Z,cy,cz,cA,cB int64
var cC,aa,cD,cE,cF,cG,cH,cI,cJ,bh,bi,cK,cL int64
_,_=bv,bN
t=0
bj=m.G0
d=bj-32
m.G0=d
*_i32(a,uint32(d)+4)=t
ab= *_i32(a,uint32(l0)+28)
if uint32(ab-3)<=4294967293{goto t
}
u=l0+48
bl=int32(*_u8(a,uint32(l0)+56))
if bl==6{goto u
}
ad=1
ae=Fn11520(m,u,ad)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
if ae!=0{o=ae
goto e
}
ai=u
aj=4
ak=ad
v:al=9
am=ai
an=aj
ao=ak
w:Fn11503(m,al,ao,0,an,am)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
c:m.G0=d+32
return
f:bx=int32(*_i8(a,uint32(o)+20))
by=m.G0
f=by-32
m.G0=f
b=Fn368(m)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
bA=Fn166(m)
a=m.M
bB=m.ExcPending
if bB!=0{goto b
}
*_i32(a,uint32(b)+216)=3
*_i32(a,uint32(b)+64)=bA
Fn391(m,b,aX)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
bD= *_i32(a,uint32(b)+216)
switch bD-1{case 0:goto x
case 1:goto y
default:}
ci= *_i64(a,uint32(b)+176)
bP= *_i32(a,uint32(b)+64)
bQ=Fn359(m,ci,bP)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
k=bQ
g:e= *_i64(a,uint32(b))
aY= *_i64(a,uint32(b)+8)
aZ= *_i64(a,uint32(b)+16)
B=f+24
p=f+16
aA=0
r=e&3
if r!=0{q=aA
goto h
}
cj=base.I64_rem_s(e,int64(100))
if cj!=0{q=1
goto h
}
ck=base.I64_rem_s(e,int64(400))
q=base.B2i32(ck==0)
h:s=e-1
if s&3!=0{C=aA
goto i
}
cl=base.I64_rem_s(s,int64(100))
if cl!=0{C=1
goto i
}
cm=base.I64_rem_s(s,int64(400))
C=base.B2i32(cm==0)
i:if r!=0{goto z
}
aB=9854112
a0=base.I64_rem_s(e,int64(400))
if a0==0{goto A
}
aC=9854176
B:a1=base.I64_rem_s(e,int64(100))
if a1!=0{goto C
}
aD=aC
D:l=a1
n=a0
aE=aD
E:aF=base.I32_wrap_i64(aY)
bS= *_i32(a,uint32(aE+aF<<2))
if r==0{goto F
}
G:D=9854432
j:cp=int64(*_i32(a,uint32(D)+4))
N=63
O=l>>(uint(N)%64)&100+l
a2=int64(uint64(O)>>2)
bT=base.I32_div_u_s(base.I32_wrap_i64(n>>(uint(N)%64)&400+n)&65535,int32(100))
a3=base.I64_extend_i32_u(bT<<1)
P=7
a4=base.I64_rem_s(cp+(a2+O-a3)+P,P)
a5=a4>>(uint(N)%64)&P+a4
if r==0{goto H
}
I:E=9854432
k:F=base.B2i32(2<aY)&q+(bS+base.I32_wrap_i64(aZ))
cq=int64(*_i32(a,uint32(E+aF<<2)))
a6=base.I64_rem_s(cq+(O+aZ+a2-a3)+6,int64(7))
if a5==0{goto J
}
g=base.I32_wrap_i64(a5)
K:if g<5{goto l
}
if 8-g<F{goto l
}
*_i64(a,uint32(p))=s
aI=0
if base.B2i32(C&base.B2i32(g==6)==aI)&base.B2i32(g!=5)==aI{goto L
}
*_i64(a,uint32(B))=52
m:cr= *_i64(a,uint32(p))
if e==cr{goto M
}
N:switch bx-66{case 0:goto O
default:aR=0
case 5,6:goto P
case 7:goto Q
case 10:goto R
case 12:goto S
case 19:goto T
case 21:goto U
case 23:goto V
case 24:goto W
case 34,40:goto X
case 37,38:goto Y
case 39:goto Z
case 43,44:goto aa
case 45:goto ab
case 49:goto ac
case 50:goto ad
case 53:goto ae
case 55:goto af
case 56:goto ag
}
ah:Fn377(m,k)
a=m.M
cd=m.ExcPending
if cd!=0{goto b
}
Fn369(m,b)
a=m.M
ce=m.ExcPending
if ce!=0{goto b
}
m.G0=f+32
if aR==0{goto ai
}
*_i32(a,uint32(l1)+8)=4
cL=int64(*_i32(a,uint32(d)+4))
*_i64(a,uint32(l1))=cL
goto c
aj:aq=16
y=d+aq
bu=m.G0
i=bu-aq
m.G0=i
if y!=0{goto ak
}
al:m.G0=i+16
aW= *_i64(a,uint32(d)+16)
*_i64(a,uint32(d)+8)=aW
aX=aW
goto f
n:ap=0
Fn10898(m,ap,2,8683638,ap)
a=m.M
bt=m.ExcPending
if bt!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto c
o:ch= *_i64(a,uint32(d)+8)
aX=ch
goto f
d:bs= *_i32(a,uint32(o)+16)
if bs!=1{goto n
}
if x!=0{goto aj
}
goto o
am:br= *_i32(a,uint32(o)+16)
if br==1{goto o
}
goto n
t:ac=1
Fn11502(m,ac,2)
a=m.M
bk=m.ExcPending
if bk==0{al=ac
am=t
an=0
ao=t
goto w
}
b:return
e:v=1
if ab==v{x=v
goto d
}
w=l0- -64
af=int32(*_u8(a,uint32(l0)+72))
if af!=4{goto an
}
cg= *_i64(a,uint32(w))
*_i64(a,uint32(d)+8)=cg
x=0
goto d
u:bm= *_i32(a,uint32(u))
o=bm
goto e
ao:ah=2
bo=Fn11526(m,w,d+8,ah)
a=m.M
bp=m.ExcPending
if bp!=0{goto b
}
if bo!=0{goto am
}
ai=w
aj=ag
ak=ah
goto v
an:ag=1
if af!=ag{goto ao
}
*_i64(a,uint32(d)+8)=0
x=v
goto d
ak: *_i64(a,uint32(i)+8)=0
bv=Fn37745(m,0,1000,i+8)
a=m.M
aT= *_i64(a,uint32(i)+8)
aU=1000000000
aV=base.I64_div_u_s(aT,aU)
*_i64(a,uint32(y))=aV
bw=base.I32_div_u_s(base.I32_wrap_i64(aT-aV*aU),int32(1000))
*_i64(a,uint32(y)+8)=base.I64_extend_i32_u(bw)
goto al
x:h=Fn376(m)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
*_i32(a,uint32(h)+4)=0
as= *_i32(a,uint32(b)+68)
*_i32(a,uint32(h)+8)=as
bK= *_i32(a,uint32(b)+56)
*_i32(a,uint32(h))=bK+as*3600
at=Fn11435(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto b
}
*_i32(a,uint32(h)+12)=at
z= *_i32(a,uint32(h))
if z<0{goto ap
}
au=43
aq: *_i32(a,uint32(f))=au
av=3600
A=base.I32_div_s(z,av)
aw=31
ax=A>>(uint(aw)%32)
*_i32(a,uint32(f)+4)=A^ax-ax
bM=base.I32_div_s(base.I32_extend16_s(z-A*av),int32(60))
ay=base.I32_extend16_s(bM)
az=ay>>(uint(aw)%32)
*_i32(a,uint32(f)+8)=ay^az-az
bN=Fn11088(m,at,9,9091342,f)
a=m.M
bO=m.ExcPending
if bO!=0{goto b
}
k=h
goto g
y:j=Fn376(m)
a=m.M
bE=m.ExcPending
if bE!=0{goto b
}
*_i32(a,uint32(j)+4)=0
ar= *_i32(a,uint32(b)+68)
*_i32(a,uint32(j)+8)=ar
bF= *_i32(a,uint32(b)+56)
*_i32(a,uint32(j))=bF+ar*3600
bG= *_i32(a,uint32(b)+60)
bH=Fn11471(m,bG)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
*_i32(a,uint32(j)+12)=bH
k=j
goto g
ap:au=45
goto aq
z:cn=base.I64_rem_s(e,int64(100))
co=base.I64_rem_s(e,int64(400))
l=cn
n=co
aE=9854176
goto E
A:aC=aB
goto B
C:aD=aB
goto D
F:aG=9854368
if l!=0{D=aG
goto j
}
if n==0{D=aG
goto j
}
goto G
H:aH=9854368
if l!=0{E=aH
goto k
}
if n==0{E=aH
goto k
}
goto I
l: *_i64(a,uint32(p))=e
goto m
J:g=7
goto K
L: *_i64(a,uint32(B))=53
goto m
M:if q!=0{goto ar
}
aJ=365
as:a7=a6>>63&7+a6
if a7==0{goto at
}
G=base.I32_wrap_i64(a7)
au:if aJ-F<4-G{goto av
}
bU=base.I32_div_s(g+F-G+6,int32(7))
a9=base.I64_extend_i32_s(bU)-base.I64_extend_i32_u(base.B2i32(4<g))
aw: *_i64(a,uint32(B))=a9
goto N
ar:aJ=367
goto as
at:G=7
goto au
av:a8=1
*_i64(a,uint32(p))=e+a8
a9=a8
goto aw
a: *_i32(a,uint32(d+4))=c
aR=1
goto ah
T:cc= *_i32(a,uint32(b)+176)
c=cc
goto a
W:cb= *_i32(a,uint32(k))
c=cb
goto a
Q:ca= *_i32(a,uint32(k)+8)
c=ca
goto a
ac:b9= *_i32(a,uint32(b)+40)
c=b9
goto a
Z:b8= *_i32(a,uint32(b)+32)
c=b8
goto a
P:b7= *_i32(a,uint32(b)+24)
c=b7
goto a
Y:aP=12
bi= *_i64(a,uint32(b)+24)
b6=base.I32_rem_s(base.I32_wrap_i64(bi),aP)
cK=base.I64_rem_s(bi,int64(12))
if cK==0{goto ax
}
aQ=b6
ay:c=aQ
goto a
O:cJ= *_i64(a,uint32(b)+176)
bh=base.I64_rem_s(cJ,int64(86400))
if bh< -3600{goto az
}
aO=36000
aA:b4=base.I32_div_s(base.I32_wrap_i64(bh)*10+aO,int32(864))
b5=base.I32_rem_s(base.I32_extend16_s(b4),int32(1000))
c=b5
goto a
ab:b3= *_i32(a,uint32(f)+16)
c=b3
goto a
V:b2= *_i32(a,uint32(b))
c=b2
goto a
af:cH= *_i64(a,uint32(b))
cI=base.I64_rem_s(cH,int64(100))
c=base.I32_wrap_i64(cI)
goto a
R:L= *_i32(a,uint32(b))
if L&3!=0{c=0
goto a
}
b0=base.I32_rem_s(L,int32(100))
if b0!=0{c=1
goto a
}
b1=base.I32_rem_s(L,int32(400))
c=base.B2i32(b1==0)
goto a
ad:aa= *_i64(a,uint32(b))
cD= *_i64(a,uint32(b)+8)
if aa&3==0{goto aB
}
aC:K=9854304
p:cG=int64(*_i32(a,uint32(K+base.I32_wrap_i64(cD)<<2)))
c=base.I32_wrap_i64(cG)
goto a
aa:bZ= *_i32(a,uint32(b)+8)
c=bZ
goto a
U:bY= *_i32(a,uint32(f)+24)
c=bY
goto a
ag:Z= *_i64(a,uint32(b))
cy= *_i64(a,uint32(b)+8)
cz= *_i64(a,uint32(b)+16)
if Z&3==0{goto aD
}
aE:J=9854176
q:cC=int64(*_i32(a,uint32(J+base.I32_wrap_i64(cy)<<2)))
c=base.I32_wrap_i64(cz+cC-1)
goto a
ae:V= *_i64(a,uint32(b))
cv= *_i64(a,uint32(b)+8)
cw= *_i64(a,uint32(b)+16)
W=base.I64_rem_s(V,int64(100))
X=base.I64_rem_s(V,int64(400))
if V&3==0{goto aF
}
aG:I=9854432
r:cx=int64(*_i32(a,uint32(I+base.I32_wrap_i64(cv)<<2)))
Y=63
be=W>>(uint(Y)%64)&100+W
bX=base.I32_div_u_s(base.I32_wrap_i64(X>>(uint(Y)%64)&400+X)&65535,int32(100))
bf=7
bg=base.I64_rem_s(cx+(cw+be+int64(uint64(be)>>2)-base.I64_extend_i32_u(bX<<1))+6,bf)
c=base.I32_wrap_i64(bg>>(uint(Y)%64)&bf+bg)
goto a
S:Q= *_i64(a,uint32(b))
cs= *_i64(a,uint32(b)+8)
ct= *_i64(a,uint32(b)+16)
R=base.I64_rem_s(Q,int64(100))
S=base.I64_rem_s(Q,int64(400))
if Q&3==0{goto aH
}
aI:H=9854432
s:T=7
cu=int64(*_i32(a,uint32(H+base.I32_wrap_i64(cs)<<2)))
U=63
ba=R>>(uint(U)%64)&100+R
bW=base.I32_div_u_s(base.I32_wrap_i64(S>>(uint(U)%64)&400+S)&65535,int32(100))
bb=base.I64_rem_s(cu+(ct+ba+int64(uint64(ba)>>2)-base.I64_extend_i32_u(bW<<1))+6,T)
bc=bb>>(uint(U)%64)&T+bb
if bc==0{goto aJ
}
bd=bc
aK:c=base.I32_wrap_i64(bd)
goto a
X:bV= *_i32(a,uint32(b)+16)
c=bV
goto a
aH:aK=9854368
if R!=0{H=aK
goto s
}
if S==0{H=aK
goto s
}
goto aI
aJ:bd=T
goto aK
aF:aL=9854368
if W!=0{I=aL
goto r
}
if X==0{I=aL
goto r
}
goto aG
aD:aM=9854112
cA=base.I64_rem_s(Z,int64(100))
if cA!=0{J=aM
goto q
}
cB=base.I64_rem_s(Z,int64(400))
if cB==0{J=aM
goto q
}
goto aE
aB:aN=9854240
cE=base.I64_rem_s(aa,int64(100))
if cE!=0{K=aN
goto p
}
cF=base.I64_rem_s(aa,int64(400))
if cF==0{K=aN
goto p
}
goto aC
az:aO=900000
goto aA
ax:aQ=aP
goto ay
ai:aS=0
Fn10898(m,aS,2,8763656,aS)
a=m.M
cf=m.ExcPending
if cf!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto c
}
func Fn286(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,K,b,L,n,N,g,O,o,P,Q,h,R,p,S,i int32
var T,q,U,r,s,t,u,v,w,x,y,z,V,W,X,A int32
var Y,d,Z,aa,c,ab,ac,ad,ae,af,ag,ah,ai,aj,B,ak int32
var C,al,D,am,an,ao,ap,aq,ar,as,E,at,F,au,av,aw int32
var ax,ay,az,aA,G,aB,H,aC,aD,aE,aF,aG,aH,aI,I,aJ int32
var J,aK,aL,aM int32
var aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2 int64
var a3,a4,a5,a6 int64
var a7,j,e,a8,k,f float64
l=0
K=m.G0
b=K-48
m.G0=b
L= *_i32(a,uint32(l0)+28)
if L!=3{goto i
}
g=l0+48
O=int32(*_u8(a,uint32(l0)+56))
if O==4{goto j
}
o=1
P=Fn11526(m,g,b+40,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto c
}
t=g
u=o
v=0
k:w=v
x=t
y=u
z=9
l:Fn11503(m,z,y,0,w,x)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:m.G0=b+48
return
d:if 18437736874454810624<=uint64(base.I64_reinterpret_f64(e)<<1){goto m
}
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(f)<<1){goto n
}
A=Fn166(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if A==0{goto b
}
d=Fn368(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(d)+216)=3
*_i32(a,uint32(d)+64)=A
aO= *_i64(a,uint32(b)+40)
Fn391(m,d,aO)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c=Fn368(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn13254(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ac
ae=Fn323(m,d,f,e,float64(-0.5833333333333334),1,b,b,b+32,b+24,b+16)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
switch ae+1{case 0:goto o
default:case 2:goto p
}
aP= *_i64(a,uint32(b)+32)
*_i64(a,uint32(c)+176)=aP
B=b+12
if B!=0{goto q
}
r:aQ= *_i64(a,uint32(c)+176)
Fn11550(m,l1,8905644,7,aQ)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
aR= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+176)=aR
C=b+12
if C!=0{goto s
}
t:aS= *_i64(a,uint32(c)+176)
Fn11550(m,l1,8506451,6,aS)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
e:aT= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+176)=aT
D=b+12
if D!=0{goto u
}
v:aU= *_i64(a,uint32(c)+176)
Fn11550(m,l1,8498309,7,aU)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn323(m,d,f,e,float64(-6),0,b,b,b+32,b+24,b+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
switch an+1{case 0:goto w
default:case 2:goto x
}
aV= *_i64(a,uint32(b)+32)
*_i64(a,uint32(c)+176)=aV
E=b+12
if E!=0{goto y
}
z:aW= *_i64(a,uint32(c)+176)
Fn11550(m,l1,8747658,20,aW)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
aX= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+176)=aX
F=b+12
if F!=0{goto A
}
B:aY= *_i64(a,uint32(c)+176)
Fn11550(m,l1,9006978,18,aY)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
f:av=Fn323(m,d,f,e,float64(-12),0,b,b,b+32,b+24,b+16)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
switch av+1{case 0:goto C
default:case 2:goto D
}
aZ= *_i64(a,uint32(b)+32)
*_i64(a,uint32(c)+176)=aZ
G=b+12
if G!=0{goto E
}
F:a0= *_i64(a,uint32(c)+176)
Fn11550(m,l1,8747679,23,a0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
a1= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+176)=a1
H=b+12
if H!=0{goto G
}
H:a2= *_i64(a,uint32(c)+176)
Fn11550(m,l1,9006997,21,a2)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
g:aD=Fn323(m,d,f,e,float64(-18),0,b,b,b+32,b+24,b+16)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
switch aD+1{case 0:goto I
default:case 2:goto J
}
a3= *_i64(a,uint32(b)+32)
*_i64(a,uint32(c)+176)=a3
I=b+12
if I!=0{goto K
}
L:a4= *_i64(a,uint32(c)+176)
Fn11550(m,l1,8747703,27,a4)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
a5= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+176)=a5
J=b+12
if J!=0{goto M
}
N:a6= *_i64(a,uint32(c)+176)
Fn11550(m,l1,9007019,25,a6)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
h:Fn369(m,d)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn369(m,c)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
i:n=3
Fn11502(m,n,n)
a=m.M
N=m.ExcPending
if N==0{w=0
x=l
y=l
z=1
goto l
}
a:return
c:h=l0- -64
R=int32(*_u8(a,uint32(l0)+72))
if R==5{goto O
}
p=2
j=Fn11529(m,h,p)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if base.F64_ne(j,j)!=0{r=h
s=p
goto P
}
e=j
Q:i=l0+80
T=int32(*_u8(a,uint32(l0)+88))
if T==5{goto R
}
q=3
k=Fn11529(m,i,q)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if base.F64_eq(k,k)!=0{f=k
goto d
}
r=i
s=q
P:t=r
u=s
v=20
goto k
j:aN= *_i64(a,uint32(g))
*_i64(a,uint32(b)+40)=aN
goto c
O:a7= *_f64(a,uint32(h))
e=a7
goto Q
R:a8= *_f64(a,uint32(i))
f=a8
goto d
m:Fn11511(m,2,8890024,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
n:Fn11511(m,3,8890024,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
p:Fn11552(m,l1,8905644,7,1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn11552(m,l1,8506451,6,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto e
o:Fn11552(m,l1,8905644,7,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn11552(m,l1,8506451,6,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto e
q: *_i32(a,uint32(B))=0
goto r
s: *_i32(a,uint32(C))=0
goto t
u: *_i32(a,uint32(D))=0
goto v
x:Fn11552(m,l1,8747658,20,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn11552(m,l1,9006978,18,1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto f
w:Fn11552(m,l1,8747658,20,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn11552(m,l1,9006978,18,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto f
y: *_i32(a,uint32(E))=0
goto z
A: *_i32(a,uint32(F))=0
goto B
D:Fn11552(m,l1,8747679,23,1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn11552(m,l1,9006997,21,1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto g
C:Fn11552(m,l1,8747679,23,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn11552(m,l1,9006997,21,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto g
E: *_i32(a,uint32(G))=0
goto F
G: *_i32(a,uint32(H))=0
goto H
J:Fn11552(m,l1,8747703,27,1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn11552(m,l1,9007019,25,1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto h
I:Fn11552(m,l1,8747703,27,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn11552(m,l1,9007019,25,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto h
K: *_i32(a,uint32(I))=0
goto L
M: *_i32(a,uint32(J))=0
goto N
}
func Fn531(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,af,b,ag,ah,ai,aj,ak,i,al,am,an,ao,ap,D,aq int32
var E,F,ar,f,G,as,u,at,au,H,av,aw,j,ax,ay,I int32
var az,J,aA,aB,K,aC,g,L,aD,N,O,aE,h,P,aF,v int32
var aG,aH,Q,aI,aJ,aK,aL,aM,aN,B,aO,aP,c,d,C,R int32
var aQ,aR,w,aS,k,aT,aU,aV,S,l,aW,aX,T,n,x,aY int32
var aZ,a0,y,a1,a2,a3,a4,U,a5,o,p,a6,V,a7,a8,a9 int32
var ba,bb,W,bc,bd,X,be,Y,bf,bg,q,bh,bi,Z,r,z int32
var bj,bk,bl,A,bm,bn,bo,bp,aa,bq,s,t,br,ab,bs,bt int32
var bu,bv,bw,ac,bx,by,ad,bz,ae,bA,bB,bC,bD,bE int32
_,_,_,_,_,_,_,_=aJ,ba,bc,bf,bv,bx,bA,bC
e=0
af=m.G0
b=af-48
m.G0=b
*_i32(a,uint32(b)+44)=e
ag= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+44
*_i32(a,uint32(b)+4)=b+16
*_i32(a,uint32(b))=b+20
ah=Fn11538(m,ag,8391577,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah== -1{goto c
}
*_i32(a,uint32(l1)+8)=2
aj= *_i32(a,uint32(b)+16)
if aj<0{goto k
}
i=Fn17197(m,24127388)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if i==0{goto b
}
am= *_i32(a,uint32(b)+20)
an= *_i32(a,uint32(b)+16)
ao=Fn17210(m,i,am,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao<=0{goto l
}
aw=m.G0
j=aw-16
m.G0=j
ax= *(*int32)(unsafe.Add(a,_consts[0]))
ay= *(*int32)(unsafe.Add(a,_consts[1]))
I=Fn19174(m,ax,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(j)+12)=I
if I==0{g=e
goto g
}
J=0
aA=Fn19127(m,11773,9371544,i,j+12,J,J)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
K= *_i32(a,uint32(j)+12)
if aA!=0{goto m
}
Fn19175(m,K)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
g=e
g:m.G0=j+16
if g!=0{goto n
}
L=Fn17917(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if L==0{goto b
}
N= *(*int32)(unsafe.Add(a,_consts[2]))
if N==0{goto o
}
h=N
p:P=L
q:aF= *_i32(a,uint32(h)+64)
v=base.I32_rem_s(aF+1,int32(16))
*_i32(a,uint32(h)+64)=v
aG= *_i32(a,uint32(h)+68)
if aG==v{goto r
}
s: *_i32(a,uint32(h+v<<2))=P
Q=Fn17917(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if Q!=0{P=Q
goto q
}
b:aJ=Fn17198(m,i)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c:m.G0=b+48
return
a:return
k:Fn11511(m,1,8841668,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto c
n:aL= *_i32(a,uint32(g)+16)
aM=Fn19065(m,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
switch aM-22{case 0,2:goto t
default:c=e
d=e
}
h:C= *_i32(a,uint32(b)+44)
R=Fn13254(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=int32(*_u8(a,uint32(C)+8))
if aR==10{goto u
}
k=C
v:Fn13804(m,k)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(k)+8)=775
*_i32(a,uint32(k))=R
S=k
w: *_i32(a,uint32(b)+44)=S
if c!=0{goto x
}
y:if d!=0{goto z
}
A: *_i32(a,uint32(l1)+8)=3
d:bC=Fn17198(m,i)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Fn19175(m,g)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto c
l:D=Fn17917(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if D==0{goto b
}
E= *(*int32)(unsafe.Add(a,_consts[2]))
if E==0{goto B
}
f=E
C:G=D
D:as= *_i32(a,uint32(f)+64)
u=base.I32_rem_s(as+1,int32(16))
*_i32(a,uint32(f)+64)=u
at= *_i32(a,uint32(f)+68)
if at==u{goto E
}
F: *_i32(a,uint32(f+u<<2))=G
H=Fn17917(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if H!=0{G=H
goto D
}
goto b
B:F=Fn11492(m,1,72)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[2]))=F
f=F
goto C
E:au=base.I32_rem_s(base.I32_extend8_s(u+1),int32(16))
*_i32(a,uint32(f)+68)=au
goto F
m:g=K
goto g
o:O=Fn11492(m,1,72)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[2]))=O
h=O
goto p
r:aH=base.I32_rem_s(base.I32_extend8_s(v+1),int32(16))
*_i32(a,uint32(h)+68)=aH
goto s
t:B= *_i32(a,uint32(g)+20)
if B==0{c=e
d=e
goto h
}
aO= *_i32(a,uint32(B)+12)
aP= *_i32(a,uint32(B)+8)
c=aP
d=aO
goto h
G: *_i32(a,uint32(b)+44)=0
goto d
H:aU=Fn11622(m,w,R)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU== -1{goto G
}
S=w+8
goto w
u:w= *_i32(a,uint32(C))
aS= *_i32(a,uint32(w)+24)
if aS!=0{goto H
}
k=w+8
goto v
x:l=Fn17197(m,24127388)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if l==0{goto d
}
if c==0{goto I
}
aX= *_i32(a,uint32(c))
T=aX
J:if 0<T{goto K
}
L:bf=Fn17198(m,l)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto y
I:T= -1
goto J
K:n=0
M:x=0
if c==x{y=x
goto e
}
if n<0{y=x
goto e
}
aY= *_i32(a,uint32(c))
if aY<=n{y=x
goto e
}
aZ= *_i32(a,uint32(c)+4)
a0= *_i32(a,uint32(aZ+n<<2))
y=a0
e:a1=Fn19141(m,l,y)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1==0{goto i
}
a3=Fn17205(m,l,115,0,b+12)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3<=0{goto i
}
U= *_i32(a,uint32(b)+12)
a5= *_i32(a,uint32(U)+4)
o= *_i32(a,uint32(U))
p=Fn11462(m,(o+28)&-8)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(p)+16)=o
*_i64(a,uint32(p)+8)=0
*_i64(a,uint32(p))=94489280513
V=p+20
if o!=0{goto N
}
O:a7=0
*_u8(a,uint32(o+V))=uint8(a7)
*_i32(a,uint32(b)+32)=262
*_i32(a,uint32(b)+24)=p
a8= *_i32(a,uint32(b)+44)
a9= *_i32(a,uint32(a8))
ba=Fn13301(m,a9,b+24)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
i:W=0
bc=Fn17205(m,l,1,W,W)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
X=n+1
if c==0{goto P
}
be= *_i32(a,uint32(c))
Y=be
Q:if X<Y{n=X
goto M
}
goto L
N:base.MemoryCopy(m,V,a5,o)
goto O
P:Y= -1
goto Q
z:q=Fn17197(m,24127388)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if q==0{goto d
}
if d==0{goto R
}
bi= *_i32(a,uint32(d))
Z=bi
S:if 0<Z{goto T
}
U:bA=Fn17198(m,q)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto A
R:Z= -1
goto S
T:r=0
V:z=0
if d==z{A=z
goto f
}
if r<0{A=z
goto f
}
bj= *_i32(a,uint32(d))
if bj<=r{A=z
goto f
}
bk= *_i32(a,uint32(d)+4)
bl= *_i32(a,uint32(bk+r<<2))
A=bl
f:bm=Fn19110(m,q,A)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm==0{goto j
}
bo=Fn17205(m,q,115,0,b+12)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo<=0{goto j
}
aa= *_i32(a,uint32(b)+12)
bq= *_i32(a,uint32(aa)+4)
s= *_i32(a,uint32(aa))
t=Fn11462(m,(s+28)&-8)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(t)+16)=s
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=94489280513
ab=t+20
if s!=0{goto W
}
X:bs=0
*_u8(a,uint32(s+ab))=uint8(bs)
*_i32(a,uint32(b)+32)=262
*_i32(a,uint32(b)+24)=t
bt= *_i32(a,uint32(b)+44)
bu= *_i32(a,uint32(bt))
bv=Fn13301(m,bu,b+24)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
j:ac=0
bx=Fn17205(m,q,1,ac,ac)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
ad=r+1
if d==0{goto Y
}
bz= *_i32(a,uint32(d))
ae=bz
Z:if ad<ae{r=ad
goto V
}
goto U
W:base.MemoryCopy(m,ab,bq,s)
goto X
Y:ae= -1
goto Z
}
func Fn796(m*base.Module,l0 int32){a:=m.M
var o,ab,d,ac,z,ad,ae,af,ag,e,ah,A,ai,aj,ak,r int32
var w,B,b,al,am,C,an,ao,x,ap,aq,p,D,ar,E,as int32
var at,f,au,F,av,aw,ax,s,ay,g,az,G,aA,aB,aC,aD int32
var h,aE,H,aF,aG,aH,t,aI,i,aJ,I,aK,aL,aM,aN,j int32
var aO,J,aP,aQ,aR,u,aS,k,aT,K,aU,aV,aW,aX,L,y int32
var N,c,aY,aZ,O,a0,P,a1,a2,q,Q,a3,R,a4,a5,l int32
var a6,S,a7,a8,a9,v,ba,n,bb,T,bc,bd,be,bf,U,bg int32
var V,bh,bi,bj int32
var W,X,Y,Z,aa int64
_,_=ap,a1
o=l0-56
ab= *_i32(a,uint32(o))
if ab!=0{goto q
}
r:r=l0-72
w=l0+ -64
B= *_i32(a,uint32(w))
if B!=0{goto s
}
t:y=l0-60
N= *_i32(a,uint32(y))
if N!=0{goto u
}
v:bg=int32(*_u8(a,uint32(r)))
if bg!=1{goto n
}
V= *_i32(a,uint32(l0-68))
if V==0{goto n
}
Fn23087(m,V)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi=0
*_u8(a,uint32(r))=uint8(bi)
n:Fn13600(m,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
return
q:d= *_i32(a,uint32(l0-44))
if d==0{goto c
}
ac= *_i32(a,uint32(d))
z=ac-1
*_i32(a,uint32(d))=z
if z==0{goto w
}
ae= *_i32(a,uint32(d)+4)
if ae&-1008!=0{goto c
}
Fn13207(m,d)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c:Fn11603(m,o)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e= *_i32(a,uint32(l0-40))
if e==0{goto d
}
ah= *_i32(a,uint32(e))
A=ah-1
*_i32(a,uint32(e))=A
if A==0{goto x
}
aj= *_i32(a,uint32(e)+4)
if aj&-1008!=0{goto d
}
Fn13207(m,e)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d: *_i32(a,uint32(o)+16)=0
W=0
*_i64(a,uint32(o)+8)=W
*_i64(a,uint32(o))=W
goto r
w:Fn13596(m,d)
a=m.M
ad=m.ExcPending
if ad==0{goto c
}
a:return
x:Fn13596(m,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto d
s:b=B
y:al= *_i32(a,uint32(b))
*_i32(a,uint32(w))=al
am=int32(*_u8(a,uint32(r)))
if am!=1{goto o
}
C= *_i32(a,uint32(l0-68))
if C==0{goto o
}
an= *_i32(a,uint32(b)+4)
ao= *_i32(a,uint32(b)+8)
x=0
ap=Fn23090(m,C,an+20,ao,1,b,x,x,x)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
o:p= *_i32(a,uint32(b)+4)
D= *_i32(a,uint32(p)+4)
if D&64!=0{goto e
}
ar= *_i32(a,uint32(p))
E=ar-1
*_i32(a,uint32(p))=E
if E!=0{goto e
}
if D&128!=0{goto z
}
Fn11415(m,p)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
e:at= *_i32(a,uint32(b)+12)
if at!=0{goto A
}
B:aD= *_i32(a,uint32(b)+32)
if aD!=0{goto C
}
D:aN= *_i32(a,uint32(b)+52)
if aN!=0{goto E
}
F:Fn11415(m,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
L= *_i32(a,uint32(w))
if L!=0{b=L
goto y
}
goto t
z:Fn38023(m,p)
a=m.M
goto e
A:f= *_i32(a,uint32(b)+24)
if f==0{goto f
}
au= *_i32(a,uint32(f))
F=au-1
*_i32(a,uint32(f))=F
if F==0{goto G
}
aw= *_i32(a,uint32(f)+4)
if aw&-1008!=0{goto f
}
Fn13207(m,f)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
f:s=b+12
Fn11603(m,s)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
g= *_i32(a,uint32(b)+28)
if g==0{goto g
}
az= *_i32(a,uint32(g))
G=az-1
*_i32(a,uint32(g))=G
if G==0{goto H
}
aB= *_i32(a,uint32(g)+4)
if aB&-1008!=0{goto g
}
Fn13207(m,g)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
g: *_i32(a,uint32(s)+16)=0
X=0
*_i64(a,uint32(s)+8)=X
*_i64(a,uint32(s))=X
goto B
G:Fn13596(m,f)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto f
H:Fn13596(m,g)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto g
C:h= *_i32(a,uint32(b)+44)
if h==0{goto h
}
aE= *_i32(a,uint32(h))
H=aE-1
*_i32(a,uint32(h))=H
if H==0{goto I
}
aG= *_i32(a,uint32(h)+4)
if aG&-1008!=0{goto h
}
Fn13207(m,h)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
h:t=b+32
Fn11603(m,t)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
i= *_i32(a,uint32(b)+48)
if i==0{goto i
}
aJ= *_i32(a,uint32(i))
I=aJ-1
*_i32(a,uint32(i))=I
if I==0{goto J
}
aL= *_i32(a,uint32(i)+4)
if aL&-1008!=0{goto i
}
Fn13207(m,i)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
i: *_i32(a,uint32(t)+16)=0
Y=0
*_i64(a,uint32(t)+8)=Y
*_i64(a,uint32(t))=Y
goto D
I:Fn13596(m,h)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto h
J:Fn13596(m,i)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto i
E:j= *_i32(a,uint32(b)+64)
if j==0{goto j
}
aO= *_i32(a,uint32(j))
J=aO-1
*_i32(a,uint32(j))=J
if J==0{goto K
}
aQ= *_i32(a,uint32(j)+4)
if aQ&-1008!=0{goto j
}
Fn13207(m,j)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
j:u=b+52
Fn11603(m,u)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
k= *_i32(a,uint32(b)+68)
if k==0{goto k
}
aT= *_i32(a,uint32(k))
K=aT-1
*_i32(a,uint32(k))=K
if K==0{goto L
}
aV= *_i32(a,uint32(k)+4)
if aV&-1008!=0{goto k
}
Fn13207(m,k)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
k: *_i32(a,uint32(u)+16)=0
Z=0
*_i64(a,uint32(u)+8)=Z
*_i64(a,uint32(u))=Z
goto F
K:Fn13596(m,j)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto j
L:Fn13596(m,k)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto k
u:c=N
M:aY= *_i32(a,uint32(c))
*_i32(a,uint32(y))=aY
aZ=int32(*_u8(a,uint32(r)))
if aZ!=1{goto p
}
O= *_i32(a,uint32(l0-68))
if O==0{goto p
}
a0= *_i32(a,uint32(c)+4)
P=0
a1=Fn23107(m,O,a0+20,P,P)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
p:q= *_i32(a,uint32(c)+4)
Q= *_i32(a,uint32(q)+4)
if Q&64!=0{goto l
}
a3= *_i32(a,uint32(q))
R=a3-1
*_i32(a,uint32(q))=R
if R!=0{goto l
}
if Q&128!=0{goto N
}
Fn11415(m,q)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
l:a5= *_i32(a,uint32(c)+8)
if a5!=0{goto O
}
P:Fn11415(m,c)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
U= *_i32(a,uint32(y))
if U!=0{c=U
goto M
}
goto v
N:Fn38023(m,q)
a=m.M
goto l
O:l= *_i32(a,uint32(c)+20)
if l==0{goto m
}
a6= *_i32(a,uint32(l))
S=a6-1
*_i32(a,uint32(l))=S
if S==0{goto Q
}
a8= *_i32(a,uint32(l)+4)
if a8&-1008!=0{goto m
}
Fn13207(m,l)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
m:v=c+8
Fn11603(m,v)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
n= *_i32(a,uint32(c)+24)
if n==0{goto b
}
bb= *_i32(a,uint32(n))
T=bb-1
*_i32(a,uint32(n))=T
if T==0{goto R
}
bd= *_i32(a,uint32(n)+4)
if bd&-1008!=0{goto b
}
Fn13207(m,n)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
b: *_i32(a,uint32(v)+16)=0
aa=0
*_i64(a,uint32(v)+8)=aa
*_i64(a,uint32(v))=aa
goto P
Q:Fn13596(m,l)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto m
R:Fn13596(m,n)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
goto b
}
func Fn1039(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,z,b,A,B,p,d,q,aL,X,e,bO,bP,r,C,bQ int32
var bR,aM,s,t,bS,bT,u,aN,Y,Z,aO,aa,bU,ab,aP,aQ int32
var aR,ac,ad,aS,f,g,aT,bV,aU,bW,aV,bX,aW,bY,ae,aX int32
var aY,aZ,af,ag,ah,a0,ai,bZ,aj,a1,a2,a3,ak,al,a4,h int32
var i,a5,b0,a6,b1,a7,b2,a8,b3,am,a9,ba,bb,j,k,l int32
var an,bc,ao,ap,bd,be,bf,aq,ar,as,n,at,au,av,bg,D int32
var bh,bi,bj,aw,v,E,w,x,F,bk,bl,b4,b5,G,b6,bm int32
var ax,ay,az,aA,aB,bn,H,bo,I,J,bp,b7,b8,K,b9,bq int32
var aC,ca,cb,L,br,bs,N,bt,bu,bv,bw,c,o,aD,aE,bx int32
var by,aF,O,bz,cc,P,cd,bA,aG,aH,aI,bB,bC,Q,bD,R int32
var bE,ce,S,cf,bF,bG,cg,T,bH,bI,aJ,bJ,bK,U,V,ch int32
var bL,ci,bM,W,bN,aK,cj int32
y= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(l1)+4)
if uint32(y)<uint32(z){goto e
}
b=z
f:A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(l1))
if uint32(A)<uint32(B){goto g
}
p=B
h:d=b+p
if uint32(B)<uint32(A){goto i
}
q=B
j:aL=q+1
if uint32(z)<uint32(y){goto k
}
X=z
l:e=Fn1044(m,aL,X)
a=m.M
bO=m.ExcPending
if bO!=0{goto m
}
bP= *_i32(a,uint32(e)+8)
r=bP+X+q
C= *_i32(a,uint32(l1)+4)
bQ= *_i32(a,uint32(l1)+8)
bR= *_i32(a,uint32(l1))
aM=1
s=C+(bQ+bR)-aM
t= *_i32(a,uint32(l0)+4)
bS= *_i32(a,uint32(l0)+8)
bT= *_i32(a,uint32(l0))
u=t+(bS+bT)-aM
if b!=t{goto n
}
af=C-b
if af==0{j=r
k=u
l=s
goto a
}
ag=af&3
if ag!=0{goto o
}
ak=r
al=s
a4=af
p:if 4294967292<uint32(b-C){j=ak
k=u
l=al
goto a
}
h=ak
i=al
a5=a4
q:b0=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(h))=uint8(b0)
a6=1
b1=int32(*_u8(a,uint32(i-a6)))
*_u8(a,uint32(h-a6))=uint8(b1)
a7=2
b2=int32(*_u8(a,uint32(i-a7)))
*_u8(a,uint32(h-a7))=uint8(b2)
a8=3
b3=int32(*_u8(a,uint32(i-a8)))
*_u8(a,uint32(h-a8))=uint8(b3)
am=4
a9=h-am
ba=i-am
bb=a5-am
if bb!=0{h=a9
i=ba
a5=bb
goto q
}
j=a9
k=u
l=ba
a:if uint32(d)<4{goto r
}
an=j
bc=0
ao=k
ap=l
bd=4
s:if bc&1!=0{goto t
}
be= -151587082
u:bf=3
aq= *_i32(a,uint32(ao-bf))
ar=16
as= -16711936
n=8
at= *_i32(a,uint32(ap-bf))
au=be+(int32(uint32((aq^base.I32_rotr(aq,ar))&as)>>(uint(n)%32))^base.I32_rotr(aq,n))+(int32(uint32((at^base.I32_rotr(at,ar))&as)>>(uint(n)%32))^base.I32_rotr(at,n))
av=int32(uint32(au)>>7)&16843009*-246+au
*_i32(a,uint32(an-3))=int32(uint32((av^base.I32_rotr(av,ar))&as)>>(uint(n)%32))^base.I32_rotr(av,n)
bg=base.B2i32(0<=au)
D=4
bh=ao-D
bi=ap-D
bj=an-D
aw=bd+D
if uint32(aw)<=uint32(d){an=bj
bc=bg
ao=bh
ap=bi
bd=aw
goto s
}
v=bj
E=bg
w=bh
x=bi
F=aw-4
v:if uint32(d)<=uint32(F){c=v
o=E
aD=w
aE=x
goto d
}
bk=1
bl=F|bk
if d&bk!=0{goto w
}
ay=v
az=E
aA=w
aB=x
bn=F
x:if bl==d{c=ay
o=az
aD=aA
aE=aB
goto d
}
H=ay
bo=az
I=aA
J=aB
bp=d-bn
y:b7=int32(*_u8(a,uint32(J)))
b8=int32(*_u8(a,uint32(I)))
K=b7+(b8+bo&1)
b9=base.B2i32(9<base.I32_extend8_s(K))
if 9<base.I32_extend8_s(K){goto z
}
bq=K
A: *_u8(a,uint32(H))=uint8(bq)
aC=1
ca=int32(*_u8(a,uint32(J-aC)))
cb=int32(*_u8(a,uint32(I-aC)))
L=ca+(cb+b9)
br=base.B2i32(9<base.I32_extend8_s(L))
if 9<base.I32_extend8_s(L){goto B
}
bs=L
C: *_u8(a,uint32(H-aC))=uint8(bs)
N=2
bt=H-N
bu=J-N
bv=I-N
bw=bp-N
if bw!=0{H=bt
bo=br
I=bv
J=bu
bp=bw
goto y
}
c=bt
o=br
aD=bv
aE=bu
d:bx= *_i32(a,uint32(l0))
by= *_i32(a,uint32(l1))
if bx==by{U=c
V=o
goto b
}
aF=aL-p
if uint32(aF)<2{U=c
V=o
goto b
}
if uint32(bx)<uint32(by){goto D
}
O=aD
E:bz=1
if(q-p)&bz!=0{goto F
}
aH=c
aI=o
bB=O
bC=aF
G:if p+bz==q{U=aH
V=aI
goto b
}
Q=aH
bD=aI
R=bB
bE=bC
H:ce=int32(*_u8(a,uint32(R)))
S=ce+bD&1
cf=base.B2i32(9<base.I32_extend8_s(S))
if 9<base.I32_extend8_s(S){goto I
}
bF=S
J: *_u8(a,uint32(Q))=uint8(bF)
bG=1
cg=int32(*_u8(a,uint32(R-bG)))
T=cg+cf
bH=base.B2i32(9<base.I32_extend8_s(T))
if 9<base.I32_extend8_s(T){goto K
}
bI=T
L: *_u8(a,uint32(Q-bG))=uint8(bI)
aJ=2
bJ=Q-aJ
bK=bE-aJ
if 1<uint32(bK){Q=bJ
bD=bH
R=R-aJ
bE=bK
goto H
}
U=bJ
V=bH
b:ch=V&1
*_u8(a,uint32(U))=uint8(ch)
bL= *_i32(a,uint32(e)+8)
ci=int32(*_u8(a,uint32(bL)))
if ci!=0{goto c
}
bM= *_i32(a,uint32(e))
if uint32(bM)<2{goto c
}
W=bL+1
bN=bM
M: *_i32(a,uint32(e)+8)=W
aK=bN-1
*_i32(a,uint32(e))=aK
cj=int32(*_u8(a,uint32(W)))
if cj!=0{goto c
}
if 2<=uint32(aK){W=W+1
bN=aK
goto M
}
c:return e
e:b=y
goto f
g:p=A
goto h
i:q=A
goto j
k:X=y
goto l
m:return 0
n:aN=t-b
Y=aN&3
if Y!=0{goto N
}
ac=r
ad=u
aS=aN
O:if 4294967292<uint32(b-t){j=ac
k=ad
l=s
goto a
}
f=ac
g=ad
aT=aS
P:bV=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(f))=uint8(bV)
aU=1
bW=int32(*_u8(a,uint32(g-aU)))
*_u8(a,uint32(f-aU))=uint8(bW)
aV=2
bX=int32(*_u8(a,uint32(g-aV)))
*_u8(a,uint32(f-aV))=uint8(bX)
aW=3
bY=int32(*_u8(a,uint32(g-aW)))
*_u8(a,uint32(f-aW))=uint8(bY)
ae=4
aX=f-ae
aY=g-ae
aZ=aT-ae
if aZ!=0{f=aX
g=aY
aT=aZ
goto P
}
j=aX
k=aY
l=s
goto a
N:Z=r
aO=Y
aa=u
Q:bU=int32(*_u8(a,uint32(aa)))
*_u8(a,uint32(Z))=uint8(bU)
ab=1
aP=Z-ab
aQ=aa-ab
aR=aO-ab
if aR!=0{Z=aP
aO=aR
aa=aQ
goto Q
}
ac=aP
ad=aQ
aS=t-b-Y
goto O
o:ah=r
a0=ag
ai=s
R:bZ=int32(*_u8(a,uint32(ai)))
*_u8(a,uint32(ah))=uint8(bZ)
aj=1
a1=ah-aj
a2=ai-aj
a3=a0-aj
if a3!=0{ah=a1
a0=a3
ai=a2
goto R
}
ak=a1
al=a2
a4=C-b-ag
goto p
r:v=j
E=0
w=k
x=l
F=0
goto v
t:be= -151587081
goto u
w:b4=int32(*_u8(a,uint32(x)))
b5=int32(*_u8(a,uint32(w)))
G=b4+(b5+E)
b6=base.B2i32(9<base.I32_extend8_s(G))
if 9<base.I32_extend8_s(G){goto S
}
bm=G
T: *_u8(a,uint32(v))=uint8(bm)
ax=1
ay=v-ax
az=b6
aA=w-ax
aB=x-ax
bn=bl
goto x
S:bm=G-10
goto T
z:bq=K-10
goto A
B:bs=L-10
goto C
D:O=aE
goto E
F:cc=int32(*_u8(a,uint32(O)))
P=cc+o&1
cd=base.B2i32(9<base.I32_extend8_s(P))
if 9<base.I32_extend8_s(P){goto U
}
bA=P
V: *_u8(a,uint32(c))=uint8(bA)
aG=1
aH=c-aG
aI=cd
bB=O-aG
bC=aF-aG
goto G
U:bA=P-10
goto V
I:bF=S-10
goto J
K:bI=T-10
goto L
}
func Fn2739(m*base.Module,l0 int32)int32{a:=m.M
var o,au,av,aw,F,G,ax,ay,az,aA,aB,b,aC,H,aD,I int32
var p,q,J,aE,aF,aG,aH,r,s,K,aI,L,N,O,aJ,t int32
var P,Q,aK,f,c,R,d,aL,S,aM,T,aN,aO,U,aP,V int32
var W,aQ,X,u,v,Y,g,aR,aS,aT,aU,aV,Z,aa,aW,w int32
var ab,ac,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,ad,a7,a8,ae int32
var a9,ba,af,x,bb,bc,ag,bd,y,z,be,bf,h,i,j,bg int32
var bh,bi,bj,ah,ai,bk,bl,bm,A,bn,e,aj,ak,al,k,am int32
var l,n,bo,B,bp,an,bq,ao,br,C,ap,aq,D,E,ar,bs int32
var as,at,bt int32
var bu,bv,bw,bx int64
o=0
au=m.G0
av=m.G4
if au-av<65536{goto e
}
aw=m.G0
m.G0=aw-32
F= *_i32(a,uint32(l0)+8)
G= *_i32(a,uint32(l0)+4)
ax= *_i32(a,uint32(l0)+uint32(_consts[3]))
if ax!=0{goto f
}
aA=Fn2711(m,G,F)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
b=aA
g:if b==0{goto b
}
aC= *_i32(a,uint32(l0)+uint32(_consts[3]))
if aC!=0{goto h
}
aK= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+12)=aK
f=o
i:c=b+f
R=16
d=l0+f
aL= *_i32(a,uint32(d+R))
*_i32(a,uint32(c+R))=aL
S=1040
aM= *_i32(a,uint32(d+S))
*_i32(a,uint32(c+S))=aM
T=2064
aN= *_i32(a,uint32(d+T))
*_i32(a,uint32(c+T))=aN
aO= *_i32(a,uint32(d)+uint32(_consts[5]))
*_i32(a,uint32(c)+uint32(_consts[5]))=aO
U=3088
aP= *_i32(a,uint32(d+U))
*_i32(a,uint32(c+U))=aP
V=f+4
if V!=1024{f=V
goto i
}
W= *_i32(a,uint32(l0)+8)
if W<=0{goto c
}
aQ= *_i32(a,uint32(l0)+4)
X=W
u=aQ
v=o
j:if 0<u{goto k
}
w=X
ab=u
l:ac=v+1
if ac<w{X=w
u=ab
v=ac
goto j
}
c:bu= *_i64(a,uint32(l0)+uint32(_consts[6]))
*_i64(a,uint32(b)+uint32(_consts[6]))=bu
bv= *_i64(a,uint32(l0)+uint32(_consts[7]))
*_i64(a,uint32(b)+uint32(_consts[7]))=bv
bw= *_i64(a,uint32(l0)+uint32(_consts[8]))
*_i64(a,uint32(b)+uint32(_consts[8]))=bw
bx= *_i64(a,uint32(l0)+uint32(_consts[9]))
*_i64(a,uint32(b)+uint32(_consts[9]))=bx
aX= *_i32(a,uint32(l0)+uint32(_consts[10]))
*_i32(a,uint32(b)+uint32(_consts[10]))=aX
aY= *_i32(a,uint32(l0)+uint32(_consts[11]))
*_i32(a,uint32(b)+uint32(_consts[11]))=aY
aZ= *_i32(a,uint32(l0)+uint32(_consts[12]))
*_i32(a,uint32(b)+uint32(_consts[12]))=aZ
a0= *_i32(a,uint32(l0)+uint32(_consts[13]))
*_i32(a,uint32(b)+uint32(_consts[13]))=a0
a1= *_i32(a,uint32(l0)+uint32(_consts[14]))
*_i32(a,uint32(b)+uint32(_consts[14]))=a1
a2= *_i32(a,uint32(l0)+uint32(_consts[15]))
*_i32(a,uint32(b)+uint32(_consts[15]))=a2
a3= *_i32(a,uint32(l0)+uint32(_consts[16]))
*_i32(a,uint32(b)+uint32(_consts[16]))=a3
a4= *_i32(a,uint32(l0)+uint32(_consts[17]))
*_i32(a,uint32(b)+uint32(_consts[17]))=a4
a5= *_i32(a,uint32(l0)+uint32(_consts[18]))
*_i32(a,uint32(b)+uint32(_consts[18]))=a5
a6= *_i32(a,uint32(l0)+uint32(_consts[19]))
*_i32(a,uint32(b)+uint32(_consts[19]))=a6
ad= *_i32(a,uint32(l0)+uint32(_consts[20]))
if ad!=0{goto m
}
n:ae= *_i32(a,uint32(l0)+uint32(_consts[21]))
if ae!=0{goto o
}
p:af= *_i32(a,uint32(l0)+uint32(_consts[22]))
if af!=0{goto q
}
r:h= -1024
s:i=h+b
j=l0+h
bg= *_i32(a,uint32(j)+uint32(_consts[23]))
*_i32(a,uint32(i)+uint32(_consts[23]))=bg
bh= *_i32(a,uint32(j)+uint32(_consts[24]))
*_i32(a,uint32(i)+uint32(_consts[24]))=bh
bi= *_i32(a,uint32(j)+uint32(_consts[25]))
*_i32(a,uint32(i)+uint32(_consts[25]))=bi
bj= *_i32(a,uint32(j)+uint32(_consts[26]))
*_i32(a,uint32(i)+uint32(_consts[26]))=bj
ah=h+8
if ah!=0{h=ah
goto s
}
ai= *_i32(a,uint32(l0)+uint32(_consts[27]))
if ai<=0{goto b
}
bk=Fn2686(m,4,ai)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk!=0{goto b
}
bm= *_i32(a,uint32(l0)+uint32(_consts[27]))
A=Fn11474(m,bm<<2)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[28]))=A
e= *_i32(a,uint32(l0)+uint32(_consts[27]))
*_i32(a,uint32(b)+uint32(_consts[27]))=e
if e<=0{goto b
}
aj=e&3
ak= *_i32(a,uint32(l0)+uint32(_consts[28]))
al=0
if 4<=uint32(e){goto t
}
ap=al
u:aq=ap<<2
D=ak+aq
E=aq+A
ar=aj
v:bs= *_i32(a,uint32(D))
*_i32(a,uint32(E))=bs
as=4
at=ar-1
if at!=0{D=D+as
E=E+as
ar=at
goto v
}
b:bt=m.G0
m.G0=bt+32
return b
e:base.Wasm_trap_unreachable()
for{}
f:ay=Fn2712(m,G,F)
a=m.M
az=m.ExcPending
if az==0{b=ay
goto g
}
a:return 0
h:H= *_i32(a,uint32(l0)+8)
if H<=0{goto c
}
aD= *_i32(a,uint32(l0)+4)
I=H
p=aD
q=o
w:if 0<p{goto x
}
t=I
P=p
y:Q=q+1
if Q<t{I=t
p=P
q=Q
goto w
}
goto c
x:J=q<<2
aE= *_i32(a,uint32(b)+uint32(_consts[4]))
aF= *_i32(a,uint32(J+aE))
aG= *_i32(a,uint32(l0)+uint32(_consts[4]))
aH= *_i32(a,uint32(aG+J))
r=aF
s=aH
K=0
z:aI= *_i32(a,uint32(s))
*_i32(a,uint32(r))=aI
L=4
N=K+1
O= *_i32(a,uint32(l0)+4)
if N<O{r=r+L
s=s+L
K=N
goto z
}
aJ= *_i32(a,uint32(l0)+8)
t=aJ
P=O
goto y
k:Y=v<<2
g=0
A:aR= *_i32(a,uint32(b))
aS= *_i32(a,uint32(aR+Y))
aT= *_i32(a,uint32(l0))
aU= *_i32(a,uint32(aT+Y))
aV=int32(*_u8(a,uint32(aU+g)))
*_u8(a,uint32(aS+g))=uint8(aV)
Z=g+1
aa= *_i32(a,uint32(l0)+4)
if Z<aa{g=Z
goto A
}
aW= *_i32(a,uint32(l0)+8)
w=aW
ab=aa
goto l
m:a7=Fn2739(m,ad)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[20]))=a7
goto n
o:a9=Fn2739(m,ae)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[21]))=a9
goto p
q:x= *_i32(a,uint32(l0)+uint32(_consts[24]))
bb=Fn2686(m,4,x)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb!=0{goto d
}
ag= *_i32(a,uint32(b)+uint32(_consts[22]))
if ag!=0{goto B
}
C:y=x<<2
z=Fn11474(m,y)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[22]))=z
if z==0{goto d
}
if y!=0{goto D
}
E: *_i32(a,uint32(b)+uint32(_consts[26]))=0
*_i32(a,uint32(b)+uint32(_consts[24]))=x
d:bf= *_i32(a,uint32(l0)+uint32(_consts[26]))
*_i32(a,uint32(b)+uint32(_consts[26]))=bf
goto r
B:Fn11415(m,ag)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto C
D:base.MemoryCopy(m,z,af,y)
goto E
t:k=0
am=al
F:l=k+A
n=k+ak
bo= *_i32(a,uint32(n))
*_i32(a,uint32(l))=bo
B=4
bp= *_i32(a,uint32(n+B))
*_i32(a,uint32(l+B))=bp
an=8
bq= *_i32(a,uint32(n+an))
*_i32(a,uint32(l+an))=bq
ao=12
br= *_i32(a,uint32(n+ao))
*_i32(a,uint32(l+ao))=br
C=am+B
if e&2147483644!=C{k=k+16
am=C
goto F
}
if aj==0{goto b
}
ap=C
goto u
}
func Fn2814(m*base.Module,l0 int32,l1 int32){a:=m.M
var bc,e,bd,H,be,z,l,bf,bg,bh,I,J,bi,K,L,bj int32
var bk,bl,N,d,bm,A,bn,O,bo,bp,q,r,s,P,bq,br int32
var j,bs,bt,f,bu,B,bv,Q,t,C,bw,R,bx,by,S,u int32
var T,bz,n,o,U,bA,D,V,W,bB,X,bC,Y,Z,aa,v int32
var ab,w,ac,ad,ae,af,ag,ah,g,h,ai,aj,ak,al,am,an int32
var ao,ap,bD,bE,c,b,bF,aq,bG,bH,ar,as,at,au,av,aw int32
var ax,ay,bI,az,aA,aB,bJ,bK,E,aC,aD,aE,aF,bL,aG,aH int32
var aI,aJ,F,aK,aL,aM,bM,bN,G,aN,aO,bO,bP,aP,aQ,aR int32
var aS,bQ,aT,aU,aV,aW,aX,aY,aZ,a0,a1,bR,bS,bT,a2,bU int32
var x,bV,bW,bX,bY int32
var a3,bZ,a4,a5,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,i,a6 int64
var a7,ca,a8,cb,p,a9,ba,k,y,bb,cc,cd,ce,cf int64
bc=m.G0
e=bc-48
m.G0=e
bd= *_i32(a,uint32(l0)+28)
if bd!=2{goto k
}
z=1
l=l0+48
bf=Fn2785(m,l,e+44,z,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf==0{goto l
}
A=l0- -64
bn=int32(*_u8(a,uint32(l0)+72))
if bn==4{goto m
}
O=2
bo=Fn11526(m,A,e+32,O)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo!=0{goto n
}
q=O
r=A
s=9
d:P=0
Fn11503(m,s,q,P,P,r)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
g:m.G0=e+48
return
h:if a4<0{goto o
}
j= *(*int32)(unsafe.Add(a,_consts[29]))
bs= *_i32(a,uint32(j)+24)
bt= *_i32(a,uint32(j)+16)
f=Fn11462(m,(bs-int32(uint32(bt^-1)>>30)&1)<<4- -64)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
a5=0
*_i64(a,uint32(f)+8)=a5
*_i64(a,uint32(f))=a5
B=f+16
Fn13598(m,B,j)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Q=0
*_i32(a,uint32(B)+24)=Q
t= *_i32(a,uint32(j)+24)
if t==Q{goto e
}
C=f+48
bw=int32(*_u8(a,uint32(j)+19))
if bw&2==0{goto i
}
R= *_i32(a,uint32(j)+216)
if R==0{goto i
}
bx= *(*int32)(unsafe.Add(a,_consts[30]))
by= *_i32(a,uint32(bx+R))
S=by
p:u= *_i32(a,uint32(S))
T=u+t<<4
bz=int32(*_u8(a,uint32(j)))
if bz!=1{goto q
}
aa=t&3
if aa!=0{goto r
}
ag=C
ah=u
s:if uint32((t-1)&268435455)<3{goto e
}
g=ag
h=ah
t:b2= *_i64(a,uint32(h)+8)
*_i64(a,uint32(g)+8)=b2
b3= *_i64(a,uint32(h))
*_i64(a,uint32(g))=b3
ai=24
b4= *_i64(a,uint32(h+ai))
*_i64(a,uint32(g+ai))=b4
aj=16
b5= *_i64(a,uint32(h+aj))
*_i64(a,uint32(g+aj))=b5
ak=40
b6= *_i64(a,uint32(h+ak))
*_i64(a,uint32(g+ak))=b6
al=32
b7= *_i64(a,uint32(h+al))
*_i64(a,uint32(g+al))=b7
am=48
b8= *_i64(a,uint32(h+am))
*_i64(a,uint32(g+am))=b8
an=56
b9= *_i64(a,uint32(h+an))
*_i64(a,uint32(g+an))=b9
ao= -64
ap=h-ao
if ap!=T{g=g-ao
h=ap
goto t
}
e:Fn14160(m,f)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=B
bE= *_i32(a,uint32(e)+44)
i= *_i64(a,uint32(e)+32)
c=m.G0
b=c+ -64
m.G0=b
Fn14153(m,c+-44,c+-60)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
aq=Fn31601(m,bE,c+-44)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if aq!=0{goto u
}
bH= *_i32(a,uint32(b)+28)
if bH==1{goto v
}
E=0
w:aC=c+ -44
aD= *_i32(a,uint32(aC))
if aD==0{goto x
}
aE=aD-1
aF=aE*28
bL= *_i32(a,uint32(aC)+12)
aG= *_i32(a,uint32(bL+aE<<2))
if aG!=0{goto y
}
aH=aF
z:aI=aH
A:if 64<aI{G=E
k=i
goto j
}
aJ= *_i32(a,uint32(b)+20)
if aJ<=0{p=0
goto f
}
F= *_i32(a,uint32(b)+32)
a7=int64(*_u32(a,uint32(F)))
aK=aJ-1
if aK==0{p=a7
goto f
}
ca=int64(*_u32(a,uint32(F)+4))
a8=ca<<28|a7
if aK==1{p=a8
goto f
}
cb=int64(*_u32(a,uint32(F)+8))
p=cb<<56|a8
f:if uint64(p)<uint64(i){goto B
}
a9=p-i
if uint64(i)<uint64(a9){goto C
}
ba=a9
D:G=E
k=ba
j:if k==0{goto E
}
aP=c+ -44
aQ= *_i32(a,uint32(aP))
if aQ==0{goto F
}
aR=aQ-1
aS=aR*28
bQ= *_i32(a,uint32(aP)+12)
aT= *_i32(a,uint32(bQ+aR<<2))
if aT!=0{goto G
}
aU=aS
H:aV=aU
I:if base.F64_le(base.F64_mul(base.F64_convert_i64_u(k),base.F64_convert_i32_s(aV-2)),float64(2.147483576e+09))==0{goto c
}
*_i64(a,uint32(b)+40)=3
y=k-1
aW=268435455
aX=base.I32_wrap_i64(y)&aW
*_i32(a,uint32(b)+52)=aX
aY=base.I32_wrap_i64(int64(uint64(y)>>28))&aW
*_i32(a,uint32(b)+56)=aY
bb=int64(uint64(y)>>56)
*_u32(a,uint32(b)+60)=uint32(bb)
if aY!=0{goto J
}
aZ=base.B2i32(aX!=0)
K:if bb==0{goto L
}
a0=3
M: *_i32(a,uint32(b)+36)=a0
*_i32(a,uint32(b)+48)=c+ -12
if y!=0{goto N
}
O:a1=c+ -44
Fn14156(m,a1,a1,c+-28)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn14210(m,c+-60,c+-44,k)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
Fn14208(m,c+-44,k)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
a2=c+ -60
Fn14154(m,a2,0,a2,c+-44)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
P: *_i32(a,uint32(b)+12)=G
x=c+ -60
cc= *_i64(a,uint32(f)+8)
cd= *_i64(a,uint32(x)+8)
*_i64(a,uint32(f)+8)=cd
ce= *_i64(a,uint32(f))
cf= *_i64(a,uint32(x))
*_i64(a,uint32(f))=cf
*_i64(a,uint32(x))=ce
*_i64(a,uint32(x)+8)=cc
Q:Fn31597(m,c+-44)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
Fn31597(m,c+-60)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
m.G0=b- -64
goto g
n:bZ= *_i64(a,uint32(e)+32)
a4=bZ
goto h
k:H=2
Fn11502(m,H,H)
a=m.M
be=m.ExcPending
if be==0{q=0
r=0
s=1
goto d
}
a:return
l:bh= *(*int32)(unsafe.Add(a,_consts[31]))
if bh!=0{goto R
}
I=int32(*_u8(a,uint32(l)+8))
if I==10{goto S
}
K=l
L=I
T:switch L&255-2{case 0:goto U
case 1:goto V
case 2:goto W
case 3:goto X
case 4:goto Y
case 5:goto Z
case 6:goto aa
case 7:goto ab
case 8,9,13,15:goto ac
case 10:goto ad
case 11:goto ae
case 12:goto af
case 14:goto ag
case 16:goto ah
case 17:goto ai
default:N=8793884
}
aj:d=N
b: *_i32(a,uint32(e)+16)=d
Fn11510(m,1,8752155,e+16)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
q=1
r=l
s=z
goto d
R:q=1
r=l
s=z
goto d
ah:N=8787396
goto aj
V:d=8879606
goto b
U:d=8905609
goto b
ac:base.Wasm_trap_unreachable()
for{}
ai:d=8524527
goto b
ag:d=9023364
goto b
af:d=9017202
goto b
Z:d=8423666
goto b
ae:d=8952703
goto b
ad:d=8952984
goto b
ab:d=8987399
goto b
Y:d=8850815
goto b
X:d=8524692
goto b
W:d=8482294
goto b
aa:bj= *_i32(a,uint32(K))
bk= *_i32(a,uint32(bj)+16)
bl= *_i32(a,uint32(bk)+4)
d=bl+20
goto b
S:J= *_i32(a,uint32(l))
bi=int32(*_u8(a,uint32(J)+16))
K=J+8
L=bi
goto T
m:a3= *_i64(a,uint32(A))
*_i64(a,uint32(e)+32)=a3
a4=a3
goto h
o: *_i64(a,uint32(e))= -1
Fn11511(m,2,8442270,e)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto g
i:S=j+32
goto p
q:n=C
o=u
ak:U=4
bA= *_i32(a,uint32(o+U))
D= *_i32(a,uint32(o))
V=8
W= *_i32(a,uint32(o+V))
*_i32(a,uint32(n+V))=W
*_i32(a,uint32(n+U))=bA
*_i32(a,uint32(n))=D
if W&65280!=0{goto al
}
am:X=12
bC= *_i32(a,uint32(o+X))
*_i32(a,uint32(n+X))=bC
Y=16
Z=o+Y
if Z!=T{n=n+Y
o=Z
goto ak
}
goto e
al:bB= *_i32(a,uint32(D))
*_i32(a,uint32(D))=bB+1
goto am
r:v=C
ab=aa
w=u
an:b0= *_i64(a,uint32(w)+8)
*_i64(a,uint32(v)+8)=b0
b1= *_i64(a,uint32(w))
*_i64(a,uint32(v))=b1
ac=16
ad=v+ac
ae=w+ac
af=ab-1
if af!=0{v=ad
ab=af
w=ae
goto an
}
ag=ad
ah=ae
goto s
c:Fn14151(m)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ao:Fn14149(m,9722699)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
u:if aq== -2{goto ao
}
goto c
v:ar=0
*_i32(a,uint32(b)+28)=ar
*_i64(a,uint32(b)+40)=3
as=base.I32_wrap_i64(i)
at=268435455
au=as&at
*_i32(a,uint32(b)+52)=au
av=base.I32_wrap_i64(int64(uint64(i)>>28))&at
*_i32(a,uint32(b)+56)=av
a6=int64(uint64(i)>>56)
*_u32(a,uint32(b)+60)=uint32(a6)
if av!=0{goto ap
}
aw=base.B2i32(au!=ar)
aq:if a6==0{goto ar
}
ax=3
as: *_i32(a,uint32(b)+36)=ax
*_i32(a,uint32(b)+48)=c+ -12
ay=c+ -44
Fn14156(m,ay,ay,c+-28)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
*_i32(a,uint32(b)+60)=0
*_i64(a,uint32(b)+52)=1
*_i64(a,uint32(b)+36)=12884901889
az=1
*_i32(a,uint32(b)+44)=az
aA=as&az
*_i32(a,uint32(b)+48)=c+ -12
aB=c+ -44
Fn14156(m,aB,aB,c+-28)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(b)+28)
if bK==1{G=aA
k=i
goto j
}
E=aA
goto w
ap:aw=2
goto aq
ar:ax=aw
goto as
x:aI=0
goto A
y:aH=aF-base.I32_clz(aG)+32
goto z
B:aL=0
*_i32(a,uint32(b)+60)=aL
*_i64(a,uint32(b)+52)=0
*_i32(a,uint32(b)+44)=aL
*_i64(a,uint32(b)+36)=12884901888
*_i32(a,uint32(b)+48)=c+ -12
aM=Fn31601(m,c+-28,f)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if aM==0{goto Q
}
if aM!= -2{goto c
}
Fn14149(m,9722699)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
C:ba=i
goto D
E:aN=0
*_i32(a,uint32(b)+60)=aN
*_i64(a,uint32(b)+52)=1
*_i32(a,uint32(b)+44)=aN
*_i64(a,uint32(b)+36)=12884901889
*_i32(a,uint32(b)+48)=c+ -12
aO=Fn31601(m,c+-28,c+-60)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if aO==0{goto P
}
if aO!= -2{goto c
}
Fn14149(m,9722699)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
F:aV=0
goto I
G:aU=aS-base.I32_clz(aT)+32
goto H
J:aZ=2
goto K
L:a0=aZ
goto M
N: *_i32(a,uint32(b)+44)=1
goto O
}
func Fn2846(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var bi,b,Q,h,i,R,j,s,S,T,k,c,U,V,W,X int32
var Y,Z,t,aa,ab,ac,u,v,ad,ae,af,ag,ah,w,x,ai int32
var aj,ak,l,n,y,al,am,an,ao,ap,aq,ar,as,at,z,au int32
var av,aw,A,ax,ay,az,aA,aB,aC,B,C,aD,aE,o,e,D int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,E,aO,aP,aQ,F,aR,aS int32
var aT,aU,aV,aW,G,H,aX,aY,f,aZ,p,q,I,J,K,r int32
var d,a0,a1,a2,a3,a4,a5,a6,L,a7,a8,a9,N,ba,bb,bc int32
var bd,be,bf,bg,O,P,g,bh int32
bi=m.G0
b=bi-16
m.G0=b
if l2==0{Q=int32(uint32(l3)>>3)
if 0<=Q-1{h=l0
i=l1
R=Q
for{j=4
s= *_i32(a,uint32(h))
S=16
T=int32(uint32(s)>>(uint(S)%32))
k= *_i32(a,uint32(h+j))
c=8
U=65280
V=(T^int32(uint32(k)>>(uint(c)%32)))&U
W=V<<(uint(c)%32)^(k&-65536|T)
X=W^V
Y=15728880
Z=17
t=(int32(uint32(X)>>(uint(j)%32))^W)&Y*Z^X
aa=2
ab=202116108
ac=5
u=(int32(uint32(t)>>(uint(aa)%32))^t)&ab*ac^t
v=1
ad=572662306
ae=3
*_i32(a,uint32(i+j))=(int32(uint32(u)>>(uint(v)%32))^u)&ad*ae^u
af=(s^k<<(uint(c)%32))&U
ag=s&65535|k<<(uint(S)%32)^af<<(uint(c)%32)
ah=ag^af
w=(int32(uint32(ah)>>(uint(j)%32))^ag)&Y*Z^ah
x=(int32(uint32(w)>>(uint(aa)%32))^w)&ab*ac^w
*_i32(a,uint32(i))=(int32(uint32(x)>>(uint(v)%32))^x)&ad*ae^x
ai=R-v
if ai!=0{h=h+c
i=i+c
R=ai
continue
}
break
break
}
}else{}
aj=l3& -8
ak=l0+aj
l= *_i32(a,uint32(ak)+4)
n=8
y= *_i32(a,uint32(ak))
al=16
am=int32(uint32(y)>>(uint(al)%32))
an=65280
ao=(int32(uint32(l)>>(uint(n)%32))^am)&an
ap=ao<<(uint(n)%32)^(l&-65536|am)
aq=ap^ao
ar=4
as=15728880
at=17
z=(int32(uint32(aq)>>(uint(ar)%32))^ap)&as*at^aq
au=2
av=202116108
aw=5
A=(int32(uint32(z)>>(uint(au)%32))^z)&av*aw^z
ax=1
ay=572662306
az=3
*_i32(a,uint32(b)+12)=(int32(uint32(A)>>(uint(ax)%32))^A)&ay*az^A
aA=(y^l<<(uint(n)%32))&an
aB=y&65535|l<<(uint(al)%32)^aA<<(uint(n)%32)
aC=aB^aA
B=(int32(uint32(aC)>>(uint(ar)%32))^aB)&as*at^aC
C=(int32(uint32(B)>>(uint(au)%32))^B)&av*aw^B
*_i32(a,uint32(b)+8)=(int32(uint32(C)>>(uint(ax)%32))^C)&ay*az^C
aD=l3&7
if aD==0{}else{base.MemoryCopy(m,l1+aj,b+8,aD)
}
}else{if l3==0{}else{aE=l0+l2&-8
o= *_i32(a,uint32(aE)+4)
e=8
D= *_i32(a,uint32(aE))
aF=16
aG=int32(uint32(D)>>(uint(aF)%32))
aH=65280
aI=(int32(uint32(o)>>(uint(e)%32))^aG)&aH
aJ=aI<<(uint(e)%32)^(o&-65536|aG)
aK=aJ^aI
aL=4
aM=15728880
aN=17
E=(int32(uint32(aK)>>(uint(aL)%32))^aJ)&aM*aN^aK
aO=2
aP=202116108
aQ=5
F=(int32(uint32(E)>>(uint(aO)%32))^E)&aP*aQ^E
aR=1
aS=572662306
aT=3
*_i32(a,uint32(b)+12)=(int32(uint32(F)>>(uint(aR)%32))^F)&aS*aT^F
aU=(D^o<<(uint(e)%32))&aH
aV=D&65535|o<<(uint(aF)%32)^aU<<(uint(e)%32)
aW=aV^aU
G=(int32(uint32(aW)>>(uint(aL)%32))^aV)&aM*aN^aW
H=(int32(uint32(G)>>(uint(aO)%32))^G)&aP*aQ^G
*_i32(a,uint32(b)+8)=(int32(uint32(H)>>(uint(aR)%32))^H)&aS*aT^H
aX=l2&7
aY=e-aX
if uint32(aY)<uint32(l3){f=aY
}else{f=l3
}
if f!=0{base.MemoryCopy(m,l1,b+8+aX,f)
}else{}
aZ=l3-f
if aZ==0{}else{p=l2&-8+l0+12
q=aZ
I=l1+f
for{J=4
K= *_i32(a,uint32(p-J))
r= *_i32(a,uint32(p))
d=8
a0=65280
a1=(K^r<<(uint(d)%32))&a0
a2=16
a3=a1<<(uint(d)%32)^(K&65535|r<<(uint(a2)%32))
a4=a3^a1
a5=15728880
a6=17
L=(int32(uint32(a4)>>(uint(J)%32))^a3)&a5*a6^a4
a7=2
a8=202116108
a9=5
N=(int32(uint32(L)>>(uint(a7)%32))^L)&a8*a9^L
ba=1
bb=572662306
bc=3
*_i32(a,uint32(b)+8)=(int32(uint32(N)>>(uint(ba)%32))^N)&bb*bc^N
bd=int32(uint32(K)>>(uint(a2)%32))
be=(bd^int32(uint32(r)>>(uint(d)%32)))&a0
bf=be<<(uint(d)%32)^(r&-65536|bd)
bg=bf^be
O=(int32(uint32(bg)>>(uint(J)%32))^bf)&a5*a6^bg
P=(int32(uint32(O)>>(uint(a7)%32))^O)&a8*a9^O
*_i32(a,uint32(b)+12)=(int32(uint32(P)>>(uint(ba)%32))^P)&bb*bc^P
if uint32(d)<=uint32(q){g=d
}else{g=q
}
if g!=0{base.MemoryCopy(m,I,b+8,g)
}else{}
bh=q-g
if bh!=0{p=p+8
q=bh
I=g+I
continue
}
break
break
}
}
}
}
m.G0=b+16
return
}
func Fn3134(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Z,aU,n,aa,o,x,b,ab,aV,ac,aW,aX,aY,p,aZ,y int32
var a0,ad,ae,af,h,z,A,a1,ag,a2,ah,ai,a3,aj,q,d int32
var ak,a4,al,a5,a6,a7,r,a8,B,am,an,ao,a9,l,C,D int32
var c,ap,ba,aq,bb,bc,bd,s,be,E,F,G,bf,H,I,ar int32
var J,as,t,K,L,at,au,av,N,aw,f,O,u,ax,bg,ay int32
var az,aA,P,bh,k,Q,R,aB,bi,bj,aC,i,S,T,U,bk int32
var aD,aE,aF,aG,bl,bm,aH,aI,V,e,aJ,bn,aK,bo,bp,bq int32
var v,br,W,aL,g int32
var aM,aN,aO,aP,bs,j,aQ,aR,X,Y,aS,aT int64
var bt,w float64
Z=0
aM=0
aU=m.G0
n=aU-16
m.G0=n
if l1==Z{g=Z
goto a
}
aa=0
*(*int32)(unsafe.Add(a,_consts[32]))=aa
if l0==aa{goto g
}
o=l0
v:x=o+2
b=int32(*_u16(a,uint32(o)))
ab=1
if uint32(b)<=55295{goto w
}
if uint32(b)<=65535{goto x
}
if 1114111<uint32(b){p=4756
goto c
}
aX=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[33])))
aY=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+aX<<1)+uint32(_consts[34])))
p=b&31+aY<<2
c:aZ=int32(*_u16(a,uint32(p<<1)+uint32(_consts[34])))
if ab<<(uint(aZ)%32)&28672!=0{y=ab
goto h
}
if 159<b{y=0
goto h
}
y=base.B2i32(b&-4==28)|base.B2i32(b==133)|base.B2i32(uint32(b-9)<5)
h:if y!=0{o=x
goto v
}
if b==45{aO=int64(-9223372036854775807-1)
goto i
}
aN=9223372036854775807
if b==43{aO=aN
goto i
}
ad=x
aP=aN
ae=b
y:af=ae-48
if uint32(af&65535)<=9{goto z
}
aT=aM
ai=l0
A:a3= *(*int32)(unsafe.Add(a,_consts[32]))
if a3==68{goto b
}
aj=ai-2
B:q=aj+2
d=int32(*_u16(a,uint32(q)))
ak=1
if uint32(d)<=55295{goto C
}
if uint32(d)<=65535{goto D
}
if 1114111<uint32(d){r=4756
goto d
}
a6=int32(*_u16(a,uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[33])))
a7=int32(*_u16(a,uint32(int32(uint32(d)>>4)&126+a6<<1)+uint32(_consts[34])))
r=d&31+a7<<2
d:a8=int32(*_u16(a,uint32(r<<1)+uint32(_consts[34])))
if ak<<(uint(a8)%32)&28672!=0{B=ak
goto j
}
if 159<d{B=0
goto j
}
B=base.B2i32(d&-4==28)|base.B2i32(d==133)|base.B2i32(uint32(d-9)<5)
j:if B!=0{aj=q
goto B
}
if l0+l1<<1==q{goto E
}
if l0!=q{goto b
}
an=int32(*_u16(a,uint32(l0)))
if uint32(an-45)<2{goto b
}
if an==0{goto b
}
g=0
a:m.G0=n+16
return g
b:ao=n+12
a9=m.G0
l=a9+ -64
m.G0=l
C=0
F:D=C+2
c=int32(*_u16(a,uint32(l0+C)))
ap=1
if uint32(c)<=55295{goto G
}
if uint32(c)<=65535{goto H
}
if 1114111<uint32(c){s=4756
goto e
}
bc=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[33])))
bd=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+bc<<1)+uint32(_consts[34])))
s=c&31+bd<<2
e:be=int32(*_u16(a,uint32(s<<1)+uint32(_consts[34])))
if ap<<(uint(be)%32)&28672!=0{E=ap
goto k
}
if 159<c{E=0
goto k
}
E=base.B2i32(c&-4==28)|base.B2i32(c==133)|base.B2i32(uint32(c-9)<5)
k:if E!=0{C=D
goto F
}
F=l0+D
G=F-2
switch c-43{case 0,2:goto I
default:}
H=G
I=c
J:if 9<uint32((I-48)&65535){goto K
}
ar=H
L:J=ar+2
as=int32(*_u16(a,uint32(J)))
if uint32((as-48)&65535)<10{ar=J
goto L
}
t=J
K=as
L=1
M:if K&65535!=46{goto N
}
at=t+2
au=int32(*_u16(a,uint32(t)+2))
if 9<uint32((au-48)&65535){f=at
O=au
u=L
goto l
}
av=at
O:N=av+2
aw=int32(*_u16(a,uint32(N)))
if uint32((aw-48)&65535)<10{av=N
goto O
}
f=N
O=aw
u=1
l:if O&65503!=69{goto m
}
if u==0{goto m
}
ax=int32(*_u16(a,uint32(f)+2))
switch ax-43{case 0,2:goto P
default:ay=f+2
az=ax
}
Q:if 9<uint32((az-48)&65535){k=f
goto n
}
aA=ay
R:P=aA+2
bh=int32(*_u16(a,uint32(P)))
if uint32((bh-48)&65535)<10{aA=P
goto R
}
k=P
n:Q=1
R=(k-l0-D+2)>>(uint(Q)%32)
if uint32(R)<64{i=l
S=Q
goto o
}
aB=R+1
if 32769<=uint32(aB){goto S
}
aC=l-(R+16)&-16
m.G0=aC
i=aC
S=Q
o:if uint32(G)<uint32(k){goto T
}
aF=i
U:aG=0
*_u8(a,uint32(aF))=uint8(aG)
bt=Fn13787(m,i,aG)
a=m.M
bl=m.ExcPending
if bl!=0{goto p
}
if base.B2i32(i==l)|S==0{goto V
}
W: *_i32(a,uint32(ao))=k
w=bt
X:m.G0=l- -64
aH= *_i32(a,uint32(n)+12)
if base.B2i32(aH==l0)&base.F64_eq(w,float64(0))!=0{goto q
}
aI=aH-2
Y:V=aI+2
e=int32(*_u16(a,uint32(V)))
aJ=1
if uint32(e)<=55295{goto Z
}
if uint32(e)<=65535{goto aa
}
if 1114111<uint32(e){v=4756
goto f
}
bp=int32(*_u16(a,uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[33])))
bq=int32(*_u16(a,uint32(int32(uint32(e)>>4)&126+bp<<1)+uint32(_consts[34])))
v=e&31+bq<<2
f:br=int32(*_u16(a,uint32(v<<1)+uint32(_consts[34])))
if aJ<<(uint(br)%32)&28672!=0{W=aJ
goto r
}
if 159<e{W=0
goto r
}
W=base.B2i32(e&-4==28)|base.B2i32(e==133)|base.B2i32(uint32(e-9)<5)
r:if W!=0{aI=V
goto Y
}
if V!=l0+l1<<1{goto q
}
if 18437736874454810623<uint64(base.I64_reinterpret_f64(w)<<1){goto ab
}
aL=5
if l3==0{g=aL
goto a
}
*_f64(a,uint32(l3))=w
g=aL
goto a
g: *(*int32)(unsafe.Add(a,_consts[32]))=68
goto b
w:aV=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[34])))
p=b&31+aV<<2
goto c
x:if uint32(b)<56320{goto ac
}
ac=0
ad:aW=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+ac)+uint32(_consts[34])))
p=b&31+aW<<2
goto c
ac:ac=640
goto ad
i:a0=int32(*_u16(a,uint32(x)))
ad=o+4
aP=aO
ae=a0
goto y
z:bs=base.I64_rem_u_s(aP,int64(10))
h=ad
z=0
j=aM
A=af
s:if z&1!=0{goto ae
}
if 922337203685477580<uint64(j){goto af
}
aQ=base.I64_extend_i32_u(A)&65535
aR=922337203685477580
if j!=aR{goto t
}
if uint64(aQ)<=uint64(bs){goto t
}
X=aR
u:a1=int32(*_u16(a,uint32(h)))
ag=a1-48
if 9<uint32(ag&65535){goto g
}
h=h+2
z=1
j=X
A=ag
goto s
ag:if b==45{goto ah
}
aS=Y
ai:aT=aS
ai=h
goto A
t:Y=j*10+aQ
a2=int32(*_u16(a,uint32(h)))
ah=a2-48
if uint32(ah&65535)<10{goto aj
}
goto ag
ae:X=j
goto u
af:X=j
goto u
aj:h=h+2
z=0
j=Y
A=ah
goto s
ah:aS=0-Y
goto ai
C:a4=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[34])))
r=d&31+a4<<2
goto d
D:if uint32(d)<56320{goto ak
}
al=0
al:a5=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454+al)+uint32(_consts[34])))
r=d&31+a5<<2
goto d
ak:al=640
goto al
E:am=4
if l2==0{g=am
goto a
}
*_i64(a,uint32(l2))=aT
g=am
goto a
G:ba=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[34])))
s=c&31+ba<<2
goto e
H:if uint32(c)<56320{goto am
}
aq=0
an:bb=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+aq)+uint32(_consts[34])))
s=c&31+bb<<2
goto e
am:aq=640
goto an
I:bf=int32(*_u16(a,uint32(F)))
H=F
I=bf
goto J
K:t=H
K=I
L=0
goto M
N:f=t
O=K
u=L
goto l
ao: *_i32(a,uint32(ao))=l0
w=float64(0)
goto X
m:if u==0{goto ao
}
k=f
goto n
P:bg=int32(*_u16(a,uint32(f)+4))
ay=f+4
az=bg
goto Q
S:bi=Fn11462(m,aB)
a=m.M
bj=m.ExcPending
if bj==0{i=bi
S=0
goto o
}
p:return 0
T:T=i
U=G
ap:bk=int32(*_u8(a,uint32(U)))
*_u8(a,uint32(T))=uint8(bk)
aD=T+1
aE=U+2
if uint32(aE)<uint32(k){T=aD
U=aE
goto ap
}
aF=aD
goto U
V:Fn11415(m,i)
a=m.M
bm=m.ExcPending
if bm!=0{goto p
}
goto W
q:g=0
goto a
Z:bn=int32(*_u16(a,uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[34])))
v=e&31+bn<<2
goto f
aa:if uint32(e)<56320{goto aq
}
aK=0
ar:bo=int32(*_u16(a,uint32(int32(uint32(e)>>4)&268435454+aK)+uint32(_consts[34])))
v=e&31+bo<<2
goto f
aq:aK=640
goto ar
ab:g=0
goto a
}
func Fn3322(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,aP,c,aQ,aR,X,aS,Y,aT,Z,aU,aV,z,aW,aX,aa int32
var ab,aY,ac,ad,ae,af,ag,ah,aZ,A,a0,b,ai,a1,a2,aj int32
var ak,al,am,an,B,f,a3,j,a4,a5,a6,a7,ao,a8,C,ap int32
var a9,ba,bb,D,g,aq,bc,q,bd,ar,h,be,bf,as,E,F int32
var bg,bh,k,bi,l,r,bj,at,au,av,aw,ax,s,t,ay,u int32
var bk,az,v,bl,aA,G,aB,bm,bn,bo,bp,aC,bq,aD,H,I int32
var w,J,K,aE,L,aF,br,N,O,P,aG,aH,aI,Q,aJ,R int32
var aK,aL,bs,S,bt,n,bu,d,bv,bw,x,bx,i,by,bz,bA int32
var bB,o,bC,bD,bE,bF,bG,e,bH,bI,y,bJ,bK,bL,bM,bN int32
var aM,aN,T,U,V,W,bO int32
var aO,bP,bQ,bR int64
_,_=a5,bJ
p=0
aP=m.G0
c=aP-48
m.G0=c
Fn3096(m,p)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(c)+44)=0
aR= *_i32(a,uint32(l0)+28)
if aR!=3{goto r
}
Y=l0+48
aT=int32(*_u8(a,uint32(l0)+56))
if aT==6{goto s
}
Z=1
aU=Fn11520(m,Y,Z)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{aM=Z
aN=Y
goto j
}
s:z=l0- -64
aW=int32(*_u8(a,uint32(l0)+72))
if aW==6{goto t
}
aa=2
ab=Fn11520(m,z,aa)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if ab==0{aM=aa
aN=z
goto j
}
ac=ab
u:ad=int32(*_u8(a,uint32(l0)+88))
if ad==3{A=1
goto k
}
ae=2
if ad!=ae{goto v
}
A=0
k:Fn34412(m,c+8,ac+20)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
b=c+44
ai=c+8
a1=int32(*_u8(a,uint32(ai)+4))
switch a1{case 0:al=9844351
goto l
case 1:goto w
case 2:goto x
default:}
base.Wasm_trap_unreachable()
for{}
a:return
d:m.G0=c+48
return
e:Fn11503(m,W,T,0,V,U)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto d
r:X=3
Fn11502(m,X,X)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
T=p
U=p
V=p
W=1
goto e
j:T=aM
U=aN
V=4
W=9
goto e
t:aX= *_i32(a,uint32(z))
ac=aX
goto u
y:A=base.B2i32(ah!=0)
goto k
v:af=3
ag=l0+80
ah=Fn11523(m,ag,af)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if ah!=2{goto y
}
T=af
U=ag
V=ae
W=9
goto e
f:bJ=Fn34397(m,c+8)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if y==0{goto z
}
Fn3150(m,y,l1)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto d
m:an=0
B=m.G0
f=B+ -64
m.G0=f
Fn34446(m,B+-56,am,1,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
j=Fn35679(m,0,9148276,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=Fn35666(m,j,9148502,j,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(f)+8)
ao=Fn35666(m,j,a7,0,b)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
C= *_i32(a,uint32(b))
if j==0{D=C
g=ao
goto n
}
if C!=2{D=C
g=ao
goto n
}
ap=0
*_i32(a,uint32(b))=ap
a9=Fn35666(m,j,9424170,ap,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(b))
D=bb
g=a9
n:if 0<D{d=an
goto c
}
aq=0
bc= *_i32(a,uint32(b))
if bc<=aq{goto A
}
ar=aq
B:h=ar
C:be= *_i32(a,uint32(b))
if 0<be{d=h
goto c
}
if g==0{goto D
}
bf= *_i32(a,uint32(g)+108)
as=bf
E:if as<=0{goto g
}
E=an
F:F=Fn35656(m,g,E,B+-60,b)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(f)+4)
k=Fn34278(m,bh+1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if k==0{goto G
}
l= *_i32(a,uint32(f)+4)
if l<=0{goto o
}
if l&1!=0{goto H
}
av=F
aw=k
ax=l
I:if l==1{goto o
}
s=av
t=aw
ay=ax+2
J:u=int32(*_u16(a,uint32(s)))
if uint32(u)<=127{goto K
}
L:az=0
M: *_u8(a,uint32(t))=uint8(az)
v=int32(*_u16(a,uint32(s+2)))
if uint32(v)<=127{goto N
}
O:aA=0
P: *_u8(a,uint32(t+1))=uint8(aA)
G=2
aB=ay-G
if G<aB{s=s+4
t=t+G
ay=aB
goto J
}
o:bm= *_i32(a,uint32(f)+4)
bn=0
*_u8(a,uint32(k+bm))=uint8(bn)
Fn35288(m,h,k,1,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(b))
if 0<bp{goto g
}
aC=E+1
if g==0{goto Q
}
bq= *_i32(a,uint32(g)+108)
aD=bq
R:if aC<aD{E=aC
goto F
}
g:H= *_i32(a,uint32(b))
if A!=0{n=H
goto b
}
if 0<H{n=H
goto b
}
I=25888000
w=17
S:J= *_i32(a,uint32(I))
K=Fn37997(m,J)
a=m.M
if h==0{goto h
}
aE= *_i32(a,uint32(h)+4)
if aE==0{goto h
}
L=aE
T:aF= *_i32(a,uint32(L))
br=Fn37997(m,aF)
a=m.M
if br!=K{goto p
}
N=0
if K==N{R=N
goto q
}
O=J
P=aF
aG=K
U:aH=int32(*_u8(a,uint32(O)))
aI=int32(*_u8(a,uint32(P)))
if aH==aI{goto V
}
R=aH-aI
q:if R!=0{goto p
}
aL=1
W:if aL==0{goto X
}
if w==0{goto Y
}
Z:I=I+4
w=w-1
goto S
l:am=al
goto m
w:al=c+27
goto l
x:a2= *_i32(a,uint32(ai)+28)
aj= *_i32(a,uint32(a2)+4)
if aj!=0{goto aa
}
ak=9844351
ab:am=ak
goto m
aa:ak=aj
goto ab
c:Fn35641(m,g)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Fn35641(m,j)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
x=0
bx= *_i32(a,uint32(b))
if x<bx{o=x
goto i
}
if d==0{o=x
goto i
}
i=Fn34278(m,28)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if i==0{goto ac
}
if d!=0{goto ad
}
ae:bP= *(*int64)(unsafe.Add(a,_consts[35]))
*_i64(a,uint32(i))=bP
bB= *(*int32)(unsafe.Add(a,_consts[36]))
*_i32(a,uint32(i)+24)=bB
bQ= *(*int64)(unsafe.Add(a,_consts[37]))
*_i64(a,uint32(i)+16)=bQ
bR= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(i)+8)=bR
*_i32(a,uint32(i)+4)=d
o=i
i:bC=int32(*_u8(a,uint32(f)+16))
if bC!=0{goto af
}
ag:m.G0=f- -64
bF= *_i32(a,uint32(b))
if 0<bF{goto ah
}
e=Fn34278(m,112)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if e!=0{goto ai
}
*_i32(a,uint32(b))=7
y=0
goto f
A:q=Fn34278(m,16)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if q!=0{aO=0
*_i64(a,uint32(q)+8)=aO
*_i64(a,uint32(q))=aO
ar=q
goto B
}
*_i32(a,uint32(b))=7
h=0
goto C
D:as=0
goto E
G: *_i32(a,uint32(b))=7
goto g
H:r=int32(*_u16(a,uint32(F)))
if uint32(r)<=127{goto aj
}
ak:at=0
al: *_u8(a,uint32(k))=uint8(at)
au=1
av=F+2
aw=k+au
ax=l-au
goto I
aj:bj= *_i32(a,uint32(int32(uint32(r)>>3)&8188)+uint32(_consts[39]))
if int32(uint32(bj)>>(uint(r)%32))&1!=0{at=r
goto al
}
goto ak
K:bk= *_i32(a,uint32(int32(uint32(u)>>3)&8188)+uint32(_consts[39]))
if int32(uint32(bk)>>(uint(u)%32))&1!=0{az=u
goto M
}
goto L
N:bl= *_i32(a,uint32(int32(uint32(v)>>3)&8188)+uint32(_consts[39]))
if int32(uint32(bl)>>(uint(v)%32))&1!=0{aA=v
goto P
}
goto O
Q:aD=0
goto R
b:if n<=0{d=h
goto c
}
Fn35289(m,h)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
d=0
goto c
Y:bt= *_i32(a,uint32(b))
n=bt
goto b
h:aL=0
goto W
p:aK= *_i32(a,uint32(L)+4)
if aK!=0{L=aK
goto T
}
goto h
V:Q=1
aJ=aG-Q
if aJ!=0{O=O+Q
P=P+Q
aG=aJ
goto U
}
R=N
goto q
X:Fn35288(m,h,J,0,b)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
S= *_i32(a,uint32(b))
if 0<S{n=S
goto b
}
if w!=0{goto Z
}
n=S
goto b
ac: *_i32(a,uint32(b))=7
Fn35289(m,d)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
o=x
goto i
ad:bA= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d))=bA
goto ae
af:bD= *_i32(a,uint32(f)+8)
Fn34280(m,bD)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto ag
ah:Fn35233(m,o)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
y=0
goto f
ai: *_i32(a,uint32(e)+104)=32
bI=2
*_u16(a,uint32(e)+8)=uint16(bI)
*_i32(a,uint32(e)+108)=o
*_i32(a,uint32(e)+100)=e+68
*_i32(a,uint32(e)+4)=26254004
*_i32(a,uint32(e))=26274772
y=e
goto f
z:bL= *_i32(a,uint32(c)+44)
Fn3101(m,bL,9001218)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
}
func Fn3972(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,x,y,ai,o,z,aj,A,B,C,D,ak,al,am,an,E int32
var F,G,ao,H,I,J,K,p,b,e,L,i,N,ap,j,c int32
var q,f,d,O,aq,P,ar,r,Q,R,S,as,at,au,T,av int32
var U,k,s,l,V,t,u,n,W,X,Y,Z,aw,ax,ay,g int32
var aa,ab,ac,ad,az,aA,aB,aC,v,ae,af,ag,ah,aD,aE,aF int32
var aG,w int32
h=0
*_i32(a,uint32(l0)+36)=h
x= *_i32(a,uint32(l0)+40)
if x!=0{goto g
}
h:H=h
I=h
J=h
K=0
i:p=K
b=H
e=I
L=x
i=J
d:if p==0{goto j
}
*_i32(a,uint32(l1))=e+1
l=int32(*_u8(a,uint32(e)))
V=L&255
if uint32(V)<160{goto k
}
t=193
l: *_i32(a,uint32(l0)+28)=t
if uint32(l)<127{goto m
}
u=65
n: *_i32(a,uint32(l0)+24)=u
n=base.I32_extend8_s(l)
if n< -3{goto e
}
if 192<uint32((l-127)&255){goto e
}
if 0<=n{goto o
}
p:W= *_i32(a,uint32(l0)+16)
if W==0{goto q
}
X= *_i32(a,uint32(l0)+20)
if uint32(i)<uint32(X+b){goto r
}
Z=X<<2
if Z!=0{goto s
}
t:ax= *_i32(a,uint32(l0)+12)
ay= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=ax+ay
a:p=0
goto d
b:return w
u:an= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(an){goto v
}
F= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(l0)+8)
if uint32(G)<=uint32(F){goto w
}
*_i32(a,uint32(l0)+40)=0
ao= *_i32(a,uint32(l1))
H=F
I=ao
J=G
K=1
goto i
g:y=1
ai=int32(*_u8(a,uint32(l0)+33))
if ai!=y{goto u
}
o=0
*_i32(a,uint32(l0)+40)=o
*_u8(a,uint32(l0)+33)=uint8(o)
z= *_i32(a,uint32(l0)+16)
if z==o{w=y
goto b
}
aj= *_i32(a,uint32(l0)+8)
A= *_i32(a,uint32(l0)+20)
B= *_i32(a,uint32(l0)+12)
if uint32(aj)<uint32(A+B){goto x
}
D=A<<2
if D!=0{goto y
}
z:al= *_i32(a,uint32(l0)+12)
am= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=al+am
goto h
x:C=1
*_i32(a,uint32(l0)+40)=C
*_u8(a,uint32(l0)+33)=uint8(C)
return 15
y:ak= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,ak+B<<2,z,D)
goto z
v:E=14
*_i32(a,uint32(l0)+36)=E
w=E
goto b
w:return 15
j:N= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(N){goto A
}
ap= *_i32(a,uint32(l0)+12)
j=N
c=ap
B:q= *_i32(a,uint32(l0)+8)
if uint32(q)<=uint32(c){w=15
goto b
}
f=j+1
*_i32(a,uint32(l1))=f
d=int32(*_u8(a,uint32(j)))
if uint32(d)<=128{goto C
}
if uint32((d+95)&255)<=62{goto D
}
r=d&255
if uint32(r)<160{goto c
}
if r==224{goto c
}
if r==252{goto c
}
Q= *_i32(a,uint32(l0)+16)
if Q==0{goto E
}
R= *_i32(a,uint32(l0)+20)
if uint32(q)<uint32(R+c){goto F
}
S=R<<2
if S!=0{goto G
}
H:at= *_i32(a,uint32(l0)+12)
au= *_i32(a,uint32(l0)+20)
T=at+au
*_i32(a,uint32(l0)+12)=T
av= *_i32(a,uint32(l1))
k=av
s=T
f:if uint32(k)<uint32(l2){j=k
c=s
goto B
}
return 0
A:return 0
C:O=c+1
*_i32(a,uint32(l0)+12)=O
aq= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aq+c<<2))=d
k=f
s=O
goto f
D:P=c+1
*_i32(a,uint32(l0)+12)=P
ar= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ar+c<<2))=d+65216
k=f
s=P
goto f
c:if uint32(l2)<=uint32(f){goto I
}
p=1
b=c
e=f
L=d
i=q
goto d
E:return 1
F: *_i32(a,uint32(l1))=j
return 15
G:as= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,as+c<<2,Q,S)
goto H
I:U=14
*_i32(a,uint32(l0)+36)=U
*_i32(a,uint32(l0)+40)=d
return U
k:t=129
goto l
m:u=64
goto n
e:g=l-u+(V-t)*188
*_i32(a,uint32(l0)+24)=g
if 11104<=uint32(g){goto J
}
if uint32(g-8836)<=1879{goto K
}
v= *_i32(a,uint32(g<<2)+uint32(_consts[40]))
*_i32(a,uint32(l0)+24)=v
if v==2097151{goto L
}
*_i32(a,uint32(l0)+12)=b+1
aG= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aG+b<<2))=v
goto a
o: *_i32(a,uint32(l1))=e
goto p
q:return 1
r:Y=1
*_i32(a,uint32(l0)+40)=Y
*_u8(a,uint32(l0)+33)=uint8(Y)
return 15
s:aw= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,aw+b<<2,W,Z)
goto t
J:if 0<=n{goto M
}
N:aa= *_i32(a,uint32(l0)+16)
if aa==0{goto O
}
ab= *_i32(a,uint32(l0)+20)
if uint32(i)<uint32(ab+b){goto P
}
ad=ab<<2
if ad!=0{goto Q
}
R:aA= *_i32(a,uint32(l0)+12)
aB= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=aA+aB
goto a
M: *_i32(a,uint32(l1))=e
goto N
O:return 1
P:ac=1
*_i32(a,uint32(l0)+40)=ac
*_u8(a,uint32(l0)+33)=uint8(ac)
return 15
Q:az= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,az+b<<2,aa,ad)
goto R
K: *_i32(a,uint32(l0)+12)=b+1
aC= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aC+b<<2))=g+48508
goto a
L:if 0<=n{goto S
}
T:ae= *_i32(a,uint32(l0)+16)
if ae==0{goto U
}
af= *_i32(a,uint32(l0)+20)
if uint32(i)<uint32(af+b){goto V
}
ah=af<<2
if ah!=0{goto W
}
X:aE= *_i32(a,uint32(l0)+12)
aF= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=aE+aF
goto a
S: *_i32(a,uint32(l1))=e
goto T
U:return 1
V:ag=1
*_i32(a,uint32(l0)+40)=ag
*_u8(a,uint32(l0)+33)=uint8(ag)
return 15
W:aD= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,aD+b<<2,ae,ah)
goto X
}
func Fn4612(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,D,E,j,p,q,b,F,G,H,I,J,K,L,N,k int32
var O,P,Q,R,r,S,s,h,e,T,U,V,W,t,g,u int32
var v,l,X,Y,Z,aa,w,ab,ac,ad,ae,x,af,ag,ah,ai int32
var n,aj,ak,al,am,an,ao,ap,aq,y,i,ar,as,at,au,av int32
var aw,ax,ay,az,aA,aB,aC,o,aD,aE,aF,aG,aH,aI,aJ,aK int32
var aL,z,d,aM,aN,aO,aP,A,aQ,aR,aS,B,aT,aU,aV,c int32
var f,aW int32
C=m.G0
D=m.G4
if C-D<65536{goto m
}
E=m.G0
m.G0=E-32
j=l0-66
p=l0& -3
q=l0+ -64
f:b= *_i32(a,uint32(l1)+28)
switch b&15-1{case 0:goto n
case 1:goto o
case 2:goto p
case 3:goto q
case 4:goto r
default:}
switch l0-14{case 0:d=32
goto c
case 1:goto s
default:case 13:goto t
}
if l0!=92{goto i
}
if b!=16{goto i
}
F= *_i32(a,uint32(l1)+24)
G= *_i32(a,uint32(l1)+16)
H=m.T0[G].(func(*base.Module,int32,int32)int32)(m,165,F)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if 0<=H{goto d
}
f= -1
e:aW=m.G0
m.G0=aW+32
return f
m:base.Wasm_trap_unreachable()
for{}
b:f=c
goto e
d:c=0
goto b
h:if uint32(l0)<=127{goto u
}
A= *_i32(a,uint32(l1)+16)
if uint32(l0-161)<=62{goto v
}
B= -1
aT= *_i32(a,uint32(l1)+24)
aU=m.T0[A].(func(*base.Module,int32,int32)int32)(m,B,aT)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU<0{c=B
goto b
}
goto d
c: *_i32(a,uint32(l1)+28)=d
goto d
w:if p==64{goto x
}
z=144
y:d=z
goto c
z:aL=int32(*_u8(a,uint32(j)+uint32(_consts[41])))
d=aL
goto c
s:d=0
goto c
r:if base.B2i32(uint32(j)<9)&int32(base.Ui32(int32(449))>>(uint(j)%32))!=0{goto z
}
*_i32(a,uint32(l1)+28)=b& -16
o= -1
aD= *_i32(a,uint32(l1)+24)
aE= *_i32(a,uint32(l1)+16)
aF=m.T0[aE].(func(*base.Module,int32,int32)int32)(m,o,aD)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF<0{c=o
goto b
}
aH= *_i32(a,uint32(l1)+24)
aI= *_i32(a,uint32(l1)+16)
aJ=m.T0[aI].(func(*base.Module,int32,int32)int32)(m,40,aH)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if 0<=aJ{goto f
}
c=o
goto b
q:if int32(1)<<(uint(q)%32)&21!=0{goto A
}
y=1
B:if y==0{goto w
}
*_i32(a,uint32(l1)+28)=b& -16
i= -1
ar= *_i32(a,uint32(l1)+24)
as= *_i32(a,uint32(l1)+16)
at=m.T0[as].(func(*base.Module,int32,int32)int32)(m,i,ar)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at<0{c=i
goto b
}
av= *_i32(a,uint32(l1)+24)
aw= *_i32(a,uint32(l1)+16)
ax=m.T0[aw].(func(*base.Module,int32,int32)int32)(m,36,av)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax<0{c=i
goto b
}
az= *_i32(a,uint32(l1)+24)
aA= *_i32(a,uint32(l1)+16)
aB=m.T0[aA].(func(*base.Module,int32,int32)int32)(m,40,az)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if 0<=aB{goto f
}
c=i
goto b
p:if p==64{goto C
}
if base.B2i32(l0!=40)==0{goto D
}
*_i32(a,uint32(l1)+28)=b& -16
n= -1
aj= *_i32(a,uint32(l1)+24)
ak= *_i32(a,uint32(l1)+16)
al=m.T0[ak].(func(*base.Module,int32,int32)int32)(m,n,aj)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al<0{c=n
goto b
}
an= *_i32(a,uint32(l1)+24)
ao= *_i32(a,uint32(l1)+16)
ap=m.T0[ao].(func(*base.Module,int32,int32)int32)(m,36,an)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if 0<=ap{goto f
}
c=n
goto b
o:switch l0-36{case 0:goto E
default:case 4:goto F
}
*_i32(a,uint32(l1)+28)=b& -16
x= -1
af= *_i32(a,uint32(l1)+24)
ag= *_i32(a,uint32(l1)+16)
ah=m.T0[ag].(func(*base.Module,int32,int32)int32)(m,x,af)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if 0<=ah{goto f
}
c=x
goto b
n:r=b& -16
*_i32(a,uint32(l1)+28)=r
if uint32(l0-33)<=93{goto G
}
w= -1
ab= *_i32(a,uint32(l1)+24)
ac= *_i32(a,uint32(l1)+16)
ad=m.T0[ac].(func(*base.Module,int32,int32)int32)(m,w,ab)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if 0<=ad{goto d
}
c=w
goto b
t:d=b+2
goto c
i:if l0!=126{goto j
}
if b!=16{goto j
}
J= *_i32(a,uint32(l1)+24)
K= *_i32(a,uint32(l1)+16)
L=m.T0[K].(func(*base.Module,int32,int32)int32)(m,8254,J)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto d
}
f= -1
goto e
a:return 0
j:k=l0-33
if 62<uint32(k){goto k
}
if b!=32{goto k
}
O= *_i32(a,uint32(l1)+24)
P= *_i32(a,uint32(l1)+16)
Q=m.T0[P].(func(*base.Module,int32,int32)int32)(m,l0+65344,O)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if 0<=Q{goto d
}
f= -1
goto e
k:if b!=128{goto H
}
if 118<uint32(k){goto h
}
I: *_i32(a,uint32(l1)+32)=l0
d=b+1
goto c
H:if 118<uint32(k){goto h
}
if b==144{goto I
}
goto h
G:S= *_i32(a,uint32(l1)+32)
s=l0+S*94
h=s-3135
if r==128{goto J
}
if uint32(h)<=7210{goto K
}
L:l= -1
l:X= *_i32(a,uint32(l1)+24)
Y= *_i32(a,uint32(l1)+16)
Z=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,l,X)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if 0<=Z{goto d
}
f= -1
goto e
J:e=s-3102
if uint32(e-1161)<=93{goto M
}
if uint32(h)<=7807{goto N
}
if uint32(e-8305)<=375{goto O
}
if uint32(e-10749)<=387{goto P
}
if uint32(e-8869)<1880{goto Q
}
t=0
R:g=t
g:if g<=0{goto S
}
u=g
T:l=u
goto l
M:T=int32(*_u16(a,uint32(e<<1)+uint32(_consts[42])))
g=T
goto g
N:U=int32(*_u16(a,uint32(h<<1)+uint32(_consts[43])))
g=U
goto g
O:V=int32(*_u16(a,uint32(e<<1)+uint32(_consts[44])))
g=V
goto g
P:W=int32(*_u16(a,uint32(e<<1)+uint32(_consts[45])))
g=W
goto g
Q:t=e+48475
goto R
S:u= -1
goto T
K:v=int32(*_u16(a,uint32(h<<1)+uint32(_consts[46])))
if v!=0{l=v
goto l
}
goto L
F:d=b+3
goto c
E:d=b+1
goto c
C:d=128
goto c
D:d=b+1
goto c
A:y=base.B2i32(4<uint32(q))
goto B
x:z=128
goto y
u:aM= *_i32(a,uint32(l1)+24)
aN= *_i32(a,uint32(l1)+16)
aO=m.T0[aN].(func(*base.Module,int32,int32)int32)(m,l0,aM)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if 0<=aO{goto d
}
f= -1
goto e
v:aQ= *_i32(a,uint32(l1)+24)
aR=m.T0[A].(func(*base.Module,int32,int32)int32)(m,l0+65216,aQ)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if 0<=aR{goto d
}
f= -1
goto e
}
func Fn4863(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var H,at,au,av,c,f,aw,I,ax,ay,e,J,K,L,N,az int32
var O,g,n,d,t,aA,u,aB,v,P,Q,aC,w,R,S,aD int32
var x,T,U,V,W,aE,o,X,y,z,Y,aF,aG,Z,aa,aH int32
var A,ab,ac,aI,B,ad,aJ,aK,aL,C,D,ae,aM,af,ag,E int32
var ah,ai,aN,aj,aO,ak,aP,aQ,al,p,aR,aS,aT,aU,h,am int32
var aV,aW,i,aX,aY,an,ao,aZ,a0,ap,a1,a2,aq,a3,a4,q int32
var F,a5,a6,a7,a8,ar,b,a9,as,ba,bb,bc,bd,be,j,G int32
var bf,bg,bh,bi,bj,bk,bl,r,bm,bn,k,bo,bp,bq,br,bs int32
var bt,bu,bv,bw,bx,by,l,bz,bA,bB,bC,bD,bE,s int32
_,_,_,_=a3,bf,bh,bz
H=0
at=m.G0
au=m.G4
if at-au<65536{goto h
}
av=m.G0
c=av-32
m.G0=c
*_i32(a,uint32(c)+12)=0
f=l1+20
aw=Fn38006(m,f,9358851)
a=m.M
if aw!=0{goto i
}
ay=m.G0
e=ay-8208
m.G0=e
J=Fn37997(m,f)
a=m.M
if J!=0{goto j
}
k:h=0
l:m.G0=e+8208
if h==0{goto m
}
aW=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if aW!=1{q=H
goto b
}
*_i32(a,uint32(c))=f
i=Fn13850(m,c+12,0,8608754,c)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(c)+12)
an=Fn13251(m,28089568,aY,i)
a=m.M
if an==0{q=i
goto b
}
ao= *_i32(a,uint32(an))
aZ= *_i32(a,uint32(ao)+16)
a0= *(*int32)(unsafe.Add(a,_consts[48]))
if aZ!=a0{q=i
goto b
}
ap= *_i32(a,uint32(ao)+20)
a1=Fn4864(m,ap,1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
aq= *_i32(a,uint32(c)+12)
if a1!=0{goto n
}
a3=Fn13311(m,28089568,aq,i)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
q=i
b:F=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if F==1{goto o
}
a7=Fn11470(m,1,568)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
ar=a7
p:b=Fn36507(m,ar)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if b==0{goto q
}
r:if b!=0{goto s
}
t:if F!=0{goto u
}
bd=Fn11470(m,1,8)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
j=bd
v:G=0
*_i32(a,uint32(j)+4)=G
*_u8(a,uint32(j))=uint8(F)
*_u16(a,uint32(j)+1)=uint16(G)
if b==G{goto w
}
*_i32(a,uint32(b)+104)=j
w:bf=Fn36484(m,b,h)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=Fn36443(m,b,13,1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn36548(m,h)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=Fn4864(m,b,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
r= *_i32(a,uint32(c)+12)
if bk==0{goto x
}
if r!=0{goto y
}
z: *_i32(a,uint32(l0))=b
A:s=0
c:m.G0=c+32
return s
h:base.Wasm_trap_unreachable()
for{}
i:I=0
Fn10898(m,I,2,8767923,I)
a=m.M
ax=m.ExcPending
if ax==0{*_i32(a,uint32(l0))=0
s= -1
goto c
}
a:return 0
j:K=f+J
L=44
N=Fn37989(m,f,L)
a=m.M
az=int32(*_u8(a,uint32(N)))
if az==L{goto B
}
O=0
C:g=f
n=O
d=H
D:if n!=0{goto E
}
u=Fn37997(m,g)
a=m.M
if u!=0{goto F
}
G:aB=0
*_u8(a,uint32(u+e))=uint8(aB)
v=K
H:P=91
Q=Fn37989(m,e,P)
a=m.M
aC=int32(*_u8(a,uint32(Q)))
if aC==P{goto I
}
w=0
J:if w!=0{goto K
}
U=e
L:V=58
W=Fn37989(m,U,V)
a=m.M
aE=int32(*_u8(a,uint32(W)))
if aE==V{goto M
}
o=0
N:if o==0{goto O
}
y=0
*_u8(a,uint32(o))=uint8(y)
*(*int32)(unsafe.Add(a,_consts[32]))=y
z=o+1
Y=Fn37980(m,z,y,10)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *(*int32)(unsafe.Add(a,_consts[32]))
if aG!=0{goto e
}
Z=32
aa=Fn37989(m,z,Z)
a=m.M
aH=int32(*_u8(a,uint32(aa)))
if aH==Z{goto P
}
A=0
Q:if A!=0{ad=A
goto f
}
ab=58
ac=Fn37989(m,z,ab)
a=m.M
aI=int32(*_u8(a,uint32(ac)))
if aI==ab{goto R
}
B=0
S:if B!=0{ad=B
goto f
}
C=Y
D=0
g:ae=Fn36546(m,d,e,C&65535,D,e+8204)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
af=int32(*_i8(a,uint32(v)))
ag=0
E=v+base.B2i32(base.B2i32(af==32)|base.B2i32(uint32(af-9)<5)!=ag)
ah=44
ai=Fn37989(m,E,ah)
a=m.M
aN=int32(*_u8(a,uint32(ai)))
if aN==ah{goto T
}
aj=ag
U:if E!=K{g=E
n=aj
d=ae
goto D
}
h=ae
goto l
B:O=N
goto C
V:if d!=0{goto W
}
X:goto k
E:t=n-g
if t!=0{goto Y
}
Z:aA=0
*_u8(a,uint32(t+e))=uint8(aA)
v=n+1
goto H
Y:base.MemoryCopy(m,e,g,t)
goto Z
F:base.MemoryCopy(m,e,g,u)
goto G
e:goto V
I:w=Q
goto J
K:R=93
S=Fn37989(m,w+1,R)
a=m.M
aD=int32(*_u8(a,uint32(S)))
if aD==R{goto aa
}
x=0
ab:if x!=0{goto ac
}
T=e
ad:U=T
goto L
aa:x=S
goto ab
ac:T=x+1
goto ad
M:o=W
goto N
O:X=0
C=X
D=X
goto g
f:aJ=Fn37980(m,ad+1,0,10)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *(*int32)(unsafe.Add(a,_consts[32]))
if aL!=0{goto e
}
C=Y
D=aJ
goto g
P:A=aa
goto Q
R:B=ac
goto S
T:aj=ai
goto U
W:if d==0{goto ae
}
aO= *_i32(a,uint32(d)+4)
ak=aO
af:if ak!=0{goto ag
}
Fn36468(m,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
al=int32(*_u8(a,uint32(d)))
if al&1!=0{goto ah
}
aU=al&252
*_u8(a,uint32(d))=uint8(aU)
d:goto X
ae:ak=0
goto af
ag:Fn36548(m,d)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto d
ah:p= *_i32(a,uint32(d)+104)
if p==0{Fn38023(m,d)
a=m.M
goto d
}
aR= *_i32(a,uint32(p)+508)
aS= *_i32(a,uint32(p)+496)
m.T0[aS].(func(*base.Module,int32,int32,int32))(m,p,d,aR)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto d
m:am=0
Fn10898(m,am,2,8827200,am)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(l0))=0
s= -1
goto c
n:Fn11415(m,aq)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(l0))=ap
Fn36548(m,h)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto A
o:a5=Fn11492(m,1,568)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
ar=a5
goto p
q:as=0
Fn10898(m,as,1,8908792,as)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto r
s: *_i32(a,uint32(b)+504)=3633
*_i32(a,uint32(b)+496)=3632
*_i32(a,uint32(b)+500)=3631
*_i32(a,uint32(b)+508)=0
*_i32(a,uint32(b)+492)=3634
goto t
u:bb=Fn11492(m,1,8)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
j=bb
goto v
x:if r!=0{goto ai
}
aj:if b==0{goto ak
}
bn= *_i32(a,uint32(b)+104)
k=bn
al:Fn36509(m,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=int32(*_u8(a,uint32(k)))
if bp==1{goto am
}
Fn11415(m,b)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
an:br=int32(*_u8(a,uint32(k)))
if br==1{goto ao
}
Fn11415(m,k)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
ap: *_i32(a,uint32(l0))=0
s= -1
goto c
ai:Fn11415(m,r)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto aj
ak:k=0
goto al
am:Fn38023(m,b)
a=m.M
goto an
ao:Fn38023(m,k)
a=m.M
goto ap
y:bt= *(*int32)(unsafe.Add(a,_consts[48]))
bu=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if bu&128!=0{goto aq
}
bx=Fn11436(m)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
l=bx
ar: *_i32(a,uint32(l)+20)=b
*_i32(a,uint32(l)+16)=bt
*_i32(a,uint32(l))=1
*_i32(a,uint32(c)+24)=13
*_i32(a,uint32(c)+16)=l
bz=Fn13293(m,28089568,r,q,c+16)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *_i32(a,uint32(c)+12)
Fn11415(m,bB)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto z
aq:bv=Fn11413(m,24)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
l=bv
goto ar
}
func Fn5708(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var E,as,b,at,F,h,au,av,aw,l,G,ax,ay,az,H,aA int32
var aB,aC,aD,i,c,aE,n,aF,aG,aH,aI,aJ,I,J,o,p int32
var K,aK,L,aL,N,q,O,r,aM,aN,P,aO,Q,f,aP,s int32
var aQ,aR,aS,aT,aU,aV,aW,R,e,d,aX,aY,S,T,U,aZ int32
var a0,a1,a2,a3,a4,t,V,a5,j,W,a6,X,a7,Y,a8,u int32
var v,w,Z,aa,ab,x,ac,y,a9,ad,ba,bb,bc,bd,be,bf int32
var ae,af,ag,bg,k,ah,bh,ai,bi,aj,bj,z,A,B,ak,al int32
var am,C,an,D,bk,ao,bl,bm,bn,bo,bp,bq,ap,aq,br,bs int32
var bt,bu,bv,bw,bx,by,bz,ar,bA,bB,bC,bD,bE,bF,bG,g int32
_,_=bs,by
E=0
as=m.G0
b=as-128
m.G0=b
at=Fn37997(m,l1)
a=m.M
F=2
h=Fn5851(m,l1,at,E,F,F)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if h==0{goto n
}
aw= *_i32(a,uint32(h)+16)
l=0
G=Fn5892(m,h+20,aw,l,l,l)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=int32(*_u8(a,uint32(h)+4))
if ay&64!=0{goto h
}
az= *_i32(a,uint32(h))
H=az-1
*_i32(a,uint32(h))=H
if H!=0{goto h
}
Fn11415(m,h)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
h:aB=int32(*(*uint8)(unsafe.Add(a,_consts[50])))
if aB!=1{goto i
}
if G!=0{goto o
}
p: *_i32(a,uint32(b)+16)=l1
Fn11194(m,l0,l3,l2,37,9065459,b+16)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
e:g=0
b:m.G0=b+128
return g
a:return 0
n: *_i32(a,uint32(b))=l1
Fn11194(m,l0,l3,l2,16,8456402,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
g=E
goto b
f:Fn9400(m,c)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
g=1
goto b
i:i=0
c=Fn5868(m,l0,l3,l1,8437053,l2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if c==0{g=i
goto b
}
n= *_i32(a,uint32(c))
if n==0{goto j
}
aF= *_i32(a,uint32(c)+12)
if aF==0{goto j
}
aG= *_i32(a,uint32(c)+20)
if aG!=0{goto q
}
j:Fn9400(m,c)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(b)+32)=l1
Fn11194(m,l0,l3,l2,61,9590796,b+32)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
g=i
goto b
o:aC=int32(*_u8(a,uint32(G)+268))
if aC&128!=0{goto i
}
goto p
q:aJ= *_i32(a,uint32(n)+16)
if aJ==4{goto r
}
s:Fn9400(m,c)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(b)+112)=l1
Fn11194(m,l0,l3,l2,44,9590617,b+112)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
g=i
goto b
t:P= *_i32(a,uint32(c)+12)
aO= *_i32(a,uint32(P)+16)
Q=0
f=Fn5892(m,P+20,aO,Q,Q,b+124)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
s= *_i32(a,uint32(c)+20)
if f==0{goto u
}
aW= *_i32(a,uint32(s)+16)
R=1
e=aW-R
d=Fn5894(m,f,s+21,e,2,b+124,R)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if d==0{goto v
}
t=int32(*_u16(a,uint32(d)+122))
if t&4!=0{goto g
}
V= *_i32(a,uint32(f)+60)
if V!=0{goto w
}
x:ag= *_i32(a,uint32(f)+116)
if ag==0{goto g
}
bg= *_i32(a,uint32(f)+112)
k=bg+24
ah=ag<<5
y:bh=int32(*_u8(a,uint32(k-16)))
if bh==0{goto c
}
ai= *_i32(a,uint32(k))
bi= *_i32(a,uint32(ai)+16)
if uint32(bi)<uint32(e){goto c
}
aj=ai+20
bj= *_i32(a,uint32(c)+20)
z=0
if e==z{D=z
goto k
}
A=aj
B=bj+21
ak=e
z:al=int32(*_u8(a,uint32(A)))
am=int32(*_u8(a,uint32(B)))
if al==am{goto A
}
D=al-am
k:if D!=0{goto c
}
bk=int32(*_u8(a,uint32(e+aj)))
if bk!=47{goto c
}
ao=0
Fn11194(m,l0,l3,l2,27,8394190,ao)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm=int32(*_u8(a,uint32(d)+122))
if bm&32!=0{goto B
}
C:Fn9400(m,c)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
g=ao
goto b
r:I=n+20
J=8683553
if I==J{goto D
}
o=I
p=J
K=4
E:aK=int32(*_u8(a,uint32(o)))
L=int32(*_u8(a,uint32(aK)+uint32(_consts[51])))
aL=int32(*_u8(a,uint32(p)))
N=int32(*_u8(a,uint32(aL)+uint32(_consts[51])))
if L==N{goto F
}
r=L-N
l:if r==0{goto t
}
goto s
D:r=0
goto l
G:r=0
goto l
F:q=1
O=K-q
if O!=0{o=o+q
p=p+q
K=O
goto E
}
goto G
u:aQ= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+48)=s+21
*_i32(a,uint32(b)+52)=aQ
aR= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+56)=aR
Fn11194(m,l0,l3,l2,27,8625083,b+48)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(b)+124)
Fn11415(m,aT)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn9400(m,c)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
g=i
goto b
v:aY= *_i32(a,uint32(c)+20)
S=aY+21
T= *_i32(a,uint32(c)+12)
U= *_i32(a,uint32(b)+124)
if U!=0{goto H
}
*_i32(a,uint32(b)+68)=T
*_i32(a,uint32(b)+64)=S
Fn11194(m,l0,l3,l2,16,8456145,b- -64)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn9400(m,c)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto e
H: *_i32(a,uint32(b)+88)=U
*_i32(a,uint32(b)+84)=T
*_i32(a,uint32(b)+80)=S
Fn11194(m,l0,l3,l2,27,8634347,b+80)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(b)+124)
Fn11415(m,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn9400(m,c)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto e
g:if t&32!=0{goto I
}
bx=t|6
*_u16(a,uint32(d)+122)=uint16(bx)
by=Fn5833(m,f,b+124)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
ar= *_i32(a,uint32(b)+124)
if ar==0{goto f
}
bA= *_i32(a,uint32(d)+48)
bB= *_i32(a,uint32(f))
*_i32(a,uint32(b)+104)=ar
*_i32(a,uint32(b)+100)=bB
*_i32(a,uint32(b)+96)=bA
Fn11194(m,l0,l3,l2,27,8634465,b+96)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn9400(m,c)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(b)+124)
Fn11415(m,bE)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto e
w:a5= *_i32(a,uint32(f)+56)
j=a5+24
W=V<<5
J:a6=int32(*_u8(a,uint32(j-16)))
if a6==0{goto d
}
X= *_i32(a,uint32(j))
a7= *_i32(a,uint32(X)+16)
if uint32(a7)<uint32(e){goto d
}
Y=X+20
a8= *_i32(a,uint32(c)+20)
u=0
if e==u{y=u
goto m
}
v=Y
w=a8+21
Z=e
K:aa=int32(*_u8(a,uint32(v)))
ab=int32(*_u8(a,uint32(w)))
if aa==ab{goto L
}
y=aa-ab
m:if y!=0{goto d
}
a9=int32(*_u8(a,uint32(e+Y)))
if a9!=47{goto d
}
ad=0
Fn11194(m,l0,l3,l2,27,8394190,ad)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=int32(*_u8(a,uint32(d)+122))
if bb&32!=0{goto M
}
N:Fn9400(m,c)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
g=ad
goto b
d:ae=32
af=W-ae
if af!=0{j=j+ae
W=af
goto J
}
goto x
L:x=1
ac=Z-x
if ac!=0{v=v+x
w=w+x
Z=ac
goto K
}
y=u
goto m
M:bc= *_i32(a,uint32(d)+48)
Fn11415(m,bc)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn11415(m,d)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto N
c:ap=32
aq=ah-ap
if aq!=0{k=k+ap
ah=aq
goto y
}
goto g
A:C=1
an=ak-C
if an!=0{A=A+C
B=B+C
ak=an
goto z
}
D=z
goto k
B:bn= *_i32(a,uint32(d)+48)
Fn11415(m,bn)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn11415(m,d)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto C
I:br= *_i32(a,uint32(c)+20)
bs=Fn13311(m,f+96,br+21,e)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(d)+48)
Fn11415(m,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Fn11415(m,d)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto f
goto f
}
func Fn6130(m*base.Module,l0 int32,l1 int32){a:=m.M
var ai,b,aj,ak,al,c,am,an,ao,ap,aq,ar,as,at,e,n int32
var au,H,av,I,aw,ax,ay,v,J,az,aA,aB,aC,aD,d,aE int32
var aF,aG,aH,aI,aJ,aK,aL,f,o,aM,K,aN,L,aO,aP,aQ int32
var w,N,aR,aS,aT,aU,aV,O,aW,aX,aY,p,aZ,P,Q,x int32
var g,y,k,R,z,S,T,q,r,U,V,a0,a1,a2,A,a3 int32
var a4,h,a5,a6,W,a7,B,a8,X,a9,ba,Y,bb,bc,bd,s int32
var be,Z,aa,C,i,D,l,ab,E,ac,ad,t,u,ae,af,bf int32
var bg,bh,F,bi,bj,j,bk,bl,ag,bm,G,bn,ah,bo int32
_,_,_,_=an,aF,aX,bc
ai=m.G0
b=ai-16
m.G0=b
aj= *_i32(a,uint32(l0)+28)
switch aj-1{case 0:goto i
case 1:goto j
default:}
Fn11495(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
b:m.G0=b+16
return
e:Fn11415(m,n)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Y=int32(*_u16(a,uint32(c)+148))
if Y==0{goto k
}
if Y&2!=0{goto f
}
s=Fn6501(m,c,b+12)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if s!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=2
goto b
g:Fn11415(m,o)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
O=int32(*_u16(a,uint32(d)+148))
if O==0{goto n
}
if O&2!=0{goto h
}
p=Fn6501(m,d,b+12)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if p!=0{goto o
}
p: *_i32(a,uint32(l1)+8)=2
goto b
j: *_i32(a,uint32(b)+8)=0
aC=int32(*_u8(a,uint32(l0)+24))
if aC==8{goto q
}
r:aE= *(*int32)(unsafe.Add(a,_consts[52]))
aF=Fn11970(m,aE,8421528,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
s: *_i32(a,uint32(l1)+8)=2
goto b
i: *_i32(a,uint32(b)+8)=0
ak=int32(*_u8(a,uint32(l0)+24))
if ak==8{goto t
}
u:am= *(*int32)(unsafe.Add(a,_consts[52]))
an=Fn11970(m,am,8421528,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
v: *_i32(a,uint32(l1)+8)=2
goto b
w:as=Fn6361(m,l0,c,9238195,b,b+4,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as== -1{goto x
}
e= *_i32(a,uint32(b)+4)
n= *_i32(a,uint32(b))
au=int32(*_u8(a,uint32(c)+148))
if au&2!=0{goto y
}
az=Fn6489(m,c,n,e)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if 0<=az{goto e
}
Fn11415(m,n)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
z:ap=Fn6590(m,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if 0<=ap{goto w
}
Fn6055(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto v
t:al= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(al-8))
if c!=0{goto z
}
goto u
a:return
x: *_i32(a,uint32(l1)+8)=2
goto b
y:H= *_i32(a,uint32(c)+164)
if H!=0{goto A
}
B:Fn13748(m,c+164,e)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(c)+164)
ay= *_i32(a,uint32(c)+168)
v=ay
J=ax
C:if e!=0{goto D
}
E: *_i32(a,uint32(c)+168)=e+v
goto e
A:av= *_i32(a,uint32(c)+172)
I= *_i32(a,uint32(c)+168)
if uint32(e)<uint32(av-I){v=I
J=H
goto C
}
goto B
D:base.MemoryCopy(m,v+J,n,e)
goto E
F:aK=Fn6358(m,l0,d,9238195,b,b+4,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK== -1{goto G
}
f= *_i32(a,uint32(b)+4)
o= *_i32(a,uint32(b))
aM=int32(*_u8(a,uint32(d)+148))
if aM&2!=0{goto H
}
aR=Fn6489(m,d,o,f)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if 0<=aR{goto g
}
Fn11415(m,o)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
I:aH=Fn6590(m,d)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if 0<=aH{goto F
}
Fn6055(m,d)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto s
q:aD= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(aD-8))
if d!=0{goto I
}
goto r
G: *_i32(a,uint32(l1)+8)=2
goto b
H:K= *_i32(a,uint32(d)+164)
if K!=0{goto J
}
K:Fn13748(m,d+164,f)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(d)+164)
aQ= *_i32(a,uint32(d)+168)
w=aQ
N=aP
L:if f!=0{goto M
}
N: *_i32(a,uint32(d)+168)=f+w
goto g
J:aN= *_i32(a,uint32(d)+172)
L= *_i32(a,uint32(d)+168)
if uint32(f)<uint32(aN-L){w=L
N=K
goto L
}
goto K
M:base.MemoryCopy(m,w+N,o,f)
goto N
n:aW= *_i32(a,uint32(b)+8)
aX=Fn6497(m,l0,l1,d,0,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
h:a2= *_i32(a,uint32(b)+8)
A=Fn6595(m,d)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(A)+8)=a2
*_i32(a,uint32(A))=4584
a4=int32(*_u8(a,uint32(d)+200))
*_u8(a,uint32(A)+4)=uint8(a4)
h= *_i32(a,uint32(l0)+16)
a5=int32(*_u8(a,uint32(l0)+24))
if a5!=10{goto O
}
B= *_i32(a,uint32(h)+8)
a8= *_i32(a,uint32(h)+12)
X= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l1)+8)=X
*_i32(a,uint32(l1)+4)=a8
*_i32(a,uint32(l1))=B
if X&65280==0{goto b
}
a9= *_i32(a,uint32(B))
*_i32(a,uint32(B))=a9+1
goto b
o:P=9314852
Q=int32(*_u8(a,uint32(p)))
if Q==0{goto P
}
x=p+1
g=P
y=6
k=Q
Q:R=int32(*_u8(a,uint32(g)))
if k!=R{q=g
r=k
goto c
}
if R==0{q=g
r=k
goto c
}
if y==0{q=g
r=k
goto c
}
z=1
S=g+z
T=int32(*_u8(a,uint32(x)))
if T!=0{x=x+z
g=S
y=y-z
k=T
goto Q
}
q=S
r=0
c:U=q
V=r
R:a0=int32(*_u8(a,uint32(U)))
Fn11415(m,p)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if V-a0==0{goto h
}
goto p
P:U=P
V=0
goto R
O:a6= *_i32(a,uint32(l0)+20)
W= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=W
*_i32(a,uint32(l1)+4)=a6
*_i32(a,uint32(l1))=h
if W&65280==0{goto b
}
a7= *_i32(a,uint32(h))
*_i32(a,uint32(h))=a7+1
goto b
k:bb= *_i32(a,uint32(b)+8)
bc=Fn6535(m,l0,l1,c,0,bb)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto b
f:bh= *_i32(a,uint32(b)+8)
F=Fn6595(m,c)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(F)+8)=bh
*_i32(a,uint32(F))=4579
bj=int32(*_u8(a,uint32(c)+200))
*_u8(a,uint32(F)+4)=uint8(bj)
j= *_i32(a,uint32(l0)+16)
bk=int32(*_u8(a,uint32(l0)+24))
if bk!=10{goto S
}
G= *_i32(a,uint32(j)+8)
bn= *_i32(a,uint32(j)+12)
ah= *_i32(a,uint32(j)+16)
*_i32(a,uint32(l1)+8)=ah
*_i32(a,uint32(l1)+4)=bn
*_i32(a,uint32(l1))=G
if ah&65280==0{goto b
}
bo= *_i32(a,uint32(G))
*_i32(a,uint32(G))=bo+1
goto b
l:Z=9314852
aa=int32(*_u8(a,uint32(s)))
if aa==0{goto T
}
C=s+1
i=Z
D=6
l=aa
U:ab=int32(*_u8(a,uint32(i)))
if l!=ab{t=i
u=l
goto d
}
if ab==0{t=i
u=l
goto d
}
if D==0{t=i
u=l
goto d
}
E=1
ac=i+E
ad=int32(*_u8(a,uint32(C)))
if ad!=0{C=C+E
i=ac
D=D-E
l=ad
goto U
}
t=ac
u=0
d:ae=t
af=u
V:bf=int32(*_u8(a,uint32(ae)))
Fn11415(m,s)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if af-bf==0{goto f
}
goto m
T:ae=Z
af=0
goto V
S:bl= *_i32(a,uint32(l0)+20)
ag= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=ag
*_i32(a,uint32(l1)+4)=bl
*_i32(a,uint32(l1))=j
if ag&65280==0{goto b
}
bm= *_i32(a,uint32(j))
*_i32(a,uint32(j))=bm+1
goto b
}
func Fn6206(m*base.Module,l0 int32,l1 int32){a:=m.M
var ai,b,aj,ak,al,c,am,an,ao,ap,aq,ar,as,at,e,n int32
var au,H,av,I,aw,ax,ay,v,J,az,aA,aB,aC,aD,d,aE int32
var aF,aG,aH,aI,aJ,aK,aL,f,o,aM,K,aN,L,aO,aP,aQ int32
var w,N,aR,aS,aT,aU,aV,O,aW,aX,aY,p,aZ,P,Q,x int32
var g,y,k,R,z,S,T,q,r,U,V,a0,a1,a2,A,a3 int32
var a4,h,a5,a6,W,a7,B,a8,X,a9,ba,Y,bb,bc,bd,s int32
var be,Z,aa,C,i,D,l,ab,E,ac,ad,t,u,ae,af,bf int32
var bg,bh,F,bi,bj,j,bk,bl,ag,bm,G,bn,ah,bo int32
_,_,_,_=an,aF,aX,bc
ai=m.G0
b=ai-16
m.G0=b
aj= *_i32(a,uint32(l0)+28)
switch aj-1{case 0:goto i
case 1:goto j
default:}
Fn11495(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
b:m.G0=b+16
return
e:Fn11415(m,n)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Y=int32(*_u16(a,uint32(c)+148))
if Y==0{goto k
}
if Y&2!=0{goto f
}
s=Fn6501(m,c,b+12)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if s!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=2
goto b
g:Fn11415(m,o)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
O=int32(*_u16(a,uint32(d)+148))
if O==0{goto n
}
if O&2!=0{goto h
}
p=Fn6501(m,d,b+12)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if p!=0{goto o
}
p: *_i32(a,uint32(l1)+8)=2
goto b
j: *_i32(a,uint32(b)+8)=0
aC=int32(*_u8(a,uint32(l0)+24))
if aC==8{goto q
}
r:aE= *(*int32)(unsafe.Add(a,_consts[52]))
aF=Fn11970(m,aE,8421528,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
s: *_i32(a,uint32(l1)+8)=2
goto b
i: *_i32(a,uint32(b)+8)=0
ak=int32(*_u8(a,uint32(l0)+24))
if ak==8{goto t
}
u:am= *(*int32)(unsafe.Add(a,_consts[52]))
an=Fn11970(m,am,8421528,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
v: *_i32(a,uint32(l1)+8)=2
goto b
w:as=Fn6361(m,l0,c,9176232,b,b+4,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as== -1{goto x
}
e= *_i32(a,uint32(b)+4)
n= *_i32(a,uint32(b))
au=int32(*_u8(a,uint32(c)+148))
if au&2!=0{goto y
}
az=Fn6489(m,c,n,e)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if 0<=az{goto e
}
Fn11415(m,n)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
z:ap=Fn6590(m,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if 0<=ap{goto w
}
Fn6055(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto v
t:al= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(al-8))
if c!=0{goto z
}
goto u
a:return
x: *_i32(a,uint32(l1)+8)=2
goto b
y:H= *_i32(a,uint32(c)+164)
if H!=0{goto A
}
B:Fn13748(m,c+164,e)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(c)+164)
ay= *_i32(a,uint32(c)+168)
v=ay
J=ax
C:if e!=0{goto D
}
E: *_i32(a,uint32(c)+168)=e+v
goto e
A:av= *_i32(a,uint32(c)+172)
I= *_i32(a,uint32(c)+168)
if uint32(e)<uint32(av-I){v=I
J=H
goto C
}
goto B
D:base.MemoryCopy(m,v+J,n,e)
goto E
F:aK=Fn6358(m,l0,d,9176232,b,b+4,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK== -1{goto G
}
f= *_i32(a,uint32(b)+4)
o= *_i32(a,uint32(b))
aM=int32(*_u8(a,uint32(d)+148))
if aM&2!=0{goto H
}
aR=Fn6489(m,d,o,f)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if 0<=aR{goto g
}
Fn11415(m,o)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
I:aH=Fn6590(m,d)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if 0<=aH{goto F
}
Fn6055(m,d)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto s
q:aD= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(aD-8))
if d!=0{goto I
}
goto r
G: *_i32(a,uint32(l1)+8)=2
goto b
H:K= *_i32(a,uint32(d)+164)
if K!=0{goto J
}
K:Fn13748(m,d+164,f)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(d)+164)
aQ= *_i32(a,uint32(d)+168)
w=aQ
N=aP
L:if f!=0{goto M
}
N: *_i32(a,uint32(d)+168)=f+w
goto g
J:aN= *_i32(a,uint32(d)+172)
L= *_i32(a,uint32(d)+168)
if uint32(f)<uint32(aN-L){w=L
N=K
goto L
}
goto K
M:base.MemoryCopy(m,w+N,o,f)
goto N
n:aW= *_i32(a,uint32(b)+8)
aX=Fn6503(m,l0,l1,d,0,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
h:a2= *_i32(a,uint32(b)+8)
A=Fn6595(m,d)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(A)+8)=a2
*_i32(a,uint32(A))=4605
a4=int32(*_u8(a,uint32(d)+200))
*_u8(a,uint32(A)+4)=uint8(a4)
h= *_i32(a,uint32(l0)+16)
a5=int32(*_u8(a,uint32(l0)+24))
if a5!=10{goto O
}
B= *_i32(a,uint32(h)+8)
a8= *_i32(a,uint32(h)+12)
X= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l1)+8)=X
*_i32(a,uint32(l1)+4)=a8
*_i32(a,uint32(l1))=B
if X&65280==0{goto b
}
a9= *_i32(a,uint32(B))
*_i32(a,uint32(B))=a9+1
goto b
o:P=9314852
Q=int32(*_u8(a,uint32(p)))
if Q==0{goto P
}
x=p+1
g=P
y=6
k=Q
Q:R=int32(*_u8(a,uint32(g)))
if k!=R{q=g
r=k
goto c
}
if R==0{q=g
r=k
goto c
}
if y==0{q=g
r=k
goto c
}
z=1
S=g+z
T=int32(*_u8(a,uint32(x)))
if T!=0{x=x+z
g=S
y=y-z
k=T
goto Q
}
q=S
r=0
c:U=q
V=r
R:a0=int32(*_u8(a,uint32(U)))
Fn11415(m,p)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if V-a0==0{goto h
}
goto p
P:U=P
V=0
goto R
O:a6= *_i32(a,uint32(l0)+20)
W= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=W
*_i32(a,uint32(l1)+4)=a6
*_i32(a,uint32(l1))=h
if W&65280==0{goto b
}
a7= *_i32(a,uint32(h))
*_i32(a,uint32(h))=a7+1
goto b
k:bb= *_i32(a,uint32(b)+8)
bc=Fn6503(m,l0,l1,c,0,bb)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto b
f:bh= *_i32(a,uint32(b)+8)
F=Fn6595(m,c)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(F)+8)=bh
*_i32(a,uint32(F))=4605
bj=int32(*_u8(a,uint32(c)+200))
*_u8(a,uint32(F)+4)=uint8(bj)
j= *_i32(a,uint32(l0)+16)
bk=int32(*_u8(a,uint32(l0)+24))
if bk!=10{goto S
}
G= *_i32(a,uint32(j)+8)
bn= *_i32(a,uint32(j)+12)
ah= *_i32(a,uint32(j)+16)
*_i32(a,uint32(l1)+8)=ah
*_i32(a,uint32(l1)+4)=bn
*_i32(a,uint32(l1))=G
if ah&65280==0{goto b
}
bo= *_i32(a,uint32(G))
*_i32(a,uint32(G))=bo+1
goto b
l:Z=9314852
aa=int32(*_u8(a,uint32(s)))
if aa==0{goto T
}
C=s+1
i=Z
D=6
l=aa
U:ab=int32(*_u8(a,uint32(i)))
if l!=ab{t=i
u=l
goto d
}
if ab==0{t=i
u=l
goto d
}
if D==0{t=i
u=l
goto d
}
E=1
ac=i+E
ad=int32(*_u8(a,uint32(C)))
if ad!=0{C=C+E
i=ac
D=D-E
l=ad
goto U
}
t=ac
u=0
d:ae=t
af=u
V:bf=int32(*_u8(a,uint32(ae)))
Fn11415(m,s)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if af-bf==0{goto f
}
goto m
T:ae=Z
af=0
goto V
S:bl= *_i32(a,uint32(l0)+20)
ag= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=ag
*_i32(a,uint32(l1)+4)=bl
*_i32(a,uint32(l1))=j
if ag&65280==0{goto b
}
bm= *_i32(a,uint32(j))
*_i32(a,uint32(j))=bm+1
goto b
}
func Fn6207(m*base.Module,l0 int32,l1 int32){a:=m.M
var ai,b,aj,ak,al,c,am,an,ao,ap,aq,ar,as,at,e,n int32
var au,H,av,I,aw,ax,ay,v,J,az,aA,aB,aC,aD,d,aE int32
var aF,aG,aH,aI,aJ,aK,aL,f,o,aM,K,aN,L,aO,aP,aQ int32
var w,N,aR,aS,aT,aU,aV,O,aW,aX,aY,p,aZ,P,Q,x int32
var g,y,k,R,z,S,T,q,r,U,V,a0,a1,a2,A,a3 int32
var a4,h,a5,a6,W,a7,B,a8,X,a9,ba,Y,bb,bc,bd,s int32
var be,Z,aa,C,i,D,l,ab,E,ac,ad,t,u,ae,af,bf int32
var bg,bh,F,bi,bj,j,bk,bl,ag,bm,G,bn,ah,bo int32
_,_,_,_=an,aF,aX,bc
ai=m.G0
b=ai-16
m.G0=b
aj= *_i32(a,uint32(l0)+28)
switch aj-1{case 0:goto i
case 1:goto j
default:}
Fn11495(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
b:m.G0=b+16
return
e:Fn11415(m,n)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Y=int32(*_u16(a,uint32(c)+148))
if Y==0{goto k
}
if Y&2!=0{goto f
}
s=Fn6501(m,c,b+12)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if s!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=2
goto b
g:Fn11415(m,o)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
O=int32(*_u16(a,uint32(d)+148))
if O==0{goto n
}
if O&2!=0{goto h
}
p=Fn6501(m,d,b+12)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if p!=0{goto o
}
p: *_i32(a,uint32(l1)+8)=2
goto b
j: *_i32(a,uint32(b)+8)=0
aC=int32(*_u8(a,uint32(l0)+24))
if aC==8{goto q
}
r:aE= *(*int32)(unsafe.Add(a,_consts[52]))
aF=Fn11970(m,aE,8421528,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
s: *_i32(a,uint32(l1)+8)=2
goto b
i: *_i32(a,uint32(b)+8)=0
ak=int32(*_u8(a,uint32(l0)+24))
if ak==8{goto t
}
u:am= *(*int32)(unsafe.Add(a,_consts[52]))
an=Fn11970(m,am,8421528,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
v: *_i32(a,uint32(l1)+8)=2
goto b
w:as=Fn6361(m,l0,c,9249443,b,b+4,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as== -1{goto x
}
e= *_i32(a,uint32(b)+4)
n= *_i32(a,uint32(b))
au=int32(*_u8(a,uint32(c)+148))
if au&2!=0{goto y
}
az=Fn6489(m,c,n,e)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if 0<=az{goto e
}
Fn11415(m,n)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
z:ap=Fn6590(m,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if 0<=ap{goto w
}
Fn6055(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto v
t:al= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(al-8))
if c!=0{goto z
}
goto u
a:return
x: *_i32(a,uint32(l1)+8)=2
goto b
y:H= *_i32(a,uint32(c)+164)
if H!=0{goto A
}
B:Fn13748(m,c+164,e)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(c)+164)
ay= *_i32(a,uint32(c)+168)
v=ay
J=ax
C:if e!=0{goto D
}
E: *_i32(a,uint32(c)+168)=e+v
goto e
A:av= *_i32(a,uint32(c)+172)
I= *_i32(a,uint32(c)+168)
if uint32(e)<uint32(av-I){v=I
J=H
goto C
}
goto B
D:base.MemoryCopy(m,v+J,n,e)
goto E
F:aK=Fn6358(m,l0,d,9249443,b,b+4,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK== -1{goto G
}
f= *_i32(a,uint32(b)+4)
o= *_i32(a,uint32(b))
aM=int32(*_u8(a,uint32(d)+148))
if aM&2!=0{goto H
}
aR=Fn6489(m,d,o,f)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if 0<=aR{goto g
}
Fn11415(m,o)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
I:aH=Fn6590(m,d)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if 0<=aH{goto F
}
Fn6055(m,d)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto s
q:aD= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(aD-8))
if d!=0{goto I
}
goto r
G: *_i32(a,uint32(l1)+8)=2
goto b
H:K= *_i32(a,uint32(d)+164)
if K!=0{goto J
}
K:Fn13748(m,d+164,f)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(d)+164)
aQ= *_i32(a,uint32(d)+168)
w=aQ
N=aP
L:if f!=0{goto M
}
N: *_i32(a,uint32(d)+168)=f+w
goto g
J:aN= *_i32(a,uint32(d)+172)
L= *_i32(a,uint32(d)+168)
if uint32(f)<uint32(aN-L){w=L
N=K
goto L
}
goto K
M:base.MemoryCopy(m,w+N,o,f)
goto N
n:aW= *_i32(a,uint32(b)+8)
aX=Fn6503(m,l0,l1,d,0,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
h:a2= *_i32(a,uint32(b)+8)
A=Fn6595(m,d)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(A)+8)=a2
*_i32(a,uint32(A))=4605
a4=int32(*_u8(a,uint32(d)+200))
*_u8(a,uint32(A)+4)=uint8(a4)
h= *_i32(a,uint32(l0)+16)
a5=int32(*_u8(a,uint32(l0)+24))
if a5!=10{goto O
}
B= *_i32(a,uint32(h)+8)
a8= *_i32(a,uint32(h)+12)
X= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l1)+8)=X
*_i32(a,uint32(l1)+4)=a8
*_i32(a,uint32(l1))=B
if X&65280==0{goto b
}
a9= *_i32(a,uint32(B))
*_i32(a,uint32(B))=a9+1
goto b
o:P=9314852
Q=int32(*_u8(a,uint32(p)))
if Q==0{goto P
}
x=p+1
g=P
y=6
k=Q
Q:R=int32(*_u8(a,uint32(g)))
if k!=R{q=g
r=k
goto c
}
if R==0{q=g
r=k
goto c
}
if y==0{q=g
r=k
goto c
}
z=1
S=g+z
T=int32(*_u8(a,uint32(x)))
if T!=0{x=x+z
g=S
y=y-z
k=T
goto Q
}
q=S
r=0
c:U=q
V=r
R:a0=int32(*_u8(a,uint32(U)))
Fn11415(m,p)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if V-a0==0{goto h
}
goto p
P:U=P
V=0
goto R
O:a6= *_i32(a,uint32(l0)+20)
W= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=W
*_i32(a,uint32(l1)+4)=a6
*_i32(a,uint32(l1))=h
if W&65280==0{goto b
}
a7= *_i32(a,uint32(h))
*_i32(a,uint32(h))=a7+1
goto b
k:bb= *_i32(a,uint32(b)+8)
bc=Fn6503(m,l0,l1,c,0,bb)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto b
f:bh= *_i32(a,uint32(b)+8)
F=Fn6595(m,c)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(F)+8)=bh
*_i32(a,uint32(F))=4605
bj=int32(*_u8(a,uint32(c)+200))
*_u8(a,uint32(F)+4)=uint8(bj)
j= *_i32(a,uint32(l0)+16)
bk=int32(*_u8(a,uint32(l0)+24))
if bk!=10{goto S
}
G= *_i32(a,uint32(j)+8)
bn= *_i32(a,uint32(j)+12)
ah= *_i32(a,uint32(j)+16)
*_i32(a,uint32(l1)+8)=ah
*_i32(a,uint32(l1)+4)=bn
*_i32(a,uint32(l1))=G
if ah&65280==0{goto b
}
bo= *_i32(a,uint32(G))
*_i32(a,uint32(G))=bo+1
goto b
l:Z=9314852
aa=int32(*_u8(a,uint32(s)))
if aa==0{goto T
}
C=s+1
i=Z
D=6
l=aa
U:ab=int32(*_u8(a,uint32(i)))
if l!=ab{t=i
u=l
goto d
}
if ab==0{t=i
u=l
goto d
}
if D==0{t=i
u=l
goto d
}
E=1
ac=i+E
ad=int32(*_u8(a,uint32(C)))
if ad!=0{C=C+E
i=ac
D=D-E
l=ad
goto U
}
t=ac
u=0
d:ae=t
af=u
V:bf=int32(*_u8(a,uint32(ae)))
Fn11415(m,s)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if af-bf==0{goto f
}
goto m
T:ae=Z
af=0
goto V
S:bl= *_i32(a,uint32(l0)+20)
ag= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=ag
*_i32(a,uint32(l1)+4)=bl
*_i32(a,uint32(l1))=j
if ag&65280==0{goto b
}
bm= *_i32(a,uint32(j))
*_i32(a,uint32(j))=bm+1
goto b
}
func Fn6453(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,a9,b,ba,ac,bb,bc,bd,v,ad,ae,C,af,be,ag,ah int32
var k,h,i,j,bf,bg,q,ai,aj,ak,w,al,D,E,am,bh int32
var an,bi,ao,F,ap,G,aq,bj,ar,as,H,I,at,bk,au,bl int32
var av,J,aw,K,ax,bm,bn,L,ay,az,N,O,aA,bo,aB,bp int32
var aC,P,aD,Q,bq,br,R,aE,aF,aG,S,T,aH,bs,aI,bt int32
var aJ,U,aK,V,aL,bu,aM,aN,aO,aP,W,X,aQ,bv,aR,bw int32
var aS,Y,aT,Z,aU,d,e,f,aV,aW,aX,aY,aa,x,y,z int32
var A,aZ,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,a0,bI,bJ int32
var r,a1,a2,bK,bL,s,bM,bN,o,bO,bP,a3,bQ,a4,bR,a5 int32
var bS,bT,bU,t,a6,bV,bW,bX,bY,bZ,b0,b1,b2,b3,ab int32
var a7,l,n,b4,b5,b6,b7,c,g,a8,B,u,b8 int64
p=0
a9=m.G0
b=a9-96
m.G0=b
*_i32(a,uint32(b)+88)=p
*_i64(a,uint32(b)+80)=0
*_i32(a,uint32(b)+40)=p
ba= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+68
*_i32(a,uint32(b+20))=b+56
*_i32(a,uint32(b+24))=b+48
*_i32(a,uint32(b+28))=b+44
*_i32(a,uint32(b+32))=b+40
*_i32(a,uint32(b))=b+76
*_i32(a,uint32(b)+4)=b- -64
*_i32(a,uint32(b)+8)=b+72
*_i32(a,uint32(b)+12)=b+60
ac= -1
bb=Fn11538(m,ba,9140595,b)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb== -1{ab=ac
goto d
}
bd= *_i32(a,uint32(b)+44)
v= *_i32(a,uint32(bd))
ad= *_i32(a,uint32(v)+24)
if ad<=0{ab=ac
goto d
}
ae= *_i32(a,uint32(b)+40)
if ae==0{goto e
}
C= *_i32(a,uint32(ae))
af= *_i32(a,uint32(C)+20)
if af==0{goto e
}
be= *_i32(a,uint32(C)+16)
a7= -1
ag=0
l=a7
n=a7
ah=af
k=p
h=be
i=p
j=p
o:bf=int32(*_u8(a,uint32(C)+8))
if bf&4!=0{goto p
}
bg= *_i32(a,uint32(h)+24)
q=bg
ai=h+32
q:aj=int32(*_u8(a,uint32(h)+8))
if aj==0{c=l
g=n
d=k
e=i
f=j
goto b
}
if q!=0{goto r
}
if aj!=6{c=l
g=n
d=k
e=i
f=j
goto b
}
R= *_i32(a,uint32(h))
aE= *_i32(a,uint32(R)+16)
if aE==5{goto s
}
aM=R
aN=aE
t:if aN!=6{c=l
g=n
d=k
e=i
f=j
goto b
}
aO=aM+20
aP=9313203
if aO==aP{goto u
}
W=aO
X=aP
aQ=6
v:bv=int32(*_u8(a,uint32(W)))
aR=int32(*_u8(a,uint32(bv)+uint32(_consts[51])))
bw=int32(*_u8(a,uint32(X)))
aS=int32(*_u8(a,uint32(bw)+uint32(_consts[51])))
if aR==aS{goto w
}
Z=aR-aS
f:if Z!=0{goto x
}
aU=1
y:c=l
g=n
d=k
e=aU
f=j
b:aV=ah-1
if aV!=0{ag=q
l=c
n=g
ah=aV
k=d
h=ai
i=e
j=f
goto o
}
if d==0{goto z
}
aX=0
if c!= -1{goto A
}
aY=aX
B:aa=aX
B=c
u=g
x=d
y=e
z=f
A=aY
g:if u== -1{goto C
}
aZ=A+2
D:Fn6483(m,b+80,ad+base.B2i32(y!=0)+z+aZ+4,9254184,6)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(b)+76)
bz= *_i32(a,uint32(b)+64)
Fn6525(m,b+80,by,bz,l1,l4)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *_i32(a,uint32(b)+72)
bC= *_i32(a,uint32(b)+60)
Fn6484(m,b+80,bB,bC)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(b)+68)
bF= *_i32(a,uint32(b)+56)
Fn6484(m,b+80,bE,bF)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
b8= *_i64(a,uint32(b)+48)
Fn6521(m,b+80,b8)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
a0= *_i32(a,uint32(v)+20)
if a0!=0{goto E
}
F:if aa|base.B2i32(B== -1)==0{goto G
}
H:if u!= -1{goto I
}
J:if z!=0{goto K
}
L:if y!=0{goto M
}
h:b2= *_i32(a,uint32(b)+80)
*_i32(a,uint32(l2))=b2
b3= *_i32(a,uint32(b)+84)
*_i32(a,uint32(l3))=b3
ab=0
d:m.G0=b+96
return ab
a:return 0
e:a8= -1
aa=1
B=a8
u=a8
x=p
y=p
z=p
A=0
goto g
p:q=ag
ai=h+16
goto q
r:ak= *_i32(a,uint32(q)+16)
if ak!=4{L=ak
goto i
}
w=q+20
al=9299296
if w==al{goto N
}
D=w
E=al
am=4
O:bh=int32(*_u8(a,uint32(D)))
an=int32(*_u8(a,uint32(bh)+uint32(_consts[51])))
bi=int32(*_u8(a,uint32(E)))
ao=int32(*_u8(a,uint32(bi)+uint32(_consts[51])))
if an==ao{goto P
}
G=an-ao
j:if G==0{goto Q
}
ar= *_i32(a,uint32(q)+16)
if ar!=4{L=ar
goto i
}
as=9303279
if w==as{goto R
}
H=w
I=as
at=4
S:bk=int32(*_u8(a,uint32(H)))
au=int32(*_u8(a,uint32(bk)+uint32(_consts[51])))
bl=int32(*_u8(a,uint32(I)))
av=int32(*_u8(a,uint32(bl)+uint32(_consts[51])))
if au==av{goto T
}
K=au-av
k:if K==0{goto U
}
bn= *_i32(a,uint32(q)+16)
L=bn
i:if L!=10{c=l
g=n
d=k
e=i
f=j
goto b
}
ay=q+20
az=9187472
if ay==az{goto V
}
N=ay
O=az
aA=10
W:bo=int32(*_u8(a,uint32(N)))
aB=int32(*_u8(a,uint32(bo)+uint32(_consts[51])))
bp=int32(*_u8(a,uint32(O)))
aC=int32(*_u8(a,uint32(bp)+uint32(_consts[51])))
if aB==aC{goto X
}
Q=aB-aC
l:if Q!=0{c=l
g=n
d=k
e=i
f=j
goto b
}
bq=int32(*_u8(a,uint32(h)+8))
if bq==4{goto Y
}
b7=Fn13641(m,h,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
c=l
g=b7
d=k
e=i
f=j
goto b
N:G=0
goto j
Z:G=0
goto j
P:F=1
ap=am-F
if ap!=0{D=D+F
E=E+F
am=ap
goto O
}
goto Z
Q:aq=9299296
b4=Fn6454(m,aq,h)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
c=b4
g=n
d=aq
e=i
f=j
goto b
R:K=0
goto k
aa:K=0
goto k
T:J=1
aw=at-J
if aw!=0{H=H+J
I=I+J
at=aw
goto S
}
goto aa
U:ax=9303279
b5=Fn6454(m,ax,h)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
c=b5
g=n
d=ax
e=i
f=j
goto b
V:Q=0
goto l
ab:Q=0
goto l
X:P=1
aD=aA-P
if aD!=0{N=N+P
O=O+P
aA=aD
goto W
}
goto ab
Y:b6= *_i64(a,uint32(h))
c=l
g=b6
d=k
e=i
f=j
goto b
s:aF=R+20
aG=9307754
if aF==aG{goto ac
}
S=aF
T=aG
aH=5
ad:bs=int32(*_u8(a,uint32(S)))
aI=int32(*_u8(a,uint32(bs)+uint32(_consts[51])))
bt=int32(*_u8(a,uint32(T)))
aJ=int32(*_u8(a,uint32(bt)+uint32(_consts[51])))
if aI==aJ{goto ae
}
V=aI-aJ
m:if V==0{goto af
}
aL= *_i32(a,uint32(h))
bu= *_i32(a,uint32(aL)+16)
aM=aL
aN=bu
goto t
ac:V=0
goto m
ag:V=0
goto m
ae:U=1
aK=aH-U
if aK!=0{S=S+U
T=T+U
aH=aK
goto ad
}
goto ag
af:c=l
g=n
d=k
e=i
f=1
goto b
u:Z=0
goto f
ah:Z=0
goto f
w:Y=1
aT=aQ-Y
if aT!=0{W=W+Y
X=X+Y
aQ=aT
goto v
}
goto ah
x:aU=i
goto y
z:aW=0
aa=1
B=c
u=g
x=aW
y=e
z=f
A=aW
goto g
A:aY=2
goto B
C:aZ=A
goto D
E:bI= *_i32(a,uint32(v)+8)
bJ= *_i32(a,uint32(v)+16)
r=bJ
a1=a0
ai:a2=int32(*_u8(a,uint32(r+8)))
if a2!=6{goto aj
}
s= *_i32(a,uint32(r))
bM=int32(*_u8(a,uint32(s)+4))
if bM&64!=0{o=s
goto n
}
bN= *_i32(a,uint32(s))
*_i32(a,uint32(s))=bN+1
o=s
n:bO= *_i32(a,uint32(o)+16)
Fn6484(m,b+80,o+20,bO)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
a3= *_i32(a,uint32(o)+4)
if a3&64!=0{goto c
}
bQ= *_i32(a,uint32(o))
a4=bQ-1
*_i32(a,uint32(o))=a4
if a4!=0{goto c
}
if a3&128!=0{goto ak
}
Fn11415(m,o)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
c:a5=a1-1
if a5!=0{r=r+(32-bI<<2&16)
a1=a5
goto ai
}
goto F
aj:if a2==0{goto c
}
bK=Fn13655(m,r)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
o=bK
goto n
ak:Fn38023(m,o)
a=m.M
goto c
G:bS=Fn37997(m,x)
a=m.M
Fn6484(m,b+80,x,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU=m.G0
t=bU-48
m.G0=t
*_i64(a,uint32(t))=B
a6=t+16
bV=Fn11088(m,a6,21,9012999,t)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Fn6484(m,b+80,a6,bV)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
m.G0=t+48
goto H
I:Fn6484(m,b+80,9187472,10)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
Fn6521(m,b+80,u)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto J
K:Fn6484(m,b+80,9307754,5)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto L
M:Fn6484(m,b+80,9313203,6)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto h
goto h
}
func Fn7780(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,ak,b,O,al,o,am,p,e,an,ao,q,ap,P,aq,A int32
var B,Q,R,S,r,T,s,U,ar,C,as,at,au,D,av,aw int32
var ax,V,ay,E,az,aA,aB,W,aC,F,t,aD,X,aE,Y,c int32
var aF,G,aG,H,aH,u,f,v,Z,h,w,aa,ab,ac,x,j int32
var I,aI,ad,aJ,y,J,aK,aL,aM,aN,aO,d,aP,g,ae,aQ int32
var aR,aS,aT,aU,k,aV,aW,i,aX,af,ag,aY,aZ,l,a0,z int32
var n,a1,a2,K,ah,a3,a4 int32
var a5,a6,L,ai,aj,a7 int64
N=0
ak=m.G0
b=ak-32
m.G0=b
*_i64(a,uint32(b)+16)=2
O= *_i32(a,uint32(l0)+28)
if O&-2!=2{goto p
}
p=l0+48
e= *(*int32)(unsafe.Add(a,_consts[53]))
an=int32(*_u8(a,uint32(l0)+56))
if an==8{goto q
}
C=e
r:if C==0{goto s
}
at= *_i32(a,uint32(C)+4)
Fn11503(m,3,1,at+20,0,p)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b:m.G0=b+32
return
p:Fn11502(m,2,3)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
o=0
Fn11503(m,1,o,o,o,o)
a=m.M
am=m.ExcPending
if am==0{goto b
}
a:return
c:D=l0- -64
av=int32(*_u8(a,uint32(l0)+72))
if av==4{goto t
}
aw=Fn11526(m,D,b+24,2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{goto i
}
V=0
Fn11503(m,9,2,V,V,D)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
q:if e==0{goto c
}
ao= *_i32(a,uint32(p))
q= *_i32(a,uint32(ao)+16)
if q==e{goto c
}
ap=int32(*_u8(a,uint32(e)+16))
if ap&1!=0{goto u
}
S=q
v:r= *_i32(a,uint32(S)+8)
T=base.B2i32(r==e)
if r==e{s=T
goto d
}
if r!=0{S=r
goto v
}
s=T
d:U=s
w:if U!=0{goto c
}
ar= *(*int32)(unsafe.Add(a,_consts[53]))
C=ar
goto r
u:P= *_i32(a,uint32(q)+312)
if P==0{goto x
}
aq= *_i32(a,uint32(q)+328)
A=aq
B=P-1
y:Q= *_i32(a,uint32(A))
R=base.B2i32(Q==e)
if Q==e{s=R
goto d
}
if B!=0{A=A+4
B=B-1
goto y
}
s=R
goto d
x:U=0
goto w
s:Fn11503(m,9,1,0,18,p)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
i:if O==2{goto e
}
E=l0+80
az=int32(*_u8(a,uint32(l0)+88))
if az==4{goto z
}
aA=Fn11526(m,E,b+16,3)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{goto e
}
W=0
Fn11503(m,9,3,W,W,E)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
t:a5= *_i64(a,uint32(D))
*_i64(a,uint32(b)+24)=a5
goto i
e:F= *_i32(a,uint32(p))
t=F-32
aD= *_i32(a,uint32(t))
if aD<0{goto A
}
L= *_i64(a,uint32(b)+24)
if uint64(L-9223372036854775807)<=9223372036854775809{goto B
}
ai=4026531840
if uint64(ai)<=uint64(L){goto C
}
aj=L
D:Y=base.I32_wrap_i64(aj)
c=Fn11462(m,(Y+28)&-8)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(c)+16)=Y
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
a7= *_i64(a,uint32(b)+16)
if a7==1{goto E
}
aL= *_i32(a,uint32(t))
aM= *_i32(a,uint32(b)+24)
aN=Fn14031(m,aL,c+20,aM,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
d=aN
f:switch d+1{case 0:goto F
case 1:goto G
default:}
aT=int32(*_u8(a,uint32(c)+4))
if aT&64!=0{goto j
}
aU= *_i32(a,uint32(c))
if aU!=1{goto j
}
k=Fn11467(m,c,1,d,24)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i64(a,uint32(k)+8)=0
*_i32(a,uint32(k)+16)=d
aW= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=aW& -513
l=k
k: *_i32(a,uint32(l)+16)=d
a0=0
*_u8(a,uint32(d+l)+20)=uint8(a0)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=l
goto b
z:a6= *_i64(a,uint32(E))
*_i64(a,uint32(b)+16)=a6
goto e
A:X=0
Fn11514(m,X,1,9049039,X)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
B: *_i32(a,uint32(l1)+8)=2
goto b
C:aj=ai
goto D
g:Fn11415(m,c)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:if n<= -10001{goto H
}
a2=Fn37789(m,n)
a=m.M
K=a2
I:if K!=0{goto J
}
ah=9844351
K: *_i32(a,uint32(b)+8)=ah
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=8511948
Fn10898(m,0,2,8631619,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto g
L:z=15
*(*int32)(unsafe.Add(a,_consts[32]))=z
*(*int32)(unsafe.Add(a,_consts[54]))=z
*_i32(a,uint32(F-24))=z
n=z
goto l
G:Fn11415(m,c)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(l1)+8)=6
aS= *(*int32)(unsafe.Add(a,_consts[55]))
*_i32(a,uint32(l1))=aS
goto b
h:ae=F-24
if g==6{goto M
}
*(*int32)(unsafe.Add(a,_consts[54]))=g
*_i32(a,uint32(ae))=g
if g==26{goto g
}
n=g
goto l
E:G= *_i32(a,uint32(b)+24)
aG= *_i32(a,uint32(t))
H=Fn14043(m,aG,3,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if H<0{d=H
goto f
}
u=0
*_u8(a,uint32(c)+20)=uint8(u)
*(*int32)(unsafe.Add(a,_consts[32]))=u
f=u
v=c+20
Z=u
h=N
w=N
N:switch Z&255-10{case 0,3:goto m
default:}
if uint32(G)<=uint32(f){goto m
}
if 0<w{goto O
}
if w!=0{x=f
j=v
I=h
goto n
}
ab=0
if ab<h{goto P
}
ac=ab
Q:if ac!=0{d=f
goto f
}
if 200<=h{goto L
}
x=f
j=v
I=h+1
n:if uint32(G)<=uint32(x){J=w
goto o
}
aI= *_i32(a,uint32(t))
ad=Fn14031(m,aI,j,1,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
y= *(*int32)(unsafe.Add(a,_consts[32]))
switch y{case 0,6:J=ad
goto o
case 1,2,3,4,5:g=y
goto h
default:}
if y!=70{g=y
goto h
}
J=ad
o: *(*int32)(unsafe.Add(a,_consts[32]))=0
aK=int32(*_u8(a,uint32(j)))
f=x
v=j
Z=aK
h=I
w=J
goto N
R:d=f+base.B2i32(uint32(f)<uint32(G))
goto f
m:goto R
O:aa=1
x=f+aa
j=v+aa
I=h
goto n
P:ac=H&4
goto Q
F:aP= *(*int32)(unsafe.Add(a,_consts[32]))
g=aP
goto h
M: *_i32(a,uint32(ae))=6
aQ= *(*int32)(unsafe.Add(a,_consts[32]))
*(*int32)(unsafe.Add(a,_consts[54]))=aQ
goto g
j:i=Fn11462(m,(d+28)&-8)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(i)+16)=d
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
af=d+1
if af!=0{goto S
}
T:aY=int32(*_u8(a,uint32(c)+4))
if aY&64!=0{l=i
goto k
}
aZ= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aZ-1
l=i
goto k
S:ag=20
base.MemoryCopy(m,i+ag,c+ag,af)
goto T
H:a1=Fn14059(m,-10000-n)
a=m.M
K=a1
goto I
J:ah=K
goto K
}
func Fn8731(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,bf,b,F,bg,bh,G,an,ao,ap,bi,bj,c,aq,ar,as int32
var at,au,bk,H,I,J,K,bl,h,bm,av,bn,L,bo,aw,N int32
var ax,v,w,ay,bp,bq,az,O,aA,P,x,br,bs,bt,Q,y int32
var bu,bv,aB,aC,bw,i,aD,bx,aE,d,by,bz,bA,bB,j,bC int32
var bD,bE,k,bF,bG,bH,bI,l,bJ,bK,bL,bM,aF,aG,bN,bO int32
var bP,bQ,aH,n,R,z,bR,S,T,o,aI,U,aJ,aK,aL,V int32
var bS,aM,aN,aO,bT,e,bU,bV,bW,bX,p,bY,bZ,aP,aQ,q int32
var W,A,b0,X,Y,r,aR,Z,aS,aT,aU,aa,b1,aV,aW,aX int32
var b2,f,b3,b4,b5,b6,aY,s,ab,B,b7,ac,ad,t,aZ,ae int32
var a0,a1,a2,af,b8,a3,a4,a5,b9,g,ca,cb,cc,cd,a6,a7 int32
var a8,ce,cf,ag,cg,ch,a9,ah,ba,ai,C,ci,bb,aj,bc,ak int64
var D,cj,bd,al,be,am,E,ck int64
_,_,_,_,_,_,_,_=bn,bU,bW,b3,b5,ca,cc,ce
u=0
bf=m.G0
b=bf-32
m.G0=b
F= *_i32(a,uint32(l0)+28)
if 3<=uint32(F){goto r
}
if F==0{goto s
}
G=l0+48
an=int32(*_u8(a,uint32(l0)+56))
if an!=6{goto t
}
bj= *_i32(a,uint32(G))
c=bj
m:aq=1
if F!=2{h=aq
goto f
}
ar=int32(*_u8(a,uint32(l0)+72))
if ar==3{h=aq
goto f
}
as=2
if ar==as{goto u
}
at=l0- -64
au=Fn11523(m,at,2)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if au!=2{goto v
}
H=as
I=at
J=2
K=9
n:Fn11503(m,K,J,0,H,I)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
j:m.G0=b+32
return
k:bu=Fn13254(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=bu
aB= *(*int32)(unsafe.Add(a,_consts[56]))
aC= *_i32(a,uint32(aB)+20)
if aC==0{goto j
}
bw= *_i32(a,uint32(aB)+16)
i=bw
aD=aC<<5
w:bx=int32(*_u8(a,uint32(i+8)))
if bx==0{goto b
}
aE= *_i32(a,uint32(i+24))
d= *_i32(a,uint32(i))
if y!=0{goto x
}
y:if aE!=0{goto z
}
A:if Q!=0{goto B
}
p= *_i32(a,uint32(d)+20)
if p!=0{goto C
}
aY= *_i32(a,uint32(l1))
s= *_i32(a,uint32(d))
ab=int32(*_i8(a,uint32(s)+20))
if 57<ab{goto g
}
B= *_i32(a,uint32(s)+16)
if ab<=47{goto D
}
E:ac=s+20
ad=b+8
t=0
aZ=int32(*_u8(a,uint32(ac)))
ae=base.B2i32(aZ==45)
a0=ac+ae
bd=int64(*_i8(a,uint32(a0)))
if base.B2i32(1<uint32(B))&base.B2i32(bd==48)!=0{g=t
goto c
}
if 19<B-ae{g=t
goto c
}
al=bd-48
*_i64(a,uint32(ad))=al
if aZ==45{goto F
}
a1=1
G:if B!=a1{goto H
}
E=al
I:b9=int32(*_u8(a,uint32(ac)))
if b9==45{goto J
}
if E<0{g=t
goto c
}
K:g=1
c:if g==0{goto g
}
ck= *_i64(a,uint32(b)+8)
ca=Fn13303(m,aY,ck,28089048)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
b:a6=32
a7=aD-a6
if a7!=0{i=i+a6
aD=a7
goto w
}
goto j
f:Fn13404(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
av=0
if c==av{Q=h
y=av
goto k
}
bn=28088176
a8= *_i64(a,uint32(c)+8)
if a8==0{goto L
}
ag=a8
M:L= *(*int32)(unsafe.Add(a,_consts[57]))
bo= *(*int32)(unsafe.Add(a,_consts[58]))
aw= *_i32(a,uint32(L+(bo|base.I32_wrap_i64(ag))<<2))
if aw== -1{goto N
}
N=aw+L
ax= *_i32(a,uint32(N)+24)
if ax==c{P=N
goto o
}
v=N
w=ax
O:cg= *_i64(a,uint32(v)+16)
if cg!=ag{goto l
}
if w==0{goto l
}
ay= *_i32(a,uint32(w)+16)
bp= *_i32(a,uint32(c)+16)
if ay!=bp{goto l
}
bq=Fn37983(m,w+20,c+20,ay)
a=m.M
if bq==0{P=v
goto o
}
l:az= *_i32(a,uint32(v)+12)
if az== -1{goto P
}
O=az+L
aA= *_i32(a,uint32(O)+24)
if aA!=c{v=O
w=aA
goto O
}
P=O
o:x=P
p:if x==0{goto Q
}
bs= *_i32(a,uint32(x))
bt= *_i32(a,uint32(bs)+84)
Q=h
y=bt
goto k
v:h=base.B2i32(au!=0)
goto f
u:h=0
goto f
r:Fn11502(m,0,2)
a=m.M
bg=m.ExcPending
if bg==0{H=u
I=u
J=u
K=1
goto n
}
a:return
s:Fn13404(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Q=1
y=0
goto k
t:ao=1
if an==ao{c=u
goto m
}
ap=Fn11520(m,G,1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if ap!=0{c=ap
goto m
}
H=5
I=G
J=ao
K=9
goto n
L:ce=Fn13772(m,c)
a=m.M
cf= *_i64(a,uint32(c)+8)
ag=cf
goto M
N:x=0
goto p
P:x=0
goto p
Q: *_i32(a,uint32(b))=c
Fn10898(m,0,2,9004162,b)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto j
x:by= *_i32(a,uint32(d)+32)
if by!=y{goto b
}
goto y
z:bz=int32(*_u8(a,uint32(aE)+20))
if bz==0{goto b
}
goto A
B:bA=Fn13254(m)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=bA
j= *_i32(a,uint32(d)+24)
if j!=0{goto R
}
k= *_i32(a,uint32(d)+20)
if k!=0{goto S
}
Fn11551(m,b+8,8880654,12)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
q:l= *_i32(a,uint32(d)+20)
if l!=0{goto T
}
Fn11551(m,b+8,8880642,11)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
U:aF= *_i32(a,uint32(d)+40)
aG= *_i32(a,uint32(aF)+20)
if aG!=0{goto V
}
Fn11551(m,b+8,8880338,21)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
W:ch=int64(*_u8(a,uint32(d)+36))
Fn11550(m,b+8,8546873,6,ch)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
aH= *_i32(a,uint32(l1))
n= *_i32(a,uint32(d))
R=int32(*_i8(a,uint32(n)+20))
if 57<R{goto h
}
z= *_i32(a,uint32(n)+16)
if R<=47{goto X
}
Y:S=n+20
T=b+24
o=0
aI=int32(*_u8(a,uint32(S)))
U=base.B2i32(aI==45)
aJ=S+U
a9=int64(*_i8(a,uint32(aJ)))
if base.B2i32(1<uint32(z))&base.B2i32(a9==48)!=0{e=o
goto d
}
if 19<z-U{e=o
goto d
}
ah=a9-48
*_i64(a,uint32(T))=ah
if aI==45{goto Z
}
aK=1
aa:if z!=aK{goto ab
}
C=ah
ac:bT=int32(*_u8(a,uint32(S)))
if bT==45{goto ad
}
if C<0{e=o
goto d
}
ae:e=1
d:if e==0{goto h
}
ci= *_i64(a,uint32(b)+24)
bU=Fn13303(m,aH,ci,b+8)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto b
R:bC=int32(*_u8(a,uint32(j)+4))
if bC&64==0{goto af
}
ag:Fn11554(m,b+8,8880654,12,j)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto q
af:bD= *_i32(a,uint32(j))
*_i32(a,uint32(j))=bD+1
goto ag
S:bF=int32(*_u8(a,uint32(k)+4))
if bF&64==0{goto ah
}
ai:Fn11554(m,b+8,8880654,12,k)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto q
ah:bG= *_i32(a,uint32(k))
*_i32(a,uint32(k))=bG+1
goto ai
T:bJ=int32(*_u8(a,uint32(l)+4))
if bJ&64==0{goto aj
}
ak:Fn11554(m,b+8,8880642,11,l)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto U
aj:bK= *_i32(a,uint32(l))
*_i32(a,uint32(l))=bK+1
goto ak
V:bN= *_i32(a,uint32(aF)+28)
Fn11556(m,b+8,8880338,21,aG,bN)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto W
h:bW=Fn13286(m,aH,n,b+8)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto b
X:if R!=45{goto h
}
bR=int32(*_u8(a,uint32(n)+21))
if uint32((bR-58)&255)<246{goto h
}
goto Y
Z:aK=2
goto aa
ab:aL=U^ -1+z
ba=ah
V=aJ+1
al:bS=int32(*_u8(a,uint32(V)))
aM=bS-48
if 9<uint32(aM&255){e=o
goto d
}
ai=ba*10+base.I64_extend_i32_u(aM)&255
*_i64(a,uint32(T))=ai
aN=1
aO=aL-aN
if aO!=0{aL=aO
ba=ai
V=V+aN
goto al
}
C=ai
goto ac
ad:if C-1<0{e=o
goto d
}
*_i64(a,uint32(T))=0-C
goto ae
C: *_i32(a,uint32(b)+8)=p
bY=int32(*_u8(a,uint32(p)+4))
if bY&64!=0{goto am
}
bZ= *_i32(a,uint32(p))
*_i32(a,uint32(p))=bZ+1
aP=262
an: *_i32(a,uint32(b)+16)=aP
aQ= *_i32(a,uint32(l1))
q= *_i32(a,uint32(d))
W=int32(*_i8(a,uint32(q)+20))
if 57<W{goto i
}
A= *_i32(a,uint32(q)+16)
if W<=47{goto ao
}
ap:X=q+20
Y=b+24
r=0
aR=int32(*_u8(a,uint32(X)))
Z=base.B2i32(aR==45)
aS=X+Z
bb=int64(*_i8(a,uint32(aS)))
if base.B2i32(1<uint32(A))&base.B2i32(bb==48)!=0{f=r
goto e
}
if 19<A-Z{f=r
goto e
}
aj=bb-48
*_i64(a,uint32(Y))=aj
if aR==45{goto aq
}
aT=1
ar:if A!=aT{goto as
}
D=aj
at:b2=int32(*_u8(a,uint32(X)))
if b2==45{goto au
}
if D<0{f=r
goto e
}
av:f=1
e:if f==0{goto i
}
cj= *_i64(a,uint32(b)+24)
b3=Fn13303(m,aQ,cj,b+8)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto b
am:aP=6
goto an
i:b5=Fn13286(m,aQ,q,b+8)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto b
ao:if W!=45{goto i
}
b0=int32(*_u8(a,uint32(q)+21))
if uint32((b0-58)&255)<246{goto i
}
goto ap
aq:aT=2
goto ar
as:aU=Z^ -1+A
bc=aj
aa=aS+1
aw:b1=int32(*_u8(a,uint32(aa)))
aV=b1-48
if 9<uint32(aV&255){f=r
goto e
}
ak=bc*10+base.I64_extend_i32_u(aV)&255
*_i64(a,uint32(Y))=ak
aW=1
aX=aU-aW
if aX!=0{aU=aX
bc=ak
aa=aa+aW
goto aw
}
D=ak
goto at
au:if D-1<0{f=r
goto e
}
*_i64(a,uint32(Y))=0-D
goto av
g:cc=Fn13286(m,aY,s,28089048)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto b
D:if ab!=45{goto g
}
b7=int32(*_u8(a,uint32(s)+21))
if uint32((b7-58)&255)<246{goto g
}
goto E
F:a1=2
goto G
H:a2=ae^ -1+B
be=al
af=a0+1
ax:b8=int32(*_u8(a,uint32(af)))
a3=b8-48
if 9<uint32(a3&255){g=t
goto c
}
am=be*10+base.I64_extend_i32_u(a3)&255
*_i64(a,uint32(ad))=am
a4=1
a5=a2-a4
if a5!=0{a2=a5
be=am
af=af+a4
goto ax
}
E=am
goto I
J:if E-1<0{g=t
goto c
}
*_i64(a,uint32(ad))=0-E
goto K
}
func Fn8905(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,ai,aZ,aj,a0,a1,a2,I,a3,a4,a5,a6,o,p,l,f int32
var b,g,c,h,d,i,e,t,j,u,k,v,q,J,w,x int32
var ak,n,y,K,al,am,an,r,ao,ap,aq,L,ar,as,a7,a8 int32
var a9,N,O,z,P,A,at,au,av,Q,aw,ax,ay,R,ba,bb int32
var bc,S,az,aA,aB,T,bd,aC,aD,be,D,E,aE,bf,bg,B int32
var F,C,aF,bh,bi,U,aG,aH,aI,aJ,G,H,aK,aL,aM,aN int32
var aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,aY int32
s=0
if l2!=0{goto q
}
ai=s
r:if ai==0{goto s
}
a0= *_i32(a,uint32(l0)+24)
a1= *_i32(a,uint32(l0)+20)
a2= *_i32(a,uint32(l4))
I= *_i32(a,uint32(l3))
a3= *_i32(a,uint32(l2))
a4= *_i32(a,uint32(l1))
a5= *_i32(a,uint32(l0)+36)
a6= *_i32(a,uint32(l0)+40)
t:switch a1{case 0:goto u
case 1:goto v
case 2:goto w
case 3:goto x
case 4:goto y
case 5:goto z
case 6:goto A
default:goto t
}
q:ai=l1
goto r
s:aZ= *_i32(a,uint32(l0)+20)
if aZ!=0{goto B
}
aj=0
C:return aj
B:aj=4
goto C
a:f=p
g=a3
h=a4
i=I
t=a6
u=a2
v=o
J=a5
x=a0
l=f
b=g
c=h
d=i
e=t
j=u
k=v
q=J
w=x
b:switch l{case 0:goto D
case 1:goto E
case 2:goto F
case 3:goto G
case 4:goto H
case 5:goto I
default:}
B=d
F=j
C=q
J:if uint32(e)<=uint32(C){goto K
}
if F!=0{goto L
}
aL=6
aM=B
aN=C
M:aO=aL
aP=aM
aQ=0
aR=aN
aS=2
N:V=aO
W=b
X=c
Y=aS
Z=aQ
aa=aP
ab=aR
i: *_i32(a,uint32(l2))=W
*_i32(a,uint32(l1))=X
*_i32(a,uint32(l0)+40)=e
*_i32(a,uint32(l0)+36)=ab
*_i32(a,uint32(l0)+20)=V
*_i32(a,uint32(l0)+24)=w
*_i32(a,uint32(l4))=Z
*_i32(a,uint32(l3))=aa
return Y
A:o=s
p=6
goto a
y:o=s
p=2
goto a
x:o=s
p=4
goto a
w:o=s
p=3
goto a
u:o=s
p=0
goto a
z:o=I
p=5
goto a
v:o=I
p=1
goto a
O:aY=1
f=aY
g=n^ -1+b
h=K+aY
u=y+j
v=al
l=f
b=g
c=h
j=u
k=v
goto b
e:f=0
g=ac
h=ad
i=ae
t=af
u=ag
J=ah
l=f
b=g
c=h
d=i
e=t
j=u
q=J
goto b
j:V=aV
W=0
X=c
Y=aX
Z=j
aa=aW
ab=q
goto i
k:aV=aU
aW=k
aX=0
goto j
l:aV=aT
aW=d
aX=0
goto j
P:f=5
g=b-aK
h=c+aK
t=H
v=G
l=f
b=g
c=h
e=t
k=v
goto b
Q:f=4
g=aw
h=ax
i=z
x=av
l=f
b=g
c=h
d=i
w=x
goto b
c:aK=1
goto P
R:G=k
H=e+1
goto c
m:V=0
W=aH
X=K
Y=aJ
Z=aI
aa=n+d
ab=q
goto i
S:aG=0
aH=aG
aI=y+j
aJ=aG
goto m
T:aH=b+y
aI=0
aJ=2
goto m
U:bf=int32(*_u8(a,uint32(c)))
bg=int32(*_u8(a,uint32(T+e)))
if bf==bg{goto R
}
f=6
i=k
l=f
d=i
goto b
d:aE=0
ac=D
ad=E
ae=k
af=aE
ag=j
ah=aE
goto e
I:if b==0{goto V
}
T= *_i32(a,uint32(l0)+12)
if T!=0{goto f
}
if e!=1{goto f
}
bd=int32(*_u8(a,uint32(c)))
if bd!=10{goto f
}
aC=1
D=b-aC
E=c+aC
goto d
W:G=d
H=e+1
goto c
n:aO=aA
aP=aB
aQ=j
aR=q
aS=3
goto N
g:az=1
f=2
g=b-az
h=c+az
i=S
l=f
b=g
c=h
d=i
goto b
X:R=int32(*_u8(a,uint32(c)))
ba= *_i32(a,uint32(l0)+16)
if uint32(e)<uint32(ba){goto Y
}
Z:if R==9{S=d
goto g
}
if R!=32{aA=ao
aB=d
goto n
}
S=d
goto g
H:if j!=0{goto aa
}
aL=3
aM=d
aN=q
goto M
h:A=O&255
if base.B2i32(uint32(A-48)<10)|base.B2i32(uint32(A|32-97)<6)==0{aA=N
aB=z
goto n
}
if 64<uint32(A){goto ab
}
at= -48
ac:if 96<uint32(A){goto ad
}
au=at
ae:av=au+A|w<<4
Q=1
aw=b-Q
ax=c+Q
if P&Q!=0{goto Q
}
f=3
g=aw
h=ax
i=z
x=av
l=f
b=g
c=h
d=i
w=x
goto b
G:if b==0{goto af
}
a9=int32(*_u8(a,uint32(c)))
N=2
O=a9
z=d
P=1
goto h
ag:ap= *_i32(a,uint32(l0)+12)
aq=base.B2i32(ap|e==0)
if r!=13{goto o
}
if aq==0{goto o
}
G=k
H=1
goto c
p:S=k
goto g
ah:if r!=32{goto ag
}
goto p
F:ao=4
if b!=0{goto X
}
aT=ao
goto l
E:if b==0{goto ai
}
r=int32(*_u8(a,uint32(c)))
if r!=9{goto ah
}
goto p
D:ak=0
n=ak
y=ak
aj:K=n+c
if n==b{goto S
}
al=n+d
am=int32(*_u8(a,uint32(K)))
if am==61{goto O
}
if n==j{goto T
}
*_u8(a,uint32(al))=uint8(am)
an=1
n=n+an
y=y-an
goto aj
ai:aU=1
goto k
o:L=1
if aq^L|base.B2i32(r!=10)==0{goto ak
}
as=0
a7= *_i32(a,uint32(l0)+16)
if uint32(a7)<=uint32(e){goto al
}
a8=int32(*_u8(a,uint32(e+ap)))
if a8!=r{goto am
}
G=k
H=e+1
goto c
ak:ar=1
D=b-ar
E=c+ar
goto d
al:N=L
O=r
z=k
P=as
goto h
am:N=L
O=r
z=k
P=as
goto h
af:aT=2
goto l
ab:at= -55
goto ac
ad:au= -87
goto ae
aa: *_u8(a,uint32(d))=uint8(w)
ay=1
ac=b
ad=c
ae=d+ay
af=e
ag=j-ay
ah=q
goto e
Y:bb= *_i32(a,uint32(l0)+12)
bc=int32(*_u8(a,uint32(bb+e)))
if R==bc{goto W
}
goto Z
V:aU=5
goto k
f:if e!=0{goto an
}
aD=1
ao:if aD==0{D=b
E=c
goto d
}
be= *_i32(a,uint32(l0)+16)
if uint32(e)<uint32(be){goto U
}
D=b
E=c
goto d
an:aD=T
goto ao
K:aF=0
ac=b
ad=c
ae=B
af=aF
ag=F
ah=aF
goto e
L:bh= *_i32(a,uint32(l0)+12)
bi=int32(*_u8(a,uint32(bh+C)))
*_u8(a,uint32(B))=uint8(bi)
U=1
B=B+U
F=F-U
C=C+U
goto J
}
func Fn11115(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ab,ac,ad,c,e,ae,af,ag,v,ah,ai,aj,h,ak,al,am int32
var w,an,ao,x,ap,y,aq,ar,as,at,au,z,av,A,B,p int32
var C,f,g,q,i,j,D,k,r,E,aw,F,l,ax,s,n int32
var G,H,ay,az,I,b,J,K,L,aA,N,aB,O,P,t,o int32
var aC,aD,aE,aF,aG,Q,R,aH,aI,aJ,S,T,aK,aL,U,aM int32
var aN,V,aO,aP,W,aQ,aR,aS,X,aT,aU,u,aV,aW,d int32
var aX,Y,aY,aZ,a0,a1,Z,a2,a3,aa int64
_,_,_,_=ae,ai,aF,aV
ab=m.G0
ac=m.G4
if ab-ac<65536{goto p
}
ad=m.G0
c=ad-48
m.G0=c
e=l1&536870911
if l2==0{goto d
}
if 4294967292<uint32(e-6){goto d
}
ae=Fn11223(m,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l0))
v= *_i32(a,uint32(ag)+20)
if v==0{goto d
}
ah=int32(*_u8(a,uint32(l0)+100))
if ah&1!=0{goto d
}
aX= *_i64(a,uint32(l0)+120)
ai=m.T0[v].(func(*base.Module,int32,int64,int32,int32)int32)(m,l0,aX,0,c+40)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Y=0
*_i64(a,uint32(l0)+144)=Y
*_i64(a,uint32(l0)+136)=Y
d:if e==4{goto q
}
if e==0{goto r
}
aI= *_i32(a,uint32(l0)+8)
if aI==0{goto s
}
switch e-3{case 0,2:goto f
default:}
t:S= -1
if l3==0{d=S
goto b
}
T=0
Fn11193(m,l0,T,2,1,51,8778099,T)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
d=S
b:m.G0=c+48
return d
p:base.Wasm_trap_unreachable()
for{}
a:return 0
q:h= -1
ak= *_i32(a,uint32(l0)+8)
if ak!=0{d=h
goto b
}
al= *_i32(a,uint32(l0)+32)
if al!=0{d=h
goto b
}
am= *_i32(a,uint32(l0))
w= *_i32(a,uint32(am)+24)
if w==0{d=h
goto b
}
an=m.T0[w].(func(*base.Module,int32,int32,int32)int32)(m,l0,4,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{d=h
goto b
}
d=0
goto b
c:a2= *_i64(a,uint32(l0)+144)
a3= *_i64(a,uint32(l0)+136)
aa=a2-a3
if aa<=0{goto g
}
if l1&536870912!=0{goto g
}
aS=int32(*_u16(a,uint32(l0)+80))
if aS&96==64{goto g
}
*_i64(a,uint32(c))=aa
X=0
Fn11193(m,l0,X,2,X,53,9600600,c)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
g:if e!=0{goto h
}
if l2==0{goto h
}
aU= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+108)=aU
h:u=0
if l1&1073741824==u{d=u
goto b
}
aV=Fn11207(m,l0,7)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
d=u
goto b
r:x= *_i32(a,uint32(l0)+108)
if x!=0{goto u
}
ap= *_i32(a,uint32(l0))
if ap!=27830688{goto e
}
y= *(*int32)(unsafe.Add(a,_consts[59]))
if y==0{goto e
}
aq= *_i32(a,uint32(l0)+8)
if aq!=0{goto e
}
ar= *_i32(a,uint32(l0)+32)
if ar!=0{goto e
}
as=m.T0[y].(func(*base.Module,int32,int32,int32)int32)(m,l0,0,l2)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if l2==0{goto c
}
if as==0{goto c
}
v:au=int32(*_u8(a,uint32(l0)+82))
z=(au-97)&255
if uint32(z)<=22{goto w
}
A=119
x: *_u8(a,uint32(c)+40)=uint8(A)
B=1
p=int32(*_u8(a,uint32(l0)+83))
if p==0{s=B
goto i
}
if p==98{f=B
g=0
goto j
}
if p==43{goto y
}
C=0
f=C
g=C
j:q=int32(*_u8(a,uint32(l0)+84))
if q==0{k=g
r=f
goto k
}
if q==98{goto z
}
if q!=43{i=g
j=f
goto l
}
i=1
j=f
l:D=int32(*_u8(a,uint32(l0)+85))
if D==98{E=i
goto m
}
if D!=43{k=i
r=j
goto k
}
k=1
r=j
k:if r!=0{E=k
goto m
}
F=k
l=1
A:if F==0{s=l
goto i
}
ax=43
*_u8(a,uint32(c+40+l))=uint8(ax)
s=l+1
i:n=c+40
G=0
*_u8(a,uint32(n+s))=uint8(G)
aY= *(*int64)(unsafe.Add(a,_consts[60]))
*_i64(a,uint32(c)+16)=aY
aZ= *(*int64)(unsafe.Add(a,_consts[61]))
*_i64(a,uint32(c)+24)=aZ
H=c+16
ay=int32(*_i8(a,uint32(n)))
az=Fn37982(m,9140770,ay,4)
a=m.M
if az==G{goto B
}
I=0
b=Fn38022(m,1184)
a=m.M
if b==I{o=I
goto n
}
J=0
base.MemoryFill(m,b,J,int32(128))
K=43
L=Fn37989(m,n,K)
a=m.M
aA=int32(*_u8(a,uint32(L)))
if aA==K{goto C
}
N=J
D:if N==0{goto E
}
F: *_i32(a,uint32(b)+128)=l0
P= -1
*_i32(a,uint32(b)+56)=P
*_i32(a,uint32(b)+72)=P
*_i32(a,uint32(b)+44)=1024
*_i32(a,uint32(b)+36)=23804
*_i32(a,uint32(b)+32)=23805
*_i32(a,uint32(b)+28)=23806
*_i32(a,uint32(b)+12)=23807
a0= *_i64(a,uint32(H))
*_i64(a,uint32(b)+132)=a0
a1= *_i64(a,uint32(H)+8)
*_i64(a,uint32(b)+140)=a1
*_i32(a,uint32(b)+76)=b+128
*_i32(a,uint32(b)+40)=b+156
t= *(*int32)(unsafe.Add(a,_consts[62]))
*_i32(a,uint32(b)+52)=t
if t!=0{goto G
}
H: *(*int32)(unsafe.Add(a,_consts[62]))=b
o=b
n: *_i32(a,uint32(l2))=o
if o!=0{goto I
}
Q=0
R=1
Fn11193(m,l0,Q,R,R,50,9062893,Q)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
d= -1
goto b
u:if l2==0{goto c
}
*_i32(a,uint32(l2))=x
goto c
e:if l2==0{goto c
}
goto v
w:av=int32(*_u8(a,uint32(z)+uint32(_consts[63])))
A=av
goto x
y:f=0
g=1
goto j
m:aw=98
*_u8(a,uint32(c)+41)=uint8(aw)
F=E
l=2
goto A
z:i=g
j=1
goto l
B: *(*int32)(unsafe.Add(a,_consts[32]))=28
o=0
goto n
C:N=L
goto D
E:aB=int32(*_u8(a,uint32(n)))
if aB==114{goto J
}
O=4
K: *_i32(a,uint32(b))=O
goto F
J:O=8
goto K
G: *_i32(a,uint32(t)+48)=b
goto H
I:aC=int32(*_u16(a,uint32(l0)+80))
aD=aC&65439|64
*_u16(a,uint32(l0)+80)=uint16(aD)
Z= *_i64(a,uint32(l0)+120)
if Z<=0{goto c
}
aE= *_i32(a,uint32(l2))
aF=Fn37948(m,aE,base.I32_wrap_i64(Z),0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto c
f:aL= *_i32(a,uint32(l0))
U= *_i32(a,uint32(aL)+24)
if U!=0{goto L
}
o:V= -1
if l3==0{d=V
goto b
}
aO= *_i32(a,uint32(l0))
aP= *_i32(a,uint32(aO)+16)
W=2
aQ= *_i32(a,uint32(e<<(uint(W)%32))+uint32(_consts[64]))
*_i32(a,uint32(c)+36)=aQ
*_i32(a,uint32(c)+32)=aP
Fn11193(m,l0,0,W,1,51,8619957,c+32)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
d=V
goto b
s:aJ= *_i32(a,uint32(l0)+32)
if aJ==0{goto f
}
switch e-3{case 0,2:goto f
default:goto t
}
L:aM=m.T0[U].(func(*base.Module,int32,int32,int32)int32)(m,l0,e,l2)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{goto c
}
goto o
goto o
}
func Fn11888(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,am,t,an,u,ao,ap,c,g,j,v,f,aq,w,x int32
var F,ar,G,as,H,y,I,z,J,at,K,k,au,av,L,N int32
var aw,A,ax,ay,az,O,h,P,Q,R,B,S,aA,aB,aC,l int32
var C,T,aD,U,aE,aF,aG,q,V,W,aH,X,aI,Y,d,n int32
var r,aJ,D,aK,Z,aa,aL,aM,aN,aO,ab,aP,aQ,aR,aS,ac int32
var aT,aU,ad,ae,i,aV,aW,aX,aY,e,aZ,a0,o,a1,a2,a3 int32
var af,a4,a5,a6,a7,a8,s,ag,ah,a9,ba,bb,E,bc,bd,be int32
var ai,bf,bg,bh,bi,aj,ak,al int32
var bj int64
p=m.G0
b=p+ -64
m.G0=b
am=int32(*_u16(a,uint32(l1)))
if am==1{goto q
}
c= *_i32(a,uint32(l1)+8)
g=c+20
j=23688632
v=8793884
r:f= *_i32(a,uint32(c)+16)
aq= *_i32(a,uint32(j-4))
if f==aq{goto s
}
t:J= *_i32(a,uint32(j+4))
if J!=0{j=j+12
v=J
goto r
}
at=int32(*_u16(a,uint32(l1)+2))
O=at
u:if O&65535==0{goto j
}
h= *_i32(a,uint32(l1)+8)
P= *_i32(a,uint32(h)+16)
Q= *(*int32)(unsafe.Add(a,_consts[65]))
R= *_i32(a,uint32(Q)+260)
B= *_i32(a,uint32(R)+16)
if P==B{goto v
}
l=P
C=Q
w:T= *_i32(a,uint32(C)+264)
aD= *_i32(a,uint32(T)+16)
if aD==l{goto x
}
q=l
V=C
y:W= *_i32(a,uint32(V)+84)
aH= *_i32(a,uint32(W)+16)
if aH!=q{goto z
}
X=20
aI=Fn13678(m,h+X,q,W+X,q)
a=m.M
if aI!=0{goto A
}
Y=3
B:d=Y
g:if d==0{goto j
}
n=0
r= *(*int32)(unsafe.Add(a,_consts[66]))
if r==n{i=n
goto d
}
aJ=int32(*_u8(a,uint32(r)+6))
if aJ&64!=0{i=n
goto d
}
D= *(*int32)(unsafe.Add(a,_consts[67]))
if D!=0{goto C
}
aK= *_i32(a,uint32(r)+8)
if aK==0{goto e
}
if d==2{goto D
}
Z=9113645
E:if d==1{goto F
}
aa=Z
G: *_i32(a,uint32(b)+32)=aa
Fn13872(m,64,8876080,p+-32)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:m.G0=b- -64
return
k: *_i32(a,uint32(al))=int32(1)<<(uint(ak)%32)
goto c
H: *_i32(a,uint32(A))=2097152
goto c
l: *_i32(a,uint32(A))=aj
goto c
I:aj=1022
goto l
J:ax=Fn13712(m,c,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(b)+48)=ax
Fn13872(m,64,9068541,p+-16)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
m: *_i32(a,uint32(l0))=0
A=l0+4
switch t-13{case 0:goto H
default:ak=t
al=A
goto k
case 3:goto I
case 5:aj=12
goto l
}
K:Fn13872(m,64,8876382,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
q:t=int32(*_u16(a,uint32(l1)+2))
if t!=15{goto m
}
an= *(*int32)(unsafe.Add(a,_consts[67]))
if an!=0{goto m
}
u= *(*int32)(unsafe.Add(a,_consts[66]))
if u==0{goto n
}
ao=int32(*_u8(a,uint32(u)+6))
if ao&64!=0{goto n
}
ap= *_i32(a,uint32(u)+8)
if ap!=0{goto K
}
n: *_i32(a,uint32(l0))=0
ak=15
al=l0+4
goto k
L:K=int32(*_u16(a,uint32(l1)+2))
k=int32(*_u8(a,uint32(j)))
if k==0{O=K
goto u
}
if K&1==0{goto J
}
if k==13{goto M
}
*_i32(a,uint32(l0))=0
if k==16{goto N
}
L=int32(1)<<(uint(k)%32)
O:if k==18{goto P
}
N=L
Q: *_i32(a,uint32(l0)+4)=N
goto c
s:if g==v{goto R
}
if f==0{goto o
}
w=g
x=v
F=f
S:ar=int32(*_u8(a,uint32(w)))
G=int32(*_u8(a,uint32(ar)+uint32(_consts[51])))
as=int32(*_u8(a,uint32(x)))
H=int32(*_u8(a,uint32(as)+uint32(_consts[51])))
if G==H{goto T
}
z=G-H
p:if z==0{goto L
}
goto t
R:z=0
goto p
o:z=base.B2i32(uint32(f)<uint32(f))-base.B2i32(uint32(f)<uint32(f))
goto p
T:y=1
I=F-y
if I!=0{w=w+y
x=x+y
F=I
goto S
}
goto o
M: *_i32(a,uint32(l0)+4)=18874496
au= *(*int32)(unsafe.Add(a,_consts[65]))
av= *_i32(a,uint32(au)+256)
*_i32(a,uint32(l0))=av
goto c
N:L=1022
goto O
P:N=12
goto Q
a:return
U:Fn13872(m,64,8485986,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
V:Fn13872(m,64,8937478,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:a1=int32(*_u16(a,uint32(l1)+2))
if a1!=1{goto b
}
a2= *_i32(a,uint32(c)+16)
switch a2-6{case 0:goto W
case 1:goto X
case 2:goto Y
default:}
b:be= *(*int32)(unsafe.Add(a,_consts[68]))
ai=m.T0[be].(func(*base.Module,int32)int32)(m,o)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn13886(m,ai)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(l0)+4)=16777216
*_i32(a,uint32(l0))=ai
goto c
d:if d==1{goto Z
}
if i==0{e=c
goto i
}
aX= *(*int32)(unsafe.Add(a,_consts[67]))
aY= *_i32(a,uint32(aX)+8)
e=aY
i:aZ=int32(*_u8(a,uint32(e)+4))
if aZ&64!=0{o=e
goto h
}
a0= *_i32(a,uint32(e))
*_i32(a,uint32(e))=a0+1
o=e
goto h
e:ac= *(*int32)(unsafe.Add(a,_consts[67]))
if ac==0{goto aa
}
ad= *_i32(a,uint32(ac)+16)
if ad&2!=0{i=n
goto d
}
ae=ad
ab:i=base.B2i32(ae&4==0)
goto d
C:if d!=2{goto e
}
aR= *_i32(a,uint32(D)+16)
if aR&2!=0{goto e
}
aS= *_i32(a,uint32(D)+8)
if aS==0{goto U
}
goto e
j:aM=int32(*_u8(a,uint32(l1)+16))
if aM!=6{goto V
}
aN= *_i32(a,uint32(l1)+8)
aO=int32(*_u16(a,uint32(l1)+2))
ab=Fn11865(m,aN,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn11816(m,ab,8938900)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
o=ab
goto h
v:S=20
aA=Fn13678(m,h+S,B,R+S,B)
a=m.M
if aA!=0{aB= *(*int32)(unsafe.Add(a,_consts[65]))
aC= *_i32(a,uint32(h)+16)
l=aC
C=aB
goto w
}
d=1
goto g
x:U=20
aE=Fn13678(m,h+U,l,T+U,l)
a=m.M
if aE!=0{aF= *(*int32)(unsafe.Add(a,_consts[65]))
aG= *_i32(a,uint32(h)+16)
q=aG
V=aF
goto y
}
d=2
goto g
z:d=0
goto g
A:Y=0
goto B
D:Z=8486166
goto E
F:aa=8866410
goto G
aa:aT= *_i32(a,uint32(r)+8)
if aT==0{i=n
goto d
}
aU= *_i32(a,16)
ae=aU
goto ab
Z:if i==0{e=c
goto i
}
aV= *(*int32)(unsafe.Add(a,_consts[67]))
aW= *_i32(a,uint32(aV)+4)
e=aW
goto i
f:ag= *_i32(a,uint32(s)+8)
ah= *(*int32)(unsafe.Add(a,_consts[69]))
if ah!=0{goto ac
}
ad:bb= *(*int32)(unsafe.Add(a,_consts[70]))
if bb!=0{goto ae
}
E=9844351
af:if ag!=0{goto ag
}
*_i32(a,uint32(b)+8)=E
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=c
Fn13870(m,128,8852449,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto b
Y:bj= *_i64(a,uint32(g))
if bj!=7305808869231650162{goto b
}
s=23688836
goto f
W:a7= *_i32(a,uint32(g))
a8=int32(*_u16(a,uint32(c+24)))
if a7^1651863396|(a8^25964)!=0{goto b
}
s=23688824
goto f
X:a3= *_i32(a,uint32(g))
af=c+23
a4= *_i32(a,uint32(af))
if a3^1819242338|(a4^1851876716)==0{s=23688800
goto f
}
a5= *_i32(a,uint32(g))
a6= *_i32(a,uint32(af))
if a5^1702129257|(a6^1919248229)!=0{goto b
}
s=23688812
goto f
ac:a9=Fn13252(m,ah,c)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9!=0{goto b
}
goto ad
ae:E=9594903
goto af
ag: *_i32(a,uint32(b)+28)=E
*_i32(a,uint32(b)+24)=o
*_i32(a,uint32(b)+20)=ag
*_i32(a,uint32(b)+16)=c
Fn13870(m,128,8852347,p+-48)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
goto b
}
func Fn12277(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var R,o,p,S,T,h,f,U,y,V,r,W,X,b,Y,Z int32
var z,aa,ab,A,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an int32
var ao,ap,c,aq,ar,B,as,at,au,C,av,aw,ax,ay,az,s int32
var t,aA,aB,D,aC,E,aD,aE,i,j,F,aF,aG,aH,aI,aJ int32
var aK,G,aL,aM,aN,aO,aP,aQ,u,H,v,aR,aS,k,aT,aU int32
var g,aV,aW,I,J,aX,aY,q,w,K,aZ,a0,x,a1,L,a2 int32
var a3,a4,N,a5,d,e int32
var a6,a7,a8,l,O,n,P,Q int64
R=m.G0
o=R-16
m.G0=o
p= *_i32(a,uint32(l0))
S=int32(*_u8(a,uint32(l0)+9))
if S==0{goto f
}
T= *_i32(a,uint32(p))
if T!=1{goto f
}
b=p
k:Y=int32(*_u8(a,uint32(l1)+8))
if Y==4{goto l
}
Z= *_i32(a,uint32(b))
z=1
*_i32(a,uint32(b))=Z+z
a8=Fn13168(m,l1,z,l4)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b))
A=ab-1
*_i32(a,uint32(b))=A
if A==0{goto m
}
af= *(*int32)(unsafe.Add(a,_consts[31]))
if af==0{l=a8
goto g
}
ag=int32(*_u8(a,uint32(l3)+27))
if ag==0{goto b
}
ah= *_i32(a,uint32(l3)+12)
d=l4+ah
e=0
c: *_i32(a,uint32(d)+8)=e
b:m.G0=o+16
return
f:h= *_i32(a,uint32(p)+16)
f=Fn11462(m,(h+28)&-8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(f)+16)=h
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
y=f+20
if h!=0{goto n
}
o:V=0
*_u8(a,uint32(h+y))=uint8(V)
r= *_i32(a,uint32(l0))
a6= *_i64(a,uint32(r)+8)
*_i64(a,uint32(f)+8)=a6
W=int32(*_u8(a,uint32(l0)+9))
if W!=0{goto p
}
q: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=f
b=f
goto k
a:return
n:base.MemoryCopy(m,y,p+20,h)
goto o
p:X= *_i32(a,uint32(r))
*_i32(a,uint32(r))=X-1
goto q
g:O=int64(*_u32(a,uint32(b)+16))
if l<0-O{goto r
}
al=int32(*_u8(a,uint32(l2)+8))
if al!=6{goto s
}
E= *_i32(a,uint32(l2))
aD=int32(*_u8(a,uint32(E)+20))
aE= *_i32(a,uint32(E)+16)
i=aD
j=aE
d:if j==1{goto h
}
if j==0{goto t
}
aI= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aI+1
Fn13870(m,2,8506988,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(b))
G=aK-1
*_i32(a,uint32(b))=G
if G==0{goto u
}
aO= *(*int32)(unsafe.Add(a,_consts[31]))
if aO==0{goto h
}
aP=int32(*_u8(a,uint32(l3)+27))
if aP==0{goto b
}
aQ= *_i32(a,uint32(l3)+12)
d=l4+aQ
e=0
goto c
l:a7= *_i64(a,uint32(l1))
l=a7
goto g
m:Fn11415(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=int32(*_u8(a,uint32(l3)+27))
if ad==0{goto b
}
ae= *_i32(a,uint32(l3)+12)
d=l4+ae
e=1
goto c
r: *_i64(a,uint32(o))=l
Fn13870(m,2,9011579,o)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=int32(*_u8(a,uint32(l3)+27))
if aj==0{goto b
}
ak= *_i32(a,uint32(l3)+12)
d=l4+ak
e=1
goto c
s:am= *_i32(a,uint32(b))
*_i32(a,uint32(b))=am+1
an=int32(*_u8(a,uint32(l2)+8))
if an==0{goto v
}
w:c=Fn13649(m,l2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(b))
B=ar-1
*_i32(a,uint32(b))=B
if B==0{goto x
}
if c==0{goto y
}
s=int32(*_u8(a,uint32(c)+20))
t= *_i32(a,uint32(c)+16)
aA=int32(*_u8(a,uint32(c)+4))
if aA&64!=0{i=s
j=t
goto d
}
aB= *_i32(a,uint32(c))
D=aB-1
*_i32(a,uint32(c))=D
if D!=0{i=s
j=t
goto d
}
Fn11415(m,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
i=s
j=t
goto d
v:ao= *_i32(a,uint32(l3)+32)
Fn12090(m,ao,l4)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto w
x:Fn11415(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if c==0{goto e
}
at=int32(*_u8(a,uint32(c)+4))
if at&64!=0{goto e
}
au= *_i32(a,uint32(c))
C=au-1
*_i32(a,uint32(c))=C
if C!=0{goto e
}
Fn11415(m,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
e:aw=int32(*_u8(a,uint32(l3)+27))
if aw==0{goto b
}
ax= *_i32(a,uint32(l3)+12)
d=l4+ax
e=1
goto c
y:ay=int32(*_u8(a,uint32(l3)+27))
if ay==0{goto b
}
az= *_i32(a,uint32(l3)+12)
d=l4+az
e=0
goto c
h:n=l>>63&O+l
u= *_i32(a,uint32(b)+16)
if uint64(base.I64_extend_i32_u(u))<=uint64(n){goto z
}
x= *_i32(a,uint32(l0))
*_i64(a,uint32(x)+8)=0
a1= *_i32(a,uint32(x)+4)
*_i32(a,uint32(x)+4)=a1& -513
L=base.I32_wrap_i64(n)
A:a2= *_i32(a,uint32(l0))
*_u8(a,uint32(a2+L+20))=uint8(i)
a3=int32(*_u8(a,uint32(l3)+27))
if a3==0{goto b
}
a4= *_i32(a,uint32(l3)+12)
N=l4+a4
a5= *_i32(a,uint32(i&255<<2)+uint32(_consts[71]))
*_i32(a,uint32(N))=a5
d=N
e=6
goto c
t:F=0
Fn13876(m,F,8507046,F)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG=int32(*_u8(a,uint32(l3)+27))
if aG==0{goto b
}
aH= *_i32(a,uint32(l3)+12)
d=l4+aH
e=1
goto c
u:Fn11415(m,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=int32(*_u8(a,uint32(l3)+27))
if aM==0{goto b
}
aN= *_i32(a,uint32(l3)+12)
d=l4+aN
e=1
goto c
z:P=4026531840
if P<=n{goto B
}
Q=n
C:H=base.I32_wrap_i64(Q)
v=H+1
aR=int32(*_u8(a,uint32(b)+4))
if aR&64!=0{goto i
}
aS= *_i32(a,uint32(b))
if aS!=1{goto i
}
k=Fn11467(m,b,1,v,24)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i64(a,uint32(k)+8)=0
*_i32(a,uint32(k)+16)=v
aU= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=aU& -513
q=k
j: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=q
w=base.I32_wrap_i64(n)
K=w-u
if K!=0{goto D
}
E:aZ= *_i32(a,uint32(l0))
a0=0
*_u8(a,uint32(aZ+w+21))=uint8(a0)
L=w
goto A
B:Q=P
goto C
i:g=Fn11462(m,(H+29)&-8)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(g)+16)=v
*_i64(a,uint32(g))=94489280513
*_i64(a,uint32(g)+8)=0
aW= *_i32(a,uint32(b)+16)
I=aW+1
if I!=0{goto F
}
G:aX=int32(*_u8(a,uint32(b)+4))
if aX&64!=0{q=g
goto j
}
aY= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aY-1
q=g
goto j
F:J=20
base.MemoryCopy(m,g+J,b+J,I)
goto G
D:base.MemoryFill(m,u+q+20,int32(32),K)
goto E
}
func Fn12598(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ah,ai,aj,d,ak,b,z,j,A,B,g,p,al,am,an,ao int32
var ap,aq,ar,as,at,au,h,t,av,aw,ax,e,ay,az,aA,aB int32
var R,C,aC,aD,c,aE,aF,aG,aH,S,D,aI,E,aJ,aK,u int32
var F,aL,aM,aN,v,aO,aP,aQ,q,aR,T,aS,k,aT,aU,aV int32
var aW,aX,U,aY,aZ,a0,a1,l,i,V,a2,a3,n,W,f,G int32
var w,a4,H,I,r,X,J,Y,Z,aa,K,a5,ab,ac,ad,a6 int32
var o,a7,a8,a9,ba,s,bb,bc,bd,be,ae,bf,bg,bh,L,N int32
var bi,bj,bk,af,O,ag,P,x,bl,bm,Q,y,bn int64
_=bi
ah=m.G0
ai=m.G4
if ah-ai<65536{goto q
}
aj=m.G0
d=aj-48
m.G0=d
ak= *_i32(a,uint32(l3)+12)
b=l4+ak
z=int32(*_u8(a,uint32(l0)+8))
if z!=7{goto r
}
g=l0
s:p= *_i32(a,uint32(g))
al= *_i32(a,uint32(p))
if uint32(al)<2{l=g
goto c
}
am=Fn13279(m,p)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(g)+8)=775
*_i32(a,uint32(g))=am
ao=int32(*_u8(a,uint32(p)+4))
if ao&64!=0{l=g
goto c
}
ap= *_i32(a,uint32(p))
*_i32(a,uint32(p))=ap-1
l=g
c:i= *_i32(a,uint32(l))
if l1==0{goto t
}
n=l1
u:W=int32(*_u8(a,uint32(n)+8))
if W!=4{goto v
}
bk= *_i64(a,uint32(n))
Q=bk
w: *_i64(a,uint32(d)+40)=Q
y=Q
x:bd=int32(*_u8(a,uint32(i)+8))
if bd&4==0{goto i
}
bn=int64(*_u32(a,uint32(i)+20))
if uint64(bn)<=uint64(y){goto i
}
be= *_i32(a,uint32(i)+16)
ae=be+base.I32_wrap_i64(y)<<4
bf=int32(*_u8(a,uint32(ae)+8))
if bf!=0{N=ae
goto f
}
i:bg=Fn13305(m,i,y)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
L=bg
y:if L!=0{N=L
goto f
}
z: *_i32(a,uint32(b)+8)=1
b:m.G0=d+48
return
q:base.Wasm_trap_unreachable()
for{}
j:if t!=8{goto A
}
e= *_i32(a,uint32(h))
ay= *_i32(a,uint32(e))
*_i32(a,uint32(e))=ay+1
if l1==0{goto k
}
az=int32(*_u8(a,uint32(l1)+8))
if az!=0{goto k
}
Fn12086(m,l4)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
C=28089048
l:aC= *_i32(a,uint32(e)+20)
aD= *_i32(a,uint32(aC)+28)
c=m.T0[aD].(func(*base.Module,int32,int32,int32,int32)int32)(m,e,C,1,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if c==28089048{goto B
}
if c==0{goto m
}
S=int32(*_u8(a,uint32(c)+8))
switch S{case 0:goto m
default:case 10:goto C
}
if c==b{u=c
F=S
goto n
}
D= *_i32(a,uint32(c))
aI= *_i32(a,uint32(c)+4)
E= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=E
*_i32(a,uint32(b)+4)=aI
*_i32(a,uint32(b))=D
if E&65280==0{u=b
F=E
goto n
}
aJ= *_i32(a,uint32(D))
*_i32(a,uint32(D))=aJ+1
aK=int32(*_u8(a,uint32(b)+8))
u=b
F=aK
n:if F&255==8{q=u
goto g
}
aL= *_i32(a,uint32(e)+16)
aM= *_i32(a,uint32(aL)+4)
*_i32(a,uint32(d)+16)=aM
Fn13870(m,8,8523155,d+16)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
q=u
g:if q==b{goto h
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=q
h:aR= *_i32(a,uint32(e))
T=aR-1
*_i32(a,uint32(e))=T
if T!=0{goto b
}
Fn13596(m,e)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
D:if 2<uint32(B){h=A
t=B
goto j
}
aq= *_i32(a,uint32(j)+24)
if aq==0{goto o
}
ar=Fn12087(m,j)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto o
}
*_i32(a,uint32(b)+8)=0
goto b
r:if z!=10{h=l0
t=z
goto j
}
j= *_i32(a,uint32(l0))
A=j+8
B=int32(*_u8(a,uint32(j)+16))
if B!=7{goto D
}
g=A
goto s
a:return
o:at=Fn13254(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(j)+16)=775
*_i32(a,uint32(j)+8)=at
l=A
goto c
E:if uint32(t)<=2{goto F
}
Fn12279(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto b
A:if t!=6{goto E
}
if l1==0{goto G
}
bi=Fn13168(m,l1,1,l4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn12066(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
H: *_i32(a,uint32(b)+8)=0
goto b
G:Fn12288(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto H
k:if l2!=1{C=l1
goto l
}
aB= *_i32(a,uint32(l1)+12)
if aB==1{goto I
}
R=0
J:C=l1+R
goto l
I:R=16
goto J
B:aF= *_i32(a,uint32(e)+16)
*_i32(a,uint32(b)+8)=1
aG= *_i32(a,uint32(aF)+4)
*_i32(a,uint32(d))=aG
Fn13870(m,8,8523155,d)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto h
m: *_i32(a,uint32(b)+8)=0
goto h
C:v= *_i32(a,uint32(c))
aO= *_i32(a,uint32(v))
if aO!=1{q=c
goto g
}
bj= *_i64(a,uint32(v)+8)
aP= *_i32(a,uint32(v)+16)
*_i32(a,uint32(c)+8)=aP
*_i64(a,uint32(c))=bj
Fn11458(m,v)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
q=c
goto g
F:k=Fn13254(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(h))=k
aU=int32(*_u8(a,uint32(h)+8))
*_i32(a,uint32(h)+8)=775
if aU!=2{l=h
goto c
}
aV= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aV+1
Fn13870(m,8192,9041323,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(k))
U=aX-1
*_i32(a,uint32(k))=U
if U!=0{l=h
goto c
}
Fn13315(m,k)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if l1==0{goto p
}
aZ=int32(*_u8(a,uint32(l1)+8))
if aZ!=0{goto p
}
Fn12086(m,l4)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
p: *_i32(a,uint32(b)+8)=1
goto b
f: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=N
goto b
t:V=Fn13301(m,i,28089048)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if V!=0{N=V
goto f
}
Fn12079(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto b
K:bm= *_i64(a,uint32(d)+32)
Q=bm
goto w
d:bb=Fn13290(m,i,s)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
L=bb
goto y
L:a8=Fn12083(m,i,n,d+32,l4)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
switch a8-4{case 0:goto K
default:goto z
case 2:goto M
}
N:goto L
O:a7= *_i32(a,uint32(n))
n=a7+8
goto u
P:f= *_i32(a,uint32(n))
G=int32(*_i8(a,uint32(f)+20))
if 57<G{s=f
goto d
}
w= *_i32(a,uint32(f)+16)
if G<=47{goto Q
}
R:H=f+20
I=d+40
r=0
X=int32(*_u8(a,uint32(H)))
J=base.B2i32(X==45)
Y=H+J
af=int64(*_i8(a,uint32(Y)))
if base.B2i32(1<uint32(w))&base.B2i32(af==48)!=0{o=r
goto e
}
if 19<w-J{o=r
goto e
}
O=af-48
*_i64(a,uint32(I))=O
if X==45{goto S
}
Z=1
T:if w!=Z{goto U
}
x=O
V:a6=int32(*_u8(a,uint32(H)))
if a6==45{goto W
}
if x<0{o=r
goto e
}
X:o=1
e:if o==0{s=f
goto d
}
bl= *_i64(a,uint32(d)+40)
y=bl
goto x
v:switch W-6{case 0:goto P
default:goto N
case 4:goto O
}
Q:if G!=45{s=f
goto d
}
a4=int32(*_u8(a,uint32(f)+21))
if uint32((a4-58)&255)<246{s=f
goto d
}
goto R
S:Z=2
goto T
U:aa=J^ -1+w
ag=O
K=Y+1
Y:a5=int32(*_u8(a,uint32(K)))
ab=a5-48
if 9<uint32(ab&255){o=r
goto e
}
P=ag*10+base.I64_extend_i32_u(ab)&255
*_i64(a,uint32(I))=P
ac=1
ad=aa-ac
if ad!=0{aa=ad
ag=P
K=K+ac
goto Y
}
x=P
goto V
W:if x-1<0{o=r
goto e
}
*_i64(a,uint32(I))=0-x
goto X
M:ba= *_i32(a,uint32(d)+32)
s=ba
goto d
}
func Fn13037(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,T,U,V,W,z,e,i,j,X,Y,k,Z,aa,ab,b int32
var f,l,n,ac,ad,o,ae,af,ag,c,g,p,q,ah,ai,r int32
var aj,ak,al,d,am,an,ao,s,ap,A,aq,B,ar,as,at,au int32
var t,av,C,aw,D,ax,ay,az,aA,u,aB,E,aC,F,aD,aE int32
var aF,aG,G,H,v,aH,aI,I,aJ,J,aK,aL,aM,aN,aO,aP int32
var aQ,aR,w,aS,K,aT,L,aU,aV,aW,aX,aY,aZ,x,a0,N int32
var a1,O,a2,a3,a4,a5,a6,a7,y,a8,P,a9,Q,ba,bb,bc int32
var bd,R,be,bf,bg,S,bh int32
_=bc
h=0
T=m.G0
U=m.G4
if T-U<65536{goto n
}
V=m.G0
m.G0=V-32
*_i32(a,uint32(l0))=l1
W= *_i32(a,uint32(l1)+12)
z=l0+W
*_i32(a,uint32(z)+8)=1
e= *_i32(a,uint32(l1)+4)
i=int32(*_u8(a,uint32(l1)+25))
if i&6!=0{goto o
}
switch i-1{case 0:goto p
default:b=h
case 7:goto q
}
b:f= *_i32(a,uint32(l1)+8)
l=int32(*_u8(a,uint32(l1)+26))
if l&6!=0{goto r
}
switch l-1{case 0:goto s
default:c=h
case 7:goto t
}
c:g= *_i32(a,uint32(l1)+32)
p=int32(*_u8(a,uint32(l1)+53))
if p&6!=0{goto u
}
switch p-1{case 0:goto v
default:d=h
case 7:goto w
}
d:am= *(*int32)(unsafe.Add(a,_consts[31]))
if am!=0{goto x
}
aG= *(*int32)(unsafe.Add(a,_consts[72]))
G= *_i32(a,uint32(l1)+16)
H= *_i32(a,uint32(aG+G<<2))
v= *_i32(a,uint32(H)+36)
if v&1!=0{goto y
}
I=v
z:aJ=int32(*_u8(a,uint32(H)))
if aJ==1{goto A
}
J=28094504
B:aK= *_i32(a,uint32(J))
aL= *_i32(a,uint32(I+aK<<2))
if aL!=3{goto C
}
aN= *(*int32)(unsafe.Add(a,_consts[73]))
aO= *_i32(a,uint32(aN+G<<2))
m.T0[aO].(func(*base.Module,int32,int32,int32,int32))(m,z,b,c,d)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
D:aQ=int32(*_u8(a,uint32(l1)+25))
if aQ&6==0{goto i
}
aR= *_i32(a,uint32(l1)+4)
w=l0+aR
aS=int32(*_u8(a,uint32(w)+9))
if aS==0{goto j
}
K= *_i32(a,uint32(w))
aT= *_i32(a,uint32(K))
L=aT-1
*_i32(a,uint32(K))=L
if L!=0{goto j
}
aU= *_i32(a,uint32(w))
Fn13802(m,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=int32(*_u8(a,uint32(l1)+25))
if aW&6==0{goto i
}
j:aX= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0+aX)+8)=0
i:aY=int32(*_u8(a,uint32(l1)+26))
if aY&6==0{goto k
}
aZ= *_i32(a,uint32(l1)+8)
x=l0+aZ
a0=int32(*_u8(a,uint32(x)+9))
if a0==0{goto l
}
N= *_i32(a,uint32(x))
a1= *_i32(a,uint32(N))
O=a1-1
*_i32(a,uint32(N))=O
if O!=0{goto l
}
a2= *_i32(a,uint32(x))
Fn13802(m,a2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=int32(*_u8(a,uint32(l1)+26))
if a4&6==0{goto k
}
l:a5= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0+a5)+8)=0
k:a6=int32(*_u8(a,uint32(l1)+53))
if a6&6==0{goto e
}
a7= *_i32(a,uint32(l1)+32)
y=l0+a7
a8=int32(*_u8(a,uint32(y)+9))
if a8==0{goto e
}
P= *_i32(a,uint32(y))
a9= *_i32(a,uint32(P))
Q=a9-1
*_i32(a,uint32(P))=Q
if Q!=0{goto e
}
ba= *_i32(a,uint32(y))
Fn13802(m,ba)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
e:bc=27830836
bd= *(*int32)(unsafe.Add(a,_consts[74]))
R=bd-1
*(*int32)(unsafe.Add(a,_consts[74]))=R
if R==0{goto E
}
F:be=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if be==1{goto G
}
m:bg= *_i32(a,uint32(l0))
S=bg+56
H:bh=m.G0
m.G0=bh+32
return S
n:base.Wasm_trap_unreachable()
for{}
o:if i==2{goto I
}
j=l0+e
X=int32(*_u8(a,uint32(j)+8))
if X!=10{b=j
goto b
}
Y= *_i32(a,uint32(j))
b=Y+8
goto b
I:b=l0+e
goto b
q:k=l0+e
Z=int32(*_u8(a,uint32(k)+8))
switch Z{case 0:goto J
default:b=k
goto b
case 10:goto K
}
p:b=e
goto b
K:ab= *_i32(a,uint32(k))
b=ab+8
goto b
J:Fn12090(m,e,l0)
a=m.M
aa=m.ExcPending
if aa==0{b=28089048
goto b
}
a:return 0
r:if l==2{goto L
}
n=l0+f
ac=int32(*_u8(a,uint32(n)+8))
if ac!=10{c=n
goto c
}
ad= *_i32(a,uint32(n))
c=ad+8
goto c
L:c=l0+f
goto c
t:o=l0+f
ae=int32(*_u8(a,uint32(o)+8))
switch ae{case 0:goto M
default:c=o
goto c
case 10:goto N
}
s:c=f
goto c
N:ag= *_i32(a,uint32(o))
c=ag+8
goto c
M:Fn12090(m,f,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c=28089048
goto c
u:if p==2{goto O
}
q=l0+g
ah=int32(*_u8(a,uint32(q)+8))
if ah!=10{d=q
goto d
}
ai= *_i32(a,uint32(q))
d=ai+8
goto d
O:d=l0+g
goto d
w:r=l0+g
aj=int32(*_u8(a,uint32(r)+8))
switch aj{case 0:goto P
default:d=r
goto d
case 10:goto Q
}
v:d=g
goto d
Q:al= *_i32(a,uint32(r))
d=al+8
goto d
P:Fn12090(m,g,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d=28089048
goto d
x:an=int32(*_u8(a,uint32(l1)+25))
if an&6==0{goto f
}
ao= *_i32(a,uint32(l1)+4)
s=l0+ao
ap=int32(*_u8(a,uint32(s)+9))
if ap==0{goto f
}
A= *_i32(a,uint32(s))
aq= *_i32(a,uint32(A))
B=aq-1
*_i32(a,uint32(A))=B
if B!=0{goto f
}
ar= *_i32(a,uint32(s))
Fn13802(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
f:at=int32(*_u8(a,uint32(l1)+26))
if at&6==0{goto g
}
au= *_i32(a,uint32(l1)+8)
t=l0+au
av=int32(*_u8(a,uint32(t)+9))
if av==0{goto g
}
C= *_i32(a,uint32(t))
aw= *_i32(a,uint32(C))
D=aw-1
*_i32(a,uint32(C))=D
if D!=0{goto g
}
ax= *_i32(a,uint32(t))
Fn13802(m,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
g:az=int32(*_u8(a,uint32(l1)+53))
if az&6==0{goto h
}
aA= *_i32(a,uint32(l1)+32)
u=l0+aA
aB=int32(*_u8(a,uint32(u)+9))
if aB==0{goto h
}
E= *_i32(a,uint32(u))
aC= *_i32(a,uint32(E))
F=aC-1
*_i32(a,uint32(E))=F
if F!=0{goto h
}
aD= *_i32(a,uint32(u))
Fn13802(m,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
h:aF= *_i32(a,uint32(l0))
S=aF
goto H
y:aH= *(*int32)(unsafe.Add(a,_consts[30]))
aI= *_i32(a,uint32(aH+v))
I=aI
goto z
A:J=28094508
goto B
C:Fn12064(m,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto D
E: *(*int32)(unsafe.Add(a,_consts[74]))=65536
m.Gophper.Yield(m)
a=m.M
goto F
G:Fn12099(m,l0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto m
goto m
}
func Fn13318(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,aB,aC,aD,e,o,aE,E,p,aF,f,aG,F,aH,aI,G int32
var H,l,aJ,t,u,aK,q,c,I,J,aL,K,g,v,L,N int32
var aM,aN,O,P,Q,h,aO,R,S,T,aP,U,V,W,X,aQ int32
var aR,aS,aT,aU,w,Y,Z,r,x,aV,b,aW,aa,aX,ab,aY int32
var aZ,ac,ad,ae,af,y,i,ag,a0,ah,a1,ai,a2,a3,a4,a5 int32
var aj,ak,n,a6,z,A,a7,s,d,al,am,a8,an,j,B,ao int32
var ap,a9,ba,aq,ar,as,k,bb,at,au,av,bc,aw,ax,ay,az int32
var bd,be,bf,bg,bh,C,aA int32
var bi,bj int64
D=0
aB=m.G0
aC=m.G4
if aB-aC<65536{goto j
}
aD=m.G0
e=aD-16
m.G0=e
o= *_i32(a,uint32(l0)+20)
aE=int32(*_u8(a,uint32(l0)+8))
if aE&4!=0{goto k
}
if o==0{goto a
}
Z=o
r=D
l:x=r<<5
aV= *_i32(a,uint32(l0)+16)
b=x+aV
aW=int32(*_u8(a,uint32(b)+8))
if aW!=0{goto m
}
C=Z
n:aA=r+1
if uint32(aA)<uint32(C){Z=C
r=aA
goto l
}
a:m.G0=e+16
return
j:base.Wasm_trap_unreachable()
for{}
k:if o==0{goto a
}
E=o
p=D
o:aF= *_i32(a,uint32(l0)+16)
f=aF+p<<4
aG=int32(*_u8(a,uint32(f)+8))
if aG!=0{goto p
}
w=E
q:Y=p+1
if uint32(Y)<uint32(w){E=w
p=Y
goto o
}
goto a
p:F=m.T0[l1].(func(*base.Module,int32)int32)(m,f)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if F&1==0{goto g
}
aI= *_i32(a,uint32(l0)+24)
G=1
*_i32(a,uint32(l0)+24)=aI-G
H= *_i32(a,uint32(l0)+20)
l=H-G
if l!=p&134217727{goto c
}
*_i32(a,uint32(l0)+20)=l
if l==0{c=l
goto h
}
aJ= *_i32(a,uint32(l0)+16)
t=l
u=aJ+H<<4-24
r:aK=int32(*_u8(a,uint32(u)))
if aK!=0{c=t
goto h
}
q=t-1
*_i32(a,uint32(l0)+20)=q
if q!=0{t=q
u=u-16
goto r
}
c=q
h:I= *_i32(a,uint32(l0)+32)
if uint32(I)<uint32(c){goto s
}
J=c
t: *_i32(a,uint32(l0)+32)=J
aL=int32(*_u8(a,uint32(l0)+10))
if aL==0{goto c
}
K= *(*int32)(unsafe.Add(a,_consts[76]))
if K==0{goto c
}
g= *(*int32)(unsafe.Add(a,_consts[77]))
v=12
L=K*v
N=L-v
aM=base.I32_div_u_s(N,v)
if aM&1==0{goto u
}
Q=g
v:if uint32(N)<12{goto c
}
h=Q
w:aO= *_i32(a,uint32(h))
if l0==aO{goto x
}
y:aP= *_i32(a,uint32(h+12))
if l0==aP{goto z
}
A:X=h+24
if X!=g+L{h=X
goto w
}
c:aQ= *_i32(a,uint32(l0)+48)
if aQ!=0{goto B
}
*_i32(a,uint32(f)+8)=0
g:if F&2!=0{goto a
}
aU= *_i32(a,uint32(l0)+20)
w=aU
goto q
b:return
s:J=I
goto t
u:aN= *_i32(a,uint32(g))
if l0==aN{goto C
}
D:Q=g+12
goto v
C:O= *_i32(a,uint32(g)+4)
if uint32(O)<uint32(c){goto E
}
P=c
F: *_i32(a,uint32(g)+4)=P
goto D
E:P=O
goto F
x:R=h+4
S= *_i32(a,uint32(R))
if uint32(S)<uint32(c){goto G
}
T=c
H: *_i32(a,uint32(R))=T
goto y
G:T=S
goto H
z:U=h+16
V= *_i32(a,uint32(U))
if uint32(V)<uint32(c){goto I
}
W=c
J: *_i32(a,uint32(U))=W
goto A
I:W=V
goto J
B:bi= *_i64(a,uint32(f))
aR= *_i32(a,uint32(f)+8)
*_i32(a,uint32(e)+8)=aR
*_i64(a,uint32(e))=bi
*_i32(a,uint32(f)+8)=0
aS= *_i32(a,uint32(l0)+48)
m.T0[aS].(func(*base.Module,int32))(m,e)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
goto g
m:aa=m.T0[l1].(func(*base.Module,int32)int32)(m,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
if aa&1==0{goto e
}
ab= *_i32(a,uint32(l0)+16)
aY= *_i32(a,uint32(l0)+12)
aZ= *_i32(a,uint32(b)+16)
ac= *_i32(a,uint32(ab+(aY|aZ)<<2))
if x!=ac{goto K
}
y=0
L:i= *_i32(a,uint32(b)+24)
if i!=0{goto M
}
N:ai= *_i32(a,uint32(b)+12)
if y!=0{goto O
}
a2= *_i32(a,uint32(l0)+16)
a3= *_i32(a,uint32(l0)+12)
a4= *_i32(a,uint32(b)+16)
*_i32(a,uint32(a2+(a3|a4)<<2))=ai
P:a5= *_i32(a,uint32(l0)+24)
aj=1
*_i32(a,uint32(l0)+24)=a5-aj
ak= *_i32(a,uint32(l0)+20)
n=ak-aj
if n!=r&134217727{goto d
}
*_i32(a,uint32(l0)+20)=n
if n==0{d=n
goto i
}
a6= *_i32(a,uint32(l0)+16)
z=n
A=a6+ak<<5-56
Q:a7=int32(*_u8(a,uint32(A)))
if a7!=0{d=z
goto i
}
s=z-1
*_i32(a,uint32(l0)+20)=s
if s!=0{z=s
A=A-32
goto Q
}
d=s
i:al= *_i32(a,uint32(l0)+32)
if uint32(al)<uint32(d){goto R
}
am=d
S: *_i32(a,uint32(l0)+32)=am
a8=int32(*_u8(a,uint32(l0)+10))
if a8==0{goto d
}
an= *(*int32)(unsafe.Add(a,_consts[76]))
if an==0{goto d
}
j= *(*int32)(unsafe.Add(a,_consts[77]))
B=12
ao=an*B
ap=ao-B
a9=base.I32_div_u_s(ap,B)
if a9&1==0{goto T
}
as=j
U:if uint32(ap)<12{goto d
}
k=as
V:bb= *_i32(a,uint32(k))
if l0==bb{goto W
}
X:bc= *_i32(a,uint32(k+12))
if l0==bc{goto Y
}
Z:az=k+24
if az!=j+ao{k=az
goto V
}
d:bd= *_i32(a,uint32(l0)+48)
if bd!=0{goto aa
}
*_i32(a,uint32(b)+8)=0
e:if aa&2!=0{goto a
}
bh= *_i32(a,uint32(l0)+20)
C=bh
goto n
K:ad=ac
ab:ae=ad+ab
af= *_i32(a,uint32(ae)+12)
if af!=x{ad=af
goto ab
}
y=ae
goto L
M:ag= *_i32(a,uint32(i)+4)
if ag&64!=0{goto f
}
a0= *_i32(a,uint32(i))
ah=a0-1
*_i32(a,uint32(i))=ah
if ah!=0{goto f
}
if ag&128!=0{goto ac
}
Fn11415(m,i)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
f: *_i32(a,uint32(b)+24)=0
goto N
ac:Fn38023(m,i)
a=m.M
goto f
O: *_i32(a,uint32(y)+12)=ai
goto P
R:am=al
goto S
T:ba= *_i32(a,uint32(j))
if l0==ba{goto ad
}
ae:as=j+12
goto U
ad:aq= *_i32(a,uint32(j)+4)
if uint32(aq)<uint32(d){goto af
}
ar=d
ag: *_i32(a,uint32(j)+4)=ar
goto ae
af:ar=aq
goto ag
W:at=k+4
au= *_i32(a,uint32(at))
if uint32(au)<uint32(d){goto ah
}
av=d
ai: *_i32(a,uint32(at))=av
goto X
ah:av=au
goto ai
Y:aw=k+16
ax= *_i32(a,uint32(aw))
if uint32(ax)<uint32(d){goto aj
}
ay=d
ak: *_i32(a,uint32(aw))=ay
goto Z
aj:ay=ax
goto ak
aa:bj= *_i64(a,uint32(b))
be= *_i32(a,uint32(b)+8)
*_i32(a,uint32(e)+8)=be
*_i64(a,uint32(e))=bj
*_i32(a,uint32(b)+8)=0
bf= *_i32(a,uint32(l0)+48)
m.T0[bf].(func(*base.Module,int32))(m,e)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
goto e
goto e
}
func Fn13319(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var D,aB,aC,aD,e,o,aE,E,p,aF,f,aG,F,aH,aI,G int32
var H,l,aJ,t,u,aK,q,c,I,J,aL,K,g,v,L,N int32
var aM,aN,O,P,Q,h,aO,R,S,T,aP,U,V,W,X,aQ int32
var aR,aS,aT,aU,w,Y,Z,r,x,aV,b,aW,aa,aX,ab,aY int32
var aZ,ac,ad,ae,af,y,i,ag,a0,ah,a1,ai,a2,a3,a4,a5 int32
var aj,ak,n,a6,z,A,a7,s,d,al,am,a8,an,j,B,ao int32
var ap,a9,ba,aq,ar,as,k,bb,at,au,av,bc,aw,ax,ay,az int32
var bd,be,bf,bg,bh,C,aA int32
var bi,bj int64
D=0
aB=m.G0
aC=m.G4
if aB-aC<65536{goto j
}
aD=m.G0
e=aD-16
m.G0=e
o= *_i32(a,uint32(l0)+20)
aE=int32(*_u8(a,uint32(l0)+8))
if aE&4!=0{goto k
}
if o==0{goto a
}
Z=o
r=D
l:x=r<<5
aV= *_i32(a,uint32(l0)+16)
b=x+aV
aW=int32(*_u8(a,uint32(b)+8))
if aW!=0{goto m
}
C=Z
n:aA=r+1
if uint32(aA)<uint32(C){Z=C
r=aA
goto l
}
a:m.G0=e+16
return
j:base.Wasm_trap_unreachable()
for{}
k:if o==0{goto a
}
E=o
p=D
o:aF= *_i32(a,uint32(l0)+16)
f=aF+p<<4
aG=int32(*_u8(a,uint32(f)+8))
if aG!=0{goto p
}
w=E
q:Y=p+1
if uint32(Y)<uint32(w){E=w
p=Y
goto o
}
goto a
p:F=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,f,l2)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if F&1==0{goto g
}
aI= *_i32(a,uint32(l0)+24)
G=1
*_i32(a,uint32(l0)+24)=aI-G
H= *_i32(a,uint32(l0)+20)
l=H-G
if l!=p&134217727{goto c
}
*_i32(a,uint32(l0)+20)=l
if l==0{c=l
goto h
}
aJ= *_i32(a,uint32(l0)+16)
t=l
u=aJ+H<<4-24
r:aK=int32(*_u8(a,uint32(u)))
if aK!=0{c=t
goto h
}
q=t-1
*_i32(a,uint32(l0)+20)=q
if q!=0{t=q
u=u-16
goto r
}
c=q
h:I= *_i32(a,uint32(l0)+32)
if uint32(I)<uint32(c){goto s
}
J=c
t: *_i32(a,uint32(l0)+32)=J
aL=int32(*_u8(a,uint32(l0)+10))
if aL==0{goto c
}
K= *(*int32)(unsafe.Add(a,_consts[76]))
if K==0{goto c
}
g= *(*int32)(unsafe.Add(a,_consts[77]))
v=12
L=K*v
N=L-v
aM=base.I32_div_u_s(N,v)
if aM&1==0{goto u
}
Q=g
v:if uint32(N)<12{goto c
}
h=Q
w:aO= *_i32(a,uint32(h))
if l0==aO{goto x
}
y:aP= *_i32(a,uint32(h+12))
if l0==aP{goto z
}
A:X=h+24
if X!=g+L{h=X
goto w
}
c:aQ= *_i32(a,uint32(l0)+48)
if aQ!=0{goto B
}
*_i32(a,uint32(f)+8)=0
g:if F&2!=0{goto a
}
aU= *_i32(a,uint32(l0)+20)
w=aU
goto q
b:return
s:J=I
goto t
u:aN= *_i32(a,uint32(g))
if l0==aN{goto C
}
D:Q=g+12
goto v
C:O= *_i32(a,uint32(g)+4)
if uint32(O)<uint32(c){goto E
}
P=c
F: *_i32(a,uint32(g)+4)=P
goto D
E:P=O
goto F
x:R=h+4
S= *_i32(a,uint32(R))
if uint32(S)<uint32(c){goto G
}
T=c
H: *_i32(a,uint32(R))=T
goto y
G:T=S
goto H
z:U=h+16
V= *_i32(a,uint32(U))
if uint32(V)<uint32(c){goto I
}
W=c
J: *_i32(a,uint32(U))=W
goto A
I:W=V
goto J
B:bi= *_i64(a,uint32(f))
aR= *_i32(a,uint32(f)+8)
*_i32(a,uint32(e)+8)=aR
*_i64(a,uint32(e))=bi
*_i32(a,uint32(f)+8)=0
aS= *_i32(a,uint32(l0)+48)
m.T0[aS].(func(*base.Module,int32))(m,e)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
goto g
m:aa=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,b,l2)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
if aa&1==0{goto e
}
ab= *_i32(a,uint32(l0)+16)
aY= *_i32(a,uint32(l0)+12)
aZ= *_i32(a,uint32(b)+16)
ac= *_i32(a,uint32(ab+(aY|aZ)<<2))
if x!=ac{goto K
}
y=0
L:i= *_i32(a,uint32(b)+24)
if i!=0{goto M
}
N:ai= *_i32(a,uint32(b)+12)
if y!=0{goto O
}
a2= *_i32(a,uint32(l0)+16)
a3= *_i32(a,uint32(l0)+12)
a4= *_i32(a,uint32(b)+16)
*_i32(a,uint32(a2+(a3|a4)<<2))=ai
P:a5= *_i32(a,uint32(l0)+24)
aj=1
*_i32(a,uint32(l0)+24)=a5-aj
ak= *_i32(a,uint32(l0)+20)
n=ak-aj
if n!=r&134217727{goto d
}
*_i32(a,uint32(l0)+20)=n
if n==0{d=n
goto i
}
a6= *_i32(a,uint32(l0)+16)
z=n
A=a6+ak<<5-56
Q:a7=int32(*_u8(a,uint32(A)))
if a7!=0{d=z
goto i
}
s=z-1
*_i32(a,uint32(l0)+20)=s
if s!=0{z=s
A=A-32
goto Q
}
d=s
i:al= *_i32(a,uint32(l0)+32)
if uint32(al)<uint32(d){goto R
}
am=d
S: *_i32(a,uint32(l0)+32)=am
a8=int32(*_u8(a,uint32(l0)+10))
if a8==0{goto d
}
an= *(*int32)(unsafe.Add(a,_consts[76]))
if an==0{goto d
}
j= *(*int32)(unsafe.Add(a,_consts[77]))
B=12
ao=an*B
ap=ao-B
a9=base.I32_div_u_s(ap,B)
if a9&1==0{goto T
}
as=j
U:if uint32(ap)<12{goto d
}
k=as
V:bb= *_i32(a,uint32(k))
if l0==bb{goto W
}
X:bc= *_i32(a,uint32(k+12))
if l0==bc{goto Y
}
Z:az=k+24
if az!=j+ao{k=az
goto V
}
d:bd= *_i32(a,uint32(l0)+48)
if bd!=0{goto aa
}
*_i32(a,uint32(b)+8)=0
e:if aa&2!=0{goto a
}
bh= *_i32(a,uint32(l0)+20)
C=bh
goto n
K:ad=ac
ab:ae=ad+ab
af= *_i32(a,uint32(ae)+12)
if af!=x{ad=af
goto ab
}
y=ae
goto L
M:ag= *_i32(a,uint32(i)+4)
if ag&64!=0{goto f
}
a0= *_i32(a,uint32(i))
ah=a0-1
*_i32(a,uint32(i))=ah
if ah!=0{goto f
}
if ag&128!=0{goto ac
}
Fn11415(m,i)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
f: *_i32(a,uint32(b)+24)=0
goto N
ac:Fn38023(m,i)
a=m.M
goto f
O: *_i32(a,uint32(y)+12)=ai
goto P
R:am=al
goto S
T:ba= *_i32(a,uint32(j))
if l0==ba{goto ad
}
ae:as=j+12
goto U
ad:aq= *_i32(a,uint32(j)+4)
if uint32(aq)<uint32(d){goto af
}
ar=d
ag: *_i32(a,uint32(j)+4)=ar
goto ae
af:ar=aq
goto ag
W:at=k+4
au= *_i32(a,uint32(at))
if uint32(au)<uint32(d){goto ah
}
av=d
ai: *_i32(a,uint32(at))=av
goto X
ah:av=au
goto ai
Y:aw=k+16
ax= *_i32(a,uint32(aw))
if uint32(ax)<uint32(d){goto aj
}
ay=d
ak: *_i32(a,uint32(aw))=ay
goto Z
aj:ay=ax
goto ak
aa:bj= *_i64(a,uint32(b))
be= *_i32(a,uint32(b)+8)
*_i32(a,uint32(e)+8)=be
*_i64(a,uint32(e))=bj
*_i32(a,uint32(b)+8)=0
bf= *_i32(a,uint32(l0)+48)
m.T0[bf].(func(*base.Module,int32))(m,e)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
goto e
goto e
}
func Fn14080(m*base.Module,l0 int32){a:=m.M
var k,b,d,l,n,o,f,p,g,h,i int32
var e,c,q,j,r,s,t int64
k=m.G0
b=k-32
m.G0=b
*_i32(a,uint32(b)+28)=0
e=0
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
b:d=m.Gophper.Proc_wait(m,int32(-1),int32(3),b+28,b)
a=m.M
if d== -27{goto c
}
if d<=0{goto a
}
c=0
*_i64(a,uint32(l0)+16)=c
*_i64(a,uint32(l0))=17
*_i64(a,uint32(l0)+24)=c
*_i64(a,uint32(l0)+32)=c
*_i64(a,uint32(l0)+40)=c
*_i32(a,uint32(l0)+12)=d
o= *_i32(a,uint32(b)+28)
if o&127!=0{goto d
}
f=1
e: *_i32(a,uint32(l0)+8)=f
p=Fn14085(m)
a=m.M
*_i32(a,uint32(l0)+16)=p
q= *_i64(a,uint32(b))
j=10000
r=base.I64_div_s(q,j)
*_u32(a,uint32(l0)+24)=uint32(r)
s= *_i64(a,uint32(b)+8)
t=base.I64_div_s(s,j)
*_u32(a,uint32(l0)+28)=uint32(t)
g= *_i32(a,uint32(b)+28)
h=g&127
if h!=0{goto f
}
i=int32(uint32(g)>>8)&255
g: *_i32(a,uint32(l0)+20)=i
a:m.G0=b+32
return
c:l=Fn14117(m)
a=m.M
n=m.ExcPending
if n!=0{goto h
}
if l!=0{goto b
}
goto a
h:return
d:f=2
goto e
f:i=h
goto g
}
func Fn14117(m*base.Module)int32{a:=m.M
var b,d int64
var e,f,g,h,c int32
_=e
b=m.Gophper.Sig_take(m)
a=m.M
if b==0{goto a
}
e=28151192
d= *(*int64)(unsafe.Add(a,_consts[78]))
*(*int64)(unsafe.Add(a,_consts[78]))=d|b
f=0
*(*uint8)(unsafe.Add(a,_consts[79]))=uint8(f)
Fn14118(m)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
h=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
c=h^1
c:return c&1
a:c=0
goto c
b:return 0
}
func Fn14118(m*base.Module){a:=m.M
var U,V,W,b,i,c,d,G,H,s,X,l,I,J,Y,Z int32
var aa,ab,ac,t,ad,ae,af,u,ag,ah,ai,aj int32
var ak,n,o,v,A,B,p,K,L,N,O,P,Q,q,R,e int64
var w,x,f,j,C,D,al,S,g,y,z,h,k,E,F,am int64
var r,T int64
U=m.G0
V=m.G4
if U-V<65536{goto g
}
W=m.G0
b=W-48
m.G0=b
ak= *(*int64)(unsafe.Add(a,_consts[78]))
i=b+4
n=ak
o=1
h:v=int64(1)<<(uint(o)%64)
if n&v==0{r=n
goto a
}
A= *(*int64)(unsafe.Add(a,_consts[80]))
if A&v!=0{r=n
goto a
}
B=n&(v^ -1)
*(*int64)(unsafe.Add(a,_consts[78]))=B
c=base.I32_wrap_i64(o)
d=c*136
G= *_i32(a,uint32(d)+uint32(_consts[81]))
switch G{case 0:goto i
case 1:r=B
goto a
default:}
s= *_i32(a,uint32(d)+uint32(_consts[82]))
if s&268435456==0{goto j
}
k:p=1
K=0
l=9
l:I=int32(*_u8(a,uint32(d+28142484+int32(uint32(l-8)>>3))))
J=1
if int32(uint32(I)>>(uint((l-J)&7)%32))&J!=0{goto m
}
L=0
n:N=L|K
if base.B2i32(p==63)==0{goto o
}
if s&1073741824!=0{goto p
}
P=v
q:Q=A|P|N
*(*int64)(unsafe.Add(a,_consts[80]))=Q
if s&4!=0{goto r
}
if s<0{goto s
}
t:m.T0[G].(func(*base.Module,int32))(m,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
u: *(*int64)(unsafe.Add(a,_consts[80]))=A
Fn14118(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
am= *(*int64)(unsafe.Add(a,_consts[78]))
r=am
a:T=o+1
if T!=64{n=r
o=T
goto h
}
m.G0=b+48
return
g:base.Wasm_trap_unreachable()
for{}
i:if int32(1)<<(uint(c)%32)&277217280!=0{goto v
}
H=0
w:if H!=0{r=B
goto a
}
m.Gophper.Sig_die(m,c)
a=m.M
Fn37753(m,c|128)
a=m.M
base.Wasm_trap_unreachable()
for{}
v:H=base.B2i32(uint32(c)<=28)
goto w
j:X=1
*(*uint8)(unsafe.Add(a,_consts[79]))=uint8(X)
goto k
m:L=int64(1)<<(uint(p)%64)
goto n
o:if int32(uint32(I)>>(uint(l&7)%32))&1!=0{goto x
}
O=0
y:p=p+2
K=O|N
l=l+2
goto l
x:O=int64(2)<<(uint(p)%64)
goto y
p:P=0
goto q
r: *_i32(a,uint32(i)+40)=0
q=0
*_i64(a,uint32(i)+32)=q
*_i64(a,uint32(i)+24)=q
*_i64(a,uint32(i)+16)=q
*_i64(a,uint32(i)+8)=q
*_i64(a,uint32(i))=q
*_i32(a,uint32(b))=c
Y=Fn14000(m)
a=m.M
*_i32(a,uint32(b)+12)=Y
Z=Fn14085(m)
a=m.M
*_i32(a,uint32(b)+16)=Z
if o==17{goto z
}
A:ab= *_i32(a,uint32(d)+uint32(_consts[81]))
ac= *_i32(a,uint32(d)+uint32(_consts[82]))
if ac<0{goto B
}
C:m.T0[ab].(func(*base.Module,int32,int32,int32))(m,c,b,0)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
goto u
z:Fn14080(m,b)
a=m.M
aa=m.ExcPending
if aa==0{goto A
}
b:return
B: *_i32(a,uint32(d)+uint32(_consts[81]))=0
R=0
e=1
w=R
t=28142752
x=R
D:ad= *_i32(a,uint32(t-136))
switch ad{case 0:f=w
j=x
goto c
case 1:goto E
default:}
f=w
j=int64(1)<<(uint(e)%64)|x
c:if e!=63{goto F
}
al= *(*int64)(unsafe.Add(a,_consts[80]))
m.Gophper.Sig_watch(m,al&(f^-1)|j,f)
a=m.M
goto C
E:f=w|int64(1)<<(uint(e)%64)
j=x
goto c
F:ae= *_i32(a,uint32(t))
switch ae{case 0:C=f
D=j
goto d
case 1:goto G
default:}
C=f
D=int64(2)<<(uint(e)%64)|j
d:e=e+2
w=C
t=t+272
x=D
goto D
G:C=f|int64(2)<<(uint(e)%64)
D=j
goto d
s: *_i32(a,uint32(d)+uint32(_consts[81]))=0
S=0
g=1
y=S
u=28142752
z=S
H:ag= *_i32(a,uint32(u-136))
switch ag{case 0:h=y
k=z
goto e
case 1:goto I
default:}
h=y
k=int64(1)<<(uint(g)%64)|z
e:if g!=63{goto J
}
m.Gophper.Sig_watch(m,Q&(h^-1)|k,h)
a=m.M
goto t
I:h=y|int64(1)<<(uint(g)%64)
k=z
goto e
J:ah= *_i32(a,uint32(u))
switch ah{case 0:E=h
F=k
goto f
case 1:goto K
default:}
E=h
F=int64(2)<<(uint(g)%64)|k
f:g=g+2
y=E
u=u+272
z=F
goto H
K:E=h|int64(2)<<(uint(g)%64)
F=k
goto f
}
func Fn14623(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var az,b,c,aA,O,aB,aC,aD,aE,P,Q,p,R,q,aF,aG int32
var S,d,T,r,s,U,aH,t,V,W,u,g,v,k,w,aI int32
var aJ,aK,X,aL,Y,aM,aN,aO,Z,aa,x,ab,y,aP,aQ,ac int32
var e,ad,z,A,ae,aR,B,af,ag,C,h,D,l,E,aS,aT int32
var aU,ah,aV,ai,aW,aj,aX,aY,aZ,ak,al,F,am,G,a0,a1 int32
var an,f,ao,H,I,ap,a2,J,aq,ar,K,i,L,n,N,a3 int32
var a4,a5,as,a6,at,a7,a8,a9,ba,au,av,aw,ax,bb,bc,bd int32
var j,be,bf,bg,ay int32
var o int64
az=m.G0
b=az-144
m.G0=b
o=0
*_i64(a,uint32(b)+88)=o
*_i64(a,uint32(b)+80)=o
*_i64(a,uint32(b)+72)=o
*_i64(a,uint32(b)+64)=o
c= *_i32(a,uint32(l5))
aA= *_i32(a,uint32(l5)+4)
if aA!=0{goto d
}
O=509
e:aB=Fn14774(m,O)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
switch l3-571{case 0:goto f
case 1,2,3,4,5,6,7,8,9,10,11,12,13:goto c
case 14:goto g
case 15:goto h
case 16:goto i
case 17:goto j
default:}
if l3!=655{goto c
}
aY=base.I32_rem_s(c,int32(10))
aZ=aY+48
*_u8(a,uint32(b)+96)=uint8(aZ)
ak=0
if 19<=uint32(c+9){goto k
}
f=ak
l:ao=(f+1)&3
if ao!=0{goto m
}
K=f
n:if 3<=uint32(f){goto o
}
p:a7=0
*_u8(a,uint32(b- -64+f)+1)=uint8(a7)
j=1
b:be= *_i32(a,uint32(l0)+uint32(_consts[83]))
*_i32(a,uint32(l0)+uint32(_consts[83]))=j|be
c: *_i32(a,uint32(b))=aB
*_i32(a,uint32(b)+4)=b- -64
bf=Fn14781(m,l0,l3,l4,b)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
ay=bf
q:m.G0=b+144
return ay
d:O=503
goto e
a:return 0
i: *_i32(a,uint32(b)+16)=c
Fn14450(m,b- -64,32,9176459,b+16)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
j=4
goto b
f:a8= *_i32(a,uint32(l0)+uint32(_consts[83]))
*_i32(a,uint32(l0)+uint32(_consts[83]))=a8|16
a9= *_i32(a,uint32(l0)+uint32(_consts[84]))
ba= *_i32(a,uint32(a9)+296)
au=Fn14472(m,ba)
a=m.M
if au!=0{goto r
}
av=8707918
s:aw=Fn14472(m,c)
a=m.M
if aw!=0{goto t
}
ax=8707918
u: *_i32(a,uint32(b)+52)=ax
*_i32(a,uint32(b)+48)=av
bb=Fn14781(m,l0,571,l4,b+48)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
ay=bb
goto q
j: *_i32(a,uint32(b)+32)=c
aj=32
Fn14450(m,b- -64,aj,9176459,b+aj)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
j=8
goto b
h:aN=base.I32_rem_s(c,int32(10))
aO=aN+48
*_u8(a,uint32(b)+96)=uint8(aO)
Z=0
if 19<=uint32(c+9){goto v
}
e=Z
w:ad=(e+1)&3
if ad!=0{goto x
}
C=e
y:if 3<=uint32(e){goto z
}
A:aW=0
*_u8(a,uint32(b- -64+e)+1)=uint8(aW)
j=2
goto b
g:aD=base.I32_rem_s(c,int32(10))
aE=aD+48
*_u8(a,uint32(b)+96)=uint8(aE)
P=0
if 19<=uint32(c+9){goto B
}
d=P
C:T=(d+1)&3
if T!=0{goto D
}
u=d
E:if 3<=uint32(d){goto F
}
G:aM=0
*_u8(a,uint32(b- -64+d)+1)=uint8(aM)
j=64
goto b
B:Q=c
p=P
H:R=10
q=base.I32_div_s(Q,R)
aF=base.I32_rem_s(q,R)
aG=aF+48
*_u8(a,uint32(p+(b+96|1)))=uint8(aG)
S=p+1
if 19<=uint32(q+9){Q=q
p=S
goto H
}
d=S
goto C
D:r=d
s=b- -64
U=T
I:aH=int32(*_u8(a,uint32(b+96+r)))
*_u8(a,uint32(s))=uint8(aH)
t=1
V=r-t
W=U-t
if W!=0{r=V
s=s+t
U=W
goto I
}
u=V
goto E
F:g=b- -64+(d-u)
v=u+4
J:k=b+96+v
w=4
aI=int32(*_u8(a,uint32(k-w)))
*_u8(a,uint32(g))=uint8(aI)
aJ=int32(*_u8(a,uint32(k-5)))
*_u8(a,uint32(g+1))=uint8(aJ)
aK=int32(*_u8(a,uint32(k-6)))
*_u8(a,uint32(g+2))=uint8(aK)
X=3
aL=int32(*_u8(a,uint32(k-7)))
*_u8(a,uint32(g+X))=uint8(aL)
Y=v-w
if X<Y{g=g+w
v=Y
goto J
}
goto G
v:aa=c
x=Z
K:ab=10
y=base.I32_div_s(aa,ab)
aP=base.I32_rem_s(y,ab)
aQ=aP+48
*_u8(a,uint32(x+(b+96|1)))=uint8(aQ)
ac=x+1
if 19<=uint32(y+9){aa=y
x=ac
goto K
}
e=ac
goto w
x:z=e
A=b- -64
ae=ad
L:aR=int32(*_u8(a,uint32(b+96+z)))
*_u8(a,uint32(A))=uint8(aR)
B=1
af=z-B
ag=ae-B
if ag!=0{z=af
A=A+B
ae=ag
goto L
}
C=af
goto y
z:h=b- -64+(e-C)
D=C+4
M:l=b+96+D
E=4
aS=int32(*_u8(a,uint32(l-E)))
*_u8(a,uint32(h))=uint8(aS)
aT=int32(*_u8(a,uint32(l-5)))
*_u8(a,uint32(h+1))=uint8(aT)
aU=int32(*_u8(a,uint32(l-6)))
*_u8(a,uint32(h+2))=uint8(aU)
ah=3
aV=int32(*_u8(a,uint32(l-7)))
*_u8(a,uint32(h+ah))=uint8(aV)
ai=D-E
if ah<ai{h=h+E
D=ai
goto M
}
goto A
k:al=c
F=ak
N:am=10
G=base.I32_div_s(al,am)
a0=base.I32_rem_s(G,am)
a1=a0+48
*_u8(a,uint32(F+(b+96|1)))=uint8(a1)
an=F+1
if 19<=uint32(G+9){al=G
F=an
goto N
}
f=an
goto l
m:H=f
I=b- -64
ap=ao
O:a2=int32(*_u8(a,uint32(b+96+H)))
*_u8(a,uint32(I))=uint8(a2)
J=1
aq=H-J
ar=ap-J
if ar!=0{H=aq
I=I+J
ap=ar
goto O
}
K=aq
goto n
o:i=b- -64+(f-K)
L=K+4
P:n=b+96+L
N=4
a3=int32(*_u8(a,uint32(n-N)))
*_u8(a,uint32(i))=uint8(a3)
a4=int32(*_u8(a,uint32(n-5)))
*_u8(a,uint32(i+1))=uint8(a4)
a5=int32(*_u8(a,uint32(n-6)))
*_u8(a,uint32(i+2))=uint8(a5)
as=3
a6=int32(*_u8(a,uint32(n-7)))
*_u8(a,uint32(i+as))=uint8(a6)
at=L-N
if as<at{i=i+N
L=at
goto P
}
goto p
r:av=au
goto s
t:ax=aw
goto u
}
func Fn14739(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var y,e,V,h,W,X,z,Y,Z,o,aa,c,ab,ac,A,ad int32
var p,ae,af,q,ag,ah,ai,aj,B,ak,r,al,s,C,am,an int32
var k,ao,ap,D,E,aq,ar,as,at,F,G,j,f,b,H,au int32
var av,aw,ax,ay,az,aA,aB,I,aC,J,aD,aE,aF,aG,aH,l int32
var aI,aJ,t,aK,K,L,N,aL,aM,g,i,aN,O,aO,aP,aQ int32
var aR,aS,aT,aU,aV,P,aW,aX,aY,aZ,a0,a1,a2,a3,d,a4 int32
var a5,Q,a6,u,a7,a8,v,a9,ba,bb,bc,R,bd,w,be,x int32
var S,bf,bg,n,bh,bi,T,U int32
var bj,bk,bl,bm int64
_=az
y=0
*_i32(a,uint32(l2))=y
*_i32(a,uint32(l3))=y
e= *_i32(a,uint32(l0)+68)
f:V= *_i32(a,uint32(l0)+uint32(_consts[84]))
h=Fn14467(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
switch h+1{case 0:goto m
default:case 35,40:P=650
goto g
case 48:goto n
case 61:goto o
case 62:goto p
case 63:goto h
}
if uint32(h)<=127{goto q
}
r:F=e+92
G= *_i32(a,uint32(e)+92)
if 2<=uint32(h-61){j=G
f=F
goto i
}
K=G
L=F
N=h
s:aL= *_i32(a,uint32(l0)+uint32(_consts[84]))
Fn14469(m,N,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
g=K
i=L
b:aN= *_i32(a,uint32(i))
O=aN-g
if O<=0{goto t
}
aO= *_i32(a,uint32(l0)+uint32(_consts[85]))
aP= *_i32(a,uint32(e)+84)
aQ=Fn14439(m,aO,aP+g,O)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(i))=g
return aQ
u:d= *_i32(a,uint32(l0)+68)
a4= *_i32(a,uint32(d)+92)
*_i32(a,uint32(d)+48)=a4
a5= *_i32(a,uint32(l0)+uint32(_consts[84]))
Q=Fn14467(m,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if Q== -1{goto c
}
u=Q
v:Fn14717(m,d,u)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if u!=63{goto j
}
a8= *_i32(a,uint32(l0)+uint32(_consts[84]))
v=Fn14467(m,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if v== -1{goto c
}
Fn14717(m,d,v)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if v!=62{goto j
}
bb= *_i32(a,uint32(d)+92)
*_i32(a,uint32(d)+92)=bb-2
c:w= *_i32(a,uint32(d)+92)
*_i32(a,uint32(d)+52)=w
be= *_i32(a,uint32(d)+48)
if uint32(be)<uint32(w){goto w
}
T=0
U=w
x: *_i32(a,uint32(l3))=T
*_i32(a,uint32(d)+48)=U
return 0
y:aY= *_i32(a,uint32(l0)+uint32(_consts[84]))
Fn14469(m,o,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(l0)+uint32(_consts[84]))
Fn14469(m,60,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(e)+60)
Fn14611(m,l0,a2,0,649)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
return 0
g:aW= *_i32(a,uint32(e)+60)
Fn14611(m,l0,aW,0,P)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto f
p:P=648
goto g
m:aS= *_i32(a,uint32(e)+60)
Fn14611(m,l0,aS,0,643)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l0)+uint32(_consts[84]))
Fn14469(m,-1,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
return 0
i:b=h
H=h
z:if base.B2i32(b!=60)&base.B2i32(b!= -1)==0{goto A
}
if H!=45{goto B
}
switch b-34{case 0,5:goto C
default:}
B:az=base.B2i32(127<uint32(b))
if 127<uint32(b){goto k
}
aA=int32(*_u8(a,uint32(b<<2)+uint32(_consts[86])))
if aA&8!=0{g=j
i=f
goto b
}
if b!=47{goto k
}
aB= *_i32(a,uint32(l0)+uint32(_consts[84]))
I=Fn14467(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
J= *_i32(a,uint32(l0)+uint32(_consts[84]))
if I==62{goto D
}
Fn14469(m,I,J)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
k:aF= *_i32(a,uint32(l0)+408)
if aF==2{l=b
goto d
}
if 127<uint32(b){l=b
goto d
}
aG= *_i32(a,uint32(l0)+484)
if aG!=0{l=b
goto d
}
aH= *_i32(a,uint32(b<<2)+uint32(_consts[86]))
l=b+int32(uint32(aH)>>1)&32
d:Fn14717(m,e,l)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l0)+uint32(_consts[84]))
t=Fn14467(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if 2<=uint32(t-61){b=t
H=l
goto z
}
K=j
L=f
N=t
goto s
E:aq= *_i32(a,uint32(l0)+uint32(_consts[84]))
Fn14469(m,z,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(e)+92)
j=as
f=e+92
goto i
o:Z= *_i32(a,uint32(l0)+uint32(_consts[84]))
o=Fn14467(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if o==63{goto u
}
if o!=37{goto y
}
c= *_i32(a,uint32(l0)+68)
ab= *_i32(a,uint32(c)+92)
*_i32(a,uint32(c)+48)=ab
ac= *_i32(a,uint32(l0)+uint32(_consts[84]))
A=Fn14467(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if A== -1{goto e
}
p=A
F:Fn14717(m,c,p)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if p!=37{goto l
}
af= *_i32(a,uint32(l0)+uint32(_consts[84]))
q=Fn14467(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if q== -1{goto e
}
Fn14717(m,c,q)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if q!=62{goto l
}
ai= *_i32(a,uint32(c)+92)
*_i32(a,uint32(c)+92)=ai-2
e:r= *_i32(a,uint32(c)+92)
*_i32(a,uint32(c)+52)=r
al= *_i32(a,uint32(c)+48)
if uint32(al)<uint32(r){goto G
}
D=0
E=r
H: *_i32(a,uint32(l2))=D
*_i32(a,uint32(c)+48)=E
return 0
h:return 0
n:X= *_i32(a,uint32(l0)+uint32(_consts[84]))
z=Fn14467(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if z!=62{goto E
}
*_i32(a,uint32(l1))=1
goto h
a:return 0
l:aj= *_i32(a,uint32(l0)+uint32(_consts[84]))
B=Fn14467(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if B!= -1{p=B
goto F
}
goto e
G:s= *_i32(a,uint32(l0)+68)
C= *_i32(a,uint32(s)+124)
am= *_i32(a,uint32(C))
an= *_i32(a,uint32(am))
k=m.T0[an].(func(*base.Module,int32,int32)int32)(m,C,68)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
base.MemoryFill(m,k,int32(0),int32(68))
*_i32(a,uint32(k)+44)=10
bj= *_i64(a,uint32(s))
*_i64(a,uint32(k)+48)=bj
bk= *_i64(a,uint32(s)+48)
*_i64(a,uint32(k)+36)=bk
ap= *_i32(a,uint32(c)+52)
D=k
E=ap
goto H
q:at=int32(*_u8(a,uint32(h<<2)+uint32(_consts[86])))
if at&8!=0{goto f
}
goto r
A:au= *_i32(a,uint32(l0)+uint32(_consts[84]))
Fn14469(m,b,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
g=j
i=f
goto b
C:aw= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aw-1
ax= *_i32(a,uint32(l0)+uint32(_consts[84]))
Fn14469(m,b,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
g=j
i=f
goto b
D:Fn14469(m,62,J)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
g=j
i=f
goto b
t: *_i32(a,uint32(i))=g
return 0
j:bc= *_i32(a,uint32(l0)+uint32(_consts[84]))
R=Fn14467(m,bc)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if R!= -1{u=R
goto v
}
goto c
w:x= *_i32(a,uint32(l0)+68)
S= *_i32(a,uint32(x)+124)
bf= *_i32(a,uint32(S))
bg= *_i32(a,uint32(bf))
n=m.T0[bg].(func(*base.Module,int32,int32)int32)(m,S,68)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
base.MemoryFill(m,n,int32(0),int32(68))
*_i32(a,uint32(n)+44)=12
bl= *_i64(a,uint32(x))
*_i64(a,uint32(n)+48)=bl
bm= *_i64(a,uint32(x)+48)
*_i64(a,uint32(n)+36)=bm
bi= *_i32(a,uint32(d)+52)
T=n
U=bi
goto x
}
func Fn14984(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var X,d,l,e,c,C,n,o,p,q,D,E,Y,Z,r,aa int32
var F,G,ab,H,s,ac,t,ad,ae,I,u,v,J,K,af,ag int32
var ah,ai,aj,i,ak,al,am,w,j,L,an,ao,ap,N,aq,f int32
var ar,as,at,O,au,av,aw,ax,ay,az,x,P,aA,aB,aP,aQ int32
var aC,aD,Q,aE,y,g,z,R,aF,aG,A,aH,k,aI,S,aJ int32
var T,U,h,aK,V,B,aL,W,aR,aM,aS,aN,aT,aU,aO int32
var b int64
X=0
d=l0+8
l=1
e=l<<(uint(l5)%32)
c=e-l
if l2== -1{goto c
}
C=int32(65536)<<(uint(l5-1)%32)>>16
if l2==0{goto d
}
n=l6
o=c
p=l1
q=X
D=l
e:E=int32(*_u16(a,uint32(p)))
if E==65535{goto f
}
if base.I32_extend16_s(E)<C{goto g
}
Z=0
h:r=o
aa=E
F=Z
i: *_u16(a,uint32(n))=uint16(aa)
G=int32(*_u16(a,uint32(p+2)))
if G!=65535{goto j
}
H=1
*_i32(a,uint32(d+r<<3)+4)=q+H
s=r-H
ac=H
t=F
k:ad=2
*_u16(a,uint32(n+ad))=uint16(ac)
ae=4
I=q+ad
if(l2+1)&-2!=I{n=n+ae
o=s
p=p+ae
q=I
D=t
goto e
}
if l2&1!=0{i=s
ak=t
goto l
}
u=s
v=I
J=t
m:K=int32(*_u16(a,uint32(l1+v<<1)))
if K!=65535{goto n
}
*_i32(a,uint32(d+u<<3)+4)=v
ag=1
ah=ag
ai=u-ag
aj=J
o: *_u16(a,uint32(l6+v<<1))=uint16(ah)
i=ai
ak=aj
l: *_i32(a,uint32(l0)+4)=l5
*_i32(a,uint32(l0))=ak
if i!=c{goto p
}
al=l6+106
am=0
w=am
j=am
b=0
q: *_i64(a,uint32(j+al))=b
L=int32(*_i16(a,uint32(l1+w<<1)))
if L<9{goto a
}
an=L-9
ao=int32(uint32(an)>>3)+1
ap=ao&7
if 56<=uint32(an){goto r
}
at=8
s:O=al+(at+j)
au=ap
t: *_i64(a,uint32(O))=b
av=au-1
if av!=0{O=O+8
au=av
goto t
}
a:if l2!=w{w=w+1
j=j+L
b=b+72340172838076673
goto q
}
u:aw=3
ax=1
ay=int32(uint32(e)>>(uint(aw)%32))+int32(uint32(e)>>(uint(ax)%32))+aw
az=0
x=az
P=az
v:aA=3
aB=l6+P
aP=int32(*_u8(a,uint32(aB+106)))
*_i32(a,uint32(d+x&c<<(uint(aA)%32))+4)=aP
aQ=int32(*_u8(a,uint32(aB+107)))
*_i32(a,uint32(d+(x+ay)&c<<(uint(aA)%32))+4)=aQ
aC=P+2
if uint32(aC)<uint32(e){x=(x+ay<<(uint(ax)%32))&c
P=aC
goto v
}
w:h=l0+12
aK=e
x:V= *_i32(a,uint32(h))
B=1
aL=l6+V<<(uint(B)%32)
W=int32(*_u16(a,uint32(aL)))
aR=W+B
*_u16(a,uint32(aL))=uint16(aR)
aM=l5-31+base.I32_clz(W)
*_u8(a,uint32(h-B))=uint8(aM)
aS=W<<(uint(aM)%32)-e
*_u16(a,uint32(h-4))=uint16(aS)
aN=2
aT=int32(*_u8(a,uint32(l4+V)))
*_u8(a,uint32(h-aN))=uint8(aT)
aU= *_i32(a,uint32(l3+V<<(uint(aN)%32)))
*_i32(a,uint32(h))=aU
aO=aK-B
if aO!=0{h=h+8
aK=aO
goto x
}
return
p:aD=3
Q=int32(uint32(e)>>(uint(aD)%32))+int32(uint32(e)>>1)+aD
aE=0
y=aE
g=aE
y:z=int32(*_i16(a,uint32(l1+g<<1)))
if z<=0{U=y
goto b
}
if z!=1{goto z
}
S=y
A: *_i32(a,uint32(d+S<<3)+4)=g
aJ=S
B:T=(aJ+Q)&c
if uint32(i)<uint32(T){aJ=T
goto B
}
U=T
b:if l2!=g{y=U
g=g+1
goto y
}
goto w
c: *_i32(a,uint32(l0)+4)=l5
*_i32(a,uint32(l0))=1
goto u
d:u=c
v=X
J=l
goto m
f: *_i32(a,uint32(d+o<<3)+4)=q
Y=1
r=o-Y
aa=Y
F=D
goto i
g:Z=D
goto h
j:if base.I32_extend16_s(G)<C{goto C
}
ab=0
D:s=r
ac=G
t=ab
goto k
C:ab=F
goto D
n:if base.I32_extend16_s(K)<C{goto E
}
af=0
F:ah=K
ai=u
aj=af
goto o
E:af=J
goto F
r:N=0
aq=ao&1073741816
G:f=N+(l6+j)
*_i64(a,uint32(f+170))=b
*_i64(a,uint32(f+162))=b
*_i64(a,uint32(f+154))=b
*_i64(a,uint32(f+146))=b
*_i64(a,uint32(f+138))=b
*_i64(a,uint32(f+130))=b
*_i64(a,uint32(f+122))=b
*_i64(a,uint32(f+114))=b
ar=N- -64
as=aq-8
if as!=0{N=ar
aq=as
goto G
}
if ap==0{goto a
}
at=ar+8
goto s
z:R=y
aF=0
H: *_i32(a,uint32(d+R<<3)+4)=g
aG=R
I:A=(aG+Q)&c
if uint32(i)<uint32(A){aG=A
goto I
}
*_i32(a,uint32(d+A<<3)+4)=g
aH=A
J:k=(aH+Q)&c
if uint32(i)<uint32(k){aH=k
goto J
}
aI=aF+2
if aI!=z&32766{R=k
aF=aI
goto H
}
if z&1==0{U=k
goto b
}
S=k
goto A
}
func Fn15127(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aS,aT,aU,c,s,aV,d,b,F,aW,aX,aY,t,G,H,I int32
var aZ,a0,u,J,ah,a1,a2,K,a3,a4,a5,L,N,ai,aj,O int32
var P,a6,a7,a8,v,Q,a9,ba,w,x,bb,bc,bd,be,bf,bg int32
var R,o,bh,ak,bi,bj,al,bk,bl,am,an,bm,bn,bo,h,ao int32
var S,bp,bq,T,U,br,bs,f,i,p,y,z,bt,bu,bv,ap int32
var bw,V,bx,aq,by,bz,ar,bA,as,bB,W,e,bC,at,au,av int32
var g,k,aw,ax,bD,bE,bF,bG,bH,bI,ay,bJ,bK,bL,bM,bN int32
var bO,bP,bQ,bR,bS,bT,bU,bV,X,bW,bX,Y,bY,bZ,b0,Z int32
var aa,ab,b1,b2,b3,A,B,b4,b5,b6,b7,b8,b9,az,aA,ca int32
var q,cb,aB,cc,cd,aC,ce,cf,aD,aE,cg,ch,ci,aF,ac,cj int32
var ck,cl,ad,ae,aG,cm,cn,aH,aI,co,cp,cq,af,j,n,aJ int32
var r,cr,aK,aL,C,ag,cs,ct,cu,D,E,cv,aM,cw,cx,aN int32
var cy,aO,cz,cA,aP,cB,cC,aQ,aR,cD,cE,cF,l int32
_,_,_=bW,cw,cz
aS=m.G0
aT=m.G4
if aS-aT<65536{goto G
}
aU=m.G0
c=aU-48
m.G0=c
s= -1
if l0==0{l=s
goto c
}
aV= *_i32(a,uint32(l0)+12)
if aV==0{l=s
goto c
}
d= *_i32(a,uint32(l0)+16)
if d==0{l=s
goto c
}
b= *_i32(a,uint32(l0)+20)
if b==0{l=s
goto c
}
F=0
if b==F{t=F
goto q
}
aW=int32(*_u8(a,uint32(b)+20))
if aW&3!=0{t=F
goto q
}
aX= *_i32(a,uint32(b)+12)
aY= *_i32(a,uint32(b)+8)
t=aX-aY
q:if l1==0{goto H
}
*_i32(a,uint32(c)+40)=t
C=0
*_i32(a,uint32(c)+44)=C
ag= *_i32(a,uint32(l0)+12)
if b==C{D=C
goto r
}
cs=int32(*_u8(a,uint32(b)+20))
if cs&3!=0{D=C
goto r
}
ct= *_i32(a,uint32(b))
cu= *_i32(a,uint32(b)+8)
D=ct+cu
r:E= *_i32(a,uint32(ag)+8)
cv=int32(*_u8(a,uint32(ag)+24))
if cv&2!=0{goto I
}
if E==0{goto J
}
cy= *_i32(a,uint32(ag)+16)
aO=0
cz=m.T0[E].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,cy,D,c+40,aO,c+44,aO)
a=m.M
cA=m.ExcPending
if cA!=0{goto b
}
h:aP= *_i32(a,uint32(c)+40)
if b==0{goto i
}
cB=int32(*_u8(a,uint32(b)+20))
if cB&7!=0{goto i
}
cC= *_i32(a,uint32(b)+12)
aQ= *_i32(a,uint32(b)+8)
if uint32(cC-aQ)<uint32(aP){goto i
}
aR=aP+aQ
*_i32(a,uint32(b)+8)=aR
cD=0
cE= *_i32(a,uint32(b))
*_u8(a,uint32(cE+aR))=uint8(cD)
i:cF= *_i32(a,uint32(c)+40)
l=cF
c:m.G0=c+48
return l
G:base.Wasm_trap_unreachable()
for{}
H:G=t
H=0
K:I=0
if d==I{u=I
goto s
}
aZ=int32(*_u8(a,uint32(d)+20))
if aZ&3!=0{u=I
goto s
}
a0= *_i32(a,uint32(d)+8)
u=a0
s:if 65536<=uint32(u){goto L
}
J=u
M:ah=J<<2
if uint32(G)<=uint32(ah){goto N
}
N=G
O: *_i32(a,uint32(c)+44)=J
ai=262144
if uint32(ai)<=uint32(N){goto P
}
aj=N
Q: *_i32(a,uint32(c)+40)=aj
O= *_i32(a,uint32(l0)+12)
P=0
if b==P{v=P
goto t
}
a6=int32(*_u8(a,uint32(b)+20))
if a6&3!=0{v=P
goto t
}
a7= *_i32(a,uint32(b))
a8= *_i32(a,uint32(b)+8)
v=a7+a8
t:Q=0
if d==Q{w=Q
goto u
}
a9=int32(*_u8(a,uint32(d)+20))
if a9&3!=0{w=Q
goto u
}
ba= *_i32(a,uint32(d))
w=ba
u:x= *_i32(a,uint32(O)+8)
bb=int32(*_u8(a,uint32(O)+24))
if bb&2!=0{goto R
}
if x==0{goto v
}
be= *_i32(a,uint32(O)+16)
bf=m.T0[x].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,be,v,c+40,w,c+44,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
R=bf
S:o= *_i32(a,uint32(c)+44)
if d==0{goto e
}
if o==0{goto e
}
bh= *_i32(a,uint32(d)+20)
if bh&3!=0{goto e
}
ak= *_i32(a,uint32(d)+8)
if uint32(ak)<uint32(o){goto e
}
*_i32(a,uint32(d)+8)=ak-o
bi= *_i32(a,uint32(d))
*_i32(a,uint32(d))=bi+o
bj= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+12)=bj-o
e:al= *_i32(a,uint32(c)+40)
if b==0{goto j
}
bk=int32(*_u8(a,uint32(b)+20))
if bk&7!=0{goto j
}
bl= *_i32(a,uint32(b)+12)
am= *_i32(a,uint32(b)+8)
if uint32(bl-am)<uint32(al){goto j
}
an=al+am
*_i32(a,uint32(b)+8)=an
bm=0
bn= *_i32(a,uint32(b))
*_u8(a,uint32(bn+an))=uint8(bm)
j:bo= *_i32(a,uint32(c)+40)
h=bo+H
ao=R&(R>>31)
switch ao+3{case 0:aF=h
goto w
case 1:goto T
default:j=ao
n=h
}
f:aJ=0
if base.B2i32(j!=aJ)&base.B2i32(n<=aJ)!=0{r=j
goto x
}
if j!= -4{l=n
goto c
}
r=j
x:cr= *_i32(a,uint32(l0)+28)
if cr==0{goto U
}
V:l=r
goto c
k:j= -1
n=af
goto f
W:ae=0
*_i32(a,uint32(c)+44)=ae
*_i32(a,uint32(c)+40)=ae
if d!=ae{}
aG= *_i32(a,uint32(c)+40)
if b==0{goto l
}
cm=int32(*_u8(a,uint32(b)+20))
if cm&7!=0{goto l
}
cn= *_i32(a,uint32(b)+12)
aH= *_i32(a,uint32(b)+8)
if uint32(cn-aH)<uint32(aG){goto l
}
aI=aG+aH
*_i32(a,uint32(b)+8)=aI
co=0
cp= *_i32(a,uint32(b))
*_u8(a,uint32(cp+aI))=uint8(co)
l:cq= *_i32(a,uint32(c)+40)
af=cq+H
goto k
L:J=65536
goto M
N:a1=Fn15075(m,b,ah)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
if a1<0{goto X
}
K=0
if b==K{L=K
goto y
}
a3=int32(*_u8(a,uint32(b)+20))
if a3&3!=0{L=K
goto y
}
a4= *_i32(a,uint32(b)+12)
a5= *_i32(a,uint32(b)+8)
L=a4-a5
y:N=L
goto O
b:return 0
X:r= -4
goto x
P:aj=ai
goto Q
v:goto W
R:if x==0{goto v
}
bc=m.T0[x].(func(*base.Module,int32,int32,int32,int32)int32)(m,v,c+40,w,c+44)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
R=bc
goto S
w:ac=0
if b==ac{ad=ac
goto z
}
cj=int32(*_u8(a,uint32(b)+20))
if cj&3!=0{ad=ac
goto z
}
ck= *_i32(a,uint32(b)+12)
cl= *_i32(a,uint32(b)+8)
ad=ck-cl
z:G=ad
H=aF
goto K
T:S=0
if d==S{T=S
goto A
}
bp=int32(*_u8(a,uint32(d)+20))
if bp&3!=0{T=S
goto A
}
bq= *_i32(a,uint32(d)+8)
T=bq
A: *_i32(a,uint32(c)+12)=T
U=0
if d==U{f=U
goto B
}
br=int32(*_u8(a,uint32(d)+20))
if br&3!=0{f=U
goto B
}
bs= *_i32(a,uint32(d))
f=bs
B:i=c+12
if f==0{goto C
}
if i==0{goto C
}
p=int32(*_i8(a,uint32(f)))
y=p&255
z= *_i32(a,uint32(i))
if 0<=p{goto Y
}
if z<2{goto a
}
bt=int32(*_i8(a,uint32(f)+1))
if-65<bt{goto a
}
if uint32(p)<=4294967263{goto Z
}
if z==2{goto a
}
bv=int32(*_i8(a,uint32(f)+2))
if-65<bv{goto a
}
if uint32(p)<=4294967279{goto aa
}
if uint32(z)<4{goto a
}
by=int32(*_i8(a,uint32(f)+3))
if-65<by{goto a
}
*_i32(a,uint32(i))=4
bz=int32(*_u8(a,uint32(f)+1))
ar=y<<18&1835008|bz&63<<12
if uint32(ar-1114112)<4293918720{goto a
}
bA=int32(*_u8(a,uint32(f)+3))
as=63
bB=int32(*_u8(a,uint32(f)+2))
e=bA&as|bB&as<<6|ar
m:if e<=0{goto ab
}
bC=8998
*_u16(a,uint32(c)+16)=uint16(bC)
if uint32(e)<10{goto ac
}
at=2
ad:if uint32(e)<=99{g=at
goto n
}
if uint32(e)<1000{goto ae
}
au=4
af:if uint32(e)<=9999{g=au
goto n
}
if 999999<uint32(e){g=7
goto n
}
if uint32(e)<100000{goto ag
}
av=6
ah:g=av
n:k=c+16|2+g
aw=10
ax=base.I32_div_u_s(e,aw)
bD=e-ax*aw|48
*_u8(a,uint32(k-1))=uint8(bD)
if uint32(g)<2{goto d
}
bE=base.I32_rem_u_s(ax,int32(10))
bF=bE|48
*_u8(a,uint32(c+16|g))=uint8(bF)
if g==2{goto d
}
bG=base.I32_div_u_s(e,int32(100))
bH=base.I32_rem_u_s(bG,int32(10))
bI=bH|48
*_u8(a,uint32(k-3))=uint8(bI)
if uint32(g)<4{goto d
}
ay=4
bJ=base.I32_div_u_s(e,int32(1000))
bK=base.I32_rem_u_s(bJ,int32(10))
bL=bK|48
*_u8(a,uint32(k-ay))=uint8(bL)
if g==ay{goto d
}
bM=base.I32_div_u_s(e,int32(10000))
bN=base.I32_rem_u_s(bM,int32(10))
bO=bN|48
*_u8(a,uint32(k-5))=uint8(bO)
if uint32(g)<6{goto d
}
bP=base.I32_div_u_s(e,int32(100000))
bQ=base.I32_rem_u_s(bP,int32(10))
bR=bQ|48
*_u8(a,uint32(k-6))=uint8(bR)
if g!=7{goto d
}
bS=base.I32_div_u_s(e,int32(1000000))
bT=base.I32_rem_u_s(bS,int32(10))
bU=bT|48
*_u8(a,uint32(k-7))=uint8(bU)
d:bV=59
*_u8(a,uint32(k))=uint8(bV)
X=g+3
bW=Fn15075(m,b,X<<2)
a=m.M
bX=m.ExcPending
if bX!=0{goto b
}
Y=0
if b==Y{Z=Y
goto D
}
bY=int32(*_u8(a,uint32(b)+20))
if bY&3!=0{Z=Y
goto D
}
bZ= *_i32(a,uint32(b)+12)
b0= *_i32(a,uint32(b)+8)
Z=bZ-b0
D: *_i32(a,uint32(c)+44)=X
*_i32(a,uint32(c)+40)=Z
aa= *_i32(a,uint32(l0)+12)
ab=0
if b==ab{A=ab
goto E
}
b1=int32(*_u8(a,uint32(b)+20))
if b1&3!=0{A=ab
goto E
}
b2= *_i32(a,uint32(b))
b3= *_i32(a,uint32(b)+8)
A=b2+b3
E:B= *_i32(a,uint32(aa)+8)
b4=int32(*_u8(a,uint32(aa)+24))
if b4&2!=0{goto ai
}
if B==0{af=h
goto k
}
b7= *_i32(a,uint32(aa)+16)
b8=m.T0[B].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,b7,A,c+40,c+16,c+44,0)
a=m.M
b9=m.ExcPending
if b9!=0{goto b
}
az=b8
aj:aA= -1
if az<0{j=aA
n=h
goto f
}
ca= *_i32(a,uint32(c)+44)
if ca!=X{j=aA
n=h
goto f
}
q= *_i32(a,uint32(c)+12)
if d==0{goto g
}
if q==0{goto g
}
cb= *_i32(a,uint32(d)+20)
if cb&3!=0{goto g
}
aB= *_i32(a,uint32(d)+8)
if uint32(aB)<uint32(q){goto g
}
*_i32(a,uint32(d)+8)=aB-q
cc= *_i32(a,uint32(d))
*_i32(a,uint32(d))=cc+q
cd= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+12)=cd-q
g:aC= *_i32(a,uint32(c)+40)
if b==0{goto o
}
ce=int32(*_u8(a,uint32(b)+20))
if ce&7!=0{goto o
}
cf= *_i32(a,uint32(b)+12)
aD= *_i32(a,uint32(b)+8)
if uint32(cf-aD)<uint32(aC){goto o
}
aE=aC+aD
*_i32(a,uint32(b)+8)=aE
cg=0
ch= *_i32(a,uint32(b))
*_u8(a,uint32(ch+aE))=uint8(cg)
o:ci= *_i32(a,uint32(c)+40)
aF=ci+h
goto w
p:e=W
goto m
F:W= -1
goto p
a: *_i32(a,uint32(i))=0
goto F
C:if i==0{goto F
}
goto a
Y:if z<=0{goto a
}
*_i32(a,uint32(i))=1
e=y
goto m
Z:if uint32(p)<4294967234{goto a
}
*_i32(a,uint32(i))=2
bu=int32(*_u8(a,uint32(f)+1))
e=y<<6&1984|bu&63
goto m
aa: *_i32(a,uint32(i))=3
ap=y<<12&61440
bw=int32(*_u8(a,uint32(f)+1))
V=ap|bw&63<<6
if uint32(V)<2048{goto a
}
bx=int32(*_u8(a,uint32(f)+2))
aq=V|bx&63
if uint32(V)<55296{W=aq
goto p
}
if uint32(ap)<57344{goto a
}
W=aq
goto p
ab:j= -2
n=h
goto f
ac:at=1
goto ad
ae:au=3
goto af
ag:av=5
goto ah
ai:if B==0{af=h
goto k
}
b5=m.T0[B].(func(*base.Module,int32,int32,int32,int32)int32)(m,A,c+40,c+16,c+44)
a=m.M
b6=m.ExcPending
if b6!=0{goto b
}
az=b5
goto aj
U:if r== -2{goto ak
}
aK=1
al:if r== -4{goto am
}
aL=aK
an: *_i32(a,uint32(l0)+28)=aL
goto V
ak:aK=81
goto al
am:aL=2
goto an
I:if E==0{goto ao
}
cw=m.T0[E].(func(*base.Module,int32,int32,int32,int32)int32)(m,D,c+40,0,c+44)
a=m.M
cx=m.ExcPending
if cx!=0{goto b
}
goto h
ao:aM=0
*_i32(a,uint32(c)+44)=aM
*_i32(a,uint32(c)+40)=aM
goto h
J:aN=0
*_i32(a,uint32(c)+44)=aN
*_i32(a,uint32(c)+40)=aN
goto h
}
func Fn16015(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,o,D,aY,aZ,c,a0,a1,a2,ae,E,F,af,a3,ag,p int32
var ah,G,H,ai,a4,aj,q,ak,I,J,al,a5,am,r,an,ao int32
var a6,h,e,ap,l,a7,K,aq,L,N,ar,a8,as,s,at,i int32
var au,a9,ba,bb,O,bc,f,bd,be,bf,bg,bh,bi,bj,bk,av int32
var P,Q,aw,bl,ax,t,ay,R,S,az,bm,aA,u,T,g,v int32
var n,aB,aC,aD,aE,j,aF,bn,b,bo,aG,U,V,aH,bp,aI int32
var w,aJ,W,X,aK,bq,aL,x,aM,aN,br,aO,Y,Z,aP,bs int32
var aQ,y,bt,aR,aa,ab,aS,bu,aT,z,bv,bw,bx,by,bz,bA int32
var bB,A,aU,ac,bC,bD,k,bE,bF,bG,bH,bI,bJ,bK,bL,aV int32
var bM,B,ad,bN,bO,aW,bP,aX,bQ,C,bR,bS,bT,bU,bV,bW int32
var bX int32
_=bx
d=0
o=3
D=Fn15439(m,l2,8536055)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if D==0{goto s
}
aZ= *_i32(a,uint32(l0)+80)
c=Fn15102(m,aZ,D,-1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[a1].(func(*base.Module,int32))(m,D)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if c==0{h=o
e=d
goto b
}
ae=8517964
if c==ae{goto t
}
if c==0{goto u
}
E=c
F=ae
v:af=int32(*_u8(a,uint32(E)))
a3=int32(*_u8(a,uint32(F)))
if af!=a3{goto w
}
ag=1
if af!=0{E=E+ag
F=F+ag
goto v
}
p=1
c:if p!=0{h=o
e=d
goto b
}
ah=8693183
if c==ah{goto x
}
if c==0{goto y
}
G=c
H=ah
z:ai=int32(*_u8(a,uint32(G)))
a4=int32(*_u8(a,uint32(H)))
if ai!=a4{goto A
}
aj=1
if ai!=0{G=G+aj
H=H+aj
goto z
}
q=1
d:if q!=0{goto B
}
ak=8431829
if c==ak{goto C
}
if c==0{goto D
}
I=c
J=ak
E:al=int32(*_u8(a,uint32(I)))
a5=int32(*_u8(a,uint32(J)))
if al!=a5{goto F
}
am=1
if al!=0{I=I+am
J=J+am
goto E
}
r=1
e:if r!=0{goto G
}
an=3037
ao=0
Fn15914(m,l0,an,l2,ao,9512928,c,ao)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
h=o
e=an
b: *_i32(a,uint32(l1)+24)=h
ap= *_i32(a,uint32(l2)+44)
if ap==0{i=d
goto m
}
l=ap
H:a7= *_i32(a,uint32(l)+36)
if a7!=0{goto n
}
K= *_i32(a,uint32(l)+8)
aq=8994363
if K==aq{goto I
}
if K==0{goto J
}
L=K
N=aq
K:ar=int32(*_u8(a,uint32(L)))
a8=int32(*_u8(a,uint32(N)))
if ar!=a8{goto L
}
as=1
if ar!=0{L=L+as
N=N+as
goto K
}
s=1
f:if s==0{goto n
}
i=l
m:au=Fn15408(m,i)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if au==0{goto M
}
O=au
N:bc= *_i32(a,uint32(l0)+80)
f=Fn15102(m,bc,O,-1)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[be].(func(*base.Module,int32))(m,O)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if f==0{goto O
}
if i!=0{goto P
}
Q: *_i32(a,uint32(l1)+28)=1
return e
a:return 0
s:h=o
e=d
goto b
t:p=1
goto c
u:p=0
goto c
w:p=0
goto c
x:q=1
goto d
y:q=0
goto d
A:q=0
goto d
B:h=1
e=d
goto b
C:r=1
goto e
D:r=0
goto e
F:r=0
goto e
G:h=2
e=d
goto b
R:i=d
goto m
n:at= *_i32(a,uint32(l)+24)
if at!=0{l=at
goto H
}
goto R
I:s=1
goto f
J:s=0
goto f
L:s=0
goto f
M:ba=Fn15578(m,9844351)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
O=ba
goto N
O: *_i32(a,uint32(l0)+16)=2
bg= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=bg+1
bh= *_i32(a,uint32(l0)+24)
bi= *_i32(a,uint32(l0)+8)
bj= *_i32(a,uint32(l0)+4)
Fn15147(m,bh,bi,bj,16,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
return-1
S:ay=8666855
if f==ay{goto T
}
if f==0{goto U
}
R=f
S=ay
V:az=int32(*_u8(a,uint32(R)))
bm=int32(*_u8(a,uint32(S)))
if az!=bm{goto W
}
aA=1
if az!=0{R=R+aA
S=S+aA
goto V
}
u=1
g:if u==0{goto X
}
bQ= *(*int32)(unsafe.Add(a,_consts[88]))
C=m.T0[bQ].(func(*base.Module,int32)int32)(m,8)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if C==0{goto Y
}
*_i32(a,uint32(l1)+36)=C
*_i32(a,uint32(C))=0
bX= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(C)+4)=bX
return e
P:av=8406259
if f==av{goto Z
}
if f==0{goto aa
}
P=f
Q=av
ab:aw=int32(*_u8(a,uint32(P)))
bl=int32(*_u8(a,uint32(Q)))
if aw!=bl{goto ac
}
ax=1
if aw!=0{P=P+ax
Q=Q+ax
goto ab
}
t=1
h:if t==0{goto S
}
goto Q
Z:t=1
goto h
aa:t=0
goto h
ac:t=0
goto h
T:u=1
goto g
U:u=0
goto g
W:u=0
goto g
X:T=l1+32
g=f
v=e
n=d
o:aB=int32(*_u8(a,uint32(g)))
aC=aB-9
if int32(1)<<(uint(aC)%32)&8388627!=0{goto ad
}
aD=0
ae:if aD!=0{goto af
}
aE=aB
j=0
ag:switch aE&255{case 0,9,10,13,32:goto ah
default:}
aF=1
bn=int32(*_u8(a,uint32(g+j+aF)))
aE=bn
j=j+aF
goto ag
ad:aD=base.B2i32(uint32(aC)<=23)
goto ae
af:g=g+1
goto o
ah:if j!=0{goto ai
}
aX=v
aj:return aX
ai:b=Fn15577(m,g,j)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
aG=8666855
if b==aG{goto ak
}
if b==0{goto al
}
U=b
V=aG
am:aH=int32(*_u8(a,uint32(U)))
bp=int32(*_u8(a,uint32(V)))
if aH!=bp{goto an
}
aI=1
if aH!=0{U=U+aI
V=V+aI
goto am
}
w=1
i:if w==0{goto ao
}
ap:aM=1792
aN=0
Fn15914(m,l0,aM,i,aN,9550847,b,aN)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
B=aM
ad=n
p:bN= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[bN].(func(*base.Module,int32))(m,b)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
aW=g+j
bP=int32(*_u8(a,uint32(aW)))
if bP!=0{g=aW
v=B
n=ad
goto o
}
aX=B
goto aj
aq:aO=8994392
if b==aO{goto ar
}
if b==0{goto as
}
Y=b
Z=aO
at:aP=int32(*_u8(a,uint32(Y)))
bs=int32(*_u8(a,uint32(Z)))
if aP!=bs{goto au
}
aQ=1
if aP!=0{Y=Y+aQ
Z=Z+aQ
goto at
}
y=1
j:if y!=0{goto av
}
aR=8804669
if b==aR{goto aw
}
if b==0{goto ax
}
aa=b
ab=aR
ay:aS=int32(*_u8(a,uint32(aa)))
bu=int32(*_u8(a,uint32(ab)))
if aS!=bu{goto az
}
aT=1
if aS!=0{aa=aa+aT
ab=ab+aT
goto ay
}
z=1
k:if z!=0{A=0
goto q
}
bv=Fn16054(m,29)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx=Fn15995(m,l0,i,b,bv)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *_i32(a,uint32(l0)+80)
bA=Fn15102(m,bz,b,-1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
A=bA
q:aU=T
aA:ac= *_i32(a,uint32(aU))
if ac!=0{goto aB
}
bD= *(*int32)(unsafe.Add(a,_consts[88]))
k=m.T0[bD].(func(*base.Module,int32)int32)(m,8)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if k==0{goto aC
}
aV=0
*_i32(a,uint32(k))=aV
*_i32(a,uint32(k)+4)=A
bM= *_i32(a,uint32(T))
if bM==aV{goto aD
}
if n==0{goto r
}
*_i32(a,uint32(n))=k
r:B=v
ad=k
goto p
ak:w=1
goto i
al:w=0
goto i
an:w=0
goto i
ao:aJ=8406259
if b==aJ{goto aE
}
if b==0{goto aF
}
W=b
X=aJ
aG:aK=int32(*_u8(a,uint32(W)))
bq=int32(*_u8(a,uint32(X)))
if aK!=bq{goto aH
}
aL=1
if aK!=0{W=W+aL
X=X+aL
goto aG
}
x=1
l:if x==0{goto aq
}
goto ap
aE:x=1
goto l
aF:x=0
goto l
aH:x=0
goto l
ar:y=1
goto j
as:y=0
goto j
au:y=0
goto j
av:bt= *_i32(a,uint32(l0)+112)
A=bt
goto q
aw:z=1
goto k
ax:z=0
goto k
az:z=0
goto k
aB:bC= *_i32(a,uint32(ac)+4)
if A!=bC{aU=ac
goto aA
}
B=v
ad=n
goto p
aC: *_i32(a,uint32(l0)+16)=2
bF= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=bF+1
bG= *_i32(a,uint32(l0)+24)
bH= *_i32(a,uint32(l0)+8)
bI= *_i32(a,uint32(l0)+4)
Fn15147(m,bG,bH,bI,16,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[bK].(func(*base.Module,int32))(m,b)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
return-1
aD: *_i32(a,uint32(T))=k
goto r
Y: *_i32(a,uint32(l0)+16)=2
bS= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=bS+1
bT= *_i32(a,uint32(l0)+24)
bU= *_i32(a,uint32(l0)+8)
bV= *_i32(a,uint32(l0)+4)
Fn15147(m,bT,bU,bV,16,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
*_i32(a,uint32(l1)+36)=0
return-1
}
func Fn17641(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var eb,ec,ed,c,f,B,ee,ef,bG,eg,d,Q,R,eh,ei,t int32
var u,j,aF,bH,aG,bI,C,D,bJ,bK,aH,bL,bM,aI,bN,bO int32
var bP,bQ,bR,S,ej,bS,aJ,bT,aK,bU,aL,bV,bW,bX,bY,bZ int32
var T,b0,ek,U,b1,b2,aM,aN,V,b3,b4,el,W,b5,b6,em int32
var X,b7,b8,b9,ca,E,cb,en,Y,cc,aO,aP,Z,cd,ce,eo int32
var aa,cf,cg,ep,ab,ch,ci,cj,l,ck,eq,er,es,aQ,et,e int32
var cl,ac,ad,eu,ev,v,w,k,aR,cm,aS,cn,F,G,co,cp int32
var aT,cq,cr,aU,cs,ct,cu,cv,cw,ae,ew,cx,aV,cy,aW,cz int32
var aX,cA,cB,cC,cD,cE,af,cF,ex,ag,cG,cH,aY,aZ,ah,cI int32
var cJ,ey,ai,cK,cL,ez,aj,cM,cN,cO,cP,H,cQ,eA,ak,cR int32
var a0,a1,al,cS,cT,eB,am,cU,cV,eC,an,cW,cX,cY,n,a2 int32
var cZ,eD,eE,eF,eG,g,eH,eI,eJ,eK,eL,eM,eN,eO,eP,eQ int32
var eR,eS,b,c0,c1,c2,c3,c4,c5,a3,o,p,q,c6,a4,c7 int32
var c8,c9,da,ao,db,a5,dc,a6,dd,a7,de,a8,df,a9,dg,I int32
var ba,bb,bc,bd,r,dh,di,dj,dk,dl,dm,be,dn,ap,aq,ar int32
var bf,do,dp,dq,dr,bg,ds,dt,du,dv,dw,bh,dx,bi,x,y int32
var z,dy,J,bj,bk,bl,bm,bn,bo,K,L,dz,as,bp,dA,dB int32
var N,at,au,av,aw,bq,br,dC,dD,dE,bs,bt,dF,eT,eU,h int32
var eV,eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5,e6,dG,e7,ax,bu int32
var e8,dH,bv,O,bw int32
var ay,e9,bx,P,dI,fa,A,dJ,fb,by,i,s,dK,fc,bz,dL int64
var dM,dN,fd,az,dO,fe,bA,dP,aA,dQ,aB,ff,dR,fg,aC,dS int64
var fh,bB,dT,dU,fi,dV,fj,dW,fk,dX,fl,bC,dY,fm,fn,dZ int64
var fo,fp,aD,d0,fq,fr,d1,fs,ft,d2,bD,d3,fu,fv,d4,bE int64
var d5,fw,fx,d6,fy,fz,aE,d7,fA,fB,d8,fC,fD,d9,ea,bF int64
_=ef
eb=m.G0
ec=m.G4
if eb-ec<65536{goto l
}
ed=m.G0
c=ed-96
m.G0=c
f= *_i32(a,uint32(l1))
B= *_i32(a,uint32(l1)+4)
ee= *_i32(a,uint32(l1)+12)
if base.B2i32(ee!=0)==0{goto m
}
n:eq=Fn17352(m,l0,l1,24165708,l3)
a=m.M
er=m.ExcPending
if er!=0{goto c
}
O=eq
d:m.G0=c+96
return O
l:base.Wasm_trap_unreachable()
for{}
o:es=24165708
aQ=0
et=m.G0
e=et-16
if l1!=0{goto p
}
cl=aQ
q:if cl==0{goto r
}
ac= *_i32(a,uint32(l1))
ad= *(*int32)(unsafe.Add(a,_consts[89]))
eu=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
if eu&4==0{goto s
}
t:v= *(*int32)(unsafe.Add(a,_consts[91]))
w= *_i32(a,uint32(l1)+4)
if v<w{goto u
}
k=w
v:if k<=0{af=aQ
goto w
}
aR=ad
cm=aQ
aS=ac
cn=k
x:F= *_i32(a,uint32(aR))
G= *_i32(a,uint32(aS))
co=F^G
cp=31
aT=(F-G^G|co^F)>>(uint(cp)%32)
*_i32(a,uint32(e)+12)=aT
cq= -1
cr=aT^cq
*_i32(a,uint32(e)+12)=cr
aU=(G^(F^(G-F)|co))>>(uint(cp)%32)
*_i32(a,uint32(e)+12)=aU
cs=aU^cq
*_i32(a,uint32(e)+12)=cs
ct=1
cu=cs&(aT|cm&cr)|aU&ct
cv=4
cw=cn-ct
if cw!=0{aR=aR+cv
cm=cu
aS=aS+cv
cn=cw
goto x
}
af=cu
w:if v<=w{H=af
goto e
}
cF=v-k
if cF&1!=0{goto y
}
aY=af
aZ=k
z:if cF==1{H=aY
goto e
}
ah=ad+aZ<<2
cI=v-aZ
cJ=aY
A:ey= *_i32(a,uint32(ah))
if ey!=0{goto B
}
ai= -1
C: *_i32(a,uint32(e)+12)=ai
cK= -1
cL=ai^cK
*_i32(a,uint32(e)+12)=cL
ez= *_i32(a,uint32(ah+4))
if ez!=0{goto D
}
aj=cK
E: *_i32(a,uint32(e)+12)=aj
cM=aj^ -1
*_i32(a,uint32(e)+12)=cM
cN=1
cO=cM&cN|aj&(cL&cN|cJ&ai)
cP=cI-2
if cP!=0{ah=ah+8
cI=cP
cJ=cO
goto A
}
H=cO
e:if w<=v{n=H
goto a
}
cQ=w-k
if cQ&1!=0{goto F
}
a0=H
a1=k
G:if cQ==1{n=a0
goto a
}
al=ac+a1<<2
cS=w-a1
cT=a0
H:eB= *_i32(a,uint32(al))
if eB!=0{goto I
}
am= -1
J: *_i32(a,uint32(e)+12)=am
cU= -1
cV=am^cU
*_i32(a,uint32(e)+12)=cV
eC= *_i32(a,uint32(al+4))
if eC!=0{goto K
}
an=cU
L: *_i32(a,uint32(e)+12)=an
cW=an^ -1
*_i32(a,uint32(e)+12)=cW
cX=cW|an&(cV|cT&am)
cY=cS-2
if cY!=0{al=al+8
cS=cY
cT=cX
goto H
}
n=cX
a:a2=n
M:if a2==0{goto N
}
if 0<a2{goto O
}
if l0!=l1{goto P
}
b=f
Q:if 13<=B{goto R
}
S:c2=12
if B<=c2{goto T
}
c3=B
U:c4=c3<<2
c5=96-c4
if c5==0{goto f
}
base.MemoryFill(m,c4+c,int32(0),c5)
f:ay=int64(*_u32(a,uint32(c)+80))
e9=int64(*_u32(a,uint32(c)+48))
bx=ay+e9
P=int64(*_u32(a,uint32(c)+84))
dI=bx+P
fa=int64(*_u32(a,uint32(b)))
A=int64(*_u32(a,uint32(c)+92))
dJ=dI+fa-A
*_u32(a,uint32(b))=uint32(dJ)
fb=int64(*_u32(a,uint32(b)+4))
by=int64(*_u32(a,uint32(c)+52))
i=32
s=int64(*_u32(a,uint32(c)+88))
dK=fb+(A+by-bx)+dJ>>(uint(i)%64)+s
*_u32(a,uint32(b)+4)=uint32(dK)
fc=int64(*_u32(a,uint32(b)+8))
bz=int64(*_u32(a,uint32(c)+56))
dL=A+bz
dM=P+by
dN=fc+(dL-dM)+dK>>(uint(i)%64)
*_u32(a,uint32(b)+8)=uint32(dN)
fd=int64(*_u32(a,uint32(b)+12))
az=int64(*_u32(a,uint32(c)+60))
dO=fd+(dI-(bz+(s+A)))+az+dN>>(uint(i)%64)
*_u32(a,uint32(b)+12)=uint32(dO)
fe=int64(*_u32(a,uint32(b)+16))
bA=1
dP=A<<(uint(bA)%64)
aA=int64(*_u32(a,uint32(c)+64))
dQ=fe+(s+(by+(bx+P<<(uint(bA)%64)-dP))-az)+aA+dO>>(uint(i)%64)
*_u32(a,uint32(b)+16)=uint32(dQ)
aB=int64(*_u32(a,uint32(c)+68))
ff=int64(*_u32(a,uint32(b)+20))
dR=aB+(ff+(dL+dM+s<<(uint(bA)%64)-aA))+dQ>>(uint(i)%64)
*_u32(a,uint32(b)+20)=uint32(dR)
fg=int64(*_u32(a,uint32(b)+24))
aC=int64(*_u32(a,uint32(c)+72))
dS=fg+(az+(s+bz+dP)-aB)+aC+dR>>(uint(i)%64)
*_u32(a,uint32(b)+24)=uint32(dS)
fh=int64(*_u32(a,uint32(b)+28))
bB=int64(*_u32(a,uint32(c)+76))
dT=A+bB
dU=fh+(aA+(az+dT)-aC)+dS>>(uint(i)%64)
*_u32(a,uint32(b)+28)=uint32(dU)
fi=int64(*_u32(a,uint32(b)+32))
dV=fi+(aB+(aA+ay)-bB)+dU>>(uint(i)%64)
*_u32(a,uint32(b)+32)=uint32(dV)
fj=int64(*_u32(a,uint32(b)+36))
dW=fj+(aC+(P+aB-ay))+dV>>(uint(i)%64)
*_u32(a,uint32(b)+36)=uint32(dW)
fk=int64(*_u32(a,uint32(b)+40))
dX=fk+(bB+(s+aC-P))+dW>>(uint(i)%64)
*_u32(a,uint32(b)+40)=uint32(dX)
fl=int64(*_u32(a,uint32(b)+44))
bC=fl+(dT+ay-s)+dX>>(uint(i)%64)
*_u32(a,uint32(b)+44)=uint32(bC)
a3=base.I32_wrap_i64(int64(uint64(bC)>>(uint(i)%64)))
if 0<a3{goto V
}
if 0<=bC{bs=1
bt=11135
goto g
}
x=b
y=b
z=(a3^-1)*48+24166416
dy=12
dY=0
W:fm=int64(*_u32(a,uint32(z)))
fn=int64(*_u32(a,uint32(y)))
dZ=fm+(dY+fn)
*_u32(a,uint32(x))=uint32(dZ)
J=4
fo=int64(*_u32(a,uint32(z+J)))
fp=int64(*_u32(a,uint32(y+J)))
aD=32
d0=fo+fp+int64(uint64(dZ)>>(uint(aD)%64))
*_u32(a,uint32(x+J))=uint32(d0)
bj=8
fq=int64(*_u32(a,uint32(z+bj)))
fr=int64(*_u32(a,uint32(y+bj)))
d1=fq+fr+int64(uint64(d0)>>(uint(aD)%64))
*_u32(a,uint32(x+bj))=uint32(d1)
bk=12
fs=int64(*_u32(a,uint32(z+bk)))
ft=int64(*_u32(a,uint32(y+bk)))
d2=fs+ft+int64(uint64(d1)>>(uint(aD)%64))
*_u32(a,uint32(x+bk))=uint32(d2)
bD=int64(uint64(d2)>>(uint(aD)%64))
bl=16
bm=x+bl
bn=z+bl
bo=y+bl
K=dy-J
if uint32(J)<=uint32(K){x=bm
y=bo
z=bn
dy=K
dY=bD
goto W
}
if K==0{bF=bD
goto h
}
d3=bD
L=0
dz=K
X:fu=int64(*_u32(a,uint32(bn+L)))
fv=int64(*_u32(a,uint32(bo+L)))
d4=fu+(d3+fv)
*_u32(a,uint32(bm+L))=uint32(d4)
bE=int64(uint64(d4)>>32)
as=L+4
bp=dz-1
if bp!=0{d3=bE
L=as
dz=bp
goto X
}
if uint32(K)<4{bF=bE
goto h
}
dA=0
dB=dA
d5=bE
N=dA
Y:at=N+(bm+as)
au=N+(bn+as)
fw=int64(*_u32(a,uint32(au)))
av=N+(bo+as)
fx=int64(*_u32(a,uint32(av)))
d6=fw+(d5+fx)
*_u32(a,uint32(at))=uint32(d6)
aw=4
fy=int64(*_u32(a,uint32(au+aw)))
fz=int64(*_u32(a,uint32(av+aw)))
aE=32
d7=fy+(fz+int64(uint64(d6)>>(uint(aE)%64)))
*_u32(a,uint32(at+aw))=uint32(d7)
bq=8
fA=int64(*_u32(a,uint32(au+bq)))
fB=int64(*_u32(a,uint32(av+bq)))
d8=fA+(fB+int64(uint64(d7)>>(uint(aE)%64)))
*_u32(a,uint32(at+bq))=uint32(d8)
br=12
fC=int64(*_u32(a,uint32(au+br)))
fD=int64(*_u32(a,uint32(av+br)))
d9=fC+(fD+int64(uint64(d8)>>(uint(aE)%64)))
*_u32(a,uint32(at+br))=uint32(d9)
ea=int64(uint64(d9)>>(uint(aE)%64))
dC=dB+aw
if bp!=dC{dB=dC
d5=ea
N=N+16
goto Y
}
bF=ea
h:dD=base.I32_wrap_i64(bF)
if dD!=0{goto Z
}
dE=11136
aa:bs=dD
bt=dE
g:if bs!=0{goto ab
}
dF=c
ac:eT=m.T0[bt].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,b,24166416,12)
a=m.M
eU=m.ExcPending
if eU!=0{goto c
}
if eT!=0{goto ad
}
h=c
ae:eV= *_i32(a,uint32(h))
*_i32(a,uint32(b))=eV
eW= *_i32(a,uint32(h)+4)
*_i32(a,uint32(b)+4)=eW
eX= *_i32(a,uint32(h)+8)
*_i32(a,uint32(b)+8)=eX
eY= *_i32(a,uint32(h)+12)
*_i32(a,uint32(b)+12)=eY
eZ= *_i32(a,uint32(h)+16)
*_i32(a,uint32(b)+16)=eZ
e0= *_i32(a,uint32(h)+20)
*_i32(a,uint32(b)+20)=e0
e1= *_i32(a,uint32(h)+24)
*_i32(a,uint32(b)+24)=e1
e2= *_i32(a,uint32(h)+28)
*_i32(a,uint32(b)+28)=e2
e3= *_i32(a,uint32(h)+32)
*_i32(a,uint32(b)+32)=e3
e4= *_i32(a,uint32(h)+36)
*_i32(a,uint32(b)+36)=e4
e5= *_i32(a,uint32(h)+40)
*_i32(a,uint32(b)+40)=e5
e6= *_i32(a,uint32(h)+44)
*_i32(a,uint32(b)+44)=e6
dG=12
*_i32(a,uint32(l0)+4)=dG
e7= *_i32(a,uint32(l0))
ax=dG
bu=e7+48-4
af:e8= *_i32(a,uint32(bu))
if e8!=0{bv=ax
goto ag
}
dH=1
if dH<ax{ax=ax-dH
bu=bu-4
goto af
}
bv=0
ag: *_i32(a,uint32(l0)+4)=bv
if bv==0{goto ah
}
i:O=1
goto d
m:ef=24166288
bG=0
eg=m.G0
d=eg-16
if l1==0{goto ai
}
Q= *(*int32)(unsafe.Add(a,_consts[92]))
R= *_i32(a,uint32(l1))
eh=int32(*_u8(a,uint32(l1)+16))
if eh&4==0{goto aj
}
ak:t= *_i32(a,uint32(l1)+4)
u= *(*int32)(unsafe.Add(a,_consts[93]))
if t<u{goto al
}
j=u
am:if j<=0{T=bG
goto an
}
aF=R
bH=bG
aG=Q
bI=j
ao:C= *_i32(a,uint32(aF))
D= *_i32(a,uint32(aG))
bJ=C^D
bK=31
aH=(C-D^D|bJ^C)>>(uint(bK)%32)
*_i32(a,uint32(d)+12)=aH
bL= -1
bM=aH^bL
*_i32(a,uint32(d)+12)=bM
aI=(D^(C^(D-C)|bJ))>>(uint(bK)%32)
*_i32(a,uint32(d)+12)=aI
bN=aI^bL
*_i32(a,uint32(d)+12)=bN
bO=1
bP=bN&(aH|bH&bM)|aI&bO
bQ=4
bR=bI-bO
if bR!=0{aF=aF+bQ
bH=bP
aG=aG+bQ
bI=bR
goto ao
}
T=bP
an:if t<=u{E=T
goto j
}
b0=t-j
if b0&1!=0{goto ap
}
aM=T
aN=j
aq:if b0==1{E=aM
goto j
}
V=R+aN<<2
b3=t-aN
b4=aM
ar:el= *_i32(a,uint32(V))
if el!=0{goto as
}
W= -1
at: *_i32(a,uint32(d)+12)=W
b5= -1
b6=W^b5
*_i32(a,uint32(d)+12)=b6
em= *_i32(a,uint32(V+4))
if em!=0{goto au
}
X=b5
av: *_i32(a,uint32(d)+12)=X
b7=X^ -1
*_i32(a,uint32(d)+12)=b7
b8=1
b9=b7&b8|X&(b6&b8|b4&W)
ca=b3-2
if ca!=0{V=V+8
b3=ca
b4=b9
goto ar
}
E=b9
j:if u<=t{l=E
goto b
}
cb=u-j
if cb&1!=0{goto aw
}
aO=E
aP=j
ax:if cb==1{l=aO
goto b
}
Z=Q+aP<<2
cd=u-aP
ce=aO
ay:eo= *_i32(a,uint32(Z))
if eo!=0{goto az
}
aa= -1
aA: *_i32(a,uint32(d)+12)=aa
cf= -1
cg=aa^cf
*_i32(a,uint32(d)+12)=cg
ep= *_i32(a,uint32(Z+4))
if ep!=0{goto aB
}
ab=cf
aC: *_i32(a,uint32(d)+12)=ab
ch=ab^ -1
*_i32(a,uint32(d)+12)=ch
ci=ch|ab&(cg|ce&aa)
cj=cd-2
if cj!=0{Z=Z+8
cd=cj
ce=ci
goto ay
}
l=ci
b:ck=l
aD:if ck<0{goto o
}
goto n
ai:ck=0-base.B2i32(l1==0)
goto aD
aE:S= *_i32(a,uint32(l1)+4)
ej= *(*int32)(unsafe.Add(a,_consts[93]))
bS=S-ej
if bS!=0{l=bS
goto b
}
aJ=0
if S<=aJ{l=aJ
goto b
}
bT=S<<2-4
aK=bT+Q
bU=S+1
aL=R+bT
aF:bV= *_i32(a,uint32(aL))
bW= *_i32(a,uint32(aK))
if bV==bW{goto aG
}
if uint32(bW)<uint32(bV){goto aH
}
bZ= -1
aI:l=bZ
goto b
aj:ei=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
if ei&4==0{goto aE
}
goto ak
al:j=t
goto am
aG:bX=4
bY=bU-1
if 2<=bY{aK=aK-bX
bU=bY
aL=aL-bX
goto aF
}
l=aJ
goto b
aH:bZ=1
goto aI
ap:ek= *_i32(a,uint32(R+j<<2))
if ek!=0{goto aJ
}
U= -1
aK: *_i32(a,uint32(d)+12)=U
b1=U^ -1
*_i32(a,uint32(d)+12)=b1
b2=1
aM=b1&b2|U&T
aN=j+b2
goto aq
aJ:U=0
goto aK
as:W=0
goto at
au:X=0
goto av
aw:en= *_i32(a,uint32(Q+j<<2))
if en!=0{goto aL
}
Y= -1
aM: *_i32(a,uint32(d)+12)=Y
cc=Y^ -1
*_i32(a,uint32(d)+12)=cc
aO=cc|Y&E
aP=j+1
goto ax
aL:Y=0
goto aM
az:aa=0
goto aA
aB:ab=0
goto aC
c:return 0
p:cl=es
goto q
r:a2=base.B2i32(l1==0)-0
goto M
aN:ae= *(*int32)(unsafe.Add(a,_consts[91]))
ew= *_i32(a,uint32(l1)+4)
cx=ae-ew
if cx!=0{n=cx
goto a
}
aV=0
if ae<=aV{n=aV
goto a
}
cy=ae<<2-4
aW=cy+ac
cz=ae+1
aX=ad+cy
aO:cA= *_i32(a,uint32(aX))
cB= *_i32(a,uint32(aW))
if cA==cB{goto aP
}
if uint32(cB)<uint32(cA){goto aQ
}
cE= -1
aR:n=cE
goto a
s:ev=int32(*_u8(a,uint32(l1)+16))
if ev&4==0{goto aN
}
goto t
u:k=v
goto v
aP:cC=4
cD=cz-1
if 2<=cD{aW=aW-cC
cz=cD
aX=aX-cC
goto aO
}
n=aV
goto a
aQ:cE=1
goto aR
y:ex= *_i32(a,uint32(ad+k<<2))
if ex!=0{goto aS
}
ag= -1
aT: *_i32(a,uint32(e)+12)=ag
cG=ag^ -1
*_i32(a,uint32(e)+12)=cG
cH=1
aY=cG&cH|ag&af
aZ=k+cH
goto z
aS:ag=0
goto aT
B:ai=0
goto C
D:aj=0
goto E
F:eA= *_i32(a,uint32(ac+k<<2))
if eA!=0{goto aU
}
ak= -1
aV: *_i32(a,uint32(e)+12)=ak
cR=ak^ -1
*_i32(a,uint32(e)+12)=cR
a0=cR|ak&H
a1=k+1
goto G
aU:ak=0
goto aV
I:am=0
goto J
K:an=0
goto L
N:cZ=0
*_i32(a,uint32(l0)+4)=cZ
*_i32(a,uint32(l0)+12)=cZ
goto i
O:if l0==l1{O=1
goto d
}
eD=Fn17312(m,l0,l1)
a=m.M
eE=m.ExcPending
if eE!=0{goto c
}
O=base.B2i32(eD!=0)
goto d
P:eF=Fn17313(m,l0,12)
a=m.M
eG=m.ExcPending
if eG!=0{goto c
}
if eF!=0{g= *_i32(a,uint32(l0))
eH= *_i32(a,uint32(f))
*_i32(a,uint32(g))=eH
eI= *_i32(a,uint32(f)+4)
*_i32(a,uint32(g)+4)=eI
eJ= *_i32(a,uint32(f)+8)
*_i32(a,uint32(g)+8)=eJ
eK= *_i32(a,uint32(f)+12)
*_i32(a,uint32(g)+12)=eK
eL= *_i32(a,uint32(f)+16)
*_i32(a,uint32(g)+16)=eL
eM= *_i32(a,uint32(f)+20)
*_i32(a,uint32(g)+20)=eM
eN= *_i32(a,uint32(f)+24)
*_i32(a,uint32(g)+24)=eN
eO= *_i32(a,uint32(f)+28)
*_i32(a,uint32(g)+28)=eO
eP= *_i32(a,uint32(f)+32)
*_i32(a,uint32(g)+32)=eP
eQ= *_i32(a,uint32(f)+36)
*_i32(a,uint32(g)+36)=eQ
eR= *_i32(a,uint32(f)+40)
*_i32(a,uint32(g)+40)=eR
eS= *_i32(a,uint32(f)+44)
*_i32(a,uint32(g)+44)=eS
b=g
goto Q
}
O=0
goto d
R:c0=B<<2-48
if c0!=0{goto aW
}
aX:if 23<uint32(B){goto f
}
goto S
aW:c1=48
base.MemoryCopy(m,c+c1,f+c1,c0)
goto aX
T:c3=c2
goto U
V:o=b
p=b
q=a3*48+24166368
c6=12
a4=0
aY:c7= *_i32(a,uint32(p))
c8=c7-a4
c9= *_i32(a,uint32(q))
*_i32(a,uint32(o))=c8-c9
if uint32(c7)<uint32(a4){goto aZ
}
da=0
a0:ao=4
db= *_i32(a,uint32(p+ao))
a5=da-base.B2i32(uint32(c8)<uint32(c9))+db
dc= *_i32(a,uint32(q+ao))
*_i32(a,uint32(o+4))=a5-dc
a6=8
dd= *_i32(a,uint32(p+a6))
a7=dd-base.B2i32(uint32(a5)<uint32(dc))-base.B2i32(uint32(db)<uint32(a5))
de= *_i32(a,uint32(q+a6))
*_i32(a,uint32(o+a6))=a7-de
a8=12
df= *_i32(a,uint32(p+a8))
a9=df-base.B2i32(uint32(a7)<uint32(de))-base.B2i32(uint32(dd)<uint32(a7))
dg= *_i32(a,uint32(q+a8))
*_i32(a,uint32(o+a8))=a9-dg
I=base.B2i32(uint32(a9)<uint32(dg))+base.B2i32(uint32(df)<uint32(a9))
ba=16
bb=o+ba
bc=q+ba
bd=p+ba
r=c6-ao
if uint32(ao)<=uint32(r){o=bb
p=bd
q=bc
c6=r
a4=I
goto aY
}
if r==0{bi=I
goto k
}
if r&1!=0{goto a1
}
dk=bb
dl=bd
dm=bc
be=I
dn=r
a2:if r==1{bi=be
goto k
}
ap=dk
aq=dl
ar=dm
bf=be
do=dn
a3:dp= *_i32(a,uint32(aq))
dq=dp-bf
dr= *_i32(a,uint32(ar))
*_i32(a,uint32(ap))=dq-dr
bg=4
ds= *_i32(a,uint32(aq+bg))
dt=base.B2i32(uint32(dq)<uint32(dr))+base.B2i32(uint32(dp)<uint32(bf))
du=ds-dt
dv= *_i32(a,uint32(ar+bg))
*_i32(a,uint32(ap+bg))=du-dv
dw=base.B2i32(uint32(du)<uint32(dv))+base.B2i32(uint32(ds)<uint32(dt))
bh=8
dx=do-2
if dx!=0{ap=ap+bh
aq=aq+bh
ar=ar+bh
bf=dw
do=dx
goto a3
}
bi=dw
k:bs=bi
bt=11135
goto g
aZ:da= -1
goto a0
a1:dh= *_i32(a,uint32(bd))
di=dh-I
dj= *_i32(a,uint32(bc))
*_i32(a,uint32(bb))=di-dj
bw=20
dk=o+bw
dl=p+bw
dm=q+bw
be=base.B2i32(uint32(di)<uint32(dj))+base.B2i32(uint32(dh)<uint32(I))
dn=r-1
goto a2
Z:dE=11135
goto aa
ab:dF=b
goto ac
ad:h=dF
goto ae
ah: *_i32(a,uint32(l0)+12)=0
goto i
}
func Fn18297(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,ac,b,k,q,l,F,G,r,ad,H,ae,I,af,J,ag int32
var K,L,N,s,n,ah,O,t,P,u,ai,Q,aj,v,R,S int32
var ak,T,al,U,V,am,W,X,Y,w,an,ao,x,h,i,d int32
var f,e,o,y,Z,ap,z,g,j,A,B,aa,p,C,ab,aq int32
var D,ar int32
var c,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG int64
E=0
ac=m.G0
b=ac-480
m.G0=b
k=l1
q=E
for{l=b+288+q
F=1
G=int32(*_u8(a,uint32(k)))
r=4
ad=int32(uint32(G)>>(uint(r)%32))
*_u8(a,uint32(l+F))=uint8(ad)
H=15
ae=G&H
*_u8(a,uint32(l))=uint8(ae)
I=int32(*_u8(a,uint32(k+F)))
af=int32(uint32(I)>>(uint(r)%32))
*_u8(a,uint32(l+3))=uint8(af)
J=2
ag=I&H
*_u8(a,uint32(l+J))=uint8(ag)
K=q+r
if K!=64{k=k+J
q=K
continue
}
break
break
}
L=0
N=L
s=L
for{n=b+288+s
ah=int32(*_u8(a,uint32(n)))
O=ah+N
t=8
P=O+t
u=240
ai=O-P&u
*_u8(a,uint32(n))=uint8(ai)
Q=n+1
aj=int32(*_u8(a,uint32(Q)))
v=4
R=aj+base.I32_extend8_s(P)>>(uint(v)%32)
S=R+t
ak=R-S&u
*_u8(a,uint32(Q))=uint8(ak)
T=n+2
al=int32(*_u8(a,uint32(T)))
U=al+base.I32_extend8_s(S)>>(uint(v)%32)
V=U+t
am=U-V&u
*_u8(a,uint32(T))=uint8(am)
W=base.I32_extend8_s(V)>>(uint(v)%32)
X=s+3
if X!=63{N=W
s=X
continue
}
break
break
}
c=0
*_i64(a,uint32(l0))=c
*_i64(a,uint32(l0)+8)=c
*_i64(a,uint32(l0)+16)=c
*_i64(a,uint32(l0)+24)=c
*_i64(a,uint32(l0)+32)=c
*_i64(a,uint32(l0)+44)=c
*_i64(a,uint32(l0)+52)=c
*_i64(a,uint32(l0)+60)=c
*_i64(a,uint32(l0)+68)=c
Y=0
*_i32(a,uint32(l0)+76)=Y
*_i64(a,uint32(l0)+84)=c
w=1
*_i32(a,uint32(l0)+40)=w
*_i64(a,uint32(l0)+92)=c
*_i64(a,uint32(l0)+100)=c
*_i64(a,uint32(l0)+108)=c
*_i32(a,uint32(l0)+116)=Y
an=int32(*_u8(a,uint32(b)+351))
ao=an+W
*_u8(a,uint32(b)+351)=uint8(ao)
*_i64(a,uint32(l0)+120)=c
*_i32(a,uint32(l0)+80)=w
*_i64(a,uint32(l0)+128)=c
*_i64(a,uint32(l0)+136)=c
*_i64(a,uint32(l0)+144)=c
*_i64(a,uint32(l0)+152)=c
x=l0+120
h=l0+80
i=l0+40
d=b+208
f=b+168
e=b+248
o=w
y=E
for{Z=b+8
ap=int32(*_i8(a,uint32(b+288+o)))
Fn18300(m,Z,y,ap)
a=m.M
z=b+128
Fn18301(m,z,l0,Z)
a=m.M
Fn18302(m,l0,z,e)
a=m.M
Fn18302(m,i,f,d)
a=m.M
Fn18302(m,h,d,e)
a=m.M
Fn18302(m,x,z,f)
a=m.M
if uint32(o)<62{o=o+2
y=y+1
continue
}
break
break
}
as= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+392)=as
at= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+384)=at
au= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+376)=au
av= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+368)=av
aw= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+360)=aw
ax= *_i64(a,uint32(i))
*_i64(a,uint32(b)+400)=ax
ay= *_i64(a,uint32(i)+8)
*_i64(a,uint32(b)+408)=ay
az= *_i64(a,uint32(i)+16)
*_i64(a,uint32(b)+416)=az
aA= *_i64(a,uint32(i)+24)
*_i64(a,uint32(b)+424)=aA
aB= *_i64(a,uint32(i)+32)
*_i64(a,uint32(b)+432)=aB
aC= *_i64(a,uint32(h)+32)
*_i64(a,uint32(b)+472)=aC
aD= *_i64(a,uint32(h)+24)
*_i64(a,uint32(b)+464)=aD
aE= *_i64(a,uint32(h)+16)
*_i64(a,uint32(b)+456)=aE
aF= *_i64(a,uint32(h)+8)
*_i64(a,uint32(b)+448)=aF
aG= *_i64(a,uint32(h))
*_i64(a,uint32(b)+440)=aG
g=b+128
j=b+360
Fn18303(m,g,j)
a=m.M
Fn18302(m,j,g,e)
a=m.M
A=b+400
Fn18302(m,A,f,d)
a=m.M
B=b+440
Fn18302(m,B,d,e)
a=m.M
Fn18303(m,g,j)
a=m.M
Fn18302(m,j,g,e)
a=m.M
Fn18302(m,A,f,d)
a=m.M
Fn18302(m,B,d,e)
a=m.M
Fn18303(m,g,j)
a=m.M
Fn18302(m,j,g,e)
a=m.M
Fn18302(m,A,f,d)
a=m.M
Fn18302(m,B,d,e)
a=m.M
Fn18303(m,g,j)
a=m.M
Fn18302(m,l0,g,e)
a=m.M
Fn18302(m,i,f,d)
a=m.M
Fn18302(m,h,d,e)
a=m.M
Fn18302(m,x,g,f)
a=m.M
aa=0
p=aa
C=aa
for{ab=b+8
aq=int32(*_i8(a,uint32(b+288+p)))
Fn18300(m,ab,C,aq)
a=m.M
D=b+128
Fn18301(m,D,l0,ab)
a=m.M
Fn18302(m,l0,D,e)
a=m.M
Fn18302(m,i,f,d)
a=m.M
Fn18302(m,h,d,e)
a=m.M
Fn18302(m,x,D,f)
a=m.M
if uint32(p)<62{p=p+2
C=C+1
continue
}
break
break
}
Fn18832(m,b+288,64)
a=m.M
ar=m.ExcPending
if ar!=0{return
}
m.G0=b+480
return
}
func Fn18335(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var dN,c,bn,dO,g,e,dP,d,dQ,b,dR,dS,dT,bo,G,E int32
var dU,H,I,f,J,K,F,Z,bp,dV,dW,dX,dY,dZ int32
var d0,d1,d2,d3,d4,d5,d6,d7,d8,L,d9,N,ea,O,aa,eb int64
var ec,ed,ee,bq,ef,eg,eh,ei,br,ej,ek,el,em,bs,en,eo int64
var ep,eq,bt,er,es,et,eu,bu,ev,ew,ex,ey,bv,ez,eA,eB int64
var eC,bw,P,Q,ab,ac,ad,Y,ae,af,ag,ah,ai,aj,ak,al int64
var am,an,ao,bx,eD,eE,R,ap,eF,eG,aq,eH,eI,ar,eJ,eK int64
var as,eL,eM,by,eN,eO,at,eP,eQ,au,eR,eS,i,j,bz,bA int64
var bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,eT,eU,S,av,eV,eW int64
var aw,eX,eY,ax,eZ,e0,ay,e1,e2,bL,e3,e4,az,e5,e6,aA int64
var e7,e8,k,l,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX int64
var e9,fa,T,aB,fb,fc,aC,fd,fe,aD,ff,fg,aE,fh,fi,bY int64
var fj,fk,aF,fl,fm,aG,fn,fo,n,o,bZ,b0,b1,b2,b3,b4 int64
var b5,b6,b7,b8,b9,ca,fp,fq,fr,fs,ft,fu,fv,fw,fx,fy int64
var fz,fA,U,aH,fB,fC,aI,fD,fE,aJ,fF,fG,aK,fH,fI,cb int64
var fJ,fK,aL,fL,fM,aM,fN,fO,p,q,cc,cd,ce,cf,cg,ch int64
var ci,cj,ck,cl,cm,cn,fP,fQ,h,r,fR,fS,fT,fU,fV,fW int64
var fX,fY,fZ,f0,f1,f2,f3,f4,f5,f6,f7,f8,f9,ga,gb,gc int64
var gd,ge,aN,gf,gg,aO,gh,gi,aP,gj,gk,aQ,gl,gm,co,gn int64
var gp,aR,gq,gr,aS,gs,gt,s,t,cp,cq,cr,cs,ct,cu,cv int64
var cw,cx,cy,cz,cA,gu,gv,aT,gw,gx,aU,gy,gz,aV,gA,gB int64
var aW,gC,gD,cB,gE,gF,aX,gG,gH,aY,gI,gJ,u,v,cC,cD int64
var cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,gK,gL,V,aZ,gM,gN int64
var a0,gO,gP,a1,gQ,gR,a2,gS,gT,cO,gU,gV,a3,gW,gX,a4 int64
var gY,gZ,w,x,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0 int64
var g0,g1,W,a5,g2,g3,a6,g4,g5,a7,g6,g7,a8,g8,g9,c1 int64
var ha,hb,a9,hc,hd,ba,he,hf,y,z,c2,c3,c4,c5,c6,c7 int64
var c8,c9,da,db,dc,dd,de,bb,df,bc,dg,bd,dh,be,di,dj int64
var dk,bf,dl,bg,dm,A,B,dn,do,dp,dq,dr,ds,dt,du,dv int64
var dw,dx,dy,hg,hh,X,bh,hi,hj,bi,hk,hl,bj,hm,hn,bk int64
var ho,hp,dz,hq,hr,bl,hs,ht,bm,hu,hv,C,D,dA,dB,dC int64
var dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM int64
_,_,_,_=dQ,dR,dS,dU
dN=m.G0
c=dN-320
m.G0=c
d0= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(c)+240)=d0
d1= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(c)+232)=d1
d2= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(c)+224)=d2
d3= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(c)+216)=d3
d4= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(c)+208)=d4
d5= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(c)+200)=d5
d6= *_i64(a,uint32(l1))
*_i64(a,uint32(c)+192)=d6
bn=int32(*_u8(a,uint32(l1)+56))
dO=bn&127
*_u8(a,uint32(c)+248)=uint8(dO)
g=l0- -64
e=c+192
d7=int64(*_u32(a,uint32(e)))
d8=int64(*_u8(a,uint32(e)+4))
L=32
d9=int64(*_u8(a,uint32(e)+5))
N=40
ea=int64(*_u8(a,uint32(e)+6))
O=48
aa=d7|d8<<(uint(L)%64)|d9<<(uint(N)%64)|ea<<(uint(O)%64)
*_i64(a,uint32(g))=aa
eb=int64(*_u32(a,uint32(e)+7))
ec=int64(*_u8(a,uint32(e)+11))
ed=int64(*_u8(a,uint32(e)+12))
ee=int64(*_u8(a,uint32(e)+13))
bq=eb|ec<<(uint(L)%64)|ed<<(uint(N)%64)|ee<<(uint(O)%64)
*_i64(a,uint32(g)+8)=bq
ef=int64(*_u32(a,uint32(e)+14))
eg=int64(*_u8(a,uint32(e)+18))
eh=int64(*_u8(a,uint32(e)+19))
ei=int64(*_u8(a,uint32(e)+20))
br=ef|eg<<(uint(L)%64)|eh<<(uint(N)%64)|ei<<(uint(O)%64)
*_i64(a,uint32(g)+16)=br
ej=int64(*_u32(a,uint32(e)+21))
ek=int64(*_u8(a,uint32(e)+25))
el=int64(*_u8(a,uint32(e)+26))
em=int64(*_u8(a,uint32(e)+27))
bs=ej|ek<<(uint(L)%64)|el<<(uint(N)%64)|em<<(uint(O)%64)
*_i64(a,uint32(g)+24)=bs
en=int64(*_u32(a,uint32(e)+28))
eo=int64(*_u8(a,uint32(e)+32))
ep=int64(*_u8(a,uint32(e)+33))
eq=int64(*_u8(a,uint32(e)+34))
bt=en|eo<<(uint(L)%64)|ep<<(uint(N)%64)|eq<<(uint(O)%64)
*_i64(a,uint32(g)+32)=bt
er=int64(*_u32(a,uint32(e)+35))
es=int64(*_u8(a,uint32(e)+39))
et=int64(*_u8(a,uint32(e)+40))
eu=int64(*_u8(a,uint32(e)+41))
bu=er|es<<(uint(L)%64)|et<<(uint(N)%64)|eu<<(uint(O)%64)
*_i64(a,uint32(g)+40)=bu
ev=int64(*_u32(a,uint32(e)+42))
ew=int64(*_u8(a,uint32(e)+46))
ex=int64(*_u8(a,uint32(e)+47))
ey=int64(*_u8(a,uint32(e)+48))
bv=ev|ew<<(uint(L)%64)|ex<<(uint(N)%64)|ey<<(uint(O)%64)
*_i64(a,uint32(g)+48)=bv
ez=int64(*_u32(a,uint32(e)+49))
eA=int64(*_u8(a,uint32(e)+53))
eB=int64(*_u8(a,uint32(e)+54))
eC=int64(*_u8(a,uint32(e)+55))
bw=ez|(eA<<(uint(L)%64)|eB<<(uint(N)%64))|eC&255<<(uint(O)%64)
*_i64(a,uint32(g)+56)=bw
P=72057594037927935
Q=1
ab=base.I64_extend_i32_u(base.B2i32(uint64(aa-P)<uint64(aa)))-Q
ac=ab+bq
ad=ab+base.I64_extend_i32_u(base.B2i32(uint64(ac)<uint64(ab)))+base.I64_extend_i32_u(base.B2i32(uint64(ac-P)<uint64(ac)))-Q
Y=63
ae=ad+br
af=ad>>(uint(Y)%64)+base.I64_extend_i32_u(base.B2i32(uint64(ae)<uint64(ad)))+base.I64_extend_i32_u(base.B2i32(uint64(ae-P)<uint64(ae)))-Q
ag=af+bs
ah=af>>(uint(Y)%64)+base.I64_extend_i32_u(base.B2i32(uint64(ag)<uint64(af)))+base.I64_extend_i32_u(base.B2i32(uint64(ag-P)<uint64(ag)))-Q
ai=ah+bt
aj=ah>>(uint(Y)%64)+base.I64_extend_i32_u(base.B2i32(uint64(ai)<uint64(ah)))+base.I64_extend_i32_u(base.B2i32(uint64(ai-72057594037927934)<uint64(ai)))-Q
ak=aj+bu
al=aj>>(uint(Y)%64)+base.I64_extend_i32_u(base.B2i32(uint64(ak)<uint64(aj)))+base.I64_extend_i32_u(base.B2i32(uint64(ak-P)<uint64(ak)))-Q
am=al+bv&P
an=al>>(uint(Y)%64)+base.I64_extend_i32_u(base.B2i32(uint64(am)<uint64(al)))+base.I64_extend_i32_u(base.B2i32(uint64(am-P)<uint64(am)))-Q
ao=an+bw
if an>>(uint(Y)%64)+base.I64_extend_i32_u(base.B2i32(uint64(ao)<uint64(an)))+base.I64_extend_i32_u(base.B2i32(uint64(ao-P)<uint64(ao)))!=Q{goto b
}
bx=0
c:dP=int32(*_u8(a,uint32(c)+248))
Fn18315(m,l0,g)
a=m.M
d=l0+128
dQ=24235376
eD= *(*int64)(unsafe.Add(a,_consts[95]))
eE= *_i64(a,uint32(l0))
R=144115188075855870
ap=eD-eE+R
*_i64(a,uint32(d))=ap
eF= *(*int64)(unsafe.Add(a,_consts[96]))
eG= *_i64(a,uint32(l0)+8)
aq=eF-eG+R
*_i64(a,uint32(d)+8)=aq
eH= *(*int64)(unsafe.Add(a,_consts[97]))
eI= *_i64(a,uint32(l0)+16)
ar=eH-eI+R
*_i64(a,uint32(d)+16)=ar
eJ= *(*int64)(unsafe.Add(a,_consts[98]))
eK= *_i64(a,uint32(l0)+24)
as=eJ-eK+R
*_i64(a,uint32(d)+24)=as
eL= *(*int64)(unsafe.Add(a,_consts[99]))
eM= *_i64(a,uint32(l0)+32)
by=eL-eM+144115188075855868
*_i64(a,uint32(d)+32)=by
eN= *(*int64)(unsafe.Add(a,_consts[100]))
eO= *_i64(a,uint32(l0)+40)
at=eN-eO+R
*_i64(a,uint32(d)+40)=at
eP= *(*int64)(unsafe.Add(a,_consts[101]))
eQ= *_i64(a,uint32(l0)+48)
au=eP-eQ+R
*_i64(a,uint32(d)+48)=au
eR= *_i64(a,uint32(l0)+56)
eS= *(*int64)(unsafe.Add(a,_consts[102]))
i=72057594037927935
j=56
bz=ar&i+int64(uint64(aq)>>(uint(j)%64))
bA=as&i+int64(uint64(ar)>>(uint(j)%64))
*_i64(a,uint32(d)+24)=int64(uint64(bz)>>(uint(j)%64))+bA&i
bB=aq&i+int64(uint64(ap)>>(uint(j)%64))
*_i64(a,uint32(d)+16)=bz&i+int64(uint64(bB)>>(uint(j)%64))
bC=au&i+int64(uint64(at)>>(uint(j)%64))
bD=eS-eR+R
bE=int64(uint64(au)>>(uint(j)%64))+bD&i
*_i64(a,uint32(d)+56)=int64(uint64(bC)>>(uint(j)%64))+bE&i
bF=int64(uint64(bD)>>(uint(j)%64))
bG=ap&i+bF
*_i64(a,uint32(d)+8)=bB&i+int64(uint64(bG)>>(uint(j)%64))
bH=int64(uint64(bE)>>(uint(j)%64))
*_i64(a,uint32(d))=bH+bG&i
bI=bF+by
bJ=at&i+int64(uint64(bI)>>(uint(j)%64))
*_i64(a,uint32(d)+48)=bC&i+int64(uint64(bJ)>>(uint(j)%64))
bK=bI&i+int64(uint64(as)>>(uint(j)%64))+bH
*_i64(a,uint32(d)+40)=bJ&i+int64(uint64(bK)>>(uint(j)%64))
*_i64(a,uint32(d)+32)=bK&i+int64(uint64(bA)>>(uint(j)%64))
b=l0+192
Fn18314(m,b,l0,39081)
a=m.M
dR=24235248
eT= *(*int64)(unsafe.Add(a,_consts[103]))
eU= *_i64(a,uint32(b))
S=144115188075855870
av=eT-eU+S
*_i64(a,uint32(b))=av
eV= *(*int64)(unsafe.Add(a,_consts[104]))
eW= *_i64(a,uint32(b)+8)
aw=eV-eW+S
*_i64(a,uint32(b)+8)=aw
eX= *(*int64)(unsafe.Add(a,_consts[105]))
eY= *_i64(a,uint32(b)+16)
ax=eX-eY+S
*_i64(a,uint32(b)+16)=ax
eZ= *(*int64)(unsafe.Add(a,_consts[106]))
e0= *_i64(a,uint32(b)+24)
ay=eZ-e0+S
*_i64(a,uint32(b)+24)=ay
e1= *(*int64)(unsafe.Add(a,_consts[107]))
e2= *_i64(a,uint32(b)+32)
bL=e1-e2+144115188075855868
*_i64(a,uint32(b)+32)=bL
e3= *(*int64)(unsafe.Add(a,_consts[108]))
e4= *_i64(a,uint32(b)+40)
az=e3-e4+S
*_i64(a,uint32(b)+40)=az
e5= *(*int64)(unsafe.Add(a,_consts[109]))
e6= *_i64(a,uint32(b)+48)
aA=e5-e6+S
*_i64(a,uint32(b)+48)=aA
e7= *_i64(a,uint32(b)+56)
e8= *(*int64)(unsafe.Add(a,_consts[110]))
k=72057594037927935
l=56
bM=ax&k+int64(uint64(aw)>>(uint(l)%64))
bN=ay&k+int64(uint64(ax)>>(uint(l)%64))
*_i64(a,uint32(b)+24)=int64(uint64(bM)>>(uint(l)%64))+bN&k
bO=aw&k+int64(uint64(av)>>(uint(l)%64))
*_i64(a,uint32(b)+16)=bM&k+int64(uint64(bO)>>(uint(l)%64))
bP=aA&k+int64(uint64(az)>>(uint(l)%64))
bQ=e8-e7+S
bR=int64(uint64(aA)>>(uint(l)%64))+bQ&k
*_i64(a,uint32(b)+56)=int64(uint64(bP)>>(uint(l)%64))+bR&k
bS=int64(uint64(bQ)>>(uint(l)%64))
bT=av&k+bS
*_i64(a,uint32(b)+8)=bO&k+int64(uint64(bT)>>(uint(l)%64))
bU=int64(uint64(bR)>>(uint(l)%64))
*_i64(a,uint32(b))=bU+bT&k
bV=bS+bL
bW=az&k+int64(uint64(bV)>>(uint(l)%64))
*_i64(a,uint32(b)+48)=bP&k+int64(uint64(bW)>>(uint(l)%64))
bX=bV&k+int64(uint64(ay)>>(uint(l)%64))+bU
*_i64(a,uint32(b)+40)=bW&k+int64(uint64(bX)>>(uint(l)%64))
*_i64(a,uint32(b)+32)=bX&k+int64(uint64(bN)>>(uint(l)%64))
dS=24235376
e9= *(*int64)(unsafe.Add(a,_consts[95]))
fa= *_i64(a,uint32(b))
T=144115188075855870
aB=e9-fa+T
*_i64(a,uint32(b))=aB
fb= *(*int64)(unsafe.Add(a,_consts[96]))
fc= *_i64(a,uint32(b)+8)
aC=fb-fc+T
*_i64(a,uint32(b)+8)=aC
fd= *(*int64)(unsafe.Add(a,_consts[97]))
fe= *_i64(a,uint32(b)+16)
aD=fd-fe+T
*_i64(a,uint32(b)+16)=aD
ff= *(*int64)(unsafe.Add(a,_consts[98]))
fg= *_i64(a,uint32(b)+24)
aE=ff-fg+T
*_i64(a,uint32(b)+24)=aE
fh= *(*int64)(unsafe.Add(a,_consts[99]))
fi= *_i64(a,uint32(b)+32)
bY=fh-fi+144115188075855868
*_i64(a,uint32(b)+32)=bY
fj= *(*int64)(unsafe.Add(a,_consts[100]))
fk= *_i64(a,uint32(b)+40)
aF=fj-fk+T
*_i64(a,uint32(b)+40)=aF
fl= *(*int64)(unsafe.Add(a,_consts[101]))
fm= *_i64(a,uint32(b)+48)
aG=fl-fm+T
*_i64(a,uint32(b)+48)=aG
fn= *_i64(a,uint32(b)+56)
fo= *(*int64)(unsafe.Add(a,_consts[102]))
n=72057594037927935
o=56
bZ=aD&n+int64(uint64(aC)>>(uint(o)%64))
b0=aE&n+int64(uint64(aD)>>(uint(o)%64))
*_i64(a,uint32(b)+24)=int64(uint64(bZ)>>(uint(o)%64))+b0&n
b1=aC&n+int64(uint64(aB)>>(uint(o)%64))
*_i64(a,uint32(b)+16)=bZ&n+int64(uint64(b1)>>(uint(o)%64))
b2=aG&n+int64(uint64(aF)>>(uint(o)%64))
b3=fo-fn+T
b4=int64(uint64(aG)>>(uint(o)%64))+b3&n
*_i64(a,uint32(b)+56)=int64(uint64(b2)>>(uint(o)%64))+b4&n
b5=int64(uint64(b3)>>(uint(o)%64))
b6=aB&n+b5
*_i64(a,uint32(b)+8)=b1&n+int64(uint64(b6)>>(uint(o)%64))
b7=int64(uint64(b4)>>(uint(o)%64))
*_i64(a,uint32(b))=b7+b6&n
b8=b5+bY
b9=aF&n+int64(uint64(b8)>>(uint(o)%64))
*_i64(a,uint32(b)+48)=b2&n+int64(uint64(b9)>>(uint(o)%64))
ca=b8&n+int64(uint64(aE)>>(uint(o)%64))+b7
*_i64(a,uint32(b)+40)=b9&n+int64(uint64(ca)>>(uint(o)%64))
*_i64(a,uint32(b)+32)=ca&n+int64(uint64(b0)>>(uint(o)%64))
Fn18313(m,l0,d,b)
a=m.M
fp=Fn18323(m,b,l0)
a=m.M
Fn18313(m,l0,b,d)
a=m.M
dT=m.G0
bo= -64
G=dT+bo
m.G0=G
fq= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(G)+56)=fq
fr= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(G)+48)=fr
fs= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(G)+40)=fs
ft= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(G)+32)=ft
fu= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(G)+24)=fu
fv= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(G)+16)=fv
fw= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(G)+8)=fw
fx= *_i64(a,uint32(l0))
*_i64(a,uint32(G))=fx
Fn18317(m,G)
a=m.M
fy= *_i64(a,uint32(G))
m.G0=G-bo
E=c+256
dU=24235248
fz= *(*int64)(unsafe.Add(a,_consts[103]))
fA= *_i64(a,uint32(l0))
U=144115188075855870
aH=fz-fA+U
*_i64(a,uint32(E))=aH
fB= *(*int64)(unsafe.Add(a,_consts[104]))
fC= *_i64(a,uint32(l0)+8)
aI=fB-fC+U
*_i64(a,uint32(E)+8)=aI
fD= *(*int64)(unsafe.Add(a,_consts[105]))
fE= *_i64(a,uint32(l0)+16)
aJ=fD-fE+U
*_i64(a,uint32(E)+16)=aJ
fF= *(*int64)(unsafe.Add(a,_consts[106]))
fG= *_i64(a,uint32(l0)+24)
aK=fF-fG+U
*_i64(a,uint32(E)+24)=aK
fH= *(*int64)(unsafe.Add(a,_consts[107]))
fI= *_i64(a,uint32(l0)+32)
cb=fH-fI+144115188075855868
*_i64(a,uint32(E)+32)=cb
fJ= *(*int64)(unsafe.Add(a,_consts[108]))
fK= *_i64(a,uint32(l0)+40)
aL=fJ-fK+U
*_i64(a,uint32(E)+40)=aL
fL= *(*int64)(unsafe.Add(a,_consts[109]))
fM= *_i64(a,uint32(l0)+48)
aM=fL-fM+U
*_i64(a,uint32(E)+48)=aM
fN= *_i64(a,uint32(l0)+56)
fO= *(*int64)(unsafe.Add(a,_consts[110]))
p=72057594037927935
q=56
cc=aJ&p+int64(uint64(aI)>>(uint(q)%64))
cd=aK&p+int64(uint64(aJ)>>(uint(q)%64))
*_i64(a,uint32(E)+24)=int64(uint64(cc)>>(uint(q)%64))+cd&p
ce=aI&p+int64(uint64(aH)>>(uint(q)%64))
*_i64(a,uint32(E)+16)=cc&p+int64(uint64(ce)>>(uint(q)%64))
cf=aM&p+int64(uint64(aL)>>(uint(q)%64))
cg=fO-fN+U
ch=int64(uint64(aM)>>(uint(q)%64))+cg&p
*_i64(a,uint32(E)+56)=int64(uint64(cf)>>(uint(q)%64))+ch&p
ci=int64(uint64(cg)>>(uint(q)%64))
cj=aH&p+ci
*_i64(a,uint32(E)+8)=ce&p+int64(uint64(cj)>>(uint(q)%64))
ck=int64(uint64(ch)>>(uint(q)%64))
*_i64(a,uint32(E))=ck+cj&p
cl=ci+cb
cm=aL&p+int64(uint64(cl)>>(uint(q)%64))
*_i64(a,uint32(E)+48)=cf&p+int64(uint64(cm)>>(uint(q)%64))
cn=cl&p+int64(uint64(aK)>>(uint(q)%64))+ck
*_i64(a,uint32(E)+40)=cm&p+int64(uint64(cn)>>(uint(q)%64))
*_i64(a,uint32(E)+32)=cn&p+int64(uint64(cd)>>(uint(q)%64))
fP= *_i64(a,uint32(l0))
fQ= *_i64(a,uint32(c)+256)
h=0-fy&1^(base.I64_extend_i32_u(bn)-128)>>63
r=h^ -1
*_i64(a,uint32(c)+128)=r
*_i64(a,uint32(c)+128)=h
*_i64(a,uint32(l0))=fP&h|fQ&r
fR= *_i64(a,uint32(l0)+8)
fS= *_i64(a,uint32(c)+264)
*_i64(a,uint32(c)+128)=r
*_i64(a,uint32(c)+128)=h
*_i64(a,uint32(l0)+8)=fR&h|fS&r
fT= *_i64(a,uint32(l0)+16)
fU= *_i64(a,uint32(c)+272)
*_i64(a,uint32(c)+128)=r
*_i64(a,uint32(c)+128)=h
*_i64(a,uint32(l0)+16)=fT&h|fU&r
fV= *_i64(a,uint32(l0)+24)
fW= *_i64(a,uint32(c)+280)
*_i64(a,uint32(c)+128)=r
*_i64(a,uint32(c)+128)=h
*_i64(a,uint32(l0)+24)=fV&h|fW&r
fX= *_i64(a,uint32(l0)+32)
fY= *_i64(a,uint32(c)+288)
*_i64(a,uint32(c)+128)=r
*_i64(a,uint32(c)+128)=h
*_i64(a,uint32(l0)+32)=fX&h|fY&r
fZ= *_i64(a,uint32(l0)+40)
f0= *_i64(a,uint32(c)+296)
*_i64(a,uint32(c)+128)=r
*_i64(a,uint32(c)+128)=h
*_i64(a,uint32(l0)+40)=fZ&h|f0&r
f1= *_i64(a,uint32(l0)+48)
f2= *_i64(a,uint32(c)+304)
*_i64(a,uint32(c)+128)=r
*_i64(a,uint32(c)+128)=h
*_i64(a,uint32(l0)+48)=f1&h|f2&r
f3= *_i64(a,uint32(l0)+56)
f4= *_i64(a,uint32(c)+312)
*_i64(a,uint32(c)+128)=r
*_i64(a,uint32(c)+128)=h
*_i64(a,uint32(l0)+56)=f3&h|f4&r
f5= *(*int64)(unsafe.Add(a,_consts[102]))
*_i64(a,uint32(l0)+184)=f5
f6= *(*int64)(unsafe.Add(a,_consts[101]))
*_i64(a,uint32(l0)+176)=f6
f7= *(*int64)(unsafe.Add(a,_consts[100]))
*_i64(a,uint32(l0)+168)=f7
f8= *(*int64)(unsafe.Add(a,_consts[99]))
*_i64(a,uint32(l0)+160)=f8
f9= *(*int64)(unsafe.Add(a,_consts[98]))
*_i64(a,uint32(l0)+152)=f9
ga= *(*int64)(unsafe.Add(a,_consts[97]))
*_i64(a,uint32(l0)+144)=ga
gb= *(*int64)(unsafe.Add(a,_consts[96]))
*_i64(a,uint32(l0)+136)=gb
gc= *(*int64)(unsafe.Add(a,_consts[95]))
*_i64(a,uint32(l0)+128)=gc
H=c- -64
Fn18315(m,H,l0)
a=m.M
I=c+256
Fn18315(m,I,g)
a=m.M
gd= *_i64(a,uint32(I))
ge= *_i64(a,uint32(H))
aN=gd+ge
*_i64(a,uint32(c))=aN
gf= *_i64(a,uint32(I)+8)
gg= *_i64(a,uint32(H)+8)
aO=gf+gg
*_i64(a,uint32(c)+8)=aO
gh= *_i64(a,uint32(I)+16)
gi= *_i64(a,uint32(H)+16)
aP=gh+gi
*_i64(a,uint32(c)+16)=aP
gj= *_i64(a,uint32(I)+24)
gk= *_i64(a,uint32(H)+24)
aQ=gj+gk
*_i64(a,uint32(c)+24)=aQ
gl= *_i64(a,uint32(I)+32)
gm= *_i64(a,uint32(H)+32)
co=gl+gm
*_i64(a,uint32(c)+32)=co
gn= *_i64(a,uint32(I)+40)
gp= *_i64(a,uint32(H)+40)
aR=gn+gp
*_i64(a,uint32(c)+40)=aR
gq= *_i64(a,uint32(I)+48)
gr= *_i64(a,uint32(H)+48)
aS=gq+gr
*_i64(a,uint32(c)+48)=aS
gs= *_i64(a,uint32(I)+56)
gt= *_i64(a,uint32(H)+56)
s=72057594037927935
t=56
cp=aP&s+int64(uint64(aO)>>(uint(t)%64))
cq=aQ&s+int64(uint64(aP)>>(uint(t)%64))
*_i64(a,uint32(c)+24)=int64(uint64(cp)>>(uint(t)%64))+cq&s
cr=aO&s+int64(uint64(aN)>>(uint(t)%64))
*_i64(a,uint32(c)+16)=cp&s+int64(uint64(cr)>>(uint(t)%64))
cs=aS&s+int64(uint64(aR)>>(uint(t)%64))
ct=gs+gt
cu=int64(uint64(aS)>>(uint(t)%64))+ct&s
*_i64(a,uint32(c)+56)=int64(uint64(cs)>>(uint(t)%64))+cu&s
cv=int64(uint64(ct)>>(uint(t)%64))
cw=aN&s+cv
*_i64(a,uint32(c)+8)=cr&s+int64(uint64(cw)>>(uint(t)%64))
cx=int64(uint64(cu)>>(uint(t)%64))
*_i64(a,uint32(c))=cx+cw&s
cy=cv+co
cz=aR&s+int64(uint64(cy)>>(uint(t)%64))
*_i64(a,uint32(c)+48)=cs&s+int64(uint64(cz)>>(uint(t)%64))
cA=cy&s+int64(uint64(aQ)>>(uint(t)%64))+cx
*_i64(a,uint32(c)+40)=cz&s+int64(uint64(cA)>>(uint(t)%64))
*_i64(a,uint32(c)+32)=cA&s+int64(uint64(cq)>>(uint(t)%64))
gu= *_i64(a,uint32(l0))
gv= *_i64(a,uint32(g))
aT=gu+gv
*_i64(a,uint32(b))=aT
gw= *_i64(a,uint32(l0)+8)
gx= *_i64(a,uint32(g)+8)
aU=gw+gx
*_i64(a,uint32(b)+8)=aU
gy= *_i64(a,uint32(l0)+16)
gz= *_i64(a,uint32(g)+16)
aV=gy+gz
*_i64(a,uint32(b)+16)=aV
gA= *_i64(a,uint32(l0)+24)
gB= *_i64(a,uint32(g)+24)
aW=gA+gB
*_i64(a,uint32(b)+24)=aW
gC= *_i64(a,uint32(l0)+32)
gD= *_i64(a,uint32(g)+32)
cB=gC+gD
*_i64(a,uint32(b)+32)=cB
gE= *_i64(a,uint32(l0)+40)
gF= *_i64(a,uint32(g)+40)
aX=gE+gF
*_i64(a,uint32(b)+40)=aX
gG= *_i64(a,uint32(l0)+48)
gH= *_i64(a,uint32(g)+48)
aY=gG+gH
*_i64(a,uint32(b)+48)=aY
gI= *_i64(a,uint32(l0)+56)
gJ= *_i64(a,uint32(g)+56)
u=72057594037927935
v=56
cC=aV&u+int64(uint64(aU)>>(uint(v)%64))
cD=aW&u+int64(uint64(aV)>>(uint(v)%64))
*_i64(a,uint32(b)+24)=int64(uint64(cC)>>(uint(v)%64))+cD&u
cE=aU&u+int64(uint64(aT)>>(uint(v)%64))
*_i64(a,uint32(b)+16)=cC&u+int64(uint64(cE)>>(uint(v)%64))
cF=aY&u+int64(uint64(aX)>>(uint(v)%64))
cG=gI+gJ
cH=int64(uint64(aY)>>(uint(v)%64))+cG&u
*_i64(a,uint32(b)+56)=int64(uint64(cF)>>(uint(v)%64))+cH&u
cI=int64(uint64(cG)>>(uint(v)%64))
cJ=aT&u+cI
*_i64(a,uint32(b)+8)=cE&u+int64(uint64(cJ)>>(uint(v)%64))
cK=int64(uint64(cH)>>(uint(v)%64))
*_i64(a,uint32(b))=cK+cJ&u
cL=cI+cB
cM=aX&u+int64(uint64(cL)>>(uint(v)%64))
*_i64(a,uint32(b)+48)=cF&u+int64(uint64(cM)>>(uint(v)%64))
cN=cL&u+int64(uint64(aW)>>(uint(v)%64))+cK
*_i64(a,uint32(b)+40)=cM&u+int64(uint64(cN)>>(uint(v)%64))
*_i64(a,uint32(b)+32)=cN&u+int64(uint64(cD)>>(uint(v)%64))
f=c+128
Fn18315(m,f,b)
a=m.M
gK= *_i64(a,uint32(f))
gL= *_i64(a,uint32(c))
V=144115188075855870
aZ=gK-gL+V
*_i64(a,uint32(f))=aZ
gM= *_i64(a,uint32(f)+8)
gN= *_i64(a,uint32(c)+8)
a0=gM-gN+V
*_i64(a,uint32(f)+8)=a0
gO= *_i64(a,uint32(f)+16)
gP= *_i64(a,uint32(c)+16)
a1=gO-gP+V
*_i64(a,uint32(f)+16)=a1
gQ= *_i64(a,uint32(f)+24)
gR= *_i64(a,uint32(c)+24)
a2=gQ-gR+V
*_i64(a,uint32(f)+24)=a2
gS= *_i64(a,uint32(f)+32)
gT= *_i64(a,uint32(c)+32)
cO=gS-gT+144115188075855868
*_i64(a,uint32(f)+32)=cO
gU= *_i64(a,uint32(f)+40)
gV= *_i64(a,uint32(c)+40)
a3=gU-gV+V
*_i64(a,uint32(f)+40)=a3
gW= *_i64(a,uint32(f)+48)
gX= *_i64(a,uint32(c)+48)
a4=gW-gX+V
*_i64(a,uint32(f)+48)=a4
gY= *_i64(a,uint32(c)+56)
gZ= *_i64(a,uint32(f)+56)
w=72057594037927935
x=56
cP=a1&w+int64(uint64(a0)>>(uint(x)%64))
cQ=a2&w+int64(uint64(a1)>>(uint(x)%64))
*_i64(a,uint32(f)+24)=int64(uint64(cP)>>(uint(x)%64))+cQ&w
cR=a0&w+int64(uint64(aZ)>>(uint(x)%64))
*_i64(a,uint32(f)+16)=cP&w+int64(uint64(cR)>>(uint(x)%64))
cS=a4&w+int64(uint64(a3)>>(uint(x)%64))
cT=gZ-gY+V
cU=int64(uint64(a4)>>(uint(x)%64))+cT&w
*_i64(a,uint32(f)+56)=int64(uint64(cS)>>(uint(x)%64))+cU&w
cV=int64(uint64(cT)>>(uint(x)%64))
cW=aZ&w+cV
*_i64(a,uint32(f)+8)=cR&w+int64(uint64(cW)>>(uint(x)%64))
cX=int64(uint64(cU)>>(uint(x)%64))
*_i64(a,uint32(f))=cX+cW&w
cY=cV+cO
cZ=a3&w+int64(uint64(cY)>>(uint(x)%64))
*_i64(a,uint32(f)+48)=cS&w+int64(uint64(cZ)>>(uint(x)%64))
c0=cY&w+int64(uint64(a2)>>(uint(x)%64))+cX
*_i64(a,uint32(f)+40)=cZ&w+int64(uint64(c0)>>(uint(x)%64))
*_i64(a,uint32(f)+32)=c0&w+int64(uint64(cQ)>>(uint(x)%64))
J=c+256
K=c- -64
g0= *_i64(a,uint32(J))
g1= *_i64(a,uint32(K))
W=144115188075855870
a5=g0-g1+W
*_i64(a,uint32(b))=a5
g2= *_i64(a,uint32(J)+8)
g3= *_i64(a,uint32(K)+8)
a6=g2-g3+W
*_i64(a,uint32(b)+8)=a6
g4= *_i64(a,uint32(J)+16)
g5= *_i64(a,uint32(K)+16)
a7=g4-g5+W
*_i64(a,uint32(b)+16)=a7
g6= *_i64(a,uint32(J)+24)
g7= *_i64(a,uint32(K)+24)
a8=g6-g7+W
*_i64(a,uint32(b)+24)=a8
g8= *_i64(a,uint32(J)+32)
g9= *_i64(a,uint32(K)+32)
c1=g8-g9+144115188075855868
*_i64(a,uint32(b)+32)=c1
ha= *_i64(a,uint32(J)+40)
hb= *_i64(a,uint32(K)+40)
a9=ha-hb+W
*_i64(a,uint32(b)+40)=a9
hc= *_i64(a,uint32(J)+48)
hd= *_i64(a,uint32(K)+48)
ba=hc-hd+W
*_i64(a,uint32(b)+48)=ba
he= *_i64(a,uint32(K)+56)
hf= *_i64(a,uint32(J)+56)
y=72057594037927935
z=56
c2=a7&y+int64(uint64(a6)>>(uint(z)%64))
c3=a8&y+int64(uint64(a7)>>(uint(z)%64))
*_i64(a,uint32(b)+24)=int64(uint64(c2)>>(uint(z)%64))+c3&y
c4=a6&y+int64(uint64(a5)>>(uint(z)%64))
*_i64(a,uint32(b)+16)=c2&y+int64(uint64(c4)>>(uint(z)%64))
c5=ba&y+int64(uint64(a9)>>(uint(z)%64))
c6=hf-he+W
c7=int64(uint64(ba)>>(uint(z)%64))+c6&y
*_i64(a,uint32(b)+56)=int64(uint64(c5)>>(uint(z)%64))+c7&y
c8=int64(uint64(c6)>>(uint(z)%64))
c9=a5&y+c8
*_i64(a,uint32(b)+8)=c4&y+int64(uint64(c9)>>(uint(z)%64))
da=int64(uint64(c7)>>(uint(z)%64))
*_i64(a,uint32(b))=da+c9&y
db=c8+c1
dc=a9&y+int64(uint64(db)>>(uint(z)%64))
*_i64(a,uint32(b)+48)=c5&y+int64(uint64(dc)>>(uint(z)%64))
dd=db&y+int64(uint64(a8)>>(uint(z)%64))+da
*_i64(a,uint32(b)+40)=dc&y+int64(uint64(dd)>>(uint(z)%64))
*_i64(a,uint32(b)+32)=dd&y+int64(uint64(c3)>>(uint(z)%64))
Fn18315(m,l0,d)
a=m.M
de= *_i64(a,uint32(l0))
bb=de+de
*_i64(a,uint32(d))=bb
df= *_i64(a,uint32(l0)+8)
bc=df+df
*_i64(a,uint32(d)+8)=bc
dg= *_i64(a,uint32(l0)+16)
bd=dg+dg
*_i64(a,uint32(d)+16)=bd
dh= *_i64(a,uint32(l0)+24)
be=dh+dh
*_i64(a,uint32(d)+24)=be
di= *_i64(a,uint32(l0)+32)
dj=di+di
*_i64(a,uint32(d)+32)=dj
dk= *_i64(a,uint32(l0)+40)
bf=dk+dk
*_i64(a,uint32(d)+40)=bf
dl= *_i64(a,uint32(l0)+48)
bg=dl+dl
*_i64(a,uint32(d)+48)=bg
dm= *_i64(a,uint32(l0)+56)
A=72057594037927935
B=56
dn=bd&A+int64(uint64(bc)>>(uint(B)%64))
do=be&A+int64(uint64(bd)>>(uint(B)%64))
*_i64(a,uint32(d)+24)=int64(uint64(dn)>>(uint(B)%64))+do&A
dp=bc&A+int64(uint64(bb)>>(uint(B)%64))
*_i64(a,uint32(d)+16)=dn&A+int64(uint64(dp)>>(uint(B)%64))
dq=bg&A+int64(uint64(bf)>>(uint(B)%64))
dr=dm+dm
ds=int64(uint64(bg)>>(uint(B)%64))+dr&A
*_i64(a,uint32(d)+56)=int64(uint64(dq)>>(uint(B)%64))+ds&A
dt=int64(uint64(dr)>>(uint(B)%64))
du=bb&A+dt
*_i64(a,uint32(d)+8)=dp&A+int64(uint64(du)>>(uint(B)%64))
dv=int64(uint64(ds)>>(uint(B)%64))
*_i64(a,uint32(d))=dv+du&A
dw=dt+dj
dx=bf&A+int64(uint64(dw)>>(uint(B)%64))
*_i64(a,uint32(d)+48)=dq&A+int64(uint64(dx)>>(uint(B)%64))
dy=dw&A+int64(uint64(be)>>(uint(B)%64))+dv
*_i64(a,uint32(d)+40)=dx&A+int64(uint64(dy)>>(uint(B)%64))
*_i64(a,uint32(d)+32)=dy&A+int64(uint64(do)>>(uint(B)%64))
F=c+256
hg= *_i64(a,uint32(d))
hh= *_i64(a,uint32(c))
X=144115188075855870
bh=hg-hh+X
*_i64(a,uint32(F))=bh
hi= *_i64(a,uint32(d)+8)
hj= *_i64(a,uint32(c)+8)
bi=hi-hj+X
*_i64(a,uint32(F)+8)=bi
hk= *_i64(a,uint32(d)+16)
hl= *_i64(a,uint32(c)+16)
bj=hk-hl+X
*_i64(a,uint32(F)+16)=bj
hm= *_i64(a,uint32(d)+24)
hn= *_i64(a,uint32(c)+24)
bk=hm-hn+X
*_i64(a,uint32(F)+24)=bk
ho= *_i64(a,uint32(d)+32)
hp= *_i64(a,uint32(c)+32)
dz=ho-hp+144115188075855868
*_i64(a,uint32(F)+32)=dz
hq= *_i64(a,uint32(d)+40)
hr= *_i64(a,uint32(c)+40)
bl=hq-hr+X
*_i64(a,uint32(F)+40)=bl
hs= *_i64(a,uint32(d)+48)
ht= *_i64(a,uint32(c)+48)
bm=hs-ht+X
*_i64(a,uint32(F)+48)=bm
hu= *_i64(a,uint32(c)+56)
hv= *_i64(a,uint32(d)+56)
C=72057594037927935
D=56
dA=bj&C+int64(uint64(bi)>>(uint(D)%64))
dB=bk&C+int64(uint64(bj)>>(uint(D)%64))
*_i64(a,uint32(F)+24)=int64(uint64(dA)>>(uint(D)%64))+dB&C
dC=bi&C+int64(uint64(bh)>>(uint(D)%64))
*_i64(a,uint32(F)+16)=dA&C+int64(uint64(dC)>>(uint(D)%64))
dD=bm&C+int64(uint64(bl)>>(uint(D)%64))
dE=hv-hu+X
dF=int64(uint64(bm)>>(uint(D)%64))+dE&C
*_i64(a,uint32(F)+56)=int64(uint64(dD)>>(uint(D)%64))+dF&C
dG=int64(uint64(dE)>>(uint(D)%64))
dH=bh&C+dG
*_i64(a,uint32(F)+8)=dC&C+int64(uint64(dH)>>(uint(D)%64))
dI=int64(uint64(dF)>>(uint(D)%64))
*_i64(a,uint32(F))=dI+dH&C
dJ=dG+dz
dK=bl&C+int64(uint64(dJ)>>(uint(D)%64))
*_i64(a,uint32(F)+48)=dD&C+int64(uint64(dK)>>(uint(D)%64))
dL=dJ&C+int64(uint64(bk)>>(uint(D)%64))+dI
*_i64(a,uint32(F)+40)=dK&C+int64(uint64(dL)>>(uint(D)%64))
*_i64(a,uint32(F)+32)=dL&C+int64(uint64(dB)>>(uint(D)%64))
Z=c+256
bp=c+128
Fn18313(m,l0,Z,bp)
a=m.M
Fn18313(m,d,b,Z)
a=m.M
Fn18313(m,g,b,c)
a=m.M
Fn18313(m,b,bp,c)
a=m.M
Fn18832(m,Z,64)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
Fn18832(m,c+128,64)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
Fn18832(m,c- -64,64)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
Fn18832(m,c,64)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
Fn18832(m,c+192,57)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
m.G0=c+320
if dP!=0{goto d
}
dM=bx
e:return base.I32_wrap_i64(fp&dM)
b:bx= -1
goto c
a:return 0
d:dM=0
goto e
}
func Fn19506(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,aa,b,z,L,c,ab,ac,ad,N,ae,j,k,af,ag,O int32
var P,ah,Q,ai,A,B,r,aj,ak,al,d,am,an,ao,ap,aq int32
var ar,C,as,h,at,au,av,aw,s,ax,D,t,ay,az,aA,l int32
var aB,R,S,n,u,aC,aD,aE,aF,aG,aH,aI,aJ,T,aK,aL int32
var aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1 int32
var E,a2,a3,a4,a5,a6,o,a7,a8,a9,F,ba,bb,bc,bd,i int32
var G,be,v,bf,bg,bh,w,x,bi,bj,bk,H,bl,bm,bn,I int32
var bo,J,y,bp,bq,br,p,q,bs,bt,bu,bv,bw,bx,by,U int32
var bz,bA,bB,K,bC,bD,bE,bF,bG,V,W,bH,X,bI,bJ,Y int32
var bK,e,f,bL,Z int32
_,_,_,_,_,_,_=aF,aN,aR,aV,aX,a2,bk
g=0
aa=m.G0
b=aa-448
m.G0=b
if l2==g{goto m
}
*_i32(a,uint32(b)+212)=l1
if l1==1{goto n
}
if l1!=2{goto o
}
z=8685424
L=b+236
p: *_i32(a,uint32(L))=l2
*_i32(a,uint32(b)+216)=b+224
c=Fn17400(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if c==0{goto q
}
j= *_i32(a,uint32(l0)+12)
k=Fn19820(m,l2,l4,l5,b+220)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b)+220)
if ag==0{goto c
}
O=0
*_i32(a,uint32(b)+220)=O
P= *_i32(a,uint32(j)+4)
if P==O{goto r
}
ah= *_i32(a,uint32(P))
Q=ah
s:if Q<=0{e=g
f=c
goto b
}
ai=base.B2i32(l1!=2)
t:A= *_i32(a,uint32(j)+4)
B= *_i32(a,uint32(b)+220)
r=0
if A==r{d=r
goto d
}
if B<0{d=r
goto d
}
aj= *_i32(a,uint32(A))
if aj<=B{d=r
goto d
}
ak= *_i32(a,uint32(A)+4)
al= *_i32(a,uint32(ak+B<<2))
d=al
d:am= *_i32(a,uint32(d))
an=Fn37997(m,am)
a=m.M
ao=Fn17402(m,c,an+17)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto u
}
h=0
if l1!=2{n=h
u=h
goto h
}
at= *_i32(a,uint32(d)+8)
if at==0{goto v
}
*_i32(a,uint32(b)+204)=k
au= *_i32(a,uint32(j)+8)
av= *_i32(a,uint32(au))
if base.B2i32(av==1)==0{goto c
}
aw= *_i32(a,uint32(d)+8)
s=Fn19446(m,aw,b+204)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if s<0{goto w
}
D= *_i32(a,uint32(d)+8)
t=0
if D==t{l=t
goto e
}
if s<0{l=t
goto e
}
ay= *_i32(a,uint32(D))
if ay<=s{l=t
goto e
}
az= *_i32(a,uint32(D)+4)
aA= *_i32(a,uint32(az+s<<2))
l=aA
e:aB= *_i32(a,uint32(l)+4)
R=aB
S=l
x:n=R
u=S
h:aC= *_i32(a,uint32(c)+8)
aD= *_i32(a,uint32(c)+4)
aE= *_i32(a,uint32(d))
*_i32(a,uint32(b+48))=n
*_i32(a,uint32(b)+44)=z
*_i32(a,uint32(b)+40)=k
*_i32(a,uint32(b)+36)=47
*_i32(a,uint32(b)+32)=aE
aF=Fn17239(m,aD,aC,9091721,b+32)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(c)+4)
aI=Fn14105(m,aH,b+56)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if 0<=aI{goto y
}
o=n
z:if o<=0{goto i
}
a7= *_i32(a,uint32(l0)+16)
a8= *_i32(a,uint32(a7)+80)
a9=Fn19030(m,a8)
a=m.M
if a9==0{goto c
}
F= *_i32(a,uint32(l0)+16)
ba= *_i32(a,uint32(F)+4)
if ba!=0{goto A
}
bd= *_i32(a,uint32(F)+8)
i=bd
B:if i!=0{goto C
}
x=0
D:bi= *_i32(a,uint32(l0)+16)
bj= *_i32(a,uint32(bi)+80)
bk=Fn19030(m,bj)
a=m.M
if ai==0{goto E
}
F:if x==0{goto i
}
bD= *_i32(a,uint32(x))
*_i32(a,uint32(l3))=bD
bE= *_i32(a,uint32(x)+4)
*_i32(a,uint32(l3)+4)=bE
Fn17914(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
e=1
f=c
b:Fn17401(m,f)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Z=e
G:m.G0=b+448
return Z
m:Z=g
goto G
o:Fn17928(m)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Fn17929(m,9124096,250,8429651)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
Y=0
Fn17930(m,11,112,Y,Y)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
e=g
f=g
goto b
n:z=9844351
L=b+264
goto p
a:return 0
q:Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9124096,255,8429651)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
N=0
Fn17930(m,11,524295,N,N)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e=g
f=0
goto b
c:e=0
f=c
goto b
r:Q= -1
goto s
u:Fn17928(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17929(m,9124096,271,8429651)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
C=0
Fn17930(m,11,524295,C,C)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
e=C
f=c
goto b
v:n=h
u=h
goto h
w:R=h
S=h
goto x
y:T=n
H:aK= *_i32(a,uint32(c)+4)
aL=Fn14104(m,aK,b+56)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if 0<=aL{goto I
}
J:aZ= *_i32(a,uint32(c)+8)
a0= *_i32(a,uint32(c)+4)
a1= *_i32(a,uint32(d))
E=T+1
*_i32(a,uint32(b+16))=E
*_i32(a,uint32(b)+12)=z
*_i32(a,uint32(b)+8)=k
*_i32(a,uint32(b)+4)=47
*_i32(a,uint32(b))=a1
a2=Fn17239(m,a0,aZ,9091721,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(c)+4)
a5=Fn14105(m,a4,b+56)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if 0<=a5{T=E
goto H
}
o=E
goto z
I:aN=Fn17932(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if l1==1{goto K
}
if l1!=2{goto j
}
aT= *_i32(a,uint32(c)+4)
aU= *_i32(a,uint32(d)+4)
aV=Fn19510(m,l0,aT,aU)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
j:aX=Fn17933(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto J
K:aP= *_i32(a,uint32(c)+4)
aQ= *_i32(a,uint32(d)+4)
aR=Fn19509(m,l0,aP,aQ,l4,l5)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto j
i:bG= *_i32(a,uint32(b)+220)
V=bG+1
*_i32(a,uint32(b)+220)=V
W= *_i32(a,uint32(j)+4)
if W==0{goto L
}
bH= *_i32(a,uint32(W))
X=bH
M:if V<X{goto t
}
goto c
A:bb=Fn19856(m,F,l2)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
i=bb
goto B
C:G=Fn19446(m,i,b+212)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
v=0
if i==v{w=v
goto f
}
if G<0{w=v
goto f
}
bf= *_i32(a,uint32(i))
if bf<=G{w=v
goto f
}
bg= *_i32(a,uint32(i)+4)
bh= *_i32(a,uint32(bg+G<<2))
w=bh
f:x=w
goto D
E:H=0
bl= *_i32(a,uint32(j)+8)
bm= *_i32(a,uint32(bl))
if base.B2i32(bm==1)==0{e=H
f=c
goto b
}
if u!=0{K=u
goto k
}
*_i32(a,uint32(b)+204)=k
bn= *_i32(a,uint32(d)+8)
I=Fn19446(m,bn,b+204)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
J= *_i32(a,uint32(d)+8)
y=0
if J==y{p=y
goto g
}
if I<0{p=y
goto g
}
bp= *_i32(a,uint32(J))
if bp<=I{p=y
goto g
}
bq= *_i32(a,uint32(J)+4)
br= *_i32(a,uint32(bq+I<<2))
p=br
g:if p!=0{K=p
goto k
}
q=Fn18826(m,8,9124096,397)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if q==0{goto N
}
*_i32(a,uint32(q)+4)=o
*_i32(a,uint32(q))=k
bt= *_i32(a,uint32(d)+8)
bu=Fn19448(m,bt,q)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu==0{goto O
}
bA= *_i32(a,uint32(d)+8)
Fn19455(m,bA)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
l:goto F
k:bC= *_i32(a,uint32(K)+4)
if o<=bC{goto l
}
*_i32(a,uint32(K)+4)=o
goto l
N:e=H
f=c
goto b
O:Fn18829(m,q,9124096,407)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Fn17928(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn17929(m,9124096,408,8429651)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
U=0
Fn17930(m,11,524303,U,U)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
e=H
f=c
goto b
L:X= -1
goto M
}
func Fn21363(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,Y,w,Z,d,x,y,e,aa,z,ab,ac,ad,ae,af,ag int32
var ah,ai,A,h,aj,ak,k,al,i,p,t,am,B,an,C,c int32
var D,E,ao,F,ap,aq,ar,as,at,q,b,au,av,G,H,aw int32
var u,I,j,ax,J,K,L,N,ay,az,f,O,aA,aB,aC,aD int32
var l,aE,P,Q,v,R,aF,S,r,aG,aH,aI,aJ,T,aK,n int32
var aL,aM,aN,aO,aP,aQ,aR,U,aS,V,W,aT,aU,aV,aW,aX int32
var g,aY,X,aZ,o int32
var a0,a1,a2,a3 int64
s=0
Y= *_i32(a,uint32(l2))
w= *_i32(a,uint32(l2)+40)
Z=m.G0
d=Z-96
m.G0=d
x= *_i32(a,uint32(l0)+152)
y= *_i32(a,uint32(l0)+148)
e= *_i32(a,uint32(l0)+4)
aa= *_i32(a,uint32(e)+4)
z=aa-1457
if 2<uint32(z){o=s
goto c
}
if y==0{goto i
}
af= *_i32(a,uint32(z<<2)+uint32(_consts[111]))
if w==0{goto j
}
A=w
h=x
k:aj= *_i32(a,uint32(e))
ak= *_i32(a,uint32(af)+4)
k=Fn21467(m,aj,ak,8452211,A)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if k==0{o=s
goto c
}
i= *_i32(a,uint32(k))
if i==0{goto f
}
if h!=0{goto f
}
p=i
t=k+8
l:am= *_i32(a,uint32(p)+24)
if am!=0{goto m
}
c=p
D=p+24
n:E= *_i32(a,uint32(c)+36)
if E!=0{goto o
}
p:F= *_i32(a,uint32(c)+44)
if F==0{goto g
}
ap= *_i32(a,uint32(e)+52)
if F==ap{goto g
}
d:Fn17928(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17929(m,9123696,333,8411724)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(e))
*_i32(a,uint32(d)+16)=as
Fn17930(m,57,245,8543421,d+16)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
g=0
b:Fn18829(m,k,9123696,407)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
X=g
q:Fn18829(m,X,9123696,409)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
o=0
c:m.G0=d+96
return o
i:Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9123696,306,8411724)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(e))
*_i32(a,uint32(d))=ad
Fn17930(m,57,221,8954371,d)
a=m.M
ae=m.ExcPending
if ae==0{o=s
goto c
}
a:return 0
j:ag= *_i32(a,uint32(l0)+156)
ah=Fn22821(m,Y,8543189,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
A=ah
h=ag<<30>>31&x
goto k
g:q= *_i32(a,uint32(c)+4)
if l1==0{goto r
}
b=Fn18826(m,q,9123696,345)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if b==0{goto s
}
av= *_i32(a,uint32(c)+8)
switch av{case 0:goto t
default:case 2:goto u
case 4:j=b
goto e
}
Fn17928(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn17929(m,9123696,358,8411724)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(e))
*_i32(a,uint32(d)+32)=aW
Fn17930(m,57,786691,8415159,d+32)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
g=b
goto b
f:if i==0{goto d
}
an= *_i32(a,uint32(i)+24)
C=32
if an|C!=C{goto d
}
c=i
D=i+24
goto n
m:B= *_i32(a,uint32(t))
if B!=0{p=B
t=t+8
goto l
}
goto d
o:ao= *_i32(a,uint32(e)+48)
if E!=ao{goto d
}
goto p
h:Fn18829(m,k,9123696,407)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if q==0{X=W
goto q
}
o=q
goto c
r:W=0
goto h
s:g=0
goto b
e:ax= *_i32(a,uint32(D))
if ax!=0{goto v
}
l=j
w:aE= *_i32(a,uint32(c)+36)
if aE!=0{goto x
}
n=l
y:aL= *_i32(a,uint32(c)+44)
if aL!=0{goto z
}
V=n
A:if V!=b+q{g=b
goto b
}
*_i32(a,uint32(l1))=b
W=b
goto h
t:u= *_i32(a,uint32(c)+12)
I=8
*_i32(a,uint32(b))=int32(uint32((u^base.I32_rotr(u,int32(16)))&-16711936)>>(uint(I)%32))^base.I32_rotr(u,I)
j=b+4
goto e
u:G=int32(*_u16(a,uint32(c)+12))
H=8
aw=G<<(uint(H)%32)|int32(uint32(G)>>(uint(H)%32))
*_u16(a,uint32(b))=uint16(aw)
j=b+2
goto e
v:J=j+2
K= *_i32(a,uint32(c)+20)
if J!=b+K{goto B
}
L=int32(*_u16(a,uint32(c)+16))
N=8
ay=L<<(uint(N)%32)|int32(uint32(L)>>(uint(N)%32))
*_u16(a,uint32(j))=uint16(ay)
az= *_i32(a,uint32(c)+20)
f=J
O=az
C:if b+O!=f{goto D
}
a0= *_i64(a,uint32(h)+24)
*_i64(a,uint32(f)+24)=a0
a1= *_i64(a,uint32(h)+16)
*_i64(a,uint32(f)+16)=a1
a2= *_i64(a,uint32(h)+8)
*_i64(a,uint32(f)+8)=a2
a3= *_i64(a,uint32(h))
*_i64(a,uint32(f))=a3
l=f+32
goto w
B:f=j
O=K
goto C
D:Fn17928(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn17929(m,9123696,371,8411724)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(e))
*_i32(a,uint32(d)+80)=aC
Fn17930(m,57,786691,8415159,d+80)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
g=b
goto b
x:P=l+4
Q= *_i32(a,uint32(c)+32)
if P!=b+Q{goto E
}
v= *_i32(a,uint32(c)+28)
R=8
*_i32(a,uint32(l))=int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(R)%32))^base.I32_rotr(v,R)
aF= *_i32(a,uint32(c)+32)
S=aF
r=P
F:if b+S!=r{goto G
}
T= *_i32(a,uint32(e)+48)
if T!=0{goto H
}
I:aK= *_i32(a,uint32(e)+48)
n=r+aK
goto y
E:S=Q
r=l
goto F
G:Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9123696,382,8411724)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(e))
*_i32(a,uint32(d)+64)=aI
Fn17930(m,57,786691,8415159,d- -64)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
g=b
goto b
H:base.MemoryCopy(m,r,y,T)
goto I
z:aM= *_i32(a,uint32(c)+40)
if b+aM!=n{goto J
}
aR= *_i32(a,uint32(l0)+144)
U= *_i32(a,uint32(e)+52)
if U!=0{goto K
}
L:aS= *_i32(a,uint32(e)+52)
V=n+aS
goto A
J:Fn17928(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn17929(m,9123696,393,8411724)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(e))
*_i32(a,uint32(d)+48)=aP
Fn17930(m,57,786691,8415159,d+48)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
g=b
goto b
K:base.MemoryCopy(m,n,aR,U)
goto L
}
func Fn21641(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,X,b,Y,Z,aa,ab,ac,B,ad,p,C,D,E,ae,af int32
var ag,t,ah,ai,aj,ak,F,al,am,u,an,G,ao,q,H,I int32
var J,K,v,ap,L,N,O,c,P,Q,aq,ar,l,n,w,as int32
var at,au,av,aw,x,ax,ay,az,aA,aB,aC,aD,r,aE,aF,aG int32
var R,S,aH,h,aI,aJ,i,aK,T,aL,y,d,s,j,o,aM int32
var aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,U,V,aX,f,g,aY int32
var aZ,z,A,a0,a1,e int32
var W,a2,a3,a4,a5 int64
k=0
X=m.G0
b=X-96
m.G0=b
Y=Fn21642(m,l0,l3)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{e=k
goto b
}
aa= *_i32(a,uint32(l0)+16)
if aa==0{goto k
}
p= *_i32(a,uint32(l0+8))
C= *_i32(a,uint32(l0)+4)
if C!=0{goto l
}
if p==0{goto m
}
ay= *_i32(a,uint32(l0)+16)
az= *_i32(a,uint32(l0)+20)
aA= *_i32(a,uint32(l0)+24)
aB= *_i32(a,uint32(l0)+28)
aC=Fn21643(m,p,ay,az,aA,aB,0,l1,l2)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
e=aC
b:m.G0=b+96
return e
a:return 0
k:Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9130650,467,8877547)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
B=0
Fn17930(m,57,132,B,B)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e=k
goto b
e:Fn18832(m,b,64)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn18459(m,z)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
e=A
goto b
f:aI=Fn18462(m,l,N,O,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI==0{goto n
}
i=Fn18461(m,l)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if i==0{goto h
}
if h==0{goto o
}
p: *_i32(a,uint32(b)+72)=16777216
T=Fn18460(m,l)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if T==0{goto h
}
if h!=0{goto q
}
y=b
r:d=T
s=l1
j=l2
o=2
s:aM=Fn18463(m,d,b+72,4)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{goto t
}
aO=Fn18463(m,d,ar,P)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{goto u
}
aQ=Fn18463(m,d,aq,Q)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{goto v
}
if uint32(i)<=uint32(j){goto w
}
aU=Fn18464(m,d,y,0,i)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{goto x
}
if j==0{goto i
}
base.MemoryCopy(m,s,y,j)
i:f=d
g=1
c:if h==0{z=f
A=g
goto e
}
Fn18831(m,h,n,9130650,318)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn18459(m,f)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
e=g
goto b
d:z=0
A=c
goto e
g:r=b+72
*_i64(a,uint32(r)+12)= -4294967292
*_i32(a,uint32(r)+8)=b+92
*_i32(a,uint32(r)+4)=2
*_i32(a,uint32(r))=8872313
aE= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+16)=aE
a4= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+8)=a4
a5= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b))=a5
aF=Fn18465(m,l,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF<=0{goto d
}
R= *_i32(a,uint32(b)+92)
if uint32(R)<65{h=k
goto f
}
S=Fn18827(m,R,9130650,239)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if S!=0{h=S
goto f
}
goto d
l:D= *_i32(a,uint32(C))
E=Fn18466(m,D,9324027)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if E!=0{goto y
}
ai= *_i32(a,uint32(l0)+44)
if ai!=0{goto z
}
Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9130650,499,8877547)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
u=0
Fn17930(m,57,137,u,u)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
e=u
goto b
j:J= *_i32(a,uint32(l0)+32)
if J!=0{goto A
}
B:v=Fn18827(m,q,9130650,504)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l0)+32)=v
L=0
if v==L{e=L
goto b
}
*_i32(a,uint32(l0)+36)=q
N=v
O=q
C:c=0
if uint32(l2-1073741825)<3221225472{e=c
goto b
}
P= *_i32(a,uint32(l0)+20)
if 1073741824<uint32(P){e=c
goto b
}
Q= *_i32(a,uint32(l0)+28)
if 1073741824<uint32(Q){e=c
goto b
}
aq= *_i32(a,uint32(l0)+24)
ar= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(b)+92)=n
if E!=0{h=k
goto f
}
*_i32(a,uint32(b)+16)= -1
*_i32(a,uint32(b)+12)=H
*_i32(a,uint32(b)+8)=I
*_i32(a,uint32(b)+4)=5
*_i32(a,uint32(b))=8773234
w=b+72
*_i32(a,uint32(w)+16)=0
W=0
*_i64(a,uint32(w)+8)=W
*_i64(a,uint32(w))=W
as= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+36)=as
a2= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+28)=a2
a3= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+20)=a3
at=Fn18465(m,l,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto d
}
if n==0{goto D
}
if l2==n{goto g
}
switch n-20{case 0,8,12,28,44:goto g
default:goto d
}
E:G=Fn18082(m,p)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if G<=0{e=0
goto b
}
q=G
H=k
I=k
goto j
y:if p!=0{goto E
}
Fn17928(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn17929(m,9130650,484,8877547)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
t=0
Fn17930(m,57,129,t,t)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
e=t
goto b
z:aj=Fn18466(m,D,9369123)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto F
}
F=132
G:q=F
H=3
I=24481472
goto j
F:F=164
goto G
A:K= *_i32(a,uint32(l0)+36)
if K!=0{N=J
O=K
goto C
}
goto B
D: *_i32(a,uint32(b)+92)=l2
goto g
m:Fn17928(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17929(m,9130650,518,8877547)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
x=0
Fn17930(m,57,129,x,x)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
e=x
goto b
n:f=0
g=c
goto c
h:f=0
g=c
goto c
o:if 64<uint32(i){z=0
A=c
goto e
}
goto p
q:y=h
goto r
t:f=d
g=c
goto c
u:f=d
g=c
goto c
v:f=d
g=c
goto c
H:Fn18459(m,d)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
U=8
*_i32(a,uint32(b)+72)=int32(uint32((o^base.I32_rotr(o,int32(16)))&-16711936)>>(uint(U)%32))^base.I32_rotr(o,U)
V=Fn18460(m,l)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if V!=0{d=V
s=s+i
j=j-i
o=o+1
goto s
}
f=0
g=c
goto c
w:aS=Fn18464(m,d,s,0,j)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{goto I
}
if j!=i{goto H
}
goto i
I:f=d
g=c
goto c
x:f=d
g=c
goto c
}
func Fn23709(m*base.Module,l0 int32)int32{a:=m.M
var aM,aN,aO,c,V,W,X,r,s,Y,Z,aa,ab,i,t,aP int32
var aQ,b,G,aR,aS,u,aT,ac,v,aU,ad,H,ae,w,aV,af int32
var I,aW,aX,aY,aZ,a0,f,j,a1,ag,d,J,a2,ah,ai,aj int32
var a3,ak,a4,K,L,N,a5,a6,a7,al,am,an,a8,a9,ba,bb int32
var e,O,bc,bd,ao,be,ap,aq,l,x,p,ar,bf,P,bg,as int32
var bh,bi,bj,bk,bl,at,au,bm,bn,bo,bp,k,av,bq,g,aw int32
var y,br,bs,bt,bu,z,ax,ay,A,n,az,bv,bw,B,q,aA int32
var bx,h,aB,C,by,bz,bA,bB,D,aC,aD,E,o,aE,bC,bD int32
var Q,bE,R,S,T,aF,bF,bG,bH,aG,U,bI,F,bJ,bK,bL int32
var bM,bN,aH,bO,aI,aJ,aK,bP,aL,bQ int32
aM=int32(*_u8(a,uint32(l0)+25))
aN= *_i32(a,uint32(l0)+4)
aO= *_i32(a,uint32(l0)+16)
c=l0
V=aM
W=aN
X=aO
r=l0+28
s=l0+72
v:Y=1
Z=V&255-Y
aa= *_i32(a,uint32(r+Z<<2))
ab=int32(*_i16(a,uint32(s+Z<<(uint(Y)%32))))
i=W
t=X
w:aP= *_i32(a,uint32(i)+12)
if t<aP{goto x
}
y:aI=0
aJ= *_i32(a,uint32(i)+4)
if aJ!=0{i=aJ
t=aI
goto w
}
aK=int32(*_u8(a,uint32(c)+25))
bP=int32(*_u8(a,uint32(c)+26))
if!(uint32(bP)<=uint32(aK)){aL=aK+1
*_u8(a,uint32(c)+25)=uint8(aL)
bQ= *_i32(a,uint32(c))
V=aL
W=bQ
X=aI
goto v
}
z:return 0
x:aQ= *_i32(a,uint32(i)+24)
b=aQ+t*48
G=t
A:aR= *_i32(a,uint32(b)+20)
if aR!=aa{goto a
}
aS= *_i32(a,uint32(b)+24)
if aS!=ab{goto a
}
if base.B2i32(ab!= -2)==0{goto B
}
C:aY=int32(*_u8(a,uint32(c)+25))
if 2<=uint32(aY){goto D
}
E:f=int32(*_u16(a,uint32(b)+12))
if f&2048==0{e=f
goto b
}
j=int32(*_u8(a,uint32(c)+26))
if 10<uint32(j){e=f
goto b
}
a1= *_i32(a,uint32(b))
ag= *_i32(a,uint32(a1)+16)
if ag==0{e=f
goto b
}
d=ag
F:J= *_i32(a,uint32(d)+4)
if J&532480!=0{goto G
}
a3=int32(*_u8(a,uint32(d)))
ak=a3
H:if J&32!=0{e=f
goto b
}
if ak&255!=168{e=f
goto b
}
if j==0{goto I
}
a4= *_i32(a,uint32(d)+28)
K=r
L=s
N=0
J:a5= *_i32(a,uint32(K))
if a4==a5{goto K
}
L:al=N+1
if j!=al{K=K+4
L=L+2
N=al
goto J
}
M:an=1
a8=int32(*_u16(a,uint32(d)+32))
*_u16(a,uint32(s+j<<(uint(an)%32)))=uint16(a8)
a9=j+an
*_u8(a,uint32(c)+26)=uint8(a9)
ba= *_i32(a,uint32(d)+28)
*_i32(a,uint32(r+j<<2))=ba
bb=int32(*_u16(a,uint32(b)+12))
e=bb
b:O=e&65535
bc= *_i32(a,uint32(c)+20)
if O&bc==0{goto a
}
if O&256!=0{U=e
goto h
}
bd= *_i32(a,uint32(c)+8)
if bd==0{U=e
goto h
}
ao=int32(*_u8(a,uint32(c)+24))
be= *_i32(a,uint32(i))
ap= *_i32(a,uint32(be))
if O&1!=0{goto N
}
q= *_i32(a,uint32(b))
aA=base.I32_extend8_s(ao)
bx= *_i32(a,uint32(q)+12)
h=Fn23572(m,bx)
a=m.M
aB= *_i32(a,uint32(q)+16)
if aB!=0{goto O
}
by=int32(*_u8(a,uint32(q)+5))
if by&16!=0{goto P
}
if h!=0{E=h
goto i
}
o=1
c:if o==0{goto a
}
aE=Fn23080(m,ap,q)
a=m.M
bC=m.ExcPending
if bC!=0{goto j
}
if aE==0{goto Q
}
bD= *_i32(a,uint32(aE))
Q=bD
l:bE= *_i32(a,uint32(c)+8)
R=Q
S=bE
R:T=int32(*_u8(a,uint32(R)))
aF=int32(*_u8(a,uint32(S)))
if T==aF{goto S
}
bG=int32(*_u8(a,uint32(T)+uint32(_consts[112])))
bH=int32(*_u8(a,uint32(aF)+uint32(_consts[112])))
if bG!=bH{goto a
}
T:aG=1
R=R+aG
S=S+aG
goto R
a:aH=G+1
bO= *_i32(a,uint32(i)+12)
if aH<bO{b=b+48
G=aH
goto A
}
goto y
B:u=0
aT= *_i32(a,uint32(b))
ac= *_i32(a,uint32(aT)+12)
if ac==u{H=u
goto m
}
v=ac
U:aU=int32(*_u8(a,uint32(v)+5))
if aU&32==0{H=v
goto m
}
ad= *_i32(a,uint32(v)+12)
if ad!=0{v=ad
goto U
}
H=0
m:ae= *_i32(a,uint32(c)+12)
if ae==0{I=u
goto n
}
w=ae
V:aV=int32(*_u8(a,uint32(w)+5))
if aV&32==0{goto W
}
af= *_i32(a,uint32(w)+12)
if af!=0{w=af
goto V
}
I=u
n:aW=Fn23652(m,0,H,I,aa)
a=m.M
aX=m.ExcPending
if aX!=0{goto j
}
if aW!=0{goto a
}
goto C
W:I=w
goto n
j:return 0
D:aZ= *_i32(a,uint32(b))
a0=int32(*_u8(a,uint32(aZ)+4))
if a0&1!=0{goto a
}
goto E
G:if J&524288!=0{goto X
}
ah=int32(*_u8(a,uint32(d)))
if ah!=114{ak=ah
goto H
}
ai=d+12
Y:aj= *_i32(a,uint32(ai))
if aj!=0{d=aj
goto F
}
e=f
goto b
X:a2= *_i32(a,uint32(d)+20)
ai=a2+8
goto Y
o:if j!=am{e=f
goto b
}
goto M
I:am=0
goto o
K:a6=int32(*_u16(a,uint32(L)))
a7=int32(*_u16(a,uint32(d)+32))
if a6==a7{am=N
goto o
}
goto L
h:if U&130==0{goto g
}
bI= *_i32(a,uint32(b))
F= *_i32(a,uint32(bI)+16)
if F==0{goto g
}
bJ=int32(*_u8(a,uint32(F)))
if bJ!=168{goto g
}
bK= *_i32(a,uint32(F)+28)
bL= *_i32(a,uint32(r))
if bK!=bL{goto g
}
bM=int32(*_u16(a,uint32(F)+32))
bN=int32(*_u16(a,uint32(s)))
if bM==bN{goto a
}
g: *_i32(a,uint32(c)+4)=i
*_i32(a,uint32(c)+16)=G+1
return b
N:aq=m.G0
l=aq+ -64
m.G0=l
x= *_i32(a,uint32(b))
p= *_i32(a,uint32(x)+12)
ar=int32(*_u8(a,uint32(p)))
if ar==176{goto Z
}
P=ar
aa:if P!=177{goto ab
}
as=p
ac:bh= *_i32(a,uint32(as)+20)
bi= *_i32(a,uint32(bh))
if bi<2{k=x
goto p
}
*_i32(a,uint32(l)+16)=0
bj=54
*_u8(a,uint32(l)+12)=uint8(bj)
bk= *_i32(a,uint32(p)+20)
bl= *_i32(a,uint32(b)+28)
at=bl<<4-16
au=8
bm= *_i32(a,uint32(bk+at+au))
*_i32(a,uint32(l)+24)=bm
bn= *_i32(a,uint32(x)+20)
bo= *_i32(a,uint32(bn)+20)
bp= *_i32(a,uint32(bo+at+au))
*_i32(a,uint32(l)+28)=bp
k=aq+ -52
p:av=base.I32_extend8_s(ao&255)
bq= *_i32(a,uint32(k)+12)
g=Fn23572(m,bq)
a=m.M
aw= *_i32(a,uint32(k)+16)
if aw!=0{goto ad
}
br=int32(*_u8(a,uint32(k)+5))
if br&16!=0{goto ae
}
if g!=0{A=g
goto k
}
n=1
d:if n==0{B=0
goto q
}
az=Fn23080(m,ap,k)
a=m.M
bv=m.ExcPending
if bv!=0{goto j
}
if az==0{B=24563632
goto q
}
bw= *_i32(a,uint32(az))
B=bw
q:m.G0=l- -64
if B!=0{Q=B
goto l
}
goto a
Z:bf=int32(*_u8(a,uint32(p)+2))
P=bf
goto aa
ab:if P!=139{k=x
goto p
}
bg= *_i32(a,uint32(p)+20)
as=bg
goto ac
e:n=base.B2i32(66<av)
goto d
k:if A<66{goto af
}
if A!=66{goto e
}
n=base.B2i32(av==66)
goto d
r:if y<65{goto ag
}
ay=y
ah:A=ay|64
goto k
ad:y=Fn23572(m,aw)
a=m.M
if g<65{goto r
}
if y<65{goto r
}
if 66<uint32(g){goto e
}
if 66<uint32(y){goto e
}
n=1
goto d
ae:bs= *_i32(a,uint32(k)+20)
bt= *_i32(a,uint32(bs)+20)
bu= *_i32(a,uint32(bt)+8)
z=Fn23572(m,bu)
a=m.M
if g<65{goto s
}
if z<65{goto s
}
if 66<uint32(g){goto e
}
if 66<uint32(z){goto e
}
n=1
goto d
s:if z<65{goto ai
}
ax=z
aj:A=ax|64
goto k
ai:ax=g
goto aj
ag:ay=g
goto ah
af:n=1
goto d
f:o=base.B2i32(66<aA)
goto c
i:if E<66{goto ak
}
if E!=66{goto f
}
o=base.B2i32(aA==66)
goto c
t:if C<65{goto al
}
aD=C
am:E=aD|64
goto i
O:C=Fn23572(m,aB)
a=m.M
if h<65{goto t
}
if C<65{goto t
}
if 66<uint32(h){goto f
}
if 66<uint32(C){goto f
}
o=1
goto c
P:bz= *_i32(a,uint32(q)+20)
bA= *_i32(a,uint32(bz)+20)
bB= *_i32(a,uint32(bA)+8)
D=Fn23572(m,bB)
a=m.M
if h<65{goto u
}
if D<65{goto u
}
if 66<uint32(h){goto f
}
if 66<uint32(D){goto f
}
o=1
goto c
u:if D<65{goto an
}
aC=D
ao:E=aC|64
goto i
an:aC=h
goto ao
al:aD=h
goto am
ak:o=1
goto c
Q:Q=24563632
goto l
S:if T!=0{goto T
}
bF=int32(*_u16(a,uint32(b)+12))
U=bF
goto h
goto z
}
func Fn23766(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var g,i,j,aa,ab,ac,k,ad,ae,l,n,af,ag,ah,ai,aj int32
var o,ak,al,p,b,q,am,c,r,an,ao,s,ap,aq,t,u int32
var ar,v,h,w,x,y,as,at,au,av,aw,z,ax,ay,A,d int32
var B,az,e,C,aA,aB,D,aC,aD,E,F,aE,G,H,I,aF int32
var aG,aH,aI,J,K,aJ,aK,aL,aM,L,N,aN,aO,aP,aQ,f int32
var O,P,aR,aS,aT,aU,Q,R,aV,aW,aX,aY,S,T,U,aZ int32
var a0,a1,a2,V,W,a3,a4,a5,a6,X,Y,Z,a7,a8,a9,ba int32
g=0
if l4==g{goto g
}
i= *_i32(a,uint32(l0)+16)
j=i+5
aa= *_i32(a,uint32(l0)+8)
if uint32(aa)<=uint32(j){goto m
}
*_i32(a,uint32(l0)+16)=j
ac= *_i32(a,uint32(l0)+4)
k=ac+i
ad=int32(*(*uint8)(unsafe.Add(a,_consts[113])))
*_u8(a,uint32(k)+4)=uint8(ad)
ae= *(*int32)(unsafe.Add(a,_consts[114]))
*_i32(a,uint32(k))=ae
g:if 2<=uint32(l2){goto n
}
if l2!=0{goto e
}
f=1
h:O= *_i32(a,uint32(l0)+16)
P=O+1
aR= *_i32(a,uint32(l0)+8)
if uint32(P)<uint32(aR){goto o
}
Fn22863(m,l0,l5,1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if f!=0{goto b
}
f:Q= *_i32(a,uint32(l0)+16)
R=Q+1
aV= *_i32(a,uint32(l0)+8)
if uint32(aV)<=uint32(R){goto p
}
*_i32(a,uint32(l0)+16)=R
aX= *_i32(a,uint32(l0)+4)
aY=63
*_u8(a,uint32(aX+Q))=uint8(aY)
q:if l2==1{goto b
}
S=l2-1
r:T= *_i32(a,uint32(l0)+16)
U=T+1
aZ= *_i32(a,uint32(l0)+8)
if uint32(aZ)<=uint32(U){goto s
}
*_i32(a,uint32(l0)+16)=U
a1= *_i32(a,uint32(l0)+4)
a2=44
*_u8(a,uint32(a1+T))=uint8(a2)
t:V= *_i32(a,uint32(l0)+16)
W=V+1
a3= *_i32(a,uint32(l0)+8)
if uint32(a3)<=uint32(W){goto u
}
*_i32(a,uint32(l0)+16)=W
a5= *_i32(a,uint32(l0)+4)
a6=63
*_u8(a,uint32(a5+V))=uint8(a6)
v:X=S-1
if X!=0{S=X
goto r
}
if uint32(l2)<2{goto b
}
Y= *_i32(a,uint32(l0)+16)
Z=Y+1
a7= *_i32(a,uint32(l0)+8)
if uint32(a7)<=uint32(Z){goto w
}
*_i32(a,uint32(l0)+16)=Z
a9= *_i32(a,uint32(l0)+4)
ba=41
*_u8(a,uint32(a9+Y))=uint8(ba)
b:return
m:Fn22863(m,l0,9609263,5)
a=m.M
ab=m.ExcPending
if ab==0{goto g
}
a:return
e:aj= *_i32(a,uint32(l1)+4)
o=int32(*_u16(a,uint32(aj+l3<<1)))
switch o-65534{case 0:b=9337695
goto i
case 1:goto x
default:}
ak= *_i32(a,uint32(l1)+12)
al= *_i32(a,uint32(ak)+4)
p= *_i32(a,uint32(al+base.I32_extend16_s(o)*12))
if p==0{goto y
}
b=p
i:q= *_i32(a,uint32(l0)+16)
am=Fn37997(m,b)
a=m.M
c=am&1073741823
r=q+c
an= *_i32(a,uint32(l0)+8)
if uint32(an)<=uint32(r){t=b
u=c
goto j
}
if c==0{goto c
}
*_i32(a,uint32(l0)+16)=r
if c==0{goto c
}
ao= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,ao+q,b,c)
c:if l2==1{f=g
goto h
}
v=1
h=l3<<(uint(v)%32)+2
w=l2-v
z:x= *_i32(a,uint32(l0)+16)
y=x+1
as= *_i32(a,uint32(l0)+8)
if uint32(as)<=uint32(y){goto A
}
*_i32(a,uint32(l0)+16)=y
au= *_i32(a,uint32(l0)+4)
av=44
*_u8(a,uint32(au+x))=uint8(av)
B:aw= *_i32(a,uint32(l1)+4)
z=int32(*_u16(a,uint32(aw+h)))
switch z-65534{case 0:d=9337695
goto k
case 1:goto C
default:}
ax= *_i32(a,uint32(l1)+12)
ay= *_i32(a,uint32(ax)+4)
A= *_i32(a,uint32(ay+base.I32_extend16_s(z)*12))
if A==0{goto D
}
d=A
k:B= *_i32(a,uint32(l0)+16)
az=Fn37997(m,d)
a=m.M
e=az&1073741823
C=B+e
aA= *_i32(a,uint32(l0)+8)
if uint32(aA)<=uint32(C){E=d
F=e
goto l
}
if e==0{goto d
}
*_i32(a,uint32(l0)+16)=C
if e==0{goto d
}
aB= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,aB+B,d,e)
d:G=w-1
if G!=0{h=h+2
w=G
goto z
}
if uint32(l2)<2{f=g
goto h
}
H= *_i32(a,uint32(l0)+16)
I=H+1
aF= *_i32(a,uint32(l0)+8)
if uint32(aF)<=uint32(I){goto E
}
*_i32(a,uint32(l0)+16)=I
aH= *_i32(a,uint32(l0)+4)
aI=41
*_u8(a,uint32(aH+H))=uint8(aI)
F:J= *_i32(a,uint32(l0)+16)
K=J+1
aJ= *_i32(a,uint32(l0)+8)
if uint32(aJ)<=uint32(K){goto G
}
*_i32(a,uint32(l0)+16)=K
aL= *_i32(a,uint32(l0)+4)
aM=int32(*_u8(a,uint32(l5)))
*_u8(a,uint32(aL+J))=uint8(aM)
H:L= *_i32(a,uint32(l0)+16)
N=L+1
aN= *_i32(a,uint32(l0)+8)
if uint32(aN)<=uint32(N){goto I
}
*_i32(a,uint32(l0)+16)=N
aP= *_i32(a,uint32(l0)+4)
aQ=40
*_u8(a,uint32(aP+L))=uint8(aQ)
goto f
J: *_i32(a,uint32(l0)+16)=n
ah= *_i32(a,uint32(l0)+4)
ai=40
*_u8(a,uint32(ah+l))=uint8(ai)
goto e
n:l= *_i32(a,uint32(l0)+16)
n=l+1
af= *_i32(a,uint32(l0)+8)
if uint32(n)<uint32(af){goto J
}
Fn22863(m,l0,9560759,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto e
j:Fn22863(m,l0,t,u)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto c
y:s=0
ap= *_i32(a,uint32(l0)+16)
aq= *_i32(a,uint32(l0)+8)
if uint32(ap)<uint32(aq){goto c
}
t=s
u=s
goto j
x:b=9016641
goto i
A:Fn22863(m,l0,9510910,1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto B
l:Fn22863(m,l0,E,F)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto d
D:D=0
aC= *_i32(a,uint32(l0)+16)
aD= *_i32(a,uint32(l0)+8)
if uint32(aC)<uint32(aD){goto d
}
E=D
F=D
goto l
C:d=9016641
goto k
E:Fn22863(m,l0,9560404,1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto F
G:Fn22863(m,l0,l5,1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto H
I:Fn22863(m,l0,9560759,1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto f
o: *_i32(a,uint32(l0)+16)=P
aS= *_i32(a,uint32(l0)+4)
aT=int32(*_u8(a,uint32(l5)))
*_u8(a,uint32(aS+O))=uint8(aT)
if f==0{goto f
}
goto b
p:Fn22863(m,l0,9335841,1)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto q
s:Fn22863(m,l0,9510910,1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto t
u:Fn22863(m,l0,9335841,1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto v
w:Fn22863(m,l0,9560404,1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
return
}
func Fn23983(m*base.Module,l0 int32){a:=m.M
var p,q,x,r,y,z,b,A,B,C,D,E,F,G,H,I int32
var J,c,K,L,N,O,P,Q,R,S,T,U,d,V,W,X int32
var Y,Z,aa,ab,ac,ad,ae,s,t,e,u,v,af,f,ag,ah int32
var ai,aj,ak,al,am,an,ao,ap,aq,g,w,h,ar,as,at,au int32
var av,aw,ax,ay,az,aA,i,aB,aC,aD,aE,aF,aG,aH,aI,aJ int32
var aK,j,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,k,aV,aW,aX int32
var aY,aZ,a0,a1,a2,a3,a4,l,a5,a6,a7,a8,a9,ba,bb,bc int32
var bd,be,n,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,o,bp,bq int32
var br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG int32
var bH,bI int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=E,G,P,R,Z,ab,ak,am,av,ax,aF,aH,aP,aR,aZ,a1
_,_,_,_,_,_,_,_=a9,bb,bj,bl,bt,bv,bD,bF
if l0!=0{goto b
}
c:return
b:p= *_i32(a,uint32(l0)+76)
if p!=0{goto d
}
e:b= *_i32(a,uint32(l0)+88)
if b!=0{goto f
}
g:c= *_i32(a,uint32(l0)+8)
if c!=0{goto h
}
i:d= *_i32(a,uint32(l0)+12)
if d!=0{goto j
}
k:s= *_i32(a,uint32(l0)+16)
if 0<s{goto l
}
m:h= *_i32(a,uint32(l0)+20)
if h!=0{goto n
}
o:i= *_i32(a,uint32(l0)+32)
if i!=0{goto p
}
q:j= *_i32(a,uint32(l0)+140)
if j!=0{goto r
}
s:k= *_i32(a,uint32(l0)+144)
if k!=0{goto t
}
u:l= *_i32(a,uint32(l0)+48)
if l!=0{goto v
}
w:n= *_i32(a,uint32(l0)+52)
if n!=0{goto x
}
y:o= *_i32(a,uint32(l0)+72)
if o!=0{goto z
}
A:bz= *(*int32)(unsafe.Add(a,_consts[115]))
if bz!=0{goto B
}
C:bH= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[bH].(func(*base.Module,int32))(m,l0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto c
d:q= *_i32(a,uint32(l0)+84)
if q!=0{goto D
}
x= *_i32(a,uint32(l0)+80)
r=x+8
E:y= *_i32(a,uint32(r))
m.T0[y].(func(*base.Module,int32))(m,p)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto e
D:r=q+4
goto E
a:return
f:A= *(*int32)(unsafe.Add(a,_consts[115]))
if A!=0{goto F
}
G:I= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[I].(func(*base.Module,int32))(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto g
F:B= *(*int32)(unsafe.Add(a,_consts[117]))
C=m.T0[B].(func(*base.Module,int32)int32)(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=28166848
F= *(*int32)(unsafe.Add(a,_consts[118]))
*(*int32)(unsafe.Add(a,_consts[118]))=F-C
G=28166884
H= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=H-1
goto G
h:K= *(*int32)(unsafe.Add(a,_consts[115]))
if K!=0{goto H
}
I:T= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[T].(func(*base.Module,int32))(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto i
H:L= *(*int32)(unsafe.Add(a,_consts[117]))
N=m.T0[L].(func(*base.Module,int32)int32)(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=28166848
Q= *(*int32)(unsafe.Add(a,_consts[118]))
*(*int32)(unsafe.Add(a,_consts[118]))=Q-N
R=28166884
S= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=S-1
goto I
j:V= *(*int32)(unsafe.Add(a,_consts[115]))
if V!=0{goto J
}
K:ad= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[ad].(func(*base.Module,int32))(m,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto k
J:W= *(*int32)(unsafe.Add(a,_consts[117]))
X=m.T0[W].(func(*base.Module,int32)int32)(m,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=28166848
aa= *(*int32)(unsafe.Add(a,_consts[118]))
*(*int32)(unsafe.Add(a,_consts[118]))=aa-X
ab=28166884
ac= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=ac-1
goto K
l:t=0
e=t
u=t
v=s
L:af= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(af+e))
if f!=0{goto M
}
g=v
N:w=u+1
if w<g{e=e+4
u=w
v=g
goto L
}
goto m
M:ag= *(*int32)(unsafe.Add(a,_consts[115]))
if ag!=0{goto O
}
P:ao= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[ao].(func(*base.Module,int32))(m,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0)+16)
g=aq
goto N
O:ah= *(*int32)(unsafe.Add(a,_consts[117]))
ai=m.T0[ah].(func(*base.Module,int32)int32)(m,f)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=28166848
al= *(*int32)(unsafe.Add(a,_consts[118]))
*(*int32)(unsafe.Add(a,_consts[118]))=al-ai
am=28166884
an= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=an-1
goto P
n:ar= *(*int32)(unsafe.Add(a,_consts[115]))
if ar!=0{goto Q
}
R:az= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[az].(func(*base.Module,int32))(m,h)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto o
Q:as= *(*int32)(unsafe.Add(a,_consts[117]))
at=m.T0[as].(func(*base.Module,int32)int32)(m,h)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=28166848
aw= *(*int32)(unsafe.Add(a,_consts[118]))
*(*int32)(unsafe.Add(a,_consts[118]))=aw-at
ax=28166884
ay= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=ay-1
goto R
p:aB= *(*int32)(unsafe.Add(a,_consts[115]))
if aB!=0{goto S
}
T:aJ= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[aJ].(func(*base.Module,int32))(m,i)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto q
S:aC= *(*int32)(unsafe.Add(a,_consts[117]))
aD=m.T0[aC].(func(*base.Module,int32)int32)(m,i)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF=28166848
aG= *(*int32)(unsafe.Add(a,_consts[118]))
*(*int32)(unsafe.Add(a,_consts[118]))=aG-aD
aH=28166884
aI= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=aI-1
goto T
r:aL= *(*int32)(unsafe.Add(a,_consts[115]))
if aL!=0{goto U
}
V:aT= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[aT].(func(*base.Module,int32))(m,j)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto s
U:aM= *(*int32)(unsafe.Add(a,_consts[117]))
aN=m.T0[aM].(func(*base.Module,int32)int32)(m,j)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=28166848
aQ= *(*int32)(unsafe.Add(a,_consts[118]))
*(*int32)(unsafe.Add(a,_consts[118]))=aQ-aN
aR=28166884
aS= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=aS-1
goto V
t:aV= *(*int32)(unsafe.Add(a,_consts[115]))
if aV!=0{goto W
}
X:a3= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[a3].(func(*base.Module,int32))(m,k)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto u
W:aW= *(*int32)(unsafe.Add(a,_consts[117]))
aX=m.T0[aW].(func(*base.Module,int32)int32)(m,k)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=28166848
a0= *(*int32)(unsafe.Add(a,_consts[118]))
*(*int32)(unsafe.Add(a,_consts[118]))=a0-aX
a1=28166884
a2= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=a2-1
goto X
v:a5= *(*int32)(unsafe.Add(a,_consts[115]))
if a5!=0{goto Y
}
Z:bd= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[bd].(func(*base.Module,int32))(m,l)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto w
Y:a6= *(*int32)(unsafe.Add(a,_consts[117]))
a7=m.T0[a6].(func(*base.Module,int32)int32)(m,l)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=28166848
ba= *(*int32)(unsafe.Add(a,_consts[118]))
*(*int32)(unsafe.Add(a,_consts[118]))=ba-a7
bb=28166884
bc= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=bc-1
goto Z
x:bf= *(*int32)(unsafe.Add(a,_consts[115]))
if bf!=0{goto aa
}
ab:bn= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[bn].(func(*base.Module,int32))(m,n)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto y
aa:bg= *(*int32)(unsafe.Add(a,_consts[117]))
bh=m.T0[bg].(func(*base.Module,int32)int32)(m,n)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj=28166848
bk= *(*int32)(unsafe.Add(a,_consts[118]))
*(*int32)(unsafe.Add(a,_consts[118]))=bk-bh
bl=28166884
bm= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=bm-1
goto ab
z:bp= *(*int32)(unsafe.Add(a,_consts[115]))
if bp!=0{goto ac
}
ad:bx= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[bx].(func(*base.Module,int32))(m,o)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto A
ac:bq= *(*int32)(unsafe.Add(a,_consts[117]))
br=m.T0[bq].(func(*base.Module,int32)int32)(m,o)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt=28166848
bu= *(*int32)(unsafe.Add(a,_consts[118]))
*(*int32)(unsafe.Add(a,_consts[118]))=bu-br
bv=28166884
bw= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=bw-1
goto ad
B:bA= *(*int32)(unsafe.Add(a,_consts[117]))
bB=m.T0[bA].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD=28166848
bE= *(*int32)(unsafe.Add(a,_consts[118]))
*(*int32)(unsafe.Add(a,_consts[118]))=bE-bB
bF=28166884
bG= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=bG-1
goto C
}
func Fn24126(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var T,j,az,aA,aB,y,aC,aD,aE,U,V,z,W,aF,aG,aH int32
var X,aI,aJ,aK,b,aL,aM,h,aN,aO,aP,k,l,A,t,aQ int32
var B,C,aR,aS,Y,Z,i,D,u,aa,aT,ab,ac,aU,aV,aW int32
var ad,v,ae,af,E,F,ag,aX,G,ah,H,d,aY,aZ,a0,a1 int32
var a2,a3,a4,a5,ai,I,f,a6,a7,a8,a9,ba,bb,n,bc,bd int32
var aj,ak,e,be,bf,J,bg,K,bh,al,bi,bj,bk,L,bl,bm int32
var am,an,bn,bo,bp,bq,o,br,bs,ao,w,bt,g,N,bu,ap int32
var x,aq,O,bv,ar,bw,bx,by,P,bz,bA,as,at,bB,bC,au int32
var Q,bD,av,bE,bF,bG,R,bH,bI,aw,ax,bJ,bK,bL,bM,bN int32
var p,c,S,ay,q,r,s int64
T= *_i32(a,uint32(l1)+40)
j=l1+12
az= *_i32(a,uint32(l0))
aA= *_i32(a,uint32(az)+120)
aB= *_i32(a,uint32(l1)+28)
y= *_i32(a,uint32(l1)+16)
if aB+(l2+y)+2<aA{goto b
}
if 5<=y{goto n
}
U=y
o:V=U+l2+20
z= *_i32(a,uint32(l1)+20)
if uint32(V)<=uint32(z){goto b
}
if z!=0{goto p
}
W=64
q:p=base.I64_extend_i32_s(W)
r:if uint64(p)<uint64(base.I64_extend_i32_u(V)){p=p<<1
goto r
}
aF= *_i32(a,uint32(j))
aG=Fn22857(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG!=0{goto e
}
X=Fn22861(m,aF,p)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if X==0{goto e
}
*_i32(a,uint32(l1)+12)=X
*_u32(a,uint32(l1)+20)=uint32(p)
b:aJ= *_i32(a,uint32(l1)+24)
aK= *_i32(a,uint32(l1)+28)
b=aJ+aK
aL= *_i32(a,uint32(l1)+16)
aM= *_i32(a,uint32(l1)+8)
h=aL-aM
if uint32(h)<=127{goto s
}
if uint32(h)<=16383{goto t
}
c=base.I64_extend_i32_s(h)
if uint64(c)<=72057594037927935{goto u
}
*_u8(a,uint32(b)+8)=uint8(c)
H=base.I32_wrap_i64(c)
d=128
aY=int32(uint32(H)>>8)|d
*_u8(a,uint32(b)+7)=uint8(aY)
aZ=int32(uint32(H)>>15)|d
*_u8(a,uint32(b)+6)=uint8(aZ)
a0=int32(uint32(H)>>22)|d
*_u8(a,uint32(b)+5)=uint8(a0)
a1=base.I32_wrap_i64(int64(uint64(c)>>29))|d
*_u8(a,uint32(b)+4)=uint8(a1)
a2=base.I32_wrap_i64(int64(uint64(c)>>36))|d
*_u8(a,uint32(b)+3)=uint8(a2)
a3=base.I32_wrap_i64(int64(uint64(c)>>43))|d
*_u8(a,uint32(b)+2)=uint8(a3)
a4=base.I32_wrap_i64(int64(uint64(c)>>50))|d
*_u8(a,uint32(b)+1)=uint8(a4)
a5=base.I32_wrap_i64(int64(uint64(c)>>57))|d
*_u8(a,uint32(b))=uint8(a5)
ai=9
v:I=ai
f:if T<l2{goto w
}
f=l2
x:a6= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+8)=a6
a7= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=a7+I
a8=int32(*_u8(a,uint32(l1)+58))
if a8!=0{goto y
}
if f<=0{goto z
}
bq= *_i32(a,uint32(l1)+36)
o=0
A:br=int32(*_u8(a,uint32(o+bq)))
bs=int32(*_u8(a,uint32(l3+o)))
if br!=bs{w=o
goto g
}
ao=o+1
if f!=ao{o=ao
goto A
}
w=f
g:Fn24057(m,l0+44,j,base.I64_extend_i32_u(w))
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
g=w
c:N=l0+44
Fn24057(m,N,j,base.I64_extend_i32_s(l2)-base.I64_extend_i32_s(g))
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if l2==g{goto h
}
ap= *_i32(a,uint32(l1)+16)
x=l2-g
aq=ap+x
O= *_i32(a,uint32(l1)+20)
if uint32(aq)<=uint32(O){goto B
}
if O!=0{goto C
}
ar=64
D:r=base.I64_extend_i32_s(ar)
E:if uint64(r)<uint64(base.I64_extend_i32_u(aq)){r=r<<1
goto E
}
bw= *_i32(a,uint32(j))
bx=Fn22857(m)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx!=0{goto i
}
P=Fn22861(m,bw,r)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if P==0{goto i
}
*_i32(a,uint32(l1)+12)=P
*_u32(a,uint32(l1)+20)=uint32(r)
bA= *_i32(a,uint32(l1)+16)
as=P
at=bA
F:if x!=0{goto G
}
H:bB= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=bB+x
h:au=0
*_i32(a,uint32(l1)+40)=au
if l2==au{goto j
}
Q= *_i32(a,uint32(l1)+44)
if uint32(l2)<=uint32(Q){goto I
}
if Q!=0{goto J
}
av=64
K:s=base.I64_extend_i32_s(av)
L:if uint64(s)<uint64(base.I64_extend_i32_u(l2)){s=s<<1
goto L
}
bE= *_i32(a,uint32(l1)+36)
bF=Fn22857(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF!=0{goto k
}
R=Fn22861(m,bE,s)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if R==0{goto k
}
*_i32(a,uint32(l1)+36)=R
*_u32(a,uint32(l1)+44)=uint32(s)
bI= *_i32(a,uint32(l1)+40)
aw=R
ax=bI
M:if l2!=0{goto N
}
O:bJ= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l1)+40)=bJ+l2
j:bK=0
*_u8(a,uint32(l1)+58)=uint8(bK)
bL=1
*_u16(a,uint32(l1)+56)=uint16(bL)
bM= *_i32(a,uint32(l1)+72)
bN= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(bM))=bN
d:return
n:Fn24129(m,l0,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l0)+44)
if aD!=0{goto d
}
aE= *_i32(a,uint32(l1)+16)
U=aE
goto o
a:return
p:W=z
goto q
e: *_i32(a,uint32(l0)+44)=7
goto b
s: *_u8(a,uint32(b))=uint8(h)
I=1
goto f
t:aN=h&127
*_u8(a,uint32(b)+1)=uint8(aN)
aO=int32(uint32(h)>>7)|128
*_u8(a,uint32(b))=uint8(aO)
I=2
goto f
u:aP=m.G0
k=aP-16
S=c
l=1
A=k+3
t=0
P:aQ=base.I32_wrap_i64(S)|128
*_u8(a,uint32(t+(k+6)))=uint8(aQ)
B=1
C=t+B
ay=int64(uint64(S)>>7)
if ay!=0{S=ay
l=l+B
A=A+B
t=C
goto P
}
aR=int32(*_u8(a,uint32(k)+6))
aS=aR&127
*_u8(a,uint32(k)+6)=uint8(aS)
Y=l&3
Z=0
if 4<=uint32(l){goto Q
}
ae=t
af=Z
R:E=b+af
F=k+6+ae
ag=Y
S:aX=int32(*_u8(a,uint32(F)))
*_u8(a,uint32(E))=uint8(aX)
G=1
ah=ag-G
if ah!=0{E=E+G
F=F-G
ag=ah
goto S
}
T:ai=C
goto v
Q:i=A
D=Z
U:u=b+D
aa=3
aT=int32(*_u8(a,uint32(i+aa)))
*_u8(a,uint32(u))=uint8(aT)
ab=1
ac=2
aU=int32(*_u8(a,uint32(i+ac)))
*_u8(a,uint32(u+ab))=uint8(aU)
aV=int32(*_u8(a,uint32(i+ab)))
*_u8(a,uint32(u+ac))=uint8(aV)
aW=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(u+aa))=uint8(aW)
ad=4
v=D+ad
if l&-4!=v{i=i-ad
D=v
goto U
}
if Y==0{goto T
}
ae=v^ -1+C
af=v
goto R
w:f=T
goto x
i: *_i32(a,uint32(N))=7
goto h
l: *_i32(a,uint32(l0)+44)=7
bC= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+88)=bC
return
y:a9= *_i32(a,uint32(l1)+4)
if a9==1{goto V
}
ba= *_i32(a,uint32(l1)+40)
if ba==0{e=l2
goto m
}
if f<=0{e=1
goto m
}
bb= *_i32(a,uint32(l1)+36)
n=0
W:bc=int32(*_u8(a,uint32(n+bb)))
bd=int32(*_u8(a,uint32(l3+n)))
if bc!=bd{ak=n
goto X
}
aj=n+1
if f!=aj{n=aj
goto W
}
ak=f
X:e=ak+1
m:Fn24133(m,l0,l1)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l0)+44)
if bf!=0{goto d
}
J=0
*_i32(a,uint32(l1)+80)=J
if e==J{goto Y
}
K= *_i32(a,uint32(l1)+84)
if uint32(e)<=uint32(K){goto Z
}
if K!=0{goto aa
}
al=64
ab:q=base.I64_extend_i32_s(al)
ac:if uint64(q)<uint64(base.I64_extend_i32_u(e)){q=q<<1
goto ac
}
bi= *_i32(a,uint32(l1)+76)
bj=Fn22857(m)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj!=0{goto l
}
L=Fn22861(m,bi,q)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if L==0{goto l
}
*_i32(a,uint32(l1)+76)=L
*_u32(a,uint32(l1)+84)=uint32(q)
bm= *_i32(a,uint32(l1)+80)
am=L
an=bm
ad:if e!=0{goto ae
}
af:bn= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+88)=bn
bo= *_i32(a,uint32(l1)+80)
*_i32(a,uint32(l1)+80)=bo+e
bp= *_i32(a,uint32(l0)+44)
if bp!=0{goto d
}
g=0
goto c
V:g=0
goto c
Y:bg= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+88)=bg
g=J
goto c
Z:bh= *_i32(a,uint32(l1)+76)
am=bh
an=0
goto ad
aa:al=K
goto ab
ae:base.MemoryCopy(m,am+an,l3,e)
goto af
z:w=0
goto g
B:bv= *_i32(a,uint32(j))
as=bv
at=ap
goto F
C:ar=O
goto D
G:base.MemoryCopy(m,as+at,l3+g,x)
goto H
k: *_i32(a,uint32(N))=7
goto j
I:bD= *_i32(a,uint32(l1)+36)
aw=bD
ax=0
goto M
J:av=Q
goto K
N:base.MemoryCopy(m,aw+ax,l3,l2)
goto O
}
func Fn24187(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var cl,cm,cn,i,a7,a8,a9,aa,ba,ab,bb,bc,j,ac,F,G int32
var H,bd,be,ad,I,bf,bg,bh,bi,o,ae,af,bj,bk,bl,g int32
var J,ag,bm,bn,bo,x,ah,ai,bp,bq,aj,K,co,L,ak,al int32
var am,br,bs,bt,bu,bv,p,cp,bw,cq,an,ao,bx,ap,N,cr int32
var aq,ar,as,cs,by,at,bz,bA,bB,bC,c,au,b,n,av,O int32
var y,k,z,bD,bE,aw,bF,ax,P,Q,ct,ay,az,aA,aB,cu int32
var bG,bH,cv,h,bI,aC,bJ,aD,R,S,cw,A,aE,aF,cx,bK int32
var cy,bL,bM,T,d,cz,cA,bN,bO,cB,cC,cD,aG,aH,cE,cF int32
var cG,cH,bP,bQ,l,f,bR,cI,cJ,q,cK,bS,aI,cL,cM,cN int32
var cO,cP,cQ,cR,cS,cT,cU,aJ,r,s,t,u,B,U,V,bT int32
var W,aK,bU,bV,bW,bX,bY,aL,v,aM,bZ,b0,b1,C,e,aN int32
var b2,b3,b4,D,aO,aP,b5,b6,aQ,X,cV,Y,aR,aS,aT,b7 int32
var b8,b9,ca,cb,w,cW,cc,cX,aU,aV,cd,aW,Z,cY,aX,aY int32
var aZ,cZ,ce,cf,c0,cg,ch,ci,cj,a0,a1,E,a2,a3,a4,c1 int32
var ck,a5,a6,c2 int32
_,_,_,_,_,_,_,_,_=co,cr,ct,cw,cP,cR,cV,cY,cZ
cl=m.G0
cm=m.G4
if cl-cm<65536{goto s
}
cn=m.G0
m.G0=cn-32
i=l3+l4
a7=i-1
a8= *_i32(a,uint32(l0)+128)
a9= *_i32(a,uint32(l0)+132)
aa=l3
ba=0
ab=a8
bb=a9
bc=a8+a9-6
t:if uint32(i)<=uint32(aa){goto u
}
j=aa
ac=ba
v:F=int32(*_i8(a,uint32(j)))
G=F&255
if F<0{goto w
}
cs=int32(*_u8(a,uint32(l0+G)))
if cs!=0{goto x
}
by=ac
at=j+1
y:if uint32(at)<uint32(i){j=at
ac=by
goto v
}
a6=0
h:c2=m.G0
m.G0=c2+32
return a6
s:base.Wasm_trap_unreachable()
for{}
u:a6=0
goto h
i:c=ab
au=j
b=bz
n=bA
av=bC
O=ab
y=F
k=bb
z=bc
j:if av==0{goto z
}
if uint32((y-65)&255)<26{goto A
}
bP=y
B: *_u8(a,uint32(c))=uint8(bP)
bQ=au+1
C:l=c+1
f=bQ
d:if uint32(i)<=uint32(f){cg=l
ch=O
ci=k
cj=z
goto k
}
if uint32(z)<uint32(l){goto D
}
r=l
s=O
t=k
u=z
E:B=int32(*_i8(a,uint32(f)))
U=B&255
if B<0{goto F
}
c0=int32(*_u8(a,uint32(l0+U)))
if c0==0{cg=r
ch=s
ci=t
cj=u
goto k
}
c=r
au=f
b=U
n=f
av=1
O=s
y=B
k=t
z=u
goto j
x:bz=G
bA=ac
bB=j-l3
bC=1
goto i
G:bz=g
bA=J
bB=j-l3
bC=0
goto i
w:H=j+1
if 4294967232<=uint32(F){goto H
}
g=G
J=H
I:ag=0
if 1048575<uint32(g){p=ag
goto a
}
bm=int32(uint32(g)>>15)&131070
bn=int32(*_u16(a,uint32(bm)+uint32(_consts[120])))
bo=int32(*_u16(a,uint32(bm)+uint32(_consts[121])))
if uint32(bn)<=uint32(bo){p=ag
goto a
}
x=g&65535
ah=bn
ai=bo
bp= -1
J:bq=ah+ai
aj=int32(uint32(bq)>>1)
K=int32(*_u16(a,uint32(bq&-2)+uint32(_consts[122])))
co=base.B2i32(uint32(x)<uint32(K))
if uint32(x)<uint32(K){goto K
}
L=aj
L:if uint32(x)<uint32(K){goto M
}
ak=ah
N:if uint32(x)<uint32(K){goto O
}
al=aj+1
P:if al<ak{ah=ak
ai=al
bp=L
goto J
}
am=0
if L<am{p=am
goto a
}
br=L<<1
bs=int32(*_u16(a,uint32(br)+uint32(_consts[123])))
bt=int32(*_u16(a,uint32(br)+uint32(_consts[122])))
if uint32(int32(uint32(bs)>>5)+bt)<=uint32(x){p=am
goto a
}
bu=bs&31
if bu!=30{p=bu
goto a
}
if(g-bt)&1!=0{goto Q
}
bv=9
R:p=bv
a:cp=int32(*_u8(a,uint32(p+(l0+148))))
bw= *_i32(a,uint32(l0)+140)
if bw<=0{as=ag
goto l
}
cq= *_i32(a,uint32(l0)+144)
an=bw-1
ao=0
S:bx=1
ap=int32(uint32(an+ao)>>(uint(bx)%32))
N= *_i32(a,uint32(cq+ap<<2))
if g==N{as=bx
goto l
}
cr=base.B2i32(N<g)
if N<g{goto T
}
aq=ap-1
U:if N<g{goto V
}
ar=ao
W:if ar<=aq{an=aq
ao=ar
goto S
}
as=0
l:if cp^as!=0{goto G
}
by=J
at=J
goto y
H:bd=int32(*_u8(a,uint32(G)+uint32(_consts[124])))
if uint32(i)<=uint32(H){o=bd
ae=H
goto m
}
be=a7-j
ad=bd
I=H
X:bf=int32(*_u8(a,uint32(I)))
if bf&192!=128{o=ad
ae=I
goto m
}
bg=bf&63|ad<<6
bh=1
bi=be-bh
if bi!=0{be=bi
ad=bg
I=I+bh
goto X
}
o=bg
ae=i
m:af=65533
if o&-2048==55296{goto Y
}
bj=o
Z:if uint32(o)<128{goto aa
}
bk=bj
ab:if o&-2==65534{goto ac
}
bl=bk
ad:g=bl
J=ae
goto I
Y:bj=af
goto Z
aa:bk=af
goto ab
ac:bl=af
goto ad
K:L=bp
goto L
M:ak=aj
goto N
O:al=ai
goto P
Q:bv=5
goto R
T:aq=an
goto U
V:ar=ap+1
goto W
z:bD= *_i32(a,uint32(l0)+136)
if b<=127{goto ae
}
if uint32(b)<=65535{goto af
}
bL=40
if uint32(b-66560)<uint32(bL){goto ag
}
bM=b
ah:T=bM
e:d=T
n:if d==0{l=c
f=n
goto d
}
if uint32(d)<=127{goto ai
}
if uint32(d)<=2047{goto aj
}
if uint32(d)<=65535{goto ak
}
aG=63
aH=128
cE=d&aG|aH
*_u8(a,uint32(c)+3)=uint8(cE)
cF=int32(uint32(d)>>6)&aG|aH
*_u8(a,uint32(c)+2)=uint8(cF)
cG=int32(uint32(d)>>12)&aG|aH
*_u8(a,uint32(c)+1)=uint8(cG)
cH=int32(uint32(d)>>18)&7|240
*_u8(a,uint32(c))=uint8(cH)
l=c+4
f=n
goto d
ae:if uint32(b-65)<26{goto al
}
bE=b
am:d=bE
goto n
al:bE=b|32
goto am
af:aw=0
bF= -1
ax=162
an:P=int32(uint32(aw+ax)>>1)
Q=int32(*_u16(a,uint32(P<<2)+uint32(_consts[125])))
ct=base.B2i32(uint32(b)<uint32(Q))
if uint32(b)<uint32(Q){goto ao
}
ay=P
ap:if uint32(b)<uint32(Q){goto aq
}
az=ax
ar:if uint32(b)<uint32(Q){goto as
}
aA=P+1
at:if aA<=az{aw=aA
bF=ay
ax=az
goto an
}
aB=ay<<2
cu=int32(*_u8(a,uint32(aB)+uint32(_consts[126])))
bG=int32(*_u16(a,uint32(aB)+uint32(_consts[125])))
if uint32(cu+bG)<=uint32(b){h=b
goto o
}
bH=int32(*_u8(a,uint32(aB)+uint32(_consts[127])))
if bH&(b^bG)&1!=0{h=b
goto o
}
cv=int32(*_u16(a,uint32(bH&254)+uint32(_consts[128])))
h=(cv+b)&65535
o:if bD==0{T=h
goto e
}
bI=0
aC=125
bJ=bI
aD=bI
au:R=base.I32_div_s(aC+aD,int32(2))
S=int32(*_u16(a,uint32(R<<1)+uint32(_consts[129])))
cw=base.B2i32(uint32(h<<3|7)<uint32(S))
if uint32(h<<3|7)<uint32(S){goto av
}
A=R
aw:if uint32(h<<3|7)<uint32(S){goto ax
}
aE=aC
ay:if uint32(h<<3|7)<uint32(S){goto az
}
aF=R+1
aA:if aF<=aE{aC=aE
bJ=A
aD=aF
goto au
}
if bD!=2{goto aB
}
aC:bK=int32(*_u16(a,uint32(A<<1)+uint32(_consts[129])))
if uint32(int32(uint32(bK)>>3)+bK&7)<uint32(h){T=h
goto e
}
cy=int32(*_u8(a,uint32(A)+uint32(_consts[130])))
d=cy&127
goto n
ao:ay=bF
goto ap
aq:az=P-1
goto ar
as:aA=aw
goto at
av:A=bJ
goto aw
ax:aE=R-1
goto ay
az:aF=aD
goto aA
aB:cx=int32(*_i8(a,uint32(A)+uint32(_consts[130])))
if cx<0{T=h
goto e
}
goto aC
ag:bM=b+bL
goto ah
ai: *_u8(a,uint32(c))=uint8(d)
bQ=n
goto C
aj:cz=d&63|128
*_u8(a,uint32(c)+1)=uint8(cz)
cA=int32(uint32(d)>>6)|192
*_u8(a,uint32(c))=uint8(cA)
l=c+2
f=n
goto d
ak:bN=63
bO=128
cB=d&bN|bO
*_u8(a,uint32(c)+2)=uint8(cB)
cC=int32(uint32(d)>>12)|224
*_u8(a,uint32(c))=uint8(cC)
cD=int32(uint32(d)>>6)&bN|bO
*_u8(a,uint32(c)+1)=uint8(cD)
l=c+3
f=n
goto d
A:bP=y+32
goto B
p:c=r
au=C
b=e
n=C
av=0
O=s
y=B
k=t
z=u
goto j
f:a6=a5
goto h
g:a4=m.T0[l5].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l1,0,E,a0-E,bB,f-l3)
a=m.M
c1=m.ExcPending
if c1!=0{goto b
}
if a4==0{aa=a1
ba=f
ab=E
bb=a2
bc=a3
goto t
}
if a4!=101{goto aD
}
ck=0
aE:a5=ck
goto f
k:a0=cg
a1=f
E=ch
a2=ci
a3=cj
goto g
D:bR=7
cI=Fn22857(m)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto b
}
if cI!=0{a5=bR
goto f
}
q=Fn22859(m,base.I64_extend_i32_s(k)<<1)
a=m.M
cK=m.ExcPending
if cK!=0{goto b
}
if q==0{a5=bR
goto f
}
bS= *_i32(a,uint32(l0)+128)
if k!=0{goto aF
}
aG:aI= *_i32(a,uint32(l0)+128)
if aI!=0{goto aH
}
aI: *_i32(a,uint32(l0)+128)=q
aJ=k<<1
*_i32(a,uint32(l0)+132)=aJ
r=q+(l-bS)
s=q
t=aJ
u=q+aJ-6
goto E
b:return 0
aF:base.MemoryCopy(m,q,bS,k)
goto aG
aH:cL= *(*int32)(unsafe.Add(a,_consts[115]))
if cL!=0{goto aJ
}
aK:cT= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[cT].(func(*base.Module,int32))(m,aI)
a=m.M
cU=m.ExcPending
if cU!=0{goto b
}
goto aI
aJ:cM= *(*int32)(unsafe.Add(a,_consts[117]))
cN=m.T0[cM].(func(*base.Module,int32)int32)(m,aI)
a=m.M
cO=m.ExcPending
if cO!=0{goto b
}
cP=28166848
cQ= *(*int32)(unsafe.Add(a,_consts[118]))
*(*int32)(unsafe.Add(a,_consts[118]))=cQ-cN
cR=28166884
cS= *(*int32)(unsafe.Add(a,_consts[119]))
*(*int32)(unsafe.Add(a,_consts[119]))=cS-1
goto aK
F:V=f+1
if 4294967232<=uint32(B){goto aL
}
C=V
e=U
aM:aN=0
if 1048575<uint32(e){w=aN
goto c
}
b2=int32(uint32(e)>>15)&131070
b3=int32(*_u16(a,uint32(b2)+uint32(_consts[120])))
b4=int32(*_u16(a,uint32(b2)+uint32(_consts[121])))
if uint32(b3)<=uint32(b4){w=aN
goto c
}
D=e&65535
aO=b3
aP=b4
b5= -1
aN:b6=aO+aP
aQ=int32(uint32(b6)>>1)
X=int32(*_u16(a,uint32(b6&-2)+uint32(_consts[122])))
cV=base.B2i32(uint32(D)<uint32(X))
if uint32(D)<uint32(X){goto aO
}
Y=aQ
aP:if uint32(D)<uint32(X){goto aQ
}
aR=aO
aR:if uint32(D)<uint32(X){goto aS
}
aS=aQ+1
aT:if aS<aR{aO=aR
aP=aS
b5=Y
goto aN
}
aT=0
if Y<aT{w=aT
goto c
}
b7=Y<<1
b8=int32(*_u16(a,uint32(b7)+uint32(_consts[123])))
b9=int32(*_u16(a,uint32(b7)+uint32(_consts[122])))
if uint32(int32(uint32(b8)>>5)+b9)<=uint32(D){w=aT
goto c
}
ca=b8&31
if ca!=30{w=ca
goto c
}
if(e-b9)&1!=0{goto aU
}
cb=9
aV:w=cb
c:cW=int32(*_u8(a,uint32(w+(l0+148))))
cc= *_i32(a,uint32(l0)+140)
if cc<=0{aZ=aN
goto q
}
cX= *_i32(a,uint32(l0)+144)
aU=cc-1
aV=0
aW:cd=1
aW=int32(uint32(aU+aV)>>(uint(cd)%32))
Z= *_i32(a,uint32(cX+aW<<2))
if e==Z{aZ=cd
goto q
}
cY=base.B2i32(Z<e)
if Z<e{goto aX
}
aX=aW-1
aY:if Z<e{goto aZ
}
aY=aV
a0:if aY<=aX{aU=aX
aV=aY
goto aW
}
aZ=0
q:if cW^aZ!=0{goto p
}
if uint32(e-818)<4294967246{a0=r
a1=C
E=s
a2=t
a3=u
goto g
}
cZ=base.B2i32(uint32(e)<800)
if uint32(e)<800{goto a1
}
ce=221688
a2:if uint32(e)<800{goto a3
}
cf= -800
a4:if int32(uint32(ce)>>(uint(e+cf)%32))&1==0{a0=r
a1=C
E=s
a2=t
a3=u
goto g
}
goto p
aL:bT=int32(*_u8(a,uint32(U)+uint32(_consts[124])))
if uint32(i)<=uint32(V){aL=V
v=bT
goto r
}
W=V
aK=bT
bU=a7-f
a5:bV=int32(*_u8(a,uint32(W)))
if bV&192!=128{aL=W
v=aK
goto r
}
bW=bV&63|aK<<6
bX=1
bY=bU-bX
if bY!=0{W=W+bX
aK=bW
bU=bY
goto a5
}
aL=i
v=bW
r:aM=65533
if v&-2048==55296{goto a6
}
bZ=v
a7:if uint32(v)<128{goto a8
}
b0=bZ
a9:if v&-2==65534{goto ba
}
b1=b0
bb:C=aL
e=b1
goto aM
a6:bZ=aM
goto a7
a8:b0=aM
goto a9
ba:b1=aM
goto bb
aO:Y=b5
goto aP
aQ:aR=aQ
goto aR
aS:aS=aP
goto aT
aU:cb=5
goto aV
aX:aX=aU
goto aY
aZ:aY=aW+1
goto a0
a1:ce=134389727
goto a2
a3:cf= -768
goto a4
aD:ck=a4
goto aE
}
func Fn24724(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int64,l5 int32,l6 int32)int32{a:=m.M
var f,g,b,L,N,aw,ax,ay,v,O,n,az,aA,aB,w,P int32
var Q,aC,R,aD,S,T,o,U,V,x,y,z,W,A,B,aE int32
var X,C,aF,Y,c,h,i,j,Z,D,E,aa,aG,ab,ac,ad int32
var p,ae,k,l,af,q,ag,ah,aH,aI,aJ,ai,aj,e,aK,aL int32
var aM,aN,aO,aP,aQ,aR,aS,F,aT,aU,aV,aW,aX,aY,ak,aZ int32
var a0,a1,al,am,r,an,G,a2,a3,a4,a5,ao,ap,H,aq,ar int32
var a6,as,a7,I,at,d int32
var s,au,J,t,K,av,u int64
f=0
g= *_i32(a,uint32(l2))
b= *_i32(a,uint32(l2)+8)
if b&131072!=0{goto l
}
o= *_i32(a,uint32(l2)+4)
if b&1024!=0{goto m
}
if b&2048==0{goto n
}
if b&4096!=0{goto o
}
U=24601344
p:V=U
x=int32(uint32(b&8)>>3)
s=16
q:if o== -1{goto r
}
y=o
s:if l3!=0{goto t
}
c=324
h=y
i=x
j=f
c:Z=324-c
D=h-Z
E=g-Z
aa=1032
if b&aa!=aa{goto f
}
if 0<D{goto f
}
aG=48
*_u8(a,uint32(c+l5))=uint8(aG)
ab=1
k=c-ab
l=E-ab
d:if i!=0{goto u
}
af=l
v:q=af-(base.B2i32(b&3!=0)|j)
ag=b&260
if ag!=0{goto w
}
if q<=0{goto x
}
ah=q
y:aH=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,32,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{d=1
goto b
}
aJ= *_i32(a,uint32(l6))
ai=1
*_i32(a,uint32(l6))=aJ+ai
aj=ah-ai
if 0<aj{ah=aj
goto y
}
e= -1
g:if j!=0{goto z
}
if b&2!=0{goto A
}
if b&1==0{goto h
}
aO=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,32,l0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{goto e
}
return 1
b:return d
l:L=b&4
if L!=0{n=g
goto i
}
if g<2{goto B
}
N=g
C:aw=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,32,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{d=1
goto b
}
ay= *_i32(a,uint32(l6))
v=1
*_i32(a,uint32(l6))=ay+v
O=N-v
if v<O{N=O
goto C
}
n=0
i:az=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,base.I32_wrap_i64(l3)&255,l0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{goto D
}
aB= *_i32(a,uint32(l6))
*_i32(a,uint32(l6))=aB+1
w=0
if L==w{d=w
goto b
}
if n<2{d=w
goto b
}
P=n+1
E:Q=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,32,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
R=base.B2i32(Q!=0)
if Q!=0{d=R
goto b
}
aD= *_i32(a,uint32(l6))
S=1
*_i32(a,uint32(l6))=aD+S
T=P-S
if 2<T{P=T
goto E
}
d=R
goto b
B:n=g-1
goto i
a:return 0
D:return 1
t:C=324
u=l3
F:aF=int32(*_u8(a,uint32(V+base.I32_wrap_i64(u&(s+4294967295)))))
*_u8(a,uint32(C+l5))=uint8(aF)
Y=C-1
if uint64(s)<=uint64(u){C=Y
u=int64(uint64(u)>>(uint(base.I64_ctz(s))%64))
goto F
}
c=Y
h=y
i=x
j=f
goto c
n:if o== -1{goto G
}
z=o
H:W=324
au=0
A=base.B2i32(b&512==0)&base.B2i32(l4<au)
if A!=0{goto I
}
J=l3
J:if J==0{c=W
h=z
i=f
j=A
goto c
}
B=W
t=J
K:K=10
av=base.I64_div_u_s(t,K)
aE=base.I32_wrap_i64(t-av*K)|48
*_u8(a,uint32(B+l5))=uint8(aE)
X=B-1
if base.B2i32(uint64(t)<uint64(K))==0{B=X
t=av
goto K
}
c=X
h=z
i=f
j=A
goto c
m:V=24601344
x=f
s=8
goto q
o:U=24601376
goto p
r:y=1
goto s
G:z=1
goto H
I:J=au-l4
goto J
f:if D<=0{k=c
l=E
goto d
}
ac=E-D
if c<0{k=c
l=ac
goto d
}
ad=c+h-325
if uint32(c)<uint32(ad){goto L
}
p=ad
M:ae=p+1
if ae!=0{goto N
}
O:k=c+(p^ -1)
l=ac
goto d
L:p=c
goto M
N:base.MemoryFill(m,l5+(c-p),int32(48),ae)
goto O
u:af=l-2
goto v
w:e=q
goto g
x:e=q-1
goto g
h:if i!=0{goto P
}
Q:if ag!=256{goto R
}
if e<=0{goto S
}
ak=e
T:aZ=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,48,l0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ!=0{goto U
}
a1= *_i32(a,uint32(l6))
al=1
*_i32(a,uint32(l6))=a1+al
am=ak-al
if 0<am{ak=am
goto T
}
r= -1
j:if k<=323{goto V
}
k:H=0
if b&4==H{d=H
goto b
}
if r<=0{d=H
goto b
}
aq=r+1
W:ar=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,32,l0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
as=base.B2i32(ar!=0)
if ar!=0{d=as
goto b
}
a7= *_i32(a,uint32(l6))
I=1
*_i32(a,uint32(l6))=a7+I
at=aq-I
if I<at{aq=at
goto W
}
d=as
goto b
e:aQ= *_i32(a,uint32(l6))
*_i32(a,uint32(l6))=aQ+1
goto h
z:aK=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,45,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{goto e
}
return 1
A:aM=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,43,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{goto e
}
return 1
P:aR=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,48,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR!=0{goto X
}
F=1
aT= *_i32(a,uint32(l6))
*_i32(a,uint32(l6))=aT+F
if b&4096!=0{goto Y
}
aW=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,120,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW!=0{d=F
goto b
}
Z:aY= *_i32(a,uint32(l6))
*_i32(a,uint32(l6))=aY+1
goto Q
X:return 1
Y:aU=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,88,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{goto Z
}
d=F
goto b
R:r=e
goto j
S:r=e-1
goto j
U:return 1
V:an=1
G=k
aa:a2=int32(*_u8(a,uint32(G+(l5+an))))
a3=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,a2,l0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!=0{d=an
goto b
}
a5= *_i32(a,uint32(l6))
ao=1
*_i32(a,uint32(l6))=a5+ao
ap=G+ao
if ap!=324{G=ap
goto aa
}
goto k
goto k
}
func Fn24746(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,aH,c,p,U,aI,D,E,F,V,W,X,Y,Z,G int32
var q,aJ,aK,aL,H,aM,r,aN,aa,aO,aP,aQ,aR,aS,s,aT int32
var ab,aU,aV,aW,aX,aY,ac,ad,aZ,a0,ae,I,a1,d,a2,a3 int32
var a4,a5,a6,af,ag,ah,a7,a8,ai,a9,J,aj,K,l,L,ak int32
var al,N,O,am,an,ao,t,u,v,ba,e,bb,bc,bd,be,bf int32
var ap,w,bg,j,P,x,k,y,i,bh,bi,n,Q,z,f,bj int32
var bk,bl,aq,ar,bm,as,A,o,R,bn,bo,bp,g,bq,B,br int32
var at,bs,bt,bu,bv,bw,bx,au,by,bz,av,bA,aw,ax,bB,bC int32
var ay,bD,bE,bF,az,bG,bH,bI,aA,aB,bJ,bK,aC,bL,bM,bN int64
var bO,bP,S,bQ,bR,T,aD,C,bS,aE,bT,aF,aG int64
_,_=a5,be
h=m.G0
b=h+ -64
m.G0=b
aH=int32(*_u8(a,uint32(l0)+488))
if aH&16!=0{goto k
}
c=l0+48
p= *_i32(a,uint32(c)+8)
U= *_i32(a,uint32(c)+4)
if uint32(p)<uint32(U){goto l
}
m:W= -1
X= -1
Y=0
n: *_i32(a,uint32(h+-4))=X
*_i32(a,uint32(c)+8)=W
if Y!=0{goto o
}
p:v=l0+192
ba=m.G0
e=ba-32
m.G0=e
bb=Fn37733(m,26781864,e+16)
a=m.M
if bb==0{goto q
}
be=Fn37732(m,e)
a=m.M
bK= *_i64(a,uint32(e))
bf= *_i32(a,uint32(e)+8)
aC=bK
ap=bf
r: *_i32(a,uint32(v)+8)=ap
*_i64(a,uint32(v))=aC
m.G0=e+32
w=h+ -4
bg=m.G0
j=bg-16
m.G0=j
P=l0+208
x= *_i32(a,uint32(P))
if x!=0{goto s
}
if w!=0{goto t
}
u:as= -1
if l1==0{A=as
goto f
}
*_i64(a,uint32(l1))=0
A=as
f:m.G0=j+16
*_i32(a,uint32(l2))=A
o= *_i32(a,uint32(b)+60)
if o== -1{goto a
}
R=l0+16
bn= *_i32(a,uint32(R)+8)
if uint32(o)<uint32(bn){goto v
}
g=0
w:if g!=0{goto x
}
y:B= *_i32(a,uint32(l0)+144)
if B==0{goto d
}
br=int32(*_u8(a,uint32(B)+1075))
if br&64==0{goto d
}
at= *_i32(a,uint32(B)+2064)
if at!=0{goto z
}
bu= *(*int32)(unsafe.Add(a,_consts[131]))
if bu<=0{goto d
}
A: *_i32(a,uint32(b))=o
Fn24494(m,B,8443834,b)
a=m.M
bv=m.ExcPending
if bv!=0{goto b
}
d:Fn25177(m,R,o)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
a:m.G0=b- -64
return
k:if l1!=0{goto B
}
C: *_i32(a,uint32(l2))=0
goto a
B: *_i64(a,uint32(l1))=0
goto C
l:aI= *_i32(a,uint32(c))
D=p
E=aI+p<<3
F=0-p<<6
D:ay= *_i64(a,uint32(E))
if ay!=0{goto E
}
V=D+1
if U!=V{D=V
E=E+8
F=F+ -64
goto D
}
goto m
E:W=D
X=base.I32_wrap_i64(base.I64_ctz(ay))-F
Y=1
goto n
o:Z=l0+36
G=l0+16
F:q= *_i32(a,uint32(b)+60)
aJ= *_i32(a,uint32(G)+8)
if uint32(q)<uint32(aJ){goto G
}
H=0
H:if H!=0{goto I
}
J:r= *_i32(a,uint32(l0)+144)
if r==0{goto e
}
aN=int32(*_u8(a,uint32(r)+1075))
if aN&64==0{goto e
}
aa= *_i32(a,uint32(r)+2064)
if aa!=0{goto K
}
aQ= *(*int32)(unsafe.Add(a,_consts[131]))
if aQ<=0{goto e
}
L: *_i32(a,uint32(b)+48)=q
Fn24494(m,r,8443834,h+-16)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
e:Fn25177(m,G,q)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
s= *_i32(a,uint32(l0)+144)
if s==0{goto c
}
aT=int32(*_u8(a,uint32(s)+1075))
if aT&64==0{goto c
}
ab= *_i32(a,uint32(s)+2064)
if ab!=0{goto M
}
aW= *(*int32)(unsafe.Add(a,_consts[131]))
if aW<=0{goto c
}
N:aX= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+32)=aX
Fn24494(m,s,9003447,h+-32)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
c:ag= *_i32(a,uint32(b)+60)
ah=int32(uint32(ag)>>6)
a7= *_i32(a,uint32(c)+4)
if uint32(ah)<uint32(a7){goto O
}
P:a9= *_i32(a,uint32(b)+60)
J=0
aj= -1
K=a9+1
l=int32(uint32(K)>>6)
L= *_i32(a,uint32(c)+4)
if uint32(L)<=uint32(l){t=aj
u=J
goto g
}
ak= *_i32(a,uint32(c))
bI= *_i64(a,uint32(ak+l<<3))
aA=int64(uint64(bI)>>(uint(base.I64_extend_i32_u(K))%64))
if aA==0{goto Q
}
ao=K+base.I32_wrap_i64(base.I64_ctz(aA))
R:t=ao
u=1
g: *_i32(a,uint32(h+-4))=t
if u!=0{goto F
}
goto p
S:ac= *_i32(a,uint32(b)+60)
ad=int32(uint32(ac)>>6)
aZ= *_i32(a,uint32(Z)+4)
if uint32(ad)<uint32(aZ){goto T
}
ae=0
U:if ae==0{goto c
}
if l1!=0{goto V
}
W: *_i32(a,uint32(l2))=0
goto a
G:aK= *_i32(a,uint32(G))
aL= *_i32(a,uint32(aK+q<<2))
H=aL
goto H
I:aM= *_i32(a,uint32(H))
if aM== -1059136595{goto S
}
goto J
K:aO= *_i32(a,uint32(aa)+4)
if aO<=0{goto e
}
aP= *(*int32)(unsafe.Add(a,_consts[131]))
if 0<aP{goto L
}
goto e
b:return
M:aU= *_i32(a,uint32(ab)+4)
if aU<=0{goto c
}
aV= *(*int32)(unsafe.Add(a,_consts[131]))
if 0<aV{goto N
}
goto c
T:a0= *_i32(a,uint32(Z))
bD= *_i64(a,uint32(a0+ad<<3))
ae=base.I32_wrap_i64(int64(uint64(bD)>>(uint(base.I64_extend_i32_u(ac))%64)))&1
goto U
V:I=l0+192
a1=m.G0
d=a1-32
m.G0=d
a2=Fn37733(m,26781864,d+16)
a=m.M
if a2==0{goto X
}
a5=Fn37732(m,d)
a=m.M
bF= *_i64(a,uint32(d))
a6= *_i32(a,uint32(d)+8)
az=bF
af=a6
Y: *_i32(a,uint32(I)+8)=af
*_i64(a,uint32(I))=az
m.G0=d+32
bG=Fn25427(m,I,l0+216)
a=m.M
*_i64(a,uint32(l1))=bG
goto W
X:bE= *_i64(a,uint32(d)+16)
a3= *_i32(a,uint32(d)+24)
a4=base.I32_div_s(a3,int32(1000))
az=bE
af=a4
goto Y
O:a8= *_i32(a,uint32(c))
ai=a8+ah<<3
bH= *_i64(a,uint32(ai))
*_i64(a,uint32(ai))=bH&base.I64_rotl(int64(-2),base.I64_extend_i32_u(ag))
goto P
Z:N=l<<3+ak+8
O=al<<6
am=al+L
aa:aB= *_i64(a,uint32(N))
if aB==0{goto ab
}
ao=base.I32_wrap_i64(base.I64_ctz(aB))-O
goto R
Q:if l==L-1{t=aj
u=J
goto g
}
al=l^ -1
goto Z
ab:an=am-1
if an!=0{N=N+8
O=O+ -64
am=an
goto aa
}
t= -1
u=J
goto g
q:bJ= *_i64(a,uint32(e)+16)
bc= *_i32(a,uint32(e)+24)
bd=base.I32_div_s(bc,int32(1000))
aC=bJ
ap=bd
goto r
s: *_i32(a,uint32(j)+8)=0
bL= *_i64(a,uint32(x)+16)
if bL==int64(-9223372036854775807-1){z=j+8
f=x
goto h
}
k=x
y=j+8
ac:i= *_i32(a,uint32(k))
if i==0{goto ad
}
bM= *_i64(a,uint32(i)+16)
if bM==int64(-9223372036854775807-1){goto ae
}
bh= *_i32(a,uint32(i)+4)
*_i32(a,uint32(k))=bh
*_i32(a,uint32(i)+4)=k
bi= *_i32(a,uint32(i))
if bi!=0{n=i
goto i
}
z=y
f=i
h:bj= *_i32(a,uint32(f))
bk= *_i32(a,uint32(f)+4)
*_i32(a,uint32(z))=bk
*_i32(a,uint32(f))=bj
bl= *_i32(a,uint32(j)+8)
*_i32(a,uint32(f)+4)=bl
*_i32(a,uint32(P))=f
aq=l0+216
bO= *_i64(a,uint32(v))
bP= *_i64(a,uint32(aq))
S=bO-bP
if 9223372036853<S{goto af
}
if S< -9223372036853{goto ag
}
bQ=int64(*_i32(a,uint32(v)+8))
bR=int64(*_i32(a,uint32(aq)+8))
T=bQ+S*1000000-bR
j:ar= *_i32(a,uint32(P))
aD= *_i64(a,uint32(ar)+16)
if w!=0{goto ah
}
ai:C=aD-T
if l1!=0{goto aj
}
ak:if C<=0{goto al
}
if C<=0{goto am
}
bS=base.I64_rem_u_s(C,int64(1000))
aE=base.I64_extend_i32_u(base.B2i32(bS!=0))
an:bT=base.I64_div_s(C,int64(1000))
aF=aE+bT
if 2147483647<=aF{goto ao
}
aG=aF
ap:A=base.I32_wrap_i64(aG)
goto f
aq:z=n
f=Q
goto h
ad:z=y
f=k
goto h
i: *_i32(a,uint32(y))=n
Q= *_i32(a,uint32(n))
bN= *_i64(a,uint32(Q)+16)
if bN!=int64(-9223372036854775807-1){k=Q
y=n
goto ac
}
goto aq
ae:n=k
goto i
af:T=9223372036854775807
goto j
ag:T=int64(-9223372036854775807-1)
goto j
ah:bm= *_i32(a,uint32(ar)+24)
*_i32(a,uint32(w))=bm
goto ai
aj: *_i64(a,uint32(l1))=aD
goto ak
al:A=0
goto f
am:aE=0
goto an
ao:aG=2147483647
goto ap
t: *_i32(a,uint32(w))= -1
goto u
ar:bx=int32(*_u8(a,uint32(g)+1075))
if bx&64==0{goto a
}
au= *_i32(a,uint32(g)+2064)
if au!=0{goto as
}
bA= *(*int32)(unsafe.Add(a,_consts[132]))
if bA<=0{goto a
}
aw=int32(*_u8(a,uint32(g)+1908))
if 12<=uint32(aw){goto a
}
ax=aw
at:bB= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+16)=bB
Fn24492(m,g,ax,8567431,h+-48)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
goto a
v:bo= *_i32(a,uint32(R))
bp= *_i32(a,uint32(bo+o<<2))
g=bp
goto w
x:bq= *_i32(a,uint32(g))
if bq== -1059136595{goto ar
}
goto y
z:bs= *_i32(a,uint32(at)+4)
if bs<=0{goto d
}
bt= *(*int32)(unsafe.Add(a,_consts[131]))
if 0<bt{goto A
}
goto d
as:by= *_i32(a,uint32(au)+4)
if by<=0{goto a
}
bz= *(*int32)(unsafe.Add(a,_consts[132]))
if bz<=0{goto a
}
av=int32(*_u8(a,uint32(g)+1908))
if uint32(av)<=11{ax=av
goto at
}
goto a
goto a
}
func Fn25041(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ao,ap,aq,b,k,p,I,ar,as,at,J,q,au,w,av,aw int32
var ax,ay,f,az,K,aA,aB,aC,aD,c,x,aE,aF,aG,g,aH int32
var aI,aJ,aK,aL,L,aM,aN,aO,aP,aQ,N,aR,aS,O,y,P int32
var Q,R,l,S,aT,aU,aV,r,s,aW,aX,h,n,aY,z,T int32
var U,V,A,W,e,aZ,B,a0,a1,a2,a3,t,a4,X,a5,a6 int32
var a7,a8,Y,a9,ba,Z,bb,bc,i,bd,be,bf,bg,aa,bh,bi int32
var d int32
var u,j,v,bj,bk,ab,ac,ad,ae,C,o,af,D,ag,E,ah int64
var ai,bl,aj,ak,bm,al,bn,F,am,an,G,bo,H,bp,bq,br int64
var bs,bt,bu,bv int64
ao=m.G0
ap=m.G4
if ao-ap<65536{goto o
}
aq=m.G0
b=aq-112
m.G0=b
k= *_i32(a,uint32(l1)+8)
p=int32(*_u8(a,uint32(k)+16))
I=l2&16
if I!=0{q=p
goto i
}
if p&1!=0{q=p
goto i
}
if l2&2!=0{goto p
}
q:Fn24812(m,l0,8)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
at=int32(*_u8(a,uint32(k)+16))
J=at|1
*_u8(a,uint32(k)+16)=uint8(J)
q=J
i:if l2&1==0{goto r
}
if l2&18!=0{goto l
}
if q&2!=0{goto l
}
c=l0+1256
x=l0+1096
Fn25425(m,x)
a=m.M
u= *_i64(a,uint32(l0)+120)
*_i64(a,uint32(c)+48)=0
*_i64(a,uint32(c)+32)=1000000
j= *_i64(a,uint32(c))
*_i64(a,uint32(c)+16)=j
v= *_i64(a,uint32(c)+8)
*_i64(a,uint32(c)+24)=v
*_i64(a,uint32(c)+40)=j
bj= *_i64(a,uint32(x))
*_i64(a,uint32(c)+56)=bj
bk= *_i64(a,uint32(x)+8)
*_i64(a,uint32(c)+64)=bk
if uint64(u-9223372036854776)<18437520701672696842{goto c
}
if j==0{goto c
}
if 100<=uint64(u){goto s
}
ae=1
t:C=u-ae
o=base.I64_div_s(C*1000,j)
if o<2{goto c
}
if uint64(o)<=999{goto u
}
af=1000
D=base.I64_div_u_s(o,af)
ag=o-D*af
E=base.I64_div_u_s(ag,D)
if uint64(ag)<uint64(D){goto c
}
ah=j*E
if uint64(ah+999)<1999{goto c
}
ai=1000
bl=base.I64_div_s(ah,ai)
aj=bl+j
*_i64(a,uint32(c)+40)=aj
*_i64(a,uint32(c)+16)=aj
*_i64(a,uint32(c)+32)=E*ai+1000000
if v==0{goto c
}
ak=v*E
if uint64(ak+999)<1999{goto c
}
bm=base.I64_div_s(ak,int64(1000))
*_i64(a,uint32(c)+24)=bm+v
c:aE=int32(*_u8(a,uint32(k)+16))
aF=aE|2
*_u8(a,uint32(k)+16)=uint8(aF)
l:if l4==0{goto m
}
aG=int32(*_u8(a,uint32(l0)+279))
if aG&1==0{goto m
}
g= *_i32(a,uint32(l0)+16)
if g==0{goto d
}
switch int32(2){case 0:goto v
case 1:goto w
case 2:goto x
default:}
d:aL=int32(*_u8(a,uint32(l0)+1075))
if aL&64==0{goto f
}
L= *_i32(a,uint32(l0)+2064)
if L!=0{goto y
}
aO= *(*int32)(unsafe.Add(a,_consts[133]))
if aO<=0{goto f
}
z: *_i32(a,uint32(b)+20)=l4
*_i32(a,uint32(b)+16)=l2
Fn24496(m,l0,9172629,b+16)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
f:aQ=int32(*_u16(a,uint32(l0)+277))
N=8
aR=aQ|N
*_u16(a,uint32(l0)+277)=uint16(aR)
aS= *_i32(a,uint32(l0)+2364)
if aS!=0{goto A
}
O=N
B:d=O
a:m.G0=b+112
return d
o:base.Wasm_trap_unreachable()
for{}
p:ar=int32(*_u8(a,uint32(l0)+278))
if ar&1==0{q=p
goto i
}
goto q
b:return 0
r:if I!=0{goto C
}
D:w= *_i32(a,uint32(l1)+4)
if w!=0{goto E
}
f=23
F:if l0==0{d=f
goto a
}
az=int32(*_u8(a,uint32(l0)+1075))
if az&64==0{d=f
goto a
}
K= *_i32(a,uint32(l0)+2064)
if K!=0{goto G
}
aC= *(*int32)(unsafe.Add(a,_consts[133]))
if aC<=0{d=f
goto a
}
H: *_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b)+4)=l4
*_i32(a,uint32(b))=l2
Fn24496(m,l0,9103939,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
d=f
goto a
C:au=int32(*_u8(a,uint32(l0)+1077))
if au&32!=0{d=0
goto a
}
goto D
E:av= *_i32(a,uint32(w))
aw= *_i32(a,uint32(av)+16)
ax=m.T0[aw].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,w,l2,l3,l4)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
f=ax
goto F
G:aA= *_i32(a,uint32(K)+4)
if aA<=0{d=f
goto a
}
aB= *(*int32)(unsafe.Add(a,_consts[133]))
if 0<aB{goto H
}
d=f
goto a
s:ab=4096
ac=base.I64_div_u_s(u,int64(100))
if uint64(ab)<=uint64(ac){goto I
}
ad=ac
J:ae=ad
goto t
I:ad=ab
goto J
u: *_i64(a,uint32(c)+40)=C
*_i64(a,uint32(c)+16)=C
*_i64(a,uint32(c)+32)=o*1000
goto c
m:al= *_i64(a,uint32(l0)+128)
if al== -1{goto K
}
bn= *_i64(a,uint32(l0)+136)
F=al-bn
y= -1
if 0<=F{goto L
}
R=0
M:l=R
N:S=l4-l
aT=base.B2i32(uint32(l4)<uint32(l))
if aT==0{goto O
}
P:if uint32(l4)<uint32(l){goto Q
}
r=l
R:if uint32(l4)<uint32(S){goto S
}
s=S
T:if l2&128==0{h=r
n=s
goto g
}
aW=int32(*_u8(a,uint32(l0)+279))
if aW&1!=0{h=r
n=s
goto g
}
am= *_i64(a,uint32(l0)+120)
an= *_i64(a,uint32(l0)+136)
if am<=an{h=r
n=s
goto g
}
*_i64(a,uint32(b)+96)=am-an
Fn24486(m,l0,8845439,b+96)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
d=18
goto a
x:aJ=Fn24323(m,g)
a=m.M
if aJ!=0{goto d
}
aK= *_i32(a,uint32(g)+440)
*_i32(a,uint32(g)+440)=aK|4
goto d
w:aI= *_i32(a,uint32(g)+440)
*_i32(a,uint32(g)+440)=aI|4
goto d
v:aH= *_i32(a,uint32(g)+440)
*_i32(a,uint32(g)+440)=aH& -5
goto d
y:aM= *_i32(a,uint32(L)+4)
if aM<=0{goto f
}
aN= *(*int32)(unsafe.Add(a,_consts[133]))
if 0<aN{goto z
}
goto f
A:O=0
goto B
g:G= *_i64(a,uint32(l0)+752)
if G==0{e=h
goto j
}
if G== -1{e=h
goto j
}
aY=int32(*_u16(a,uint32(l0)+277))
if aY&1024!=0{e=h
goto j
}
bo= *_i64(a,uint32(l0)+136)
H=G-bo
z= -1
if 0<=H{goto U
}
V=0
V:A=V
W:if uint32(h)<uint32(A){goto X
}
W=A
Y:e=W
j:aZ=int32(*_u8(a,uint32(l0)+278))
if aZ&4==0{goto Z
}
aa:if e==0{goto k
}
bp= *_i64(a,uint32(l0)+136)
*_i64(a,uint32(l0)+136)=bp+base.I64_extend_i32_u(e)
if e!=0{goto ab
}
k:if n!=0{goto ac
}
aa=0
if uint32(l4)<=uint32(e){d=aa
goto a
}
bh=int32(*_u8(a,uint32(l0)+278))
if bh&4!=0{d=aa
goto a
}
bu= *_i64(a,uint32(l0)+752)
bv= *_i64(a,uint32(l0)+136)
*_i64(a,uint32(b)+40)=bv
*_i64(a,uint32(b)+32)=bu
Fn24486(m,l0,8583093,b+32)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
d=63
goto a
K:h=l4
n=0
goto g
L:if 4294967295<uint64(F){goto ad
}
P=base.I32_wrap_i64(F)
if uint32(P)<uint32(y){goto ae
}
Q=y
af:R=Q
goto M
ad:l=y
goto N
ae:Q=P
goto af
O:aU=int32(*_u16(a,uint32(l0)+277))
aV=aU|8
*_u16(a,uint32(l0)+277)=uint16(aV)
goto P
Q:r=l4
goto R
S:s=0
goto T
U:if 4294967295<uint64(H){goto ag
}
T=base.I32_wrap_i64(H)
if uint32(T)<uint32(z){goto ah
}
U=z
ai:V=U
goto V
ag:A=z
goto W
ah:U=T
goto ai
X:W=h
goto Y
Z:if e|l2&128==0{goto k
}
B= *_i32(a,uint32(l1)+4)
if B!=0{goto aj
}
t=23
ak:a4=int32(*_u8(a,uint32(l0)+1075))
if a4&64==0{goto h
}
X= *_i32(a,uint32(l0)+2064)
if X!=0{goto al
}
a7= *(*int32)(unsafe.Add(a,_consts[133]))
if a7<=0{goto h
}
am: *_i32(a,uint32(b)+88)=t
*_i32(a,uint32(b)+84)=l4
*_i32(a,uint32(b)+80)=l2
Fn24496(m,l0,9103894,b+80)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
h:if t!=0{d=t
goto a
}
goto aa
aj:a0= *_i32(a,uint32(B))
a1= *_i32(a,uint32(a0)+16)
a2=m.T0[a1].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,B,l2,l3,e)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
t=a2
goto ak
al:a5= *_i32(a,uint32(X)+4)
if a5<=0{goto h
}
a6= *(*int32)(unsafe.Add(a,_consts[133]))
if 0<a6{goto am
}
goto h
ab:bq= *_i64(a,uint32(l0)+1240)
*_i64(a,uint32(l0)+1240)=bq+base.I64_extend_i32_u(e)
Fn24962(m,l0+1256,e)
a=m.M
goto k
ac:Y=0
a9=int32(*_u8(a,uint32(l0)+278))
if a9&4!=0{d=Y
goto a
}
ba=int32(*_u8(a,uint32(l0)+1075))
if ba&64==0{goto n
}
Z= *_i32(a,uint32(l0)+2064)
if Z!=0{goto an
}
ao:br= *_i64(a,uint32(l0)+120)
bs= *_i64(a,uint32(l0)+128)
bt= *_i64(a,uint32(l0)+136)
*_i64(a,uint32(b+72))=bt
*_i64(a,uint32(b- -64))=bs
*_i64(a,uint32(b)+56)=br
*_i32(a,uint32(b)+48)=n
Fn24489(m,l0,9012709,b+48)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
n:i= *_i32(a,uint32(l0)+16)
if i==0{goto e
}
switch int32(1){case 0:goto ap
case 1:goto aq
case 2:goto ar
default:}
e:d=Y
goto a
an:bb= *_i32(a,uint32(Z)+4)
if bb<=0{goto n
}
goto ao
ar:bf=Fn24323(m,i)
a=m.M
if bf!=0{goto e
}
bg= *_i32(a,uint32(i)+440)
*_i32(a,uint32(i)+440)=bg|4
goto e
aq:be= *_i32(a,uint32(i)+440)
*_i32(a,uint32(i)+440)=be|4
goto e
ap:bd= *_i32(a,uint32(i)+440)
*_i32(a,uint32(i)+440)=bd& -5
goto e
}
func Fn29357(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var V,W,X,d,w,Y,Z,aa,q,r,ab,x,s,f,t,y int32
var ac,b,z,ad,e,A,B,c,ae,af,C,D,g,E,F,G int32
var H,u,I,J,K,j,v,k,L,N,ag,ah,O,ai,aj,P int32
var ak,al,am,an,ao,Q,ap,aq,ar,as,at,R,au,av,S,aw int32
var ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,T,aI,aJ,aK,aL int32
var aM,aN,aO,aP,aQ,aR,aS,aT,U,aU,aV,aW,aX,h,l,aY int32
var aZ,a0,i,n,a1,a2,a3,a4,a5,a6,o,p,a7 int32
V=m.G0
W=m.G4
if V-W<65536{goto g
}
X=m.G0
m.G0=X-32
d=l1+224
w=int32(*_u8(a,uint32(l7)+uint32(_consts[134])))
if 3<=uint32(l7){goto h
}
s= -1
i:f=int32(*_u8(a,uint32(l8)))
t=255
if f==t{b=t
goto f
}
y=Fn29358(m,l7)
a=m.M
if 5<uint32(y){b=t
goto f
}
ac=int32(*_u8(a,uint32(f*6+y)+uint32(_consts[135])))
b=ac
f:z=Fn29358(m,l7)
a=m.M
if 5<uint32(z){e=255
goto j
}
ad=int32(*_u8(a,uint32(z)+uint32(_consts[136])))
e=ad
j:A= *_i32(a,uint32(l0)+uint32(_consts[137]))
if A<=l4{goto c
}
B= *_i32(a,uint32(l0)+uint32(_consts[138]))
if B<=l5{goto c
}
if b==255{goto c
}
c=int32(uint32(w)>>1)
if l6!=0{goto d
}
if s<0{goto d
}
if A<=l4+c{goto d
}
if B<=l5+c{goto d
}
ae=int32(*_u8(a,uint32(l2)+uint32(_consts[139])))
if ae==0{goto d
}
af= *_i32(a,uint32(l1)+uint32(_consts[140]))
C=af+s*22+13618
if l7==15{goto k
}
D=10
l:if uint32(l7)<4{goto m
}
g=D
n:E=0
F=g-2
if uint32(F)<=uint32(g){goto o
}
G=E
p:H=1
u=C+g<<(uint(H)%32)
I=int32(*_u16(a,uint32(u)))
J=4
K=int32(uint32(I)>>(uint(J)%32))+base.B2i32(3<uint32(g))+J
j=C
v=E
q:k=int32(*_u16(a,uint32(j)))
if v<base.I32_extend8_s(f){goto r
}
L=k-int32(uint32(k)>>(uint(K)%32))
s: *_u16(a,uint32(j))=uint16(L)
N=v+1
if G+H!=N{j=j+2
v=N
goto q
}
ag=int32(*_u16(a,uint32(u)))
ah=ag+base.B2i32(uint32(I)<32)
*_u16(a,uint32(u))=uint16(ah)
d:O=int32(uint32(w)>>2)
switch f{case 0:goto t
case 1:goto u
case 2:goto v
case 3:goto w
case 4:goto x
case 5:goto y
case 6:goto z
case 7:goto A
case 8:goto B
case 9:goto C
default:}
b:if uint32(l7)<3{goto c
}
a6=int32(*_u8(a,uint32(l7)+uint32(_consts[134])))
o=int32(uint32(a6)>>1)
p=Fn29353(m,l7,3)
a=m.M
switch f{case 0,1,2,8,9:goto e
case 3:goto D
case 4:goto E
case 5:goto F
case 6:goto G
case 7:goto H
default:}
c:a7=m.G0
m.G0=a7+32
return
g:base.Wasm_trap_unreachable()
for{}
h:Y= *_i32(a,uint32(l1)+uint32(_consts[141]))
Z=int32(*_i8(a,uint32(Y+l5)))
aa=int32(*_u8(a,uint32(l7)+uint32(_consts[142])))
q=1
r=aa-q
ab=int32(*_i8(a,uint32(d+l4&31)+uint32(_consts[143])))
x=2
s=int32(uint32(Z)>>(uint(r)%32))&q|int32(uint32(ab)>>(uint(r)%32))<<(uint(q)%32)&x|r<<(uint(x)%32)
goto i
k:D=8
goto l
m:g=4
goto n
o:G=F
goto p
r:L=k+(32768-k)>>(uint(K)%32)
goto s
t:a4= *_i32(a,uint32(l8)+4)
Fn29370(m,l0,l2,l1,l3,l4,l5,l6,b,0,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
C:i=0
n=l5
I:if i==16{goto b
}
if i!=0{goto J
}
K:a2= *_i32(a,uint32(i+(l8+88)))
Fn29370(m,l0,l2,l1,l3,l4,n,l6,b,9,a2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
i=i+4
n=n+O
goto I
B:h=0
l=l4
L:if h==16{goto b
}
if h!=0{goto M
}
N:aZ= *_i32(a,uint32(h+(l8+72)))
Fn29370(m,l0,l2,l1,l3,l,l5,l6,b,8,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
h=h+4
l=l+O
goto L
A:aS= *_i32(a,uint32(l8)+60)
Fn29370(m,l0,l2,l1,l3,l4,l5,l6,b,7,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
U=l5+c
aU= *_i32(a,uint32(l8)+64)
Fn29370(m,l0,l2,l1,l3,l4,U,l6,e,7,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(l8)+68)
Fn29370(m,l0,l2,l1,l3,l4+c,U,l6,e,7,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
z:aM= *_i32(a,uint32(l8)+48)
Fn29370(m,l0,l2,l1,l3,l4,l5,l6,e,6,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l8)+52)
Fn29370(m,l0,l2,l1,l3,l4+c,l5,l6,e,6,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l8)+56)
Fn29370(m,l0,l2,l1,l3,l4,l5+c,l6,b,6,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
y:aG= *_i32(a,uint32(l8)+36)
Fn29370(m,l0,l2,l1,l3,l4,l5,l6,b,5,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
T=l4+c
aI= *_i32(a,uint32(l8)+40)
Fn29370(m,l0,l2,l1,l3,T,l5,l6,e,5,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(l8)+44)
Fn29370(m,l0,l2,l1,l3,T,l5+c,l6,e,5,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
x:aA= *_i32(a,uint32(l8)+24)
Fn29370(m,l0,l2,l1,l3,l4,l5,l6,e,4,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l8)+28)
Fn29370(m,l0,l2,l1,l3,l4,l5+c,l6,e,4,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(l8)+32)
Fn29370(m,l0,l2,l1,l3,l4+c,l5,l6,b,4,aE)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
w:as= *_i32(a,uint32(l8)+104)
Fn29357(m,l0,l1,l2,l3,l4,l5,l6,b,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
R=l5+c
au= *_i32(a,uint32(l8)+108)
Fn29357(m,l0,l1,l2,l3,l4,R,l6,b,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
S=l4+c
aw= *_i32(a,uint32(l8)+112)
Fn29357(m,l0,l1,l2,l3,S,l5,l6,b,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l8)+116)
Fn29357(m,l0,l1,l2,l3,S,R,l6,b,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
u:an= *_i32(a,uint32(l8)+8)
Fn29370(m,l0,l2,l1,l3,l4,l5,l6,b,1,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Q=l4+c
ap= *_i32(a,uint32(l0)+uint32(_consts[137]))
if ap<=Q{goto b
}
aq= *_i32(a,uint32(l8)+12)
Fn29370(m,l0,l2,l1,l3,Q,l5,l6,b,1,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
v:ai= *_i32(a,uint32(l8)+16)
Fn29370(m,l0,l2,l1,l3,l4,l5,l6,b,2,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
P=l5+c
ak= *_i32(a,uint32(l0)+uint32(_consts[138]))
if ak<=P{goto b
}
al= *_i32(a,uint32(l8)+20)
Fn29370(m,l0,l2,l1,l3,l4,P,l6,b,2,al)
a=m.M
am=m.ExcPending
if am==0{goto b
}
a:return
M:aY= *_i32(a,uint32(l0)+uint32(_consts[137]))
if aY<=l{goto b
}
goto N
J:a1= *_i32(a,uint32(l0)+uint32(_consts[138]))
if a1<=n{goto b
}
goto K
H:Fn29394(m,d,l4,l5,b,b)
a=m.M
Fn29394(m,d,l4,l5+o,p,b)
a=m.M
goto c
G:Fn29394(m,d,l4,l5,p,b)
a=m.M
Fn29394(m,d,l4,l5+o,b,b)
a=m.M
goto c
F:Fn29394(m,d,l4,l5,b,b)
a=m.M
Fn29394(m,d,l4+o,l5,p,b)
a=m.M
goto c
E:Fn29394(m,d,l4,l5,p,b)
a=m.M
Fn29394(m,d,l4+o,l5,b,b)
a=m.M
goto c
e:Fn29394(m,d,l4,l5,b,l7)
a=m.M
goto c
D:if l7!=3{goto c
}
goto e
goto e
}
func Fn30407(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,w,au,av,aw,x,ax,ay,az,aA,aB,aC,aD,aE,y,f int32
var aF,z,aG,aH,aI,aJ,aK,A,g,aL,B,aM,aN,aO,aP,aQ int32
var C,h,D,aR,E,aS,aT,aU,aV,aW,F,i,aX,G,H,aY int32
var aZ,a0,a1,a2,a3,I,J,j,a4,K,a5,a6,a7,a8,a9,L int32
var k,ba,N,O,bb,bc,bd,be,bf,bg,P,Q,l,bh,R,bi int32
var bj,bk,bl,bm,S,n,bn,d,bo,bp,bq,br,bs,bt,T,bu int32
var bv,U,V,bw,bx,by,o,W,bz,bA,bB,p,X,bC,bD,Y int32
var bE,bF,Z,aa,ab,ac,ad,q,ae,c,r,bG,bH,bI,bJ,bK int32
var s,af,bL,ag,bM,bN,bO,bP,bQ,ah,t,ai,aj,ak,al,bR int32
var bS,bT,bU,bV,am,u,an,bW,e,bX,bY,bZ,b0,b1,b2,v int32
var ao,ap,aq,b3,ar,as,b4,at int32
b= *_i32(a,uint32(l0)+24)
w= *_i32(a,uint32(b)+4)
au= *_i32(a,uint32(b))
av= *_i32(a,uint32(l0)+440)
aw= *_i32(a,uint32(av)+16)
if aw!=0{goto c
}
d: *_i32(a,uint32(l0)+220)=l1
*_i32(a,uint32(l0)+224)=l3
az= *_i32(a,uint32(l0)+420)
*_i32(a,uint32(az)+12)=l2
if w==0{goto e
}
y=w
f=au
f:aF=int32(*_u8(a,uint32(f)))
z=y-1
if z!=0{goto g
}
aG= *_i32(a,uint32(b)+12)
aH=m.T0[aG].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{goto h
}
aJ= *_i32(a,uint32(b)+4)
aK= *_i32(a,uint32(b))
A=aJ
g=aK
i:aL=int32(*_u8(a,uint32(g)))
B=A-1
if B!=0{goto j
}
aM= *_i32(a,uint32(b)+12)
aN=m.T0[aM].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{goto k
}
aP= *_i32(a,uint32(b)+4)
aQ= *_i32(a,uint32(b))
C=aP
h=aQ
l:D=int32(*_u8(a,uint32(h)))
*_i32(a,uint32(l0)+212)=D
aR= *_i32(a,uint32(l0)+420)
*_i32(a,uint32(aR)+124)=D
E=C-1
if E!=0{goto m
}
aS= *_i32(a,uint32(b)+12)
aT=m.T0[aS].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{goto n
}
aV= *_i32(a,uint32(b)+4)
aW= *_i32(a,uint32(b))
F=aV
i=aW
o:aX=int32(*_u8(a,uint32(i)))
G=aX<<8
*_i32(a,uint32(l0)+32)=G
H=F-1
if H!=0{goto p
}
aY= *_i32(a,uint32(b)+12)
aZ=m.T0[aY].(func(*base.Module,int32)int32)(m,l0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{goto q
}
a1= *_i32(a,uint32(l0)+32)
a2= *_i32(a,uint32(b)+4)
a3= *_i32(a,uint32(b))
I=a1
J=a2
j=a3
r:a4=int32(*_u8(a,uint32(j)))
*_i32(a,uint32(l0)+32)=a4+I
K=J-1
if K!=0{goto s
}
a5= *_i32(a,uint32(b)+12)
a6=m.T0[a5].(func(*base.Module,int32)int32)(m,l0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6==0{goto t
}
a8= *_i32(a,uint32(b)+4)
a9= *_i32(a,uint32(b))
L=a8
k=a9
u:ba=int32(*_u8(a,uint32(k)))
N=ba<<8
*_i32(a,uint32(l0)+28)=N
O=L-1
if O!=0{goto v
}
bb= *_i32(a,uint32(b)+12)
bc=m.T0[bb].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc==0{goto w
}
be= *_i32(a,uint32(l0)+28)
bf= *_i32(a,uint32(b)+4)
bg= *_i32(a,uint32(b))
P=be
Q=bf
l=bg
x:bh=int32(*_u8(a,uint32(l)))
*_i32(a,uint32(l0)+28)=bh+P
R=Q-1
if R!=0{goto y
}
bi= *_i32(a,uint32(b)+12)
bj=m.T0[bi].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{goto z
}
bl= *_i32(a,uint32(b)+4)
bm= *_i32(a,uint32(b))
S=bl
n=bm
A:bn=int32(*_u8(a,uint32(n)))
*_i32(a,uint32(l0)+36)=bn
d= *_i32(a,uint32(l0))
bo= *_i32(a,uint32(l0)+416)
*_i32(a,uint32(d)+24)=bo
bp= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d)+28)=bp
bq= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(d)+32)=bq
*_i32(a,uint32(d)+20)=100
br= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(d)+36)=br
bs= *_i32(a,uint32(d)+4)
m.T0[bs].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
T=8
bu= *_i32(a,uint32(l0)+32)
if bu==0{goto b
}
bv= *_i32(a,uint32(l0)+28)
if bv==0{goto b
}
U= *_i32(a,uint32(l0)+36)
if 0<U{o=U
goto B
}
b:V= *_i32(a,uint32(l0))
*_i32(a,uint32(V)+20)=32
bw= *_i32(a,uint32(V))
m.T0[bw].(func(*base.Module,int32))(m,l0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(l0)+36)
o=by
B:if o*3!=aF<<(uint(T)%32)|aL-T{goto C
}
p=o
D:X= *_i32(a,uint32(l0)+216)
if X==0{goto E
}
Z=p
aa=X
F:ab=1
ac=n+ab
ad=S-ab
if 0<Z{goto G
}
ar=ac
as=ad
H: *_i32(a,uint32(b)+4)=as
*_i32(a,uint32(b))=ar
b4= *_i32(a,uint32(l0)+440)
at=1
*_i32(a,uint32(b4)+16)=at
return at
c:x= *_i32(a,uint32(l0))
*_i32(a,uint32(x)+20)=58
ax= *_i32(a,uint32(x))
m.T0[ax].(func(*base.Module,int32))(m,l0)
a=m.M
ay=m.ExcPending
if ay==0{goto d
}
a:return 0
e:aA= *_i32(a,uint32(b)+12)
aB=m.T0[aA].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{aD= *_i32(a,uint32(b))
aE= *_i32(a,uint32(b)+4)
y=aE
f=aD
goto f
}
return 0
g:A=z
g=f+1
goto i
h:return 0
j:C=B
h=g+1
goto l
k:return 0
m:F=E
i=h+1
goto o
n:return 0
p:I=G
J=H
j=i+1
goto r
q:return 0
s:L=K
k=j+1
goto u
t:return 0
v:P=N
Q=O
l=k+1
goto x
w:return 0
y:S=R
n=l+1
goto A
z:return 0
C:W= *_i32(a,uint32(l0))
*_i32(a,uint32(W)+20)=11
bz= *_i32(a,uint32(W))
m.T0[bz].(func(*base.Module,int32))(m,l0)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *_i32(a,uint32(l0)+36)
p=bB
goto D
E:bC= *_i32(a,uint32(l0)+4)
bD= *_i32(a,uint32(bC))
Y=m.T0[bD].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,p*84)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(l0)+216)=Y
bF= *_i32(a,uint32(l0)+36)
Z=bF
aa=Y
goto F
G:q=0
ae=ac
c=aa
r=ad
I: *_i32(a,uint32(c+4))=q
if r==0{goto J
}
s=ae
af=r
K:bL=int32(*_u8(a,uint32(s)))
*_i32(a,uint32(c))=bL
ag=af-1
if ag!=0{goto L
}
bM= *_i32(a,uint32(b)+12)
bN=m.T0[bM].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN==0{goto M
}
bP= *_i32(a,uint32(b)+4)
bQ= *_i32(a,uint32(b))
ah=bP
t=bQ
N:ai=c+12
aj=int32(*_u8(a,uint32(t)))
*_i32(a,uint32(ai))=aj&15
ak=c+8
*_i32(a,uint32(ak))=int32(uint32(aj)>>4)
al=ah-1
if al!=0{goto O
}
bR= *_i32(a,uint32(b)+12)
bS=m.T0[bR].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS==0{goto P
}
bU= *_i32(a,uint32(b)+4)
bV= *_i32(a,uint32(b))
am=bU
u=bV
Q:an=c+16
bW=int32(*_u8(a,uint32(u)))
*_i32(a,uint32(an))=bW
e= *_i32(a,uint32(l0))
bX= *_i32(a,uint32(c))
*_i32(a,uint32(e)+24)=bX
bY= *_i32(a,uint32(ak))
*_i32(a,uint32(e)+28)=bY
bZ= *_i32(a,uint32(ai))
*_i32(a,uint32(e)+32)=bZ
*_i32(a,uint32(e)+20)=101
b0= *_i32(a,uint32(an))
*_i32(a,uint32(e)+36)=b0
b1= *_i32(a,uint32(e)+4)
m.T0[b1].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
v=1
ao=u+v
ap=am-v
aq=q+v
b3= *_i32(a,uint32(l0)+36)
if aq<b3{q=aq
ae=ao
c=c+84
r=ap
goto I
}
ar=ao
as=ap
goto H
J:bG= *_i32(a,uint32(b)+12)
bH=m.T0[bG].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH!=0{bJ= *_i32(a,uint32(b)+4)
bK= *_i32(a,uint32(b))
s=bK
af=bJ
goto K
}
return 0
L:ah=ag
t=s+1
goto N
M:return 0
O:am=al
u=t+1
goto Q
P:return 0
}
func Fn30694(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,V,W,X,c,b,Y,A,B,C,D,E,Z,aa,ab,ac int32
var ad,r,F,ae,af,G,ag,H,I,ah,ai,aj,ak,d,al,e int32
var f,s,t,j,J,K,k,L,N,O,P,l,n,o,u,Q int32
var R,S,g,h,T,v,w,p,q,x,U,y,z,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT int32
i=0
V=m.G0
W=m.G4
if V-W<65536{goto d
}
X=m.G0
m.G0=X-32
c= *_i32(a,uint32(l0)+460)
b= *_i32(a,uint32(c)+28)
Y= *_i32(a,uint32(l0)+88)
if Y==0{goto e
}
*_i32(a,uint32(l0)+88)=2
if l1!=0{goto b
}
A=19607
f: *_i32(a,uint32(c)+12)=19608
*_i32(a,uint32(c)+8)=A
B= *_i32(a,uint32(l0)+132)
if B<=0{goto g
}
if uint32(B)<4097{goto h
}
C=4096
D=57
i:E= *_i32(a,uint32(l0))
*_i32(a,uint32(E)+24)=C
*_i32(a,uint32(E)+20)=D
Z= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(Z))
m.T0[aa].(func(*base.Module,int32))(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
h:ac= *_i32(a,uint32(l0)+88)
if ac!=2{goto j
}
ad= *_i32(a,uint32(l0)+112)
r=ad*12+24
F= *_i32(a,uint32(c)+36)
if F==0{goto k
}
H=F
l:if r!=0{goto m
}
n:I=40
ah= *_i32(a,uint32(c)+44)
if ah!=0{y=i
z=I
goto c
}
ai= *_i32(a,uint32(l0)+460)
aj= *_i32(a,uint32(l0)+4)
ak= *_i32(a,uint32(aj))
d=m.T0[ak].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,32764)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(ai)+44)=d+16380
e= -3
f=0
s=i
t=i
o:j=d+s
*_i32(a,uint32(j)+uint32(_consts[144]))=f
J=2
*_i32(a,uint32(j)+uint32(_consts[145]))=f+J
K=1
*_i32(a,uint32(j)+uint32(_consts[146]))=f+K
k=d+t
*_i32(a,uint32(k)+uint32(_consts[147]))=e+J
L=3
*_i32(a,uint32(k)+uint32(_consts[144]))=e+L
*_i32(a,uint32(k)+uint32(_consts[148]))=e+K
*_i32(a,uint32(k)+uint32(_consts[149]))=e
*_i32(a,uint32(j)+uint32(_consts[150]))=f+L
N=16
O=4
P=f+O
if P!=256{e=e-O
f=P
s=s+N
t=t-N
goto o
}
l=256
n= -256
o=d+15352
u=0
p:Q=d+u
*_i32(a,uint32(Q)+uint32(_consts[151]))=l
*_i32(a,uint32(o+4))=n
*_i32(a,uint32(Q)+uint32(_consts[152]))=l
*_i32(a,uint32(o))=n
R=8
S=1
g=n-S
h=l+S
T=u+R
if T!=2048{l=h
n=g
o=o-R
u=T
goto p
}
v=13312
w=0
q:p=d+w
*_i32(a,uint32(p)+uint32(_consts[153]))=h
*_i32(a,uint32(p)+uint32(_consts[154]))=h
*_i32(a,uint32(p)+uint32(_consts[155]))=h
q=d+v
*_i32(a,uint32(q-8))=g
*_i32(a,uint32(q-4))=g
*_i32(a,uint32(q-12))=g
x=16
*_i32(a,uint32(q-x))=g
*_i32(a,uint32(p)+uint32(_consts[156]))=h
U=v-x
if U!=0{v=U
w=w+x
goto q
}
y=i
z=I
c: *_i32(a,uint32(c+z))=y
j:am= *_i32(a,uint32(c)+32)
if am!=0{goto r
}
s:aT=m.G0
m.G0=aT+32
return
d:base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(c)+12)=19609
*_i32(a,uint32(c)+8)=19610
y=1
z=32
goto c
e:if l1!=0{goto b
}
A=19606
goto f
g:C=1
D=56
goto i
a:return
k:ae= *_i32(a,uint32(l0)+4)
af= *_i32(a,uint32(ae)+4)
G=m.T0[af].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,r)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(c)+36)=G
H=G
goto l
m:base.MemoryFill(m,H,int32(0),r)
goto n
r:an= *_i32(a,uint32(b))
base.MemoryFill(m,an,int32(0),int32(4096))
ao= *_i32(a,uint32(b)+4)
base.MemoryFill(m,ao,int32(0),int32(4096))
ap= *_i32(a,uint32(b)+8)
base.MemoryFill(m,ap,int32(0),int32(4096))
aq= *_i32(a,uint32(b)+12)
base.MemoryFill(m,aq,int32(0),int32(4096))
ar= *_i32(a,uint32(b)+16)
base.MemoryFill(m,ar,int32(0),int32(4096))
as= *_i32(a,uint32(b)+20)
base.MemoryFill(m,as,int32(0),int32(4096))
at= *_i32(a,uint32(b)+24)
base.MemoryFill(m,at,int32(0),int32(4096))
au= *_i32(a,uint32(b)+28)
base.MemoryFill(m,au,int32(0),int32(4096))
av= *_i32(a,uint32(b)+32)
base.MemoryFill(m,av,int32(0),int32(4096))
aw= *_i32(a,uint32(b)+36)
base.MemoryFill(m,aw,int32(0),int32(4096))
ax= *_i32(a,uint32(b)+40)
base.MemoryFill(m,ax,int32(0),int32(4096))
ay= *_i32(a,uint32(b)+44)
base.MemoryFill(m,ay,int32(0),int32(4096))
az= *_i32(a,uint32(b)+48)
base.MemoryFill(m,az,int32(0),int32(4096))
aA= *_i32(a,uint32(b)+52)
base.MemoryFill(m,aA,int32(0),int32(4096))
aB= *_i32(a,uint32(b)+56)
base.MemoryFill(m,aB,int32(0),int32(4096))
aC= *_i32(a,uint32(b)+60)
base.MemoryFill(m,aC,int32(0),int32(4096))
aD= *_i32(a,uint32(b)+64)
base.MemoryFill(m,aD,int32(0),int32(4096))
aE= *_i32(a,uint32(b)+68)
base.MemoryFill(m,aE,int32(0),int32(4096))
aF= *_i32(a,uint32(b)+72)
base.MemoryFill(m,aF,int32(0),int32(4096))
aG= *_i32(a,uint32(b)+76)
base.MemoryFill(m,aG,int32(0),int32(4096))
aH= *_i32(a,uint32(b)+80)
base.MemoryFill(m,aH,int32(0),int32(4096))
aI= *_i32(a,uint32(b)+84)
base.MemoryFill(m,aI,int32(0),int32(4096))
aJ= *_i32(a,uint32(b)+88)
base.MemoryFill(m,aJ,int32(0),int32(4096))
aK= *_i32(a,uint32(b)+92)
base.MemoryFill(m,aK,int32(0),int32(4096))
aL= *_i32(a,uint32(b)+96)
base.MemoryFill(m,aL,int32(0),int32(4096))
aM= *_i32(a,uint32(b)+100)
base.MemoryFill(m,aM,int32(0),int32(4096))
aN= *_i32(a,uint32(b)+104)
base.MemoryFill(m,aN,int32(0),int32(4096))
aO= *_i32(a,uint32(b)+108)
base.MemoryFill(m,aO,int32(0),int32(4096))
aP= *_i32(a,uint32(b)+112)
base.MemoryFill(m,aP,int32(0),int32(4096))
aQ= *_i32(a,uint32(b)+116)
base.MemoryFill(m,aQ,int32(0),int32(4096))
aR= *_i32(a,uint32(b)+120)
base.MemoryFill(m,aR,int32(0),int32(4096))
aS= *_i32(a,uint32(b)+124)
base.MemoryFill(m,aS,int32(0),int32(4096))
*_i32(a,uint32(c)+32)=0
goto s
}
func Fn31398(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var av,aw,u,v,w,d,x,y,z,p,A,ax,ay,B,C,D int32
var e,E,F,G,q,H,az,k,aA,r,I,J,K,L,s,f int32
var N,b,O,P,Q,R,S,T,U,g,aB,h,V,aC,W,X int32
var Y,Z,aa,ab,ac,i,aD,j,ad,aE,ae,af,ag,ah int32
var ai,aF,aj,aG,ak,al,aH,am,aI,an,t,ao,c,aJ,ap,l int64
var n,o,aK,aL,aq,aM,ar,aN,as,at,aO,aP,au,aQ,aR int64
av= *_i32(a,uint32(l0)+200)
if av==l1{goto h
}
i: *_i32(a,uint32(l0)+204)=l3
*_i32(a,uint32(l0)+200)=l1
u= *_i32(a,uint32(l0)+4)
if u==0{goto a
}
ai=base.I64_extend_i32_s(l1)
aF=int64(*_i32(a,uint32(l0)+8))
aj=ai*aF
v=base.I32_wrap_i64(int64(uint64(aj+aj>>63+32768)>>16))
*_i32(a,uint32(l0)+12)=v
*_i32(a,uint32(l0)+16)=(v+32)& -64
w=u-1
if w==0{goto a
}
d=l0+20
x=w
j:y= *_i32(a,uint32(l0)+12)
aG=int64(*_i32(a,uint32(d)))
ak=aG*ai
z=base.I32_wrap_i64(int64(uint64(ak+ak>>63+32768)>>16))
if uint32(z-y+127)<255{goto k
}
p=z
l: *_i32(a,uint32(d+4))=p
*_i32(a,uint32(d+8))=(p+32)& -64
A=x-1
if A!=0{d=d+12
x=A
goto j
}
a:ax= *_i32(a,uint32(l0)+404)
if ax==l2{goto m
}
n: *_i32(a,uint32(l0)+408)=l4
*_i32(a,uint32(l0)+404)=l2
B= *_i32(a,uint32(l0)+208)
if B==0{goto d
}
al=base.I64_extend_i32_s(l2)
aH=int64(*_i32(a,uint32(l0)+212))
am=al*aH
C=base.I32_wrap_i64(int64(uint64(am+am>>63+32768)>>16))
*_i32(a,uint32(l0)+216)=C
*_i32(a,uint32(l0)+220)=(C+32)& -64
D=B-1
if D==0{goto d
}
e=l0+224
E=D
o:F= *_i32(a,uint32(l0)+216)
aI=int64(*_i32(a,uint32(e)))
an=aI*al
G=base.I32_wrap_i64(int64(uint64(an+an>>63+32768)>>16))
if uint32(G-F+127)<255{goto p
}
q=G
q: *_i32(a,uint32(e+4))=q
*_i32(a,uint32(e+8))=(q+32)& -64
H=E-1
if H!=0{e=e+12
E=H
goto o
}
d:az= *_i32(a,uint32(l0)+2476)
*_u8(a,uint32(l0)+2492)=uint8(base.B2i32(l2<az))
k= *_i32(a,uint32(l0)+2480)
if k<=0{goto r
}
t=base.I64_extend_i32_s(l2)
ao=t*base.I64_extend_i32_u(k)
if base.I32_wrap_i64(int64(uint64(ao+ao>>63+32768)>>16))<33{r=k
c=t
goto e
}
aA=base.I32_div_s(int32(2097152),l2)
r=aA
c=t
e:I=l0+412
*_i32(a,uint32(l0)+2484)=r
J=l0+1960
K=l0+928
L=l0+1444
s=0
s:switch s{case 0:f=I
goto b
case 1:goto t
case 2:goto u
default:}
f=J
b:N= *_i32(a,uint32(f))
if N!=0{goto v
}
w:R=s+1
if R!=4{s=R
goto s
}
S= *_i32(a,uint32(I))
if S==0{goto f
}
T= *_i32(a,uint32(L))
if T==0{goto f
}
U=S
g=l0+416
x:aB= *_i32(a,uint32(g))
h=l0+1476
V=T
y:aC= *_i32(a,uint32(h-28))
W=aB-aC
X=W>>31
at=c*base.I64_extend_i32_u(W^X-X)
if base.I32_wrap_i64(int64(uint64(at+at>>63+32768)>>16))<=63{goto z
}
Y=V-1
if Y!=0{h=h+32
V=Y
goto y
}
A:Z=U-1
if Z!=0{U=Z
g=g+32
goto x
}
f:aa= *_i32(a,uint32(K))
if aa==0{goto c
}
ab= *_i32(a,uint32(J))
if ab==0{goto c
}
ac=aa
i=l0+932
B:aD= *_i32(a,uint32(i))
j=l0+1992
ad=ab
C:aE= *_i32(a,uint32(j-28))
ae=aD-aE
af=ae>>31
au=c*base.I64_extend_i32_u(ae^af-af)
if 64<=base.I32_wrap_i64(int64(uint64(au+au>>63+32768)>>16)){goto D
}
aQ= *_i64(a,uint32(j-4))
*_i64(a,uint32(i)+24)=aQ
aR= *_i64(a,uint32(j-12))
*_i64(a,uint32(i)+16)=aR
g:ah=ac-1
if ah!=0{ac=ah
i=i+32
goto B
}
c:return
h:aw= *_i32(a,uint32(l0)+204)
if l3==aw{goto a
}
goto i
k:p=y
goto l
m:ay= *_i32(a,uint32(l0)+408)
if l4==ay{goto c
}
goto n
p:q=F
goto q
r:r=k
c=base.I64_extend_i32_s(l2)
goto e
u:f=L
goto b
t:f=K
goto b
v:b=f
O=N
E:aJ=int64(*_i32(a,uint32(b+8)))
ap=c*aJ
l=63
n=32768
o=16
aK=int64(uint64(ap+ap>>(uint(l)%64)+n)>>(uint(o)%64))
*_u32(a,uint32(b+24))=uint32(aK)
P=b+32
aL=int64(*_i32(a,uint32(b+12)))
aq=c*aL
*_i32(a,uint32(P))=l4+base.I32_wrap_i64(int64(uint64(aq+aq>>(uint(l)%64)+n)>>(uint(o)%64)))
aM=int64(*_i32(a,uint32(b+16)))
ar=c*aM
*_i32(a,uint32(b+28))=l4+base.I32_wrap_i64(int64(uint64(ar+ar>>(uint(l)%64)+n)>>(uint(o)%64)))
aN=int64(*_i32(a,uint32(b+4)))
as=c*aN
*_i32(a,uint32(b+20))=(l4+32+base.I32_wrap_i64(int64(uint64(as+as>>(uint(l)%64)+n)>>(uint(o)%64))))& -64
Q=O-1
if Q!=0{b=P
O=Q
goto E
}
goto w
z:aO= *_i64(a,uint32(h-4))
*_i64(a,uint32(g)+24)=aO
aP= *_i64(a,uint32(h-12))
*_i64(a,uint32(g)+16)=aP
goto A
D:ag=ad-1
if ag!=0{j=j+32
ad=ag
goto C
}
goto g
goto g
}
func Fn33955(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var S,aZ,h,a0,G,a1,l,af,n,z,o,H,f,T,ag,a2 int32
var ah,ai,a3,aj,I,a4,ak,al,am,an,U,V,ao,a5,ap,b int32
var W,d,a6,a7,aq,p,a8,a9,ba,bb,bc,bd,be,J,A,bf int32
var X,bg,q,bh,bi,ar,r,bj,bk,s,bl,bm,bn,bo,bp,bq int32
var K,br,i,as,at,bs,bt,bu,bv,au,av,aw,ax,ay,bw,B int32
var Y,j,Z,bx,by,az,aA,C,L,t,D,u,N,g,aB,bz int32
var aC,aD,bA,aE,O,bB,aF,aG,aH,aI,aa,ab,aJ,bC,aK,c int32
var e,bD,bE,aL,v,bF,bG,bH,bI,bJ,bK,bL,P,E,bM,ac int32
var bN,w,bO,bP,aM,x,bQ,bR,y,bS,bT,bU,bV,bW,bX,Q int32
var bY,k,aN,aO,bZ,b0,b1,b2,aP,aQ,aR,aS,aT,b3,F,ad int32
var b4,b5,aU,aV,b6,b7,aW,b8,b9,R,ca,ae,aX,cb,cc,aY int32
_,_,_=bx,b4,cb
S=0
aZ=m.G0
h=aZ+ -64
m.G0=h
a0= *_i32(a,uint32(l1))
if a0<=S{goto s
}
aY=S
t:m.G0=h- -64
return aY
s:G= *_i32(a,uint32(l0)+380)
a1=2
*_u16(a,uint32(h)+4)=uint16(a1)
*_i32(a,uint32(h))=26254004
l=G
af=S
u:n=l+1
*_i32(a,uint32(l0)+380)=n
z= *_i32(a,uint32(l0)+376)
o=int32(*_i8(a,uint32(z+l)))
H=o&255
if 0<=o{goto v
}
f=65533
T= *_i32(a,uint32(l0)+384)
if n==T{b=f
goto a
}
if 4294967264<=uint32(o){goto w
}
if uint32(o)<4294967234{b=f
goto a
}
V=n
ao=H&31
x:a5=int32(*_u8(a,uint32(V+z)))
ap=(a5^ -128)&255
if 63<uint32(ap){b=f
goto a
}
*_i32(a,uint32(l0)+380)=V+1
b=ao<<6|ap
a:W=0
d= *_i32(a,uint32(l0)+400)
a6=int32(*_u16(a,uint32(d)+4))
if uint32(b)<uint32(a6){j=W
goto h
}
if uint32(b)<=65535{goto y
}
z:if b&-1024!=55296{goto A
}
X=1
bg=int32(*_u16(a,uint32(d)+22))
if uint32(X)<uint32(bg){i=X
goto e
}
q=X
B:bh=int32(*_u16(a,uint32(d)+30))
if uint32(bh)<=uint32(q){B=0
goto c
}
bi=int32(*_u16(a,uint32(d)+26))
if uint32(bi)<=uint32(q){i=q
goto e
}
ar=q&6
if 3<=uint32(ar){goto C
}
Y=int32(uint32(ar)>>1)
n:j=Y
h:Z=int32(uint32(j)>>8)
if base.B2i32(Z==0)&base.B2i32(l!=G)!=0{ae=l
goto o
}
bx=Fn35532(m,h,b)
a=m.M
by=m.ExcPending
if by!=0{goto f
}
if Z==0{goto D
}
if uint32(Z)<uint32(af&255){goto p
}
switch j-33154{case 0,2:goto p
default:}
D:R= *_i32(a,uint32(l0)+380)
if j&255==0{ae=R
goto o
}
ca= *_i32(a,uint32(l0)+384)
if R!=ca{l=R
af=j
goto u
}
ae=R
o: *_i32(a,uint32(l0)+388)=2
*_i32(a,uint32(l0)+380)=G
*_i32(a,uint32(l0)+396)=ae
E:aX=1
F:cb=Fn35521(m,h)
a=m.M
cc=m.ExcPending
if cc!=0{goto f
}
aY=aX
goto t
v:b=H
goto a
w:if uint32(o)<=4294967279{goto G
}
if 4294967284<uint32(o){b=f
goto a
}
ai=int32(*_u8(a,uint32(n+z)))
a3=int32(*_i8(a,uint32(int32(uint32(ai)>>4))+uint32(_consts[157])))
aj=H-240
if int32(uint32(a3)>>(uint(aj)%32))&1==0{b=f
goto a
}
I=l+2
*_i32(a,uint32(l0)+380)=I
if I==T{b=f
goto a
}
a4=int32(*_u8(a,uint32(I+z)))
ak=a4^ -128
if 63<uint32(ak&255){b=f
goto a
}
al=ak
am=ai&63|aj<<6
an=I
H:U=an+1
*_i32(a,uint32(l0)+380)=U
if U==T{b=f
goto a
}
V=U
ao=al&255|am<<6
goto x
G:ag=H&15
a2=int32(*_u8(a,uint32(ag)+uint32(_consts[158])))
ah=int32(*_u8(a,uint32(n+z)))
if int32(uint32(a2)>>(uint(int32(uint32(ah)>>5))%32))&1==0{b=f
goto a
}
al=ah&63
am=ag
an=n
goto H
y:a7= *_i32(a,uint32(d)+40)
aq=int32(*_u8(a,uint32(a7+int32(uint32(b)>>8))))
if aq==0{j=W
goto h
}
if int32(1)<<(uint(int32(uint32(b)>>5)&7)%32)&aq==0{j=W
goto h
}
goto z
c:Y=B
goto n
e:as=0
at=i&65535
bs=int32(*_u16(a,uint32(d)+10))
if uint32(at)<=uint32(bs){B=as
goto c
}
bt=int32(*_u16(a,uint32(d)+12))
if at==bt|1{B=as
goto c
}
bu= *_i32(a,uint32(d)+36)
bv=int32(*_u16(a,uint32(d)+22))
au=int32(*_u16(a,uint32(d)+26))
if uint32(i&65535)<uint32(au){goto I
}
av=bv+(i-au)
J:aw=bu+av&65534
ax=int32(*_u16(a,uint32(aw)))
ay=int32(uint32(ax)>>8)
if ax&128==0{B=ay
goto c
}
bw=int32(*_u8(a,uint32(aw-1)))
B=bw<<8|ay
goto c
A:p= *_i32(a,uint32(d)+32)
a8= *_i32(a,uint32(p)+4)
if uint32(b)<=65535{goto K
}
if uint32(b)<=1114111{goto L
}
be= *_i32(a,uint32(p)+12)
J=be-1
i:A=int32(*_u16(a,uint32(a8+J<<1)))
bf=int32(*_u16(a,uint32(d)+22))
if uint32(A)<uint32(bf){i=A
goto e
}
if uint32(A)<64512{q=A
goto B
}
Y=int32(uint32(A)>>1)&255*257
goto n
K:a9= *_i32(a,uint32(p))
ba=int32(*_u16(a,uint32(a9+int32(uint32(b)>>5)&134217726)))
J=ba+b&63
goto i
L:bb= *_i32(a,uint32(p)+16)
if!(bb<=b){bd=Fn35190(m,p,b)
a=m.M
J=bd
goto i
}
bc= *_i32(a,uint32(p)+12)
J=bc-2
goto i
C:r= *_i32(a,uint32(d)+32)
bj= *_i32(a,uint32(r)+4)
bk=int32(*_u16(a,uint32(d)+24))
s=b+int32(uint32(q)>>3)-bk
if uint32(s)<=65535{goto M
}
if uint32(s)<=1114111{goto N
}
bq= *_i32(a,uint32(r)+12)
K=bq-1
j:br=int32(*_u16(a,uint32(bj+K<<1)))
i=br
goto e
M:bl= *_i32(a,uint32(r))
bm=int32(*_u16(a,uint32(bl+int32(uint32(s)>>5)&134217726)))
K=bm+s&63
goto j
N:bn= *_i32(a,uint32(r)+16)
if!(bn<=s){bp=Fn35190(m,r,s)
a=m.M
K=bp
goto j
}
bo= *_i32(a,uint32(r)+12)
K=bo-2
goto j
I:av=i
goto J
f:return 0
p:az= *_i32(a,uint32(l0)+380)
aA= *_i32(a,uint32(l0)+384)
if az==aA{goto q
}
C=az
L=aA
O:t=C+1
*_i32(a,uint32(l0)+380)=t
D= *_i32(a,uint32(l0)+376)
u=int32(*_i8(a,uint32(D+C)))
N=u&255
if 0<=u{goto P
}
g=65533
if t==L{c=g
goto b
}
if 4294967264<=uint32(u){goto Q
}
if uint32(u)<4294967234{c=g
goto b
}
ab=t
aJ=N&31
R:bC=int32(*_u8(a,uint32(ab+D)))
aK=(bC^ -128)&255
if 63<uint32(aK){c=g
goto b
}
*_i32(a,uint32(l0)+380)=ab+1
c=aJ<<6|aK
b:e= *_i32(a,uint32(l0)+400)
bD=int32(*_u16(a,uint32(e)+4))
if uint32(c)<uint32(bD){goto k
}
if uint32(c)<=65535{goto S
}
T:if c&-1024!=55296{goto U
}
ac=1
bN=int32(*_u16(a,uint32(e)+22))
if uint32(ac)<uint32(bN){k=ac
goto g
}
w=ac
V:bO=int32(*_u16(a,uint32(e)+30))
if uint32(bO)<=uint32(w){F=0
goto d
}
bP=int32(*_u16(a,uint32(e)+26))
if uint32(bP)<=uint32(w){k=w
goto g
}
aM=w&6
if 3<=uint32(aM){goto W
}
ad=int32(uint32(aM)>>1)
r:if 255<uint32(ad){goto X
}
k: *_i32(a,uint32(l0)+380)=C
q:b6= *_i32(a,uint32(l0)+400)
Fn34559(m,b6,h,l0+404,l1)
a=m.M
b7=m.ExcPending
if b7!=0{goto f
}
aW=0
b8= *_i32(a,uint32(l1))
if aW<b8{aX=aW
goto F
}
*_i32(a,uint32(l0)+392)=G
*_i32(a,uint32(l0)+388)=3
b9= *_i32(a,uint32(l0)+380)
*_i32(a,uint32(l0)+380)=0
*_i32(a,uint32(l0)+396)=b9
goto E
P:c=N
goto b
Q:if uint32(u)<=4294967279{goto Y
}
if 4294967284<uint32(u){c=g
goto b
}
aD=int32(*_u8(a,uint32(t+D)))
bA=int32(*_i8(a,uint32(int32(uint32(aD)>>4))+uint32(_consts[157])))
aE=N-240
if int32(uint32(bA)>>(uint(aE)%32))&1==0{c=g
goto b
}
O=C+2
*_i32(a,uint32(l0)+380)=O
if O==L{c=g
goto b
}
bB=int32(*_u8(a,uint32(O+D)))
aF=bB^ -128
if 63<uint32(aF&255){c=g
goto b
}
aG=aD&63|aE<<6
aH=O
aI=aF
Z:aa=aH+1
*_i32(a,uint32(l0)+380)=aa
if aa==L{c=g
goto b
}
ab=aa
aJ=aI&255|aG<<6
goto R
Y:aB=N&15
bz=int32(*_u8(a,uint32(aB)+uint32(_consts[158])))
aC=int32(*_u8(a,uint32(t+D)))
if int32(uint32(bz)>>(uint(int32(uint32(aC)>>5))%32))&1==0{c=g
goto b
}
aG=aB
aH=t
aI=aC&63
goto Z
X:b4=Fn35532(m,h,c)
a=m.M
b5=m.ExcPending
if b5!=0{goto f
}
aU= *_i32(a,uint32(l0)+380)
aV= *_i32(a,uint32(l0)+384)
if aU!=aV{C=aU
L=aV
goto O
}
goto q
S:bE= *_i32(a,uint32(e)+40)
aL=int32(*_u8(a,uint32(bE+int32(uint32(c)>>8))))
if aL==0{goto k
}
if int32(1)<<(uint(int32(uint32(c)>>5)&7)%32)&aL==0{goto k
}
goto T
d:ad=F
goto r
g:aN=0
aO=k&65535
bZ=int32(*_u16(a,uint32(e)+10))
if uint32(aO)<=uint32(bZ){F=aN
goto d
}
b0=int32(*_u16(a,uint32(e)+12))
if aO==b0|1{F=aN
goto d
}
b1= *_i32(a,uint32(e)+36)
b2=int32(*_u16(a,uint32(e)+22))
aP=int32(*_u16(a,uint32(e)+26))
if uint32(k&65535)<uint32(aP){goto aa
}
aQ=b2+(k-aP)
ab:aR=b1+aQ&65534
aS=int32(*_u16(a,uint32(aR)))
aT=int32(uint32(aS)>>8)
if aS&128==0{F=aT
goto d
}
b3=int32(*_u8(a,uint32(aR-1)))
F=b3<<8|aT
goto d
U:v= *_i32(a,uint32(e)+32)
bF= *_i32(a,uint32(v)+4)
if uint32(c)<=65535{goto ac
}
if uint32(c)<=1114111{goto ad
}
bL= *_i32(a,uint32(v)+12)
P=bL-1
l:E=int32(*_u16(a,uint32(bF+P<<1)))
bM=int32(*_u16(a,uint32(e)+22))
if uint32(E)<uint32(bM){k=E
goto g
}
if uint32(E)<64512{w=E
goto V
}
ad=int32(uint32(E)>>1)&255*257
goto r
ac:bG= *_i32(a,uint32(v))
bH=int32(*_u16(a,uint32(bG+int32(uint32(c)>>5)&134217726)))
P=bH+c&63
goto l
ad:bI= *_i32(a,uint32(v)+16)
if!(bI<=c){bK=Fn35190(m,v,c)
a=m.M
P=bK
goto l
}
bJ= *_i32(a,uint32(v)+12)
P=bJ-2
goto l
W:x= *_i32(a,uint32(e)+32)
bQ= *_i32(a,uint32(x)+4)
bR=int32(*_u16(a,uint32(e)+24))
y=c+int32(uint32(w)>>3)-bR
if uint32(y)<=65535{goto ae
}
if uint32(y)<=1114111{goto af
}
bX= *_i32(a,uint32(x)+12)
Q=bX-1
m:bY=int32(*_u16(a,uint32(bQ+Q<<1)))
k=bY
goto g
ae:bS= *_i32(a,uint32(x))
bT=int32(*_u16(a,uint32(bS+int32(uint32(y)>>5)&134217726)))
Q=bT+y&63
goto m
af:bU= *_i32(a,uint32(x)+16)
if!(bU<=y){bW=Fn35190(m,x,y)
a=m.M
Q=bW
goto m
}
bV= *_i32(a,uint32(x)+12)
Q=bV-2
goto m
aa:aQ=k
goto ab
}
func Fn34194(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,aS,b,aT,U,aU,V,W,aV,aW,aX,X,aY,aZ,a0,a1 int32
var a2,Y,a3,Z,aa,ab,G,a4,o,l,a5,j,a6,H,a7,p int32
var a8,a9,q,n,ac,ba,ad,r,bb,I,bc,bd,ae,be,bf,af int32
var ag,ah,J,ai,bg,s,bh,K,t,L,aj,u,bi,ak,bj,al int32
var bk,v,am,an,ao,N,bl,d,bm,bn,bo,bp,bq,br,ap,aq int32
var bs,w,bt,bu,bv,bw,ar,bx,by,as,at,bz,c,au,e,bA int32
var x,bB,av,bC,O,bD,bE,bF,bG,bH,bI,bJ,bK,aw,y,ax int32
var bL,ay,az,P,Q,bM,bN,bO,aA,g,bP,bQ,aB,R,aC,bR int32
var k,z,bS,aD,aE,aF,aG,A,B,aH,C,bT,aI,D,bU,aJ int32
var S,aK,bV,bW,E,aL,aM,aN,aO,bX,bY,T,bZ,aP,aQ,f int32
var F,b0,b1,b2,b3,b4,b5,b6,aR,b7,b8,b9,ca,cb,cc,cd int32
var ce,cf,cg,h int32
_,_,_,_,_,_,_,_,_=a8,bj,bn,bp,bt,bv,bE,bG,bZ
i=0
aS=m.G0
b=aS-432
m.G0=b
aT= *_i32(a,uint32(l1))
if i<aT{h=i
goto b
}
U=int32(*_u16(a,uint32(l0)+4))
if U&1==0{goto n
}
o: *_i32(a,uint32(l1))=1
h=i
b:m.G0=b+432
return h
p:aV= *(*int32)(unsafe.Add(a,_consts[159]))
if aV==2{goto f
}
aW=Fn35370(m,28249644)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{goto f
}
X=Fn35240(m,21777,21778,0,l1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[160]))=X
if X==0{goto q
}
aZ= *_i32(a,uint32(l1))
if aZ<=0{goto r
}
s: *(*int32)(unsafe.Add(a,_consts[160]))=0
r:Fn33793(m,19,22222)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(l1))
*(*int32)(unsafe.Add(a,_consts[161]))=a1
Fn35371(m,28249644)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
t:a3= *_i32(a,uint32(l1))
if 0<a3{h=i
goto b
}
Z=0
*_i32(a,uint32(b)+428)=Z
*_i32(a,uint32(b)+156)=b+160
aa=b+156
ab=129
G=b+428
a4= *_i32(a,uint32(l0)+8)
o=int32(*_i16(a,uint32(l0)+4))
if o<Z{goto u
}
l=o>>5
v:a5= *_i32(a,uint32(G))
if a5<=0{goto w
}
g:a9= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+12)=a9
q=b+160
n= -1
x:if n<0{goto y
}
if n==0{goto z
}
ba=int32(*_u16(a,uint32(q)))
ad=n-1
r=ba
A:if uint32(r)<=127{goto B
}
C:I=0
h:if I==0{goto D
}
Fn35368(m,28249652)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *(*int32)(unsafe.Add(a,_consts[160]))
ae=Fn35250(m,bd,b+160)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *(*int32)(unsafe.Add(a,_consts[162]))
Fn37808(m,bf)
a=m.M
if ae!=0{h=ae
goto b
}
af=0
ag=2147483647
ah=16
J=b+ah
ai=129
bg=m.G0
s=bg-ah
m.G0=s
if J==0{goto E
}
bh= *_i32(a,uint32(l0)+8)
K=int32(*_i16(a,uint32(l0)+4))
if K<0{goto F
}
t=K>>5
G:if af<t{goto H
}
L=t
I:aj=t-L
if ag<aj{goto J
}
u=aj
K:if u<=ai{goto L
}
M: *_i32(a,uint32(s)+12)=0
bj=Fn35781(m,J,ai,u,s+12)
a=m.M
E:m.G0=s+16
al=b+16|1
bk=int32(*_u8(a,uint32(b)+16))
if bk!=0{goto N
}
O:N=Fn35679(m,0,25894656,b+428)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
d=Fn35666(m,N,25894668,0,b+428)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=Fn35666(m,d,25894676,d,b+428)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=Fn35666(m,d,b+16,d,b+428)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(b)+428)
if br<=0{goto P
}
w=i
Q: *_i32(a,uint32(b)+428)=0
bt=Fn35666(m,N,25894685,d,b+428)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv=Fn35666(m,d,25894676,d,b+428)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
ar=Fn35668(m,d,b+16,0,b+428)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(b)+428)
as=0
if ar!=0{goto R
}
at=as
S:if at!=0{f=ar
F=w
goto c
}
bz=m.G0
c=bz-16
m.G0=c
au=0
*_i32(a,uint32(c)+12)=au
e=Fn35679(m,au,9393026,c+12)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
x=Fn35666(m,e,8591141,0,c+12)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
av=Fn33583(m,x,l0,c+12)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
O=Fn35656(m,x,av,0,c+12)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=Fn35666(m,e,8588758,e,c+12)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG=Fn35653(m,e,av,e,c+12)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(c)+12)
if 0<bI{g=O
goto i
}
if e==0{goto T
}
bJ= *_i32(a,uint32(e)+88)
bK=int32(*_i8(a,uint32(int32(uint32(bJ)>>28))+uint32(_consts[163])))
aw=bK
U:if aw!=7{g=O
goto i
}
y=c+12
ax= -1
if y==0{P=ax
goto j
}
bL= *_i32(a,uint32(y))
if 0<bL{P=ax
goto j
}
if e==0{goto V
}
ay= *_i32(a,uint32(e)+88)
if ay&-268435456!=1879048192{goto W
}
az=4
P=ay<<(uint(az)%32)>>(uint(az)%32)
j:Q=P
k:bM=Fn35656(m,x,Q,0,c+12)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(c)+12)
if 0<bO{goto X
}
aA=bM
Y:g=aA
i:Fn35641(m,x)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn35641(m,e)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
m.G0=c+16
if g==0{goto Z
}
aB=b+16
R=0
aa:aC=R+2
bR=int32(*_u16(a,uint32(g+R)))
if bR!=0{R=aC
goto aa
}
k=(aC-2)>>1
if k<=0{goto l
}
if k&1!=0{goto ab
}
aE=g
aF=aB
aG=k
ac:if k==1{goto l
}
A=aE
B=aF
aH=aG+2
ad:C=int32(*_u16(a,uint32(A)))
if uint32(C)<=127{goto ae
}
af:aI=0
ag: *_u8(a,uint32(B))=uint8(aI)
D=int32(*_u16(a,uint32(A+2)))
if uint32(D)<=127{goto ah
}
ai:aJ=0
aj: *_u8(a,uint32(B+1))=uint8(aJ)
S=2
aK=aH-S
if S<aK{A=A+4
B=B+S
aH=aK
goto ad
}
l:bV=0
*_u8(a,uint32(k+(b+16)))=uint8(bV)
bW=int32(*_u8(a,uint32(b)+16))
if bW!=0{goto ak
}
al:aO=0
*_i32(a,uint32(b)+428)=aO
bX=Fn35668(m,d,b+16,aO,b+428)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
T= *_i32(a,uint32(b)+428)
bZ=base.B2i32(0<T)
if 0<T{goto am
}
aP=bX
an:if 0<T{goto ao
}
aQ=w
ap:f=aP
F=aQ
c:Fn35641(m,d)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
Fn35641(m,N)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2= *_i32(a,uint32(l1))
if 0<b2{h=f
goto b
}
Fn35368(m,28249652)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *(*int32)(unsafe.Add(a,_consts[160]))
b5=Fn35250(m,b4,b+160)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5!=0{goto m
}
aR=Fn33584(m,l0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if aR==0{goto m
}
b8= *(*int32)(unsafe.Add(a,_consts[160]))
Fn35252(m,b8,aR,f,l1)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
m:if F==0{goto d
}
ca= *_i32(a,uint32(l1))
if 0<ca{goto d
}
cb= *(*int32)(unsafe.Add(a,_consts[160]))
cc=Fn35250(m,cb,f)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if cc!=0{goto d
}
ce= *(*int32)(unsafe.Add(a,_consts[160]))
Fn35252(m,ce,f,f,l1)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
d:cg= *(*int32)(unsafe.Add(a,_consts[162]))
Fn37808(m,cg)
a=m.M
h=f
goto b
n:aU= *_i32(a,uint32(l0)+8)
V=base.I32_extend16_s(U)
if V<0{goto aq
}
W=V>>5
ar:if W<129{goto p
}
goto o
aq:W=aU
goto ar
f:Y= *(*int32)(unsafe.Add(a,_consts[161]))
if Y<=0{goto t
}
*_i32(a,uint32(l1))=Y
h=i
goto b
a:return 0
q: *_i32(a,uint32(l1))=7
goto s
u:l=a4
goto v
w:if o&1!=0{goto as
}
j= *_i32(a,uint32(aa))
if j!=0{goto at
}
as: *_i32(a,uint32(G))=1
goto g
at:if l<=0{p=j
goto e
}
if ab<l{p=j
goto e
}
a6= *_i32(a,uint32(l0)+16)
if o&2!=0{goto au
}
H=a6
av:if H==j{p=j
goto e
}
Fn35776(m,j,H,l)
a=m.M
a7= *_i32(a,uint32(aa))
p=a7
e:a8=Fn35780(m,p,ab,l,G)
a=m.M
goto g
au:H=l0+6
goto av
y:ac=int32(*_u16(a,uint32(q)))
if ac!=0{ad=n
r=ac
goto A
}
I=1
goto h
z:I=1
goto h
B:bb= *_i32(a,uint32(int32(uint32(r)>>3)&8188)+uint32(_consts[39]))
if int32(uint32(bb)>>(uint(r)%32))&1!=0{q=q+2
n=ad
goto x
}
goto C
D: *_i32(a,uint32(l1))=1
h=i
goto b
F:t=bh
goto G
H:L=af
goto I
J:u=ag
goto K
L:bi= *_i32(a,uint32(l0)+16)
if K&2!=0{goto aw
}
ak=bi
ax:Fn35272(m,L<<1+ak,J,u)
a=m.M
goto M
aw:ak=l0+6
goto ax
N:v=al
ay:am=int32(*_u8(a,uint32(v)))
if am==47{goto az
}
ao=am
aA:if ao!=0{v=v+1
goto ay
}
goto O
az:an=58
*_u8(a,uint32(v))=uint8(an)
ao=an
goto aA
P:ap=1
aq=Fn33584(m,l0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if aq!=0{f=aq
F=ap
goto c
}
w=ap
goto Q
R:at=base.B2i32(by<=as)
goto S
T:aw= -1
goto U
V: *_i32(a,uint32(y))=1
Q= -1
goto k
W: *_i32(a,uint32(y))=17
Q= -1
goto k
X:aA=O
goto Y
Z: *_i32(a,uint32(l1))=1
f=0
F=w
goto c
ab:z=int32(*_u16(a,uint32(g)))
if uint32(z)<=127{goto aB
}
aC:aD=0
aD: *_u8(a,uint32(aB))=uint8(aD)
aE=g+2
aF=b+17
aG=k-1
goto ac
aB:bS= *_i32(a,uint32(int32(uint32(z)>>3)&8188)+uint32(_consts[39]))
if int32(uint32(bS)>>(uint(z)%32))&1!=0{aD=z
goto aD
}
goto aC
ae:bT= *_i32(a,uint32(int32(uint32(C)>>3)&8188)+uint32(_consts[39]))
if int32(uint32(bT)>>(uint(C)%32))&1!=0{aI=C
goto ag
}
goto af
ah:bU= *_i32(a,uint32(int32(uint32(D)>>3)&8188)+uint32(_consts[39]))
if int32(uint32(bU)>>(uint(D)%32))&1!=0{aJ=D
goto aj
}
goto ai
ak:E=al
aE:aL=int32(*_u8(a,uint32(E)))
if aL==47{goto aF
}
aN=aL
aG:if aN!=0{E=E+1
goto aE
}
goto al
aF:aM=58
*_u8(a,uint32(E))=uint8(aM)
aN=aM
goto aG
am:aP=g
goto an
ao:aQ=1
goto ap
}
func Fn35970(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,af,c,ag,ah,A,B,f,i,q,j,C,r,D,ai,E int32
var s,aj,F,ak,al,G,H,t,am,I,an,ao,J,ap,aq,ar int32
var k,as,u,at,au,l,K,g,d,L,N,av,O,aw,P,ax int32
var ay,v,Q,n,R,az,S,aA,aB,e,aC,aD,b,aE,T,aF int32
var U,aG,aH,aI,aJ,aK,aL,w,aM,aN,aO,aP,aQ,V,aR,aS int32
var aT,W,aU,aV,aW,X,Y,x,aX,aY,aZ,o,a0,Z,y,aa int32
var a1,a2,z,ab,ac,a3,ad,a4,a5,a6,a7,a8,h,a9,ba,bb int32
var bc int32
var ae,bd,be int64
_,_,_=at,aV,a9
p=0
af=m.G0
c=af-32
m.G0=c
ag=int32(*(*uint8)(unsafe.Add(a,_consts[164])))
if ag&1!=0{goto g
}
h:if l2==0{goto i
}
j:f= *_i32(a,uint32(l0))
i= *_i32(a,uint32(f)+36)
if i==0{goto c
}
if l1!=i{goto k
}
C=i
r=p
l:D= *_i32(a,uint32(C)+44)
if r==0{goto m
}
*_i32(a,uint32(r)+44)=D
n:ai= *_i32(a,uint32(f)+32)
if ai!=l1{goto c
}
*_i32(a,uint32(f)+32)=0
c:E= *_i32(a,uint32(f)+172)
if E!=0{goto o
}
p:H= *(*int32)(unsafe.Add(a,_consts[165]))
if H!=0{goto q
}
r:ap= *_i32(a,uint32(l1)+32)
if ap!=3{goto e
}
aq= *_i32(a,uint32(l1))
ar=m.G0
k=ar-16
m.G0=k
as= *_i32(a,uint32(l0))
u= *_i32(a,uint32(as)+40)
at=Fn36101(m,aq,1,k+12)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
l= *_i32(a,uint32(u))
if l<=0{goto f
}
K=l&3
g= *_i32(a,uint32(k)+12)
if 4<=uint32(l){goto s
}
Q=p
t:n=Q<<3+u+4
R=K
u:az= *_i32(a,uint32(n))
if g==az{goto v
}
w:S=R-1
if S!=0{n=n+8
R=S
goto u
}
f:m.G0=k+16
if l3==0{goto e
}
aA= *_i32(a,uint32(l1))
aB=m.G0
e=aB-32
m.G0=e
aC=int32(*(*uint8)(unsafe.Add(a,_consts[164])))
if aC&1!=0{goto x
}
y:b=Fn35964(m,l0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if b==0{goto b
}
T= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(T)+8)
U=aF+1
*_i32(a,uint32(T)+8)=U
*_i32(a,uint32(e)+20)=66
*_i32(a,uint32(e)+16)=U
aG=Fn36067(m,b,8708745,e+16)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG== -1{goto z
}
aJ=Fn35917(m,l0,0,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ!=0{goto A
}
*_i32(a,uint32(e))=66
w=l0+4
aM=Fn36067(m,b,8390571,e)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM== -1{goto B
}
*_i32(a,uint32(w))=0
aP=Fn36071(m,aA,b,3)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!= -1{goto b
}
*_i32(a,uint32(w))= -1
b:m.G0=e+32
e:V= *_i32(a,uint32(l1)+40)
if V!=0{goto C
}
D:aS= *_i32(a,uint32(l1)+36)
Fn35991(m,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
W= *_i32(a,uint32(l0))
if l2!=0{goto E
}
Y=W
F:x= *_i32(a,uint32(l1))
aX= *_i32(a,uint32(Y))
if x!=aX{goto G
}
Fn36100(m,x)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
H:o= *_i32(a,uint32(l1)+28)
if o!=0{goto I
}
J:Fn36083(m,l1,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=int32(*(*uint8)(unsafe.Add(a,_consts[164])))
if a6&1==0{goto d
}
Fn36001(m,1,9769165,0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
d:m.G0=c+32
return
g: *_i32(a,uint32(c)+20)=l3
*_i32(a,uint32(c)+16)=l2
Fn36001(m,1,9772556,c+16)
a=m.M
ah=m.ExcPending
if ah==0{goto h
}
a:return
K:a8=m.G0
h=a8-16
m.G0=h
*_i64(a,uint32(h)+8)=0
ae=1000000000
a9=Fn37745(m,0,ae,h+8)
a=m.M
bd= *_i64(a,uint32(h)+8)
be=base.I64_div_u_s(bd,ae)
m.G0=h+16
*_i64(a,uint32(l1)+16)=be
ba=int32(*(*uint8)(unsafe.Add(a,_consts[164])))
if ba&1==0{goto d
}
bb= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(c))=bb
Fn36001(m,1,9770550,c)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto d
i:A= *_i32(a,uint32(l1)+4)
B=1
*_i32(a,uint32(l1)+4)=A-B
if B<A{goto K
}
goto j
k:q=i
L:j= *_i32(a,uint32(q)+44)
if j==0{goto c
}
if l1!=j{q=j
goto L
}
C=j
r=q
goto l
m: *_i32(a,uint32(f)+36)=D
goto n
o:s=E
M:aj= *_i32(a,uint32(l1))
F= *_i32(a,uint32(s)+4)
ak= *_i32(a,uint32(F)+4)
m.T0[ak].(func(*base.Module,int32,int32,int32))(m,l0,aj,F)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
G= *_i32(a,uint32(s))
if G!=0{s=G
goto M
}
goto p
q:t=H
N:am= *_i32(a,uint32(l1))
I= *_i32(a,uint32(t)+4)
an= *_i32(a,uint32(I)+4)
m.T0[an].(func(*base.Module,int32,int32,int32))(m,l0,am,I)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
J= *_i32(a,uint32(t))
if J!=0{t=J
goto N
}
goto r
s:d=u+28
L=p
O:N=d-24
av= *_i32(a,uint32(N))
if g==av{goto P
}
Q:O=d-16
aw= *_i32(a,uint32(O))
if g==aw{goto R
}
S:P=d-8
ax= *_i32(a,uint32(P))
if g==ax{goto T
}
U:ay= *_i32(a,uint32(d))
if g==ay{goto V
}
W:v=L+4
if l&2147483644!=v{d=d+32
L=v
goto O
}
if K==0{goto f
}
Q=v
goto t
P: *_i32(a,uint32(N))= -1
goto Q
R: *_i32(a,uint32(O))= -1
goto S
T: *_i32(a,uint32(P))= -1
goto U
V: *_i32(a,uint32(d))= -1
goto W
v: *_i32(a,uint32(n))= -1
goto w
x:Fn36001(m,1,9763498,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto y
z: *_i32(a,uint32(l0)+4)= -3
Fn36070(m,b,1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
A:Fn36070(m,b,1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
B: *_i32(a,uint32(w))= -3
Fn36070(m,b,1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
C:Fn36070(m,V,1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto D
E:aU= *_i32(a,uint32(W)+12)
aV=Fn36053(m,aU,23091)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
X= *_i32(a,uint32(l0))
*_i32(a,uint32(X)+12)=0
Y=X
goto F
G:Fn36098(m,x)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto H
I:a0= *_i32(a,uint32(o))
if a0==0{goto X
}
Z=o
y=12
aa=0
Y:a1= *_i32(a,uint32(Z)+8)
Fn36084(m,a1,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
z= *_i32(a,uint32(l1)+28)
ab=aa+1
ac=12
a3= *_i32(a,uint32(y+z))
if a3!=0{Z=z+ab*ac
y=y+ac
aa=ab
goto Y
}
ad=z
Z:Fn36083(m,ad,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto J
X:ad=o
goto Z
}
func Fn37071(m*base.Module,l0 int32,l1 int32){a:=m.M
var aO,z,c,b,aP,d,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ int32
var a0,a1,a2,a3,a4,A int32
var a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,B,i,j,k int64
var l,C,D,E,F,G,H,I,J,K,L,N,bh,bi,bj,bk int64
var O,e,P,Q,f,R,S,bl,bm,T,U,V,W,X,g,Y int64
var Z,h,aa,ab,bn,bo,ac,ad,ae,af,ag,ah,ai,bp,bq,aj int64
var ak,al,am,an,ao,ap,aq,ar,n,o,p,as,br,bs,at,au int64
var av,aw,ax,ay,az,q,r,s,aA,bt,bu,aB,aC,aD,aE,aF int64
var aG,t,u,v,aH,bv,bw,aI,aJ,aK,aL,aM,w,x,y,aN int64
var bx,by,bz,bA,bB,bC,bD,bE int64
aO=m.G0
z=128
c=aO-z
base.MemoryCopy(m,c,l1,z)
a5= *_i64(a,uint32(l0)+88)
a6= *_i64(a,uint32(l0)+80)
a7= *_i64(a,uint32(l0)+72)
a8= *_i64(a,uint32(l0)+64)
a9= *_i64(a,uint32(l0)+56)
ba= *_i64(a,uint32(l0)+48)
bb= *_i64(a,uint32(l0)+40)
bc= *_i64(a,uint32(l0)+32)
bd= *_i64(a,uint32(l0)+24)
be= *_i64(a,uint32(l0)+16)
bf= *_i64(a,uint32(l0)+8)
bg= *_i64(a,uint32(l0))
b=0
B=bg
i=a9
j=ba
k=bb
l=bc
C=a5^6620516959819538809
D=a7^ -7276294671716946913
E=a8^5840696475078001361
F=bd
G=be
H=bf
I= -6534734903238641935
J=a6^2270897969802886507
K=4354685564936845355
L= -4942790177534073029
N=7640891576956012808
for{aP= *_i32(a,uint32(b)+uint32(_consts[166]))
d=3
bh= *_i64(a,uint32(c+aP<<(uint(d)%32)))
aQ= *_i32(a,uint32(b)+uint32(_consts[167]))
bi= *_i64(a,uint32(c+aQ<<(uint(d)%32)))
aR= *_i32(a,uint32(b)+uint32(_consts[168]))
bj= *_i64(a,uint32(c+aR<<(uint(d)%32)))
aS= *_i32(a,uint32(b)+uint32(_consts[169]))
bk= *_i64(a,uint32(c+aS<<(uint(d)%32)))
O=bk+(i+F)
e=32
P=base.I64_rotl(C^O,e)
Q=I+P
f=40
R=base.I64_rotl(Q^i,f)
S=bj+(R+O)
aT= *_i32(a,uint32(b)+uint32(_consts[170]))
bl= *_i64(a,uint32(c+aT<<(uint(d)%32)))
aU= *_i32(a,uint32(b)+uint32(_consts[171]))
bm= *_i64(a,uint32(c+aU<<(uint(d)%32)))
T=bm+(B+l)
U=base.I64_rotl(E^T,e)
V=N+U
W=base.I64_rotl(V^l,f)
X=bl+(W+T)
g=48
Y=base.I64_rotl(X^U,g)
Z=Y+V
h=1
aa=base.I64_rotl(Z^W,h)
ab=bi+(S+aa)
aV= *_i32(a,uint32(b)+uint32(_consts[172]))
bn= *_i64(a,uint32(c+aV<<(uint(d)%32)))
aW= *_i32(a,uint32(b)+uint32(_consts[173]))
bo= *_i64(a,uint32(c+aW<<(uint(d)%32)))
ac=bo+(j+G)
ad=base.I64_rotl(J^ac,e)
ae=K+ad
af=base.I64_rotl(ae^j,f)
ag=bn+(af+ac)
ah=base.I64_rotl(ag^ad,g)
ai=base.I64_rotl(ab^ah,e)
aX= *_i32(a,uint32(b)+uint32(_consts[174]))
bp= *_i64(a,uint32(c+aX<<(uint(d)%32)))
aY= *_i32(a,uint32(b)+uint32(_consts[175]))
bq= *_i64(a,uint32(c+aY<<(uint(d)%32)))
aj=bq+(k+H)
ak=base.I64_rotl(D^aj,e)
al=L+ak
am=base.I64_rotl(al^k,f)
an=bp+(am+aj)
ao=base.I64_rotl(an^ak,g)
ap=ao+al
aq=ai+ap
ar=base.I64_rotl(aq^aa,f)
n=bh+(ar+ab)
o=base.I64_rotl(n^ai,g)
p=o+aq
as=base.I64_rotl(p^ar,h)
aZ= *_i32(a,uint32(b)+uint32(_consts[176]))
br= *_i64(a,uint32(c+aZ<<(uint(d)%32)))
a0= *_i32(a,uint32(b)+uint32(_consts[177]))
bs= *_i64(a,uint32(c+a0<<(uint(d)%32)))
at=base.I64_rotl(P^S,g)
au=at+Q
av=base.I64_rotl(au^R,h)
aw=bs+(av+ag)
ax=base.I64_rotl(aw^ao,e)
ay=ax+Z
az=base.I64_rotl(ay^av,f)
q=br+(az+aw)
r=base.I64_rotl(q^ax,g)
s=r+ay
aA=base.I64_rotl(s^az,h)
a1= *_i32(a,uint32(b)+uint32(_consts[178]))
bt= *_i64(a,uint32(c+a1<<(uint(d)%32)))
a2= *_i32(a,uint32(b)+uint32(_consts[179]))
bu= *_i64(a,uint32(c+a2<<(uint(d)%32)))
aB=ae+ah
aC=base.I64_rotl(aB^af,h)
aD=bu+(aC+an)
aE=base.I64_rotl(aD^Y,e)
aF=aE+au
aG=base.I64_rotl(aF^aC,f)
t=bt+(aG+aD)
u=base.I64_rotl(t^aE,g)
v=u+aF
aH=base.I64_rotl(v^aG,h)
a3= *_i32(a,uint32(b)+uint32(_consts[180]))
bv= *_i64(a,uint32(c+a3<<(uint(d)%32)))
a4= *_i32(a,uint32(b)+uint32(_consts[181]))
bw= *_i64(a,uint32(c+a4<<(uint(d)%32)))
aI=base.I64_rotl(am^ap,h)
aJ=bw+(aI+X)
aK=base.I64_rotl(aJ^at,e)
aL=aK+aB
aM=base.I64_rotl(aL^aI,f)
w=bv+(aM+aJ)
x=base.I64_rotl(w^aK,g)
y=x+aL
aN=base.I64_rotl(y^aM,h)
A=b- -64
if A!=768{b=A
B=w
i=aA
j=aH
k=aN
l=as
C=x
D=r
E=u
F=n
G=q
H=t
I=v
J=o
K=y
L=p
N=s
continue
}
break
break
}
bx= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=w^bx^s
by= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=t^by^p
bz= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=q^bz^y
bA= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l0)+24)=n^bA^v
bB= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+32)=as^bB^u
bC= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=aN^bC^r
bD= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=aH^bD^o
bE= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l0)+56)=aA^bE^x
return
}
func Fn37562(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ad,az,bS,n,ae,bT,aA,bU,c,af,bV,aB,b,bW,bX,o int32
var bY,bZ,aC,aD,b0,b1,aE,x,aF,aG,b2,d,aH,aI,ag,y int32
var e,b3,b4,aJ,aK,z,A,ah,B,b5,b6,aL,aM,p,aN,h int32
var aO,C,ai,b7,b8,aP,aQ,D,aR,aj,E,ak,aS,aT,aU,q int32
var F,al,G,H,I,aV,aW,r,aX,f,aY,aZ,a0,s,a1,J int32
var am,b9,ca,a2,a3,i,cb,cc,a4,an,a5,a6,a7,a8,a9,ba int32
var K,L,bb,bc,bd,N,O,be,ao,bf,bg,bh,ap,aq,ar,bi int32
var as,P,at,bj,au,bk,j,Q,k,R,S,T,U,bl,t,bm int32
var u,cd,ce,V,av,v,cf,cg,bn,g,bo,w,aw,l,ch,ci int32
var bp,bq,W,X,br,bs,bt,bu,bv,Y,Z,aa,bw,cj,ck,bx int32
var cl,by,bz,cm,bA,cn,bB,bC,co,cp,cq,cr,bD,bE,cs,bF int32
var ct,bG,cu,bH,cv,ax,cw,cx,ab,bI,bJ,bK,bL,bM,cy,cz int32
var cA,ac,bN,bO,bP,bQ,bR,cB,cC,ay int32
ad=0
az= *_i32(a,uint32(l0)+72)
bS= *_i32(a,uint32(l0)+32)
n= *_i32(a,uint32(l0)+20)
ae=bS-n
if uint32(az)<=uint32(ae){c=az
goto d
}
if 4<=uint32(ae){goto k
}
l:aA=1
*_i32(a,uint32(l0)+20)=n+aA
bU= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=bU+aA
return 0
d:af= *_i32(a,uint32(l0)+48)
bV= *_i32(a,uint32(l0)+64)
aB= *_i32(a,uint32(l0))
b=aB+n
bW=int32(*_u8(a,uint32(b)+2))
bX=int32(*_u8(a,uint32(b)))
o=2
bY= *_i32(a,uint32(bX<<(uint(o)%32))+uint32(_consts[182]))
bZ=int32(*_u8(a,uint32(b)+1))
aC=bY^bZ
aD=bW<<8^aC
b0=int32(*_u8(a,uint32(b)+3))
b1= *_i32(a,uint32(b0<<(uint(o)%32))+uint32(_consts[182]))
aE=af+bV&(aD^b1<<5)<<(uint(o)%32)
x= *_i32(a,uint32(aE)+uint32(_consts[183]))
aF=af+aC&1023<<(uint(o)%32)
aG= *_i32(a,uint32(aF))
b2= *_i32(a,uint32(l0)+16)
d=b2+n
*_i32(a,uint32(aF))=d
aH=af+aD&65535<<(uint(o)%32)
aI= *_i32(a,uint32(aH)+uint32(_consts[184]))
*_i32(a,uint32(aH)+uint32(_consts[184]))=d
*_i32(a,uint32(aE)+uint32(_consts[183]))=d
ag=1
y=d-aG
e= *_i32(a,uint32(l0)+60)
if uint32(e)<=uint32(y){z=ag
A=ad
ah=ag
goto e
}
b3=int32(*_u8(a,uint32(b-y)))
b4=int32(*_u8(a,uint32(b)))
if b3!=b4{z=ag
A=ad
ah=1
goto e
}
aJ=2
*_i32(a,uint32(l1))=aJ
aK=1
*_i32(a,uint32(l1)+4)=y-aK
z=aJ
A=aK
ah=0
e:if aG==aI{goto a
}
B=d-aI
if uint32(e)<=uint32(B){goto a
}
b5=int32(*_u8(a,uint32(b-B)))
b6=int32(*_u8(a,uint32(b)))
if b5!=b6{goto a
}
aL=3
aM=1
*_i32(a,uint32(l1+A<<(uint(aL)%32))+4)=B-aM
p=aL
aN=0-B
h=A+aM
m:if uint32(p)<uint32(c){goto n
}
D=p
o: *_i32(a,uint32(l1+h<<3-8))=D
if D!=c{ao=D
bf=h
goto f
}
p:aR= *_i32(a,uint32(l0)+52)
aj= *_i32(a,uint32(l0)+56)
E=aR+aj<<3
ak=E+4
aS=d-x
if uint32(e)<=uint32(aS){N=E
O=ak
goto b
}
aT= *_i32(a,uint32(l0)+68)
if aT==0{N=E
O=ak
goto b
}
aU=0
q=aS
F=aU
al=x
G=aU
H=E
I=ak
aV=aT
q:if uint32(aj)<uint32(q){goto r
}
aW=0
s:r=aR+(aj-q+aW)<<3
aX=b-q
if uint32(F)<uint32(G){goto t
}
f=G
u:aY=int32(*_u8(a,uint32(aX+f)))
aZ=int32(*_u8(a,uint32(f+b)))
if aY!=aZ{goto v
}
a0=f+1
if uint32(a0)<uint32(c){goto w
}
s=a0
x:if f==s-1{i=s
goto g
}
a1=0
J=f+(b+1)
am=f^ -1
y:b9=int32(*_u8(a,uint32(J+(a1-q))))
ca=int32(*_u8(a,uint32(J)))
if b9==ca{goto z
}
i=0-am
g:if i==c{goto A
}
cb=int32(*_u8(a,uint32(i+b)))
cc=int32(*_u8(a,uint32(i+aX)))
a4=cc
an=i
a5=cb
B:a6=255
if uint32(a4&a6)<uint32(a5&a6){goto C
}
*_i32(a,uint32(I))=al
a8=r
a9=an
ba=G
K=H
L=r
D:bb=aV-1
if bb==0{N=K
O=L
goto b
}
bc= *_i32(a,uint32(a8))
bd=d-bc
if uint32(bd)<uint32(e){q=bd
F=a9
al=bc
G=ba
H=K
I=L
aV=bb
goto q
}
N=K
O=L
b:be=0
*_i32(a,uint32(O))=be
*_i32(a,uint32(N))=be
E:cr= *_i32(a,uint32(l0)+20)
bD=1
bE=cr+bD
*_i32(a,uint32(l0)+20)=bE
cs= *_i32(a,uint32(l0)+56)
bF=cs+bD
ct= *_i32(a,uint32(l0)+60)
if bF!=ct{goto F
}
bG=0
G: *_i32(a,uint32(l0)+56)=bG
cu= *_i32(a,uint32(l0)+16)
if cu+bE!= -1{ay=h
goto h
}
bH=h
H:cv= *_i32(a,uint32(l0)+60)
ax=cv^ -1
cw= *_i32(a,uint32(l0)+84)
if cw!=0{goto I
}
J:cz= *_i32(a,uint32(l0)+88)
if cz!=0{goto K
}
L:cC= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=cC-ax
ay=bH
h:return ay
k:bT= *_i32(a,uint32(l0)+80)
if bT!=1{c=ae
goto d
}
goto l
A:cp= *_i32(a,uint32(r))
*_i32(a,uint32(H))=cp
cq= *_i32(a,uint32(r)+4)
*_i32(a,uint32(I))=cq
goto E
f:bg= *_i32(a,uint32(l0)+68)
bh= *_i32(a,uint32(l0)+52)
ap= *_i32(a,uint32(l0)+56)
aq=3
ar=l1+bf<<(uint(aq)%32)
if uint32(ao)<=uint32(aq){goto M
}
bi=ao
N:as=0
P=bh+ap<<3
at=P+4
if bg==as{Y=ar
Z=P
aa=at
goto c
}
bj=d-x
if uint32(e)<=uint32(bj){Y=ar
Z=P
aa=at
goto c
}
au=x
bk=bg
j=ar
Q=bi
k=bj
R=P
S=at
T=as
U=as
O:if uint32(ap)<uint32(k){goto P
}
bl=0
Q:t=bh+(ap-k+bl)<<3
bm=b-k
if uint32(U)<uint32(T){goto R
}
u=T
S:cd=int32(*_u8(a,uint32(bm+u)))
ce=int32(*_u8(a,uint32(b+u)))
if cd!=ce{w=j
aw=Q
l=u
goto i
}
V=u+1
if uint32(V)<uint32(c){goto T
}
av=V
U:if uint32(c)<=uint32(V){g=av
goto j
}
v=V
V:cf=int32(*_u8(a,uint32(v+(b-k))))
cg=int32(*_u8(a,uint32(b+v)))
if cf==cg{goto W
}
g=v
j:if uint32(g)<=uint32(Q){w=j
aw=Q
l=g
goto i
}
*_i32(a,uint32(j))=g
*_i32(a,uint32(j)+4)=k-1
bo=j+8
if c==g{goto X
}
w=bo
aw=g
l=g
i:ch=int32(*_u8(a,uint32(l+bm)))
ci=int32(*_u8(a,uint32(b+l)))
if uint32(ch)<uint32(ci){goto Y
}
*_i32(a,uint32(S))=au
bq=t
W=R
X=t
br=T
bs=l
Z:bt=bk-1
if bt==0{Y=w
Z=W
aa=X
goto c
}
bu= *_i32(a,uint32(bq))
bv=d-bu
if uint32(bv)<uint32(e){au=bu
bk=bt
j=w
Q=aw
k=bv
R=W
S=X
T=br
U=bs
goto O
}
Y=w
Z=W
aa=X
c:bw=0
*_i32(a,uint32(aa))=bw
*_i32(a,uint32(Z))=bw
bx=Y
aa:cl= *_i32(a,uint32(l0)+20)
by=1
bz=cl+by
*_i32(a,uint32(l0)+20)=bz
cm= *_i32(a,uint32(l0)+56)
bA=cm+by
cn= *_i32(a,uint32(l0)+60)
if bA!=cn{goto ab
}
bB=0
ac: *_i32(a,uint32(l0)+56)=bB
bC=(bx-l1)>>3
co= *_i32(a,uint32(l0)+16)
if co+bz!= -1{ay=bC
goto h
}
bH=bC
goto H
a:if ah!=0{ao=z
bf=ad
goto f
}
p=z
aN=0-y
h=1
goto m
n:aO=0
C=aB+(p+n)
ai=aO-p
ad:b7=int32(*_u8(a,uint32(C)))
b8=int32(*_u8(a,uint32(C+aN)))
if b7!=b8{goto ae
}
aP=1
aQ=ai-aP
if aO-c!=aQ{C=C+aP
ai=aQ
goto ad
}
*_i32(a,uint32(l1+h<<3-8))=c
goto p
ae:D=0-ai
goto o
r:aW=e
goto s
t:f=F
goto u
v:a4=aY
an=f
a5=aZ
goto B
w:s=c
goto x
z:a2=1
a3=am-a2
if a3!=a1-s{J=J+a2
am=a3
goto y
}
i=s
goto g
C: *_i32(a,uint32(H))=al
a7=r+4
a8=a7
a9=F
ba=an
K=a7
L=I
goto D
M:bi=aq
goto N
X:cj= *_i32(a,uint32(t))
*_i32(a,uint32(R))=cj
ck= *_i32(a,uint32(t)+4)
*_i32(a,uint32(S))=ck
bx=bo
goto aa
P:bl=e
goto Q
R:u=U
goto S
T:av=c
goto U
W:bn=v+1
if uint32(bn)<uint32(c){v=bn
goto V
}
g=av
goto j
Y: *_i32(a,uint32(R))=au
bp=t+4
bq=bp
W=bp
X=S
br=l
bs=U
goto Z
ab:bB=bA
goto ac
F:bG=bF
goto G
I:cx= *_i32(a,uint32(l0)+48)
ab=cx
bI=0
af:bJ= *_i32(a,uint32(ab))
bK=bJ-ax
if uint32(bK)<=uint32(bJ){goto ag
}
bL=0
ah: *_i32(a,uint32(ab))=bL
bM=bI+1
cy= *_i32(a,uint32(l0)+84)
if uint32(bM)<uint32(cy){ab=ab+4
bI=bM
goto af
}
goto J
ag:bL=bK
goto ah
K:cA= *_i32(a,uint32(l0)+52)
ac=cA
bN=0
ai:bO= *_i32(a,uint32(ac))
bP=bO-ax
if uint32(bP)<=uint32(bO){goto aj
}
bQ=0
ak: *_i32(a,uint32(ac))=bQ
bR=bN+1
cB= *_i32(a,uint32(l0)+88)
if uint32(bR)<uint32(cB){ac=ac+4
bN=bR
goto ai
}
goto L
aj:bQ=bP
goto ak
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
