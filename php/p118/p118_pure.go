//go:build !arm64 && !amd64

package p118
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p117"
"unsafe"
)
func Fn3019(m*base.Module,l0 int32,l1 int32){a:=m.M
var a8,a9,ba,b,n,bb,bc,bd,be,c,bf,bg,bh,bi,bj,bk int32
var bl,ad,o,ae,bm,af,ag,ah,bn,bo,d,bp,bq,br,bs,e int32
var bt,bu,g,bv,bw,f,bx,by,i,bz,ai,p,aj,bA,bB,bC int32
var bD,bE,bF,bG,q,ak,al,K,j,bH,r,bI,am,bJ,bK,an int32
var bL,bM,ao,bN,bO,L,ap,s,aq,bP,bQ,ar,as,t,at,au int32
var u,v,w,bR,x,bS,av,bT,bU,aw,bV,bW,ax,bX,bY,N int32
var O,P,Q,ay,bZ,b0,R,az,aA,aB,y,b1,b2,k,b3,aC int32
var b4,aD,z,aE,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg int32
var ch,ci,cj,ck,cl,cm,cn,aF,co,cp,cq,cr,cs,ct,cu,cv int32
var cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,A,aG,aH,B int32
var l,C,cI,cJ,cK,aI,aJ,cL,cM,cN,aK,aL,cO,cP,cQ,aM int32
var aN,cR,cS,cT,S,T,D,U,aO,cU,cV,cW,V,aP,W,aQ int32
var aR,cX,aS,cY,cZ,c0,c1,c2,aT,c3,c4,c5,aU,h,c6,aV int32
var c7,E,aW,F,G,aX,c8,c9,X,da,db,aY,dc,Y,dd,de int32
var df,dg,Z,aa,aZ,ab,a0,H,a1,a2,ac,I,a3,a4,dh,a5 int64
var J,di,a6,a7,dj int64
a8=m.G0
a9=m.G4
if a8-a9<65536{goto i
}
ba=m.G0
b=ba-96
m.G0=b
n=0
*_i32(a,uint32(b)+84)=n
*_i64(a,uint32(b)+64)=0
*_i32(a,uint32(b)+56)=n
*_u8(a,uint32(b)+55)=uint8(n)
*_i32(a,uint32(b)+48)=n
bb= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+56
*_i32(a,uint32(b+20))=b+72
*_i32(a,uint32(b+24))=b- -64
*_i32(a,uint32(b+28))=b+55
*_i32(a,uint32(b+32))=b+48
*_i32(a,uint32(b))=b+92
*_i32(a,uint32(b)+4)=b+84
*_i32(a,uint32(b)+8)=b+60
*_i32(a,uint32(b)+12)=b+88
bc=Fn11538(m,bb,8835285,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc== -1{goto b
}
be= *_i32(a,uint32(b)+92)
c=Fn13252(m,27981064,be)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if c!=0{goto j
}
k:Fn11511(m,1,8776617,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
b:m.G0=b+96
return
i:base.Wasm_trap_unreachable()
for{}
a:return
l:bi= *_i32(a,uint32(b)+56)
if 2147483644<=uint32(bi){goto m
}
df= *_i64(a,uint32(b)+72)
if df<=0{goto n
}
dg= *_i64(a,uint32(b)+64)
if dg<0{goto o
}
ad= *_i32(a,uint32(c)+40)
o= *_i32(a,uint32(c)+48)
if o!=0{goto p
}
bn=Fn11470(m,1,ad)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
d=bn
q:bp= *_i32(a,uint32(b)+48)
bq= *_i32(a,uint32(c)+4)
m.T0[bq].(func(*base.Module,int32,int32))(m,d,bp)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(c)+36)
e=Fn11462(m,bs)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(c)+36)
g=Fn11462(m,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *_i32(a,uint32(c)+32)
f=Fn11462(m,bw)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(c)+32)
i=Fn11462(m,by)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
ai= *_i32(a,uint32(b)+84)
p= *_i32(a,uint32(b)+60)
aj= *_i32(a,uint32(c)+36)
if aj!=0{goto r
}
s:bA= *_i32(a,uint32(c)+36)
if uint32(bA)<uint32(p){goto t
}
if p==0{goto d
}
base.MemoryCopy(m,e,ai,p)
d:q= *_i32(a,uint32(c)+36)
if q==0{goto c
}
ak=q&3
al=0
if 4<=uint32(q){goto u
}
ap=al
v:s=ap+e
aq=ak
w:bP=int32(*_u8(a,uint32(s)))
bQ=bP^54
*_u8(a,uint32(s))=uint8(bQ)
ar=1
as=aq-ar
if as!=0{s=s+ar
aq=as
goto w
}
x:t= *_i32(a,uint32(c)+36)
if t==0{goto c
}
at=t&3
au=0
if 4<=uint32(t){goto y
}
O=au
z:P=O+e
Q=O+g
ay=at
A:bZ=int32(*_u8(a,uint32(P)))
b0=bZ^106
*_u8(a,uint32(Q))=uint8(b0)
R=1
az=ay-R
if az!=0{P=P+R
Q=Q+R
ay=az
goto A
}
c:aA=int32(*_u8(a,uint32(b)+55))
Z= *_i64(a,uint32(b)+64)
if Z==0{goto B
}
if aA&1!=0{H=Z
goto e
}
ab=Z
C:a0=base.I64_div_s(ab,int64(2))
H=a0+(ab-a0<<1)
e:a1=4026531840
a2=1
ac=int64(*_u32(a,uint32(c)+32))
I=base.I64_div_s(H-a2,ac)
a3=(I+a2)*ac
if a1<=a3{goto D
}
a4=a3
E:dh=base.I64_div_u_s(int64(9223372036854775807),ac)
if dh<=I{goto F
}
aB=base.I32_wrap_i64(a4)
G:y=Fn11462(m,aB)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2= *_i32(a,uint32(b)+56)
k=Fn11465(m,b2,1,4)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
aC= *_i32(a,uint32(b)+56)
if aC!=0{goto H
}
I:if 0<=I{goto J
}
K:aQ= *_i32(a,uint32(c)+36)
if aQ!=0{goto L
}
M:aR= *_i32(a,uint32(c)+36)
if aR!=0{goto N
}
O:cX= *_i32(a,uint32(b)+56)
aS=cX+4
if aS!=0{goto P
}
Q:Fn11415(m,e)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
Fn11415(m,g)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
Fn11415(m,k)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
c1= *_i32(a,uint32(c)+48)
if c1!=0{goto R
}
aT=d
S:Fn11415(m,aT)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
Fn11415(m,f)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
Fn11415(m,i)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
aU= *_i32(a,uint32(b)+64)
h=Fn11462(m,(aU+28)&-8)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
*_i32(a,uint32(h)+16)=aU
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
aV=h+20
c7=int32(*_u8(a,uint32(b)+55))
if c7==1{goto T
}
aW=base.I32_wrap_i64(H)
if aW!=0{goto U
}
f:dc= *_i32(a,uint32(b)+64)
Y=dc
g:dd=0
*_u8(a,uint32(h+Y+20))=uint8(dd)
Fn11415(m,y)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=h
goto b
j:bg=int32(*_u8(a,uint32(c)+44))
if bg&1!=0{goto l
}
goto k
m:Fn11511(m,3,8583808,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto b
n:Fn11511(m,4,9435437,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto b
o:Fn11511(m,5,9434711,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto b
p:ae=Fn11470(m,1,o+ad)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
af=1
ag=o-ae&(o-af)
ah=ae+ag
*_u8(a,uint32(ah-af))=uint8(ag)
d=ah
goto q
r:base.MemoryFill(m,e,int32(0),aj)
goto s
t:bB= *_i32(a,uint32(c)+4)
m.T0[bB].(func(*base.Module,int32,int32))(m,d,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(c)+8)
m.T0[bD].(func(*base.Module,int32,int32,int32))(m,d,ai,p)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(c)+12)
m.T0[bF].(func(*base.Module,int32,int32))(m,e,d)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto d
u:K=al
V:j=K+e
bH=int32(*_u8(a,uint32(j)))
r=54
bI=bH^r
*_u8(a,uint32(j))=uint8(bI)
am=j+1
bJ=int32(*_u8(a,uint32(am)))
bK=bJ^r
*_u8(a,uint32(am))=uint8(bK)
an=j+2
bL=int32(*_u8(a,uint32(an)))
bM=bL^r
*_u8(a,uint32(an))=uint8(bM)
ao=j+3
bN=int32(*_u8(a,uint32(ao)))
bO=bN^r
*_u8(a,uint32(ao))=uint8(bO)
L=K+4
if q&-4!=L{K=L
goto V
}
if ak==0{goto x
}
ap=L
goto v
y:u=au
W:v=u+g
w=u+e
bR=int32(*_u8(a,uint32(w)))
x=106
bS=bR^x
*_u8(a,uint32(v))=uint8(bS)
av=1
bT=int32(*_u8(a,uint32(w+av)))
bU=bT^x
*_u8(a,uint32(v+av))=uint8(bU)
aw=2
bV=int32(*_u8(a,uint32(w+aw)))
bW=bV^x
*_u8(a,uint32(v+aw))=uint8(bW)
ax=3
bX=int32(*_u8(a,uint32(w+ax)))
bY=bX^x
*_u8(a,uint32(v+ax))=uint8(bY)
N=u+4
if t&-4!=N{u=N
goto W
}
if at==0{goto c
}
O=N
goto z
B:aa=int64(*_u32(a,uint32(c)+32))
*_i64(a,uint32(b)+64)=aa
if aA&1!=0{H=aa
goto e
}
aZ=aa<<1
*_i64(a,uint32(b)+64)=aZ
ab=aZ
goto C
D:a4=a1
goto E
F:aB= -268435456
goto G
H:b4= *_i32(a,uint32(b)+88)
base.MemoryCopy(m,k,b4,aC)
goto I
J:a5=1
J=a5
X:aD= *_i32(a,uint32(b)+56)
z=base.I32_wrap_i64(J)
aE=8
*_i32(a,uint32(k+aD))=int32(uint32((z^base.I32_rotr(z,int32(16)))&-16711936)>>(uint(aE)%32))^base.I32_rotr(z,aE)
b5= *_i32(a,uint32(c)+4)
m.T0[b5].(func(*base.Module,int32,int32))(m,d,0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7= *_i32(a,uint32(c)+36)
b8= *_i32(a,uint32(c)+8)
m.T0[b8].(func(*base.Module,int32,int32,int32))(m,d,e,b7)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *_i32(a,uint32(c)+8)
m.T0[ca].(func(*base.Module,int32,int32,int32))(m,d,k,aD+4)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(c)+12)
m.T0[cc].(func(*base.Module,int32,int32))(m,f,d)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *_i32(a,uint32(c)+32)
cf= *_i32(a,uint32(c)+4)
m.T0[cf].(func(*base.Module,int32,int32))(m,d,0)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *_i32(a,uint32(c)+36)
ci= *_i32(a,uint32(c)+8)
m.T0[ci].(func(*base.Module,int32,int32,int32))(m,d,g,ch)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *_i32(a,uint32(c)+8)
m.T0[ck].(func(*base.Module,int32,int32,int32))(m,d,f,ce)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm= *_i32(a,uint32(c)+12)
m.T0[cm].(func(*base.Module,int32,int32))(m,f,d)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
aF= *_i32(a,uint32(c)+32)
if aF!=0{goto Y
}
Z:di= *_i64(a,uint32(b)+72)
if 2<=di{goto aa
}
ab:W= *_i32(a,uint32(c)+32)
if W!=0{goto ac
}
ad:if J!=I+a5{J=J+1
goto X
}
goto K
Y:base.MemoryCopy(m,i,f,aF)
goto Z
aa:a6=1
ae:co= *_i32(a,uint32(c)+32)
cp= *_i32(a,uint32(c)+4)
m.T0[cp].(func(*base.Module,int32,int32))(m,d,0)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr= *_i32(a,uint32(c)+36)
cs= *_i32(a,uint32(c)+8)
m.T0[cs].(func(*base.Module,int32,int32,int32))(m,d,e,cr)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu= *_i32(a,uint32(c)+8)
m.T0[cu].(func(*base.Module,int32,int32,int32))(m,d,f,co)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw= *_i32(a,uint32(c)+12)
m.T0[cw].(func(*base.Module,int32,int32))(m,f,d)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy= *_i32(a,uint32(c)+32)
cz= *_i32(a,uint32(c)+4)
m.T0[cz].(func(*base.Module,int32,int32))(m,d,0)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB= *_i32(a,uint32(c)+36)
cC= *_i32(a,uint32(c)+8)
m.T0[cC].(func(*base.Module,int32,int32,int32))(m,d,g,cB)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE= *_i32(a,uint32(c)+8)
m.T0[cE].(func(*base.Module,int32,int32,int32))(m,d,f,cy)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG= *_i32(a,uint32(c)+12)
m.T0[cG].(func(*base.Module,int32,int32))(m,f,d)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
A= *_i32(a,uint32(c)+32)
if A==0{goto h
}
aG=A&3
aH=0
if 4<=uint32(A){goto af
}
T=aH
ag:D=T+i
U=T+f
aO=aG
ah:cU=int32(*_u8(a,uint32(U)))
cV=int32(*_u8(a,uint32(D)))
cW=cU^cV
*_u8(a,uint32(D))=uint8(cW)
V=1
aP=aO-V
if aP!=0{D=D+V
U=U+V
aO=aP
goto ah
}
h:a7=a6+1
dj= *_i64(a,uint32(b)+72)
if a7<dj{a6=a7
goto ae
}
goto ab
af:B=aH
ai:l=B+i
C=B+f
cI=int32(*_u8(a,uint32(C)))
cJ=int32(*_u8(a,uint32(l)))
cK=cI^cJ
*_u8(a,uint32(l))=uint8(cK)
aI=1
aJ=l+aI
cL=int32(*_u8(a,uint32(C+aI)))
cM=int32(*_u8(a,uint32(aJ)))
cN=cL^cM
*_u8(a,uint32(aJ))=uint8(cN)
aK=2
aL=l+aK
cO=int32(*_u8(a,uint32(C+aK)))
cP=int32(*_u8(a,uint32(aL)))
cQ=cO^cP
*_u8(a,uint32(aL))=uint8(cQ)
aM=3
aN=l+aM
cR=int32(*_u8(a,uint32(C+aM)))
cS=int32(*_u8(a,uint32(aN)))
cT=cR^cS
*_u8(a,uint32(aN))=uint8(cT)
S=B+4
if A&-4!=S{B=S
goto ai
}
if aG==0{goto h
}
T=S
goto ag
ac:base.MemoryCopy(m,y+W*(z-1),i,W)
goto ad
L:base.MemoryFill(m,e,int32(0),aQ)
goto M
N:base.MemoryFill(m,g,int32(0),aR)
goto O
P:base.MemoryFill(m,k,int32(0),aS)
goto Q
R:c2=int32(*_u8(a,uint32(d-1)))
aT=d-c2
goto S
T:E= *_i32(a,uint32(b)+64)
if E==0{Y=E
goto g
}
base.MemoryCopy(m,aV,y,E)
Y=E
goto g
U:F=aV
G=y
aX=aW
aj:c8=int32(*_u8(a,uint32(G)))
c9=int32(*_u8(a,uint32(int32(uint32(c8)>>4))+uint32(_consts[0])))
*_u8(a,uint32(F))=uint8(c9)
X=1
da=int32(*_u8(a,uint32(G)))
db=int32(*_u8(a,uint32(da&15)+uint32(_consts[0])))
*_u8(a,uint32(F+X))=uint8(db)
aY=aX-X
if aY!=0{F=F+2
G=G+X
aX=aY
goto aj
}
goto f
goto f
}
func Fn4592(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var p,q,ad,ae,af,ag,ah,ai,B,a6,a7,aj,ak,al,am,C int32
var t,d,e,f,r,a,a8,a9,ba,an,bb,bc,bd,be,ao,bf int32
var u,D,E,F,G,ap,bg,H,I,aq,bh,bi,bj,g,J,K int32
var ar,L,as,N,O,bk,h,P,Q,R,at,v,bl,bm,S,T int32
var bn,w,bo,U,au,bp,bq,br,l,s,bs,V,av,bt,bu,bv int32
var bw,x,y,aw,ax,ay,az,aA,aB,W,bx,by,aC,aD,z,A int32
var X,aE,aF,aG,aH,aI,aJ,Y,bz,bA,aK,aL,Z,aM,aN,aO int32
var aP,aQ,aR,aS,aT,aU,aV,c,aa,aW,aX,aY,aZ,a0,a1,ab int32
var bB,bC,a2,a3,ac,a4,a5,bD,i,j,k,n,o int32
p= *(*int32)(unsafe.Add(b,uint32(l2)+4))
q= *(*int32)(unsafe.Add(b,uint32(l2)))
if uint32(p-q)<uint32(l1){goto l
}
if l1==0{k=l2
n=q
o=p
goto c
}
al=q
am=p
m:C=l0
t=l1
d=l2
e=al
f=am
n:r=t-1
a= *(*int32)(unsafe.Add(b,uint32(C)))
if a==0{goto o
}
if uint32(a)<=1105{goto p
}
if uint32(a+-8192)<=1602{goto q
}
if uint32(a-12288)<=981{goto r
}
if uint32(a-40884)<=7{goto s
}
if uint32(a-19968)<=20991{goto t
}
if uint32(a-63744)<=302{goto u
}
if uint32(a-65072)<=31{goto v
}
if uint32(a-65104)<=31{goto w
}
if uint32(a-65280)<=254{goto x
}
u=a-57344
if uint32(u)<=2148{goto y
}
if uint32(a-65040)<=9{goto z
}
if a!=7743{goto g
}
c=43196
a:aa=t+1
if uint32(f-e)<uint32(aa){goto A
}
ac=e
a4=f
B:a5=8
bD=c<<(uint(a5)%32)|int32(uint32(c&65280)>>(uint(a5)%32))
*(*uint16)(unsafe.Add(b,uint32(ac)))=uint16(bD)
i=ac+2
j=a4
d:if r!=0{C=C+4
t=r
e=i
f=j
goto n
}
k=d
n=i
o=j
c: *(*int32)(unsafe.Add(b,uint32(k)+4))=o
*(*int32)(unsafe.Add(b,uint32(k)))=n
return
l:ad= *(*int32)(unsafe.Add(b,uint32(l2)+24))
ae=1
af=p-ad-20
ag=int32(uint32(af)>>(uint(ae)%32))
if uint32(l1)<uint32(ag){goto C
}
ah=l1
D:ai=ah+af
B=Fn11479(m,ad,ae,ai,21)
b=m.M
a6=m.ExcPending
if a6!=0{goto e
}
if B==0{k=l2
n=q
o=p
goto c
}
a7= *(*int32)(unsafe.Add(b,uint32(l2)+24))
*(*int32)(unsafe.Add(b,uint32(l2)+24))=B
aj=20
ak=B+aj
al=ak+(q-a7)-aj
am=ai+ak
goto m
C:ah=ag
goto D
e:return
o:a8=0
*(*uint8)(unsafe.Add(b,uint32(e)))=uint8(a8)
i=e+1
j=f
goto d
E:if uint32(a)<=58565{goto F
}
aQ=a+6970
aR=65535
aS=96
aT=base.I32_div_u_s(aQ&aR,aS)
aU=(aQ-aT*aS)&aR
if 62<uint32(aU){goto G
}
aV=64
H:c=aT<<8+(aV+aU)+41216
goto a
j:X=t+3
if uint32(f-e)<uint32(X){goto I
}
Z=e
aM=f
J:aN=8
*(*int32)(unsafe.Add(b,uint32(Z)))=int32(uint32((A^base.I32_rotr(A,int32(16)))&-16711936)>>(uint(aN)%32))^base.I32_rotr(A,aN)
i=Z+4
j=aM
goto d
k:if uint32(z)<16777216{c=z
goto a
}
A=z
goto j
K:if 127<uint32(l){z=l
goto k
}
*(*uint8)(unsafe.Add(b,uint32(e)))=uint8(l)
i=e+1
j=f
goto d
h: *(*int32)(unsafe.Add(b,uint32(d)+4))=f
*(*int32)(unsafe.Add(b,uint32(d)))=e
Fn4757(m,a,3357,d)
b=m.M
bw=m.ExcPending
if bw!=0{goto e
}
x= *(*int32)(unsafe.Add(b,uint32(d)+4))
y= *(*int32)(unsafe.Add(b,uint32(d)))
if uint32(r)<=uint32(x-y){i=y
j=x
goto d
}
aw= *(*int32)(unsafe.Add(b,uint32(d)+24))
ax=1
ay=x-aw-20
az=int32(uint32(ay)>>(uint(ax)%32))
if uint32(r)<uint32(az){goto L
}
aA=r
M:aB=aA+ay
W=Fn11479(m,aw,ax,aB,21)
b=m.M
bx=m.ExcPending
if bx!=0{goto e
}
if W==0{k=d
n=y
o=x
goto c
}
by= *(*int32)(unsafe.Add(b,uint32(d)+24))
*(*int32)(unsafe.Add(b,uint32(d)+24))=W
aC=20
aD=W+aC
i=aD+(y-by)-aC
j=aB+aD
goto d
i:s=a-65536
if uint32(s)<=1048575{goto N
}
if l!=0{goto K
}
goto h
f:if 65407<uint32(a-128){l=h
goto i
}
if h!=0{l=h
goto i
}
P=217
Q=0
O:R=P+Q
at=1
v=R>>(uint(at)%32)
bl=int32(*(*uint16)(unsafe.Add(b,uint32(R&2147483646<<(uint(at)%32))+uint32(_consts[1]))))
if uint32(a)<uint32(bl){goto P
}
bm=int32(*(*uint16)(unsafe.Add(b,uint32(R<<1|2)+uint32(_consts[1]))))
if uint32(a&65535)<=uint32(bm){goto Q
}
S=P
T=v+1
R:if T<=S{P=S
Q=T
goto O
}
goto h
g:if 7981<uint32(a-11905){h=0
goto f
}
J=78
K=0
S:ar=J+K
L=int32(uint32(ar)>>1)
as=int32(*(*uint16)(unsafe.Add(b,uint32(ar&-2)+uint32(_consts[2]))))
if a<as{goto T
}
if uint32(a)<=uint32(as){goto U
}
N=J
O=L+1
V:if O<=N{J=N
K=O
goto S
}
h=0
goto f
b:if g!=0{l=g
goto i
}
goto g
W:bj=int32(*(*uint16)(unsafe.Add(b,uint32(G)+uint32(_consts[3]))))
g=bj+(a-ap)
goto b
X:bi=int32(*(*uint16)(unsafe.Add(b,uint32(an<<1)+uint32(_consts[4]))))
c=bi
goto a
Y:bh=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[5]))))
g=bh
goto b
p:if a!=505{goto Y
}
c=43199
goto a
q:if a!=8364{a9=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[6]))))
g=a9
goto b
}
c=41699
goto a
r:ba=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[7]))))
g=ba
goto b
s:an=(a+24652)&65535
if uint32(an)<7{goto X
}
c=65184
goto a
t:bb=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[8]))))
g=bb
goto b
u:if a<=63974{goto Z
}
switch a-63975{case 0:goto aa
default:case 10:goto ab
}
ac:if 29<uint32(a-64012){h=0
goto f
}
bc=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[9]))))
g=bc
goto b
ab:c=64928
goto a
aa:c=64927
goto a
ad:c=64925
goto a
Z:if a==63788{goto ae
}
if a==63865{goto ad
}
if a!=63893{goto ac
}
c=64926
goto a
ae:c=64924
goto a
v:bd=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[10]))))
g=bd
goto b
w:be=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[10]))))
g=be
goto b
x:ao=a&255
if ao==4{goto af
}
if ao==94{goto ag
}
if uint32(a-65281)<=92{goto ah
}
if 5<uint32(a-65504){h=0
goto f
}
bf=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[11]))))
g=bf
goto b
af:c=41447
goto a
ag:c=41387
goto a
ah:c=a-23392
goto a
y:if uint32(a)<59238{goto E
}
D=23
E=0
ai:F=int32(uint32(D+E)>>1)
G=F*6
ap=int32(*(*uint16)(unsafe.Add(b,uint32(G)+uint32(_consts[12]))))
if uint32(a)<uint32(ap){goto aj
}
bg=int32(*(*uint16)(unsafe.Add(b,uint32(G)+uint32(_consts[13]))))
if uint32(a&65535)<=uint32(bg){goto W
}
H=D
I=F+1
ak:if uint32(I)<uint32(H){D=H
E=I
goto ai
}
goto g
aj:H=F
I=E
goto ak
z:switch a-65041{case 0:c=42715
goto a
case 1:goto al
default:}
if uint32(a)<=65046{goto am
}
if 65049<=uint32(a){goto an
}
aq=a-22315
ao:c=aq
goto a
al:c=42714
goto a
am:c=a-22327
goto a
an:aq=42739
goto ao
U:bk=int32(*(*uint16)(unsafe.Add(b,uint32(L<<1)+uint32(_consts[14]))))
h=bk
goto f
T:N=L-1
O=K
goto V
Q:if v<0{goto h
}
bn=int32(*(*uint16)(unsafe.Add(b,uint32(v<<1)+uint32(_consts[15]))))
w=a-bn
bo=base.I32_div_u_s(w,int32(12600))
U=10
au=base.I32_div_u_s(w,U)
bp=base.I32_rem_u_s(au,int32(126))
bq=base.I32_div_u_s(w,int32(1260))
br=base.I32_rem_u_s(bq,U)
z=bo<<24+(bp<<8+(w-au*U)+33024|br<<16)-2127560656
goto k
P:S=v-1
T=Q
goto R
N:bs=base.I32_div_u_s(s,int32(12600))
V=10
av=base.I32_div_u_s(s,V)
bt=base.I32_rem_u_s(av,int32(126))
bu=base.I32_div_u_s(s,int32(1260))
bv=base.I32_rem_u_s(bu&65535,V)
A=bs<<24-1879048192|(bt<<8+(s-av*V)+33024|bv<<16)|3145776
goto j
L:aA=az
goto M
I:aE= *(*int32)(unsafe.Add(b,uint32(d)+24))
aF=1
aG=f-aE-20
aH=int32(uint32(aG)>>(uint(aF)%32))
if uint32(X)<uint32(aH){goto ap
}
aI=X
aq:aJ=aI+aG
Y=Fn11479(m,aE,aF,aJ,21)
b=m.M
bz=m.ExcPending
if bz!=0{goto e
}
if Y==0{k=d
n=e
o=f
goto c
}
bA= *(*int32)(unsafe.Add(b,uint32(d)+24))
*(*int32)(unsafe.Add(b,uint32(d)+24))=Y
aK=20
aL=Y+aK
Z=aL+(e-bA)-aK
aM=aL+aJ
goto J
ap:aI=aH
goto aq
F:aO=base.I32_div_u_s(u&65535,int32(94))
if uint32(u)<564{goto ar
}
aP=242
as:c=(aO+aP)<<8|(u-aO*94+161)&65535
goto a
ar:aP=170
goto as
G:aV=65
goto H
A:aW= *(*int32)(unsafe.Add(b,uint32(d)+24))
aX=1
aY=f-aW-20
aZ=int32(uint32(aY)>>(uint(aX)%32))
if uint32(aa)<uint32(aZ){goto at
}
a0=aa
au:a1=a0+aY
ab=Fn11479(m,aW,aX,a1,21)
b=m.M
bB=m.ExcPending
if bB!=0{goto e
}
if ab==0{k=d
n=e
o=f
goto c
}
bC= *(*int32)(unsafe.Add(b,uint32(d)+24))
*(*int32)(unsafe.Add(b,uint32(d)+24))=ab
a2=20
a3=ab+a2
ac=a3+(e-bC)-a2
a4=a3+a1
goto B
at:a0=aZ
goto au
}
func Fn5201(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aX,fy,cd,fz,fA,fB,ce,fC,aY,cf,fD,fE,cg,fF,aZ,fG int32
var fH,fI,ch,fJ,ci,fK,b,a0,fL,fM,cj,fN,ck,cl,fO,cm int32
var fP,cn,a1,a2,co,cp,fQ,cq,aA,cr,fR,cs,ct,cu,cv,g int32
var fS,fT,fU,fV,cw,fW,cx,cy,fX,R,S,fY,cz,aB,cA,cB int32
var fZ,f0,cC,f1,f2,f3,cD,f4,f5,aC,cE,a3,f6,f7,cF,f8 int32
var f9,ga,a4,a5,cG,gb,e,h,T,gc,cH,x,a6,cI,y,s int32
var cJ,gd,ge,cK,gf,gg,gh,cL,gi,a7,a8,cM,cN,cO,U,a9 int32
var cP,cQ,gj,gk,ba,cR,cS,cT,cU,bb,z,V,gl,bc,cV,cW int32
var W,gm,bd,cX,cY,be,cZ,bf,c0,t,X,c1,Y,l,A,c2 int32
var gn,gp,c3,gq,gr,gs,c4,gt,n,aD,Z,bg,c5,c6,bh,gu int32
var c7,aa,gv,gw,gx,aE,B,gy,c8,gz,gA,c9,gB,da,o,bi int32
var gC,bj,db,dc,bk,aF,ab,C,gD,bl,dd,de,ac,gE,bm,df int32
var dg,bn,dh,di,aG,D,dj,dk,dl,bo,dm,bp,dn,ad,aH,gF int32
var do,E,bq,dp,dq,gG,gH,gI,dr,F,gJ,ds,gK,gL,dt,gM int32
var du,gN,d,dv,dw,gO,dx,gP,dy,dz,aI,dA,gQ,dB,gR,G int32
var gS,ae,dC,gT,br,af,gU,gV,gW,gX,gY,dD,gZ,dE,g0,g1 int32
var dF,g2,bs,g3,g4,g5,dG,g6,g7,g8,dH,dI,dJ,g9,c,bt int32
var ha,hb,dK,hc,dL,dM,hd,dN,he,dO,bu,bv,dP,dQ,hf,dR int32
var aJ,dS,hg,dT,dU,dV,dW,i,hh,hi,hj,hk,dX,hl,dY,dZ int32
var hm,ag,ah,hn,d0,aK,d1,d2,ho,hp,d3,hq,hr,hs,d4,ht int32
var hu,aL,d5,bw,hv,hw,d6,hx,hy,hz,bx,by,d7,hA,f,j int32
var ai,hB,d8,H,bz,d9,I,u,ea,hC,hD,eb,hE,hF,hG,ec int32
var hH,bA,bB,ed,ee,ef,aj,bC,eg,eh,hI,hJ,bD,ei,ej,ek int32
var el,bE,J,ak,hK,bF,em,en,al,hL,bG,eo,ep,bH,eq,bI int32
var er,v,am,es,an,p,K,et,hM,hN,eu,hO,hP,hQ,ev,hR int32
var q,aM,ao,bJ,ew,ex,bK,hS,ey,ap,hT,hU,hV,aN,L,hW int32
var ez,hX,hY,eA,hZ,eB,r,bL,h0,bM,eC,eD,bN,aO,aq,N int32
var h1,bO,eE,eF,ar,h2,bP,eG,eH,bQ,eI,eJ,aP,O,eK,eL int32
var eM,bR,eN,bS,eO,as,aQ,h3,eP,P,bT,eQ,eR,h4,h5,h6 int32
var eS,Q,h7,eT,h8,h9,eU,ia,eV,ib,k,eW,eX,ic,eY,id int32
var eZ,e0,aR,e1,ie,e2,ig,ih,at,e3,ii,bU,au,ij,ik,il int32
var im,in,e4,io,e5,ip,iq,e6,ir,bV,is,it,iu,e7,iv,aS int32
var e8,iw,e9,ix,fa,iy,iz,fb,fc,iA,aT,iB,bW,bX,iC,fd int32
var aU,fe,ff,iD,fg,iE,iF,iG,fh,iH,iI,fi,iJ,iK,iL,aV int32
var iM,bY,fj,bZ,fk,b0,iN,b1,w,fl,av,iO,iP,iQ,iR,b2 int32
var iS,fm,iT,iU,fn,iV,b3,iW,iX,iY,iZ,b4,i0,aw,b5,ax int32
var i1,i2,i3,i4,b6,i5,fo,i6,i7,fp,i8,b7,i9,ja,jb,jc int32
var b8,jd,ay,b9,az,je,jf,jg,jh,ca,ji,fq,jj,jk,fr,jl int32
var cb,jm,jn,jo,jp,cc,jq,aW,fs,ft,jr int32
var js,fu,jt,fv,ju,fw,jv,fx int64
aX=0
*_u8(a,uint32(l0)+296)=uint8(aX)
*_i32(a,uint32(l0)+316)=aX
*(*int32)(unsafe.Add(a,_consts[16]))=l0
if l1==aX{goto O
}
*_i32(a,uint32(l0)+320)=360
aY= *_i32(a,uint32(l0))
cf= *(*int32)(unsafe.Add(a,_consts[17]))
fD= *_i32(a,uint32(cf)+152)
if uint32(fD)<=uint32(aY){goto P
}
Q:cg=Fn5233(m,aY)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
aZ= *_i32(a,uint32(l0))
if cg!=aZ{goto R
}
fG= *_i32(a,uint32(aZ)+16)
fH=Fn5218(m,aZ,fG+21)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
ch= *(*int32)(unsafe.Add(a,_consts[16]))
fJ= *_i32(a,uint32(ch)+320)
*_i32(a,uint32(ch)+320)=fH+fJ
f:ci= *_i32(a,uint32(l0)+236)
fK= *_i32(a,uint32(l0)+240)
if ci!=fK{goto S
}
d=ci
T:dv= *_i32(a,uint32(l0)+224)
if dv&8!=0{G=d
goto d
}
if d==0{goto U
}
if dv&4!=0{goto V
}
dy= *_i32(a,uint32(l0)+228)
if uint32(d)<9{goto r
}
dz=0-dy
if uint32(int32(uint32(dz)>>2))<=uint32(d){goto r
}
aI=dz
W:if uint32(d)<uint32(int32(uint32(aI)>>2)){aI=int32(uint32(aI)>>1)
goto W
}
dA= *(*int32)(unsafe.Add(a,_consts[16]))
gQ= *_i32(a,uint32(dA)+320)
*_i32(a,uint32(dA)+320)=gQ+(aI<<2+d<<5+4)&-8
G=d
d:if G!=0{goto X
}
Y:dJ= *_i32(a,uint32(l0)+180)
g9= *_i32(a,uint32(l0)+184)
if dJ!=g9{goto Z
}
k=dJ
aa:eW= *_i32(a,uint32(l0)+168)
if eW&8!=0{goto e
}
if k==0{goto e
}
if eW&4!=0{goto ab
}
eZ= *_i32(a,uint32(l0)+172)
if uint32(k)<9{goto s
}
e0=0-eZ
if uint32(int32(uint32(e0)>>2))<=uint32(k){goto s
}
aR=e0
ac:if uint32(k)<uint32(int32(uint32(aR)>>2)){aR=int32(uint32(aR)>>1)
goto ac
}
e1= *(*int32)(unsafe.Add(a,_consts[16]))
ie= *_i32(a,uint32(e1)+320)
*_i32(a,uint32(e1)+320)=ie+(aR<<2+k<<5+4)&-8
e:if k!=0{goto ad
}
ae:Fn5199(m,l0+4)
a=m.M
iA=m.ExcPending
if iA!=0{goto a
}
aT= *(*int32)(unsafe.Add(a,_consts[16]))
iB= *_i32(a,uint32(aT)+320)
bW= *_i32(a,uint32(l0)+300)
bX=iB+(bW<<2+4)&-8
*_i32(a,uint32(aT)+320)=bX
if bW!=0{goto af
}
bZ=aT
fk=bX
ag:b0= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(bZ)+320)=fk+b0<<4
if b0!=0{goto ah
}
ai:ft=0
*(*int32)(unsafe.Add(a,_consts[16]))=ft
*_u8(a,uint32(l0)+296)=uint8(ft)
jr= *_i32(a,uint32(l0)+320)
return jr
O: *_i32(a,uint32(l0)+320)=360
fy=1
*_u8(a,uint32(l0)+296)=uint8(fy)
cd= *_i32(a,uint32(l0))
fz= *_i32(a,uint32(cd)+16)
fA=Fn5218(m,cd,fz+21)
a=m.M
fB=m.ExcPending
if fB==0{ce= *(*int32)(unsafe.Add(a,_consts[16]))
fC= *_i32(a,uint32(ce)+320)
*_i32(a,uint32(ce)+320)=fA+fC
goto f
}
a:return 0
P:fE= *_i32(a,uint32(cf)+156)
if uint32(aY)<uint32(fE){goto f
}
goto Q
R: *_i32(a,uint32(l0))=cg
goto f
S:b=l0+216
a0=0
fL= *_i32(a,uint32(b)+24)
if fL==a0{goto aj
}
fW= *_i32(a,uint32(b)+12)
cx=fW<<2
cy=0-cx
if cy!=0{goto ak
}
al:R= *_i32(a,uint32(b)+16)
S= *_i32(a,uint32(b)+20)
fY= *_i32(a,uint32(b)+24)
if S==fY{goto am
}
f5=int32(*_u8(a,uint32(R)+8))
if f5==0{goto an
}
aC=0
cE=a0
ao:a3=aC+R
f6= *_i32(a,uint32(b)+12)
f7= *_i32(a,uint32(a3+16))
cF=(f6|f7)<<2
f8= *_i32(a,uint32(b)+16)
f9= *_i32(a,uint32(cF+f8))
*_i32(a,uint32(a3+12))=f9
ga= *_i32(a,uint32(b)+16)
*_i32(a,uint32(ga+cF))=aC
a4=cE+1
a5= *_i32(a,uint32(b)+20)
if uint32(a5)<=uint32(a4){goto ap
}
cG=aC+32
gb=int32(*_u8(a,uint32(a3+40)))
if gb!=0{aC=cG
cE=a4
goto ao
}
e=a5
h=a4
T=cG+R
aq:gc=int32(*_u8(a,uint32(b)+10))
if gc==0{goto ar
}
cO= *(*int32)(unsafe.Add(a,_consts[18]))
if cO==0{bf=e
goto t
}
U= *(*int32)(unsafe.Add(a,_consts[19]))
a9=12
cP=cO*a9
cQ=cP-a9
gj=base.I32_div_u_s(cQ,a9)
if gj&1==0{goto as
}
cU=U
bb=e
at:if uint32(cQ)<12{bf=bb
goto t
}
z=cU
V=bb
au:gl= *_i32(a,uint32(z))
if b==gl{goto av
}
W=V
aw:gm= *_i32(a,uint32(z+12))
if b==gm{goto ax
}
be=W
ay:cZ=z+24
if cZ!=U+cP{z=cZ
V=be
goto au
}
bf=be
t:c0=h+1
if uint32(e)<=uint32(c0){ad=h
goto g
}
t=T
X=c0
c1=e
Y=bf
l=h
A=T
az:c2= *_i32(a,uint32(A)+40)
if c2!=0{goto aA
}
dl=t
bo=c1
dm=Y
bp=l
aB:dn=X+1
if uint32(dn)<uint32(bo){t=dl
X=dn
c1=bo
Y=dm
l=bp
A=A+32
goto az
}
ad=bp
g: *_i32(a,uint32(b)+20)=ad
aH=ad
aC:gF=int32(*_u8(a,uint32(b)+10))
if gF==0{goto b
}
do= *(*int32)(unsafe.Add(a,_consts[18]))
if do==0{goto b
}
E= *(*int32)(unsafe.Add(a,_consts[19]))
bq=12
dp=do*bq
dq=dp-bq
gG=base.I32_div_u_s(dq,bq)
if gG&1==0{goto aD
}
dr=E
aE:if uint32(dq)<12{goto b
}
F=dr
aF:gJ= *_i32(a,uint32(F))
if gJ!=b{goto u
}
ds=F+4
gK= *_i32(a,uint32(ds))
if gK!=S{goto u
}
*_i32(a,uint32(ds))=aH
u:gL= *_i32(a,uint32(F+12))
if gL!=b{goto v
}
dt=F+16
gM= *_i32(a,uint32(dt))
if gM!=S{goto v
}
*_i32(a,uint32(dt))=aH
v:du=F+24
if du!=E+dp{F=du
goto aF
}
b:gN= *_i32(a,uint32(l0)+236)
d=gN
goto T
aj:fM=int32(*_u8(a,uint32(b)+8))
if fM&8!=0{goto b
}
cj=0
*_i32(a,uint32(b)+20)=cj
fN= *_i32(a,uint32(b)+12)
ck=fN<<2
cl=cj-ck
if cl!=0{goto aG
}
aH:cm=0
*_i32(a,uint32(b)+32)=cm
fP=int32(*_u8(a,uint32(b)+10))
if fP==cm{goto b
}
cn= *(*int32)(unsafe.Add(a,_consts[18]))
if cn==0{goto b
}
a1= *(*int32)(unsafe.Add(a,_consts[19]))
a2=12
co=cn*a2
cp=co-a2
fQ=base.I32_div_u_s(cp,a2)
cq=(fQ+1)&3
if cq!=0{goto aI
}
cv=a1
aJ:if uint32(cp)<36{goto b
}
g=cv
aK:fS= *_i32(a,uint32(g))
if b==fS{goto aL
}
aM:fT= *_i32(a,uint32(g+12))
if b==fT{goto aN
}
aO:fU= *_i32(a,uint32(g+24))
if b==fU{goto aP
}
aQ:fV= *_i32(a,uint32(g+36))
if b==fV{goto aR
}
aS:cw=g+48
if cw!=co+a1{g=cw
goto aK
}
goto b
aG:fO= *_i32(a,uint32(b)+16)
base.MemoryFill(m,fO+ck,int32(255),cl)
goto aH
aI:aA=a1
cr=cq*12
aT:fR= *_i32(a,uint32(aA))
if b==fR{goto aU
}
aV:cs=12
ct=aA+cs
cu=cr-cs
if cu!=0{aA=ct
cr=cu
goto aT
}
cv=ct
goto aJ
aU: *_i32(a,uint32(aA+4))=0
goto aV
aL: *_i32(a,uint32(g+4))=0
goto aM
aN: *_i32(a,uint32(g+16))=0
goto aO
aP: *_i32(a,uint32(g+28))=0
goto aQ
aR: *_i32(a,uint32(g+40))=0
goto aS
ak:fX= *_i32(a,uint32(b)+16)
base.MemoryFill(m,fX+cx,int32(255),cy)
goto al
am:cz=0
aB=cz
cA=cz
aW:cB=aB+R
fZ= *_i32(a,uint32(b)+12)
f0= *_i32(a,uint32(cB+16))
cC=(fZ|f0)<<2
f1= *_i32(a,uint32(b)+16)
f2= *_i32(a,uint32(cC+f1))
*_i32(a,uint32(cB+12))=f2
f3= *_i32(a,uint32(b)+16)
*_i32(a,uint32(f3+cC))=aB
cD=cA+1
f4= *_i32(a,uint32(b)+20)
if uint32(cD)<uint32(f4){aB=aB+32
cA=cD
goto aW
}
goto b
ap:aH=a5
goto aC
an:e=S
h=a0
T=R
goto aq
ar:cH=h+1
if uint32(e)<=uint32(cH){ad=h
goto g
}
x=T+32
a6=cH
cI=e
y=h
s=T
aX:cJ= *_i32(a,uint32(x+8))
if cJ!=0{goto aY
}
a7=cI
a8=y
cM=s
aZ:cN=a6+1
if uint32(cN)<uint32(a7){x=x+32
a6=cN
cI=a7
y=a8
s=cM
goto aX
}
ad=a8
goto g
aY:js= *_i64(a,uint32(x))
*_i32(a,uint32(s)+8)=cJ
*_i64(a,uint32(s))=js
fu= *_i64(a,uint32(x+16))
*_i64(a,uint32(s)+16)=fu
gd= *_i32(a,uint32(x+24))
*_i32(a,uint32(s)+24)=gd
ge= *_i32(a,uint32(b)+12)
cK=(ge|base.I32_wrap_i64(fu))<<2
gf= *_i32(a,uint32(b)+16)
gg= *_i32(a,uint32(cK+gf))
*_i32(a,uint32(s)+12)=gg
gh= *_i32(a,uint32(b)+16)
*_i32(a,uint32(gh+cK))=y<<5
cL= *_i32(a,uint32(b)+32)
if uint32(cL)<=uint32(y){goto w
}
if uint32(a6)<uint32(cL){goto w
}
*_i32(a,uint32(b)+32)=y
w:gi= *_i32(a,uint32(b)+20)
a7=gi
a8=y+1
cM=s+32
goto aZ
as:gk= *_i32(a,uint32(U))
if b==gk{goto a0
}
cT=e
a1:cU=U+12
bb=cT
goto at
a0:ba= *_i32(a,uint32(U)+4)
if uint32(ba)<uint32(e){goto a2
}
cR=e
a3:if uint32(h)<uint32(ba){goto a4
}
cS=e
a5:cT=cS
goto a1
a2:cR=ba
goto a3
a4:cS=cR
goto a5
av:bc= *_i32(a,uint32(z+4))
if uint32(bc)<uint32(V){goto a6
}
cV=V
a7:if uint32(h)<uint32(bc){goto a8
}
cW=V
a9:W=cW
goto aw
a6:cV=bc
goto a7
a8:cW=cV
goto a9
ax:bd= *_i32(a,uint32(z+16))
if uint32(bd)<uint32(W){goto ba
}
cX=W
bb:if uint32(h)<uint32(bd){goto bc
}
cY=W
bd:be=cY
goto ay
ba:cX=bd
goto bb
bc:cY=cX
goto bd
aA:jt= *_i64(a,uint32(A)+32)
*_i32(a,uint32(t)+8)=c2
*_i64(a,uint32(t))=jt
fv= *_i64(a,uint32(A)+48)
*_i64(a,uint32(t)+16)=fv
gn= *_i32(a,uint32(A)+56)
*_i32(a,uint32(t)+24)=gn
gp= *_i32(a,uint32(b)+12)
c3=(gp|base.I32_wrap_i64(fv))<<2
gq= *_i32(a,uint32(b)+16)
gr= *_i32(a,uint32(c3+gq))
*_i32(a,uint32(t)+12)=gr
gs= *_i32(a,uint32(b)+16)
*_i32(a,uint32(gs+c3))=l<<5
c4= *_i32(a,uint32(b)+32)
if uint32(c4)<=uint32(l){goto x
}
if uint32(X)<uint32(c4){goto x
}
*_i32(a,uint32(b)+32)=l
x:if uint32(X)<uint32(Y){goto be
}
n= *(*int32)(unsafe.Add(a,_consts[19]))
aD=12
Z=n+aD
bg= *(*int32)(unsafe.Add(a,_consts[18]))
c5=bg*aD
c6=n+c5
bh=c5-aD
gu=base.I32_div_u_s(bh,aD)
c7=gu&1
aa=Y
bf:gv=int32(*_u8(a,uint32(b)+10))
if gv==0{goto y
}
if bg==0{goto bg
}
if c7!=0{aE=n
goto h
}
gw= *_i32(a,uint32(n))
if gw!=b{aE=Z
goto h
}
gx= *_i32(a,uint32(n)+4)
if gx!=aa{aE=Z
goto h
}
*_i32(a,uint32(n)+4)=l
aE=Z
h:if uint32(bh)<12{goto y
}
B=aE
bh:gy= *_i32(a,uint32(B))
if gy!=b{goto z
}
c8=B+4
gz= *_i32(a,uint32(c8))
if gz!=aa{goto z
}
*_i32(a,uint32(c8))=l
z:gA= *_i32(a,uint32(B+12))
if gA!=b{goto A
}
c9=B+16
gB= *_i32(a,uint32(c9))
if gB!=aa{goto A
}
*_i32(a,uint32(c9))=l
A:da=B+24
if da!=c6{B=da
goto bh
}
y:o= *_i32(a,uint32(b)+20)
if bg==0{goto bi
}
bi=aa+1
if c7!=0{bk=n
aF=o
goto B
}
gC= *_i32(a,uint32(n))
if gC!=b{bk=Z
aF=o
goto B
}
bj= *_i32(a,uint32(n)+4)
if uint32(bj)<uint32(o){goto bj
}
db=o
bk:if uint32(bj)<uint32(bi){goto bl
}
dc=db
bm:bk=Z
aF=dc
B:if uint32(bh)<12{aG=o
D=aF
goto i
}
ab=aF
C=bk
bn:gD= *_i32(a,uint32(C))
if b==gD{goto bo
}
ac=ab
bp:gE= *_i32(a,uint32(C+12))
if b==gE{goto bq
}
bn=ac
br:dh=C+24
if dh!=c6{ab=bn
C=dh
goto bn
}
aG=o
D=bn
i:if uint32(D)<=uint32(X){aa=D
goto bf
}
dj=aG
dk=D
bs:dl=t+32
bo=dj
dm=dk
bp=l+1
goto aB
be:gt= *_i32(a,uint32(b)+20)
dj=gt
dk=Y
goto bs
bg:di= *_i32(a,uint32(b)+20)
aG=di
D=di
goto i
bi:aG=o
D=o
goto i
bj:db=bj
goto bk
bl:dc=o
goto bm
bo:bl= *_i32(a,uint32(C+4))
if uint32(bl)<uint32(ab){goto bt
}
dd=ab
bu:if uint32(bl)<uint32(bi){goto bv
}
de=dd
bw:ac=de
goto bp
bt:dd=bl
goto bu
bv:de=ab
goto bw
bq:bm= *_i32(a,uint32(C+16))
if uint32(bm)<uint32(ac){goto bx
}
df=ac
by:if uint32(bm)<uint32(bi){goto bz
}
dg=df
bA:bn=dg
goto br
bx:df=bm
goto by
bz:dg=ac
goto bA
aD:gH= *_i32(a,uint32(E))
if gH!=b{goto C
}
gI= *_i32(a,uint32(E)+4)
if gI!=S{goto C
}
*_i32(a,uint32(E)+4)=aH
C:dr=E+12
goto aE
U:G=0
goto d
V:dw= *(*int32)(unsafe.Add(a,_consts[16]))
gO= *_i32(a,uint32(dw)+320)
dx=4
gP= *_i32(a,uint32(l0)+228)
*_i32(a,uint32(dw)+320)=gO+(d<<(uint(dx)%32)|dx-gP<<2)&-8
G=d
goto d
r:dB= *(*int32)(unsafe.Add(a,_consts[16]))
gR= *_i32(a,uint32(dB)+320)
*_i32(a,uint32(dB)+320)=gR+(d<<5|4-dy<<2)&-8
G=d
goto d
X:gS= *_i32(a,uint32(l0)+232)
ae=gS
dC=G<<5
bB:gT=int32(*_u8(a,uint32(ae+8)))
if gT!=0{goto bC
}
bD:dH=32
dI=dC-dH
if dI!=0{ae=ae+dH
dC=dI
goto bB
}
goto Y
bC:br=ae+24
af= *_i32(a,uint32(br))
gU= *(*int32)(unsafe.Add(a,_consts[16]))
gV=int32(*_u8(a,uint32(gU)+296))
if gV==1{goto bE
}
dE= *(*int32)(unsafe.Add(a,_consts[17]))
g0= *_i32(a,uint32(dE)+152)
if uint32(g0)<=uint32(af){goto bF
}
bG:dF=Fn5233(m,af)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
bs= *_i32(a,uint32(br))
if dF!=bs{goto bH
}
g3= *_i32(a,uint32(bs)+16)
g4=Fn5218(m,bs,g3+21)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
dG= *(*int32)(unsafe.Add(a,_consts[16]))
g6= *_i32(a,uint32(dG)+320)
*_i32(a,uint32(dG)+320)=g4+g6
j:g7= *_i32(a,uint32(ae))
Fn5194(m,g7)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
goto bD
bE:gW= *_i32(a,uint32(af)+16)
gX=Fn5218(m,af,gW+21)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
dD= *(*int32)(unsafe.Add(a,_consts[16]))
gZ= *_i32(a,uint32(dD)+320)
*_i32(a,uint32(dD)+320)=gX+gZ
goto j
bF:g1= *_i32(a,uint32(dE)+156)
if uint32(af)<uint32(g1){goto j
}
goto bG
bH: *_i32(a,uint32(br))=dF
goto j
Z:c=l0+160
bt=0
ha= *_i32(a,uint32(c)+24)
if ha==bt{goto bI
}
hl= *_i32(a,uint32(c)+12)
dY=hl<<2
dZ=0-dY
if dZ!=0{goto bJ
}
bK:ag= *_i32(a,uint32(c)+16)
ah= *_i32(a,uint32(c)+20)
hn= *_i32(a,uint32(c)+24)
if ah==hn{goto bL
}
hu=int32(*_u8(a,uint32(ag)+8))
if hu==0{goto bM
}
aL=0
d5=bt
bN:bw=aL+ag
hv= *_i32(a,uint32(c)+12)
hw= *_i32(a,uint32(bw+16))
d6=(hv|hw)<<2
hx= *_i32(a,uint32(c)+16)
hy= *_i32(a,uint32(d6+hx))
*_i32(a,uint32(bw+12))=hy
hz= *_i32(a,uint32(c)+16)
*_i32(a,uint32(hz+d6))=aL
bx=d5+1
by= *_i32(a,uint32(c)+20)
if uint32(by)<=uint32(bx){goto bO
}
d7=aL+32
hA=int32(*_u8(a,uint32(bw+40)))
if hA!=0{aL=d7
d5=bx
goto bN
}
f=by
j=bx
ai=d7+ag
bP:hB=int32(*_u8(a,uint32(c)+10))
if hB==0{goto bQ
}
ef= *(*int32)(unsafe.Add(a,_consts[18]))
if ef==0{bI=f
goto D
}
aj= *(*int32)(unsafe.Add(a,_consts[19]))
bC=12
eg=ef*bC
eh=eg-bC
hI=base.I32_div_u_s(eh,bC)
if hI&1==0{goto bR
}
el=aj
bE=f
bS:if uint32(eh)<12{bI=bE
goto D
}
J=el
ak=bE
bT:hK= *_i32(a,uint32(J))
if c==hK{goto bU
}
al=ak
bV:hL= *_i32(a,uint32(J+12))
if c==hL{goto bW
}
bH=al
bX:eq=J+24
if eq!=aj+eg{J=eq
ak=bH
goto bT
}
bI=bH
D:er=j+1
if uint32(f)<=uint32(er){as=j
goto k
}
v=ai
am=er
es=f
an=bI
p=j
K=ai
bY:et= *_i32(a,uint32(K)+40)
if et!=0{goto bZ
}
eM=v
bR=es
eN=an
bS=p
b0:eO=am+1
if uint32(eO)<uint32(bR){v=eM
am=eO
es=bR
an=eN
p=bS
K=K+32
goto bY
}
as=bS
k: *_i32(a,uint32(c)+20)=as
aQ=as
b1:h3=int32(*_u8(a,uint32(c)+10))
if h3==0{goto c
}
eP= *(*int32)(unsafe.Add(a,_consts[18]))
if eP==0{goto c
}
P= *(*int32)(unsafe.Add(a,_consts[19]))
bT=12
eQ=eP*bT
eR=eQ-bT
h4=base.I32_div_u_s(eR,bT)
if h4&1==0{goto b2
}
eS=P
b3:if uint32(eR)<12{goto c
}
Q=eS
b4:h7= *_i32(a,uint32(Q))
if h7!=c{goto E
}
eT=Q+4
h8= *_i32(a,uint32(eT))
if h8!=ah{goto E
}
*_i32(a,uint32(eT))=aQ
E:h9= *_i32(a,uint32(Q+12))
if h9!=c{goto F
}
eU=Q+16
ia= *_i32(a,uint32(eU))
if ia!=ah{goto F
}
*_i32(a,uint32(eU))=aQ
F:eV=Q+24
if eV!=P+eQ{Q=eV
goto b4
}
c:ib= *_i32(a,uint32(l0)+180)
k=ib
goto aa
bI:hb=int32(*_u8(a,uint32(c)+8))
if hb&8!=0{goto c
}
dK=0
*_i32(a,uint32(c)+20)=dK
hc= *_i32(a,uint32(c)+12)
dL=hc<<2
dM=dK-dL
if dM!=0{goto b5
}
b6:dN=0
*_i32(a,uint32(c)+32)=dN
he=int32(*_u8(a,uint32(c)+10))
if he==dN{goto c
}
dO= *(*int32)(unsafe.Add(a,_consts[18]))
if dO==0{goto c
}
bu= *(*int32)(unsafe.Add(a,_consts[19]))
bv=12
dP=dO*bv
dQ=dP-bv
hf=base.I32_div_u_s(dQ,bv)
dR=(hf+1)&3
if dR!=0{goto b7
}
dW=bu
b8:if uint32(dQ)<36{goto c
}
i=dW
b9:hh= *_i32(a,uint32(i))
if c==hh{goto ca
}
cb:hi= *_i32(a,uint32(i+12))
if c==hi{goto cc
}
cd:hj= *_i32(a,uint32(i+24))
if c==hj{goto ce
}
cf:hk= *_i32(a,uint32(i+36))
if c==hk{goto cg
}
ch:dX=i+48
if dX!=dP+bu{i=dX
goto b9
}
goto c
b5:hd= *_i32(a,uint32(c)+16)
base.MemoryFill(m,hd+dL,int32(255),dM)
goto b6
b7:aJ=bu
dS=dR*12
ci:hg= *_i32(a,uint32(aJ))
if c==hg{goto cj
}
ck:dT=12
dU=aJ+dT
dV=dS-dT
if dV!=0{aJ=dU
dS=dV
goto ci
}
dW=dU
goto b8
cj: *_i32(a,uint32(aJ+4))=0
goto ck
ca: *_i32(a,uint32(i+4))=0
goto cb
cc: *_i32(a,uint32(i+16))=0
goto cd
ce: *_i32(a,uint32(i+28))=0
goto cf
cg: *_i32(a,uint32(i+40))=0
goto ch
bJ:hm= *_i32(a,uint32(c)+16)
base.MemoryFill(m,hm+dY,int32(255),dZ)
goto bK
bL:d0=0
aK=d0
d1=d0
cl:d2=aK+ag
ho= *_i32(a,uint32(c)+12)
hp= *_i32(a,uint32(d2+16))
d3=(ho|hp)<<2
hq= *_i32(a,uint32(c)+16)
hr= *_i32(a,uint32(d3+hq))
*_i32(a,uint32(d2+12))=hr
hs= *_i32(a,uint32(c)+16)
*_i32(a,uint32(hs+d3))=aK
d4=d1+1
ht= *_i32(a,uint32(c)+20)
if uint32(d4)<uint32(ht){aK=aK+32
d1=d4
goto cl
}
goto c
bO:aQ=by
goto b1
bM:f=ah
j=bt
ai=ag
goto bP
bQ:d8=j+1
if uint32(f)<=uint32(d8){as=j
goto k
}
H=ai+32
bz=d8
d9=f
I=j
u=ai
cm:ea= *_i32(a,uint32(H+8))
if ea!=0{goto cn
}
bA=d9
bB=I
ed=u
co:ee=bz+1
if uint32(ee)<uint32(bA){H=H+32
bz=ee
d9=bA
I=bB
u=ed
goto cm
}
as=bB
goto k
cn:ju= *_i64(a,uint32(H))
*_i32(a,uint32(u)+8)=ea
*_i64(a,uint32(u))=ju
fw= *_i64(a,uint32(H+16))
*_i64(a,uint32(u)+16)=fw
hC= *_i32(a,uint32(H+24))
*_i32(a,uint32(u)+24)=hC
hD= *_i32(a,uint32(c)+12)
eb=(hD|base.I32_wrap_i64(fw))<<2
hE= *_i32(a,uint32(c)+16)
hF= *_i32(a,uint32(eb+hE))
*_i32(a,uint32(u)+12)=hF
hG= *_i32(a,uint32(c)+16)
*_i32(a,uint32(hG+eb))=I<<5
ec= *_i32(a,uint32(c)+32)
if uint32(ec)<=uint32(I){goto G
}
if uint32(bz)<uint32(ec){goto G
}
*_i32(a,uint32(c)+32)=I
G:hH= *_i32(a,uint32(c)+20)
bA=hH
bB=I+1
ed=u+32
goto co
bR:hJ= *_i32(a,uint32(aj))
if c==hJ{goto cp
}
ek=f
cq:el=aj+12
bE=ek
goto bS
cp:bD= *_i32(a,uint32(aj)+4)
if uint32(bD)<uint32(f){goto cr
}
ei=f
cs:if uint32(j)<uint32(bD){goto ct
}
ej=f
cu:ek=ej
goto cq
cr:ei=bD
goto cs
ct:ej=ei
goto cu
bU:bF= *_i32(a,uint32(J+4))
if uint32(bF)<uint32(ak){goto cv
}
em=ak
cw:if uint32(j)<uint32(bF){goto cx
}
en=ak
cy:al=en
goto bV
cv:em=bF
goto cw
cx:en=em
goto cy
bW:bG= *_i32(a,uint32(J+16))
if uint32(bG)<uint32(al){goto cz
}
eo=al
cA:if uint32(j)<uint32(bG){goto cB
}
ep=al
cC:bH=ep
goto bX
cz:eo=bG
goto cA
cB:ep=eo
goto cC
bZ:jv= *_i64(a,uint32(K)+32)
*_i32(a,uint32(v)+8)=et
*_i64(a,uint32(v))=jv
fx= *_i64(a,uint32(K)+48)
*_i64(a,uint32(v)+16)=fx
hM= *_i32(a,uint32(K)+56)
*_i32(a,uint32(v)+24)=hM
hN= *_i32(a,uint32(c)+12)
eu=(hN|base.I32_wrap_i64(fx))<<2
hO= *_i32(a,uint32(c)+16)
hP= *_i32(a,uint32(eu+hO))
*_i32(a,uint32(v)+12)=hP
hQ= *_i32(a,uint32(c)+16)
*_i32(a,uint32(hQ+eu))=p<<5
ev= *_i32(a,uint32(c)+32)
if uint32(ev)<=uint32(p){goto H
}
if uint32(am)<uint32(ev){goto H
}
*_i32(a,uint32(c)+32)=p
H:if uint32(am)<uint32(an){goto cD
}
q= *(*int32)(unsafe.Add(a,_consts[19]))
aM=12
ao=q+aM
bJ= *(*int32)(unsafe.Add(a,_consts[18]))
ew=bJ*aM
ex=q+ew
bK=ew-aM
hS=base.I32_div_u_s(bK,aM)
ey=hS&1
ap=an
cE:hT=int32(*_u8(a,uint32(c)+10))
if hT==0{goto I
}
if bJ==0{goto cF
}
if ey!=0{aN=q
goto l
}
hU= *_i32(a,uint32(q))
if hU!=c{aN=ao
goto l
}
hV= *_i32(a,uint32(q)+4)
if hV!=ap{aN=ao
goto l
}
*_i32(a,uint32(q)+4)=p
aN=ao
l:if uint32(bK)<12{goto I
}
L=aN
cG:hW= *_i32(a,uint32(L))
if hW!=c{goto J
}
ez=L+4
hX= *_i32(a,uint32(ez))
if hX!=ap{goto J
}
*_i32(a,uint32(ez))=p
J:hY= *_i32(a,uint32(L+12))
if hY!=c{goto K
}
eA=L+16
hZ= *_i32(a,uint32(eA))
if hZ!=ap{goto K
}
*_i32(a,uint32(eA))=p
K:eB=L+24
if eB!=ex{L=eB
goto cG
}
I:r= *_i32(a,uint32(c)+20)
if bJ==0{goto cH
}
bL=ap+1
if ey!=0{bN=q
aO=r
goto L
}
h0= *_i32(a,uint32(q))
if h0!=c{bN=ao
aO=r
goto L
}
bM= *_i32(a,uint32(q)+4)
if uint32(bM)<uint32(r){goto cI
}
eC=r
cJ:if uint32(bM)<uint32(bL){goto cK
}
eD=eC
cL:bN=ao
aO=eD
L:if uint32(bK)<12{aP=r
O=aO
goto m
}
aq=aO
N=bN
cM:h1= *_i32(a,uint32(N))
if c==h1{goto cN
}
ar=aq
cO:h2= *_i32(a,uint32(N+12))
if c==h2{goto cP
}
bQ=ar
cQ:eI=N+24
if eI!=ex{aq=bQ
N=eI
goto cM
}
aP=r
O=bQ
m:if uint32(O)<=uint32(am){ap=O
goto cE
}
eK=aP
eL=O
cR:eM=v+32
bR=eK
eN=eL
bS=p+1
goto b0
cD:hR= *_i32(a,uint32(c)+20)
eK=hR
eL=an
goto cR
cF:eJ= *_i32(a,uint32(c)+20)
aP=eJ
O=eJ
goto m
cH:aP=r
O=r
goto m
cI:eC=bM
goto cJ
cK:eD=r
goto cL
cN:bO= *_i32(a,uint32(N+4))
if uint32(bO)<uint32(aq){goto cS
}
eE=aq
cT:if uint32(bO)<uint32(bL){goto cU
}
eF=eE
cV:ar=eF
goto cO
cS:eE=bO
goto cT
cU:eF=aq
goto cV
cP:bP= *_i32(a,uint32(N+16))
if uint32(bP)<uint32(ar){goto cW
}
eG=ar
cX:if uint32(bP)<uint32(bL){goto cY
}
eH=eG
cZ:bQ=eH
goto cQ
cW:eG=bP
goto cX
cY:eH=ar
goto cZ
b2:h5= *_i32(a,uint32(P))
if h5!=c{goto M
}
h6= *_i32(a,uint32(P)+4)
if h6!=ah{goto M
}
*_i32(a,uint32(P)+4)=aQ
M:eS=P+12
goto b3
ab:eX= *(*int32)(unsafe.Add(a,_consts[16]))
ic= *_i32(a,uint32(eX)+320)
eY=4
id= *_i32(a,uint32(l0)+172)
*_i32(a,uint32(eX)+320)=ic+(k<<(uint(eY)%32)|eY-id<<2)&-8
goto e
s:e2= *(*int32)(unsafe.Add(a,_consts[16]))
ig= *_i32(a,uint32(e2)+320)
*_i32(a,uint32(e2)+320)=ig+(k<<5|4-eZ<<2)&-8
goto e
ad:ih= *_i32(a,uint32(l0)+176)
at=ih
e3=k<<5
c0:ii=int32(*_u8(a,uint32(at+8)))
if ii==0{goto N
}
bU=at+24
au= *_i32(a,uint32(bU))
ij= *(*int32)(unsafe.Add(a,_consts[16]))
ik=int32(*_u8(a,uint32(ij)+296))
if ik==1{goto c1
}
e5= *(*int32)(unsafe.Add(a,_consts[17]))
ip= *_i32(a,uint32(e5)+152)
if uint32(ip)<=uint32(au){goto c2
}
c3:e6=Fn5233(m,au)
a=m.M
ir=m.ExcPending
if ir!=0{goto a
}
bV= *_i32(a,uint32(bU))
if e6!=bV{goto c4
}
is= *_i32(a,uint32(bV)+16)
it=Fn5218(m,bV,is+21)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
e7= *(*int32)(unsafe.Add(a,_consts[16]))
iv= *_i32(a,uint32(e7)+320)
*_i32(a,uint32(e7)+320)=it+iv
n:aS= *_i32(a,uint32(at))
e8=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(aS),int64(61)))
a=m.M
if e8==0{goto c5
}
iw= *_i32(a,uint32(e8))
e9=iw
c6:if e9!=0{goto N
}
Fn5226(m,aS,aS)
a=m.M
ix=m.ExcPending
if ix!=0{goto a
}
fa= *(*int32)(unsafe.Add(a,_consts[16]))
iy= *_i32(a,uint32(fa)+320)
*_i32(a,uint32(fa)+320)=iy+160
Fn5199(m,aS)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
N:fb=32
fc=e3-fb
if fc!=0{at=at+fb
e3=fc
goto c0
}
goto ae
c1:il= *_i32(a,uint32(au)+16)
im=Fn5218(m,au,il+21)
a=m.M
in=m.ExcPending
if in!=0{goto a
}
e4= *(*int32)(unsafe.Add(a,_consts[16]))
io= *_i32(a,uint32(e4)+320)
*_i32(a,uint32(e4)+320)=im+io
goto n
c2:iq= *_i32(a,uint32(e5)+156)
if uint32(au)<uint32(iq){goto n
}
goto c3
c4: *_i32(a,uint32(bU))=e6
goto n
c5:e9=0
goto c6
af:iC= *_i32(a,uint32(l0)+308)
fd=aT
aU=iC
fe=bW
ff=bX
c7: *_i32(a,uint32(fd)+320)=ff+16
iD= *_i32(a,uint32(aU))
fg= *_i32(a,uint32(iD)+8)
iE= *_i32(a,uint32(fg)+16)
iF=Fn5218(m,fg,iE+21)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
fh= *(*int32)(unsafe.Add(a,_consts[16]))
iH= *_i32(a,uint32(fh)+320)
*_i32(a,uint32(fh)+320)=iF+iH
iI= *_i32(a,uint32(aU))
fi= *_i32(a,uint32(iI)+12)
iJ= *_i32(a,uint32(fi)+16)
iK=Fn5218(m,fi,iJ+21)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
aV= *(*int32)(unsafe.Add(a,_consts[16]))
iM= *_i32(a,uint32(aV)+320)
bY=iK+iM
*_i32(a,uint32(aV)+320)=bY
fj=fe-1
if fj!=0{fd=aV
aU=aU+4
fe=fj
ff=bY
goto c7
}
bZ=aV
fk=bY
goto ag
ah:iN= *_i32(a,uint32(l0)+312)
b1=bZ
w=iN
fl=b0
c8:av= *_i32(a,uint32(w))
iO=int32(*_u8(a,uint32(b1)+296))
if iO==1{goto c9
}
fm= *(*int32)(unsafe.Add(a,_consts[17]))
iT= *_i32(a,uint32(fm)+152)
if uint32(iT)<=uint32(av){goto da
}
db:fn=Fn5233(m,av)
a=m.M
iV=m.ExcPending
if iV!=0{goto a
}
b3= *_i32(a,uint32(w))
if fn!=b3{goto dc
}
iX= *_i32(a,uint32(b3)+16)
iY=Fn5218(m,b3,iX+21)
a=m.M
iZ=m.ExcPending
if iZ!=0{goto a
}
b4= *(*int32)(unsafe.Add(a,_consts[16]))
i0= *_i32(a,uint32(b4)+320)
*_i32(a,uint32(b4)+320)=iY+i0
aw=b4
o:b5=w+4
ax= *_i32(a,uint32(b5))
i1=int32(*_u8(a,uint32(aw)+296))
if i1==1{goto dd
}
fo= *(*int32)(unsafe.Add(a,_consts[17]))
i6= *_i32(a,uint32(fo)+152)
if uint32(i6)<=uint32(ax){goto de
}
df:fp=Fn5233(m,ax)
a=m.M
i8=m.ExcPending
if i8!=0{goto a
}
b7= *_i32(a,uint32(b5))
if fp!=b7{goto dg
}
ja= *_i32(a,uint32(b7)+16)
jb=Fn5218(m,b7,ja+21)
a=m.M
jc=m.ExcPending
if jc!=0{goto a
}
b8= *(*int32)(unsafe.Add(a,_consts[16]))
jd= *_i32(a,uint32(b8)+320)
*_i32(a,uint32(b8)+320)=jb+jd
ay=b8
p:b9=w+8
az= *_i32(a,uint32(b9))
je=int32(*_u8(a,uint32(ay)+296))
if je==1{goto dh
}
fq= *(*int32)(unsafe.Add(a,_consts[17]))
jj= *_i32(a,uint32(fq)+152)
if uint32(jj)<=uint32(az){goto di
}
dj:fr=Fn5233(m,az)
a=m.M
jl=m.ExcPending
if jl!=0{goto a
}
cb= *_i32(a,uint32(b9))
if fr!=cb{goto dk
}
jn= *_i32(a,uint32(cb)+16)
jo=Fn5218(m,cb,jn+21)
a=m.M
jp=m.ExcPending
if jp!=0{goto a
}
cc= *(*int32)(unsafe.Add(a,_consts[16]))
jq= *_i32(a,uint32(cc)+320)
*_i32(a,uint32(cc)+320)=jo+jq
aW=cc
q:fs=fl-1
if fs!=0{b1=aW
w=w+16
fl=fs
goto c8
}
goto ai
c9:iP= *_i32(a,uint32(av)+16)
iQ=Fn5218(m,av,iP+21)
a=m.M
iR=m.ExcPending
if iR!=0{goto a
}
b2= *(*int32)(unsafe.Add(a,_consts[16]))
iS= *_i32(a,uint32(b2)+320)
*_i32(a,uint32(b2)+320)=iQ+iS
aw=b2
goto o
da:iU= *_i32(a,uint32(fm)+156)
if uint32(av)<uint32(iU){aw=b1
goto o
}
goto db
dc: *_i32(a,uint32(w))=fn
iW= *(*int32)(unsafe.Add(a,_consts[16]))
aw=iW
goto o
dd:i2= *_i32(a,uint32(ax)+16)
i3=Fn5218(m,ax,i2+21)
a=m.M
i4=m.ExcPending
if i4!=0{goto a
}
b6= *(*int32)(unsafe.Add(a,_consts[16]))
i5= *_i32(a,uint32(b6)+320)
*_i32(a,uint32(b6)+320)=i3+i5
ay=b6
goto p
de:i7= *_i32(a,uint32(fo)+156)
if uint32(ax)<uint32(i7){ay=aw
goto p
}
goto df
dg: *_i32(a,uint32(b5))=fp
i9= *(*int32)(unsafe.Add(a,_consts[16]))
ay=i9
goto p
dh:jf= *_i32(a,uint32(az)+16)
jg=Fn5218(m,az,jf+21)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
ca= *(*int32)(unsafe.Add(a,_consts[16]))
ji= *_i32(a,uint32(ca)+320)
*_i32(a,uint32(ca)+320)=jg+ji
aW=ca
goto q
di:jk= *_i32(a,uint32(fq)+156)
if uint32(az)<uint32(jk){aW=ay
goto q
}
goto dj
dk: *_i32(a,uint32(b9))=fr
jm= *(*int32)(unsafe.Add(a,_consts[16]))
aW=jm
goto q
}
func Fn5238(m*base.Module,l0 int32)int32{a:=m.M
var au,bu,d,p,bv,av,aw,q,r,ax,bw,ay,bx,by,bz,bA int32
var az,bB,bC,bD,J,bE,aA,aB,bF,k,aC,K,aD,bG,bH,aE int32
var L,s,l,bI,aF,bJ,aG,aH,b,bK,bL,aI,bM,bN,bO,bP int32
var N,bQ,bR,bS,bT,bU,bV,bW,A,bX,aJ,aK,t,O,bY,P int32
var Q,R,aL,aM,aN,S,aO,T,aP,bZ,b0,b1,n,b2,U,b3 int32
var b4,aQ,b5,u,b6,aR,b7,V,W,aS,b8,X,b9,B,aT,Y int32
var aU,aV,h,C,aW,Z,aX,e,aY,aZ,ca,cb,cc,aa,cd,ce int32
var cf,cg,ch,ci,cj,D,ck,a0,a1,v,ab,cl,ac,ad,ae,a2 int32
var a3,a4,af,a5,ag,a6,cm,E,cn,co,i,cp,cq,a7,cr,a8 int32
var cs,w,ct,cu,ah,ai,a9,cv,aj,cw,F,ba,ak,bb,bc,f int32
var o,bd,cx,g,cy,be,al,cz,bf,x,cA,bg,am,bh,an,ao int32
var cB,bi,cC,j,bj,bk,G,ap,cD,y,bl,aq,cE,z,cF,ar int32
var c int32
var bm,bn,as,cG,H,bo,bp,bq,br,at,cH,I,bs,bt int64
au=0
bu=m.G0
d=bu-48
m.G0=d
p= *_i32(a,uint32(l0)+16)
bv= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(bv)+16)=au
av=int32(*_u8(a,uint32(l0)+20))
if av==47{c=l0
goto a
}
aw=l0+20
q=av
r=au
y:if uint32((q-48)&255)<10{goto j
}
if uint32((q&-33-65)&255)<26{goto j
}
ax=q&255-43
if 3<uint32(ax){goto k
}
if ax==1{goto k
}
j:bw=int32(*_u8(a,uint32(l0+r+21)))
q=bw
r=r+1
goto y
a:m.G0=d+48
return c
z:if q&255!=58{goto d
}
if r==0{goto d
}
ay=l0+r
bx=int32(*_u8(a,uint32(ay+21)))
if bx!=47{goto d
}
by=int32(*_u8(a,uint32(ay+22)))
if by!=47{goto d
}
bz= *_i32(a,uint32(l0)+16)
if uint32(bz)<7{J=0
goto l
}
bA= *_i32(a,uint32(l0)+20)
az=l0+23
bB= *_i32(a,uint32(az))
if bA^1701603686|(bB^791624293)==0{J=1
goto l
}
bC= *_i32(a,uint32(l0)+20)
bD= *_i32(a,uint32(az))
J=base.B2i32(bC^1918986352|(bD^791624306)==0)
l:if J!=0{c=l0
goto a
}
c=0
goto a
k:goto z
d:bE=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if bE!=1{c=l0
goto a
}
aA= *(*int32)(unsafe.Add(a,_consts[22]))
if aA!=0{h=aA
C=27990208
goto e
}
aB=0
bF=m.G0
k=bF-4112
m.G0=k
aC= *(*int32)(unsafe.Add(a,_consts[23]))
if aC==aB{goto A
}
b=aC
B:m.G0=k+4112
if b==0{goto C
}
aI=b+20
bM=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
if bM!=1{goto D
}
bO=0
*(*uint8)(unsafe.Add(a,_consts[24]))=uint8(bO)
bP=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
if bP!=1{c=0
goto a
}
N= *(*int32)(unsafe.Add(a,_consts[17]))
bQ= *_i32(a,uint32(N)+152)
if uint32(b)<uint32(bQ){goto m
}
bR= *_i32(a,uint32(N)+156)
if uint32(bR)<=uint32(b){goto m
}
V=b
W=N
n:aS=0
*_u8(a,uint32(d)+47)=uint8(aS)
b8=base.I32_div_s(V-W-144,int32(8))
X=aS
H=base.I64_extend_i32_u(b8)
E:bo=10
bp=base.I64_div_u_s(H,bo)
b9=base.I32_wrap_i64(H-bp*bo)|48
*_u8(a,uint32(X+d+46))=uint8(b9)
B=X-1
if 9<uint64(H){X=B
H=bp
goto E
}
aT=0
Y=aT-B
*(*int32)(unsafe.Add(a,_consts[22]))=Y
aU=27990208
aV=1-B
if aV==aT{h=Y
C=aU
goto e
}
base.MemoryCopy(m,int32(27990208),B+d+47,aV)
h=Y
C=aU
e:aW= *(*int32)(unsafe.Add(a,_consts[26]))
if aW!=0{f=aW
o=27990176
goto c
}
Z=0
aX=9844351
e= *(*int32)(unsafe.Add(a,_consts[27]))
if e==Z{f=Z
o=aX
goto c
}
aY= *_i32(a,uint32(e)+16)
if aY==0{f=Z
o=aX
goto c
}
aZ=e+20
ca=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if ca!=1{goto F
}
cb=0
*(*uint8)(unsafe.Add(a,_consts[28]))=uint8(cb)
cc=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
if cc!=1{c=0
goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[17]))
cd= *_i32(a,uint32(aa)+152)
if uint32(e)<uint32(cd){goto o
}
ce= *_i32(a,uint32(aa)+156)
if uint32(ce)<=uint32(e){goto o
}
ah=e
ai=aa
p:a9=0
*_u8(a,uint32(d)+47)=uint8(a9)
cv=base.I32_div_s(ah-ai-144,int32(8))
aj=a9
I=base.I64_extend_i32_u(cv)
G:bs=10
bt=base.I64_div_u_s(I,bs)
cw=base.I32_wrap_i64(I-bt*bs)|48
*_u8(a,uint32(aj+d+46))=uint8(cw)
F=aj-1
if 9<uint64(I){aj=F
I=bt
goto G
}
ba=0
ak=ba-F
*(*int32)(unsafe.Add(a,_consts[26]))=ak
bb=27990176
bc=1-F
if bc==ba{f=ak
o=bb
goto c
}
base.MemoryCopy(m,int32(27990176),F+d+47,bc)
f=ak
o=bb
c:bd=0
if uint32(h+p+f-32766)<4294934528{c=bd
goto a
}
cx= *(*int32)(unsafe.Add(a,_consts[20]))
g=cx+20
if p!=0{goto H
}
I:cy=58
*_u8(a,uint32(g+p))=uint8(cy)
be=p+1
if h!=0{goto J
}
K:al=be+h
if f!=0{goto L
}
x=al
M:cA= *(*int32)(unsafe.Add(a,_consts[29]))
if cA==0{goto N
}
bg= *(*int32)(unsafe.Add(a,_consts[30]))
if bg!=0{j=bg
goto f
}
am=0
bh= *(*int32)(unsafe.Add(a,_consts[29]))
if bh==am{j=am
goto f
}
an=bh
O:ao= *_i32(a,uint32(an)+12)
if ao!=0{goto P
}
Q:bi= *_i32(a,uint32(an)+32)
if bi!=0{an=bi
goto O
}
j=am
f:if j==0{goto R
}
bj=0
bk= *_i32(a,uint32(j)+16)
if bk==bj{y=bj
goto q
}
G=bk
S:ap=G-1
cD=int32(*_u8(a,uint32(G+(j+19))))
if cD==47{y=ap
goto q
}
if G!=1{G=ap
goto S
}
y=ap
q:bl=x+1
aq=bl+y
if 32767<uint32(aq){c=bd
goto a
}
cE=58
*_u8(a,uint32(g+x))=uint8(cE)
if y==0{z=aq
goto g
}
base.MemoryCopy(m,bl+g,j+20,y)
z=aq
g:cF=0
*_u8(a,uint32(z+g))=uint8(cF)
ar= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(ar)+16)=z
*_i64(a,uint32(ar)+8)=0
c=ar
goto a
A:K= *(*int32)(unsafe.Add(a,_consts[31]))
if k==0{goto T
}
bG=Fn37997(m,K)
a=m.M
if 4096<uint32(bG+1){goto U
}
bH=Fn37991(m,k,K)
a=m.M
aE=bH
V:L=aE
r:if L!=0{goto W
}
aH=aB
X:b=aH
goto B
T:aD=Fn37993(m,K)
a=m.M
if aD!=0{aE=aD
goto V
}
*(*int32)(unsafe.Add(a,_consts[32]))=48
L=0
goto r
U: *(*int32)(unsafe.Add(a,_consts[32]))=68
L=0
goto r
W:s=Fn37997(m,k)
a=m.M
l=Fn11462(m,(s+28)&-8)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
*_i32(a,uint32(l)+16)=s
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
aF=l+20
if s!=0{goto Y
}
Z:bJ=1
*(*uint8)(unsafe.Add(a,_consts[24]))=uint8(bJ)
*(*int32)(unsafe.Add(a,_consts[23]))=l
aG=0
*_u8(a,uint32(s+aF))=uint8(aG)
*(*int32)(unsafe.Add(a,_consts[22]))=aG
aH=l
goto X
b:return 0
Y:base.MemoryCopy(m,aF,k,s)
goto Z
C: *_i32(a,uint32(d))=aw
bK= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(d)+4)=bK
Fn5134(m,3,8945814,d)
a=m.M
bL=m.ExcPending
if bL!=0{goto b
}
c=0
goto a
D:bN= *_i32(a,uint32(b)+16)
h=bN
C=aI
goto e
m:bS=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if bS==0{goto aa
}
ab:bm= *_i64(a,uint32(b)+8)
if bm==0{goto ac
}
as=bm
ad:A= *(*int32)(unsafe.Add(a,_consts[17]))
bX= *_i32(a,uint32(A)+144)
aJ= *_i32(a,uint32(A+bX&base.I32_wrap_i64(as))+168)
if aJ==0{goto s
}
aK=aJ
ae:t=A+144+aK<<3
cG= *_i64(a,uint32(t)+8)
if cG!=as{goto t
}
O= *_i32(a,uint32(t)+16)
bY= *_i32(a,uint32(b)+16)
if O!=bY{goto t
}
P=0
if O==P{T=P
goto u
}
Q=t+20
R=aI
aL=O
af:aM=int32(*_u8(a,uint32(Q)))
aN=int32(*_u8(a,uint32(R)))
if aM==aN{goto ag
}
T=aM-aN
u:if T==0{V=t
W=A
goto n
}
t:aP= *_i32(a,uint32(t-4))
if aP!=0{aK=aP
goto ae
}
s:Fn5224(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto b
}
b0=int32(*_u8(a,uint32(b)+4))
if b0&64==0{goto ah
}
ai:n=Fn5233(m,b)
a=m.M
b2=m.ExcPending
if b2!=0{goto b
}
if b!=n{goto aj
}
U=0
b3=int32(*_u8(a,uint32(n)+4))
if b3&64!=0{u=U
goto h
}
b4= *_i32(a,uint32(n))
aQ=b4-1
*_i32(a,uint32(n))=aQ
if aQ!=0{u=U
goto h
}
Fn11415(m,n)
a=m.M
b5=m.ExcPending
if b5!=0{goto b
}
u=U
h:Fn5223(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto b
}
aR=0
if u==aR{c=aR
goto a
}
b7= *(*int32)(unsafe.Add(a,_consts[17]))
V=u
W=b7
goto n
aa:bT=Fn5239(m)
a=m.M
bU=m.ExcPending
if bU!=0{goto b
}
if bT== -1{goto s
}
bV=1
*(*uint8)(unsafe.Add(a,_consts[33]))=uint8(bV)
goto ab
ac:bW= *_i32(a,uint32(b)+16)
bn=Fn13773(m,b+20,bW)
a=m.M
*_i64(a,uint32(b)+8)=bn
as=bn
goto ad
ag:S=1
aO=aL-S
if aO!=0{Q=Q+S
R=R+S
aL=aO
goto af
}
T=P
goto u
ah:b1= *_i32(a,uint32(b))
*_i32(a,uint32(b))=b1+1
goto ai
aj:u=n
goto h
F:f=aY
o=aZ
goto c
o:cf=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if cf==0{goto ak
}
al:bq= *_i64(a,uint32(e)+8)
if bq==0{goto am
}
at=bq
an:D= *(*int32)(unsafe.Add(a,_consts[17]))
ck= *_i32(a,uint32(D)+144)
a0= *_i32(a,uint32(D+ck&base.I32_wrap_i64(at))+168)
if a0==0{goto v
}
a1=a0
ao:v=D+144+a1<<3
cH= *_i64(a,uint32(v)+8)
if cH!=at{goto w
}
ab= *_i32(a,uint32(v)+16)
cl= *_i32(a,uint32(e)+16)
if ab!=cl{goto w
}
ac=0
if ab==ac{ag=ac
goto x
}
ad=v+20
ae=aZ
a2=ab
ap:a3=int32(*_u8(a,uint32(ad)))
a4=int32(*_u8(a,uint32(ae)))
if a3==a4{goto aq
}
ag=a3-a4
x:if ag==0{ah=v
ai=D
goto p
}
w:a6= *_i32(a,uint32(v-4))
if a6!=0{a1=a6
goto ao
}
v:Fn5224(m)
a=m.M
cm=m.ExcPending
if cm!=0{goto b
}
E= *(*int32)(unsafe.Add(a,_consts[27]))
cn=int32(*_u8(a,uint32(E)+4))
if cn&64==0{goto ar
}
as:i=Fn5233(m,E)
a=m.M
cp=m.ExcPending
if cp!=0{goto b
}
cq= *(*int32)(unsafe.Add(a,_consts[27]))
if i!=cq{goto at
}
a7= *_i32(a,uint32(i)+4)
if a7&64!=0{w=0
goto i
}
cr= *_i32(a,uint32(i))
a8=cr-1
*_i32(a,uint32(i))=a8
if a8!=0{w=0
goto i
}
if a7&128!=0{goto au
}
Fn11415(m,i)
a=m.M
cs=m.ExcPending
if cs!=0{goto b
}
av:w=0
i:Fn5223(m)
a=m.M
ct=m.ExcPending
if ct!=0{goto b
}
if w==0{goto aw
}
cu= *(*int32)(unsafe.Add(a,_consts[17]))
ah=w
ai=cu
goto p
ak:cg=Fn5239(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto b
}
if cg== -1{goto v
}
ci=1
*(*uint8)(unsafe.Add(a,_consts[33]))=uint8(ci)
goto al
am:cj= *_i32(a,uint32(e)+16)
br=Fn13773(m,e+20,cj)
a=m.M
*_i64(a,uint32(e)+8)=br
at=br
goto an
aq:af=1
a5=a2-af
if a5!=0{ad=ad+af
ae=ae+af
a2=a5
goto ap
}
ag=ac
goto x
ar:co= *_i32(a,uint32(E))
*_i32(a,uint32(E))=co+1
goto as
at:w=i
goto i
au:Fn38023(m,i)
a=m.M
goto av
aw:c=0
goto a
H:base.MemoryCopy(m,g,aw,p)
goto I
J:base.MemoryCopy(m,be+g,C,h)
goto K
L:cz=58
*_u8(a,uint32(g+al))=uint8(cz)
bf=al+1
if f!=0{goto ax
}
ay:x=f+bf
goto M
ax:base.MemoryCopy(m,bf+g,o,f)
goto ay
N:z=x
goto g
az:cC= *_i32(a,uint32(ao)+104)
j=cC
goto f
P:cB=int32(*_u8(a,uint32(ao)))
if cB!=1{goto az
}
goto Q
R:z=x
goto g
}
func Fn5382(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64,l5 int32)int32{a:=m.M
var c,b3,b4,b5,b,b6,n,b7,b8,I,Z,b9,aH,ca,cb,t int32
var cc,J,cd,ce,B,aI,K,aa,cf,aJ,cg,ch,aK,L,aL,ci int32
var u,v,aM,cj,ab,aN,aO,ck,aP,cl,aQ,aR,aS,N,aT,O int32
var aU,aV,aW,aX,aY,aZ,i,j,a0,a1,a2,a3,a4,a5,a6,a7 int32
var cm,a8,a9,ba,ac,P,bb,w,bc,cn,co,bd,cp,be,ad,cq int32
var ae,cr,bf,cs,ct,cu,cv,cw,cx,cy,cz,cA,cB,af,bg,cC int32
var cD,cE,cF,cG,ag,cH,bh,cI,cJ,cK,Q,cL,cM,cN,cO,cP int32
var cQ,bi,cR,cS,cT,cU,cV,bj,bk,C,o,D,cW,cX,cY,cZ int32
var c0,bl,c1,c2,c3,p,q,r,s,ah,bm,bn,bo,c4,c5,c6 int32
var E,x,y,ai,c7,c8,bp,c9,bq,br,da,db,dc,dd,F,de int32
var aj,ak,e,f,df,dg,d,bs,al,R,dh,am,G,bt,an,bu int32
var bv,bw,ao,di,bx,by,bz,dj,z,dk,dl,bA,ap,S,dm,aq int32
var H,bB,ar,bC,bD,bE,as,dn,bF,bG,bH,do,A,dp,dq,dr int32
var ds,dt,du,dv,dw,bI,dx,bJ,at,dy,bK,au,bL,T,U,bM int32
var dz,dA,bN,av,bO,aw,g,dB,ax,dC,dD,dE,dF,dG,dH,dI int32
var dJ,bP,bQ,dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT,dU,bR,dV int32
var dW,dX,h,k,V,bS,dY,dZ,d0,bT,d1,W,d2,d3,ay,d4 int32
var d5,az,d6,d7,bU,d8,aA,bV,d9,bW,ea,eb,ec,ed,ee,ef int32
var eg,eh,l int32
var ei,ej,ek,el,em,en,eo,ep,eq,er,aB,bX,aC,bY,aD,X int64
var es,bZ,aE,b0,aF,Y,et,b1,eu,ev,aG,ew,ex,b2,ey int64
_,_,_,_,_,_,_,_,_=dk,dp,dr,dG,dK,dN,dQ,dW,eu
c=0
b3=m.G0
b4=m.G4
if b3-b4<65536{goto y
}
b5=m.G0
b=b5-32
m.G0=b
if l2==0{goto z
}
n=l2
A:b7=Fn5383(m,l0,l3,l4)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7==0{l=c
goto b
}
I=n&15
switch I-1{case 0:goto B
default:case 5:goto C
case 6:goto D
}
cv=int32(*_u16(a,uint32(l0)+14))
cw=cv|2
*_u16(a,uint32(l0)+14)=uint16(cw)
switch I-1{case 0,5,6:goto n
default:case 4:goto E
case 7:goto F
case 8:goto G
case 9:goto H
}
if l5==0{goto I
}
cA=Fn13254(m)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=cA
ah=0
bm=c
bn=c
bo=c
J:Fn5384(m,l0,l5,ah,0)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
c5=int32(*_u8(a,uint32(l5)+8))
if c5!=6{goto K
}
L:E=ah+1
x=bm
y=bn
ai=bo
o:if n&527==520{goto M
}
F=E
N:de= *_i32(a,uint32(l0)+32)
if F<de{goto O
}
V=c
P:switch I-8{case 0:goto Q
default:case 2:goto R
}
h:eb=int32(*_u16(a,uint32(l0)+14))
ec=eb&65533
*_u16(a,uint32(l0)+14)=uint16(ec)
l=1
b:m.G0=b+32
return l
y:base.Wasm_trap_unreachable()
for{}
z:b6= *_i32(a,uint32(l0)+36)
n=b6
goto A
n:base.Wasm_trap_unreachable()
for{}
a:return 0
D:P= *_i32(a,uint32(l0)+40)
if P== -1{goto S
}
bb=P
T:if n&96!=0{goto U
}
w=P
V:if w<0{goto W
}
co= *_i32(a,uint32(l0)+32)
if co<=w{goto X
}
be=n& -16
if be!=32{goto p
}
if P== -1{ad=1
goto q
}
if w==0{goto p
}
ad=0
q:Fn5384(m,l0,l1,ad,0)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
ae=1
if l5==0{l=ae
goto b
}
if be==32{goto Y
}
Z:bf=0
aa:Fn5384(m,l0,l5,bf,0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct=int32(*_u8(a,uint32(l5)+8))
if ct==6{l=ae
goto b
}
Fn13646(m,l5)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
l=ae
goto b
B:Z= *_i32(a,uint32(l0)+60)
if Z!=0{goto ab
}
aH= *(*int32)(unsafe.Add(a,_consts[34]))
ca= *_i32(a,uint32(aH)+24)
cb= *_i32(a,uint32(aH)+16)
t=Fn11462(m,(ca-int32(uint32(cb^-1)>>30)&1)<<4+56)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i64(a,uint32(t))=0
*_i32(a,uint32(t))=l0
J=t+8
cd= *(*int32)(unsafe.Add(a,_consts[34]))
Fn13598(m,J,cd)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[34]))
aI=0
*_i32(a,uint32(J)+24)=aI
K= *_i32(a,uint32(B)+24)
if K==aI{goto k
}
aa=t+40
cf=int32(*_u8(a,uint32(B)+19))
if cf&2==0{goto r
}
aJ= *_i32(a,uint32(B)+216)
if aJ==0{goto r
}
cg= *(*int32)(unsafe.Add(a,_consts[35]))
ch= *_i32(a,uint32(cg+aJ))
aK=ch
ac:L= *_i32(a,uint32(aK))
aL=L+K<<4
ci=int32(*_u8(a,uint32(B)))
if ci!=1{goto ad
}
aS=K&3
if aS!=0{goto ae
}
aY=aa
aZ=L
af:if uint32((K-1)&268435455)<3{goto k
}
i=aY
j=aZ
ag:ek= *_i64(a,uint32(j)+8)
*_i64(a,uint32(i)+8)=ek
el= *_i64(a,uint32(j))
*_i64(a,uint32(i))=el
a0=24
em= *_i64(a,uint32(j+a0))
*_i64(a,uint32(i+a0))=em
a1=16
en= *_i64(a,uint32(j+a1))
*_i64(a,uint32(i+a1))=en
a2=40
eo= *_i64(a,uint32(j+a2))
*_i64(a,uint32(i+a2))=eo
a3=32
ep= *_i64(a,uint32(j+a3))
*_i64(a,uint32(i+a3))=ep
a4=48
eq= *_i64(a,uint32(j+a4))
*_i64(a,uint32(i+a4))=eq
a5=56
er= *_i64(a,uint32(j+a5))
*_i64(a,uint32(i+a5))=er
a6= -64
a7=j-a6
if a7!=aL{i=i-a6
j=a7
goto ag
}
k: *_i32(a,uint32(l0)+60)=J
cm= *_i32(a,uint32(l0)+96)
a8=1
*_i32(a,uint32(l0)+96)=cm+a8
a9= *_i32(a,uint32(t)+8)
*_i32(a,uint32(t)+8)=a9-a8
ba=a9
ac=J
ah: *_i32(a,uint32(ac))=ba
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=ac
l=1
goto b
C: *_i32(a,uint32(l1)+8)=3
l=1
goto b
ab:b9= *_i32(a,uint32(Z))
ba=b9+1
ac=Z
goto ah
r:aK=B+32
goto ac
ad:u=aa
v=L
ai:aM=4
cj= *_i32(a,uint32(v+aM))
ab= *_i32(a,uint32(v))
aN=8
aO= *_i32(a,uint32(v+aN))
*_i32(a,uint32(u+aN))=aO
*_i32(a,uint32(u+aM))=cj
*_i32(a,uint32(u))=ab
if aO&65280!=0{goto aj
}
ak:aP=12
cl= *_i32(a,uint32(v+aP))
*_i32(a,uint32(u+aP))=cl
aQ=16
aR=v+aQ
if aR!=aL{u=u+aQ
v=aR
goto ai
}
goto k
aj:ck= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=ck+1
goto ak
ae:N=aa
aT=aS
O=L
al:ei= *_i64(a,uint32(O)+8)
*_i64(a,uint32(N)+8)=ei
ej= *_i64(a,uint32(O))
*_i64(a,uint32(N))=ej
aU=16
aV=N+aU
aW=O+aU
aX=aT-1
if aX!=0{N=aV
aT=aX
O=aW
goto al
}
aY=aV
aZ=aW
goto af
S:bb=1
goto T
U:w=bb
goto V
W:bc=0
Fn13880(m,9434436,bc)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
l=bc
goto b
X:bd=0
Fn13880(m,8428696,bd)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
l=bd
goto b
p:ad=w
goto q
Y:cr= *_i32(a,uint32(l0)+40)
if 0<cr{bf=w
goto aa
}
goto Z
d:eg=int32(*_u16(a,uint32(l0)+14))
eh=eg&65533
*_u16(a,uint32(l0)+14)=uint16(eh)
l=c
goto b
l:Fn13803(m,l1)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
goto d
e:if l5==0{E=p
x=q
y=r
ai=s
goto o
}
ah=p
bm=q
bn=r
bo=s
goto J
s:D= *_i32(a,uint32(l0)+40)
if n&512!=0{goto am
}
cZ=Fn11547(m,l1,o)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if cZ!=0{goto d
}
bl= *_i32(a,uint32(o)+228)
if bl==0{p=C
q=o
r=c
s=D
goto e
}
if n&256==0{p=C
q=o
r=c
s=D
goto e
}
c1= *_i32(a,uint32(l1))
c2=Fn5385(m,bl,D,c1)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if c2!=0{goto l
}
p=C
q=o
r=c
s=D
goto e
t:p=bj
q=c
r=bk
s=c
goto e
E:cU= *(*int32)(unsafe.Add(a,_consts[36]))
Fn11549(m,l1)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
p=0
q=cU
r=c
s=c
goto e
H:cO= *_i32(a,uint32(l0)+40)
if cO==0{goto an
}
bi=0
cR= *_i32(a,uint32(l0)+32)
cS=Fn11465(m,16,cR,bi)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
bj=bi
bk=cS
goto t
G:Q= *_i32(a,uint32(l0)+40)
if Q==0{goto ao
}
cN= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=cN+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=Q
bj=0
bk=c
goto t
F:af= *_i32(a,uint32(l0)+44)
if n&128!=0{goto ap
}
if af!=0{C=0
o=af
goto s
}
cJ= *_i32(a,uint32(l0)+64)
Fn5342(m,cJ,l0,9431854,9069228)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto d
I:cx= *_i32(a,uint32(l0)+32)
cy=Fn13257(m,cx)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=cy
E=0
x=c
y=c
ai=c
goto o
ap:bg=0
Fn5384(m,l0,b+16,bg,bg)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD=int32(*_u8(a,uint32(b)+24))
if cD==6{goto aq
}
ag=af
ar:cH= *(*int32)(unsafe.Add(a,_consts[36]))
if ag!=0{goto as
}
bh=cH
at:Fn13803(m,b+16)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
C=1
o=bh
goto s
aq:cE= *_i32(a,uint32(b)+16)
cF=Fn12028(m,cE)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
ag=cF
goto ar
as:bh=ag
goto at
ao:cL= *_i32(a,uint32(l0)+64)
Fn5342(m,cL,l0,9431854,9479056)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto d
an:cP= *_i32(a,uint32(l0)+64)
Fn5342(m,cP,l0,9431854,9069590)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto d
am:cW= *_i32(a,uint32(o)+308)
if cW!=0{p=C
q=o
r=c
s=D
goto e
}
cX= *_i32(a,uint32(l0)+64)
Fn5342(m,cX,l0,9431854,8548510)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
goto d
K:Fn13646(m,l5)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
goto L
au:ed= *_i32(a,uint32(l0)+64)
Fn5342(m,ed,l0,9431854,8548510)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
goto l
M:Fn5384(m,l0,b+16,E,0)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c8=int32(*_u8(a,uint32(b)+24))
if c8==6{goto av
}
bq=9844351
br=0
aw:da= *_i32(a,uint32(x)+308)
db=m.T0[da].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,x,bq,br,0)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
Fn13803(m,b+16)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if db== -1{goto au
}
F=E+1
goto N
av:bp= *_i32(a,uint32(b)+16)
c9= *_i32(a,uint32(bp)+16)
bq=bp+20
br=c9
goto aw
O:aj=F
aB=base.I64_extend_i32_u(F)
ak=F*24
e=c
f=c
ax:Fn5384(m,l0,b+16,aj,0)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg= *_i32(a,uint32(l0)+28)
d= *_i32(a,uint32(dg+ak))
switch I-1{case 0,5,6:goto n
case 1:goto ay
case 2:goto az
default:case 4,7,8:goto aA
case 9:goto aB
case 10:goto aC
}
bA= *_i32(a,uint32(l1))
ap=int32(*_i8(a,uint32(d)+20))
if 57<ap{goto i
}
S= *_i32(a,uint32(d)+16)
if ap<=47{goto aD
}
aE:aq=d+20
H=0
bB=int32(*_u8(a,uint32(aq)))
ar=base.B2i32(bB==45)
bC=aq+ar
bZ=int64(*_i8(a,uint32(bC)))
if base.B2i32(1<uint32(S))&base.B2i32(bZ==48)!=0{A=H
goto f
}
if 19<S-ar{A=H
goto f
}
aE=bZ-48
*_i64(a,uint32(b))=aE
if bB==45{goto aF
}
bD=1
aG:if S!=bD{goto aH
}
Y=aE
aI:do=int32(*_u8(a,uint32(aq)))
if do==45{goto aJ
}
if Y<0{A=H
goto f
}
aK:A=1
f:if A==0{goto i
}
et= *_i64(a,uint32(b))
dp=Fn13303(m,bA,et,b+16)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
aL:dt= *_i32(a,uint32(l1))
du=Fn13297(m,dt,aB,b+16)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
if du==0{h=e
k=f
goto c
}
dw=int32(*_u8(a,uint32(b)+25))
if dw==0{h=e
k=f
goto c
}
bI= *_i32(a,uint32(b)+16)
dx= *_i32(a,uint32(bI))
*_i32(a,uint32(bI))=dx+1
h=e
k=f
c:b2=aB+1
ey=int64(*_i32(a,uint32(l0)+32))
if b2<ey{aj=aj+1
aB=b2
ak=ak+24
e=h
f=k
goto ax
}
V=h
goto P
j:dW=Fn13286(m,bs,d,b+16)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
h=e
k=f
goto c
aB:ex= *_i64(a,uint32(b)+16)
bR=y+e<<4
dV= *_i32(a,uint32(b)+24)
*_i32(a,uint32(bR)+8)=dV
*_i64(a,uint32(bR))=ex
h=e+1
k=f
goto c
aA:dS= *_i32(a,uint32(l1))
Fn11630(m,x,dS,d,b+16)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
Fn13803(m,b+16)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
h=e
k=f
goto c
az:dP= *_i32(a,uint32(l1))
dQ=Fn13302(m,dP,b+16)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
h=e
k=f
goto c
aC:bJ= *_i32(a,uint32(l1))
b1= *_i64(a,uint32(d)+8)
if b1==0{goto aM
}
aG=b1
aN:at= *_i32(a,uint32(bJ)+16)
dy= *_i32(a,uint32(bJ)+12)
bK= *_i32(a,uint32(at+(dy|base.I32_wrap_i64(aG))<<2))
if bK== -1{goto aO
}
au=bK+at
bL= *_i32(a,uint32(au)+24)
if bL==d{aw=au
goto u
}
T=au
U=bL
aP:ew= *_i64(a,uint32(T)+16)
if ew!=aG{goto m
}
if U==0{goto m
}
bM= *_i32(a,uint32(U)+16)
dz= *_i32(a,uint32(d)+16)
if bM!=dz{goto m
}
dA=Fn37983(m,U+20,d+20,bM)
a=m.M
if dA==0{aw=T
goto u
}
m:bN= *_i32(a,uint32(T)+12)
if bN== -1{goto aQ
}
av=bN+at
bO= *_i32(a,uint32(av)+24)
if bO!=d{T=av
U=bO
goto aP
}
aw=av
u:g=aw
v:if g!=0{goto aR
}
dM= *_i32(a,uint32(l1))
dN=Fn13286(m,dM,d,b+16)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
h=e
k=f
goto c
ay:bs= *_i32(a,uint32(l1))
al=int32(*_i8(a,uint32(d)+20))
if 57<al{goto j
}
R= *_i32(a,uint32(d)+16)
if al<=47{goto aS
}
aT:am=d+20
G=0
bt=int32(*_u8(a,uint32(am)))
an=base.B2i32(bt==45)
bu=am+an
bX=int64(*_i8(a,uint32(bu)))
if base.B2i32(1<uint32(R))&base.B2i32(bX==48)!=0{z=G
goto g
}
if 19<R-an{z=G
goto g
}
aC=bX-48
*_i64(a,uint32(b))=aC
if bt==45{goto aU
}
bv=1
aV:if R!=bv{goto aW
}
X=aC
aX:dj=int32(*_u8(a,uint32(am)))
if dj==45{goto aY
}
if X<0{z=G
goto g
}
aZ:z=1
g:if z==0{goto j
}
es= *_i64(a,uint32(b))
dk=Fn13303(m,bs,es,b+16)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
h=e
k=f
goto c
aS:if al!=45{goto j
}
dh=int32(*_u8(a,uint32(d)+21))
if uint32((dh-58)&255)<246{goto j
}
goto aT
aU:bv=2
goto aV
aW:bw=an^ -1+R
bY=aC
ao=bu+1
a0:di=int32(*_u8(a,uint32(ao)))
bx=di-48
if 9<uint32(bx&255){z=G
goto g
}
aD=bY*10+base.I64_extend_i32_u(bx)&255
*_i64(a,uint32(b))=aD
by=1
bz=bw-by
if bz!=0{bw=bz
bY=aD
ao=ao+by
goto a0
}
X=aD
goto aX
aY:if X-1<0{z=G
goto g
}
*_i64(a,uint32(b))=0-X
goto aZ
i:dr=Fn13286(m,bA,d,b+16)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
goto aL
aD:if ap!=45{goto i
}
dm=int32(*_u8(a,uint32(d)+21))
if uint32((dm-58)&255)<246{goto i
}
goto aE
aF:bD=2
goto aG
aH:bE=ar^ -1+S
b0=aE
as=bC+1
a1:dn=int32(*_u8(a,uint32(as)))
bF=dn-48
if 9<uint32(bF&255){A=H
goto f
}
aF=b0*10+base.I64_extend_i32_u(bF)&255
*_i64(a,uint32(b))=aF
bG=1
bH=bE-bG
if bH!=0{bE=bH
b0=aF
as=as+bG
goto a1
}
Y=aF
goto aI
aJ:if Y-1<0{A=H
goto f
}
*_i64(a,uint32(b))=0-Y
goto aK
aM:eu=Fn13772(m,d)
a=m.M
ev= *_i64(a,uint32(d)+8)
aG=ev
goto aN
aO:g=0
goto v
aQ:g=0
goto v
aR:dB=int32(*_u8(a,uint32(g)+8))
if dB!=7{goto a2
}
dI= *_i32(a,uint32(g)+4)
dJ= *_i32(a,uint32(g))
bP=dJ
bQ=dI
a3:dK=Fn13302(m,bP,b+16)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
h=e
k=bQ
goto c
a2:ax=Fn13254(m)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
dD= *_i32(a,uint32(g))
dE= *_i32(a,uint32(g)+4)
dF= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+8)=dF
*_i32(a,uint32(b)+4)=dE
*_i32(a,uint32(g)+4)=f
*_i32(a,uint32(g)+8)=775
*_i32(a,uint32(b))=dD
*_i32(a,uint32(g))=ax
dG=Fn13302(m,ax,b)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
bP=ax
bQ=f
goto a3
R:bT= *_i32(a,uint32(l0)+40)
d1=int32(*_u8(a,uint32(bT)+6))
if d1&4==0{az=bT
goto w
}
W=Fn11446(m)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
d3= *_i32(a,uint32(l0)+40)
base.MemoryCopy(m,W,d3,int32(156))
ay= *_i32(a,uint32(W)+8)
d4=int32(*_u8(a,uint32(ay)+4))
if d4&64!=0{az=W
goto w
}
d5= *_i32(a,uint32(ay))
*_i32(a,uint32(ay))=d5+1
az=W
w:d6= *_i32(a,uint32(l0)+52)
d7= *_i32(a,uint32(l0)+48)
bU=0
Fn12023(m,az,d6,d7,l1,V,y,bU,bU)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
if V!=0{goto a4
}
x:Fn11415(m,y)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
goto h
Q:bS= *_i32(a,uint32(x)+228)
if bS==0{goto h
}
if n&768!=0{goto h
}
dY= *_i32(a,uint32(l1))
dZ=Fn5385(m,bS,ai,dY)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if dZ==0{goto h
}
goto l
a4:aA=y
bV=V
a5:Fn13803(m,aA)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
bW=bV-1
if bW!=0{aA=aA+16
bV=bW
goto a5
}
goto x
goto x
}
func Fn7212(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ai,bh,b,bi,d,aj,bj,bk,ak,bl,n,bm,o,bn,E,bo int32
var al,p,bp,am,bq,F,G,an,ao,ap,q,aq,r,ar,br,H int32
var as,bs,bt,I,at,au,bu,bv,J,bw,bx,by,bz,bA,bB,s int32
var bC,av,aw,bD,bE,K,ax,ay,bF,bG,L,bH,bI,bJ,bK,bL int32
var bM,bN,bO,az,bP,aA,bQ,bR,bS,bT,bU,bV,c,N,O,bW int32
var t,bX,bY,P,aB,bZ,f,aC,b0,b1,aD,b2,Q,i,b3,b4 int32
var b5,aE,b6,u,aF,b7,R,b8,b9,ca,aG,cb,cc,aH,cd,aI int32
var ce,aJ,aK,v,cf,aL,S,T,cg,ch,aM,ci,cj,ck,aN,cl int32
var cm,aO,cn,aP,co,aQ,aR,w,cp,aS,U,V,W,cq,aT,aU int32
var cr,cs,ct,cu,cv,cw,cx,cy,cz,j,aV,cA,aW,cB,aX,cC int32
var aY,X,x,aZ,Y,a0,cD,Z,cE,k,cF,a1,cG,cH,cI,cJ int32
var y,z,a2,cK,cL,cM,cN,cO,l,cP,a3,A,a4,aa,ab,a5 int32
var ac,cQ,a6,cR,ad,a7,a8,h,ae,a9,e,cS,cT,ba,cU,af int32
var cV,ag,cW,bb,cX,ah,cY,cZ,c0,g int32
var c1,bc,c2,B,bd,be,c3,bf,C,c4,c5,c6,D,c7,c8,c9 int64
var bg,da int64
_,_,_,_,_,_,_=bU,bX,ca,ci,ck,cL,cZ
ai=0
bh=m.G0
b=bh-96
m.G0=b
*_i64(a,uint32(b)+16)=0
bi= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(bi-16))
if d==ai{goto x
}
n= *_i32(a,uint32(l0)+28)
if l3!=0{goto y
}
*_i32(a,uint32(b)+12)=0
if uint32(n-3)<=4294967293{goto z
}
av=48
aw=l0+av
bD=Fn11608(m,aw,b+av,b+28,b+12)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD!=0{goto A
}
Fn11603(m,b+28)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if n==1{goto j
}
L=l0- -64
bH=int32(*_u8(a,uint32(l0)+72))
if bH==4{goto B
}
bI=Fn11526(m,L,b+16,2)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI!=0{goto j
}
bK= *_i32(a,uint32(b)+12)
Fn11503(m,9,2,bK,0,L)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
b:m.G0=b+96
return
x:aj= *(*int32)(unsafe.Add(a,_consts[37]))
if aj!=0{goto C
}
D:ak=0
Fn13876(m,ak,8521472,ak)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto b
C:bj= *_i32(a,uint32(aj)+16)
bk= *(*int32)(unsafe.Add(a,_consts[38]))
if bj==bk{goto b
}
goto D
a:return
k:N=b+56
O=b+28
bW= *_i32(a,uint32(b)+28)
if bW!=0{goto E
}
t=0
bX=Fn11607(m,b+56,t,t,t,b+28,t)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
c3= *_i64(a,uint32(b)+16)
bf=c3
F:P=base.I32_wrap_i64(bf|base.I64_extend_i32_u(l2))&255
aB=0
bZ=m.G0
f=bZ-48
m.G0=f
aC= *(*int32)(unsafe.Add(a,_consts[36]))
b0=int32(*_u8(a,uint32(d)))
if b0!=1{goto l
}
if d==aC{goto l
}
b1= *_i32(a,uint32(d)+4)
*_i32(a,uint32(f))=b1
aD=0
Fn13876(m,aD,8802501,f)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
g=aD
c:m.G0=f+48
if l3!=0{goto b
}
if g==0{goto b
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=g
goto b
G:bS= *_i32(a,uint32(H)+12)
if 0<=bS{c=H
be=bd
goto k
}
bT= *(*int32)(unsafe.Add(a,_consts[38]))
bU=Fn11991(m,bT,0,8391993,0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto b
m:bQ= *(*int32)(unsafe.Add(a,_consts[38]))
Fn11514(m,bQ,aA,8577590,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto b
e:bd= *_i64(a,uint32(b)+16)
if bd&-25==0{goto G
}
aA=3
goto m
n:bO= *_i32(a,uint32(d)+4)
az=bO+20
*_i32(a,uint32(b)+12)=az
Fn11503(m,3,1,az,0,E)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto b
y: *_i32(a,uint32(b)+12)=0
if n&-2!=2{goto H
}
E=l0+48
bo=int32(*_u8(a,uint32(l0)+56))
if bo!=8{goto n
}
al= *_i32(a,uint32(E))
p= *_i32(a,uint32(al)+16)
if d!=p{goto I
}
H=al
J:as=l0- -64
bs=Fn11608(m,as,b+48,b+28,b+12)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs!=0{goto K
}
Fn11603(m,b+28)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if n==2{goto e
}
J=l0+80
bw=int32(*_u8(a,uint32(l0)+88))
if bw==4{goto L
}
bx=Fn11526(m,J,b+16,3)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx!=0{goto e
}
bz= *_i32(a,uint32(b)+12)
Fn11503(m,9,3,bz,0,J)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto b
H:Fn11502(m,2,3)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
o=0
Fn11503(m,1,o,o,o,o)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto b
I:bp=int32(*_u8(a,uint32(d)+16))
if bp&1!=0{goto M
}
ap=p
N:q= *_i32(a,uint32(ap)+8)
aq=base.B2i32(q==d)
if q==d{r=aq
goto f
}
if q!=0{ap=q
goto N
}
r=aq
f:ar=r
O:if ar==0{goto n
}
br= *_i32(a,uint32(E))
H=br
goto J
M:am= *_i32(a,uint32(p)+312)
if am==0{goto P
}
bq= *_i32(a,uint32(p)+328)
F=bq
G=am-1
Q:an= *_i32(a,uint32(F))
ao=base.B2i32(an==d)
if an==d{r=ao
goto f
}
if G!=0{F=F+4
G=G-1
goto Q
}
r=ao
goto f
P:ar=0
goto O
K:I= *_i32(a,uint32(b)+12)
if I!=0{goto R
}
at=9
S:if I!=0{goto T
}
au=12
U:Fn11503(m,at,2,I,au,as)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto b
R:at=2
goto S
T:au=0
goto U
L:c1= *_i64(a,uint32(J))
*_i64(a,uint32(b)+16)=c1
goto e
z:Fn11502(m,1,2)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
s=0
Fn11503(m,1,s,s,s,s)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto b
A:K= *_i32(a,uint32(b)+12)
if K!=0{goto V
}
ax=9
W:if K!=0{goto X
}
ay=12
Y:Fn11503(m,ax,1,K,ay,aw)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto b
V:ax=2
goto W
X:ay=0
goto Y
o:if B&-25!=0{aA=2
goto m
}
if uint64(B)<16{c=0
be=B
goto k
}
bM= *(*int32)(unsafe.Add(a,_consts[38]))
Fn11514(m,bM,2,9225244,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto b
j:c2= *_i64(a,uint32(b)+16)
B=c2
goto o
B:bc= *_i64(a,uint32(L))
*_i64(a,uint32(b)+16)=bc
B=bc
goto o
E:bf=be
goto F
l:Q=d
p:i= *_i32(a,uint32(Q)+8)
if i==0{goto Z
}
b3=int32(*_u8(a,uint32(i)))
if b3!=1{Q=i
goto p
}
if i==aC{Q=i
goto p
}
b4= *_i32(a,uint32(d)+4)
b5= *_i32(a,uint32(i)+4)
*_i32(a,uint32(f)+20)=b5
*_i32(a,uint32(f)+16)=b4
aE=0
Fn13876(m,aE,9201264,f+16)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
g=aE
goto c
Z:if c!=0{goto aa
}
cK= *_i32(a,uint32(d)+16)
if cK&268435539!=0{goto ab
}
cN=Fn11543(m,d)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN!=0{goto g
}
l=Fn13602(m,d)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
a3= *_i32(a,uint32(l)+16)
A= *_i32(a,uint32(a3)+24)
if A<=0{g=l
goto c
}
a4=4
aa=A<<2-a4
ab=A<<(uint(a4)%32)+l+28
a5=A+1
ac=aB
ac: *_i64(a,uint32(ab-4))=0
cQ= *_i32(a,uint32(a3)+224)
a6= *_i32(a,uint32(cQ+aa))
if a6!=0{goto ad
}
ad=ac
ae:a7=1
a8=a5-a7
if uint32(a7)<uint32(a8){aa=aa-4
ab=ab-16
a5=a8
ac=ad
goto ac
}
h=l
ae=ad
af:if ae==0{g=h
goto c
}
a9= *_i32(a,uint32(h)+12)
*_i32(a,uint32(h)+12)=a9| -2147483648
if P&1!=0{goto ag
}
ah:e=Fn11439(m)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
cT= *_i32(a,uint32(O)+16)
*_i32(a,uint32(e)+16)=cT
c9= *_i64(a,uint32(O)+8)
*_i64(a,uint32(e)+8)=c9
bg= *_i64(a,uint32(O))
*_i64(a,uint32(e))=bg
if base.I32_wrap_i64(bg)==28090144{goto ai
}
aj:af= *_i32(a,uint32(e)+12)
if af!=0{goto ak
}
al:ag= *_i32(a,uint32(e)+16)
if ag!=0{goto am
}
an:bb= *_i32(a,uint32(N)+8)
*_i32(a,uint32(e)+32)=bb
cX= *_i32(a,uint32(N)+4)
*_i32(a,uint32(e)+28)=cX
ah= *_i32(a,uint32(N))
*_i32(a,uint32(e)+24)=ah
if bb&65280!=0{goto ao
}
ap: *_i32(a,uint32(e)+44)=ae
*_u8(a,uint32(e)+40)=uint8(P)
da=int64(*_u32(a,uint32(h)+8))
*_i32(a,uint32(f)+40)=13
*_i32(a,uint32(f)+32)=e
cZ=Fn13300(m,28089768,da,f+32)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
g=h
goto c
g:g=0
goto c
aa:u=c
aq:aF= *_i32(a,uint32(u)+24)
if aF==0{goto q
}
b7=int32(*_u8(a,uint32(aF)+10))
if b7==0{goto q
}
R=0
Fn13876(m,R,8730207,R)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
g=R
goto c
ar:aM= *_i32(a,uint32(c)+12)
if 1073741824<=uint32(aM){goto as
}
ck=28089768
D=int64(*_u32(a,uint32(c)+8))
aN=0
cl=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if cl&4!=0{goto at
}
aP= *(*int32)(unsafe.Add(a,_consts[40]))
co= *(*int32)(unsafe.Add(a,_consts[41]))
aQ= *_i32(a,uint32(aP+(co|base.I32_wrap_i64(D))<<2))
if aQ== -1{U=aN
goto h
}
aR=aQ
au:w=aR+aP
c8= *_i64(a,uint32(w)+16)
if c8!=D{goto r
}
cp= *_i32(a,uint32(w)+24)
if cp!=0{goto r
}
V=w
s:if V!=0{goto av
}
if 15<uint32(P){goto d
}
aT= *_i32(a,uint32(c)+4)
if aT&256!=0{goto d
}
aU= *_i32(a,uint32(c)+20)
cr= *_i32(a,uint32(aU)+8)
if cr==1284{goto aw
}
ax: *_i32(a,uint32(c)+4)=aT|256
cu= *_i32(a,uint32(c))
*_i32(a,uint32(c))=cu+1
cv= *_i32(a,uint32(aU)+8)
m.T0[cv].(func(*base.Module,int32))(m,c)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx= *_i32(a,uint32(c))
*_i32(a,uint32(c))=cx-1
cy= *(*int32)(unsafe.Add(a,_consts[37]))
if cy!=0{goto g
}
d:cz= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=cz& -257
j= *_i32(a,uint32(c)+24)
if j!=0{goto ay
}
az:aY= *_i32(a,uint32(d)+24)
if aY<=0{g=c
goto c
}
X=0
x=aB
aZ=ai
Y=aY
aA:a0= *_i32(a,uint32(c)+16)
cD= *_i32(a,uint32(a0)+224)
Z= *_i32(a,uint32(cD+X))
if Z==0{y=x
z=Y
goto t
}
cE= *_i32(a,uint32(Z))
k=c+32+(cE-32)&-16
cF=int32(*_u8(a,uint32(k)+8))
if cF!=0{goto aB
}
aC: *_i32(a,uint32(k)+12)=5
cJ= *_i32(a,uint32(d)+24)
y=x+1
z=cJ
t:a2=aZ+1
if a2<z{X=X+4
x=y
aZ=a2
Y=z
goto aA
}
h=c
ae=y
goto af
q:b9= *_i32(a,uint32(u)+12)
if b9&-1073741824!=1073741824{goto ar
}
ca=28089768
C=int64(*_u32(a,uint32(u)+8))
aG=0
cb=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if cb&4!=0{goto aD
}
aI= *(*int32)(unsafe.Add(a,_consts[40]))
ce= *(*int32)(unsafe.Add(a,_consts[41]))
aJ= *_i32(a,uint32(aI+(ce|base.I32_wrap_i64(C))<<2))
if aJ== -1{S=aG
goto i
}
aK=aJ
aE:v=aK+aI
c5= *_i64(a,uint32(v)+16)
if c5!=C{goto u
}
cf= *_i32(a,uint32(v)+24)
if cf!=0{goto u
}
T=v
v:cg= *_i32(a,uint32(T))
ch= *_i32(a,uint32(cg))
u=ch
goto aq
i:T=S
goto v
aD:c4=int64(*(*uint32)(unsafe.Add(a,_consts[42])))
if uint64(C)<uint64(c4){goto aF
}
aG:T=0
goto v
aF:cc= *(*int32)(unsafe.Add(a,_consts[40]))
aH=cc+base.I32_wrap_i64(C)<<4
cd=int32(*_u8(a,uint32(aH)+8))
if cd!=0{S=aH
goto i
}
goto aG
aH:S=aG
goto i
u:aL= *_i32(a,uint32(v)+12)
if aL!= -1{aK=aL
goto aE
}
goto aH
as: *_i32(a,uint32(c)+12)=aM&1073741823
c6=int64(*_u32(a,uint32(c)+8))
ci=Fn13312(m,28089768,c6)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto d
h:V=U
goto s
at:c7=int64(*(*uint32)(unsafe.Add(a,_consts[42])))
if uint64(D)<uint64(c7){goto aI
}
aJ:V=0
goto s
aI:cm= *(*int32)(unsafe.Add(a,_consts[40]))
aO=cm+base.I32_wrap_i64(D)<<4
cn=int32(*_u8(a,uint32(aO)+8))
if cn!=0{U=aO
goto h
}
goto aJ
aK:U=aN
goto h
r:aS= *_i32(a,uint32(w)+12)
if aS!= -1{aR=aS
goto au
}
goto aK
av:W=0
Fn13876(m,W,9022890,W)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
g=W
goto c
aw:cs= *_i32(a,uint32(c)+16)
ct= *_i32(a,uint32(cs)+232)
if ct==0{goto d
}
goto ax
ay:aV= *_i32(a,uint32(j))
if 2<=uint32(aV){goto aL
}
aX=j
aM:Fn13321(m,aX,9881)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto az
aL:cA=int32(*_u8(a,uint32(j)+4))
if cA&64==0{goto aN
}
aO:aW=Fn13279(m,j)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
*_i32(a,uint32(c)+24)=aW
aX=aW
goto aM
aN: *_i32(a,uint32(j))=aV-1
goto aO
aB:a1= *_i32(a,uint32(Z)+4)
if a1&128==0{goto w
}
cG=int32(*_u8(a,uint32(k)+12))
if cG&2!=0{goto w
}
cH= *_i32(a,uint32(a0)+16)
if(cH|a1)&32!=0{y=x
z=Y
goto t
}
w:Fn13599(m,c,k)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
*_i32(a,uint32(k)+8)=0
goto aC
ab:cL=Fn11547(m,f+32,d)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto g
ad:cR= *_i32(a,uint32(a6))
*_i32(a,uint32(l+32+(cR-32)&-16)+12)=5
ad=ac+1
goto ae
ag: *_i32(a,uint32(h)+12)=a9| -1073741824
goto ah
ai:ba=Fn11446(m)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
base.MemoryCopy(m,ba,int32(28090144),int32(156))
*_i32(a,uint32(e))=ba
*(*int32)(unsafe.Add(a,_consts[43]))=0
goto aj
ak:cV= *_i32(a,uint32(af))
*_i32(a,uint32(af))=cV+1
goto al
am:cW= *_i32(a,uint32(ag))
*_i32(a,uint32(ag))=cW+1
goto an
ao:cY= *_i32(a,uint32(ah))
*_i32(a,uint32(ah))=cY+1
goto ap
}
func Fn7554(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,bx,by,p,d,c,i,aq,bz,bA,t,bB,Q,R,bC,bD int32
var ar,as,g,S,bE,bF,T,u,bG,at,U,bH,au,av,V,bI int32
var aw,q,bJ,bK,ax,ay,v,W,az,aA,bL,aB,r,aC,aD,bM int32
var aE,aF,bN,bO,bP,aG,w,bQ,bR,bS,bT,bU,bV,bW,l,bX int32
var aH,X,aI,Y,bY,bZ,b0,e,b1,b2,b3,aJ,aK,b4,b5,b6 int32
var b7,aL,aM,b8,b9,aN,x,ca,cb,cc,cd,ce,cf,cg,ch,n int32
var ci,aO,Z,aP,aa,cj,ck,cl,f,cm,cn,co,y,aQ,aR,cp int32
var cq,cr,cs,aS,ct,aT,aU,ab,cu,z,cv,aV,cw,j,cx,cy int32
var cz,cA,cB,cC,cD,aW,aX,cE,cF,cG,cH,aY,cI,cJ,A,cK int32
var cL,aZ,cM,cN,a0,cO,a1,cP,a2,a3,B,cQ,a4,ac,C,cR int32
var a5,cS,ad,a6,cT,h,ae,cU,cV,af,D,cW,ag,a7,cX,a8 int32
var a9,ah,cY,ba,s,cZ,c0,bb,bc,E,ai,bd,be,c1,F,bf int32
var c2,c3,c4,bg,bh,c5,c6,c7,c8,aj,bi,c9,da,bj,ak,G int32
var db,H,dc,dd,bk,de,df,dg,dh,I,bl,al,bm,di,dj,J int32
var bn,am,dk,dl,bo,dm,bp,an,bq,dn,br,bs,do,b int32
var o,ao,K,bt,L,dp,bu,N,dq,dr,ap,O,bv,P,ds,bw int64
_,_,_,_,_,_,_,_,_=bR,bV,cb,cf,cy,cC,cL,c3,c5
k=0
o=0
bx=m.G0
by=m.G4
if bx-by<65536{goto x
}
p=m.G0
d=p+ -64
m.G0=d
c=l1
i=l4
l:aq= *_i32(a,uint32(c))
if aq!=5{goto y
}
dn= *_i32(a,uint32(c)+12)
br= *_i32(a,uint32(dn)+32)
bs=0
if i==bs{c=br
i=bs
goto l
}
do= *_i32(a,uint32(c)+4)
c=br
i=base.B2i32(0<do)
goto l
x:base.Wasm_trap_unreachable()
for{}
b:m.G0=d- -64
return b
h:b=1
goto b
z:b=1
goto b
m:goto z
y:switch aq{case 0:goto A
case 1,2:goto B
case 3:default:goto h
case 6:goto C
}
al= *_i32(a,uint32(c)+12)
bm= *_i32(a,uint32(al)+20)
if bm==0{b=k
goto b
}
di= *_i32(a,uint32(al)+8)
dj= *_i32(a,uint32(al)+16)
J=dj
bn=bm
am=k
D:dk=int32(*_u8(a,uint32(J+8)))
if dk!=0{goto E
}
an=am
F:bq=bn-1
if bq!=0{J=32-di<<2&16+J
bn=bq
am=an
goto D
}
b=an
goto b
B:aj= *_i32(a,uint32(c)+12)
bi= *_i32(a,uint32(aj)+20)
if bi==0{goto h
}
c9= *_i32(a,uint32(aj)+8)
da= *_i32(a,uint32(aj)+16)
bj=bi
ak=i
G=da
G:db=int32(*_u8(a,uint32(G+8)))
if db==0{I=ak
goto i
}
H= *_i32(a,uint32(G))
if ak==0{goto H
}
bk=1
de= *_i32(a,uint32(H)+4)
df=Fn7554(m,l0,H,l2,l3,base.B2i32(0<de))
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if df!=0{I=bk
goto i
}
dh= *_i32(a,uint32(H)+4)
if 0<dh{b=k
goto b
}
I=bk
i:bl=bj-1
if bl!=0{bj=bl
ak=I
G=G+(32-c9<<2&16)
goto G
}
goto h
C:A=Fn7552(m,l2,8406301,p+-16)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if A!=0{goto I
}
c7= *_i32(a,uint32(c)+4)
if c7==0{goto J
}
if i==0{b=k
goto b
}
Fn13870(m,1,8393792,0)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
b=k
goto b
A:bz= *_i32(a,uint32(c)+12)
bA= *_i32(a,uint32(bz)+8)
t=Fn7552(m,l2,bA,p+-16)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if t!=0{goto K
}
if i==0{goto L
}
aU= *_i32(a,uint32(c)+4)
ab= *_i32(a,uint32(c)+12)
cu=int32(*_u8(a,uint32(ab)+4))
if cu==0{goto n
}
z=1
if aU<=0{goto n
}
cv= *_i32(a,uint32(l0)+32)
aV=0
cw= *_i32(a,uint32(ab)+8)
j=Fn15378(m,cv,aV,cw,aV)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy=Fn15399(m,l0,j)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA=Fn7534(m,j,8991167)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC=Fn15420(m,j,cA,8796988,8879606)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if l3!=2{b=z
goto b
}
aW= *_i32(a,uint32(c)+12)
aX= *_i32(a,uint32(aW)+12)
if aX==0{b=z
goto b
}
cE= *_i32(a,uint32(aW)+48)
if cE!=1{b=z
goto b
}
cF=Fn7534(m,j,aX)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if j==0{goto o
}
cH= *_i32(a,uint32(j)+4)
aY=1
if uint32(aY)<uint32(cH-aY){goto o
}
*_i32(a,uint32(j)+36)=cF
o:b=z
goto b
p:b=0
goto b
a:return 0
K:Q= *_i32(a,uint32(c)+12)
R=int32(*_u8(a,uint32(t)+8))
if R!=1{goto j
}
bC=int32(*_u8(a,uint32(Q)+4))
if bC!=0{goto j
}
if i!=0{goto j
}
bD= *_i32(a,uint32(c)+4)
if 0<bD{goto p
}
j:ar= *_i32(a,uint32(Q)+28)
if R!=7{goto e
}
as= *_i32(a,uint32(c)+8)
if base.B2i32(as== -1)|base.B2i32(1<as)==0{goto e
}
g= *_i32(a,uint32(t))
S= *_i32(a,uint32(g)+24)
if S==0{goto M
}
T= *_i32(a,uint32(g)+8)
if T&4!=0{goto N
}
V= *_i32(a,uint32(g)+20)
if V==0{goto O
}
bI= *_i32(a,uint32(g)+16)
aw=V<<5
q=bI+24
L=o
P:bJ=int32(*_u8(a,uint32(q-16)))
if bJ!=0{goto Q
}
bu=L
R:ax=32
ay=aw-ax
if ay!=0{aw=ay
q=q+ax
L=bu
goto P
}
v=V
W=T
q:if v==0{goto m
}
az=v
aA=32-W<<2&16
S:bL= *_i32(a,uint32(g)+16)
aB=az
r=bL
T:aC=int32(*_u8(a,uint32(r+8)))
switch aC{case 0:goto c
default:aE=aC
aF=r
case 10:goto U
}
V:if aE&255!=1{goto r
}
bN= *_i32(a,uint32(c)+12)
bO=int32(*_u8(a,uint32(bN)+4))
if bO==0{goto r
}
bP= *_i32(a,uint32(l0)+32)
aG=0
w=Fn15378(m,bP,aG,9205761,aG)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR=Fn15399(m,l0,w)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT=Fn7534(m,w,8991167)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=Fn15420(m,w,bT,8796988,8879606)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
e=w
f:b1= *_i32(a,uint32(c)+12)
b2= *_i32(a,uint32(b1)+8)
Fn15424(m,e,b2)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if l3!=2{goto c
}
aJ= *_i32(a,uint32(c)+12)
aK= *_i32(a,uint32(aJ)+12)
if aK==0{goto c
}
b4= *_i32(a,uint32(aJ)+48)
if b4!=1{goto c
}
b5=Fn7534(m,e,aK)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if e==0{goto c
}
b7= *_i32(a,uint32(e)+4)
aL=1
if uint32(aL)<uint32(b7-aL){goto c
}
*_i32(a,uint32(e)+36)=b5
c:aM=aB-1
if aM!=0{aB=aM
r=aA+r
goto T
}
b=1
goto b
e:if R!=1{goto s
}
b8=int32(*_u8(a,uint32(Q)+4))
if b8!=0{goto W
}
ch= *_i32(a,uint32(c)+4)
if ch!=0{goto s
}
b=1
goto b
M:bE= *_i32(a,uint32(g)+8)
bF= *_i32(a,uint32(g)+20)
v=bF
W=bE
goto q
N:u= *_i32(a,uint32(g)+20)
if u==S{az=S
aA=16
goto S
}
if u==0{goto X
}
bG= *_i32(a,uint32(g)+16)
at=u<<4
U=bG+8
ao=o
K=o
Y:bH=int32(*_u8(a,uint32(U)))
if bH!=0{goto Z
}
bt=K
aa:au=16
av=at-au
if av!=0{at=av
U=U+au
ao=ao+1
K=bt
goto Y
}
v=u
W=T
goto q
X:b=1
goto b
Z:if ao!=K{goto e
}
bt=K+1
goto aa
O:b=1
goto b
Q:bK= *_i32(a,uint32(q))
if bK!=0{goto e
}
dp= *_i64(a,uint32(q-8))
if dp!=L{goto e
}
bu=L+1
goto R
U:aD= *_i32(a,uint32(r))
bM=int32(*_u8(a,uint32(aD)+16))
aE=bM
aF=aD+8
goto V
r:l=Fn7531(m,ar,aF,l3,l0,1)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
aH= *_i32(a,uint32(l)+12)
if aH==0{e=l
goto f
}
X= *_i32(a,uint32(aH)+40)
if X==0{e=l
goto f
}
aI= *_i32(a,uint32(c)+12)
Y= *_i32(a,uint32(aI)+40)
if Y==0{e=l
goto f
}
bY=Fn37990(m,Y,X)
a=m.M
if bY==0{e=l
goto f
}
bZ= *_i32(a,uint32(aI)+8)
*_i32(a,uint32(d)+24)=X
*_i32(a,uint32(d)+20)=Y
*_i32(a,uint32(d)+16)=bZ
Fn13870(m,1,9532442,p+-48)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
e=l
goto f
d:cm= *_i32(a,uint32(c)+12)
cn= *_i32(a,uint32(cm)+8)
Fn15424(m,f,cn)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
y=1
if l3!=2{b=y
goto b
}
aQ= *_i32(a,uint32(c)+12)
aR= *_i32(a,uint32(aQ)+12)
if aR==0{b=y
goto b
}
cp= *_i32(a,uint32(aQ)+48)
if cp!=1{b=y
goto b
}
cq=Fn7534(m,f,aR)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if f==0{goto t
}
cs= *_i32(a,uint32(f)+4)
aS=1
if uint32(aS)<uint32(cs-aS){goto t
}
*_i32(a,uint32(f)+36)=cq
t:b=y
goto b
s:n=Fn7531(m,ar,t,l3,l0,1)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
aO= *_i32(a,uint32(n)+12)
if aO==0{f=n
goto d
}
Z= *_i32(a,uint32(aO)+40)
if Z==0{f=n
goto d
}
aP= *_i32(a,uint32(c)+12)
aa= *_i32(a,uint32(aP)+40)
if aa==0{f=n
goto d
}
cj=Fn37990(m,aa,Z)
a=m.M
if cj==0{f=n
goto d
}
ck= *_i32(a,uint32(aP)+8)
*_i32(a,uint32(d)+40)=Z
*_i32(a,uint32(d)+36)=aa
*_i32(a,uint32(d)+32)=ck
Fn13870(m,1,9532442,p+-32)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
f=n
goto d
W:b9= *_i32(a,uint32(l0)+32)
aN=0
x=Fn15378(m,b9,aN,9205761,aN)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb=Fn15399(m,l0,x)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd=Fn7534(m,x,8991167)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf=Fn15420(m,x,cd,8796988,8879606)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
f=x
goto d
L:ct= *_i32(a,uint32(c)+4)
if ct!=0{goto ab
}
aT=2
ac:b=aT
goto b
ab:aT=0
goto ac
n:if aU==0{goto ad
}
cI= *_i32(a,uint32(ab)+8)
*_i32(a,uint32(d))=cI
Fn13870(m,1,8393843,d)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto p
ad:b=2
goto b
I:cL=27997584
N=147
aZ=0
cM=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if cM&4!=0{goto ae
}
a1= *(*int32)(unsafe.Add(a,_consts[45]))
cP= *(*int32)(unsafe.Add(a,_consts[46]))
a2= *_i32(a,uint32(a1+(cP|base.I32_wrap_i64(N))<<2))
if a2== -1{ac=aZ
goto k
}
a3=a2
af:B=a3+a1
dr= *_i64(a,uint32(B)+16)
if dr!=N{goto u
}
cQ= *_i32(a,uint32(B)+24)
if cQ!=0{goto u
}
C=B
v:if C!=0{goto ag
}
a5=0
Fn13870(m,1,8857045,a5)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
ad=a5
ah:a6= *_i32(a,uint32(c)+8)
if base.B2i32(a6!= -1)&base.B2i32(a6<2)!=0{goto g
}
cT=int32(*_u8(a,uint32(A)+8))
if cT!=7{goto g
}
h= *_i32(a,uint32(A))
ae= *_i32(a,uint32(h)+24)
if ae==0{goto ai
}
af= *_i32(a,uint32(h)+8)
if af&4!=0{goto aj
}
ah= *_i32(a,uint32(h)+20)
if ah==0{goto ak
}
cY= *_i32(a,uint32(h)+16)
ba=ah<<5
s=cY+24
P=o
al:cZ=int32(*_u8(a,uint32(s-16)))
if cZ!=0{goto am
}
bw=P
an:bb=32
bc=ba-bb
if bc!=0{ba=bc
s=s+bb
P=bw
goto al
}
E=ah
ai=af
w:if E==0{goto m
}
bd=E
be=32-ai<<2&16
ao:c1= *_i32(a,uint32(h)+16)
F=c1
bf=bd
ap:c2=int32(*_u8(a,uint32(F+8)))
if c2!=0{goto aq
}
ar:bg=bf-1
if bg!=0{F=be+F
bf=bg
goto ap
}
b=1
goto b
k:C=ac
goto v
ae:dq=int64(*(*uint32)(unsafe.Add(a,_consts[47])))
if uint64(N)<uint64(dq){goto as
}
at:C=0
goto v
as:cN= *(*int32)(unsafe.Add(a,_consts[45]))
a0=cN+base.I32_wrap_i64(N)<<4
cO=int32(*_u8(a,uint32(a0)+8))
if cO!=0{ac=a0
goto k
}
goto at
au:ac=aZ
goto k
u:a4= *_i32(a,uint32(B)+12)
if a4!= -1{a3=a4
goto af
}
goto au
ag:cR= *_i32(a,uint32(C))
ad=cR
goto ah
g:bh=1
c5=Fn7531(m,ad,A,l3,l0,bh)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
b=bh
goto b
ai:cU= *_i32(a,uint32(h)+8)
cV= *_i32(a,uint32(h)+20)
E=cV
ai=cU
goto w
aj:D= *_i32(a,uint32(h)+20)
if D==ae{bd=ae
be=16
goto ao
}
if D==0{goto av
}
cW= *_i32(a,uint32(h)+16)
ag=cW+8
a7=D<<4
ap=o
O=o
aw:cX=int32(*_u8(a,uint32(ag)))
if cX!=0{goto ax
}
bv=O
ay:a8=16
a9=a7-a8
if a9!=0{ag=ag+a8
a7=a9
ap=ap+1
O=bv
goto aw
}
E=D
ai=af
goto w
av:b=1
goto b
ax:if ap!=O{goto g
}
bv=O+1
goto ay
ak:b=1
goto b
am:c0= *_i32(a,uint32(s))
if c0!=0{goto g
}
ds= *_i64(a,uint32(s-8))
if ds!=P{goto g
}
bw=P+1
goto an
aq:c3=Fn7531(m,ad,F,l3,l0,1)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
goto ar
J:b=2
goto b
H:dc=Fn7554(m,l0,H,l2,l3,0)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if dc!=0{I=1
goto i
}
b=k
goto b
E:dl= *_i32(a,uint32(J))
bo=Fn7554(m,l0,dl,l2,l3,0)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if bo==1{goto h
}
if bo!=0{goto az
}
bp=am
aA:an=bp
goto F
az:bp=1
goto aA
}
func Fn8808(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,b4,c,aR,aS,b5,S,b6,aT,aU,b7,aV,T,b8,b9,aW int32
var aX,aY,aZ,a0,ca,U,V,W,X,cb,Y,a1,a2,cc,cd,ce int32
var cf,ar,F,d,u,e,v,t,g,s,j,C,cg,y,b,ch int32
var ci,cj,ck,cl,a3,cm,a4,cn,co,cp,a5,a6,cq,cr,Z,cs int32
var ct,cu,cv,a7,cw,cx,cy,cz,cA,cB,aa,as,cC,cD,cE,cF int32
var z,cG,a8,a9,cH,cI,cJ,D,at,cK,cL,ba,cM,cN,bb,G int32
var cO,cP,cQ,cR,A,cS,cT,bc,bd,cU,cV,cW,B,cX,be,cY int32
var cZ,bf,E,f,bg,au,bh,av,H,I,aw,c0,c1,bi,bj,bk int32
var ab,ac,c2,c3,c4,bl,ax,bm,ay,J,K,az,c5,c6,bn,bo int32
var bp,ad,ae,c7,c8,c9,da,aA,db,dc,L,dd,bq,aB,br,de int32
var df,bs,bt,bu,aC,dg,dh,di,dj,dk,dl,aD,af,aE,bv,aF int32
var N,O,aG,dm,dn,bw,bx,by,ag,ah,do,dp,dq,bz,aH,bA int32
var aI,P,Q,aJ,dr,ds,bB,bC,bD,ai,aj,dt,du,dv,bE,dw int32
var aK,dx,dy,R,dz,bF,aL,bG,dA,dB,bH,bI,bJ,aM,dC,dD int32
var dE,dF,dG,ak,al,bK,am,dH,dI,bL,dJ,bM,dK,dL,dM,w int32
var bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,an,ao,ap int32
var b0,k,h,l,i,n,o,p,q,r,b1,dN,aN,aO,dO,dP int32
var aP,b2,aq,b3,dQ,dR,dS,dT,dU,dV,dW,dX,dY int32
var aQ int64
_,_=dR,dW
x=0
b4=m.G0
c=b4-32
m.G0=c
aQ=0
*_i64(a,uint32(c)+24)=aQ
*_i64(a,uint32(c)+16)=aQ
*_i64(a,uint32(c)+8)=aQ
aR= *_i32(a,uint32(l0)+28)
if uint32(aR-3)<=4294967293{goto K
}
S=l0+48
b6=int32(*_u8(a,uint32(l0)+56))
if b6!=6{goto L
}
aV= *_i32(a,uint32(S))
if aV!=0{T=aV
goto q
}
aW=0
M:if aR==1{Y=8
goto e
}
aX=int32(*_u8(a,uint32(l0)+72))
if aX==3{Y=9
goto e
}
aY=2
if aX==aY{goto N
}
aZ=l0- -64
a0=Fn11523(m,aZ,2)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if a0!=2{goto O
}
U=9
V=aY
W=aZ
X=2
j:Fn11503(m,U,V,0,X,W)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
f:m.G0=c+32
return
e:a1=0
a2=Fn11241(m,aW+20,9137603,Y,a1,a1)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(c)+4)=a2
if a2==0{goto P
}
Fn11185(m)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce=Fn13254(m)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ce
ar=0
F=ar
d=ar
u=ar
e=x
v=x
t=x
g=x
s=x
j=x
Q:C=0
cg=m.G0
y=cg-8208
m.G0=y
base.MemoryFill(m,y,C,int32(8193))
b=c+4
ch= *_i32(a,uint32(b)+4)
if ch==C{goto R
}
a4=C
S:cn= *_i32(a,uint32(b))
co=Fn11213(m,cn)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if co!=0{E=C
goto d
}
a5=5
a6=1
cq= *_i32(a,uint32(b)+4)
if cq!=0{goto T
}
Z=a4
U:switch Z-9{case 0,1,4:goto r
default:G=Z
case 23:E=a5
goto d
case 25,30:as=Z
goto s
case 38:goto t
case 51:f=a6
goto c
case 52:goto u
case 53:goto v
}
V:if base.B2i32(uint32(G-48)<10)|base.B2i32(uint32(G|32-97)<26)==0{goto W
}
*_i32(a,uint32(b)+20)=1
*_u8(a,uint32(y))=uint8(G)
cO= *_i32(a,uint32(b))
cP=Fn11213(m,cO)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if cP!=0{B=G
goto g
}
X:cR= *_i32(a,uint32(b))
A=Fn11218(m,cR)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if A==0{goto Y
}
if base.B2i32(uint32(A-48)<10)|base.B2i32(uint32(A|32-97)<26)==0{goto Z
}
aa:bc= *_i32(a,uint32(b)+20)
*_u8(a,uint32(y+bc))=uint8(A)
bd=bc+1
*_i32(a,uint32(b)+20)=bd
if bd==8192{B=A
goto g
}
cU= *_i32(a,uint32(b))
cV=Fn11213(m,cU)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if cV==0{goto X
}
B=A
g:if B==45{goto w
}
if 4294967269<uint32(B|32-123){goto w
}
*_i32(a,uint32(b)+8)=B
*_i32(a,uint32(b)+4)=1
w:cX= *_i32(a,uint32(b)+20)
be=Fn11462(m,cX+1)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
*_i32(a,uint32(b)+16)=be
cZ= *_i32(a,uint32(b)+20)
bf=cZ+1
if bf!=0{goto ab
}
ac:f=6
c:m.G0=y+8208
switch f{case 0:aN=d
aO=e
goto ad
default:case 6:goto ae
}
if F!=4{goto k
}
if f!=7{goto k
}
if v==0{goto k
}
if u!=0{goto af
}
aM=0
if t==aM{bV=aM
goto x
}
if e!=0{goto ag
}
ah:dD= *_i32(a,uint32(c)+20)
dE= *_i32(a,uint32(c)+24)
dF=Fn11472(m,dD,dE)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
bR=aM
bS=dF
bT=1
ai:bU=1
k=bU
h=d
l=bR
i=bS
n=0
o=bT
p=bU
q=s
r=j
b:b1= *_i32(a,uint32(c)+20)
if b1!=0{goto aj
}
ak: *_i32(a,uint32(c)+20)=0
if k!=0{F=f
d=h
u=l
e=i
v=n
t=o
g=p
s=q
j=r
goto Q
}
aN=h
aO=i
ad:if aO!=0{goto al
}
am:if aN!=0{goto an
}
ao:aP= *_i32(a,uint32(c)+4)
b2= *_i32(a,uint32(aP)+116)
if b2==0{goto y
}
aq= *_i32(a,uint32(b2)+20)
if aq==0{goto y
}
b3= *_i32(a,uint32(aq)+24)
dQ= *_i32(a,uint32(b3))
*_i32(a,uint32(b3))=dQ+1
dR=Fn11207(m,aP,3)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
Fn11186(m,aq)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
dU= *_i32(a,uint32(aq)+24)
Fn13499(m,dU)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
goto f
O:Y=base.B2i32(a0!=0)|8
goto e
N:Y=8
goto e
K:aS=1
Fn11502(m,aS,2)
a=m.M
b5=m.ExcPending
if b5==0{U=aS
V=x
W=x
X=0
goto j
}
a:return
q:b8= *_i32(a,uint32(T)+16)
b9=Fn37997(m,T+20)
a=m.M
if b8==b9{aW=T
goto M
}
U=9
V=1
W=S
X=16
goto j
L:aT=1
aU=Fn11520(m,S,aT)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if aU!=0{T=aU
goto q
}
U=9
V=aT
W=S
X=16
goto j
P: *_i32(a,uint32(l1)+8)=2
goto f
d:f=E
goto c
R:ci= *_i32(a,uint32(b))
cj=Fn11213(m,ci)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if cj!=0{E=C
goto d
}
cl= *_i32(a,uint32(b))
a3=Fn11218(m,cl)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if a3==0{E=C
goto d
}
a4=a3
goto S
T: *_i32(a,uint32(b)+4)=0
cr= *_i32(a,uint32(b)+8)
Z=cr
goto U
l:E=0
goto d
t:f=3
goto c
u:f=4
goto c
v:f=2
goto c
s: *_i32(a,uint32(b)+20)=0
cC= *_i32(a,uint32(b))
cD=Fn11213(m,cC)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD!=0{goto ap
}
aq:cF= *_i32(a,uint32(b))
z=Fn11218(m,cF)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if z==0{goto z
}
if as==z{D=z
goto h
}
if z&-3==60{D=z
goto h
}
a8= *_i32(a,uint32(b)+20)
*_u8(a,uint32(y+a8))=uint8(z)
a9=a8+1
*_i32(a,uint32(b)+20)=a9
if a9==8192{D=z
goto h
}
cH= *_i32(a,uint32(b))
cI=Fn11213(m,cH)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if cI==0{goto aq
}
D=z
h:if D&-3!=60{goto z
}
*_i32(a,uint32(b)+8)=D
*_i32(a,uint32(b)+4)=1
z:at=7
cK= *_i32(a,uint32(b)+24)
if cK==0{f=at
goto c
}
cL= *_i32(a,uint32(b)+20)
ba=Fn11462(m,cL+1)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
*_i32(a,uint32(b)+16)=ba
cN= *_i32(a,uint32(b)+20)
bb=cN+1
if bb==0{f=at
goto c
}
base.MemoryCopy(m,ba,y,bb)
f=at
goto c
r:cs= *_i32(a,uint32(b))
ct=Fn11213(m,cs)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if ct!=0{goto l
}
cv= *_i32(a,uint32(b))
a7=Fn11218(m,cv)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if a7==0{goto l
}
cx= *_i32(a,uint32(b))
cy=Fn11213(m,cx)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy!=0{goto l
}
cA= *_i32(a,uint32(b)+4)
if cA!=0{goto ar
}
aa=a7
as:switch aa-9{case 0,1,4:goto r
default:G=aa
goto V
case 23:E=a5
goto d
case 25,30:as=aa
goto s
case 38:goto t
case 51:f=a6
goto c
case 52:goto u
case 53:goto v
}
ar: *_i32(a,uint32(b)+4)=0
cB= *_i32(a,uint32(b)+8)
aa=cB
goto as
ap:D=as
goto h
W:f=8
goto c
Y:B=0
goto g
Z:cT=Fn37982(m,9362419,A,5)
a=m.M
if cT==0{B=A
goto g
}
goto aa
ab:base.MemoryCopy(m,be,y,bf)
goto ac
i:b0=1
k=b0
h=an
l=ao
i=e
n=ap
o=t
p=g
q=s
r=b0
goto b
A:an=0
ao=1
ap=bZ
goto i
B:an=bX
ao=1
ap=bY
goto i
x:bW=0
k=1
h=d
l=bV
i=e
n=bW
o=bW
p=g
q=s
r=j
goto b
ae:if F==1{goto at
}
if F!=3{goto C
}
if s==0{goto C
}
bl= *_i32(a,uint32(c)+20)
ax=0
bm=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
if bm==ax{ad=bl
ae=ax
goto m
}
ay=9090333
J=bl
K=bm
au:az=int32(*_u8(a,uint32(J)))
if az==0{goto av
}
if K==az{goto D
}
c5=Fn37838(m,K)
a=m.M
c6=Fn37838(m,az)
a=m.M
if c5==c6{goto D
}
ad=J
ae=K
m:c7=Fn37838(m,ae)
a=m.M
c8=int32(*_u8(a,uint32(ad)))
c9=Fn37838(m,c8)
a=m.M
k=base.B2i32(c7-c9!=0)
h=d
l=u
i=e
n=v
o=t
p=g
q=1
r=j
goto b
at:bg= *_i32(a,uint32(c)+20)
au=0
bh=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if bh==au{ab=bg
ac=au
goto n
}
av=9141380
H=bg
I=bh
aw:aw=int32(*_u8(a,uint32(H)))
if aw==0{goto ax
}
if I==aw{goto E
}
c0=Fn37838(m,I)
a=m.M
c1=Fn37838(m,aw)
a=m.M
if c0==c1{goto E
}
ab=H
ac=I
n:c2=Fn37838(m,ac)
a=m.M
c3=int32(*_u8(a,uint32(ab)))
c4=Fn37838(m,c3)
a=m.M
*_i32(a,uint32(c)+28)=base.B2i32(c2-c4==0)
k=1
h=d
l=u
i=e
n=v
o=t
p=g
q=s
r=j
goto b
ay:ab=bj
ac=au
goto n
ax:ab=H
ac=I
goto n
E:bi=1
bj=H+bi
bk=int32(*_u8(a,uint32(av)))
if bk!=0{av=av+bi
H=bj
I=bk
goto aw
}
goto ay
C:if F!=4{goto F
}
if v==0{goto F
}
if u!=0{goto az
}
aC=0
if t==aC{bV=aC
goto x
}
if e!=0{goto aA
}
aB:dh= *_i32(a,uint32(c)+20)
di= *_i32(a,uint32(c)+24)
dj=Fn11472(m,dh,di)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
bR=aC
bS=dj
bT=1
goto ai
aC:ad=bo
ae=ax
goto m
av:ad=J
ae=K
goto m
D:bn=1
bo=J+bn
bp=int32(*_u8(a,uint32(ay)))
if bp!=0{ay=ay+bn
J=bo
K=bp
goto au
}
goto aC
F:dl= *_i32(a,uint32(c)+28)
if dl==0{goto aD
}
aD=1
af= *_i32(a,uint32(c)+20)
aE=0
bv=int32(*(*uint8)(unsafe.Add(a,_consts[50])))
if bv==aE{ag=af
ah=aE
goto o
}
aF=8939414
N=af
O=bv
aE:aG=int32(*_u8(a,uint32(N)))
if aG==0{goto aF
}
if O==aG{goto G
}
dm=Fn37838(m,O)
a=m.M
dn=Fn37838(m,aG)
a=m.M
if dm==dn{goto G
}
ag=N
ah=O
o:do=Fn37838(m,ah)
a=m.M
dp=int32(*_u8(a,uint32(ag)))
dq=Fn37838(m,dp)
a=m.M
if do-dq==0{goto aG
}
aH=0
bA=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if bA==aH{ai=af
aj=aH
goto p
}
aI=8483065
P=af
Q=bA
aH:aJ=int32(*_u8(a,uint32(P)))
if aJ==0{goto aI
}
if Q==aJ{goto H
}
dr=Fn37838(m,Q)
a=m.M
ds=Fn37838(m,aJ)
a=m.M
if dr==ds{goto H
}
ai=P
aj=Q
p:dt=Fn37838(m,aj)
a=m.M
du=int32(*_u8(a,uint32(ai)))
dv=Fn37838(m,du)
a=m.M
if dt-dv!=0{k=aD
h=d
l=u
i=e
n=v
o=t
p=g
q=s
r=j
goto b
}
bE=1
k=aD
h=d
l=0
i=e
n=bE
o=bE
p=g
q=s
r=j
goto b
az:if d!=0{goto aJ
}
aK:aA=0
db= *_i32(a,uint32(c)+20)
dc= *_i32(a,uint32(c)+24)
L=Fn11472(m,db,dc)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if L==0{bZ=aA
goto A
}
bq=int32(*_u8(a,uint32(L)))
if bq==0{bX=L
bY=aA
goto B
}
aB=L
br=bq
aL:de=Fn37982(m,9717421,base.I32_extend8_s(br),13)
a=m.M
if de!=0{goto aM
}
aN:bs=1
bt=aB+bs
bu=int32(*_u8(a,uint32(bt)))
if bu!=0{aB=bt
br=bu
goto aL
}
an=L
ao=bs
ap=aA
goto i
aJ:Fn11415(m,d)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
goto aK
aM:df=95
*_u8(a,uint32(aB))=uint8(df)
goto aN
aA:Fn11415(m,e)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto aB
aD:k=1
h=d
l=u
i=e
n=v
o=t
p=g
q=s
r=j
goto b
aO:ag=bx
ah=aE
goto o
aF:ag=N
ah=O
goto o
G:bw=1
bx=N+bw
by=int32(*_u8(a,uint32(aF)))
if by!=0{aF=aF+bw
N=bx
O=by
goto aE
}
goto aO
aG:bz=1
k=aD
h=d
l=bz
i=e
n=bz
o=0
p=g
q=s
r=j
goto b
aP:ai=bC
aj=aH
goto p
aI:ai=P
aj=Q
goto p
H:bB=1
bC=P+bB
bD=int32(*_u8(a,uint32(aI)))
if bD!=0{aI=aI+bB
P=bC
Q=bD
goto aH
}
goto aP
k:ak=1
switch f-ak{case 0:goto aQ
case 1:goto aR
default:k=ak
h=d
l=u
i=e
n=v
o=t
p=g
q=s
r=j
goto b
}
af:if d!=0{goto aS
}
aT:aK=0
dx= *_i32(a,uint32(c)+20)
dy= *_i32(a,uint32(c)+24)
R=Fn11472(m,dx,dy)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
if R==0{bZ=aK
goto A
}
bF=int32(*_u8(a,uint32(R)))
if bF==0{bX=R
bY=aK
goto B
}
aL=R
bG=bF
aU:dA=Fn37982(m,9717421,base.I32_extend8_s(bG),13)
a=m.M
if dA!=0{goto aV
}
aW:bH=1
bI=aL+bH
bJ=int32(*_u8(a,uint32(bI)))
if bJ!=0{aL=bI
bG=bJ
goto aU
}
an=R
ao=bH
ap=aK
goto i
aS:Fn11415(m,d)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
goto aT
aV:dB=95
*_u8(a,uint32(aL))=uint8(dB)
goto aW
ag:Fn11415(m,e)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
goto ah
I:k=ak
h=d
l=bN
i=e
n=0
o=bO
p=bP
q=1
r=bQ
goto b
aR:if j!=0{goto aX
}
if g==0{goto J
}
aY:Fn11415(m,e)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
J:w=0
*_i32(a,uint32(c)+28)=w
k=ak
h=w
l=w
i=w
n=w
o=w
p=w
q=w
r=w
goto b
aQ:if v==0{bN=u
bO=t
bP=g
bQ=j
goto I
}
al=0
bN=al
bO=al
bP=al
bQ=al
goto I
aX:bK=Fn37997(m,d)
a=m.M
if bK!=0{goto aZ
}
a0:dJ=Fn37997(m,d)
a=m.M
if g!=0{goto a1
}
bM=9844351
a2:Fn11555(m,l1,d,dJ,bM)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
Fn11415(m,d)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
if e!=0{goto aY
}
goto J
aZ:am=d
a3:dH=int32(*_u8(a,uint32(am)))
dI=int32(*_u8(a,uint32(dH)+uint32(_consts[52])))
*_u8(a,uint32(am))=uint8(dI)
bL=am+1
if uint32(bL)<uint32(d+bK){am=bL
goto a3
}
goto a0
a1:bM=e
goto a2
aj:Fn11415(m,b1)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
goto ak
al:Fn11415(m,aO)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto am
an:Fn11415(m,aN)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
goto ao
y:dW=Fn11207(m,aP,3)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
Fn11186(m,0)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
goto f
goto f
}
func Fn9337(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var Z,I,bi,aj,bj,aD,bk,bl,R,ak,aa,aE,S,c,ab,J int32
var C,aF,aG,al,aH,bm,am,aI,bn,an,aJ,bo,ao,aK,aL,w int32
var u,f,b,t,v,ac,T,K,aM,aN,bp,aO,ap,aP,bq,L int32
var aq,br,ar,aQ,ad,as,bs,U,V,W,y,z,bt,at,bu,aR int32
var aS,bv,bw,aT,aU,bx,by,bz,aV,aW,aX,aY,aZ,a0,bA,N int32
var au,d,g,av,x,ae,bB,bC,bD,bE,bF,bG,a1,a2,bH,bI int32
var bJ,X,aw,bK,bL,bM,a3,p,q,a4,bN,h,O,e,i,j int32
var H,P,bO,bP,bQ,bR,a5,af,a6,bS,bT,a7,a8,a9,ax,ba int32
var k,l,n,o,bb,bc,bd,A,ay,be,bU,bf,az,D,E,B int32
var F,G,bg,ag,ah,aA,ai,aB,aC,bV,Q,Y,bh,r,s,bW int32
var bX,bY,bZ int32
Z=0
I=Fn11472(m,l0,l1)
a=m.M
bi=m.ExcPending
if bi!=0{goto d
}
if l2!=0{goto t
}
R=Z
ak=Z
aa=0
u:if l1==0{goto v
}
aE=1
S=0
c=l0
ab=aa
J=aa
C=Z
aF=Z
l:aG=S+I
al=int32(*_u8(a,uint32(aG)))
switch al-60{case 0:goto w
case 1:goto x
case 2:goto y
default:}
if al==0{Q=c
Y=C
goto g
}
x: *_u8(a,uint32(c))=uint8(al)
Q=c+1
Y=C
g:bh=S+1
if uint32(bh)<uint32(l1){S=bh
c=Q
C=Y
goto l
}
r=Q
s=J
c:if uint32(r)<uint32(l0+l1){goto z
}
A:Fn11415(m,I)
a=m.M
bX=m.ExcPending
if bX!=0{goto d
}
if s!=0{goto B
}
C:if ak!=0{goto D
}
m:return r-l0
d:return 0
t:aj=Fn13711(m,l2,l3)
a=m.M
bj=m.ExcPending
if bj!=0{goto d
}
if aj!=0{goto E
}
aD=l2
F:bk=Fn11452(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto d
}
R=aD
ak=aj
aa=bk
goto u
E:aD=aj
goto F
v:r=l0
s=aa
goto c
y:if C!=0{goto G
}
bV=62
*_u8(a,uint32(c))=uint8(bV)
Q=c+1
Y=0
goto g
w:if l4!=0{goto H
}
aH=int32(*_u8(a,uint32(aG+1)))
if base.B2i32(aH!=32)&base.B2i32(uint32((aH-14)&255)<251)==0{bm=60
*_u8(a,uint32(c))=uint8(bm)
Q=c+1
Y=C
goto g
}
H:if R!=0{goto I
}
ao=J
aK=ab
J:aL=S+1
if uint32(l1)<=uint32(aL){r=c
s=ao
goto c
}
w=60
u=aL
f=0
b=ao
t=aK
v=C
ac=aF
j:T=u+I
K=int32(*_u8(a,uint32(T)))
if K!=33{goto K
}
bA=int32(*_u8(a,uint32(T-1)))
if bA!=60{A=f
goto e
}
if uint32(l1)<=uint32(u+1){r=c
s=b
goto c
}
N=u-1
au=u
d=f
g=v
L:av=N+1
x=N+I
ae=int32(*_u8(a,uint32(x+2)))
switch ae-34{case 0,5:goto M
case 1,2,3,4,6,7,8,9,10,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,29,30,31,32,33,34:p=d
q=g
goto b
case 11:goto N
case 28:goto O
case 35:goto P
default:}
if ae!=101{p=d
q=g
goto b
}
P:if uint32(av)<6{p=d
q=g
goto b
}
bB=int32(*_u8(a,uint32(x+1)))
if bB|32!=112{p=d
q=g
goto b
}
bC=int32(*_u8(a,uint32(x)))
if bC|32!=121{p=d
q=g
goto b
}
bD=int32(*_u8(a,uint32(x-1)))
if bD|32!=116{p=d
q=g
goto b
}
bE=int32(*_u8(a,uint32(x-2)))
if bE|32!=99{p=d
q=g
goto b
}
bF=int32(*_u8(a,uint32(x-3)))
if bF|32!=111{p=d
q=g
goto b
}
bG=int32(*_u8(a,uint32(x-4)))
if bG|32!=100{p=d
q=g
goto b
}
a1=N+3
if uint32(a1)<uint32(l1){w=33
u=a1
f=d
v=g
goto j
}
r=c
s=b
goto c
I:am=ab-J
if 1023<=am{goto Q
}
an=ab
aJ=J
R:bo=60
*_u8(a,uint32(an))=uint8(bo)
ao=aJ
aK=an+1
goto J
Q:aI=Fn11463(m,J,am+1024)
a=m.M
bn=m.ExcPending
if bn!=0{goto d
}
an=aI+am
aJ=aI
goto R
S:if uint32(ag)<uint32(l1){S=ag
c=ah
ab=aA
J=ai
C=aB
aF=aC
goto l
}
r=ah
s=ai
goto c
k:goto S
f:bg=u+1
if uint32(bg)<uint32(l1){w=D
u=bg
f=E
b=B
t=F
v=G
goto j
}
r=c
s=B
goto c
e:if R==0{D=w
E=A
B=b
F=t
G=v
goto f
}
ay=t-b
if 1023<=ay{goto T
}
bf=b
az=t
U: *_u8(a,uint32(az))=uint8(K)
D=w
E=A
B=bf
F=az+1
G=v
goto f
n:ag=bc
ah=c
aA=b
ai=b
aB=bd
aC=ac
goto k
V:if u<=0{A=f
goto e
}
bN=int32(*_u8(a,uint32(T-1)))
if bN!=60{A=f
goto e
}
if uint32(l1)<=uint32(u+1){r=c
s=b
goto c
}
h=w
O=u
e=f
i=v
j=0
W:H=O+I
P=int32(*_u8(a,uint32(H+1)))
switch P-34{case 0,5:goto X
case 1,2,3,4,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,29,30,31,32,33,34,35,36,37,38,39,40,41:k=h
l=e
n=i
o=j
goto a
case 6:goto Y
case 7:goto Z
case 28:goto aa
case 42:goto ab
default:}
if P!=108{k=h
l=e
n=i
o=j
goto a
}
ab:if uint32(O)<4{k=h
l=e
n=i
o=j
goto a
}
bO=int32(*_u8(a,uint32(H)))
if bO|32!=109{k=h
l=e
n=i
o=j
goto a
}
bP=int32(*_u8(a,uint32(H-1)))
if bP|32!=120{k=h
l=e
n=i
o=j
goto a
}
bQ=int32(*_u8(a,uint32(H-2)))
if bQ!=63{k=h
l=e
n=i
o=j
goto a
}
bR=int32(*_u8(a,uint32(H-3)))
if bR!=60{k=h
l=e
n=i
o=j
goto a
}
a5=O+2
if uint32(a5)<uint32(l1){w=h
u=a5
f=e
v=i
ac=1
goto j
}
r=c
s=b
goto c
ac:if f!=K{goto ad
}
a4=0
ae:A=a4
goto e
K:switch K-34{case 0,5:goto af
case 1,2,3,4,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,27:A=f
goto e
case 26:goto ag
case 28:goto ah
case 29:goto V
default:}
if K!=0{A=f
goto e
}
D=w
E=f
B=b
F=t
G=v
goto f
af:if f!=0{goto ac
}
A=K
goto e
ah:if v!=0{goto ai
}
if f!=0{goto aj
}
if ac==0{goto o
}
bp=int32(*_u8(a,uint32(T-1)))
if bp!=45{goto o
}
aO=0
D=62
E=aO
B=b
F=t
G=aO
goto f
ag:if f!=0{D=w
E=f
B=b
F=t
G=v
goto f
}
if l4==0{goto ak
}
al:D=w
E=0
B=b
F=t
G=v+1
goto f
ak:aM=0
aN=int32(*_u8(a,uint32(T)+1))
if base.B2i32(aN!=32)&base.B2i32(uint32((aN-14)&255)<251)==aM{A=aM
goto e
}
goto al
ai:D=w
E=f
B=b
F=t
G=v-1
goto f
aj:D=w
E=f
B=b
F=t
G=0
goto f
o:if R==0{goto am
}
ap=t-b
if ap<1023{goto an
}
aP=Fn11463(m,b,ap+1024)
a=m.M
bq=m.ExcPending
if bq!=0{goto d
}
L=aP
aq=aP+ap
ao:br=62
*_u16(a,uint32(aq))=uint16(br)
ar=0
aQ=aq-L
ad=aQ+1
if ad==ar{aV=ar
goto p
}
as=Fn11462(m,aQ+2)
a=m.M
bs=m.ExcPending
if bs!=0{goto d
}
U=ar
V=L
W=as
h:y=V+1
z=W
ap:bt=int32(*_u8(a,uint32(y-1)))
at=int32(*_u8(a,uint32(bt)+uint32(_consts[52])))
if at!=60{goto aq
}
bu=60
*_u8(a,uint32(z))=uint8(bu)
aR=1
y=y+aR
z=z+aR
goto ap
q:a0=0
ag=u+1
ah=aX
aA=aY
ai=aZ
aB=a0
aC=a0
goto k
am:aX=c
aY=t
aZ=b
goto q
an:L=b
aq=t
goto ao
p:if aV!=0{goto ar
}
aW=c
as:aX=aW
aY=L
aZ=L
goto q
at:bx=62
*_u16(a,uint32(z))=uint16(bx)
by=Fn38006(m,R,as)
a=m.M
Fn11415(m,as)
a=m.M
bz=m.ExcPending
if bz!=0{goto d
}
aV=by
goto p
r:goto at
au:aU=0
if U==aU{U=aU
V=y
W=z
goto h
}
goto r
s: *_u8(a,uint32(z))=uint8(at)
aT=1
U=aT
V=y
W=z+aT
goto h
av:aS=1
bv=int32(*_u8(a,uint32(y-2)))
if bv==60{U=aS
V=y
W=z
goto h
}
bw=int32(*_u8(a,uint32(y)))
if bw==62{U=aS
V=y
W=z
goto h
}
goto s
aq:switch at-9{case 0,1,2,3,4,23:goto au
default:goto s
case 38:case 53:goto r
}
goto av
ar:if ad!=0{goto aw
}
ax:aW=ad+c
goto as
aw:base.MemoryCopy(m,c,L,ad)
goto ax
ay:r=c
s=b
goto c
b:if av+(aE-l1)!= -1{N=av
au=au+1
d=p
g=q
goto L
}
goto ay
az:if d!=ae{goto aA
}
a3=0
aB:p=a3
q=g
goto b
N:bI=int32(*_u8(a,uint32(x+1)))
if bI!=45{p=d
q=g
goto b
}
bJ=int32(*_u8(a,uint32(x)))
if bJ!=33{p=d
q=g
goto b
}
if uint32(l1)<=uint32(N+3){r=c
s=b
goto c
}
X=au
aC:aw=I+X
bK=int32(*_u8(a,uint32(aw+2)))
if bK!=62{goto i
}
if d!=0{goto i
}
bL=int32(*_u8(a,uint32(aw+1)))
if bL!=45{goto i
}
bM=int32(*_u8(a,uint32(aw)))
if bM!=45{goto i
}
ag=X+3
ah=c
aA=b
ai=b
aB=g
aC=ac
goto k
M:bH=int32(*_u8(a,uint32(x+1)))
if bH==92{p=d
q=g
goto b
}
if d!=0{goto az
}
p=ae
q=g
goto b
O:if g!=0{goto aD
}
a2=0
if d!=0{p=d
q=a2
goto b
}
bc=N+3
bd=a2
goto n
aD:p=d
q=g-1
goto b
aE:r=c
s=b
goto c
i:if uint32(X+3)<uint32(l1){X=X+1
goto aC
}
goto aE
aA:a3=d
goto aB
ad:a4=f
goto ae
aF:r=c
s=b
goto c
a:bb=O+1
if l1-aE!=bb{h=k
O=bb
e=l
i=n
j=o
goto W
}
goto aF
aG:k=40
l=e
n=i
o=j+1
goto a
X:bT=int32(*_u8(a,uint32(H)))
if bT==92{k=h
l=e
n=i
o=j
goto a
}
a7=92
a8=h&255
if a8==a7{goto aH
}
a9=P
aI:if P!=a8{goto aJ
}
ax=0
aK:if e==0{goto aL
}
if P!=e{goto aM
}
ba=0
aN:k=ax
l=ba
n=i
o=j
goto a
aa:if i!=0{goto aO
}
af=0
if e|j!=0{k=h
l=e
n=af
o=j
goto a
}
a6=0
if h&255==34{goto aP
}
bS=int32(*_u8(a,uint32(H)))
if bS!=63{k=h
l=0
n=af
o=a6
goto a
}
bc=O+2
bd=af
goto n
Z:switch h&255-34{case 0,5:k=h
l=e
n=i
o=j
goto a
default:}
k=41
l=e
n=i
o=j-1
goto a
Y:switch h&255-34{case 0,5:k=h
l=e
n=i
o=j
goto a
default:goto aG
}
aO:k=h
l=e
n=i-1
o=j
goto a
aP:k=34
l=0
n=af
o=a6
goto a
aH:a9=a7
goto aI
aJ:ax=a9
goto aK
aL:k=ax
l=P
n=i
o=j
goto a
aM:ba=e
goto aN
T:be=Fn11463(m,b,ay+1024)
a=m.M
bU=m.ExcPending
if bU!=0{goto d
}
bf=be
az=be+ay
goto U
G:Q=c
Y=C-1
goto g
z:bW=0
*_u8(a,uint32(r))=uint8(bW)
goto A
B:Fn11415(m,s)
a=m.M
bY=m.ExcPending
if bY!=0{goto d
}
goto C
D:Fn11415(m,ak)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto d
}
goto m
goto m
}
func Fn11543(m*base.Module,l0 int32)int32{a:=m.M
var x,bO,bP,bQ,T,o,bR,U,ay,p,az,V,aA,aB,W,f int32
var bS,g,bT,bU,bV,h,i,aC,bW,bX,aD,bY,bZ,y,aE,b0 int32
var j,aF,b1,X,b2,d,k,b3,aG,b4,aH,aI,b5,b6,z,Y int32
var b7,aJ,Z,aK,A,B,aL,b8,b9,aM,aa,aN,ab,C,ca,q int32
var cb,cc,aO,aP,cd,ce,aQ,aR,cf,ac,cg,ch,ad,ci,ae,cj int32
var ck,D,af,aS,aT,E,r,aU,ag,aV,aW,ah,l,cl,aX,cm int32
var cn,aY,s,aZ,F,G,ai,a0,co,t,a1,a2,cp,a3,cq,a4 int32
var H,a5,a6,a7,aj,ak,cr,al,cs,a8,ct,cu,cv,cw,I,a9 int32
var cx,ba,cy,bb,J,cz,am,cA,cB,bc,cC,cD,cE,bd,be,cF int32
var cG,cH,cI,c,b,cJ,bf,cK,an,cL,bg,cM,cN,bh,cO,bi int32
var cP,bj,ao,bk,bl,cQ,cR,cS,ap,K,L,bm,cT,u,bn,cU int32
var bo,cV,bp,n,bq,cW,cX,cY,cZ,br,N,bs,c0,c1,bt,c2 int32
var bu,c3,bv,bw,O,c4,bx,aq,P,c5,by,c6,c7,c8,e,ar int32
var c9,bz,as,bA,Q,R,bB,da,db,bC,at,bD,au,S,dc,bE int32
var dd,de,df,bF,bG,dg,dh,di,dj,dk,dl,bH,dm,dn,do,bI int32
var dp,dq,dr,av,bJ,bK,v,ds int32
var bL,bM,dt,du,aw,dv,w,dw,dx,bN,dy,dz,ax,dA int64
_,_,_,_=c7,de,dt,dy
x=0
bO=m.G0
bP=m.G4
if bO-bP<65536{goto H
}
bQ=m.G0
m.G0=bQ-32
T= *_i32(a,uint32(l0)+16)
if T&4096!=0{goto b
}
o= *_i32(a,uint32(l0)+216)
if o==0{h=x
i=T
goto q
}
bR= *(*int32)(unsafe.Add(a,_consts[35]))
U= *_i32(a,uint32(bR+o))
if U!=0{goto I
}
p= *(*int32)(unsafe.Add(a,_consts[53]))
az= *_i32(a,uint32(p)+4)
V= *_i32(a,uint32(p))
if 16<=uint32(az-V){goto J
}
aA=32
aB=az-p
if uint32(aB)<=uint32(aA){goto K
}
W=aB
L:f=Fn11462(m,W)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(f)+8)=p
*(*int32)(unsafe.Add(a,_consts[53]))=f
*_i32(a,uint32(f)+4)=f+W
*_i32(a,uint32(f))=f+32
g=f+16
M:bL=0
*_i64(a,uint32(g)+8)=bL
*_i64(a,uint32(g))=bL
bT= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(g)+8)=bT
bU= *(*int32)(unsafe.Add(a,_consts[35]))
bV= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(bU+bV))=g
h=g
i=T
q:aC= *_i32(a,uint32(l0)+8)
if aC==0{goto r
}
bW=Fn11543(m,aC)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW==0{goto r
}
v= -1
c:ds=m.G0
m.G0=ds+32
return v
H:base.Wasm_trap_unreachable()
for{}
s:v=bK
goto c
b:bK=0
goto s
I:ay= *_i32(a,uint32(U)+8)
if ay&4096==0{h=U
i=ay
goto q
}
goto b
J: *_i32(a,uint32(p))=V+16
g=V
goto M
K:W=aA
goto L
a:return 0
r:if i&16777216==0{goto g
}
if o!=0{goto N
}
y=l0+160
t:aE= *_i32(a,uint32(y)+20)
if aE==0{goto g
}
b0= *_i32(a,uint32(y)+16)
j=b0
aF=aE<<5
O:b1=int32(*_u8(a,uint32(j+8)))
if b1==0{goto d
}
X= *_i32(a,uint32(j))
b2=int32(*_u8(a,uint32(X)+8))
if b2!=11{goto d
}
d= *_i32(a,uint32(j+24))
k= *_i32(a,uint32(X)+24)
if l0!=k{goto P
}
aO=X
aP=k
Q:cd=Fn11542(m,aO,d,aP)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd==0{goto d
}
v= -1
goto c
g:cf= *_i32(a,uint32(l0)+28)
if cf==0{D=x
goto h
}
ac= *_i32(a,uint32(l0)+40)
if ac&1!=0{goto R
}
ad=ac
S:if ad!=0{D=ad
goto h
}
Fn13581(m,l0)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
ae= *_i32(a,uint32(l0)+40)
if ae&1==0{D=ae
goto h
}
cj= *(*int32)(unsafe.Add(a,_consts[35]))
ck= *_i32(a,uint32(cj+ae))
D=ck
h:af= *_i32(a,uint32(l0)+32)
if o==0{goto T
}
if i&33554432==0{goto U
}
aS= *_i32(a,uint32(h))
if aS!=0{H=aS
goto i
}
aT= *_i32(a,uint32(l0)+24)
E=aT<<4
r= *(*int32)(unsafe.Add(a,_consts[53]))
aU= *_i32(a,uint32(r)+4)
ag= *_i32(a,uint32(r))
if uint32(E)<=uint32(aU-ag){goto V
}
aV=E+16
aW=aU-r
if uint32(aW)<uint32(aV){goto W
}
ah=aW
X:l=Fn11462(m,ah)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
*_i32(a,uint32(l)+8)=r
*(*int32)(unsafe.Add(a,_consts[53]))=l
*_i32(a,uint32(l)+4)=l+ah
aX=l+16
*_i32(a,uint32(l))=aX+E
cm= *_i32(a,uint32(l0)+24)
cn= *_i32(a,uint32(l0)+32)
aY=cm
s=aX
aZ=cn
Y:F=0
Z:G=F+aZ
ai= *_i32(a,uint32(G))
a0=4
co= *_i32(a,uint32(G+a0))
t=F+s
a1=8
a2= *_i32(a,uint32(G+a1))
*_i32(a,uint32(t+a1))=a2
*_i32(a,uint32(t+a0))=co
*_i32(a,uint32(t))=ai
if a2&65280!=0{goto aa
}
ab:a3=12
cq= *_i32(a,uint32(G+a3))
*_i32(a,uint32(t+a3))=cq
a4=16
if t+a4!=s+aY<<4{F=F+a4
goto Z
}
*_i32(a,uint32(h))=s
H=s
i:if i&100663296==0{goto e
}
a5= *_i32(a,uint32(l0)+24)
if a5!=0{goto ac
}
ad:cx= *_i32(a,uint32(l0)+28)
if cx==0{goto e
}
ba= *_i32(a,uint32(l0)+124)
if ba==0{goto e
}
cy= *_i32(a,uint32(l0)+120)
bb=ba<<5
J=cy
ae:cz=int32(*_u8(a,uint32(J+8)))
if cz==0{goto f
}
am= *_i32(a,uint32(J))
cA=int32(*_u8(a,uint32(am)+4))
if cA&16==0{goto f
}
cB= *_i32(a,uint32(am))
bc=D+cB<<4
cC=int32(*_u8(a,uint32(bc)+8))
if cC!=11{goto f
}
cD=Fn11544(m,bc,am)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD==0{goto f
}
v= -1
goto c
N:aD= *_i32(a,uint32(h)+4)
if aD!=0{y=aD
goto t
}
bY=Fn11541(m,l0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
y=bY
goto t
d:aQ=32
aR=aF-aQ
if aR!=0{j=j+aQ
aF=aR
goto O
}
goto g
P:b3=int32(*_u8(a,uint32(k)+19))
if b3&1==0{goto u
}
aG= *_i32(a,uint32(k)+216)
if aG==0{goto u
}
b4= *(*int32)(unsafe.Add(a,_consts[35]))
aH= *_i32(a,uint32(b4+aG))
if aH!=0{goto af
}
ag:b5=Fn11541(m,k)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
z=b5
v:bM= *_i64(a,uint32(d)+8)
if bM==0{goto ah
}
aw=bM
ai:Y= *_i32(a,uint32(z)+16)
b7= *_i32(a,uint32(z)+12)
aJ= *_i32(a,uint32(Y+(b7|base.I32_wrap_i64(aw))<<2))
if aJ== -1{goto aj
}
Z=aJ+Y
aK= *_i32(a,uint32(Z)+24)
if aK==d{ab=Z
goto w
}
A=Z
B=aK
ak:dv= *_i64(a,uint32(A)+16)
if dv!=aw{goto j
}
if B==0{goto j
}
aL= *_i32(a,uint32(B)+16)
b8= *_i32(a,uint32(d)+16)
if aL!=b8{goto j
}
b9=Fn37983(m,B+20,d+20,aL)
a=m.M
if b9==0{ab=A
goto w
}
j:aM= *_i32(a,uint32(A)+12)
if aM== -1{goto al
}
aa=aM+Y
aN= *_i32(a,uint32(aa)+24)
if aN!=d{A=aa
B=aN
goto ak
}
ab=aa
w:C=ab
x:if C!=0{goto am
}
q=0
an: *_i32(a,uint32(j))=q
cb=int32(*_u8(a,uint32(q)+8))
if cb!=11{goto d
}
cc= *_i32(a,uint32(q)+24)
aO=q
aP=cc
goto Q
u:z=k+160
goto v
af:aI= *_i32(a,uint32(aH)+4)
if aI!=0{z=aI
goto v
}
goto ag
ah:dt=Fn13772(m,d)
a=m.M
du= *_i64(a,uint32(d)+8)
aw=du
goto ai
aj:C=0
goto x
al:C=0
goto x
am:ca= *_i32(a,uint32(C))
q=ca
goto an
R:cg= *(*int32)(unsafe.Add(a,_consts[35]))
ch= *_i32(a,uint32(cg+ac))
ad=ch
goto S
T:H=af
goto i
U:H=af
goto i
V: *_i32(a,uint32(r))=ag+E
aY=aT
s=ag
aZ=af
goto Y
W:ah=aV
goto X
aa:cp= *_i32(a,uint32(ai))
*_i32(a,uint32(ai))=cp+1
goto ab
e:cF=int32(*_u8(a,uint32(l0)))
if cF!=2{goto k
}
cG=int32(*_u8(a,uint32(l0)+19))
if cG&16==0{goto k
}
cH= *_i32(a,uint32(l0)+348)
if cH==0{goto k
}
cI=m.G0
c=cI-48
m.G0=c
b=Fn11440(m)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
bf=0
Fn13253(m,b,bf,501,bf)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
an= *_i32(a,uint32(l0)+216)
if an!=0{goto ao
}
*_i32(a,uint32(l0)+352)=b
cS= *_i32(a,uint32(l0)+4)
ap=cS
y:K=l0+160
L=ap
z:bm= *_i32(a,uint32(K)+20)
if bm==0{av=x
goto A
}
cT= *_i32(a,uint32(K)+16)
u=cT
bn=bm<<5
ap:cU=int32(*_u8(a,uint32(u+8)))
if cU==0{goto l
}
bo= *_i32(a,uint32(u))
cV=int32(*_u8(a,uint32(bo)+12))
if cV&64==0{goto l
}
bp= *_i32(a,uint32(l0)+348)
n= *_i32(a,uint32(bo))
bq=int32(*_u8(a,uint32(n)+56))
if bp!=bq{goto aq
}
br= *_i32(a,uint32(u+24))
N=n+32
if bp==4{goto ar
}
e= *_i32(a,uint32(n)+48)
bN= *_i64(a,uint32(e)+8)
if bN==0{goto as
}
ax=bN
at:ar= *_i32(a,uint32(b)+16)
c9= *_i32(a,uint32(b)+12)
bz= *_i32(a,uint32(ar+(c9|base.I32_wrap_i64(ax))<<2))
if bz== -1{goto au
}
as=bz+ar
bA= *_i32(a,uint32(as)+24)
if bA==e{au=as
goto B
}
Q=as
R=bA
av:dA= *_i64(a,uint32(Q)+16)
if dA!=ax{goto m
}
if R==0{goto m
}
bB= *_i32(a,uint32(R)+16)
da= *_i32(a,uint32(e)+16)
if bB!=da{goto m
}
db=Fn37983(m,R+20,e+20,bB)
a=m.M
if db==0{au=Q
goto B
}
m:bC= *_i32(a,uint32(Q)+12)
if bC== -1{goto aw
}
at=bC+ar
bD= *_i32(a,uint32(at)+24)
if bD!=e{Q=at
R=bD
goto av
}
au=at
B:S=au
C:if S!=0{goto ax
}
dc=int32(*_u8(a,uint32(n)+41))
if dc!=0{goto ay
}
az:de=Fn13285(m,b,e,N)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
l:bF=32
bG=bn-bF
if bG!=0{u=u+bF
bn=bG
goto ap
}
av=x
A:m.G0=c+48
if av== -1{bK= -1
goto s
}
k:bJ=i&-117444609|4096
if o!=0{goto aA
}
*_i32(a,uint32(l0)+16)=bJ
goto b
ac:a6=0
a7=a6
aj=a6
ak=a5
aB:cr= *_i32(a,uint32(l0)+224)
al= *_i32(a,uint32(cr+aj))
if al==0{I=ak
goto D
}
cs= *_i32(a,uint32(al))
a8=H+(cs-32)&-16
ct=int32(*_u8(a,uint32(a8)+8))
if ct!=11{I=ak
goto D
}
cu=Fn11544(m,a8,al)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if cu!=0{goto aC
}
cw= *_i32(a,uint32(l0)+24)
I=cw
D:a9=a7+1
if uint32(a9)<uint32(I){a7=a9
aj=aj+4
ak=I
goto aB
}
goto ad
aC:v= -1
goto c
f:bd=32
be=bb-bd
if be!=0{bb=be
J=J+bd
goto ae
}
goto e
ao:cL=int32(*_u8(a,uint32(l0)))
if cL!=2{goto aD
}
bh= *(*int32)(unsafe.Add(a,_consts[35]))
cO= *_i32(a,uint32(bh+an))
*_i32(a,uint32(cO)+12)=b
bi= *_i32(a,uint32(l0)+4)
cP=int32(*_u8(a,uint32(l0)+19))
if cP&1==0{ap=bi
goto y
}
bj=bh
ao=bi
aE:bk= *_i32(a,uint32(an+bj))
if bk!=0{goto aF
}
aG:cQ=Fn11541(m,l0)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
K=cQ
L=ao
goto z
aD: *_i32(a,uint32(l0)+352)=b
bg= *_i32(a,uint32(l0)+4)
cM=int32(*_u8(a,uint32(l0)+19))
if cM&1==0{ap=bg
goto y
}
cN= *(*int32)(unsafe.Add(a,_consts[35]))
bj=cN
ao=bg
goto aE
aF:bl= *_i32(a,uint32(bk)+4)
if bl!=0{K=bl
L=ao
goto z
}
goto aG
n:dk=int32(*_u8(a,uint32(b)+4))
if dk&64!=0{goto o
}
dl= *_i32(a,uint32(b))
bH=dl-1
*_i32(a,uint32(b))=bH
if bH!=0{goto o
}
Fn13313(m,b)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn=int32(*_u8(a,uint32(b)+4))
if dn&128!=0{goto aH
}
Fn11415(m,b)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
o:bI= *_i32(a,uint32(l0)+216)
if bI==0{goto E
}
dp=int32(*_u8(a,uint32(l0)))
if dp!=2{goto E
}
dq= *(*int32)(unsafe.Add(a,_consts[35]))
dr= *_i32(a,uint32(dq+bI))
*_i32(a,uint32(dr)+12)=0
aI:av= -1
goto A
ax:di= *_i32(a,uint32(S))
*_i32(a,uint32(c)+24)=br
*_i32(a,uint32(c)+20)=di
*_i32(a,uint32(c)+16)=L
Fn13876(m,0,9204760,c+16)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
goto n
aJ:dg= *_i32(a,uint32(P))
*_i32(a,uint32(c)+8)=br
*_i32(a,uint32(c)+4)=dg
*_i32(a,uint32(c))=L
Fn13876(m,0,9204760,c)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
goto n
aq:cW= *_i32(a,uint32(bq<<2)+uint32(_consts[54]))
cX= *_i32(a,uint32(l0)+348)
cY= *_i32(a,uint32(cX<<2)+uint32(_consts[54]))
*_i32(a,uint32(c)+36)=cY
*_i32(a,uint32(c)+32)=cW
Fn13878(m,8617551,c+32)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto n
ar:w= *_i64(a,uint32(n)+48)
bs=0
c0=int32(*_u8(a,uint32(b)+8))
if c0&4!=0{goto aK
}
bu= *_i32(a,uint32(b)+16)
c3= *_i32(a,uint32(b)+12)
bv= *_i32(a,uint32(bu+(c3|base.I32_wrap_i64(w))<<2))
if bv== -1{aq=bs
goto p
}
bw=bv
aL:O=bw+bu
dx= *_i64(a,uint32(O)+16)
if dx!=w{goto F
}
c4= *_i32(a,uint32(O)+24)
if c4!=0{goto F
}
P=O
G:if P!=0{goto aJ
}
c5=int32(*_u8(a,uint32(n)+41))
if c5!=0{goto aM
}
aN:c7=Fn13300(m,b,w,N)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto l
p:P=aq
goto G
aK:dw=int64(*_u32(a,uint32(b)+20))
if uint64(w)<uint64(dw){goto aO
}
aP:P=0
goto G
aO:c1= *_i32(a,uint32(b)+16)
bt=c1+base.I32_wrap_i64(w)<<4
c2=int32(*_u8(a,uint32(bt)+8))
if c2!=0{aq=bt
goto p
}
goto aP
aQ:aq=bs
goto p
F:bx= *_i32(a,uint32(O)+12)
if bx!= -1{bw=bx
goto aL
}
goto aQ
aM:by= *_i32(a,uint32(N))
c6= *_i32(a,uint32(by))
*_i32(a,uint32(by))=c6+1
goto aN
as:dy=Fn13772(m,e)
a=m.M
dz= *_i64(a,uint32(e)+8)
ax=dz
goto at
au:S=0
goto C
aw:S=0
goto C
ay:bE= *_i32(a,uint32(N))
dd= *_i32(a,uint32(bE))
*_i32(a,uint32(bE))=dd+1
goto az
aH:Fn38023(m,b)
a=m.M
goto o
E: *_i32(a,uint32(l0)+352)=0
goto aI
aA: *_i32(a,uint32(h)+8)=bJ
goto b
}
func Fn11894(m*base.Module,l0 int32){a:=m.M
var b,i,j,e,f,g,h,k,l,c,n,o,d,p,q,r int32
var s int32
b=int32(*_u16(a,uint32(l0)))
if 3<=uint32(b-768){goto e
}
Fn13872(m,64,8449691,0)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
f:e=b
f=l0
g:g=e&65535
switch g-512{case 0,1,3:goto c
case 2:goto d
default:}
switch g-768{case 0,2:goto c
case 1:goto d
default:}
if b!=256{goto a
}
c= *_i32(a,uint32(l0)+8)
n=int32(*_u16(a,uint32(c)))
if n!=64{goto a
}
o=int32(*_u8(a,uint32(c)+16))
if o!=6{goto a
}
d= *_i32(a,uint32(c)+8)
p= *_i32(a,uint32(d)+16)
if p!=7{goto a
}
q= *_i32(a,uint32(d)+20)
r= *_i32(a,uint32(d+23))
if q^1112493127|(r^1397506370)!=0{goto a
}
Fn13872(m,64,8431234,0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
e:if b==516{goto h
}
if b!=550{goto f
}
h:Fn13872(m,64,8449642,0)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
b:return
i:Fn13872(m,64,8449492,0)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
d:goto i
c:h= *_i32(a,uint32(f)+8)
k=int32(*_u16(a,uint32(h)))
e=k
f=h
goto g
a:return
}
func Fn11966(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var cG,b,c,cH,cI,cJ,C,h,cK,aU,cL,al,am,aV,aW,aX int32
var D,aY,E,aZ,a0,cM,a1,cN,cO,an,cP,cQ,w,cR,cS,cT int32
var cU,f,F,i,cV,a2,cW,ao,ap,a3,a4,a5,G,a6,H,a7 int32
var a8,cX,a9,cY,cZ,aq,c0,c1,x,c2,c3,c4,c5,g,I,j int32
var c6,ba,c7,ar,as,bb,bc,bd,J,be,K,bf,bg,c8,bh,c9 int32
var da,at,db,dc,dd,de,au,bi,df,dg,dh,di,dj,dk,bj,dl int32
var dm,dn,bk,do,t,dp,bl,dq,av,aw,bm,bn,bo,L,bp,N int32
var bq,br,dr,O,ds,dt,bs,y,bt,du,dv,ax,ay,bu,dw,dx int32
var dy,bv,dz,dA,P,k,dB,bw,dC,az,aA,bx,by,bz,Q,bA int32
var R,bB,bC,dD,bD,dE,dF,dG,dH,l,u,dI,bE,dJ,aB,aC int32
var bF,bG,bH,S,bI,T,bJ,v,dK,bK,dL,aD,aE,bL,bM,bN int32
var U,bO,V,bP,W,n,dM,bQ,dN,aF,aG,bR,bS,bT,X,bU int32
var Y,bV,bW,dO,bX,dP,dQ,aH,dR,dS,z,dT,dU,dV,dW,d int32
var Z,o,dX,bY,dY,aI,aJ,bZ,b0,b1,aa,b2,ab,b3,b4,dZ int32
var b5,d0,d1,aK,d2,d3,d4,b6,d5,d6,d7,d8,b7,d9,ea,eb int32
var b8,ec,b9,ed,ee,ef,eg,ac,p,eh,ca,ei,aL,aM,cb,cc int32
var cd,ad,ce,ae,cf,cg,ej,ch,ek,el,aN,em,en,A,eo,ep int32
var eq,er,q,af,r,es,ci,et,aO,aP,cj,ck,cl,ag,cm,ah int32
var cn,co,eu,cp,ev,ew,aQ,ex,ey,B,ez,eA,eB,eC,e,ai int32
var s,eD,cq,eE,aR,aS,cr,cs,ct,aj,cu,ak,cv,cw,eF,cx int32
var eG,eH,aT,eI,eJ,eK,eL,cy,cz,eM,eN,eO,cA,eP,eQ,eR int32
var cB,eS,eT,eU,eV,cC,eW,eX,eY int32
var eZ,e0,cD,e1,e2,e3,cE,e4,e5,cF int64
cG=m.G0
b=cG-112
m.G0=b
*(*int32)(unsafe.Add(a,_consts[37]))=0
c= *_i32(a,uint32(l0)+16)
Fn13803(m,28089344)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[55]))=0
cI= *(*int32)(unsafe.Add(a,_consts[56]))
if cI!=c{goto B
}
C:C= *_i32(a,uint32(l0)+16)
h= *(*int32)(unsafe.Add(a,_consts[57]))
if C!=h{goto D
}
a1=h
E:cN= *(*int32)(unsafe.Add(a,_consts[58]))
cO= *_i32(a,uint32(cN)+112)
an=Fn11639(m,a1,l0,cO,0,b+96)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ=int32(*_u8(a,uint32(an)+8))
if cQ==6{goto F
}
cT=Fn13655(m,an)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
f=cT
r:F= *_i32(a,uint32(l0)+16)
i= *(*int32)(unsafe.Add(a,_consts[57]))
if F!=i{goto G
}
a9=i
H:cY= *(*int32)(unsafe.Add(a,_consts[58]))
cZ= *_i32(a,uint32(cY))
aq=Fn11639(m,a9,l0,cZ,1,b+96)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
c1=int32(*_u8(a,uint32(aq)+8))
if c1==6{goto I
}
c4=Fn13655(m,aq)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
g=c4
s:I= *_i32(a,uint32(l0)+16)
j= *(*int32)(unsafe.Add(a,_consts[57]))
if I!=j{goto J
}
bh=j
K:c9= *(*int32)(unsafe.Add(a,_consts[58]))
da= *_i32(a,uint32(c9)+4)
at=Fn11639(m,bh,l0,da,1,b+96)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc=int32(*_u8(a,uint32(at)+8))
if dc==4{goto L
}
e0=Fn13641(m,at,0)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
cD=e0
M:de= *(*int32)(unsafe.Add(a,_consts[56]))
if c==de{goto N
}
au=32832
O:bi=base.I32_wrap_i64(cD)
df=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if df==1{goto P
}
Q:dh= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[dh].(func(*base.Module,int32,int32,int32,int32))(m,au,g,bi,f)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
dj=int32(*_u8(a,uint32(g)+4))
if dj&64!=0{goto t
}
dk= *_i32(a,uint32(g))
bj=dk-1
*_i32(a,uint32(g))=bj
if bj!=0{goto t
}
Fn11415(m,g)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
t:dm=int32(*_u8(a,uint32(f)+4))
if dm&64!=0{goto b
}
dn= *_i32(a,uint32(f))
bk=dn-1
*_i32(a,uint32(f))=bk
if bk!=0{goto b
}
Fn11415(m,f)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
b:eV= *_i32(a,uint32(l0))
cC=eV-1
*_i32(a,uint32(l0))=cC
if cC==0{goto R
}
eX= *_i32(a,uint32(l0)+4)
if eX&-1008!=0{goto d
}
Fn13207(m,l0)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
d:m.G0=b+112
return-1
a:return 0
S:t= *(*int32)(unsafe.Add(a,_consts[61]))
if t!=c{goto T
}
U:br= *_i32(a,uint32(l0)+16)
dr= *_i32(a,uint32(br)+264)
O=0
Fn12023(m,dr,l0,br,b+80,O,O,O,O)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
dt= *(*int32)(unsafe.Add(a,_consts[37]))
if dt!=0{goto u
}
bs=int32(*_u8(a,uint32(b)+88))
if bs==10{goto V
}
bv=bs
W:if bv&255!=6{goto X
}
P= *_i32(a,uint32(l0)+16)
k= *(*int32)(unsafe.Add(a,_consts[57]))
if P!=k{goto Y
}
bD=k
Z:dE= *(*int32)(unsafe.Add(a,_consts[58]))
dF= *_i32(a,uint32(dE)+120)
Fn11630(m,bD,l0,dF,b+80)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
u:Fn13803(m,b+80)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[37]))
if l==0{goto c
}
u= *(*int32)(unsafe.Add(a,_consts[57]))
if c==u{goto e
}
dI=int32(*_u8(a,uint32(u)+16))
if dI&1!=0{goto aa
}
bH=c
ab:S= *_i32(a,uint32(bH)+8)
bI=base.B2i32(S==u)
if S==u{T=bI
goto f
}
if S!=0{bH=S
goto ab
}
T=bI
f:bJ=T
ac:if bJ!=0{goto e
}
v= *(*int32)(unsafe.Add(a,_consts[62]))
if c==v{goto e
}
dK=int32(*_u8(a,uint32(v)+16))
if dK&1!=0{goto ad
}
bN=c
ae:U= *_i32(a,uint32(bN)+8)
bO=base.B2i32(U==v)
if U==v{V=bO
goto g
}
if U!=0{bN=U
goto ae
}
V=bO
g:bP=V
af:if bP==0{b9=0
goto v
}
e:W= *_i32(a,uint32(l)+16)
n= *(*int32)(unsafe.Add(a,_consts[57]))
if W!=n{goto ag
}
bX=n
ah:dP= *(*int32)(unsafe.Add(a,_consts[58]))
dQ= *_i32(a,uint32(dP))
aH=Fn11639(m,bX,l,dQ,1,b+96)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
dS=int32(*_u8(a,uint32(aH)+8))
if dS==6{goto ai
}
dV=Fn13655(m,aH)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
d=dV
w:Z= *_i32(a,uint32(l)+16)
o= *(*int32)(unsafe.Add(a,_consts[57]))
if Z!=o{goto aj
}
b5=o
ak:d0= *(*int32)(unsafe.Add(a,_consts[58]))
d1= *_i32(a,uint32(d0)+4)
aK=Fn11639(m,b5,l,d1,1,b+96)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
d3=int32(*_u8(a,uint32(aK)+8))
if d3==4{goto al
}
e3=Fn13641(m,aK,0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
cE=e3
am:b6=base.I32_wrap_i64(cE)
if d==0{b9=b6
goto v
}
d5= *_i32(a,uint32(d)+16)
d6= *_i32(a,uint32(l)+16)
d7= *_i32(a,uint32(d6)+4)
d8= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+36)=d8
*_i32(a,uint32(b)+32)=d7
if d5!=0{goto an
}
b7=0
ao:Fn11967(m,2,b7,b6,9555660,b+32)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
ea=int32(*_u8(a,uint32(d)+4))
if ea&64!=0{goto c
}
eb= *_i32(a,uint32(d))
b8=eb-1
*_i32(a,uint32(d))=b8
if b8!=0{goto c
}
Fn11415(m,d)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
c:ac= *_i32(a,uint32(l0)+16)
p= *(*int32)(unsafe.Add(a,_consts[57]))
if ac!=p{goto ap
}
ch=p
aq:ek= *(*int32)(unsafe.Add(a,_consts[58]))
el= *_i32(a,uint32(ek)+120)
aN=Fn11639(m,ch,l0,el,1,b+96)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
en=int32(*_u8(a,uint32(aN)+8))
if en==6{goto ar
}
eq=Fn13655(m,aN)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
q=eq
x:af= *_i32(a,uint32(l0)+16)
r= *(*int32)(unsafe.Add(a,_consts[57]))
if af!=r{goto as
}
cp=r
at:ev= *(*int32)(unsafe.Add(a,_consts[58]))
ew= *_i32(a,uint32(ev))
aQ=Fn11639(m,cp,l0,ew,1,b+96)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
ey=int32(*_u8(a,uint32(aQ)+8))
if ey==6{goto au
}
eB=Fn13655(m,aQ)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
e=eB
y:ai= *_i32(a,uint32(l0)+16)
s= *(*int32)(unsafe.Add(a,_consts[57]))
if ai!=s{goto av
}
cx=s
aw:eG= *(*int32)(unsafe.Add(a,_consts[58]))
eH= *_i32(a,uint32(eG)+4)
aT=Fn11639(m,cx,l0,eH,1,b+96)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
eJ=int32(*_u8(a,uint32(aT)+8))
if eJ==4{goto ax
}
e5=Fn13641(m,aT,0)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
cF=e5
ay:if e!=0{goto az
}
cz=0
aA: *_i32(a,uint32(b))=q
Fn11967(m,l1|32768,cz,base.I32_wrap_i64(cF),8707526,b)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN=int32(*_u8(a,uint32(q)+4))
if eN&64!=0{goto z
}
eO= *_i32(a,uint32(q))
cA=eO-1
*_i32(a,uint32(q))=cA
if cA!=0{goto z
}
Fn11415(m,q)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
z:eQ=int32(*_u8(a,uint32(e)+4))
if eQ&64!=0{goto b
}
eR= *_i32(a,uint32(e))
cB=eR-1
*_i32(a,uint32(e))=cB
if cB!=0{goto b
}
Fn11415(m,e)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
goto b
B:cJ= *(*int32)(unsafe.Add(a,_consts[63]))
if c!=cJ{goto S
}
goto C
D:cK=int32(*_u8(a,uint32(h)+16))
if cK&1!=0{goto aB
}
aX=C
aC:D= *_i32(a,uint32(aX)+8)
aY=base.B2i32(D==h)
if D==h{E=aY
goto h
}
if D!=0{aX=D
goto aC
}
E=aY
h:aZ=E
aD:if aZ&1!=0{goto aE
}
a0=28091152
aF:cM= *_i32(a,uint32(a0))
a1=cM
goto E
aB:aU= *_i32(a,uint32(C)+312)
if aU==0{goto aG
}
cL= *_i32(a,uint32(C)+328)
al=cL
am=aU-1
aH:aV= *_i32(a,uint32(al))
aW=base.B2i32(aV==h)
if aV==h{E=aW
goto h
}
if am!=0{al=al+4
am=am-1
goto aH
}
E=aW
goto h
aG:aZ=0
goto aD
aE:a0=28091028
goto aF
F:w= *_i32(a,uint32(an))
cR=int32(*_u8(a,uint32(w)+4))
if cR&64!=0{f=w
goto r
}
cS= *_i32(a,uint32(w))
*_i32(a,uint32(w))=cS+1
f=w
goto r
G:cV=int32(*_u8(a,uint32(i)+16))
if cV&1!=0{goto aI
}
a5=F
aJ:G= *_i32(a,uint32(a5)+8)
a6=base.B2i32(G==i)
if G==i{H=a6
goto i
}
if G!=0{a5=G
goto aJ
}
H=a6
i:a7=H
aK:if a7&1!=0{goto aL
}
a8=28091152
aM:cX= *_i32(a,uint32(a8))
a9=cX
goto H
aI:a2= *_i32(a,uint32(F)+312)
if a2==0{goto aN
}
cW= *_i32(a,uint32(F)+328)
ao=cW
ap=a2-1
aO:a3= *_i32(a,uint32(ao))
a4=base.B2i32(a3==i)
if a3==i{H=a4
goto i
}
if ap!=0{ao=ao+4
ap=ap-1
goto aO
}
H=a4
goto i
aN:a7=0
goto aK
aL:a8=28091028
goto aM
I:x= *_i32(a,uint32(aq))
c2=int32(*_u8(a,uint32(x)+4))
if c2&64!=0{g=x
goto s
}
c3= *_i32(a,uint32(x))
*_i32(a,uint32(x))=c3+1
g=x
goto s
J:c6=int32(*_u8(a,uint32(j)+16))
if c6&1!=0{goto aP
}
bd=I
aQ:J= *_i32(a,uint32(bd)+8)
be=base.B2i32(J==j)
if J==j{K=be
goto j
}
if J!=0{bd=J
goto aQ
}
K=be
j:bf=K
aR:if bf&1!=0{goto aS
}
bg=28091152
aT:c8= *_i32(a,uint32(bg))
bh=c8
goto K
aP:ba= *_i32(a,uint32(I)+312)
if ba==0{goto aU
}
c7= *_i32(a,uint32(I)+328)
ar=c7
as=ba-1
aV:bb= *_i32(a,uint32(ar))
bc=base.B2i32(bb==j)
if bb==j{K=bc
goto j
}
if as!=0{ar=ar+4
as=as-1
goto aV
}
K=bc
goto j
aU:bf=0
goto aR
aS:bg=28091028
goto aT
L:eZ= *_i64(a,uint32(at))
cD=eZ
goto M
N:au=32772
goto O
P:Fn13613(m,au,g,bi,f)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto Q
aW:if c==28091176{goto b
}
if c==28091552{goto b
}
eT= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+64)=eT
Fn13870(m,l1,9202142,b- -64)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
goto b
T:dp=int32(*_u8(a,uint32(t)+16))
if dp&1!=0{goto aX
}
bo=c
aY:L= *_i32(a,uint32(bo)+8)
bp=base.B2i32(L==t)
if L==t{N=bp
goto k
}
if L!=0{bo=L
goto aY
}
N=bp
k:bq=N
aZ:if bq==0{goto aW
}
goto U
aX:bl= *_i32(a,uint32(c)+312)
if bl==0{goto a0
}
dq= *_i32(a,uint32(c)+328)
av=dq
aw=bl-1
a1:bm= *_i32(a,uint32(av))
bn=base.B2i32(bm==t)
if bm==t{N=bn
goto k
}
if aw!=0{av=av+4
aw=aw-1
goto a1
}
N=bn
goto k
a0:bq=0
goto aZ
V:y= *_i32(a,uint32(b)+80)
bt= *_i32(a,uint32(y))
if bt==1{goto a2
}
*_i32(a,uint32(y))=bt-1
ax= *_i32(a,uint32(b)+80)
ay= *_i32(a,uint32(ax)+8)
bu= *_i32(a,uint32(ax)+16)
*_i32(a,uint32(b)+88)=bu
dw= *_i32(a,uint32(ax)+12)
*_i32(a,uint32(b)+84)=dw
*_i32(a,uint32(b)+80)=ay
if bu&65280==0{goto A
}
dx= *_i32(a,uint32(ay))
*_i32(a,uint32(ay))=dx+1
A:dy=int32(*_u8(a,uint32(b)+88))
bv=dy
goto W
a2:e1= *_i64(a,uint32(y)+8)
du= *_i32(a,uint32(y)+16)
*_i32(a,uint32(b)+88)=du
*_i64(a,uint32(b)+80)=e1
Fn11458(m,y)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
goto A
X:dz= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+48)=dz
Fn13870(m,2,8850105,b+48)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
goto u
Y:dB=int32(*_u8(a,uint32(k)+16))
if dB&1!=0{goto a3
}
bz=P
a4:Q= *_i32(a,uint32(bz)+8)
bA=base.B2i32(Q==k)
if Q==k{R=bA
goto l
}
if Q!=0{bz=Q
goto a4
}
R=bA
l:bB=R
a5:if bB&1!=0{goto a6
}
bC=28091152
a7:dD= *_i32(a,uint32(bC))
bD=dD
goto Z
a3:bw= *_i32(a,uint32(P)+312)
if bw==0{goto a8
}
dC= *_i32(a,uint32(P)+328)
az=dC
aA=bw-1
a9:bx= *_i32(a,uint32(az))
by=base.B2i32(bx==k)
if bx==k{R=by
goto l
}
if aA!=0{az=az+4
aA=aA-1
goto a9
}
R=by
goto l
a8:bB=0
goto a5
a6:bC=28091028
goto a7
v:ed= *_i32(a,uint32(l)+16)
ee= *_i32(a,uint32(ed)+4)
ef= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+20)=ef
*_i32(a,uint32(b)+16)=ee
Fn11967(m,2,0,b9,9555660,b+16)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
goto c
aa:bE= *_i32(a,uint32(c)+312)
if bE==0{goto ba
}
dJ= *_i32(a,uint32(c)+328)
aB=dJ
aC=bE-1
bb:bF= *_i32(a,uint32(aB))
bG=base.B2i32(bF==u)
if bF==u{T=bG
goto f
}
if aC!=0{aB=aB+4
aC=aC-1
goto bb
}
T=bG
goto f
ba:bJ=0
goto ac
ad:bK= *_i32(a,uint32(c)+312)
if bK==0{goto bc
}
dL= *_i32(a,uint32(c)+328)
aD=dL
aE=bK-1
bd:bL= *_i32(a,uint32(aD))
bM=base.B2i32(bL==v)
if bL==v{V=bM
goto g
}
if aE!=0{aD=aD+4
aE=aE-1
goto bd
}
V=bM
goto g
bc:bP=0
goto af
ag:dM=int32(*_u8(a,uint32(n)+16))
if dM&1!=0{goto be
}
bT=W
bf:X= *_i32(a,uint32(bT)+8)
bU=base.B2i32(X==n)
if X==n{Y=bU
goto m
}
if X!=0{bT=X
goto bf
}
Y=bU
m:bV=Y
bg:if bV&1!=0{goto bh
}
bW=28091152
bi:dO= *_i32(a,uint32(bW))
bX=dO
goto ah
be:bQ= *_i32(a,uint32(W)+312)
if bQ==0{goto bj
}
dN= *_i32(a,uint32(W)+328)
aF=dN
aG=bQ-1
bk:bR= *_i32(a,uint32(aF))
bS=base.B2i32(bR==n)
if bR==n{Y=bS
goto m
}
if aG!=0{aF=aF+4
aG=aG-1
goto bk
}
Y=bS
goto m
bj:bV=0
goto bg
bh:bW=28091028
goto bi
ai:z= *_i32(a,uint32(aH))
dT=int32(*_u8(a,uint32(z)+4))
if dT&64!=0{d=z
goto w
}
dU= *_i32(a,uint32(z))
*_i32(a,uint32(z))=dU+1
d=z
goto w
aj:dX=int32(*_u8(a,uint32(o)+16))
if dX&1!=0{goto bl
}
b1=Z
bm:aa= *_i32(a,uint32(b1)+8)
b2=base.B2i32(aa==o)
if aa==o{ab=b2
goto n
}
if aa!=0{b1=aa
goto bm
}
ab=b2
n:b3=ab
bn:if b3&1!=0{goto bo
}
b4=28091152
bp:dZ= *_i32(a,uint32(b4))
b5=dZ
goto ak
bl:bY= *_i32(a,uint32(Z)+312)
if bY==0{goto bq
}
dY= *_i32(a,uint32(Z)+328)
aI=dY
aJ=bY-1
br:bZ= *_i32(a,uint32(aI))
b0=base.B2i32(bZ==o)
if bZ==o{ab=b0
goto n
}
if aJ!=0{aI=aI+4
aJ=aJ-1
goto br
}
ab=b0
goto n
bq:b3=0
goto bn
bo:b4=28091028
goto bp
al:e2= *_i64(a,uint32(aK))
cE=e2
goto am
an:b7=d
goto ao
ap:eh=int32(*_u8(a,uint32(p)+16))
if eh&1!=0{goto bs
}
cd=ac
bt:ad= *_i32(a,uint32(cd)+8)
ce=base.B2i32(ad==p)
if ad==p{ae=ce
goto o
}
if ad!=0{cd=ad
goto bt
}
ae=ce
o:cf=ae
bu:if cf&1!=0{goto bv
}
cg=28091152
bw:ej= *_i32(a,uint32(cg))
ch=ej
goto aq
bs:ca= *_i32(a,uint32(ac)+312)
if ca==0{goto bx
}
ei= *_i32(a,uint32(ac)+328)
aL=ei
aM=ca-1
by:cb= *_i32(a,uint32(aL))
cc=base.B2i32(cb==p)
if cb==p{ae=cc
goto o
}
if aM!=0{aL=aL+4
aM=aM-1
goto by
}
ae=cc
goto o
bx:cf=0
goto bu
bv:cg=28091028
goto bw
ar:A= *_i32(a,uint32(aN))
eo=int32(*_u8(a,uint32(A)+4))
if eo&64!=0{q=A
goto x
}
ep= *_i32(a,uint32(A))
*_i32(a,uint32(A))=ep+1
q=A
goto x
as:es=int32(*_u8(a,uint32(r)+16))
if es&1!=0{goto bz
}
cl=af
bA:ag= *_i32(a,uint32(cl)+8)
cm=base.B2i32(ag==r)
if ag==r{ah=cm
goto p
}
if ag!=0{cl=ag
goto bA
}
ah=cm
p:cn=ah
bB:if cn&1!=0{goto bC
}
co=28091152
bD:eu= *_i32(a,uint32(co))
cp=eu
goto at
bz:ci= *_i32(a,uint32(af)+312)
if ci==0{goto bE
}
et= *_i32(a,uint32(af)+328)
aO=et
aP=ci-1
bF:cj= *_i32(a,uint32(aO))
ck=base.B2i32(cj==r)
if cj==r{ah=ck
goto p
}
if aP!=0{aO=aO+4
aP=aP-1
goto bF
}
ah=ck
goto p
bE:cn=0
goto bB
bC:co=28091028
goto bD
au:B= *_i32(a,uint32(aQ))
ez=int32(*_u8(a,uint32(B)+4))
if ez&64!=0{e=B
goto y
}
eA= *_i32(a,uint32(B))
*_i32(a,uint32(B))=eA+1
e=B
goto y
av:eD=int32(*_u8(a,uint32(s)+16))
if eD&1!=0{goto bG
}
ct=ai
bH:aj= *_i32(a,uint32(ct)+8)
cu=base.B2i32(aj==s)
if aj==s{ak=cu
goto q
}
if aj!=0{ct=aj
goto bH
}
ak=cu
q:cv=ak
bI:if cv&1!=0{goto bJ
}
cw=28091152
bK:eF= *_i32(a,uint32(cw))
cx=eF
goto aw
bG:cq= *_i32(a,uint32(ai)+312)
if cq==0{goto bL
}
eE= *_i32(a,uint32(ai)+328)
aR=eE
aS=cq-1
bM:cr= *_i32(a,uint32(aR))
cs=base.B2i32(cr==s)
if cr==s{ak=cs
goto q
}
if aS!=0{aR=aR+4
aS=aS-1
goto bM
}
ak=cs
goto q
bL:cv=0
goto bI
bJ:cw=28091028
goto bK
ax:e4= *_i64(a,uint32(aT))
cF=e4
goto ay
az:eL= *_i32(a,uint32(e)+16)
if eL!=0{goto bN
}
cy=0
bO:cz=cy
goto aA
bN:cy=e
goto bO
R:Fn13596(m,l0)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
goto d
goto d
}
func Fn12003(m*base.Module){a:=m.M
var s,aM,b,g,A,t,u,N,aN,aO,aP,aQ,aR,aS,O,P int32
var Q,v,h,aT,aU,w,aV,aW,aX,aY,aZ,a0,a1,a2,R,S int32
var c,T,B,d,a3,a4,e,l,C,U,V,W,X,o,Y,a5 int32
var a6,a7,a8,a9,Z,aa,n,D,ab,ac,ad,ae,p,af,ba,bb int32
var bc,bd,be,ag,ah,bf,E,bg,bh,F,bi,bj,f,bk,bl,bm int32
var bn,x,G,bo,q,i,ai,bp,bq,y,br,bs,bt,bu,aj,bv int32
var bw,ak,al,bx,by,am,an,ao,ap,aq,bz,bA,ar,H,j,I int32
var bB,r,k,as,bC,bD,z,bE,bF,bG,at,bH,bI,au,av,bJ int32
var bK,aw,ax,ay,az,aA,bL,bM,aB,J,aC,aD,aE,bN,bO,bP int32
var bQ,bR,aF,bS,bT,bU,bV,bW,bX,bY,bZ,aG,b0,b1,b2,aH int32
var b3,aI,aJ,K,aK,aL,b4,L,b5,b6,b7,b8 int32
var b9 int64
_,_,_=aQ,aZ,a1
s=0
aM=m.G0
b=aM-368
m.G0=b
g=s
A=s
t=s
u=s
N= -1
i:switch N-1{case 0:c=g
T=A
B=t
d=u
goto j
case 1:Q=A
v=t
h=u
goto k
default:}
*_i32(a,uint32(b)+360)=u
*_i32(a,uint32(b)+356)=g
aN=t&1
*_u8(a,uint32(b)+367)=uint8(aN)
aO= *(*int32)(unsafe.Add(a,_consts[64]))
aP= *_i32(a,uint32(aO))
aQ=28089328
aR= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=b+192
aS=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
O=b+192
P=b+12
if P==0{goto l
}
*_i32(a,uint32(O)+4)=2
*_i32(a,uint32(O))=P
Q=0
v=base.B2i32(aP==0)&(aS^1)
h=aR
k:if Q==0{goto m
}
n: *(*int32)(unsafe.Add(a,_consts[65]))=h
*_i32(a,uint32(b)+356)=g
*_i32(a,uint32(b)+360)=h
w=v&1
*_u8(a,uint32(b)+367)=uint8(w)
Fn12000(m,w)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(b)+360)=h
*_i32(a,uint32(b)+356)=g
*_u8(a,uint32(b)+367)=uint8(w)
Fn13313(m,28090328)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(b)+360)=h
*_i32(a,uint32(b)+356)=g
*_u8(a,uint32(b)+367)=uint8(w)
aX= *(*int32)(unsafe.Add(a,_consts[67]))
Fn11415(m,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=28093068
a0= *(*int32)(unsafe.Add(a,_consts[68]))
*(*int32)(unsafe.Add(a,_consts[68]))=a0+1
a1=28089328
a2= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=b+16
R=b+16
S=b+12
if S==0{goto o
}
*_i32(a,uint32(R)+4)=1
*_i32(a,uint32(R))=S
c=a2
T=0
B=v
d=h
j:if T==0{goto p
}
q: *(*int32)(unsafe.Add(a,_consts[65]))=c
e=B&1
if e!=0{goto r
}
*_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+356)=c
*_u8(a,uint32(b)+367)=uint8(e)
Fn12044(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+356)=c
*_u8(a,uint32(b)+367)=uint8(e)
s:E= *(*int32)(unsafe.Add(a,_consts[69]))
if E!=0{goto t
}
*(*int32)(unsafe.Add(a,_consts[70]))=0
u:F= *(*int32)(unsafe.Add(a,_consts[71]))
if F!=0{goto v
}
*(*int32)(unsafe.Add(a,_consts[72]))=0
f= *(*int32)(unsafe.Add(a,_consts[73]))
bk=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if bk==1{goto w
}
x=0
G= *_i32(a,uint32(f)+20)
if G==x{H=x
goto b
}
bo= *_i32(a,uint32(f)+16)
q=G
i=bo+G<<5
x:ai=i-32
bp=int32(*_u8(a,uint32(i-24)))
if bp==0{goto c
}
bq= *(*int32)(unsafe.Add(a,_consts[74]))
if bq==q{H=q
goto b
}
*_i32(a,uint32(b)+356)=c
*_i32(a,uint32(b)+360)=d
*_u8(a,uint32(b)+367)=uint8(e)
y= *_i32(a,uint32(i-8))
br= *_i32(a,uint32(ai))
Fn13619(m,br)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt=int32(*_u8(a,uint32(y)+4))
if bt&64!=0{goto d
}
bu= *_i32(a,uint32(y))
aj=bu-1
*_i32(a,uint32(y))=aj
if aj!=0{goto d
}
*_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+356)=c
*_u8(a,uint32(b)+367)=uint8(e)
Fn11415(m,y)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
d:bw= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+24)=bw-1
ak=q<<5-32
al= *_i32(a,uint32(f)+16)
bx= *_i32(a,uint32(f)+12)
by= *_i32(a,uint32(i-16))
am=al+(bx|by)<<2
an= *_i32(a,uint32(am))
if ak!=an{goto y
}
bA= *_i32(a,uint32(i-20))
*_i32(a,uint32(am))=bA
c:ar=q-1
if ar!=0{q=ar
i=ai
goto x
}
H=0
b: *_i32(a,uint32(f)+20)=H
j= *(*int32)(unsafe.Add(a,_consts[75]))
I= *_i32(a,uint32(j)+20)
if I==0{J=x
goto e
}
bB= *_i32(a,uint32(j)+16)
r=I
k=bB+I<<5
z:as=k-32
bC=int32(*_u8(a,uint32(k-24)))
if bC==0{goto f
}
bD= *(*int32)(unsafe.Add(a,_consts[76]))
if bD==r{goto A
}
*_i32(a,uint32(b)+356)=c
*_i32(a,uint32(b)+360)=d
*_u8(a,uint32(b)+367)=uint8(e)
z= *_i32(a,uint32(k-8))
Fn13623(m,as)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=int32(*_u8(a,uint32(z)+4))
if bF&64!=0{goto g
}
bG= *_i32(a,uint32(z))
at=bG-1
*_i32(a,uint32(z))=at
if at!=0{goto g
}
*_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+356)=c
*_u8(a,uint32(b)+367)=uint8(e)
Fn11415(m,z)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
g:bI= *_i32(a,uint32(j)+24)
*_i32(a,uint32(j)+24)=bI-1
au=r<<5-32
av= *_i32(a,uint32(j)+16)
bJ= *_i32(a,uint32(j)+12)
bK= *_i32(a,uint32(k-16))
aw=av+(bJ|bK)<<2
ax= *_i32(a,uint32(aw))
if au!=ax{goto B
}
bM= *_i32(a,uint32(k-20))
*_i32(a,uint32(aw))=bM
f:aB=r-1
if aB!=0{r=aB
k=as
goto z
}
J=x
e: *_i32(a,uint32(j)+20)=J
C:aC= *(*int32)(unsafe.Add(a,_consts[77]))
if 28089080<uint32(aC){goto D
}
E: *_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+356)=c
*_u8(a,uint32(b)+367)=uint8(e)
Fn13313(m,28089272)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+356)=c
*_u8(a,uint32(b)+367)=uint8(e)
Fn13313(m,28089440)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+356)=c
*_u8(a,uint32(b)+367)=uint8(e)
Fn13757(m,28089664)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
*_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+356)=c
*_u8(a,uint32(b)+367)=uint8(e)
Fn13757(m,28089680)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+356)=c
*_u8(a,uint32(b)+367)=uint8(e)
Fn13757(m,28089696)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
*_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+356)=c
*_u8(a,uint32(b)+367)=uint8(e)
Fn13313(m,28089768)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
*_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+356)=c
*_u8(a,uint32(b)+367)=uint8(e)
bY= *(*int32)(unsafe.Add(a,_consts[78]))
Fn11415(m,bY)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[78]))=0
aG= *(*int32)(unsafe.Add(a,_consts[19]))
if aG!=28089948{goto F
}
G: *_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+356)=c
*_u8(a,uint32(b)+367)=uint8(e)
Fn13313(m,28090512)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+356)=c
*_u8(a,uint32(b)+367)=uint8(e)
Fn13313(m,28090568)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
H:aH=0
*(*int32)(unsafe.Add(a,_consts[18]))=aH
*_i32(a,uint32(b)+356)=c
*_i32(a,uint32(b)+360)=d
*_u8(a,uint32(b)+367)=uint8(e)
*(*int32)(unsafe.Add(a,_consts[79]))=aH
m.G0=b+368
return
a:b3=int32(m.ExcTag)
b9=int64(m.ExcVals[0])
m.ExcPending=0
if b3==0{goto I
}
m.ExcPending=1
J:return
l:base.Wasm_trap_unreachable()
for{}
m: *_i32(a,uint32(b)+360)=h
*_i32(a,uint32(b)+356)=g
aT=v&1
*_u8(a,uint32(b)+367)=uint8(aT)
Fn13518(m,28088620)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto n
o:base.Wasm_trap_unreachable()
for{}
p: *_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+356)=c
a3=B&1
*_u8(a,uint32(b)+367)=uint8(a3)
Fn13521(m,28093036,8788)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto q
r: *_i32(a,uint32(b)+356)=c
*_i32(a,uint32(b)+360)=d
*_u8(a,uint32(b)+367)=uint8(e)
l= *(*int32)(unsafe.Add(a,_consts[73]))
C= *(*int32)(unsafe.Add(a,_consts[74]))
U= *_i32(a,uint32(l)+20)
*_i32(a,uint32(l)+20)=C
if C!=U{goto K
}
L: *_i32(a,uint32(b)+356)=c
*_i32(a,uint32(b)+360)=d
*_u8(a,uint32(b)+367)=uint8(e)
n= *(*int32)(unsafe.Add(a,_consts[75]))
D= *(*int32)(unsafe.Add(a,_consts[76]))
ab= *_i32(a,uint32(n)+20)
*_i32(a,uint32(n)+20)=D
if D!=ab{goto M
}
N: *(*int64)(unsafe.Add(a,_consts[78]))=4294967296
goto H
K:V=5
W=U<<(uint(V)%32)
X= *_i32(a,uint32(l)+16)
o=W+X-24
Y=C<<(uint(V)%32)-W
O:a5=int32(*_u8(a,uint32(o)))
if a5!=0{goto P
}
Q:Z=32
aa=Y+Z
if aa!=0{o=o-Z
Y=aa
goto O
}
goto L
P:a6= *_i32(a,uint32(l)+24)
*_i32(a,uint32(l)+24)=a6-1
a7= *_i32(a,uint32(l)+12)
a8= *_i32(a,uint32(o+8))
a9= *_i32(a,uint32(o+4))
*_i32(a,uint32(X+(a7|a8)<<2))=a9
goto Q
M:ac=5
ad=ab<<(uint(ac)%32)
ae= *_i32(a,uint32(n)+16)
p=ad+ae-24
af=D<<(uint(ac)%32)-ad
R:ba=int32(*_u8(a,uint32(p)))
if ba!=0{goto S
}
T:ag=32
ah=af+ag
if ah!=0{p=p-ag
af=ah
goto R
}
goto N
S:bb= *_i32(a,uint32(n)+24)
*_i32(a,uint32(n)+24)=bb-1
bc= *_i32(a,uint32(n)+12)
bd= *_i32(a,uint32(p+8))
be= *_i32(a,uint32(p+4))
*_i32(a,uint32(ae+(bc|bd)<<2))=be
goto T
t:bg= *_i32(a,uint32(E)+8)
*(*int32)(unsafe.Add(a,_consts[69]))=bg
Fn11415(m,E)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto s
v:bi= *_i32(a,uint32(F)+8)
*(*int32)(unsafe.Add(a,_consts[71]))=bi
Fn11415(m,F)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto u
w: *_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+356)=c
*_u8(a,uint32(b)+367)=uint8(e)
Fn13321(m,f,8789)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(b)+356)=c
*_i32(a,uint32(b)+360)=d
*_u8(a,uint32(b)+367)=uint8(e)
bm= *(*int32)(unsafe.Add(a,_consts[75]))
Fn13321(m,bm,8790)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto C
y:ao=an
U:ap=ao+al
aq= *_i32(a,uint32(ap)+12)
if aq!=ak{ao=aq
goto U
}
bz= *_i32(a,uint32(i-20))
*_i32(a,uint32(ap)+12)=bz
goto c
A:J=r
goto e
B:ay=ax
V:az=ay+av
aA= *_i32(a,uint32(az)+12)
if aA!=au{ay=aA
goto V
}
bL= *_i32(a,uint32(k-20))
*_i32(a,uint32(az)+12)=bL
goto f
D:aD=aC
W:aE=aD-4
*(*int32)(unsafe.Add(a,_consts[77]))=aE
*_i32(a,uint32(b)+356)=c
*_i32(a,uint32(b)+360)=d
*_u8(a,uint32(b)+367)=uint8(e)
bN= *_i32(a,uint32(aE))
Fn13313(m,bN)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i32(a,uint32(b)+356)=c
*_i32(a,uint32(b)+360)=d
*_u8(a,uint32(b)+367)=uint8(e)
bP= *(*int32)(unsafe.Add(a,_consts[77]))
bQ= *_i32(a,uint32(bP))
Fn11459(m,bQ)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
aF= *(*int32)(unsafe.Add(a,_consts[77]))
if 28089080<uint32(aF){aD=aF
goto W
}
goto E
F: *_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+356)=c
*_u8(a,uint32(b)+367)=uint8(e)
Fn11415(m,aG)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto G
I:aI=int32(b9)
m.G0=b
aJ= *_i32(a,uint32(aI+4))
K= *_i32(a,uint32(aI))
aK=b+12
aL= *_i32(a,uint32(K)+4)
if aL==0{goto h
}
if aK==0{goto h
}
b4= *_i32(a,uint32(K))
if b4==aK{goto X
}
L=0
Y:if L!=0{goto Z
}
Fn14365(m,K,aJ)
a=m.M
b8=m.ExcPending
if b8!=0{goto J
}
base.Wasm_trap_unreachable()
for{}
h:base.Wasm_trap_unreachable()
for{}
X:L=aL
goto Y
Z:b5=int32(*_u8(a,uint32(b)+367))
b6= *_i32(a,uint32(b)+360)
b7= *_i32(a,uint32(b)+356)
g=b7
A=aJ
t=b5
u=b6
N=L
goto i
}
func Fn12108(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,Q,R,aK,S,aL,aM,aN,x,aO,aP,aQ,y,T,U,aR int32
var aS,aT,z,aU,aV,b,aW,A,V,f,W,aX,X,aY,aZ,a0 int32
var o,a1,a2,a3,a4,Y,a5,i,Z,aa,a6,B,a7,C,p,a8 int32
var ab,a9,ba,bb,q,bc,bd,be,bf,ac,bg,D,bh,ad,bi,bj int32
var bk,E,bl,F,bm,bn,ae,af,ag,ah,bo,bp,G,bq,ai,c int32
var aj,ak,e,d,al,br,bs,r,j,bt,am,s,g,an,t,bu int32
var ao,h,ap,bv,aq,bw,bx,by,u,bz,bA,bB,bC,ar,as,bD int32
var at,bE,bF,bG,H,bH,bI,au,I,av,bJ,bK,k,aw,ax,bL int32
var bM,ay,bN,bO,bP,J,bQ,bR,az,aA,bS,aB,bT,bU,bV,K int32
var bW,aC,bX,bY,aD,aE,aF,L,aG,v,bZ,N,b0,b1,aH,O int32
var b2,aI,b3,b4,b5,P,b6,b7,b8,l,aJ,b9,ca,w int32
var cb,cc int64
n=0
Q= *_i32(a,uint32(l0)+12)
if Q==n{w=n
goto c
}
R= *_i32(a,uint32(l0)+24)
if R&2097152!=0{goto o
}
y=Q
T=R
p:if T&4194304!=0{goto q
}
b=y
r:aW=int32(*_u8(a,uint32(b)))
if aW==1{w=n
goto c
}
A= *_i32(a,uint32(l0)+24)
if A&1048576!=0{i=A
goto h
}
V= *_i32(a,uint32(b)+60)
if V==0{i=A
goto h
}
f=l0+57
W=V
s:aX=int32(*_u8(a,uint32(f)))
if aX!=0{goto t
}
u:Y=W-1
if Y!=0{f=f+16
W=Y
goto s
}
a5= *_i32(a,uint32(l0)+24)
i=a5
h:if i&524288==0{D=i
goto i
}
Z= *_i32(a,uint32(l0)+28)
aa= *_i32(a,uint32(b)+20)
if Z==aa{D=i
goto i
}
a6= *_i32(a,uint32(b)+60)
B=4
a7= *_i32(a,uint32(b)+44)
C=0
v:p=C+(l0+a6<<(uint(B)%32)+a7<<(uint(B)%32))
a8=int32(*_u8(a,uint32(p+57)))
if a8!=0{goto w
}
x:ac=C+16
if(Z-aa)<<(uint(B)%32)!=ac{C=ac
goto v
}
bg= *_i32(a,uint32(l0)+24)
D=bg
i:if D&134217728!=0{goto y
}
z:F= *_i32(a,uint32(l0))
bm=int32(*_u8(a,uint32(F)+24))
if bm==149{goto A
}
ae=F
B:af= *_i32(a,uint32(b)+68)
ag=ae-af
ah=base.I32_div_s(ag,int32(28))
if l1!=0{goto C
}
aD=af
aE=F
D:if aD==aE{goto d
}
aF= *_i32(a,uint32(b)+88)
if aF==0{goto d
}
L=8
aG=0
v=aF
E:bZ= *_i32(a,uint32(b)+96)
N=bZ+L
b0= *_i32(a,uint32(N-4))
if uint32(ah)<uint32(b0){goto d
}
b1= *_i32(a,uint32(N))
if uint32(b1)<=uint32(ah){l=v
goto e
}
aH= *_i32(a,uint32(N-8))
if aH&6!=0{l=v
goto e
}
O=l0+aH&-8
b2=int32(*_u8(a,uint32(O)+9))
if b2==0{l=v
goto e
}
aI= *_i32(a,uint32(l2))
b3= *_i32(a,uint32(l2)+4)
if aI==b3{goto F
}
P=aI
G:cc= *_i64(a,uint32(O))
b6= *_i32(a,uint32(O)+8)
*_i32(a,uint32(P)+8)=b6
*_i64(a,uint32(P))=cc
b7= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=b7+16
b8= *_i32(a,uint32(b)+88)
l=b8
e:aJ=aG+1
if uint32(aJ)<uint32(l){L=L+12
aG=aJ
v=l
goto E
}
d:b9=int32(*_u8(a,uint32(l0)+26))
if b9&16==0{w=n
goto c
}
ca= *_i32(a,uint32(l0)+36)
w=ca
c:return w
o:aK= *_i32(a,uint32(l0)+16)
S= *_i32(a,uint32(l2))
aL= *_i32(a,uint32(l2)+4)
if S==aL{goto H
}
x=S
I: *_i32(a,uint32(x)+8)=776
*_i32(a,uint32(x))=aK
aO= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=aO+16
aP= *_i32(a,uint32(l0)+12)
aQ= *_i32(a,uint32(l0)+24)
y=aP
T=aQ
goto p
H:Fn13218(m,l2)
a=m.M
aM=m.ExcPending
if aM==0{aN= *_i32(a,uint32(l2))
x=aN
goto I
}
a:return 0
q:U= *_i32(a,uint32(l2))
aR= *_i32(a,uint32(l2)+4)
if U==aR{goto J
}
z=U
K: *_i32(a,uint32(z)+8)=776
*_i32(a,uint32(z))=y-48
aU= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=aU+16
aV= *_i32(a,uint32(l0)+12)
b=aV
goto r
J:Fn13218(m,l2)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(l2))
z=aT
goto K
t:X= *_i32(a,uint32(l2))
aY= *_i32(a,uint32(l2)+4)
if X==aY{goto L
}
o=X
M:a1= *_i32(a,uint32(f-5))
a2= *_i32(a,uint32(f-9))
a3= *_i32(a,uint32(f-1))
*_i32(a,uint32(o)+8)=a3
*_i32(a,uint32(o)+4)=a1
*_i32(a,uint32(o))=a2
a4= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=a4+16
goto u
L:Fn13218(m,l2)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(l2))
o=a0
goto M
w:ab= *_i32(a,uint32(l2))
a9= *_i32(a,uint32(l2)+4)
if ab==a9{goto N
}
q=ab
O:bc= *_i32(a,uint32(p+48))
bd= *_i32(a,uint32(p+52))
be= *_i32(a,uint32(p+56))
*_i32(a,uint32(q)+8)=be
*_i32(a,uint32(q)+4)=bd
*_i32(a,uint32(q))=bc
bf= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=bf+16
goto x
N:Fn13218(m,l2)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(l2))
q=bb
goto O
y:bh= *_i32(a,uint32(l0)+44)
ad= *_i32(a,uint32(l2))
bi= *_i32(a,uint32(l2)+4)
if ad==bi{goto P
}
E=ad
Q: *_i32(a,uint32(E)+8)=775
*_i32(a,uint32(E))=bh
bl= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=bl+16
goto z
P:Fn13218(m,l2)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(l2))
E=bk
goto Q
A:bn= *(*int32)(unsafe.Add(a,_consts[80]))
ae=bn
goto B
C:bo= *_i32(a,uint32(l0)+12)
bp= *_i32(a,uint32(bo)+68)
G=bp+ag
bq=int32(*_u8(a,uint32(G)+24))
switch bq-59{case 0,2,9,10,53,54,59,69:goto R
default:ai=G
}
S:c=l1
aj=ai
T:ak= *_i32(a,uint32(c)+28)
e=aj
d=0
j:al=int32(*_u8(a,uint32(e+24)))
switch al-50{case 0,15,16,17,56,66,67,70,135:goto U
default:r=d
case 9,11,18,19,62,63,68,78:goto V
case 10,79,80,81,152,162:goto W
case 69,115,149:goto X
}
f:e=e-28
d=r
goto j
R:ai=G-28
goto S
Y:bX= *_i32(a,uint32(l0))
bY= *_i32(a,uint32(b)+68)
aD=bY
aE=bX
goto D
b:bt= *_i32(a,uint32(c)+32)
if bt==0{ao=e
goto k
}
am=al
s=e-28
g=0
Z:an=am&255
switch an-59{case 0,2,9,10,53,54,59,69:goto aa
case 1,70,71,72:goto l
case 3,4,5,6,7,8,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,55,56,57,58,60,61,62,63,64,65,66,67,68:t=g
goto g
default:}
switch an-202{case 0,10:goto l
default:t=g
}
g:bu=int32(*_u8(a,uint32(s+24)))
am=bu
s=s-28
g=t
goto Z
ab:j=0
goto b
W:r=d+1
goto f
X:if d!=0{r=d
goto f
}
j=ak
goto b
U:if d!=0{r=d
goto f
}
br=int32(*_u8(a,uint32(e+26)))
if br==1{j=ak
goto b
}
bs= *_i32(a,uint32(e+8))
j=bs
goto b
V:if d==0{goto ab
}
e=e-28
d=d-1
goto j
k:if j!=0{goto ac
}
ad:as= *_i32(a,uint32(c)+24)
if as&2097152!=0{goto ae
}
au=as
af:if au&134217728==0{goto m
}
I= *_i32(a,uint32(c)+44)
av= *_i32(a,uint32(I)+20)
if av==0{goto m
}
bJ= *_i32(a,uint32(I)+8)
bK= *_i32(a,uint32(I)+16)
k=bK
aw=av
ag:ax=k+8
bL=int32(*_u8(a,uint32(ax)))
if bL==0{goto n
}
bM=int32(*_u8(a,uint32(k+9)))
if bM==0{goto n
}
ay= *_i32(a,uint32(l2))
bN= *_i32(a,uint32(l2)+4)
if ay==bN{goto ah
}
J=ay
ai:cb= *_i64(a,uint32(k))
bQ= *_i32(a,uint32(ax))
*_i32(a,uint32(J)+8)=bQ
*_i64(a,uint32(J))=cb
bR= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=bR+16
n:az=aw-1
if az!=0{k=k+(32-bJ<<2&16)
aw=az
goto ag
}
m:aA= *_i32(a,uint32(c)+12)
bS=int32(*_u8(a,uint32(aA)+6))
if bS&64!=0{goto aj
}
ak:aC= *_i32(a,uint32(c)+32)
if aC!=0{c=aC
aj=ao
goto T
}
goto Y
aa:if g==0{ao=s
goto k
}
t=g-1
goto g
l:t=g+1
goto g
ac:h=c+57
ap=j
al:bv=int32(*_u8(a,uint32(h)))
if bv!=0{goto am
}
an:ar=ap-1
if ar!=0{h=h+16
ap=ar
goto al
}
goto ad
am:aq= *_i32(a,uint32(l2))
bw= *_i32(a,uint32(l2)+4)
if aq==bw{goto ao
}
u=aq
ap:bz= *_i32(a,uint32(h-5))
bA= *_i32(a,uint32(h-9))
bB= *_i32(a,uint32(h-1))
*_i32(a,uint32(u)+8)=bB
*_i32(a,uint32(u)+4)=bz
*_i32(a,uint32(u))=bA
bC= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=bC+16
goto an
ao:Fn13218(m,l2)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(l2))
u=by
goto ap
ae:bD= *_i32(a,uint32(c)+16)
at= *_i32(a,uint32(l2))
bE= *_i32(a,uint32(l2)+4)
if at==bE{goto aq
}
H=at
ar: *_i32(a,uint32(H)+8)=776
*_i32(a,uint32(H))=bD
bH= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=bH+16
bI= *_i32(a,uint32(c)+24)
au=bI
goto af
aq:Fn13218(m,l2)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(l2))
H=bG
goto ar
ah:Fn13218(m,l2)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(l2))
J=bP
goto ai
aj:aB= *_i32(a,uint32(l2))
bT= *_i32(a,uint32(l2)+4)
if aB==bT{goto as
}
K=aB
at: *_i32(a,uint32(K)+8)=776
*_i32(a,uint32(K))=aA-48
bW= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=bW+16
goto ak
as:Fn13218(m,l2)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV= *_i32(a,uint32(l2))
K=bV
goto at
F:Fn13218(m,l2)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5= *_i32(a,uint32(l2))
P=b5
goto G
}
func Fn14187(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var P,a7,b,Q,a8,a9,ba,bb,bc,bd,R,be,bf,v,S,T int32
var bg,bh,bi,U,V,W,X,bj,Y,Z,e,aa,f,w,ab,bk int32
var bl,ac,c,bm,ad,bn,bo,ae,af,bp,bq,ag,x,ah,ai,br int32
var aj,bs,bt,ak,bu,bv,bw,bx,al,am,by,bz,an,bA,bB,bC int32
var ao,bD,bE,ap,aq,bF,ar,g,i,as,bG,bH,bI,bJ,bK,bL int32
var y,bM,at,au,av,bN,bO,aw,ax,bP,bQ,bR,h,j,k,q int32
var ay,az,z,l,A,B,aA,aB,C,n,r,aC,D,o,E,F int32
var aD,d,aE,bS,aF,aG,bT,bU,aH,bV,bW,s,t,bX,aI,G int32
var p,H,I,aJ,aK,J,aL,bY,bZ,aM,b0,b1,K,b2,b3,b4 int32
var aN,u,b5,L,aO,b6,aP,b7,b8,b9,ca,cb,aQ,aR,cc,cd int32
var ce,cf int32
var cg,ch,ci,aS,cj,aT,ck,cl,cm,aU,aV,aW,aX,aY,aZ,a0 int64
var a1,a2,a3,a4,a5,N,O,a6,cn,co,cp,cq,cr,cs,ct,cu int64
var cv,cw int64
P=0
a7=m.G0
b=a7-672
m.G0=b
cg= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+40)=cg
ch= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+32)=ch
*_i32(a,uint32(b)+40)=P
ci= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(b)+24)=ci
aS= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+16)=aS
*_i32(a,uint32(b)+24)=P
if base.I32_wrap_i64(aS)!=0{goto n
}
o:Fn14189(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:Fn14151(m)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:ct= *_i64(a,uint32(l0)+8)
cu= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+8)=cu
cv= *_i64(a,uint32(l0))
cw= *_i64(a,uint32(b))
*_i64(a,uint32(l0))=cw
*_i64(a,uint32(b))=cv
*_i64(a,uint32(b)+8)=ct
Fn31597(m,b)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
m.G0=b+672
return
e:aQ=0
*_i32(a,uint32(b)+600)=aQ
*_i64(a,uint32(b)+592)=1
*_i32(a,uint32(b)+88)=aQ
*_i64(a,uint32(b)+80)=12884901889
*_i32(a,uint32(b)+92)=b+592
aR=Fn31601(m,b+80,b)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if aR==0{goto c
}
if aR!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:Fn14154(m,w,0,c,b+16)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
al= *_i32(a,uint32(b))
if 76695843<=al{goto b
}
am=Fn31610(m,b+80,al)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if am!=0{goto p
}
an=Fn31601(m,b,b+80)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if an!=0{goto q
}
if 2<=uint32(f){goto r
}
au=1
s:av=Fn31610(m,b+48,8)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if av!=0{goto t
}
aw=0
*_i32(a,uint32(b)+668)=aw
*_i64(a,uint32(b)+660)=1
*_i32(a,uint32(b)+652)=aw
*_i64(a,uint32(b)+644)=12884901889
*_i32(a,uint32(b)+656)=b+660
ax=Fn31601(m,b+644,b+48)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if ax!=0{goto u
}
if 0<e{goto v
}
w:u=b+48
cp= *_i64(a,uint32(b)+8)
cq= *_i64(a,uint32(u)+8)
*_i64(a,uint32(b)+8)=cq
cr= *_i64(a,uint32(b))
cs= *_i64(a,uint32(u))
*_i64(a,uint32(b))=cs
*_i64(a,uint32(u))=cr
*_i64(a,uint32(u)+8)=cp
Fn31597(m,b+48)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
L=b+80
aO=au
x:Fn31597(m,L)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
aP=aO-1
if aP!=0{L=L+16
aO=aP
goto x
}
Fn31597(m,w)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn31597(m,b- -64)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
Fn31597(m,ac)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
Fn31597(m,c)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto c
y:Fn14149(m,9722699)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:R= *_i32(a,uint32(b)+16)
if R==1{goto z
}
bi= *_i32(a,uint32(b)+32)
if bi==0{goto e
}
if R<256{goto h
}
U=b+32
V= *_i32(a,uint32(U))
if V==0{goto A
}
W=V-1
X=W*28
bj= *_i32(a,uint32(U)+12)
Y= *_i32(a,uint32(bj+W<<2))
if Y!=0{goto B
}
Z=X
C:e=Z
D:if e<24{f=1
goto d
}
if uint32(e)<80{f=3
goto d
}
if uint32(e)<700{f=4
goto d
}
if uint32(e)<2000{goto E
}
aa=6
F:f=aa
d: *_i32(a,uint32(b)+592)=b+16
w=b+596
ab=Fn31610(m,w,8)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if ab!=0{goto G
}
ac=b+612
c=b+628
Fn14153(m,ac,c)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
ad=Fn31610(m,b- -64,8)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if ad!=0{goto H
}
ae=0
*_i32(a,uint32(b)+652)=ae
*_i64(a,uint32(b)+644)=1
*_i32(a,uint32(b)+88)=ae
*_i64(a,uint32(b)+80)=12884901889
*_i32(a,uint32(b)+92)=b+644
af=Fn31601(m,b+80,c)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if af!=0{goto I
}
ag= *_i32(a,uint32(b)+628)
if ag==0{goto J
}
cj=int64(*_i32(a,uint32(b)+16))
aT=cj*56
ck=base.I64_div_u_s(aT,int64(28))
if uint64(base.I64_extend_i32_s(ag)+ck-76695842)<=18446744073632855772{goto b
}
aj=Fn31619(m,c,base.I32_wrap_i64(aT),c)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if aj==0{goto f
}
if aj!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
K:Fn14159(m,b,l1,b+16)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto g
n:Q=Fn31610(m,b,8)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if Q!=0{goto L
}
a9= *_i32(a,uint32(l2)+8)
if a9!=1{goto K
}
ba=Fn14188(m,b,l1,l3)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba!=0{goto g
}
goto o
a:return
L:if Q== -2{goto y
}
goto b
h:ak=Fn31606(m,b,b+32,b+16,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if ak==0{goto c
}
if ak!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
z:be= *_i32(a,uint32(b)+28)
bf= *_i32(a,uint32(be))
if bf==1{goto M
}
bh= *_i32(a,uint32(b)+32)
if bh!=0{goto h
}
goto e
M:v=0
*_i32(a,uint32(b))=v
*_i32(a,uint32(b)+8)=v
S= *_i32(a,uint32(b)+4)
if S<=v{goto i
}
T=S<<2
if T==0{goto i
}
bg= *_i32(a,uint32(b)+12)
base.MemoryFill(m,bg,int32(0),T)
i:goto c
A:e=0
goto D
B:Z=X-base.I32_clz(Y)+32
goto C
E:aa=5
goto F
G:if ab!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
H:if ad!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
I:if af!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
J:x=0
*_i32(a,uint32(c))=x
*_i32(a,uint32(c)+8)=x
ah= *_i32(a,uint32(c)+4)
if ah<=x{goto j
}
ai=ah<<2
if ai==0{goto j
}
br= *_i32(a,uint32(c)+12)
base.MemoryFill(m,br,int32(0),ai)
j:goto f
p:if am!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
q:if an!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
N:if y!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
r:bC= *_i32(a,uint32(b))
if 38347922<=bC{goto b
}
ao=Fn31622(m,b,b- -64)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if ao!=0{goto O
}
ap=1
aq=ap<<(uint(f-ap)%32)
Fn14190(m,b- -64,b+592)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
ar=1
g=b+80
P:i=g+16
as=Fn31610(m,i,8)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if as!=0{goto Q
}
cl=int64(*_i32(a,uint32(b)+64))
cm=int64(*_i32(a,uint32(g)))
if 76695843<=cl+cm{goto b
}
if b- -64==g{goto R
}
bK=Fn31618(m,g,b- -64,i)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
y=bK
S:if y!=0{goto N
}
Fn14190(m,i,b+592)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
at=ar+1
if aq!=at{ar=at
g=i
goto P
}
au=aq
goto s
O:if ao!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
Q:if as!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
R:bI=Fn31622(m,g,i)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
y=bI
goto S
t:if av!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
u:if ax!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
v:bR= *_i32(a,uint32(b)+32)
h=bR
j=e
T:k=j-1
q=base.I32_div_u_s(k,int32(28))
if h<=q{d=k
goto k
}
ay= *_i32(a,uint32(b)+44)
az=k-q*28
z=q+1
l=0-az
A=ay+q<<2
aU=0
B=az
U:aV=int64(*_u32(a,uint32(A)))
if l<0{goto V
}
aW=aV<<(uint(base.I64_extend_i32_u(l))%64)
W:aX=aW|aU
if l<=35{goto X
}
Y:if aX&1==0{d=k
goto k
}
aB=k-f
C=aB|aB>>31
l:n=C+1
r=base.I32_div_u_s(n,int32(28))
if h<=r{C=n
goto l
}
aC=n-r*28
D=r+1
o=0-aC
E=ay+r<<2
aY=0
F=aC
Z:aZ=int64(*_u32(a,uint32(E)))
if o<0{goto aa
}
a0=aZ<<(uint(base.I64_extend_i32_u(o))%64)
ab:a1=a0|aY
if o<=35{goto ac
}
ad:if a1&1==0{C=n
goto l
}
d=n
k:if d<j{goto ae
}
s=h
af:a2=0
t=base.I32_div_u_s(d,int32(28))
if s<=t{O=a2
goto m
}
bX= *_i32(a,uint32(b)+44)
aI=d-t*28
G=t+1
p=0-aI
H=bX+t<<2
a3=a2
I=aI
ag:a4=int64(*_u32(a,uint32(H)))
if p<0{goto ah
}
a5=a4<<(uint(base.I64_extend_i32_u(p))%64)
ai:N=a5|a3
if 35<p{O=N
goto m
}
aJ=28
if G<s{G=G+1
p=p+aJ
H=H+4
a3=N
I=I-aJ
goto ag
}
O=N
m:a6= -1
aK=base.I32_wrap_i64(O&(a6<<(uint(base.I64_extend_i32_u(j-d))%64)^a6))
if aK!=0{goto aj
}
aN=s
ak:if 0<d{h=aN
j=d
goto T
}
goto w
V:aW=int64(uint64(aV)>>(uint(base.I64_extend_i32_u(B))%64))
goto W
X:aA=28
if z<h{z=z+1
l=l+aA
A=A+4
aU=aX
B=B-aA
goto U
}
goto Y
aa:a0=int64(uint64(aZ)>>(uint(base.I64_extend_i32_u(F))%64))
goto ab
ac:aD=28
if D<h{D=D+1
o=o+aD
E=E+4
aY=a1
F=F-aD
goto Z
}
goto ad
ae:aE=j
al:bS= *_i32(a,uint32(b)+48)
if 38347922<=bS{goto b
}
aF=b+48
aG=Fn31622(m,aF,aF)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if aG==0{goto am
}
if aG!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
an:bW= *_i32(a,uint32(b)+32)
s=bW
goto af
am:Fn14190(m,b+48,b+592)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
aH=aE-1
if aH<=d{goto an
}
aE=aH
goto al
ah:a5=int64(uint64(a4)>>(uint(base.I64_extend_i32_u(I))%64))
goto ai
aj:J=b+80+aK<<3&-16
cn=int64(*_i32(a,uint32(J)))
co=int64(*_i32(a,uint32(b)+48))
if 76695843<=cn+co{goto b
}
if J==b+48{goto ao
}
aM=b+48
b0=Fn31618(m,aM,J,aM)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
K=b0
ap:if K!=0{goto aq
}
Fn14190(m,b+48,b+592)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *_i32(a,uint32(b)+32)
aN=b4
goto ak
ao:aL=b+48
bY=Fn31622(m,aL,aL)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
K=bY
goto ap
aq:if K!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn15660(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var bE,bF,bG,k,bH,bI,as,at,au,b,v,l,D,e,E,c int32
var F,bJ,q,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW int32
var P,av,W,X,bX,aw,ax,ay,az,aA,bY,bZ,aB,b0,b1,b2 int32
var b3,aC,b4,b5,b6,b7,b8,b9,Y,ca,cb,cc,cd,o,w,G int32
var Q,ce,R,cf,cg,ch,Z,S,ci,cj,aD,z,ck,H,I,aa int32
var aE,J,K,ab,aF,aG,ac,ad,cl,i,aH,ae,af,cm,cn,aI int32
var co,aJ,aK,aL,aM,ag,aN,ah,ai,cp,cq,aO,cr,aP,aQ,aR int32
var aS,aj,aT,ak,al,cs,ct,aU,cu,aV,aW,aX,aY,aZ,cv,a0 int32
var T,L,cw,cx,a1,p,x,am,cy,cz,cA,cB,cC,A,cD,cE int32
var U,cF,cG,cH,cI,a2,y,r,a3,an,a4,a5,B,a6,a7,n int32
var g,j,cJ,cK,a8,a9,cL,cM,cN,cO,cP,cQ,cR,ba,ao,cS int32
var bb,bc,cT,bd,be,cU,cV,N,bf,cW,cX,cY,cZ,c0,c1,c2 int32
var c3,c4,c5,c6,c7,c8,bg,c9,da,db,dc,dd,de,df,dg,dh int32
var bh,bi,di,dj,dk,dl,dm,dn,do,dp,dq,bj,dr,bk,bl,ds int32
var dt,du,dv,dw,dx,bm,dy,dz,bn,dA,dB,dC,dD,dE,dF,dG int32
var dH,dI,dJ,dK,dL,bo,dM,bp,ap,dN,dO,aq,bq,dP,dQ,dR int32
var dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4,d5,d6,d7 int32
var d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,ek,el,br,em int32
var en,d,f,bs,h,O,V,eo,ep,eq,bt,er,es,s,et,C int32
var eu,bu,ev,ew,bv,ex,ey,ez,bw,t,u,eA,eB,bx,by,eC int32
var eD,eE,eF,eG,eH,eI,eJ,eK,eL,bz,bA,bB,eM,eN,eO,bC int32
var ar,bD int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bK,bN,bQ,bV,bY,b2,b5,cJ,cL,cN,cQ,cX,c0,c2,c7,db
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=de,dg,di,dk,dn,dp,dt,dv,dB,dD,dG,dK,dQ,dU,dX,dZ
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=d2,d5,d8,eb,ed,ef,ei,ek,em,ep,ey,eA,eC,eE,eH,eJ
_=eN
bE=m.G0
bF=m.G4
if bE-bF<65536{goto w
}
bG=m.G0
k=bG-32
m.G0=k
Fn15344(m)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if l0==0{goto h
}
if l1==0{goto h
}
bI= *_i32(a,uint32(l1)+20)
as=l1
at=bI
au=0
x:v=as
D=at
E=au
F=0
b=v
l=D
e=E
c=F
k:bJ= *_i32(a,uint32(b)+4)
switch bJ-1{case 0:goto y
case 1:goto z
case 2:goto A
case 3:goto B
case 4:goto C
default:d=e
f=c
case 6:goto D
case 7:goto E
case 8,12:goto F
}
b:if l1==b{goto h
}
bs= *_i32(a,uint32(b)+24)
if bs!=0{v=bs
E=d
F=f
b=v
e=E
c=F
goto k
}
h=l
O=d
G:V= *_i32(a,uint32(h)+20)
eo= *_i32(a,uint32(h)+4)
switch eo-9{case 0,4:goto H
default:}
if l3==0{goto o
}
bt=0
er= *_i32(a,uint32(h)+36)
if er!=0{t=bt
u=bt
goto e
}
es= *_i32(a,uint32(h)+8)
s=Fn15632(m,es)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if s==0{goto o
}
C=1
eu=int32(*_u8(a,uint32(s)+10))
if eu!=0{t=C
u=s
goto e
}
bu= *_i32(a,uint32(h)+16)
ev= *_i32(a,uint32(bu)+4)
switch ev-3{case 0,2:t=C
u=s
goto e
default:}
ew= *_i32(a,uint32(h)+12)
if base.B2i32(bu==ew)&base.B2i32(h!=O)!=0{t=C
u=s
goto e
}
bv= *_i32(a,uint32(h)+8)
if bv==0{t=C
u=s
goto e
}
ex=int32(*_u8(a,uint32(bv)))
if ex==112{t=C
u=s
goto e
}
ey=Fn15539(m,l0,1,9843598)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
t=C
u=s
e:eA=Fn15539(m,l0,2,9437774)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
bx= *_i32(a,uint32(h)+36)
if bx==0{goto p
}
by= *_i32(a,uint32(bx)+12)
if by==0{goto p
}
eC=Fn15573(m,l0,by)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
eE=Fn15539(m,l0,1,9362624)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
p:eG= *_i32(a,uint32(h)+8)
eH=Fn15573(m,l0,eG)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
eJ=Fn15539(m,l0,1,9358281)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
if t==0{goto d
}
eL=int32(*_u8(a,uint32(u)+10))
if eL!=0{goto d
}
bz= *_i32(a,uint32(h)+24)
if bz==0{goto d
}
bA= *_i32(a,uint32(bz)+4)
if bA==3{goto d
}
if bA==5{goto d
}
if V==0{goto d
}
bB= *_i32(a,uint32(V)+8)
if bB==0{goto d
}
eM=int32(*_u8(a,uint32(bB)))
if eM==112{goto d
}
eN=Fn15539(m,l0,1,9843598)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
d:if h!=O{goto I
}
bC=0
J:ar=bC
K:if l1==h{goto h
}
bD= *_i32(a,uint32(h)+24)
if bD==0{h=V
O=ar
goto G
}
as=bD
at=V
au=ar
goto x
w:base.Wasm_trap_unreachable()
for{}
a:return
h:m.G0=k+32
return
B:br= *_i32(a,uint32(b)+40)
if br==0{d=e
f=c
goto b
}
em=Fn15573(m,l0,br)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
d=e
f=c
goto b
C:ef=Fn15539(m,l0,1,9582293)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
eh= *_i32(a,uint32(b)+8)
ei=Fn15573(m,l0,eh)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek=Fn15539(m,l0,1,9360477)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
d=e
f=c
goto b
D:d1= *_i32(a,uint32(b)+8)
if d1==0{d=e
f=c
goto b
}
d2=Fn15539(m,l0,2,9335456)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
d4= *_i32(a,uint32(b)+8)
d5=Fn15573(m,l0,d4)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
d7= *_i32(a,uint32(b)+40)
if d7!=0{goto L
}
M:ed=Fn15539(m,l0,1,9358281)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
d=e
f=c
goto b
E:dT= *_i32(a,uint32(b)+40)
if dT==0{d=e
f=c
goto b
}
dU=Fn15539(m,l0,4,9510581)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
dW= *_i32(a,uint32(b)+40)
dX=Fn15573(m,l0,dW)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
dZ=Fn15539(m,l0,3,9357934)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
d=e
f=c
goto b
A:aq= *_i32(a,uint32(b)+40)
if aq==0{d=e
f=c
goto b
}
bq=0
dP= *_i32(a,uint32(b)+8)
if base.B2i32(c==bq)&base.B2i32(dP!=24056021)==bq{goto N
}
Fn15538(m,l0,aq,-1,4)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
d=e
f=0
goto b
z:Fn15661(m,l0,b)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
d=e
f=c
goto b
y:b7= *_i32(a,uint32(b)+20)
if b7==l{goto q
}
b8= *_i32(a,uint32(b)+12)
if b8==0{goto q
}
Fn15660(m,l0,b,l2,l3)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
d=e
f=c
goto b
F:q= *_i32(a,uint32(b)+44)
if q!=0{goto O
}
P:aC= *_i32(a,uint32(b)+12)
if aC!=0{goto Q
}
b5=Fn15539(m,l0,1,9843598)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
d=e
f=c
goto b
O:bK=Fn15539(m,l0,10,9609053)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *_i32(a,uint32(q)+8)
bN=Fn15573(m,l0,bM)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(q)+52)
if bP!=0{goto R
}
P= *_i32(a,uint32(q)+56)
if P==0{goto l
}
av=8524458
if P!=av{goto S
}
T:az=0
U:aA=az
V:if aA==0{goto l
}
bY=Fn15539(m,l0,8,9608263)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
aB=q+56
W:b0= *_i32(a,uint32(aB))
Fn15574(m,l0,b0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
l:b2=Fn15539(m,l0,2,9791110)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto P
R:bQ=Fn15539(m,l0,8,9609296)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(q)+52)
Fn15574(m,l0,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *_i32(a,uint32(q)+56)
if bU==0{goto l
}
bV=Fn15539(m,l0,1,9718121)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
aB=q+56
goto W
S:if P==0{goto X
}
W=P
X=av
Y:bX=int32(*_u8(a,uint32(W)))
aw=int32(*_u8(a,uint32(X)))
ax=bX-aw
if ax!=0{az=ax
goto U
}
ay=1
if aw!=0{W=W+ay
X=X+ay
goto Y
}
goto T
X:aA= -1
goto V
Q:b4= *_i32(a,uint32(b)+20)
if b4==l{v=aC
D=b
b=v
l=D
goto k
}
d=e
f=c
goto b
q:Y=0
ca= *_i32(a,uint32(b)+36)
if ca==Y{goto Z
}
o=Y
aa:w=1
if l2==0{n=Y
g=e
j=w
goto c
}
G=k+12
Q=0
ce=m.G0
R=ce-16
m.G0=R
cf= *_i32(a,uint32(b)+4)
if cf!=1{i=Q
goto i
}
cg= *_i32(a,uint32(b)+8)
ch=Fn15584(m,cg,9141379)
a=m.M
if ch!=0{i=Q
goto i
}
Z=Fn15657(m,b,R+12)
a=m.M
if Z==0{i=Q
goto i
}
S= *_i32(a,uint32(Z)+12)
if S==0{goto m
}
ci= *_i32(a,uint32(S)+4)
if ci!=3{goto m
}
cj= *_i32(a,uint32(S)+24)
if cj!=0{goto m
}
aD= *_i32(a,uint32(S)+40)
if aD!=0{z=aD
goto ab
}
m:z=9844351
ab:ck= *_i32(a,uint32(R)+12)
if ck==0{goto ac
}
cl=Fn15655(m,z,k+20)
a=m.M
if cl==0{i=Q
goto i
}
ad: *_i32(a,uint32(G)+4)=z
*_i32(a,uint32(G))=Z
i=1
i:m.G0=R+16
aH=9259183
if l2!=aH{goto ae
}
af:aL=0
ag:aM=aL
ah:if aM==0{n=i
g=e
j=w
goto c
}
ag= *_i32(a,uint32(b)+8)
aN=9090332
if ag!=aN{goto ai
}
aj:aR=0
ak:aS=aR
al:if aS!=0{n=i
g=e
j=w
goto c
}
if l==0{n=i
g=e
j=w
goto c
}
aj= *_i32(a,uint32(l)+8)
aT=8792282
if aj!=aT{goto am
}
an:aX=0
ao:aY=aX
ap:if aY!=0{n=i
g=e
j=w
goto c
}
aZ= *_i32(a,uint32(l)+20)
if aZ==0{n=i
g=e
j=w
goto c
}
cv= *_i32(a,uint32(aZ)+20)
if cv|e!=0{n=i
g=e
j=w
goto c
}
a0= *_i32(a,uint32(b)+12)
if a0==0{goto aq
}
T=a0
ar:L=0
cw= *_i32(a,uint32(T)+8)
cx=Fn15584(m,cw,9141379)
a=m.M
if cx!=0{B=L
goto j
}
a1= *_i32(a,uint32(T)+44)
if a1==0{B=L
goto j
}
p=a1
x=L
am=L
as:cy= *_i32(a,uint32(p)+36)
if cy!=0{y=x
r=am
goto f
}
cz= *_i32(a,uint32(p)+8)
cA=Fn15584(m,cz,8506380)
a=m.M
if cA==0{goto at
}
cB= *_i32(a,uint32(p)+8)
cC=Fn15584(m,cB,8483064)
a=m.M
if cC!=0{goto au
}
A=p
av:cD= *_i32(a,uint32(p)+8)
cE=Fn15584(m,cD,8438028)
a=m.M
if cE!=0{y=x
r=A
goto f
}
U= *_i32(a,uint32(p)+12)
if U==0{y=x
r=A
goto f
}
cF= *_i32(a,uint32(U)+4)
if cF!=3{y=x
r=A
goto f
}
cG= *_i32(a,uint32(U)+24)
if cG!=0{y=x
r=A
goto f
}
cH= *_i32(a,uint32(U)+40)
cI=Fn15584(m,cH,8924402)
a=m.M
if cI!=0{goto aw
}
a2=1
ax:y=a2
r=A
f:a3= *_i32(a,uint32(p)+24)
if a3!=0{p=a3
x=y
am=r
goto as
}
an=0
if y==an{B=an
goto j
}
if r==0{B=an
goto j
}
a4=1
a5=r
ay: *_i32(a,uint32(k+8))=a4
B=a5
j:a6=base.B2i32(B!=0)
if B!=0{n=i
g=L
j=a6
goto c
}
a7= *_i32(a,uint32(T)+24)
if a7!=0{T=a7
goto ar
}
n=i
g=b
j=a6
c:cJ=Fn15539(m,l0,1,9359045)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
a8= *_i32(a,uint32(b)+36)
if a8==0{goto r
}
a9= *_i32(a,uint32(a8)+12)
if a9==0{goto r
}
cL=Fn15573(m,l0,a9)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN=Fn15539(m,l0,1,9362624)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
r:cP= *_i32(a,uint32(b)+8)
cQ=Fn15573(m,l0,cP)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
ba= *_i32(a,uint32(b)+48)
if ba!=0{goto az
}
aA:bc= *_i32(a,uint32(b)+44)
if bc!=0{goto aB
}
aC:if o!=0{goto aD
}
aE:da= *_i32(a,uint32(b)+12)
if da!=0{goto aF
}
if j==0{goto aG
}
dg=Fn15539(m,l0,3,9437773)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
aH:bh= *_i32(a,uint32(b)+36)
if bh==0{goto s
}
bi= *_i32(a,uint32(bh)+12)
if bi==0{goto s
}
di=Fn15573(m,l0,bi)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk=Fn15539(m,l0,1,9362624)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
s:dm= *_i32(a,uint32(b)+8)
dn=Fn15573(m,l0,dm)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
aI:dp=Fn15539(m,l0,1,9358281)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if l3==0{d=g
f=c
goto b
}
if o==0{d=g
f=c
goto b
}
bj= *_i32(a,uint32(b)+24)
if bj==0{d=g
f=c
goto b
}
dr=int32(*_u8(a,uint32(o)+10))
if dr!=0{d=g
f=c
goto b
}
bk= *_i32(a,uint32(bj)+4)
if bk==3{d=g
f=c
goto b
}
if bk==5{d=g
f=c
goto b
}
if l==0{d=g
f=c
goto b
}
bl= *_i32(a,uint32(l)+8)
if bl==0{d=g
f=c
goto b
}
ds=int32(*_u8(a,uint32(bl)))
if ds==112{d=g
f=c
goto b
}
dt=Fn15539(m,l0,1,9843598)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
d=g
f=c
goto b
Z:cb= *_i32(a,uint32(b)+8)
cc=Fn15632(m,cb)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
o=cc
goto aa
ac:H=Fn37997(m,z)
a=m.M
if H==0{goto aJ
}
I=0
aK:aa=int32(*_u8(a,uint32(I+z)))
if aa!=32{goto aL
}
aM:aE=I+1
if H!=aE{I=aE
goto aK
}
J=H
t:K=H
aN:ab=int32(*_u8(a,uint32(K+(z-1))))
if ab!=32{goto aO
}
aP:aF=K-1
if aF!=0{K=aF
goto aN
}
aG=J
aQ:ac=aG
ad=0
u: *_i32(a,uint32(G)+16)=H
*_i32(a,uint32(G)+12)=ad
*_i32(a,uint32(G)+8)=ac
goto ad
aJ:aG=0
goto aQ
aL:if aa==11{J=I
goto t
}
if uint32((aa-14)&255)<251{J=I
goto t
}
goto aM
aO:if ab==11{ac=J
ad=K
goto u
}
if uint32((ab-14)&255)<251{ac=J
ad=K
goto u
}
goto aP
ae:if l2==0{goto aR
}
ae=l2
af=aH
aS:cm=int32(*_u8(a,uint32(ae)))
cn=int32(*_u8(a,uint32(cm)+uint32(_consts[81])))
aI=int32(*_u8(a,uint32(af)))
co=int32(*_u8(a,uint32(aI)+uint32(_consts[81])))
aJ=cn-co
if aJ!=0{aL=aJ
goto ag
}
aK=1
if aI!=0{ae=ae+aK
af=af+aK
goto aS
}
goto af
aR:aM= -1
goto ah
ai:if ag==0{goto aT
}
ah=ag
ai=aN
aU:cp=int32(*_u8(a,uint32(ah)))
cq=int32(*_u8(a,uint32(cp)+uint32(_consts[81])))
aO=int32(*_u8(a,uint32(ai)))
cr=int32(*_u8(a,uint32(aO)+uint32(_consts[81])))
aP=cq-cr
if aP!=0{aR=aP
goto ak
}
aQ=1
if aO!=0{ah=ah+aQ
ai=ai+aQ
goto aU
}
goto aj
aT:aS= -1
goto al
am:if aj==0{goto aV
}
ak=aj
al=aT
aW:cs=int32(*_u8(a,uint32(ak)))
ct=int32(*_u8(a,uint32(cs)+uint32(_consts[81])))
aU=int32(*_u8(a,uint32(al)))
cu=int32(*_u8(a,uint32(aU)+uint32(_consts[81])))
aV=ct-cu
if aV!=0{aX=aV
goto ao
}
aW=1
if aU!=0{ak=ak+aW
al=al+aW
goto aW
}
goto an
aV:aY= -1
goto ap
aq:n=i
g=b
j=0
goto c
at:a4=0
a5=p
goto ay
au:A=am
goto av
aw:a2=x
goto ax
az:ao=ba
aX:Fn15663(m,l0,ao,0)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
bb= *_i32(a,uint32(ao))
if bb!=0{ao=bb
goto aX
}
goto aA
aB:cT= *_i32(a,uint32(k)+28)
bd= *_i32(a,uint32(k)+24)
be= *_i32(a,uint32(k)+16)
cU= *_i32(a,uint32(k)+20)
cV= *_i32(a,uint32(k)+12)
N=bc
aY:if N==cV{goto aZ
}
bf=0
a0:if bf==0{goto a1
}
cX=Fn15539(m,l0,1,9718121)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
cZ= *_i32(a,uint32(N)+8)
c0=Fn15573(m,l0,cZ)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2=Fn15539(m,l0,2,9597001)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
Fn15538(m,l0,be,cU,5)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
Fn15538(m,l0,l2,-1,5)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
Fn15538(m,l0,be+bd,cT-bd,5)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
c7=Fn15539(m,l0,1,9599225)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
a2:bg= *_i32(a,uint32(N)+24)
if bg!=0{N=bg
goto aY
}
goto aC
aZ:bf=n
goto a0
a1:Fn15661(m,l0,N)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
goto a2
aF:dv=Fn15539(m,l0,1,9358281)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if l3!=0{goto a3
}
a4:if j!=0{goto n
}
dD=Fn15539(m,l0,15,9596513)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
Fn15538(m,l0,l2,-1,5)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG=Fn15539(m,l0,2,9358280)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
if l3==0{goto n
}
dI= *_i32(a,uint32(b)+12)
dJ= *_i32(a,uint32(dI)+4)
switch dJ-3{case 0,2:goto n
default:}
dK=Fn15539(m,l0,1,9843598)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
n:if o==0{ap=c
goto v
}
g:bo=1
dM= *_i32(a,uint32(o)+36)
if bo<dM{goto a5
}
bp=c
a6:ap=bp
v:dN= *_i32(a,uint32(b)+12)
v=dN
D=b
E=g
F=ap
b=v
l=D
e=E
c=F
goto k
aD:c9=int32(*_u8(a,uint32(o)+7))
if c9!=0{goto aI
}
goto aE
aG:db=Fn15539(m,l0,16,9596512)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
Fn15538(m,l0,l2,-1,5)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
de=Fn15539(m,l0,4,9437772)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
goto aH
a3:if j!=0{goto a7
}
a8:dB=Fn15539(m,l0,1,9843598)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
goto a4
a7:if o==0{ap=c
goto v
}
dx=int32(*_u8(a,uint32(o)+10))
if dx!=0{goto g
}
bm= *_i32(a,uint32(b)+12)
dy= *_i32(a,uint32(bm)+4)
switch dy-3{case 0,2:goto g
default:}
dz= *_i32(a,uint32(b)+16)
if bm==dz{goto g
}
bn= *_i32(a,uint32(b)+8)
if bn==0{goto g
}
dA=int32(*_u8(a,uint32(bn)))
if dA==112{goto g
}
goto a8
a5:bp=bo
goto a6
N:dQ=Fn15573(m,l0,aq)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
d=e
f=c
goto b
L:d8=Fn15539(m,l0,1,9718121)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
ea= *_i32(a,uint32(b)+40)
eb=Fn15573(m,l0,ea)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
goto M
H:ep=Fn15539(m,l0,1,9843598)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
ar=O
goto K
o:bw=0
t=bw
u=bw
goto e
I:bC=O
goto J
}
func Fn15902(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aY,aZ,a0,d,K,a1,a2,g,x,L,y,N,a3,a4,O,a5 int32
var a6,a7,a8,P,Q,a9,z,R,A,S,ba,h,bb,T,bc,bd int32
var U,be,bf,bg,bh,V,W,bi,X,bj,i,bk,Y,bl,bm,Z int32
var bn,bo,bp,B,bq,br,aa,bs,bt,bu,bv,ab,bw,ac,bx,by int32
var bz,ad,bA,bB,bC,bD,ae,bE,C,bF,j,af,ag,bG,bH,bI int32
var bJ,bK,ah,bL,bM,bN,ai,bO,aj,bP,k,ak,al,bQ,bR,bS int32
var bT,am,bU,bV,bW,D,an,bX,bY,ao,bZ,b0,b1,b2,ap,b3 int32
var aq,ar,b4,b5,b6,as,b7,at,b8,b9,ca,au,cb,cc,cd,av int32
var aw,ce,cf,ax,b,cg,ch,ay,c,az,ci,aA,cj,ck,cl,aB int32
var cm,cn,co,aC,cp,cq,cr,cs,ct,cu,l,n,cv,aD,o,aE int32
var cw,cx,cy,cz,cA,cB,aF,cC,cD,cE,cF,cG,cH,E,aG,cI int32
var cJ,p,aH,cK,cL,cM,cN,F,cO,cP,aI,cQ,cR,aJ,cS,aK int32
var aL,cT,cU,cV,aM,cW,cX,G,H,aN,aO,cY,cZ,c0,aP,c1 int32
var c2,q,aQ,c3,c4,c5,c6,I,c7,c8,r,e,c9,da,s,db int32
var aR,t,aS,dc,dd,aT,de,df,dg,dh,di,aU,dj,dk,dl,dm int32
var aV,dn,aW,do,dp,u,aX,dq,J,dr,ds,dt,v,w,du,dv int32
var f,dw,dx,dy,dz int32
_=cr
aY=m.G0
aZ=m.G4
if aY-aZ<65536{goto y
}
a0=m.G0
d=a0-16
m.G0=d
*_i32(a,uint32(d)+12)=0
K= *_i32(a,uint32(l0))
if K!=0{goto z
}
A:if l1==0{goto g
}
g= *_i32(a,uint32(l1))
switch g-1{case 0:goto B
case 1,20:goto C
case 2,8,9,10,11,12,18,19:goto g
case 3:goto D
case 4:goto E
case 5,6,7,24:goto F
case 13:goto G
case 14:goto H
case 15:goto I
case 16:goto J
case 17:goto K
case 21:D=9581488
goto h
case 22:goto L
case 23:goto M
case 25:goto N
default:}
if uint32(g-1000)<12{goto O
}
g:if l2==0{goto l
}
ct= *_i32(a,uint32(l2)+4)
if ct==2{goto P
}
l=l2
Q:n=Fn15578(m,9581371)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
*_i32(a,uint32(l0))=n
aD= *_i32(a,uint32(l)+36)
if aD!=0{goto R
}
cF= *_i32(a,uint32(l)+8)
cG=Fn15592(m,n,cF)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
E=cG
S: *_i32(a,uint32(l0))=E
F=E
m:cO=Fn15592(m,F,9582284)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
*_i32(a,uint32(l0))=cO
e=0
f:c9= *_i32(a,uint32(l2)+4)
if c9!=2{f=e
goto e
}
da= *_i32(a,uint32(l0))
s=Fn15592(m,da,9581497)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
*_i32(a,uint32(l0))=s
aR= *_i32(a,uint32(l2)+36)
if aR!=0{goto T
}
dm= *_i32(a,uint32(l2)+8)
aV=Fn15592(m,s,dm)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
*_i32(a,uint32(l0))=aV
v=aV
w=e
i:du=Fn15592(m,v,9582284)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
*_i32(a,uint32(l0))=du
f=w
e:if f==0{goto l
}
dw= *(*int32)(unsafe.Add(a,_consts[82]))
m.T0[dw].(func(*base.Module,int32))(m,f)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
l:dy=Fn15602(m,l0)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
m.G0=d+16
return dy
y:base.Wasm_trap_unreachable()
for{}
z:a1= *(*int32)(unsafe.Add(a,_consts[82]))
m.T0[a1].(func(*base.Module,int32))(m,K)
a=m.M
a2=m.ExcPending
if a2==0{*_i32(a,uint32(l0))=0
goto A
}
a:return 0
j:if l2==0{f=r
goto e
}
e=r
goto f
d:r=0
goto j
k:c7=Fn15592(m,I,9582284)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
*_i32(a,uint32(l0))=c7
goto d
n:aQ=Fn15592(m,C,q)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
*_i32(a,uint32(l0))=aQ
if q==0{I=aQ
goto k
}
c4= *(*int32)(unsafe.Add(a,_consts[82]))
m.T0[c4].(func(*base.Module,int32))(m,q)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6= *_i32(a,uint32(l0))
I=c6
goto k
o:c1=Fn15592(m,aP,9542285)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
q=c1
goto n
p:aO=Fn15592(m,aj,aN)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
*_i32(a,uint32(l0))=aO
cZ=Fn15592(m,aO,9582284)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
*_i32(a,uint32(l0))=cZ
if l2!=0{e=H
goto f
}
f=H
goto e
q:H=G
aN=G
goto p
r:cW=Fn15592(m,aM,9542285)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
G=cW
goto q
O:aI=Fn15578(m,9581381)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
*_i32(a,uint32(l0))=aI
cR= *_i32(a,uint32(l1))
aJ=cR-1000
if uint32(aJ)<=11{goto U
}
aK=8650182
V:aL=Fn15592(m,aI,aK)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
*_i32(a,uint32(l0))=aL
cU=Fn15592(m,aL,9582284)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
*_i32(a,uint32(l0))=cU
goto d
I:cr=Fn15935(m,l0,l1)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto d
K:switch int32(17){case 0,3:ay=8718872
goto W
case 1:goto X
case 2,8,9,10,11,12,18,19,20:goto Y
case 4:goto Z
case 5:goto aa
case 6:goto ab
case 7:goto ac
case 13:goto ad
case 14:goto ae
case 15:goto af
case 16:goto ag
case 17:goto ah
case 21:goto ai
case 22:goto aj
case 23:goto ak
case 24:goto al
case 25:goto am
default:}
switch int32(-1982){case 0:goto an
case 1:goto ao
default:}
Y:ay=8486425
W:c=ay
b:az=Fn15578(m,c)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
*_i32(a,uint32(l0))=az
aA=Fn15592(m,az,9582283)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
*_i32(a,uint32(l0))=aA
ck=Fn15945(m,d+12,l1)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
aB=Fn15592(m,aA,ck)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
*_i32(a,uint32(l0))=aB
cn=Fn15592(m,aB,9582284)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
*_i32(a,uint32(l0))=cn
aC= *_i32(a,uint32(d)+12)
if aC==0{goto g
}
cp= *(*int32)(unsafe.Add(a,_consts[82]))
m.T0[cp].(func(*base.Module,int32))(m,aC)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto g
F:switch g-1{case 0,3:ax=8718872
goto ap
case 1:goto aq
case 2,8,9,10,11,12,18,19,20:goto ar
case 4:goto as
case 5:goto at
case 6:goto au
case 7:goto av
case 13:goto aw
case 14:goto ax
case 15:goto ay
case 16:goto az
case 17:goto aA
case 21:goto aB
case 22:goto aC
case 23:goto aD
case 24:goto aE
case 25:goto aF
default:}
switch g-2000{case 0:goto aG
case 1:goto aH
default:}
ar:ax=8486425
ap:b=ax
c:cg=Fn15578(m,b)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(l0))=cg
goto d
J:as=Fn15578(m,9468550)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_i32(a,uint32(l0))=as
at=Fn15592(m,as,9582283)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(l0))=at
b9=Fn15945(m,d+12,l1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
au=Fn15592(m,at,b9)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
*_i32(a,uint32(l0))=au
cc=Fn15592(m,au,9582284)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*_i32(a,uint32(l0))=cc
av= *_i32(a,uint32(d)+12)
if av==0{goto d
}
aw=0
ce= *(*int32)(unsafe.Add(a,_consts[82]))
m.T0[ce].(func(*base.Module,int32))(m,av)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if l2!=0{e=aw
goto f
}
f=aw
goto e
C:b2= *_i32(a,uint32(l1)+24)
ap=b2-1
if uint32(ap)<=2{goto aI
}
aq=8535888
aJ:ar=Fn15578(m,aq)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(l0))=ar
b5=Fn15592(m,ar,9000102)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
*_i32(a,uint32(l0))=b5
goto d
h:an=Fn15578(m,D)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
*_i32(a,uint32(l0))=an
bY= *_i32(a,uint32(l1)+16)
ao=Fn15592(m,an,bY)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(l0))=ao
b0=Fn15592(m,ao,9582284)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*_i32(a,uint32(l0))=b0
goto d
M:D=9581479
goto h
L:D=9581365
goto h
G:ai=Fn15578(m,9464832)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i32(a,uint32(l0))=ai
aj=Fn15592(m,ai,9582283)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(l0))=aj
k= *_i32(a,uint32(l1)+8)
ak= *_i32(a,uint32(l1)+52)
if ak==0{goto aK
}
bQ=Fn15578(m,8391101)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS=Fn15592(m,bQ,ak)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
am=Fn15592(m,bS,8390771)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if k==0{aM=am
goto r
}
bV=Fn15592(m,am,k)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
G=bV
goto q
H:ae=Fn15578(m,9464846)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(l0))=ae
C=Fn15592(m,ae,9582283)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*_i32(a,uint32(l0))=C
j= *_i32(a,uint32(l1)+8)
af= *_i32(a,uint32(l1)+56)
if af==0{goto aL
}
bH=Fn15578(m,8391101)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=Fn15592(m,bH,af)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
ah=Fn15592(m,bJ,8390771)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if j==0{aP=ah
goto o
}
bM=Fn15592(m,ah,j)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
q=bM
goto n
N:B=Fn15578(m,9606366)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(l0))=B
br= *_i32(a,uint32(l1)+12)
if br!=0{goto aM
}
bC=Fn15592(m,B,9524458)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(l0))=bC
goto d
E:bh= *_i32(a,uint32(l1)+48)
if bh&8!=0{goto aN
}
V=9605822
aO:W=Fn15578(m,V)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(l0))=W
X=Fn15592(m,W,8917658)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(l0))=X
i=0
bk=int32(*_u8(a,uint32(l1)+48))
if bk&8==i{r=i
goto j
}
Y=Fn15592(m,X,9582283)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(l0))=Y
bm= *_i32(a,uint32(l1)+8)
Z=Fn15592(m,Y,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(l0))=Z
bo=Fn15592(m,Z,9582284)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(l0))=bo
if l2!=0{e=i
goto f
}
f=i
goto e
D:a8= *_i32(a,uint32(l1)+48)
if a8&8!=0{goto aP
}
P=9605822
aQ:Q=Fn15578(m,P)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(l0))=Q
z= *_i32(a,uint32(l1)+48)
if z&256!=0{A=8922477
goto s
}
if z&64!=0{A=8917790
goto s
}
if z&128!=0{goto aR
}
R=8921867
aS:A=R
s:S=Fn15592(m,Q,A)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(l0))=S
h=0
bb=int32(*_u8(a,uint32(l1)+48))
if bb&8==h{r=h
goto j
}
T=Fn15592(m,S,9582283)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(l0))=T
bd= *_i32(a,uint32(l1)+8)
U=Fn15592(m,T,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(l0))=U
bf=Fn15592(m,U,9582284)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(l0))=bf
if l2!=0{e=h
goto f
}
f=h
goto e
B:x= *_i32(a,uint32(l1)+48)
if x&256!=0{y=9360947
goto t
}
if x&64!=0{y=9360899
goto t
}
if x&128!=0{goto aT
}
L=9360930
aU:y=L
t:N=Fn15578(m,y)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(l0))=N
a4= *_i32(a,uint32(l1)+8)
O=Fn15592(m,N,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(l0))=O
a6=Fn15592(m,O,9582284)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(l0))=a6
goto d
aT:L=9360914
goto aU
aP:P=9844351
goto aQ
aR:R=8919839
goto aS
aN:V=9844351
goto aO
aM:aa=Fn15592(m,B,9582284)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(l0))=aa
bt= *_i32(a,uint32(l1)+12)
bu=Fn15945(m,d+12,bt)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
ab=Fn15592(m,aa,bu)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
*_i32(a,uint32(l0))=ab
ac= *_i32(a,uint32(d)+12)
if ac!=0{goto aV
}
ad=ab
aW:bA=Fn15592(m,ad,9582284)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
*_i32(a,uint32(l0))=bA
goto d
aV:bx= *(*int32)(unsafe.Add(a,_consts[82]))
m.T0[bx].(func(*base.Module,int32))(m,ac)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *_i32(a,uint32(l0))
ad=bz
goto aW
aL:if j==0{goto aX
}
ag=Fn15592(m,C,j)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(l0))=ag
I=ag
goto k
aX:aP=0
goto o
aK:al=0
if k!=0{H=al
aN=k
goto p
}
aM=al
goto r
aI:b3= *_i32(a,uint32(ap<<2)+uint32(_consts[83]))
aq=b3
goto aJ
aH:b=8719903
goto c
aG:b=8990488
goto c
aq:b=9512072
goto c
aD:b=8480609
goto c
aC:b=8480585
goto c
aB:b=8480636
goto c
aE:b=8949671
goto c
av:b=9526375
goto c
au:b=9530713
goto c
at:b=9530657
goto c
aA:b=8731458
goto c
ay:b=8718477
goto c
az:b=8718454
goto c
ax:b=8731494
goto c
aF:b=8901933
goto c
aw:b=8731438
goto c
as:b=8718586
goto c
ao:c=8719903
goto b
an:c=8990488
goto b
X:c=9512072
goto b
ak:c=8480609
goto b
aj:c=8480585
goto b
ai:c=8480636
goto b
al:c=8949671
goto b
ac:c=9526375
goto b
ab:c=9530713
goto b
aa:c=9530657
goto b
ah:c=8731458
goto b
af:c=8718477
goto b
ag:c=8718454
goto b
ae:c=8731494
goto b
am:c=8901933
goto b
ad:c=8731438
goto b
Z:c=8718586
goto b
P:cu= *_i32(a,uint32(l2)+20)
l=cu
goto Q
u:aH=Fn15592(m,n,p)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
*_i32(a,uint32(l0))=aH
if p==0{F=aH
goto m
}
cL= *(*int32)(unsafe.Add(a,_consts[82]))
m.T0[cL].(func(*base.Module,int32))(m,p)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN= *_i32(a,uint32(l0))
F=cN
goto m
v:cI=Fn15592(m,aG,9542285)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
p=cI
goto u
R:o= *_i32(a,uint32(l)+8)
aE= *_i32(a,uint32(aD)+8)
if aE==0{goto aY
}
cy=Fn15578(m,8391101)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA=Fn15592(m,cy,aE)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
aF=Fn15592(m,cA,8390771)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if o==0{aG=aF
goto v
}
cD=Fn15592(m,aF,o)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
p=cD
goto u
aY:if o==0{goto aZ
}
cw=Fn15592(m,n,o)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
E=cw
goto S
aZ:aG=0
goto v
U:cS= *_i32(a,uint32(aJ<<2)+uint32(_consts[84]))
aK=cS
goto V
w:aX=Fn15592(m,s,u)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
*_i32(a,uint32(l0))=aX
J=0
if u==J{v=aX
w=J
goto i
}
dr= *(*int32)(unsafe.Add(a,_consts[82]))
m.T0[dr].(func(*base.Module,int32))(m,u)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
dt= *_i32(a,uint32(l0))
v=dt
w=J
goto i
x:do=Fn15592(m,aW,9542285)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
u=do
goto w
T:t= *_i32(a,uint32(l2)+8)
aS= *_i32(a,uint32(aR)+8)
if e!=0{goto a0
}
a1:if aS==0{goto a2
}
df=Fn15578(m,8391101)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
dh=Fn15592(m,df,aS)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
aU=Fn15592(m,dh,8390771)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if t==0{aW=aU
goto x
}
dk=Fn15592(m,aU,t)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
u=dk
goto w
a0:dc= *(*int32)(unsafe.Add(a,_consts[82]))
m.T0[dc].(func(*base.Module,int32))(m,e)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
goto a1
a2:if t==0{goto a3
}
aT=Fn15592(m,s,t)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
*_i32(a,uint32(l0))=aT
v=aT
w=0
goto i
a3:aW=0
goto x
}
func Fn16859(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var z,cr,b,cs,ct,cu,cv,cw,am,cx,a7,an,cy,cz,A,cA int32
var cB,ao,cC,cD,ap,a8,B,C,cE,cF,a9,ba,cG,cH,cI,cJ int32
var bb,bc,bd,cK,cL,D,cM,cN,be,cO,U,cP,cQ,cR,bf,cS int32
var cT,cU,f,cV,cW,cX,bg,cY,c,cZ,V,n,aq,g,ar,c0 int32
var c1,o,c2,c3,bh,c4,c5,bi,c6,p,bj,c7,c8,bk,c9,da int32
var db,dc,dd,bl,de,bm,df,dg,bn,dh,di,dj,dk,bo,as,bp int32
var bq,dl,W,br,dm,bs,X,at,dn,do,dp,bt,au,av,dq,aw int32
var bu,dr,bv,ax,ds,dt,du,E,bw,bx,dv,q,r,dw,dx,d int32
var ay,dy,e,dz,by,Y,az,bz,s,F,G,bA,aA,dA,dB,dC int32
var dD,dE,dF,dG,bB,aB,bC,bD,dH,Z,bE,dI,bF,aa,aC,dJ int32
var dK,dL,bG,aD,aE,dM,aF,bH,dN,bI,aG,dO,dP,dQ,H,aH int32
var dR,I,h,t,bJ,bK,dS,dT,ab,u,bL,bM,J,bN,aI,dU int32
var dV,dW,dX,dY,dZ,d0,bO,aJ,bP,bQ,d1,ac,bR,d2,bS,ad int32
var aK,d3,d4,d5,bT,aL,aM,d6,aN,bU,d7,bV,aO,d8,d9,ea int32
var K,aP,eb,L,i,bW,bX,bY,ae,v,bZ,b0,N,O,b1,aQ int32
var ec,ed,ee,ef,eg,eh,ei,b2,aR,b3,b4,ej,af,b5,ek,b6 int32
var ag,aS,el,em,en,b7,aT,aU,eo,aV,b8,ep,b9,aW,eq,er int32
var es,P,ah,et,Q,j,w,ca,cb,eu,ev,ai,x,cc,cd,R int32
var ce,aX,ew,ex,ey,ez,eA,eB,eC,cf,aY,cg,ch,eD,aj,ci int32
var eE,cj,ak,aZ,eF,eG,eH,ck,a0,a1,eI,a2,cl,eJ,cm,a3 int32
var eK,eL,eM,S,a4,eN,T,k,cn,co,cp,a5,cq,eO,al,eP int32
var eQ,eR,eS,a6,eT,y,eU,eV,l int32
var eW int64
z=0
cr=m.G0
b=cr-32
m.G0=b
*_u16(a,uint32(l0)+936)=uint16(z)
cs= *_i32(a,uint32(l0)+952)
if cs!=0{goto B
}
C:cu= *_i32(a,uint32(l0)+932)
if cu!=0{goto D
}
a7= *_i32(a,uint32(l1)+8)
if 2<=uint32(a7){goto E
}
F:Fn17928(m)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
Fn17929(m,9123752,849,8914229)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
ao=0
Fn16899(m,l0,50,159,ao,ao)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
l=ao
b:m.G0=b+32
return l
B:ct=int32(*_u8(a,uint32(l0)+2224))
if ct&2==0{l=1
goto b
}
goto C
D:Fn17928(m)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
Fn17929(m,9123752,844,8914229)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
am=0
Fn16899(m,l0,80,786691,am,am)
a=m.M
cx=m.ExcPending
if cx==0{l=am
goto b
}
a:return 0
G:cD= *_i32(a,uint32(l1)+4)
ap=0
*_i32(a,uint32(l1)+8)=ap
a8=an+2
*_i32(a,uint32(l1))=a8+A
B=b+12
C=b+4
cE= *_i32(a,uint32(l0)+1784)
cF=int32(*_u16(a,uint32(cE)+18))
switch cF&3-1{case 0:goto H
case 1:goto I
case 2:goto J
default:}
a9= *_i32(a,uint32(l0)+2160)
if a9==0{goto K
}
*_i32(a,uint32(B))=a9
cI= *_i32(a,uint32(l0)+2156)
*_i32(a,uint32(C))=cI
e:cJ= *_i32(a,uint32(l0)+2160)
if cJ==0{goto L
}
bc=l0+2180
bd=l0+2184
M:cK= *_i32(a,uint32(bd))
*_i32(a,uint32(b+8))=cK
cL= *_i32(a,uint32(bc))
*_i32(a,uint32(b))=cL
D= *_i32(a,uint32(l0)+2164)
if D==0{goto N
}
U= *_i32(a,uint32(l0)+2168)
if A!=0{goto t
}
cP=int32(*_u16(a,uint32(l0)+930))
if cP==0{goto t
}
Fn17928(m)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
Fn17929(m,9123752,876,8914229)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
bf=0
Fn16899(m,l0,47,108,bf,bf)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
l=ap
goto b
E:an= *_i32(a,uint32(l1))
cy=int32(*_u8(a,uint32(an)))
cz=int32(*_u8(a,uint32(an)+1))
A=cy<<8|cz
if A==a7-2{goto G
}
goto F
I: *_i32(a,uint32(B))=24119626
*_i32(a,uint32(C))=1
goto e
H: *_i32(a,uint32(B))=24119624
*_i32(a,uint32(C))=1
goto e
J: *_i32(a,uint32(B))=24119624
*_i32(a,uint32(C))=2
goto e
K:ba= *_i32(a,uint32(l0)+4)
cG= *_i32(a,uint32(ba)+400)
*_i32(a,uint32(B))=cG
cH= *_i32(a,uint32(ba)+396)
*_i32(a,uint32(C))=cH
goto e
L:bb= *_i32(a,uint32(l0)+4)
bc=bb+412
bd=bb+416
goto M
N:Fn17928(m)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
Fn17929(m,9123752,866,8914229)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
be=0
Fn16899(m,l0,109,209,be,be)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
l=ap
goto b
t:cT= *_i32(a,uint32(b)+4)
cU= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+16)=0
f=Fn18720(m,16,2,9123752,680)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if f==0{goto O
}
c=Fn18720(m,16,12,9123752,686)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if c!=0{goto P
}
Fn17928(m)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
Fn17929(m,9123752,688,8587952)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
a6=0
Fn16899(m,l0,80,786691,a6,a6)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
y=a6
c:Fn18829(m,f,9123752,769)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
Fn18829(m,y,9123752,770)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
l=0
goto b
O:Fn17928(m)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
Fn17929(m,9123752,682,8587952)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
bg=0
Fn16899(m,l0,80,786691,bg,bg)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
y=z
goto c
P:if A==0{r=z
goto p
}
V=A
n=a8
aq=z
g=z
Q:if uint32(V)<2{goto q
}
if V&-2==2{goto q
}
ar=V-4
c0=int32(*_u8(a,uint32(n)+3))
c1=int32(*_u8(a,uint32(n)+2))
o=c0|c1<<8
if uint32(ar)<uint32(o){goto q
}
c2=int32(*_u8(a,uint32(n)))
c3=int32(*_u8(a,uint32(n)+1))
*_i32(a,uint32(b)+28)=o
*_i32(a,uint32(b)+24)=cD
bh=n+4
*_i32(a,uint32(b)+20)=bh
if o!=0{goto R
}
q:Fn17928(m)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
Fn17929(m,9123752,702,8587952)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
bi=0
Fn16899(m,l0,50,159,bi,bi)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
y=c
goto c
f:Fn18829(m,f,9123752,989)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
Fn18829(m,c,9123752,990)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
l=al
goto b
d:al=1
goto f
p:dw= *_i32(a,uint32(b))
if dw==0{goto d
}
dx= *_i32(a,uint32(b)+12)
d=dx
ay=0
S:dy= *_i32(a,uint32(b)+8)
e= *_i32(a,uint32(dy+ay<<2))
dz=int32(*_u8(a,uint32(l0)+2010))
if dz&64!=0{goto T
}
bY=0
*_i32(a,uint32(b)+20)=bY
if e==bY{goto r
}
ae=0
v=r
bZ=ae
b0=ae
N=ae
O=ae
U:b1=1
aQ=d+bZ<<(uint(b1)%32)
ec=int32(*_u16(a,uint32(aQ)))
ed=Fn16964(m,l0,ec,f,r,b1,b+20)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
if ed==0{Q=v
j=N
w=O
goto g
}
ef=int32(*_u16(a,uint32(aQ)))
eg=Fn16596(m,l0,ef,131076)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
if eg==0{Q=v
j=N
w=O
goto g
}
ei=int32(*_u16(a,uint32(aQ)))
b2=772
aR=0
b3= *_i32(a,uint32(l0)+4)
b4= *_i32(a,uint32(b3)+980)
if b4==aR{ag=aR
goto u
}
ej= *_i32(a,uint32(b3)+976)
af=ej
b5=b4
V:ek=int32(*_u16(a,uint32(af+16)))
if ei!=ek{goto W
}
ag=af
u:if ag==0{goto X
}
aS=0
el= *_i32(a,uint32(l0)+12)
em= *_i32(a,uint32(el)+116)
en= *_i32(a,uint32(em)+40)
b7=ag+en&8
aT= *_i32(a,uint32(b7)+20)
if aT<aS{P=aS
goto h
}
aU= *_i32(a,uint32(b7)+24)
if aU<0{P=aS
goto h
}
if aU!=0{goto Y
}
aV=1
Z:if aT!=0{goto aa
}
aW=aV
ab:eq= *_i32(a,uint32(l0)+12)
er= *_i32(a,uint32(eq)+116)
es=int32(*_u8(a,uint32(er)+40))
if es&8!=0{P=aW
goto h
}
P=aW
h:if P==0{Q=v
j=N
w=O
goto g
}
ah= *_i32(a,uint32(b)+20)
if uint32(v)<=uint32(ah){Q=v
j=N
w=O
goto g
}
et=int32(*_u16(a,uint32(f+ah<<1)))
Q=ah
j=et
w=ah
g:ca=b0+1
cb=ca&65535
if uint32(cb)<uint32(e){v=Q
bZ=cb
b0=ca
N=j
O=w
goto U
}
if j&65535!=0{goto ac
}
ai=0
*_i32(a,uint32(b)+20)=ai
x=D
cc=ai
cd=ai
R=ai
ad:ce=1
aX=d+cc<<(uint(ce)%32)
ew=int32(*_u16(a,uint32(aX)))
ex=Fn16964(m,l0,ew,U,D,ce,b+20)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
if ex==0{T=x
k=R
goto i
}
ez=int32(*_u16(a,uint32(aX)))
eA=Fn16596(m,l0,ez,131076)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
if eA==0{T=x
k=R
goto i
}
eC=int32(*_u16(a,uint32(aX)))
cf=772
aY=0
cg= *_i32(a,uint32(l0)+4)
ch= *_i32(a,uint32(cg)+980)
if ch==aY{ak=aY
goto v
}
eD= *_i32(a,uint32(cg)+976)
aj=eD
ci=ch
ae:eE=int32(*_u16(a,uint32(aj+16)))
if eC!=eE{goto af
}
ak=aj
v:if ak==0{goto ag
}
aZ=0
eF= *_i32(a,uint32(l0)+12)
eG= *_i32(a,uint32(eF)+116)
eH= *_i32(a,uint32(eG)+40)
ck=ak+eH&8
a0= *_i32(a,uint32(ck)+20)
if a0<aZ{S=aZ
goto j
}
a1= *_i32(a,uint32(ck)+24)
if a1<0{S=aZ
goto j
}
if a1!=0{goto ah
}
a2=1
ai:if a0!=0{goto aj
}
a3=a2
ak:eK= *_i32(a,uint32(l0)+12)
eL= *_i32(a,uint32(eK)+116)
eM=int32(*_u8(a,uint32(eL)+40))
if eM&8!=0{S=a3
goto j
}
S=a3
j:if S==0{T=x
k=R
goto i
}
a4= *_i32(a,uint32(b)+20)
if uint32(x)<=uint32(a4){T=x
k=R
goto i
}
eN=int32(*_u16(a,uint32(U+a4<<1)))
T=a4
k=eN
i:cn=cd+1
co=cn&65535
if uint32(co)<uint32(e){x=T
cc=co
cd=cn
R=k
goto ad
}
if k&65535==0{goto r
}
cp=k
al: *_u16(a,uint32(l0)+936)=uint16(cp)
goto d
am:r=q
goto p
R:p=c2<<8|c3
bj=int32(*_u16(a,uint32(l0)+930))
if bj==0{goto w
}
if base.B2i32(o==ar)&base.B2i32(p==bj)!=0{goto w
}
Fn17928(m)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
Fn17929(m,9123752,713,8587952)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
bk=0
Fn16899(m,l0,47,108,bk,bk)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
y=c
goto c
w:da=Fn16964(m,l0,p,U,D,0,b+16)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if da==0{goto an
}
bm=int32(*_u16(a,uint32(l0)+930))
if bm!=0{goto ao
}
bn=ar-o
dh=Fn16964(m,l0,p,cU,cT,1,0)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if dh==0{q=g
goto s
}
dj=Fn16596(m,l0,p,131076)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if dj==0{q=g
goto s
}
bo=772
as=0
bp= *_i32(a,uint32(l0)+4)
bq= *_i32(a,uint32(bp)+980)
if bq==as{X=as
goto x
}
dl= *_i32(a,uint32(bp)+976)
W=dl
br=bq
ap:dm=int32(*_u16(a,uint32(W+16)))
if p!=dm{goto aq
}
X=W
x:if X==0{goto ar
}
at=0
dn= *_i32(a,uint32(l0)+12)
do= *_i32(a,uint32(dn)+116)
dp= *_i32(a,uint32(do)+40)
bt=X+dp&8
au= *_i32(a,uint32(bt)+20)
if au<at{E=at
goto k
}
av= *_i32(a,uint32(bt)+24)
if av<0{E=at
goto k
}
if av!=0{goto as
}
aw=1
at:if au!=0{goto au
}
ax=aw
av:ds= *_i32(a,uint32(l0)+12)
dt= *_i32(a,uint32(ds)+116)
du=int32(*_u8(a,uint32(dt)+40))
if du&8!=0{E=ax
goto k
}
E=ax
k:if E==0{q=g
goto s
}
bw=1
*_u16(a,uint32(f+g<<(uint(bw)%32)))=uint16(p)
bx=c+g*12
eW= *_i64(a,uint32(b)+20)
*_i64(a,uint32(bx))=eW
dv= *_i32(a,uint32(b)+28)
*_i32(a,uint32(bx)+8)=dv
q=g+bw
s:if bn==0{r=q
goto p
}
if uint32(aq)<15{V=bn
n=o+bh
aq=aq+1
g=q
goto Q
}
goto am
an:Fn17928(m)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
Fn17929(m,9123752,726,8587952)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
bl=0
Fn16899(m,l0,47,108,bl,bl)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
y=c
goto c
ao:df=Fn16860(m,l0,bm,b+20)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if df==0{y=c
goto c
}
goto d
aq:bs=br-1
if bs!=0{W=W+40
br=bs
goto ap
}
X=as
goto x
ar:E=0
goto k
as:dq=Fn16941(m,l0,bo,av)
a=m.M
aw=base.B2i32(dq<=0)
goto at
au:bu=0
dr=Fn16941(m,l0,bo,au)
a=m.M
if bu<=dr{goto aw
}
bv=bu
ax:ax=bv
goto av
aw:bv=aw
goto ax
ay:al=a5
goto f
r:a5=1
cq=ay+a5
eO= *_i32(a,uint32(b))
if uint32(cq)<uint32(eO){d=d+e<<(uint(a5)%32)
ay=cq
goto S
}
goto ay
T:by=0
*_i32(a,uint32(b)+20)=by
if r==by{goto y
}
Y=0
az=Y
bz=Y
s=e
F=Y
G=Y
az:bA=1
aA=f+az<<(uint(bA)%32)
dA=int32(*_u16(a,uint32(aA)))
dB=Fn16964(m,l0,dA,d,e,bA,b+20)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if dB==0{I=s
h=F
t=G
goto l
}
dD=int32(*_u16(a,uint32(aA)))
dE=Fn16596(m,l0,dD,131076)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if dE==0{I=s
h=F
t=G
goto l
}
dG=int32(*_u16(a,uint32(aA)))
bB=772
aB=0
bC= *_i32(a,uint32(l0)+4)
bD= *_i32(a,uint32(bC)+980)
if bD==aB{aa=aB
goto z
}
dH= *_i32(a,uint32(bC)+976)
Z=dH
bE=bD
aA:dI=int32(*_u16(a,uint32(Z+16)))
if dG!=dI{goto aB
}
aa=Z
z:if aa==0{goto aC
}
aC=0
dJ= *_i32(a,uint32(l0)+12)
dK= *_i32(a,uint32(dJ)+116)
dL= *_i32(a,uint32(dK)+40)
bG=aa+dL&8
aD= *_i32(a,uint32(bG)+20)
if aD<aC{H=aC
goto m
}
aE= *_i32(a,uint32(bG)+24)
if aE<0{H=aC
goto m
}
if aE!=0{goto aD
}
aF=1
aE:if aD!=0{goto aF
}
aG=aF
aG:dO= *_i32(a,uint32(l0)+12)
dP= *_i32(a,uint32(dO)+116)
dQ=int32(*_u8(a,uint32(dP)+40))
if dQ&8!=0{H=aG
goto m
}
H=aG
m:if H==0{I=s
h=F
t=G
goto l
}
aH= *_i32(a,uint32(b)+20)
if uint32(s)<=uint32(aH){I=s
h=F
t=G
goto l
}
dR=int32(*_u16(a,uint32(d+aH<<1)))
I=aH
h=dR
t=az
l:bJ=bz+1
bK=bJ&65535
if uint32(bK)<uint32(r){az=bK
bz=bJ
s=I
F=h
G=t
goto az
}
if h&65535==0{goto y
}
dS=Fn16860(m,l0,h&65535,c+t*12)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if dS!=0{goto d
}
al=0
goto f
y:ab=0
*_i32(a,uint32(b)+20)=ab
u=e
bL=ab
bM=ab
J=ab
aH:bN=1
aI=U+bL<<(uint(bN)%32)
dU=int32(*_u16(a,uint32(aI)))
dV=Fn16964(m,l0,dU,d,e,bN,b+20)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if dV==0{L=u
i=J
goto n
}
dX=int32(*_u16(a,uint32(aI)))
dY=Fn16596(m,l0,dX,131076)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
if dY==0{L=u
i=J
goto n
}
d0=int32(*_u16(a,uint32(aI)))
bO=772
aJ=0
bP= *_i32(a,uint32(l0)+4)
bQ= *_i32(a,uint32(bP)+980)
if bQ==aJ{ad=aJ
goto A
}
d1= *_i32(a,uint32(bP)+976)
ac=d1
bR=bQ
aI:d2=int32(*_u16(a,uint32(ac+16)))
if d0!=d2{goto aJ
}
ad=ac
A:if ad==0{goto aK
}
aK=0
d3= *_i32(a,uint32(l0)+12)
d4= *_i32(a,uint32(d3)+116)
d5= *_i32(a,uint32(d4)+40)
bT=ad+d5&8
aL= *_i32(a,uint32(bT)+20)
if aL<aK{K=aK
goto o
}
aM= *_i32(a,uint32(bT)+24)
if aM<0{K=aK
goto o
}
if aM!=0{goto aL
}
aN=1
aM:if aL!=0{goto aN
}
aO=aN
aO:d8= *_i32(a,uint32(l0)+12)
d9= *_i32(a,uint32(d8)+116)
ea=int32(*_u8(a,uint32(d9)+40))
if ea&8!=0{K=aO
goto o
}
K=aO
o:if K==0{L=u
i=J
goto n
}
aP= *_i32(a,uint32(b)+20)
if uint32(u)<=uint32(aP){L=u
i=J
goto n
}
eb=int32(*_u16(a,uint32(d+aP<<1)))
L=aP
i=eb
n:bW=bM+1
bX=bW&65535
if uint32(bX)<uint32(D){u=L
bL=bX
bM=bW
J=i
goto aH
}
if i&65535!=0{cp=i
goto al
}
goto r
aB:bF=bE-1
if bF!=0{Z=Z+40
bE=bF
goto aA
}
aa=aB
goto z
aC:H=0
goto m
aD:dM=Fn16941(m,l0,bB,aE)
a=m.M
aF=base.B2i32(dM<=0)
goto aE
aF:bH=0
dN=Fn16941(m,l0,bB,aD)
a=m.M
if bH<=dN{goto aP
}
bI=bH
aQ:aG=bI
goto aG
aP:bI=aF
goto aQ
aJ:bS=bR-1
if bS!=0{ac=ac+40
bR=bS
goto aI
}
ad=aJ
goto A
aK:K=0
goto o
aL:d6=Fn16941(m,l0,bO,aM)
a=m.M
aN=base.B2i32(d6<=0)
goto aM
aN:bU=0
d7=Fn16941(m,l0,bO,aL)
a=m.M
if bU<=d7{goto aR
}
bV=bU
aS:aO=bV
goto aO
aR:bV=aN
goto aS
W:b6=b5-1
if b6!=0{af=af+40
b5=b6
goto V
}
ag=aR
goto u
X:P=0
goto h
Y:eo=Fn16941(m,l0,b2,aU)
a=m.M
aV=base.B2i32(eo<=0)
goto Z
aa:b8=0
ep=Fn16941(m,l0,b2,aT)
a=m.M
if b8<=ep{goto aT
}
b9=b8
aU:aW=b9
goto ab
aT:b9=aV
goto aU
ac:eu=Fn16860(m,l0,j&65535,c+w*12)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
if eu!=0{goto d
}
al=0
goto f
af:cj=ci-1
if cj!=0{aj=aj+40
ci=cj
goto ae
}
ak=aY
goto v
ag:S=0
goto j
ah:eI=Fn16941(m,l0,cf,a1)
a=m.M
a2=base.B2i32(eI<=0)
goto ai
aj:cl=0
eJ=Fn16941(m,l0,cf,a0)
a=m.M
if cl<=eJ{goto aV
}
cm=cl
aW:a3=cm
goto ak
aV:cm=a2
goto aW
}
func Fn16861(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ar,as,at,b,B,g,au,av,C,d,aw,ax,h,ay,az,r int32
var aA,aB,k,l,i,aC,aD,aE,aF,n,aG,D,aH,aI,aJ,aK int32
var E,aL,F,aM,aN,aO,aP,G,aQ,aR,aS,aT,aU,aV,aW,H int32
var aX,aY,aZ,I,q,J,K,a0,L,a1,N,a2,a3,O,P,a4 int32
var a5,Q,a6,R,a7,a8,a9,ba,bb,bc,s,bd,be,bf,bg,bh int32
var bi,bj,bk,bl,t,bm,bn,S,u,f,e,T,U,v,w,bo int32
var bp,o,V,W,X,x,bq,br,y,bs,Y,bt,p,bu,bv,bw int32
var bx,by,bz,bA,z,bB,j,bC,bD,bE,bF,Z,bG,bH,bI,bJ int32
var bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ int32
var b0,b1,b2,b3,aa,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce int32
var cf,ab,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,ac,cs int32
var ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,ad,cF,ae,cG int32
var cH,cI,cJ,cK,af,cL,cM,cN,cO,A,cP,cQ,ag,cR,c int32
var cS,ah,cT,ai,cU,aj,cV,ak,cW,al,cX,am,cY,an,cZ,ao int64
var c0,ap,aq,c1,c2 int64
_=bu
ar=m.G0
as=m.G4
if ar-as<65536{goto j
}
at=m.G0
b=at-4416
m.G0=b
B=1
g= *_i32(a,uint32(l0)+4)
au= *_i32(a,uint32(g)+148)
if au==0{c=B
goto b
}
av=int32(*_u8(a,uint32(l0)+225))
if av&8==0{c=B
goto b
}
C= *_i32(a,uint32(l1)+8)
if 2<=uint32(C){goto k
}
l:Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9123752,1021,8957473)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
r=0
Fn16899(m,l0,50,159,r,r)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
c=r
b:m.G0=b+4416
return c
j:base.Wasm_trap_unreachable()
for{}
m:aB= *_i32(a,uint32(l1)+4)
k=0
*_i32(a,uint32(l1)+8)=k
l=d+2
*_i32(a,uint32(l1))=l+h
*_i32(a,uint32(b)+uint32(_consts[85]))=aB
*_i32(a,uint32(b)+uint32(_consts[86]))=l
if 32<=uint32(h){goto n
}
Fn17928(m)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
Fn17929(m,9123752,1030,8957473)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
ag=0
Fn16899(m,l0,50,159,ag,ag)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
c=k
goto b
k:d= *_i32(a,uint32(l1))
aw=int32(*_u8(a,uint32(d)))
ax=int32(*_u8(a,uint32(d)+1))
h=aw<<8|ax
if h==C-2{goto m
}
goto l
a:return 0
n:i=Fn17984(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(g))
aE= *_i32(a,uint32(g)+672)
aF= *_i32(a,uint32(l0)+2596)
n=Fn18572(m,aD,aE,aF+452,32)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if n!=0{goto o
}
D=0
p:if D==0{goto q
}
*_i32(a,uint32(b)+28)=32
F=0
aM= *_i32(a,uint32(g))
aN= *_i32(a,uint32(g)+672)
aO=Fn18447(m,i,F,9380767,aM,aN,n,F)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO<=0{goto h
}
G=h-32
aQ=Fn18455(m,i,b+4336,b+28,l,G)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ<=0{goto h
}
aS= *_i32(a,uint32(b)+28)
if aS==32{goto r
}
h:Fn17985(m,i)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn18570(m,n)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn17928(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17929(m,9123752,1058,8957473)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
H=0
Fn16899(m,l0,80,786691,H,H)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
c=k
goto b
o:D=i
goto p
q:Fn17985(m,i)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn18570(m,n)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17929(m,9123752,1044,8957473)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
E=0
Fn16899(m,l0,80,524294,E,E)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
c=k
goto b
r:Fn17985(m,i)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn18570(m,n)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
I=0
q=I
J=I
s:K=b+4336+q
a0=int32(*_u8(a,uint32(K)))
L=G+l+q
a1=int32(*_u8(a,uint32(L)))
N=1
a2=int32(*_u8(a,uint32(K+N)))
a3=int32(*_u8(a,uint32(L+N)))
O=J|(a0^a1)|(a2^a3)
P=q+2
if 32!=P{q=P
J=O
goto s
}
if O!=0{goto t
}
R=1
a7=int32(*_u8(a,uint32(d)+3))
a8=int32(*_u8(a,uint32(d)+2))
if a7|a8<<8!=R{c=R
goto b
}
a9=int32(*_u8(a,uint32(d)+5))
ba=int32(*_u8(a,uint32(d)+4))
if a9|ba<<8!=772{goto u
}
be=int32(*_u16(a,uint32(l0)+930))
bf=int32(*_u8(a,uint32(d)+7))
bg=int32(*_u8(a,uint32(d)+6))
if be==bf|bg<<8{goto v
}
w:Fn17928(m)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn17929(m,9123752,1111,8957473)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
t=0
Fn16899(m,l0,47,186,t,t)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
c=t
goto b
t:Fn17928(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn17929(m,9123752,1066,8957473)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Q=0
Fn16899(m,l0,47,308,Q,Q)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
c=k
goto b
u:Fn17928(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17929(m,9123752,1090,8957473)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
s=0
Fn16899(m,l0,47,116,s,s)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
c=s
goto b
x: *_i32(a,uint32(b)+uint32(_consts[87]))=h-9
*_i32(a,uint32(b)+uint32(_consts[86]))=d+11
bn=int32(*_u8(a,uint32(d)+10))
S= *_i32(a,uint32(b)+uint32(_consts[87]))
if 8<=uint32(S){goto y
}
T=0
z:if T==0{goto e
}
U= *_i32(a,uint32(b)+uint32(_consts[87]))
if uint32(U)<2{goto e
}
v=U-2
w= *_i32(a,uint32(b)+uint32(_consts[86]))
bo=int32(*_u8(a,uint32(w)))
bp=int32(*_u8(a,uint32(w)+1))
o=bo<<8|bp
if uint32(v)<uint32(o){goto e
}
if o==v{goto e
}
V=v+(o^ -1)
W=w+2
X=W+o
x=int32(*_u8(a,uint32(X)))
if uint32(V)<uint32(x){goto e
}
if V-x==32{goto A
}
e:Fn17928(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn17929(m,9123752,1120,8957473)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
y=0
Fn16899(m,l0,50,159,y,y)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
c=y
goto b
v:bh= *_i32(a,uint32(l0)+608)
bi=Fn16404(m,l0,d+8,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bh==bi{goto x
}
goto w
A:Y=1
bt=m.G0
p=bt-16
m.G0=p
*_i64(a,uint32(p)+8)=0
ao=1000000000
bu=Fn37745(m,0,ao,p+8)
a=m.M
c0= *_i64(a,uint32(p)+8)
ap=base.I64_div_u_s(c0,ao)
m.G0=p+16
aq= *_i64(a,uint32(b)+8)
if uint64(ap)<uint64(aq){c=Y
goto b
}
if 600<uint64(ap-aq){c=Y
goto b
}
bv= *_i32(a,uint32(l0)+32)
bw= *_i32(a,uint32(g)+148)
bx=m.T0[bw].(func(*base.Module,int32,int32,int32)int32)(m,bv,X+1,x)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx==0{goto B
}
j=0
bC=Fn18862(m,b+4376,b+32,4300)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC==0{goto C
}
bH=Fn18870(m,b+4376,2,1)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH==0{goto c
}
bJ=Fn18859(m,b+4376,3)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ==0{goto c
}
bL=Fn18870(m,b+4376,771,2)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL==0{goto c
}
bN=Fn18872(m,b+4376,24124128,32)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN==0{goto c
}
bP= *_i32(a,uint32(l0)+1948)
bQ=Fn18873(m,b+4376,l0+1916,bP,1)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ==0{goto c
}
bS= *_i32(a,uint32(l0)+608)
bT= *_i32(a,uint32(l0)+12)
bU= *_i32(a,uint32(bT)+96)
bV=m.T0[bU].(func(*base.Module,int32,int32,int32)int32)(m,bS,b+4376,b+20)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV==0{goto c
}
bX=Fn18870(m,b+4376,0,1)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX==0{goto c
}
bZ=Fn18859(m,b+4376,2)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ!=0{goto D
}
c:Fn18876(m,b+4376)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
Fn17928(m)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
Fn17929(m,9123752,1160,8957473)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
aa=0
Fn16899(m,l0,80,786691,aa,aa)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
c=j
goto b
y:u=8
f=b+u
e= *_i32(a,uint32(b)+uint32(_consts[86]))
cS=int64(*_u8(a,uint32(e)))
ah=cS<<56
*_i64(a,uint32(f))=ah
cT=int64(*_u8(a,uint32(e)+1))
ai=cT<<48|ah
*_i64(a,uint32(f))=ai
cU=int64(*_u8(a,uint32(e)+2))
aj=cU<<40|ai
*_i64(a,uint32(f))=aj
cV=int64(*_u8(a,uint32(e)+3))
ak=cV<<32|aj
*_i64(a,uint32(f))=ak
cW=int64(*_u8(a,uint32(e)+4))
al=cW<<24|ak
*_i64(a,uint32(f))=al
cX=int64(*_u8(a,uint32(e)+5))
am=cX<<16|al
*_i64(a,uint32(f))=am
cY=int64(*_u8(a,uint32(e)+6))
an=cY<<8|am
*_i64(a,uint32(f))=an
cZ=int64(*_u8(a,uint32(e)+7))
*_i32(a,uint32(b)+uint32(_consts[87]))=S-u
*_i32(a,uint32(b)+uint32(_consts[86]))=e+u
*_i64(a,uint32(f))=an|cZ
T=1
goto z
B:Fn17928(m)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn17929(m,9123752,1136,8957473)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
z=0
Fn16899(m,l0,47,308,z,z)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
c=z
goto b
C:Fn17928(m)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn17929(m,9123752,1146,8957473)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Z=0
Fn16899(m,l0,80,786691,Z,Z)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
c=j
goto b
D:b5=Fn18870(m,b+4376,43,2)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5==0{goto f
}
b7=Fn18859(m,b+4376,2)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7==0{goto f
}
c1=int64(*_i32(a,uint32(l0)+36))
b9=Fn18870(m,b+4376,c1,2)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9==0{goto f
}
cb=Fn18860(m,b+4376)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb!=0{goto E
}
f:Fn18876(m,b+4376)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
Fn17928(m)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
Fn17929(m,9123752,1168,8957473)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
ab=0
Fn16899(m,l0,80,786691,ab,ab)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
c=j
goto b
E:if bn&255==0{goto i
}
ch=Fn18870(m,b+4376,51,2)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ch==0{goto g
}
cj=Fn18859(m,b+4376,2)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if cj==0{goto g
}
c2=int64(*_u16(a,uint32(l0)+930))
cl=Fn18870(m,b+4376,c2,2)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if cl==0{goto g
}
cn=Fn18860(m,b+4376)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if cn!=0{goto i
}
g:Fn18876(m,b+4376)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
Fn17928(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
Fn17929(m,9123752,1177,8957473)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
ac=0
Fn16899(m,l0,80,786691,ac,ac)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
c=j
goto b
i:ct=Fn18870(m,b+4376,44,2)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if ct==0{goto d
}
cv=Fn18859(m,b+4376,2)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if cv==0{goto d
}
cx=Fn18873(m,b+4376,l,h,2)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx==0{goto d
}
cz=Fn18860(m,b+4376)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if cz==0{goto d
}
cB=Fn18860(m,b+4376)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if cB==0{goto d
}
cD=Fn18860(m,b+4376)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD==0{goto d
}
ad=b+24
if ad==0{goto F
}
cF= *_i32(a,uint32(b)+uint32(_consts[88]))
*_i32(a,uint32(ad))=cF
ae=1
G:if ae==0{goto d
}
cG=Fn18868(m,b+4376)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if cG!=0{goto H
}
d:Fn18876(m,b+4376)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
Fn17928(m)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
Fn17929(m,9123752,1190,8957473)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
af=0
Fn16899(m,l0,80,786691,af,af)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
c=j
goto b
H:cM= *_i32(a,uint32(b)+24)
cN=Fn16965(m,l0,W,o,b+32,cM)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN==0{c=j
goto b
}
A=1
*_i32(a,uint32(l0)+2248)=A
*_i32(a,uint32(l0)+1856)=A
c=A
goto b
F:ae=0
goto G
}
func Fn16926(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ao,ap,aq,ar,as,at,C,au,h,av,i,aw,ax,ay,az,aA int32
var D,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,l int32
var E,F,aP,G,aQ,aR,aS,aT,aU,aV,aW,aX,aY,H,aZ,a0 int32
var a1,n,a2,I,a3,a4,J,a5,a6,a7,a8,a9,o,ba,bb,bc int32
var bd,K,be,bf,L,bg,N,bh,bi,O,bj,bk,bl,bm,bn,bo int32
var bp,bq,br,bs,bt,bu,bv,bw,bx,p,P,Q,by,R,bz,bA int32
var bB,bC,bD,bE,bF,q,j,bG,bH,bI,e,r,bJ,bK,bL,bM int32
var bN,S,bO,bP,T,bQ,bR,bS,s,bT,U,bU,bV,V,bW,bX int32
var bY,bZ,b0,t,b1,W,b2,b3,u,b4,b5,b6,b7,v,b8,b9 int32
var ca,cb,X,cc,cd,Y,ce,cf,b,cg,c,Z,aa,ab,ch,ac int32
var ci,ad,cj,ck,w,cl,cm,cn,co,cp,cq,cr,cs,ct,ae,cu int32
var af,cv,f,cw,k,cx,cy,ag,cz,cA,ah,x,cB,cC,cD,ai int32
var cE,cF,cG,cH,cI,y,aj,cJ,cK,z,cL,g,cM,cN,cO,cP int32
var cQ,cR,cS,cT,cU,cV,cW,A,cX,cY,ak,cZ,c0,al,c1,c2 int32
var am,c3,c4,an,c5,d,B,c6 int32
_,_,_,_,_,_,_,_,_=aD,aK,aR,aU,bm,bt,bA,bD,cx
ao=m.G0
ap=m.G4
if ao-ap<65536{goto t
}
aq=m.G0
m.G0=aq-32
ar= *_i32(a,uint32(l0)+116)
switch ar-4{case 0,1:goto u
default:case 4,39:goto v
}
Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9121391,1159,8964121)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
C=0
Fn16899(m,l0,80,786691,C,C)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
B=0
j:c6=m.G0
m.G0=c6+32
return B
t:base.Wasm_trap_unreachable()
for{}
v:cg=m.G0
c=cg-16
m.G0=c
Z=0
*_i32(a,uint32(c)+12)=Z
*_i32(a,uint32(c)+8)=Z
switch l1-4{case 0:goto w
case 1:goto e
default:}
Fn17928(m)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
Fn17929(m,9121391,4223,8897441)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
an=0
Fn16899(m,l0,80,786691,an,an)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
d=0
d:m.G0=c+16
B=d
goto j
u:h=0
av=m.G0
i=av-16
m.G0=i
aw=int32(*_u8(a,uint32(l0)+2282))
if aw==2{goto x
}
bl= *_i32(a,uint32(l0)+52)
if bl==8{goto y
}
z:bm=Fn17932(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *_i32(a,uint32(l0)+1896)
bp= *_i32(a,uint32(bo)+676)
bq=Fn16367(m,l0,bp)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq<=0{goto A
}
bA=Fn17933(m)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *_i32(a,uint32(l0)+52)
if bC!=8{goto k
}
b=4
b:m.G0=i+16
B=b
goto j
a:return 0
c:b=2
goto b
x:ax= *_i32(a,uint32(l0)+1896)
ay= *_i32(a,uint32(ax)+668)
if ay==0{goto B
}
aC= *_i32(a,uint32(l0)+52)
if aC==8{goto C
}
D:aD=Fn17932(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l0)+1896)
aG= *_i32(a,uint32(aF)+668)
aH=Fn16365(m,l0,aG)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH<=0{goto E
}
aR=Fn17933(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(l0)+52)
if aT!=8{goto l
}
b=4
goto b
B:Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9121391,2308,8806613)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
D=0
Fn16899(m,l0,47,350,D,D)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
b=h
goto b
C: *_i32(a,uint32(l0)+52)=1
goto D
l:aW= *_i32(a,uint32(l0)+1896)
aX= *_i32(a,uint32(aW)+668)
aY= *_i32(a,uint32(l0)+4)
H=Fn16385(m,aX,i+12,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if H==0{goto F
}
I= *_i32(a,uint32(l0)+12)
a3= *_i32(a,uint32(I)+116)
a4=int32(*_u8(a,uint32(a3)+40))
if a4&8!=0{goto m
}
J= *_i32(a,uint32(I))
if J<772{goto m
}
if J!=65536{goto n
}
m:a5= *_i32(a,uint32(l0)+608)
a6= *_i32(a,uint32(a5)+20)
a7= *_i32(a,uint32(H)+4)
if a6&a7!=0{goto n
}
Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9121391,2342,8806613)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
o=0
Fn16899(m,l0,47,351,o,o)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
b=o
goto b
G:aU=Fn17933(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto l
E:aJ= *_i32(a,uint32(l0)+1952)
if aJ==0{goto G
}
aK=Fn17935(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9121391,2320,8806613)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l0)+1992)
l=24124156
H:E=l+8
F= *_i32(a,uint32(l+4))
if F==0{goto I
}
if aO!=F{l=E
goto H
}
I:aP= *_i32(a,uint32(E))
G=0
Fn16899(m,l0,aP,134,G,G)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
b=h
goto b
F:Fn17928(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn17929(m,9121391,2331,8806613)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
n=0
Fn16899(m,l0,47,247,n,n)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
b=n
goto b
n:bb= *_i32(a,uint32(l0)+1896)
bc= *_i32(a,uint32(bb)+672)
Fn20024(m,bc)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
K= *_i32(a,uint32(l0)+1896)
*_i32(a,uint32(K)+672)=0
be= *_i32(a,uint32(K)+676)
Fn19451(m,be,219)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
L= *_i32(a,uint32(l0)+1896)
*_i32(a,uint32(L)+676)=0
bg= *_i32(a,uint32(l0)+1992)
*_i32(a,uint32(L)+680)=bg
N= *_i32(a,uint32(l0)+12)
bh= *_i32(a,uint32(N)+116)
bi=int32(*_u8(a,uint32(bh)+40))
if bi&8!=0{goto c
}
O= *_i32(a,uint32(N))
if O<772{goto c
}
if O==65536{goto c
}
bj=Fn16497(m,l0,l0+1788,64,l0+1852)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj!=0{goto c
}
b=0
goto b
y: *_i32(a,uint32(l0)+52)=1
goto z
k:bF= *_i32(a,uint32(l0)+1896)
q= *_i32(a,uint32(bF)+676)
j=0
if q==j{e=j
goto o
}
bG= *_i32(a,uint32(q))
if bG<=j{e=j
goto o
}
bH= *_i32(a,uint32(q)+4)
bI= *_i32(a,uint32(bH+0))
e=bI
o:r=Fn19828(m,e)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if r!=0{goto J
}
K:Fn17928(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
Fn17929(m,9121391,2515,8897505)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
S=0
Fn16899(m,l0,80,239,S,S)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
b=h
goto b
L:bD=Fn17933(m)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto k
A:bs= *_i32(a,uint32(l0)+1952)
if bs==0{goto L
}
bt=Fn17935(m)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Fn17928(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Fn17929(m,9121391,2498,8897505)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(l0)+1992)
p=24124156
M:P=p+8
Q= *_i32(a,uint32(p+4))
if Q==0{goto N
}
if bx!=Q{p=P
goto M
}
N:by= *_i32(a,uint32(P))
R=0
Fn16899(m,l0,by,134,R,R)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
b=h
goto b
O:bP= *_i32(a,uint32(l0)+4)
T=Fn16385(m,r,i+8,bP)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if T==0{goto P
}
U= *_i32(a,uint32(l0)+12)
bU= *_i32(a,uint32(U)+116)
bV=int32(*_u8(a,uint32(bU)+40))
if bV&8!=0{goto p
}
V= *_i32(a,uint32(U))
if V<772{goto p
}
if V!=65536{goto q
}
p:bW= *_i32(a,uint32(l0)+608)
bX= *_i32(a,uint32(bW)+20)
bY= *_i32(a,uint32(T)+4)
if bX&bY!=0{goto q
}
Fn17928(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn17929(m,9121391,2532,8897505)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
t=0
Fn16899(m,l0,47,383,t,t)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b=t
goto b
J:bK=Fn18569(m,r)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK==0{goto O
}
goto K
P:Fn17928(m)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn17929(m,9121391,2522,8897505)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
s=0
Fn16899(m,l0,47,247,s,s)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
b=s
goto b
q:W= *_i32(a,uint32(e)+112)
*_i32(a,uint32(e)+112)=W+1
if base.B2i32(0<W)==0{goto Q
}
b5= *_i32(a,uint32(l0)+1896)
b6= *_i32(a,uint32(b5)+672)
Fn20024(m,b6)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
v= *_i32(a,uint32(l0)+1896)
*_i32(a,uint32(v)+672)=e
b8= *_i32(a,uint32(l0)+1992)
*_i32(a,uint32(v)+680)=b8
b9= *_i32(a,uint32(v)+668)
Fn18570(m,b9)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb= *_i32(a,uint32(l0)+1896)
*_i32(a,uint32(cb)+668)=0
X= *_i32(a,uint32(l0)+12)
cc= *_i32(a,uint32(X)+116)
cd=int32(*_u8(a,uint32(cc)+40))
if cd&8!=0{goto c
}
Y= *_i32(a,uint32(X))
if Y<772{goto c
}
if Y==65536{goto c
}
ce=Fn16497(m,l0,l0+1788,64,l0+1852)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce!=0{goto c
}
b=0
goto b
Q:Fn17928(m)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
Fn17929(m,9121391,2538,8897505)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
u=0
Fn16899(m,l0,80,786691,u,u)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b=u
goto b
e:cu= *_i32(a,uint32(l0)+4)
af= *_i32(a,uint32(cu)+132)
if af==0{goto R
}
cv= *_i32(a,uint32(l0)+32)
f=m.T0[af].(func(*base.Module,int32,int32,int32)int32)(m,cv,c+12,c+8)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if f<0{goto S
}
k=1
*_i32(a,uint32(l0)+52)=k
cx=base.B2i32(f!=k)
if f!=k{goto g
}
cy= *_i32(a,uint32(c)+8)
if cy==0{goto g
}
ag= *_i32(a,uint32(c)+12)
if ag==0{goto g
}
cz=Fn16539(m,l0,ag)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if cz!=0{goto T
}
U:g=0
f:cM= *_i32(a,uint32(c)+12)
Fn20024(m,cM)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO= *_i32(a,uint32(c)+8)
Fn18570(m,cO)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if g==0{goto h
}
cQ=Fn16640(m,l0,0)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if cQ==0{goto h
}
cS= *_i32(a,uint32(l0)+716)
if cS==0{goto h
}
cT= *_i32(a,uint32(l0)+1784)
cU= *_i32(a,uint32(cT)+16)
if cU&196609==0{goto r
}
cV=Fn16633(m,l0,-2)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if cV!=0{goto r
}
h:A=0
*_i32(a,uint32(l0)+2260)=A
*_i32(a,uint32(l0)+644)=2
cX=Fn16317(m,l0,A)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX==0{d=A
goto d
}
r:ak= *_i32(a,uint32(l0)+12)
cZ= *_i32(a,uint32(ak)+116)
c0=int32(*_u8(a,uint32(cZ)+40))
if c0&8!=0{goto i
}
al= *_i32(a,uint32(ak))
if al<772{goto i
}
if al==65536{goto i
}
c1=int32(*_u8(a,uint32(l0)+2012))
if c1&1==0{goto V
}
i: *_i32(a,uint32(l0)+2260)=0
V:c2= *_i32(a,uint32(l0)+2616)
if c2==4{goto W
}
am=2
X:d=am
goto d
w:aa= *_i32(a,uint32(l0)+1784)
ab= *_i32(a,uint32(aa)+52)
if ab!=0{goto Y
}
Z:cm=Fn16640(m,l0,0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if cm==0{goto e
}
co= *_i32(a,uint32(l0)+716)
if co==0{goto e
}
cp= *_i32(a,uint32(l0)+1784)
cq= *_i32(a,uint32(cp)+16)
if cq&196609!=0{goto aa
}
ab:ct= *_i32(a,uint32(l0)+2616)
if ct==4{goto ac
}
ae=2
ad:d=ae
goto d
Y:ch= *_i32(a,uint32(aa)+56)
ac=m.T0[ab].(func(*base.Module,int32,int32)int32)(m,l0,ch)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ac<0{goto ae
}
if ac==0{goto af
}
*_i32(a,uint32(l0)+52)=1
goto Z
ae:ad=4
*_i32(a,uint32(l0)+52)=ad
d=ad
goto d
af:Fn17928(m)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
Fn17929(m,9121391,4164,8897441)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
w=0
Fn16899(m,l0,80,234,w,w)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
d=w
goto d
aa:cr=Fn16633(m,l0,-2)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if cr==0{goto e
}
goto ab
ac:ae=1
goto ad
R: *_i32(a,uint32(l0)+52)=1
g=0
goto f
S: *_i32(a,uint32(l0)+52)=4
d=5
goto d
g:if f!=k{g=f
goto f
}
Fn17928(m)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
Fn17929(m,9121391,4198,8897441)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
z=0
Fn17930(m,20,106,z,z)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
g=z
goto f
T:ah= *_i32(a,uint32(c)+8)
x=0
if l0==x{y=x
goto s
}
cB= *_i32(a,uint32(l0))
if cB!=0{y=x
goto s
}
if ah==0{goto ag
}
cF= *_i32(a,uint32(l0)+1784)
cG= *_i32(a,uint32(l0)+4)
cH=Fn16541(m,cF,ah,cG)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
y=cH
s:aj=y
ah:if aj!=0{g=1
goto f
}
goto U
ag:Fn17928(m)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
Fn17929(m,9134436,163,8418777)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
ai=0
Fn17930(m,20,786690,ai,ai)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
aj=0
goto ah
W:am=1
goto X
}
func Fn17696(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,T,aK,aL,aM,U,aN,aO,aP,aQ,V,aR,i,aS,W,x int32
var aT,aU,X,aV,aW,aX,Y,aY,aZ,f,e,a0,a1,a2,F,a3 int32
var d,g,v,a4,a5,a6,a7,a8,Z,aa,a9,ba,bb,ab,bc,bd int32
var w,be,bf,bg,ac,bh,bi,G,bj,bk,bl,bm,ad,bn,bo,ae int32
var bp,bq,br,af,bs,bt,l,bu,bv,bw,ag,bx,by,bz,bA,A int32
var bB,bC,bD,bE,bF,bG,bH,ah,y,B,bI,bJ,ai,bK,bL,aj int32
var bM,bN,bO,ak,bP,bQ,bR,bS,H,bT,bU,bV,bW,al,bX,bY int32
var am,bZ,b0,b1,b2,I,b3,b4,b5,an,b6,b7,ao,b8,b9,ca int32
var ap,cb,cc,cd,ce,aq,cf,cg,ch,ci,cj,ck,cl,J,cm,C int32
var n,cn,co,K,z,cp,h,cq,ar,cr,cs,ct,cu,o,j,cv int32
var k,cw,as,cx,at,cy,au,D,av,cz,cA,cB,cC,cD,cE,L int32
var cF,N,cG,O,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,aw int32
var cS,ax,cT,ay,P,cU,cV,cW,az,cX,cY,aA,aB,aC,cZ,aD int32
var aE,aF,c0,p,q,r,s,t,c1,c2,aG,c3,Q,R,S,c4 int32
var c5,c6,c7,b,c,c8,c9,aH,da,aI,db,E,dc,aJ int32
u=0
if l1==u{goto n
}
aO= *_i32(a,uint32(l1))
switch aO{case 0:goto o
case 1:goto p
default:i=l1
}
d:aS= *_i32(a,uint32(l0)+20)
if aS==1{goto q
}
*_i32(a,uint32(i))=1
aZ=m.G0
f=aZ-16
m.G0=f
*_i32(a,uint32(f))=0
e=Fn17099(m,24167128)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if e==0{goto r
}
*_i32(a,uint32(e))=1
d=524304
g=396
if l0==0{b=g
c=d
goto b
}
v= *_i32(a,uint32(e)+4)
if v==0{b=g
c=d
goto b
}
a4= *_i32(a,uint32(v))
Fn17014(m,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(v)+4)
Fn17124(m,a6)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(a8)+4)
aa=Fn19055(m,Z)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(v))=aa
if aa==0{goto s
}
switch Z-406{case 0:goto t
case 1:goto u
default:}
Fn17928(m)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
Fn17929(m,9135555,290,9019880)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
aq=0
Fn17930(m,16,131,aq,aq)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
Fn17307(m,0)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
b=g
c=d
b:Fn17928(m)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
Fn17929(m,9135555,b,8551931)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
aH=0
Fn17930(m,16,c,aH,aH)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
aI=e
v:Fn17094(m,aI,24167128)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
E=0
h:m.G0=f+16
*_i32(a,uint32(i)+4)=E
if E!=0{aJ=i
goto w
}
i:Fn17094(m,i,24167288)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
aJ=0
w:return aJ
n:T=Fn17099(m,24167288)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if T!=0{i=T
goto d
}
Fn17928(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn17929(m,9135555,466,8551870)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
U=0
Fn17930(m,16,524301,U,U)
a=m.M
aN=m.ExcPending
if aN==0{return 0
}
a:return 0
p:V= *_i32(a,uint32(l1)+4)
if V==0{i=l1
goto d
}
Fn17094(m,V,24167128)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
i=l1
goto d
o:aP= *_i32(a,uint32(l1)+4)
Fn17014(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
i=l1
goto d
q:W= *_i32(a,uint32(l0)+16)
if W==0{goto i
}
x=Fn19055(m,W)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if x!=0{goto x
}
y:Fn17014(m,x)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17928(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn17929(m,9135555,487,8551870)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Y=0
Fn17930(m,16,167,Y,Y)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto i
z: *_i32(a,uint32(i)+4)=x
*_i32(a,uint32(i))=0
return i
x:if x==0{goto A
}
aU= *_i32(a,uint32(x)+12)
X=aU
B:if X!=0{goto z
}
goto y
A:X=0
goto B
r:Fn17928(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17929(m,9135555,385,8551931)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
F=0
Fn17930(m,16,524301,F,F)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
aI=F
goto v
s:Fn17928(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn17929(m,9135555,194,9019880)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
ab=0
Fn17930(m,16,524296,ab,ab)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn17307(m,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
b=g
c=d
goto b
f:Fn17307(m,J)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
C=402
n= *_i32(a,uint32(e)+8)
if n==0{b=C
c=d
goto b
}
cn= *_i32(a,uint32(n))
if cn==0{b=C
c=d
goto b
}
co= *_i32(a,uint32(n)+4)
if co==0{b=C
c=d
goto b
}
K=524291
z=Fn17308(m)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if z==0{goto j
}
h=Fn17308(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if h==0{goto j
}
ar=0
cr=Fn17769(m,l0,ar,z,h,ar)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if cr==0{goto C
}
ct=Fn17770(m,l0)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
o=base.I32_div_s(ct+7,int32(8))
j=Fn18826(m,o,9135555,328)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if j==0{goto D
}
k=Fn18826(m,o,9135555,329)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if k==0{goto E
}
as=333
if o<0{goto F
}
cx=Fn17320(m,z,j,o,0,1)
a=m.M
at=cx
G:if at<0{p=h
q=as
r=j
s=k
t=K
goto c
}
if o<0{goto H
}
cy=Fn17320(m,h,k,o,0,1)
a=m.M
au=cy
I:if au<0{p=h
q=as
r=j
s=k
t=K
goto c
}
D=524301
av=340
cz= *_i32(a,uint32(n))
cA=Fn17049(m,cz,j,o)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if cA==0{p=h
q=av
r=j
s=k
t=D
goto c
}
cC= *_i32(a,uint32(n)+4)
cD=Fn17049(m,cC,k,o)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD==0{p=h
q=av
r=j
s=k
t=D
goto c
}
L= *_i32(a,uint32(n)+8)
cF= *_i32(a,uint32(l0)+32)
if cF!=0{goto J
}
Fn17052(m,L)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
*_i32(a,uint32(n)+8)=0
K:Fn18829(m,j,9135555,365)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
Fn18829(m,k,9135555,366)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
Fn17307(m,z)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
Fn17307(m,h)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
aw= *_i32(a,uint32(l0)+4)
if aw==0{goto L
}
cS= *_i32(a,uint32(l0)+28)
ax=Fn17795(m,l0,aw,cS,f,0)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if ax<=0{goto M
}
ay= *_i32(a,uint32(e)+12)
if ay!=0{az=ay
goto k
}
P=Fn17054(m,4)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
*_i32(a,uint32(e)+12)=P
if P!=0{az=P
goto k
}
cV= *_i32(a,uint32(f))
Fn18829(m,cV,9135555,420)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
b=421
c=524301
goto b
l:J=0
goto f
N:ch= *_i32(a,uint32(f)+12)
*_i32(a,uint32(I))=ch
ci= *_i32(a,uint32(l)+8)
cj= *_i32(a,uint32(f)+8)
*_i32(a,uint32(ci)+4)=cj
ck= *_i32(a,uint32(l)+8)
cl= *_i32(a,uint32(f)+4)
*_i32(a,uint32(ck)+8)=cl
goto l
u:l=Fn17099(m,24167484)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(v)+4)=l
if l==0{goto O
}
bz=Fn17770(m,l0)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(l))=bz
A=0
bB= *_i32(a,uint32(l0))
bC= *_i32(a,uint32(bB)+4)
if bC!=407{y=A
goto e
}
bD= *_i32(a,uint32(l0)+44)
if bD==0{y=A
goto e
}
bE= *_i32(a,uint32(l0)+48)
if bE==0{y=A
goto e
}
bF= *_i32(a,uint32(l0)+52)
if bF==0{goto P
}
bG= *_i32(a,uint32(l0)+56)
if bG==0{y=A
goto e
}
bH= *_i32(a,uint32(l0)+60)
if bH!=0{goto Q
}
ah=683
R:y=ah
e:B=y
S:if B==0{goto T
}
aj=Fn19055(m,B)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(l)+4)=aj
if aj==0{goto U
}
switch B-682{case 0:goto V
case 1:goto W
default:}
ao=Fn17099(m,24126320)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(l)+8)=ao
if ao!=0{J=0
goto f
}
Fn17928(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
Fn17929(m,9135555,283,9019880)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
ap=0
Fn17930(m,16,524301,ap,ap)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn17307(m,0)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
b=g
c=d
goto b
t:w=Fn17308(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if w==0{goto X
}
G=0
bj=Fn17769(m,l0,w,G,G,G)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{goto Y
}
ae=Fn17002(m,w,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(v)+4)=ae
if ae!=0{J=w
goto f
}
Fn17928(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn17929(m,9135555,211,9019880)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
af=0
Fn17930(m,16,524301,af,af)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn17307(m,w)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
b=g
c=d
goto b
X:Fn17928(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn17929(m,9135555,200,9019880)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
ac=0
Fn17930(m,16,524291,ac,ac)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn17307(m,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
b=g
c=d
goto b
Y:Fn17928(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn17929(m,9135555,205,9019880)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
ad=0
Fn17930(m,16,524304,ad,ad)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn17307(m,w)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
b=g
c=d
goto b
O:Fn17928(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Fn17929(m,9135555,229,9019880)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
ag=0
Fn17930(m,16,524301,ag,ag)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn17307(m,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
b=g
c=d
goto b
P:B=682
goto S
Q:ah=0
goto R
T:Fn17928(m)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Fn17929(m,9135555,238,9019880)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
ai=0
Fn17930(m,16,524304,ai,ai)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn17307(m,0)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
b=g
c=d
goto b
U:Fn17928(m)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
Fn17929(m,9135555,243,9019880)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
ak=0
Fn17930(m,16,524296,ak,ak)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn17307(m,0)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
b=g
c=d
goto b
W:b1=Fn17786(m,l0,f+12,f+8,f+4)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1!=0{goto Z
}
aa:Fn17307(m,0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b=g
c=d
goto b
V:bR=Fn17785(m,l0,f+12)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR!=0{goto ab
}
ac:Fn17307(m,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b=g
c=d
goto b
ab:H=Fn17054(m,2)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*_i32(a,uint32(l)+8)=H
if H!=0{goto ad
}
al=255
ae:Fn17928(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn17929(m,9135555,al,9019880)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
am=0
Fn17930(m,16,524301,am,am)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto ac
ad:bU= *_i32(a,uint32(f)+12)
bV=Fn17000(m,H,bU)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV!=0{goto l
}
al=259
goto ae
Z:I=Fn17099(m,24167388)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*_i32(a,uint32(l)+8)=I
if I!=0{goto N
}
Fn17928(m)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn17929(m,9135555,270,9019880)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
an=0
Fn17930(m,16,524301,an,an)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto aa
g:Fn18829(m,R,9135555,365)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
Fn18829(m,S,9135555,366)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
Fn17307(m,z)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
Fn17307(m,Q)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
b=C
c=d
goto b
c:Fn17928(m)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
Fn17929(m,9135555,q,8873776)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
aG=0
Fn17930(m,16,t,aG,aG)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
Q=p
R=r
S=s
goto g
j:p=0
q=312
r=u
s=u
t=K
goto c
C:p=h
q=318
r=u
s=u
t=524304
goto c
D:Q=h
R=0
S=u
goto g
E:Q=h
R=j
S=0
goto g
F:at= -1
goto G
H:au= -1
goto I
J:if L!=0{O=L
goto m
}
N=Fn17054(m,3)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
*_i32(a,uint32(n)+8)=N
if N!=0{O=N
goto m
}
p=h
q=348
r=j
s=k
t=D
goto c
m:cH= *_i32(a,uint32(O)+12)
*_i32(a,uint32(O)+12)=0|cH&-16|8
cI= *_i32(a,uint32(n)+8)
cJ= *_i32(a,uint32(l0)+32)
cK= *_i32(a,uint32(l0)+36)
cL=Fn17049(m,cI,cJ,cK)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL!=0{goto K
}
p=h
q=354
r=j
s=k
t=D
goto c
L:b=408
c=113
goto b
M:b=416
c=d
goto b
k:cX= *_i32(a,uint32(f))
Fn17053(m,az,cX,ax)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
aA= *_i32(a,uint32(l0)+8)
if aA==0{goto af
}
aB= *_i32(a,uint32(e)+16)
aC=Fn17002(m,aA,aB)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
*_i32(a,uint32(e)+16)=aC
if aC==0{goto ag
}
aD= *_i32(a,uint32(l0)+12)
if aD==0{E=e
goto h
}
aE= *_i32(a,uint32(e)+20)
aF=Fn17002(m,aD,aE)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
*_i32(a,uint32(e)+20)=aF
if aF!=0{E=e
goto h
}
*_i32(a,uint32(e)+20)=aE
b=445
c=524301
goto b
af:b=429
c=d
goto b
ag: *_i32(a,uint32(e)+16)=aB
b=435
c=524301
goto b
}
func Fn18646(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,aa,s,ab,b,ac,ad,ae,af,ag,ah,x,ai,K,aj,y int32
var z,c,d,e,p,f,g,h,ak,al,am,an,ao,ap,aq,ar int32
var as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX int32
var aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd int32
var be,bf,bg,bh,bi,bj,bk,bl,bm,i,j,k,l,n,o,t int32
var u,A,B,C,D,L,bn,bo,bp,bq,br,E,F,G,H,N int32
var bs,bt,bu,bv,bw,bx,by,I,bz,O,P,bA,bB,J,bC,Q int32
var R,bD,bE,bF,bG,bH,bI,bJ,bK,bL,S,bM,bN,T,bO,bP int32
var U,bQ,bR,V,bS,q,r,bT,bU,bV,W,bW,X,Y,Z,bX int32
var bY,bZ,b0,b1,v int32
w=0
aa=m.G0
s=aa-16
m.G0=s
ab= *_i32(a,uint32(l1)+8)
b=Fn18827(m,148,9131334,35)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
if b!=0{goto p
}
q:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
Fn17929(m,9131334,68,8775637)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
x=0
Fn17930(m,6,524294,x,x)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
v=x
f:m.G0=s+16
return v
r: *_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+12)=l2
K=Fn18744(m,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto c
}
*_i32(a,uint32(b)+4)=K
if K!=0{goto s
}
t:X= *_i32(a,uint32(b)+16)
Y=1
*_i32(a,uint32(b)+16)=X-Y
Z=0
if Y<X{v=Z
goto f
}
bX= *_i32(a,uint32(b)+4)
Fn18829(m,bX,9131334,464)
a=m.M
bY=m.ExcPending
if bY!=0{goto c
}
bZ= *_i32(a,uint32(b)+12)
Fn18963(m,bZ)
a=m.M
b0=m.ExcPending
if b0!=0{goto c
}
Fn18829(m,b,9131334,467)
a=m.M
b1=m.ExcPending
if b1==0{v=Z
goto f
}
c:return 0
p: *_i32(a,uint32(b)+16)=1
ad=Fn18966(m,l2)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
if ad!=0{goto r
}
Fn18829(m,b,9131334,43)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
goto q
s:y= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+8)=y
z=0
c=z
d=z
e=z
p=ab
f=w
g=w
h=w
u:ak= *_i32(a,uint32(p))
switch ak{case 0:goto v
case 1:goto w
case 2:goto x
case 3:goto y
case 4:goto z
case 5:goto A
case 6:goto B
case 7:goto C
case 8:goto D
case 9:goto E
case 10:goto F
case 11:goto G
case 12:goto H
case 13:goto I
case 14:goto J
case 15:goto K
case 16:goto L
case 17:goto M
case 18:goto N
case 19:goto O
case 20:goto P
case 21:goto Q
case 22:goto R
case 23:goto S
case 24:goto T
case 25:goto U
case 26:goto V
case 27:goto W
case 28:goto X
case 29:goto Y
case 30:goto Z
case 31:goto aa
case 32:goto ab
default:i=c
j=d
k=e
l=f
n=g
o=h
}
a:c=i
d=j
e=k
p=p+8
f=l
g=n
h=o
goto u
v:if e!=2{goto ac
}
t=8608556
u=310
if c&-3!=0{q=u
r=t
goto b
}
if f&-3!=0{q=u
r=t
goto b
}
if g&-3!=0{q=u
r=t
goto b
}
if h&-3!=0{q=u
r=t
goto b
}
if d==0{goto ad
}
A=8608702
B=329
C= *_i32(a,uint32(b)+24)
D= *_i32(a,uint32(b)+28)
if D!=0{goto ae
}
L=C
af:if L!=0{q=B
r=A
goto b
}
bn= *_i32(a,uint32(b)+32)
if bn!=0{goto ag
}
if D!=0{goto i
}
bq= *_i32(a,uint32(b)+36)
if bq!=0{goto i
}
if C!=0{goto d
}
br= *_i32(a,uint32(b)+40)
if br==0{goto d
}
ah:q=340
r=8608322
b:Fn17928(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto c
}
Fn17929(m,9131334,q,8775637)
a=m.M
bU=m.ExcPending
if bU!=0{goto c
}
bV= *_i32(a,uint32(b)+4)
if y!=0{goto ai
}
W=9844351
aj: *_i32(a,uint32(s)+4)=W
*_i32(a,uint32(s))=bV
Fn17930(m,6,193,r,s)
a=m.M
bW=m.ExcPending
if bW!=0{goto c
}
goto t
V:bl= *_i32(a,uint32(b)+144)
if bl!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
bm= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+144)=bm
i=c
j=d
k=e
l=f
n=g
o=h
goto a
U:bj= *_i32(a,uint32(b)+140)
if bj!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
bk= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+140)=bk
i=c
j=d
k=e
l=f
n=g
o=h+1
goto a
T:bh= *_i32(a,uint32(b)+136)
if bh!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
bi= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+136)=bi
i=c
j=d
k=e
l=f
n=g
o=h+1
goto a
S:bf= *_i32(a,uint32(b)+132)
if bf!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
bg= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+132)=bg
i=c
j=d
k=e
l=f
n=g+1
o=h
goto a
R:bd= *_i32(a,uint32(b)+128)
if bd!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
be= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+128)=be
i=c
j=d
k=e
l=f
n=g+1
o=h
goto a
Q:bb= *_i32(a,uint32(b)+124)
if bb!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
bc= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+124)=bc
i=c
j=d
k=e
l=f+1
n=g
o=h
goto a
P:a9= *_i32(a,uint32(b)+120)
if a9!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
ba= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+120)=ba
i=c
j=d
k=e
l=f+1
n=g
o=h
goto a
O:a7= *_i32(a,uint32(b)+116)
if a7!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
a8= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+116)=a8
i=c+1
j=d
k=e
l=f
n=g
o=h
goto a
N:a5= *_i32(a,uint32(b)+112)
if a5!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
a6= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+112)=a6
i=c+1
j=d
k=e
l=f
n=g
o=h
goto a
M:a3= *_i32(a,uint32(b)+108)
if a3!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
a4= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+108)=a4
i=c
j=d
k=e
l=f
n=g
o=h
goto a
L:a1= *_i32(a,uint32(b)+104)
if a1!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
a2= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+104)=a2
i=c
j=d
k=e+1
l=f
n=g
o=h
goto a
K:aZ= *_i32(a,uint32(b)+100)
if aZ!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
a0= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+100)=a0
i=c
j=d
k=e
l=f
n=g
o=h
goto a
J:aX= *_i32(a,uint32(b)+96)
if aX!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
aY= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+96)=aY
i=c
j=d
k=e
l=f
n=g
o=h
goto a
I:aV= *_i32(a,uint32(b)+92)
if aV!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
aW= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+92)=aW
i=c
j=d
k=e
l=f
n=g
o=h
goto a
H:aT= *_i32(a,uint32(b)+88)
if aT!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
aU= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+88)=aU
i=c
j=d+1
k=e
l=f
n=g
o=h
goto a
G:aR= *_i32(a,uint32(b)+84)
if aR!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
aS= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+84)=aS
i=c
j=d
k=e
l=f
n=g
o=h
goto a
F:aP= *_i32(a,uint32(b)+80)
if aP!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
aQ= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+80)=aQ
i=c
j=d
k=e
l=f
n=g
o=h
goto a
E:aN= *_i32(a,uint32(b)+76)
if aN!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
aO= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+76)=aO
i=c
j=d
k=e
l=f
n=g
o=h
goto a
D:aL= *_i32(a,uint32(b)+72)
if aL!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
aM= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+72)=aM
i=c
j=d+1
k=e
l=f
n=g
o=h
goto a
C:aJ= *_i32(a,uint32(b)+68)
if aJ!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
aK= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+68)=aK
i=c
j=d
k=e
l=f
n=g
o=h
goto a
B:aH= *_i32(a,uint32(b)+64)
if aH!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
aI= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+64)=aI
i=c
j=d+1
k=e
l=f
n=g
o=h
goto a
ab:aF= *_i32(a,uint32(b)+60)
if aF!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
aG= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+60)=aG
i=c
j=d
k=e
l=f
n=g
o=h
goto a
aa:aD= *_i32(a,uint32(b)+56)
if aD!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
aE= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+56)=aE
i=c
j=d
k=e
l=f
n=g
o=h
goto a
Z:aB= *_i32(a,uint32(b)+52)
if aB!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
aC= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+52)=aC
i=c
j=d+1
k=e
l=f
n=g
o=h
goto a
A:az= *_i32(a,uint32(b)+48)
if az!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
aA= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+48)=aA
i=c
j=d
k=e
l=f
n=g
o=h
goto a
z:ax= *_i32(a,uint32(b)+44)
if ax!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
ay= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+44)=ay
i=c
j=d+1
k=e
l=f
n=g
o=h
goto a
Y:av= *_i32(a,uint32(b)+40)
if av!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
aw= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+40)=aw
i=c
j=d
k=e
l=f
n=g
o=h
goto a
X:at= *_i32(a,uint32(b)+36)
if at!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
au= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+36)=au
i=c
j=d
k=e
l=f
n=g
o=h
goto a
W:ar= *_i32(a,uint32(b)+32)
if ar!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
as= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+32)=as
i=c
j=d+1
k=e
l=f
n=g
o=h
goto a
y:ap= *_i32(a,uint32(b)+28)
if ap!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
aq= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+28)=aq
i=c
j=d
k=e
l=f
n=g
o=h
goto a
x:an= *_i32(a,uint32(b)+24)
if an!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
ao= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+24)=ao
i=c
j=d+1
k=e
l=f
n=g
o=h
goto a
w:al= *_i32(a,uint32(b)+20)
if al!=0{i=c
j=d
k=e
l=f
n=g
o=h
goto a
}
am= *_i32(a,uint32(p+4))
*_i32(a,uint32(b)+20)=am
i=c
j=d
k=e+1
l=f
n=g
o=h
goto a
ac:q=296
r=8607985
goto b
ad:q=315
r=8608367
goto b
ae:L=0
goto af
d:E=8608631
F=353
G= *_i32(a,uint32(b)+44)
H= *_i32(a,uint32(b)+48)
if H!=0{goto ak
}
N=G
al:if N!=0{q=F
r=E
goto b
}
bs= *_i32(a,uint32(b)+52)
if bs!=0{goto am
}
if H!=0{goto j
}
bv= *_i32(a,uint32(b)+56)
if bv!=0{goto j
}
if G!=0{goto e
}
bw= *_i32(a,uint32(b)+60)
if bw==0{goto e
}
an:q=363
r=8608249
goto b
ag:if D!=0{goto d
}
bo= *_i32(a,uint32(b)+36)
if bo==0{q=B
r=A
goto b
}
bp= *_i32(a,uint32(b)+40)
if bp!=0{goto d
}
q=B
r=A
goto b
i:if C==0{goto ah
}
goto d
ak:N=0
goto al
e:bx= *_i32(a,uint32(b)+64)
if bx==0{goto k
}
by= *_i32(a,uint32(b)+68)
if by!=0{goto k
}
q=374
r=8608527
goto b
am:if H!=0{goto e
}
bt= *_i32(a,uint32(b)+56)
if bt==0{q=F
r=E
goto b
}
bu= *_i32(a,uint32(b)+60)
if bu!=0{goto e
}
q=F
r=E
goto b
j:if G==0{goto an
}
goto e
k:I= *_i32(a,uint32(b)+72)
if I==0{goto l
}
bz= *_i32(a,uint32(b)+84)
if bz!=0{goto l
}
O=8608667
P=385
bA= *_i32(a,uint32(b)+76)
if bA==0{q=P
r=O
goto b
}
bB= *_i32(a,uint32(b)+80)
if bB==0{q=P
r=O
goto b
}
l:J= *_i32(a,uint32(b)+88)
if J==0{goto m
}
bC= *_i32(a,uint32(b)+100)
if bC!=0{goto m
}
Q=8608594
R=396
bD= *_i32(a,uint32(b)+92)
if bD==0{q=R
r=Q
goto b
}
bE= *_i32(a,uint32(b)+96)
if bE==0{q=R
r=Q
goto b
}
m:bF= *_i32(a,uint32(b)+84)
if bF!=0{goto n
}
bG= *_i32(a,uint32(b)+76)
if bG!=0{goto n
}
if I!=0{goto g
}
bH= *_i32(a,uint32(b)+80)
if bH==0{goto g
}
ao:q=409
r=8608176
goto b
g:bI= *_i32(a,uint32(b)+100)
if bI!=0{goto o
}
bJ= *_i32(a,uint32(b)+92)
if bJ!=0{goto o
}
if J!=0{goto h
}
bK= *_i32(a,uint32(b)+96)
if bK==0{goto h
}
ap:q=419
r=8608061
goto b
n:if I==0{goto ao
}
goto g
h:bL= *_i32(a,uint32(b)+36)
S=0
bM= *_i32(a,uint32(b)+40)
if base.B2i32(bL==S)==base.B2i32(bM!=S){goto aq
}
bN= *_i32(a,uint32(b)+56)
T=0
bO= *_i32(a,uint32(b)+60)
if base.B2i32(bN==T)==base.B2i32(bO!=T){goto ar
}
bP= *_i32(a,uint32(b)+76)
U=0
bQ= *_i32(a,uint32(b)+80)
if base.B2i32(bP==U)==base.B2i32(bQ!=U){goto as
}
bR= *_i32(a,uint32(b)+92)
V=0
bS= *_i32(a,uint32(b)+96)
if base.B2i32(bR==V)^base.B2i32(bS!=V)!=0{goto at
}
q=443
r=8609030
goto b
o:if J==0{goto ap
}
goto h
aq:q=425
r=8609221
goto b
ar:q=431
r=8609095
goto b
as:q=437
r=8609161
goto b
at:v=b
goto f
ai:W=y
goto aj
}
func Fn24207(m*base.Module,l0 int32)int32{a:=m.M
var b0,b1,b2,b,aB,b3,aC,aD,z,aE,c,O,aF,aG,P,b4 int32
var b5,b6,b7,aH,s,aI,b8,b9,ca,cb,aJ,Q,aK,cc,cd,ce int32
var cf,cg,ch,ci,cj,ck,cl,cm,cn,co,aL,aM,aN,A,cp,cq int32
var aO,aP,B,cr,R,C,aQ,aR,S,cs,ct,cu,aS,aT,T,cv int32
var g,D,cw,U,V,W,X,aU,aV,aW,Y,aX,E,Z,cx,aY int32
var cy,aZ,cz,cA,aa,cB,cC,a0,a1,cD,F,ab,a2,a3,cE,cF int32
var cG,cH,h,a4,cI,cJ,a5,t,u,cK,d,a6,ac,a7,a8,a9 int32
var i,ad,ba,bb,bc,ae,bd,v,be,G,bf,af,bg,bh,ag,H int32
var bi,bj,bk,bl,bm,bn,cL,bo,j,cM,ah,bp,e,cN,cO,cP int32
var k,ai,bq,br,bs,aj,bt,w,bu,I,bv,ak,bw,bx,al,J int32
var by,bz,bA,bB,bC,bD,cQ,bE,l,bF,cR,am,cS,x,cT,bG int32
var bH,cU,bI,cV,cW,cX,bJ,cY,bK,bL,cZ,c0,c1,c2,bM,an int32
var bN,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de,df,bO,ao int32
var p,ap,K,dg,dh,bP,bQ,aq,di,bR,bS,dj,ar,as,at,bT int32
var bU,bV,au,bW,av,dk,n,o,dl,L,dm,aw,ax,ay,az,bX int32
var f int32
var dn,bY,do,y,N,aA,q,dp,r,dq,dr,bZ,ds,dt,du int64
_,_,_,_,_=b4,ci,ck,c9,db
b0=m.G0
b1=m.G4
if b0-b1<65536{goto t
}
b2=m.G0
b=b2-32
m.G0=b
aB= *_i32(a,uint32(l0)+8)
b3= *_i32(a,uint32(aB)+16)
aC= *_i32(a,uint32(b3)+104)
aD= *_i32(a,uint32(l0)+20)
if aC!=aD{f=4
goto a
}
if aD!=aC{goto u
}
z=0
v:aE= *_i32(a,uint32(aB)+12)
c= *_i32(a,uint32(aE)+16)
dn= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=dn+1
O= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(O)+28)
switch aF{case 0:goto w
default:case 2:goto x
}
l:S= *_i32(a,uint32(l0)+16)
cs=int32(*_u8(a,uint32(S)+16))
if cs!=0{goto y
}
ct= *_i32(a,uint32(S)+72)
cu=int32(*_u16(a,uint32(ct)+4))
aS=S+cu*104
aT= *_i32(a,uint32(aS)+152)
if aT!=0{goto z
}
T=0
A:cv= *_i32(a,uint32(aS)+156)
g=cv-1
D= *_i32(a,uint32(l0)+24)
if D<0{goto i
}
cw= *_i32(a,uint32(l0)+28)
if g<D{goto B
}
U=D
C:V=0
if U==V{E=V
goto m
}
W=cw
X=T
aU=U
D:aV=int32(*_u8(a,uint32(W)))
aW=int32(*_u8(a,uint32(X)))
if aV==aW{goto E
}
E=aV-aW
m:if 0<=E{goto F
}
G: *_i32(a,uint32(l0)+12)=1
f=0
a:m.G0=b+32
return f
t:base.Wasm_trap_unreachable()
for{}
u:z=4
goto v
c:if n!=0{f=n
goto a
}
dl= *_i32(a,uint32(l0)+12)
if dl|o!=0{goto H
}
L= *_i32(a,uint32(l0)+36)
if c<=L{az=L
goto n
}
dm= *_i32(a,uint32(l0)+44)
aw=L
ax=dm+L<<3
I:du= *_i64(a,uint32(ax))
if du!=0{az=aw
goto n
}
ay=aw+1
*_i32(a,uint32(l0)+36)=ay
if ay!=c{aw=ay
ax=ax+8
goto I
}
az=c
n:if az==c{goto J
}
bX=0
K:f=bX
goto a
w:aP= *_i32(a,uint32(l0)+36)
B=aP+1
if B<c{goto L
}
M:if B<c{goto N
}
aR=B
O: *_i32(a,uint32(l0)+36)=aR
goto l
x:aG= *_i32(a,uint32(l0)+16)
P= *_i32(a,uint32(aE)+68)
b4=base.B2i32(P==1)
P:if P==1{goto o
}
b5= *_i32(a,uint32(aG)+8)
b6= *_i32(a,uint32(aG)+12)
b7=Fn24092(m,b5,b6,l0+80,l0+72)
a=m.M
if b7!=0{goto o
}
f=0
goto a
Q: *_i32(a,uint32(l0)+12)=1
f=aO
goto a
o:aH=0
*_i32(a,uint32(l0)+80)=aH
bY=0
*_i64(a,uint32(l0)+72)=bY
s= *_i32(a,uint32(l0)+16)
aI= *_i32(a,uint32(s)+28)
Fn24078(m,aI,s,aH,bY)
a=m.M
b8=m.ExcPending
if b8!=0{goto b
}
b9= *_i32(a,uint32(aI)+44)
if b9!=0{goto j
}
ca= *_i32(a,uint32(s)+72)
cb=int32(*_u16(a,uint32(ca)+4))
aJ=s+cb*104
Q= *_i32(a,uint32(aJ)+92)
if Q==0{goto j
}
aK=aJ+80
cc= *_i32(a,uint32(aK)+72)
cd=int32(*_u8(a,uint32(cc)))
if cd==48{goto j
}
ce= *(*int32)(unsafe.Add(a,_consts[89]))
if ce!=0{goto R
}
S:cm= *(*int32)(unsafe.Add(a,_consts[90]))
m.T0[cm].(func(*base.Module,int32))(m,Q)
a=m.M
cn=m.ExcPending
if cn!=0{goto b
}
co=1
*_u8(a,uint32(s)+16)=uint8(co)
*_i32(a,uint32(aK)+12)=0
j:aL= *_i32(a,uint32(s)+28)
aM= *_i32(a,uint32(aL)+44)
aN=0
*_i32(a,uint32(aL)+44)=aN
if aM==aN{goto T
}
aO=aM
U:goto Q
b:return 0
R:cf= *(*int32)(unsafe.Add(a,_consts[91]))
cg=m.T0[cf].(func(*base.Module,int32)int32)(m,Q)
a=m.M
ch=m.ExcPending
if ch!=0{goto b
}
ci=28166848
cj= *(*int32)(unsafe.Add(a,_consts[92]))
*(*int32)(unsafe.Add(a,_consts[92]))=cj-cg
ck=28166884
cl= *(*int32)(unsafe.Add(a,_consts[93]))
*(*int32)(unsafe.Add(a,_consts[93]))=cl-1
goto S
T:A=Fn24206(m,l0)
a=m.M
cp=m.ExcPending
if cp!=0{goto b
}
if P==1{f=A
goto a
}
cq= *_i32(a,uint32(l0)+12)
if cq!=0{f=A
goto a
}
if A==0{goto P
}
aO=A
goto U
V: *_i32(a,uint32(l0)+36)=C
if c<=C{goto l
}
n=z
o=0
goto c
L:cr= *_i32(a,uint32(l0)+44)
R=cr+aP<<3+8
C=B
W:do= *_i64(a,uint32(R))
if do!=0{goto V
}
aQ=C+1
if aQ<c{R=R+8
C=aQ
goto W
}
goto M
N:aR=c
goto O
y: *_i32(a,uint32(l0)+12)=1
n=z
o=aF
goto c
z:T=aT+1
goto A
i: *_i32(a,uint32(l0)+60)=0
if g!=0{goto X
}
Y:F=z
p:ab=c<<3
a2=0
a3=base.B2i32(ab==a2)
if a3==a2{goto Z
}
aa:if a3==0{goto ab
}
ac: *_i32(a,uint32(l0)+36)=0
if F!=0{f=F
goto a
}
cG= *_i32(a,uint32(O)+28)
cH= *_i32(a,uint32(l0)+16)
h=cH
a4=cG
ad:cI= *_i32(a,uint32(l0)+8)
cJ= *_i32(a,uint32(cI)+12)
a5= *_i32(a,uint32(cJ)+68)
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=0
t= *_i32(a,uint32(h)+12)
u= *_i32(a,uint32(h)+8)
switch a4{case 0:goto ae
case 1:goto af
default:}
f:bL= *_i32(a,uint32(h)+28)
Fn24078(m,bL,h,0,0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto b
}
c0= *_i32(a,uint32(bL)+44)
if c0!=0{goto k
}
c1= *_i32(a,uint32(h)+72)
c2=int32(*_u16(a,uint32(c1)+4))
bM=h+c2*104
an= *_i32(a,uint32(bM)+92)
if an==0{goto k
}
bN=bM+80
c3= *_i32(a,uint32(bN)+72)
c4=int32(*_u8(a,uint32(c3)))
if c4==48{goto k
}
c5= *(*int32)(unsafe.Add(a,_consts[89]))
if c5!=0{goto ag
}
ah:dd= *(*int32)(unsafe.Add(a,_consts[90]))
m.T0[dd].(func(*base.Module,int32))(m,an)
a=m.M
de=m.ExcPending
if de!=0{goto b
}
df=1
*_u8(a,uint32(h)+16)=uint8(df)
*_i32(a,uint32(bN)+12)=0
k:bO= *_i32(a,uint32(h)+28)
ao= *_i32(a,uint32(bO)+44)
*_i32(a,uint32(bO)+44)=0
p= *_i32(a,uint32(O)+28)
if p==2{n=ao
o=p
goto c
}
if ao!=0{n=ao
o=p
goto c
}
ap=0
K= *_i32(a,uint32(l0)+16)
dg= *_i32(a,uint32(K)+72)
dh=int32(*_u16(a,uint32(dg)+4))
bP=K+dh*104
bQ= *_i32(a,uint32(bP)+156)
aq=bQ-1
di= *_i32(a,uint32(l0)+60)
if aq!=di{n=ap
o=p
goto c
}
if 2<=bQ{goto ai
}
aj:dk=int32(*_u8(a,uint32(K)+16))
if dk==0{h=K
a4=p
goto ad
}
n=ap
o=p
goto c
B:U=g
goto C
E:Y=1
aX=aU-Y
if aX!=0{W=W+Y
X=X+Y
aU=aX
goto D
}
E=V
goto m
F:if E!=0{goto i
}
if g<=D{goto i
}
goto G
X:Z= *_i32(a,uint32(l0)+64)
if uint32(g)<=uint32(Z){goto ak
}
if Z!=0{goto al
}
aY=64
am:y=base.I64_extend_i32_s(aY)
an:if uint64(y)<uint64(base.I64_extend_i32_u(g)){y=y<<1
goto an
}
cy= *_i32(a,uint32(l0)+56)
aZ=7
cz=Fn22857(m)
a=m.M
cA=m.ExcPending
if cA!=0{goto b
}
if cz!=0{F=aZ
goto p
}
aa=Fn22861(m,cy,y)
a=m.M
cB=m.ExcPending
if cB!=0{goto b
}
if aa==0{F=aZ
goto p
}
*_i32(a,uint32(l0)+56)=aa
*_u32(a,uint32(l0)+64)=uint32(y)
cC= *_i32(a,uint32(l0)+60)
a0=aa
a1=cC
ao:if g!=0{goto ap
}
aq:cD= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=cD+g
goto Y
ak:cx= *_i32(a,uint32(l0)+56)
a0=cx
a1=0
goto ao
al:aY=Z
goto am
ap:base.MemoryCopy(m,a1+a0,T,g)
goto aq
Z:cE= *_i32(a,uint32(l0)+40)
base.MemoryFill(m,cE,int32(0),ab)
goto aa
ab:cF= *_i32(a,uint32(l0)+44)
base.MemoryFill(m,cF,int32(0),ab)
goto ac
g:bK= *_i32(a,uint32(l0)+44)
dt= *_i64(a,uint32(bK))
*_i64(a,uint32(bK))=dt+1
goto f
ae:switch a5{case 0:goto ar
default:goto g
case 2:goto as
}
af:if a5!=0{goto g
}
cK=int32(*_u8(a,uint32(l0)+32))
if cK&4==0{goto g
}
if t<=0{goto g
}
N=0
at:d=u+base.I32_wrap_i64(N)
a6=int32(*_i8(a,uint32(d)))
ac=a6&255
if 0<=a6{goto au
}
a7=int32(*_i8(a,uint32(d)+1))
a8=a7&255
if 0<=a7{goto av
}
a9=int32(*_i8(a,uint32(d)+2))
if 0<=a9{goto aw
}
i=b+24
ad=int32(*_i8(a,uint32(d)))
if 0<=ad{goto ax
}
ba=255
bb=ad&ba
bc=int32(*_i8(a,uint32(d)+1))
ae=bc&ba
if 0<=bc{goto ay
}
bd=int32(*_i8(a,uint32(d)+2))
v=(bd&127|bb<<14)&2080895
if 0<=bd{goto az
}
be=int32(*_i8(a,uint32(d)+3))
G=(ae<<14|be&127)&2080895
if 0<=be{goto aA
}
bf=int32(*_u8(a,uint32(d)+4))
af=bf|v<<14
bg=base.I32_extend8_s(bf)
if 0<=bg{goto aB
}
bh=int32(*_i8(a,uint32(d)+5))
ag=bh&255|G<<14
H=G|v<<7
if 0<=bh{goto aC
}
bi=int32(*_i8(a,uint32(d)+6))
bj=bi&255|af<<14
if 0<=bi{goto aD
}
bl=int32(*_i8(a,uint32(d)+7))
bm=bl&255|ag<<14
bn=bj&2080895
if 0<=bl{goto aE
}
cL=int32(*_u8(a,uint32(d)+8))
bo=15
*_i64(a,uint32(i))=base.I64_extend_i32_u(bm<<8&532709120|(cL|bn<<(uint(bo)%32)))|base.I64_extend_i32_u(int32(uint32(bg)>>3)&bo|H<<4)<<32
j=9
d:cM= *_i32(a,uint32(b)+24)
aA=base.I64_extend_i32_u(j)
ah=cM&2147483647
q:bp=ah
q=N+aA
aF:if bp==1{goto aG
}
bF= *_i32(a,uint32(l0)+40)
dp= *_i64(a,uint32(bF))
*_i64(a,uint32(bF))=dp+1
r=q
h:if r<base.I64_extend_i32_s(t){N=r
goto at
}
*_i64(a,uint32(b)+16)=r
goto g
au:bp=ac
q=N+1
goto aF
av:aA=2
ah=ac<<7&16256|a8
goto q
aw:aA=3
ah=a8<<7&16256|ac<<14&2080768|a9
goto q
ax: *_i64(a,uint32(i))=base.I64_extend_i32_u(ad)&255
j=1
goto d
ay: *_i64(a,uint32(i))=base.I64_extend_i32_u(bb<<7&16256|ae)
j=2
goto d
az: *_i64(a,uint32(i))=base.I64_extend_i32_u(v|ae<<7&16256)
j=3
goto d
aA: *_i64(a,uint32(i))=base.I64_extend_i32_u(G|v<<7)
j=4
goto d
aB: *_i64(a,uint32(i))=base.I64_extend_i32_u(af|G<<7)|base.I64_extend_i32_u(int32(uint32(v)>>18))<<32
j=5
goto d
aC: *_i64(a,uint32(i))=base.I64_extend_i32_u(ag|af<<7&266354560)|base.I64_extend_i32_u(int32(uint32(H)>>18))<<32
j=6
goto d
aD:bk=7
*_i64(a,uint32(i))=base.I64_extend_i32_u(bj&-266354561|ag<<(uint(bk)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(H)>>11))<<32
j=bk
goto d
aE: *_i64(a,uint32(i))=base.I64_extend_i32_u(bm&-266354561|bn<<7)|base.I64_extend_i32_u(int32(uint32(H)>>4))<<32
j=8
goto d
aG:e=u+base.I32_wrap_i64(q)
cN=int32(*_i8(a,uint32(e)))
if 0<=cN{goto aH
}
cO=int32(*_i8(a,uint32(e)+1))
if 0<=cO{goto aI
}
cP=int32(*_i8(a,uint32(e)+2))
if 0<=cP{goto aJ
}
k=b+24
ai=int32(*_i8(a,uint32(e)))
if 0<=ai{goto aK
}
bq=255
br=ai&bq
bs=int32(*_i8(a,uint32(e)+1))
aj=bs&bq
if 0<=bs{goto aL
}
bt=int32(*_i8(a,uint32(e)+2))
w=(bt&127|br<<14)&2080895
if 0<=bt{goto aM
}
bu=int32(*_i8(a,uint32(e)+3))
I=(aj<<14|bu&127)&2080895
if 0<=bu{goto aN
}
bv=int32(*_u8(a,uint32(e)+4))
ak=bv|w<<14
bw=base.I32_extend8_s(bv)
if 0<=bw{goto aO
}
bx=int32(*_i8(a,uint32(e)+5))
al=bx&255|I<<14
J=I|w<<7
if 0<=bx{goto aP
}
by=int32(*_i8(a,uint32(e)+6))
bz=by&255|ak<<14
if 0<=by{goto aQ
}
bB=int32(*_i8(a,uint32(e)+7))
bC=bB&255|al<<14
bD=bz&2080895
if 0<=bB{goto aR
}
cQ=int32(*_u8(a,uint32(e)+8))
bE=15
*_i64(a,uint32(k))=base.I64_extend_i32_u(bC<<8&532709120|(cQ|bD<<(uint(bE)%32)))|base.I64_extend_i32_u(int32(uint32(bw)>>3)&bE|J<<4)<<32
l=9
e:r=base.I64_extend_i32_u(l)+q
goto h
aH:r=q+1
goto h
aI:r=q+2
goto h
aJ:r=q+3
goto h
aK: *_i64(a,uint32(k))=base.I64_extend_i32_u(ai)&255
l=1
goto e
aL: *_i64(a,uint32(k))=base.I64_extend_i32_u(br<<7&16256|aj)
l=2
goto e
aM: *_i64(a,uint32(k))=base.I64_extend_i32_u(w|aj<<7&16256)
l=3
goto e
aN: *_i64(a,uint32(k))=base.I64_extend_i32_u(I|w<<7)
l=4
goto e
aO: *_i64(a,uint32(k))=base.I64_extend_i32_u(ak|I<<7)|base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
l=5
goto e
aP: *_i64(a,uint32(k))=base.I64_extend_i32_u(al|ak<<7&266354560)|base.I64_extend_i32_u(int32(uint32(J)>>18))<<32
l=6
goto e
aQ:bA=7
*_i64(a,uint32(k))=base.I64_extend_i32_u(bz&-266354561|al<<(uint(bA)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(J)>>11))<<32
l=bA
goto e
aR: *_i64(a,uint32(k))=base.I64_extend_i32_u(bC&-266354561|bD<<7)|base.I64_extend_i32_u(int32(uint32(J)>>4))<<32
l=8
goto e
r:n=267
o=0
goto c
as:cW=Fn24092(m,u,t,b+12,b+16)
a=m.M
if cW!=0{goto f
}
aS:bZ= *_i64(a,uint32(b)+16)
if base.I64_extend_i32_s(c)<=bZ{goto r
}
cX= *_i32(a,uint32(l0)+44)
bJ=cX+base.I32_wrap_i64(bZ)<<3
ds= *_i64(a,uint32(bJ))
*_i64(a,uint32(bJ))=ds+1
cY=Fn24092(m,u,t,b+12,b+16)
a=m.M
if cY==0{goto aS
}
goto f
ar:cR=Fn24092(m,u,t,b+12,b+16)
a=m.M
if cR!=0{goto f
}
am= -1
aT:cS= *_i32(a,uint32(b)+20)
x=cS&2147483647
if x!=am{goto aU
}
bH=am
aV:cU= *_i32(a,uint32(l0)+40)
bI=cU+x<<3
dr= *_i64(a,uint32(bI))
*_i64(a,uint32(bI))=dr+1
cV=Fn24092(m,u,t,b+12,b+16)
a=m.M
if cV==0{am=bH
goto aT
}
goto f
aU:if c<=x{goto r
}
cT= *_i32(a,uint32(l0)+44)
bG=cT+x<<3
dq= *_i64(a,uint32(bG))
*_i64(a,uint32(bG))=dq+1
bH=x
goto aV
ag:c6= *(*int32)(unsafe.Add(a,_consts[91]))
c7=m.T0[c6].(func(*base.Module,int32)int32)(m,an)
a=m.M
c8=m.ExcPending
if c8!=0{goto b
}
c9=28166848
da= *(*int32)(unsafe.Add(a,_consts[92]))
*(*int32)(unsafe.Add(a,_consts[92]))=da-c7
db=28166884
dc= *(*int32)(unsafe.Add(a,_consts[93]))
*(*int32)(unsafe.Add(a,_consts[93]))=dc-1
goto ah
ai:bR= *_i32(a,uint32(bP)+152)
if bR!=0{goto aW
}
bS=0
aX:dj= *_i32(a,uint32(l0)+56)
ar=0
if aq==ar{av=ar
goto s
}
as=bS
at=dj
bT=aq
aY:bU=int32(*_u8(a,uint32(as)))
bV=int32(*_u8(a,uint32(at)))
if bU==bV{goto aZ
}
av=bU-bV
s:if av!=0{n=ap
o=p
goto c
}
goto aj
aW:bS=bR+1
goto aX
aZ:au=1
bW=bT-au
if bW!=0{as=as+au
at=at+au
bT=bW
goto aY
}
av=ar
goto s
H:f=0
goto a
J:bX=267
goto K
}
func Fn28606(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var z,bn,b,A,l,bo,B,ae,C,ax,bp,ay,bq,br,D,af int32
var ag,az,aA,bs,aB,aC,E,aD,bt,aE,F,bu,bv,aF,bw,bx int32
var G,t,c,h,by,aG,aH,aI,aJ,aK,ah,H,n,d,e,ai int32
var g,f,i,I,aL,bz,aM,bA,bB,J,o,bC,aN,bD,aO,aP int32
var bE,p,q,j,r,bF,bG,bH,bI,bJ,bK,aj,aQ,u,aR,aS int32
var aT,v,K,k,w,bL,bM,bN,aU,aV,L,bO,aW,aX,ak,al int32
var aY,am,an,aZ,a0,ao,a1,a2,bP,N,a3,ap,aq,O,a4,bQ int32
var P,Q,R,x,bR,ar,a5,a6,a7,a8,a9,as,bS,bT,S,ba int32
var bU,T,U,V,y,bV,at,bb,bc,bd,be,bf,au,bW,bX,W int32
var X,bg,bY,Y,Z,bh,bZ,b0,bi,aa,s,bj,b1,bk,av,ab int32
var b2,ac,aw,b3,b4,bl,ad,bm,b5 int32
_=bO
z=0
bn=m.G0
b=bn-128
m.G0=b
A=z
p:if A==32{goto q
}
*_i32(a,uint32(l5+A))= -1
A=A+4
goto p
c:m.G0=b+128
return
r:F=0
base.MemoryFill(m,b,F,int32(128))
bu=Fn27568(m,l2)
a=m.M
if bu==F{G=F
goto d
}
bv= *_i32(a,uint32(l2)+uint32(_consts[94]))
if bv!=0{G=F
goto d
}
aF=1
bw=int32(*_u8(a,uint32(l2)+uint32(_consts[95])))
if bw==aF{G=aF
goto d
}
bx= *_i32(a,uint32(l2)+uint32(_consts[96]))
G=base.B2i32(1<bx)
d:t=z
c=z
h=6
s:if t==8{goto t
}
aY=l0+t<<3
am= *_i32(a,uint32(aY)+4)
if am== -1{ap=c
aq=h
goto i
}
an= *_i32(a,uint32(aY))
aZ=0
if aZ<c{goto u
}
a0=aZ
v:ao=b|4
a1=a0+1
w:a2=a1-1
if a2!=0{goto x
}
N=b+c<<4
*_i32(a,uint32(N)+12)=0
*_i32(a,uint32(N)+8)=an
*_i32(a,uint32(N)+4)=am
*_i32(a,uint32(N))=t
if an<h{goto y
}
a3=h
z:ap=c+1
aq=a3
i:t=t+1
c=ap
h=aq
goto s
q:l= *_i32(a,uint32(l2))
bo= *_i32(a,uint32(l+l3<<2)+uint32(_consts[97]))
if bo!=0{goto A
}
bq= *_i32(a,uint32(l2)+uint32(_consts[98]))
if bq==0{goto j
}
br=int32(*_u8(a,uint32(l2)+uint32(_consts[99])))
if br!=1{goto j
}
D=0
af=l5
B:if D==7{goto C
}
aE=int32(*_i8(a,uint32(D+(l3<<3+l+8525))))
if aE!= -1{goto D
}
E:D=D+1
af=af+4
goto B
j:goto r
A:B=0
ae=l5
F:if B==7{goto G
}
ay=int32(*_i8(a,uint32(B+(l3<<3+l+8525))))
if ay!= -1{goto H
}
I:B=B+1
ae=ae+4
goto F
G:C=0
J:if C==32{goto c
}
ax=l5+C
bp= *_i32(a,uint32(ax))
if bp== -1{goto K
}
L:C=C+4
goto J
K: *_i32(a,uint32(ax))=0
goto L
H: *_i32(a,uint32(ae))=ay
goto I
C:ag= -32
M:az=0
aA=ag+4
if aA==az{goto N
}
bs= *_i32(a,uint32(ag)+uint32(_consts[100]))
aB= *_i32(a,uint32(l5+bs<<2-4))
if aB== -1{ag=aA
goto M
}
aC=aB
O:E=az
P:if E==32{goto c
}
aD=l5+E
bt= *_i32(a,uint32(aD))
if bt== -1{goto Q
}
R:E=E+4
goto P
N:aC=0
goto O
Q: *_i32(a,uint32(aD))=aC
goto R
D: *_i32(a,uint32(af))=aE
goto E
S:O=1
T:if O==4{goto e
}
a4=l5+O<<2-4
bQ= *_i32(a,uint32(a4))
if bQ== -1{goto U
}
V:O=O+1
goto T
t:Fn37972(m,b,c,16,17550)
a=m.M
by=m.ExcPending
if by!=0{goto W
}
aG=l+12524
aH=2
aI=l3<<(uint(aH)%32)
aJ=1
aK=l3-aJ
ah=c-aJ
H= -1
n=0
d=H
e=b+c<<4-16
ai=H
g=H
f=H
i=z
X:I=ai+c
if I<0{goto Y
}
bB= *_i32(a,uint32(e+8))
if h==bB{goto Z
}
aP= *_i32(a,uint32(e+4))
if aP!=l1{p=n
q=d
j=aP
r=f
goto a
}
bE= *_i32(a,uint32(e))
*_i32(a,uint32(l5+16))=bE
*_i32(a,uint32(e+12))=1
p=n
q=d
j=l1
r=f
a:if G!=0{u=i
goto b
}
bF= *_i32(a,uint32(aG+aI))
if bF!=2{u=i
goto b
}
bG= *_i32(a,uint32(aG+aK<<(uint(aH)%32)))
if bG!=1{u=i
goto b
}
bH=int32(*_u8(a,uint32(aK+l+256)))
if bH!=6{u=i
goto b
}
if l4!=0{goto aa
}
bK= *_i32(a,uint32(aI+l)+uint32(_consts[101]))
aj=base.B2i32(j==bK)
ab: *_i32(a,uint32(e+12))=aj
if aj!=0{goto ac
}
aQ=i
ad:u=aQ
b:if g<0{goto ae
}
aR=g
af:if j<l1{goto ag
}
aS=g
ah:n=p
d=q
e=e-16
ai=ai-1
g=aS
f=r
i=u
goto X
f:goto S
W:return
ai:aT=0
v=b|12
K=aT
k=aT
w= -1
aj:if K==c{goto ak
}
bL= *_i32(a,uint32(v))
if bL!=0{ak=k
al=w
goto k
}
if base.B2i32(4<n)==0{goto al
}
am:bN= *_i32(a,uint32(v-8))
aU=l1-bN
aV=aU>>31
L=aU^aV-aV
bO=base.B2i32(k<L)
if k<L{goto an
}
aW=k
ao:if k<L{goto ap
}
aX=w
aq:ak=aW
al=aX
k:v=v+16
K=K+1
k=ak
w=al
goto aj
Y:if c<=n{goto l
}
if 0<=d{goto ar
}
as:if f<0{goto l
}
aM=b+f<<4
*_i32(a,uint32(aM)+12)=1
bA= *_i32(a,uint32(aM))
*_i32(a,uint32(l5+24))=bA
l:if i!=0{goto f
}
if 7<c{goto ai
}
goto f
ar:aL=b+d<<4
*_i32(a,uint32(aL)+12)=1
bz= *_i32(a,uint32(aL))
*_i32(a,uint32(l5+12))=bz
goto as
Z:J=n+1
o= *_i32(a,uint32(e+4))
if l1<=o{goto m
}
if d!= -1{goto m
}
bC= *_i32(a,uint32(l5+12))
if bC== -1{p=J
q=I
j=o
r=f
goto a
}
m:if o<=l1{p=J
q=d
j=o
r=f
goto a
}
if f!= -1{p=J
q=d
j=o
r=f
goto a
}
aN= -1
bD= *_i32(a,uint32(l5+24))
if bD!=aN{goto at
}
aO=I
au:p=J
q=d
j=o
r=aO
goto a
at:aO=aN
goto au
aa:bI= *_i32(a,uint32(e))
bJ= *_i32(a,uint32(l2)+uint32(_consts[102]))
aj=base.B2i32(bI==bJ)
goto ab
ac:aQ=1
goto ad
ae:aR=I
goto af
ag:aS=aR
goto ah
ak: *_i32(a,uint32(b+w<<4)+12)=1
goto f
al:bM= *_i32(a,uint32(v-4))
if bM==h{ak=k
al=w
goto k
}
goto am
an:aW=L
goto ao
ap:aX=K
goto aq
u:a0=c
goto v
x:bP= *_i32(a,uint32(ao))
if bP!=am{ao=ao+16
a1=a2
goto w
}
ap=c
aq=h
goto i
y:a3=an
goto z
av:S=5
aw:if S==8{goto g
}
ba=l5+S<<2-4
bU= *_i32(a,uint32(ba))
if bU== -1{goto ax
}
ay:S=S+1
goto aw
e:goto av
U:P=ah
Q=b+c<<4-12
R= -2147483648
x= -1
az:if 0<=P{goto aA
}
if x<0{goto e
}
as=b+x<<4
bS= *_i32(a,uint32(as)+12)
if bS!=0{goto e
}
*_i32(a,uint32(as)+12)=1
bT= *_i32(a,uint32(as))
*_i32(a,uint32(a4))=bT
goto V
aA:bR= *_i32(a,uint32(Q+8))
if bR==0{goto aB
}
a8=R
a9=x
aC:P=P-1
Q=Q-16
R=a8
x=a9
goto az
aB:ar= *_i32(a,uint32(Q))
a5=base.B2i32(R<ar)&base.B2i32(ar<l1)
if a5!=0{goto aD
}
a6=R
aE:if a5!=0{goto aF
}
a7=x
aG:a8=a6
a9=a7
goto aC
aD:a6=ar
goto aE
aF:a7=P
goto aG
aH:W=g
X=1
aI:if X==8{goto n
}
bg=l5+X<<2-4
bY= *_i32(a,uint32(bg))
if bY== -1{goto aJ
}
bi=W
aK:W=bi
X=X+1
goto aI
g:goto aH
ax:T=ah
U=b+c<<4-12
V=2147483647
y= -1
aL:if 0<=T{goto aM
}
if y<0{goto g
}
au=b+y<<4
bW= *_i32(a,uint32(au)+12)
if bW!=0{goto g
}
*_i32(a,uint32(au)+12)=1
bX= *_i32(a,uint32(au))
*_i32(a,uint32(ba))=bX
goto ay
aM:bV= *_i32(a,uint32(U+8))
if bV==0{goto aN
}
be=V
bf=y
aO:T=T-1
U=U-16
V=be
y=bf
goto aL
aN:at= *_i32(a,uint32(U))
bb=base.B2i32(l1<at)&base.B2i32(at<V)
if bb!=0{goto aP
}
bc=V
aQ:if bb!=0{goto aR
}
bd=y
aS:be=bc
bf=bd
goto aO
aP:bc=at
goto aQ
aR:bd=T
goto aS
aT:aa=7
s=ah
aU:if aa==0{goto h
}
bj=l5+aa<<2-4
b1= *_i32(a,uint32(bj))
if b1== -1{goto aV
}
bl=s
aW:aa=aa-1
s=bl
goto aU
n:goto aT
aJ:Y=W
Z=b+W<<4
aX:if Y<0{goto n
}
bh=Z+12
bZ= *_i32(a,uint32(bh))
if bZ==0{b0= *_i32(a,uint32(Z))
*_i32(a,uint32(bg))=b0
*_i32(a,uint32(bh))=1
bi=Y
goto aK
}
Y=Y-1
Z=Z-16
goto aX
aY:ad=0
aZ:if ad==32{goto c
}
bm=l5+ad
b5= *_i32(a,uint32(bm))
if b5== -1{goto a0
}
a1:ad=ad+4
goto aZ
h:goto aY
aV:if s<g{goto a2
}
bk=g
a3:av=b|12+s<<4
ab=s
a4:if ab<=g{goto a5
}
b2= *_i32(a,uint32(av))
if b2==0{ac=ab
goto o
}
av=av-16
ab=ab-1
goto a4
a2:bk=s
goto a3
a6:if ac<0{goto h
}
aw=b+ac<<4
b3= *_i32(a,uint32(aw)+12)
if b3!=0{goto h
}
*_i32(a,uint32(aw)+12)=1
b4= *_i32(a,uint32(aw))
*_i32(a,uint32(bj))=b4
bl=ac
goto aW
o:goto a6
a5:ac=bk
goto o
a0: *_i32(a,uint32(bm))=0
goto a1
}
func Fn29117(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var aE,f6,e,d,bO,f7,aF,f8,k,bP,x,q,h,o,f9,ga int32
var I,bQ,gb,gc,gd,ge,bR,gf,gg,gh,gi,gj,gk,bS,gl,gm int32
var bT,gn,J,aG,gp,gq,bU,K,L,bV,gr,gs,gt,gu,b,gv int32
var c,t,gw,bW,gx,gy,gz,gA,bX,gB,bY,bZ,b0,gC,b1,b2 int32
var gD,gE,b3,gF,b4,b5,b6,gG,gH,b7,aH,b8,b9,ca,cb,gI int32
var gJ,cc,cd,gK,ce,gL,gM,cf,cg,ch,gN,gO,ci,cj,gP,gQ int32
var ck,gR,cl,aI,gS,gT,cm,cn,co,aJ,gU,gV,cp,cq,gW,cr int32
var gX,gY,gZ,g0,cs,ct,cu,g1,g2,g3,g4,cv,cw,g5,g6,cx int32
var g7,cy,aK,g8,g9,cz,cA,cB,aL,ha,hb,cC,cD,hc,cE,aM int32
var cF,hd,cG,cH,cI,aN,cJ,he,cK,cL,cM,cN,cO,cP,cQ,cR int32
var hf,cS,cT,cU,cV,cW,aO,cX,cY,cZ,aP,hg,hh,c0,c1,c2 int32
var aQ,c3,aR,hi,hj,c4,c5,hk,hl,aS,c6,c7,hm,c8,c9,da int32
var db,aT,dc,hn,dd,de,df,dg,dh,di,dj,dk,dl,ho,dm,hp int32
var dn,hq,hr,do,hs,ht,dp,hu,hv,dq,hw,hx,hy,hz,dr,hA int32
var hB,ds,hC,hD,hE,hF,hG,f,g,hH,hI,hJ,dt,l,hK,aU int32
var hL,aV,hM,N,hN,hO,du,u,j,dv,i,dw,aW,aX,dx,dy int32
var O,aY,P,dz,dA,hP,hQ,Q,hR,aZ,hS,dB,hT,hU,dC,hV int32
var a0,hW,hX,dD,dE,dF,hY,hZ,h0,y,h1,h2,a1,h3,h4,dG int32
var dH,dI,dJ,dK,dL,dM,dN,dO,a2,dP,a3,a4,a5,R,dQ,dR int32
var dS,dT,dU,dV,S,dW,h5,h6,v,dX,h7,w,dY,dZ,h8,h9 int32
var ia,ib,ic,id,ie,ig,a6,d0,d1,d2,ih,T,U,ii,ij,a7 int32
var ik,il,a8,im,in,d3,io,d4,d5,ip,d6,iq,a9,d7,d8,ba int32
var d9,ea,eb,V,bb,W,ec,ed,ir,is,ee,ef,it,iu,r,eg int32
var eh,ei,ej,ek,el,n,iv,em,bc,en,eo,X,bd,Y,ep,eq int32
var iw,ix,er,be,es,et,Z,bf,aa,eu,ev,iy,iz,ew,bg,ex int32
var ey,ab,bh,ac,ez,eA,iA,iB,eB,bi,eC,eD,ad,bj,ae,eE int32
var eF,iC,iD,eG,bk,eH,eI,af,bl,ag,eJ,eK,iE,iF,eL,bm int32
var eM,eN,ah,bn,ai,eO,eP,iG,iH,eQ,bo,eR,eS,aj,bp,ak int32
var eT,eU,iI,iJ,eV,eW,iK,bq,eX,br,eY,eZ,al,bs,am,e0 int32
var e1,iL,iM,e2,e3,bt,bu,e4,z,e5,e6,e7,e8,bv,e9,fa int32
var an,bw,ao,fb,fc,iN,iO,iP,iQ,fd,p,fe,ff,A,iR,fg int32
var fh,bx,fi,by,fj,fk,fl,ap,bz,aq,fm,fn,iS,iT,fo,bA int32
var fp,fq,ar,bB,as,fr,fs,iU,iV,at,ft,fu,fv,fw,iW,bC int32
var iX,au,fx,bD,iY,fy,B,fz,iZ,fA,fB,av,fC,i0,fD,fE int32
var aw,C,bE,D,fF,bF,fG,ax,fH,fI,bG,fJ,fK,ay,bH,az int32
var fL,fM,i1,i2,aA,i3,fN,fO,bI,bJ,aB,i4,bK,fP,bL,fQ int32
var bM,fR,aC,fS,fT,fU,fV,E,i5,bN,i6,aD,fW,F,s,fX int32
var i7,i8,fY,G,fZ,f0,i9,ja,f1,H,f2 int32
var jb,jc,jd,je,jf,jg,f3,jh,ji,jj,f4,jk,jl,jm,f5,jn int64
var jo,jp,jq,jr,js,jt,ju,jv int64
aE=0
f6=m.G0
e=f6-5424
m.G0=e
d= *_i32(a,uint32(l6)+4)
bO=d+l0*72
f7= *_i32(a,uint32(bO)+8)
aF=f7+l1<<6
f8= *_i32(a,uint32(bO)+16)
k=int32(*_u16(a,uint32(f8+l1<<1)))
bP=7
x=d+224
q=d+l0*1336+240
h=int32(*_u8(a,uint32(q)))
o= *_i32(a,uint32(l6))
f9=int32(*_u8(a,uint32(o)+uint32(_consts[103])))
ga= *_i32(a,uint32(d)+uint32(_consts[104]))
I= *_i32(a,uint32(ga))
bQ=int32(*_u16(a,uint32(I)+155))
gb= *_i32(a,uint32(x+bQ&bP<<2)+uint32(_consts[105]))
if gb!=0{K=aE
goto h
}
if int32(1)<<(uint(l5)%32)&399376!=0{K=aE
goto h
}
if h==0{goto y
}
bR=bQ&128
if bR!=0{goto o
}
gf=int32(*_i8(a,uint32(I)+16))
if 0<gf{goto o
}
gg=int32(*_u8(a,uint32(I)+3))
gh=int32(*_u8(a,uint32(gg)+uint32(_consts[106])))
gi=int32(*_u8(a,uint32(gh)+uint32(_consts[107])))
J=gi
aG=aE
p:gp=Fn29115(m,l5,aG,f9)
a=m.M
gq= *_i32(a,uint32(gp<<6+J&255<<2)+uint32(_consts[108]))
if gq!=0{goto z
}
bU=0
A:K=bU
h:L=K&255
bV=l5<<(uint(bP)%32)+25324160+L<<3
gr=int32(*_u8(a,uint32(l6)+13))
if gr!=0{goto B
}
gs= *_i32(a,uint32(d)+uint32(_consts[104]))
gt= *_i32(a,uint32(gs))
gu= *_i32(a,uint32(q)+72)
b=gu+l3
gv= *_i32(a,uint32(q)+76)
c=gv+l2
t=0
switch l5{case 0:goto C
case 1:goto D
case 2:goto E
case 3:goto F
default:}
cU=1
cV=l5<<2
cW= *_i32(a,uint32(cV)+uint32(_consts[109]))
if cW<=cU{goto G
}
aO=cW
H:cX= *_i32(a,uint32(cV)+uint32(_consts[110]))
cY=0
cZ=cY
aP=cY
I:hg=int32(*_u8(a,uint32(b+aP)))
hh=int32(*_i8(a,uint32(int32(uint32(hg)>>3))+uint32(_consts[111])))
c0=cZ+hh
c1=aP+1
if aO!=c1{cZ=c0
aP=c1
goto I
}
c2=1
if cX<=c2{goto J
}
aQ=cX
K:c3=c0
aR=0
L:hi=int32(*_u8(a,uint32(c+aR)))
hj=int32(*_i8(a,uint32(int32(uint32(hi)>>3))+uint32(_consts[111])))
c4=c3+hj
c5=aR+1
if aQ!=c5{c3=c4
aR=c5
goto L
}
hk=int32(*_i8(a,uint32(c4)+uint32(_consts[112])))
*_i32(a,uint32(e)+uint32(_consts[113]))=hk
if l0==0{goto M
}
dm=0
switch l5-4{case 0:goto N
case 1:goto O
case 2:goto P
case 3:goto Q
case 4:goto R
case 5:goto S
case 6:goto T
case 7:goto U
case 8:goto V
case 9:goto W
case 10:goto X
case 11:goto Y
case 12:goto Z
case 13:goto aa
case 14:goto ab
default:f=dm
g=dm
}
a:hH=int32(*_u8(a,uint32(l4)+uint32(_consts[114])))
hI=int32(*_u8(a,uint32(l5)+uint32(_consts[115])))
hJ=int32(*_u8(a,uint32(hI)+uint32(_consts[114])))
if uint32(hJ)<uint32(hH){goto ac
}
dt=7
ad:l=f+g+dt
c: *_i32(a,uint32(e)+uint32(_consts[116]))=l
hK=Fn27033(m,l5)
a=m.M
aU= *_i32(a,uint32(hK<<2)+uint32(_consts[117]))
hL=Fn27033(m,l5)
a=m.M
aV= *_i32(a,uint32(hL<<2)+uint32(_consts[118]))
hM=Fn27033(m,l5)
a=m.M
N= *_i32(a,uint32(hM<<2)+uint32(_consts[119]))
hN=int32(*_u8(a,uint32(l5)+uint32(_consts[120])))
hO=int32(*_u8(a,uint32(l5)+uint32(_consts[121])))
du=1
u=int32(uint32(hN+hO+du)>>(uint(du)%32))
j= *_i32(a,uint32(d)+uint32(_consts[122]))
dv= *_i32(a,uint32(e)+uint32(_consts[116]))
i=int32(*_u8(a,uint32(l6)+12))
if i!=0{goto ae
}
af:Q=1
hR= *_i32(a,uint32(d)+uint32(_consts[123]))
aZ=hR+l0<<2
hS= *_i32(a,uint32(aZ+12))
dB=h<<(uint(Q)%32)
hT= *_i32(a,uint32(d)+uint32(_consts[124]))
hU=int32(*_u16(a,uint32(dB+hT)+78))
dC=int32(uint32(hU)>>4)
hV= *_i32(a,uint32(aZ+24))
a0=dC+hV+l1
*_u8(a,uint32(a0))=uint8(dv)
*_u16(a,uint32(hS+dC<<(uint(Q)%32)+l1<<(uint(Q)%32)))=uint16(k)
if k==0{goto ag
}
hY= *_i32(a,uint32(aZ))
hZ= *_i32(a,uint32(d)+uint32(_consts[124]))
h0=int32(*_u16(a,uint32(hZ+dB)+78))
y=hY+h0<<2+l1<<6
h1=int32(*_u16(a,uint32(gt)+155))
if 12<uint32(l5){goto q
}
if int32(1)<<(uint(l5)%32)&6160==0{goto q
}
a1=1024
r:h3=int32(*_u8(a,uint32(o)+uint32(_consts[125])))
if h3!=0{goto ah
}
ai:dG=a1
aj:dH=dG<<2
if dH!=0{goto ak
}
al:dI=e+4096
dJ=N+4
dK=dJ<<2+16
if dK!=0{goto am
}
an:dL=0
if dL<aV{goto ao
}
dM=dL
ap:dN=0
if dN<N{goto aq
}
dO=dN
ar:a2=y
dP=dI
a3=0
as:if a3==dM{goto at
}
a4=a2
a5=dO
R=dP
au:if a5!=0{goto av
}
S=0
aw:dW=S+R
if S==4{goto ax
}
h5=0
*_u8(a,uint32(dW))=uint8(h5)
S=S+1
goto aw
y:gc= *_i32(a,uint32(d)+uint32(_consts[126]))
gd= *_i32(a,uint32(d)+uint32(_consts[127]))
ge=int32(*_u8(a,uint32(gc+gd*l2+l3)))
K=ge
goto h
o:gj= *_i32(a,uint32(d)+uint32(_consts[126]))
gk= *_i32(a,uint32(d)+uint32(_consts[127]))
bS=x+h*1336
gl= *_i32(a,uint32(bS)+24)
gm= *_i32(a,uint32(bS)+20)
bT=int32(*_u8(a,uint32(int32(int64(gj+gk*(l2<<(uint(gl)%32)))+int64(l3<<(uint(gm)%32))))))
if bR!=0{J=bT
aG=1
goto p
}
gn=int32(*_i8(a,uint32(I)+16))
J=bT
aG=base.B2i32(0<gn)
goto p
z:bU=J
goto A
s:m.G0=e+5424
return
i:if k!=0{goto ay
}
fV=0
az:E=fV&255
i5= *_i32(a,uint32(q)+76)
bN=i5+l2
i6= *_i32(a,uint32(q)+72)
aD=i6+l3
fW=l5<<2
F= *_i32(a,uint32(fW)+uint32(_consts[128]))
s= *_i32(a,uint32(fW)+uint32(_consts[129]))
if E==0{goto aA
}
fX= *_i32(a,uint32(d)+uint32(_consts[130]))
if fX<0{goto aB
}
if s==0{goto j
}
base.MemoryFill(m,aD,E,s)
j:f0= *_i32(a,uint32(d)+uint32(_consts[131]))
if 0<=f0{goto k
}
i9=int32(*_u8(a,uint32(l4)+uint32(_consts[132])))
ja= *_i32(a,uint32(x+l0*1336+24))
f1=(i9+f0>>(uint(ja+3)%32))>>2-l2
if F<f1{goto aC
}
H=f1
aD:if H!=0{goto aE
}
aF:f2=F-H
if f2==0{goto l
}
base.MemoryFill(m,H+bN,int32(0),f2)
l:goto s
B:aA=aF
goto i
e:l=0
goto c
F:cy=t
aK=t
aG:g8=int32(*_u8(a,uint32(b+aK)))
g9=int32(*_i8(a,uint32(int32(uint32(g8)>>3))+uint32(_consts[111])))
cz=cy+g9
cA=aK+1
if cA!=8{cy=cz
aK=cA
goto aG
}
cB=cz
aL=0
aH:ha=int32(*_u8(a,uint32(c+aL)))
hb=int32(*_i8(a,uint32(int32(uint32(ha)>>3))+uint32(_consts[111])))
cC=cB+hb
cD=aL+1
if cD!=8{cB=cC
aL=cD
goto aH
}
hc=int32(*_i8(a,uint32(cC)+uint32(_consts[112])))
*_i32(a,uint32(e)+uint32(_consts[113]))=hc
if l0==0{goto aI
}
jb= *_i64(a,uint32(b))
cS=10
if uint32((l4-cS)&255)<6{goto aJ
}
cT=7
aK:jc= *_i64(a,uint32(c))
l=base.B2i32(jb!=0)+cT+base.B2i32(jc!=0)
goto c
E:cl=t
aI=t
aL:gS=int32(*_u8(a,uint32(b+aI)))
gT=int32(*_i8(a,uint32(int32(uint32(gS)>>3))+uint32(_consts[111])))
cm=cl+gT
cn=aI+1
if cn!=4{cl=cm
aI=cn
goto aL
}
co=cm
aJ=0
aM:gU=int32(*_u8(a,uint32(c+aJ)))
gV=int32(*_i8(a,uint32(int32(uint32(gU)>>3))+uint32(_consts[111])))
cp=co+gV
cq=aJ+1
if cq!=4{co=cp
aJ=cq
goto aM
}
gW=int32(*_i8(a,uint32(cp)+uint32(_consts[112])))
*_i32(a,uint32(e)+uint32(_consts[113]))=gW
if l0==0{goto aN
}
g6= *_i32(a,uint32(b))
if int32(1)<<(uint(l4)%32)&3211136!=0{goto aO
}
cx=7
aP:g7= *_i32(a,uint32(c))
l=base.B2i32(g6!=0)+cx+base.B2i32(g7!=0)
goto c
D:b4=t
b5=1
b6=t
aQ:gG=int32(*_u8(a,uint32(b+b6)))
gH=int32(*_i8(a,uint32(int32(uint32(gG)>>3))+uint32(_consts[111])))
b7=b4+gH
aH=1
b8=0
if b5&aH!=0{b4=b7
b5=b8
b6=aH
goto aQ
}
b9=b7
ca=b8
cb=aH
aR:gI=int32(*_u8(a,uint32(c+ca)))
gJ=int32(*_i8(a,uint32(int32(uint32(gI)>>3))+uint32(_consts[111])))
cc=b9+gJ
cd=1
if cb&cd!=0{b9=cc
ca=cd
cb=0
goto aR
}
gK=int32(*_i8(a,uint32(cc)+uint32(_consts[112])))
*_i32(a,uint32(e)+uint32(_consts[113]))=gK
if l0==0{goto aS
}
gQ=int32(*_u16(a,uint32(b)))
if int32(1)<<(uint(l4)%32)&3997680!=0{goto aT
}
ck=7
aU:gR=int32(*_u16(a,uint32(c)))
l=base.B2i32(gQ!=0)+ck+base.B2i32(gR!=0)
goto c
C:gw=int32(*_u8(a,uint32(b)))
bW=3
gx=int32(*_i8(a,uint32(int32(uint32(gw)>>(uint(bW)%32)))+uint32(_consts[111])))
gy=int32(*_u8(a,uint32(c)))
gz=int32(*_i8(a,uint32(int32(uint32(gy)>>(uint(bW)%32)))+uint32(_consts[111])))
gA=int32(*_i8(a,uint32(gx+gz)+uint32(_consts[112])))
*_i32(a,uint32(e)+uint32(_consts[113]))=gA
if l0==0{goto aV
}
gE=int32(*_u8(a,uint32(b)))
if l4!=0{goto aW
}
b3=7
aX:gF=int32(*_u8(a,uint32(c)))
l=base.B2i32(gE!=0)+b3+base.B2i32(gF!=0)
goto c
aV:if l4==0{goto e
}
bX=4
gB=int32(*_u8(a,uint32(b)))
bY=gB&7
if uint32(bX)<=uint32(bY){goto aY
}
bZ=bY
aZ:b0=4
gC=int32(*_u8(a,uint32(c)))
b1=gC&7
if uint32(b0)<=uint32(b1){goto a0
}
b2=b1
a1:gD=int32(*_u8(a,uint32(bZ*5+b2)+uint32(_consts[133])))
l=gD
goto c
aY:bZ=bX
goto aZ
a0:b2=b0
goto a1
aW:b3=10
goto aX
aS:if l4==3{goto e
}
ce=4
gL=int32(*_u8(a,uint32(b)+1))
gM=int32(*_u8(a,uint32(b)))
cf=(gL|gM)&7
if uint32(ce)<=uint32(cf){goto a2
}
cg=cf
a3:ch=4
gN=int32(*_u8(a,uint32(c)+1))
gO=int32(*_u8(a,uint32(c)))
ci=(gN|gO)&7
if uint32(ch)<=uint32(ci){goto a4
}
cj=ci
a5:gP=int32(*_u8(a,uint32(cg*5+cj)+uint32(_consts[133])))
l=gP
goto c
a2:cg=ce
goto a3
a4:cj=ch
goto a5
aT:ck=10
goto aU
aN:if l4==6{goto e
}
cr=4
gX=int32(*_u8(a,uint32(b)+3))
gY=int32(*_u8(a,uint32(b)+2))
gZ=int32(*_u8(a,uint32(b)+1))
g0=int32(*_u8(a,uint32(b)))
cs=(gX|(gY|(gZ|g0)))&7
if uint32(cr)<=uint32(cs){goto a6
}
ct=cs
a7:cu=4
g1=int32(*_u8(a,uint32(c)+3))
g2=int32(*_u8(a,uint32(c)+2))
g3=int32(*_u8(a,uint32(c)+1))
g4=int32(*_u8(a,uint32(c)))
cv=(g1|(g2|(g3|g4)))&7
if uint32(cu)<=uint32(cv){goto a8
}
cw=cv
a9:g5=int32(*_u8(a,uint32(ct*5+cw)+uint32(_consts[133])))
l=g5
goto c
a6:ct=cr
goto a7
a8:cw=cu
goto a9
aO:cx=10
goto aP
aI:if l4==9{goto e
}
cE=0
aM=cE
cF=cE
ba:hd=int32(*_u8(a,uint32(b+aM)))
cG=cF|hd
cH=aM+1
if cH!=8{aM=cH
cF=cG
goto ba
}
cI=0
aN=cI
cJ=cI
bb:he=int32(*_u8(a,uint32(aN+c)))
cK=cJ|he
cL=aN+1
if cL!=8{aN=cL
cJ=cK
goto bb
}
cM=4
cN=cG&7
if uint32(cM)<=uint32(cN){goto bc
}
cO=cN
bd:cP=4
cQ=cK&7
if uint32(cP)<=uint32(cQ){goto be
}
cR=cQ
bf:hf=int32(*_u8(a,uint32(cO*5+cR)+uint32(_consts[133])))
l=hf
goto c
bc:cO=cM
goto bd
be:cR=cP
goto bf
aJ:cT=cS
goto aK
G:aO=cU
goto H
J:aQ=c2
goto K
M:hl=int32(*_u8(a,uint32(l5)+uint32(_consts[115])))
if l4==hl{goto e
}
aS=b
c6=0
c7=aO
bg:hm=int32(*_u8(a,uint32(aS)))
c8=c6|hm
c9=1
da=c7-c9
if da!=0{aS=aS+c9
c6=c8
c7=da
goto bg
}
db=0
aT=c
dc=aQ
bh:hn=int32(*_u8(a,uint32(aT)))
dd=db|hn
de=1
df=dc-de
if df!=0{db=dd
aT=aT+de
dc=df
goto bh
}
dg=4
dh=c8&7
if uint32(dg)<=uint32(dh){goto bi
}
di=dh
bj:dj=4
dk=dd&7
if uint32(dj)<=uint32(dk){goto bk
}
dl=dk
bl:ho=int32(*_u8(a,uint32(di*5+dl)+uint32(_consts[133])))
l=ho
goto c
bi:di=dg
goto bj
bk:dl=dj
goto bl
ab:hG= *_i32(a,uint32(c))
jt= *_i64(a,uint32(b)+8)
ju= *_i64(a,uint32(b))
f=base.B2i32(jt|ju!=0)
g=base.B2i32(hG!=0)
goto a
aa:hF= *_i32(a,uint32(b))
jr= *_i64(a,uint32(c)+8)
js= *_i64(a,uint32(c))
f=base.B2i32(hF!=0)
g=base.B2i32(jr|js!=0)
goto a
Z:hE=int32(*_u16(a,uint32(c)))
jq= *_i64(a,uint32(b))
f=base.B2i32(jq!=0)
g=base.B2i32(hE!=0)
goto a
Y:jp= *_i64(a,uint32(c))
hD=int32(*_u16(a,uint32(b)))
f=base.B2i32(hD!=0)
g=base.B2i32(jp!=0)
goto a
X:hB=int32(*_u8(a,uint32(c)))
ds=0
hC= *_i32(a,uint32(b))
f=base.B2i32(hC!=ds)
g=base.B2i32(hB!=ds)
goto a
W:hz= *_i32(a,uint32(c))
dr=0
hA=int32(*_u8(a,uint32(b)))
f=base.B2i32(hA!=dr)
g=base.B2i32(hz!=dr)
goto a
V:jm= *_i64(a,uint32(c))
f5=0
jn= *_i64(a,uint32(b)+8)
jo= *_i64(a,uint32(b))
f=base.B2i32(jn|jo!=f5)
g=base.B2i32(jm!=f5)
goto a
U:jj= *_i64(a,uint32(b))
f4=0
jk= *_i64(a,uint32(c)+8)
jl= *_i64(a,uint32(c))
f=base.B2i32(jj!=f4)
g=base.B2i32(jk|jl!=f4)
goto a
N:jf= *_i64(a,uint32(c)+8)
jg= *_i64(a,uint32(c))
f3=0
jh= *_i64(a,uint32(b)+8)
ji= *_i64(a,uint32(b))
f=base.B2i32(jh|ji!=f3)
g=base.B2i32(jf|jg!=f3)
goto a
T:hy= *_i32(a,uint32(c))
je= *_i64(a,uint32(b))
f=base.B2i32(je!=0)
g=base.B2i32(hy!=0)
goto a
S:jd= *_i64(a,uint32(c))
hx= *_i32(a,uint32(b))
f=base.B2i32(hx!=0)
g=base.B2i32(jd!=0)
goto a
R:hv=int32(*_u16(a,uint32(c)))
dq=0
hw= *_i32(a,uint32(b))
f=base.B2i32(hw!=dq)
g=base.B2i32(hv!=dq)
goto a
Q:ht= *_i32(a,uint32(c))
dp=0
hu=int32(*_u16(a,uint32(b)))
f=base.B2i32(hu!=dp)
g=base.B2i32(ht!=dp)
goto a
P:hr=int32(*_u8(a,uint32(c)))
do=0
hs=int32(*_u16(a,uint32(b)))
f=base.B2i32(hs!=do)
g=base.B2i32(hr!=do)
goto a
O:hp=int32(*_u16(a,uint32(c)))
dn=0
hq=int32(*_u8(a,uint32(b)))
f=base.B2i32(hq!=dn)
g=base.B2i32(hp!=dn)
goto a
ac:dt=10
goto ad
ae:dw=j+u*78+dv*6
aW=4
aX=dw+aW
dx=int32(*_u16(a,uint32(aX)))
dy=int32(uint32(dx)>>(uint(aW)%32))+aW
O=dw
aY=0
bm:P=int32(*_u16(a,uint32(O)))
if aY<base.B2i32(k==0){goto bn
}
dz=P-int32(uint32(P)>>(uint(dy)%32))
bo: *_u16(a,uint32(O))=uint16(dz)
dA=aY+1
if 1!=dA{O=O+2
aY=dA
goto bm
}
hP=int32(*_u16(a,uint32(aX)))
hQ=hP+base.B2i32(uint32(dx)<32)
*_u16(a,uint32(aX))=uint16(hQ)
goto af
bn:dz=P+(32768-P)>>(uint(dy)%32)
goto bo
ag:hW= *_i32(a,uint32(q)+76)
hX= *_i32(a,uint32(q)+72)
dD=l5<<2
dE= *_i32(a,uint32(dD)+uint32(_consts[128]))
dF= *_i32(a,uint32(dD)+uint32(_consts[129]))
if dF==0{goto bp
}
base.MemoryFill(m,hX+l3,int32(0),dF)
bp:if dE==0{goto bq
}
base.MemoryFill(m,hW+l2,int32(0),dE)
bq:goto s
q:if uint32((l5-17)&255)<2{a1=512
goto r
}
h2= *_i32(a,uint32(l5<<2)+uint32(_consts[134]))
a1=h2
goto r
ah:h4= *_i32(a,uint32(o+253536+h1&7<<2)+132)
if h4&64!=0{dG=0
goto aj
}
goto ai
ak:base.MemoryCopy(m,y,aF,dH)
goto al
at:h6= *_i32(a,uint32(d)+uint32(_consts[104]))
v= *_i32(a,uint32(h6))
dX=int32(*_u16(a,uint32(v)+155))
if dX&128==0{goto br
}
w=Q
bs:if 0<l0{goto d
}
dY= *_i32(a,uint32(d)+uint32(_consts[122]))
dZ=0
h8=int32(*_u8(a,uint32(o)+uint32(_consts[103])))
h9= *_i32(a,uint32(d)+uint32(_consts[104]))
ia= *_i32(a,uint32(h9))
ib=int32(*_u16(a,uint32(ia)+155))
ic= *_i32(a,uint32(x+ib&7<<2)+uint32(_consts[105]))
if ic!=0{a6=dZ
goto t
}
if int32(1)<<(uint(l5)%32)&399376!=0{a6=dZ
goto t
}
id= *_i32(a,uint32(d)+uint32(_consts[126]))
ie= *_i32(a,uint32(d)+uint32(_consts[127]))
ig=int32(*_u8(a,uint32(id+ie*l2+l3)))
a6=ig
t:d0=int32(1)<<(uint(l5)%32)
if d0&399376!=0{T=0
goto m
}
if d0&99848!=0{T=w
goto m
}
if w!=0{goto bt
}
d1=2
bu:if h8!=0{T=d1
goto m
}
d2=1
ih=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(l5)%32))&d2|w<<(uint(d2)%32))+uint32(_consts[135])))
T=ih
m:U=T&255
if U==0{goto d
}
ii= *_i32(a,uint32(o)+uint32(_consts[136]))
if ii<=0{goto d
}
ij=int32(*_u8(a,uint32(v)+132))
if ij!=0{goto d
}
a7= *_i32(a,uint32(U<<2)+uint32(_consts[137]))
ik=int32(*_u8(a,uint32(o)+uint32(_consts[125])))
if ik!=0{goto bv
}
bw:a8= *_i32(a,uint32(w*24+U<<2)+uint32(_consts[138]))
if a8<=0{goto d
}
if w!=0{goto bx
}
im=int32(*_u8(a,uint32(v)+79))
if im!=0{goto by
}
d3=v+2
bz:if i==0{goto d
}
io=int32(*_u8(a,uint32(l5)+uint32(_consts[120])))
d4=d3
d5=dY+a8*1768+io*442+15170
bA:ip=int32(*_u8(a,uint32(d4)))
d6=d5+ip*34
iq=int32(*_i8(a,uint32(U<<6+a6&255<<2)+uint32(_consts[139])))
a9=1
d7=a7-a9
if d7<=a9{goto bB
}
d8=d7
bC:ba=d6+a7<<1
d9=int32(*_u16(a,uint32(ba)))
ea=4
eb=int32(uint32(d9)>>(uint(ea)%32))+base.B2i32(3<a7)+ea
V=d6
bb=0
bD:W=int32(*_u16(a,uint32(V)))
if bb<iq{goto bE
}
ec=W-int32(uint32(W)>>(uint(eb)%32))
bF: *_u16(a,uint32(V))=uint16(ec)
ed=bb+1
if d8!=ed{V=V+2
bb=ed
goto bD
}
ir=int32(*_u16(a,uint32(ba)))
is=ir+base.B2i32(uint32(d9)<32)
*_u16(a,uint32(ba))=uint16(is)
d:ee=6
ef=d+l5<<(uint(ee)%32)+L<<2
it= *_i32(a,uint32(ef)+uint32(_consts[140]))
*_i32(a,uint32(ef)+uint32(_consts[140]))=it+1
iu=int32(*_u8(a,uint32(l5)+uint32(_consts[141])))
r=base.B2i32(uint32((L-10)&255)<uint32(ee))
eg= *_i32(a,uint32(bV))
eh=int32(*_u8(a,uint32(L)+uint32(_consts[142])))
if k<=32{goto bG
}
ei=16
ej=int32(uint32(k-1)>>5)
if uint32(ei)<=uint32(ej){goto bH
}
ek=ej
bI:el=ek+25380016
bJ:n=int32(*_i8(a,uint32(el)))
iv=int32(*_i16(a,uint32(n<<1)+uint32(_consts[143])))
*_i32(a,uint32(e))=k-iv
switch iu{case 0:goto bK
case 1:goto bL
case 2:goto bM
case 3:goto bN
case 4:goto bO
case 5:goto bP
default:}
if i==0{goto b
}
eQ=j+h*48+r*24
bo=eQ+1396
eR=int32(*_u16(a,uint32(bo)))
eS=int32(uint32(eR)>>4)+5
aj=eQ+1374
bp=0
bQ:ak=int32(*_u16(a,uint32(aj)))
if bp<base.I32_extend8_s(n-1){goto bR
}
eT=ak-int32(uint32(ak)>>(uint(eS)%32))
bS: *_u16(a,uint32(aj))=uint16(eT)
eU=bp+1
if 10!=eU{aj=aj+2
bp=eU
goto bQ
}
iI=int32(*_u16(a,uint32(bo)))
iJ=iI+base.B2i32(uint32(eR)<32)
*_u16(a,uint32(bo))=uint16(iJ)
b:if i==0{goto u
}
eV=int32(*_i16(a,uint32(n<<1)+uint32(_consts[144])))
if eV<=0{goto u
}
eW=j+u*108+h*54+n*6
iK= *_i32(a,uint32(e))
bq=1
eX=4
br=eW+376
eY=int32(*_u16(a,uint32(br)))
eZ=int32(uint32(eY)>>(uint(eX)%32))+eX
al=eW+372
bs=0
bT:am=int32(*_u16(a,uint32(al)))
if bs<int32(uint32(iK)>>(uint(eV-bq)%32))&bq{goto bU
}
e0=am-int32(uint32(am)>>(uint(eZ)%32))
bV: *_u16(a,uint32(al))=uint16(e0)
e1=bs+1
if bq!=e1{al=al+2
bs=e1
goto bT
}
iL=int32(*_u16(a,uint32(br)))
iM=iL+base.B2i32(uint32(eY)<32)
*_u16(a,uint32(br))=uint16(iM)
u:Fn29106(m,e+4096,eg,k,l5,eh,e)
a=m.M
e2=3
if uint32(e2)<=uint32(u){goto bW
}
e3=u
bX:bt=1
bu=int32(int64(bt<<(uint(aU)%32))+int64(int32(4)))
e4=k-bt
z=e4
bY:if z<0{goto bZ
}
fd=1
p=int32(*_i16(a,uint32(eg+z<<(uint(fd)%32))))
fe= *_i32(a,uint32(aF+p<<2))
ff=fe>>31
A=fe^ff-ff
iR=int32(*_u8(a,uint32(o)+uint32(_consts[145])))
if iR==fd{goto b0
}
b1:if i==0{goto v
}
fg=int32(*_i8(a,uint32(p+e)))
fh=3
if uint32(fh)<=uint32(A){goto b2
}
bx=A
b3:if z==e4{goto b4
}
fo=j+u*840+h*420+1790+fg*10
bA=fo+8
fp=int32(*_u16(a,uint32(bA)))
fq=int32(uint32(fp)>>4)+5
ar=fo
bB=0
b5:as=int32(*_u16(a,uint32(ar)))
if bB<bx{goto b6
}
fr=as-int32(uint32(as)>>(uint(fq)%32))
b7: *_u16(a,uint32(ar))=uint16(fr)
fs=bB+1
if 3!=fs{ar=ar+2
bB=fs
goto b5
}
iU=int32(*_u16(a,uint32(bA)))
iV=iU+base.B2i32(uint32(fp)<32)
*_u16(a,uint32(bA))=uint16(iV)
v:if uint32(A)<3{goto w
}
at=p>>(uint(aU)%32)
ft=at<<(uint(aU)%32)
fu=p-ft
fv=fu+at*bu
fw=e+4096+bu+fv
iW=int32(*_u8(a,uint32(fw)))
bC=e+4096+fv
iX=int32(*_u8(a,uint32(bC+1)))
au=iW+iX
switch eh{case 0:goto b8
case 1:goto b9
case 2:goto ca
default:C=au
}
f:D=C+14
g:fF=j+e3*420+h*210+5990+D*10
bF=0
fG=A
cb:if 11<uint32(bF){goto w
}
ax=fG-3
if i!=0{goto cc
}
cd:if 2<ax{bF=bF+3
fG=ax
goto cb
}
w:z=z-1
goto bY
am:base.MemoryFill(m,dI+aV*dJ,int32(0),dK)
goto an
ao:dM=aV
goto ap
aq:dO=N
goto ar
av:dQ=127
dR= *_i32(a,uint32(a4))
dS=dR>>31
dT=dR^dS-dS
if uint32(dQ)<=uint32(dT){goto ce
}
dU=dT
cf: *_u8(a,uint32(R))=uint8(dU)
dV=1
a4=a4+4
a5=a5-dV
R=R+dV
goto au
ce:dU=dQ
goto cf
ax:a2=a2+N<<2
dP=dW
a3=a3+1
goto as
br:h7=int32(*_i8(a,uint32(v)+16))
w=base.B2i32(0<h7)
goto bs
bt:d1=1
goto bu
bv:il=int32(*_u8(a,uint32(o+dX&7<<2)+uint32(_consts[146])))
if il&64!=0{goto d
}
goto bw
bx:if i==0{goto d
}
d4=l5+25380800
d5=dY+a8*136+20474
goto bA
by:in=int32(*_u8(a,uint32(v)+78))
d3=in+25381704
goto bz
bB:d8=a9
goto bC
bE:ec=W+(32768-W)>>(uint(eb)%32)
goto bF
bG:el=k+25379968
goto bJ
bH:ek=ei
goto bI
bP:if i==0{goto b
}
eL=j+h*44+r*22
bm=eL+1306
eM=int32(*_u16(a,uint32(bm)))
eN=int32(uint32(eM)>>4)+5
ah=eL+1286
bn=0
cg:ai=int32(*_u16(a,uint32(ah)))
if bn<base.I32_extend8_s(n-1){goto ch
}
eO=ai-int32(uint32(ai)>>(uint(eN)%32))
ci: *_u16(a,uint32(ah))=uint16(eO)
eP=bn+1
if 9!=eP{ah=ah+2
bn=eP
goto cg
}
iG=int32(*_u16(a,uint32(bm)))
iH=iG+base.B2i32(uint32(eM)<32)
*_u16(a,uint32(bm))=uint16(iH)
goto b
bO:if i==0{goto b
}
eG=j+h*40+r*20
bk=eG+1224
eH=int32(*_u16(a,uint32(bk)))
eI=int32(uint32(eH)>>4)+5
af=eG+1206
bl=0
cj:ag=int32(*_u16(a,uint32(af)))
if bl<base.I32_extend8_s(n-1){goto ck
}
eJ=ag-int32(uint32(ag)>>(uint(eI)%32))
cl: *_u16(a,uint32(af))=uint16(eJ)
eK=bl+1
if 8!=eK{af=af+2
bl=eK
goto cj
}
iE=int32(*_u16(a,uint32(bk)))
iF=iE+base.B2i32(uint32(eH)<32)
*_u16(a,uint32(bk))=uint16(iF)
goto b
bN:if i==0{goto b
}
eB=j+h*36+r*18
bi=eB+1150
eC=int32(*_u16(a,uint32(bi)))
eD=int32(uint32(eC)>>4)+5
ad=eB+1134
bj=0
cm:ae=int32(*_u16(a,uint32(ad)))
if bj<base.I32_extend8_s(n-1){goto cn
}
eE=ae-int32(uint32(ae)>>(uint(eD)%32))
co: *_u16(a,uint32(ad))=uint16(eE)
eF=bj+1
if 7!=eF{ad=ad+2
bj=eF
goto cm
}
iC=int32(*_u16(a,uint32(bi)))
iD=iC+base.B2i32(uint32(eC)<32)
*_u16(a,uint32(bi))=uint16(iD)
goto b
bM:if i==0{goto b
}
ew=j+h<<5+r<<4
bg=ew+1084
ex=int32(*_u16(a,uint32(bg)))
ey=int32(uint32(ex)>>4)+5
ab=ew+1070
bh=0
cp:ac=int32(*_u16(a,uint32(ab)))
if bh<base.I32_extend8_s(n-1){goto cq
}
ez=ac-int32(uint32(ac)>>(uint(ey)%32))
cr: *_u16(a,uint32(ab))=uint16(ez)
eA=bh+1
if 6!=eA{ab=ab+2
bh=eA
goto cp
}
iA=int32(*_u16(a,uint32(bg)))
iB=iA+base.B2i32(uint32(ex)<32)
*_u16(a,uint32(bg))=uint16(iB)
goto b
bL:if i==0{goto b
}
er=j+h*28+r*14
be=er+1026
es=int32(*_u16(a,uint32(be)))
et=int32(uint32(es)>>4)+5
Z=er+1014
bf=0
cs:aa=int32(*_u16(a,uint32(Z)))
if bf<base.I32_extend8_s(n-1){goto ct
}
eu=aa-int32(uint32(aa)>>(uint(et)%32))
cu: *_u16(a,uint32(Z))=uint16(eu)
ev=bf+1
if 5!=ev{Z=Z+2
bf=ev
goto cs
}
iy=int32(*_u16(a,uint32(be)))
iz=iy+base.B2i32(uint32(es)<32)
*_u16(a,uint32(be))=uint16(iz)
goto b
bK:if i==0{goto b
}
em=j+h*24+r*12
bc=em+976
en=int32(*_u16(a,uint32(bc)))
eo=int32(uint32(en)>>4)+5
X=em+966
bd=0
cv:Y=int32(*_u16(a,uint32(X)))
if bd<base.I32_extend8_s(n-1){goto cw
}
ep=Y-int32(uint32(Y)>>(uint(eo)%32))
cx: *_u16(a,uint32(X))=uint16(ep)
eq=bd+1
if 4!=eq{X=X+2
bd=eq
goto cv
}
iw=int32(*_u16(a,uint32(bc)))
ix=iw+base.B2i32(uint32(en)<32)
*_u16(a,uint32(bc))=uint16(ix)
goto b
cw:ep=Y+(32768-Y)>>(uint(eo)%32)
goto cx
ct:eu=aa+(32768-aa)>>(uint(et)%32)
goto cu
cq:ez=ac+(32768-ac)>>(uint(ey)%32)
goto cr
cn:eE=ae+(32768-ae)>>(uint(eD)%32)
goto co
ck:eJ=ag+(32768-ag)>>(uint(eI)%32)
goto cl
ch:eO=ai+(32768-ai)>>(uint(eN)%32)
goto ci
bR:eT=ak+(32768-ak)>>(uint(eS)%32)
goto bS
bU:e0=am+(32768-am)>>(uint(eZ)%32)
goto bV
bW:e3=e2
goto bX
bZ:e5= *_i32(a,uint32(y))
if e5==0{aA=y
goto i
}
e6= *_i32(a,uint32(e)+uint32(_consts[113]))
if i!=0{goto cy
}
cz:iP=int32(*_u8(a,uint32(a0)))
iQ=iP|e6<<4
*_u8(a,uint32(a0))=uint8(iQ)
aA=y
goto i
cy:e7=j+h*18+e6*6
e8=4
bv=e7+934
e9=int32(*_u16(a,uint32(bv)))
fa=int32(uint32(e9)>>(uint(e8)%32))+e8
an=e7+930
bw=0
cA:ao=int32(*_u16(a,uint32(an)))
if bw<int32(uint32(e5)>>31){goto cB
}
fb=ao-int32(uint32(ao)>>(uint(fa)%32))
cC: *_u16(a,uint32(an))=uint16(fb)
fc=bw+1
if 1!=fc{an=an+2
bw=fc
goto cA
}
iN=int32(*_u16(a,uint32(bv)))
iO=iN+base.B2i32(uint32(e9)<32)
*_u16(a,uint32(bv))=uint16(iO)
goto cz
cB:fb=ao+(32768-ao)>>(uint(fa)%32)
goto cC
b0:jv= *_i64(a,uint32(d)+uint32(_consts[147]))
*_i64(a,uint32(d)+uint32(_consts[147]))=jv+base.I64_extend_i32_u(A)
goto b1
b2:bx=fh
goto b3
b4:fi=j+u<<6+h<<5+1470+fg<<3
by=fi+6
fj=int32(*_u16(a,uint32(by)))
fk=4
fl=int32(uint32(fj)>>(uint(fk)%32))+fk
ap=fi
bz=0
cD:aq=int32(*_u16(a,uint32(ap)))
if bz<base.I32_extend8_s(bx-1){goto cE
}
fm=aq-int32(uint32(aq)>>(uint(fl)%32))
cF: *_u16(a,uint32(ap))=uint16(fm)
fn=bz+1
if 2!=fn{ap=ap+2
bz=fn
goto cD
}
iS=int32(*_u16(a,uint32(by)))
iT=iS+base.B2i32(uint32(fj)<32)
*_u16(a,uint32(by))=uint16(iT)
goto v
cE:fm=aq+(32768-aq)>>(uint(fl)%32)
goto cF
b6:fr=as+(32768-as)>>(uint(fq)%32)
goto b7
n:D=bE+7
goto g
ca:fC=6
i0=int32(*_u8(a,uint32(bC+2)))
fD=1
fE=int32(uint32(au+i0+fD)>>(uint(fD)%32))
if uint32(fC)<=uint32(fE){goto cG
}
aw=fE
cH:if p==0{D=aw
goto g
}
if p==ft{bE=aw
goto n
}
C=aw
goto f
b9:fz=6
iZ=int32(*_u8(a,uint32(bC+bu<<(uint(bt)%32))))
fA=1
fB=int32(uint32(au+iZ+fA)>>(uint(fA)%32))
if uint32(fz)<=uint32(fB){goto cI
}
av=fB
cJ:if p==0{D=av
goto g
}
if at==0{bE=av
goto n
}
C=av
goto f
b8:fx=6
bD=1
iY=int32(*_u8(a,uint32(fw+bD)))
fy=int32(uint32(au+iY+bD)>>(uint(bD)%32))
if uint32(fx)<=uint32(fy){goto cK
}
B=fy
cL:if p==0{D=B
goto g
}
if 1<at{C=B
goto f
}
if 1<fu{C=B
goto f
}
bE=B
goto n
cK:B=fx
goto cL
cI:av=fz
goto cJ
cG:aw=fC
goto cH
cc:fH=3
if fH<=ax{goto cM
}
fI=ax
cN:bG=fF+8
fJ=int32(*_u16(a,uint32(bG)))
fK=int32(uint32(fJ)>>4)+5
ay=fF
bH=0
cO:az=int32(*_u16(a,uint32(ay)))
if bH<fI{goto cP
}
fL=az-int32(uint32(az)>>(uint(fK)%32))
cQ: *_u16(a,uint32(ay))=uint16(fL)
fM=bH+1
if 3!=fM{ay=ay+2
bH=fM
goto cO
}
i1=int32(*_u16(a,uint32(bG)))
i2=i1+base.B2i32(uint32(fJ)<32)
*_u16(a,uint32(bG))=uint16(i2)
goto cd
cM:fI=fH
goto cN
cP:fL=az+(32768-az)>>(uint(fK)%32)
goto cQ
ay:i3= *_i32(a,uint32(bV))
fN=0
if fN<k{goto cR
}
fO=fN
cS:bI=i3
bJ=fO
aB=0
cT:if bJ==0{bM=aB
goto x
}
i4=int32(*_i16(a,uint32(bI)))
bK= *_i32(a,uint32(aA+i4<<2))
if bK!=0{goto cU
}
fQ=aB
cV:bI=bI+2
bJ=bJ-1
aB=fQ
goto cT
cR:fO=k
goto cS
cW:fR=7
if fR<=bM{goto cX
}
aC=bM
cY:fS= *_i32(a,uint32(aA))
if fS!=0{goto cZ
}
fT=aC
c0:if fS<0{goto c1
}
fU=fT
c2:fV=fU
goto az
x:goto cW
cU:fP=bK>>31
bL=aB+(bK^fP-fP)
if 7<bL{bM=bL
goto x
}
fQ=bL
goto cV
cX:aC=fR
goto cY
cZ:fT=aC+16
goto c0
c1:fU=aC|8
goto c2
k:if F==0{goto l
}
base.MemoryFill(m,bN,E,F)
goto l
aA:if s==0{goto k
}
base.MemoryFill(m,aD,int32(0),s)
goto k
aB:i7=int32(*_u8(a,uint32(l4)+uint32(_consts[148])))
i8= *_i32(a,uint32(x+l0*1336+20))
fY=(i7+fX>>(uint(i8+3)%32))>>2-l3
if s<fY{goto c3
}
G=fY
c4:if G!=0{goto c5
}
c6:fZ=s-G
if fZ==0{goto j
}
base.MemoryFill(m,G+aD,int32(0),fZ)
goto j
c3:G=s
goto c4
c5:base.MemoryFill(m,aD,E,G)
goto c6
aC:H=F
goto aD
aE:base.MemoryFill(m,bN,E,H)
goto aF
}
func Fn29976(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var cC,E,q,cD,cE,F,h,cF,cG,i,G,H,I,J,K,L int32
var N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,j,ab int32
var cH,ac,r,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,av,b,aw,k,l,c,n,o,p,d,cI int32
var ax,s,cJ,cK,ay,f,cL,cM,g,az,aA,aB,aC,aD,aE,aF int32
var aG,aH,t,aI,aJ,aK,aL,cN,u,aM,aN,aO,aP,aQ,aR,aS int32
var aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8 int32
var a9,ba,bb,bc,bd,be,bf,e,cO,bg,v,bh,bi,bj,bk,bl int32
var bm,bn,w,cP,x,bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by int32
var bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO int32
var bP,bQ,bR,bS,bT,bU,bV,y,z,bW,bX,A,cQ,bY,B,bZ int32
var b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf int32
var cg,ch,C,cR,ci,D,cj,ck,cl,cm,cn,co,cp,cq,cr,cs int32
var ct,cu,cv,cw,cx,cy,cz,cA,cB int32
cC=int32(*_u8(a,uint32(l0)))
E=8
q=int32(uint32(cC*19077)>>(uint(E)%32))
cD=int32(*_u8(a,uint32(l4)))
cE=int32(*_u8(a,uint32(l5)))
F=16
h=cD|cE<<(uint(F)%32)
cF=int32(*_u8(a,uint32(l2)))
cG=int32(*_u8(a,uint32(l3)))
i=cF|cG<<(uint(F)%32)
G=h+i*3+131074
H=int32(uint32(G)>>18)
I=q+int32(uint32(H*26149)>>(uint(E)%32))
J=14234
K=I-J
if uint32(J)<=uint32(I){L=255
}else{L=0
}
if uint32(K)<16384{N=int32(uint32(K)>>6)
}else{N=L
}
*_u8(a,uint32(l6)+2)=uint8(N)
O=255
P=int32(uint32(G)>>2)&O
Q=int32(uint32(P*33050)>>8)+q
R=17685
S=Q-R
if uint32(R)<=uint32(Q){T=O
}else{T=0
}
if uint32(S)<16384{U=int32(uint32(S)>>6)
}else{U=T
}
*_u8(a,uint32(l6))=uint8(U)
V=8
W=q-(int32(uint32(H*13320)>>(uint(V)%32))+int32(uint32(P*6419)>>(uint(V)%32)))
X=W+8708
if-8708<=W{Y=255
}else{Y=0
}
if uint32(X)<16384{Z=int32(uint32(X)>>6)
}else{Z=Y
}
*_u8(a,uint32(l6)+1)=uint8(Z)
aa=1
j=l8-aa
ab=j>>(uint(aa)%32)
if l1!=0{cH=int32(*_u8(a,uint32(l1)))
ac=8
r=int32(uint32(cH*19077)>>(uint(ac)%32))
ad=i+h*3+131074
ae=int32(uint32(ad)>>18)
af=r+int32(uint32(ae*26149)>>(uint(ac)%32))
ag=14234
ah=af-ag
if uint32(ag)<=uint32(af){ai=255
}else{ai=0
}
if uint32(ah)<16384{aj=int32(uint32(ah)>>6)
}else{aj=ai
}
*_u8(a,uint32(l7)+2)=uint8(aj)
ak=255
al=int32(uint32(ad)>>2)&ak
am=r+int32(uint32(al*33050)>>8)
an=17685
ao=am-an
if uint32(an)<=uint32(am){ap=ak
}else{ap=0
}
if uint32(ao)<16384{aq=int32(uint32(ao)>>6)
}else{aq=ap
}
*_u8(a,uint32(l7))=uint8(aq)
ar=8
as=r-(int32(uint32(al*6419)>>(uint(ar)%32))+int32(uint32(ae*13320)>>(uint(ar)%32)))
at=as+8708
if-8708<=as{au=255
}else{au=0
}
if uint32(at)<16384{av=int32(uint32(at)>>6)
}else{av=au
}
*_u8(a,uint32(l7)+1)=uint8(av)
}else{}
if ab<=0{y=h
z=i
}else{b=1
aw=0
k=aw
l=i
c=aw
n=l0+b
o=h
p=l1+b
for{d=k+l6
cI=int32(*_u8(a,uint32(n)))
ax=8
s=int32(uint32(cI*19077)>>(uint(ax)%32))
cJ=int32(*_u8(a,uint32(c+(l4+b))))
cK=int32(*_u8(a,uint32(c+(l5+b))))
ay=16
f=cJ|cK<<(uint(ay)%32)
cL=int32(*_u8(a,uint32(c+(l2+b))))
cM=int32(*_u8(a,uint32(c+(l3+b))))
g=cL|cM<<(uint(ay)%32)
az=f+(g+(l+o))+524296
aA=int32(uint32(az+(g+o)<<1)>>3)
aB=aA+l
aC=int32(uint32(aB)>>17)
aD=s+int32(uint32(aC*26149)>>(uint(ax)%32))
aE=14234
aF=aD-aE
if uint32(aE)<=uint32(aD){aG=255
}else{aG=0
}
if uint32(aF)<16384{aH=int32(uint32(aF)>>6)
}else{aH=aG
}
*_u8(a,uint32(d+5))=uint8(aH)
t=8
aI=1
aJ=int32(uint32(az+(f+l)<<(uint(aI)%32))>>3)
aK=aJ+g
aL=int32(uint32(aK)>>17)
cN=int32(*_u8(a,uint32(n+aI)))
u=int32(uint32(cN*19077)>>(uint(t)%32))
aM=int32(uint32(aL*26149)>>(uint(t)%32))+u
aN=14234
aO=aM-aN
if uint32(aN)<=uint32(aM){aP=255
}else{aP=0
}
if uint32(aO)<16384{aQ=int32(uint32(aO)>>6)
}else{aQ=aP
}
*_u8(a,uint32(d+t))=uint8(aQ)
aR=255
aS=int32(uint32(aB)>>1)&aR
aT=int32(uint32(aS*33050)>>8)+s
aU=17685
aV=aT-aU
if uint32(aU)<=uint32(aT){aW=aR
}else{aW=0
}
if uint32(aV)<16384{aX=int32(uint32(aV)>>6)
}else{aX=aW
}
*_u8(a,uint32(d+3))=uint8(aX)
aY=6
aZ=255
a0=int32(uint32(aK)>>1)&aZ
a1=int32(uint32(a0*33050)>>8)+u
a2=17685
a3=a1-a2
if uint32(a2)<=uint32(a1){a4=aZ
}else{a4=0
}
if uint32(a3)<16384{a5=int32(uint32(a3)>>(uint(aY)%32))
}else{a5=a4
}
*_u8(a,uint32(d+aY))=uint8(a5)
a6=8
a7=s-(int32(uint32(aC*13320)>>(uint(a6)%32))+int32(uint32(aS*6419)>>(uint(a6)%32)))
a8=a7+8708
if-8708<=a7{a9=255
}else{a9=0
}
if uint32(a8)<16384{ba=int32(uint32(a8)>>6)
}else{ba=a9
}
*_u8(a,uint32(d+4))=uint8(ba)
bb=8
bc=u-(int32(uint32(aL*13320)>>(uint(bb)%32))+int32(uint32(a0*6419)>>(uint(bb)%32)))
bd=bc+8708
if-8708<=bc{be=255
}else{be=0
}
if uint32(bd)<16384{bf=int32(uint32(bd)>>6)
}else{bf=be
}
*_u8(a,uint32(d+7))=uint8(bf)
if l1!=0{e=k+l7
cO=int32(*_u8(a,uint32(p)))
bg=8
v=int32(uint32(cO*19077)>>(uint(bg)%32))
bh=o+aJ
bi=int32(uint32(bh)>>17)
bj=v+int32(uint32(bi*26149)>>(uint(bg)%32))
bk=14234
bl=bj-bk
if uint32(bk)<=uint32(bj){bm=255
}else{bm=0
}
if uint32(bl)<16384{bn=int32(uint32(bl)>>6)
}else{bn=bm
}
*_u8(a,uint32(e+5))=uint8(bn)
w=8
cP=int32(*_u8(a,uint32(p+1)))
x=int32(uint32(cP*19077)>>(uint(w)%32))
bo=f+aA
bp=int32(uint32(bo)>>17)
bq=x+int32(uint32(bp*26149)>>(uint(w)%32))
br=14234
bs=bq-br
if uint32(br)<=uint32(bq){bt=255
}else{bt=0
}
if uint32(bs)<16384{bu=int32(uint32(bs)>>6)
}else{bu=bt
}
*_u8(a,uint32(e+w))=uint8(bu)
bv=255
bw=int32(uint32(bh)>>1)&bv
bx=v+int32(uint32(bw*33050)>>8)
by=17685
bz=bx-by
if uint32(by)<=uint32(bx){bA=bv
}else{bA=0
}
if uint32(bz)<16384{bB=int32(uint32(bz)>>6)
}else{bB=bA
}
*_u8(a,uint32(e+3))=uint8(bB)
bC=6
bD=255
bE=int32(uint32(bo)>>1)&bD
bF=x+int32(uint32(bE*33050)>>8)
bG=17685
bH=bF-bG
if uint32(bG)<=uint32(bF){bI=bD
}else{bI=0
}
if uint32(bH)<16384{bJ=int32(uint32(bH)>>(uint(bC)%32))
}else{bJ=bI
}
*_u8(a,uint32(e+bC))=uint8(bJ)
bK=8
bL=v-(int32(uint32(bw*6419)>>(uint(bK)%32))+int32(uint32(bi*13320)>>(uint(bK)%32)))
bM=bL+8708
if-8708<=bL{bN=255
}else{bN=0
}
if uint32(bM)<16384{bO=int32(uint32(bM)>>6)
}else{bO=bN
}
*_u8(a,uint32(e+4))=uint8(bO)
bP=8
bQ=x-(int32(uint32(bE*6419)>>(uint(bP)%32))+int32(uint32(bp*13320)>>(uint(bP)%32)))
bR=bQ+8708
if-8708<=bQ{bS=255
}else{bS=0
}
if uint32(bR)<16384{bT=int32(uint32(bR)>>6)
}else{bT=bS
}
*_u8(a,uint32(e+7))=uint8(bT)
}else{}
bU=2
bV=c+1
if ab!=bV{k=k+6
l=g
c=bV
n=n+bU
o=f
p=p+bU
continue
}
break
break
}
y=f
z=g
}
if l8&1!=0{}else{bW=3
bX=j*bW
A=l6+bX
cQ=int32(*_u8(a,uint32(l0+j)))
bY=8
B=int32(uint32(cQ*19077)>>(uint(bY)%32))
bZ=y+z*bW+131074
b0=int32(uint32(bZ)>>18)
b1=B+int32(uint32(b0*26149)>>(uint(bY)%32))
b2=14234
b3=b1-b2
if uint32(b2)<=uint32(b1){b4=255
}else{b4=0
}
if uint32(b3)<16384{b5=int32(uint32(b3)>>6)
}else{b5=b4
}
*_u8(a,uint32(A)+2)=uint8(b5)
b6=255
b7=int32(uint32(bZ)>>2)&b6
b8=B+int32(uint32(b7*33050)>>8)
b9=17685
ca=b8-b9
if uint32(b9)<=uint32(b8){cb=b6
}else{cb=0
}
if uint32(ca)<16384{cc=int32(uint32(ca)>>6)
}else{cc=cb
}
*_u8(a,uint32(A))=uint8(cc)
cd=8
ce=B-(int32(uint32(b7*6419)>>(uint(cd)%32))+int32(uint32(b0*13320)>>(uint(cd)%32)))
cf=ce+8708
if-8708<=ce{cg=255
}else{cg=0
}
if uint32(cf)<16384{ch=int32(uint32(cf)>>6)
}else{ch=cg
}
*_u8(a,uint32(A)+1)=uint8(ch)
if l1==0{}else{C=l7+bX
cR=int32(*_u8(a,uint32(l1+j)))
ci=8
D=int32(uint32(cR*19077)>>(uint(ci)%32))
cj=z+y*3+131074
ck=int32(uint32(cj)>>18)
cl=D+int32(uint32(ck*26149)>>(uint(ci)%32))
cm=14234
cn=cl-cm
if uint32(cm)<=uint32(cl){co=255
}else{co=0
}
if uint32(cn)<16384{cp=int32(uint32(cn)>>6)
}else{cp=co
}
*_u8(a,uint32(C)+2)=uint8(cp)
cq=255
cr=int32(uint32(cj)>>2)&cq
cs=D+int32(uint32(cr*33050)>>8)
ct=17685
cu=cs-ct
if uint32(ct)<=uint32(cs){cv=cq
}else{cv=0
}
if uint32(cu)<16384{cw=int32(uint32(cu)>>6)
}else{cw=cv
}
*_u8(a,uint32(C))=uint8(cw)
cx=8
cy=D-(int32(uint32(cr*6419)>>(uint(cx)%32))+int32(uint32(ck*13320)>>(uint(cx)%32)))
cz=cy+8708
if-8708<=cy{cA=255
}else{cA=0
}
if uint32(cz)<16384{cB=int32(uint32(cz)>>6)
}else{cB=cA
}
*_u8(a,uint32(C)+1)=uint8(cB)
}
}
return
}
func Fn29977(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var cF,C,q,cG,cH,D,h,cI,cJ,i,E,F,G,H,I,J int32
var K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,j,Z int32
var cK,aa,r,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an int32
var ao,ap,aq,ar,as,at,b,au,k,l,c,n,o,p,d,av int32
var cL,aw,s,cM,cN,ax,f,cO,cP,g,ay,az,aA,aB,aC,aD int32
var aE,aF,aG,aH,aI,aJ,aK,aL,aM,cQ,t,aN,aO,aP,aQ,aR int32
var aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7 int32
var a8,a9,ba,bb,bc,bd,be,bf,bg,e,cR,bh,u,bi,bj,bk int32
var bl,bm,bn,bo,bp,cS,bq,v,br,bs,bt,bu,bv,bw,bx,by int32
var bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO int32
var bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,w,x,bZ,b0,y,cT int32
var b1,z,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf int32
var cg,ch,ci,cj,ck,A,cU,cl,B,cm,cn,co,cp,cq,cr,cs int32
var ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE int32
cF=int32(*_u8(a,uint32(l0)))
C=8
q=int32(uint32(cF*19077)>>(uint(C)%32))
cG=int32(*_u8(a,uint32(l4)))
cH=int32(*_u8(a,uint32(l5)))
D=16
h=cG|cH<<(uint(D)%32)
cI=int32(*_u8(a,uint32(l2)))
cJ=int32(*_u8(a,uint32(l3)))
i=cI|cJ<<(uint(D)%32)
E=h+i*3+131074
F=int32(uint32(E)>>18)
G=q+int32(uint32(F*26149)>>(uint(C)%32))
H=14234
I=G-H
if uint32(H)<=uint32(G){J=255
}else{J=0
}
if uint32(I)<16384{K=int32(uint32(I)>>6)
}else{K=J
}
*_u8(a,uint32(l6))=uint8(K)
L=255
N=int32(uint32(E)>>2)&L
O=int32(uint32(N*33050)>>8)+q
P=17685
Q=O-P
if uint32(P)<=uint32(O){R=L
}else{R=0
}
if uint32(Q)<16384{S=int32(uint32(Q)>>6)
}else{S=R
}
*_u8(a,uint32(l6)+2)=uint8(S)
T=8
U=q-(int32(uint32(F*13320)>>(uint(T)%32))+int32(uint32(N*6419)>>(uint(T)%32)))
V=U+8708
if-8708<=U{W=255
}else{W=0
}
if uint32(V)<16384{X=int32(uint32(V)>>6)
}else{X=W
}
*_u8(a,uint32(l6)+1)=uint8(X)
Y=1
j=l8-Y
Z=j>>(uint(Y)%32)
if l1!=0{cK=int32(*_u8(a,uint32(l1)))
aa=8
r=int32(uint32(cK*19077)>>(uint(aa)%32))
ab=i+h*3+131074
ac=int32(uint32(ab)>>18)
ad=r+int32(uint32(ac*26149)>>(uint(aa)%32))
ae=14234
af=ad-ae
if uint32(ae)<=uint32(ad){ag=255
}else{ag=0
}
if uint32(af)<16384{ah=int32(uint32(af)>>6)
}else{ah=ag
}
*_u8(a,uint32(l7))=uint8(ah)
ai=255
aj=int32(uint32(ab)>>2)&ai
ak=r+int32(uint32(aj*33050)>>8)
al=17685
am=ak-al
if uint32(al)<=uint32(ak){an=ai
}else{an=0
}
if uint32(am)<16384{ao=int32(uint32(am)>>6)
}else{ao=an
}
*_u8(a,uint32(l7)+2)=uint8(ao)
ap=8
aq=r-(int32(uint32(aj*6419)>>(uint(ap)%32))+int32(uint32(ac*13320)>>(uint(ap)%32)))
ar=aq+8708
if-8708<=aq{as=255
}else{as=0
}
if uint32(ar)<16384{at=int32(uint32(ar)>>6)
}else{at=as
}
*_u8(a,uint32(l7)+1)=uint8(at)
}else{}
if Z<=0{w=h
x=i
}else{b=1
au=0
k=au
l=i
c=au
n=l0+b
o=h
p=l1+b
for{d=k+l6
av=3
cL=int32(*_u8(a,uint32(n)))
aw=8
s=int32(uint32(cL*19077)>>(uint(aw)%32))
cM=int32(*_u8(a,uint32(c+(l4+b))))
cN=int32(*_u8(a,uint32(c+(l5+b))))
ax=16
f=cM|cN<<(uint(ax)%32)
cO=int32(*_u8(a,uint32(c+(l2+b))))
cP=int32(*_u8(a,uint32(c+(l3+b))))
g=cO|cP<<(uint(ax)%32)
ay=f+(g+(l+o))+524296
az=int32(uint32(ay+(g+o)<<1)>>(uint(av)%32))
aA=az+l
aB=int32(uint32(aA)>>17)
aC=s+int32(uint32(aB*26149)>>(uint(aw)%32))
aD=14234
aE=aC-aD
if uint32(aD)<=uint32(aC){aF=255
}else{aF=0
}
if uint32(aE)<16384{aG=int32(uint32(aE)>>6)
}else{aG=aF
}
*_u8(a,uint32(d+av))=uint8(aG)
aH=6
aI=1
aJ=int32(uint32(ay+(f+l)<<(uint(aI)%32))>>3)
aK=aJ+g
aL=int32(uint32(aK)>>17)
aM=8
cQ=int32(*_u8(a,uint32(n+aI)))
t=int32(uint32(cQ*19077)>>(uint(aM)%32))
aN=int32(uint32(aL*26149)>>(uint(aM)%32))+t
aO=14234
aP=aN-aO
if uint32(aO)<=uint32(aN){aQ=255
}else{aQ=0
}
if uint32(aP)<16384{aR=int32(uint32(aP)>>(uint(aH)%32))
}else{aR=aQ
}
*_u8(a,uint32(d+aH))=uint8(aR)
aS=255
aT=int32(uint32(aA)>>1)&aS
aU=int32(uint32(aT*33050)>>8)+s
aV=17685
aW=aU-aV
if uint32(aV)<=uint32(aU){aX=aS
}else{aX=0
}
if uint32(aW)<16384{aY=int32(uint32(aW)>>6)
}else{aY=aX
}
*_u8(a,uint32(d+5))=uint8(aY)
aZ=8
a0=255
a1=int32(uint32(aK)>>1)&a0
a2=int32(uint32(a1*33050)>>(uint(aZ)%32))+t
a3=17685
a4=a2-a3
if uint32(a3)<=uint32(a2){a5=a0
}else{a5=0
}
if uint32(a4)<16384{a6=int32(uint32(a4)>>6)
}else{a6=a5
}
*_u8(a,uint32(d+aZ))=uint8(a6)
a7=8
a8=s-(int32(uint32(aB*13320)>>(uint(a7)%32))+int32(uint32(aT*6419)>>(uint(a7)%32)))
a9=a8+8708
if-8708<=a8{ba=255
}else{ba=0
}
if uint32(a9)<16384{bb=int32(uint32(a9)>>6)
}else{bb=ba
}
*_u8(a,uint32(d+4))=uint8(bb)
bc=8
bd=t-(int32(uint32(aL*13320)>>(uint(bc)%32))+int32(uint32(a1*6419)>>(uint(bc)%32)))
be=bd+8708
if-8708<=bd{bf=255
}else{bf=0
}
if uint32(be)<16384{bg=int32(uint32(be)>>6)
}else{bg=bf
}
*_u8(a,uint32(d+7))=uint8(bg)
if l1!=0{e=k+l7
cR=int32(*_u8(a,uint32(p)))
bh=8
u=int32(uint32(cR*19077)>>(uint(bh)%32))
bi=o+aJ
bj=int32(uint32(bi)>>17)
bk=u+int32(uint32(bj*26149)>>(uint(bh)%32))
bl=14234
bm=bk-bl
if uint32(bl)<=uint32(bk){bn=255
}else{bn=0
}
if uint32(bm)<16384{bo=int32(uint32(bm)>>6)
}else{bo=bn
}
*_u8(a,uint32(e+3))=uint8(bo)
bp=6
cS=int32(*_u8(a,uint32(p+1)))
bq=8
v=int32(uint32(cS*19077)>>(uint(bq)%32))
br=f+az
bs=int32(uint32(br)>>17)
bt=v+int32(uint32(bs*26149)>>(uint(bq)%32))
bu=14234
bv=bt-bu
if uint32(bu)<=uint32(bt){bw=255
}else{bw=0
}
if uint32(bv)<16384{bx=int32(uint32(bv)>>(uint(bp)%32))
}else{bx=bw
}
*_u8(a,uint32(e+bp))=uint8(bx)
by=255
bz=int32(uint32(bi)>>1)&by
bA=u+int32(uint32(bz*33050)>>8)
bB=17685
bC=bA-bB
if uint32(bB)<=uint32(bA){bD=by
}else{bD=0
}
if uint32(bC)<16384{bE=int32(uint32(bC)>>6)
}else{bE=bD
}
*_u8(a,uint32(e+5))=uint8(bE)
bF=8
bG=255
bH=int32(uint32(br)>>1)&bG
bI=v+int32(uint32(bH*33050)>>(uint(bF)%32))
bJ=17685
bK=bI-bJ
if uint32(bJ)<=uint32(bI){bL=bG
}else{bL=0
}
if uint32(bK)<16384{bM=int32(uint32(bK)>>6)
}else{bM=bL
}
*_u8(a,uint32(e+bF))=uint8(bM)
bN=8
bO=u-(int32(uint32(bz*6419)>>(uint(bN)%32))+int32(uint32(bj*13320)>>(uint(bN)%32)))
bP=bO+8708
if-8708<=bO{bQ=255
}else{bQ=0
}
if uint32(bP)<16384{bR=int32(uint32(bP)>>6)
}else{bR=bQ
}
*_u8(a,uint32(e+4))=uint8(bR)
bS=8
bT=v-(int32(uint32(bH*6419)>>(uint(bS)%32))+int32(uint32(bs*13320)>>(uint(bS)%32)))
bU=bT+8708
if-8708<=bT{bV=255
}else{bV=0
}
if uint32(bU)<16384{bW=int32(uint32(bU)>>6)
}else{bW=bV
}
*_u8(a,uint32(e+7))=uint8(bW)
}else{}
bX=2
bY=c+1
if Z!=bY{k=k+6
l=g
c=bY
n=n+bX
o=f
p=p+bX
continue
}
break
break
}
w=f
x=g
}
if l8&1!=0{}else{bZ=3
b0=j*bZ
y=l6+b0
cT=int32(*_u8(a,uint32(l0+j)))
b1=8
z=int32(uint32(cT*19077)>>(uint(b1)%32))
b2=w+x*bZ+131074
b3=int32(uint32(b2)>>18)
b4=z+int32(uint32(b3*26149)>>(uint(b1)%32))
b5=14234
b6=b4-b5
if uint32(b5)<=uint32(b4){b7=255
}else{b7=0
}
if uint32(b6)<16384{b8=int32(uint32(b6)>>6)
}else{b8=b7
}
*_u8(a,uint32(y))=uint8(b8)
b9=255
ca=int32(uint32(b2)>>2)&b9
cb=z+int32(uint32(ca*33050)>>8)
cc=17685
cd=cb-cc
if uint32(cc)<=uint32(cb){ce=b9
}else{ce=0
}
if uint32(cd)<16384{cf=int32(uint32(cd)>>6)
}else{cf=ce
}
*_u8(a,uint32(y)+2)=uint8(cf)
cg=8
ch=z-(int32(uint32(ca*6419)>>(uint(cg)%32))+int32(uint32(b3*13320)>>(uint(cg)%32)))
ci=ch+8708
if-8708<=ch{cj=255
}else{cj=0
}
if uint32(ci)<16384{ck=int32(uint32(ci)>>6)
}else{ck=cj
}
*_u8(a,uint32(y)+1)=uint8(ck)
if l1==0{}else{A=l7+b0
cU=int32(*_u8(a,uint32(l1+j)))
cl=8
B=int32(uint32(cU*19077)>>(uint(cl)%32))
cm=x+w*3+131074
cn=int32(uint32(cm)>>18)
co=B+int32(uint32(cn*26149)>>(uint(cl)%32))
cp=14234
cq=co-cp
if uint32(cp)<=uint32(co){cr=255
}else{cr=0
}
if uint32(cq)<16384{cs=int32(uint32(cq)>>6)
}else{cs=cr
}
*_u8(a,uint32(A))=uint8(cs)
ct=255
cu=int32(uint32(cm)>>2)&ct
cv=B+int32(uint32(cu*33050)>>8)
cw=17685
cx=cv-cw
if uint32(cw)<=uint32(cv){cy=ct
}else{cy=0
}
if uint32(cx)<16384{cz=int32(uint32(cx)>>6)
}else{cz=cy
}
*_u8(a,uint32(A)+2)=uint8(cz)
cA=8
cB=B-(int32(uint32(cu*6419)>>(uint(cA)%32))+int32(uint32(cn*13320)>>(uint(cA)%32)))
cC=cB+8708
if-8708<=cB{cD=255
}else{cD=0
}
if uint32(cC)<16384{cE=int32(uint32(cC)>>6)
}else{cE=cD
}
*_u8(a,uint32(A)+1)=uint8(cE)
}
}
return
}
func Fn30627(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var bP,l,bQ,b,c,bR,bS,y,bT,bU,z,g,A,h,B,bV int32
var bW,n,o,C,bX,bY,D,bZ,b0,E,F,i,G,j,H,I int32
var f,J,b1,b2,K,b3,b4,L,N,O,b5,b6,P,b7,b8,Q int32
var b9,ca,R,S,T,U,V,W,X,Y,cb,cc,Z,cd,ce,aa int32
var ab,ac,cf,cg,ad,ch,ci,ae,cj,ck,af,ag,ah,ai,aj,ak int32
var cl,cm,al,cn,co,am,an,ao,cp,cq,ap,cr,cs,aq,ct,cu int32
var ar,as,at,au,av,aw,ax,cv,cw,ay,cx,cy,az,aA,aB,cz int32
var cA,aC,cB,cC,aD,aE,cD,cE,aF,aG,aH,aI,p,q,r,aJ int32
var aK,aL,aM,d,e,cF,cG,k,aN,aO,cH,cI,s,cJ,cK,t int32
var aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4 int32
var a5,a6,a7,a8,a9,cL,cM,ba,bb,cN,cO,cP,cQ,u,x,bc int32
var bd,be,bf,bg,bh,bi,bj,bk,bl,bm,cR,cS,bn,bo,cT,cU int32
var cV,cW,v,bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz,cX,cY int32
var bA,bB,cZ,c0,c1,c2,w,bC,bD,bE,bF,bG,bH,bI,bJ,bK int32
var bL,bM,c3,c4,bN,bO,c5,c6,c7 int32
bP= *_i32(a,uint32(l3))
l=bP+l4
bQ= *_i32(a,uint32(l0)+324)
b=bQ+128
c= *_i32(a,uint32(l1)+80)
bR= *_i32(a,uint32(c)+108)
bS=int32(*_i16(a,uint32(l2)+54))
y=bR*bS
bT= *_i32(a,uint32(c)+44)
bU=int32(*_i16(a,uint32(l2)+22))
z=bT*bU
g=6810
A=(y+z)*g
h=4209
B=A+z*h
bV=int32(*_i16(a,uint32(l2)+6))
bW= *_i32(a,uint32(c)+12)
n=13
o=1024
C=bV*bW<<(uint(n)%32)|o
bX= *_i32(a,uint32(c)+76)
bY=int32(*_i16(a,uint32(l2)+38))
D=bX*bY
bZ= *_i32(a,uint32(c)+140)
b0=int32(*_i16(a,uint32(l2)+70))
E=bZ*b0
F=D-E
i=2896
G=C+F*i
j=6476
H=(D+E)*j
I=G+H
f=11
J=(B+I)>>(uint(f)%32)
b1= *_i32(a,uint32(c)+100)
b2=int32(*_i16(a,uint32(l2)+50))
K=b1*b2
b3= *_i32(a,uint32(c)+36)
b4=int32(*_i16(a,uint32(l2)+18))
L=b3*b4
N=(K+L)*g
O=N+L*h
b5=int32(*_i16(a,uint32(l2)+2))
b6= *_i32(a,uint32(c)+4)
P=b5*b6<<(uint(n)%32)|o
b7= *_i32(a,uint32(c)+68)
b8=int32(*_i16(a,uint32(l2)+34))
Q=b7*b8
b9= *_i32(a,uint32(c)+132)
ca=int32(*_i16(a,uint32(l2)+66))
R=b9*ca
S=Q-R
T=P+S*i
U=(Q+R)*j
V=T+U
W=(O+V)>>(uint(f)%32)
X=(J+W)*g
Y=X+W*h
cb= *_i32(a,uint32(c)+104)
cc=int32(*_i16(a,uint32(l2)+52))
Z=cb*cc
cd= *_i32(a,uint32(c)+40)
ce=int32(*_i16(a,uint32(l2)+20))
aa=cd*ce
ab=(Z+aa)*g
ac=ab+aa*h
cf=int32(*_i16(a,uint32(l2)+4))
cg= *_i32(a,uint32(c)+8)
ad=cf*cg<<(uint(n)%32)|o
ch= *_i32(a,uint32(c)+72)
ci=int32(*_i16(a,uint32(l2)+36))
ae=ch*ci
cj= *_i32(a,uint32(c)+136)
ck=int32(*_i16(a,uint32(l2)+68))
af=cj*ck
ag=ae-af
ah=ad+ag*i
ai=(ae+af)*j
aj=ah+ai
ak=(ac+aj)>>(uint(f)%32)
cl= *_i32(a,uint32(c)+112)
cm=int32(*_i16(a,uint32(l2)+56))
al=cl*cm
cn= *_i32(a,uint32(c)+48)
co=int32(*_i16(a,uint32(l2)+24))
am=cn*co
an=(al+am)*g
ao=an+am*h
cp=int32(*_i16(a,uint32(l2)+8))
cq= *_i32(a,uint32(c)+16)
ap=cp*cq<<(uint(n)%32)|o
cr= *_i32(a,uint32(c)+80)
cs=int32(*_i16(a,uint32(l2)+40))
aq=cr*cs
ct= *_i32(a,uint32(c)+144)
cu=int32(*_i16(a,uint32(l2)+72))
ar=ct*cu
as=aq-ar
at=ap+as*i
au=(aq+ar)*j
av=at+au
aw=(ao+av)>>(uint(f)%32)
ax=ak-aw
cv= *_i32(a,uint32(c)+96)
cw=int32(*_i16(a,uint32(l2)+48))
ay=cv*cw
cx= *_i32(a,uint32(c)+32)
cy=int32(*_i16(a,uint32(l2)+16))
az=cx*cy
aA=(ay+az)*g
aB=aA+az*h
cz= *_i32(a,uint32(c)+64)
cA=int32(*_i16(a,uint32(l2)+32))
aC=cz*cA
cB= *_i32(a,uint32(c)+128)
cC=int32(*_i16(a,uint32(l2)+64))
aD=cB*cC
aE=aC-aD
cD=int32(*_i16(a,uint32(l2)))
cE= *_i32(a,uint32(c))
aF=cD*cE<<(uint(n)%32)|o
aG=aE*i+aF
aH=(aC+aD)*j
aI=aG+aH
p=2
q= -8192
r=131072
aJ=(aB+aI)<<(uint(p)%32)&q+r
aK=ax*i+aJ
aL=(ak+aw)*j
aM=aK+aL
d=18
e=1023
cF=int32(*_u8(a,uint32(b+int32(uint32(Y+aM)>>(uint(d)%32))&e)))
*_u8(a,uint32(l))=uint8(cF)
cG=int32(*_u8(a,uint32(b+int32(uint32(aM-Y)>>(uint(d)%32))&e)))
*_u8(a,uint32(l)+4)=uint8(cG)
k= -17828
aN=X+J*k
aO=aK-aL
cH=int32(*_u8(a,uint32(b+int32(uint32(aN+aO)>>(uint(d)%32))&e)))
*_u8(a,uint32(l)+1)=uint8(cH)
cI=int32(*_u8(a,uint32(b+int32(uint32(aO-aN)>>(uint(d)%32))&e)))
*_u8(a,uint32(l)+3)=uint8(cI)
s=268423872
cJ=int32(*_u8(a,uint32(b+int32(uint32(ax*s+aJ)>>(uint(d)%32))&e)))
*_u8(a,uint32(l)+2)=uint8(cJ)
cK= *_i32(a,uint32(l3)+4)
t=cK+l4
aP=A+y*k
aQ=G-H
aR=(aP+aQ)>>(uint(f)%32)
aS=N+K*k
aT=T-U
aU=(aS+aT)>>(uint(f)%32)
aV=(aR+aU)*g
aW=aV+aU*h
aX=ab+Z*k
aY=ah-ai
aZ=(aX+aY)>>(uint(f)%32)
a0=an+al*k
a1=at-au
a2=(a0+a1)>>(uint(f)%32)
a3=aZ-a2
a4=aA+ay*k
a5=aG-aH
a6=(a4+a5)<<(uint(p)%32)&q+r
a7=a3*i+a6
a8=(aZ+a2)*j
a9=a7+a8
cL=int32(*_u8(a,uint32(b+int32(uint32(aW+a9)>>(uint(d)%32))&e)))
*_u8(a,uint32(t))=uint8(cL)
cM=int32(*_u8(a,uint32(b+int32(uint32(a9-aW)>>(uint(d)%32))&e)))
*_u8(a,uint32(t)+4)=uint8(cM)
ba=aV+aR*k
bb=a7-a8
cN=int32(*_u8(a,uint32(b+int32(uint32(ba+bb)>>(uint(d)%32))&e)))
*_u8(a,uint32(t)+1)=uint8(cN)
cO=int32(*_u8(a,uint32(b+int32(uint32(bb-ba)>>(uint(d)%32))&e)))
*_u8(a,uint32(t)+3)=uint8(cO)
cP=int32(*_u8(a,uint32(b+int32(uint32(a3*s+a6)>>(uint(d)%32))&e)))
*_u8(a,uint32(t)+2)=uint8(cP)
cQ= *_i32(a,uint32(l3)+8)
u=cQ+l4
x= -11584
bc=(F*x+C)>>(uint(f)%32)
bd=(S*x+P)>>(uint(f)%32)
be=(bc+bd)*g
bf=be+bd*h
bg=(aE*1073730240+aF)<<(uint(p)%32)&q+r
bh=(ag*x+ad)>>(uint(f)%32)
bi=(as*x+ap)>>(uint(f)%32)
bj=bh-bi
bk=bg+bj*i
bl=(bh+bi)*j
bm=bk+bl
cR=int32(*_u8(a,uint32(b+int32(uint32(bf+bm)>>(uint(d)%32))&e)))
*_u8(a,uint32(u))=uint8(cR)
cS=int32(*_u8(a,uint32(b+int32(uint32(bm-bf)>>(uint(d)%32))&e)))
*_u8(a,uint32(u)+4)=uint8(cS)
bn=be+bc*k
bo=bk-bl
cT=int32(*_u8(a,uint32(b+int32(uint32(bn+bo)>>(uint(d)%32))&e)))
*_u8(a,uint32(u)+1)=uint8(cT)
cU=int32(*_u8(a,uint32(b+int32(uint32(bo-bn)>>(uint(d)%32))&e)))
*_u8(a,uint32(u)+3)=uint8(cU)
cV=int32(*_u8(a,uint32(b+int32(uint32(bj*s+bg)>>(uint(d)%32))&e)))
*_u8(a,uint32(u)+2)=uint8(cV)
cW= *_i32(a,uint32(l3)+12)
v=cW+l4
bp=(aQ-aP)>>(uint(f)%32)
bq=(aT-aS)>>(uint(f)%32)
br=(bp+bq)*g
bs=br+bq*h
bt=(a5-a4)<<(uint(p)%32)&q+r
bu=(aY-aX)>>(uint(f)%32)
bv=(a1-a0)>>(uint(f)%32)
bw=bu-bv
bx=bt+bw*i
by=(bu+bv)*j
bz=bx+by
cX=int32(*_u8(a,uint32(b+int32(uint32(bs+bz)>>(uint(d)%32))&e)))
*_u8(a,uint32(v))=uint8(cX)
cY=int32(*_u8(a,uint32(b+int32(uint32(bz-bs)>>(uint(d)%32))&e)))
*_u8(a,uint32(v)+4)=uint8(cY)
bA=br+bp*k
bB=bx-by
cZ=int32(*_u8(a,uint32(b+int32(uint32(bA+bB)>>(uint(d)%32))&e)))
*_u8(a,uint32(v)+1)=uint8(cZ)
c0=int32(*_u8(a,uint32(b+int32(uint32(bB-bA)>>(uint(d)%32))&e)))
*_u8(a,uint32(v)+3)=uint8(c0)
c1=int32(*_u8(a,uint32(b+int32(uint32(bw*s+bt)>>(uint(d)%32))&e)))
*_u8(a,uint32(v)+2)=uint8(c1)
c2= *_i32(a,uint32(l3)+16)
w=c2+l4
bC=(I-B)>>(uint(f)%32)
bD=(V-O)>>(uint(f)%32)
bE=(bC+bD)*g
bF=bE+bD*h
bG=(aI-aB)<<(uint(p)%32)&q+r
bH=(aj-ac)>>(uint(f)%32)
bI=(av-ao)>>(uint(f)%32)
bJ=bH-bI
bK=bG+bJ*i
bL=(bH+bI)*j
bM=bK+bL
c3=int32(*_u8(a,uint32(b+int32(uint32(bF+bM)>>(uint(d)%32))&e)))
*_u8(a,uint32(w))=uint8(c3)
c4=int32(*_u8(a,uint32(b+int32(uint32(bM-bF)>>(uint(d)%32))&e)))
*_u8(a,uint32(w)+4)=uint8(c4)
bN=bE+bC*k
bO=bK-bL
c5=int32(*_u8(a,uint32(b+int32(uint32(bN+bO)>>(uint(d)%32))&e)))
*_u8(a,uint32(w)+1)=uint8(c5)
c6=int32(*_u8(a,uint32(b+int32(uint32(bO-bN)>>(uint(d)%32))&e)))
*_u8(a,uint32(w)+3)=uint8(c6)
c7=int32(*_u8(a,uint32(b+int32(uint32(bJ*s+bG)>>(uint(d)%32))&e)))
*_u8(a,uint32(w)+2)=uint8(c7)
return
}
func Fn30909(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var at,cc,d,O,au,av,P,aw,cd,ax,ce,ay,cf,cg,b,h int32
var az,c,Q,aA,ch,aB,ci,cj,R,ck,aC,aD,aE,cl,cm,cn int32
var co,f,S,T,U,cp,cq,aF,aG,g,aH,aI,aJ,cr,aK,aL int32
var aM,aN,aO,aP,i,j,aQ,s,cs,ct,aR,aS,cu,cv,aT,aU int32
var cw,cx,aV,aW,cy,cz,t,aX,aY,aZ,a0,a1,a2,a3,a4,V int32
var W,a5,cA,cB,X,a6,a7,a8,a9,ba,bb,bc,k,bd,cC,cD int32
var cE,cF,u,be,bf,bg,bh,bi,Y,bj,cG,Z,bk,v,w,aa int32
var o,bl,ab,cH,bm,bn,cI,bo,cJ,cK,cL,x,y,z,bp,p int32
var cM,q,ac,ad,e,bq,br,bs,A,bt,B,C,cN,ae,cO,bu int32
var cP,bv,cQ,af,bw,bx,ag,by,ah,cR,bz,bA,bB,bC,bD,r int32
var ai,bE,bF,bG,cS,D,E,bH,bI,aj,cT,cU,ak,F,G,cV int32
var al,am,bJ,an,bK,bL,cW,cX,bM,bN,cY,cZ,l,H,bO,I int32
var bP,c0,ao,c1,ap,bQ,bR,bS,c2,aq,bT,c3,bU,c4,bV,c5 int32
var c6,c7,c8,c9,da,db,bW,J,bX,bY,bZ,b0,n,b1,ar,b2 int32
var as,b3,b4,dc,K int32
var b5,L,b6,b7,b8,b9,dd,ca,cb,N int64
_=cV
at=0
cc=m.G0
d=cc-16
m.G0=d
*_i32(a,uint32(d)+12)=at
O= *_i32(a,uint32(l0)+100)
au= *_i32(a,uint32(l0)+784)
if au==at{goto r
}
b=au
s:h= *_i32(a,uint32(b)+12)
az= *_i32(a,uint32(h))
if uint32(l1)<uint32(az){goto t
}
c=az
u:if c==0{goto g
}
Q=l2
aA=c
v:ch= *_i32(a,uint32(Q))
if 4294836222<uint32(ch-65537){goto w
}
*_i32(a,uint32(d)+12)=6
a:dc= *_i32(a,uint32(d)+12)
K=dc
c:m.G0=d+16
return K
r:av=0
*_u8(a,uint32(l0)+781)=uint8(av)
if l1==av{goto a
}
P=l2
aw=l1
x:cd= *_i32(a,uint32(P))
if cd==0{goto y
}
ce=1
*_u8(a,uint32(l0)+781)=uint8(ce)
ay=Fn30911(m,l0,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto b
}
*_i32(a,uint32(d)+12)=ay
if ay!=0{goto a
}
cg= *_i32(a,uint32(l0)+784)
b=cg
goto s
y:ax=aw-1
if ax!=0{P=P+4
aw=ax
goto x
}
goto a
b:return 0
g:ci=int32(*_u8(a,uint32(l0)+780))
if ci!=0{goto h
}
cj= *_i32(a,uint32(b)+80)
if cj!=0{goto h
}
R=Fn30924(m,l0)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
*_i32(a,uint32(d)+12)=R
if R!=0{goto z
}
aC=0
A:if aC!=0{goto a
}
*_i32(a,uint32(d)+12)=0
h:aD= *_i32(a,uint32(b)+4)
if aD==0{goto B
}
C:f= *_i32(a,uint32(b)+8)
if f!=0{goto D
}
bn=0
cI= *_i32(a,uint32(h))
bo=Fn30732(m,O,4,bn,cI,bn,d+12)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto b
}
*_i32(a,uint32(b)+8)=bo
cK= *_i32(a,uint32(d)+12)
if cK!=0{goto a
}
cL= *_i32(a,uint32(h))
x=cL
y=bo
z=1
d: *_i32(a,uint32(b))=x
if l2==0{goto i
}
bp=c<<2
if bp==0{goto i
}
base.MemoryCopy(m,y,l2,bp)
i:if l3==0{goto j
}
p= *_i32(a,uint32(b)+4)
if aD==0{goto E
}
q=c
F:ac= *_i32(a,uint32(l0)+784)
ad= *_i32(a,uint32(ac))
if uint32(q)<uint32(ad){goto G
}
e=ad
H:if e==0{goto k
}
bq= *_i32(a,uint32(b)+8)
br=e&3
bs=0
if 4<=uint32(e){goto I
}
bw=bs
J:bx=bw<<2
ag=bx+p
by=br
ah=bq+bx
K:cR= *_i32(a,uint32(ah))
*_i32(a,uint32(ag))=cR
bz=4
bA=by-1
if bA!=0{ag=ag+bz
by=bA
ah=ah+bz
goto K
}
k:if uint32(q)<=uint32(ad){goto l
}
bB=(q-e)<<2
if bB==0{goto l
}
base.MemoryFill(m,p+e<<2,int32(0),bB)
l:bC= *_i32(a,uint32(ac)+28)
if bC==0{goto e
}
if e==0{goto e
}
bD= *_i32(a,uint32(bC))
if bD==0{goto e
}
r=bD
ai=0
L:bE=int32(*_u16(a,uint32(r)))
if uint32(bE)<2{goto m
}
bF=p+ai<<2
bG= *_i32(a,uint32(bF))
cS= *_i32(a,uint32(r)+4)
D=0
M:E=D+cS
bH= *_i32(a,uint32(E+12))
if bG<bH{goto N
}
bM=D+8
if bE<<3-8!=bM{D=bM
goto M
}
m:bN=ai+1
if bN!=e{r=r+8
ai=bN
goto L
}
O:cY= *_i32(a,uint32(ac)+12)
cZ= *_i32(a,uint32(cY)+12)
l=cZ+12
H=p
bO=e
P:I= *_i32(a,uint32(H))
if I<0{goto Q
}
ao= *_i32(a,uint32(l-4))
if I==0{ap=ao
goto n
}
c1= *_i32(a,uint32(l))
cb=base.I64_extend_i32_s(c1-ao)*base.I64_extend_i32_u(I)
ap=ao+base.I32_wrap_i64(int64(uint64(cb+cb>>63+32768)>>16))
n: *_i32(a,uint32(H))=ap
bQ=bO-1
if bQ!=0{l=l+24
H=H+4
bO=bQ
goto P
}
j:bR=0
*_u8(a,uint32(l0)+781)=uint8(bR)
bS= *_i32(a,uint32(b))
if bS==bR{goto o
}
c2= *_i32(a,uint32(b)+8)
aq=c2
bT=bS
R:c3= *_i32(a,uint32(aq))
if c3==0{goto S
}
c4=1
*_u8(a,uint32(l0)+781)=uint8(c4)
o:bV= *_i32(a,uint32(l0)+756)
if bV==0{goto p
}
switch z-1{case 0:goto T
case 1:goto U
default:}
p:J= *_i32(a,uint32(b)+60)
if J==0{goto a
}
bX=J&7
bY= *_i32(a,uint32(b)+68)
bZ=0
if 8<=uint32(J){goto V
}
b2=bZ
W:as=bY+b2<<2
b3=bX
X: *_i32(a,uint32(as))= -131072
b4=b3-1
if b4!=0{as=as+4
b3=b4
goto X
}
goto a
t:c=l1
goto u
w:aB=aA-1
if aB!=0{Q=Q+4
aA=aB
goto v
}
goto g
z:aC=base.B2i32(R!=142)
goto A
B:aE=0
cl= *_i32(a,uint32(h))
cm=Fn30732(m,O,4,aE,cl,aE,d+12)
a=m.M
cn=m.ExcPending
if cn!=0{goto b
}
*_i32(a,uint32(b)+4)=cm
co= *_i32(a,uint32(d)+12)
if co!=0{goto a
}
goto C
D:if c!=0{goto Y
}
Z:g= *_i32(a,uint32(h))
aH= *_i32(a,uint32(l0)+4)
if aH&2147418112!=0{goto aa
}
if uint32(g)<=uint32(c){K= -1
goto c
}
a8=g-c
a9=a8&3
ba=f+c<<2
bb=0
if uint32(c-g)<=4294967292{goto ab
}
bg=bb
bh=ba
ac:bi=bg
Y=bh
bj=a9
ad:cG= *_i32(a,uint32(Y))
if cG!=0{goto ae
}
Z=bi
af:bk=bj-1
if bk!=0{bi=Z
Y=Y+4
bj=bk
goto ad
}
v=Z
f:if v&255==0{goto ag
}
w=c
aa=0
ah:o= *_i32(a,uint32(h))
if uint32(o)<=uint32(w){x=o
y=f
z=aa
goto d
}
bl=w
ab=f+w<<2
ai:cH= *_i32(a,uint32(ab))
if cH==0{goto aj
}
x=o
y=f
z=2
goto d
ag:K= -1
goto c
Y:S=0
T=f
U=l2
ak:cp= *_i32(a,uint32(T))
cq= *_i32(a,uint32(U))
if cp!=cq{w=S
aa=2
goto ah
}
aF=4
aG=S+1
if c!=aG{S=aG
T=T+aF
U=U+aF
goto ak
}
goto Z
aa:if uint32(g)<=uint32(c){K= -1
goto c
}
aI=2
aJ=c<<(uint(aI)%32)
cr= *_i32(a,uint32(b)+20)
aK=aJ+(cr+g*(int32(uint32(aH)>>16)-1)<<(uint(aI)%32))
aL=g-c
aM=aL&3
aN=aJ+f
aO=0
if uint32(c-g)<=4294967292{goto al
}
a1=aO
a2=aK
a3=aN
am:a4=a1
V=a2
W=a3
a5=aM
an:cA= *_i32(a,uint32(W))
cB= *_i32(a,uint32(V))
if cA!=cB{goto ao
}
X=a4
ap:a6=4
a7=a5-1
if a7!=0{a4=X
V=V+a6
W=W+a6
a5=a7
goto an
}
v=X
goto f
al:aP=aO
i=aK
j=aN
aQ=aL& -4
aq:s=1
cs= *_i32(a,uint32(j))
ct= *_i32(a,uint32(i))
if cs!=ct{goto ar
}
aR=aP
as:aS=4
cu= *_i32(a,uint32(j+aS))
cv= *_i32(a,uint32(i+aS))
if cu!=cv{goto at
}
aT=aR
au:aU=8
cw= *_i32(a,uint32(j+aU))
cx= *_i32(a,uint32(i+aU))
if cw!=cx{goto av
}
aV=aT
aw:aW=12
cy= *_i32(a,uint32(j+aW))
cz= *_i32(a,uint32(i+aW))
if cy!=cz{goto ax
}
t=aV
ay:aX=16
aY=j+aX
aZ=i+aX
a0=aQ-4
if a0!=0{aP=t
i=aZ
j=aY
aQ=a0
goto aq
}
if aM==0{v=t
goto f
}
a1=t
a2=aZ
a3=aY
goto am
ar:aR=s
goto as
at:aT=s
goto au
av:aV=s
goto aw
ax:t=s
goto ay
ao:X=1
goto ap
ab:bc=bb
k=ba
bd=a8& -4
az:cC= *_i32(a,uint32(k+12))
cD= *_i32(a,uint32(k+8))
cE= *_i32(a,uint32(k+4))
cF= *_i32(a,uint32(k))
if cC|cD|(cE|cF)!=0{goto aA
}
u=bc
aB:be=k+16
bf=bd-4
if bf!=0{bc=u
k=be
bd=bf
goto az
}
if a9==0{v=u
goto f
}
bg=u
bh=be
goto ac
aA:u=1
goto aB
ae:Z=1
goto af
aj:bm=bl+1
if bm!=o{bl=bm
ab=ab+4
goto ai
}
x=o
y=f
z=aa
goto d
E:cM= *_i32(a,uint32(b))
q=cM
goto F
G:e=q
goto H
I:A=0
bt=bs
aC:B=A+p
C=bq+A
cN= *_i32(a,uint32(C))
*_i32(a,uint32(B))=cN
ae=4
cO= *_i32(a,uint32(C+ae))
*_i32(a,uint32(B+ae))=cO
bu=8
cP= *_i32(a,uint32(C+bu))
*_i32(a,uint32(B+bu))=cP
bv=12
cQ= *_i32(a,uint32(C+bv))
*_i32(a,uint32(B+bv))=cQ
af=bt+ae
if e&-4!=af{A=A+16
bt=af
goto aC
}
if br==0{goto k
}
bw=af
goto J
e:if e==0{goto j
}
goto O
N:bI= *_i32(a,uint32(E+4))
aj=bG-bI
cT= *_i32(a,uint32(E+8))
cU= *_i32(a,uint32(E))
ak=cT-cU
F=bH-bI
G=0
b5=base.I64_extend_i32_s(F)
cV=base.B2i32(F<G)
if F<G{goto aD
}
L=b5
aE:if L==0{goto aF
}
b6=base.I64_extend_i32_s(ak)
if ak<0{goto aG
}
b7=b6
aH:b8=base.I64_extend_i32_s(aj)
if aj<0{goto aI
}
b9=b8
aJ:dd=base.I64_div_u_s(b7*b9+int64(uint64(L)>>1),L)
al=base.I32_wrap_i64(dd)
aK:am=0
bJ=aj>>31|1
if ak<am{goto aL
}
an=bJ
aM:if F<G{goto aN
}
bK=an
aO:if bK<0{goto aP
}
bL=al
aQ:cW= *_i32(a,uint32(r)+4)
cX= *_i32(a,uint32(cW+D))
*_i32(a,uint32(bF))=bL+cX
goto m
aD:L=0-b5
goto aE
aF:al=2147483647
goto aK
aG:b7=0-b6
goto aH
aI:b9=0-b8
goto aJ
aL:an=am-bJ
goto aM
aN:bK=am-an
goto aO
aP:bL=G-al
goto aQ
Q:bP= *_i32(a,uint32(l-4))
c0= *_i32(a,uint32(l-8))
ca=base.I64_extend_i32_s(bP-c0)*base.I64_extend_i32_s(I)
ap=bP+base.I32_wrap_i64(int64(uint64(ca+ca>>63+32768)>>16))
goto n
S:bU=bT-1
if bU!=0{aq=aq+4
bT=bU
goto R
}
goto o
q: *_i32(a,uint32(d)+12)=bW
goto p
T:c9= *_i32(a,uint32(l0)+104)
da=Fn30925(m,l0,c9)
a=m.M
db=m.ExcPending
if db!=0{goto b
}
bW=da
goto q
U:Fn30730(m,O,bV)
a=m.M
c5=m.ExcPending
if c5!=0{goto b
}
*_i32(a,uint32(l0)+756)=0
c6= *_i32(a,uint32(l0)+104)
c7=Fn30871(m,l0,c6)
a=m.M
c8=m.ExcPending
if c8!=0{goto b
}
bW=c7
goto q
V:b0=bZ
n=bY
aR:N= -562945658585088
*_i64(a,uint32(n))=N
*_i64(a,uint32(n+24))=N
*_i64(a,uint32(n+16))=N
b1=8
*_i64(a,uint32(n+b1))=N
ar=b0+b1
if J&-8!=ar{b0=ar
n=n+32
goto aR
}
if bX==0{goto a
}
b2=ar
goto W
}
func Fn31363(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bQ,x,ap,c,O,aq,ar,bR,n,as,bS,P,at,bT,au,av int32
var Q,bU,aw,bV,ax,ay,bW,g,bX,l,bY,bZ,b0,az,aA,aB int32
var R,S,b1,T,U,V,d,b2,y,i,b3,b4,b5,z,aC,aD int32
var aE,aF,aG,aH,s,A,aI,b6,aJ,aK,b7,aL,aM,aN,h,t int32
var b8,W,X,Y,j,aO,B,b9,aP,aQ,ca,cb,C,aR,aS,aT int32
var aU,aV,aW,aX,p,aY,D,cc,aZ,cd,ce,a0,cf,E,cg,Z int32
var ch,a1,F,aa,ci,ab,a2,G,b,a3,cj,ck,a4,a5,q,u int32
var ac,H,cl,cm,cn,a6,a7,ad,a8,a9,ae,ba,bb,co,cp,bc int32
var bd,af,ag,be,bf,v,k,bg,bh,cq,bi,cr,f,cs,bj,bk int32
var ct,cu,bl,ah,I,bm,bn,J,ai,aj,bo,bp,e,ak,bq,br int32
var bs,o,bt,bu,cv,bv,al,bw,bx,by,bz,bA,am,bB,an,cw int32
var cx,bC,bD,bE,cy,cz,bF,bG,cA,w,cB,cC,ao,bH,bI,bJ int32
var cD,cE,bK,r int32
var bL,K,cF,bM,bN,bO,L,cG,N,bP int64
bQ=m.G0
x=bQ-16
m.G0=x
ap=l0+l1*1348
c=ap+52
O= *_i32(a,uint32(ap)+60)
if O!=0{goto m
}
ay=Fn31374(m,l0,l1)
a=m.M
bW=m.ExcPending
if bW!=0{goto f
}
if ay!=0{r=ay
goto c
}
i:g= *_i32(a,uint32(c)+8)
if g!=0{goto n
}
l=0
o:bY= *_i32(a,uint32(l0)+2756)
bZ= *_i32(a,uint32(bY)+44)
b0=base.I32_div_s(bZ,int32(256))
az= *_i32(a,uint32(c)+24)
if l1!=0{goto p
}
aA=4
q:aB=l0+aA
R= *_i32(a,uint32(aB))
S=0
bL=base.I64_extend_i32_s(R)
b1=base.B2i32(R<S)
if R<S{goto r
}
K=bL
s:if K==0{goto t
}
cF=base.I64_div_u_s(base.I64_extend_i32_s(int32(192))<<16+int64(uint64(K)>>1),K)
T=base.I32_wrap_i64(cF)
u:if 0^b1!=0{goto v
}
U=T
w:if uint32(g)<uint32(l){goto x
}
y:cf= *_i32(a,uint32(l0)+2756)
E= *_i32(a,uint32(c)+8)
if E!=0{goto z
}
Z=0
A:ch= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+12)=0
a1= *_i32(a,uint32(cf+l1*452)+252)
F= *_i32(a,uint32(aB))
bM=base.I64_extend_i32_s(F)
bN=base.I64_extend_i32_s(a1)*bM
if 17<=base.I32_wrap_i64(int64(uint64(bN+bN>>63+32768)>>16)){goto B
}
G=a1
C:if uint32(E)<uint32(Z){goto D
}
E:ah=0
I= *_i32(a,uint32(c)+20)
if I==ah{r=ah
goto c
}
bm= *_i32(a,uint32(c)+12)
if bm==0{r=ah
goto c
}
bn=I+bm*44
J=I
F:ai= *_i32(a,uint32(J)+36)
if ai!=0{goto G
}
H:bp=J+44
if uint32(bp)<uint32(bn){J=bp
goto F
}
e=I
I:ak= *_i32(a,uint32(e)+36)
if ak!=0{goto J
}
bJ=0
K: *_u8(a,uint32(e)+12)=uint8(bJ)
cD= *_i32(a,uint32(e)+28)
if cD==0{goto j
}
cE= *_i32(a,uint32(e)+24)
if cE==0{goto j
}
*_i32(a,uint32(e)+28)=0
j:bK=e+44
if uint32(bK)<uint32(bn){e=bK
goto I
}
r=0
c:m.G0=x+16
return r
m:aq= *_i32(a,uint32(c))
ar=Fn31374(m,l0,l1)
a=m.M
bR=m.ExcPending
if bR!=0{goto f
}
if ar!=0{r=ar
goto c
}
if aq==0{goto i
}
n=O
L:as=int32(*_u8(a,uint32(n)))
bS=as&254
*_u8(a,uint32(n))=uint8(bS)
P= *_i32(a,uint32(n)+36)
at= *_i32(a,uint32(n)+40)
if P==at{goto k
}
bT=int32(*_u16(a,uint32(P)))
au=P
av=bT&3
M:Q= *_i32(a,uint32(au)+32)
bU=int32(*_u16(a,uint32(Q)))
aw=bU&3
if(av|aw)&65535==0{goto k
}
if Q!=at{au=Q
av=aw
goto M
}
bV=as|1
*_u8(a,uint32(n))=uint8(bV)
k:ax=n+44
if uint32(ax)<uint32(O+aq*44){n=ax
goto L
}
goto i
f:return 0
n:bX= *_i32(a,uint32(c))
l=g+bX*44
goto o
p:aA=12
goto q
r:K=0-bL
goto s
t:T=2147483647
goto u
v:U=S-T
goto w
x:V=0
d=g
N:b2=int32(*_i8(a,uint32(d)+1))
if b2==az{goto O
}
P:aM=44
aN=d+aM
if uint32(aN)<uint32(l){V=V+aM
d=aN
goto N
}
h=g
Q:t= *_i32(a,uint32(h)+20)
if t==0{goto d
}
b8= *_i32(a,uint32(t)+20)
if b8!=h{goto d
}
W=int32(*_i16(a,uint32(t)+2))
X=int32(*_i16(a,uint32(h)+2))
if W<=X{goto d
}
Y= *_i32(a,uint32(h)+28)
if U<=Y{goto d
}
j=g
R:if j==h{goto a
}
aO=int32(*_i16(a,uint32(j)+2))
if X<aO{goto a
}
B= *_i32(a,uint32(j)+20)
if B==0{goto a
}
b9= *_i32(a,uint32(B)+20)
if b9!=j{goto a
}
aP=int32(*_i16(a,uint32(B)+2))
if aP<W{goto a
}
if base.B2i32(X==aO)&base.B2i32(aP==W)!=0{goto a
}
aQ= *_i32(a,uint32(j)+28)
if aQ<=Y{goto a
}
if Y<<2<=aQ{goto a
}
ca= *_i32(a,uint32(h)+32)
cb= *_i32(a,uint32(j)+32)
if ca<cb*3{goto S
}
C=g
T:aR=C+20
aS= *_i32(a,uint32(aR))
if j!=aS{goto U
}
aT=t
V: *_i32(a,uint32(C+24))=aT
*_i32(a,uint32(aR))=0
W:aU=C+44
if uint32(aU)<uint32(l){C=aU
goto T
}
a:aV=j+44
if uint32(aV)<uint32(l){j=aV
goto R
}
d:aX=h+44
if uint32(aX)<uint32(l){h=aX
goto Q
}
p=g
X:aY=p+20
D= *_i32(a,uint32(aY))
if D==0{goto g
}
cc= *_i32(a,uint32(D)+20)
if p==cc{goto g
}
*_i32(a,uint32(aY))=0
aZ= *_i32(a,uint32(D)+28)
if U<=aZ{goto Y
}
Z:ce= *_i32(a,uint32(D)+20)
*_i32(a,uint32(p+24))=ce
g:a0=p+44
if uint32(a0)<uint32(l){p=a0
goto X
}
goto y
O:y=0
aa:if y==V{goto b
}
i=y+g
b3=int32(*_i8(a,uint32(i+1)))
if az!=0-b3{goto b
}
b4=int32(*_i16(a,uint32(i+2)))
b5=int32(*_i16(a,uint32(d)+2))
z=b4-b5
if z<0{goto b
}
aC=int32(*_i16(a,uint32(d)+8))
aD=int32(*_i16(a,uint32(i+8)))
if aC<aD{goto ab
}
aE=aD
ac:aF=int32(*_i16(a,uint32(d)+6))
aG=int32(*_i16(a,uint32(i+6)))
if aG<aF{goto ad
}
aH=aG
ae:s=aE-aH
if s<b0{goto b
}
A=z<<3
aI= *_i32(a,uint32(d)+28)
if aI*9<=A{goto l
}
if aI*7<=A{goto af
}
ag: *_i32(a,uint32(d)+32)=s
*_i32(a,uint32(d)+28)=z
*_i32(a,uint32(d)+20)=i
l:aJ=i+28
aK= *_i32(a,uint32(aJ))
if aK*9<=A{goto b
}
if aK*7<=A{goto ah
}
ai: *_i32(a,uint32(aJ))=z
*_i32(a,uint32(i+32))=s
*_i32(a,uint32(i+20))=d
b:aL=y+44
if uint32(g+aL)<uint32(l){y=aL
goto aa
}
goto P
ab:aE=aC
goto ac
ad:aH=aF
goto ae
af:b6= *_i32(a,uint32(d)+32)
if s<=b6{goto l
}
goto ag
ah:b7= *_i32(a,uint32(i+32))
if s<=b7{goto b
}
goto ai
S:aW=0
*_i32(a,uint32(t)+20)=aW
*_i32(a,uint32(h)+20)=aW
goto d
U:if aS!=B{goto W
}
aT=h
goto V
Y:cd= *_i32(a,uint32(p+28))
if aZ<<2<=cd{goto g
}
goto Z
z:cg= *_i32(a,uint32(c))
Z=E+cg*44
goto A
B:aa=0
bO=base.I64_extend_i32_s(F)
ci=base.B2i32(F<aa)
if F<aa{goto aj
}
L=bO
ak:if L==0{goto al
}
cG=base.I64_div_u_s(base.I64_extend_i32_s(int32(16))<<16+int64(uint64(L)>>1),L)
ab=base.I32_wrap_i64(cG)
am:if 0^ci!=0{goto an
}
a2=ab
ao:G=a2
goto C
aj:L=0-bO
goto ak
al:ab=2147483647
goto am
an:a2=aa-ab
goto ao
D:b=E
ap:a3= *_i32(a,uint32(c)+12)
if a3==0{goto aq
}
ck= *_i32(a,uint32(c)+20)
a4=0
a5=int32(*_u8(a,uint32(b)+1))
q=65535
u=a4
ac=a4
ar:H=ck+ac*44
cl=int32(*_u8(a,uint32(H)+13))
if cl!=a5{v=q
k=u
goto e
}
cm=int32(*_i16(a,uint32(b)+2))
cn=int32(*_i16(a,uint32(H)))
a6=cm-cn
a7=a6>>31
ad=a6^a7-a7
if G<=ad{v=q
k=u
goto e
}
if q<=ad{v=q
k=u
goto e
}
a8= *_i32(a,uint32(b)+20)
if a8!=0{goto as
}
at:v=ad
k=H
e:bg=ac+1
if bg!=a3{q=v
u=k
ac=bg
goto ar
}
if k!=0{goto au
}
bh=a5
av:cq=int32(*_i16(a,uint32(b)+2))
bi=Fn31392(m,c,cq,base.I32_extend8_s(bh),0,ch,x+12)
a=m.M
cr=m.ExcPending
if cr!=0{goto f
}
if bi!=0{r=bi
goto c
}
f= *_i32(a,uint32(x)+12)
N=0
*_i64(a,uint32(f)+16)=N
*_i64(a,uint32(f)+24)=N
*_i32(a,uint32(f)+32)=0
*_i64(a,uint32(f)+8)=N
*_i64(a,uint32(f))=N
*_i32(a,uint32(f)+40)=b
*_i32(a,uint32(f)+36)=b
cs=int32(*_u8(a,uint32(b)+1))
*_u8(a,uint32(f)+13)=uint8(cs)
bj=int32(*_u16(a,uint32(b)+2))
*_u16(a,uint32(f))=uint16(bj)
bP=base.I64_extend16_s(base.I64_extend_i32_u(bj))*bM
bk=base.I32_wrap_i64(int64(uint64(bP+bP>>63+32768)>>16))
*_i32(a,uint32(f)+4)=bk
*_i32(a,uint32(f)+8)=bk
*_i32(a,uint32(b)+16)=b
aw:bl=b+44
if uint32(bl)<uint32(Z){b=bl
goto ap
}
goto E
au:ct= *_i32(a,uint32(k)+36)
*_i32(a,uint32(b)+16)=ct
cu= *_i32(a,uint32(k)+40)
*_i32(a,uint32(k)+40)=b
*_i32(a,uint32(cu)+16)=b
goto aw
aq:cj=int32(*_u8(a,uint32(b)+1))
bh=cj
goto av
as:a9= *_i32(a,uint32(H)+36)
ae=a9
ba=0
ax:bb= *_i32(a,uint32(ae)+20)
if bb!=0{goto ay
}
ag=ba
az:be= *_i32(a,uint32(ae)+16)
if be!=a9{ae=be
ba=ag
goto ax
}
bf=ag
aA:if G<=bf{v=q
k=u
goto e
}
goto at
ay:co=int32(*_i16(a,uint32(a8)+2))
cp=int32(*_i16(a,uint32(bb)+2))
bc=co-cp
bd=bc>>31
af=bc^bd-bd
if G<=af{bf=af
goto aA
}
ag=af
goto az
G:aj=ai
aB: *_i32(a,uint32(aj)+12)=J
bo= *_i32(a,uint32(aj)+16)
if bo!=ai{aj=bo
goto aB
}
goto H
J:bq=e+28
br=e+24
bs=0
o=ak
bt=bs
bu=bs
aC:cv=int32(*_u8(a,uint32(o)))
bv=cv&1
al= *_i32(a,uint32(o)+24)
if al!=0{goto aD
}
by= *_i32(a,uint32(o)+20)
if by==0{goto h
}
bz=by
aE:bA=0
am=bz
bB=br
aF:an= *_i32(a,uint32(bB))
if an!=0{goto aG
}
aH:cA= *_i32(a,uint32(am)+12)
w=cA
aI:if bA!=0{goto aJ
}
*_i32(a,uint32(br))=w
h:ao=bv+bu
bH=bt+base.B2i32(bv==0)
bI= *_i32(a,uint32(o)+16)
if bI!=ak{o=bI
bt=bH
bu=ao
goto aC
}
bJ=base.B2i32(ao!=0)&base.B2i32(uint32(bH)<=uint32(ao))
goto K
aD:bw= *_i32(a,uint32(o)+20)
bx= *_i32(a,uint32(al)+12)
if base.B2i32(bw==0)&base.B2i32(bx==e)!=0{goto h
}
if bx==e{bz=bw
goto aE
}
bA=1
am=al
bB=bq
goto aF
aG:cw=int32(*_i16(a,uint32(o)+2))
cx=int32(*_i16(a,uint32(am)+2))
bC=cw-cx
bD=31
bE=bC>>(uint(bD)%32)
cy=int32(*_i16(a,uint32(e)))
cz=int32(*_i16(a,uint32(an)))
bF=cy-cz
bG=bF>>(uint(bD)%32)
if bF^bG-bG<=bC^bE-bE{w=an
goto aI
}
goto aH
aJ: *_i32(a,uint32(bq))=w
cB=int32(*_u8(a,uint32(w)+12))
cC=cB|2
*_u8(a,uint32(w)+12)=uint8(cC)
goto h
}
func Fn31707(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32)int32{a:=m.M
var x,bb,bc,bd,an,be,bf,bg,bh,ao,ap,aq,bi,y,ar,e int32
var as,at,c,z,au,A,av,aw,bj,B,bk,bl,bm,bn,bo,C int32
var bp,bq,br,bs,ax,ay,az,bt,D,aA,i,aB,aC,E,F,G int32
var H,I,j,J,aD,r,aE,aF,bu,K,bv,bw,bx,by,bz,L int32
var bA,bB,bC,bD,aG,aH,aI,bE,N,aJ,s,aK,aL,aM,O,aN int32
var f,P,aO,Q,aP,aQ,bF,R,bG,bH,bI,bJ,bK,S,bL,bM int32
var bN,bO,aR,aS,aT,bP,T,aU,k,U,V,W,X,Y,g,t int32
var bQ,u,aV,aW,bR,Z,bS,bT,bU,bV,bW,aa,bX,bY,bZ,b0 int32
var aX,aY,aZ,b1,ab,a0,v,a1,a2,a3,ac,h,a4,a5,b2,ad int32
var b3,b4,d,b5,b6,b7,a6,b8,a7,w,l,b9 int32
var a8,ca,b,ae,af,cb,n,ag,ah,cc,o,ai,aj,cd,p,ak float64
var al,ce,q,a9,ba,am float64
x=0
a8=float64(0)
bb=m.G0
bc=m.G4
if bb-bc<65536{goto v
}
bd=m.G0
m.G0=bd-32
an= *_i32(a,uint32(l3))
if 0<an{w=x
goto d
}
if 24<=uint32(l2){goto w
}
be=int32(*_u8(a,uint32(l0)+140))
if be&1==0{goto x
}
ar=an
y:ca= *_f64(a,uint32(l0)+128)
e=ar
b=ca
n:if base.F64_gt(l1,b)!=0{goto z
}
O=0
if base.F64_lt(l1,b)==O{ac=e
h=O
goto e
}
aN= -1
if 0<e{V=e
W=O
X=aN
goto o
}
P=aN
Q=x
f=P
aO=Q
A:if base.F64_gt(b,float64(1.838821689216e+17))!=0{goto B
}
if base.F64_lt(b,float64(-1.84303902528e+17))!=0{goto C
}
if 9218868437227405312<uint64(base.I64_reinterpret_f64(b)&9223372036854775807){goto D
}
bF=int32(*_u8(a,uint32(l0)+140))
R=bF
ai=b
p: *_f64(a,uint32(l0)+128)=ai
bG=R&240|9
*_u8(a,uint32(l0)+140)=uint8(bG)
base.MemoryFill(m,l0+4,int32(0),int32(120))
bH=2
*_u8(a,uint32(l0)+124)=uint8(bH)
f:bI= *_i32(a,uint32(l0))
bJ= *_i32(a,uint32(bI)+28)
m.T0[bJ].(func(*base.Module,int32,int32,int32,int32))(m,l0,l2,f,l3)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
aj=float64(0)
S= *_i32(a,uint32(l3))
if 0<S{k=S
p=aj
goto g
}
bL=int32(*_u8(a,uint32(l0)+140))
if bL&1==0{goto E
}
aU=S
F:cd= *_f64(a,uint32(l0)+128)
k=aU
p=cd
g:if base.F64_eq(l1,p)!=0{goto G
}
if base.F64_gt(l1,p)!=0{goto H
}
U=f<<1
if U==0{goto I
}
if k<=0{P=U
Q=f
f=P
aO=Q
goto A
}
V=k
W=f
X=U
o:Y=V
g=W
t=X
J:if g-t<2{ac=Y
h=g
goto e
}
if 0<Y{d=g
goto b
}
bQ=base.I32_div_s(t-g,int32(2))
u=bQ+g
if base.F64_gt(b,float64(1.838821689216e+17))!=0{goto K
}
if base.F64_lt(b,float64(-1.84303902528e+17))!=0{goto L
}
if 9218868437227405312<uint64(base.I64_reinterpret_f64(b)&9223372036854775807){goto M
}
bR=int32(*_u8(a,uint32(l0)+140))
Z=bR
ak=b
q: *_f64(a,uint32(l0)+128)=ak
bS=Z&240|9
*_u8(a,uint32(l0)+140)=uint8(bS)
base.MemoryFill(m,l0+4,int32(0),int32(120))
bT=2
*_u8(a,uint32(l0)+124)=uint8(bT)
h:bU= *_i32(a,uint32(l0))
bV= *_i32(a,uint32(bU)+28)
m.T0[bV].(func(*base.Module,int32,int32,int32,int32))(m,l0,l2,u,l3)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
al=float64(0)
aa= *_i32(a,uint32(l3))
if 0<aa{v=aa
q=al
goto i
}
bX=int32(*_u8(a,uint32(l0)+140))
if bX&1==0{goto N
}
a0=aa
O:ce= *_f64(a,uint32(l0)+128)
v=a0
q=ce
i:a1=base.F64_gt(l1,q)
if a1!=0{goto P
}
a2=u
Q:if a1!=0{goto R
}
a3=t
S:if base.F64_ne(l1,q)!=0{Y=v
g=a2
t=a3
goto J
}
w=u
d:l=w
c:b9=m.G0
m.G0=b9+32
return l
v:base.Wasm_trap_unreachable()
for{}
I: *_i32(a,uint32(l3))=1
l=0
goto c
w: *_i32(a,uint32(l3))=1
l=0
goto c
x:bf= *_i32(a,uint32(l0))
bg= *_i32(a,uint32(bf)+124)
m.T0[bg].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
ao= *_i32(a,uint32(l3))
if 0<ao{e=ao
b=a8
goto n
}
ap=int32(*_u8(a,uint32(l0)+140))
if ap&20==4{goto T
}
aq= -12
U:bi=aq&ap|1
*_u8(a,uint32(l0)+140)=uint8(bi)
y= *_i32(a,uint32(l3))
if 0<y{e=y
b=a8
goto n
}
ar=y
goto y
a:return 0
T:aq= -10
goto U
b:b5= *_i32(a,uint32(l0))
b6= *_i32(a,uint32(b5)+28)
m.T0[b6].(func(*base.Module,int32,int32,int32,int32))(m,l0,l2,d,l3)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
a6=0
b8= *_i32(a,uint32(l3))
if b8<=a6{goto V
}
a7=a6
W:w=a7
goto d
e:if 0<ac{d=h
goto b
}
a9=float64(1.838821689216e+17)
if base.F64_gt(b,a9)!=0{goto X
}
ba=float64(-1.84303902528e+17)
if base.F64_lt(b,ba)!=0{goto Y
}
if 9218868437227405312<uint64(base.I64_reinterpret_f64(b)&9223372036854775807){goto Z
}
b2=int32(*_u8(a,uint32(l0)+140))
am=b
ad=b2
r: *_f64(a,uint32(l0)+128)=am
b3=ad&240|9
*_u8(a,uint32(l0)+140)=uint8(b3)
base.MemoryFill(m,l0+4,int32(0),int32(120))
b4=2
*_u8(a,uint32(l0)+124)=uint8(b4)
d=h
goto b
z:as=1
at=0
if at<e{F=e
G=at
H=as
goto s
}
z=as
A=x
c=z
au=A
aa:if base.F64_gt(b,float64(1.838821689216e+17))!=0{goto ab
}
if base.F64_lt(b,float64(-1.84303902528e+17))!=0{goto ac
}
if 9218868437227405312<uint64(base.I64_reinterpret_f64(b)&9223372036854775807){goto ad
}
bj=int32(*_u8(a,uint32(l0)+140))
B=bj
ae=b
t: *_f64(a,uint32(l0)+128)=ae
bk=B&240|9
*_u8(a,uint32(l0)+140)=uint8(bk)
base.MemoryFill(m,l0+4,int32(0),int32(120))
bl=2
*_u8(a,uint32(l0)+124)=uint8(bl)
j:bm= *_i32(a,uint32(l0))
bn= *_i32(a,uint32(bm)+28)
m.T0[bn].(func(*base.Module,int32,int32,int32,int32))(m,l0,l2,c,l3)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
af=float64(0)
C= *_i32(a,uint32(l3))
if 0<C{i=C
n=af
goto k
}
bp=int32(*_u8(a,uint32(l0)+140))
if bp&1==0{goto ae
}
aA=C
af:cb= *_f64(a,uint32(l0)+128)
i=aA
n=cb
k:if base.F64_eq(l1,n)!=0{goto ag
}
if base.F64_lt(l1,n)!=0{goto ah
}
if c==2147483647{goto ai
}
aB=2147483647
aC=c<<1
if uint32(aB)<=uint32(aC){goto aj
}
E=aC
ak:if i<=0{z=E
A=c
c=z
au=A
goto aa
}
F=i
G=c
H=E
s:I=F
j=G
J=H
al:aD=J-j
if aD<2{ac=I
h=j
goto e
}
if 0<I{d=j
goto b
}
r=int32(uint32(aD)>>1)+j
if base.F64_gt(b,float64(1.838821689216e+17))!=0{goto am
}
if base.F64_lt(b,float64(-1.84303902528e+17))!=0{goto an
}
if 9218868437227405312<uint64(base.I64_reinterpret_f64(b)&9223372036854775807){goto ao
}
bu=int32(*_u8(a,uint32(l0)+140))
K=bu
ag=b
u: *_f64(a,uint32(l0)+128)=ag
bv=K&240|9
*_u8(a,uint32(l0)+140)=uint8(bv)
base.MemoryFill(m,l0+4,int32(0),int32(120))
bw=2
*_u8(a,uint32(l0)+124)=uint8(bw)
l:bx= *_i32(a,uint32(l0))
by= *_i32(a,uint32(bx)+28)
m.T0[by].(func(*base.Module,int32,int32,int32,int32))(m,l0,l2,r,l3)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
ah=float64(0)
L= *_i32(a,uint32(l3))
if 0<L{s=L
o=ah
goto m
}
bA=int32(*_u8(a,uint32(l0)+140))
if bA&1==0{goto ap
}
aJ=L
aq:cc= *_f64(a,uint32(l0)+128)
s=aJ
o=cc
m:aK=base.F64_lt(l1,o)
if aK!=0{goto ar
}
aL=r
as:if aK!=0{goto at
}
aM=J
au:if base.F64_ne(l1,o)!=0{I=s
j=aL
J=aM
goto al
}
w=r
goto d
ad: *_i32(a,uint32(l3))=1
goto j
ab:av=int32(*_u8(a,uint32(l0)+140))
if av&16!=0{B=av
ae=float64(1.838821689216e+17)
goto t
}
*_i32(a,uint32(l3))=1
goto j
ac:aw=int32(*_u8(a,uint32(l0)+140))
if aw&16!=0{B=aw
ae=float64(-1.84303902528e+17)
goto t
}
*_i32(a,uint32(l3))=1
goto j
ae:bq= *_i32(a,uint32(l0))
br= *_i32(a,uint32(bq)+124)
m.T0[br].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
ax= *_i32(a,uint32(l3))
if 0<ax{i=ax
n=af
goto k
}
ay=int32(*_u8(a,uint32(l0)+140))
if ay&20==4{goto av
}
az= -12
aw:bt=az&ay|1
*_u8(a,uint32(l0)+140)=uint8(bt)
D= *_i32(a,uint32(l3))
if 0<D{i=D
n=af
goto k
}
aA=D
goto af
av:az= -10
goto aw
ag:l=c
goto c
ah:F=i
G=au
H=c
goto s
ai: *_i32(a,uint32(l3))=1
l=0
goto c
aj:E=aB
goto ak
ao: *_i32(a,uint32(l3))=1
goto l
am:aE=int32(*_u8(a,uint32(l0)+140))
if aE&16!=0{K=aE
ag=float64(1.838821689216e+17)
goto u
}
*_i32(a,uint32(l3))=1
goto l
an:aF=int32(*_u8(a,uint32(l0)+140))
if aF&16!=0{K=aF
ag=float64(-1.84303902528e+17)
goto u
}
*_i32(a,uint32(l3))=1
goto l
ap:bB= *_i32(a,uint32(l0))
bC= *_i32(a,uint32(bB)+124)
m.T0[bC].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
aG= *_i32(a,uint32(l3))
if 0<aG{s=aG
o=ah
goto m
}
aH=int32(*_u8(a,uint32(l0)+140))
if aH&20==4{goto ax
}
aI= -12
ay:bE=aI&aH|1
*_u8(a,uint32(l0)+140)=uint8(bE)
N= *_i32(a,uint32(l3))
if 0<N{s=N
o=ah
goto m
}
aJ=N
goto aq
ax:aI= -10
goto ay
ar:aL=j
goto as
at:aM=r
goto au
D: *_i32(a,uint32(l3))=1
goto f
B:aP=int32(*_u8(a,uint32(l0)+140))
if aP&16!=0{R=aP
ai=float64(1.838821689216e+17)
goto p
}
*_i32(a,uint32(l3))=1
goto f
C:aQ=int32(*_u8(a,uint32(l0)+140))
if aQ&16!=0{R=aQ
ai=float64(-1.84303902528e+17)
goto p
}
*_i32(a,uint32(l3))=1
goto f
E:bM= *_i32(a,uint32(l0))
bN= *_i32(a,uint32(bM)+124)
m.T0[bN].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
aR= *_i32(a,uint32(l3))
if 0<aR{k=aR
p=aj
goto g
}
aS=int32(*_u8(a,uint32(l0)+140))
if aS&20==4{goto az
}
aT= -12
aA:bP=aT&aS|1
*_u8(a,uint32(l0)+140)=uint8(bP)
T= *_i32(a,uint32(l3))
if 0<T{k=T
p=aj
goto g
}
aU=T
goto F
az:aT= -10
goto aA
G:l=f
goto c
H:V=k
W=aO
X=f
goto o
M: *_i32(a,uint32(l3))=1
goto h
K:aV=int32(*_u8(a,uint32(l0)+140))
if aV&16!=0{Z=aV
ak=float64(1.838821689216e+17)
goto q
}
*_i32(a,uint32(l3))=1
goto h
L:aW=int32(*_u8(a,uint32(l0)+140))
if aW&16!=0{Z=aW
ak=float64(-1.84303902528e+17)
goto q
}
*_i32(a,uint32(l3))=1
goto h
N:bY= *_i32(a,uint32(l0))
bZ= *_i32(a,uint32(bY)+124)
m.T0[bZ].(func(*base.Module,int32,int32))(m,l0,l3)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
aX= *_i32(a,uint32(l3))
if 0<aX{v=aX
q=al
goto i
}
aY=int32(*_u8(a,uint32(l0)+140))
if aY&20==4{goto aB
}
aZ= -12
aC:b1=aZ&aY|1
*_u8(a,uint32(l0)+140)=uint8(b1)
ab= *_i32(a,uint32(l3))
if 0<ab{v=ab
q=al
goto i
}
a0=ab
goto O
aB:aZ= -10
goto aC
P:a2=g
goto Q
R:a3=u
goto S
Z: *_i32(a,uint32(l3))=1
d=h
goto b
X:a4=int32(*_u8(a,uint32(l0)+140))
if a4&16!=0{am=a9
ad=a4
goto r
}
*_i32(a,uint32(l3))=1
d=h
goto b
Y:a5=int32(*_u8(a,uint32(l0)+140))
if a5&16!=0{am=ba
ad=a5
goto r
}
*_i32(a,uint32(l3))=1
d=h
goto b
V:a7=d
goto W
}
func Fn35158(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var n,be,k,ao,o,ap,p,A,B,aq,h,C,ar,as,D,bf int32
var bg,bh,bi,at,E,au,q,r,bj,bk,bl,bm,bn,bo,bp,bq int32
var F,s,av,aw,ax,ay,az,br,t,aA,G,aB,aC,c,H,u int32
var i,f,aD,bs,bt,bu,bv,aE,aF,I,aG,v,w,x,aH,aI int32
var bw,bx,by,bz,bA,bB,bC,bD,aJ,J,j,K,y,bE,bF,bG int32
var aK,bH,L,aL,bI,z,aM,bJ,bK,bL,bM,bN,N,aN,O,P int32
var Q,R,aO,bO,bP,bQ,bR,aP,S,T,U,V,aQ,bS,bT,bU int32
var bV,aR,W,X,Y,Z,aS,aT,bW,bX,bY,aU,aa,ab,ac,ad int32
var aV,aW,bZ,b0,b1,aX,ae,d,aY,aZ,a0,a1,a2,b2,l,e int32
var af,a3,b3,a4,a5,ag,b4,b5,b6,a6,ah,ai,a7,aj,ak,a8 int32
var g,al,b7,b,b8,a9,ba,b9,ca,cb,cc,am,an,bb,bc,bd int32
n=0
be=int32(*_u8(a,uint32(l0)+201))
if be&1!=0{goto p
}
k=64
q:ao= *_i32(a,uint32(l0)+188)
o= *_i32(a,uint32(l0)+52)
ap=int32(*_u8(a,uint32(l0)+200))
if ap==0{goto r
}
ay=2
az=(ap-ay)&255
if uint32(az)<=7{goto s
}
t=ay
t:aA=0
G=n
aB=n
u:aC=int32(*_u16(a,uint32(o+aA<<1)))
if uint32(int32(uint32(k)>>1))<uint32(aC){goto v
}
aZ=G+1024
w:a0=aB+1
a1=a0&65535
if uint32(a1)<uint32(k){aA=a1
G=aZ
aB=a0
goto u
}
x:a2=0
b2=m.G0
l=b2-48
m.G0=l
e= *_i32(a,uint32(l0)+224)
if e==a2{goto g
}
af= *_i32(a,uint32(e)+44)
if l3!=2{goto y
}
ag=3
z:if af<=0{goto g
}
b4= *_i32(a,uint32(e)+60)
b5= *_i32(a,uint32(e)+52)
b6= *_i32(a,uint32(e)+40)
a6=e+b6
ah=0
ai=a2
A:a7=int32(*_u16(a,uint32(a6+ai<<1)))
if af<a7{goto B
}
bc=ah+1024
C:bd=ai+1
if bd!=af{ah=bc
ai=bd
goto A
}
g:m.G0=l+48
return
p:k=1088
goto q
r:if l2!=0{goto D
}
p=3840
E:A=n
B=n
F:aq=int32(*_u16(a,uint32(o+B<<1)))
if uint32(k)<uint32(aq){goto G
}
aw=A+1024
H:ax=B+1
if ax!=k{A=aw
B=ax
goto F
}
goto x
D:p=2048
goto E
G:h=A
C=0
I:ar=int32(*_u16(a,uint32(o+aq<<1+C<<1)))
if ar!=0{goto J
}
s=h+16
h:av=C+1
if av!=64{h=s
C=av
goto I
}
aw=s
goto H
J:as=1
D=ao+ar<<(uint(as)%32)
if h&as!=0{goto K
}
at=D
E=h
L:au=15
if h&au==au{s=E
goto h
}
q=E
r=at
M:bj=int32(*_u16(a,uint32(r)))
if uint32(p)<=uint32(bj){goto N
}
O:bn=int32(*_u16(a,uint32(r+2)))
if uint32(p)<=uint32(bn){goto P
}
Q:F=q+2
if F&15!=0{q=F
r=r+4
goto M
}
s=F
goto h
K:bf=int32(*_u16(a,uint32(D)))
if uint32(p)<=uint32(bf){goto R
}
S:at=D+2
E=h+1
goto L
R:bg= *_i32(a,uint32(l1))
bh= *_i32(a,uint32(l1)+4)
m.T0[bh].(func(*base.Module,int32,int32))(m,bg,h)
a=m.M
bi=m.ExcPending
if bi==0{goto S
}
b:return
N:bk= *_i32(a,uint32(l1))
bl= *_i32(a,uint32(l1)+4)
m.T0[bl].(func(*base.Module,int32,int32))(m,bk,q)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
goto O
P:bo= *_i32(a,uint32(l1))
bp= *_i32(a,uint32(l1)+4)
m.T0[bp].(func(*base.Module,int32,int32))(m,bo,q+1)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
goto Q
s:br=int32(*_u8(a,uint32(az)+uint32(_consts[149])))
t=br
goto t
v:c=G
H=0
T:u= *_i32(a,uint32(o+aC<<2+H<<2))
if u!=0{goto U
}
d=c+16
c:aY=H+1
if aY!=64{c=d
H=aY
goto T
}
aZ=d
goto w
U:i=int32(uint32(u)>>16)
f=ao+t<<4*(u&65535)
switch l3{case 0:goto V
case 1:goto W
case 2:goto X
case 3:goto Y
case 4:goto Z
case 5:goto aa
default:}
*_i32(a,uint32(l4))=5
return
aa:ab=f
ac=i
ad=c
ab:aV=1
if base.B2i32(ac&aV==0)&base.B2i32(l2!=aV)!=0{goto e
}
aW=int32(*_u16(a,uint32(ab)))
if 23645<uint32((aW+24159)&65535){goto e
}
if 93<uint32((aW+95)&254){goto e
}
bZ= *_i32(a,uint32(l1))
b0= *_i32(a,uint32(l1)+4)
m.T0[b0].(func(*base.Module,int32,int32))(m,bZ,ad)
a=m.M
b1=m.ExcPending
if b1!=0{goto b
}
e:aX=1
ae=ad+aX
if ae&15!=0{ab=ab+2
ac=int32(uint32(ac)>>(uint(aX)%32))
ad=ae
goto ab
}
d=ae
goto c
Z:X=f
Y=i
Z=c
ac:aS=1
if base.B2i32(Y&aS==0)&base.B2i32(l2!=aS)!=0{goto f
}
aT=int32(*_u16(a,uint32(X)))
if 23901<uint32((aT+24159)&65535){goto f
}
if 93<uint32((aT+95)&254){goto f
}
bW= *_i32(a,uint32(l1))
bX= *_i32(a,uint32(l1)+4)
m.T0[bX].(func(*base.Module,int32,int32))(m,bW,Z)
a=m.M
bY=m.ExcPending
if bY!=0{goto b
}
f:aU=1
aa=Z+aU
if aa&15!=0{X=X+2
Y=int32(uint32(Y)>>(uint(aU)%32))
Z=aa
goto ac
}
d=aa
goto c
Y:T=f
U=i
V=c
ad:aQ=1
if base.B2i32(U&aQ==0)&base.B2i32(l2!=aQ)!=0{goto i
}
bS=int32(*_u16(a,uint32(T)))
if 28348<uint32((bS+32448)&65535){goto i
}
bT= *_i32(a,uint32(l1))
bU= *_i32(a,uint32(l1)+4)
m.T0[bU].(func(*base.Module,int32,int32))(m,bT,V)
a=m.M
bV=m.ExcPending
if bV!=0{goto b
}
i:aR=1
W=V+aR
if W&15!=0{T=T+2
U=int32(uint32(U)>>(uint(aR)%32))
V=W
goto ad
}
d=W
goto c
X:P=f
Q=i
R=c
ae:aO=1
if base.B2i32(Q&aO==0)&base.B2i32(l2!=aO)!=0{goto j
}
bO=int32(*_u8(a,uint32(P)))
if 1<uint32((bO+127)&255){goto j
}
bP= *_i32(a,uint32(l1))
bQ= *_i32(a,uint32(l1)+4)
m.T0[bQ].(func(*base.Module,int32,int32))(m,bP,R)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
j:aP=1
S=R+aP
if S&15!=0{P=P+3
Q=int32(uint32(Q)>>(uint(aP)%32))
R=S
goto ae
}
d=S
goto c
V:j=f
K=i
y=c
af:if K&1!=0{goto ag
}
if l2!=1{N=j
goto k
}
aK=0
switch t-2-1{case 0:L=j
aL=aK
goto l
case 1:goto ah
default:z=j
aM=aK
}
ai:bJ=int32(*_u8(a,uint32(z)+1))
bK=int32(*_u8(a,uint32(z)))
if bJ|(bK|aM&255)!=0{goto aj
}
ak:N=z+2
k:aN=1
O=y+aN
if O&15!=0{j=N
K=int32(uint32(K)>>(uint(aN)%32))
y=O
goto af
}
d=O
goto c
W:if c&1!=0{goto al
}
aE=f
aF=i
I=c
am:aG=15
if c&aG==aG{d=I
goto c
}
v=aE
w=aF
x=I
an:aH=1
aI=base.B2i32(l2==aH)
if aI|w&aH==0{goto m
}
bw=int32(*_u16(a,uint32(v)))
if uint32(bw)<256{goto m
}
bx= *_i32(a,uint32(l1))
by= *_i32(a,uint32(l1)+4)
m.T0[by].(func(*base.Module,int32,int32))(m,bx,x)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
m:if aI|w&2==0{goto n
}
bA=int32(*_u16(a,uint32(v+2)))
if uint32(bA)<256{goto n
}
bB= *_i32(a,uint32(l1))
bC= *_i32(a,uint32(l1)+4)
m.T0[bC].(func(*base.Module,int32,int32))(m,bB,x+1)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
n:aJ=2
J=x+aJ
if J&15!=0{v=v+4
w=int32(uint32(w)>>(uint(aJ)%32))
x=J
goto an
}
d=J
goto c
al:aD=1
if base.B2i32(i&aD==0)&base.B2i32(l2!=aD)!=0{goto o
}
bs=int32(*_u16(a,uint32(f)))
if uint32(bs)<256{goto o
}
bt= *_i32(a,uint32(l1))
bu= *_i32(a,uint32(l1)+4)
m.T0[bu].(func(*base.Module,int32,int32))(m,bt,c)
a=m.M
bv=m.ExcPending
if bv!=0{goto b
}
o:aE=f+2
aF=int32(uint32(u)>>17)
I=c+1
goto am
ag:bE= *_i32(a,uint32(l1))
bF= *_i32(a,uint32(l1)+4)
m.T0[bF].(func(*base.Module,int32,int32))(m,bE,y)
a=m.M
bG=m.ExcPending
if bG!=0{goto b
}
N=j+t
goto k
l:bI=int32(*_u8(a,uint32(L)))
z=L+1
aM=bI|aL
goto ai
ah:bH=int32(*_u8(a,uint32(j)))
L=j+1
aL=bH
goto l
aj:bL= *_i32(a,uint32(l1))
bM= *_i32(a,uint32(l1)+4)
m.T0[bM].(func(*base.Module,int32,int32))(m,bL,y)
a=m.M
bN=m.ExcPending
if bN!=0{goto b
}
goto ak
y:a3=2
b3=int32(*_u8(a,uint32(l0)+200))
if b3==219{goto ao
}
a4=1
ap:if l3!=0{goto aq
}
a5=a4
ar:ag=a5
goto z
ao:a4=a3
goto ap
aq:a5=a3
goto ar
B:aj=ah
ak=0
as:a8=int32(*_u16(a,uint32(a6+a7<<1+ak<<1)))
if a8!=0{goto at
}
an=aj+16
au:bb=ak+1
if bb!=64{aj=an
ak=bb
goto as
}
bc=an
goto C
at:g=aj
al=e+b5+a8<<3
av:b7=int32(*_u16(a,uint32(al)))
b= *_i32(a,uint32(e+b4+b7<<2))
if b==0{goto a
}
if uint32(b)<=16777215{goto aw
}
if l2==0{goto ax
}
if b&536870912!=0{goto a
}
ay:if uint32(int32(uint32(b)>>24)&31)<uint32(ag){goto a
}
switch l3-2{case 0:goto az
case 1:goto aA
case 2:goto aB
case 3:goto aC
default:}
d:ca= *_i32(a,uint32(l1))
cb= *_i32(a,uint32(l1)+4)
m.T0[cb].(func(*base.Module,int32,int32))(m,ca,g)
a=m.M
cc=m.ExcPending
if cc!=0{goto b
}
a:am=g+1
if am&15!=0{g=am
al=al+2
goto av
}
an=am
goto au
aw:if uint32(g)<=65535{goto aD
}
b8=g&1023|56320
*_u16(a,uint32(l)+2)=uint16(b8)
a9=2
ba=int32(uint32(g)>>10)-10304
aE: *_u16(a,uint32(l))=uint16(ba)
Fn35057(m,e,l1,l2,ag,g,l,a9,b)
a=m.M
b9=m.ExcPending
if b9!=0{goto b
}
goto a
aD:a9=1
ba=g
goto aE
ax:if b&-1610612736== -2147483648{goto ay
}
goto a
aC:if b&520093696!=33554432{goto a
}
if 23645<uint32((b+24159)&65534){goto a
}
if 93<uint32((b+95)&254){goto a
}
goto d
aB:if b&520093696!=33554432{goto a
}
if 23901<uint32((b+24159)&65534){goto a
}
if uint32((b+95)&254)<94{goto d
}
goto a
aA:if b&520093696!=33554432{goto a
}
if uint32(b&16777215-33088)<28349{goto d
}
goto a
az:if b&520093696!=50331648{goto a
}
if uint32(b&16711680)<8585216{goto d
}
goto a
goto a
}
func Fn35180(m*base.Module,l0 int32,l1 int32){a:=m.M
var aW,G,bK,k,bL,c,l,aB,bM,bN,aC,aX,aq,ar,Z,r int32
var h,s,b,t,i,K,e,L,d,aa,f,N,as,aD,j,aE int32
var O,ab,q,at,bO,au,bP,aY,aZ,P,av,g,a0,p,n,bQ int32
var bR,a1,ac,aF,bS,a2,aG,a3,a4,a5,aH,aI,a6,bT,a7,a8 int32
var ad,aJ,aK,a9,ba,aL,bb,bU,bV,bc,bd,be,bf,bg,bh,bi int32
var Q,ae,bj,bk,bl,bm,bW,bX,bY,aw,bZ,bn,bo,b0,b1,bp int32
var bq,af,ax,H,b2,b3,b4,aM,b5,br,bs,ag,I,J,aN,o int32
var bt,bu,bv,aO,bw,bx,b6,b7,by,aP,aQ,aR,aS,aT,bz,u int32
var v,w,x,y,bA,bB,bC,bD,R,ay,bE,b8,b9,bF,bG,aU int32
var az,aA,ah,ai,aj,ak,S,al,am,an,ao,ap,bH,bI,aV,T int32
var U,V,W,X,Y,bJ,z,A,B,C,D,E,F int32
aW=0
G= *_i32(a,uint32(l0)+20)
bK= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l0)+12)
bL= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(c)+8)
aB=int32(*_u8(a,uint32(l)+68))
bM=int32(*_u8(a,uint32(l)+67))
bN=int32(*_u8(a,uint32(l)+66))
aC=int32(*_u8(a,uint32(l)+65))
aX=int32(*_u8(a,uint32(l)+64))
if aX!=0{goto v
}
if aC&255!=0{goto w
}
aq=aB
ar=2
g:r=ar
s=bL
t=bK
K=aC
L=aB
aa=bM
N=aX
aD=aq
aE=bN
Z=r
h=s
b=t
i=K
e=L
d=aa
f=N
as=aD
j=aE
e:switch Z{case 0:goto x
case 1:goto y
case 2:goto z
default:}
ag=0
if uint32(k)<=uint32(h){goto A
}
I=h
J=as
aN=i
B:if uint32(G)<=uint32(b){goto C
}
o=int32(*_u8(a,uint32(I)))
switch aN&255{case 0:goto D
case 1:goto E
case 2:goto F
default:aS=J
aT=aN
}
G:bz=I+1
if bz!=k{I=bz
J=aS
aN=aT
goto B
}
u=I+1
v=aT
w=aS
x=d
y=ag
b:ak=u
S=v
al=w
am=b
an=x
ao=y
ap=j
f:bH= *_i32(a,uint32(l1))
if 0<bH{goto H
}
j:if S&255!=0{aV=S
goto k
}
bI=0
*_u8(a,uint32(c)+36)=uint8(bI)
aV=bI
k: *_u8(a,uint32(l)+68)=uint8(al)
*_u8(a,uint32(l)+67)=uint8(an)
*_u8(a,uint32(l)+66)=uint8(ap)
*_u8(a,uint32(l)+65)=uint8(aV)
*_u8(a,uint32(l)+64)=uint8(ao)
*_i32(a,uint32(l0)+16)=am
*_i32(a,uint32(l0)+8)=ak
return
w:aq=aB
ar=3
goto g
I:aq=aW
ar=1
goto g
J:aq=aW
ar=0
goto g
v:if aC&255==0{goto J
}
goto I
a:r=0
s=z
t=A
K=B
L=C
aa=D
N=E
aE=F
Z=r
h=s
b=t
i=K
e=L
d=aa
f=N
j=aE
goto e
K:bJ=1
z=I+bJ
A=b
B=i
C=J
D=bt
E=bJ
F=j
goto a
c:r=1
s=T
t=U
K=V
L=W
aa=X
N=Y
Z=r
h=s
b=t
i=K
e=L
d=aa
f=N
goto e
d:ak=p
S=ah
al=e
am=b
an=ai
ao=f
ap=aj
goto f
z:if uint32(k)<=uint32(h+1){az=h
aA=b
goto h
}
if uint32(G)<=uint32(b){az=h
aA=b
goto h
}
R=h
ay=b
L:bE=int32(*_u8(a,uint32(R)))
if 236<uint32((bE+13)&255){az=R
aA=ay
goto h
}
b8=int32(*_u8(a,uint32(R+1)))
b9=b8|bE<<8
*_u16(a,uint32(ay))=uint16(b9)
bF=2
bG=R+bF
aU=ay+bF
if uint32(R+3)<uint32(k){goto M
}
N:az=bG
aA=aU
h:r=3
s=az
t=aA
K=0
aD=e
Z=r
h=s
b=t
i=K
as=aD
goto e
l:r=2
s=bA
t=bB
L=bC
N=bD
Z=r
h=s
b=t
e=L
f=N
goto e
O:bs=1
*_u8(a,uint32(c)+65)=uint8(bs)
*_u16(a,uint32(c)+116)=uint16(aY)
*_i32(a,uint32(l1))=15
ak=ab+bs
S=O
al=e
am=aZ
an=d
ao=f
ap=j
goto f
y:if uint32(k)<=uint32(h){u=h
v=i
w=e
x=d
y=f
goto b
}
g=h
P:if uint32(G)<=uint32(b){goto Q
}
switch i&255{case 0:goto R
case 1:goto S
case 2:goto T
case 3:goto U
case 4:goto V
case 5:goto W
case 6:goto X
default:}
br=g+1
if br!=k{g=br
goto P
}
u=g+1
v=i
w=e
x=d
y=f
goto b
x:O=0
if uint32(k)<=uint32(h){T=h
U=b
V=O
W=e
X=d
Y=f
goto c
}
if uint32(G)<=uint32(b){T=h
U=b
V=O
W=e
X=d
Y=f
goto c
}
ab=h
q=b
Y:at=int32(*_u8(a,uint32(ab)))
if uint32(at)<32{T=ab
U=q
V=O
W=e
X=d
Y=f
goto c
}
if 0<=base.I32_extend8_s(at){goto Z
}
bO= *_i32(a,uint32(l+base.I32_extend8_s(d)<<2))
au=bO+at&127
if uint32(au)<=65535{goto aa
}
bP=int32(uint32(au)>>10)-10304
*_u16(a,uint32(q))=uint16(bP)
aY=au&1023| -9216
aZ=q+2
if uint32(G)<=uint32(aZ){goto O
}
*_u16(a,uint32(q)+2)=uint16(aY)
P=q+4
m:av=ab+1
if uint32(k)<=uint32(av){T=av
U=P
V=O
W=e
X=d
Y=f
goto c
}
if uint32(P)<uint32(G){ab=av
q=P
goto Y
}
T=av
U=P
V=O
W=e
X=d
Y=f
goto c
Z: *_u16(a,uint32(q))=uint16(at)
P=q+2
goto m
aa: *_u16(a,uint32(q))=uint16(au)
P=q+2
goto m
Q: *_i32(a,uint32(l1))=15
u=h
v=i
w=e
x=d
y=f
goto b
ab:ah=6
ai=bp
aj=j
goto d
n:H=int32(*_u8(a,uint32(bq)))
if H==0{goto ac
}
if uint32(H)<=103{aM=H<<7
goto o
}
if uint32(H)<=167{aM=H<<7+44032
goto o
}
if uint32(H)<249{goto ad
}
b4= *_i32(a,uint32(H<<2)+uint32(_consts[150]))
aM=b4
o: *_i32(a,uint32(l+base.I32_extend8_s(af)<<2))=aM
z=ax
A=b
B=i
C=e
D=af
E=f
F=j
goto a
ae:b1=1
*_u8(a,uint32(c)+36)=uint8(b1)
*_u8(a,uint32(c)+37)=uint8(n)
bp=n-24
if p==k{goto ab
}
bq=p
af=bp
ax=g+2
goto n
af:ah=3
ai=d
aj=bh
goto d
p:bj=int32(*_i8(a,uint32(bi)))
bk=bj&255
bl=base.I32_extend8_s(Q)
if 0<=bj{goto ag
}
bY= *_i32(a,uint32(l+bl<<2))
aw=bY+bk&127
if uint32(aw)<=65535{goto ah
}
bZ=int32(uint32(aw)>>10)-10304
*_u16(a,uint32(b))=uint16(bZ)
bn=aw&1023| -9216
bo=b+2
if uint32(bo)<uint32(G){goto ai
}
b0=1
*_u8(a,uint32(c)+65)=uint8(b0)
*_u16(a,uint32(c)+116)=uint16(bn)
*_i32(a,uint32(l1))=15
ak=ae
S=3
al=e
am=bo
an=d
ao=f
ap=Q
goto f
aj:bg=1
*_u8(a,uint32(c)+36)=uint8(bg)
*_u8(a,uint32(c)+37)=uint8(n)
bh=n-bg
if p==k{goto af
}
bi=p
Q=bh
ae=g+2
goto p
q:ak=bc
S=bd
al=be
am=b
an=bf
ao=f
ap=j
goto f
r:bU=int32(*_u8(a,uint32(a9)))
bV=bU|aL<<8
*_u16(a,uint32(b))=uint16(bV)
z=bb
A=b+2
B=ba
C=aL
D=d
E=f
F=j
goto a
s:aJ=int32(*_u8(a,uint32(a8)))
aK=2
*_u8(a,uint32(c)+36)=uint8(aK)
*_u8(a,uint32(c)+38)=uint8(aJ)
if ad==k{bc=ad
bd=aK
be=aJ
bf=d
goto q
}
a9=ad
ba=aK
aL=aJ
bb=ad+1
goto r
ak:a7=1
*_u8(a,uint32(c)+36)=uint8(a7)
*_u8(a,uint32(c)+37)=uint8(n)
if p==k{ah=a7
ai=d
aj=j
goto d
}
a8=p
ad=g+2
goto s
al:ah=4
ai=d
aj=j
goto d
t:bT=int32(*_u8(a,uint32(a4)))
*_i32(a,uint32(l+base.I32_extend8_s(aI)<<2))=aH&255<<15|bT<<7+65536
z=a6
A=b
B=a5
C=aH
D=aI
E=f
F=j
goto a
u:aF=int32(*_u8(a,uint32(a1)))
bS=2
*_u8(a,uint32(c)+36)=uint8(bS)
*_u8(a,uint32(c)+38)=uint8(aF)
a2=aF&31
aG=5
a3=int32(uint32(aF)>>(uint(aG)%32))
if ac==k{bc=ac
bd=aG
be=a2
bf=a3
goto q
}
a4=ac
a5=aG
aH=a2
aI=a3
a6=ac+1
goto t
am:bR=1
*_u8(a,uint32(c)+36)=uint8(bR)
*_u8(a,uint32(c)+37)=uint8(n)
if p==k{goto al
}
a1=p
ac=g+2
goto u
S:a8=g
ad=g+1
goto s
V:a1=g
ac=g+1
goto u
X:bq=g
af=d
ax=g+1
goto n
W:a4=g
a5=i
aH=e
aI=d
a6=g+1
goto t
U:bi=g
Q=j
ae=g+1
goto p
T:a9=g
ba=i
aL=e
bb=g+1
goto r
R:a0=1
p=g+a0
n=int32(*_u8(a,uint32(g)))
if a0<<(uint(n)%32)&9729!=0{goto an
}
if 16<=uint32(n){goto ao
}
if uint32(n)<9{goto aj
}
switch n-11{case 0:goto am
default:case 3:goto ak
case 4:goto ap
}
*_i32(a,uint32(l1))=12
bQ=1
*_u8(a,uint32(c)+36)=uint8(bQ)
*_u8(a,uint32(c)+37)=uint8(n)
ah=0
ai=d
aj=j
goto d
an: *_u16(a,uint32(b))=uint16(n)
z=p
A=b+2
B=i
C=e
D=d
E=f
F=j
goto a
ao:if 23<uint32(n){goto ae
}
z=p
A=b
B=i
C=e
D=n-16
E=f
F=j
goto a
ap:bA=p
bB=b
bC=e
bD=f
goto l
ag:bm=2
bW= *_i32(a,uint32(bl<<(uint(bm)%32))+uint32(_consts[151]))
bX=bW+bk
*_u16(a,uint32(b))=uint16(bX)
z=ae
A=b+bm
B=i
C=e
D=d
E=f
F=Q
goto a
ah: *_u16(a,uint32(b))=uint16(aw)
z=ae
A=b+2
B=i
C=e
D=d
E=f
F=Q
goto a
ai: *_u16(a,uint32(b)+2)=uint16(bn)
z=ae
A=b+4
B=i
C=e
D=d
E=f
F=Q
goto a
ac:b2=2
*_u8(a,uint32(c)+36)=uint8(b2)
b3=0
*_u8(a,uint32(c)+38)=uint8(b3)
u=ax
v=6
w=e
x=af
y=f
goto b
ad:b5=2
*_u8(a,uint32(c)+36)=uint8(b5)
*_u8(a,uint32(c)+38)=uint8(H)
u=ax
v=6
w=e
x=af
y=f
goto b
A:u=h
v=i
w=as
x=d
y=ag
goto b
C: *_i32(a,uint32(l1))=15
u=h
v=i
w=as
x=d
y=ag
goto b
i: *_u8(a,uint32(c)+36)=uint8(aQ)
aS=aP
aT=aR
goto G
aq:b7=240
*_u8(a,uint32(c)+37)=uint8(b7)
by=1
aP=J
aQ=by
aR=by
goto i
F:b6=J<<8|o
*_u16(a,uint32(b))=uint16(b6)
bA=I+1
bB=b+2
bC=J
bD=ag
goto l
E: *_u8(a,uint32(c)+38)=uint8(o)
bx=2
aP=o
aQ=bx
aR=bx
goto i
D:bt=o+32
if 19<=uint32(bt&255){goto ar
}
if uint32(o)<232{goto K
}
if uint32(o)<=239{goto as
}
if o==240{goto aq
}
if o!=241{goto at
}
bu=d
bv=4
au:aO=1
*_u8(a,uint32(c)+36)=uint8(aO)
*_u8(a,uint32(c)+37)=uint8(o)
T=I+aO
U=b
V=bv
W=J
X=bu
Y=aO
goto c
ar: *_u8(a,uint32(c)+37)=uint8(o)
aP=o
aQ=1
aR=2
goto i
at: *_i32(a,uint32(l1))=12
bw=1
*_u8(a,uint32(c)+36)=uint8(bw)
*_u8(a,uint32(c)+37)=uint8(o)
u=I+bw
v=0
w=J
x=d
y=ag
goto b
as:bu=o+24
bv=6
goto au
M:if uint32(aU)<uint32(G){R=bG
ay=aU
goto L
}
goto N
H:if bH!=15{aV=0
goto k
}
goto j
goto j
}
func Fn36874(m*base.Module,l0 int32,l1 int32){a:=m.M
var cZ,b,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd int32
var de,df,v,w,x,y,H,I,J,dg,K,L,c,dh,N,O int32
var di,P,Q,dj,R,S,T,dk,dl,dm,dn,do,dp,dq,dr,ds int32
var dt,du,dv,dw,dx,dy,dz,z,A,U,V,W,dA,X,Y,d int32
var dB,Z,aa,dC,ab,ac,dD,ad,ae,af,dE,dF,dG,dH,dI,dJ int32
var dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT,t,u,ag,ah,ai,dU int32
var aj,ak,e,dV,al,am,dW,an,ao,dX,ap,aq,ar,dY,dZ,d0 int32
var d1,d2,d3,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,B,C,as int32
var at,au,ee,av,aw,f,ef,ax,ay,eg,az,aA,eh,aB,aC,aD int32
var ei,ej,ek,el,em,en,eo,ep,eq,er,es,et,eu,ev,ew,ex int32
var D,E,aE,aF,aG,ey,aH,aI,g,ez,aJ,aK,eA,aL,aM,eB int32
var aN,aO,aP,eC,eD,eE,eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO int32
var eP,eQ,eR,F,G,aQ,aR,aS,eS,aT,aU,h,eT,aV,aW,eU int32
var aX,aY,eV,aZ,a0,a1,eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5 int32
var e6,e7,e8,e9,fa,fb,a2,a3,a4,fc,a5,a6,i,fd,a7,a8 int32
var fe,a9,ba,ff,bb,bc,bd,fg,fh,fi,fj,fk,fl,fm,fn,fo int32
var fp,fq,fr,fs,ft,fu,fv,be,bf,bg,fw,bh,bi,j,fx,bj int32
var bk,fy,bl,bm,fz,bn,bo,bp,fA,fB,fC,fD,fE,fF,fG,fH int32
var fI,fJ,fK,fL,fM,fN,fO,fP,fQ,fR,fS,fT,fU,bq,fV,fW int32
var br,fX,bs,bt,bu,fY,bv,bw,k,fZ,bx,by,f0,bz,bA,f1 int32
var bB,bC,bD,f2,f3,f4,f5,f6,f7,f8,f9,ga,gb,gc,gd,ge int32
var gf,gg,gh,bE,bF,bG,gi,bH,bI,l,gj,bJ,bK,gk,bL,bM int32
var gl,bN,bO,bP,gm,gn,gp,gq,gr,gs,gt,gu,gv,gw,gx,gy int32
var gz,gA,gB,gC,bQ,bR,bS,gD,bT,bU,n,gE,bV,bW,gF,bX int32
var bY,gG,bZ,b0,b1,gH,gI,gJ,gK,gL,gM,gN,gO,gP,gQ,gR int32
var gS,gT,gU,gV,gW,b2,b3,b4,gX,b5,b6,o,gY,b7,b8,gZ int32
var b9,ca,g0,cb,cc,cd,g1,g2,g3,g4,g5,g6,g7,g8,g9,ha int32
var hb,hc,hd,he,hf,hg,ce,cf,cg,hh,ch,ci,p,hi,cj,ck int32
var hj,cl,cm,hk,cn,co,cp,hl,hm,hn,ho,hp,hq,hr,hs,ht int32
var hu,hv,hw,hx,hy,hz,hA,cq,cr,cs,hB,ct,cu,q,hC,cv int32
var cw,hD,cx,cy,hE,cz,cA,cB,hF,hG,hH,hI,hJ,hK,hL,hM int32
var hN,hO,hP,hQ,hR,hS,hT,hU,cC,cD,cE,hV,cF,cG,r,hW int32
var cH,cI,hX,cJ,cK,hY,cL,cM,cN,hZ,h0,h1,h2,h3,h4,h5 int32
var h6,h7,h8,h9,ia,ib,ic,id,ie,cO,cP,ig,cQ,cR,s,ih int32
var cS,cT,ii,cU,cV,ij,cW,cX,cY,ik,il,im,in,io,ip,iq int32
var ir,is,it,iu,iv,iw,ix,iy,iz,iA,iB,iC,iD,iE,iF,iG int32
var iH int32
var iI,iJ,iK,iL,iM,iN,iO,iP,iQ,iR,iS,iT,iU,iV,iW,iX int64
var iY,iZ,i0,i1,i2,i3,i4,i5,i6,i7,i8,i9,ja,jb,jc,jd int64
var je,jf,jg,jh,ji,jj,jk,jl,jm,jn,jo,jp,jq,jr,js,jt int64
var ju,jv,jw,jx,jy,jz,jA,jB,jC,jD,jE,jF,jG,jH,jI,jJ int64
var jK,jL,jM,jN,jO,jP,jQ,jR,jS,jT,jU,jV,jW,jX,jY,jZ int64
var j0,j1,j2,j3,j4,j5,j6,j7,j8,j9,ka,kb,kc,kd,ke,kf int64
var kg,kh,ki,kj int64
cZ=m.G0
b=cZ-544
m.G0=b
c0= *_i32(a,uint32(l0+60))
c1= *_i32(a,uint32(l0+56))
c2= *_i32(a,uint32(l0+52))
c3= *_i32(a,uint32(l0+48))
c4= *_i32(a,uint32(l0+32))
c5= *_i32(a,uint32(l0+36))
c6= *_i32(a,uint32(l0+40))
c7= *_i32(a,uint32(l0+44))
c8= *_i32(a,uint32(l0+28))
c9= *_i32(a,uint32(l0+24))
da= *_i32(a,uint32(l0+20))
db= *_i32(a,uint32(l0+16))
dc= *_i32(a,uint32(l0+4))
dd= *_i32(a,uint32(l0+8))
de= *_i32(a,uint32(l0+12))
df= *_i32(a,uint32(l0))
v=l1+120
iI= *_i64(a,uint32(v))
*_i64(a,uint32(b)+536)=iI
w=l1+112
iJ= *_i64(a,uint32(w))
*_i64(a,uint32(b)+528)=iJ
x=l1+96
iK= *_i64(a,uint32(x))
*_i64(a,uint32(b)+496)=iK
y=l1+104
iL= *_i64(a,uint32(y))
*_i64(a,uint32(b)+504)=iL
iM= *_i64(a,uint32(w))
*_i64(a,uint32(b)+480)=iM
iN= *_i64(a,uint32(v))
*_i64(a,uint32(b)+488)=iN
H=b+512
I=b+496
J=b+480
dg= *_i32(a,uint32(J))
K= *_i32(a,uint32(I)+12)
L=22
c=1020
dh= *_i32(a,uint32(int32(uint32(K)>>(uint(L)%32))&c)+uint32(_consts[152]))
N= *_i32(a,uint32(I)+8)
O=14
di= *_i32(a,uint32(int32(uint32(N)>>(uint(O)%32))&c)+uint32(_consts[153]))
P= *_i32(a,uint32(I)+4)
Q=6
dj= *_i32(a,uint32(int32(uint32(P)>>(uint(Q)%32))&c)+uint32(_consts[154]))
R= *_i32(a,uint32(I))
S=255
T=2
dk= *_i32(a,uint32(R&S<<(uint(T)%32))+uint32(_consts[155]))
*_i32(a,uint32(H))=dg^(dh^(di^(dj^dk)))
dl= *_i32(a,uint32(J)+4)
dm= *_i32(a,uint32(int32(uint32(R)>>(uint(L)%32))&c)+uint32(_consts[152]))
dn= *_i32(a,uint32(int32(uint32(K)>>(uint(O)%32))&c)+uint32(_consts[153]))
do= *_i32(a,uint32(int32(uint32(N)>>(uint(Q)%32))&c)+uint32(_consts[154]))
dp= *_i32(a,uint32(P&S<<(uint(T)%32))+uint32(_consts[155]))
*_i32(a,uint32(H)+4)=dl^(dm^(dn^(do^dp)))
dq= *_i32(a,uint32(J)+8)
dr= *_i32(a,uint32(int32(uint32(P)>>(uint(L)%32))&c)+uint32(_consts[152]))
ds= *_i32(a,uint32(int32(uint32(R)>>(uint(O)%32))&c)+uint32(_consts[153]))
dt= *_i32(a,uint32(int32(uint32(K)>>(uint(Q)%32))&c)+uint32(_consts[154]))
du= *_i32(a,uint32(N&S<<(uint(T)%32))+uint32(_consts[155]))
*_i32(a,uint32(H)+8)=dq^(dr^(ds^(dt^du)))
dv= *_i32(a,uint32(J)+12)
dw= *_i32(a,uint32(int32(uint32(N)>>(uint(L)%32))&c)+uint32(_consts[152]))
dx= *_i32(a,uint32(int32(uint32(P)>>(uint(O)%32))&c)+uint32(_consts[153]))
dy= *_i32(a,uint32(int32(uint32(R)>>(uint(Q)%32))&c)+uint32(_consts[154]))
dz= *_i32(a,uint32(K&S<<(uint(T)%32))+uint32(_consts[155]))
*_i32(a,uint32(H)+12)=dv^(dw^(dx^(dy^dz)))
iO= *_i64(a,uint32(b)+520)
*_i64(a,uint32(v))=iO
iP= *_i64(a,uint32(b)+512)
*_i64(a,uint32(w))=iP
z=l1+80
iQ= *_i64(a,uint32(z))
*_i64(a,uint32(b)+464)=iQ
A=l1+88
iR= *_i64(a,uint32(A))
*_i64(a,uint32(b)+472)=iR
iS= *_i64(a,uint32(x))
*_i64(a,uint32(b)+448)=iS
iT= *_i64(a,uint32(y))
*_i64(a,uint32(b)+456)=iT
U=b+512
V=b+464
W=b+448
dA= *_i32(a,uint32(W))
X= *_i32(a,uint32(V)+12)
Y=22
d=1020
dB= *_i32(a,uint32(int32(uint32(X)>>(uint(Y)%32))&d)+uint32(_consts[152]))
Z= *_i32(a,uint32(V)+8)
aa=14
dC= *_i32(a,uint32(int32(uint32(Z)>>(uint(aa)%32))&d)+uint32(_consts[153]))
ab= *_i32(a,uint32(V)+4)
ac=6
dD= *_i32(a,uint32(int32(uint32(ab)>>(uint(ac)%32))&d)+uint32(_consts[154]))
ad= *_i32(a,uint32(V))
ae=255
af=2
dE= *_i32(a,uint32(ad&ae<<(uint(af)%32))+uint32(_consts[155]))
*_i32(a,uint32(U))=dA^(dB^(dC^(dD^dE)))
dF= *_i32(a,uint32(W)+4)
dG= *_i32(a,uint32(int32(uint32(ad)>>(uint(Y)%32))&d)+uint32(_consts[152]))
dH= *_i32(a,uint32(int32(uint32(X)>>(uint(aa)%32))&d)+uint32(_consts[153]))
dI= *_i32(a,uint32(int32(uint32(Z)>>(uint(ac)%32))&d)+uint32(_consts[154]))
dJ= *_i32(a,uint32(ab&ae<<(uint(af)%32))+uint32(_consts[155]))
*_i32(a,uint32(U)+4)=dF^(dG^(dH^(dI^dJ)))
dK= *_i32(a,uint32(W)+8)
dL= *_i32(a,uint32(int32(uint32(ab)>>(uint(Y)%32))&d)+uint32(_consts[152]))
dM= *_i32(a,uint32(int32(uint32(ad)>>(uint(aa)%32))&d)+uint32(_consts[153]))
dN= *_i32(a,uint32(int32(uint32(X)>>(uint(ac)%32))&d)+uint32(_consts[154]))
dO= *_i32(a,uint32(Z&ae<<(uint(af)%32))+uint32(_consts[155]))
*_i32(a,uint32(U)+8)=dK^(dL^(dM^(dN^dO)))
dP= *_i32(a,uint32(W)+12)
dQ= *_i32(a,uint32(int32(uint32(Z)>>(uint(Y)%32))&d)+uint32(_consts[152]))
dR= *_i32(a,uint32(int32(uint32(ab)>>(uint(aa)%32))&d)+uint32(_consts[153]))
dS= *_i32(a,uint32(int32(uint32(ad)>>(uint(ac)%32))&d)+uint32(_consts[154]))
dT= *_i32(a,uint32(X&ae<<(uint(af)%32))+uint32(_consts[155]))
*_i32(a,uint32(U)+12)=dP^(dQ^(dR^(dS^dT)))
iU= *_i64(a,uint32(b)+520)
*_i64(a,uint32(y))=iU
iV= *_i64(a,uint32(b)+512)
*_i64(a,uint32(x))=iV
t=l1- -64
iW= *_i64(a,uint32(t))
*_i64(a,uint32(b)+432)=iW
u=l1+72
iX= *_i64(a,uint32(u))
*_i64(a,uint32(b)+440)=iX
iY= *_i64(a,uint32(z))
*_i64(a,uint32(b)+416)=iY
iZ= *_i64(a,uint32(A))
*_i64(a,uint32(b)+424)=iZ
ag=b+512
ah=b+432
ai=b+416
dU= *_i32(a,uint32(ai))
aj= *_i32(a,uint32(ah)+12)
ak=22
e=1020
dV= *_i32(a,uint32(int32(uint32(aj)>>(uint(ak)%32))&e)+uint32(_consts[152]))
al= *_i32(a,uint32(ah)+8)
am=14
dW= *_i32(a,uint32(int32(uint32(al)>>(uint(am)%32))&e)+uint32(_consts[153]))
an= *_i32(a,uint32(ah)+4)
ao=6
dX= *_i32(a,uint32(int32(uint32(an)>>(uint(ao)%32))&e)+uint32(_consts[154]))
ap= *_i32(a,uint32(ah))
aq=255
ar=2
dY= *_i32(a,uint32(ap&aq<<(uint(ar)%32))+uint32(_consts[155]))
*_i32(a,uint32(ag))=dU^(dV^(dW^(dX^dY)))
dZ= *_i32(a,uint32(ai)+4)
d0= *_i32(a,uint32(int32(uint32(ap)>>(uint(ak)%32))&e)+uint32(_consts[152]))
d1= *_i32(a,uint32(int32(uint32(aj)>>(uint(am)%32))&e)+uint32(_consts[153]))
d2= *_i32(a,uint32(int32(uint32(al)>>(uint(ao)%32))&e)+uint32(_consts[154]))
d3= *_i32(a,uint32(an&aq<<(uint(ar)%32))+uint32(_consts[155]))
*_i32(a,uint32(ag)+4)=dZ^(d0^(d1^(d2^d3)))
d4= *_i32(a,uint32(ai)+8)
d5= *_i32(a,uint32(int32(uint32(an)>>(uint(ak)%32))&e)+uint32(_consts[152]))
d6= *_i32(a,uint32(int32(uint32(ap)>>(uint(am)%32))&e)+uint32(_consts[153]))
d7= *_i32(a,uint32(int32(uint32(aj)>>(uint(ao)%32))&e)+uint32(_consts[154]))
d8= *_i32(a,uint32(al&aq<<(uint(ar)%32))+uint32(_consts[155]))
*_i32(a,uint32(ag)+8)=d4^(d5^(d6^(d7^d8)))
d9= *_i32(a,uint32(ai)+12)
ea= *_i32(a,uint32(int32(uint32(al)>>(uint(ak)%32))&e)+uint32(_consts[152]))
eb= *_i32(a,uint32(int32(uint32(an)>>(uint(am)%32))&e)+uint32(_consts[153]))
ec= *_i32(a,uint32(int32(uint32(ap)>>(uint(ao)%32))&e)+uint32(_consts[154]))
ed= *_i32(a,uint32(aj&aq<<(uint(ar)%32))+uint32(_consts[155]))
*_i32(a,uint32(ag)+12)=d9^(ea^(eb^(ec^ed)))
i0= *_i64(a,uint32(b)+520)
*_i64(a,uint32(A))=i0
i1= *_i64(a,uint32(b)+512)
*_i64(a,uint32(z))=i1
B=l1+48
i2= *_i64(a,uint32(B))
*_i64(a,uint32(b)+400)=i2
C=l1+56
i3= *_i64(a,uint32(C))
*_i64(a,uint32(b)+408)=i3
i4= *_i64(a,uint32(t))
*_i64(a,uint32(b)+384)=i4
i5= *_i64(a,uint32(u))
*_i64(a,uint32(b)+392)=i5
as=b+512
at=b+400
au=b+384
ee= *_i32(a,uint32(au))
av= *_i32(a,uint32(at)+12)
aw=22
f=1020
ef= *_i32(a,uint32(int32(uint32(av)>>(uint(aw)%32))&f)+uint32(_consts[152]))
ax= *_i32(a,uint32(at)+8)
ay=14
eg= *_i32(a,uint32(int32(uint32(ax)>>(uint(ay)%32))&f)+uint32(_consts[153]))
az= *_i32(a,uint32(at)+4)
aA=6
eh= *_i32(a,uint32(int32(uint32(az)>>(uint(aA)%32))&f)+uint32(_consts[154]))
aB= *_i32(a,uint32(at))
aC=255
aD=2
ei= *_i32(a,uint32(aB&aC<<(uint(aD)%32))+uint32(_consts[155]))
*_i32(a,uint32(as))=ee^(ef^(eg^(eh^ei)))
ej= *_i32(a,uint32(au)+4)
ek= *_i32(a,uint32(int32(uint32(aB)>>(uint(aw)%32))&f)+uint32(_consts[152]))
el= *_i32(a,uint32(int32(uint32(av)>>(uint(ay)%32))&f)+uint32(_consts[153]))
em= *_i32(a,uint32(int32(uint32(ax)>>(uint(aA)%32))&f)+uint32(_consts[154]))
en= *_i32(a,uint32(az&aC<<(uint(aD)%32))+uint32(_consts[155]))
*_i32(a,uint32(as)+4)=ej^(ek^(el^(em^en)))
eo= *_i32(a,uint32(au)+8)
ep= *_i32(a,uint32(int32(uint32(az)>>(uint(aw)%32))&f)+uint32(_consts[152]))
eq= *_i32(a,uint32(int32(uint32(aB)>>(uint(ay)%32))&f)+uint32(_consts[153]))
er= *_i32(a,uint32(int32(uint32(av)>>(uint(aA)%32))&f)+uint32(_consts[154]))
es= *_i32(a,uint32(ax&aC<<(uint(aD)%32))+uint32(_consts[155]))
*_i32(a,uint32(as)+8)=eo^(ep^(eq^(er^es)))
et= *_i32(a,uint32(au)+12)
eu= *_i32(a,uint32(int32(uint32(ax)>>(uint(aw)%32))&f)+uint32(_consts[152]))
ev= *_i32(a,uint32(int32(uint32(az)>>(uint(ay)%32))&f)+uint32(_consts[153]))
ew= *_i32(a,uint32(int32(uint32(aB)>>(uint(aA)%32))&f)+uint32(_consts[154]))
ex= *_i32(a,uint32(av&aC<<(uint(aD)%32))+uint32(_consts[155]))
*_i32(a,uint32(as)+12)=et^(eu^(ev^(ew^ex)))
i6= *_i64(a,uint32(b)+520)
*_i64(a,uint32(u))=i6
i7= *_i64(a,uint32(b)+512)
*_i64(a,uint32(t))=i7
D=l1+32
i8= *_i64(a,uint32(D))
*_i64(a,uint32(b)+368)=i8
E=l1+40
i9= *_i64(a,uint32(E))
*_i64(a,uint32(b)+376)=i9
ja= *_i64(a,uint32(B))
*_i64(a,uint32(b)+352)=ja
jb= *_i64(a,uint32(C))
*_i64(a,uint32(b)+360)=jb
aE=b+512
aF=b+368
aG=b+352
ey= *_i32(a,uint32(aG))
aH= *_i32(a,uint32(aF)+12)
aI=22
g=1020
ez= *_i32(a,uint32(int32(uint32(aH)>>(uint(aI)%32))&g)+uint32(_consts[152]))
aJ= *_i32(a,uint32(aF)+8)
aK=14
eA= *_i32(a,uint32(int32(uint32(aJ)>>(uint(aK)%32))&g)+uint32(_consts[153]))
aL= *_i32(a,uint32(aF)+4)
aM=6
eB= *_i32(a,uint32(int32(uint32(aL)>>(uint(aM)%32))&g)+uint32(_consts[154]))
aN= *_i32(a,uint32(aF))
aO=255
aP=2
eC= *_i32(a,uint32(aN&aO<<(uint(aP)%32))+uint32(_consts[155]))
*_i32(a,uint32(aE))=ey^(ez^(eA^(eB^eC)))
eD= *_i32(a,uint32(aG)+4)
eE= *_i32(a,uint32(int32(uint32(aN)>>(uint(aI)%32))&g)+uint32(_consts[152]))
eF= *_i32(a,uint32(int32(uint32(aH)>>(uint(aK)%32))&g)+uint32(_consts[153]))
eG= *_i32(a,uint32(int32(uint32(aJ)>>(uint(aM)%32))&g)+uint32(_consts[154]))
eH= *_i32(a,uint32(aL&aO<<(uint(aP)%32))+uint32(_consts[155]))
*_i32(a,uint32(aE)+4)=eD^(eE^(eF^(eG^eH)))
eI= *_i32(a,uint32(aG)+8)
eJ= *_i32(a,uint32(int32(uint32(aL)>>(uint(aI)%32))&g)+uint32(_consts[152]))
eK= *_i32(a,uint32(int32(uint32(aN)>>(uint(aK)%32))&g)+uint32(_consts[153]))
eL= *_i32(a,uint32(int32(uint32(aH)>>(uint(aM)%32))&g)+uint32(_consts[154]))
eM= *_i32(a,uint32(aJ&aO<<(uint(aP)%32))+uint32(_consts[155]))
*_i32(a,uint32(aE)+8)=eI^(eJ^(eK^(eL^eM)))
eN= *_i32(a,uint32(aG)+12)
eO= *_i32(a,uint32(int32(uint32(aJ)>>(uint(aI)%32))&g)+uint32(_consts[152]))
eP= *_i32(a,uint32(int32(uint32(aL)>>(uint(aK)%32))&g)+uint32(_consts[153]))
eQ= *_i32(a,uint32(int32(uint32(aN)>>(uint(aM)%32))&g)+uint32(_consts[154]))
eR= *_i32(a,uint32(aH&aO<<(uint(aP)%32))+uint32(_consts[155]))
*_i32(a,uint32(aE)+12)=eN^(eO^(eP^(eQ^eR)))
jc= *_i64(a,uint32(b)+520)
*_i64(a,uint32(C))=jc
jd= *_i64(a,uint32(b)+512)
*_i64(a,uint32(B))=jd
F=l1+16
je= *_i64(a,uint32(F))
*_i64(a,uint32(b)+336)=je
G=l1+24
jf= *_i64(a,uint32(G))
*_i64(a,uint32(b)+344)=jf
jg= *_i64(a,uint32(D))
*_i64(a,uint32(b)+320)=jg
jh= *_i64(a,uint32(E))
*_i64(a,uint32(b)+328)=jh
aQ=b+512
aR=b+336
aS=b+320
eS= *_i32(a,uint32(aS))
aT= *_i32(a,uint32(aR)+12)
aU=22
h=1020
eT= *_i32(a,uint32(int32(uint32(aT)>>(uint(aU)%32))&h)+uint32(_consts[152]))
aV= *_i32(a,uint32(aR)+8)
aW=14
eU= *_i32(a,uint32(int32(uint32(aV)>>(uint(aW)%32))&h)+uint32(_consts[153]))
aX= *_i32(a,uint32(aR)+4)
aY=6
eV= *_i32(a,uint32(int32(uint32(aX)>>(uint(aY)%32))&h)+uint32(_consts[154]))
aZ= *_i32(a,uint32(aR))
a0=255
a1=2
eW= *_i32(a,uint32(aZ&a0<<(uint(a1)%32))+uint32(_consts[155]))
*_i32(a,uint32(aQ))=eS^(eT^(eU^(eV^eW)))
eX= *_i32(a,uint32(aS)+4)
eY= *_i32(a,uint32(int32(uint32(aZ)>>(uint(aU)%32))&h)+uint32(_consts[152]))
eZ= *_i32(a,uint32(int32(uint32(aT)>>(uint(aW)%32))&h)+uint32(_consts[153]))
e0= *_i32(a,uint32(int32(uint32(aV)>>(uint(aY)%32))&h)+uint32(_consts[154]))
e1= *_i32(a,uint32(aX&a0<<(uint(a1)%32))+uint32(_consts[155]))
*_i32(a,uint32(aQ)+4)=eX^(eY^(eZ^(e0^e1)))
e2= *_i32(a,uint32(aS)+8)
e3= *_i32(a,uint32(int32(uint32(aX)>>(uint(aU)%32))&h)+uint32(_consts[152]))
e4= *_i32(a,uint32(int32(uint32(aZ)>>(uint(aW)%32))&h)+uint32(_consts[153]))
e5= *_i32(a,uint32(int32(uint32(aT)>>(uint(aY)%32))&h)+uint32(_consts[154]))
e6= *_i32(a,uint32(aV&a0<<(uint(a1)%32))+uint32(_consts[155]))
*_i32(a,uint32(aQ)+8)=e2^(e3^(e4^(e5^e6)))
e7= *_i32(a,uint32(aS)+12)
e8= *_i32(a,uint32(int32(uint32(aV)>>(uint(aU)%32))&h)+uint32(_consts[152]))
e9= *_i32(a,uint32(int32(uint32(aX)>>(uint(aW)%32))&h)+uint32(_consts[153]))
fa= *_i32(a,uint32(int32(uint32(aZ)>>(uint(aY)%32))&h)+uint32(_consts[154]))
fb= *_i32(a,uint32(aT&a0<<(uint(a1)%32))+uint32(_consts[155]))
*_i32(a,uint32(aQ)+12)=e7^(e8^(e9^(fa^fb)))
ji= *_i64(a,uint32(b)+520)
*_i64(a,uint32(E))=ji
jj= *_i64(a,uint32(b)+512)
*_i64(a,uint32(D))=jj
jk= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+304)=jk
jl= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+312)=jl
jm= *_i64(a,uint32(F))
*_i64(a,uint32(b)+288)=jm
jn= *_i64(a,uint32(G))
*_i64(a,uint32(b)+296)=jn
a2=b+512
a3=b+304
a4=b+288
fc= *_i32(a,uint32(a4))
a5= *_i32(a,uint32(a3)+12)
a6=22
i=1020
fd= *_i32(a,uint32(int32(uint32(a5)>>(uint(a6)%32))&i)+uint32(_consts[152]))
a7= *_i32(a,uint32(a3)+8)
a8=14
fe= *_i32(a,uint32(int32(uint32(a7)>>(uint(a8)%32))&i)+uint32(_consts[153]))
a9= *_i32(a,uint32(a3)+4)
ba=6
ff= *_i32(a,uint32(int32(uint32(a9)>>(uint(ba)%32))&i)+uint32(_consts[154]))
bb= *_i32(a,uint32(a3))
bc=255
bd=2
fg= *_i32(a,uint32(bb&bc<<(uint(bd)%32))+uint32(_consts[155]))
*_i32(a,uint32(a2))=fc^(fd^(fe^(ff^fg)))
fh= *_i32(a,uint32(a4)+4)
fi= *_i32(a,uint32(int32(uint32(bb)>>(uint(a6)%32))&i)+uint32(_consts[152]))
fj= *_i32(a,uint32(int32(uint32(a5)>>(uint(a8)%32))&i)+uint32(_consts[153]))
fk= *_i32(a,uint32(int32(uint32(a7)>>(uint(ba)%32))&i)+uint32(_consts[154]))
fl= *_i32(a,uint32(a9&bc<<(uint(bd)%32))+uint32(_consts[155]))
*_i32(a,uint32(a2)+4)=fh^(fi^(fj^(fk^fl)))
fm= *_i32(a,uint32(a4)+8)
fn= *_i32(a,uint32(int32(uint32(a9)>>(uint(a6)%32))&i)+uint32(_consts[152]))
fo= *_i32(a,uint32(int32(uint32(bb)>>(uint(a8)%32))&i)+uint32(_consts[153]))
fp= *_i32(a,uint32(int32(uint32(a5)>>(uint(ba)%32))&i)+uint32(_consts[154]))
fq= *_i32(a,uint32(a7&bc<<(uint(bd)%32))+uint32(_consts[155]))
*_i32(a,uint32(a2)+8)=fm^(fn^(fo^(fp^fq)))
fr= *_i32(a,uint32(a4)+12)
fs= *_i32(a,uint32(int32(uint32(a7)>>(uint(a6)%32))&i)+uint32(_consts[152]))
ft= *_i32(a,uint32(int32(uint32(a9)>>(uint(a8)%32))&i)+uint32(_consts[153]))
fu= *_i32(a,uint32(int32(uint32(bb)>>(uint(ba)%32))&i)+uint32(_consts[154]))
fv= *_i32(a,uint32(a5&bc<<(uint(bd)%32))+uint32(_consts[155]))
*_i32(a,uint32(a2)+12)=fr^(fs^(ft^(fu^fv)))
jo= *_i64(a,uint32(b)+520)
*_i64(a,uint32(G))=jo
jp= *_i64(a,uint32(b)+512)
*_i64(a,uint32(F))=jp
jq= *_i64(a,uint32(b)+528)
*_i64(a,uint32(b)+272)=jq
jr= *_i64(a,uint32(b)+536)
*_i64(a,uint32(b)+280)=jr
js= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+256)=js
jt= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+264)=jt
be=b+512
bf=b+272
bg=b+256
fw= *_i32(a,uint32(bg))
bh= *_i32(a,uint32(bf)+12)
bi=22
j=1020
fx= *_i32(a,uint32(int32(uint32(bh)>>(uint(bi)%32))&j)+uint32(_consts[152]))
bj= *_i32(a,uint32(bf)+8)
bk=14
fy= *_i32(a,uint32(int32(uint32(bj)>>(uint(bk)%32))&j)+uint32(_consts[153]))
bl= *_i32(a,uint32(bf)+4)
bm=6
fz= *_i32(a,uint32(int32(uint32(bl)>>(uint(bm)%32))&j)+uint32(_consts[154]))
bn= *_i32(a,uint32(bf))
bo=255
bp=2
fA= *_i32(a,uint32(bn&bo<<(uint(bp)%32))+uint32(_consts[155]))
*_i32(a,uint32(be))=fw^(fx^(fy^(fz^fA)))
fB= *_i32(a,uint32(bg)+4)
fC= *_i32(a,uint32(int32(uint32(bn)>>(uint(bi)%32))&j)+uint32(_consts[152]))
fD= *_i32(a,uint32(int32(uint32(bh)>>(uint(bk)%32))&j)+uint32(_consts[153]))
fE= *_i32(a,uint32(int32(uint32(bj)>>(uint(bm)%32))&j)+uint32(_consts[154]))
fF= *_i32(a,uint32(bl&bo<<(uint(bp)%32))+uint32(_consts[155]))
*_i32(a,uint32(be)+4)=fB^(fC^(fD^(fE^fF)))
fG= *_i32(a,uint32(bg)+8)
fH= *_i32(a,uint32(int32(uint32(bl)>>(uint(bi)%32))&j)+uint32(_consts[152]))
fI= *_i32(a,uint32(int32(uint32(bn)>>(uint(bk)%32))&j)+uint32(_consts[153]))
fJ= *_i32(a,uint32(int32(uint32(bh)>>(uint(bm)%32))&j)+uint32(_consts[154]))
fK= *_i32(a,uint32(bj&bo<<(uint(bp)%32))+uint32(_consts[155]))
*_i32(a,uint32(be)+8)=fG^(fH^(fI^(fJ^fK)))
fL= *_i32(a,uint32(bg)+12)
fM= *_i32(a,uint32(int32(uint32(bj)>>(uint(bi)%32))&j)+uint32(_consts[152]))
fN= *_i32(a,uint32(int32(uint32(bl)>>(uint(bk)%32))&j)+uint32(_consts[153]))
fO= *_i32(a,uint32(int32(uint32(bn)>>(uint(bm)%32))&j)+uint32(_consts[154]))
fP= *_i32(a,uint32(bh&bo<<(uint(bp)%32))+uint32(_consts[155]))
*_i32(a,uint32(be)+12)=fL^(fM^(fN^(fO^fP)))
ju= *_i64(a,uint32(b)+520)
*_i64(a,uint32(l1)+8)=ju
jv= *_i64(a,uint32(b)+512)
*_i64(a,uint32(l1))=jv
fQ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=de^fQ
fR= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=dd^fR
fS= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=dc^fS
fT= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=df^fT
fU= *_i32(a,uint32(t))
*_i32(a,uint32(t))=db^fU
bq=l1+68
fV= *_i32(a,uint32(bq))
*_i32(a,uint32(bq))=da^fV
fW= *_i32(a,uint32(u))
*_i32(a,uint32(u))=c9^fW
br=l1+76
fX= *_i32(a,uint32(br))
*_i32(a,uint32(br))=c8^fX
jw= *_i64(a,uint32(v))
*_i64(a,uint32(b)+536)=jw
jx= *_i64(a,uint32(w))
*_i64(a,uint32(b)+528)=jx
jy= *_i64(a,uint32(x))
*_i64(a,uint32(b)+240)=jy
jz= *_i64(a,uint32(y))
*_i64(a,uint32(b)+248)=jz
jA= *_i64(a,uint32(w))
*_i64(a,uint32(b)+224)=jA
jB= *_i64(a,uint32(v))
*_i64(a,uint32(b)+232)=jB
bs=b+512
bt=b+240
bu=b+224
fY= *_i32(a,uint32(bu))
bv= *_i32(a,uint32(bt)+12)
bw=22
k=1020
fZ= *_i32(a,uint32(int32(uint32(bv)>>(uint(bw)%32))&k)+uint32(_consts[152]))
bx= *_i32(a,uint32(bt)+8)
by=14
f0= *_i32(a,uint32(int32(uint32(bx)>>(uint(by)%32))&k)+uint32(_consts[153]))
bz= *_i32(a,uint32(bt)+4)
bA=6
f1= *_i32(a,uint32(int32(uint32(bz)>>(uint(bA)%32))&k)+uint32(_consts[154]))
bB= *_i32(a,uint32(bt))
bC=255
bD=2
f2= *_i32(a,uint32(bB&bC<<(uint(bD)%32))+uint32(_consts[155]))
*_i32(a,uint32(bs))=fY^(fZ^(f0^(f1^f2)))
f3= *_i32(a,uint32(bu)+4)
f4= *_i32(a,uint32(int32(uint32(bB)>>(uint(bw)%32))&k)+uint32(_consts[152]))
f5= *_i32(a,uint32(int32(uint32(bv)>>(uint(by)%32))&k)+uint32(_consts[153]))
f6= *_i32(a,uint32(int32(uint32(bx)>>(uint(bA)%32))&k)+uint32(_consts[154]))
f7= *_i32(a,uint32(bz&bC<<(uint(bD)%32))+uint32(_consts[155]))
*_i32(a,uint32(bs)+4)=f3^(f4^(f5^(f6^f7)))
f8= *_i32(a,uint32(bu)+8)
f9= *_i32(a,uint32(int32(uint32(bz)>>(uint(bw)%32))&k)+uint32(_consts[152]))
ga= *_i32(a,uint32(int32(uint32(bB)>>(uint(by)%32))&k)+uint32(_consts[153]))
gb= *_i32(a,uint32(int32(uint32(bv)>>(uint(bA)%32))&k)+uint32(_consts[154]))
gc= *_i32(a,uint32(bx&bC<<(uint(bD)%32))+uint32(_consts[155]))
*_i32(a,uint32(bs)+8)=f8^(f9^(ga^(gb^gc)))
gd= *_i32(a,uint32(bu)+12)
ge= *_i32(a,uint32(int32(uint32(bx)>>(uint(bw)%32))&k)+uint32(_consts[152]))
gf= *_i32(a,uint32(int32(uint32(bz)>>(uint(by)%32))&k)+uint32(_consts[153]))
gg= *_i32(a,uint32(int32(uint32(bB)>>(uint(bA)%32))&k)+uint32(_consts[154]))
gh= *_i32(a,uint32(bv&bC<<(uint(bD)%32))+uint32(_consts[155]))
*_i32(a,uint32(bs)+12)=gd^(ge^(gf^(gg^gh)))
jC= *_i64(a,uint32(b)+520)
*_i64(a,uint32(v))=jC
jD= *_i64(a,uint32(b)+512)
*_i64(a,uint32(w))=jD
jE= *_i64(a,uint32(z))
*_i64(a,uint32(b)+208)=jE
jF= *_i64(a,uint32(A))
*_i64(a,uint32(b)+216)=jF
jG= *_i64(a,uint32(x))
*_i64(a,uint32(b)+192)=jG
jH= *_i64(a,uint32(y))
*_i64(a,uint32(b)+200)=jH
bE=b+512
bF=b+208
bG=b+192
gi= *_i32(a,uint32(bG))
bH= *_i32(a,uint32(bF)+12)
bI=22
l=1020
gj= *_i32(a,uint32(int32(uint32(bH)>>(uint(bI)%32))&l)+uint32(_consts[152]))
bJ= *_i32(a,uint32(bF)+8)
bK=14
gk= *_i32(a,uint32(int32(uint32(bJ)>>(uint(bK)%32))&l)+uint32(_consts[153]))
bL= *_i32(a,uint32(bF)+4)
bM=6
gl= *_i32(a,uint32(int32(uint32(bL)>>(uint(bM)%32))&l)+uint32(_consts[154]))
bN= *_i32(a,uint32(bF))
bO=255
bP=2
gm= *_i32(a,uint32(bN&bO<<(uint(bP)%32))+uint32(_consts[155]))
*_i32(a,uint32(bE))=gi^(gj^(gk^(gl^gm)))
gn= *_i32(a,uint32(bG)+4)
gp= *_i32(a,uint32(int32(uint32(bN)>>(uint(bI)%32))&l)+uint32(_consts[152]))
gq= *_i32(a,uint32(int32(uint32(bH)>>(uint(bK)%32))&l)+uint32(_consts[153]))
gr= *_i32(a,uint32(int32(uint32(bJ)>>(uint(bM)%32))&l)+uint32(_consts[154]))
gs= *_i32(a,uint32(bL&bO<<(uint(bP)%32))+uint32(_consts[155]))
*_i32(a,uint32(bE)+4)=gn^(gp^(gq^(gr^gs)))
gt= *_i32(a,uint32(bG)+8)
gu= *_i32(a,uint32(int32(uint32(bL)>>(uint(bI)%32))&l)+uint32(_consts[152]))
gv= *_i32(a,uint32(int32(uint32(bN)>>(uint(bK)%32))&l)+uint32(_consts[153]))
gw= *_i32(a,uint32(int32(uint32(bH)>>(uint(bM)%32))&l)+uint32(_consts[154]))
gx= *_i32(a,uint32(bJ&bO<<(uint(bP)%32))+uint32(_consts[155]))
*_i32(a,uint32(bE)+8)=gt^(gu^(gv^(gw^gx)))
gy= *_i32(a,uint32(bG)+12)
gz= *_i32(a,uint32(int32(uint32(bJ)>>(uint(bI)%32))&l)+uint32(_consts[152]))
gA= *_i32(a,uint32(int32(uint32(bL)>>(uint(bK)%32))&l)+uint32(_consts[153]))
gB= *_i32(a,uint32(int32(uint32(bN)>>(uint(bM)%32))&l)+uint32(_consts[154]))
gC= *_i32(a,uint32(bH&bO<<(uint(bP)%32))+uint32(_consts[155]))
*_i32(a,uint32(bE)+12)=gy^(gz^(gA^(gB^gC)))
jI= *_i64(a,uint32(b)+520)
*_i64(a,uint32(y))=jI
jJ= *_i64(a,uint32(b)+512)
*_i64(a,uint32(x))=jJ
jK= *_i64(a,uint32(t))
*_i64(a,uint32(b)+176)=jK
jL= *_i64(a,uint32(u))
*_i64(a,uint32(b)+184)=jL
jM= *_i64(a,uint32(z))
*_i64(a,uint32(b)+160)=jM
jN= *_i64(a,uint32(A))
*_i64(a,uint32(b)+168)=jN
bQ=b+512
bR=b+176
bS=b+160
gD= *_i32(a,uint32(bS))
bT= *_i32(a,uint32(bR)+12)
bU=22
n=1020
gE= *_i32(a,uint32(int32(uint32(bT)>>(uint(bU)%32))&n)+uint32(_consts[152]))
bV= *_i32(a,uint32(bR)+8)
bW=14
gF= *_i32(a,uint32(int32(uint32(bV)>>(uint(bW)%32))&n)+uint32(_consts[153]))
bX= *_i32(a,uint32(bR)+4)
bY=6
gG= *_i32(a,uint32(int32(uint32(bX)>>(uint(bY)%32))&n)+uint32(_consts[154]))
bZ= *_i32(a,uint32(bR))
b0=255
b1=2
gH= *_i32(a,uint32(bZ&b0<<(uint(b1)%32))+uint32(_consts[155]))
*_i32(a,uint32(bQ))=gD^(gE^(gF^(gG^gH)))
gI= *_i32(a,uint32(bS)+4)
gJ= *_i32(a,uint32(int32(uint32(bZ)>>(uint(bU)%32))&n)+uint32(_consts[152]))
gK= *_i32(a,uint32(int32(uint32(bT)>>(uint(bW)%32))&n)+uint32(_consts[153]))
gL= *_i32(a,uint32(int32(uint32(bV)>>(uint(bY)%32))&n)+uint32(_consts[154]))
gM= *_i32(a,uint32(bX&b0<<(uint(b1)%32))+uint32(_consts[155]))
*_i32(a,uint32(bQ)+4)=gI^(gJ^(gK^(gL^gM)))
gN= *_i32(a,uint32(bS)+8)
gO= *_i32(a,uint32(int32(uint32(bX)>>(uint(bU)%32))&n)+uint32(_consts[152]))
gP= *_i32(a,uint32(int32(uint32(bZ)>>(uint(bW)%32))&n)+uint32(_consts[153]))
gQ= *_i32(a,uint32(int32(uint32(bT)>>(uint(bY)%32))&n)+uint32(_consts[154]))
gR= *_i32(a,uint32(bV&b0<<(uint(b1)%32))+uint32(_consts[155]))
*_i32(a,uint32(bQ)+8)=gN^(gO^(gP^(gQ^gR)))
gS= *_i32(a,uint32(bS)+12)
gT= *_i32(a,uint32(int32(uint32(bV)>>(uint(bU)%32))&n)+uint32(_consts[152]))
gU= *_i32(a,uint32(int32(uint32(bX)>>(uint(bW)%32))&n)+uint32(_consts[153]))
gV= *_i32(a,uint32(int32(uint32(bZ)>>(uint(bY)%32))&n)+uint32(_consts[154]))
gW= *_i32(a,uint32(bT&b0<<(uint(b1)%32))+uint32(_consts[155]))
*_i32(a,uint32(bQ)+12)=gS^(gT^(gU^(gV^gW)))
jO= *_i64(a,uint32(b)+520)
*_i64(a,uint32(A))=jO
jP= *_i64(a,uint32(b)+512)
*_i64(a,uint32(z))=jP
jQ= *_i64(a,uint32(B))
*_i64(a,uint32(b)+144)=jQ
jR= *_i64(a,uint32(C))
*_i64(a,uint32(b)+152)=jR
jS= *_i64(a,uint32(t))
*_i64(a,uint32(b)+128)=jS
jT= *_i64(a,uint32(u))
*_i64(a,uint32(b)+136)=jT
b2=b+512
b3=b+144
b4=b+128
gX= *_i32(a,uint32(b4))
b5= *_i32(a,uint32(b3)+12)
b6=22
o=1020
gY= *_i32(a,uint32(int32(uint32(b5)>>(uint(b6)%32))&o)+uint32(_consts[152]))
b7= *_i32(a,uint32(b3)+8)
b8=14
gZ= *_i32(a,uint32(int32(uint32(b7)>>(uint(b8)%32))&o)+uint32(_consts[153]))
b9= *_i32(a,uint32(b3)+4)
ca=6
g0= *_i32(a,uint32(int32(uint32(b9)>>(uint(ca)%32))&o)+uint32(_consts[154]))
cb= *_i32(a,uint32(b3))
cc=255
cd=2
g1= *_i32(a,uint32(cb&cc<<(uint(cd)%32))+uint32(_consts[155]))
*_i32(a,uint32(b2))=gX^(gY^(gZ^(g0^g1)))
g2= *_i32(a,uint32(b4)+4)
g3= *_i32(a,uint32(int32(uint32(cb)>>(uint(b6)%32))&o)+uint32(_consts[152]))
g4= *_i32(a,uint32(int32(uint32(b5)>>(uint(b8)%32))&o)+uint32(_consts[153]))
g5= *_i32(a,uint32(int32(uint32(b7)>>(uint(ca)%32))&o)+uint32(_consts[154]))
g6= *_i32(a,uint32(b9&cc<<(uint(cd)%32))+uint32(_consts[155]))
*_i32(a,uint32(b2)+4)=g2^(g3^(g4^(g5^g6)))
g7= *_i32(a,uint32(b4)+8)
g8= *_i32(a,uint32(int32(uint32(b9)>>(uint(b6)%32))&o)+uint32(_consts[152]))
g9= *_i32(a,uint32(int32(uint32(cb)>>(uint(b8)%32))&o)+uint32(_consts[153]))
ha= *_i32(a,uint32(int32(uint32(b5)>>(uint(ca)%32))&o)+uint32(_consts[154]))
hb= *_i32(a,uint32(b7&cc<<(uint(cd)%32))+uint32(_consts[155]))
*_i32(a,uint32(b2)+8)=g7^(g8^(g9^(ha^hb)))
hc= *_i32(a,uint32(b4)+12)
hd= *_i32(a,uint32(int32(uint32(b7)>>(uint(b6)%32))&o)+uint32(_consts[152]))
he= *_i32(a,uint32(int32(uint32(b9)>>(uint(b8)%32))&o)+uint32(_consts[153]))
hf= *_i32(a,uint32(int32(uint32(cb)>>(uint(ca)%32))&o)+uint32(_consts[154]))
hg= *_i32(a,uint32(b5&cc<<(uint(cd)%32))+uint32(_consts[155]))
*_i32(a,uint32(b2)+12)=hc^(hd^(he^(hf^hg)))
jU= *_i64(a,uint32(b)+520)
*_i64(a,uint32(u))=jU
jV= *_i64(a,uint32(b)+512)
*_i64(a,uint32(t))=jV
jW= *_i64(a,uint32(D))
*_i64(a,uint32(b)+112)=jW
jX= *_i64(a,uint32(E))
*_i64(a,uint32(b)+120)=jX
jY= *_i64(a,uint32(B))
*_i64(a,uint32(b)+96)=jY
jZ= *_i64(a,uint32(C))
*_i64(a,uint32(b)+104)=jZ
ce=b+512
cf=b+112
cg=b+96
hh= *_i32(a,uint32(cg))
ch= *_i32(a,uint32(cf)+12)
ci=22
p=1020
hi= *_i32(a,uint32(int32(uint32(ch)>>(uint(ci)%32))&p)+uint32(_consts[152]))
cj= *_i32(a,uint32(cf)+8)
ck=14
hj= *_i32(a,uint32(int32(uint32(cj)>>(uint(ck)%32))&p)+uint32(_consts[153]))
cl= *_i32(a,uint32(cf)+4)
cm=6
hk= *_i32(a,uint32(int32(uint32(cl)>>(uint(cm)%32))&p)+uint32(_consts[154]))
cn= *_i32(a,uint32(cf))
co=255
cp=2
hl= *_i32(a,uint32(cn&co<<(uint(cp)%32))+uint32(_consts[155]))
*_i32(a,uint32(ce))=hh^(hi^(hj^(hk^hl)))
hm= *_i32(a,uint32(cg)+4)
hn= *_i32(a,uint32(int32(uint32(cn)>>(uint(ci)%32))&p)+uint32(_consts[152]))
ho= *_i32(a,uint32(int32(uint32(ch)>>(uint(ck)%32))&p)+uint32(_consts[153]))
hp= *_i32(a,uint32(int32(uint32(cj)>>(uint(cm)%32))&p)+uint32(_consts[154]))
hq= *_i32(a,uint32(cl&co<<(uint(cp)%32))+uint32(_consts[155]))
*_i32(a,uint32(ce)+4)=hm^(hn^(ho^(hp^hq)))
hr= *_i32(a,uint32(cg)+8)
hs= *_i32(a,uint32(int32(uint32(cl)>>(uint(ci)%32))&p)+uint32(_consts[152]))
ht= *_i32(a,uint32(int32(uint32(cn)>>(uint(ck)%32))&p)+uint32(_consts[153]))
hu= *_i32(a,uint32(int32(uint32(ch)>>(uint(cm)%32))&p)+uint32(_consts[154]))
hv= *_i32(a,uint32(cj&co<<(uint(cp)%32))+uint32(_consts[155]))
*_i32(a,uint32(ce)+8)=hr^(hs^(ht^(hu^hv)))
hw= *_i32(a,uint32(cg)+12)
hx= *_i32(a,uint32(int32(uint32(cj)>>(uint(ci)%32))&p)+uint32(_consts[152]))
hy= *_i32(a,uint32(int32(uint32(cl)>>(uint(ck)%32))&p)+uint32(_consts[153]))
hz= *_i32(a,uint32(int32(uint32(cn)>>(uint(cm)%32))&p)+uint32(_consts[154]))
hA= *_i32(a,uint32(ch&co<<(uint(cp)%32))+uint32(_consts[155]))
*_i32(a,uint32(ce)+12)=hw^(hx^(hy^(hz^hA)))
j0= *_i64(a,uint32(b)+520)
*_i64(a,uint32(C))=j0
j1= *_i64(a,uint32(b)+512)
*_i64(a,uint32(B))=j1
j2= *_i64(a,uint32(F))
*_i64(a,uint32(b)+80)=j2
j3= *_i64(a,uint32(G))
*_i64(a,uint32(b)+88)=j3
j4= *_i64(a,uint32(D))
*_i64(a,uint32(b)+64)=j4
j5= *_i64(a,uint32(E))
*_i64(a,uint32(b)+72)=j5
cq=b+512
cr=b+80
cs=b- -64
hB= *_i32(a,uint32(cs))
ct= *_i32(a,uint32(cr)+12)
cu=22
q=1020
hC= *_i32(a,uint32(int32(uint32(ct)>>(uint(cu)%32))&q)+uint32(_consts[152]))
cv= *_i32(a,uint32(cr)+8)
cw=14
hD= *_i32(a,uint32(int32(uint32(cv)>>(uint(cw)%32))&q)+uint32(_consts[153]))
cx= *_i32(a,uint32(cr)+4)
cy=6
hE= *_i32(a,uint32(int32(uint32(cx)>>(uint(cy)%32))&q)+uint32(_consts[154]))
cz= *_i32(a,uint32(cr))
cA=255
cB=2
hF= *_i32(a,uint32(cz&cA<<(uint(cB)%32))+uint32(_consts[155]))
*_i32(a,uint32(cq))=hB^(hC^(hD^(hE^hF)))
hG= *_i32(a,uint32(cs)+4)
hH= *_i32(a,uint32(int32(uint32(cz)>>(uint(cu)%32))&q)+uint32(_consts[152]))
hI= *_i32(a,uint32(int32(uint32(ct)>>(uint(cw)%32))&q)+uint32(_consts[153]))
hJ= *_i32(a,uint32(int32(uint32(cv)>>(uint(cy)%32))&q)+uint32(_consts[154]))
hK= *_i32(a,uint32(cx&cA<<(uint(cB)%32))+uint32(_consts[155]))
*_i32(a,uint32(cq)+4)=hG^(hH^(hI^(hJ^hK)))
hL= *_i32(a,uint32(cs)+8)
hM= *_i32(a,uint32(int32(uint32(cx)>>(uint(cu)%32))&q)+uint32(_consts[152]))
hN= *_i32(a,uint32(int32(uint32(cz)>>(uint(cw)%32))&q)+uint32(_consts[153]))
hO= *_i32(a,uint32(int32(uint32(ct)>>(uint(cy)%32))&q)+uint32(_consts[154]))
hP= *_i32(a,uint32(cv&cA<<(uint(cB)%32))+uint32(_consts[155]))
*_i32(a,uint32(cq)+8)=hL^(hM^(hN^(hO^hP)))
hQ= *_i32(a,uint32(cs)+12)
hR= *_i32(a,uint32(int32(uint32(cv)>>(uint(cu)%32))&q)+uint32(_consts[152]))
hS= *_i32(a,uint32(int32(uint32(cx)>>(uint(cw)%32))&q)+uint32(_consts[153]))
hT= *_i32(a,uint32(int32(uint32(cz)>>(uint(cy)%32))&q)+uint32(_consts[154]))
hU= *_i32(a,uint32(ct&cA<<(uint(cB)%32))+uint32(_consts[155]))
*_i32(a,uint32(cq)+12)=hQ^(hR^(hS^(hT^hU)))
j6= *_i64(a,uint32(b)+520)
*_i64(a,uint32(E))=j6
j7= *_i64(a,uint32(b)+512)
*_i64(a,uint32(D))=j7
j8= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+48)=j8
j9= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+56)=j9
ka= *_i64(a,uint32(F))
*_i64(a,uint32(b)+32)=ka
kb= *_i64(a,uint32(G))
*_i64(a,uint32(b)+40)=kb
cC=b+512
cD=b+48
cE=b+32
hV= *_i32(a,uint32(cE))
cF= *_i32(a,uint32(cD)+12)
cG=22
r=1020
hW= *_i32(a,uint32(int32(uint32(cF)>>(uint(cG)%32))&r)+uint32(_consts[152]))
cH= *_i32(a,uint32(cD)+8)
cI=14
hX= *_i32(a,uint32(int32(uint32(cH)>>(uint(cI)%32))&r)+uint32(_consts[153]))
cJ= *_i32(a,uint32(cD)+4)
cK=6
hY= *_i32(a,uint32(int32(uint32(cJ)>>(uint(cK)%32))&r)+uint32(_consts[154]))
cL= *_i32(a,uint32(cD))
cM=255
cN=2
hZ= *_i32(a,uint32(cL&cM<<(uint(cN)%32))+uint32(_consts[155]))
*_i32(a,uint32(cC))=hV^(hW^(hX^(hY^hZ)))
h0= *_i32(a,uint32(cE)+4)
h1= *_i32(a,uint32(int32(uint32(cL)>>(uint(cG)%32))&r)+uint32(_consts[152]))
h2= *_i32(a,uint32(int32(uint32(cF)>>(uint(cI)%32))&r)+uint32(_consts[153]))
h3= *_i32(a,uint32(int32(uint32(cH)>>(uint(cK)%32))&r)+uint32(_consts[154]))
h4= *_i32(a,uint32(cJ&cM<<(uint(cN)%32))+uint32(_consts[155]))
*_i32(a,uint32(cC)+4)=h0^(h1^(h2^(h3^h4)))
h5= *_i32(a,uint32(cE)+8)
h6= *_i32(a,uint32(int32(uint32(cJ)>>(uint(cG)%32))&r)+uint32(_consts[152]))
h7= *_i32(a,uint32(int32(uint32(cL)>>(uint(cI)%32))&r)+uint32(_consts[153]))
h8= *_i32(a,uint32(int32(uint32(cF)>>(uint(cK)%32))&r)+uint32(_consts[154]))
h9= *_i32(a,uint32(cH&cM<<(uint(cN)%32))+uint32(_consts[155]))
*_i32(a,uint32(cC)+8)=h5^(h6^(h7^(h8^h9)))
ia= *_i32(a,uint32(cE)+12)
ib= *_i32(a,uint32(int32(uint32(cH)>>(uint(cG)%32))&r)+uint32(_consts[152]))
ic= *_i32(a,uint32(int32(uint32(cJ)>>(uint(cI)%32))&r)+uint32(_consts[153]))
id= *_i32(a,uint32(int32(uint32(cL)>>(uint(cK)%32))&r)+uint32(_consts[154]))
ie= *_i32(a,uint32(cF&cM<<(uint(cN)%32))+uint32(_consts[155]))
*_i32(a,uint32(cC)+12)=ia^(ib^(ic^(id^ie)))
kc= *_i64(a,uint32(b)+520)
*_i64(a,uint32(G))=kc
kd= *_i64(a,uint32(b)+512)
*_i64(a,uint32(F))=kd
ke= *_i64(a,uint32(b)+528)
*_i64(a,uint32(b)+16)=ke
kf= *_i64(a,uint32(b)+536)
*_i64(a,uint32(b)+24)=kf
kg= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=kg
kh= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=kh
cO=b+512
cP=b+16
ig= *_i32(a,uint32(b))
cQ= *_i32(a,uint32(cP)+12)
cR=22
s=1020
ih= *_i32(a,uint32(int32(uint32(cQ)>>(uint(cR)%32))&s)+uint32(_consts[152]))
cS= *_i32(a,uint32(cP)+8)
cT=14
ii= *_i32(a,uint32(int32(uint32(cS)>>(uint(cT)%32))&s)+uint32(_consts[153]))
cU= *_i32(a,uint32(cP)+4)
cV=6
ij= *_i32(a,uint32(int32(uint32(cU)>>(uint(cV)%32))&s)+uint32(_consts[154]))
cW= *_i32(a,uint32(cP))
cX=255
cY=2
ik= *_i32(a,uint32(cW&cX<<(uint(cY)%32))+uint32(_consts[155]))
*_i32(a,uint32(cO))=ig^(ih^(ii^(ij^ik)))
il= *_i32(a,uint32(b)+4)
im= *_i32(a,uint32(int32(uint32(cW)>>(uint(cR)%32))&s)+uint32(_consts[152]))
in= *_i32(a,uint32(int32(uint32(cQ)>>(uint(cT)%32))&s)+uint32(_consts[153]))
io= *_i32(a,uint32(int32(uint32(cS)>>(uint(cV)%32))&s)+uint32(_consts[154]))
ip= *_i32(a,uint32(cU&cX<<(uint(cY)%32))+uint32(_consts[155]))
*_i32(a,uint32(cO)+4)=il^(im^(in^(io^ip)))
iq= *_i32(a,uint32(b)+8)
ir= *_i32(a,uint32(int32(uint32(cU)>>(uint(cR)%32))&s)+uint32(_consts[152]))
is= *_i32(a,uint32(int32(uint32(cW)>>(uint(cT)%32))&s)+uint32(_consts[153]))
it= *_i32(a,uint32(int32(uint32(cQ)>>(uint(cV)%32))&s)+uint32(_consts[154]))
iu= *_i32(a,uint32(cS&cX<<(uint(cY)%32))+uint32(_consts[155]))
*_i32(a,uint32(cO)+8)=iq^(ir^(is^(it^iu)))
iv= *_i32(a,uint32(b)+12)
iw= *_i32(a,uint32(int32(uint32(cS)>>(uint(cR)%32))&s)+uint32(_consts[152]))
ix= *_i32(a,uint32(int32(uint32(cU)>>(uint(cT)%32))&s)+uint32(_consts[153]))
iy= *_i32(a,uint32(int32(uint32(cW)>>(uint(cV)%32))&s)+uint32(_consts[154]))
iz= *_i32(a,uint32(cQ&cX<<(uint(cY)%32))+uint32(_consts[155]))
*_i32(a,uint32(cO)+12)=iv^(iw^(ix^(iy^iz)))
ki= *_i64(a,uint32(b)+520)
*_i64(a,uint32(l1)+8)=ki
kj= *_i64(a,uint32(b)+512)
*_i64(a,uint32(l1))=kj
iA= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=c7^iA
iB= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=c6^iB
iC= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=c5^iC
iD= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=c4^iD
iE= *_i32(a,uint32(t))
*_i32(a,uint32(t))=c3^iE
iF= *_i32(a,uint32(bq))
*_i32(a,uint32(bq))=c2^iF
iG= *_i32(a,uint32(u))
*_i32(a,uint32(u))=c1^iG
iH= *_i32(a,uint32(br))
*_i32(a,uint32(br))=c0^iH
m.G0=b+544
return
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
