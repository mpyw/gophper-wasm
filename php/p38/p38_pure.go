//go:build !arm64 && !amd64

package p38
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p37"
"unsafe"
)
func Fn6485(m*base.Module,l0 int32)int32{a:=m.M
var e,o,b,p,q,i,r,f,s,t,j,u,v,k,c,g int32
var l,w,x,y,h,z,A,B,C,D,E,F,G,H,n,I int32
var J,d int32
e=0
o=m.G0
b=o-4112
m.G0=b
*_i32(a,uint32(b)+8)=e
*_i64(a,uint32(b))=0
p= *_i32(a,uint32(l0)+20)
if p==e{d=e
goto b
}
q= *_i32(a,uint32(l0)+16)
if q!=0{goto e
}
i=1
f:Fn6483(m,b,i,9272815,4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
if f!=0{goto g
}
h:j= *_i32(a,uint32(l0)+20)
u= *_i32(a,uint32(j)+16)
Fn6484(m,b,j+20,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k=0
c= *_i32(a,uint32(b))
if c==k{d=k
goto b
}
g= *_i32(a,uint32(b)+4)
l=0
w=Fn6486(m,l0,l,l)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto d
}
y= *_i32(a,uint32(l0))
h=Fn11217(m,y,c,g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if 0<h{goto i
}
j:if g<0{goto d
}
if g==h{goto k
}
d:Fn11415(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c:d= -1
b:m.G0=b+4112
return d
e:i=2
goto f
a:return 0
g:s= *_i32(a,uint32(f)+16)
Fn6484(m,b,f+20,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto h
l:d=0
goto b
k:Fn11415(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn6487(m,l0,b,4095,b+4108)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D<0{goto c
}
F=int32(*_u16(a,uint32(b)))
G=int32(*_u8(a,uint32(b)+2))
if F^20267|(G^75)==0{goto l
}
H=int32(*_u8(a,uint32(b)))
if H!=45{goto c
}
n=1
I= *_i32(a,uint32(b)+uint32(_consts[0]))
Fn6488(m,l0,b|n,I-n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
i:A= *_i32(a,uint32(l0)+192)
*_i32(a,uint32(l0)+192)=A+h
goto j
}
func Fn6486(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,Z,aa,ab,r,ac,ad,ae,af,ag,ah,s,ai,aj,b,i int32
var ak,c,al,am,an,ao,ap,aq,ar,t,u,as,v,w,at,x int32
var y,au,z,av,f,A,B,C,aw,ax,ay,az,aA,aB,aC,aD int32
var aE,D,aF,e,E,aG,aH,j,aI,aJ,aK,g,k,aL int32
var F,aM,l,G,H,aN,n,o,aO,aP,h,I,J,K,aQ,L int64
var N,aR,O,aS,P,p,aT,Q,aU,R,S,aV,T,U,V,W int64
var X,Y,d,aW int64
_,_,_,_=ae,am,aG,aJ
q=0
Z=m.G0
aa=m.G4
if Z-aa<65536{goto i
}
ab=m.G0
m.G0=ab-32
if l0==0{goto e
}
r= *_i32(a,uint32(l0))
if r==0{goto e
}
ac= *_i32(a,uint32(l0)+88)
if ac!= -1{goto j
}
e:if l2!=0{g= -1
goto d
}
ad= *(*int32)(unsafe.Add(a,_consts[1]))
ae=Fn11970(m,ad,9048794,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
k= -1
f:aL=m.G0
m.G0=aL+32
return k
i:base.Wasm_trap_unreachable()
for{}
d:k=g
goto f
j: *(*int32)(unsafe.Add(a,_consts[2]))=0
ag=Fn11213(m,r)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{g=q
goto d
}
s=8971549
ai=int32(*_u16(a,uint32(l0)+148))
if ai==1{e=s
goto b
}
aj=int32(*_u8(a,uint32(l0)+93))
if aj!=0{e=s
goto b
}
b=l0+56
*_i64(a,uint32(b)+24)=0
i=8454841
if l1!=0{e=i
goto b
}
ak= *_i32(a,uint32(l0)+48)
if ak==0{e=i
goto b
}
c=q
k:al= *_i32(a,uint32(l0))
if al!=0{goto l
}
m:ao= *_i32(a,uint32(b))
switch ao-1{case 0:goto n
case 1:goto o
case 2:goto p
case 3:goto q
case 4:goto r
case 5:goto s
default:}
F= *_i64(a,uint32(b)+8)
if c==0{goto t
}
l=F
u:G= *_i64(a,uint32(b)+16)
if uint64(G)<uint64(l){goto v
}
H=l
w:d=H
c:if d!=0{goto x
}
y:aw=Fn6491(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{goto g
}
*(*int32)(unsafe.Add(a,_consts[2]))=0
ay= *_i32(a,uint32(l0))
az=Fn11213(m,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{goto g
}
aB=Fn6485(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto z
}
*_i32(a,uint32(l0)+88)=2
aW= *_i64(a,uint32(l0)+128)
if aW==0{goto h
}
aD=Fn6492(m,l0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto h
}
e=8844211
b:E=1
aG=Fn6490(m,l0,E,E)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
j= -1
*_i32(a,uint32(l0)+88)=j
if l2!=0{g=j
goto d
}
aI= *(*int32)(unsafe.Add(a,_consts[1]))
aJ=Fn11970(m,aI,e,0)
a=m.M
aK=m.ExcPending
if aK==0{g=j
goto d
}
a:return 0
A:e=i
goto b
l:am=Fn6490(m,l0,1,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto m
s:W= *_i64(a,uint32(b)+16)
X= *_i64(a,uint32(b)+8)
if uint64(W)<uint64(X){goto B
}
Y=X
C:d=Y
goto c
r:aV= *_i64(a,uint32(b)+8)
T=Fn5992(m,0,aV)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
U= *_i64(a,uint32(b)+16)
if uint64(U)<uint64(T){goto D
}
V=T
E:d=V
goto c
q:Q= *_i64(a,uint32(b)+16)
aU= *_i64(a,uint32(b)+8)
x=10
if uint32(x)<=uint32(c){goto F
}
y=c
G:R=aU<<(uint(base.I64_extend_i32_u(y))%64)
if uint64(Q)<uint64(R){goto H
}
S=R
I:d=S
goto c
p:O= *_i64(a,uint32(b)+16)
aS= *_i64(a,uint32(b)+8)
v=10
if uint32(v)<=uint32(c){goto J
}
w=c
K:P=aS<<(uint(base.I64_extend_i32_u(w))%64)
if uint64(O)<uint64(P){goto L
}
p=P
M:aT=Fn5992(m,0,p)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d=int64(uint64(p)>>1)+int64(uint64(aT)>>1)
goto c
o:K= *_i64(a,uint32(b)+16)
aQ= *_i64(a,uint32(b)+8)
t=10
if uint32(t)<=uint32(c){goto N
}
u=c
O:L=aQ<<(uint(base.I64_extend_i32_u(u))%64)
if uint64(K)<uint64(L){goto P
}
N=L
Q:aR=Fn5992(m,0,N)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d=aR
goto c
n:aN= *_i64(a,uint32(b)+24)
n=aN*3
o= *_i64(a,uint32(b)+8)
if uint64(n)<uint64(o){goto R
}
aP=Fn5992(m,o,n)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
h=aP
S: *_i64(a,uint32(b)+24)=h
I= *_i64(a,uint32(b)+16)
if uint64(I)<uint64(h){goto T
}
J=h
U:d=J
goto c
t:aM=Fn5992(m,0,F)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
l=aM
goto u
v:H=G
goto w
R:aO=Fn5992(m,n,o)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
h=aO
goto S
T:J=I
goto U
N:u=t
goto O
P:N=K
goto Q
J:w=v
goto K
L:p=O
goto M
F:y=x
goto G
H:S=Q
goto I
D:V=U
goto E
B:Y=W
goto C
x:z=base.I32_wrap_i64(d)
av=m.G0
f=av-16
m.G0=f
*_i32(a,uint32(f)+12)=0
A=1000000
B=base.I32_div_u_s(z,A)
*_i64(a,uint32(f))=base.I64_extend_i32_u(B)
*_i32(a,uint32(f)+8)=(z-B*A)*1000
C=Fn37735(m,f)
a=m.M
if C!=0{goto V
}
W:m.G0=f+16
goto y
V: *(*int32)(unsafe.Add(a,_consts[2]))=C
goto W
g:D=c+1
aF= *_i32(a,uint32(l0)+48)
if uint32(D)<uint32(aF){c=D
goto k
}
goto A
z:e=8844244
goto b
h: *_i32(a,uint32(l0)+88)=3
k=0
goto f
}
func Fn6487(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,b,j,k,l,n,o,p,d,e,q,r,s,t,f,u int32
var v,w,x,y,z,A,B,g,h,c int32
_,_,_,_=q,s,u,x
i=m.G0
b=i-32
m.G0=b
j=Fn6486(m,l0,1,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j== -1{c= -1
goto b
}
l= *_i32(a,uint32(l0))
n=Fn11221(m,l,l1,l2,l3)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto d
}
z= *_i32(a,uint32(l0)+196)
A= *_i32(a,uint32(l3))
*_i32(a,uint32(l0)+196)=z+A
B= *_i32(a,uint32(l3))
g=B-2
*_i32(a,uint32(l3))=g
h=0
*_u8(a,uint32(g+l1))=uint8(h)
c=h
b:m.G0=b+32
return c
a:return 0
d:p= *_i32(a,uint32(l0)+8)
d=p+20
e= *_i32(a,uint32(l0)+12)
if e<0{goto e
}
*_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)=d
s=Fn11088(m,l1,l2,9094727,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c:f=1
u=Fn6490(m,l0,f,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[1]))
x=Fn11970(m,w,l1,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c= -1
goto b
e: *_i32(a,uint32(b))=d
q=Fn11088(m,l1,l2,8614345,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
goto c
}
func Fn6491(m*base.Module,l0 int32)int32{a:=m.M
var O,bK,b,bL,bM,bN,bO,z,P,bP,an,bQ,bR,h,A,bS int32
var bT,bU,ao,Q,ap,aq,bV,ar,as,at,bW,au,av,aw,bX,bY int32
var ax,ay,B,bZ,b0,e,b1,b2,R,az,b3,b4,C,b5,b6,b7 int32
var D,b8,aA,b9,ca,cb,cc,aB,cd,aC,aD,aE,ce,cf,E,cg int32
var aF,ch,aG,ci,S,cj,ck,aH,cl,cm,T,cn,q,co,cp,cq int32
var F,cr,cs,ct,U,cu,aI,cv,cw,cx,V,cy,cz,aJ,G,aK int32
var cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP int32
var W,X,r,cQ,g,cR,aL,aM,Y,i,Z,s,aN,aa,aO,aP int32
var H,I,aQ,aR,cS,cT,cU,J,t,ab,aS,aT,aU,cV,aV,aW int32
var aX,aY,aZ,ac,a0,a1,a2,a3,cW,a4,ad,a5,cX,cY,a6,ae int32
var j,af,u,a7,ag,a8,a9,K,L,ba,bb,cZ,bc,k,bd,c0 int32
var c1,c2,c3,be,c4,l,bf,c5,bg,c6,f,c7,c8,ah,c9,v int32
var da,db,dc,dd,bh,de,df,dg,dh,n,c,bi,bj,bk,bl,bm int32
var bn,di,bo,dj,bp,dk,bq,dl,dm,N,w,ai,o,p,br,dn int32
var bs,do,x,dp,bt,dq,y,bu,dr,bv,ds,dt,bw,du,dv,dw int32
var dx,dy,dz,dA,aj,dB,dC,bx,by,dD,dE,dF,ak,dG,dH,dI int32
var d int32
var dJ,dK,bz,bA,dL,dM,bB,bC,bD,bE,dN,dO,dP,dQ,dR,dS int64
var dT,dU,dV,bF,bG,bH,dW,dX,al,am int64
var dY,bI,bJ float64
_,_,_,_,_,_,_,_=bM,bQ,co,cq,c0,da,dE,dH
O=0
bK=m.G0
b=bK-1552
m.G0=b
*_i32(a,uint32(b)+1176)=O
*_i32(a,uint32(b)+132)=O
*_i32(a,uint32(b)+128)=1
bL= *_i32(a,uint32(l0))
if bL!=0{goto r
}
s:bO= *_i32(a,uint32(l0)+8)
z=bO+20
P=Fn38006(m,z,9439340)
a=m.M
if P==0{goto t
}
*_i32(a,uint32(b)+116)=z
*_i32(a,uint32(b)+112)=P-z
bQ=Fn11088(m,b+136,8,8605243,b+112)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
h=P+3
u:A= *_i32(a,uint32(l0)+12)
bS=int32(*_u8(a,uint32(h)))
if bS==47{goto v
}
if A!=0{Q=A
goto k
}
ao=6379
*_i32(a,uint32(l0)+12)=ao
Q=ao
k:ap=58
aq=Fn37989(m,h,ap)
a=m.M
bV=int32(*_u8(a,uint32(aq)))
if bV==ap{goto w
}
ar=0
x:if ar!=0{goto y
}
aw=9094612
z: *_i32(a,uint32(b)+104)=Q
*_i32(a,uint32(b)+100)=h
*_i32(a,uint32(b)+96)=b+136
bX=Fn11088(m,b+144,1024,aw,b+96)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
ax=1
ay=bX
A:B=0
bZ=int32(*_u8(a,uint32(l0)+92))
if bZ!=1{n=B
c=B
goto e
}
dJ=Fn13411(m,9065944,30)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if dJ!=0{goto B
}
bh= *_i32(a,uint32(l0)+96)
if bh!=0{goto C
}
dY= *_f64(a,uint32(l0)+24)
*_f64(a,uint32(b)+8)=dY
*_i32(a,uint32(b))=b+144
dg=Fn13852(m,0,8869215,b)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
n=B
c=dg
e:bI= *_f64(a,uint32(l0)+24)
al=base.I64_trunc_sat_f64_s(bI)
*_i64(a,uint32(b)+1200)=al
bi=base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_sub(bI,base.F64_convert_i64_s(al)),float64(1e+06)))
*_i64(a,uint32(b)+1208)=base.I64_extend_i32_s(bi)
bj=0
if c!=0{goto D
}
bk=bj
E:bl=b+1200
if bi!=0{goto F
}
bm=0
G:if al!=0{goto H
}
bn=bm
I:di= *_i32(a,uint32(l0)+4)
bo=Fn11253(m,b+144,ay,bj,2,bk,bn,di,b+1176,b+132)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
*_i32(a,uint32(l0))=bo
if c!=0{goto J
}
N=bo
K:if N==0{goto L
}
if n!=0{goto M
}
N:if ax!=0{goto O
}
aj=N
P:dB=int32(*_u16(a,uint32(aj)+80))
dC=dB|16
*_u16(a,uint32(aj)+80)=uint16(dC)
bJ= *_f64(a,uint32(l0)+32)
am=base.I64_trunc_sat_f64_s(bJ)
*_i64(a,uint32(b)+1456)=am
bx=base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_sub(bJ,base.F64_convert_i64_s(am)),float64(1e+06)))
*_i64(a,uint32(b)+1464)=base.I64_extend_i32_s(bx)
by=0
if base.B2i32(bx==by)&base.B2i32(am==0)==by{goto Q
}
l:ak=0
dG= *_i32(a,uint32(l0))
dH=Fn11214(m,dG,3,ak,ak)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
*_i32(a,uint32(l0)+88)=1
d=ak
c:m.G0=b+1552
return d
r:bM=Fn6490(m,l0,0,1)
a=m.M
bN=m.ExcPending
if bN==0{goto s
}
a:return 0
t:bP= *_i32(a,uint32(l0)+4)
if bP!=0{goto R
}
an=7365492
S: *_i32(a,uint32(b)+136)=an
h=z
goto u
R:an=7107443
goto S
v:if 0<A{Q=A
goto k
}
*_i32(a,uint32(b)+80)=h
bT=Fn11088(m,b+144,1024,8609701,b+80)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
ax=O
ay=bT
goto A
w:ar=aq
goto x
y:as=91
at=Fn37989(m,h,as)
a=m.M
bW=int32(*_u8(a,uint32(at)))
if bW==as{goto T
}
au=0
U:if au!=0{goto V
}
av=9094984
W:aw=av
goto z
T:au=at
goto U
V:av=9094612
goto W
B:e=Fn6493(m,l0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2= *_i32(a,uint32(e)+8)
if b2!=0{goto X
}
Y:dS=Fn13411(m,8500637,31)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
be=base.I32_wrap_i64(dS)
if be<=0{goto m
}
c4= *_i32(a,uint32(e)+28)
if c4<be{goto m
}
l= *_i32(a,uint32(l0)+176)
if l!=0{goto Z
}
aa:f=Fn11439(m)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
*_i32(a,uint32(f)+16)=24
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
c8=0
*_u8(a,uint32(f)+44)=uint8(c8)
*_i32(a,uint32(l0)+176)=f
dT= *(*int64)(unsafe.Add(a,_consts[3]))
*_i64(a,uint32(f)+20)=dT
dU= *(*int64)(unsafe.Add(a,_consts[4]))
*_i64(a,uint32(f)+28)=dU
dV= *(*int64)(unsafe.Add(a,_consts[5]))
*_i64(a,uint32(f)+36)=dV
d= -1
goto c
X:R= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e+24))=R
if R!=0{goto ab
}
az=0
ac:b3= *_i32(a,uint32(az))
*_i32(a,uint32(l0))=b3
Fn13519(m,e)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
C=0
base.MemoryFill(m,b+1200,C,int32(256))
*_i32(a,uint32(b)+1192)=C
*_i64(a,uint32(b)+1184)=0
b5= *_i32(a,uint32(l0))
b6=Fn11214(m,b5,12,C,C)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6!=0{goto b
}
D= *_i32(a,uint32(l0))
dK=Fn13411(m,8392531,32)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
aA=base.I32_wrap_i64(dK)
if 0<aA{goto ad
}
ae: *_i32(a,uint32(l0)+88)=1
E=0
dM=Fn13411(m,8546145,34)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if dM==0{d=E
goto c
}
aF= *_i32(a,uint32(l0)+20)
if aF!=0{goto af
}
ag:T=b+1536
cn=m.G0
q=cn-16
m.G0=q
if T!=0{goto ah
}
ai:m.G0=q+16
cq=27996320
bE= *(*int64)(unsafe.Add(a,_consts[6]))
*_i64(a,uint32(b- -64))=bE
*(*int64)(unsafe.Add(a,_consts[6]))=bE+1
dN= *_i64(a,uint32(b)+1536)
*_i64(a,uint32(b)+48)=dN
dO= *_i64(a,uint32(b)+1544)
*_i64(a,uint32(b)+56)=dO
F=Fn11088(m,b+1456,64,8426544,b+48)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
Fn6483(m,b+1184,1,9241605,4)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
Fn6484(m,b+1184,b+1456,F)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
U= *_i32(a,uint32(b)+1188)
cu= *_i32(a,uint32(b)+1184)
aI=0
cv=Fn6486(m,l0,aI,aI)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if cv==0{goto aj
}
ak:aJ= *_i32(a,uint32(b)+1184)
if aJ!=0{aK=aJ
goto n
}
o: *_i64(a,uint32(b)+1188)=0
b: *_i32(a,uint32(l0)+88)=0
bd= *_i32(a,uint32(l0))
if bd!=0{goto al
}
am:c2= *_i32(a,uint32(e)+28)
*_i32(a,uint32(e)+28)=c2-1
goto Y
ab:az=R+8
goto ac
ad:bz= *_i64(a,uint32(D)+144)
bA= *_i64(a,uint32(D)+136)
if bA<bz{goto an
}
ao:cb=Fn11115(m,D,536870915,b+1532,1)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb== -1{goto b
}
aB= *_i32(a,uint32(b)+1532)
if aB== -1{goto b
}
*_i32(a,uint32(b)+1540)=12289
*_i32(a,uint32(b)+1536)=aB
dL=Fn13411(m,8453123,32)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
aC=base.I32_wrap_i64(dL)
aD=0
if aD<aC{goto ap
}
aE=aD
aq:ce=Fn14047(m,b+1536,1,aE)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce!=0{goto b
}
goto ae
an:if aA==1{goto b
}
b9=Fn11225(m,D,bz-bA,1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9== -1{goto b
}
goto ao
ap:aE=aC
goto aq
af:ch= *_i32(a,uint32(l0)+16)
if ch!=0{goto ar
}
aG=1
as:Fn6483(m,b+1184,aG,9272815,4)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
S= *_i32(a,uint32(l0)+16)
if S!=0{goto at
}
au:aH= *_i32(a,uint32(l0)+20)
cl= *_i32(a,uint32(aH)+16)
Fn6484(m,b+1184,aH+20,cl)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto ag
ar:aG=2
goto as
at:cj= *_i32(a,uint32(S)+16)
Fn6484(m,b+1184,S+20,cj)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto au
ah: *_i64(a,uint32(q)+8)=0
co=Fn37745(m,0,1000,q+8)
a=m.M
bB= *_i64(a,uint32(q)+8)
bC=1000000000
bD=base.I64_div_u_s(bB,bC)
*_i64(a,uint32(T))=bD
cp=base.I32_div_u_s(base.I32_wrap_i64(bB-bD*bC),int32(1000))
*_i64(a,uint32(T)+8)=base.I64_extend_i32_u(cp)
goto ai
av:if G!=0{goto aw
}
ax: *_i64(a,uint32(b)+1188)=0
cC=Fn6487(m,l0,b+1200,255,b+1180)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if cC<0{goto b
}
if aF!=0{goto ay
}
cO= *_i32(a,uint32(b)+1200)
cP= *_i32(a,uint32(b)+1203)
if cO^1095716397|(cP^1213486401)==0{d=E
goto c
}
az:W=b+1200
X=b+1456
r=0
cQ=m.G0
g=cQ-272
m.G0=g
base.MemoryFill(m,g+16,r,int32(256))
cR=int32(*_u8(a,uint32(l0)+188))
if cR==1{goto aA
}
cU=int32(*_u8(a,uint32(W)))
if cU!=36{k=r
goto d
}
J=b+1201
p:t=J+1
ab=int32(*_i8(a,uint32(J)))
aS=ab&255
if aS==32{J=t
goto p
}
if 4294967290<uint32(ab-14){J=t
goto p
}
aT=1
switch aS-43{case 0:aU=aT
goto q
default:case 2:goto aB
}
aV=t-1
aW=ab
aX=aT
aC:aY=0
aZ=aW-48
if uint32(aZ)<=9{goto aD
}
ad=aY
aE:if aX!=0{goto aF
}
a5=ad
aG:if a5!=F{k=r
goto d
}
cX=Fn6487(m,l0,g+16,255,g+12)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX!=0{k=r
goto d
}
if F==0{goto aH
}
a6=int32(*_u8(a,uint32(g+16)))
if a6==0{goto aI
}
ae=g+17
j=X
af=F-1
u=a6
aJ:a7=int32(*_u8(a,uint32(j)))
if u!=a7{K=j
L=u
goto f
}
if a7==0{K=j
L=u
goto f
}
if af==0{K=j
L=u
goto f
}
ag=1
a8=j+ag
a9=int32(*_u8(a,uint32(ae)))
if a9!=0{ae=ae+ag
j=a8
af=af-ag
u=a9
goto aJ
}
K=a8
L=0
f:ba=K
bb=L
aK:cZ=int32(*_u8(a,uint32(ba)))
bc=bb-cZ
aL:k=base.B2i32(bc==0)
d:m.G0=g+272
if k!=0{d=E
goto c
}
goto b
n:Fn11415(m,aK)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
*_i32(a,uint32(b)+1184)=0
goto o
aM:G= *_i32(a,uint32(b)+1184)
if 0<=U{goto av
}
if G==0{goto o
}
aK=G
goto n
aj:cx= *_i32(a,uint32(l0))
V=Fn11217(m,cx,cu,U)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if 0<V{goto aN
}
aO:if V==U{goto aM
}
goto ak
aN:cz= *_i32(a,uint32(l0)+192)
*_i32(a,uint32(l0)+192)=cz+V
goto aO
aw:Fn11415(m,G)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
*_i32(a,uint32(b)+1184)=0
goto ax
ay:cE=int32(*_u16(a,uint32(b)+1200))
cF=int32(*_u8(a,uint32(b)+1202))
if cE^20267|(cF^75)!=0{goto aP
}
aQ:cG=Fn6487(m,l0,b+1200,255,b+1180)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if cG<0{goto b
}
*_i32(a,uint32(l0)+88)=2
goto az
aR:cI= *_i32(a,uint32(b)+1200)
cJ= *_i32(a,uint32(b)+1203)
if cI^1095716397|(cJ^1213486401)!=0{goto b
}
cK=Fn6487(m,l0,b+1200,255,b+1180)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if cK<0{goto b
}
cM= *_i32(a,uint32(b)+1200)
cN= *_i32(a,uint32(b)+1203)
if cM^1095716397|(cN^1213486401)!=0{goto b
}
d=E
goto c
aP:dP= *_i64(a,uint32(b)+1200)
dQ= *_i64(a,uint32(b)+1208)
dR= *_i64(a,uint32(b)+1213)
if dP^7596520477566321965|(dQ^8389754700977958501)|(dR^5211884406980243045)!=0{goto aR
}
goto aQ
aA:aL=9007792
aM=int32(*_u8(a,uint32(W)))
if aM==0{goto aS
}
Y=b+1201
i=aL
Z=19
s=aM
aT:aN=int32(*_u8(a,uint32(i)))
if s!=aN{H=i
I=s
goto g
}
if aN==0{H=i
I=s
goto g
}
if Z==0{H=i
I=s
goto g
}
aa=1
aO=i+aa
aP=int32(*_u8(a,uint32(Y)))
if aP!=0{Y=Y+aa
i=aO
Z=Z-aa
s=aP
goto aT
}
H=aO
I=0
g:aQ=H
aR=I
aU:cS=int32(*_u8(a,uint32(aQ)))
if aR-cS!=0{k=r
goto d
}
cT=Fn38006(m,W,X)
a=m.M
k=base.B2i32(cT!=0)
goto d
aS:aQ=aL
aR=0
goto aU
q:cV=int32(*_i8(a,uint32(t)))
aV=t
aW=cV
aX=aU
goto aC
aB:aU=0
goto q
aD:ac=aV+1
a0=aZ
a1=aY
aV:a2=10
a3=a1*a2-a0
cW=int32(*_i8(a,uint32(ac)))
a4=cW-48
if uint32(a4)<uint32(a2){ac=ac+1
a0=a4
a1=a3
goto aV
}
ad=a3
goto aE
aF:a5=0-ad
goto aG
aH:bc=0
goto aL
aI:ba=X
bb=0
goto aK
al:c0=Fn11207(m,bd,19)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
*_i32(a,uint32(l0))=0
goto am
m:ah=b+1200
c9=m.G0
v=c9-16
m.G0=v
if ah!=0{goto aW
}
aX:m.G0=v+16
dW= *_i64(a,uint32(b)+1200)
*_i64(a,uint32(b)+32)=dW
dX= *_i64(a,uint32(b)+1208)
*_i64(a,uint32(b)+40)=dX
dc=Fn13852(m,0,9010601,b+32)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
n=e
c=dc
goto e
Z:bf= *_i32(a,uint32(l)+4)
if bf&64!=0{goto h
}
c5= *_i32(a,uint32(l))
bg=c5-1
*_i32(a,uint32(l))=bg
if bg!=0{goto h
}
if bf&128!=0{goto aY
}
Fn11415(m,l)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
h: *_i32(a,uint32(l0)+176)=0
goto aa
aY:Fn38023(m,l)
a=m.M
goto h
aW: *_i64(a,uint32(v)+8)=0
da=Fn37745(m,0,1000,v+8)
a=m.M
bF= *_i64(a,uint32(v)+8)
bG=1000000000
bH=base.I64_div_u_s(bF,bG)
*_i64(a,uint32(ah))=bH
db=base.I32_div_u_s(base.I32_wrap_i64(bF-bH*bG),int32(1000))
*_i64(a,uint32(ah)+8)=base.I64_extend_i32_u(db)
goto aX
C: *_i32(a,uint32(b)+20)=bh+20
*_i32(a,uint32(b)+16)=b+144
de=Fn13852(m,0,8608410,b+16)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
n=B
c=de
goto e
D:bk=c+20
goto E
F:bm=bl
goto G
H:bn=bl
goto I
J:bp= *_i32(a,uint32(c)+4)
if bp&64!=0{goto i
}
dk= *_i32(a,uint32(c))
bq=dk-1
*_i32(a,uint32(c))=bq
if bq!=0{goto i
}
if bp&128!=0{goto aZ
}
Fn11415(m,c)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
i:dm= *_i32(a,uint32(l0))
N=dm
goto K
aZ:Fn38023(m,c)
a=m.M
goto i
L:w= -1
ai= *_i32(a,uint32(b)+1176)
if ai==0{d=w
goto c
}
o= *_i32(a,uint32(ai)+16)
p= *_i32(a,uint32(l0)+176)
if p!=0{goto a0
}
a1:if 0<o{goto a2
}
a3:y= *_i32(a,uint32(b)+1176)
bu= *_i32(a,uint32(y)+4)
if bu&64!=0{d=w
goto c
}
dr= *_i32(a,uint32(y))
bv=dr-1
*_i32(a,uint32(y))=bv
if bv!=0{d=w
goto c
}
if bu&128!=0{goto a4
}
Fn11415(m,y)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
d=w
goto c
a0:br= *_i32(a,uint32(p)+4)
if br&64!=0{goto j
}
dn= *_i32(a,uint32(p))
bs=dn-1
*_i32(a,uint32(p))=bs
if bs!=0{goto j
}
if br&128!=0{goto a5
}
Fn11415(m,p)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
j: *_i32(a,uint32(l0)+176)=0
goto a1
a5:Fn38023(m,p)
a=m.M
goto j
a2:x=Fn11462(m,(o+28)&-8)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
*_i32(a,uint32(x)+16)=o
*_i64(a,uint32(x)+8)=0
*_i64(a,uint32(x))=94489280513
bt=x+20
if o!=0{goto a6
}
a7: *_i32(a,uint32(l0)+176)=x
dq=0
*_u8(a,uint32(o+bt))=uint8(dq)
goto a3
a6:base.MemoryCopy(m,bt,ai+20,o)
goto a7
a4:Fn38023(m,y)
a=m.M
d=w
goto c
M:dt= *_i32(a,uint32(n)+28)
*_i32(a,uint32(n)+28)=dt+1
goto N
O:bw= *_i32(a,uint32(N)+4)
du= *_i32(a,uint32(bw))
dv=Fn14030(m,du,6,1,b+128,4)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
*_i32(a,uint32(b)+132)=dv
dx= *_i32(a,uint32(bw))
dy=Fn14030(m,dx,2147483647,9,l0+187,1)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
*_i32(a,uint32(b)+132)=dy
dA= *_i32(a,uint32(l0))
aj=dA
goto P
Q:dD= *_i32(a,uint32(l0))
dE=Fn11214(m,dD,4,0,b+1456)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
goto l
goto l
}
func Fn6492(m*base.Module,l0 int32)int32{a:=m.M
var v,b,w,l,x,e,y,f,z,A,n,g,B,h,C,i int32
var D,o,E,F,G,j,H,I,J,K,L,N,O,P,Q,R int32
var S,p,T,U,q int32
var k,c,r,s,d,t,u int64
v=m.G0
b=v-4128
m.G0=b
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
Fn6483(m,b,1,9196863,6)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
l=b+47
k= *_i64(a,uint32(l0)+128)
if k<0{goto d
}
A=0
*_u8(a,uint32(b)+47)=uint8(A)
n=l
d=k
e:g=n-1
t=10
u=base.I64_div_u_s(d,t)
B=base.I32_wrap_i64(d-u*t)|48
*_u8(a,uint32(g))=uint8(B)
if 9<uint64(d){n=g
d=u
goto e
}
h=g
f:Fn6484(m,b,h,l-h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i= *_i32(a,uint32(b)+4)
D= *_i32(a,uint32(b))
o=0
E=Fn6486(m,l0,o,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto c
}
G= *_i32(a,uint32(l0))
j=Fn11217(m,G,D,i)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if 0<j{goto g
}
h:if i<0{goto c
}
if i==j{goto i
}
c:J= *_i32(a,uint32(b))
Fn11415(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:q= -1
j:m.G0=b+4128
return q
a:return 0
d:x=0
*_u8(a,uint32(b)+47)=uint8(x)
e=b+46
c=0-k
k:r=10
s=base.I64_div_u_s(c,r)
y=base.I32_wrap_i64(c-s*r)|48
*_u8(a,uint32(e))=uint8(y)
f=e-1
if 9<uint64(c){e=f
c=s
goto k
}
z=45
*_u8(a,uint32(f))=uint8(z)
h=f
goto f
l:q=0
goto j
i:L= *_i32(a,uint32(b))
Fn11415(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn6487(m,l0,b+16,4095,b+4124)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O<0{goto b
}
Q=int32(*_u16(a,uint32(b)+16))
R=int32(*_u8(a,uint32(b)+18))
if Q^20267|(R^75)==0{goto l
}
S=int32(*_u8(a,uint32(b)+16))
if S!=45{goto b
}
p=1
T= *_i32(a,uint32(b)+uint32(_consts[7]))
Fn6488(m,l0,b+16|p,T-p)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
g:I= *_i32(a,uint32(l0)+192)
*_i32(a,uint32(l0)+192)=I+j
goto h
}
func Fn11900(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,mC,mD,mE,b,q,ft,mF,mG,mH,mI,mJ,mK,mL,mM,mN int32
var mO,mP,fu,mQ,mR,mS,mT,mU,mV,e,Y,mW,mX,mY,mZ,m0 int32
var m1,m2,m3,cp,m4,br,m5,cq,m6,m7,m8,fv,m9,na,fw,nb int32
var nc,fx,nd,fy,fz,cr,cs,fA,ne,fB,nf,fC,ct,fD,cu,fE int32
var ng,nh,ni,fF,ap,nj,Z,nk,cv,nl,nm,fG,cw,fH,nn,fI int32
var fJ,no,fK,np,nq,aa,cx,nr,fL,cy,fM,bs,bt,fN,ns,nt int32
var fO,cz,fP,cA,bu,x,nu,nv,cB,bv,fQ,bw,fR,fS,nw,nx int32
var fT,cC,fU,ny,fV,fW,nz,cD,fX,nA,cE,nB,nC,fY,nD,nE int32
var fZ,f0,bx,by,bz,aq,ab,ar,aM,cF,cG,nF,nG,f1,nH,f2 int32
var as,nI,f3,f4,nJ,nK,aN,bA,cH,nL,nM,f5,nN,f6,aO,nO int32
var f7,nP,nQ,nR,nS,nT,nU,nV,f8,f9,R,ga,nW,cI,gb,aP int32
var cJ,gc,gd,ge,cK,nX,gf,nY,nZ,n0,gg,gh,n1,n2,bB,n3 int32
var n4,n5,cL,cM,gi,n6,gj,n7,gk,n8,n9,oa,c,ob,gl,cN int32
var oc,gm,cO,gn,bC,bD,gp,od,oe,gq,cP,gr,cQ,aQ,o,S int32
var of,og,oh,oi,oj,gs,ok,gt,ol,om,on,gu,oo,op,oq,or int32
var os,ot,i,A,ou,ov,aR,cR,gv,ow,gw,gx,p,ox,gy,oy int32
var oz,oA,gz,oB,oC,oD,oE,oF,cS,bE,oG,oH,gA,oI,oJ,gB int32
var oK,oL,r,oM,gC,oN,oO,oP,gD,oQ,oR,gE,oS,oT,oU,oV int32
var oW,oX,oY,oZ,o0,o1,o2,o3,gF,o4,o5,o6,o7,o8,o9,pa int32
var pb,pc,at,pd,pe,pf,gG,pg,ph,gH,pi,pj,gI,pk,pl,gJ int32
var pm,pn,po,pp,gK,pq,pr,ps,pt,pu,pv,pw,gL,px,py,pz int32
var pA,pB,aS,aT,pC,cT,pD,gM,pE,aU,pF,pG,pH,pI,j,bF int32
var bG,cU,bH,pJ,gN,cV,cW,bI,pK,gO,cX,pL,pM,gP,pN,cY int32
var gQ,pO,pP,pQ,pR,gR,pS,pT,pU,gS,cZ,pV,pW,pX,gT,pY int32
var pZ,gU,gV,ac,gW,gX,gY,gZ,p0,g0,bJ,p1,bK,p2,p3,p4 int32
var p5,p6,aV,g1,g2,g3,p7,I,c0,p8,p9,qa,c1,qb,bL,qc int32
var qd,au,qe,qf,qg,qh,B,qi,qj,g4,g5,c2,c3,g6,qk,g7 int32
var ql,g8,c4,g9,c5,c6,c7,ha,qm,hb,hc,bM,qn,qo,qp,qq int32
var qr,qs,qt,qu,hd,qv,qw,he,qx,qy,hf,qz,qA,qB,hg,qC int32
var qD,qE,hh,qF,qG,hi,qH,qI,aW,c8,c9,qJ,qK,hj,qL,hk int32
var bN,qM,aX,da,db,qN,qO,hl,qP,hm,J,qQ,hn,ho,hp,qR int32
var hq,hr,qS,qT,av,hs,qU,qV,qW,dc,dd,de,qX,qY,ht,qZ int32
var q0,hu,hv,q1,hw,q2,aY,df,dg,q3,q4,hx,q5,hy,T,q6 int32
var hz,hA,hB,q7,hC,hD,dh,q8,q9,g,U,ra,di,hE,rb,rc int32
var hF,rd,re,rf,V,rg,rh,ri,rj,rk,hG,rl,hH,rm,rn,hI int32
var ro,rp,rq,rr,bO,hJ,rs,rt,ru,ad,hK,aZ,rv,rw,hL,bP int32
var rx,a0,hM,ry,rz,rA,rB,rC,rD,hN,rE,a1,hO,rF,bQ,rG int32
var rH,a2,rI,rJ,rK,hP,rL,rM,hQ,rN,rO,rP,rQ,hR,rR,rS int32
var rT,rU,rV,rW,K,rX,hS,hT,bR,rY,bS,rZ,r0,r1,r2,r3 int32
var r4,a3,L,C,D,hU,dj,r5,hV,dk,dl,dm,hW,hX,hY,dn int32
var hZ,do,r6,r7,r8,r9,h0,sa,sb,h1,sc,sd,se,sf,sg,h2 int32
var sh,aw,h3,a4,dp,dq,si,sj,h4,sk,h5,ae,sl,dr,h6,h7 int32
var h8,sm,sn,so,h9,sp,sq,ia,sr,ss,bT,st,su,a5,ds,dt int32
var sv,sw,ib,sx,ic,af,sy,du,id,ie,ig,sz,dv,sA,sB,sC int32
var ax,sD,sE,sF,ih,sG,sH,ii,sI,sJ,ij,sK,ik,il,ay,sL int32
var sM,dw,dx,sN,sO,im,sP,in,ag,sQ,dy,io,ip,iq,sR,bU int32
var ir,az,sS,sT,dz,dA,sU,sV,is,sW,it,ah,sX,dB,iu,iv int32
var iw,sY,bV,sZ,ai,aj,s0,s1,s2,dC,s3,bW,s4,s5,s6,s7 int32
var s8,s9,ta,tb,tc,N,td,te,ix,tf,tg,iy,iz,dD,dE,iA int32
var th,iB,ti,iC,dF,iD,dG,tj,tk,tl,bX,tm,tn,to,tp,iE int32
var dH,tq,tr,iF,iG,ts,s,tt,E,tu,tv,tw,iH,tx,ty,tz int32
var tA,iI,tB,tC,tD,tE,iJ,tF,tG,tH,tI,tJ,tK,tL,tM,l int32
var tN,tO,iK,aA,tP,tQ,iL,tR,tS,tT,tU,tV,tW,dI,tX,tY int32
var tZ,t0,t1,t2,t3,t4,t5,iM,t6,t7,t8,t9,iN,ua,ub,uc int32
var ud,a6,ue,dJ,uf,iO,dK,dL,dM,iP,iQ,iR,dN,iS,dO,ug int32
var aB,uh,ui,uj,iT,uk,ul,iU,um,un,iV,uo,up,d,bY,uq int32
var ur,us,t,iW,ut,iX,iY,uu,iZ,i0,dP,i1,i2,i3,uv,uw int32
var i4,i5,i6,ux,dQ,uy,uz,aC,i7,i8,i9,dR,ja,uA,uB,uC int32
var a7,dS,jb,uD,jc,uE,uF,uG,bZ,jd,je,uH,jf,uI,jg,b0 int32
var uJ,uK,jh,uL,uM,ji,uN,uO,uP,jj,uQ,uR,uS,uT,uU,uV int32
var jk,uW,aD,uX,uY,uZ,u0,u1,u2,u3,u4,jl,u5,u6,jm,jn int32
var u7,u8,u9,dT,va,vb,vc,jo,vd,ve,vf,jp,vg,jq,vh,jr int32
var vi,vj,b1,js,vk,jt,vl,vm,dU,vn,ju,vo,vp,vq,dV,vr int32
var jv,vs,jw,vt,vu,vv,vw,jx,dW,vx,jy,dX,vy,jz,dY,jA int32
var b2,b3,jB,vz,vA,jC,dZ,jD,d0,d1,vB,vC,vD,vE,vF,vG int32
var a8,d2,d3,vH,vI,jE,vJ,jF,ak,vK,jG,jH,jI,vL,vM,vN int32
var jJ,vO,vP,vQ,vR,vS,jK,jL,vT,vU,jM,vV,vW,jN,d4,vX int32
var jO,vY,vZ,v0,jP,jQ,v1,v2,v3,d5,v4,v5,v6,v7,v8,v9 int32
var wa,wb,wc,aE,jR,wd,we,wf,wg,wh,wi,wj,wk,wl,wm,d6 int32
var wn,wo,wp,wq,wr,jS,ws,jT,jU,wt,wu,wv,jV,a9,d7,d8 int32
var ww,wx,jW,wy,jX,d9,ba,wz,wA,jY,wB,jZ,j0,wC,wD,wE int32
var wF,ea,wG,wH,wI,wJ,b4,wK,wL,wM,j1,wN,wO,wP,j2,wQ int32
var wR,y,wS,f,wT,wU,eb,b5,j3,b6,j4,j5,wV,wW,j6,ec int32
var j7,wX,wY,wZ,j8,j9,ka,u,w0,w1,w2,kb,bb,w3,w4,kc int32
var ed,kd,w5,ke,kf,w6,w7,w8,w9,xa,xb,xc,xd,xe,kg,W int32
var xf,xg,xh,xi,xj,xk,xl,xm,xn,kh,xo,b7,xp,ee,xq,xr int32
var xs,xt,xu,xv,xw,xx,xy,xz,xA,xB,xC,xD,xE,xF,bc,xG int32
var bd,ef,eg,xH,xI,ki,xJ,kj,al,xK,kk,xL,kl,xM,km,be int32
var bf,eh,kn,ko,kp,ei,xN,kq,xO,xP,xQ,kr,xR,xS,xT,ks int32
var kt,xU,xV,b8,xW,xX,xY,ej,ek,ku,xZ,kv,x0,x1,x2,x3 int32
var x4,aF,O,F,x5,x6,el,x7,x8,b9,x9,ya,yb,yc,yd,ye int32
var kw,yf,kx,yg,ky,yh,kz,yi,z,kA,yj,kB,yk,kC,kD,yl int32
var bg,ym,yn,yo,yp,P,kE,aG,yq,ca,kF,em,en,kG,yr,kH int32
var ys,kI,eo,kJ,ep,yt,kK,eq,er,kL,yu,kM,yv,kN,es,kO int32
var et,kP,bh,kQ,yw,yx,yy,eu,ev,ew,ex,ey,kR,kS,kT,ez int32
var kU,eA,kV,bi,eB,eC,yz,yA,kW,yB,kX,aH,yC,yD,bj,bk int32
var eD,kY,kZ,k0,eE,yE,k1,yF,k2,yG,yH,yI,yJ,yK,yL,k3 int32
var yM,k4,k5,eF,eG,k6,yN,k7,yO,k8,eH,k9,eI,yP,yQ,bl int32
var eJ,eK,yR,yS,la,yT,lb,h,yU,yV,lc,yW,yX,yY,yZ,y0 int32
var ld,le,y1,lf,lg,y2,y3,y4,y5,y6,lh,li,k,y7,y8,lj int32
var y9,za,zb,Q,eL,zc,lk,eM,ll,cb,cc,lm,zd,ze,ln,eN int32
var lo,eO,cd,lp,ce,bm,zf,zg,zh,lq,lr,zi,am,ls,lt,lu int32
var eP,eQ,lv,zj,lw,zk,lx,eR,ly,eS,zl,eT,eU,zm,lz,zn int32
var zo,eV,lA,lB,zp,cf,cg,lC,zq,zr,an,eW,zs,lD,eX,lE int32
var ch,ci,lF,zt,zu,lG,eY,lH,eZ,cj,bn,lI,lJ,aI,zv,zw int32
var lK,lL,e0,e1,lM,e2,lN,lO,e3,aJ,v,zx,lP,zy,zz,zA int32
var zB,zC,zD,zE,lQ,zF,zG,zH,lR,zI,lS,zJ,zK,e4,lT,zL int32
var lU,zM,zN,zO,zP,ck,zQ,aK,e5,e6,zR,zS,e7,zT,e8,e9 int32
var zU,lV,fa,fb,fc,lW,lX,lY,fd,lZ,fe,ff,l4,l5,zV,l6 int32
var l7,zW,zX,zY,zZ,z0,z1,z2,z3,z4,z5,l8,cl,z6,z7,z8 int32
var z9,Aa,l9,Ab,ma,Ac,Ad,Ae,Af,Ag,mb,Ah,Ai,Aj,Ak,Al int32
var mc,X,Am,md,An,Ao,Ap,Aq,Ar,me,mf,As,bo,At,Au,mg int32
var fg,fh,Av,mh,Aw,Ax,fi,mi,mj,Ay,Az,AA,ao,fj,AB,mk int32
var fk,ml,cm,cn,mm,AC,AD,mn,fl,mo,fm,co,mp,AE,mq,aL int32
var AF,mr,AG,AH,AI,AJ,AK,AL,AM,AN,ms,AO,AP,AQ,mt,mu int32
var AR,bp,bq,AS,AT,AU,AV,AW,AX,w,G,H,AY int32
var mv,AZ,A0,fn,A1,A2,mw,A3,A4,fo,A5,A6,A7,A8,A9,Ba int64
var Bb,Bc,Bd,Be,Bf,Bg,Bh,Bi,Bj,Bk,Bl,Bm,Bn,Bo,Bp,Bq int64
var Br,Bs,Bt,Bu,Bv,Bw,Bx,By,Bz,BA,BB,BC,mx,BD,BE,BF int64
var BG,BH,BI,BJ,BK,BL,BM,BN,BO,my,BP,BQ,fp,BR,BS,BT int64
var BU,BV,BW,BX,BY,mz,BZ,B0,fq,B1,mA,B2,B3,fr,B4,mB int64
var B5,B6,fs,B7 int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=mL,nD,nJ,nT,oK,qH,rA,rC,rL,sr,sI,tm,tD,tX,t4,t6
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=t8,ua,um,uT,u5,vB,vO,vQ,vS,vT,v1,v4,v9,wj,wA,wE
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=wI,wK,wN,wQ,xd,xm,x1,yw,zz,zN,zW,Ae,AZ,A3,BP,BZ
_,_=B2,B5
n=0
mC=m.G0
mD=m.G4
if mC-mD<65536{goto bB
}
mE=m.G0
b=mE-128
m.G0=b
q=int32(*_u16(a,uint32(l1)))
if q&65534==64{goto bC
}
ft=4
bD:mF= *_i32(a,uint32(l1+ft))
*(*int32)(unsafe.Add(a,_consts[8]))=mF
mG= *(*int32)(unsafe.Add(a,_consts[9]))
if mG!=0{goto bE
}
if 767<q{goto bF
}
switch q-512{case 0:goto ai
case 1,2:goto aj
case 3:goto ak
case 4:goto bG
case 5,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37:goto n
case 6:goto al
case 7:goto am
case 38:goto bH
default:}
if q==67{goto an
}
if q!=256{goto n
}
bI:mI=Fn11911(m,l0,l1,l2,0)
a=m.M
mJ=m.ExcPending
if mJ!=0{goto a
}
G=mI
H=b
i:m.G0=H+128
return G
bB:base.Wasm_trap_unreachable()
for{}
bC:ft=20
goto bD
o:Fn11863(m)
a=m.M
AY=m.ExcPending
if AY!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:G=0
H=w
goto i
n:if 5<uint32(l2){goto ao
}
if int32(1)<<(uint(l2)%32)&38==0{goto ao
}
Fn13872(m,64,8449593,0)
a=m.M
AT=m.ExcPending
if AT!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
s:Fn13803(m,bq)
a=m.M
AS=m.ExcPending
if AS!=0{goto a
}
w=bp
goto c
ap:Fn11415(m,c)
a=m.M
AR=m.ExcPending
if AR!=0{goto a
}
bp=mt
bq=mu
goto s
p:AM=int32(*_u8(a,uint32(c)+4))
if AM&64!=0{goto aq
}
AN= *_i32(a,uint32(c))
ms=AN-1
*_i32(a,uint32(c))=ms
if ms!=0{goto aq
}
Fn11415(m,c)
a=m.M
AO=m.ExcPending
if AO!=0{goto a
}
aq:AP= *_i32(a,uint32(l1)+4)
Fn11916(m,l0,b+96,e,AP,l2)
a=m.M
AQ=m.ExcPending
if AQ!=0{goto a
}
w=b
goto c
bJ:zP= *_i32(a,uint32(l1)+16)
ck= *_i32(a,uint32(l1)+12)
zQ= *(*int32)(unsafe.Add(a,_consts[10]))
aK= *_i32(a,uint32(l1)+8)
e5=int32(*_u16(a,uint32(aK)))
if uint32(e5-512)<4{goto ar
}
if uint32(e5-768)<3{goto ar
}
if e5!=256{goto q
}
e6= *_i32(a,uint32(aK)+8)
zR=int32(*_u16(a,uint32(e6)))
if zR!=64{goto q
}
zS=int32(*_u8(a,uint32(e6)+16))
if zS!=6{goto q
}
e7= *_i32(a,uint32(e6)+8)
zT= *(*int32)(unsafe.Add(a,_consts[11]))
e8= *_i32(a,uint32(zT)+88)
if e7!=e8{goto bK
}
bL:ff=28088668
bM:l4= *_i32(a,uint32(ff)+4)
l5= *_i32(a,uint32(l4)+4)
if l5&16!=0{goto as
}
zV= *_i32(a,uint32(l4)+12)
if zV!=0{goto bN
}
if l5&4194304==0{goto as
}
l6= *_i32(a,uint32(ff))
if l6!=0{ff=l6
goto bM
}
as:l7=0
zW=Fn11887(m,b+96,184,l7,l7)
a=m.M
zX=m.ExcPending
if zX!=0{goto a
}
bO:mb= *(*int32)(unsafe.Add(a,_consts[12]))
Ah= *_i32(a,uint32(mb)+4)
*_i32(a,uint32(mb)+4)=Ah|131072
at:Ai= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(b)<=uint32(Ai){goto o
}
Aj= *(*int32)(unsafe.Add(a,_consts[10]))
Fn11891(m,b+72,ck)
a=m.M
Ak=m.ExcPending
if Ak!=0{goto a
}
Fn11892(m,Aj,b+72,ck)
a=m.M
Al=m.ExcPending
if Al!=0{goto a
}
mc=0
X=Fn11847(m,mc,112,b+96,mc)
a=m.M
Am=m.ExcPending
if Am!=0{goto a
}
md=int32(*_u8(a,uint32(b)+72))
if md==1{goto bP
}
*_u8(a,uint32(X)+26)=uint8(md)
As= *_i32(a,uint32(b)+80)
*_i32(a,uint32(X)+8)=As
bQ:bo=0
At=int32(*_u8(a,uint32(X)+25))
if At!=0{aL=bo
goto t
}
Au=int32(*_u8(a,uint32(X)+26))
if Au!=1{aL=bo
goto t
}
mg= *(*int32)(unsafe.Add(a,_consts[14]))
if mg==0{aL=bo
goto t
}
fg=0
fh= *(*int32)(unsafe.Add(a,_consts[12]))
if fh==fg{fi=fg
goto au
}
Av=int32(*_u8(a,uint32(fh)+6))
if Av&64!=0{fi=fg
goto au
}
mh= *(*int32)(unsafe.Add(a,_consts[14]))
if mh==0{goto bR
}
Ax=int32(*_u8(a,uint32(mh)+16))
fi=base.B2i32(Ax&2==0)
au:mi=fi
bS:if mi==0{aL=bo
goto t
}
mj=mg+48
Ay= *(*int32)(unsafe.Add(a,_consts[12]))
Az= *_i32(a,uint32(Ay)+124)
AA= *_i32(a,uint32(X)+8)
ao= *_i32(a,uint32(Az+AA<<4)+16)
mB= *_i64(a,uint32(ao)+8)
if mB==0{goto bT
}
fs=mB
bU:fj= *_i32(a,uint32(mj)+16)
AB= *_i32(a,uint32(mj)+12)
mk= *_i32(a,uint32(fj+(AB|base.I32_wrap_i64(fs))<<2))
if mk== -1{goto bV
}
fk=mk+fj
ml= *_i32(a,uint32(fk)+24)
if ml==ao{fm=fk
goto av
}
cm=fk
cn=ml
bW:B7= *_i64(a,uint32(cm)+16)
if B7!=fs{goto F
}
if cn==0{goto F
}
mm= *_i32(a,uint32(cn)+16)
AC= *_i32(a,uint32(ao)+16)
if mm!=AC{goto F
}
AD=Fn37983(m,cn+20,ao+20,mm)
a=m.M
if AD==0{fm=cm
goto av
}
F:mn= *_i32(a,uint32(cm)+12)
if mn== -1{goto bX
}
fl=mn+fj
mo= *_i32(a,uint32(fl)+24)
if mo!=ao{cm=fl
cn=mo
goto bW
}
fm=fl
av:co=fm
aw:if co==0{aL=bo
goto t
}
mp= *_i32(a,uint32(co))
AE=int32(*_u8(a,uint32(mp)+4))
if AE&36!=0{goto bY
}
mq=0
bZ:aL=mq
t:AF=int32(*_u16(a,uint32(ck)))
if AF&65534==64{goto b0
}
mr=4
b1:AG= *_i32(a,uint32(ck+mr))
AH=Fn11918(m,l0,zP,aL,AG,l2)
a=m.M
AI=m.ExcPending
if AI!=0{goto a
}
if AH==0{w=b
goto c
}
AJ= *(*int32)(unsafe.Add(a,_consts[10]))
if zQ==AJ{w=b
goto c
}
Fn13872(m,64,8734013,0)
a=m.M
AK=m.ExcPending
if AK!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b2:x4= *_i32(a,uint32(l1)+16)
aF= *_i32(a,uint32(l1)+12)
O= *_i32(a,uint32(l1)+8)
F=0
x5=int32(*_u16(a,uint32(O)))
if x5!=515{z=F
goto g
}
x6=int32(*_u8(a,uint32(O)+2))
if x6&1!=0{z=F
goto g
}
el= *_i32(a,uint32(O)+8)
x7=int32(*_u16(a,uint32(el)))
if x7!=64{z=F
goto g
}
x8=int32(*_u8(a,uint32(el)+16))
if x8!=6{z=F
goto g
}
b9= *_i32(a,uint32(l1)+12)
x9= *_i32(a,uint32(el)+8)
ya=Fn11838(m,x9)
a=m.M
if ya!=2{z=F
goto g
}
yb= *_i32(a,uint32(O)+12)
yc=int32(*_u16(a,uint32(yb)))
if yc!=64{z=F
goto g
}
yd=int32(*_u16(a,uint32(b9)))
if yd!=64{z=F
goto g
}
ye=int32(*_u8(a,uint32(b9)+16))
if ye!=6{z=F
goto g
}
kw= *_i32(a,uint32(b9)+8)
yf= *_i32(a,uint32(kw)+16)
if yf!=3{z=F
goto g
}
kx=3
yg=Fn13678(m,kw+20,kx,8515688,kx)
a=m.M
if yg==0{goto b3
}
ky= *_i32(a,uint32(b9)+8)
yh= *_i32(a,uint32(ky)+16)
if yh!=3{z=F
goto g
}
kz=3
yi=Fn13678(m,ky+20,kz,8510381,kz)
a=m.M
z=base.B2i32(yi==0)
g:kA=z
b4:if kA!=0{goto b5
}
k2=int32(*_u16(a,uint32(O)))
if base.B2i32(4<=uint32(k2-512))&base.B2i32(2<uint32(k2-768))==0{goto b6
}
b7:Fn11909(m,b+96,O,512)
a=m.M
yI=m.ExcPending
if yI!=0{goto a
}
Fn11875(m,b+72,aF)
a=m.M
yJ=m.ExcPending
if yJ!=0{goto a
}
yK=int32(*_u8(a,uint32(b)+72))
if yK!=1{goto G
}
yL=int32(*_u8(a,uint32(b)+88))
if yL!=6{goto b8
}
k3= *_i32(a,uint32(b)+80)
yM= *_i32(a,uint32(k3)+16)
if yM!=11{goto G
}
k4=k3+20
k5=8517445
if k4==k5{goto b9
}
eF=k4
eG=k5
k6=11
ca:yN=int32(*_u8(a,uint32(eF)))
k7=int32(*_u8(a,uint32(yN)+uint32(_consts[15])))
yO=int32(*_u8(a,uint32(eG)))
k8=int32(*_u8(a,uint32(yO)+uint32(_consts[15])))
if k7==k8{goto cb
}
eI=k7-k8
ax:if eI!=0{goto G
}
Fn13803(m,b+80)
a=m.M
yP=m.ExcPending
if yP!=0{goto a
}
yQ=0
*_u8(a,uint32(b)+72)=uint8(yQ)
G:bl= *(*int32)(unsafe.Add(a,_consts[12]))
eJ= *_i32(a,uint32(bl)+64)
*_i32(a,uint32(bl)+64)=eJ+1
eK= *(*int32)(unsafe.Add(a,_consts[16]))
if uint32(eJ)<uint32(eK){goto cc
}
*(*int32)(unsafe.Add(a,_consts[16]))=eK<<2
yS= *_i32(a,uint32(bl)+68)
la=Fn11463(m,yS,eK*112)
a=m.M
yT=m.ExcPending
if yT!=0{goto a
}
*_i32(a,uint32(bl)+68)=la
lb=la
cd:h=lb+eJ*28
*_i64(a,uint32(h)+4)= -1
*_i64(a,uint32(h)+12)=4294967295
*_i32(a,uint32(h)+24)=0
yU= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(h)+20)=yU
yV=113
*_u8(a,uint32(h)+24)=uint8(yV)
lc=int32(*_u8(a,uint32(b)+96))
if lc==1{goto ce
}
*_u8(a,uint32(h)+25)=uint8(lc)
y0= *_i32(a,uint32(b)+104)
ld=y0
cf: *_i32(a,uint32(h)+4)=ld
le=int32(*_u8(a,uint32(b)+72))
if le!=1{goto cg
}
y3=1
*_u8(a,uint32(h)+26)=uint8(y3)
y4= *_i32(a,uint32(b)+80)
y5=Fn11904(m,y4)
a=m.M
y6=m.ExcPending
if y6!=0{goto a
}
*_i32(a,uint32(h)+8)=y5
lh= *(*int32)(unsafe.Add(a,_consts[12]))
li= *_i32(a,uint32(lh)+56)
*_i32(a,uint32(lh)+56)=li+8
*_i32(a,uint32(h)+12)=li
k=0
y7=int32(*_u8(a,uint32(h)+26))
if y7!=1{v=k
goto d
}
y8=int32(*_u8(a,uint32(h)+25))
switch y8{case 0:goto ch
case 1:goto ci
default:v=k
}
d:zx=int32(*_u16(a,uint32(aF)))
if zx&65534==64{goto cj
}
lP=4
ck:zy= *_i32(a,uint32(aF+lP))
zz=Fn11918(m,l0,x4,v,zy,l2)
a=m.M
zA=m.ExcPending
if zA!=0{goto a
}
w=b
goto c
ay:xZ= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(b)<=uint32(xZ){goto o
}
kv=0
x0= *(*int32)(unsafe.Add(a,_consts[10]))
x1=Fn11900(m,l0,bc,l2,kv)
a=m.M
x2=m.ExcPending
if x2!=0{goto a
}
Fn11892(m,x0,l0,bc)
a=m.M
x3=m.ExcPending
if x3!=0{goto a
}
G=kv
H=b
goto i
az: *_i32(a,uint32(al)+4)=ku
goto ay
aA:kt= *_i32(a,uint32(b)+104)
xU=int32(*_u8(a,uint32(b)+112))
if xU!=6{ej=kt
goto aB
}
xV= *(*int32)(unsafe.Add(a,_consts[17]))
b8=m.T0[xV].(func(*base.Module,int32)int32)(m,kt)
a=m.M
xW=m.ExcPending
if xW!=0{goto a
}
*_i32(a,uint32(b)+104)=b8
xX=int32(*_u8(a,uint32(b8)+4))
if xX&64==0{ej=b8
goto aB
}
xY=0
*_u8(a,uint32(b)+113)=uint8(xY)
ej=b8
aB:BY= *_i64(a,uint32(b)+108)
ek=ks+bf<<4
*_i32(a,uint32(ek)+12)=0
*_i64(a,uint32(ek)+4)=BY
*_i32(a,uint32(ek))=ej
ku=bf
goto az
cl:xT= *_i32(a,uint32(be)+124)
ks=xT
goto aA
cm:Fn13872(m,64,9021829,0)
a=m.M
xS=m.ExcPending
if xS!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
bF:switch q-768{case 0,1:goto bJ
case 2:goto b2
default:goto n
}
al:kr=0
Fn11877(m,l0,l1,kr,l2)
a=m.M
xR=m.ExcPending
if xR!=0{goto a
}
G=kr
H=b
goto i
am:Fn11879(m,l0,l1,l2)
a=m.M
xQ=m.ExcPending
if xQ!=0{goto a
}
w=b
goto c
an:BV= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l0)+16)=BV
BW= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+8)=BW
BX= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0))=BX
w=b
goto c
bH:kg= *_i32(a,uint32(l1)+8)
W= *_i32(a,uint32(l1)+12)
xf=int32(*_u16(a,uint32(W)))
if xf==72{goto cn
}
co:xh= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(b)<=uint32(xh){goto o
}
xi= *(*int32)(unsafe.Add(a,_consts[10]))
Fn11891(m,b+96,kg)
a=m.M
xj=m.ExcPending
if xj!=0{goto a
}
Fn11892(m,xi,b+96,kg)
a=m.M
xk=m.ExcPending
if xk!=0{goto a
}
xl=int32(*_u8(a,uint32(b)+96))
if xl&12!=0{goto cp
}
BS= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+88)=BS
BT= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+80)=BT
BU= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+72)=BU
cq:kh=Fn11647(m,b+72)
a=m.M
xo=m.ExcPending
if xo!=0{goto a
}
b7=Fn11919(m,W,kh)
a=m.M
xp=m.ExcPending
if xp!=0{goto a
}
if b7!=0{goto cr
}
xz=Fn11661(m,128,kh)
a=m.M
xA=m.ExcPending
if xA!=0{goto a
}
Fn11875(m,b+48,W)
a=m.M
xB=m.ExcPending
if xB!=0{goto a
}
xC=Fn11647(m,b+48)
a=m.M
xD=m.ExcPending
if xD!=0{goto a
}
xE=Fn11653(m,516,xC,xz)
a=m.M
xF=m.ExcPending
if xF!=0{goto a
}
bc=xE
H:xG=int32(*(*uint8)(unsafe.Add(a,_consts[18])))
if xG&1==0{goto ay
}
bd= *(*int32)(unsafe.Add(a,_consts[12]))
ef= *_i32(a,uint32(bd)+64)
*_i32(a,uint32(bd)+64)=ef+1
eg= *(*int32)(unsafe.Add(a,_consts[16]))
if uint32(ef)<uint32(eg){goto cs
}
*(*int32)(unsafe.Add(a,_consts[16]))=eg<<2
xI= *_i32(a,uint32(bd)+68)
ki=Fn11463(m,xI,eg*112)
a=m.M
xJ=m.ExcPending
if xJ!=0{goto a
}
*_i32(a,uint32(bd)+68)=ki
kj=ki
ct:al=kj+ef*28
*_i64(a,uint32(al)+12)=4294967295
*_i64(a,uint32(al)+4)= -1
*_i32(a,uint32(al)+24)=101
xK= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(al)+20)=xK
kk=int32(*_u8(a,uint32(b)+96))
if kk==1{goto cu
}
*_u8(a,uint32(al)+25)=uint8(kk)
xP= *_i32(a,uint32(b)+104)
ku=xP
goto az
bG:e= *_i32(a,uint32(l1)+12)
Y= *_i32(a,uint32(l1)+8)
mW=int32(*_u16(a,uint32(Y)))
if mW==64{goto cv
}
cw:mY= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(b)<=uint32(mY){goto o
}
mZ= *(*int32)(unsafe.Add(a,_consts[10]))
Fn11891(m,b+96,Y)
a=m.M
m0=m.ExcPending
if m0!=0{goto a
}
Fn11892(m,mZ,b+96,Y)
a=m.M
m1=m.ExcPending
if m1!=0{goto a
}
m2= *_i32(a,uint32(l1)+4)
Fn11916(m,l0,b+96,e,m2,l2)
a=m.M
m3=m.ExcPending
if m3!=0{goto a
}
w=b
goto c
ak:mU=Fn11899(m,l0,l1,l2,l3,0)
a=m.M
mV=m.ExcPending
if mV!=0{goto a
}
G=mU
H=b
goto i
aj:mP= *(*int32)(unsafe.Add(a,_consts[19]))
fu=Fn11898(m,l0,l1,l2)
a=m.M
mQ=m.ExcPending
if mQ!=0{goto a
}
if l3!=0{goto cx
}
cy:mS=Fn11897(m,mP)
a=m.M
mT=m.ExcPending
if mT!=0{goto a
}
G=mS
H=b
goto i
ai:mK= *(*int32)(unsafe.Add(a,_consts[19]))
mL=Fn11896(m,l0,l1,l2,l3)
a=m.M
mM=m.ExcPending
if mM!=0{goto a
}
mN=Fn11897(m,mK)
a=m.M
mO=m.ExcPending
if mO!=0{goto a
}
G=mN
H=b
goto i
bE:if q<=767{goto cz
}
if 2<uint32(q-768){goto n
}
cA:Fn11915(m,l0,l1,1)
a=m.M
mH=m.ExcPending
if mH!=0{goto a
}
w=b
goto c
cz:switch q-512{case 0:goto ai
case 1,2:goto aj
case 3:goto ak
case 4,38:goto cA
case 5,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37:goto n
case 6:goto al
case 7:goto am
default:}
if q==67{goto an
}
if q==256{goto bI
}
goto n
a:return 0
cx:mR= *_i32(a,uint32(fu)+16)
*_i32(a,uint32(fu)+16)=mR|1
goto cy
cB:cp=int32(*_u16(a,uint32(e)))
m4=m.G0
br=m4-16
m.G0=br
m5= *_i32(a,uint32(Y)+8)
cq=b+96
m6=1
*_u8(a,uint32(cq))=uint8(m6)
m7=int32(*_u16(a,uint32(Y)+2))
m8= *(*int32)(unsafe.Add(a,_consts[20]))
fv=Fn11857(m,m5,m7,br+15,0,m8)
a=m.M
m9=m.ExcPending
if m9!=0{goto a
}
*_i32(a,uint32(cq)+8)=fv
na= *_i32(a,uint32(fv)+4)
if na&64!=0{goto cC
}
fw=262
cD: *_i32(a,uint32(cq)+16)=fw
nb=int32(*_u8(a,uint32(br)+15))
nc= *(*int32)(unsafe.Add(a,_consts[21]))
m.G0=br+16
if(nb^-1)&base.B2i32(nc!=0)!=0{goto cE
}
oa= *_i32(a,uint32(b)+104)
c=Fn13712(m,oa,0)
a=m.M
ob=m.ExcPending
if ob!=0{goto a
}
gl= *(*int32)(unsafe.Add(a,_consts[22]))
mw= *_i64(a,uint32(c)+8)
if mw==0{goto cF
}
fo=mw
cG:cN= *_i32(a,uint32(gl)+16)
oc= *_i32(a,uint32(gl)+12)
gm= *_i32(a,uint32(cN+(oc|base.I32_wrap_i64(fo))<<2))
if gm== -1{goto cH
}
cO=gm+cN
gn= *_i32(a,uint32(cO)+24)
if gn==c{cQ=cO
goto aC
}
bC=cO
bD=gn
cI:A5= *_i64(a,uint32(bC)+16)
if A5!=fo{goto I
}
if bD==0{goto I
}
gp= *_i32(a,uint32(bD)+16)
od= *_i32(a,uint32(c)+16)
if gp!=od{goto I
}
oe=Fn37983(m,bD+20,c+20,gp)
a=m.M
if oe==0{cQ=bC
goto aC
}
I:gq= *_i32(a,uint32(bC)+12)
if gq== -1{goto cJ
}
cP=gq+cN
gr= *_i32(a,uint32(cP)+24)
if gr!=c{bC=cP
bD=gr
goto cI
}
cQ=cP
aC:aQ=cQ
aD:if aQ==0{goto p
}
o= *_i32(a,uint32(aQ))
if o==0{goto p
}
S=b+104
of= *_i32(a,uint32(c)+16)
if of!=6{goto J
}
og= *_i32(a,uint32(c)+20)
oh=int32(*_u16(a,uint32(c+24)))
if og^1702064993|(oh^29810)!=0{goto J
}
if cp&65535==3{goto J
}
oi= *_i32(a,uint32(l1)+4)
Fn11917(m,l0,e,c,o,oi,l2)
a=m.M
oj=m.ExcPending
if oj!=0{goto a
}
gs= *_i32(a,uint32(c)+4)
if gs&64!=0{bp=b
bq=S
goto s
}
ok= *_i32(a,uint32(c))
gt=ok-1
*_i32(a,uint32(c))=gt
if gt!=0{bp=b
bq=S
goto s
}
if gs&128==0{mt=b
mu=S
goto ap
}
Fn38023(m,c)
a=m.M
Fn13803(m,S)
a=m.M
ol=m.ExcPending
if ol!=0{goto a
}
w=b
goto c
cv:mX=int32(*_u8(a,uint32(Y)+16))
if mX==6{goto cB
}
goto cw
cC:fw=6
goto cD
cE:fx= *_i32(a,uint32(Y)+8)
nd= *_i32(a,uint32(fx)+16)
if nd!=6{goto K
}
fy=fx+20
fz=8469897
if fy==fz{goto cK
}
cr=fy
cs=fz
fA=6
cL:ne=int32(*_u8(a,uint32(cr)))
fB=int32(*_u8(a,uint32(ne)+uint32(_consts[15])))
nf=int32(*_u8(a,uint32(cs)))
fC=int32(*_u8(a,uint32(nf)+uint32(_consts[15])))
if fB==fC{goto cM
}
cu=fB-fC
aE:if cu!=0{goto K
}
if cp&65535==3{goto K
}
fE=0
ng= *_i32(a,uint32(b)+104)
nh= *_i32(a,uint32(l1)+4)
Fn11917(m,l0,e,ng,fE,nh,l2)
a=m.M
ni=m.ExcPending
if ni!=0{goto a
}
G=fE
H=b
goto i
K:fF= *_i32(a,uint32(l1)+4)
ap=0
nj=m.G0
Z=nj-32
m.G0=Z
nk= *_i32(a,uint32(b+96)+8)
cv=Fn11920(m,nk)
a=m.M
nl=m.ExcPending
if nl!=0{goto a
}
nm=int32(*_u16(a,uint32(e)))
if nm==3{aq=n
ab=ap
ar=ap
goto u
}
fG= *_i32(a,uint32(e)+8)
if fG!=0{goto cN
}
cO:no=int32(*(*uint8)(unsafe.Add(a,_consts[23])))
if no!=0{aq=n
ab=0
ar=ap
goto u
}
fK= *(*int32)(unsafe.Add(a,_consts[22]))
np= *(*int32)(unsafe.Add(a,_consts[12]))
nq= *_i32(a,uint32(np)+124)
aa= *_i32(a,uint32(nq+cv<<4+32))
mv= *_i64(a,uint32(aa)+8)
if mv==0{goto cP
}
fn=mv
cQ:cx= *_i32(a,uint32(fK)+16)
nr= *_i32(a,uint32(fK)+12)
fL= *_i32(a,uint32(cx+(nr|base.I32_wrap_i64(fn))<<2))
if fL== -1{goto cR
}
cy=fL+cx
fM= *_i32(a,uint32(cy)+24)
if fM==aa{cA=cy
goto aF
}
bs=cy
bt=fM
cS:A1= *_i64(a,uint32(bs)+16)
if A1!=fn{goto L
}
if bt==0{goto L
}
fN= *_i32(a,uint32(bt)+16)
ns= *_i32(a,uint32(aa)+16)
if fN!=ns{goto L
}
nt=Fn37983(m,bt+20,aa+20,fN)
a=m.M
if nt==0{cA=bs
goto aF
}
L:fO= *_i32(a,uint32(bs)+12)
if fO== -1{goto cT
}
cz=fO+cx
fP= *_i32(a,uint32(cz)+24)
if fP!=aa{bs=cz
bt=fP
goto cS
}
cA=cz
aF:bu=cA
aG:if bu==0{by=ap
bz=0
goto x
}
x= *_i32(a,uint32(bu))
nu= *(*int32)(unsafe.Add(a,_consts[24]))
if nu!=0{by=x
bz=0
goto x
}
nv=int32(*_u8(a,uint32(x)))
if nv!=1{by=x
bz=0
goto x
}
cB= *_i32(a,uint32(x)+64)
if cB==0{bx=x
goto y
}
bv= *_i32(a,uint32(e)+8)
if 3<uint32(bv){goto cU
}
fQ= *_i32(a,uint32(cB))
if fQ==0{bx=x
goto y
}
bw=cB
fR=fQ
cV:fS= *_i32(a,uint32(bw+4))
if uint32(fS)<uint32(bv){goto M
}
nw= *_i32(a,uint32(x)+24)
if uint32(bv)<uint32(nw){goto M
}
if bv!=fS{goto cW
}
cX:fT= *(*int32)(unsafe.Add(a,_consts[25]))
aH:if fT==0{goto aH
}
cC=0
cY:fU=cC+4
ny= *_i32(a,uint32(cC+fT))
if ny!=fR{cC=fU
goto cY
}
if fU==0{goto aH
}
fV=1
*(*uint8)(unsafe.Add(a,_consts[23]))=uint8(fV)
*_u8(a,uint32(Z)+8)=uint8(fV)
fW= *(*int32)(unsafe.Add(a,_consts[12]))
nz= *_i32(a,uint32(fW)+124)
cD=nz+cv<<4
fX= *_i32(a,uint32(cD+24))
*_i32(a,uint32(Z)+24)=fX
nA= *_i32(a,uint32(cD+20))
*_i32(a,uint32(Z)+20)=nA
cE= *_i32(a,uint32(cD+16))
*_i32(a,uint32(Z)+16)=cE
if fX&65280!=0{goto cZ
}
c0:nC= *_i32(a,uint32(fW)+64)
fY=0
nD=Fn11847(m,fY,208,Z+8,fY)
a=m.M
nE=m.ExcPending
if nE!=0{goto a
}
aq=nC
ab=bw
ar=x
u:aM= *(*int32)(unsafe.Add(a,_consts[12]))
cF= *_i32(a,uint32(aM)+64)
*_i32(a,uint32(aM)+64)=cF+1
cG= *(*int32)(unsafe.Add(a,_consts[16]))
if uint32(cF)<uint32(cG){goto c1
}
*(*int32)(unsafe.Add(a,_consts[16]))=cG<<2
nG= *_i32(a,uint32(aM)+68)
f1=Fn11463(m,nG,cG*112)
a=m.M
nH=m.ExcPending
if nH!=0{goto a
}
*_i32(a,uint32(aM)+68)=f1
f2=f1
c2:as=f2+cF*28
*_i64(a,uint32(as)+4)= -1
*_i32(a,uint32(as)+24)=65605
*_i64(a,uint32(as)+12)=4294967295
nI= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(as)+8)=cv
f3= *(*int32)(unsafe.Add(a,_consts[12]))
f4= *_i32(a,uint32(f3)+56)
*_i32(a,uint32(f3)+56)=f4+4
*_i32(a,uint32(as)+20)=nI
*_i32(a,uint32(as)+12)=f4
nJ=Fn11918(m,l0,e,0,fF,l2)
a=m.M
nK=m.ExcPending
if nK!=0{goto a
}
if ab!=0{goto c3
}
c4:m.G0=Z+32
w=b
goto c
cK:cu=0
goto aE
c5:cu=0
goto aE
cM:ct=1
fD=fA-ct
if fD!=0{cr=cr+ct
cs=cs+ct
fA=fD
goto cL
}
goto c5
x:aq=n
ab=bz
ar=by
goto u
y:by=bx
bz=0
goto x
cN:cw=e+12
fH=fG
c6:nn= *_i32(a,uint32(cw))
fI=int32(*_u16(a,uint32(nn)))
if fI==258{bx=ap
goto y
}
if fI==549{bx=ap
goto y
}
fJ=fH-1
if fJ!=0{cw=cw+4
fH=fJ
goto c6
}
goto cO
cP:AZ=Fn13772(m,aa)
a=m.M
A0= *_i64(a,uint32(aa)+8)
fn=A0
goto cQ
cR:bu=0
goto aG
cT:bu=0
goto aG
cU:aq=n
ab=0
ar=x
goto u
c7:aq=n
ab=0
ar=x
goto u
M:fZ=bw+8
f0= *_i32(a,uint32(fZ))
if f0!=0{bw=fZ
fR=f0
goto cV
}
goto c7
cW:nx= *_i32(a,uint32(x)+4)
if nx&16384!=0{goto M
}
goto cX
cZ:nB= *_i32(a,uint32(cE))
*_i32(a,uint32(cE))=nB+1
goto c0
c1:nF= *_i32(a,uint32(aM)+68)
f2=nF
goto c2
c3: *(*int32)(unsafe.Add(a,_consts[8]))=fF
aN= *(*int32)(unsafe.Add(a,_consts[12]))
bA= *_i32(a,uint32(aN)+64)
*_i32(a,uint32(aN)+64)=bA+1
cH= *(*int32)(unsafe.Add(a,_consts[16]))
if uint32(bA)<uint32(cH){goto c8
}
*(*int32)(unsafe.Add(a,_consts[16]))=cH<<2
nM= *_i32(a,uint32(aN)+68)
f5=Fn11463(m,nM,cH*112)
a=m.M
nN=m.ExcPending
if nN!=0{goto a
}
*_i32(a,uint32(aN)+68)=f5
f6=f5
c9:aO=f6+bA*28
*_i32(a,uint32(aO)+24)=42
*_i64(a,uint32(aO)+4)= -1
*_i64(a,uint32(aO)+12)=4294967295
nO= *(*int32)(unsafe.Add(a,_consts[8]))
f7=0
*_i32(a,uint32(aO)+4)=f7
*_i32(a,uint32(aO)+20)=nO
nP= *(*int32)(unsafe.Add(a,_consts[12]))
nQ= *_i32(a,uint32(nP)+64)
nR=Fn11921(m,f7,e,ar,ab)
a=m.M
nS=m.ExcPending
if nS!=0{goto a
}
nT=28088596
nU= *(*int32)(unsafe.Add(a,_consts[12]))
nV= *_i32(a,uint32(nU)+68)
f8=28
f9=nV+aq*f8
*_i32(a,uint32(f9)+8)=nQ
R= *(*int32)(unsafe.Add(a,_consts[12]))
ga= *_i32(a,uint32(R)+56)
*_i32(a,uint32(f9)+16)=ga
*_i32(a,uint32(R)+56)=ga+4
nW= *_i32(a,uint32(R)+68)
cI=nW+nR*f8
gb=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(cI)+27)=uint8(gb)
if gb==1{goto da
}
nZ= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(cI)+12)=nZ
db:gi= *(*int32)(unsafe.Add(a,_consts[12]))
n6= *_i32(a,uint32(gi)+68)
gj=n6+bA*28
n7=int32(*_u8(a,uint32(gj)+24))
if n7==42{goto dc
}
gk=8
dd:n8= *_i32(a,uint32(gi)+64)
*_i32(a,uint32(gj+gk))=n8
n9=0
*(*uint8)(unsafe.Add(a,_consts[23]))=uint8(n9)
goto c4
c8:nL= *_i32(a,uint32(aN)+68)
f6=nL
goto c9
aI:gh= *_i32(a,uint32(l0)+8)
n1=int32(*_u8(a,uint32(l0)+16))
if n1!=6{cL=gh
goto aJ
}
n2= *(*int32)(unsafe.Add(a,_consts[17]))
bB=m.T0[n2].(func(*base.Module,int32)int32)(m,gh)
a=m.M
n3=m.ExcPending
if n3!=0{goto a
}
*_i32(a,uint32(l0)+8)=bB
n4=int32(*_u8(a,uint32(bB)+4))
if n4&64==0{cL=bB
goto aJ
}
n5=0
*_u8(a,uint32(l0)+17)=uint8(n5)
cL=bB
aJ:A2= *_i64(a,uint32(l0)+12)
cM=gg+aP<<4
*_i32(a,uint32(cM)+12)=0
*_i64(a,uint32(cM)+4)=A2
*_i32(a,uint32(cM))=cL
*_i32(a,uint32(cI)+12)=aP
goto db
de:n0= *_i32(a,uint32(R)+124)
gg=n0
goto aI
da:aP= *_i32(a,uint32(R)+116)
*_i32(a,uint32(R)+116)=aP+1
cJ= *(*int32)(unsafe.Add(a,_consts[26]))
if uint32(aP)<uint32(cJ){goto de
}
gc=cJ
gd=cJ<<4
df:ge=gd+256
cK=gc+16
if uint32(cK)<=uint32(aP){gc=cK
gd=ge
goto df
}
*(*int32)(unsafe.Add(a,_consts[26]))=cK
nX= *_i32(a,uint32(R)+124)
gf=Fn11463(m,nX,ge)
a=m.M
nY=m.ExcPending
if nY!=0{goto a
}
*_i32(a,uint32(R)+124)=gf
gg=gf
goto aI
dc:gk=4
goto dd
cF:A3=Fn13772(m,c)
a=m.M
A4= *_i64(a,uint32(c)+8)
fo=A4
goto cG
cH:aQ=0
goto aD
cJ:aQ=0
goto aD
J:om=int32(*_u8(a,uint32(o)))
if om!=1{goto dg
}
or=int32(*(*uint8)(unsafe.Add(a,_consts[18])))
if or&8!=0{goto p
}
aK:if cp&65535==3{bb=b
goto aL
}
os= *_i32(a,uint32(l1)+4)
ot=m.G0
i=ot-32
m.G0=i
A= -1
ou=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
if ou&8!=0{u=A
goto e
}
ov=int32(*_u8(a,uint32(o)))
if ov!=1{u=A
goto e
}
aR= *_i32(a,uint32(e)+8)
if aR!=0{goto dh
}
di:p= *_i32(a,uint32(c)+16)
if p==6{goto dj
}
r=0
switch p-3{case 0:goto dk
default:L=r
C=r
D=n
case 4:goto dl
case 5:goto dm
case 6:goto dn
case 8:goto do
case 11:goto dp
case 17:goto dq
}
k:hU= *(*int32)(unsafe.Add(a,_consts[11]))
dj= *_i32(a,uint32(hU)+304)
if c==dj{goto aM
}
r5= *_i32(a,uint32(dj)+16)
if r5==p{goto dr
}
ds:if p!=6{goto aN
}
r6= *_i32(a,uint32(c)+20)
r7=int32(*_u16(a,uint32(c+24)))
if r6^1702521203|(r7^26223)!=0{goto aN
}
aM:if aR!=1{f= -1
goto b
}
r8= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(i)<=uint32(r8){goto N
}
r9= *(*int32)(unsafe.Add(a,_consts[10]))
h0= *_i32(a,uint32(e)+12)
Fn11891(m,i+8,h0)
a=m.M
sa=m.ExcPending
if sa!=0{goto a
}
Fn11892(m,r9,i+8,h0)
a=m.M
sb=m.ExcPending
if sb!=0{goto a
}
h1=0
sc=Fn11887(m,l0,190,i+8,h1)
a=m.M
sd=m.ExcPending
if sd!=0{goto a
}
se= *_i32(a,uint32(c)+16)
if se==6{goto dt
}
h2=1
du: *_i32(a,uint32(sc)+16)=base.B2i32(h2==0)
f=h1
b:if f!=0{goto O
}
u=0
e:m.G0=i+32
if u!=0{bb=b
goto aL
}
w1=int32(*_u8(a,uint32(c)+4))
if w1&64!=0{bp=b
bq=S
goto s
}
w2= *_i32(a,uint32(c))
kb=w2-1
*_i32(a,uint32(c))=kb
if kb==0{mt=b
mu=S
goto ap
}
bp=b
bq=S
goto s
dg:on=int32(*_u8(a,uint32(o)+7))
if on&2==0{goto p
}
gu= *(*int32)(unsafe.Add(a,_consts[18]))
if gu&512!=0{goto p
}
if gu&8192==0{goto aK
}
oo= *_i32(a,uint32(o)+104)
op= *(*int32)(unsafe.Add(a,_consts[12]))
oq= *_i32(a,uint32(op)+104)
if oo==oq{goto aK
}
goto p
aL:Fn13803(m,S)
a=m.M
w3=m.ExcPending
if w3!=0{goto a
}
*_i32(a,uint32(bb)+104)=c
w4= *_i32(a,uint32(c)+4)
if w4&64!=0{goto dv
}
kc=262
dw: *_i32(a,uint32(bb)+112)=kc
ed=0
kd=Fn11847(m,ed,61,ed,bb+96)
a=m.M
w5=m.ExcPending
if w5!=0{goto a
}
ke= *(*int32)(unsafe.Add(a,_consts[12]))
kf= *_i32(a,uint32(ke)+56)
*_i32(a,uint32(ke)+56)=kf+4
*_i32(a,uint32(kd)+12)=kf
w6=int32(*_u8(a,uint32(o)))
if w6==1{goto dx
}
dy:xc= *_i32(a,uint32(l1)+4)
xd=Fn11918(m,l0,e,o,xc,l2)
a=m.M
xe=m.ExcPending
if xe!=0{goto a
}
G=ed
H=bb
goto i
N:Fn11863(m)
a=m.M
w0=m.ExcPending
if w0!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
O:wT= *(*int32)(unsafe.Add(a,_consts[24]))
if wT!=0{u=A
goto e
}
wU=int32(*_u8(a,uint32(o)))
if wU!=1{u=A
goto e
}
eb= *_i32(a,uint32(o)+64)
if eb==0{u=A
goto e
}
b5= *_i32(a,uint32(e)+8)
if 3<uint32(b5){u=A
goto e
}
j3= *_i32(a,uint32(eb))
if j3==0{u=A
goto e
}
b6=eb
j4=j3
dz:j5= *_i32(a,uint32(b6+4))
if uint32(j5)<uint32(b5){goto P
}
wV= *_i32(a,uint32(o)+24)
if uint32(b5)<uint32(wV){goto P
}
if b5!=j5{goto dA
}
dB:j6= *(*int32)(unsafe.Add(a,_consts[25]))
aO:if j6==0{goto aO
}
ec=0
dC:j7=ec+4
wX= *_i32(a,uint32(ec+j6))
if wX!=j4{ec=j7
goto dC
}
if j7==0{goto aO
}
wY=Fn11921(m,l0,e,o,b6)
a=m.M
wZ=m.ExcPending
if wZ!=0{goto a
}
if wY== -1{goto dD
}
j8=0
dE:u=j8
goto e
aP:if l2|hT!=0{L=r
C=0
D=n
goto k
}
bR= -1
rY= *_i32(a,uint32(e)+8)
if rY!=1{a3=bR
goto z
}
bS= *_i32(a,uint32(e)+12)
rZ=int32(*_u16(a,uint32(bS)))
if rZ!=64{a3=bR
goto z
}
r0=int32(*_u8(a,uint32(bS)+16))
if r0!=6{a3=bR
goto z
}
r1= *_i32(a,uint32(bS)+8)
r2= *_i32(a,uint32(r1)+16)
if r2!=1{a3=bR
goto z
}
r3=1
*_u8(a,uint32(l0))=uint8(r3)
r4= *_i32(a,uint32(bS)+8)
Bs=int64(*_u8(a,uint32(r4)+20))
*_i32(a,uint32(l0)+16)=4
*_i64(a,uint32(l0)+8)=Bs
a3=0
z:f=a3
goto b
dh:cR=e+12
gv=aR
dF:ow= *_i32(a,uint32(cR))
gw=int32(*_u16(a,uint32(ow)))
if gw==258{u=A
goto e
}
if gw==549{u=A
goto e
}
gx=gv-1
if gx!=0{cR=cR+4
gv=gx
goto dF
}
goto di
dG:if uint32(g3)<28530{goto dH
}
hS=1
dI:hT=hS
goto aP
dJ:Bq= *_i64(a,uint32(c)+20)
if Bq!=8746397786915696233{L=r
C=r
D=n
goto k
}
q9=m.G0
g=q9-48
m.G0=g
U= -1
ra= *_i32(a,uint32(e)+8)
switch ra-2{case 0:bO=0
goto Q
case 1:goto dK
default:K=U
}
l:m.G0=g+48
f=K
goto b
dp:Bo= *_i64(a,uint32(c)+20)
Bp= *_i64(a,uint32(c+26))
if Bo^7310315672853832035|(Bp^7164793139741484403)!=0{L=r
C=r
D=n
goto k
}
qT=m.G0
av=qT-32
m.G0=av
hs= *_i32(a,uint32(e)+8)
if hs==0{goto dL
}
qU= *_i32(a,uint32(e)+12)
Fn11926(m,qU,hs-1,c)
a=m.M
qV=m.ExcPending
if qV!=0{goto a
}
qW= *_i32(a,uint32(e)+8)
if 2<=uint32(qW){goto dM
}
dN:aY= *(*int32)(unsafe.Add(a,_consts[12]))
df= *_i32(a,uint32(aY)+64)
*_i32(a,uint32(aY)+64)=df+1
dg= *(*int32)(unsafe.Add(a,_consts[16]))
if uint32(df)<uint32(dg){goto dO
}
*(*int32)(unsafe.Add(a,_consts[16]))=dg<<2
q4= *_i32(a,uint32(aY)+68)
hx=Fn11463(m,q4,dg*112)
a=m.M
q5=m.ExcPending
if q5!=0{goto a
}
*_i32(a,uint32(aY)+68)=hx
hy=hx
dP:T=hy+df*28
*_i32(a,uint32(T)+24)=60
*_i64(a,uint32(T)+4)= -1
*_i64(a,uint32(T)+12)=4294967295
q6= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(T)+20)=q6
if l0!=0{goto dQ
}
dR:hC=0
switch l2{case 0,3:goto dS
default:dh=hC
}
aQ:m.G0=av+32
f=dh
goto b
dq:Bj= *_i64(a,uint32(c)+20)
Bk= *_i64(a,uint32(c+28))
Bl=int64(*_u32(a,uint32(c+36)))
if Bj^7310315672853832035|(Bk^7016436070533717874)|(Bl^2036429426)!=0{L=r
C=r
D=n
goto k
}
I=m.G0
c0=I+ -64
m.G0=c0
p8= *_i32(a,uint32(e)+8)
if p8==2{goto dT
}
hr= -1
dU:m.G0=c0- -64
f=hr
goto b
dk:gW=int32(*_u16(a,uint32(c)+20))
gX=8
gY=(gW<<(uint(gX)%32)|int32(uint32(gW)>>(uint(gX)%32)))&65535
if gY!=25448{goto dV
}
p0=int32(*_u8(a,uint32(c+22)))
g0=p0-114
dW:if g0|l2==0{goto dX
}
g1=int32(*_u16(a,uint32(c)+20))
g2=8
g3=(g1<<(uint(g2)%32)|int32(uint32(g1)>>(uint(g2)%32)))&65535
if g3!=28530{goto dG
}
p7=int32(*_u8(a,uint32(c+22)))
hT=p7-100
goto aP
dY:pz= *_i32(a,uint32(c)+20)
pA= *_i32(a,uint32(gJ))
if pz^1768318308|(pA^1684369001)!=0{goto dZ
}
pB=m.G0
aS=pB-16
m.G0=aS
aT= -1
pC= *_i32(a,uint32(e)+8)
if pC!=1{ac=aT
goto r
}
cT= *_i32(a,uint32(e)+12)
pD=int32(*_u16(a,uint32(cT)))
if pD!=64{ac=aT
goto r
}
gM=cT+8
pE=int32(*_u8(a,uint32(cT)+16))
if pE==6{goto d0
}
pH=Fn13655(m,gM)
a=m.M
pI=m.ExcPending
if pI!=0{goto a
}
j=pH
aR:bF=j+20
bG= *_i32(a,uint32(j)+16)
cU=0
if bG==cU{cV=cU
goto aS
}
bH=bG
d1:pJ=int32(*_u8(a,uint32(bH+(bF-1))))
if 92!=pJ{goto d2
}
cV=bF+bH-1
aS:if cV==0{goto d3
}
d4:pL=int32(*_u8(a,uint32(j)+4))
if pL&64!=0{ac=aT
goto r
}
pM= *_i32(a,uint32(j))
gP=pM-1
*_i32(a,uint32(j))=gP
if gP!=0{ac=aT
goto r
}
Fn11415(m,j)
a=m.M
pN=m.ExcPending
if pN!=0{goto a
}
ac=aT
r:m.G0=aS+16
f=ac
goto b
d5:pv= *_i32(a,uint32(c)+20)
pw=int32(*_u16(a,uint32(gK)))
if pv^1987212403|(pw^27745)!=0{goto d6
}
px=Fn11923(m,l0,e,6)
a=m.M
py=m.ExcPending
if py!=0{goto a
}
f=px
goto b
d7:Bh= *_i64(a,uint32(c)+20)
if Bh!=7809653471060126822{goto dJ
}
pt=Fn11923(m,l0,e,5)
a=m.M
pu=m.ExcPending
if pu!=0{goto a
}
f=pt
goto b
d8:pp= *_i32(a,uint32(c)+20)
gK=c+24
pq=int32(*_u16(a,uint32(gK)))
if pp^1987341929|(pq^27745)!=0{goto d5
}
pr=Fn11923(m,l0,e,4)
a=m.M
ps=m.ExcPending
if ps!=0{goto a
}
f=pr
goto b
d9:pl= *_i32(a,uint32(c)+20)
gJ=c+23
pm= *_i32(a,uint32(gJ))
if pl^1819242338|(pm^1818326636)!=0{goto dY
}
pn=Fn11923(m,l0,e,18)
a=m.M
po=m.ExcPending
if po!=0{goto a
}
f=pn
goto b
ea:Bf= *_i64(a,uint32(c)+20)
Bg=int64(*_u8(a,uint32(c+28)))
if Bf^7020092998929052521|(Bg^114)!=0{goto eb
}
pc=m.G0
at=pc-32
m.G0=at
pd= *_i32(a,uint32(e)+8)
if pd==1{goto ec
}
gI= -1
ed:m.G0=at+32
f=gI
goto b
do:Bd= *_i64(a,uint32(c)+20)
Be= *_i64(a,uint32(c+23))
if Bd^8462109104400200553|(Be^7305808869231650162)!=0{goto ee
}
pa=Fn11922(m,l0,e,9)
a=m.M
pb=m.ExcPending
if pb!=0{goto a
}
f=pa
goto b
ef:Bb= *_i64(a,uint32(c)+20)
Bc=int64(*_u8(a,uint32(gF)))
if Bb^7162247753410507625|(Bc^116)!=0{goto ea
}
o8=Fn11922(m,l0,e,8)
a=m.M
o9=m.ExcPending
if o9!=0{goto a
}
f=o8
goto b
eg:Ba= *_i64(a,uint32(c)+20)
if Ba!=8746397786915697513{goto d7
}
o6=Fn11922(m,l0,e,7)
a=m.M
o7=m.ExcPending
if o7!=0{goto a
}
f=o6
goto b
dn:A8= *_i64(a,uint32(c)+20)
gF=c+28
A9=int64(*_u8(a,uint32(gF)))
if A8^7956016061204099945|(A9^103)!=0{goto ef
}
o4=Fn11922(m,l0,e,6)
a=m.M
o5=m.ExcPending
if o5!=0{goto a
}
f=o4
goto b
dm:A7= *_i64(a,uint32(c)+20)
if A7!=8386106492505256809{goto eg
}
o2=Fn11922(m,l0,e,5)
a=m.M
o3=m.ExcPending
if o3!=0{goto a
}
f=o2
goto b
eh:oY= *_i32(a,uint32(c)+20)
oZ=int32(*_u16(a,uint32(gy)))
if oY^1767863145|(oZ^29806)!=0{goto d8
}
o0=Fn11922(m,l0,e,4)
a=m.M
o1=m.ExcPending
if o1!=0{goto a
}
f=o0
goto b
dj:ox= *_i32(a,uint32(c)+20)
gy=c+24
oy=int32(*_u16(a,uint32(gy)))
if ox^1819440243|(oy^28261)!=0{goto eh
}
if aR!=1{f= -1
goto b
}
oz= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(i)<=uint32(oz){goto N
}
oA= *(*int32)(unsafe.Add(a,_consts[10]))
gz= *_i32(a,uint32(e)+12)
Fn11891(m,i+8,gz)
a=m.M
oB=m.ExcPending
if oB!=0{goto a
}
Fn11892(m,oA,i+8,gz)
a=m.M
oC=m.ExcPending
if oC!=0{goto a
}
oD=int32(*_u8(a,uint32(i)+8))
if oD!=1{goto aT
}
oE=int32(*_u8(a,uint32(i)+24))
if oE!=6{goto aT
}
oF=1
*_u8(a,uint32(l0))=uint8(oF)
cS= *_i32(a,uint32(i)+16)
A6=int64(*_u32(a,uint32(cS)+16))
*_i64(a,uint32(l0)+8)=A6
*_i32(a,uint32(l0)+16)=4
bE=0
oG=int32(*_u8(a,uint32(i)+25))
if oG==bE{f=bE
goto b
}
oH= *_i32(a,uint32(cS))
gA=oH-1
*_i32(a,uint32(cS))=gA
if gA!=0{f=bE
goto b
}
oI= *_i32(a,uint32(i)+16)
Fn11415(m,oI)
a=m.M
oJ=m.ExcPending
if oJ!=0{goto a
}
f=bE
goto b
aT:gB=0
oK=Fn11887(m,l0,121,i+8,gB)
a=m.M
oL=m.ExcPending
if oL!=0{goto a
}
f=gB
goto b
dl:oM= *_i32(a,uint32(c)+20)
gC=c+23
oN= *_i32(a,uint32(gC))
if oM^1851749225|(oN^1819047278)==0{goto ei
}
oU= *_i32(a,uint32(c)+20)
oV= *_i32(a,uint32(gC))
if oU^1650422633|(oV^1819242338)!=0{goto d9
}
oW=Fn11922(m,l0,e,18)
a=m.M
oX=m.ExcPending
if oX!=0{goto a
}
f=oW
goto b
ei:if aR!=1{f= -1
goto b
}
oO= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(i)<=uint32(oO){goto N
}
oP= *(*int32)(unsafe.Add(a,_consts[10]))
gD= *_i32(a,uint32(e)+12)
Fn11891(m,i+8,gD)
a=m.M
oQ=m.ExcPending
if oQ!=0{goto a
}
Fn11892(m,oP,i+8,gD)
a=m.M
oR=m.ExcPending
if oR!=0{goto a
}
gE=0
oS=Fn11887(m,l0,123,i+8,gE)
a=m.M
oT=m.ExcPending
if oT!=0{goto a
}
*_i32(a,uint32(oS)+16)=2
f=gE
goto b
ee:L=1
C=r
D=n
goto k
eb:L=r
C=1
D=n
goto k
ej:Fn11863(m)
a=m.M
pk=m.ExcPending
if pk!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ec:pe= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(at)<=uint32(pe){goto ej
}
pf= *(*int32)(unsafe.Add(a,_consts[10]))
gG= *_i32(a,uint32(e)+12)
Fn11891(m,at+8,gG)
a=m.M
pg=m.ExcPending
if pg!=0{goto a
}
Fn11892(m,pf,at+8,gG)
a=m.M
ph=m.ExcPending
if ph!=0{goto a
}
gH=0
pi=Fn11887(m,l0,123,at+8,gH)
a=m.M
pj=m.ExcPending
if pj!=0{goto a
}
*_i32(a,uint32(pi)+16)=124
gI=gH
goto ed
d6:gL=0
L=gL
C=gL
D=n
goto k
dZ:L=r
C=0
D=1
goto k
d0:aU= *_i32(a,uint32(gM))
pF=int32(*_u8(a,uint32(aU)+4))
if pF&64!=0{j=aU
goto aR
}
pG= *_i32(a,uint32(aU))
*_i32(a,uint32(aU))=pG+1
j=aU
goto aR
ek:cY=0
gQ=l0+8
pO=Fn11858(m,gQ,j,cY)
a=m.M
pP=m.ExcPending
if pP!=0{goto a
}
if pO!=0{goto el
}
gS=0
cZ=Fn11887(m,l0,122,gS,gS)
a=m.M
pV=m.ExcPending
if pV!=0{goto a
}
pW=1
*_u8(a,uint32(cZ)+25)=uint8(pW)
*_i32(a,uint32(aS))=j
pX= *_i32(a,uint32(j)+4)
if pX&64!=0{goto em
}
gT=262
en: *_i32(a,uint32(aS)+8)=gT
pY=Fn11872(m,aS)
a=m.M
pZ=m.ExcPending
if pZ!=0{goto a
}
*_i32(a,uint32(cZ)+4)=pY
gU= *(*int32)(unsafe.Add(a,_consts[12]))
gV= *_i32(a,uint32(gU)+56)
*_i32(a,uint32(cZ)+16)=gV
*_i32(a,uint32(gU)+56)=gV+4
ac=cY
goto r
d2:gN=bH-1
if gN!=0{bH=gN
goto d1
}
cV=cU
goto aS
d3:cW=0
if bG==cW{cX=cW
goto aU
}
bI=bG
eo:pK=int32(*_u8(a,uint32(bI+(bF-1))))
if 58!=pK{goto ep
}
cX=bF+bI-1
aU:if cX==0{goto ek
}
goto d4
ep:gO=bI-1
if gO!=0{bI=gO
goto eo
}
cX=cW
goto aU
el:pQ=int32(*_u8(a,uint32(j)+4))
if pQ&64!=0{goto aV
}
pR= *_i32(a,uint32(j))
gR=pR-1
*_i32(a,uint32(j))=gR
if gR!=0{goto aV
}
Fn11415(m,j)
a=m.M
pS=m.ExcPending
if pS!=0{goto a
}
aV:Fn13803(m,gQ)
a=m.M
pT=m.ExcPending
if pT!=0{goto a
}
pU=1
*_u8(a,uint32(l0))=uint8(pU)
*_i32(a,uint32(l0)+16)=3
ac=cY
goto r
em:gT=6
goto en
dV:if uint32(gY)<25448{goto eq
}
gZ=1
er:g0=gZ
goto dW
eq:gZ= -1
goto er
dX:bJ= -1
p1= *_i32(a,uint32(e)+8)
if p1!=1{aV=bJ
goto A
}
bK= *_i32(a,uint32(e)+12)
p2=int32(*_u16(a,uint32(bK)))
if p2!=64{aV=bJ
goto A
}
p3=int32(*_u8(a,uint32(bK)+16))
if p3!=4{aV=bJ
goto A
}
Bi= *_i64(a,uint32(bK)+8)
if 255<uint64(Bi){aV=bJ
goto A
}
p4=1
*_u8(a,uint32(l0))=uint8(p4)
p5=int32(*_u8(a,uint32(bK)+8))
p6= *_i32(a,uint32(p5<<2)+uint32(_consts[28]))
*_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0)+8)=p6
aV=0
A:f=aV
goto b
es:Fn11863(m)
a=m.M
qS=m.ExcPending
if qS!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
dT:p9= *_i32(a,uint32(e)+12)
Fn11926(m,p9,0,c)
a=m.M
qa=m.ExcPending
if qa!=0{goto a
}
c1= *_i32(a,uint32(e)+16)
qb=int32(*_u16(a,uint32(c1)))
if qb!=516{goto m
}
bL= *_i32(a,uint32(c1)+8)
qc=int32(*_u16(a,uint32(bL)))
if qc!=64{goto m
}
qd=int32(*_u8(a,uint32(bL)+16))
if qd!=6{goto m
}
au= *_i32(a,uint32(c1)+12)
qe=int32(*_u16(a,uint32(au)))
if qe!=128{goto m
}
qf= *_i32(a,uint32(bL)+8)
qg=int32(*_u16(a,uint32(bL)+2))
qh= *(*int32)(unsafe.Add(a,_consts[20]))
B=Fn11857(m,qf,qg,I+-25,0,qh)
a=m.M
qi=m.ExcPending
if qi!=0{goto a
}
qj= *_i32(a,uint32(B)+16)
if qj!=11{goto j
}
g4=B+20
g5=8993361
if g4==g5{goto et
}
c2=g4
c3=g5
g6=11
eu:qk=int32(*_u8(a,uint32(c2)))
g7=int32(*_u8(a,uint32(qk)+uint32(_consts[15])))
ql=int32(*_u8(a,uint32(c3)))
g8=int32(*_u8(a,uint32(ql)+uint32(_consts[15])))
if g7==g8{goto ev
}
c5=g7-g8
aW:if c5!=0{goto j
}
c6= *_i32(a,uint32(au)+8)
if c6==0{goto j
}
c7=au+12
ha=c6
ew:qm= *_i32(a,uint32(c7))
hb=int32(*_u16(a,uint32(qm)))
if hb==258{goto j
}
if hb==549{goto j
}
hc=ha-1
if hc!=0{c7=c7+4
ha=hc
goto ew
}
if c6!=3{goto j
}
bM= *_i32(a,uint32(au)+16)
qn=int32(*_u16(a,uint32(bM)))
if qn!=64{goto j
}
qo=int32(*_u8(a,uint32(bM)+16))
if qo!=4{goto j
}
Bm= *_i64(a,uint32(bM)+8)
if 2147483647<uint64(Bm){goto j
}
qp= *_i32(a,uint32(au)+12)
Fn11875(m,I+-24,qp)
a=m.M
qq=m.ExcPending
if qq!=0{goto a
}
qr= *_i32(a,uint32(au)+20)
Fn11875(m,I+-56,qr)
a=m.M
qs=m.ExcPending
if qs!=0{goto a
}
qt=Fn11847(m,0,119,I+-24,I+-56)
a=m.M
qu=m.ExcPending
if qu!=0{goto a
}
Bn= *_i64(a,uint32(bM)+8)
*_u32(a,uint32(qt)+16)=uint32(Bn)
hd=0
qv=Fn11847(m,l0,60,hd,hd)
a=m.M
qw=m.ExcPending
if qw!=0{goto a
}
switch l2{case 0,3:goto ex
default:}
ey:qx=int32(*_u8(a,uint32(B)+4))
if qx&64!=0{goto R
}
qy= *_i32(a,uint32(B))
hf=qy-1
*_i32(a,uint32(B))=hf
if hf!=0{goto R
}
Fn11415(m,B)
a=m.M
qz=m.ExcPending
if qz!=0{goto a
}
R:hr=0
goto dU
m:qD= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(c0)<=uint32(qD){goto es
}
qE= *(*int32)(unsafe.Add(a,_consts[10]))
hh= *_i32(a,uint32(e)+16)
Fn11891(m,I+-24,hh)
a=m.M
qF=m.ExcPending
if qF!=0{goto a
}
Fn11892(m,qE,I+-24,hh)
a=m.M
qG=m.ExcPending
if qG!=0{goto a
}
hi=0
qH=Fn11847(m,hi,119,I+-24,hi)
a=m.M
qI=m.ExcPending
if qI!=0{goto a
}
aW= *(*int32)(unsafe.Add(a,_consts[12]))
c8= *_i32(a,uint32(aW)+64)
*_i32(a,uint32(aW)+64)=c8+1
c9= *(*int32)(unsafe.Add(a,_consts[16]))
if uint32(c8)<uint32(c9){goto ez
}
*(*int32)(unsafe.Add(a,_consts[16]))=c9<<2
qK= *_i32(a,uint32(aW)+68)
hj=Fn11463(m,qK,c9*112)
a=m.M
qL=m.ExcPending
if qL!=0{goto a
}
*_i32(a,uint32(aW)+68)=hj
hk=hj
eA:bN=hk+c8*28
*_i64(a,uint32(bN)+12)=4294967295
*_i64(a,uint32(bN)+4)= -1
*_i32(a,uint32(bN)+24)=199
qM= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(bN)+20)=qM
aX= *(*int32)(unsafe.Add(a,_consts[12]))
da= *_i32(a,uint32(aX)+64)
*_i32(a,uint32(aX)+64)=da+1
db= *(*int32)(unsafe.Add(a,_consts[16]))
if uint32(da)<uint32(db){goto eB
}
*(*int32)(unsafe.Add(a,_consts[16]))=db<<2
qO= *_i32(a,uint32(aX)+68)
hl=Fn11463(m,qO,db*112)
a=m.M
qP=m.ExcPending
if qP!=0{goto a
}
*_i32(a,uint32(aX)+68)=hl
hm=hl
eC:J=hm+da*28
*_i32(a,uint32(J)+4)= -1
*_i32(a,uint32(J)+24)=60
*_i64(a,uint32(J)+8)= -1
qQ= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(J)+20)=qQ
if l0!=0{goto eD
}
eE:switch l2{case 0,3:goto eF
default:}
eG: *_i32(a,uint32(J)+16)=1
goto R
j:qA=int32(*_u8(a,uint32(B)+4))
if qA&64!=0{goto m
}
qB= *_i32(a,uint32(B))
hg=qB-1
*_i32(a,uint32(B))=hg
if hg!=0{goto m
}
Fn11415(m,B)
a=m.M
qC=m.ExcPending
if qC!=0{goto a
}
goto m
et:c5=0
goto aW
eH:c5=0
goto aW
ev:c4=1
g9=g6-c4
if g9!=0{c2=c2+c4
c3=c3+c4
g6=g9
goto eu
}
goto eH
ex:he=2
*_u8(a,uint32(l0))=uint8(he)
*_u8(a,uint32(qv)+27)=uint8(he)
goto ey
ez:qJ= *_i32(a,uint32(aW)+68)
hk=qJ
goto eA
eB:qN= *_i32(a,uint32(aX)+68)
hm=qN
goto eC
eD:hn= *(*int32)(unsafe.Add(a,_consts[12]))
ho= *_i32(a,uint32(hn)+44)
*_i32(a,uint32(hn)+44)=ho+1
*_i32(a,uint32(J)+12)=ho
hp=4
*_u8(a,uint32(l0))=uint8(hp)
*_u8(a,uint32(J)+27)=uint8(hp)
qR= *_i32(a,uint32(J)+12)
*_i32(a,uint32(l0)+8)=qR
goto eE
eF:hq=2
*_u8(a,uint32(l0))=uint8(hq)
*_u8(a,uint32(J)+27)=uint8(hq)
goto eG
eI:Fn11863(m)
a=m.M
q8=m.ExcPending
if q8!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
dL:dh= -1
goto aQ
dM:dc=48
dd=e+16
de=1
eJ:qX= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(av)<=uint32(qX){goto eI
}
qY= *(*int32)(unsafe.Add(a,_consts[10]))
ht= *_i32(a,uint32(dd))
Fn11891(m,av+8,ht)
a=m.M
qZ=m.ExcPending
if qZ!=0{goto a
}
Fn11892(m,qY,av+8,ht)
a=m.M
q0=m.ExcPending
if q0!=0{goto a
}
hu=0
hv=Fn11847(m,hu,120,av+8,hu)
a=m.M
q1=m.ExcPending
if q1!=0{goto a
}
*_i32(a,uint32(hv)+12)=dc
*_i32(a,uint32(hv)+8)=de
hw=de+1
q2= *_i32(a,uint32(e)+8)
if uint32(hw)<uint32(q2){dc=dc+16
dd=dd+4
de=hw
goto eJ
}
goto dN
dO:q3= *_i32(a,uint32(aY)+68)
hy=q3
goto dP
dQ:hz= *(*int32)(unsafe.Add(a,_consts[12]))
hA= *_i32(a,uint32(hz)+44)
*_i32(a,uint32(hz)+44)=hA+1
*_i32(a,uint32(T)+12)=hA
hB=4
*_u8(a,uint32(l0))=uint8(hB)
*_u8(a,uint32(T)+27)=uint8(hB)
q7= *_i32(a,uint32(T)+12)
*_i32(a,uint32(l0)+8)=q7
goto dR
dS:hD=2
*_u8(a,uint32(l0))=uint8(hD)
*_u8(a,uint32(T)+27)=uint8(hD)
dh=hC
goto aQ
eK:Fn11863(m)
a=m.M
rX=m.ExcPending
if rX!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
Q:hJ= *_i32(a,uint32(e)+16)
rs=int32(*_u16(a,uint32(hJ)))
if rs!=129{K=U
goto l
}
rt=Fn11855(m,g+32,hJ)
a=m.M
ru=m.ExcPending
if ru!=0{goto a
}
if rt==0{K=U
goto l
}
ad= *_i32(a,uint32(g)+32)
hK= *_i32(a,uint32(ad)+24)
if hK!=0{goto eL
}
eM:rO=1
*_u8(a,uint32(g)+24)=uint8(rO)
rP= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(g)<=uint32(rP){goto eK
}
rQ= *(*int32)(unsafe.Add(a,_consts[10]))
hR= *_i32(a,uint32(e)+12)
Fn11891(m,g,hR)
a=m.M
rR=m.ExcPending
if rR!=0{goto a
}
Fn11892(m,rQ,g,hR)
a=m.M
rS=m.ExcPending
if rS!=0{goto a
}
rT=Fn11887(m,l0,189,g,g+24)
a=m.M
rU=m.ExcPending
if rU!=0{goto a
}
*_i32(a,uint32(rT)+16)=bO
K=0
goto l
dK:di= *_i32(a,uint32(e)+20)
hE=int32(*_u16(a,uint32(di)))
if hE!=257{goto eN
}
hF= *_i32(a,uint32(di)+8)
rd= *_i32(a,uint32(hF)+8)
re=int32(*_u16(a,uint32(hF)+2))
rf= *(*int32)(unsafe.Add(a,_consts[29]))
V=Fn11857(m,rd,re,g,1,rf)
a=m.M
rg=m.ExcPending
if rg!=0{goto a
}
rh=int32(*_u8(a,uint32(g)))
ri=Fn11858(m,g+24,V,rh)
a=m.M
rj=m.ExcPending
if rj!=0{goto a
}
rk= *_i32(a,uint32(V)+4)
hG=rk&64
if ri==0{goto eO
}
if hG!=0{goto aX
}
rn= *_i32(a,uint32(V))
hI=rn-1
*_i32(a,uint32(V))=hI
if hI!=0{goto aX
}
Fn11415(m,V)
a=m.M
ro=m.ExcPending
if ro!=0{goto a
}
aX:rp=Fn13668(m,g+24)
a=m.M
rq=m.ExcPending
if rq!=0{goto a
}
Fn13803(m,g+24)
a=m.M
rr=m.ExcPending
if rr!=0{goto a
}
bO=rp
goto Q
eN:if hE!=64{K=U
goto l
}
rb=Fn13668(m,di+8)
a=m.M
rc=m.ExcPending
if rc!=0{goto a
}
bO=rb
goto Q
eO:if hG!=0{K=U
goto l
}
rl= *_i32(a,uint32(V))
hH=rl-1
*_i32(a,uint32(V))=hH
if hH!=0{K=U
goto l
}
Fn11415(m,V)
a=m.M
rm=m.ExcPending
if rm!=0{goto a
}
K=U
goto l
S:Fn13315(m,aZ)
a=m.M
rV=m.ExcPending
if rV!=0{goto a
}
Fn13315(m,ad)
a=m.M
rW=m.ExcPending
if rW!=0{goto a
}
K=U
goto l
eL:aZ=Fn13257(m,hK)
a=m.M
rv=m.ExcPending
if rv!=0{goto a
}
*_i32(a,uint32(g)+8)=3
rw= *_i32(a,uint32(ad)+8)
hL=32-rw<<2&16
bP= *_i32(a,uint32(ad)+20)
if bO!=0{goto eP
}
if bP==0{goto B
}
rE= *_i32(a,uint32(ad)+16)
a1=rE
hO=bP
eQ:rF=int32(*_u8(a,uint32(a1+8)))
switch rF{case 0:goto aY
default:goto S
case 6:goto eR
}
B:Fn13315(m,ad)
a=m.M
rN=m.ExcPending
if rN!=0{goto a
}
*_i32(a,uint32(g)+32)=aZ
goto eM
eP:if bP==0{goto B
}
rx= *_i32(a,uint32(ad)+16)
a0=rx
hM=bP
eS:ry=int32(*_u8(a,uint32(a0+8)))
switch ry{case 0:goto T
default:goto S
case 4:goto eT
case 6:goto eU
}
eV:goto B
T:hN=hM-1
if hN!=0{a0=a0+hL
hM=hN
goto eS
}
goto eV
eT:Br= *_i64(a,uint32(a0))
rC=Fn13297(m,aZ,Br,g)
a=m.M
rD=m.ExcPending
if rD!=0{goto a
}
goto T
eU:rz= *_i32(a,uint32(a0))
rA=Fn13284(m,aZ,rz,g)
a=m.M
rB=m.ExcPending
if rB!=0{goto a
}
goto T
aY:hQ=hO-1
if hQ!=0{a1=a1+hL
hO=hQ
goto eQ
}
goto B
eR:bQ= *_i32(a,uint32(a1))
rG=int32(*_i8(a,uint32(bQ)+20))
if rG<=57{goto eW
}
hP=bQ
eX:rL=Fn13284(m,aZ,hP,g)
a=m.M
rM=m.ExcPending
if rM!=0{goto a
}
goto aY
eW:rH= *_i32(a,uint32(bQ)+16)
a2=0
rI=Fn13637(m,bQ+20,rH,a2,a2,a2,a2,a2)
a=m.M
rJ=m.ExcPending
if rJ!=0{goto a
}
if rI!=0{goto S
}
rK= *_i32(a,uint32(a1))
hP=rK
goto eX
dH:hS= -1
goto dI
aN:if C==0{goto aZ
}
Bt= *_i64(a,uint32(c)+20)
Bu=int64(*_u8(a,uint32(c+28)))
if Bt^8314045561161672039|(Bu^115)!=0{goto aZ
}
sh=m.G0
aw=sh-32
m.G0=aw
h3= *_i32(a,uint32(e)+8)
if h3==0{goto eY
}
if h3==1{goto eZ
}
bT= -1
U:m.G0=aw+32
f=bT
goto b
dr:hV=20
dk=0
if p==dk{do=dk
goto a0
}
dl=c+hV
dm=dj+hV
hW=p
e0:hX=int32(*_u8(a,uint32(dl)))
hY=int32(*_u8(a,uint32(dm)))
if hX==hY{goto e1
}
do=hX-hY
a0:if do==0{goto aM
}
goto ds
e1:dn=1
hZ=hW-dn
if hZ!=0{dl=dl+dn
dm=dm+dn
hW=hZ
goto e0
}
do=dk
goto a0
dt:sf= *_i32(a,uint32(c)+20)
sg=int32(*_u16(a,uint32(c+24)))
h2=sf^1702521203|(sg^26223)
goto du
aZ:if p!=16{goto a1
}
Bv= *_i64(a,uint32(c)+20)
Bw= *_i64(a,uint32(c+28))
if Bv^7812726533012088167|(Bw^8319100054834996325)!=0{goto a1
}
su= *_i32(a,uint32(e)+8)
if su!=0{dv= -1
goto a2
}
a5= *(*int32)(unsafe.Add(a,_consts[12]))
ds= *_i32(a,uint32(a5)+64)
*_i32(a,uint32(a5)+64)=ds+1
dt= *(*int32)(unsafe.Add(a,_consts[16]))
if uint32(ds)<uint32(dt){goto e2
}
*(*int32)(unsafe.Add(a,_consts[16]))=dt<<2
sw= *_i32(a,uint32(a5)+68)
ib=Fn11463(m,sw,dt*112)
a=m.M
sx=m.ExcPending
if sx!=0{goto a
}
*_i32(a,uint32(a5)+68)=ib
ic=ib
e3:af=ic+ds*28
*_i32(a,uint32(af)+24)=192
*_i64(a,uint32(af)+4)= -1
*_i64(a,uint32(af)+12)=4294967295
sy= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(af)+20)=sy
du=0
if l0==du{dv=du
goto a2
}
id= *(*int32)(unsafe.Add(a,_consts[12]))
ie= *_i32(a,uint32(id)+44)
*_i32(a,uint32(id)+44)=ie+1
*_i32(a,uint32(af)+12)=ie
ig=2
*_u8(a,uint32(l0))=uint8(ig)
*_u8(a,uint32(af)+27)=uint8(ig)
sz= *_i32(a,uint32(af)+12)
*_i32(a,uint32(l0)+8)=sz
dv=du
a2:f=dv
goto b
e4:Fn11863(m)
a=m.M
st=m.ExcPending
if st!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
eY:a4= *(*int32)(unsafe.Add(a,_consts[12]))
dp= *_i32(a,uint32(a4)+64)
*_i32(a,uint32(a4)+64)=dp+1
dq= *(*int32)(unsafe.Add(a,_consts[16]))
if uint32(dp)<uint32(dq){goto e5
}
*(*int32)(unsafe.Add(a,_consts[16]))=dq<<2
sj= *_i32(a,uint32(a4)+68)
h4=Fn11463(m,sj,dq*112)
a=m.M
sk=m.ExcPending
if sk!=0{goto a
}
*_i32(a,uint32(a4)+68)=h4
h5=h4
e6:ae=h5+dp*28
*_i32(a,uint32(ae)+24)=191
*_i64(a,uint32(ae)+4)= -1
*_i64(a,uint32(ae)+12)=4294967295
sl= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(ae)+20)=sl
dr=0
if l0==dr{bT=dr
goto U
}
h6= *(*int32)(unsafe.Add(a,_consts[12]))
h7= *_i32(a,uint32(h6)+44)
*_i32(a,uint32(h6)+44)=h7+1
*_i32(a,uint32(ae)+12)=h7
h8=2
*_u8(a,uint32(l0))=uint8(h8)
*_u8(a,uint32(ae)+27)=uint8(h8)
sm= *_i32(a,uint32(ae)+12)
*_i32(a,uint32(l0)+8)=sm
bT=dr
goto U
e5:si= *_i32(a,uint32(a4)+68)
h5=si
goto e6
eZ:sn= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(aw)<=uint32(sn){goto e4
}
so= *(*int32)(unsafe.Add(a,_consts[10]))
h9= *_i32(a,uint32(e)+12)
Fn11891(m,aw+8,h9)
a=m.M
sp=m.ExcPending
if sp!=0{goto a
}
Fn11892(m,so,aw+8,h9)
a=m.M
sq=m.ExcPending
if sq!=0{goto a
}
ia=0
sr=Fn11887(m,l0,191,aw+8,ia)
a=m.M
ss=m.ExcPending
if ss!=0{goto a
}
bT=ia
goto U
a1:if D==0{goto a3
}
sA= *_i32(a,uint32(c)+20)
sB= *_i32(a,uint32(c+23))
if sA^1953785191|(sB^1701869940)!=0{goto a3
}
sC=m.G0
ax=sC-32
m.G0=ax
sD= *_i32(a,uint32(e)+8)
if sD==1{goto e7
}
ij= -1
e8:m.G0=ax+32
f=ij
goto b
e2:sv= *_i32(a,uint32(a5)+68)
ic=sv
goto e3
a3:if p==13{goto e9
}
if L!=0{goto fa
}
if p!=16{goto C
}
BD= *_i64(a,uint32(c)+20)
BE= *_i64(a,uint32(c+28))
if BD^7308039795269333601|(BE^8319401308488818553)!=0{goto C
}
tt=m.G0
E=tt-48
m.G0=E
tu= *_i32(a,uint32(e)+8)
if tu==2{goto fb
}
iJ= -1
fc:m.G0=E+48
f=iJ
goto b
fd:Fn11863(m)
a=m.M
sK=m.ExcPending
if sK!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e7:sE= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(ax)<=uint32(sE){goto fd
}
sF= *(*int32)(unsafe.Add(a,_consts[10]))
ih= *_i32(a,uint32(e)+12)
Fn11891(m,ax+8,ih)
a=m.M
sG=m.ExcPending
if sG!=0{goto a
}
Fn11892(m,sF,ax+8,ih)
a=m.M
sH=m.ExcPending
if sH!=0{goto a
}
ii=0
sI=Fn11887(m,l0,193,ax+8,ii)
a=m.M
sJ=m.ExcPending
if sJ!=0{goto a
}
ij=ii
goto e8
C:if D==0{goto a4
}
tG= *_i32(a,uint32(c)+20)
tH= *_i32(a,uint32(c+23))
if tG^1769107571|(tH^1718906473)!=0{goto a4
}
tI=Fn11924(m,l0,e)
a=m.M
tJ=m.ExcPending
if tJ!=0{goto a
}
f=tI
goto b
e9:Bx= *_i64(a,uint32(c)+20)
ik=c+25
By= *_i64(a,uint32(ik))
if Bx^7887331678378423654|(By^8315740999501313390)==0{goto fe
}
Bz= *_i64(a,uint32(c)+20)
BA= *_i64(a,uint32(ik))
if Bz^8387223540435154278|(BA^8315740999501768039)!=0{goto C
}
ir= -1
az= *(*int32)(unsafe.Add(a,_consts[12]))
sS= *_i32(a,uint32(az)+8)
if sS==0{bV=ir
goto V
}
sT= *_i32(a,uint32(e)+8)
if sT!=0{bV=ir
goto V
}
dz= *_i32(a,uint32(az)+64)
*_i32(a,uint32(az)+64)=dz+1
dA= *(*int32)(unsafe.Add(a,_consts[16]))
if uint32(dz)<uint32(dA){goto ff
}
*(*int32)(unsafe.Add(a,_consts[16]))=dA<<2
sV= *_i32(a,uint32(az)+68)
is=Fn11463(m,sV,dA*112)
a=m.M
sW=m.ExcPending
if sW!=0{goto a
}
*_i32(a,uint32(az)+68)=is
it=is
fg:ah=it+dz*28
*_i32(a,uint32(ah)+24)=172
*_i64(a,uint32(ah)+4)= -1
*_i64(a,uint32(ah)+12)=4294967295
sX= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(ah)+20)=sX
dB=0
if l0==dB{bV=dB
goto V
}
iu= *(*int32)(unsafe.Add(a,_consts[12]))
iv= *_i32(a,uint32(iu)+44)
*_i32(a,uint32(iu)+44)=iv+1
*_i32(a,uint32(ah)+12)=iv
iw=2
*_u8(a,uint32(l0))=uint8(iw)
*_u8(a,uint32(ah)+27)=uint8(iw)
sY= *_i32(a,uint32(ah)+12)
*_i32(a,uint32(l0)+8)=sY
bV=dB
V:f=bV
goto b
fe:il= -1
ay= *(*int32)(unsafe.Add(a,_consts[12]))
sL= *_i32(a,uint32(ay)+8)
if sL==0{bU=il
goto W
}
sM= *_i32(a,uint32(e)+8)
if sM!=0{bU=il
goto W
}
dw= *_i32(a,uint32(ay)+64)
*_i32(a,uint32(ay)+64)=dw+1
dx= *(*int32)(unsafe.Add(a,_consts[16]))
if uint32(dw)<uint32(dx){goto fh
}
*(*int32)(unsafe.Add(a,_consts[16]))=dx<<2
sO= *_i32(a,uint32(ay)+68)
im=Fn11463(m,sO,dx*112)
a=m.M
sP=m.ExcPending
if sP!=0{goto a
}
*_i32(a,uint32(ay)+68)=im
in=im
fi:ag=in+dw*28
*_i32(a,uint32(ag)+24)=171
*_i64(a,uint32(ag)+4)= -1
*_i64(a,uint32(ag)+12)=4294967295
sQ= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(ag)+20)=sQ
dy=0
if l0==dy{bU=dy
goto W
}
io= *(*int32)(unsafe.Add(a,_consts[12]))
ip= *_i32(a,uint32(io)+44)
*_i32(a,uint32(io)+44)=ip+1
*_i32(a,uint32(ag)+12)=ip
iq=2
*_u8(a,uint32(l0))=uint8(iq)
*_u8(a,uint32(ag)+27)=uint8(iq)
sR= *_i32(a,uint32(ag)+12)
*_i32(a,uint32(l0)+8)=sR
bU=dy
W:f=bU
goto b
fh:sN= *_i32(a,uint32(ay)+68)
in=sN
goto fi
ff:sU= *_i32(a,uint32(az)+68)
it=sU
goto fg
fa:BB= *_i64(a,uint32(c)+20)
BC= *_i64(a,uint32(c+23))
if BB^7814694753348514401|(BC^7305798935038097761)!=0{goto C
}
sZ=m.G0
ai=sZ-32
m.G0=ai
aj= -1
s0= *(*int32)(unsafe.Add(a,_consts[12]))
s1= *_i32(a,uint32(s0)+8)
if s1==0{s=aj
goto f
}
s2= *_i32(a,uint32(e)+8)
if s2!=2{s=aj
goto f
}
dC= *_i32(a,uint32(e)+12)
s3=int32(*_u16(a,uint32(dC)))
if s3!=516{s=aj
goto f
}
bW= *_i32(a,uint32(dC)+8)
s4=int32(*_u16(a,uint32(bW)))
if s4!=64{s=aj
goto f
}
s5=int32(*_u8(a,uint32(bW)+16))
if s5!=6{s=aj
goto f
}
s6= *_i32(a,uint32(dC)+12)
s7=int32(*_u16(a,uint32(s6)))
if s7!=128{s=aj
goto f
}
s8= *_i32(a,uint32(e)+16)
s9=int32(*_u16(a,uint32(s8)))
if s9!=64{s=aj
goto f
}
ta= *_i32(a,uint32(bW)+8)
tb=int32(*_u16(a,uint32(bW)+2))
tc= *(*int32)(unsafe.Add(a,_consts[20]))
N=Fn11857(m,ta,tb,ai+31,0,tc)
a=m.M
td=m.ExcPending
if td!=0{goto a
}
te= *_i32(a,uint32(N)+16)
if te!=13{goto v
}
ix= *_i32(a,uint32(e)+16)
tf= *_i32(a,uint32(e)+12)
tg= *_i32(a,uint32(tf)+12)
iy=N+20
iz=8575083
if iy==iz{goto fj
}
dD=iy
dE=iz
iA=13
fk:th=int32(*_u8(a,uint32(dD)))
iB=int32(*_u8(a,uint32(th)+uint32(_consts[15])))
ti=int32(*_u8(a,uint32(dE)))
iC=int32(*_u8(a,uint32(ti)+uint32(_consts[15])))
if iB==iC{goto fl
}
dG=iB-iC
a5:if dG!=0{goto v
}
tj= *_i32(a,uint32(tg)+8)
if tj!=0{goto v
}
tk=int32(*_u8(a,uint32(ix)+16))
if tk!=4{goto v
}
mx= *_i64(a,uint32(ix)+8)
if mx<0{goto v
}
*_i32(a,uint32(ai)+16)=4
*_i64(a,uint32(ai)+8)=mx
tl=1
*_u8(a,uint32(ai))=uint8(tl)
bX=0
tm=Fn11887(m,l0,172,ai,bX)
a=m.M
tn=m.ExcPending
if tn!=0{goto a
}
to=int32(*_u8(a,uint32(N)+4))
if to&64!=0{s=bX
goto f
}
tp= *_i32(a,uint32(N))
iE=tp-1
*_i32(a,uint32(N))=iE
if iE==0{iG=bX
goto a6
}
s=bX
f:m.G0=ai+32
f=s
goto b
a6:Fn11415(m,N)
a=m.M
ts=m.ExcPending
if ts!=0{goto a
}
s=iG
goto f
v:dH= -1
tq=int32(*_u8(a,uint32(N)+4))
if tq&64!=0{s=dH
goto f
}
tr= *_i32(a,uint32(N))
iF=tr-1
*_i32(a,uint32(N))=iF
if iF!=0{s=dH
goto f
}
iG=dH
goto a6
fj:dG=0
goto a5
fm:dG=0
goto a5
fl:dF=1
iD=iA-dF
if iD!=0{dD=dD+dF
dE=dE+dF
iA=iD
goto fk
}
goto fm
a7:Fn11863(m)
a=m.M
tF=m.ExcPending
if tF!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
fb:tv= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(E)<=uint32(tv){goto a7
}
tw= *(*int32)(unsafe.Add(a,_consts[10]))
iH= *_i32(a,uint32(e)+12)
Fn11891(m,E,iH)
a=m.M
tx=m.ExcPending
if tx!=0{goto a
}
Fn11892(m,tw,E,iH)
a=m.M
ty=m.ExcPending
if ty!=0{goto a
}
tz= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(E)<=uint32(tz){goto a7
}
tA= *(*int32)(unsafe.Add(a,_consts[10]))
iI= *_i32(a,uint32(e)+16)
Fn11891(m,E+24,iI)
a=m.M
tB=m.ExcPending
if tB!=0{goto a
}
Fn11892(m,tA,E+24,iI)
a=m.M
tC=m.ExcPending
if tC!=0{goto a
}
tD=Fn11887(m,l0,194,E,E+24)
a=m.M
tE=m.ExcPending
if tE!=0{goto a
}
iJ=0
goto fc
a4:if p!=6{goto a8
}
tK= *_i32(a,uint32(c)+20)
tL=int32(*_u16(a,uint32(c+24)))
if tK^1852404336|(tL^26228)!=0{goto a8
}
tM=m.G0
l=tM-48
m.G0=l
tN= *_i32(a,uint32(e)+8)
if tN!=1{goto a9
}
Fn11853(m,e+12)
a=m.M
tO=m.ExcPending
if tO!=0{goto a
}
iK= -1
aA= *_i32(a,uint32(e)+12)
tP=int32(*_u16(a,uint32(aA)))
if tP!=64{a6=iK
goto D
}
tQ=int32(*_u8(a,uint32(aA)+16))
if tQ!=6{a6=iK
goto D
}
iL= *_i32(a,uint32(aA)+8)
tR= *_i32(a,uint32(iL)+16)
tS=Fn37982(m,iL+20,37,tR)
a=m.M
if tS!=0{goto a9
}
tT= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(l)<=uint32(tT){goto fn
}
tU= *(*int32)(unsafe.Add(a,_consts[10]))
Fn11891(m,l+24,aA)
a=m.M
tV=m.ExcPending
if tV!=0{goto a
}
Fn11892(m,tU,l+24,aA)
a=m.M
tW=m.ExcPending
if tW!=0{goto a
}
dI=0
tX=Fn11847(m,dI,136,l+24,dI)
a=m.M
tY=m.ExcPending
if tY!=0{goto a
}
tZ=1
*_u8(a,uint32(l0))=uint8(tZ)
t0= *_i32(a,uint32(aA)+8)
BF=int64(*_u32(a,uint32(t0)+16))
*_i32(a,uint32(l0)+16)=4
*_i64(a,uint32(l0)+8)=BF
a6=dI
D:m.G0=l+48
f=a6
goto b
a8:dJ= *_i32(a,uint32(hU)+52)
if dJ!=c{goto fo
}
fp:ug=m.G0
aB=ug-32
m.G0=aB
uh= *_i32(a,uint32(e)+8)
if uh==1{goto fq
}
iV= -1
fr:m.G0=aB+32
f=iV
goto b
fn:Fn11863(m)
a=m.M
ue=m.ExcPending
if ue!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a9:t1=Fn11924(m,l+24,e)
a=m.M
t2=m.ExcPending
if t2!=0{goto a
}
if t1!=0{a6= -1
goto D
}
t3=int32(*_u8(a,uint32(l)+24))
if t3!=1{goto fs
}
iN=0
ua=Fn11847(m,iN,136,l+24,iN)
a=m.M
ub=m.ExcPending
if ub!=0{goto a
}
uc=1
*_u8(a,uint32(l0))=uint8(uc)
ud= *_i32(a,uint32(l)+32)
BG=int64(*_u32(a,uint32(ud)+16))
*_i64(a,uint32(l0)+8)=BG
*_i32(a,uint32(l0)+16)=4
ft:a6=0
goto D
fs:t4=Fn11887(m,l,167,l+24,0)
a=m.M
t5=m.ExcPending
if t5!=0{goto a
}
iM=0
t6=Fn11847(m,iM,136,l+24,iM)
a=m.M
t7=m.ExcPending
if t7!=0{goto a
}
t8=Fn11887(m,l0,121,l,0)
a=m.M
t9=m.ExcPending
if t9!=0{goto a
}
goto ft
ba:if C==0{goto O
}
BH= *_i64(a,uint32(c)+20)
BI=int64(*_u8(a,uint32(c+28)))
if BH^7020372369071043169|(BI^112)!=0{goto O
}
up=m.G0
d=up-224
m.G0=d
bY= -1
uq= *(*int32)(unsafe.Add(a,_consts[12]))
ur= *_i32(a,uint32(uq)+4)
if ur<0{y=bY
goto h
}
us= *_i32(a,uint32(e)+8)
if us!=2{y=bY
goto h
}
t= *_i32(a,uint32(e)+12)
iW=int32(*_u16(a,uint32(t)))
if base.B2i32(iW!=770)&base.B2i32(iW!=516)!=0{y=bY
goto h
}
ut=int32(*_u16(a,uint32(t)))
if ut!=516{goto fu
}
iX=12
fv:iY= *_i32(a,uint32(iX+t))
uu=int32(*_u16(a,uint32(iY)))
if uu!=3{y=bY
goto h
}
iZ= *_i32(a,uint32(iY)+16)
i0= *_i32(a,uint32(iZ)+8)
if i0!=0{goto fw
}
fx:ux=int32(*_u16(a,uint32(t)))
if ux!=770{goto bb
}
dQ= *_i32(a,uint32(t)+8)
uy=int32(*_u16(a,uint32(dQ)))
if uy!=64{goto bc
}
uz=int32(*_u8(a,uint32(dQ)+16))
if uz!=6{goto bc
}
aC= *_i32(a,uint32(dQ)+8)
i7= *_i32(a,uint32(aC)+16)
i8= *(*int32)(unsafe.Add(a,_consts[11]))
i9= *_i32(a,uint32(i8)+260)
dR= *_i32(a,uint32(i9)+16)
if i7==dR{goto fy
}
a7=i7
dS=i8
fz:jb= *_i32(a,uint32(dS)+264)
uD= *_i32(a,uint32(jb)+16)
if uD==a7{goto fA
}
bZ=a7
jd=dS
fB:je= *_i32(a,uint32(jd)+84)
uH= *_i32(a,uint32(je)+16)
if uH!=bZ{goto fC
}
jf=20
uI=Fn13678(m,aC+jf,bZ,je+jf,bZ)
a=m.M
if uI!=0{goto fD
}
jg=3
fE:b0=jg
X:if b0==0{goto fF
}
uN=int32(*_u16(a,uint32(t)))
if uN!=770{goto bb
}
bc:uO= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(d)<=uint32(uO){goto Y
}
uP= *(*int32)(unsafe.Add(a,_consts[10]))
jj= *_i32(a,uint32(t)+8)
Fn11891(m,d+176,jj)
a=m.M
uQ=m.ExcPending
if uQ!=0{goto a
}
Fn11892(m,uP,d+176,jj)
a=m.M
uR=m.ExcPending
if uR!=0{goto a
}
BJ= *_i64(a,uint32(d)+176)
*_i64(a,uint32(d)+200)=BJ
BK= *_i64(a,uint32(d)+184)
*_i64(a,uint32(d)+208)=BK
BL= *_i64(a,uint32(d)+192)
*_i64(a,uint32(d)+216)=BL
uS=int32(*_u8(a,uint32(d)+176))
if uint32((uS-1)&255)<2{goto Z
}
uT=Fn11887(m,d+200,31,d+176,0)
a=m.M
uU=m.ExcPending
if uU!=0{goto a
}
Z:jk=int32(*_u16(a,uint32(t)))
uW=base.B2i32(jk!=516)
aD= *_i32(a,uint32(t+uW<<2)+8)
if jk!=516{goto aa
}
uX=int32(*_u16(a,uint32(aD)))
if uX!=64{goto aa
}
uY=int32(*_u8(a,uint32(aD)+16))
if uY!=6{goto aa
}
uZ=0
*_u8(a,uint32(d)+176)=uint8(uZ)
bd:jm= *(*int32)(unsafe.Add(a,_consts[12]))
jn= *_i32(a,uint32(jm)+44)
*_i32(a,uint32(jm)+44)=jn+1
u7=2
*_u8(a,uint32(d)+152)=uint8(u7)
*_i32(a,uint32(d)+160)=jn
u8=Fn11647(m,d+152)
a=m.M
u9=m.ExcPending
if u9!=0{goto a
}
dT=Fn11919(m,t,u8)
a=m.M
va=m.ExcPending
if va!=0{goto a
}
if dT==0{goto ab
}
vb= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(d)<=uint32(vb){goto Y
}
vc= *(*int32)(unsafe.Add(a,_consts[10]))
jo= *_i32(a,uint32(e)+16)
Fn11891(m,d+128,jo)
a=m.M
vd=m.ExcPending
if vd!=0{goto a
}
Fn11892(m,vc,d+128,jo)
a=m.M
ve=m.ExcPending
if ve!=0{goto a
}
vf=int32(*_u8(a,uint32(d)+128))
if vf!=1{goto ac
}
jp=int32(*_u8(a,uint32(d)+145))
vg=int32(*_u8(a,uint32(d)+144))
if vg==7{goto fG
}
if jp&255==0{goto ab
}
jq= *_i32(a,uint32(d)+136)
vh= *_i32(a,uint32(jq))
jr=vh-1
*_i32(a,uint32(jq))=jr
if jr!=0{goto ab
}
vi= *_i32(a,uint32(d)+136)
Fn13802(m,vi)
a=m.M
vj=m.ExcPending
if vj!=0{goto a
}
ab:b1= -1
js= *(*int32)(unsafe.Add(a,_consts[12]))
vk= *_i32(a,uint32(js)+44)
jt=1
*_i32(a,uint32(js)+44)=vk-jt
vl=int32(*_u8(a,uint32(d)+176))
if vl!=jt{goto ad
}
vm=int32(*_u8(a,uint32(d)+193))
if vm==0{goto ad
}
dU= *_i32(a,uint32(d)+184)
vn= *_i32(a,uint32(dU))
ju=vn-1
*_i32(a,uint32(dU))=ju
if ju!=0{goto ad
}
Fn13802(m,dU)
a=m.M
vo=m.ExcPending
if vo!=0{goto a
}
ad:vp=int32(*_u8(a,uint32(d)+200))
if vp!=1{y=b1
goto h
}
vq=int32(*_u8(a,uint32(d)+217))
if vq==0{y=b1
goto h
}
dV= *_i32(a,uint32(d)+208)
vr= *_i32(a,uint32(dV))
jv=vr-1
*_i32(a,uint32(dV))=jv
if jv!=0{y=b1
goto h
}
Fn13802(m,dV)
a=m.M
vs=m.ExcPending
if vs!=0{goto a
}
y=b1
h:m.G0=d+224
f=y
goto b
fo:uf= *_i32(a,uint32(dJ)+16)
if p!=uf{goto ba
}
iO=20
dK=0
if p==dK{dO=dK
goto be
}
dL=c+iO
dM=dJ+iO
iP=p
fH:iQ=int32(*_u8(a,uint32(dL)))
iR=int32(*_u8(a,uint32(dM)))
if iQ==iR{goto fI
}
dO=iQ-iR
be:if dO!=0{goto ba
}
goto fp
fI:dN=1
iS=iP-dN
if iS!=0{dL=dL+dN
dM=dM+dN
iP=iS
goto fH
}
dO=dK
goto be
fJ:Fn11863(m)
a=m.M
uo=m.ExcPending
if uo!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
fq:ui= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(aB)<=uint32(ui){goto fJ
}
uj= *(*int32)(unsafe.Add(a,_consts[10]))
iT= *_i32(a,uint32(e)+12)
Fn11891(m,aB+8,iT)
a=m.M
uk=m.ExcPending
if uk!=0{goto a
}
Fn11892(m,uj,aB+8,iT)
a=m.M
ul=m.ExcPending
if ul!=0{goto a
}
iU=0
um=Fn11887(m,l0,110,aB+8,iU)
a=m.M
un=m.ExcPending
if un!=0{goto a
}
iV=iU
goto fr
Y:Fn11863(m)
a=m.M
wS=m.ExcPending
if wS!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
fu:iX=16
goto fv
fK:y= -1
goto h
fw:dP=iZ+12
i1=i0
fL:i2= *_i32(a,uint32(dP))
i3=int32(*_u16(a,uint32(i2)))
if i3==549{goto fM
}
i4=i3
fN:i5=i4&65535
if base.B2i32(i5!=64)&base.B2i32(i5!=4)!=0{goto fK
}
i6=i1-1
if i6!=0{dP=dP+4
i1=i6
goto fL
}
goto fx
fM:uv= *_i32(a,uint32(i2)+12)
uw=int32(*_u16(a,uint32(uv)))
i4=uw
goto fN
bb:uV=0
*_u8(a,uint32(d)+200)=uint8(uV)
goto Z
fy:ja=20
uA=Fn13678(m,aC+ja,dR,i9+ja,dR)
a=m.M
if uA!=0{uB= *(*int32)(unsafe.Add(a,_consts[11]))
uC= *_i32(a,uint32(aC)+16)
a7=uC
dS=uB
goto fz
}
b0=1
goto X
fA:jc=20
uE=Fn13678(m,aC+jc,a7,jb+jc,a7)
a=m.M
if uE!=0{uF= *(*int32)(unsafe.Add(a,_consts[11]))
uG= *_i32(a,uint32(aC)+16)
bZ=uG
jd=uF
goto fB
}
b0=2
goto X
fC:b0=0
goto X
fD:jg=0
goto fE
fF:uJ=1
*_u8(a,uint32(d)+200)=uint8(uJ)
uK= *_i32(a,uint32(t)+8)
jh=Fn11859(m,uK)
a=m.M
uL=m.ExcPending
if uL!=0{goto a
}
*_i32(a,uint32(d)+208)=jh
uM= *_i32(a,uint32(jh)+4)
if uM&64!=0{goto fO
}
ji=262
fP: *_i32(a,uint32(d)+216)=ji
goto Z
fO:ji=6
goto fP
aa:u0= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(d)<=uint32(u0){goto Y
}
u1= *(*int32)(unsafe.Add(a,_consts[10]))
Fn11891(m,d+152,aD)
a=m.M
u2=m.ExcPending
if u2!=0{goto a
}
Fn11892(m,u1,d+152,aD)
a=m.M
u3=m.ExcPending
if u3!=0{goto a
}
u4=int32(*_u8(a,uint32(d)+152))
jl=1
if uint32((u4-jl)&255)<=uint32(jl){goto fQ
}
u5=Fn11887(m,d+176,31,d+152,0)
a=m.M
u6=m.ExcPending
if u6!=0{goto a
}
goto bd
fQ:BM= *_i64(a,uint32(d)+168)
*_i64(a,uint32(d)+192)=BM
BN= *_i64(a,uint32(d)+160)
*_i64(a,uint32(d)+184)=BN
BO= *_i64(a,uint32(d)+152)
*_i64(a,uint32(d)+176)=BO
goto bd
ac:vu=1
*_u8(a,uint32(d)+104)=uint8(vu)
*_i32(a,uint32(d)+112)=c
vv=int32(*_u8(a,uint32(c)+4))
if vv&64!=0{goto fR
}
vw= *_i32(a,uint32(c))
*_i32(a,uint32(c))=vw+1
jx=262
fS: *_i32(a,uint32(d)+120)=jx
dW=Fn11847(m,0,211,d+104,d+128)
a=m.M
vx=m.ExcPending
if vx!=0{goto a
}
*_i32(a,uint32(dW)+16)=131079
*_i32(a,uint32(dW)+20)=os
jy= *(*int32)(unsafe.Add(a,_consts[22]))
my= *_i64(a,uint32(c)+8)
if my==0{goto fT
}
fp=my
fU:dX= *_i32(a,uint32(jy)+16)
vy= *_i32(a,uint32(jy)+12)
jz= *_i32(a,uint32(dX+(vy|base.I32_wrap_i64(fp))<<2))
if jz== -1{goto fV
}
dY=jz+dX
jA= *_i32(a,uint32(dY)+24)
if jA==c{d0=dY
goto bf
}
b2=dY
b3=jA
fW:BR= *_i64(a,uint32(b2)+16)
if BR!=fp{goto ae
}
if b3==0{goto ae
}
jB= *_i32(a,uint32(b3)+16)
vz= *_i32(a,uint32(c)+16)
if jB!=vz{goto ae
}
vA=Fn37983(m,b3+20,c+20,jB)
a=m.M
if vA==0{d0=b2
goto bf
}
ae:jC= *_i32(a,uint32(b2)+12)
if jC== -1{goto fX
}
dZ=jC+dX
jD= *_i32(a,uint32(dZ)+24)
if jD!=c{b2=dZ
b3=jD
goto fW
}
d0=dZ
bf:d1=d0
bg:vB=28088596
vC= *(*int32)(unsafe.Add(a,_consts[12]))
vD= *_i32(a,uint32(vC)+124)
vE= *_i32(a,uint32(dW)+4)
vF= *(*int32)(unsafe.Add(a,_consts[22]))
vG= *_i32(a,uint32(vF)+16)
*_i32(a,uint32(vD+vE<<4)+12)=(d1-vG)>>5
a8= *(*int32)(unsafe.Add(a,_consts[12]))
d2= *_i32(a,uint32(a8)+64)
*_i32(a,uint32(a8)+64)=d2+1
d3= *(*int32)(unsafe.Add(a,_consts[16]))
if uint32(d2)<uint32(d3){goto fY
}
*(*int32)(unsafe.Add(a,_consts[16]))=d3<<2
vI= *_i32(a,uint32(a8)+68)
jE=Fn11463(m,vI,d3*112)
a=m.M
vJ=m.ExcPending
if vJ!=0{goto a
}
*_i32(a,uint32(a8)+68)=jE
jF=jE
fZ:ak=jF+d2*28
*_i32(a,uint32(ak)+24)=71
*_i64(a,uint32(ak)+4)= -1
*_i64(a,uint32(ak)+12)=4294967295
vK= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(ak)+20)=vK
if l0!=0{goto f0
}
f1:vM= *(*int32)(unsafe.Add(a,_consts[12]))
vN= *_i32(a,uint32(vM)+64)
jJ=0
vO=Fn11847(m,d+56,77,d+128,jJ)
a=m.M
vP=m.ExcPending
if vP!=0{goto a
}
vQ=28088696
vR= *(*int32)(unsafe.Add(a,_consts[30]))
vS=28088700
jK= *(*int32)(unsafe.Add(a,_consts[31]))
*(*int32)(unsafe.Add(a,_consts[30]))=jK
jL=jK+1
*(*int32)(unsafe.Add(a,_consts[31]))=jL
*_i32(a,uint32(d)+16)=0
*_i64(a,uint32(d)+8)=0
vT=28088704
vU= *(*int32)(unsafe.Add(a,_consts[32]))
jM=Fn11463(m,vU,jL*20)
a=m.M
vV=m.ExcPending
if vV!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[32]))=jM
vW= *(*int32)(unsafe.Add(a,_consts[31]))
jN=20
d4=jM+vW*jN
vX=0
*_u8(a,uint32(d4-4))=uint8(vX)
*_i32(a,uint32(d4-8))=vR
jO=int32(*_u8(a,uint32(d)+56))
if jO&6!=0{goto f2
}
jP=jJ
jQ= -1
f3: *_i32(a,uint32(d4-jN))=jQ
*_u8(a,uint32(d)+8)=uint8(jP)
v1=Fn13753(m,28088568,d+8)
a=m.M
v2=m.ExcPending
if v2!=0{goto a
}
v3= *(*int32)(unsafe.Add(a,_consts[12]))
d5= *_i32(a,uint32(v3)+64)
v4=Fn11887(m,d+80,78,d+56,d+152)
a=m.M
v5=m.ExcPending
if v5!=0{goto a
}
v6=int32(*_u8(a,uint32(d)+176))
switch v6{case 0:aE=aD
goto bh
case 1:goto f4
default:}
v9=Fn11887(m,d+8,167,d+176,0)
a=m.M
wa=m.ExcPending
if wa!=0{goto a
}
wb=Fn11647(m,d+8)
a=m.M
wc=m.ExcPending
if wc!=0{goto a
}
aE=wb
bh:jR=int32(*_u16(a,uint32(t)))
if jR!=770{goto f5
}
wg=int32(*_u8(a,uint32(d)+200))
if wg==1{goto f6
}
wj=Fn11887(m,d+8,167,d+200,0)
a=m.M
wk=m.ExcPending
if wk!=0{goto a
}
wl=Fn11647(m,d+8)
a=m.M
wm=m.ExcPending
if wm!=0{goto a
}
d6=wl
f7:wn=Fn11656(m,770,d6,aE,dT)
a=m.M
wo=m.ExcPending
if wo!=0{goto a
}
Fn11875(m,d+32,wn)
a=m.M
wp=m.ExcPending
if wp!=0{goto a
}
Fn11670(m,d6)
a=m.M
wq=m.ExcPending
if wq!=0{goto a
}
bi:if aD!=aE{goto f8
}
f9:jS=Fn11847(m,0,72,d+32,d+80)
a=m.M
ws=m.ExcPending
if ws!=0{goto a
}
jT=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(jS)+27)=uint8(jT)
jU=l0+8
if jT==1{goto ga
}
wv= *_i32(a,uint32(jU))
jV=wv
gb: *_i32(a,uint32(jS)+12)=jV
a9= *(*int32)(unsafe.Add(a,_consts[12]))
d7= *_i32(a,uint32(a9)+64)
*_i32(a,uint32(a9)+64)=d7+1
d8= *(*int32)(unsafe.Add(a,_consts[16]))
if uint32(d7)<uint32(d8){goto gc
}
*(*int32)(unsafe.Add(a,_consts[16]))=d8<<2
wx= *_i32(a,uint32(a9)+68)
jW=Fn11463(m,wx,d8*112)
a=m.M
wy=m.ExcPending
if wy!=0{goto a
}
*_i32(a,uint32(a9)+68)=jW
jX=jW
gd:d9=28
ba=jX+d7*d9
*_i32(a,uint32(ba)+24)=42
*_i64(a,uint32(ba)+4)= -1
*_i64(a,uint32(ba)+12)=4294967295
wz= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(ba)+4)=d5
*_i32(a,uint32(ba)+20)=wz
wA=28088596
jY= *(*int32)(unsafe.Add(a,_consts[12]))
wB= *_i32(a,uint32(jY)+68)
jZ= *_i32(a,uint32(jY)+64)
*_i32(a,uint32(wB+vN*d9)+8)=jZ
j0= *(*int32)(unsafe.Add(a,_consts[12]))
wC= *_i32(a,uint32(j0)+68)
*_i32(a,uint32(wC+d5*d9)+16)=jZ
wD= *(*int32)(unsafe.Add(a,_consts[32]))
wE=28088696
wF= *(*int32)(unsafe.Add(a,_consts[30]))
ea=wD+wF*20
wG= *_i32(a,uint32(j0)+64)
*_i32(a,uint32(ea)+8)=wG
*_i32(a,uint32(ea)+4)=d5
wH= *_i32(a,uint32(ea)+12)
*(*int32)(unsafe.Add(a,_consts[30]))=wH
wI=28088568
wJ= *(*int32)(unsafe.Add(a,_consts[33]))
*(*int32)(unsafe.Add(a,_consts[33]))=wJ-1
b4=0
wK=Fn11847(m,b4,127,d+56,b4)
a=m.M
wL=m.ExcPending
if wL!=0{goto a
}
wM=int32(*_u8(a,uint32(d)+176))
if 2<=uint32(wM){goto ge
}
gf:wP=int32(*_u8(a,uint32(d)+200))
if uint32(wP)<2{y=b4
goto h
}
j2=0
wQ=Fn11847(m,j2,70,d+200,j2)
a=m.M
wR=m.ExcPending
if wR!=0{goto a
}
y=b4
goto h
fG:if jp&255==0{goto ac
}
jw= *_i32(a,uint32(d)+136)
vt= *_i32(a,uint32(jw))
*_i32(a,uint32(jw))=vt+1
goto ac
fR:jx=6
goto fS
fT:BP=Fn13772(m,c)
a=m.M
BQ= *_i64(a,uint32(c)+8)
fp=BQ
goto fU
fV:d1=0
goto bg
fX:d1=0
goto bg
fY:vH= *_i32(a,uint32(a8)+68)
jF=vH
goto fZ
f0:jG= *(*int32)(unsafe.Add(a,_consts[12]))
jH= *_i32(a,uint32(jG)+44)
*_i32(a,uint32(jG)+44)=jH+1
*_i32(a,uint32(ak)+12)=jH
jI=2
*_u8(a,uint32(l0))=uint8(jI)
*_u8(a,uint32(ak)+27)=uint8(jI)
vL= *_i32(a,uint32(ak)+12)
*_i32(a,uint32(l0)+8)=vL
goto f1
f2: *_u8(a,uint32(d)+9)=uint8(jO)
vY= *_i32(a,uint32(d)+64)
*_i32(a,uint32(d)+12)=vY
vZ= *(*int32)(unsafe.Add(a,_consts[12]))
v0= *_i32(a,uint32(vZ)+64)
jP=127
jQ=v0
goto f3
f4:v7=Fn11647(m,d+176)
a=m.M
v8=m.ExcPending
if v8!=0{goto a
}
aE=v7
goto bh
f5:if jR!=516{goto bi
}
wd=Fn11653(m,516,aE,dT)
a=m.M
we=m.ExcPending
if we!=0{goto a
}
Fn11875(m,d+32,wd)
a=m.M
wf=m.ExcPending
if wf!=0{goto a
}
goto bi
f6:wh=Fn11647(m,d+200)
a=m.M
wi=m.ExcPending
if wi!=0{goto a
}
d6=wh
goto f7
f8:Fn11670(m,aE)
a=m.M
wr=m.ExcPending
if wr!=0{goto a
}
goto f9
ga:wt=Fn11872(m,jU)
a=m.M
wu=m.ExcPending
if wu!=0{goto a
}
jV=wt
goto gb
gc:ww= *_i32(a,uint32(a9)+68)
jX=ww
goto gd
ge:j1=0
wN=Fn11847(m,j1,70,d+176,j1)
a=m.M
wO=m.ExcPending
if wO!=0{goto a
}
goto gf
gg:u=A
goto e
P:j9=b6+8
ka= *_i32(a,uint32(j9))
if ka!=0{b6=j9
j4=ka
goto dz
}
goto gg
dA:wW= *_i32(a,uint32(o)+4)
if wW&16384!=0{goto P
}
goto dB
dD:j8= -1
goto dE
dv:kc=6
goto dw
dx:w7= *(*int32)(unsafe.Add(a,_consts[12]))
w8= *_i32(a,uint32(w7)+124)
w9= *_i32(a,uint32(kd)+8)
xa= *(*int32)(unsafe.Add(a,_consts[22]))
xb= *_i32(a,uint32(xa)+16)
*_i32(a,uint32(w8+w9<<4)+12)=(aQ-xb)>>5
goto dy
cn:xg=int32(*_u8(a,uint32(W)+2))
if xg&1==0{goto cm
}
goto co
cp:xm=Fn11887(m,b+72,31,b+96,0)
a=m.M
xn=m.ExcPending
if xn!=0{goto a
}
goto cq
cr:ee= *_i32(a,uint32(W)+8)
xq=int32(*_u16(a,uint32(W)))
switch xq-768{case 0:goto gh
case 1:goto gi
case 2:goto gj
default:}
xr=Fn11653(m,516,ee,b7)
a=m.M
xs=m.ExcPending
if xs!=0{goto a
}
bc=xr
goto H
gi:base.Wasm_trap_unreachable()
for{}
gh:xw= *_i32(a,uint32(W)+12)
xx=Fn11656(m,768,ee,xw,b7)
a=m.M
xy=m.ExcPending
if xy!=0{goto a
}
bc=xx
goto H
gj:xt= *_i32(a,uint32(W)+12)
xu=Fn11656(m,770,ee,xt,b7)
a=m.M
xv=m.ExcPending
if xv!=0{goto a
}
bc=xu
goto H
cs:xH= *_i32(a,uint32(bd)+68)
kj=xH
goto ct
cu:xL=int32(*_u8(a,uint32(b)+113))
if xL!=0{goto gk
}
gl:km=1
*_u8(a,uint32(al)+25)=uint8(km)
be= *(*int32)(unsafe.Add(a,_consts[12]))
bf= *_i32(a,uint32(be)+116)
*_i32(a,uint32(be)+116)=bf+km
eh= *(*int32)(unsafe.Add(a,_consts[26]))
if uint32(bf)<uint32(eh){goto cl
}
kn=eh
ko=eh<<4
gm:kp=ko+256
ei=kn+16
if uint32(ei)<=uint32(bf){kn=ei
ko=kp
goto gm
}
*(*int32)(unsafe.Add(a,_consts[26]))=ei
xN= *_i32(a,uint32(be)+124)
kq=Fn11463(m,xN,kp)
a=m.M
xO=m.ExcPending
if xO!=0{goto a
}
*_i32(a,uint32(be)+124)=kq
ks=kq
goto aA
gk:kl= *_i32(a,uint32(b)+104)
xM= *_i32(a,uint32(kl))
*_i32(a,uint32(kl))=xM+1
goto gl
bj:zI= *(*int32)(unsafe.Add(a,_consts[17]))
lS=m.T0[zI].(func(*base.Module,int32)int32)(m,P)
a=m.M
zJ=m.ExcPending
if zJ!=0{goto a
}
zK= *_i32(a,uint32(lS)+4)
e4=lR+bk<<4
*_i32(a,uint32(e4)+12)=0
*_i32(a,uint32(e4))=lS
if(yD|zK)&64!=0{goto gn
}
lT=262
gp: *_i32(a,uint32(e4)+8)=lT
*_i32(a,uint32(aH)+8)=bh
*_i32(a,uint32(aH)+4)=bk
zL=int32(*_u16(a,uint32(aF)))
if zL&65534==64{goto gq
}
lU=4
gr:zM= *_i32(a,uint32(aF+lU))
zN=Fn11918(m,l0,kB,0,zM,0)
a=m.M
zO=m.ExcPending
if zO!=0{goto a
}
G=0
H=b
goto i
b8:Fn13872(m,64,8850268,0)
a=m.M
zH=m.ExcPending
if zH!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
gs:zG= *_i32(a,uint32(bj)+124)
lR=zG
goto bj
gt: *_i32(a,uint32(b)+20)=aG
*_i32(a,uint32(b)+16)=P
if kV!=0{goto gu
}
lQ=8515688
gv: *_i32(a,uint32(b)+24)=lQ
Fn13872(m,64,9521056,b+16)
a=m.M
zF=m.ExcPending
if zF!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
bk: *_i32(a,uint32(b)+40)=eu
*_i32(a,uint32(b)+36)=aG
*_i32(a,uint32(b)+32)=P
Fn13872(m,64,9522076,b+32)
a=m.M
zE=m.ExcPending
if zE!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
gw: *_i32(a,uint32(b)+4)=aG
*_i32(a,uint32(b))=P
Fn13872(m,64,8806838,b)
a=m.M
zD=m.ExcPending
if zD!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
gx:Fn13872(m,64,8796199,0)
a=m.M
zC=m.ExcPending
if zC!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
gy:Fn13872(m,64,8876030,0)
a=m.M
zB=m.ExcPending
if zB!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b3:kA=1
goto b4
b5:yj= *(*int32)(unsafe.Add(a,_consts[14]))
if yj==0{goto gy
}
kB= *_i32(a,uint32(l1)+16)
yk=int32(*_u16(a,uint32(kB)))
if yk==3{goto gx
}
kC= *_i32(a,uint32(O)+12)
kD=kC+8
yl=int32(*_u8(a,uint32(kC)+16))
if yl==6{goto gz
}
yo=Fn13655(m,kD)
a=m.M
yp=m.ExcPending
if yp!=0{goto a
}
P=yo
bl:kE= -1
aG= *_i32(a,uint32(aF)+8)
yq= *_i32(a,uint32(aG)+16)
if yq!=3{bh=kE
goto af
}
ca=aG+20
kF=8515688
if ca==kF{goto gA
}
em=ca
en=kF
kG=3
gB:yr=int32(*_u8(a,uint32(em)))
kH=int32(*_u8(a,uint32(yr)+uint32(_consts[15])))
ys=int32(*_u8(a,uint32(en)))
kI=int32(*_u8(a,uint32(ys)+uint32(_consts[15])))
if kH==kI{goto gC
}
ep=kH-kI
bm:if ep==0{goto gD
}
yt= *_i32(a,uint32(aG)+16)
if yt!=3{bh=kE
goto af
}
kK=8510381
if ca==kK{goto gE
}
eq=ca
er=kK
kL=3
gF:yu=int32(*_u8(a,uint32(eq)))
kM=int32(*_u8(a,uint32(yu)+uint32(_consts[15])))
yv=int32(*_u8(a,uint32(er)))
kN=int32(*_u8(a,uint32(yv)+uint32(_consts[15])))
if kM==kN{goto gG
}
et=kM-kN
bn:if et!=0{goto gH
}
kP=1
gI:bh=kP
af:kQ= *(*int32)(unsafe.Add(a,_consts[34]))
if kQ==0{goto gw
}
yw=Fn11837(m,kQ,b+48,b+124,0)
a=m.M
yx=m.ExcPending
if yx!=0{goto a
}
yy= *_i32(a,uint32(P)+16)
eu= *_i32(a,uint32(b)+124)
ev=Fn37997(m,eu)
a=m.M
if yy!=ev{goto bk
}
ew=0
if ev==ew{eA=ew
goto bo
}
ex=P+20
ey=eu
kR=ev
gJ:kS=int32(*_u8(a,uint32(ex)))
kT=int32(*_u8(a,uint32(ey)))
if kS==kT{goto gK
}
eA=kS-kT
bo:if eA!=0{goto bk
}
kV= *(*int32)(unsafe.Add(a,_consts[35]))
if bh!=kV{goto gt
}
bi= *(*int32)(unsafe.Add(a,_consts[12]))
eB= *_i32(a,uint32(bi)+64)
*_i32(a,uint32(bi)+64)=eB+1
eC= *(*int32)(unsafe.Add(a,_consts[16]))
if uint32(eB)<uint32(eC){goto gL
}
*(*int32)(unsafe.Add(a,_consts[16]))=eC<<2
yA= *_i32(a,uint32(bi)+68)
kW=Fn11463(m,yA,eC*112)
a=m.M
yB=m.ExcPending
if yB!=0{goto a
}
*_i32(a,uint32(bi)+68)=kW
kX=kW
gM:aH=kX+eB*28
*_i64(a,uint32(aH)+12)=4294967295
*_i32(a,uint32(aH)+24)=465
*_i64(a,uint32(aH)+4)= -1
yC= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(aH)+20)=yC
yD= *_i32(a,uint32(P)+4)
bj= *(*int32)(unsafe.Add(a,_consts[12]))
bk= *_i32(a,uint32(bj)+116)
*_i32(a,uint32(bj)+116)=bk+1
eD= *(*int32)(unsafe.Add(a,_consts[26]))
if uint32(bk)<uint32(eD){goto gs
}
kY=eD
kZ=eD<<4
gN:k0=kZ+256
eE=kY+16
if uint32(eE)<=uint32(bk){kY=eE
kZ=k0
goto gN
}
*(*int32)(unsafe.Add(a,_consts[26]))=eE
yE= *_i32(a,uint32(bj)+124)
k1=Fn11463(m,yE,k0)
a=m.M
yF=m.ExcPending
if yF!=0{goto a
}
*_i32(a,uint32(bj)+124)=k1
lR=k1
goto bj
gz:bg= *_i32(a,uint32(kD))
ym=int32(*_u8(a,uint32(bg)+4))
if ym&64!=0{P=bg
goto bl
}
yn= *_i32(a,uint32(bg))
*_i32(a,uint32(bg))=yn+1
P=bg
goto bl
gA:ep=0
goto bm
gO:ep=0
goto bm
gC:eo=1
kJ=kG-eo
if kJ!=0{em=em+eo
en=en+eo
kG=kJ
goto gB
}
goto gO
gD:bh=0
goto af
gE:et=0
goto bn
gP:et=0
goto bn
gG:es=1
kO=kL-es
if kO!=0{eq=eq+es
er=er+es
kL=kO
goto gF
}
goto gP
gH:kP= -1
goto gI
gK:ez=1
kU=kR-ez
if kU!=0{ex=ex+ez
ey=ey+ez
kR=kU
goto gJ
}
eA=ew
goto bo
gL:yz= *_i32(a,uint32(bi)+68)
kX=yz
goto gM
b6:yG=int32(*_u16(a,uint32(O)+2))
yH=yG|32768
*_u16(a,uint32(O)+2)=uint16(yH)
goto b7
b9:eI=0
goto ax
gQ:eI=0
goto ax
cb:eH=1
k9=k6-eH
if k9!=0{eF=eF+eH
eG=eG+eH
k6=k9
goto ca
}
goto gQ
cc:yR= *_i32(a,uint32(bl)+68)
lb=yR
goto cd
ce:yW=1
*_u8(a,uint32(h)+25)=uint8(yW)
yX= *_i32(a,uint32(b)+104)
yY=Fn11904(m,yX)
a=m.M
yZ=m.ExcPending
if yZ!=0{goto a
}
ld=yY
goto cf
cg:y1=int32(*_u8(a,uint32(h)+25))
if y1==1{goto gR
}
gS: *_u8(a,uint32(h)+26)=uint8(le)
y2= *_i32(a,uint32(b)+80)
*_i32(a,uint32(h)+8)=y2
v=0
goto d
gR:lf= *(*int32)(unsafe.Add(a,_consts[12]))
lg= *_i32(a,uint32(lf)+56)
*_i32(a,uint32(lf)+56)=lg+4
*_i32(a,uint32(h)+12)=lg
goto gS
E:lC=cf+48
zq= *_i32(a,uint32(cg)+124)
zr= *_i32(a,uint32(h)+8)
an= *_i32(a,uint32(zq+zr<<4)+16)
mA= *_i64(a,uint32(an)+8)
if mA==0{goto gT
}
fr=mA
gU:eW= *_i32(a,uint32(lC)+16)
zs= *_i32(a,uint32(lC)+12)
lD= *_i32(a,uint32(eW+(zs|base.I32_wrap_i64(fr))<<2))
if lD== -1{goto gV
}
eX=lD+eW
lE= *_i32(a,uint32(eX)+24)
if lE==an{eZ=eX
goto bp
}
ch=eX
ci=lE
gW:B4= *_i64(a,uint32(ch)+16)
if B4!=fr{goto ag
}
if ci==0{goto ag
}
lF= *_i32(a,uint32(ci)+16)
zt= *_i32(a,uint32(an)+16)
if lF!=zt{goto ag
}
zu=Fn37983(m,ci+20,an+20,lF)
a=m.M
if zu==0{eZ=ch
goto bp
}
ag:lG= *_i32(a,uint32(ch)+12)
if lG== -1{goto gX
}
eY=lG+eW
lH= *_i32(a,uint32(eY)+24)
if lH!=an{ch=eY
ci=lH
goto gW
}
eZ=eY
bp:cj=eZ
bq:if cj==0{aJ=k
goto w
}
bn= *_i32(a,uint32(cj))
lI= *_i32(a,uint32(bn)+4)
if lI&1!=0{goto br
}
lJ= *_i32(a,uint32(bn)+12)
aI= *(*int32)(unsafe.Add(a,_consts[14]))
if lJ==aI{goto br
}
if lI&4!=0{aJ=k
goto w
}
zv=int32(*_u8(a,uint32(lJ)+16))
if zv&8==0{aJ=k
goto w
}
if aI!=0{goto gY
}
gZ:lK= *_i32(a,uint32(bn)+16)
if lK!=0{goto g0
}
lL=bn
g1:e0= *_i32(a,uint32(lL)+12)
if e0!=0{goto g2
}
g3:if aI==0{goto g4
}
e2=aI
g5:lN=base.B2i32(e0==e2)
if lN==0{goto g6
}
g7:e3=lN
bs:if e3==0{aJ=k
goto w
}
br:aJ=bn
w:v=aJ
goto d
bt:lB= *(*int32)(unsafe.Add(a,_consts[14]))
if lB==0{v=k
goto d
}
zp= *(*int32)(unsafe.Add(a,_consts[12]))
cf=lB
cg=zp
goto E
ch:zl= *_i32(a,uint32(h)+4)
if zl&15!=1{v=k
goto d
}
eT=0
eU= *(*int32)(unsafe.Add(a,_consts[12]))
if eU==eT{eV=eT
goto bu
}
zm=int32(*_u8(a,uint32(eU)+6))
if zm&64!=0{eV=eT
goto bu
}
lz= *(*int32)(unsafe.Add(a,_consts[14]))
if lz==0{goto g8
}
zo=int32(*_u8(a,uint32(lz)+16))
eV=base.B2i32(zo&2==0)
bu:lA=eV
g9:if lA==0{v=k
goto d
}
goto bt
ci:lj= *(*int32)(unsafe.Add(a,_consts[36]))
y9= *(*int32)(unsafe.Add(a,_consts[12]))
za= *_i32(a,uint32(y9)+124)
zb= *_i32(a,uint32(h)+4)
Q= *_i32(a,uint32(za+zb<<4)+16)
mz= *_i64(a,uint32(Q)+8)
if mz==0{goto ha
}
fq=mz
hb:eL= *_i32(a,uint32(lj)+16)
zc= *_i32(a,uint32(lj)+12)
lk= *_i32(a,uint32(eL+(zc|base.I32_wrap_i64(fq))<<2))
if lk== -1{goto hc
}
eM=lk+eL
ll= *_i32(a,uint32(eM)+24)
if ll==Q{eO=eM
goto bv
}
cb=eM
cc=ll
hd:B1= *_i64(a,uint32(cb)+16)
if B1!=fq{goto ah
}
if cc==0{goto ah
}
lm= *_i32(a,uint32(cc)+16)
zd= *_i32(a,uint32(Q)+16)
if lm!=zd{goto ah
}
ze=Fn37983(m,cc+20,Q+20,lm)
a=m.M
if ze==0{eO=cb
goto bv
}
ah:ln= *_i32(a,uint32(cb)+12)
if ln== -1{goto he
}
eN=ln+eL
lo= *_i32(a,uint32(eN)+24)
if lo!=Q{cb=eN
cc=lo
goto hd
}
eO=eN
bv:cd=eO
bw:if cd!=0{goto hf
}
lq= *(*int32)(unsafe.Add(a,_consts[14]))
if lq==0{v=k
goto d
}
lr= *_i32(a,uint32(lq)+4)
zi= *_i32(a,uint32(lr)+16)
am= *_i32(a,uint32(Q)+16)
if zi!=am{v=k
goto d
}
ls=20
lt=lr+ls
lu=Q+ls
if lt==lu{goto hg
}
if am==0{goto bx
}
eP=lt
eQ=lu
lv=am
hh:zj=int32(*_u8(a,uint32(eP)))
lw=int32(*_u8(a,uint32(zj)+uint32(_consts[15])))
zk=int32(*_u8(a,uint32(eQ)))
lx=int32(*_u8(a,uint32(zk)+uint32(_consts[15])))
if lw==lx{goto hi
}
eS=lw-lx
by:if eS==0{goto bt
}
v=k
goto d
ha:BZ=Fn13772(m,Q)
a=m.M
B0= *_i64(a,uint32(Q)+8)
fq=B0
goto hb
hc:cd=0
goto bw
he:cd=0
goto bw
hf:lp= *(*int32)(unsafe.Add(a,_consts[18]))
ce= *(*int32)(unsafe.Add(a,_consts[12]))
bm= *_i32(a,uint32(cd))
zf=int32(*_u8(a,uint32(bm)))
if zf==1{goto hj
}
if lp&8192==0{cf=bm
cg=ce
goto E
}
zg= *_i32(a,uint32(bm)+360)
zh= *_i32(a,uint32(ce)+104)
if zg==zh{cf=bm
cg=ce
goto E
}
v=k
goto d
hj:if lp&16==0{cf=bm
cg=ce
goto E
}
v=k
goto d
hg:eS=0
goto by
bx:eS=base.B2i32(uint32(am)<uint32(am))-base.B2i32(uint32(am)<uint32(am))
goto by
hi:eR=1
ly=lv-eR
if ly!=0{eP=eP+eR
eQ=eQ+eR
lv=ly
goto hh
}
goto bx
g8:zn= *_i32(a,uint32(eU)+8)
lA=base.B2i32(zn!=0)
goto g9
gT:B2=Fn13772(m,an)
a=m.M
B3= *_i64(a,uint32(an)+8)
fr=B3
goto gU
gV:cj=0
goto bq
gX:cj=0
goto bq
gY:zw=int32(*_u8(a,uint32(aI)+16))
if zw&8==0{aJ=k
goto w
}
goto gZ
g0:lL=lK
goto g1
g2:e1=e0
hk:if aI==e1{goto hl
}
lM= *_i32(a,uint32(e1)+8)
if lM!=0{e1=lM
goto hk
}
goto g3
hl:e3=1
goto bs
g4:e3=0
goto bs
g6:lO= *_i32(a,uint32(e2)+8)
if lO!=0{e2=lO
goto g5
}
goto g7
cj:lP=20
goto ck
gu:lQ=8510381
goto gv
gn:lT=6
goto gp
gq:lU=20
goto gr
bN:Ag=0
*_u8(a,uint32(b)+96)=uint8(Ag)
goto bO
q:z0= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(b)<=uint32(z0){goto o
}
z1= *(*int32)(unsafe.Add(a,_consts[10]))
Fn11891(m,b+96,aK)
a=m.M
z2=m.ExcPending
if z2!=0{goto a
}
Fn11892(m,z1,b+96,aK)
a=m.M
z3=m.ExcPending
if z3!=0{goto a
}
if q!=769{goto at
}
z4= *(*int32)(unsafe.Add(a,_consts[12]))
z5= *_i32(a,uint32(z4)+64)
*_i32(a,uint32(b)+72)=z5
l8=0
cl=Fn11847(m,l8,198,b+96,l8)
a=m.M
z6=m.ExcPending
if z6!=0{goto a
}
z7=int32(*_u8(a,uint32(cl)+25))
if z7!=1{goto bz
}
z8= *(*int32)(unsafe.Add(a,_consts[12]))
z9= *_i32(a,uint32(z8)+124)
Aa= *_i32(a,uint32(cl)+4)
l9=z9+Aa<<4
Ab=int32(*_u8(a,uint32(l9)+9))
if Ab==0{goto bz
}
ma= *_i32(a,uint32(l9))
Ac= *_i32(a,uint32(ma))
*_i32(a,uint32(ma))=Ac+1
bz:if l2==3{goto hm
}
hn:Ae=Fn13753(m,28088968,b+72)
a=m.M
Af=m.ExcPending
if Af!=0{goto a
}
goto at
ar:zY=int32(*_u16(a,uint32(aK)+2))
zZ=zY|32768
*_u16(a,uint32(aK)+2)=uint16(zZ)
goto q
bK:e9= *_i32(a,uint32(e7)+16)
zU= *_i32(a,uint32(e8)+16)
if e9!=zU{goto q
}
lV=20
fa=0
if e9==fa{fe=fa
goto bA
}
fb=e7+lV
fc=e8+lV
lW=e9
ho:lX=int32(*_u8(a,uint32(fb)))
lY=int32(*_u8(a,uint32(fc)))
if lX==lY{goto hp
}
fe=lX-lY
bA:if fe!=0{goto q
}
goto bL
hp:fd=1
lZ=lW-fd
if lZ!=0{fb=fb+fd
fc=fc+fd
lW=lZ
goto ho
}
fe=fa
goto bA
hm:Ad= *_i32(a,uint32(cl)+16)
*_i32(a,uint32(cl)+16)=Ad|4
goto hn
hq:Fn13872(m,64,8850268,0)
a=m.M
AL=m.ExcPending
if AL!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
bP:An=int32(*_u8(a,uint32(b)+88))
if An!=6{goto hq
}
Ao=1
*_u8(a,uint32(X)+26)=uint8(Ao)
Ap= *_i32(a,uint32(b)+80)
Aq=Fn11904(m,Ap)
a=m.M
Ar=m.ExcPending
if Ar!=0{goto a
}
*_i32(a,uint32(X)+8)=Aq
me= *(*int32)(unsafe.Add(a,_consts[12]))
mf= *_i32(a,uint32(me)+56)
*_i32(a,uint32(me)+56)=mf+8
*_i32(a,uint32(X)+12)=mf
goto bQ
bR:Aw= *_i32(a,uint32(fh)+8)
mi=base.B2i32(Aw!=0)
goto bS
bT:B5=Fn13772(m,ao)
a=m.M
B6= *_i64(a,uint32(ao)+8)
fs=B6
goto bU
bV:co=0
goto aw
bX:co=0
goto aw
bY:mq=mp
goto bZ
b0:mr=20
goto b1
ao:AU= *(*int32)(unsafe.Add(a,_consts[13]))
if uint32(b)<=uint32(AU){goto o
}
AV= *(*int32)(unsafe.Add(a,_consts[10]))
Fn11891(m,l0,l1)
a=m.M
AW=m.ExcPending
if AW!=0{goto a
}
Fn11892(m,AV,l0,l1)
a=m.M
AX=m.ExcPending
if AX!=0{goto a
}
w=b
goto c
}
func Fn14843(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var tC,p,n,b,a5,ji,tD,d9,jj,jk,x,o,tE,ak,fO,jl int32
var jm,q,tF,al,C,tG,am,cA,jn,ea,c,r,eb,s,ec,h int32
var tH,tI,tJ,jo,an,jp,cB,H,ed,jq,d,ee,ef,av,eg,jr int32
var js,D,fP,i,fQ,jt,fR,ao,fS,ju,fT,eh,fU,ei,fV,jv int32
var jw,fW,fX,a6,tK,tL,cC,jx,jy,jz,jA,cD,jB,jC,jD,jE int32
var jF,a7,cE,tM,tN,jG,a8,fY,tO,tP,jH,fZ,f0,jI,jJ,ej int32
var jK,jL,jM,a9,jN,jO,jP,jQ,jR,cF,ba,tQ,tR,jS,f1,bb int32
var tS,tT,jT,ek,cG,az,f2,tU,jU,f3,jV,jW,jX,f4,jY,jZ int32
var cH,j0,j1,j2,j3,j4,cI,bc,tV,tW,j5,bd,f5,tX,tY,j6 int32
var f6,f7,el,j7,j8,em,j9,ka,cJ,kb,kc,kd,ke,kf,cK,be int32
var tZ,t0,kg,bf,f8,t1,t2,kh,f9,ki,aA,bg,cL,aB,kj,cM int32
var en,ga,t3,t4,kk,kl,km,gb,eo,gc,kn,cN,ep,gd,t5,t6 int32
var ko,kp,kq,I,J,t,aC,aD,eq,bh,cO,kr,ks,kt,ku,kv int32
var kw,cP,bi,kx,ky,kz,kA,bj,ge,kB,gf,gg,kC,t7,gh,kD int32
var kE,kF,kG,kH,K,L,t8,kI,t9,kJ,ua,kK,ub,kL,uc,kM int32
var ud,kN,ue,kO,uf,kP,kQ,ug,gi,uh,ui,uj,bk,gj,er,aE int32
var aF,es,bl,cQ,kR,kS,kT,kU,kV,kW,bm,cR,kX,kY,kZ,k0 int32
var gk,cS,k1,k2,gl,gm,k3,uk,gn,k4,k5,k6,k7,k8,N,O int32
var ul,k9,um,la,un,lb,uo,lc,up,ld,uq,le,ur,lf,lg,us int32
var lh,ut,gp,uu,uv,uw,bn,li,lj,gq,gr,lk,ll,lm,ln,lo int32
var ux,et,gs,eu,gt,gu,ev,lp,cT,bo,gv,lq,lr,uy,ls,lt int32
var uz,ew,gw,y,gx,lu,gy,aG,gz,lv,uA,cU,gA,lw,lx,ly int32
var lz,cV,lA,lB,lC,lD,lE,cW,bp,uB,uC,lF,gB,bq,uD,uE int32
var lG,ex,lH,lI,lJ,uF,br,lK,uG,lL,uH,lM,gC,bs,ey,ez int32
var lN,gD,eA,cX,lO,lP,gE,lQ,lR,lS,uI,uJ,ap,lT,cY,P int32
var lU,lV,e,eB,eC,aw,eD,lW,lX,E,gF,j,gG,lY,gH,aq int32
var gI,lZ,gJ,eE,gK,eF,gL,l5,l6,gM,gN,bt,uK,uL,cZ,l7 int32
var l8,l9,ma,c0,mb,mc,md,me,mf,bu,c1,uM,uN,mg,bv,gO int32
var uO,uP,mh,gP,gQ,mi,mj,eG,mk,ml,mm,bw,mn,mo,mp,mq int32
var mr,c2,bx,uQ,uR,ms,gR,by,uS,uT,mt,eH,c3,aH,gS,uU int32
var uV,mu,gT,mv,mw,mx,eI,my,mz,c4,mA,mB,mC,mD,mE,c5 int32
var bz,uW,uX,mF,bA,gU,uY,uZ,mG,gV,gW,eJ,mH,mI,eK,mJ int32
var mK,c6,mL,mM,mN,mO,mP,c7,bB,u0,u1,mQ,bC,gX,u2,u3 int32
var mR,gY,mS,aI,bD,c8,aJ,mT,c9,eL,gZ,u4,u5,mU,mV,mW int32
var g0,eM,g1,mX,da,eN,g2,u6,u7,mY,mZ,m0,Q,R,u,aK int32
var aL,eO,bE,db,m1,m2,m3,m4,m5,m6,dc,bF,m7,m8,m9,na int32
var bG,g3,nb,g4,g5,nc,u8,g6,nd,ne,nf,ng,nh,S,T,u9 int32
var ni,va,nj,vb,nk,vc,nl,vd,nm,ve,nn,vf,no,vg,np,nq int32
var vh,g7,vi,vj,vk,bH,g8,eP,aM,aN,eQ,bI,dd,nr,ns,nt int32
var nu,nv,nw,bJ,de,nx,ny,nz,nA,g9,df,nB,nC,ha,hb,nD int32
var vl,hc,nE,nF,nG,nH,nI,U,V,vm,nJ,vn,nK,vo,nL,vp int32
var nM,vq,nN,vr,nO,vs,nP,nQ,vt,nR,vu,hd,vv,vw,vx,bK int32
var nS,nT,he,hf,nU,nV,nW,nX,nY,vy,eR,hg,eS,hh,hi,eT int32
var nZ,dg,bL,hj,n0,n1,eU,hk,z,hl,n2,hm,aO,hn,vz,vA int32
var dh,ho,n3,n4,n5,n6,di,n7,n8,n9,oa,ob,dj,bM,vB,vC int32
var oc,hp,bN,vD,vE,od,eV,oe,of,og,vF,bO,oh,vG,oi,vH int32
var oj,hq,bP,eW,eX,ok,hr,eY,dk,ol,om,hs,on,oo,op,vI int32
var vJ,ar,oq,dl,W,or,os,f,eZ,e0,ax,e1,ot,ou,F,ht int32
var k,hu,ov,hv,as,hw,ow,hx,e2,hy,e3,hz,ox,oy,hA,hB int32
var bQ,vK,vL,dm,oz,oA,oB,oC,dn,oD,oE,oF,oG,oH,bR,do int32
var vM,vN,oI,bS,hC,vO,vP,oJ,hD,hE,oK,oL,e4,oM,oN,oO int32
var bT,oP,oQ,oR,oS,oT,dp,bU,vQ,vR,oU,hF,bV,vS,vT,oV int32
var e5,dq,aP,hG,vU,vV,oW,hH,oX,oY,oZ,e6,o0,o1,dr,o2 int32
var o3,o4,o5,o6,ds,bW,vW,vX,o7,bX,hI,vY,vZ,o8,hJ,hK int32
var e7,o9,pa,e8,pb,pc,dt,pd,pe,pf,pg,ph,du,bY,v0,v1 int32
var pi,bZ,hL,v2,v3,pj,hM,pk,aQ,b0,dv,aR,pl,dw,e9,hN int32
var v4,v5,pm,pn,po,hO,fa,hP,pp,dx,fb,hQ,v6,v7,pq,pr int32
var ps,X,Y,v,aS,aT,fc,b1,dy,pt,pu,pv,pw,px,py,dz int32
var b2,pz,pA,pB,pC,b3,hR,pD,hS,hT,pE,v8,hU,pF,pG,pH int32
var pI,pJ,Z,aa,v9,pK,wa,pL,wb,pM,wc,pN,wd,pO,we,pP int32
var wf,pQ,wg,pR,pS,wh,hV,wi,wj,wk,b4,hW,fd,aU,aV,fe int32
var b5,dA,pT,pU,pV,pW,pX,pY,b6,dB,pZ,p0,p1,p2,hX,dC int32
var p3,p4,hY,hZ,p5,wl,h0,p6,p7,p8,p9,qa,ab,ac,wm,qb int32
var wn,qc,wo,qd,wp,qe,wq,qf,wr,qg,ws,qh,qi,wt,qj,wu int32
var h1,wv,ww,wx,b7,qk,ql,h2,h3,qm,qn,qo,qp,qq,wy,ff int32
var h4,fg,h5,h6,fh,qr,dD,b8,h7,qs,qt,fi,h8,A,h9,qu int32
var ia,aW,ib,wz,wA,dE,ic,qv,qw,qx,qy,dF,qz,qA,qB,qC int32
var qD,dG,b9,wB,wC,qE,id,ca,wD,wE,qF,fj,qG,qH,qI,wF int32
var cb,qJ,wG,qK,wH,qL,ie,cc,fk,fl,qM,ig,fm,dH,qN,qO int32
var ih,qP,qQ,qR,wI,wJ,at,qS,dI,ad,qT,qU,g,fn,fo,ay int32
var fp,qV,qW,G,ii,l,ij,qX,ik,au,il,qY,im,fq,in,fr int32
var io,qZ,q0,ip,iq,cd,wK,wL,dJ,q1,q2,q3,q4,dK,q5,q6 int32
var q7,q8,q9,ce,dL,wM,wN,ra,cf,ir,wO,wP,rb,is,it,rc int32
var rd,fs,re,rf,rg,cg,rh,ri,rj,rk,rl,dM,ch,wQ,wR,rm int32
var iu,ci,wS,wT,rn,ft,dN,aX,iv,wU,wV,ro,iw,rp,rq,rr int32
var fu,rs,rt,dO,ru,rv,rw,rx,ry,dP,cj,wW,wX,rz,ck,ix int32
var wY,wZ,rA,iy,iz,fv,rB,rC,fw,rD,rE,dQ,rF,rG,rH,rI int32
var rJ,dR,cl,w0,w1,rK,cm,iA,w2,w3,rL,iB,rM,aY,cn,dS int32
var aZ,rN,dT,fx,iC,w4,w5,rO,rP,rQ,iD,fy,iE,rR,dU,fz int32
var iF,w6,w7,rS,rT,rU,ae,af,w,a0,a1,fA,co,dV,rV,rW int32
var rX,rY,rZ,r0,dW,cp,r1,r2,r3,r4,cq,iG,r5,iH,iI,r6 int32
var w8,iJ,r7,r8,r9,sa,sb,ag,ah,w9,sc,xa,sd,xb,se,xc int32
var sf,xd,sg,xe,sh,xf,si,xg,sj,sk,xh,iK,xi,xj,xk,cr int32
var iL,fB,a2,a3,fC,cs,dX,sl,sm,sn,so,sp,sq,ct,dY,sr int32
var ss,st,su,iM,dZ,sv,sw,iN,iO,sx,xl,iP,sy,sz,sA,sB int32
var sC,ai,aj,xm,sD,xn,sE,xo,sF,xp,sG,xq,sH,xr,sI,xs int32
var sJ,sK,xt,sL,xu,iQ,xv,xw,xx,cu,sM,sN,iR,iS,sO,sP int32
var sQ,sR,sS,xy,fD,iT,fE,iU,iV,fF,sT,d0,cv,iW,sU,sV int32
var fG,iX,B,iY,sW,iZ,a4,i0,xz,xA,d1,i1,sX,sY,sZ,s0 int32
var d2,s1,s2,s3,s4,s5,d3,cw,xB,xC,s6,i2,cx,xD,xE,s7 int32
var fH,s8,s9,ta,xF,cy,tb,xG,tc,xH,td,i3,cz,fI,fJ,te int32
var i4,fK,d4,tf,tg,i5,th,ti,tj int32
var xI,d5,tk,tl,i6,i7,i8,xJ,xK,xL,xM,xN,xO,xP,xQ,xR int64
var xS,xT,xU,xV,xW,xX,xY,xZ,x0,x1,x2,x3,x4,x5,x6,x7 int64
var x8,x9,ya,yb,yc,yd,tm,ye,yf,yg,yh,yi,fL,d6,tn,i9 int64
var ja,yj,jb,yk,yl,ym,yn,yo,yp,yq,yr,ys,yt,yu,yv,yw int64
var yx,yy,yz,yA,yB,yC,yD,yE,yF,yG,yH,yI,yJ,yK,yL,yM int64
var to,tp,yN,tq,yO,tr,yP,yQ,yR,fM,d7,ts,jc,jd,yS,je int64
var yT,yU,yV,yW,yX,yY,yZ,y0,y1,y2,y3,y4,y5,y6,y7,y8 int64
var y9,za,zb,zc,zd,ze,zf,zg,zh,zi,zj,zk,zl,tt,tu,zm int64
var tv,zn,tw,zo,zp,zq,fN,d8,tx,jf,jg,zr,jh,zs,zt,zu int64
var zv,zw,zx,zy,zz,zA,zB,zC,zD,zE,zF,zG,zH,zI,zJ,zK int64
var zL,zM,zN,zO,zP,zQ,zR,zS,zT,zU,ty,tz,zV,tA,zW,tB int64
var zX,zY int64
_,_,_,_,_,_=tF,tG,tI,uI,vI,wI
tC=m.G0
p=tC-16
n= *_i32(a,uint32(l2))
b= *_i32(a,uint32(l0)+4)
a5= *_i32(a,uint32(l0)+12)
ji=l3-b+l4
tD= *_i32(a,uint32(l0)+184)
d9=int32(1)<<(uint(tD)%32)
if uint32(d9)<uint32(ji-a5){goto bc
}
jj=a5
bd:jk= *_i32(a,uint32(l0)+24)
if jk!=0{goto be
}
x=jj
bf:o=b+x
tE=base.B2i32(l3==o)
ak=l3+tE
fO=ak-b
if uint32(d9)<uint32(fO-a5){goto bg
}
jl=a5
bh:if jk!=0{goto bi
}
jm=jl
bj:q=fO-jm
tF=base.B2i32(uint32(q)<uint32(n))
if uint32(q)<uint32(n){goto bk
}
al=n
bl:C= *_i32(a,uint32(l2)+4)
tG=base.B2i32(uint32(q)<uint32(C))
if uint32(q)<uint32(C){goto bm
}
am=C
bn:if l3==o{goto bo
}
cA=1
bp:jn=8
ea=l4-jn
c=l3+l4
r=c-jn
eb= *_i32(a,uint32(l0)+188)
s= *_i32(a,uint32(l0)+100)
ec= *_i32(a,uint32(l0)+192)
h= *_i32(a,uint32(l0)+92)
tH= *_i32(a,uint32(l0)+200)
switch tH-5{case 0:goto bq
case 1:goto br
case 2:goto bs
default:}
tI=24034234
tJ=int32(*(*uint16)(unsafe.Add(a,_consts[37])))
*_u16(a,uint32(p)+8)=uint16(tJ)
xI= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(p))=xI
if ea<cA{gD=l3
eA=am
cX=al
goto G
}
jo=32
an=c-jo
jp=1
cB=c-jp
H=c-3
ed=jo-eb
d5=base.I64_extend_i32_u(64-ec)
jq=ak+jp
d=l3
ee=ak
ef=am
av=al
bt:eg=0-av
tk= *_i64(a,uint32(ee))
jr=base.I32_wrap_i64(int64(uint64(tk*-3523014627327384477)>>(uint(d5)%64)))
js= *_i32(a,uint32(h+jr<<2))
fP=jq
fQ=ee
fR=jr
i6=tk
fS=b+js
fT=js
fU=ee+256
fV=1
D=fP
i=fQ
jt=fR
tl=i6
ao=fS
ju=fT
eh=fU
ei=fV
bu:jv=2
jw=s+int32(uint32(base.I32_wrap_i64(tl)*-1640531535)>>(uint(ed)%32))<<(uint(jv)%32)
fW= *_i32(a,uint32(jw))
fX=i-b
*_i32(a,uint32(jw))=fX
*_i32(a,uint32(h+jt<<(uint(jv)%32)))=fX
if av==0{goto H
}
a6=i+1
tK= *_i32(a,uint32(a6+eg))
tL= *_i32(a,uint32(i)+1)
if tK!=tL{goto H
}
cC=i+5
jx=cC+eg
if uint32(H)<=uint32(cC){goto bv
}
jy= *_i32(a,uint32(jx))
jz= *_i32(a,uint32(cC))
if jy!=jz{goto bw
}
jA=i+9
cD=0
bx:jB=cD+jA
if uint32(H)<=uint32(jB){goto by
}
jC=cD+4
jD= *_i32(a,uint32(cD+(jA+eg)))
jE= *_i32(a,uint32(jB))
if jD==jE{cD=jC
goto bx
}
er=int32(uint32(base.I32_ctz(jE^jD))>>3)+jC
I:aE=a6-d
aF= *_i32(a,uint32(l1)+12)
if uint32(a6)<=uint32(an){goto bz
}
if uint32(d)<=uint32(an){goto bA
}
gk=aF
cS=d
bB:if uint32(a6)<=uint32(cS){goto e
}
k1=i-cS
k2=(k1+1)&7
if k2!=0{goto bC
}
k7=gk
k8=cS
bD:if uint32(k1)<7{goto e
}
N=k7
O=k8
bE:ul=int32(*_u8(a,uint32(O)))
*_u8(a,uint32(N))=uint8(ul)
k9=1
um=int32(*_u8(a,uint32(O+k9)))
*_u8(a,uint32(N+k9))=uint8(um)
la=2
un=int32(*_u8(a,uint32(O+la)))
*_u8(a,uint32(N+la))=uint8(un)
lb=3
uo=int32(*_u8(a,uint32(O+lb)))
*_u8(a,uint32(N+lb))=uint8(uo)
lc=4
up=int32(*_u8(a,uint32(O+lc)))
*_u8(a,uint32(N+lc))=uint8(up)
ld=5
uq=int32(*_u8(a,uint32(O+ld)))
*_u8(a,uint32(N+ld))=uint8(uq)
le=6
ur=int32(*_u8(a,uint32(O+le)))
*_u8(a,uint32(N+le))=uint8(ur)
lf=7
lg=O+lf
us=int32(*_u8(a,uint32(lg)))
*_u8(a,uint32(N+lf))=uint8(us)
lh=8
if i!=lg{N=N+lh
O=O+lh
goto bE
}
e:ut= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=ut+aE
gp= *_i32(a,uint32(l1)+4)
if uint32(aE)<65536{bn=gp
goto J
}
*_i32(a,uint32(l1)+36)=1
uu= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(gp-uu)>>3
bn=gp
J:li=er+4
lj=1
*_i32(a,uint32(bn))=lj
*_u16(a,uint32(bn)+4)=uint16(aE)
gq=er+lj
if uint32(gq)<=65535{et=bn
gs=gq
eu=ef
gt=li
gu=a6
ev=av
goto K
}
gr=bn
lk=gq
ll=ef
lm=li
ln=a6
lo=av
bF: *_i32(a,uint32(l1)+36)=2
ux= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(gr-ux)>>3
et=gr
gs=lk
eu=ll
gt=lm
gu=ln
ev=lo
K: *_u16(a,uint32(et)+6)=uint16(gs)
lp=et+8
*_i32(a,uint32(l1)+4)=lp
cT=gt+gu
if uint32(r)<uint32(cT){bs=cT
ey=eu
ez=ev
goto L
}
bo=2
gv=fX+bo
lq=b+gv
yd= *_i64(a,uint32(lq))
tm= -3523014627327384477
*_i32(a,uint32(h+base.I32_wrap_i64(int64(uint64(yd*tm)>>(uint(d5)%64)))<<(uint(bo)%32)))=gv
lr=cT-bo
ye= *_i64(a,uint32(lr))
*_i32(a,uint32(h+base.I32_wrap_i64(int64(uint64(ye*tm)>>(uint(d5)%64)))<<(uint(bo)%32)))=lr-b
uy= *_i32(a,uint32(lq))
ls= -1640531535
*_i32(a,uint32(s+int32(uint32(uy*ls)>>(uint(ed)%32))<<(uint(bo)%32)))=gv
lt=cT-1
uz= *_i32(a,uint32(lt))
*_i32(a,uint32(s+int32(uint32(uz*ls)>>(uint(ed)%32))<<(uint(bo)%32)))=lt-b
gw=ev
gx=cT
gy=lp
gz=eu
ew=gw
y=gx
lu=gy
aG=gz
bG:if aG==0{goto M
}
lv= *_i32(a,uint32(y))
uA= *_i32(a,uint32(y-aG))
if lv!=uA{goto M
}
cU=y+4
gA=0-aG
lw=cU+gA
if uint32(H)<=uint32(cU){goto bH
}
lx= *_i32(a,uint32(lw))
ly= *_i32(a,uint32(cU))
if lx!=ly{goto bI
}
lz=y+8
cV=0
bJ:lA=cV+lz
if uint32(H)<=uint32(lA){goto bK
}
lB=cV+4
lC= *_i32(a,uint32(cV+(lz+gA)))
lD= *_i32(a,uint32(lA))
if lC==lD{cV=lB
goto bJ
}
ex=int32(uint32(base.I32_ctz(lD^lC))>>3)+lB
N:lH=2
lI=y-b
*_i32(a,uint32(s+int32(uint32(lv*-1640531535)>>(uint(ed)%32))<<(uint(lH)%32)))=lI
yf= *_i64(a,uint32(y))
*_i32(a,uint32(h+base.I32_wrap_i64(int64(uint64(yf*-3523014627327384477)>>(uint(d5)%64)))<<(uint(lH)%32)))=lI
if uint32(y)<=uint32(an){goto bL
}
br=lu
bM:lK=1
*_i32(a,uint32(br))=lK
uG=0
*_u16(a,uint32(br)+4)=uint16(uG)
lL=ex+lK
if 65536<=uint32(lL){goto bN
}
bO: *_u16(a,uint32(br)+6)=uint16(lL)
lM=br+8
*_i32(a,uint32(l1)+4)=lM
gC=y+ex+4
if uint32(gC)<=uint32(r){gw=aG
gx=gC
gy=lM
gz=ew
ew=gw
y=gx
lu=gy
aG=gz
goto bG
}
bs=gC
ey=ew
ez=aG
L:lN=bs+1
if uint32(lN)<=uint32(r){jq=lN
d=bs
ee=bs
ef=ey
av=ez
goto bt
}
gD=bs
eA=ey
cX=ez
G:if uint32(q)<uint32(n){goto bP
}
lO=0
bQ:if cX!=0{goto bR
}
lP=lO
bS: *_i32(a,uint32(l2))=lP
if uint32(q)<uint32(C){goto bT
}
gE=0
bU:if cX!=0{goto bV
}
lQ=gE
bW:if uint32(q)<uint32(n){goto bX
}
lR=gE
bY:if eA!=0{goto bZ
}
lS=lR
b0: *_i32(a,uint32(l2)+4)=lS
return c-gD
bc:jj=ji-d9
goto bd
be:x=a5
goto bf
bg:jl=fO-d9
goto bh
bi:jm=a5
goto bj
bk:al=0
goto bl
bm:am=0
goto bn
bo:cA=2
goto bp
bq:wI=24034234
wJ=int32(*(*uint16)(unsafe.Add(a,_consts[37])))
*_u16(a,uint32(p)+8)=uint16(wJ)
zq= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(p))=zq
if ea<cA{i4=l3
fK=am
d4=al
goto O
}
at=c-32
qS=1
dI=c-qS
ad=c-3
qT=64
fN=base.I64_extend_i32_u(qT-eb)
d8=base.I64_extend_i32_u(qT-ec)
qU=ak+qS
g=l3
fn=ak
fo=am
ay=al
b1:fp=0-ay
tx= *_i64(a,uint32(fn))
qV=base.I32_wrap_i64(int64(uint64(tx*-3523014627327384477)>>(uint(d8)%64)))
qW= *_i32(a,uint32(h+qV<<2))
ii=qU
ij=fn
ik=qV
jg=tx
il=b+qW
im=qW
in=fn+256
io=1
G=ii
l=ij
qX=ik
jf=jg
au=il
qY=im
fq=in
fr=io
b2:qZ=2
q0=s+base.I32_wrap_i64(int64(uint64(jf*-3523014627271114752)>>(uint(fN)%64)))<<(uint(qZ)%32)
ip= *_i32(a,uint32(q0))
iq=l-b
*_i32(a,uint32(q0))=iq
*_i32(a,uint32(h+qX<<(uint(qZ)%32)))=iq
if ay==0{goto P
}
cd=l+1
wK= *_i32(a,uint32(cd+fp))
wL= *_i32(a,uint32(l)+1)
if wK!=wL{goto P
}
dJ=l+5
q1=dJ+fp
if uint32(ad)<=uint32(dJ){goto b3
}
q2= *_i32(a,uint32(q1))
q3= *_i32(a,uint32(dJ))
if q2!=q3{goto b4
}
q4=l+9
dK=0
b5:q5=dK+q4
if uint32(ad)<=uint32(q5){goto b6
}
q6=dK+4
q7= *_i32(a,uint32(dK+(q4+fp)))
q8= *_i32(a,uint32(q5))
if q7==q8{dK=q6
goto b5
}
fB=int32(uint32(base.I32_ctz(q8^q7))>>3)+q6
Q:a2=cd-g
a3= *_i32(a,uint32(l1)+12)
if uint32(cd)<=uint32(at){goto b7
}
if uint32(g)<=uint32(at){goto b8
}
iM=a3
dZ=g
b9:if uint32(cd)<=uint32(dZ){goto f
}
sv=l-dZ
sw=(sv+1)&7
if sw!=0{goto ca
}
sB=iM
sC=dZ
cb:if uint32(sv)<7{goto f
}
ai=sB
aj=sC
cc:xm=int32(*_u8(a,uint32(aj)))
*_u8(a,uint32(ai))=uint8(xm)
sD=1
xn=int32(*_u8(a,uint32(aj+sD)))
*_u8(a,uint32(ai+sD))=uint8(xn)
sE=2
xo=int32(*_u8(a,uint32(aj+sE)))
*_u8(a,uint32(ai+sE))=uint8(xo)
sF=3
xp=int32(*_u8(a,uint32(aj+sF)))
*_u8(a,uint32(ai+sF))=uint8(xp)
sG=4
xq=int32(*_u8(a,uint32(aj+sG)))
*_u8(a,uint32(ai+sG))=uint8(xq)
sH=5
xr=int32(*_u8(a,uint32(aj+sH)))
*_u8(a,uint32(ai+sH))=uint8(xr)
sI=6
xs=int32(*_u8(a,uint32(aj+sI)))
*_u8(a,uint32(ai+sI))=uint8(xs)
sJ=7
sK=aj+sJ
xt=int32(*_u8(a,uint32(sK)))
*_u8(a,uint32(ai+sJ))=uint8(xt)
sL=8
if l!=sK{ai=ai+sL
aj=aj+sL
goto cc
}
f:xu= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=xu+a2
iQ= *_i32(a,uint32(l1)+4)
if uint32(a2)<65536{cu=iQ
goto R
}
*_i32(a,uint32(l1)+36)=1
xv= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(iQ-xv)>>3
cu=iQ
R:sM=fB+4
sN=1
*_i32(a,uint32(cu))=sN
*_u16(a,uint32(cu)+4)=uint16(a2)
iR=fB+sN
if uint32(iR)<=65535{fD=cu
iT=iR
fE=fo
iU=sM
iV=cd
fF=ay
goto S
}
iS=cu
sO=iR
sP=fo
sQ=sM
sR=cd
sS=ay
cd: *_i32(a,uint32(l1)+36)=2
xy= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(iS-xy)>>3
fD=iS
iT=sO
fE=sP
iU=sQ
iV=sR
fF=sS
S: *_u16(a,uint32(fD)+6)=uint16(iT)
sT=fD+8
*_i32(a,uint32(l1)+4)=sT
d0=iU+iV
if uint32(r)<uint32(d0){cz=d0
fI=fE
fJ=fF
goto T
}
cv=2
iW=iq+cv
ty= *_i64(a,uint32(b+iW))
tz= -3523014627327384477
*_i32(a,uint32(h+base.I32_wrap_i64(int64(uint64(ty*tz)>>(uint(d8)%64)))<<(uint(cv)%32)))=iW
sU=d0-cv
zV= *_i64(a,uint32(sU))
*_i32(a,uint32(h+base.I32_wrap_i64(int64(uint64(zV*tz)>>(uint(d8)%64)))<<(uint(cv)%32)))=sU-b
tA= -3523014627271114752
*_i32(a,uint32(s+base.I32_wrap_i64(int64(uint64(ty*tA)>>(uint(fN)%64)))<<(uint(cv)%32)))=iW
sV=d0-1
zW= *_i64(a,uint32(sV))
*_i32(a,uint32(s+base.I32_wrap_i64(int64(uint64(zW*tA)>>(uint(fN)%64)))<<(uint(cv)%32)))=sV-b
iX=fF
iY=d0
iZ=sT
i0=fE
fG=iX
B=iY
sW=iZ
a4=i0
ce:if a4==0{goto U
}
xz= *_i32(a,uint32(B))
xA= *_i32(a,uint32(B-a4))
if xz!=xA{goto U
}
d1=B+4
i1=0-a4
sX=d1+i1
if uint32(ad)<=uint32(d1){goto cf
}
sY= *_i32(a,uint32(sX))
sZ= *_i32(a,uint32(d1))
if sY!=sZ{goto cg
}
s0=B+8
d2=0
ch:s1=d2+s0
if uint32(ad)<=uint32(s1){goto ci
}
s2=d2+4
s3= *_i32(a,uint32(d2+(s0+i1)))
s4= *_i32(a,uint32(s1))
if s3==s4{d2=s2
goto ch
}
fH=int32(uint32(base.I32_ctz(s4^s3))>>3)+s2
V:tB= *_i64(a,uint32(B))
s8=2
s9=B-b
*_i32(a,uint32(s+base.I32_wrap_i64(int64(uint64(tB*-3523014627271114752)>>(uint(fN)%64)))<<(uint(s8)%32)))=s9
*_i32(a,uint32(h+base.I32_wrap_i64(int64(uint64(tB*-3523014627327384477)>>(uint(d8)%64)))<<(uint(s8)%32)))=s9
if uint32(B)<=uint32(at){goto cj
}
cy=sW
ck:tb=1
*_i32(a,uint32(cy))=tb
xG=0
*_u16(a,uint32(cy)+4)=uint16(xG)
tc=fH+tb
if 65536<=uint32(tc){goto cl
}
cm: *_u16(a,uint32(cy)+6)=uint16(tc)
td=cy+8
*_i32(a,uint32(l1)+4)=td
i3=B+fH+4
if uint32(i3)<=uint32(r){iX=a4
iY=i3
iZ=td
i0=fG
fG=iX
B=iY
sW=iZ
a4=i0
goto ce
}
cz=i3
fI=fG
fJ=a4
T:te=cz+1
if uint32(te)<=uint32(r){qU=te
g=cz
fn=cz
fo=fI
ay=fJ
goto b1
}
i4=cz
fK=fI
d4=fJ
O:if uint32(q)<uint32(n){goto cn
}
tf=0
co:if d4!=0{goto cp
}
tg=tf
cq: *_i32(a,uint32(l2))=tg
if uint32(q)<uint32(C){goto cr
}
i5=0
cs:if d4!=0{goto ct
}
th=i5
cu:if uint32(q)<uint32(n){goto cv
}
ti=i5
cw:if fK!=0{goto cx
}
tj=ti
cy: *_i32(a,uint32(l2)+4)=tj
return c-i4
br:vI=24034234
vJ=int32(*(*uint16)(unsafe.Add(a,_consts[37])))
*_u16(a,uint32(p)+8)=uint16(vJ)
yR= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(p))=yR
if ea<cA{ig=l3
fm=am
dH=al
goto W
}
ar=c-32
oq=1
dl=c-oq
W=c-3
or=64
fM=base.I64_extend_i32_u(or-eb)
d7=base.I64_extend_i32_u(or-ec)
os=ak+oq
f=l3
eZ=ak
e0=am
ax=al
cz:e1=0-ax
ts= *_i64(a,uint32(eZ))
ot=base.I32_wrap_i64(int64(uint64(ts*-3523014627327384477)>>(uint(d7)%64)))
ou= *_i32(a,uint32(h+ot<<2))
ht=os
hu=eZ
hv=ot
jd=ts
hw=b+ou
hx=ou
hy=eZ+256
hz=1
F=ht
k=hu
ov=hv
jc=jd
as=hw
ow=hx
e2=hy
e3=hz
cA:ox=2
oy=s+base.I32_wrap_i64(int64(uint64(jc*-3523014627193847808)>>(uint(fM)%64)))<<(uint(ox)%32)
hA= *_i32(a,uint32(oy))
hB=k-b
*_i32(a,uint32(oy))=hB
*_i32(a,uint32(h+ov<<(uint(ox)%32)))=hB
if ax==0{goto X
}
bQ=k+1
vK= *_i32(a,uint32(bQ+e1))
vL= *_i32(a,uint32(k)+1)
if vK!=vL{goto X
}
dm=k+5
oz=dm+e1
if uint32(W)<=uint32(dm){goto cB
}
oA= *_i32(a,uint32(oz))
oB= *_i32(a,uint32(dm))
if oA!=oB{goto cC
}
oC=k+9
dn=0
cD:oD=dn+oC
if uint32(W)<=uint32(oD){goto cE
}
oE=dn+4
oF= *_i32(a,uint32(dn+(oC+e1)))
oG= *_i32(a,uint32(oD))
if oF==oG{dn=oE
goto cD
}
fd=int32(uint32(base.I32_ctz(oG^oF))>>3)+oE
Y:aU=bQ-f
aV= *_i32(a,uint32(l1)+12)
if uint32(bQ)<=uint32(ar){goto cF
}
if uint32(f)<=uint32(ar){goto cG
}
hX=aV
dC=f
cH:if uint32(bQ)<=uint32(dC){goto g
}
p3=k-dC
p4=(p3+1)&7
if p4!=0{goto cI
}
p9=hX
qa=dC
cJ:if uint32(p3)<7{goto g
}
ab=p9
ac=qa
cK:wm=int32(*_u8(a,uint32(ac)))
*_u8(a,uint32(ab))=uint8(wm)
qb=1
wn=int32(*_u8(a,uint32(ac+qb)))
*_u8(a,uint32(ab+qb))=uint8(wn)
qc=2
wo=int32(*_u8(a,uint32(ac+qc)))
*_u8(a,uint32(ab+qc))=uint8(wo)
qd=3
wp=int32(*_u8(a,uint32(ac+qd)))
*_u8(a,uint32(ab+qd))=uint8(wp)
qe=4
wq=int32(*_u8(a,uint32(ac+qe)))
*_u8(a,uint32(ab+qe))=uint8(wq)
qf=5
wr=int32(*_u8(a,uint32(ac+qf)))
*_u8(a,uint32(ab+qf))=uint8(wr)
qg=6
ws=int32(*_u8(a,uint32(ac+qg)))
*_u8(a,uint32(ab+qg))=uint8(ws)
qh=7
qi=ac+qh
wt=int32(*_u8(a,uint32(qi)))
*_u8(a,uint32(ab+qh))=uint8(wt)
qj=8
if k!=qi{ab=ab+qj
ac=ac+qj
goto cK
}
g:wu= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=wu+aU
h1= *_i32(a,uint32(l1)+4)
if uint32(aU)<65536{b7=h1
goto Z
}
*_i32(a,uint32(l1)+36)=1
wv= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(h1-wv)>>3
b7=h1
Z:qk=fd+4
ql=1
*_i32(a,uint32(b7))=ql
*_u16(a,uint32(b7)+4)=uint16(aU)
h2=fd+ql
if uint32(h2)<=65535{ff=b7
h4=h2
fg=e0
h5=qk
h6=bQ
fh=ax
goto aa
}
h3=b7
qm=h2
qn=e0
qo=qk
qp=bQ
qq=ax
cL: *_i32(a,uint32(l1)+36)=2
wy= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(h3-wy)>>3
ff=h3
h4=qm
fg=qn
h5=qo
h6=qp
fh=qq
aa: *_u16(a,uint32(ff)+6)=uint16(h4)
qr=ff+8
*_i32(a,uint32(l1)+4)=qr
dD=h5+h6
if uint32(r)<uint32(dD){cc=dD
fk=fg
fl=fh
goto ab
}
b8=2
h7=hB+b8
tt= *_i64(a,uint32(b+h7))
tu= -3523014627327384477
*_i32(a,uint32(h+base.I32_wrap_i64(int64(uint64(tt*tu)>>(uint(d7)%64)))<<(uint(b8)%32)))=h7
qs=dD-b8
zm= *_i64(a,uint32(qs))
*_i32(a,uint32(h+base.I32_wrap_i64(int64(uint64(zm*tu)>>(uint(d7)%64)))<<(uint(b8)%32)))=qs-b
tv= -3523014627193847808
*_i32(a,uint32(s+base.I32_wrap_i64(int64(uint64(tt*tv)>>(uint(fM)%64)))<<(uint(b8)%32)))=h7
qt=dD-1
zn= *_i64(a,uint32(qt))
*_i32(a,uint32(s+base.I32_wrap_i64(int64(uint64(zn*tv)>>(uint(fM)%64)))<<(uint(b8)%32)))=qt-b
h8=fh
h9=dD
ia=qr
ib=fg
fi=h8
A=h9
qu=ia
aW=ib
cM:if aW==0{goto ac
}
wz= *_i32(a,uint32(A))
wA= *_i32(a,uint32(A-aW))
if wz!=wA{goto ac
}
dE=A+4
ic=0-aW
qv=dE+ic
if uint32(W)<=uint32(dE){goto cN
}
qw= *_i32(a,uint32(qv))
qx= *_i32(a,uint32(dE))
if qw!=qx{goto cO
}
qy=A+8
dF=0
cP:qz=dF+qy
if uint32(W)<=uint32(qz){goto cQ
}
qA=dF+4
qB= *_i32(a,uint32(dF+(qy+ic)))
qC= *_i32(a,uint32(qz))
if qB==qC{dF=qA
goto cP
}
fj=int32(uint32(base.I32_ctz(qC^qB))>>3)+qA
ad:tw= *_i64(a,uint32(A))
qG=2
qH=A-b
*_i32(a,uint32(s+base.I32_wrap_i64(int64(uint64(tw*-3523014627193847808)>>(uint(fM)%64)))<<(uint(qG)%32)))=qH
*_i32(a,uint32(h+base.I32_wrap_i64(int64(uint64(tw*-3523014627327384477)>>(uint(d7)%64)))<<(uint(qG)%32)))=qH
if uint32(A)<=uint32(ar){goto cR
}
cb=qu
cS:qJ=1
*_i32(a,uint32(cb))=qJ
wG=0
*_u16(a,uint32(cb)+4)=uint16(wG)
qK=fj+qJ
if 65536<=uint32(qK){goto cT
}
cU: *_u16(a,uint32(cb)+6)=uint16(qK)
qL=cb+8
*_i32(a,uint32(l1)+4)=qL
ie=A+fj+4
if uint32(ie)<=uint32(r){h8=aW
h9=ie
ia=qL
ib=fi
fi=h8
A=h9
qu=ia
aW=ib
goto cM
}
cc=ie
fk=fi
fl=aW
ab:qM=cc+1
if uint32(qM)<=uint32(r){os=qM
f=cc
eZ=cc
e0=fk
ax=fl
goto cz
}
ig=cc
fm=fk
dH=fl
W:if uint32(q)<uint32(n){goto cV
}
qN=0
cW:if dH!=0{goto cX
}
qO=qN
cY: *_i32(a,uint32(l2))=qO
if uint32(q)<uint32(C){goto cZ
}
ih=0
c0:if dH!=0{goto c1
}
qP=ih
c2:if uint32(q)<uint32(n){goto c3
}
qQ=ih
c4:if fm!=0{goto c5
}
qR=qQ
c6: *_i32(a,uint32(l2)+4)=qR
return c-ig
bs:uI=24034234
uJ=int32(*(*uint16)(unsafe.Add(a,_consts[37])))
*_u16(a,uint32(p)+8)=uint16(uJ)
yi= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(p))=yi
if ea<cA{hr=l3
eY=am
dk=al
goto ae
}
ap=c-32
lT=1
cY=c-lT
P=c-3
lU=64
fL=base.I64_extend_i32_u(lU-eb)
d6=base.I64_extend_i32_u(lU-ec)
lV=ak+lT
e=l3
eB=ak
eC=am
aw=al
c7:eD=0-aw
tn= *_i64(a,uint32(eB))
lW=base.I32_wrap_i64(int64(uint64(tn*-3523014627327384477)>>(uint(d6)%64)))
lX= *_i32(a,uint32(h+lW<<2))
gF=lV
gG=eB
gH=lW
ja=tn
gI=b+lX
gJ=lX
gK=eB+256
gL=1
E=gF
j=gG
lY=gH
i9=ja
aq=gI
lZ=gJ
eE=gK
eF=gL
c8:l5=2
l6=s+base.I32_wrap_i64(int64(uint64(i9*-3523014627193167104)>>(uint(fL)%64)))<<(uint(l5)%32)
gM= *_i32(a,uint32(l6))
gN=j-b
*_i32(a,uint32(l6))=gN
*_i32(a,uint32(h+lY<<(uint(l5)%32)))=gN
if aw==0{goto af
}
bt=j+1
uK= *_i32(a,uint32(bt+eD))
uL= *_i32(a,uint32(j)+1)
if uK!=uL{goto af
}
cZ=j+5
l7=cZ+eD
if uint32(P)<=uint32(cZ){goto c9
}
l8= *_i32(a,uint32(l7))
l9= *_i32(a,uint32(cZ))
if l8!=l9{goto da
}
ma=j+9
c0=0
db:mb=c0+ma
if uint32(P)<=uint32(mb){goto dc
}
mc=c0+4
md= *_i32(a,uint32(c0+(ma+eD)))
me= *_i32(a,uint32(mb))
if md==me{c0=mc
goto db
}
eP=int32(uint32(base.I32_ctz(me^md))>>3)+mc
ag:aM=bt-e
aN= *_i32(a,uint32(l1)+12)
if uint32(bt)<=uint32(ap){goto dd
}
if uint32(e)<=uint32(ap){goto de
}
g9=aN
df=e
df:if uint32(bt)<=uint32(df){goto h
}
nB=j-df
nC=(nB+1)&7
if nC!=0{goto dg
}
nH=g9
nI=df
dh:if uint32(nB)<7{goto h
}
U=nH
V=nI
di:vm=int32(*_u8(a,uint32(V)))
*_u8(a,uint32(U))=uint8(vm)
nJ=1
vn=int32(*_u8(a,uint32(V+nJ)))
*_u8(a,uint32(U+nJ))=uint8(vn)
nK=2
vo=int32(*_u8(a,uint32(V+nK)))
*_u8(a,uint32(U+nK))=uint8(vo)
nL=3
vp=int32(*_u8(a,uint32(V+nL)))
*_u8(a,uint32(U+nL))=uint8(vp)
nM=4
vq=int32(*_u8(a,uint32(V+nM)))
*_u8(a,uint32(U+nM))=uint8(vq)
nN=5
vr=int32(*_u8(a,uint32(V+nN)))
*_u8(a,uint32(U+nN))=uint8(vr)
nO=6
vs=int32(*_u8(a,uint32(V+nO)))
*_u8(a,uint32(U+nO))=uint8(vs)
nP=7
nQ=V+nP
vt=int32(*_u8(a,uint32(nQ)))
*_u8(a,uint32(U+nP))=uint8(vt)
nR=8
if j!=nQ{U=U+nR
V=V+nR
goto di
}
h:vu= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=vu+aM
hd= *_i32(a,uint32(l1)+4)
if uint32(aM)<65536{bK=hd
goto ah
}
*_i32(a,uint32(l1)+36)=1
vv= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(hd-vv)>>3
bK=hd
ah:nS=eP+4
nT=1
*_i32(a,uint32(bK))=nT
*_u16(a,uint32(bK)+4)=uint16(aM)
he=eP+nT
if uint32(he)<=65535{eR=bK
hg=he
eS=eC
hh=nS
hi=bt
eT=aw
goto ai
}
hf=bK
nU=he
nV=eC
nW=nS
nX=bt
nY=aw
dj: *_i32(a,uint32(l1)+36)=2
vy= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(hf-vy)>>3
eR=hf
hg=nU
eS=nV
hh=nW
hi=nX
eT=nY
ai: *_u16(a,uint32(eR)+6)=uint16(hg)
nZ=eR+8
*_i32(a,uint32(l1)+4)=nZ
dg=hh+hi
if uint32(r)<uint32(dg){bP=dg
eW=eS
eX=eT
goto aj
}
bL=2
hj=gN+bL
to= *_i64(a,uint32(b+hj))
tp= -3523014627327384477
*_i32(a,uint32(h+base.I32_wrap_i64(int64(uint64(to*tp)>>(uint(d6)%64)))<<(uint(bL)%32)))=hj
n0=dg-bL
yN= *_i64(a,uint32(n0))
*_i32(a,uint32(h+base.I32_wrap_i64(int64(uint64(yN*tp)>>(uint(d6)%64)))<<(uint(bL)%32)))=n0-b
tq= -3523014627193167104
*_i32(a,uint32(s+base.I32_wrap_i64(int64(uint64(to*tq)>>(uint(fL)%64)))<<(uint(bL)%32)))=hj
n1=dg-1
yO= *_i64(a,uint32(n1))
*_i32(a,uint32(s+base.I32_wrap_i64(int64(uint64(yO*tq)>>(uint(fL)%64)))<<(uint(bL)%32)))=n1-b
hk=eT
hl=dg
hm=nZ
hn=eS
eU=hk
z=hl
n2=hm
aO=hn
dk:if aO==0{goto ak
}
vz= *_i32(a,uint32(z))
vA= *_i32(a,uint32(z-aO))
if vz!=vA{goto ak
}
dh=z+4
ho=0-aO
n3=dh+ho
if uint32(P)<=uint32(dh){goto dl
}
n4= *_i32(a,uint32(n3))
n5= *_i32(a,uint32(dh))
if n4!=n5{goto dm
}
n6=z+8
di=0
dn:n7=di+n6
if uint32(P)<=uint32(n7){goto do
}
n8=di+4
n9= *_i32(a,uint32(di+(n6+ho)))
oa= *_i32(a,uint32(n7))
if n9==oa{di=n8
goto dn
}
eV=int32(uint32(base.I32_ctz(oa^n9))>>3)+n8
al:tr= *_i64(a,uint32(z))
oe=2
of=z-b
*_i32(a,uint32(s+base.I32_wrap_i64(int64(uint64(tr*-3523014627193167104)>>(uint(fL)%64)))<<(uint(oe)%32)))=of
*_i32(a,uint32(h+base.I32_wrap_i64(int64(uint64(tr*-3523014627327384477)>>(uint(d6)%64)))<<(uint(oe)%32)))=of
if uint32(z)<=uint32(ap){goto dp
}
bO=n2
dq:oh=1
*_i32(a,uint32(bO))=oh
vG=0
*_u16(a,uint32(bO)+4)=uint16(vG)
oi=eV+oh
if 65536<=uint32(oi){goto dr
}
ds: *_u16(a,uint32(bO)+6)=uint16(oi)
oj=bO+8
*_i32(a,uint32(l1)+4)=oj
hq=z+eV+4
if uint32(hq)<=uint32(r){hk=aO
hl=hq
hm=oj
hn=eU
eU=hk
z=hl
n2=hm
aO=hn
goto dk
}
bP=hq
eW=eU
eX=aO
aj:ok=bP+1
if uint32(ok)<=uint32(r){lV=ok
e=bP
eB=bP
eC=eW
aw=eX
goto c7
}
hr=bP
eY=eW
dk=eX
ae:if uint32(q)<uint32(n){goto dt
}
ol=0
du:if dk!=0{goto dv
}
om=ol
dw: *_i32(a,uint32(l2))=om
if uint32(q)<uint32(C){goto dx
}
hs=0
dy:if dk!=0{goto dz
}
on=hs
dA:if uint32(q)<uint32(n){goto dB
}
oo=hs
dC:if eY!=0{goto dD
}
op=oo
dE: *_i32(a,uint32(l2)+4)=op
return c-hr
a:if uint32(ei)<=3{goto dF
}
dG:aC=t-d
aD= *_i32(a,uint32(l1)+12)
if uint32(t)<=uint32(an){goto dH
}
if uint32(d)<=uint32(an){goto dI
}
bj=d
ge=aD
dJ:if uint32(t)<=uint32(bj){goto i
}
kB=(t-bj)&7
if kB==0{goto dK
}
gf=bj
gg=ge
kC=kB
dL:t7=int32(*_u8(a,uint32(gf)))
*_u8(a,uint32(gg))=uint8(t7)
gh=1
kD=gg+gh
kE=gf+gh
kF=kC-gh
if kF!=0{gf=kE
gg=kD
kC=kF
goto dL
}
kG=kE
kH=kD
dM:if 4294967288<uint32(bj-t){goto i
}
K=kG
L=kH
dN:t8=int32(*_u8(a,uint32(K)))
*_u8(a,uint32(L))=uint8(t8)
kI=1
t9=int32(*_u8(a,uint32(K+kI)))
*_u8(a,uint32(L+kI))=uint8(t9)
kJ=2
ua=int32(*_u8(a,uint32(K+kJ)))
*_u8(a,uint32(L+kJ))=uint8(ua)
kK=3
ub=int32(*_u8(a,uint32(K+kK)))
*_u8(a,uint32(L+kK))=uint8(ub)
kL=4
uc=int32(*_u8(a,uint32(K+kL)))
*_u8(a,uint32(L+kL))=uint8(uc)
kM=5
ud=int32(*_u8(a,uint32(K+kM)))
*_u8(a,uint32(L+kM))=uint8(ud)
kN=6
ue=int32(*_u8(a,uint32(K+kN)))
*_u8(a,uint32(L+kN))=uint8(ue)
kO=7
uf=int32(*_u8(a,uint32(K+kO)))
*_u8(a,uint32(L+kO))=uint8(uf)
kP=8
kQ=K+kP
if kQ!=t{K=kQ
L=L+kP
goto dN
}
i:ug= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=ug+aC
gi= *_i32(a,uint32(l1)+4)
if uint32(aC)<65536{bk=gi
goto am
}
*_i32(a,uint32(l1)+36)=1
uh= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(gi-uh)>>3
bk=gi
am: *_i32(a,uint32(bk))=J+3
*_u16(a,uint32(bk)+4)=uint16(aC)
gj=I-3
if uint32(gj)<65536{et=bk
gs=gj
eu=av
gt=I
gu=t
ev=J
goto K
}
gr=bk
lk=gj
ll=av
lm=I
ln=t
lo=J
goto bF
j:eo=i-ao
gc=gb+8
if uint32(ao)<=uint32(o){I=gc
J=eo
t=i
goto a
}
if uint32(i)<=uint32(d){I=gc
J=eo
t=i
goto a
}
kn=1
cN=i-kn
ep=ao-kn
gd=gc
dO:t5=int32(*_u8(a,uint32(cN)))
t6=int32(*_u8(a,uint32(ep)))
if t5!=t6{goto dP
}
ko=1
kp=cN-ko
kq=gd+ko
if uint32(d)<uint32(cN){goto dQ
}
dR:I=kq
J=eo
t=kp+1
goto a
k:f7=i-az
el=f6+4
if uint32(ek)<=uint32(x){aA=i
bg=el
cL=az
aB=f7
goto l
}
xK= *_i64(a,uint32(cG))
if xK!=i7{aA=i
bg=el
cL=az
aB=f7
goto l
}
j7=8
j8=cG+j7
em=D+j7
if uint32(H)<=uint32(em){goto dS
}
j9= *_i32(a,uint32(j8))
ka= *_i32(a,uint32(em))
if j9!=ka{goto dT
}
cJ=0
dU:kb=cJ+(ek+(b+12))
kc=cJ+(D+12)
if uint32(H)<=uint32(kc){goto dV
}
kd=cJ+4
ke= *_i32(a,uint32(kb))
kf= *_i32(a,uint32(kc))
if ke==kf{cJ=kd
goto dU
}
f9=int32(uint32(base.I32_ctz(kf^ke))>>3)+kd
an:ki=f9+8
if uint32(ki)<=uint32(el){aA=i
bg=el
cL=az
aB=f7
goto l
}
aA=D
bg=ki
cL=cG
aB=D-cG
l:if uint32(cL)<=uint32(o){I=bg
J=aB
t=aA
goto a
}
if uint32(aA)<=uint32(d){I=bg
J=aB
t=aA
goto a
}
kj=1
cM=aA-kj
en=cL-kj
ga=bg
dW:t3=int32(*_u8(a,uint32(cM)))
t4=int32(*_u8(a,uint32(en)))
if t3!=t4{goto dX
}
kk=1
kl=cM-kk
km=ga+kk
if uint32(d)<uint32(cM){goto dY
}
dZ:I=km
J=aB
t=kl+1
goto a
d0:f6=int32(uint32(base.I32_ctz(jY^jZ))>>3)
goto k
d1:gb=int32(uint32(base.I32_ctz(jK^jL))>>3)
goto j
bw:er=int32(uint32(base.I32_ctz(jy^jz))>>3)
goto I
d2:jW=4
jX=az+jW
f4=i+jW
if uint32(H)<=uint32(f4){goto d3
}
jY= *_i32(a,uint32(jX))
jZ=base.I32_wrap_i64(int64(uint64(i8)>>32))
if jY!=jZ{goto d0
}
cH=0
d4:j0=cH+(fW+(b+8))
j1=cH+(i+8)
if uint32(H)<=uint32(j1){goto d5
}
j2=cH+4
j3= *_i32(a,uint32(j0))
j4= *_i32(a,uint32(j1))
if j3==j4{cH=j2
goto d4
}
f6=int32(uint32(base.I32_ctz(j4^j3))>>3)+j2
goto k
H:i7= *_i64(a,uint32(D))
fZ=base.I32_wrap_i64(int64(uint64(i7*-3523014627327384477)>>(uint(d5)%64)))
i8= *_i64(a,uint32(i))
if uint32(ju)<uint32(x){goto d6
}
f0=ao
d7:xJ= *_i64(a,uint32(f0))
if i8!=xJ{goto ao
}
if ao!=f0{goto ao
}
jI=8
jJ=ao+jI
ej=i+jI
if uint32(H)<=uint32(ej){goto d8
}
jK= *_i32(a,uint32(jJ))
jL= *_i32(a,uint32(ej))
if jK!=jL{goto d1
}
jM=12
a9=0
d9:jN=a9+(i+jM)
if uint32(H)<=uint32(jN){goto ea
}
jO=a9+4
jP= *_i32(a,uint32(a9+(ao+jM)))
jQ= *_i32(a,uint32(jN))
if jP==jQ{a9=jO
goto d9
}
gb=int32(uint32(base.I32_ctz(jQ^jP))>>3)+jO
goto j
ap:if uint32(cB)<=uint32(a7){a8=a7
fY=cE
goto aq
}
tM=int32(*_u16(a,uint32(cE)))
tN=int32(*_u16(a,uint32(a7)))
if tM!=tN{a8=a7
fY=cE
goto aq
}
jG=2
a8=a7+jG
fY=cE+jG
aq:if uint32(a8)<uint32(c){goto eb
}
jH=a8
ec:er=jH-cC
goto I
bv:a7=cC
cE=jx
goto ap
by:jF=cD+i+9
a7=jF
cE=jF+eg
goto ap
eb:tO=int32(*_u8(a,uint32(fY)))
tP=int32(*_u8(a,uint32(a8)))
jH=a8+base.B2i32(tO==tP)
goto ec
ao:ek= *_i32(a,uint32(h+fZ<<2))
cG=b+ek
az=fW+b
if uint32(fW)<uint32(x){goto ed
}
f2=az
ee:tU= *_i32(a,uint32(f2))
if base.B2i32(tU==base.I32_wrap_i64(i8))&base.B2i32(az==f2)==0{goto ef
}
goto d2
d6:f0=p
goto d7
ar:if uint32(cB)<=uint32(ba){f1=cF
bb=ba
goto as
}
tQ=int32(*_u16(a,uint32(cF)))
tR=int32(*_u16(a,uint32(ba)))
if tQ!=tR{f1=cF
bb=ba
goto as
}
jS=2
f1=cF+jS
bb=ba+jS
as:if uint32(bb)<uint32(c){goto eg
}
jT=bb
eh:gb=jT-ej
goto j
d8:cF=jJ
ba=ej
goto ar
ea:jR=12
cF=a9+ao+jR
ba=i+a9+jR
goto ar
eg:tS=int32(*_u8(a,uint32(f1)))
tT=int32(*_u8(a,uint32(bb)))
jT=bb+base.B2i32(tS==tT)
goto eh
ed:f2=p
goto ee
ef:if uint32(eh)<=uint32(D){goto ei
}
jU=eh
f3=ei
ej:jV=f3+D
if uint32(jV)<=uint32(r){fP=jV
fQ=D
fR=fZ
i6=i7
fS=cG
fT=ek
fU=jU
fV=f3
D=fP
i=fQ
jt=fR
tl=i6
ao=fS
ju=fT
eh=fU
ei=fV
goto bu
}
gD=d
eA=ef
cX=av
goto G
ei:jU=eh+256
f3=ei+1
goto ej
m:if uint32(bd)<uint32(c){goto ek
}
j6=bd
el:f6=j6-f4
goto k
at:if uint32(cB)<=uint32(bc){bd=bc
f5=cI
goto m
}
tV=int32(*_u16(a,uint32(cI)))
tW=int32(*_u16(a,uint32(bc)))
if tV!=tW{bd=bc
f5=cI
goto m
}
j5=2
bd=bc+j5
f5=cI+j5
goto m
d3:cI=jX
bc=f4
goto at
d5:cI=j0
bc=i+cH+8
goto at
ek:tX=int32(*_u8(a,uint32(f5)))
tY=int32(*_u8(a,uint32(bd)))
j6=bd+base.B2i32(tX==tY)
goto el
dT:f9=int32(uint32(base.I32_ctz(j9^ka))>>3)
goto an
n:if uint32(bf)<uint32(c){goto em
}
kh=bf
en:f9=kh-em
goto an
au:if uint32(cB)<=uint32(be){bf=be
f8=cK
goto n
}
tZ=int32(*_u16(a,uint32(cK)))
t0=int32(*_u16(a,uint32(be)))
if tZ!=t0{bf=be
f8=cK
goto n
}
kg=2
bf=be+kg
f8=cK+kg
goto n
dS:cK=j8
be=em
goto au
dV:cK=kb
be=D+cJ+12
goto au
em:t1=int32(*_u8(a,uint32(f8)))
t2=int32(*_u8(a,uint32(bf)))
kh=bf+base.B2i32(t1==t2)
goto en
dX:I=ga
J=aB
t=cM+1
goto a
dY:if uint32(o)<uint32(en){cM=kl
en=en-1
ga=km
goto dW
}
goto dZ
dP:I=gd
J=eo
t=cN+1
goto a
dQ:if uint32(o)<uint32(ep){cN=kp
ep=ep-1
gd=kq
goto dO
}
goto dR
dF: *_i32(a,uint32(h+fZ<<2))=D-b
goto dG
av:ui= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=ui+aC
uj= *_i32(a,uint32(l1)+4)
bk=uj
goto am
dH:xL= *_i64(a,uint32(d))
xM= *_i64(a,uint32(d)+8)
*_i64(a,uint32(aD)+8)=xM
*_i64(a,uint32(aD))=xL
if uint32(aC)<17{goto av
}
xN= *_i64(a,uint32(d)+16)
eq= *_i32(a,uint32(l1)+12)
xO= *_i64(a,uint32(d)+24)
*_i64(a,uint32(eq)+24)=xO
*_i64(a,uint32(eq)+16)=xN
if uint32(aC)<33{goto av
}
bh=eq+32
cO=d+48
eo:kr=16
ks=cO-kr
xP= *_i64(a,uint32(ks))
xQ= *_i64(a,uint32(ks)+8)
*_i64(a,uint32(bh)+8)=xQ
*_i64(a,uint32(bh))=xP
xR= *_i64(a,uint32(cO))
xS= *_i64(a,uint32(cO)+8)
*_i64(a,uint32(bh+24))=xS
*_i64(a,uint32(bh+kr))=xR
kt=32
ku=bh+kt
if uint32(ku)<uint32(eq+aC){bh=ku
cO=cO+kt
goto eo
}
goto i
dI:xT= *_i64(a,uint32(d))
xU= *_i64(a,uint32(d)+8)
*_i64(a,uint32(aD)+8)=xU
*_i64(a,uint32(aD))=xT
kv=an-d
kw=aD+kv
if 17<=uint32(kv){goto ep
}
eq:bj=an
ge=kw
goto dJ
ep:cP=d+32
bi=aD+16
er:kx=16
ky=cP-kx
xV= *_i64(a,uint32(ky))
xW= *_i64(a,uint32(ky)+8)
*_i64(a,uint32(bi)+8)=xW
*_i64(a,uint32(bi))=xV
xX= *_i64(a,uint32(cP))
xY= *_i64(a,uint32(cP)+8)
*_i64(a,uint32(bi+24))=xY
*_i64(a,uint32(bi+kx))=xX
kz=32
kA=bi+kz
if uint32(kA)<uint32(kw){cP=cP+kz
bi=kA
goto er
}
goto eq
dK:kG=bj
kH=ge
goto dM
aw:uv= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=uv+aE
uw= *_i32(a,uint32(l1)+4)
bn=uw
goto J
bz:xZ= *_i64(a,uint32(d))
x0= *_i64(a,uint32(d)+8)
*_i64(a,uint32(aF)+8)=x0
*_i64(a,uint32(aF))=xZ
if uint32(aE)<17{goto aw
}
x1= *_i64(a,uint32(d)+16)
es= *_i32(a,uint32(l1)+12)
x2= *_i64(a,uint32(d)+24)
*_i64(a,uint32(es)+24)=x2
*_i64(a,uint32(es)+16)=x1
if uint32(aE)<33{goto aw
}
bl=es+32
cQ=d+48
es:kR=16
kS=cQ-kR
x3= *_i64(a,uint32(kS))
x4= *_i64(a,uint32(kS)+8)
*_i64(a,uint32(bl)+8)=x4
*_i64(a,uint32(bl))=x3
x5= *_i64(a,uint32(cQ))
x6= *_i64(a,uint32(cQ)+8)
*_i64(a,uint32(bl+24))=x6
*_i64(a,uint32(bl+kR))=x5
kT=32
kU=bl+kT
if uint32(kU)<uint32(es+aE){bl=kU
cQ=cQ+kT
goto es
}
goto e
bA:x7= *_i64(a,uint32(d))
x8= *_i64(a,uint32(d)+8)
*_i64(a,uint32(aF)+8)=x8
*_i64(a,uint32(aF))=x7
kV=an-d
kW=aF+kV
if 17<=uint32(kV){goto et
}
eu:gk=kW
cS=an
goto bB
et:bm=aF+16
cR=d+32
ev:kX=16
kY=cR-kX
x9= *_i64(a,uint32(kY))
ya= *_i64(a,uint32(kY)+8)
*_i64(a,uint32(bm)+8)=ya
*_i64(a,uint32(bm))=x9
yb= *_i64(a,uint32(cR))
yc= *_i64(a,uint32(cR)+8)
*_i64(a,uint32(bm+24))=yc
*_i64(a,uint32(bm+kX))=yb
kZ=32
k0=bm+kZ
if uint32(k0)<uint32(kW){bm=k0
cR=cR+kZ
goto ev
}
goto eu
bC:gl=gk
gm=cS
k3=k2
ew:uk=int32(*_u8(a,uint32(gm)))
*_u8(a,uint32(gl))=uint8(uk)
gn=1
k4=gl+gn
k5=gm+gn
k6=k3-gn
if k6!=0{gl=k4
gm=k5
k3=k6
goto ew
}
k7=k4
k8=k5
goto bD
ex:bs=y
ey=aG
ez=ew
goto L
M:goto ex
bI:ex=int32(uint32(base.I32_ctz(ly^lx))>>3)
goto N
ax:if uint32(cB)<=uint32(bp){gB=cW
bq=bp
goto ay
}
uB=int32(*_u16(a,uint32(cW)))
uC=int32(*_u16(a,uint32(bp)))
if uB!=uC{gB=cW
bq=bp
goto ay
}
lF=2
gB=cW+lF
bq=bp+lF
ay:if uint32(bq)<uint32(c){goto ey
}
lG=bq
ez:ex=lG-cU
goto N
bH:cW=lw
bp=cU
goto ax
bK:lE=y+cV+8
cW=lE+gA
bp=lE
goto ax
ey:uD=int32(*_u8(a,uint32(gB)))
uE=int32(*_u8(a,uint32(bq)))
lG=bq+base.B2i32(uD==uE)
goto ez
bL:yg= *_i64(a,uint32(y))
lJ= *_i32(a,uint32(l1)+12)
yh= *_i64(a,uint32(y)+8)
*_i64(a,uint32(lJ)+8)=yh
*_i64(a,uint32(lJ))=yg
uF= *_i32(a,uint32(l1)+4)
br=uF
goto bM
bN: *_i32(a,uint32(l1)+36)=2
uH= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(br-uH)>>3
goto bO
bP:lO=n
goto bQ
bR:lP=cX
goto bS
bT:gE=C
goto bU
bV:lQ=n
goto bW
bX:lR=lQ
goto bY
bZ:lS=eA
goto b0
b:if uint32(eF)<=3{goto eA
}
eB:aK=u-e
aL= *_i32(a,uint32(l1)+12)
if uint32(u)<=uint32(ap){goto eC
}
if uint32(e)<=uint32(ap){goto eD
}
bG=e
g3=aL
eE:if uint32(u)<=uint32(bG){goto o
}
nb=(u-bG)&7
if nb==0{goto eF
}
g4=bG
g5=g3
nc=nb
eG:u8=int32(*_u8(a,uint32(g4)))
*_u8(a,uint32(g5))=uint8(u8)
g6=1
nd=g5+g6
ne=g4+g6
nf=nc-g6
if nf!=0{g4=ne
g5=nd
nc=nf
goto eG
}
ng=ne
nh=nd
eH:if 4294967288<uint32(bG-u){goto o
}
S=ng
T=nh
eI:u9=int32(*_u8(a,uint32(S)))
*_u8(a,uint32(T))=uint8(u9)
ni=1
va=int32(*_u8(a,uint32(S+ni)))
*_u8(a,uint32(T+ni))=uint8(va)
nj=2
vb=int32(*_u8(a,uint32(S+nj)))
*_u8(a,uint32(T+nj))=uint8(vb)
nk=3
vc=int32(*_u8(a,uint32(S+nk)))
*_u8(a,uint32(T+nk))=uint8(vc)
nl=4
vd=int32(*_u8(a,uint32(S+nl)))
*_u8(a,uint32(T+nl))=uint8(vd)
nm=5
ve=int32(*_u8(a,uint32(S+nm)))
*_u8(a,uint32(T+nm))=uint8(ve)
nn=6
vf=int32(*_u8(a,uint32(S+nn)))
*_u8(a,uint32(T+nn))=uint8(vf)
no=7
vg=int32(*_u8(a,uint32(S+no)))
*_u8(a,uint32(T+no))=uint8(vg)
np=8
nq=S+np
if nq!=u{S=nq
T=T+np
goto eI
}
o:vh= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=vh+aK
g7= *_i32(a,uint32(l1)+4)
if uint32(aK)<65536{bH=g7
goto az
}
*_i32(a,uint32(l1)+36)=1
vi= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(g7-vi)>>3
bH=g7
az: *_i32(a,uint32(bH))=R+3
*_u16(a,uint32(bH)+4)=uint16(aK)
g8=Q-3
if uint32(g8)<65536{eR=bH
hg=g8
eS=aw
hh=Q
hi=u
eT=R
goto ai
}
hf=bH
nU=g8
nV=aw
nW=Q
nX=u
nY=R
goto dj
p:eM=j-aq
g1=g0+8
if uint32(aq)<=uint32(o){Q=g1
R=eM
u=j
goto b
}
if uint32(j)<=uint32(e){Q=g1
R=eM
u=j
goto b
}
mX=1
da=j-mX
eN=aq-mX
g2=g1
eJ:u6=int32(*_u8(a,uint32(da)))
u7=int32(*_u8(a,uint32(eN)))
if u6!=u7{goto eK
}
mY=1
mZ=da-mY
m0=g2+mY
if uint32(e)<uint32(da){goto eL
}
eM:Q=m0
R=eM
u=mZ+1
goto b
q:gW=j-aH
eJ=gV+4
if uint32(eH)<=uint32(x){aI=j
bD=eJ
c8=aH
aJ=gW
goto r
}
yk= *_i64(a,uint32(c3))
if yk!=jb{aI=j
bD=eJ
c8=aH
aJ=gW
goto r
}
mH=8
mI=c3+mH
eK=E+mH
if uint32(P)<=uint32(eK){goto eN
}
mJ= *_i32(a,uint32(mI))
mK= *_i32(a,uint32(eK))
if mJ!=mK{goto eO
}
c6=0
eP:mL=c6+(eH+(b+12))
mM=c6+(E+12)
if uint32(P)<=uint32(mM){goto eQ
}
mN=c6+4
mO= *_i32(a,uint32(mL))
mP= *_i32(a,uint32(mM))
if mO==mP{c6=mN
goto eP
}
gY=int32(uint32(base.I32_ctz(mP^mO))>>3)+mN
aA:mS=gY+8
if uint32(mS)<=uint32(eJ){aI=j
bD=eJ
c8=aH
aJ=gW
goto r
}
aI=E
bD=mS
c8=c3
aJ=E-c3
r:if uint32(c8)<=uint32(o){Q=bD
R=aJ
u=aI
goto b
}
if uint32(aI)<=uint32(e){Q=bD
R=aJ
u=aI
goto b
}
mT=1
c9=aI-mT
eL=c8-mT
gZ=bD
eR:u4=int32(*_u8(a,uint32(c9)))
u5=int32(*_u8(a,uint32(eL)))
if u4!=u5{goto eS
}
mU=1
mV=c9-mU
mW=gZ+mU
if uint32(e)<uint32(c9){goto eT
}
eU:Q=mW
R=aJ
u=mV+1
goto b
eV:gV=int32(uint32(base.I32_ctz(my^mz))>>3)
goto q
eW:g0=int32(uint32(base.I32_ctz(mk^ml))>>3)
goto p
da:eP=int32(uint32(base.I32_ctz(l8^l9))>>3)
goto ag
eX:mw=4
mx=aH+mw
eI=j+mw
if uint32(P)<=uint32(eI){goto eY
}
my= *_i32(a,uint32(mx))
mz= *_i32(a,uint32(eI))
if my!=mz{goto eV
}
c4=0
eZ:mA=c4+(gM+(b+8))
mB=c4+(j+8)
if uint32(P)<=uint32(mB){goto e0
}
mC=c4+4
mD= *_i32(a,uint32(mA))
mE= *_i32(a,uint32(mB))
if mD==mE{c4=mC
goto eZ
}
gV=int32(uint32(base.I32_ctz(mE^mD))>>3)+mC
goto q
af:if uint32(lZ)<uint32(x){goto e1
}
gP=aq
e2:yj= *_i64(a,uint32(gP))
jb= *_i64(a,uint32(E))
gQ=base.I32_wrap_i64(int64(uint64(jb*-3523014627327384477)>>(uint(d6)%64)))
if yj!=i9{goto aB
}
if aq!=gP{goto aB
}
mi=8
mj=aq+mi
eG=j+mi
if uint32(P)<=uint32(eG){goto e3
}
mk= *_i32(a,uint32(mj))
ml= *_i32(a,uint32(eG))
if mk!=ml{goto eW
}
mm=12
bw=0
e4:mn=bw+(j+mm)
if uint32(P)<=uint32(mn){goto e5
}
mo=bw+4
mp= *_i32(a,uint32(bw+(aq+mm)))
mq= *_i32(a,uint32(mn))
if mp==mq{bw=mo
goto e4
}
g0=int32(uint32(base.I32_ctz(mq^mp))>>3)+mo
goto p
aC:if uint32(cY)<=uint32(bu){bv=bu
gO=c1
goto aD
}
uM=int32(*_u16(a,uint32(c1)))
uN=int32(*_u16(a,uint32(bu)))
if uM!=uN{bv=bu
gO=c1
goto aD
}
mg=2
bv=bu+mg
gO=c1+mg
aD:if uint32(bv)<uint32(c){goto e6
}
mh=bv
e7:eP=mh-cZ
goto ag
c9:bu=cZ
c1=l7
goto aC
dc:mf=c0+j+9
bu=mf
c1=mf+eD
goto aC
e6:uO=int32(*_u8(a,uint32(gO)))
uP=int32(*_u8(a,uint32(bv)))
mh=bv+base.B2i32(uO==uP)
goto e7
e1:gP=p
goto e2
aB:eH= *_i32(a,uint32(h+gQ<<2))
c3=b+eH
aH=gM+b
if uint32(gM)<uint32(x){goto e8
}
gS=aH
e9:uU= *_i32(a,uint32(gS))
uV= *_i32(a,uint32(j))
if base.B2i32(uU==uV)&base.B2i32(aH==gS)==0{goto fa
}
goto eX
aE:if uint32(cY)<=uint32(bx){gR=c2
by=bx
goto aF
}
uQ=int32(*_u16(a,uint32(c2)))
uR=int32(*_u16(a,uint32(bx)))
if uQ!=uR{gR=c2
by=bx
goto aF
}
ms=2
gR=c2+ms
by=bx+ms
aF:if uint32(by)<uint32(c){goto fb
}
mt=by
fc:g0=mt-eG
goto p
e3:c2=mj
bx=eG
goto aE
e5:mr=12
c2=bw+aq+mr
bx=j+bw+mr
goto aE
fb:uS=int32(*_u8(a,uint32(gR)))
uT=int32(*_u8(a,uint32(by)))
mt=by+base.B2i32(uS==uT)
goto fc
e8:gS=p
goto e9
fa:if uint32(eE)<=uint32(E){goto fd
}
mu=eE
gT=eF
fe:mv=gT+E
if uint32(mv)<=uint32(r){gF=mv
gG=E
gH=gQ
ja=jb
gI=c3
gJ=eH
gK=mu
gL=gT
E=gF
j=gG
lY=gH
i9=ja
aq=gI
lZ=gJ
eE=gK
eF=gL
goto c8
}
hr=e
eY=eC
dk=aw
goto ae
fd:mu=eE+256
gT=eF+1
goto fe
s:if uint32(bA)<uint32(c){goto ff
}
mG=bA
fg:gV=mG-eI
goto q
aG:if uint32(cY)<=uint32(bz){bA=bz
gU=c5
goto s
}
uW=int32(*_u16(a,uint32(c5)))
uX=int32(*_u16(a,uint32(bz)))
if uW!=uX{bA=bz
gU=c5
goto s
}
mF=2
bA=bz+mF
gU=c5+mF
goto s
eY:c5=mx
bz=eI
goto aG
e0:c5=mA
bz=j+c4+8
goto aG
ff:uY=int32(*_u8(a,uint32(gU)))
uZ=int32(*_u8(a,uint32(bA)))
mG=bA+base.B2i32(uY==uZ)
goto fg
eO:gY=int32(uint32(base.I32_ctz(mJ^mK))>>3)
goto aA
t:if uint32(bC)<uint32(c){goto fh
}
mR=bC
fi:gY=mR-eK
goto aA
aH:if uint32(cY)<=uint32(bB){bC=bB
gX=c7
goto t
}
u0=int32(*_u16(a,uint32(c7)))
u1=int32(*_u16(a,uint32(bB)))
if u0!=u1{bC=bB
gX=c7
goto t
}
mQ=2
bC=bB+mQ
gX=c7+mQ
goto t
eN:c7=mI
bB=eK
goto aH
eQ:c7=mL
bB=E+c6+12
goto aH
fh:u2=int32(*_u8(a,uint32(gX)))
u3=int32(*_u8(a,uint32(bC)))
mR=bC+base.B2i32(u2==u3)
goto fi
eS:Q=gZ
R=aJ
u=c9+1
goto b
eT:if uint32(o)<uint32(eL){c9=mV
eL=eL-1
gZ=mW
goto eR
}
goto eU
eK:Q=g2
R=eM
u=da+1
goto b
eL:if uint32(o)<uint32(eN){da=mZ
eN=eN-1
g2=m0
goto eJ
}
goto eM
eA: *_i32(a,uint32(h+gQ<<2))=E-b
goto eB
aI:vj= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=vj+aK
vk= *_i32(a,uint32(l1)+4)
bH=vk
goto az
eC:yl= *_i64(a,uint32(e))
ym= *_i64(a,uint32(e)+8)
*_i64(a,uint32(aL)+8)=ym
*_i64(a,uint32(aL))=yl
if uint32(aK)<17{goto aI
}
yn= *_i64(a,uint32(e)+16)
eO= *_i32(a,uint32(l1)+12)
yo= *_i64(a,uint32(e)+24)
*_i64(a,uint32(eO)+24)=yo
*_i64(a,uint32(eO)+16)=yn
if uint32(aK)<33{goto aI
}
bE=eO+32
db=e+48
fj:m1=16
m2=db-m1
yp= *_i64(a,uint32(m2))
yq= *_i64(a,uint32(m2)+8)
*_i64(a,uint32(bE)+8)=yq
*_i64(a,uint32(bE))=yp
yr= *_i64(a,uint32(db))
ys= *_i64(a,uint32(db)+8)
*_i64(a,uint32(bE+24))=ys
*_i64(a,uint32(bE+m1))=yr
m3=32
m4=bE+m3
if uint32(m4)<uint32(eO+aK){bE=m4
db=db+m3
goto fj
}
goto o
eD:yt= *_i64(a,uint32(e))
yu= *_i64(a,uint32(e)+8)
*_i64(a,uint32(aL)+8)=yu
*_i64(a,uint32(aL))=yt
m5=ap-e
m6=aL+m5
if 17<=uint32(m5){goto fk
}
fl:bG=ap
g3=m6
goto eE
fk:dc=e+32
bF=aL+16
fm:m7=16
m8=dc-m7
yv= *_i64(a,uint32(m8))
yw= *_i64(a,uint32(m8)+8)
*_i64(a,uint32(bF)+8)=yw
*_i64(a,uint32(bF))=yv
yx= *_i64(a,uint32(dc))
yy= *_i64(a,uint32(dc)+8)
*_i64(a,uint32(bF+24))=yy
*_i64(a,uint32(bF+m7))=yx
m9=32
na=bF+m9
if uint32(na)<uint32(m6){dc=dc+m9
bF=na
goto fm
}
goto fl
eF:ng=bG
nh=g3
goto eH
aJ:vw= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=vw+aM
vx= *_i32(a,uint32(l1)+4)
bK=vx
goto ah
dd:yz= *_i64(a,uint32(e))
yA= *_i64(a,uint32(e)+8)
*_i64(a,uint32(aN)+8)=yA
*_i64(a,uint32(aN))=yz
if uint32(aM)<17{goto aJ
}
yB= *_i64(a,uint32(e)+16)
eQ= *_i32(a,uint32(l1)+12)
yC= *_i64(a,uint32(e)+24)
*_i64(a,uint32(eQ)+24)=yC
*_i64(a,uint32(eQ)+16)=yB
if uint32(aM)<33{goto aJ
}
bI=eQ+32
dd=e+48
fn:nr=16
ns=dd-nr
yD= *_i64(a,uint32(ns))
yE= *_i64(a,uint32(ns)+8)
*_i64(a,uint32(bI)+8)=yE
*_i64(a,uint32(bI))=yD
yF= *_i64(a,uint32(dd))
yG= *_i64(a,uint32(dd)+8)
*_i64(a,uint32(bI+24))=yG
*_i64(a,uint32(bI+nr))=yF
nt=32
nu=bI+nt
if uint32(nu)<uint32(eQ+aM){bI=nu
dd=dd+nt
goto fn
}
goto h
de:yH= *_i64(a,uint32(e))
yI= *_i64(a,uint32(e)+8)
*_i64(a,uint32(aN)+8)=yI
*_i64(a,uint32(aN))=yH
nv=ap-e
nw=aN+nv
if 17<=uint32(nv){goto fo
}
fp:g9=nw
df=ap
goto df
fo:bJ=aN+16
de=e+32
fq:nx=16
ny=de-nx
yJ= *_i64(a,uint32(ny))
yK= *_i64(a,uint32(ny)+8)
*_i64(a,uint32(bJ)+8)=yK
*_i64(a,uint32(bJ))=yJ
yL= *_i64(a,uint32(de))
yM= *_i64(a,uint32(de)+8)
*_i64(a,uint32(bJ+24))=yM
*_i64(a,uint32(bJ+nx))=yL
nz=32
nA=bJ+nz
if uint32(nA)<uint32(nw){bJ=nA
de=de+nz
goto fq
}
goto fp
dg:ha=g9
hb=df
nD=nC
fr:vl=int32(*_u8(a,uint32(hb)))
*_u8(a,uint32(ha))=uint8(vl)
hc=1
nE=ha+hc
nF=hb+hc
nG=nD-hc
if nG!=0{ha=nE
hb=nF
nD=nG
goto fr
}
nH=nE
nI=nF
goto dh
fs:bP=z
eW=aO
eX=eU
goto aj
ak:goto fs
dm:eV=int32(uint32(base.I32_ctz(n5^n4))>>3)
goto al
aK:if uint32(cY)<=uint32(bM){hp=dj
bN=bM
goto aL
}
vB=int32(*_u16(a,uint32(dj)))
vC=int32(*_u16(a,uint32(bM)))
if vB!=vC{hp=dj
bN=bM
goto aL
}
oc=2
hp=dj+oc
bN=bM+oc
aL:if uint32(bN)<uint32(c){goto ft
}
od=bN
fu:eV=od-dh
goto al
dl:dj=n3
bM=dh
goto aK
do:ob=z+di+8
dj=ob+ho
bM=ob
goto aK
ft:vD=int32(*_u8(a,uint32(hp)))
vE=int32(*_u8(a,uint32(bN)))
od=bN+base.B2i32(vD==vE)
goto fu
dp:yP= *_i64(a,uint32(z))
og= *_i32(a,uint32(l1)+12)
yQ= *_i64(a,uint32(z)+8)
*_i64(a,uint32(og)+8)=yQ
*_i64(a,uint32(og))=yP
vF= *_i32(a,uint32(l1)+4)
bO=vF
goto dq
dr: *_i32(a,uint32(l1)+36)=2
vH= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(bO-vH)>>3
goto ds
dt:ol=n
goto du
dv:om=dk
goto dw
dx:hs=C
goto dy
dz:on=n
goto dA
dB:oo=on
goto dC
dD:op=eY
goto dE
c:if uint32(e3)<=3{goto fv
}
fw:aS=v-f
aT= *_i32(a,uint32(l1)+12)
if uint32(v)<=uint32(ar){goto fx
}
if uint32(f)<=uint32(ar){goto fy
}
b3=f
hR=aT
fz:if uint32(v)<=uint32(b3){goto u
}
pD=(v-b3)&7
if pD==0{goto fA
}
hS=b3
hT=hR
pE=pD
fB:v8=int32(*_u8(a,uint32(hS)))
*_u8(a,uint32(hT))=uint8(v8)
hU=1
pF=hT+hU
pG=hS+hU
pH=pE-hU
if pH!=0{hS=pG
hT=pF
pE=pH
goto fB
}
pI=pG
pJ=pF
fC:if 4294967288<uint32(b3-v){goto u
}
Z=pI
aa=pJ
fD:v9=int32(*_u8(a,uint32(Z)))
*_u8(a,uint32(aa))=uint8(v9)
pK=1
wa=int32(*_u8(a,uint32(Z+pK)))
*_u8(a,uint32(aa+pK))=uint8(wa)
pL=2
wb=int32(*_u8(a,uint32(Z+pL)))
*_u8(a,uint32(aa+pL))=uint8(wb)
pM=3
wc=int32(*_u8(a,uint32(Z+pM)))
*_u8(a,uint32(aa+pM))=uint8(wc)
pN=4
wd=int32(*_u8(a,uint32(Z+pN)))
*_u8(a,uint32(aa+pN))=uint8(wd)
pO=5
we=int32(*_u8(a,uint32(Z+pO)))
*_u8(a,uint32(aa+pO))=uint8(we)
pP=6
wf=int32(*_u8(a,uint32(Z+pP)))
*_u8(a,uint32(aa+pP))=uint8(wf)
pQ=7
wg=int32(*_u8(a,uint32(Z+pQ)))
*_u8(a,uint32(aa+pQ))=uint8(wg)
pR=8
pS=Z+pR
if pS!=v{Z=pS
aa=aa+pR
goto fD
}
u:wh= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=wh+aS
hV= *_i32(a,uint32(l1)+4)
if uint32(aS)<65536{b4=hV
goto aM
}
*_i32(a,uint32(l1)+36)=1
wi= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(hV-wi)>>3
b4=hV
aM: *_i32(a,uint32(b4))=Y+3
*_u16(a,uint32(b4)+4)=uint16(aS)
hW=X-3
if uint32(hW)<65536{ff=b4
h4=hW
fg=ax
h5=X
h6=v
fh=Y
goto aa
}
h3=b4
qm=hW
qn=ax
qo=X
qp=v
qq=Y
goto cL
v:fa=k-as
hP=hO+8
if uint32(as)<=uint32(o){X=hP
Y=fa
v=k
goto c
}
if uint32(k)<=uint32(f){X=hP
Y=fa
v=k
goto c
}
pp=1
dx=k-pp
fb=as-pp
hQ=hP
fE:v6=int32(*_u8(a,uint32(dx)))
v7=int32(*_u8(a,uint32(fb)))
if v6!=v7{goto fF
}
pq=1
pr=dx-pq
ps=hQ+pq
if uint32(f)<uint32(dx){goto fG
}
fH:X=ps
Y=fa
v=pr+1
goto c
w:hK=k-aP
e7=hJ+4
if uint32(e5)<=uint32(x){aQ=k
b0=e7
dv=aP
aR=hK
goto x
}
yT= *_i64(a,uint32(dq))
if yT!=je{aQ=k
b0=e7
dv=aP
aR=hK
goto x
}
o9=8
pa=dq+o9
e8=F+o9
if uint32(W)<=uint32(e8){goto fI
}
pb= *_i32(a,uint32(pa))
pc= *_i32(a,uint32(e8))
if pb!=pc{goto fJ
}
dt=0
fK:pd=dt+(e5+(b+12))
pe=dt+(F+12)
if uint32(W)<=uint32(pe){goto fL
}
pf=dt+4
pg= *_i32(a,uint32(pd))
ph= *_i32(a,uint32(pe))
if pg==ph{dt=pf
goto fK
}
hM=int32(uint32(base.I32_ctz(ph^pg))>>3)+pf
aN:pk=hM+8
if uint32(pk)<=uint32(e7){aQ=k
b0=e7
dv=aP
aR=hK
goto x
}
aQ=F
b0=pk
dv=dq
aR=F-dq
x:if uint32(dv)<=uint32(o){X=b0
Y=aR
v=aQ
goto c
}
if uint32(aQ)<=uint32(f){X=b0
Y=aR
v=aQ
goto c
}
pl=1
dw=aQ-pl
e9=dv-pl
hN=b0
fM:v4=int32(*_u8(a,uint32(dw)))
v5=int32(*_u8(a,uint32(e9)))
if v4!=v5{goto fN
}
pm=1
pn=dw-pm
po=hN+pm
if uint32(f)<uint32(dw){goto fO
}
fP:X=po
Y=aR
v=pn+1
goto c
fQ:hJ=int32(uint32(base.I32_ctz(o0^o1))>>3)
goto w
fR:hO=int32(uint32(base.I32_ctz(oM^oN))>>3)
goto v
cC:fd=int32(uint32(base.I32_ctz(oA^oB))>>3)
goto Y
fS:oY=4
oZ=aP+oY
e6=k+oY
if uint32(W)<=uint32(e6){goto fT
}
o0= *_i32(a,uint32(oZ))
o1= *_i32(a,uint32(e6))
if o0!=o1{goto fQ
}
dr=0
fU:o2=dr+(hA+(b+8))
o3=dr+(k+8)
if uint32(W)<=uint32(o3){goto fV
}
o4=dr+4
o5= *_i32(a,uint32(o2))
o6= *_i32(a,uint32(o3))
if o5==o6{dr=o4
goto fU
}
hJ=int32(uint32(base.I32_ctz(o6^o5))>>3)+o4
goto w
X:if uint32(ow)<uint32(x){goto fW
}
hD=as
fX:yS= *_i64(a,uint32(hD))
je= *_i64(a,uint32(F))
hE=base.I32_wrap_i64(int64(uint64(je*-3523014627327384477)>>(uint(d7)%64)))
if yS!=jc{goto aO
}
if as!=hD{goto aO
}
oK=8
oL=as+oK
e4=k+oK
if uint32(W)<=uint32(e4){goto fY
}
oM= *_i32(a,uint32(oL))
oN= *_i32(a,uint32(e4))
if oM!=oN{goto fR
}
oO=12
bT=0
fZ:oP=bT+(k+oO)
if uint32(W)<=uint32(oP){goto f0
}
oQ=bT+4
oR= *_i32(a,uint32(bT+(as+oO)))
oS= *_i32(a,uint32(oP))
if oR==oS{bT=oQ
goto fZ
}
hO=int32(uint32(base.I32_ctz(oS^oR))>>3)+oQ
goto v
aP:if uint32(dl)<=uint32(bR){bS=bR
hC=do
goto aQ
}
vM=int32(*_u16(a,uint32(do)))
vN=int32(*_u16(a,uint32(bR)))
if vM!=vN{bS=bR
hC=do
goto aQ
}
oI=2
bS=bR+oI
hC=do+oI
aQ:if uint32(bS)<uint32(c){goto f1
}
oJ=bS
f2:fd=oJ-dm
goto Y
cB:bR=dm
do=oz
goto aP
cE:oH=dn+k+9
bR=oH
do=oH+e1
goto aP
f1:vO=int32(*_u8(a,uint32(hC)))
vP=int32(*_u8(a,uint32(bS)))
oJ=bS+base.B2i32(vO==vP)
goto f2
fW:hD=p
goto fX
aO:e5= *_i32(a,uint32(h+hE<<2))
dq=b+e5
aP=hA+b
if uint32(hA)<uint32(x){goto f3
}
hG=aP
f4:vU= *_i32(a,uint32(hG))
vV= *_i32(a,uint32(k))
if base.B2i32(vU==vV)&base.B2i32(aP==hG)==0{goto f5
}
goto fS
aR:if uint32(dl)<=uint32(bU){hF=dp
bV=bU
goto aS
}
vQ=int32(*_u16(a,uint32(dp)))
vR=int32(*_u16(a,uint32(bU)))
if vQ!=vR{hF=dp
bV=bU
goto aS
}
oU=2
hF=dp+oU
bV=bU+oU
aS:if uint32(bV)<uint32(c){goto f6
}
oV=bV
f7:hO=oV-e4
goto v
fY:dp=oL
bU=e4
goto aR
f0:oT=12
dp=bT+as+oT
bU=k+bT+oT
goto aR
f6:vS=int32(*_u8(a,uint32(hF)))
vT=int32(*_u8(a,uint32(bV)))
oV=bV+base.B2i32(vS==vT)
goto f7
f3:hG=p
goto f4
f5:if uint32(e2)<=uint32(F){goto f8
}
oW=e2
hH=e3
f9:oX=hH+F
if uint32(oX)<=uint32(r){ht=oX
hu=F
hv=hE
jd=je
hw=dq
hx=e5
hy=oW
hz=hH
F=ht
k=hu
ov=hv
jc=jd
as=hw
ow=hx
e2=hy
e3=hz
goto cA
}
ig=f
fm=e0
dH=ax
goto W
f8:oW=e2+256
hH=e3+1
goto f9
y:if uint32(bX)<uint32(c){goto ga
}
o8=bX
gb:hJ=o8-e6
goto w
aT:if uint32(dl)<=uint32(bW){bX=bW
hI=ds
goto y
}
vW=int32(*_u16(a,uint32(ds)))
vX=int32(*_u16(a,uint32(bW)))
if vW!=vX{bX=bW
hI=ds
goto y
}
o7=2
bX=bW+o7
hI=ds+o7
goto y
fT:ds=oZ
bW=e6
goto aT
fV:ds=o2
bW=k+dr+8
goto aT
ga:vY=int32(*_u8(a,uint32(hI)))
vZ=int32(*_u8(a,uint32(bX)))
o8=bX+base.B2i32(vY==vZ)
goto gb
fJ:hM=int32(uint32(base.I32_ctz(pb^pc))>>3)
goto aN
z:if uint32(bZ)<uint32(c){goto gc
}
pj=bZ
gd:hM=pj-e8
goto aN
aU:if uint32(dl)<=uint32(bY){bZ=bY
hL=du
goto z
}
v0=int32(*_u16(a,uint32(du)))
v1=int32(*_u16(a,uint32(bY)))
if v0!=v1{bZ=bY
hL=du
goto z
}
pi=2
bZ=bY+pi
hL=du+pi
goto z
fI:du=pa
bY=e8
goto aU
fL:du=pd
bY=F+dt+12
goto aU
gc:v2=int32(*_u8(a,uint32(hL)))
v3=int32(*_u8(a,uint32(bZ)))
pj=bZ+base.B2i32(v2==v3)
goto gd
fN:X=hN
Y=aR
v=dw+1
goto c
fO:if uint32(o)<uint32(e9){dw=pn
e9=e9-1
hN=po
goto fM
}
goto fP
fF:X=hQ
Y=fa
v=dx+1
goto c
fG:if uint32(o)<uint32(fb){dx=pr
fb=fb-1
hQ=ps
goto fE
}
goto fH
fv: *_i32(a,uint32(h+hE<<2))=F-b
goto fw
aV:wj= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=wj+aS
wk= *_i32(a,uint32(l1)+4)
b4=wk
goto aM
fx:yU= *_i64(a,uint32(f))
yV= *_i64(a,uint32(f)+8)
*_i64(a,uint32(aT)+8)=yV
*_i64(a,uint32(aT))=yU
if uint32(aS)<17{goto aV
}
yW= *_i64(a,uint32(f)+16)
fc= *_i32(a,uint32(l1)+12)
yX= *_i64(a,uint32(f)+24)
*_i64(a,uint32(fc)+24)=yX
*_i64(a,uint32(fc)+16)=yW
if uint32(aS)<33{goto aV
}
b1=fc+32
dy=f+48
ge:pt=16
pu=dy-pt
yY= *_i64(a,uint32(pu))
yZ= *_i64(a,uint32(pu)+8)
*_i64(a,uint32(b1)+8)=yZ
*_i64(a,uint32(b1))=yY
y0= *_i64(a,uint32(dy))
y1= *_i64(a,uint32(dy)+8)
*_i64(a,uint32(b1+24))=y1
*_i64(a,uint32(b1+pt))=y0
pv=32
pw=b1+pv
if uint32(pw)<uint32(fc+aS){b1=pw
dy=dy+pv
goto ge
}
goto u
fy:y2= *_i64(a,uint32(f))
y3= *_i64(a,uint32(f)+8)
*_i64(a,uint32(aT)+8)=y3
*_i64(a,uint32(aT))=y2
px=ar-f
py=aT+px
if 17<=uint32(px){goto gf
}
gg:b3=ar
hR=py
goto fz
gf:dz=f+32
b2=aT+16
gh:pz=16
pA=dz-pz
y4= *_i64(a,uint32(pA))
y5= *_i64(a,uint32(pA)+8)
*_i64(a,uint32(b2)+8)=y5
*_i64(a,uint32(b2))=y4
y6= *_i64(a,uint32(dz))
y7= *_i64(a,uint32(dz)+8)
*_i64(a,uint32(b2+24))=y7
*_i64(a,uint32(b2+pz))=y6
pB=32
pC=b2+pB
if uint32(pC)<uint32(py){dz=dz+pB
b2=pC
goto gh
}
goto gg
fA:pI=b3
pJ=hR
goto fC
aW:ww= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=ww+aU
wx= *_i32(a,uint32(l1)+4)
b7=wx
goto Z
cF:y8= *_i64(a,uint32(f))
y9= *_i64(a,uint32(f)+8)
*_i64(a,uint32(aV)+8)=y9
*_i64(a,uint32(aV))=y8
if uint32(aU)<17{goto aW
}
za= *_i64(a,uint32(f)+16)
fe= *_i32(a,uint32(l1)+12)
zb= *_i64(a,uint32(f)+24)
*_i64(a,uint32(fe)+24)=zb
*_i64(a,uint32(fe)+16)=za
if uint32(aU)<33{goto aW
}
b5=fe+32
dA=f+48
gi:pT=16
pU=dA-pT
zc= *_i64(a,uint32(pU))
zd= *_i64(a,uint32(pU)+8)
*_i64(a,uint32(b5)+8)=zd
*_i64(a,uint32(b5))=zc
ze= *_i64(a,uint32(dA))
zf= *_i64(a,uint32(dA)+8)
*_i64(a,uint32(b5+24))=zf
*_i64(a,uint32(b5+pT))=ze
pV=32
pW=b5+pV
if uint32(pW)<uint32(fe+aU){b5=pW
dA=dA+pV
goto gi
}
goto g
cG:zg= *_i64(a,uint32(f))
zh= *_i64(a,uint32(f)+8)
*_i64(a,uint32(aV)+8)=zh
*_i64(a,uint32(aV))=zg
pX=ar-f
pY=aV+pX
if 17<=uint32(pX){goto gj
}
gk:hX=pY
dC=ar
goto cH
gj:b6=aV+16
dB=f+32
gl:pZ=16
p0=dB-pZ
zi= *_i64(a,uint32(p0))
zj= *_i64(a,uint32(p0)+8)
*_i64(a,uint32(b6)+8)=zj
*_i64(a,uint32(b6))=zi
zk= *_i64(a,uint32(dB))
zl= *_i64(a,uint32(dB)+8)
*_i64(a,uint32(b6+24))=zl
*_i64(a,uint32(b6+pZ))=zk
p1=32
p2=b6+p1
if uint32(p2)<uint32(pY){b6=p2
dB=dB+p1
goto gl
}
goto gk
cI:hY=hX
hZ=dC
p5=p4
gm:wl=int32(*_u8(a,uint32(hZ)))
*_u8(a,uint32(hY))=uint8(wl)
h0=1
p6=hY+h0
p7=hZ+h0
p8=p5-h0
if p8!=0{hY=p6
hZ=p7
p5=p8
goto gm
}
p9=p6
qa=p7
goto cJ
gn:cc=A
fk=aW
fl=fi
goto ab
ac:goto gn
cO:fj=int32(uint32(base.I32_ctz(qx^qw))>>3)
goto ad
aX:if uint32(dl)<=uint32(b9){id=dG
ca=b9
goto aY
}
wB=int32(*_u16(a,uint32(dG)))
wC=int32(*_u16(a,uint32(b9)))
if wB!=wC{id=dG
ca=b9
goto aY
}
qE=2
id=dG+qE
ca=b9+qE
aY:if uint32(ca)<uint32(c){goto gp
}
qF=ca
gq:fj=qF-dE
goto ad
cN:dG=qv
b9=dE
goto aX
cQ:qD=A+dF+8
dG=qD+ic
b9=qD
goto aX
gp:wD=int32(*_u8(a,uint32(id)))
wE=int32(*_u8(a,uint32(ca)))
qF=ca+base.B2i32(wD==wE)
goto gq
cR:zo= *_i64(a,uint32(A))
qI= *_i32(a,uint32(l1)+12)
zp= *_i64(a,uint32(A)+8)
*_i64(a,uint32(qI)+8)=zp
*_i64(a,uint32(qI))=zo
wF= *_i32(a,uint32(l1)+4)
cb=wF
goto cS
cT: *_i32(a,uint32(l1)+36)=2
wH= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(cb-wH)>>3
goto cU
cV:qN=n
goto cW
cX:qO=dH
goto cY
cZ:ih=C
goto c0
c1:qP=n
goto c2
c3:qQ=qP
goto c4
c5:qR=fm
goto c6
d:if uint32(fr)<=3{goto gr
}
gs:a0=w-g
a1= *_i32(a,uint32(l1)+12)
if uint32(w)<=uint32(at){goto gt
}
if uint32(g)<=uint32(at){goto gu
}
cq=g
iG=a1
gv:if uint32(w)<=uint32(cq){goto A
}
r5=(w-cq)&7
if r5==0{goto gw
}
iH=cq
iI=iG
r6=r5
gx:w8=int32(*_u8(a,uint32(iH)))
*_u8(a,uint32(iI))=uint8(w8)
iJ=1
r7=iI+iJ
r8=iH+iJ
r9=r6-iJ
if r9!=0{iH=r8
iI=r7
r6=r9
goto gx
}
sa=r8
sb=r7
gy:if 4294967288<uint32(cq-w){goto A
}
ag=sa
ah=sb
gz:w9=int32(*_u8(a,uint32(ag)))
*_u8(a,uint32(ah))=uint8(w9)
sc=1
xa=int32(*_u8(a,uint32(ag+sc)))
*_u8(a,uint32(ah+sc))=uint8(xa)
sd=2
xb=int32(*_u8(a,uint32(ag+sd)))
*_u8(a,uint32(ah+sd))=uint8(xb)
se=3
xc=int32(*_u8(a,uint32(ag+se)))
*_u8(a,uint32(ah+se))=uint8(xc)
sf=4
xd=int32(*_u8(a,uint32(ag+sf)))
*_u8(a,uint32(ah+sf))=uint8(xd)
sg=5
xe=int32(*_u8(a,uint32(ag+sg)))
*_u8(a,uint32(ah+sg))=uint8(xe)
sh=6
xf=int32(*_u8(a,uint32(ag+sh)))
*_u8(a,uint32(ah+sh))=uint8(xf)
si=7
xg=int32(*_u8(a,uint32(ag+si)))
*_u8(a,uint32(ah+si))=uint8(xg)
sj=8
sk=ag+sj
if sk!=w{ag=sk
ah=ah+sj
goto gz
}
A:xh= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=xh+a0
iK= *_i32(a,uint32(l1)+4)
if uint32(a0)<65536{cr=iK
goto aZ
}
*_i32(a,uint32(l1)+36)=1
xi= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(iK-xi)>>3
cr=iK
aZ: *_i32(a,uint32(cr))=af+3
*_u16(a,uint32(cr)+4)=uint16(a0)
iL=ae-3
if uint32(iL)<65536{fD=cr
iT=iL
fE=ay
iU=ae
iV=w
fF=af
goto S
}
iS=cr
sO=iL
sP=ay
sQ=ae
sR=w
sS=af
goto cd
B:fy=l-au
iE=iD+8
if uint32(au)<=uint32(o){ae=iE
af=fy
w=l
goto d
}
if uint32(l)<=uint32(g){ae=iE
af=fy
w=l
goto d
}
rR=1
dU=l-rR
fz=au-rR
iF=iE
gA:w6=int32(*_u8(a,uint32(dU)))
w7=int32(*_u8(a,uint32(fz)))
if w6!=w7{goto gB
}
rS=1
rT=dU-rS
rU=iF+rS
if uint32(g)<uint32(dU){goto gC
}
gD:ae=rU
af=fy
w=rT+1
goto d
C:iz=l-aX
fv=iy+4
if uint32(ft)<=uint32(x){aY=l
cn=fv
dS=aX
aZ=iz
goto D
}
zs= *_i64(a,uint32(dN))
if zs!=jh{aY=l
cn=fv
dS=aX
aZ=iz
goto D
}
rB=8
rC=dN+rB
fw=G+rB
if uint32(ad)<=uint32(fw){goto gE
}
rD= *_i32(a,uint32(rC))
rE= *_i32(a,uint32(fw))
if rD!=rE{goto gF
}
dQ=0
gG:rF=dQ+(ft+(b+12))
rG=dQ+(G+12)
if uint32(ad)<=uint32(rG){goto gH
}
rH=dQ+4
rI= *_i32(a,uint32(rF))
rJ= *_i32(a,uint32(rG))
if rI==rJ{dQ=rH
goto gG
}
iB=int32(uint32(base.I32_ctz(rJ^rI))>>3)+rH
a0:rM=iB+8
if uint32(rM)<=uint32(fv){aY=l
cn=fv
dS=aX
aZ=iz
goto D
}
aY=G
cn=rM
dS=dN
aZ=G-dN
D:if uint32(dS)<=uint32(o){ae=cn
af=aZ
w=aY
goto d
}
if uint32(aY)<=uint32(g){ae=cn
af=aZ
w=aY
goto d
}
rN=1
dT=aY-rN
fx=dS-rN
iC=cn
gI:w4=int32(*_u8(a,uint32(dT)))
w5=int32(*_u8(a,uint32(fx)))
if w4!=w5{goto gJ
}
rO=1
rP=dT-rO
rQ=iC+rO
if uint32(g)<uint32(dT){goto gK
}
gL:ae=rQ
af=aZ
w=rP+1
goto d
gM:iy=int32(uint32(base.I32_ctz(rs^rt))>>3)
goto C
gN:iD=int32(uint32(base.I32_ctz(re^rf))>>3)
goto B
b4:fB=int32(uint32(base.I32_ctz(q2^q3))>>3)
goto Q
gO:rq=4
rr=aX+rq
fu=l+rq
if uint32(ad)<=uint32(fu){goto gP
}
rs= *_i32(a,uint32(rr))
rt= *_i32(a,uint32(fu))
if rs!=rt{goto gM
}
dO=0
gQ:ru=dO+(ip+(b+8))
rv=dO+(l+8)
if uint32(ad)<=uint32(rv){goto gR
}
rw=dO+4
rx= *_i32(a,uint32(ru))
ry= *_i32(a,uint32(rv))
if rx==ry{dO=rw
goto gQ
}
iy=int32(uint32(base.I32_ctz(ry^rx))>>3)+rw
goto C
P:if uint32(qY)<uint32(x){goto gS
}
is=au
gT:zr= *_i64(a,uint32(is))
jh= *_i64(a,uint32(G))
it=base.I32_wrap_i64(int64(uint64(jh*-3523014627327384477)>>(uint(d8)%64)))
if zr!=jf{goto a1
}
if au!=is{goto a1
}
rc=8
rd=au+rc
fs=l+rc
if uint32(ad)<=uint32(fs){goto gU
}
re= *_i32(a,uint32(rd))
rf= *_i32(a,uint32(fs))
if re!=rf{goto gN
}
rg=12
cg=0
gV:rh=cg+(l+rg)
if uint32(ad)<=uint32(rh){goto gW
}
ri=cg+4
rj= *_i32(a,uint32(cg+(au+rg)))
rk= *_i32(a,uint32(rh))
if rj==rk{cg=ri
goto gV
}
iD=int32(uint32(base.I32_ctz(rk^rj))>>3)+ri
goto B
a2:if uint32(dI)<=uint32(ce){cf=ce
ir=dL
goto a3
}
wM=int32(*_u16(a,uint32(dL)))
wN=int32(*_u16(a,uint32(ce)))
if wM!=wN{cf=ce
ir=dL
goto a3
}
ra=2
cf=ce+ra
ir=dL+ra
a3:if uint32(cf)<uint32(c){goto gX
}
rb=cf
gY:fB=rb-dJ
goto Q
b3:ce=dJ
dL=q1
goto a2
b6:q9=dK+l+9
ce=q9
dL=q9+fp
goto a2
gX:wO=int32(*_u8(a,uint32(ir)))
wP=int32(*_u8(a,uint32(cf)))
rb=cf+base.B2i32(wO==wP)
goto gY
gS:is=p
goto gT
a1:ft= *_i32(a,uint32(h+it<<2))
dN=b+ft
aX=ip+b
if uint32(ip)<uint32(x){goto gZ
}
iv=aX
g0:wU= *_i32(a,uint32(iv))
wV= *_i32(a,uint32(l))
if base.B2i32(wU==wV)&base.B2i32(aX==iv)==0{goto g1
}
goto gO
a4:if uint32(dI)<=uint32(ch){iu=dM
ci=ch
goto a5
}
wQ=int32(*_u16(a,uint32(dM)))
wR=int32(*_u16(a,uint32(ch)))
if wQ!=wR{iu=dM
ci=ch
goto a5
}
rm=2
iu=dM+rm
ci=ch+rm
a5:if uint32(ci)<uint32(c){goto g2
}
rn=ci
g3:iD=rn-fs
goto B
gU:dM=rd
ch=fs
goto a4
gW:rl=12
dM=cg+au+rl
ch=l+cg+rl
goto a4
g2:wS=int32(*_u8(a,uint32(iu)))
wT=int32(*_u8(a,uint32(ci)))
rn=ci+base.B2i32(wS==wT)
goto g3
gZ:iv=p
goto g0
g1:if uint32(fq)<=uint32(G){goto g4
}
ro=fq
iw=fr
g5:rp=iw+G
if uint32(rp)<=uint32(r){ii=rp
ij=G
ik=it
jg=jh
il=dN
im=ft
in=ro
io=iw
G=ii
l=ij
qX=ik
jf=jg
au=il
qY=im
fq=in
fr=io
goto b2
}
i4=g
fK=fo
d4=ay
goto O
g4:ro=fq+256
iw=fr+1
goto g5
E:if uint32(ck)<uint32(c){goto g6
}
rA=ck
g7:iy=rA-fu
goto C
a6:if uint32(dI)<=uint32(cj){ck=cj
ix=dP
goto E
}
wW=int32(*_u16(a,uint32(dP)))
wX=int32(*_u16(a,uint32(cj)))
if wW!=wX{ck=cj
ix=dP
goto E
}
rz=2
ck=cj+rz
ix=dP+rz
goto E
gP:dP=rr
cj=fu
goto a6
gR:dP=ru
cj=l+dO+8
goto a6
g6:wY=int32(*_u8(a,uint32(ix)))
wZ=int32(*_u8(a,uint32(ck)))
rA=ck+base.B2i32(wY==wZ)
goto g7
gF:iB=int32(uint32(base.I32_ctz(rD^rE))>>3)
goto a0
F:if uint32(cm)<uint32(c){goto g8
}
rL=cm
g9:iB=rL-fw
goto a0
a7:if uint32(dI)<=uint32(cl){cm=cl
iA=dR
goto F
}
w0=int32(*_u16(a,uint32(dR)))
w1=int32(*_u16(a,uint32(cl)))
if w0!=w1{cm=cl
iA=dR
goto F
}
rK=2
cm=cl+rK
iA=dR+rK
goto F
gE:dR=rC
cl=fw
goto a7
gH:dR=rF
cl=G+dQ+12
goto a7
g8:w2=int32(*_u8(a,uint32(iA)))
w3=int32(*_u8(a,uint32(cm)))
rL=cm+base.B2i32(w2==w3)
goto g9
gJ:ae=iC
af=aZ
w=dT+1
goto d
gK:if uint32(o)<uint32(fx){dT=rP
fx=fx-1
iC=rQ
goto gI
}
goto gL
gB:ae=iF
af=fy
w=dU+1
goto d
gC:if uint32(o)<uint32(fz){dU=rT
fz=fz-1
iF=rU
goto gA
}
goto gD
gr: *_i32(a,uint32(h+it<<2))=G-b
goto gs
a8:xj= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=xj+a0
xk= *_i32(a,uint32(l1)+4)
cr=xk
goto aZ
gt:zt= *_i64(a,uint32(g))
zu= *_i64(a,uint32(g)+8)
*_i64(a,uint32(a1)+8)=zu
*_i64(a,uint32(a1))=zt
if uint32(a0)<17{goto a8
}
zv= *_i64(a,uint32(g)+16)
fA= *_i32(a,uint32(l1)+12)
zw= *_i64(a,uint32(g)+24)
*_i64(a,uint32(fA)+24)=zw
*_i64(a,uint32(fA)+16)=zv
if uint32(a0)<33{goto a8
}
co=fA+32
dV=g+48
ha:rV=16
rW=dV-rV
zx= *_i64(a,uint32(rW))
zy= *_i64(a,uint32(rW)+8)
*_i64(a,uint32(co)+8)=zy
*_i64(a,uint32(co))=zx
zz= *_i64(a,uint32(dV))
zA= *_i64(a,uint32(dV)+8)
*_i64(a,uint32(co+24))=zA
*_i64(a,uint32(co+rV))=zz
rX=32
rY=co+rX
if uint32(rY)<uint32(fA+a0){co=rY
dV=dV+rX
goto ha
}
goto A
gu:zB= *_i64(a,uint32(g))
zC= *_i64(a,uint32(g)+8)
*_i64(a,uint32(a1)+8)=zC
*_i64(a,uint32(a1))=zB
rZ=at-g
r0=a1+rZ
if 17<=uint32(rZ){goto hb
}
hc:cq=at
iG=r0
goto gv
hb:dW=g+32
cp=a1+16
hd:r1=16
r2=dW-r1
zD= *_i64(a,uint32(r2))
zE= *_i64(a,uint32(r2)+8)
*_i64(a,uint32(cp)+8)=zE
*_i64(a,uint32(cp))=zD
zF= *_i64(a,uint32(dW))
zG= *_i64(a,uint32(dW)+8)
*_i64(a,uint32(cp+24))=zG
*_i64(a,uint32(cp+r1))=zF
r3=32
r4=cp+r3
if uint32(r4)<uint32(r0){dW=dW+r3
cp=r4
goto hd
}
goto hc
gw:sa=cq
sb=iG
goto gy
a9:xw= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=xw+a2
xx= *_i32(a,uint32(l1)+4)
cu=xx
goto R
b7:zH= *_i64(a,uint32(g))
zI= *_i64(a,uint32(g)+8)
*_i64(a,uint32(a3)+8)=zI
*_i64(a,uint32(a3))=zH
if uint32(a2)<17{goto a9
}
zJ= *_i64(a,uint32(g)+16)
fC= *_i32(a,uint32(l1)+12)
zK= *_i64(a,uint32(g)+24)
*_i64(a,uint32(fC)+24)=zK
*_i64(a,uint32(fC)+16)=zJ
if uint32(a2)<33{goto a9
}
cs=fC+32
dX=g+48
he:sl=16
sm=dX-sl
zL= *_i64(a,uint32(sm))
zM= *_i64(a,uint32(sm)+8)
*_i64(a,uint32(cs)+8)=zM
*_i64(a,uint32(cs))=zL
zN= *_i64(a,uint32(dX))
zO= *_i64(a,uint32(dX)+8)
*_i64(a,uint32(cs+24))=zO
*_i64(a,uint32(cs+sl))=zN
sn=32
so=cs+sn
if uint32(so)<uint32(fC+a2){cs=so
dX=dX+sn
goto he
}
goto f
b8:zP= *_i64(a,uint32(g))
zQ= *_i64(a,uint32(g)+8)
*_i64(a,uint32(a3)+8)=zQ
*_i64(a,uint32(a3))=zP
sp=at-g
sq=a3+sp
if 17<=uint32(sp){goto hf
}
hg:iM=sq
dZ=at
goto b9
hf:ct=a3+16
dY=g+32
hh:sr=16
ss=dY-sr
zR= *_i64(a,uint32(ss))
zS= *_i64(a,uint32(ss)+8)
*_i64(a,uint32(ct)+8)=zS
*_i64(a,uint32(ct))=zR
zT= *_i64(a,uint32(dY))
zU= *_i64(a,uint32(dY)+8)
*_i64(a,uint32(ct+24))=zU
*_i64(a,uint32(ct+sr))=zT
st=32
su=ct+st
if uint32(su)<uint32(sq){ct=su
dY=dY+st
goto hh
}
goto hg
ca:iN=iM
iO=dZ
sx=sw
hi:xl=int32(*_u8(a,uint32(iO)))
*_u8(a,uint32(iN))=uint8(xl)
iP=1
sy=iN+iP
sz=iO+iP
sA=sx-iP
if sA!=0{iN=sy
iO=sz
sx=sA
goto hi
}
sB=sy
sC=sz
goto cb
hj:cz=B
fI=a4
fJ=fG
goto T
U:goto hj
cg:fH=int32(uint32(base.I32_ctz(sZ^sY))>>3)
goto V
ba:if uint32(dI)<=uint32(cw){i2=d3
cx=cw
goto bb
}
xB=int32(*_u16(a,uint32(d3)))
xC=int32(*_u16(a,uint32(cw)))
if xB!=xC{i2=d3
cx=cw
goto bb
}
s6=2
i2=d3+s6
cx=cw+s6
bb:if uint32(cx)<uint32(c){goto hk
}
s7=cx
hl:fH=s7-d1
goto V
cf:d3=sX
cw=d1
goto ba
ci:s5=B+d2+8
d3=s5+i1
cw=s5
goto ba
hk:xD=int32(*_u8(a,uint32(i2)))
xE=int32(*_u8(a,uint32(cx)))
s7=cx+base.B2i32(xD==xE)
goto hl
cj:zX= *_i64(a,uint32(B))
ta= *_i32(a,uint32(l1)+12)
zY= *_i64(a,uint32(B)+8)
*_i64(a,uint32(ta)+8)=zY
*_i64(a,uint32(ta))=zX
xF= *_i32(a,uint32(l1)+4)
cy=xF
goto ck
cl: *_i32(a,uint32(l1)+36)=2
xH= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(cy-xH)>>3
goto cm
cn:tf=n
goto co
cp:tg=d4
goto cq
cr:i5=C
goto cs
ct:th=n
goto cu
cv:ti=th
goto cw
cx:tj=fK
goto cy
}
func Fn15949(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,eE,eF,eG,b,ap,eH,cb,eI,aF,eJ,eK,eL,eM,bh,eN int32
var eO,cc,aG,eP,eQ,eR,cd,eS,eT,eU,eV,eW,eX,eY,ce,am int32
var aH,eZ,e0,e1,e2,e3,aS,e4,aT,e5,bi,cf,e6,cg,e7,bj int32
var ch,e8,aI,e9,bk,fa,fb,fc,fd,ci,cj,ck,fe,ff,cl,cm int32
var af,cn,aU,fg,co,fh,fi,fj,cp,fk,cq,fl,fm,aq,fn,fo int32
var fp,cr,fq,cs,fr,fs,aV,ft,ct,fu,fv,cu,fw,cv,fx,fy int32
var fz,fA,fB,fC,cw,fD,cx,fE,fF,cy,ai,fG,fH,cz,bl,o int32
var fI,fJ,fK,fL,bm,cA,aW,aJ,fM,fN,fO,fP,fQ,aX,fR,fS int32
var fT,cB,fU,cC,fV,fW,aK,fX,cD,bn,bo,fY,cE,fZ,aY,f0 int32
var f1,f2,cF,f3,cG,f4,f5,cH,f6,f7,cI,f8,cJ,f9,ga,gb int32
var gc,cK,gd,cL,ge,gf,cM,aZ,gg,cN,cO,cP,aL,a0,cQ,cR int32
var gh,gi,bp,gj,gk,gl,gm,gn,gp,gq,gr,gs,gt,cS,gu,gv int32
var cT,gw,gx,cU,gy,gz,gA,gB,cV,cW,cX,ar,cY,gC,cZ,gD int32
var c0,gE,bq,gF,gG,c1,gH,c2,gI,gJ,c3,br,c4,gK,gL,gM int32
var c5,gN,c6,gO,gP,as,gQ,gR,gS,gT,c7,gU,c8,gV,gW,c9 int32
var a1,gX,gY,da,db,gZ,g0,dc,g1,dd,g2,g3,g4,g5,de,g6 int32
var df,g7,g8,bs,at,g9,ha,hb,hc,bt,hd,he,hf,hg,hh,hi int32
var hj,hk,dg,hl,hm,dh,hn,ho,di,hp,hq,dj,au,dk,hr,dl int32
var hs,dm,an,ht,av,dn,aM,do,hu,hv,a2,a3,hw,h,dp,hx int32
var hy,hz,hA,hB,hC,dq,hD,dr,hE,hF,bu,hG,ds,hH,hI,dt int32
var hJ,hK,du,dv,dw,hL,a4,dx,hM,dy,p,hN,bv,bw,dz,dA int32
var aN,aO,dB,bx,by,a5,aP,dC,a6,hO,hP,a7,hQ,bz,hR,hS int32
var dD,dE,hT,hU,hV,aw,hW,hX,hY,i,bA,bB,bC,dF,bD,K int32
var L,N,O,P,Q,R,S,T,U,hZ,r,s,t,u,v,w int32
var x,y,z,dG,h0,dH,ag,d,e,A,f,g,ah,aj,ak,dI int32
var bE,V,W,X,Y,Z,aa,ab,ac,ad,ae,h1,B,C,D,E int32
var F,G,H,I,J,dJ,j,k,l,n,ax,ay,az,aA,aB,h2 int32
var bF,h3,h4,h5,dK,h6,dL,h7,dM,h8,dN,h9,ia,ib,dO,ic int32
var dP,id,dQ,ie,dR,ig,ih,ii,ij,ik,dS,il,im,in,bG,io int32
var ip,iq,ir,is,bH,it,iu,iv,bI,iw,ix,iy,iz,iA,dT,iB int32
var iC,iD,bJ,iE,aC,a8,iF,iG,iH,iI,dU,iJ,a9,iK,iL,iM int32
var iN,iO,iP,iQ,iR,iS,dV,iT,iU,iV,iW,iX,dW,iY,iZ,i0 int32
var bK,i1,i2,i3,i4,i5,i6,i7,i8,i9,ja,bL,jb,jc,jd,je int32
var jf,dX,jg,jh,ji,jj,jk,dY,jl,jm,jn,jo,jp,dZ,jq,jr int32
var js,bM,jt,ju,jv,jw,jx,d0,jy,jz,jA,jB,jC,d1,jD,jE int32
var jF,jG,jH,d2,jI,jJ,jK,jL,jM,d3,jN,jO,jP,jQ,jR,bN int32
var jS,jT,jU,bO,jV,jW,jX,jY,jZ,d4,j0,j1,j2,j3,j4,bP int32
var j5,j6,j7,j8,j9,ka,kb,kc,kd,ke,d5,kf,kg,kh,ki,kj int32
var bQ,kk,kl,km,bR,kn,ko,kp,kq,kr,d6,ks,kt,ku,kv,kw int32
var d7,kx,ky,kz,kA,kB,kC,kD,kE,kF,kG,d8,kH,kI,kJ,bS int32
var kK,kL,kM,kN,kO,d9,kP,kQ,kR,bT,kS,ba,bb,kT,kU,kV int32
var kW,kX,ea,eb,ec,al,bc,bd,bU,ed,bV,ao,kY,kZ,k0,k1 int32
var bW,k2,k3,k4,k5,k6,bX,k7,k8,aD,k9,la,ee,lb,aE,ef int32
var lc,bY,eg,bZ,b0,eh,b1,ei,ld,le,ej,lf,ek,el,be,b2 int32
var lg,aQ,aR,lh,bf,em,en,eo,ep,eq,er,es,b3,et,bg,b4 int32
var li,eu,ev,ew,b5,b6,b7,ex,b8,ey,ez,lj,b9,eA,lk,ll int32
var lm,eB,ca,eC,ln,eD,lo,lp,q int32
_,_,_,_,_,_=eV,eX,e1,fK,fO,hy
c=0
eE=m.G0
eF=m.G4
if eE-eF<65536{goto aq
}
eG=m.G0
b=eG-16
m.G0=b
ap= -1
eH= *_i32(a,uint32(l1))
if eH!=4{q=ap
goto d
}
cb= *_i32(a,uint32(l1)+48)
if cb&4194304!=0{goto ar
}
eI= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+52)=4
*_i32(a,uint32(l1)+48)=cb|4194304
aF= *_i32(a,uint32(l1)+64)
if aF==0{goto as
}
cd= *_i32(a,uint32(aF))
if cd==1{goto j
}
eS=int32(*_u8(a,uint32(aF)+50))
if eS&64!=0{goto j
}
eT= *_i32(a,uint32(l0))
if eT!=1{goto at
}
switch cd-4{case 0:goto au
case 1:goto av
default:}
j:ce= *_i32(a,uint32(l1)+92)
if ce!=0{goto aw
}
ax:af= *_i32(a,uint32(l1)+64)
cn=0
*_i32(a,uint32(b)+12)=cn
if af==cn{goto ay
}
co= *_i32(a,uint32(af))
switch co-1{case 0:goto az
default:case 3:goto J
}
aA:fi=Fn15945(m,b+12,af)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
cp=0
Fn15919(m,l0,3008,l1,0,8921610,fi,cp,cp)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
cq= *_i32(a,uint32(b)+12)
if cq==0{goto b
}
fl= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[fl].(func(*base.Module,int32))(m,cq)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
b:lo= *_i32(a,uint32(l0)+20)
if lo==eI{goto aB
}
lp= *_i32(a,uint32(l0)+16)
q=lp
d:m.G0=b+16
return q
aq:base.Wasm_trap_unreachable()
for{}
ar:q=0
goto d
as:eJ=Fn15578(m,9716496)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
eL=Fn15592(m,eJ,8923877)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
bh=Fn15592(m,eL,9822789)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
eO= *_i32(a,uint32(l0))
switch eO-1{case 0:goto aC
case 1:cc=1818
goto K
default:}
aD:if bh==0{q=ap
goto d
}
eQ= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[eQ].(func(*base.Module,int32))(m,bh)
a=m.M
eR=m.ExcPending
if eR==0{q=ap
goto d
}
a:return 0
K:aG=0
Fn15894(m,l0,2,cc,aG,aG,bh,8696673,aG,aG,aG)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
goto aD
aC:cc=3069
goto K
at:Fn15891(m,l0,8686900,8448835)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
goto j
au:eX=Fn15949(m,l0,aF)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
goto j
av:eV=Fn15950(m,l0,aF)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
goto j
aw:am=ce
aE:aH= *_i32(a,uint32(am)+4)
eZ= *_i32(a,uint32(aH))
if eZ==1{aS=aH
goto L
}
e0=int32(*_u8(a,uint32(aH)+50))
if e0&64!=0{aS=aH
goto L
}
e1=Fn16020(m,aH,l0)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
e3= *_i32(a,uint32(am)+4)
aS=e3
L:e4=int32(*_u8(a,uint32(aS)+48))
if e4&128==0{goto l
}
aT=aS
aF:e5= *_i32(a,uint32(aT))
if e5!=4{goto l
}
bi= *_i32(a,uint32(aT)+92)
if bi==0{goto aG
}
e6= *_i32(a,uint32(bi)+4)
*_i32(a,uint32(am)+4)=e6
cg= *_i32(a,uint32(bi))
if cg==0{goto l
}
e7= *_i32(a,uint32(am))
bj=cg
ch=am
aH:e8= *(*int32)(unsafe.Add(a,_consts[40]))
aI=m.T0[e8].(func(*base.Module,int32)int32)(m,8)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
if aI==0{goto aI
}
*_i32(a,uint32(ch))=aI
*_i32(a,uint32(aI))=e7
ff= *_i32(a,uint32(bj)+4)
*_i32(a,uint32(aI)+4)=ff
cl= *_i32(a,uint32(bj))
if cl!=0{bj=cl
ch=aI
goto aH
}
l:cm= *_i32(a,uint32(am))
if cm!=0{am=cm
goto aE
}
goto ax
aG:cf= *_i32(a,uint32(aT)+64)
if cf!=0{aT=cf
goto aF
}
goto l
aI:bk=0
if l0!=0{goto aJ
}
ci=bk
cj=bk
ck=bk
aK:Fn15147(m,cj,ci,ck,16,0)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
q=ap
goto d
aJ: *_i32(a,uint32(l0)+16)=2
fa= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=fa+1
fb= *_i32(a,uint32(l0)+4)
fc= *_i32(a,uint32(l0)+24)
fd= *_i32(a,uint32(l0)+8)
ci=fd
cj=fc
ck=fb
goto aK
ay:aU=0
Fn15919(m,l0,3008,l1,aU,8482351,aU,aU,aU)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
goto b
J:aq= *_i32(a,uint32(l1)+48)
if aq&192==0{goto m
}
if aq&4!=0{goto m
}
switch co-1{case 0:goto aL
default:case 3:goto m
}
aM:fo=Fn15945(m,b+12,af)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
cr=0
Fn15919(m,l0,3008,l1,0,9564026,fo,cr,cr)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
cs= *_i32(a,uint32(b)+12)
if cs==0{goto b
}
fr= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[fr].(func(*base.Module,int32))(m,cs)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
goto b
az:fh= *_i32(a,uint32(af)+88)
if fh!=45{goto J
}
goto aA
m:if aq&448==0{goto aN
}
ct= *_i32(a,uint32(af)+48)
if ct&1024!=0{goto aO
}
*_i32(a,uint32(b)+12)=0
fz= *_i32(a,uint32(l1))
if fz!=4{goto aP
}
if aq&256!=0{goto aQ
}
if aq&64!=0{goto aR
}
if aq&128==0{goto e
}
bm=l1+92
cA=bm
aS:aW= *_i32(a,uint32(cA))
if aW==0{goto aT
}
aJ= *_i32(a,uint32(aW)+4)
fM= *_i32(a,uint32(aJ))
if fM==1{aX=aJ
goto M
}
fN=int32(*_u8(a,uint32(aJ)+50))
if fN&64!=0{aX=aJ
goto M
}
fO=Fn16020(m,aJ,l0)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
fQ= *_i32(a,uint32(aW)+4)
aX=fQ
M:fR=int32(*_u16(a,uint32(aX)+48))
if fR&320!=0{cA=aW
goto aS
}
fS=Fn15945(m,b+12,aX)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
cB=0
Fn15919(m,l0,3023,l1,0,8917702,fS,cB,cB)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
cC= *_i32(a,uint32(b)+12)
if cC==0{goto b
}
fV= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[fV].(func(*base.Module,int32))(m,cC)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
goto b
aL:fn= *_i32(a,uint32(af)+88)
if fn==46{goto m
}
goto aM
aN:aV=0
Fn15919(m,l0,3008,l1,aV,8484306,aV,aV,aV)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
goto b
aO:fu=Fn15945(m,b+12,af)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
cu=0
Fn15919(m,l0,3010,l1,0,9572447,fu,cu,cu)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
cv= *_i32(a,uint32(b)+12)
if cv==0{goto b
}
fx= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[fx].(func(*base.Module,int32))(m,cv)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
goto b
aP:Fn15891(m,l0,8542454,8924180)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
q=ap
goto d
e:dw=0
hL=m.G0
a4=hL-16
m.G0=a4
dx= *_i32(a,uint32(l1)+68)
if dx==dw{aw=dw
goto n
}
hM= *_i32(a,uint32(l0)+20)
dy= *_i32(a,uint32(l0)+92)
if dy!=0{a7=dy
goto o
}
p=Fn15952(m,0)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
*_i32(a,uint32(l0)+92)=p
if p!=0{goto aU
}
*_i64(a,uint32(a4))=0
a6=0
Fn15910(m,l0,a6,3069,2,a6,a6,a6,9794570,a4)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
aw= -1
n:m.G0=a4+16
switch aw+1{case 0:q=aw
goto d
case 1:goto aV
default:goto b
}
N:av=cy
dn=0
O:aM= *_i32(a,uint32(av))
do= -1
if ai==0{a2=do
goto w
}
hu= *_i32(a,uint32(ai))
if hu!=1{a2=do
goto w
}
hv= *_i32(a,uint32(ai)+88)
switch hv-1{case 0,20,27,28,42,43:goto aW
default:a2=0
case 2:goto aX
case 3,4,5,6,7,8,9,10,11,12,13:goto aY
case 14:goto aZ
}
w:a3=a2
x:if a3==0{goto a0
}
dv= *_i32(a,uint32(av)+4)
if dv!=0{av=dv
goto O
}
if dn&1!=0{goto b
}
goto e
h:Fn15891(m,l0,8542454,an)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
q=ap
goto d
aQ:if ct&256==0{goto a1
}
cy= *_i32(a,uint32(l1)+68)
if cy==0{goto e
}
ai=l1
a2:fG= *_i32(a,uint32(ai)+88)
if fG==46{goto N
}
fH=int32(*_u8(a,uint32(ai)+49))
if fH&64!=0{goto N
}
cz= *_i32(a,uint32(ai)+64)
if cz!=0{ai=cz
goto a2
}
an=8920307
goto h
a1:fB=Fn15945(m,b+12,af)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
cw=0
Fn15919(m,l0,3011,l1,0,8921522,fB,cw,cw)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
cx= *_i32(a,uint32(b)+12)
if cx==0{goto b
}
fE= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[fE].(func(*base.Module,int32))(m,cx)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
goto b
y:bq= *_i32(a,uint32(o)+48)
if bq&384==0{goto a3
}
if bq&128==0{goto P
}
c3=o+92
a4:br= *_i32(a,uint32(c3))
if br==0{goto P
}
c4= *_i32(a,uint32(br)+4)
gK=int32(*_u8(a,uint32(c4)+49))
if gK&1!=0{c3=br
goto a4
}
gL=Fn15945(m,b+12,c4)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
c5=0
Fn15919(m,l0,3015,l1,0,9113991,gL,c5,c5)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
c6= *_i32(a,uint32(b)+12)
if c6==0{goto b
}
gO= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[gO].(func(*base.Module,int32))(m,c6)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
goto b
a5:gE= *_i32(a,uint32(o)+88)
if gE==45{an=bl
goto h
}
goto y
aR:bl=8919978
o= *_i32(a,uint32(l1)+28)
if o==0{an=bl
goto h
}
fI= *_i32(a,uint32(o))
switch fI-1{case 0:goto a5
default:an=bl
goto h
case 3:}
fJ=int32(*_u8(a,uint32(o)+50))
if fJ&64!=0{goto y
}
fK=Fn16020(m,o,l0)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
goto y
aT:aK= *_i32(a,uint32(l1)+64)
fX= *_i32(a,uint32(aK)+88)
if fX==46{goto a6
}
cH= *_i32(a,uint32(aK)+48)
if cH&128==0{goto a7
}
if cH&1024!=0{goto a8
}
cM= *_i32(a,uint32(bm))
if cM!=0{goto a9
}
ba:cX= *_i32(a,uint32(l1)+68)
if cX==0{goto e
}
ar=cX
cY=0
Q:gC= *_i32(a,uint32(ar))
if gC&-2==1006{goto bb
}
Fn16022(m,l0,3029,l1,ar)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
c0= *_i32(a,uint32(ar)+4)
if c0!=0{ar=c0
cY=1
goto Q
}
goto b
a6:cD= *_i32(a,uint32(bm))
if cD!=0{goto bc
}
bd:fZ= *_i32(a,uint32(l1)+96)
if fZ==0{goto e
}
aY=0
Fn15919(m,l0,3025,l1,aY,9024888,aY,aY,aY)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
goto b
be:f1=Fn15945(m,b+12,bo)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
cF=0
Fn15919(m,l0,3024,l1,0,9572715,f1,cF,cF)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
cG= *_i32(a,uint32(b)+12)
if cG==0{goto b
}
f4= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[f4].(func(*base.Module,int32))(m,cG)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
goto b
bc:bn=cD
bf:bo= *_i32(a,uint32(bn)+4)
if bo!=0{goto bg
}
bh:cE= *_i32(a,uint32(bn))
if cE!=0{bn=cE
goto bf
}
goto bd
bg:fY=int32(*_u8(a,uint32(bo)+49))
if fY&16!=0{goto be
}
goto bh
a7:f6=Fn15945(m,b+12,aK)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
cI=0
Fn15919(m,l0,3027,l1,0,8919811,f6,cI,cI)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
cJ= *_i32(a,uint32(b)+12)
if cJ==0{goto b
}
f9= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[f9].(func(*base.Module,int32))(m,cJ)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
goto b
a8:gb=Fn15945(m,b+12,aK)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
cK=0
Fn15919(m,l0,3026,l1,0,9572447,gb,cK,cK)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
cL= *_i32(a,uint32(b)+12)
if cL==0{goto b
}
ge= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[ge].(func(*base.Module,int32))(m,cL)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
goto b
a9:aZ=aK
bi:gg= *_i32(a,uint32(aZ))
if gg==4{goto bj
}
bk:cP=0
bl:aL=cP
a0=cM
bm:if aL!=0{goto bn
}
Fn15891(m,l0,8542454,8907969)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
cV=0
bo:cW= *_i32(a,uint32(a0))
if cW!=0{aL=cV
a0=cW
goto bm
}
goto ba
bj:cN= *_i32(a,uint32(aZ)+92)
if cN!=0{cP=cN
goto bl
}
cO= *_i32(a,uint32(aZ)+64)
if cO!=0{aZ=cO
goto bi
}
goto bk
R:gB= *_i32(a,uint32(aL))
cV=gB
goto bo
bn:cQ= *_i32(a,uint32(a0)+4)
cR= *_i32(a,uint32(aL)+4)
if cQ==cR{goto R
}
gh=Fn16021(m,l0,cQ,cR,0)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
if gh==0{goto R
}
bp=0
*_i32(a,uint32(b)+8)=bp
*_i32(a,uint32(b)+4)=bp
gj= *_i32(a,uint32(a0)+4)
gk=Fn15945(m,b+12,gj)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
gm= *_i32(a,uint32(aL)+4)
gn=Fn15945(m,b+8,gm)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
gq= *_i32(a,uint32(l1)+64)
gr=Fn15945(m,b+4,gq)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
Fn15919(m,l0,3028,l1,bp,8617634,gk,gn,gr)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
cS= *_i32(a,uint32(b)+12)
if cS!=0{goto bp
}
bq:cT= *_i32(a,uint32(b)+8)
if cT!=0{goto br
}
bs:cU= *_i32(a,uint32(b)+4)
if cU==0{goto b
}
gy= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[gy].(func(*base.Module,int32))(m,cU)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
goto b
bp:gu= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[gu].(func(*base.Module,int32))(m,cS)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
goto bq
br:gw= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[gw].(func(*base.Module,int32))(m,cT)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
goto bs
bb:cZ= *_i32(a,uint32(ar)+4)
if cZ!=0{ar=cZ
goto Q
}
if cY&1!=0{goto b
}
goto e
a3:gF=Fn15945(m,b+12,o)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
c1=0
Fn15919(m,l0,3015,l1,0,8745423,gF,c1,c1)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
c2= *_i32(a,uint32(b)+12)
if c2==0{goto b
}
gI= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[gI].(func(*base.Module,int32))(m,c2)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
goto b
P:as= *_i32(a,uint32(l1)+64)
gQ= *_i32(a,uint32(as))
if gQ!=1{goto S
}
gR= *_i32(a,uint32(as)+88)
if gR!=46{goto S
}
if bq&2048!=0{goto bt
}
c9= *_i32(a,uint32(l1)+68)
if c9==0{goto e
}
a1=c9
bu:gX= *_i32(a,uint32(a1))
if gX!=1008{goto bv
}
da= *_i32(a,uint32(a1)+4)
if da!=0{a1=da
goto bu
}
goto e
S:db= *_i32(a,uint32(as)+48)
if db&64==0{goto bw
}
if db&1024!=0{goto bx
}
bs=8920907
at= *_i32(a,uint32(as)+28)
if at==0{an=bs
goto h
}
g9= *_i32(a,uint32(at))
switch g9-1{case 0:goto by
default:an=bs
goto h
case 3:goto T
}
bt:gS=Fn15945(m,b+12,o)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
c7=0
Fn15919(m,l0,3016,l1,0,9561198,gS,c7,c7)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
c8= *_i32(a,uint32(b)+12)
if c8==0{goto b
}
gV= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[gV].(func(*base.Module,int32))(m,c8)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
goto b
bv:Fn16022(m,l0,3017,l1,a1)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
goto b
bw:gZ=Fn15945(m,b+12,as)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
dc=0
Fn15919(m,l0,3018,l1,0,8917761,gZ,dc,dc)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
dd= *_i32(a,uint32(b)+12)
if dd==0{goto b
}
g2= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[g2].(func(*base.Module,int32))(m,dd)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
goto b
bx:g4=Fn15945(m,b+12,as)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
de=0
Fn15919(m,l0,3019,l1,0,9572512,g4,de,de)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
df= *_i32(a,uint32(b)+12)
if df==0{goto b
}
g7= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[g7].(func(*base.Module,int32))(m,df)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
goto b
T:if o==at{goto U
}
hb=Fn16021(m,l0,o,at,0)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
if hb==0{goto U
}
bt=0
*_i32(a,uint32(b)+8)=bt
*_i32(a,uint32(b)+4)=bt
hd=Fn15945(m,b+12,o)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
hf=Fn15945(m,b+8,at)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
hh= *_i32(a,uint32(l1)+64)
hi=Fn15945(m,b+4,hh)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
Fn15919(m,l0,3020,l1,bt,9568605,hd,hf,hi)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
dg= *_i32(a,uint32(b)+12)
if dg!=0{goto bz
}
bA:dh= *_i32(a,uint32(b)+8)
if dh!=0{goto bB
}
bC:di= *_i32(a,uint32(b)+4)
if di==0{goto b
}
hp= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[hp].(func(*base.Module,int32))(m,di)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
goto b
by:ha= *_i32(a,uint32(at)+88)
if ha==45{an=bs
goto h
}
goto T
U:dj= *_i32(a,uint32(l1)+68)
if dj==0{goto e
}
au=dj
dk=0
V:hr= *_i32(a,uint32(au))
if uint32(hr-1006)<=5{goto bD
}
Fn16022(m,l0,3021,l1,au)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
dm= *_i32(a,uint32(au)+4)
if dm!=0{au=dm
dk=1
goto V
}
goto b
bz:hl= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[hl].(func(*base.Module,int32))(m,dg)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
goto bA
bB:hn= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[hn].(func(*base.Module,int32))(m,dh)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
goto bC
bD:dl= *_i32(a,uint32(au)+4)
if dl!=0{au=dl
goto V
}
if dk&1==0{goto e
}
goto b
aY:a2=base.B2i32(aM&-4==1000)|base.B2i32(uint32(aM-1006)<3)
goto w
aX:a3=base.B2i32(uint32(aM-1000)<9)
goto x
aW:a3=base.B2i32(uint32(aM-1006)<6)
goto x
aZ:a3=base.B2i32((aM-1006)&-3==0)
goto x
a0:hw=m.G0
h=hw-32
m.G0=h
dp=0
*_i32(a,uint32(h)+28)=dp
*_i32(a,uint32(h)+24)=dp
hx= *_i32(a,uint32(l1)+36)
hy=Fn15902(m,h+28,l1,hx)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
hA= *_i32(a,uint32(l1)+36)
hB= *_i32(a,uint32(h)+28)
hC= *_i32(a,uint32(av))
dq=hC-1000
if uint32(dq)<=11{goto bE
}
dr=8650182
bF:hE=Fn15902(m,h+24,ai,0)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
*_i64(a,uint32(h)+12)=0
*_i32(a,uint32(h)+8)=hE
*_i32(a,uint32(h)+4)=dr
*_i32(a,uint32(h))=hB
bu=0
Fn15910(m,l0,hA,3013,2,bu,bu,bu,9801782,h)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
ds= *_i32(a,uint32(h)+28)
if ds!=0{goto bG
}
bH:dt= *_i32(a,uint32(h)+24)
if dt!=0{goto bI
}
bJ:m.G0=h+32
du= *_i32(a,uint32(av)+4)
if du==0{goto b
}
av=du
dn=1
goto O
bE:hD= *_i32(a,uint32(dq<<2)+uint32(_consts[41]))
dr=hD
goto bF
bG:hH= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[hH].(func(*base.Module,int32))(m,ds)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
*_i32(a,uint32(h)+28)=0
goto bH
bI:hJ= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[hJ].(func(*base.Module,int32))(m,dt)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
goto bJ
o:hQ= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(a7)+20)=hQ
bz=dx
bK:hR=Fn15890(m,bz,l1,l0)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
if hR== -1{aw= -1
goto n
}
dD= *_i32(a,uint32(bz)+4)
if dD!=0{bz=dD
goto bK
}
dE=0
hT= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(hT)+20)=dE
hU= *_i32(a,uint32(l0)+20)
if hM==hU{aw=dE
goto n
}
hV= *_i32(a,uint32(l0)+16)
aw=hV
goto n
bL: *_i64(a,uint32(p)+8)=0
*_i32(a,uint32(p)+4)=bv
hP= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(p)+16)=hP
a7=p
goto o
aU:bv= *_i32(a,uint32(l0)+4)
bw= *_i32(a,uint32(p)+88)
if bw==0{goto bL
}
dz= *_i32(a,uint32(l0)+12)
dA= *_i32(a,uint32(l0)+8)
aN=bw
bM: *_i32(a,uint32(aN)+12)=dz
*_i32(a,uint32(aN)+8)=dA
*_i32(a,uint32(aN)+4)=bv
aO= *_i32(a,uint32(aN)+92)
if aO==0{goto bN
}
*_i32(a,uint32(aO)+12)=dz
*_i32(a,uint32(aO)+8)=dA
*_i32(a,uint32(aO)+4)=bv
dB= *_i32(a,uint32(aO)+88)
if dB!=0{aN=dB
goto bM
}
bN: *_i64(a,uint32(p)+8)=0
bx= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(p)+16)=bx
by= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(p)+4)=by
a5=bw
bO: *_i32(a,uint32(a5)+4)=by
*_i32(a,uint32(a5)+24)=bx
aP= *_i32(a,uint32(a5)+92)
if aP==0{a7=p
goto o
}
*_i64(a,uint32(aP)+8)=0
*_i32(a,uint32(aP)+16)=bx
*_i32(a,uint32(aP)+4)=by
dC= *_i32(a,uint32(aP)+88)
if dC!=0{a5=dC
goto bO
}
a7=p
goto o
aV:hW= *_i32(a,uint32(l1)+96)
if hW==0{goto bP
}
bQ:i=0
bA= *_i32(a,uint32(l1)+64)
bB= *_i32(a,uint32(l1)+96)
if bB!=0{goto bR
}
h0= *_i32(a,uint32(bA)+96)
if h0==0{bY=i
goto W
}
dH=i
ag=i
d=i
e=i
A=i
f=i
g=i
ah=c
aj=c
ak=c
bS:dI= *_i32(a,uint32(bA)+96)
if dI!=0{goto bT
}
j=c
k=c
l=c
n=c
ax=c
ay=c
az=c
aA=c
aB=c
bU:if A==0{goto X
}
if ag|ah==0{goto X
}
h2= *_i32(a,uint32(A)+20)
bF=0
Fn15919(m,l0,1717,A,h2,8718692,bF,bF,bF)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
X:if d==0{goto Y
}
if f==0{goto Y
}
h4= *_i32(a,uint32(d)+20)
h5= *_i32(a,uint32(d))
dK=h5-1000
if uint32(dK)<=11{goto bV
}
dL=8650182
bW:h7= *_i32(a,uint32(f))
dM=h7-1000
if uint32(dM)<=11{goto bX
}
dN=8650182
bY:Fn15919(m,l0,1717,d,h4,8718610,dL,dN,0)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
Y:if e==0{goto Z
}
if g==0{goto Z
}
ia= *_i32(a,uint32(e)+20)
ib= *_i32(a,uint32(e))
dO=ib-1000
if uint32(dO)<=11{goto bZ
}
dP=8650182
b0:id= *_i32(a,uint32(g))
dQ=id-1000
if uint32(dQ)<=11{goto b1
}
dR=8650182
b2:Fn15919(m,l0,1717,e,ia,8718610,dP,dR,0)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
Z:if A==0{goto p
}
if ax==0{goto p
}
ih= *_i32(a,uint32(A)+32)
ii= *_i32(a,uint32(ax)+32)
ij=Fn16072(m,ih,ii)
a=m.M
ik=m.ExcPending
if ik!=0{goto a
}
switch ij+2{case 0:goto c
default:case 2:goto p
}
dS=0
Fn16030(m,l0,A,ax,dS,dS,1)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
im= *_i32(a,uint32(ax)+24)
if im==0{goto p
}
in= *_i32(a,uint32(A)+20)
bG=0
Fn15919(m,l0,1717,A,in,8671132,bG,bG,bG)
a=m.M
io=m.ExcPending
if io!=0{goto a
}
p:if ag==0{goto q
}
if aB==0{goto q
}
ip= *_i32(a,uint32(ag)+32)
iq= *_i32(a,uint32(aB)+32)
ir=Fn16072(m,ip,iq)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
switch ir+2{case 0:goto c
case 1:goto b3
case 2:goto q
default:}
b4:iu= *_i32(a,uint32(aB)+24)
if iu==0{goto q
}
iv= *_i32(a,uint32(ag)+20)
bI=0
Fn15919(m,l0,1717,ag,iv,8671132,bI,bI,bI)
a=m.M
iw=m.ExcPending
if iw!=0{goto a
}
q:if ah==0{goto r
}
if aA==0{goto r
}
ix= *_i32(a,uint32(ah)+32)
iy= *_i32(a,uint32(aA)+32)
iz=Fn16072(m,ix,iy)
a=m.M
iA=m.ExcPending
if iA!=0{goto a
}
switch iz+2{case 0:goto c
default:case 2:goto r
case 3:goto b5
}
b6:iC= *_i32(a,uint32(aA)+24)
if iC==0{goto r
}
iD= *_i32(a,uint32(ah)+20)
bJ=0
Fn15919(m,l0,1717,ah,iD,8671132,bJ,bJ,bJ)
a=m.M
iE=m.ExcPending
if iE!=0{goto a
}
r:if A!=0{goto b7
}
aC=ax
b8:if aC==0{goto z
}
if ag!=0{goto b9
}
a8=aB
ca:if a8==0{goto aa
}
iF= *_i32(a,uint32(aC)+32)
iG= *_i32(a,uint32(a8)+32)
iH=Fn16072(m,iF,iG)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
switch iH+2{case 0:goto c
case 1:goto cb
default:}
aa:if ah!=0{goto cc
}
a9=aA
cd:if a9==0{goto z
}
iK= *_i32(a,uint32(aC)+32)
iL= *_i32(a,uint32(a9)+32)
iM=Fn16072(m,iK,iL)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
switch iM+2{case 0:goto c
default:case 3:goto ce
}
z:if d==0{goto A
}
if e==0{goto ab
}
iP= *_i32(a,uint32(d)+32)
iQ= *_i32(a,uint32(e)+32)
iR=Fn16072(m,iP,iQ)
a=m.M
iS=m.ExcPending
if iS!=0{goto a
}
switch iR+2{case 0:goto c
case 1:goto cf
default:}
ab:if k==0{goto B
}
iU= *_i32(a,uint32(d)+32)
iV= *_i32(a,uint32(k)+32)
iW=Fn16072(m,iU,iV)
a=m.M
iX=m.ExcPending
if iX!=0{goto a
}
switch iW+2{case 0:goto c
default:case 2:goto B
case 3:goto cg
}
ch:iZ= *_i32(a,uint32(k)+24)
if iZ==0{goto B
}
i0= *_i32(a,uint32(d)+20)
bK=0
Fn15919(m,l0,1717,d,i0,8671132,bK,bK,bK)
a=m.M
i1=m.ExcPending
if i1!=0{goto a
}
B:if n==0{goto ac
}
i2= *_i32(a,uint32(d)+32)
i3= *_i32(a,uint32(n)+32)
i4=Fn16072(m,i2,i3)
a=m.M
i5=m.ExcPending
if i5!=0{goto a
}
switch i4+2{case 0:goto c
case 1:goto ac
default:}
Fn16030(m,l0,d,n,-1,0,1)
a=m.M
i6=m.ExcPending
if i6!=0{goto a
}
ac:if j==0{goto ad
}
i7= *_i32(a,uint32(d)+32)
i8= *_i32(a,uint32(j)+32)
i9=Fn16072(m,i7,i8)
a=m.M
ja=m.ExcPending
if ja!=0{goto a
}
switch i9+2{case 0:goto c
case 1:goto ci
default:}
ad:if l==0{goto A
}
jc= *_i32(a,uint32(d)+32)
jd= *_i32(a,uint32(l)+32)
je=Fn16072(m,jc,jd)
a=m.M
jf=m.ExcPending
if jf!=0{goto a
}
switch je+2{case 0:goto c
default:case 3:goto A
}
dX=1
Fn16030(m,l0,d,l,dX,0,dX)
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
A:if f==0{goto C
}
if g==0{goto ae
}
jh= *_i32(a,uint32(f)+32)
ji= *_i32(a,uint32(g)+32)
jj=Fn16072(m,jh,ji)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
switch jj+2{case 0:goto c
case 1:goto cj
default:}
ae:if n==0{goto D
}
jm= *_i32(a,uint32(f)+32)
jn= *_i32(a,uint32(n)+32)
jo=Fn16072(m,jm,jn)
a=m.M
jp=m.ExcPending
if jp!=0{goto a
}
switch jo+2{case 0:goto c
default:case 2:goto D
case 3:goto ck
}
cl:jr= *_i32(a,uint32(n)+24)
if jr==0{goto D
}
js= *_i32(a,uint32(f)+20)
bM=0
Fn15919(m,l0,1717,f,js,8671132,bM,bM,bM)
a=m.M
jt=m.ExcPending
if jt!=0{goto a
}
D:if k==0{goto af
}
ju= *_i32(a,uint32(f)+32)
jv= *_i32(a,uint32(k)+32)
jw=Fn16072(m,ju,jv)
a=m.M
jx=m.ExcPending
if jx!=0{goto a
}
switch jw+2{case 0:goto c
default:case 3:goto cm
}
af:if j==0{goto ag
}
jz= *_i32(a,uint32(f)+32)
jA= *_i32(a,uint32(j)+32)
jB=Fn16072(m,jz,jA)
a=m.M
jC=m.ExcPending
if jC!=0{goto a
}
switch jB+2{case 0:goto c
default:case 3:goto ag
}
d1=1
Fn16030(m,l0,f,j,d1,0,d1)
a=m.M
jD=m.ExcPending
if jD!=0{goto a
}
ag:if l==0{goto C
}
jE= *_i32(a,uint32(f)+32)
jF= *_i32(a,uint32(l)+32)
jG=Fn16072(m,jE,jF)
a=m.M
jH=m.ExcPending
if jH!=0{goto a
}
switch jG+2{case 0:goto c
default:case 3:goto C
}
d2=1
Fn16030(m,l0,f,l,d2,0,d2)
a=m.M
jI=m.ExcPending
if jI!=0{goto a
}
C:if g==0{goto E
}
if d==0{goto ah
}
jJ= *_i32(a,uint32(g)+32)
jK= *_i32(a,uint32(d)+32)
jL=Fn16072(m,jJ,jK)
a=m.M
jM=m.ExcPending
if jM!=0{goto a
}
switch jL+2{case 0:goto c
case 1:goto ah
default:}
d3=0
Fn16030(m,l0,g,d,-1,d3,d3)
a=m.M
jN=m.ExcPending
if jN!=0{goto a
}
ah:if l==0{goto F
}
jO= *_i32(a,uint32(g)+32)
jP= *_i32(a,uint32(l)+32)
jQ=Fn16072(m,jO,jP)
a=m.M
jR=m.ExcPending
if jR!=0{goto a
}
switch jQ+2{case 0:goto c
case 1:goto cn
case 2:goto F
default:}
co:jT= *_i32(a,uint32(l)+24)
if jT==0{goto F
}
jU= *_i32(a,uint32(g)+20)
bO=0
Fn15919(m,l0,1717,g,jU,8671132,bO,bO,bO)
a=m.M
jV=m.ExcPending
if jV!=0{goto a
}
F:if k==0{goto ai
}
jW= *_i32(a,uint32(g)+32)
jX= *_i32(a,uint32(k)+32)
jY=Fn16072(m,jW,jX)
a=m.M
jZ=m.ExcPending
if jZ!=0{goto a
}
switch jY+2{case 0:goto c
default:case 3:goto cp
}
ai:if j==0{goto aj
}
j1= *_i32(a,uint32(g)+32)
j2= *_i32(a,uint32(j)+32)
j3=Fn16072(m,j1,j2)
a=m.M
j4=m.ExcPending
if j4!=0{goto a
}
switch j3+2{case 0:goto c
case 1:goto cq
default:}
aj:if n==0{goto E
}
j6= *_i32(a,uint32(g)+32)
j7= *_i32(a,uint32(n)+32)
j8=Fn16072(m,j6,j7)
a=m.M
j9=m.ExcPending
if j9!=0{goto a
}
switch j8+2{case 0:goto c
case 1:goto E
default:}
Fn16030(m,l0,g,n,-1,0,1)
a=m.M
ka=m.ExcPending
if ka!=0{goto a
}
E:if e==0{goto G
}
if f==0{goto ak
}
kb= *_i32(a,uint32(e)+32)
kc= *_i32(a,uint32(f)+32)
kd=Fn16072(m,kb,kc)
a=m.M
ke=m.ExcPending
if ke!=0{goto a
}
switch kd+2{case 0:goto c
case 1:goto ak
default:}
d5=0
Fn16030(m,l0,e,f,-1,d5,d5)
a=m.M
kf=m.ExcPending
if kf!=0{goto a
}
ak:if j==0{goto H
}
kg= *_i32(a,uint32(e)+32)
kh= *_i32(a,uint32(j)+32)
ki=Fn16072(m,kg,kh)
a=m.M
kj=m.ExcPending
if kj!=0{goto a
}
switch ki+2{case 0:goto c
case 1:goto cr
case 2:goto H
default:}
cs:kl= *_i32(a,uint32(j)+24)
if kl==0{goto H
}
km= *_i32(a,uint32(e)+20)
bR=0
Fn15919(m,l0,1717,e,km,8671132,bR,bR,bR)
a=m.M
kn=m.ExcPending
if kn!=0{goto a
}
H:if k==0{goto al
}
ko= *_i32(a,uint32(e)+32)
kp= *_i32(a,uint32(k)+32)
kq=Fn16072(m,ko,kp)
a=m.M
kr=m.ExcPending
if kr!=0{goto a
}
switch kq+2{case 0:goto c
default:case 3:goto ct
}
al:if l==0{goto am
}
kt= *_i32(a,uint32(e)+32)
ku= *_i32(a,uint32(l)+32)
kv=Fn16072(m,kt,ku)
a=m.M
kw=m.ExcPending
if kw!=0{goto a
}
switch kv+2{case 0:goto c
default:case 3:goto am
}
d7=1
Fn16030(m,l0,e,l,d7,0,d7)
a=m.M
kx=m.ExcPending
if kx!=0{goto a
}
am:if n==0{goto G
}
ky= *_i32(a,uint32(e)+32)
kz= *_i32(a,uint32(n)+32)
kA=Fn16072(m,ky,kz)
a=m.M
kB=m.ExcPending
if kB!=0{goto a
}
switch kA+2{case 0:goto c
case 1:goto G
default:}
Fn16030(m,l0,e,n,-1,0,1)
a=m.M
kC=m.ExcPending
if kC!=0{goto a
}
G:if ak==0{goto s
}
if ay==0{goto s
}
kD= *_i32(a,uint32(ak)+32)
kE= *_i32(a,uint32(ay)+32)
kF=Fn16072(m,kD,kE)
a=m.M
kG=m.ExcPending
if kG!=0{goto a
}
switch kF+2{case 0:goto c
default:case 2:goto s
case 3:goto cu
}
cv:kI= *_i32(a,uint32(ay)+24)
if kI==0{goto s
}
kJ= *_i32(a,uint32(ak)+20)
bS=0
Fn15919(m,l0,1717,ak,kJ,8671132,bS,bS,bS)
a=m.M
kK=m.ExcPending
if kK!=0{goto a
}
s:if aj==0{goto t
}
if az==0{goto t
}
kL= *_i32(a,uint32(aj)+32)
kM= *_i32(a,uint32(az)+32)
kN=Fn16072(m,kL,kM)
a=m.M
kO=m.ExcPending
if kO!=0{goto a
}
switch kN+2{case 0:goto c
default:case 2:goto t
case 3:goto cw
}
cx:kQ= *_i32(a,uint32(az)+24)
if kQ==0{goto t
}
kR= *_i32(a,uint32(aj)+20)
bT=0
Fn15919(m,l0,1717,aj,kR,8671132,bT,bT,bT)
a=m.M
kS=m.ExcPending
if kS!=0{goto a
}
t:if ak!=0{goto cy
}
ba=ay
cz:if ba==0{goto I
}
if aj!=0{goto cA
}
bb=az
cB:if bb==0{goto I
}
kT= *_i32(a,uint32(bb)+32)
kU= *_i32(a,uint32(ba)+32)
kV=Fn16072(m,kT,kU)
a=m.M
kW=m.ExcPending
if kW!=0{goto a
}
switch kV+2{case 0:goto c
default:case 3:goto cC
}
I:ea=0
eb= *_i32(a,uint32(bA)+96)
if eb==ea{eg=ea
goto cD
}
ec=l1+96
al=dH
bc=eb
cE:bd= *_i32(a,uint32(bc)+4)
bU= *_i32(a,uint32(bd))
if bU&-2==1006{aE=al
goto k
}
ed=ec
cF:bV= *_i32(a,uint32(ed))
if bV==0{goto cG
}
ao= *_i32(a,uint32(bV)+4)
kY= *_i32(a,uint32(ao))
if kY!=bU{ed=bV
goto cF
}
if bU!=1008{aE=al
goto k
}
kZ= *_i32(a,uint32(ao)+28)
k0= *_i32(a,uint32(bd)+28)
if kZ<k0{goto cH
}
cI:k3= *_i32(a,uint32(bd)+24)
if k3==0{aE=al
goto k
}
k4= *_i32(a,uint32(ao)+28)
k5= *_i32(a,uint32(bd)+28)
if k4==k5{aE=al
goto k
}
k6= *_i32(a,uint32(ao)+20)
bX=0
Fn15919(m,l0,1717,ao,k6,8671132,bX,bX,bX)
a=m.M
k7=m.ExcPending
if k7!=0{goto a
}
aE=al
k:ef= *_i32(a,uint32(bc))
if ef!=0{al=aE
bc=ef
goto cE
}
bY=0
W:eg=bY
cD:if eg== -1{q= -1
goto d
}
cJ:bZ=0
b0= *_i32(a,uint32(l1)+48)
if b0&64!=0{aQ=67108864
goto u
}
if b0&128!=0{aR=bZ
goto v
}
eh= *_i32(a,uint32(l1)+96)
if eh!=0{goto cK
}
cL:el=l1
cM:be= *_i32(a,uint32(el)+64)
if be==0{aR=bZ
goto v
}
b2= *_i32(a,uint32(be)+88)
if b2==45{aR=bZ
goto v
}
lg= *_i32(a,uint32(be))
if lg!=1{el=be
goto cM
}
switch b2-1{case 0:goto cN
case 1:aQ=33554432
goto u
default:}
if b2!=46{goto cO
}
cN:aQ=16777216
u: *_i32(a,uint32(l1)+48)=aQ|b0
aR=0
v:if aR== -1{q= -1
goto d
}
lh= *_i32(a,uint32(l1)+64)
bf= *_i32(a,uint32(lh)+48)
em=27
en=int32(uint32(bf)>>(uint(em)%32))
eo=1
ep=en&int32(uint32(bf)>>28)&eo
eq=en&int32(uint32(bf)>>21)&eo
er=int32(uint32(bf&134217728)>>(uint(em)%32))
es= *_i32(a,uint32(l1)+68)
if es!=0{goto cP
}
b8=er
ey=eq
ez=ep
cQ:if ez!=0{goto cR
}
cS:if ey==0{goto cT
}
ll= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l1)+48)=ll|2097152
if b8==0{goto i
}
lm= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l1)+48)=lm|134217728
i:goto b
bP:hX= *_i32(a,uint32(l1)+64)
hY= *_i32(a,uint32(hX)+96)
if hY==0{goto cJ
}
goto bQ
bR:bC=bB
cU:dF= *_i32(a,uint32(bC))
if dF!=0{bC=dF
goto cU
}
bD=bB
K=i
L=i
N=i
O=i
P=i
Q=i
R=c
S=c
T=c
cV:U= *_i32(a,uint32(bD)+4)
hZ= *_i32(a,uint32(U))
switch hZ-1000{case 0:goto cW
case 1:goto cX
case 2:goto cY
case 3:goto cZ
case 4:goto c0
case 5:goto c1
default:r=K
s=L
t=N
u=O
v=P
w=Q
x=R
y=S
z=T
case 9:goto c2
case 10:goto c3
case 11:goto c4
}
f:dG= *_i32(a,uint32(bD))
if dG!=0{bD=dG
K=r
L=s
N=t
O=u
P=v
Q=w
R=x
S=y
T=z
goto cV
}
dH=bC
ag=r
d=s
e=t
A=u
f=v
g=w
ah=x
aj=y
ak=z
goto bS
c1:r=K
s=L
t=N
u=O
v=P
w=Q
x=R
y=U
z=T
goto f
c0:r=K
s=L
t=N
u=O
v=P
w=Q
x=R
y=S
z=U
goto f
cZ:r=K
s=L
t=N
u=O
v=U
w=Q
x=R
y=S
z=T
goto f
cY:r=K
s=U
t=N
u=O
v=P
w=Q
x=R
y=S
z=T
goto f
c3:r=K
s=L
t=N
u=O
v=P
w=Q
x=U
y=S
z=T
goto f
cX:r=K
s=L
t=N
u=O
v=P
w=U
x=R
y=S
z=T
goto f
cW:r=K
s=L
t=U
u=O
v=P
w=Q
x=R
y=S
z=T
goto f
c4:r=U
s=L
t=N
u=O
v=P
w=Q
x=R
y=S
z=T
goto f
c2:r=K
s=L
t=N
u=U
v=P
w=Q
x=R
y=S
z=T
goto f
bT:bE=dI
V=c
W=c
X=c
Y=c
Z=c
aa=c
ab=c
ac=c
ad=c
c5:ae= *_i32(a,uint32(bE)+4)
h1= *_i32(a,uint32(ae))
switch h1-1000{case 0:goto c6
case 1:goto c7
case 2:goto c8
case 3:goto c9
case 4:goto da
case 5:goto db
default:B=V
C=W
D=X
E=Y
F=Z
G=aa
H=ab
I=ac
J=ad
case 9:goto dc
case 10:goto dd
case 11:goto de
}
g:dJ= *_i32(a,uint32(bE))
if dJ!=0{bE=dJ
V=B
W=C
X=D
Y=E
Z=F
aa=G
ab=H
ac=I
ad=J
goto c5
}
j=B
k=C
l=D
n=E
ax=F
ay=G
az=H
aA=I
aB=J
goto bU
db:B=V
C=W
D=X
E=Y
F=Z
G=aa
H=ae
I=ac
J=ad
goto g
da:B=V
C=W
D=X
E=Y
F=Z
G=ae
H=ab
I=ac
J=ad
goto g
c9:B=V
C=W
D=X
E=ae
F=Z
G=aa
H=ab
I=ac
J=ad
goto g
c8:B=V
C=ae
D=X
E=Y
F=Z
G=aa
H=ab
I=ac
J=ad
goto g
dd:B=V
C=W
D=X
E=Y
F=Z
G=aa
H=ab
I=ae
J=ad
goto g
c7:B=V
C=W
D=ae
E=Y
F=Z
G=aa
H=ab
I=ac
J=ad
goto g
c6:B=ae
C=W
D=X
E=Y
F=Z
G=aa
H=ab
I=ac
J=ad
goto g
de:B=V
C=W
D=X
E=Y
F=Z
G=aa
H=ab
I=ac
J=ae
goto g
dc:B=V
C=W
D=X
E=Y
F=ae
G=aa
H=ab
I=ac
J=ad
goto g
bV:h6= *_i32(a,uint32(dK<<2)+uint32(_consts[41]))
dL=h6
goto bW
bX:h8= *_i32(a,uint32(dM<<2)+uint32(_consts[41]))
dN=h8
goto bY
bZ:ic= *_i32(a,uint32(dO<<2)+uint32(_consts[41]))
dP=ic
goto b0
b1:ie= *_i32(a,uint32(dQ<<2)+uint32(_consts[41]))
dR=ie
goto b2
an:bY= -1
goto W
c:Fn15891(m,l0,8542310,9049749)
a=m.M
lc=m.ExcPending
if lc!=0{goto a
}
goto an
b3:bH=1
Fn16030(m,l0,ag,aB,bH,bH,bH)
a=m.M
it=m.ExcPending
if it!=0{goto a
}
goto b4
b5:dT=1
Fn16030(m,l0,ah,aA,-1,dT,dT)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
goto b6
b7:aC=A
goto b8
b9:a8=ag
goto ca
cb:dU=1
Fn16030(m,l0,aC,a8,dU,dU,0)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
goto aa
cc:a9=ah
goto cd
ce:Fn16030(m,l0,aC,a9,-1,1,0)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
goto z
cf:dV=1
Fn16030(m,l0,d,e,dV,dV,0)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
goto ab
cg:dW=1
Fn16030(m,l0,d,k,-1,dW,dW)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
goto ch
ci:bL=1
Fn16030(m,l0,d,j,bL,bL,bL)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
goto ad
cj:dY=1
Fn16030(m,l0,f,g,dY,dY,0)
a=m.M
jl=m.ExcPending
if jl!=0{goto a
}
goto ae
ck:dZ=1
Fn16030(m,l0,f,n,-1,dZ,dZ)
a=m.M
jq=m.ExcPending
if jq!=0{goto a
}
goto cl
cm:d0=1
Fn16030(m,l0,f,k,-1,d0,d0)
a=m.M
jy=m.ExcPending
if jy!=0{goto a
}
goto af
cn:bN=1
Fn16030(m,l0,g,l,bN,bN,bN)
a=m.M
jS=m.ExcPending
if jS!=0{goto a
}
goto co
cp:d4=1
Fn16030(m,l0,g,k,-1,d4,d4)
a=m.M
j0=m.ExcPending
if j0!=0{goto a
}
goto ai
cq:bP=1
Fn16030(m,l0,g,j,bP,bP,bP)
a=m.M
j5=m.ExcPending
if j5!=0{goto a
}
goto aj
cr:bQ=1
Fn16030(m,l0,e,j,bQ,bQ,bQ)
a=m.M
kk=m.ExcPending
if kk!=0{goto a
}
goto cs
ct:d6=1
Fn16030(m,l0,e,k,-1,d6,d6)
a=m.M
ks=m.ExcPending
if ks!=0{goto a
}
goto al
cu:d8=1
Fn16030(m,l0,ak,ay,-1,d8,d8)
a=m.M
kH=m.ExcPending
if kH!=0{goto a
}
goto cv
cw:d9=1
Fn16030(m,l0,aj,az,-1,d9,d9)
a=m.M
kP=m.ExcPending
if kP!=0{goto a
}
goto cx
cy:ba=ak
goto cz
cA:bb=aj
goto cB
cC:Fn16030(m,l0,bb,ba,-1,1,0)
a=m.M
kX=m.ExcPending
if kX!=0{goto a
}
goto I
cG:k8= *(*int32)(unsafe.Add(a,_consts[40]))
aD=m.T0[k8].(func(*base.Module,int32)int32)(m,8)
a=m.M
k9=m.ExcPending
if k9!=0{goto a
}
if aD==0{goto df
}
ee=0
*_i32(a,uint32(aD))=ee
lb= *_i32(a,uint32(bc)+4)
*_i32(a,uint32(aD)+4)=lb
if al==ee{goto dg
}
*_i32(a,uint32(al))=aD
dh:aE=aD
goto k
cH:k1= *_i32(a,uint32(ao)+20)
bW=0
Fn15919(m,l0,1717,ao,k1,8920789,bW,bW,bW)
a=m.M
k2=m.ExcPending
if k2!=0{goto a
}
goto cI
df:Fn15993(m,l0)
a=m.M
la=m.ExcPending
if la!=0{goto a
}
goto an
dg: *_i32(a,uint32(ec))=aD
goto dh
cK:b1=eh
di:ei= *_i32(a,uint32(b1)+4)
ld= *_i32(a,uint32(ei))
if ld==1008{goto dj
}
ek= *_i32(a,uint32(b1))
if ek!=0{b1=ek
goto di
}
goto cL
dj:le= *_i32(a,uint32(ei)+28)
ej=le-1
if 3<=uint32(ej){aR= -1
goto v
}
lf= *_i32(a,uint32(ej<<2)+uint32(_consts[42]))
aQ=lf
goto u
cO:aQ=67108864
goto u
cP:b3=es
et=er
bg=eq
b4=ep
dk:li= *_i32(a,uint32(b3))
switch li-1006{case 0:eu=bg
goto ao
case 1:goto dl
case 2:b5=et
b6=bg
b7=b4
goto dm
default:ev=bg
ew=b4
}
dn:b5=1
b6=ev
b7=ew
dm:ex= *_i32(a,uint32(b3)+4)
if ex!=0{b3=ex
et=b5
bg=b6
b4=b7
goto dk
}
b8=b5
ey=b6
ez=b7
goto cQ
ao:ev=eu
ew=1
goto dn
dl:eu=1
goto ao
cR:lj= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l1)+48)=lj|268435456
goto cS
ap:if eD==1{goto i
}
*_i32(a,uint32(l1)+48)=b9|136314880
goto i
do:eB=l1
dp:ca= *_i32(a,uint32(eB)+64)
eC= *_i32(a,uint32(ca)+88)
if eC==46{goto i
}
ln=int32(*_u8(a,uint32(ca)+49))
if ln&64==0{eB=ca
goto dp
}
eD=eC
goto ap
cT:if b8==0{goto i
}
b9= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l1)+48)=b9|134217728
if b9&256==0{goto i
}
eA= *_i32(a,uint32(l1)+88)
if eA==46{goto i
}
lk=int32(*_u8(a,uint32(l1)+49))
if lk&64!=0{eD=eA
goto ap
}
goto do
aB:q=0
goto d
}
func Fn15950(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,eS,eT,eU,y,eV,b5,f,eW,b6,eX,eY,eZ,e0,aW,e1 int32
var e2,b7,P,e3,e4,e5,e6,e7,e8,e9,fa,h,b8,b9,fb,am int32
var ca,cb,fc,fd,fe,ff,cc,fg,fh,fi,fj,fk,an,cd,aX,fl int32
var fm,fn,fo,fp,ce,fq,fr,fs,ft,ao,Q,fu,cf,fv,fw,fx int32
var fy,ap,aY,fz,cg,R,fA,fB,fC,fD,aZ,ch,ci,S,cj,fE int32
var fF,ck,fG,fH,fI,fJ,cl,fK,cm,fL,fM,fN,aq,p,ar,cn int32
var fO,fP,fQ,fR,co,fS,fT,fU,cp,fV,fW,fX,fY,cq,fZ,f0 int32
var f1,f2,as,f3,at,f4,cr,T,f5,cs,f6,f7,q,f8,f9,ga int32
var ct,gb,gc,gd,ge,gf,gg,gh,gi,gj,gk,gl,cu,gm,a0,gn int32
var gp,gq,gr,a1,gs,gt,gu,gv,a2,gw,gx,o,au,gy,cv,cw int32
var gz,gA,cx,cy,cz,cA,gB,gC,gD,cB,gE,a3,gF,gG,gH,cC int32
var av,gI,gJ,gK,cD,gL,z,H,a4,cE,cF,gM,a5,gN,cG,cH int32
var A,gO,a6,U,gP,a7,cI,gQ,cJ,cK,B,gR,a8,V,gS,gT int32
var cL,aw,gU,gV,gW,cM,gX,gY,cN,gZ,g0,ax,g1,g2,g3,g4 int32
var I,g5,g6,g7,g8,g9,r,n,cO,ha,hb,hc,hd,he,hf,hg int32
var hh,cP,hi,cQ,W,hj,hk,cR,a9,ba,cS,hl,hm,hn,X,ho int32
var ay,hp,j,Y,cT,hq,cU,cV,cW,cX,bb,hr,hs,bc,ht,hu int32
var bd,cY,az,hv,cZ,hw,hx,be,hy,J,bf,hz,bg,c0,hA,c1 int32
var hB,bh,c2,c3,hC,hD,hE,c4,hF,c5,hG,bi,c6,hH,c7,hI int32
var hJ,hK,c8,hL,Z,hM,k,aa,c9,hN,da,bj,hO,hP,bk,hQ int32
var hR,bl,db,aA,hS,aB,hT,ab,dc,hU,ac,aC,hV,dd,hW,hX int32
var hY,hZ,h0,s,b,de,h1,c,df,C,bm,dg,dh,h2,h3,bn int32
var di,bo,h4,h5,dj,dk,bp,dl,h6,h7,dm,h8,h9,aD,ia,bq int32
var ib,dn,ic,ad,id,br,ie,ig,ih,ii,do,dp,dq,ij,ik,il int32
var dr,D,l,ds,im,in,io,ip,dt,du,dv,bs,bt,dw,dx,iq int32
var dy,aE,aF,dz,dA,ae,af,bu,dB,ir,is,it,bv,iu,iv,bw int32
var dC,iw,ix,iy,bx,by,iz,dD,iA,bz,iB,bA,dE,iC,iD,bB int32
var iE,iF,iG,dF,dG,bC,iH,bD,dH,iI,iJ,iK,bE,iL,iM,dI int32
var bF,dJ,iN,iO,bG,iP,dK,iQ,i,bH,iR,iS,iT,dL,ag,iU int32
var d,t,dM,ah,u,aG,ai,aH,bI,v,dN,dO,dP,K,aI,iV int32
var bJ,iW,dQ,bK,iX,dR,iY,iZ,i0,dS,i1,i2,bL,i3,dT,i4 int32
var i5,i6,E,dU,dV,bM,i7,dW,dX,i8,bN,bO,dY,dZ,L,i9 int32
var d0,bP,ja,jb,d1,d2,jc,jd,d3,d4,je,jf,d5,d6,jg,d7 int32
var bQ,d8,d9,ea,aJ,eb,bR,ec,ed,jh,ji,bS,jj,ee,jk,jl int32
var ef,w,jm,jn,eg,eh,bT,jo,ei,ej,jp,bU,bV,ek,N,jq int32
var el,bW,jr,js,em,en,jt,ju,eo,ep,jv,jw,eq,er,jx,es int32
var F,aK,et,e,eu,jy,jz,jA,ev,jB,bX,jC,jD,ew,ex,ey int32
var jE,jF,aj,ez,aL,jG,jH,jI,aM,jJ,jK,jL,aN,jM,jN,jO int32
var jP,jQ,jR,jS,jT,O,jU,jV,jW,jX,eA,jY,eB,eC,jZ,j0 int32
var j1,j2,j3,j4,eD,j5,eE,j6,j7,eF,j8,j9,aO,bY,ka,eG int32
var kb,kc,ak,aP,kd,ke,aQ,bZ,kf,eH,kg,kh,al,aR,ki,kj int32
var aS,kk,aT,kl,km,g,kn,ko,kp,eI,kq,kr,b0,eJ,eK,b1 int32
var ks,eL,kt,ku,b2,eM,eN,b3,kv,b4,kw,kx,eO,ky,kz,aU int32
var eP,kA,kB,kC,eQ,kD,kE,aV,eR,kF,kG,kH,kI,kJ,G int32
_,_=e8,gd
x=0
eS=m.G0
eT=m.G4
if eS-eT<65536{goto aA
}
eU=m.G0
y=eU-16
m.G0=y
eV= *_i32(a,uint32(l1))
if eV==1{G=x
goto h
}
b5= *_i32(a,uint32(l1)+48)
if b5&4194304!=0{G=x
goto h
}
f= *_i32(a,uint32(l1)+64)
eW= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+48)=b5|4194304
b6=0
if f==b6{goto aB
}
e6= *_i32(a,uint32(f))
if e6==1{goto B
}
e7=int32(*_u8(a,uint32(f)+50))
if e7&64!=0{goto B
}
e8=Fn16020(m,f,l0)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
B:fa=int32(*_u8(a,uint32(f)+50))
if fa&128!=0{G=x
goto h
}
h= *_i32(a,uint32(l1)+64)
b8= *_i32(a,uint32(h))
b9= *_i32(a,uint32(l1)+52)
switch b9-4{case 0,2:goto aC
default:}
if b8==5{goto m
}
fb= *_i32(a,uint32(h)+88)
if fb==45{goto m
}
am= *_i32(a,uint32(h)+8)
ca= *_i32(a,uint32(l1)+36)
cb= *_i32(a,uint32(h)+112)
if cb==0{goto aD
}
fc=Fn15578(m,8391101)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
fe=Fn15592(m,fc,cb)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
cc=Fn15592(m,fe,8390771)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
if am==0{eQ=cc
goto C
}
fh=Fn15592(m,cc,am)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
aV=fh
aE:eR=0
Fn15919(m,l0,3076,l1,ca,8921768,aV,eR,eR)
a=m.M
kF=m.ExcPending
if kF!=0{goto a
}
if aV==0{goto f
}
kG= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[kG].(func(*base.Module,int32))(m,aV)
a=m.M
kH=m.ExcPending
if kH!=0{goto a
}
f:kI= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l1)+48)=kI|8388608
kJ= *_i32(a,uint32(l0)+16)
G=kJ
h:m.G0=y+16
return G
aA:base.Wasm_trap_unreachable()
for{}
C:kD=Fn15592(m,eQ,9542285)
a=m.M
kE=m.ExcPending
if kE!=0{goto a
}
aV=kD
goto aE
D:eP=0
Fn15919(m,l0,3076,l1,b6,8921650,aU,eP,eP)
a=m.M
kA=m.ExcPending
if kA!=0{goto a
}
if aU==0{goto f
}
kB= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[kB].(func(*base.Module,int32))(m,aU)
a=m.M
kC=m.ExcPending
if kC!=0{goto a
}
goto f
E:ky=Fn15592(m,eO,9542285)
a=m.M
kz=m.ExcPending
if kz!=0{goto a
}
aU=ky
goto D
F:if b4==0{goto f
}
kw= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[kw].(func(*base.Module,int32))(m,b4)
a=m.M
kx=m.ExcPending
if kx!=0{goto a
}
goto f
G:b3=0
Fn15919(m,l0,3076,l1,b3,8903156,eN,b3,b3)
a=m.M
kv=m.ExcPending
if kv!=0{goto a
}
b4=eM
goto F
H:eM=b2
eN=b2
goto G
I:kt=Fn15592(m,eL,9542285)
a=m.M
ku=m.ExcPending
if ku!=0{goto a
}
b2=kt
goto H
J:b1=0
Fn15919(m,l0,3076,l1,b1,8917516,eK,b1,b1)
a=m.M
ks=m.ExcPending
if ks!=0{goto a
}
b4=eJ
goto F
K:eJ=b0
eK=b0
goto J
L:kq=Fn15592(m,eI,9542285)
a=m.M
kr=m.ExcPending
if kr!=0{goto a
}
b0=kq
goto K
b:kp= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l1)+48)=kp|8388608
G= -1
goto h
aB:eX=Fn15578(m,9716496)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
eZ=Fn15592(m,eX,8923877)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
aW=Fn15592(m,eZ,9822789)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
e2= *_i32(a,uint32(l0))
switch e2-1{case 0:goto aF
case 1:b7=1818
goto M
default:}
aG:if aW==0{goto b
}
e4= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[e4].(func(*base.Module,int32))(m,aW)
a=m.M
e5=m.ExcPending
if e5==0{goto b
}
a:return 0
M:P=0
Fn15894(m,l0,2,b7,P,P,aW,8922961,P,P,P)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
goto aG
aF:b7=3069
goto M
e:I= *_i32(a,uint32(l1)+64)
if I==0{goto aH
}
g6= *_i32(a,uint32(I))
if g6==1{goto N
}
g7=int32(*_u8(a,uint32(I)+50))
if g7&64!=0{goto N
}
g8=Fn16020(m,I,l0)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
if g8== -1{goto b
}
N:r= *_i32(a,uint32(I)+116)
n= *_i32(a,uint32(l1)+116)
if n==0{W=x
goto t
}
cO=l1+84
ha=int32(*_u8(a,uint32(l1)+48))
if ha&4!=0{goto aI
}
hf=Fn15946(m,l0,l1,cO,n,0)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
if hf!= -1{W=x
goto t
}
Fn15891(m,l0,8587569,8584690)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
goto b
i: *_i32(a,uint32(l1)+52)=2
a4= *_i32(a,uint32(l1)+48)
if a4&4!=0{goto aJ
}
cE=1
cF=a4&cE
gM= *_i32(a,uint32(f)+52)
if gM==cE{goto aK
}
if cF!=0{goto aL
}
aM:a5= *_i32(a,uint32(z)+12)
if a5==0{goto O
}
gN= *_i32(a,uint32(a5))
if gN!=8{goto O
}
cG=0
cH= *_i32(a,uint32(l1))
switch cH-2{case 0,19,20,21,22:goto aN
case 1,7,8,9,10,11,16,17,18:a6=cG
goto P
case 2,3,12:A=36
goto j
case 4,5,6:goto aO
case 13:goto aP
case 14:goto aQ
case 15,23:goto aR
case 24:goto aS
default:}
if cH!=2000{a6=cG
goto P
}
aS:A=20
j:gO= *_i32(a,uint32(l1+A))
a6=gO
P:U=0
Fn15893(m,l0,3091,a6,U,8559009,U,U,U,U)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
goto e
Q:gH= *_i32(a,uint32(l1)+36)
cC=1
av=Fn16009(m,l0,gH,cC,cC)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
if av==0{goto b
}
gJ= *_i32(a,uint32(l0)+36)
gK= *_i32(a,uint32(l1)+36)
cD=Fn16013(m,l0,gJ,6,gK)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
*_i32(a,uint32(av)+12)=cD
if cD==0{goto b
}
*_i32(a,uint32(l1)+28)=av
z=av
H=1
goto i
aT:a3=0
gF= *_i32(a,uint32(l1)+8)
Fn15919(m,l0,3069,l1,a3,8917933,gF,a3,a3)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
goto b
aU:cB=0
Fn15919(m,l0,3076,l1,ca,8921768,am,cB,cB)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
goto f
m:if b9==4{goto aV
}
o= *_i32(a,uint32(l1)+28)
if o!=0{goto aW
}
cz= *_i32(a,uint32(l1)+48)
if cz&1!=0{goto Q
}
cA=cz
aX: *_i32(a,uint32(l1)+52)=1
if cA&4!=0{goto e
}
gB= *_i32(a,uint32(f)+52)
*_i32(a,uint32(l1)+52)=gB
gC= *_i32(a,uint32(f)+28)
*_i32(a,uint32(l1)+28)=gC
gD= *_i32(a,uint32(f)+104)
*_i32(a,uint32(l1)+104)=gD
goto e
aC:switch b8-1{case 0:goto aY
default:case 3:goto R
}
aZ:ft= *_i32(a,uint32(h)+52)
switch ft-3{case 0:goto a0
case 1,3:goto a1
default:}
fN= *_i32(a,uint32(l1)+48)
aq=fN
u:p= *_i32(a,uint32(h)+8)
ar= *_i32(a,uint32(h)+112)
if aq&4!=0{goto a2
}
if ar==0{goto a3
}
fV=Fn15578(m,8391101)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
fX=Fn15592(m,fV,ar)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
cq=Fn15592(m,fX,8390771)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
if p==0{eI=cq
goto L
}
f0=Fn15592(m,cq,p)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
b0=f0
goto K
aD:if am!=0{goto aU
}
eQ=0
goto C
R:fk=int32(*_u8(a,uint32(l1)+48))
if fk&2!=0{goto m
}
an= *_i32(a,uint32(h)+8)
cd= *_i32(a,uint32(h)+112)
if cd==0{goto a4
}
fm=Fn15578(m,8391101)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
fo=Fn15592(m,fm,cd)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
ce=Fn15592(m,fo,8390771)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
if an==0{eO=ce
goto E
}
fr=Fn15592(m,ce,an)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
aU=fr
goto D
aY:fj= *_i32(a,uint32(h)+88)
if fj==45{goto aZ
}
goto R
a4:if an==0{goto a5
}
aX=0
Fn15919(m,l0,3076,l1,aX,8921650,an,aX,aX)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
goto f
a5:eO=0
goto E
a1:f2= *_i32(a,uint32(h)+104)
if f2==0{goto aT
}
goto m
a0:ao= *_i32(a,uint32(l1)+48)
if ao&4==0{aq=ao
goto u
}
Q= *_i32(a,uint32(h)+28)
if Q==0{goto v
}
fu= *_i32(a,uint32(Q)+16)
if fu==0{goto v
}
cf= *_i32(a,uint32(Q)+12)
if cf==0{goto v
}
fv= *_i32(a,uint32(cf))
if 2<uint32(fv-6){aq=ao
goto u
}
fw=m.G0
fx=m.G4
if fw-fx<65536{goto a6
}
fy=m.G0
m.G0=fy-32
ap=1
aY= *_i32(a,uint32(Q)+12)
if aY==0{S=ap
goto o
}
fz= *_i32(a,uint32(Q)+16)
if fz==0{S=ap
goto o
}
cg= *_i32(a,uint32(aY)+12)
if cg==0{S=ap
goto o
}
R=cg
a7:fA= *_i32(a,uint32(R)+12)
fB= *_i32(a,uint32(fA))
switch fB-2{case 0,12:goto a8
default:}
fD=Fn16025(m,R)
a=m.M
aZ=base.B2i32(fD==0)
a9:ch= *_i32(a,uint32(aY))
if ch==7{goto ba
}
if aZ==0{goto S
}
S=0
o:cj=S
bb:fE=m.G0
m.G0=fE+32
if cj==0{aq=ao
goto u
}
v:fF= *_i32(a,uint32(l1)+104)
if fF!=0{goto m
}
ck=0
*_i32(a,uint32(y)+12)=ck
fG= *_i32(a,uint32(h)+112)
fH= *_i32(a,uint32(h)+8)
fI=Fn15900(m,y+12,fG,fH)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
cl=0
Fn15919(m,l0,3076,l1,ck,8917384,fI,cl,cl)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
cm= *_i32(a,uint32(y)+12)
if cm==0{goto f
}
fL= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[fL].(func(*base.Module,int32))(m,cm)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
goto f
a6:base.Wasm_trap_unreachable()
for{}
bc:cj=base.B2i32(ch!=7)
goto bb
a8:fC= *_i32(a,uint32(R)+16)
aZ=base.B2i32(fC!=0)
goto a9
S:ci= *_i32(a,uint32(R)+8)
if ci!=0{R=ci
goto a7
}
goto bc
ba:if aZ==0{S=ap
goto o
}
goto S
a2:if ar==0{goto bd
}
fO=Fn15578(m,8391101)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
fQ=Fn15592(m,fO,ar)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
co=Fn15592(m,fQ,8390771)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
if p==0{eL=co
goto I
}
fT=Fn15592(m,co,p)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
b2=fT
goto H
bd:cn=0
if p!=0{eM=cn
eN=p
goto G
}
eL=cn
goto I
a3:cp=0
if p!=0{eJ=cp
eK=p
goto J
}
eI=cp
goto L
aV:as= *_i32(a,uint32(f))
if as!=5{goto be
}
bf:at= *_i32(a,uint32(f)+104)
if at==0{goto T
}
f4=int32(*_u8(a,uint32(l1)+48))
if f4&4==0{goto T
}
cr= *_i32(a,uint32(l1)+104)
if cr!=0{goto bg
}
T=at
bh:f5= *_i32(a,uint32(l0)+36)
cs=0
f6= *_i32(a,uint32(l1)+112)
f7= *_i32(a,uint32(l1)+36)
q=Fn15996(m,l0,f5,4,cs,f6,f7,cs)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
if q==0{goto b
}
f9= *_i32(a,uint32(l1)+68)
*_i32(a,uint32(q)+68)=f9
ga= *_i32(a,uint32(l1)+96)
*_i32(a,uint32(q)+96)=ga
*_i32(a,uint32(q))=4
*_i32(a,uint32(q)+64)=T
*_i32(a,uint32(l1)+104)=q
ct=0
*_i32(a,uint32(l1)+68)=ct
*_i32(a,uint32(l1)+96)=ct
gb= *_i32(a,uint32(T))
if gb==1{goto U
}
gc=int32(*_u8(a,uint32(T)+50))
if gc&64!=0{goto U
}
gd=Fn16020(m,T,l0)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
U:gf=Fn15947(m,l0,q)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
if gf== -1{goto b
}
gh=Fn15949(m,l0,q)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
switch gh+1{case 0:goto b
case 1:goto e
default:goto f
}
p:switch as-1{case 0:goto bi
default:case 3:goto V
}
W:a2=0
gw= *_i32(a,uint32(l1)+8)
Fn15919(m,l0,3069,l1,a2,8906924,gw,a2,a2)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
goto b
be:f3= *_i32(a,uint32(f)+88)
if f3!=45{goto p
}
goto bf
T:if as!=5{goto bj
}
bk:gk= *_i32(a,uint32(f)+52)
if gk!=3{goto X
}
gl=int32(*_u8(a,uint32(l1)+48))
if gl&4==0{goto X
}
cu= *_i32(a,uint32(l1)+104)
if cu!=0{goto bl
}
bm:a0=0
gn= *_i32(a,uint32(l1)+8)
Fn15919(m,l0,3069,l1,a0,9556844,gn,a0,a0)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
goto b
bg: *_i32(a,uint32(l1)+104)=0
T=cr
goto bh
bj:gj= *_i32(a,uint32(f)+88)
if gj!=45{goto p
}
goto bk
X:if as!=5{goto bn
}
bo:gr=int32(*_u8(a,uint32(l1)+48))
if gr&2==0{goto p
}
if at==0{goto bp
}
*_i32(a,uint32(l1)+104)=at
goto e
bl:gm= *_i32(a,uint32(cu)+64)
if gm!=0{goto e
}
goto bm
bn:gq= *_i32(a,uint32(f)+88)
if gq!=45{goto p
}
goto bo
bp:a1=0
gs= *_i32(a,uint32(l1)+8)
Fn15919(m,l0,3069,l1,a1,8918105,gs,a1,a1)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
goto b
V:gv=int32(*_u8(a,uint32(l1)+48))
if gv&2==0{goto W
}
*_i32(a,uint32(l1)+104)=f
goto e
bi:gu= *_i32(a,uint32(f)+88)
if gu==45{goto W
}
goto V
aW:au=0
gy= *_i32(a,uint32(o))
if gy!=25{z=o
H=au
goto i
}
cv= *_i32(a,uint32(o)+12)
cw= *_i32(a,uint32(cv))
switch cw-6{case 0,2:case 1:goto bq
default:z=o
H=au
goto i
}
br:gA= *_i32(a,uint32(cv)+12)
if gA!=0{z=o
H=au
goto i
}
cx=1
cy= *_i32(a,uint32(l1)+48)
if cy&cx==0{cA=cy
goto aX
}
if cw==6{z=o
H=cx
goto i
}
goto Q
bq:gz= *_i32(a,uint32(o)+16)
if gz!=0{z=o
H=au
goto i
}
goto br
aJ:if a4&1==0{goto e
}
*_i32(a,uint32(l1)+52)=3
goto e
aK:if cF==0{goto e
}
*_i32(a,uint32(l1)+52)=3
goto e
aL: *_i32(a,uint32(l1)+52)=3
goto aM
O:a7= *_i32(a,uint32(f)+28)
if a7==0{goto Y
}
cI= *_i32(a,uint32(a7)+12)
if cI==0{goto Z
}
gQ= *_i32(a,uint32(cI))
if gQ!=8{goto Z
}
cJ=0
cK= *_i32(a,uint32(l1))
switch cK-2{case 0,19,20,21,22:goto bs
case 1,7,8,9,10,11,16,17,18:a8=cJ
goto aa
case 2,3,12:B=36
goto k
case 4,5,6:goto bt
case 13:goto bu
case 14:goto bv
case 15,23:goto bw
case 24:goto bx
default:}
if cK!=2000{a8=cJ
goto aa
}
bx:B=20
k:gR= *_i32(a,uint32(l1+B))
a8=gR
aa:V=0
Fn15893(m,l0,3091,a8,V,8558750,V,V,V,V)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
goto e
aQ:A=32
goto j
aO:A=16
goto j
aR:A=24
goto j
aN:A=12
goto j
aP:A=52
goto j
Y: *_i32(a,uint32(a5)+12)=a7
goto e
Z:if H!=0{goto Y
}
gT= *_i32(a,uint32(l1)+36)
cL=1
aw=Fn16009(m,l0,gT,cL,cL)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
if aw==0{goto b
}
gV= *_i32(a,uint32(l0)+36)
gW= *_i32(a,uint32(l1)+36)
cM=Fn16013(m,l0,gV,6,gW)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
*_i32(a,uint32(aw)+12)=cM
if cM==0{goto b
}
*_i32(a,uint32(l1)+28)=aw
gY= *_i32(a,uint32(l1)+36)
cN= *_i32(a,uint32(f)+28)
gZ= *_i32(a,uint32(cN)+16)
g0= *_i32(a,uint32(cN)+20)
ax=Fn16009(m,l0,gY,gZ,g0)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
g2= *_i32(a,uint32(aw)+12)
*_i32(a,uint32(g2)+12)=ax
if ax==0{goto b
}
*_i32(a,uint32(ax)+8)=z
g3= *_i32(a,uint32(f)+28)
g4= *_i32(a,uint32(g3)+12)
*_i32(a,uint32(ax)+12)=g4
goto e
bv:B=32
goto k
bt:B=16
goto k
bw:B=24
goto k
bs:B=12
goto k
bu:B=52
goto k
aH:Fn15891(m,l0,8587569,8920619)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
goto b
t:if r==0{ac=n
goto w
}
hj=int32(*_u8(a,uint32(l1)+48))
if hj&4==0{goto by
}
if n!=0{goto bz
}
be=0
bA:hy= *_i32(a,uint32(r)+4)
if hy<=0{ac=n
goto w
}
J=n
bf=x
bB:hz= *_i32(a,uint32(r))
bg= *_i32(a,uint32(hz+bf<<2))
if W==0{goto ab
}
c0= *_i32(a,uint32(W)+4)
if c0<=0{goto ab
}
hA= *_i32(a,uint32(W))
c1= *_i32(a,uint32(bg)+12)
hB= *_i32(a,uint32(c1)+8)
bh=hA
c2=c0
bC:c3= *_i32(a,uint32(bh))
hC= *_i32(a,uint32(c3)+8)
if hC==hB{goto bD
}
bE:c4=c2-1
if c4!=0{bh=bh+4
c2=c4
goto bC
}
ab:if base.B2i32(be<=0)==0{goto bF
}
bG:if J==0{goto bH
}
k=J
bI:aa= *_i32(a,uint32(k)+8)
c9= *_i32(a,uint32(k)+4)
if c9<aa{goto bJ
}
if aa<=0{goto bK
}
if 536870911<uint32(aa){goto ac
}
da=1
bj=int32(uint32(aa+da)>>(uint(da)%32))+aa
bL:hO= *_i32(a,uint32(k))
hP= *(*int32)(unsafe.Add(a,_consts[43]))
bk=m.T0[hP].(func(*base.Module,int32,int32)int32)(m,hO,bj<<2)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
if bk==0{goto ac
}
*_i32(a,uint32(k)+8)=bj
*_i32(a,uint32(k))=bk
hR= *_i32(a,uint32(k)+4)
bl=hR
db=bk
bM: *_i32(a,uint32(k)+4)=bl+1
*_i32(a,uint32(db+bl<<2))=bg
ab=k
x:dc=bf+1
hU= *_i32(a,uint32(r)+4)
if dc<hU{J=ab
bf=dc
goto bB
}
ac=ab
w:if ac==0{goto ad
}
aC=ac
bN:hV= *_i32(a,uint32(aC)+4)
if hV!=0{goto ad
}
dd= *_i32(a,uint32(aC))
if dd!=0{goto bO
}
bP:hY= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[hY].(func(*base.Module,int32))(m,aC)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
*_i32(a,uint32(l1)+116)=0
ad:h0=int32(*_u8(a,uint32(l1)+48))
if h0&2==0{goto c
}
s= *_i32(a,uint32(I)+84)
if s==0{goto c
}
b= *_i32(a,uint32(l1)+84)
if b!=0{goto bQ
}
*_i32(a,uint32(l1)+84)=s
c:dK=0
iQ=m.G0
i=iQ-16
m.G0=i
bH= *_i32(a,uint32(l1)+64)
if bH==dK{goto y
}
iR= *_i32(a,uint32(bH))
switch iR-1{case 0:goto bR
default:case 3:goto ae
}
y:d= *_i32(a,uint32(l1)+116)
if d==0{goto af
}
t= *_i32(a,uint32(d)+4)
if t<2{goto af
}
dM=t<<2
ah=t-1
u=t
aG=dM
ai=dK
aH=0-t
bI=dM-8
v=x
bS:dN=ai-t
dO= *_i32(a,uint32(d))
dP=1
K=u-dP
aI= *_i32(a,uint32(dO+K<<2))
if u==dP{goto bT
}
bJ= *_i32(a,uint32(aI)+12)
iW= *_i32(a,uint32(bJ)+8)
dQ=ah
bK=dO+bI
bU:iX= *_i32(a,uint32(bK))
dR= *_i32(a,uint32(iX)+12)
iY= *_i32(a,uint32(dR)+8)
if iW!=iY{goto ag
}
iZ= *_i32(a,uint32(bJ)+56)
i0= *_i32(a,uint32(dR)+56)
if iZ!=i0{goto ag
}
dS=0
*_i32(a,uint32(i)+12)=dS
i1=Fn15935(m,i+12,aI)
a=m.M
i2=m.ExcPending
if i2!=0{goto a
}
bL=0
Fn15893(m,l0,3087,dS,l1,8617319,i1,bL,bL,bL)
a=m.M
i3=m.ExcPending
if i3!=0{goto a
}
dT= *_i32(a,uint32(i)+12)
if dT!=0{goto bV
}
bW:i6= *_i32(a,uint32(d))
if i6==0{goto ah
}
E= *_i32(a,uint32(d)+4)
if E<u{goto ah
}
if E==u{bQ=K
goto ai
}
if(E+dN)&3!=0{goto bX
}
bO=K
bY:dY=E-1
if 4294967292<uint32(t-(E+ai)){bQ=dY
goto ai
}
dZ=bO^ -1+E
L=bO<<2
bZ:i9= *_i32(a,uint32(d))
d0=i9+L
bP=4
ja= *_i32(a,uint32(d0+bP))
*_i32(a,uint32(d0))=ja
jb= *_i32(a,uint32(d))
d1=jb+L
d2=8
jc= *_i32(a,uint32(d1+d2))
*_i32(a,uint32(d1+bP))=jc
jd= *_i32(a,uint32(d))
d3=jd+L
d4=12
je= *_i32(a,uint32(d3+d4))
*_i32(a,uint32(d3+d2))=je
jf= *_i32(a,uint32(d))
d5=jf+L
d6=16
jg= *_i32(a,uint32(d5+d6))
*_i32(a,uint32(d5+d4))=jg
d7=dZ-bP
if d7!=0{dZ=d7
L=L+d6
goto bZ
}
bQ=dY
ai: *_i32(a,uint32(d)+4)=bQ
F=v
l:aK=1
et=4
if aK<u{ah=ah-aK
u=K
aG=aG-et
ai=ai+aK
aH=aH+aK
bI=bI-et
v=F
goto bS
}
af:e= *_i32(a,uint32(l1)+64)
eu= *_i32(a,uint32(e))
jy=int32(*_u8(a,uint32(l1)+48))
if jy&2!=0{goto b0
}
if eu==5{goto aj
}
jH= *_i32(a,uint32(e)+88)
if jH==45{goto aj
}
jI= *_i32(a,uint32(l1)+36)
aM=0
Fn15893(m,l0,1787,jI,l1,8917634,aM,aM,aM,aM)
a=m.M
jJ=m.ExcPending
if jJ!=0{goto a
}
g:km= *_i32(a,uint32(l0)+16)
g=km
d:m.G0=i+16
switch g+1{case 0:goto b
case 1:goto b1
default:goto f
}
b2:cP= *_i32(a,uint32(l0)+128)
hi= *_i32(a,uint32(cP)+4)
if hi!=0{goto b3
}
cQ=0
b4:W=cQ
goto t
aI:hb= *_i32(a,uint32(l0)+128)
hc=Fn15946(m,l0,l1,cO,n,hb)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
if hc!= -1{goto b2
}
Fn15891(m,l0,8587569,8584690)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
goto b
b3:cQ=cP
goto b4
by:hk= *_i32(a,uint32(r)+4)
if hk<=0{ac=n
goto w
}
cR=0
a9=cR
ba=n
cS=cR
b5:hl= *_i32(a,uint32(r))
hm= *_i32(a,uint32(hl+a9))
if ba==0{goto b6
}
j=ba
b7:Y= *_i32(a,uint32(j)+8)
cT= *_i32(a,uint32(j)+4)
if cT<Y{goto b8
}
if Y<=0{goto b9
}
if 536870911<uint32(Y){goto ak
}
cX=1
bb=int32(uint32(Y+cX)>>(uint(cX)%32))+Y
ca:hr= *_i32(a,uint32(j))
hs= *(*int32)(unsafe.Add(a,_consts[43]))
bc=m.T0[hs].(func(*base.Module,int32,int32)int32)(m,hr,bb<<2)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
if bc==0{goto ak
}
*_i32(a,uint32(j)+8)=bb
*_i32(a,uint32(j))=bc
hu= *_i32(a,uint32(j)+4)
bd=hu
cY=bc
cb: *_i32(a,uint32(j)+4)=bd+1
*_i32(a,uint32(cY+bd<<2))=hm
cc:cZ=cS+1
hw= *_i32(a,uint32(r)+4)
if cZ<hw{a9=a9+4
ba=j
cS=cZ
goto b5
}
aC=j
goto bN
b6:hn= *(*int32)(unsafe.Add(a,_consts[40]))
X=m.T0[hn].(func(*base.Module,int32)int32)(m,12)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
if X!=0{*_i32(a,uint32(X)+8)=0
*_i64(a,uint32(X))=0
*_i32(a,uint32(l1)+116)=X
j=X
goto b7
}
ay=0
Fn15147(m,ay,ay,ay,16,ay)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
*_i32(a,uint32(l1)+116)=0
goto b
ak:az=0
Fn15147(m,az,az,az,16,az)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
goto cc
b8:hq= *_i32(a,uint32(j))
bd=cT
cY=hq
goto cb
b9:cU=1
cV= *_i32(a,uint32(r)+4)
if cV<=cU{goto cd
}
cW=cV
ce:bb=cW
goto ca
cd:cW=cU
goto ce
bz:hx= *_i32(a,uint32(n)+4)
be=hx
goto bA
bD:hD= *_i32(a,uint32(c1)+56)
hE= *_i32(a,uint32(c3)+12)
if hD==hE{ab=J
goto x
}
goto bE
bF:hF= *_i32(a,uint32(J))
c5= *_i32(a,uint32(bg)+12)
hG= *_i32(a,uint32(c5)+8)
bi=hF
c6=be
cf:hH= *_i32(a,uint32(bi))
c7= *_i32(a,uint32(hH)+12)
hI= *_i32(a,uint32(c7)+8)
if hI==hG{goto cg
}
ch:c8=c6-1
if c8!=0{bi=bi+4
c6=c8
goto cf
}
goto bG
cg:hJ= *_i32(a,uint32(c5)+56)
hK= *_i32(a,uint32(c7)+56)
if hJ==hK{ab=J
goto x
}
goto ch
ac:aB=0
Fn15147(m,aB,aB,aB,16,aB)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
ab=k
goto x
ci:aA=0
Fn15147(m,aA,aA,aA,16,aA)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
*_i32(a,uint32(l1)+116)=0
goto b
bH:hL= *(*int32)(unsafe.Add(a,_consts[40]))
Z=m.T0[hL].(func(*base.Module,int32)int32)(m,12)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
if Z==0{goto ci
}
*_i32(a,uint32(Z)+8)=0
*_i64(a,uint32(Z))=0
*_i32(a,uint32(l1)+116)=Z
k=Z
goto bI
bJ:hN= *_i32(a,uint32(k))
bl=c9
db=hN
goto bM
bK:bj=2
goto bL
bO:hW= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[hW].(func(*base.Module,int32))(m,dd)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
goto bP
bQ:de= *_i32(a,uint32(b)+28)
h1= *_i32(a,uint32(s)+28)
if de==h1{goto cj
}
if de!=0{goto c
}
*_i32(a,uint32(b)+28)=1
dk= *_i32(a,uint32(b)+32)
if dk!=0{goto ck
}
cl:dm= *_i32(a,uint32(b)+36)
if dm==0{goto c
}
h8= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[h8].(func(*base.Module,int32))(m,dm)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
*_i32(a,uint32(b)+36)=0
goto c
q:if c==0{goto al
}
if C==0{goto al
}
aD=C
cm:ia= *_i32(a,uint32(aD)+4)
bq=c
cn:ib= *_i32(a,uint32(bq)+4)
if ia==ib{goto co
}
dn= *_i32(a,uint32(bq))
if dn!=0{bq=dn
goto cn
}
ic= *(*int32)(unsafe.Add(a,_consts[40]))
ad=m.T0[ic].(func(*base.Module,int32)int32)(m,8)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
if ad==0{goto cp
}
*_i32(a,uint32(ad)+4)=0
ik= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=ad
*_i32(a,uint32(ad))=ik
il= *_i32(a,uint32(aD)+4)
*_i32(a,uint32(ad)+4)=il
co:dr= *_i32(a,uint32(aD))
if dr!=0{aD=dr
goto cm
}
goto c
cj:c= *_i32(a,uint32(b)+32)
df=0
C= *_i32(a,uint32(s)+32)
if base.B2i32(c==df)==base.B2i32(C!=df){goto q
}
bm= *_i32(a,uint32(b)+36)
dg=0
dh= *_i32(a,uint32(s)+36)
if base.B2i32(bm==dg)==base.B2i32(dh!=dg){goto q
}
if bm!=0{goto cq
}
cr:if c==0{goto c
}
bn=c
cs:di=s+32
ct:bo= *_i32(a,uint32(di))
if bo==0{goto q
}
h4= *_i32(a,uint32(bn)+4)
h5= *_i32(a,uint32(bo)+4)
if h4!=h5{di=bo
goto ct
}
dj= *_i32(a,uint32(bn))
if dj!=0{bn=dj
goto cs
}
goto c
cq:h2= *_i32(a,uint32(bm)+4)
h3= *_i32(a,uint32(dh)+4)
if h2!=h3{goto q
}
goto cr
ck:bp=dk
cu:dl= *_i32(a,uint32(bp))
h6= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[h6].(func(*base.Module,int32))(m,bp)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
if dl!=0{bp=dl
goto cu
}
*_i32(a,uint32(b)+32)=0
goto cl
al:D= *_i32(a,uint32(s)+36)
l= *_i32(a,uint32(b)+36)
if l==0{goto z
}
ds= *_i32(a,uint32(l)+4)
if D==0{goto am
}
im= *_i32(a,uint32(D)+4)
if ds==im{goto am
}
*_i32(a,uint32(l)+4)=0
goto c
cp:br=0
if l0!=0{goto cv
}
do=br
dp=br
dq=br
cw:Fn15147(m,dp,do,dq,16,0)
a=m.M
ij=m.ExcPending
if ij!=0{goto a
}
goto b
cv: *_i32(a,uint32(l0)+16)=2
ie= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=ie+1
ig= *_i32(a,uint32(l0)+4)
ih= *_i32(a,uint32(l0)+24)
ii= *_i32(a,uint32(l0)+8)
do=ii
dp=ih
dq=ig
goto cw
an:bC=dG
cx:iH= *_i32(a,uint32(bC)+4)
if iH==0{goto cy
}
dI= *_i32(a,uint32(bC))
if dI!=0{bC=dI
goto cx
}
if l!=0{goto c
}
if c!=0{goto cz
}
cA:bG=Fn16018(m,l0)
a=m.M
iP=m.ExcPending
if iP!=0{goto a
}
*_i32(a,uint32(b)+36)=bG
if bG==0{goto b
}
*_i32(a,uint32(bG)+4)=0
goto c
cB:if c!=0{goto cC
}
dF=C
cD:dG=dF
goto an
ao:dv=0
bs=dv
bt=dt
dw=dv
cE:dx= *_i32(a,uint32(bt)+4)
if dx==0{goto cF
}
iq= *_i32(a,uint32(du)+4)
if dx==iq{goto cG
}
dy=bs
cH:aE=dy
aF=dw
cI:if aE==0{goto ap
}
if aF==0{goto ap
}
dz=1
ae=dz
af=dz
cJ:if ae==0{goto aq
}
if af==0{goto aq
}
*_i32(a,uint32(b)+28)=1
if c!=0{goto cK
}
bv=l
cL:if bv==0{goto c
}
iu= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[iu].(func(*base.Module,int32))(m,bv)
a=m.M
iv=m.ExcPending
if iv!=0{goto a
}
*_i32(a,uint32(b)+36)=0
goto c
ar:dt=c
du=D
goto ao
cM:if c==0{dt=C
du=l
goto ao
}
goto ar
z:if D==0{goto as
}
if c==0{goto as
}
in= *_i32(a,uint32(D)+4)
if in!=0{goto ar
}
as:if l==0{goto at
}
if C==0{goto at
}
io= *_i32(a,uint32(l)+4)
if io==0{goto cB
}
at:if D==0{goto c
}
if c==0{goto c
}
ip= *_i32(a,uint32(D)+4)
if ip==0{dG=c
goto an
}
goto c
am:if C==0{goto z
}
if ds!=0{goto cM
}
goto z
cF:aE=bs
aF=1
goto cI
cG:dy=1
goto cH
ap:dA= *_i32(a,uint32(bt))
if dA!=0{bs=aE
bt=dA
dw=aF
goto cE
}
ae=aE
af=aF
goto cJ
aq:if ae==0{goto au
}
if af!=0{goto au
}
if c!=0{goto cN
}
bx=l
cO:if bx==0{goto cP
}
dD=bx
cQ: *_i32(a,uint32(dD)+4)=0
goto c
cK:bu=c
cR:dB= *_i32(a,uint32(bu))
ir= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[ir].(func(*base.Module,int32))(m,bu)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
if dB!=0{bu=dB
goto cR
}
*_i32(a,uint32(b)+32)=0
it= *_i32(a,uint32(b)+36)
bv=it
goto cL
au:if ae!=0{goto av
}
if af==0{goto av
}
iA= *_i32(a,uint32(b)+12)
*_i64(a,uint32(y))=0
bz=0
Fn15910(m,l0,iA,1794,2,bz,bz,bz,9812178,y)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
goto c
cN:bw=c
cS:dC= *_i32(a,uint32(bw))
iw= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[iw].(func(*base.Module,int32))(m,bw)
a=m.M
ix=m.ExcPending
if ix!=0{goto a
}
if dC!=0{bw=dC
goto cS
}
*_i32(a,uint32(b)+32)=0
iy= *_i32(a,uint32(b)+36)
bx=iy
goto cO
cP:by=Fn16018(m,l0)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
*_i32(a,uint32(b)+36)=by
if by==0{goto b
}
dD=by
goto cQ
av:if l!=0{goto c
}
if ae!=0{goto c
}
if af!=0{goto c
}
if c!=0{goto cT
}
cU:bB=Fn16018(m,l0)
a=m.M
iE=m.ExcPending
if iE!=0{goto a
}
*_i32(a,uint32(b)+36)=bB
if bB==0{goto b
}
iF= *_i32(a,uint32(s)+36)
iG= *_i32(a,uint32(iF)+4)
*_i32(a,uint32(bB)+4)=iG
goto c
cT:bA=c
cV:dE= *_i32(a,uint32(bA))
iC= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[iC].(func(*base.Module,int32))(m,bA)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
if dE!=0{bA=dE
goto cV
}
*_i32(a,uint32(b)+32)=0
goto cU
cC:dF=c
goto cD
cy: *_i32(a,uint32(b)+28)=1
if c!=0{goto cW
}
bE=l
cX:if bE==0{goto c
}
iL= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[iL].(func(*base.Module,int32))(m,bE)
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
*_i32(a,uint32(b)+36)=0
goto c
cW:bD=c
cY:dH= *_i32(a,uint32(bD))
iI= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[iI].(func(*base.Module,int32))(m,bD)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
if dH!=0{bD=dH
goto cY
}
*_i32(a,uint32(b)+32)=0
iK= *_i32(a,uint32(b)+36)
bE=iK
goto cX
cz:bF=c
cZ:dJ= *_i32(a,uint32(bF))
iN= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[iN].(func(*base.Module,int32))(m,bF)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
if dJ!=0{bF=dJ
goto cZ
}
*_i32(a,uint32(b)+32)=0
goto cA
ae:iT=int32(*_u8(a,uint32(l1)+48))
if iT&2!=0{goto y
}
dL=3076
ag=0
Fn15893(m,l0,dL,ag,l1,9572638,ag,ag,ag,ag)
a=m.M
iU=m.ExcPending
if iU!=0{goto a
}
g=dL
goto d
bR:iS= *_i32(a,uint32(bH)+88)
if iS==45{goto y
}
goto ae
aw:ea= *_i32(a,uint32(d9)+48)
if ea==0{F=v
goto l
}
aJ=ea
c0:eb= *_i32(a,uint32(aJ))
if eb==5{F=v
goto l
}
bR= *_i32(a,uint32(aJ)+88)
if bR==45{F=v
goto l
}
if eb==1{goto c1
}
c2:ec= *_i32(a,uint32(aJ)+28)
if ec!=0{aJ=ec
goto c0
}
F=v
goto l
bT:iV= *_i32(a,uint32(aI)+12)
d9=iV
goto aw
c3:d9=bJ
goto aw
ag:d8=dQ-1
if 0<d8{dQ=d8
bK=bK-4
goto bU
}
goto c3
bV:i4= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[i4].(func(*base.Module,int32))(m,dT)
a=m.M
i5=m.ExcPending
if i5!=0{goto a
}
goto bW
ah:g= -1
goto d
bX:dU=0
dV=dU
bM=aG
c4:i7= *_i32(a,uint32(d))
dW=i7+bM
dX=4
i8= *_i32(a,uint32(dW))
*_i32(a,uint32(dW-dX))=i8
bN=dV-1
if dU-(E+aH)&3!=bN{dV=bN
bM=bM+dX
goto c4
}
bO=ah-bN
goto bY
c5:if v==0{goto A
}
ed=0
*_i32(a,uint32(i)+12)=ed
jh=Fn15935(m,i+12,aI)
a=m.M
ji=m.ExcPending
if ji!=0{goto a
}
bS=0
Fn15893(m,l0,3087,ed,l1,8480663,jh,bS,bS,bS)
a=m.M
jj=m.ExcPending
if jj!=0{goto a
}
ee= *_i32(a,uint32(i)+12)
if ee!=0{goto c6
}
c7:ef= *_i32(a,uint32(d))
if ef==0{goto ax
}
w= *_i32(a,uint32(d)+4)
if w<u{goto ax
}
if w==1{goto c8
}
if w!=u{goto c9
}
*_i32(a,uint32(d)+4)=K
A:F=1
goto l
c1:if bR==23{goto c5
}
if bR==46{F=v
goto l
}
goto c2
c6:jk= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[jk].(func(*base.Module,int32))(m,ee)
a=m.M
jl=m.ExcPending
if jl!=0{goto a
}
goto c7
ax:g= -1
goto d
c8:jm= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[jm].(func(*base.Module,int32))(m,ef)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
*_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
goto A
c9:if(w+dN)&3!=0{goto da
}
bV=K
db:if uint32(t-(w+ai))<=4294967292{goto dc
}
dd: *_i32(a,uint32(d)+4)=w-1
goto A
da:eg=0
eh=eg
bT=aG
de:jo= *_i32(a,uint32(d))
ei=jo+bT
ej=4
jp= *_i32(a,uint32(ei))
*_i32(a,uint32(ei-ej))=jp
bU=eh-1
if eg-(w+aH)&3!=bU{eh=bU
bT=bT+ej
goto de
}
bV=ah-bU
goto db
dc:ek=bV^ -1+w
N=bV<<2
df:jq= *_i32(a,uint32(d))
el=jq+N
bW=4
jr= *_i32(a,uint32(el+bW))
*_i32(a,uint32(el))=jr
js= *_i32(a,uint32(d))
em=js+N
en=8
jt= *_i32(a,uint32(em+en))
*_i32(a,uint32(em+bW))=jt
ju= *_i32(a,uint32(d))
eo=ju+N
ep=12
jv= *_i32(a,uint32(eo+ep))
*_i32(a,uint32(eo+en))=jv
jw= *_i32(a,uint32(d))
eq=jw+N
er=16
jx= *_i32(a,uint32(eq+er))
*_i32(a,uint32(eq+ep))=jx
es=ek-bW
if es!=0{ek=es
N=N+er
goto df
}
goto dd
dg:g=0
goto d
b0:if eu!=5{goto dh
}
di:jA=int32(*_u8(a,uint32(e)+49))
if jA&2!=0{goto ay
}
ev= *_i32(a,uint32(l1)+104)
if ev==0{goto az
}
jB= *_i32(a,uint32(e)+104)
if ev!=jB{goto az
}
g=0
goto d
n:ez=3063
aL=0
Fn15919(m,l0,ez,l1,aL,aj,aL,aL,aL)
a=m.M
jG=m.ExcPending
if jG!=0{goto a
}
g=ez
goto d
ay:aj=9572577
goto n
dj:jE= *_i32(a,uint32(l1)+104)
if e!=jE{goto dk
}
jF=int32(*_u8(a,uint32(e)+49))
if jF&2==0{goto dg
}
goto ay
dh:jz= *_i32(a,uint32(e)+88)
if jz!=45{goto dj
}
goto di
az:bX= *_i32(a,uint32(l1)+52)
if bX!=1{goto dl
}
jC= *_i32(a,uint32(e)+52)
if jC==1{g=0
goto d
}
dl:jD= *_i32(a,uint32(l1)+28)
if jD==0{goto dm
}
ew=0
ex= *_i32(a,uint32(e)+52)
if ex==1{g=ew
goto d
}
ey=9560942
if bX&-2!=2{aj=ey
goto n
}
if ex!=bX{aj=ey
goto n
}
g=ew
goto d
dm:aj=8949639
goto n
dk:aj=8920632
goto n
aj:jK=int32(*_u8(a,uint32(e)+49))
if jK&4!=0{goto dn
}
jN= *_i32(a,uint32(l1)+116)
jO= *_i32(a,uint32(e)+116)
jP= *_i32(a,uint32(l1)+84)
jQ= *_i32(a,uint32(e)+84)
jR=Fn16024(m,l0,0,l1,e,jN,jO,jP,jQ)
a=m.M
jS=m.ExcPending
if jS!=0{goto a
}
if jR== -1{g= -1
goto d
}
jT= *_i32(a,uint32(e)+88)
if jT==45{goto do
}
O=0
jU= *_i32(a,uint32(l1)+52)
switch jU-1{case 0:goto dp
case 1:g=O
goto d
case 2:goto dq
case 3,5:goto dr
default:}
aT=0
Fn15919(m,l0,1787,l1,aT,8920537,aT,aT,aT)
a=m.M
kl=m.ExcPending
if kl!=0{goto a
}
goto g
dn:jL= *_i32(a,uint32(l1)+36)
aN=0
Fn15893(m,l0,1787,jL,l1,9572384,aN,aN,aN,aN)
a=m.M
jM=m.ExcPending
if jM!=0{goto a
}
goto g
do:g=0
goto d
dq:kj= *_i32(a,uint32(e)+52)
if kj==3{g=O
goto d
}
aS=0
Fn15919(m,l0,1787,l1,aS,9574806,aS,aS,aS)
a=m.M
kk=m.ExcPending
if kk!=0{goto a
}
goto g
dp:ke= *_i32(a,uint32(e)+52)
switch ke-1{case 0:g=O
goto d
case 1,2:goto ds
default:}
dt:aR=0
Fn15919(m,l0,1787,l1,aR,8949426,aR,aR,aR)
a=m.M
ki=m.ExcPending
if ki!=0{goto a
}
goto g
dr:jV= *_i32(a,uint32(e)+52)
switch jV-3{case 0:goto du
case 1,3:goto dv
default:}
dw:aP=0
Fn15919(m,l0,1787,l1,aP,8949539,aP,aP,aP)
a=m.M
kd=m.ExcPending
if kd!=0{goto a
}
goto g
du:aO= *_i32(a,uint32(e)+28)
bY=1
if aO==0{ak=bY
goto r
}
ka= *_i32(a,uint32(aO)+16)
if ka==0{ak=bY
goto r
}
eG= *_i32(a,uint32(aO)+12)
if eG==0{ak=bY
goto r
}
kb= *_i32(a,uint32(eG))
if 2<uint32(kb-6){ak=0
goto r
}
kc=Fn16025(m,aO)
a=m.M
ak=kc
r:if ak!=0{g=O
goto d
}
goto dw
dv:jW= *_i32(a,uint32(l1)+104)
jX= *_i32(a,uint32(e)+104)
eA=Fn16021(m,l0,jW,jX,0)
a=m.M
jY=m.ExcPending
if jY!=0{goto a
}
if eA==0{g=O
goto d
}
eB=0
*_i32(a,uint32(i)+12)=eB
*_i32(a,uint32(i)+8)=eB
eC= -1
if eA==eC{g=eC
goto d
}
jZ= *_i32(a,uint32(l1)+104)
j0=Fn15935(m,i+12,jZ)
a=m.M
j1=m.ExcPending
if j1!=0{goto a
}
j2= *_i32(a,uint32(e)+104)
j3=Fn15935(m,i+8,j2)
a=m.M
j4=m.ExcPending
if j4!=0{goto a
}
eD=0
Fn15893(m,l0,1787,0,l1,8611168,j0,j3,eD,eD)
a=m.M
j5=m.ExcPending
if j5!=0{goto a
}
eE= *_i32(a,uint32(i)+12)
if eE!=0{goto dx
}
dy:eF= *_i32(a,uint32(i)+8)
if eF==0{goto g
}
j8= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[j8].(func(*base.Module,int32))(m,eF)
a=m.M
j9=m.ExcPending
if j9!=0{goto a
}
goto g
dx:j6= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[j6].(func(*base.Module,int32))(m,eE)
a=m.M
j7=m.ExcPending
if j7!=0{goto a
}
goto dy
ds:aQ= *_i32(a,uint32(e)+28)
bZ=1
if aQ==0{al=bZ
goto s
}
kf= *_i32(a,uint32(aQ)+16)
if kf==0{al=bZ
goto s
}
eH= *_i32(a,uint32(aQ)+12)
if eH==0{al=bZ
goto s
}
kg= *_i32(a,uint32(eH))
if 2<uint32(kg-6){al=0
goto s
}
kh=Fn16025(m,aQ)
a=m.M
al=kh
s:if al!=0{g=O
goto d
}
goto dt
b1:kn= *_i32(a,uint32(l0)+20)
if eW==kn{G=0
goto h
}
ko= *_i32(a,uint32(l0)+16)
G=ko
goto h
}
func Fn16020(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,i,j,k,l,e,n,o,f,d,p,q,r,g,s int32
var t,u,v,w,b int32
c=0
if l0==c{b=c
goto b
}
h= *_i32(a,uint32(l1))
if h!=1{goto d
}
g= *_i32(a,uint32(l0))
if g==1{b=c
goto b
}
s=int32(*_u8(a,uint32(l0)+50))
if s&64!=0{b=c
goto b
}
switch g-4{case 0:goto e
case 1:goto f
default:b=c
}
b:return b
d:i=Fn15578(m,9716496)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k=Fn15592(m,i,8448835)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
e=Fn15592(m,k,9822789)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l1))
switch o-1{case 0:goto g
case 1:f=1818
goto c
default:}
h:if e==0{b= -1
goto b
}
q= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[q].(func(*base.Module,int32))(m,e)
a=m.M
r=m.ExcPending
if r==0{return-1
}
a:return 0
c:d=0
Fn15894(m,l1,2,f,d,d,e,8686900,d,d,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto h
g:f=3069
goto c
e:v=Fn15949(m,l1,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b=v
goto b
f:t=Fn15950(m,l1,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return t
}
func Fn16021(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,k,l,n,o,p,q,r,s,t,u,h,b,v,w,x int32
var y,z,A,B,C,D,i,e,d,E,F,G,H,I,f,J int32
var K,c,g,L int32
j=m.G0
k=m.G4
if j-k<65536{goto i
}
l=m.G0
m.G0=l-32
if l1==l2{goto c
}
n= *_i32(a,uint32(l1))
if n==1{goto d
}
o=int32(*_u8(a,uint32(l1)+50))
if o&64!=0{goto d
}
p=Fn16020(m,l1,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{c= -1
goto b
}
d:r= *_i32(a,uint32(l2))
if r==1{goto e
}
s=int32(*_u8(a,uint32(l2)+50))
if s&64!=0{goto e
}
t=Fn16020(m,l2,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{c= -1
goto b
}
e:h=3031
if l3&1!=0{c=h
goto b
}
b= *_i32(a,uint32(l1)+64)
if b!=0{goto j
}
k:if l2==b{goto c
}
w= *_i32(a,uint32(b))
if w==1{goto l
}
m:y=Fn16021(m,l0,b,l2,l3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto c
}
n:A= *_i32(a,uint32(l2))
if A!=1{goto f
}
B= *_i32(a,uint32(l2)+88)
if B!=46{goto f
}
C=int32(*_u8(a,uint32(l1)+48))
if C&192!=0{goto c
}
f:D=int32(*_u8(a,uint32(l2)+48))
if D&128==0{goto o
}
i=l2+92
p:e= *_i32(a,uint32(i))
if e==0{goto q
}
d= *_i32(a,uint32(e)+4)
E= *_i32(a,uint32(d))
if E==1{f=d
goto g
}
F=int32(*_u8(a,uint32(d)+50))
if F&64!=0{f=d
goto g
}
G=Fn16020(m,d,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G== -1{c= -1
goto b
}
I= *_i32(a,uint32(e)+4)
f=I
g:J=Fn16021(m,l0,l1,f,l3)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{i=e
goto p
}
c:c=0
b:g=c
h:L=m.G0
m.G0=L+32
return g
i:base.Wasm_trap_unreachable()
for{}
a:return 0
j:v=int32(*_u8(a,uint32(b)+49))
if v&4!=0{c=h
goto b
}
goto k
l:x= *_i32(a,uint32(b)+88)
if x==45{goto n
}
goto m
o:g=3032
goto h
q:g=3032
goto h
}
func Fn16024(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var Y,a5,b,a6,r,t,a7,g,Z,a8,u,a9,v,aa,w,x int32
var ba,bb,bc,bd,be,y,ab,h,bf,z,bg,bh,ac,bi,ad,bj int32
var bk,bl,bm,bn,bo,l,ae,i,bp,A,bq,br,bs,bt,bu,bv int32
var bw,bx,by,bz,bA,af,bB,bC,ag,bD,bE,ah,bF,bG,ai,bH int32
var bI,j,aj,B,C,D,E,ak,bJ,al,n,am,an,F,G,H int32
var ao,bK,ap,o,I,aq,k,bL,J,bM,bN,ar,bO,as,bP,bQ int32
var at,bR,au,av,K,L,bS,N,bT,aw,bU,ax,bV,O,ay,bW int32
var az,bX,bY,bZ,aA,P,b0,b1,b2,b3,b4,aB,b5,b6,aC,b7 int32
var b8,b9,s,aD,p,aE,Q,ca,aF,aG,c,aH,aI,R,cb,aJ int32
var aK,d,aL,cc,cd,ce,aM,cf,cg,ch,aN,aO,ci,cj,S,ck int32
var T,aP,U,cl,cm,aQ,aR,cn,V,co,aS,aT,aU,W,cp,aV int32
var aW,e,aX,cq,cr,cs,aY,ct,cu,X,cv,cw,cx,aZ,cy,cz int32
var a0,a1,f,a2,a3,cA,cB,cC,a4,cD,cE,cF,q int32
Y=0
a5=m.G0
b=a5-16
m.G0=b
if l4==Y{goto r
}
a6= *_i32(a,uint32(l4)+4)
if a6<=0{goto r
}
if l1!=0{goto B
}
r=8908005
C:t=Y
D:a7= *_i32(a,uint32(l4))
g= *_i32(a,uint32(a7+t<<2))
if l5==0{goto p
}
Z= *_i32(a,uint32(l5)+4)
if Z<=0{goto p
}
a8= *_i32(a,uint32(l5))
u= *_i32(a,uint32(g)+12)
a9= *_i32(a,uint32(u)+8)
v=a8
aa=Z
E:w= *_i32(a,uint32(v))
x= *_i32(a,uint32(w)+12)
ba= *_i32(a,uint32(x)+8)
if a9!=ba{goto s
}
bb= *_i32(a,uint32(u)+56)
bc= *_i32(a,uint32(x)+56)
if bb!=bc{goto s
}
bd= *_i32(a,uint32(g)+24)
if bd!=2{goto t
}
be= *_i32(a,uint32(w)+24)
if be!=1{goto t
}
y=0
*_i32(a,uint32(b)+12)=y
ab= *_i32(a,uint32(l2))
switch ab-2{case 0,19,20,21,22:goto F
case 1,7,8,9,10,11,16,17,18:z=y
goto u
case 2,3,12:h=36
goto g
case 4,5,6:goto G
case 13:goto H
case 14:goto I
case 15,23:goto J
case 24:goto K
default:}
if ab!=2000{z=y
goto u
}
K:h=20
g:bf= *_i32(a,uint32(l2+h))
z=bf
u:bg=Fn15935(m,b+12,l3)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
ac=0
Fn16031(m,l0,1788,z,l2,g,8612759,r,bg,ac,ac)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
ad= *_i32(a,uint32(b)+12)
if ad==0{goto f
}
bj= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[bj].(func(*base.Module,int32))(m,ad)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
f:at=t+1
bR= *_i32(a,uint32(l4)+4)
if at<bR{t=at
goto D
}
r:if l5==0{goto v
}
au= *_i32(a,uint32(l5)+4)
if au<=0{goto v
}
if l1!=0{goto L
}
av=8908005
M:K=au
L=0
N:bS= *_i32(a,uint32(l5))
N= *_i32(a,uint32(bS+L<<2))
bT= *_i32(a,uint32(N)+24)
if bT!=1{s=K
goto w
}
if l4==0{goto x
}
aw= *_i32(a,uint32(l4)+4)
if aw<=0{goto x
}
bU= *_i32(a,uint32(l4))
ax= *_i32(a,uint32(N)+12)
bV= *_i32(a,uint32(ax)+8)
O=bU
ay=aw
O:bW= *_i32(a,uint32(O))
az= *_i32(a,uint32(bW)+12)
bX= *_i32(a,uint32(az)+8)
if bV==bX{goto P
}
Q:aA=ay-1
if aA!=0{O=O+4
ay=aA
goto O
}
x:P=0
*_i32(a,uint32(b)+12)=P
*_i32(a,uint32(b)+8)=P
b0=Fn15935(m,b+12,N)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2=Fn15935(m,b+8,l3)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn15893(m,l0,1791,P,l2,8845018,b0,av,b2,0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
aB= *_i32(a,uint32(b)+12)
if aB!=0{goto R
}
S:aC= *_i32(a,uint32(b)+8)
if aC!=0{goto T
}
U:b9= *_i32(a,uint32(l5)+4)
s=b9
w:aD=L+1
if aD<s{K=s
L=aD
goto N
}
v:p=0
if l6==p{q=p
goto k
}
if l7==0{goto V
}
ch= *_i32(a,uint32(l7)+28)
if ch!=0{goto q
}
aN= *_i32(a,uint32(l6)+36)
if aN==0{goto y
}
aO= *_i32(a,uint32(l7)+36)
if aO==0{goto y
}
ci= *_i32(a,uint32(aN)+4)
cj= *_i32(a,uint32(aO)+4)
if ci==cj{goto q
}
y:S= *_i32(a,uint32(l6)+32)
if S==0{goto l
}
ck= *_i32(a,uint32(l7)+32)
if ck!=0{goto W
}
aR= *_i32(a,uint32(l7)+36)
if aR==0{goto l
}
cn= *_i32(a,uint32(aR)+4)
V=S
X:co= *_i32(a,uint32(V)+4)
if co==cn{goto l
}
aS= *_i32(a,uint32(V))
if aS!=0{V=aS
goto X
}
q:X= *_i32(a,uint32(l3))
if X==1{goto Y
}
cy= *_i32(a,uint32(l6)+24)
cz= *_i32(a,uint32(l7)+24)
if cz<=cy{q=p
goto k
}
*_i32(a,uint32(b)+12)=0
if l1!=0{goto Z
}
a0=8908005
aa:switch X-1{case 0,3:a1=8718872
goto ab
case 1:goto ac
case 2,8,9,10,11,12,18,19,20:goto ad
case 4:goto ae
case 5:goto af
case 6:goto ag
case 7:goto ah
case 13:goto ai
case 14:goto aj
case 15:goto ak
case 16:goto al
case 17:goto am
case 21:goto an
case 22:goto ao
case 23:goto ap
case 24:goto aq
case 25:goto ar
default:}
switch X-2000{case 0:goto as
case 1:goto at
default:}
ad:a1=8486425
ab:f=a1
b:a2=a0
a3=f
au:cA=Fn15945(m,b+12,l3)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
Fn15893(m,l0,1799,0,l3,9564870,a2,a3,cA,0)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
a4= *_i32(a,uint32(b)+12)
if a4==0{goto j
}
cD= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[cD].(func(*base.Module,int32))(m,a4)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
j:cF= *_i32(a,uint32(l0)+16)
q=cF
k:m.G0=b+16
return q
B:r=9055383
goto C
p:if l7==0{goto m
}
bH= *_i32(a,uint32(l7)+28)
if bH!=0{goto f
}
bI= *_i32(a,uint32(g)+12)
j= *_i32(a,uint32(bI)+56)
aj= *_i32(a,uint32(l7)+32)
if aj!=0{goto av
}
if j==0{goto m
}
an= *_i32(a,uint32(l7)+36)
if an==0{goto m
}
F= *_i32(a,uint32(an)+4)
if F==j{goto aw
}
if F==0{goto ax
}
if j==0{goto ay
}
G=F
H=j
az:ao=int32(*_u8(a,uint32(G)))
bK=int32(*_u8(a,uint32(H)))
if ao!=bK{goto aA
}
ap=1
if ao!=0{G=G+ap
H=H+ap
goto az
}
o=1
n:if o==0{goto f
}
m:I=0
*_i32(a,uint32(b)+12)=I
aq= *_i32(a,uint32(l2))
switch aq-2{case 0,19,20,21,22:goto aB
case 1,7,8,9,10,11,16,17,18:J=I
goto z
case 2,3,12:k=36
goto h
case 4,5,6:goto aC
case 13:goto aD
case 14:goto aE
case 15,23:goto aF
case 24:goto aG
default:}
if aq!=2000{J=I
goto z
}
aG:k=20
h:bL= *_i32(a,uint32(l2+k))
J=bL
z:bM=Fn15935(m,b+12,l3)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
ar=0
Fn16031(m,l0,1790,J,l2,g,8612559,r,bM,ar,ar)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
as= *_i32(a,uint32(b)+12)
if as==0{goto f
}
bP= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[bP].(func(*base.Module,int32))(m,as)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto f
s:ai=aa-1
if ai!=0{v=v+4
aa=ai
goto E
}
goto p
t:bl= *_i32(a,uint32(u)+48)
bm= *_i32(a,uint32(x)+48)
bn=Fn16021(m,l0,bl,bm,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{goto f
}
l=0
*_i32(a,uint32(b)+12)=l
*_i32(a,uint32(b)+8)=l
*_i32(a,uint32(b)+4)=l
ae= *_i32(a,uint32(l2))
switch ae-2{case 0,19,20,21,22:goto aH
case 1,7,8,9,10,11,16,17,18:A=l
goto A
case 2,3,12:i=36
goto i
case 4,5,6:goto aI
case 13:goto aJ
case 14:goto aK
case 15,23:goto aL
case 24:goto aM
default:}
if ae!=2000{A=l
goto A
}
aM:i=20
i:bp= *_i32(a,uint32(l2+i))
A=bp
A:bq= *_i32(a,uint32(g)+12)
br= *_i32(a,uint32(bq)+48)
bs=Fn15935(m,b+12,br)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(w)+12)
bv= *_i32(a,uint32(bu)+48)
bw=Fn15935(m,b+8,bv)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by=Fn15935(m,b+4,l3)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn16031(m,l0,1789,A,l2,g,8612637,bs,bw,r,by)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
af= *_i32(a,uint32(b)+12)
if af!=0{goto aN
}
aO:ag= *_i32(a,uint32(b)+8)
if ag!=0{goto aP
}
aQ:ah= *_i32(a,uint32(b)+4)
if ah==0{goto f
}
bF= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[bF].(func(*base.Module,int32))(m,ah)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto f
I:h=32
goto g
G:h=16
goto g
J:h=24
goto g
F:h=12
goto g
H:h=52
goto g
a:return 0
aK:i=32
goto i
aI:i=16
goto i
aL:i=24
goto i
aH:i=12
goto i
aJ:i=52
goto i
aN:bB= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[bB].(func(*base.Module,int32))(m,af)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto aO
aP:bD= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[bD].(func(*base.Module,int32))(m,ag)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto aQ
av:B=aj
aR:C= *_i32(a,uint32(B)+4)
if C==j{goto aS
}
if C==0{goto aT
}
if j==0{goto aU
}
D=C
E=j
aV:ak=int32(*_u8(a,uint32(D)))
bJ=int32(*_u8(a,uint32(E)))
if ak!=bJ{goto aW
}
al=1
if ak!=0{D=D+al
E=E+al
goto aV
}
n=1
o:if n!=0{goto f
}
am= *_i32(a,uint32(B))
if am!=0{B=am
goto aR
}
goto m
aS:n=1
goto o
aT:n=0
goto o
aU:n=0
goto o
aW:n=0
goto o
aw:o=1
goto n
ax:o=0
goto n
ay:o=0
goto n
aA:o=0
goto n
aE:k=32
goto h
aC:k=16
goto h
aF:k=24
goto h
aB:k=12
goto h
aD:k=52
goto h
L:av=9055383
goto M
P:bY= *_i32(a,uint32(az)+56)
bZ= *_i32(a,uint32(ax)+56)
if bY==bZ{s=K
goto w
}
goto Q
R:b5= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[b5].(func(*base.Module,int32))(m,aB)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto S
T:b7= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[b7].(func(*base.Module,int32))(m,aC)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto U
V:aE=0
*_i32(a,uint32(b)+12)=aE
Q= *_i32(a,uint32(l2))
if Q==1{goto aX
}
switch Q-1{case 0,3:aG=8718872
goto aY
case 1:goto aZ
case 2,8,9,10,11,12,18,19,20:goto a0
case 4:goto a1
case 5:goto a2
case 6:goto a3
case 7:goto a4
case 13:goto a5
case 14:goto a6
case 15:goto a7
case 16:goto a8
case 17:goto a9
case 21:goto ba
case 22:goto bb
case 23:goto bc
case 24:goto bd
case 25:goto be
default:}
switch Q-2000{case 0:goto bf
case 1:goto bg
default:}
a0:aG=8486425
aY:c=aG
c:aH=c
bh:if l1!=0{goto bi
}
aI=8908005
bj:R= *_i32(a,uint32(l3))
if R==1{goto bk
}
switch R-1{case 0,3:aK=8718872
goto bl
case 1:goto bm
case 2,8,9,10,11,12,18,19,20:goto bn
case 4:goto bo
case 5:goto bp
case 6:goto bq
case 7:goto br
case 13:goto bs
case 14:goto bt
case 15:goto bu
case 16:goto bv
case 17:goto bw
case 21:goto bx
case 22:goto by
case 23:goto bz
case 24:goto bA
case 25:goto bB
default:}
switch R-2000{case 0:goto bC
case 1:goto bD
default:}
bn:aK=8486425
bl:d=aK
d:aL=d
bE:cc=Fn15945(m,b+12,l3)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
Fn15893(m,l0,1797,aE,l2,8927451,aH,aI,aL,cc)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
aM= *_i32(a,uint32(b)+12)
if aM==0{goto j
}
cf= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[cf].(func(*base.Module,int32))(m,aM)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
goto j
aX:ca= *_i32(a,uint32(l2)+88)
if ca==45{goto bF
}
aF=8718872
bG:aH=aF
goto bh
bF:aF=8718586
goto bG
bg:c=8719903
goto c
bf:c=8990488
goto c
aZ:c=9512072
goto c
bc:c=8480609
goto c
bb:c=8480585
goto c
ba:c=8480636
goto c
bd:c=8949671
goto c
a4:c=9526375
goto c
a3:c=9530713
goto c
a2:c=9530657
goto c
a9:c=8731458
goto c
a7:c=8718477
goto c
a8:c=8718454
goto c
a6:c=8731494
goto c
be:c=8901933
goto c
a5:c=8731438
goto c
a1:c=8718586
goto c
bi:aI=9055383
goto bj
bk:cb= *_i32(a,uint32(l3)+88)
if cb==45{goto bH
}
aJ=8718872
bI:aL=aJ
goto bE
bH:aJ=8718586
goto bI
bD:d=8719903
goto d
bC:d=8990488
goto d
bm:d=9512072
goto d
bz:d=8480609
goto d
by:d=8480585
goto d
bx:d=8480636
goto d
bA:d=8949671
goto d
br:d=9526375
goto d
bq:d=9530713
goto d
bp:d=9530657
goto d
bw:d=8731458
goto d
bu:d=8718477
goto d
bv:d=8718454
goto d
bt:d=8731494
goto d
bB:d=8901933
goto d
bs:d=8731438
goto d
bo:d=8718586
goto d
l:aT=0
*_i32(a,uint32(b)+12)=aT
if l1!=0{goto bJ
}
aU=8908005
bK:W= *_i32(a,uint32(l3))
if W==1{goto bL
}
switch W-1{case 0,3:aW=8718872
goto bM
case 1:goto bN
case 2,8,9,10,11,12,18,19,20:goto bO
case 4:goto bP
case 5:goto bQ
case 6:goto bR
case 7:goto bS
case 13:goto bT
case 14:goto bU
case 15:goto bV
case 16:goto bW
case 17:goto bX
case 21:goto bY
case 22:goto bZ
case 23:goto b0
case 24:goto b1
case 25:goto b2
default:}
switch W-2000{case 0:goto b3
case 1:goto b4
default:}
bO:aW=8486425
bM:e=aW
e:aX=e
b5:cq=Fn15945(m,b+12,l3)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
Fn15893(m,l0,1798,aT,l2,9564960,aU,aX,cq,0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
aY= *_i32(a,uint32(b)+12)
if aY==0{goto j
}
ct= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[ct].(func(*base.Module,int32))(m,aY)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto j
W:T=S
b6:aP=l7+32
b7:U= *_i32(a,uint32(aP))
if U==0{goto l
}
cl= *_i32(a,uint32(T)+4)
cm= *_i32(a,uint32(U)+4)
if cl!=cm{aP=U
goto b7
}
aQ= *_i32(a,uint32(T))
if aQ!=0{T=aQ
goto b6
}
goto q
bJ:aU=9055383
goto bK
bL:cp= *_i32(a,uint32(l3)+88)
if cp==45{goto b8
}
aV=8718872
b9:aX=aV
goto b5
b8:aV=8718586
goto b9
b4:e=8719903
goto e
b3:e=8990488
goto e
bN:e=9512072
goto e
b0:e=8480609
goto e
bZ:e=8480585
goto e
bY:e=8480636
goto e
b1:e=8949671
goto e
bS:e=9526375
goto e
bR:e=9530713
goto e
bQ:e=9530657
goto e
bX:e=8731458
goto e
bV:e=8718477
goto e
bW:e=8718454
goto e
bU:e=8731494
goto e
b2:e=8901933
goto e
bT:e=8731438
goto e
bP:e=8718586
goto e
Y:cv= *_i32(a,uint32(l3)+88)
if cv==45{q=p
goto k
}
cw= *_i32(a,uint32(l6)+24)
cx= *_i32(a,uint32(l7)+24)
if cx<=cw{q=p
goto k
}
*_i32(a,uint32(b)+12)=0
if l1!=0{goto ca
}
aZ=8908005
cb:a2=aZ
a3=8718872
goto au
ca:aZ=9055383
goto cb
Z:a0=9055383
goto aa
at:f=8719903
goto b
as:f=8990488
goto b
ac:f=9512072
goto b
ap:f=8480609
goto b
ao:f=8480585
goto b
an:f=8480636
goto b
aq:f=8949671
goto b
ah:f=9526375
goto b
ag:f=9530713
goto b
af:f=9530657
goto b
am:f=8731458
goto b
ak:f=8718477
goto b
al:f=8718454
goto b
aj:f=8731494
goto b
ar:f=8901933
goto b
ai:f=8731438
goto b
ae:f=8718586
goto b
}
func Fn16249(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aj,o,h,t,e,z,ak,u,d,i,al,am,an,A,ao,B int32
var ap,j,aq,C,ar,v,D,E,F,G,as,H,at,au,k,I int32
var av,aw,ax,ay,az,J,aA,aB,aC,p,K,L,N,aD,O,P int32
var Q,aE,aF,w,aG,q,R,S,T,aH,U,V,W,X,c,aI int32
var aJ,f,aK,aL,aM,aN,Y,aO,Z,aP,g,r,l,aQ,aa,aR int32
var x,ab,ac,ad,ae,aS,n,s,y,aT,aU,b int32
var aV,af,ag,aW,ah,ai float64
_,_,_=ax,aA,aE
aj=m.G0
o=aj-16
m.G0=o
h= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(h)+204)
e=l1
i:if t!=0{goto j
}
k:u= *_i32(a,uint32(e))
if u!=17{goto l
}
H= *_i32(a,uint32(e)+4)
if H== -1{goto m
}
at= *_i32(a,uint32(l0)+32)
au= *_i32(a,uint32(at)+8)
e=au+H*40
goto i
a:m.G0=o+16
return b
g:aI= *_i32(a,uint32(c))
if aI==2{goto n
}
if l2!=0{goto o
}
l=0
if c==l{n=l
goto c
}
aQ= *_i32(a,uint32(c))
switch aQ-1{case 0,8:goto p
case 1:goto q
case 2:goto r
case 3:goto s
default:n=l
}
c:s=n
e:y=s
h:aT= *_i32(a,uint32(l0)+12)
Fn16146(m,aT,c)
a=m.M
aU=m.ExcPending
if aU!=0{goto d
}
b=y
goto a
t:aE=Fn16250(m,l0,e)
a=m.M
aF=m.ExcPending
if aF!=0{goto d
}
w= -1
aG= *_i32(a,uint32(l0)+8)
if aG!=0{b=w
goto a
}
q= *_i32(a,uint32(l0)+20)
if q<=0{b=w
goto a
}
R=1
S=q-R
*_i32(a,uint32(l0)+20)=S
T= *_i32(a,uint32(l0)+28)
if q!=R{goto u
}
U=0
v: *_i32(a,uint32(l0)+16)=U
V=T+S<<2
W= *_i32(a,uint32(V))
X=0
*_i32(a,uint32(V))=X
if W==X{b=w
goto a
}
c=W
goto g
w:k= -1
I= *_i32(a,uint32(e)+4)
if I==k{goto x
}
av= *_i32(a,uint32(l0)+32)
aw= *_i32(a,uint32(av)+8)
ax=Fn16250(m,l0,aw+I*40)
a=m.M
ay=m.ExcPending
if ay!=0{goto d
}
az= *_i32(a,uint32(l0)+8)
if az!=0{b=k
goto a
}
J=0
aA=Fn16263(m,l0,e,J,J,1)
a=m.M
aB=m.ExcPending
if aB!=0{goto d
}
aC= *_i32(a,uint32(l0)+8)
if aC!=0{b=k
goto a
}
p= *_i32(a,uint32(l0)+20)
if p<=0{b=k
goto a
}
K=1
L=p-K
*_i32(a,uint32(l0)+20)=L
N= *_i32(a,uint32(l0)+28)
if p!=K{goto y
}
O=0
z: *_i32(a,uint32(l0)+16)=O
P=N+L<<2
Q= *_i32(a,uint32(P))
*_i32(a,uint32(P))=0
if Q!=0{c=Q
goto g
}
b=k
goto a
j:z= *_i32(a,uint32(h)+208)
if!(uint32(t-1)<uint32(z)){*_i32(a,uint32(h)+208)=z+1
goto k
}
*_i32(a,uint32(h)+208)=t
*_i32(a,uint32(o))=9074634
Fn16140(m,l0,25,9742251,o)
a=m.M
ak=m.ExcPending
if ak==0{b=0
goto a
}
d:return 0
l:switch u{case 0:b=u
goto a
default:goto t
case 10:goto w
case 11:}
d= *_i32(a,uint32(e)+24)
if l2!=0{goto A
}
j=0
if d==j{b=j
goto a
}
aq= *_i32(a,uint32(d))
switch aq-1{case 0,8:goto B
case 1:goto C
case 2:goto D
case 3:goto E
default:b=j
goto a
}
A:i=0
if d==i{b=i
goto a
}
al= *_i32(a,uint32(d))
switch al-1{case 0,8:goto F
case 1:goto G
case 2:goto H
case 3:default:b=i
goto a
}
B= *_i32(a,uint32(d)+24)
if B==0{b=i
goto a
}
ap=int32(*_u8(a,uint32(B)))
b=base.B2i32(ap!=0)
goto a
F:A= *_i32(a,uint32(d)+4)
if A==0{b=i
goto a
}
ao= *_i32(a,uint32(A))
b=base.B2i32(ao!=0)
goto a
H:aV= *_f64(a,uint32(d)+16)
an= *_i32(a,uint32(h)+72)
b=base.F64_eq(aV,base.F64_convert_i32_s(an))
goto a
G:am= *_i32(a,uint32(d)+8)
b=am
goto a
C:as= *_i32(a,uint32(d)+8)
b=as
goto a
D:af= *_f64(a,uint32(d)+16)
ag=float64(0)
b=base.F64_gt(af,ag)|base.F64_lt(af,ag)
goto a
E:v= *_i32(a,uint32(d)+24)
if v==0{b=j
goto a
}
if v==0{goto I
}
D=Fn37997(m,v)
a=m.M
E=0
if E<D{goto J
}
F=E
K:G=F
L:b=base.B2i32(G!=0)
goto a
B:C= *_i32(a,uint32(d)+4)
if C==0{b=j
goto a
}
ar= *_i32(a,uint32(C))
b=base.B2i32(ar!=0)
goto a
I:G=0
goto L
J:F=D
goto K
m:b=0
goto a
x:b=0
goto a
y:aD= *_i32(a,uint32(N+p<<2-8))
O=aD
goto z
u:aH= *_i32(a,uint32(T+q<<2-8))
U=aH
goto v
n:aJ= *_i32(a,uint32(c)+8)
y=aJ
goto h
o:f=0
if l0==f{g=f
goto b
}
if c==0{g=f
goto b
}
aK= *_i32(a,uint32(c))
switch aK-1{case 0,8:goto M
case 1:goto N
case 2:goto O
case 3:goto P
default:g=f
}
b:r=g
f:y=r
goto h
P:Z= *_i32(a,uint32(c)+24)
if Z==0{g=f
goto b
}
aP=int32(*_u8(a,uint32(Z)))
g=base.B2i32(aP!=0)
goto b
M:Y= *_i32(a,uint32(c)+4)
if Y==0{g=f
goto b
}
aO= *_i32(a,uint32(Y))
r=base.B2i32(aO!=0)
goto f
O:aW= *_f64(a,uint32(c)+16)
aM= *_i32(a,uint32(l0)+12)
aN= *_i32(a,uint32(aM)+72)
r=base.F64_eq(aW,base.F64_convert_i32_s(aN))
goto f
N:aL= *_i32(a,uint32(c)+8)
r=aL
goto f
q:aS= *_i32(a,uint32(c)+8)
n=aS
goto c
r:ah= *_f64(a,uint32(c)+16)
ai=float64(0)
s=base.F64_gt(ah,ai)|base.F64_lt(ah,ai)
goto e
s:x= *_i32(a,uint32(c)+24)
if x==0{n=l
goto c
}
if x==0{goto Q
}
ab=Fn37997(m,x)
a=m.M
ac=0
if ac<ab{goto R
}
ad=ac
S:ae=ad
T:s=base.B2i32(ae!=0)
goto e
p:aa= *_i32(a,uint32(c)+4)
if aa==0{n=l
goto c
}
aR= *_i32(a,uint32(aa))
s=base.B2i32(aR!=0)
goto e
Q:ae=0
goto T
R:ad=ab
goto S
}
func Fn16250(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,f3,f4,f5,c,f6,B,a2,cG,f7,cH,f8,e,cI,f9,ga int32
var a3,gb,gc,gd,cJ,ge,an,cK,cL,cM,gf,cN,cO,gg,ao,gh int32
var gi,gj,gk,cP,gl,gm,gn,a4,gp,gq,gr,gs,gt,gu,a5,gv int32
var gw,gx,cQ,gy,ap,cR,cS,cT,gz,cU,cV,gA,aq,gB,gC,gD int32
var gE,cW,gF,gG,gH,a6,gI,gJ,gK,gL,gM,gN,gO,gP,gQ,gR int32
var gS,gT,gU,gV,gW,gX,ar,cX,V,cY,as,a7,cZ,c0,gY,a8 int32
var gZ,c1,c2,c3,q,c4,g0,c5,c6,j,c7,c8,c9,a9,g1,g2 int32
var g3,ba,bb,t,u,bc,g4,g5,da,g6,db,g7,g8,g9,ha,hb int32
var hc,W,hd,he,hf,hg,hh,hi,C,hj,at,bd,X,dc,au,be int32
var dd,de,hk,bf,hl,df,dg,dh,r,di,hm,dj,dk,k,dl,dm int32
var dn,bg,hn,ho,hp,bh,bi,v,w,bj,hq,hr,do,hs,dp,ht int32
var hu,hv,hw,hx,hy,Y,hz,hA,hB,hC,hD,hE,D,dq,hF,hG int32
var hH,hI,hJ,hK,hL,hM,hN,hO,hP,hQ,hR,hS,hT,hU,hV,hW int32
var hX,hY,hZ,h0,dr,h1,h2,ds,h3,h4,h5,h6,x,h7,h8,E int32
var av,dt,du,dv,h9,dw,dx,bk,ia,ib,ic,id,bl,ie,ig,bm int32
var ih,ii,bn,ij,aw,ik,bo,il,im,bp,in,io,bq,dy,ip,iq int32
var dz,ir,is,it,iu,iv,iw,ix,iy,iz,iA,iB,iC,ax,iD,iE int32
var F,ay,dA,dB,dC,iF,dD,dE,br,iG,iH,iI,iJ,bs,iK,iL int32
var bt,iM,iN,bu,iO,G,az,dF,dG,dH,iP,dI,dJ,bv,iQ,iR int32
var iS,iT,bw,iU,iV,bx,iW,iX,by,iY,H,aA,dK,dL,dM,iZ int32
var dN,dO,bz,i0,i1,i2,i3,bA,i4,i5,bB,i6,i7,bC,dP,bD int32
var dQ,dR,dS,dT,bE,aB,dU,dV,dW,bF,aC,dX,dY,bG,dZ,d0 int32
var aD,i8,i9,ja,jb,jc,jd,je,jf,jg,d1,jh,aE,Z,d2,aF int32
var aG,d3,d4,ji,bH,jj,d5,bI,l,jk,d6,d7,n,d8,jl,jm int32
var I,J,jn,jo,jp,jq,jr,d9,js,jt,ea,ju,jv,jw,eb,jx int32
var jy,jz,jA,jB,jC,jD,bJ,jE,jF,ec,jG,jH,jI,jJ,jK,jL int32
var ed,jM,jN,jO,jP,ee,jQ,jR,jS,jT,bK,jU,jV,jW,jX,jY int32
var jZ,ef,j0,j1,j2,bL,i,aa,K,eg,j3,j4,j5,ab,ac,j6 int32
var aH,j7,eh,ei,ej,ek,bM,el,em,en,bN,eo,ep,eq,er,es int32
var bO,et,eu,bP,bQ,bR,ev,j8,j9,ka,ad,kb,kc,aI,bS,kd int32
var ke,kf,aJ,kg,kh,ew,aK,ex,ey,ki,ez,kj,kk,kl,bT,eA int32
var km,kn,aL,ko,kp,kq,y,kr,ks,L,eB,aM,eC,kt,eD,ku int32
var eE,eF,ae,aN,kv,aO,kw,eG,eH,eI,eJ,bU,eK,eL,eM,bV int32
var eN,eO,eP,eQ,aP,bW,eR,bX,eS,eT,eU,bY,eV,eW,bZ,b0 int32
var b1,eX,eY,b2,b3,b4,eZ,kx,ky,kz,af,kA,kB,b5,aQ,kC int32
var kD,b6,e0,kE,e1,kF,kG,kH,b7,b8,aR,kI,kJ,b9,e2,kK int32
var e3,kL,e4,kM,s,ag,kN,e5,kO,kP,kQ,aS,kR,kS,e6,aT int32
var e7,e8,kT,e9,kU,kV,kW,ca,fa,kX,kY,aU,kZ,k0,k1,aV int32
var k2,k3,k4,k5,fb,k6,k7,cb,cc,k8,fc,fd,fe,cd,k9,la int32
var lb,lc,ld,le,ff,lf,lg,lh,li,o,ce,fg,fh,fi,lj,fj int32
var lk,cf,ll,N,lm,ln,ah,cg,lo,z,lp,fk,ai,ch,fl,lq int32
var O,lr,fm,ls,fn,lt,lu,fo,lv,lw,lx,ly,lz,P,fp,ci int32
var lA,fq,lB,fr,aW,lC,lD,lE,aX,fs,cj,ck,ft,lF,fu,aY int32
var cl,lG,A,lH,lI,Q,cm,lJ,aZ,lK,lL,lM,p,lN,lO,lP int32
var aj,lQ,fv,fw,lR,lS,cn,fx,fy,fz,lT,fA,fB,fC,co,fD int32
var lU,lV,lW,fE,lX,lY,lZ,l2,l3,l4,R,a0,fF,fG,fH,l5 int32
var fI,fJ,cp,l6,l7,l8,l9,cq,ma,mb,cr,mc,md,cs,S,ct int32
var me,cu,fK,mf,mg,g,h,cv,fL,mh,mi,mj,mk,cw,fM,ml int32
var mm,mn,mo,fN,mp,mq,mr,ms,mt,b,fO,mu,d int32
var mv,mw,mx,my,mz,mA,mB,mC,mD,ak,mE,T,fP,fQ,al,fR float64
var mF,mG,mH float64
var am,cx,U,fS,fT,fU,fV,cy,fW,fX,fY,cz,cA,cB,fZ,f0 int64
var cC,cD,a1,cE,f1,cF,f2,mI,mJ,mK int64
f=0
f3=m.G0
f4=m.G4
if f3-f4<65536{goto ap
}
f5=m.G0
c=f5-240
m.G0=c
f6= *_i32(a,uint32(l0)+8)
if f6!=0{d=f
goto c
}
B= *_i32(a,uint32(l0)+12)
a2= *_i32(a,uint32(B)+204)
if a2!=0{goto aq
}
ar:cH= *_i32(a,uint32(B)+212)
if 5000<=cH{goto as
}
*_i32(a,uint32(B)+212)=cH+1
e= *_i32(a,uint32(l0)+32)
cI= *_i32(a,uint32(l1))
switch cI{case 0:b=cI
goto b
case 1:goto at
case 2:goto au
case 3:goto av
case 4:goto aw
case 5:goto ax
case 6:goto ay
case 7:goto az
case 8:goto aA
case 9:goto aB
case 10:goto aC
case 11:goto aD
case 12:goto aE
case 13:goto aF
case 14:goto aG
case 15,16:goto aH
case 17:goto aI
default:}
*_i32(a,uint32(c)+16)=9007568
Fn16140(m,l0,10,9742251,c+16)
a=m.M
l3=m.ExcPending
if l3!=0{goto a
}
d=0
c:m.G0=c+240
return d
ap:base.Wasm_trap_unreachable()
for{}
aq:cG= *_i32(a,uint32(B)+208)
if!(uint32(a2-1)<uint32(cG)){*_i32(a,uint32(B)+208)=cG+1
goto ar
}
*_i32(a,uint32(B)+208)=a2
*_i32(a,uint32(c)+224)=9074634
Fn16140(m,l0,25,9742251,c+224)
a=m.M
f7=m.ExcPending
if f7==0{d=0
goto c
}
a:return 0
as: *_i32(a,uint32(c))=9074659
Fn16140(m,l0,26,9742251,c)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
d=0
goto c
b:fO= *_i32(a,uint32(l0)+12)
mu= *_i32(a,uint32(fO)+212)
*_i32(a,uint32(fO)+212)=mu-1
d=b
goto c
z:d=0
goto c
A:fM= *_i32(a,uint32(l1)+8)
if fM!= -1{goto aJ
}
fN=cw
aK:mp= *_i32(a,uint32(l0)+12)
mq= *_i32(a,uint32(mp)+4)
mr=Fn16207(m,l0,mq)
a=m.M
ms=m.ExcPending
if ms!=0{goto a
}
Fn16145(m,l0,mr)
a=m.M
mt=m.ExcPending
if mt!=0{goto a
}
b=fN
goto b
B:d=0
goto c
C:fL= *_i32(a,uint32(l1)+8)
if fL== -1{b=cv
goto b
}
mh= *_i32(a,uint32(e)+8)
mi=Fn16250(m,l0,mh+fL*40)
a=m.M
mj=m.ExcPending
if mj!=0{goto a
}
mk= *_i32(a,uint32(l0)+8)
if mk!=0{goto B
}
b=mi+cv
goto b
d:if g==2{b=h
goto b
}
d=0
goto c
D:ct= *_i32(a,uint32(l0)+16)
if ct==0{b=S
goto b
}
me= *_i32(a,uint32(ct))
if me!=1{b=S
goto b
}
cu= *_i32(a,uint32(ct)+4)
if cu==0{b=S
goto b
}
fK= *_i32(a,uint32(cu))
if fK<2{b=S
goto b
}
mf= *_i32(a,uint32(cu)+8)
Fn16135(m,mf,fK)
a=m.M
mg=m.ExcPending
if mg!=0{goto a
}
b=S
goto b
aL:l4=m.G0
R=l4-32
m.G0=R
if l0==0{goto E
}
a0= *_i32(a,uint32(l0)+20)
if a0<=0{goto E
}
fF=1
fG=a0-fF
*_i32(a,uint32(l0)+20)=fG
fH= *_i32(a,uint32(l0)+28)
if a0!=fF{goto aM
}
fI=0
aN: *_i32(a,uint32(l0)+16)=fI
fJ=fH+fG<<2
cp= *_i32(a,uint32(fJ))
*_i32(a,uint32(fJ))=0
if cp!=0{goto aO
}
E: *_i32(a,uint32(R))=9007568
Fn16140(m,l0,10,9742251,R)
a=m.M
l6=m.ExcPending
if l6!=0{goto a
}
F:m.G0=R+32
b=x
goto b
aI:fE= *_i32(a,uint32(l1)+4)
if fE== -1{goto aP
}
lX= *_i32(a,uint32(e)+8)
lY=Fn16250(m,l0,lX+fE*40)
a=m.M
lZ=m.ExcPending
if lZ!=0{goto a
}
l2= *_i32(a,uint32(l0)+8)
if l2==0{S=lY
goto D
}
d=0
goto c
aH:o= *_i32(a,uint32(l1)+4)
if o== -1{aj=0
goto p
}
ce= *_i32(a,uint32(l1)+8)
if ce== -1{p=o
goto e
}
fg= *_i32(a,uint32(e)+8)
fh=o*40
fi=fg+fh
lj= *_i32(a,uint32(fi))
if lj&-2!=16{goto f
}
fj=fg+ce*40
lk= *_i32(a,uint32(fj))
if lk!=11{goto f
}
cf= *_i32(a,uint32(fj)+24)
if cf==0{goto f
}
ll= *_i32(a,uint32(cf))
if ll!=3{goto f
}
mF= *_f64(a,uint32(cf)+16)
if base.F64_ne(mF,float64(1))!=0{goto f
}
*_i32(a,uint32(c)+236)=0
N=Fn16264(m,l0,fi,c+236)
a=m.M
lm=m.ExcPending
if lm!=0{goto a
}
ln= *_i32(a,uint32(l0)+8)
if ln!=0{g=1
h=N
goto d
}
ah=2
cg= *_i32(a,uint32(l0)+16)
if cg==0{g=ah
h=N
goto d
}
lo= *_i32(a,uint32(cg))
if lo!=1{g=ah
h=N
goto d
}
z= *_i32(a,uint32(cg)+4)
if z==0{g=ah
h=N
goto d
}
lp= *_i32(a,uint32(z))
if lp<2{g=ah
h=N
goto d
}
if z==0{goto G
}
fk= *_i32(a,uint32(z))
if fk<=1{goto G
}
ai=fk
ch=4
fl=1
aQ:lq= *_i32(a,uint32(z)+8)
O= *_i32(a,uint32(lq+ch))
if O==0{P=ai
goto j
}
lr= *_i32(a,uint32(O)+4)
if lr!=18{P=ai
goto j
}
fm= *_i32(a,uint32(O))
if fm==0{P=ai
goto j
}
ls= *_i32(a,uint32(fm)+4)
if ls==18{P=ai
goto j
}
fn= *_i32(a,uint32(O)+8)
if fn!=0{goto aR
}
aS:fo= *_i32(a,uint32(O)+12)
if fo!=0{goto aT
}
aU:lx= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[lx].(func(*base.Module,int32))(m,O)
a=m.M
ly=m.ExcPending
if ly!=0{goto a
}
lz= *_i32(a,uint32(z))
P=lz
j:fp=fl+1
if fp<P{ai=P
ch=ch+4
fl=fp
goto aQ
}
*_i32(a,uint32(z))=1
G:g=ah
h=N
goto d
aG:ff= *_i32(a,uint32(l1)+4)
if ff== -1{goto aV
}
lf= *_i32(a,uint32(e)+8)
lg=Fn16250(m,l0,lf+ff*40)
a=m.M
lh=m.ExcPending
if lh!=0{goto a
}
li= *_i32(a,uint32(l0)+8)
if li==0{cv=lg
goto C
}
goto B
aF:b6= *_i32(a,uint32(l0)+20)
e0= *_i32(a,uint32(l1)+4)
if e0== -1{goto aW
}
kE= *_i32(a,uint32(e)+8)
e1=Fn16250(m,l0,kE+e0*40)
a=m.M
kF=m.ExcPending
if kF!=0{goto a
}
kG= *_i32(a,uint32(l0)+8)
if kG!=0{b=e1
goto b
}
kH= *_i32(a,uint32(l0)+20)
b7=e1
b8=kH
aX:aR= *_i32(a,uint32(l1)+12)
if aR+b6<=b8{goto aY
}
*_i32(a,uint32(c)+112)=9007568
Fn16140(m,l0,10,9742251,c+112)
a=m.M
kJ=m.ExcPending
if kJ!=0{goto a
}
d=0
goto c
aE:ef= *_i32(a,uint32(l1)+4)
if ef== -1{goto aZ
}
j0= *_i32(a,uint32(e)+8)
j1=Fn16250(m,l0,j0+ef*40)
a=m.M
j2=m.ExcPending
if j2!=0{goto a
}
bL=j1
a0:i= *_i32(a,uint32(l0)+12)
aa= *_i32(a,uint32(l1)+28)
if aa==0{goto a1
}
aJ=0
if i==aJ{aL=aJ
goto q
}
if aa==0{aL=aJ
goto q
}
kg=Fn15581(m,aa,8792038)
a=m.M
if kg!=0{aL=8994066
goto q
}
kh= *_i32(a,uint32(i)+56)
if kh==0{goto H
}
ew= *_i32(a,uint32(i)+60)
if ew<=0{goto H
}
aK=0
ex=ew
ey=aJ
a2:ki= *_i32(a,uint32(i)+56)
ez= *_i32(a,uint32(ki+aK))
if ez!=0{goto a3
}
bT=ex
a4:eA=ey+1
if eA<bT{aK=aK+4
ex=bT
ey=eA
goto a2
}
H:km= *_i32(a,uint32(i)+88)
kn=Fn15177(m,km,aa)
a=m.M
aL=kn
q:y=aL
a5:if y==0{goto a6
}
L= *_i32(a,uint32(l1)+24)
eB=0
aM= *_i32(a,uint32(l0)+12)
if aM==eB{aQ=eB
goto I
}
eC= *_i32(a,uint32(aM)+92)
if eC!=0{goto a7
}
a8:eE=0
if L==eE{aQ=eE
goto I
}
eF=0
ae= *_i32(a,uint32(aM)+16)
if ae==eF{b5=eF
goto J
}
aN=0
kv=m.G0
aO=kv-16
m.G0=aO
if ae==aN{af=aN
goto k
}
if L==0{af=aN
goto k
}
kw= *_i32(a,uint32(ae)+4)
if kw==0{af=aN
goto k
}
eG= *_i32(a,uint32(ae)+16)
eH=base.I32_rotl(eG,int32(15))
eI=eG^15104
eJ=int32(*_u8(a,uint32(L)))
if eJ!=0{goto a9
}
eP=eH
eQ=eI
ba:aP=eQ*9
bW=base.I32_rotl(eP+aP,int32(7))*5
if y==0{bZ=bW
b0=aP
goto K
}
eR=int32(*_u8(a,uint32(y)))
if eR==0{bZ=bW
b0=aP
goto K
}
bX=y+1
eS=eR
eT=bW
eU=aP
bb:bY=(eU+eS&255)*9
eV=base.I32_rotl(bY+eT,int32(7))*5
eW=int32(*_u8(a,uint32(bX)))
if eW!=0{bX=bX+1
eS=eW
eT=eV
eU=bY
goto bb
}
bZ=eV
b0=bY
K:b1=0
eX=b0*9
eY=5
b2=base.I32_rotl(bZ+eX,int32(7))*eY
b3=b2^eX+base.I32_rotl(b2,int32(14))
b4=b3^b2+base.I32_rotl(b3,int32(26))
eZ=b4^b3+base.I32_rotl(b4,eY)
kx=Fn15170(m,ae,L,y,b1,eZ^b4+base.I32_rotl(eZ,int32(24)),aO+12)
a=m.M
ky= *_i32(a,uint32(aO)+12)
if ky==b1{af=b1
goto k
}
kz= *_i32(a,uint32(kx)+16)
af=kz
k:m.G0=aO+16
kA=Fn16170(m,af)
a=m.M
kB=m.ExcPending
if kB!=0{goto a
}
b5=kA
J:aQ=b5
I:if aQ==0{goto bc
}
Fn16145(m,l0,aQ)
a=m.M
kD=m.ExcPending
if kD!=0{goto a
}
b=bL
goto b
aD:jW= *_i32(a,uint32(l1)+24)
jX=Fn16192(m,l0,jW)
a=m.M
jY=m.ExcPending
if jY!=0{goto a
}
Fn16145(m,l0,jX)
a=m.M
jZ=m.ExcPending
if jZ!=0{goto a
}
b=0
goto b
aC:ee= *_i32(a,uint32(l1)+4)
if ee== -1{goto bd
}
jQ= *_i32(a,uint32(e)+8)
jR=Fn16250(m,l0,jQ+ee*40)
a=m.M
jS=m.ExcPending
if jS!=0{goto a
}
jT= *_i32(a,uint32(l0)+8)
if jT!=0{goto be
}
bK=0
jU=Fn16263(m,l0,l1,bK,bK,bK)
a=m.M
jV=m.ExcPending
if jV!=0{goto a
}
b=jU+jR
goto b
aB:ed= *_i32(a,uint32(l1)+4)
if ed== -1{goto bf
}
jM= *_i32(a,uint32(e)+8)
jN=Fn16250(m,l0,jM+ed*40)
a=m.M
jO=m.ExcPending
if jO!=0{goto a
}
jP= *_i32(a,uint32(l0)+8)
if jP==0{cw=jN
goto A
}
goto z
aA:Fn16206(m,l0)
a=m.M
jL=m.ExcPending
if jL!=0{goto a
}
b=0
goto b
az:i8= *_i32(a,uint32(e)+8)
i9= *_i32(a,uint32(l1)+4)
ja=Fn16250(m,l0,i8+i9*40)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
jc= *_i32(a,uint32(l0)+8)
if jc!=0{goto bg
}
jd= *_i32(a,uint32(e)+8)
je= *_i32(a,uint32(l1)+8)
jf=Fn16250(m,l0,jd+je*40)
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
d1=0
jh= *_i32(a,uint32(l0)+8)
if jh!=0{d=d1
goto c
}
aE=0
Z= *_i32(a,uint32(l0)+20)
if Z<=aE{I=aE
J=aE
goto g
}
d2=1
aF=Z-d2
*_i32(a,uint32(l0)+20)=aF
aG= *_i32(a,uint32(l0)+28)
if Z==d2{goto bh
}
bH=2
jj= *_i32(a,uint32(aG+Z<<(uint(bH)%32)-8))
*_i32(a,uint32(l0)+16)=jj
d5=Z-bH
*_i32(a,uint32(l0)+20)=d5
bI=aG+aF<<(uint(bH)%32)
l= *_i32(a,uint32(bI))
*_i32(a,uint32(bI))=0
if aF!=1{goto bi
}
d6=0
bj: *_i32(a,uint32(l0)+16)=d6
d7=aG+d5<<2
n= *_i32(a,uint32(d7))
d8=0
*_i32(a,uint32(d7))=d8
if n==d8{goto bk
}
jl= *_i32(a,uint32(n))
if jl!=1{I=n
J=l
goto g
}
if l==0{I=n
J=l
goto g
}
jm= *_i32(a,uint32(l))
if jm==1{goto bl
}
I=n
J=l
g:jn= *_i32(a,uint32(l0)+12)
Fn16146(m,jn,I)
a=m.M
jo=m.ExcPending
if jo!=0{goto a
}
jp= *_i32(a,uint32(l0)+12)
Fn16146(m,jp,J)
a=m.M
jq=m.ExcPending
if jq!=0{goto a
}
*_i32(a,uint32(c)+48)=8922361
Fn16140(m,l0,11,9742251,c+48)
a=m.M
jr=m.ExcPending
if jr!=0{goto a
}
d=d1
goto c
ay:it= *_i32(a,uint32(e)+8)
iu= *_i32(a,uint32(l1)+4)
iv=Fn16250(m,l0,it+iu*40)
a=m.M
iw=m.ExcPending
if iw!=0{goto a
}
ix= *_i32(a,uint32(l0)+8)
if ix!=0{goto bm
}
iy= *_i32(a,uint32(e)+8)
iz= *_i32(a,uint32(l1)+8)
iA=Fn16250(m,l0,iy+iz*40)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
iC= *_i32(a,uint32(l0)+8)
if iC!=0{d=0
goto c
}
ax=iA+iv
iD= *_i32(a,uint32(l1)+12)
switch iD{case 0:goto bn
case 1:goto bo
case 2:goto bp
default:b=ax
goto b
}
ax:hZ= *_i32(a,uint32(e)+8)
h0= *_i32(a,uint32(l1)+4)
dr=Fn16250(m,l0,hZ+h0*40)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
h2= *_i32(a,uint32(l0)+8)
if h2!=0{goto bq
}
ds= *_i32(a,uint32(l1)+8)
if ds!= -1{goto br
}
x=dr
bs:h7= *_i32(a,uint32(l1)+12)
switch h7{case 0:goto aL
case 1:goto bt
case 2:goto bu
case 3:goto bv
default:b=x
goto b
}
aw:hI= *_i32(a,uint32(e)+8)
hJ= *_i32(a,uint32(l1)+4)
hK=Fn16250(m,l0,hI+hJ*40)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
hM= *_i32(a,uint32(l0)+8)
if hM!=0{goto bw
}
hN= *_i32(a,uint32(e)+8)
hO= *_i32(a,uint32(l1)+8)
hP=Fn16250(m,l0,hN+hO*40)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
hR= *_i32(a,uint32(l0)+8)
if hR!=0{d=0
goto c
}
hS= *_i32(a,uint32(l1)+12)
hT= *_i32(a,uint32(l1)+16)
hU=Fn16189(m,l0,hS,hT)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
hW=Fn16220(m,l0,hU)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
Fn16145(m,l0,hW)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
b=hP+hK
goto b
av:gM= *_i32(a,uint32(e)+8)
gN= *_i32(a,uint32(l1)+4)
gO=Fn16250(m,l0,gM+gN*40)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
gQ= *_i32(a,uint32(l0)+8)
if gQ!=0{goto bx
}
gR= *_i32(a,uint32(e)+8)
gS= *_i32(a,uint32(l1)+8)
gT=Fn16250(m,l0,gR+gS*40)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
gV= *_i32(a,uint32(l0)+8)
if gV!=0{d=0
goto c
}
gW= *_i32(a,uint32(l1)+12)
if gW!=0{goto by
}
hj=m.G0
at=hj-16
m.G0=at
if l0==0{D=f
goto h
}
bd= *_i32(a,uint32(l0)+12)
if bd==0{D=f
goto h
}
X= *_i32(a,uint32(l0)+20)
if X<=0{bg=f
goto L
}
dc=1
au=X-dc
*_i32(a,uint32(l0)+20)=au
be= *_i32(a,uint32(l0)+28)
if X==dc{goto bz
}
bf=2
hl= *_i32(a,uint32(be+X<<(uint(bf)%32)-8))
*_i32(a,uint32(l0)+16)=hl
df=X-bf
*_i32(a,uint32(l0)+20)=df
dg=au<<(uint(bf)%32)
dh=be+dg
r= *_i32(a,uint32(dh))
*_i32(a,uint32(dh))=0
di= *_i32(a,uint32(l0)+28)
if au!=1{goto bA
}
dj=0
bB: *_i32(a,uint32(l0)+16)=dj
dk=di+df<<2
k= *_i32(a,uint32(dk))
dl=0
*_i32(a,uint32(dk))=dl
if r!=0{goto bC
}
dm=dl
bD:if dm!=0{goto bE
}
if k!=0{goto bF
}
dn=r
bG:bg=dn
L:Fn16146(m,bd,bg)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
*_i32(a,uint32(at))=9007568
Fn16140(m,l0,10,9742251,at)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
D=f
h:m.G0=at+16
dq=D
bH:hF=Fn16220(m,l0,dq)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
Fn16145(m,l0,hF)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
b=gT+gO
goto b
au:gt= *_i32(a,uint32(e)+8)
gu= *_i32(a,uint32(l1)+4)
a5=Fn16250(m,l0,gt+gu*40)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
gw= *_i32(a,uint32(l0)+8)
if gw!=0{d=0
goto c
}
Fn16193(m,l0,1)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
cQ= *_i32(a,uint32(l0)+16)
if cQ==0{goto bI
}
gy= *_i32(a,uint32(cQ)+8)
if gy==1{goto bJ
}
ap= *_i32(a,uint32(l0)+20)
if 0<ap{goto bK
}
aq=f
bL:gB= *_i32(a,uint32(e)+8)
gC= *_i32(a,uint32(l1)+8)
gD=Fn16250(m,l0,gB+gC*40)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
cW=gD+a5
gF= *_i32(a,uint32(l0)+8)
if gF!=0{goto bM
}
Fn16193(m,l0,1)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
a6= *_i32(a,uint32(l0)+16)
if a6!=0{goto bN
}
bO:gK= *_i32(a,uint32(l0)+12)
Fn16146(m,gK,aq)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
b=cW
goto b
at:f9= *_i32(a,uint32(e)+8)
ga= *_i32(a,uint32(l1)+4)
a3=Fn16250(m,l0,f9+ga*40)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
gc= *_i32(a,uint32(l0)+8)
if gc!=0{d=0
goto c
}
Fn16193(m,l0,1)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
cJ= *_i32(a,uint32(l0)+16)
if cJ==0{goto bP
}
ge= *_i32(a,uint32(cJ)+8)
if ge==0{goto bQ
}
an= *_i32(a,uint32(l0)+20)
if 0<an{goto bR
}
ao=f
bS:gh= *_i32(a,uint32(e)+8)
gi= *_i32(a,uint32(l1)+8)
gj=Fn16250(m,l0,gh+gi*40)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
cP=gj+a3
gl= *_i32(a,uint32(l0)+8)
if gl!=0{goto bT
}
Fn16193(m,l0,1)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
a4= *_i32(a,uint32(l0)+16)
if a4!=0{goto bU
}
bV:gr= *_i32(a,uint32(l0)+12)
Fn16146(m,gr,ao)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
b=cP
goto b
bP:b=a3
goto b
bQ:b=a3
goto b
bR:cK=1
cL=an-cK
*_i32(a,uint32(l0)+20)=cL
cM= *_i32(a,uint32(l0)+28)
if an!=cK{goto bW
}
cN=0
bX: *_i32(a,uint32(l0)+16)=cN
cO=cM+cL<<2
gg= *_i32(a,uint32(cO))
*_i32(a,uint32(cO))=0
ao=gg
goto bS
bW:gf= *_i32(a,uint32(cM+an<<2-8))
cN=gf
goto bX
bT:Fn16142(m,ao)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
b=cP
goto b
bU:gp= *_i32(a,uint32(a4)+8)
gq= *_i32(a,uint32(ao)+8)
*_i32(a,uint32(a4)+8)=gp&gq
goto bV
bI:b=a5
goto b
bJ:b=a5
goto b
bK:cR=1
cS=ap-cR
*_i32(a,uint32(l0)+20)=cS
cT= *_i32(a,uint32(l0)+28)
if ap!=cR{goto bY
}
cU=0
bZ: *_i32(a,uint32(l0)+16)=cU
cV=cT+cS<<2
gA= *_i32(a,uint32(cV))
*_i32(a,uint32(cV))=0
aq=gA
goto bL
bY:gz= *_i32(a,uint32(cT+ap<<2-8))
cU=gz
goto bZ
bM:Fn16142(m,aq)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
b=cW
goto b
bN:gI= *_i32(a,uint32(a6)+8)
gJ= *_i32(a,uint32(aq)+8)
*_i32(a,uint32(a6)+8)=gI|gJ
goto bO
bx:d=0
goto c
by:gX=m.G0
ar=gX-16
m.G0=ar
if l0==0{C=f
goto i
}
cX= *_i32(a,uint32(l0)+12)
if cX==0{C=f
goto i
}
V= *_i32(a,uint32(l0)+20)
if V<=0{a9=f
goto M
}
cY=1
as=V-cY
*_i32(a,uint32(l0)+20)=as
a7= *_i32(a,uint32(l0)+28)
if V==cY{goto b0
}
a8=2
gZ= *_i32(a,uint32(a7+V<<(uint(a8)%32)-8))
*_i32(a,uint32(l0)+16)=gZ
c1=V-a8
*_i32(a,uint32(l0)+20)=c1
c2=as<<(uint(a8)%32)
c3=a7+c2
q= *_i32(a,uint32(c3))
*_i32(a,uint32(c3))=0
c4= *_i32(a,uint32(l0)+28)
if as!=1{goto b1
}
c5=0
b2: *_i32(a,uint32(l0)+16)=c5
c6=c4+c1<<2
j= *_i32(a,uint32(c6))
c7=0
*_i32(a,uint32(c6))=c7
if q!=0{goto b3
}
c8=c7
b4:if c8!=0{goto b5
}
if j!=0{goto b6
}
c9=q
b7:a9=c9
M:Fn16146(m,cX,a9)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
*_i32(a,uint32(ar))=9007568
Fn16140(m,l0,10,9742251,ar)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
C=f
i:m.G0=ar+16
dq=C
goto bH
b5:if j==q{goto b8
}
ba= *_i32(a,uint32(j))
bb= *_i32(a,uint32(q))
switch bb-1{case 0,8:goto b9
default:}
switch ba-1{case 0,8:t=j
u=q
bc=bb
goto r
default:}
hh=Fn16185(m,l0,j,q)
a=m.M
hi=m.ExcPending
if hi!=0{goto a
}
C=hh
goto i
b0:cZ=0
*_i32(a,uint32(l0)+16)=cZ
c0=a7+as<<2
gY= *_i32(a,uint32(c0))
*_i32(a,uint32(c0))=cZ
a9=gY
goto M
b1:g0= *_i32(a,uint32(c4+c2-8))
c5=g0
goto b2
b3:c8=j
goto b4
b6:c9=j
goto b7
b8:Fn16142(m,j)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
C=1
goto i
r:switch bc-1{case 0,8:goto ca
case 1:goto cb
case 2:goto cc
case 3:goto cd
default:W=0
}
l:hd= *_i32(a,uint32(l0)+12)
Fn16146(m,hd,t)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
hf= *_i32(a,uint32(l0)+12)
Fn16146(m,hf,u)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
C=W
goto i
b9:switch ba-1{case 0,8:t=j
u=q
bc=bb
goto r
default:}
t=q
u=j
bc=ba
goto r
cd:ha= *_i32(a,uint32(u)+24)
hb=Fn16184(m,l0,t,ha,0)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
W=hb
goto l
cc:mv= *_f64(a,uint32(u)+16)
g8=Fn16183(m,l0,t,mv,0)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
W=g8
goto l
cb:da= *_i32(a,uint32(t)+4)
if da!=0{goto ce
}
db=0
cf:g7= *_i32(a,uint32(u)+8)
W=base.B2i32(db==g7)
goto l
ca:g4=Fn16182(m,l0,t,u,0)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
W=g4
goto l
ce:g6= *_i32(a,uint32(da))
db=base.B2i32(g6!=0)
goto cf
bE:if k==r{goto cg
}
bh= *_i32(a,uint32(k))
bi= *_i32(a,uint32(r))
switch bi-1{case 0,8:goto ch
default:}
switch bh-1{case 0,8:v=k
w=r
bj=bi
goto s
default:}
hD=Fn16185(m,l0,k,r)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
D=base.B2i32(hD==0)
goto h
bz:dd=0
*_i32(a,uint32(l0)+16)=dd
de=be+au<<2
hk= *_i32(a,uint32(de))
*_i32(a,uint32(de))=dd
bg=hk
goto L
bA:hm= *_i32(a,uint32(di+dg-8))
dj=hm
goto bB
bC:dm=k
goto bD
bF:dn=k
goto bG
cg:Fn16146(m,bd,k)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
D=f
goto h
s:switch bj-1{case 0,8:goto ci
case 1:goto cj
case 2:goto ck
case 3:goto cl
default:Y=0
}
m:hz= *_i32(a,uint32(l0)+12)
Fn16146(m,hz,v)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
hB= *_i32(a,uint32(l0)+12)
Fn16146(m,hB,w)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
D=Y
goto h
ch:switch bh-1{case 0,8:v=k
w=r
bj=bi
goto s
default:}
v=r
w=k
bj=bh
goto s
cl:hw= *_i32(a,uint32(w)+24)
hx=Fn16184(m,l0,v,hw,1)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
Y=hx
goto m
ck:mw= *_f64(a,uint32(w)+16)
hu=Fn16183(m,l0,v,mw,1)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
Y=hu
goto m
cj:do= *_i32(a,uint32(v)+4)
if do!=0{goto cm
}
dp=0
cn:ht= *_i32(a,uint32(w)+8)
Y=base.B2i32(dp!=ht)
goto m
ci:hq=Fn16182(m,l0,v,w,1)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
Y=hq
goto m
cm:hs= *_i32(a,uint32(do))
dp=base.B2i32(hs!=0)
goto cn
bw:d=0
goto c
bq:d=0
goto c
br:h3= *_i32(a,uint32(e)+8)
h4=Fn16250(m,l0,h3+ds*40)
a=m.M
h5=m.ExcPending
if h5!=0{goto a
}
h6= *_i32(a,uint32(l0)+8)
if h6==0{x=dr+h4
goto bs
}
d=0
goto c
bv:dy= *_i32(a,uint32(l0)+16)
if dy==0{goto N
}
ip= *_i32(a,uint32(dy))
if ip==3{b=x
goto b
}
Fn16188(m,l0,1)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
dz= *_i32(a,uint32(l0)+16)
if dz==0{goto N
}
ir= *_i32(a,uint32(dz))
if ir==3{b=x
goto b
}
N: *_i32(a,uint32(c)+32)=8922361
Fn16140(m,l0,11,9742251,c+32)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
d=0
goto c
bu:ij=m.G0
aw=ij-16
m.G0=aw
if l0==0{goto t
}
ik= *_i32(a,uint32(l0)+12)
if ik==0{goto t
}
bo= *_i32(a,uint32(l0)+16)
if bo==0{goto O
}
il= *_i32(a,uint32(bo))
if il==3{bq=bo
goto P
}
Fn16188(m,l0,1)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
bp= *_i32(a,uint32(l0)+16)
if bp==0{goto O
}
in= *_i32(a,uint32(bp))
if in==3{bq=bp
goto P
}
O: *_i32(a,uint32(aw))=8922361
Fn16140(m,l0,11,9742251,aw)
a=m.M
io=m.ExcPending
if io!=0{goto a
}
t:m.G0=aw+16
b=x
goto b
bt:h8=m.G0
E=h8-32
m.G0=E
if l0==0{goto Q
}
av= *_i32(a,uint32(l0)+20)
if av<=0{goto Q
}
dt=1
du=av-dt
*_i32(a,uint32(l0)+20)=du
dv= *_i32(a,uint32(l0)+28)
if av!=dt{goto co
}
dw=0
cp: *_i32(a,uint32(l0)+16)=dw
dx=dv+du<<2
bk= *_i32(a,uint32(dx))
*_i32(a,uint32(dx))=0
if bk!=0{goto cq
}
Q: *_i32(a,uint32(E))=9007568
Fn16140(m,l0,10,9742251,E)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
R:m.G0=E+32
b=x
goto b
cq:mx=Fn16148(m,l0,bk)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
ic= *_i32(a,uint32(l0)+12)
Fn16146(m,ic,bk)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
bl= *_i32(a,uint32(l0)+16)
if bl==0{goto S
}
ie= *_i32(a,uint32(bl))
if ie==3{bn=bl
goto T
}
Fn16188(m,l0,1)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
bm= *_i32(a,uint32(l0)+16)
if bm==0{goto S
}
ih= *_i32(a,uint32(bm))
if ih==3{bn=bm
goto T
}
S: *_i32(a,uint32(E)+16)=8922361
Fn16140(m,l0,11,9742251,E+16)
a=m.M
ii=m.ExcPending
if ii!=0{goto a
}
goto R
co:h9= *_i32(a,uint32(dv+av<<2-8))
dw=h9
goto cp
T:my= *_f64(a,uint32(bn)+16)
*_f64(a,uint32(bn)+16)=base.F64_add(mx,my)
goto R
P:mz= *_f64(a,uint32(bq)+16)
*_f64(a,uint32(bq)+16)=base.F64_neg(mz)
goto t
bm:d=0
goto c
bp:iY=m.G0
H=iY-32
m.G0=H
if l0==0{goto U
}
aA= *_i32(a,uint32(l0)+20)
if aA<=0{goto U
}
dK=1
dL=aA-dK
*_i32(a,uint32(l0)+20)=dL
dM= *_i32(a,uint32(l0)+28)
if aA!=dK{goto cr
}
dN=0
cs: *_i32(a,uint32(l0)+16)=dN
dO=dM+dL<<2
bz= *_i32(a,uint32(dO))
*_i32(a,uint32(dO))=0
if bz!=0{goto ct
}
U: *_i32(a,uint32(H))=9007568
Fn16140(m,l0,10,9742251,H)
a=m.M
i0=m.ExcPending
if i0!=0{goto a
}
V:m.G0=H+32
b=ax
goto b
bo:iO=m.G0
G=iO-32
m.G0=G
if l0==0{goto W
}
az= *_i32(a,uint32(l0)+20)
if az<=0{goto W
}
dF=1
dG=az-dF
*_i32(a,uint32(l0)+20)=dG
dH= *_i32(a,uint32(l0)+28)
if az!=dF{goto cu
}
dI=0
cv: *_i32(a,uint32(l0)+16)=dI
dJ=dH+dG<<2
bv= *_i32(a,uint32(dJ))
*_i32(a,uint32(dJ))=0
if bv!=0{goto cw
}
W: *_i32(a,uint32(G))=9007568
Fn16140(m,l0,10,9742251,G)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
X:m.G0=G+32
b=ax
goto b
bn:iE=m.G0
F=iE-32
m.G0=F
if l0==0{goto Y
}
ay= *_i32(a,uint32(l0)+20)
if ay<=0{goto Y
}
dA=1
dB=ay-dA
*_i32(a,uint32(l0)+20)=dB
dC= *_i32(a,uint32(l0)+28)
if ay!=dA{goto cx
}
dD=0
cy: *_i32(a,uint32(l0)+16)=dD
dE=dC+dB<<2
br= *_i32(a,uint32(dE))
*_i32(a,uint32(dE))=0
if br!=0{goto cz
}
Y: *_i32(a,uint32(F))=9007568
Fn16140(m,l0,10,9742251,F)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
Z:m.G0=F+32
b=ax
goto b
cz:mA=Fn16148(m,l0,br)
a=m.M
iH=m.ExcPending
if iH!=0{goto a
}
iI= *_i32(a,uint32(l0)+12)
Fn16146(m,iI,br)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
bs= *_i32(a,uint32(l0)+16)
if bs==0{goto aa
}
iK= *_i32(a,uint32(bs))
if iK==3{bu=bs
goto ab
}
Fn16188(m,l0,1)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
bt= *_i32(a,uint32(l0)+16)
if bt==0{goto aa
}
iM= *_i32(a,uint32(bt))
if iM==3{bu=bt
goto ab
}
aa: *_i32(a,uint32(F)+16)=8922361
Fn16140(m,l0,11,9742251,F+16)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
goto Z
cx:iF= *_i32(a,uint32(dC+ay<<2-8))
dD=iF
goto cy
ab:mB= *_f64(a,uint32(bu)+16)
*_f64(a,uint32(bu)+16)=base.F64_mul(mA,mB)
goto Z
cw:mC=Fn16148(m,l0,bv)
a=m.M
iR=m.ExcPending
if iR!=0{goto a
}
iS= *_i32(a,uint32(l0)+12)
Fn16146(m,iS,bv)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
bw= *_i32(a,uint32(l0)+16)
if bw==0{goto ac
}
iU= *_i32(a,uint32(bw))
if iU==3{by=bw
goto ad
}
Fn16188(m,l0,1)
a=m.M
iV=m.ExcPending
if iV!=0{goto a
}
bx= *_i32(a,uint32(l0)+16)
if bx==0{goto ac
}
iW= *_i32(a,uint32(bx))
if iW==3{by=bx
goto ad
}
ac: *_i32(a,uint32(G)+16)=8922361
Fn16140(m,l0,11,9742251,G+16)
a=m.M
iX=m.ExcPending
if iX!=0{goto a
}
goto X
cu:iP= *_i32(a,uint32(dH+az<<2-8))
dI=iP
goto cv
ad:mD= *_f64(a,uint32(by)+16)
*_f64(a,uint32(by)+16)=base.F64_div(mD,mC)
goto X
ct:ak=Fn16148(m,l0,bz)
a=m.M
i1=m.ExcPending
if i1!=0{goto a
}
i2= *_i32(a,uint32(l0)+12)
Fn16146(m,i2,bz)
a=m.M
i3=m.ExcPending
if i3!=0{goto a
}
bA= *_i32(a,uint32(l0)+16)
if bA==0{goto ae
}
i4= *_i32(a,uint32(bA))
if i4==3{bC=bA
goto af
}
Fn16188(m,l0,1)
a=m.M
i5=m.ExcPending
if i5!=0{goto a
}
bB= *_i32(a,uint32(l0)+16)
if bB==0{goto ae
}
i6= *_i32(a,uint32(bB))
if i6==3{bC=bB
goto af
}
ae: *_i32(a,uint32(H)+16)=8922361
Fn16140(m,l0,11,9742251,H+16)
a=m.M
i7=m.ExcPending
if i7!=0{goto a
}
goto V
cr:iZ= *_i32(a,uint32(dM+aA<<2-8))
dN=iZ
goto cs
af:if base.F64_eq(ak,float64(0))!=0{goto cA
}
T= *_f64(a,uint32(bC)+16)
am=base.I64_reinterpret_f64(ak)
cx=am<<1
if cx==0{goto ag
}
if base.F64_ne(ak,ak)!=0{goto ag
}
U=base.I64_reinterpret_f64(T)
dP=2047
bD=base.I32_wrap_i64(int64(uint64(U)>>52))&dP
if bD!=dP{goto cB
}
ag:fP=base.F64_mul(T,ak)
al=base.F64_div(fP,fP)
n:fR=al
cC: *_f64(a,uint32(bC)+16)=fR
goto V
cA:mE= *(*float64)(unsafe.Add(a,_consts[44]))
fR=mE
goto cC
cB:fS=U<<1
if uint64(fS)<=uint64(cx){goto cD
}
dQ=base.I32_wrap_i64(int64(uint64(am)>>52))&2047
if bD==0{goto cE
}
aB=bD
cy=U&4503599627370495|4503599627370496
cF:if dQ==0{goto cG
}
aC=dQ
cz=am&4503599627370495|4503599627370496
cH:if aC<aB{goto cI
}
cC=cy
bG=aB
cJ:cD=cC-cz
if cD<0{a1=cC
goto ah
}
if cD!=0{a1=cD
goto ah
}
al=base.F64_mul(T,float64(0))
goto n
cD:if cx==fS{goto cK
}
fQ=T
cL:al=fQ
goto n
cK:fQ=base.F64_mul(T,float64(0))
goto cL
cE:dR=0
fT=U<<12
if 0<=fT{goto cM
}
bE=dR
cN:aB=bE
cy=U<<(uint(base.I64_extend_i32_u(1-bE))%64)
goto cF
cM:fU=fT
dS=dR
cO:dT=dS-1
fV=fU<<1
if 0<=fV{fU=fV
dS=dT
goto cO
}
bE=dT
goto cN
cG:dU=0
fW=am<<12
if 0<=fW{goto cP
}
bF=dU
cQ:aC=bF
cz=am<<(uint(base.I64_extend_i32_u(1-bF))%64)
goto cH
cP:fX=fW
dV=dU
cR:dW=dV-1
fY=fX<<1
if 0<=fY{fX=fY
dV=dW
goto cR
}
bF=dW
goto cQ
cI:cA=cy
dX=aB
cS:cB=cA-cz
if cB<0{fZ=cA
goto ai
}
if cB!=0{fZ=cB
goto ai
}
al=base.F64_mul(T,float64(0))
goto n
cT:cC=f0
bG=aC
goto cJ
ai:f0=fZ<<1
dY=dX-1
if aC<dY{cA=f0
dX=dY
goto cS
}
goto cT
ah:if uint64(a1)<=4503599627370495{goto cU
}
cF=a1
aD=bG
cV:if 0<aD{goto cW
}
f2=int64(uint64(cF)>>(uint(base.I64_extend_i32_u(1-aD))%64))
cX:al=base.F64_reinterpret_i64(f2|U&int64(-9223372036854775807-1))
goto n
cU:cE=a1
dZ=bG
cY:d0=dZ-1
f1=cE<<1
if uint64(cE)<2251799813685248{cE=f1
dZ=d0
goto cY
}
cF=f1
aD=d0
goto cV
cW:f2=cF-4503599627370496|base.I64_extend_i32_u(aD)<<52
goto cX
bg:d=0
goto c
bl:d9=ja+jf
js= *_i32(a,uint32(l0)+12)
jt= *_i32(a,uint32(js)+204)
if jt==0{goto u
}
ea= *_i32(a,uint32(n)+4)
if ea!=0{goto cZ
}
c0:eb= *_i32(a,uint32(l)+4)
if eb==0{goto u
}
jx= *_i32(a,uint32(eb))
jy=Fn16227(m,l0,jx)
a=m.M
jz=m.ExcPending
if jz!=0{goto a
}
if 0<=jy{goto u
}
c1:jA= *_i32(a,uint32(l0)+12)
Fn16146(m,jA,n)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
jC= *_i32(a,uint32(l0)+12)
Fn16146(m,jC,l)
a=m.M
jD=m.ExcPending
if jD!=0{goto a
}
b=d9
goto b
bh:d3=0
*_i32(a,uint32(l0)+16)=d3
d4=aG+aF<<2
ji= *_i32(a,uint32(d4))
*_i32(a,uint32(d4))=d3
I=aE
J=ji
goto g
bi:jk= *_i32(a,uint32(bI-8))
d6=jk
goto bj
bk:I=0
J=l
goto g
u:bJ= *_i32(a,uint32(l)+4)
if bJ==0{goto v
}
jE= *_i32(a,uint32(bJ))
if jE==0{goto v
}
jF= *_i32(a,uint32(n)+4)
ec=Fn16162(m,jF,bJ)
a=m.M
jG=m.ExcPending
if jG!=0{goto a
}
*_i32(a,uint32(n)+4)=ec
if ec!=0{goto v
}
Fn16138(m,l0)
a=m.M
jH=m.ExcPending
if jH!=0{goto a
}
v:Fn16145(m,l0,n)
a=m.M
jI=m.ExcPending
if jI!=0{goto a
}
jJ= *_i32(a,uint32(l0)+12)
Fn16146(m,jJ,l)
a=m.M
jK=m.ExcPending
if jK!=0{goto a
}
b=d9
goto b
cZ:ju= *_i32(a,uint32(ea))
jv=Fn16227(m,l0,ju)
a=m.M
jw=m.ExcPending
if jw!=0{goto a
}
if jv<0{goto c1
}
goto c0
bf:cw=0
goto A
bd:b=0
goto b
be:d=0
goto c
aZ:bL=0
goto a0
a1:K= *_i32(a,uint32(l1)+24)
if i==0{aI=f
goto w
}
eg= *_i32(a,uint32(i)+92)
if eg!=0{goto c2
}
if K==0{aI=f
goto w
}
ab= *_i32(a,uint32(i)+16)
if ab==0{aI=f
goto w
}
ac=0
j6=m.G0
aH=j6-16
m.G0=aH
if ab==ac{ad=ac
goto o
}
if K==0{ad=ac
goto o
}
j7= *_i32(a,uint32(ab)+4)
if j7==0{ad=ac
goto o
}
eh= *_i32(a,uint32(ab)+16)
ei=base.I32_rotl(eh,int32(15))
ej=eh^15104
ek=int32(*_u8(a,uint32(K)))
if ek!=0{goto c3
}
eq=ei
er=ej
c4:es=er*9
bO=0
et=es*9
eu=5
bP=base.I32_rotl(base.I32_rotl(eq+es,int32(7))*5+et,int32(7))*eu
bQ=bP^et+base.I32_rotl(bP,int32(14))
bR=bQ^bP+base.I32_rotl(bQ,int32(26))
ev=bR^bQ+base.I32_rotl(bR,eu)
j8=Fn15170(m,ab,K,ac,bO,ev^bR+base.I32_rotl(ev,int32(24)),aH+12)
a=m.M
j9= *_i32(a,uint32(aH)+12)
if j9==bO{ad=bO
goto o
}
ka= *_i32(a,uint32(j8)+16)
ad=ka
o:m.G0=aH+16
kb=Fn16170(m,ad)
a=m.M
kc=m.ExcPending
if kc!=0{goto a
}
aI=kb
w:bS=aI
c5:if bS==0{goto c6
}
Fn16145(m,l0,bS)
a=m.M
kf=m.ExcPending
if kf!=0{goto a
}
b=bL
goto b
c2:j3= *_i32(a,uint32(i)+96)
j4=m.T0[eg].(func(*base.Module,int32,int32,int32)int32)(m,j3,K,0)
a=m.M
j5=m.ExcPending
if j5!=0{goto a
}
bS=j4
goto c5
c3:bM=K+1
el=ek
em=ei
en=ej
c7:bN=(en+el&255)*9
eo=base.I32_rotl(bN+em,int32(7))*5
ep=int32(*_u8(a,uint32(bM)))
if ep!=0{bM=bM+1
el=ep
em=eo
en=bN
goto c7
}
eq=eo
er=bN
goto c4
c6:kd= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(c)+64)=kd
Fn16140(m,l0,5,9740820,c- -64)
a=m.M
ke=m.ExcPending
if ke!=0{goto a
}
d=0
goto c
c8:ko= *_i32(a,uint32(i)+56)
kp= *_i32(a,uint32(ko+aK))
kq= *_i32(a,uint32(kp)+8)
y=kq
goto a5
a3:kj= *_i32(a,uint32(ez)+12)
kk=Fn15581(m,kj,aa)
a=m.M
if kk!=0{goto c8
}
kl= *_i32(a,uint32(i)+60)
bT=kl
goto a4
a6:kr= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(c)+80)=kr
Fn16140(m,l0,19,9740001,c+80)
a=m.M
ks=m.ExcPending
if ks!=0{goto a
}
d=0
goto c
a7:kt= *_i32(a,uint32(aM)+96)
eD=m.T0[eC].(func(*base.Module,int32,int32,int32)int32)(m,kt,L,y)
a=m.M
ku=m.ExcPending
if ku!=0{goto a
}
if eD!=0{b5=eD
goto J
}
goto a8
a9:bU=L+1
eK=eJ
eL=eH
eM=eI
c9:bV=(eM+eK&255)*9
eN=base.I32_rotl(bV+eL,int32(7))*5
eO=int32(*_u8(a,uint32(bU)))
if eO!=0{bU=bU+1
eK=eO
eL=eN
eM=bV
goto c9
}
eP=eN
eQ=bV
goto ba
bc:mI= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(c)+96)=base.I64_rotl(mI,int64(32))
Fn16140(m,l0,5,9733423,c+96)
a=m.M
kC=m.ExcPending
if kC!=0{goto a
}
d=0
goto c
aj:e4= *_i32(a,uint32(l1)+32)
if e4!=0{goto da
}
s= *_i32(a,uint32(l0)+12)
ag= *_i32(a,uint32(l1)+28)
if ag==0{goto db
}
aS=0
if s==aS{aU=aS
goto x
}
if ag==0{aU=aS
goto x
}
kR=Fn15581(m,ag,8792038)
a=m.M
if kR!=0{aU=8994066
goto x
}
kS= *_i32(a,uint32(s)+56)
if kS==0{goto ak
}
e6= *_i32(a,uint32(s)+60)
if e6<=0{goto ak
}
aT=0
e7=e6
e8=aS
dc:kT= *_i32(a,uint32(s)+56)
e9= *_i32(a,uint32(kT+aT))
if e9!=0{goto dd
}
ca=e7
de:fa=e8+1
if fa<ca{aT=aT+4
e7=ca
e8=fa
goto dc
}
ak:kX= *_i32(a,uint32(s)+88)
kY=Fn15177(m,kX,ag)
a=m.M
aU=kY
x:aV=aU
df:if aV==0{goto dg
}
k4= *_i32(a,uint32(l0)+12)
k5= *_i32(a,uint32(l1)+24)
fb=Fn16168(m,k4,k5,aV)
a=m.M
k6=m.ExcPending
if k6!=0{goto a
}
if fb!=0{cb=fb
cc=aV
goto al
}
mJ= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(c)+192)=base.I64_rotl(mJ,int64(32))
Fn16140(m,l0,9,9733393,c+192)
a=m.M
k7=m.ExcPending
if k7!=0{goto a
}
d=0
goto c
dh:b9=kI+b8<<2-4
e2=aR
di:kK= *_i32(a,uint32(b9))
if kK!=0{goto dj
}
*_i32(a,uint32(c)+128)=9007568
Fn16140(m,l0,10,9742251,c+128)
a=m.M
kL=m.ExcPending
if kL!=0{goto a
}
d=0
goto c
aW:b7=0
b8=b6
goto aX
aY:if aR<=0{goto aj
}
kI= *_i32(a,uint32(l0)+28)
goto dh
dj:e3=e2-1
if e3!=0{b9=b9-4
e2=e3
goto di
}
goto aj
am:cd= *_i32(a,uint32(l0)+12)
mK= *_i64(a,uint32(cd)+104)
*_i32(a,uint32(cd)+108)=fe
k9= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(cd)+104)=k9
m.T0[fc].(func(*base.Module,int32,int32))(m,l0,fd)
a=m.M
la=m.ExcPending
if la!=0{goto a
}
lb= *_i32(a,uint32(l0)+12)
*_i64(a,uint32(lb)+104)=mK
lc= *_i32(a,uint32(l0)+8)
if lc!=0{b=b7
goto b
}
ld= *_i32(a,uint32(l0)+20)
if ld==b6+1{b=b7
goto b
}
*_i32(a,uint32(c)+160)=8648501
Fn16140(m,l0,23,9742251,c+160)
a=m.M
le=m.ExcPending
if le!=0{goto a
}
d=0
goto c
da:kM= *_i32(a,uint32(l1)+36)
fc=e4
fd=aR
fe=kM
goto am
al: *_i32(a,uint32(l1)+36)=cc
*_i32(a,uint32(l1)+32)=cb
k8= *_i32(a,uint32(l1)+12)
fc=cb
fd=k8
fe=cc
goto am
db:kN= *_i32(a,uint32(l1)+24)
e5=Fn16168(m,s,kN,0)
a=m.M
kO=m.ExcPending
if kO!=0{goto a
}
if e5!=0{cb=e5
cc=f
goto al
}
kP= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(c)+144)=kP
Fn16140(m,l0,9,9740508,c+144)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
d=0
goto c
dk:kZ= *_i32(a,uint32(s)+56)
k0= *_i32(a,uint32(kZ+aT))
k1= *_i32(a,uint32(k0)+8)
aV=k1
goto df
dd:kU= *_i32(a,uint32(e9)+12)
kV=Fn15581(m,kU,ag)
a=m.M
if kV!=0{goto dk
}
kW= *_i32(a,uint32(s)+60)
ca=kW
goto de
dg:k2= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(c)+176)=k2
Fn16140(m,l0,19,9740001,c+176)
a=m.M
k3=m.ExcPending
if k3!=0{goto a
}
d=0
goto c
aV:cv=0
goto C
p:lQ= *_i32(a,uint32(l0)+8)
if lQ!=0{goto dl
}
fv= *_i32(a,uint32(l1)+8)
if fv== -1{b=aj
goto b
}
fw= *_i32(a,uint32(l0)+16)
if fw==0{b=aj
goto b
}
lR= *_i32(a,uint32(fw))
if lR!=1{goto dm
}
cn= *_i32(a,uint32(l0)+20)
fx=1
fy=cn-fx
*_i32(a,uint32(l0)+20)=fy
fz= *_i32(a,uint32(l0)+28)
if cn!=fx{goto dn
}
fA=0
do: *_i32(a,uint32(l0)+16)=fA
fB=fz+fy<<2
fC= *_i32(a,uint32(fB))
*_i32(a,uint32(fB))=0
co= *_i32(a,uint32(fC)+4)
if co!=0{goto dp
}
dq:Fn16145(m,l0,fC)
a=m.M
lW=m.ExcPending
if lW!=0{goto a
}
b=aj
goto b
e:lN= *_i32(a,uint32(e)+8)
lO=Fn16250(m,l0,lN+p*40)
a=m.M
lP=m.ExcPending
if lP!=0{goto a
}
aj=lO
goto p
f:ci= *_i32(a,uint32(e)+8)
lA= *_i32(a,uint32(ci+fh))
if lA!=17{p=o
goto e
}
fq=ci+ce*40
lB= *_i32(a,uint32(fq))
if lB!=17{p=o
goto e
}
fr= *_i32(a,uint32(fq)+4)
if fr== -1{p=o
goto e
}
aW=ci+fr*40
lC= *_i32(a,uint32(aW))
if lC!=13{p=o
goto e
}
lD= *_i32(a,uint32(aW)+28)
if lD!=0{p=o
goto e
}
lE= *_i32(a,uint32(aW)+12)
if lE!=0{p=o
goto e
}
aX= *_i32(a,uint32(aW)+24)
if aX==0{p=o
goto e
}
fs=8465618
if aX==fs{goto dr
}
if aX==0{goto ds
}
cj=aX
ck=fs
dt:ft=int32(*_u8(a,uint32(cj)))
lF=int32(*_u8(a,uint32(ck)))
if ft!=lF{goto du
}
fu=1
if ft!=0{cj=cj+fu
ck=ck+fu
goto dt
}
aY=1
y:cl= *_i32(a,uint32(l1)+4)
if aY!=0{goto dv
}
if cl== -1{aj=0
goto p
}
p=cl
goto e
aR:lt= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[lt].(func(*base.Module,int32))(m,fn)
a=m.M
lu=m.ExcPending
if lu!=0{goto a
}
goto aS
aT:lv= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[lv].(func(*base.Module,int32))(m,fo)
a=m.M
lw=m.ExcPending
if lw!=0{goto a
}
goto aU
dr:aY=1
goto y
ds:aY=0
goto y
du:aY=0
goto y
dv: *_i32(a,uint32(c)+236)=0
lG= *_i32(a,uint32(e)+8)
A=Fn16265(m,l0,lG+cl*40,c+236)
a=m.M
lH=m.ExcPending
if lH!=0{goto a
}
lI= *_i32(a,uint32(l0)+8)
if lI!=0{g=1
h=A
goto d
}
Q=2
cm= *_i32(a,uint32(l0)+16)
if cm==0{g=Q
h=A
goto d
}
lJ= *_i32(a,uint32(cm))
if lJ!=1{g=Q
h=A
goto d
}
aZ= *_i32(a,uint32(cm)+4)
if aZ==0{g=Q
h=A
goto d
}
lK= *_i32(a,uint32(aZ)+8)
if lK==0{g=Q
h=A
goto d
}
lL= *_i32(a,uint32(aZ))
if lL<2{g=Q
h=A
goto d
}
Fn16266(m,aZ)
a=m.M
lM=m.ExcPending
if lM!=0{goto a
}
g=Q
h=A
goto d
dl:d=0
goto c
dm: *_i32(a,uint32(c)+208)=8922361
Fn16140(m,l0,11,9742251,c+208)
a=m.M
lS=m.ExcPending
if lS!=0{goto a
}
d=0
goto c
dn:lT= *_i32(a,uint32(fz+cn<<2-8))
fA=lT
goto do
dp:fD=1
lU= *_i32(a,uint32(co))
Fn16267(m,l0,co,fv,fD,lU,fD)
a=m.M
lV=m.ExcPending
if lV!=0{goto a
}
goto dq
aP:S=0
goto D
aO:mG=Fn16148(m,l0,cp)
a=m.M
l7=m.ExcPending
if l7!=0{goto a
}
l8= *_i32(a,uint32(l0)+12)
Fn16146(m,l8,cp)
a=m.M
l9=m.ExcPending
if l9!=0{goto a
}
cq= *_i32(a,uint32(l0)+16)
if cq==0{goto an
}
ma= *_i32(a,uint32(cq))
if ma==3{cs=cq
goto ao
}
Fn16188(m,l0,1)
a=m.M
mb=m.ExcPending
if mb!=0{goto a
}
cr= *_i32(a,uint32(l0)+16)
if cr==0{goto an
}
mc= *_i32(a,uint32(cr))
if mc==3{cs=cr
goto ao
}
an: *_i32(a,uint32(R)+16)=8922361
Fn16140(m,l0,11,9742251,R+16)
a=m.M
md=m.ExcPending
if md!=0{goto a
}
goto F
aM:l5= *_i32(a,uint32(fH+a0<<2-8))
fI=l5
goto aN
ao:mH= *_f64(a,uint32(cs)+16)
*_f64(a,uint32(cs)+16)=base.F64_sub(mH,mG)
goto F
aJ:ml= *_i32(a,uint32(e)+8)
mm=Fn16250(m,l0,ml+fM*40)
a=m.M
mn=m.ExcPending
if mn!=0{goto a
}
mo= *_i32(a,uint32(l0)+8)
if mo!=0{goto z
}
fN=mm+cw
goto aK
}
func Fn16263(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var w,gB,gC,gD,W,c5,gE,gF,j,x,q,ay,aW,bw,aX,c6 int32
var c7,c8,gG,c9,da,gH,U,db,bx,by,dc,gI,dd,aY,gJ,de int32
var df,dg,aZ,dh,gK,di,bz,bA,bB,dj,gL,dk,az,gM,bC,dl int32
var aA,ah,dm,dn,do,dp,dq,dr,bD,ds,dt,bE,du,dv,bF,dw int32
var dx,dy,dz,bG,bH,bI,bJ,dA,dB,bK,dC,dD,dE,X,dF,bL int32
var dG,gN,gO,gP,gQ,gR,gS,dH,bM,bN,dI,gT,ai,gU,gV,gW int32
var bO,gX,gY,y,Y,V,bP,dJ,dK,gZ,z,A,I,t,a0,g0 int32
var g1,dL,dM,P,g2,bQ,Q,g3,dN,dO,g4,bR,g5,bS,dP,dQ int32
var h,i,B,R,a1,r,g6,dR,dS,a2,bT,s,bU,g7,g8,g9 int32
var ha,a3,hb,g,dT,bV,dU,J,c,d,a4,bW,dV,hc,b,hd int32
var p,S,Z,he,hf,bX,bY,hg,hh,dW,aB,hi,dX,dY,bZ,hj int32
var b0,dZ,hk,hl,d0,d1,a5,a6,a7,u,a8,aj,a9,ba,hm,d2 int32
var aC,hn,d3,d4,b1,ho,b2,d5,hp,aD,aa,ap,b3,d6,d7,bb int32
var hq,d8,d9,b4,ea,b5,K,hr,hs,b6,b7,ht,hu,C,D,hv int32
var hw,bc,eb,bd,ec,ed,ee,L,ef,eg,be,eh,ei,ej,ek,ak int32
var el,em,en,eo,ep,eq,er,es,et,b8,eu,ev,hx,hy,hz,hA int32
var hB,hC,hD,ew,ex,b9,aq,ey,ez,eA,eB,eC,eD,eE,eF,eG int32
var ca,eH,eI,hE,hF,hG,hH,hI,hJ,hK,eJ,eK,cb,ab,ac,cc int32
var cd,hL,hM,hN,hO,ce,cf,hP,hQ,eL,cg,al,l,o,T,ad int32
var hR,hS,ch,ci,hT,hU,eM,aE,hV,eN,eO,cj,hW,ck,eP,hX int32
var hY,eQ,eR,bf,bg,bh,v,bi,am,bj,bk,hZ,eS,aF,h0,eT int32
var eU,cl,h1,cm,eV,h2,aG,ae,ar,cn,eW,eX,bl,h3,eY,eZ int32
var co,e0,cp,N,h4,h5,cq,cr,h6,h7,E,F,h8,h9,bm,e1 int32
var bn,e2,e3,e4,O,e5,e6,bo,e7,e8,e9,fa,an,fb,fc,fd int32
var fe,ff,fg,fh,fi,fj,cs,fk,fl,ia,ib,ic,id,ie,ig,ih int32
var fm,fn,ct,as,fo,fp,fq,fr,fs,ft,fu,fv,fw,cu,fx,fy int32
var ii,ij,ik,il,im,in,io,fz,fA,cv,af,ag,cw,cx,ip,iq int32
var ir,is,cy,cz,it,iu,fB,cA,ao,n,aH,fC,iv,iw,ix,fD int32
var iy,iz,iA,iB,iC,iD,iE,iF,iG,fE,fF,iH,iI,iJ,iK,iL int32
var fG,iM,iN,iO,iP,iQ,iR,iS,fH,iT,iU,iV,iW,iX,fI,iY int32
var iZ,i0,i1,i2,i3,cB,cC,cD,fJ,i4,fK,aI,fL,i5,i6,i7 int32
var i8,i9,cE,fM,ja,jb,jc,jd,je,fN,cF,cG,cH,fO,jf,fP int32
var aJ,fQ,jg,jh,ji,jj,jk,fR,jl,jm,jn,jo,jp,jq,jr,fS int32
var js,jt,ju,jv,jw,fT,cI,cJ,cK,fU,jx,fV,aK,fW,jy,jz int32
var jA,jB,jC,cL,cM,cN,cO,fX,jD,fY,aL,bp,jE,fZ,jF,jG int32
var bq,cP,cQ,f0,jH,f1,aM,f2,jI,jJ,jK,cR,cS,cT,f3,jL int32
var f4,aN,cU,f5,jM,jN,jO,jP,jQ,cV,cW,cX,f6,jR,f7,aO int32
var f8,jS,jT,jU,jV,jW,jX,jY,jZ,cY,cZ,c0,f9,j0,ga,aP int32
var gb,j1,j2,j3,j4,j5,j6,j7,j8,j9,e,f,gc,ka,kb,gd int32
var kc,kd,ke,kf,ge,kg,kh,br,bs,ki,gf,c1,gg,kj,kk,kl int32
var gh,km,kn,gi,c2,c3,aQ,aR,aS,ko,k,G,H,kp,gj,gk int32
var gl,kq,kr,ks,bt,kt,ku,at,gm,gn,gp,c4,gq,aT,kv,au int32
var kw,gr,kx,gs,ky,kz,gt,kA,kB,kC,kD,kE,av,gu,kF,gv int32
var kG,kH,kI,kJ,gw,aU,aw,gx,kK,kL,gy,kM,bu,gz,kN,kO int32
var kP,bv,kQ,gA,kR,kS,ax int32
var aV float64
w=0
gB=m.G0
gC=m.G4
if gB-gC<65536{goto ao
}
gD=m.G0
W=gD-48
m.G0=W
c5= *_i32(a,uint32(l0)+16)
if c5!=0{goto ap
}
aq: *_i32(a,uint32(W))=8922361
Fn16140(m,l0,11,9742251,W)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
ax=0
r:m.G0=W+48
return ax
ao:base.Wasm_trap_unreachable()
for{}
ar:j= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l1)+28)
q= *_i32(a,uint32(l1)+24)
ay= *_i32(a,uint32(l1)+20)
aW= *_i32(a,uint32(l1)+16)
bw= *_i32(a,uint32(l1)+12)
aX= *_i32(a,uint32(l0)+20)
if 0<aX{goto as
}
U=w
at:if q==0{y=w
goto L
}
if j!=0{goto au
}
av:Fn16146(m,j,U)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
*_i32(a,uint32(W)+32)=q
Fn16140(m,l0,19,9740001,W+32)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
ax=0
goto r
ap:gE= *_i32(a,uint32(c5))
if gE==1{goto ar
}
goto aq
a:return 0
as:c6=1
c7=aX-c6
*_i32(a,uint32(l0)+20)=c7
c8= *_i32(a,uint32(l0)+28)
if aX!=c6{goto aw
}
c9=w
ax: *_i32(a,uint32(l0)+16)=c9
da=c8+c7<<2
gH= *_i32(a,uint32(da))
*_i32(a,uint32(da))=0
U=gH
goto at
aw:gG= *_i32(a,uint32(c8+aX<<2-8))
c9=gG
goto ax
L:Y=0
V=10464
switch bw-1{case 0:z=l3
A=Y
I=10465
t=V
goto h
case 1:goto ay
case 2:goto az
case 3:goto aA
case 4:goto aB
case 5:goto aC
case 6:goto aD
case 7:goto aE
case 8:goto aF
case 9:goto aG
case 10:goto aH
case 11:goto aI
case 12:goto aJ
default:}
Fn16146(m,j,U)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
ax=0
goto r
au:db=8792038
if q==db{goto aK
}
if q==0{goto aL
}
bx=q
by=db
aM:dc=int32(*_u8(a,uint32(bx)))
gI=int32(*_u8(a,uint32(by)))
if dc!=gI{goto aN
}
dd=1
if dc!=0{bx=bx+dd
by=by+dd
goto aM
}
aY=1
M:if aY!=0{y=8994066
goto L
}
gJ= *_i32(a,uint32(j)+56)
if gJ==0{goto aa
}
de= *_i32(a,uint32(j)+60)
if de<=0{goto aa
}
df=0
dg=de
aZ=df
dh=df
aO:gK= *_i32(a,uint32(j)+56)
di= *_i32(a,uint32(gK+aZ))
if di!=0{goto aP
}
bC=dg
aQ:dl=dh+1
if dl<bC{dg=bC
aZ=aZ+4
dh=dl
goto aO
}
aa:aA= *_i32(a,uint32(j)+88)
ah=0
if aA==ah{ai=ah
goto o
}
if q==0{ai=ah
goto o
}
dm= *_i32(a,uint32(aA)+4)
if dm==0{ai=ah
goto o
}
dn= *_i32(a,uint32(aA)+16)
do=base.I32_rotl(dn,int32(15))
dp=dn^15104
dq=int32(*_u8(a,uint32(q)))
if dq!=0{goto aR
}
bF=dp
dw=do
aS:dx= *_i32(a,uint32(aA))
dy=bF*81
dz=7
bG=5
bH=base.I32_rotl(dy+base.I32_rotl(dw+bF*9,dz)*bG,dz)*bG
bI=bH^dy+base.I32_rotl(bH,int32(14))
bJ=bI^bH+base.I32_rotl(bI,int32(26))
dA=bJ^bI+base.I32_rotl(bJ,bG)
dB=dA^bJ+base.I32_rotl(dA,int32(24))
bK=dm-1
dC=dB&bK
dD=dx+dC*20
dE= *_i32(a,uint32(dD))
if dE==0{ai=ah
goto o
}
X=dD
dF=dE
bL=0
aT:if dF!=dB|-2147483648{goto N
}
dG= *_i32(a,uint32(X)+4)
gN= *_i32(a,uint32(aA)+12)
if gN==0{goto O
}
if q!=dG{goto O
}
gO= *_i32(a,uint32(X)+8)
if gO!=0{goto O
}
gP= *_i32(a,uint32(X)+12)
if gP==0{goto ab
}
O:gQ=Fn37990(m,dG,q)
a=m.M
if gQ!=0{goto N
}
gR= *_i32(a,uint32(X)+8)
if gR!=0{goto N
}
gS= *_i32(a,uint32(X)+12)
if gS==0{goto ab
}
N:dH=bL+(dC+1)
if dH&bK!=0{goto aU
}
bM=dx
aV:bN= *_i32(a,uint32(bM))
if bN==0{ai=ah
goto o
}
dI=bL+1
if uint32(dI)<=uint32((dH-bN)&bK){X=bM
dF=bN
bL=dI
goto aT
}
ai=ah
o:bO=ai
aW:if bO!=0{y=bO
goto L
}
goto av
aK:aY=1
goto M
aL:aY=0
goto M
aN:aY=0
goto M
aX:gU= *_i32(a,uint32(j)+56)
gV= *_i32(a,uint32(gU+aZ))
gW= *_i32(a,uint32(gV)+8)
bO=gW
goto aW
aP:bz= *_i32(a,uint32(di)+12)
if bz==q{goto aY
}
if bz==0{goto aZ
}
if q==0{goto a0
}
bA=bz
bB=q
a1:dj=int32(*_u8(a,uint32(bA)))
gL=int32(*_u8(a,uint32(bB)))
if dj!=gL{goto a2
}
dk=1
if dj!=0{bA=bA+dk
bB=bB+dk
goto a1
}
az=1
w:if az!=0{goto aX
}
gM= *_i32(a,uint32(j)+60)
bC=gM
goto aQ
aY:az=1
goto w
aZ:az=0
goto w
a0:az=0
goto w
a2:az=0
goto w
aR:dr=dq
bD=q+1
ds=dp
dt=do
a3:bE=(ds+dr&255)*9
du=base.I32_rotl(bE+dt,int32(7))*5
dv=int32(*_u8(a,uint32(bD)))
if dv!=0{dr=dv
bD=bD+1
ds=bE
dt=du
goto a3
}
bF=bE
dw=du
goto aS
a4:gT= *_i32(a,uint32(X)+16)
ai=gT
goto o
ab:goto a4
aU:bM=X+20
goto aV
h:a0= *_i32(a,uint32(U)+4)
if a0!=0{goto a5
}
a6:Fn16145(m,l0,U)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
ax=0
goto r
ay:z=l3
A=Y
I=10479
t=V
goto h
aJ:z=0
A=Y
I=10478
t=10466
goto h
aI:z=l3
A=Y
I=10477
t=V
goto h
aH:z=l3
A=Y
I=10476
t=V
goto h
aG:z=l3
A=Y
I=10475
t=V
goto h
aF:z=0
A=Y
I=10474
t=10466
goto h
aE:z=0
A=l2
I=10473
t=V
goto h
aD:z=0
A=l2
I=10472
t=V
goto h
aC:z=0
A=l2
I=10471
t=V
goto h
aB:z=0
A=l2
I=10470
t=V
goto h
aA:if ay!=0{goto a7
}
bP=10469
a8:if aW!=3{goto a9
}
dJ=bP
ba:if aW==5{goto bb
}
dK=dJ
bc:z=0
A=l2
I=dK
t=10466
goto h
az:z=0
A=Y
I=10467
t=10466
goto h
a7:bP=10468
goto a8
a9:dJ=10468
goto ba
bb:dK=bP
goto bc
bd:dL= *_i32(a,uint32(l1)+8)
if dL== -1{goto be
}
P=1
g2= *_i32(a,uint32(l0)+32)
bQ= *_i32(a,uint32(g2)+8)
Q=bQ+dL*40
g3= *_i32(a,uint32(Q))
if uint32(P)<uint32(g3-15){h=w
i=P
B=Q
R=P
goto j
}
dN= *_i32(a,uint32(Q)+8)
if dN== -1{h=w
i=P
B=Q
R=1
goto j
}
dO=bQ+dN*40
g4= *_i32(a,uint32(dO))
if g4!=11{h=w
i=P
B=Q
R=1
goto j
}
bR= *_i32(a,uint32(dO)+24)
if bR==0{h=w
i=P
B=Q
R=1
goto j
}
g5= *_i32(a,uint32(bR))
if g5!=3{h=w
i=P
B=Q
R=1
goto j
}
aV= *_f64(a,uint32(bR)+16)
if base.F64_gt(aV,float64(-2.147483648e+09))==0{h=w
i=P
B=Q
R=1
goto j
}
if base.F64_lt(aV,float64(2.147483647e+09))==0{h=w
i=P
B=Q
R=1
goto j
}
bS=base.I32_trunc_sat_f64_s(aV)
if base.F64_ne(base.F64_trunc(aV),aV)!=0{h=bS
i=P
B=Q
R=1
goto j
}
dP= *_i32(a,uint32(Q)+4)
if dP== -1{goto bf
}
h=bS
i=P
B=bQ+dP*40
R=0
j:a1=0
r=base.B2i32(B==a1)&base.B2i32(l4!=a1)
g6= *_i32(a,uint32(j)+4)
dR=3
dS=bw-dR
a2=a1
bT=a1
s=w
bU=w
bg:g7= *_i32(a,uint32(l0)+8)
if g7!=0{k=a2
G=bT
H=s
goto i
}
g8= *_i32(a,uint32(a0)+8)
g9= *_i32(a,uint32(g8+bU<<2))
*_i32(a,uint32(j)+4)=g9
if a2==0{goto bh
}
g=a2
bi:dT=bU+1
bV=0
dU=bV
J=bT
c=bV
d=bV
bj:a4= *_i32(a,uint32(l0)+12)
bW= *_i32(a,uint32(a4)+204)
if bW!=0{goto bk
}
bl:b=m.T0[I].(func(*base.Module,int32,int32)int32)(m,l0,dU)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
if b==0{goto s
}
if A==0{goto P
}
p= *_i32(a,uint32(A))
if p==0{goto P
}
if b==p{goto s
}
if J&255!=0{goto P
}
S=0
if p==S{goto bm
}
if b==0{goto bn
}
if p==b{goto bo
}
Z=1
he= *_i32(a,uint32(p)+4)
switch he-Z{case 0:goto bp
case 1:goto bq
case 2,3,6,7:goto br
default:u=p
a8=S
aj=S
a9=Z
case 17:al=Z
goto k
}
Q:ba= *_i32(a,uint32(b)+4)
if 18<uint32(ba){aD=S
goto t
}
if int32(1)<<(uint(ba)%32)&408==0{goto bs
}
d2= *_i32(a,uint32(b)+28)
if d2!=0{goto bt
}
d4=b
bu:b1= *_i32(a,uint32(d4)+20)
if b1==0{aD=b
goto t
}
ho= *_i32(a,uint32(b1)+4)
if ho!=1{aD=b
goto t
}
b2=b1
d5=2
bv:hp= *_i32(a,uint32(b2)+40)
if 0<=hp{aD=b
goto t
}
aa=b2
ap=d5
b3=b
ac:if aa==u{goto bw
}
if aj<2{goto R
}
if ap!=3{goto R
}
d9=u
bx:b4= *_i32(a,uint32(d9)+20)
if b4==0{goto R
}
if b4!=aa{d9=b4
goto bx
}
l=1
c:if 0<=l{goto s
}
P:if z==0{goto S
}
o= *_i32(a,uint32(z))
if o==0{goto S
}
if b==o{goto s
}
if J&255!=0{goto S
}
T=0
if b==T{goto by
}
if o==0{goto bz
}
if b==o{goto bA
}
ad=1
hR= *_i32(a,uint32(b)+4)
switch hR-ad{case 0:goto bB
case 1:goto bC
case 2,3,6,7:goto bD
default:v=b
bi=T
am=T
bj=ad
case 17:ao=ad
goto l
}
T:bk= *_i32(a,uint32(o)+4)
if 18<uint32(bk){aG=T
goto u
}
if int32(1)<<(uint(bk)%32)&408==0{goto bE
}
eS= *_i32(a,uint32(o)+28)
if eS!=0{goto bF
}
eU=o
bG:cl= *_i32(a,uint32(eU)+20)
if cl==0{aG=o
goto u
}
h1= *_i32(a,uint32(cl)+4)
if h1!=1{aG=o
goto u
}
cm=cl
eV=2
bH:h2= *_i32(a,uint32(cm)+40)
if 0<=h2{aG=o
goto u
}
ae=cm
ar=eV
cn=o
ad:if ae==v{goto bI
}
if am<2{goto U
}
if ar!=3{goto U
}
eZ=v
bJ:co= *_i32(a,uint32(eZ)+20)
if co==0{goto U
}
if co!=ae{eZ=co
goto bJ
}
n=1
d:if 0<=n{goto s
}
S:switch aW{case 0:goto bK
case 1:goto bL
case 2:goto bM
case 3:goto bN
default:e=c
f=d
case 5:goto bO
}
b:gc=J+1
ka= *_i32(a,uint32(l0)+8)
if ka==0{dU=b
J=gc
c=e
d=f
goto bj
}
k=g
G=gc
H=s
i:kp= *_i32(a,uint32(U)+8)
if kp==0{goto ae
}
gj= *_i32(a,uint32(U)+28)
if gj==0{goto ae
}
gk= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(gk)+8)=1
*_i32(a,uint32(gk)+28)=gj
gl=0
*_i32(a,uint32(U)+8)=gl
*_i32(a,uint32(U)+28)=gl
ae:Fn16146(m,j,U)
a=m.M
kq=m.ExcPending
if kq!=0{goto a
}
if H!=0{at=H
goto V
}
if k!=0{goto bP
}
bQ:ks= *(*int32)(unsafe.Add(a,_consts[40]))
bt=m.T0[ks].(func(*base.Module,int32)int32)(m,12)
a=m.M
kt=m.ExcPending
if kt!=0{goto a
}
if bt!=0{goto bR
}
Fn16138(m,l0)
a=m.M
ku=m.ExcPending
if ku!=0{goto a
}
at=0
V:if k==0{goto af
}
if k==at{goto af
}
gm= *_i32(a,uint32(k)+8)
if gm!=0{goto bS
}
bT:kI= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[kI].(func(*base.Module,int32))(m,k)
a=m.M
kJ=m.ExcPending
if kJ!=0{goto a
}
af:gw= *_i32(a,uint32(l0)+12)
if gw==0{goto W
}
aU= *_i32(a,uint32(gw)+200)
if aU==0{goto W
}
aw= *_i32(a,uint32(aU)+4)
if aw==0{goto W
}
*_i32(a,uint32(aw)+4)=at
gx=1
*_i32(a,uint32(aw))=gx
kK= *_i32(a,uint32(aw)+24)
*_i32(a,uint32(aU)+4)=kK
*_i32(a,uint32(aw)+24)=0
kL= *_i32(a,uint32(aU)+16)
*_i32(a,uint32(aU)+16)=kL-gx
bv=aw
X:Fn16145(m,l0,bv)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
*_i32(a,uint32(j)+4)=g6
gA= *_i32(a,uint32(j)+120)
if gA==0{ax=G
goto r
}
kR= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[kR].(func(*base.Module,int32))(m,gA)
a=m.M
kS=m.ExcPending
if kS!=0{goto a
}
*_i32(a,uint32(j)+120)=0
ax=G
goto r
a5:g0= *_i32(a,uint32(a0))
if 0<g0{goto bd
}
goto a6
be:dM=1
h=w
i=dM
B=w
R=dM
goto j
bf:dQ=0
h=bS
i=dQ
B=dQ
R=1
goto j
x:ko= *_i32(a,uint32(a0))
if dT<ko{a2=aQ
bT=aR
s=aS
bU=dT
goto bg
}
k=aQ
G=aR
H=aS
goto i
e:if s==0{goto bU
}
gh=m.T0[t].(func(*base.Module,int32,int32)int32)(m,s,g)
a=m.M
km=m.ExcPending
if km!=0{goto a
}
if gh==0{goto bV
}
gi=gh
bW:c2=gi
c3=g
bX:if l4==0{goto bY
}
k=c3
G=J+1
H=c2
goto i
f:Fn16138(m,l0)
a=m.M
kl=m.ExcPending
if kl!=0{goto a
}
goto e
g:c1=J+1
if s==0{goto bZ
}
gg=m.T0[t].(func(*base.Module,int32,int32)int32)(m,s,g)
a=m.M
kj=m.ExcPending
if kj!=0{goto a
}
if gg!=0{k=g
G=c1
H=gg
goto i
}
Fn16138(m,l0)
a=m.M
kk=m.ExcPending
if kk!=0{goto a
}
k=g
G=c1
H=0
goto i
b0:Fn16138(m,l0)
a=m.M
ki=m.ExcPending
if ki!=0{goto a
}
gf=0
k=gf
G=gf
H=s
goto i
bh:ha= *(*int32)(unsafe.Add(a,_consts[40]))
a3=m.T0[ha].(func(*base.Module,int32)int32)(m,12)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
if a3==0{goto b0
}
*_i32(a,uint32(a3)+8)=0
*_i64(a,uint32(a3))=0
g=a3
goto bi
bK:k=g
G=aW
H=s
goto i
b1:kb= *_i32(a,uint32(l0)+8)
if kb!=0{k=g
G=J
H=s
goto i
}
if B==0{goto ag
}
gd= *_i32(a,uint32(g))
if gd<=0{aQ=g
aR=J
aS=s
goto x
}
if R==0{goto b2
}
Fn16272(m,l0,B,g,1,gd,d)
a=m.M
kd=m.ExcPending
if kd!=0{goto a
}
b3:ke= *_i32(a,uint32(l0)+8)
if ke==0{goto ag
}
k=g
G=0
H=s
goto i
bk:dV= *_i32(a,uint32(a4)+208)
if!(uint32(bW-1)<uint32(dV)){*_i32(a,uint32(a4)+208)=dV+1
goto bl
}
*_i32(a,uint32(a4)+208)=bW
*_i32(a,uint32(W)+16)=9074634
Fn16140(m,l0,25,9742251,W+16)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
k=g
G=J
H=s
goto i
s:goto b1
bm:l= -2
goto c
bn:l= -2
goto c
bo:l=0
goto c
k:l=al
goto c
m:hv= *_i32(a,uint32(C)+28)
if hv==D{goto b4
}
hw= *_i32(a,uint32(C)+24)
if hw==D{goto b5
}
bc=0
eb= *_i32(a,uint32(C)+20)
if eb!=0{goto b6
}
L=bc
ef=C
b7:eg= *_i32(a,uint32(D)+20)
if eg!=0{goto b8
}
ek=D
ak=bc
b9:if ek!=ef{goto ca
}
if ak<=L{b9=D
aq=ak
goto ah
}
el=(ak-L)&7
if el==0{goto cb
}
em=ak
en=D
eo=el
cc:ep=1
eq=em-ep
er= *_i32(a,uint32(en)+20)
es=eo-ep
if es!=0{em=eq
en=er
eo=es
goto cc
}
et=eq
b8=er
cd:if 4294967288<uint32(L-ak){b9=b8
aq=L
goto ah
}
eu=et
ev=b8
ce:hx= *_i32(a,uint32(ev)+20)
hy= *_i32(a,uint32(hx)+20)
hz= *_i32(a,uint32(hy)+20)
hA= *_i32(a,uint32(hz)+20)
hB= *_i32(a,uint32(hA)+20)
hC= *_i32(a,uint32(hB)+20)
hD= *_i32(a,uint32(hC)+20)
ew= *_i32(a,uint32(hD)+20)
ex=eu-8
if L<ex{eu=ex
ev=ew
goto ce
}
b9=ew
aq=L
ah:if L<=aq{cb=C
goto ai
}
ey=(L-aq)&7
if ey==0{goto cf
}
ez=L
eA=C
eB=ey
cg:eC=1
eD=ez-eC
eE= *_i32(a,uint32(eA)+20)
eF=eB-eC
if eF!=0{ez=eD
eA=eE
eB=eF
goto cg
}
eG=eD
ca=eE
ch:if 4294967288<uint32(aq-L){cb=ca
goto ai
}
eH=eG
eI=ca
ci:hE= *_i32(a,uint32(eI)+20)
hF= *_i32(a,uint32(hE)+20)
hG= *_i32(a,uint32(hF)+20)
hH= *_i32(a,uint32(hG)+20)
hI= *_i32(a,uint32(hH)+20)
hJ= *_i32(a,uint32(hI)+20)
hK= *_i32(a,uint32(hJ)+20)
eJ= *_i32(a,uint32(hK)+20)
eK=eH-8
if aq<eK{eH=eK
eI=eJ
goto ci
}
cb=eJ
ai:ab=cb
ac=b9
cj:cc= *_i32(a,uint32(ac)+20)
cd= *_i32(a,uint32(ab)+20)
if cc==cd{goto ck
}
if cc==0{goto cl
}
if cd!=0{ab=cd
ac=cc
goto cj
}
l= -2
goto c
Y:C=b
D=p
goto m
y:u=a5
a8=p
aj=a6
a9=a7
goto Q
aj:a5=d0
a6=d1
a7=0
goto y
bq:hl= *_i32(a,uint32(p)+20)
d0=hl
d1=1
goto aj
br:dW= *_i32(a,uint32(p)+28)
if dW!=0{goto cm
}
dY=p
cn:bZ= *_i32(a,uint32(dY)+20)
if bZ==0{goto co
}
hj= *_i32(a,uint32(bZ)+4)
if hj!=1{goto cp
}
b0=bZ
dZ=2
cq:hk= *_i32(a,uint32(b0)+40)
if hk<0{d0=b0
d1=dZ
goto aj
}
a5=p
a6=0
a7=Z
goto y
bp:hf= *_i32(a,uint32(b)+4)
if hf!=1{goto cr
}
bX= *_i32(a,uint32(p)+40)
if 0<=bX{goto Y
}
bY= *_i32(a,uint32(b)+40)
if 0<=bY{goto Y
}
hg= *_i32(a,uint32(p)+32)
hh= *_i32(a,uint32(b)+32)
if hg!=hh{goto Y
}
if bY<bX{goto cs
}
if bY<=bX{goto ct
}
l= -1
goto c
cr:u=p
a8=S
aj=S
a9=Z
goto Q
cs:l=1
goto c
ct:u=p
a8=S
aj=S
a9=Z
goto Q
cm:aB=dW
cu:hi= *_i32(a,uint32(aB)+4)
if hi==1{b0=aB
dZ=3
goto cq
}
dX= *_i32(a,uint32(aB)+28)
if dX!=0{aB=dX
goto cu
}
dY=aB
goto cn
co:a5=p
a6=S
a7=Z
goto y
cp:a5=p
a6=S
a7=Z
goto y
z:hr= *_i32(a,uint32(u)+4)
if hr!=1{C=K
D=u
goto m
}
hs= *_i32(a,uint32(K)+4)
if hs!=1{C=K
D=u
goto m
}
b6= *_i32(a,uint32(u)+40)
if 0<=b6{C=K
D=u
goto m
}
b7= *_i32(a,uint32(K)+40)
if 0<=b7{C=K
D=u
goto m
}
ht= *_i32(a,uint32(u)+32)
hu= *_i32(a,uint32(K)+32)
if ht!=hu{C=K
D=u
goto m
}
if b7<b6{goto cv
}
if b7<=b6{C=K
D=u
goto m
}
l= -1
goto c
t:if a9!=0{K=b
goto z
}
aa=b
ap=0
b3=aD
goto ac
bs:if ba==2{hm= *_i32(a,uint32(b)+20)
aa=hm
ap=1
b3=b
goto ac
}
if ba!=18{aD=S
goto t
}
l=1
goto c
bt:aC=d2
cw:hn= *_i32(a,uint32(aC)+4)
if hn==1{b2=aC
d5=3
goto bv
}
d3= *_i32(a,uint32(aC)+28)
if d3!=0{aC=d3
goto cw
}
d4=aC
goto bu
bw:if ap==aj{goto cx
}
if aj<ap{goto cy
}
d8= -1
cz:l=d8
goto c
cx:d6=b3
cA:d7= -1
bb= *_i32(a,uint32(d6)+28)
if bb==0{al=d7
goto k
}
if bb==a8{goto cB
}
hq= *_i32(a,uint32(bb)+4)
if hq!=1{d6=bb
goto cA
}
al=d7
goto k
cB:l=1
goto c
cy:d8=1
goto cz
R:if aj!=3{K=aa
goto z
}
if ap<2{K=aa
goto z
}
ea=aa
cC:b5= *_i32(a,uint32(ea)+20)
if b5==0{K=aa
goto z
}
if b5!=u{ea=b5
goto cC
}
al= -1
goto k
cv:l=1
goto c
b4:l=1
goto c
b5:l= -1
goto c
b6:bd=eb
ec=bc
cD:if bd==D{al=1
goto k
}
ed=ec+1
ee= *_i32(a,uint32(bd)+20)
if ee!=0{bd=ee
ec=ed
goto cD
}
L=ed
ef=bd
goto b7
b8:be=eg
eh=bc
cE:if C==be{goto cF
}
ei=eh+1
ej= *_i32(a,uint32(be)+20)
if ej!=0{be=ej
eh=ei
goto cE
}
ek=be
ak=ei
goto b9
cF:l= -1
goto c
ca:l= -2
goto c
cb:et=ak
b8=D
goto cd
cf:eG=L
ca=C
goto ch
ck:hL= *_i32(a,uint32(ab)+28)
if ac==hL{al=1
goto k
}
hM= *_i32(a,uint32(ab)+24)
if hM==ac{goto cG
}
hN= *_i32(a,uint32(ac)+4)
if hN!=1{goto p
}
hO= *_i32(a,uint32(ab)+4)
if hO!=1{goto p
}
ce= *_i32(a,uint32(ac)+40)
if 0<=ce{goto p
}
cf= *_i32(a,uint32(ab)+40)
if 0<=cf{goto p
}
hP= *_i32(a,uint32(ac)+32)
hQ= *_i32(a,uint32(ab)+32)
if hP!=hQ{goto p
}
if cf<ce{goto cH
}
if cf<=ce{goto p
}
l= -1
goto c
cl:l= -2
goto c
cG:l= -1
goto c
p:eL=ac
cI:cg= *_i32(a,uint32(eL)+24)
if cg==0{goto cJ
}
if ab!=cg{eL=cg
goto cI
}
al=1
goto k
cH:l=1
goto c
cJ:l= -1
goto c
by:n= -2
goto d
bz:n= -2
goto d
bA:n=0
goto d
l:n=ao
goto d
n:h8= *_i32(a,uint32(E)+28)
if h8==F{goto cK
}
h9= *_i32(a,uint32(E)+24)
if h9==F{goto cL
}
bm=0
e1= *_i32(a,uint32(E)+20)
if e1!=0{goto cM
}
O=bm
e5=E
cN:e6= *_i32(a,uint32(F)+20)
if e6!=0{goto cO
}
fa=F
an=bm
cP:if fa!=e5{goto cQ
}
if an<=O{ct=F
as=an
goto ak
}
fb=(an-O)&7
if fb==0{goto cR
}
fc=an
fd=F
fe=fb
cS:ff=1
fg=fc-ff
fh= *_i32(a,uint32(fd)+20)
fi=fe-ff
if fi!=0{fc=fg
fd=fh
fe=fi
goto cS
}
fj=fg
cs=fh
cT:if 4294967288<uint32(O-an){ct=cs
as=O
goto ak
}
fk=fj
fl=cs
cU:ia= *_i32(a,uint32(fl)+20)
ib= *_i32(a,uint32(ia)+20)
ic= *_i32(a,uint32(ib)+20)
id= *_i32(a,uint32(ic)+20)
ie= *_i32(a,uint32(id)+20)
ig= *_i32(a,uint32(ie)+20)
ih= *_i32(a,uint32(ig)+20)
fm= *_i32(a,uint32(ih)+20)
fn=fk-8
if O<fn{fk=fn
fl=fm
goto cU
}
ct=fm
as=O
ak:if O<=as{cv=E
goto al
}
fo=(O-as)&7
if fo==0{goto cV
}
fp=O
fq=E
fr=fo
cW:fs=1
ft=fp-fs
fu= *_i32(a,uint32(fq)+20)
fv=fr-fs
if fv!=0{fp=ft
fq=fu
fr=fv
goto cW
}
fw=ft
cu=fu
cX:if 4294967288<uint32(as-O){cv=cu
goto al
}
fx=fw
fy=cu
cY:ii= *_i32(a,uint32(fy)+20)
ij= *_i32(a,uint32(ii)+20)
ik= *_i32(a,uint32(ij)+20)
il= *_i32(a,uint32(ik)+20)
im= *_i32(a,uint32(il)+20)
in= *_i32(a,uint32(im)+20)
io= *_i32(a,uint32(in)+20)
fz= *_i32(a,uint32(io)+20)
fA=fx-8
if as<fA{fx=fA
fy=fz
goto cY
}
cv=fz
al:af=cv
ag=ct
cZ:cw= *_i32(a,uint32(ag)+20)
cx= *_i32(a,uint32(af)+20)
if cw==cx{goto c0
}
if cw==0{goto c1
}
if cx!=0{af=cx
ag=cw
goto cZ
}
n= -2
goto d
Z:E=o
F=b
goto n
A:v=bf
bi=b
am=bg
bj=bh
goto T
am:bf=eQ
bg=eR
bh=0
goto A
bC:hY= *_i32(a,uint32(b)+20)
eQ=hY
eR=1
goto am
bD:eM= *_i32(a,uint32(b)+28)
if eM!=0{goto c2
}
eO=b
c3:cj= *_i32(a,uint32(eO)+20)
if cj==0{goto c4
}
hW= *_i32(a,uint32(cj)+4)
if hW!=1{goto c5
}
ck=cj
eP=2
c6:hX= *_i32(a,uint32(ck)+40)
if hX<0{eQ=ck
eR=eP
goto am
}
bf=b
bg=0
bh=ad
goto A
bB:hS= *_i32(a,uint32(o)+4)
if hS!=1{goto c7
}
ch= *_i32(a,uint32(b)+40)
if 0<=ch{goto Z
}
ci= *_i32(a,uint32(o)+40)
if 0<=ci{goto Z
}
hT= *_i32(a,uint32(b)+32)
hU= *_i32(a,uint32(o)+32)
if hT!=hU{goto Z
}
if ci<ch{goto c8
}
if ci<=ch{goto c9
}
n= -1
goto d
c7:v=b
bi=T
am=T
bj=ad
goto T
c8:n=1
goto d
c9:v=b
bi=T
am=T
bj=ad
goto T
c2:aE=eM
da:hV= *_i32(a,uint32(aE)+4)
if hV==1{ck=aE
eP=3
goto c6
}
eN= *_i32(a,uint32(aE)+28)
if eN!=0{aE=eN
goto da
}
eO=aE
goto c3
c4:bf=b
bg=T
bh=ad
goto A
c5:bf=b
bg=T
bh=ad
goto A
B:h4= *_i32(a,uint32(v)+4)
if h4!=1{E=N
F=v
goto n
}
h5= *_i32(a,uint32(N)+4)
if h5!=1{E=N
F=v
goto n
}
cq= *_i32(a,uint32(v)+40)
if 0<=cq{E=N
F=v
goto n
}
cr= *_i32(a,uint32(N)+40)
if 0<=cr{E=N
F=v
goto n
}
h6= *_i32(a,uint32(v)+32)
h7= *_i32(a,uint32(N)+32)
if h6!=h7{E=N
F=v
goto n
}
if cr<cq{goto db
}
if cr<=cq{E=N
F=v
goto n
}
n= -1
goto d
u:if bj!=0{N=o
goto B
}
ae=o
ar=0
cn=aG
goto ad
bE:if bk==2{hZ= *_i32(a,uint32(o)+20)
ae=hZ
ar=1
cn=o
goto ad
}
if bk!=18{aG=T
goto u
}
n=1
goto d
bF:aF=eS
dc:h0= *_i32(a,uint32(aF)+4)
if h0==1{cm=aF
eV=3
goto bH
}
eT= *_i32(a,uint32(aF)+28)
if eT!=0{aF=eT
goto dc
}
eU=aF
goto bG
bI:if ar==am{goto dd
}
if am<ar{goto de
}
eY= -1
df:n=eY
goto d
dd:eW=cn
dg:eX= -1
bl= *_i32(a,uint32(eW)+28)
if bl==0{ao=eX
goto l
}
if bl==bi{goto dh
}
h3= *_i32(a,uint32(bl)+4)
if h3!=1{eW=bl
goto dg
}
ao=eX
goto l
dh:n=1
goto d
de:eY=1
goto df
U:if am!=3{N=ae
goto B
}
if ar<2{N=ae
goto B
}
e0=ae
di:cp= *_i32(a,uint32(e0)+20)
if cp==0{N=ae
goto B
}
if cp!=v{e0=cp
goto di
}
ao= -1
goto l
db:n=1
goto d
cK:n=1
goto d
cL:n= -1
goto d
cM:bn=e1
e2=bm
dj:if bn==F{ao=1
goto l
}
e3=e2+1
e4= *_i32(a,uint32(bn)+20)
if e4!=0{bn=e4
e2=e3
goto dj
}
O=e3
e5=bn
goto cN
cO:bo=e6
e7=bm
dk:if E==bo{goto dl
}
e8=e7+1
e9= *_i32(a,uint32(bo)+20)
if e9!=0{bo=e9
e7=e8
goto dk
}
fa=bo
an=e8
goto cP
dl:n= -1
goto d
cQ:n= -2
goto d
cR:fj=an
cs=F
goto cT
cV:fw=O
cu=E
goto cX
c0:ip= *_i32(a,uint32(af)+28)
if ag==ip{ao=1
goto l
}
iq= *_i32(a,uint32(af)+24)
if iq==ag{goto dm
}
ir= *_i32(a,uint32(ag)+4)
if ir!=1{goto q
}
is= *_i32(a,uint32(af)+4)
if is!=1{goto q
}
cy= *_i32(a,uint32(ag)+40)
if 0<=cy{goto q
}
cz= *_i32(a,uint32(af)+40)
if 0<=cz{goto q
}
it= *_i32(a,uint32(ag)+32)
iu= *_i32(a,uint32(af)+32)
if it!=iu{goto q
}
if cz<cy{goto dn
}
if cz<=cy{goto q
}
n= -1
goto d
c1:n= -2
goto d
dm:n= -1
goto d
q:fB=ag
do:cA= *_i32(a,uint32(fB)+24)
if cA==0{goto dp
}
if af!=cA{fB=cA
goto do
}
ao=1
goto l
dn:n=1
goto d
dp:n= -1
goto d
v:e=c
f=1
goto b
bO:cL= *_i32(a,uint32(b)+4)
switch dS{case 0:goto dq
default:case 6:goto dr
}
if cL!=1{e=c
f=d
goto b
}
cR= *_i32(a,uint32(b)+8)
if x==cR{goto ds
}
if x==0{goto dt
}
if cR==0{goto du
}
cS=x
cT=cR
dv:f3=int32(*_u8(a,uint32(cS)))
jL=int32(*_u8(a,uint32(cT)))
if f3!=jL{goto dw
}
f4=1
if f3!=0{cS=cS+f4
cT=cT+f4
goto dv
}
aN=1
C:if aN==0{e=c
f=d
goto b
}
cU= *_i32(a,uint32(b)+36)
if q==0{goto dx
}
if cU==0{e=c
f=d
goto b
}
cV= *_i32(a,uint32(cU)+8)
if y==cV{goto dy
}
if y==0{goto dz
}
if cV==0{goto dA
}
cW=y
cX=cV
dB:f6=int32(*_u8(a,uint32(cW)))
jR=int32(*_u8(a,uint32(cX)))
if f6!=jR{goto dC
}
f7=1
if f6!=0{cW=cW+f7
cX=cX+f7
goto dB
}
aO=1
D:if aO==0{e=c
f=d
goto b
}
if i==0{goto dD
}
jU=Fn16161(m,g,b)
a=m.M
jV=m.ExcPending
if jV!=0{goto a
}
if jU<0{goto dE
}
dF:if r!=0{goto g
}
e=c
f=d
goto b
bN:cE= *_i32(a,uint32(b)+4)
switch dS{case 0:goto dG
default:case 6:goto dH
}
if cE!=1{e=c
f=d
goto b
}
if q==0{goto dI
}
fT= *_i32(a,uint32(b)+36)
if fT==0{e=c
f=d
goto b
}
cI= *_i32(a,uint32(fT)+8)
if y==cI{goto dJ
}
if y==0{goto dK
}
if cI==0{goto dL
}
cJ=y
cK=cI
dM:fU=int32(*_u8(a,uint32(cJ)))
jx=int32(*_u8(a,uint32(cK)))
if fU!=jx{goto dN
}
fV=1
if fU!=0{cJ=cJ+fV
cK=cK+fV
goto dM
}
aK=1
E:if aK==0{e=c
f=d
goto b
}
if i==0{goto dO
}
jA=Fn16161(m,g,b)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
if jA<0{goto dP
}
dQ:if r!=0{goto g
}
e=c
f=d
goto b
bM:i3= *_i32(a,uint32(b)+4)
if i3!=7{e=c
f=d
goto b
}
if x!=0{goto dR
}
dS:if i==0{goto dT
}
i7=Fn16161(m,g,b)
a=m.M
i8=m.ExcPending
if i8!=0{goto a
}
if i7<0{goto dU
}
dV:if r!=0{goto g
}
e=c
f=d
goto b
bL:aH= *_i32(a,uint32(b)+4)
if ay==0{goto dW
}
if aH==ay{goto dX
}
if ay!=dR{e=c
f=d
goto b
}
if aH!=4{e=c
f=d
goto b
}
if i==0{goto dY
}
i0=Fn16161(m,g,b)
a=m.M
i1=m.ExcPending
if i1!=0{goto a
}
if i0<0{goto dZ
}
d0:if r!=0{goto g
}
e=c
f=d
goto b
dW:if 18<uint32(aH){e=c
f=d
goto b
}
if int32(1)<<(uint(aH)%32)&9118==0{goto d1
}
if i==0{goto d2
}
iA=Fn16161(m,g,b)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
if iA<0{goto d3
}
d4:if r!=0{goto g
}
e=c
f=d
goto b
d5:if i==0{goto d6
}
iJ=Fn16161(m,g,b)
a=m.M
iK=m.ExcPending
if iK!=0{goto a
}
if iJ<0{goto d7
}
d8:if r!=0{goto g
}
goto v
d9:iD= *_i32(a,uint32(j)+4)
iE=Fn16159(m,g,iD,b)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
if iE<0{goto ea
}
eb:if r!=0{goto g
}
goto v
d1:if aH!=18{e=c
f=d
goto b
}
if bw!=9{goto d5
}
if i!=0{goto d9
}
fC=c+1
if fC!=h{e=fC
f=d
goto b
}
iv= *_i32(a,uint32(j)+4)
iw=Fn16159(m,g,iv,b)
a=m.M
ix=m.ExcPending
if ix!=0{goto a
}
if iw<0{goto f
}
goto e
d2:fD=c+1
if fD!=h{e=fD
f=d
goto b
}
iy=Fn16161(m,g,b)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
if iy<0{goto f
}
goto e
d3:Fn16138(m,l0)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
goto d4
ea:Fn16138(m,l0)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
goto eb
d6:fE=1
fF=c+fE
if fF!=h{e=fF
f=fE
goto b
}
iH=Fn16161(m,g,b)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
if iH<0{goto f
}
goto e
d7:Fn16138(m,l0)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
goto d8
dX:if ay==18{goto ec
}
if i==0{goto ed
}
iV=Fn16161(m,g,b)
a=m.M
iW=m.ExcPending
if iW!=0{goto a
}
if iV<0{goto ee
}
ef:if r!=0{goto g
}
e=c
f=d
goto b
ec:if i==0{goto eg
}
iP= *_i32(a,uint32(j)+4)
iQ=Fn16159(m,g,iP,b)
a=m.M
iR=m.ExcPending
if iR!=0{goto a
}
if iQ<0{goto eh
}
ei:if r!=0{goto g
}
goto v
eg:fG=c+1
if fG!=h{e=fG
f=d
goto b
}
iM= *_i32(a,uint32(j)+4)
iN=Fn16159(m,g,iM,b)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
if iN<0{goto f
}
goto e
eh:Fn16138(m,l0)
a=m.M
iS=m.ExcPending
if iS!=0{goto a
}
goto ei
ed:fH=c+1
if fH!=h{e=fH
f=d
goto b
}
iT=Fn16161(m,g,b)
a=m.M
iU=m.ExcPending
if iU!=0{goto a
}
if iT<0{goto f
}
goto e
ee:Fn16138(m,l0)
a=m.M
iX=m.ExcPending
if iX!=0{goto a
}
goto ef
dY:fI=c+1
if fI!=h{e=fI
f=d
goto b
}
iY=Fn16161(m,g,b)
a=m.M
iZ=m.ExcPending
if iZ!=0{goto a
}
if iY<0{goto f
}
goto e
dZ:Fn16138(m,l0)
a=m.M
i2=m.ExcPending
if i2!=0{goto a
}
goto d0
dR:cB= *_i32(a,uint32(b)+8)
if x==cB{goto ej
}
if x==0{goto ek
}
if cB==0{goto el
}
cC=x
cD=cB
em:fJ=int32(*_u8(a,uint32(cC)))
i4=int32(*_u8(a,uint32(cD)))
if fJ!=i4{goto en
}
fK=1
if fJ!=0{cC=cC+fK
cD=cD+fK
goto em
}
aI=1
F:if aI==0{e=c
f=d
goto b
}
goto dS
ej:aI=1
goto F
ek:aI=0
goto F
el:aI=0
goto F
en:aI=0
goto F
dT:fL=c+1
if fL!=h{e=fL
f=d
goto b
}
i5=Fn16161(m,g,b)
a=m.M
i6=m.ExcPending
if i6!=0{goto a
}
if i5<0{goto f
}
goto e
dU:Fn16138(m,l0)
a=m.M
i9=m.ExcPending
if i9!=0{goto a
}
goto dV
dH:if cE!=18{e=c
f=d
goto b
}
if i==0{goto eo
}
jo= *_i32(a,uint32(j)+4)
jp=Fn16159(m,g,jo,b)
a=m.M
jq=m.ExcPending
if jq!=0{goto a
}
if jp<0{goto ep
}
eq:if r!=0{goto g
}
goto v
dG:if cE!=2{e=c
f=d
goto b
}
if q==0{goto er
}
fN= *_i32(a,uint32(b)+36)
if fN==0{e=c
f=d
goto b
}
cF= *_i32(a,uint32(fN)+8)
if y==cF{goto es
}
if y==0{goto et
}
if cF==0{goto eu
}
cG=y
cH=cF
ev:fO=int32(*_u8(a,uint32(cG)))
jf=int32(*_u8(a,uint32(cH)))
if fO!=jf{goto ew
}
fP=1
if fO!=0{cG=cG+fP
cH=cH+fP
goto ev
}
aJ=1
G:if aJ==0{e=c
f=d
goto b
}
if i==0{goto ex
}
ji=Fn16161(m,g,b)
a=m.M
jj=m.ExcPending
if jj!=0{goto a
}
if ji<0{goto ey
}
ez:if r!=0{goto g
}
e=c
f=d
goto b
er:if i==0{goto eA
}
jc=Fn16161(m,g,b)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
if jc<0{goto eB
}
eC:if r!=0{goto g
}
e=c
f=d
goto b
eA:fM=c+1
if fM!=h{e=fM
f=d
goto b
}
ja=Fn16161(m,g,b)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
if ja<0{goto f
}
goto e
eB:Fn16138(m,l0)
a=m.M
je=m.ExcPending
if je!=0{goto a
}
goto eC
es:aJ=1
goto G
et:aJ=0
goto G
eu:aJ=0
goto G
ew:aJ=0
goto G
ex:fQ=c+1
if fQ!=h{e=fQ
f=d
goto b
}
jg=Fn16161(m,g,b)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
if jg<0{goto f
}
goto e
ey:Fn16138(m,l0)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
goto ez
eo:fR=c+1
if fR!=h{e=fR
f=d
goto b
}
jl= *_i32(a,uint32(j)+4)
jm=Fn16159(m,g,jl,b)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
if jm<0{goto f
}
goto e
ep:Fn16138(m,l0)
a=m.M
jr=m.ExcPending
if jr!=0{goto a
}
goto eq
dI:if i==0{goto eD
}
ju=Fn16161(m,g,b)
a=m.M
jv=m.ExcPending
if jv!=0{goto a
}
if ju<0{goto eE
}
eF:if r!=0{goto g
}
e=c
f=d
goto b
eD:fS=c+1
if fS!=h{e=fS
f=d
goto b
}
js=Fn16161(m,g,b)
a=m.M
jt=m.ExcPending
if jt!=0{goto a
}
if js<0{goto f
}
goto e
eE:Fn16138(m,l0)
a=m.M
jw=m.ExcPending
if jw!=0{goto a
}
goto eF
dJ:aK=1
goto E
dK:aK=0
goto E
dL:aK=0
goto E
dN:aK=0
goto E
dO:fW=c+1
if fW!=h{e=fW
f=d
goto b
}
jy=Fn16161(m,g,b)
a=m.M
jz=m.ExcPending
if jz!=0{goto a
}
if jy<0{goto f
}
goto e
dP:Fn16138(m,l0)
a=m.M
jC=m.ExcPending
if jC!=0{goto a
}
goto dQ
eG:j6= *_i32(a,uint32(j)+4)
j7=Fn16159(m,g,j6,b)
a=m.M
j8=m.ExcPending
if j8!=0{goto a
}
if j7<0{goto eH
}
eI:if r!=0{goto g
}
goto v
eJ:if bp==0{e=c
f=d
goto b
}
cY= *_i32(a,uint32(bp)+8)
if y==cY{goto eK
}
if y==0{goto eL
}
if cY==0{goto eM
}
cZ=y
c0=cY
eN:f9=int32(*_u8(a,uint32(cZ)))
j0=int32(*_u8(a,uint32(c0)))
if f9!=j0{goto eO
}
ga=1
if f9!=0{cZ=cZ+ga
c0=c0+ga
goto eN
}
aP=1
H:if aP==0{e=c
f=d
goto b
}
if i==0{goto eP
}
j3=Fn16161(m,g,b)
a=m.M
j4=m.ExcPending
if j4!=0{goto a
}
if j3<0{goto eQ
}
eR:if r==0{e=c
f=d
goto b
}
goto g
eS:jX=Fn16161(m,g,b)
a=m.M
jY=m.ExcPending
if jY!=0{goto a
}
if jX<0{goto eT
}
eU:if r!=0{goto g
}
e=c
f=d
goto b
dr:if cL!=18{e=c
f=d
goto b
}
bq= *_i32(a,uint32(b)+12)
if bq==0{e=c
f=d
goto b
}
if x==0{e=c
f=d
goto b
}
if bq==x{goto eV
}
if bq==0{goto eW
}
if x==0{goto eX
}
cP=bq
cQ=x
eY:f0=int32(*_u8(a,uint32(cP)))
jH=int32(*_u8(a,uint32(cQ)))
if f0!=jH{goto eZ
}
f1=1
if f0!=0{cP=cP+f1
cQ=cQ+f1
goto eY
}
aM=1
I:if aM==0{e=c
f=d
goto b
}
if i!=0{goto eG
}
f2=c+1
if f2!=h{e=f2
f=d
goto b
}
jI= *_i32(a,uint32(j)+4)
jJ=Fn16159(m,g,jI,b)
a=m.M
jK=m.ExcPending
if jK!=0{goto a
}
if 0<=jJ{goto e
}
goto f
dq:if cL!=2{e=c
f=d
goto b
}
cM= *_i32(a,uint32(b)+8)
if x==cM{goto e0
}
if x==0{goto e1
}
if cM==0{goto e2
}
cN=x
cO=cM
e3:fX=int32(*_u8(a,uint32(cN)))
jD=int32(*_u8(a,uint32(cO)))
if fX!=jD{goto e4
}
fY=1
if fX!=0{cN=cN+fY
cO=cO+fY
goto e3
}
aL=1
J:if aL==0{e=c
f=d
goto b
}
bp= *_i32(a,uint32(b)+36)
if q!=0{goto eJ
}
if bp!=0{goto e5
}
e6:if i!=0{goto eS
}
fZ=c+1
if fZ!=h{e=fZ
f=d
goto b
}
jF=Fn16161(m,g,b)
a=m.M
jG=m.ExcPending
if jG!=0{goto a
}
if jF<0{goto f
}
goto e
e0:aL=1
goto J
e1:aL=0
goto J
e2:aL=0
goto J
e4:aL=0
goto J
e5:jE= *_i32(a,uint32(bp)+12)
if jE!=0{e=c
f=d
goto b
}
goto e6
eV:aM=1
goto I
eW:aM=0
goto I
eX:aM=0
goto I
eZ:aM=0
goto I
ds:aN=1
goto C
dt:aN=0
goto C
du:aN=0
goto C
dw:aN=0
goto C
dx:if cU!=0{e=c
f=d
goto b
}
if i==0{goto e7
}
jO=Fn16161(m,g,b)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
if jO<0{goto e8
}
e9:if r!=0{goto g
}
e=c
f=d
goto b
e7:f5=c+1
if f5!=h{e=f5
f=d
goto b
}
jM=Fn16161(m,g,b)
a=m.M
jN=m.ExcPending
if jN!=0{goto a
}
if jM<0{goto f
}
goto e
e8:Fn16138(m,l0)
a=m.M
jQ=m.ExcPending
if jQ!=0{goto a
}
goto e9
dy:aO=1
goto D
dz:aO=0
goto D
dA:aO=0
goto D
dC:aO=0
goto D
dD:f8=c+1
if f8!=h{e=f8
f=d
goto b
}
jS=Fn16161(m,g,b)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
if jS<0{goto f
}
goto e
dE:Fn16138(m,l0)
a=m.M
jW=m.ExcPending
if jW!=0{goto a
}
goto dF
eT:Fn16138(m,l0)
a=m.M
jZ=m.ExcPending
if jZ!=0{goto a
}
goto eU
eK:aP=1
goto H
eL:aP=0
goto H
eM:aP=0
goto H
eO:aP=0
goto H
eP:gb=c+1
if gb!=h{e=gb
f=d
goto b
}
j1=Fn16161(m,g,b)
a=m.M
j2=m.ExcPending
if j2!=0{goto a
}
if j1<0{goto f
}
goto e
eQ:Fn16138(m,l0)
a=m.M
j5=m.ExcPending
if j5!=0{goto a
}
goto eR
eH:Fn16138(m,l0)
a=m.M
j9=m.ExcPending
if j9!=0{goto a
}
goto eI
ag:kf= *_i32(a,uint32(g))
if kf<=0{aQ=g
aR=J
aS=s
goto x
}
if s==0{goto fa
}
ge=m.T0[t].(func(*base.Module,int32,int32)int32)(m,s,g)
a=m.M
kg=m.ExcPending
if kg!=0{goto a
}
if ge!=0{br=g
bs=ge
goto an
}
Fn16138(m,l0)
a=m.M
kh=m.ExcPending
if kh!=0{goto a
}
br=g
bs=0
an:if l4!=0{k=br
G=J
H=bs
goto i
}
aQ=br
aR=J
aS=bs
goto x
b2:Fn16272(m,l0,B,g,h,h,d)
a=m.M
kc=m.ExcPending
if kc!=0{goto a
}
goto b3
fa:br=0
bs=g
goto an
bZ:k=0
G=c1
H=g
goto i
bU:c2=g
c3=0
goto bX
bV:Fn16138(m,l0)
a=m.M
kn=m.ExcPending
if kn!=0{goto a
}
gi=0
goto bW
bY:aQ=c3
aR=J+1
aS=c2
goto x
bP:kr= *_i32(a,uint32(k))
if kr==0{at=k
goto V
}
goto bQ
bR: *_i32(a,uint32(bt)+8)=0
*_i64(a,uint32(bt))=0
at=bt
goto V
bS:gn= *_i32(a,uint32(k))
if 0<gn{goto fb
}
gv=gm
fc:kG= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[kG].(func(*base.Module,int32))(m,gv)
a=m.M
kH=m.ExcPending
if kH!=0{goto a
}
goto bT
fb:gp=0
c4=gp
gq=gp
aT=gn
fd:kv= *_i32(a,uint32(k)+8)
au= *_i32(a,uint32(kv+c4))
if au==0{av=aT
goto K
}
kw= *_i32(a,uint32(au)+4)
if kw!=18{av=aT
goto K
}
gr= *_i32(a,uint32(au))
if gr==0{av=aT
goto K
}
kx= *_i32(a,uint32(gr)+4)
if kx==18{av=aT
goto K
}
gs= *_i32(a,uint32(au)+8)
if gs!=0{goto fe
}
ff:gt= *_i32(a,uint32(au)+12)
if gt!=0{goto fg
}
fh:kC= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[kC].(func(*base.Module,int32))(m,au)
a=m.M
kD=m.ExcPending
if kD!=0{goto a
}
kE= *_i32(a,uint32(k))
av=kE
K:gu=gq+1
if gu<av{c4=c4+4
gq=gu
aT=av
goto fd
}
kF= *_i32(a,uint32(k)+8)
gv=kF
goto fc
fe:ky= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[ky].(func(*base.Module,int32))(m,gs)
a=m.M
kz=m.ExcPending
if kz!=0{goto a
}
goto ff
fg:kA= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[kA].(func(*base.Module,int32))(m,gt)
a=m.M
kB=m.ExcPending
if kB!=0{goto a
}
goto fh
W:gy=Fn16165(m,at)
a=m.M
kM=m.ExcPending
if kM!=0{goto a
}
if gy!=0{bv=gy
goto X
}
*_i32(a,uint32(l0)+8)=15
bu= *_i32(a,uint32(l0)+12)
if bu==0{goto fi
}
gz=0
kN= *_i32(a,uint32(bu)+132)
kO= *_i32(a,uint32(bu)+128)
Fn15147(m,kN,gz,kO,12,bu+136)
a=m.M
kP=m.ExcPending
if kP!=0{goto a
}
bv=gz
goto X
fi:bv=0
goto X
}
func Fn16264(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aH,aI,aJ,h,aK,j,B,T,aL,U,aM,k,V,aN,aO,W int32
var aP,aQ,C,aR,s,D,aS,aT,aU,aV,X,aW,aX,aY,aZ,a0 int32
var a1,Y,a2,t,q,Z,u,v,aa,ab,a3,E,a4,ac,F,c int32
var a5,ad,ae,d,af,a6,a7,l,n,a8,a9,ba,bb,bc,bd,be int32
var ag,bf,bg,bh,ah,bi,bj,bk,bl,bm,bn,bo,G,bp,bq,ai int32
var br,bs,bt,bu,bv,bw,aj,bx,by,bz,bA,ak,bB,bC,bD,bE int32
var al,bF,bG,bH,bI,bJ,bK,am,bL,bM,bN,bO,bP,o,bQ,e int32
var H,an,I,bR,ao,bS,ap,w,bT,bU,bV,x,aq,J,K,ar int32
var bW,as,y,L,at,bX,bY,bZ,b0,N,b1,z,b2,b3,b4,b5 int32
var b6,b7,b8,g,b9,ca,cb,r,cc,au,av,cd,ce,O,aw,ax int32
var ay,cf,az,aA,aB,aC,A,P,cg,ch,ci,cj,ck,i,cl,cm int32
var p,Q,cn,R,aD,co,cp,S,aE,cq,cr,cs,ct,aF,cu,cv int32
var cw,cx,cy,b,aG,cz,f int32
aH=m.G0
aI=m.G4
if aH-aI<65536{goto q
}
aJ=m.G0
h=aJ-48
m.G0=h
aK= *_i32(a,uint32(l0)+8)
if aK!=0{f=0
goto c
}
j= *_i32(a,uint32(l0)+12)
B= *_i32(a,uint32(j)+204)
if B!=0{goto r
}
s:U= *_i32(a,uint32(j)+212)
if 5000<=U{goto t
}
*_i32(a,uint32(j)+212)=U+1
k= *_i32(a,uint32(l0)+32)
V= *_i32(a,uint32(l1))
switch V{case 0:b=V
goto b
default:case 7:goto u
case 8:goto v
case 9:goto w
case 10:goto x
case 11:goto y
case 16:goto z
case 17:goto A
}
cl=Fn16250(m,l0,l1)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
b=cl
b:aG= *_i32(a,uint32(l0)+12)
cz= *_i32(a,uint32(aG)+212)
*_i32(a,uint32(aG)+212)=cz-1
f=b
c:m.G0=h+48
return f
q:base.Wasm_trap_unreachable()
for{}
r:T= *_i32(a,uint32(j)+208)
if!(uint32(B-1)<uint32(T)){*_i32(a,uint32(j)+208)=T+1
goto s
}
*_i32(a,uint32(j)+208)=B
*_i32(a,uint32(h)+32)=9074634
Fn16140(m,l0,25,9742251,h+32)
a=m.M
aL=m.ExcPending
if aL==0{f=0
goto c
}
a:return 0
t: *_i32(a,uint32(h))=9074659
Fn16140(m,l0,26,9742251,h)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
f=0
goto c
l:f=0
goto c
m:aE= *_i32(a,uint32(l1)+8)
if aE!= -1{goto B
}
aF=S
C:cu= *_i32(a,uint32(l0)+12)
cv= *_i32(a,uint32(cu)+4)
cw=Fn16207(m,l0,cv)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
Fn16145(m,l0,cw)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
b=aF
goto b
n:Q= *_i32(a,uint32(l0)+16)
if Q==0{b=p
goto b
}
cn= *_i32(a,uint32(Q))
if cn!=1{b=p
goto b
}
R= *_i32(a,uint32(Q)+4)
if R==0{b=p
goto b
}
aD= *_i32(a,uint32(R))
if aD<2{b=p
goto b
}
co= *_i32(a,uint32(R)+8)
Fn16135(m,co,aD)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
b=p
goto b
z:bP=m.G0
o=bP-16
m.G0=o
bQ= *_i32(a,uint32(l0)+8)
if bQ!=0{i=0
goto e
}
e= *_i32(a,uint32(l1)+4)
if e== -1{r=0
goto o
}
H= *_i32(a,uint32(l0)+32)
an= *_i32(a,uint32(l1)+8)
if an== -1{g=e
goto d
}
I= *_i32(a,uint32(H)+8)
bR= *_i32(a,uint32(I+e*40))
if bR!=17{g=e
goto d
}
ao=I+an*40
bS= *_i32(a,uint32(ao))
if bS!=17{g=e
goto d
}
ap= *_i32(a,uint32(ao)+4)
if ap== -1{g=e
goto d
}
w=I+ap*40
bT= *_i32(a,uint32(w))
if bT!=13{g=e
goto d
}
bU= *_i32(a,uint32(w)+28)
if bU!=0{g=e
goto d
}
bV= *_i32(a,uint32(w)+12)
if bV!=0{g=e
goto d
}
x= *_i32(a,uint32(w)+24)
if x==0{g=e
goto d
}
aq=8465618
if x==aq{goto D
}
if x==0{goto E
}
J=x
K=aq
F:ar=int32(*_u8(a,uint32(J)))
bW=int32(*_u8(a,uint32(K)))
if ar!=bW{goto G
}
as=1
if ar!=0{J=J+as
K=K+as
goto F
}
y=1
i:L= *_i32(a,uint32(l1)+4)
if y!=0{goto H
}
if L== -1{r=0
goto o
}
g=L
d:b9= *_i32(a,uint32(H)+8)
ca=Fn16250(m,l0,b9+g*40)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
r=ca
o:cc= *_i32(a,uint32(l0)+8)
if cc!=0{goto I
}
au= *_i32(a,uint32(l1)+8)
if au== -1{i=r
goto e
}
av= *_i32(a,uint32(l0)+16)
if av==0{i=r
goto e
}
cd= *_i32(a,uint32(av))
if cd!=1{goto J
}
O= *_i32(a,uint32(l0)+20)
aw=1
ax=O-aw
*_i32(a,uint32(l0)+20)=ax
ay= *_i32(a,uint32(l0)+28)
if O!=aw{goto K
}
az=0
L: *_i32(a,uint32(l0)+16)=az
aA=ay+ax<<2
aB= *_i32(a,uint32(aA))
aC=0
*_i32(a,uint32(aA))=aC
A= *_i32(a,uint32(aB)+4)
if A==aC{goto p
}
P=1
Fn16267(m,l0,A,au,P,P,P)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *_i32(a,uint32(A))
if ch<=0{goto p
}
ci= *_i32(a,uint32(A)+8)
cj= *_i32(a,uint32(ci))
*_i32(a,uint32(l2))=cj
p:Fn16145(m,l0,aB)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
i=r
e:m.G0=o+16
b=i
goto b
A:am= *_i32(a,uint32(l1)+4)
if am== -1{goto M
}
bL= *_i32(a,uint32(k)+8)
bM=Fn16264(m,l0,bL+am*40,l2)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(l0)+8)
if bO==0{p=bM
goto n
}
f=0
goto c
y:bH= *_i32(a,uint32(l1)+24)
bI=Fn16192(m,l0,bH)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
Fn16145(m,l0,bI)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
b=0
goto b
x:ak= *_i32(a,uint32(l1)+4)
if ak== -1{goto N
}
bB= *_i32(a,uint32(k)+8)
bC=Fn16250(m,l0,bB+ak*40)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(l0)+8)
if bE!=0{goto O
}
al=0
bF=Fn16263(m,l0,l1,l2,al,al)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
b=bF+bC
goto b
w:aj= *_i32(a,uint32(l1)+4)
if aj== -1{goto P
}
bx= *_i32(a,uint32(k)+8)
by=Fn16250(m,l0,bx+aj*40)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(l0)+8)
if bA==0{S=by
goto m
}
goto l
v:Fn16206(m,l0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
b=0
goto b
u:aN= *_i32(a,uint32(k)+8)
aO= *_i32(a,uint32(l1)+4)
W=Fn16264(m,l0,aN+aO*40,l2)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l0)+8)
if aQ!=0{goto Q
}
C= *_i32(a,uint32(l0)+16)
if C==0{goto h
}
aR= *_i32(a,uint32(C))
if aR!=1{goto h
}
s= *_i32(a,uint32(C)+4)
if s==0{goto h
}
D= *_i32(a,uint32(s))
if D<=0{goto h
}
if D!=1{goto R
}
X=s
S:aW= *_i32(a,uint32(X)+8)
aX= *_i32(a,uint32(aW))
*_i32(a,uint32(l2))=aX
h:aY= *_i32(a,uint32(k)+8)
aZ= *_i32(a,uint32(l1)+8)
a0=Fn16264(m,l0,aY+aZ*40,l2)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Y=0
a2= *_i32(a,uint32(l0)+8)
if a2!=0{f=Y
goto c
}
t=0
q= *_i32(a,uint32(l0)+20)
if q<=t{l=t
n=t
goto f
}
Z=1
u=q-Z
*_i32(a,uint32(l0)+20)=u
v= *_i32(a,uint32(l0)+28)
if q==Z{goto T
}
E=2
a4= *_i32(a,uint32(v+q<<(uint(E)%32)-8))
*_i32(a,uint32(l0)+16)=a4
ac=q-E
*_i32(a,uint32(l0)+20)=ac
F=v+u<<(uint(E)%32)
c= *_i32(a,uint32(F))
*_i32(a,uint32(F))=0
if u!=1{goto U
}
ad=0
V: *_i32(a,uint32(l0)+16)=ad
ae=v+ac<<2
d= *_i32(a,uint32(ae))
af=0
*_i32(a,uint32(ae))=af
if d==af{goto W
}
a6= *_i32(a,uint32(d))
if a6!=1{l=d
n=c
goto f
}
if c==0{l=d
n=c
goto f
}
a7= *_i32(a,uint32(c))
if a7==1{goto X
}
l=d
n=c
f:a8= *_i32(a,uint32(l0)+12)
Fn16146(m,a8,l)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(l0)+12)
Fn16146(m,ba,n)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(h)+16)=8922361
Fn16140(m,l0,11,9742251,h+16)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
f=Y
goto c
Q:f=0
goto c
R:aS= *_i32(a,uint32(s)+8)
Fn16135(m,aS,D)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l0)+16)
aV= *_i32(a,uint32(aU)+4)
X=aV
goto S
X:bd= *_i32(a,uint32(l0)+12)
be= *_i32(a,uint32(bd)+204)
if be==0{goto j
}
ag= *_i32(a,uint32(d)+4)
if ag!=0{goto Y
}
Z:ah= *_i32(a,uint32(c)+4)
if ah==0{goto j
}
bi= *_i32(a,uint32(ah))
bj=Fn16227(m,l0,bi)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if 0<=bj{goto j
}
aa:bl= *_i32(a,uint32(l0)+12)
Fn16146(m,bl,d)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(l0)+12)
Fn16146(m,bn,c)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
b=W
goto b
T:aa=0
*_i32(a,uint32(l0)+16)=aa
ab=v+u<<2
a3= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=aa
l=t
n=a3
goto f
U:a5= *_i32(a,uint32(F-8))
ad=a5
goto V
W:l=0
n=c
goto f
j:G= *_i32(a,uint32(c)+4)
if G==0{goto k
}
bp= *_i32(a,uint32(G))
if bp==0{goto k
}
bq= *_i32(a,uint32(d)+4)
ai=Fn16162(m,bq,G)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(d)+4)=ai
if ai!=0{goto k
}
Fn16138(m,l0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
k:Fn16145(m,l0,d)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(l0)+12)
Fn16146(m,bu,c)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
b=W+a0
goto b
Y:bf= *_i32(a,uint32(ag))
bg=Fn16227(m,l0,bf)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg<0{goto aa
}
goto Z
P:S=0
goto m
N:b=0
goto b
O:f=0
goto c
M:p=0
goto n
D:y=1
goto i
E:y=0
goto i
G:y=0
goto i
H:at=0
*_i32(a,uint32(o)+12)=at
bX= *_i32(a,uint32(H)+8)
bY=Fn16265(m,l0,bX+L*40,o+12)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *_i32(a,uint32(l0)+8)
if b0!=0{i=at
goto e
}
N= *_i32(a,uint32(l0)+16)
if N==0{goto g
}
b1= *_i32(a,uint32(N))
if b1!=1{goto g
}
z= *_i32(a,uint32(N)+4)
if z==0{goto g
}
b2= *_i32(a,uint32(z)+8)
if b2==0{goto g
}
b3= *_i32(a,uint32(z))
if b3<2{goto g
}
Fn16266(m,z)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5= *_i32(a,uint32(l0)+16)
b6= *_i32(a,uint32(b5)+4)
b7= *_i32(a,uint32(b6)+8)
b8= *_i32(a,uint32(b7))
*_i32(a,uint32(l2))=b8
g:i=bY
goto e
I:i=0
goto e
J: *_i32(a,uint32(o))=8922361
Fn16140(m,l0,11,9742251,o)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
i=0
goto e
K:cf= *_i32(a,uint32(ay+O<<2-8))
az=cf
goto L
B:cq= *_i32(a,uint32(k)+8)
cr=Fn16250(m,l0,cq+aE*40)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct= *_i32(a,uint32(l0)+8)
if ct!=0{goto l
}
aF=cr+S
goto C
}
func Fn16265(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ac,ad,ae,f,af,g,r,A,ag,B,ah,h,C,ai,aj,D int32
var ak,al,s,am,n,t,an,ao,ap,E,aq,F,G,ar,as,at int32
var au,av,aw,H,ax,o,l,I,p,q,J,K,ay,u,az,L int32
var v,c,N,aA,O,P,d,Q,aB,aC,i,j,aD,aE,aF,aG int32
var aH,aI,aJ,R,aK,aL,aM,S,aN,aO,aP,aQ,aR,aS,aT,w int32
var aU,aV,T,aW,aX,aY,aZ,a0,a1,U,a2,a3,a4,a5,V,a6 int32
var a7,a8,a9,W,ba,bb,bc,bd,be,bf,X,bg,bh,bi,bj,bk int32
var bl,k,x,bm,y,Y,bn,bo,z,Z,bp,bq,br,bs,aa,bt int32
var bu,bv,bw,bx,b,ab,by,e int32
ac=m.G0
ad=m.G4
if ac-ad<65536{goto k
}
ae=m.G0
f=ae-48
m.G0=f
af= *_i32(a,uint32(l0)+8)
if af!=0{goto l
}
g= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(g)+204)
if r!=0{goto m
}
n:B= *_i32(a,uint32(g)+212)
if 5000<=B{goto o
}
*_i32(a,uint32(g)+212)=B+1
h= *_i32(a,uint32(l0)+32)
C= *_i32(a,uint32(l1))
switch C{case 0:b=C
goto b
default:case 7:goto p
case 8:goto q
case 9:goto r
case 10:goto s
case 11:goto t
case 17:goto u
}
bk=Fn16250(m,l0,l1)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
b=bk
b:ab= *_i32(a,uint32(l0)+12)
by= *_i32(a,uint32(ab)+212)
*_i32(a,uint32(ab)+212)=by-1
e=b
c:m.G0=f+48
return e
k:base.Wasm_trap_unreachable()
for{}
l:e=0
goto c
m:A= *_i32(a,uint32(g)+208)
if!(uint32(r-1)<uint32(A)){*_i32(a,uint32(g)+208)=A+1
goto n
}
*_i32(a,uint32(g)+208)=r
*_i32(a,uint32(f)+32)=9074634
Fn16140(m,l0,25,9742251,f+32)
a=m.M
ag=m.ExcPending
if ag==0{e=0
goto c
}
a:return 0
o: *_i32(a,uint32(f))=9074659
Fn16140(m,l0,26,9742251,f)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
e=0
goto c
h:e=0
goto c
i:Z= *_i32(a,uint32(l1)+8)
if Z!= -1{goto v
}
aa=z
w:bt= *_i32(a,uint32(l0)+12)
bu= *_i32(a,uint32(bt)+4)
bv=Fn16207(m,l0,bu)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Fn16145(m,l0,bv)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
b=aa
goto b
j:x= *_i32(a,uint32(l0)+16)
if x==0{b=k
goto b
}
bm= *_i32(a,uint32(x))
if bm!=1{b=k
goto b
}
y= *_i32(a,uint32(x)+4)
if y==0{b=k
goto b
}
Y= *_i32(a,uint32(y))
if Y<2{b=k
goto b
}
bn= *_i32(a,uint32(y)+8)
Fn16135(m,bn,Y)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
b=k
goto b
u:X= *_i32(a,uint32(l1)+4)
if X== -1{goto x
}
bg= *_i32(a,uint32(h)+8)
bh=Fn16265(m,l0,bg+X*40,l2)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(l0)+8)
if bj==0{k=bh
goto j
}
e=0
goto c
t:bc= *_i32(a,uint32(l1)+24)
bd=Fn16192(m,l0,bc)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn16145(m,l0,bd)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
b=0
goto b
s:V= *_i32(a,uint32(l1)+4)
if V== -1{goto y
}
a6= *_i32(a,uint32(h)+8)
a7=Fn16250(m,l0,a6+V*40)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(l0)+8)
if a9!=0{goto z
}
W=0
ba=Fn16263(m,l0,l1,W,l2,W)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
b=ba+a7
goto b
r:U= *_i32(a,uint32(l1)+4)
if U== -1{goto A
}
a2= *_i32(a,uint32(h)+8)
a3=Fn16250(m,l0,a2+U*40)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *_i32(a,uint32(l0)+8)
if a5==0{z=a3
goto i
}
goto h
q:Fn16206(m,l0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
b=0
goto b
p:ai= *_i32(a,uint32(h)+8)
aj= *_i32(a,uint32(l1)+4)
D=Fn16265(m,l0,ai+aj*40,l2)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l0)+8)
if al!=0{goto B
}
s= *_i32(a,uint32(l0)+16)
if s==0{goto e
}
am= *_i32(a,uint32(s))
if am!=1{goto e
}
n= *_i32(a,uint32(s)+4)
if n==0{goto e
}
t= *_i32(a,uint32(n))
if t<=0{goto e
}
if t!=1{goto C
}
F=n
G=1
D:ar= *_i32(a,uint32(F)+8)
as= *_i32(a,uint32(ar+G<<2-4))
*_i32(a,uint32(l2))=as
e:at= *_i32(a,uint32(h)+8)
au= *_i32(a,uint32(l1)+8)
av=Fn16265(m,l0,at+au*40,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
H=0
ax= *_i32(a,uint32(l0)+8)
if ax!=0{e=H
goto c
}
o=0
l= *_i32(a,uint32(l0)+20)
if l<=o{i=o
j=o
goto d
}
I=1
p=l-I
*_i32(a,uint32(l0)+20)=p
q= *_i32(a,uint32(l0)+28)
if l==I{goto E
}
u=2
az= *_i32(a,uint32(q+l<<(uint(u)%32)-8))
*_i32(a,uint32(l0)+16)=az
L=l-u
*_i32(a,uint32(l0)+20)=L
v=q+p<<(uint(u)%32)
c= *_i32(a,uint32(v))
N=0
*_i32(a,uint32(v))=N
if p!=1{goto F
}
O=N
G: *_i32(a,uint32(l0)+16)=O
P=q+L<<2
d= *_i32(a,uint32(P))
Q=0
*_i32(a,uint32(P))=Q
if d==Q{goto H
}
aB= *_i32(a,uint32(d))
if aB!=1{i=d
j=c
goto d
}
if c==0{i=d
j=c
goto d
}
aC= *_i32(a,uint32(c))
if aC==1{goto I
}
i=d
j=c
d:aD= *_i32(a,uint32(l0)+12)
Fn16146(m,aD,i)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l0)+12)
Fn16146(m,aF,j)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(f)+16)=8922361
Fn16140(m,l0,11,9742251,f+16)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
e=H
goto c
B:e=0
goto c
C:an= *_i32(a,uint32(n)+8)
Fn16135(m,an,t)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(ap)+4)
aq= *_i32(a,uint32(E))
F=E
G=aq
goto D
I:aI= *_i32(a,uint32(l0)+12)
aJ= *_i32(a,uint32(aI)+204)
if aJ==0{goto f
}
R= *_i32(a,uint32(d)+4)
if R!=0{goto J
}
K:S= *_i32(a,uint32(c)+4)
if S==0{goto f
}
aN= *_i32(a,uint32(S))
aO=Fn16227(m,l0,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if 0<=aO{goto f
}
L:aQ= *_i32(a,uint32(l0)+12)
Fn16146(m,aQ,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(l0)+12)
Fn16146(m,aS,c)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
b=D
goto b
E:J=0
*_i32(a,uint32(l0)+16)=J
K=q+p<<2
ay= *_i32(a,uint32(K))
*_i32(a,uint32(K))=J
i=o
j=ay
goto d
F:aA= *_i32(a,uint32(v-8))
O=aA
goto G
H:i=0
j=c
goto d
f:w= *_i32(a,uint32(c)+4)
if w==0{goto g
}
aU= *_i32(a,uint32(w))
if aU==0{goto g
}
aV= *_i32(a,uint32(d)+4)
T=Fn16162(m,aV,w)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(d)+4)=T
if T!=0{goto g
}
Fn16138(m,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
g:Fn16145(m,l0,d)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(l0)+12)
Fn16146(m,aZ,c)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
b=av+D
goto b
J:aK= *_i32(a,uint32(R))
aL=Fn16227(m,l0,aK)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL<0{goto L
}
goto K
A:z=0
goto i
y:b=0
goto b
z:e=0
goto c
x:k=0
goto j
v:bp= *_i32(a,uint32(h)+8)
bq=Fn16250(m,l0,bp+Z*40)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(l0)+8)
if bs!=0{goto h
}
aa=bq+z
goto w
}
func Fn16267(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var e,X,s,g,u,p,B,Y,h,Z,C,aa,D,ab,ac,E int32
var ad,ae,af,ag,ah,i,F,b,ai,aj,ak,al,am,an,j,q int32
var d,k,v,ao,c,ap,G,w,aq,ar,as,H,at,au,I,av int32
var J,aw,ax,K,ay,az,aA,aB,x,L,y,aC,N,l,f,O int32
var z,r,P,aD,n,aE,Q,aF,R,aG,aH,S,aI,aJ,aK,aL int32
var aM,o,T,U,aN,V,A,aO,W,aP,t,aQ,aR,aS int32
e=0
X=m.G0
s=X-16
m.G0=s
g= *_i32(a,uint32(l1))
if g==e{goto e
}
if g<l3{goto k
}
b= *_i32(a,uint32(l0)+12)
ai= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+68)=g
aj= *_i32(a,uint32(b)+72)
ak= *_i32(a,uint32(b))
al= *_i32(a,uint32(b)+4)
if g<=0{goto l
}
am= *_i32(a,uint32(l0)+32)
an= *_i32(a,uint32(am)+8)
j=1
q=e
d=e
k=e
m:v=k+1
*_i32(a,uint32(b)+72)=v
ao= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(ao+q))
*_i32(a,uint32(b)+4)=c
ap= *_i32(a,uint32(c)+4)
if ap==18{goto i
}
G= *_i32(a,uint32(c)+32)
if G==0{goto i
}
*_i32(a,uint32(b))=G
i:w=Fn16249(m,l0,an+l2*40,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l0)+8)
if ar!=0{l=k
f=d
goto f
}
if w<0{goto n
}
if w==0{goto g
}
if j<l3{goto g
}
if l4<j{goto g
}
if k!=d{goto o
}
p:x=d+1
q:if l4==j{N=x
goto r
}
L=j+1
y=x
s:aC= *_i32(a,uint32(l1))
if v<aC{j=L
q=q+4
d=y
k=v
goto m
}
N=y
r:l=k+1
f=N
f:if l5==0{goto j
}
O= *_i32(a,uint32(l1))
if O<=l{goto j
}
z=l<<2
r=O
P=l
t:aD= *_i32(a,uint32(l1)+8)
n= *_i32(a,uint32(aD+z))
if n==0{o=r
goto c
}
aE= *_i32(a,uint32(n)+4)
if aE!=18{o=r
goto c
}
Q= *_i32(a,uint32(n))
if Q==0{o=r
goto c
}
aF= *_i32(a,uint32(Q)+4)
if aF==18{o=r
goto c
}
R= *_i32(a,uint32(n)+8)
if R!=0{goto u
}
v:S= *_i32(a,uint32(n)+12)
if S!=0{goto w
}
x:aK= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[aK].(func(*base.Module,int32))(m,n)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l1))
o=aM
c:T=P+1
if T<o{z=z+4
r=o
P=T
goto t
}
j: *_i32(a,uint32(l1))=f
U= *_i32(a,uint32(l1)+4)
if U<11{goto b
}
if int32(uint32(U)>>1)<=f{goto b
}
aN= *_i32(a,uint32(l1)+8)
V=10
if f<=V{goto y
}
A=f
z:aO= *(*int32)(unsafe.Add(a,_consts[43]))
W=m.T0[aO].(func(*base.Module,int32,int32)int32)(m,aN,A<<2)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if W==0{goto A
}
*_i32(a,uint32(l1)+4)=A
*_i32(a,uint32(l1)+8)=W
b: *_i32(a,uint32(b)+72)=aj
*_i32(a,uint32(b)+68)=ai
*_i32(a,uint32(b))=ak
*_i32(a,uint32(b)+4)=al
e:m.G0=s+16
return
k:if g<=0{goto e
}
if l5!=0{goto B
}
C: *_i32(a,uint32(l1))=0
goto e
B:u=0
p=g
B=e
D:Y= *_i32(a,uint32(l1)+8)
h= *_i32(a,uint32(Y+u))
if h==0{i=p
goto d
}
Z= *_i32(a,uint32(h)+4)
if Z!=18{i=p
goto d
}
C= *_i32(a,uint32(h))
if C==0{i=p
goto d
}
aa= *_i32(a,uint32(C)+4)
if aa==18{i=p
goto d
}
D= *_i32(a,uint32(h)+8)
if D!=0{goto E
}
F:E= *_i32(a,uint32(h)+12)
if E!=0{goto G
}
H:af= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[af].(func(*base.Module,int32))(m,h)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(l1))
i=ah
d:F=B+1
if F<i{u=u+4
p=i
B=F
goto D
}
goto C
E:ab= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[ab].(func(*base.Module,int32))(m,D)
a=m.M
ac=m.ExcPending
if ac==0{goto F
}
a:return
G:ad= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[ad].(func(*base.Module,int32))(m,E)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto H
l:l=e
f=e
goto f
n: *_i32(a,uint32(s))=8738576
Fn16140(m,l0,7,9742251,s)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
l=k
f=d
goto f
g:at= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(at+q))=0
au= *_i32(a,uint32(c)+4)
if au!=18{goto h
}
I= *_i32(a,uint32(c))
if I==0{goto h
}
av= *_i32(a,uint32(I)+4)
if av==18{goto h
}
J= *_i32(a,uint32(c)+8)
if J!=0{goto I
}
J:K= *_i32(a,uint32(c)+12)
if K!=0{goto K
}
L:aA= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[aA].(func(*base.Module,int32))(m,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
h:if w==0{L=j
y=d
goto s
}
x=d
goto q
o:H= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(H+d<<2))=c
*_i32(a,uint32(q+H))=0
goto p
I:aw= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[aw].(func(*base.Module,int32))(m,J)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto J
K:ay= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[ay].(func(*base.Module,int32))(m,K)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto L
u:aG= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[aG].(func(*base.Module,int32))(m,R)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto v
w:aI= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[aI].(func(*base.Module,int32))(m,S)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto x
y:A=V
goto z
A: *_i32(a,uint32(l0)+8)=15
t= *_i32(a,uint32(l0)+12)
if t==0{goto b
}
aQ= *_i32(a,uint32(t)+132)
aR= *_i32(a,uint32(t)+128)
Fn15147(m,aQ,0,aR,12,t+136)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
goto b
}
func Fn16272(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var j,k,l,b,c,n,o,d,p,q,e,f,r,g,s,t int32
var h,u,v,i,w int32
j=m.G0
k=m.G4
if j-k<65536{goto c
}
l=m.G0
b=l-32
m.G0=b
c= *_i32(a,uint32(l1)+4)
if c!= -1{goto d
}
e:i= *_i32(a,uint32(l1)+8)
if i== -1{goto a
}
Fn16267(m,l0,l2,i,l3,l4,l5)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
a:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
d:n= *_i32(a,uint32(l0)+32)
o= *_i32(a,uint32(n)+8)
d=o+c*40
p= *_i32(a,uint32(d))
if p!=15{goto f
}
e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(e)+212)
if 5000<=f{goto g
}
g=1
*_i32(a,uint32(e)+212)=f+g
s= *_i32(a,uint32(l2))
Fn16272(m,l0,d,l2,g,s,l5)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
h= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(h)+212)
*_i32(a,uint32(h)+212)=u-1
v= *_i32(a,uint32(l0)+8)
if v!=0{goto a
}
goto e
f: *_i32(a,uint32(b)+16)=9007568
Fn16140(m,l0,10,9742251,b+16)
a=m.M
q=m.ExcPending
if q==0{goto a
}
b:return
g: *_i32(a,uint32(b))=9074659
Fn16140(m,l0,26,9742251,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto a
goto a
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
