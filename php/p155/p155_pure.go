//go:build !arm64 && !amd64

package p155
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p154"
"math"
"unsafe"
)
func Fn323(m*base.Module,l0 int32,l1 float64,l2 float64,l3 float64,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var bi,bS,bT,bU,bV,aQ,bW,bj,aR,bk,aS,bl,aT,bX,bm,bY int64
var bn,bZ,ah,b0,b1 int64
var b2,b,b3,b4,b5,J,aU,b6,b7,K,aV,b8,b9,L,aW,ca int32
var cb,N,aX,cc,aY,bo,bp,ai,O,aj,cd,P,aZ,ce,cf,Q int32
var a0,cg,ch,R,a1,ci,a2,bq,br,ak,S,al,cj,T,a3,ck int32
var a4,bs,bt,am,U,an,cl,V,a5,cm,cn,W,a6,co,cp,X int32
var a7,cq,cr,Y,a8,cs,ct,Z,a9,cu,ao,ba,cv int32
var bu,bv,aa,bw,bx,ab,d,cw,ap,aq,cx,cy,cz,cA,t,cB float64
var ar,as,cC,cD,cE,cF,u,e,cG,at,au,cH,cI,cJ,cK,v float64
var cL,av,aw,cM,cN,cO,cP,w,f,x,cQ,cR,cS,ac,cT,bb float64
var g,bc,by,h,cU,ax,ay,cV,cW,cX,cY,y,cZ,az,aA,c0 float64
var c1,c2,c3,z,bz,bA,bB,bC,i,c4,aB,aC,c5,c6,c7,c8 float64
var A,bd,bD,j,B,c9,da,db,ad,dc,be,k,bE,bf,dd,aD float64
var aE,de,df,dg,dh,C,s,ae,di,dj,dk,af,dl,bg,l,bF float64
var bG,n,dm,aF,aG,dn,do,dp,dq,D,o,dr,aH,aI,ds,dt float64
var du,dv,E,dw,aJ,aK,dx,dy,dz,dA,F,dB,aL,aM,dC,dD float64
var dE,dF,G,I,dG,aN,aO,dH,dI,dJ,dK,H,p,bH,r,bI float64
var q,bJ,bK,bL,c,bh,aP,bM,bN,ag,bO,bP,bQ,bR float64
bi=0
*_i64(a,uint32(l0)+32)=bi
*_i64(a,uint32(l0)+24)=12
*_i64(a,uint32(l0)+40)=bi
bS= *_i64(a,uint32(l0)+176)
Fn387(m,l0,0)
a=m.M
b2=m.ExcPending
if b2!=0{goto r
}
b=Fn368(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto r
}
bT= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=bT
bU= *_i64(a,uint32(l0)+16)
bV= *_i64(a,uint32(l0)+8)
aQ=0
*_i64(a,uint32(b)+40)=aQ
*_i64(a,uint32(b)+32)=aQ
*_i64(a,uint32(b)+24)=aQ
*_i64(a,uint32(b)+8)=bV
*_i64(a,uint32(b)+16)=bU
Fn387(m,b,0)
a=m.M
b4=m.ExcPending
if b4!=0{goto r
}
bW= *_i64(a,uint32(b)+176)
bu=base.F64_convert_i64_s(bW)
bv=float64(-360)
aa=base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_div(bu,float64(86400)),float64(2.4405875e+06)),float64(-2.451545e+06)),float64(2)),base.F64_div(l1,bv))
bw=base.F64_add(base.F64_mul(aa,float64(0.9856002585)),float64(356.047))
bx=base.F64_add(bw,base.F64_mul(base.F64_floor(base.F64_mul(bw,float64(0.002777777777777778))),bv))
ab=base.F64_add(base.F64_mul(aa,float64(-1.151e-09)),float64(0.016709))
d=base.F64_mul(bx,float64(0.017453292519943295))
b5=m.G0
J=b5-16
m.G0=J
aU=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32))&2147483647
if uint32(aU)<=1072243195{goto w
}
if 2146435072<=uint32(aU){goto x
}
b6=Fn37864(m,d,J)
a=m.M
ap= *_f64(a,uint32(J)+8)
aq= *_f64(a,uint32(J))
switch b6&3-1{case 0:goto y
case 1:goto z
case 2:goto A
default:}
cx=Fn37865(m,aq,ap,1)
a=m.M
t=cx
d:m.G0=J+16
b7=m.G0
K=b7-16
m.G0=K
aV=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32))&2147483647
if uint32(aV)<=1072243195{goto B
}
if 2146435072<=uint32(aV){u=base.F64_sub(d,d)
goto e
}
b8=Fn37864(m,d,K)
a=m.M
ar= *_f64(a,uint32(K)+8)
as= *_f64(a,uint32(K))
switch b8&3-1{case 0:goto C
case 1:goto D
case 2:goto E
default:}
cC=Fn37863(m,as,ar)
a=m.M
u=cC
e:m.G0=K+16
e=base.F64_mul(base.F64_add(bx,base.F64_mul(base.F64_mul(base.F64_mul(ab,float64(57.29577951308232)),t),base.F64_add(base.F64_mul(ab,u),float64(1)))),float64(0.017453292519943295))
b9=m.G0
L=b9-16
m.G0=L
aW=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32))&2147483647
if uint32(aW)<=1072243195{goto F
}
if 2146435072<=uint32(aW){v=base.F64_sub(e,e)
goto f
}
ca=Fn37864(m,e,L)
a=m.M
at= *_f64(a,uint32(L)+8)
au= *_f64(a,uint32(L))
switch ca&3-1{case 0:goto G
case 1:goto H
case 2:goto I
default:}
cH=Fn37863(m,au,at)
a=m.M
v=cH
f:m.G0=L+16
cb=m.G0
N=cb-16
m.G0=N
aX=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32))&2147483647
if uint32(aX)<=1072243195{goto J
}
if 2146435072<=uint32(aX){goto K
}
cc=Fn37864(m,e,N)
a=m.M
av= *_f64(a,uint32(N)+8)
aw= *_f64(a,uint32(N))
switch cc&3-1{case 0:goto L
case 1:goto M
case 2:goto N
default:}
cM=Fn37865(m,aw,av,1)
a=m.M
w=cM
g:m.G0=N+16
f=base.F64_mul(base.F64_sqrt(base.F64_sub(float64(1),base.F64_mul(ab,ab))),w)
x=base.F64_sub(v,ab)
if base.F64_eq(x,x)&base.F64_eq(f,f)==0{goto O
}
bj=base.I64_reinterpret_f64(x)
aY=base.I32_wrap_i64(int64(uint64(bj)>>32))
bo=base.I32_wrap_i64(bj)
if aY-1072693248|bo==0{goto P
}
bp=int32(uint32(aY)>>30)&2
aR=base.I64_reinterpret_f64(f)
ai=bp|base.I32_wrap_i64(int64(uint64(aR)>>63))
O=base.I32_wrap_i64(int64(uint64(aR)>>32))&2147483647
if O|base.I32_wrap_i64(aR)==0{goto Q
}
aj=aY&2147483647
if aj|bo==0{goto R
}
if aj!=2146435072{goto S
}
if O!=2146435072{goto T
}
cR= *_f64(a,uint32(ai<<3)+uint32(_consts[0]))
g=cR
a:bc=base.F64_add(base.F64_add(base.F64_mul(aa,float64(4.70935e-05)),float64(282.9404)),base.F64_mul(g,float64(57.29577951308232)))
if base.F64_ge(bc,float64(360))!=0{goto U
}
by=bc
V:h=base.F64_mul(by,float64(0.017453292519943295))
cd=m.G0
P=cd-16
m.G0=P
aZ=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32))&2147483647
if uint32(aZ)<=1072243195{goto W
}
if 2146435072<=uint32(aZ){y=base.F64_sub(h,h)
goto h
}
ce=Fn37864(m,h,P)
a=m.M
ax= *_f64(a,uint32(P)+8)
ay= *_f64(a,uint32(P))
switch ce&3-1{case 0:goto X
case 1:goto Y
case 2:goto Z
default:}
cV=Fn37863(m,ay,ax)
a=m.M
y=cV
h:m.G0=P+16
cf=m.G0
Q=cf-16
m.G0=Q
a0=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32))&2147483647
if uint32(a0)<=1072243195{goto aa
}
if 2146435072<=uint32(a0){goto ab
}
cg=Fn37864(m,h,Q)
a=m.M
az= *_f64(a,uint32(Q)+8)
aA= *_f64(a,uint32(Q))
switch cg&3-1{case 0:goto ac
case 1:goto ad
case 2:goto ae
default:}
c0=Fn37865(m,aA,az,1)
a=m.M
z=c0
i:m.G0=Q+16
bz=base.F64_add(base.F64_mul(aa,float64(0.985647352)),float64(818.9874))
bA=float64(0.002777777777777778)
bB=float64(-360)
bC=base.F64_add(l1,base.F64_add(base.F64_add(bz,base.F64_mul(base.F64_floor(base.F64_mul(bz,bA)),bB)),float64(180)))
i=base.F64_mul(base.F64_add(base.F64_mul(aa,float64(-3.563e-07)),float64(23.4393)),float64(0.017453292519943295))
ch=m.G0
R=ch-16
m.G0=R
a1=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32))&2147483647
if uint32(a1)<=1072243195{goto af
}
if 2146435072<=uint32(a1){A=base.F64_sub(i,i)
goto j
}
ci=Fn37864(m,i,R)
a=m.M
aB= *_f64(a,uint32(R)+8)
aC= *_f64(a,uint32(R))
switch ci&3-1{case 0:goto ag
case 1:goto ah
case 2:goto ai
default:}
c5=Fn37863(m,aC,aB)
a=m.M
A=c5
j:m.G0=R+16
bd=base.F64_sqrt(base.F64_add(base.F64_mul(x,x),base.F64_mul(f,f)))
bD=base.F64_mul(z,bd)
j=base.F64_mul(A,bD)
B=base.F64_mul(bd,y)
if base.F64_eq(B,B)&base.F64_eq(j,j)==0{goto aj
}
bk=base.I64_reinterpret_f64(B)
a2=base.I32_wrap_i64(int64(uint64(bk)>>32))
bq=base.I32_wrap_i64(bk)
if a2-1072693248|bq==0{goto ak
}
br=int32(uint32(a2)>>30)&2
aS=base.I64_reinterpret_f64(j)
ak=br|base.I32_wrap_i64(int64(uint64(aS)>>63))
S=base.I32_wrap_i64(int64(uint64(aS)>>32))&2147483647
if S|base.I32_wrap_i64(aS)==0{goto al
}
al=a2&2147483647
if al|bq==0{goto am
}
if al!=2146435072{goto an
}
if S!=2146435072{goto ao
}
da= *_f64(a,uint32(ak<<3)+uint32(_consts[0]))
k=da
b:bE=base.F64_sub(base.F64_add(bC,base.F64_mul(base.F64_floor(base.F64_mul(bC,bA)),bB)),base.F64_mul(k,float64(57.29577951308232)))
bf=base.F64_add(base.F64_div(base.F64_add(bE,base.F64_mul(base.F64_floor(base.F64_add(base.F64_mul(bE,float64(0.002777777777777778)),float64(0.5))),float64(-360))),float64(-15)),float64(12))
cj=m.G0
T=cj-16
m.G0=T
a3=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32))&2147483647
if uint32(a3)<=1072243195{goto ap
}
if 2146435072<=uint32(a3){goto aq
}
ck=Fn37864(m,i,T)
a=m.M
aD= *_f64(a,uint32(T)+8)
aE= *_f64(a,uint32(T))
switch ck&3-1{case 0:goto ar
case 1:goto as
case 2:goto at
default:}
de=Fn37865(m,aE,aD,1)
a=m.M
C=de
k:m.G0=T+16
s=base.F64_mul(C,bD)
ae=base.F64_sqrt(base.F64_add(base.F64_mul(B,B),base.F64_mul(j,j)))
if base.F64_eq(ae,ae)&base.F64_eq(s,s)==0{goto au
}
bl=base.I64_reinterpret_f64(ae)
a4=base.I32_wrap_i64(int64(uint64(bl)>>32))
bs=base.I32_wrap_i64(bl)
if a4-1072693248|bs==0{goto av
}
bt=int32(uint32(a4)>>30)&2
aT=base.I64_reinterpret_f64(s)
am=bt|base.I32_wrap_i64(int64(uint64(aT)>>63))
U=base.I32_wrap_i64(int64(uint64(aT)>>32))&2147483647
if U|base.I32_wrap_i64(aT)==0{goto aw
}
an=a4&2147483647
if an|bs==0{goto ax
}
if an!=2146435072{goto ay
}
if U!=2146435072{goto az
}
dj= *_f64(a,uint32(am<<3)+uint32(_consts[0]))
l=dj
c:if l4!=0{goto aA
}
bF=l3
aB:bG=base.F64_mul(bf,float64(3600))
*_i64(a,uint32(l9))=base.I64_trunc_sat_f64_s(base.F64_add(bG,bu))
n=base.F64_mul(l2,float64(0.017453292519943295))
cl=m.G0
V=cl-16
m.G0=V
a5=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(n))>>32))&2147483647
if uint32(a5)<=1072243195{goto aC
}
if 2146435072<=uint32(a5){D=base.F64_sub(n,n)
goto l
}
cm=Fn37864(m,n,V)
a=m.M
aF= *_f64(a,uint32(V)+8)
aG= *_f64(a,uint32(V))
switch cm&3-1{case 0:goto aD
case 1:goto aE
case 2:goto aF
default:}
dn=Fn37863(m,aG,aF)
a=m.M
D=dn
l:m.G0=V+16
o=base.F64_mul(base.F64_mul(l,float64(57.29577951308232)),float64(0.017453292519943295))
cn=m.G0
W=cn-16
m.G0=W
a6=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(o))>>32))&2147483647
if uint32(a6)<=1072243195{goto aG
}
if 2146435072<=uint32(a6){E=base.F64_sub(o,o)
goto m
}
co=Fn37864(m,o,W)
a=m.M
aH= *_f64(a,uint32(W)+8)
aI= *_f64(a,uint32(W))
switch co&3-1{case 0:goto aH
case 1:goto aI
case 2:goto aJ
default:}
ds=Fn37863(m,aI,aH)
a=m.M
E=ds
m:m.G0=W+16
cp=m.G0
X=cp-16
m.G0=X
a7=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(n))>>32))&2147483647
if uint32(a7)<=1072243195{goto aK
}
if 2146435072<=uint32(a7){goto aL
}
cq=Fn37864(m,n,X)
a=m.M
aJ= *_f64(a,uint32(X)+8)
aK= *_f64(a,uint32(X))
switch cq&3-1{case 0:goto aM
case 1:goto aN
case 2:goto aO
default:}
dx=Fn37865(m,aK,aJ,1)
a=m.M
F=dx
n:m.G0=X+16
cr=m.G0
Y=cr-16
m.G0=Y
a8=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(o))>>32))&2147483647
if uint32(a8)<=1072243195{goto aP
}
if 2146435072<=uint32(a8){goto aQ
}
cs=Fn37864(m,o,Y)
a=m.M
aL= *_f64(a,uint32(Y)+8)
aM= *_f64(a,uint32(Y))
switch cs&3-1{case 0:goto aR
case 1:goto aS
case 2:goto aT
default:}
dC=Fn37865(m,aM,aL,1)
a=m.M
G=dC
o:m.G0=Y+16
I=base.F64_mul(bF,float64(0.017453292519943295))
ct=m.G0
Z=ct-16
m.G0=Z
a9=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(I))>>32))&2147483647
if uint32(a9)<=1072243195{goto aU
}
if 2146435072<=uint32(a9){goto aV
}
cu=Fn37864(m,I,Z)
a=m.M
aN= *_f64(a,uint32(Z)+8)
aO= *_f64(a,uint32(Z))
switch cu&3-1{case 0:goto aW
case 1:goto aX
case 2:goto aY
default:}
dH=Fn37865(m,aO,aN,1)
a=m.M
H=dH
p:m.G0=Z+16
p=base.F64_div(base.F64_sub(H,base.F64_mul(F,G)),base.F64_mul(D,E))
if base.F64_ge(p,float64(1))!=0{goto aZ
}
if base.F64_le(p,float64(-1))!=0{goto a0
}
ah=base.I64_reinterpret_f64(p)
ao=base.I32_wrap_i64(int64(uint64(ah)>>32))&2147483647
if 1072693248<=uint32(ao){goto a1
}
if uint32(ao)<=1071644671{goto a2
}
if ah<0{goto a3
}
bL=float64(1)
c=base.F64_mul(base.F64_sub(bL,p),float64(0.5))
bh=base.F64_sqrt(c)
aP=base.F64_reinterpret_i64(base.I64_reinterpret_f64(bh)& -4294967296)
bM=base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(3.479331075960212e-05)),float64(0.0007915349942898145))),float64(-0.04005553450067941))),float64(0.20121253213486293))),float64(-0.3255658186224009))),float64(0.16666666666666666))),base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,base.F64_add(base.F64_mul(c,float64(0.07703815055590194)),float64(-0.6882839716054533))),float64(2.0209457602335057))),float64(-2.403394911734414))),bL)),bh),base.F64_div(base.F64_sub(c,base.F64_mul(aP,aP)),base.F64_add(bh,aP))),aP)
bN=base.F64_add(bM,bM)
a4:ag=bN
q:bO=base.F64_div(base.F64_mul(ag,float64(57.29577951308232)),float64(15))
bP=base.F64_sub(bf,bO)
*_f64(a,uint32(l5))=bP
bQ=float64(3600)
b0= *_i64(a,uint32(b)+176)
*_i64(a,uint32(l7))=base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(bP,bQ),base.F64_convert_i64_s(b0)))
bR=base.F64_add(bf,bO)
*_f64(a,uint32(l6))=bR
b1= *_i64(a,uint32(b)+176)
*_i64(a,uint32(l8))=base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(bR,bQ),base.F64_convert_i64_s(b1)))
ba=0
v:Fn369(m,b)
a=m.M
cv=m.ExcPending
if cv==0{*_i64(a,uint32(l0)+176)=bS
return ba
}
r:return 0
w:if uint32(aU)<1045430272{t=d
goto d
}
cw=Fn37865(m,d,float64(0),0)
a=m.M
t=cw
goto d
x:t=base.F64_sub(d,d)
goto d
A:cA=Fn37863(m,aq,ap)
a=m.M
t=base.F64_neg(cA)
goto d
z:cz=Fn37865(m,aq,ap,1)
a=m.M
t=base.F64_neg(cz)
goto d
y:cy=Fn37863(m,aq,ap)
a=m.M
t=cy
goto d
B:if uint32(aV)<1044816030{u=float64(1)
goto e
}
cB=Fn37863(m,d,float64(0))
a=m.M
u=cB
goto e
E:cF=Fn37865(m,as,ar,1)
a=m.M
u=cF
goto e
D:cE=Fn37863(m,as,ar)
a=m.M
u=base.F64_neg(cE)
goto e
C:cD=Fn37865(m,as,ar,1)
a=m.M
u=base.F64_neg(cD)
goto e
F:if uint32(aW)<1044816030{v=float64(1)
goto f
}
cG=Fn37863(m,e,float64(0))
a=m.M
v=cG
goto f
I:cK=Fn37865(m,au,at,1)
a=m.M
v=cK
goto f
H:cJ=Fn37863(m,au,at)
a=m.M
v=base.F64_neg(cJ)
goto f
G:cI=Fn37865(m,au,at,1)
a=m.M
v=base.F64_neg(cI)
goto f
J:if uint32(aX)<1045430272{w=e
goto g
}
cL=Fn37865(m,e,float64(0),0)
a=m.M
w=cL
goto g
K:w=base.F64_sub(e,e)
goto g
N:cP=Fn37863(m,aw,av)
a=m.M
w=base.F64_neg(cP)
goto g
M:cO=Fn37865(m,aw,av,1)
a=m.M
w=base.F64_neg(cO)
goto g
L:cN=Fn37863(m,aw,av)
a=m.M
w=cN
goto g
O:g=base.F64_add(f,x)
goto a
P:cQ=Fn37860(m,f)
a=m.M
g=cQ
goto a
s:g=bb
goto a
T:cT= *_f64(a,uint32(ai<<3)+uint32(_consts[1]))
bb=cT
goto s
S:if base.B2i32(O!=2146435072)&base.B2i32(uint32(O)<=uint32(aj+67108864))==0{goto a5
}
if bp!=0{goto a6
}
a7:cS=Fn37860(m,base.F64_abs(base.F64_div(f,x)))
a=m.M
ac=cS
a8:switch ai-1{case 0:goto a9
case 1:goto ba
case 2:goto bb
default:bb=ac
goto s
}
bc:g=float64(-3.141592653589793)
goto a
bd:g=float64(3.141592653589793)
goto a
Q:switch ai-2{case 0:goto bd
case 1:goto bc
default:bb=f
goto s
}
R:g=base.F64_copysign(float64(1.5707963267948966),f)
goto a
a5:g=base.F64_copysign(float64(1.5707963267948966),f)
goto a
a6:if uint32(O+67108864)<uint32(aj){ac=float64(0)
goto a8
}
goto a7
bb:g=base.F64_add(base.F64_add(ac,float64(-1.2246467991473532e-16)),float64(-3.141592653589793))
goto a
ba:g=base.F64_sub(float64(3.141592653589793),base.F64_add(ac,float64(-1.2246467991473532e-16)))
goto a
a9:g=base.F64_neg(ac)
goto a
U:by=base.F64_add(bc,float64(-360))
goto V
W:if uint32(aZ)<1044816030{y=float64(1)
goto h
}
cU=Fn37863(m,h,float64(0))
a=m.M
y=cU
goto h
Z:cY=Fn37865(m,ay,ax,1)
a=m.M
y=cY
goto h
Y:cX=Fn37863(m,ay,ax)
a=m.M
y=base.F64_neg(cX)
goto h
X:cW=Fn37865(m,ay,ax,1)
a=m.M
y=base.F64_neg(cW)
goto h
aa:if uint32(a0)<1045430272{z=h
goto i
}
cZ=Fn37865(m,h,float64(0),0)
a=m.M
z=cZ
goto i
ab:z=base.F64_sub(h,h)
goto i
ae:c3=Fn37863(m,aA,az)
a=m.M
z=base.F64_neg(c3)
goto i
ad:c2=Fn37865(m,aA,az,1)
a=m.M
z=base.F64_neg(c2)
goto i
ac:c1=Fn37863(m,aA,az)
a=m.M
z=c1
goto i
af:if uint32(a1)<1044816030{A=float64(1)
goto j
}
c4=Fn37863(m,i,float64(0))
a=m.M
A=c4
goto j
ai:c8=Fn37865(m,aC,aB,1)
a=m.M
A=c8
goto j
ah:c7=Fn37863(m,aC,aB)
a=m.M
A=base.F64_neg(c7)
goto j
ag:c6=Fn37865(m,aC,aB,1)
a=m.M
A=base.F64_neg(c6)
goto j
aj:k=base.F64_add(j,B)
goto b
ak:c9=Fn37860(m,j)
a=m.M
k=c9
goto b
t:k=be
goto b
ao:dc= *_f64(a,uint32(ak<<3)+uint32(_consts[1]))
be=dc
goto t
an:if base.B2i32(S!=2146435072)&base.B2i32(uint32(S)<=uint32(al+67108864))==0{goto be
}
if br!=0{goto bf
}
bg:db=Fn37860(m,base.F64_abs(base.F64_div(j,B)))
a=m.M
ad=db
bh:switch ak-1{case 0:goto bi
case 1:goto bj
case 2:goto bk
default:be=ad
goto t
}
bl:k=float64(-3.141592653589793)
goto b
bm:k=float64(3.141592653589793)
goto b
al:switch ak-2{case 0:goto bm
case 1:goto bl
default:be=j
goto t
}
am:k=base.F64_copysign(float64(1.5707963267948966),j)
goto b
be:k=base.F64_copysign(float64(1.5707963267948966),j)
goto b
bf:if uint32(S+67108864)<uint32(al){ad=float64(0)
goto bh
}
goto bg
bk:k=base.F64_add(base.F64_add(ad,float64(-1.2246467991473532e-16)),float64(-3.141592653589793))
goto b
bj:k=base.F64_sub(float64(3.141592653589793),base.F64_add(ad,float64(-1.2246467991473532e-16)))
goto b
bi:k=base.F64_neg(ad)
goto b
ap:if uint32(a3)<1045430272{C=i
goto k
}
dd=Fn37865(m,i,float64(0),0)
a=m.M
C=dd
goto k
aq:C=base.F64_sub(i,i)
goto k
at:dh=Fn37863(m,aE,aD)
a=m.M
C=base.F64_neg(dh)
goto k
as:dg=Fn37865(m,aE,aD,1)
a=m.M
C=base.F64_neg(dg)
goto k
ar:df=Fn37863(m,aE,aD)
a=m.M
C=df
goto k
au:l=base.F64_add(s,ae)
goto c
av:di=Fn37860(m,s)
a=m.M
l=di
goto c
u:l=bg
goto c
az:dl= *_f64(a,uint32(am<<3)+uint32(_consts[1]))
bg=dl
goto u
ay:if base.B2i32(U!=2146435072)&base.B2i32(uint32(U)<=uint32(an+67108864))==0{goto bn
}
if bt!=0{goto bo
}
bp:dk=Fn37860(m,base.F64_abs(base.F64_div(s,ae)))
a=m.M
af=dk
bq:switch am-1{case 0:goto br
case 1:goto bs
case 2:goto bt
default:bg=af
goto u
}
bu:l=float64(-3.141592653589793)
goto c
bv:l=float64(3.141592653589793)
goto c
aw:switch am-2{case 0:goto bv
case 1:goto bu
default:bg=s
goto u
}
ax:l=base.F64_copysign(float64(1.5707963267948966),s)
goto c
bn:l=base.F64_copysign(float64(1.5707963267948966),s)
goto c
bo:if uint32(U+67108864)<uint32(an){af=float64(0)
goto bq
}
goto bp
bt:l=base.F64_add(base.F64_add(af,float64(-1.2246467991473532e-16)),float64(-3.141592653589793))
goto c
bs:l=base.F64_sub(float64(3.141592653589793),base.F64_add(af,float64(-1.2246467991473532e-16)))
goto c
br:l=base.F64_neg(af)
goto c
aA:bF=base.F64_add(l3,base.F64_div(float64(-0.2666),bd))
goto aB
aC:if uint32(a5)<1044816030{D=float64(1)
goto l
}
dm=Fn37863(m,n,float64(0))
a=m.M
D=dm
goto l
aF:dq=Fn37865(m,aG,aF,1)
a=m.M
D=dq
goto l
aE:dp=Fn37863(m,aG,aF)
a=m.M
D=base.F64_neg(dp)
goto l
aD:do=Fn37865(m,aG,aF,1)
a=m.M
D=base.F64_neg(do)
goto l
aG:if uint32(a6)<1044816030{E=float64(1)
goto m
}
dr=Fn37863(m,o,float64(0))
a=m.M
E=dr
goto m
aJ:dv=Fn37865(m,aI,aH,1)
a=m.M
E=dv
goto m
aI:du=Fn37863(m,aI,aH)
a=m.M
E=base.F64_neg(du)
goto m
aH:dt=Fn37865(m,aI,aH,1)
a=m.M
E=base.F64_neg(dt)
goto m
aK:if uint32(a7)<1045430272{F=n
goto n
}
dw=Fn37865(m,n,float64(0),0)
a=m.M
F=dw
goto n
aL:F=base.F64_sub(n,n)
goto n
aO:dA=Fn37863(m,aK,aJ)
a=m.M
F=base.F64_neg(dA)
goto n
aN:dz=Fn37865(m,aK,aJ,1)
a=m.M
F=base.F64_neg(dz)
goto n
aM:dy=Fn37863(m,aK,aJ)
a=m.M
F=dy
goto n
aP:if uint32(a8)<1045430272{G=o
goto o
}
dB=Fn37865(m,o,float64(0),0)
a=m.M
G=dB
goto o
aQ:G=base.F64_sub(o,o)
goto o
aT:dF=Fn37863(m,aM,aL)
a=m.M
G=base.F64_neg(dF)
goto o
aS:dE=Fn37865(m,aM,aL,1)
a=m.M
G=base.F64_neg(dE)
goto o
aR:dD=Fn37863(m,aM,aL)
a=m.M
G=dD
goto o
aU:if uint32(a9)<1045430272{H=I
goto p
}
dG=Fn37865(m,I,float64(0),0)
a=m.M
H=dG
goto p
aV:H=base.F64_sub(I,I)
goto p
aY:dK=Fn37863(m,aO,aN)
a=m.M
H=base.F64_neg(dK)
goto p
aX:dJ=Fn37865(m,aO,aN,1)
a=m.M
H=base.F64_neg(dJ)
goto p
aW:dI=Fn37863(m,aO,aN)
a=m.M
H=dI
goto p
aZ:bX= *_i64(a,uint32(b)+176)
bm=base.I64_trunc_sat_f64_s(base.F64_add(bG,base.F64_convert_i64_s(bX)))
*_i64(a,uint32(l8))=bm
*_i64(a,uint32(l7))=bm
ba= -1
goto v
a0:bY= *_i64(a,uint32(l0)+176)
bn=43200
*_i64(a,uint32(l7))=bY-bn
bZ= *_i64(a,uint32(l0)+176)
*_i64(a,uint32(l8))=bZ+bn
ba=1
goto v
a1:if base.I32_wrap_i64(ah)|(ao-1072693248)!=0{ag=base.F64_div(float64(0),base.F64_sub(p,p))
goto q
}
if 0<=ah{goto bw
}
bH=float64(3.141592653589793)
bx:ag=bH
goto q
bw:bH=float64(0)
goto bx
a2:if uint32(ao)<1012924417{bN=float64(1.5707963267948966)
goto a4
}
r=base.F64_mul(p,p)
ag=base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17),base.F64_mul(p,base.F64_div(base.F64_mul(r,base.F64_add(base.F64_mul(r,base.F64_add(base.F64_mul(r,base.F64_add(base.F64_mul(r,base.F64_add(base.F64_mul(r,base.F64_add(base.F64_mul(r,float64(3.479331075960212e-05)),float64(0.0007915349942898145))),float64(-0.04005553450067941))),float64(0.20121253213486293))),float64(-0.3255658186224009))),float64(0.16666666666666666))),base.F64_add(base.F64_mul(r,base.F64_add(base.F64_mul(r,base.F64_add(base.F64_mul(r,base.F64_add(base.F64_mul(r,float64(0.07703815055590194)),float64(-0.6882839716054533))),float64(2.0209457602335057))),float64(-2.403394911734414))),float64(1))))),p),float64(1.5707963267948966))
goto q
a3:bI=float64(1)
q=base.F64_mul(base.F64_add(p,bI),float64(0.5))
bJ=base.F64_sqrt(q)
bK=base.F64_sub(float64(1.5707963267948966),base.F64_add(bJ,base.F64_add(base.F64_mul(bJ,base.F64_div(base.F64_mul(q,base.F64_add(base.F64_mul(q,base.F64_add(base.F64_mul(q,base.F64_add(base.F64_mul(q,base.F64_add(base.F64_mul(q,base.F64_add(base.F64_mul(q,float64(3.479331075960212e-05)),float64(0.0007915349942898145))),float64(-0.04005553450067941))),float64(0.20121253213486293))),float64(-0.3255658186224009))),float64(0.16666666666666666))),base.F64_add(base.F64_mul(q,base.F64_add(base.F64_mul(q,base.F64_add(base.F64_mul(q,base.F64_add(base.F64_mul(q,float64(0.07703815055590194)),float64(-0.6882839716054533))),float64(2.0209457602335057))),float64(-2.403394911734414))),bI))),float64(-6.123233995736766e-17))))
ag=base.F64_add(bK,bK)
goto q
}
func Fn644(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,x,f,H,ak,al,y,I,J,z,aF,K,d,k,l,p int32
var A,L,am,an,r,N,ao,O,B,aG,P,s,Q,R,ap,aH int32
var aq,t,C,ar,S,T,U,q,V,g,as,at,aI,u,W,au int32
var X,Y,D,Z,av,E,aa,aJ,ab,aw,v,ac,ad,h,ax,ay int32
var aK,az,w,ae,aA,af,ag,n,o,F,e,i,j,G,aB,aC int32
var ah,aD,aE,ai,aj,c int32
b=0
*_i32(a,uint32(l4))=b
x= *_i32(a,uint32(l0))
if uint32(l1)<=uint32(x){goto o
}
f=x
p:H=int32(*_u8(a,uint32(f)))
if base.B2i32(H!=32)&base.B2i32(H!=9)!=0{goto q
}
ak=1
al=f+ak
if al!=l1{f=al
goto p
}
d=l1
k=l1
l=ak
p=b
c:if uint32(l1)<=uint32(k){c=b
goto a
}
A=k
r:L=int32(*_u8(a,uint32(A)))
switch L-32{case 0:goto h
case 1,2,3,4,5,6,7,8,9,10,11:c=b
goto a
case 12:goto s
default:}
if L==9{goto h
}
if L!=125{c=b
goto a
}
if l==0{goto i
}
c=b
a:return c
o:d=x
k=x
l=1
p=b
goto c
q:y=1
if 9<uint32((H-48)&255){goto t
}
I=0
J=f+1
if uint32(l1)<=uint32(J){d=f
k=J
l=I
p=y
goto c
}
z=J
u:aF=int32(*_u8(a,uint32(z)))
if 10<=uint32((aF-48)&255){d=f
k=z
l=I
p=y
goto c
}
K=z+1
if uint32(K)<uint32(l1){z=K
goto u
}
d=f
k=K
l=I
p=y
goto c
t:d=f
k=f
l=1
p=y
goto c
i:if p==0{goto j
}
aH=int32(*_u8(a,uint32(d)))
if 9<uint32((aH-48)&255){goto j
}
aq=0
if uint32(l1)<=uint32(d){E=d
aa=aq
goto e
}
t=d
C=aq
v:ar=int32(*_u8(a,uint32(t)))
if 9<uint32((ar-48)&255){goto w
}
S=C*10+ar-48
if uint32(S)<65536{goto x
}
*_i32(a,uint32(l4))=105
F=t+1
f:ai=F
aj=b
k: *_i32(a,uint32(l0))=ai
c=aj
goto a
s:an=A+1
if uint32(l1)<=uint32(an){c=b
goto a
}
r=an
y:N=int32(*_u8(a,uint32(r)))
if base.B2i32(N!=32)&base.B2i32(N!=9)==0{goto z
}
if uint32((N-48)&255)<=9{goto A
}
if l!=0{c=b
goto a
}
s=r
g:if uint32(l1)<=uint32(s){c=b
goto a
}
Q=s
B:R=int32(*_u8(a,uint32(Q)))
if R==9{goto l
}
if R==32{goto l
}
if R!=125{c=b
goto a
}
goto i
h:am=A+1
if am!=l1{A=am
goto r
}
c=b
goto a
z:ao=r+1
if uint32(ao)<uint32(l1){r=ao
goto y
}
c=b
goto a
A:O=r+1
if uint32(l1)<=uint32(O){s=O
goto g
}
B=O
C:aG=int32(*_u8(a,uint32(B)))
if 10<=uint32((aG-48)&255){s=B
goto g
}
P=B+1
if uint32(P)<uint32(l1){B=P
goto C
}
s=P
goto g
D:c=b
goto a
l:ap=Q+1
if ap!=l1{Q=ap
goto B
}
goto D
b:if uint32(l1)<=uint32(e){ah=e
goto m
}
G=e
E:aB=int32(*_u8(a,uint32(G)))
if base.B2i32(aB!=32)&base.B2i32(aB!=9)!=0{ah=G
goto m
}
aC=G+1
if aC!=l1{G=aC
goto E
}
ah=l1
m:aD=1
if l2!=0{goto F
}
G:aE=ah+1
if l3==0{ai=aE
aj=aD
goto k
}
*_i32(a,uint32(l3))=j
ai=aE
aj=aD
goto k
n:if aw&255==125{goto H
}
ac=65536
ad=ab+1
if uint32(l1)<=uint32(ad){n=ad
o=ac
goto d
}
h=ad
I:ax=int32(*_u8(a,uint32(h)))
if base.B2i32(ax!=32)&base.B2i32(ax!=9)!=0{goto J
}
ay=h+1
if ay!=l1{h=ay
goto I
}
n=l1
o=ac
d:if v<=o{e=n
i=v
j=o
goto b
}
*_i32(a,uint32(l4))=104
F=n
goto f
e:aJ=int32(*_u8(a,uint32(E)))
ab=E
aw=aJ
v=aa
goto n
w:D=t
K:Z=int32(*_u8(a,uint32(D)))
if base.B2i32(Z!=32)&base.B2i32(Z!=9)!=0{ab=D
aw=Z
v=C
goto n
}
av=D+1
if uint32(av)<uint32(l1){D=av
goto K
}
E=l1
aa=C
goto e
j:U=65536
q=0
V=d+1
if uint32(l1)<=uint32(V){e=V
i=q
j=U
goto b
}
g=V
L:as=int32(*_u8(a,uint32(g)))
if base.B2i32(as!=32)&base.B2i32(as!=9)!=0{goto M
}
at=g+1
if at!=l1{g=at
goto L
}
e=l1
i=q
j=U
goto b
x:T=t+1
if uint32(l1)<=uint32(T){E=T
aa=S
goto e
}
t=T
C=S
goto v
M:aI=int32(*_u8(a,uint32(g)))
if 9<uint32((aI-48)&255){e=g
i=q
j=U
goto b
}
if uint32(l1)<=uint32(g){goto N
}
u=g
W=0
O:au=int32(*_u8(a,uint32(u)))
if 9<uint32((au-48)&255){e=u
i=q
j=W
goto b
}
X=W*10+au-48
if uint32(X)<65536{goto P
}
*_i32(a,uint32(l4))=105
F=u+1
goto f
N:e=g
i=q
j=0
goto b
P:Y=u+1
if uint32(l1)<=uint32(Y){e=Y
i=q
j=X
goto b
}
u=Y
W=X
goto O
H:e=ab
i=v
j=v
goto b
J:aK=int32(*_u8(a,uint32(h)))
if 9<uint32((aK-48)&255){n=h
o=ac
goto d
}
az=0
if uint32(l1)<=uint32(h){n=h
o=az
goto d
}
w=h
ae=az
Q:aA=int32(*_u8(a,uint32(w)))
if 9<uint32((aA-48)&255){n=w
o=ae
goto d
}
af=ae*10+aA-48
if!(uint32(af)<65536){*_i32(a,uint32(l4))=105
F=w+1
goto f
}
ag=w+1
if uint32(l1)<=uint32(ag){n=ag
o=af
goto d
}
w=ag
ae=af
goto Q
F: *_i32(a,uint32(l2))=i
goto G
}
func Fn1658(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,aQ,f,aR,J,aS,n,aT,o,aU,aV,p,aW,K,aX,v int32
var w,L,N,O,q,P,r,Q,aY,x,R,aZ,a0,a1,y,S int32
var a2,a3,a4,g,h,a5,a6,i,b,a7,z,T,s,a8,a9,ba int32
var bb,U,c,A,B,V,t,W,X,Y,Z,aa,d,C,ab,ac int32
var ad,ae,u,af,ag,ah,ai,D,e,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,E,au,av,bc,bd,be,bf,bg,bh,bi,aw,ax int32
var ay,az,aA,aB,aC,aD,aE,aF,aG,F,aH,aI,bj,bk,bl,bm int32
var bn,bo,bp,aJ,aK,j,k,G,H,aL,aM,aN,I,aO,bq,br int32
var aP int64
l=0
aQ=m.G0
f=aQ-32
m.G0=f
aR= *_i32(a,uint32(l0)+28)
if aR!=1{goto k
}
o=l0+48
aU=int32(*_u8(a,uint32(l0)+56))
if aU==8{goto l
}
if l2!=0{goto h
}
Fn11503(m,9,1,0,18,o)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
a:m.G0=f+32
return
k:J=1
Fn11502(m,J,J)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
n=0
Fn11503(m,1,n,n,n,n)
a=m.M
aT=m.ExcPending
if aT==0{goto a
}
b:return
h:bq= *_i32(a,uint32(l2)+4)
Fn11503(m,3,1,bq+20,0,o)
a=m.M
br=m.ExcPending
if br!=0{goto b
}
goto a
e:x= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(x-16))
if R==0{goto m
}
y= *_i32(a,uint32(o))
S= *_i32(a,uint32(y-16))
if S==0{goto n
}
g= *_i32(a,uint32(R))
h= *_i32(a,uint32(S))
if g==h{goto o
}
a5= *_i32(a,uint32(h)+4)
if a5!=2{goto p
}
a6= *_i32(a,uint32(h)+20)
i=h
b=a6
q:a7= *_i32(a,uint32(g)+4)
if a7!=2{goto r
}
z= *_i32(a,uint32(g)+20)
if i==0{goto c
}
if b==0{goto c
}
if z!=b{goto c
}
T= *_i32(a,uint32(z)+44)
if T==0{goto c
}
s=T
s:a8=Fn1659(m,s,i)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
if a8!=0{goto t
}
ba=Fn1659(m,s,g)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
if ba==0{goto u
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=36
goto a
l:if l2==0{goto e
}
aV= *_i32(a,uint32(o))
p= *_i32(a,uint32(aV)+16)
if p==l2{goto e
}
aW=int32(*_u8(a,uint32(l2)+16))
if aW&1!=0{goto v
}
O=p
w:q= *_i32(a,uint32(O)+8)
P=base.B2i32(q==l2)
if q==l2{r=P
goto f
}
if q!=0{O=q
goto w
}
r=P
f:Q=r
x:if Q!=0{goto e
}
goto h
v:K= *_i32(a,uint32(p)+312)
if K==0{goto y
}
aX= *_i32(a,uint32(p)+328)
v=aX
w=K-1
z:L= *_i32(a,uint32(v))
N=base.B2i32(L==l2)
if L==l2{r=N
goto f
}
if w!=0{v=v+4
w=w-1
goto z
}
r=N
goto f
y:Q=0
goto x
m:aZ= *_i32(a,uint32(x)+16)
a0= *_i32(a,uint32(aZ)+4)
*_i32(a,uint32(f))=a0
Fn13876(m,0,9202913,f)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
goto a
n:a2= *_i32(a,uint32(y)+16)
a3= *_i32(a,uint32(a2)+4)
*_i32(a,uint32(f)+16)=a3
Fn13876(m,0,9202913,f+16)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
goto a
o: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto a
p:i=l
b=h
goto q
i:if b==0{goto g
}
if c==0{goto g
}
B=0
V= *_i32(a,uint32(b)+20)
if V==B{goto A
}
t=V
W=l
X=0
B:Y=W+1
Z=base.B2i32(t==c)|X
aa= *_i32(a,uint32(t)+20)
if aa!=0{t=aa
W=Y
X=Z
goto B
}
d=Y
C=Z
ab=t
C:ac= *_i32(a,uint32(c)+20)
if ac==0{goto D
}
ad=B
ae=0
u=ac
E:af=ae+1
ag=base.B2i32(u==b)|ad
ah= *_i32(a,uint32(u)+20)
if ah!=0{ad=ag
ae=af
u=ah
goto E
}
ai=u
D=ag
e=af
F:if ai!=ab{goto g
}
aj=0
if base.B2i32(i==aj)&D==aj{goto G
}
H: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=10
goto a
r:c=g
A=l
goto i
c:c=z
A=g
goto i
t: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=34
goto a
u:U= *_i32(a,uint32(s)+24)
if U==0{goto c
}
s=U
goto s
g: *_i32(a,uint32(l1)+8)=4
if c==b{goto I
}
aO=base.B2i32(uint32(b)<uint32(c))
J:if aO!=0{goto K
}
aP=37
L: *_i64(a,uint32(l1))=aP
goto a
A:d=l
C=0
ab=b
goto C
D:ai=c
D=B
e=0
goto F
j:ak=0
if base.B2i32(c==b)&base.B2i32(i!=ak)|C&base.B2i32(A==ak)!=0{goto M
}
if D&1!=0{goto N
}
if C&1!=0{goto O
}
if uint32(e)<uint32(d){goto P
}
if uint32(e)<=uint32(d){j=c
k=b
goto d
}
ay=(e-d)&7
if ay==0{goto Q
}
az=e
aA=ay
aB=c
R:aC=1
aD=az-aC
aE= *_i32(a,uint32(aB)+20)
aF=aA-aC
if aF!=0{az=aD
aA=aF
aB=aE
goto R
}
aG=aD
F=aE
S:if 4294967288<uint32(d-e){j=F
k=b
goto d
}
aH=aG
aI=F
T:bj= *_i32(a,uint32(aI)+20)
bk= *_i32(a,uint32(bj)+20)
bl= *_i32(a,uint32(bk)+20)
bm= *_i32(a,uint32(bl)+20)
bn= *_i32(a,uint32(bm)+20)
bo= *_i32(a,uint32(bn)+20)
bp= *_i32(a,uint32(bo)+20)
aJ= *_i32(a,uint32(bp)+20)
aK=aH-8
if uint32(d)<uint32(aK){aH=aK
aI=aJ
goto T
}
j=aJ
k=b
d:G=j
H=k
U:aL= *_i32(a,uint32(H)+20)
aM= *_i32(a,uint32(G)+20)
if aL!=aM{G=aM
H=aL
goto U
}
aN=H
V:I= *_i32(a,uint32(aN)+24)
if G==I{goto W
}
if I!=0{aN=I
goto V
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=4
goto a
G:if c!=b{goto j
}
if A==0{goto j
}
goto H
M: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=20
goto a
N: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=2
goto a
O: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=4
goto a
P:al=(d-e)&7
if al==0{goto X
}
am=d
an=al
ao=b
Y:ap=1
aq=am-ap
ar= *_i32(a,uint32(ao)+20)
as=an-ap
if as!=0{am=aq
an=as
ao=ar
goto Y
}
at=aq
E=ar
Z:if 4294967288<uint32(e-d){j=c
k=E
goto d
}
au=at
av=E
aa:bc= *_i32(a,uint32(av)+20)
bd= *_i32(a,uint32(bc)+20)
be= *_i32(a,uint32(bd)+20)
bf= *_i32(a,uint32(be)+20)
bg= *_i32(a,uint32(bf)+20)
bh= *_i32(a,uint32(bg)+20)
bi= *_i32(a,uint32(bh)+20)
aw= *_i32(a,uint32(bi)+20)
ax=au-8
if uint32(e)<uint32(ax){au=ax
av=aw
goto aa
}
j=c
k=aw
goto d
X:at=d
E=b
goto Z
Q:aG=e
F=c
goto S
W: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=2
goto a
I:aO=base.B2i32(uint32(y)<uint32(x))
goto J
K:aP=35
goto L
}
func Fn2084(m*base.Module,l0 int32,l1 int32){a:=m.M
var an,b,H,ao,ap,aq,I,g,ar,p,as,e,h,at,au,av int32
var f,aw,c,ax,q,ay,az,aA,J,v,aB,K,aC,aD,aE,aF int32
var w,aG,L,N,aH,o,aI,O,x,y,P,Q,R,S,T,U int32
var i,aJ,r,aK,aL,aM,j,k,aN,aO,aP,s,aQ,l,aR,t int32
var aS,aT,z,aU,V,W,aV,u,X,A,B,Y,Z,aa,ab,ac int32
var ad,n,aW,C,aX,aY int32
var d,aZ,a0,a1,a2,a3,a4,a5,a6,a7,D,a8,ae,a9,ba,E int64
var af,ag,ah,bb,F,bc,ai,bd,be,G,aj,ak,al,am int64
an=m.G0
b=an-160
m.G0=b
H= *_i32(a,uint32(l0)+28)
if H!=0{goto g
}
aM= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(aM-8))
bb= *_i64(a,uint32(j)+32)
if bb==0{goto h
}
bc= *_i64(a,uint32(j)+8)
s=Fn1910(m,bc)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
ai= *_i64(a,uint32(j)+32)
if 0<ai{goto i
}
X=s
j:A=(X-s)>>4
if 8<=uint32(A){goto k
}
ad=8
l:n=Fn11470(m,1,48)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
am=base.I64_extend_i32_s(A)
*_i64(a,uint32(n)+32)=am
*_i64(a,uint32(n)+24)=am
*_i64(a,uint32(n)+16)=0
*_i64(a,uint32(n)+8)=base.I64_extend_i32_u(ad)
*_i32(a,uint32(n))=s
C=n
m:if C!=0{goto n
}
*_i32(a,uint32(l1)+8)=1
b:m.G0=b+160
return
g:d=0
*_i64(a,uint32(b)+152)=d
*_i64(a,uint32(b)+144)=d
*_i64(a,uint32(b)+136)=d
*_i64(a,uint32(b)+128)=d
*_i64(a,uint32(b)+120)=d
*_i64(a,uint32(b)+112)=d
*_i32(a,uint32(b)+104)=0
*_i64(a,uint32(b)+96)=d
*_i64(a,uint32(b)+88)=d
*_i32(a,uint32(b)+80)=b+112
*_i32(a,uint32(b)+84)=b+88
ao=Fn11538(m,H,8869253,b+80)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao== -1{goto b
}
aq= *_i32(a,uint32(l0)+16)
I=8
g= *_i32(a,uint32(aq-I))
aZ= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+72)=aZ
a0= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+64)=a0
a1= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+56)=a1
a2= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+48)=a2
a3= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+40)=a3
a4= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+32)=a4
a5= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+8)=a5
a6= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+16)=a6
ar= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+24)=ar
p=b+32
as=m.G0
e=as-16
m.G0=e
a7= *_i64(a,uint32(g)+32)
if a7==0{goto o
}
a8= *_i64(a,uint32(g)+8)
f=Fn1910(m,a8)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ae= *_i64(a,uint32(g)+32)
if 0<ae{goto p
}
O=f
q:x=(O-f)>>4
if 8<=uint32(x){goto r
}
U=8
s:i=Fn11470(m,1,48)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
ah=base.I64_extend_i32_s(x)
*_i64(a,uint32(i)+32)=ah
*_i64(a,uint32(i)+24)=ah
*_i64(a,uint32(i)+16)=0
*_i64(a,uint32(i)+8)=base.I64_extend_i32_u(U)
*_i32(a,uint32(i))=f
r=i
d:m.G0=e+16
if r==0{goto t
}
aK=Fn1992(m,r)
a=m.M
aL=m.ExcPending
if aL==0{*_i32(a,uint32(l1))=aK
*_i32(a,uint32(l1)+8)=776
goto b
}
a:return
o:h=Fn11470(m,1,48)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn1910(m,8)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
D=0
*_i64(a,uint32(h)+16)=D
*_i64(a,uint32(h)+8)=8
*_i32(a,uint32(h))=au
*_i64(a,uint32(h)+24)=D
*_i64(a,uint32(h)+32)=D
r=h
goto d
p:a9= *_i64(a,uint32(g)+8)
ba= *_i64(a,uint32(g)+16)
c=f
E=ba
af=ae
u: *_i32(a,uint32(p)+36)=1
ax= *_i32(a,uint32(g))
q=ax+base.I32_wrap_i64(E&(a9+4294967295))<<4
*_i32(a,uint32(p)+28)=q
*_i32(a,uint32(p)+24)=e
ay=Fn12021(m,p,b+I)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay== -1{goto e
}
aA=int32(*_u8(a,uint32(e)+8))
switch aA{case 0:goto e
default:case 2:o=c
goto c
}
aE=Fn13668(m,e)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{o=c
goto c
}
w= *_i32(a,uint32(q))
aG= *_i32(a,uint32(q)+4)
L= *_i32(a,uint32(q)+8)
*_i32(a,uint32(c)+8)=L
*_i32(a,uint32(c)+4)=aG
*_i32(a,uint32(c))=w
N=c+16
if L&65280==0{o=N
goto c
}
aH= *_i32(a,uint32(w))
*_i32(a,uint32(w))=aH+1
o=N
c:Fn13803(m,e)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
ag=af-1
if ag!=0{c=o
E=E+1
af=ag
goto u
}
O=o
goto q
e:J=c-16
if uint32(f)<=uint32(J){goto v
}
w:Fn13803(m,e)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn11415(m,f)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
r=0
goto d
v:v=J
x:Fn13803(m,v)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
K=v-16
if uint32(f)<=uint32(K){v=K
goto x
}
goto w
r:y=1
P=x-y
Q=int32(uint32(P)>>(uint(y)%32))|P
R=int32(uint32(Q)>>2)|Q
S=int32(uint32(R)>>4)|R
T=int32(uint32(S)>>8)|S
U=int32(uint32(T)>>16)|T+y
goto s
t: *_i32(a,uint32(l1)+8)=1
goto b
h:k=Fn11470(m,1,48)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=Fn1910(m,8)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
F=0
*_i64(a,uint32(k)+16)=F
*_i64(a,uint32(k)+8)=8
*_i32(a,uint32(k))=aO
*_i64(a,uint32(k)+24)=F
*_i64(a,uint32(k)+32)=F
C=k
goto m
i:bd= *_i64(a,uint32(j)+8)
be= *_i64(a,uint32(j)+16)
l=s
G=be
aj=ai
y:aR= *_i32(a,uint32(j))
t=aR+base.I32_wrap_i64(G&(bd+4294967295))<<4
aS=Fn13668(m,t)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{u=l
goto f
}
z= *_i32(a,uint32(t))
aU= *_i32(a,uint32(t)+4)
V= *_i32(a,uint32(t)+8)
*_i32(a,uint32(l)+8)=V
*_i32(a,uint32(l)+4)=aU
*_i32(a,uint32(l))=z
W=l+16
if V&65280==0{u=W
goto f
}
aV= *_i32(a,uint32(z))
*_i32(a,uint32(z))=aV+1
u=W
f:ak=1
al=aj-ak
if al!=0{l=u
G=G+ak
aj=al
goto y
}
X=u
goto j
k:B=1
Y=A-B
Z=int32(uint32(Y)>>(uint(B)%32))|Y
aa=int32(uint32(Z)>>2)|Z
ab=int32(uint32(aa)>>4)|aa
ac=int32(uint32(ab)>>8)|ab
ad=int32(uint32(ac)>>16)|ac+B
goto l
n:aX=Fn1992(m,C)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=aX
goto b
}
func Fn3069(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,an,ao,ap,b,h,n,aq,A,ar,as,at,o,B,C,au int32
var av,aw,ax,ay,p,D,q,E,i,az,aA,F,aB,G,aC,H int32
var aD,r,I,e,J,aE,aF,K,aG,aH,L,aI,s,N,t,O int32
var aJ,P,aK,Q,aL,aM,aN,R,aO,aP,S,aQ,aR,aS,aT,f int32
var aU,T,aV,d,U,V,aW,aX,j,W,aY,aZ,a0,a1,X,a2 int32
var Y,a3,u,Z,v,aa,k,a4,a5,ab,a6,ac,a7,ad,a8,w int32
var ae,g,af,a9,ba,ag,bb,bc,ah,bd,x,ai,y,aj,be,ak int32
var bf,al,bg,bh,bi,c int32
var am,l int64
z=0
an=m.G0
ao=m.G4
if an-ao<65536{goto k
}
ap=m.G0
b=ap-96
m.G0=b
if l0==0{c=z
goto b
}
if l1==0{c=z
goto b
}
h= -1
n=Fn11437(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if n==0{c=h
goto b
}
A=Fn11435(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if A==0{goto l
}
am=17179869184
*_i64(a,uint32(b)+40)=am
*_i32(a,uint32(b)+36)=n
*_i64(a,uint32(b)+28)=am
l=0
*_i64(a,uint32(b)+48)=l
*_i32(a,uint32(b)+24)=A
*_i64(a,uint32(b)+53)=l
*_i64(a,uint32(b)+64)=l
*_i64(a,uint32(b)+72)=l
*_i32(a,uint32(b)+20)=l0
*_i32(a,uint32(b)+12)=l0
*_i32(a,uint32(b)+16)=l0+l1
if uint32(l1)<=4{goto m
}
*_i32(a,uint32(b)+20)=l0+4
o= *_i32(a,uint32(l0))
B=8
C=int32(uint32((o^base.I32_rotr(o,int32(16)))&-16711936)>>(uint(B)%32))^base.I32_rotr(o,B)
if 2<=uint32(C-1){goto n
}
av=Fn3075(m,b+12,b+80,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{goto d
}
ax=Fn3076(m,b+12)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
p= *_i32(a,uint32(b)+24)
if p!=0{goto o
}
p:H= *_i32(a,uint32(b)+36)
if H!=0{goto q
}
r:r= *_i32(a,uint32(b)+48)
if r!=0{goto s
}
t:s= *_i32(a,uint32(b)+64)
if s!=0{goto u
}
v:Q= *_i32(a,uint32(b)+76)
if Q!=0{goto w
}
x:R= -1
if ax!=0{c=R
goto b
}
aO=int32(*_u8(a,uint32(b)+88))
switch aO-7{case 0:goto y
case 1:goto z
default:}
A:Fn13803(m,b+80)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
c=R
b:m.G0=b+96
return c
k:base.Wasm_trap_unreachable()
for{}
a:return 0
l:Fn11415(m,n)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
c=h
goto b
d:u= *_i32(a,uint32(b)+24)
if u!=0{goto B
}
C:ad= *_i32(a,uint32(b)+36)
if ad!=0{goto D
}
E:w= *_i32(a,uint32(b)+48)
if w!=0{goto F
}
G:x= *_i32(a,uint32(b)+64)
if x!=0{goto H
}
I:al= *_i32(a,uint32(b)+76)
if al==0{c=h
goto b
}
Fn13313(m,al)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(b)+76)
Fn11459(m,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
c=h
goto b
m: *_i32(a,uint32(b))=l1
Fn13870(m,2,9519213,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto d
n:Fn3074(m,b+12,C)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto d
o:D= *_i32(a,uint32(b)+28)
if D!=0{goto J
}
K:Fn11415(m,p)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto p
J:q=p
E=D
L:i= *_i32(a,uint32(q))
az=int32(*_u8(a,uint32(i)+4))
if az&64!=0{goto e
}
aA= *_i32(a,uint32(i))
F=aA-1
*_i32(a,uint32(i))=F
if F!=0{goto e
}
Fn11415(m,i)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
e:G=E-1
if G!=0{q=q+4
E=G
goto L
}
goto K
q:Fn11415(m,H)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto r
s:I= *_i32(a,uint32(b)+56)
if I!=0{goto M
}
N:Fn11415(m,r)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto t
M:e=r
J=I
O:aE=int32(*_u8(a,uint32(e+24)))
if aE!=1{goto f
}
aF=int32(*_u8(a,uint32(b)+60))
if aF&1!=0{goto f
}
K= *_i32(a,uint32(e+16))
aG= *_i32(a,uint32(K)+4)
*_i32(a,uint32(K)+4)=aG|256
Fn13803(m,e)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
f:L=J-1
if L!=0{e=e+32
J=L
goto O
}
goto N
u:N= *_i32(a,uint32(b)+68)
if N!=0{goto P
}
Q:Fn11415(m,s)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto v
P:t=s
O=N
R:Fn13803(m,t)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
P=O-1
if P!=0{t=t+16
O=P
goto R
}
goto Q
w:Fn13313(m,Q)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(b)+76)
Fn11459(m,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto x
S:T= *_i32(a,uint32(f)+20)
if T!=0{goto T
}
U:Fn13803(m,b+80)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
c=0
goto b
g:if f!=0{goto S
}
goto A
z:S= *_i32(a,uint32(b)+80)
aQ= *_i32(a,uint32(S)+20)
aR= *_i32(a,uint32(aQ)+56)
aS=m.T0[aR].(func(*base.Module,int32)int32)(m,S)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
f=aS
goto g
y:aP= *_i32(a,uint32(b)+80)
f=aP
goto g
T:aV= *_i32(a,uint32(f)+16)
d=aV
U=0
V=T
V:aW=int32(*_u8(a,uint32(f)+8))
if aW&4!=0{goto W
}
aX= *_i32(a,uint32(d)+24)
j=aX
W=d+32
X:aY=int32(*_u8(a,uint32(d)+8))
if aY==0{goto c
}
if j==0{goto c
}
aZ=Fn7352(m,j,d)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{goto c
}
a1=int32(*_u8(a,uint32(d)+9))
if a1==0{goto c
}
X= *_i32(a,uint32(d))
a2= *_i32(a,uint32(X))
*_i32(a,uint32(X))=a2+1
c:Y=V-1
if Y!=0{d=W
U=j
V=Y
goto V
}
goto U
W:j=U
W=d+16
goto X
B:Z= *_i32(a,uint32(b)+28)
if Z!=0{goto Y
}
Z:Fn11415(m,u)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto C
Y:v=u
aa=Z
aa:k= *_i32(a,uint32(v))
a4=int32(*_u8(a,uint32(k)+4))
if a4&64!=0{goto h
}
a5= *_i32(a,uint32(k))
ab=a5-1
*_i32(a,uint32(k))=ab
if ab!=0{goto h
}
Fn11415(m,k)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
h:ac=aa-1
if ac!=0{v=v+4
aa=ac
goto aa
}
goto Z
D:Fn11415(m,ad)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto E
F:ae= *_i32(a,uint32(b)+56)
if ae!=0{goto ab
}
ac:Fn11415(m,w)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto G
ab:g=w
af=ae
ad:a9=int32(*_u8(a,uint32(g+24)))
if a9!=1{goto i
}
ba=int32(*_u8(a,uint32(b)+60))
if ba&1!=0{goto i
}
ag= *_i32(a,uint32(g+16))
bb= *_i32(a,uint32(ag)+4)
*_i32(a,uint32(ag)+4)=bb|256
Fn13803(m,g)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
i:ah=af-1
if ah!=0{g=g+32
af=ah
goto ad
}
goto ac
H:ai= *_i32(a,uint32(b)+68)
if ai!=0{goto ae
}
j:Fn11415(m,x)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto I
ae:y=x
aj=ai
af:Fn13803(m,y)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
ak=aj-1
if ak!=0{y=y+16
aj=ak
goto af
}
goto j
goto j
}
func Fn3377(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,J,K,L,b,o,N,p,O,g,P,q,Q,R,h,S int32
var r,T,U,i,V,s,W,X,j,t,Y,Z,aa,k,ab,u int32
var ac,ad,l,v,w,x,ae,af,f,ag,ah,ai,aj,ak,y,al int32
var am,an,ao,ap,aq,ar,as,at,z,au,av,aw,ax,ay,az,aA int32
var aB,aC,c,A,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,d,e int32
var B,C,D,E,F,G,H,aN int32
var aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,I int64
_=aH
n=0
J=m.G0
K=m.G4
if J-K<65536{goto h
}
L=m.G0
b=L-144
m.G0=b
o=0
*_i32(a,uint32(b)+92)=o
Fn3096(m,o)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
p= *_i32(a,uint32(l0)+28)
if uint32(p-7)<=4294967293{goto i
}
g=l0+48
P=int32(*_u8(a,uint32(l0)+56))
if P==4{goto j
}
q=1
Q=Fn11526(m,g,b+136,q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{d=g
e=q
goto c
}
k:h=l0- -64
S=int32(*_u8(a,uint32(l0)+72))
if S==4{goto l
}
r=2
T=Fn11526(m,h,b+128,r)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{d=h
e=r
goto c
}
m:i=l0+80
V=int32(*_u8(a,uint32(l0)+88))
if V==4{goto n
}
s=3
W=Fn11526(m,i,b+120,s)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{d=i
e=s
goto c
}
o:j=l0+96
t=4
Y=int32(*_u8(a,uint32(l0)+104))
if Y==t{goto p
}
Z=Fn11526(m,j,b+112,4)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{d=j
e=t
goto c
}
q:k=l0+112
ab=int32(*_u8(a,uint32(l0)+120))
if ab==4{goto r
}
u=5
ac=Fn11526(m,k,b+104,u)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{d=k
e=u
goto c
}
s:if p==5{f=1
goto d
}
l=l0+128
v=int32(*_u8(a,uint32(l0)+136))
if v!=4{goto t
}
aT= *_i64(a,uint32(l))
*_i64(a,uint32(b)+96)=aT
f=0
d:aU= *_i64(a,uint32(b)+136)
if uint64(aU-2147483648)<=18446744069414584319{goto u
}
aV= *_i64(a,uint32(b)+128)
if uint64(aV-2147483648)<=18446744069414584319{goto v
}
aW= *_i64(a,uint32(b)+120)
if uint64(aW-2147483648)<=18446744069414584319{goto w
}
aX= *_i64(a,uint32(b)+112)
if uint64(aX-2147483648)<=18446744069414584319{goto x
}
aY= *_i64(a,uint32(b)+104)
if uint64(aY-2147483648)<=18446744069414584319{goto y
}
if f!=0{goto z
}
aZ= *_i64(a,uint32(b)+96)
if uint64(aZ-2147483648)<=18446744069414584319{goto A
}
z=Fn34278(m,256)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if z==0{c=0
goto e
}
av= *_i32(a,uint32(b)+136)
aw= *_i32(a,uint32(b)+128)
ax= *_i32(a,uint32(b)+120)
ay= *_i32(a,uint32(b)+112)
az= *_i32(a,uint32(b)+104)
aA= *_i32(a,uint32(b)+96)
aB=Fn32115(m,z,av,aw,ax,ay,az,aA,b+92)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
c=aB
e:I= *(*int64)(unsafe.Add(a,_consts[2]))
A=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
aD= *_i32(a,uint32(b)+92)
aE=Fn3374(m,c,aD)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE!=0{goto B
}
*(*int64)(unsafe.Add(a,_consts[2]))=I
*(*uint8)(unsafe.Add(a,_consts[3]))=uint8(A)
if c==0{goto b
}
aK= *_i32(a,uint32(c))
aL= *_i32(a,uint32(aK)+4)
m.T0[aL].(func(*base.Module,int32))(m,c)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
b:m.G0=b+144
return
h:base.Wasm_trap_unreachable()
for{}
a:return
f:Fn11503(m,H,F,0,G,E)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
i:Fn11502(m,5,6)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
E=n
F=n
G=0
H=1
goto f
g:E=B
F=C
G=D
H=9
goto f
c:B=d
C=e
D=0
goto g
j:aO= *_i64(a,uint32(g))
*_i64(a,uint32(b)+136)=aO
goto k
l:aP= *_i64(a,uint32(h))
*_i64(a,uint32(b)+128)=aP
goto m
n:aQ= *_i64(a,uint32(i))
*_i64(a,uint32(b)+120)=aQ
goto o
p:aR= *_i64(a,uint32(j))
*_i64(a,uint32(b)+112)=aR
goto q
r:aS= *_i64(a,uint32(k))
*_i64(a,uint32(b)+104)=aS
goto s
C:x=6
ae=Fn11526(m,l,b+96,x)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{B=l
C=x
D=w
goto g
}
f=0
goto d
t:w=1
if v!=w{goto C
}
*_i64(a,uint32(b)+96)=0
f=1
goto d
u: *_i64(a,uint32(b))=9223372034707292160
Fn11511(m,1,9101494,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
v: *_i64(a,uint32(b)+16)=9223372034707292160
Fn11511(m,2,9101494,b+16)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
w: *_i64(a,uint32(b)+32)=9223372034707292160
Fn11511(m,3,9101494,b+32)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
x: *_i64(a,uint32(b)+48)=9223372034707292160
Fn11511(m,4,9101494,b+48)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
y: *_i64(a,uint32(b)+64)=9223372034707292160
Fn11511(m,5,9101494,b- -64)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
z:y=Fn34278(m,256)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if y==0{c=0
goto e
}
am= *_i32(a,uint32(b)+136)
an= *_i32(a,uint32(b)+128)
ao= *_i32(a,uint32(b)+120)
ap= *_i32(a,uint32(b)+112)
aq= *_i32(a,uint32(b)+104)
ar=Fn32114(m,y,am,an,ao,ap,aq,b+92)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
c=ar
goto e
A: *_i64(a,uint32(b)+80)=9223372034707292160
Fn11511(m,6,9101494,b+80)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
B:aG= *(*int32)(unsafe.Add(a,_consts[4]))
aH=Fn11547(m,l1,aG)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l1))
*(*uint8)(unsafe.Add(a,_consts[3]))=uint8(A)
*(*int64)(unsafe.Add(a,_consts[2]))=I
*_i32(a,uint32(aJ-8))=c
goto b
}
func Fn3714(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,S,b,T,U,V,W,X,Y,Z,q,r,s,aa,ab,ac int32
var t,u,ad,ae,v,af,w,ag,x,ah,y,z,ai,aj,ak,al int32
var am,f,an,ao,ap,A,aq,ar,as,l,B,at,au,n,av,g int32
var aw,ax,ay,C,o,D,E,p,az,aA,F,aB,G,aC,H,c int32
var I,J,aD,aE,aF,aG,aH,K,h,i,aI,L,aJ,aK,aL,N int32
var d,O,P,aM,aN,aO,aP,aQ,Q,j,k,aR,R,aS,aT,aU int32
var aV,aW int64
e=0
S=m.G0
b=S-112
m.G0=b
*_i32(a,uint32(b)+96)=e
*_i32(a,uint32(b)+92)=e
*_i32(a,uint32(b)+88)=e
*_i32(a,uint32(b)+84)=e
*_i32(a,uint32(b)+80)=e
T= *_i32(a,uint32(l0)+28)
U= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(b)+20)=U
*_i32(a,uint32(b+48))=b+84
*_i32(a,uint32(b+44))=b+88
*_i32(a,uint32(b+40))=b+92
*_i32(a,uint32(b+36))=b+96
*_i32(a,uint32(b+32))=b+100
V= *(*int32)(unsafe.Add(a,_consts[6]))
*_i32(a,uint32(b)+28)=V
*_i32(a,uint32(b)+24)=b+104
*_i32(a,uint32(b)+16)=b+108
W=Fn11538(m,T,8391146,b+16)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{goto b
}
Y= *_i32(a,uint32(b)+108)
Z= *_i32(a,uint32(Y))
q=Z-24
r= *_i32(a,uint32(q))
if r==0{goto f
}
ab= *_i32(a,uint32(b)+104)
ac= *_i32(a,uint32(ab))
t= *_i32(a,uint32(ac-8))
if t==0{goto g
}
ae= *_i32(a,uint32(b)+96)
if ae!=0{goto h
}
v=0
i:af= *_i32(a,uint32(b)+92)
if af!=0{goto j
}
w=0
k:ag= *_i32(a,uint32(b)+88)
if ag!=0{goto l
}
x=0
m:ah= *_i32(a,uint32(b)+84)
if ah!=0{goto n
}
y=0
o:z=Fn35915(m,r,t,b- -64,v,w,x,y,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if z!=0{goto p
}
am= *_i32(a,uint32(b)+100)
f= *_i32(a,uint32(am))
an= *_i32(a,uint32(f)+24)
if an!=0{goto q
}
Fn13804(m,f+8)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(f)+16)=4
aW=int64(*_i32(a,uint32(b)+64))
*_i64(a,uint32(f)+8)=aW
r:A= *_i32(a,uint32(b)+84)
if A!=0{goto s
}
t:l= *_i32(a,uint32(b)+88)
if l==0{goto e
}
B=Fn13254(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=int32(*_u8(a,uint32(l)+8))
if au==10{goto u
}
g=l
v:Fn13804(m,g)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(g)+8)=775
*_i32(a,uint32(g))=B
C=g
w: *_i32(a,uint32(b)+88)=C
o= *_i32(a,uint32(b)+76)
if o==0{goto e
}
D= *_i32(a,uint32(o))
if D!=0{goto x
}
G=o
y:Fn35946(m,G)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
e:H= *_i32(a,uint32(b)+92)
if H==0{goto c
}
c= *_i32(a,uint32(H))
I= *_i32(a,uint32(c)+24)
J= *_i32(a,uint32(b)+68)
if J==0{goto z
}
if I!=0{goto A
}
Fn13804(m,c+8)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
K= *_i32(a,uint32(b)+68)
h=Fn37997(m,K)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
L=i+20
if h!=0{goto B
}
C:aJ=0
*_u8(a,uint32(h+L))=uint8(aJ)
*_i32(a,uint32(c)+16)=262
*_i32(a,uint32(c)+8)=i
D:aK= *_i32(a,uint32(b)+68)
Fn35945(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
c:N= *_i32(a,uint32(b)+96)
if N==0{goto d
}
d= *_i32(a,uint32(N))
O= *_i32(a,uint32(d)+24)
P= *_i32(a,uint32(b)+72)
if P==0{goto E
}
if O!=0{goto F
}
Fn13804(m,d+8)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Q= *_i32(a,uint32(b)+72)
j=Fn37997(m,Q)
a=m.M
k=Fn11462(m,(j+28)&-8)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
R=k+20
if j!=0{goto G
}
H:aS=0
*_u8(a,uint32(j+R))=uint8(aS)
*_i32(a,uint32(d)+16)=262
*_i32(a,uint32(d)+8)=k
I:aT= *_i32(a,uint32(b)+72)
Fn35945(m,aT)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
d: *_i32(a,uint32(l1)+8)=3
b:m.G0=b+112
return
a:return
f:s=0
Fn13876(m,s,9048938,s)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
g:u=0
Fn13876(m,u,9048812,u)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
h:v=b+72
goto i
j:w=b+68
goto k
l:x=b+76
goto m
n:y=b+80
goto o
p:aj=Fn35913(m,z)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b))=aj
Fn10898(m,0,2,8621784,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
q:aV=int64(*_i32(a,uint32(b)+64))
Fn11616(m,f,aV)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto r
s:aq= *_i32(a,uint32(q))
ar= *_i32(a,uint32(b)+80)
Fn3712(m,aq,ar,A,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto t
J:ax=Fn11622(m,n,B)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax== -1{goto b
}
C=n+8
goto w
u:n= *_i32(a,uint32(l))
av= *_i32(a,uint32(n)+24)
if av!=0{goto J
}
g=n+8
goto v
x:E=D
p=o+4
K:az= *_i32(a,uint32(b)+88)
Fn11571(m,az,E)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
F= *_i32(a,uint32(p))
if F!=0{E=F
p=p+4
goto K
}
aB= *_i32(a,uint32(b)+76)
G=aB
goto y
z:if I!=0{goto L
}
Fn13804(m,c+8)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(c)+16)=6
aF= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(c)+8)=aF
goto c
L:Fn11618(m,c)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto c
A:Fn11620(m,c,J)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto D
B:base.MemoryCopy(m,L,K,h)
goto C
E:if O!=0{goto M
}
Fn13804(m,d+8)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(d)+16)=6
aO= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(d)+8)=aO
goto d
M:Fn11618(m,d)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto d
F:Fn11620(m,d,P)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto I
G:base.MemoryCopy(m,R,Q,j)
goto H
}
func Fn3731(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,c,E,F,G,H,I,J,b,t,K,l,L,e,N,O int32
var u,v,P,Q,R,S,n,T,U,h,V,W,o,X,k,d int32
var Y,Z,aa,ab,ac,ad,f,ae,af,p,ag,ah,ai,q,aj,ak int32
var al,w,am,an,ao,ap,x,r,y,aq,ar,as,z,at,au,av int32
var aw,A,ax,ay,az,aA,B,aB,aC,aD,g,aE,aF,aG,aH,aI int32
var s,aJ,aK,i,j,aL,C,aM,aN,aO,aP,aQ,aR int32
_,_,_,_,_,_=ae,ah,ak,an,aq,at
D=m.G0
c=D-32
m.G0=c
E= *_i32(a,uint32(l0)+28)
F= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(c)+20)=F
*_i32(a,uint32(c)+16)=c+28
G=Fn11538(m,E,9242667,c+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G== -1{goto b
}
I= *_i32(a,uint32(c)+28)
J= *_i32(a,uint32(I))
b= *_i32(a,uint32(J-24))
if b==0{goto h
}
l=c+24
L=m.G0
e=L-16
m.G0=e
if b!=0{goto i
}
Fn37790(m,9260851,9128521,67,8816723)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=c+32
return
a:return
h:t=0
Fn13876(m,t,9048938,t)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
j:if g!=0{goto k
}
s= *_i32(a,uint32(c)+24)
if s==0{goto l
}
aK= *_i32(a,uint32(s)+4)
i= *_i32(a,uint32(s))
j=Fn11462(m,(i+28)&-8)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
C=j+20
if i!=0{goto m
}
n: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=j
aM=0
*_u8(a,uint32(i+C))=uint8(aM)
aN= *_i32(a,uint32(c)+24)
aO= *_i32(a,uint32(aN)+4)
Fn35945(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(c)+24)
Fn35945(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
o:Fn37790(m,9560263,9128521,68,8816723)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:N= *_i32(a,uint32(b))
O=int32(*_u16(a,uint32(N)+48))
if O!=2{goto o
}
u=0
v=Fn35923(m,b,9402265,u,u,e+12)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if v!=0{g=v
goto c
}
Q= *_i32(a,uint32(e)+12)
R=Fn35910(m,b,Q,0,e+8)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!= -1{goto p
}
q:T= *_i32(a,uint32(b)+4)
g=T
c:m.G0=e+16
goto j
r:U=m.G0
h=U-16
m.G0=h
*_i32(a,uint32(h)+12)=0
if b!=0{goto s
}
Fn37790(m,9260851,9128521,41,8816735)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
p:n= *_i32(a,uint32(e)+8)
if n!=0{goto r
}
goto q
t:B= *_i32(a,uint32(e)+8)
if o!=0{goto u
}
aC=Fn35914(m,b,B,1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
g=aC
goto c
v:Fn37790(m,9260862,9128521,44,8816735)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
w:Fn37790(m,9260433,9128521,43,8816735)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
x:Fn37790(m,9560263,9128521,42,8816735)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
s:V= *_i32(a,uint32(b))
W=int32(*_u16(a,uint32(V)+48))
if W!=2{goto x
}
if n==0{goto w
}
if l==0{goto v
}
*_i32(a,uint32(l))=0
o=Fn35925(m,b,n,h+12,l)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if o!=0{goto y
}
A= *_i32(a,uint32(h)+12)
if A!=0{goto z
}
e:m.G0=h+16
goto t
y:k=m.G0
d=k+ -64
m.G0=d
if b!=0{goto A
}
Fn37790(m,9260851,9124066,171,8644074)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
B:Fn37790(m,9560263,9124066,172,8644074)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
A:Y= *_i32(a,uint32(b))
Z=int32(*_u16(a,uint32(Y)+48))
if Z!=2{goto B
}
aa= *_i32(a,uint32(b)+4)
ab=Fn35913(m,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(b)+4)
*_i32(a,uint32(d)+56)=ad
*_i32(a,uint32(d)+52)=ab
*_i32(a,uint32(d)+48)=8816735
f= *(*int32)(unsafe.Add(a,_consts[8]))
ae=Fn37939(m,f,9825112,k+-16)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
p= *_i32(a,uint32(b)+12)
if p==0{goto f
}
ag=int32(*_u8(a,uint32(p)))
if ag==0{goto f
}
*_i32(a,uint32(d)+32)=p
ah=Fn37939(m,f,9741152,k+-32)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f:q= *_i32(a,uint32(b)+8)
if q==0{goto g
}
aj=int32(*_u8(a,uint32(q)))
if aj==0{goto g
}
*_i32(a,uint32(d)+16)=q
ak=Fn37939(m,f,9740471,k+-48)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
g:w= *_i32(a,uint32(b)+16)
if w==0{goto d
}
am= *_i32(a,uint32(w))
if am==0{goto d
}
an=Fn37951(m,9791785,12,1,f)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(b)+16)
x= *_i32(a,uint32(ap))
if x==0{goto d
}
r=4
y=x
C: *_i32(a,uint32(d))=y
aq=Fn37939(m,f,9742249,d)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b)+16)
z= *_i32(a,uint32(as+r))
if z!=0{r=r+4
y=z
goto C
}
d:at=Fn37926(m,f)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
m.G0=d- -64
goto e
z:Fn38023(m,A)
a=m.M
goto e
u:Fn35911(m,B)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
g=o
goto c
k:aG=Fn35913(m,g)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(c)+4)=g
*_i32(a,uint32(c))=aG
Fn10898(m,0,2,9536383,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l: *_i32(a,uint32(l1)+8)=6
aJ= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(l1))=aJ
goto b
m:base.MemoryCopy(m,C,aK,i)
goto n
}
func Fn6455(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,bq,b,f,an,br,r,bs,bt,ao,ap,bu,c,s,bv,bw int32
var aq,ar,bx,e,as,t,by,bz,at,au,bA,g,u,bB,bC,av int32
var aw,bD,l,ax,ay,az,aA,aB,bE,n,v,bF,aC,bG,bH,h int32
var i,j,k,aD,aE,aF,w,x,aG,bI,aH,bJ,aI,y,aJ,z int32
var aK,bK,A,aL,aM,B,C,aN,bL,aO,bM,aP,D,aQ,E,bN int32
var F,aR,aS,G,H,aT,bO,aU,bP,aV,I,aW,J,aX,bQ,K int32
var aY,aZ,L,N,a0,bR,a1,bS,a2,O,a3,P,bT,Q,a4,a5 int32
var R,S,a6,bU,a7,bV,a8,T,a9,U,bW,ba,bb,bc,V,W int32
var bd,bX,be,bY,bf,X,bg,Y,bh,bZ,b0,bi,bj,o,Z,bk int32
var b1,bl,b2,aa,bm,bn,bo,ab,ac,ad,p,bp,b3,b4,b5,b6 int32
var b7,b8,b9,ca,cb,cc,ae,af,ag,ah,ai,aj,ak,al,am,cd int32
var q int32
var ce,cf,cg,ch int64
d=0
bq=m.G0
b=bq-48
m.G0=b
*_i64(a,uint32(b)+40)= -2
*_i32(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=0
f= *_i32(a,uint32(l0)+28)
if uint32(f-7)<=4294967289{goto t
}
r=l0+48
bs=int32(*_u8(a,uint32(l0)+56))
if bs==6{goto u
}
ao=1
ap=Fn11520(m,r,ao)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if ap==0{ae=r
af=ao
goto c
}
c=ap
v:if f!=1{goto w
}
as=d
x:h=d
i=as
j=d
k=d
b:aD= *_i32(a,uint32(c)+16)
if aD==4{goto y
}
A=aD
z:if A==6{goto A
}
F=A
B:if F==5{goto C
}
K=F
D:if K==14{goto E
}
Q=K
F:if Q==11{goto G
}
ba=Q
H:if ba!=7{goto h
}
bb=c+20
bc=9168713
if bb==bc{goto I
}
V=bb
W=bc
bd=7
J:bX=int32(*_u8(a,uint32(V)))
be=int32(*_u8(a,uint32(bX)+uint32(_consts[9])))
bY=int32(*_u8(a,uint32(W)))
bf=int32(*_u8(a,uint32(bY)+uint32(_consts[9])))
if be==bf{goto K
}
Y=be-bf
i:if Y!=0{goto h
}
bi=0
bj=2
L:o=bj
Z=bi
bk=0
M:b1= *_i32(a,uint32(l0)+28)
if uint32(o)<=uint32(b1){goto N
}
bl=o
O: *_i32(a,uint32(b)+4)=bl
*_i32(a,uint32(b))=c+20
Fn10898(m,0,2,8537100,b)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
q= -1
d:m.G0=b+48
return q
e:Fn11503(m,aj,al,0,am,ak)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
q= -1
goto d
t:an=1
Fn11502(m,an,6)
a=m.M
br=m.ExcPending
if br==0{aj=an
ak=d
al=d
am=d
goto e
}
a:return 0
f:aj=9
ak=ag
al=ah
am=ai
goto e
c:ag=ae
ah=af
ai=4
goto f
u:bt= *_i32(a,uint32(r))
c=bt
goto v
P:t=l0+80
by=int32(*_u8(a,uint32(l0)+88))
if by==6{goto Q
}
at=3
au=Fn11520(m,t,at)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if au==0{ae=t
af=at
goto c
}
g=au
R:if f==3{h=d
i=e
j=g
k=d
goto b
}
u=l0+96
bB=int32(*_u8(a,uint32(l0)+104))
if bB==6{goto S
}
av=4
aw=Fn11520(m,u,av)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if aw!=0{l=aw
goto j
}
aj=9
ak=u
al=4
am=av
goto e
w:s=l0- -64
bv=int32(*_u8(a,uint32(l0)+72))
if bv==6{goto T
}
aq=2
ar=Fn11520(m,s,aq)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if ar==0{ae=s
af=aq
goto c
}
e=ar
U:if 3<=uint32(f){goto P
}
as=e
goto x
T:bw= *_i32(a,uint32(s))
e=bw
goto U
Q:bz= *_i32(a,uint32(t))
g=bz
goto R
j:if uint32(f)<5{h=d
i=e
j=g
k=l
goto b
}
ax=int32(*_u8(a,uint32(l0)+120))
if ax==3{n=1
goto k
}
ay=2
if ax!=ay{goto V
}
n=0
k:if f!=6{h=n
i=e
j=g
k=l
goto b
}
v=l0+128
bF=int32(*_u8(a,uint32(l0)+136))
if bF==4{goto W
}
aC=6
bG=Fn11526(m,v,b+40,aC)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG!=0{h=n
i=e
j=g
k=l
goto b
}
ag=v
ah=aC
ai=0
goto f
S:bC= *_i32(a,uint32(u))
l=bC
goto j
V:az=5
aA=l0+112
aB=Fn11523(m,aA,az)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if aB==2{ag=aA
ah=az
ai=ay
goto f
}
n=base.B2i32(aB!=0)
goto k
W:ce= *_i64(a,uint32(v))
*_i64(a,uint32(b)+40)=ce
h=n
i=e
j=g
k=l
goto b
g:cf= *_i64(a,uint32(b)+40)
if cf!= -2{goto X
}
bp=0
Y:Fn6483(m,b+24,ac+p+bp+1,9237119,6)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn6524(m,b+24,c)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if ab==0{goto Z
}
aa:if ad!=0{goto ab
}
ac:if p!=0{goto ad
}
ae:cg= *_i64(a,uint32(b)+40)
if cg!= -2{goto af
}
l:cb= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l2))=cb
cc= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l3))=cc
q=0
goto d
m: *_i64(a,uint32(b)+40)= -2
ab=bo
ac=bm
ad=bn
p=0
goto g
N:aa=0
if bk!=0{ab=aa
ac=o
ad=Z
p=aa
goto g
}
bm=o
bn=Z
bo=aa
goto m
y:aE=c+20
aF=9238689
if aE==aF{goto ag
}
w=aE
x=aF
aG=4
ah:bI=int32(*_u8(a,uint32(w)))
aH=int32(*_u8(a,uint32(bI)+uint32(_consts[9])))
bJ=int32(*_u8(a,uint32(x)))
aI=int32(*_u8(a,uint32(bJ)+uint32(_consts[9])))
if aH==aI{goto ai
}
z=aH-aI
n:if z==0{goto aj
}
bK= *_i32(a,uint32(c)+16)
A=bK
goto z
ag:z=0
goto n
ak:z=0
goto n
ai:y=1
aJ=aG-y
if aJ!=0{w=w+y
x=x+y
aG=aJ
goto ah
}
goto ak
aj:aK=0
bm=aK
bn=aK
bo=1
goto m
o:bi=1
bj=3
goto L
h: *_i32(a,uint32(b)+16)=c+20
Fn10898(m,0,2,9566150,b+16)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
q= -1
goto d
al:bh=3
bZ= *_i32(a,uint32(l0)+28)
if uint32(bZ)<=2{bl=bh
goto O
}
ab=0
ac=bh
ad=1
p=h
goto g
A:aL=c+20
aM=9292796
if aL==aM{goto am
}
B=aL
C=aM
aN=6
an:bL=int32(*_u8(a,uint32(B)))
aO=int32(*_u8(a,uint32(bL)+uint32(_consts[9])))
bM=int32(*_u8(a,uint32(C)))
aP=int32(*_u8(a,uint32(bM)+uint32(_consts[9])))
if aO==aP{goto ao
}
E=aO-aP
p:if E==0{goto al
}
bN= *_i32(a,uint32(c)+16)
F=bN
goto B
am:E=0
goto p
ap:E=0
goto p
ao:D=1
aQ=aN-D
if aQ!=0{B=B+D
C=C+D
aN=aQ
goto an
}
goto ap
C:aR=c+20
aS=9313239
if aR==aS{goto aq
}
G=aR
H=aS
aT=5
ar:bO=int32(*_u8(a,uint32(G)))
aU=int32(*_u8(a,uint32(bO)+uint32(_consts[9])))
bP=int32(*_u8(a,uint32(H)))
aV=int32(*_u8(a,uint32(bP)+uint32(_consts[9])))
if aU==aV{goto as
}
J=aU-aV
q:if J==0{goto at
}
bQ= *_i32(a,uint32(c)+16)
K=bQ
goto D
aq:J=0
goto q
au:J=0
goto q
as:I=1
aW=aT-I
if aW!=0{G=G+I
H=H+I
aT=aW
goto ar
}
goto au
at:aX=1
o=3
Z=aX
bk=aX
goto M
E:aY=c+20
aZ=9232259
if aY==aZ{goto av
}
L=aY
N=aZ
a0=14
aw:bR=int32(*_u8(a,uint32(L)))
a1=int32(*_u8(a,uint32(bR)+uint32(_consts[9])))
bS=int32(*_u8(a,uint32(N)))
a2=int32(*_u8(a,uint32(bS)+uint32(_consts[9])))
if a1==a2{goto ax
}
P=a1-a2
r:if P==0{goto o
}
bT= *_i32(a,uint32(c)+16)
Q=bT
goto F
av:P=0
goto r
ay:P=0
goto r
ax:O=1
a3=a0-O
if a3!=0{L=L+O
N=N+O
a0=a3
goto aw
}
goto ay
G:a4=c+20
a5=9232247
if a4==a5{goto az
}
R=a4
S=a5
a6=11
aA:bU=int32(*_u8(a,uint32(R)))
a7=int32(*_u8(a,uint32(bU)+uint32(_consts[9])))
bV=int32(*_u8(a,uint32(S)))
a8=int32(*_u8(a,uint32(bV)+uint32(_consts[9])))
if a7==a8{goto aB
}
U=a7-a8
s:if U==0{goto o
}
bW= *_i32(a,uint32(c)+16)
ba=bW
goto H
az:U=0
goto s
aC:U=0
goto s
aB:T=1
a9=a6-T
if a9!=0{R=R+T
S=S+T
a6=a9
goto aA
}
goto aC
I:Y=0
goto i
aD:Y=0
goto i
K:X=1
bg=bd-X
if bg!=0{V=V+X
W=W+X
bd=bg
goto J
}
goto aD
X:bp=2
goto Y
Z:Fn6526(m,b+24,i,l1,l4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
Fn6524(m,b+24,j)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto aa
ab:Fn6524(m,b+24,k)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto ac
ad:Fn6484(m,b+24,9255831,8)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto ae
af:Fn6484(m,b+24,9319770,11)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ch= *_i64(a,uint32(b)+40)
Fn6521(m,b+24,ch)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto l
goto l
}
func Fn6879(m*base.Module,l0 int32,l1 int32){a:=m.M
var bT,c,as,A,bU,bV,at,au,bW,p,g,b,bX,av,bY,q int32
var bZ,aw,b0,B,ax,ay,C,D,az,aA,b1,aB,aC,aD,aE,aF int32
var aG,aH,h,i,aI,aJ,b2,aK,aL,b3,aM,aN,b4,aO,aP,b5 int32
var aQ,aR,E,v,aS,b6,w,b7,b8,b9,ca,d,cb,cc,f,cd int32
var aT,ce,o,e,S,F,cf,aU,r,aV,k,cg,aW,aX,G,aY int32
var T,U,ch,ci,aZ,H,a0,cj,V,a1,a2,a3,a4,W,ck,a5 int32
var cl,a6,I,a7,X,Y,cm,cn,a8,J,a9,co,Z,ba,bb,bc int32
var bd,aa,cp,be,cq,bf,bg,ab,bh,ac,ad,cr,bi,K,bj,bk int32
var ae,cs,ct,af,bl,bm,ag,cu,bn,cv,l,bo,cw,bp,cx,bq int32
var cy,cz,br,cA,bs,cB,bt,bu,L,cC,bv,ah,N,cD,O,cE int32
var cF,cG,cH,cI,n,bw,cJ,cK,ai,cL,bx,cM,cN,cO,aj,by int32
var s,P,ak,cP,cQ,cR,bz,cS,bA,cT,bB,cU,bC,cV,bD,bE int32
var bF,cW,cX,Q,bG,cY,x,cZ,c0,c1,c2,c3,c4,c5,bH,y int32
var t,c6,bI,al,c7,am,an,c8,bJ,ao,c9,ap,aq,da,bK,R int32
var bL,db,bM,bN,u,bO,dc,dd,de,ar,bP,df,bQ,dg,dh,di int32
var bR,dj,dk,dl,dm,dn,do,dp,dq,dr,ds,bS,dt,du,dv,dw int32
var dx,dy,j int32
var dz,dA,dB,dC,dD,z,dE,dF,dG int64
_,_,_=cH,cQ,c0
bT=m.G0
c=bT-32
m.G0=c
as= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c)+24)=0
*_i64(a,uint32(c)+16)=0
A=as-83320
bU= *_i32(a,uint32(A))
bV=int32(*_u16(a,uint32(bU)+148))
if bV==1{goto p
}
p=2
g= *_i32(a,uint32(l0)+28)
if g==0{j=p
goto b
}
b=Fn11440(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
av=0
Fn13253(m,b,av,5278,av)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
q=Fn11462(m,g<<4)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
aw= *(*int32)(unsafe.Add(a,_consts[10]))
b0= *_i32(a,uint32(aw)+28)
if uint32(b0)<uint32(g){E= -1
goto f
}
B=0
if g==B{E=B
goto f
}
ax=aw+48
ay=g&3
if ay==0{goto q
}
C=q
D=ax
az=ay
r:dz= *_i64(a,uint32(D))
aA=8
b1= *_i32(a,uint32(D+aA))
*_i32(a,uint32(C+aA))=b1
*_i64(a,uint32(C))=dz
aB=16
aC=D+aB
aD=C+aB
aE=az-1
if aE!=0{C=aD
D=aC
az=aE
goto r
}
aF=aD
aG=aC
aH=g& -4
s:if uint32(g)<4{E=B
goto f
}
h=aF
i=aG
aI=aH
t:dA= *_i64(a,uint32(i))
aJ=8
b2= *_i32(a,uint32(i+aJ))
*_i32(a,uint32(h+aJ))=b2
*_i64(a,uint32(h))=dA
aK=16
dB= *_i64(a,uint32(i+aK))
aL=24
b3= *_i32(a,uint32(i+aL))
*_i32(a,uint32(h+aL))=b3
*_i64(a,uint32(h+aK))=dB
aM=32
dC= *_i64(a,uint32(i+aM))
aN=40
b4= *_i32(a,uint32(i+aN))
*_i32(a,uint32(h+aN))=b4
*_i64(a,uint32(h+aM))=dC
aO=48
dD= *_i64(a,uint32(i+aO))
aP=56
b5= *_i32(a,uint32(i+aP))
*_i32(a,uint32(h+aP))=b5
*_i64(a,uint32(h+aO))=dD
aQ= -64
aR=aI-4
if aR!=0{h=h-aQ
i=i-aQ
aI=aR
goto t
}
E=B
f:if E!= -1{goto u
}
Fn11415(m,q)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
Fn6961(m,b)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
j=p
b: *_i32(a,uint32(l1)+8)=j
m.G0=c+32
return
p:at=2
au=0
Fn10898(m,au,at,8972488,au)
a=m.M
bW=m.ExcPending
if bW==0{j=at
goto b
}
a:return
q:aF=q
aG=ax
aH=g
goto s
u:if 0<g{goto v
}
w:bE= *_i32(a,uint32(b)+20)
if bE==0{goto i
}
bF=32
cW= *_i32(a,uint32(b)+8)
cX= *_i32(a,uint32(b)+16)
Q=cX
bG=bE
x:cY=int32(*_u8(a,uint32(Q)+8))
if cY!=0{goto y
}
z:bS=bG-1
if bS!=0{Q=bF-cW<<2&16+Q
bG=bS
goto x
}
i:Fn6961(m,b)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
Fn11415(m,q)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
dv= *_i32(a,uint32(c)+16)
Fn11415(m,dv)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
j=3
goto b
v:v=q
aS=g
A:b6=int32(*_u8(a,uint32(v+8)))
if b6==6{goto B
}
b9=Fn13655(m,v)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
d=b9
j:cb= *_i32(a,uint32(d)+16)
cc=m.G0
f=cc-32
m.G0=f
*_i32(a,uint32(f)+8)=cb
*_i32(a,uint32(f)+12)=d+20
cd= *_i32(a,uint32(A))
aT=Fn6516(m,cd,f+12,f+8)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
o= *_i32(a,uint32(f)+12)
e= *_i32(a,uint32(f)+8)
S=0
if e<=S{r=S
goto k
}
F=S
C:cf=int32(*_u8(a,uint32(o+F)))
if cf==123{r=F
goto k
}
aU=F+1
if e!=aU{F=aU
goto C
}
D:if e<=0{goto E
}
aX=0
if e!=1{goto F
}
a4=o
W=aX
G:ck=int32(*_u8(a,uint32(a4)))
a5=8
cl=int32(*_u16(a,uint32((ck^int32(uint32(W&65280)>>(uint(a5)%32)))<<1)+uint32(_consts[11])))
l=cl^W<<(uint(a5)%32)
c:bo=l&16383
cw= *_i32(a,uint32(A+bo<<2)+24)
if cw==0{goto H
}
z=base.I64_extend_i32_u(bo)
bq=0
cy=int32(*_u8(a,uint32(b)+8))
if cy&4!=0{goto I
}
bs= *_i32(a,uint32(b)+16)
cB= *_i32(a,uint32(b)+12)
bt= *_i32(a,uint32(bs+(cB|base.I32_wrap_i64(z))<<2))
if bt== -1{ah=bq
goto g
}
bu=bt
J:L=bu+bs
dF= *_i64(a,uint32(L)+16)
if dF!=z{goto l
}
cC= *_i32(a,uint32(L)+24)
if cC!=0{goto l
}
N=L
m:if N!=0{goto K
}
O=Fn11435(m)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
cF=Fn11447(m)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
*_i32(a,uint32(O))=cF
*_i64(a,uint32(O)+4)=34359738368
*_i32(a,uint32(f)+24)=13
*_i32(a,uint32(f)+16)=O
cH=Fn13303(m,b,z,f+16)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
n=O
L:bw= *_i32(a,uint32(n))
cJ= *_i32(a,uint32(f)+8)
cK= *_i32(a,uint32(f)+12)
ai= *_i32(a,uint32(n)+4)
cL= *_i32(a,uint32(n)+8)
if ai==cL{goto M
}
aj=ai
by=bw
N: *_i32(a,uint32(n)+4)=aj+1
s=by+aj*24
*_i32(a,uint32(s)+16)=aT
*_i32(a,uint32(s)+8)=cJ
*_i32(a,uint32(s))=cK
P=0
*_i32(a,uint32(s)+20)=P
*_i32(a,uint32(s)+12)=P
*_i32(a,uint32(s)+4)=P
ak=P
n:m.G0=f+32
if ak== -1{goto O
}
bB= *_i32(a,uint32(d)+4)
if bB&64!=0{goto h
}
cU= *_i32(a,uint32(d))
bC=cU-1
*_i32(a,uint32(d))=bC
if bC!=0{goto h
}
if bB&128!=0{goto P
}
Fn11415(m,d)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
h:bD=aS-1
if bD!=0{v=v+16
aS=bD
goto A
}
goto w
B:w= *_i32(a,uint32(v))
b7=int32(*_u8(a,uint32(w)+4))
if b7&64!=0{d=w
goto j
}
b8= *_i32(a,uint32(w))
*_i32(a,uint32(w))=b8+1
d=w
goto j
Q:if k<=0{goto R
}
bf=o+r
bg=0
if k!=1{goto S
}
bm=bf
ag=bg
T:cu=int32(*_u8(a,uint32(bm)+1))
bn=8
cv=int32(*_u16(a,uint32((cu^int32(uint32(ag&65280)>>(uint(bn)%32)))<<1)+uint32(_consts[11])))
l=cv^ag<<(uint(bn)%32)
goto c
e:if e<=0{goto U
}
a6=0
if e!=1{goto V
}
bd=o
aa=a6
W:cp=int32(*_u8(a,uint32(bd)))
be=8
cq=int32(*_u16(a,uint32((cp^int32(uint32(aa&65280)>>(uint(be)%32)))<<1)+uint32(_consts[11])))
l=cq^aa<<(uint(be)%32)
goto c
X:if r^-1+e==k{goto e
}
if k!=0{goto Q
}
goto e
k:if e==r{goto D
}
aV=r+1
if e<=aV{goto e
}
k=0
Y:cg=int32(*_u8(a,uint32(k+(o+aV))))
if cg==125{goto X
}
aW=k+1
if r^-1+e!=aW{k=aW
goto Y
}
goto e
E:l=0
goto c
F:G=o
aY=e&2147483646
T=aX
Z:U=1
ch=int32(*_u8(a,uint32(G+U)))
ci=int32(*_u8(a,uint32(G)))
aZ=65280
H=8
a0=int32(*_u16(a,uint32((ci^int32(uint32(T&aZ)>>(uint(H)%32)))<<(uint(U)%32))+uint32(_consts[11])))
cj=int32(*_u16(a,uint32((ch^int32(uint32((a0^T<<(uint(H)%32))&aZ)>>(uint(H)%32)))<<(uint(U)%32))+uint32(_consts[11])))
V=cj^a0<<(uint(H)%32)
a1=2
a2=G+a1
a3=aY-a1
if a3!=0{G=a2
aY=a3
T=V
goto Z
}
if e&1==0{l=V
goto c
}
a4=a2
W=V
goto G
U:l=0
goto c
V:I=o
a7=e&2147483646
X=a6
aa:Y=1
cm=int32(*_u8(a,uint32(I+Y)))
cn=int32(*_u8(a,uint32(I)))
a8=65280
J=8
a9=int32(*_u16(a,uint32((cn^int32(uint32(X&a8)>>(uint(J)%32)))<<(uint(Y)%32))+uint32(_consts[11])))
co=int32(*_u16(a,uint32((cm^int32(uint32((a9^X<<(uint(J)%32))&a8)>>(uint(J)%32)))<<(uint(Y)%32))+uint32(_consts[11])))
Z=co^a9<<(uint(J)%32)
ba=2
bb=I+ba
bc=a7-ba
if bc!=0{I=bb
a7=bc
X=Z
goto aa
}
if e&1==0{l=Z
goto c
}
bd=bb
aa=Z
goto W
R:l=0
goto c
S:ab=bf
bh=k&2147483646
ac=bg
ab:ad=1
cr=int32(*_u8(a,uint32(ab+ad)))
bi=65280
K=8
bj=int32(*_u16(a,uint32((cr^int32(uint32(ac&bi)>>(uint(K)%32)))<<(uint(ad)%32))+uint32(_consts[11])))
bk=2
ae=ab+bk
cs=int32(*_u8(a,uint32(ae)))
ct=int32(*_u16(a,uint32((int32(uint32((bj^ac<<(uint(K)%32))&bi)>>(uint(K)%32))^cs)<<(uint(ad)%32))+uint32(_consts[11])))
af=ct^bj<<(uint(K)%32)
bl=bh-bk
if bl!=0{ab=ae
bh=bl
ac=af
goto ab
}
if k&1==0{l=af
goto c
}
bm=ae
ag=af
goto T
H:bp= -1
if aT==0{ak=bp
goto n
}
Fn11415(m,o)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
ak=bp
goto n
g:N=ah
goto m
I:dE=int64(*_u32(a,uint32(b)+20))
if uint64(z)<uint64(dE){goto ac
}
ad:N=0
goto m
ac:cz= *_i32(a,uint32(b)+16)
br=cz+base.I32_wrap_i64(z)<<4
cA=int32(*_u8(a,uint32(br)+8))
if cA!=0{ah=br
goto g
}
goto ad
ae:ah=bq
goto g
l:bv= *_i32(a,uint32(L)+12)
if bv!= -1{bu=bv
goto J
}
goto ae
K:cD= *_i32(a,uint32(N))
n=cD
goto L
M:bx=Fn11463(m,bw,ai*48)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
*_i32(a,uint32(n))=bx
cN= *_i32(a,uint32(n)+8)
*_i32(a,uint32(n)+8)=cN<<1
cO= *_i32(a,uint32(n)+4)
aj=cO
by=bx
goto N
O:cP= *(*int32)(unsafe.Add(a,_consts[12]))
cQ=Fn11970(m,cP,9053760,0)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
bz= *_i32(a,uint32(d)+4)
if bz&64!=0{j=p
goto b
}
cS= *_i32(a,uint32(d))
bA=cS-1
*_i32(a,uint32(d))=bA
if bA!=0{j=p
goto b
}
if bz&128!=0{goto af
}
Fn11415(m,d)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
j=p
goto b
af:Fn38023(m,d)
a=m.M
j=p
goto b
P:Fn38023(m,d)
a=m.M
goto h
y:x= *_i32(a,uint32(Q))
if x==0{goto ag
}
bH=c+8
y= *_i32(a,uint32(b)+20)
t= *_i32(a,uint32(b+bF))
c6= *_i32(a,uint32(b)+8)
bI=c6&4
if bI!=0{goto ah
}
ao=3
if uint32(y)<=uint32(t){u=ao
goto d
}
c9= *_i32(a,uint32(b)+16)
ap=t
aq=c9+t<<5+8
ai:da=int32(*_u8(a,uint32(aq)))
if da!=0{R=ap
bL=ao
goto o
}
bK=ap+1
if y!=bK{ap=bK
aq=aq+32
goto ai
}
u=ao
d:bO=u
aj:if bO!=2{goto i
}
dc= *_i32(a,uint32(x)+4)
Fn6483(m,c+16,dc,9276622,5)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
de= *_i32(a,uint32(x)+4)
if de!=0{goto ak
}
al:dk=int32(*_i16(a,uint32(c)+8))
dl= *_i32(a,uint32(c)+16)
dm= *_i32(a,uint32(c)+20)
dn=Fn6974(m,A,dk,dl,dm)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if dn== -1{goto am
}
dp=int32(*_i16(a,uint32(c)+8))
dq= *_i32(a,uint32(as-83296+dp<<2))
dr= *_i32(a,uint32(dq))
ds=1
*_u8(a,uint32(dr)+93)=uint8(ds)
*_i32(a,uint32(c)+20)=0
goto z
ag:cZ= *(*int32)(unsafe.Add(a,_consts[12]))
c0=Fn11970(m,cZ,8956061,0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
Fn6961(m,b)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
Fn11415(m,q)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4= *_i32(a,uint32(c)+16)
Fn11415(m,c4)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
j=2
goto b
o:if uint32(y)<=uint32(R){u=bL
goto d
}
if bI!=0{goto an
}
db= *_i32(a,uint32(b)+16)
bM=db+R<<5
bN= *_i32(a,uint32(bM)+24)
if bN!=0{goto ao
}
dG= *_i64(a,uint32(bM)+16)
*_i64(a,uint32(bH))=dG
ap:u=2
goto d
ah:al=3
if uint32(y)<=uint32(t){u=al
goto d
}
c7= *_i32(a,uint32(b)+16)
am=t
an=c7+t<<4+8
aq:c8=int32(*_u8(a,uint32(an)))
if c8!=0{R=am
bL=al
goto o
}
bJ=am+1
if y!=bJ{am=bJ
an=an+16
goto aq
}
u=al
goto d
an: *_i64(a,uint32(bH))=base.I64_extend_i32_u(R)
goto ap
ao: *_i32(a,0)=bN
bO=1
goto aj
ak:ar=8
bP=0
ar:df= *_i32(a,uint32(x))
bQ=df+ar
dg= *_i32(a,uint32(bQ-8))
dh= *_i32(a,uint32(bQ))
Fn6484(m,c+16,dg,dh)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
bR=bP+1
dj= *_i32(a,uint32(x)+4)
if uint32(bR)<uint32(dj){ar=ar+24
bP=bR
goto ar
}
goto al
am:j=2
goto b
}
func Fn7120(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,C,D,E,d,f,F,G,g,H,I,J,h,i,j int32
var k,e,l,K,L,N,O,n,P,Q,R,S,T,c,U,V int32
var W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al int32
var am,an,ao,ap,aq,ar,as,at,au,av,o,aw,ax,ay,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL int32
var p,aM,aN,q,r,s,t,u,v,w,x,y,z,A int64
_,_,_,_,_,_,_,_,_,_,_,_,_=N,S,W,aa,ae,ai,am,aq,au,ay,aC,aG,aK
B=m.G0
b=B-128
m.G0=b
C= *_i32(a,uint32(l0)+28)
if C!=0{goto e
}
E= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(E-16))
if d==0{goto f
}
I=Fn13254(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=I
h= *_i32(a,uint32(d)+4)
if h&4194304!=0{goto g
}
if h&16777216==0{goto d
}
P= *_i32(a,uint32(d))
*_i32(a,uint32(b)+108)=16777216
*_i32(a,uint32(b)+104)=P
aN= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+88)=aN
Fn7101(m,b+88,b+112,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l1))
S=Fn13301(m,R,b+112)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d:c= *_i32(a,uint32(d)+4)
if c&32768!=0{goto h
}
i:if c&4096!=0{goto j
}
k:if c&256!=0{goto l
}
m:if c&128!=0{goto n
}
o:if c&64!=0{goto p
}
q:if c&16!=0{goto r
}
s:if c&32!=0{goto t
}
u:o=12
if c&o==o{goto v
}
if c&8!=0{goto w
}
if c&4==0{goto b
}
z=17179869184
*_i64(a,uint32(b)+104)=z
*_i64(a,uint32(b)+16)=z
Fn7101(m,b+16,b+112,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l1))
aG=Fn13301(m,aF,b+112)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
b:if c&2==0{goto c
}
A=8589934592
*_i64(a,uint32(b)+104)=A
*_i64(a,uint32(b))=A
Fn7101(m,b,b+112,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l1))
aK=Fn13301(m,aJ,b+112)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
c:m.G0=b+128
return
e:Fn11501(m)
a=m.M
D=m.ExcPending
if D==0{goto c
}
a:return
f:f= *(*int32)(unsafe.Add(a,_consts[13]))
if f!=0{goto x
}
y:g=0
Fn13876(m,g,8521472,g)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto c
x:F= *_i32(a,uint32(f)+16)
G= *(*int32)(unsafe.Add(a,_consts[14]))
if F==G{goto c
}
goto y
g:i= *_i32(a,uint32(d))
j= *_i32(a,uint32(i))
if j==0{goto d
}
k=i+4
e=k
z:p= *_i64(a,uint32(e))
*_i64(a,uint32(b)+104)=p
l=base.I32_wrap_i64(int64(uint64(p)>>32))
if l&2097152!=0{goto A
}
B:aM= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+96)=aM
Fn7101(m,b+96,b+112,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l1))
N=Fn13301(m,L,b+112)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
n=e+8
if uint32(n)<uint32(k+j<<3){e=n
goto z
}
goto d
A: *_i32(a,uint32(b)+108)=l& -2097153
goto B
h:q=140737488355328
*_i64(a,uint32(b)+104)=q
*_i64(a,uint32(b)+80)=q
Fn7101(m,b+80,b+112,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l1))
W=Fn13301(m,V,b+112)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto i
j:r=17592186044416
*_i64(a,uint32(b)+104)=r
*_i64(a,uint32(b)+72)=r
Fn7101(m,b+72,b+112,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l1))
aa=Fn13301(m,Z,b+112)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto k
l:s=1099511627776
*_i64(a,uint32(b)+104)=s
*_i64(a,uint32(b)+64)=s
Fn7101(m,b- -64,b+112,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l1))
ae=Fn13301(m,ad,b+112)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto m
n:t=549755813888
*_i64(a,uint32(b)+104)=t
*_i64(a,uint32(b)+56)=t
Fn7101(m,b+56,b+112,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(l1))
ai=Fn13301(m,ah,b+112)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto o
p:u=274877906944
*_i64(a,uint32(b)+104)=u
*_i64(a,uint32(b)+48)=u
Fn7101(m,b+48,b+112,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l1))
am=Fn13301(m,al,b+112)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto q
r:v=68719476736
*_i64(a,uint32(b)+104)=v
*_i64(a,uint32(b)+40)=v
Fn7101(m,b+40,b+112,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l1))
aq=Fn13301(m,ap,b+112)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto s
t:w=137438953472
*_i64(a,uint32(b)+104)=w
*_i64(a,uint32(b)+32)=w
Fn7101(m,b+32,b+112,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l1))
au=Fn13301(m,at,b+112)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto u
v:x=51539607552
*_i64(a,uint32(b)+104)=x
*_i64(a,uint32(b)+8)=x
Fn7101(m,b+8,b+112,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(l1))
ay=Fn13301(m,ax,b+112)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
w:y=34359738368
*_i64(a,uint32(b)+104)=y
*_i64(a,uint32(b)+24)=y
Fn7101(m,b+24,b+112,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(l1))
aC=Fn13301(m,aB,b+112)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
goto b
}
func Fn7430(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,at,b,c,f,k,au,F,l,n,o,G,H,I,p,J int32
var q,av,aw,K,ax,ay,r,s,L,az,N,t,O,u,P,Q int32
var v,R,aA,g,e,S,d,aB,T,w,h,i,U,j,x,V int32
var W,aC,X,aD,Y,y,Z,aa,ab,z,ac,ad,aE,ae,aF,A int32
var B,af,aG,aH,ag,ah,aI,aJ,aK,C,aL,aM,aN,D,aO,aP int32
var aQ,aR,aS,ai,aT,aU,aV,aW,aX,aY,aZ,a0,a1,aj,ak,al int32
var am,an,a2,a3,a4,a5,a6,ao,ap,aq,ar,as,a7,a8,a9,ba int32
var bb,bc int32
_,_=az,aS
E=0
at=m.G0
b=at-4320
m.G0=b
base.MemoryFill(m,b+80,E,int32(144))
c= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+20)
if E<=f{goto k
}
if c==0{s=f
goto l
}
e:av=int32(*_u8(a,uint32(c)+4))
if av&64!=0{r=f
goto f
}
aw= *_i32(a,uint32(c))
K=aw-1
*_i32(a,uint32(c))=K
if K!=0{r=f
goto f
}
Fn11415(m,c)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l0)+20)
r=ay
f: *_i32(a,uint32(l0))=0
s=r
l:if s== -1{goto m
}
L=s
n:az=Fn14042(m,L)
a=m.M
*_i32(a,uint32(l0)+20)= -1
m:N= *_i32(a,uint32(l1)+16)
if uint32(N-257)<4294967040{v= -1
goto g
}
t=l1+20
O=N
o:u=int32(*_u8(a,uint32(t)))
if uint32((u&223-65)&255)<26{goto d
}
if uint32((u-48)&255)<10{goto d
}
if u&254==44{goto d
}
v= -1
g:if v== -1{goto p
}
g= *_i32(a,uint32(l1)+16)
e= *_i32(a,uint32(l0)+8)
if uint32(g)<=uint32(e){goto h
}
S= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(S)+16)
if uint32(d+(g+e<<1)-4086)<4294963199{goto h
}
if d!=0{goto q
}
r:aB=47
*_u8(a,uint32(b+224+d))=uint8(aB)
T=d+1
w=l1+20
if e<=0{A=d
B=T
goto i
}
if e==1{goto s
}
h=w
i=d
U=e&2147483646
t:j=b+224+i
x=2
V=47
*_u8(a,uint32(j+x))=uint8(V)
W=1
aC=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(j+W))=uint8(aC)
X=4
*_u8(a,uint32(j+X))=uint8(V)
aD=int32(*_u8(a,uint32(h+W)))
*_u8(a,uint32(j+3))=uint8(aD)
Y=h+x
y=i+X
Z=U-x
if Z!=0{h=Y
i=y
U=Z
goto t
}
aa=i+5
if e&1==0{A=y
B=aa
goto i
}
ab=Y
z=y
ac=aa
u:ad=b+224
aE=int32(*_u8(a,uint32(ab)))
*_u8(a,uint32(ad+ac))=uint8(aE)
ae=z+2
aF=47
*_u8(a,uint32(ae+ad))=uint8(aF)
A=ae
B=z+3
i:af=b+224+B
aG=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
*_u8(a,uint32(af)+4)=uint8(aG)
aH= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(af))=aH
ag=b+A+230
if g!=0{goto v
}
w:ah=0
*_u8(a,uint32(ag+g))=uint8(ah)
aI=int32(*_u8(a,uint32(l1)+4))
if aI&64==ah{goto x
}
y: *_i32(a,uint32(l0))=l1
aK= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+64)=aK
C=Fn14064(m,b+224,352325632,b- -64)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(l0)+20)=C
if C!= -1{goto z
}
ao= *(*int32)(unsafe.Add(a,_consts[17]))
ap= *(*int32)(unsafe.Add(a,_consts[18]))
if ap==0{goto A
}
ar=ap
B:if uint32(ao)<=76{goto C
}
as=0
D:a7=int32(*_u16(a,uint32(as<<1)+uint32(_consts[19])))
a8= *_i32(a,uint32(ar)+20)
a9=Fn37851(m,a7+26781896,a8)
a=m.M
*_i32(a,uint32(b)+20)=a9
ba= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b)+24)=ba
*_i32(a,uint32(b)+16)=b+224
Fn10898(m,0,2,9536590,b+16)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
b:m.G0=b+4320
return
k:if c==0{L=f
goto n
}
if l1==c{goto b
}
k= *_i32(a,uint32(l1)+16)
au= *_i32(a,uint32(c)+16)
if k!=au{goto e
}
F=20
l=0
if k==l{q=l
goto j
}
n=l1+F
o=c+F
G=k
E:H=int32(*_u8(a,uint32(n)))
I=int32(*_u8(a,uint32(o)))
if H==I{goto F
}
q=H-I
j:if q!=0{goto e
}
goto b
F:p=1
J=G-p
if J!=0{n=n+p
o=o+p
G=J
goto E
}
q=l
goto j
a:return
G:v=0
goto g
d:P=1
Q=O-P
if Q!=0{t=t+P
O=Q
goto o
}
goto G
p:R=0
Fn10898(m,R,2,9025442,R)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
h: *_i32(a,uint32(b))=4096
Fn10898(m,0,2,8553597,b)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
q:base.MemoryCopy(m,b+224,S+20,d)
goto r
s:ab=w
z=d
ac=T
goto u
v:base.MemoryCopy(m,ag,w,g)
goto w
x:aJ= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=aJ+1
goto y
z:aM=Fn14066(m,C,b+80)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{goto H
}
I:aR= *_i32(a,uint32(l0)+20)
aS=Fn14042(m,aR)
a=m.M
*_i32(a,uint32(l0)+20)= -1
ai=0
Fn10898(m,ai,2,9016775,ai)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
c:aU= *_i32(a,uint32(l0)+20)
aV=Fn14094(m,aU,2)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV== -1{goto J
}
K:aY= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+48)=1
aZ=Fn14043(m,aY,2,b+48)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{goto b
}
a1= *_i32(a,uint32(l0)+20)
aj= *(*int32)(unsafe.Add(a,_consts[17]))
ak= *(*int32)(unsafe.Add(a,_consts[18]))
if ak==0{goto L
}
am=ak
M:if uint32(aj)<=76{goto N
}
an=0
O:a2=int32(*_u16(a,uint32(an<<1)+uint32(_consts[19])))
a3= *_i32(a,uint32(am)+20)
a4=Fn37851(m,a2+26781896,a3)
a=m.M
*_i32(a,uint32(b)+32)=a1
*_i32(a,uint32(b)+36)=a4
a5= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b)+40)=a5
Fn10898(m,0,2,9536623,b+32)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
H:D= *_i32(a,uint32(b)+108)
if D==0{goto c
}
aO=Fn14085(m)
a=m.M
if aO==D{goto c
}
aP=Fn14085(m)
a=m.M
if aP==D{goto c
}
aQ=Fn14085(m)
a=m.M
if aQ==0{goto c
}
goto I
J:aX= *(*int32)(unsafe.Add(a,_consts[17]))
if aX==27{goto c
}
goto K
L:al=28255024
*(*int32)(unsafe.Add(a,_consts[18]))=al
am=al
goto M
N:an=aj
goto O
A:aq=28255024
*(*int32)(unsafe.Add(a,_consts[18]))=aq
ar=aq
goto B
C:as=ao
goto D
}
func Fn10721(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var X,Y,Z,b,l,f,d,A,aa,ab,ac,B,ad,ae,af,C int32
var ag,ah,ai,D,aj,ak,al,am,an,ao,g,ap,aq,ar,k,as int32
var p,at,E,q,au,av,aw,ax,ay,az,h,aA,aB,aC,aD,r int32
var F,s,G,aE,aF,aG,aH,e,i,aI,aJ,aK,t,aL,aM,aN int32
var aO,aP,H,u,I,J,aQ,aR,aS,aT,v,K,L,aU,aV,aW int32
var aX,N,aY,aZ,a0,a1,n,a2,O,a3,a4,o,w,a5,x,a6 int32
var a7,a8,a9,P,ba,Q,bb,bc,bd,be,y,R,bf,z,bg,S int32
var bh,bi,T,bj,bk,U,bl,bm,j,bn,V,bo,bp,bq,br,bs int32
var bt,bu,bv,W,bw,bx,by,bz,bA,c int32
var bB,bC int64
_=ay
X=m.G0
Y=m.G4
if X-Y<65536{goto f
}
Z=m.G0
b=Z-608
m.G0=b
l=1
if l0==0{c=l
goto b
}
f= *_i32(a,uint32(l0))
if f==0{c=l
goto b
}
d= *_i32(a,uint32(f))
if d==0{c=l
goto b
}
A= *_i32(a,uint32(f)+52)
aa= *_i32(a,uint32(A)+24)
ab= *_i32(a,uint32(aa)+4)
m.T0[ab].(func(*base.Module,int32))(m,A)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
B= *_i32(a,uint32(d)+88)
ad= *_i32(a,uint32(B)+24)
ae= *_i32(a,uint32(ad)+4)
m.T0[ae].(func(*base.Module,int32))(m,B)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
C= *_i32(a,uint32(f)+88)
ag= *_i32(a,uint32(C)+556)
ah= *_i32(a,uint32(ag))
m.T0[ah].(func(*base.Module,int32))(m,C)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
D= *_i32(a,uint32(d)+136)
aj= *_i32(a,uint32(D)+556)
ak= *_i32(a,uint32(aj))
m.T0[ak].(func(*base.Module,int32))(m,D)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(f)+24)
if am!=0{goto g
}
h=f
h: *_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+8)=l1
aA= *_i32(a,uint32(d)+860)
aB= *_i32(a,uint32(aA)+44)
bB= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b))=bB
aC=m.T0[aB].(func(*base.Module,int32,int32)int32)(m,d,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==1{goto i
}
e= *_i32(a,uint32(l0))
if e==0{goto c
}
i= *_i32(a,uint32(e))
if i==0{goto c
}
aI= *_i32(a,uint32(i)+8)
aJ= *_i32(a,uint32(aI)+52)
m.T0[aJ].(func(*base.Module,int32))(m,b+8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
t=0
aL= *_i32(a,uint32(b)+16)
aM= *_i32(a,uint32(aL))
aN=m.T0[aM].(func(*base.Module,int32,int32)int32)(m,i,b+8)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==1{n=t
goto d
}
aP=int32(*_u8(a,uint32(b)+20))
if aP==255{goto j
}
bC= *_i64(a,uint32(b)+24)
*_i64(a,uint32(e)+8)=bC
N= *_i32(a,uint32(b)+32)
*_i32(a,uint32(i)+720)=N
*_i32(a,uint32(e)+32)=N
aY= *_i32(a,uint32(b)+36)
*_i32(a,uint32(e)+36)=aY
aZ= *_i32(a,uint32(i)+88)
a0= *_i32(a,uint32(b)+40)
*_i32(a,uint32(aZ))=a0
a1= *_i32(a,uint32(e)+52)
*_i64(a,uint32(a1)+8)=0
n=1
d:a2= *_i32(a,uint32(b)+16)
O= *_i32(a,uint32(a2)+8)
if O!=0{goto k
}
l:if n==0{c=1
goto b
}
a4= *_i32(a,uint32(h)+36)
if a4!=0{goto m
}
n:U= *_i32(a,uint32(h)+32)
if U!=0{goto o
}
p: *_i32(a,uint32(h)+24)=1
c=0
b:m.G0=b+608
return c
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:an= *_i32(a,uint32(d)+864)
ao= *_i32(a,uint32(an)+40)
g=m.T0[ao].(func(*base.Module,int32)int32)(m,d)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if g==0{c=l
goto b
}
aq= *_i32(a,uint32(g))
ar= *(*int32)(unsafe.Add(a,_consts[20]))
k=ar<<2+8
as= *(*int32)(unsafe.Add(a,_consts[21]))
p=m.T0[as].(func(*base.Module,int32)int32)(m,k)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
E=0
q=base.B2i32(k==E)
if q==E{goto q
}
r:if q==0{goto s
}
t:if q==0{goto u
}
v:au= *(*int32)(unsafe.Add(a,_consts[22]))
m.T0[au].(func(*base.Module,int32))(m,p)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(g)+4)
ax= *_i32(a,uint32(aw)+48)
ay=m.T0[ax].(func(*base.Module,int32,int32)int32)(m,g,1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
h=aq
goto h
q:base.MemoryCopy(m,p,l0,k)
goto r
s:base.MemoryCopy(m,l0,g,k)
goto t
u:base.MemoryCopy(m,g,p,k)
goto v
i:r= *_i32(a,uint32(h)+88)
F= *_i32(a,uint32(r)+556)
s= *_i32(a,uint32(d)+136)
G= *_i32(a,uint32(s)+520)
if G!=0{goto w
}
aG= *_i32(a,uint32(F))
m.T0[aG].(func(*base.Module,int32))(m,r)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
c=1
goto b
w:aE= *_i32(a,uint32(F)+4)
m.T0[aE].(func(*base.Module,int32,int32,int32,int32))(m,r,G,s+513,s)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
c=1
goto b
c:c=1
goto b
j:H=b+44
u= *_i32(a,uint32(e)+88)
I= *_i32(a,uint32(u)+556)
J= *_i32(a,uint32(b)+564)
if J!=0{goto x
}
aS= *_i32(a,uint32(I))
m.T0[aS].(func(*base.Module,int32))(m,u)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
y:v= *_i32(a,uint32(i)+136)
K= *_i32(a,uint32(v)+556)
L= *_i32(a,uint32(b)+564)
if L!=0{goto z
}
aW= *_i32(a,uint32(K))
m.T0[aW].(func(*base.Module,int32))(m,v)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
n=t
goto d
x:aQ= *_i32(a,uint32(I)+4)
m.T0[aQ].(func(*base.Module,int32,int32,int32,int32))(m,u,J,b+557,H)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto y
z:aU= *_i32(a,uint32(K)+4)
m.T0[aU].(func(*base.Module,int32,int32,int32,int32))(m,v,L,b+557,H)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
n=t
goto d
k:m.T0[O].(func(*base.Module,int32))(m,b+8)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto l
m:o= *_i32(a,uint32(l0))
if o==0{goto c
}
w= *_i32(a,uint32(o))
if w==0{goto c
}
a5= *(*int32)(unsafe.Add(a,_consts[23]))
x=Fn10547(m,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if x==0{goto c
}
a7= *_i32(a,uint32(w)+8)
a8= *_i32(a,uint32(a7)+40)
m.T0[a8].(func(*base.Module,int32))(m,b+8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
P=1
*_u8(a,uint32(b)+28)=uint8(P)
*_i32(a,uint32(b)+20)=x
ba= *_i32(a,uint32(o)+36)
if ba==0{z=P
goto e
}
Q=0
A:bb= *_i32(a,uint32(b)+16)
bc= *_i32(a,uint32(bb))
bd=m.T0[bc].(func(*base.Module,int32,int32)int32)(m,w,b+8)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
y=base.B2i32(bd!=1)
if y==0{z=y
goto e
}
R=Q+1
bf= *_i32(a,uint32(o)+36)
if uint32(R)<uint32(bf){Q=R
goto A
}
z=y
e:bg= *_i32(a,uint32(b)+16)
S= *_i32(a,uint32(bg)+8)
if S!=0{goto B
}
C:Fn10549(m,x)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
T=1
if z==0{c=T
goto b
}
bj=Fn10722(m,l0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==1{c=T
goto b
}
goto n
B:m.T0[S].(func(*base.Module,int32))(m,b+8)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto C
o:bl= *_i32(a,uint32(d)+864)
bm= *_i32(a,uint32(bl)+188)
j=m.T0[bm].(func(*base.Module,int32)int32)(m,U)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if j==0{goto D
}
*_i32(a,uint32(h)+28)=j
bs= *_i32(a,uint32(d)+864)
bt= *_i32(a,uint32(bs)+164)
bu=m.T0[bt].(func(*base.Module,int32)int32)(m,d)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(j)+4)=2
*_i32(a,uint32(j))=bu
W=1
bw= *_i32(a,uint32(j)+92)
bx=m.T0[bw].(func(*base.Module,int32,int32)int32)(m,j,d)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx==1{c=W
goto b
}
bz=Fn10722(m,l0)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz==1{c=W
goto b
}
goto p
D:V= *_i32(a,uint32(d)+136)
bo= *(*int32)(unsafe.Add(a,_consts[24]))
bp= *_i32(a,uint32(V)+556)
bq= *_i32(a,uint32(bp)+4)
m.T0[bq].(func(*base.Module,int32,int32,int32,int32))(m,V,2008,9431854,bo)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
c=1
goto b
}
func Fn10858(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var a8,cf,cg,ch,E,aA,a9,t,Y,c,b,ci,cj,s,F,G int32
var ba,aB,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,d,aC,bb,aD int32
var bc,Z,bd,aE,be,aa,bf,bg,aF,bh,ab,bi,k,h,l,H int32
var cu,ac,ad,aG,aH,bj,aI,bk,bl,aJ,I,J,K,u,v,w int32
var ae,af,bm,bn,aK,bo,bp,bq,ag,ah,cv,cw,cx,cy,cz,x int32
var cA,aL,cB,cC,cD,br,cE,cF,aM,cG,cH,cI,cJ,cK,cL,e int32
var aN,bs,aO,bt,ai,bu,aP,bv,aj,bw,bx,aQ,by,ak,bz,n int32
var i,o,L,cM,al,am,aR,aS,bA,aT,bB,bC,aU,N,O,P int32
var y,z,A,an,ao,bD,bE,aV,bF,bG,bH,ap,aq,cN,cO,bI int32
var bJ,p,bK,bL,bM,cP,bN,bO,bP,cQ,f,bQ,cR,cS,bR,bS int32
var aW,cT,cU,bT,cV,cW,aX,bU,aY,bV,Q,R,bW,cX,cY,cZ int32
var c0,c1,S,c2,bX,c3,bY,c4,c5,c6,c7,c8,g,aZ,bZ,a0 int32
var b0,ar,b1,a1,b2,as,b3,b4,a2,b5,at,b6,q,j,r,T int32
var c9,au,av,a3,a4,b7,a5,b8,b9,a6,U,V,W,B,C,D int32
var aw,ax,ca,cb,a7,cc,cd,ce,ay,az,da,db,X int32
var dc,dd,de,df,dg,dh int64
_,_,_=cw,cO,db
a8=0
cf=m.G0
cg=m.G4
if cf-cg<65536{goto u
}
ch=m.G0
E=ch-16
m.G0=E
aA=l0+700
a9= *_i32(a,uint32(l1)+32)
t= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0)+788)
b=l1+44
ci=Fn10859(m,t,Y,E+4,c,b)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if ci==0{goto v
}
c4= *_i32(a,uint32(l0)+704)
c5= *_i32(a,uint32(c4)+4)
m.T0[c5].(func(*base.Module,int32,int32))(m,aA,6)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
*_i32(a,uint32(l1)+564)=2006
c7= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(l1)+557)=c7
c8=int32(*(*uint16)(unsafe.Add(a,_consts[26])))
*_u16(a,uint32(l1)+561)=uint16(c8)
g= *(*int32)(unsafe.Add(a,_consts[27]))
aZ=512
if(b^g)&3!=0{goto w
}
if g&3==0{goto x
}
bZ=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(b))=uint8(bZ)
if bZ==0{goto y
}
a0=l1+45
b0=511
ar=g+1
if ar&3==0{q=a0
j=ar
r=b0
T=1
goto e
}
b1=int32(*_u8(a,uint32(ar)))
*_u8(a,uint32(a0))=uint8(b1)
if b1==0{B=a0
C=ar
D=b0
goto b
}
a1=l1+46
b2=510
as=g+2
if as&3==0{q=a1
j=as
r=b2
T=1
goto e
}
b3=int32(*_u8(a,uint32(as)))
*_u8(a,uint32(a1))=uint8(b3)
if b3==0{B=a1
C=as
D=b2
goto b
}
b4=3
a2=l1+47
b5=509
at=g+b4
if at&b4==0{q=a2
j=at
r=b5
T=1
goto e
}
b6=int32(*_u8(a,uint32(at)))
*_u8(a,uint32(a2))=uint8(b6)
if b6==0{B=a2
C=at
D=b5
goto b
}
q=l1+48
j=g+4
r=508
T=1
e:if T==0{ay=q
az=j
goto k
}
c9=int32(*_u8(a,uint32(j)))
if c9==0{U=q
V=j
W=r
goto l
}
if uint32(r)<4{U=q
V=j
W=r
goto l
}
au=q
av=j
a3=r
z:a4= *_i32(a,uint32(av))
b7= -2139062144
if(16843008-a4|a4)&b7!=b7{B=au
C=av
D=a3
goto b
}
*_i32(a,uint32(au))=a4
a5=4
b8=au+a5
b9=av+a5
a6=a3-a5
if 3<uint32(a6){au=b8
av=b9
a3=a6
goto z
}
U=b8
V=b9
W=a6
l:if W==0{ay=U
az=V
goto k
}
B=U
C=V
D=W
b:aw=B
ax=C
ca=D
A:cb=int32(*_u8(a,uint32(ax)))
*_u8(a,uint32(aw))=uint8(cb)
if cb==0{ay=aw
az=ax
goto k
}
a7=1
cc=aw+a7
cd=ax+a7
ce=ca-a7
if ce!=0{aw=cc
ax=cd
ca=ce
goto A
}
ay=cc
az=cd
k:da=0
*_u8(a,uint32(ay))=uint8(da)
db=Fn37997(m,az)
a=m.M
X=1
f:m.G0=E+16
return X
u:base.Wasm_trap_unreachable()
for{}
a:return 0
v:s=a8
F=a8
B:G= *_i32(a,uint32(E)+4)
if uint32(G)<16777215{goto C
}
ba=s+G
aB=Fn11463(m,F,ba)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl= *_i32(a,uint32(t)+8)
cm= *_i32(a,uint32(cl)+56)
cn=m.T0[cm].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,t,Y,aB+s,G,c,b)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if cn!=0{goto D
}
cx=Fn10859(m,t,Y,E+4,c,b)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx==0{s=ba
F=aB
goto B
}
E:Fn11415(m,aB)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
X=1
goto f
C:x=s+G
cA= *_i32(a,uint32(a9)+8)
aL=m.T0[cA].(func(*base.Module,int32,int32)int32)(m,a9,x+1)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
*_i32(a,uint32(l1)+24)=aL
if F!=0{goto F
}
br=aL
G:cE= *_i32(a,uint32(t)+8)
cF= *_i32(a,uint32(cE)+56)
aM=m.T0[cF].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,t,Y,br+s,G,c,b)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if aM!=0{goto H
}
I:bJ=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
p= *(*int32)(unsafe.Add(a,_consts[29]))
bK=0
bL=bJ&base.B2i32(p!=bK)
if bL==bK{goto q
}
bM= *_i32(a,uint32(p))
if bM!=12{goto J
}
K:dd= *_i64(a,uint32(p)+168)
*_i64(a,uint32(p)+168)=dd+1
q:bN=0
bO=base.B2i32(c!=bN)&bJ
if bO==bN{goto r
}
bP= *_i32(a,uint32(c))
if bP!=12{goto L
}
M:df= *_i64(a,uint32(c)+168)
*_i64(a,uint32(c)+168)=df+1
r: *_i32(a,uint32(l1)+28)=x
*_i32(a,uint32(l1))=x
f= *_i32(a,uint32(l1)+24)
bQ=int32(*_u8(a,uint32(f)))
if bQ==255{goto N
}
if 7<uint32(x){goto s
}
if bQ!=254{goto s
}
cX=1
*_u8(a,uint32(l1)+16)=uint8(cX)
if uint32(x)<5{goto g
}
cY=int32(*_u16(a,uint32(f)+1))
*_u16(a,uint32(l1)+18)=uint16(cY)
cZ=int32(*_u16(a,uint32(f)+3))
*_u16(a,uint32(l1)+20)=uint16(cZ)
g:X=aM
goto f
D:cp= *_i32(a,uint32(l0)+704)
cq= *_i32(a,uint32(cp)+4)
m.T0[cq].(func(*base.Module,int32,int32))(m,aA,6)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
*_i32(a,uint32(l1)+564)=2006
cs= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(l1)+557)=cs
ct=int32(*(*uint16)(unsafe.Add(a,_consts[26])))
*_u16(a,uint32(l1)+561)=uint16(ct)
d= *(*int32)(unsafe.Add(a,_consts[27]))
aC=512
if(b^d)&3!=0{goto O
}
if d&3==0{goto P
}
bb=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(b))=uint8(bb)
if bb==0{goto Q
}
aD=l1+45
bc=511
Z=d+1
if Z&3==0{k=aD
h=Z
l=bc
H=1
goto h
}
bd=int32(*_u8(a,uint32(Z)))
*_u8(a,uint32(aD))=uint8(bd)
if bd==0{u=aD
v=Z
w=bc
goto c
}
aE=l1+46
be=510
aa=d+2
if aa&3==0{k=aE
h=aa
l=be
H=1
goto h
}
bf=int32(*_u8(a,uint32(aa)))
*_u8(a,uint32(aE))=uint8(bf)
if bf==0{u=aE
v=aa
w=be
goto c
}
bg=3
aF=l1+47
bh=509
ab=d+bg
if ab&bg==0{k=aF
h=ab
l=bh
H=1
goto h
}
bi=int32(*_u8(a,uint32(ab)))
*_u8(a,uint32(aF))=uint8(bi)
if bi==0{u=aF
v=ab
w=bh
goto c
}
k=l1+48
h=d+4
l=508
H=1
h:if H==0{ag=k
ah=h
goto m
}
cu=int32(*_u8(a,uint32(h)))
if cu==0{I=k
J=h
K=l
goto n
}
if uint32(l)<4{I=k
J=h
K=l
goto n
}
ac=k
ad=h
aG=l
R:aH= *_i32(a,uint32(ad))
bj= -2139062144
if(16843008-aH|aH)&bj!=bj{u=ac
v=ad
w=aG
goto c
}
*_i32(a,uint32(ac))=aH
aI=4
bk=ac+aI
bl=ad+aI
aJ=aG-aI
if 3<uint32(aJ){ac=bk
ad=bl
aG=aJ
goto R
}
I=bk
J=bl
K=aJ
n:if K==0{ag=I
ah=J
goto m
}
u=I
v=J
w=K
c:ae=u
af=v
bm=w
S:bn=int32(*_u8(a,uint32(af)))
*_u8(a,uint32(ae))=uint8(bn)
if bn==0{ag=ae
ah=af
goto m
}
aK=1
bo=ae+aK
bp=af+aK
bq=bm-aK
if bq!=0{ae=bo
af=bp
bm=bq
goto S
}
ag=bo
ah=bp
m:cv=0
*_u8(a,uint32(ag))=uint8(cv)
cw=Fn37997(m,ah)
a=m.M
goto E
O:I=b
J=d
K=aC
goto n
P:k=b
h=d
l=aC
H=1
goto h
Q:u=b
v=d
w=aC
goto c
F:if s!=0{goto T
}
U:Fn11415(m,F)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD= *_i32(a,uint32(l1)+24)
br=cD
goto G
T:base.MemoryCopy(m,aL,F,s)
goto U
H:cH= *_i32(a,uint32(l0)+704)
cI= *_i32(a,uint32(cH)+4)
m.T0[cI].(func(*base.Module,int32,int32))(m,aA,6)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
*_i32(a,uint32(l1)+564)=2006
cK= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(l1)+557)=cK
cL=int32(*(*uint16)(unsafe.Add(a,_consts[26])))
*_u16(a,uint32(l1)+561)=uint16(cL)
e= *(*int32)(unsafe.Add(a,_consts[27]))
aN=512
if(b^e)&3!=0{goto V
}
if e&3==0{goto W
}
bs=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(b))=uint8(bs)
if bs==0{goto X
}
aO=l1+45
bt=511
ai=e+1
if ai&3==0{n=aO
i=ai
o=bt
L=1
goto i
}
bu=int32(*_u8(a,uint32(ai)))
*_u8(a,uint32(aO))=uint8(bu)
if bu==0{y=aO
z=ai
A=bt
goto d
}
aP=l1+46
bv=510
aj=e+2
if aj&3==0{n=aP
i=aj
o=bv
L=1
goto i
}
bw=int32(*_u8(a,uint32(aj)))
*_u8(a,uint32(aP))=uint8(bw)
if bw==0{y=aP
z=aj
A=bv
goto d
}
bx=3
aQ=l1+47
by=509
ak=e+bx
if ak&bx==0{n=aQ
i=ak
o=by
L=1
goto i
}
bz=int32(*_u8(a,uint32(ak)))
*_u8(a,uint32(aQ))=uint8(bz)
if bz==0{y=aQ
z=ak
A=by
goto d
}
n=l1+48
i=e+4
o=508
L=1
i:if L==0{ap=n
aq=i
goto o
}
cM=int32(*_u8(a,uint32(i)))
if cM==0{N=n
O=i
P=o
goto p
}
if uint32(o)<4{N=n
O=i
P=o
goto p
}
al=n
am=i
aR=o
Y:aS= *_i32(a,uint32(am))
bA= -2139062144
if(16843008-aS|aS)&bA!=bA{y=al
z=am
A=aR
goto d
}
*_i32(a,uint32(al))=aS
aT=4
bB=al+aT
bC=am+aT
aU=aR-aT
if 3<uint32(aU){al=bB
am=bC
aR=aU
goto Y
}
N=bB
O=bC
P=aU
p:if P==0{ap=N
aq=O
goto o
}
y=N
z=O
A=P
d:an=y
ao=z
bD=A
Z:bE=int32(*_u8(a,uint32(ao)))
*_u8(a,uint32(an))=uint8(bE)
if bE==0{ap=an
aq=ao
goto o
}
aV=1
bF=an+aV
bG=ao+aV
bH=bD-aV
if bH!=0{an=bF
ao=bG
bD=bH
goto Z
}
ap=bF
aq=bG
o:cN=0
*_u8(a,uint32(ap))=uint8(cN)
cO=Fn37997(m,aq)
a=m.M
bI=1
if aM==bI{X=bI
goto f
}
goto I
V:N=b
O=e
P=aN
goto p
W:n=b
i=e
o=aN
L=1
goto i
X:y=b
z=e
A=aN
goto d
J:dc= *_i64(a,uint32(p)+104)
cP= *_i32(a,uint32(l1))
*_i64(a,uint32(p)+104)=dc+base.I64_extend_i32_u(cP+4)
if bM==20{goto q
}
goto K
L:de= *_i64(a,uint32(c)+104)
cQ= *_i32(a,uint32(l1))
*_i64(a,uint32(c)+104)=de+base.I64_extend_i32_u(cQ+4)
if bP==20{goto r
}
goto M
N: *_i32(a,uint32(l1)+564)=2000
cR= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(l1)+557)=cR
cS=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
*_u8(a,uint32(l1)+561)=uint8(cS)
bR=1
bS=0
aW=x-bR
if uint32(aW)<3{R=bS
goto j
}
cT=int32(*_u16(a,uint32(f)+1))
*_i32(a,uint32(l1)+564)=cT
cU=int32(*_u8(a,uint32(f)+3))
if cU!=35{goto aa
}
if uint32(aW)<8{R=bS
goto j
}
bT=l1+557
cV=int32(*_u8(a,uint32(f)+8))
*_u8(a,uint32(bT)+4)=uint8(cV)
cW= *_i32(a,uint32(f)+4)
*_i32(a,uint32(bT))=cW
aX=f+9
ab:bU=0
aY=f+1-aX+aW
if aY==bU{R=bU
goto j
}
bV=512
if bV<=aY{goto ac
}
Q=aY
ad:if Q==0{R=Q
goto j
}
base.MemoryCopy(m,b,aX,Q)
R=Q
j:bW=0
*_u8(a,uint32(l1)+562)=uint8(bW)
*_u8(a,uint32(R+b))=uint8(bW)
X=bR
goto f
aa:aX=f+3
goto ab
ac:Q=bV
goto ad
s:c0=0
*_u8(a,uint32(l1)+16)=uint8(c0)
c1=int32(*_u8(a,uint32(l1)+36))
if c1!=0{goto ae
}
S=34
af:if bL==0{goto t
}
c2= *_i32(a,uint32(p))
if S==c2{goto t
}
bX=p+S<<3
dg= *_i64(a,uint32(bX)+8)
*_i64(a,uint32(bX)+8)=dg+1
t:if bO==0{goto g
}
c3= *_i32(a,uint32(c))
if S==c3{goto g
}
bY=c+S<<3
dh= *_i64(a,uint32(bY)+8)
*_i64(a,uint32(bY)+8)=dh+1
goto g
ae:S=35
goto af
w:U=b
V=g
W=aZ
goto l
x:q=b
j=g
r=aZ
T=1
goto e
y:B=b
C=g
D=aZ
goto b
}
func Fn11008(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var br,b,au,j,v,bs,bt,av,aw,L,N,ax,bu,ay,bv,az int32
var O,aA,P,aB,bw,bx,by,bz,aC,bA,w,bB,aD,aE,Q,R int32
var aF,bC,aG,bD,aH,S,aI,T,bE,x,U,bF,y,bG,k,l int32
var bH,aJ,bI,c,V,bJ,aK,W,aL,z,A,aM,bK,bL,aN,X int32
var aO,Y,n,bM,aP,bN,bO,bP,bQ,Z,o,p,aQ,aa,bR,ab int32
var ac,q,aR,ad,aS,aT,aU,ae,bS,aV,aW,aX,bT,e,bU,bV int32
var bW,bX,bY,bZ,b0,r,B,b1,s,t,b2,aY,b3,d,C,aZ int32
var a0,a1,af,f,ag,g,ah,b4,b5,ai,a2,a3,a4,D,E,b6 int32
var b7,b8,a5,a6,a7,aj,h,ak,i,al,b9,ca,am,a8,a9,ba int32
var F,G,cb,cc,cd,bb,an,ao,H,ce,cf,bc,bd,be,I,bf int32
var bg,bh,bi,bj,u,J,ap,bk,bl,bm,cg,ch,ci,aq,cj,ck int32
var bn,cl,cm,cn,co,cp int32
var bo,cq,cr,ar,cs,bp,as,bq,at,K,ct int64
_=cq
br=m.G0
b=br-32
m.G0=b
au= *(*int32)(unsafe.Add(a,_consts[30]))
if au!=0{goto q
}
j=l4
r:switch l3-1{case 0:goto s
case 1:goto t
case 2:goto u
default:}
b:m.G0=b+32
return
q:j=au
goto r
i:cp=0
*(*uint8)(unsafe.Add(a,_consts[31]))=uint8(cp)
goto b
v:bn= *_i32(a,uint32(l1))
cl= *_i32(a,uint32(bn)+16)
cm=Fn11472(m,bn+20,cl)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
*_i32(a,uint32(b)+8)=cm
Fn13516(m,28086896,b+8)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto b
t:d= *_i32(a,uint32(l0))
C= *_i32(a,uint32(d)+16)
if uint32(C)<4{goto i
}
aZ=d+20
a0=9274231
a1=int32(*_u8(a,uint32(aZ)))
if a1!=0{goto w
}
a4=a0
x:D=a4
E=0
e:b6=Fn37838(m,E)
a=m.M
b7=int32(*_u8(a,uint32(D)))
b8=Fn37838(m,b7)
a=m.M
if b6-b8==0{goto y
}
a6=9182370
a7=int32(*_u8(a,uint32(aZ)))
if a7!=0{goto z
}
ba=a6
A:F=ba
G=0
f:cb=Fn37838(m,G)
a=m.M
cc=int32(*_u8(a,uint32(F)))
cd=Fn37838(m,cc)
a=m.M
if cb-cd!=0{goto i
}
bb=1
*(*uint8)(unsafe.Add(a,_consts[32]))=uint8(bb)
*(*uint8)(unsafe.Add(a,_consts[31]))=uint8(bb)
an=d+24
ao=C-4
if ao!=0{goto B
}
C:bd=ao
be=an
D:if bd==0{goto b
}
I=C
E:bf=I+(d+19)
bg=int32(*_u8(a,uint32(bf)))
if base.B2i32(bg!=92)&base.B2i32(bg!=47)==0{goto F
}
bj=I-4
G:u=be
J=bj
H:ap=int32(*_u8(a,uint32(u)))
if ap==9{goto j
}
if ap==61{goto j
}
if ap!=32{goto I
}
j:bk=1
u=u+bk
J=J-bk
goto H
u:if l1==0{goto b
}
c= *_i32(a,uint32(l0))
bo= *_i64(a,uint32(c)+8)
if bo==0{goto J
}
ar=bo
K:V= *_i32(a,uint32(j)+16)
bJ= *_i32(a,uint32(j)+12)
aK= *_i32(a,uint32(V+(bJ|base.I32_wrap_i64(ar))<<2))
if aK== -1{goto L
}
W=aK+V
aL= *_i32(a,uint32(W)+24)
if aL==c{Y=W
goto k
}
z=W
A=aL
M:cs= *_i64(a,uint32(z)+16)
if cs!=ar{goto g
}
if A==0{goto g
}
aM= *_i32(a,uint32(A)+16)
bK= *_i32(a,uint32(c)+16)
if aM!=bK{goto g
}
bL=Fn37983(m,A+20,c+20,aM)
a=m.M
if bL==0{Y=z
goto k
}
g:aN= *_i32(a,uint32(z)+12)
if aN== -1{goto N
}
X=aN+V
aO= *_i32(a,uint32(X)+24)
if aO!=c{z=X
A=aO
goto M
}
Y=X
k:n=Y
l:if n!=0{goto O
}
P:aP=Fn38022(m,56)
a=m.M
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=aP
Fn13253(m,aP,8,8503,1)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(l0))
bP=Fn13286(m,j,bO,b+8)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Z=bP
Q:if l2==0{goto m
}
o= *_i32(a,uint32(l2))
p= *_i32(a,uint32(o)+16)
if p==0{goto m
}
aQ= *_i32(a,uint32(Z))
aa=int32(*_i8(a,uint32(o)+20))
if 57<aa{goto d
}
if aa<=47{goto R
}
S:ab=o+20
ac=b+24
q=0
aR=int32(*_u8(a,uint32(ab)))
ad=base.B2i32(aR==45)
aS=ab+ad
bp=int64(*_i8(a,uint32(aS)))
if base.B2i32(1<uint32(p))&base.B2i32(bp==48)!=0{e=q
goto c
}
if 19<p-ad{e=q
goto c
}
as=bp-48
*_i64(a,uint32(ac))=as
if aR==45{goto T
}
aT=1
U:if p!=aT{goto V
}
K=as
W:bT=int32(*_u8(a,uint32(ab)))
if bT==45{goto X
}
if K<0{e=q
goto c
}
Y:e=1
c:if e==0{goto d
}
ct= *_i64(a,uint32(b)+24)
bU=Fn13303(m,aQ,ct,l1)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
r=bU
n:B= *_i32(a,uint32(r))
b1=int32(*_u8(a,uint32(B)+4))
if b1&64!=0{goto Z
}
s= *_i32(a,uint32(B)+16)
t=Fn11413(m,(s+28)&-8)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(t)+16)=s
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=644245094401
aY=t+20
if s!=0{goto aa
}
ab:b3=0
*_u8(a,uint32(s+aY))=uint8(b3)
*_i32(a,uint32(r))=t
goto b
s:if l1==0{goto b
}
v= *_i32(a,uint32(l0))
bs=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
if bs!=0{x=v
goto h
}
bt= *_i32(a,uint32(v)+16)
if bt==9{goto ac
}
w=v
ad:bB= *_i32(a,uint32(w)+16)
if bB!=14{x=w
goto h
}
aD=w+20
aE=8743891
if aD==aE{goto ae
}
Q=aD
R=aE
aF=14
af:bC=int32(*_u8(a,uint32(Q)))
aG=int32(*_u8(a,uint32(bC)+uint32(_consts[9])))
bD=int32(*_u8(a,uint32(R)))
aH=int32(*_u8(a,uint32(bD)+uint32(_consts[9])))
if aG==aH{goto ag
}
T=aG-aH
o:if T==0{goto v
}
bE= *_i32(a,uint32(l0))
x=bE
h:U=Fn13286(m,j,x,l1)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
y= *_i32(a,uint32(U))
bG=int32(*_u8(a,uint32(y)+4))
if bG&64!=0{goto ah
}
k= *_i32(a,uint32(y)+16)
l=Fn11413(m,(k+28)&-8)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
*_i32(a,uint32(l)+16)=k
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=644245094401
aJ=l+20
if k!=0{goto ai
}
aj:bI=0
*_u8(a,uint32(k+aJ))=uint8(bI)
*_i32(a,uint32(U))=l
goto b
ac:av=v+20
aw=8744901
if av==aw{goto ak
}
L=av
N=aw
ax=9
al:bu=int32(*_u8(a,uint32(L)))
ay=int32(*_u8(a,uint32(bu)+uint32(_consts[9])))
bv=int32(*_u8(a,uint32(N)))
az=int32(*_u8(a,uint32(bv)+uint32(_consts[9])))
if ay==az{goto am
}
P=ay-az
p:if P==0{goto an
}
aC= *_i32(a,uint32(l0))
bA=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
if bA!=0{x=aC
goto h
}
w=aC
goto ad
ak:P=0
goto p
ao:P=0
goto p
am:O=1
aA=ax-O
if aA!=0{L=L+O
N=N+O
ax=aA
goto al
}
goto ao
an:aB= *_i32(a,uint32(l1))
bw= *_i32(a,uint32(aB)+16)
bx=Fn11472(m,aB+20,bw)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(b)+8)=bx
Fn13516(m,28086924,b+8)
a=m.M
bz=m.ExcPending
if bz==0{goto b
}
a:return
ae:T=0
goto o
ap:T=0
goto o
ag:S=1
aI=aF-S
if aI!=0{Q=Q+S
R=R+S
aF=aI
goto af
}
goto ap
ah: *_i32(a,uint32(U))=y
goto b
ai:base.MemoryCopy(m,aJ,y+20,k)
goto aj
J:cq=Fn13772(m,c)
a=m.M
cr= *_i64(a,uint32(c)+8)
ar=cr
goto K
L:n=0
goto l
N:n=0
goto l
O:bM=int32(*_u8(a,uint32(n)+8))
if bM==7{Z=n
goto Q
}
goto P
m:bY= *_i32(a,uint32(Z))
bZ=Fn13301(m,bY,l1)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
r=bZ
goto n
d:bW=Fn13286(m,aQ,o,l1)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
r=bW
goto n
R:if aa!=45{goto d
}
bR=int32(*_u8(a,uint32(o)+21))
if uint32((bR-58)&255)<246{goto d
}
goto S
T:aT=2
goto U
V:aU=ad^ -1+p
bq=as
ae=aS+1
aq:bS=int32(*_u8(a,uint32(ae)))
aV=bS-48
if 9<uint32(aV&255){e=q
goto c
}
at=bq*10+base.I64_extend_i32_u(aV)&255
*_i64(a,uint32(ac))=at
aW=1
aX=aU-aW
if aX!=0{aU=aX
bq=at
ae=ae+aW
goto aq
}
K=at
goto W
X:if K-1<0{e=q
goto c
}
*_i64(a,uint32(ac))=0-K
goto Y
Z: *_i32(a,uint32(r))=B
goto b
aa:base.MemoryCopy(m,aY,B+20,s)
goto ab
w:af=d+21
f=a0
ag=3
g=a1
ar:ah=int32(*_u8(a,uint32(f)))
if ah==0{D=f
E=g
goto e
}
if ag==0{D=f
E=g
goto e
}
if g!=ah{goto as
}
at:ai=1
a2=f+ai
a3=int32(*_u8(a,uint32(af)))
if a3!=0{af=af+ai
f=a2
ag=ag-ai
g=a3
goto ar
}
a4=a2
goto x
as:b4=Fn37838(m,g)
a=m.M
b5=Fn37838(m,ah)
a=m.M
if b4!=b5{D=f
E=g
goto e
}
goto at
y:a5=1
*(*uint8)(unsafe.Add(a,_consts[33]))=uint8(a5)
*(*uint8)(unsafe.Add(a,_consts[31]))=uint8(a5)
bd=C-4
be=d+24
goto D
z:aj=d+21
h=a6
ak=3
i=a7
au:al=int32(*_u8(a,uint32(h)))
if al==0{F=h
G=i
goto f
}
if ak==0{F=h
G=i
goto f
}
if i!=al{goto av
}
aw:am=1
a8=h+am
a9=int32(*_u8(a,uint32(aj)))
if a9!=0{aj=aj+am
h=a8
ak=ak-am
i=a9
goto au
}
ba=a8
goto A
av:b9=Fn37838(m,i)
a=m.M
ca=Fn37838(m,al)
a=m.M
if b9!=ca{F=h
G=i
goto f
}
goto aw
B:H=an
ax:ce=int32(*_u8(a,uint32(H)))
cf=int32(*_u8(a,uint32(ce)+uint32(_consts[9])))
*_u8(a,uint32(H))=uint8(cf)
bc=H+1
if uint32(bc)<uint32(an+ao){H=bc
goto ax
}
goto C
F:bh=0
*_u8(a,uint32(bf))=uint8(bh)
bi=I-1
if bi!=4{I=bi
goto E
}
bj=bh
goto G
I:bl=Fn13251(m,l4,u,J)
a=m.M
if bl==0{goto ay
}
aq=bl
az:cj=int32(*_u8(a,uint32(aq)+8))
if cj!=7{goto b
}
ck= *_i32(a,uint32(aq))
*(*int32)(unsafe.Add(a,_consts[30]))=ck
goto b
ay:bm=Fn38022(m,56)
a=m.M
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=bm
Fn13253(m,bm,8,8503,1)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch=Fn13293(m,l4,u,J,b+8)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
aq=ch
goto az
}
func Fn12091(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,Z,b,q,w,x,y,z,A,B,i,r,e,n,p,aa int32
var ab,ac,ad,ae,C,af,D,ag,s,ah,ai,aj,ak,al,E,am int32
var t,an,ao,ap,aq,ar,as,at,au,h,g,j,av,k,aw,F int32
var G,ax,H,I,ay,az,aA,J,c,aB,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aN,K,aO,L,aP,N,aQ,O,aR,aS,aT int32
var f,l,aU,P,Q,aV,R,S,aW,aX,aY,T,d,aZ,a0,a1 int32
var a2,a3,a4,a5,U,a6,V,a7,W,a8,u,X,Y,a9,ba,bb int32
var o int32
var bc,bd,be,bf,bg int64
_,_,_=aE,aK,a2
v=0
Z=m.G0
b=Z-48
m.G0=b
*_i32(a,uint32(b)+40)=v
q= *_i32(a,uint32(l0)+24)
if q==v{goto p
}
w=1
if q&w==0{goto q
}
x=q& -2
y= *_i32(a,uint32(x))
if y==0{o=w
goto e
}
z=x+8
A=z
B=z+y<<2
r:i=0
r=A
s:e= *_i32(a,uint32(r))
n= *_i32(a,uint32(e)+28)
p=int32(*_u8(a,uint32(l1)+8))
if int32(uint32(n)>>(uint(p)%32))&1!=0{goto l
}
if n&29360128==0{goto m
}
if p!=8{goto m
}
aa= *_i32(a,uint32(e)+20)
ab= *_i32(a,uint32(l1))
ac= *_i32(a,uint32(ab)+16)
bc= *_i64(a,uint32(e+24))
*_i64(a,uint32(b)+8)=bc
ad=Fn12058(m,aa,b+8,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{goto l
}
if l2==0{goto n
}
d:aT=m.G0
f=aT-32
m.G0=f
bf= *_i64(a,uint32(e)+24)
*_i64(a,uint32(f)+16)=bf
l=Fn11835(m,f+16)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
P=int32(*_u8(a,uint32(l1)+8))
if P==10{goto t
}
R=l1
S=P
u:switch S&255-2{case 0:goto v
case 1:goto w
case 2:goto x
case 3:goto y
case 4:goto z
case 5:goto A
case 6:goto B
case 7:goto C
case 8,9,13,15:goto D
case 10:goto E
case 11:goto F
case 12:goto G
case 14:goto H
case 16:goto I
case 17:goto J
default:T=8793884
}
K:d=T
b:aZ= *_i32(a,uint32(e)+20)
a0= *_i32(a,uint32(aZ)+4)
a1= *_i32(a,uint32(e)+8)
a2=Fn11837(m,a1,f+28,f+24,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(f))=d
*_i32(a,uint32(f)+4)=a0
*_i32(a,uint32(f)+12)=l
a4= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+8)=a4
Fn13878(m,9203264,f)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
U= *_i32(a,uint32(l)+4)
if U&64!=0{goto f
}
a6= *_i32(a,uint32(l))
V=a6-1
*_i32(a,uint32(l))=V
if V!=0{goto f
}
if U&128!=0{goto L
}
Fn11415(m,l)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
f:W=32
m.G0=f+W
Fn13803(m,b+W)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
M:o=0
e:m.G0=b+48
return o
p:o=1
goto e
q:A=l0+24
B=l0+28
goto r
N:Y=1
a9=int32(*_u8(a,uint32(b)+40))
if a9==0{o=Y
goto e
}
Fn13803(m,l1)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l1)+8)=bb
bg= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l1))=bg
o=Y
goto e
g:X=r+4
if uint32(X)<uint32(B){i=u
r=X
goto s
}
goto N
h:h=m.G0
g=h+ -64
m.G0=g
bd= *_i64(a,uint32(i)+24)
*_i64(a,uint32(g)+48)=bd
j=Fn11835(m,h+-16)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
be= *_i64(a,uint32(e)+24)
*_i64(a,uint32(g)+40)=be
k=Fn11835(m,h+-24)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
F=int32(*_u8(a,uint32(l1)+8))
if F==10{goto O
}
H=l1
I=F
P:switch I&255-2{case 0:goto Q
case 1:goto R
case 2:goto S
case 3:goto T
case 4:goto U
case 5:goto V
case 6:goto W
case 7:goto X
case 8,9,13,15:goto Y
case 10:goto Z
case 11:goto aa
case 12:goto ab
case 14:goto ac
case 16:goto ad
case 17:goto ae
default:J=8793884
}
af:c=J
c:aB= *_i32(a,uint32(i)+20)
aC= *_i32(a,uint32(aB)+4)
aD= *_i32(a,uint32(i)+8)
aE=Fn11837(m,aD,h+-4,h+-8,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(g)+56)
aH= *_i32(a,uint32(e)+20)
aI= *_i32(a,uint32(aH)+4)
aJ= *_i32(a,uint32(e)+8)
aK=Fn11837(m,aJ,h+-4,h+-8,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(h+-48))=aI
*_i32(a,uint32(h+-40))=k
aM= *_i32(a,uint32(g)+56)
*_i32(a,uint32(h+-44))=aM
*_i32(a,uint32(g))=c
*_i32(a,uint32(g)+4)=aC
*_i32(a,uint32(g)+8)=aG
*_i32(a,uint32(g)+12)=j
Fn13878(m,8740064,g)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
K= *_i32(a,uint32(j)+4)
if K&64!=0{goto i
}
aO= *_i32(a,uint32(j))
L=aO-1
*_i32(a,uint32(j))=L
if L!=0{goto i
}
if K&128!=0{goto ag
}
Fn11415(m,j)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
i:N= *_i32(a,uint32(k)+4)
if N&64!=0{goto j
}
aQ= *_i32(a,uint32(k))
O=aQ-1
*_i32(a,uint32(k))=O
if O!=0{goto j
}
if N&128!=0{goto ah
}
Fn11415(m,k)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
j:m.G0=g- -64
Fn13803(m,b+32)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto M
ai:al=int32(*_u8(a,uint32(b)+40))
if al==0{goto h
}
E= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=E
am= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+20)=am
t= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+16)=t
if E&65280!=0{goto aj
}
ak:ao= *_i32(a,uint32(e)+28)
ap=Fn12050(m,ao,b+16)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{goto al
}
as=Fn13691(m,b+32,b+16)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn13803(m,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if as!=0{u=i
goto g
}
goto h
o:u=e
goto g
k:if i!=0{goto ai
}
D= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+40)=D
ag= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+36)=ag
s= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+32)=s
if D&65280!=0{goto am
}
an:ai= *_i32(a,uint32(e)+28)
aj=Fn12050(m,ai,b+32)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto d
}
goto o
ao:if n&32==0{goto d
}
if p!=4{goto d
}
goto k
l:if i==0{goto o
}
af=int32(*_u8(a,uint32(b)+40))
if af==0{u=i
goto g
}
goto h
n:if n&112!=0{goto k
}
C=12
if n&C==C{goto k
}
goto d
m:if l2!=0{goto ao
}
if p==1{goto d
}
goto n
a:return 0
am:ah= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ah+1
goto an
aj:an= *_i32(a,uint32(t))
*_i32(a,uint32(t))=an+1
goto ak
al:Fn13803(m,b+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto d
ad:J=8787396
goto af
R:c=8879606
goto c
Q:c=8905609
goto c
Y:base.Wasm_trap_unreachable()
for{}
ae:c=8524527
goto c
ac:c=9023364
goto c
ab:c=9017202
goto c
V:c=8423666
goto c
aa:c=8952703
goto c
Z:c=8952984
goto c
X:c=8987399
goto c
U:c=8850815
goto c
T:c=8524692
goto c
S:c=8482294
goto c
W:ay= *_i32(a,uint32(H))
az= *_i32(a,uint32(ay)+16)
aA= *_i32(a,uint32(az)+4)
c=aA+20
goto c
O:G= *_i32(a,uint32(l1))
ax=int32(*_u8(a,uint32(G)+16))
H=G+8
I=ax
goto P
ag:Fn38023(m,j)
a=m.M
goto i
ah:Fn38023(m,k)
a=m.M
goto j
I:T=8787396
goto K
w:d=8879606
goto b
v:d=8905609
goto b
D:base.Wasm_trap_unreachable()
for{}
J:d=8524527
goto b
H:d=9023364
goto b
G:d=9017202
goto b
A:d=8423666
goto b
F:d=8952703
goto b
E:d=8952984
goto b
C:d=8987399
goto b
z:d=8850815
goto b
y:d=8524692
goto b
x:d=8482294
goto b
B:aW= *_i32(a,uint32(R))
aX= *_i32(a,uint32(aW)+16)
aY= *_i32(a,uint32(aX)+4)
d=aY+20
goto b
t:Q= *_i32(a,uint32(l1))
aV=int32(*_u8(a,uint32(Q)+16))
R=Q+8
S=aV
goto u
L:Fn38023(m,l)
a=m.M
goto f
}
func Fn12286(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Z,f,aa,q,C,D,ab,k,o,E,F,G,H,b,r,I int32
var ac,ad,ae,g,af,ag,J,s,ah,ai,aj,t,ak,al,K,am int32
var L,an,ao,ap,aq,ar,h,as,at,au,av,aw,N,ax,ay,c int32
var i,az,O,aA,aB,aC,aD,u,aE,d,aF,P,Q,aG,aH,l int32
var aI,aJ,v,aK,aL,aM,aN,aO,R,aP,w,aQ,e,aR,aS,p int32
var x,aT,S,aU,n,aV,y,aW,aX,z,T,aY,j,aZ,U,a0 int32
var a1,a2,a3,a4,a5,A,a6,V,a7,W,a8,a9,ba,B,bb,X int32
var bc,Y,bd,be,bf int32
Z=m.G0
f=Z-16
m.G0=f
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(f)+12)=0
aa= *_i32(a,uint32(l1)+4)
q=l0+aa
C=int32(*_u8(a,uint32(q)+8))
if C==12{goto m
}
k=q
o=C
n:E=o&255
if E==7{goto o
}
if E==10{goto p
}
b=k
r=o
q:I=r&255
if I!=8{goto r
}
g= *_i32(a,uint32(b))
af= *_i32(a,uint32(g))
*_i32(a,uint32(g))=af+1
ag= *_i32(a,uint32(l1)+8)
J= *_i32(a,uint32(l1)+32)
s=l0+J
ah=int32(*_u8(a,uint32(s)+8))
switch ah{case 0:goto s
default:t=s
case 10:goto t
}
f:Fn12278(m,g,l0+ag,t,l1,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(g))
K=al-1
*_i32(a,uint32(g))=K
if K!=0{goto b
}
Fn13596(m,g)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
b:a5= *_i32(a,uint32(l1)+8)
A=l0+a5
a6=int32(*_u8(a,uint32(A)+9))
if a6==0{goto g
}
V= *_i32(a,uint32(A))
a7= *_i32(a,uint32(V))
W=a7-1
*_i32(a,uint32(V))=W
if W!=0{goto g
}
a8= *_i32(a,uint32(A))
Fn13802(m,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
g:ba= *_i32(a,uint32(l1)+4)
B=l0+ba
bb=int32(*_u8(a,uint32(B)+9))
if bb==0{goto h
}
X= *_i32(a,uint32(B))
bc= *_i32(a,uint32(X))
Y=bc-1
*_i32(a,uint32(X))=Y
if Y!=0{goto h
}
bd= *_i32(a,uint32(B))
Fn13802(m,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
h:bf= *_i32(a,uint32(l0))
m.G0=f+16
return bf+56
m:D= *_i32(a,uint32(q))
ab=int32(*_u8(a,uint32(D)+8))
k=D
o=ab
goto n
d:a3=int32(*_u8(a,uint32(l1)+27))
if a3==0{goto b
}
a4= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+a4)+8)=1
goto b
c:i= *_i32(a,uint32(c))
az= *_i32(a,uint32(i))
if uint32(az)<2{goto u
}
O=Fn13279(m,i)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=O
aB=int32(*_u8(a,uint32(i)+4))
if aB&64!=0{u=O
goto i
}
aC= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aC-1
aD= *_i32(a,uint32(c))
u=aD
i:aE= *_i32(a,uint32(l1)+8)
d=Fn12284(m,u,l0+aE,l0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if d==0{goto d
}
P= *_i32(a,uint32(l1)+32)
Q=l0+P
aG=int32(*_u8(a,uint32(Q)+8))
if aG==0{goto v
}
l=Q
w:aI=int32(*_u8(a,uint32(d)+9))
if aI==0{e=d
goto j
}
aJ=int32(*_u8(a,uint32(d)+8))
if aJ==10{goto x
}
w=d
y:aQ= *_i32(a,uint32(w))
*_i32(a,uint32(f)+12)=aQ
e=w
j:aR=int32(*_u8(a,uint32(l)+8))
if aR==10{goto z
}
p=l
A:x= *_i32(a,uint32(p))
aT= *_i32(a,uint32(p)+4)
S= *_i32(a,uint32(p)+8)
*_i32(a,uint32(e)+8)=S
*_i32(a,uint32(e)+4)=aT
*_i32(a,uint32(e))=x
if S&65280==0{n=e
goto k
}
aU= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aU+1
n=e
k:aV=int32(*_u8(a,uint32(l1)+27))
if aV==0{goto l
}
y= *_i32(a,uint32(n))
aW= *_i32(a,uint32(n)+4)
aX= *_i32(a,uint32(l1)+12)
z=l0+aX
T= *_i32(a,uint32(n)+8)
*_i32(a,uint32(z)+8)=T
*_i32(a,uint32(z)+4)=aW
*_i32(a,uint32(z))=y
if T&65280==0{goto l
}
aY= *_i32(a,uint32(y))
*_i32(a,uint32(y))=aY+1
l:j= *_i32(a,uint32(f)+12)
if j==0{goto b
}
aZ= *_i32(a,uint32(j))
U=aZ-1
*_i32(a,uint32(j))=U
if U==0{goto B
}
a1= *_i32(a,uint32(j)+4)
if a1&-1008!=0{goto b
}
Fn13207(m,j)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
o:c=k
goto c
p:F= *_i32(a,uint32(k))
G=F+8
H=int32(*_u8(a,uint32(F)+16))
if H==7{c=G
goto c
}
b=G
r=H
goto q
C:if uint32(r&255)<=2{goto D
}
Fn12279(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto d
r:if I!=6{goto C
}
ac= *_i32(a,uint32(l1)+8)
ad= *_i32(a,uint32(l1)+32)
Fn12277(m,b,l0+ac,l0+ad,l1,l0)
a=m.M
ae=m.ExcPending
if ae==0{goto b
}
a:return 0
t:aj= *_i32(a,uint32(s))
t=aj+8
goto f
s:Fn12090(m,J,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
t=28089048
goto f
D:if o&255!=10{goto e
}
L= *_i32(a,uint32(k))
an= *_i32(a,uint32(L)+24)
if an==0{goto e
}
ao=Fn12087(m,L)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!=0{goto e
}
aq=int32(*_u8(a,uint32(l1)+27))
if aq&6==0{goto b
}
ar= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ar)+8)=0
goto b
e:h=Fn13254(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b))=h
at=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if at!=2{c=b
goto c
}
au= *_i32(a,uint32(h))
*_i32(a,uint32(h))=au+1
Fn13870(m,8192,9041323,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(h))
N=aw-1
*_i32(a,uint32(h))=N
if N!=0{c=b
goto c
}
Fn13315(m,h)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto d
u:u=i
goto i
v:Fn12090(m,P,l0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
l=28089048
goto w
x:v= *_i32(a,uint32(d))
aK= *_i32(a,uint32(v)+24)
if aK!=0{goto E
}
R=v+8
aP=int32(*_u8(a,uint32(v)+17))
if aP==0{e=R
goto j
}
w=R
goto y
E:aL= *_i32(a,uint32(l0)+12)
aM= *_i32(a,uint32(aL)+4)
aN=Fn12092(m,d,l,8,int32(uint32(aM)>>31),f+12)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
n=aN
goto k
z:aS= *_i32(a,uint32(l))
p=aS+8
goto A
B:Fn13802(m,j)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
goto b
}
func Fn12536(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,I,J,K,L,b,N,O,P,Q,R,S,T,U,V,W int32
var X,g,Y,Z,aa,ab,h,i,ac,ad,j,p,ae,af,ag,ah int32
var ai,aj,q,ak,al,am,r,an,s,ao,ap,aq,t,k,ar,l int32
var as,at,c,u,au,av,aw,ax,v,ay,az,aA,w,aB,f,aC int32
var x,e,aD,aE,y,z,aF,aG,aH,aI,aJ,d,A,aK,B,C int32
var aL,aM,aN,D,aO,aP,aQ,aR,aS,aT,aU,aV,n,aW,E,F int32
var aX,aY,aZ,G,o,a0 int32
var a1 int64
_,_,_=aJ,aL,aP
H=m.G0
I=m.G4
if H-I<65536{goto k
}
J=m.G0
m.G0=J-32
*_i32(a,uint32(l0))=l1
K= *_i32(a,uint32(l1)+4)
L= *_i32(a,uint32(l1)+16)
b=Fn12537(m,K,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[13]))
if O!=0{goto l
}
switch b+1{case 0:goto m
case 1:goto n
default:}
X= *_i32(a,uint32(b)+64)
if X!=1{goto c
}
g= *_i32(a,uint32(b)+68)
Y=int32(*_u8(a,uint32(g)+24))
if Y!=62{goto c
}
Z=int32(*_u8(a,uint32(g)+25))
if Z!=1{goto c
}
aa= *(*int32)(unsafe.Add(a,_consts[34]))
if aa!=8755{goto c
}
ab=int32(*_u8(a,uint32(l1)+27))
if ab==0{goto f
}
h= *_i32(a,uint32(g)+4)
i= *_i32(a,uint32(h))
ac= *_i32(a,uint32(h)+4)
ad= *_i32(a,uint32(l1)+12)
j=l0+ad
p= *_i32(a,uint32(h)+8)
*_i32(a,uint32(j)+8)=p
*_i32(a,uint32(j)+4)=ac
*_i32(a,uint32(j))=i
if p&65280==0{goto f
}
ae= *_i32(a,uint32(i))
*_i32(a,uint32(i))=ae+1
f:Fn13624(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn13619(m,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn11460(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b:o=l1+28
g:a0=m.G0
m.G0=a0+32
return o
k:base.Wasm_trap_unreachable()
for{}
a:return 0
h:o=G
goto g
e:aZ= *_i32(a,uint32(l0))
G=aZ
goto h
l:if uint32(b-1)<=4294967293{goto o
}
p:R=int32(*_u8(a,uint32(l1)+27))
if R&6==0{goto e
}
S= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+S)+8)=0
goto e
o:Fn13619(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn11460(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto p
n:V=int32(*_u8(a,uint32(l1)+27))
if V==0{goto b
}
W= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+W)+8)=2
goto b
m:T=int32(*_u8(a,uint32(l1)+27))
if T==0{goto b
}
U= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+U)+8)=3
goto b
c:ai=int32(*_u8(a,uint32(l1)+27))
if ai!=0{goto q
}
q=0
r:ak= *_i32(a,uint32(l0)+12)
al= *_i32(a,uint32(ak)+12)
*_i32(a,uint32(b)+12)=al
am= *_i32(a,uint32(b)+44)
r=am+3
an= *_i32(a,uint32(l0)+24)
s=an&776
ao= *_i32(a,uint32(l0)+16)
ap=int32(*_u8(a,uint32(b)))
if ap!=1{goto s
}
t=r
t:k=t<<4
ar= *(*int32)(unsafe.Add(a,_consts[35]))
l= *(*int32)(unsafe.Add(a,_consts[36]))
if uint32(ar-l)<uint32(k){goto u
}
*(*int32)(unsafe.Add(a,_consts[36]))=l+k
c=l
u=s|1114112
v: *_i32(a,uint32(c)+28)=0
*_i32(a,uint32(c)+24)=u
*_i32(a,uint32(c)+16)=ao
*_i32(a,uint32(c)+12)=b
au=int32(*_u8(a,uint32(l0)+26))
if au&16!=0{goto w
}
aw=Fn12041(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
v=aw
x: *_i32(a,uint32(c)+32)=l0
*_i32(a,uint32(c)+36)=v
*_i32(a,uint32(c)+8)=q
*_i32(a,uint32(c)+4)=0
ay= *_i32(a,uint32(b)+68)
*_i32(a,uint32(c))=ay
az= *_i32(a,uint32(b)+60)
if az!=0{goto y
}
z:w= *_i32(a,uint32(b)+36)
if w!=0{e=w
goto i
}
aB= *_i32(a,uint32(b)+56)
f=Fn11462(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(b)+36)=f
x= *_i32(a,uint32(b)+56)
if x==0{e=f
goto i
}
base.MemoryFill(m,f,int32(0),x)
e=f
i:if e&1!=0{goto A
}
y=e
B: *(*int32)(unsafe.Add(a,_consts[10]))=c
*_i32(a,uint32(c)+40)=y
z= *(*int32)(unsafe.Add(a,_consts[34]))
if z==8755{goto C
}
aG= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=aG|131072
m.T0[z].(func(*base.Module,int32))(m,c)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=int32(*_u8(a,uint32(c)+26))
if aI&4!=0{goto D
}
*(*int32)(unsafe.Add(a,_consts[36]))=c
d:Fn13624(m,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn13619(m,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn11460(m,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *(*int32)(unsafe.Add(a,_consts[13]))
if aV==0{goto b
}
n= *_i32(a,uint32(l0))
aW=int32(*_u8(a,uint32(n)+24))
if aW!=149{goto E
}
F=n
F:aX=int32(*_u8(a,uint32(l1)+27))
if aX&6==0{G=F
goto h
}
aY= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aY)+8)=0
goto e
q:aj= *_i32(a,uint32(l1)+12)
q=l0+aj
goto r
s:aq= *_i32(a,uint32(b)+60)
t=aq+r
goto t
u:as=Fn12045(m,k)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c=as
u=s|1376256
goto v
w:av= *_i32(a,uint32(l0)+36)
v=av
goto x
y:Fn12042(m,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto z
A:aD= *(*int32)(unsafe.Add(a,_consts[37]))
aE= *_i32(a,uint32(aD+e))
y=aE
goto B
C:aF= *_i32(a,uint32(c))
o=aF|1
goto g
D:aJ=28089384
d= *(*int32)(unsafe.Add(a,_consts[38]))
A= *_i32(a,uint32(d)+8)
*(*int32)(unsafe.Add(a,_consts[38]))=A
a1= *_i64(a,uint32(A))
*(*int64)(unsafe.Add(a,_consts[36]))=a1
aK= *_i32(a,uint32(d)+4)
B=aK-d
if B==16384{goto G
}
D= *(*int32)(unsafe.Add(a,_consts[39]))
if 31<uint32(D){goto j
}
aO= *(*int32)(unsafe.Add(a,_consts[40]))
if B!=aO{goto j
}
aP=28090640
aQ= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(d)+8)=aQ
*(*int32)(unsafe.Add(a,_consts[39]))=D+1
*(*int32)(unsafe.Add(a,_consts[41]))=d
goto d
G:C= *(*int32)(unsafe.Add(a,_consts[42]))
if uint32(C)<=31{goto H
}
Fn11415(m,d)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto d
H:aL=28090648
aM= *(*int32)(unsafe.Add(a,_consts[43]))
*_i32(a,uint32(d)+8)=aM
*(*int32)(unsafe.Add(a,_consts[42]))=C+1
*(*int32)(unsafe.Add(a,_consts[43]))=d
goto d
j:Fn11415(m,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto d
E: *(*int32)(unsafe.Add(a,_consts[44]))=n
E=28089832
*_i32(a,uint32(l0))=E
F=E
goto F
}
func Fn12576(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var W,X,Y,d,Z,b,w,c,f,x,aa,p,ab,ac,y,ad int32
var ae,af,ag,ah,ai,aj,ak,q,al,z,am,an,r,ao,ap,aq int32
var ar,A,as,at,au,av,aw,ax,ay,B,az,h,aA,aB,aC,C int32
var aD,aE,i,aF,D,E,F,aG,s,G,aH,n,aI,aJ,l,H int32
var aK,aL,t,u,aM,I,aN,aO,J,aP,aQ,o,aR,aS,K,L int32
var aT,N,O,aU,aV,aW,P,e,aX,aY int32
var aZ,a0,a1,k,g,Q,R,S,T,a2,a3 int64
var j,U,v,V float64
W=m.G0
X=m.G4
if W-X<65536{goto l
}
Y=m.G0
d=Y-48
m.G0=d
Z= *_i32(a,uint32(l2)+12)
b=l3+Z
w=int32(*_u8(a,uint32(l0)+8))
if w!=6{goto m
}
c= *_i32(a,uint32(l0))
f=l1
n:x=int32(*_u8(a,uint32(f)+8))
if x==4{goto o
}
switch x{case 0:goto p
case 1,2,3,5:goto q
default:case 6:goto r
case 10:goto s
}
Fn12085(m,f,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b)+8)=1
c:m.G0=d+48
return
l:base.Wasm_trap_unreachable()
for{}
g:Fn12085(m,f,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(b)+8)=1
goto c
h:aR=int32(*_u8(a,uint32(l1)+8))
if aR==0{goto t
}
u:K=int32(*_u8(a,uint32(o)+8))
if K==10{goto v
}
N=o
O=K
w:switch O&255-2{case 0:goto x
case 1:goto y
case 2:goto z
case 3:goto A
case 4:goto B
case 5:goto C
case 6:goto D
case 7:goto E
case 8,9,13,15:goto F
case 10:goto G
case 11:goto H
case 12:goto I
case 14:goto J
case 16:goto K
case 17:goto L
default:P=8793884
}
M:e=P
b: *_i32(a,uint32(d))=e
Fn13870(m,2,8615560,d)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(b)+8)=1
goto c
N:Fn12084(m,l3)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
o=28089048
goto h
O:h= *_i32(a,uint32(l0))
aA= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aA+1
aB=int32(*_u8(a,uint32(l1)+8))
if aB!=0{goto P
}
Fn12086(m,l3)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
C=28089048
Q:aD= *_i32(a,uint32(h)+20)
aE= *_i32(a,uint32(aD)+28)
i=m.T0[aE].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,C,0,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if i!=0{goto R
}
*_i32(a,uint32(b)+8)=1
d:aO= *_i32(a,uint32(h))
J=aO-1
*_i32(a,uint32(h))=J
if J!=0{goto c
}
Fn13596(m,h)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto c
m:switch w{case 0:goto N
default:o=l0
goto h
case 8:goto O
}
i:Q=int64(*_u32(a,uint32(c)+16))
R=0
if g<R{goto S
}
S=g+1
T:if uint64(Q)<uint64(S){goto U
}
if g<0{goto V
}
T=g
W:ay=int32(*_u8(a,uint32(c+base.I32_wrap_i64(T)+20)))
B=ay<<2+28094608
X:az= *_i32(a,uint32(B))
*_i32(a,uint32(b)+8)=6
*_i32(a,uint32(b))=az
goto c
e: *_i64(a,uint32(d)+40)=k
g=k
goto i
o:a1= *_i64(a,uint32(f))
k=a1
goto e
Y:a0=Fn13641(m,f,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
k=a0
goto e
s:au= *_i32(a,uint32(f))
f=au+8
goto n
f:if r&64==0{goto Z
}
aa:Fn13870(m,2,9049660,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=int32(*_u8(a,uint32(c)+4))
if aq&64!=0{goto j
}
ar= *_i32(a,uint32(c))
A=ar-1
*_i32(a,uint32(c))=A
if A!=0{goto j
}
Fn11415(m,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+8)=1
goto c
q:an= *_i32(a,uint32(c)+4)
r=an
goto f
p:ai=int32(*_u8(a,uint32(c)+4))
if ai&64==0{goto ab
}
ac:Fn12086(m,l3)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
q= *_i32(a,uint32(c)+4)
if q&64!=0{r=q
goto f
}
al= *_i32(a,uint32(c))
z=al-1
*_i32(a,uint32(c))=z
if z!=0{r=q
goto f
}
Fn11415(m,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(b)+8)=1
goto c
r:aa=0
*_u8(a,uint32(d)+39)=uint8(aa)
p= *_i32(a,uint32(f))
ab=int32(*_i8(a,uint32(p)+20))
if 57<ab{goto g
}
ac= *_i32(a,uint32(p)+16)
y=0
ad=Fn13637(m,p+20,ac,d+40,y,1,y,d+39)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=4{goto g
}
af=int32(*_u8(a,uint32(d)+39))
if af==1{goto ad
}
ae:aZ= *_i64(a,uint32(d)+40)
g=aZ
goto i
a:return
ad:ag= *_i32(a,uint32(f))
*_i32(a,uint32(d)+32)=ag
Fn13870(m,2,9595835,d+32)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto ae
ab:aj= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aj+1
goto ac
Z:ao= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ao+1
goto aa
j:at=int32(*_u8(a,uint32(f)+8))
if at!=5{goto Y
}
j= *_f64(a,uint32(f))
if 18437736874454810623<uint64(base.I64_reinterpret_f64(j)<<1){k=0
goto e
}
if base.F64_lt(j,float64(-9.223372036854776e+18))|base.F64_ge(j,float64(9.223372036854776e+18))==0{k=base.I64_trunc_sat_f64_s(j)
goto e
}
U=float64(1.8446744073709552e+19)
v=base.F64_copysign(base.F64_sub(j,base.F64_mul(base.F64_trunc(base.F64_mul(j,float64(5.421010862427522e-20))),U)),j)
if base.F64_lt(v,float64(0))!=0{goto af
}
V=v
ag:k=base.I64_trunc_sat_f64_u(V)
goto e
af:V=base.F64_add(v,U)
goto ag
S:S=R-g
goto T
U: *_i64(a,uint32(d)+16)=g
Fn13870(m,2,9011606,d+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
B=28094516
goto X
V:T=g+Q
goto W
P:C=l1
goto Q
R:if i!=b{goto ah
}
aJ=int32(*_u8(a,uint32(i)+8))
if aJ!=10{goto d
}
l= *_i32(a,uint32(b))
H= *_i32(a,uint32(l))
if H==1{goto ai
}
*_i32(a,uint32(l))=H-1
t= *_i32(a,uint32(b))
u= *_i32(a,uint32(t)+8)
aM= *_i32(a,uint32(t)+12)
I= *_i32(a,uint32(t)+16)
*_i32(a,uint32(b)+8)=I
*_i32(a,uint32(b)+4)=aM
*_i32(a,uint32(b))=u
if I&65280==0{goto d
}
aN= *_i32(a,uint32(u))
*_i32(a,uint32(u))=aN+1
goto d
ah:D= *_i32(a,uint32(i)+8)
if D&65280==0{n=i
goto k
}
if D&255==10{goto aj
}
s=i
ak:G= *_i32(a,uint32(s))
aH= *_i32(a,uint32(G))
*_i32(a,uint32(G))=aH+1
n=s
k:a2= *_i64(a,uint32(n))
aI= *_i32(a,uint32(n)+8)
*_i32(a,uint32(b)+8)=aI
*_i64(a,uint32(b))=a2
goto d
aj:E= *_i32(a,uint32(i))
F=E+8
aG=int32(*_u8(a,uint32(E)+17))
if aG==0{n=F
goto k
}
s=F
goto ak
ai:a3= *_i64(a,uint32(l)+8)
aK= *_i32(a,uint32(l)+16)
*_i32(a,uint32(b)+8)=aK
*_i64(a,uint32(b))=a3
Fn11458(m,l)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto d
t:Fn12086(m,l3)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto u
K:P=8787396
goto M
y:e=8879606
goto b
x:e=8905609
goto b
F:base.Wasm_trap_unreachable()
for{}
L:e=8524527
goto b
J:e=9023364
goto b
I:e=9017202
goto b
C:e=8423666
goto b
H:e=8952703
goto b
G:e=8952984
goto b
E:e=8987399
goto b
B:e=8850815
goto b
A:e=8524692
goto b
z:e=8482294
goto b
D:aU= *_i32(a,uint32(N))
aV= *_i32(a,uint32(aU)+16)
aW= *_i32(a,uint32(aV)+4)
e=aW+20
goto b
v:L= *_i32(a,uint32(o))
aT=int32(*_u8(a,uint32(L)+16))
N=L+8
O=aT
goto w
}
func Fn12700(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var az,aA,aB,c,aC,b,A,V,W,B,l,n,aD,aE,aF,aG int32
var aH,f,X,aI,aJ,i,Y,h,C,r,aK,D,E,o,Z,F int32
var aa,ab,ac,G,aL,ad,ae,af,aM,j,aN,aO,aP,aQ,H,k int32
var aR,aS,aT,g,aU,aV,aW,aX,ag,I,aY,aZ,d,a0,a1,a2 int32
var a3,ah,J,a4,K,a5,a6,s,L,a7,a8,a9,t,ba,bb,bc int32
var p,bd,ai,be,bf,bg,aj,bh,bi,bj,ak,bk,e,N,bl,al int32
var O,am,u,v,an,bm,bn,ao,P,ap,Q,w,aq,bo,bp,ar int32
var bq,as,br,at,au,x,bs,av,R,q int32
var bt,aw,S,ax,T,y,bu,bv,bw,ay,bx,by,U,bz,z,bA int64
var bB int64
_,_=bv,bx
az=m.G0
aA=m.G4
if az-aA<65536{goto v
}
aB=m.G0
c=aB-48
m.G0=c
aC= *_i32(a,uint32(l3)+12)
b=l4+aC
A=int32(*_u8(a,uint32(l0)+8))
if A!=7{goto w
}
l=l0
x:n= *_i32(a,uint32(l))
aD= *_i32(a,uint32(n))
if uint32(aD)<2{goto k
}
aE=Fn13279(m,n)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l)+8)=775
*_i32(a,uint32(l))=aE
aG=int32(*_u8(a,uint32(n)+4))
if aG&64!=0{goto k
}
aH= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aH-1
k:f= *_i32(a,uint32(l))
if l1==0{goto y
}
i=l1
z:Y=int32(*_u8(a,uint32(i)+8))
if Y!=4{goto A
}
bt= *_i64(a,uint32(i))
*_i64(a,uint32(c)+40)=bt
l:z= *_i64(a,uint32(c)+40)
bo=int32(*_u8(a,uint32(f)+8))
if bo&4!=0{goto B
}
as= *_i32(a,uint32(f)+16)
br= *_i32(a,uint32(f)+12)
at= *_i32(a,uint32(as+(br|base.I32_wrap_i64(z))<<2))
if at!= -1{goto C
}
m:R=0
D:if R!=0{q=R
goto e
}
f:q=28089048
e: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=q
b:m.G0=c+48
return
v:base.Wasm_trap_unreachable()
for{}
c:ay= *_i64(a,uint32(e)+8)
if ay==0{goto E
}
U=ay
F:N= *_i32(a,uint32(f)+16)
bl= *_i32(a,uint32(f)+12)
al= *_i32(a,uint32(N+(bl|base.I32_wrap_i64(U))<<2))
if al== -1{goto G
}
O=al+N
am= *_i32(a,uint32(O)+24)
if am==e{Q=O
goto n
}
u=O
v=am
H:bz= *_i64(a,uint32(u)+16)
if bz!=U{goto g
}
if v==0{goto g
}
an= *_i32(a,uint32(v)+16)
bm= *_i32(a,uint32(e)+16)
if an!=bm{goto g
}
bn=Fn37983(m,v+20,e+20,an)
a=m.M
if bn==0{Q=u
goto n
}
g:ao= *_i32(a,uint32(u)+12)
if ao== -1{goto I
}
P=ao+N
ap= *_i32(a,uint32(P)+24)
if ap!=e{u=P
v=ap
goto H
}
Q=P
n:w=Q
o:if w!=0{goto J
}
aq=28089048
K:q=aq
goto e
L:ak=0
Fn13876(m,ak,8955043,ak)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto b
h:if l1==0{goto p
}
bi=int32(*_u8(a,uint32(l1)+8))
if bi!=0{goto p
}
Fn12086(m,l4)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
p: *_i32(a,uint32(b)+8)=1
goto b
q:if k!=8{goto M
}
g= *_i32(a,uint32(H))
aU= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aU+1
if l1==0{goto r
}
aV=int32(*_u8(a,uint32(l1)+8))
if aV!=0{goto r
}
Fn12086(m,l4)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
I=28089048
s:aY= *_i32(a,uint32(g)+20)
aZ= *_i32(a,uint32(aY)+28)
d=m.T0[aZ].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,I,5,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if d==28089048{goto N
}
if d==0{goto t
}
ah=int32(*_u8(a,uint32(d)+8))
switch ah{case 0:goto t
default:case 10:goto O
}
if d==b{s=d
L=ah
goto u
}
J= *_i32(a,uint32(d))
a4= *_i32(a,uint32(d)+4)
K= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=K
*_i32(a,uint32(b)+4)=a4
*_i32(a,uint32(b))=J
if K&65280==0{s=b
L=K
goto u
}
a5= *_i32(a,uint32(J))
*_i32(a,uint32(J))=a5+1
a6=int32(*_u8(a,uint32(b)+8))
s=b
L=a6
u:if L&255==8{p=s
goto i
}
a7= *_i32(a,uint32(g)+16)
a8= *_i32(a,uint32(a7)+4)
*_i32(a,uint32(c)+16)=a8
Fn13870(m,8,8523155,c+16)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
p=s
i:if p==b{goto j
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=p
j:bd= *_i32(a,uint32(g))
ai=bd-1
*_i32(a,uint32(g))=ai
if ai!=0{goto b
}
Fn13596(m,g)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
P:if uint32(B)<3{goto h
}
H=W
k=B
goto q
w:if A!=10{H=l0
k=A
goto q
}
V= *_i32(a,uint32(l0))
W=V+8
B=int32(*_u8(a,uint32(V)+16))
if B!=7{goto P
}
l=W
goto x
a:return
y:X=Fn13301(m,f,28089048)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if X!=0{q=X
goto e
}
Fn12079(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto b
Q:aO=Fn12082(m,f,i,c+32,l4)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
switch aO-4{case 0:goto R
default:goto f
case 2:goto S
}
T:goto Q
U:aN= *_i32(a,uint32(i))
i=aN+8
goto z
V:h= *_i32(a,uint32(i))
C=int32(*_i8(a,uint32(h)+20))
if 57<C{e=h
goto c
}
r= *_i32(a,uint32(h)+16)
if C<=47{goto W
}
X:D=h+20
E=c+40
o=0
Z=int32(*_u8(a,uint32(D)))
F=base.B2i32(Z==45)
aa=D+F
aw=int64(*_i8(a,uint32(aa)))
if base.B2i32(1<uint32(r))&base.B2i32(aw==48)!=0{j=o
goto d
}
if 19<r-F{j=o
goto d
}
S=aw-48
*_i64(a,uint32(E))=S
if Z==45{goto Y
}
ab=1
Z:if r!=ab{goto aa
}
y=S
ab:aM=int32(*_u8(a,uint32(D)))
if aM==45{goto ac
}
if y<0{j=o
goto d
}
ad:j=1
d:if j!=0{goto l
}
e=h
goto c
A:switch Y-6{case 0:goto V
default:goto T
case 4:goto U
}
W:if C!=45{e=h
goto c
}
aK=int32(*_u8(a,uint32(h)+21))
if uint32((aK-58)&255)<246{e=h
goto c
}
goto X
Y:ab=2
goto Z
aa:ac=F^ -1+r
ax=S
G=aa+1
ae:aL=int32(*_u8(a,uint32(G)))
ad=aL-48
if 9<uint32(ad&255){j=o
goto d
}
T=ax*10+base.I64_extend_i32_u(ad)&255
*_i64(a,uint32(E))=T
ae=1
af=ac-ae
if af!=0{ac=af
ax=T
G=G+ae
goto ae
}
y=T
goto ab
ac:if y-1<0{j=o
goto d
}
*_i64(a,uint32(E))=0-y
goto ad
R:bu= *_i64(a,uint32(c)+32)
*_i64(a,uint32(c)+40)=bu
goto l
S:aQ= *_i32(a,uint32(c)+32)
e=aQ
goto c
af:if 2<uint32(k){goto L
}
if k!=0{goto ag
}
Fn12084(m,l4)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg=int32(*_u8(a,uint32(H)+8))
aj=bg
ah:if aj&255!=2{goto h
}
Fn13870(m,8192,9041323,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto h
M:if k!=6{goto af
}
if l1==0{goto ai
}
bv=Fn13168(m,l1,5,l4)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn12066(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aj: *_i32(a,uint32(b)+8)=0
goto b
ai:Fn12288(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto aj
r:if l2!=1{I=l1
goto s
}
aX= *_i32(a,uint32(l1)+12)
if aX==1{goto ak
}
ag=0
al:I=l1+ag
goto s
ak:ag=16
goto al
N:a1= *_i32(a,uint32(g)+16)
*_i32(a,uint32(b)+8)=1
a2= *_i32(a,uint32(a1)+4)
*_i32(a,uint32(c))=a2
Fn13870(m,8,8523155,c)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto j
t: *_i32(a,uint32(b)+8)=0
goto j
O:t= *_i32(a,uint32(d))
ba= *_i32(a,uint32(t))
if ba!=1{p=d
goto i
}
bw= *_i64(a,uint32(t)+8)
bb= *_i32(a,uint32(t)+16)
*_i32(a,uint32(d)+8)=bb
*_i64(a,uint32(d))=bw
Fn11458(m,t)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
p=d
goto i
ag:aj=k
goto ah
E:bx=Fn13772(m,e)
a=m.M
by= *_i64(a,uint32(e)+8)
U=by
goto F
G:w=0
goto o
I:w=0
goto o
J:aq=w
goto K
B:bA=int64(*_u32(a,uint32(f)+20))
if uint64(bA)<=uint64(z){goto f
}
bp= *_i32(a,uint32(f)+16)
ar=bp+base.I32_wrap_i64(z)<<4
bq=int32(*_u8(a,uint32(ar)+8))
if bq!=0{q=ar
goto e
}
goto f
C:au=at
am:x=au+as
bB= *_i64(a,uint32(x)+16)
if bB!=z{goto an
}
bs= *_i32(a,uint32(x)+24)
if bs==0{R=x
goto D
}
an:av= *_i32(a,uint32(x)+12)
if av!= -1{au=av
goto am
}
goto m
goto m
}
func Fn12786(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aO,l,aP,y,p,aQ,b,h,U,d,z,q,aR,A,B,n int32
var V,C,W,X,Y,D,aS,Z,aa,ab,aT,i,ac,aU,aV,ad int32
var aW,ae,aX,af,ag,r,aY,ah,E,F,G,aZ,ai,H,aj,s int32
var t,ak,a0,a1,al,I,am,J,K,an,a2,a3,ao,a4,ap,a5 int32
var aq,ar,u,a6,as,L,N,a7,a8,a9,ba,g,at,bb,O,au int32
var bc,bd,j,av,be,aw,bf,bg,ax,ay,bh,bi,bj,az,aA,bk int32
var e,aB,bl,aC,aD,P,bm,bn,bo,bp,bq,br,bs,bt,bu,f int32
var bv,bw,bx,by,bz,bA,k,bB,bC,aE,bD,aF,bE,bF,aG,aH int32
var bG,bH,bI,aI,aJ,bJ,v,bK,bL,c int32
var aK,Q,aL,R,w,x,bM,bN,aM,bO,bP,S,bQ,o,bR,bS int64
var bT,bU int64
var T,bV,aN float64
_,_,_,_,_=bf,bi,bE,bH,bO
aO=m.G0
l=aO-16
m.G0=l
*_i32(a,uint32(l0))=l1
aP= *_i32(a,uint32(l1)+8)
y=l0+aP
p= *_i32(a,uint32(l1)+4)
aQ=int32(*_u8(a,uint32(p)+8))
if aQ==7{goto t
}
bw=int32(*_u8(a,uint32(l1)+16))
if bw&1==0{goto u
}
bz=Fn12784(m,p,y,l0)
a=m.M
bA=m.ExcPending
if bA!=0{goto c
}
k=bz
h:bB= *(*int32)(unsafe.Add(a,_consts[13]))
if bB==0{goto v
}
w:bC= *_i32(a,uint32(l0))
c=bC
a:m.G0=l+16
return c
e:bK=Fn12112(m,l0,v)
a=m.M
bL=m.ExcPending
if bL!=0{goto c
}
c=bK
goto a
v:aE=int32(*_u8(a,uint32(l1)+27))
if aE!=18{goto x
}
if k!=0{goto y
}
bE=27830836
bF= *(*int32)(unsafe.Add(a,_consts[45]))
aG=bF-1
*(*int32)(unsafe.Add(a,_consts[45]))=aG
aH= *_i32(a,uint32(l1)+36)
if aG==0{goto z
}
A:bG=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if bG==1{v=aH
goto e
}
c=aH
goto a
t:b= *_i32(a,uint32(p))
h=y
B:U=int32(*_u8(a,uint32(h)+8))
if U!=6{goto C
}
d= *_i32(a,uint32(h))
z=int32(*_i8(a,uint32(d)+20))
if 57<z{goto f
}
q= *_i32(a,uint32(d)+16)
if z<=47{goto D
}
E:A=d+20
B=l+8
n=0
V=int32(*_u8(a,uint32(A)))
C=base.B2i32(V==45)
W=A+C
aK=int64(*_i8(a,uint32(W)))
if base.B2i32(1<uint32(q))&base.B2i32(aK==48)!=0{i=n
goto d
}
if 19<q-C{i=n
goto d
}
Q=aK-48
*_i64(a,uint32(B))=Q
if V==45{goto F
}
X=1
G:if q!=X{goto H
}
w=Q
I:aT=int32(*_u8(a,uint32(A)))
if aT==45{goto J
}
if w<0{i=n
goto d
}
K:i=1
d:if i==0{goto f
}
x= *_i64(a,uint32(l)+8)
ac=0
aU=int32(*_u8(a,uint32(b)+8))
if aU&4!=0{goto L
}
ae= *_i32(a,uint32(b)+16)
aX= *_i32(a,uint32(b)+12)
af= *_i32(a,uint32(ae+(aX|base.I32_wrap_i64(x))<<2))
if af== -1{E=ac
goto i
}
ag=af
M:r=ag+ae
bN= *_i64(a,uint32(r)+16)
if bN!=x{goto n
}
aY= *_i32(a,uint32(r)+24)
if aY!=0{goto n
}
F=r
o:g=F
j:at=1
bb=int32(*_u8(a,uint32(l1)+16))
if bb&at==0{goto N
}
if g==0{k=at
goto h
}
e=g
O:aB=int32(*_u8(a,uint32(e)+8))
if aB!=10{goto P
}
bv= *_i32(a,uint32(e))
e=bv+8
goto O
Q:a8=Fn12782(m,b,h,l0)
a=m.M
a9=m.ExcPending
if a9!=0{goto c
}
ba= *(*int32)(unsafe.Add(a,_consts[13]))
if ba!=0{goto w
}
g=a8
goto j
R:a7= *_i32(a,uint32(h))
h=a7+8
goto B
S:o= *_i64(a,uint32(h))
*_i64(a,uint32(l)+8)=o
an=0
a2=int32(*_u8(a,uint32(b)+8))
if a2&4!=0{goto T
}
ap= *_i32(a,uint32(b)+16)
a5= *_i32(a,uint32(b)+12)
aq= *_i32(a,uint32(ap+(a5|base.I32_wrap_i64(o))<<2))
if aq== -1{L=an
goto k
}
ar=aq
U:u=ar+ap
bS= *_i64(a,uint32(u)+16)
if bS!=o{goto p
}
a6= *_i32(a,uint32(u)+24)
if a6!=0{goto p
}
N=u
q:g=N
goto j
C:switch U-4{case 0:goto S
default:goto Q
case 6:goto R
}
f:aM= *_i64(a,uint32(d)+8)
if aM==0{goto V
}
S=aM
W:G= *_i32(a,uint32(b)+16)
aZ= *_i32(a,uint32(b)+12)
ai= *_i32(a,uint32(G+(aZ|base.I32_wrap_i64(S))<<2))
if ai== -1{goto X
}
H=ai+G
aj= *_i32(a,uint32(H)+24)
if aj==d{J=H
goto r
}
s=H
t=aj
Y:bQ= *_i64(a,uint32(s)+16)
if bQ!=S{goto l
}
if t==0{goto l
}
ak= *_i32(a,uint32(t)+16)
a0= *_i32(a,uint32(d)+16)
if ak!=a0{goto l
}
a1=Fn37983(m,t+20,d+20,ak)
a=m.M
if a1==0{J=s
goto r
}
l:al= *_i32(a,uint32(s)+12)
if al== -1{goto Z
}
I=al+G
am= *_i32(a,uint32(I)+24)
if am!=d{s=I
t=am
goto Y
}
J=I
r:K=J
s:g=K
goto j
D:if z!=45{goto f
}
aR=int32(*_u8(a,uint32(d)+21))
if uint32((aR-58)&255)<246{goto f
}
goto E
F:X=2
goto G
H:Y=C^ -1+q
aL=Q
D=W+1
aa:aS=int32(*_u8(a,uint32(D)))
Z=aS-48
if 9<uint32(Z&255){i=n
goto d
}
R=aL*10+base.I64_extend_i32_u(Z)&255
*_i64(a,uint32(B))=R
aa=1
ab=Y-aa
if ab!=0{Y=ab
aL=R
D=D+aa
goto aa
}
w=R
goto I
J:if w-1<0{i=n
goto d
}
*_i64(a,uint32(B))=0-w
goto K
i:F=E
goto o
L:bM=int64(*_u32(a,uint32(b)+20))
if uint64(x)<uint64(bM){goto ab
}
ac:F=0
goto o
ab:aV= *_i32(a,uint32(b)+16)
ad=aV+base.I32_wrap_i64(x)<<4
aW=int32(*_u8(a,uint32(ad)+8))
if aW!=0{E=ad
goto i
}
goto ac
ad:E=ac
goto i
n:ah= *_i32(a,uint32(r)+12)
if ah!= -1{ag=ah
goto M
}
goto ad
V:bO=Fn13772(m,d)
a=m.M
bP= *_i64(a,uint32(d)+8)
S=bP
goto W
X:K=0
goto s
Z:K=0
goto s
k:N=L
goto q
T:bR=int64(*_u32(a,uint32(b)+20))
if uint64(o)<uint64(bR){goto ae
}
af:N=0
goto q
ae:a3= *_i32(a,uint32(b)+16)
ao=a3+base.I32_wrap_i64(o)<<4
a4=int32(*_u8(a,uint32(ao)+8))
if a4!=0{L=ao
goto k
}
goto af
ag:L=an
goto k
p:as= *_i32(a,uint32(u)+12)
if as!= -1{ar=as
goto U
}
goto ag
c:return 0
N:O=0
if g==O{j=O
goto m
}
au=int32(*_u8(a,uint32(g)+8))
if uint32(au)<2{j=O
goto m
}
if au!=10{j=1
goto m
}
bc= *_i32(a,uint32(g))
bd=int32(*_u8(a,uint32(bc)+16))
j=base.B2i32(bd!=1)
m:av=int32(*_u8(a,uint32(l1)+27))
if av!=18{goto ah
}
if j!=0{goto ai
}
bf=27830836
bg= *(*int32)(unsafe.Add(a,_consts[45]))
ax=bg-1
*(*int32)(unsafe.Add(a,_consts[45]))=ax
ay= *_i32(a,uint32(l1)+36)
if ax==0{goto aj
}
ak:bh=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if bh==1{v=ay
goto e
}
c=ay
goto a
al:if j==0{goto am
}
bi=27830836
bj= *(*int32)(unsafe.Add(a,_consts[45]))
az=bj-1
*(*int32)(unsafe.Add(a,_consts[45]))=az
aA= *_i32(a,uint32(l1)+36)
if az==0{goto an
}
ao:bk=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if bk==1{v=aA
goto e
}
c=aA
goto a
ah:if av==34{goto al
}
be= *_i32(a,uint32(l1)+12)
if j!=0{goto ap
}
aw=2
aq: *_i32(a,uint32(l0+be)+8)=aw
c=l1+28
goto a
ap:aw=3
goto aq
ai:c=l1+56
goto a
aj: *(*int32)(unsafe.Add(a,_consts[45]))=65536
m.Gophper.Yield(m)
a=m.M
goto ak
am:c=l1+56
goto a
an: *(*int32)(unsafe.Add(a,_consts[45]))=65536
m.Gophper.Yield(m)
a=m.M
goto ao
P:switch aB-3{case 0:goto g
case 1:goto ar
case 2:goto as
case 3:goto at
case 4:goto au
case 5:goto av
case 6:goto aw
default:}
ax:f=0
b:k=f^1
goto h
aw:bu= *_i32(a,uint32(e))
bU= *_i64(a,uint32(bu)+8)
f=base.B2i32(bU!=0)
goto b
av:bp= *_i32(a,uint32(e))
bq= *_i32(a,uint32(bp)+20)
br= *_i32(a,uint32(bq)+72)
if br==3658{goto ay
}
bs=Fn13669(m,e)
a=m.M
bt=m.ExcPending
if bt!=0{goto c
}
f=bs
goto b
au:bn= *_i32(a,uint32(e))
bo= *_i32(a,uint32(bn)+24)
f=base.B2i32(bo!=0)
goto b
g:f=1
goto b
at:aC= *_i32(a,uint32(e))
aD= *_i32(a,uint32(aC)+16)
if 1<uint32(aD){goto g
}
P=0
if aD==P{f=P
goto b
}
bm=int32(*_u8(a,uint32(aC)+20))
if bm==48{f=P
goto b
}
goto g
as:T= *_f64(a,uint32(e))
if base.F64_ne(T,T)!=0{goto az
}
aN=T
aA:if base.F64_ne(aN,float64(0))!=0{goto g
}
goto ax
ar:bT= *_i64(a,uint32(e))
f=base.B2i32(bT!=0)
goto b
az:Fn13644(m,18)
a=m.M
bl=m.ExcPending
if bl!=0{goto c
}
bV= *_f64(a,uint32(e))
aN=bV
goto aA
ay:f=1
goto b
u:bx=Fn12783(m,p,y,l0)
a=m.M
by=m.ExcPending
if by!=0{goto c
}
k=bx
goto h
aB:if k==0{goto aC
}
bH=27830836
bI= *(*int32)(unsafe.Add(a,_consts[45]))
aI=bI-1
*(*int32)(unsafe.Add(a,_consts[45]))=aI
aJ= *_i32(a,uint32(l1)+36)
if aI==0{goto aD
}
aE:bJ=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if bJ!=1{c=aJ
goto a
}
v=aJ
goto e
x:if aE==34{goto aB
}
bD= *_i32(a,uint32(l1)+12)
if k!=0{goto aF
}
aF=2
aG: *_i32(a,uint32(l0+bD)+8)=aF
c=l1+28
goto a
aF:aF=3
goto aG
y:c=l1+56
goto a
z: *(*int32)(unsafe.Add(a,_consts[45]))=65536
m.Gophper.Yield(m)
a=m.M
goto A
aC:c=l1+56
goto a
aD: *(*int32)(unsafe.Add(a,_consts[45]))=65536
m.Gophper.Yield(m)
a=m.M
goto aE
}
func Fn13660(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,D,E,F,G,q,H,b,I,J,c,r,s,K,d,g int32
var t,u,L,N,v,O,P,Q,R,w,S,T,U,V,W,X int32
var Y,Z,aa,ab,ac,x,ad,ae,af,y,h,i,e,f,ag int32
var j,k,z,ah,ai,l,n,A,aj,ak,al,am,o,p,B,an int64
var ao int64
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA float64
C=m.G0
D=m.G4
if C-D<65536{goto i
}
E=m.G0
m.G0=E-32
F=int32(*_u8(a,uint32(l2)+8))
G=int32(*_u8(a,uint32(l1)+8))
q=F|G<<4&240
if q!=68{goto j
}
j= *_i64(a,uint32(l1))
k= *_i64(a,uint32(l2))
z=j-k
if base.B2i32(j<k)!=base.B2i32(z<0){goto k
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=z
f=0
c:ag=m.G0
m.G0=ag+32
return f
i:base.Wasm_trap_unreachable()
for{}
l:H=m.G0
b=H-32
m.G0=b
I=int32(*_u8(a,uint32(l1)+8))
if I==10{goto m
}
c=l1
n:r=int32(*_u8(a,uint32(l2)+8))
if r==10{goto o
}
d=l2
g=r
p:t=int32(*_u8(a,uint32(c)+8))
u=(t<<4|g)&255
if u!=68{goto q
}
l= *_i64(a,uint32(c))
n= *_i64(a,uint32(d))
A=l-n
if base.B2i32(l<n)!=base.B2i32(A<0){goto r
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=A
e=0
a:m.G0=b+32
f=e
goto c
s:as= *_f64(a,uint32(l1))
ai= *_i64(a,uint32(l2))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_sub(as,base.F64_convert_i64_s(ai))
f=0
goto c
t:ar= *_f64(a,uint32(l2))
ah= *_i64(a,uint32(l1))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_sub(base.F64_convert_i64_s(ah),ar)
f=0
goto c
u:ap= *_f64(a,uint32(l2))
aq= *_f64(a,uint32(l1))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_sub(aq,ap)
f=0
goto c
j:switch q-69{case 0:goto t
default:goto l
case 15:goto s
case 16:goto u
}
k: *_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_sub(base.F64_convert_i64_s(j),base.F64_convert_i64_s(k))
f=0
goto c
m:J= *_i32(a,uint32(l1))
c=J+8
goto n
o:s= *_i32(a,uint32(l2))
K=int32(*_u8(a,uint32(s)+16))
d=s+8
g=K
goto p
v:if t!=8{goto g
}
L= *_i32(a,uint32(c))
N= *_i32(a,uint32(L)+20)
v= *_i32(a,uint32(N)+92)
if v==0{goto g
}
O=m.T0[v].(func(*base.Module,int32,int32,int32,int32)int32)(m,2,l0,c,d)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if O!=0{goto d
}
e=0
goto a
w:aw= *_f64(a,uint32(c))
ak= *_i64(a,uint32(d))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_sub(aw,base.F64_convert_i64_s(ak))
e=0
goto a
x:av= *_f64(a,uint32(d))
aj= *_i64(a,uint32(c))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_sub(base.F64_convert_i64_s(aj),av)
e=0
goto a
y:at= *_f64(a,uint32(d))
au= *_f64(a,uint32(c))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_sub(au,at)
e=0
goto a
q:switch u-69{case 0:goto x
default:goto v
case 15:goto w
case 16:goto y
}
r: *_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_sub(base.F64_convert_i64_s(l),base.F64_convert_i64_s(n))
e=0
goto a
d:U=int32(*_u8(a,uint32(c)+8))
if U&254==4{goto z
}
W=Fn13658(m,c,b+16)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if W== -1{goto A
}
B:Y=int32(*_u8(a,uint32(d)+8))
if Y&254==4{goto C
}
aa=Fn13658(m,d,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if aa!= -1{goto h
}
A:Fn13659(m,9510599,c,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
x= -1
if l0!=c{h=0
i=x
goto e
}
e=x
goto a
g:if g&255!=8{goto d
}
Q= *_i32(a,uint32(d))
R= *_i32(a,uint32(Q)+20)
w= *_i32(a,uint32(R)+92)
if w==0{goto d
}
S=m.T0[w].(func(*base.Module,int32,int32,int32,int32)int32)(m,2,l0,c,d)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if S!=0{goto d
}
e=0
goto a
b:return 0
e: *_i32(a,uint32(l0)+8)=h
e=i
goto a
h:if l0==c{goto D
}
E:ae=int32(*_u8(a,uint32(b)+8))
af=int32(*_u8(a,uint32(b)+24))
y=ae|af<<4&240
if y!=68{goto F
}
o= *_i64(a,uint32(b)+16)
p= *_i64(a,uint32(b))
B=o-p
if base.B2i32(o<p)==base.B2i32(B<0){goto G
}
*_f64(a,uint32(l0))=base.F64_sub(base.F64_convert_i64_s(o),base.F64_convert_i64_s(p))
f:h=5
i=0
goto e
z:al= *_i64(a,uint32(c))
V= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+24)=V
*_i64(a,uint32(b)+16)=al
goto B
C:am= *_i64(a,uint32(d))
Z= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=Z
*_i64(a,uint32(b))=am
goto h
D:Fn13803(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
goto E
G: *_i64(a,uint32(l0))=B
h=4
i=0
goto e
H:base.Wasm_trap_unreachable()
for{}
I:aA= *_f64(a,uint32(b)+16)
ao= *_i64(a,uint32(b))
*_f64(a,uint32(l0))=base.F64_sub(aA,base.F64_convert_i64_s(ao))
goto f
J:an= *_i64(a,uint32(b)+16)
az= *_f64(a,uint32(b))
*_f64(a,uint32(l0))=base.F64_sub(base.F64_convert_i64_s(an),az)
goto f
K:ax= *_f64(a,uint32(b)+16)
ay= *_f64(a,uint32(b))
*_f64(a,uint32(l0))=base.F64_sub(ax,ay)
goto f
F:switch y-70{case 0,1,2,3,4,5,6,7,8,9,10,11,12,13:goto H
case 14:goto I
case 15:goto K
default:goto J
}
}
func Fn14095(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var g,a,e,b,h,f,d int32
g=m.G0
a=g-256
m.G0=a
e= -1
b=m.Gophper.Host_name(m,a,int32(255))
c=m.M
if b<0{*(*int32)(unsafe.Add(c,_consts[17]))=0-b
d=e
}else{h=0
*(*uint8)(unsafe.Add(c,uint32(b+a)))=uint8(h)
if uint32(l1)<=uint32(b){*(*int32)(unsafe.Add(c,_consts[17]))=37
d=e
}else{f=b+1
if f!=0{base.MemoryCopy(m,l0,a,f)
}else{}
d=0
}
}
m.G0=a+256
return d
}
func Fn14409(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var R,ax,ay,az,q,S,aA,i,r,s,T,aB,t,U,u,V int32
var v,aC,aD,e,aE,aF,W,aG,aH,w,aI,j,aJ,aK,X,aL int32
var aM,aN,Y,b,x,k,aO,aP,aQ,y,aR,z,Z,l,aS,aT int32
var aU,n,aa,ab,ac,aV,o,A,B,ad,aW,C,ae,D,af,E int32
var aX,aY,f,aZ,a0,ag,a1,a2,F,a3,G,ah,a4,a5,ai,H int32
var aj,ak,a6,p,I,J,al,a7,K,am,L,an,N,a8,a9,g int32
var ba,bb,ao,bc,bd,O,be,P,ap,bf,bg,h,bh,aq,bi,bj int32
var ar,bk,bl,as,at,bm,bn,c,bo,Q,bp,bq int32
var br,au,av,aw,d,bs,bt,bu,bv int64
R= *_i32(a,uint32(l0)+156)
if l2!=0{goto h
}
if R!=0{goto i
}
j:aM=Fn14413(m,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{return 0
}
i:Y=0
b= *_i32(a,uint32(l0)+144)
if b==Y{c=Y
goto b
}
x= *_i32(a,uint32(b))
if x==13{h=b
goto c
}
if l2!=0{goto k
}
if x!=15{goto l
}
k=0
*_i32(a,uint32(l0)+156)=k
*_i32(a,uint32(l0)+128)=k
*_i32(a,uint32(l0)+144)=b+40
aO= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=aO+1
aP=Fn14413(m,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{c=k
goto b
}
y= *_i32(a,uint32(l0)+144)
if y==0{c=k
goto b
}
aR= *_i32(a,uint32(y))
z=y
Z=aR
m:switch Z-13{case 0:h=z
goto c
default:case 3:goto n
}
ak= *_i32(a,uint32(l0)+200)
a6= *_i32(a,uint32(l0)+196)
if ak==a6{goto o
}
P=ak
p: *_i32(a,uint32(P))=22
*_i32(a,uint32(l0)+200)=P+4
ap=0
bf=Fn14405(m,l0,l1,ap,ap)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
return bf
h:if R!=0{goto d
}
ax=Fn14413(m,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto d
}
q=0
q:S= *_i32(a,uint32(l0)+216)
aA= *_i32(a,uint32(l0)+212)
if S==aA{goto r
}
j=S
s: *_i32(a,uint32(l0)+216)=j+12
aJ= *_i32(a,uint32(q)+24)
*_i32(a,uint32(j)+8)=aJ
br= *_i64(a,uint32(q)+16)
*_i64(a,uint32(j))=br
*_i32(a,uint32(l0)+156)=0
aK= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=aK+1
X= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=X+40
aL= *_i32(a,uint32(X))
*_i32(a,uint32(l0)+128)=base.B2i32(aL==2)
goto j
d:az= *_i32(a,uint32(l0)+144)
q=az
goto q
a:return 0
t: *_i32(a,uint32(l0))=1
return 0
r:i=l0+208
r=l0+216
s=l0+212
T=0
aB= *_i32(a,uint32(s))
t= *_i32(a,uint32(i))
U=aB-t
if 1073741822<U{w=T
goto e
}
u=1
V=U<<(uint(u)%32)
if uint32(V)<=uint32(u){goto u
}
v=V
v:if t!=0{goto w
}
aD=Fn38022(m,v)
a=m.M
e=aD
x:if e==0{w=T
goto e
}
aE= *_i32(a,uint32(r))
aF= *_i32(a,uint32(i))
*_i32(a,uint32(r))=e+(aE-aF)
W=1
aG= *_i32(a,uint32(s))
aH= *_i32(a,uint32(i))
*_i32(a,uint32(s))=e+(aG-aH)<<(uint(W)%32)
*_i32(a,uint32(i))=e
w=W
e:if w==0{goto t
}
aI= *_i32(a,uint32(r))
j=aI
goto s
u:v=u
goto v
w:aC=Fn38025(m,t,v)
a=m.M
e=aC
goto x
l:bo= *_i32(a,uint32(l0)+216)
Q=bo-12
*_i32(a,uint32(l0)+216)=Q
bp= *_i32(a,uint32(Q)+8)
bu= *_i64(a,uint32(Q))
bq= *_i32(a,uint32(b)+24)
bv= *_i64(a,uint32(b)+16)
*_i32(a,uint32(l0)+28)=8851962
*_i32(a,uint32(l0)+4)=9560779
*_i64(a,uint32(l0)+32)=bu
*_i32(a,uint32(l0)+40)=bp
*_i64(a,uint32(l0)+16)=bv
*_i32(a,uint32(l0)+24)=bq
*_i32(a,uint32(l0))=4
return 0
b:return c
c:bh= *_i32(a,uint32(l0)+200)
aq=bh-4
*_i32(a,uint32(l0)+200)=aq
bi= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(l0)+216)=bi-12
bj= *_i32(a,uint32(aq))
*_i32(a,uint32(l0)+204)=bj
*_i32(a,uint32(l1))=10
ar=0
*_i32(a,uint32(l1)+52)=ar
d=0
*_i64(a,uint32(l1)+44)=d
*_i64(a,uint32(l1)+36)=d
*_i64(a,uint32(l1)+28)=d
*_i64(a,uint32(l1)+20)=d
*_i64(a,uint32(l1)+12)=d
*_i64(a,uint32(l1)+4)=d
bk= *_i32(a,uint32(h)+24)
*_i32(a,uint32(l1)+40)=bk
bs= *_i64(a,uint32(h)+16)
*_i64(a,uint32(l1)+32)=bs
bl= *_i32(a,uint32(h)+36)
*_i32(a,uint32(l1)+52)=bl
bt= *_i64(a,uint32(h)+28)
*_i64(a,uint32(l1)+44)=bt
*_i32(a,uint32(l0)+156)=ar
as= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=as+40
at=1
bm= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=bm+at
bn= *_i32(a,uint32(as))
*_i32(a,uint32(l0)+128)=base.B2i32(bn==2)
c=at
goto b
n:l=0
*_i32(a,uint32(l0)+156)=l
*_i32(a,uint32(l0)+128)=l
*_i32(a,uint32(l0)+144)=z+40
aS= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=aS+1
aT=Fn14413(m,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{c=l
goto b
}
n= *_i32(a,uint32(l0)+144)
if n==0{c=l
goto b
}
aa= *_i32(a,uint32(n))
if int32(1)<<(uint(aa)%32)&172032!=0{goto y
}
ab=0
z:if ab==0{goto A
}
*_i32(a,uint32(l0)+204)=21
au= *_i64(a,uint32(n)+16)
ai= *_i32(a,uint32(n)+24)
H=Fn38022(m,1)
a=m.M
if H==0{goto B
}
aj=0
*_u8(a,uint32(H))=uint8(aj)
*_i64(a,uint32(l1))=6
av=4294967296
*_i64(a,uint32(l1)+24)=av
*_i64(a,uint32(l1)+16)=av
*_i32(a,uint32(l1)+12)=H
*_i32(a,uint32(l1)+8)=aj
*_i32(a,uint32(l1)+52)=ai
*_i32(a,uint32(l1)+40)=ai
aw=base.I64_extend_i32_u(base.I32_wrap_i64(au))|au&-4294967296
*_i64(a,uint32(l1)+44)=aw
*_i64(a,uint32(l1)+32)=aw
return 1
k:z=b
Z=x
goto m
y:ab=base.B2i32(uint32(aa)<=17)
goto z
A:ac= *_i32(a,uint32(l0)+200)
aV= *_i32(a,uint32(l0)+196)
if ac==aV{goto C
}
G=ac
D: *_i32(a,uint32(G))=21
*_i32(a,uint32(l0)+200)=G+4
ah=0
a4=Fn14405(m,l0,l1,ah,ah)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
return a4
E: *_i32(a,uint32(l0))=1
return 0
C:o=l0+192
A=l0+200
B=l0+196
ad=0
aW= *_i32(a,uint32(B))
C= *_i32(a,uint32(o))
ae=aW-C
if 1073741822<ae{F=ad
goto f
}
D=1
af=ae<<(uint(D)%32)
if uint32(af)<=uint32(D){goto F
}
E=af
G:if C!=0{goto H
}
aY=Fn38022(m,E)
a=m.M
f=aY
I:if f==0{F=ad
goto f
}
aZ= *_i32(a,uint32(A))
a0= *_i32(a,uint32(o))
*_i32(a,uint32(A))=f+(aZ-a0)
ag=1
a1= *_i32(a,uint32(B))
a2= *_i32(a,uint32(o))
*_i32(a,uint32(B))=f+(a1-a2)<<(uint(ag)%32)
*_i32(a,uint32(o))=f
F=ag
f:if F==0{goto E
}
a3= *_i32(a,uint32(A))
G=a3
goto D
F:E=D
goto G
H:aX=Fn38025(m,C,E)
a=m.M
f=aX
goto I
B: *_i32(a,uint32(l0))=1
return 0
J: *_i32(a,uint32(l0))=1
return 0
o:p=l0+192
I=l0+200
J=l0+196
al=0
a7= *_i32(a,uint32(J))
K= *_i32(a,uint32(p))
am=a7-K
if 1073741822<am{O=al
goto g
}
L=1
an=am<<(uint(L)%32)
if uint32(an)<=uint32(L){goto K
}
N=an
L:if K!=0{goto M
}
a9=Fn38022(m,N)
a=m.M
g=a9
N:if g==0{O=al
goto g
}
ba= *_i32(a,uint32(I))
bb= *_i32(a,uint32(p))
*_i32(a,uint32(I))=g+(ba-bb)
ao=1
bc= *_i32(a,uint32(J))
bd= *_i32(a,uint32(p))
*_i32(a,uint32(J))=g+(bc-bd)<<(uint(ao)%32)
*_i32(a,uint32(p))=g
O=ao
g:if O==0{goto J
}
be= *_i32(a,uint32(I))
P=be
goto p
K:N=L
goto L
M:a8=Fn38025(m,K,N)
a=m.M
g=a8
goto N
}
func Fn14550(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var af,ag,ah,ai,aj,G,H,ak,b,p,al,am,an,ao,ap,q int32
var g,I,l,aq,r,i,ar,as,at,s,au,av,t,j,J,K int32
var aw,ax,L,u,N,ay,v,h,e,O,az,aA,w,P,aB,Q int32
var aC,x,R,aD,aE,S,n,y,T,aF,U,aG,aH,aI,aJ,aK int32
var aL,V,aM,aN,c,z,aO,aP,A,W,aQ,B,k,aR,aS,aT int32
var X,Y,C,aU,D,Z,aV,aW,aa,aX,aY,aZ,d,E,o,F int32
var ab,ac,a0,ad,a1,a2,a3,f,a4,a5,ae,a6,a7 int32
af=m.G0
ag=m.G4
if af-ag<65536{goto v
}
ah=m.G0
m.G0=ah-32
ai= *_i32(a,uint32(l1)+28)
aj=int32(*_u8(a,uint32(ai)+16))
if aj&1!=0{goto f
}
G= *_i32(a,uint32(l0)+68)
H=Fn14735(m,l0,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if H==0{goto f
}
b=H
w:p= *_i32(a,uint32(b)+28)
al= *_i32(a,uint32(l1)+28)
if p==al{goto x
}
if p==0{goto l
}
ao= *_i32(a,uint32(p))
if ao!=107{goto l
}
ap= *_i32(a,uint32(b)+44)
if ap==6{goto g
}
l:q= *_i32(a,uint32(b)+44)
if 13<uint32(q){goto h
}
if int32(1)<<(uint(q)%32)&7948==0{goto y
}
*_i32(a,uint32(b))=l1
r= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=r
if r==0{goto m
}
*_i32(a,uint32(r)+8)=b
n: *_i32(a,uint32(l1)+16)=b
z:j=1
d:if j!=0{goto b
}
J= *_i32(a,uint32(b)+44)
K= *_i32(a,uint32(b)+28)
if K==0{goto A
}
if J==6{c=b
goto i
}
aw= *_i32(a,uint32(K))
switch aw-109{case 0,3:goto B
default:}
C:if b==0{goto D
}
ax= *_i32(a,uint32(b)+44)
L=base.B2i32(ax==4)
E:if L==0{goto F
}
G:h= *_i32(a,uint32(l1))
if h!=0{goto H
}
I:aC= *_i32(a,uint32(h)+4)
*_i32(a,uint32(b)+4)=aC
*_i32(a,uint32(h)+4)=b
*_i32(a,uint32(b)+8)=h
x= *_i32(a,uint32(h))
*_i32(a,uint32(b))=x
R= *_i32(a,uint32(b)+4)
if R!=0{goto J
}
K:aD= *_i32(a,uint32(x)+12)
if aD!=h{goto j
}
*_i32(a,uint32(x)+12)=b
j:Fn14607(m,l0,l1,b,638,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(G)+24)=1
S= *_i32(a,uint32(b)+44)
if S==4{goto e
}
n= *_i32(a,uint32(b)+28)
if n==0{goto e
}
y= *_i32(a,uint32(l0)+68)
T= *_i32(a,uint32(n)+16)
if T&1!=0{goto L
}
if T&16!=0{goto o
}
*_i32(a,uint32(y)+16)=0
o:if S==7{goto e
}
U= *_i32(a,uint32(n)+20)
if U==0{goto e
}
*_i32(a,uint32(y)+72)=b
m.T0[U].(func(*base.Module,int32,int32,int32))(m,l0,b,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
e: *_i32(a,uint32(G)+24)=0
b:ae=Fn14735(m,l0,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if ae!=0{b=ae
goto w
}
f:a7=m.G0
m.G0=a7+32
return
v:base.Wasm_trap_unreachable()
for{}
a:return
c:Fn14607(m,l0,l1,f,565,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn14716(m,l0,f)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
g:a3= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(a3)+12)=1
goto f
x:am= *_i32(a,uint32(b)+44)
if am!=6{goto g
}
*_i32(a,uint32(l1)+56)=1
Fn14716(m,l0,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto f
p: *_i32(a,uint32(b))=g
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=l
*_i32(a,uint32(g)+12)=b
goto z
M: *_i32(a,uint32(g)+16)=b
goto p
m: *_i32(a,uint32(l1)+12)=b
goto n
h:i=0
ar= *_i32(a,uint32(b)+28)
if ar==i{j=i
goto d
}
as=Fn14580(m,b)
a=m.M
if as==0{j=i
goto d
}
at=Fn14583(m,b)
a=m.M
if at==0{j=i
goto d
}
s= *_i32(a,uint32(b)+28)
if s!=0{goto N
}
O:av=int32(*_u8(a,uint32(s)+9))
if av&224==0{j=i
goto d
}
*_i32(a,uint32(b))=l1
t= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+4)=t
if t==0{goto m
}
*_i32(a,uint32(t)+8)=b
goto n
y:if q!=13{goto h
}
g=l1
P:if g==0{goto h
}
I= *_i32(a,uint32(g))
if I!=0{g=I
goto P
}
l= *_i32(a,uint32(g)+12)
if l==0{goto M
}
aq= *_i32(a,uint32(l)+44)
if aq==13{goto h
}
*_i32(a,uint32(l)+4)=b
goto p
N:au= *_i32(a,uint32(s))
if au!=0{j=i
goto d
}
goto O
i:z= *_i32(a,uint32(c)+28)
aO= *_i32(a,uint32(c)+44)
if aO!=6{D=z
goto q
}
if z!=0{goto Q
}
R:A=0
if c==A{B=A
goto r
}
W= *_i32(a,uint32(c)+28)
if W==0{B=A
goto r
}
aQ= *_i32(a,uint32(W)+16)
B=base.B2i32(aQ&24!=0)
r:k= *_i32(a,uint32(c)+28)
if B==0{goto S
}
if k==0{f=c
goto c
}
aR= *_i32(a,uint32(k))
if aR!=37{f=c
goto c
}
T:aS= *_i32(a,uint32(l0)+uint32(_consts[47]))
*_i32(a,uint32(l0)+uint32(_consts[47]))=aS|1
f=c
goto c
B:aL= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(aL)+12)=1
V=Fn14731(m,l0,115)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn14607(m,l0,l1,V,609,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
c=V
goto i
A:if J==4{goto C
}
f=b
goto c
U:aH= *_i32(a,uint32(b)+28)
aI=int32(*_u8(a,uint32(aH)+16))
if aI&4==0{c=b
goto i
}
Fn14607(m,l0,l1,b,638,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn14538(m,l0,l1,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
D:L=0
goto E
F:u=0
if b==u{v=u
goto s
}
N= *_i32(a,uint32(b)+28)
if N==0{v=u
goto s
}
ay= *_i32(a,uint32(N)+16)
v=base.B2i32(ay&24!=0)
s:if v==0{goto U
}
goto G
H:e=h
V:O= *_i32(a,uint32(e)+28)
if O==0{goto t
}
az= *_i32(a,uint32(O))
if az!=107{goto t
}
aA= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+4)=aA
*_i32(a,uint32(e)+4)=b
*_i32(a,uint32(b)+8)=e
w= *_i32(a,uint32(e))
*_i32(a,uint32(b))=w
P= *_i32(a,uint32(b)+4)
if P!=0{goto W
}
X:aB= *_i32(a,uint32(w)+12)
if aB!=e{goto j
}
*_i32(a,uint32(w)+12)=b
goto j
t:Q= *_i32(a,uint32(e))
if Q!=0{e=Q
goto V
}
goto I
W: *_i32(a,uint32(P)+8)=b
goto X
J: *_i32(a,uint32(R)+8)=b
goto K
L: *_i32(a,uint32(y)+8)=0
aF= *_i32(a,uint32(n)+20)
if aF!=0{goto o
}
goto e
q:Z= *_i32(a,uint32(c)+44)
aV=int32(*_u8(a,uint32(D)+17))
if aV&1!=0{goto Y
}
if Z==6{f=c
goto c
}
aW= *_i32(a,uint32(D))
if aW!=115{goto Z
}
d=c
aa: *_i32(a,uint32(d))=l1
E= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(d)+4)=E
if E!=0{goto ab
}
*_i32(a,uint32(l1)+12)=d
ac: *_i32(a,uint32(l1)+16)=d
o= *_i32(a,uint32(d)+28)
if o==0{goto b
}
F= *_i32(a,uint32(l0)+68)
ab= *_i32(a,uint32(o)+16)
if ab&1!=0{goto ad
}
if ab&16!=0{goto k
}
*_i32(a,uint32(F)+16)=0
k:ad= *_i32(a,uint32(o)+20)
if ad==0{goto b
}
a1= *_i32(a,uint32(d)+44)
if a1==7{goto b
}
*_i32(a,uint32(F)+72)=d
m.T0[ad].(func(*base.Module,int32,int32,int32))(m,l0,d,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
S:if k==0{goto u
}
aT= *_i32(a,uint32(k))
X=aT-109
if 6<uint32(X){goto u
}
if int32(1)<<(uint(X)%32)&73!=0{f=c
goto c
}
u:Y=l1
ae:C= *_i32(a,uint32(Y))
if C==0{D=k
goto q
}
aU= *_i32(a,uint32(C)+28)
if k!=aU{Y=C
goto ae
}
goto g
Q:aP= *_i32(a,uint32(z))
if aP==37{goto T
}
goto R
Y:if Z==6{f=c
goto c
}
goto g
Z:aa=Fn14731(m,l0,115)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn14607(m,l0,l1,aa,609,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(aZ)+12)=1
d=aa
goto aa
ab: *_i32(a,uint32(E)+8)=d
goto ac
ad:ac=0
*_i32(a,uint32(F)+8)=ac
a0= *_i32(a,uint32(o)+20)
if a0==ac{goto b
}
goto k
goto k
}
func Fn15054(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,f,c,g,h,i,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,O,P,Q,d,e,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY,aZ,a0,a6,a1,a2,a3,a4,a5 int32
b=l0+l2
f=int32(*_u8(a,uint32(b)))
c=l1+l2
g=int32(*_u8(a,uint32(c)))
if f!=g{goto a
}
h=1
i=int32(*_u8(a,uint32(b+h)))
j=int32(*_u8(a,uint32(c+h)))
if i!=j{goto b
}
k=2
l=int32(*_u8(a,uint32(b+k)))
n=int32(*_u8(a,uint32(c+k)))
if l!=n{goto c
}
o=3
p=int32(*_u8(a,uint32(b+o)))
q=int32(*_u8(a,uint32(c+o)))
if p!=q{goto d
}
r=4
s=int32(*_u8(a,uint32(b+r)))
t=int32(*_u8(a,uint32(c+r)))
if s!=t{goto e
}
u=5
v=int32(*_u8(a,uint32(b+u)))
w=int32(*_u8(a,uint32(c+u)))
if v!=w{goto f
}
x=6
y=int32(*_u8(a,uint32(b+x)))
z=int32(*_u8(a,uint32(c+x)))
if y!=z{goto g
}
A=7
B=int32(*_u8(a,uint32(b+A)))
C=int32(*_u8(a,uint32(c+A)))
if B!=C{goto h
}
D=8
E=int32(*_u8(a,uint32(b+D)))
F=int32(*_u8(a,uint32(c+D)))
if E!=F{goto i
}
G=9
H=int32(*_u8(a,uint32(b+G)))
I=int32(*_u8(a,uint32(c+G)))
if H!=I{goto j
}
J=10
K=int32(*_u8(a,uint32(b+J)))
L=int32(*_u8(a,uint32(c+J)))
if K!=L{goto k
}
N=11
O=int32(*_u8(a,uint32(b+N)))
P=int32(*_u8(a,uint32(c+N)))
if O!=P{goto l
}
Q=12
d=l0+Q
e=l1+Q
R=l4+16
m:S=int32(*_u8(a,uint32(d+l2)))
T=int32(*_u8(a,uint32(e+l2)))
if S!=T{goto n
}
U=1
V=int32(*_u16(a,uint32(l3+d<<(uint(U)%32))))
W=int32(*_u16(a,uint32(l3+e<<(uint(U)%32))))
if V!=W{goto o
}
X=1
Y=d+X
Z=int32(*_u8(a,uint32(l2+Y)))
aa=e+X
ab=int32(*_u8(a,uint32(l2+aa)))
if Z!=ab{goto p
}
ac=1
ad=int32(*_u16(a,uint32(l3+Y<<(uint(ac)%32))))
ae=int32(*_u16(a,uint32(l3+aa<<(uint(ac)%32))))
if ad!=ae{goto q
}
af=2
ag=d+af
ah=int32(*_u8(a,uint32(l2+ag)))
ai=e+af
aj=int32(*_u8(a,uint32(l2+ai)))
if ah!=aj{goto r
}
ak=1
al=int32(*_u16(a,uint32(l3+ag<<(uint(ak)%32))))
am=int32(*_u16(a,uint32(l3+ai<<(uint(ak)%32))))
if al!=am{goto s
}
an=3
ao=d+an
ap=int32(*_u8(a,uint32(l2+ao)))
aq=e+an
ar=int32(*_u8(a,uint32(l2+aq)))
if ap!=ar{goto t
}
as=1
at=int32(*_u16(a,uint32(l3+ao<<(uint(as)%32))))
au=int32(*_u16(a,uint32(l3+aq<<(uint(as)%32))))
if at!=au{goto u
}
av=4
aw=d+av
ax=int32(*_u8(a,uint32(l2+aw)))
ay=e+av
az=int32(*_u8(a,uint32(l2+ay)))
if ax!=az{goto v
}
aA=1
aB=int32(*_u16(a,uint32(l3+aw<<(uint(aA)%32))))
aC=int32(*_u16(a,uint32(l3+ay<<(uint(aA)%32))))
if aB!=aC{goto w
}
aD=5
aE=d+aD
aF=int32(*_u8(a,uint32(l2+aE)))
aG=e+aD
aH=int32(*_u8(a,uint32(l2+aG)))
if aF!=aH{goto x
}
aI=1
aJ=int32(*_u16(a,uint32(l3+aE<<(uint(aI)%32))))
aK=int32(*_u16(a,uint32(l3+aG<<(uint(aI)%32))))
if aJ!=aK{goto y
}
aL=6
aM=d+aL
aN=int32(*_u8(a,uint32(l2+aM)))
aO=e+aL
aP=int32(*_u8(a,uint32(l2+aO)))
if aN!=aP{goto z
}
aQ=1
aR=int32(*_u16(a,uint32(l3+aM<<(uint(aQ)%32))))
aS=int32(*_u16(a,uint32(l3+aO<<(uint(aQ)%32))))
if aR!=aS{goto A
}
aT=7
aU=d+aT
aV=int32(*_u8(a,uint32(l2+aU)))
aW=e+aT
aX=int32(*_u8(a,uint32(l2+aW)))
if aV!=aX{goto B
}
aY=1
aZ=int32(*_u16(a,uint32(l3+aU<<(uint(aY)%32))))
a0=int32(*_u16(a,uint32(l3+aW<<(uint(aY)%32))))
if aZ!=a0{goto C
}
a6= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=a6-1
a1=e+8
if uint32(l4)<=uint32(a1){goto D
}
a2=0
E:a3=d+8
if uint32(l4)<=uint32(a3){goto F
}
a4=0
G:a5=R-8
if 7<a5{d=a3-a4
e=a1-a2
R=a5
goto m
}
return 0
a:return base.B2i32(uint32(g)<uint32(f))
b:return base.B2i32(uint32(j)<uint32(i))
c:return base.B2i32(uint32(n)<uint32(l))
d:return base.B2i32(uint32(q)<uint32(p))
e:return base.B2i32(uint32(t)<uint32(s))
f:return base.B2i32(uint32(w)<uint32(v))
g:return base.B2i32(uint32(z)<uint32(y))
h:return base.B2i32(uint32(C)<uint32(B))
i:return base.B2i32(uint32(F)<uint32(E))
j:return base.B2i32(uint32(I)<uint32(H))
k:return base.B2i32(uint32(L)<uint32(K))
l:return base.B2i32(uint32(P)<uint32(O))
n:return base.B2i32(uint32(T)<uint32(S))
o:return base.B2i32(uint32(W)<uint32(V))
p:return base.B2i32(uint32(ab)<uint32(Z))
q:return base.B2i32(uint32(ae)<uint32(ad))
r:return base.B2i32(uint32(aj)<uint32(ah))
s:return base.B2i32(uint32(am)<uint32(al))
t:return base.B2i32(uint32(ar)<uint32(ap))
u:return base.B2i32(uint32(au)<uint32(at))
v:return base.B2i32(uint32(az)<uint32(ax))
w:return base.B2i32(uint32(aC)<uint32(aB))
x:return base.B2i32(uint32(aH)<uint32(aF))
y:return base.B2i32(uint32(aK)<uint32(aJ))
z:return base.B2i32(uint32(aP)<uint32(aN))
A:return base.B2i32(uint32(aS)<uint32(aR))
B:return base.B2i32(uint32(aX)<uint32(aV))
C:return base.B2i32(uint32(a0)<uint32(aZ))
D:a2=l4
goto E
F:a4=l4
goto G
}
func Fn15746(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var N,i,B,b,l,O,ah,x,ai,P,aj,Q,s,n,C,y int32
var R,D,ak,al,am,S,an,ao,ap,j,k,aq,ar,T,U,o int32
var as,V,at,p,d,E,W,t,F,au,G,X,av,aw,ax,ay int32
var az,Y,aA,aB,aC,H,aD,Z,c,I,aE,q,h,J,e,aa int32
var z,ab,aF,aG,aH,ac,aI,aJ,aK,ad,aL,ae,aM,f,g,u int32
var r,K,A,af,L,aN,aO,aP,ag,aQ,aR,aS,v,w int32
N=0
if l0==N{goto a
}
if l2==0{goto a
}
if l3==0{goto a
}
if l4==0{goto a
}
i= *_i32(a,uint32(l2))
if i<=0{goto a
}
B=0
*_i32(a,uint32(l2))=B
*_i32(a,uint32(l3))=B
b= *_i32(a,uint32(l0)+8)
if b==B{goto f
}
l= *_i32(a,uint32(b)+40)
if l==0{goto f
}
if l1!=0{goto i
}
ah= *_i32(a,uint32(l0)+56)
x=ah
j:if l5!=0{goto k
}
l:Q= *_i32(a,uint32(b)+48)
if Q<=0{goto m
}
s=Q
n=0
C=1
y=N
n:R=s+1
D= *_i32(a,uint32(l+4+(y+x<<2*R)))
if D<=0{j=s
k=n
goto d
}
ak= *_i32(a,uint32(b)+36)
if ak<D{j=s
k=n
goto d
}
al= *_i32(a,uint32(l+(D-1)*R<<2))
if al==4{j=s
k=n
goto d
}
am= *_i32(a,uint32(l2))
S=1
*_i32(a,uint32(l2))=am+S
an= *_i32(a,uint32(b)+52)
ao= *_i32(a,uint32(an+y))
*_i32(a,uint32(l4+n<<2))=ao
ap= *_i32(a,uint32(b)+48)
j=ap
k=n+S
d:if j<=C{goto o
}
if k<i{s=j
n=k
C=C+1
y=y+4
goto n
}
o:if j<=0{goto a
}
if i<=k{goto a
}
u=j
r=k
K=1
A=0
p:af=u+1
L= *_i32(a,uint32(l+4+(A+x<<2*af)))
if L<=0{v=u
w=r
goto e
}
aN= *_i32(a,uint32(b)+36)
if aN<L{v=u
w=r
goto e
}
aO= *_i32(a,uint32(l+(L-1)*af<<2))
if aO!=4{v=u
w=r
goto e
}
aP= *_i32(a,uint32(l3))
ag=1
*_i32(a,uint32(l3))=aP+ag
aQ= *_i32(a,uint32(b)+52)
aR= *_i32(a,uint32(aQ+A))
*_i32(a,uint32(l4+r<<2))=aR
aS= *_i32(a,uint32(b)+48)
v=aS
w=r+ag
e:if v<=K{goto a
}
if w<i{u=v
r=w
K=K+1
A=A+4
goto p
}
a:return
f:if l5!=0{goto q
}
r:if l1!=0{goto s
}
U= *_i32(a,uint32(l0)+20)
if U==0{goto a
}
o=U
t:as= *_i32(a,uint32(o)+24)
if as<=0{goto u
}
if l1!=0{goto v
}
V=44
w:at= *_i32(a,uint32(o)+28)
p=at
d=0
E=1
x:W= *_i32(a,uint32(p+4))
if W<0{c=d
goto b
}
t= *_i32(a,uint32(p))
if t==0{c=d
goto b
}
F= *_i32(a,uint32(t)+20)
if F==0{c=d
goto b
}
au= *_i32(a,uint32(p+12))
if au&-2==1193046{c=d
goto b
}
G= *_i32(a,uint32(p+8))
if 0<=G{goto y
}
if b==0{c=d
goto b
}
az= *_i32(a,uint32(b)+8)
Y= *_i32(a,uint32(az+W<<2))
if Y==0{c=d
goto b
}
aA= *_i32(a,uint32(Y))
if aA==4{c=d
goto b
}
aB= *_i32(a,uint32(t)+28)
if aB==0{H=F
goto g
}
z:aC= *_i32(a,uint32(t)+24)
H=aC
g: *_i32(a,uint32(l4+d<<2))=H
aD= *_i32(a,uint32(l2))
Z=1
*_i32(a,uint32(l2))=aD+Z
c=d+Z
b:I= *_i32(a,uint32(o)+24)
if E<I{goto A
}
B:if I<=0{goto a
}
if i<=c{goto a
}
aE= *_i32(a,uint32(o)+28)
q=aE
h=I
J=1
e=c
C:aa= *_i32(a,uint32(q+4))
if aa<0{f=h
g=e
goto c
}
z= *_i32(a,uint32(q))
if z==0{f=h
g=e
goto c
}
ab= *_i32(a,uint32(z)+20)
if ab==0{f=h
g=e
goto c
}
aF= *_i32(a,uint32(q+12))
if aF&-2==1193046{f=h
g=e
goto c
}
aG= *_i32(a,uint32(q+8))
if 0<=aG{f=h
g=e
goto c
}
aH= *_i32(a,uint32(b)+8)
ac= *_i32(a,uint32(aH+aa<<2))
if ac==0{f=h
g=e
goto c
}
aI= *_i32(a,uint32(ac))
if aI!=4{f=h
g=e
goto c
}
aJ= *_i32(a,uint32(z)+28)
if aJ!=0{goto D
}
ad=ab
E:aL= *_i32(a,uint32(l3))
ae=1
*_i32(a,uint32(l3))=aL+ae
*_i32(a,uint32(l4+e<<2))=ad
aM= *_i32(a,uint32(o)+24)
f=aM
g=e+ae
c:if f<=J{goto a
}
if g<i{q=q+20
h=f
J=J+1
e=g
goto C
}
goto a
i:O= *_i32(a,uint32(l0)+72)
if O!= -1{x=O
goto j
}
goto a
k:ai= *_i32(a,uint32(b)+48)
P=2
aj= *_i32(a,uint32(l+(ai+1)*x<<(uint(P)%32)))
*_i32(a,uint32(l5))=base.B2i32(aj==P)
goto l
m:return
q:aq= *_i32(a,uint32(l0)+20)
ar= *_i32(a,uint32(aq))
*_i32(a,uint32(l5))=base.B2i32(ar==2)
goto r
s:T= *_i32(a,uint32(l0)+76)
if T==0{goto a
}
o=T
goto t
u:return
v:V=84
goto w
y:if b==0{goto h
}
X= *_i32(a,uint32(b)+24)
if X==0{goto h
}
av= *_i32(a,uint32(l0+V))
aw= *_i32(a,uint32(av+G<<2))
ax= *_i32(a,uint32(X+G<<3)+4)
if ax<=aw{c=d
goto b
}
h:ay= *_i32(a,uint32(t)+28)
if ay!=0{goto z
}
H=F
goto g
A:if c<i{p=p+20
d=c
E=E+1
goto x
}
goto B
D:aK= *_i32(a,uint32(z)+24)
ad=aK
goto E
}
func Fn16881(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var I,J,c,b,K,h,L,N,O,n,P,Q,R,S,T,U int32
var V,W,s,X,t,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai int32
var aj,ak,al,am,an,ao,j,ap,aq,ar,as,at,au,av,aw,ax int32
var o,ay,i,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL int32
var aM,aN,aO,aP,aQ,u,aR,aS,aT,aU,aV,aW,aX,v,aY,aZ int32
var a0,a1,a2,a3,a4,a5,w,a6,x,a7,a8,a9,ba,y,bb,bc int32
var bd,z,be,bf,p,bg,l,bh,A,B,bi,bj,bk,q,bl,g int32
var C,D,bm,bn,bo,bp,bq,br,bs,bt,bu,E,bv,k,bw,bx int32
var F,by,bz,bA,bB,bC,bD,bE,d,e,bF,bG,r,bH,G,bI int32
var bJ,f int32
var bK,H,bL,bM int64
_=ap
I=m.G0
J=m.G4
if I-J<65536{goto g
}
c=m.G0
b=c+ -64
m.G0=b
K=int32(*_u8(a,uint32(l0)+225))
if K&8==0{f=2
goto c
}
h= *_i32(a,uint32(l0)+4)
L= *_i32(a,uint32(h)+144)
if L==0{goto h
}
Q= *_i32(a,uint32(l0)+32)
R=Fn18870(m,l1,44,2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto b
}
T=Fn18859(m,l1,2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{goto b
}
V=Fn18859(m,l1,2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto b
}
s=c+ -32
if s==0{goto i
}
X= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(s))=X
t=1
j:if t==0{goto b
}
Y=Fn18856(m,l1,4214,c+-20)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto b
}
aa=Fn18870(m,l1,1,2)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto b
}
ac=Fn18870(m,l1,772,2)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{goto b
}
bK=int64(*_u16(a,uint32(l0)+930))
ae=Fn18870(m,l1,bK,2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{goto b
}
ag= *_i32(a,uint32(l0)+608)
ah= *_i32(a,uint32(l0)+12)
ai= *_i32(a,uint32(ah)+96)
aj=m.T0[ai].(func(*base.Module,int32,int32,int32)int32)(m,ag,l1,c+-36)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto b
}
al= *_i32(a,uint32(l0)+932)
am=Fn18870(m,l1,base.I64_extend_i32_u(base.B2i32(al==0)),1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{goto b
}
ao=m.G0
j=ao-16
m.G0=j
*_i64(a,uint32(j)+8)=0
H=1000000000
ap=Fn37745(m,0,H,j+8)
a=m.M
bL= *_i64(a,uint32(j)+8)
bM=base.I64_div_u_s(bL,H)
m.G0=j+16
aq=Fn18870(m,l1,bM,8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{goto b
}
as=Fn18859(m,l1,2)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto b
}
au=Fn18856(m,l1,64,c+-4)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{goto k
}
b:Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9123752,2117,8957495)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
o=0
Fn16899(m,l0,80,786691,o,o)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
f=o
c:m.G0=b- -64
return f
g:base.Wasm_trap_unreachable()
for{}
h:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9123752,2098,8957495)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
n=0
Fn16899(m,l0,80,287,n,n)
a=m.M
P=m.ExcPending
if P==0{f=n
goto c
}
a:return 0
k:i=0
az=Fn16317(m,l0,i)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{f=i
goto c
}
aB= *_i32(a,uint32(b)+60)
aC=Fn16497(m,l0,aB,64,c+-44)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==0{f=i
goto c
}
aE= *_i32(a,uint32(b)+20)
aF=Fn18855(m,l1,aE,c+-8)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{goto e
}
aH= *_i32(a,uint32(b)+60)
aI= *_i32(a,uint32(b)+56)
if aH!=aI{goto e
}
aJ=Fn18860(m,l1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{goto e
}
aL=Fn18859(m,l1,1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{goto e
}
aN=Fn18856(m,l1,4096,c+-12)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN!=0{goto l
}
e:Fn17928(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn17929(m,9123752,2137,8957495)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
u=0
Fn16899(m,l0,80,786691,u,u)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
f=i
goto c
i:t=0
goto j
l:aS= *_i32(a,uint32(b)+52)
aT= *_i32(a,uint32(h)+144)
aU=m.T0[aT].(func(*base.Module,int32,int32,int32)int32)(m,Q,aS,c+-52)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{goto m
}
aZ= *_i32(a,uint32(b)+12)
a0=Fn18855(m,l1,aZ,c+-16)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{goto f
}
a2= *_i32(a,uint32(b)+52)
a3= *_i32(a,uint32(b)+48)
if a2!=a3{goto f
}
a4=Fn18860(m,l1)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4==0{goto f
}
w=c+ -40
if w==0{goto n
}
a6= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(w))=a6
x=1
o:if x==0{goto f
}
a7=Fn18856(m,l1,32,c+-24)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7!=0{goto p
}
f:Fn17928(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn17929(m,9123752,2154,8957495)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
y=0
Fn16899(m,l0,80,786691,y,y)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
f=i
goto c
m:Fn17928(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn17929(m,9123752,2145,8957495)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
v=0
Fn16899(m,l0,80,400,v,v)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
f=i
goto c
p: *_i32(a,uint32(b)+16)=32
bc= *_i32(a,uint32(b)+24)
bd= *_i32(a,uint32(b)+32)
z=bc-bd
*_i32(a,uint32(b)+24)=z
if 4183<=uint32(z){goto q
}
l=Fn17984(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
A=524294
B=2172
bi= *_i32(a,uint32(h))
bj= *_i32(a,uint32(h)+672)
bk= *_i32(a,uint32(l0)+2596)
q=Fn18572(m,bi,bj,bk+452,32)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if l==0{d=B
e=A
goto d
}
if q==0{d=B
e=A
goto d
}
g=786691
C=2182
D=0
bm= *_i32(a,uint32(h))
bn= *_i32(a,uint32(h)+672)
bo=Fn18447(m,l,D,9380767,bm,bn,q,D)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo<=0{d=C
e=g
goto d
}
bq= *_i32(a,uint32(b)+40)
br= *_i32(a,uint32(b)+44)
bs= *_i32(a,uint32(b)+24)
bt=Fn18455(m,l,bq,c+-48,br,bs)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt<=0{d=C
e=g
goto d
}
E= *_i32(a,uint32(b)+16)
bv= *_i32(a,uint32(b)+24)
if 4214<uint32(E+bv){goto r
}
k=2196
bw=Fn18855(m,l1,E,c+-28)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw==0{d=k
e=g
goto d
}
F= *_i32(a,uint32(b)+40)
by= *_i32(a,uint32(b)+36)
if F!=by{d=k
e=g
goto d
}
bz= *_i32(a,uint32(b)+44)
bA= *_i32(a,uint32(b)+24)
if bz!=F-bA{d=k
e=g
goto d
}
bB=Fn18860(m,l1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB==0{d=k
e=g
goto d
}
bD=Fn18860(m,l1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD!=0{G=1
goto s
}
d=k
e=g
d:Fn17928(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn17929(m,9123752,d,8957495)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
r=0
Fn16899(m,l0,80,e,r,r)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
G=r
s:Fn17985(m,l)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Fn18570(m,q)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
f=G
goto c
n:x=0
goto o
q:Fn17928(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn17929(m,9123752,2161,8957495)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
p=0
Fn16899(m,l0,80,786691,p,p)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
f=p
goto c
r:d=2187
e=g
goto d
}
func Fn17949(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var S,T,U,c,w,V,W,x,X,Y,Z,aa,i,y,ab,ac int32
var ad,ae,j,af,z,ag,ah,ai,aj,k,ak,l,al,e,g,A int32
var B,am,an,ao,ap,aq,ar,as,at,au,n,av,C,aw,D,ax int32
var E,ay,az,o,F,aA,aB,aC,p,aD,aE,aF,aG,G,aH,aI int32
var H,aJ,b,f,h,I,J,aK,aL,aM,aN,aO,aP,aQ,aR,K int32
var aS,L,q,aT,aU,aV,r,aW,N,s,O,aX,aY,aZ,a0,P int32
var a1,a2,a3,a4,a5,a6,t,a7,Q,R,a8,a9,ba,bb,bc,bd int32
var be,u,bf,d,bg,bh,bi,v int32
_,_,_,_,_=Z,ab,ag,aP,bb
S=m.G0
T=m.G4
if S-T<65536{goto i
}
U=m.G0
c=U-32
m.G0=c
w=0
*_i32(a,uint32(c)+28)=w
if l0==w{goto j
}
Fn18624(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l0))=l1
Z=Fn17932(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
i= *_i32(a,uint32(l0)+16)
if i==0{d=0
goto b
}
y= *_i32(a,uint32(l0)+64)
if y==0{goto k
}
z= *_i32(a,uint32(y)+48)
if z==0{goto d
}
if i==z{goto d
}
ag=Fn17935(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9124327,67,8499017)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
k=0
Fn17930(m,6,786691,k,k)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d=k
b:Fn18624(m,l0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(l0))=0
bh= *_i32(a,uint32(c)+28)
Fn18433(m,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
v=d
e:m.G0=c+32
return v
i:base.Wasm_trap_unreachable()
for{}
j:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9124327,43,8499017)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
x=0
Fn17930(m,6,150,x,x)
a=m.M
X=m.ExcPending
if X==0{v= -2
goto e
}
a:return 0
k:ab=Fn17935(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9124327,57,8499017)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
j=0
Fn17930(m,6,154,j,j)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
d=j
goto b
d:l=Fn18429(m,i,13)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if l!=0{goto l
}
bb=Fn17935(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn17928(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn17929(m,9124327,75,8499017)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
u=0
Fn17930(m,6,134,u,u)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
d=u
goto b
l:e=0
g=1
m:if e==0{goto f
}
A= *_i32(a,uint32(e)+16)
B=1
*_i32(a,uint32(e)+16)=A-B
if B<A{goto f
}
am= *_i32(a,uint32(e)+4)
Fn18829(m,am,9124327,454)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(e)+12)
Fn18963(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn18829(m,e,9124327,457)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
f:ar= *_i32(a,uint32(c)+28)
Fn18433(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(c)+28)=0
if g==1{goto n
}
aw= *_i32(a,uint32(l0)+16)
D= *_i32(a,uint32(aw)+20)
ax= *_i32(a,uint32(l0)+8)
E=Fn18053(m,D,13,l,ax,11299,11300,11301)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if E!=0{o=E
F=D
goto g
}
d=0
goto b
o:if f==0{goto p
}
aP=Fn17933(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(l0)+20)=b
aR= *_i32(a,uint32(b)+20)
K= *_i32(a,uint32(b)+12)
if K==0{goto q
}
aS= *_i32(a,uint32(K)+108)
L=aS
r:q=m.T0[aR].(func(*base.Module,int32)int32)(m,L)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l0)+24)=q
if q==0{goto s
}
N= *_i32(a,uint32(b)+8)
if N!=0{goto t
}
s=9844351
u:if l1!=1024{goto v
}
P= *_i32(a,uint32(b)+32)
if P!=0{Q=P
goto h
}
Fn17928(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17929(m,9124327,177,8499017)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c)+20)=s
*_i32(a,uint32(c)+16)=a3
Fn17930(m,6,235,8608131,c+16)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
d= -2
goto b
c:if uint32(g)<=1{goto w
}
x:goto o
g:aA= *_i32(a,uint32(l0)+16)
aB= *_i32(a,uint32(aA)+12)
aC= *_i32(a,uint32(l0)+8)
p=Fn18430(m,F,aB,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(c)+28)=p
if p==0{goto y
}
aE= *_i32(a,uint32(l0)+64)
aF= *_i32(a,uint32(l0)+4)
aG= *_i32(a,uint32(l0)+8)
G=Fn18564(m,aE,aF,c+28,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(c)+28)
if aI!=0{b=o
f=G
goto c
}
H=G
z:Fn18433(m,p)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
b=o
f=H
goto c
A:az= *_i32(a,uint32(n)+12)
o=n
F=az
goto g
n:at= *_i32(a,uint32(l0)+4)
au= *_i32(a,uint32(l0)+8)
n=Fn18051(m,at,13,l,au,11299,11300,11301)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if n!=0{goto A
}
C=0
b=C
f=C
goto c
y:H=0
goto z
w:if f==0{e=b
g=g+1
goto m
}
goto x
p:h=0
if b==h{d=h
goto b
}
I= *_i32(a,uint32(b)+16)
J=1
*_i32(a,uint32(b)+16)=I-J
if J<I{d=h
goto b
}
aK= *_i32(a,uint32(b)+4)
Fn18829(m,aK,9124327,454)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(b)+12)
Fn18963(m,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn18829(m,b,9124327,457)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
d=h
goto b
q:L=0
goto r
s:Fn17928(m)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn17929(m,9124327,160,8499017)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
r=0
Fn17930(m,6,134,r,r)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
d=r
goto b
t:s=N
goto u
h:R=m.T0[Q].(func(*base.Module,int32,int32,int32)int32)(m,q,f,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if R<=0{d=R
goto b
}
a9= *_i32(a,uint32(c)+28)
Fn18433(m,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
v=1
goto e
B:Fn17928(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17929(m,9124327,185,8499017)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
t=0
Fn17930(m,6,134,t,t)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
d=t
goto b
v:if l1!=512{goto B
}
O= *_i32(a,uint32(b)+24)
if O!=0{Q=O
goto h
}
Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17929(m,9124327,168,8499017)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c)+4)=s
*_i32(a,uint32(c))=aZ
Fn17930(m,6,235,8608112,c)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
d= -2
goto b
}
func Fn17992(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,n,o,p,q,f,r,c,d,s,t,u,v,w,x int32
var y,g,z,e,A,B,C,h,D,i,E,F,j,G,H,I int32
var J,b,K int32
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
m.G0=n-32
if l2==0{goto e
}
o=int32(*_u8(a,uint32(l0)+9))
if o&8!=0{goto f
}
c= *_i32(a,uint32(l0)+12)
if c==0{goto c
}
d= *_i32(a,uint32(c))
if d&49648==0{goto c
}
s= *_i32(a,uint32(c)+24)
if s==0{goto c
}
if d!=256{goto g
}
v=Fn18453(m,l0,l1,l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b=v
b:K=m.G0
m.G0=K+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:b=1
goto b
f:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9121063,249,8896424)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
Fn17930(m,6,189,f,f)
a=m.M
r=m.ExcPending
if r==0{b=0
goto b
}
a:return 0
c:e= *_i32(a,uint32(l0)+4)
if e!=0{goto h
}
i:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9121063,275,8896424)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
h=0
Fn17930(m,6,189,h,h)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b=0
goto b
j:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9121063,270,8896424)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=0
Fn17930(m,6,189,g,g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b=0
goto b
g:if d!=128{goto j
}
t=Fn18452(m,l0,l1,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b=t
goto b
k:i= *_i32(a,uint32(e)+52)
if i==0{goto l
}
H= *_i32(a,uint32(l0)+16)
I=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,H,l1,l2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b=I
goto b
h:A= *_i32(a,uint32(e)+36)
if A!=0{goto k
}
goto i
l:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9121063,280,8896424)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
j=0
Fn17930(m,6,189,j,j)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b=0
goto b
}
func Fn18099(m*base.Module,l0 int32)int32{a:=m.M
var aC,aD,aE,b,n,aF,aG,W,X,g,y,Y,Z,aa,aH,z int32
var aI,A,o,p,aJ,aK,aL,c,q,aM,aN,aO,aP,B,C,ab int32
var D,ac,ad,aQ,aR,ae,r,E,aS,F,aT,af,ag,aU,ah,aV int32
var aW,aX,ai,s,G,aY,H,aZ,aj,ak,a0,al,a1,am,a2,I int32
var an,a3,t,J,ao,e,a4,ap,a5,a6,aq,a7,a8,a9,ba,ar int32
var bb,bc,h,i,as,bd,at,u,j,au,be,av,bf,d,k,bg int32
var bh,bi,K,bj,v,L,bk,N,bl,O,P,aw,Q,bm,ax,ay int32
var bn,bo,bp,bq,R,S,T,br,bs,f,w,l,bt,bu,bv,bw int32
var U,bx,by,az,bz,bA,bB,V int32
var x,bC,bD,bE,bF,aA,bG,bH,bI,aB int64
_,_,_=br,bv,bx
aC=m.G0
aD=m.G4
if aC-aD<65536{goto m
}
aE=m.G0
b=aE-240
m.G0=b
n= *_i32(a,uint32(l0)+16)
if n==0{goto n
}
o:X= *_i32(a,uint32(l0)+8)
if X<=0{goto p
}
g=b+36
y=X+1
q:Y=0
if n==Y{z=Y
goto e
}
Z=0
aa= *_i32(a,uint32(l0)+16)
if aa==Z{z=Z
goto e
}
aH= *_i32(a,uint32(aa))
z=aH
e:aI= *_i32(a,uint32(l0))
A= *_i32(a,uint32(aI)+12)
o=y-2
p=0
if A==p{c=p
goto b
}
if o<0{c=p
goto b
}
aJ= *_i32(a,uint32(A))
if aJ<=o{c=p
goto b
}
aK= *_i32(a,uint32(A)+4)
aL= *_i32(a,uint32(aK+o<<2))
c=aL
b:if c==0{goto r
}
aM= *_i32(a,uint32(c)+12)
aN= *_i32(a,uint32(c)+4)
aO= *_i32(a,uint32(c))
aP= *_i32(a,uint32(c)+8)
B=aM
C=aO
ab=aN
D=aP
s:ac=0
*_i32(a,uint32(g)+32)=ac
x=0
*_i64(a,uint32(g)+24)=x
*_i64(a,uint32(g)+16)=x
*_i64(a,uint32(g)+8)=x
*_i64(a,uint32(g))=x
*_i32(a,uint32(b)+48)=c
*_i32(a,uint32(b)+40)=o
ad= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+32)=ad
aQ= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+52)=aQ
aR= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+44)=aR+1
if n==ac{goto t
}
aV=Fn17885(m,z,D)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{goto c
}
f:aX= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(aX)+8)
if ai==0{goto g
}
if B==0{goto g
}
s=ai
G=B
u:aY=int32(*_i8(a,uint32(s)))
H=Fn18778(m,aY)
a=m.M
aZ=int32(*_i8(a,uint32(G)))
aj=Fn18778(m,aZ)
a=m.M
if H!=aj{al=aj
goto v
}
ak=1
a0=int32(*_u8(a,uint32(s)))
if a0!=0{s=s+ak
G=G+ak
goto u
}
al=H
v:if H-al!=0{goto c
}
a1= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=a1+1
g:am=Fn18099(m,b+32)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
I= *_i32(a,uint32(b)+56)
*_i32(a,uint32(l0)+24)=I
an= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l0)+28)=an
a3= *_i32(a,uint32(b)+64)
*_i32(a,uint32(l0)+32)=a3
t= *_i32(a,uint32(b)+68)
*_i32(a,uint32(l0)+36)=t
if am!=0{goto w
}
c:J=1
ao=y-J
if uint32(J)<uint32(ao){y=ao
goto q
}
f=0
w=J
l= -1
d:bt= *_i32(a,uint32(l0)+28)
Fn18829(m,bt,9133638,734)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
if f!=0{goto x
}
y:bx=Fn17198(m,f)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if w!=0{V=l
goto h
}
az= *_i32(a,uint32(l0))
bz= *_i32(a,uint32(az)+24)
bA= *_i32(a,uint32(az)+20)
m.T0[bA].(func(*base.Module,int32))(m,bz)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
V=l
h:m.G0=b+240
return V
m:base.Wasm_trap_unreachable()
for{}
n:aF= *_i32(a,uint32(l0))
aG= *_i32(a,uint32(aF)+8)
if aG!=0{goto z
}
W= -1
A: *_i32(a,uint32(l0)+20)=W
goto o
z:W=0
goto A
p:f=0
w=1
l= -1
goto d
w:e=0
switch am+1{case 0:goto B
default:v=e
L=e
case 2:goto C
}
i:if n==0{goto D
}
N=Fn17197(m,24127388)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if N!=0{P=N
aw=N
goto j
}
O=0
R=O
S=O
T=O
k:br=Fn17853(m,S)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(l0)+24)=c
f=R
w=base.B2i32(v==0)
l=T
goto d
r:q=0
B=q
C=q
ab=q
D=q
goto s
t:ae= *_i32(a,uint32(ad)+4)
if ae==0{goto f
}
r=D
E=ae
E:aS=int32(*_i8(a,uint32(r)))
F=Fn18778(m,aS)
a=m.M
aT=int32(*_i8(a,uint32(E)))
af=Fn18778(m,aT)
a=m.M
if F!=af{ah=af
goto F
}
ag=1
aU=int32(*_u8(a,uint32(r)))
if aU!=0{r=r+ag
E=E+ag
goto E
}
ah=F
F:if F-ah==0{goto f
}
goto c
a:return 0
l:f=0
w=1
l=e
goto d
C:if an==0{goto G
}
if I!=0{goto H
}
h=e
I:i=b+32
as=0
if t==as{at=as
goto J
}
bd=Fn37997(m,t)
a=m.M
at=bd
J: *_i32(a,uint32(i)+16)= -1
*_i32(a,uint32(i)+12)=at
*_i32(a,uint32(i)+8)=t
*_i32(a,uint32(i)+4)=4
*_i32(a,uint32(i))=8916780
u=b+52
if h!=0{goto K
}
d=u
L:k=b+12
bg= *_i32(a,uint32(l0)+28)
bh= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(k)+16)= -1
*_i32(a,uint32(k)+12)=bh
*_i32(a,uint32(k)+8)=bg
*_i32(a,uint32(k)+4)=5
*_i32(a,uint32(k))=9147760
bi= *_i32(a,uint32(b)+28)
*_i32(a,uint32(d)+16)=bi
bE= *_i64(a,uint32(b)+20)
*_i64(a,uint32(d)+8)=bE
bF= *_i64(a,uint32(b)+12)
*_i64(a,uint32(d))=bF
K=b+12
*_i32(a,uint32(K)+16)=0
aA=0
*_i64(a,uint32(K)+8)=aA
*_i64(a,uint32(K))=aA
bj= *_i32(a,uint32(b)+28)
*_i32(a,uint32(d)+36)=bj
bG= *_i64(a,uint32(b)+20)
*_i64(a,uint32(d)+28)=bG
bH= *_i64(a,uint32(b)+12)
*_i64(a,uint32(d)+20)=bH
v=0
L=b+32
goto i
B:a4= *_i32(a,uint32(l0)+20)
if a4==0{V=e
goto h
}
ap= *_i32(a,uint32(l0))
a5= *_i32(a,uint32(ap)+24)
a6= *_i32(a,uint32(ap)+16)
aq=m.T0[a6].(func(*base.Module,int32,int32)int32)(m,c,a5)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(C)+8)
*_i32(a,uint32(l0)+36)=a8
if aq!=0{v=aq
L=e
goto i
}
goto l
G:Fn17928(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn17929(m,9133638,664,8546286)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
ar=0
Fn17930(m,59,786691,ar,ar)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto l
H:bc= *_i32(a,uint32(I)+12)
h=bc
goto I
K:j=b+12
au=0
if h==au{av=au
goto M
}
be=Fn37997(m,h)
a=m.M
av=be
M: *_i32(a,uint32(j)+16)= -1
*_i32(a,uint32(j)+12)=av
*_i32(a,uint32(j)+8)=h
*_i32(a,uint32(j)+4)=4
*_i32(a,uint32(j))=8908572
bf= *_i32(a,uint32(b)+28)
*_i32(a,uint32(u)+16)=bf
bC= *_i64(a,uint32(b)+20)
*_i64(a,uint32(u)+8)=bC
bD= *_i64(a,uint32(b)+12)
*_i64(a,uint32(u))=bD
d=b+72
goto L
j:Q=Fn17854(m,aw)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if Q==0{goto N
}
ay= *_i32(a,uint32(l0))
bn= *_i32(a,uint32(ay))
bo= *_i32(a,uint32(C)+52)
bp=m.T0[bo].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,ab,Q,v,L,bn,11352,ay+28)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
R=P
S=Q
T=bp
goto k
D:bk= *_i32(a,uint32(l0)+4)
P=0
aw=bk
goto j
N:ax=0
R=P
S=ax
T=ax
goto k
x:bv=Fn17205(m,f,115,0,b+12)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
U= *_i32(a,uint32(b)+12)
bI= *_i64(a,uint32(U))
*_i64(a,uint32(l0)+28)=base.I64_rotl(bI,int64(32))
aB=0
*_i64(a,uint32(U))=aB
*_i64(a,uint32(U)+8)=aB
goto y
}
func Fn18324(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,aS,b,aT,aU,aV,aW,aX,aY,aZ,l,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,O,P,Q,R,S,a0,T,k,n,a1,U,a2,V int32
var i,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,W int64
var e,o,h,d,c,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah int64
var ai,aj,j,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw int64
var ax,ay,az,bh,bi,aA,bj,f,bk,aB,bl,bm,aC,bn,bo,aD int64
var bp,bq,aE,br,bs,aF,bt,bu,aG,bv,bw,aH,bx,by,aI,bz int64
var bA,aJ,bB,bC,aK,bD,bE,aL,bF,bG,aM,bH,bI,aN,aO,bJ int64
var aP,bK,aQ,aR int64
_=a0
g=0
i=0
aS=m.G0
b=aS+ -64
m.G0=b
*_i64(a,uint32(b)+48)=i
*_i64(a,uint32(b)+40)=i
*_i64(a,uint32(b)+32)=i
*_i64(a,uint32(b)+24)=i
*_i64(a,uint32(b)+16)=i
*_i64(a,uint32(b)+8)=i
*_i64(a,uint32(b))=i
*_i32(a,uint32(b)+56)=g
a3=int64(*_u32(a,uint32(l2)+52))
a4=int64(*_u32(a,uint32(l2)+48))
a5=int64(*_u32(a,uint32(l2)+44))
a6=int64(*_u32(a,uint32(l2)+40))
a7=int64(*_u32(a,uint32(l2)+36))
a8=int64(*_u32(a,uint32(l2)+32))
a9=int64(*_u32(a,uint32(l2)+28))
ba=int64(*_u32(a,uint32(l2)+24))
bb=int64(*_u32(a,uint32(l2)+20))
bc=int64(*_u32(a,uint32(l2)+16))
bd=int64(*_u32(a,uint32(l2)+12))
be=int64(*_u32(a,uint32(l2)+8))
bf=int64(*_u32(a,uint32(l2)+4))
bg=int64(*_u32(a,uint32(l2)))
aT= *_i32(a,uint32(b)+52)
aU= *_i32(a,uint32(b)+44)
aV= *_i32(a,uint32(b)+36)
aW= *_i32(a,uint32(b)+28)
aX= *_i32(a,uint32(b)+20)
aY= *_i32(a,uint32(b)+12)
aZ= *_i32(a,uint32(b)+4)
l=g
W=i
p=g
q=aT
r=aU
s=aV
t=aW
u=aX
v=aY
w=aZ
x=g
y=g
z=g
A=g
B=g
C=g
for{e=int64(*_u32(a,uint32(l1+l)))
o=base.I64_extend_i32_u(p)+bg*e
h=base.I64_extend_i32_u(base.I32_wrap_i64(o)* -1366193211)
d=4294967295
c=32
X=base.I64_extend_i32_u(w)+int64(uint64(o)>>(uint(c)%64))+e*bf
Y=int64(uint64(h*2874688755+o&d)>>(uint(c)%64))+X&d+h*595116690
Z=base.I64_extend_i32_u(C)+int64(uint64(X)>>(uint(c)%64))+e*be
aa=int64(uint64(Y)>>(uint(c)%64))+Z&d+h*2378534741
ab=base.I64_extend_i32_u(v)+int64(uint64(Z)>>(uint(c)%64))+e*bd
ac=int64(uint64(aa)>>(uint(c)%64))+ab&d+h*560775794
ad=base.I64_extend_i32_u(B)+int64(uint64(ab)>>(uint(c)%64))+e*bc
ae=int64(uint64(ac)>>(uint(c)%64))+ad&d+h*2933274256
af=base.I64_extend_i32_u(u)+int64(uint64(ad)>>(uint(c)%64))+e*bb
ag=int64(uint64(ae)>>(uint(c)%64))+af&d+h*3293502281
ah=base.I64_extend_i32_u(A)+int64(uint64(af)>>(uint(c)%64))+e*ba
ai=int64(uint64(ag)>>(uint(c)%64))+ah&d+h*2093622249
aj=base.I64_extend_i32_u(t)+int64(uint64(ah)>>(uint(c)%64))+e*a9
j=h*d
ak=int64(uint64(ai)>>(uint(c)%64))+aj&d+j
al=base.I64_extend_i32_u(z)+int64(uint64(aj)>>(uint(c)%64))+e*a8
am=int64(uint64(ak)>>(uint(c)%64))+al&d+j
an=base.I64_extend_i32_u(s)+int64(uint64(al)>>(uint(c)%64))+e*a7
ao=int64(uint64(am)>>(uint(c)%64))+an&d+j
ap=base.I64_extend_i32_u(y)+int64(uint64(an)>>(uint(c)%64))+e*a6
aq=int64(uint64(ao)>>(uint(c)%64))+ap&d+j
ar=base.I64_extend_i32_u(r)+int64(uint64(ap)>>(uint(c)%64))+e*a5
as=int64(uint64(aq)>>(uint(c)%64))+ar&d+j
at=base.I64_extend_i32_u(x)+int64(uint64(ar)>>(uint(c)%64))+e*a4
au=int64(uint64(as)>>(uint(c)%64))+at&d+j
av=base.I64_extend_i32_u(q)+int64(uint64(at)>>(uint(c)%64))+e*a3
aw=int64(uint64(au)>>(uint(c)%64))+av&d+h*1073741823
ax=int64(uint64(av)>>(uint(c)%64))
ay=int64(uint64(aw)>>(uint(c)%64))+W+ax
az=int64(uint64(ay)>>(uint(c)%64))
D=base.I32_wrap_i64(Y)
E=base.I32_wrap_i64(aa)
F=base.I32_wrap_i64(ac)
G=base.I32_wrap_i64(ae)
H=base.I32_wrap_i64(ag)
I=base.I32_wrap_i64(ai)
J=base.I32_wrap_i64(ak)
K=base.I32_wrap_i64(am)
L=base.I32_wrap_i64(ao)
N=base.I32_wrap_i64(aq)
O=base.I32_wrap_i64(as)
P=base.I32_wrap_i64(au)
Q=base.I32_wrap_i64(aw)
R=base.I32_wrap_i64(ay)
S=l+4
if S!=56{l=S
W=az
p=D
q=R
r=P
s=N
t=K
u=I
v=G
w=E
x=Q
y=O
z=L
A=J
B=H
C=F
continue
}
break
break
}
*_u32(a,uint32(b)+56)=uint32(ax)
*_i32(a,uint32(b)+52)=R
*_i32(a,uint32(b)+48)=Q
*_i32(a,uint32(b)+44)=P
*_i32(a,uint32(b)+40)=O
*_i32(a,uint32(b)+36)=N
*_i32(a,uint32(b)+32)=L
*_i32(a,uint32(b)+28)=K
*_i32(a,uint32(b)+24)=J
*_i32(a,uint32(b)+20)=I
*_i32(a,uint32(b)+16)=H
*_i32(a,uint32(b)+12)=G
*_i32(a,uint32(b)+8)=F
*_i32(a,uint32(b)+4)=E
*_i32(a,uint32(b))=D
a0=24213424
bh=int64(*_u32(a,uint32(b)))
bi=int64(*(*uint32)(unsafe.Add(a,_consts[48])))
aA=bh-bi
*_u32(a,uint32(l0))=uint32(aA)
bj=int64(*_u32(a,uint32(b)+4))
f=32
bk=int64(*(*uint32)(unsafe.Add(a,_consts[49])))
aB=bj+aA>>(uint(f)%64)-bk
*_u32(a,uint32(l0)+4)=uint32(aB)
bl=int64(*_u32(a,uint32(b)+8))
bm=int64(*(*uint32)(unsafe.Add(a,_consts[50])))
aC=bl+aB>>(uint(f)%64)-bm
*_u32(a,uint32(l0)+8)=uint32(aC)
bn=int64(*_u32(a,uint32(b)+12))
bo=int64(*(*uint32)(unsafe.Add(a,_consts[51])))
aD=bn+aC>>(uint(f)%64)-bo
*_u32(a,uint32(l0)+12)=uint32(aD)
bp=int64(*_u32(a,uint32(b)+16))
bq=int64(*(*uint32)(unsafe.Add(a,_consts[52])))
aE=bp+aD>>(uint(f)%64)-bq
*_u32(a,uint32(l0)+16)=uint32(aE)
br=int64(*_u32(a,uint32(b)+20))
bs=int64(*(*uint32)(unsafe.Add(a,_consts[53])))
aF=br+aE>>(uint(f)%64)-bs
*_u32(a,uint32(l0)+20)=uint32(aF)
bt=int64(*_u32(a,uint32(b)+24))
bu=int64(*(*uint32)(unsafe.Add(a,_consts[54])))
aG=bt+aF>>(uint(f)%64)-bu
*_u32(a,uint32(l0)+24)=uint32(aG)
bv=int64(*_u32(a,uint32(b)+28))
bw=int64(*(*uint32)(unsafe.Add(a,_consts[55])))
aH=bv+aG>>(uint(f)%64)-bw
*_u32(a,uint32(l0)+28)=uint32(aH)
bx=int64(*_u32(a,uint32(b)+32))
by=int64(*(*uint32)(unsafe.Add(a,_consts[56])))
aI=bx+aH>>(uint(f)%64)-by
*_u32(a,uint32(l0)+32)=uint32(aI)
bz=int64(*_u32(a,uint32(b)+36))
bA=int64(*(*uint32)(unsafe.Add(a,_consts[57])))
aJ=bz+aI>>(uint(f)%64)-bA
*_u32(a,uint32(l0)+36)=uint32(aJ)
bB=int64(*_u32(a,uint32(b)+40))
bC=int64(*(*uint32)(unsafe.Add(a,_consts[58])))
aK=bB+aJ>>(uint(f)%64)-bC
*_u32(a,uint32(l0)+40)=uint32(aK)
bD=int64(*_u32(a,uint32(b)+44))
bE=int64(*(*uint32)(unsafe.Add(a,_consts[59])))
aL=bD+aK>>(uint(f)%64)-bE
*_u32(a,uint32(l0)+44)=uint32(aL)
bF=int64(*_u32(a,uint32(b)+48))
bG=int64(*(*uint32)(unsafe.Add(a,_consts[60])))
aM=bF+aL>>(uint(f)%64)-bG
*_u32(a,uint32(l0)+48)=uint32(aM)
bH=int64(*_u32(a,uint32(b)+52))
bI=int64(*(*uint32)(unsafe.Add(a,_consts[61])))
aN=bH+aM>>(uint(f)%64)-bI
*_u32(a,uint32(l0)+52)=uint32(aN)
T=base.I32_wrap_i64(az)+base.I32_wrap_i64(int64(uint64(aN)>>(uint(f)%64)))
k=0
aO=0
for{n=l0+k
a1= *_i32(a,uint32(k)+uint32(_consts[48]))
bJ=int64(*_u32(a,uint32(n)))
aP=base.I64_extend_i32_u(a1&T)+(aO+bJ)
*_u32(a,uint32(n))=uint32(aP)
U=n+4
a2= *_i32(a,uint32(k)+uint32(_consts[49]))
bK=int64(*_u32(a,uint32(U)))
aQ=32
aR=base.I64_extend_i32_u(a2&T)+(bK+int64(uint64(aP)>>(uint(aQ)%64)))
*_u32(a,uint32(U))=uint32(aR)
V=k+8
if V!=56{k=V
aO=int64(uint64(aR)>>(uint(aQ)%64))
continue
}
break
break
}
m.G0=b- -64
return
}
func Fn18452(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,n,b,o,p,q,f,r,d,s,t,u,v,c,w int32
var x,g,y,i,h,z,A,B,C,D,E,F,G,H,j,I int32
var J,K,L,N,O,P,Q,R,e int32
_,_=E,Q
k=m.G0
l=m.G4
if k-l<65536{goto e
}
n=m.G0
b=n-32
m.G0=b
o=int32(*_u8(a,uint32(l0)+9))
if o&8!=0{goto f
}
d= *_i32(a,uint32(l0)+12)
if d==0{goto g
}
u= *_i32(a,uint32(d))
if u!=128{goto c
}
v= *_i32(a,uint32(d)+24)
if v==0{goto c
}
c= *_i32(a,uint32(d)+20)
if c!=0{goto h
}
c:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9124258,346,8896499)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=0
Fn17930(m,6,134,g,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=g
b:m.G0=b+32
return e
e:base.Wasm_trap_unreachable()
for{}
f:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9124258,336,8896499)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
f=0
Fn17930(m,6,189,f,f)
a=m.M
r=m.ExcPending
if r==0{e=f
goto b
}
a:return 0
g:s=Fn17992(m,l0,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
e=s
goto b
h:i= *_i32(a,uint32(c)+8)
if i!=0{goto i
}
h=9844351
j:z= *_i32(a,uint32(c)+76)
if z==0{goto k
}
E=Fn17932(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(d)+24)
H= *_i32(a,uint32(c)+76)
j=m.T0[H].(func(*base.Module,int32,int32,int32)int32)(m,G,l1,l2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if 0<j{goto d
}
J=Fn17934(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto d
}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9124258,361,8896499)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+20)=h
*_i32(a,uint32(b)+16)=O
Fn17930(m,6,234,8608928,b+16)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d:Q=Fn17935(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e=j
goto b
i:h=i
goto j
k:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9124258,353,8896499)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=C
Fn17930(m,6,237,8608928,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=0
goto b
}
func Fn18453(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,k,l,b,n,o,p,f,q,d,r,s,c,t,u,h int32
var g,v,w,x,y,z,A,B,C,D,i,E,F,G,H,I int32
var J,K,L,N,e int32
_,_=A,L
j=m.G0
k=m.G4
if j-k<65536{goto e
}
l=m.G0
b=l-32
m.G0=b
n=int32(*_u8(a,uint32(l0)+9))
if n&8!=0{goto f
}
d= *_i32(a,uint32(l0)+12)
if d==0{goto b
}
r= *_i32(a,uint32(d))
if r!=256{goto b
}
s= *_i32(a,uint32(d)+24)
if s==0{goto b
}
c= *_i32(a,uint32(d)+20)
if c!=0{goto g
}
b:t=Fn17992(m,l0,l1,l2)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=t
c:m.G0=b+32
return e
e:base.Wasm_trap_unreachable()
for{}
f:Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9124258,375,8896368)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=0
Fn17930(m,6,189,f,f)
a=m.M
q=m.ExcPending
if q==0{e=f
goto c
}
a:return 0
g:h= *_i32(a,uint32(c)+8)
if h!=0{goto h
}
g=9844351
i:v= *_i32(a,uint32(c)+92)
if v==0{goto j
}
A=Fn17932(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(d)+24)
D= *_i32(a,uint32(c)+92)
i=m.T0[D].(func(*base.Module,int32,int32,int32)int32)(m,C,l1,l2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if 0<i{goto d
}
F=Fn17934(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto d
}
Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9124258,396,8896368)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+20)=g
*_i32(a,uint32(b)+16)=J
Fn17930(m,6,234,8608901,b+16)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d:L=Fn17935(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=i
goto c
h:g=h
goto i
j:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9124258,388,8896368)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=y
Fn17930(m,6,237,8608901,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=0
goto c
}
func Fn19864(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,a2,b,ag,ah,i,a3,K,a4,a5,a6,a7,a8,a9,ai,c int32
var aj,ba,ak,j,al,L,N,v,bb,bc,bd,d,be,am,bf,an int32
var bg,bh,bi,bj,O,w,ao,P,f,ap,bk,l,aq,bl,ar,bm int32
var as,at,bn,bo,bp,bq,au,x,y,br,av,aw,z,ax,ay,az int32
var Q,bs,bt,bu,aA,aB,bv,aC,aD,aE,bw,aF,bx,by,A,g int32
var bz,B,bA,aG,aH,bB,bC,bD,R,C,aI,aJ,aK,bE,S,aL int32
var bF,aM,T,bG,bH,n,U,bI,e,h,V,aN,aO,aP,o,p int32
var D,aQ,bJ,W,E,F,X,aR,Y,aS,aT,Z,G,H,aa,aU int32
var aV,aW,ab,I,ac,aX,ad,aY,aZ,ae,q,J,bK,r,s,t int32
var bL,bM,af,bN,bO,u int32
var a0,a1 int64
_=bi
k=0
a2=m.G0
b=a2-96
m.G0=b
if l1==k{goto n
}
if l2==0{goto o
}
if l0==0{e=l1
h=l2
goto g
}
ai=l2
c=k
p:aj= *_i32(a,uint32(l0))
if aj==0{goto q
}
ba= *_i32(a,uint32(aj))
ak=ba
r:if 0<ak{goto s
}
T=k
t:if c==0{n=l1
U=T
goto h
}
bG= *_i32(a,uint32(c)+4)
Fn18829(m,c,9128334,168)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
n=bG
U=T
h:if U!=0{u=n
goto c
}
bI=0
*_u8(a,uint32(n))=uint8(bI)
u=n
c:m.G0=b+96
return u
b:Fn17928(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn17929(m,9128334,r,8927948)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
af=0
Fn17930(m,11,t,af,af)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
Fn17401(m,s)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
u=af
goto c
g:V=9300855
if(e^V)&3!=0{goto u
}
if h==0{goto v
}
aN=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
*_u8(a,uint32(e))=uint8(aN)
if aN==0{goto w
}
aO=1
aP=h-aO
o=aP
p=e+aO
D=9300856
aQ=base.B2i32(aP!=0)
x:if aQ==0{ae=p
goto i
}
bJ=int32(*_u8(a,uint32(D)))
if bJ==0{goto y
}
if uint32(o)<4{G=o
H=p
aa=D
goto j
}
W=o
E=p
F=D
z:X= *_i32(a,uint32(F))
aR= -2139062144
if(16843008-X|X)&aR!=aR{aU=W
aV=E
aW=F
goto A
}
*_i32(a,uint32(E))=X
Y=4
aS=E+Y
aT=F+Y
Z=W-Y
if 3<uint32(Z){W=Z
E=aS
F=aT
goto z
}
G=Z
H=aS
aa=aT
j:if G==0{ae=H
goto i
}
aU=G
aV=H
aW=aa
A:ab=aU
I=aV
ac=aW
B:aX=int32(*_u8(a,uint32(ac)))
*_u8(a,uint32(I))=uint8(aX)
if aX==0{goto C
}
ad=1
aY=I+ad
aZ=ab-ad
if aZ!=0{ab=aZ
I=aY
ac=ac+ad
goto B
}
ae=aY
i:q=0
J=ae
d:if q!=0{goto D
}
E:bK=0
*_u8(a,uint32(e+h-1))=uint8(bK)
u=e
goto c
n:ag=524295
ah=175
i=Fn17400(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if i==0{goto F
}
K=200
a4=Fn17402(m,i,K)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4==0{r=ah
s=i
t=ag
goto b
}
a6= *_i32(a,uint32(i)+4)
a7=0
*_u8(a,uint32(a6))=uint8(a7)
if l0!=0{ai=K
c=i
goto p
}
a8= *_i32(a,uint32(i)+4)
Fn18829(m,i,9128334,54)
a=m.M
a9=m.ExcPending
if a9==0{e=a8
h=K
goto g
}
a:return 0
F:r=ah
s=0
t=ag
goto b
o:u=0
goto c
q:ak= -1
goto r
s:j=k
al= -1
L=k
G:N= *_i32(a,uint32(l0))
v=0
if N==v{d=v
goto e
}
if j<0{d=v
goto e
}
bb= *_i32(a,uint32(N))
if bb<=j{d=v
goto e
}
bc= *_i32(a,uint32(N)+4)
bd= *_i32(a,uint32(bc+j<<2))
d=bd
e:be= *_i32(a,uint32(d))
am=Fn19065(m,be)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if am!=0{goto H
}
I:bh= *_i32(a,uint32(d))
bi=Fn17010(m,b,80,bh)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
O=b
J:w=Fn37997(m,O)
a=m.M
ao=134
P= *_i32(a,uint32(d)+4)
f= *_i32(a,uint32(P))
if 1048576<f{goto K
}
ap= *_i32(a,uint32(P)+8)
if f&3!=0{goto f
}
bk= *_i32(a,uint32(P)+4)
if bk!=27{goto f
}
a0=0
*_i64(a,uint32(b)+88)=a0
*_i64(a,uint32(b)+80)=a0
if 0<f{goto L
}
M: *_i64(a,uint32(b)+88)=4294967296
*_i64(a,uint32(b)+80)=0
N:bq=base.B2i32(f<=0)
if f<=0{goto O
}
au=0
x=au
y=au
P:br= *_i32(a,uint32(b+80|x&3<<2))
if br==0{z=y
goto k
}
av=int32(*_u8(a,uint32(x+ap)))
switch av-43{case 0,4:goto Q
default:}
if uint32((av-127)&255)<161{goto R
}
aw=1
S:z=aw+y
k:ax=x+1
if f!=ax{x=ax
y=z
goto P
}
ay=z
T:az=w+L+ay
Q=az+2
if 1048576<Q{goto U
}
if c!=0{goto V
}
if Q<ai{aA=l1
goto l
}
n=l1
U=j
goto h
W:T=S
goto t
H:an=Fn19057(m,am)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if an!=0{O=an
goto J
}
goto I
K:r=75
s=c
t=ao
goto b
f:a1=4294967297
*_i64(a,uint32(b)+88)=a1
*_i64(a,uint32(b)+80)=a1
goto N
L:l=0
X:aq=l+ap
bl=int32(*_u8(a,uint32(aq)))
if bl!=0{goto Y
}
Z:bm=int32(*_u8(a,uint32(aq+1)))
if bm!=0{goto aa
}
ab:at=l+2
if f!=at{l=at
goto X
}
bn= *_i32(a,uint32(b)+88)
bo= *_i32(a,uint32(b)+84)
bp= *_i32(a,uint32(b)+80)
if bn|(bo|bp)!=0{goto f
}
goto M
Y:ar=2
*_i32(a,uint32(b+80|l&ar<<(uint(ar)%32)))=1
goto Z
aa:as=1
*_i32(a,uint32(b+80|(l+as)&3<<2))=as
goto ab
O:ay=0
goto T
Q:z=y+2
goto k
R:aw=4
goto S
U:r=116
s=c
t=ao
goto b
l:aB=aA+L
bv= *_i32(a,uint32(d)+8)
if al==bv{goto ac
}
aC=47
ad: *_u8(a,uint32(aB))=uint8(aC)
aD=aB+1
if w!=0{goto ae
}
af:aE=aD+w
bw=61
*_u8(a,uint32(aE))=uint8(bw)
aF=aE+1
if bq==0{goto ag
}
aJ=aF
ah:aK=0
*_u8(a,uint32(aJ))=uint8(aK)
bE= *_i32(a,uint32(d)+8)
S=j+1
aL= *_i32(a,uint32(l0))
if aL==aK{goto ai
}
bF= *_i32(a,uint32(aL))
aM=bF
aj:if S<aM{j=S
al=bE
L=Q
goto G
}
goto W
ak:bu= *_i32(a,uint32(c)+4)
aA=bu
goto l
V:bs=Fn17402(m,c,az+3)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs!=0{goto ak
}
r=175
s=c
t=524295
goto b
ac:aC=43
goto ad
ae:base.MemoryCopy(m,aD,O,w)
goto af
ag:bx= *_i32(a,uint32(d)+4)
by= *_i32(a,uint32(bx)+8)
A=0
g=aF
al:bz= *_i32(a,uint32(b+80|A&3<<2))
if bz==0{C=g
goto m
}
B=int32(*_u8(a,uint32(A+by)))
if uint32((B-127)&255)<=160{goto am
}
if B&123==43{goto an
}
R=g
ao: *_u8(a,uint32(R))=uint8(B)
C=R+1
m:aI=A+1
if f!=aI{A=aI
g=C
goto al
}
aJ=C
goto ah
am:bA=30812
*_u16(a,uint32(g))=uint16(bA)
aG=g+2
aH=B&255
bB=int32(*_u8(a,uint32(aH&15)+uint32(_consts[63])))
*_u8(a,uint32(aG)+1)=uint8(bB)
bC=int32(*_u8(a,uint32(int32(uint32(aH)>>4))+uint32(_consts[63])))
*_u8(a,uint32(aG))=uint8(bC)
C=g+4
goto m
an:bD=92
*_u8(a,uint32(g))=uint8(bD)
R=g+1
goto ao
ai:aM= -1
goto aj
u:G=h
H=e
aa=V
goto j
v:o=h
p=e
D=V
aQ=base.B2i32(h!=0)
goto x
w:q=h
J=e
goto d
y:q=o
J=p
goto d
C:q=ab
J=I
goto d
D:base.MemoryFill(m,J,int32(0),q)
goto E
}
func Fn20206(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var S,aE,aF,aG,T,w,c,x,n,y,z,A,b,aH,d,aI int32
var aJ,U,aK,aL,aM,V,aN,aO,aP,W,aQ,aR,aS,X,aT,aU int32
var aV,Y,aW,aX,aY,Z,aZ,a0,a1,aa,a2,a3,a4,ab,a5,a6 int32
var a7,ac,a8,a9,ba,ad,bb,bc,bd,ae,be,bf,bg,af,bh,bi int32
var bj,ag,bk,bl,bm,ah,bn,bo,bp,ai,bq,br,bs,bt,B,C int32
var D,aj,ak,E,j,F,o,G,H,I,h,bu,p,bv,al,bw int32
var bx,am,by,bz,an,bA,bB,bC,J,K,L,ao,k,f,e,g int32
var i,ap,N,aq,bD,ar,bE,bF,q,bG,bH,bI,O,l,bJ,bK int32
var bL,as,at,au,r,av,bM,aw,ax,ay,s,P,Q,az,t,u int32
var bN,aA,bO,aB,bP,aC,bQ,R,aD,bR,v,bS int32
var bT,bU int64
S=0
aE=m.G0
aF=m.G4
if aE-aF<65536{goto e
}
aG=m.G0
m.G0=aG-32
if l2==0{goto c
}
if(l0|l1|l4)&3!=0{goto f
}
if 16<=uint32(l2){goto g
}
k=l0
f=l1
e=l2
g=l4
a:if e==0{goto h
}
if e!=1{goto i
}
l=0
j:bJ=int32(*_u8(a,uint32(l+g)))
bK=int32(*_u8(a,uint32(k+l)))
bL=bJ^bK
*_u8(a,uint32(f+l))=uint8(bL)
as=l
k:if 14<uint32(as){goto d
}
at=0
au=(at-e)&3
if au==at{goto l
}
r=e
av=au
m:bM=int32(*_u8(a,uint32(r+g)))
*_u8(a,uint32(f+r))=uint8(bM)
aw=1
ax=r+aw
ay=av-aw
if ay!=0{r=ax
av=ay
goto m
}
s=ax
n:if 12<uint32(e){goto d
}
P=f
Q=g
az=16
o:t=P+s
u=s+Q
bN=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(t))=uint8(bN)
aA=1
bO=int32(*_u8(a,uint32(u+aA)))
*_u8(a,uint32(t+aA))=uint8(bO)
aB=2
bP=int32(*_u8(a,uint32(u+aB)))
*_u8(a,uint32(t+aB))=uint8(bP)
aC=3
bQ=int32(*_u8(a,uint32(u+aC)))
*_u8(a,uint32(t+aC))=uint8(bQ)
R=4
aD=az-R
if s!=aD{P=P+R
Q=Q+R
az=aD
goto o
}
d:m.T0[l5].(func(*base.Module,int32,int32,int32))(m,f,f,l3)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
v=f
p:if v==l4{goto c
}
bT= *_i64(a,uint32(v)+8)
*_i64(a,uint32(l4)+8)=bT
bU= *_i64(a,uint32(v))
*_i64(a,uint32(l4))=bU
c:bS=m.G0
m.G0=bS+32
return
e:base.Wasm_trap_unreachable()
for{}
g:E=l2
F=l4
G=S
I=l1
ak=E
j=F
o=G
H=I
q:h=l1+o
bu= *_i32(a,uint32(j))
p=l0+o
bv= *_i32(a,uint32(p))
*_i32(a,uint32(h))=bu^bv
al=4
bw= *_i32(a,uint32(j)+4)
bx= *_i32(a,uint32(p+al))
*_i32(a,uint32(h+al))=bw^bx
am=8
by= *_i32(a,uint32(j)+8)
bz= *_i32(a,uint32(p+am))
*_i32(a,uint32(h+am))=by^bz
an=12
bA= *_i32(a,uint32(j)+12)
bB= *_i32(a,uint32(p+an))
*_i32(a,uint32(h+an))=bA^bB
m.T0[l5].(func(*base.Module,int32,int32,int32))(m,h,h,l3)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
J=16
K=o+J
L=ak-J
if 15<uint32(L){E=L
F=H
G=K
I=H+J
ak=E
j=F
o=G
H=I
goto q
}
ao=l1+K
k=l0+K
f=ao
e=L
g=ao-16
goto a
r:w=l2
x=l4
y=S
A=l1
T=w
c=x
n=y
z=A
s:b=l1+n
aH=int32(*_u8(a,uint32(c)))
d=l0+n
aI=int32(*_u8(a,uint32(d)))
aJ=aH^aI
*_u8(a,uint32(b))=uint8(aJ)
U=1
aK=int32(*_u8(a,uint32(c)+1))
aL=int32(*_u8(a,uint32(d+U)))
aM=aK^aL
*_u8(a,uint32(b+U))=uint8(aM)
V=2
aN=int32(*_u8(a,uint32(c)+2))
aO=int32(*_u8(a,uint32(d+V)))
aP=aN^aO
*_u8(a,uint32(b+V))=uint8(aP)
W=3
aQ=int32(*_u8(a,uint32(c)+3))
aR=int32(*_u8(a,uint32(d+W)))
aS=aQ^aR
*_u8(a,uint32(b+W))=uint8(aS)
X=4
aT=int32(*_u8(a,uint32(c)+4))
aU=int32(*_u8(a,uint32(d+X)))
aV=aT^aU
*_u8(a,uint32(b+X))=uint8(aV)
Y=5
aW=int32(*_u8(a,uint32(c)+5))
aX=int32(*_u8(a,uint32(d+Y)))
aY=aW^aX
*_u8(a,uint32(b+Y))=uint8(aY)
Z=6
aZ=int32(*_u8(a,uint32(c)+6))
a0=int32(*_u8(a,uint32(d+Z)))
a1=aZ^a0
*_u8(a,uint32(b+Z))=uint8(a1)
aa=7
a2=int32(*_u8(a,uint32(c)+7))
a3=int32(*_u8(a,uint32(d+aa)))
a4=a2^a3
*_u8(a,uint32(b+aa))=uint8(a4)
ab=8
a5=int32(*_u8(a,uint32(c)+8))
a6=int32(*_u8(a,uint32(d+ab)))
a7=a5^a6
*_u8(a,uint32(b+ab))=uint8(a7)
ac=9
a8=int32(*_u8(a,uint32(c)+9))
a9=int32(*_u8(a,uint32(d+ac)))
ba=a8^a9
*_u8(a,uint32(b+ac))=uint8(ba)
ad=10
bb=int32(*_u8(a,uint32(c)+10))
bc=int32(*_u8(a,uint32(d+ad)))
bd=bb^bc
*_u8(a,uint32(b+ad))=uint8(bd)
ae=11
be=int32(*_u8(a,uint32(c)+11))
bf=int32(*_u8(a,uint32(d+ae)))
bg=be^bf
*_u8(a,uint32(b+ae))=uint8(bg)
af=12
bh=int32(*_u8(a,uint32(c)+12))
bi=int32(*_u8(a,uint32(d+af)))
bj=bh^bi
*_u8(a,uint32(b+af))=uint8(bj)
ag=13
bk=int32(*_u8(a,uint32(c)+13))
bl=int32(*_u8(a,uint32(d+ag)))
bm=bk^bl
*_u8(a,uint32(b+ag))=uint8(bm)
ah=14
bn=int32(*_u8(a,uint32(c)+14))
bo=int32(*_u8(a,uint32(d+ah)))
bp=bn^bo
*_u8(a,uint32(b+ah))=uint8(bp)
ai=15
bq=int32(*_u8(a,uint32(c)+15))
br=int32(*_u8(a,uint32(d+ai)))
bs=bq^br
*_u8(a,uint32(b+ai))=uint8(bs)
m.T0[l5].(func(*base.Module,int32,int32,int32))(m,b,b,l3)
a=m.M
bt=m.ExcPending
if bt!=0{goto b
}
B=16
C=n+B
D=T-B
if 15<uint32(D){w=D
x=z
y=C
A=z+B
T=w
c=x
n=y
z=A
goto s
}
aj=l1+C
k=l0+C
f=aj
e=D
g=aj-16
goto a
f:if 16<=uint32(l2){goto r
}
k=l0
f=l1
e=l2
g=l4
goto a
b:return
h:v=g
goto p
i:i= -1
t:ap=f+i
N=1
aq=i+g
bD=int32(*_u8(a,uint32(aq+N)))
ar=k+i
bE=int32(*_u8(a,uint32(ar+N)))
bF=bD^bE
*_u8(a,uint32(ap+N))=uint8(bF)
q=2
bG=int32(*_u8(a,uint32(aq+q)))
bH=int32(*_u8(a,uint32(ar+q)))
bI=bG^bH
*_u8(a,uint32(ap+q))=uint8(bI)
O=i+q
if 0-e&14+O!= -1{i=O
goto t
}
if e&1==0{as=O
goto k
}
l=i+3
goto j
l:s=e
goto n
}
func Fn22949(m*base.Module,l0 int32){a:=m.M
var I,J,K,q,b,r,j,c,s,k,d,l,L,N,O,P int32
var Q,R,S,T,U,V,t,e,u,W,X,Y,Z,aa,ab,ac int32
var ad,ae,af,n,ag,ah,v,ai,aj,ak,al,am,an,ao,ap,aq int32
var ar,w,f,x,as,at,au,av,aw,ax,ay,az,aA,aB,o,g int32
var aC,aD,y,aE,z,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,h int32
var A,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,B,p,aZ,a0,a1 int32
var a2,a3,a4,a5,a6,a7,a8,C,i,D,a9,ba,bb,bc,bd,be int32
var bf,bg,bh,bi,E,F,bj,bk int32
var G,H int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=Q,S,aa,ac,am,ao,aw,ay,aJ,aL,aT,aV,a3,a5,bd,bf
I=m.G0
J=m.G4
if I-J<65536{goto c
}
K=m.G0
q=544
b=K-q
m.G0=b
r=0
base.MemoryFill(m,b,r,q)
G=0
*_i64(a,uint32(l0)+40)=G
j= *_i32(a,uint32(l0)+52)
c= *_i32(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=G
s= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=r
k= *_i32(a,uint32(l0)+20)
d= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(l0)+36)
if l!=0{goto d
}
e:t=0
*_i32(a,uint32(l0)+24)=t
*_i32(a,uint32(l0)+36)=t
if s!=0{goto f
}
g: *_i32(a,uint32(l0)+28)=0
if c!=0{goto h
}
i:if j!=0{goto j
}
k:w=l0+8
if c!=0{goto l
}
m:H=0
*_i64(a,uint32(w)+8)=H
*_i64(a,uint32(w))=H
if d!=0{goto n
}
o:if k!=0{goto p
}
q:if d!=0{goto r
}
s:B= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+64)=0
p= *_i32(a,uint32(l0)+68)
if p!=0{goto t
}
u:C=0
*_i32(a,uint32(l0)+56)=C
*_i32(a,uint32(l0)+68)=C
if B!=0{goto v
}
w:E=0
*_i32(a,uint32(l0)+72)=E
*_i32(a,uint32(l0)+60)=E
F=int32(*_u16(a,uint32(l0)+78))
if F&1!=0{goto x
}
y:bk=F&65526
*_u16(a,uint32(l0)+78)=uint16(bk)
m.G0=b+544
return
c:base.Wasm_trap_unreachable()
for{}
d:L= *(*int32)(unsafe.Add(a,_consts[64]))
if L!=0{goto z
}
A:U= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[U].(func(*base.Module,int32))(m,l)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto e
z:N= *(*int32)(unsafe.Add(a,_consts[66]))
O=m.T0[N].(func(*base.Module,int32)int32)(m,l)
a=m.M
P=m.ExcPending
if P==0{Q=28166848
R= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=R-O
S=28166884
T= *(*int32)(unsafe.Add(a,_consts[68]))
*(*int32)(unsafe.Add(a,_consts[68]))=T-1
goto A
}
a:return
f:e=s
B:u= *_i32(a,uint32(e))
W= *(*int32)(unsafe.Add(a,_consts[64]))
if W!=0{goto C
}
D:ae= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[ae].(func(*base.Module,int32))(m,e)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if u!=0{e=u
goto B
}
goto g
C:X= *(*int32)(unsafe.Add(a,_consts[66]))
Y=m.T0[X].(func(*base.Module,int32)int32)(m,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=28166848
ab= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=ab-Y
ac=28166884
ad= *(*int32)(unsafe.Add(a,_consts[68]))
*(*int32)(unsafe.Add(a,_consts[68]))=ad-1
goto D
h:n=c
E:ag= *_i32(a,uint32(n)+8)
Fn22848(m,b,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
v= *_i32(a,uint32(n))
if v!=0{n=v
goto E
}
goto i
j:ai= *(*int32)(unsafe.Add(a,_consts[64]))
if ai!=0{goto F
}
G:aq= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[aq].(func(*base.Module,int32))(m,j)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto k
F:aj= *(*int32)(unsafe.Add(a,_consts[66]))
ak=m.T0[aj].(func(*base.Module,int32)int32)(m,j)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=28166848
an= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=an-ak
ao=28166884
ap= *(*int32)(unsafe.Add(a,_consts[68]))
*(*int32)(unsafe.Add(a,_consts[68]))=ap-1
goto G
l:f=c
H:x= *_i32(a,uint32(f))
as= *(*int32)(unsafe.Add(a,_consts[64]))
if as!=0{goto I
}
J:aA= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[aA].(func(*base.Module,int32))(m,f)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if x!=0{f=x
goto H
}
goto m
I:at= *(*int32)(unsafe.Add(a,_consts[66]))
au=m.T0[at].(func(*base.Module,int32)int32)(m,f)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=28166848
ax= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=ax-au
ay=28166884
az= *(*int32)(unsafe.Add(a,_consts[68]))
*(*int32)(unsafe.Add(a,_consts[68]))=az-1
goto J
n:o=d
K:g= *_i32(a,uint32(o)+8)
if g==0{goto b
}
aC= *_i32(a,uint32(b)+528)
if aC==0{goto L
}
M:Fn22849(m,b,g)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
b:z= *_i32(a,uint32(o))
if z!=0{o=z
goto K
}
goto o
L:aD= *_i32(a,uint32(g)+24)
y=aD-1
*_i32(a,uint32(g)+24)=y
if y!=0{goto b
}
goto M
p:aF= *(*int32)(unsafe.Add(a,_consts[64]))
if aF!=0{goto N
}
O:aN= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[aN].(func(*base.Module,int32))(m,k)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto q
N:aG= *(*int32)(unsafe.Add(a,_consts[66]))
aH=m.T0[aG].(func(*base.Module,int32)int32)(m,k)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=28166848
aK= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=aK-aH
aL=28166884
aM= *(*int32)(unsafe.Add(a,_consts[68]))
*(*int32)(unsafe.Add(a,_consts[68]))=aM-1
goto O
r:h=d
P:A= *_i32(a,uint32(h))
aP= *(*int32)(unsafe.Add(a,_consts[64]))
if aP!=0{goto Q
}
R:aX= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[aX].(func(*base.Module,int32))(m,h)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if A!=0{h=A
goto P
}
goto s
Q:aQ= *(*int32)(unsafe.Add(a,_consts[66]))
aR=m.T0[aQ].(func(*base.Module,int32)int32)(m,h)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=28166848
aU= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=aU-aR
aV=28166884
aW= *(*int32)(unsafe.Add(a,_consts[68]))
*(*int32)(unsafe.Add(a,_consts[68]))=aW-1
goto R
t:aZ= *(*int32)(unsafe.Add(a,_consts[64]))
if aZ!=0{goto S
}
T:a7= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[a7].(func(*base.Module,int32))(m,p)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto u
S:a0= *(*int32)(unsafe.Add(a,_consts[66]))
a1=m.T0[a0].(func(*base.Module,int32)int32)(m,p)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=28166848
a4= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=a4-a1
a5=28166884
a6= *(*int32)(unsafe.Add(a,_consts[68]))
*(*int32)(unsafe.Add(a,_consts[68]))=a6-1
goto T
v:i=B
U:D= *_i32(a,uint32(i))
a9= *(*int32)(unsafe.Add(a,_consts[64]))
if a9!=0{goto V
}
W:bh= *(*int32)(unsafe.Add(a,_consts[65]))
m.T0[bh].(func(*base.Module,int32))(m,i)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if D!=0{i=D
goto U
}
goto w
V:ba= *(*int32)(unsafe.Add(a,_consts[66]))
bb=m.T0[ba].(func(*base.Module,int32)int32)(m,i)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd=28166848
be= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=be-bb
bf=28166884
bg= *(*int32)(unsafe.Add(a,_consts[68]))
*(*int32)(unsafe.Add(a,_consts[68]))=bg-1
goto W
x:bj= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bj+1
goto y
}
func Fn23759(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var B,X,e,C,Y,q,d,b,Z,D,aa,r,s,E,ab,F int32
var ac,f,h,ad,ae,G,af,ag,H,ah,ai,aj,ak,al,am,an int32
var ao,ap,aq,ar,I,as,at,au,av,g,aw,ax,J,ay,az,aA int32
var K,t,aB,aC,aD,aE,i,j,u,L,aF,aG,k,v,N,aH int32
var aI,l,w,O,aJ,aK,n,x,P,aL,aM,o,Q,aN,R,S int32
var aO,aP,T,aQ,aR,c,U,V,W,aS int32
var aT,aU,p,y,aV,aW,z,A int64
_=aO
B=0
X=m.G0
e=X-32
m.G0=e
C= *_i32(a,uint32(l0)+20)
if C<=B{goto j
}
aT= *_i64(a,uint32(l1)+8)
aU= *_i64(a,uint32(l1))
Y= *_i32(a,uint32(l0)+24)
q=C
d=Y
b=B
k:p= *_i64(a,uint32(d)+40)
if p&(aT|aU^-1)!=0{c=b
goto a
}
y= *_i64(a,uint32(l1)+8)
if y&p==0{c=b
goto a
}
Z=int32(*_u8(a,uint32(d)+10))
if Z&2!=0{c=b
goto a
}
D=int32(*_u16(a,uint32(l1)+44))
if D!=0{goto l
}
m:ac= *_i32(a,uint32(l0))
f= *_i32(a,uint32(ac))
h= *_i32(a,uint32(f))
ad= *_i32(a,uint32(h)+296)
if ad!=0{goto n
}
o:G= *_i32(a,uint32(h)+372)
if G==0{z=p
A=y
goto d
}
af= *_i32(a,uint32(f)+12)
if af==9{goto e
}
ag= *_i32(a,uint32(f)+104)
H=ag+1
*_i32(a,uint32(f)+104)=H
ah= *_i32(a,uint32(h)+380)
if uint32(H)<uint32(ah){z=p
A=y
goto d
}
ai= *_i32(a,uint32(h)+376)
aj=m.T0[G].(func(*base.Module,int32)int32)(m,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
if aj==0{goto e
}
*_i32(a,uint32(f)+12)=9
al= *_i32(a,uint32(f)+40)
*_i32(a,uint32(f)+40)=al+1
e: *_i32(a,uint32(f)+104)=0
aV= *_i64(a,uint32(d)+40)
aW= *_i64(a,uint32(l1)+8)
z=aV
A=aW
d:if z!=A{goto f
}
am=int32(*_u8(a,uint32(d)+12))
if am&63==0{goto p
}
q:ar= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l1)+40)=ar|8388608
f:I=int32(*_i16(a,uint32(d)+8))
if I<=0{goto r
}
au=int32(*_u16(a,uint32(l1)+22))
av=au-1
*_u16(a,uint32(l1)+22)=uint16(av)
g= *_i32(a,uint32(d))
aw=int32(*_u8(a,uint32(d)+12))
if aw&130!=0{goto s
}
aD=int32(*_u8(a,uint32(g)+5))
if aD&1==0{c=b
goto a
}
aE=int32(*_u8(a,uint32(g)))
if aE!=172{c=b
goto a
}
i= *_i32(a,uint32(g)+8)
j=0
t:u=int32(*_u8(a,uint32(j+i)))
L=int32(*_u8(a,uint32(j)+uint32(_consts[69])))
if u==L{goto u
}
aF=int32(*_u8(a,uint32(u)+uint32(_consts[70])))
aG=int32(*_u8(a,uint32(L)+uint32(_consts[70])))
if aF==aG{goto g
}
k=0
v:v=int32(*_u8(a,uint32(k+i)))
N=int32(*_u8(a,uint32(k)+uint32(_consts[71])))
if v!=N{goto w
}
if v!=0{goto h
}
o=24582440
c:Q=int32(*_u8(a,uint32(o)+4))
if Q==0{c=b
goto a
}
aN= *_i32(a,uint32(g)+20)
R= *_i32(a,uint32(aN)+8)
*_u16(a,uint32(e)+24)=uint16(base.B2i32(Q==65))
S=0
*_i32(a,uint32(e)+28)=S
*_i32(a,uint32(e)+12)=15580
*_i32(a,uint32(e)+8)=15675
if R==S{c=b
goto a
}
aO=Fn23462(m,e+4,R)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
T= *_i32(a,uint32(e)+28)
if T<=0{c=b
goto a
}
aQ=int32(*_u16(a,uint32(l1)+22))
aR=aQ-T<<1
*_u16(a,uint32(l1)+22)=uint16(aR)
c=b
a:U=1
if U<q{q=q-U
d=d+48
b=c
goto k
}
V=c&65535
x:W=l2-V
aS=int32(*_i16(a,uint32(l1)+22))
if W<aS{goto y
}
z:m.G0=e+32
return
j:V=0
goto x
l:aa= *_i32(a,uint32(l1)+52)
r=D<<2
A:s= *_i32(a,uint32(r+(aa-4)))
if s==0{goto i
}
if s==d{c=b
goto a
}
E= *_i32(a,uint32(s)+16)
if E<0{goto i
}
ab= *_i32(a,uint32(l0)+24)
if ab+E*48==d{c=b
goto a
}
i:F=r-4
if F!=0{r=F
goto A
}
goto m
n: *_i32(a,uint32(f)+12)=9
ae= *_i32(a,uint32(f)+40)
*_i32(a,uint32(f)+40)=ae+1
goto o
b:return
p:an= *_i32(a,uint32(l0))
ao= *_i32(a,uint32(an)+4)
ap=int32(*_u8(a,uint32(l1)+16))
aq=int32(*_u8(a,uint32(ao+ap*48)+20))
if aq&72!=0{goto f
}
goto q
r:as=int32(*_u16(a,uint32(l1)+22))
at=as+I
*_u16(a,uint32(l1)+22)=uint16(at)
c=b
goto a
s:ax= *_i32(a,uint32(g)+16)
J=0
*_i32(a,uint32(e)+4)=J
ay=Fn23570(m,ax,e+4,J)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
aA= *_i32(a,uint32(e)+4)
if uint32(aA+1)<3{goto B
}
K=20
C:if ay!=0{goto D
}
t=20
E:if uint32(t)<=uint32(b&65535){c=b
goto a
}
aB=int32(*_u16(a,uint32(d)+10))
aC=aB|8192
*_u16(a,uint32(d)+10)=uint16(aC)
c=t
goto a
B:K=10
goto C
D:t=K
goto E
g:j=j+1
goto t
u:if u!=0{goto g
}
o=24582432
goto c
F:l=0
G:w=int32(*_u8(a,uint32(l+i)))
O=int32(*_u8(a,uint32(l)+uint32(_consts[72])))
if w!=O{goto H
}
if w==0{goto I
}
J:l=l+1
goto G
h:k=k+1
goto v
w:aH=int32(*_u8(a,uint32(v)+uint32(_consts[70])))
aI=int32(*_u8(a,uint32(N)+uint32(_consts[70])))
if aH==aI{goto h
}
goto F
I:o=24582448
goto c
H:aJ=int32(*_u8(a,uint32(w)+uint32(_consts[70])))
aK=int32(*_u8(a,uint32(O)+uint32(_consts[70])))
if aJ==aK{goto J
}
n=0
K:x=int32(*_u8(a,uint32(n+i)))
P=int32(*_u8(a,uint32(n)+uint32(_consts[73])))
if x!=P{goto L
}
if x==0{o=24582456
goto c
}
M:n=n+1
goto K
L:aL=int32(*_u8(a,uint32(x)+uint32(_consts[70])))
aM=int32(*_u8(a,uint32(P)+uint32(_consts[70])))
if aL!=aM{c=b
goto a
}
goto M
y: *_u16(a,uint32(l1)+22)=uint16(W)
goto z
}
func Fn24660(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ak,al,am,b,c,an,B,ao,C,o,ap,aq,D,j,ar,as int32
var p,E,F,G,H,at,au,av,aw,I,J,ax,q,K,ay,az int32
var L,aA,aB,aC,h,aD,N,aE,aF,aG,aH,aI,aJ,O,r,aK int32
var aL,P,aM,aN,aO,aP,aQ,aR,k,Q,aS,s,R,S,f,i int32
var t,aT,T,U,V,W,aU,aV,aW,aX,X,u,l,aY,aZ,a0 int32
var Y,v,w,Z,aa,a1,x,a2,a3,ab,a4,a5,a6,ac,a7,ad int32
var a8,ae,a9,ba,bb,n,bc,d,af,bd,be,ag,bf,bg,bh,bi int32
var e,y,z,bj,bk,ah,ai,bl,bm,A,bn,bo,aj,bp,bq,br int32
var g int32
_=as
ak=m.G0
al=m.G4
if ak-al<65536{goto m
}
am=m.G0
b=am-1104
m.G0=b
*_i32(a,uint32(l4))=0
c= *_i32(a,uint32(l1)+8)
an=int32(*_u8(a,uint32(c)+48))
B=1
ao=int32(uint32(an)>>(uint(B)%32))&B
*_u8(a,uint32(l5))=uint8(ao)
C=int32(*_u8(a,uint32(c)+48))
if C&2!=0{goto e
}
if C&1!=0{goto i
}
o= *_i32(a,uint32(c+16))
if o==0{goto n
}
ap= *_i32(a,uint32(o)+8)
aq= *_i32(a,uint32(o)+12)
D=base.B2i32(uint32(aq)<=uint32(ap))
o:if D==0{goto i
}
j= *_i32(a,uint32(l1)+8)
ar= *_i32(a,uint32(l1)+4)
as=base.B2i32(uint32(l3)<1024)
if uint32(l3)<1024{goto p
}
p=l2
q:E=65536
if uint32(E)<=uint32(l3){goto r
}
F=l3
s:if uint32(l3)<1024{goto t
}
G=F-12
u:H=Fn25027(m,l0,ar,p,G,b+60,b+59)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if H!=0{g=H
goto b
}
au=int32(*_u8(a,uint32(b)+59))
if au==1{goto v
}
w:I= *_i32(a,uint32(b)+60)
if I!=0{goto x
}
y:aJ=int32(*_u8(a,uint32(j)+48))
if aJ&1==0{goto i
}
O= *_i32(a,uint32(l1)+8)
r=0
*_i32(a,uint32(b)+1100)=r
aK= *_i32(a,uint32(l0)+1016)
if aK==r{goto z
}
k=O+16
Q=Fn24281(m,k,9836143,3,b+1096)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if Q!=0{goto A
}
s=b+48
R=0
S=16405
*_u16(a,uint32(s)+4)=uint16(R)
if l0==0{goto f
}
f= *_i32(a,uint32(l0)+20)
if f==0{goto f
}
i=int32(*_u16(a,uint32(f)+84))
if i==0{goto B
}
t=i<<1
C:aT=int32(*_u16(a,uint32(t+(f+84))))
if S==aT{goto f
}
T=t-2
if T!=0{t=T
goto C
}
if 14<uint32(i){goto f
}
U=i
D:V=1
*_u16(a,uint32(f+U<<(uint(V)%32))+86)=uint16(S)
*_i32(a,uint32(s))=f
W=i+V
*_u16(a,uint32(f)+84)=uint16(W)
*_u16(a,uint32(s)+4)=uint16(W)
f:aU= *_i32(a,uint32(l0)+1012)
aV= *_i32(a,uint32(l0)+1016)
aW=m.T0[aV].(func(*base.Module,int32,int32)int32)(m,b+1100,aU)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
X=b+48
u=int32(*_u16(a,uint32(X)+4))
if u==0{goto g
}
l= *_i32(a,uint32(X))
if l==0{goto g
}
aY= *_i32(a,uint32(l))
if aY!=764702{goto g
}
aZ=int32(*_u16(a,uint32(l)+84))
if uint32(aZ)<uint32(u){goto g
}
a0=u-1
*_u16(a,uint32(l)+84)=uint16(a0)
g:if aW==0{goto E
}
Fn24486(m,l0,8811841,0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
n=42
j:bc= *_i32(a,uint32(b)+1100)
d=n
af=bc
F:Fn25070(m,af)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=int32(*_u8(a,uint32(l0)+1075))
if be&64==0{e=d
goto c
}
ag= *_i32(a,uint32(l0)+2064)
if ag!=0{goto G
}
bh= *(*int32)(unsafe.Add(a,_consts[74]))
if bh<=0{e=d
goto c
}
H: *_i32(a,uint32(b))=d
Fn24495(m,l0,9102871,b)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
e=d
c:if e!=0{g=e
goto b
}
i:y=c+16
z= *_i32(a,uint32(y))
if z==0{goto I
}
bj= *_i32(a,uint32(z)+8)
bk= *_i32(a,uint32(z)+12)
ah=base.B2i32(uint32(bk)<=uint32(bj))
J:if ah!=0{goto e
}
ai=Fn24283(m,y,l2,l3,l4)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if ai!=0{g=ai
goto b
}
bm=int32(*_u8(a,uint32(c)+48))
if bm&1==0{goto e
}
A= *_i32(a,uint32(y))
if A==0{goto K
}
bn= *_i32(a,uint32(A)+8)
bo= *_i32(a,uint32(A)+12)
aj=base.B2i32(uint32(bo)<=uint32(bn))
L:if aj==0{goto e
}
bp=int32(*_u8(a,uint32(c)+48))
bq=bp|2
*_u8(a,uint32(c)+48)=uint8(bq)
br=1
*_u8(a,uint32(l5))=uint8(br)
e:g=0
b:m.G0=b+1104
return g
m:base.Wasm_trap_unreachable()
for{}
n:D=1
goto o
p:p=b- -64
goto q
r:F=E
goto s
t:G=1024
goto u
a:return 0
v:av=int32(*_u8(a,uint32(j)+48))
aw=av|1
*_u8(a,uint32(j)+48)=uint8(aw)
goto w
x: *_i64(a,uint32(b)+48)=0
*_i32(a,uint32(b)+32)=I
*_i32(a,uint32(b)+55)=0
J=Fn24725(m,b+48,11,9834472,b+32)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if J<=0{goto M
}
q=j+16
K=Fn24281(m,q,b+48,J,b+1100)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if K!=0{h=K
goto l
}
az= *_i32(a,uint32(b)+60)
L=Fn24281(m,q,p,az,b+1100)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if L!=0{h=L
goto l
}
aB=Fn24281(m,q,9836296,2,b+1100)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
h=aB
l:if l0==0{goto d
}
aD=int32(*_u8(a,uint32(l0)+1075))
if aD&64==0{goto d
}
N= *_i32(a,uint32(l0)+2064)
if N!=0{goto N
}
aG= *(*int32)(unsafe.Add(a,_consts[74]))
if aG<=0{goto d
}
O:aH= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+16)=aH
*_i32(a,uint32(b)+20)=h
Fn24495(m,l0,9102932,b+16)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
d:if h!=0{g=h
goto b
}
goto y
M:g=26
goto b
N:aE= *_i32(a,uint32(N)+4)
if aE<=0{goto d
}
aF= *(*int32)(unsafe.Add(a,_consts[74]))
if 0<aF{goto O
}
goto d
z:aL=int32(*_u8(a,uint32(l0)+1075))
if aL&64==0{goto h
}
P= *_i32(a,uint32(l0)+2064)
if P!=0{goto P
}
aO= *(*int32)(unsafe.Add(a,_consts[74]))
if aO<=0{goto h
}
Q:Fn24495(m,l0,8807182,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
h:aQ=Fn24281(m,O+16,9836288,5,b+1096)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
e=aQ
goto c
P:aM= *_i32(a,uint32(P)+4)
if aM<=0{goto h
}
aN= *(*int32)(unsafe.Add(a,_consts[74]))
if 0<aN{goto Q
}
goto h
A:d=Q
af=r
goto F
B:U=R
goto D
E:Y= *_i32(a,uint32(b)+1100)
if Y!=0{goto R
}
S:a9=Fn24281(m,k,9836296,2,b+1096)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
n=a9
goto j
R:v=Y
T:w= *_i32(a,uint32(v))
Z=58
aa=Fn37989(m,w,Z)
a=m.M
a1=int32(*_u8(a,uint32(aa)))
if a1==Z{goto U
}
x=0
V:if x!=0{goto W
}
X:a3=int32(*_u8(a,uint32(l0)+1075))
if a3&64==0{goto k
}
ab= *_i32(a,uint32(l0)+2064)
if ab!=0{goto Y
}
Z:Fn24489(m,l0,8663136,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
k:ae= *_i32(a,uint32(v)+4)
if ae!=0{v=ae
goto T
}
goto S
aa:a6=Fn37997(m,w)
a=m.M
ac=Fn24281(m,k,w,a6,b+1096)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if ac!=0{n=ac
goto j
}
ad=Fn24281(m,k,9836296,2,b+1096)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if ad!=0{n=ad
goto j
}
goto k
U:x=aa
goto V
W:a2=int32(*_u8(a,uint32(x)+1))
if a2==32{goto aa
}
goto X
Y:a4= *_i32(a,uint32(ab)+4)
if a4<=0{goto k
}
goto Z
G:bf= *_i32(a,uint32(ag)+4)
if bf<=0{e=d
goto c
}
bg= *(*int32)(unsafe.Add(a,_consts[74]))
if 0<bg{goto H
}
e=d
goto c
I:ah=1
goto J
K:aj=1
goto L
}
func Fn25246(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var an,g,ao,ap,w,x,j,y,z,k,aq,A,ar,as,B,l int32
var at,C,au,av,aw,D,n,E,o,c,p,F,G,ax,H,ay int32
var az,aA,aB,q,aC,b,aD,aE,I,d,r,J,aF,K,L,N int32
var O,aG,P,Q,R,s,S,aH,aI,T,aJ,h,aK,aL,aM,i int32
var t,aN,aO,U,aP,V,aQ,W,X,Y,u,e,aR,Z,aa,aS int32
var aT,ab,aU,aV,ac,aW,aX,ad,aY,ae,af,v,ag,aZ,ah,a0 int32
var ai,a1,a2,a3,a4,a5,a6,a7,a8,aj,ak,a9,ba,f,al,bb int32
var am,bc int32
an=m.G0
g=an-16
m.G0=g
if l1==0{goto j
}
ao=65
*_u8(a,uint32(l1)+34)=uint8(ao)
ap=l2&3
*_u8(a,uint32(l1)+35)=uint8(ap)
if l3==0{goto f
}
w= *_i32(a,uint32(l3))
if w==0{goto f
}
*_i32(a,uint32(l1))=w
*_i32(a,uint32(l3))=0
f:if l4==0{goto g
}
x= *_i32(a,uint32(l4))
if x==0{goto g
}
j=l1
k:y= *_i32(a,uint32(j))
if y!=0{j=y+28
goto k
}
*_i32(a,uint32(j))=x
*_i32(a,uint32(l4))=0
g:if l2&1==0{goto d
}
z= *_i32(a,uint32(l1))
if z==0{goto d
}
k=z
l:aq= *_i32(a,uint32(k)+4)
if aq!=1{goto m
}
ar=int32(*_u8(a,uint32(l1)+36))
as=ar|1
*_u8(a,uint32(l1)+36)=uint8(as)
d:if l2&2==0{goto e
}
B= *_i32(a,uint32(l1))
if B==0{goto e
}
l=B
n:at= *_i32(a,uint32(l)+4)
if at!=2{goto o
}
au=int32(*_u8(a,uint32(l1)+36))
av=au|2
*_u8(a,uint32(l1)+36)=uint8(av)
e:aw=int32(*_u8(a,uint32(l0)+1077))
if aw&64==0{f=l1
goto b
}
D= *_i32(a,uint32(l1))
if D==0{f=l1
goto b
}
n= -1
E=D
o= -4
p:c=n+1
p=o+4
F= *_i32(a,uint32(E)+28)
if F!=0{n=c
E=F
o=p
goto p
}
if c==0{f=l1
goto b
}
G=n+2
ax=int32(*_u8(a,uint32(l0)+1075))
if ax&64==0{goto c
}
H= *_i32(a,uint32(l0)+2064)
if H!=0{goto q
}
aA= *(*int32)(unsafe.Add(a,_consts[75]))
if aA<=0{goto c
}
r: *_i32(a,uint32(g))=G
Fn24497(m,l0,8586799,g)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
c:q=o+8
aC= *(*int32)(unsafe.Add(a,_consts[76]))
b=m.T0[aC].(func(*base.Module,int32)int32)(m,q)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if b!=0{goto s
}
t:a7= *_i32(a,uint32(l1))
Fn24373(m,a7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
aj=0
ak=l1
u:a9= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[a9].(func(*base.Module,int32))(m,ak)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
f=aj
b:if l3==0{goto h
}
al= *_i32(a,uint32(l3))
if al==0{goto h
}
Fn24373(m,al)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(l3))=0
h:if l4==0{goto i
}
am= *_i32(a,uint32(l4))
if am==0{goto i
}
Fn24373(m,am)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(l4))=0
i:m.G0=g+16
return f
j:f=0
goto b
m:A= *_i32(a,uint32(k)+28)
if A!=0{k=A
goto l
}
goto d
o:C= *_i32(a,uint32(l)+28)
if C!=0{l=C
goto n
}
goto e
q:ay= *_i32(a,uint32(H)+4)
if ay<=0{goto c
}
az= *(*int32)(unsafe.Add(a,_consts[75]))
if 0<az{goto r
}
goto c
a:return 0
s:aE= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=aE
I=c&3
if 4<=uint32(c){goto v
}
Q=1
w:R=I
s=Q<<2+b-4
x:S=s+4
aH= *_i32(a,uint32(s))
aI= *_i32(a,uint32(aH)+28)
*_i32(a,uint32(S))=aI
T=R-1
if T!=0{R=T
s=S
goto x
}
y:aJ= *(*int32)(unsafe.Add(a,_consts[76]))
h=m.T0[aJ].(func(*base.Module,int32)int32)(m,q)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if h!=0{goto z
}
a5= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[a5].(func(*base.Module,int32))(m,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto t
v:d=b
r=0
A:J=4
aF= *_i32(a,uint32(d))
K= *_i32(a,uint32(aF)+28)
*_i32(a,uint32(d+J))=K
L= *_i32(a,uint32(K)+28)
*_i32(a,uint32(d+8))=L
N= *_i32(a,uint32(L)+28)
*_i32(a,uint32(d+12))=N
O=d+16
aG= *_i32(a,uint32(N)+28)
*_i32(a,uint32(O))=aG
P=r+J
if c&-4!=P{d=O
r=P
goto A
}
if I==0{goto y
}
Q=r+5
goto w
z:aL=Fn24955(m,l0,h,q)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{goto B
}
C:a3= *(*int32)(unsafe.Add(a,_consts[77]))
m.T0[a3].(func(*base.Module,int32))(m,h)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
aj=l1
ak=b
goto u
B:i=p
t=G
D:aN= *_i32(a,uint32(i+h))
aO=base.I32_rem_u_s(aN,t)
U=b+aO<<2
aP= *_i32(a,uint32(U))
V=i+b
aQ= *_i32(a,uint32(V))
*_i32(a,uint32(U))=aQ
*_i32(a,uint32(V))=aP
W=1
X=t-W
if W<X{i=i-4
t=X
goto D
}
Y=c&3
if 4<=uint32(c){goto E
}
af=1
F:v=af<<2+b-4
ag=Y
G:aZ= *_i32(a,uint32(v))
ah=v+4
a0= *_i32(a,uint32(ah))
*_i32(a,uint32(aZ)+28)=a0
ai=ag-1
if ai!=0{v=ah
ag=ai
goto G
}
H:a1= *_i32(a,uint32(b+p))
*_i32(a,uint32(a1)+28)=0
a2= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=a2
goto C
E:u=0
e=b
I:aR= *_i32(a,uint32(e))
Z=4
aa=e+Z
aS= *_i32(a,uint32(aa))
*_i32(a,uint32(aR)+28)=aS
aT= *_i32(a,uint32(aa))
ab=e+8
aU= *_i32(a,uint32(ab))
*_i32(a,uint32(aT)+28)=aU
aV= *_i32(a,uint32(ab))
ac=e+12
aW= *_i32(a,uint32(ac))
*_i32(a,uint32(aV)+28)=aW
aX= *_i32(a,uint32(ac))
ad=e+16
aY= *_i32(a,uint32(ad))
*_i32(a,uint32(aX)+28)=aY
ae=u+Z
if c&-4!=ae{u=ae
e=ad
goto I
}
if Y==0{goto H
}
af=u+5
goto F
}
func Fn25781(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var al,bE,N,bF,O,bG,p,am,bH,bI,u,v,an,ao,w,x int32
var y,ap,bJ,aq,bK,ar,bL,as,bM,q,at,au,P,Q,av,bN int32
var R,aw,ax,j,ay,z,c,az,aA,A,B,C,bO,aB,bP,aC int32
var bQ,aD,bR,D,aE,aF,aG,S,T,aH,bS,U,aI,aJ,e,V int32
var k,E,bT,bU,bV,bW,bX,aK,f,F,aL,bY,bZ,b0,b1,b2 int32
var r,aM,d,b3,W,g,b4,X,Y,aN,aO,aP,aQ,aR,b5,b6 int32
var aS,aT,G,aU,aV,b7,aW,aX,aY,b8,b9,aZ,a0,l,a1,Z int32
var ca,a2,a3,a4,cb,a5,a6,a7,cc,cd,ce,aa,h,b,i,cf int32
var ab,ac,ad,a8,a9,ba,bb,bc,cg,ch,bd,be,H,bf,bg,ci int32
var bh,bi,bj,cj,ck,bk,bl,n,bm,ae,cl,bn,bo,bp,cm,bq int32
var br,bs,cn,co,o,s,bt,t,af,bu,ag,bv,ah,ai,cp,bw int32
var bx,I,by,bz,J,K,L,bA,cq,bB,cr,bC,cs,bD,ct,aj int32
var ak int32
al= *_i32(a,uint32(l3)+8)
bE= *_i32(a,uint32(l3)+16)
N=bE+l4*3
bF=int32(*_u8(a,uint32(N+2)))
O=1
bG=int32(*_u16(a,uint32(al+bF<<(uint(O)%32))))
p=int32(*_u8(a,uint32(N+O)))
am= *_i32(a,uint32(l3)+4)
bH=int32(*_u8(a,uint32(N)))
bI=int32(*_u16(a,uint32(al+bH<<(uint(O)%32))))
u=am+bI
v=int32(*_u8(a,uint32(u)))
if v==0{goto j
}
an=v&3
ao=0
if 4<=uint32(v){goto k
}
at=ao
au=u
l:P=au+1
Q=at
av=an
m:bN=int32(*_u8(a,uint32(P)))
*_u8(a,uint32(l0+Q))=uint8(bN)
R=1
aw=Q+R
ax=av-R
if ax!=0{P=P+R
Q=aw
av=ax
goto m
}
j=aw
f:if uint32(p)<=9{goto n
}
if 8<uint32((p-12)&255){z=l1
c=l2
goto g
}
ay=p-11
z=l1+ay
c=l2-ay
g:if c<=0{e=j
goto h
}
az=c&3
aA=0
if 4<=uint32(c){goto o
}
aF=aA
aG=j
p:S=z+aF
T=aG
aH=az
q:bS=int32(*_u8(a,uint32(S)))
*_u8(a,uint32(l0+T))=uint8(bS)
U=1
aI=T+U
aJ=aH-U
if aJ!=0{S=S+U
T=aI
aH=aJ
goto q
}
e=aI
h:V=bG+am
switch p-10{case 0:goto r
case 1:goto s
default:case 11:goto t
case 12:goto u
}
a:t=int32(*_u8(a,uint32(V)))
if t==0{ak=e
goto i
}
af=t&3
if af==0{goto v
}
bu=af
ag=e
bv=V
w:ah=1
ai=bv+ah
cp=int32(*_u8(a,uint32(ai)))
*_u8(a,uint32(l0+ag))=uint8(cp)
bw=ag+ah
bx=bu-ah
if bx!=0{bu=bx
ag=bw
bv=ai
goto w
}
I=bw
by=t-af
bz=ai
x:if uint32(t)<4{ak=I
goto i
}
J=0
y:K=J+(l0+I)
L=J+bz
bA=1
cq=int32(*_u8(a,uint32(L+bA)))
*_u8(a,uint32(K))=uint8(cq)
bB=2
cr=int32(*_u8(a,uint32(L+bB)))
*_u8(a,uint32(K+bA))=uint8(cr)
bC=3
cs=int32(*_u8(a,uint32(L+bC)))
*_u8(a,uint32(K+bB))=uint8(cs)
bD=4
ct=int32(*_u8(a,uint32(L+bD)))
*_u8(a,uint32(K+bC))=uint8(ct)
aj=J+bD
if by!=aj{J=aj
goto y
}
ak=aj+I
i:return ak
j:j=0
goto f
k:w=ao
z:x=l0+w
y=w+u
ap=1
bJ=int32(*_u8(a,uint32(y+ap)))
*_u8(a,uint32(x))=uint8(bJ)
aq=2
bK=int32(*_u8(a,uint32(y+aq)))
*_u8(a,uint32(x+ap))=uint8(bK)
ar=3
bL=int32(*_u8(a,uint32(y+ar)))
*_u8(a,uint32(x+aq))=uint8(bL)
as=4
bM=int32(*_u8(a,uint32(y+as)))
*_u8(a,uint32(x+ar))=uint8(bM)
q=w+as
if v&252!=q{w=q
goto z
}
if an==0{j=q
goto f
}
at=q
au=q+u
goto l
n:z=l1
c=l2-p
goto g
o:A=aA
A:B=A+(l0+j)
C=z+A
bO=int32(*_u8(a,uint32(C)))
*_u8(a,uint32(B))=uint8(bO)
aB=1
bP=int32(*_u8(a,uint32(C+aB)))
*_u8(a,uint32(B+aB))=uint8(bP)
aC=2
bQ=int32(*_u8(a,uint32(C+aC)))
*_u8(a,uint32(B+aC))=uint8(bQ)
aD=3
bR=int32(*_u8(a,uint32(C+aD)))
*_u8(a,uint32(B+aD))=uint8(bR)
D=A+4
if c&2147483644!=D{A=D
goto A
}
aE=D+j
if az==0{e=aE
goto h
}
aF=D
aG=aE
goto p
u:if c<=0{goto a
}
ce= *_i32(a,uint32(l3)+20)
aa=int32(*_u16(a,uint32(ce+l4<<1)))
h=c
b=l0+(e-c)
B:i=int32(*_i8(a,uint32(b)))
if 0<=i{goto C
}
ab=1
if uint32(i)<4294967232{o=ab
goto c
}
ac=aa&32767-aa&32768+16777216
ad=i&255
if uint32(i)<=4294967263{goto D
}
if uint32(i)<=4294967279{goto E
}
if 4294967287<uint32(i){o=ab
goto c
}
if h<4{o=h
goto c
}
bk=18
bl=int32(*_u8(a,uint32(b)+3))
n=63
bm=ad<<(uint(bk)%32)&1835008+ac+bl&n
ae=192
cl=bm&n|bl&ae
*_u8(a,uint32(b)+3)=uint8(cl)
bn=int32(*_u8(a,uint32(b)+2))
bo=6
bp=bm+bn&n<<(uint(bo)%32)
cm=int32(uint32(bp)>>(uint(bo)%32))&n|bn&ae
*_u8(a,uint32(b)+2)=uint8(cm)
bq=int32(*_u8(a,uint32(b)+1))
br=12
bs=bp+bq&n<<(uint(br)%32)
cn=int32(uint32(bs)>>(uint(br)%32))&n|bq&ae
*_u8(a,uint32(b)+1)=uint8(cn)
co=int32(uint32(bs)>>(uint(bk)%32))&7|240
*_u8(a,uint32(b))=uint8(co)
o=4
c:s=o
d:bt=h-s
if 0<bt{h=bt
b=b+s
goto B
}
goto a
t:d=l0+(e-c)
b3= *_i32(a,uint32(l3)+20)
W=int32(*_u16(a,uint32(b3+l4<<1)))
g=int32(*_i8(a,uint32(d)))
if 0<=g{goto F
}
if uint32(g)<4294967232{goto b
}
X=W&32767-W&32768+16777216
Y=g&255
if uint32(g)<=4294967263{goto G
}
if uint32(g)<=4294967279{goto H
}
if 4294967287<uint32(g){goto b
}
if c<4{goto b
}
aZ=18
a0=int32(*_u8(a,uint32(d)+3))
l=63
a1=Y<<(uint(aZ)%32)&1835008+X+a0&l
Z=192
ca=a1&l|a0&Z
*_u8(a,uint32(d)+3)=uint8(ca)
a2=int32(*_u8(a,uint32(d)+2))
a3=6
a4=a1+a2&l<<(uint(a3)%32)
cb=int32(uint32(a4)>>(uint(a3)%32))&l|a2&Z
*_u8(a,uint32(d)+2)=uint8(cb)
a5=int32(*_u8(a,uint32(d)+1))
a6=12
a7=a4+a5&l<<(uint(a6)%32)
cc=int32(uint32(a7)>>(uint(a6)%32))&l|a5&Z
*_u8(a,uint32(d)+1)=uint8(cc)
cd=int32(uint32(a7)>>(uint(aZ)%32))&7|240
*_u8(a,uint32(d))=uint8(cd)
b:goto a
s:if c<=0{goto a
}
aK=c
f=l0+(e-c)
I:F=int32(*_u8(a,uint32(f)))
if uint32(F)<=191{goto J
}
if uint32(F)<=223{goto K
}
b1=int32(*_u8(a,uint32(f)+2))
b2=b1^5
*_u8(a,uint32(f)+2)=uint8(b2)
r=3
e:aM=aK-r
if 0<aM{aK=aM
f=f+r
goto I
}
goto a
r:k=l0+(e-c)
E=int32(*_u8(a,uint32(k)))
if uint32(E)<=191{goto L
}
if uint32(E)<=223{goto M
}
bW=int32(*_u8(a,uint32(k)+2))
bX=bW^5
*_u8(a,uint32(k)+2)=uint8(bX)
goto a
L:if 25<uint32((E-97)&255){goto a
}
bT=E&95
*_u8(a,uint32(k))=uint8(bT)
goto a
M:bU=int32(*_u8(a,uint32(k)+1))
bV=bU^32
*_u8(a,uint32(k)+1)=uint8(bV)
goto a
J:aL=1
if 25<uint32((F-97)&255){r=aL
goto e
}
bY=F&95
*_u8(a,uint32(f))=uint8(bY)
r=aL
goto e
K:bZ=int32(*_u8(a,uint32(f)+1))
b0=bZ^32
*_u8(a,uint32(f)+1)=uint8(b0)
r=2
goto e
F:b4=(W+g)&127
*_u8(a,uint32(d))=uint8(b4)
goto b
G:if c<2{goto b
}
aN=6
aO=int32(*_u8(a,uint32(d)+1))
aP=63
aQ=Y<<(uint(aN)%32)&1984|aO&aP+X
aR=192
b5=aQ&aP|aO&aR
*_u8(a,uint32(d)+1)=uint8(b5)
b6=int32(uint32(aQ)>>(uint(aN)%32))&31|aR
*_u8(a,uint32(d))=uint8(b6)
goto b
H:if c<3{goto b
}
aS=12
aT=int32(*_u8(a,uint32(d)+2))
G=63
aU=Y<<(uint(aS)%32)&61440+X+aT&G
aV=192
b7=aU&G|aT&aV
*_u8(a,uint32(d)+2)=uint8(b7)
aW=int32(*_u8(a,uint32(d)+1))
aX=6
aY=aU+aW&G<<(uint(aX)%32)
b8=int32(uint32(aY)>>(uint(aX)%32))&G|aW&aV
*_u8(a,uint32(d)+1)=uint8(b8)
b9=int32(uint32(aY)>>(uint(aS)%32))&15|224
*_u8(a,uint32(d))=uint8(b9)
goto b
C:cf=(aa+i)&127
*_u8(a,uint32(b))=uint8(cf)
s=1
goto d
D:if h<2{o=ab
goto c
}
a8=6
a9=int32(*_u8(a,uint32(b)+1))
ba=63
bb=ad<<(uint(a8)%32)&1984|a9&ba+ac
bc=192
cg=bb&ba|a9&bc
*_u8(a,uint32(b)+1)=uint8(cg)
ch=int32(uint32(bb)>>(uint(a8)%32))&31|bc
*_u8(a,uint32(b))=uint8(ch)
s=2
goto d
E:if h<3{o=h
goto c
}
bd=12
be=int32(*_u8(a,uint32(b)+2))
H=63
bf=ad<<(uint(bd)%32)&61440+ac+be&H
bg=192
ci=bf&H|be&bg
*_u8(a,uint32(b)+2)=uint8(ci)
bh=int32(*_u8(a,uint32(b)+1))
bi=6
bj=bf+bh&H<<(uint(bi)%32)
cj=int32(uint32(bj)>>(uint(bi)%32))&H|bh&bg
*_u8(a,uint32(b)+1)=uint8(cj)
ck=int32(uint32(bj)>>(uint(bd)%32))&15|224
*_u8(a,uint32(b))=uint8(ck)
s=3
goto d
v:I=e
by=t
bz=V
goto x
}
func Fn26920(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,b,c,w,as,S,at,au,av,aw,x,T,U,ax,V,ay int32
var W,X,g,h,n,i,f,e,j,y,z,A,az,B,aA,aB int32
var aC,aD,aE,Y,aF,Z,aa,o,ab,aG,aH,aI,aJ,aK,aL,aM int32
var aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,ac int32
var a2,a3,a4,a5,ad,ae,af,C,ag,a6,a7,a8,a9,ah,p,D int32
var ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp int32
var bq,br,ai,q,aj,ak,al,am,bs,E,F,G,H,I,J,K int32
var bt,r,L,N,O,an,s,bu,bv,bw,bx,by,bz,bA,bB,ao int32
var t,k,u,ap,P,aq,bC,ar,bD,Q,R,d int32
var v int64
_,_,_,_,_,_,_,_,_,_=aB,aG,aW,aY,a0,be,bi,bk,bm,bq
l=0
b=m.G0
c=b+ -64
m.G0=c
if l1==l{goto k
}
w=0
*_i32(a,uint32(l2)+8)=w
v=0
*_i64(a,uint32(l2))=v
*_i64(a,uint32(c)+56)=v
*_i64(a,uint32(c)+48)=v
*_i64(a,uint32(c)+40)=v
*_i32(a,uint32(c)+36)=w
*_i32(a,uint32(c)+32)=w
as= *_i32(a,uint32(l2)+20)
S=Fn26915(m,l0,l1,as,b+-24,b+-28,b+-32)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if S!=0{d=S
goto b
}
au=int32(*_u8(a,uint32(c)+44))
if au==2{goto l
}
W=l0
X=l1
m:g=l2+16
h=l2+12
n=W
i=X
f=l
e=l
j=l
n:y=7
z= *_i32(a,uint32(c)+32)
A=i-z
az= *_i32(a,uint32(c)+36)
if uint32(A)<uint32(az){d=y
goto b
}
B=n+z
aA=int32(*_u8(a,uint32(c)+44))
switch aA-1{case 0:goto o
default:t=f
k=e
u=j
case 2,5:goto p
}
c:ap= *_i32(a,uint32(c)+36)
P=A-ap
if P==0{Q=k
goto d
}
aq=ap+B
bC= *_i32(a,uint32(l2)+20)
ar=Fn26915(m,aq,P,bC,b+-24,b+-28,b+-32)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if ar==0{n=aq
i=P
f=t
e=k
j=u
goto n
}
d=ar
b:m.G0=c- -64
return d
k:d=8
goto b
a:return 0
l:av= *_i32(a,uint32(c)+36)
aw= *_i32(a,uint32(c)+32)
x=av+aw
if uint32(l1)<uint32(x){d=7
goto b
}
T=l0+x
U=l1-x
ax= *_i32(a,uint32(l2)+20)
V=Fn26915(m,T,U,ax,b+-24,b+-28,b+-32)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if V!=0{d=V
goto b
}
W=T
X=U
goto m
q:R=0
if l3==R{d=R
goto b
}
*_i32(a,uint32(l3))=Q
d=R
goto b
d:goto q
e:aj=0
ak=8
if h==aj{s=ak
goto f
}
if g==0{s=ak
goto f
}
if q==0{goto r
}
am=0
*_i32(a,uint32(h))=am
*_i32(a,uint32(g))=am
bs= *_i32(a,uint32(h))
F=4
H=aj
J=bs
E=F
G=H
I=J
s:if E!=0{goto t
}
*_i32(a,uint32(h))=I
bt= *_i32(a,uint32(g))
L=0
O=bt
r=L
N=O
u:if base.B2i32(r==8)==0{goto v
}
*_i32(a,uint32(g))=N
w:s=0
f:if s!=0{d=s
goto b
}
bu=Fn26910(m,b+-52,4)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=Fn26910(m,b+-52,4)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by=Fn26910(m,b+-52,bu+1)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA=Fn26910(m,b+-52,bw+1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
ao=1
*_i32(a,uint32(l2))=by+ao
*_i32(a,uint32(l2)+4)=bA+ao
t=1
k=e
u=Y
goto c
g:a6=Fn26909(m,b+-52)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8=Fn26910(m,b+-52,5)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ah=0
p=ah
D=ah
x:if p==a8&255+1{q=D
goto e
}
ba=Fn26910(m,b+-52,12)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc=Fn26910(m,b+-52,5)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if 8<=bc{goto y
}
z:if ag!=0{goto h
}
bg=Fn26909(m,b+-52)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg&255==0{goto h
}
bi=Fn26910(m,b+-52,C)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=Fn26910(m,b+-52,C)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm=Fn26909(m,b+-52)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
h:if a6&255==0{goto i
}
bo=Fn26909(m,b+-52)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo&255==0{goto i
}
bq=Fn26910(m,b+-52,4)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
i:if p!=0{goto A
}
ai=ba
B:p=p+1
D=ai
goto x
j:af=1
C=af
ag=af
goto g
p:if j&255!=0{goto C
}
ac=0
D:if ac==0{goto E
}
F: *_i32(a,uint32(l2)+8)=1
Q=e
goto d
o:if uint32(A)<2{d=y
goto b
}
*_i32(a,uint32(c)+28)=0
*_i64(a,uint32(c)+20)=0
*_i32(a,uint32(c)+12)=B
*_i32(a,uint32(c)+16)=n+i
aB=Fn27073(m,b+-52)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn26909(m,b+-52)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Y=Fn26909(m,b+-52)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Z=255
aa=Y&Z
o=5
if aa!=0{goto G
}
ab=1
H:if ab==0{d=o
goto b
}
if aa!=0{goto I
}
aI=Fn26909(m,b+-52)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI&255==0{goto j
}
aK=Fn26910(m,b+-52,32)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=Fn26910(m,b+-52,32)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aK==0{d=o
goto b
}
if aM==0{d=o
goto b
}
aO=Fn26909(m,b+-52)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO&255!=0{goto J
}
K:aS=Fn26909(m,b+-52)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS&255==0{goto j
}
aU=Fn26910(m,b+-52,5)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=Fn26910(m,b+-52,32)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY=Fn26910(m,b+-52,5)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=Fn26910(m,b+-52,5)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
C=aU+1
ag=0
goto g
G:ab=aD&Z
goto H
I:aG=Fn26910(m,b+-52,5)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
q=0
goto e
J:aQ=Fn26912(m,b+-52)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ== -1{d=o
goto b
}
goto K
C:ac=f
goto D
E:if i==z{d=y
goto b
}
*_i32(a,uint32(c)+28)=0
*_i64(a,uint32(c)+20)=0
*_i32(a,uint32(c)+12)=B
*_i32(a,uint32(c)+16)=n+i
a2=Fn26909(m,b+-52)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=0{t=f
k=e
u=j
goto c
}
a4=Fn26910(m,b+-52,2)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
ad=a4&255
if ad!=0{goto L
}
if f==0{Q=e
goto d
}
goto F
L:if ad==2{goto M
}
ae=e
N:t=f
k=ae
u=j
goto c
M:ae=1
goto N
y:be=Fn26909(m,b+-52)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto z
A:ai=D
goto B
r:al=1
*_i32(a,uint32(g))=al
*_i32(a,uint32(h))=al
goto w
t:K=1
F=E-K
H=G+K
J=I+int32(uint32(q)>>(uint(G|8)%32))&K
E=F
G=H
I=J
goto s
v:an=1
L=r+an
O=N+int32(uint32(q)>>(uint(r)%32))&an
r=L
N=O
goto u
}
func Fn27462(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ao,c,A,B,ap,aq,C,D,ar,as,at,l,g,E,n,h int32
var au,av,F,aw,G,H,o,I,d,ax,J,ay,az,aA,K,aB int32
var p,L,q,i,aC,aD,N,aE,O,P,r,Q,s,t,R,S int32
var aF,T,U,aG,aH,aI,aJ,aK,V,u,aL,aM,aN,f,aO,aP int32
var aQ,W,X,aR,b,Y,aS,aT,aU,Z,v,aV,aW,aa,aX,aY int32
var aZ,ab,ac,ad,j,w,x,ae,a0,af,y,a1,a2,ag,ah,ai int32
var aj,a3,a4,z,a5 int32
var k,a6,ak,al,a7,e,am,an int64
ao=m.G0
c=ao-16
m.G0=c
A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(A)+uint32(_consts[78]))
ap=base.I32_div_s(B,int32(100))
aq=int32(*_u8(a,uint32(l0)+uint32(_consts[79])))
C= *_i32(a,uint32(A+aq<<2)+1008)
D= *_i32(a,uint32(l0)+uint32(_consts[80]))
ar=int32(*_u8(a,uint32(l0)+uint32(_consts[81])))
as= *_i32(a,uint32(l0)+uint32(_consts[82]))
if as!=0{goto g
}
l=D
h:g=l0+253536
E=0
if E<l{goto i
}
n=E
j:if 255<=n{goto k
}
h=n
l:au=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
if au==0{d=h
goto d
}
av=int32(*_u8(a,uint32(g+l2&255<<2)+132))
if av&1==0{d=h
goto d
}
F=4
aw=int32(*_i16(a,uint32(g+l2<<(uint(F)%32)+F)))
G=h+aw
H=0
if H<G{goto m
}
o=H
n:if 255<=o{goto o
}
I=o
p:d=I
d:ax= *_i32(a,uint32(l0)+uint32(_consts[85]))
if ax!=0{goto q
}
az= *_i32(a,uint32(l0)+uint32(_consts[87]))
if az==0{t=d
goto r
}
aA= *_i32(a,uint32(l0)+uint32(_consts[80]))
K=aA
s:aB= *_i32(a,uint32(l1)+uint32(_consts[86]))
p=K+aB
t:L=0
if L<p{goto u
}
q=L
v:if 255<=q{goto w
}
i=q
x:aC=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
if aC==0{s=i
goto e
}
aD=int32(*_u8(a,uint32(g+l2&255<<2)+132))
if aD&1==0{s=i
goto e
}
N=4
aE=int32(*_i16(a,uint32(g+l2<<(uint(N)%32)+N)))
O=i+aE
P=0
if P<O{goto y
}
r=P
z:if 255<=r{goto A
}
Q=r
B:s=Q
e:t=s
r:if 1599<B{goto C
}
R=ap
D:if C<6{goto E
}
S=6
F:aF= *_i32(a,uint32(l0)+uint32(_consts[88]))
T=1
U= *_i32(a,uint32(l0))
aG=int32(*_u8(a,uint32(l0)+uint32(_consts[79])))
aH=int32(*_u8(a,uint32(U+aG)+256))
aI= *_i32(a,uint32(l0)+uint32(_consts[89]))
aJ= *_i32(a,uint32(l0)+uint32(_consts[90]))
aK= *_i32(a,uint32(aJ)+72)
V= *_i32(a,uint32(l0)+uint32(_consts[91]))
if uint32(T)<uint32(V){f=T
goto a
}
u=0
if V!=0{f=u
goto a
}
aL=int32(*_u8(a,uint32(l0)+uint32(_consts[92])))
if aL!=0{f=u
goto a
}
aM= *_i32(a,uint32(U)+uint32(_consts[93]))
if aM==0{f=u
goto a
}
aN=int32(*_u8(a,uint32(l0)+uint32(_consts[94])))
f=base.B2i32(aN!=1)
a:aO= *_i32(a,uint32(l0)+uint32(_consts[95]))
aP=int32(*_u8(a,uint32(l0)+uint32(_consts[94])))
aQ=Fn29522(m,aK,aH,aF+t,aO,aP)
a=m.M
k=base.I64_extend_i32_s(aQ)
if ar==0{e=k
goto b
}
if aI!=0{e=k
goto b
}
if f==0{e=k
goto b
}
W=2
a6=int64(*_i32(a,uint32(S<<(uint(W)%32))+uint32(_consts[96])))
ak=7
al=a6*k>>(uint(ak)%64)
a7=int64(*_i32(a,uint32(R<<(uint(W)%32))+uint32(_consts[97])))
e=al*a7>>(uint(ak)%64)+al
b:am=2147483647
if am<=e{goto G
}
an=e
H:if e<=0{goto I
}
X=base.I32_wrap_i64(an)
J:if l3==0{goto K
}
L: *_i32(a,uint32(l1)+uint32(_consts[98]))=0
*_i32(a,uint32(l1)+uint32(_consts[99]))=d
b=l0+d<<4
*_i32(a,uint32(l1)+52)=b+16
*_i32(a,uint32(l1)+64)=b+8208
*_i32(a,uint32(l1)+60)=b+4112
*_i32(a,uint32(l1)+48)=b+28688
*_i32(a,uint32(l1)+44)=b+16400
*_i32(a,uint32(l1)+124)=b+40976
*_i32(a,uint32(l1)+68)=b+73744
*_i32(a,uint32(l1)+56)=b+12304
*_i32(a,uint32(l1)+136)=b+57360
*_i32(a,uint32(l1)+132)=b+49168
*_i32(a,uint32(l1)+120)=b+32784
*_i32(a,uint32(l1)+116)=b+20496
*_i32(a,uint32(l1)+196)=b+45072
*_i32(a,uint32(l1)+140)=b+77840
*_i32(a,uint32(l1)+128)=b+65552
*_i32(a,uint32(l1)+208)=b+61456
*_i32(a,uint32(l1)+204)=b+53264
*_i32(a,uint32(l1)+192)=b+36880
*_i32(a,uint32(l1)+188)=b+24592
*_i32(a,uint32(l1)+212)=b+81936
*_i32(a,uint32(l1)+200)=b+69648
M:Y=l1+224
aS= *_i32(a,uint32(l1)+uint32(_consts[100]))
if aS==l2{goto N
}
O:v=15
aV=int32(*_u8(a,uint32(l0)+uint32(_consts[101])))
if aV==1{goto P
}
aa=0
Q:if aa!=0{goto R
}
ab=v
ac=v
ad=v
S: *_i32(a,uint32(c)+12)=ad
*_i32(a,uint32(c)+8)=ab
*_i32(a,uint32(c)+4)=ac
j= -4008
w=l0+248048
x=c+4
T:if j==0{goto f
}
ae=j+(l1+l2*76)
a0= *_i32(a,uint32(x))
af=w+a0*228
y=76
base.MemoryCopy(m,ae+4976,af,y)
base.MemoryCopy(m,ae+4368,af-3648,y)
j=j+1336
w=w+y
x=x+4
goto T
g:at= *_i32(a,uint32(l1)+uint32(_consts[83]))
l=at+D
goto h
i:n=l
goto j
k:h=255
goto l
m:o=G
goto n
o:I=255
goto p
q:J= *_i32(a,uint32(l0)+uint32(_consts[80]))
ay= *_i32(a,uint32(l0)+uint32(_consts[82]))
if ay!=0{K=J
goto s
}
p=J
goto t
u:q=p
goto v
w:i=255
goto x
y:r=O
goto z
A:Q=255
goto B
C:R=15
goto D
E:S=C
goto F
G:an=am
goto H
I:X=1
goto J
K:aR= *_i32(a,uint32(l1)+uint32(_consts[99]))
if aR==d{goto M
}
goto L
f:a1=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
if a1!=0{goto U
}
ag=0
V: *_i32(a,uint32(l1)+uint32(_consts[98]))=ag
ah=1
ai=X>>6
if ai<=ah{goto W
}
aj=ai
X: *_i32(a,uint32(l1)+uint32(_consts[102]))=aj
a3= *_i32(a,uint32(l0)+uint32(_consts[90]))
a4= *_i32(a,uint32(a3)+72)
switch a4-8{case 0:z=28235152
goto c
default:case 2:goto Y
case 4:goto Z
}
aa: *_i32(a,uint32(l1)+uint32(_consts[100]))=l2
m.G0=c+16
return
N:aT=int32(*_u8(a,uint32(l0)+uint32(_consts[101])))
if aT==1{goto ab
}
Z=0
ac:if Z==0{goto f
}
goto O
ab:aU= *_i32(a,uint32(Y+l2<<2)+uint32(_consts[103]))
Z=base.B2i32(aU==0)
goto ac
P:aW= *_i32(a,uint32(Y+l2<<2)+uint32(_consts[103]))
aa=base.B2i32(aW==0)
goto Q
R:aX= *_i32(a,uint32(l0)+uint32(_consts[104]))
aY= *_i32(a,uint32(l0)+uint32(_consts[105]))
aZ= *_i32(a,uint32(l0)+uint32(_consts[106]))
ab=aX
ac=aY
ad=aZ
goto S
U:a2= *_i32(a,uint32(l0+l2&255<<2)+uint32(_consts[107]))
ag=int32(uint32(a2)>>6)&1
goto V
W:aj=ah
goto X
c:a5= *_i32(a,uint32(z+t<<2))
*_i32(a,uint32(l1)+uint32(_consts[108]))=a5
goto aa
Z:z=28237200
goto c
Y:z=28236176
goto c
}
func Fn29209(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32){a:=m.M
var ay,az,aA,b,i,E,c,d,F,aB,G,n,y,aC,z,aD int32
var aE,aF,aG,aH,aI,aJ,H,I,aK,J,aL,o,aM,aN,aO,K int32
var L,N,aP,O,P,Q,R,S,aQ,p,A,T,aR,U,aS,aT int32
var q,aU,r,e,V,s,aV,aW,B,aX,aY,aZ,a0,a1,W,a2 int32
var X,a3,a4,a5,a6,Y,Z,a7,aa,a8,a9,ba,t,ab,j,ac int32
var k,ad,u,f,g,bb,bc,ae,bd,be,bf,bg,bh,bi,bj,af int32
var bk,l,bl,bm,ag,bn,bo,bp,bq,br,bs,bt,bu,v,bv,bw int32
var C,bx,by,bz,ah,bA,D,bB,ai,bC,w,aj,bD,bE,bF,bG int32
var bH,ak,al,bI,x,am,an,ao,ap,bJ,aq,bK,bL,ar,bM,as int32
var at,bN,au,bO,bP,bQ,h,av,bR,bS,bT,bU,bV,bW,bX,aw int32
var bY,bZ,b0,ax,b1,b2,b3,b4 int32
ay=m.G0
az=m.G4
if ay-az<65536{goto e
}
aA=m.G0
b=aA-80
m.G0=b
if l13<l15{goto f
}
i=l13
g:E=l6-1
c=l5
d=l15
h:F=l6-c
aB= *_i32(a,uint32(l2)+2756)
if base.B2i32(2<F)&base.B2i32(d<=aB)==0{goto i
}
r=2
e=base.I32_div_s(c+E,r)
V=e-c
s=0
aV= *_i32(a,uint32(l8))
aW=6
*_u8(a,uint32(l2+aV))=uint8(aW)
B=l2+250
aX= *_i32(a,uint32(l8))
*_u8(a,uint32(B+aX))=uint8(V)
aY= *_i32(a,uint32(l8))
aZ= *_i32(a,uint32(l7))
*_u8(a,uint32(l2+aY+500))=uint8(aZ)
a0= *_i32(a,uint32(l8))
*_i32(a,uint32(l2+752+a0<<(uint(r)%32)))=d
a1= *_i32(a,uint32(l8))
W=1
*_u8(a,uint32(l2+a1)+uint32(_consts[109]))=uint8(W)
a2= *_i32(a,uint32(l8))
*_u8(a,uint32(l2+a2)+uint32(_consts[110]))=uint8(W)
X= *_i32(a,uint32(l8))
a3= *_i32(a,uint32(l14))
a4=int32(*_u8(a,uint32(X+B)))
*_i32(a,uint32(l2+7268+X<<(uint(r)%32)))=a3+a4
a5=Fn29419(m,l0,l1,l3,l4,e,l6-e,V,s,s,s,l16)
a=m.M
a6= *_i32(a,uint32(l8))
*_i32(a,uint32(l2+a6<<(uint(r)%32)+1752))=a5
if l11==s{goto a
}
Y= *_i32(a,uint32(l9))
if Y<2{goto a
}
if l10<Y{goto a
}
Z= *_i32(a,uint32(l8))
a7=int32(*_u8(a,uint32(B+Z)))
if uint32(a7)<=6{goto j
}
k: *_i32(a,uint32(l9))=1
a:a8= *_i32(a,uint32(l7))
a9= *_i32(a,uint32(l8))
Fn29211(m,l2,l12,a8,a9)
a=m.M
ba= *_i32(a,uint32(l8))
*_i32(a,uint32(l8))=ba+1
t=e+1
if d!=i{goto l
}
ab=2
j=base.I32_div_s(l6+t,ab)
*_i32(a,uint32(b)+76)=j-c
ac=1
k=base.I32_div_s(c+e-ac,ab)
ad=k-c
*_i32(a,uint32(b)+72)=ad
*_i32(a,uint32(b)+68)=j
*_i32(a,uint32(b)+64)=k
*_i32(a,uint32(b)+60)=l6-j
*_i32(a,uint32(b)+56)=e-k
*_i32(a,uint32(b)+52)=j-t
*_i32(a,uint32(b)+48)=ad
u=i+ac
f=0
m:if f==8{goto n
}
br= *_i32(a,uint32(b+72+f))
bs= *_i32(a,uint32(b- -64+f))
bt= *_i32(a,uint32(b+56+f))
bu= *_i32(a,uint32(b+48+f))
v=0
bv= *_i32(a,uint32(l8))
bw=6
*_u8(a,uint32(l2+bv))=uint8(bw)
C=l2+250
bx= *_i32(a,uint32(l8))
*_u8(a,uint32(C+bx))=uint8(br)
by= *_i32(a,uint32(l8))
bz= *_i32(a,uint32(l7))
*_u8(a,uint32(l2+by+500))=uint8(bz)
ah=l2+752
bA= *_i32(a,uint32(l8))
D=2
*_i32(a,uint32(ah+bA<<(uint(D)%32)))=u
bB= *_i32(a,uint32(l8))
ai=1
*_u8(a,uint32(l2+bB)+uint32(_consts[109]))=uint8(ai)
bC= *_i32(a,uint32(l8))
*_u8(a,uint32(l2+bC)+uint32(_consts[110]))=uint8(ai)
w=l2+7268
aj= *_i32(a,uint32(l8))
bD= *_i32(a,uint32(l14))
bE=int32(*_u8(a,uint32(aj+C)))
*_i32(a,uint32(w+aj<<(uint(D)%32)))=bD+bE
bF=Fn29419(m,l0,l1,l3,l4,bs,bt,bu,v,v,v,l16)
a=m.M
bG= *_i32(a,uint32(l8))
*_i32(a,uint32(l2+bG<<(uint(D)%32)+1752))=bF
if l11==v{goto b
}
if l13==2147483647{goto c
}
bH= *_i32(a,uint32(l8))
ak=bH<<2
al=l2+ak
bI= *_i32(a,uint32(ak+ah-4))
if u!=bI{goto o
}
x=2
*_i32(a,uint32(al)+uint32(_consts[111]))=x
am=l2+13768
an= *_i32(a,uint32(l8))
ao=5
ap=4
bJ= *_i32(a,uint32(w+an<<(uint(x)%32)-ap))
*_i32(a,uint32(am+an<<(uint(ao)%32)))=bJ
aq= *_i32(a,uint32(l8))
bK= *_i32(a,uint32(w+aq<<(uint(x)%32)-8))
*_i32(a,uint32(am+aq<<(uint(ao)%32))+4)=bK
bL= *_i32(a,uint32(l8))
ar=bL<<(uint(x)%32)
bM= *_i32(a,uint32(ar+w-ap))
*_i32(a,uint32(l2+ar)+uint32(_consts[112]))=bM
c:as= *_i32(a,uint32(l9))
if as<2{goto b
}
if l10<as{goto b
}
at= *_i32(a,uint32(l8))
bN=int32(*_u8(a,uint32(C+at)))
if uint32(bN)<=6{goto p
}
q: *_i32(a,uint32(l9))=1
b:bO= *_i32(a,uint32(l7))
bP= *_i32(a,uint32(l8))
Fn29211(m,l2,l12,bO,bP)
a=m.M
bQ= *_i32(a,uint32(l8))
*_i32(a,uint32(l8))=bQ+1
f=f+4
goto m
e:base.Wasm_trap_unreachable()
for{}
f:i=l15
goto g
l:h=1
av=d+h
Fn29209(m,l0,l1,l2,l3,l4,c,e,l7,l8,l9,l10,l11,l12,l13,l14,av,l16)
a=m.M
bR= *_i32(a,uint32(l8))
bS=5
*_u8(a,uint32(l2+bR))=uint8(bS)
bT= *_i32(a,uint32(l8))
bU=0
*_u8(a,uint32(l2+bT+250))=uint8(bU)
bV= *_i32(a,uint32(l8))
bW= *_i32(a,uint32(l7))
*_u8(a,uint32(l2+bV+500))=uint8(bW)
bX= *_i32(a,uint32(l8))
aw=2
*_i32(a,uint32(l2+bX<<(uint(aw)%32)+752))=d
bY= *_i32(a,uint32(l8))
*_u8(a,uint32(l2+bY)+uint32(_consts[109]))=uint8(h)
bZ= *_i32(a,uint32(l8))
*_u8(a,uint32(l2+bZ)+uint32(_consts[110]))=uint8(h)
b0= *_i32(a,uint32(l8))
ax= *_i32(a,uint32(l14))
*_i32(a,uint32(l2+b0<<(uint(aw)%32))+uint32(_consts[113]))=ax
*_i32(a,uint32(l14))=ax+h
b1= *_i32(a,uint32(l7))
b2= *_i32(a,uint32(l8))
Fn29211(m,l2,l12,b1,b2)
a=m.M
b3= *_i32(a,uint32(l8))
*_i32(a,uint32(l8))=b3+h
b4= *_i32(a,uint32(l7))
*_i32(a,uint32(l7))=b4+h
c=t
d=av
goto h
d:m.G0=b+80
return
i:if l6<c{goto r
}
G=l6
s:n=c
y=F
t:if n==G{goto d
}
aC= *_i32(a,uint32(l8))
z=1
*_u8(a,uint32(l2+aC))=uint8(z)
aD= *_i32(a,uint32(l8))
aE=0
*_u8(a,uint32(l2+250+aD))=uint8(aE)
aF= *_i32(a,uint32(l8))
aG= *_i32(a,uint32(l7))
*_u8(a,uint32(l2+500+aF))=uint8(aG)
aH= *_i32(a,uint32(l8))
*_i32(a,uint32(l2+752+aH<<2))=6
aI= *_i32(a,uint32(l8))
*_u8(a,uint32(l2+5760+aI))=uint8(z)
aJ= *_i32(a,uint32(l8))
*_u8(a,uint32(l2+6010+aJ))=uint8(z)
H= *_i32(a,uint32(l2)+2752)
if d<H{goto u
}
I=d
v: *_i32(a,uint32(l2)+2752)=I
aK= *_i32(a,uint32(l8))
J=2
aL= *_i32(a,uint32(l14))
*_i32(a,uint32(l2+7268+aK<<(uint(J)%32)))=aL
o=0
aM=Fn29419(m,l0,l1,l3,l4,n,y,o,o,o,o,l16)
a=m.M
aN= *_i32(a,uint32(l8))
*_i32(a,uint32(l2+1752+aN<<(uint(J)%32)))=aM
aO= *_i32(a,uint32(l14))
*_i32(a,uint32(l14))=aO+1
K= *_i32(a,uint32(l8))
if l11!=0{goto w
}
p=K
x:A= *_i32(a,uint32(l7))
T= *_i32(a,uint32(l2+p<<2)+uint32(_consts[111]))
if 0<T{goto y
}
z:aT= *_i32(a,uint32(l8))
q=1
*_i32(a,uint32(l8))=aT+q
aU= *_i32(a,uint32(l7))
*_i32(a,uint32(l7))=aU+q
n=n+q
y=y-q
goto t
r:G=c
goto s
u:I=H
goto v
w:L=2
N=1
aP= *_i32(a,uint32(l9))
if N<aP{goto A
}
O=N
B: *_i32(a,uint32(l2+12268+K<<(uint(L)%32)))=O
P=1
Q= *_i32(a,uint32(l9))
if l10<=Q{goto C
}
R=Q+P
D: *_i32(a,uint32(l9))=R
S= *_i32(a,uint32(l8))
aQ=1
*_u8(a,uint32(l2+13268+S))=uint8(aQ)
p=S
goto x
A:O=L
goto B
C:R=P
goto D
y:if T!=1{goto E
}
*_i32(a,uint32(l12))=A
U=A
F:aS=int32(*_u8(a,uint32(l2+p+250)))
*_i32(a,uint32(l2+p<<2)+uint32(_consts[114]))=A+aS-U
goto z
E:aR= *_i32(a,uint32(l12))
U=aR
goto F
j:aa=2
*_i32(a,uint32(l2+Z<<(uint(aa)%32))+uint32(_consts[111]))=aa
goto k
n: *_i32(a,uint32(b)+44)=E
*_i32(a,uint32(b)+40)=t
*_i32(a,uint32(b)+32)=c
*_i32(a,uint32(b)+36)=k+1
*_i32(a,uint32(b)+28)=l6
*_i32(a,uint32(b)+24)=j
*_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)=k
*_i32(a,uint32(b)+12)= -1
*_i32(a,uint32(b)+8)=u
*_i32(a,uint32(b))=u
*_i32(a,uint32(b)+4)=i
g=0
G:if g==16{goto d
}
bb= *_i32(a,uint32(b+32+g))
bc= *_i32(a,uint32(b+16+g))
Fn29209(m,l0,l1,l2,l3,l4,bb,bc,l7,l8,l9,l10,l11,l12,l13,l14,i+2,l16)
a=m.M
ae= *_i32(a,uint32(g+b))
if ae!= -1{goto H
}
I:g=g+4
goto G
H:bd= *_i32(a,uint32(l8))
be=5
*_u8(a,uint32(l2+bd))=uint8(be)
bf= *_i32(a,uint32(l8))
bg=0
*_u8(a,uint32(l2+bf+250))=uint8(bg)
bh= *_i32(a,uint32(l8))
bi= *_i32(a,uint32(l7))
*_u8(a,uint32(l2+bh+500))=uint8(bi)
bj= *_i32(a,uint32(l8))
af=2
*_i32(a,uint32(l2+bj<<(uint(af)%32)+752))=ae
bk= *_i32(a,uint32(l8))
l=1
*_u8(a,uint32(l2+bk)+uint32(_consts[109]))=uint8(l)
bl= *_i32(a,uint32(l8))
*_u8(a,uint32(l2+bl)+uint32(_consts[110]))=uint8(l)
bm= *_i32(a,uint32(l8))
ag= *_i32(a,uint32(l14))
*_i32(a,uint32(l2+bm<<(uint(af)%32))+uint32(_consts[113]))=ag
*_i32(a,uint32(l14))=ag+l
bn= *_i32(a,uint32(l7))
bo= *_i32(a,uint32(l8))
Fn29211(m,l2,l12,bn,bo)
a=m.M
bp= *_i32(a,uint32(l8))
*_i32(a,uint32(l8))=bp+l
bq= *_i32(a,uint32(l7))
*_i32(a,uint32(l7))=bq+l
goto I
o: *_i32(a,uint32(al)+uint32(_consts[111]))=1
goto c
p:au=2
*_i32(a,uint32(l2+at<<(uint(au)%32))+uint32(_consts[111]))=au
goto q
}
func Fn29440(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32)float64{a:=m.M
var j,ae,b,w,af,ag,x,e,ah,k,ai,aj,l,c,n,f int32
var ak,o,al,am,y,an,ao,ap,z,aq,ar,as,at int32
var A,B,p,C,D,E,au,av,aw,ax,ay,az,aA,aB,aC,F float64
var aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS float64
var aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8 float64
var a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,d,bl,bm,bn float64
var bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD float64
var bE,bF,g,G,H,bG,bH,I,q,bI,bJ,h,bK,r,J,K float64
var s,bL,L,t,N,i,O,P,bM,Q,R,S,T,U,u,V float64
var W,bN,X,Y,Z,aa,ab,ac,ad,v float64
j=0
ae=m.G0
b=ae-480
m.G0=b
w= *_i32(a,uint32(l0))
base.MemoryFill(m,b,j,int32(240))
af= *_i32(a,uint32(l0)+uint32(_consts[115]))
if af==3{goto g
}
E=float64(128)
h:if l4==0{n=j
goto a
}
x=240
base.MemoryFill(m,b+x,int32(0),x)
e=j
i:ah= *_i32(a,uint32(l0)+uint32(_consts[116]))
if ah-1<=e{goto c
}
k= *_i32(a,uint32(l0)+uint32(_consts[117]))
ai= *_i32(a,uint32(w)+uint32(_consts[118]))
aj= *_i32(a,uint32(ai)+4)
if uint32(aj)<=uint32(k){goto c
}
l=240
c=b+l
base.MemoryCopy(m,c,k,l)
*_i32(a,uint32(l0)+uint32(_consts[117]))=k+l
au= *_f64(a,uint32(c)+16)
av= *_f64(a,uint32(b)+16)
*_f64(a,uint32(b)+16)=base.F64_add(au,av)
aw= *_f64(a,uint32(c))
ax= *_f64(a,uint32(b))
*_f64(a,uint32(b))=base.F64_add(aw,ax)
ay= *_f64(a,uint32(c)+8)
az= *_f64(a,uint32(b)+8)
*_f64(a,uint32(b)+8)=base.F64_add(ay,az)
aA= *_f64(a,uint32(c)+16)
aB=Fn37882(m,aA)
a=m.M
aC= *_f64(a,uint32(b)+224)
*_f64(a,uint32(b)+224)=base.F64_add(aB,aC)
F= *_f64(a,uint32(c)+32)
aD=Fn37882(m,F)
a=m.M
aE= *_f64(a,uint32(b)+232)
*_f64(a,uint32(b)+232)=base.F64_add(aD,aE)
aF= *_f64(a,uint32(c)+24)
aG= *_f64(a,uint32(b)+24)
*_f64(a,uint32(b)+24)=base.F64_add(aF,aG)
aH= *_f64(a,uint32(b)+32)
*_f64(a,uint32(b)+32)=base.F64_add(F,aH)
aI= *_f64(a,uint32(c)+40)
aJ= *_f64(a,uint32(b)+40)
*_f64(a,uint32(b)+40)=base.F64_add(aI,aJ)
aK= *_f64(a,uint32(c)+48)
aL= *_f64(a,uint32(b)+48)
*_f64(a,uint32(b)+48)=base.F64_add(aK,aL)
aM= *_f64(a,uint32(c)+56)
aN= *_f64(a,uint32(b)+56)
*_f64(a,uint32(b)+56)=base.F64_add(aM,aN)
aO= *_f64(a,uint32(c)+64)
aP= *_f64(a,uint32(b)+64)
*_f64(a,uint32(b)+64)=base.F64_add(aO,aP)
aQ= *_f64(a,uint32(c)+72)
aR= *_f64(a,uint32(b)+72)
*_f64(a,uint32(b)+72)=base.F64_add(aQ,aR)
aS= *_f64(a,uint32(c)+80)
aT= *_f64(a,uint32(b)+80)
*_f64(a,uint32(b)+80)=base.F64_add(aS,aT)
aU= *_f64(a,uint32(c)+88)
aV= *_f64(a,uint32(b)+88)
*_f64(a,uint32(b)+88)=base.F64_add(aU,aV)
aW= *_f64(a,uint32(c)+96)
aX= *_f64(a,uint32(b)+96)
*_f64(a,uint32(b)+96)=base.F64_add(aW,aX)
aY= *_f64(a,uint32(c)+104)
aZ= *_f64(a,uint32(b)+104)
*_f64(a,uint32(b)+104)=base.F64_add(aY,aZ)
a0= *_f64(a,uint32(c)+112)
a1= *_f64(a,uint32(b)+112)
*_f64(a,uint32(b)+112)=base.F64_add(a0,a1)
a2= *_f64(a,uint32(c)+120)
a3= *_f64(a,uint32(b)+120)
*_f64(a,uint32(b)+120)=base.F64_add(a2,a3)
a4= *_f64(a,uint32(c)+128)
a5= *_f64(a,uint32(b)+128)
*_f64(a,uint32(b)+128)=base.F64_add(a4,a5)
a6= *_f64(a,uint32(c)+136)
a7= *_f64(a,uint32(b)+136)
*_f64(a,uint32(b)+136)=base.F64_add(a6,a7)
a8= *_f64(a,uint32(c)+144)
a9= *_f64(a,uint32(b)+144)
*_f64(a,uint32(b)+144)=base.F64_add(a8,a9)
ba= *_f64(a,uint32(c)+152)
bb= *_f64(a,uint32(b)+152)
*_f64(a,uint32(b)+152)=base.F64_add(ba,bb)
bc= *_f64(a,uint32(c)+160)
bd= *_f64(a,uint32(b)+160)
*_f64(a,uint32(b)+160)=base.F64_add(bc,bd)
be= *_f64(a,uint32(c)+168)
bf= *_f64(a,uint32(b)+168)
*_f64(a,uint32(b)+168)=base.F64_add(be,bf)
bg= *_f64(a,uint32(c)+184)
bh= *_f64(a,uint32(b)+184)
*_f64(a,uint32(b)+184)=base.F64_add(bg,bh)
bi= *_f64(a,uint32(c)+176)
bj= *_f64(a,uint32(b)+176)
*_f64(a,uint32(b)+176)=base.F64_add(bi,bj)
e=e+1
goto i
g:A=float64(128)
ag= *_i32(a,uint32(l0)+uint32(_consts[116]))
B=base.F64_convert_i32_s(ag)
p=base.F64_add(B,B)
if base.F64_gt(p,A)!=0{goto j
}
C=p
k:if base.F64_lt(p,float64(80))!=0{goto l
}
D=C
m:E=D
goto h
j:C=A
goto k
l:D=float64(80)
goto m
a:f=n
g=float64(0)
n:ak= *_i32(a,uint32(l0)+uint32(_consts[116]))
if ak-1<=f{goto d
}
if l4==0{goto o
}
p:if f!=0{goto q
}
bI= *_f64(a,uint32(b)+56)
bJ= *_f64(a,uint32(b)+64)
h=base.F64_sub(bI,bJ)
e: *_f64(a,uint32(l2))=h
bK= *_f64(a,uint32(l3))
if base.F64_lt(bK,base.F64_mul(l1,float64(1.5)))==0{v=g
goto f
}
an= *_i32(a,uint32(l0)+uint32(_consts[119]))
if an<<1<f{v=g
goto f
}
if uint32(f)<=1{goto r
}
s:ao= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(ao)+uint32(_consts[120]))
z= *_i32(a,uint32(l0)+uint32(_consts[121]))
switch z-8{case 0:r=float64(0.25)
goto b
default:J=float64(-1)
case 2:goto t
case 4:goto u
}
v:K=float64(0.5)
s=float64(1)
bL= *_f64(a,uint32(b)+88)
L= *_f64(a,uint32(b)+96)
ar= *_i32(a,uint32(l0)+uint32(_consts[122]))
t=base.F64_sub(s,base.F64_add(base.F64_mul(bL,K),base.F64_div(base.F64_add(L,L),base.F64_convert_i32_s(ar))))
if base.F64_gt(t,s)!=0{goto w
}
N=t
x:if base.F64_lt(t,float64(0.5))!=0{goto y
}
i=N
z:O=float64(0)
P= *_f64(a,uint32(l3))
bM= *_f64(a,uint32(b)+40)
Q= *_f64(a,uint32(b)+32)
R=base.F64_add(P,base.F64_sub(bM,Q))
if base.F64_lt(R,O)!=0{goto A
}
S=R
B: *_f64(a,uint32(l3))=S
T=base.F64_add(base.F64_mul(J,float64(0.015)),float64(0.5))
U=float64(2)
if base.F64_lt(T,U)!=0{goto C
}
u=U
D:as= *_i32(a,uint32(l0)+uint32(_consts[123]))
at= *_i32(a,uint32(l0)+uint32(_consts[124]))
if uint32(as*at)<230401{goto E
}
V=float64(1000)
F:W=base.F64_mul(i,V)
bN= *_f64(a,uint32(b)+16)
X=base.F64_mul(i,bN)
if base.F64_gt(W,X)!=0{goto G
}
Y=X
H:Z=base.F64_mul(i,base.F64_add(Q,P))
if base.F64_lt(Z,float64(0))!=0{goto I
}
aa=float64(1e-06)
J:ab=base.F64_mul(u,base.F64_add(base.F64_div(Y,base.F64_add(Z,aa)),float64(40)))
ac=base.F64_mul(E,u)
if base.F64_lt(ab,ac)!=0{goto K
}
ad=ac
L:v=base.F64_add(base.F64_mul(ad,base.F64_add(base.F64_mul(h,float64(0.5)),float64(0.75))),g)
f:f=f+1
g=v
goto n
M:if uint32(e)<2{n=e
goto a
}
bk= *_f64(a,uint32(b)+8)
d=base.F64_convert_i32_u(e)
*_f64(a,uint32(b)+8)=base.F64_div(bk,d)
bl= *_f64(a,uint32(b)+16)
*_f64(a,uint32(b)+16)=base.F64_div(bl,d)
bm= *_f64(a,uint32(b)+24)
*_f64(a,uint32(b)+24)=base.F64_div(bm,d)
bn= *_f64(a,uint32(b)+32)
*_f64(a,uint32(b)+32)=base.F64_div(bn,d)
bo= *_f64(a,uint32(b)+40)
*_f64(a,uint32(b)+40)=base.F64_div(bo,d)
bp= *_f64(a,uint32(b)+56)
*_f64(a,uint32(b)+56)=base.F64_div(bp,d)
bq= *_f64(a,uint32(b)+64)
*_f64(a,uint32(b)+64)=base.F64_div(bq,d)
br= *_f64(a,uint32(b)+72)
*_f64(a,uint32(b)+72)=base.F64_div(br,d)
bs= *_f64(a,uint32(b)+80)
*_f64(a,uint32(b)+80)=base.F64_div(bs,d)
bt= *_f64(a,uint32(b)+88)
*_f64(a,uint32(b)+88)=base.F64_div(bt,d)
bu= *_f64(a,uint32(b)+96)
*_f64(a,uint32(b)+96)=base.F64_div(bu,d)
bv= *_f64(a,uint32(b)+104)
*_f64(a,uint32(b)+104)=base.F64_div(bv,d)
bw= *_f64(a,uint32(b)+112)
*_f64(a,uint32(b)+112)=base.F64_div(bw,d)
bx= *_f64(a,uint32(b)+120)
*_f64(a,uint32(b)+120)=base.F64_div(bx,d)
by= *_f64(a,uint32(b)+128)
*_f64(a,uint32(b)+128)=base.F64_div(by,d)
bz= *_f64(a,uint32(b)+136)
*_f64(a,uint32(b)+136)=base.F64_div(bz,d)
bA= *_f64(a,uint32(b)+144)
*_f64(a,uint32(b)+144)=base.F64_div(bA,d)
bB= *_f64(a,uint32(b)+152)
*_f64(a,uint32(b)+152)=base.F64_div(bB,d)
bC= *_f64(a,uint32(b)+160)
*_f64(a,uint32(b)+160)=base.F64_div(bC,d)
bD= *_f64(a,uint32(b)+168)
*_f64(a,uint32(b)+168)=base.F64_div(bD,d)
bE= *_f64(a,uint32(b)+184)
*_f64(a,uint32(b)+184)=base.F64_div(bE,d)
bF= *_f64(a,uint32(b)+176)
*_f64(a,uint32(b)+176)=base.F64_div(bF,d)
n=e
goto a
c:goto M
N:m.G0=b+480
return g
d:goto N
o:o= *_i32(a,uint32(l0)+uint32(_consts[117]))
al= *_i32(a,uint32(w)+uint32(_consts[118]))
am= *_i32(a,uint32(al)+4)
if uint32(am)<=uint32(o){goto d
}
y=240
base.MemoryCopy(m,b,o,y)
*_i32(a,uint32(l0)+uint32(_consts[117]))=o+y
goto p
q:G= *_f64(a,uint32(l2))
H=Fn29425(m,b)
a=m.M
bG= *_f64(a,uint32(b)+56)
bH= *_f64(a,uint32(b)+64)
I=base.F64_sub(bG,bH)
if base.F64_lt(H,I)!=0{goto O
}
q=I
P:if base.F64_lt(G,q)!=0{h=G
goto e
}
h=q
goto e
O:q=H
goto P
r: *_i64(a,uint32(l3))=0
goto s
b:aq=Fn27029(m,ap,0,z)
a=m.M
J=base.F64_mul(r,base.F64_convert_i32_s(aq))
goto v
u:r=float64(0.015625)
goto b
t:r=float64(0.0625)
goto b
w:N=s
goto x
y:i=K
goto z
A:S=O
goto B
C:u=T
goto D
E:V=float64(500)
goto F
G:Y=W
goto H
I:aa=float64(-1e-06)
goto J
K:ad=ab
goto L
}
func Fn29691(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var q,r,d,s,t,T,e,U,aU,f,aV,b,V,W,X,Y int32
var Z,g,u,aa,h,v,w,i,x,y,z,A,B,ab,C,ac int32
var D,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,aW,ap,aq int32
var ar,j,E,aX,aY,c,F,as,at,au,av,aw,k,G,H,I int32
var l,J,K,L,N,ax,ay,az,O,P,aA,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,aZ,aL,aM,aN,aO,n,Q,a0 int32
var R,o,aP,S,p,aQ int64
var aR,aS,aT float64
q=l1
r=l0+40
d=0
for{if d<=l2{s=base.B2i32(d!=0)<<2
t= *_i32(a,uint32(l0+32+s))
T= *_i32(a,uint32(s+(l0+16)))
e= *_i32(a,uint32(s+(l0+24)))
U= *_i32(a,uint32(r))
aU=int32(*_u8(a,uint32(l0)+140))
if aU&8!=0{f=1
aV=m.G0
b=aV-48
V=T-f
if V<=f{W=f
}else{W=V
}
X=t<<1
Y=2
if e<=Y{Z=Y
}else{Z=e
}
g=1
u=l3-8
aa=g<<(uint(u)%32)>>(uint(g)%32)
h=0
R=0
v=g
w=U<<(uint(f)%32)
for{if v!=Z-g{i=h
x=1
y=w
o=R
for{if x==W{break
}
z=b
A=y
B= -1
for{if B!=2{j=0
E=z
for{if j!=6{aX=int32(*_u16(a,uint32(j+A)))
*_i32(a,uint32(E))=aX
j=j+2
E=E+4
continue
}
break
break
}
z=z+12
A=A+X
B=B+1
continue
}
break
break
}
ab= *_i32(a,uint32(b))
C= *_i32(a,uint32(b)+24)
ac= *_i32(a,uint32(b)+8)
D= *_i32(a,uint32(b)+32)
ad= *_i32(a,uint32(b)+12)
ae= *_i32(a,uint32(b)+20)
af=1
ag=ab+C-(ac+D)+(ad-ae)<<(uint(af)%32)
ah=31
ai=ag>>(uint(ah)%32)
aj=ab+ac
ak= *_i32(a,uint32(b)+4)
al= *_i32(a,uint32(b)+28)
am=aj-(C+D)+(ak-al)<<(uint(af)%32)
an=am>>(uint(ah)%32)
if(ag^ai-ai+aa+(am^an-an))>>(uint(u)%32)<l4{ao=1
aW= *_i32(a,uint32(b)+16)
ap=C+aj+D-(ad+ae+ak+al)<<(uint(ao)%32)+aW<<2
aq=ap>>31
ar=i+ao
aP=o+base.I64_extend_i32_s((ap^aq-aq+aa)>>(uint(u)%32))
}else{ar=i
aP=o
}
i=ar
x=x+1
y=y+2
o=aP
continue
break
}
h=i
R=o
v=v+1
w=w+X
continue
}
break
break
}
if 16<=h{aR=base.F64_mul(base.F64_div(base.F64_convert_i64_s(R),base.F64_convert_i32_u(h*6)),float64(1.25331413732))
}else{aR=float64(-1)
}
aT=aR
}else{aY=m.G0
c=aY-48
F=1
as=T-F
if as<=F{at=F
}else{at=as
}
au=2
if e<=au{av=au
}else{av=e
}
aw=1
k=0
G=U
S=0
H=aw
for{if H!=av-aw{I=G
l=k
p=S
J=1
for{if J==at{break
}
K=c
L=I
N= -1
for{if N!=2{n=0
Q=K
for{if n!=3{a0=int32(*_u8(a,uint32(n+L)))
*_i32(a,uint32(Q))=a0
n=n+1
Q=Q+4
continue
}
break
break
}
K=K+12
L=L+t
N=N+1
continue
}
break
break
}
ax= *_i32(a,uint32(c)+8)
ay= *_i32(a,uint32(c))
az=ax+ay
O= *_i32(a,uint32(c)+24)
P= *_i32(a,uint32(c)+32)
aA= *_i32(a,uint32(c)+4)
aB= *_i32(a,uint32(c)+28)
aC=1
aD=az-(O+P)+(aA-aB)<<(uint(aC)%32)
aE=31
aF=aD>>(uint(aE)%32)
aG= *_i32(a,uint32(c)+12)
aH= *_i32(a,uint32(c)+20)
aI=O+ay-(P+ax)+(aG-aH)<<(uint(aC)%32)
aJ=aI>>(uint(aE)%32)
if aD^aF-aF+(aI^aJ-aJ)<l4{aK=1
aZ= *_i32(a,uint32(c)+16)
aL=O+az+P-(aH+aG+aA+aB)<<(uint(aK)%32)+aZ<<2
aM=aL>>31
aN=l+aK
aQ=p+base.I64_extend_i32_u(aL^aM-aM)
}else{aN=l
aQ=p
}
aO=1
I=I+aO
l=aN
p=aQ
J=J+aO
continue
break
}
k=l
G=G+t
S=p
H=H+1
continue
}
break
break
}
if 16<=k{aS=base.F64_mul(base.F64_div(base.F64_convert_i64_s(S),base.F64_convert_i32_u(k*6)),float64(1.25331413732))
}else{aS=float64(-1)
}
aT=aS
}
*_f64(a,uint32(q))=aT
q=q+8
r=r+4
d=d+1
continue
}
break
break
}
return
}
func Fn30202(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var l,a,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa float32
var ab,n,ac,ad,s,b,t,ae float32
var af,ag,aJ,ah,aK,ai,aj,u,v,ak,al,w,x,am,o,an int32
var ao,y,z,ap,A int32
var aL,aM,aN,aO,f,aq,ar,g,B,C,as,at,au,D,E,h float64
var av,aw,p,i,ax,ay,j,F,G,az,aA,aB,H,I,k,aC float64
var aD,q,aP,aQ,aR,aS,aT,J,aU,aV,r,aE,aW,aX,aY,aZ float64
var d,aF,aG,K,e,aH,aI,L int64
l=float32(0)
if l1==13{goto j
}
a=base.F32_div(base.F32_convert_i32_u(l0),float32(65535))
switch l1-1{case 0,5,13,14:goto k
default:b=l
case 3:goto l
case 4:goto m
case 6:goto n
case 7:A=l0
goto f
case 8:goto o
case 9:goto p
case 10:goto q
case 11:goto r
case 15:goto s
case 16:goto t
case 17:goto u
}
a:t=base.F32_mul(b,float32(1023))
if base.F32_lt(t,float32(0))!=0{goto v
}
ae=base.F32_floor(base.F32_add(t,float32(0.5)))
w:A=base.I32_trunc_sat_f32_u(ae)
f:return A&65535
j:af=7
ag=l0>>(uint(af)%32)<<2
aJ= *(*int32)(unsafe.Add(c,uint32(ag)+uint32(_consts[125])))
ah=6
aK= *(*int32)(unsafe.Add(c,uint32(ag)+uint32(_consts[126])))
ai=aK>>(uint(ah)%32)
A=int32(uint32((aJ>>(uint(ah)%32)-ai)*(l0&127)- -64)>>(uint(af)%32))+ai
goto f
u:J=Fn37887(m,base.F64_promote_f32(a),float64(0.8333333134651184))
c=m.M
if base.F64_lt(J,float64(-7.006492321624085e-46))!=0{b=l
goto a
}
ab=base.F32_demote_f64(J)
if base.F64_le(J,float64(0.08333333954215048))!=0{goto x
}
n=base.F32_add(base.F32_mul(ab,float32(12)),float32(-0.28466892))
o=base.I32_reinterpret_f32(n)
if uint32(o-2139095040)<=2164260863{goto y
}
y=o
z:aU= *(*float64)(unsafe.Add(c,_consts[127]))
z=y-1060306944
ap=int32(uint32(z)>>15)&240
aV= *(*float64)(unsafe.Add(c,uint32(ap)+uint32(_consts[128])))
r=base.F64_add(base.F64_mul(base.F64_promote_f32(base.F32_reinterpret_i32(y-z&-8388608)),aV),float64(-1))
aE=base.F64_mul(r,r)
aW= *(*float64)(unsafe.Add(c,_consts[129]))
aX= *(*float64)(unsafe.Add(c,_consts[130]))
aY= *(*float64)(unsafe.Add(c,_consts[131]))
aZ= *(*float64)(unsafe.Add(c,uint32(ap)+uint32(_consts[132])))
ad=base.F32_demote_f64(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(aU,aE),base.F64_add(base.F64_mul(aW,r),aX)),aE),base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_s(z>>23),aY),aZ),r)))
A:s=ad
g:b=base.F32_add(base.F32_mul(s,float32(0.17883277)),float32(0.5599107))
goto a
t:Z=float32(0)
if base.F32_gt(a,Z)!=0{goto B
}
aa=Z
C:aT=Fn37887(m,base.F64_promote_f32(base.F32_mul(aa,float32(0.9165553))),float64(0.38461539149284363))
c=m.M
b=base.F32_demote_f64(aT)
goto a
s:if base.F32_gt(a,float32(0))==0{b=l
goto a
}
aR=Fn37887(m,base.F64_promote_f32(a),float64(0.159423828125))
c=m.M
Y=base.F32_demote_f64(aR)
aS=Fn37887(m,base.F64_promote_f32(base.F32_div(base.F32_add(base.F32_mul(Y,float32(18.851562)),float32(0.8359375)),base.F32_add(base.F32_mul(Y,float32(18.6875)),float32(1)))),float64(78.84375))
c=m.M
b=base.F32_demote_f64(aS)
goto a
r:if base.F32_lt(a,float32(0.01805397))!=0{goto D
}
X=float32(1)
if base.F32_lt(a,X)==0{b=X
goto a
}
aQ=Fn37887(m,base.F64_promote_f32(a),float64(0.44999998807907104))
c=m.M
b=base.F32_add(base.F32_mul(base.F32_demote_f64(aQ),float32(1.0992968)),float32(-0.09929682))
goto a
q:if base.F32_lt(a,float32(0.01805397))!=0{goto E
}
aP=Fn37887(m,base.F64_promote_f32(a),float64(0.44999998807907104))
c=m.M
b=base.F32_add(base.F32_mul(base.F32_demote_f64(aP),float32(1.0992968)),float32(-0.09929682))
goto a
p:if base.F32_lt(a,float32(0.0031622776))!=0{b=l
goto a
}
V=float32(1)
if base.F32_lt(a,V)!=0{goto F
}
W=V
G:i=base.F64_promote_f32(W)
e=base.I64_reinterpret_f64(i)
if e<=4503599627370495{goto H
}
if 9218868437227405311<uint64(e){aD=i
goto h
}
al= -1023
aH=int64(uint64(e)>>32)
if aH!=1072693248{goto I
}
if base.I32_wrap_i64(e)!=0{L=e
w=al
x=1072693248
goto b
}
q=float64(0)
c:b=base.F32_add(base.F32_div(base.F32_demote_f64(q),float32(2.5)),float32(1))
goto a
o:if base.F32_lt(a,float32(0.01))!=0{b=l
goto a
}
T=float32(1)
if base.F32_lt(a,T)!=0{goto J
}
U=T
K:f=base.F64_promote_f32(U)
d=base.I64_reinterpret_f64(f)
if d<=4503599627370495{goto L
}
if 9218868437227405311<uint64(d){aw=f
goto i
}
aj= -1023
aF=int64(uint64(d)>>32)
if aF!=1072693248{goto M
}
if base.I32_wrap_i64(d)!=0{K=d
u=aj
v=1072693248
goto d
}
p=float64(0)
e:b=base.F32_add(base.F32_mul(base.F32_demote_f64(p),float32(0.5)),float32(1))
goto a
n:if base.F32_lt(a,float32(0.022821585))!=0{goto N
}
S=float32(1)
if base.F32_lt(a,S)==0{b=S
goto a
}
aO=Fn37887(m,base.F64_promote_f32(a),float64(0.44999998807907104))
c=m.M
b=base.F32_add(base.F32_mul(base.F32_demote_f64(aO),float32(1.1115721)),float32(-0.1115722))
goto a
m:Q=float32(1)
if base.F32_gt(a,Q)!=0{goto O
}
R=a
P:aN=Fn37887(m,base.F64_promote_f32(R),float64(0.3571428656578064))
c=m.M
b=base.F32_demote_f64(aN)
goto a
l:O=float32(1)
if base.F32_gt(a,O)!=0{goto Q
}
P=a
R:aM=Fn37887(m,base.F64_promote_f32(P),float64(0.45454543828964233))
c=m.M
b=base.F32_demote_f64(aM)
goto a
k:if base.F32_lt(a,float32(0.01805397))!=0{goto S
}
N=float32(1)
if base.F32_lt(a,N)==0{b=N
goto a
}
aL=Fn37887(m,base.F64_promote_f32(a),float64(0.44999998807907104))
c=m.M
b=base.F32_add(base.F32_mul(base.F32_demote_f64(aL),float32(1.0992968)),float32(-0.09929682))
goto a
S:b=base.F32_mul(a,float32(4.5))
goto a
Q:P=O
goto R
O:R=Q
goto P
N:b=base.F32_mul(a,float32(4))
goto a
J:U=a
goto K
i:p=aw
goto e
d:ak=v+614242
aq=base.F64_convert_i32_s(int32(uint32(ak)>>20)+u)
ar=base.F64_mul(aq,float64(0.30102999566361177))
g=base.F64_add(base.F64_reinterpret_i64(K&4294967295|base.I64_extend_i32_u(ak&1048575+1072079006)<<32),float64(-1))
B=base.F64_mul(g,base.F64_mul(g,float64(0.5)))
C=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(g,B))& -4294967296)
as=float64(0.4342944818781689)
at=base.F64_mul(C,as)
au=base.F64_add(ar,at)
D=base.F64_div(g,base.F64_add(g,float64(2)))
E=base.F64_mul(D,D)
h=base.F64_mul(E,E)
av=base.F64_add(base.F64_mul(D,base.F64_add(B,base.F64_add(base.F64_mul(h,base.F64_add(base.F64_mul(h,base.F64_add(base.F64_mul(h,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(E,base.F64_add(base.F64_mul(h,base.F64_add(base.F64_mul(h,base.F64_add(base.F64_mul(h,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(g,C),B))
aw=base.F64_add(au,base.F64_add(base.F64_add(at,base.F64_sub(ar,au)),base.F64_add(base.F64_mul(av,as),base.F64_add(base.F64_mul(aq,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(av,C),float64(2.5082946711645275e-11))))))
goto i
T:aG=base.I64_reinterpret_f64(base.F64_mul(f,float64(1.8014398509481984e+16)))
K=aG
u= -1077
v=base.I32_wrap_i64(int64(uint64(aG)>>32))
goto d
L:if base.F64_eq(f,float64(0))!=0{goto U
}
if 0<=d{goto T
}
p=base.F64_div(base.F64_sub(f,f),float64(0))
goto e
U:p=math.Float64frombits(uint64(0xfff0000000000000))
goto e
M:K=d
u=aj
v=base.I32_wrap_i64(aF)
goto d
F:W=a
goto G
h:q=aD
goto c
b:am=x+614242
ax=base.F64_convert_i32_s(int32(uint32(am)>>20)+w)
ay=base.F64_mul(ax,float64(0.30102999566361177))
j=base.F64_add(base.F64_reinterpret_i64(L&4294967295|base.I64_extend_i32_u(am&1048575+1072079006)<<32),float64(-1))
F=base.F64_mul(j,base.F64_mul(j,float64(0.5)))
G=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(j,F))& -4294967296)
az=float64(0.4342944818781689)
aA=base.F64_mul(G,az)
aB=base.F64_add(ay,aA)
H=base.F64_div(j,base.F64_add(j,float64(2)))
I=base.F64_mul(H,H)
k=base.F64_mul(I,I)
aC=base.F64_add(base.F64_mul(H,base.F64_add(F,base.F64_add(base.F64_mul(k,base.F64_add(base.F64_mul(k,base.F64_add(base.F64_mul(k,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(I,base.F64_add(base.F64_mul(k,base.F64_add(base.F64_mul(k,base.F64_add(base.F64_mul(k,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(j,G),F))
aD=base.F64_add(aB,base.F64_add(base.F64_add(aA,base.F64_sub(ay,aB)),base.F64_add(base.F64_mul(aC,az),base.F64_add(base.F64_mul(ax,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(aC,G),float64(2.5082946711645275e-11))))))
goto h
V:aI=base.I64_reinterpret_f64(base.F64_mul(i,float64(1.8014398509481984e+16)))
L=aI
w= -1077
x=base.I32_wrap_i64(int64(uint64(aI)>>32))
goto b
H:if base.F64_eq(i,float64(0))!=0{goto W
}
if 0<=e{goto V
}
q=base.F64_div(base.F64_sub(i,i),float64(0))
goto c
W:q=math.Float64frombits(uint64(0xfff0000000000000))
goto c
I:L=e
w=al
x=base.I32_wrap_i64(aH)
goto b
E:b=base.F32_mul(a,float32(4.5))
goto a
D:b=base.F32_mul(a,float32(4.5))
goto a
B:aa=a
goto C
x:b=base.F32_sqrt(base.F32_mul(ab,float32(3)))
goto a
y:an=o<<1
if an==0{s=math.Float32frombits(uint32(0xff800000))
goto g
}
if o==2139095040{ad=n
goto A
}
ao=0
if base.B2i32(uint32(an)<4278190080)&base.B2i32(ao<=o)!=ao{y=base.I32_reinterpret_f32(base.F32_mul(n,float32(8.388608e+06)))-192937984
goto z
}
ac=base.F32_sub(n,n)
s=base.F32_div(ac,ac)
goto g
v:ae=base.F32_ceil(base.F32_add(t,float32(-0.5)))
goto w
}
func Fn30278(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,l,d,n,b,o,p,q,r,s,t,u,v,e,w,x int32
var y,z,A,B,C,D,E,f,F,G,H,I,J,K,L,N int32
var O,g,P,Q,R,S,T,U,V,W,X,h,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,i,ah,ai,aj,ak,al,am,an,ao,ap,j int32
var aq,ar,as,at,au,av,aw,ax,ay,k,az,aA,aB,aC,aD,aE int32
var aF,aG int32
c=l1<<1
l= *_i32(a,uint32(l0))
d=c+l
n=int32(*_i16(a,uint32(d)))
b=2048
*_f32(a,uint32(l2))=base.F32_convert_i32_s(n-b)
o=int32(*_i16(a,uint32(d)+2))
*_f32(a,uint32(l2)+4)=base.F32_convert_i32_s(o-b)
p=int32(*_i16(a,uint32(d)+4))
*_f32(a,uint32(l2)+8)=base.F32_convert_i32_s(p-b)
q=int32(*_i16(a,uint32(d)+6))
*_f32(a,uint32(l2)+12)=base.F32_convert_i32_s(q-b)
r=int32(*_i16(a,uint32(d)+8))
*_f32(a,uint32(l2)+16)=base.F32_convert_i32_s(r-b)
s=int32(*_i16(a,uint32(d)+10))
*_f32(a,uint32(l2)+20)=base.F32_convert_i32_s(s-b)
t=int32(*_i16(a,uint32(d)+12))
*_f32(a,uint32(l2)+24)=base.F32_convert_i32_s(t-b)
u=int32(*_i16(a,uint32(d)+14))
*_f32(a,uint32(l2)+28)=base.F32_convert_i32_s(u-b)
v= *_i32(a,uint32(l0)+4)
e=v+c
w=int32(*_i16(a,uint32(e)))
*_f32(a,uint32(l2)+32)=base.F32_convert_i32_s(w-b)
x=int32(*_i16(a,uint32(e)+2))
*_f32(a,uint32(l2)+36)=base.F32_convert_i32_s(x-b)
y=int32(*_i16(a,uint32(e)+4))
*_f32(a,uint32(l2)+40)=base.F32_convert_i32_s(y-b)
z=int32(*_i16(a,uint32(e)+6))
*_f32(a,uint32(l2)+44)=base.F32_convert_i32_s(z-b)
A=int32(*_i16(a,uint32(e)+8))
*_f32(a,uint32(l2)+48)=base.F32_convert_i32_s(A-b)
B=int32(*_i16(a,uint32(e)+10))
*_f32(a,uint32(l2)+52)=base.F32_convert_i32_s(B-b)
C=int32(*_i16(a,uint32(e)+12))
*_f32(a,uint32(l2)+56)=base.F32_convert_i32_s(C-b)
D=int32(*_i16(a,uint32(e)+14))
*_f32(a,uint32(l2)+60)=base.F32_convert_i32_s(D-b)
E= *_i32(a,uint32(l0)+8)
f=E+c
F=int32(*_i16(a,uint32(f)))
*_f32(a,uint32(l2)+64)=base.F32_convert_i32_s(F-b)
G=int32(*_i16(a,uint32(f)+2))
*_f32(a,uint32(l2)+68)=base.F32_convert_i32_s(G-b)
H=int32(*_i16(a,uint32(f)+4))
*_f32(a,uint32(l2)+72)=base.F32_convert_i32_s(H-b)
I=int32(*_i16(a,uint32(f)+6))
*_f32(a,uint32(l2)+76)=base.F32_convert_i32_s(I-b)
J=int32(*_i16(a,uint32(f)+8))
*_f32(a,uint32(l2)+80)=base.F32_convert_i32_s(J-b)
K=int32(*_i16(a,uint32(f)+10))
*_f32(a,uint32(l2)+84)=base.F32_convert_i32_s(K-b)
L=int32(*_i16(a,uint32(f)+12))
*_f32(a,uint32(l2)+88)=base.F32_convert_i32_s(L-b)
N=int32(*_i16(a,uint32(f)+14))
*_f32(a,uint32(l2)+92)=base.F32_convert_i32_s(N-b)
O= *_i32(a,uint32(l0)+12)
g=O+c
P=int32(*_i16(a,uint32(g)))
*_f32(a,uint32(l2)+96)=base.F32_convert_i32_s(P-b)
Q=int32(*_i16(a,uint32(g)+2))
*_f32(a,uint32(l2)+100)=base.F32_convert_i32_s(Q-b)
R=int32(*_i16(a,uint32(g)+4))
*_f32(a,uint32(l2)+104)=base.F32_convert_i32_s(R-b)
S=int32(*_i16(a,uint32(g)+6))
*_f32(a,uint32(l2)+108)=base.F32_convert_i32_s(S-b)
T=int32(*_i16(a,uint32(g)+8))
*_f32(a,uint32(l2)+112)=base.F32_convert_i32_s(T-b)
U=int32(*_i16(a,uint32(g)+10))
*_f32(a,uint32(l2)+116)=base.F32_convert_i32_s(U-b)
V=int32(*_i16(a,uint32(g)+12))
*_f32(a,uint32(l2)+120)=base.F32_convert_i32_s(V-b)
W=int32(*_i16(a,uint32(g)+14))
*_f32(a,uint32(l2)+124)=base.F32_convert_i32_s(W-b)
X= *_i32(a,uint32(l0)+16)
h=X+c
Y=int32(*_i16(a,uint32(h)))
*_f32(a,uint32(l2)+128)=base.F32_convert_i32_s(Y-b)
Z=int32(*_i16(a,uint32(h)+2))
*_f32(a,uint32(l2)+132)=base.F32_convert_i32_s(Z-b)
aa=int32(*_i16(a,uint32(h)+4))
*_f32(a,uint32(l2)+136)=base.F32_convert_i32_s(aa-b)
ab=int32(*_i16(a,uint32(h)+6))
*_f32(a,uint32(l2)+140)=base.F32_convert_i32_s(ab-b)
ac=int32(*_i16(a,uint32(h)+8))
*_f32(a,uint32(l2)+144)=base.F32_convert_i32_s(ac-b)
ad=int32(*_i16(a,uint32(h)+10))
*_f32(a,uint32(l2)+148)=base.F32_convert_i32_s(ad-b)
ae=int32(*_i16(a,uint32(h)+12))
*_f32(a,uint32(l2)+152)=base.F32_convert_i32_s(ae-b)
af=int32(*_i16(a,uint32(h)+14))
*_f32(a,uint32(l2)+156)=base.F32_convert_i32_s(af-b)
ag= *_i32(a,uint32(l0)+20)
i=ag+c
ah=int32(*_i16(a,uint32(i)))
*_f32(a,uint32(l2)+160)=base.F32_convert_i32_s(ah-b)
ai=int32(*_i16(a,uint32(i)+2))
*_f32(a,uint32(l2)+164)=base.F32_convert_i32_s(ai-b)
aj=int32(*_i16(a,uint32(i)+4))
*_f32(a,uint32(l2)+168)=base.F32_convert_i32_s(aj-b)
ak=int32(*_i16(a,uint32(i)+6))
*_f32(a,uint32(l2)+172)=base.F32_convert_i32_s(ak-b)
al=int32(*_i16(a,uint32(i)+8))
*_f32(a,uint32(l2)+176)=base.F32_convert_i32_s(al-b)
am=int32(*_i16(a,uint32(i)+10))
*_f32(a,uint32(l2)+180)=base.F32_convert_i32_s(am-b)
an=int32(*_i16(a,uint32(i)+12))
*_f32(a,uint32(l2)+184)=base.F32_convert_i32_s(an-b)
ao=int32(*_i16(a,uint32(i)+14))
*_f32(a,uint32(l2)+188)=base.F32_convert_i32_s(ao-b)
ap= *_i32(a,uint32(l0)+24)
j=ap+c
aq=int32(*_i16(a,uint32(j)))
*_f32(a,uint32(l2)+192)=base.F32_convert_i32_s(aq-b)
ar=int32(*_i16(a,uint32(j)+2))
*_f32(a,uint32(l2)+196)=base.F32_convert_i32_s(ar-b)
as=int32(*_i16(a,uint32(j)+4))
*_f32(a,uint32(l2)+200)=base.F32_convert_i32_s(as-b)
at=int32(*_i16(a,uint32(j)+6))
*_f32(a,uint32(l2)+204)=base.F32_convert_i32_s(at-b)
au=int32(*_i16(a,uint32(j)+8))
*_f32(a,uint32(l2)+208)=base.F32_convert_i32_s(au-b)
av=int32(*_i16(a,uint32(j)+10))
*_f32(a,uint32(l2)+212)=base.F32_convert_i32_s(av-b)
aw=int32(*_i16(a,uint32(j)+12))
*_f32(a,uint32(l2)+216)=base.F32_convert_i32_s(aw-b)
ax=int32(*_i16(a,uint32(j)+14))
*_f32(a,uint32(l2)+220)=base.F32_convert_i32_s(ax-b)
ay= *_i32(a,uint32(l0)+28)
k=ay+c
az=int32(*_i16(a,uint32(k)))
*_f32(a,uint32(l2)+224)=base.F32_convert_i32_s(az-b)
aA=int32(*_i16(a,uint32(k)+2))
*_f32(a,uint32(l2)+228)=base.F32_convert_i32_s(aA-b)
aB=int32(*_i16(a,uint32(k)+4))
*_f32(a,uint32(l2)+232)=base.F32_convert_i32_s(aB-b)
aC=int32(*_i16(a,uint32(k)+6))
*_f32(a,uint32(l2)+236)=base.F32_convert_i32_s(aC-b)
aD=int32(*_i16(a,uint32(k)+8))
*_f32(a,uint32(l2)+240)=base.F32_convert_i32_s(aD-b)
aE=int32(*_i16(a,uint32(k)+10))
*_f32(a,uint32(l2)+244)=base.F32_convert_i32_s(aE-b)
aF=int32(*_i16(a,uint32(k)+12))
*_f32(a,uint32(l2)+248)=base.F32_convert_i32_s(aF-b)
aG=int32(*_i16(a,uint32(k)+14))
*_f32(a,uint32(l2)+252)=base.F32_convert_i32_s(aG-b)
return
}
func Fn30596(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var Q,a0,a1,R,S,g,u,T,h,a2,i,a3,am,b,a4,a5 int32
var U,j,a6,d,a7,v,w,an,ao,a8,a9,k,ap,V,ba,aq int32
var bb,ar,W,as,X,at,au,av,x,l,aw,Y,y,ax,ay,bc int32
var bd,z,A,az,aA,n,be,B,aB,bf,aC,bg,bh,C,aD,bi int32
var Z,bj,aE,aa,D,ab,ac,E,aF,e,bk,F,bl,o,bm,p int32
var bn,c,bo,bp,q,bq,f,br,G,H,aG,aH,bs,bt,r,aI int32
var ad,bu,aJ,bv,aK,ae,aL,af,aM,aN,aO,I,s,aP,ag,J int32
var aQ,aR,bw,bx,K,L,aS,aT,t,by,N,aU,bz,aV,bA,bB int32
var O,aW,bC,ah,bD,aX,ai,P,aj,ak,al,bE,aY,bF,aZ,bG int32
Q=0
a0= *_i32(a,uint32(l0)+312)
if Q<a0{a1= *_i32(a,uint32(l3))
R=Q
S=Q
for{g=2
u=l2+S<<(uint(g)%32)
T=4
h= *_i32(a,uint32(u-T))
a2=int32(*_u8(a,uint32(h)+1))
i= *_i32(a,uint32(u))
a3=int32(*_u8(a,uint32(i)+1))
am=a1+R<<(uint(g)%32)
b= *_i32(a,uint32(am))
a4=int32(*_u8(a,uint32(h)))
a5=int32(*_u8(a,uint32(i)))
U=3
j=a4+a5*U
a6=int32(uint32(j<<(uint(g)%32)+8)>>(uint(T)%32))
*_u8(a,uint32(b))=uint8(a6)
d=a2+a3*U
a7=int32(uint32(d+j*U+7)>>(uint(T)%32))
*_u8(a,uint32(b)+1)=uint8(a7)
v=b+g
w= *_i32(a,uint32(l1)+40)
an=w-g
if an==0{aa=b
D=d
ab=j
ac=v
}else{if w&1==0{ao=2
ar=b
W=d
as=h+ao
X=v
at=j
au=an
av=i+ao
}else{a8=int32(*_u8(a,uint32(h)+2))
a9=int32(*_u8(a,uint32(i)+2))
k=3
ap=d*k
V=4
ba=int32(uint32(j+ap+8)>>(uint(V)%32))
*_u8(a,uint32(b)+2)=uint8(ba)
aq=a8+a9*k
bb=int32(uint32(ap+aq+7)>>(uint(V)%32))
*_u8(a,uint32(b)+3)=uint8(bb)
ar=v
W=aq
as=h+k
X=b+V
at=d
au=w-k
av=i+k
}
if w==3{aa=v
D=W
ab=d
ac=X
}else{x=av
l=X-2
aw=ar
Y=W
y=as
ax=at
ay=au
for{bc=int32(*_u8(a,uint32(y)))
bd=int32(*_u8(a,uint32(x)))
z=2
A=3
az=Y*A
aA=8
n=4
be=int32(uint32(ax+az+aA)>>(uint(n)%32))
*_u8(a,uint32(l+z))=uint8(be)
B=bc+bd*A
aB=7
bf=int32(uint32(az+B+aB)>>(uint(n)%32))
*_u8(a,uint32(aw)+3)=uint8(bf)
aC=1
bg=int32(*_u8(a,uint32(y+aC)))
bh=int32(*_u8(a,uint32(x+aC)))
C=l+n
aD=B*A
bi=int32(uint32(Y+aD+aA)>>(uint(n)%32))
*_u8(a,uint32(C))=uint8(bi)
Z=bg+bh*A
bj=int32(uint32(aD+Z+aB)>>(uint(n)%32))
*_u8(a,uint32(l+5))=uint8(bj)
aE=ay-z
if aE!=0{x=x+z
l=C
aw=C
Y=Z
y=y+z
ax=B
ay=aE
continue
}
break
break
}
aa=C
D=Z
ab=B
ac=l+6
}
}
E=3
aF=8
e=4
bk=int32(uint32(ab+D*E+aF)>>(uint(e)%32))
*_u8(a,uint32(ac))=uint8(bk)
F=2
bl=int32(uint32(D<<(uint(F)%32)+e)>>(uint(e)%32))
*_u8(a,uint32(aa)+3)=uint8(bl)
o= *_i32(a,uint32(u+e))
bm=int32(*_u8(a,uint32(o)+1))
p= *_i32(a,uint32(u))
bn=int32(*_u8(a,uint32(p)+1))
c= *_i32(a,uint32(am)+4)
bo=int32(*_u8(a,uint32(o)))
bp=int32(*_u8(a,uint32(p)))
q=bo+bp*E
bq=int32(uint32(q<<(uint(F)%32)+aF)>>(uint(e)%32))
*_u8(a,uint32(c))=uint8(bq)
f=bm+bn*E
br=int32(uint32(f+q*E+7)>>(uint(e)%32))
*_u8(a,uint32(c)+1)=uint8(br)
G=c+F
H= *_i32(a,uint32(l1)+40)
aG=H-F
if aG==0{ai=c
P=f
aj=q
ak=G
}else{if H&1==0{aH=2
aK=c
ae=f
aL=o+aH
af=G
aM=q
aN=aG
aO=p+aH
}else{bs=int32(*_u8(a,uint32(o)+2))
bt=int32(*_u8(a,uint32(p)+2))
r=3
aI=f*r
ad=4
bu=int32(uint32(q+aI+8)>>(uint(ad)%32))
*_u8(a,uint32(c)+2)=uint8(bu)
aJ=bs+bt*r
bv=int32(uint32(aI+aJ+7)>>(uint(ad)%32))
*_u8(a,uint32(c)+3)=uint8(bv)
aK=G
ae=aJ
aL=o+r
af=c+ad
aM=f
aN=H-r
aO=p+r
}
if H==3{ai=G
P=ae
aj=f
ak=af
}else{I=aO
s=af-2
aP=aK
ag=ae
J=aL
aQ=aM
aR=aN
for{bw=int32(*_u8(a,uint32(J)))
bx=int32(*_u8(a,uint32(I)))
K=2
L=3
aS=ag*L
aT=8
t=4
by=int32(uint32(aQ+aS+aT)>>(uint(t)%32))
*_u8(a,uint32(s+K))=uint8(by)
N=bw+bx*L
aU=7
bz=int32(uint32(aS+N+aU)>>(uint(t)%32))
*_u8(a,uint32(aP)+3)=uint8(bz)
aV=1
bA=int32(*_u8(a,uint32(J+aV)))
bB=int32(*_u8(a,uint32(I+aV)))
O=s+t
aW=N*L
bC=int32(uint32(ag+aW+aT)>>(uint(t)%32))
*_u8(a,uint32(O))=uint8(bC)
ah=bA+bB*L
bD=int32(uint32(aW+ah+aU)>>(uint(t)%32))
*_u8(a,uint32(s+5))=uint8(bD)
aX=aR-K
if aX!=0{I=I+K
s=O
aP=O
ag=ah
J=J+K
aQ=N
aR=aX
continue
}
break
break
}
ai=O
P=ah
aj=N
ak=s+6
}
}
al=4
bE=int32(uint32(aj+P*3+8)>>(uint(al)%32))
*_u8(a,uint32(ak))=uint8(bE)
aY=2
bF=int32(uint32(P<<(uint(aY)%32)+al)>>(uint(al)%32))
*_u8(a,uint32(ai)+3)=uint8(bF)
aZ=R+aY
bG= *_i32(a,uint32(l0)+312)
if aZ<bG{R=aZ
S=S+1
continue
}
break
break
}
}else{}
return
}
func Fn30671(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,R,S,T,g,U,V,W,p,X,Y,Z,q,r,s,t int32
var h,u,v,w,i,aa,x,y,e,ab,ac,z,ad,c,j,f int32
var b,ae,d,af,ag,ah,ai,aj,ak,al,A,am,an,ao,ap,aq int32
var ar,as,at,B,au,av,aw,ax,ay,az,aA,aB,C,D,aC,aD int32
var aE,aF,aG,aH,aI,aJ,E,aK,k,F,G,H,aL,aM,aN,aO int32
var l,I,aP,aQ,aR,aS,J,K,L,aT,N,O,n,aU,P,aV int32
var Q,aW,aX,aY int32
var aZ int64
o=0
R=m.G0
S=m.G4
if R-S<65536{goto d
}
T=m.G0
m.G0=T-32
g= *_i32(a,uint32(l0)+460)
aZ= *_i64(a,uint32(g)+20)
*_i64(a,uint32(l0)+132)=base.I64_rotl(aZ,int64(32))
U= *_i32(a,uint32(l0)+88)
switch U{case 0:goto e
case 1:goto f
case 2:goto g
default:}
Q= *_i32(a,uint32(l0))
*_i32(a,uint32(Q)+20)=48
aW= *_i32(a,uint32(Q))
m.T0[aW].(func(*base.Module,int32))(m,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
a:aY=m.G0
m.G0=aY+32
return
d:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(g)+88)=0
*_i32(a,uint32(g)+4)=19588
H=g+72
aL= *_i32(a,uint32(g)+72)
if aL!=0{goto h
}
aN= *_i32(a,uint32(l0)+120)
if aN<=0{goto a
}
aO= *_i32(a,uint32(l0)+112)
l=H
I=o
i:aP= *_i32(a,uint32(l0)+4)
aQ= *_i32(a,uint32(aP)+4)
aR=m.T0[aQ].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,aO<<1+4)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
*_i32(a,uint32(l))=aR
J=I+1
K= *_i32(a,uint32(l0)+120)
if J<K{l=l+4
I=J
goto i
}
L=K
j:if L<=0{goto a
}
aT= *_i32(a,uint32(l0)+112)
N=aT<<1+4
O=0
n=H
k:aU= *_i32(a,uint32(n))
if N!=0{goto l
}
m:P=O+1
aV= *_i32(a,uint32(l0)+120)
if P<aV{O=P
n=n+4
goto k
}
goto a
f: *_i32(a,uint32(g)+52)=0
W= *_i32(a,uint32(l0)+120)
if W==3{goto n
}
p=19587
o: *_i32(a,uint32(g)+4)=p
X= *_i32(a,uint32(g)+32)
if X==0{goto p
}
q:Z= *_i32(a,uint32(g)+56)
if Z!=0{goto a
}
q= *_i32(a,uint32(l0)+120)
if q<=0{goto a
}
r= *_i32(a,uint32(l0)+460)
s=r+56
t=q
h=o
r:u=h<<2
v= *_i32(a,uint32(r+36+u))
if h==0{goto c
}
w=h
i=s
s:aa= *_i32(a,uint32(i-20))
if aa!=v{goto t
}
y= *_i32(a,uint32(i))
if y!=0{k=t
F=y
goto u
}
c:e=v<<9-512
ab= *_i32(a,uint32(l0)+4)
ac= *_i32(a,uint32(ab))
z=m.T0[ac].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,1024)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
c=25721344
j=0
v:f=j+z
b=255
ae=int32(*_u8(a,uint32(c)))
d=1
af=base.I32_div_s((b-ae<<(uint(d)%32))*b,e)
*_i32(a,uint32(f))=af
ag=int32(*_u8(a,uint32(c+15)))
ah=base.I32_div_s((b-ag<<(uint(d)%32))*b,e)
*_i32(a,uint32(f+60))=ah
ai=int32(*_u8(a,uint32(c+14)))
aj=base.I32_div_s((b-ai<<(uint(d)%32))*b,e)
*_i32(a,uint32(f+56))=aj
ak=int32(*_u8(a,uint32(c+13)))
al=base.I32_div_s((b-ak<<(uint(d)%32))*b,e)
*_i32(a,uint32(f+52))=al
A=12
am=int32(*_u8(a,uint32(c+A)))
an=base.I32_div_s((b-am<<(uint(d)%32))*b,e)
*_i32(a,uint32(f+48))=an
ao=int32(*_u8(a,uint32(c+11)))
ap=base.I32_div_s((b-ao<<(uint(d)%32))*b,e)
*_i32(a,uint32(f+44))=ap
aq=int32(*_u8(a,uint32(c+10)))
ar=base.I32_div_s((b-aq<<(uint(d)%32))*b,e)
*_i32(a,uint32(f+40))=ar
as=int32(*_u8(a,uint32(c+9)))
at=base.I32_div_s((b-as<<(uint(d)%32))*b,e)
*_i32(a,uint32(f+36))=at
B=8
au=int32(*_u8(a,uint32(c+B)))
av=base.I32_div_s((b-au<<(uint(d)%32))*b,e)
*_i32(a,uint32(f+32))=av
aw=int32(*_u8(a,uint32(c+7)))
ax=base.I32_div_s((b-aw<<(uint(d)%32))*b,e)
*_i32(a,uint32(f+28))=ax
ay=int32(*_u8(a,uint32(c+6)))
az=base.I32_div_s((b-ay<<(uint(d)%32))*b,e)
*_i32(a,uint32(f+24))=az
aA=int32(*_u8(a,uint32(c+5)))
aB=base.I32_div_s((b-aA<<(uint(d)%32))*b,e)
*_i32(a,uint32(f+20))=aB
C=16
D=4
aC=int32(*_u8(a,uint32(c+D)))
aD=base.I32_div_s((b-aC<<(uint(d)%32))*b,e)
*_i32(a,uint32(f+C))=aD
aE=int32(*_u8(a,uint32(c+3)))
aF=base.I32_div_s((b-aE<<(uint(d)%32))*b,e)
*_i32(a,uint32(f+A))=aF
aG=int32(*_u8(a,uint32(c+2)))
aH=base.I32_div_s((b-aG<<(uint(d)%32))*b,e)
*_i32(a,uint32(f+B))=aH
aI=int32(*_u8(a,uint32(c+d)))
aJ=base.I32_div_s((b-aI<<(uint(d)%32))*b,e)
*_i32(a,uint32(f+D))=aJ
E=j- -64
if E!=1024{c=c+C
j=E
goto v
}
aK= *_i32(a,uint32(l0)+120)
k=aK
F=z
u: *_i32(a,uint32(s+u))=F
G=h+1
if G<k{t=k
h=G
goto r
}
goto a
e:V= *_i32(a,uint32(l0)+120)
if V!=3{*_i32(a,uint32(g)+4)=19585
goto a
}
*_i32(a,uint32(g)+4)=19584
goto a
n:p=19586
goto o
p:Fn30672(m,l0)
a=m.M
Y=m.ExcPending
if Y==0{goto q
}
b:return
t:x=w-1
if x!=0{w=x
i=i+4
goto s
}
goto c
h:aM= *_i32(a,uint32(l0)+120)
L=aM
goto j
l:base.MemoryFill(m,aU,int32(0),N)
goto m
}
func Fn30678(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,S,T,U,h,V,W,X,q,Y,Z,aa,r,s,t,u int32
var i,v,w,x,j,ab,y,z,d,ac,ad,A,ae,b,k,e int32
var f,af,c,g,ag,ah,ai,aj,ak,al,am,B,an,ao,ap,aq int32
var ar,as,at,au,C,av,aw,ax,ay,az,aA,aB,aC,D,E,aD int32
var aE,aF,aG,aH,aI,aJ,aK,F,aL,l,G,H,I,aM,aN,aO int32
var aP,n,J,aQ,aR,aS,aT,K,L,N,aU,O,P,o,aV,Q int32
var aW,R,aX,aY,aZ int32
var a0 int64
p=0
S=m.G0
T=m.G4
if S-T<65536{goto d
}
U=m.G0
m.G0=U-32
h= *_i32(a,uint32(l0)+460)
a0= *_i64(a,uint32(h)+20)
*_i64(a,uint32(l0)+132)=base.I64_rotl(a0,int64(32))
V= *_i32(a,uint32(l0)+88)
switch V{case 0:goto e
case 1:goto f
case 2:goto g
default:}
R= *_i32(a,uint32(l0))
*_i32(a,uint32(R)+20)=48
aX= *_i32(a,uint32(R))
m.T0[aX].(func(*base.Module,int32))(m,l0)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
a:aZ=m.G0
m.G0=aZ+32
return
d:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(h)+88)=0
*_i32(a,uint32(h)+8)=19596
I=h+72
aM= *_i32(a,uint32(h)+72)
if aM!=0{goto h
}
aO= *_i32(a,uint32(l0)+120)
if aO<=0{goto a
}
aP= *_i32(a,uint32(l0)+112)
n=I
J=p
i:aQ= *_i32(a,uint32(l0)+4)
aR= *_i32(a,uint32(aQ)+4)
aS=m.T0[aR].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,aP<<2+8)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
*_i32(a,uint32(n))=aS
K=J+1
L= *_i32(a,uint32(l0)+120)
if K<L{n=n+4
J=K
goto i
}
N=L
j:if N<=0{goto a
}
aU= *_i32(a,uint32(l0)+112)
O=aU<<2+8
P=0
o=I
k:aV= *_i32(a,uint32(o))
if O!=0{goto l
}
m:Q=P+1
aW= *_i32(a,uint32(l0)+120)
if Q<aW{P=Q
o=o+4
goto k
}
goto a
f: *_i32(a,uint32(h)+52)=0
X= *_i32(a,uint32(l0)+120)
if X==3{goto n
}
q=19595
o: *_i32(a,uint32(h)+8)=q
Y= *_i32(a,uint32(h)+32)
if Y==0{goto p
}
q:aa= *_i32(a,uint32(h)+56)
if aa!=0{goto a
}
r= *_i32(a,uint32(l0)+120)
if r<=0{goto a
}
s= *_i32(a,uint32(l0)+460)
t=s+56
u=r
i=p
r:v=i<<2
w= *_i32(a,uint32(s+36+v))
if i==0{goto c
}
x=i
j=t
s:ab= *_i32(a,uint32(j-20))
if ab!=w{goto t
}
z= *_i32(a,uint32(j))
if z!=0{l=u
G=z
goto u
}
c:d=w<<9-512
ac= *_i32(a,uint32(l0)+4)
ad= *_i32(a,uint32(ac))
A=m.T0[ad].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,1024)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
b=25721840
k=0
v:e=k+A
f=255
af=int32(*_u8(a,uint32(b)))
c=1
g=4095
ag=base.I32_div_s((f-af<<(uint(c)%32))*g,d)
*_i32(a,uint32(e))=ag
ah=int32(*_u8(a,uint32(b+15)))
ai=base.I32_div_s((f-ah<<(uint(c)%32))*g,d)
*_i32(a,uint32(e+60))=ai
aj=int32(*_u8(a,uint32(b+14)))
ak=base.I32_div_s((f-aj<<(uint(c)%32))*g,d)
*_i32(a,uint32(e+56))=ak
al=int32(*_u8(a,uint32(b+13)))
am=base.I32_div_s((f-al<<(uint(c)%32))*g,d)
*_i32(a,uint32(e+52))=am
B=12
an=int32(*_u8(a,uint32(b+B)))
ao=base.I32_div_s((f-an<<(uint(c)%32))*g,d)
*_i32(a,uint32(e+48))=ao
ap=int32(*_u8(a,uint32(b+11)))
aq=base.I32_div_s((f-ap<<(uint(c)%32))*g,d)
*_i32(a,uint32(e+44))=aq
ar=int32(*_u8(a,uint32(b+10)))
as=base.I32_div_s((f-ar<<(uint(c)%32))*g,d)
*_i32(a,uint32(e+40))=as
at=int32(*_u8(a,uint32(b+9)))
au=base.I32_div_s((f-at<<(uint(c)%32))*g,d)
*_i32(a,uint32(e+36))=au
C=8
av=int32(*_u8(a,uint32(b+C)))
aw=base.I32_div_s((f-av<<(uint(c)%32))*g,d)
*_i32(a,uint32(e+32))=aw
ax=int32(*_u8(a,uint32(b+7)))
ay=base.I32_div_s((f-ax<<(uint(c)%32))*g,d)
*_i32(a,uint32(e+28))=ay
az=int32(*_u8(a,uint32(b+6)))
aA=base.I32_div_s((f-az<<(uint(c)%32))*g,d)
*_i32(a,uint32(e+24))=aA
aB=int32(*_u8(a,uint32(b+5)))
aC=base.I32_div_s((f-aB<<(uint(c)%32))*g,d)
*_i32(a,uint32(e+20))=aC
D=16
E=4
aD=int32(*_u8(a,uint32(b+E)))
aE=base.I32_div_s((f-aD<<(uint(c)%32))*g,d)
*_i32(a,uint32(e+D))=aE
aF=int32(*_u8(a,uint32(b+3)))
aG=base.I32_div_s((f-aF<<(uint(c)%32))*g,d)
*_i32(a,uint32(e+B))=aG
aH=int32(*_u8(a,uint32(b+2)))
aI=base.I32_div_s((f-aH<<(uint(c)%32))*g,d)
*_i32(a,uint32(e+C))=aI
aJ=int32(*_u8(a,uint32(b+c)))
aK=base.I32_div_s((f-aJ<<(uint(c)%32))*g,d)
*_i32(a,uint32(e+E))=aK
F=k- -64
if F!=1024{b=b+D
k=F
goto v
}
aL= *_i32(a,uint32(l0)+120)
l=aL
G=A
u: *_i32(a,uint32(t+v))=G
H=i+1
if H<l{u=l
i=H
goto r
}
goto a
e:W= *_i32(a,uint32(l0)+120)
if W!=3{*_i32(a,uint32(h)+8)=19593
goto a
}
*_i32(a,uint32(h)+8)=19592
goto a
n:q=19594
goto o
p:Fn30679(m,l0)
a=m.M
Z=m.ExcPending
if Z==0{goto q
}
b:return
t:y=x-1
if y!=0{x=y
j=j+4
goto s
}
goto c
h:aN= *_i32(a,uint32(l0)+120)
N=aN
goto j
l:base.MemoryFill(m,aV,int32(0),O)
goto m
}
func Fn31085(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var h,O,P,f,i,Q,R,w,x,g,o,S,d,p,T,j int32
var ap,aq,ar,as,q,r,y,at,z,A,U,a7,s,B,V,C int32
var au,av,aw,ax,ay,az,a,t,k,aA,aB,aC,D,e,E,W int32
var X,a8,Y,aD,aE,a9,aF,aG,ba,aH,Z,aI,u,l,aa,ab int32
var aJ,aK,ac,aL,aM,bb,ad,bc,ae,af,aN,F,bd,ag,ah,be int32
var ai,aO,aj,bf,ak,aP,G,bg,bh,al,v,H,bi,bj,n,I int32
var J,bk,am,bl,an,aQ,bm,aR,aS,b,aT,aU,aV int32
var ao,aW,aX,bn,aY,K,aZ,a0,bo,a1,L,a2,a3,bp,a4,N int64
var a5,a6,bq int64
_,_,_=a9,ba,bj
h=0
if l3!=0{goto n
}
o:O=l0
P=4
f=h
i=h
Q=h
R=h
c:w=O
x=P
g=Q
o=R
p:if x==0{goto q
}
S=w+1
if uint32(w+2)<=uint32(l1){d=S
goto b
}
if uint32(l1)<uint32(S){d=S
goto b
}
b=0
a:if o!=0{goto r
}
aT=b
s:return aT
n: *(*int32)(unsafe.Add(c,uint32(l3)))=0
goto o
d:w=d
x=p
g=aU
o=aV
goto p
b:p=4-x
T=int32(*(*uint8)(unsafe.Add(c,uint32(d))))
j=int32(uint32(T)>>(uint(x)%32))&15
if j==14{goto t
}
if uint32(j)<=9{goto u
}
if j!=10{ax=T
ay=d
az=p
a=f
t=j
k=h
aA=g
goto e
}
aq=T
ar=d
as=p
q=f
r=h
y=g
v:at=aq
z=ar
A=as
w:if A==0{goto x
}
U=z+1
if uint32(z+2)<=uint32(l1){goto f
}
if uint32(l1)<uint32(U){goto f
}
b=0
goto a
q:d=w
goto b
t:aU=g
aV=1
goto d
u:if base.B2i32(f<214748364)==0{goto y
}
ap=0
if f|j==ap{O=d
P=p
f=ap
Q=g
R=o
goto c
}
O=d
P=p
f=j+f*10
i=i+1
Q=g
R=o
goto c
y:aU=g+1
aV=o
goto d
e:if uint32(t-11)<=1{goto z
}
Z=0
if a==Z{b=Z
goto a
}
aI=Z
A:u=l2+aA+aI
if l3!=0{goto B
}
G=u+i
if 5<G{goto C
}
if G< -5{goto g
}
if 0<=G{goto D
}
bg= *(*int32)(unsafe.Add(c,uint32(25731392-G<<2)))
bh=base.I32_div_s(a,bg)
al=bh
v=k+i
E:H=10
bi=base.I32_div_s(al,H)
bj=base.B2i32(v==H)
if v==H{goto F
}
n=al
G:if v==H{goto H
}
I=v
I:if 0<I{goto J
}
bm= *(*int32)(unsafe.Add(c,uint32(25731392-I<<2)))
aR=bm*n
if 32767<aR{goto K
}
aS=aR<<16
L:b=aS
goto a
h:aq=s
ar=B
as=V
q=aw
r=au
y=av
goto v
M:au=r+1
av=y
aw=C+q*10
goto h
i:V=4-A
C=int32(uint32(s&255)>>(uint(A)%32))&15
if 9<uint32(C){goto N
}
if q|C==0{goto O
}
if base.B2i32(q<214748364)&base.B2i32(r<9)==0{at=s
z=B
A=V
goto w
}
goto M
x:s=at
B=z
goto i
f:a7=int32(*(*uint8)(unsafe.Add(c,uint32(U))))
s=a7
B=U
goto i
N:ax=s
ay=B
az=V
a=q
t=C
k=r
aA=y
goto e
O:au=r
av=y-1
aw=0
goto h
g:b=0
goto a
z:aB=0
aC=ax
D=ay
e=aB
E=az
W=aB
P:if E==0{goto Q
}
X=D+1
if uint32(D+2)<=uint32(l1){goto j
}
if uint32(l1)<uint32(X){goto j
}
b=0
goto a
R:if a==0{goto S
}
ba=base.B2i32(t==12)
if W==0{goto T
}
if t==12{goto g
}
b=2147483647
goto a
k:aE=int32(uint32(Y&255)>>(uint(E)%32))&15
if uint32(aE)<=9{goto U
}
goto R
Q:Y=aC
aD=D
goto k
j:a8=int32(*(*uint8)(unsafe.Add(c,uint32(X))))
Y=a8
aD=X
goto k
U:a9=base.B2i32(1000<e)
if 1000<e{goto V
}
aF=aE+e*10
W:if 1000<e{goto X
}
aG=W
Y:aC=Y
D=aD
e=aF
E=4-E
W=aG
goto P
V:aF=e
goto W
X:aG=1
goto Y
S:b=0
goto a
T:if t==12{goto Z
}
aH=e
aa:aI=aH
goto A
Z:aH=0-e
goto aa
B:l=u+i
aa=k+i
if aa<=5{goto ab
}
aN=aa<<2
F= *(*int32)(unsafe.Add(c,uint32(aN)+uint32(_consts[133])))
bd=base.I32_div_s(a,F)
if 32768<=bd{goto ac
}
aj=0
a1=base.I64_extend_i32_s(F)
bf=base.B2i32(F<aj)
if F<aj{goto ad
}
L=a1
ae:if L==0{goto af
}
a2=base.I64_extend_i32_s(a)
if a<0{goto ag
}
a3=a2
ah:bp=base.I64_div_u_s(a3<<16+int64(uint64(L)>>1),L)
ak=base.I32_wrap_i64(bp)
ai:if base.B2i32(a<0)^bf!=0{goto aj
}
aP=ak
ak: *(*int32)(unsafe.Add(c,uint32(l3)))=l-5
b=aP
goto a
ab:if 32768<=a{goto al
}
if l<=0{goto l
}
aK=5
if uint32(aK)<=uint32(l){goto am
}
ac=l
an:aL=ac-aa
if aL<=0{goto l
}
aM=l-ac
bb= *(*int32)(unsafe.Add(c,uint32(aL<<2)+uint32(_consts[134])))
ad=bb*a
if ad<32768{ae=ad
af=aM
goto m
}
bc=base.I32_div_u_s(ad,int32(10))
ae=bc
af=aM+1
m: *(*int32)(unsafe.Add(c,uint32(l3)))=af
b=ae<<16
goto a
al:ao=base.I64_extend_i32_s(int32(10))
if ao==0{goto ao
}
aW=base.I64_extend_i32_s(a)
if a<0{goto ap
}
aX=aW
aq:bn=base.I64_div_u_s(aX<<16+int64(uint64(ao)>>1),ao)
ab=base.I32_wrap_i64(bn)
ar:if base.B2i32(a<0)^0!=0{goto as
}
aJ=ab
at: *(*int32)(unsafe.Add(c,uint32(l3)))=u-k+1
b=aJ
goto a
ao:ab=2147483647
goto ar
ap:aX=0-aW
goto aq
as:aJ=0-ab
goto at
l:ae=a
af=u-k
goto m
am:ac=aK
goto an
ac:ag= *(*int32)(unsafe.Add(c,uint32(aN)+uint32(_consts[135])))
ah=0
aY=base.I64_extend_i32_s(ag)
be=base.B2i32(ag<ah)
if ag<ah{goto au
}
K=aY
av:if K==0{goto aw
}
aZ=base.I64_extend_i32_s(a)
if a<0{goto ax
}
a0=aZ
ay:bo=base.I64_div_u_s(a0<<16+int64(uint64(K)>>1),K)
ai=base.I32_wrap_i64(bo)
az:if base.B2i32(a<0)^be!=0{goto aA
}
aO=ai
aB: *(*int32)(unsafe.Add(c,uint32(l3)))=l-4
b=aO
goto a
au:K=0-aY
goto av
aw:ai=2147483647
goto az
ax:a0=0-aZ
goto ay
aA:aO=ah-ai
goto aB
ad:L=0-a1
goto ae
af:ak=2147483647
goto ai
ag:a3=0-a2
goto ah
aj:aP=aj-ak
goto ak
C:b=2147483647
goto a
D:al=a
v=k-u
goto E
F:n=bi
goto G
H:I=9
goto I
J:J= *(*int32)(unsafe.Add(c,uint32(I<<2)+uint32(_consts[134])))
bk=base.I32_div_s(n,J)
if 32767<bk{goto aC
}
am=0
a4=base.I64_extend_i32_s(J)
bl=base.B2i32(J<am)
if J<am{goto aD
}
N=a4
aE:if N==0{goto aF
}
a5=base.I64_extend_i32_s(n)
if n<0{goto aG
}
a6=a5
aH:bq=base.I64_div_u_s(a6<<16+int64(uint64(N)>>1),N)
an=base.I32_wrap_i64(bq)
aI:if base.B2i32(n<0)^bl!=0{goto aJ
}
aQ=an
aK:b=aQ
goto a
aC:b=0
goto a
aD:N=0-a4
goto aE
aF:an=2147483647
goto aI
aG:a6=0-a5
goto aH
aJ:aQ=am-an
goto aK
K:aS=2147483647
goto L
r:aT=0-b
goto s
}
func Fn31218(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var V,W,X,Y,Z,B,aa,ab,ac,r,ad,ae,af,ag,k,ah int32
var ai,C,s,t,aj,ak,d,al,h,am,an,ao,ap,D,aq,E int32
var F,ar,u,as,G,at,H,au,av,aw,I,J,K,L,v,N int32
var w,x,O,e,l,y,i,n,o,f,ax,z,P,Q,ay,az int32
var aA,aB,c,aC,aD,b,aE,A,aF,aG,g,p,aH,aI,aJ,aK int32
var q,R,aL,aM,S,aN,aO,T,aP,aQ,j,U int32
V= *_i32(a,uint32(l1)+168)
if uint32(V)<uint32(l0+4){goto m
}
n:X= *_i32(a,uint32(l1)+168)
Y=int32(*_u8(a,uint32(l0)+3))
Z=int32(*_u8(a,uint32(l0)+2))
B=Y|Z<<8
if uint32(X)<uint32(l0+B){goto o
}
r=B
p:ad= *_i32(a,uint32(l1)+168)
if uint32(r)<uint32(ad-l0){goto q
}
k=r
r:if uint32(k)<=15{goto s
}
t:ai=int32(*_u8(a,uint32(l0)+6))
C=ai<<8
s=int32(*_u8(a,uint32(l0)+7))
t=C|s
aj= *_i32(a,uint32(l1)+172)
if uint32(aj)<2{goto h
}
if s&1==0{goto h
}
Fn30746(m,l1,8)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
h:d=t&65534
if uint32(k)<uint32(d<<2+16){goto u
}
v:h=int32(uint32(t)>>1)
am= *_i32(a,uint32(l1)+172)
if uint32(am)<2{goto i
}
an=int32(*_u8(a,uint32(l0)+12))
ao=int32(*_u8(a,uint32(l0)+10))
ap=int32(*_u8(a,uint32(l0)+11))
D=int32(*_u8(a,uint32(l0)+9))
aq=int32(*_u8(a,uint32(l0)+8))
E=D|aq<<8
F=int32(*_u8(a,uint32(l0)+13))
if(F|D)&1!=0{goto w
}
x:u=int32(uint32(E)>>1)
if uint32(h)<uint32(u){goto e
}
if uint32(E&65534)<uint32(h){goto e
}
if int32(uint32(an<<8|F)>>1)+u!=h{goto e
}
if u==int32(1)<<(uint(ao<<8|ap)%32){goto i
}
e:Fn30746(m,l1,8)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
i:G=l0+14
at= *_i32(a,uint32(l1)+172)
if uint32(at)<2{goto j
}
H=d+G
au=int32(*_u8(a,uint32(H-2)))
av=int32(*_u8(a,uint32(H-1)))
if au<<8|av==65535{goto j
}
Fn30746(m,l1,8)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
j:if h==0{goto y
}
I=l0+d+16
J=I+d
K=J+d
L=K+d
v=1
N=h-v
w=0
x=w
O=w
e=K
l=G
y=int32(uint32(s+C)>>(uint(v)%32))*6+l0+17
i=w
n=I
o=J
f=0
z:ax=int32(*_u8(a,uint32(e)))
z=8
P=ax<<(uint(z)%32)
Q=int32(*_u8(a,uint32(e)+1))
ay=int32(*_u8(a,uint32(o)))
az=int32(*_u8(a,uint32(o)+1))
aA=int32(*_u8(a,uint32(l)+1))
aB=int32(*_u8(a,uint32(l)))
c=aA|aB<<(uint(z)%32)
aC=int32(*_u8(a,uint32(n)+1))
aD=int32(*_u8(a,uint32(n)))
b=aC|aD<<(uint(z)%32)
if uint32(c)<uint32(b){goto A
}
B:A=P|Q
if i==0{g=f
goto c
}
if uint32(x)<uint32(b){g=f
goto c
}
aF= *_i32(a,uint32(l1)+172)
if aF!=0{goto C
}
if base.B2i32(uint32(O)<=uint32(b))&base.B2i32(uint32(x)<=uint32(c))==0{goto D
}
g=f|2
c:if A==0{goto b
}
if A!=65535{goto E
}
aP= *_i32(a,uint32(l1)+172)
if 1<uint32(aP){goto f
}
if i!=N{goto f
}
if b!=65535{goto f
}
if c==65535{goto b
}
f:Fn30746(m,l1,8)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
b:j=2
U=i+1
if U!=int32(uint32(t)>>(uint(v)%32)){x=c
O=b
e=e+j
l=l+j
y=y+j
i=U
n=n+j
o=o+j
f=g
goto z
}
return g
m:Fn30746(m,l1,8)
a=m.M
W=m.ExcPending
if W==0{goto n
}
a:return 0
o:aa= *_i32(a,uint32(l1)+172)
if aa!=0{goto F
}
G:ac= *_i32(a,uint32(l1)+168)
r=ac-l0
goto p
F:Fn30746(m,l1,8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto G
q:ae= *_i32(a,uint32(l1)+172)
if 2<=uint32(ae){goto H
}
I:ag= *_i32(a,uint32(l1)+168)
k=ag-l0
goto r
H:Fn30746(m,l1,8)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto I
s:Fn30746(m,l1,8)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto t
u:Fn30746(m,l1,8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto v
w:Fn30746(m,l1,8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto x
y:return 0
A:Fn30746(m,l1,8)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto B
C:Fn30746(m,l1,8)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
g=f
goto c
D:g=f|1
goto c
E:p=A+e
aH= *_i32(a,uint32(l1)+172)
if aH!=0{goto J
}
if i!=N{goto k
}
if b!=65535{goto k
}
if c==65535{goto d
}
k:if uint32(p)<uint32(L){goto g
}
aI= *_i32(a,uint32(l1)+168)
if uint32(p+(c-b)<<1+2)<=uint32(aI){goto d
}
g:Fn30746(m,l1,8)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
d:aK= *_i32(a,uint32(l1)+172)
if aK==0{goto b
}
if uint32(c)<=uint32(b){goto b
}
q=P+Q
R=b
K:aL=int32(*_u8(a,uint32(q+y)))
aM=int32(*_u8(a,uint32(q+e)))
S=aL|aM<<8
if S==0{goto l
}
aN= *_i32(a,uint32(l1)+180)
if uint32((S+(ay<<8|az))&65535)<uint32(aN){goto l
}
Fn30746(m,l1,16)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
l:T=R+1
if uint32(T)<uint32(c){q=q+2
R=T
goto K
}
goto b
J:if uint32(p)<uint32(L){goto g
}
if uint32(l0+k)<uint32(p+(c-b)<<1+2){goto g
}
goto d
goto d
}
func Fn32696(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ah,ai,aj,ak,A,B,al,am,C,D,r,E,F,an,ao,ap int32
var G,H,aq,ar,s,as,at,au,av,I,J,k,aw,ax,K,ay int32
var L,N,O,az,aA,aB,P,c,f,aC,Q,R,S,aD,aE,aF int32
var aG,aH,aI,aJ,aK,l,t,T,aL,aM,aN,aO,U,g,V,n int32
var u,aP,W,X,aQ,Y,v,Z,aa,o,aR,aS,b,d,w,aT int32
var aU,aV,aW,x,aX,aY,aZ,a0,ab,ac,ad,ae,a1,a2,h,y int32
var i,p,a3,a4,a5,a6,af,a7,a8,a9,ba,bb,bc,bd,be,bf int32
var bg,bh,bi,bj,bk,bl,bm,bn,e,bo,bp,bq,br int32
var q,j,z,ag int64
var bs float64
_=bd
ah= *_i32(a,uint32(l2))
if 0<ah{goto c
}
ai=int32(*_u8(a,uint32(l0)+36))
if ai&1!=0{goto c
}
aj= *_i32(a,uint32(l0))
switch aj{case 0,9:goto j
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
case 5:goto o
case 6:goto p
case 7:goto q
default:}
base.Wasm_trap_unreachable()
for{}
c:return
b:bo= *_i32(a,uint32(l0)+24)
if bo!=0{goto r
}
e: *_i32(a,uint32(l1)+40)=0-e
goto c
f:e=0
goto b
j: *_i32(a,uint32(l2))=5
goto f
q:bk=int32(*_i16(a,uint32(l0)+16))
bl= *_i32(a,uint32(l0)+32)
Fn32407(m,l1,bk,bl,1,l2)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=int32(*_i16(a,uint32(l0)+18))
e=bn
goto b
p:bg=int32(*_i16(a,uint32(l0)+16))
bh= *_i32(a,uint32(l0)+32)
Fn32412(m,l1,bg,bh,l2)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj=int32(*_i16(a,uint32(l0)+18))
e=bj
goto b
o:q= *_i64(a,uint32(l0)+8)
o=int32(*_i16(a,uint32(l0)+16))
aR= *_i32(a,uint32(l0)+32)
aS=m.G0
b=aS-160
m.G0=b
d=b+96
j=0
*_i64(a,uint32(d)+8)=j
w=0
*_u8(a,uint32(d)+4)=uint8(w)
*_u16(a,uint32(d)+16)=uint16(w)
*_i64(a,uint32(d)+24)=j
*_i64(a,uint32(d)+32)=j
*_i64(a,uint32(d)+40)=j
*_i64(a,uint32(d)+48)=j
*_u16(a,uint32(d)+56)=uint16(w)
*_i32(a,uint32(d))=25855028
aT=int32(*_u8(a,uint32(b)+152))
if aT==1{goto s
}
t:x=0
*_i32(a,uint32(b)+140)=x
*_i32(a,uint32(b)+128)=x
z=0
*_i64(a,uint32(b)+120)=z
*_i64(a,uint32(b)+144)=z
*_i64(a,uint32(b)+104)=z
*_u16(a,uint32(b)+112)=uint16(x)
if 9223372036854775809<=uint64(q){goto u
}
if q==0{goto g
}
ag=q
v:Fn32404(m,b+96,ag)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn32402(m,b+96)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(b)+108)
if a0==0{goto g
}
ab= *_i32(a,uint32(b)+104)
ac=ab+o
*_i32(a,uint32(b+104))=ac
ad= *_i32(a,uint32(b)+128)
ae=ad+o
*_i32(a,uint32(b+128))=ae
if(base.B2i32(o<0)^base.B2i32(ac<ab)|(base.B2i32(o<0)^base.B2i32(ae<ad)))&255==0{a1= *_i32(a,uint32(b)+104)
a2= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b+8))=a1+a2
}
g:h=b+8
y=0
*_u8(a,uint32(h)+8)=uint8(y)
*_i32(a,uint32(h)+4)=34
*_i32(a,uint32(h))=b+20
i=b+68
*_u8(a,uint32(i)+24)=uint8(y)
*_i64(a,uint32(i)+16)=8927
*_i64(a,uint32(i)+8)=11884901889
*_i64(a,uint32(i))=4294967291705032713
*_i32(a,uint32(i)+12)=3
*_i32(a,uint32(h)+76)=y
p=Fn32405(m,b+96,h,l2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(l2))
if 0<a4{goto d
}
Fn32406(m,l1,p,l2)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(l2))
if 0<a6{goto d
}
af=0
Fn32407(m,l1,af,aR,af,l2)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(l2))
if 0<a8{goto d
}
Fn32408(m,l1,p,l2)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
d:ba=int32(*_u8(a,uint32(p)+8))
if ba!=0{goto w
}
x:bd=Fn32393(m,b+96)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
m.G0=b+160
bf=int32(*_i16(a,uint32(l0)+18))
e=bf
goto b
n:L=int32(*_i16(a,uint32(l0)+10))
N= -1
O=int32(*_i16(a,uint32(l0)+14))
if O!=N{goto y
}
c= -2147483648
z:if L==N{goto A
}
f=0-L
B:aC= *_i32(a,uint32(l0)+16)
if aC==0{goto C
}
if c<f{goto D
}
R=c
E:S=R
F:aD= *_i32(a,uint32(l1)+12)
if aD==0{l=c
goto h
}
aE= *_i32(a,uint32(l1)+8)
aF= *_i32(a,uint32(l1)+12)
aG= *_i32(a,uint32(l0)+32)
Fn32412(m,l1,S,aG,l2)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(l1)+12)
if aI==0{l=c
goto h
}
aJ= *_i32(a,uint32(l1)+8)
aK= *_i32(a,uint32(l1)+12)
l=c+base.B2i32(c==f)&base.B2i32(aJ+aK-1!=aE+aF-1)
h:t=0
T=int32(*_i16(a,uint32(l0)+8))
aL=int32(*_i16(a,uint32(l0)+12))
aM= *_i32(a,uint32(l1)+12)
if base.B2i32(aM==t)==0{goto G
}
U=t
H:if T!=0{goto I
}
g=2147483647
J:V=1
n=U-aL+V
u=0
aP=int32(*_u8(a,uint32(l0)+20))
if aP==V{goto K
}
if f<l{goto L
}
X=n
M:aQ= *_i32(a,uint32(l0)+16)
if aQ==0{v=X
goto i
}
if f<l{goto N
}
Y=g
O:v=Y
i:Z=u-v
if Z<u{goto P
}
aa=Z
Q:e=aa
goto b
m:F=int32(*_i16(a,uint32(l0)+14))
if F== -1{goto R
}
an= *_i32(a,uint32(l1)+12)
if an==0{goto S
}
ao= *_i32(a,uint32(l1)+8)
ap= *_i32(a,uint32(l1)+12)
G=ao+ap-1
T:H=G-F+1
U:aq= *_i32(a,uint32(l0)+32)
Fn32412(m,l1,H,aq,l2)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
s=0
as=int32(*_i16(a,uint32(l0)+12))
at= *_i32(a,uint32(l1)+12)
if at==s{goto V
}
au= *_i32(a,uint32(l1)+8)
av= *_i32(a,uint32(l1)+12)
I=au+av-1^ -1
W:J=as+I
if J<s{goto X
}
k=J
Y:aw= *_i32(a,uint32(l1)+12)
if base.B2i32(aw==0)==0{e=k
goto b
}
ax=int32(*_i16(a,uint32(l0)+12))
if ax<=0{e=k
goto b
}
K=1
ay= *_i32(a,uint32(l1)+36)
if ay<K{goto Z
}
aa:e=k
goto b
l:A=int32(*_i16(a,uint32(l0)+10))
if A== -1{goto ab
}
B=0-A
ac:al= *_i32(a,uint32(l0)+32)
Fn32412(m,l1,B,al,l2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
C=0
D=int32(*_i16(a,uint32(l0)+8))
if D!=0{goto ad
}
r= -2147483647
ae:if r<C{goto af
}
E=r
ag:e=E
goto b
k:Fn32434(m,l1)
a=m.M
ak=m.ExcPending
if ak==0{goto f
}
a:return
ab:B= -2147483648
goto ac
ad:r=D
goto ae
af:E=C
goto ag
R:H= -2147483648
goto U
S:G=0
goto T
V:I= -1
goto W
X:k=s
goto Y
Z: *_i32(a,uint32(l1)+36)=K
goto aa
y:az= *_i32(a,uint32(l1)+12)
if az==0{goto ah
}
aA= *_i32(a,uint32(l1)+8)
aB= *_i32(a,uint32(l1)+12)
P=aA+aB-1
ai:c=P-O+1
goto z
ah:P=0
goto ai
A:f= -2147483648
goto B
C:if f<c{goto aj
}
Q=c
ak:S=Q
goto F
aj:Q=f
goto ak
D:R=f
goto E
G:aN= *_i32(a,uint32(l1)+8)
aO= *_i32(a,uint32(l1)+12)
U=aN+aO-1
goto H
I:g=t-T
goto J
K:if g<n{goto al
}
W=n
am:v=W
goto i
al:W=g
goto am
L:X=g
goto M
N:Y=n
goto O
P:aa=u
goto Q
s:aU= *_i32(a,uint32(b)+144)
Fn34280(m,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=0
*_u8(a,uint32(b)+152)=uint8(aW)
goto t
u:aX=1
*_u8(a,uint32(b)+112)=uint8(aX)
ag=0-q
goto v
w:bb= *_i32(a,uint32(p))
Fn34280(m,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto x
r:bp= *_i32(a,uint32(l1))
bq= *_i32(a,uint32(bp)+8)
bs=m.T0[bq].(func(*base.Module,int32,int32)float64)(m,l1,3)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if base.F64_eq(bs,float64(0))!=0{goto c
}
goto e
goto e
}
func Fn32740(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ct,o,a0,a1,cu,a2,cv,cw,e,cx,cy,F,cz,cA,cB,cC int32
var cD,ag,cE,ah,cF,a3,ai,cG,a4,cH,cI,a5,cJ,cK,cL,cM int32
var cN,cO,aj,ak,cP,k,a6,cQ,cR,cS,a7,a8,G,al,cT,a9 int32
var cU,ba,bb,bc,bd,cV,am,be,bf,bg,H,I,cW,J,K,an int32
var cX,c,bh,i,ao,ap,cY,p,cZ,c0,f,c1,aq,bi,ar,L int32
var bj,bk,bl,c2,N,as,bm,at,au,c3,b,av,aw,bn,bo,u int32
var bp,ax,O,ay,c4,bq,br,bs,az,bt,v,P,l,c5,w,bu int32
var aA,aB,x,aC,bv,c6,c7,q,bw,c8,bx,by,c9,Q,aD,bz int32
var bA,aE,bB,R,bC,aF,S,y,z,bD,da,db,bE,bF,bG,r int32
var bH,dc,bI,bJ,dd,T,aG,U,A,bK,bL,V,de,aH,aI,bM int32
var bN,aJ,bO,W,bP,bQ,bR,B,X,df,aK,aL,dg,aM,dh,d int32
var bS,bT,bU,C,di,Y,dj,g,dk,dl,Z,dm,dn,do,dp,dq int32
var aN,dr,aO,ds,bV,aP,dt,bW,du,dv,bX,dw,dx,dy,dz,dA int32
var dB,aQ,aa,ab,bY,dC,bZ,n,b0,dD,dE,b1,dF,dG,aR,dH int32
var ac,dI,dJ,b2,D,b3,b4,b5,dK,b6,dL,dM,dN,b7,b8,dO int32
var dP,j,dQ,dR,h,aS,s,dS,dT,dU,dV,aT,dW,t,aU,ad int32
var b9,ca,cb,ae,dX,aV,dY,cc,cd,dZ,ce,cf,cg,d0,d1,af int32
var ch,ci,cj,ck,d2,cl,aW,cm,cn,aX,E,co,aY,d3,cp,aZ int32
var d4,cq,d5 int32
var d6,cr,d7,d8,cs,d9 int64
_,_=cW,c5
ct=m.G0
o=ct-16
m.G0=o
a0= *_i32(a,uint32(l0)+4)
a1= *_i32(a,uint32(l1)+8)
cu= *_i32(a,uint32(l0))
a2=a1-cu
if a2+1<a0{goto C
}
if a0<=a2{goto D
}
ak=1
*_i32(a,uint32(o)+4)=ak
cP=256
*_u16(a,uint32(o)+12)=uint16(cP)
*_i32(a,uint32(o)+8)=a1
k=o+4
a6=0
cQ=int32(*_u8(a,uint32(l0)+9))
if cQ!=0{G=a6
al=ak
goto k
}
cR= *_i32(a,uint32(l0))
if cR!=1{G=a6
al=ak
goto k
}
cS=int32(*_u8(a,uint32(l0)+8))
a7=cS&112
a8=0
G=base.B2i32(a7==a8)
al=base.B2i32(a7!=a8)
k:cT=int32(*_u8(a,uint32(k)+9))
if cT!=0{goto l
}
a9=1
cU= *_i32(a,uint32(k))
if cU!=a9{goto l
}
ba=int32(*_u8(a,uint32(k)+8))
bb=ba&112
bc=0
if(G|base.B2i32(bb==bc))&1==bc{am=ba
be=a9
goto m
}
if bb!=0{goto E
}
bd=al
F:C=bd
e:if C== -2147483648{goto G
}
Y= *_i32(a,uint32(l2))
if C!=0{aa=Y
goto f
}
if 0<=Y{aa=Y
goto f
}
Fn32742(m,l0,l1,Y,l3)
a=m.M
dj=m.G0
g=dj-32
m.G0=g
dk= *_i32(a,uint32(l1)+8)
dl= *_i32(a,uint32(l1))
Z=dk-dl+1
dm=int32(*_u8(a,uint32(l0)+9))
if dm!=0{goto g
}
dn= *_i32(a,uint32(l0))
if dn!=1{goto g
}
do=int32(*_u8(a,uint32(l0)+8))
if do&112!=0{goto g
}
dp= *_i32(a,uint32(l0)+4)
if Z<=dp{goto c
}
*_i32(a,uint32(l0)+4)=Z
dq= *_i32(a,uint32(l3))
aQ=dq|1024
n: *_i32(a,uint32(l3))=aQ
c:m.G0=g+32
b:m.G0=o+16
return
f:if aa!=0{goto H
}
I:ab= *_i32(a,uint32(l0)+4)
bY= *_i32(a,uint32(l1)+4)
dC= *_i32(a,uint32(l1))
bZ=bY-dC+1
if ab<=bZ{goto b
}
n= *_i32(a,uint32(l0))
if bY-n+1<ab{goto J
}
dP=int32(*_u8(a,uint32(l1)+24))
if dP==0{goto b
}
j=ab-bZ
if n!=1{goto o
}
dQ=int32(*_u8(a,uint32(l0)+9))
if dQ!=0{goto o
}
dR=int32(*_u8(a,uint32(l0)+8))
if dR&112==0{cq=ab
goto K
}
o:h=l0+9
aS=0
if j==aS{goto L
}
s=n+j
if s<=1{goto M
}
if n<=49{goto N
}
aT=n
O:if j<=49{goto P
}
t=j
Q:aU=1
ad=h+aT-aU
b9=t+ad
ca=j-t
cb=ca+aU
if cb==aU{goto R
}
if uint32(s)<=49{goto S
}
cc=s
T:if aT==0{goto U
}
cd=2
dZ= *_i32(a,uint32(cb<<(uint(cd)%32))+uint32(_consts[136]))
ce=0
cf=ce-ca
cg=cf<<(uint(cd)%32)
d0= *_i32(a,uint32(cg)+uint32(_consts[136]))
d1= *_i32(a,uint32(cg)+uint32(_consts[137]))
af=ad
ch=ce
V:ci=int32(*_u8(a,uint32(af)))
cj=int32(uint32(int32(uint32(ci)>>(uint(cf)%32))*d1)>>17)
ck=af+t
if uint32(ck)<=uint32(h+cc-1){goto W
}
X:cl=(ci-cj*d0)*dZ
aW=af-1
if uint32(h)<=uint32(aW){af=aW
ch=cl
goto V
}
cm=aW
cn=cl
Y:aX=cn
E=cm+t
p:if uint32(E)<uint32(h){goto q
}
*_u8(a,uint32(E))=uint8(aX)
co=E-1
if uint32(co)<uint32(h){goto q
}
aY=co
Z:d3=0
*_u8(a,uint32(aY))=uint8(d3)
cp=aY-1
if uint32(h)<=uint32(cp){aY=cp
goto Z
}
q:aZ=s
r: *_i32(a,uint32(l0))=aZ
d4= *_i32(a,uint32(l0)+4)
cq=d4
K: *_i32(a,uint32(l0)+4)=cq-j
d5= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=d5|1024
goto b
C:cv= *_i32(a,uint32(l2))
aa=cv
goto f
D:cw=m.G0
e=cw-32
m.G0=e
cx= *_i32(a,uint32(l1)+8)
cy= *_i32(a,uint32(l1))
F=cx-cy+1
cz=int32(*_u8(a,uint32(l0)+9))
if cz!=0{goto h
}
cA= *_i32(a,uint32(l0))
if cA!=1{goto h
}
cB=int32(*_u8(a,uint32(l0)+8))
if cB&112!=0{goto h
}
cC= *_i32(a,uint32(l0)+4)
if F<=cC{goto d
}
*_i32(a,uint32(l0)+4)=F
cD= *_i32(a,uint32(l3))
aj=cD|1024
s: *_i32(a,uint32(l3))=aj
d:m.G0=e+32
goto b
h:ag= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=ag|4096
cE= *_i32(a,uint32(l0)+4)
ah=F-cE
if ah<=0{goto aa
}
d6= *_i64(a,uint32(l1))
*_i64(a,uint32(e))=d6
cr= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(e)+8)=cr
cF= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(e)+24)=cF
d7= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(e)+16)=d7
a3= *_i32(a,uint32(l0))
*_i32(a,uint32(e))=a3-ah
*_i32(a,uint32(e)+8)=base.I32_wrap_i64(cr)-ah
ai=l0+9
Fn32739(m,l0,e,ai,a3,l2,l3)
a=m.M
cG= *_i32(a,uint32(l2))
Fn32742(m,l0,e,cG,l3)
a=m.M
a4= *_i32(a,uint32(l3))
if a4&32!=0{goto ab
}
ac:cH= *_i32(a,uint32(l0)+4)
if F<cH{goto ad
}
ae:cL=int32(*_u8(a,uint32(ai)))
if cL!=0{goto d
}
cM= *_i32(a,uint32(l0))
if cM!=1{goto d
}
cN=int32(*_u8(a,uint32(l0)+8))
if cN&112!=0{goto d
}
cO= *_i32(a,uint32(l3))
aj=cO|1024
goto s
aa:if ag&32==0{goto d
}
aj=ag|12288
goto s
ab: *_i32(a,uint32(l3))=a4|8192
goto ac
ad:cI= *_i32(a,uint32(l0))
a5=1
cJ=Fn32744(m,ai,cI,a5)
a=m.M
*_i32(a,uint32(l0))=cJ
cK= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=cK-a5
goto ae
m:bf=int32(*_u8(a,uint32(l0)+8))
if(am|bf)&64!=0{goto af
}
H= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(k)+4)
cW=base.B2i32(I<H)
if I<H{goto ag
}
J=k
ah:if I<H{goto ai
}
K=l0
aj:an= *_i32(a,uint32(K))
if an<=49{goto ak
}
c=an
al:bh=9
i=K+bh
ao=J+bh
ap= *_i32(a,uint32(J))
if ap<=49{goto am
}
p=ap
an:cZ= *_i32(a,uint32(J)+4)
c0= *_i32(a,uint32(K)+4)
f=cZ-c0
c1=m.G0
aq=c1-80
m.G0=aq
if f==0{goto ao
}
if f<=49{goto ap
}
as=f+p
if as<c{goto aq
}
if as<=c+1{at=as
goto t
}
d= -1
a:m.G0=aq+80
if I<H{goto ar
}
bS=1
as:if d== -2147483648{goto at
}
bT=d*bS
au:bU=bT
av:C=bU
goto e
l:if G!=0{C= -1
goto e
}
cV=int32(*_u8(a,uint32(k)+8))
am=cV
be=1
goto m
E:bd= -1
goto F
af:if am&64==0{bU=be
goto av
}
if bf&64!=0{goto aw
}
bg= -1
ax:C=bg
goto e
aw:bg=0
goto ax
ag:J=l0
goto ah
ai:K=k
goto aj
ak:cX=int32(*_u8(a,uint32(an)+uint32(_consts[138])))
c=cX
goto al
am:cY=int32(*_u8(a,uint32(ap)+uint32(_consts[138])))
p=cY
goto an
ao:if p<c{goto ay
}
if c<p{goto az
}
bi=c-1
ar=ao+bi
L=bi+i
aA:if uint32(L)<uint32(i){goto aB
}
bj=int32(*_u8(a,uint32(L)))
bk=int32(*_u8(a,uint32(ar)))
if uint32(bk)<uint32(bj){goto aC
}
bl=1
if uint32(bk)<=uint32(bj){ar=ar-bl
L=L-bl
goto aA
}
d= -1
goto a
ay:d=1
goto a
az:d= -1
goto a
aB:d=0
goto a
aC:d=1
goto a
t:if uint32(at)<72{b=aq
av=0
goto u
}
au=Fn34278(m,at+2)
a=m.M
c3=m.ExcPending
if c3!=0{goto aD
}
if au!=0{b=au
av=au
goto u
}
d= -2147483648
goto a
aE:if c+1<N{goto aF
}
if c<N{goto aG
}
bm=c
aH:at=bm
goto t
ap:c2=int32(*_u8(a,uint32(f)+uint32(_consts[138])))
N=p+c2
if c<=N{goto aE
}
d=1
goto a
aq:d=1
goto a
aF:d= -1
goto a
aG:bm=N
goto aH
u:aw= -1
bn=0
bo=p+b
u=c+b
if f==bn{bt=bo
goto v
}
bp=f+b
ax=f+bo
if base.B2i32(i==b)&base.B2i32(f<=c)==0{goto aI
}
v=bp
P=i+f
l=ax
w:c5=base.B2i32(uint32(u)<uint32(l))
if uint32(u)<uint32(l){goto aJ
}
w=u
aK:bu=0
if uint32(u)<uint32(l){goto aL
}
aA=l
aM:if uint32(v)<uint32(aA){goto aN
}
bB=ao
R=v
bC=P
aF=bu
aO:if uint32(R)<uint32(w){goto aP
}
U=R
A=aF
aQ:if A!=0{goto aR
}
bQ=U
bR=b
aS:B=bQ-bR
x:if 0<=B{goto aT
}
aM=aw
aU:if av==0{d=aM
goto a
}
Fn34280(m,av)
a=m.M
dh=m.ExcPending
if dh==0{d=aM
goto a
}
aD:return
v:v=b
P=i
l=bt
goto w
aI:if f<=0{bt=ax
goto v
}
O=i
ay=b
aV:if uint32(O)<uint32(i+c){goto aW
}
bq=bn
aX: *_u8(a,uint32(ay))=uint8(bq)
br=1
bs=O+br
az=ay+br
if uint32(az)<uint32(bp){O=bs
ay=az
goto aV
}
v=az
P=bs
l=ax
goto w
aW:c4=int32(*_u8(a,uint32(O)))
bq=c4
goto aX
aJ:w=l
goto aK
aL:aA=u
goto aM
aN:aB=ao
x=v
aC=P
bv=bu
aY:c6=int32(*_u8(a,uint32(aC)))
c7=int32(*_u8(a,uint32(aB)))
q=bv+c6+aw*c7
if uint32(q)<=9{goto aZ
}
if 0<=q{goto a0
}
bx=q+100
by=int32(uint32(int32(uint32(bx)>>1)*26215)>>17)
c9=by*246+bx
*_u8(a,uint32(x))=uint8(c9)
Q=by-10
y:aD=1
bz=aB+aD
bA=aC+aD
aE=x+aD
if uint32(aE)<uint32(aA){aB=bz
x=aE
aC=bA
bv=Q
goto aY
}
bB=bz
R=aE
bC=bA
aF=Q
goto aO
aZ: *_u8(a,uint32(x))=uint8(q)
Q=0
goto y
a0:bw=int32(uint32(int32(uint32(q)>>1)*26215)>>17)
c8=bw*246+q
*_u8(a,uint32(x))=uint8(c8)
Q=bw
goto y
aP:S=bB
y=R
z=bC
bD=aF
a1:if uint32(z)<uint32(i+c){goto a2
}
db=int32(*_u8(a,uint32(S)))
bE=S+1
bF=z
bG=aw*db
a3:r=bD+bG
if uint32(r)<=9{goto a4
}
if 0<=r{goto a5
}
bI=r+100
bJ=int32(uint32(int32(uint32(bI)>>1)*26215)>>17)
dd=bJ*246+bI
*_u8(a,uint32(y))=uint8(dd)
T=bJ-10
z:aG=y+1
if uint32(aG)<uint32(w){S=bE
y=aG
z=bF
bD=T
goto a1
}
U=aG
A=T
goto aQ
a2:da=int32(*_u8(a,uint32(z)))
bE=S
bF=z+1
bG=da
goto a3
a4: *_u8(a,uint32(y))=uint8(r)
T=0
goto z
a5:bH=int32(uint32(int32(uint32(r)>>1)*26215)>>17)
dc=bH*246+r
*_u8(a,uint32(y))=uint8(dc)
T=bH
goto z
a6: *_u8(a,uint32(U))=uint8(A)
B=U+1-b
goto x
aR:if 0<A{goto a6
}
bK=1
if uint32(b)<uint32(w){goto a7
}
bO=bK
W=b
a8:bP=bO+(A^ -1)
if bP==0{goto a9
}
*_u8(a,uint32(W))=uint8(bP)
bQ=b
bR=W+1
goto aS
a7:bL=bK
V=b
ba:de=int32(*_u8(a,uint32(V)))
aH=9
aI=bL-de+aH
bM=base.B2i32(aH<aI)
if aH<aI{goto bb
}
bN=aI
bc: *_u8(a,uint32(V))=uint8(bN)
aJ=V+1
if uint32(aJ)<uint32(w){bL=bM
V=aJ
goto ba
}
bO=bM
W=aJ
goto a8
bb:bN=0
goto bc
a9:B=b-W
goto x
aT:if uint32(B)<2{aL=b
goto A
}
X=b
bd:df=int32(*_u8(a,uint32(X)))
if df!=0{aL=X
goto A
}
aK=X+1
if uint32(aK)<uint32(b+B-1){X=aK
goto bd
}
aL=aK
A:dg=int32(*_u8(a,uint32(aL)))
aM=base.B2i32(dg!=0)
goto aU
ar:bS= -1
goto as
at:bT= -2147483648
goto au
G:di= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=di|16
goto b
g:aN= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=aN|4096
dr= *_i32(a,uint32(l0)+4)
aO=Z-dr
if aO<=0{goto be
}
d8= *_i64(a,uint32(l1))
*_i64(a,uint32(g))=d8
cs= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(g)+8)=cs
ds= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(g)+24)=ds
d9= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(g)+16)=d9
bV= *_i32(a,uint32(l0))
*_i32(a,uint32(g))=bV-aO
*_i32(a,uint32(g)+8)=base.I32_wrap_i64(cs)-aO
aP=l0+9
Fn32739(m,l0,g,aP,bV,l2,l3)
a=m.M
dt= *_i32(a,uint32(l2))
Fn32742(m,l0,g,dt,l3)
a=m.M
bW= *_i32(a,uint32(l3))
if bW&32!=0{goto bf
}
bg:du= *_i32(a,uint32(l0)+4)
if Z<du{goto bh
}
bi:dy=int32(*_u8(a,uint32(aP)))
if dy!=0{goto c
}
dz= *_i32(a,uint32(l0))
if dz!=1{goto c
}
dA=int32(*_u8(a,uint32(l0)+8))
if dA&112!=0{goto c
}
dB= *_i32(a,uint32(l3))
aQ=dB|1024
goto n
be:if aN&32==0{goto c
}
aQ=aN|12288
goto n
bf: *_i32(a,uint32(l3))=bW|8192
goto bg
bh:dv= *_i32(a,uint32(l0))
bX=1
dw=Fn32744(m,aP,dv,bX)
a=m.M
*_i32(a,uint32(l0))=dw
dx= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=dx-bX
goto bi
H:Fn32742(m,l0,l1,aa,l3)
a=m.M
goto I
J:b0=int32(*_u8(a,uint32(l0)+8))
dD=int32(*_u8(a,uint32(l0)+9))
if dD!=0{goto i
}
dE= *_i32(a,uint32(l0))
if dE!=1{goto i
}
if b0&112!=0{goto i
}
b1= *_i32(a,uint32(l1)+4)
dF=int32(*_u8(a,uint32(l1)+24))
if dF!=0{goto bj
}
aR=b1
bk:dH= *_i32(a,uint32(l0)+4)
if dH<=aR{goto bl
}
*_i32(a,uint32(l0)+4)=aR
b8=1024
bm:dO= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=b8|dO
bl:goto b
i:ac=b0& -128
dI=0
*_u8(a,uint32(l0)+9)=uint8(dI)
*_i64(a,uint32(l0))=1
dJ= *_i32(a,uint32(l1)+12)
switch dJ{case 0:goto bn
default:case 5,7:goto j
case 6:goto bo
}
B:b7=ac|64
bp: *_u8(a,uint32(l0)+8)=uint8(b7)
b8=2592
goto bm
bj:dG= *_i32(a,uint32(l1))
aR=b1-dG+1
goto bk
j:b2=l0+9
D= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=D
if 2<=D{goto bq
}
b4=D
b5=b2
br:dK=int32(*_u8(a,uint32(b4<<2)+uint32(_consts[136])))
b6=1
dL=dK-b6
*_u8(a,uint32(b5))=uint8(dL)
dM= *_i32(a,uint32(l1)+4)
dN= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+4)=dM-dN+b6
b7=ac
goto bp
bn:if ac&255!=0{goto j
}
goto B
bo:if ac&255!=0{goto B
}
goto j
bq:b3=D-1
if b3!=0{goto bs
}
bt:b4=1
b5=l0+D+8
goto br
bs:base.MemoryFill(m,b2,int32(9),b3)
goto bt
L:aZ=n
goto r
M:dS=int32(*_u8(a,uint32(h)))
dT=int32(*_u8(a,uint32(j<<2)+uint32(_consts[136])))
dU=dS*dT
*_u8(a,uint32(h))=uint8(dU)
aZ=s
goto r
N:dV=int32(*_u8(a,uint32(n)+uint32(_consts[138])))
aT=dV
goto O
P:dW=int32(*_u8(a,uint32(j)+uint32(_consts[138])))
t=dW
goto Q
R:if uint32(ad)<uint32(h){aX=aS
E=b9
goto p
}
ae=ad
bu:dX=int32(*_u8(a,uint32(ae)))
*_u8(a,uint32(ae+t))=uint8(dX)
aV=ae-1
if uint32(h)<=uint32(aV){ae=aV
goto bu
}
cm=aV
cn=aS
goto Y
S:dY=int32(*_u8(a,uint32(s)+uint32(_consts[138])))
cc=dY
goto T
U:aX=0
E=b9
goto p
W:d2=cj+ch
*_u8(a,uint32(ck))=uint8(d2)
goto X
}
func Fn33257(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var Z,a7,a8,aa,ab,ac,ad,ae,w,a9,af,ba,b,i,c,ag int32
var d,ah,bb,bc,ai,aj,x,ak,e,j,al,o,y,am,an,z int32
var A,ao,ap,aq,B,C,ar,as,p,k,bd,q,D,r,at,au int32
var E,av,aw,ax,ay,az,aA,aB,F,be,aC,aD,aE,G,aF,aG int32
var bf,aH,bg,aI,aJ,g,H,aK,f,l,aL,s,I,aM,aN,J int32
var K,aO,aP,aQ,L,N,aR,aS,t,n,bh,u,O,v,aT,aU int32
var aV,aW,aX,aY,aZ,P,a0,Q,a1,R,S,a2,T,bi,a3,a4 int32
var U int32
var a5,V,h,a6,W,X,Y int64
_,_=bd,bh
Z=base.I32_wrap_i64(l1)&3
if 2<=uint32(Z){goto i
}
ad=Z
h=l1
j:ae=256
if h&8!=0{U=ae
goto c
}
if ad!=0{goto k
}
w=1280
l:if h&3!=0{goto m
}
X=h
n:if X&8!=0{U=ae
goto c
}
Y=X
b=w
d:i=l0+24
c=base.I32_wrap_i64(int64(uint64(Y)>>32))
if l2==1{goto o
}
if l1&3!=2{goto p
}
aE=base.I32_wrap_i64(int64(uint64(l1)>>48))
q:if c==0{goto r
}
bg= *_i32(a,uint32(i)+4)
aI=1
aJ=bg-aI
g= *_i32(a,uint32(i))
H= *_i32(a,uint32(g)+8)
if aJ<=H+aI{v=H
goto a
}
aK=4
f=H
l=aJ
s:aL=2
s=base.I32_div_s(f+l,aL)
I=s<<(uint(aL)%32)
aM= *_i32(a,uint32(g+I))
if aM&128==0{t=s
n=aM
goto e
}
aN=s+1
if aN==l{goto f
}
J=aN
K=I+(g+aK)
t:aO= *_i32(a,uint32(K))
if aO&128!=0{goto u
}
t=J
n=aO
e:bh=base.B2i32(uint32(c)<uint32(n&-256))
if uint32(c)<uint32(n&-256){goto v
}
u=t
w:if uint32(c)<uint32(n&-256){goto x
}
O=l
y:if u+1<O{f=u
l=O
goto s
}
v=u
a:aT=83887360
aU=v+1
aV= *_i32(a,uint32(g+aU<<2))
aW=aV& -129
if uint32(aT)<=uint32(aW){goto z
}
aX=aW
A:if aV&128!=0{goto B
}
aY=83887360
C:aZ=aU
P=aY
a0=g
Q=256
D:a1=b<<16|aE
if uint32(P)<uint32(a1){goto E
}
a4=Q
F:U=a4&65535
c:return U
i:a7= *_i32(a,uint32(l0)+488)
a8= *_i32(a,uint32(l0)+476)
a5=l1
G:aa=base.I32_wrap_i64(int64(uint64(a5)>>28))&1048575
if a8<=aa{goto H
}
ab=3
V= *_i64(a,uint32(a7+aa<<(uint(ab)%32)))
ac=base.I32_wrap_i64(V)&ab
if 1<uint32(ac){a5=V
goto G
}
ad=ac
h=V
goto j
H:Y=0
b=1280
goto d
k:w=base.I32_wrap_i64(int64(uint64(h)>>48))
goto l
m:a9= *_i32(a,uint32(l0)+476)
a6=h
I:af=base.I32_wrap_i64(int64(uint64(a6)>>28))&1048575
if a9<=af{goto J
}
ba= *_i32(a,uint32(l0)+488)
W= *_i64(a,uint32(ba+af<<3))
if W&3!=0{a6=W
goto I
}
X=W
goto n
J:Y=0
b=w
goto d
o:ag=0
d= *_i32(a,uint32(i))
if c==ag{goto K
}
bc= *_i32(a,uint32(i)+4)
ai=1
aj=bc-ai
x= *_i32(a,uint32(d)+8)
if aj<=x+ai{r=x
goto b
}
ak=4
e=x
j=aj
L:al=2
o=base.I32_div_s(e+j,al)
y=o<<(uint(al)%32)
am= *_i32(a,uint32(d+y))
if am&128==0{p=o
k=am
goto g
}
an=o+1
if an==j{goto h
}
z=an
A=y+(d+ak)
M:ao= *_i32(a,uint32(A))
if ao&128!=0{goto N
}
p=z
k=ao
g:bd=base.B2i32(uint32(c)<uint32(k&-256))
if uint32(c)<uint32(k&-256){goto O
}
q=p
P:if uint32(c)<uint32(k&-256){goto Q
}
D=j
R:if q+1<D{e=q
j=D
goto L
}
r=q
b:at=83887360
au=r+1
E= *_i32(a,uint32(d+au<<2))
if uint32(at)<=uint32(E){goto S
}
av=E
T:if E&128!=0{goto U
}
aw=83887360
V:ax=au
ay=256
az=aw
W:aA=int32(uint32(az)>>16)
if uint32(aA)<uint32(b){goto X
}
aD=ay
Y:return aD
K:ah= *_i32(a,uint32(d)+4)
bb= *_i32(a,uint32(d+ah<<2))
ax=ah
ay=ag
az=bb
goto W
h:aq=o-1
if aq==e{r=e
goto b
}
B=aq
C=y+(d-ak)
Z:ar= *_i32(a,uint32(C))
if ar&128==0{p=B
k=ar
goto g
}
as=B-1
if as!=e{B=as
C=C-4
goto Z
}
r=e
goto b
N:ap=z+1
if ap!=j{z=ap
A=A+4
goto M
}
goto h
O:q=e
goto P
Q:D=p
goto R
S:av=at
goto T
U:aw=av
goto V
X:aB=aA
F=d+ax<<2
aa:be= *_i32(a,uint32(F))
aC=int32(uint32(be)>>16)
if uint32(aC)<uint32(b){aB=aC
F=F+4
goto aa
}
aD=aB
goto Y
p:aE=1280
goto q
r:G= *_i32(a,uint32(i))
if b!=0{goto ab
}
aF=0
ac:aG= *_i32(a,uint32(G+aF))
bf= *_i32(a,uint32(G+aG<<2))
if b!=0{goto ad
}
aH=0
ae:aZ=aG
P=bf& -129
a0=G
Q=aH
goto D
ab:aF=4
goto ac
ad:aH=256
goto ae
f:aQ=s-1
if aQ==f{v=f
goto a
}
L=aQ
N=I+(g-aK)
af:aR= *_i32(a,uint32(N))
if aR&128==0{t=L
n=aR
goto e
}
aS=L-1
if aS!=f{L=aS
N=N-4
goto af
}
v=f
goto a
u:aP=J+1
if aP!=l{J=aP
K=K+4
goto t
}
goto f
v:u=f
goto w
x:O=t
goto y
z:aX=aT
goto A
B:aY=aX
goto C
E:R=a0+aZ<<2
S=P
a2=Q
ag:if int32(uint32(S)>>16)==b{goto ah
}
T=a2
ai:bi= *_i32(a,uint32(R))
a3=bi& -129
if uint32(a3)<uint32(a1){R=R+4
S=a3
a2=T
goto ag
}
a4=T
goto F
ah:T=S
goto ai
}
func Fn33991(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ag,bc,bd,be,b,bf,h,c,bg,bh,ah,ai,q,bi,aj,ak int32
var i,z,al,A,bj,bk,bl,e,j,bm,am,an,B,bn,C,D int32
var bo,E,ao,d,ap,aq,ar,g,F,bp,bq,br,as,at,bs,au int32
var av,k,bt,G,f,aw,ax,H,bu,bv,bw,I,ay,J,bx,by int32
var bz,l,az,bA,r,bB,bC,bD,bE,aA,aB,bF,aC,aD,bG,bH int32
var bI,bJ,bK,aE,aF,bL,bM,aG,K,n,L,bN,bO,bP,N,bQ int32
var aH,bR,O,aI,P,aJ,aK,Q,R,S,s,bS,t,T,aL,bT int32
var U,bU,bV,bW,bX,aM,aN,bY,bZ,b0,b1,b2,V,W,b3,aO int32
var X,aP,o,u,b4,aQ,aR,b5,aS,v,Y,aT,aU,aV,aW,Z int32
var aX,aY,b6,w,aZ,b7,b8,b9,a0,ca,cb,cc,cd,ce,aa,ab int32
var cf,a1,ac,a2,p,x,cg,a3,a4,ch,a5,y,ad,a6,a7,a8 int32
var a9,ae,ba,ci,cj,ck,af,bb,cl,cm int32
_,_,_,_=b1,cd,cj,cl
ag=0
bc=m.G0
bd=m.G4
if bc-bd<65536{goto m
}
be=m.G0
b=be-96
m.G0=b
bf= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(bf)+4)
c=Fn35872(m,b+8,h<<1,l2)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(l2))
if 0<bh{goto b
}
ah=1
if h<=ah{goto n
}
ai=h
o:q=Fn34278(m,ai<<1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if q!=0{goto p
}
*_i32(a,uint32(l2))=7
b:cl=Fn35874(m,c)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
m.G0=b+96
return
m:base.Wasm_trap_unreachable()
for{}
a:return
q: *_i32(a,uint32(l2))=7
goto b
n:ai=ah
goto o
p:aj=0
ak=base.B2i32(h<=aj)
if ak==aj{goto r
}
s:av=l0+12
k=ag
t:bt= *_i32(a,uint32(c)+4)
*_i32(a,uint32(av+k<<2))=bt
if ak==0{goto u
}
v:aD=k+1
if aD!=256{k=aD
goto t
}
Fn34280(m,q)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l0)+1036)=bH
bI= *_i32(a,uint32(l2))
if 0<bI{goto b
}
bJ= *_i32(a,uint32(l0)+8)
Fn34280(m,bJ)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
aE= *_i32(a,uint32(c)+4)
if aE==0{goto w
}
aF=Fn34278(m,aE<<2)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
*_i32(a,uint32(l0)+8)=aF
if aF==0{goto q
}
bM= *_i32(a,uint32(c)+4)
if 0<bM{goto x
}
y:O=0
z:aI=av+O<<2
P= *_i32(a,uint32(aI))
aJ=aI+4
aK= *_i32(a,uint32(aJ))
if P<aK-1{goto A
}
B:bb=O+1
if bb!=256{O=bb
goto z
}
goto b
r:i=ag
z=q
C:al= *_i32(a,uint32(l0)+4)
A=0
if i<A{e=A
goto f
}
bj= *_i32(a,uint32(al)+4)
if bj<=i{e=A
goto f
}
bk= *_i32(a,uint32(al)+12)
bl= *_i32(a,uint32(bk+i<<2))
e=bl
f:j= *_i32(a,uint32(e)+92)
bm= *_i32(a,uint32(e)+28)
am=int32(*_i16(a,uint32(e)+24))
if am<0{goto D
}
an=am>>5
E:if j!=an{goto F
}
at=65535
G:bs=base.I32_extend16_s(at)
*_u16(a,uint32(z))=uint16(bs)
au=i+1
if h!=au{i=au
z=z+2
goto C
}
goto s
D:an=bm
goto E
F:B=e+20
bn= *_i32(a,uint32(B)+8)
C=int32(*_i16(a,uint32(B)+4))
if C<0{goto H
}
D=C>>5
I:if uint32(D)<=uint32(j){g=65535
goto c
}
bo= *_i32(a,uint32(B)+16)
if C&2!=0{goto J
}
E=bo
K:ao=E+j<<1
d=int32(*_u16(a,uint32(ao)))
if d&63488!=55296{g=d
goto c
}
if d&1024==0{goto L
}
if j<=0{g=d
goto c
}
ar=int32(*_u16(a,uint32(ao-2)))
if ar&64512!=55296{g=d
goto c
}
g=d+ar<<10-56613888
c:F=g
M:bp= *_i32(a,uint32(e)+104)
bq=Fn33996(m,bp,F)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq!=0{goto N
}
as=F&255
O:at=as
goto G
H:D=bn
goto I
J:E=e+26
goto K
L:ap=j+1
if ap==D{g=d
goto c
}
aq=int32(*_u16(a,uint32(E+ap<<1)))
if aq&64512!=56320{g=d
goto c
}
F=d<<10+aq-56613888
goto M
N:as= -1
goto O
u:G=q
f=0
P:aw=int32(*_i16(a,uint32(G)))
if 0<=aw{goto Q
}
ay= *_i32(a,uint32(l0)+4)
J=0
if f<J{l=J
goto g
}
bx= *_i32(a,uint32(ay)+4)
if bx<=f{l=J
goto g
}
by= *_i32(a,uint32(ay)+12)
bz= *_i32(a,uint32(by+f<<2))
l=bz
g:az= *_i32(a,uint32(l)+8)
bA= *_i32(a,uint32(l)+12)
if az!=0{goto R
}
r=bA
S:if r!=0{goto T
}
aA=1
U:if aA==0{goto h
}
aB=l
V:Fn35878(m,c,aB,l2)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
h:aC=f+1
if h!=aC{G=G+2
f=aC
goto P
}
goto v
Q:if aw!=k{goto h
}
ax= *_i32(a,uint32(l0)+4)
H=0
if f<H{I=H
goto i
}
bu= *_i32(a,uint32(ax)+4)
if bu<=f{I=H
goto i
}
bv= *_i32(a,uint32(ax)+12)
bw= *_i32(a,uint32(bv+f<<2))
I=bw
i:aB=I
goto V
R:r=az
goto S
T:bB= *_i32(a,uint32(r)+4)
bC= *_i32(a,uint32(bB)+16)
bD=m.T0[bC].(func(*base.Module,int32,int32)int32)(m,r+4,k&255)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
aA=bD
goto U
w: *_i32(a,uint32(l0)+8)=0
goto b
x:aG=0
K=aG
n=aG
W:L=0
if n<L{N=L
goto j
}
bN= *_i32(a,uint32(c)+4)
if bN<=n{N=L
goto j
}
bO= *_i32(a,uint32(c)+12)
bP= *_i32(a,uint32(bO+n<<2))
N=bP
j:bQ= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(bQ+K))=N
aH=n+1
bR= *_i32(a,uint32(c)+4)
if aH<bR{K=K+4
n=aH
goto W
}
goto y
A:Q=aK
R=P
S=P<<2+4
X:s=R+1
if Q<=s{af=Q
goto k
}
bS= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(bS+R<<2))
T=S
aL=s
Y:bT= *_i32(a,uint32(l0)+8)
U= *_i32(a,uint32(bT+T))
bU= *_i32(a,uint32(t))
bV= *_i32(a,uint32(bU)+12)
bW=m.T0[bV].(func(*base.Module,int32,int32)int32)(m,t,U)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW==0{goto Z
}
*_i32(a,uint32(l2))=65557
*_i64(a,uint32(l1))= -1
*_i32(a,uint32(b)+32)=26254004
bY=2
*_u16(a,uint32(b)+36)=uint16(bY)
bZ= *_i32(a,uint32(t))
b0= *_i32(a,uint32(bZ)+16)
b1=m.T0[b0].(func(*base.Module,int32,int32,int32)int32)(m,t,b+32,0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
V=b+32
W=0
b3= *_i32(a,uint32(b)+40)
aO=int32(*_i16(a,uint32(b)+36))
if aO<W{goto aa
}
X=aO>>5
ab:aP=15
if X<aP{goto ac
}
o=aP
ad:u=l1+8
b4= *_i32(a,uint32(V)+16)
aQ=int32(*_u16(a,uint32(V)+4))
if aQ&2!=0{goto ae
}
aR=b4
af:b5= *_i32(a,uint32(V)+8)
aS=base.I32_extend16_s(aQ)
if aS<0{goto ag
}
v=aS>>5
ah:if W<v{goto ai
}
Y=v
aj:aT=aR+Y<<1
if u==aT{goto d
}
aU=v-Y
if o<aU{goto ak
}
aV=aU
al:aW=0
if aW<=o{goto am
}
Z=aW
an:if Z<=0{goto d
}
aX=Z<<1
if aX==0{goto d
}
base.MemoryCopy(m,u,aT,aX)
d: *_i32(a,uint32(b)+4)=u
aY=1
b6=0
*_u16(a,uint32(u+o<<(uint(aY)%32)))=uint16(b6)
w=int32(*_i16(a,uint32(b)+36))
if w&aY!=0{goto ao
}
b9= *_i32(a,uint32(b)+40)
if w<0{goto ap
}
a0=w>>5
aq:if a0==0{goto l
}
ca=w&30
*_u16(a,uint32(b)+36)=uint16(ca)
l:cb= *_i32(a,uint32(U))
cc= *_i32(a,uint32(cb)+16)
cd=m.T0[cc].(func(*base.Module,int32,int32,int32)int32)(m,U,b+32,0)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
aa=b+32
ab=0
cf= *_i32(a,uint32(b)+40)
a1=int32(*_i16(a,uint32(b)+36))
if a1<ab{goto ar
}
ac=a1>>5
as:a2=15
if ac<a2{goto at
}
p=a2
au:x=l1+40
cg= *_i32(a,uint32(aa)+16)
a3=int32(*_u16(a,uint32(aa)+4))
if a3&2!=0{goto av
}
a4=cg
aw:ch= *_i32(a,uint32(aa)+8)
a5=base.I32_extend16_s(a3)
if a5<0{goto ax
}
y=a5>>5
ay:if ab<y{goto az
}
ad=y
aA:a6=a4+ad<<1
if x==a6{goto e
}
a7=y-ad
if p<a7{goto aB
}
a8=a7
aC:a9=0
if a9<=p{goto aD
}
ae=a9
aE:if ae<=0{goto e
}
ba=ae<<1
if ba==0{goto e
}
base.MemoryCopy(m,x,a6,ba)
e: *_i32(a,uint32(b))=x
ci=0
*_u16(a,uint32(x+p<<1))=uint16(ci)
cj=Fn35521(m,b+32)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto b
k:if s<af-1{Q=af
R=s
S=S+4
goto X
}
goto B
Z:aM=aL+1
aN= *_i32(a,uint32(aJ))
if aM<aN{T=T+4
aL=aM
goto Y
}
af=aN
goto k
aa:X=b3
goto ab
ac:o=X
goto ad
ae:aR=b+38
goto af
ag:v=b5
goto ah
ai:Y=W
goto aj
ak:aV=o
goto al
am:Z=aV
goto an
ao:aZ=b+32
b7=int32(*_u8(a,uint32(aZ)+4))
if b7&1!=0{goto aF
}
aG:goto l
aF:b8=2
*_u16(a,uint32(aZ)+4)=uint16(b8)
goto aG
ap:a0=b9
goto aq
ar:ac=cf
goto as
at:p=ac
goto au
av:a4=b+38
goto aw
ax:y=ch
goto ay
az:ad=ab
goto aA
aB:a8=p
goto aC
aD:ae=a8
goto aE
}
func Fn34004(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var O,aA,aB,aC,b,aD,aE,aF,aG,aH,P,Q,aI,aJ,aK,aL int32
var aM,i,aN,R,aO,aP,aQ,aR,r,aS,aT,aU,aV,aW,aX,aY int32
var aZ,a0,a1,S,j,s,a2,T,U,t,d,e,V,a3,a4,u int32
var v,a5,w,W,c,X,Y,Z,f,o,a6,x,a7,a8,a9,ba int32
var bb,aa,ab,bc,bd,be,bf,ac,y,z,A,ad,bg,bh,bi,g int32
var bj,bk,bl,bm,B,C,ae,D,bn,af,ag,k,ah,ai,bo,aj int32
var ak,bp,bq,br,bs,al,am,p,bt,bu,bv,bw,bx,an,h,by int32
var bz,bA,bB,bC,bD,bE,bF,bG,ao,bH,bI,bJ,bK,E,ap,bL int32
var l,F,G,aq,ar,bM,bN,bO,bP,as,H,at,au,bQ,av,I int32
var aw,J,n,q,bR,bS,bT,bU,bV,bW,bX,bY,ax,ay,az,K int32
var L,N int32
_,_,_,_,_=a0,a8,bB,bH,bJ
O=0
aA=m.G0
aB=m.G4
if aA-aB<65536{goto f
}
aC=m.G0
b=aC-128
m.G0=b
aD=int32(*_u8(a,uint32(l0)+77))
if aD==0{goto g
}
aJ=0
*_u8(a,uint32(l0)+77)=uint8(aJ)
aK=2
*_u16(a,uint32(b)+68)=uint16(aK)
*_i32(a,uint32(b)+64)=26254004
aL= *_i32(a,uint32(l1))
aM= *_i32(a,uint32(aL)+32)
i=m.T0[aM].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if 0<l2{goto h
}
aV=65535
*_u16(a,uint32(b)+6)=uint16(aV)
aW=34
*_u16(a,uint32(b)+4)=uint16(aW)
*_i32(a,uint32(b))=26254004
aX= *_i32(a,uint32(l1))
aY= *_i32(a,uint32(aX)+16)
m.T0[aY].(func(*base.Module,int32,int32,int32,int32))(m,l1,i,i,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=Fn35521(m,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
S=1
i:j=S+i
s=0
a2= *_i32(a,uint32(l0)+16)
T=int32(*_i16(a,uint32(l0)+12))
if T<s{goto j
}
U=T>>5
k:if 0<U{goto l
}
k=j
ah=s
ai=O
m:bo= *_i32(a,uint32(b)+72)
aj=int32(*_i16(a,uint32(b)+68))
if aj<0{goto n
}
ak=aj>>5
o:if 0<ak{goto p
}
p=k
q:bt= *_i32(a,uint32(l0)+72)
bu= *_i32(a,uint32(l1))
bv= *_i32(a,uint32(bu)+20)
m.T0[bv].(func(*base.Module,int32,int32,int32,int32))(m,l1,j,p,l2)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx=2
*_u16(a,uint32(b)+4)=uint16(bx)
an=26254004
*_i32(a,uint32(b))=an
h=p-j
by= *_i32(a,uint32(l1))
bz= *_i32(a,uint32(by)+16)
m.T0[bz].(func(*base.Module,int32,int32,int32,int32))(m,l1,h+i,p+h,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=Fn35521(m,b)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD=2
*_u16(a,uint32(b)+4)=uint16(bD)
*_i32(a,uint32(b))=an
bE= *_i32(a,uint32(l1))
bF= *_i32(a,uint32(bE)+16)
m.T0[bF].(func(*base.Module,int32,int32,int32,int32))(m,l1,l2+h,l3+h,b)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bt==ah{goto r
}
ao=ai
s:bH=Fn35521(m,b)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=Fn35521(m,b- -64)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
E=h
ap=ao
t:bL=int32(*_u8(a,uint32(l0)+76))
if bL!=0{goto u
}
v:m.G0=b+128
return E
f:base.Wasm_trap_unreachable()
for{}
g:aE= *_i32(a,uint32(l1))
aF= *_i32(a,uint32(aE)+16)
m.T0[aF].(func(*base.Module,int32,int32,int32,int32))(m,l1,l2,l3,l0+8)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(l0)+16)
P=int32(*_i16(a,uint32(l0)+12))
if P<0{goto w
}
Q=P>>5
x:aI= *_i32(a,uint32(l0)+72)
E=Q
ap=aI
goto t
a:return 0
w:Q=aH
goto x
h:R=1
aO= *_i32(a,uint32(l1))
aP= *_i32(a,uint32(aO)+40)
aQ=m.T0[aP].(func(*base.Module,int32,int32)int32)(m,l1,l2-R)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if uint32(aQ)<65536{goto y
}
r=2
z:aS= *_i32(a,uint32(l1))
aT= *_i32(a,uint32(aS)+20)
m.T0[aT].(func(*base.Module,int32,int32,int32,int32))(m,l1,l2-r,l2,i)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
S=r
goto i
y:r=R
goto z
j:U=a2
goto k
l:t=l0+8
d=j
e=s
V=O
A:a3= *_i32(a,uint32(l0)+72)
a4= *_i32(a,uint32(t)+8)
u=int32(*_i16(a,uint32(t)+4))
if u<0{goto B
}
v=u>>5
C:if uint32(v)<=uint32(e){f=65535
goto b
}
a5= *_i32(a,uint32(t)+16)
if u&2!=0{goto D
}
w=a5
E:W=w+e<<1
c=int32(*_u16(a,uint32(W)))
if c&63488!=55296{f=c
goto b
}
if c&1024==0{goto F
}
if e<=0{f=c
goto b
}
Z=int32(*_u16(a,uint32(W-2)))
if Z&64512!=55296{f=c
goto b
}
f=c+Z<<10-56613888
b:o=f
G:a6= *_i32(a,uint32(l0)+80)
x=Fn33997(m,a6,o)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if x==0{goto H
}
ba=1
*_u8(a,uint32(l0)+77)=uint8(ba)
bb= *_i32(a,uint32(b)+72)
aa=int32(*_i16(a,uint32(b)+68))
if aa<0{goto I
}
ab=aa>>5
J:if ab<=0{g=d
goto c
}
bc= *_i32(a,uint32(l1))
bd= *_i32(a,uint32(bc)+16)
m.T0[bd].(func(*base.Module,int32,int32,int32,int32))(m,l1,d,d,b- -64)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(b)+72)
ac=int32(*_u16(a,uint32(b)+68))
y=base.I32_extend16_s(ac)
if y<0{goto K
}
z=y>>5
L:A=z+d
if ac&1!=0{goto M
}
if z==0{g=A
goto c
}
bi=y&30
*_u16(a,uint32(b)+68)=uint16(bi)
g=A
c:bj= *_i32(a,uint32(x))
bk= *_i32(a,uint32(bj)+8)
bl=m.T0[bk].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,x,l1,g,g,l4)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
B=bl+g
N:if e==a3{goto O
}
C=V
P:if uint32(o)<65536{goto Q
}
ae=2
R:D=ae+e
bn= *_i32(a,uint32(l0)+16)
af=int32(*_i16(a,uint32(l0)+12))
if af<0{goto S
}
ag=af>>5
T:if D<ag{d=B
e=D
V=C
goto A
}
k=B
ah=D
ai=C
goto m
B:v=a4
goto C
D:w=l0+14
goto E
F:X=e+1
if X==v{f=c
goto b
}
Y=int32(*_u16(a,uint32(w+X<<1)))
if Y&64512!=56320{f=c
goto b
}
o=c<<10+Y-56613888
goto G
H:a8=Fn35532(m,b- -64,o)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
B=d
goto N
I:ab=bb
goto J
K:z=bf
goto L
M:ad=b- -64
bg=int32(*_u8(a,uint32(ad)+4))
if bg&1!=0{goto U
}
V:g=A
goto c
U:bh=2
*_u16(a,uint32(ad)+4)=uint16(bh)
goto V
O:C=d-j
goto P
Q:ae=1
goto R
S:ag=bn
goto T
n:ak=bo
goto o
p:bp= *_i32(a,uint32(l1))
bq= *_i32(a,uint32(bp)+16)
m.T0[bq].(func(*base.Module,int32,int32,int32,int32))(m,l1,k,k,b- -64)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(b)+72)
al=int32(*_i16(a,uint32(b)+68))
if al<0{goto W
}
am=al>>5
X:p=am+k
goto q
W:am=bs
goto X
r:ao=h
goto s
u:l= *_i32(a,uint32(l0)+72)
if l<0{goto Y
}
bQ= *_i32(a,uint32(l0)+16)
av=int32(*_i16(a,uint32(l0)+12))
if av<0{goto Z
}
I=av>>5
aa:if I<l{goto ab
}
N=l2+ap
d: *_i32(a,uint32(l4))=N
goto v
Y:if 0<l2{goto ac
}
at=l2
au=l
ad:N=at+au
goto d
ac:F=0-l
G=l2
ae:aq=1
ar=F-aq
bM= *_i32(a,uint32(l1))
bN= *_i32(a,uint32(bM)+40)
bO=m.T0[bN].(func(*base.Module,int32,int32)int32)(m,l1,G-aq)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if uint32(bO)<65536{goto af
}
as= -2
ag:H=as+G
if F==1{goto ah
}
if 0<H{F=ar
G=H
goto ae
}
ah:at=H
au=0-ar
goto ad
af:as= -1
goto ag
Z:I=bQ
goto aa
ab:aw=l2+E
J=l-I
if J<=0{K=aw
L=J
goto e
}
n=aw
q=J
ai:bR= *_i32(a,uint32(l1))
bS= *_i32(a,uint32(bR)+32)
bT=m.T0[bS].(func(*base.Module,int32)int32)(m,l1)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT<=n{K=n
L=q
goto e
}
bV= *_i32(a,uint32(l1))
bW= *_i32(a,uint32(bV)+40)
bX=m.T0[bW].(func(*base.Module,int32,int32)int32)(m,l1,n)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if uint32(bX)<65536{goto aj
}
ax=2
ak:ay=ax+n
az=1
if az<q{n=ay
q=q-az
goto ai
}
K=ay
L=0
e:N=K+L
goto d
aj:ax=1
goto ak
}
func Fn34198(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ay,az,aA,b,aB,aC,h,c,aD,w,x,P,y,Q,aE,aF int32
var R,aG,S,T,aH,aI,z,aJ,aK,aL,A,aM,aN,aO,B,aP int32
var aQ,aR,aS,C,aT,aU,aV,aW,i,aX,aY,aZ,U,a0,a1,a2 int32
var a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,j,k,V,l,be int32
var W,n,bf,X,D,Y,o,bg,bh,bi,bj,bk,bl,bm,bn,bo int32
var bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,Z,bD int32
var p,q,aa,r,bE,ab,s,bF,ac,E,ad,t,bG,bH,bI,e int32
var bJ,bK,F,bL,ae,u,af,ag,bM,G,v,H,ah,ai,aj,d int32
var bN,ak,al,bO,f,bP,I,J,am,an,K,ao,L,ap,aq,ar int32
var as,at,g,au,bQ,bR,bS,N,bT,bU,bV,O,bW,av,bX,aw int32
var ax,bY,bZ,b0,b1,b2,b3,b4,b5 int32
_,_,_,_,_=aH,aN,bH,bT,b2
ay=m.G0
az=m.G4
if ay-az<65536{goto l
}
aA=m.G0
b=aA-96
m.G0=b
if l2!=0{goto m
}
n:aC=m.G0
h=aC-16
m.G0=h
*_i32(a,uint32(h)+12)=0
c=Fn33585(m,l0,h+12)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
m.G0=h+16
if c==0{goto d
}
w=25894704
x=c
o:P=int32(*_u16(a,uint32(x)))
y=int32(*_u16(a,uint32(w)))
if y==0{goto p
}
Q=2
if P==y{w=w+Q
x=x+Q
goto o
}
p:if y-P==0{goto d
}
aE=int32(*_u8(a,uint32(l1)+4))
if aE&1!=0{goto q
}
r:R=0
aG= *_i32(a,uint32(l1)+8)
S=int32(*_i16(a,uint32(l1)+4))
if S<R{goto s
}
T=S>>5
t:aH=Fn35518(m,l1,R,T,c,0,-1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if l2==0{goto b
}
z=0
*_u8(a,uint32(b)+94)=uint8(z)
*_u16(a,uint32(b)+92)=uint16(z)
*_i32(a,uint32(b)+88)=z
aJ= *(*int32)(unsafe.Add(a,_consts[139]))
if aJ==2{goto e
}
aK=Fn35370(m,28249684)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{goto e
}
A=Fn34278(m,24)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if A!=0{goto u
}
*_i32(a,uint32(b)+88)=7
v: *(*int32)(unsafe.Add(a,_consts[140]))=A
B=Fn34278(m,24)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if B==0{goto w
}
aQ=Fn35873(m,B,0,21778,b+88)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[141]))=aQ
aS= *_i32(a,uint32(b)+88)
if aS<=0{goto x
}
y:C= *(*int32)(unsafe.Add(a,_consts[140]))
if C!=0{goto z
}
i=B
A:if i!=0{goto B
}
C:U=0
*(*int32)(unsafe.Add(a,_consts[141]))=U
*(*int32)(unsafe.Add(a,_consts[140]))=U
x:Fn33793(m,19,22222)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(b)+88)
*(*int32)(unsafe.Add(a,_consts[142]))=a1
Fn35371(m,28249684)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(b)+88)
if a3<=0{goto f
}
b:m.G0=b+96
return
l:base.Wasm_trap_unreachable()
for{}
m:aB=0
*_u8(a,uint32(l2))=uint8(aB)
goto n
a:return
d:Fn35503(m,l1)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto b
q:aF=2
*_u16(a,uint32(l1)+4)=uint16(aF)
goto r
s:T=aG
goto t
f:Fn35368(m,28249652)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *(*int32)(unsafe.Add(a,_consts[140]))
a8=Fn35887(m,a7,c)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if 0<=a8{goto g
}
ba= *(*int32)(unsafe.Add(a,_consts[141]))
bb=Fn35887(m,ba,c)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *(*int32)(unsafe.Add(a,_consts[143]))
Fn37808(m,bd)
a=m.M
if 0<=bb{goto h
}
j=c
k=b+92
V=4
D:l=int32(*_u16(a,uint32(j)))
if uint32(l)<=127{goto E
}
F:W=0
G: *_u8(a,uint32(k))=uint8(W)
n=int32(*_u16(a,uint32(j+2)))
if uint32(n)<=127{goto H
}
I:X=0
J: *_u8(a,uint32(k+1))=uint8(X)
D=2
Y=V-D
if D<Y{j=j+4
k=k+D
V=Y
goto D
}
o=Fn33578(m,2,b+92,0,b+88)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(o))
bi= *_i32(a,uint32(bh)+16)
bj=m.T0[bi].(func(*base.Module,int32,int32)int32)(m,o,b+88)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *_i32(a,uint32(b)+88)
bm= *_i32(a,uint32(o))
bn= *_i32(a,uint32(bm)+4)
m.T0[bn].(func(*base.Module,int32))(m,o)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn35368(m,28249652)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(b)+20)=0
if bj!=1{goto i
}
if 0<bl{goto i
}
bq= *(*int32)(unsafe.Add(a,_consts[140]))
br=Fn35887(m,bq,c)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if 0<=br{goto g
}
bt= *(*int32)(unsafe.Add(a,_consts[140]))
Fn35878(m,bt,c,b+20)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
g:bv= *(*int32)(unsafe.Add(a,_consts[143]))
Fn37808(m,bv)
a=m.M
bw=1
*_u8(a,uint32(l2))=uint8(bw)
goto b
e:a4= *(*int32)(unsafe.Add(a,_consts[142]))
if 0<a4{goto b
}
a5= *_i32(a,uint32(b)+88)
if 0<a5{goto b
}
goto f
u:aN=Fn35873(m,A,0,21778,b+88)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto v
w: *(*int32)(unsafe.Add(a,_consts[141]))=0
*_i32(a,uint32(b)+88)=7
goto y
z:aT= *_i32(a,uint32(C))
aU= *_i32(a,uint32(aT)+4)
m.T0[aU].(func(*base.Module,int32))(m,C)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *(*int32)(unsafe.Add(a,_consts[141]))
i=aW
goto A
B:aX= *_i32(a,uint32(i))
aY= *_i32(a,uint32(aX)+4)
m.T0[aY].(func(*base.Module,int32))(m,i)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto C
h:Z=0
*_i32(a,uint32(b)+84)=Z
bD=int32(*_u8(a,uint32(b)+92))
if bD==Z{goto K
}
L:t=Fn35679(m,0,25894712,b+88)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=Fn35666(m,t,25894722,t,b+88)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
e=Fn35668(m,t,b+92,b+84,b+88)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(b)+88)
if 0<bK{goto j
}
F=0
bL= *_i32(a,uint32(l0)+8)
ae=int32(*_i16(a,uint32(l0)+4))
if ae<F{goto M
}
u=ae>>5
N:af= *_i32(a,uint32(b)+84)
ag=int32(*_u16(a,uint32(l0)+4))
if ag&1!=0{g=255
goto c
}
bM= *_i32(a,uint32(l0)+8)
G=base.I32_extend16_s(ag)
if G<0{goto O
}
v=G>>5
P:if F<v{goto Q
}
H=v
R:ah=v-H
if u<ah{goto S
}
ai=ah
T:aj=0
if aj<=u{goto U
}
d=aj
V:if e==0{goto W
}
bN= *_i32(a,uint32(l0)+16)
ak=0
al=e+ak
if af<ak{goto X
}
f=af
Y:bP=base.B2i32(d<f)
I=base.B2i32(f<d)-bP
if d<f{goto Z
}
J=f
aa:if J<=0{g=I
goto c
}
if G&2!=0{goto ab
}
am=bN
ac:an=H<<1+am
if an==al{g=I
goto c
}
K=an
ao=J+1
L=al
ad:ap=int32(*_u16(a,uint32(K)))
aq=int32(*_u16(a,uint32(L)))
if ap==aq{goto ae
}
g=int32(uint32(ap-aq)>>15)|1
c:au=base.I32_extend8_s(g)
af: *_i32(a,uint32(b)+12)=e
if au==0{goto ag
}
bR=2
*_u16(a,uint32(b)+24)=uint16(bR)
*_i32(a,uint32(b)+20)=26254004
bS=m.G0
N=bS-16
m.G0=N
bT=Fn33589(m,l0,b+20,N+15,b+88)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
m.G0=N+16
bV= *_i32(a,uint32(b)+88)
if 0<bV{goto k
}
*_i32(a,uint32(b)+16)=e
O=b+20
bW= *_i32(a,uint32(b)+84)
av=0
bX= *_i32(a,uint32(O)+8)
aw=int32(*_i16(a,uint32(O)+4))
if aw<av{goto ah
}
ax=aw>>5
ai:bY= *_i32(a,uint32(b+16))
bZ=Fn35535(m,O,av,ax,bY,0,bW)
a=m.M
b0= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+8)=b0
if bZ!=0{goto k
}
b1=1
*_u8(a,uint32(l2))=uint8(b1)
k:b2=Fn35521(m,b+20)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
j:Fn35641(m,t)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto b
i:bx= *(*int32)(unsafe.Add(a,_consts[141]))
by=Fn35887(m,bx,c)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by<0{goto aj
}
ak:bC= *(*int32)(unsafe.Add(a,_consts[143]))
Fn37808(m,bC)
a=m.M
goto h
E:be= *_i32(a,uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[144]))
if int32(uint32(be)>>(uint(l)%32))&1!=0{W=l
goto G
}
goto F
H:bf= *_i32(a,uint32(int32(uint32(n)>>3)&8188)+uint32(_consts[144]))
if int32(uint32(bf)>>(uint(n)%32))&1!=0{X=n
goto J
}
goto I
aj:bA= *(*int32)(unsafe.Add(a,_consts[141]))
Fn35878(m,bA,c,b+20)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto ak
K:p=c
q=b+92
aa=4
al:r=int32(*_u16(a,uint32(p)))
if uint32(r)<=127{goto am
}
an:ab=0
ao: *_u8(a,uint32(q))=uint8(ab)
s=int32(*_u16(a,uint32(p+2)))
if uint32(s)<=127{goto ap
}
aq:ac=0
ar: *_u8(a,uint32(q+1))=uint8(ac)
E=2
ad=aa-E
if E<ad{p=p+4
q=q+E
aa=ad
goto al
}
goto L
am:bE= *_i32(a,uint32(int32(uint32(r)>>3)&8188)+uint32(_consts[144]))
if int32(uint32(bE)>>(uint(r)%32))&1!=0{ab=r
goto ao
}
goto an
ap:bF= *_i32(a,uint32(int32(uint32(s)>>3)&8188)+uint32(_consts[144]))
if int32(uint32(bF)>>(uint(s)%32))&1!=0{ac=s
goto ar
}
goto aq
M:u=bL
goto N
O:v=bM
goto P
Q:H=F
goto R
S:ai=u
goto T
U:d=ai
goto V
W:au=base.I32_extend8_s(base.B2i32(d!=0))
goto af
X:bO=Fn35766(m,e+0)
a=m.M
f=bO
goto Y
Z:J=d
goto aa
ab:am=l0+6
goto ac
ae:ar=2
as=1
at=ao-as
if as<at{K=K+ar
ao=at
L=L+ar
goto ad
}
g=I
goto c
ag:bQ=1
*_u8(a,uint32(l2))=uint8(bQ)
goto j
ah:ax=bX
goto ai
}
func Fn35384(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aa,ba,b,f,bb,s,bc,bd,be,ab,j,t,g,ac,k,bf int32
var l,h,u,v,w,x,bg,bh,ad,n,d,ae,af,ag,ah,ai int32
var y,aj,z,ak,A,al,am,an,ao,ap,i,e,bi,aq,bj,bk int32
var bl,ar,as,B,at,C,au,D,E,bm,bn,av,aw,ax,ay,bo int32
var az,bp,F,aA,aB,G,aC,H,bq,aD,br,aE,aF,aG,aH,aI int32
var bs,aJ,I,J,K,aK,aL,aM,L,N,aN,aO,O,aP,aQ,aR int32
var P,Q,aS,aT,R,S,aU,aV,T,aW,aX,aY,o,p,U,aZ int32
var V,W,a0,a1,X,Y,a2,a3,Z,a4,a5,a6,q,r,a7,bt int32
var bu,a8,a9,c int32
aa=0
ba=m.G0
b=ba-288
m.G0=b
f=1
if l4&-3!=0{c=f
goto a
}
bb=int32(*_u8(a,uint32(l0)+8))
switch bb{case 0:goto f
case 1:goto g
default:c=f
}
a:m.G0=b+288
return c
g:n=l0+12
d=int32(*_u8(a,uint32(l0)+9))
ae=1
af=n+d<<(uint(ae)%32)
ag=af+ae
ah=0
ai=int32(*_u8(a,uint32(af)))
if ai==ah{goto h
}
y=ag
aj=ai
z=b+80
ak=aa
i: *_u8(a,uint32(z))=uint8(aj)
A=1
al=y+A
am=ak+A
an=z+A
ao=int32(*_u8(a,uint32(y)))
if ao!=0{y=al
aj=ao
z=an
ak=am
goto i
}
ap=al
i=an
e=am
j:bi= *_i32(a,uint32(l0))
aq=65535
bj=Fn35379(m,n,d,ap,l1-bi,b- -64,b+32,b,i,(200-e)&aq)
a=m.M
bk=Fn3586(m,l3,l1,l4,b+80,(bj+e)&aq)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
if bk==0{c=ah
goto a
}
ar=1
as=l1+ar
if l2<=as{c=ar
goto a
}
B=1
at=d-B
C=at&65535
au=C<<(uint(B)%32)
D=b- -64+au
E=as
k:bm=int32(*_u16(a,uint32(n+au)))
bn=int32(*_u16(a,uint32(D)))
av=bn+1
if uint32(bm)<=uint32(av&65535){goto l
}
aE=av
aF=C
aG=D
m: *_u16(a,uint32(aG))=uint16(aE)
aH=b+aF<<2
aI= *_i32(a,uint32(aH))
bs=Fn37997(m,aI)
a=m.M
*_i32(a,uint32(aH))=bs+aI+1
aJ=0
switch d{case 0:q=i
r=e
goto c
case 1:aZ=aJ
V=i
W=e
goto n
default:}
I=aJ
J=i
K=e
o:aK=b+I<<2
aL= *_i32(a,uint32(aK))
aM=int32(*_u8(a,uint32(aL)))
if aM!=0{goto p
}
P=J
Q=K
q:aS= *_i32(a,uint32(aK)+4)
aT=int32(*_u8(a,uint32(aS)))
if aT!=0{goto r
}
o=P
p=Q
s:U=I+2
if U!=d&254{I=U
J=o
K=p
goto o
}
if d&B==0{q=o
r=p
goto c
}
aZ=U
V=o
W=p
n:a0= *_i32(a,uint32(b+aZ<<2))
a1=int32(*_u8(a,uint32(a0)))
if a1==0{q=V
r=W
goto c
}
X=a0+1
Y=V
a2=W
a3=a1
t: *_u8(a,uint32(Y))=uint8(a3)
Z=1
a4=a2+Z
a5=Y+Z
a6=int32(*_u8(a,uint32(X)))
if a6!=0{X=X+Z
Y=a5
a2=a4
a3=a6
goto t
}
q=a5
r=a4
c:a7=0
*_u8(a,uint32(q))=uint8(a7)
bt=Fn3586(m,l3,E,l4,b+80,r&65535)
a=m.M
bu=m.ExcPending
if bu!=0{goto b
}
if bt==0{c=a7
goto a
}
a8=1
a9=E+a8
if a9<l2{E=a9
goto k
}
c=a8
goto a
f:s=Fn35376(m,l0,l1,l4,b+80,200)
a=m.M
if s==0{c=f
goto a
}
bc=Fn3586(m,l3,l1,l4,b+80,s)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
if bc==0{goto u
}
be=Fn37997(m,b+80)
a=m.M
ab=l1+1
if l2<=ab{c=f
goto a
}
j=be+b+79
t=ab
v:g=int32(*_u8(a,uint32(j)))
if uint32((g-48)&255)<9{goto w
}
if uint32((g-65)&255)<5{u=g
v=j
goto d
}
ac=g
k=j
x:switch ac&255-57{case 0:goto y
default:case 13:goto z
}
A:l=k-1
h=int32(*_u8(a,uint32(l)))
if uint32((h-48)&255)<9{u=h
v=l
goto d
}
if 5<=uint32((h-65)&255){ac=h
k=l
goto x
}
u=h
v=l
d:w=v
x=u+1
e: *_u8(a,uint32(w))=uint8(x)
bg=Fn3586(m,l3,t,l4,b+80,s)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
if bg!=0{goto B
}
c=0
goto a
b:return 0
u:c=0
goto a
w:w=j
x=g+1
goto e
y:w=k
x=65
goto e
z:bf=48
*_u8(a,uint32(k))=uint8(bf)
goto A
B:ad=t+1
if l2<=ad{c=f
goto a
}
t=ad
goto v
h:ap=ag
i=b+80
e=aa
goto j
l:aw=C
ax=D
ay=at
C:bo=0
*_u16(a,uint32(ax))=uint16(bo)
az=aw<<2
bp= *_i32(a,uint32(b+32+az))
*_i32(a,uint32(b+az))=bp
F=1
aA=ay-F
aB=65535
G=aA&aB
aC=G<<(uint(F)%32)
H=aC+(b- -64)
bq=int32(*_u16(a,uint32(H)))
aD=bq+F
br=int32(*_u16(a,uint32(aC+n)))
if uint32(br)<=uint32(aD&aB){aw=G
ax=H
ay=aA
goto C
}
aE=aD
aF=G
aG=H
goto m
p:L=aL+1
N=J
aN=K
aO=aM
D: *_u8(a,uint32(N))=uint8(aO)
O=1
aP=aN+O
aQ=N+O
aR=int32(*_u8(a,uint32(L)))
if aR!=0{L=L+O
N=aQ
aN=aP
aO=aR
goto D
}
P=aQ
Q=aP
goto q
r:R=aS+1
S=P
aU=Q
aV=aT
E: *_u8(a,uint32(S))=uint8(aV)
T=1
aW=aU+T
aX=S+T
aY=int32(*_u8(a,uint32(R)))
if aY!=0{R=R+T
S=aX
aU=aW
aV=aY
goto E
}
o=aX
p=aW
goto s
}
func Fn35764(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,o,w,J,d,x,p,K,L,N,O,P,y,au,av,aw int32
var Q,R,S,z,T,A,U,ax,l,j,g,V,W,X,B,Y int32
var Z,C,aa,ab,ac,ad,k,ae,q,ay,af,az,D,ag,n,e int32
var r,ah,aA,ai,aj,f,ak,al,am,h,E,F,an,s,ao,aB int32
var ap,t,aC,aD,aE,aF,G,aq,ar,as,c,H,I,aG,u,aH int32
var aI,at,v,aJ,aK,aL,b int32
if l2==0{goto r
}
if l3< -1{goto s
}
if l0==0{goto a
}
if l1< -1{goto a
}
if l1&l3<0{goto t
}
if l3<0{goto u
}
l=l3
v:if l==0{goto w
}
j=int32(*_u16(a,uint32(l2)))
if l!=1{goto h
}
if j&63488==55296{goto h
}
if l1<0{goto x
}
if l1==0{goto a
}
r=l0
ah=l1<<1
y:aA=int32(*_u16(a,uint32(r)))
if j&65535==aA{goto z
}
ai=2
aj=ah-ai
if aj!=0{r=r+ai
ah=aj
goto y
}
a:b=0
b:return b
r:return l0
s:return l0
t:i=int32(*_u16(a,uint32(l2)))
if i==0{goto A
}
o=int32(*_u16(a,uint32(l0)))
w=int32(*_u16(a,uint32(l2)+2))
if i&63488==55296{goto i
}
if w&65535!=0{goto i
}
if o&65535!=i{goto B
}
return l0
A:return l0
B:R=l0
S=o
C:if S&65535==0{goto a
}
z=R+2
T=int32(*_u16(a,uint32(z)))
if T!=i{R=z
S=T
goto C
}
b=z
goto b
i:if o&65535==0{goto a
}
J=o
d=l0
D:x=d+2
if J&65535!=i{goto e
}
if w&65535!=0{goto E
}
y=x
F:if l0==d{goto j
}
if i&64512!=56320{goto j
}
au=int32(*_u16(a,uint32(d-2)))
if au&64512==55296{goto e
}
j:av=int32(*_u16(a,uint32(y-2)))
if av&64512!=55296{b=d
goto b
}
aw=int32(*_u16(a,uint32(y)))
if aw&64512!=56320{b=d
goto b
}
e:Q=int32(*_u16(a,uint32(x)))
if Q!=0{J=Q
d=x
goto D
}
goto a
E:p=2
K=w
G:L=int32(*_u16(a,uint32(d+p)))
if L==0{goto a
}
if L!=K&65535{goto e
}
N=2
O=p+N
P=int32(*_u16(a,uint32(l2+p+N)))
if P!=0{p=O
K=P
goto G
}
y=O+d
goto F
u:A=0
H:U=A+2
ax=int32(*_u16(a,uint32(l2+A)))
if ax!=0{A=U
goto H
}
l=(U-2)>>1
goto v
w:return l0
h:f=l<<1
if l1<0{goto I
}
if l1<l{goto a
}
ar=l1<<1
if ar==f-2{goto a
}
as=l0+ar
c=l0
H=l0+f
J:I=c+2
aG=int32(*_u16(a,uint32(c)))
if aG!=j&65535{goto f
}
if f!=2{goto K
}
v=I
L:if l0==c{goto k
}
if j&64512!=56320{goto k
}
aJ=int32(*_u16(a,uint32(c-2)))
if aJ&64512==55296{goto f
}
k:if v==as{b=c
goto b
}
aK=int32(*_u16(a,uint32(v-2)))
if aK&-1024!=55296{b=c
goto b
}
aL=int32(*_u16(a,uint32(v)))
if aL&64512!=56320{b=c
goto b
}
f:if I!=as-f+2{c=I
H=H+2
goto J
}
goto a
x:g=j&65535
if g&63488!=55296{goto M
}
if l0==0{goto N
}
Z=int32(*_u16(a,uint32(l0)))
if Z==0{goto O
}
C=l0+2
if g==Z{goto P
}
ab=int32(*_u16(a,uint32(C)))
if ab!=0{ac=ab
goto l
}
e=0
c:return e
d:e=n
goto c
M:V=int32(*_u16(a,uint32(l0)))
if V==g{n=l0
goto d
}
W=l0
X=V
Q:if X==0{goto R
}
B=W+2
Y=int32(*_u16(a,uint32(B)))
if Y!=g{W=B
X=Y
goto Q
}
n=B
goto d
R:e=0
goto c
N:e=0
goto c
O:e=0
goto c
l:ad=g&56320
k=l0
ae=ac
q=C
S:if g!=ae{goto m
}
if base.B2i32(ad==55296)==0{goto T
}
af=int32(*_u16(a,uint32(k+4)))
if af&64512==56320{D=af
goto n
}
n=k+2
goto d
P:if g&56320!=55296{n=l0
goto d
}
aa=int32(*_u16(a,uint32(C)))
if aa&64512!=56320{n=l0
goto d
}
ac=aa
goto l
U:e=0
goto c
n:ag=2
if D!=0{k=k+ag
ae=D
q=q+ag
goto S
}
goto U
m:az=int32(*_u16(a,uint32(k+4)))
D=az
goto n
T:if ad!=56320{goto V
}
ay=int32(*_u16(a,uint32(k)))
if ay&64512==55296{goto m
}
e=q
goto c
V:e=q
goto c
z:return r
I:ak=0
al=int32(*_u16(a,uint32(l0)))
if al==ak{b=ak
goto b
}
am=al
h=l0
E=l0+f
W:F=h+2
an=65535
if am&an!=j&an{goto o
}
if f!=2{goto X
}
t=F
Y:if l0==h{goto g
}
aC=int32(*_u16(a,uint32(h)))
if aC&-1024!=56320{goto g
}
aD=int32(*_u16(a,uint32(h-2)))
if aD&64512!=55296{goto g
}
G=0
p:if G!=0{b=h
goto b
}
o:aq=int32(*_u16(a,uint32(F)))
if aq!=0{am=aq
h=F
E=E+2
goto W
}
b=0
goto b
X:s=2
Z:ao=int32(*_u16(a,uint32(h+s)))
if ao==0{goto a
}
aB=int32(*_u16(a,uint32(l2+s)))
if ao!=aB{goto o
}
ap=s+2
if f!=ap{s=ap
goto Z
}
t=E
goto Y
g:if t==0{goto q
}
aE=int32(*_u16(a,uint32(t-2)))
if aE&-1024!=55296{goto q
}
aF=int32(*_u16(a,uint32(t)))
if aF&64512==56320{G=0
goto p
}
q:G=1
goto p
K:u=2
aa:aH=int32(*_u16(a,uint32(c+u)))
aI=int32(*_u16(a,uint32(l2+u)))
if aH!=aI{goto f
}
at=u+2
if f!=at{u=at
goto aa
}
v=H
goto L
}
func Fn35778(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,ad,ae,af,l,n,o,h,b,ag,I,J,ah,ai,K,aj int32
var B,L,ak,al,am,an,w,ao,N,C,p,ap,O,P,aq,ar int32
var x,Q,R,as,at,i,g,q,r,s,t,u,S,v,T,y int32
var U,e,au,V,D,E,av,W,F,G,X,z,j,f,k,aw int32
var A,Y,Z,ax,aa,ab,ac,ay,az,H,aA,c int32
d=0
ad=m.G0
ae=m.G4
if ad-ae<65536{goto l
}
af=m.G0
l=af-16
m.G0=l
n= *_i32(a,uint32(l1))
if n<0{goto c
}
if l2<=n{goto c
}
o=1
*_i32(a,uint32(l1))=n+o
h=4
b=m.T0[l0].(func(*base.Module,int32,int32)int32)(m,n,l3)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
switch b-117{case 0:i=d
g=d
q=h
r=h
s=d
t=o
u=h
goto e
case 1,2:goto i
case 3:goto m
default:}
if b!=85{goto i
}
I=8
i=d
g=d
q=I
r=I
s=d
t=o
u=h
e:S= *_i32(a,uint32(l1))
if l2<=S{j=b
f=i
k=g
goto d
}
v=i
T=S
y=g
U=g
n:e=m.T0[l0].(func(*base.Module,int32,int32)int32)(m,T,l3)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if s!=0{goto o
}
V=e-48
if uint32(V&65535)<=9{E=V
goto j
}
if uint32((e-65)&65535)<=5{goto p
}
if 5<uint32((e-97)&65535){j=e
f=v
k=y
goto d
}
D=e-87
q:if D<0{j=e
f=v
k=y
goto d
}
E=D
j:av= *_i32(a,uint32(l1))
W=1
F=av+W
*_i32(a,uint32(l1))=F
G=int32(int64(E)|int64(v<<(uint(u)%32)))
X=U+W
z=base.I32_extend8_s(X)
if l2<=F{j=e
f=G
k=z
goto d
}
if z<r{v=G
T=F
y=z
U=X
goto n
}
j=e
f=G
k=z
d:if k<q{goto c
}
if t==0{goto r
}
s:if 1114111<uint32(f){goto c
}
A= *_i32(a,uint32(l1))
if l2<=A{c=f
goto a
}
if f&2096128!=55296{c=f
goto a
}
Y=A+1
*_i32(a,uint32(l)+12)=Y
Z=m.T0[l0].(func(*base.Module,int32,int32)int32)(m,A,l3)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
if Z==92{goto t
}
H=Z
u:if H&-1024!=56320{c=f
goto a
}
aA= *_i32(a,uint32(l)+12)
*_i32(a,uint32(l1))=aA
c=f<<10+H-56613888
a:m.G0=l+16
return c
l:base.Wasm_trap_unreachable()
for{}
c: *_i32(a,uint32(l1))=n
c= -1
goto a
k:i=d
g=d
q=1
r=2
s=d
t=o
u=h
goto e
i:if b&65528==48{goto v
}
if b==97{goto w
}
if uint32(b)<97{goto f
}
switch b-98{case 0:w=26274916
goto g
default:case 3:goto x
}
if uint32(b)<101{goto y
}
switch b-102{case 0:w=26274924
goto g
default:case 8:goto z
}
if uint32(b)<110{goto f
}
if b==114{goto A
}
if uint32(b)<114{goto f
}
switch b-116{case 0:w=26274936
goto g
default:case 2:goto B
}
f:if b&64512!=55296{goto C
}
Q= *_i32(a,uint32(l1))
if l2<=Q{goto D
}
R=m.T0[l0].(func(*base.Module,int32,int32)int32)(m,Q,l3)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if R&64512!=56320{c=b
goto a
}
at= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=at+1
c=b<<10+R-56613888
goto a
m:J= *_i32(a,uint32(l1))
if l2<=J{goto k
}
ah=m.T0[l0].(func(*base.Module,int32,int32)int32)(m,J,l3)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if ah!=123{goto k
}
K=1
aj= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=aj+K
i=d
g=d
q=K
r=8
s=d
t=0
u=h
goto e
b:return 0
v:B=1
L=3
i=b-48
g=B
q=B
r=L
s=B
t=o
u=L
goto e
w:ak=int32(*(*uint16)(unsafe.Add(a,_consts[145])))
c=ak
goto a
y:N=99
if b!=N{goto f
}
C= *_i32(a,uint32(l1))
if l2<=C{c=N
goto a
}
*_i32(a,uint32(l1))=C+1
p=m.T0[l0].(func(*base.Module,int32,int32)int32)(m,C,l3)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
if p&64512!=55296{x=p
goto h
}
O= *_i32(a,uint32(l1))
if l2<=O{x=p
goto h
}
P=m.T0[l0].(func(*base.Module,int32,int32)int32)(m,O,l3)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if P&64512!=56320{x=p
goto h
}
ar= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ar+1
x=p<<10+P-56613888
h:c=x&31
goto a
g:ao=int32(*_u16(a,uint32(w)+2))
c=ao
goto a
x:al=int32(*(*uint16)(unsafe.Add(a,_consts[146])))
c=al
goto a
B:w=26274940
goto g
z:an=int32(*(*uint16)(unsafe.Add(a,_consts[147])))
c=an
goto a
A:am=int32(*(*uint16)(unsafe.Add(a,_consts[148])))
c=am
goto a
C:c=b
goto a
D:c=b
goto a
o:if e&65528!=48{j=e
f=v
k=y
goto d
}
D=e-48
goto q
p:E=e-55
goto j
r:if j!=125{goto c
}
aw= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=aw+1
goto s
t:if l2<=Y{c=f
goto a
}
aa=12
ab=A+aa
if ab<l2{goto E
}
ac=l2
F:ay=Fn35778(m,l0,l+aa,ac,l3)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
H=ay
goto u
E:ac=ab
goto F
}
func Fn36230(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var c,t,R,al,am,u,an,ao,ap,aq,v,w,S,x,e,y int32
var ar,z,j,T,A,as,B,h,at,au,k,C,av,aw,U,D int32
var E,ax,ay,az,V,W,F,l,n,G,X,Y,H,aA,f,aB int32
var Z,I,aC,J,aD,aE,aa,ab,o,p,K,q,aF,aG,g,ac int32
var aH,aI,ad,L,aJ,N,aK,ae,aL,aM,af,ag,aN,aO,i,aP int32
var aQ,aR,aS,aT,ah,b,aU,ai,aV,aj,aW,aX,aY,aZ,a0,a1 int32
var a2,a3,a4,a5,O,r,P,a6,a7,a8,s,ak,Q,d,a9,ba int32
var bb,bc int32
c=0
t= *_i32(a,uint32(l0)+380)
if t==c{w=l3
goto g
}
if uint32(l2-l3)<=uint32(t){goto m
}
R=l3+t
al= *_i32(a,uint32(l0)+68)
am= *_i32(a,uint32(al)+8)
if am==1{goto n
}
u=l3
o:an= *_i32(a,uint32(l0)+68)
ao= *_i32(a,uint32(an))
ap=m.T0[ao].(func(*base.Module,int32)int32)(m,u)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
v=ap+u
if uint32(v)<uint32(R){u=v
goto o
}
w=v
g:S=l2-l4
x=l0+120
e=w
y=c
p:ar= *_i32(a,uint32(l0)+88)
switch ar-1{case 0:goto q
case 1:goto r
case 2:goto s
case 3:goto t
default:b=e
}
c:if b==0{d=c
goto a
}
if uint32(l4)<=uint32(b){d=c
goto a
}
aU= *_i32(a,uint32(l0)+380)
if uint32(b-l3)<uint32(aU){goto e
}
ai= *_i32(a,uint32(l0)+108)
if ai!=512{goto u
}
if l2==b{goto d
}
a2= *_i32(a,uint32(l0)+68)
a3= *_i32(a,uint32(a2)+16)
a4=m.T0[a3].(func(*base.Module,int32,int32)int32)(m,b,l2)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
if a4==0{goto e
}
d:O= *_i32(a,uint32(l0)+384)
switch O+1{case 0:goto v
case 1:goto w
default:}
r=b-l1
if uint32(r)<uint32(O){goto x
}
P=b-O
*_i32(a,uint32(l5))=P
if uint32(P)<=uint32(l3){s=r
goto f
}
a6= *_i32(a,uint32(l0)+68)
a7=Fn36241(m,a6,l3,P)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
*_i32(a,uint32(l5))=a7
s=r
f:ak= *_i32(a,uint32(l0)+380)
if uint32(s)<uint32(ak){Q=l1
goto h
}
Q=b-ak
h: *_i32(a,uint32(l6))=Q
d=1
a:return d
m:return 0
n:w=R
goto g
b:return 0
e:a9= *_i32(a,uint32(l0)+68)
ba= *_i32(a,uint32(a9))
bb=m.T0[ba].(func(*base.Module,int32)int32)(m,b)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
e=bb+b
y=b
goto p
i:b=f+(l-F+Y)
goto c
t:if uint32(l4)<=uint32(e){d=c
goto a
}
aO= *_i32(a,uint32(l0)+68)
i=e
y:aP=int32(*_u8(a,uint32(i)))
aQ=int32(*_u8(a,uint32(x+aP)))
if aQ!=0{b=i
goto c
}
aR= *_i32(a,uint32(aO))
aS=m.T0[aR].(func(*base.Module,int32)int32)(m,i)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
ah=aS+i
if uint32(ah)<uint32(l4){i=ah
goto y
}
d=c
goto a
s:ab= *_i32(a,uint32(l0)+116)
o=ab-1
p= *_i32(a,uint32(l0)+112)
K=o-p
if S<K{goto z
}
q=l4
A:if uint32(q)<=uint32(e){d=c
goto a
}
aF= *_i32(a,uint32(l0)+376)
aG= *_i32(a,uint32(l0)+68)
g=e
B:ac=g+K
aH=int32(*_u8(a,uint32(ac)))
aI=int32(*_u8(a,uint32(o)))
if aH!=aI{goto j
}
if p==o{b=g
goto c
}
ad=o
L=g+(ab-p)-2
C:aJ=int32(*_u8(a,uint32(L)))
N=ad-1
aK=int32(*_u8(a,uint32(N)))
if aJ!=aK{goto j
}
if N!=p{ad=N
L=L-1
goto C
}
b=g
goto c
r:W= *_i32(a,uint32(l0)+376)
F= *_i32(a,uint32(l0)+116)
l= *_i32(a,uint32(l0)+112)
n=F-l
if S<n{goto D
}
G=l4+n
E:X=e+n-1
if uint32(G)<=uint32(X){d=c
goto a
}
Y=1
H=F-Y
aA=int32(*_u8(a,uint32(H)))
f=X
F:aB=int32(*_u8(a,uint32(f)))
if aB!=aA{goto k
}
if l==H{goto i
}
Z=H
I=f-1
G:aC=int32(*_u8(a,uint32(I)))
J=Z-1
aD=int32(*_u8(a,uint32(J)))
if aC!=aD{goto k
}
if J!=l{Z=J
I=I-1
goto G
}
goto i
q:z= *_i32(a,uint32(l0)+112)
j= *_i32(a,uint32(l0)+116)
T=z-j+l2+1
if uint32(l4)<uint32(T){goto H
}
A=T
I:if uint32(A)<=uint32(e){d=c
goto a
}
as= *_i32(a,uint32(l0)+68)
B=z+1
h=e
J:at=int32(*_u8(a,uint32(h)))
au=int32(*_u8(a,uint32(z)))
if at==au{goto K
}
L:ax= *_i32(a,uint32(as))
ay=m.T0[ax].(func(*base.Module,int32)int32)(m,h)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
V=ay+h
if uint32(V)<uint32(A){h=V
goto J
}
d=c
goto a
H:A=l4
goto I
K:if uint32(j)<=uint32(B){E=B
goto l
}
k=B
C=h+1
M:av=int32(*_u8(a,uint32(k)))
aw=int32(*_u8(a,uint32(C)))
if av!=aw{E=k
goto l
}
U=1
D=k+U
if uint32(D)<uint32(j){k=D
C=C+U
goto M
}
E=D
l:if E==j{b=h
goto c
}
goto L
D:if n<=l2-e{G=l2
goto E
}
return 0
k:if l2-f<=W{d=c
goto a
}
aE=int32(*_u8(a,uint32(f+W)))
aa=int32(*_u8(a,uint32(x+aE)))
if G-f<=aa{d=c
goto a
}
f=f+aa
goto F
z:q=l2-K
goto A
N:d=c
goto a
j:ae=ac+aF
if uint32(l2)<=uint32(ae){d=c
goto a
}
aL=int32(*_u8(a,uint32(ae)))
aM=int32(*_u8(a,uint32(x+aL)))
af=g+aM
if uint32(q)<=uint32(af){d=c
goto a
}
ag=Fn36241(m,aG,g,af)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
if uint32(ag)<uint32(q){g=ag
goto B
}
goto N
u:if ai!=32{goto d
}
if l1==b{goto d
}
aV= *_i32(a,uint32(l0)+68)
if y!=0{goto O
}
aj=l1
P:aW=Fn36242(m,aV,aj,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
aY= *_i32(a,uint32(l0)+68)
aZ= *_i32(a,uint32(aY)+16)
a0=m.T0[aZ].(func(*base.Module,int32,int32)int32)(m,aW,l2)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
if a0==0{goto e
}
goto d
O:aj=y
goto P
w: *_i32(a,uint32(l5))=b
Q=b
goto h
v:s=b-l1
goto f
x: *_i32(a,uint32(l5))=l1
s=r
goto f
}
func Fn38025(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var cz,h,w,x,y,cA,t,i,Q,at,L,cB,f,a1,an,r int32
var d,cC,z,au,cD,cE,R,a2,a3,a4,a5,a6,A,S,av,T int32
var a7,a8,a9,ba,l,bb,bc,cF,cG,cH,cI,aw,ax,b,j,U int32
var cJ,cK,cL,bd,cM,be,bf,cN,cO,ao,V,B,ay,cP,cQ,W int32
var bg,bh,bi,bj,bk,C,X,az,Y,bl,bm,n,bn,bo,cR,cS int32
var cT,cU,aA,aB,u,aC,bp,bq,br,cV,aD,bs,bt,N,aE,bu int32
var bv,bw,cW,aF,D,cX,bx,by,bz,cY,cZ,bA,bB,bC,bD,c0 int32
var c1,Z,ap,bE,bF,aG,c2,bG,bH,c3,bI,bJ,bK,aq,aa,ab int32
var E,aH,c4,c5,ac,bL,bM,bN,bO,bP,F,ad,aI,ae,bQ,bR int32
var o,bS,bT,c6,c7,c8,c9,aJ,aK,bU,bV,da,aL,O,bW,db int32
var g,bX,ar,s,e,dc,G,aM,dd,de,af,bY,bZ,b0,b1,b2 int32
var H,ag,aN,ah,b3,b4,b5,b6,p,b7,b8,df,dg,dh,di,aO int32
var aP,c,k,ai,dj,dk,dl,b9,dm,ca,cb,dn,do,as,aj,I int32
var aQ,dp,dq,ak,cc,cd,ce,cf,cg,J,al,aR,am,ch,ci,q int32
var cj,ck,dr,ds,dt,du,aS,aT,v,aU,cl,cm,cn,dv,aV,co int32
var cp,P,aW,cq,cr,cs,dw,aX,K,dx,ct,cu,cv,aY,cw,cx int32
var cy,aZ,a0 int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_=cD,cG,cK,cN,cP,cS,c4,c7,dd,dg,dk,dn,dp,ds
if l0==0{goto v
}
if 4294967232<=uint32(l1){goto w
}
if uint32(l1)<11{goto x
}
h=(l1+19)& -16
y:w=l0-4
x= *_i32(a,uint32(w))
y=x& -8
if x&3==0{goto z
}
t=l0-8
i=t+y
if uint32(h)<=uint32(y){goto A
}
cY= *(*int32)(unsafe.Add(a,_consts[149]))
if cY==i{goto B
}
c0= *(*int32)(unsafe.Add(a,_consts[150]))
if c0==i{goto C
}
aq= *_i32(a,uint32(i)+4)
if aq&2!=0{goto c
}
aa=aq&-8+y
if uint32(aa)<uint32(h){goto c
}
ab=aa-h
E= *_i32(a,uint32(i)+12)
if uint32(aq)<=255{goto D
}
ac= *_i32(a,uint32(i)+24)
if E!=i{goto E
}
bM= *_i32(a,uint32(i)+20)
if bM!=0{goto F
}
bN= *_i32(a,uint32(i)+16)
if bN==0{goto G
}
bO=bN
bP=i+16
H:ad=bO
ae=bP
F=ad
aI=ae
p:bQ= *_i32(a,uint32(F)+20)
if bQ!=0{ad=bQ
ae=F+20
F=ad
aI=ae
goto p
}
bR= *_i32(a,uint32(F)+16)
if bR!=0{ad=bR
ae=F+16
F=ad
aI=ae
goto p
}
*_i32(a,uint32(aI))=0
o=F
q:if ac==0{goto h
}
bS= *_i32(a,uint32(i)+28)
bT=bS<<2
c6= *_i32(a,uint32(bT)+uint32(_consts[151]))
if c6==i{goto I
}
c9= *_i32(a,uint32(ac)+16)
if i==c9{goto J
}
*_i32(a,uint32(ac)+20)=o
K:if o==0{goto h
}
L: *_i32(a,uint32(o)+24)=ac
aJ= *_i32(a,uint32(i)+16)
if aJ!=0{goto M
}
N:aK= *_i32(a,uint32(i)+20)
if aK==0{goto h
}
*_i32(a,uint32(o)+20)=aK
*_i32(a,uint32(aK)+24)=o
h:if uint32(ab)<=15{goto O
}
aL=1
*_i32(a,uint32(w))=h|x&aL|2
O=h+t
*_i32(a,uint32(O)+4)=ab|3
bW=t+aa
db= *_i32(a,uint32(bW)+4)
*_i32(a,uint32(bW)+4)=db|aL
g=O+ab
bX= *_i32(a,uint32(O)+4)
if bX&aL!=0{c=O
k=ab
goto a
}
if bX&2==0{goto i
}
ar= *_i32(a,uint32(O))
s=ar+ab
e=O-ar
dc= *(*int32)(unsafe.Add(a,_consts[150]))
if e!=dc{goto P
}
b5= *_i32(a,uint32(g)+4)
b6=3
if b5&b6!=b6{c=e
k=s
goto a
}
*_i32(a,uint32(g)+4)=b5& -2
*(*int32)(unsafe.Add(a,_consts[152]))=s
*_i32(a,uint32(g))=s
*_i32(a,uint32(e)+4)=s|1
d:return l0
v:cz=Fn38022(m,l1)
a=m.M
return cz
w: *(*int32)(unsafe.Add(a,_consts[17]))=48
return 0
x:h=16
goto y
j:return a0
c:aY=Fn38022(m,l1)
a=m.M
if aY==0{goto Q
}
cw= *_i32(a,uint32(w))
if cw&3!=0{goto R
}
cx= -8
S:cy=cx+cw&-8
if uint32(cy)<uint32(l1){goto T
}
aZ=l1
U:if aZ!=0{goto V
}
W:Fn38023(m,l0)
a=m.M
a0=aY
goto j
z:if uint32(h)<256{goto c
}
if uint32(y)<=uint32(h){goto c
}
cA= *(*int32)(unsafe.Add(a,_consts[153]))
if uint32(y-h)<=uint32(cA<<1){a0=l0
goto j
}
goto c
A:Q=y-h
if uint32(Q)<16{a0=l0
goto j
}
at=1
*_i32(a,uint32(w))=h|x&at|2
L=h+t
*_i32(a,uint32(L)+4)=Q|3
cB= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=cB|at
f=L+Q
a1= *_i32(a,uint32(L)+4)
if a1&at!=0{b=L
j=Q
goto b
}
if a1&2==0{goto k
}
an= *_i32(a,uint32(L))
r=an+Q
d=L-an
cC= *(*int32)(unsafe.Add(a,_consts[150]))
if d!=cC{goto X
}
a9= *_i32(a,uint32(f)+4)
ba=3
if a9&ba!=ba{b=d
j=r
goto b
}
*_i32(a,uint32(f)+4)=a9& -2
*(*int32)(unsafe.Add(a,_consts[152]))=r
*_i32(a,uint32(f))=r
*_i32(a,uint32(d)+4)=r|1
e:return l0
k:goto e
b:U= *_i32(a,uint32(f)+4)
if U&2==0{goto Y
}
*_i32(a,uint32(f)+4)=U& -2
*_i32(a,uint32(b+j))=j
*_i32(a,uint32(b)+4)=j|1
u=j
Z:if uint32(u)<=255{goto aa
}
if uint32(u)<=16777215{goto ab
}
N=31
ac: *_i32(a,uint32(b)+28)=N
*_i64(a,uint32(b)+16)=0
aE=N<<2
bu= *(*int32)(unsafe.Add(a,_consts[154]))
bv=int32(1)<<(uint(N)%32)
if bu&bv==0{goto ad
}
if N!=31{goto ae
}
bw=0
af:cW= *_i32(a,uint32(aE)+uint32(_consts[151]))
aF=u<<(uint(bw)%32)
D=cW
ag:cX= *_i32(a,uint32(D)+4)
if cX&-8==u{goto ah
}
bx=D+int32(uint32(aF)>>29)&4
by= *_i32(a,uint32(bx)+16)
if by!=0{aF=aF<<1
D=by
goto ag
}
*_i32(a,uint32(bx+16))=b
*_i32(a,uint32(b)+24)=D
*_i32(a,uint32(b)+12)=b
*_i32(a,uint32(b)+8)=b
goto e
l:if R==0{b=d
j=r
goto b
}
bb= *_i32(a,uint32(d)+28)
bc=bb<<2
cF= *_i32(a,uint32(bc)+uint32(_consts[151]))
if cF==d{goto ai
}
cI= *_i32(a,uint32(R)+16)
if d==cI{goto aj
}
*_i32(a,uint32(R)+20)=l
ak:if l==0{b=d
j=r
goto b
}
al: *_i32(a,uint32(l)+24)=R
aw= *_i32(a,uint32(d)+16)
if aw!=0{goto am
}
an:ax= *_i32(a,uint32(d)+20)
if ax==0{b=d
j=r
goto b
}
*_i32(a,uint32(l)+20)=ax
*_i32(a,uint32(ax)+24)=l
b=d
j=r
goto b
ao:l=0
goto l
ap: *_i32(a,uint32(z)+8)=au
*_i32(a,uint32(au)+12)=z
b=d
j=r
goto b
X:z= *_i32(a,uint32(d)+12)
if uint32(an)<=255{goto aq
}
R= *_i32(a,uint32(d)+24)
if d!=z{goto ar
}
a3= *_i32(a,uint32(d)+20)
if a3!=0{goto as
}
a4= *_i32(a,uint32(d)+16)
if a4==0{goto ao
}
a5=a4
a6=d+16
at:S=a5
T=a6
A=S
av=T
r:a7= *_i32(a,uint32(A)+20)
if a7!=0{S=a7
T=A+20
A=S
av=T
goto r
}
a8= *_i32(a,uint32(A)+16)
if a8!=0{S=a8
T=A+16
A=S
av=T
goto r
}
*_i32(a,uint32(av))=0
l=A
goto l
aq:au= *_i32(a,uint32(d)+8)
if z!=au{goto ap
}
cD=28257612
cE= *(*int32)(unsafe.Add(a,_consts[155]))
*(*int32)(unsafe.Add(a,_consts[155]))=cE&base.I32_rotl(int32(-2),int32(uint32(an)>>3))
b=d
j=r
goto b
ar:a2= *_i32(a,uint32(d)+8)
*_i32(a,uint32(a2)+12)=z
*_i32(a,uint32(z)+8)=a2
l=z
goto l
as:a5=a3
a6=d+20
goto at
ai: *_i32(a,uint32(bc)+uint32(_consts[151]))=l
if l!=0{goto al
}
cG=28257616
cH= *(*int32)(unsafe.Add(a,_consts[154]))
*(*int32)(unsafe.Add(a,_consts[154]))=cH&base.I32_rotl(int32(-2),bb)
b=d
j=r
goto b
aj: *_i32(a,uint32(R)+16)=l
goto ak
am: *_i32(a,uint32(l)+16)=aw
*_i32(a,uint32(aw)+24)=l
goto an
f: *_i32(a,uint32(b+V))=V
*_i32(a,uint32(b)+4)=V|1
if b!=bf{u=V
goto Z
}
*(*int32)(unsafe.Add(a,_consts[152]))=V
goto e
m:if W==0{goto f
}
bn= *_i32(a,uint32(f)+28)
bo=bn<<2
cR= *_i32(a,uint32(bo)+uint32(_consts[151]))
if cR==f{goto au
}
cU= *_i32(a,uint32(W)+16)
if f==cU{goto av
}
*_i32(a,uint32(W)+20)=n
aw:if n==0{goto f
}
ax: *_i32(a,uint32(n)+24)=W
aA= *_i32(a,uint32(f)+16)
if aA!=0{goto ay
}
az:aB= *_i32(a,uint32(f)+20)
if aB==0{goto f
}
*_i32(a,uint32(n)+20)=aB
*_i32(a,uint32(aB)+24)=n
goto f
aA:n=0
goto m
Y:cJ= *(*int32)(unsafe.Add(a,_consts[149]))
if cJ==f{goto aB
}
bf= *(*int32)(unsafe.Add(a,_consts[150]))
if bf==f{goto aC
}
V=U&-8+j
B= *_i32(a,uint32(f)+12)
if uint32(U)<=255{goto aD
}
W= *_i32(a,uint32(f)+24)
if B!=f{goto aE
}
bh= *_i32(a,uint32(f)+20)
if bh!=0{goto aF
}
bi= *_i32(a,uint32(f)+16)
if bi==0{goto aA
}
bj=bi
bk=f+16
aG:X=bj
Y=bk
C=X
az=Y
s:bl= *_i32(a,uint32(C)+20)
if bl!=0{X=bl
Y=C+20
C=X
az=Y
goto s
}
bm= *_i32(a,uint32(C)+16)
if bm!=0{X=bm
Y=C+16
C=X
az=Y
goto s
}
*_i32(a,uint32(az))=0
n=C
goto m
aB: *(*int32)(unsafe.Add(a,_consts[149]))=b
cK=28257624
cL= *(*int32)(unsafe.Add(a,_consts[156]))
bd=cL+j
*(*int32)(unsafe.Add(a,_consts[156]))=bd
*_i32(a,uint32(b)+4)=bd|1
cM= *(*int32)(unsafe.Add(a,_consts[150]))
if b!=cM{goto k
}
be=0
*(*int32)(unsafe.Add(a,_consts[152]))=be
*(*int32)(unsafe.Add(a,_consts[150]))=be
goto e
aC: *(*int32)(unsafe.Add(a,_consts[150]))=b
cN=28257620
cO= *(*int32)(unsafe.Add(a,_consts[152]))
ao=cO+j
*(*int32)(unsafe.Add(a,_consts[152]))=ao
*_i32(a,uint32(b)+4)=ao|1
*_i32(a,uint32(b+ao))=ao
goto e
aD:ay= *_i32(a,uint32(f)+8)
if ay!=B{*_i32(a,uint32(B)+8)=ay
*_i32(a,uint32(ay)+12)=B
goto f
}
cP=28257612
cQ= *(*int32)(unsafe.Add(a,_consts[155]))
*(*int32)(unsafe.Add(a,_consts[155]))=cQ&base.I32_rotl(int32(-2),int32(uint32(U)>>3))
goto f
aE:bg= *_i32(a,uint32(f)+8)
*_i32(a,uint32(bg)+12)=B
*_i32(a,uint32(B)+8)=bg
n=B
goto m
aF:bj=bh
bk=f+20
goto aG
au: *_i32(a,uint32(bo)+uint32(_consts[151]))=n
if n!=0{goto ax
}
cS=28257616
cT= *(*int32)(unsafe.Add(a,_consts[154]))
*(*int32)(unsafe.Add(a,_consts[154]))=cT&base.I32_rotl(int32(-2),bn)
goto f
av: *_i32(a,uint32(W)+16)=n
goto aw
ay: *_i32(a,uint32(n)+16)=aA
*_i32(a,uint32(aA)+24)=n
goto az
aa:aC=u&248
bp=aC+28257652
bq= *(*int32)(unsafe.Add(a,_consts[155]))
br=int32(1)<<(uint(int32(uint32(u)>>3))%32)
if bq&br==0{goto aH
}
cV= *_i32(a,uint32(aC)+uint32(_consts[157]))
aD=cV
aI: *_i32(a,uint32(aD)+12)=b
*_i32(a,uint32(aC)+uint32(_consts[157]))=b
*_i32(a,uint32(b)+12)=bp
*_i32(a,uint32(b)+8)=aD
goto e
aH: *(*int32)(unsafe.Add(a,_consts[155]))=int32(int64(br)|int64(bq))
aD=bp
goto aI
ab:bs=base.I32_clz(int32(uint32(u)>>8))
bt=1
N=int32(uint32(u)>>(uint(38-bs)%32))&bt|bs<<(uint(bt)%32)^62
goto ac
ad: *_i32(a,uint32(aE)+uint32(_consts[151]))=b
*(*int32)(unsafe.Add(a,_consts[154]))=int32(int64(bv)|int64(bu))
*_i32(a,uint32(b)+24)=aE+28257916
*_i32(a,uint32(b)+8)=b
*_i32(a,uint32(b)+12)=b
goto e
ae:bw=25-int32(uint32(N)>>1)
goto af
ah:bz= *_i32(a,uint32(D)+8)
*_i32(a,uint32(bz)+12)=b
*_i32(a,uint32(D)+8)=b
*_i32(a,uint32(b)+24)=0
*_i32(a,uint32(b)+12)=D
*_i32(a,uint32(b)+8)=bz
goto k
B:cZ= *(*int32)(unsafe.Add(a,_consts[156]))
bA=cZ+y
if uint32(bA)<=uint32(h){goto c
}
bB=1
*_i32(a,uint32(w))=h|x&bB|2
bC=h+t
*(*int32)(unsafe.Add(a,_consts[149]))=bC
bD=bA-h
*(*int32)(unsafe.Add(a,_consts[156]))=bD
*_i32(a,uint32(bC)+4)=bD|bB
return l0
C:c1= *(*int32)(unsafe.Add(a,_consts[152]))
Z=c1+y
if uint32(Z)<uint32(h){goto c
}
ap=Z-h
if 16<=uint32(ap){goto aJ
}
bG=1
*_i32(a,uint32(w))=x&bG|Z|2
bH=Z+t
c3= *_i32(a,uint32(bH)+4)
*_i32(a,uint32(bH)+4)=c3|bG
bI=0
bJ=bI
bK=bI
aK: *(*int32)(unsafe.Add(a,_consts[150]))=bK
*(*int32)(unsafe.Add(a,_consts[152]))=bJ
return l0
aJ:bE=1
*_i32(a,uint32(w))=h|x&bE|2
bF=h+t
*_i32(a,uint32(bF)+4)=ap|bE
aG=Z+t
*_i32(a,uint32(aG))=ap
c2= *_i32(a,uint32(aG)+4)
*_i32(a,uint32(aG)+4)=c2& -2
bJ=ap
bK=bF
goto aK
D:aH= *_i32(a,uint32(i)+8)
if aH!=E{*_i32(a,uint32(E)+8)=aH
*_i32(a,uint32(aH)+12)=E
goto h
}
c4=28257612
c5= *(*int32)(unsafe.Add(a,_consts[155]))
*(*int32)(unsafe.Add(a,_consts[155]))=c5&base.I32_rotl(int32(-2),int32(uint32(aq)>>3))
goto h
E:bL= *_i32(a,uint32(i)+8)
*_i32(a,uint32(bL)+12)=E
*_i32(a,uint32(E)+8)=bL
o=E
goto q
G:o=0
goto q
F:bO=bM
bP=i+20
goto H
I: *_i32(a,uint32(bT)+uint32(_consts[151]))=o
if o!=0{goto L
}
c7=28257616
c8= *(*int32)(unsafe.Add(a,_consts[154]))
*(*int32)(unsafe.Add(a,_consts[154]))=c8&base.I32_rotl(int32(-2),bS)
goto h
J: *_i32(a,uint32(ac)+16)=o
goto K
M: *_i32(a,uint32(o)+16)=aJ
*_i32(a,uint32(aJ)+24)=o
goto N
O:bU=1
*_i32(a,uint32(w))=x&bU|aa|2
bV=t+aa
da= *_i32(a,uint32(bV)+4)
*_i32(a,uint32(bV)+4)=da|bU
return l0
i:goto d
a:ai= *_i32(a,uint32(g)+4)
if ai&2==0{goto aL
}
*_i32(a,uint32(g)+4)=ai& -2
*_i32(a,uint32(c+k))=k
*_i32(a,uint32(c)+4)=k|1
v=k
aM:if uint32(v)<=255{goto aN
}
if uint32(v)<=16777215{goto aO
}
P=31
aP: *_i32(a,uint32(c)+28)=P
*_i64(a,uint32(c)+16)=0
aW=P<<2
cq= *(*int32)(unsafe.Add(a,_consts[154]))
cr=int32(1)<<(uint(P)%32)
if cq&cr==0{goto aQ
}
if P!=31{goto aR
}
cs=0
aS:dw= *_i32(a,uint32(aW)+uint32(_consts[151]))
aX=v<<(uint(cs)%32)
K=dw
aT:dx= *_i32(a,uint32(K)+4)
if dx&-8==v{goto aU
}
ct=K+int32(uint32(aX)>>29)&4
cu= *_i32(a,uint32(ct)+16)
if cu!=0{aX=aX<<1
K=cu
goto aT
}
*_i32(a,uint32(ct+16))=c
*_i32(a,uint32(c)+24)=K
*_i32(a,uint32(c)+12)=c
*_i32(a,uint32(c)+8)=c
goto d
n:if af==0{c=e
k=s
goto a
}
b7= *_i32(a,uint32(e)+28)
b8=b7<<2
df= *_i32(a,uint32(b8)+uint32(_consts[151]))
if df==e{goto aV
}
di= *_i32(a,uint32(af)+16)
if e==di{goto aW
}
*_i32(a,uint32(af)+20)=p
aX:if p==0{c=e
k=s
goto a
}
aY: *_i32(a,uint32(p)+24)=af
aO= *_i32(a,uint32(e)+16)
if aO!=0{goto aZ
}
a0:aP= *_i32(a,uint32(e)+20)
if aP==0{c=e
k=s
goto a
}
*_i32(a,uint32(p)+20)=aP
*_i32(a,uint32(aP)+24)=p
c=e
k=s
goto a
a1:p=0
goto n
a2: *_i32(a,uint32(G)+8)=aM
*_i32(a,uint32(aM)+12)=G
c=e
k=s
goto a
P:G= *_i32(a,uint32(e)+12)
if uint32(ar)<=255{goto a3
}
af= *_i32(a,uint32(e)+24)
if e!=G{goto a4
}
bZ= *_i32(a,uint32(e)+20)
if bZ!=0{goto a5
}
b0= *_i32(a,uint32(e)+16)
if b0==0{goto a1
}
b1=b0
b2=e+16
a6:ag=b1
ah=b2
H=ag
aN=ah
t:b3= *_i32(a,uint32(H)+20)
if b3!=0{ag=b3
ah=H+20
H=ag
aN=ah
goto t
}
b4= *_i32(a,uint32(H)+16)
if b4!=0{ag=b4
ah=H+16
H=ag
aN=ah
goto t
}
*_i32(a,uint32(aN))=0
p=H
goto n
a3:aM= *_i32(a,uint32(e)+8)
if G!=aM{goto a2
}
dd=28257612
de= *(*int32)(unsafe.Add(a,_consts[155]))
*(*int32)(unsafe.Add(a,_consts[155]))=de&base.I32_rotl(int32(-2),int32(uint32(ar)>>3))
c=e
k=s
goto a
a4:bY= *_i32(a,uint32(e)+8)
*_i32(a,uint32(bY)+12)=G
*_i32(a,uint32(G)+8)=bY
p=G
goto n
a5:b1=bZ
b2=e+20
goto a6
aV: *_i32(a,uint32(b8)+uint32(_consts[151]))=p
if p!=0{goto aY
}
dg=28257616
dh= *(*int32)(unsafe.Add(a,_consts[154]))
*(*int32)(unsafe.Add(a,_consts[154]))=dh&base.I32_rotl(int32(-2),b7)
c=e
k=s
goto a
aW: *_i32(a,uint32(af)+16)=p
goto aX
aZ: *_i32(a,uint32(p)+16)=aO
*_i32(a,uint32(aO)+24)=p
goto a0
g: *_i32(a,uint32(c+aj))=aj
*_i32(a,uint32(c)+4)=aj|1
if c!=cb{v=aj
goto aM
}
*(*int32)(unsafe.Add(a,_consts[152]))=aj
goto d
o:if ak==0{goto g
}
cj= *_i32(a,uint32(g)+28)
ck=cj<<2
dr= *_i32(a,uint32(ck)+uint32(_consts[151]))
if dr==g{goto a7
}
du= *_i32(a,uint32(ak)+16)
if g==du{goto a8
}
*_i32(a,uint32(ak)+20)=q
a9:if q==0{goto g
}
ba: *_i32(a,uint32(q)+24)=ak
aS= *_i32(a,uint32(g)+16)
if aS!=0{goto bb
}
bc:aT= *_i32(a,uint32(g)+20)
if aT==0{goto g
}
*_i32(a,uint32(q)+20)=aT
*_i32(a,uint32(aT)+24)=q
goto g
bd:q=0
goto o
aL:dj= *(*int32)(unsafe.Add(a,_consts[149]))
if dj==g{goto be
}
cb= *(*int32)(unsafe.Add(a,_consts[150]))
if cb==g{goto bf
}
aj=ai&-8+k
I= *_i32(a,uint32(g)+12)
if uint32(ai)<=255{goto bg
}
ak= *_i32(a,uint32(g)+24)
if I!=g{goto bh
}
cd= *_i32(a,uint32(g)+20)
if cd!=0{goto bi
}
ce= *_i32(a,uint32(g)+16)
if ce==0{goto bd
}
cf=ce
cg=g+16
bj:al=cf
am=cg
J=al
aR=am
u:ch= *_i32(a,uint32(J)+20)
if ch!=0{al=ch
am=J+20
J=al
aR=am
goto u
}
ci= *_i32(a,uint32(J)+16)
if ci!=0{al=ci
am=J+16
J=al
aR=am
goto u
}
*_i32(a,uint32(aR))=0
q=J
goto o
be: *(*int32)(unsafe.Add(a,_consts[149]))=c
dk=28257624
dl= *(*int32)(unsafe.Add(a,_consts[156]))
b9=dl+k
*(*int32)(unsafe.Add(a,_consts[156]))=b9
*_i32(a,uint32(c)+4)=b9|1
dm= *(*int32)(unsafe.Add(a,_consts[150]))
if c!=dm{goto i
}
ca=0
*(*int32)(unsafe.Add(a,_consts[152]))=ca
*(*int32)(unsafe.Add(a,_consts[150]))=ca
goto d
bf: *(*int32)(unsafe.Add(a,_consts[150]))=c
dn=28257620
do= *(*int32)(unsafe.Add(a,_consts[152]))
as=do+k
*(*int32)(unsafe.Add(a,_consts[152]))=as
*_i32(a,uint32(c)+4)=as|1
*_i32(a,uint32(c+as))=as
goto d
bg:aQ= *_i32(a,uint32(g)+8)
if aQ!=I{*_i32(a,uint32(I)+8)=aQ
*_i32(a,uint32(aQ)+12)=I
goto g
}
dp=28257612
dq= *(*int32)(unsafe.Add(a,_consts[155]))
*(*int32)(unsafe.Add(a,_consts[155]))=dq&base.I32_rotl(int32(-2),int32(uint32(ai)>>3))
goto g
bh:cc= *_i32(a,uint32(g)+8)
*_i32(a,uint32(cc)+12)=I
*_i32(a,uint32(I)+8)=cc
q=I
goto o
bi:cf=cd
cg=g+20
goto bj
a7: *_i32(a,uint32(ck)+uint32(_consts[151]))=q
if q!=0{goto ba
}
ds=28257616
dt= *(*int32)(unsafe.Add(a,_consts[154]))
*(*int32)(unsafe.Add(a,_consts[154]))=dt&base.I32_rotl(int32(-2),cj)
goto g
a8: *_i32(a,uint32(ak)+16)=q
goto a9
bb: *_i32(a,uint32(q)+16)=aS
*_i32(a,uint32(aS)+24)=q
goto bc
aN:aU=v&248
cl=aU+28257652
cm= *(*int32)(unsafe.Add(a,_consts[155]))
cn=int32(1)<<(uint(int32(uint32(v)>>3))%32)
if cm&cn==0{goto bk
}
dv= *_i32(a,uint32(aU)+uint32(_consts[157]))
aV=dv
bl: *_i32(a,uint32(aV)+12)=c
*_i32(a,uint32(aU)+uint32(_consts[157]))=c
*_i32(a,uint32(c)+12)=cl
*_i32(a,uint32(c)+8)=aV
goto d
bk: *(*int32)(unsafe.Add(a,_consts[155]))=int32(int64(cn)|int64(cm))
aV=cl
goto bl
aO:co=base.I32_clz(int32(uint32(v)>>8))
cp=1
P=int32(uint32(v)>>(uint(38-co)%32))&cp|co<<(uint(cp)%32)^62
goto aP
aQ: *_i32(a,uint32(aW)+uint32(_consts[151]))=c
*(*int32)(unsafe.Add(a,_consts[154]))=int32(int64(cr)|int64(cq))
*_i32(a,uint32(c)+24)=aW+28257916
*_i32(a,uint32(c)+8)=c
*_i32(a,uint32(c)+12)=c
goto d
aR:cs=25-int32(uint32(P)>>1)
goto aS
aU:cv= *_i32(a,uint32(K)+8)
*_i32(a,uint32(cv)+12)=c
*_i32(a,uint32(K)+8)=c
*_i32(a,uint32(c)+24)=0
*_i32(a,uint32(c)+12)=K
*_i32(a,uint32(c)+8)=cv
goto i
Q:return 0
R:cx= -4
goto S
T:aZ=cy
goto U
V:base.MemoryCopy(m,aY,l0,aZ)
goto W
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
