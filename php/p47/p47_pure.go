//go:build !arm64 && !amd64

package p47
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p46"
"unsafe"
)
func Fn7737(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,dH,b,bL,bM,bN,F,G,H,I,J,K,o,L,N,n int32
var p,O,dI,dJ,dK,bO,dL,S,dM,bP,bQ,dN,bR,bS,dO,dP int32
var dQ,bT,y,dR,aH,ab,dS,aI,ac,aJ,dT,aK,bU,dU,bV,bW int32
var bX,bY,ad,bZ,b0,dV,aL,ae,dW,b1,dX,aM,b2,dY,b3,b4 int32
var dZ,d0,d1,d2,d3,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,b5 int32
var b6,c,b7,d,e,f,g,h,i,j,k,ee,ef,b8,b9,r int32
var eg,aN,eh,aO,ao,ei,ej,ca,ek,aP,el,cb,aQ,em,cc,aR int32
var en,aS,ap,eo,ep,eq,cd,er,aT,ce,es,cf,af,aU,et,cg int32
var aq,eu,ev,ch,aV,ew,ci,ar,ex,ey,cj,aW,ez,eA,aX,eB int32
var ck,as,eC,eD,cl,at,eE,eF,cm,aY,eG,cn,au,eH,eI,co int32
var aZ,eJ,cp,av,eK,eL,cq,eM,P,a0,eN,cr,a1,cs,aw,ax int32
var ct,eO,eP,cu,a2,cv,a3,ag,eQ,eR,a4,eS,eT,a5,eU,eV int32
var eW,eX,eY,eZ,e0,e1,e2,e3,e4,cw,ah,e5,e6,cx,e7,e8 int32
var e9,fa,a6,ay,fb,fc,ai,fd,a7,fe,a8,cy,ff,az,fg,fh int32
var cz,fi,cA,fj,cB,fk,t,u,aj,a9,fl,cC,fm,T,Q,fn int32
var ba,fo,fp,U,v,bb,bc,fq,cD,fr,cE,ak,bd,fs,cF,aA int32
var ft,fu,cG,fv,cH,be,fw,bf,fx,cI,aB,fy,fz,cJ,bg,fA int32
var fB,bh,fC,cK,cL,fD,bi,fE,bj,cM,fF,fG,cN,aC,fH,V int32
var cO,cP,cQ,bk,bl,cR,fI,cS,fJ,cT,bm,cU,bn,fK,bo,cV int32
var cW,bp,bq,cX,fL,cY,fM,cZ,br,c0,bs,fN,c1,c2,c3,bt int32
var bu,c4,fO,c5,fP,c6,bv,c7,bw,c8,c9,da,db,aD,W,fQ int32
var dc,fR,bx,by,dd,de,df,aE,dg,aF,dh,bz,fS,bA,di,al int32
var bB,X,bC,fT,fU,fV,dj,bD,fW,fX,dk,bE,fY,z,A,B int32
var Y,Z,dl,dm,fZ,f0,dn,f1,do,bF,f2,f3,f4,f5,f6,f7 int32
var dp,f8,f9,ga,dq,dr,bG,ds,dt,gb,bH,gc,gd,ge,gf,gg int32
var gh,gi,gj,gk,gl,gm,gn,gp,gq int32
var du,l,s,aG,dv,dw,dx,dy,dz,gr,gs,dA,dB,dC,C,q int64
var dD,gt,gu,bI,gv,gw,gx,gy,gz,gA,dE,bJ,bK,w,gB,am int64
var gC,gD,R,dF,aa,dG,D,E,an,gE,gF,gG int64
_,_,_,_,_,_,_=d0,d3,d5,d8,fZ,f5,gt
x=0
du=0
dH=m.G0
b=dH-304
m.G0=b
bL= -1
bM=x
bN=x
F=x
G=x
H=x
I=x
J=x
K=x
o=x
L=x
N=x
l=du
n=x
p=x
s=du
U:if bL!=1{goto V
}
c=bM
b7=bN
d=F
e=G
f=H
g=I
h=J
i=K
j=L
k=N
W:if b7==0{goto X
}
*(*uint8)(unsafe.Add(a,_consts[0]))=uint8(k)
*(*int32)(unsafe.Add(a,_consts[1]))=e
*(*int32)(unsafe.Add(a,_consts[2]))=j
da= *(*int32)(unsafe.Add(a,_consts[3]))
if da!=0{goto Y
}
Z:bz=1
v:fS= *(*int32)(unsafe.Add(a,_consts[4]))
if fS!=d{goto aa
}
ab: *(*int32)(unsafe.Add(a,_consts[1]))=e
*(*uint8)(unsafe.Add(a,_consts[5]))=uint8(i)
*(*int32)(unsafe.Add(a,_consts[6]))=g
*(*int32)(unsafe.Add(a,_consts[7]))=h
*(*int32)(unsafe.Add(a,_consts[8]))=f
if bz==0{goto e
}
*_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
Fn13860(m)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:m.G0=b+304
return
w: *(*int32)(unsafe.Add(a,_consts[1]))=e
*(*uint8)(unsafe.Add(a,_consts[5]))=uint8(i)
*(*int32)(unsafe.Add(a,_consts[6]))=g
*(*int32)(unsafe.Add(a,_consts[7]))=h
*(*int32)(unsafe.Add(a,_consts[8]))=f
goto e
ac:gq= *_i32(a,uint32(c))
*_i32(a,uint32(gq-8))=f8
goto w
a:ga=int32(m.ExcTag)
gE=int64(m.ExcVals[0])
m.ExcPending=0
if ga==0{goto ad
}
m.ExcPending=1
ae:return
V: *_i32(a,uint32(b)+228)=0
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+244)=n
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=G
*_i32(a,uint32(b)+272)=F
*_i32(a,uint32(b)+276)=L
*_u8(a,uint32(b)+283)=uint8(N)
*_i32(a,uint32(b)+284)=H
*_i32(a,uint32(b)+288)=I
*_i32(a,uint32(b)+292)=J
*_u8(a,uint32(b)+299)=uint8(K)
O=l0+16
*_i32(a,uint32(b)+300)=O
dI= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+36)=b+228
*_i32(a,uint32(b)+32)=b+224
dJ=Fn11538(m,dI,9140608,b+32)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if dJ== -1{goto e
}
bO= *_i32(a,uint32(b)+228)
if bO==0{goto h
}
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+244)=n
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=G
*_i32(a,uint32(b)+272)=F
*_i32(a,uint32(b)+276)=L
*_u8(a,uint32(b)+283)=uint8(N)
*_i32(a,uint32(b)+284)=H
*_i32(a,uint32(b)+288)=I
*_i32(a,uint32(b)+292)=J
*_u8(a,uint32(b)+299)=uint8(K)
*_i32(a,uint32(b)+300)=O
dL= *_i32(a,uint32(bO))
S=Fn13251(m,dL,8694890,8)
a=m.M
if S==0{goto h
}
dM=int32(*_u8(a,uint32(S)+8))
if dM!=7{goto af
}
aH= *_i32(a,uint32(S))
ab= *_i32(a,uint32(aH)+20)
if ab==0{goto h
}
dS= *_i32(a,uint32(aH)+8)
aI=dS&4
ac= *_i32(a,uint32(aH)+16)
aJ=0
if ab&1==aJ{goto ag
}
if aI!=0{goto ah
}
dT= *_i32(a,uint32(ac)+24)
aK=dT
bU=ac+32
ai:dU=int32(*_u8(a,uint32(ac)+8))
if aK!=0{goto aj
}
bV=dU
ak:if bV!=0{goto m
}
bW=bU
bX=aK
bY=ab-1
al:if ab==1{goto h
}
ad=bW
bZ=bX
b0=bY
am:if aI!=0{goto an
}
dV= *_i32(a,uint32(ad)+24)
aL=dV
ae=ad+32
ao:dW=int32(*_u8(a,uint32(ad)+8))
if aL!=0{goto ap
}
b1=dW
aq:if b1!=0{goto m
}
if aI!=0{goto ar
}
dX= *_i32(a,uint32(ae)+24)
aM=dX
b2=ae+32
as:dY=int32(*_u8(a,uint32(ae)+8))
if aM!=0{goto at
}
b3=dY
au:if b3!=0{goto m
}
b4=b0-2
if b4!=0{ad=b2
bZ=aM
b0=b4
goto am
}
h:d0=27997736
d1=int32(*(*uint8)(unsafe.Add(a,_consts[5])))
d2=1
*(*uint8)(unsafe.Add(a,_consts[5]))=uint8(d2)
d3=27997712
d4= *(*int32)(unsafe.Add(a,_consts[7]))
*(*int32)(unsafe.Add(a,_consts[7]))=8493748
d5=27997720
d6= *(*int32)(unsafe.Add(a,_consts[6]))
d7= *_i32(a,uint32(O))
*(*int32)(unsafe.Add(a,_consts[6]))=d7
d8=28089328
d9= *(*int32)(unsafe.Add(a,_consts[1]))
*(*int32)(unsafe.Add(a,_consts[1]))=b+48
ea= *(*int32)(unsafe.Add(a,_consts[4]))
eb= *(*int32)(unsafe.Add(a,_consts[2]))
ec=int32(*(*uint8)(unsafe.Add(a,_consts[0])))
ed= *(*int32)(unsafe.Add(a,_consts[8]))
b5=b+48
b6=b+44
if b6==0{goto av
}
*_i32(a,uint32(b5)+4)=1
*_i32(a,uint32(b5))=b6
c=O
b7=0
d=ea
e=d9
f=ed
g=d6
h=d4
i=d1
j=eb
k=ec
goto W
af: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=G
*_i32(a,uint32(b)+272)=F
*_i32(a,uint32(b)+276)=L
*_u8(a,uint32(b)+283)=uint8(N)
*_i32(a,uint32(b)+284)=H
*_i32(a,uint32(b)+288)=I
*_i32(a,uint32(b)+292)=J
*_u8(a,uint32(b)+299)=uint8(K)
*_i32(a,uint32(b)+300)=O
bP=int32(*_u8(a,uint32(S)+8))
if bP==10{goto aw
}
bR=S
bS=bP
ax:switch bS&255-2{case 0,1,16:goto ay
case 2:goto az
case 3:goto aA
case 4:goto aB
case 5:goto aC
case 6:goto aD
case 7:goto aE
case 8,9,13,15:goto aF
case 10:goto aG
case 11:goto aH
case 12:goto aI
case 14:goto aJ
case 17:goto aK
default:bT=8793884
}
aL:y=bT
b: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=G
*_i32(a,uint32(b)+272)=F
*_i32(a,uint32(b)+276)=L
*_u8(a,uint32(b)+283)=uint8(N)
*_i32(a,uint32(b)+284)=H
*_i32(a,uint32(b)+288)=I
*_i32(a,uint32(b)+292)=J
*_u8(a,uint32(b)+299)=uint8(K)
*_i32(a,uint32(b)+300)=O
*_i32(a,uint32(b)+16)=y
Fn11510(m,2,8751671,b+16)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
goto e
ay:bT=8787396
goto aL
aF:base.Wasm_trap_unreachable()
for{}
aK:y=8524527
goto b
aJ:y=9023364
goto b
aI:y=9017202
goto b
aC:y=8423666
goto b
aH:y=8952703
goto b
aG:y=8952984
goto b
aE:y=8987399
goto b
aB:y=8850815
goto b
aA:y=8524692
goto b
az:y=8482294
goto b
aD:dO= *_i32(a,uint32(bR))
dP= *_i32(a,uint32(dO)+16)
dQ= *_i32(a,uint32(dP)+4)
y=dQ+20
goto b
aw:bQ= *_i32(a,uint32(S))
dN=int32(*_u8(a,uint32(bQ)+16))
bR=bQ+8
bS=dN
goto ax
m: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=G
*_i32(a,uint32(b)+272)=F
*_i32(a,uint32(b)+276)=L
*_u8(a,uint32(b)+283)=uint8(N)
*_i32(a,uint32(b)+284)=H
*_i32(a,uint32(b)+288)=I
*_i32(a,uint32(b)+292)=J
*_u8(a,uint32(b)+299)=uint8(K)
*_i32(a,uint32(b)+300)=O
Fn11511(m,2,8423238,0)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
goto e
ag:bW=ac
bX=aJ
bY=ab
goto al
ah:aK=aJ
bU=ac+16
goto ai
aj:bV=0
goto ak
an:aL=bZ
ae=ad+16
goto ao
ap:b1=0
goto aq
ar:aM=aL
b2=ae+16
goto as
at:b3=0
goto au
av:base.Wasm_trap_unreachable()
for{}
f:dl= *_i32(a,uint32(c))
*_i32(a,uint32(dl)+456)=4
*_i64(a,uint32(dl)+448)=base.I64_extend_i32_s(Z)
dm= *_i32(a,uint32(b)+224)
if dm==0{goto aM
}
fZ=27997704
f0= *(*int32)(unsafe.Add(a,_consts[8]))
*(*int32)(unsafe.Add(a,_consts[8]))=Z
*_i64(a,uint32(b)+232)=D
*_i32(a,uint32(b)+244)=A
*_i32(a,uint32(b)+248)=B
*_i32(a,uint32(b)+252)=z
*_i64(a,uint32(b)+256)=E
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
dn=Fn7639(m,c,dm+20,an)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
do= *_i32(a,uint32(c))
bF=do+128
f2=int32(*_u8(a,uint32(do)+136))
if f2==8{goto aN
}
aO: *_i64(a,uint32(b)+232)=D
*_i32(a,uint32(b)+244)=A
*_i32(a,uint32(b)+248)=B
*_i32(a,uint32(b)+252)=z
*_i64(a,uint32(b)+256)=E
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
f4= *(*int32)(unsafe.Add(a,_consts[9]))
f5=Fn11547(m,bF,f4)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[8]))=f0
f7= *_i32(a,uint32(bF))
*_i32(a,uint32(f7-8))=dn
dp=dn
aP:if Y==0{goto w
}
*_i32(a,uint32(b)+244)=A
*_i64(a,uint32(b)+232)=D
*_i32(a,uint32(b)+248)=B
*_i32(a,uint32(b)+252)=z
*_i64(a,uint32(b)+256)=E
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
f8=Fn7714(m,dp,Y)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
goto ac
aQ:fX= *_i32(a,uint32(b)+224)
if fX!=0{goto aR
}
*_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
dk=1
bE=0
Fn10898(m,bE,dk,8972396,bE)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
z=o
D=l
A=n
B=p
E=s
Y=bE
Z=dk
an=aG
goto f
X:ee=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
ef=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if ef!=0{goto aS
}
b8=0
aT:aG=base.I64_extend8_s(base.I64_extend_i32_u(b8))
b9= *_i32(a,uint32(b)+228)
if b9==0{goto aQ
}
r= *_i32(a,uint32(b9))
eg= *_i32(a,uint32(b)+224)
if eg!=0{goto i
}
*_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
aN=Fn13251(m,r,8814545,3)
a=m.M
if aN==0{goto x
}
eh=int32(*_u8(a,uint32(aN)+8))
if eh!=6{goto x
}
aO= *_i32(a,uint32(c))
ao= *_i32(a,uint32(aN))
*_i32(a,uint32(aO)+32)=ao
ei=int32(*_u8(a,uint32(ao)+4))
if ei&64!=0{goto aU
}
ej= *_i32(a,uint32(ao))
*_i32(a,uint32(ao))=ej+1
*_i32(a,uint32(aO)+40)=262
y: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
aP=Fn13251(m,r,8941356,5)
a=m.M
if aP==0{goto n
}
el=int32(*_u8(a,uint32(aP)+8))
if el!=4{goto n
}
dv= *_i64(a,uint32(aP))
dw=1
if uint64(dw)<uint64(dv-dw){goto n
}
cb= *_i32(a,uint32(c))
*_i32(a,uint32(cb)+56)=4
*_i64(a,uint32(cb)+48)=dv
n: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
aQ=Fn13251(m,r,8901943,3)
a=m.M
if aQ==0{goto i
}
em=int32(*_u8(a,uint32(aQ)+8))
if em!=4{goto i
}
dx= *_i64(a,uint32(aQ))
dy=1
if uint64(dy)<uint64(dx-dy){goto i
}
cc= *_i32(a,uint32(c))
*_i32(a,uint32(cc)+72)=4
*_i64(a,uint32(cc)+64)=dx
i: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
aR=Fn13251(m,r,8734533,8)
a=m.M
if aR==0{goto z
}
en=int32(*_u8(a,uint32(aR)+8))
if en!=6{goto z
}
aS= *_i32(a,uint32(c))
ap= *_i32(a,uint32(aR))
*_i32(a,uint32(aS)+80)=ap
eo=int32(*_u8(a,uint32(ap)+4))
if eo&64!=0{goto aV
}
ep= *_i32(a,uint32(ap))
*_i32(a,uint32(ap))=ep+1
*_i32(a,uint32(aS)+88)=262
o: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
aT=Fn13251(m,r,8740492,12)
a=m.M
ce=1
if aT==0{af=ce
goto A
}
es=int32(*_u8(a,uint32(aT)+8))
if es!=4{af=ce
goto A
}
dz= *_i64(a,uint32(aT))
if 2<=uint64(dz-1){goto aW
}
cf=base.I32_wrap_i64(dz)
aX:af=cf
A: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
aU=Fn13251(m,r,8747453,5)
a=m.M
if aU==0{goto g
}
et=int32(*_u8(a,uint32(aU)+8))
if et!=6{goto g
}
cg= *_i32(a,uint32(c))
aq= *_i32(a,uint32(aU))
*_i32(a,uint32(cg)+176)=aq
eu=int32(*_u8(a,uint32(aq)+4))
if eu&64!=0{goto aY
}
ev= *_i32(a,uint32(aq))
*_i32(a,uint32(aq))=ev+1
ch=262
aZ: *_i32(a,uint32(cg)+184)=ch
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+244)=n
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
aV=Fn13251(m,r,8998892,8)
a=m.M
if aV==0{goto B
}
ew=int32(*_u8(a,uint32(aV)+8))
if ew!=6{goto B
}
ci= *_i32(a,uint32(c))
ar= *_i32(a,uint32(aV))
*_i32(a,uint32(ci)+192)=ar
ex=int32(*_u8(a,uint32(ar)+4))
if ex&64!=0{goto a0
}
ey= *_i32(a,uint32(ar))
*_i32(a,uint32(ar))=ey+1
cj=262
a1: *_i32(a,uint32(ci)+200)=cj
B: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
aW=Fn13251(m,r,8735252,14)
a=m.M
if aW==0{goto g
}
ez=int32(*_u8(a,uint32(aW)+8))
if ez!=4{goto g
}
gr= *_i64(a,uint32(aW))
if gr!=1{goto g
}
eA= *_i32(a,uint32(c))
*_i32(a,uint32(eA)+216)=3
g: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
aX=Fn13251(m,r,8455020,10)
a=m.M
if aX==0{q=s
goto d
}
eB=int32(*_u8(a,uint32(aX)+8))
if eB!=6{q=s
goto d
}
ck= *_i32(a,uint32(c))
as= *_i32(a,uint32(aX))
*_i32(a,uint32(ck)+240)=as
eC=int32(*_u8(a,uint32(as)+4))
if eC&64!=0{goto a2
}
eD= *_i32(a,uint32(as))
*_i32(a,uint32(as))=eD+1
cl=262
a3: *_i32(a,uint32(ck)+248)=cl
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+244)=n
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
at=Fn13251(m,r,8468133,10)
a=m.M
if at!=0{goto a4
}
C=s
a5: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=C
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
aY=Fn13251(m,r,8747427,11)
a=m.M
if aY==0{q=C
goto d
}
eG=int32(*_u8(a,uint32(aY)+8))
if eG!=6{q=C
goto d
}
cn= *_i32(a,uint32(c))
au= *_i32(a,uint32(aY))
*_i32(a,uint32(cn)+272)=au
eH=int32(*_u8(a,uint32(au)+4))
if eH&64!=0{goto a6
}
eI= *_i32(a,uint32(au))
*_i32(a,uint32(au))=eI+1
co=262
a7: *_i32(a,uint32(cn)+280)=co
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+244)=n
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=C
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
aZ=Fn13251(m,r,8998345,14)
a=m.M
if aZ==0{q=C
goto d
}
eJ=int32(*_u8(a,uint32(aZ)+8))
if eJ!=6{q=C
goto d
}
cp= *_i32(a,uint32(c))
av= *_i32(a,uint32(aZ))
*_i32(a,uint32(cp)+288)=av
eK=int32(*_u8(a,uint32(av)+4))
if eK&64!=0{goto a8
}
eL= *_i32(a,uint32(av))
*_i32(a,uint32(av))=eL+1
cq=262
a9: *_i32(a,uint32(cp)+296)=cq
q=C
d: *_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+244)=n
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
eM= *(*int32)(unsafe.Add(a,_consts[12]))
P= *_i32(a,uint32(eM)+124)
dD= *_i64(a,uint32(P)+8)
if dD==0{goto ba
}
bI=dD
bb:a0= *_i32(a,uint32(r)+16)
eN= *_i32(a,uint32(r)+12)
cr= *_i32(a,uint32(a0+(eN|base.I32_wrap_i64(bI))<<2))
if cr== -1{goto bc
}
a1=cr+a0
cs= *_i32(a,uint32(a1)+24)
if cs==P{a3=a1
goto C
}
aw=a1
ax=cs
bd:gv= *_i64(a,uint32(aw)+16)
if gv!=bI{goto p
}
if ax==0{goto p
}
ct= *_i32(a,uint32(ax)+16)
eO= *_i32(a,uint32(P)+16)
if ct!=eO{goto p
}
eP=Fn37983(m,ax+20,P+20,ct)
a=m.M
if eP==0{a3=aw
goto C
}
p:cu= *_i32(a,uint32(aw)+12)
if cu== -1{goto be
}
a2=cu+a0
cv= *_i32(a,uint32(a2)+24)
if cv!=P{aw=a2
ax=cv
goto bd
}
a3=a2
C:ag=a3
D:if ag==0{goto q
}
eQ=int32(*_u8(a,uint32(ag)+8))
switch eQ-3{case 0:goto E
case 1:goto bf
default:}
q: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
a4=Fn13251(m,r,8561792,10)
a=m.M
if a4==0{goto r
}
eS=int32(*_u8(a,uint32(a4)+8))
switch eS-2{case 0:goto F
default:case 2:goto bg
}
r: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
a5=Fn13251(m,r,8739496,11)
a=m.M
if a5==0{goto c
}
eU=int32(*_u8(a,uint32(a5)+8))
if eU!=4{goto c
}
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+244)=n
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
eV= *(*int32)(unsafe.Add(a,_consts[13]))
eW=Fn13251(m,eV,8894489,9)
a=m.M
if eW==0{goto c
}
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+244)=n
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
eX= *(*int32)(unsafe.Add(a,_consts[13]))
eY=Fn13251(m,eX,8894512,9)
a=m.M
if eY==0{goto c
}
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+244)=n
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
eZ= *(*int32)(unsafe.Add(a,_consts[13]))
e0=Fn13251(m,eZ,8543938,12)
a=m.M
if e0==0{goto c
}
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+244)=n
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
e1= *(*int32)(unsafe.Add(a,_consts[13]))
e2=Fn13251(m,e1,8543916,10)
a=m.M
if e2==0{goto c
}
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+244)=n
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
e3= *(*int32)(unsafe.Add(a,_consts[13]))
e4=Fn13251(m,e3,8972965,8)
a=m.M
if e4==0{goto c
}
gy= *_i64(a,uint32(a5))
cw= *_i32(a,uint32(c))
*_i32(a,uint32(cw)+120)=4
*_i64(a,uint32(cw)+112)=gy
c: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
ah=Fn13251(m,r,8857443,8)
a=m.M
if ah==0{goto j
}
e5=int32(*_u8(a,uint32(ah)+8))
if e5!=6{goto j
}
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+244)=n
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
e6= *_i32(a,uint32(ah))
cx=Fn15124(m,e6+20)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
if cx==0{goto bh
}
*_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
Fn15129(m,cx)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
a6= *_i32(a,uint32(c))
ay= *_i32(a,uint32(ah))
*_i32(a,uint32(a6)+320)=ay
fb=int32(*_u8(a,uint32(ay)+4))
if fb&64!=0{goto bi
}
fc= *_i32(a,uint32(ay))
*_i32(a,uint32(ay))=fc+1
*_i32(a,uint32(a6)+328)=262
j: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
ai=Fn13251(m,r,8694890,8)
a=m.M
if ai==0{goto s
}
fd=int32(*_u8(a,uint32(ai)+8))
if fd!=7{goto s
}
a7= *_i32(a,uint32(ai))
fe= *_i32(a,uint32(ai)+4)
a8= *_i32(a,uint32(c))
cy= *_i32(a,uint32(ai)+8)
*_i32(a,uint32(a8)+344)=cy
*_i32(a,uint32(a8)+340)=fe
*_i32(a,uint32(a8)+336)=a7
if cy&65280==0{goto s
}
ff= *_i32(a,uint32(a7))
*_i32(a,uint32(a7))=ff+1
s: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
az=Fn13251(m,r,8448108,14)
a=m.M
if az==0{goto G
}
fg=int32(*_u8(a,uint32(az)+8))
if fg!=9{goto G
}
*_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
fh= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
cz=Fn13505(m,az,8450230,fh)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
cA= *_i32(a,uint32(az))
fj= *_i32(a,uint32(cA))
*_i32(a,uint32(cA))=fj+1
t=cz
u=p
aj=cz
bj: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
a9=Fn13251(m,r,8470511,10)
a=m.M
if a9==0{U=aj
v=n
goto k
}
fl=int32(*_u8(a,uint32(a9)+8))
if fl!=6{U=aj
v=n
goto k
}
if aj==0{goto bk
}
T=aj
Q=n
bl: *_i32(a,uint32(b)+244)=Q
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
Fn11245(m,T,8785150,8470511,a9)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
*_i32(a,uint32(b)+244)=Q
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
ba=Fn13251(m,r,8906135,10)
a=m.M
if ba==0{U=T
v=Q
goto k
}
fo=int32(*_u8(a,uint32(ba)+8))
if fo!=6{U=T
v=Q
goto k
}
*_i32(a,uint32(b)+244)=Q
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
Fn11245(m,T,8785150,8906135,ba)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
U=T
v=Q
k: *_i32(a,uint32(b)+244)=v
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
bb=Fn13251(m,r,8694988,7)
a=m.M
bc=0
if bb==bc{ak=bc
goto H
}
fq=int32(*_u8(a,uint32(bb)+8))
if fq!=7{ak=bc
goto H
}
cD= *_i32(a,uint32(bb))
fr= *_i32(a,uint32(cD)+24)
if fr!=0{goto bm
}
cE=0
bn:ak=cE
H: *_i32(a,uint32(b)+244)=v
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
bd=Fn13251(m,r,8587772,8)
a=m.M
if bd==0{goto I
}
fs=int32(*_u8(a,uint32(bd)+8))
if fs!=4{goto I
}
gz= *_i64(a,uint32(bd))
cF= *_i32(a,uint32(c))
*_i32(a,uint32(cF)+360)=4
*_i64(a,uint32(cF)+352)=gz
I: *_i32(a,uint32(b)+244)=v
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
aA=Fn13251(m,r,8453088,18)
a=m.M
if aA==0{w=l
goto J
}
ft=int32(*_u8(a,uint32(aA)+8))
if ft==4{goto bo
}
*_i32(a,uint32(b)+244)=v
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
dE=Fn13641(m,aA,0)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
bJ=dE
bK=dE
bp:if bK<=0{w=bJ
goto J
}
cG= *_i32(a,uint32(c))
*_i32(a,uint32(cG)+376)=4
*_i64(a,uint32(cG)+368)=bK
w=bJ
J:if U!=0{goto bq
}
br: *_i32(a,uint32(b)+244)=v
*_i64(a,uint32(b)+232)=w
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
be=Fn13251(m,r,8800090,10)
a=m.M
if be==0{am=aG
goto K
}
fw=int32(*_u8(a,uint32(be)+8))
if fw!=4{am=aG
goto K
}
gB= *_i64(a,uint32(be))
am=gB
K: *_i32(a,uint32(b)+244)=v
*_i64(a,uint32(b)+232)=w
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
bf=Fn13251(m,r,8493856,10)
a=m.M
if bf==0{goto L
}
fx=int32(*_u8(a,uint32(bf)+8))
if fx!=6{goto L
}
cI= *_i32(a,uint32(c))
aB= *_i32(a,uint32(bf))
*_i32(a,uint32(cI)+400)=aB
fy=int32(*_u8(a,uint32(aB)+4))
if fy&64!=0{goto bs
}
fz= *_i32(a,uint32(aB))
*_i32(a,uint32(aB))=fz+1
cJ=262
bt: *_i32(a,uint32(cI)+408)=cJ
L: *_i32(a,uint32(b)+244)=v
*_i64(a,uint32(b)+232)=w
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
bg=Fn13251(m,r,8877895,10)
a=m.M
if bg==0{goto t
}
fA=int32(*_u8(a,uint32(bg)+8))
switch fA-2{case 0:goto M
default:case 2:goto bu
}
t: *_i32(a,uint32(b)+244)=v
*_i64(a,uint32(b)+232)=w
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
bh=Fn13251(m,r,9000790,10)
a=m.M
if bh==0{goto N
}
fC=int32(*_u8(a,uint32(bh)+8))
if fC!=4{goto N
}
gD= *_i64(a,uint32(bh))
cK= *_i32(a,uint32(c))
*_i32(a,uint32(cK)+440)=4
*_i64(a,uint32(cK)+432)=gD
*_u8(a,uint32(b)+283)=uint8(k)
*_u8(a,uint32(b)+299)=uint8(i)
*_i64(a,uint32(b)+232)=w
*_i32(a,uint32(b)+244)=v
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_i32(a,uint32(b)+300)=c
cL=0
Fn10898(m,cL,8192,9079845,cL)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
N: *_i32(a,uint32(b)+244)=v
*_i64(a,uint32(b)+232)=w
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
bi=Fn13251(m,r,8557053,12)
a=m.M
if bi==0{z=t
D=w
A=v
B=u
E=q
Y=ak
Z=af
an=am
goto f
}
fE=int32(*_u8(a,uint32(bi)+8))
if fE!=7{z=t
D=w
A=v
B=u
E=q
Y=ak
Z=af
an=am
goto f
}
bj= *_i32(a,uint32(bi))
cM= *_i32(a,uint32(bj)+20)
if cM==0{goto bv
}
fF= *_i32(a,uint32(bj)+8)
fG= *_i32(a,uint32(bj)+16)
cN=cM
aC=fG
R=0
bw:fH=int32(*_u8(a,uint32(aC)+8))
if fH!=6{aa=R
goto l
}
V= *_i32(a,uint32(aC))
cO= *_i32(a,uint32(V)+16)
if cO==13{goto bx
}
bo=cO
by:if bo==19{goto bz
}
c1=bo
bA:if c1!=6{aa=R
goto l
}
*_i32(a,uint32(b)+244)=v
*_i64(a,uint32(b)+232)=w
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
c2=V+20
c3=8957663
if c2==c3{goto bB
}
bt=c2
bu=c3
c4=6
bC:fO=int32(*_u8(a,uint32(bt)))
c5=int32(*_u8(a,uint32(fO)+uint32(_consts[15])))
fP=int32(*_u8(a,uint32(bu)))
c6=int32(*_u8(a,uint32(fP)+uint32(_consts[15])))
if c5==c6{goto bD
}
bw=c5-c6
O:if bw!=0{goto bE
}
dF=R|4
bF:aa=dF
l:c8=cN-1
if c8!=0{cN=c8
aC=aC+(32-fF<<2&16)
R=aa
goto bw
}
dG=aa
bG:c9= *_i32(a,uint32(c))
*_i32(a,uint32(c9)+600)=4
*_i64(a,uint32(c9)+592)=dG
z=t
D=w
A=v
B=u
E=q
Y=ak
Z=af
an=am
goto f
aS:b8=ee
goto aT
x: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
ca=0
Fn10898(m,ca,1,8972355,ca)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
goto y
aU: *_i32(a,uint32(aO)+40)=6
goto y
z:eq= *_i32(a,uint32(b)+224)
if eq!=0{goto o
}
*_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
cd=0
Fn10898(m,cd,1,8972309,cd)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
goto o
aV: *_i32(a,uint32(aS)+88)=6
goto o
aW:cf=1
goto aX
aY:ch=6
goto aZ
a0:cj=6
goto a1
a2:cl=6
goto a3
a4:eE=int32(*_u8(a,uint32(at)+8))
if eE==4{goto bH
}
*_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
dA=Fn13641(m,at,0)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
dB=dA
dC=dA
bI:cm= *_i32(a,uint32(c))
*_i32(a,uint32(cm)+264)=4
*_i64(a,uint32(cm)+256)=dC
C=dB
goto a5
bH:gs= *_i64(a,uint32(at))
dB=s
dC=gs
goto bI
a6:co=6
goto a7
a8:cq=6
goto a9
ba:gt=Fn13772(m,P)
a=m.M
gu= *_i64(a,uint32(P)+8)
bI=gu
goto bb
bc:ag=0
goto D
be:ag=0
goto D
E:eR= *_i32(a,uint32(c))
*_i32(a,uint32(eR)+104)=3
goto q
bf:gw= *_i64(a,uint32(ag))
if gw!=1{goto q
}
goto E
F:eT= *_i32(a,uint32(c))
*_i32(a,uint32(eT)+312)=2
goto r
bg:gx= *_i64(a,uint32(a4))
if gx!=0{goto r
}
goto F
bh: *_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+244)=n
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
e8= *_i32(a,uint32(ah))
*_i32(a,uint32(b))=e8+20
Fn10898(m,0,1,9571667,b)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
goto j
bi: *_i32(a,uint32(a6)+328)=6
goto j
G: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
cB=Fn11243(m)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
t=o
u=cB
aj=cB
goto bj
bk: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
cC=Fn11243(m)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
T=cC
Q=cC
goto bl
bm:cE=cD
goto bn
bo:gA= *_i64(a,uint32(aA))
bJ=l
bK=gA
goto bp
bq:fv= *_i32(a,uint32(U)+24)
cH= *_i32(a,uint32(c))
*_i32(a,uint32(cH)+392)=265
*_i32(a,uint32(cH)+384)=fv
goto br
bs:cJ=6
goto bt
M:fB= *_i32(a,uint32(c))
*_i32(a,uint32(fB)+424)=2
goto t
bu:gC= *_i64(a,uint32(bg))
if gC!=0{goto t
}
goto M
bv:dG=0
goto bG
bx: *_i32(a,uint32(b)+244)=v
*_i64(a,uint32(b)+232)=w
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
cP=V+20
cQ=8725754
if cP==cQ{goto bJ
}
bk=cP
bl=cQ
cR=13
bK:fI=int32(*_u8(a,uint32(bk)))
cS=int32(*_u8(a,uint32(fI)+uint32(_consts[15])))
fJ=int32(*_u8(a,uint32(bl)))
cT=int32(*_u8(a,uint32(fJ)+uint32(_consts[15])))
if cS==cT{goto bL
}
bn=cS-cT
P:if bn==0{goto bM
}
fK= *_i32(a,uint32(V)+16)
bo=fK
goto by
bJ:bn=0
goto P
bN:bn=0
goto P
bL:bm=1
cU=cR-bm
if cU!=0{bk=bk+bm
bl=bl+bm
cR=cU
goto bK
}
goto bN
bM:aa=R|1
goto l
bO:aa=R|2
goto l
bz: *_i32(a,uint32(b)+244)=v
*_i64(a,uint32(b)+232)=w
*_i32(a,uint32(b)+248)=u
*_i32(a,uint32(b)+252)=t
*_i64(a,uint32(b)+256)=q
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
cV=V+20
cW=8725728
if cV==cW{goto bP
}
bp=cV
bq=cW
cX=19
bQ:fL=int32(*_u8(a,uint32(bp)))
cY=int32(*_u8(a,uint32(fL)+uint32(_consts[15])))
fM=int32(*_u8(a,uint32(bq)))
cZ=int32(*_u8(a,uint32(fM)+uint32(_consts[15])))
if cY==cZ{goto bR
}
bs=cY-cZ
Q:if bs==0{goto bO
}
fN= *_i32(a,uint32(V)+16)
c1=fN
goto bA
bP:bs=0
goto Q
bS:bs=0
goto Q
bR:br=1
c0=cX-br
if c0!=0{bp=bp+br
bq=bq+br
cX=c0
goto bQ
}
goto bS
bB:bw=0
goto O
bT:bw=0
goto O
bD:bv=1
c7=c4-bv
if c7!=0{bt=bt+bv
bu=bu+bv
c4=c7
goto bC
}
goto bT
bE:dF=R
goto bF
Y:db=0
aD= *_i32(a,uint32(da)+16)
W= *(*int32)(unsafe.Add(a,_consts[16]))
if aD==W{bz=db
goto v
}
*_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
fQ=int32(*_u8(a,uint32(W)+16))
if fQ&1!=0{goto bU
}
df=aD
bV:aE= *_i32(a,uint32(df)+8)
dg=base.B2i32(aE==W)
if aE==W{aF=dg
goto u
}
if aE!=0{df=aE
goto bV
}
aF=dg
u:dh=aF
bW:if dh!=0{bz=db
goto v
}
goto Z
bU:dc= *_i32(a,uint32(aD)+312)
if dc==0{goto bX
}
fR= *_i32(a,uint32(aD)+328)
bx=fR
by=dc-1
bY:dd= *_i32(a,uint32(bx))
de=base.B2i32(dd==W)
if dd==W{aF=de
goto u
}
if by!=0{bx=bx+4
by=by-1
goto bY
}
aF=de
goto u
bX:dh=0
goto bW
aa:bA= *(*int32)(unsafe.Add(a,_consts[17]))
di= *_i32(a,uint32(bA)+8)
if di==0{goto bZ
}
bB=bA
bC=di
al=bB
X=bC
b0:if uint32(d)<uint32(al){goto R
}
fT= *_i32(a,uint32(al)+4)
if uint32(fT)<uint32(d){goto R
}
bD=al
S: *_i32(a,uint32(bD))=d
goto ab
bZ:bD=bA
goto S
b1:bD=X
goto S
R: *_i32(a,uint32(b)+244)=n
*_i64(a,uint32(b)+232)=l
*_i32(a,uint32(b)+248)=p
*_i32(a,uint32(b)+252)=o
*_i64(a,uint32(b)+256)=s
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
Fn11415(m,al)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[17]))=X
fV= *_i32(a,uint32(X)+4)
*(*int32)(unsafe.Add(a,_consts[18]))=fV
dj= *_i32(a,uint32(X)+8)
if dj!=0{bB=X
bC=dj
al=bB
X=bC
goto b0
}
goto b1
aR:z=o
D=l
A=n
B=p
E=s
Y=0
Z=1
an=aG
goto f
aM:dp=0
goto aP
aN: *_i32(a,uint32(b)+244)=A
*_i64(a,uint32(b)+232)=D
*_i32(a,uint32(b)+248)=B
*_i32(a,uint32(b)+252)=z
*_i64(a,uint32(b)+256)=E
*_i32(a,uint32(b)+268)=e
*_i32(a,uint32(b)+272)=d
*_i32(a,uint32(b)+276)=j
*_u8(a,uint32(b)+283)=uint8(k)
*_i32(a,uint32(b)+284)=f
*_i32(a,uint32(b)+288)=g
*_i32(a,uint32(b)+292)=h
*_u8(a,uint32(b)+299)=uint8(i)
*_i32(a,uint32(b)+300)=c
Fn13803(m,bF)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
goto aO
ad:dq=int32(gE)
m.G0=b
dr= *_i32(a,uint32(dq+4))
bG= *_i32(a,uint32(dq))
ds=b+44
dt= *_i32(a,uint32(bG)+4)
if dt==0{goto T
}
if ds==0{goto T
}
gb= *_i32(a,uint32(bG))
if gb==ds{goto b2
}
bH=0
b3:if bH!=0{goto b4
}
Fn14365(m,bG,dr)
a=m.M
gp=m.ExcPending
if gp!=0{goto ae
}
base.Wasm_trap_unreachable()
for{}
T:base.Wasm_trap_unreachable()
for{}
b2:bH=dt
goto b3
b4:gc= *_i32(a,uint32(b)+300)
gd=int32(*_u8(a,uint32(b)+299))
ge= *_i32(a,uint32(b)+292)
gf= *_i32(a,uint32(b)+288)
gg= *_i32(a,uint32(b)+284)
gh=int32(*_u8(a,uint32(b)+283))
gi= *_i32(a,uint32(b)+276)
gj= *_i32(a,uint32(b)+272)
gk= *_i32(a,uint32(b)+268)
gF= *_i64(a,uint32(b)+256)
gl= *_i32(a,uint32(b)+252)
gm= *_i32(a,uint32(b)+248)
gn= *_i32(a,uint32(b)+244)
gG= *_i64(a,uint32(b)+232)
bL=bH
bM=gc
bN=dr
F=gj
G=gk
H=gg
I=gf
J=ge
K=gd
o=gl
L=gi
N=gh
l=gG
n=gn
p=gm
s=gF
goto U
}
func Fn12482(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aO,i,d,aP,b,A,aQ,h,B,aR,aS,j,aT,aU,C,aV int32
var V,aW,aX,aY,aZ,a0,a1,W,X,a2,Y,a3,a4,a5,a6,D int32
var a7,a8,E,a9,ba,F,Z,k,aa,G,bb,c,H,ab,ac,ad int32
var I,ae,af,l,bc,bd,be,bf,bg,bh,p,bi,bj,ag,bk,ah int32
var ai,bl,aj,bm,e,bn,q,bo,ak,bp,J,K,al,am,an,r int32
var ao,s,ap,aq,t,bq,br,ar,bs,as,at,bt,au,bu,f,bv int32
var u,bw,av,bx,L,N,aw,ax,ay,v,az,w,aA,O,n,by int32
var bz,bA,aB,o,P,bB,bC,Q,bD,bE,aC,aD,g,bF,x,bG int32
var aE,bH,R,S,aF,aG,aH,y,aI,z,aJ,bI,T,bJ,aK,aL int32
var bK,U,bL,bM,bN,bO,bP,bQ,bR,bS,aM,bT,aN int32
var bU,bV int64
aO=m.G0
i=aO-16
m.G0=i
d=l1
r:aP= *_i32(a,uint32(d)+12)
b=l0+aP
A= *_i32(a,uint32(d)+4)
aQ= *_i32(a,uint32(l0)+28)
if uint32(A)<=uint32(aQ){goto d
}
h= *_i32(a,uint32(d)+8)
B= *_i32(a,uint32(h)+8)
if B&255==11{goto s
}
D= *_i32(a,uint32(h))
a7= *_i32(a,uint32(h)+4)
*_i32(a,uint32(b)+8)=B
*_i32(a,uint32(b)+4)=a7
*_i32(a,uint32(b))=D
if B&65280==0{goto a
}
a8= *_i32(a,uint32(D))
*_i32(a,uint32(D))=a8+1
a:aM=d+28
bT=int32(*_u8(a,uint32(d)+52))
if bT==64{d=aM
goto r
}
aN=aM
t:m.G0=i+16
return aN
k:bS= *_i32(a,uint32(l0))
aN=bS
goto t
d:E= *_i32(a,uint32(l0)+12)
a9=int32(*_u8(a,uint32(E)+5))
if a9&1==0{goto a
}
*_i32(a,uint32(l0))=d
ba= *_i32(a,uint32(E)+28)
F=ba+A*20
Z=F-12
k= *_i32(a,uint32(Z))
if k&33554431==0{goto a
}
aa=int32(*_u8(a,uint32(b)+8))
if aa==10{goto u
}
c=b
H=0
ab=aa
v:ac=ab&255
if int32(uint32(k)>>(uint(ac)%32))&1!=0{goto a
}
if k&29360128==0{goto c
}
if ac!=8{goto c
}
ad=F-16
if k&4194304!=0{goto w
}
t= *_i32(a,uint32(ad))
bq=int32(*_u8(a,uint32(t)+4))
if bq&32!=0{goto x
}
au=Fn12035(m,t,388)
a=m.M
bu=m.ExcPending
if bu!=0{goto b
}
if au==0{goto c
}
f=au
l:bv= *_i32(a,uint32(c))
u= *_i32(a,uint32(bv)+16)
if u==f{goto a
}
bw=int32(*_u8(a,uint32(f)+16))
if bw&1!=0{goto y
}
ay=u
z:v= *_i32(a,uint32(ay)+8)
az=base.B2i32(v==f)
if v==f{w=az
goto e
}
if v!=0{ay=v
goto z
}
w=az
e:aA=w
A:if aA!=0{goto a
}
c:O= *_i32(a,uint32(Z))
if O&4096!=0{goto B
}
C:if O&32768==0{goto f
}
bA=int32(*_u8(a,uint32(c)+8))
if bA!=8{goto f
}
aB= *(*int32)(unsafe.Add(a,_consts[2]))
if aB==0{goto g
}
o=aB
D:P= *_i32(a,uint32(o)+16)
bB=int32(*_u8(a,uint32(o)+24))
if bB==8{goto E
}
if P!=0{aD=P
goto F
}
Q= *_i32(a,uint32(o)+12)
if Q!=0{goto G
}
H:aC= *_i32(a,uint32(o)+32)
if aC!=0{o=aC
goto D
}
g:aD=0
F:g=aD
I:if g==0{goto f
}
bF= *_i32(a,uint32(c))
x= *_i32(a,uint32(bF)+16)
if x==g{goto a
}
bG=int32(*_u8(a,uint32(g)+16))
if bG&1!=0{goto J
}
aH=x
K:y= *_i32(a,uint32(aH)+8)
aI=base.B2i32(y==g)
if y==g{z=aI
goto h
}
if y!=0{aH=y
goto K
}
z=aI
h:aJ=z
L:if aJ!=0{goto a
}
f:if H!=0{goto M
}
m:T=0
bJ= *(*int32)(unsafe.Add(a,_consts[2]))
aK= *_i32(a,uint32(bJ)+32)
if aK==T{U=T
goto n
}
aL= *_i32(a,uint32(aK)+12)
if aL==0{U=T
goto n
}
bK= *_i32(a,uint32(aL)+4)
U=int32(uint32(bK)>>31)
n:bL=Fn12049(m,O,c,U,0)
a=m.M
bM=m.ExcPending
if bM!=0{goto b
}
if bL!=0{goto a
}
o:Fn12047(m,E,F-20,A,b)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
goto k
s:aR= *_i32(a,uint32(l0)+40)
aS= *_i32(a,uint32(h)+12)
j=aR+aS
aT=int32(*_u8(a,uint32(j)+8))
if aT!=0{goto N
}
*_i32(a,uint32(l0))=d
C= *_i32(a,uint32(h))
aV= *_i32(a,uint32(h)+4)
V= *_i32(a,uint32(h)+8)
*_i32(a,uint32(b)+8)=V
*_i32(a,uint32(b)+4)=aV
*_i32(a,uint32(b))=C
if V&65280!=0{goto O
}
P:aX=0
*_u8(a,uint32(i)+15)=uint8(aX)
aY= *_i32(a,uint32(l0)+12)
aZ= *_i32(a,uint32(aY)+12)
a0=Fn12018(m,b,aZ,i+15)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
W=int32(*_u8(a,uint32(b)+9))
if a0!=0{goto Q
}
if W&255!=0{goto d
}
a5=int32(*_u8(a,uint32(i)+15))
if a5&1!=0{goto d
}
bV= *_i64(a,uint32(b))
a6= *_i32(a,uint32(b)+8)
*_i32(a,uint32(j)+8)=a6
*_i64(a,uint32(j))=bV
goto d
N:bU= *_i64(a,uint32(j))
aU= *_i32(a,uint32(j)+8)
*_i32(a,uint32(b)+8)=aU
*_i64(a,uint32(b))=bU
goto d
O:aW= *_i32(a,uint32(C))
*_i32(a,uint32(C))=aW+1
goto P
b:return 0
Q:if W&255==0{goto p
}
X= *_i32(a,uint32(b))
a2= *_i32(a,uint32(X))
Y=a2-1
*_i32(a,uint32(X))=Y
if Y!=0{goto p
}
a3= *_i32(a,uint32(b))
Fn13802(m,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
p: *_i32(a,uint32(b)+8)=0
goto k
u:G= *_i32(a,uint32(b))
bb=int32(*_u8(a,uint32(G)+16))
c=G+8
H=G
ab=bb
goto v
R:bN= *_i32(a,uint32(c))
bO= *_i32(a,uint32(bN)+16)
bP=Fn12061(m,I,bO)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto b
}
if bP!=0{goto a
}
goto o
w:I= *_i32(a,uint32(ad))
if k&524288!=0{goto R
}
ae= *_i32(a,uint32(I))
if ae==0{goto c
}
af=I+4
l=af
S:bc=int32(*_u8(a,uint32(l+6)))
if bc&8!=0{goto T
}
p= *_i32(a,uint32(l))
bi=int32(*_u8(a,uint32(p)+4))
if bi&32!=0{goto U
}
aj=Fn12035(m,p,388)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
if aj==0{goto i
}
e=aj
q:bn= *_i32(a,uint32(c))
q= *_i32(a,uint32(bn)+16)
if q==e{goto a
}
bo=int32(*_u8(a,uint32(e)+16))
if bo&1!=0{goto V
}
an=q
W:r= *_i32(a,uint32(an)+8)
ao=base.B2i32(r==e)
if r==e{s=ao
goto j
}
if r!=0{an=r
goto W
}
s=ao
j:ap=s
X:if ap!=0{goto a
}
i:aq=l+8
if uint32(aq)<uint32(af+ae<<3){l=aq
goto S
}
goto c
T:bd= *_i32(a,uint32(l))
be= *_i32(a,uint32(c))
bf= *_i32(a,uint32(be)+16)
bg=Fn12061(m,bd,bf)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
if bg!=0{goto a
}
goto i
U:bj= *(*int32)(unsafe.Add(a,_consts[19]))
ag= *_i32(a,uint32(p))
if uint32(int32(uint32(ag-1)>>2))<uint32(bj){goto Y
}
Z:ai=Fn12027(m,p,0,128)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
if ai!=0{e=ai
goto q
}
goto i
Y:bk= *(*int32)(unsafe.Add(a,_consts[20]))
ah= *_i32(a,uint32(bk+ag))
if ah!=0{e=ah
goto q
}
goto Z
V:ak= *_i32(a,uint32(q)+312)
if ak==0{goto aa
}
bp= *_i32(a,uint32(q)+328)
J=bp
K=ak-1
ab:al= *_i32(a,uint32(J))
am=base.B2i32(al==e)
if al==e{s=am
goto j
}
if K!=0{J=J+4
K=K-1
goto ab
}
s=am
goto j
aa:ap=0
goto X
x:br= *(*int32)(unsafe.Add(a,_consts[19]))
ar= *_i32(a,uint32(t))
if uint32(int32(uint32(ar-1)>>2))<uint32(br){goto ac
}
ad:at=Fn12027(m,t,0,128)
a=m.M
bt=m.ExcPending
if bt!=0{goto b
}
if at!=0{f=at
goto l
}
goto c
ac:bs= *(*int32)(unsafe.Add(a,_consts[20]))
as= *_i32(a,uint32(bs+ar))
if as!=0{f=as
goto l
}
goto ad
y:av= *_i32(a,uint32(u)+312)
if av==0{goto ae
}
bx= *_i32(a,uint32(u)+328)
L=bx
N=av-1
af:aw= *_i32(a,uint32(L))
ax=base.B2i32(aw==f)
if aw==f{w=ax
goto e
}
if N!=0{L=L+4
N=N-1
goto af
}
w=ax
goto e
ae:aA=0
goto A
B:n=0
by=Fn11607(m,c,n,n,n,n,n)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
if by!=0{goto a
}
goto C
E:bC= *_i32(a,uint32(P)+16)
g=bC
goto I
G:bD=int32(*_u8(a,uint32(Q)))
if bD!=1{goto g
}
bE= *_i32(a,uint32(Q)+12)
if bE!=0{goto g
}
goto H
J:aE= *_i32(a,uint32(x)+312)
if aE==0{goto ag
}
bH= *_i32(a,uint32(x)+328)
R=bH
S=aE-1
ah:aF= *_i32(a,uint32(R))
aG=base.B2i32(aF==g)
if aF==g{z=aG
goto h
}
if S!=0{R=R+4
S=S-1
goto ah
}
z=aG
goto h
ag:aJ=0
goto L
M:bI= *_i32(a,uint32(H)+24)
if bI!=0{goto o
}
goto m
goto m
}
func Fn14391(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var gU,e,gV,gW,gX,gY,ca,gZ,cb,cc,g0,g1,cd,g2,g3,A int32
var g4,g5,ce,cf,aP,cg,g6,g7,ch,g8,aQ,B,g9,W,ha,ci int32
var X,hb,hc,C,hd,o,he,hf,hg,hh,cj,hi,Y,aR,aS,ck int32
var hj,aT,cl,aU,cm,aV,hk,hl,D,hm,hn,cn,ho,hp,aW,hq int32
var aX,aY,hr,co,cp,hs,cq,cr,ht,hu,hv,cs,hw,hx,hy,aZ int32
var ct,hz,hA,c,q,a0,Z,hB,hC,hD,hE,hF,hG,hH,aa,cu int32
var a1,cv,cw,hI,hJ,hK,hL,ab,E,cx,cy,hM,cz,cA,hN,cB int32
var hO,cC,a2,hP,cD,hQ,cE,hR,ac,ad,cF,cG,cH,hS,a3,a4 int32
var hT,hU,hV,cI,hW,cJ,cK,hX,hY,hZ,h0,h1,h2,h3,h4,ae int32
var F,cL,h5,cM,cN,h6,cO,h7,cP,a5,h8,cQ,h9,cR,ia,af int32
var ag,cS,cT,a6,ib,ic,id,a7,a8,ie,ig,G,ih,ii,ij,ik int32
var il,cU,im,cV,cW,in,H,cX,io,cY,cZ,ip,c0,iq,c1,a9 int32
var ir,c2,is,c3,it,ah,ai,c4,c5,iu,c6,c7,r,u,v,c8 int32
var iv,iw,ix,iy,aj,iz,iA,iB,iC,ba,iD,iE,I,c9,iF,iG int32
var iH,iI,ak,iJ,iK,iL,iM,bb,iN,iO,J,da,al,db,K,iP int32
var iQ,iR,iS,iT,iU,iV,iW,iX,iY,dc,iZ,dd,de,bc,i0,df int32
var f,bd,p,w,i1,i2,i3,i4,i5,dg,be,bf,bg,i6,i7,i8 int32
var bh,dh,i9,ja,jb,jc,jd,je,di,jf,dj,dk,jg,jh,ji,jj int32
var jk,L,jl,jm,jn,jo,jp,dl,jq,dm,dn,jr,do,dp,dq,dr int32
var js,ds,dt,du,dv,dw,dx,jt,dy,dz,dA,dB,dC,ju,dD,dE int32
var dF,dG,jv,dH,dI,jw,dJ,bi,jx,jy,jz,jA,jB,dK,bj,dL int32
var am,dM,bk,an,ao,jC,jD,jE,jF,jG,bl,bm,dN,dO,jH,dP int32
var dQ,dR,dS,dT,dU,jI,dV,dW,dX,dY,dZ,jJ,d0,d1,d2,d3 int32
var jK,d4,d5,jL,d6,d7,ap,bn,aq,d8,ar,d9,N,jM,jN,jO int32
var jP,jQ,jR,jS,jT,jU,jV,ea,jW,eb,ec,bo,jX,g,ed,as int32
var jY,jZ,j0,j1,j2,j3,j4,j5,bp,at,j6,j7,j8,j9,ka,ee int32
var kb,ef,eg,kc,eh,ei,ej,ek,kd,el,em,en,eo,ep,eq,ke int32
var er,es,et,eu,ev,kf,ew,ex,ey,ez,kg,eA,eB,kh,eC,ki int32
var kj,kk,kl,km,kn,eD,bq,eE,eF,ko,eG,eH,eI,eJ,eK,eL int32
var kp,eM,eN,eO,eP,eQ,kq,eR,eS,eT,eU,kr,eV,eW,ks,au int32
var av,j,eX,br,kt,eY,ku,kv,eZ,e0,d,i,x,kw,kx,ky int32
var kz,kA,kB,kC,kD,kE,kF,kG,kH,e1,kI,kJ,e2,kK,kL,kM int32
var kN,e3,kO,kP,kQ,bs,e4,kR,kS,aw,e5,bt,e6,e7,kT,kU int32
var kV,kW,ax,O,e8,e9,kX,fa,fb,kY,fc,kZ,fd,bu,k0,fe int32
var k1,ff,k2,ay,az,fg,fh,fi,k3,k4,k5,k6,k7,k8,s,bv int32
var fj,k9,fk,fl,la,fm,lb,fn,bw,lc,fo,ld,fp,le,aA,aB int32
var fq,fr,lf,bx,P,by,lg,fs,lh,ft,li,n,y,lj,fu,lk int32
var ll,lm,bz,k,fv,ln,lo,lp,fw,lq,lr,ls,bA,fx,lt,lu int32
var lv,fy,lw,lx,ly,bB,fz,lz,lA,lB,fA,lC,lD,lE,bC,fB int32
var lF,lG,lH,fC,lI,lJ,lK,bD,fD,lL,lM,lN,fE,lO,lP,lQ int32
var bE,fF,lR,lS,lT,fG,lU,lV,lW,bF,fH,lX,lY,lZ,fI,l6 int32
var l7,l8,bG,fJ,l9,ma,mb,fK,mc,md,me,bH,fL,mf,mg,mh int32
var fM,mi,mj,mk,bI,fN,ml,mm,mn,fO,mo,mp,mq,bJ,fP,mr int32
var ms,mt,fQ,mu,mv,mw,bK,fR,mx,my,mz,fS,mA,mB,mC,bL int32
var fT,mD,mE,mF,fU,mG,mH,mI,bM,fV,mJ,mK,mL,fW,mM,mN int32
var mO,bN,fX,mP,mQ,mR,fY,mS,mT,mU,bO,fZ,mV,mW,mX,f0 int32
var mY,mZ,m0,bP,m1,bQ,f1,f2,m2,m3,m4,bR,m5,m6,m7,m8 int32
var bS,m9,bT,na,aC,nb,f3,nc,nd,ne,bU,f4,f5,nf,ng,l int32
var z,t,aD,nh,ni,f6,bV,nj,f7,nk,nl,aE,f8,f9,b,Q int32
var bW,R,nm,nn,no,np,nq,nr,ns,ga,bX,gb,aF,nt,nu,nv int32
var nw,aG,S,gc,gd,nx,ge,gf,ny,gg,nz,gh,bY,nA,gi,nB int32
var gj,nC,aH,aI,gk,gl,nD,bZ,b0,nE,nF,nG,gm,nH,gn,gp int32
var nI,nJ,nK,nL,nM,gq,gr,b1,nN,nO,nP,b2,gs,nQ,nR,nS int32
var nT,gt,gu,nU,nV,aJ,T,gv,nW,gw,gx,nX,gy,nY,gz,b3 int32
var nZ,gA,n0,gB,n1,aK,aL,gC,b4,gD,n2,n3,n4,b5,b6,n5 int32
var n6,U,n7,n8,n9,oa,ob,gE,oc,gF,gG,od,V,gH,oe,gI int32
var gJ,of,gK,og,gL,b7,oh,gM,oi,gN,oj,aM,aN,gO,gP,ok int32
var b8,gQ,b9,ol,om,aO,on,oo,op,gR,gS,oq,or,gT,os,h int32
var ot,ou int64
_=kH
gU=m.G0
e=gU-48
m.G0=e
*_i32(a,uint32(l0)+160)=l5
*_i32(a,uint32(l0)+156)=l4
*_i32(a,uint32(l0)+152)=l3
*_i32(a,uint32(l0)+148)=l2
gV= *_i32(a,uint32(l1))
switch gV-5{case 0:goto aF
case 1:goto aG
case 2:goto aH
default:case 4:goto aI
}
*_i32(a,uint32(l0)+4)=9222626
*_i32(a,uint32(l0))=7
b:h=0
c:m.G0=e+48
return h
V:op= *_i32(a,uint32(l0)+124)
gR=4
gS=op-gR
oq= *_i32(a,uint32(gS))
*_i32(a,uint32(l0)+140)=oq
*_i32(a,uint32(l0)+124)=gS
or= *_i32(a,uint32(l0)+92)
gT=or-gR
*_i32(a,uint32(l0)+92)=gT
os= *_i32(a,uint32(gT))
*_i32(a,uint32(l0)+96)=os
h=1
goto c
y: *_i32(a,uint32(l0)+176)=0
goto V
aJ:f6= *_i32(a,uint32(l0)+216)
bV= *_i32(a,uint32(l0)+212)
nj= *_i32(a,uint32(l0)+160)
f7=0
nk=Fn14393(m,l0,9582284,1,f7,f7)
a=m.M
nl=m.ExcPending
if nl!=0{goto a
}
if nk==0{h=o
goto c
}
if f6==0{goto z
}
aE=f6+bV
f8=0
f9=base.B2i32(nj!=f8)
b=bV
Q=f8
bW=f9
A:R=int32(*_u8(a,uint32(b)))
switch R-10{case 0,3:goto aK
case 1,2,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21:goto q
case 22:goto aL
default:}
if R==194{goto aM
}
if R!=226{goto q
}
nm=int32(*_u8(a,uint32(b)+1))
if nm!=128{goto q
}
nn=int32(*_u8(a,uint32(b)+2))
if nn&254==168{goto B
}
q:if Q!=0{goto aN
}
gq=R
aO:gr= *_i32(a,uint32(l0)+32)
b1= *_i32(a,uint32(l0)+36)
if gq&255==39{goto aP
}
gt=gr
gu=b1
aQ:if uint32(gt)<=uint32(gu+5){goto aR
}
aS:aJ=int32(*_u8(a,uint32(b)))
T=base.I32_extend8_s(aJ)
if 0<=T{aK=T
aL=b+1
goto C
}
if aJ&224==192{goto aT
}
if aJ&240==224{goto aU
}
if aJ&248!=240{b4=b
goto aV
}
gz= *_i32(a,uint32(l0)+36)
b3=1
*_i32(a,uint32(l0)+36)=gz+b3
*_u8(a,uint32(gz))=uint8(T)
nZ=int32(*_u8(a,uint32(b)+1))
gA= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gA+b3
*_u8(a,uint32(gA))=uint8(nZ)
n0=int32(*_u8(a,uint32(b)+2))
gB= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gB+b3
*_u8(a,uint32(gB))=uint8(n0)
n1=int32(*_u8(a,uint32(b)+3))
aK=n1
aL=b+4
C:gC= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gC+1
*_u8(a,uint32(gC))=uint8(aK)
b4=aL
aV:gD=0
*_i32(a,uint32(l0)+176)=gD
n2= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=n2+1
if b4!=aE{b=b4
Q=gD
bW=f9
goto A
}
z:aO=0
on=Fn14393(m,l0,9582284,aO,aO,aO)
a=m.M
oo=m.ExcPending
if oo!=0{goto a
}
if on==0{h=aO
goto c
}
*_i32(a,uint32(l0)+172)=0
goto y
aW:eX= *_i32(a,uint32(l0)+216)
br= *_i32(a,uint32(l0)+212)
kt= *_i32(a,uint32(l0)+160)
eY=0
ku=Fn14393(m,l0,9599225,1,eY,eY)
a=m.M
kv=m.ExcPending
if kv!=0{goto a
}
if ku==0{h=o
goto c
}
if eX!=0{goto aX
}
aY:aD=0
nh=Fn14393(m,l0,9599225,aD,aD,aD)
a=m.M
ni=m.ExcPending
if ni!=0{goto a
}
if nh==0{h=aD
goto c
}
*_i32(a,uint32(l0)+172)=0
goto y
d:if j==0{h=o
goto c
}
goto V
W:j=1
goto d
aZ:d8= *_i32(a,uint32(l0)+216)
ar= *_i32(a,uint32(l0)+212)
*_i32(a,uint32(e)+44)=ar
d9=ar+d8
*_i32(a,uint32(e)+40)=d9
*_i32(a,uint32(e)+36)=ar
N=0
jM=Fn14393(m,l0,8390833,1,N,N)
a=m.M
jN=m.ExcPending
if jN!=0{goto a
}
if jM==0{j=N
goto d
}
jO= *_i32(a,uint32(e)+44)
*_i32(a,uint32(e)+16)=jO
ou= *_i64(a,uint32(e)+36)
*_i64(a,uint32(e)+8)=ou
jP=Fn14403(m,l0,e+8)
a=m.M
jQ=m.ExcPending
if jQ!=0{goto a
}
if jP==0{j=N
goto d
}
jR= *_i32(a,uint32(l0)+32)
jS= *_i32(a,uint32(l0)+36)
if uint32(jR)<=uint32(jS+5){goto a0
}
a1:jV= *_i32(a,uint32(l0)+80)
switch jV-1{case 0:eb=13
goto X
case 1:goto Y
case 2:goto a2
default:}
a3: *_i64(a,uint32(l0)+168)=4294967296
bo=1
*_i32(a,uint32(l0)+176)=bo
jX= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(l0)+164)=jX+bo
if d8==0{j=bo
goto d
}
g=ar
ed=1
a4:as=int32(*_u8(a,uint32(g)))
switch as-10{case 0,3:goto Z
case 1,2:goto j
default:}
if as!=226{goto a5
}
jZ=int32(*_u8(a,uint32(g)+1))
if jZ!=128{goto j
}
j0=int32(*_u8(a,uint32(g)+2))
if j0&254!=168{goto j
}
Z:j1= *_i32(a,uint32(l0)+32)
j2= *_i32(a,uint32(l0)+36)
if uint32(j1)<=uint32(j2+5){goto a6
}
bp=as
a7:at=bp&255
if at==10{goto a8
}
if base.I32_extend8_s(bp)<0{goto a9
}
ex=g
ey=1
ba:ez=g+ey
*_i32(a,uint32(e)+44)=ez
kg=int32(*_u8(a,uint32(ex)))
eA= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=eA+1
*_u8(a,uint32(eA))=uint8(kg)
eB=ez
bb: *_i32(a,uint32(l0)+168)=0
kh= *_i32(a,uint32(l0)+164)
eC=1
*_i32(a,uint32(l0)+164)=kh+eC
au=eB
av=eC
aa: *_i32(a,uint32(l0)+176)=av
if au!=d9{g=au
ed=av
goto a4
}
goto W
bc:da= *_i32(a,uint32(l0)+216)
al= *_i32(a,uint32(l0)+212)
*_i32(a,uint32(e)+44)=al
db=al+da
*_i32(a,uint32(e)+40)=db
*_i32(a,uint32(e)+36)=al
K=0
iP=Fn14393(m,l0,9358281,1,K,K)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
if iP==0{j=K
goto d
}
iR= *_i32(a,uint32(e)+44)
*_i32(a,uint32(e)+32)=iR
ot= *_i64(a,uint32(e)+36)
*_i64(a,uint32(e)+24)=ot
iS=Fn14403(m,l0,e+24)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
if iS==0{j=K
goto d
}
iU= *_i32(a,uint32(l0)+32)
iV= *_i32(a,uint32(l0)+36)
if uint32(iU)<=uint32(iV+5){goto bd
}
be:iY= *_i32(a,uint32(l0)+80)
switch iY-1{case 0:dd=13
goto ab
case 1:goto ac
case 2:goto bf
default:}
bg: *_i64(a,uint32(l0)+168)=4294967296
bc=1
*_i32(a,uint32(l0)+176)=bc
i0= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(l0)+164)=i0+bc
if da==0{j=bc
goto d
}
df=1
f=al
bd=df
p=df
bh:w=int32(*_u8(a,uint32(f)))
switch w-10{case 0,3:goto bi
case 1,2:goto r
default:}
if w!=226{goto bj
}
i2=int32(*_u8(a,uint32(f)+1))
if i2!=128{goto r
}
i3=int32(*_u8(a,uint32(f)+2))
if i3&254==168{goto i
}
r:if bd==0{goto bk
}
i4=Fn14392(m,l0)
a=m.M
i5=m.ExcPending
if i5!=0{goto a
}
if i4!=0{goto bl
}
j=0
goto d
aH:c9=0
iF=Fn14401(m,l0)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
if iF==0{h=c9
goto c
}
iH=Fn14402(m,l0)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
if iH==0{h=c9
goto c
}
ak=5
iJ= *_i32(a,uint32(l0)+144)
if iJ!=0{J=ak
goto s
}
iK= *_i32(a,uint32(l0)+64)
if iK!=0{J=ak
goto s
}
iL= *_i32(a,uint32(l1)+16)
if iL==2{J=ak
goto s
}
iM= *_i32(a,uint32(l0)+112)
bb= *_i32(a,uint32(l0)+108)
if iM-bb<112{goto ad
}
iN= *_i32(a,uint32(bb))
if iN!=7{goto ad
}
iO= *_i32(a,uint32(bb)+56)
if iO==8{J=ak
goto s
}
ad:J=11
s: *_i32(a,uint32(l0)+96)=J
h=1
goto c
aI:c8=0
iv=Fn14401(m,l0)
a=m.M
iw=m.ExcPending
if iw!=0{goto a
}
if iv==0{h=c8
goto c
}
ix=Fn14402(m,l0)
a=m.M
iy=m.ExcPending
if iy!=0{goto a
}
if ix==0{h=c8
goto c
}
aj=7
iz= *_i32(a,uint32(l0)+144)
if iz!=0{I=aj
goto t
}
iA= *_i32(a,uint32(l0)+64)
if iA!=0{I=aj
goto t
}
iB= *_i32(a,uint32(l1)+16)
if iB==2{I=aj
goto t
}
iC= *_i32(a,uint32(l0)+112)
ba= *_i32(a,uint32(l0)+108)
if iC-ba<112{goto ae
}
iD= *_i32(a,uint32(ba))
if iD!=9{goto ae
}
iE= *_i32(a,uint32(ba)+56)
if iE==10{I=aj
goto t
}
ae:I=13
t: *_i32(a,uint32(l0)+96)=I
h=1
goto c
aG:cb= *_i32(a,uint32(l1)+28)
cc=0
g0= *_i32(a,uint32(l0)+196)
if g0!=0{A=cc
goto u
}
g1= *_i32(a,uint32(l0)+204)
if g1!=0{A=cc
goto u
}
cd=1
g2= *_i32(a,uint32(l1)+20)
if g2!=0{A=cd
goto u
}
g3= *_i32(a,uint32(l1)+24)
if g3!=0{A=cd
goto u
}
*_i32(a,uint32(l0)+4)=9069890
*_i32(a,uint32(l0))=7
goto b
aF:gW=Fn14401(m,l0)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
if gW==0{goto b
}
gY= *_i32(a,uint32(l0)+92)
ca=gY-4
*_i32(a,uint32(l0)+92)=ca
gZ= *_i32(a,uint32(ca))
*_i32(a,uint32(l0)+96)=gZ
h=1
goto c
a:return 0
u:g4= *_i32(a,uint32(l0)+64)
if l5!=0{goto bm
}
bn:ce=1
if uint32(cb)<=uint32(ce){goto bo
}
cf=cb
bp:if g4!=0{goto bq
}
aP=cf
br:if aP!=1{W=aP
goto af
}
cg= *_i32(a,uint32(l0)+216)
g6= *_i32(a,uint32(l0)+144)
if g6!=0{goto bs
}
g8= *_i32(a,uint32(l0)+228)
if g8!=0{goto bt
}
aQ=2
bu:if l5==0{B=aQ
goto D
}
if cg!=0{B=aQ
goto D
}
bv:B=2
D:if A==0{W=B
goto af
}
g9= *_i32(a,uint32(l1)+20)
if g9==0{goto bw
}
W=B
af:if W!=2{X=W
goto bx
}
bw:ha= *_i32(a,uint32(l0)+232)
if ha!=0{goto by
}
ci=3
bz:X=ci
bx:if X&-2!=4{C=X
goto E
}
hb= *_i32(a,uint32(l0)+236)
if hb!=0{goto bA
}
bB:C=3
E:if A==0{goto F
}
if C==1{goto F
}
hd= *_i32(a,uint32(l1)+24)
if hd!=0{goto F
}
*_i32(a,uint32(l0)+200)=1
*_i32(a,uint32(l0)+196)=9603448
F: *_i32(a,uint32(l0)+240)=C
o=0
he=Fn14401(m,l0)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
if he==0{h=o
goto c
}
hg=Fn14402(m,l0)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
if hg==0{h=o
goto c
}
cj= *_i32(a,uint32(l0)+124)
hi= *_i32(a,uint32(l0)+120)
if cj==hi{goto bC
}
aX=cj
bD:aY= *_i32(a,uint32(l0)+140)
*_i32(a,uint32(aX))=aY
*_i32(a,uint32(l0)+124)=aX+4
hr= *_i32(a,uint32(l0)+68)
co=0
if co<aY{goto bE
}
cp=co
bF: *_i32(a,uint32(l0)+140)=hr+cp
hs= *_i32(a,uint32(l0)+240)
switch hs-1{case 0:goto bG
case 1:goto aJ
case 2:goto aW
case 3:goto aZ
case 4:goto bc
default:h=o
goto c
}
bm:g5= *_i32(a,uint32(l0)+220)
if g5!=0{C=3
goto E
}
goto bn
bo:cf=ce
goto bp
bq:aP=3
goto br
bs:if cg==0{goto bv
}
g7= *_i32(a,uint32(l0)+224)
if g7!=0{goto bH
}
ch=2
bI:B=ch
goto D
bH:ch=1
goto bI
bt:aQ=1
goto bu
by:ci=2
goto bz
bA:hc= *_i32(a,uint32(l0)+144)
if hc|l5==0{C=X
goto E
}
goto bB
bG:cq= *_i32(a,uint32(l0)+216)
cr= *_i32(a,uint32(l0)+212)
ht= *_i32(a,uint32(l0)+160)
hu= *_i32(a,uint32(l0)+172)
if hu==0{goto bJ
}
bK:if cq!=0{goto bL
}
bM: *_i32(a,uint32(l0)+172)=0
goto y
bN: *_i32(a,uint32(l0))=1
h=o
goto c
bC:Y=l0+116
aR=l0+124
aS=l0+120
ck=0
hj= *_i32(a,uint32(aS))
aT= *_i32(a,uint32(Y))
cl=hj-aT
if 1073741822<cl{aW=ck
goto ag
}
aU=1
cm=cl<<(uint(aU)%32)
if uint32(cm)<=uint32(aU){goto bO
}
aV=cm
bP:if aT!=0{goto bQ
}
hl=Fn38022(m,aV)
a=m.M
D=hl
bR:if D==0{aW=ck
goto ag
}
hm= *_i32(a,uint32(aR))
hn= *_i32(a,uint32(Y))
*_i32(a,uint32(aR))=D+(hm-hn)
cn=1
ho= *_i32(a,uint32(aS))
hp= *_i32(a,uint32(Y))
*_i32(a,uint32(aS))=D+(ho-hp)<<(uint(cn)%32)
*_i32(a,uint32(Y))=D
aW=cn
ag:if aW==0{goto bN
}
hq= *_i32(a,uint32(aR))
aX=hq
goto bD
bO:aV=aU
goto bP
bQ:hk=Fn38025(m,aT,aV)
a=m.M
D=hk
goto bR
bE:cp=aY
goto bF
bJ:hv= *_i32(a,uint32(l0)+32)
cs= *_i32(a,uint32(l0)+36)
if uint32(hv)<=uint32(cs+5){goto bS
}
aZ=cs
bT:ct=1
*_i32(a,uint32(l0)+36)=aZ+ct
hz=32
*_u8(a,uint32(aZ))=uint8(hz)
hA= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=hA+ct
goto bK
bS:hw=Fn14424(m,l0)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
if hw==0{h=o
goto c
}
hy= *_i32(a,uint32(l0)+36)
aZ=hy
goto bT
bL:c=cr
q=0
a0=0
bU:Z=int32(*_u8(a,uint32(c)))
switch Z-10{case 0,3:goto bV
case 1,2,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21:goto v
case 22:goto bW
default:}
if Z==194{goto bX
}
if Z!=226{goto v
}
hB=int32(*_u8(a,uint32(c)+1))
if hB!=128{goto v
}
hC=int32(*_u8(a,uint32(c)+2))
if hC&254==168{goto G
}
v:if q!=0{goto bY
}
bZ:h1= *_i32(a,uint32(l0)+32)
h2= *_i32(a,uint32(l0)+36)
if uint32(h1)<=uint32(h2+5){goto b0
}
b1:ae=int32(*_u8(a,uint32(c)))
F=base.I32_extend8_s(ae)
if 0<=F{af=F
ag=c+1
goto H
}
if ae&224==192{goto b2
}
if ae&240==224{goto b3
}
if ae&248!=240{cT=c
goto b4
}
cP= *_i32(a,uint32(l0)+36)
a5=1
*_i32(a,uint32(l0)+36)=cP+a5
*_u8(a,uint32(cP))=uint8(F)
h8=int32(*_u8(a,uint32(c)+1))
cQ= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cQ+a5
*_u8(a,uint32(cQ))=uint8(h8)
h9=int32(*_u8(a,uint32(c)+2))
cR= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cR+a5
*_u8(a,uint32(cR))=uint8(h9)
ia=int32(*_u8(a,uint32(c)+3))
af=ia
ag=c+4
H:cS= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cS+1
*_u8(a,uint32(cS))=uint8(af)
cT=ag
b4:a6=0
*_i32(a,uint32(l0)+176)=a6
ib= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=ib+1
r=cT
u=a6
v=a6
k:if r!=cr+cq{c=r
q=u
a0=v
goto bU
}
goto bM
I:if uint32(a8)<=uint32(a7+5){goto b5
}
b6:G=int32(*_u8(a,uint32(c)))
if G==10{goto b7
}
H=base.I32_extend8_s(G)
if 0<=H{ah=H
ai=c+1
goto J
}
if G&224==192{goto b8
}
if G&240==224{goto b9
}
if G&248!=240{c5=c
goto ca
}
c1= *_i32(a,uint32(l0)+36)
a9=1
*_i32(a,uint32(l0)+36)=c1+a9
*_u8(a,uint32(c1))=uint8(H)
ir=int32(*_u8(a,uint32(c)+1))
c2= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=c2+a9
*_u8(a,uint32(c2))=uint8(ir)
is=int32(*_u8(a,uint32(c)+2))
c3= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=c3+a9
*_u8(a,uint32(c3))=uint8(is)
it=int32(*_u8(a,uint32(c)+3))
ah=it
ai=c+4
J:c4= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=c4+1
*_u8(a,uint32(c4))=uint8(ah)
c5=ai
ca: *_i32(a,uint32(l0)+168)=0
iu= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(l0)+164)=iu+1
c6=c5
cb:c7=1
*_i32(a,uint32(l0)+176)=c7
r=c6
u=c7
v=a0
goto k
G:ic= *_i32(a,uint32(l0)+32)
id= *_i32(a,uint32(l0)+36)
a7=id
a8=ic
goto I
bX:hY=int32(*_u8(a,uint32(c)+1))
if hY==133{goto G
}
goto v
bV:a3= *_i32(a,uint32(l0)+32)
a4= *_i32(a,uint32(l0)+36)
if q!=0{a7=a4
a8=a3
goto I
}
if Z!=10{a7=a4
a8=a3
goto I
}
if uint32(a3)<=uint32(a4+5){goto cc
}
cd:hV= *_i32(a,uint32(l0)+80)
switch hV-1{case 0:cJ=13
goto ah
case 1:goto ai
case 2:goto ce
default:}
cf: *_i32(a,uint32(l0)+168)=0
hX= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(l0)+164)=hX+1
goto G
bW:if a0|ht!=0{goto K
}
hD= *_i32(a,uint32(l0)+168)
hE= *_i32(a,uint32(l0)+72)
if hD<=hE{goto K
}
hF=int32(*_u8(a,uint32(c)+1))
if hF==32{goto K
}
hG=Fn14392(m,l0)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
if hG==0{goto b
}
aa=1
cu=int32(*_i8(a,uint32(c)))
if cu<0{goto cg
}
cw=aa
ch:r=c+cw
u=q
v=aa
goto k
K:hI= *_i32(a,uint32(l0)+32)
hJ= *_i32(a,uint32(l0)+36)
if uint32(hI)<=uint32(hJ+5){goto ci
}
cx=32
cj:ac=cx
ad=c+1
L:cF= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cF+1
*_u8(a,uint32(cF))=uint8(ac)
cG=ad
ck:cH=1
hS= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=hS+cH
r=cG
u=q
v=cH
goto k
cg:a1=cu&255
if a1&224==192{goto cl
}
if a1&240==224{goto cm
}
if a1&248==240{goto cn
}
cv=0
co:cw=cv
goto ch
cl:r=c+2
u=q
v=aa
goto k
cm:r=c+3
u=q
v=aa
goto k
cn:cv=4
goto co
cp:if ab&224==192{goto cq
}
if ab&240==224{goto cr
}
if ab&248!=240{cG=c
goto ck
}
cC= *_i32(a,uint32(l0)+36)
a2=1
*_i32(a,uint32(l0)+36)=cC+a2
*_u8(a,uint32(cC))=uint8(E)
hP=int32(*_u8(a,uint32(c)+1))
cD= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cD+a2
*_u8(a,uint32(cD))=uint8(hP)
hQ=int32(*_u8(a,uint32(c)+2))
cE= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cE+a2
*_u8(a,uint32(cE))=uint8(hQ)
hR=int32(*_u8(a,uint32(c)+3))
ac=hR
ad=c+4
goto L
ci:hK=Fn14424(m,l0)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
if hK==0{goto b
}
ab=int32(*_u8(a,uint32(c)))
E=base.I32_extend8_s(ab)
if E<0{goto cp
}
cx=E
goto cj
cq:cy= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cy+1
*_u8(a,uint32(cy))=uint8(E)
hM=int32(*_u8(a,uint32(c)+1))
ac=hM
ad=c+2
goto L
cr:cz= *_i32(a,uint32(l0)+36)
cA=1
*_i32(a,uint32(l0)+36)=cz+cA
*_u8(a,uint32(cz))=uint8(E)
hN=int32(*_u8(a,uint32(c)+1))
cB= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cB+cA
*_u8(a,uint32(cB))=uint8(hN)
hO=int32(*_u8(a,uint32(c)+2))
ac=hO
ad=c+3
goto L
cc:hT=Fn14424(m,l0)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
if hT==0{goto b
}
goto cd
ah:cK= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cK+1
*_u8(a,uint32(cK))=uint8(cJ)
goto cf
ai:cJ=10
goto ah
ce:cI= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cI+1
hW=13
*_u8(a,uint32(cI))=uint8(hW)
goto ai
bY:hZ=Fn14392(m,l0)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
if hZ==0{goto b
}
goto bZ
b0:h3=Fn14424(m,l0)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
if h3==0{goto b
}
goto b1
b2:cL= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cL+1
*_u8(a,uint32(cL))=uint8(F)
h5=int32(*_u8(a,uint32(c)+1))
af=h5
ag=c+2
goto H
b3:cM= *_i32(a,uint32(l0)+36)
cN=1
*_i32(a,uint32(l0)+36)=cM+cN
*_u8(a,uint32(cM))=uint8(F)
h6=int32(*_u8(a,uint32(c)+1))
cO= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cO+cN
*_u8(a,uint32(cO))=uint8(h6)
h7=int32(*_u8(a,uint32(c)+2))
af=h7
ag=c+3
goto H
b5:ie=Fn14424(m,l0)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
if ie==0{goto b
}
goto b6
b7:ih= *_i32(a,uint32(l0)+32)
ii= *_i32(a,uint32(l0)+36)
if uint32(ih)<=uint32(ii+5){goto cs
}
ct:il= *_i32(a,uint32(l0)+80)
switch il-1{case 0:cV=13
goto aj
case 1:goto ak
case 2:goto cu
default:}
cv: *_i32(a,uint32(l0)+168)=0
in= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(l0)+164)=in+1
cw:c6=c+1
goto cb
cs:ij=Fn14424(m,l0)
a=m.M
ik=m.ExcPending
if ik!=0{goto a
}
if ij==0{goto cw
}
goto ct
aj:cW= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cW+1
*_u8(a,uint32(cW))=uint8(cV)
goto cv
ak:cV=10
goto aj
cu:cU= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cU+1
im=13
*_u8(a,uint32(cU))=uint8(im)
goto ak
b8:cX= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cX+1
*_u8(a,uint32(cX))=uint8(H)
io=int32(*_u8(a,uint32(c)+1))
ah=io
ai=c+2
goto J
b9:cY= *_i32(a,uint32(l0)+36)
cZ=1
*_i32(a,uint32(l0)+36)=cY+cZ
*_u8(a,uint32(cY))=uint8(H)
ip=int32(*_u8(a,uint32(c)+1))
c0= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=c0+cZ
*_u8(a,uint32(c0))=uint8(ip)
iq=int32(*_u8(a,uint32(c)+2))
ah=iq
ai=c+3
goto J
bd:iW=Fn14424(m,l0)
a=m.M
iX=m.ExcPending
if iX!=0{goto a
}
if iW==0{j=K
goto d
}
goto be
ab:de= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=de+1
*_u8(a,uint32(de))=uint8(dd)
goto bg
ac:dd=10
goto ab
bf:dc= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=dc+1
iZ=13
*_u8(a,uint32(dc))=uint8(iZ)
goto ac
M: *_i32(a,uint32(l0)+176)=aq
if ap!=db{f=ap
bd=aq
p=bn
goto bh
}
goto W
al:ap=d6
bn=d7
aq=0
goto M
w:jC= *_i32(a,uint32(l0)+32)
jD= *_i32(a,uint32(l0)+36)
if uint32(jC)<=uint32(jD+5){goto cx
}
bl=an
cy:if base.I32_extend8_s(bl)<0{goto cz
}
d1=f
d2=1
cA:d3=f+d2
*_i32(a,uint32(e)+44)=d3
jK=int32(*_u8(a,uint32(d1)))
d4= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=d4+1
*_u8(a,uint32(d4))=uint8(jK)
d5=d3
cB:jL= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=jL+1
d6=d5
d7=ao
goto al
bl:bk=int32(*_u8(a,uint32(f)))
an=bk
ao=base.B2i32(bk==32)|base.B2i32(bk==9)
goto w
bk:if w!=32{an=w
ao=p
goto w
}
bi=32
jx=int32(*_u8(a,uint32(f)+1))
if jx==bi{an=bi
ao=p
goto w
}
jy= *_i32(a,uint32(l0)+168)
jz= *_i32(a,uint32(l0)+72)
if jy<=jz{an=bi
ao=p
goto w
}
jA=Fn14392(m,l0)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
if jA==0{goto cC
}
dK=int32(*_i8(a,uint32(f)))
if 0<=dK{am=1
goto N
}
bj=dK&255
if bj&224==192{am=2
goto N
}
if bj&240==224{am=3
goto N
}
if bj&248==240{goto cD
}
dL=0
cE:am=dL
N:dM=am+f
*_i32(a,uint32(e)+44)=dM
d6=dM
d7=p
goto al
i:jh= *_i32(a,uint32(l0)+32)
ji= *_i32(a,uint32(l0)+36)
if uint32(ji+5)<uint32(jh){goto am
}
jj=Fn14424(m,l0)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
if jj!=0{goto am
}
j=0
goto d
bi:if bd!=0{goto i
}
if p!=0{goto i
}
if w!=10{goto i
}
dg=10
be=0
cF:bf=dg&255
switch bf{case 0,9,32:goto i
case 1,2,3,4,5,6,7,8,11,12,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31:goto l
case 10,13:bh=1
goto an
default:}
bg=f+be
if bf!=226{goto cG
}
i7=int32(*_u8(a,uint32(bg)+1))
if i7!=128{goto l
}
i8=int32(*_u8(a,uint32(bg)+2))
if i8&254!=168{goto l
}
bh=3
an:dh=bh+be
i9=int32(*_u8(a,uint32(f+dh)))
dg=i9
be=dh
goto cF
bj:if w!=194{goto r
}
i1=int32(*_u8(a,uint32(f)+1))
if i1!=133{goto r
}
goto i
cH:ja= *_i32(a,uint32(l0)+32)
jb= *_i32(a,uint32(l0)+36)
if uint32(jb+5)<uint32(ja){goto ao
}
jc=Fn14424(m,l0)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
if jc!=0{goto ao
}
j=0
goto d
l:goto cH
cG:if bf!=194{goto l
}
i6=int32(*_u8(a,uint32(bg)+1))
if i6!=133{goto l
}
bh=2
goto an
ao:je= *_i32(a,uint32(l0)+80)
switch je-1{case 0:dj=13
goto ap
case 1:goto aq
case 2:goto cI
default:}
cJ: *_i32(a,uint32(l0)+168)=0
jg= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(l0)+164)=jg+1
goto i
ap:dk= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=dk+1
*_u8(a,uint32(dk))=uint8(dj)
goto cJ
aq:dj=10
goto ap
cI:di= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=di+1
jf=13
*_u8(a,uint32(di))=uint8(jf)
goto aq
am:L=int32(*_u8(a,uint32(f)))
if L==10{goto cK
}
if base.I32_extend8_s(L)<0{goto cL
}
dE=f
dF=1
cM:dG=f+dF
*_i32(a,uint32(e)+44)=dG
jv=int32(*_u8(a,uint32(dE)))
dH= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=dH+1
*_u8(a,uint32(dH))=uint8(jv)
dI=dG
cN: *_i32(a,uint32(l0)+168)=0
jw= *_i32(a,uint32(l0)+164)
dJ=1
*_i32(a,uint32(l0)+164)=jw+dJ
ap=dI
bn=p
aq=dJ
goto M
cK:jl= *_i32(a,uint32(l0)+32)
jm= *_i32(a,uint32(l0)+36)
if uint32(jl)<=uint32(jm+5){goto cO
}
cP:jp= *_i32(a,uint32(l0)+80)
switch jp-1{case 0:dm=13
goto ar
case 1:goto as
case 2:goto cQ
default:}
cR: *_i32(a,uint32(l0)+168)=0
jr= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(l0)+164)=jr+1
cS:do=1
dp=f+do
*_i32(a,uint32(e)+44)=dp
ap=dp
bn=p
aq=do
goto M
cO:jn=Fn14424(m,l0)
a=m.M
jo=m.ExcPending
if jo!=0{goto a
}
if jn==0{goto cS
}
goto cP
ar:dn= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=dn+1
*_u8(a,uint32(dn))=uint8(dm)
goto cR
as:dm=10
goto ar
cQ:dl= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=dl+1
jq=13
*_u8(a,uint32(dl))=uint8(jq)
goto as
cL:if L&224==192{goto cT
}
if L&240==224{goto cU
}
if L&248!=240{dI=f
goto cN
}
dq=1
dr=f+dq
*_i32(a,uint32(e)+44)=dr
js=int32(*_u8(a,uint32(f)))
ds= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=ds+dq
*_u8(a,uint32(ds))=uint8(js)
dt=4
du=3
dv=dr
dw=2
cV:dx=dw+f
*_i32(a,uint32(e)+44)=dx
jt=int32(*_u8(a,uint32(dv)))
dy= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=dy+1
*_u8(a,uint32(dy))=uint8(jt)
dz=dt
dA=du
dB=dx
cW:dC=f+dA
*_i32(a,uint32(e)+44)=dC
ju=int32(*_u8(a,uint32(dB)))
dD= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=dD+1
*_u8(a,uint32(dD))=uint8(ju)
dE=dC
dF=dz
goto cM
cT:dz=2
dA=1
dB=f
goto cW
cU:dt=3
du=2
dv=f
dw=1
goto cV
cC:j=0
goto d
cD:dL=4
goto cE
cx:jE=Fn14424(m,l0)
a=m.M
jF=m.ExcPending
if jF!=0{goto a
}
if jE!=0{jG=int32(*_u8(a,uint32(f)))
bl=jG
goto cy
}
j=0
goto d
cz:bm=bl&255
if bm&224==192{goto cX
}
if bm&240==224{goto cY
}
if bm&248!=240{d5=f
goto cB
}
dN=1
dO=f+dN
*_i32(a,uint32(e)+44)=dO
jH=int32(*_u8(a,uint32(f)))
dP= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=dP+dN
*_u8(a,uint32(dP))=uint8(jH)
dQ=4
dR=2
dS=dO
dT=3
cZ:dU=f+dR
*_i32(a,uint32(e)+44)=dU
jI=int32(*_u8(a,uint32(dS)))
dV= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=dV+1
*_u8(a,uint32(dV))=uint8(jI)
dW=dT
dX=dQ
dY=dU
c0:dZ=f+dW
*_i32(a,uint32(e)+44)=dZ
jJ=int32(*_u8(a,uint32(dY)))
d0= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=d0+1
*_u8(a,uint32(d0))=uint8(jJ)
d1=dZ
d2=dX
goto cA
cX:dW=1
dX=2
dY=f
goto c0
cY:dQ=3
dR=1
dS=f
dT=2
goto cZ
a0:jT=Fn14424(m,l0)
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
if jT==0{j=N
goto d
}
goto a1
X:ec= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=ec+1
*_u8(a,uint32(ec))=uint8(eb)
goto a3
Y:eb=10
goto X
a2:ea= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=ea+1
jW=13
*_u8(a,uint32(ea))=uint8(jW)
goto Y
j:if ed==0{goto at
}
ki=Fn14392(m,l0)
a=m.M
kj=m.ExcPending
if kj!=0{goto a
}
if ki!=0{goto at
}
j=0
goto d
a5:if as!=194{goto j
}
jY=int32(*_u8(a,uint32(g)+1))
if jY==133{goto Z
}
goto j
a6:j3=Fn14424(m,l0)
a=m.M
j4=m.ExcPending
if j4!=0{goto a
}
if j3!=0{j5=int32(*_u8(a,uint32(g)))
bp=j5
goto a7
}
j=0
goto d
a8:j6= *_i32(a,uint32(l0)+32)
j7= *_i32(a,uint32(l0)+36)
if uint32(j6)<=uint32(j7+5){goto c1
}
c2:ka= *_i32(a,uint32(l0)+80)
switch ka-1{case 0:ef=13
goto au
case 1:goto av
case 2:goto c3
default:}
c4: *_i32(a,uint32(l0)+168)=0
kc= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(l0)+164)=kc+1
c5:eh=1
ei=g+eh
*_i32(a,uint32(e)+44)=ei
au=ei
av=eh
goto aa
c1:j8=Fn14424(m,l0)
a=m.M
j9=m.ExcPending
if j9!=0{goto a
}
if j8==0{goto c5
}
goto c2
au:eg= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=eg+1
*_u8(a,uint32(eg))=uint8(ef)
goto c4
av:ef=10
goto au
c3:ee= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=ee+1
kb=13
*_u8(a,uint32(ee))=uint8(kb)
goto av
a9:if at&224==192{goto c6
}
if at&240==224{goto c7
}
if at&248!=240{eB=g
goto bb
}
ej=1
ek=g+ej
*_i32(a,uint32(e)+44)=ek
kd=int32(*_u8(a,uint32(g)))
el= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=el+ej
*_u8(a,uint32(el))=uint8(kd)
em=3
en=ek
eo=4
ep=2
c8:eq=ep+g
*_i32(a,uint32(e)+44)=eq
ke=int32(*_u8(a,uint32(en)))
er= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=er+1
*_u8(a,uint32(er))=uint8(ke)
es=eq
et=em
eu=eo
c9:ev=g+et
*_i32(a,uint32(e)+44)=ev
kf=int32(*_u8(a,uint32(es)))
ew= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=ew+1
*_u8(a,uint32(ew))=uint8(kf)
ex=ev
ey=eu
goto ba
c6:es=g
et=1
eu=2
goto c9
c7:em=2
en=g
eo=3
ep=1
goto c8
at:kk= *_i32(a,uint32(l0)+32)
kl= *_i32(a,uint32(l0)+36)
if uint32(kl+5)<uint32(kk){goto da
}
km=Fn14424(m,l0)
a=m.M
kn=m.ExcPending
if kn!=0{goto a
}
if km==0{j=0
goto d
}
da:eD=int32(*_i8(a,uint32(g)))
if eD<0{goto db
}
eS=g
eT=1
dc:eU=g+eT
*_i32(a,uint32(e)+44)=eU
kr=int32(*_u8(a,uint32(eS)))
eV= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=eV+1
*_u8(a,uint32(eV))=uint8(kr)
eW=eU
dd:ks= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=ks+1
au=eW
av=0
goto aa
db:bq=eD&255
if bq&224==192{goto de
}
if bq&240==224{goto df
}
if bq&248!=240{eW=g
goto dd
}
eE=1
eF=g+eE
*_i32(a,uint32(e)+44)=eF
ko=int32(*_u8(a,uint32(g)))
eG= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=eG+eE
*_u8(a,uint32(eG))=uint8(ko)
eH=4
eI=eF
eJ=2
eK=3
dg:eL=g+eJ
*_i32(a,uint32(e)+44)=eL
kp=int32(*_u8(a,uint32(eI)))
eM= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=eM+1
*_u8(a,uint32(eM))=uint8(kp)
eN=eK
eO=eH
eP=eL
dh:eQ=g+eN
*_i32(a,uint32(e)+44)=eQ
kq=int32(*_u8(a,uint32(eP)))
eR= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=eR+1
*_u8(a,uint32(eR))=uint8(kq)
eS=eQ
eT=eO
goto dc
de:eN=1
eO=2
eP=g
goto dh
df:eH=3
eI=g
eJ=1
eK=2
goto dg
aX:eZ=eX+br
e0=0
d=br
di:i=int32(*_u8(a,uint32(d)))
if i==10{goto m
}
x=base.I32_extend8_s(i)
if uint32((x-32)&255)<95{goto h
}
if x== -62{goto dj
}
if uint32((x+61)&255)<42{goto h
}
switch i-237{case 0:goto dk
case 1:goto h
case 2:goto dl
default:}
if x<0{goto g
}
n=i
y=1
n:lj= *_i32(a,uint32(l0)+32)
fu= *_i32(a,uint32(l0)+36)
if uint32(lj)<=uint32(fu+5){goto dm
}
bz=fu
dn:k=y+d
fv=1
*_i32(a,uint32(l0)+36)=bz+fv
ln=92
*_u8(a,uint32(bz))=uint8(ln)
lo= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=lo+fv
if n<=132{goto do
}
switch n-8232{case 0:goto dp
case 1:goto dq
default:}
if n==133{goto dr
}
if n!=160{goto aw
}
lp= *_i32(a,uint32(l0)+32)
fw= *_i32(a,uint32(l0)+36)
if uint32(lp)<=uint32(fw+5){goto ds
}
bA=fw
dt:fx=1
*_i32(a,uint32(l0)+36)=bA+fx
lt=95
*_u8(a,uint32(bA))=uint8(lt)
lu= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=lu+fx
l=k
e:z=0
t=l
o:if t!=eZ{e0=z
d=t
goto di
}
goto aY
m:n=i
y=1
goto n
O:lg=int32(*_u8(a,uint32(d)+1))
fs=lg&63|by<<6
if i&224==192{n=fs
y=P
goto n
}
lh=int32(*_u8(a,uint32(d)+2))
ft=lh&63|fs<<6
if bx!=0{n=ft
y=P
goto n
}
li=int32(*_u8(a,uint32(d)+3))
n=li&63|ft<<6
y=P
goto n
du:bx=0
P=2
by=i&31
goto O
f:k4= *_i32(a,uint32(l0)+32)
k5= *_i32(a,uint32(l0)+36)
if uint32(k4)<=uint32(k5+5){goto dv
}
s=x
dw:if 0<=base.I32_extend8_s(s){aA=s
aB=d+1
goto P
}
bv=s&255
if bv&224==192{goto dx
}
if bv&240==224{goto dy
}
if bv&248!=240{fr=d
goto dz
}
fn= *_i32(a,uint32(l0)+36)
bw=1
*_i32(a,uint32(l0)+36)=fn+bw
*_u8(a,uint32(fn))=uint8(s)
lc=int32(*_u8(a,uint32(d)+1))
fo= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=fo+bw
*_u8(a,uint32(fo))=uint8(lc)
ld=int32(*_u8(a,uint32(d)+2))
fp= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=fp+bw
*_u8(a,uint32(fp))=uint8(ld)
le=int32(*_u8(a,uint32(d)+3))
aA=le
aB=d+4
P:fq= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=fq+1
*_u8(a,uint32(fq))=uint8(aA)
fr=aB
dz:lf= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=lf+1
l=fr
goto e
dA:if i==92{goto m
}
goto f
ax:if e0|kt!=0{goto x
}
if d==br{goto x
}
kI= *_i32(a,uint32(l0)+168)
kJ= *_i32(a,uint32(l0)+72)
if kI<=kJ{goto x
}
if d==eZ-1{goto x
}
e2=0
kK=Fn14392(m,l0)
a=m.M
kL=m.ExcPending
if kL!=0{goto a
}
if kK==0{h=e2
goto c
}
kM=int32(*_u8(a,uint32(d)+1))
if kM==32{goto dB
}
dC:aw=1
e5=int32(*_i8(a,uint32(d)))
if e5<0{goto dD
}
e7=aw
dE:z=aw
t=e7+d
goto o
g:kH=base.B2i32(i&224==192)
if i&224==192{goto du
}
if i&240==224{goto dF
}
if i&248!=240{goto dG
}
bx=0
P=4
by=i&7
goto O
h:kB= *_i32(a,uint32(l0)+76)
if kB==0{goto dH
}
if i<=91{goto dI
}
switch i-226{case 0:goto dJ
case 1,2,3,4,5,6,7,8,9,10,11,12:goto f
case 13:goto dK
default:}
if i==92{goto m
}
if i!=194{goto f
}
kC=int32(*_u8(a,uint32(d)+1))
if kC==133{goto g
}
goto f
dj:kw=int32(*_u8(a,uint32(d)+1))
if 159<uint32(kw){goto h
}
goto g
dk:kA=int32(*_u8(a,uint32(d)+1))
if 160<=uint32(kA){goto g
}
goto h
dl:kx=int32(*_u8(a,uint32(d)+1))
switch kx-187{case 0:goto dL
default:goto h
case 4:}
kz=int32(*_u8(a,uint32(d)+2))
if kz&254==190{goto g
}
goto h
dL:ky=int32(*_u8(a,uint32(d)+2))
if ky!=191{goto h
}
goto g
dH:if x<0{goto g
}
switch i-10{case 0,3,24:goto m
case 1,2,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,23:goto f
case 22:goto ax
default:goto dA
}
dI:switch i-10{case 0,3,24:goto m
default:goto f
case 22:goto ax
}
dJ:kF=int32(*_u8(a,uint32(d)+1))
if kF!=128{goto f
}
kG=int32(*_u8(a,uint32(d)+2))
if kG&254!=168{goto f
}
goto g
dK:kD=int32(*_u8(a,uint32(d)+1))
if kD!=187{goto f
}
kE=int32(*_u8(a,uint32(d)+2))
if kE==191{goto g
}
goto f
dF:bx=1
P=3
by=i&15
goto O
dG:e1=0
n=e1
y=e1
goto n
x:kT= *_i32(a,uint32(l0)+32)
kU= *_i32(a,uint32(l0)+36)
if uint32(kT)<=uint32(kU+5){goto dM
}
e8=32
dN:ay=e8
az=d+1
Q:fg= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=fg+1
*_u8(a,uint32(fg))=uint8(ay)
fh=az
dO:fi=1
k3= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=k3+fi
z=fi
t=fh
goto o
dB:kN= *_i32(a,uint32(l0)+32)
e3= *_i32(a,uint32(l0)+36)
if uint32(kN)<=uint32(e3+5){goto dP
}
bs=e3
dQ:e4=1
*_i32(a,uint32(l0)+36)=bs+e4
kR=92
*_u8(a,uint32(bs))=uint8(kR)
kS= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=kS+e4
goto dC
dP:kO=Fn14424(m,l0)
a=m.M
kP=m.ExcPending
if kP!=0{goto a
}
if kO==0{h=e2
goto c
}
kQ= *_i32(a,uint32(l0)+36)
bs=kQ
goto dQ
dD:bt=e5&255
if bt&224==192{goto dR
}
if bt&240==224{goto dS
}
if bt&248==240{goto dT
}
e6=0
dU:e7=e6
goto dE
dR:z=aw
t=d+2
goto o
dS:z=aw
t=d+3
goto o
dT:e6=4
goto dU
dV:if ax&224==192{goto dW
}
if ax&240==224{goto dX
}
if ax&248!=240{fh=d
goto dO
}
fd= *_i32(a,uint32(l0)+36)
bu=1
*_i32(a,uint32(l0)+36)=fd+bu
*_u8(a,uint32(fd))=uint8(O)
k0=int32(*_u8(a,uint32(d)+1))
fe= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=fe+bu
*_u8(a,uint32(fe))=uint8(k0)
k1=int32(*_u8(a,uint32(d)+2))
ff= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=ff+bu
*_u8(a,uint32(ff))=uint8(k1)
k2=int32(*_u8(a,uint32(d)+3))
ay=k2
az=d+4
goto Q
dM:kV=Fn14424(m,l0)
a=m.M
kW=m.ExcPending
if kW!=0{goto a
}
if kV==0{goto b
}
ax=int32(*_u8(a,uint32(d)))
O=base.I32_extend8_s(ax)
if O<0{goto dV
}
e8=O
goto dN
dW:e9= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=e9+1
*_u8(a,uint32(e9))=uint8(O)
kX=int32(*_u8(a,uint32(d)+1))
ay=kX
az=d+2
goto Q
dX:fa= *_i32(a,uint32(l0)+36)
fb=1
*_i32(a,uint32(l0)+36)=fa+fb
*_u8(a,uint32(fa))=uint8(O)
kY=int32(*_u8(a,uint32(d)+1))
fc= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=fc+fb
*_u8(a,uint32(fc))=uint8(kY)
kZ=int32(*_u8(a,uint32(d)+2))
ay=kZ
az=d+3
goto Q
dv:k6=Fn14424(m,l0)
a=m.M
k7=m.ExcPending
if k7!=0{goto a
}
if k6==0{goto b
}
k8=int32(*_u8(a,uint32(d)))
s=k8
goto dw
dx:fj= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=fj+1
*_u8(a,uint32(fj))=uint8(s)
k9=int32(*_u8(a,uint32(d)+1))
aA=k9
aB=d+2
goto P
dy:fk= *_i32(a,uint32(l0)+36)
fl=1
*_i32(a,uint32(l0)+36)=fk+fl
*_u8(a,uint32(fk))=uint8(s)
la=int32(*_u8(a,uint32(d)+1))
fm= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=fm+fl
*_u8(a,uint32(fm))=uint8(la)
lb=int32(*_u8(a,uint32(d)+2))
aA=lb
aB=d+3
goto P
dm:lk=Fn14424(m,l0)
a=m.M
ll=m.ExcPending
if ll!=0{goto a
}
if lk==0{goto b
}
lm= *_i32(a,uint32(l0)+36)
bz=lm
goto dn
aw:if uint32(n)<=255{goto dY
}
bQ= *_i32(a,uint32(l0)+36)
f1=bQ+5
f2= *_i32(a,uint32(l0)+32)
if uint32(n)<=65535{goto dZ
}
if uint32(f2)<=uint32(f1){goto d0
}
bS=bQ
d1: *_i32(a,uint32(l0)+36)=bS+1
m9=85
*_u8(a,uint32(bS))=uint8(m9)
bT=28
ay:na= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=na+1
aC=bT
d2:nb= *_i32(a,uint32(l0)+32)
f3= *_i32(a,uint32(l0)+36)
if uint32(nb)<=uint32(f3+5){goto d3
}
bU=f3
d4: *_i32(a,uint32(l0)+36)=bU+1
f4=int32(uint32(n)>>(uint(aC)%32))&15
if uint32(f4)<10{goto d5
}
f5=55
d6:nf=f5+f4
*_u8(a,uint32(bU))=uint8(nf)
ng= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=ng+1
if 3<aC{aC=aC-4
goto d2
}
z=0
t=k
goto o
dq:mR= *_i32(a,uint32(l0)+32)
fY= *_i32(a,uint32(l0)+36)
if uint32(mR)<=uint32(fY+5){goto d7
}
bO=fY
d8:fZ=1
*_i32(a,uint32(l0)+36)=bO+fZ
mV=80
*_u8(a,uint32(bO))=uint8(mV)
mW= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=mW+fZ
l=k
goto e
dp:mL= *_i32(a,uint32(l0)+32)
fW= *_i32(a,uint32(l0)+36)
if uint32(mL)<=uint32(fW+5){goto d9
}
bN=fW
ea:fX=1
*_i32(a,uint32(l0)+36)=bN+fX
mP=76
*_u8(a,uint32(bN))=uint8(mP)
mQ= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=mQ+fX
l=k
goto e
dr:mF= *_i32(a,uint32(l0)+32)
fU= *_i32(a,uint32(l0)+36)
if uint32(mF)<=uint32(fU+5){goto eb
}
bM=fU
ec:fV=1
*_i32(a,uint32(l0)+36)=bM+fV
mJ=78
*_u8(a,uint32(bM))=uint8(mJ)
mK= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=mK+fV
l=k
goto e
ed:mz= *_i32(a,uint32(l0)+32)
fS= *_i32(a,uint32(l0)+36)
if uint32(mz)<=uint32(fS+5){goto ee
}
bL=fS
ef:fT=1
*_i32(a,uint32(l0)+36)=bL+fT
mD=92
*_u8(a,uint32(bL))=uint8(mD)
mE= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=mE+fT
l=k
goto e
eg:mt= *_i32(a,uint32(l0)+32)
fQ= *_i32(a,uint32(l0)+36)
if uint32(mt)<=uint32(fQ+5){goto eh
}
bK=fQ
ei:fR=1
*_i32(a,uint32(l0)+36)=bK+fR
mx=34
*_u8(a,uint32(bK))=uint8(mx)
my= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=my+fR
l=k
goto e
ej:mn= *_i32(a,uint32(l0)+32)
fO= *_i32(a,uint32(l0)+36)
if uint32(mn)<=uint32(fO+5){goto ek
}
bJ=fO
el:fP=1
*_i32(a,uint32(l0)+36)=bJ+fP
mr=101
*_u8(a,uint32(bJ))=uint8(mr)
ms= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=ms+fP
l=k
goto e
em:mh= *_i32(a,uint32(l0)+32)
fM= *_i32(a,uint32(l0)+36)
if uint32(mh)<=uint32(fM+5){goto en
}
bI=fM
eo:fN=1
*_i32(a,uint32(l0)+36)=bI+fN
ml=114
*_u8(a,uint32(bI))=uint8(ml)
mm= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=mm+fN
l=k
goto e
ep:mb= *_i32(a,uint32(l0)+32)
fK= *_i32(a,uint32(l0)+36)
if uint32(mb)<=uint32(fK+5){goto eq
}
bH=fK
er:fL=1
*_i32(a,uint32(l0)+36)=bH+fL
mf=102
*_u8(a,uint32(bH))=uint8(mf)
mg= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=mg+fL
l=k
goto e
es:lZ= *_i32(a,uint32(l0)+32)
fI= *_i32(a,uint32(l0)+36)
if uint32(lZ)<=uint32(fI+5){goto et
}
bG=fI
eu:fJ=1
*_i32(a,uint32(l0)+36)=bG+fJ
l9=118
*_u8(a,uint32(bG))=uint8(l9)
ma= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=ma+fJ
l=k
goto e
ev:lT= *_i32(a,uint32(l0)+32)
fG= *_i32(a,uint32(l0)+36)
if uint32(lT)<=uint32(fG+5){goto ew
}
bF=fG
ex:fH=1
*_i32(a,uint32(l0)+36)=bF+fH
lX=110
*_u8(a,uint32(bF))=uint8(lX)
lY= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=lY+fH
l=k
goto e
ey:lN= *_i32(a,uint32(l0)+32)
fE= *_i32(a,uint32(l0)+36)
if uint32(lN)<=uint32(fE+5){goto ez
}
bE=fE
eA:fF=1
*_i32(a,uint32(l0)+36)=bE+fF
lR=116
*_u8(a,uint32(bE))=uint8(lR)
lS= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=lS+fF
l=k
goto e
eB:lH= *_i32(a,uint32(l0)+32)
fC= *_i32(a,uint32(l0)+36)
if uint32(lH)<=uint32(fC+5){goto eC
}
bD=fC
eD:fD=1
*_i32(a,uint32(l0)+36)=bD+fD
lL=98
*_u8(a,uint32(bD))=uint8(lL)
lM= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=lM+fD
l=k
goto e
eE:lB= *_i32(a,uint32(l0)+32)
fA= *_i32(a,uint32(l0)+36)
if uint32(lB)<=uint32(fA+5){goto eF
}
bC=fA
eG:fB=1
*_i32(a,uint32(l0)+36)=bC+fB
lF=97
*_u8(a,uint32(bC))=uint8(lF)
lG= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=lG+fB
l=k
goto e
eH:lv= *_i32(a,uint32(l0)+32)
fy= *_i32(a,uint32(l0)+36)
if uint32(lv)<=uint32(fy+5){goto eI
}
bB=fy
eJ:fz=1
*_i32(a,uint32(l0)+36)=bB+fz
lz=48
*_u8(a,uint32(bB))=uint8(lz)
lA= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=lA+fz
l=k
goto e
do:switch n{case 0:goto eH
default:goto aw
case 7:goto eE
case 8:goto eB
case 9:goto ey
case 10:goto ev
case 11:goto es
case 12:goto ep
case 13:goto em
case 27:goto ej
case 34:goto eg
case 92:goto ed
}
ds:lq=Fn14424(m,l0)
a=m.M
lr=m.ExcPending
if lr!=0{goto a
}
if lq==0{goto b
}
ls= *_i32(a,uint32(l0)+36)
bA=ls
goto dt
eI:lw=Fn14424(m,l0)
a=m.M
lx=m.ExcPending
if lx!=0{goto a
}
if lw==0{goto b
}
ly= *_i32(a,uint32(l0)+36)
bB=ly
goto eJ
eF:lC=Fn14424(m,l0)
a=m.M
lD=m.ExcPending
if lD!=0{goto a
}
if lC==0{goto b
}
lE= *_i32(a,uint32(l0)+36)
bC=lE
goto eG
eC:lI=Fn14424(m,l0)
a=m.M
lJ=m.ExcPending
if lJ!=0{goto a
}
if lI==0{goto b
}
lK= *_i32(a,uint32(l0)+36)
bD=lK
goto eD
ez:lO=Fn14424(m,l0)
a=m.M
lP=m.ExcPending
if lP!=0{goto a
}
if lO==0{goto b
}
lQ= *_i32(a,uint32(l0)+36)
bE=lQ
goto eA
ew:lU=Fn14424(m,l0)
a=m.M
lV=m.ExcPending
if lV!=0{goto a
}
if lU==0{goto b
}
lW= *_i32(a,uint32(l0)+36)
bF=lW
goto ex
et:l6=Fn14424(m,l0)
a=m.M
l7=m.ExcPending
if l7!=0{goto a
}
if l6==0{goto b
}
l8= *_i32(a,uint32(l0)+36)
bG=l8
goto eu
eq:mc=Fn14424(m,l0)
a=m.M
md=m.ExcPending
if md!=0{goto a
}
if mc==0{goto b
}
me= *_i32(a,uint32(l0)+36)
bH=me
goto er
en:mi=Fn14424(m,l0)
a=m.M
mj=m.ExcPending
if mj!=0{goto a
}
if mi==0{goto b
}
mk= *_i32(a,uint32(l0)+36)
bI=mk
goto eo
ek:mo=Fn14424(m,l0)
a=m.M
mp=m.ExcPending
if mp!=0{goto a
}
if mo==0{goto b
}
mq= *_i32(a,uint32(l0)+36)
bJ=mq
goto el
eh:mu=Fn14424(m,l0)
a=m.M
mv=m.ExcPending
if mv!=0{goto a
}
if mu==0{goto b
}
mw= *_i32(a,uint32(l0)+36)
bK=mw
goto ei
ee:mA=Fn14424(m,l0)
a=m.M
mB=m.ExcPending
if mB!=0{goto a
}
if mA==0{goto b
}
mC= *_i32(a,uint32(l0)+36)
bL=mC
goto ef
eb:mG=Fn14424(m,l0)
a=m.M
mH=m.ExcPending
if mH!=0{goto a
}
if mG==0{goto b
}
mI= *_i32(a,uint32(l0)+36)
bM=mI
goto ec
d9:mM=Fn14424(m,l0)
a=m.M
mN=m.ExcPending
if mN!=0{goto a
}
if mM==0{goto b
}
mO= *_i32(a,uint32(l0)+36)
bN=mO
goto ea
d7:mS=Fn14424(m,l0)
a=m.M
mT=m.ExcPending
if mT!=0{goto a
}
if mS==0{goto b
}
mU= *_i32(a,uint32(l0)+36)
bO=mU
goto d8
dY:mX= *_i32(a,uint32(l0)+32)
f0= *_i32(a,uint32(l0)+36)
if uint32(mX)<=uint32(f0+5){goto eK
}
bP=f0
eL: *_i32(a,uint32(l0)+36)=bP+1
m1=120
*_u8(a,uint32(bP))=uint8(m1)
bT=4
goto ay
eK:mY=Fn14424(m,l0)
a=m.M
mZ=m.ExcPending
if mZ!=0{goto a
}
if mY==0{goto b
}
m0= *_i32(a,uint32(l0)+36)
bP=m0
goto eL
dZ:if uint32(f2)<=uint32(f1){goto eM
}
bR=bQ
eN: *_i32(a,uint32(l0)+36)=bR+1
m5=117
*_u8(a,uint32(bR))=uint8(m5)
bT=12
goto ay
eM:m2=Fn14424(m,l0)
a=m.M
m3=m.ExcPending
if m3!=0{goto a
}
if m2==0{goto b
}
m4= *_i32(a,uint32(l0)+36)
bR=m4
goto eN
d0:m6=Fn14424(m,l0)
a=m.M
m7=m.ExcPending
if m7!=0{goto a
}
if m6==0{goto b
}
m8= *_i32(a,uint32(l0)+36)
bS=m8
goto d1
d3:nc=Fn14424(m,l0)
a=m.M
nd=m.ExcPending
if nd!=0{goto a
}
if nc==0{goto b
}
ne= *_i32(a,uint32(l0)+36)
bU=ne
goto d4
d5:f5=48
goto d6
az:ol=Fn14392(m,l0)
a=m.M
om=m.ExcPending
if om!=0{goto a
}
if ol==0{goto b
}
goto z
eO:if Q==0{goto z
}
goto az
aA:if b9!=aE{b=b9
bW=1
goto A
}
goto eO
R:if uint32(b6)<=uint32(b5+5){goto eP
}
eQ:U=int32(*_u8(a,uint32(b)))
if U==10{goto eR
}
V=base.I32_extend8_s(U)
if 0<=V{aM=V
aN=b+1
goto S
}
if U&224==192{goto eS
}
if U&240==224{goto eT
}
if U&248!=240{gP=b
goto eU
}
gL= *_i32(a,uint32(l0)+36)
b7=1
*_i32(a,uint32(l0)+36)=gL+b7
*_u8(a,uint32(gL))=uint8(V)
oh=int32(*_u8(a,uint32(b)+1))
gM= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gM+b7
*_u8(a,uint32(gM))=uint8(oh)
oi=int32(*_u8(a,uint32(b)+2))
gN= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gN+b7
*_u8(a,uint32(gN))=uint8(oi)
oj=int32(*_u8(a,uint32(b)+3))
aM=oj
aN=b+4
S:gO= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gO+1
*_u8(a,uint32(gO))=uint8(aM)
gP=aN
eU: *_i32(a,uint32(l0)+168)=0
ok= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(l0)+164)=ok+1
b8=gP
eV:gQ=1
*_i32(a,uint32(l0)+176)=gQ
if b8!=aE{b=b8
Q=gQ
goto A
}
goto az
B:n3= *_i32(a,uint32(l0)+32)
n4= *_i32(a,uint32(l0)+36)
b5=n4
b6=n3
goto R
aM:nJ=int32(*_u8(a,uint32(b)+1))
if nJ==133{goto B
}
goto q
aK:bZ= *_i32(a,uint32(l0)+32)
b0= *_i32(a,uint32(l0)+36)
if Q!=0{b5=b0
b6=bZ
goto R
}
if R!=10{b5=b0
b6=bZ
goto R
}
if uint32(bZ)<=uint32(b0+5){goto eW
}
eX:nG= *_i32(a,uint32(l0)+80)
switch nG-1{case 0:gn=13
goto aB
case 1:goto aC
case 2:goto eY
default:}
eZ: *_i32(a,uint32(l0)+168)=0
nI= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(l0)+164)=nI+1
goto B
aL:if bW&1!=0{goto p
}
if b==bV{goto p
}
no= *_i32(a,uint32(l0)+168)
np= *_i32(a,uint32(l0)+72)
if no<=np{goto p
}
if b==aE-1{goto p
}
nq=int32(*_u8(a,uint32(b)+1))
if nq==32{goto p
}
nr=Fn14392(m,l0)
a=m.M
ns=m.ExcPending
if ns!=0{goto a
}
if nr==0{goto b
}
ga=int32(*_i8(a,uint32(b)))
if 0<=ga{aF=1
goto T
}
bX=ga&255
if bX&224==192{aF=2
goto T
}
if bX&240==224{aF=3
goto T
}
if bX&248==240{goto e0
}
gb=0
e1:aF=gb
T:b9=aF+b
goto aA
p:nt= *_i32(a,uint32(l0)+32)
nu= *_i32(a,uint32(l0)+36)
if uint32(nt)<=uint32(nu+5){goto e2
}
gc=32
e3:aH=gc
aI=b+1
U:gk= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gk+1
*_u8(a,uint32(gk))=uint8(aH)
gl=aI
e4:nD= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=nD+1
b9=gl
goto aA
e0:gb=4
goto e1
e5:if aG&224==192{goto e6
}
if aG&240==224{goto e7
}
if aG&248!=240{gl=b
goto e4
}
gh= *_i32(a,uint32(l0)+36)
bY=1
*_i32(a,uint32(l0)+36)=gh+bY
*_u8(a,uint32(gh))=uint8(S)
nA=int32(*_u8(a,uint32(b)+1))
gi= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gi+bY
*_u8(a,uint32(gi))=uint8(nA)
nB=int32(*_u8(a,uint32(b)+2))
gj= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gj+bY
*_u8(a,uint32(gj))=uint8(nB)
nC=int32(*_u8(a,uint32(b)+3))
aH=nC
aI=b+4
goto U
e2:nv=Fn14424(m,l0)
a=m.M
nw=m.ExcPending
if nw!=0{goto a
}
if nv==0{goto b
}
aG=int32(*_u8(a,uint32(b)))
S=base.I32_extend8_s(aG)
if S<0{goto e5
}
gc=S
goto e3
e6:gd= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gd+1
*_u8(a,uint32(gd))=uint8(S)
nx=int32(*_u8(a,uint32(b)+1))
aH=nx
aI=b+2
goto U
e7:ge= *_i32(a,uint32(l0)+36)
gf=1
*_i32(a,uint32(l0)+36)=ge+gf
*_u8(a,uint32(ge))=uint8(S)
ny=int32(*_u8(a,uint32(b)+1))
gg= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gg+gf
*_u8(a,uint32(gg))=uint8(ny)
nz=int32(*_u8(a,uint32(b)+2))
aH=nz
aI=b+3
goto U
eW:nE=Fn14424(m,l0)
a=m.M
nF=m.ExcPending
if nF!=0{goto a
}
if nE==0{goto b
}
goto eX
aB:gp= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gp+1
*_u8(a,uint32(gp))=uint8(gn)
goto eZ
aC:gn=10
goto aB
eY:gm= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gm+1
nH=13
*_u8(a,uint32(gm))=uint8(nH)
goto aC
aN:nK=Fn14392(m,l0)
a=m.M
nL=m.ExcPending
if nL!=0{goto a
}
if nK==0{goto b
}
nM=int32(*_u8(a,uint32(b)))
gq=nM
goto aO
aP:if uint32(gr)<=uint32(b1+5){goto e8
}
b2=b1
e9:gs=1
*_i32(a,uint32(l0)+36)=b2+gs
nQ=39
*_u8(a,uint32(b2))=uint8(nQ)
nR= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=nR+gs
nS= *_i32(a,uint32(l0)+36)
nT= *_i32(a,uint32(l0)+32)
gt=nT
gu=nS
goto aQ
e8:nN=Fn14424(m,l0)
a=m.M
nO=m.ExcPending
if nO!=0{goto a
}
if nN==0{goto b
}
nP= *_i32(a,uint32(l0)+36)
b2=nP
goto e9
aR:nU=Fn14424(m,l0)
a=m.M
nV=m.ExcPending
if nV!=0{goto a
}
if nU==0{goto b
}
goto aS
aT:gv= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gv+1
*_u8(a,uint32(gv))=uint8(T)
nW=int32(*_u8(a,uint32(b)+1))
aK=nW
aL=b+2
goto C
aU:gw= *_i32(a,uint32(l0)+36)
gx=1
*_i32(a,uint32(l0)+36)=gw+gx
*_u8(a,uint32(gw))=uint8(T)
nX=int32(*_u8(a,uint32(b)+1))
gy= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gy+gx
*_u8(a,uint32(gy))=uint8(nX)
nY=int32(*_u8(a,uint32(b)+2))
aK=nY
aL=b+3
goto C
eP:n5=Fn14424(m,l0)
a=m.M
n6=m.ExcPending
if n6!=0{goto a
}
if n5==0{goto b
}
goto eQ
eR:n7= *_i32(a,uint32(l0)+32)
n8= *_i32(a,uint32(l0)+36)
if uint32(n7)<=uint32(n8+5){goto fa
}
fb:ob= *_i32(a,uint32(l0)+80)
switch ob-1{case 0:gF=13
goto aD
case 1:goto aE
case 2:goto fc
default:}
fd: *_i32(a,uint32(l0)+168)=0
od= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(l0)+164)=od+1
fe:b8=b+1
goto eV
fa:n9=Fn14424(m,l0)
a=m.M
oa=m.ExcPending
if oa!=0{goto a
}
if n9==0{goto fe
}
goto fb
aD:gG= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gG+1
*_u8(a,uint32(gG))=uint8(gF)
goto fd
aE:gF=10
goto aD
fc:gE= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gE+1
oc=13
*_u8(a,uint32(gE))=uint8(oc)
goto aE
eS:gH= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gH+1
*_u8(a,uint32(gH))=uint8(V)
oe=int32(*_u8(a,uint32(b)+1))
aM=oe
aN=b+2
goto S
eT:gI= *_i32(a,uint32(l0)+36)
gJ=1
*_i32(a,uint32(l0)+36)=gI+gJ
*_u8(a,uint32(gI))=uint8(V)
of=int32(*_u8(a,uint32(b)+1))
gK= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=gK+gJ
*_u8(a,uint32(gK))=uint8(of)
og=int32(*_u8(a,uint32(b)+2))
aM=og
aN=b+3
goto S
}
func Fn23306(m*base.Module,l0 int32)int32{a:=m.M
var ki,ao,kj,e,b,c,g,l,r,n,o,p,s,kk,kl,km int32
var kn,fp,ko,kp,kq,fq,fr,kr,fs,aM,ks,kt,ku,ft,cY,cZ int32
var ap,aN,kv,kw,kx,ky,kz,kA,fu,kB,kC,kD,kE,kF,kG,bq int32
var kH,kI,kJ,W,kK,kL,kM,kN,kO,br,fv,aO,kP,bs,kQ,kR int32
var kS,kT,fw,fx,kU,fy,fz,kV,kW,kX,fA,bt,aP,aq,kY,kZ int32
var fB,c0,aQ,k0,k1,k2,k3,c1,k4,k5,c2,c3,fC,k6,k7,k8 int32
var k9,c4,fD,fE,fF,la,c5,lb,lc,fG,ld,fH,fI,ar,d,as int32
var aR,le,lf,lg,lh,li,lj,fJ,lk,ll,lm,ln,lo,lp,bu,lq int32
var fK,lr,ls,lt,fL,lu,lv,lw,fM,lx,bv,fN,fO,ly,fP,lz int32
var lA,lB,f,bw,aS,at,lC,lD,fQ,aT,au,lE,lF,fR,lG,lH int32
var aU,lI,c6,fS,lJ,lK,fT,lL,lM,lN,bx,lO,aV,lP,by,lQ int32
var lR,lS,lT,lU,lV,lW,lX,lY,lZ,l1,l2,l3,l4,l5,l6,l7 int32
var fU,fV,l8,l9,fW,bz,fX,fY,fZ,ma,f0,bA,f1,f2,f3,f4 int32
var f5,mb,mc,md,me,c7,mf,mg,c8,f6,aW,mh,bB,mi,mj,mk int32
var ml,mm,av,mn,bC,mo,mp,f7,mq,mr,ms,mt,c9,mu,bD,mv int32
var mw,mx,my,mz,mA,mB,da,mC,B,mD,db,bE,f8,f9,ga,dc int32
var gb,dd,t,aX,gc,mE,mF,mG,gd,mH,mI,de,y,df,dg,dh int32
var ge,gf,G,bF,di,gg,dj,gh,dk,mJ,dl,mK,bG,mL,dm,mM int32
var gi,gj,gk,mN,dn,do,mO,mP,mQ,mR,gl,gm,mS,mT,mU,gn int32
var gp,mV,mW,aw,dp,mX,aY,mY,gq,mZ,m0,m1,gr,m2,m3,m4 int32
var m5,dq,gs,gt,m6,gu,dr,H,m7,aZ,gv,ad,gw,ds,bH,I int32
var dt,a0,ae,a1,bI,z,af,m8,m9,na,gx,nb,nc,bJ,gy,nd int32
var gz,bK,bL,a2,gA,ne,gB,gC,ax,bM,gD,nf,ng,du,gE,nh int32
var gF,ni,dv,gG,bN,dw,gH,nj,nk,dx,a3,dy,gI,gJ,bO,gK int32
var bP,bQ,nl,gL,nm,nn,no,dz,gM,gN,dA,gO,gP,dB,dC,gQ int32
var np,gR,gS,dD,dE,bR,nq,nr,gT,bS,dF,gU,gV,ns,nt,dG int32
var gW,ag,a4,gX,gY,dH,nu,gZ,nv,g0,dI,nw,dJ,nx,ny,g1 int32
var g2,g3,nz,nA,dK,g4,dL,dM,nB,a5,g5,bT,bU,g6,g7,g8 int32
var bV,bW,ah,nC,nD,dN,g9,ha,hb,nE,hc,hd,nF,he,nG,dO int32
var hf,hg,nH,nI,nJ,nK,hh,hi,nL,hj,hk,J,Z,dP,bX,ay int32
var dQ,nM,hl,hm,hn,ho,hp,dR,dS,dT,hq,nN,dU,bY,hr,bZ int32
var hs,nO,nP,ht,hu,dV,hv,nQ,nR,hw,dW,nS,b0,dX,b1,hx int32
var b2,hy,b3,hz,nT,nU,hA,hB,dY,a6,hC,nV,nW,hD,dZ,nX int32
var nY,hE,hF,nZ,hG,v,a7,az,hH,hI,hJ,hK,n0,hL,hM,hN int32
var hO,n1,hP,d0,hQ,n2,n3,n4,hR,b4,d1,b5,b6,b7,hS,hT int32
var n5,n6,d2,hU,hV,d3,hW,hX,hY,hZ,n7,h0,h1,n8,n9,b8 int32
var h2,h3,d4,h4,b9,ai,ca,d5,cb,h5,aA,a8,oa,ob,oc,od int32
var oe,of,h6,og,oh,oi,oj,ok,ol,aa,om,on,h7,h8,oo,op int32
var h9,d6,oq,u,cc,a9,aB,or,os,ia,ba,ib,ot,ou,ov,ow int32
var d7,ox,oy,d8,ic,id,oz,oA,oB,oC,oD,oE,ie,d9,ig,ih int32
var ii,cd,ij,ce,cf,oF,oG,ea,oH,oI,ik,oJ,oK,il,oL,oM int32
var eb,im,in,ec,ed,io,oN,oO,ip,iq,ir,X,cg,aj,is,bb int32
var oP,ch,oQ,it,iu,ee,iv,ef,ci,cj,bc,iw,oR,ck,oS,cl int32
var oT,bd,oU,ix,iy,eg,iz,eh,ei,oV,cm,oW,iA,iB,oX,oY int32
var oZ,o0,iC,o1,iD,o2,i,ej,cn,ek,iE,el,iF,o3,iG,o4 int32
var o5,o6,o7,co,o8,o9,cp,cq,iH,Y,iI,em,cr,en,pa,eo int32
var iJ,ep,iK,eq,pb,pc,iL,cs,be,iM,ct,pd,er,iN,ak,es int32
var pe,pf,pg,ph,et,iO,pi,pj,pk,iP,pl,pm,iQ,pn,po,iR int32
var pp,eu,ev,bf,iS,ew,iT,pq,iU,cu,ex,al,iV,iW,aC,iX int32
var iY,ey,bg,pr,ps,pt,iZ,pu,pv,pw,C,i0,px,py,pz,bh int32
var bi,ez,cv,pA,eA,eB,pB,pC,i1,i2,aD,eC,cw,i3,pD,i4 int32
var i5,pE,pF,pG,i6,cx,i7,i8,eD,eE,i9,pH,eF,ja,eG,ab int32
var pI,pJ,pK,pL,pM,pN,pO,pP,jb,jc,eH,pQ,pR,pS,eI,cy int32
var aE,aF,cz,eJ,pT,jd,je,pU,jf,pV,jg,jh,pW,ji,jj,jk int32
var aG,eK,pX,aH,jl,aI,jm,pY,jn,pZ,p0,jo,jp,p1,p2,jq int32
var p3,jr,w,x,ac,js,h,p4,p5,eL,p6,bj,eM,p7,jt,ju int32
var eN,cA,jv,eO,p8,p9,cB,bk,qa,qb,eP,qc,jw,cC,eQ,jx int32
var qd,qe,eR,jy,aJ,eS,eT,jz,qf,cD,bl,qg,eU,jA,qh,qi int32
var qj,qk,ql,qm,cE,cF,jB,cG,qn,qo,qp,qq,eV,qr,qs,qt int32
var jC,qu,jD,qv,qw,qx,qy,qz,jE,jF,eW,jG,bm,cH,jH,qA int32
var qB,qC,qD,qE,jI,qF,qG,qH,qI,qJ,jJ,jK,jL,qK,qL,qM int32
var jM,qN,aK,qO,qP,qQ,qR,qS,jN,qT,qU,qV,qW,cI,qX,eX int32
var jO,jP,qY,eY,jQ,qZ,q0,jR,q1,am,jS,eZ,e0,jT,e1,q2 int32
var q3,q4,q5,e2,jU,jV,jW,q6,jX,e3,jY,e4,jZ,j,k,e5 int32
var q7,q8,q9,ra,rb,rc,rd,re,rf,rg,cJ,cK,aL,cL,cM,cN int32
var cO,cP,cQ,cR,cS,cT,cU,e6,j0,j1,bn,rh,cV,ri,rj,rk int32
var j2,e7,j3,j4,bo,rl,cW,rm,rn,ro,j5,e8,e9,fa,fb,K int32
var fc,fd,fe,ff,fg,fh,fi,rp,rq,rr,rs,rt,ru,j6,rv,rw int32
var j7,rx,ry,rz,rA,rB,rC,rD,rE,rF,rG,rH,rI,rJ,rK,rL int32
var rM,D,L,N,E,O,P,F,Q,R,S,T,rN,bp,rO,cX int32
var rP,rQ,rR,rS,j8,rT,fj,fk,fl,fm,fn,j9,ka,kb,kc,kd int32
var ke,U,V,q,rU,rV,rW,rX,rY,rZ,kf,r0,r1,kg,r2,r3 int32
var r4,r5,r6,r7,r8,r9,sa,sb,sc,sd,se,sf,sg,sh int32
var an,A,fo,kh int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=k4,mp,ms,mA,n3,ox,oQ,oT,oU,qi,rb,rd,rr,rt,rv,rB
_,_,_,_,_,_,_,_=rH,rJ,rW,rY,r0,r6,sc,se
ki=m.G0
ao=ki-464
m.G0=ao
kj= *_i32(a,uint32(l0)+116)
e=l0
b=ao
c=kj
g=0
l=ao+264
r=l0+120
n=ao+404
o=ao+316
p=ao+240
s=l0+72
aj:kk= *_i32(a,uint32(c)+20)
if 0<=kk{goto q
}
kl=Fn23301(m,c)
a=m.M
km=m.ExcPending
if km!=0{goto a
}
if kl==0{goto q
}
U=0
V=b
q=g
c:if q==0{goto r
}
rU= *(*int32)(unsafe.Add(a,_consts[21]))
if uint32(q)<uint32(rU){goto s
}
rV= *(*int32)(unsafe.Add(a,_consts[22]))
if uint32(rV)<=uint32(q){goto s
}
rW=28167304
rX= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(q))=rX
*(*int32)(unsafe.Add(a,_consts[23]))=q
rY=28166852
rZ= *(*int32)(unsafe.Add(a,_consts[24]))
kf=1
*(*int32)(unsafe.Add(a,_consts[24]))=rZ-kf
r0=28167308
r1= *(*int32)(unsafe.Add(a,_consts[25]))
kg=r1+kf
*(*int32)(unsafe.Add(a,_consts[25]))=kg
r2= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[27]))=base.B2i32(kg<r2)
r:m.G0=V+464
return U
q:kn=int32(*_u8(a,uint32(c)+12))
if kn==0{goto ak
}
fr=int32(*_u8(a,uint32(e)+68))
if fr!=0{c5=fr
goto t
}
kr= *_i32(a,uint32(e)+20)
fs= *_i32(a,uint32(kr)+8)
if fs!=0{goto al
}
am:cY=0
*_i32(a,uint32(b)+200)=cY
*_i32(a,uint32(b)+416)=cY
cZ= *_i32(a,uint32(c)+52)
ap= *_i32(a,uint32(c)+72)
aN= *_i32(a,uint32(ap)+20)
kv=int32(*_u8(a,uint32(ap)+28))
if kv&4==cY{goto u
}
kw= *_i32(a,uint32(aN)+28)
kx= *_i32(a,uint32(ap)+24)
if uint32(kw)<uint32(kx){goto u
}
ky= *_i32(a,uint32(aN)+104)
if ky==0{goto an
}
kz=Fn22942(m,ap)
a=m.M
kA=m.ExcPending
if kA!=0{goto a
}
bq=kz
v:if bq!=0{fE=bq
goto w
}
an:kH= *_i32(a,uint32(c)+4)
kI=Fn23211(m,cZ,b+200,b+416,kH,0)
a=m.M
kJ=m.ExcPending
if kJ!=0{goto a
}
*_i32(a,uint32(b)+224)=kI
W= *_i32(a,uint32(b)+200)
Fn23328(m,c,W,b+224)
a=m.M
kK=m.ExcPending
if kK!=0{goto a
}
kL=int32(*_u8(a,uint32(cZ)+17))
if kL!=0{goto ao
}
ap:br= *_i32(a,uint32(b)+224)
if br!=0{goto aq
}
kT=int32(*_u8(a,uint32(c)+12))
fw=kT<<1
if fw!=0{goto ar
}
as:kU=int32(*_u8(a,uint32(c)+12))
fy=kU<<2
if fy!=0{goto at
}
au:kV=int32(*_u8(a,uint32(c)+12))
*_u8(a,uint32(W)+12)=uint8(kV)
kW= *_i32(a,uint32(W)+56)
kX=int32(*_u8(a,uint32(kW)))
fA=kX&247
bt=int32(*_u8(a,uint32(c)+9))
aP= *_i32(a,uint32(c)+56)
aq= *_i32(a,uint32(c)+52)
kY=int32(*_u8(a,uint32(aq)+24))
if kY&12==0{goto x
}
kZ= *_i32(a,uint32(aq)+40)
fB=kZ-bt
if fB==0{goto x
}
base.MemoryFill(m,bt+aP,int32(0),fB)
x:c0=0
aQ=bt+aP
*_u8(a,uint32(aQ)+7)=uint8(c0)
*_i32(a,uint32(aQ)+1)=c0
*_u8(a,uint32(aQ))=uint8(fA)
k0= *_i32(a,uint32(aq)+40)
k1=int32(uint32(k0)>>8)
*_u8(a,uint32(aQ)+5)=uint8(k1)
k2= *_i32(a,uint32(aq)+40)
*_u8(a,uint32(aQ)+6)=uint8(k2)
k3= *_i32(a,uint32(aq)+40)
c1=bt+12
*_i32(a,uint32(c)+20)=(k3-c1)&65535
k4=Fn23198(m,c,fA)
a=m.M
k5=m.ExcPending
if k5!=0{goto a
}
*_u16(a,uint32(c)+18)=uint16(c1)
*_i32(a,uint32(c)+64)=c1+aP
c2=0
*_u8(a,uint32(c)+12)=uint8(c2)
*_u16(a,uint32(c)+24)=uint16(c2)
c3=1
*_u8(a,uint32(c))=uint8(c3)
fC= *_i32(a,uint32(aq)+36)
*_i32(a,uint32(c)+60)=aP+fC
k6=int32(*_u8(a,uint32(c)+10))
*_i32(a,uint32(c)+68)=aP+k6
k7=fC-c3
*_u16(a,uint32(c)+26)=uint16(k7)
k8= *_i32(a,uint32(c)+56)
k9=int32(*_u8(a,uint32(c)+9))
c4= *_i32(a,uint32(b)+416)
fD=8
*_i32(a,uint32(k8+k9)+8)=int32(uint32((c4^base.I32_rotr(c4,int32(16)))&-16711936)>>(uint(fD)%32))^base.I32_rotr(c4,fD)
*_i32(a,uint32(e)+124)=W
*_i32(a,uint32(e)+120)=c
*_i32(a,uint32(e)+70)=c2
*_u8(a,uint32(e)+68)=uint8(c3)
fj=e
fk=W
fl=c0
fm=b
fn=g
j9=l
ka=r
kb=n
kc=o
kd=p
ke=s
av: *_i32(a,uint32(fj)+116)=fk
if fl==0{e=fj
b=fm
c=fk
g=fn
l=j9
r=ka
n=kb
o=kc
p=kd
s=ke
goto aj
}
U=fl
V=fm
q=fn
goto c
a:return 0
t:lb= *_i32(a,uint32(c)+72)
lc= *_i32(a,uint32(lb)+32)
if 2<=lc{goto aw
}
fH=1
fI=base.I32_extend8_s(c5)-fH
ar=int32(*_u16(a,uint32(s+fI<<(uint(fH)%32))))
d= *_i32(a,uint32(r+fI<<2))
as= *_i32(a,uint32(d)+72)
aR= *_i32(a,uint32(as)+20)
le=int32(*_u8(a,uint32(as)+28))
if le&4==0{goto y
}
lf= *_i32(a,uint32(aR)+28)
lg= *_i32(a,uint32(as)+24)
if uint32(lf)<uint32(lg){goto y
}
lh= *_i32(a,uint32(aR)+104)
if lh==0{goto ax
}
li=Fn22942(m,as)
a=m.M
lj=m.ExcPending
if lj!=0{goto a
}
bu=li
z:if bu!=0{D=e
L=bu
N=b
E=c
O=g
P=l
F=r
Q=n
R=o
S=p
T=s
goto d
}
ax:lq= *_i32(a,uint32(d)+20)
if lq<0{goto ay
}
az:ls=int32(*_u8(a,uint32(c)+2))
if ls==0{goto e
}
lt=int32(*_u8(a,uint32(c)+12))
if lt!=1{goto e
}
fL=int32(*_u16(a,uint32(c)+28))
lu=int32(*_u16(a,uint32(c)+24))
if fL!=lu{goto e
}
lv= *_i32(a,uint32(d)+4)
if lv==1{goto e
}
lw=int32(*_u16(a,uint32(d)+24))
if lw!=ar{goto e
}
if fL==0{goto aA
}
bv= *_i32(a,uint32(c)+52)
fN=0
fO=Fn23211(m,bv,b+200,b+384,fN,fN)
a=m.M
ly=m.ExcPending
if ly!=0{goto a
}
if fO!=0{D=e
L=fO
N=b
E=c
O=g
P=l
F=r
Q=n
R=o
S=p
T=s
goto d
}
fP= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+352)=fP
lz= *_i32(a,uint32(c)+76)
lA=m.T0[lz].(func(*base.Module,int32,int32)int32)(m,c,fP)
a=m.M
lB=m.ExcPending
if lB!=0{goto a
}
*_u16(a,uint32(b)+320)=uint16(lA)
f= *_i32(a,uint32(b)+200)
bw=int32(*_u8(a,uint32(f)+9))
aS= *_i32(a,uint32(f)+56)
at= *_i32(a,uint32(f)+52)
lC=int32(*_u8(a,uint32(at)+24))
if lC&12==0{goto A
}
lD= *_i32(a,uint32(at)+40)
fQ=lD-bw
if fQ==0{goto A
}
base.MemoryFill(m,aS+bw,int32(0),fQ)
A:aT=aS+bw
au=0
*_u8(a,uint32(aT)+7)=uint8(au)
*_i32(a,uint32(aT)+1)=au
lE=13
*_u8(a,uint32(aT))=uint8(lE)
lF= *_i32(a,uint32(at)+40)
fR=8
lG=int32(uint32(lF)>>(uint(fR)%32))
*_u8(a,uint32(aT)+5)=uint8(lG)
lH= *_i32(a,uint32(at)+40)
*_u8(a,uint32(aT)+6)=uint8(lH)
*_u8(a,uint32(f)+10)=uint8(au)
aU=1
*_u8(a,uint32(f)+8)=uint8(aU)
*_i32(a,uint32(f)+80)=15571
*_i32(a,uint32(f)+76)=15572
lI=257
*_u16(a,uint32(f)+1)=uint16(lI)
c6=bw+fR
*_u16(a,uint32(f)+18)=uint16(c6)
*_i32(a,uint32(f)+68)=aS
*_i32(a,uint32(f)+64)=aS+c6
fS= *_i32(a,uint32(f)+52)
lJ=int32(*_u8(a,uint32(fS)+21))
*_u8(a,uint32(f)+11)=uint8(lJ)
lK= *_i32(a,uint32(fS)+30)
*_i32(a,uint32(f)+14)=lK
fT= *_i32(a,uint32(at)+36)
*_i32(a,uint32(f)+60)=aS+fT
lL=fT-aU
*_u16(a,uint32(f)+26)=uint16(lL)
*_u8(a,uint32(f)+12)=uint8(au)
*_u16(a,uint32(f)+24)=uint16(au)
lM= *_i32(a,uint32(at)+40)
*_i32(a,uint32(f)+20)=(lM-c6)&65535
*_u8(a,uint32(f))=uint8(aU)
*_i32(a,uint32(b)+224)=aU
*_i32(a,uint32(b)+264)=2
*_i32(a,uint32(b)+284)=2147483647
*_i32(a,uint32(b)+228)=c
lN= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b)+240)=lN
*_i32(a,uint32(b)+232)=b+352
*_i32(a,uint32(b)+236)=b+320
bx=Fn23329(m,b+224,au,aU,f)
a=m.M
lO=m.ExcPending
if lO!=0{goto a
}
*_i32(a,uint32(b)+416)=bx
if bx!=0{goto aB
}
lS= *_i32(a,uint32(bv)+40)
lT=int32(*_u16(a,uint32(f)+18))
lU=int32(*_u16(a,uint32(b)+320))
*_i32(a,uint32(f)+20)=lS-(lT+lU)-2
lV=int32(*_u8(a,uint32(bv)+17))
if lV==0{goto B
}
lW= *_i32(a,uint32(b)+384)
lX= *_i32(a,uint32(d)+4)
Fn23220(m,bv,lW,5,lX,b+416)
a=m.M
lY=m.ExcPending
if lY!=0{goto a
}
lZ=int32(*_u16(a,uint32(b)+320))
l1=int32(*_u16(a,uint32(f)+16))
if uint32(lZ)<=uint32(l1){goto B
}
l2= *_i32(a,uint32(b)+352)
Fn23222(m,f,f,l2,b+416)
a=m.M
l3=m.ExcPending
if l3!=0{goto a
}
B:l4= *_i32(a,uint32(c)+56)
l5=int32(*_u16(a,uint32(c)+26))
l6= *_i32(a,uint32(c)+64)
l7=int32(*_u16(a,uint32(c)+24))
fU=1
fV=l6+l7<<(uint(fU)%32)
l8=int32(*_u8(a,uint32(fV-2)))
l9=int32(*_u8(a,uint32(fV-fU)))
fW=l4+l5&(l8<<8|l9)
bz=0
aC:fX=bz+fW
fY=1
*_i32(a,uint32(b)+352)=fX+fY
fZ=bz+fY
ma=int32(*_i8(a,uint32(fX)))
if 0<=ma{goto aD
}
if uint32(bz)<8{bz=fZ
goto aC
}
aD:f0=fZ+fW
bA=4
aE:f1=bA+f0
f2=f1-3
*_i32(a,uint32(b)+352)=f2
f3=int32(*_i8(a,uint32(f1-4)))
*_u8(a,uint32(b+187+bA))=uint8(f3)
f4=bA+1
if 0<=f3{goto aF
}
if uint32(f2)<uint32(f0+9){bA=f4
goto aE
}
aF:f5= *_i32(a,uint32(b)+416)
if f5==0{goto aG
}
c7=f5
aH:mf= *_i32(a,uint32(d)+56)
mg=int32(*_u8(a,uint32(d)+9))
c8= *_i32(a,uint32(b)+384)
f6=8
*_i32(a,uint32(mf+mg)+8)=int32(uint32((c8^base.I32_rotr(c8,int32(16)))&-16711936)>>(uint(f6)%32))^base.I32_rotr(c8,f6)
aW= *_i32(a,uint32(f)+72)
mh=int32(*_u8(a,uint32(aW)+28))
if mh&32!=0{goto aI
}
Fn22906(m,aW)
a=m.M
mk=m.ExcPending
if mk!=0{goto a
}
D=e
L=c7
N=b
E=c
O=g
P=l
F=r
Q=n
R=o
S=p
T=s
d:rN=0
*_u8(a,uint32(E)+12)=uint8(rN)
bp= *_i32(a,uint32(E)+72)
rO=int32(*_u8(a,uint32(bp)+28))
if rO&32!=0{goto aJ
}
Fn22906(m,bp)
a=m.M
rR=m.ExcPending
if rR!=0{goto a
}
aK:rS=int32(*_u8(a,uint32(D)+68))
j8=rS-1
*_u8(a,uint32(D)+68)=uint8(j8)
rT= *_i32(a,uint32(F+base.I32_extend8_s(j8)<<2))
fj=D
fk=rT
fl=L
fm=N
fn=O
j9=P
ka=F
kb=Q
kc=R
kd=S
ke=T
goto av
ak:fp=0
ko= *_i32(a,uint32(c)+20)
kp= *_i32(a,uint32(e)+20)
kq= *_i32(a,uint32(kp)+40)
if ko*3<=kq<<1{U=fp
V=b
q=g
goto c
}
fq=int32(*_u8(a,uint32(e)+68))
if fq==0{U=fp
V=b
q=g
goto c
}
c5=fq
goto t
aL: *_i32(a,uint32(b)+168)=9116851
*_i32(a,uint32(b)+164)=82339
*_i32(a,uint32(b)+160)=8713303
fF=11
Fn22847(m,fF,9158234,b+160)
a=m.M
la=m.ExcPending
if la!=0{goto a
}
U=fF
V=b
q=g
goto c
al:aM=fs
aM:if e==aM{goto C
}
ks=int32(*_u8(a,uint32(aM)))
if ks!=0{goto C
}
kt= *_i32(a,uint32(aM)+116)
ku= *_i32(a,uint32(e)+116)
if kt==ku{goto aL
}
C:ft= *_i32(a,uint32(aM)+24)
if ft!=0{aM=ft
goto aM
}
goto am
w: *_i32(a,uint32(e)+124)=0
U=fE
V=b
q=g
goto c
u:fu= *_i32(a,uint32(aN)+44)
if fu!=0{fE=fu
goto w
}
kB= *_i32(a,uint32(aN)+156)
kC= *_i32(a,uint32(aN)+168)
if uint32(kC)<uint32(kB){goto aN
}
kF=Fn22944(m,ap)
a=m.M
kG=m.ExcPending
if kG!=0{goto a
}
bq=kF
goto v
aN:kD=Fn22943(m,ap)
a=m.M
kE=m.ExcPending
if kE!=0{goto a
}
bq=kD
goto v
ao:kM= *_i32(a,uint32(b)+416)
kN= *_i32(a,uint32(c)+4)
Fn23220(m,cZ,kM,5,kN,b+224)
a=m.M
kO=m.ExcPending
if kO!=0{goto a
}
goto ap
aq:fv=0
*_i32(a,uint32(e)+124)=fv
if W==fv{U=br
V=b
q=g
goto c
}
aO= *_i32(a,uint32(W)+72)
kP=int32(*_u8(a,uint32(aO)+28))
if kP&32!=0{goto aO
}
Fn22906(m,aO)
a=m.M
kS=m.ExcPending
if kS!=0{goto a
}
U=br
V=b
q=g
goto c
aO:bs= *_i32(a,uint32(aO)+20)
kQ= *_i32(a,uint32(bs)+144)
*_i32(a,uint32(bs)+144)=aO
*_i32(a,uint32(aO)+16)=kQ
kR= *_i32(a,uint32(bs)+128)
*_i32(a,uint32(bs)+128)=kR-1
U=br
V=b
q=g
goto c
ar:fx=28
base.MemoryCopy(m,W+fx,c+fx,fw)
goto as
at:fz=36
base.MemoryCopy(m,W+fz,c+fz,fy)
goto au
aw: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=82399
*_i32(a,uint32(b))=8713303
fG=11
Fn22847(m,fG,9158234,b)
a=m.M
ld=m.ExcPending
if ld!=0{goto a
}
U=fG
V=b
q=g
goto c
y:fJ= *_i32(a,uint32(aR)+44)
if fJ!=0{D=e
L=fJ
N=b
E=c
O=g
P=l
F=r
Q=n
R=o
S=p
T=s
goto d
}
lk= *_i32(a,uint32(aR)+156)
ll= *_i32(a,uint32(aR)+168)
if uint32(ll)<uint32(lk){goto aP
}
lo=Fn22944(m,as)
a=m.M
lp=m.ExcPending
if lp!=0{goto a
}
bu=lo
goto z
aP:lm=Fn22943(m,as)
a=m.M
ln=m.ExcPending
if ln!=0{goto a
}
bu=lm
goto z
ay:fK=Fn23301(m,d)
a=m.M
lr=m.ExcPending
if lr!=0{goto a
}
if fK!=0{D=e
L=fK
N=b
E=c
O=g
P=l
F=r
Q=n
R=o
S=p
T=s
goto d
}
goto az
e:mm= *_i32(a,uint32(e)+20)
av= *_i32(a,uint32(mm)+36)
mn= *(*int32)(unsafe.Add(a,_consts[28]))
if mn<av{goto D
}
bC= *(*int32)(unsafe.Add(a,_consts[23]))
if bC==0{goto D
}
mo= *_i32(a,uint32(bC))
*(*int32)(unsafe.Add(a,_consts[23]))=mo
mp=28167308
f7= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=f7-1
mq= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[27]))=base.B2i32(f7<=mq)
mr= *(*int32)(unsafe.Add(a,_consts[29]))
if uint32(mr)<uint32(av){goto aQ
}
aR:ms=28166852
mt= *(*int32)(unsafe.Add(a,_consts[24]))
c9=mt+1
*(*int32)(unsafe.Add(a,_consts[24]))=c9
mu= *(*int32)(unsafe.Add(a,_consts[30]))
if uint32(c9)<=uint32(mu){B=bC
goto h
}
*(*int32)(unsafe.Add(a,_consts[30]))=c9
B=bC
h:mD=int32(*_u8(a,uint32(e)+3))
db=0
*_i32(a,uint32(b)+308)=db
*_u8(a,uint32(b)+312)=uint8(db)
an=0
*_i64(a,uint32(b)+224)=an
*_i64(a,uint32(b)+232)=an
*_i64(a,uint32(b)+240)=an
*_i64(a,uint32(b)+248)=an
*_i64(a,uint32(b)+256)=an
*_i64(a,uint32(b)+264)=an
*_i64(a,uint32(b)+272)=an
*_i64(a,uint32(b)+280)=9223372032559808512
if B==db{goto aS
}
bE=mD&1
f8= *_i32(a,uint32(d)+56)
f9=int32(*_u16(a,uint32(d)+24))
ga=int32(*_u8(a,uint32(d)+12))
dc=f9+ga
if 2<=uint32(dc){goto aT
}
t=dc
aX=0
aU:gc=aX-ga+t
if f9==gc{goto aV
}
mF=int32(*_u16(a,uint32(d)+26))
mG= *_i32(a,uint32(d)+64)
gd=mG+gc<<1
mH=int32(*_u8(a,uint32(gd)))
mI=int32(*_u8(a,uint32(gd)+1))
de=f8+mF&(mH<<8|mI)
aW:y= *_i32(a,uint32(d)+52)
df=1
dg=t+df
dh= *_i32(a,uint32(de))
ge=8
gf=aX-df
G=t<<2
bF=t
di=(gf+t)<<(uint(df)%32)
gg=0
dj=int32(uint32((dh^base.I32_rotr(dh,int32(16)))&-16711936)>>(uint(ge)%32))^base.I32_rotr(dh,ge)
aX:gh=b+448+G
dk=Fn23297(m,y,dj,gh,0)
a=m.M
mJ=m.ExcPending
if mJ!=0{goto a
}
*_i32(a,uint32(b)+460)=dk
if dk!=0{e3=dk
jY=bF
goto E
}
dl= *_i32(a,uint32(gh))
mK= *_i32(a,uint32(dl)+20)
if 0<=mK{goto F
}
bG=Fn23301(m,dl)
a=m.M
mL=m.ExcPending
if mL!=0{goto a
}
*_i32(a,uint32(b)+460)=bG
if bG==0{goto F
}
dm=0
if G==dm{j=bG
k=dm
goto b
}
base.MemoryFill(m,b+448,int32(0),G)
j=bG
k=dm
b:e5= *_i32(a,uint32(b)+232)
if e5==0{cJ=e
cK=j
aL=b
cL=k
cM=c
cN=g
cO=B
cP=l
cQ=r
cR=n
cS=o
cT=p
cU=s
goto G
}
q7= *(*int32)(unsafe.Add(a,_consts[31]))
if q7!=0{goto aY
}
aZ:rf= *(*int32)(unsafe.Add(a,_consts[32]))
m.T0[rf].(func(*base.Module,int32))(m,e5)
a=m.M
rg=m.ExcPending
if rg!=0{goto a
}
cJ=e
cK=j
aL=b
cL=k
cM=c
cN=g
cO=B
cP=l
cQ=r
cR=n
cS=o
cT=p
cU=s
G:e6=aL+448
j0=t+1
a0:j1= *_i32(a,uint32(e6))
if j1==0{goto H
}
bn= *_i32(a,uint32(j1)+72)
rh=int32(*_u8(a,uint32(bn)+28))
if rh&32!=0{goto a1
}
Fn22906(m,bn)
a=m.M
rk=m.ExcPending
if rk!=0{goto a
}
H:j2=j0-1
if j2!=0{e6=e6+4
j0=j2
goto a0
}
if cL<=0{e8=cJ
e9=cK
fa=aL
fb=cM
K=cN
fc=cO
fd=cP
fe=cQ
ff=cR
fg=cS
fh=cT
fi=cU
goto I
}
e7=aL+416
j3=cL
a2:j4= *_i32(a,uint32(e7))
if j4==0{goto J
}
bo= *_i32(a,uint32(j4)+72)
rl=int32(*_u8(a,uint32(bo)+28))
if rl&32!=0{goto a3
}
Fn22906(m,bo)
a=m.M
ro=m.ExcPending
if ro!=0{goto a
}
J:j5=j3-1
if j5!=0{e7=e7+4
j3=j5
goto a2
}
e8=cJ
e9=cK
fa=aL
fb=cM
K=cN
fc=cO
fd=cP
fe=cQ
ff=cR
fg=cS
fh=cT
fi=cU
I:if K==0{goto K
}
rp= *(*int32)(unsafe.Add(a,_consts[21]))
if uint32(K)<uint32(rp){goto L
}
rq= *(*int32)(unsafe.Add(a,_consts[22]))
if uint32(rq)<=uint32(K){goto L
}
rr=28167304
rs= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(K))=rs
*(*int32)(unsafe.Add(a,_consts[23]))=K
rt=28166852
ru= *(*int32)(unsafe.Add(a,_consts[24]))
j6=1
*(*int32)(unsafe.Add(a,_consts[24]))=ru-j6
rv=28167308
rw= *(*int32)(unsafe.Add(a,_consts[25]))
j7=rw+j6
*(*int32)(unsafe.Add(a,_consts[25]))=j7
rx= *(*int32)(unsafe.Add(a,_consts[26]))
*(*int32)(unsafe.Add(a,_consts[27]))=base.B2i32(j7<rx)
K:D=e8
L=e9
N=fa
E=fb
O=fc
P=fd
F=fe
Q=ff
R=fg
S=fh
T=fi
goto d
aA: *_i32(a,uint32(b)+152)=9116851
*_i32(a,uint32(b)+148)=81242
*_i32(a,uint32(b)+144)=8713303
fM=11
Fn22847(m,fM,9158234,b+144)
a=m.M
lx=m.ExcPending
if lx!=0{goto a
}
D=e
L=fM
N=b
E=c
O=g
P=l
F=r
Q=n
R=o
S=p
T=s
goto d
a4:Fn22906(m,aV)
a=m.M
ml=m.ExcPending
if ml!=0{goto a
}
D=e
L=bx
N=b
E=c
O=g
P=l
F=r
Q=n
R=o
S=p
T=s
goto d
aB:aV= *_i32(a,uint32(f)+72)
lP=int32(*_u8(a,uint32(aV)+28))
if lP&32==0{goto a4
}
by= *_i32(a,uint32(aV)+20)
lQ= *_i32(a,uint32(by)+144)
*_i32(a,uint32(by)+144)=aV
*_i32(a,uint32(aV)+16)=lQ
lR= *_i32(a,uint32(by)+128)
*_i32(a,uint32(by)+128)=lR-1
D=e
L=bx
N=b
E=c
O=g
P=l
F=r
Q=n
R=o
S=p
T=s
goto d
aG:mb=int32(*_u16(a,uint32(d)+24))
mc= *_i32(a,uint32(c)+4)
md=Fn23307(m,d,mb,b+187,f4,0,mc)
a=m.M
me=m.ExcPending
if me!=0{goto a
}
c7=md
goto aH
aI:bB= *_i32(a,uint32(aW)+20)
mi= *_i32(a,uint32(bB)+144)
*_i32(a,uint32(bB)+144)=aW
*_i32(a,uint32(aW)+16)=mi
mj= *_i32(a,uint32(bB)+128)
*_i32(a,uint32(bB)+128)=mj-1
D=e
L=c7
N=b
E=c
O=g
P=l
F=r
Q=n
R=o
S=p
T=s
goto d
D:bD=Fn22859(m,base.I64_extend_i32_s(av))
a=m.M
mv=m.ExcPending
if mv!=0{goto a
}
if bD==0{goto a5
}
mw= *(*int32)(unsafe.Add(a,_consts[33]))
mx=m.T0[mw].(func(*base.Module,int32)int32)(m,bD)
a=m.M
my=m.ExcPending
if my!=0{goto a
}
mz= *(*int32)(unsafe.Add(a,_consts[29]))
if uint32(mz)<uint32(av){goto a6
}
a7:mA=28166856
mB= *(*int32)(unsafe.Add(a,_consts[34]))
da=mB+mx
*(*int32)(unsafe.Add(a,_consts[34]))=da
mC= *(*int32)(unsafe.Add(a,_consts[35]))
if uint32(da)<=uint32(mC){B=bD
goto h
}
*(*int32)(unsafe.Add(a,_consts[35]))=da
B=bD
goto h
aQ: *(*int32)(unsafe.Add(a,_consts[29]))=av
goto aR
a5:B=0
goto h
a6: *(*int32)(unsafe.Add(a,_consts[29]))=av
goto a7
aS:e8=e
e9=7
fa=b
fb=c
K=g
fc=B
fd=l
fe=r
ff=n
fg=o
fh=p
fi=s
goto I
aT:gb=0
if ar==gb{dd=gb
goto M
}
if dc==ar{dd=ar+bE-2
goto M
}
dd=ar-1
M:t=2-bE
aX=dd
goto aU
aV:mE=int32(*_u8(a,uint32(d)+9))
de=f8+mE+8
goto aW
E:e4=0
jZ=jY<<2+4
if jZ==e4{j=e3
k=e4
goto b
}
base.MemoryFill(m,b+448,int32(0),jZ)
j=e3
k=e4
goto b
a8: *_i32(a,uint32(b)+316)=dj
m6= *_i32(a,uint32(y)+36)
gu=gi+7
dr=gu&2147483644
H=Fn22859(m,base.I64_extend_i32_u(m6+dr*6))
a=m.M
m7=m.ExcPending
if m7!=0{goto a
}
*_i32(a,uint32(b)+232)=H
if H==0{goto a9
}
aZ= *_i32(a,uint32(b)+448)
*_i32(a,uint32(b)+228)=aZ
gv=2
ad=H+dr<<(uint(gv)%32)
*_i32(a,uint32(b)+236)=ad
gw=ad+dr<<1
ds=int32(*_u8(a,uint32(aZ)+8))
bH=ds<<(uint(gv)%32)
I=int32(*_u8(a,uint32(aZ)+2))
dt=0
a0=dt
ae=dt
a1=dt
ba:bI=a0<<2
z= *_i32(a,uint32(bI+(b+448)))
af= *_i32(a,uint32(z)+56)
m8=int32(*_u8(a,uint32(af)))
m9= *_i32(a,uint32(aZ)+56)
na=int32(*_u8(a,uint32(m9)))
if m8!=na{goto bb
}
nc=int32(*_u16(a,uint32(z)+18))
bJ=int32(*_u16(a,uint32(z)+26))
gy=int32(*_u16(a,uint32(z)+24))
nd=int32(*_u8(a,uint32(z)+12))
gz=(gy+nd)<<1
if gz!=0{goto bc
}
bd:bK=nc+af
bL=int32(*_u8(a,uint32(z)+12))
if bL==0{goto be
}
a2=int32(*_u16(a,uint32(z)+28))
if uint32(a2)<=uint32(gy){goto bf
}
*_i32(a,uint32(b)+120)=9116851
*_i32(a,uint32(b)+116)=81690
*_i32(a,uint32(b)+112)=8713303
gA=11
Fn22847(m,gA,9158234,b+112)
a=m.M
ne=m.ExcPending
if ne!=0{goto a
}
j=gA
k=0
goto b
F:mM=int32(*_u16(a,uint32(dl)+24))
gi=gg+mM
if G==0{goto a8
}
gj=bF+gf
gk=int32(*_u8(a,uint32(d)+12))
if gk==0{goto N
}
mN=int32(*_u16(a,uint32(d)+28))
if gj!=mN{goto N
}
dn= *_i32(a,uint32(d)+36)
*_i32(a,uint32(G+n))=dn
do= *_i32(a,uint32(dn))
mO= *_i32(a,uint32(d)+76)
mP=m.T0[mO].(func(*base.Module,int32,int32)int32)(m,d,dn)
a=m.M
mQ=m.ExcPending
if mQ!=0{goto a
}
mR=0
*_u8(a,uint32(d)+12)=uint8(mR)
*_i32(a,uint32(G+o))=mP
gl=8
dq=0
gs=int32(uint32((do^base.I32_rotr(do,int32(16)))&-16711936)>>(uint(gl)%32))^base.I32_rotr(do,gl)
bg:gt=bF-1
if dq==0{G=G-4
bF=gt
di=di-2
gg=gi+4
dj=gs
goto aX
}
e3=dq
jY=gt
goto E
N:gm=G+n
mS= *_i32(a,uint32(d)+56)
mT=int32(*_u16(a,uint32(d)+26))
mU= *_i32(a,uint32(d)+64)
gn=1
gp=mU-gk<<(uint(gn)%32)+di
mV=int32(*_u8(a,uint32(gp)))
mW=int32(*_u8(a,uint32(gp+gn)))
aw=mS+mT&(mV<<8|mW)
*_i32(a,uint32(gm))=aw
dp= *_i32(a,uint32(aw))
mX= *_i32(a,uint32(d)+76)
aY=m.T0[mX].(func(*base.Module,int32,int32)int32)(m,d,aw)
a=m.M
mY=m.ExcPending
if mY!=0{goto a
}
*_i32(a,uint32(G+o))=aY
gq=8
mZ=int32(*_u8(a,uint32(y)+24))
if mZ&12==0{goto O
}
m0= *_i32(a,uint32(y)+40)
m1= *_i32(a,uint32(d)+56)
gr=aw-m1
if m0<gr+aY{goto O
}
if aY!=0{goto bh
}
bi:m2= *_i32(a,uint32(d)+56)
*_i32(a,uint32(gm))=B+(aw-m2)
O:m3=int32(*_u8(a,uint32(d)+12))
Fn23303(m,d,gj-m3,aY,b+460)
a=m.M
m4=m.ExcPending
if m4!=0{goto a
}
m5= *_i32(a,uint32(b)+460)
dq=m5
gs=base.I32_rotr(dp,gq)^int32(uint32((dp^base.I32_rotr(dp,int32(16)))&-16711936)>>(uint(gq)%32))
goto bg
bh:base.MemoryCopy(m,gr+B,aw,aY)
goto bi
a9:cJ=e
cK=7
aL=b
cL=0
cM=c
cN=g
cO=B
cP=l
cQ=r
cR=n
cS=o
cT=p
cU=s
goto G
bj:nB= *_i32(a,uint32(y)+40)
a5=bH+nB-12
g5=0
bT=g5
bU=g5
bk:g6=2
g7=bT<<(uint(g6)%32)
g8=l+g7
bV=bU<<(uint(g6)%32)
bW= *_i32(a,uint32(bV+(b+352)))
*_i32(a,uint32(g8))=bW
ah= *_i32(a,uint32(b+448+bV))
nC= *_i32(a,uint32(ah)+60)
*_i32(a,uint32(g7+p))=nC
if bT!=0{goto bl
}
dN=0
bm:if I==0{goto bn
}
hc=dN
bo:hd=b+320+bV
nF= *_i32(a,uint32(ah)+20)
he=a5-nF
*_i32(a,uint32(hd))=he
nG=int32(*_u8(a,uint32(ah)+12))
if nG!=0{goto bp
}
bq: *_i32(a,uint32(b+384+bV))=bW
hj=1
if base.B2i32(bU==t)==0{bT=hc+hj
bU=bU+hj
goto bk
}
hk=H+gu<<2&-16
J= *_i32(a,uint32(b)+224)
Z=0
dP=dg
br:bX=Z<<2
ay=bX+(b+320)
dQ= *_i32(a,uint32(ay))
if dQ<=a5{goto bs
}
hl=2
hm=b+384
hn=hm+bX
ho=Z+1
hp=ho<<(uint(hl)%32)
dR=b+320+hp
dS=dQ
dT=dP
bt:if dT<=ho{goto bu
}
dU=dT
bv:bY= *_i32(a,uint32(hn))
hr=1
bZ=bY-hr
hs=int32(*_u16(a,uint32(ad+bZ<<(uint(hr)%32))))
if hs!=0{goto bw
}
nO=Fn23330(m,b+224,bZ)
a=m.M
nP=m.ExcPending
if nP!=0{goto a
}
ht=nO
bx:hu=ht+2
dV=dS-hu
if I!=0{dW=hu
goto P
}
if J<=bY{dW=0
goto P
}
hv=int32(*_u16(a,uint32(ad+bY<<1)))
if hv!=0{goto by
}
nQ=Fn23330(m,b+224,bY)
a=m.M
nR=m.ExcPending
if nR!=0{goto a
}
hw=nQ
bz:dW=hw+2
P: *_i32(a,uint32(hn))=bZ
nS= *_i32(a,uint32(dR))
*_i32(a,uint32(dR))=nS+dW
if a5<dV{dS=dV
dT=dU
goto bt
}
b0=bZ
dX=dV
b1=dU
bA: *_i32(a,uint32(ay))=dX
if b0<J{goto bB
}
bC:v=Z+1
bD:a7=v-1
if v<2{goto Q
}
az=a7
bE:hH=2
hI=az<<(uint(hH)%32)
hJ=b+320
hK=hI+hJ
n0= *_i32(a,uint32(hK))
hL=1
hM=az-hL
hN=hM<<(uint(hH)%32)
hO=hN+hJ
n1= *_i32(a,uint32(hO))
hP=b+384+hN
d0= *_i32(a,uint32(hP))
hQ=d0-I
n2=int32(*_u16(a,uint32(ad+hQ<<(uint(hL)%32))))
if n2==0{goto bF
}
bG:if az!=a7{goto bH
}
hR=0
bI:b4=d0
d1=hk+d0<<1
b5=n0
b6=n1
bJ:b7=b4-1
hS=d1-2
hT=int32(*_u16(a,uint32(hS)))
if hT==0{goto bK
}
d2=hT
bL:hU=int32(*_u16(a,uint32(d1+(0-I<<1))))
if b5==0{goto bM
}
if bE!=0{goto R
}
hV=hU+b5+2
if b6+hR-d2<hV{goto R
}
d3=hV
bN: *_i32(a,uint32(hP))=b7
hW=b6-d2-2
if 1<b4{b4=b7
d1=hS
b5=d3
b6=hW
goto bJ
}
hX=b7
hY=hW
hZ=d3
bO: *_i32(a,uint32(hO))=hY
*_i32(a,uint32(hK))=hZ
if az!=1{goto bP
}
h0=0
bQ:if h0<hX{goto bR
}
*_i32(a,uint32(b)+72)=9116851
*_i32(a,uint32(b)+68)=81868
*_i32(a,uint32(b)+64)=8713303
h1=11
Fn22847(m,h1,9158234,b- -64)
a=m.M
n8=m.ExcPending
if n8!=0{goto a
}
j=h1
k=0
goto b
bb: *_i32(a,uint32(b)+136)=9116851
*_i32(a,uint32(b)+132)=81666
*_i32(a,uint32(b)+128)=8713303
gx=11
Fn22847(m,gx,9158234,b+128)
a=m.M
nb=m.ExcPending
if nb!=0{goto a
}
j=gx
k=0
goto b
bc:base.MemoryFill(m,ad+ae<<1,int32(0),gz)
goto bd
S:nq=int32(*_u16(a,uint32(z)+18))
nr=int32(*_u16(a,uint32(z)+24))
gT=af+nq+nr<<1
if uint32(dE)<uint32(gT){goto bS
}
ag=bR
bT: *_i32(a,uint32(b+352+bI))=ag
if uint32(t)<=uint32(a0){goto bU
}
if I!=0{goto bV
}
a4=ad+ag<<1
gX= *_i32(a,uint32(b+320+bI))
*_u16(a,uint32(a4))=uint16(gX)
gY=a1+gw
dH=gX&65535
if dH!=0{goto bW
}
bX:gZ=gY+bH
*_i32(a,uint32(H+ag<<2))=gZ
nv=int32(*_u16(a,uint32(a4)))
g0=nv-bH
*_u16(a,uint32(a4))=uint16(g0)
dI=dH+a1
nw=int32(*_u8(a,uint32(z)+8))
if nw!=0{goto bY
}
nz= *_i32(a,uint32(z)+56)
nA= *_i32(a,uint32(nz)+8)
*_i32(a,uint32(gZ))=nA
dK=dI
T:g4=ag+1
*_i32(a,uint32(b)+224)=g4
dL=g4
dM=dK
U:if a0!=t{a0=a0+1
ae=dL
a1=dM
goto ba
}
goto bj
be:dE=bK
bR=ae
goto S
j:dy=bL&3
if 4<=uint32(bL){goto bZ
}
dA=a3
gO=0
b0:gP=2
dB=H+dA<<(uint(gP)%32)
dC=z+gO<<(uint(gP)%32)+36
gQ=dy
b1:np= *_i32(a,uint32(dC))
*_i32(a,uint32(dB))=np
gR=4
gS=gQ-1
if gS!=0{dB=dB+gR
dC=dC+gR
gQ=gS
goto b1
}
dD=dA+dy
b2: *_i32(a,uint32(b)+224)=dD
dE=dx
bR=dD
goto S
V:gH=2
nj=int32(*_u8(a,uint32(bN)+1))
nk=int32(*_u8(a,uint32(bN)))
*_i32(a,uint32(H+dw<<(uint(gH)%32)))=af+(nj|nk<<8)&bJ
dx=bN+gH
a3=dw+1
goto j
b3:gB=a2&65534
gC=ae+gB
ax=bK
bM=H+ae<<2
gD=gB
b4:nf=int32(*_u8(a,uint32(ax+1)))
ng=int32(*_u8(a,uint32(ax)))
du=8
*_i32(a,uint32(bM))=af+(nf|ng<<(uint(du)%32))&bJ
gE=4
nh=int32(*_u8(a,uint32(ax+3)))
gF=2
ni=int32(*_u8(a,uint32(ax+gF)))
*_i32(a,uint32(bM+gE))=af+(nh|ni<<(uint(du)%32))&bJ
dv=ax+gE
gG=gD-gF
if gG!=0{ax=dv
bM=bM+du
gD=gG
goto b4
}
if a2&1==0{dx=dv
a3=gC
goto j
}
bN=dv
dw=gC
goto V
bf:if a2==0{goto b5
}
if a2!=1{goto b3
}
bN=bK
dw=ae
goto V
b5:dx=bK
a3=ae
goto j
bZ:gI=2
gJ=0
bO=gJ
gK=gJ
b6:bP=bO+(H+a3<<(uint(gI)%32))
bQ=bO+z
nl= *_i32(a,uint32(bQ+36))
*_i32(a,uint32(bP))=nl
gL=4
nm= *_i32(a,uint32(bQ+40))
*_i32(a,uint32(bP+gL))=nm
nn= *_i32(a,uint32(bQ+44))
*_i32(a,uint32(bP+8))=nn
no= *_i32(a,uint32(bQ+48))
*_i32(a,uint32(bP+12))=no
dz=gK-gL
gM=bO+16
if bL<<(uint(gI)%32)&1008!=gM{bO=gM
gK=dz
goto b6
}
gN=a3-dz
if dy==0{dD=gN
goto b2
}
dA=gN
gO=0-dz
goto b0
bS:bS=dE
dF=H+bR<<2
gU=bR
b7:gV=1
ns=int32(*_u8(a,uint32(bS+gV)))
nt=int32(*_u8(a,uint32(bS)))
*_i32(a,uint32(dF))=af+(ns|nt<<8)&bJ
dG=gU+gV
*_i32(a,uint32(b)+224)=dG
gW=bS+2
if uint32(gW)<uint32(gT){bS=gW
dF=dF+4
gU=dG
goto b7
}
ag=dG
goto bT
bU:dL=ag
dM=a1
goto U
bV:dL=ag
dM=a1
goto U
bW:nu= *_i32(a,uint32(b+408+bI))
base.MemoryCopy(m,gY,nu,dH)
goto bX
bY:if 3<uint32(g0&65535){dK=dI
goto T
}
dJ=dI
b8:nx=0
*_u8(a,uint32(dJ+gw))=uint8(nx)
ny=int32(*_u16(a,uint32(a4)))
g1=1
g2=ny+g1
*_u16(a,uint32(a4))=uint16(g2)
g3=dJ+g1
if uint32(g2&65535)<4{dJ=g3
goto b8
}
dK=g3
goto T
bl:nD= *_i32(a,uint32(g8-4))
dN=bT-base.B2i32(bW==nD)
goto bm
bn:g9=1
ha=dN+g9
hb=ha<<2
nE= *_i32(a,uint32(d)+60)
*_i32(a,uint32(p+hb))=nE
*_i32(a,uint32(hb+l))=bW+g9
hc=ha
goto bo
bp:dO=ah+36
hf=he
hg=0
b9:nH= *_i32(a,uint32(dO))
nI= *_i32(a,uint32(ah)+76)
nJ=m.T0[nI].(func(*base.Module,int32,int32)int32)(m,ah,nH)
a=m.M
nK=m.ExcPending
if nK!=0{goto a
}
hh=nJ+hf+2
*_i32(a,uint32(hd))=hh
hi=hg+1
nL=int32(*_u8(a,uint32(ah)+12))
if uint32(hi)<uint32(nL){dO=dO+4
hf=hh
hg=hi
goto b9
}
goto bq
bs:nM= *_i32(a,uint32(b+384+bX))
b0=nM
dX=dQ
b1=dP
goto bA
bu:if!(4<=uint32(Z)){*_i32(a,uint32(hp+hm))=J
*_i32(a,uint32(dR))=0
dU=Z+hl
goto bv
}
*_i32(a,uint32(ay))=dS
*_i32(a,uint32(b)+104)=9116851
*_i32(a,uint32(b)+100)=81791
*_i32(a,uint32(b)+96)=8713303
hq=11
Fn22847(m,hq,9158234,b+96)
a=m.M
nN=m.ExcPending
if nN!=0{goto a
}
j=hq
k=0
goto b
bw:ht=hs
goto bx
by:hw=hv
goto bz
ca:if Z!=0{goto cb
}
hE=0
cc:if b2<=hE{goto cd
}
hG=Z+1
if hG<b1{Z=hG
dP=b1
goto br
}
v=b1
goto bD
bB:hx=b+384+bX
b2=b0
hy=dX
b3=hk+b0<<1
ce:hz=int32(*_u16(a,uint32(b3)))
if hz!=0{goto cf
}
nT=Fn23330(m,b+224,b2)
a=m.M
nU=m.ExcPending
if nU!=0{goto a
}
hA=nT
cg:hB=hA+2
dY=hB+hy
if a5<dY{goto ca
}
*_i32(a,uint32(ay))=dY
a6=b2+1
*_i32(a,uint32(hx))=a6
if I!=0{dZ=hB
goto W
}
if J<=a6{dZ=0
goto W
}
hC=int32(*_u16(a,uint32(b3+2)))
if hC!=0{goto ch
}
nV=Fn23330(m,b+224,a6)
a=m.M
nW=m.ExcPending
if nW!=0{goto a
}
hD=nV
ci:dZ=hD+2
W:nX= *_i32(a,uint32(ay)+4)
*_i32(a,uint32(ay)+4)=nX-dZ
if a6!=J{b2=a6
hy=dY
b3=b3+2
goto ce
}
goto bC
cf:hA=hz
goto cg
ch:hD=hC
goto ci
cb:nY= *_i32(a,uint32(hx-4))
hE=nY
goto cc
cd: *_i32(a,uint32(b)+88)=9116851
*_i32(a,uint32(b)+84)=81824
*_i32(a,uint32(b)+80)=8713303
hF=11
Fn22847(m,hF,9158234,b+80)
a=m.M
nZ=m.ExcPending
if nZ!=0{goto a
}
j=hF
k=0
goto b
Q:n9= *_i32(a,uint32(aZ)+56)
b8=int32(*_u8(a,uint32(n9)))
if v<=0{goto cj
}
h3=8
d4=b8&h3
if d4!=0{goto ck
}
h4=12
cl:b9=b+448
ai=0
ca=b+416
d5=b+352
cm:if uint32(ai)<=uint32(t){goto cn
}
op= *_i32(a,uint32(b)+316)
if bE!=0{goto co
}
h9=op
cp:d6=Fn23211(m,y,b+200,b+316,h9,0)
a=m.M
oq=m.ExcPending
if oq!=0{goto a
}
*_i32(a,uint32(b)+460)=d6
if d6!=0{j=d6
k=ai
goto b
}
u= *_i32(a,uint32(b)+200)
cc=int32(*_u8(a,uint32(u)+9))
a9= *_i32(a,uint32(u)+56)
aB= *_i32(a,uint32(u)+52)
or=int32(*_u8(a,uint32(aB)+24))
if or&12==0{goto X
}
os= *_i32(a,uint32(aB)+40)
ia=os-cc
if ia==0{goto X
}
base.MemoryFill(m,a9+cc,int32(0),ia)
X:ba=a9+cc
ib=0
*_u8(a,uint32(ba)+7)=uint8(ib)
*_i32(a,uint32(ba)+1)=ib
*_u8(a,uint32(ba))=uint8(b8)
ot= *_i32(a,uint32(aB)+40)
ou=int32(uint32(ot)>>8)
*_u8(a,uint32(ba)+5)=uint8(ou)
ov= *_i32(a,uint32(aB)+40)
*_u8(a,uint32(ba)+6)=uint8(ov)
ow= *_i32(a,uint32(aB)+40)
d7=cc+h4
*_i32(a,uint32(u)+20)=(ow-d7)&65535
ox=Fn23198(m,u,b8)
a=m.M
oy=m.ExcPending
if oy!=0{goto a
}
*_u16(a,uint32(u)+18)=uint16(d7)
*_i32(a,uint32(u)+64)=a9+d7
d8=0
*_u8(a,uint32(u)+12)=uint8(d8)
*_u16(a,uint32(u)+24)=uint16(d8)
ic=1
*_u8(a,uint32(u))=uint8(ic)
*_i32(a,uint32(ca))=u
*_i32(a,uint32(d5))=J
id= *_i32(a,uint32(aB)+36)
*_i32(a,uint32(u)+60)=a9+id
oz=int32(*_u8(a,uint32(u)+10))
*_i32(a,uint32(u)+68)=a9+oz
oA=id-ic
*_u16(a,uint32(u)+26)=uint16(oA)
oB=int32(*_u8(a,uint32(y)+17))
if oB==d8{goto k
}
oC= *_i32(a,uint32(u)+4)
oD= *_i32(a,uint32(d)+4)
Fn23220(m,y,oC,5,oD,b+460)
a=m.M
oE=m.ExcPending
if oE!=0{goto a
}
ie= *_i32(a,uint32(b)+460)
if ie==0{goto k
}
jX=ie
cq:j=jX
k=ai+1
goto b
bF:n3=Fn23330(m,b+224,hQ)
a=m.M
n4=m.ExcPending
if n4!=0{goto a
}
goto bG
bH:hR= -2
goto bI
cr:hX=b4
hY=b6
hZ=b5
goto bO
bK:n5=Fn23330(m,b+224,b7)
a=m.M
n6=m.ExcPending
if n6!=0{goto a
}
d2=n5
goto bL
R:goto cr
bM:d3=hU+2
goto bN
bP:n7= *_i32(a,uint32(b+hI+376))
h0=n7
goto bQ
bR:if az<2{goto Q
}
az=hM
goto bE
l:iE= *_i32(a,uint32(b+416+cn<<2))
el= *_i32(a,uint32(iE)+4)
iF=8
*_i32(a,uint32(de))=int32(uint32((el^base.I32_rotr(el,int32(16)))&-16711936)>>(uint(iF)%32))^base.I32_rotr(el,iF)
if ek!=0{goto Y
}
if i==dg{goto Y
}
o3= *_i32(a,uint32(iE)+56)
if dg<i{goto cs
}
iG=b+448
ct:o4= *_i32(a,uint32(t<<2+iG))
o5= *_i32(a,uint32(o4)+56)
o6= *_i32(a,uint32(o5)+8)
*_i32(a,uint32(o3)+8)=o6
Y:o7=int32(*_u8(a,uint32(y)+17))
if o7==0{ew=J
goto Z
}
if J<=0{ew=J
goto Z
}
co= *_i32(a,uint32(b)+416)
o8=int32(*_u16(a,uint32(co)+24))
o9=int32(*_u8(a,uint32(co)+12))
cp=0
cq=cp
iH=co
Y=cp
iI=co
em=o8+o9
cr=cp
en=J
cu:pa= *_i32(a,uint32(b)+232)
if Y==em{goto cv
}
cs=cq
be=iH
iM=em
cw:ct= *_i32(a,uint32(pa+Y<<2))
pd= *_i32(a,uint32(b+384+cr<<2))
if pd==Y{goto cx
}
ak=iI
es=cr
cy:if i<=cs{goto m
}
pe= *_i32(a,uint32(ak)+4)
pf= *_i32(a,uint32(b+288+cs<<2))
if pe!=pf{goto m
}
pg= *_i32(a,uint32(be)+56)
if uint32(ct)<uint32(pg){goto m
}
ph= *_i32(a,uint32(be)+60)
if uint32(ct)<uint32(ph){eu=ak
ev=es
bf=en
goto aa
}
m:if ds==0{goto cz
}
cA:pk= *_i32(a,uint32(b)+236)
iP=int32(*_u16(a,uint32(pk+Y<<1)))
if iP!=0{goto cB
}
pl=Fn23330(m,b+224,Y)
a=m.M
pm=m.ExcPending
if pm!=0{goto a
}
iQ=pl
cC:pn=int32(*_u16(a,uint32(ak)+16))
if uint32(pn)<uint32(iQ){goto cD
}
cE:iR= *_i32(a,uint32(b)+460)
if iR!=0{j=iR
k=i
goto b
}
pp= *_i32(a,uint32(b)+224)
eu=ak
ev=es
bf=pp
aa:iS=Y+1
if iS<bf{cq=cs
iH=be
Y=iS
iI=eu
em=iM
cr=ev
en=bf
goto cu
}
ew=bf
Z:if ej==0{goto ab
}
iT=0
pq= *_i32(a,uint32(b)+236)
iU= *_i32(a,uint32(b)+232)
cu=iT
ex=iT
cF:al=ex+B
iV=2
iW=cu<<(uint(iV)%32)
aC= *_i32(a,uint32(iW+(b+384)))
iX=int32(*_u16(a,uint32(pq+aC<<1)))
iY=iX+bH
ey= *_i32(a,uint32(iU+aC<<(uint(iV)%32)))
bg= *_i32(a,uint32(b+416+iW))
pr=int32(*_u8(a,uint32(bg)+8))
if pr==0{goto cG
}
if I!=0{goto cH
}
jc=4
eH=ey-jc
if iX!=jc{cy=aC
aE=eH
aF=iY
cz=al
goto n
}
pQ= *_i32(a,uint32(d)+76)
pR=m.T0[pQ].(func(*base.Module,int32,int32)int32)(m,d,eH)
a=m.M
pS=m.ExcPending
if pS!=0{goto a
}
cy=aC
aE=eH
aF=pR
cz=al
n:eJ=l
cI:pT= *_i32(a,uint32(eJ))
jd=eJ+4
if pT<=cy{eJ=jd
goto cI
}
je= *_i32(a,uint32(jd-28))
if base.B2i32(uint32(aE)<uint32(je))&base.B2i32(uint32(je)<uint32(aE+aF))==0{goto cJ
}
*_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=82107
*_i32(a,uint32(b)+16)=8713303
jh=11
Fn22847(m,jh,9158234,b+16)
a=m.M
pW=m.ExcPending
if pW!=0{goto a
}
j=jh
k=i
goto b
cj:h2=0
i=h2
ej=h2
cn= -1
ek=b8&8
goto l
ck:h4=h3
goto cl
cK:ih=v&3
ii=0
if 4<=uint32(v){goto cL
}
im=ii
cM:in=im<<2
ec=in+(b+416)
ed=b+288+in
io=ih
cN:oN= *_i32(a,uint32(ec))
oO= *_i32(a,uint32(oN)+4)
*_i32(a,uint32(ed))=oO
ip=4
iq=io-1
if iq!=0{ec=ec+ip
ed=ed+ip
io=iq
goto cN
}
cO:ir=1
if v==ir{goto cP
}
X=0
cQ:cg= *_i32(a,uint32(b+416+X<<2))
aj= *_i32(a,uint32(cg)+4)
is=1
bb=X+is
if(a7-X)&is!=0{goto cR
}
ee=bb
iv=aj
ef=X
cS:if X!=v-2{goto cT
}
eh=ef
cU:if eh!=X{goto cV
}
cW:if bb!=a7{X=bb
goto cQ
}
i=v
ej=1
cn=a7
ek=d4
goto l
k:d9=4
ig=ai+1
if v!=ig{b9=b9+d9
ai=ig
ca=ca+d9
d5=d5+d9
goto cm
}
goto cK
ac:if aa!=0{jX=aa
goto cq
}
goto k
cn:cb= *_i32(a,uint32(b9))
*_i32(a,uint32(ca))=cb
h5=0
*_i32(a,uint32(b9))=h5
*_i32(a,uint32(b)+200)=cb
aA= *_i32(a,uint32(cb)+72)
a8= *_i32(a,uint32(aA)+20)
oa=int32(*_u8(a,uint32(aA)+28))
if oa&4==h5{goto ad
}
ob= *_i32(a,uint32(a8)+28)
oc= *_i32(a,uint32(aA)+24)
if uint32(ob)<uint32(oc){goto ad
}
od= *_i32(a,uint32(a8)+104)
if od==0{goto cX
}
oe=Fn22942(m,aA)
a=m.M
of=m.ExcPending
if of!=0{goto a
}
aa=oe
i: *_i32(a,uint32(b)+460)=aa
om= *_i32(a,uint32(cb)+72)
on= *_i32(a,uint32(om)+32)
if ai==ar-aX{goto cY
}
h7=1
cZ:if on==h7{goto ac
}
if aa!=0{goto ac
}
*_i32(a,uint32(b)+56)=9116851
*_i32(a,uint32(b)+52)=81901
*_i32(a,uint32(b)+48)=8713303
h8=11
Fn22847(m,h8,9158234,b+48)
a=m.M
oo=m.ExcPending
if oo!=0{goto a
}
j=h8
k=ai+1
goto b
ad:h6= *_i32(a,uint32(a8)+44)
if h6!=0{aa=h6
goto i
}
og= *_i32(a,uint32(a8)+156)
oh= *_i32(a,uint32(a8)+168)
if uint32(oh)<uint32(og){goto c0
}
ok=Fn22944(m,aA)
a=m.M
ol=m.ExcPending
if ol!=0{goto a
}
aa=ok
goto i
cX:aa=0
goto i
c0:oi=Fn22943(m,aA)
a=m.M
oj=m.ExcPending
if oj!=0{goto a
}
aa=oi
goto i
cY:h7=2
goto cZ
co:h9=1
goto cp
cL:cd=0
ij=ii
c1:ce=b+288+cd
cf=b+416+cd
oF= *_i32(a,uint32(cf))
oG= *_i32(a,uint32(oF)+4)
*_i32(a,uint32(ce))=oG
ea=4
oH= *_i32(a,uint32(cf+ea))
oI= *_i32(a,uint32(oH)+4)
*_i32(a,uint32(ce+ea))=oI
ik=8
oJ= *_i32(a,uint32(cf+ik))
oK= *_i32(a,uint32(oJ)+4)
*_i32(a,uint32(ce+ik))=oK
il=12
oL= *_i32(a,uint32(cf+il))
oM= *_i32(a,uint32(oL)+4)
*_i32(a,uint32(ce+il))=oM
eb=ij+ea
if v&2147483644!=eb{cd=cd+16
ij=eb
goto c1
}
if ih==0{goto cO
}
im=eb
goto cM
cP:i=ir
ej=0
cn=0
ek=d4
goto l
cR:oP= *_i32(a,uint32(b+416+bb<<2))
ch= *_i32(a,uint32(oP)+4)
oQ=base.B2i32(uint32(ch)<uint32(aj))
if uint32(ch)<uint32(aj){goto c2
}
it=aj
c3:if uint32(ch)<uint32(aj){goto c4
}
iu=X
c5:ee=X+2
iv=it
ef=iu
goto cS
c2:it=ch
goto c3
c4:iu=bb
goto c5
cT:ci=ee
cj=b+416+ee<<2
bc=iv
iw=ef
c6:oR= *_i32(a,uint32(cj+4))
ck= *_i32(a,uint32(oR)+4)
oS= *_i32(a,uint32(cj))
cl= *_i32(a,uint32(oS)+4)
oT=base.B2i32(uint32(cl)<uint32(bc))
if uint32(cl)<uint32(bc){goto c7
}
bd=bc
c8:oU=base.B2i32(uint32(ck)<uint32(bd))
if uint32(ck)<uint32(bd){goto c9
}
ix=bd
da:if uint32(cl)<uint32(bc){goto db
}
iy=iw
dc:if uint32(ck)<uint32(bd){goto dd
}
eg=iy
de:iz=ci+2
if iz!=v{ci=iz
cj=cj+8
bc=ix
iw=eg
goto c6
}
eh=eg
goto cU
c7:bd=cl
goto c8
c9:ix=ck
goto da
db:iy=ci
goto dc
dd:eg=ci+1
goto de
cV:ei= *_i32(a,uint32(cg)+72)
oV=int32(*_u16(a,uint32(ei)+28))
cm= *_i32(a,uint32(b+416+eh<<2))
oW= *_i32(a,uint32(cm)+72)
iA=int32(*_u16(a,uint32(oW)+28))
*_u16(a,uint32(ei)+28)=uint16(iA)
iB= *_i32(a,uint32(cm)+4)
oX= *(*int32)(unsafe.Add(a,_consts[36]))
oY= *_i32(a,uint32(y)+36)
oZ=base.I32_div_u_s(oX,oY)
Fn23218(m,ei,oZ+1)
a=m.M
o0=m.ExcPending
if o0!=0{goto a
}
iC= *_i32(a,uint32(cm)+72)
*_u16(a,uint32(iC)+28)=uint16(oV)
Fn23218(m,iC,aj)
a=m.M
o1=m.ExcPending
if o1!=0{goto a
}
iD= *_i32(a,uint32(cg)+72)
*_u16(a,uint32(iD)+28)=uint16(iA)
Fn23218(m,iD,iB)
a=m.M
o2=m.ExcPending
if o2!=0{goto a
}
*_i32(a,uint32(cg)+4)=iB
*_i32(a,uint32(cm)+4)=aj
goto cW
cs:iG=b+416
goto ct
cv:eo=cq<<2+4
iJ=cq
df:ep=iJ+1
if ep<i{goto dg
}
iK=b+448
dh:eq= *_i32(a,uint32(iK+eo))
pb=int32(*_u16(a,uint32(eq)+24))
pc=int32(*_u8(a,uint32(eq)+12))
iL=Y+base.B2i32(I==cp)+pb+pc
if Y==iL{eo=eo+4
iJ=ep
goto df
}
cs=ep
be=eq
iM=iL
goto cw
dg:iK=b+416
goto dh
cx:er=cr+1
iN= *_i32(a,uint32(b+416+er<<2))
if I==0{eu=iN
ev=er
bf=en
goto aa
}
ak=iN
es=er
goto cy
cz:et= *_i32(a,uint32(ct))
iO=8
pi= *_i32(a,uint32(ak)+4)
Fn23220(m,y,int32(uint32((et^base.I32_rotr(et,int32(16)))&-16711936)>>(uint(iO)%32))^base.I32_rotr(et,iO),5,pi,b+460)
a=m.M
pj=m.ExcPending
if pj!=0{goto a
}
goto cA
cB:iQ=iP
goto cC
cD:Fn23222(m,ak,be,ct,b+460)
a=m.M
po=m.ExcPending
if po!=0{goto a
}
goto cE
ab:ji=1-i
if ji<i{goto di
}
dj: *_i32(a,uint32(b)+460)=0
if c5!=1{goto o
}
qN=int32(*_u16(a,uint32(d)+24))
if qN!=0{goto o
}
aK= *_i32(a,uint32(b)+416)
qO= *_i32(a,uint32(aK)+20)
qP=int32(*_u8(a,uint32(d)+9))
if qO<qP{goto o
}
qQ=Fn23305(m,aK,-1)
a=m.M
qR=m.ExcPending
if qR!=0{goto a
}
*_i32(a,uint32(b)+460)=qQ
Fn23328(m,aK,d,b+460)
a=m.M
qS=m.ExcPending
if qS!=0{goto a
}
jN= *_i32(a,uint32(b)+460)
if jN!=0{am=jN
goto f
}
qT= *_i32(a,uint32(aK)+52)
qU= *_i32(a,uint32(aK)+4)
qV=Fn23266(m,qT,aK,qU)
a=m.M
qW=m.ExcPending
if qW!=0{goto a
}
am=qV
f:if t<i{j=am
k=i
goto b
}
if t<v{goto dk
}
jS=t
dl:eZ=b+448+i<<2
e0=am
jT=jS+1
dm:if e0==0{goto dn
}
e2=e0
do:jU=jT-1
if i!=jU{eZ=eZ+4
e0=e2
jT=jU
goto dm
}
j=e2
k=i
goto b
cG:ps= *_i32(a,uint32(bg)+56)
pt= *_i32(a,uint32(ey))
*_i32(a,uint32(ps)+8)=pt
cy=aC
aE=ey
aF=iY
cz=al
goto n
p:cy=iZ
aE=al
aF=eI
cz=0
goto n
cH:iZ=aC-1
pu= *_i32(a,uint32(iU+iZ<<2))
pv= *_i32(a,uint32(bg)+80)
m.T0[pv].(func(*base.Module,int32,int32,int32))(m,bg,pu,b+200)
a=m.M
pw=m.ExcPending
if pw!=0{goto a
}
C=al+4
A= *_i64(a,uint32(b)+200)
if uint64(A)<=127{goto dp
}
if uint64(A)<=16383{goto dq
}
if uint64(A)<=72057594037927935{goto dr
}
*_u8(a,uint32(C)+8)=uint8(A)
eG=base.I32_wrap_i64(A)
ab=128
pI=int32(uint32(eG)>>8)|ab
*_u8(a,uint32(C)+7)=uint8(pI)
pJ=int32(uint32(eG)>>15)|ab
*_u8(a,uint32(C)+6)=uint8(pJ)
pK=int32(uint32(eG)>>22)|ab
*_u8(a,uint32(C)+5)=uint8(pK)
pL=base.I32_wrap_i64(int64(uint64(A)>>29))|ab
*_u8(a,uint32(C)+4)=uint8(pL)
pM=base.I32_wrap_i64(int64(uint64(A)>>36))|ab
*_u8(a,uint32(C)+3)=uint8(pM)
pN=base.I32_wrap_i64(int64(uint64(A)>>43))|ab
*_u8(a,uint32(C)+2)=uint8(pN)
pO=base.I32_wrap_i64(int64(uint64(A)>>50))|ab
*_u8(a,uint32(C)+1)=uint8(pO)
pP=base.I32_wrap_i64(int64(uint64(A)>>57))|ab
*_u8(a,uint32(C))=uint8(pP)
jb=9
ds:eI=jb+4
goto p
dp: *_u8(a,uint32(C))=uint8(A)
eI=5
goto p
dq:i0=base.I32_wrap_i64(A)
px=i0&127
*_u8(a,uint32(al)+5)=uint8(px)
py=int32(uint32(i0)>>7)|128
*_u8(a,uint32(al)+4)=uint8(py)
eI=6
goto p
dr:pz=m.G0
bh=pz-16
fo=A
bi=1
ez=bh+3
cv=0
dt:pA=base.I32_wrap_i64(fo)|128
*_u8(a,uint32(cv+(bh+6)))=uint8(pA)
eA=1
eB=cv+eA
kh=int64(uint64(fo)>>7)
if kh!=0{fo=kh
bi=bi+eA
ez=ez+eA
cv=eB
goto dt
}
pB=int32(*_u8(a,uint32(bh)+6))
pC=pB&127
*_u8(a,uint32(bh)+6)=uint8(pC)
i1=bi&3
i2=0
if 4<=uint32(bi){goto du
}
i7=cv
i8=i2
dv:eD=C+i8
eE=bh+6+i7
i9=i1
dw:pH=int32(*_u8(a,uint32(eE)))
*_u8(a,uint32(eD))=uint8(pH)
eF=1
ja=i9-eF
if ja!=0{eD=eD+eF
eE=eE-eF
i9=ja
goto dw
}
dx:jb=eB
goto ds
du:aD=ez
eC=i2
dy:cw=C+eC
i3=3
pD=int32(*_u8(a,uint32(aD+i3)))
*_u8(a,uint32(cw))=uint8(pD)
i4=1
i5=2
pE=int32(*_u8(a,uint32(aD+i5)))
*_u8(a,uint32(cw+i4))=uint8(pE)
pF=int32(*_u8(a,uint32(aD+i4)))
*_u8(a,uint32(cw+i5))=uint8(pF)
pG=int32(*_u8(a,uint32(aD)))
*_u8(a,uint32(cw+i3))=uint8(pG)
i6=4
cx=eC+i6
if bi&-4!=cx{aD=aD-i6
eC=cx
goto dy
}
if i1==0{goto dx
}
i7=cx^ -1+eB
i8=cx
goto dv
cJ:pU= *_i32(a,uint32(bg)+4)
jf=Fn23307(m,d,cu+aX,aE,aF,cz,pU)
a=m.M
pV=m.ExcPending
if pV!=0{goto a
}
if jf!=0{j=jf
k=i
goto b
}
jg=cu+1
if jg==cn{goto ab
}
cu=jg
ex=aF+ex
goto cF
ae: *_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=jV
*_i32(a,uint32(b)+32)=8713303
jW=11
Fn22847(m,jW,9158234,b+32)
a=m.M
q6=m.ExcPending
if q6!=0{goto a
}
j=jW
k=i
goto b
di:jj=base.B2i32(I==0)
jk= *_i32(a,uint32(b)+232)
aG= *_i32(a,uint32(b)+228)
eK= *_i32(a,uint32(b)+236)
pX= *_i32(a,uint32(b)+384)
aH=ji
dz:jl=aH>>31
aI=aH^jl-jl
jm=aI+(b+308)
pY=int32(*_u8(a,uint32(jm)))
if pY!=0{goto af
}
if aH<0{goto dA
}
if aH!=0{goto ag
}
jo=0
w=pX
x=jo
ac=jo
dB:js=aI<<2
h= *_i32(a,uint32(js+(b+416)))
p4= *_i32(a,uint32(h)+64)
p5=int32(*_u8(a,uint32(h)+9))
eL= *_i32(a,uint32(h)+56)
p6=int32(*_u8(a,uint32(h)+12))
bj=int32(*_u16(a,uint32(h)+24))
if ac<x{goto dC
}
eN=bj
dD:cA=p4+w<<1
jv=ac+bj+p6
eO=w+x
if eO<jv{goto dE
}
cB=eN
dF:bk=p5+eL
qa=int32(*_u8(a,uint32(bk)+5))
qb=int32(*_u8(a,uint32(bk)+6))
eP=eL+qa<<8+qb
*_i32(a,uint32(b)+200)=eP
if uint32(eP)<uint32(cA){goto g
}
qc= *_i32(a,uint32(h)+60)
if uint32(qc)<uint32(eP){goto g
}
if x<ac{goto dG
}
eR=cB
dH:jy=int32(*_u8(a,uint32(h)+12))
if jy!=0{goto dI
}
cG=eR
dJ:qn= *_i32(a,uint32(h)+64)
qo=Fn23332(m,h,cA,b+200,qn+cG<<1,cG+x,w-cG,b+224)
a=m.M
qp=m.ExcPending
if qp!=0{goto a
}
if qo!=0{goto g
}
qq=0
*_u8(a,uint32(h)+12)=uint8(qq)
*_u16(a,uint32(h)+24)=uint16(w)
eV=8
qr=int32(uint32(w)>>(uint(eV)%32))
*_u8(a,uint32(bk)+3)=uint8(qr)
qs=int32(*_u8(a,uint32(h)+24))
*_u8(a,uint32(bk)+4)=uint8(qs)
qt= *_i32(a,uint32(b)+200)
jC=qt-eL
qu=jC<<(uint(eV)%32)|int32(uint32(jC&65280)>>(uint(eV)%32))
*_u16(a,uint32(bk)+5)=uint16(qu)
dK:qL=1
*_u8(a,uint32(jm))=uint8(qL)
qM= *_i32(a,uint32(b+320+js))
*_i32(a,uint32(h)+20)=a5-qM
af:jM=aH+1
if jM!=i{aH=jM
goto dz
}
goto dj
ag:jp=b+384+aI<<2
p1= *_i32(a,uint32(jp))
p2= *_i32(a,uint32(jp-4))
jq=p2+jj
if uint32(aI)<=uint32(t){goto dL
}
jr=ew
dM:w=p1-jq
x=jq
ac=jr
goto dB
dA:jn=aI<<2-4
pZ= *_i32(a,uint32(jn+(b+352)))
p0= *_i32(a,uint32(b+384+jn))
if pZ<p0{goto af
}
goto ag
dL:p3= *_i32(a,uint32(aI<<2+b+348))
jr=p3+jj
goto dM
dC:eM=Fn23331(m,h,ac,x-ac,b+224)
a=m.M
p7=m.ExcPending
if p7!=0{goto a
}
if bj<eM{goto dN
}
jt=bj<<1
if jt!=0{goto dO
}
dP:eN=bj-eM
goto dD
dN:jV=81124
goto ae
dO:ju= *_i32(a,uint32(h)+64)
base.MemoryCopy(m,ju,ju+eM<<1,jt)
goto dP
dE:p8=Fn23331(m,h,eO,jv-eO,b+224)
a=m.M
p9=m.ExcPending
if p9!=0{goto a
}
cB=eN-p8
goto dF
g:if w<=0{goto dQ
}
if w&1!=0{goto dR
}
jF=w
eW=x
dS:if w!=1{goto dT
}
dU:jL=Fn23329(m,b+224,x,w,h)
a=m.M
qK=m.ExcPending
if qK!=0{goto a
}
if jL!=0{j=jL
k=i
goto b
}
goto dK
dG:jw=ac-x
if w<jw{goto dV
}
cC=jw
dW:eQ= *_i32(a,uint32(h)+64)
jx=cB<<1
if jx!=0{goto dX
}
dY:qd=Fn23332(m,h,cA,b+200,eQ,x,cC,b+224)
a=m.M
qe=m.ExcPending
if qe!=0{goto a
}
if qd!=0{goto g
}
eR=cB+cC
goto dH
dV:cC=w
goto dW
dX:base.MemoryCopy(m,eQ+cC<<1,eQ,jx)
goto dY
dI:aJ=eR
eS=h+28
eT=jy
jz=0
dZ:qf=int32(*_u16(a,uint32(eS)))
cD=ac+qf
bl=cD-x
if bl<0{cE=aJ
cF=eT
goto ah
}
if w<=bl{cE=aJ
cF=eT
goto ah
}
qg= *_i32(a,uint32(h)+64)
eU=qg+bl<<1
if aJ<=bl{goto ai
}
jA=(aJ-bl)<<1
if jA==0{goto ai
}
base.MemoryCopy(m,eU+2,eU,jA)
ai:qh=int32(*_u16(a,uint32(eK+cD<<1)))
if qh==0{goto d0
}
d1:qk=Fn23332(m,h,cA,b+200,eU,cD,1,b+224)
a=m.M
ql=m.ExcPending
if ql!=0{goto a
}
if qk!=0{goto g
}
qm=int32(*_u8(a,uint32(h)+12))
cE=aJ+1
cF=qm
ah:jB=jz+1
if uint32(jB)<uint32(cF&255){aJ=cE
eS=eS+2
eT=cF
jz=jB
goto dZ
}
cG=cE
goto dJ
d0:qi=Fn23330(m,b+224,cD)
a=m.M
qj=m.ExcPending
if qj!=0{goto a
}
goto d1
dQ:jV=81202
goto ae
dR:jD=eK+x<<1
qv=int32(*_u16(a,uint32(jD)))
if qv==0{goto d2
}
d3:jE=1
jF=w-jE
eW=x+jE
goto dS
d2:qw= *_i32(a,uint32(jk+x<<2))
qx= *_i32(a,uint32(aG)+76)
qy=m.T0[qx].(func(*base.Module,int32,int32)int32)(m,aG,qw)
a=m.M
qz=m.ExcPending
if qz!=0{goto a
}
*_u16(a,uint32(jD))=uint16(qy)
goto d3
dT:jG=2
bm=eK+eW<<1
cH=jk+eW<<(uint(jG)%32)
jH=jF+jG
d4:qA=int32(*_u16(a,uint32(bm)))
if qA==0{goto d5
}
d6:jI=bm+2
qF=int32(*_u16(a,uint32(jI)))
if qF==0{goto d7
}
d8:jJ=2
jK=jH-jJ
if jJ<jK{bm=bm+4
cH=cH+8
jH=jK
goto d4
}
goto dU
d5:qB= *_i32(a,uint32(cH))
qC= *_i32(a,uint32(aG)+76)
qD=m.T0[qC].(func(*base.Module,int32,int32)int32)(m,aG,qB)
a=m.M
qE=m.ExcPending
if qE!=0{goto a
}
*_u16(a,uint32(bm))=uint16(qD)
goto d6
d7:qG= *_i32(a,uint32(cH+4))
qH= *_i32(a,uint32(aG)+76)
qI=m.T0[qH].(func(*base.Module,int32,int32)int32)(m,aG,qG)
a=m.M
qJ=m.ExcPending
if qJ!=0{goto a
}
*_u16(a,uint32(jI))=uint16(qI)
goto d8
o:cI=0
if v<=cI{am=cI
goto f
}
qX=int32(*_u8(a,uint32(y)+17))
if qX==0{am=cI
goto f
}
if ds!=0{am=cI
goto f
}
eX=b+416
jO=i
d9:jP= *_i32(a,uint32(eX))
qY= *_i32(a,uint32(jP)+56)
eY= *_i32(a,uint32(qY)+8)
jQ=8
qZ= *_i32(a,uint32(jP)+4)
Fn23220(m,y,int32(uint32((eY^base.I32_rotr(eY,int32(16)))&-16711936)>>(uint(jQ)%32))^base.I32_rotr(eY,jQ),5,qZ,b+460)
a=m.M
q0=m.ExcPending
if q0!=0{goto a
}
jR=jO-1
if jR!=0{eX=eX+4
jO=jR
goto d9
}
q1= *_i32(a,uint32(b)+460)
am=q1
goto f
dk:jS=v
goto dl
dn:e1= *_i32(a,uint32(eZ))
q2= *_i32(a,uint32(e1)+52)
q3= *_i32(a,uint32(e1)+4)
q4=Fn23266(m,q2,e1,q3)
a=m.M
q5=m.ExcPending
if q5!=0{goto a
}
e2=q4
goto do
aY:q8= *(*int32)(unsafe.Add(a,_consts[33]))
q9=m.T0[q8].(func(*base.Module,int32)int32)(m,e5)
a=m.M
ra=m.ExcPending
if ra!=0{goto a
}
rb=28166848
rc= *(*int32)(unsafe.Add(a,_consts[37]))
*(*int32)(unsafe.Add(a,_consts[37]))=rc-q9
rd=28166884
re= *(*int32)(unsafe.Add(a,_consts[38]))
*(*int32)(unsafe.Add(a,_consts[38]))=re-1
goto aZ
a1:cV= *_i32(a,uint32(bn)+20)
ri= *_i32(a,uint32(cV)+144)
*_i32(a,uint32(cV)+144)=bn
*_i32(a,uint32(bn)+16)=ri
rj= *_i32(a,uint32(cV)+128)
*_i32(a,uint32(cV)+128)=rj-1
goto H
a3:cW= *_i32(a,uint32(bo)+20)
rm= *_i32(a,uint32(cW)+144)
*_i32(a,uint32(cW)+144)=bo
*_i32(a,uint32(bo)+16)=rm
rn= *_i32(a,uint32(cW)+128)
*_i32(a,uint32(cW)+128)=rn-1
goto J
L:ry= *(*int32)(unsafe.Add(a,_consts[33]))
rz=m.T0[ry].(func(*base.Module,int32)int32)(m,K)
a=m.M
rA=m.ExcPending
if rA!=0{goto a
}
rB=28166856
rC= *(*int32)(unsafe.Add(a,_consts[34]))
*(*int32)(unsafe.Add(a,_consts[34]))=rC-rz
rD= *(*int32)(unsafe.Add(a,_consts[31]))
if rD!=0{goto ea
}
eb:rL= *(*int32)(unsafe.Add(a,_consts[32]))
m.T0[rL].(func(*base.Module,int32))(m,K)
a=m.M
rM=m.ExcPending
if rM!=0{goto a
}
goto K
ea:rE= *(*int32)(unsafe.Add(a,_consts[33]))
rF=m.T0[rE].(func(*base.Module,int32)int32)(m,K)
a=m.M
rG=m.ExcPending
if rG!=0{goto a
}
rH=28166848
rI= *(*int32)(unsafe.Add(a,_consts[37]))
*(*int32)(unsafe.Add(a,_consts[37]))=rI-rF
rJ=28166884
rK= *(*int32)(unsafe.Add(a,_consts[38]))
*(*int32)(unsafe.Add(a,_consts[38]))=rK-1
goto eb
aJ:cX= *_i32(a,uint32(bp)+20)
rP= *_i32(a,uint32(cX)+144)
*_i32(a,uint32(cX)+144)=bp
*_i32(a,uint32(bp)+16)=rP
rQ= *_i32(a,uint32(cX)+128)
*_i32(a,uint32(cX)+128)=rQ-1
goto aK
s:r3= *(*int32)(unsafe.Add(a,_consts[33]))
r4=m.T0[r3].(func(*base.Module,int32)int32)(m,q)
a=m.M
r5=m.ExcPending
if r5!=0{goto a
}
r6=28166856
r7= *(*int32)(unsafe.Add(a,_consts[34]))
*(*int32)(unsafe.Add(a,_consts[34]))=r7-r4
r8= *(*int32)(unsafe.Add(a,_consts[31]))
if r8!=0{goto ec
}
ed:sg= *(*int32)(unsafe.Add(a,_consts[32]))
m.T0[sg].(func(*base.Module,int32))(m,q)
a=m.M
sh=m.ExcPending
if sh!=0{goto a
}
goto r
ec:r9= *(*int32)(unsafe.Add(a,_consts[33]))
sa=m.T0[r9].(func(*base.Module,int32)int32)(m,q)
a=m.M
sb=m.ExcPending
if sb!=0{goto a
}
sc=28166848
sd= *(*int32)(unsafe.Add(a,_consts[37]))
*(*int32)(unsafe.Add(a,_consts[37]))=sd-sa
se=28166884
sf= *(*int32)(unsafe.Add(a,_consts[38]))
*(*int32)(unsafe.Add(a,_consts[38]))=sf-1
goto ed
}
func Fn23447(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var g,la,lb,lc,d,h,ld,fL,le,lf,fM,fN,df,fO,fP,lg int32
var fQ,fR,lh,b,li,b7,fS,lj,lk,fT,ll,lm,ln,lo,lp,fU int32
var fV,b8,lq,dg,dh,di,fW,lr,ls,fX,fY,lt,lu,lv,fZ,f0 int32
var lw,dj,f1,f2,lx,dk,ly,lz,f3,lA,lB,f4,lC,lD,v,T int32
var lE,lF,H,lG,lH,lI,lJ,lK,I,b9,ca,cb,lL,cc,lM,f5 int32
var bl,dl,dm,f6,dn,do,f7,au,j,dp,lN,lO,ag,aS,lP,f int32
var lQ,lR,f8,av,U,bm,dq,lS,f9,ga,gb,gc,lT,lU,lV,lW int32
var lX,gd,lY,e,lZ,ge,aw,dr,ds,dt,cd,l6,l7,l8,du,V int32
var ce,gf,gg,gh,dv,l9,gi,gj,cf,ma,gk,gl,gm,gn,mb,mc int32
var dw,dx,dy,gp,md,me,gq,gr,gs,gt,cg,gu,mf,mg,dz,dA int32
var dB,gv,mh,mi,gw,gx,W,mj,mk,ml,ch,gy,mm,mn,ci,dC int32
var gz,mo,mp,cj,dD,gA,mq,mr,ck,dE,gB,ms,mt,mu,mv,mw int32
var mx,dF,dG,dH,dI,dJ,my,gC,dK,dL,dM,dN,gD,dO,gE,mz int32
var mA,gF,mB,mC,mD,mE,mF,dP,mG,gG,gH,mH,gI,mI,aT,gJ int32
var ax,cl,aU,mJ,mK,gK,gL,cm,gM,dQ,cn,mL,mM,gN,mN,dR int32
var mO,dS,mP,gO,gP,mQ,mR,mS,co,gQ,bn,gR,gS,mT,gT,aV int32
var cp,mU,mV,cq,dT,gU,gV,gW,dU,gX,gY,dV,gZ,mW,mX,g0 int32
var g1,g2,g3,g4,g5,g6,cr,mY,mZ,dW,dX,dY,g7,m0,m1,g8 int32
var g9,dZ,m2,m3,ha,bo,d0,aW,hb,d1,hc,hd,m4,m5,he,d2 int32
var hf,hg,d3,d4,d5,d6,hh,m6,m7,hi,hj,ay,az,hk,d7,d8 int32
var cs,d9,hl,hm,ea,hn,ho,hp,eb,hq,m8,m9,hr,hs,ht,hu int32
var hv,hw,hx,ct,na,nb,ec,ed,ee,hy,nc,nd,hz,hA,ef,hB int32
var bp,cu,hC,hD,eg,hE,bq,ne,nf,ng,hF,nh,eh,ei,ej,hG int32
var ni,nj,hH,nk,hI,hJ,hK,nl,aX,hL,ek,el,hM,w,hN,hO int32
var B,cv,aY,hP,nm,nn,hQ,hR,no,hS,np,nq,hT,em,en,hU int32
var nr,hV,ns,nt,hW,nu,nv,nw,eo,hX,hY,nx,ny,ep,nz,nA int32
var hZ,cw,cx,eq,h0,h1,er,h2,h3,br,es,nB,h4,et,nC,nD int32
var nE,h5,nF,bs,eu,h6,cy,nG,h7,ev,nH,h8,h9,ew,nI,ia int32
var cz,k,aZ,ib,X,bt,ic,nJ,nK,ex,ey,nL,nM,nN,id,ie int32
var ig,ih,ii,bu,aA,aB,aC,nO,ah,bv,c,ij,cA,nP,ik,x int32
var l,il,J,K,cB,nQ,nR,nS,nT,bw,im,in,a0,ez,C,nU int32
var nV,io,nW,nX,nY,s,nZ,ip,n0,n1,n2,iq,n3,ir,aD,n4 int32
var is,n5,it,iu,iv,iw,n6,n7,n8,t,n9,ix,oa,ob,oc,iy int32
var od,oe,ai,aj,of,iz,og,oh,o,eA,eB,iA,iB,iC,oi,oj int32
var cC,ok,ol,om,eC,on,oo,op,oq,eD,or,n,os,iD,ot,ou int32
var ov,iE,ow,iF,ox,oy,oz,oA,eE,oB,oC,oD,oE,eF,aE,iG int32
var oF,cD,oG,eG,oH,bx,cE,by,oI,oJ,iH,a1,eH,iI,oK,oL int32
var iJ,eI,oM,oN,oO,oP,bz,iK,oQ,oR,iL,oS,oT,eJ,oU,oV int32
var oW,oX,bA,iM,eK,oY,eL,oZ,o0,o1,o2,bB,iN,iO,eM,o3 int32
var o4,eN,eO,o5,o6,o7,o8,bC,iP,iQ,eP,o9,pa,pb,pc,bD int32
var iR,pd,iS,pe,pf,cF,pg,ph,pi,pj,eQ,pk,iT,pl,pm,cG int32
var iU,iV,pn,eR,po,pp,pq,pr,bE,eS,ps,pt,pu,pv,bF,iW int32
var eT,pw,px,py,pz,bG,cH,pA,pB,cI,pC,iX,pD,pE,pF,cJ int32
var eU,bH,iY,eV,pG,pH,pI,pJ,bI,iZ,pK,cK,pL,pM,pN,pO int32
var cL,eW,pP,pQ,pR,pS,i0,cM,pT,pU,pV,pW,i1,pX,i2,i3 int32
var eX,pY,pZ,i4,eY,p0,p1,p2,p3,bJ,i5,cN,p4,p5,p6,i6 int32
var p7,i7,p8,p9,qa,cO,qb,cP,qc,cQ,qd,qe,qf,qg,cR,eZ int32
var qh,qi,qj,qk,i8,cS,ql,qm,qn,qo,i9,qp,ja,jb,e0,qq int32
var qr,qs,qt,jc,Y,qu,qv,qw,qx,qy,e1,qz,qA,Z,qB,jd int32
var qC,qD,e2,qE,qF,je,qG,a2,e3,jf,jg,cT,bK,e4,qH,jh int32
var aF,e5,qI,qJ,qK,qL,ji,qM,e6,qN,qO,cU,qP,jj,ak,aa int32
var L,cV,ab,al,N,e7,jk,jl,jm,jn,jo,jp,jq,jr,js,jt int32
var ju,jv,jw,jx,jy,qQ,a3,qR,qS,qT,aG,e8,ac,qU,e9,qV int32
var bL,aH,bM,fa,jz,jA,qW,fb,qX,jB,am,u,O,D,an,ao int32
var P,ad,ap,ae,aq,qY,aI,fc,jC,fd,qZ,q0,q1,jD,jE,q2 int32
var q3,q4,jF,q5,q6,jG,q7,q8,jH,q9,ra,jI,rb,rc,rd,re int32
var jJ,fe,ff,af,bN,i,E,aJ,a4,a5,y,bO,bP,a6,bQ,jK int32
var rf,fg,rg,rh,ri,rj,cW,rk,rl,rm,jL,rn,ro,rp,jM,rq int32
var rr,rs,jN,jO,jP,rt,ru,rv,ar,rw,rx,cX,fh,cY,ry,rz int32
var jQ,rA,rB,rC,rD,rE,rF,rG,rH,rI,rJ,rK,rL,rM,fi,rN int32
var rO,rP,rQ,p,aK,rR,rS,rT,rU,rV,rW,rX,jR,rY,rZ,r0 int32
var jS,jT,z,fj,cZ,c0,r1,c1,a7,jU,jV,r2,c2,c3,c4,r3 int32
var r4,r5,fk,fl,jW,jX,fm,jY,jZ,r6,j0,j1,j2,c5,r7,r8 int32
var c6,j3,j4,r9,sa,sb,j5,j6,sc,sd,se,j7,sf,sg,j8,sh int32
var q,fn,fo,a8,j9,aL,si,fp,sj,ka,sk,sl,sm,c7,kb,sn int32
var kc,fq,kd,so,sp,sq,sr,ss,st,su,aM,as,ke,kf,kg,kh int32
var sv,sw,sx,sy,sz,sA,sB,sC,sD,ki,a9,c8,fr,fs,c9,sE int32
var kj,sF,sG,sH,sI,da,bR,kk,kl,sJ,sK,km,sL,sM,sN,sO int32
var sP,sQ,sR,sS,sT,sU,kn,sV,sW,sX,ko,kp,sY,ft,sZ,s0 int32
var db,fu,kq,fv,kr,ks,kt,ku,fw,kv,s1,s2,kw,kx,ky,kz int32
var kA,kB,kC,dc,s3,s4,fx,fy,fz,kD,s5,s6,kE,kF,fA,kG int32
var bS,kH,kI,fB,kJ,bT,s7,s8,s9,kK,ta,fC,fD,fE,kL,tb int32
var tc,kM,td,kN,kO,dd,te,kP,tf,tg,th,ti,tj,tk,tl,de int32
var kQ,kR,kS,bU,tm,tn,kT,kU,to,tp,kV,tq,tr,ts,kW,kX int32
var tt,kY,tu,tv,tw,kZ,tx,k0,k1,k2,ty,bV,ba,bW,bX,bY int32
var bZ,b0,b1,tz,tA,tB,tC,tD,tE,tF,tG,tH,tI,tJ,tK,tL int32
var tM,bb,bc,bd,be,bf,bg,bh,b2,aN,aO,aP,aQ,aR,at,b3 int32
var b4,b5,b6,Q,r,tN,tO,tP,tQ,tR,tS,tT,k3,k4,k5,k6 int32
var fF,k7,tU,tV,tW,tX,tY,tZ,t0,t1,t2,t3,R,F,G,S int32
var A,t4,t5,t6 int32
var fG,fH,k8,k9,fI,fJ,bi,bj,bk,fK int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=mQ,nm,nu,oN,oV,o0,o6,pa,pl,pp,pt,px,pH,p1,p8,qz
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=qC,qK,q2,q5,rb,rd,ri,rl,rq,rt,rw,ry,rA,rC,rE,rG
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=rI,rK,rP,rS,rU,sa,sd,sk,so,st,sA,sC,sN,sP,sT,sV
_,_,_,_,_=tv,tz,tF,tY,t0
g=0
la=m.G0
lb=m.G4
if la-lb<65536{goto aT
}
lc=m.G0
d=lc-128
m.G0=d
*_i32(a,uint32(d)+52)=0
h= *_i32(a,uint32(l0))
ld= *_i32(a,uint32(l0)+40)
if ld!=0{R=l1
F=l2
G=l3
S=d
A=h
goto b
}
fL=l1+52
le= *_i32(a,uint32(l1)+8)
lf=int32(*_u8(a,uint32(l1)+23))
if lf&1!=0{goto aU
}
fR=fL
aV:lh= *_i32(a,uint32(fR))
b=Fn23040(m,l0,0,le,lh)
a=m.M
li=m.ExcPending
if li!=0{goto a
}
b7= *_i32(a,uint32(l1)+16)
if b7==0{goto R
}
fS= *_i32(a,uint32(l0))
lj= *_i32(a,uint32(fS)+528)
if lj==0{goto aW
}
aX:Fn22849(m,fS,b7)
a=m.M
ll=m.ExcPending
if ll!=0{goto a
}
R: *_i32(a,uint32(l1)+16)=b
lm=int32(*_u16(a,uint32(l1)+21))
ln=lm|1024
*_u16(a,uint32(l1)+21)=uint16(ln)
if b==0{R=l1
F=l2
G=l3
S=d
A=h
goto b
}
lo= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=lo+1
lp=int32(*_u8(a,uint32(l1)+21))
if lp&2==0{goto S
}
fU= *_i32(a,uint32(l1)+40)
fV= *_i32(a,uint32(b)+8)
if fV!=0{goto aY
}
aZ: *_i32(a,uint32(d)+36)=0
*_i32(a,uint32(d)+32)=fU
Fn22913(m,l0,8621073,d+32)
a=m.M
lt=m.ExcPending
if lt!=0{goto a
}
lu=int32(*_u16(a,uint32(l0)+27))
lv=lu|256
*_u16(a,uint32(l0)+27)=uint16(lv)
R=l1
F=l2
G=l3
S=d
A=h
b:Fn23321(m,A,R)
a=m.M
t4=m.ExcPending
if t4!=0{goto a
}
if F!=0{goto a0
}
a1:if G!=0{goto a2
}
T:m.G0=S+128
return
aT:base.Wasm_trap_unreachable()
for{}
aU:fM= *_i32(a,uint32(h)+16)
fN= *_i32(a,uint32(fL))
if fN==0{goto a3
}
df=fM+12
fO= -1
a4:fP=fO+1
lg= *_i32(a,uint32(df))
if fN!=lg{df=df+16
fO=fP
goto a4
}
fQ=fP
a5:fR=fM+fQ<<4
goto aV
a3:fQ= -32768
goto a5
a:return
aW:lk= *_i32(a,uint32(b7)+24)
fT=lk-1
*_i32(a,uint32(b7)+24)=fT
if fT!=0{goto R
}
goto aX
S:fZ= *_i32(a,uint32(l0))
f0= *_i32(a,uint32(b)+60)
if f0==0{goto a6
}
lw= *_i32(a,uint32(fZ)+16)
dj=lw+12
f1= -1
a7:f2=f1+1
lx= *_i32(a,uint32(dj))
if f0!=lx{dj=dj+16
f1=f2
goto a7
}
dk=f2
a8:ly= *_i32(a,uint32(b)+56)
if ly==0{goto a9
}
ba:lB=int32(*_u8(a,uint32(l0)+27))
if lB&1==0{goto bb
}
U:f4=0
*_i32(a,uint32(d)+56)=f4
v=f4
bc:T=int32(*_u8(a,uint32(b)+43))
lE= *_i32(a,uint32(l1))
if 2<=lE{goto bd
}
H=g
be:if T!=1{goto bf
}
bg:lH=Fn23511(m,l0,b)
a=m.M
lI=m.ExcPending
if lI!=0{goto a
}
if lH!=0{R=l1
F=l2
G=l3
S=d
A=h
goto b
}
bh:lJ=Fn23576(m,l0,b,v)
a=m.M
lK=m.ExcPending
if lK!=0{goto a
}
if lJ!=0{R=l1
F=l2
G=l3
S=d
A=h
goto b
}
I= *_i32(a,uint32(l0)+44)
b9=I+1
*_i32(a,uint32(l0)+44)=b9
ca= *_i32(a,uint32(b)+8)
cb=0
lL=int32(*_u8(a,uint32(b)+28))
if lL&128==cb{bl=g
goto V
}
if ca==0{goto bi
}
cc=ca
bj:lM=int32(*_u16(a,uint32(cc)+55))
if lM&3==2{bl=cc
goto V
}
f5= *_i32(a,uint32(cc)+20)
if f5!=0{cc=f5
goto bj
}
bl=0
V:if ca==0{goto bk
}
dl=ca
dm=cb
f6=I
bl:if dl==bl{goto bm
}
dn=f6
bn:do=dm+1
f7= *_i32(a,uint32(dl)+20)
if f7!=0{dl=f7
dm=do
f6=dn
goto bl
}
*_i32(a,uint32(l0)+44)=do+b9
au=do
j=bl
dp=dn
W:if l5!=0{goto bo
}
ag=dp
aS=b9
bp: *_i32(a,uint32(l1)+24)=ag
lP=int32(*_i16(a,uint32(b)+34))
f=Fn22872(m,h,base.I64_extend_i32_u(au+(au+lP)<<2+6))
a=m.M
lQ=m.ExcPending
if lQ!=0{goto a
}
if f==0{R=l1
F=l2
G=l3
S=d
A=h
goto b
}
lR=int32(*_i16(a,uint32(b)+34))
f8=2
av=f+lR<<(uint(f8)%32)
U=av+au<<(uint(f8)%32)+4
bm=au+1
dq=0
lS=base.B2i32(bm==dq)
if lS==dq{goto bq
}
br:f9=0
*_u8(a,uint32(bm+U))=uint8(f9)
ga=int32(*_i16(a,uint32(b)+34))
if ga<=f9{goto X
}
gb=ga<<2
if gb==0{goto X
}
base.MemoryFill(m,f,int32(255),gb)
X:fG=0
*_i64(a,uint32(d)+80)=fG
*_i64(a,uint32(d)+88)=fG
*_i64(a,uint32(d)+72)=fG
*_i32(a,uint32(d)+68)=l5
*_i32(a,uint32(d)+64)=l1
*_i32(a,uint32(d)+84)=512
*_i32(a,uint32(d)+60)=l0
gc= *_i32(a,uint32(l0)+8)
if gc==0{goto bs
}
e=gc
bt:lZ= *_i32(a,uint32(l2))
if lZ<=0{goto bu
}
ge=l2+8
aw=g
dr=g
ds= -1
dt=g
cd=g
bv:if H==0{goto bw
}
bx:du=ge+aw<<4
V= *_i32(a,uint32(du)+4)
ce=0
if V==ce{cf=ce
goto Y
}
gf=int32(*_u8(a,uint32(V)))
if gf==0{cf=ce
goto Y
}
gg=gf
gh=ce
dv=V+1
by:l9=int32(*_u8(a,uint32(gg&255)+uint32(_consts[39])))
gi=l9+gh
gj=int32(*_u8(a,uint32(dv)))
if gj!=0{gg=gj
gh=gi
dv=dv+1
goto by
}
cf=gi
Y:ma=int32(*_u16(a,uint32(b)+34))
gk=cf&255
gl= *_i32(a,uint32(b)+4)
gm=int32(*_u8(a,uint32(b+cf&15)+64))
gn=gl+gm*12
mb=int32(*_u8(a,uint32(gn)+7))
if gk!=mb{goto Z
}
mc= *_i32(a,uint32(gn))
dw=mc
dx=V
bz:dy=int32(*_u8(a,uint32(dw)))
gp=int32(*_u8(a,uint32(dx)))
if dy==gp{goto bA
}
md=int32(*_u8(a,uint32(dy)+uint32(_consts[39])))
me=int32(*_u8(a,uint32(gp)+uint32(_consts[39])))
if md!=me{goto Z
}
bB:gq=1
dw=dw+gq
dx=dx+gq
goto bz
aY:b8=fV
bC:lq= *_i32(a,uint32(b8))
dg=lq
dh=fU
bD:di=int32(*_u8(a,uint32(dg)))
fW=int32(*_u8(a,uint32(dh)))
if di==fW{goto bE
}
lr=int32(*_u8(a,uint32(di)+uint32(_consts[39])))
ls=int32(*_u8(a,uint32(fW)+uint32(_consts[39])))
if lr!=ls{goto bF
}
bG:fX=1
dg=dg+fX
dh=dh+fX
goto bD
bF:fY= *_i32(a,uint32(b8)+20)
if fY!=0{b8=fY
goto bC
}
goto aZ
bE:if di!=0{goto bG
}
*_i32(a,uint32(l1)+44)=b8
goto S
a6:dk= -32768
goto a8
bb:lC=Fn23574(m,l0,b,130,l2,d+56)
a=m.M
lD=m.ExcPending
if lD!=0{goto a
}
v=lC
goto bc
a9:lz= *_i32(a,uint32(fZ)+16)
f3= *_i32(a,uint32(lz)+28)
if f3==0{goto U
}
lA= *_i32(a,uint32(f3)+48)
if lA==0{goto U
}
goto ba
bd:lF= *_i32(a,uint32(l2))
H=lF
goto be
bf:lG=int32(*_i16(a,uint32(b)+34))
if 0<lG{goto bh
}
goto bg
bi:au=cb
j=g
dp=I
goto W
bk:au=cb
j=bl
dp=I
goto W
bm:dn=dm+b9
goto bn
bo: *_i32(a,uint32(l0)+44)=I
lN= *_i32(a,uint32(l5)+44)
lO= *_i32(a,uint32(l5)+40)
ag=lO
aS=lN
goto bp
bq:base.MemoryFill(m,U,int32(1),bm)
goto br
aa:tU= *(*int32)(unsafe.Add(a,_consts[31]))
if tU!=0{goto bH
}
bI:t2= *(*int32)(unsafe.Add(a,_consts[32]))
m.T0[t2].(func(*base.Module,int32))(m,fF)
a=m.M
t3=m.ExcPending
if t3!=0{goto a
}
R=k3
F=k4
G=k5
S=k6
A=k7
goto b
ab:tN= *_i32(a,uint32(r)+356)
if uint32(tN)<=uint32(Q){goto ac
}
tO= *_i32(a,uint32(r)+348)
if uint32(tO)<=uint32(Q){goto bJ
}
tQ= *_i32(a,uint32(r)+352)
if uint32(Q)<uint32(tQ){goto ac
}
tR= *_i32(a,uint32(r)+336)
*_i32(a,uint32(Q))=tR
*_i32(a,uint32(r)+336)=Q
R=b3
F=b4
G=b5
S=b6
A=r
goto b
d:if at==0{k3=aN
k4=aO
k5=aP
k6=aQ
fF=aR
k7=at
goto aa
}
b3=aN
b4=aO
b5=aP
b6=aQ
Q=aR
r=at
goto ab
bs:lT= *_i32(a,uint32(l0)+120)
if lT!=0{goto ad
}
lU= *_i32(a,uint32(l0))
lV=int32(*_u8(a,uint32(lU)+80))
if lV&8!=0{goto ad
}
lW=int32(*_u16(a,uint32(l0)+27))
lX=lW|128
*_u16(a,uint32(l0)+27)=uint16(lX)
ad:gd=Fn23043(m,l0)
a=m.M
lY=m.ExcPending
if lY!=0{goto a
}
if gd==0{aN=l1
aO=l2
aP=l3
aQ=d
aR=f
at=h
goto d
}
e=gd
goto bt
ae:aU=ax+cl
mJ=int32(*_u8(a,uint32(b)+28))
if mJ&96==0{goto af
}
mK=int32(*_u16(a,uint32(b)+34))
gK=mK
bK:if base.I32_extend16_s(gK)<=0{goto af
}
gL=0
cm=f
gM=gL
dQ=8
cn=gL
bL:mL= *_i32(a,uint32(cm))
if 0<=mL{bn=cn
goto r
}
mM= *_i32(a,uint32(b)+4)
gN=mM+dQ
mN=int32(*_u8(a,uint32(gN+2)))
if mN&96==0{bn=cn
goto r
}
dR=int32(*_u16(a,uint32(gN)))
if dR==0{goto s
}
mO=int32(*_u8(a,uint32(b)+43))
if mO!=0{goto s
}
dS= *_i32(a,uint32(b)+52)
if dS==0{goto s
}
mP= *_i32(a,uint32(dS))
if dR<=mP{goto bM
}
s:co=0
ag:if ax&255!=0{goto bN
}
gQ=co&65533
bO:if gQ&65535==0{bn=cn
goto r
}
*_i32(a,uint32(cm))=99999
bn=1
r:gR=gM+1
gS=int32(*_i16(a,uint32(b)+34))
if gR<gS{cm=cm+4
gM=gR
dQ=dQ+12
cn=bn
goto bL
}
if bn!=0{gK=gS
goto bK
}
af:mT=int32(*_u8(a,uint32(b)+43))
if mT==1{goto bP
}
k8=0
bQ: *_i64(a,uint32(l1)+32)=k8
gT=base.B2i32(l4==5)
aV=aU&255
cp=0
mU= *_i32(a,uint32(l0))
k9= *_i64(a,uint32(mU)+32)
if k9&16384==0{goto t
}
mV=int32(*_u8(a,uint32(b)+43))
if mV!=0{goto t
}
if f==0{goto bR
}
ha= *_i32(a,uint32(b)+48)
if ha==0{goto bS
}
bo=ha
d0=cp
aW=1
bT:hb= *_i32(a,uint32(bo)+20)
if hb<=0{ay=d0
az=aW
goto j
}
d1=bo+36
hc=hb
bU:hd= *_i32(a,uint32(d1))
m4= *_i32(a,uint32(f+hd<<2))
if 0<=m4{goto ah
}
if aV!=0{goto bV
}
bW:he=hc-1
if he!=0{d1=d1+8
hc=he
goto bU
}
ay=d0
az=aW
j:hk= *_i32(a,uint32(bo)+4)
if hk!=0{bo=hk
d0=ay
aW=az
goto bT
}
d7=ay
d8=az
bX:cs= *_i32(a,uint32(b)+60)
d9= *_i32(a,uint32(b))
hl=int32(*_u8(a,uint32(d9)))
if hl!=0{goto bY
}
eb=cp
bZ:hq= *_i32(a,uint32(cs)+68)
if hq!=0{goto b0
}
hs=cs+60
ht=cs- -64
b1:hu=28167332
hv= *_i32(a,uint32(hs))
if hv==0{ef=hu
goto u
}
hw=ht
hx=hv
b2:ct= *_i32(a,uint32(hw))
na= *_i32(a,uint32(ct)+16)
if eb!=na{goto ai
}
nb= *_i32(a,uint32(ct)+12)
ec=nb
ed=d9
b3:ee=int32(*_u8(a,uint32(ec)))
hy=int32(*_u8(a,uint32(ed)))
if ee==hy{goto b4
}
nc=int32(*_u8(a,uint32(ee)+uint32(_consts[39])))
nd=int32(*_u8(a,uint32(hy)+uint32(_consts[39])))
if nc!=nd{goto ai
}
b5:hz=1
ec=ec+hz
ed=ed+hz
goto b3
bu:aT=g
gJ= -1
ax=g
cl=g
goto ae
b6:aT=dK
gJ=dL
ax=dM
cl=dN
goto ae
bw:l6= *_i32(a,uint32(ge+aw<<4))
l7=Fn23490(m,d+60,l6)
a=m.M
l8=m.ExcPending
if l8!=0{goto a
}
if l7!=0{aN=l1
aO=l2
aP=l3
aQ=d
aR=f
at=h
goto d
}
goto bx
aj:dO= *_i32(a,uint32(l0))
gE= *_i32(a,uint32(dO)+364)
if gE==0{goto k
}
mz=int32(*_u8(a,uint32(dO)+181))
if mz!=0{goto k
}
mA=int32(*_u8(a,uint32(l0)+220))
if mA!=0{goto k
}
gF=23
mB= *_i32(a,uint32(dO)+368)
mC= *_i32(a,uint32(b))
mD= *_i32(a,uint32(h)+16)
mE= *_i32(a,uint32(mD+dk<<4))
mF= *_i32(a,uint32(l0)+260)
dP=m.T0[gE].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,mB,gF,mC,gD,mE,mF)
a=m.M
mG=m.ExcPending
if mG!=0{goto a
}
if dP==1{goto b7
}
if dP&-3==0{goto b8
}
gG=1
gH=8720278
b9:Fn22913(m,l0,gH,0)
a=m.M
mH=m.ExcPending
if mH!=0{goto a
}
*_i32(a,uint32(l0)+12)=gG
b3=l1
b4=l2
b5=l3
b6=d
Q=f
r=h
goto ab
v: *_i32(a,uint32(f+W<<2))=aw
my= *_i32(a,uint32(dF+W*12))
gC=W
dK=dG
dL=dH
dM=dI
dN=dJ
gD=my
goto aj
ca:if 0<=W{goto cb
}
if j!=0{goto ak
}
ci=0
cc:dC=int32(*_u8(a,uint32(ci+V)))
gz=int32(*_u8(a,uint32(ci)+uint32(_consts[40])))
if dC==gz{goto cd
}
mo=int32(*_u8(a,uint32(dC)+uint32(_consts[39])))
mp=int32(*_u8(a,uint32(gz)+uint32(_consts[39])))
if mo==mp{goto al
}
cj=0
ce:dD=int32(*_u8(a,uint32(cj+V)))
gA=int32(*_u8(a,uint32(cj)+uint32(_consts[41])))
if dD==gA{goto cf
}
mq=int32(*_u8(a,uint32(dD)+uint32(_consts[39])))
mr=int32(*_u8(a,uint32(gA)+uint32(_consts[39])))
if mq==mr{goto am
}
ck=0
cg:dE=int32(*_u8(a,uint32(ck+V)))
gB=int32(*_u8(a,uint32(ck)+uint32(_consts[42])))
if dE==gB{goto ch
}
ms=int32(*_u8(a,uint32(dE)+uint32(_consts[39])))
mt=int32(*_u8(a,uint32(gB)+uint32(_consts[39])))
if ms!=mt{goto ak
}
ci:ck=ck+1
goto cg
w:goto ca
Z:gr=1
gs=base.I32_extend16_s(ma)
if gs<=gr{goto cj
}
gt=gs
ck:cg=0
cl:gu=gl+cg*12
mf=int32(*_u8(a,uint32(gu)+7))
if mf!=gk{goto an
}
mg= *_i32(a,uint32(gu))
dz=mg
dA=V
cm:dB=int32(*_u8(a,uint32(dz)))
gv=int32(*_u8(a,uint32(dA)))
if dB==gv{goto cn
}
mh=int32(*_u8(a,uint32(dB)+uint32(_consts[39])))
mi=int32(*_u8(a,uint32(gv)+uint32(_consts[39])))
if mh!=mi{goto an
}
co:gw=1
dz=dz+gw
dA=dA+gw
goto cm
bA:if dy!=0{goto bB
}
W=gm
goto w
cj:gt=gr
goto ck
cp:W= -1
goto w
an:gx=cg+1
if gx!=gt{cg=gx
goto cl
}
goto cp
cn:if dB!=0{goto co
}
W=cg
goto w
cb:mj=int32(*_i16(a,uint32(b)+32))
if mj==W{goto cq
}
ch= *_i32(a,uint32(b)+4)
gy=int32(*_u16(a,uint32(ch+W*12)+10))
if j==0{goto ao
}
if gy&1==0{goto ao
}
dF=ch
dG=dr
dH=ds
dI=dt
dJ=1
goto v
cq:mk= *_i32(a,uint32(b)+4)
ml= *_i32(a,uint32(du))
dF=mk
dG=ml
dH=aw
dI=1
dJ=cd
goto v
ao:if gy&96==0{dF=ch
dG=dr
dH=ds
dI=dt
dJ=cd
goto v
}
mm= *_i32(a,uint32(ch+W*12))
*_i32(a,uint32(d))=mm
Fn22913(m,l0,9590444,d)
a=m.M
mn=m.ExcPending
if mn!=0{goto a
}
aN=l1
aO=l2
aP=l3
aQ=d
aR=f
at=h
goto d
ak: *_i32(a,uint32(d)+16)=V
Fn22913(m,l0,8625481,d+16)
a=m.M
mv=m.ExcPending
if mv!=0{goto a
}
mw=int32(*_u16(a,uint32(l0)+27))
mx=mw|256
*_u16(a,uint32(l0)+27)=uint16(mx)
aN=l1
aO=l2
aP=l3
aQ=d
aR=f
at=h
goto d
al:ci=ci+1
goto cc
x:mu= *_i32(a,uint32(du))
gC= -1
dK=mu
dL=aw
dM=1
dN=cd
gD=9313160
goto aj
cd:if dC==0{goto x
}
goto al
am:cj=cj+1
goto ce
cf:if dD==0{goto x
}
goto am
ch:if dE!=0{goto ci
}
goto x
k:gI=aw+1
mI= *_i32(a,uint32(l2))
if gI<mI{aw=gI
dr=dK
ds=dL
dt=dM
cd=dN
goto bv
}
goto b6
b8:if dP!=2{goto k
}
*_i32(a,uint32(f+gC<<2))= -1
goto k
b7:gG=gF
gH=9021922
goto b9
bM:gO= *_i32(a,uint32(dS+dR<<4-8))
fH=0
*_i64(a,uint32(d)+96)=fH
*_i64(a,uint32(d)+112)=fH
*_i64(a,uint32(d)+104)=fH
*_i32(a,uint32(d)+120)=f
*_i32(a,uint32(d)+100)=15641
gP=0
if gO==gP{co=gP
goto ag
}
mQ=Fn23462(m,d+96,gO)
a=m.M
mR=m.ExcPending
if mR!=0{goto a
}
mS=int32(*_u16(a,uint32(d)+116))
co=mS
goto ag
bN:gQ=co
goto bO
bP:k8= -1
goto bQ
y:hN= *_i32(a,uint32(b)+8)
if hN==0{goto cr
}
hO=0
B=hN
cv=hO
aY=gT
cs:if base.B2i32(aV!=hO)|base.B2i32(1<uint32(w))|base.B2i32(B==j)==0{goto ct
}
cu:no= *_i32(a,uint32(l0)+48)
hS=no+1
np=int32(*_u16(a,uint32(B)+52))
*_i32(a,uint32(l0)+48)=hS+np
cw=hS
cx=aY
ap:if cw!=0{h1=cw
er=cx
goto cv
}
eq=cx
aq:h0=0
*_u8(a,uint32(U+cv)+1)=uint8(h0)
h1=h0
er=eq
cv: *_i32(a,uint32(av+cv<<2))=h1
h2=cv+1
h3= *_i32(a,uint32(B)+20)
if h3!=0{B=h3
cv=h2
aY=er
goto cs
}
br=h2
es=er
cw:nB= *_i32(a,uint32(l0)+48)
h4=nB+1
*_i32(a,uint32(l0)+48)=h4
et=av+br<<2
*_i32(a,uint32(et))=h4
*_i32(a,uint32(d)+52)=es
if es==0{goto ar
}
if bm==dq{goto ar
}
base.MemoryFill(m,U,int32(1),bm)
ar:nC=int32(*_u8(a,uint32(l0)+18))
if nC==0{goto cx
}
cy:h5=0
Fn23485(m,l0,base.B2i32(v|w!=h5),dk)
a=m.M
nF=m.ExcPending
if nF!=0{goto a
}
bs=0
eu=int32(*_u8(a,uint32(b)+43))
if eu!=1{goto cz
}
cz=bs
k=h5
aZ=bs
ib=bs
X=bs
cA:if T!=2{goto cB
}
ic= *_i32(a,uint32(l0)+260)
nJ= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+260)=nJ
if H!=0{goto cC
}
Fn23577(m,l0,b,l3,ag)
a=m.M
nK=m.ExcPending
if nK!=0{goto a
}
ex=ic
ey=l0
cD:nL=Fn23490(m,d+60,l3)
a=m.M
nM=m.ExcPending
if nM!=0{goto a
}
if nL!=0{goto cE
}
nN=int32(*_u8(a,uint32(b)+43))
id=nN
ie=1
ig=ex
ih=ey
cF:ii=id
bu=ie
aA=ih
aB=ig
cG:if ii&255==1{goto cH
}
qt= *_i32(a,uint32(l0)+64)
jc=1
Y=qt-jc
*_i32(a,uint32(l0)+64)=Y
qu=int32(*_u8(a,uint32(h)+36))
if qu&jc==0{Z=g
goto l
}
qv= *_i32(a,uint32(l0)+124)
if qv!=0{Z=g
goto l
}
qw=int32(*_u8(a,uint32(l0)+18))
if qw!=0{Z=g
goto l
}
if l5!=0{Z=g
goto l
}
qx=int32(*_u16(a,uint32(l0)+27))
if qx&8!=0{Z=g
goto l
}
qy= *_i32(a,uint32(l0)+48)
e1=qy+1
*_i32(a,uint32(l0)+48)=e1
qz=Fn23355(m,e,73,0,e1)
a=m.M
qA=m.ExcPending
if qA!=0{goto a
}
Z=e1
l:if bu==0{goto as
}
qB=int32(*_u8(a,uint32(b)+28))
if qB&128!=0{goto as
}
jd=0
qC=Fn23356(m,e,77,jd,cz,k)
a=m.M
qD=m.ExcPending
if qD!=0{goto a
}
e2= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=e2+1
qE=Fn23356(m,e,120,e2,0,cz)
a=m.M
qF=m.ExcPending
if qF!=0{goto a
}
ak=g
aa=jd
L=ag
cV=br
ab=e2
al=qE
N=g
at:if H==0{goto cI
}
e7=aa
jk=L
jl=cV
jm=base.I32_extend16_s(N)
jn=ab
jo=N
cJ:jp= *_i32(a,uint32(l0)+120)
if jp!=0{goto cK
}
jq=l0
cL:jr=1
*_u8(a,uint32(jq)+20)=uint8(jr)
af=e7
bN=e7
i=jk
E=g
aJ=jl
a4=jm
a5=H
y=jn
bO=g
bP=jo
a6=1
bQ=jr
z:jK=0
if l5!=0{goto cM
}
if base.B2i32(E!=2)&bu!=0{goto cN
}
cO:if T==2{goto n
}
fg=0
*_i32(a,uint32(d)+96)=fg
*_i32(a,uint32(d)+48)=fg
if E==fg{goto au
}
if 0<=a5{goto cP
}
cQ:if 0<=aJ{goto cR
}
cS:if E!=2{goto au
}
if 0<au+(aJ^-1)>>31{goto cT
}
au:ri=Fn23580(m,l0,b,116,0,I,U,d+96,d+48)
a=m.M
rj=m.ExcPending
if rj!=0{goto a
}
n:if E!=0{goto cU
}
if j|a6!=0{goto cV
}
rK=Fn23355(m,e,36,y,Y)
a=m.M
rL=m.ExcPending
if rL!=0{goto a
}
rM= *_i32(a,uint32(l0)+64)
fi=rM-1
*_i32(a,uint32(l0)+64)=fi
rN=Fn23355(m,e,137,y,k)
a=m.M
rO=m.ExcPending
if rO!=0{goto a
}
rP=Fn23356(m,e,31,i,fi,k)
a=m.M
rQ=m.ExcPending
if rQ!=0{goto a
}
p=fi
aK=rN
e:if ax&255!=0{goto cW
}
cX:if v!=0{goto av
}
if cl!=0{goto av
}
if w==0{goto A
}
av:if w!=0{goto cY
}
jR=0
cZ:rY=Fn23591(m,l0,v,l2,0,3,b,l4)
a=m.M
rZ=m.ExcPending
if rZ!=0{goto a
}
r0=int32(*_i16(a,uint32(b)+34))
if 0<r0{goto c0
}
c1:if j!=0{goto A
}
if ax&255!=0{goto A
}
sd=Fn23355(m,e,82,k,X)
a=m.M
se=m.ExcPending
if se!=0{goto a
}
A:j7=1
sf=Fn23591(m,l0,v,l2,j7,j7,b,l4)
a=m.M
sg=m.ExcPending
if sg!=0{goto a
}
j8=int32(*_i16(a,uint32(b)+34))
if 0<j8{goto c2
}
kh=bQ
c3:sv=int32(*_u8(a,uint32(b)+28))
if sv&96!=0{goto c4
}
c5:sx=int32(*_u8(a,uint32(d)+56))
if sx&1==0{goto aw
}
Fn23494(m,e,b,aZ)
a=m.M
sy=m.ExcPending
if sy!=0{goto a
}
Fn23593(m,l0,v,130,l2,1,b,k,l4,p)
a=m.M
sz=m.ExcPending
if sz!=0{goto a
}
if T==2{bV=l1
ba=l2
bW=l3
bX=d
bY=f
bZ=h
b0=aA
b1=aB
goto B
}
if j!=0{goto c6
}
sC=Fn23356(m,e,31,i,p,k)
a=m.M
sD=m.ExcPending
if sD!=0{goto a
}
c7:ki=int32(*_i16(a,uint32(b)+34))
if 0<ki{goto c8
}
c9:sJ=int32(*_u8(a,uint32(b)+28))
if sJ&96==0{goto aw
}
Fn23592(m,l0,aZ,b)
a=m.M
sK=m.ExcPending
if sK!=0{goto a
}
aw:if T==2{bV=l1
ba=l2
bW=l3
bX=d
bY=f
bZ=h
b0=aA
b1=aB
goto B
}
km=255
Fn23594(m,l0,b,av,i,aS,X,k,aU&km,l4&km,p,d+52,f,0)
a=m.M
sL=m.ExcPending
if sL!=0{goto a
}
sM= *_i32(a,uint32(d)+52)
if sM|aU&255==0{goto ax
}
if j!=0{goto da
}
sP=Fn23356(m,e,31,i,p,k)
a=m.M
sQ=m.ExcPending
if sQ!=0{goto a
}
ax:if w!=0{goto db
}
dc:Fn23596(m,l0,b,i,aS,av,-1)
a=m.M
sS=m.ExcPending
if sS!=0{goto a
}
if kh!=0{goto dd
}
de:kn=0
if base.B2i32(aU&255==kn)&base.B2i32(uint32(w)<=1)==kn{goto df
}
dg:if w!=0{goto dh
}
if E==2{goto di
}
k1=4
dj:k2=0
Fn23597(m,l0,b,i,aS,X,av,k1,k2,k2)
a=m.M
ty=m.ExcPending
if ty!=0{goto a
}
bV=l1
ba=l2
bW=l3
bX=d
bY=f
bZ=h
b0=aA
b1=aB
B:if Z!=0{goto dk
}
dl:if v!=0{goto dm
}
dn:switch E-1{case 0:goto ay
case 1:goto do
default:}
Fn23542(m,e,p)
a=m.M
tE=m.ExcPending
if tE!=0{goto a
}
tF=Fn23355(m,e,40,y,aK)
a=m.M
tG=m.ExcPending
if tG!=0{goto a
}
ay:Fn23542(m,e,Y)
a=m.M
tH=m.ExcPending
if tH!=0{goto a
}
tI=int32(*_u8(a,uint32(l0)+18))
if tI!=0{goto C
}
tJ= *_i32(a,uint32(l0)+124)
if l5|tJ!=0{goto C
}
tK= *_i32(a,uint32(l0)+116)
if tK==0{goto C
}
Fn23584(m,l0)
a=m.M
tL=m.ExcPending
if tL!=0{goto a
}
C:if Z==0{bb=bV
bc=ba
bd=bW
be=bX
bf=bY
bg=bZ
bh=b0
b2=b1
goto o
}
Fn23585(m,e,Z,9040449)
a=m.M
tM=m.ExcPending
if tM!=0{goto a
}
bb=bV
bc=ba
bd=bW
be=bX
bf=bY
bg=bZ
bh=b0
b2=b1
o:if bh==0{aN=bb
aO=bc
aP=bd
aQ=be
aR=bf
at=bg
goto d
}
*_i32(a,uint32(bh)+260)=b2
aN=bb
aO=bc
aP=bd
aQ=be
aR=bf
at=bg
goto d
az:w=hM
goto y
t:hM=0
goto az
D:if ek!=0{hM=el
goto az
}
goto t
bR:cq= *_i32(a,uint32(b)+60)
dT= *_i32(a,uint32(b))
gU=int32(*_u8(a,uint32(dT)))
if gU==0{goto dp
}
gV=gU
gW=0
dU=dT+1
dq:gX=(gW+gV&223)* -1640531535
gY=int32(*_u8(a,uint32(dU)))
if gY!=0{gV=gY
gW=gX
dU=dU+1
goto dq
}
dV=gX
dr:gZ= *_i32(a,uint32(cq)+68)
if gZ!=0{goto ds
}
g1=cq+60
g2=cq- -64
dt:g3=28167332
g4= *_i32(a,uint32(g1))
if g4==0{dZ=g3
goto E
}
g5=g2
g6=g4
du:cr= *_i32(a,uint32(g5))
mY= *_i32(a,uint32(cr)+16)
if dV!=mY{goto aA
}
mZ= *_i32(a,uint32(cr)+12)
dW=mZ
dX=dT
dv:dY=int32(*_u8(a,uint32(dW)))
g7=int32(*_u8(a,uint32(dX)))
if dY==g7{goto dw
}
m0=int32(*_u8(a,uint32(dY)+uint32(_consts[39])))
m1=int32(*_u8(a,uint32(g7)+uint32(_consts[39])))
if m0!=m1{goto aA
}
dx:g8=1
dW=dW+g8
dX=dX+g8
goto dv
dp:dV=0
goto dr
ds:mW= *_i32(a,uint32(cq)+56)
mX=base.I32_rem_u_s(dV,mW)
g0=gZ+mX<<3
g1=g0
g2=g0+4
goto dt
E:m2= *_i32(a,uint32(dZ)+8)
if m2!=0{goto dy
}
m3= *_i32(a,uint32(b)+48)
ek=base.B2i32(m3!=0)
el=1
goto D
dz:dZ=g3
goto E
aA:g9=g6-1
if g9!=0{g5=cr
g6=g9
goto du
}
goto dz
dw:if dY!=0{goto dx
}
dZ=cr
goto E
dy:w=1
goto y
bS:d7=cp
d8=1
goto bX
dA:d2= *_i32(a,uint32(bo)+8)
hf= *_i32(a,uint32(b))
if hf==0{goto dB
}
d3=1
if d2==0{ay=d3
az=aW
goto j
}
d4=d2
d5=hf
dC:d6=int32(*_u8(a,uint32(d5)))
hh=int32(*_u8(a,uint32(d4)))
if d6==hh{goto dD
}
m6=int32(*_u8(a,uint32(d6)+uint32(_consts[39])))
m7=int32(*_u8(a,uint32(hh)+uint32(_consts[39])))
if m6!=m7{ay=d3
az=aW
goto j
}
dE:hi=1
d4=d4+hi
d5=d5+hi
goto dC
ah:goto dA
bV:m5=int32(*_i16(a,uint32(b)+32))
if hd==m5{goto ah
}
goto bW
aB:ay=hj
az=2
goto j
dB:hg=1
if d2==0{hj=hg
goto aB
}
ay=hg
az=aW
goto j
dD:if d6!=0{goto dE
}
hj=d3
goto aB
bY:hm=hl
ea=d9+1
hn=cp
dF:ho=(hn+hm&223)* -1640531535
hp=int32(*_u8(a,uint32(ea)))
if hp!=0{hm=hp
ea=ea+1
hn=ho
goto dF
}
eb=ho
goto bZ
b0:m8= *_i32(a,uint32(cs)+56)
m9=base.I32_rem_u_s(eb,m8)
hr=hq+m9<<3
hs=hr
ht=hr+4
goto b1
u:hB= *_i32(a,uint32(ef)+8)
if hB==0{ek=d7
el=d8
goto D
}
bp=hB
cu=d7
dG:hC= *_i32(a,uint32(bp)+20)
if hC<=0{aX=cu
goto p
}
hD=int32(*_i16(a,uint32(b)+34))
if hD<=0{aX=cu
goto p
}
eg=0
dH:hE= *_i32(a,uint32(bp+eg<<3)+40)
bq=0
dI:ne= *_i32(a,uint32(f+bq<<2))
if ne<0{goto dJ
}
dK:ng= *_i32(a,uint32(b)+4)
hF=ng+bq*12
if hE!=0{goto dL
}
nk=int32(*_u8(a,uint32(hF)+10))
if nk&1!=0{goto aC
}
F:hI=bq+1
if hI!=hD{bq=hI
goto dI
}
hJ=eg+1
if hJ!=hC{eg=hJ
goto dH
}
aX=cu
p:hL= *_i32(a,uint32(bp)+12)
if hL!=0{bp=hL
cu=aX
goto dG
}
ek=aX
el=d8
goto D
dM:ef=hu
goto u
ai:hA=hx-1
if hA!=0{hw=ct
hx=hA
goto b2
}
goto dM
b4:if ee!=0{goto b5
}
ef=ct
goto u
dN:hK=1
if k9&34359738368!=0{aX=hK
goto p
}
nl=int32(*_u8(a,uint32(bp)+26))
if nl==0{aX=hK
goto p
}
w=2
goto y
aC:goto dN
dJ:if aV==0{goto F
}
nf=int32(*_i16(a,uint32(b)+32))
if bq!=nf{goto F
}
goto dK
dL:nh= *_i32(a,uint32(hF))
eh=nh
ei=hE
dO:ej=int32(*_u8(a,uint32(eh)))
hG=int32(*_u8(a,uint32(ei)))
if ej==hG{goto dP
}
ni=int32(*_u8(a,uint32(ej)+uint32(_consts[39])))
nj=int32(*_u8(a,uint32(hG)+uint32(_consts[39])))
if ni!=nj{goto F
}
dQ:hH=1
eh=eh+hH
ei=ei+hH
goto dO
dP:if ej!=0{goto dQ
}
goto aC
cr:br=0
es=gT
goto cw
aD:nq=int32(*_u16(a,uint32(B)+50))
if nq==0{eq=aY
goto aq
}
hT=0
em=8
en=hT
hU=hT
dR:nr= *_i32(a,uint32(B)+4)
hV=int32(*_i16(a,uint32(nr+en)))
if 0<=hV{goto dS
}
nt= *_i32(a,uint32(B)+40)
hW= *_i32(a,uint32(nt+em))
fJ=0
*_i64(a,uint32(d)+96)=fJ
*_i64(a,uint32(d)+112)=fJ
*_i64(a,uint32(d)+104)=fJ
*_i32(a,uint32(d)+120)=f
*_i32(a,uint32(d)+100)=15641
if hW!=0{goto dT
}
eo=0
dU:if ax&255!=0{goto dV
}
hX=eo&65533
dW:if hX&65535!=0{goto aE
}
dX:hY=hU+1
nx=int32(*_u16(a,uint32(B)+50))
if uint32(hY)<uint32(nx){em=em+16
en=en+2
hU=hY
goto dR
}
eq=aY
goto aq
ct:hP= *_i32(a,uint32(B)+36)
if hP==0{goto aD
}
fI=0
*_i64(a,uint32(d)+96)=fI
*_i64(a,uint32(d)+112)=fI
*_i64(a,uint32(d)+104)=fI
*_i32(a,uint32(d)+120)=f
*_i32(a,uint32(d)+100)=15641
nm=Fn23462(m,d+96,hP)
a=m.M
nn=m.ExcPending
if nn!=0{goto a
}
hQ=int32(*_u16(a,uint32(d)+116))
if ax&255!=0{goto dY
}
hR=hQ&65533
dZ:if hR==0{goto aD
}
goto cu
dY:hR=hQ
goto dZ
d0:ny= *_i32(a,uint32(l0)+48)
ep=ny+1
nz=int32(*_u16(a,uint32(B)+52))
*_i32(a,uint32(l0)+48)=ep+nz
if l4!=11{cw=ep
cx=aY
goto ap
}
nA=int32(*_u8(a,uint32(B)+54))
if nA==5{goto d1
}
hZ=aY
d2:cw=ep
cx=hZ
goto ap
aE:goto d0
dS:ns= *_i32(a,uint32(f+hV<<2))
if ns<0{goto dX
}
goto aE
dT:nu=Fn23462(m,d+96,hW)
a=m.M
nv=m.ExcPending
if nv!=0{goto a
}
nw=int32(*_u16(a,uint32(d)+116))
eo=nw
goto dU
dV:hX=eo
goto dW
d1:hZ=1
goto d2
cx:nD=int32(*_u16(a,uint32(e)+152))
nE=nD|16
*_u16(a,uint32(e)+152)=uint16(nE)
goto cy
cz:h6= *_i32(a,uint32(l0)+48)
cy=h6+1
if v!=0{goto aF
}
if cl!=0{goto aF
}
if w==0{h7=bs
ev=cy
goto d3
}
aF:nG=int32(*_i16(a,uint32(b)+34))
h7=h6+2
ev=cy+nG
d3:nH= *_i32(a,uint32(et))
h8=ev+1
h9=v|aU&255|w
if h9!=0{goto d4
}
ew=ev
d5:nI=int32(*_i16(a,uint32(b)+34))
*_i32(a,uint32(l0)+48)=ew+nI
if h9!=0{goto d6
}
ia=cy
d7:cz=nH
k=cy
aZ=ew+1
ib=h7
X=ia
goto cA
d4:ew=h8
goto d5
d6:ia=h8
goto d7
cB:bt=0
if H==bt{ex=bt
ey=bt
goto cD
}
ii=eu
bu=bt
aA=bt
aB=g
goto cG
cC:id=eu
ie=0
ig=ic
ih=l0
goto cF
cE:bb=l1
bc=l2
bd=l3
be=d
bf=f
bg=h
bh=ey
b2=ex
goto o
cH:aC=0
nO=m.G0
ah=nO-48
m.G0=ah
bv= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+8)
ij= *_i32(a,uint32(b)+52)
if ij==aC{x=aC
goto aG
}
cA=ij
d8:nP= *_i32(a,uint32(cA))
if bv==nP{goto d9
}
ik= *_i32(a,uint32(cA)+24)
if ik!=0{cA=ik
goto d8
}
x=aC
aG:l= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=l+1
il=int32(*_i16(a,uint32(b)+34))
J=il+2
K= *_i32(a,uint32(l1)+24)
cB= *_i32(a,uint32(c)+108)
nQ= *_i32(a,uint32(c)+112)
if nQ<=cB{goto ea
}
*_i32(a,uint32(c)+108)=cB+1
nT= *_i32(a,uint32(c)+104)
bw=nT+cB*20
im=0
*_i32(a,uint32(bw)+16)=im
*_i32(a,uint32(bw)+12)=im
*_i32(a,uint32(bw)+8)=J
*_i32(a,uint32(bw)+4)=l
*_i32(a,uint32(bw))=120
in=cB
eb:a0= *_i32(a,uint32(l0)+48)
ez=a0+J
*_i32(a,uint32(l0)+48)=ez
C=a0+1
nU= *_i32(a,uint32(l1))
if 2<=nU{goto ec
}
bx=ez+2
*_i32(a,uint32(l0)+48)=bx
cE=0
by=Fn23540(m,l0,l1,l3,cE,cE,cE,4,cE)
a=m.M
oI=m.ExcPending
if oI!=0{goto a
}
if by==0{goto G
}
oJ=int32(*_i16(a,uint32(b)+34))
if 0<oJ{goto ed
}
ee:oT=int32(*_u8(a,uint32(b)+28))
if oT&128==0{goto ef
}
iO=b+8
eg:eM= *_i32(a,uint32(iO))
o3=int32(*_u16(a,uint32(eM)+55))
if o3&3!=2{iO=eM+20
goto eg
}
o4= *_i32(a,uint32(eM)+4)
eN=int32(*_i16(a,uint32(o4)))
eO= *_i32(a,uint32(c)+108)
o5= *_i32(a,uint32(c)+112)
if o5<=eO{goto eh
}
*_i32(a,uint32(c)+108)=eO+1
o8= *_i32(a,uint32(c)+104)
bC=o8+eO*20
*_i32(a,uint32(bC)+16)=0
*_i32(a,uint32(bC)+12)=C
*_i32(a,uint32(bC)+8)=eN
*_i32(a,uint32(bC)+4)=K
*_i32(a,uint32(bC))=178
ei:iP=a0+2
iQ=eN+a0+3
eP= *_i32(a,uint32(c)+108)
o9= *_i32(a,uint32(c)+112)
if o9<=eP{goto ej
}
*_i32(a,uint32(c)+108)=eP+1
pc= *_i32(a,uint32(c)+104)
bD=pc+eP*20
iR=0
*_i32(a,uint32(bD)+16)=iR
*_i32(a,uint32(bD)+12)=iR
*_i32(a,uint32(bD)+8)=iP
*_i32(a,uint32(bD)+4)=iQ
*_i32(a,uint32(bD))=83
q:pd=int32(*_u8(a,uint32(by)+46))
if pd!=0{goto ek
}
cG=ez+1
iU= *_i32(a,uint32(l0)+120)
if iU!=0{goto el
}
iV=l0
em:pn=1
*_u8(a,uint32(iV)+20)=uint8(pn)
eR= *_i32(a,uint32(c)+108)
po= *_i32(a,uint32(c)+112)
if po<=eR{goto en
}
*_i32(a,uint32(c)+108)=eR+1
pr= *_i32(a,uint32(c)+104)
bE=pr+eR*20
*_i32(a,uint32(bE)+16)=0
*_i32(a,uint32(bE)+12)=cG
*_i32(a,uint32(bE)+8)=J
*_i32(a,uint32(bE)+4)=C
*_i32(a,uint32(bE))=99
eo:eS= *_i32(a,uint32(c)+108)
ps= *_i32(a,uint32(c)+112)
if ps<=eS{goto ep
}
*_i32(a,uint32(c)+108)=eS+1
pv= *_i32(a,uint32(c)+104)
bF=pv+eS*20
iW=0
*_i32(a,uint32(bF)+16)=iW
*_i32(a,uint32(bF)+12)=iW
*_i32(a,uint32(bF)+8)=bx
*_i32(a,uint32(bF)+4)=l
*_i32(a,uint32(bF))=129
eq:eT= *_i32(a,uint32(c)+108)
pw= *_i32(a,uint32(c)+112)
if pw<=eT{goto er
}
*_i32(a,uint32(c)+108)=eT+1
pz= *_i32(a,uint32(c)+104)
bG=pz+eT*20
*_i32(a,uint32(bG)+16)=0
*_i32(a,uint32(bG)+12)=bx
*_i32(a,uint32(bG)+8)=cG
*_i32(a,uint32(bG)+4)=l
*_i32(a,uint32(bG))=130
cH=by
H:pA= *_i32(a,uint32(l1))
if pA==1{goto es
}
et:cI= *_i32(a,uint32(c)+108)
pC= *_i32(a,uint32(c)+112)
if pC<=cI{goto eu
}
*_i32(a,uint32(c)+108)=cI+1
pF= *_i32(a,uint32(c)+104)
cJ=pF+cI*20
*_i32(a,uint32(cJ)+16)=0
*_i64(a,uint32(cJ)+8)=0
*_i32(a,uint32(cJ)+4)=l
*_i32(a,uint32(cJ))=36
eU=cI
ev:if-1<=il{goto ew
}
ex:Fn23582(m,l0,b)
a=m.M
pK=m.ExcPending
if pK!=0{goto a
}
cK= *_i32(a,uint32(c)+108)
pL= *_i32(a,uint32(c)+112)
if pL<=cK{goto ey
}
*_i32(a,uint32(c)+108)=cK+1
pO= *_i32(a,uint32(c)+104)
cL=pO+cK*20
*_i32(a,uint32(cL)+16)=0
*_i32(a,uint32(cL)+12)=C
*_i32(a,uint32(cL)+8)=J
*_i64(a,uint32(cL))=7
eW=cK
ez:pP= *_i32(a,uint32(c))
pQ=int32(*_u8(a,uint32(pP)+87))
if pQ!=0{goto I
}
pR= *_i32(a,uint32(c)+104)
if eW<0{goto eA
}
i0=eW
eB:cM=pR+i0*20
pT=int32(*_u8(a,uint32(cM)+1))
if pT!=0{goto eC
}
if x==0{goto I
}
*_i32(a,uint32(cM)+16)=x
pV=244
*_u8(a,uint32(cM)+1)=uint8(pV)
pW= *_i32(a,uint32(x)+12)
*_i32(a,uint32(x)+12)=pW+1
I:i1= *_i32(a,uint32(c)+108)
if 0<i1{goto eD
}
eE:i3= *_i32(a,uint32(l0)+120)
if i3!=0{goto eF
}
eX=l0
eG:pY=int32(*_u16(a,uint32(eX)+27))
pZ=pY|2
*_u16(a,uint32(eX)+27)=uint16(pZ)
i4=eU+1
eY= *_i32(a,uint32(c)+108)
p0= *_i32(a,uint32(c)+112)
if p0<=eY{goto eH
}
*_i32(a,uint32(c)+108)=eY+1
p3= *_i32(a,uint32(c)+104)
bJ=p3+eY*20
i5=0
*_i32(a,uint32(bJ)+16)=i5
*_i32(a,uint32(bJ)+12)=i5
*_i32(a,uint32(bJ)+8)=i4
*_i32(a,uint32(bJ)+4)=l
*_i32(a,uint32(bJ))=40
eI:cN= *_i32(a,uint32(c)+108)
p4= *_i32(a,uint32(c))
p5=int32(*_u8(a,uint32(p4)+87))
if p5!=0{goto eJ
}
p6= *_i32(a,uint32(c)+104)
i6=p6+eU*20
eK: *_i32(a,uint32(i6)+8)=cN
p7= *_i32(a,uint32(c)+112)
if p7<=cN{goto eL
}
*_i32(a,uint32(c)+108)=cN+1
qa= *_i32(a,uint32(c)+104)
cO=qa+cN*20
*_i32(a,uint32(cO)+16)=0
*_i64(a,uint32(cO)+8)=0
*_i32(a,uint32(cO)+4)=l
*_i32(a,uint32(cO))=124
G:m.G0=ah+48
bb=l1
bc=l2
bd=l3
be=d
bf=f
bg=h
bh=aA
b2=aB
goto o
d9:x=cA
goto aG
ea:nR=Fn23055(m,c,120,l,J,0)
a=m.M
nS=m.ExcPending
if nS!=0{goto a
}
in=nR
goto eb
aH:Fn23582(m,l0,b)
a=m.M
qc=m.ExcPending
if qc!=0{goto a
}
cQ= *_i32(a,uint32(c)+108)
qd= *_i32(a,uint32(c)+112)
if qd<=cQ{goto eM
}
*_i32(a,uint32(c)+108)=cQ+1
qg= *_i32(a,uint32(c)+104)
cR=qg+cQ*20
*_i32(a,uint32(cR)+16)=0
*_i32(a,uint32(cR)+12)=C
*_i32(a,uint32(cR)+8)=J
*_i64(a,uint32(cR))=7
eZ=cQ
eN:qh= *_i32(a,uint32(c))
qi=int32(*_u8(a,uint32(qh)+87))
if qi!=0{goto J
}
qj= *_i32(a,uint32(c)+104)
if eZ<0{goto eO
}
i8=eZ
eP:cS=qj+i8*20
ql=int32(*_u8(a,uint32(cS)+1))
if ql!=0{goto eQ
}
if x==0{goto J
}
*_i32(a,uint32(cS)+16)=x
qn=244
*_u8(a,uint32(cS)+1)=uint8(qn)
qo= *_i32(a,uint32(x)+12)
*_i32(a,uint32(x)+12)=qo+1
J:i9= *_i32(a,uint32(c)+108)
if 0<i9{goto eR
}
eS:jb= *_i32(a,uint32(l0)+120)
if jb!=0{goto eT
}
e0=l0
eU:qq=int32(*_u16(a,uint32(e0)+27))
qr=qq|2
*_u16(a,uint32(e0)+27)=uint16(qr)
Fn23551(m,by)
a=m.M
qs=m.ExcPending
if qs!=0{goto a
}
goto G
eV: *_i32(a,uint32(c)+108)=eQ+1
qb= *_i32(a,uint32(c)+104)
cP=qb+eQ*20
*_i32(a,uint32(cP)+16)=0
*_i64(a,uint32(cP)+8)=0
*_i32(a,uint32(cP)+4)=K
*_i32(a,uint32(cP))=124
goto aH
ec:nV=int32(*_u8(a,uint32(b)+28))
if nV&128==0{goto eW
}
ir=b+8
eX:aD= *_i32(a,uint32(ir))
n4=int32(*_u16(a,uint32(aD)+55))
if n4&3!=2{ir=aD+20
goto eX
}
is=0
n5= *_i32(a,uint32(aD)+4)
it=int32(*_i16(a,uint32(n5)))
iu= *_i32(a,uint32(f+it<<2))
if is<=iu{goto eY
}
n8= *_i32(a,uint32(l0))
t=Fn22872(m,n8,52)
a=m.M
n9=m.ExcPending
if n9!=0{goto a
}
if t==0{goto eZ
}
bj=0
*_i64(a,uint32(t)+24)=bj
*_i64(a,uint32(t)+32)=bj
*_i64(a,uint32(t))=bj
ix=0
*_i32(a,uint32(t)+48)=ix
*_i64(a,uint32(t)+40)=bj
*_i64(a,uint32(t)+16)=bj
*_i64(a,uint32(t)+8)=bj
*_i32(a,uint32(t)+24)=1
oa=65535
*_u16(a,uint32(t)+34)=uint16(oa)
ob=76
*_u8(a,uint32(t))=uint8(ob)
oc= *_i32(a,uint32(l0))
iy= *_i32(a,uint32(oc)+132)
if iy<=ix{goto e0
}
e1:oe=it+1
*_u16(a,uint32(t)+32)=uint16(oe)
ai=t
aj=aD
c:of= *_i32(a,uint32(l0))
iz=Fn23443(m,of,ai)
a=m.M
og=m.ExcPending
if og!=0{goto a
}
oh=int32(*_i16(a,uint32(b)+34))
if 0<oh{goto e2
}
cD=iz
e3:Fn23589(m,l0,l,aj,cD,l1,l3)
a=m.M
oG=m.ExcPending
if oG!=0{goto a
}
eG=0
if cD==eG{cH=eG
goto H
}
Fn23061(m,bv,cD)
a=m.M
oH=m.ExcPending
if oH!=0{goto a
}
cH=eG
goto H
eW:if aT!=0{goto e4
}
nY= *_i32(a,uint32(l0))
s=Fn22872(m,nY,52)
a=m.M
nZ=m.ExcPending
if nZ!=0{goto a
}
if s==0{goto e5
}
bi=0
*_i64(a,uint32(s)+24)=bi
*_i64(a,uint32(s)+32)=bi
*_i64(a,uint32(s))=bi
ip=0
*_i32(a,uint32(s)+48)=ip
*_i64(a,uint32(s)+40)=bi
*_i64(a,uint32(s)+16)=bi
*_i64(a,uint32(s)+8)=bi
*_i32(a,uint32(s)+24)=1
n0=65535
*_u16(a,uint32(s)+34)=uint16(n0)
n1=76
*_u8(a,uint32(s))=uint8(n1)
n2= *_i32(a,uint32(l0))
iq= *_i32(a,uint32(n2)+132)
if ip<iq{ai=s
aj=aC
goto c
}
*_i32(a,uint32(ah)+16)=iq
Fn22913(m,l0,9538071,ah+16)
a=m.M
n3=m.ExcPending
if n3!=0{goto a
}
ai=s
aj=aC
goto c
e4:io=0
nW=Fn23499(m,bv,aT,io,io)
a=m.M
nX=m.ExcPending
if nX!=0{goto a
}
ai=nW
aj=aC
goto c
e5:ai=0
aj=aC
goto c
eY:iv= *_i32(a,uint32(l2+iu<<4)+8)
if iv==0{ai=is
aj=aD
goto c
}
iw=0
n6=Fn23499(m,bv,iv,iw,iw)
a=m.M
n7=m.ExcPending
if n7!=0{goto a
}
ai=n6
aj=aD
goto c
eZ:ai=0
aj=aD
goto c
e0: *_i32(a,uint32(ah)+32)=iy
Fn22913(m,l0,9538071,ah+32)
a=m.M
od=m.ExcPending
if od!=0{goto a
}
goto e1
e2:o=iz
eA=f
eB=0
e6:iA= *_i32(a,uint32(eA))
if 0<=iA{goto e7
}
or= *_i32(a,uint32(l0))
n=Fn22872(m,or,52)
a=m.M
os=m.ExcPending
if os!=0{goto a
}
if n!=0{goto e8
}
e9:if o==0{goto fa
}
eE= *_i32(a,uint32(o))
oB= *_i32(a,uint32(o)+4)
if oB<=eE{goto fb
}
*_i32(a,uint32(o))=eE+1
eF=o+eE<<4
*_i32(a,uint32(eF+20))=0
*_i64(a,uint32(eF+12))=0
*_i32(a,uint32(eF+8))=n
aE=o
m:iG=eB+1
oF=int32(*_i16(a,uint32(b)+34))
if iG<oF{o=aE
eA=eA+4
eB=iG
goto e6
}
cD=aE
goto e3
e7:iB= *_i32(a,uint32(l2+8+iA<<4))
if iB!=0{goto fc
}
cC=0
fd:if o==0{goto fe
}
eC= *_i32(a,uint32(o))
on= *_i32(a,uint32(o)+4)
if on<=eC{goto ff
}
*_i32(a,uint32(o))=eC+1
eD=o+eC<<4
*_i32(a,uint32(eD+20))=0
*_i64(a,uint32(eD+12))=0
*_i32(a,uint32(eD+8))=cC
aE=o
goto m
fc:iC=0
oi=Fn23499(m,bv,iB,iC,iC)
a=m.M
oj=m.ExcPending
if oj!=0{goto a
}
cC=oi
goto fd
fe:ok= *_i32(a,uint32(l0))
ol=Fn23443(m,ok,cC)
a=m.M
om=m.ExcPending
if om!=0{goto a
}
aE=ol
goto m
ff:oo= *_i32(a,uint32(l0))
op=Fn23509(m,oo,o,cC)
a=m.M
oq=m.ExcPending
if oq!=0{goto a
}
aE=op
goto m
e8:bk=0
*_i64(a,uint32(n)+24)=bk
*_i64(a,uint32(n)+32)=bk
*_i64(a,uint32(n))=bk
iD=0
*_i32(a,uint32(n)+48)=iD
*_i64(a,uint32(n)+40)=bk
*_i64(a,uint32(n)+16)=bk
*_i64(a,uint32(n)+8)=bk
*_i32(a,uint32(n)+24)=1
ot=65535
*_u16(a,uint32(n)+34)=uint16(ot)
ou=76
*_u8(a,uint32(n))=uint8(ou)
ov= *_i32(a,uint32(l0))
iE= *_i32(a,uint32(ov)+132)
if iE<=iD{goto fg
}
fh:iF=1
*_u8(a,uint32(n)+2)=uint8(iF)
ox=eB+iF
*_u16(a,uint32(n)+32)=uint16(ox)
goto e9
fg: *_i32(a,uint32(ah))=iE
Fn22913(m,l0,9538071,ah)
a=m.M
ow=m.ExcPending
if ow!=0{goto a
}
goto fh
fa:oy= *_i32(a,uint32(l0))
oz=Fn23443(m,oy,n)
a=m.M
oA=m.ExcPending
if oA!=0{goto a
}
aE=oz
goto m
fb:oC= *_i32(a,uint32(l0))
oD=Fn23509(m,oC,o,n)
a=m.M
oE=m.ExcPending
if oE!=0{goto a
}
aE=oD
goto m
ed:iH=a0+3
a1=0
eH=f
fi:iI= *_i32(a,uint32(eH))
if 0<=iI{goto fj
}
iJ=a1+iH
eI= *_i32(a,uint32(c)+108)
oM= *_i32(a,uint32(c)+112)
if oM<=eI{goto fk
}
*_i32(a,uint32(c)+108)=eI+1
oP= *_i32(a,uint32(c)+104)
bz=oP+eI*20
*_i32(a,uint32(bz)+16)=0
*_i32(a,uint32(bz)+12)=iJ
*_i32(a,uint32(bz)+8)=a1
*_i32(a,uint32(bz)+4)=K
*_i32(a,uint32(bz))=178
fl:iK= *_i32(a,uint32(c)+108)
if iK<=0{goto aI
}
oQ= *_i32(a,uint32(c)+104)
oR=1
*_u16(a,uint32(oQ+iK*20-18))=uint16(oR)
aI:iL=a1+1
oS=int32(*_i16(a,uint32(b)+34))
if iL<oS{a1=iL
eH=eH+4
goto fi
}
goto ee
fj:oK= *_i32(a,uint32(l2+8+iI<<4))
Fn23480(m,l0,oK,a1+iH)
a=m.M
oL=m.ExcPending
if oL!=0{goto a
}
goto aI
fk:oN=Fn23055(m,c,178,K,a1,iJ)
a=m.M
oO=m.ExcPending
if oO!=0{goto a
}
goto fl
ef:eJ= *_i32(a,uint32(c)+108)
oU= *_i32(a,uint32(c)+112)
if oU<=eJ{goto fm
}
*_i32(a,uint32(c)+108)=eJ+1
oX= *_i32(a,uint32(c)+104)
bA=oX+eJ*20
iM=0
*_i32(a,uint32(bA)+16)=iM
*_i32(a,uint32(bA)+12)=iM
*_i32(a,uint32(bA)+8)=C
*_i32(a,uint32(bA)+4)=K
*_i32(a,uint32(bA))=137
fn:eK=a0+2
if aT!=0{goto fo
}
eL= *_i32(a,uint32(c)+108)
oZ= *_i32(a,uint32(c)+112)
if oZ<=eL{goto fp
}
*_i32(a,uint32(c)+108)=eL+1
o2= *_i32(a,uint32(c)+104)
bB=o2+eL*20
iN=0
*_i32(a,uint32(bB)+16)=iN
*_i32(a,uint32(bB)+12)=iN
*_i32(a,uint32(bB)+8)=eK
*_i32(a,uint32(bB)+4)=K
*_i32(a,uint32(bB))=137
goto q
fm:oV=Fn23055(m,c,137,K,C,0)
a=m.M
oW=m.ExcPending
if oW!=0{goto a
}
goto fn
fo:Fn23480(m,l0,aT,eK)
a=m.M
oY=m.ExcPending
if oY!=0{goto a
}
goto q
fp:o0=Fn23055(m,c,137,K,eK,0)
a=m.M
o1=m.ExcPending
if o1!=0{goto a
}
goto q
eh:o6=Fn23055(m,c,178,K,eN,C)
a=m.M
o7=m.ExcPending
if o7!=0{goto a
}
goto ei
ej:pa=Fn23055(m,c,83,iQ,iP,0)
a=m.M
pb=m.ExcPending
if pb!=0{goto a
}
goto q
ek:iS= *_i32(a,uint32(c))
pe=int32(*_u8(a,uint32(iS)+87))
if pe==0{goto fq
}
fr:eQ= *_i32(a,uint32(c)+108)
pk= *_i32(a,uint32(c)+112)
if eQ<pk{goto eV
}
iT=0
pl=Fn23055(m,c,124,K,iT,iT)
a=m.M
pm=m.ExcPending
if pm!=0{goto a
}
goto aH
fq:pf= *_i32(a,uint32(c)+104)
cF=pf+in*20
pg=int32(*_i8(a,uint32(cF)+1))
ph= *_i32(a,uint32(cF)+16)
Fn23059(m,iS,pg,ph)
a=m.M
pi=m.ExcPending
if pi!=0{goto a
}
*_i32(a,uint32(cF)+16)=0
pj=189
*_u16(a,uint32(cF))=uint16(pj)
goto fr
el:iV=iU
goto em
en:pp=Fn23055(m,c,99,C,J,cG)
a=m.M
pq=m.ExcPending
if pq!=0{goto a
}
goto eo
ep:pt=Fn23055(m,c,129,l,bx,0)
a=m.M
pu=m.ExcPending
if pu!=0{goto a
}
goto eq
er:px=Fn23055(m,c,130,l,cG,bx)
a=m.M
py=m.ExcPending
if py!=0{goto a
}
cH=by
goto H
es:Fn23551(m,cH)
a=m.M
pB=m.ExcPending
if pB!=0{goto a
}
goto et
eu:iX=0
pD=Fn23055(m,c,36,l,iX,iX)
a=m.M
pE=m.ExcPending
if pE!=0{goto a
}
eU=pD
goto ev
ew:bH=0
fs:iY=bH+C
eV= *_i32(a,uint32(c)+108)
pG= *_i32(a,uint32(c)+112)
if pG<=eV{goto ft
}
*_i32(a,uint32(c)+108)=eV+1
pJ= *_i32(a,uint32(c)+104)
bI=pJ+eV*20
*_i32(a,uint32(bI)+16)=0
*_i32(a,uint32(bI)+12)=iY
*_i32(a,uint32(bI)+8)=bH
*_i32(a,uint32(bI)+4)=l
*_i32(a,uint32(bI))=96
fu:iZ=bH+1
if J!=iZ{bH=iZ
goto fs
}
goto ex
ft:pH=Fn23055(m,c,96,l,bH,iY)
a=m.M
pI=m.ExcPending
if pI!=0{goto a
}
goto fu
ey:pM=Fn23055(m,c,7,0,J,C)
a=m.M
pN=m.ExcPending
if pN!=0{goto a
}
eW=pM
goto ez
eA:pS= *_i32(a,uint32(c)+108)
i0=pS-1
goto eB
eC:Fn23046(m,c,cM,x,-12)
a=m.M
pU=m.ExcPending
if pU!=0{goto a
}
goto I
eD:pX= *_i32(a,uint32(c)+104)
if l4==11{goto fv
}
i2=l4
fw: *_u16(a,uint32(pX+i1*20-18))=uint16(i2)
goto eE
fv:i2=2
goto fw
eF:eX=i3
goto eG
eH:p1=Fn23055(m,c,40,l,i4,0)
a=m.M
p2=m.ExcPending
if p2!=0{goto a
}
goto eI
eJ:i6=28167352
goto eK
eL:i7=0
p8=Fn23055(m,c,124,l,i7,i7)
a=m.M
p9=m.ExcPending
if p9!=0{goto a
}
goto G
eM:qe=Fn23055(m,c,7,0,J,C)
a=m.M
qf=m.ExcPending
if qf!=0{goto a
}
eZ=qe
goto eN
eO:qk= *_i32(a,uint32(c)+108)
i8=qk-1
goto eP
eQ:Fn23046(m,c,cS,x,-12)
a=m.M
qm=m.ExcPending
if qm!=0{goto a
}
goto J
eR:qp= *_i32(a,uint32(c)+104)
if l4==11{goto fx
}
ja=l4
fy: *_u16(a,uint32(qp+i9*20-18))=uint16(ja)
goto eS
fx:ja=2
goto fy
eT:e0=jb
goto eU
f:qY=int32(*_u8(a,uint32(b)+28))
if qY&128!=0{goto fz
}
q2=Fn23355(m,e,137,O,k)
a=m.M
q3=m.ExcPending
if q3!=0{goto a
}
if D==0{goto fA
}
jG=0
if ad==jG{fe=D
ff=jG
goto aJ
}
Fn23541(m,e,ad)
a=m.M
q7=m.ExcPending
if q7!=0{goto a
}
fe=D
ff=0
aJ:af=am
bN=u
i=O
E=fe
aJ=an
a4=0
a5=ao
y=P
bO=ap
bP=ae
a6=ff
bQ=aq
goto z
fB:a3=4
if v!=0{aG=a3
goto g
}
qR=int32(*_u8(a,uint32(l0)+18))
if qR!=0{aG=a3
goto g
}
if w!=0{aG=a3
goto g
}
if aU&255!=0{aG=a3
goto g
}
qS= *_i32(a,uint32(d)+52)
if qS!=0{aG=a3
goto g
}
if l3!=0{goto fC
}
fD:aG=12
g:e8=0
ac=Fn23540(m,l0,l1,l3,e8,e8,e8,aG,aS)
a=m.M
qU=m.ExcPending
if qU!=0{goto a
}
if ac==0{bb=l1
bc=l2
bd=l3
be=d
bf=f
bg=h
bh=aA
b2=aB
goto o
}
e9=1
qV=int32(*_u8(a,uint32(ac)+48))
bL=qV&e9
fK= *_i64(a,uint32(ac)+20)
aH=base.I32_wrap_i64(int64(uint64(fK)>>32))
bM=base.I32_wrap_i64(fK)
fa=int32(*_u8(a,uint32(ac)+46))
if fa==e9{am=ak
u=aa
O=L
D=e9
an=aH
ao=bM
P=ab
ad=al
ap=ac
ae=N
aq=bL
goto f
}
jz= *_i32(a,uint32(l0)+120)
if jz!=0{goto fE
}
jA=l0
fF:qW=1
*_u8(a,uint32(jA)+20)=uint8(qW)
fb=2
if fa!=fb{goto fG
}
if fK<0{am=ak
u=aa
O=L
D=fb
an=aH
ao=bM
P=ab
ad=al
ap=ac
ae=N
aq=bL
goto f
}
if L==aH{am=ak
u=aa
O=L
D=fb
an=aH
ao=bM
P=ab
ad=al
ap=ac
ae=N
aq=bL
goto f
}
qX=int32(*_u8(a,uint32(U+(aH-I))))
if qX!=0{goto fH
}
jB=2
fI:am=ak
u=aa
O=L
D=jB
an=aH
ao=bM
P=ab
ad=al
ap=ac
ae=N
aq=bL
goto f
aK:Fn23555(m,l0,l3,Y,16)
a=m.M
qQ=m.ExcPending
if qQ!=0{goto a
}
am=js
u=jt
O=ju
D=1
an=jv
ao=H
P=jw
ad=jx
ap=g
ae=jy
aq=g
goto f
cI:if l5==0{goto fB
}
js=ak
jt=aa
ju=L
jv=cV
jw=ab
jx=al
jy=N
goto aK
fJ:if H==0{js=cT
jt=bK
ju=ag
jv=br
jw=g
jx=g
jy=a2
goto aK
}
e7=bK
jk=ag
jl=br
jm=e3
jn=g
jo=a2
goto cJ
as:je= *_i32(a,uint32(l0)+48)
if j!=0{goto fK
}
a2=0
fL:e3=base.I32_extend16_s(a2)
jf=je+e3
jg=1
cT=H+jf+jg
*_i32(a,uint32(l0)+48)=cT
bK=je+jg
if l5!=0{goto fJ
}
e4=e3+H
if T==2{goto fM
}
jh=0
fN:aF= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=aF+1
e5=jh+e4
if j==0{goto fO
}
qK=Fn23356(m,e,77,0,bK,jf)
a=m.M
qL=m.ExcPending
if qL!=0{goto a
}
ji=Fn23355(m,e,120,aF,e5)
a=m.M
qM=m.ExcPending
if qM!=0{goto a
}
e6=Fn23559(m,l0,j)
a=m.M
qN=m.ExcPending
if qN!=0{goto a
}
if e6==0{cU=ji
goto aL
}
*_u16(a,uint32(e6)+8)=uint16(e5)
Fn23588(m,e,e6,-9)
a=m.M
qO=m.ExcPending
if qO!=0{goto a
}
cU=ji
aL:if bu!=0{ak=cT
aa=bK
L=ag
cV=e4
ab=aF
al=cU
N=a2
goto at
}
Fn23589(m,l0,aF,j,l2,l1,l3)
a=m.M
qP=m.ExcPending
if qP!=0{goto a
}
if T==2{goto fP
}
jj=ag
fQ:ak=cT
aa=bK
L=jj
cV=e4
ab=aF
al=cU
N=a2
goto at
fK:qG=int32(*_i16(a,uint32(j)+50))
a2=qG
goto fL
fM:qH=int32(*_i16(a,uint32(b)+34))
jh=qH
goto fN
fO:qI=Fn23355(m,e,120,aF,e5)
a=m.M
qJ=m.ExcPending
if qJ!=0{goto a
}
cU=qI
goto aL
fP:jj=aF
goto fQ
cK:jq=jp
goto cL
fC:qT=int32(*_u8(a,uint32(l3)+6))
if qT&64!=0{aG=a3
goto g
}
goto fD
fE:jA=jz
goto fF
fG:am=ak
u=aa
O=L
D=fa
an=aH
ao=bM
P=ab
ad=al
ap=ac
ae=N
aq=bL
goto f
fH:jB=0
goto fI
aM:jJ=0
fe=jJ
ff=jJ
goto aJ
fR:jH= *_i32(a,uint32(j)+16)
if jH!=0{goto fS
}
q9=Fn23581(m,h,j)
a=m.M
ra=m.ExcPending
if ra!=0{goto a
}
jI=q9
fT:rb=Fn23478(m,e,99,u,aI,am,jI,aI)
a=m.M
rc=m.ExcPending
if rc!=0{goto a
}
rd=Fn23056(m,e,140,P,am,u,aI)
a=m.M
re=m.ExcPending
if re!=0{goto a
}
goto aM
fU:Fn23541(m,e,ad)
a=m.M
q8=m.ExcPending
if q8!=0{goto a
}
af=u
bN=u
i=O
E=D
aJ=an
a4=aI
a5=ao
y=P
bO=ap
bP=ae
a6=g
bQ=aq
goto z
fz:aI=base.I32_extend16_s(ae)
if 0<aI{goto fV
}
fW:if D==0{goto fR
}
if ad!=0{goto fU
}
af=u
bN=u
i=O
E=D
aJ=an
a4=aI
a5=ao
y=P
bO=ap
bP=ae
a6=g
bQ=aq
goto z
fV:fc=0
jC=aI
fd=u
fX:qZ= *_i32(a,uint32(j)+4)
q0=int32(*_i16(a,uint32(qZ+fc)))
Fn23579(m,e,b,O,q0,fd)
a=m.M
q1=m.ExcPending
if q1!=0{goto a
}
jD=1
jE=jC-jD
if jE!=0{fc=fc+2
jC=jE
fd=fd+jD
goto fX
}
goto fW
fA:q4= *_i32(a,uint32(l0)+48)
jF=q4+1
*_i32(a,uint32(l0)+48)=jF
*_i32(a,uint32(et))=jF
q5=Fn23356(m,e,130,P,cz,k)
a=m.M
q6=m.ExcPending
if q6!=0{goto a
}
goto aM
fS:jI=jH
goto fT
cM:p=Y
aK=jK
goto e
cN:Fn23551(m,bO)
a=m.M
rf=m.ExcPending
if rf!=0{goto a
}
goto cO
cT:cW=Fn23486(m,e,15)
a=m.M
rk=m.ExcPending
if rk!=0{goto a
}
rl=Fn23580(m,l0,b,116,0,I,U,d+96,d+48)
a=m.M
rm=m.ExcPending
if rm!=0{goto a
}
if cW==0{goto n
}
jL= *_i32(a,uint32(e)+108)
if jL-1==cW{goto fY
}
rn= *_i32(a,uint32(e))
ro=int32(*_u8(a,uint32(rn)+87))
if ro!=0{goto fZ
}
rp= *_i32(a,uint32(e)+104)
jM=rp+cW*20
f0: *_i32(a,uint32(jM)+8)=jL
goto n
cP:rg=0
*_u8(a,uint32(U+(a5-I)))=uint8(rg)
goto cQ
cR:rh=0
*_u8(a,uint32(U+(aJ-I)))=uint8(rh)
goto cS
fY: *_i32(a,uint32(e)+108)=cW
goto n
fZ:jM=28167352
goto f0
cU:if i==a5{goto aN
}
if i==aJ{goto aN
}
rq=Fn23056(m,e,28,i,Y,af,a4)
a=m.M
rr=m.ExcPending
if rr!=0{goto a
}
aN:if E!=1{goto f1
}
jO=Y
f2:if j!=0{goto f3
}
jP=k
f4:rt=Fn23355(m,e,51,jP,Y)
a=m.M
ru=m.ExcPending
if ru!=0{goto a
}
p=jO
aK=jK
goto e
f1:rs= *_i32(a,uint32(l0)+64)
jN=rs-1
*_i32(a,uint32(l0)+64)=jN
jO=jN
goto f2
f3:jP=af
goto f4
cV:rv= *_i32(a,uint32(l0)+64)
ar=rv-1
*_i32(a,uint32(l0)+64)=ar
rw=Fn23355(m,e,36,y,Y)
a=m.M
rx=m.ExcPending
if rx!=0{goto a
}
cX= *_i32(a,uint32(e)+108)
if a6!=0{goto f5
}
rG=Fn23355(m,e,136,y,af)
a=m.M
rH=m.ExcPending
if rH!=0{goto a
}
rI=Fn23056(m,e,28,i,ar,af,0)
a=m.M
rJ=m.ExcPending
if rJ!=0{goto a
}
p=ar
aK=cX
goto e
f5:if T==2{p=ar
aK=cX
goto e
}
if j!=0{goto f6
}
rC=Fn23355(m,e,137,y,k)
a=m.M
rD=m.ExcPending
if rD!=0{goto a
}
rE=Fn23356(m,e,31,i,ar,k)
a=m.M
rF=m.ExcPending
if rF!=0{goto a
}
p=ar
aK=cX
goto e
f6:fh=base.I32_extend16_s(bP)
if 0<fh{goto f7
}
f8:rA=Fn23056(m,e,28,i,ar,bN,fh)
a=m.M
rB=m.ExcPending
if rB!=0{goto a
}
p=ar
aK=cX
goto e
f7:cY=0
f9:ry=Fn23356(m,e,96,y,cY,cY+bN)
a=m.M
rz=m.ExcPending
if rz!=0{goto a
}
jQ=cY+1
if fh!=jQ{cY=jQ
goto f9
}
goto f8
cW:if bu!=0{goto ga
}
rS=Fn23356(m,e,96,y,gJ,X)
a=m.M
rT=m.ExcPending
if rT!=0{goto a
}
gb:rU=Fn23487(m,e,13,X)
a=m.M
rV=m.ExcPending
if rV!=0{goto a
}
goto cX
ga:Fn23480(m,l0,aT,X)
a=m.M
rR=m.ExcPending
if rR!=0{goto a
}
goto gb
cY:rW=Fn23590(m,l0,b)
a=m.M
rX=m.ExcPending
if rX!=0{goto a
}
jR=rW
goto cZ
c0:jS=jR|rY
jT=0
z=jT
fj=jT
gc:cZ= *_i32(a,uint32(b)+4)
c0=base.I32_extend16_s(z)
if c0<0{c6=c0
goto K
}
r1= *_i32(a,uint32(b)+28)
if r1&32==0{c6=c0
goto K
}
if z&65535==0{goto gd
}
c1=0
if 3<=uint32(z-1){goto ge
}
jW=c1
jX=c1
gf:fm=cZ+jW*12+10
jY=fj&3
jZ=jX
gg:r6=int32(*_u16(a,uint32(fm)))
j0=1
j1=int32(uint32(r6^-1)>>5)&j0+jZ
j2=jY-j0
if j2!=0{fm=fm+12
jY=j2
jZ=j1
goto gg
}
c5=j1
aO:r7=int32(*_u8(a,uint32(cZ+c0*12)+10))
if r7&32==0{goto gh
}
r8=int32(*_u16(a,uint32(b)+36))
c6=r8+(z-c5)
K:j3=ib+base.I32_extend16_s(c6)
if jS== -1{goto L
}
j4=int32(*_u16(a,uint32(cZ+z*12)+10))
if uint32(z)<=31{goto gi
}
if j4&1==0{goto aP
}
L:Fn23579(m,e,b,i,z,j3)
a=m.M
r9=m.ExcPending
if r9!=0{goto a
}
gj:j5=1
j6=z+j5
sc=int32(*_i16(a,uint32(b)+34))
if j6<sc{z=j6
fj=fj+j5
goto gc
}
goto c1
gd:c5=0
goto aO
ge:a7=cZ+46
jU=c1
jV=c1
gk:r2=int32(*_u16(a,uint32(a7-36)))
c2= -1
c3=5
c4=1
r3=int32(*_u16(a,uint32(a7-24)))
r4=int32(*_u16(a,uint32(a7-12)))
r5=int32(*_u16(a,uint32(a7)))
fk=int32(uint32(r2^c2)>>(uint(c3)%32))&c4+jV+int32(uint32(r3^c2)>>(uint(c3)%32))&c4+int32(uint32(r4^c2)>>(uint(c3)%32))&c4+int32(uint32(r5^c2)>>(uint(c3)%32))&c4
fl=jU+4
if z&2147450876!=fl{a7=a7+48
jU=fl
jV=fk
goto gk
}
if z&3==0{c5=fk
goto aO
}
jW=fl
jX=fk
goto gf
gh:c6=c5
goto K
aP:sa=Fn23355(m,e,77,0,j3)
a=m.M
sb=m.ExcPending
if sb!=0{goto a
}
goto gj
gi:if int32(uint32(jS)>>(uint(z)%32))&1!=0{goto L
}
if j4&1!=0{goto L
}
goto aP
c2:sh= *_i32(a,uint32(d)+56)
q=aZ
fn=f
fo=10
a8=0
j9=j8
aL=bQ
gl:si=int32(*_i16(a,uint32(b)+32))
if si==a8{goto gm
}
sn= *_i32(a,uint32(b)+4)
kc=int32(*_u16(a,uint32(sn+fo)))
if kc&96!=0{goto gn
}
fq= *_i32(a,uint32(fn))
if 0<=fq{goto gp
}
if sh&1==0{goto aQ
}
if 31<uint32(a8){goto aQ
}
if int32(uint32(sf)>>(uint(a8)%32))&1==0{goto gq
}
aQ:Fn23579(m,e,b,i,a8,q)
a=m.M
ss=m.ExcPending
if ss!=0{goto a
}
aM=q
as=0
h:ke=1
kf=a8+ke
kg=int32(*_i16(a,uint32(b)+34))
if kf<kg{q=aM+ke
fn=fn+4
fo=fo+12
a8=kf
j9=kg
aL=as
goto gl
}
kh=as
goto c3
gm:fp= *_i32(a,uint32(e)+108)
sj= *_i32(a,uint32(e)+112)
if!(sj<=fp){*_i32(a,uint32(e)+108)=fp+1
sm= *_i32(a,uint32(e)+104)
c7=sm+fp*20
kb=0
*_i32(a,uint32(c7)+16)=kb
*_i32(a,uint32(c7)+12)=kb
*_i32(a,uint32(c7)+8)=q
*_i64(a,uint32(c7))=77
aM=q
as=aL
goto h
}
ka=0
sk=Fn23055(m,e,77,ka,q,ka)
a=m.M
sl=m.ExcPending
if sl!=0{goto a
}
aM=q
as=aL
goto h
gn:aM=kc<<26>>31+q
as=aL
goto h
gp:if a6!=0{goto gr
}
sq= *_i32(a,uint32(l2+8+fq<<4))
Fn23480(m,l0,sq,q)
a=m.M
sr=m.ExcPending
if sr!=0{goto a
}
aM=q
as=aL
goto h
gr:if T==2{goto gs
}
kd=base.I32_extend16_s(bP)
gt:so=Fn23356(m,e,96,y,fq+kd,q)
a=m.M
sp=m.ExcPending
if sp!=0{goto a
}
aM=q
as=aL
goto h
gs:kd=j9
goto gt
gq:st=Fn23355(m,e,77,0,q)
a=m.M
su=m.ExcPending
if su!=0{goto a
}
aM=q
as=aL
goto h
c4:Fn23592(m,l0,aZ,b)
a=m.M
sw=m.ExcPending
if sw!=0{goto a
}
goto c5
c6:sA=Fn23056(m,e,28,i,p,af,a4)
a=m.M
sB=m.ExcPending
if sB!=0{goto a
}
goto c7
c8:a9=aZ
c8=0
fr=f
fs=10
c9=ki
gu:sE= *_i32(a,uint32(b)+4)
kj=int32(*_u16(a,uint32(sE+fs)))
if kj&96!=0{goto gv
}
sF= *_i32(a,uint32(fr))
if 0<=sF{da=a9
bR=c9
goto M
}
sG=int32(*_i16(a,uint32(b)+32))
if c8==sG{da=a9
bR=c9
goto M
}
Fn23579(m,e,b,i,c8,a9)
a=m.M
sH=m.ExcPending
if sH!=0{goto a
}
sI=int32(*_u16(a,uint32(b)+34))
da=a9
bR=sI
M:kk=1
kl=c8+kk
if kl<base.I32_extend16_s(bR){a9=da+kk
c8=kl
fr=fr+4
fs=fs+12
c9=bR
goto gu
}
goto c9
gv:da=kj<<26>>31+a9
bR=c9
goto M
da:sN=Fn23056(m,e,28,i,p,af,a4)
a=m.M
sO=m.ExcPending
if sO!=0{goto a
}
goto ax
db:Fn23595(m,l0,b,k,0,f,aV)
a=m.M
sR=m.ExcPending
if sR!=0{goto a
}
goto dc
dd:sT=Fn23487(m,e,145,i)
a=m.M
sU=m.ExcPending
if sU!=0{goto a
}
goto de
df:sV=Fn23355(m,e,132,i,0)
a=m.M
sW=m.ExcPending
if sW!=0{goto a
}
goto dg
dh:Fn23595(m,l0,b,0,X,f,aV)
a=m.M
sX=m.ExcPending
if sX!=0{goto a
}
if E==2{goto gw
}
ko=4
gx:kp=0
Fn23597(m,l0,b,i,aS,X,av,ko,kp,kp)
a=m.M
sY=m.ExcPending
if sY!=0{goto a
}
ft=0
sZ= *_i32(a,uint32(l0))
s0=int32(*_u8(a,uint32(sZ)+33))
if s0&64==ft{goto N
}
db= *_i32(a,uint32(b)+60)
fu= *_i32(a,uint32(b))
kq=int32(*_u8(a,uint32(fu)))
if kq!=0{goto gy
}
fw=ft
gz:kv= *_i32(a,uint32(db)+68)
if kv!=0{goto gA
}
kx=db+60
ky=db- -64
gB:kz=28167332
kA= *_i32(a,uint32(kx))
if kA==0{fA=kz
goto O
}
kB=ky
kC=kA
gC:dc= *_i32(a,uint32(kB))
s3= *_i32(a,uint32(dc)+16)
if fw!=s3{goto aR
}
s4= *_i32(a,uint32(dc)+12)
fx=fu
fy=s4
gD:fz=int32(*_u8(a,uint32(fy)))
kD=int32(*_u8(a,uint32(fx)))
if fz==kD{goto gE
}
s5=int32(*_u8(a,uint32(fz)+uint32(_consts[39])))
s6=int32(*_u8(a,uint32(kD)+uint32(_consts[39])))
if s5!=s6{goto aR
}
gF:kE=1
fx=fx+kE
fy=fy+kE
goto gD
gw:ko=6
goto gx
N:bV=l1
ba=l2
bW=l3
bX=d
bY=f
bZ=h
b0=aA
b1=aB
goto B
gy:fv=fu+1
kr=kq
ks=ft
gG:kt=(ks+kr&223)* -1640531535
ku=int32(*_u8(a,uint32(fv)))
if ku!=0{fv=fv+1
kr=ku
ks=kt
goto gG
}
fw=kt
goto gz
gA:s1= *_i32(a,uint32(db)+56)
s2=base.I32_rem_u_s(fw,s1)
kw=kv+s2<<3
kx=kw
ky=kw+4
goto gB
O:kG= *_i32(a,uint32(fA)+8)
if kG==0{goto N
}
bS=kG
gH:if f==0{goto P
}
kH= *_i32(a,uint32(bS)+20)
if kH<=0{goto i
}
kI=int32(*_i16(a,uint32(b)+34))
if kI<=0{goto i
}
fB=0
gI:kJ= *_i32(a,uint32(bS+fB<<3)+40)
bT=0
gJ:s7= *_i32(a,uint32(f+bT<<2))
if s7<0{goto gK
}
gL:s9= *_i32(a,uint32(b)+4)
kK=s9+bT*12
if kJ!=0{goto gM
}
td=int32(*_u8(a,uint32(kK)+10))
if td&1!=0{goto P
}
Q:kN=bT+1
if kN!=kI{bT=kN
goto gJ
}
kO=fB+1
if kO!=kH{fB=kO
goto gI
}
i:k0= *_i32(a,uint32(bS)+12)
if k0!=0{bS=k0
goto gH
}
goto N
gN:fA=kz
goto O
aR:kF=kC-1
if kF!=0{kB=dc
kC=kF
goto gC
}
goto gN
gE:if fz!=0{goto gF
}
fA=dc
goto O
P:dd=Fn23773(m,l0,b,bS,l2)
a=m.M
te=m.ExcPending
if te!=0{goto a
}
if dd==0{goto i
}
kP= *_i32(a,uint32(l0)+8)
if kP==0{goto gO
}
de=kP
gP:kQ= *_i32(a,uint32(l0)+120)
if kQ!=0{goto gQ
}
kR=l0
gR:kS= *_i32(a,uint32(kR)+128)
if kS!=0{goto gS
}
gT:kU=Fn23770(m,l0,dd,b,2)
a=m.M
to=m.ExcPending
if to!=0{goto a
}
tp= *_i32(a,uint32(l0))
*_i32(a,uint32(tp)+68)= -1
if kU==0{goto i
}
kV=kU
gU:tq= *_i32(a,uint32(dd))
if tq!=0{goto gV
}
kW=1
gW:kX=0
tt= *_i32(a,uint32(l0)+48)
kY=tt+1
*_i32(a,uint32(l0)+48)=kY
tu= *_i32(a,uint32(kV)+8)
tv=Fn23478(m,de,50,k,kX,kY,tu,-4)
a=m.M
tw=m.ExcPending
if tw!=0{goto a
}
kZ= *_i32(a,uint32(de)+108)
if kZ<=0{goto i
}
tx= *_i32(a,uint32(de)+104)
*_u16(a,uint32(tx+kZ*20-18))=uint16(base.B2i32(kW==kX))
goto i
gK:if aV==0{goto Q
}
s8=int32(*_i16(a,uint32(b)+32))
if bT!=s8{goto Q
}
goto gL
gM:ta= *_i32(a,uint32(kK))
fC=kJ
fD=ta
gX:fE=int32(*_u8(a,uint32(fD)))
kL=int32(*_u8(a,uint32(fC)))
if fE==kL{goto gY
}
tb=int32(*_u8(a,uint32(fE)+uint32(_consts[39])))
tc=int32(*_u8(a,uint32(kL)+uint32(_consts[39])))
if tb!=tc{goto Q
}
gZ:kM=1
fC=fC+kM
fD=fD+kM
goto gX
gY:if fE!=0{goto gZ
}
goto P
gO:tf= *_i32(a,uint32(l0)+120)
if tf!=0{goto aS
}
tg= *_i32(a,uint32(l0))
th=int32(*_u8(a,uint32(tg)+80))
if th&8!=0{goto aS
}
ti=int32(*_u16(a,uint32(l0)+27))
tj=ti|128
*_u16(a,uint32(l0)+27)=uint16(tj)
aS:tk=Fn23043(m,l0)
a=m.M
tl=m.ExcPending
if tl!=0{goto a
}
de=tk
goto gP
gQ:kR=kQ
goto gR
gS:bU=kS
g0:tm= *_i32(a,uint32(bU))
if dd==tm{goto g1
}
g2:kT= *_i32(a,uint32(bU)+4)
if kT!=0{bU=kT
goto g0
}
goto gT
g1:tn= *_i32(a,uint32(bU)+12)
if tn==2{kV=bU
goto gU
}
goto g2
gV:tr= *_i32(a,uint32(l0))
ts=int32(*_u8(a,uint32(tr)+33))
kW=ts&32
goto gW
di:k1=6
goto dj
dk:tz=Fn23355(m,e,88,Z,1)
a=m.M
tA=m.ExcPending
if tA!=0{goto a
}
goto dl
dm:Fn23593(m,l0,v,130,ba,2,b,k,l4,p)
a=m.M
tB=m.ExcPending
if tB!=0{goto a
}
goto dn
do:Fn23542(m,e,p)
a=m.M
tC=m.ExcPending
if tC!=0{goto a
}
Fn23551(m,bO)
a=m.M
tD=m.ExcPending
if tD!=0{goto a
}
goto ay
ac:tS= *_i32(a,uint32(r)+528)
if tS==0{k3=b3
k4=b4
k5=b5
k6=b6
fF=Q
k7=r
goto aa
}
Fn22852(m,r,Q)
a=m.M
tT=m.ExcPending
if tT!=0{goto a
}
R=b3
F=b4
G=b5
S=b6
A=r
goto b
bJ:tP= *_i32(a,uint32(r)+344)
*_i32(a,uint32(Q))=tP
*_i32(a,uint32(r)+344)=Q
R=b3
F=b4
G=b5
S=b6
A=r
goto b
bH:tV= *(*int32)(unsafe.Add(a,_consts[33]))
tW=m.T0[tV].(func(*base.Module,int32)int32)(m,fF)
a=m.M
tX=m.ExcPending
if tX!=0{goto a
}
tY=28166848
tZ= *(*int32)(unsafe.Add(a,_consts[37]))
*(*int32)(unsafe.Add(a,_consts[37]))=tZ-tW
t0=28166884
t1= *(*int32)(unsafe.Add(a,_consts[38]))
*(*int32)(unsafe.Add(a,_consts[38]))=t1-1
goto bI
a0:Fn23061(m,A,F)
a=m.M
t5=m.ExcPending
if t5!=0{goto a
}
goto a1
a2:Fn22853(m,A,G)
a=m.M
t6=m.ExcPending
if t6!=0{goto a
}
goto T
goto T
}
func Fn30108(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32)int32{a:=m.M
var rZ,t,r0,en,gd,r1,ca,ge,gf,r2,gg,cb,eo,r3,r4,gh int32
var kQ,ep,kR,r5,gi,kS,kT,r6,kU,r7,p,r8,r9,kV,gj,kW int32
var gk,cc,cd,gl,kX,eq,kY,kZ,k0,k1,k2,k3,E,ce,F,gm int32
var cf,er,gn,gp,cg,gq,gr,ao,gs,gt,c,n,gu,gv,gw,gx int32
var bd,gy,gz,G,ch,gA,gB,gC,ap,es,gD,gE,ci,cj,et,gF int32
var eu,ev,gG,ew,k4,sa,gH,ck,sb,k5,k6,sc,be,sd,k7,se int32
var sf,sg,bf,k8,k9,cl,la,lb,gI,gJ,aO,sh,lc,si,sj,sk int32
var sl,bg,sm,ld,sn,so,sp,sq,aP,gK,le,sr,gL,ss,lf,lg int32
var st,bh,su,sv,aQ,sw,gM,gN,gO,sx,gP,lh,sy,gQ,sz,li int32
var lj,sA,bi,sB,sC,aR,sD,gR,gS,gT,sE,gU,lk,sF,gV,sG int32
var ll,lm,sH,bj,ln,sI,sJ,aS,sK,gW,gX,gY,lo,sL,bk,lp int32
var sM,sN,lq,lr,sO,ex,cm,ls,lt,sP,aT,lu,cn,sQ,sR,sS int32
var lv,lw,lx,gZ,g0,ey,ez,ly,lz,lA,sT,lB,lC,lD,lE,sU int32
var lF,lG,lH,g1,g2,g3,bl,g4,g5,aU,lI,lJ,lK,g6,lL,lM int32
var lN,g7,eA,lO,lP,eB,lQ,Z,lR,sV,lS,g8,eC,lT,g9,ha int32
var hb,sW,lU,hc,lV,lW,hd,lX,sX,lY,aV,lZ,co,he,ma,mb int32
var mc,hf,md,sY,me,sZ,hg,hh,hi,mf,eD,hj,cp,hk,hl,s0 int32
var s1,hm,hn,ho,mg,bm,hp,mh,cq,hq,mi,mj,s2,s3,bn,cr int32
var cs,mk,ml,hr,hs,eE,eF,mm,mn,mo,mp,s4,eG,ct,cu,cv int32
var bo,bp,aa,bq,ab,br,aW,aq,bs,bt,bu,ac,bv,bw,bx,f int32
var ar,as,at,by,u,bz,aX,aY,bA,au,aZ,a0,a1,ad,bB,bC int32
var av,bD,bE,bF,bG,bH,bI,a2,bJ,s5,eH,eI,eJ,mq,s6,ht int32
var mr,ms,mt,g,s7,s8,hu,s9,ta,tb,hv,hw,hx,cw,hy,Q int32
var mu,mv,h,tc,td,te,mw,hz,tf,tg,mx,hA,my,mz,bK,cx int32
var eK,hB,hC,th,a3,hD,eL,mA,mB,ti,eM,mC,tj,mD,tk,mE int32
var mF,tl,mG,mH,tm,mI,hE,eN,hF,mJ,mK,tn,mL,to,tp,tq int32
var mM,tr,eO,mN,ts,eP,tt,mO,tu,mP,tv,mQ,tw,hG,mR,eQ int32
var tx,hH,mS,mT,mU,ty,eR,mV,mW,hI,tz,tA,mX,mY,tB,mZ int32
var tC,tD,m0,tE,m1,m2,tF,tG,m3,tH,m4,m5,hJ,eS,hK,m6 int32
var hL,tI,hM,m7,m8,m9,hN,na,eT,nb,tJ,hO,nc,nd,tK,ne int32
var hP,nf,ng,hQ,tL,tM,tN,hR,hS,nh,ni,hT,cy,hU,nj,tO int32
var tP,tQ,nk,nl,z,eU,tR,hV,hW,nm,nn,aw,bL,hX,hY,tS int32
var cz,hZ,no,np,tT,h0,eV,nq,nr,ns,tU,h1,nt,tV,nu,h2 int32
var tW,nv,tX,nw,tY,h3,h4,nx,eW,ny,tZ,h5,nz,nA,h6,nB int32
var nC,h7,t0,nD,h8,h9,ia,ib,ic,id,ie,ig,ih,ii,ij,ik int32
var il,eX,im,in,eY,io,ip,iq,ir,is,it,iu,iv,iw,ix,iy int32
var iz,iA,cA,iB,iC,iD,iE,iF,iG,iH,iI,iJ,iK,iL,t1,t2 int32
var cB,cC,cD,cE,cF,cG,cH,cI,i,bM,bN,cJ,cK,w,A,cL int32
var ax,cM,cN,a4,cO,cP,cQ,cR,cS,ay,cT,cU,cV,bO,cW,a5 int32
var cX,cY,cZ,c0,bP,c1,c2,c3,c4,nE,iM,nF,nG,t3,iN,nH int32
var c5,c6,t4,nI,nJ,t5,bQ,nK,t6,t7,a6,nL,t8,nM,t9,nN int32
var ua,ub,nO,uc,nP,nQ,nR,ud,c7,c8,c9,da,db,dc,dd,de int32
var df,dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du int32
var dv,dw,dx,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK int32
var dL,eZ,e0,e1,e2,iO,iP,e3,e4,e5,e6,e7,e8,e9,fa,dM int32
var iQ,iR,iS,fb,iT,iU,iV,iW,iX,iY,iZ,i0,i1,fc,fd,i2 int32
var i3,i4,i5,i6,i7,i8,i9,ja,jb,nS,ue,nT,nU,nV,nW,nX int32
var nY,nZ,n0,n1,n2,n3,jc,n4,n5,n6,n7,v,ae,x,y,af int32
var ag,ah,ai,aj,az,aA,d,q,aB,R,S,H,aC,n8,jd,uf int32
var k,I,ak,ug,l,r,n9,uh,T,oa,je,ob,ui,o,oc,od int32
var uj,b,dN,jf,oe,of,og,oh,e,uk,ul,um,oi,jg,un,uo int32
var up,oj,ok,ol,bR,om,on,bS,oo,op,oq,or,os,ot,ou,ov int32
var jh,fe,ji,ow,ox,jj,oy,oz,oA,oB,oC,oD,oE,oF,ff,oG int32
var uq,ur,us,ut,oH,oI,jk,jl,jm,uu,uv,uw,ux,oJ,oK,oL int32
var jn,oM,jo,oN,fg,oO,oP,oQ,oR,oS,fh,fi,oT,oU,fj,uy int32
var uz,uA,uB,oV,fk,jp,uC,uD,uE,uF,oW,oX,jq,oY,jr,oZ int32
var fl,o0,o1,o2,o3,fm,fn,o4,o5,fo,uG,uH,uI,uJ,o6,fp int32
var js,uK,uL,uM,uN,o7,o8,jt,o9,ju,pa,fq,pb,pc,pd,pe int32
var fr,fs,pf,pg,uO,uP,uQ,uR,ph,ft,jv,uS,uT,uU,uV,pi int32
var pj,jw,pk,jx,pl,fu,pm,pn,po,pp,fv,fw,pq,pr,jy,uW int32
var uX,uY,uZ,ps,fx,jz,u0,u1,u2,u3,pt,pu,dO,pv,pw,px int32
var fy,u4,py,fz,fA,jA,u5,u6,jB,pz,pA,pB,pC,pD,pE,pF int32
var jC,jD,pG,dP,jE,jF,pH,jG,pI,fB,pJ,jH,pK,pL,pM,jI int32
var jJ,pN,pO,u7,aD,pP,pQ,dQ,fC,dR,bT,fD,fE,dS,fF,pR int32
var pS,pT,u8,aE,pU,pV,U,pW,pX,jK,pY,jL,pZ,p0,p1,a7 int32
var u9,va,jM,p2,vb,vc,vd,jN,ve,jO,s,p3,jP,fG,jQ,jR int32
var jS,p4,p5,p6,a8,dT,p7,vf,p8,p9,vg,qa,vh,vi,vj,jT int32
var fH,qb,qc,qd,dU,dV,fI,vk,vl,dW,qe,vm,vn,jU,qf,qg int32
var qh,qi,qj,bU,jV,jW,qk,ql,qm,vo,J,fJ,dX,jX,qn,bV int32
var vp,qo,vq,vr,qp,vs,vt,qq,bW,vu,qr,vv,vw,qs,vx,vy int32
var fK,fL,qt,B,vz,bX,vA,jY,vB,vC,qu,vD,vE,qv,vF,qw int32
var vG,vH,qx,qy,vI,vJ,vK,qz,dY,qA,qB,dZ,qC,fM,jZ,vL int32
var d0,vM,vN,qD,d1,qE,qF,d2,qG,fN,j0,qH,j1,qI,qJ,j2 int32
var j3,qK,qL,qM,vO,j4,vP,qN,qO,d3,j5,qP,bY,qQ,qR,vQ int32
var vR,j6,qS,vS,j7,vT,fO,vU,vV,a9,vW,j8,j9,ka,vX,kb int32
var fP,qT,qU,qV,vY,kc,qW,vZ,qX,qY,qZ,v0,v1,q0,kd,v2 int32
var ke,q1,v3,v4,q2,kf,q3,v5,kg,v6,fQ,v7,v8,ba,v9,kh int32
var ki,kj,wa,q4,wb,q5,q6,kk,wc,d4,wd,we,q7,q8,q9,ra int32
var K,aF,aG,aH,aI,j,al,L,V,W,aJ,C,X,am,aK,aL int32
var N,an,fR,kl,wf,d5,km,kn,wg,ko,d6,fS,wh,wi,kp,rb int32
var fT,rc,wj,kq,rd,re,wk,wl,rf,rg,wm,kr,wn,d7,fU,wo int32
var rh,ri,wp,bZ,rj,wq,wr,bb,rk,ws,rl,wt,rm,wu,wv,rn int32
var ww,fV,fW,fX,fY,fZ,f0,f1,d8,d9,ea,f2,eb,ec,f3,f4 int32
var f5,ed,f6,ks,kt,ku,ee,kv,wx,O,D,Y,wy,wz,kw,kx int32
var f7,ky,wA,wB,wC,kz,kA int32
var ro,rp,b0,P,f8,wD,kB,wE,rq,kC,wF,rr,kD,wG,rs,wH int64
var kE,wI,rt,wJ,ru,wK,rv,kF,b1,b2,ef,eg,b3,b4,b5,b6 int64
var wL,eh,f9,rw,kG,kH,wM,bc,ei,ej,wN,kI,wO,rx,wP,ry int64
var wQ,rz,wR,rA,ga,ek,el,kJ,kK,aM,wS,rB,kL,wT,rC,kM int64
var wU,rD,b7,b8,wV,rE,wW,wX,wY,wZ,b9,w0,rF,kN,rG,kO int64
var gb,rH,rI,w1,rJ,aN,w2,w3,w4,w5,w6,rK,rL,w7,em,rM int64
var w8,w9,xa,xb,xc,rN,xd,rO,xe,xf,rP,rQ,xg,rR,xh,xi int64
var gc,rS,xj,xk,xl,rT,rU,xm,xn,xo,rV,xp,rW,xq,rX,xr int64
var kP,xs,rY int64
_,_,_=sV,sZ,tN
rZ=m.G0
t=rZ-368
m.G0=t
if l4!=0{goto av
}
ro=0
*_i64(a,uint32(t)+40)=ro
rp= -1
*_i64(a,uint32(t)+24)=rp
*_i64(a,uint32(t)+16)=rp
*_i64(a,uint32(t)+8)=ro
p=Fn30193(m,base.I64_extend_i32_s(int32(8528)),1)
a=m.M
if p!=0{goto aw
}
ax:if p==0{O=l11
D=t
Y=p
goto b
}
if l7!=0{goto ay
}
kV=24
az:gj=l9+kV
if l5==0{goto aA
}
kW=1
gk=8
cc=l0*l1
if 26<=l3{goto aB
}
cd=0
aC:gl=1
kX=cd+gl
eq=2
kY=cc-eq
kZ=t+176
k0=t+224
k1=12
k2=4
k3=0-l0
E=l0
ce=l1
F=l2
gm=l3
cf=gl
er=l5
gn=l6
gp=l7
cg=l8
gq=l9
gr=l10
ao=l11
gs=l12
gt=l13
c=gj
n=t
gu=l6+kW
gv=k0+l6*k1
gw=kZ|k2
gx=cd
bd=kY
gy=kX
gz=kX& -2
G=cc
ch=gj+gk
gA=kZ+l6<<(uint(eq)%32)
gB=k0|k1
gC=t+48|k2
ap=p
es=l0-gk
gD=l9+gk
gE=32-cd
ci=l2+kY<<(uint(eq)%32)
P=base.I64_extend_i32_s(cc)
cj=k3
et=l2+4
gF=l9+32
eu=cc-3
ev=cc&kW
gG=cd&gl
f8=base.I64_extend_i32_u(l0)<<32|2
ew=k3<<(uint(eq)%32)
aD:if cf&er==0{eZ=E
e0=ce
e1=F
e2=gm
iO=er
iP=gn
e3=gp
e4=cg
e5=gq
e6=gr
e7=ao
e8=gs
e9=gt
fa=c
dM=n
iQ=gu
iR=gv
iS=gw
fb=cf
iT=gx
iU=bd
iV=gy
iW=gz
iX=G
iY=ch
iZ=gA
i0=gB
i1=gC
fc=ap
fd=es
i2=gD
i3=gE
i4=ci
kJ=P
i5=cj
i6=et
i7=gF
i8=eu
i9=ev
ja=gG
kK=f8
jb=ew
goto l
}
switch cf-1{case 0:goto aE
case 1:goto aF
default:O=ao
D=n
Y=ap
case 3:goto aG
}
b:wy= *_i32(a,uint32(D)+8)
Fn38023(m,wy)
a=m.M
*_i64(a,uint32(D)+8)=0
Fn38023(m,Y)
a=m.M
wz= *_i32(a,uint32(O)+92)
if wz==0{goto aH
}
aI:kz=D
kA=0
v:m.G0=kz+368
return kA
m:wA= *_i32(a,uint32(f7))
wB=Fn30145(m,kw,wA+kx,f7)
a=m.M
wC=m.ExcPending
if wC!=0{goto a
}
kz=ky
kA=wB
goto v
av: *_i32(a,uint32(l10))=0
r0=Fn30109(m,l0,l1,l2,l8,l9)
a=m.M
if r0!=0{goto aJ
}
aK:r6= *_i32(a,uint32(l11)+92)
if r6==0{goto aL
}
aM:kz=t
kA=0
goto v
n:kU=l9+8
r7= *_i32(a,uint32(l9)+12)
if kU!=r7{kw=l11
kx=l12
f7=l13
ky=t
goto m
}
*_i32(a,uint32(l9)+12)=kU
kw=l11
kx=l12
f7=l13
ky=t
goto m
aJ:en= *_i32(a,uint32(l9)+8)
if en==0{goto n
}
gd= *_i32(a,uint32(en)+4)
if gd==0{goto n
}
r1= *_i32(a,uint32(en)+8)
ca=gd
ge=en
gf=gd+r1<<3
aN:r2=int32(*_u8(a,uint32(ca)))
if r2==2{goto aO
}
aP:kQ=ca+8
if gf==kQ{goto aQ
}
gi=kQ
kS=ge
kT=gf
aR:if gi!=0{ca=gi
ge=kS
gf=kT
goto aN
}
aS:if l9!=0{goto n
}
goto aK
aO:gg= *_i32(a,uint32(ca)+4)
cb=base.I32_div_s(gg,l0)
eo=gg-cb*l0
if 7<cb{goto w
}
if 8<eo{goto w
}
r3=int32(*_u8(a,uint32(cb<<4|8-eo)+uint32(_consts[43])))
gh=r3+1
x: *_i32(a,uint32(ca)+4)=gh
goto aP
w:if 6<cb{goto aT
}
if!(eo<=l0-8){r4=int32(*_u8(a,uint32(l0-eo+cb<<4)+uint32(_consts[44])))
gh=r4+1
goto x
}
aT:gh=gg+120
goto x
aQ:ep= *_i32(a,uint32(ge))
if ep==0{goto aS
}
kR= *_i32(a,uint32(ep)+4)
r5= *_i32(a,uint32(ep)+8)
gi=kR
kS=ep
kT=kR+r5<<3
goto aR
aL: *_i32(a,uint32(l11)+92)=1
goto aM
aw: *_i64(a,uint32(p)+3240)= -1
*_i32(a,uint32(p)+3236)=10
r8=65535
*_u16(a,uint32(p)+3248)=uint16(r8)
*_i32(a,uint32(p)+3304)=16843009
r9=1
*_u8(a,uint32(p)+3308)=uint8(r9)
b0=0
*_i64(a,uint32(p)+3256)=b0
*_i64(a,uint32(p)+3264)=b0
*_i64(a,uint32(p)+3272)=b0
*_i64(a,uint32(p)+3280)=b0
*_i64(a,uint32(p)+3288)=b0
*_i64(a,uint32(p)+3296)=b0
*_i32(a,uint32(p))=p+3312
goto ax
ay:kV=48
goto az
y:v=nT
ae=nU
x=nV
y=1
af=nX
ag=nY
ah=nZ
ai=n0
aj=n1
az=n2
aA=n3
d=jc
q=n4
aB=n7
R=jc+8
S=base.B2i32(nW<25)
H=n5
aC=n6
aU:if base.B2i32(af==0)&base.B2i32(y==1)!=0{fV=v
fW=ae
fX=x
fY=af
fZ=ag
f0=ah
f1=ai
d8=aj
d9=az
ea=aA
f2=d
eb=q
ec=y
f3=aB
f4=R
f5=S
ed=H
f6=aC
goto f
}
n8= *_i32(a,uint32(q+40+y<<2))
if n8!=1{goto aV
}
if S!=0{K=v
aF=ae
aG=x
aH=af
aI=ag
j=ah
al=ai
L=aj
V=az
W=aA
aJ=d
C=q
X=y
am=aB
aK=R
aL=S
N=H
an=aC
goto c
}
jd=ag
aW:if y!=1{goto aX
}
k=0
aY:I=ah+y*24
ak=0
ug=m.G0
l=ug-48
m.G0=l
r=ae*v
aM=base.I64_extend_i32_s(r)
n9=2
if aM!=0{goto aZ
}
a0:uh=Fn38022(m,n9*base.I32_wrap_i64(aM))
a=m.M
T=uh
z:if T==0{d4=ak
goto g
}
kL=1
oa=4356
if k<=0{goto a1
}
je=int32(int64(int32(4)<<(uint(k)%32))+int64(oa))
a2:ob=0
wT=base.I64_div_u_s(int64(2147418112),kL)
rC=base.I64_extend_i32_u(je)
if 4294967295<uint64(kL*rC){o=ob
goto A
}
if uint64(wT)<uint64(rC){o=ob
goto A
}
ui=Fn38024(m,base.I32_wrap_i64(kL),je)
a=m.M
o=ui
A:kM=1
oc=33112
od=0
wU=base.I64_div_u_s(int64(2147418112),kM)
rD=base.I64_extend_i32_u(oc)
if 4294967295<uint64(kM*rD){b=od
goto B
}
if uint64(wU)<uint64(rD){b=od
goto B
}
uj=Fn38024(m,base.I32_wrap_i64(kM),oc)
a=m.M
b=uj
B:dN=0
if o==dN{d0=dN
goto h
}
if b==0{d0=dN
goto h
}
*_i32(a,uint32(o)+3232)=o+3236
if 0<k{goto a3
}
a4:og=4432
if k<=0{goto a5
}
oh=int32(int64(int32(4)<<(uint(k)%32))+int64(og))
a6:e=Fn30193(m,base.I64_extend_i32_s(oh),1)
a=m.M
if e!=0{goto a7
}
a8:if e!=0{goto a9
}
Fn38023(m,0)
a=m.M
fM=dN
C:if k<=0{d0=fM
goto h
}
jZ=l+36
if jZ!=0{goto ba
}
bb:d0=fM
h:if b!=0{goto bc
}
bd:Fn38023(m,o)
a=m.M
Fn38023(m,b)
a=m.M
if d0==0{d4=ak
goto g
}
fN=T+r<<1
if 0<r{goto be
}
j2=fN
bf:if k<=0{goto D
}
j3=l+36
qK=Fn30194(m,base.I64_extend_i32_s(int32(1)<<(uint(k)%32)),4)
a=m.M
*_i32(a,uint32(j3))=qK
if qK==0{goto bg
}
*_i32(a,uint32(j3)+8)=k
*_i32(a,uint32(j3)+4)=32-k
qL=1
bh:if qL!=0{goto D
}
d4=ak
g:Fn38023(m,T)
a=m.M
m.G0=l+48
if d4==0{O=aj
D=q
Y=H
goto b
}
Fn30110(m,H,d,k)
a=m.M
wd=m.ExcPending
if wd!=0{goto a
}
xn=Fn30117(m,H)
a=m.M
we=m.ExcPending
if we!=0{goto a
}
xo= *_i64(a,uint32(q+16+y<<3))
if uint64(xo)<=uint64(xn){K=v
aF=ae
aG=x
aH=af
aI=ag
j=ah
al=ai
L=aj
V=az
W=aA
aJ=d
C=q
X=y
am=aB
aK=R
aL=S
N=H
an=aC
goto c
}
q7= *_i32(a,uint32(I)+12)
q8= *_i32(a,uint32(d)+12)
rV= *_i64(a,uint32(d)+16)
xp= *_i64(a,uint32(I)+16)
*_i64(a,uint32(d)+16)=xp
rW= *_i64(a,uint32(d)+8)
xq= *_i64(a,uint32(I)+8)
*_i64(a,uint32(d)+8)=xq
rX= *_i64(a,uint32(d))
xr= *_i64(a,uint32(I))
*_i64(a,uint32(d))=xr
*_i64(a,uint32(I))=rX
*_i64(a,uint32(I)+16)=rV
*_i64(a,uint32(I)+8)=rW
*_i64(a,uint32(q)+240)=rV
*_i64(a,uint32(q)+232)=rW
*_i64(a,uint32(q)+224)=rX
q9=0
ra=I+8
if q7==q9{goto E
}
if q7!=ra{goto E
}
*_i32(a,uint32(d)+12)=R
E:if base.B2i32(q8==R)&base.B2i32(q8!=q9)==0{K=v
aF=ae
aG=x
aH=af
aI=ag
j=ah
al=ai
L=aj
V=az
W=aA
aJ=d
C=q
X=y
am=aB
aK=R
aL=S
N=H
an=aC
goto c
}
*_i32(a,uint32(I)+12)=ra
K=v
aF=ae
aG=x
aH=af
aI=ag
j=ah
al=ai
L=aj
V=az
W=aA
aJ=d
C=q
X=y
am=aB
aK=R
aL=S
N=H
an=aC
c:fR= *_i32(a,uint32(j+X*24)+8)
if fR==0{goto o
}
kl= *_i32(a,uint32(fR)+4)
if kl==0{goto o
}
wf= *_i32(a,uint32(fR)+8)
d5=kl
km=fR
kn=kl+wf<<3
bi:wg=int32(*_u8(a,uint32(d5)))
if wg==2{goto bj
}
bk:rb=d5+8
if kn==rb{goto bl
}
kq=rb
rd=km
re=kn
bm:if kq!=0{d5=kq
km=rd
kn=re
goto bi
}
o:if X!=1{fV=K
fW=aF
fX=aG
fY=aH
fZ=aI
f0=j
f1=al
d8=L
d9=V
ea=W
f2=aJ
eb=C
ec=X
f3=am
f4=aK
f5=aL
ed=N
f6=an
goto f
}
wk= *_i32(a,uint32(C)+44)
if am!=wk{fV=K
fW=aF
fX=aG
fY=aH
fZ=aI
f0=j
f1=al
d8=L
d9=V
ea=W
f2=aJ
eb=C
ec=X
f3=am
f4=aK
f5=aL
ed=N
f6=an
goto f
}
wl= *_i32(a,uint32(al))
if wl!=0{fV=K
fW=aF
fX=aG
fY=aH
fZ=aI
f0=j
f1=al
d8=L
d9=V
ea=W
f2=aJ
eb=C
ec=X
f3=am
f4=aK
f5=aL
ed=N
f6=an
goto f
}
rf= *_i32(a,uint32(j)+32)
rg= *_i32(a,uint32(j)+12)
if rg!=0{goto bn
}
bo:kr=0
*_i32(a,uint32(j)+20)=kr
wn= *_i32(a,uint32(j)+8)
*_i32(a,uint32(j)+16)=wn
*_i32(a,uint32(j)+12)=j+8
*_i32(a,uint32(j)+8)=kr
if rf==kr{ks=L
kt=V
ku=W
ee=C
kv=N
goto F
}
d7=rf
bp:fU= *_i32(a,uint32(j)+16)
if fU==0{goto bq
}
wq= *_i32(a,uint32(fU))
*_i32(a,uint32(j)+16)=wq
wr= *_i32(a,uint32(fU)+4)
bb=fU
rk=wr
br:ws= *_i32(a,uint32(j)+12)
*_i32(a,uint32(ws))=bb
rl=0
*_i32(a,uint32(bb)+8)=rl
*_i32(a,uint32(j)+12)=bb
*_i32(a,uint32(bb))=rl
*_i32(a,uint32(j)+20)=bb
wt= *_i32(a,uint32(d7)+8)
rm=wt<<3
if rm!=0{goto bs
}
bt:wv= *_i32(a,uint32(d7)+8)
*_i32(a,uint32(bb)+8)=wv
rn= *_i32(a,uint32(d7))
if rn!=0{d7=rn
goto bp
}
ks=L
kt=V
ku=W
ee=C
kv=N
F:wx= *_i32(a,uint32(ee)+8)
Fn38023(m,wx)
a=m.M
*_i64(a,uint32(ee)+8)=0
Fn38023(m,kv)
a=m.M
kw=ks
kx=kt
f7=ku
ky=ee
goto m
aA:nT=l0
nU=l1
nV=l2
nW=l3
nX=l7
nY=l8
nZ=l9
n0=l10
n1=l11
n2=l12
n3=l13
jc=gj
n4=t
n5=p
n6=l0-8
n7=0
goto y
aB:cd=l6
goto aC
bu:ue= *_i32(a,uint32(dM)+40)
nT=eZ
nU=e0
nV=e1
nW=e2
nX=e3
nY=e4
nZ=e5
n0=e6
n1=e7
n2=e8
n3=e9
jc=fa
n4=dM
n5=fc
n6=fd
n7=ue
goto y
l:nS=iO&(fb^ -1)
if nS!=0{E=eZ
ce=e0
F=e1
gm=e2
cf=fb<<1
er=nS
gn=iP
gp=e3
cg=e4
gq=e5
gr=e6
ao=e7
gs=e8
gt=e9
c=fa
n=dM
gu=iQ
gv=iR
gw=iS
gx=iT
bd=iU
gy=iV
gz=iW
G=iX
ch=iY
gA=iZ
gB=i0
gC=i1
ap=fc
es=fd
gD=i2
gE=i3
ci=i4
P=kJ
cj=i5
et=i6
gF=i7
eu=i8
ev=i9
gG=ja
f8=kK
ew=jb
goto aD
}
goto bu
i:if eG==0{O=ct
D=cu
Y=cv
goto b
}
bo=E
bp=ce
aa=F
bq=gm
ab=1
br=er
aW=gn
aq=gp
bs=cg
bt=gq
bu=gr
ac=ct
bv=gs
bw=gt
bx=c
f=cu
ar=gu
as=gv
at=gw
by=cf
u=gx
bz=bd
aX=gy
kF=0
aY=gz
bA=G
au=ch
aZ=gA
a0=gB
a1=gC
ad=cv
bB=es
bC=gD
av=gE
bD=ci
b1=P
bE=cj
bF=et
bG=gF
bH=eu
bI=ev
a2=gG
b2=f8
bJ=ew
bv:s5=base.B2i32(ab==1)
if s5&base.B2i32(aq==0)!=0{c7=bo
c8=bp
c9=aa
da=bq
db=br
dc=aW
dd=aq
de=bs
df=bt
dg=bu
dh=ac
di=bv
dj=bw
dk=bx
dl=f
dm=ar
dn=ab
do=as
dp=at
dq=by
dr=u
ds=bz
dt=aX
ga=kF
du=aY
dv=bA
dw=au
dx=aZ
dy=a0
dz=a1
dA=ad
dB=bB
dC=bC
dD=av
dE=bD
ek=b1
dF=bE
dG=bF
dH=bG
dI=bH
dJ=bI
dK=a2
el=b2
dL=bJ
goto j
}
if ab==1{goto bw
}
eH=aW
bx:if ab!=0{goto by
}
eI=0
*_i32(a,uint32(f)+88)=eI
ef=0
*_i64(a,uint32(f)+80)=ef
*_i64(a,uint32(f)+72)=ef
*_i64(a,uint32(f)+64)=ef
*_i64(a,uint32(f)+56)=ef
*_i64(a,uint32(f)+48)=ef
eJ= *_i32(a,uint32(au))
if eJ!=0{goto bz
}
ht=eI
mr=eI
bA:ms=0
*_i32(a,uint32(f)+216)=ms
eg=0
*_i64(a,uint32(f)+208)=eg
*_i64(a,uint32(f)+200)=eg
*_i64(a,uint32(f)+192)=eg
*_i64(a,uint32(f)+184)=eg
*_i64(a,uint32(f)+176)=eg
if u==ms{z=eI
goto G
}
mt=0
if mt<=u{goto bB
}
bK=mt
bC:if ht==0{goto H
}
cx=aa
eK=ht
hB=mr
hC=eJ
bD:th=int32(*_u8(a,uint32(eK)))
if th==0{goto bE
}
eQ=int32(*_u16(a,uint32(eK)+2))
if uint32(eQ)<=511{goto bF
}
hH=1
mS=eQ-hH
mT=base.I32_clz(mS)
mU=int32(uint32(mS)>>(uint(30-mT)%32))&hH|mT<<(uint(hH)%32)^62
bG:ty= *_i32(a,uint32(cx))
if u<0{goto I
}
eR=f+176
mV=aY
bH:mW=2
hI=mU<<(uint(mW)%32)
tz= *_i32(a,uint32(eR))
tA= *_i32(a,uint32(tz))
mX=1024
mY=hI+tA+mX
tB= *_i32(a,uint32(mY))
mZ=1
*_i32(a,uint32(mY))=tB+mZ
tC= *_i32(a,uint32(eR+4))
tD= *_i32(a,uint32(tC))
m0=tD+hI+mX
tE= *_i32(a,uint32(m0))
*_i32(a,uint32(m0))=tE+mZ
m1=eR+8
m2=mV-mW
if m2!=0{eR=m1
mV=m2
goto bH
}
if a2!=0{goto I
}
tF= *_i32(a,uint32(m1))
tG= *_i32(a,uint32(tF))
m3=tG+hI+1024
tH= *_i32(a,uint32(m3))
*_i32(a,uint32(m3))=tH+1
I:m4=ty^ -1
m5=eQ
hJ=cx
bI:eS= *_i32(a,uint32(hJ))
if u<=0{goto J
}
if m4==eS{goto J
}
hK=int32(uint32(eS*506832829)>>(uint(av)%32))
m6=ar
hL=as
bJ:tI= *_i32(a,uint32(hL))
*_i32(a,uint32(tI+hK<<2))=eS
hM=1
m7=m6-hM
if uint32(hM)<uint32(m7){hK=hK>>(uint(hM)%32)
m6=m7
hL=hL-12
goto bJ
}
J:m8=hJ+4
m9=m5-1
if m9!=0{m4=eS
m5=m9
hJ=m8
goto bI
}
hN=m8
K:na=eK+8
if hB==na{goto bK
}
hO=na
nc=hB
nd=hC
bL:if hO!=0{cx=hN
eK=hO
hB=nc
hC=nd
goto bD
}
H:if u<0{z=eH
goto G
}
wL=Fn30117(m,bK)
a=m.M
tK=m.ExcPending
if tK!=0{goto a
}
ne=0
hP=at
nf=ne
ng=ne
eh=wL
bM:hQ=nf+1
tL= *_i32(a,uint32(hP))
f9=Fn30117(m,tL)
a=m.M
tM=m.ExcPending
if tM!=0{goto a
}
tN=base.B2i32(uint64(f9)<uint64(eh))
if uint64(f9)<uint64(eh){goto bN
}
hR=ng
bO:if uint64(f9)<uint64(eh){goto bP
}
rw=eh
bQ:if hQ!=u{hP=hP+4
nf=hQ
ng=hR
eh=rw
goto bM
}
nh=hR
ni=0
bR:hT=f+176
cy=f+224
hU=f+48
nj=aX
bS:tO= *_i32(a,uint32(hU))
if tO!=0{goto bT
}
bU:tQ= *_i32(a,uint32(hT))
Fn38023(m,tQ)
a=m.M
nk=4
nl=nj-1
if nl!=0{hT=hT+nk
cy=cy+12
hU=hU+nk
nj=nl
goto bS
}
if ni!=0{O=ac
D=f
Y=ad
goto b
}
z=nh
G:if 0<z{goto bV
}
bW:if aq==0{h8=bo
h9=bp
ia=aa
ib=bq
ic=br
id=aW
ie=aq
ig=bs
ih=bt
ii=bu
ij=ac
ik=bv
il=bw
eX=bx
im=f
in=ar
eY=z
io=ab
ip=as
iq=at
ir=by
is=u
it=bz
iu=aX
iv=aY
iw=bA
ix=au
iy=aZ
iz=a0
iA=a1
cA=ad
iB=bB
iC=bC
iD=av
iE=bD
kG=b1
iF=bE
iG=bF
iH=bG
iI=bH
iJ=bI
iK=a2
kH=b2
iL=bJ
goto L
}
nD=0
if z==nD{cB=bo
cC=bp
cD=aa
cE=bq
cF=br
cG=aW
cH=aq
cI=bs
i=bt
bM=bu
bN=ac
cJ=bv
cK=bw
w=bx
A=f
cL=ar
ax=ab
cM=as
cN=at
a4=by
cO=u
cP=bz
cQ=aX
bc=kF
cR=aY
cS=bA
ay=au
cT=aZ
cU=a0
cV=a1
bO=ad
cW=bB
a5=bC
cX=av
cY=bD
ei=b1
cZ=bE
c0=bF
bP=bG
c1=bH
c2=bI
c3=a2
ej=b2
c4=bJ
nE=nD
goto bX
}
h8=bo
h9=bp
ia=aa
ib=bq
ic=br
id=aW
ie=aq
ig=bs
ih=bt
ii=bu
ij=ac
ik=bv
il=bw
eX=bx
im=f
in=ar
eY=z
io=ab
ip=as
iq=at
ir=by
is=u
it=bz
iu=aX
iv=aY
iw=bA
ix=au
iy=aZ
iz=a0
iA=a1
cA=ad
iB=bB
iC=bC
iD=av
iE=bD
kG=b1
iF=bE
iG=bF
iH=bG
iI=bH
iJ=bI
iK=a2
kH=b2
iL=bJ
L:Fn30110(m,cA,eX,eY)
a=m.M
t1=m.ExcPending
if t1!=0{goto a
}
wM=Fn30117(m,cA)
a=m.M
t2=m.ExcPending
if t2!=0{goto a
}
cB=h8
cC=h9
cD=ia
cE=ib
cF=ic
cG=id
cH=ie
cI=ig
i=ih
bM=ii
bN=ij
cJ=ik
cK=il
w=eX
A=im
cL=in
ax=io
cM=ip
cN=iq
a4=ir
cO=is
cP=it
cQ=iu
bc=wM
cR=iv
cS=iw
ay=ix
cT=iy
cU=iz
cV=iA
bO=cA
cW=iB
a5=iC
cX=iD
cY=iE
ei=kG
cZ=iF
c0=iG
bP=iH
c1=iI
c2=iJ
c3=iK
ej=kH
c4=iL
nE=eY
bX:iM=A+16+ax<<3
wN= *_i64(a,uint32(iM))
if uint64(wN)<=uint64(bc){c7=cB
c8=cC
c9=cD
da=cE
db=cF
dc=cG
dd=cH
de=cI
df=i
dg=bM
dh=bN
di=cJ
dj=cK
dk=w
dl=A
dm=cL
dn=ax
do=cM
dp=cN
dq=a4
dr=cO
ds=cP
dt=cQ
ga=bc
du=cR
dv=cS
dw=ay
dx=cT
dy=cU
dz=cV
dA=bO
dB=cW
dC=a5
dD=cX
dE=cY
ek=ei
dF=cZ
dG=c0
dH=bP
dI=c1
dJ=c2
dK=c3
el=ej
dL=c4
goto j
}
if ax==1{goto bY
}
nP= *_i32(a,uint32(i)+12)
nQ= *_i32(a,uint32(w)+12)
wP= *_i64(a,uint32(i))
ry= *_i64(a,uint32(w))
*_i64(a,uint32(i))=ry
*_i64(a,uint32(w))=wP
wQ= *_i64(a,uint32(i)+8)
rz= *_i64(a,uint32(w)+8)
*_i64(a,uint32(i)+8)=rz
*_i64(a,uint32(w)+8)=wQ
wR= *_i64(a,uint32(i)+16)
rA= *_i64(a,uint32(w)+16)
*_i64(a,uint32(i)+16)=rA
*_i64(a,uint32(w)+16)=wR
*_i64(a,uint32(A)+240)=rA
*_i64(a,uint32(A)+232)=rz
*_i64(a,uint32(A)+224)=ry
nR=0
if nP==nR{goto M
}
if nP!=a5{goto M
}
*_i32(a,uint32(w)+12)=ay
M:if base.B2i32(nQ==ay)&base.B2i32(nQ!=nR)==0{goto N
}
*_i32(a,uint32(i)+12)=a5
N: *_i64(a,uint32(iM))=bc
*_i32(a,uint32(A+40+ax<<2))=a4
if ax!=0{c7=cB
c8=cC
c9=cD
da=cE
db=cF
dc=cG
dd=cH
de=cI
df=i
dg=bM
dh=bN
di=cJ
dj=cK
dk=w
dl=A
dm=cL
dn=ax
do=cM
dp=cN
dq=a4
dr=cO
ds=cP
dt=cQ
ga=bc
du=cR
dv=cS
dw=ay
dx=cT
dy=cU
dz=cV
dA=bO
dB=cW
dC=a5
dD=cX
dE=cY
ek=ei
dF=cZ
dG=c0
dH=bP
dI=c1
dJ=c2
dK=c3
el=ej
dL=c4
goto j
}
*_i32(a,uint32(bM))=nE
eZ=cB
e0=cC
e1=cD
e2=cE
iO=cF
iP=cG
e3=cH
e4=cI
e5=i
e6=bM
e7=bN
e8=cJ
e9=cK
fa=w
dM=A
iQ=cL
iR=cM
iS=cN
fb=a4
iT=cO
iU=cP
iV=cQ
iW=cR
iX=cS
iY=ay
iZ=cT
i0=cU
i1=cV
fc=bO
fd=cW
i2=a5
i3=cX
i4=cY
kJ=ei
i5=cZ
i6=c0
i7=bP
i8=c1
i9=c2
ja=c3
kK=ej
jb=c4
goto l
aG:lq=4
lr=0
if P!=0{goto bZ
}
b0:sO=Fn38022(m,lq*base.I32_wrap_i64(P))
a=m.M
ex=sO
O: *_i32(a,uint32(n)+8)=ex
if ex==0{O=ao
D=n
Y=ap
goto b
}
*_i32(a,uint32(n)+12)=G
cm=0
ls=128
base.MemoryFill(m,n+224,cm,ls)
base.MemoryFill(m,n+48,cm,ls)
lt=2
if P!=0{goto b1
}
b2:sP=Fn38022(m,lt*base.I32_wrap_i64(P))
a=m.M
aT=sP
P:if aT==0{eG=cm
ct=ao
cu=n
cv=ap
goto i
}
lu=1
cn=aT+bd<<(uint(lu)%32)
*_u16(a,uint32(cn)+2)=uint16(lu)
sQ=base.B2i32(G<2)
if G<2{goto Q
}
if ev!=0{goto b3
}
sR= *_i32(a,uint32(ci))
sS= *_i32(a,uint32(ci)+4)
if sR==sS{goto b4
}
lw=1
b5: *_u16(a,uint32(cn))=uint16(lw)
lx=cn-2
gZ=eu
b6:if bd==0{goto Q
}
g0=2
ey=et+gZ<<(uint(g0)%32)
ez=lx+g0
ly=gZ+g0
b7:lz=ez-2
lA= *_i32(a,uint32(ey-4))
sT= *_i32(a,uint32(ey))
if lA==sT{goto b8
}
lC=1
b9: *_u16(a,uint32(lz))=uint16(lC)
lD=ez-4
lE=ey-8
sU= *_i32(a,uint32(lE))
if lA==sU{goto ca
}
lG=1
cb: *_u16(a,uint32(lD))=uint16(lG)
lH=ly-2
if 1<lH{ey=lE
ez=lD
ly=lH
goto b7
}
Q:g1= -6
g2=25647358
g3=0
cc:bl=g1
g4= -6
g5=0
cd:if bl<=0{goto k
}
aU=base.I32_div_s(bl,E)
lI=bl+cj*aU
if 7<aU{goto R
}
if 8<lI{goto R
}
lJ=aU<<4|8-(g4+E*g3-E*aU)+25647328
ce:lK=int32(*_u8(a,uint32(lJ)))
if 31<uint32(lK){goto k
}
*_i32(a,uint32(n+224+lK<<2))=bl
k:g6=1
lL=g5-g6
if lL!= -13{bl=bl+g6
g4=g4+g6
g5=lL
goto cd
}
lM=g3+1
if lM!=7{g1=E+g1
g2=g2+cj
g3=lM
goto cc
}
lN=0
g7=lN
eA=lN
cf:lO=n+224+g7
lP= *_i32(a,uint32(lO))
if lP!=0{goto cg
}
eB=eA
ch:lQ= *_i32(a,uint32(lO+4))
if lQ!=0{goto ci
}
Z=eB
cj:lR=g7+8
if lR!=128{g7=lR
eA=Z
goto cf
}
sV=base.B2i32(Z<=0)
if Z<=0{goto ck
}
lS=0
g8=lS
eC=lS
cl:lT=n+224
g9= *_i32(a,uint32(lT+g8<<2))
ha=1
hb=lT
cm:sW= *_i32(a,uint32(hb))
lU=sW+1
if Z<=ha{goto cn
}
if lU!=g9{ha=ha+1
hb=hb+4
goto cm
}
cn:if lU!=g9{goto co
}
hc=eC
cp:lV=g8+1
if lV!=Z{g8=lV
eC=hc
goto cl
}
lW=hc
cq:hd= *_i32(a,uint32(n)+8)
lX=0
*_i32(a,uint32(hd))=lX
if sQ==lX{goto cr
}
cs: *_i32(a,uint32(hd))=0
Fn38023(m,aT)
a=m.M
s4=Fn30109(m,E,ce,F,n+8,c)
a=m.M
eG=s4
ct=ao
cu=n
cv=ap
goto i
aE:sN=Fn30109(m,E,ce,F,cg,c)
a=m.M
eG=sN
ct=ao
cu=n
cv=ap
goto i
aF:k4= *_i32(a,uint32(c)+12)
if k4!=0{goto ct
}
cu:gH=0
*_i32(a,uint32(c)+20)=gH
*_i32(a,uint32(c)+12)=ch
ck= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+16)=ck
*_i32(a,uint32(c)+8)=gH
wD=int64(*_u32(a,uint32(F)))
if ck==gH{goto cv
}
sf= *_i32(a,uint32(ck))
*_i32(a,uint32(c)+16)=sf
sg= *_i32(a,uint32(ck)+4)
bf=ck
k8=sg
k9=ch
cw: *_i32(a,uint32(k9))=bf
*_i32(a,uint32(c)+12)=bf
*_i32(a,uint32(bf)+8)=1
*_i32(a,uint32(c)+20)=bf
*_i32(a,uint32(bf))=0
*_i64(a,uint32(k8))=wD<<32|65536
cx:if 2<=G{goto cy
}
cz:sM= *_i32(a,uint32(c)+4)
eG=base.B2i32(sM==0)
ct=ao
cu=n
cv=ap
goto i
ct:sa= *_i32(a,uint32(c)+16)
*_i32(a,uint32(k4))=sa
goto cu
cv:kB=1
sb= *_i32(a,uint32(c))
k5=sb<<3+12
k6=0
wE=base.I64_div_u_s(int64(2147418112),kB)
rq=base.I64_extend_i32_u(k5)
if 4294967295<uint64(kB*rq){be=k6
goto S
}
if uint64(wE)<uint64(rq){be=k6
goto S
}
sc=Fn38022(m,k5*base.I32_wrap_i64(kB))
a=m.M
be=sc
S:if be!=0{k7=be+12
*_i32(a,uint32(be)+4)=k7
se= *_i32(a,uint32(c)+12)
bf=be
k8=k7
k9=se
goto cw
}
sd= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=sd|1
goto cx
cy:cl=1
cA:la=4095
lb=G-cl
if la<=lb{goto cB
}
gI=lb
cC:gJ=0
aO=F+cl<<2
sh= *_i32(a,uint32(aO))
lc=aO-4
si= *_i32(a,uint32(lc))
if sh==si{goto cD
}
bg=gJ
cE:if cl<E{aP=gJ
goto T
}
sm= *_i32(a,uint32(aO))
ld=aO+ew
sn= *_i32(a,uint32(ld))
if sm!=sn{aP=gJ
goto T
}
so= *(*int32)(unsafe.Add(a,_consts[45]))
sp=m.T0[so].(func(*base.Module,int32,int32,int32)int32)(m,aO,ld,gI)
a=m.M
sq=m.ExcPending
if sq!=0{goto a
}
aP=sp
T:if bg<4{goto U
}
if bg<aP{goto U
}
gK= *_i32(a,uint32(c)+20)
if gK!=0{goto cF
}
cG:gL= *_i32(a,uint32(c)+16)
if gL==0{goto cH
}
sv= *_i32(a,uint32(gL))
*_i32(a,uint32(c)+16)=sv
aQ=gL
cI:sw= *_i32(a,uint32(c)+12)
*_i32(a,uint32(sw))=aQ
gM=0
*_i32(a,uint32(aQ)+8)=gM
*_i32(a,uint32(c)+12)=aQ
*_i32(a,uint32(aQ))=gM
*_i32(a,uint32(c)+20)=aQ
gN=aQ
gO=gM
cJ: *_i32(a,uint32(gN)+8)=gO+1
sx= *_i32(a,uint32(gN)+4)
*_i64(a,uint32(sx+gO<<3))=base.I64_extend_i32_u(bg<<16)|4294967298
bk=bg
d:lp=bk+cl
if lp<G{cl=lp
goto cA
}
goto cz
cB:gI=la
goto cC
cD:sj= *(*int32)(unsafe.Add(a,_consts[45]))
sk=m.T0[sj].(func(*base.Module,int32,int32,int32)int32)(m,aO,lc,gI)
a=m.M
sl=m.ExcPending
if sl==0{bg=sk
goto cE
}
a:return 0
U:if 4<=aP{goto cK
}
wH=int64(*_u32(a,uint32(aO)))
gU= *_i32(a,uint32(c)+20)
if gU!=0{goto cL
}
cM:gV= *_i32(a,uint32(c)+16)
if gV==0{goto cN
}
sJ= *_i32(a,uint32(gV))
*_i32(a,uint32(c)+16)=sJ
aS=gV
cO:sK= *_i32(a,uint32(c)+12)
*_i32(a,uint32(sK))=aS
gW=0
*_i32(a,uint32(aS)+8)=gW
*_i32(a,uint32(c)+12)=aS
*_i32(a,uint32(aS))=gW
*_i32(a,uint32(c)+20)=aS
gX=aS
gY=gW
cP:lo=1
*_i32(a,uint32(gX)+8)=gY+lo
sL= *_i32(a,uint32(gX)+4)
*_i64(a,uint32(sL+gY<<3))=wH<<32|65536
bk=lo
goto d
cF:le= *_i32(a,uint32(gK)+8)
sr= *_i32(a,uint32(c))
if le!=sr{gN=gK
gO=le
goto cJ
}
goto cG
cH:kC=1
ss= *_i32(a,uint32(c))
lf=ss<<3+12
lg=0
wF=base.I64_div_u_s(int64(2147418112),kC)
rr=base.I64_extend_i32_u(lf)
if 4294967295<uint64(kC*rr){bh=lg
goto V
}
if uint64(wF)<uint64(rr){bh=lg
goto V
}
st=Fn38022(m,lf*base.I32_wrap_i64(kC))
a=m.M
bh=st
V:if bh!=0{*_i32(a,uint32(bh)+4)=bh+12
aQ=bh
goto cI
}
su= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=su|1
bk=bg
goto d
cK:gP= *_i32(a,uint32(c)+20)
if gP!=0{goto cQ
}
cR:gQ= *_i32(a,uint32(c)+16)
if gQ==0{goto cS
}
sC= *_i32(a,uint32(gQ))
*_i32(a,uint32(c)+16)=sC
aR=gQ
cT:sD= *_i32(a,uint32(c)+12)
*_i32(a,uint32(sD))=aR
gR=0
*_i32(a,uint32(aR)+8)=gR
*_i32(a,uint32(c)+12)=aR
*_i32(a,uint32(aR))=gR
*_i32(a,uint32(c)+20)=aR
gS=aR
gT=gR
cU: *_i32(a,uint32(gS)+8)=gT+1
sE= *_i32(a,uint32(gS)+4)
*_i64(a,uint32(sE+gT<<3))=base.I64_extend_i32_u(aP<<16)|f8
bk=aP
goto d
cQ:lh= *_i32(a,uint32(gP)+8)
sy= *_i32(a,uint32(c))
if lh!=sy{gS=gP
gT=lh
goto cU
}
goto cR
cS:kD=1
sz= *_i32(a,uint32(c))
li=sz<<3+12
lj=0
wG=base.I64_div_u_s(int64(2147418112),kD)
rs=base.I64_extend_i32_u(li)
if 4294967295<uint64(kD*rs){bi=lj
goto W
}
if uint64(wG)<uint64(rs){bi=lj
goto W
}
sA=Fn38022(m,li*base.I32_wrap_i64(kD))
a=m.M
bi=sA
W:if bi!=0{*_i32(a,uint32(bi)+4)=bi+12
aR=bi
goto cT
}
sB= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=sB|1
bk=aP
goto d
cL:lk= *_i32(a,uint32(gU)+8)
sF= *_i32(a,uint32(c))
if lk!=sF{gX=gU
gY=lk
goto cP
}
goto cM
cN:kE=1
sG= *_i32(a,uint32(c))
ll=sG<<3+12
lm=0
wI=base.I64_div_u_s(int64(2147418112),kE)
rt=base.I64_extend_i32_u(ll)
if 4294967295<uint64(kE*rt){bj=lm
goto X
}
if uint64(wI)<uint64(rt){bj=lm
goto X
}
sH=Fn38022(m,ll*base.I32_wrap_i64(kE))
a=m.M
bj=sH
X:if bj!=0{*_i32(a,uint32(bj)+4)=bj+12
aS=bj
goto cO
}
ln=1
sI= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=sI|ln
bk=ln
goto d
bZ:wJ=base.I64_div_u_s(int64(2147418112),P)
ru=base.I64_extend_i32_u(lq)
if 4294967295<uint64(P*ru){ex=lr
goto O
}
if uint64(wJ)<uint64(ru){ex=lr
goto O
}
goto b0
b1:wK=base.I64_div_u_s(int64(2147418112),P)
rv=base.I64_extend_i32_u(lt)
if 4294967295<uint64(P*rv){aT=cm
goto P
}
if uint64(wK)<uint64(rv){aT=cm
goto P
}
goto b2
b3:lx=cn
gZ=bd
goto b6
b4:lv=int32(*_u16(a,uint32(cn)+2))
lw=lv+base.B2i32(lv!=4095)
goto b5
b8:lB=int32(*_u16(a,uint32(ez)))
lC=lB+base.B2i32(lB!=4095)
goto b9
ca:lF=int32(*_u16(a,uint32(lz)))
lG=lF+base.B2i32(lF!=4095)
goto cb
R:if 6<aU{goto k
}
if lI<=es{goto k
}
lJ=g2+(g5+(E*(aU+1)+aU<<4))
goto ce
cg: *_i32(a,uint32(n+224+eA<<2))=lP
eB=eA+1
goto ch
ci: *_i32(a,uint32(n+224+eB<<2))=lQ
Z=eB+1
goto cj
ck:lW=0
goto cq
co: *_i32(a,uint32(n+48+eC<<2))=g9
hc=eC+1
goto cp
cr:sX= *_i32(a,uint32(cg))
lY= -1
aV=lY
lZ=lY
co=1
cV:he=co<<2
ma= *_i32(a,uint32(sX+he))
mb=4095
if ma&mb!=mb{goto p
}
if Z<=0{goto p
}
mc=int32(uint32(ma)>>12)
hf=n+224
md=Z
cW:sY= *_i32(a,uint32(hf))
if sY!=mc{goto cX
}
eE=mc
eF=4095
Y:mm=eF
mn=eE
mo=eF|eE<<12
cY: *_i32(a,uint32(he+hd))=mo
mp=co+1
if mp!=G{aV=mm
lZ=mn
co=mp
goto cV
}
goto cs
p:sZ=base.B2i32(uint32(aV-2)<4093)
if uint32(aV-2)<4093{goto cZ
}
hg=0
c0:if uint32(aV-2)<4093{goto c1
}
hh=0
c2:if uint32(aV-2)<4093{goto c3
}
hi=Z
c4:if 0<hi{goto c5
}
ml=hh
hr=hg
c6:hs=0
if hr<5{mm=hs
mn=hs
mo=hs
goto cY
}
eE=ml
eF=hr
goto Y
cX:me=md-1
if me!=0{hf=hf+4
md=me
goto cW
}
goto p
cZ:hg=aV-1
goto c0
c1:hh=lZ
goto c2
c7:eE=hk
eF=4095
goto Y
c3:hi=lW
goto c4
c5:if uint32(aV-2)<4093{goto c8
}
mf=n+224
c9:eD=hh
hj=0
cp=hg
da:hk= *_i32(a,uint32(mf+hj<<2))
hl=co-hk
if hl<0{cr=eD
cs=cp
goto q
}
s0= *_i32(a,uint32(F+hl<<2))
s1= *_i32(a,uint32(F+he))
if s0!=s1{cr=eD
cs=cp
goto q
}
hm=co
hn=hl
ho=0
db:mg=1
bm=int32(*_u16(a,uint32(aT+hn<<(uint(mg)%32))))
hp=int32(*_u16(a,uint32(aT+hm<<(uint(mg)%32))))
if bm!=hp{goto dc
}
cq=bm+ho
if 4095<uint32(cq){bn=cq
goto r
}
hq=hm+bm
if G<=hq{bn=cq
goto r
}
mi=hn+bm
mj=2
s2= *_i32(a,uint32(F+mi<<(uint(mj)%32)))
s3= *_i32(a,uint32(F+hq<<(uint(mj)%32)))
if s2==s3{hm=hq
hn=mi
ho=cq
goto db
}
bn=cq
r:if bn<=cp{cr=eD
cs=cp
goto q
}
if 4094<uint32(bn){goto c7
}
cr=hk
cs=bn
q:mk=hj+1
if mk!=hi{eD=cr
hj=mk
cp=cs
goto da
}
ml=cr
hr=cs
goto c6
c8:mf=n+48
goto c9
dc:if uint32(bm)<uint32(hp){goto dd
}
mh=hp
de:bn=ho+mh
goto r
dd:mh=bm
goto de
df:eZ=c7
e0=c8
e1=c9
e2=da
iO=db
iP=dc
e3=dd
e4=de
e5=df
e6=dg
e7=dh
e8=di
e9=dj
fa=dk
dM=dl
iQ=dm
iR=do
iS=dp
fb=dq
iT=dr
iU=ds
iV=dt
iW=du
iX=dv
iY=dw
iZ=dx
i0=dy
i1=dz
fc=dA
fd=dB
i2=dC
i3=dD
i4=dE
kJ=ek
i5=dF
i6=dG
i7=dH
i8=dI
i9=dJ
ja=dK
kK=el
jb=dL
goto l
j:if dn!=0{bo=c7
bp=c8
aa=c9
bq=da
ab=dn-1
br=db
aW=dc
aq=dd
bs=de
bt=df
bu=dg
ac=dh
bv=di
bw=dj
bx=dk
f=dl
ar=dm
as=do
at=dp
by=dq
u=dr
bz=ds
aX=dt
kF=ga
aY=du
bA=dv
au=dw
aZ=dx
a0=dy
a1=dz
ad=dA
bB=dB
bC=dC
av=dD
bD=dE
b1=ek
bE=dF
bF=dG
bG=dH
bH=dI
bI=dJ
a2=dK
b2=el
bJ=dL
goto bv
}
goto df
bw:eH=0
goto bx
by:h8=bo
h9=bp
ia=aa
ib=bq
ic=br
id=aW
ie=aq
ig=bs
ih=bt
ii=bu
ij=ac
ik=bv
il=bw
eX=bx
im=f
in=ar
eY=eH
io=ab
ip=as
iq=at
ir=by
is=u
it=bz
iu=aX
iv=aY
iw=bA
ix=au
iy=aZ
iz=a0
iA=a1
cA=ad
iB=bB
iC=bC
iD=av
iE=bD
kG=b1
iF=bE
iG=bF
iH=bG
iI=bH
iJ=bI
iK=a2
kH=b2
iL=bJ
goto L
bz:mq= *_i32(a,uint32(eJ)+4)
s6= *_i32(a,uint32(eJ)+8)
ht=mq
mr=mq+s6<<3
goto bA
s:nh=eH
ni=hS
goto bR
bB:g=Fn30193(m,base.I64_extend_i32_s(int32(4432)),1)
a=m.M
if g!=0{goto dg
}
dh: *_i32(a,uint32(f)+176)=g
if g==0{goto di
}
hu=0
*_i32(a,uint32(g)+3236)=hu
s9= *_i32(a,uint32(g))
base.MemoryFill(m,g,int32(0),int32(4432))
*_i32(a,uint32(g))=s9
*_i32(a,uint32(g)+3236)=hu
ta=65535
*_u16(a,uint32(g)+3248)=uint16(ta)
*_i64(a,uint32(g)+3240)= -1
*_i32(a,uint32(g)+3304)=16843009
tb=1
*_u8(a,uint32(g)+3308)=uint8(tb)
b4=0
*_i64(a,uint32(g)+3256)=b4
*_i64(a,uint32(g)+3264)=b4
*_i64(a,uint32(g)+3272)=b4
*_i64(a,uint32(g)+3280)=b4
*_i64(a,uint32(g)+3288)=b4
*_i64(a,uint32(g)+3296)=b4
hv=at
hw=hu
hx=a1
cw=a0
dj:hy=1
Q=hw+hy
mu=4432
if Q<=0{goto dk
}
mv=int32(int64(int32(4)<<(uint(Q)%32))+int64(mu))
dl:h=Fn30193(m,base.I64_extend_i32_s(mv),1)
a=m.M
if h!=0{goto dm
}
dn: *_i32(a,uint32(hv))=h
if h==0{hS=hy
goto s
}
*_i32(a,uint32(h)+3236)=Q
te= *_i32(a,uint32(h))
mw=4432
if Q<=0{goto do
}
hz=int32(int64(int32(4)<<(uint(Q)%32))+int64(mw))
dp:if hz!=0{goto dq
}
dr: *_i32(a,uint32(h))=te
*_i32(a,uint32(h)+3236)=Q
tf=65535
*_u16(a,uint32(h)+3248)=uint16(tf)
*_i64(a,uint32(h)+3240)= -1
*_i32(a,uint32(h)+3304)=16843009
tg=1
*_u8(a,uint32(h)+3308)=uint8(tg)
b6=0
*_i64(a,uint32(h)+3256)=b6
*_i64(a,uint32(h)+3264)=b6
*_i64(a,uint32(h)+3272)=b6
*_i64(a,uint32(h)+3280)=b6
*_i64(a,uint32(h)+3288)=b6
*_i64(a,uint32(h)+3296)=b6
mx=Fn30194(m,base.I64_extend_i32_s(int32(1)<<(uint(Q)%32)),4)
a=m.M
*_i32(a,uint32(cw))=mx
if mx==0{goto ds
}
*_i32(a,uint32(cw)+8)=Q
*_i32(a,uint32(cw)+4)=32-Q
hA=1
dt: *_i32(a,uint32(hx))=hA
if hA==0{hS=hy
goto s
}
my=4
mz=hw+1
if u!=mz{hv=hv+my
hw=mz
hx=hx+my
cw=cw+12
goto dj
}
bK=g
goto bC
dg: *_i64(a,uint32(g)+3240)= -1
*_i32(a,uint32(g)+3236)=0
s7=65535
*_u16(a,uint32(g)+3248)=uint16(s7)
*_i32(a,uint32(g)+3304)=16843009
s8=1
*_u8(a,uint32(g)+3308)=uint8(s8)
b3=0
*_i64(a,uint32(g)+3256)=b3
*_i64(a,uint32(g)+3264)=b3
*_i64(a,uint32(g)+3272)=b3
*_i64(a,uint32(g)+3280)=b3
*_i64(a,uint32(g)+3288)=b3
*_i64(a,uint32(g)+3296)=b3
*_i32(a,uint32(g))=g+3312
goto dh
di:hS=1
goto s
dk:mv=mu
goto dl
dm: *_i64(a,uint32(h)+3240)= -1
*_i32(a,uint32(h)+3236)=Q
tc=65535
*_u16(a,uint32(h)+3248)=uint16(tc)
*_i32(a,uint32(h)+3304)=16843009
td=1
*_u8(a,uint32(h)+3308)=uint8(td)
b5=0
*_i64(a,uint32(h)+3256)=b5
*_i64(a,uint32(h)+3264)=b5
*_i64(a,uint32(h)+3272)=b5
*_i64(a,uint32(h)+3280)=b5
*_i64(a,uint32(h)+3288)=b5
*_i64(a,uint32(h)+3296)=b5
*_i32(a,uint32(h))=h+3312
goto dn
do:hz=mw
goto dp
dq:base.MemoryFill(m,h,int32(0),hz)
goto dr
ds:hA=0
goto dt
bE:a3= *_i32(a,uint32(cx))
hD=255
eL=2
mA=a3&hD<<(uint(eL)%32)
mB=bK+1028+mA
ti= *_i32(a,uint32(mB))
eM=1
*_i32(a,uint32(mB))=ti+eM
mC=int32(uint32(a3)>>8)&hD<<(uint(eL)%32)
tj= *_i32(a,uint32(bK))
mD=mC+tj
tk= *_i32(a,uint32(mD))
*_i32(a,uint32(mD))=tk+eM
mE=int32(uint32(a3)>>24)<<(uint(eL)%32)
mF=bK+2052+mE
tl= *_i32(a,uint32(mF))
*_i32(a,uint32(mF))=tl+eM
mG=int32(uint32(a3)>>16)&hD<<(uint(eL)%32)
mH=bK+4+mG
tm= *_i32(a,uint32(mH))
*_i32(a,uint32(mH))=tm+eM
mI=cx+4
if u<=0{hN=mI
goto K
}
hE=int32(uint32(a3*506832829)>>(uint(av)%32))
eN=aZ
hF=as
mJ=ar
du:mK=hE<<2
tn= *_i32(a,uint32(hF))
mL=mK+tn
to= *_i32(a,uint32(mL))
if a3==to{goto dv
}
*_i32(a,uint32(mL))=a3
eO= *_i32(a,uint32(eN))
mN=eO+mA
ts= *_i32(a,uint32(mN)+1028)
eP=1
*_i32(a,uint32(mN)+1028)=ts+eP
tt= *_i32(a,uint32(eO))
mO=tt+mC
tu= *_i32(a,uint32(mO))
*_i32(a,uint32(mO))=tu+eP
mP=eO+mE
tv= *_i32(a,uint32(mP)+2052)
*_i32(a,uint32(mP)+2052)=tv+eP
mQ=eO+mG
tw= *_i32(a,uint32(mQ)+4)
*_i32(a,uint32(mQ)+4)=tw+eP
dw:hG=1
mR=mJ-hG
if hG<mR{hE=hE>>(uint(hG)%32)
eN=eN-4
hF=hF-12
mJ=mR
goto du
}
hN=mI
goto K
dv:tp= *_i32(a,uint32(eN))
tq= *_i32(a,uint32(tp))
mM=tq+mK+1120
tr= *_i32(a,uint32(mM))
*_i32(a,uint32(mM))=tr+1
goto dw
bF:tx=int32(*_i8(a,uint32(eQ<<1)+uint32(_consts[46])))
mU=tx
goto bG
bK:eT= *_i32(a,uint32(hC))
if eT==0{goto H
}
nb= *_i32(a,uint32(eT)+4)
tJ= *_i32(a,uint32(eT)+8)
hO=nb
nc=nb+tJ<<3
nd=eT
goto bL
bN:hR=hQ
goto bO
bP:rw=f9
goto bQ
bT:if cy!=0{goto dx
}
dy:goto bU
dx:tP= *_i32(a,uint32(cy))
Fn38023(m,tP)
a=m.M
*_i32(a,uint32(cy))=0
goto dy
bV:eU= *_i32(a,uint32(au))
if eU!=0{goto dz
}
h6=f+224
nB=Fn30194(m,base.I64_extend_i32_s(int32(1)<<(uint(z)%32)),4)
a=m.M
*_i32(a,uint32(h6))=nB
if nB==0{goto dA
}
*_i32(a,uint32(h6)+8)=z
*_i32(a,uint32(h6)+4)=32-z
nC=1
dB:if nC==0{O=ac
D=f
Y=ad
goto b
}
t:h7=f+224
if h7!=0{goto dC
}
dD:goto bW
dz:tR= *_i32(a,uint32(eU)+8)
hV= *_i32(a,uint32(eU)+4)
hW=f+224
nm=Fn30194(m,base.I64_extend_i32_s(int32(1)<<(uint(z)%32)),4)
a=m.M
*_i32(a,uint32(hW))=nm
if nm==0{goto dE
}
*_i32(a,uint32(hW)+8)=z
*_i32(a,uint32(hW)+4)=32-z
nn=1
dF:if nn==0{O=ac
D=f
Y=ad
goto b
}
if hV==0{goto t
}
aw=0
bL=hV
hX=eU
hY=hV+tR<<3
dG:tS=int32(*_u8(a,uint32(bL)))
if tS!=0{goto dH
}
h2= *_i32(a,uint32(bL)+4)
tW= *_i32(a,uint32(f)+228)
nv=int32(uint32(h2*506832829)>>(uint(tW)%32))
tX= *_i32(a,uint32(f)+224)
nw=tX+nv<<2
tY= *_i32(a,uint32(nw))
if tY!=h2{goto dI
}
h3=nv
dJ:if 0<=h3{goto dK
}
*_i32(a,uint32(nw))=h2
dL:h4=aw+1
Z:nx=bL+8
if hY==nx{goto dM
}
h5=nx
nz=hX
nA=hY
dN:if h5!=0{aw=h4
bL=h5
hX=nz
hY=nA
goto dG
}
goto t
dE:nn=0
goto dF
dH:cz=int32(*_u16(a,uint32(bL)+2))
if cz==0{h4=aw
goto Z
}
hZ= *_i32(a,uint32(f)+224)
if cz&1!=0{goto dO
}
h0=aw
dP:if cz!=1{goto dQ
}
dR:h4=aw+cz
goto Z
dO:no=2
np= *_i32(a,uint32(aa+aw<<(uint(no)%32)))
tT= *_i32(a,uint32(f)+228)
*_i32(a,uint32(hZ+int32(uint32(np*506832829)>>(uint(tT)%32))<<(uint(no)%32)))=np
h0=aw+1
goto dP
dQ:eV=aa+h0<<2
nq=aw+cz-h0
dS:nr= *_i32(a,uint32(eV))
ns=506832829
tU= *_i32(a,uint32(f)+228)
h1=2
*_i32(a,uint32(hZ+int32(uint32(nr*ns)>>(uint(tU)%32))<<(uint(h1)%32)))=nr
nt= *_i32(a,uint32(eV+4))
tV= *_i32(a,uint32(f)+228)
*_i32(a,uint32(hZ+int32(uint32(nt*ns)>>(uint(tV)%32))<<(uint(h1)%32)))=nt
nu=nq-h1
if nu!=0{eV=eV+8
nq=nu
goto dS
}
goto dR
dI:h3= -1
goto dJ
dK: *_i64(a,uint32(bL))=base.I64_extend_i32_u(h3)<<32|65537
goto dL
dM:eW= *_i32(a,uint32(hX))
if eW==0{goto t
}
ny= *_i32(a,uint32(eW)+4)
tZ= *_i32(a,uint32(eW)+8)
h5=ny
nz=eW
nA=ny+tZ<<3
goto dN
dA:nC=0
goto dB
dC:t0= *_i32(a,uint32(h7))
Fn38023(m,t0)
a=m.M
*_i32(a,uint32(h7))=0
goto dD
dT:ud= *_i32(a,uint32(i)+28)
*_i32(a,uint32(i)+28)=ud|1
O=bN
D=A
Y=bO
goto b
bY:nF= *_i32(a,uint32(ay))
nG= *_i32(a,uint32(i)+36)
if nG!=0{goto dU
}
dV:iN=0
*_i32(a,uint32(i)+44)=iN
*_i32(a,uint32(i)+36)=bP
nH= *_i32(a,uint32(i)+32)
*_i32(a,uint32(i)+40)=nH
*_i32(a,uint32(i)+32)=iN
if nF==iN{goto dW
}
c5=nH
c6=nF
dX:if c5==0{goto dY
}
t6= *_i32(a,uint32(c5))
*_i32(a,uint32(i)+40)=t6
t7= *_i32(a,uint32(c5)+4)
a6=c5
nL=t7
dZ:t8= *_i32(a,uint32(i)+36)
*_i32(a,uint32(t8))=a6
nM=0
*_i32(a,uint32(a6)+8)=nM
*_i32(a,uint32(i)+36)=a6
*_i32(a,uint32(a6))=nM
*_i32(a,uint32(i)+44)=a6
t9= *_i32(a,uint32(c6)+8)
nN=t9<<3
if nN!=0{goto d0
}
d1:ub= *_i32(a,uint32(c6)+8)
*_i32(a,uint32(a6)+8)=ub
nO= *_i32(a,uint32(c6))
if nO==0{goto N
}
uc= *_i32(a,uint32(i)+40)
c5=uc
c6=nO
goto dX
dU:t3= *_i32(a,uint32(i)+40)
*_i32(a,uint32(nG))=t3
goto dV
dW: *_i64(a,uint32(iM))=bc
*_i32(a,uint32(A)+44)=a4
c7=cB
c8=cC
c9=cD
da=cE
db=cF
dc=cG
dd=cH
de=cI
df=i
dg=bM
dh=bN
di=cJ
dj=cK
dk=w
dl=A
dm=cL
dn=ax
do=cM
dp=cN
dq=a4
dr=cO
ds=cP
dt=cQ
ga=bc
du=cR
dv=cS
dw=ay
dx=cT
dy=cU
dz=cV
dA=bO
dB=cW
dC=a5
dD=cX
dE=cY
ek=ei
dF=cZ
dG=c0
dH=bP
dI=c1
dJ=c2
dK=c3
el=ej
dL=c4
goto j
dY:kI=1
t4= *_i32(a,uint32(i)+24)
nI=t4<<3+12
nJ=0
wO=base.I64_div_u_s(int64(2147418112),kI)
rx=base.I64_extend_i32_u(nI)
if 4294967295<uint64(kI*rx){bQ=nJ
goto aa
}
if uint64(wO)<uint64(rx){bQ=nJ
goto aa
}
t5=Fn38022(m,nI*base.I32_wrap_i64(kI))
a=m.M
bQ=t5
aa:if bQ==0{goto dT
}
nK=bQ+12
*_i32(a,uint32(bQ)+4)=nK
a6=bQ
nL=nK
goto dZ
d0:ua= *_i32(a,uint32(c6)+4)
base.MemoryCopy(m,nL,ua,nN)
goto d1
f:if ec!=0{v=fV
ae=fW
x=fX
y=ec-1
af=fY
ag=fZ
ah=f0
ai=f1
aj=d8
az=d9
aA=ea
d=f2
q=eb
aB=f3
R=f4
S=f5
H=ed
aC=f6
goto aU
}
ks=d8
kt=d9
ku=ea
ee=eb
kv=ed
goto F
aV:if S!=0{K=v
aF=ae
aG=x
aH=af
aI=ag
j=ah
al=ai
L=aj
V=az
W=aA
aJ=d
C=q
X=y
am=aB
aK=R
aL=S
N=H
an=aC
goto c
}
if n8==4{jd=q+8
goto aW
}
K=v
aF=ae
aG=x
aH=af
aI=ag
j=ah
al=ai
L=aj
V=az
W=aA
aJ=d
C=q
X=y
am=aB
aK=R
aL=S
N=H
an=aC
goto c
aX:uf= *_i32(a,uint32(ai))
k=uf
goto aY
aZ:wS=base.I64_div_u_s(int64(2147418112),aM)
rB=base.I64_extend_i32_u(n9)
if 4294967295<uint64(aM*rB){T=ak
goto z
}
if uint64(wS)<uint64(rB){T=ak
goto z
}
goto a0
a1:je=oa
goto a2
a3:jf=l+36
oe=Fn30194(m,base.I64_extend_i32_s(int32(1)<<(uint(k)%32)),4)
a=m.M
*_i32(a,uint32(jf))=oe
if oe==0{goto d2
}
*_i32(a,uint32(jf)+8)=k
*_i32(a,uint32(jf)+4)=32-k
of=1
d3:if of==0{d0=dN
goto h
}
goto a4
d2:of=0
goto d3
ab:if b!=0{goto d4
}
d5:fM=0
goto C
a5:oh=og
goto a6
a7: *_i64(a,uint32(e)+3240)= -1
*_i32(a,uint32(e)+3236)=k
uk=65535
*_u16(a,uint32(e)+3248)=uint16(uk)
*_i32(a,uint32(e)+3304)=16843009
ul=1
*_u8(a,uint32(e)+3308)=uint8(ul)
b7=0
*_i64(a,uint32(e)+3256)=b7
*_i64(a,uint32(e)+3264)=b7
*_i64(a,uint32(e)+3272)=b7
*_i64(a,uint32(e)+3280)=b7
*_i64(a,uint32(e)+3288)=b7
*_i64(a,uint32(e)+3296)=b7
*_i32(a,uint32(e))=e+3312
goto a8
a9: *_i32(a,uint32(e)+3236)=k
um= *_i32(a,uint32(e))
oi=4432
if k<=0{goto d6
}
jg=int32(int64(int32(4)<<(uint(k)%32))+int64(oi))
d7:if jg!=0{goto d8
}
d9: *_i32(a,uint32(e))=um
*_i32(a,uint32(e)+3236)=k
un=65535
*_u16(a,uint32(e)+3248)=uint16(un)
*_i64(a,uint32(e)+3240)= -1
*_i32(a,uint32(e)+3304)=16843009
uo=1
*_u8(a,uint32(e)+3308)=uint8(uo)
b8=0
*_i64(a,uint32(e)+3256)=b8
*_i64(a,uint32(e)+3264)=b8
*_i64(a,uint32(e)+3272)=b8
*_i64(a,uint32(e)+3280)=b8
*_i64(a,uint32(e)+3288)=b8
*_i64(a,uint32(e)+3296)=b8
Fn30112(m,I,19013,v,e)
a=m.M
up=m.ExcPending
if up!=0{goto a
}
oj= *_i32(a,uint32(o)+3232)
ok=280
ol= *_i32(a,uint32(e)+3236)
if ol<=0{goto ea
}
bR=int32(int64(int32(1)<<(uint(ol)%32))+int64(ok))
eb:if 0<bR{goto ec
}
ed:oG=bR<<2
if oG==0{goto ac
}
base.MemoryFill(m,oj,int32(0),oG)
ac:jn=0
oM=jn
jo=jn
oN=jn
ee:fg=e+jo
oO=16
oP= *_i32(a,uint32(fg+oO))
oQ= *_i32(a,uint32(fg+12))
oR= *_i32(a,uint32(fg+8))
oS= *_i32(a,uint32(fg+4))
fh=oP+(oQ+(oR+(oS+oM)))
fi=0
oT=oN+base.B2i32(oS!=fi)+base.B2i32(oR!=fi)+base.B2i32(oQ!=fi)+base.B2i32(oP!=fi)
oU=jo+oO
if oU!=1024{oM=fh
jo=oU
oN=oT
goto ee
}
fj=o+1024
if uint32(oT)<=1{goto ef
}
if uint32(fh)<=255{goto eg
}
uz= *(*int32)(unsafe.Add(a,_consts[47]))
uA=m.T0[uz].(func(*base.Module,int32)int32)(m,fh)
a=m.M
uB=m.ExcPending
if uB!=0{goto a
}
oV=uA
eh:fk=0
ei:jp= *_i32(a,uint32(fk+(e+4)))
if uint32(jp)<=255{goto ej
}
uD= *(*int32)(unsafe.Add(a,_consts[47]))
uE=m.T0[uD].(func(*base.Module,int32)int32)(m,jp)
a=m.M
uF=m.ExcPending
if uF!=0{goto a
}
oW=uE
ek: *_i32(a,uint32(fk+fj))=oV-oW
oX=fk+4
if oX!=1024{fk=oX
goto ei
}
el:jq=0
oY=jq
jr=jq
oZ=jq
em:fl=e+jr
o0= *_i32(a,uint32(fl+1040))
o1= *_i32(a,uint32(fl+1036))
o2= *_i32(a,uint32(fl+1032))
o3= *_i32(a,uint32(fl+1028))
fm=o0+(o1+(o2+(o3+oY)))
fn=0
o4=oZ+base.B2i32(o3!=fn)+base.B2i32(o2!=fn)+base.B2i32(o1!=fn)+base.B2i32(o0!=fn)
o5=jr+16
if o5!=1024{oY=fm
jr=o5
oZ=o4
goto em
}
fo=o+2048
if uint32(o4)<=1{goto en
}
if uint32(fm)<=255{goto eo
}
uH= *(*int32)(unsafe.Add(a,_consts[47]))
uI=m.T0[uH].(func(*base.Module,int32)int32)(m,fm)
a=m.M
uJ=m.ExcPending
if uJ!=0{goto a
}
o6=uI
ep:fp=0
eq:js= *_i32(a,uint32(fp+(e+1028)))
if uint32(js)<=255{goto er
}
uL= *(*int32)(unsafe.Add(a,_consts[47]))
uM=m.T0[uL].(func(*base.Module,int32)int32)(m,js)
a=m.M
uN=m.ExcPending
if uN!=0{goto a
}
o7=uM
es: *_i32(a,uint32(fp+fo))=o6-o7
o8=fp+4
if o8!=1024{fp=o8
goto eq
}
et:jt=0
o9=jt
ju=jt
pa=jt
eu:fq=e+ju
pb= *_i32(a,uint32(fq+2064))
pc= *_i32(a,uint32(fq+2060))
pd= *_i32(a,uint32(fq+2056))
pe= *_i32(a,uint32(fq+2052))
fr=pb+(pc+(pd+(pe+o9)))
fs=0
pf=pa+base.B2i32(pe!=fs)+base.B2i32(pd!=fs)+base.B2i32(pc!=fs)+base.B2i32(pb!=fs)
pg=ju+16
if pg!=1024{o9=fr
ju=pg
pa=pf
goto eu
}
if uint32(pf)<=1{goto ev
}
if uint32(fr)<=255{goto ew
}
uP= *(*int32)(unsafe.Add(a,_consts[47]))
uQ=m.T0[uP].(func(*base.Module,int32)int32)(m,fr)
a=m.M
uR=m.ExcPending
if uR!=0{goto a
}
ph=uQ
ex:ft=0
ey:jv= *_i32(a,uint32(ft+(e+2052)))
if uint32(jv)<=255{goto ez
}
uT= *(*int32)(unsafe.Add(a,_consts[47]))
uU=m.T0[uT].(func(*base.Module,int32)int32)(m,jv)
a=m.M
uV=m.ExcPending
if uV!=0{goto a
}
pi=uU
eA: *_i32(a,uint32(ft+o))=ph-pi
pj=ft+4
if pj!=1024{ft=pj
goto ey
}
eB:jw=0
pk=jw
jx=jw
pl=jw
eC:fu=e+jx
pm= *_i32(a,uint32(fu+3088))
pn= *_i32(a,uint32(fu+3084))
po= *_i32(a,uint32(fu+3080))
pp= *_i32(a,uint32(fu+3076))
fv=pm+(pn+(po+(pp+pk)))
fw=0
pq=pl+base.B2i32(pp!=fw)+base.B2i32(po!=fw)+base.B2i32(pn!=fw)+base.B2i32(pm!=fw)
pr=jx+16
if pr!=160{pk=fv
jx=pr
pl=pq
goto eC
}
jy=o+3072
if uint32(pq)<=1{goto eD
}
if uint32(fv)<=255{goto eE
}
uX= *(*int32)(unsafe.Add(a,_consts[47]))
uY=m.T0[uX].(func(*base.Module,int32)int32)(m,fv)
a=m.M
uZ=m.ExcPending
if uZ!=0{goto a
}
ps=uY
eF:fx=0
eG:jz= *_i32(a,uint32(fx+(e+3076)))
if uint32(jz)<=255{goto eH
}
u1= *(*int32)(unsafe.Add(a,_consts[47]))
u2=m.T0[u1].(func(*base.Module,int32)int32)(m,jz)
a=m.M
u3=m.ExcPending
if u3!=0{goto a
}
pt=u2
eI: *_i32(a,uint32(fx+jy))=ps-pt
pu=fx+4
if pu!=160{fx=pu
goto eG
}
eJ:Fn38023(m,e)
a=m.M
dO=0
*_i32(a,uint32(b)+8)=dO
*_i32(a,uint32(b)+uint32(_consts[48]))=dO
*_i32(a,uint32(b)+uint32(_consts[49]))=dO
pv=b+33072
*_i32(a,uint32(b)+uint32(_consts[50]))=pv
*_i32(a,uint32(b)+uint32(_consts[51]))=b+33040
*_i32(a,uint32(b)+uint32(_consts[52]))=b+33008
*_i32(a,uint32(b)+uint32(_consts[53]))=b+32976
*_i32(a,uint32(b)+uint32(_consts[54]))=b+32944
*_i32(a,uint32(b)+uint32(_consts[55]))=b+32912
*_i32(a,uint32(b)+uint32(_consts[56]))=b+32880
*_i32(a,uint32(b)+uint32(_consts[57]))=b+32848
*_i32(a,uint32(b)+uint32(_consts[58]))=b+32816
pw=b+32784
*_i32(a,uint32(b)+uint32(_consts[59]))=pw
*_i32(a,uint32(b)+uint32(_consts[60]))=dO
*_i32(a,uint32(b)+uint32(_consts[61]))=T
*_i64(a,uint32(b))=0
px=4095
if px<=r{goto eK
}
fy=r
eL:if r<=0{goto eM
}
u4= *_i32(a,uint32(o)+3232)
py=b+16
fz=0
fA=25645792
jA=py
eN:if uint32(fz)<=511{goto eO
}
jB=1
pz=fz-jB
pA=base.I32_clz(pz)
pB=30-pA
pC=pB
pD=int32(uint32(pz)>>(uint(pB)%32))&jB|pA<<(uint(jB)%32)^62
eP:pE=2
wV=int64(*_u32(a,uint32(u4+pD<<(uint(pE)%32)+1024)))
*_i64(a,uint32(jA))=wV+base.I64_extend_i32_s(pC)<<23
pF=fz+1
if fy!=pF{fz=pF
fA=fA+pE
jA=jA+8
goto eN
}
jC=1
*_i32(a,uint32(b)+12)=jC
if r==jC{goto eQ
}
if r==2{goto eR
}
jD=1
pG=fy-jD
dP=b+32
jE=jD
jF=0
eS:rE= *_i64(a,uint32(dP-8))
wW= *_i64(a,uint32(dP-16))
if rE!=wW{goto eT
}
jG=jE
eU:wX= *_i64(a,uint32(dP))
if rE!=wX{goto eV
}
fB=jG
eW:pJ=jF+2
if pG&-2!=pJ{dP=dP+16
jE=fB
jF=pJ
goto eS
}
if pG&jD==0{jI=fB
goto ad
}
jH=fB
pK=jF+3
eX:pL=py+pK<<3
wY= *_i64(a,uint32(pL))
wZ= *_i64(a,uint32(pL-8))
if wY==wZ{jI=jH
goto ad
}
pM=jH+1
*_i32(a,uint32(b)+12)=pM
jI=pM
ad:jJ=1
b9=base.I64_extend_i32_u(jI)
ae:pN=16
pO=0
if b9!=0{goto eY
}
eZ:u7=Fn38022(m,pN*base.I32_wrap_i64(b9))
a=m.M
aD=u7
af: *_i32(a,uint32(b)+8)=aD
if aD==0{goto ab
}
*_i64(a,uint32(aD)+8)=4294967296
kN= *_i64(a,uint32(b)+16)
*_i64(a,uint32(aD))=kN
if jJ==0{goto ag
}
if r!=2{goto e0
}
dS=aD
fF=1
rH=kN
e1:rI= *_i64(a,uint32(b+16+fF<<3))
if rH!=rI{goto e2
}
pR=dS
e3: *_i32(a,uint32(pR)+12)=fF+1
ag:pS=8
pT=0
if aM!=0{goto e4
}
e5:u8=Fn38022(m,pS*base.I32_wrap_i64(aM))
a=m.M
aE=u8
ah: *_i32(a,uint32(b)+uint32(_consts[48]))=aE
if aE==0{goto ab
}
if r<=0{goto ai
}
pU=r&7
pV=0
if 8<=uint32(r){goto e6
}
pY=pV
e7:jL=aE+pY<<3
pZ=pU
e8: *_i64(a,uint32(jL))=9223372036854775807
p0=pZ-1
if p0!=0{jL=jL+8
pZ=p0
goto e8
}
ai:p1=0
*_u16(a,uint32(T))=uint16(p1)
a7= *_i32(a,uint32(x))
if p1<k{goto e9
}
fa:w3=int64(*_u32(a,uint32(fo+a7&255<<2)))
vd= *_i32(a,uint32(o)+3232)
jN=1020
w4=int64(*_u32(a,uint32(vd+int32(uint32(a7)>>6)&jN)))
w5=int64(*_u32(a,uint32(fj+int32(uint32(a7)>>14)&jN)))
w6=int64(*_u32(a,uint32(o+int32(uint32(a7)>>22)&jN)))
rK=(w3+(w4+(w5+w6)))*82+50
fb:rL=base.I64_div_u_s(rK,int64(100))
w7= *_i64(a,uint32(aE))
if rL<w7{goto fc
}
fd:if 2<=r{goto fe
}
ff:vI= *_i32(a,uint32(I)+4)
fM=base.B2i32(vI==0)
goto C
d6:jg=oi
goto d7
d8:base.MemoryFill(m,e,int32(0),jg)
goto d9
fg:if uint32(ff)<=255{goto fh
}
ur= *(*int32)(unsafe.Add(a,_consts[47]))
us=m.T0[ur].(func(*base.Module,int32)int32)(m,ff)
a=m.M
ut=m.ExcPending
if ut!=0{goto a
}
oH=us
fi:oI=bR
jk=oj
jl=on
fj:jm= *_i32(a,uint32(jl))
if uint32(jm)<=255{goto fk
}
uv= *(*int32)(unsafe.Add(a,_consts[47]))
uw=m.T0[uv].(func(*base.Module,int32)int32)(m,jm)
a=m.M
ux=m.ExcPending
if ux!=0{goto a
}
oJ=uw
fl: *_i32(a,uint32(jk))=oH-oJ
oK=4
oL=oI-1
if oL!=0{oI=oL
jk=jk+oK
jl=jl+oK
goto fj
}
goto ac
ea:bR=ok
goto eb
ec:om=bR&3
on= *_i32(a,uint32(e))
bS=on
oo=ak
op=ak
oq=bR&2147483644
fm:or= *_i32(a,uint32(bS+12))
os= *_i32(a,uint32(bS+8))
ot=4
ou= *_i32(a,uint32(bS+ot))
ov= *_i32(a,uint32(bS))
jh=or+(os+(ou+(ov+op)))
fe=0
ji=oo+base.B2i32(ov!=fe)+base.B2i32(ou!=fe)+base.B2i32(os!=fe)+base.B2i32(or!=fe)
ow=bS+16
ox=oq-ot
if ox!=0{bS=ow
oo=ji
op=jh
oq=ox
goto fm
}
if om!=0{goto fn
}
oF=ji
ff=jh
fo:if 1<uint32(oF){goto fg
}
goto ed
fn:jj=ow
oy=ji
oz=jh
oA=om
fp:oB= *_i32(a,uint32(jj))
oC=oB+oz
oD=oy+base.B2i32(oB!=0)
oE=oA-1
if oE!=0{jj=jj+4
oy=oD
oz=oC
oA=oE
goto fp
}
oF=oD
ff=oC
goto fo
fh:uq= *_i32(a,uint32(ff<<2)+uint32(_consts[62]))
oH=uq
goto fi
fk:uu= *_i32(a,uint32(jm<<2)+uint32(_consts[62]))
oJ=uu
goto fl
ef:base.MemoryFill(m,fj,int32(0),int32(1024))
goto el
eg:uy= *_i32(a,uint32(fh<<2)+uint32(_consts[62]))
oV=uy
goto eh
ej:uC= *_i32(a,uint32(jp<<2)+uint32(_consts[62]))
oW=uC
goto ek
en:base.MemoryFill(m,fo,int32(0),int32(1024))
goto et
eo:uG= *_i32(a,uint32(fm<<2)+uint32(_consts[62]))
o6=uG
goto ep
er:uK= *_i32(a,uint32(js<<2)+uint32(_consts[62]))
o7=uK
goto es
ev:base.MemoryFill(m,o,int32(0),int32(1024))
goto eB
ew:uO= *_i32(a,uint32(fr<<2)+uint32(_consts[62]))
ph=uO
goto ex
ez:uS= *_i32(a,uint32(jv<<2)+uint32(_consts[62]))
pi=uS
goto eA
eD:base.MemoryFill(m,jy,int32(0),int32(160))
goto eJ
eE:uW= *_i32(a,uint32(fv<<2)+uint32(_consts[62]))
ps=uW
goto eF
eH:u0= *_i32(a,uint32(jz<<2)+uint32(_consts[62]))
pt=u0
goto eI
eK:fy=px
goto eL
eM: *_i32(a,uint32(b)+12)=1
jJ=dO
b9=1
goto ae
eO:u5=int32(*_i8(a,uint32(fA+1)))
u6=int32(*_i8(a,uint32(fA)))
pC=u5
pD=u6
goto eP
eQ:jJ=0
b9=1
goto ae
eR:jH=jC
pK=1
goto eX
eT:pH=jE+1
*_i32(a,uint32(b)+12)=pH
jG=pH
goto eU
eV:pI=jG+1
*_i32(a,uint32(b)+12)=pI
fB=pI
goto eW
eY:w0=base.I64_div_u_s(int64(2147418112),b9)
rF=base.I64_extend_i32_u(pN)
if 4294967295<uint64(b9*rF){aD=pO
goto af
}
if uint64(w0)<uint64(rF){aD=pO
goto af
}
goto eZ
e0:pP=1
pQ=fy-pP
dQ=aD
fC=b+32
dR=0
rG=kN
fq:kO= *_i64(a,uint32(fC-8))
if rG!=kO{goto fr
}
bT=dQ
fs:fD=dR+2
*_i32(a,uint32(bT)+12)=fD
gb= *_i64(a,uint32(fC))
if kO!=gb{goto ft
}
fE=bT
fu: *_i32(a,uint32(fE)+12)=dR+3
if fD!=pQ&-2{dQ=fE
fC=fC+16
dR=fD
rG=gb
goto fq
}
if pQ&pP==0{goto ag
}
dS=fE
fF=dR+3
rH=gb
goto e1
fr: *_i64(a,uint32(dQ)+16)=kO
*_i32(a,uint32(dQ)+24)=dR+1
bT=dQ+16
goto fs
ft: *_i64(a,uint32(bT)+16)=gb
*_i32(a,uint32(bT)+24)=fD
fE=bT+16
goto fu
e2: *_i64(a,uint32(dS)+16)=rI
*_i32(a,uint32(dS)+24)=fF
pR=dS+16
goto e3
e4:w1=base.I64_div_u_s(int64(2147418112),aM)
rJ=base.I64_extend_i32_u(pS)
if 4294967295<uint64(aM*rJ){aE=pT
goto ah
}
if uint64(w1)<uint64(rJ){aE=pT
goto ah
}
goto e5
e6:U=aE
pW=pV
fv:aN=9223372036854775807
*_i64(a,uint32(U))=aN
*_i64(a,uint32(U+56))=aN
*_i64(a,uint32(U+48))=aN
*_i64(a,uint32(U+40))=aN
*_i64(a,uint32(U+32))=aN
*_i64(a,uint32(U+24))=aN
*_i64(a,uint32(U+16))=aN
pX=8
*_i64(a,uint32(U+pX))=aN
jK=pW+pX
if r&2147483640!=jK{U=U- -64
pW=jK
goto fv
}
if pU==0{goto ai
}
pY=jK
goto e7
e9:u9= *_i32(a,uint32(l)+36)
va= *_i32(a,uint32(l)+40)
jM=int32(uint32(a7*506832829)>>(uint(va)%32))
p2=u9+jM<<2
if jM<0{goto fw
}
vb= *_i32(a,uint32(p2))
if vb==a7{vc= *_i32(a,uint32(o)+3232)
w2=int64(*_u32(a,uint32(vc+jM<<2+1120)))
rK=w2*68+48
goto fb
}
fw: *_i32(a,uint32(p2))=a7
goto fa
fc:ve=1
*_u16(a,uint32(T))=uint16(ve)
*_i64(a,uint32(aE))=rL
goto fd
fe:jO= -1
s=1
p3=jO
jP=jO
fG=ak
jQ=4
jR=ak
jS=jO
em= -1
fx:p4= *_i32(a,uint32(jd))
p5=s<<2
p6= *_i32(a,uint32(p4+p5))
a8= *_i32(a,uint32(x+p5))
dT= *_i32(a,uint32(b)+uint32(_consts[48]))
p7=s-1
rM= *_i64(a,uint32(dT+p7<<3))
if 0<k{goto fy
}
fz:w9=int64(*_u32(a,uint32(fo+a8&255<<2)))
vj= *_i32(a,uint32(o)+3232)
jT=1020
xa=int64(*_u32(a,uint32(vj+int32(uint32(a8)>>6)&jT)))
xb=int64(*_u32(a,uint32(fj+int32(uint32(a8)>>14)&jT)))
xc=int64(*_u32(a,uint32(o+int32(uint32(a8)>>22)&jT)))
rN=(w9+(xa+(xb+xc)))*82+50
fA:fH=p6&4095
xd=base.I64_div_u_s(rN,int64(100))
rO=xd+rM
qb=s<<3
qc=dT+qb
xe= *_i64(a,uint32(qc))
if rO<xe{goto fB
}
fC:dU=int32(uint32(p6)>>12)
if uint32(fH)<2{fK=fG
fL=jS
gc=em
goto u
}
if jP!=dU{goto fD
}
if jS!=0{goto fE
}
bU=fG
fF:if p7+fH<=bU{fK=bU
fL=0
gc=em
goto u
}
if bU<s{J=s
fJ=0
goto aj
}
jV=jQ+p4
jW=0
fG:qk=jV+4
ql= *_i32(a,uint32(qk))
if jP==int32(uint32(ql)>>12){goto fH
}
vo= *_i32(a,uint32(jV))
J=s-jW
fJ=vo&4095
aj:dX=J-1
jX= *_i32(a,uint32(b))
if jX==0{goto ak
}
qn=dT+dX<<3
bV=jX
fI:vp= *_i32(a,uint32(bV)+8)
if vp<J{goto fJ
}
fK:qq=dT+J<<3
bW=jX
fL:vu= *_i32(a,uint32(bW)+8)
if J<vu{goto ak
}
qr= *_i32(a,uint32(bW)+24)
vv= *_i32(a,uint32(bW)+12)
if vv<=J{goto al
}
rR= *_i64(a,uint32(bW))
xh= *_i64(a,uint32(qq))
if xh<=rR{goto al
}
*_i64(a,uint32(qq))=rR
vw= *_i32(a,uint32(b)+uint32(_consts[61]))
qs=1
vx= *_i32(a,uint32(bW)+16)
vy=J-vx+qs
*_u16(a,uint32(vw+J<<(uint(qs)%32)))=uint16(vy)
al:if qr!=0{bW=qr
goto fL
}
ak:xi= *_i64(a,uint32(dT+dX<<3))
Fn30097(m,b,xi+em,J,fJ)
a=m.M
fK=dX+fJ
fL=0
gc=em
u:qt= *_i32(a,uint32(b))
if qt==0{goto am
}
B=qt
fM:vz= *_i32(a,uint32(B)+8)
if s<vz{goto am
}
bX= *_i32(a,uint32(B)+24)
vA= *_i32(a,uint32(B)+12)
if vA<=s{goto fN
}
rS= *_i64(a,uint32(B))
vE= *_i32(a,uint32(b)+uint32(_consts[48]))
qv=vE+qb
xj= *_i64(a,uint32(qv))
if xj<=rS{goto an
}
*_i64(a,uint32(qv))=rS
vF= *_i32(a,uint32(b)+uint32(_consts[61]))
qw=1
vG= *_i32(a,uint32(B)+16)
vH=s-vG+qw
*_u16(a,uint32(vF+s<<(uint(qw)%32)))=uint16(vH)
an:if bX!=0{B=bX
goto fM
}
am:qx=1
qy=s+qx
if qy!=r{s=qy
p3=fH
jP=dU
fG=fK
jQ=jQ+4
jR=jR+qx
jS=fL
em=gc
goto fx
}
goto ff
fy:vf= *_i32(a,uint32(l)+40)
p8=int32(uint32(a8*506832829)>>(uint(vf)%32))
p9=p8<<2
vg= *_i32(a,uint32(l)+36)
qa=p9+vg
if p8<0{goto fO
}
vh= *_i32(a,uint32(qa))
if vh==a8{vi= *_i32(a,uint32(o)+3232)
w8=int64(*_u32(a,uint32(vi+p9+1120)))
rN=w8*68+48
goto fA
}
fO: *_i32(a,uint32(qa))=a8
goto fz
fB: *_i64(a,uint32(qc))=rO
qd=1
*_u16(a,uint32(T+s<<(uint(qd)%32)))=uint16(qd)
goto fC
fD:dV=base.I32_div_s(dU,v)
fI=dU-dV*v
if 7<dV{goto ao
}
if 8<fI{goto ao
}
vk=int32(*_u8(a,uint32(dV<<4|8-fI)+uint32(_consts[43])))
dW=vk+1
ap:if dW<=511{goto fP
}
jU=1
qf=dW-jU
qg=base.I32_clz(qf)
qh=30-qg
qi=qh
qj=int32(uint32(qf)>>(uint(qh)%32))&jU|qg<<(uint(jU)%32)^62
fQ:xf=int64(*_u32(a,uint32(jy+qj<<2)))
rP=xf+base.I64_extend_i32_s(qi)<<23
Fn30097(m,b,rP+rM,s,fH)
a=m.M
fK=fG
fL=1
gc=rP
goto u
ao:if 6<dV{goto fR
}
if!(fI<=v-8){vl=int32(*_u8(a,uint32(v-fI+dV<<4)+uint32(_consts[44])))
dW=vl+1
goto ap
}
fR:dW=dU+120
goto ap
fP:qe=dW<<1
vm=int32(*_i8(a,uint32(qe)+uint32(_consts[63])))
vn=int32(*_i8(a,uint32(qe)+uint32(_consts[46])))
qi=vm
qj=vn
goto fQ
fE:bU=s+p3-2
goto fF
fS:J=bU+1
fJ=ql&4095
goto aj
fH:qm=jW-1
if qm!=jR-bU{jV=qk
jW=qm
goto fG
}
goto fS
fJ:qo= *_i32(a,uint32(bV)+24)
vq= *_i32(a,uint32(bV)+12)
if vq<J{goto aq
}
rQ= *_i64(a,uint32(bV))
xg= *_i64(a,uint32(qn))
if xg<=rQ{goto aq
}
*_i64(a,uint32(qn))=rQ
vr= *_i32(a,uint32(b)+uint32(_consts[61]))
qp=1
vs= *_i32(a,uint32(bV)+16)
vt=dX-vs+qp
*_u16(a,uint32(vr+dX<<(uint(qp)%32)))=uint16(vt)
aq:if qo!=0{bV=qo
goto fI
}
goto fK
fN:jY= *_i32(a,uint32(B)+20)
if jY!=0{goto fT
}
*_i32(a,uint32(b))=bX
fU:if bX!=0{goto fV
}
fW:if uint32(B)<uint32(pw){goto ar
}
if uint32(pv)<uint32(B){goto ar
}
vB= *_i32(a,uint32(b)+uint32(_consts[50]))
*_i32(a,uint32(b)+uint32(_consts[50]))=B
qu=vB
fX: *_i32(a,uint32(B)+24)=qu
vD= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=vD-1
goto an
fT: *_i32(a,uint32(jY)+24)=bX
goto fU
fV: *_i32(a,uint32(bX)+20)=jY
goto fW
ar:vC= *_i32(a,uint32(b)+uint32(_consts[49]))
*_i32(a,uint32(b)+uint32(_consts[49]))=B
qu=vC
goto fX
d4:vJ= *_i32(a,uint32(b)+uint32(_consts[48]))
Fn38023(m,vJ)
a=m.M
vK= *_i32(a,uint32(b)+8)
Fn38023(m,vK)
a=m.M
qz= *_i32(a,uint32(b))
if qz!=0{goto fY
}
fZ: *_i32(a,uint32(b))=0
qB= *_i32(a,uint32(b)+uint32(_consts[49]))
if qB!=0{goto f0
}
f1:base.MemoryFill(m,b,int32(0),int32(33112))
*_i32(a,uint32(b)+uint32(_consts[50]))=b+33072
*_i32(a,uint32(b)+uint32(_consts[51]))=b+33040
*_i32(a,uint32(b)+uint32(_consts[52]))=b+33008
*_i32(a,uint32(b)+uint32(_consts[53]))=b+32976
*_i32(a,uint32(b)+uint32(_consts[54]))=b+32944
*_i32(a,uint32(b)+uint32(_consts[55]))=b+32912
*_i32(a,uint32(b)+uint32(_consts[56]))=b+32880
*_i32(a,uint32(b)+uint32(_consts[57]))=b+32848
*_i32(a,uint32(b)+uint32(_consts[58]))=b+32816
*_i32(a,uint32(b)+uint32(_consts[59]))=b+32784
goto d5
fY:dY=qz
f2:qA= *_i32(a,uint32(dY)+24)
if base.B2i32(uint32(dY)<=uint32(b+33072))&base.B2i32(uint32(b+32784)<=uint32(dY))==0{goto f3
}
f4:if qA!=0{dY=qA
goto f2
}
goto fZ
f3:Fn38023(m,dY)
a=m.M
goto f4
f0:dZ=qB
f5:qC= *_i32(a,uint32(dZ)+24)
if base.B2i32(uint32(dZ)<=uint32(b+33072))&base.B2i32(uint32(b+32784)<=uint32(dZ))==0{goto f6
}
f7:if qC!=0{dZ=qC
goto f5
}
goto f1
f6:Fn38023(m,dZ)
a=m.M
goto f7
ba:vL= *_i32(a,uint32(jZ))
Fn38023(m,vL)
a=m.M
*_i32(a,uint32(jZ))=0
goto bb
bc:vM= *_i32(a,uint32(b)+uint32(_consts[48]))
Fn38023(m,vM)
a=m.M
vN= *_i32(a,uint32(b)+8)
Fn38023(m,vN)
a=m.M
qD= *_i32(a,uint32(b))
if qD!=0{goto f8
}
f9: *_i32(a,uint32(b))=0
qF= *_i32(a,uint32(b)+uint32(_consts[49]))
if qF!=0{goto ga
}
gb:base.MemoryFill(m,b,int32(0),int32(33112))
*_i32(a,uint32(b)+uint32(_consts[50]))=b+33072
*_i32(a,uint32(b)+uint32(_consts[51]))=b+33040
*_i32(a,uint32(b)+uint32(_consts[52]))=b+33008
*_i32(a,uint32(b)+uint32(_consts[53]))=b+32976
*_i32(a,uint32(b)+uint32(_consts[54]))=b+32944
*_i32(a,uint32(b)+uint32(_consts[55]))=b+32912
*_i32(a,uint32(b)+uint32(_consts[56]))=b+32880
*_i32(a,uint32(b)+uint32(_consts[57]))=b+32848
*_i32(a,uint32(b)+uint32(_consts[58]))=b+32816
*_i32(a,uint32(b)+uint32(_consts[59]))=b+32784
goto bd
f8:d1=qD
gc:qE= *_i32(a,uint32(d1)+24)
if base.B2i32(uint32(d1)<=uint32(b+33072))&base.B2i32(uint32(b+32784)<=uint32(d1))==0{goto gd
}
ge:if qE!=0{d1=qE
goto gc
}
goto f9
gd:Fn38023(m,d1)
a=m.M
goto ge
ga:d2=qF
gf:qG= *_i32(a,uint32(d2)+24)
if base.B2i32(uint32(d2)<=uint32(b+33072))&base.B2i32(uint32(b+32784)<=uint32(d2))==0{goto gg
}
gh:if qG!=0{d2=qG
goto gf
}
goto gb
gg:Fn38023(m,d2)
a=m.M
goto gh
be:j0=fN-2
qH=fN
gi:j1=qH-2
qI=int32(*_u16(a,uint32(j0)))
*_u16(a,uint32(j1))=uint16(qI)
qJ=j0-qI<<1
if uint32(T)<=uint32(qJ){j0=qJ
qH=j1
goto gi
}
j2=j1
goto bf
D:qM= *_i32(a,uint32(d)+12)
if qM!=0{goto gj
}
gk:j4=0
*_i32(a,uint32(d)+20)=j4
vP= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+16)=vP
*_i32(a,uint32(d)+12)=d+8
*_i32(a,uint32(d)+8)=j4
qN=(fN-j2)>>1
if j4<qN{goto gl
}
gm:wb= *_i32(a,uint32(d)+4)
q5=0
q6=base.B2i32(wb==q5)
if k<=q5{d4=q6
goto g
}
kk=l+36
if kk!=0{goto gn
}
gp:d4=q6
goto g
bg:qL=0
goto bh
gj:vO= *_i32(a,uint32(d)+16)
*_i32(a,uint32(qM))=vO
goto gk
gl:qO=0
d3=qO
j5=qO
gq:qP=1
bY=int32(*_u16(a,uint32(j2+j5<<(uint(qP)%32))))
if bY!=qP{goto gr
}
if 0<k{goto gs
}
gt:v4= *_i32(a,uint32(x+d3<<2))
q2=v4
rT=65536
gu:rU=rT|base.I64_extend_i32_u(q2)<<32
*_i64(a,uint32(l))=rU
*_i64(a,uint32(l)+16)=rU
kf= *_i32(a,uint32(d)+20)
if kf!=0{goto gv
}
gw:kg= *_i32(a,uint32(d)+16)
if kg==0{goto gx
}
v8= *_i32(a,uint32(kg))
*_i32(a,uint32(d)+16)=v8
ba=kg
gy:v9= *_i32(a,uint32(d)+12)
*_i32(a,uint32(v9))=ba
kh=0
*_i32(a,uint32(ba)+8)=kh
*_i32(a,uint32(d)+12)=ba
*_i32(a,uint32(ba))=kh
*_i32(a,uint32(d)+20)=ba
ki=ba
kj=kh
gz: *_i32(a,uint32(ki)+8)=kj+1
wa= *_i32(a,uint32(ki)+4)
xm= *_i64(a,uint32(l))
*_i64(a,uint32(wa+kj<<3))=xm
e:q4=j5+1
if q4!=qN{d3=bY+d3
j5=q4
goto gq
}
goto gm
gr: *_u16(a,uint32(l)+30)=uint16(bY)
qQ=2
*_u8(a,uint32(l)+28)=uint8(qQ)
qR=d3<<(uint(qQ)%32)
vQ= *_i32(a,uint32(jd))
vR= *_i32(a,uint32(qR+vQ))
*_i32(a,uint32(l)+32)=int32(uint32(vR)>>12)
xk= *_i64(a,uint32(l)+28)
*_i64(a,uint32(l)+8)=xk
j6= *_i32(a,uint32(d)+20)
if j6!=0{goto gA
}
gB:j7= *_i32(a,uint32(d)+16)
if j7==0{goto gC
}
vV= *_i32(a,uint32(j7))
*_i32(a,uint32(d)+16)=vV
a9=j7
gD:vW= *_i32(a,uint32(d)+12)
*_i32(a,uint32(vW))=a9
j8=0
*_i32(a,uint32(a9)+8)=j8
*_i32(a,uint32(d)+12)=a9
*_i32(a,uint32(a9))=j8
*_i32(a,uint32(d)+20)=a9
j9=a9
ka=j8
gE: *_i32(a,uint32(j9)+8)=ka+1
vX= *_i32(a,uint32(j9)+4)
xl= *_i64(a,uint32(l+8))
*_i64(a,uint32(vX+ka<<3))=xl
gF:if k<=0{goto e
}
if bY==0{goto e
}
kb= *_i32(a,uint32(l)+36)
fP=x+qR
qT=bY&65534
gG:qU= *_i32(a,uint32(fP))
qV=506832829
vY= *_i32(a,uint32(l)+40)
kc=2
*_i32(a,uint32(kb+int32(uint32(qU*qV)>>(uint(vY)%32))<<(uint(kc)%32)))=qU
qW= *_i32(a,uint32(fP+4))
vZ= *_i32(a,uint32(l)+40)
*_i32(a,uint32(kb+int32(uint32(qW*qV)>>(uint(vZ)%32))<<(uint(kc)%32)))=qW
qX=fP+8
qY=qT-kc
if qY!=0{fP=qX
qT=qY
goto gG
}
if bY&1==0{goto e
}
qZ= *_i32(a,uint32(qX))
v0= *_i32(a,uint32(l)+40)
*_i32(a,uint32(kb+int32(uint32(qZ*506832829)>>(uint(v0)%32))<<2))=qZ
goto e
gA:qS= *_i32(a,uint32(j6)+8)
vS= *_i32(a,uint32(d))
if qS!=vS{j9=j6
ka=qS
goto gE
}
goto gB
gC:vT= *_i32(a,uint32(d))
fO=Fn30193(m,1,vT<<3+12)
a=m.M
if fO!=0{*_i32(a,uint32(fO)+4)=fO+12
a9=fO
goto gD
}
vU= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=vU|1
goto gF
gs:v1= *_i32(a,uint32(l)+36)
q0=2
kd= *_i32(a,uint32(x+d3<<(uint(q0)%32)))
v2= *_i32(a,uint32(l)+40)
ke=int32(uint32(kd*506832829)>>(uint(v2)%32))
q1=v1+ke<<(uint(q0)%32)
if 0<=ke{goto gH
}
gI: *_i32(a,uint32(q1))=kd
goto gt
gH:v3= *_i32(a,uint32(q1))
if v3==kd{q2=ke
rT=65537
goto gu
}
goto gI
gv:q3= *_i32(a,uint32(kf)+8)
v5= *_i32(a,uint32(d))
if q3!=v5{ki=kf
kj=q3
goto gz
}
goto gw
gx:v6= *_i32(a,uint32(d))
fQ=Fn30193(m,1,v6<<3+12)
a=m.M
if fQ!=0{*_i32(a,uint32(fQ)+4)=fQ+12
ba=fQ
goto gy
}
v7= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=v7|1
goto e
gn:wc= *_i32(a,uint32(kk))
Fn38023(m,wc)
a=m.M
*_i32(a,uint32(kk))=0
goto gp
bj:ko= *_i32(a,uint32(d5)+4)
d6=base.I32_div_s(ko,K)
fS=ko-d6*K
if 7<d6{goto as
}
if 8<fS{goto as
}
wh=int32(*_u8(a,uint32(d6<<4|8-fS)+uint32(_consts[43])))
kp=wh+1
at: *_i32(a,uint32(d5)+4)=kp
goto bk
as:if 6<d6{goto gJ
}
if!(fS<=an){wi=int32(*_u8(a,uint32(K-fS+d6<<4)+uint32(_consts[44])))
kp=wi+1
goto at
}
gJ:kp=ko+120
goto at
bl:fT= *_i32(a,uint32(km))
if fT==0{goto o
}
rc= *_i32(a,uint32(fT)+4)
wj= *_i32(a,uint32(fT)+8)
kq=rc
rd=fT
re=rc+wj<<3
goto bm
bn:wm= *_i32(a,uint32(j)+16)
*_i32(a,uint32(rg))=wm
goto bo
gK:ww= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=ww|1
O=L
D=C
Y=N
goto b
bq:kP=1
wo= *_i32(a,uint32(j))
rh=wo<<3+12
ri=0
xs=base.I64_div_u_s(int64(2147418112),kP)
rY=base.I64_extend_i32_u(rh)
if 4294967295<uint64(kP*rY){bZ=ri
goto au
}
if uint64(xs)<uint64(rY){bZ=ri
goto au
}
wp=Fn38022(m,rh*base.I32_wrap_i64(kP))
a=m.M
bZ=wp
au:if bZ==0{goto gK
}
rj=bZ+12
*_i32(a,uint32(bZ)+4)=rj
bb=bZ
rk=rj
goto br
bs:wu= *_i32(a,uint32(d7)+4)
base.MemoryCopy(m,rk,wu,rm)
goto bt
aH: *_i32(a,uint32(O)+92)=1
goto aI
}
func Fn34873(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var S,Y,lt,lu,lv,Z,lw,cW,fN,lx,n,ly,fO,lz,d,lA int32
var cX,fP,lB,lC,cY,T,fQ,lD,bu,lE,aR,ar,lF,fR,lG,lH int32
var lI,aS,fS,fT,lJ,as,aT,lK,lL,lM,lN,lO,cZ,bv,lP,lQ int32
var lR,lS,aa,fU,aU,E,bw,at,bx,fV,au,c0,c1,c2,fW,fX int32
var fY,fZ,f0,c3,f1,f2,I,J,f3,f4,c4,f5,f6,f7,f8,aV int32
var f9,c5,ga,gb,gc,c6,gd,ge,gf,c7,gg,gh,K,c8,U,c9 int32
var gi,gj,gk,gl,da,db,gm,lT,aW,by,gn,bz,gp,gq,gr,bA int32
var gs,gt,dc,dd,gu,gv,gw,gx,de,gy,gz,lU,aX,df,dg,gA int32
var gB,gC,gD,gE,bB,av,gF,lV,lW,aY,aw,bC,gG,dh,di,gH int32
var lX,gI,gJ,bD,dj,gK,ax,ay,gL,gM,gN,lY,gO,lZ,bE,l5 int32
var l6,gP,gQ,gR,aZ,gS,gT,dk,gU,l7,gV,gW,V,dl,W,dm int32
var az,gX,dn,bF,gY,do,dp,gZ,l8,g0,g1,bG,dq,g2,aA,aB int32
var g3,g4,l9,bH,ma,g5,mb,g6,mc,g7,g8,g9,ha,hb,md,dr int32
var ds,a0,dt,hc,bI,hd,he,aC,hf,bJ,me,mf,mg,mh,mi,mj int32
var a1,bK,hg,du,hh,dv,hi,hj,hk,hl,hm,hn,mk,ho,dw,dx int32
var dy,dz,hp,hq,ml,mm,dA,hr,aD,hs,ht,mn,mo,mp,hu,mq int32
var hv,mr,hw,a2,a3,bL,bM,ms,hx,mt,mu,dB,r,aE,bN,hy int32
var hz,mv,mw,hA,mx,dC,bO,hB,dD,hC,bP,bQ,dE,bR,dF,bS int32
var hD,hE,hF,my,mz,hG,dG,mA,dH,hH,mB,hI,hJ,hK,hL,hM int32
var mC,a4,dI,hN,mD,hO,hP,hQ,hR,dJ,dK,mE,mF,mG,hS,dL int32
var mH,mI,a5,mJ,dM,hT,dN,mK,bT,mL,hU,hV,hW,dO,dP,mM int32
var mN,dQ,mO,hX,mP,mQ,mR,bU,F,aF,a6,mS,dR,hY,dS,ab int32
var hZ,h0,dT,h1,bV,dU,h2,a7,a8,h3,q,a9,h4,mT,h5,mU int32
var mV,h6,mW,mX,mY,bW,mZ,dV,bX,m0,h7,bY,h8,m1,m2,aG int32
var ba,h9,ia,ib,dW,bb,ac,bc,ad,u,f,ae,ic,bd,be,id int32
var g,i,ie,m3,ig,m4,m5,ih,m6,m7,m8,bZ,m9,dX,dY,ii int32
var dZ,af,ij,na,j,L,d0,ik,nb,nc,il,nd,ne,im,nf,ng int32
var bf,bg,d1,in,io,ip,nh,iq,ir,d2,ni,is,it,iu,nj,d3 int32
var iv,d4,iw,nk,ix,d5,d6,nl,nm,d7,nn,iy,d8,b0,d9,ea int32
var no,np,eb,nq,iz,iA,nr,ns,nt,nu,nv,b1,b2,b3,ag,ah int32
var ai,aj,aH,aI,aJ,b4,ak,iB,iC,ec,iD,ed,iE,nw,iF,aK int32
var b5,b6,b7,nx,ny,nz,nA,nB,nC,nD,nE,nF,b8,iG,iH,iI int32
var iJ,iK,aL,nG,b9,ca,nH,nI,nJ,nK,nL,nM,nN,ee,ef,iL int32
var iM,iN,iO,eg,nO,iP,nP,iQ,iR,cb,nQ,N,cc,nR,nS,nT int32
var nU,al,nV,b,nW,eh,nX,nY,cd,ei,ej,nZ,iS,ce,iT,iU int32
var n0,cf,bh,cg,ek,O,iV,bi,n1,iW,n2,iX,iY,el,n3,n4 int32
var em,en,iZ,eo,i0,n5,ep,i1,eq,i2,n6,n7,er,i3,G,ch int32
var i4,es,n8,n9,ci,et,eu,oa,i5,cj,i6,i7,ob,i8,ev,oc int32
var od,ck,ew,ex,oe,i9,cl,ja,jb,of,jc,ey,jd,og,oh,je int32
var jf,jg,oi,jh,ji,bj,jj,oj,cm,jk,jl,ez,jm,eA,cn,aM int32
var ok,ol,om,on,oo,op,jn,oq,eB,jo,H,co,jp,eC,or,os int32
var cp,eD,eE,ot,jq,cq,jr,js,ou,jt,eF,ov,ow,cr,eG,eH int32
var ox,ju,cs,jv,jw,oy,jx,eI,jy,oz,oA,jz,jA,jB,oB,oC int32
var ct,jC,c,e,k,l,P,h,s,o,v,bk,bl,jD,jE,cu int32
var eJ,jF,jG,oD,bm,cv,jH,oE,jI,jJ,oF,jK,jL,jM,jN,jO int32
var cw,oG,jP,jQ,oH,oI,oJ,oK,am,oL,jR,eK,eL,jS,aN,jT int32
var jU,oM,jV,Q,oN,cx,eM,eN,jW,oO,jX,oP,oQ,oR,oS,oT int32
var an,oU,jY,jZ,eO,cy,oV,eP,j0,j1,oW,oX,j2,j3,oY,j4 int32
var oZ,j5,cz,eQ,eR,eS,eT,eU,j6,cA,o0,o1,eV,o2,eW,o3 int32
var o4,eX,cB,eY,eZ,o5,j7,cC,j8,j9,o6,ka,cD,o7,o8,o9 int32
var e0,pa,pb,e1,cE,e2,e3,pc,kb,cF,kc,kd,pd,aO,bn,e4 int32
var pe,ke,kf,kg,pf,pg,ph,pi,ao,pj,kh,e5,ki,pk,kj,pl int32
var pm,pn,kk,kl,w,x,y,p,z,A,B,C,km,po,pp,ap int32
var pq,kn,ko,e6,kp,t,pr,kq,kr,ks,ps,pt,pu,pv,kt,pw int32
var px,py,e7,pz,pA,ku,kv,pB,pC,pD,kw,kx,ky,pE,pF,pG int32
var e8,e9,pH,cG,pI,fa,pJ,pK,cH,fb,fc,pL,kz,cI,kA,kB int32
var pM,kC,kD,fd,kE,kF,D,bo,fe,pN,pO,ff,pP,pQ,fg,cJ int32
var fh,fi,pR,kG,cK,kH,kI,pS,kJ,fj,fk,aP,kK,pT,kL,fl int32
var fm,pU,fn,pV,pW,cL,cM,fo,fp,pX,kM,cN,kN,kO,pY,kP int32
var cO,bp,cP,fq,kQ,kR,kS,fr,kT,kU,fs,kV,kW,pZ,p0,kX int32
var kY,kZ,ft,k0,aq,p1,cQ,p2,k1,p3,p4,k2,p5,p6,k3,p7 int32
var p8,k4,k5,p9,k6,qa,k7,fu,k8,k9,X,la,fv,qb,lb,qc int32
var fw,qd,qe,fx,cR,fy,fz,qf,lc,cS,ld,le,qg,fA,R,qh int32
var fB,lf,qi,qj,lg,fC,qk,ql,fD,cT,fE,fF,qm,lh,cU,li int32
var lj,qn,fG,lk,fH,bq,qo,qp,ll,cV,br,qq,fI,qr,fJ,qs int32
var fK,fL,bs,lm,fM,ln,qt,lo,qu,qv,aQ,lp,qw,bt,qx,qy int32
var qz,qA,lq,lr int32
var qB,qC,qD,ls int64
_=mx
S=l3
Y=0
lt=m.G0
lu=m.G4
if lt-lu<65536{goto au
}
lv=m.G0
Z=lv-1024
m.G0=Z
if l4==0{goto e
}
lw= *_i32(a,uint32(l4))
if 0<lw{goto e
}
if l0==0{goto t
}
if l1==0{goto t
}
if l2< -1{goto t
}
if base.I32_extend8_s(S-126)<0{goto av
}
t: *_i32(a,uint32(l4))=1
e:m.G0=Z+1024
return
au:base.Wasm_trap_unreachable()
for{}
av:if l2== -1{goto aw
}
n=l2
ax:ly= *_i32(a,uint32(l0)+84)
if ly==3{goto ay
}
*_i32(a,uint32(l0)+16)=n
*_i32(a,uint32(l0)+4)=l1
dM=0
*_i32(a,uint32(l0))=dM
hT=1
*_i32(a,uint32(l0)+132)=hT
*_u8(a,uint32(l0)+93)=uint8(S)
*_i32(a,uint32(l0)+12)=n
*_i32(a,uint32(l0)+8)=n
ls=0
*_i64(a,uint32(l0)+332)=ls
*_i32(a,uint32(l0)+224)=dM
*_i64(a,uint32(l0)+72)=ls
dN=S&hT
*_i32(a,uint32(l0)+116)=dN
*_u8(a,uint32(l0)+94)=uint8(base.B2i32(253<uint32(S)))
if n==dM{goto az
}
*_i32(a,uint32(l0)+220)= -1
hU= *_i32(a,uint32(l0)+56)
if hU!=0{goto aA
}
hV=l0+140
aB: *_i32(a,uint32(l0)+136)=hV
hW=int32(*_u8(a,uint32(l0)+68))
dO= *_i32(a,uint32(l0)+44)
if dO==0{goto aC
}
mN= *_i32(a,uint32(l0)+20)
if n<=mN{bU=l1
F=n
aF=S
a6=dO
goto aD
}
if hW&255==0{goto l
}
dQ=Fn34279(m,dO,n)
a=m.M
mO=m.ExcPending
if mO!=0{goto a
}
if dQ==0{goto l
}
*_i32(a,uint32(l0)+44)=dQ
hX=dQ
aE: *_i32(a,uint32(l0)+20)=n
mP=int32(*_u8(a,uint32(l0)+93))
mQ= *_i32(a,uint32(l0)+8)
mR= *_i32(a,uint32(l0)+4)
bU=mR
F=mQ
aF=mP
a6=hX
aD: *_i32(a,uint32(l0)+72)=a6
if 254<=uint32(aF&255){goto aF
}
dR=Y
aG:hY= *_i32(a,uint32(l0)+88)
if hY&4!=0{goto aH
}
aI:dS=1
ab=aF&dS
hZ= *_i32(a,uint32(l0)+136)
h0=aF&255
if 254<=uint32(h0){goto aJ
}
*_i32(a,uint32(hZ)+4)=h0
aG=10
ba=0
m:if F<=0{goto aK
}
ia=l0+140
ib= -1
dW=0
bb=dW
ac=dW
bc=ib
ad=aG
u=ba
f=ib
ae=dW
n:ic=1
bd=ac+ic
be=int32(*_u16(a,uint32(bU+ac<<(uint(ic)%32))))
if be&64512!=55296{g=be
i=bd
goto u
}
if F==bd{g=be
i=bd
goto u
}
id=int32(*_u16(a,uint32(bU+bd<<1)))
if id&64512!=56320{g=be
i=bd
goto u
}
g=be<<10+id-56613888
i=ac+2
u:ie= *_i32(a,uint32(l0)+352)
if ie!=0{goto aL
}
aM:if uint32(g)<=55295{goto aN
}
if uint32(g)<=65535{goto aO
}
if 1114111<uint32(g){bZ=3796
goto v
}
m7=int32(*_u16(a,uint32(int32(uint32(g)>>10)&4194302)+uint32(_consts[64])))
m8=int32(*_u16(a,uint32(int32(uint32(g)>>4)&126+m7<<1)+uint32(_consts[65])))
bZ=g&31+m8<<2
v:m9=int32(*_u16(a,uint32(bZ<<1)+uint32(_consts[65])))
dX=m9&31
aP:dY=i-1
ii=a6+dY
if 22<dX{goto aQ
}
dZ=dX
aR: *_u8(a,uint32(ii))=uint8(dZ)
af=dZ&255
ij=int32(int64(int32(1)<<(uint(af)%32))|int64(bb))
if 65536<=uint32(g){goto aS
}
j=ij
aT:if hY&2==0{L=ae
goto J
}
if g&-4==8204{goto K
}
switch g-8234{case 0,1,2,3,4,60,61,62,63:goto K
default:L=ae
}
J:if af==0{goto aU
}
switch af-1{case 0,12:goto aV
default:}
if uint32(af-19)<=2{goto aW
}
switch af-7{case 0:goto aX
default:case 15:goto aY
}
aZ:if i<F{bb=j
ac=i
ae=L
goto n
}
aH=j
aI=bc
aJ=ad
b4=u
ak=f
w:if ak<0{aK=aH
b5=aI
b6=aJ
b7=L
goto x
}
if 125<uint32(ak){goto a0
}
iB=b4
a1:iC=125
if uint32(iC)<=uint32(ak){goto a2
}
ec=ak
a3:iD=iB
ed=Z+ec<<2
iE=ec+1
a4:if iD==2{goto a5
}
nw= *_i32(a,uint32(ed))
iF=iE-1
if 0<iF{iD=nw
ed=ed-4
iE=iF
goto a4
}
aK=aH
b5=aI
b6=aJ
b7=L
x:nx=int32(*_u8(a,uint32(l0)+88))
if nx&4!=0{goto a6
}
*_i32(a,uint32(l0)+348)=b7
nA= *_i32(a,uint32(l0)+136)
nB= *_i32(a,uint32(l0)+132)
*_i32(a,uint32(nA+nB<<3-8))=F
L:if base.B2i32(b6&255==1)&dR!=0{goto a7
}
a8:if 254<=uint32(aF&255){goto a9
}
ba:b8= *_i32(a,uint32(l0)+132)
if b8<=0{cb=aK
goto M
}
iG=b8&3
iH= *_i32(a,uint32(l0)+136)
iI=0
if 4<=uint32(b8){goto bb
}
iL=iI
iM=aK
bc:iN=iG
iO=iM
eg=iL<<3+iH+4
bd:nO= *_i32(a,uint32(eg))
iP=1
nP= *_i32(a,uint32(nO&iP<<2)+uint32(_consts[66]))
iQ=nP|iO
iR=iN-iP
if iR!=0{iN=iR
iO=iQ
eg=eg+8
goto bd
}
cb=iQ
M: *_i32(a,uint32(l0)+124)=b5
nQ=int32(*_u8(a,uint32(l0)+92))
*_i32(a,uint32(l0)+120)=cb|int32(uint32(cb&128)>>7)&base.B2i32(nQ!=0)
N= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+128)=N
cc= *_i32(a,uint32(l0)+72)
nR=int32(*_i8(a,uint32(l0)+68))
nS=Fn34872(m,l0+48,l0+24,nR,N)
a=m.M
nT=m.ExcPending
if nT!=0{goto a
}
if nS!=0{goto be
}
*_i32(a,uint32(l4))=7
goto e
aw:cW=0
bf:fN=cW+2
lx=int32(*_u16(a,uint32(l1+cW)))
if lx!=0{cW=fN
goto bf
}
n=(fN-2)>>1
goto ax
ay:fO=0
*_i32(a,uint32(l0)+84)=fO
if n==fO{goto bg
}
d=Fn34278(m,n*7)
a=m.M
lA=m.ExcPending
if lA!=0{goto a
}
if d==0{goto bh
}
cX= *_i32(a,uint32(l0)+88)
if cX&1!=0{goto bi
}
bj:fP=S&1
Fn34873(m,l0,l1,n,fP,l4)
a=m.M
lB=m.ExcPending
if lB!=0{goto a
}
lC= *_i32(a,uint32(l4))
if 0<lC{a5=d
goto o
}
cY=d+n<<2
T=cY+n<<1
if l4!=0{goto bk
}
bl:as=0
h:aT= *_i32(a,uint32(l0)+12)
if aT!=0{goto bm
}
bn:lK= *_i32(a,uint32(l0)+116)
lL= *_i32(a,uint32(l0)+128)
lM=Fn34891(m,l0,cY,n,2,l4)
a=m.M
lN=m.ExcPending
if lN!=0{goto a
}
if l4==0{goto d
}
lO= *_i32(a,uint32(l4))
if 0<lO{goto d
}
if d==0{goto bo
}
cZ=27
if l0==0{bJ=cZ
goto p
}
bv= *_i32(a,uint32(l0))
if l0!=bv{goto bp
}
bq:Fn34888(m,l0)
a=m.M
lQ=m.ExcPending
if lQ!=0{goto a
}
lR= *_i32(a,uint32(l4))
if 0<lR{goto d
}
lS= *_i32(a,uint32(l0)+16)
if lS<=0{goto d
}
aa= *_i32(a,uint32(l0)+224)
fU= *_i32(a,uint32(l0)+220)
if 0<fU{goto br
}
bs:lT= *_i32(a,uint32(l0)+332)
if 0<lT{goto bt
}
l7= *_i32(a,uint32(l0)+348)
if l7<=0{goto d
}
gV= *_i32(a,uint32(l0)+220)
if gV<=0{goto d
}
gW=0
V=gW
dl=Y
W=gW
bu:dm=aa+dl*12
az= *_i32(a,uint32(dm)+4)
gX= *_i32(a,uint32(dm)+8)
if gX==0{goto bv
}
bw:dn=az-W
if gX==0{goto bx
}
if dn<=0{goto by
}
ha= *_i32(a,uint32(dm))
hb=ha&2147483647
md= *_i32(a,uint32(l0)+4)
dr=dn
ds=hb
a0=V
bz:if ha<0{goto bA
}
dt=ds
bB:hc=int32(*_u16(a,uint32(md+dt<<1)))
if hc&65532==8204{bI=a0
goto N
}
switch hc&65535-8234{case 0,1,2,3,4,60,61,62,63:bI=a0
goto N
default:}
*_i32(a,uint32(d+a0<<2))=dt
bI=a0+1
N:hd=1
he=dr-hd
if he!=0{dr=he
ds=ds+hd
a0=bI
goto bz
}
aC=bI
i:hf=dl+1
if hf!=gV{V=aC
dl=hf
W=az
goto bu
}
d:me= *_i32(a,uint32(l4))
if me<=0{goto bC
}
bD: *_i32(a,uint32(l0)+12)=aT
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0)+116)=lK
*_i32(a,uint32(l0)+8)=n
hS= *_i32(a,uint32(l0)+24)
if aT<hS{goto bE
}
dL=hS
bF:if dL!=0{goto bG
}
bH: *_i32(a,uint32(l0)+128)=lL
mI= *_i32(a,uint32(l0)+220)
if mI<2{a5=d
goto o
}
*_i32(a,uint32(l0)+116)=2
a5=d
o:Fn34280(m,a5)
a=m.M
mJ=m.ExcPending
if mJ!=0{goto a
}
*_i32(a,uint32(l0)+84)=3
goto e
bg:Fn34873(m,l0,l1,0,S,l4)
a=m.M
lz=m.ExcPending
if lz==0{a5=Y
goto o
}
a:return
bh: *_i32(a,uint32(l4))=7
a5=0
goto o
bi: *_i32(a,uint32(l0)+88)=cX&-4|2
goto bj
bk:fQ=0
lD= *_i32(a,uint32(l4))
if fQ<lD{as=fQ
goto h
}
if l0==0{goto O
}
bu= *_i32(a,uint32(l0))
if bu==l0{goto P
}
if bu==0{goto O
}
lE= *_i32(a,uint32(bu))
if lE==bu{goto P
}
O: *_i32(a,uint32(l4))=27
as=0
goto h
P:aR= *_i32(a,uint32(l0)+12)
if aR<=0{goto bI
}
ar= *_i32(a,uint32(l0)+128)
if ar==aR{goto bJ
}
fR=l0+48
lG=int32(*_i8(a,uint32(l0)+68))
lH=Fn34872(m,fR,l0+24,lG,aR)
a=m.M
lI=m.ExcPending
if lI!=0{goto a
}
if lH!=0{goto bK
}
*_i32(a,uint32(l4))=7
goto bl
bI: *_i32(a,uint32(l4))=1
as=0
goto h
bJ:lF= *_i32(a,uint32(l0)+76)
as=lF
goto h
bK:aS= *_i32(a,uint32(fR))
if ar<=0{goto y
}
fS= *_i32(a,uint32(l0)+76)
if aS==fS{goto y
}
if ar==0{goto y
}
base.MemoryCopy(m,aS,fS,ar)
y:fT=aR-ar
if fT!=0{goto bL
}
bM: *_i32(a,uint32(l0)+76)=aS
*_i32(a,uint32(l0)+128)=aR
as=aS
goto h
bL:lJ=int32(*_u8(a,uint32(l0)+93))
base.MemoryFill(m,aS+ar,lJ,fT)
goto bM
bm:base.MemoryCopy(m,T,as,aT)
goto bn
p: *_i32(a,uint32(l4))=bJ
goto d
bo:bJ=1
goto p
bp:if bv==0{bJ=cZ
goto p
}
lP= *_i32(a,uint32(bv))
if lP!=bv{bJ=cZ
goto p
}
goto bq
br:aU=d
E=Y
bw=aa
bN:at= *_i32(a,uint32(bw)+4)
bx= *_i32(a,uint32(bw))
if 0<=bx{goto bO
}
f7=bx&2147483647
f8=E+1
if f8<at{goto bP
}
aV=f8
bQ:f9=(aV-E)&7
if f9==0{goto bR
}
c5=aU
ga=0-E
gb=f9
bS:gc=1
c6=ga-gc
gd=c6+(f7+at)
*_i32(a,uint32(c5))=gd
ge=c5+4
gf=gb-gc
if gf!=0{c5=ge
ga=c6
gb=gf
goto bS
}
c7=ge
gg=gd
gh=0-c6
bT:if uint32(E-aV)<=4294967288{goto bU
}
gl=c7
bV:da=gl
db=aV
Q:gm=bw+12
if uint32(gm)<uint32(aa+fU*12){aU=da
E=db
bw=gm
goto bN
}
goto bs
bO:fV=E+1
if fV<at{goto bW
}
au=fV
bX:c0=(au-E)&7
if c0==0{goto bY
}
c1=aU
c2=bx
fW=c0
bZ: *_i32(a,uint32(c1))=c2
fX=c1+4
fY=1
fZ=c2+fY
f0=fW-fY
if f0!=0{c1=fX
c2=fZ
fW=f0
goto bZ
}
c3=fX
f1=fZ
f2=E+c0
b0:if 4294967288<uint32(E-au){da=c3
db=au
goto Q
}
I=c3
J=f1
f3=au-f2
b1: *_i32(a,uint32(I))=J
*_i32(a,uint32(I+28))=J+7
*_i32(a,uint32(I+24))=J+6
*_i32(a,uint32(I+20))=J+5
f4=4
*_i32(a,uint32(I+16))=J+f4
*_i32(a,uint32(I+12))=J+3
c4=8
*_i32(a,uint32(I+c4))=J+2
*_i32(a,uint32(I+f4))=J+1
f5=I+32
f6=f3-c4
if f6!=0{I=f5
J=J+c4
f3=f6
goto b1
}
da=f5
db=au
goto Q
bW:au=at
goto bX
bY:c3=aU
f1=bx
f2=E
goto b0
bP:aV=at
goto bQ
bR:c7=aU
gg=at-E+f7
gh=E
goto bT
bU:K=c7
c8=0
b2:U=gg+c8
c9=8
*_i32(a,uint32(K+28))=U-c9
*_i32(a,uint32(K+24))=U-7
*_i32(a,uint32(K+20))=U-6
*_i32(a,uint32(K+16))=U-5
gi=4
*_i32(a,uint32(K+12))=U-gi
*_i32(a,uint32(K+c9))=U-3
*_i32(a,uint32(K+gi))=U-2
*_i32(a,uint32(K))=U-1
gj=K+32
gk=c8-c9
if gh-aV!=gk{K=gj
c8=gk
goto b2
}
gl=gj
goto bV
bt:aW= *_i32(a,uint32(l0)+220)
if aW<=0{goto d
}
by=0
if aW!=1{goto b3
}
gu=by
gv=by
b4:gw= *_i32(a,uint32(aa+gv*12)+8)
gx=0
de=gu+base.B2i32(gw&5!=gx)+base.B2i32(gw&10!=gx)
b5:if de<=0{goto d
}
gy=d-16
gz=d-4
lU= *_i32(a,uint32(l0)+16)
aX=aW
df=de
dg=lU
b6:gA=aX-1
gB=aa+gA*12
gC= *_i32(a,uint32(gB)+8)
if gC&10!=0{goto b7
}
bB=df
av=dg
b8:gF=0
lV=base.B2i32(uint32(aX)<2)
if lV==gF{goto b9
}
aY=gF
ca:aw= *_i32(a,uint32(gB)+4)
if aw<=aY{aZ=av
goto z
}
if bB==0{aZ=av
goto z
}
bC=(aw-aY)&3
if bC==0{goto cb
}
gG=2
dh=gz+aw<<(uint(gG)%32)
di=gz+av<<(uint(gG)%32)
gH=bC
cc:lX= *_i32(a,uint32(dh))
*_i32(a,uint32(di))=lX
gI=4
gJ=gH-1
if gJ!=0{dh=dh-gI
di=di-gI
gH=gJ
goto cc
}
bD=av-bC
dj=aw-bC
cd:if 4294967292<uint32(aY-aw){aZ=bD
goto z
}
gK=2
ax=gy+bD<<(uint(gK)%32)
ay=gy+dj<<(uint(gK)%32)
gL=bD
gM=dj
ce:gN=12
lY= *_i32(a,uint32(ay+gN))
*_i32(a,uint32(ax+gN))=lY
gO=8
lZ= *_i32(a,uint32(ay+gO))
*_i32(a,uint32(ax+gO))=lZ
bE=4
l5= *_i32(a,uint32(ay+bE))
*_i32(a,uint32(ax+bE))=l5
l6= *_i32(a,uint32(ay))
*_i32(a,uint32(ax))=l6
gP=16
gQ=gL-bE
gR=gM-bE
if aY<gR{ax=ax-gP
ay=ay-gP
gL=gQ
gM=gR
goto ce
}
aZ=gQ
z:if gC&5!=0{goto cf
}
dk=bB
gU=aZ
cg:if uint32(aX)<2{goto d
}
if 0<dk{aX=gA
df=dk
dg=gU
goto b6
}
goto d
b3:gn=by
bz=aa+20
gp=by
ch:gq= *_i32(a,uint32(bz-12))
gr=5
bA=0
gs=10
gt= *_i32(a,uint32(bz))
dc=gn+base.B2i32(gq&gr!=bA)+base.B2i32(gq&gs!=bA)+base.B2i32(gt&gr!=bA)+base.B2i32(gt&gs!=bA)
dd=gp+2
if aW&2147483646!=dd{gn=dc
bz=bz+24
gp=dd
goto ch
}
if aW&1==0{de=dc
goto b5
}
gu=dc
gv=dd
goto b4
b7:gD=1
gE=dg-gD
*_i32(a,uint32(d+gE<<2))= -1
bB=df-gD
av=gE
goto b8
b9:lW= *_i32(a,uint32(aa+aX*12-20))
aY=lW
goto ca
cb:bD=av
dj=aw
goto cd
cf:gS=1
gT=aZ-gS
*_i32(a,uint32(d+gT<<2))= -1
dk=bB-gS
gU=gT
goto cg
bv:if V==W{aC=az
goto i
}
goto bw
bx:if az<=W{goto ci
}
bF=dn&3
if bF==0{goto cj
}
gY=2
do=d+W<<(uint(gY)%32)
dp=d+V<<(uint(gY)%32)
gZ=bF
ck:l8= *_i32(a,uint32(do))
*_i32(a,uint32(dp))=l8
g0=4
g1=gZ-1
if g1!=0{do=do+g0
dp=dp+g0
gZ=g1
goto ck
}
bG=V+bF
dq=W+bF
cl:if 4294967292<uint32(W-az){aC=bG
goto i
}
g2=2
aA=d+bG<<(uint(g2)%32)
aB=d+dq<<(uint(g2)%32)
g3=az-dq
g4=bG
cm:l9= *_i32(a,uint32(aB))
*_i32(a,uint32(aA))=l9
bH=4
ma= *_i32(a,uint32(aB+bH))
*_i32(a,uint32(aA+bH))=ma
g5=8
mb= *_i32(a,uint32(aB+g5))
*_i32(a,uint32(aA+g5))=mb
g6=12
mc= *_i32(a,uint32(aB+g6))
*_i32(a,uint32(aA+g6))=mc
g7=16
g8=g4+bH
g9=g3-bH
if g9!=0{aA=aA+g7
aB=aB+g7
g3=g9
g4=g8
goto cm
}
aC=g8
goto i
ci:aC=V
goto i
cj:bG=V
dq=W
goto cl
by:aC=V
goto i
bA:dt=dr+(hb-1)
goto bB
bC: *_i32(a,uint32(l0)+84)=5
*_i32(a,uint32(l0)+88)=cX
mf=int32(*_u8(a,uint32(l0)+68))
mg=0
*_u8(a,uint32(l0)+68)=uint8(mg)
Fn34873(m,l0,cY,lM,fP^1,l4)
a=m.M
mh=m.ExcPending
if mh!=0{goto a
}
*_u8(a,uint32(l0)+68)=uint8(mf)
Fn34888(m,l0)
a=m.M
mi=m.ExcPending
if mi!=0{goto a
}
mj= *_i32(a,uint32(l4))
if 0<mj{goto A
}
a1= *_i32(a,uint32(l0)+220)
if a1<=0{goto A
}
bK= *_i32(a,uint32(l0)+224)
hg=0
du=hg
hh=hg
dv=Y
cn:hi=bK+dv*12
hj= *_i32(a,uint32(hi)+4)
hk=hj-hh
if 2<=hk{goto co
}
aD=du
cp:hs=dv+1
if hs!=a1{du=aD
hh=hj
dv=hs
goto cn
}
if aD==0{goto cq
}
ht=l0+60
mn=int32(*_i8(a,uint32(l0)+69))
mo=Fn34872(m,ht,l0+36,mn,(aD+a1)*12)
a=m.M
mp=m.ExcPending
if mp!=0{goto a
}
if mo==0{goto A
}
if a1==1{goto cr
}
cs:hv= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+224)=hv
mr= *_i32(a,uint32(l0)+220)
*_i32(a,uint32(l0)+220)=mr+aD
hw=aD
a2=hv
ct:a3=hw
bL=a1
cu:bM=bL-1
if bM==0{goto cv
}
hx=12
mt= *_i32(a,uint32(a2+bM*hx)+4)
mu= *_i32(a,uint32(a2+bL*hx-20))
dB=mt-mu
cw:r=a2+bM*12
aE= *_i32(a,uint32(r))
bN=aE&2147483647
hy=int32(uint32(aE)>>31)
if dB<=1{goto cx
}
hA=bN+dB-1
mx=base.B2i32(0<=aE)
if 0<=aE{goto cy
}
dC=hA
cz:if 0<=aE{goto cA
}
bO=bN
cB:hB=bO<<2
if 0<=aE{goto cC
}
dD=1
cD:hC=dD<<2
bP=a3
bQ=d
dE=bO
bR=bO
cE:dF=dE+dD
bS= *_i32(a,uint32(bQ+hB))
hD= *_i32(a,uint32(bQ+(hB+hC)))
hE=bS-hD
hF=hE>>31
if hE^hF-hF==1{goto cF
}
cG:hG= *_i32(a,uint32(d+bR<<2))
if hG<bS{goto cH
}
dG=bS
cI:mA=int32(*_u8(a,uint32(T+dG)))
dH=r+bP*12
hH= *_i32(a,uint32(r)+4)
*_i32(a,uint32(dH)+4)=hH
mB= *_i32(a,uint32(r)+8)
hI=mB&10
*_i32(a,uint32(dH)+8)=hI
hJ=dE-bR
hK=31
hL=hJ>>(uint(hK)%32)
hM= -1
*_i32(a,uint32(r)+4)=hH+(hJ^hL-hL^hM)
*_i32(a,uint32(dH))=(mA^hy)<<(uint(hK)%32)|dG
mC= *_i32(a,uint32(r)+8)
*_i32(a,uint32(r)+8)=mC&(hI^hM)
a4=bP-1
dI=dF
cJ:if dF!=dC{bP=a4
bQ=bQ+hC
dE=dF
bR=dI
goto cE
}
if a4!=0{goto cK
}
cL:hO=2
hP= *_i32(a,uint32(d+dI<<(uint(hO)%32)))
hQ= *_i32(a,uint32(d+dC<<(uint(hO)%32)))
if hP<hQ{goto cM
}
hR=hQ
cN:dJ=a4
dK=hR
cO:mE=int32(*_u8(a,uint32(dK+T)))
*_i32(a,uint32(r+dJ*12))=(hy^mE)<<31|dK
if 1<bL{a3=dJ
bL=bM
goto cu
}
A:mF=int32(*_u8(a,uint32(l0)+93))
mG=mF^1
*_u8(a,uint32(l0)+93)=uint8(mG)
goto bD
co:hl= *_i32(a,uint32(hi))
hm=hl<<2
hn=hl&2147483647
mk= *_i32(a,uint32(hm+d))
ho=hn+1
dw=du
dx=mk
dy=d+4+hm
cP:dz= *_i32(a,uint32(dy))
hp=dz-dx
hq=hp>>31
if hp^hq-hq==1{goto cQ
}
cR:dA=dw+1
cS:hr=ho+1
if hr<hn+hk{ho=hr
dw=dA
dx=dz
dy=dy+4
goto cP
}
aD=dA
goto cp
cQ:ml=int32(*_u8(a,uint32(T+dz)))
mm=int32(*_u8(a,uint32(dx+T)))
if ml==mm{dA=dw
goto cS
}
goto cR
cq:hw=0
a2=bK
goto ct
cr:hu= *_i32(a,uint32(ht))
mq= *_i32(a,uint32(bK)+8)
*_i32(a,uint32(hu)+8)=mq
qB= *_i64(a,uint32(bK))
*_i64(a,uint32(hu))=qB
goto cs
cv:ms= *_i32(a,uint32(a2)+4)
dB=ms
goto cw
cx:if a3!=0{goto cT
}
cU:mw= *_i32(a,uint32(d+bN<<2))
dJ=a3
dK=mw
goto cO
cT:hz=r+a3*12
mv= *_i32(a,uint32(r)+8)
*_i32(a,uint32(hz)+8)=mv
qC= *_i64(a,uint32(r))
*_i64(a,uint32(hz))=qC
goto cU
cy:dC=bN
goto cz
cA:bO=hA
goto cB
cC:dD= -1
goto cD
cF:my=int32(*_u8(a,uint32(bS+T)))
mz=int32(*_u8(a,uint32(hD+T)))
if my==mz{a4=bP
dI=bR
goto cJ
}
goto cG
cH:dG=hG
goto cI
cK:hN=r+a4*12
mD= *_i32(a,uint32(r)+8)
*_i32(a,uint32(hN)+8)=mD
qD= *_i64(a,uint32(r))
*_i64(a,uint32(hN))=qD
goto cL
cM:hR=hP
goto cN
bE:dL=aT
goto bF
bG:mH= *_i32(a,uint32(l0)+76)
base.MemoryCopy(m,mH,T,dL)
goto bH
l: *_i32(a,uint32(l4))=7
goto e
cV: *_i32(a,uint32(l4))=7
goto e
R: *_i32(a,uint32(l0))=l0
goto e
az:if 254<=uint32(S){goto cW
}
cX:bT=0
*_i32(a,uint32(l0)+220)=bT
*_i32(a,uint32(l0)+132)=bT
*_i32(a,uint32(l0)+108)=bT
*_i32(a,uint32(l0)+100)=bT
mL= *_i32(a,uint32(dN<<2)+uint32(_consts[66]))
*_i32(a,uint32(l0)+120)=mL
goto R
cW:mK=0
*_u8(a,uint32(l0)+94)=uint8(mK)
*_u8(a,uint32(l0)+93)=uint8(dN)
goto cX
aA:hV=hU
goto aB
aC:if hW&255==0{goto l
}
dP=Fn34278(m,n)
a=m.M
mM=m.ExcPending
if mM!=0{goto a
}
*_i32(a,uint32(l0)+44)=dP
if dP!=0{hX=dP
goto aE
}
goto l
aF:mS= *_i32(a,uint32(l0)+84)
dR=base.B2i32(uint32(mS-5)<2)
goto aG
aH: *_i32(a,uint32(l0)+12)=0
goto aI
aJ: *_i32(a,uint32(hZ)+4)=ab
dT= *_i32(a,uint32(l0)+100)
if dT<=0{aG=ab
ba=dS
goto m
}
h1= *_i32(a,uint32(l0)+96)
bV=0
dU=10
cY:h2=1
a7=bV+h2
a8=int32(*_u16(a,uint32(h1+bV<<(uint(h2)%32))))
if a8&64512!=55296{q=a8
a9=a7
goto B
}
if a7==dT{q=a8
a9=a7
goto B
}
h3=int32(*_u16(a,uint32(h1+a7<<1)))
if h3&64512!=56320{q=a8
a9=a7
goto B
}
q=a8<<10+h3-56613888
a9=bV+2
B:h4= *_i32(a,uint32(l0)+352)
if h4!=0{goto cZ
}
c0:if uint32(q)<=55295{goto c1
}
if uint32(q)<=65535{goto c2
}
if 1114111<uint32(q){bW=3796
goto C
}
mX=int32(*_u16(a,uint32(int32(uint32(q)>>10)&4194302)+uint32(_consts[64])))
mY=int32(*_u16(a,uint32(int32(uint32(q)>>4)&126+mX<<1)+uint32(_consts[65])))
bW=q&31+mY<<2
C:mZ=int32(*_u16(a,uint32(bW<<1)+uint32(_consts[65])))
dV=mZ&31
c3:if 22<dV{goto c4
}
bX=dV
c5:if dU&255==10{goto c6
}
if bX&255==7{goto c7
}
h7=dU
c8:bY=h7
S:if a9<dT{bV=a9
dU=bY
goto cY
}
switch bY&255{case 0:goto c9
default:case 10:aG=ab
ba=dS
goto m
}
m2= *_i32(a,uint32(l0)+136)
*_i32(a,uint32(m2)+4)=1
aG=ab
ba=0
goto m
cZ:mT= *_i32(a,uint32(l0)+356)
h5=m.T0[h4].(func(*base.Module,int32,int32)int32)(m,mT,q)
a=m.M
mU=m.ExcPending
if mU!=0{goto a
}
if h5!=23{dV=h5
goto c3
}
goto c0
c1:mV=int32(*_u16(a,uint32(int32(uint32(q)>>4)&268435454)+uint32(_consts[65])))
bW=q&31+mV<<2
goto C
c2:if uint32(q)<56320{goto da
}
h6=0
db:mW=int32(*_u16(a,uint32(int32(uint32(q)>>4)&268435454+h6)+uint32(_consts[65])))
bW=q&31+mW<<2
goto C
da:h6=640
goto db
c4:bX=10
goto c5
c6:if 14<=uint32(bX&255){bY=10
goto S
}
m0=int32(*_u8(a,uint32(bX&15)+uint32(_consts[67])))
bY=m0
goto S
c7:h7=10
goto c8
c9:h8=0
m1= *_i32(a,uint32(l0)+136)
*_i32(a,uint32(m1)+4)=h8
aG=ab
ba=h8
goto m
aK:h9=0
aK=h9
b5= -1
b6=aG
b7=h9
goto x
aL:m3= *_i32(a,uint32(l0)+356)
ig=m.T0[ie].(func(*base.Module,int32,int32)int32)(m,m3,g)
a=m.M
m4=m.ExcPending
if m4!=0{goto a
}
if ig!=23{dX=ig
goto aP
}
goto aM
aN:m5=int32(*_u16(a,uint32(int32(uint32(g)>>4)&268435454)+uint32(_consts[65])))
bZ=g&31+m5<<2
goto v
aO:if uint32(g)<56320{goto dc
}
ih=0
dd:m6=int32(*_u16(a,uint32(int32(uint32(g)>>4)&268435454+ih)+uint32(_consts[65])))
bZ=g&31+m6<<2
goto v
dc:ih=640
goto dd
aQ:dZ=10
goto aR
aS:na=18
*_u8(a,uint32(i+a6-2))=uint8(na)
j=ij|262144
goto aT
K:L=ae+1
goto J
g:if i<F{bb=ag
ac=i
ad=ah
u=ai
f=aj
ae=L
goto n
}
aH=ag
aI=bc
aJ=ah
b4=ai
ak=aj
goto w
aU:d0=0
switch u-1{case 0:goto de
case 1:default:ag=j
ah=d0
ai=u
aj=f
goto g
}
if f<126{goto df
}
il=j
dg:ag=il
ah=d0
ai=3
aj=f
goto g
de:ik=0
nb= *_i32(a,uint32(l0)+136)
nc= *_i32(a,uint32(l0)+132)
*_i32(a,uint32(nb+nc<<3-4))=ik
ag=j
ah=d0
ai=ik
aj=f
goto g
df:il=j|1048576
goto dg
aV:switch u-1{case 0:goto dh
case 1:goto di
default:bf=j
bg=u
}
D:if af==13{goto dj
}
d1=bc
dk:in=1
if i<F{bb=bf
ac=i
bc=d1
ad=in
u=bg
ae=L
goto n
}
aH=bf
aI=d1
aJ=in
b4=bg
ak=f
goto w
di:im=3
if 125<f{bf=j
bg=im
goto D
}
nf= *_i32(a,uint32(Z+512+f<<2))
ng=21
*_u8(a,uint32(a6+nf))=uint8(ng)
bf=j|2097152
bg=im
goto D
dh:nd= *_i32(a,uint32(l0)+136)
ne= *_i32(a,uint32(l0)+132)
*_i32(a,uint32(nd+ne<<3-4))=1
bf=j
bg=0
goto D
dj:d1=dY
goto dk
E:if i<F{bb=b1
ac=i
u=b2
f=b3
ae=L
goto n
}
aH=b1
aI=bc
aJ=ad
b4=b2
ak=b3
goto w
aW:io=f+1
if f<=124{goto dl
}
dm:if af==19{goto dn
}
iq=3
do:b1=j
b2=iq
b3=io
goto E
dl:ip=io<<2
*_i32(a,uint32(Z+ip))=u
*_i32(a,uint32(Z+512+ip))=dY
goto dm
dn:nh=20
*_u8(a,uint32(ii))=uint8(nh)
iq=2
goto do
F:iv= *_i32(a,uint32(l0)+136)
d4= *_i32(a,uint32(l0)+132)
iw=iv+d4<<3
*_i32(a,uint32(iw-8))=i
if base.B2i32(ad&255==1)&dR!=0{goto dp
}
dq:nk=int32(*_u8(a,uint32(l0)+88))
if nk&4!=0{goto dr
}
ds:if d3==0{ag=j
ah=ad
ai=u
aj=f
goto g
}
ix=d4+1
*_i32(a,uint32(l0)+132)=ix
if ia==iv{goto dt
}
b0=ix<<4
d9= *_i32(a,uint32(l0)+56)
if d9==0{goto du
}
np= *_i32(a,uint32(l0)+32)
if b0<=np{iA=d9
goto dv
}
eb=Fn34279(m,d9,b0)
a=m.M
nq=m.ExcPending
if nq!=0{goto a
}
if eb==0{goto q
}
*_i32(a,uint32(l0)+56)=eb
iz=eb
dw: *_i32(a,uint32(l0)+32)=b0
iA=iz
dv: *_i32(a,uint32(l0)+136)=iA
T:if 254<=uint32(aF&255){goto dx
}
nt= *_i32(a,uint32(l0)+136)
nu= *_i32(a,uint32(l0)+132)
nv=int32(*_u8(a,uint32(l0)+93))
*_i32(a,uint32(nt+nu<<3-4))=nv
ag=j
ah=ad
ai=0
aj= -1
goto g
aX:it=base.B2i32(i<F)
if g!=13{d3=it
goto F
}
if F<=i{d3=it
goto F
}
iu=1
nj=int32(*_u16(a,uint32(bU+i<<(uint(iu)%32))))
if nj!=10{d3=iu
goto F
}
goto aZ
aY:if f<126{goto dy
}
ir=j
dz:if u==2{goto dA
}
d2=j
dB:if f<0{b1=d2
b2=u
b3=f
goto E
}
if f<=125{goto dC
}
is=u
dD:b1=d2
b2=is
b3=f-1
goto E
dy:ir=j|1048576
goto dz
dA:d2=ir
goto dB
dC:ni= *_i32(a,uint32(Z+f<<2))
is=ni
goto dD
dp: *_i32(a,uint32(iw-4))=1
goto dq
dr: *_i32(a,uint32(l0)+348)=L
*_i32(a,uint32(l0)+12)=i
goto ds
q: *_i32(a,uint32(l4))=7
goto e
dt:if d4<10{goto T
}
d5= *_i32(a,uint32(l0)+56)
if d5==0{goto dE
}
nm= *_i32(a,uint32(l0)+32)
if 159<nm{d8=d5
goto dF
}
d7=Fn34279(m,d5,160)
a=m.M
nn=m.ExcPending
if nn!=0{goto a
}
if d7==0{goto q
}
*_i32(a,uint32(l0)+56)=d7
iy=d7
dG: *_i32(a,uint32(l0)+32)=160
d8=iy
dF: *_i32(a,uint32(l0)+136)=d8
base.MemoryCopy(m,d8,ia,int32(80))
goto T
dE:d6=Fn34278(m,160)
a=m.M
nl=m.ExcPending
if nl!=0{goto a
}
*_i32(a,uint32(l0)+56)=d6
if d6!=0{iy=d6
goto dG
}
goto q
du:ea=Fn34278(m,b0)
a=m.M
no=m.ExcPending
if no!=0{goto a
}
*_i32(a,uint32(l0)+56)=ea
if ea!=0{iz=ea
goto dw
}
goto q
dx:nr= *_i32(a,uint32(l0)+136)
ns= *_i32(a,uint32(l0)+132)
*_i32(a,uint32(nr+ns<<3-4))=ab
ag=j
ah=ab
ai=1
aj= -1
goto g
a0:iB=2
goto a1
a2:ec=iC
goto a3
a5:aK=aH|1048576
b5=aI
b6=aJ
b7=L
goto x
a6:ny= *_i32(a,uint32(l0)+12)
if F<=ny{goto L
}
nz= *_i32(a,uint32(l0)+132)
*_i32(a,uint32(l0)+132)=nz-1
goto L
a7:nC= *_i32(a,uint32(l0)+136)
nD= *_i32(a,uint32(l0)+132)
*_i32(a,uint32(nC+nD<<3-4))=1
goto a8
a9:nE= *_i32(a,uint32(l0)+136)
nF= *_i32(a,uint32(nE)+4)
*_u8(a,uint32(l0)+93)=uint8(nF)
goto ba
bb:iJ=iI
iK=aK
aL=iH+28
dH:nG= *_i32(a,uint32(aL))
b9=1
ca=2
nH= *_i32(a,uint32(nG&b9<<(uint(ca)%32))+uint32(_consts[66]))
nI= *_i32(a,uint32(aL-8))
nJ= *_i32(a,uint32(nI&b9<<(uint(ca)%32))+uint32(_consts[66]))
nK= *_i32(a,uint32(aL-16))
nL= *_i32(a,uint32(nK&b9<<(uint(ca)%32))+uint32(_consts[66]))
nM= *_i32(a,uint32(aL-24))
nN= *_i32(a,uint32(nM&b9<<(uint(ca)%32))+uint32(_consts[66]))
ee=nH|(nJ|(nL|(nN|iK)))
ef=iJ+4
if b8&2147483644!=ef{iJ=ef
iK=ee
aL=aL+32
goto dH
}
if iG==0{cb=ee
goto M
}
iL=ef
iM=ee
goto bc
dI:kq= *_i32(a,uint32(l0)+240)
if kq<=5{goto dJ
}
kr=l0- -64
ks=kq<<4
ps= *_i32(a,uint32(l0)+40)
if ps<ks{goto dK
}
dL:pv= *_i32(a,uint32(kr))
kt=pv
dM: *_i32(a,uint32(l0)+240)= -1
*_i32(a,uint32(l0)+244)=kt
*_i32(a,uint32(l0)+116)=t
switch t{case 0:goto dN
case 1:goto dO
default:}
pw= *_i32(a,uint32(l0)+84)
switch pw{case 0:goto dP
case 1:goto dQ
case 2:goto dR
default:case 4:goto dS
case 5:goto dT
case 6:goto dU
}
base.Wasm_trap_unreachable()
for{}
be:nU= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+76)=nU
al=0
nV=m.G0
b=nV-2800
m.G0=b
nW=int32(*_u8(a,uint32(l0)+94))
if nW!=0{goto dV
}
dW:nY=int32(*_u8(a,uint32(l0)+93))
cf=nY
dX:bh= *_i32(a,uint32(l0)+120)
cg= *_i32(a,uint32(l0)+12)
ek= *_i32(a,uint32(l0)+4)
O= *_i32(a,uint32(l0)+76)
iV= *_i32(a,uint32(l0)+72)
bi=0
*_i32(a,uint32(l0)+240)=bi
n1= *_i32(a,uint32(l4))
if bi<n1{t=bi
goto b
}
if bh&2154498==0{goto dY
}
dZ:if bh&26220581==0{goto d0
}
iW=2
n2= *_i32(a,uint32(l0)+84)
if iW<=n2{goto d1
}
if bh&7985152==0{goto d2
}
H=b+268
co=0
*_i32(a,uint32(H)+500)=co
*_i32(a,uint32(H)+492)=co
*_i32(a,uint32(H))=l0
jp=int32(*_u8(a,uint32(l0)+94))
if jp!=0{goto d3
}
d4:os=int32(*_u8(a,uint32(l0)+93))
jt=os
d5: *_u8(a,uint32(H)+504)=uint8(jt)
if jp!=0{goto d6
}
d7:ow=int32(*_u8(a,uint32(l0)+93))
jx=ow
d8: *_i32(a,uint32(H)+496)=0
eI=jx&1
*_i32(a,uint32(H)+508)=eI
*_u8(a,uint32(H)+505)=uint8(eI)
*_u8(a,uint32(H)+506)=uint8(eI)
jy= *_i32(a,uint32(l0)+52)
if jy!=0{goto d9
}
jz=b+272
jA=20
ea: *_i32(a,uint32(H)+488)=jA
*_i32(a,uint32(H)+484)=jz
jB= *_i32(a,uint32(l0)+84)
oB=base.B2i32(jB==1)|base.B2i32(jB==6)
*_u8(a,uint32(H)+2528)=uint8(oB)
oC=cf&255
*_u16(a,uint32(b))=uint16(oC)
if cg<=0{ap=al
goto U
}
ct=b+764
jC=0
c=cf
e=cf
k=jC
l=jC
P=al
h=Y
s=al
o=al
v=Y
eb:bk=k+iV
bl=int32(*_u8(a,uint32(bk)))
switch bl-7{case 0:goto ec
default:case 4,5,7,8:goto ed
case 9:goto ee
case 11:goto ef
case 13,14:goto eg
case 15:goto eh
}
ke=127
kf=c&ke
kg=e&ke
if kf!=kg{goto ei
}
kj=P
ej: *_u8(a,uint32(k+O))=uint8(c)
pl=Fn34877(m,b+268,k)
a=m.M
pm=m.ExcPending
if pm!=0{goto a
}
if pl==0{goto ek
}
pn=int32(*_u8(a,uint32(bk)))
kk=int32(int64(int32(1)<<(uint(pn)%32))|int64(kj))
kl=s
el:w=c
x=c
y=l
p=kk
z=h
A=kl
B=o
C=v
c:km=k+1
if km!=cg{c=w
e=x
k=km
l=y
P=p
h=z
s=A
o=B
v=C
goto eb
}
if p&8380376==0{ap=p
goto U
}
po=int32(*_u8(a,uint32(l0)+93))
pp= *_i32(a,uint32(po&1<<2)+uint32(_consts[66]))
ap=pp|p
U:pq=int32(*_u8(a,uint32(l0)+92))
kn=0
ko=ap|int32(uint32(ap&128)>>7)&base.B2i32(pq!=kn)
*_i32(a,uint32(l0)+120)=ko
if ap&2154498==kn{goto em
}
en:if ko&26220581!=0{goto eo
}
kp=1
ep:t=kp
b:m.G0=b+2800
pr= *_i32(a,uint32(l4))
if pr<=0{goto dI
}
goto e
eq:cd= *_i32(a,uint32(l0)+132)
if cd<=0{ce=al
goto V
}
ei=al
ej=eh
er:nZ= *_i32(a,uint32(ej))
if 0<nZ{ce=ei
goto V
}
iS=ei+1
if cd!=iS{ei=iS
ej=ej+8
goto er
}
ce=cd
V:iT=cd-1
if ce<iT{goto es
}
iU=iT
et:n0= *_i32(a,uint32(eh+iU<<3)+4)
cf=n0
goto dX
dV:eh= *_i32(a,uint32(l0)+136)
nX= *_i32(a,uint32(eh))
if nX<=0{goto eq
}
goto dW
es:iU=ce
goto et
dY:if bh&32==0{t=bi
goto b
}
if bh&6103000==0{t=bi
goto b
}
goto dZ
d0:t=1
goto b
d1:iX= *_i32(a,uint32(l0)+132)
if iX<=0{t=iW
goto b
}
iY= *_i32(a,uint32(l0)+136)
el= *_i32(a,uint32(iY))
if 0<el{goto eu
}
em=iX
ev:en=2
if em<en{t=en
goto b
}
iZ=1
eo=12
i0=em
ew:n5= *_i32(a,uint32(l0)+136)
ep=n5+eo
i1= *_i32(a,uint32(ep-4))
eq= *_i32(a,uint32(ep-12))
if eq<i1{goto ex
}
er=i0
ey:i3=iZ+1
if i3<er{iZ=i3
eo=eo+8
i0=er
goto ew
}
t=en
goto b
eu:if el!=0{goto ez
}
eA:n4= *_i32(a,uint32(l0)+132)
em=n4
goto ev
ez:n3= *_i32(a,uint32(iY)+4)
base.MemoryFill(m,O,n3,el)
goto eA
ex:i2=i1-eq
if i2!=0{goto eB
}
eC:n7= *_i32(a,uint32(l0)+132)
er=n7
goto ey
eB:n6= *_i32(a,uint32(ep))
base.MemoryFill(m,O+eq,n6,i2)
goto eC
d2:G=b+268
ch=0
*_i32(a,uint32(G)+500)=ch
*_i32(a,uint32(G)+492)=ch
*_i32(a,uint32(G))=l0
i4=int32(*_u8(a,uint32(l0)+94))
if i4!=0{goto eD
}
eE:n9=int32(*_u8(a,uint32(l0)+93))
i8=n9
eF: *_u8(a,uint32(G)+504)=uint8(i8)
if i4!=0{goto eG
}
eH:od=int32(*_u8(a,uint32(l0)+93))
jc=od
eI: *_i32(a,uint32(G)+496)=0
ey=jc&1
*_i32(a,uint32(G)+508)=ey
*_u8(a,uint32(G)+505)=uint8(ey)
*_u8(a,uint32(G)+506)=uint8(ey)
jd= *_i32(a,uint32(l0)+52)
if jd!=0{goto eJ
}
je=b+272
jf=20
eK: *_i32(a,uint32(G)+488)=jf
*_i32(a,uint32(G)+484)=je
jg= *_i32(a,uint32(l0)+84)
oi=base.B2i32(jg==1)|base.B2i32(jg==6)
*_u8(a,uint32(G)+2528)=uint8(oi)
jh= *_i32(a,uint32(l0)+132)
if 0<jh{goto eL
}
eM:t=2
goto b
eN:ci= *_i32(a,uint32(l0)+132)
if ci<=0{goto eO
}
et=es
eu=ch
eP:oa= *_i32(a,uint32(et))
if 0<oa{cj=eu
goto W
}
i5=eu+1
if ci!=i5{et=et+8
eu=i5
goto eP
}
cj=ci
W:i6=ci-1
if cj<i6{goto eQ
}
i7=i6
eR:ob= *_i32(a,uint32(es+i7<<3)+4)
i8=ob
goto eF
eD:es= *_i32(a,uint32(l0)+136)
n8= *_i32(a,uint32(es))
if n8<=0{goto eN
}
goto eE
eO:cj=ch
goto W
eQ:i7=cj
goto eR
eS:ck= *_i32(a,uint32(l0)+132)
if ck<=0{goto eT
}
ew=ev
ex=0
eU:oe= *_i32(a,uint32(ew))
if 0<oe{cl=ex
goto X
}
i9=ex+1
if ck!=i9{ew=ew+8
ex=i9
goto eU
}
cl=ck
X:ja=ck-1
if cl<ja{goto eV
}
jb=ja
eW:of= *_i32(a,uint32(ev+jb<<3)+4)
jc=of
goto eI
eG:ev= *_i32(a,uint32(l0)+136)
oc= *_i32(a,uint32(ev))
if oc<=0{goto eS
}
goto eH
eT:cl=0
goto X
eV:jb=cl
goto eW
eJ:og= *_i32(a,uint32(l0)+28)
oh=base.I32_div_u_s(og,int32(24))
je=jd
jf=oh
goto eK
eL:ji=jh
bj=al
eX:jj= *_i32(a,uint32(l0)+136)
if bj!=0{goto eY
}
cm=0
eZ:jk=jj+bj<<3
jl= *_i32(a,uint32(jk))
if cm<jl{goto e0
}
eB=ji
e1:jo=bj+1
if jo<eB{ji=eB
bj=jo
goto eX
}
goto eM
eY:oj= *_i32(a,uint32(jj+bj<<3-8))
cm=oj
goto eZ
e0:ez= *_i32(a,uint32(jk)+4)
jm=1
eA=ez&jm
cn=ek+cm<<(uint(jm)%32)
aM=cm
e2: *_u8(a,uint32(aM+O))=uint8(ez)
ok=int32(*_u8(a,uint32(aM+iV)))
switch ok-7{case 0:goto e3
default:case 11:goto j
}
oo=Fn34877(m,b+268,aM)
a=m.M
op=m.ExcPending
if op!=0{goto a
}
if oo!=0{goto j
}
*_i32(a,uint32(l4))=7
t=0
goto b
e4:oq= *_i32(a,uint32(l0)+132)
eB=oq
goto e1
j:jn=aM+1
if jl!=jn{cn=cn+2
aM=jn
goto e2
}
goto e4
e3:if cg<=aM+1{goto j
}
ol=int32(*_u16(a,uint32(cn)))
if ol==13{goto e5
}
e6: *_u8(a,uint32(b)+774)=uint8(eA)
*_u8(a,uint32(b)+772)=uint8(ez)
on=0
*_u16(a,uint32(b)+770)=uint16(on)
*_i64(a,uint32(b)+760)=0
*_i32(a,uint32(b)+776)=eA
*_u8(a,uint32(b)+773)=uint8(eA)
goto j
e5:om=int32(*_u16(a,uint32(cn+2)))
if om==10{goto j
}
goto e6
e7:cp= *_i32(a,uint32(l0)+132)
if cp<=0{goto e8
}
eD=eC
eE=co
e9:ot= *_i32(a,uint32(eD))
if 0<ot{cq=eE
goto Y
}
jq=eE+1
if cp!=jq{eD=eD+8
eE=jq
goto e9
}
cq=cp
Y:jr=cp-1
if cq<jr{goto fa
}
js=jr
fb:ou= *_i32(a,uint32(eC+js<<3)+4)
jt=ou
goto d5
d3:eC= *_i32(a,uint32(l0)+136)
or= *_i32(a,uint32(eC))
if or<=0{goto e7
}
goto d4
e8:cq=co
goto Y
fa:js=cq
goto fb
fc:cr= *_i32(a,uint32(l0)+132)
if cr<=0{goto fd
}
eG=eF
eH=0
fe:ox= *_i32(a,uint32(eG))
if 0<ox{cs=eH
goto Z
}
ju=eH+1
if cr!=ju{eG=eG+8
eH=ju
goto fe
}
cs=cr
Z:jv=cr-1
if cs<jv{goto ff
}
jw=jv
fg:oy= *_i32(a,uint32(eF+jw<<3)+4)
jx=oy
goto d8
d6:eF= *_i32(a,uint32(l0)+136)
ov= *_i32(a,uint32(eF))
if ov<=0{goto fc
}
goto d7
fd:cs=0
goto Z
ff:jw=cs
goto fg
d9:oz= *_i32(a,uint32(l0)+28)
oA=base.I32_div_u_s(oz,int32(24))
jz=jy
jA=oA
goto ea
ef: *_u8(a,uint32(k+O))=uint8(e)
w=c
x=e
y=l
p=P|262144
z=h
A=s
B=o
C=v
goto c
ec:eV=P|128
o2=int32(*_u8(a,uint32(l0)+94))
if o2!=0{goto fh
}
fi:o4=int32(*_u8(a,uint32(l0)+93))
ka=o4
fj: *_u8(a,uint32(k+O))=uint8(ka)
cD=k+1
if cg<=cD{goto fk
}
o7=int32(*_u16(a,uint32(ek+k<<1)))
if o7!=13{goto aa
}
o8=int32(*_u16(a,uint32(ek+cD<<1)))
if o8!=10{goto aa
}
w=c
x=e
y=l
p=eV
z=h
A=s
B=o
C=v
goto c
eh:if(c^e)&127!=0{goto fl
}
cy=P
fm:if s!=0{goto fn
}
if o!=0{goto fo
}
oZ=9
*_u8(a,uint32(bk))=uint8(oZ)
j5=0
cz=l
eQ=cy
eR=h
eS=j5
eT=v
eU=j5
ab:j6=1
cA=int32(*_u16(a,uint32(b+cz<<(uint(j6)%32))))
o0=cA&127
*_u8(a,uint32(k+O))=uint8(o0)
o1= *_i32(a,uint32(cA&j6<<2)+uint32(_consts[66]))
w=cA
x=cA
y=cz
p=eQ|o1|1024
z=eR
A=eU
B=eS
C=eT
goto c
eg:jO=127
cw=c&jO
*_u8(a,uint32(k+O))=uint8(cw)
oG= *_i32(a,uint32(c&1<<2)+uint32(_consts[66]))
jP=P|oG
jQ=e&jO
if jQ==cw{goto fp
}
oH= *_i32(a,uint32(b)+268)
oI= *_i32(a,uint32(oH)+72)
oJ=int32(*_u8(a,uint32(oI+h)))
if int32(1)<<(uint(oJ)%32)&7864320==0{goto fq
}
fr:eL=jP| -2147482624
fs:jS=1
if bl==20{goto ft
}
aN=cw+jS|jS
fu:if 125<uint32(aN){goto G
}
if s!=0{goto G
}
if v!=0{goto G
}
jT=1
jU=o+jT
oM= *_i32(a,uint32(l0)+240)
if oM<=o{goto fv
}
fw:jV= *_i32(a,uint32(b)+760)
Q=ct+jV<<4
oN=10
*_u8(a,uint32(Q)+10)=uint8(oN)
cx=1
eM=aN&cx
*_u8(a,uint32(Q)+26)=uint8(eM)
*_u8(a,uint32(Q)+24)=uint8(aN)
*_i32(a,uint32(Q)+28)=eM
*_u8(a,uint32(Q)+25)=uint8(eM)
eN=0
*_i32(a,uint32(Q)+16)=eN
jW=l+cx
oO=aN|256
*_u16(a,uint32(b+jW<<(uint(cx)%32)))=uint16(oO)
jX=int32(*_u16(a,uint32(Q)+6))
*_u16(a,uint32(Q)+22)=uint16(jX)
*_u16(a,uint32(Q)+20)=uint16(jX)
*_i32(a,uint32(b)+760)=jV+cx
w=aN
x=c
y=jW
p=int32(int64(jT<<(uint(bl)%32))|int64(eL))
z=k
A=eN
B=jU
C=eN
goto c
ac:w=jK
x=e
y=jL
p=jM
z=k
A=jN
B=o
C=0
goto c
ee: *_u8(a,uint32(k+O))=uint8(e)
bm=P|262144
if s!=0{w=c
x=e
y=l
p=bm
z=h
A=s
B=o
C=v
goto c
}
if v!=0{goto fx
}
cv=0
if l==cv{goto fy
}
oE=int32(*_u16(a,uint32(b+l<<1)))
if 255<uint32(oE){goto fz
}
jI=1
jJ=l-jI
oF=int32(*_u8(a,uint32(b+jJ<<(uint(jI)%32))))
jK=oF
jL=jJ
jM=bm
jN=cv
goto ac
ed: *_u8(a,uint32(k+O))=uint8(e)
jD=P|262144
if uint32(bl)<=12{goto fA
}
jE=1
cu=c&127+jE|jE
fB:if 125<uint32(cu){goto H
}
if s!=0{goto H
}
if v!=0{goto H
}
switch bl-12{case 0,3:goto fC
default:eJ=cu
}
fD:jF=1
jG=l+jF
oD=eJ&255
*_u16(a,uint32(b+jG<<(uint(jF)%32)))=uint16(oD)
jK=eJ
jL=jG
jM=jD
jN=0
goto ac
H:w=c
x=e
y=l
p=jD
z=h
A=s
B=o
C=v+base.B2i32(s==0)
goto c
fA:cu=(c+2)&126
goto fB
fC:eJ=cu| -128
goto fD
fx:w=c
x=e
y=l
p=bm
z=h
A=0
B=o
C=v-1
goto c
fy:jH=0
w=c
x=e
y=jH
p=bm
z=h
A=cv
B=o
C=jH
goto c
fz:w=c
x=e
y=l
p=bm
z=h
A=cv
B=o
C=0
goto c
fp:eL=jP|1024
goto fs
fq:oK= *_i32(a,uint32(b)+760)
am=ct+oK<<4
*_u8(a,uint32(am)+8)=uint8(c)
*_i32(a,uint32(am))=h
oL=int32(*_u16(a,uint32(am)+4))
*_u16(a,uint32(am)+6)=uint16(oL)
if uint32(jQ)<uint32(cw){goto fE
}
jR=e
fF:eK=jR&1
*_u8(a,uint32(am)+10)=uint8(eK)
*_i32(a,uint32(am)+12)=eK
*_u8(a,uint32(am)+9)=uint8(eK)
goto fr
fE:jR=c
goto fF
G:oP=9
*_u8(a,uint32(bk))=uint8(oP)
kk=eL
kl=s+1
goto el
ft:aN=(c+2)&126
goto fu
fv: *_i32(a,uint32(l0)+240)=jU
goto fw
fl:oQ= *_i32(a,uint32(b)+268)
oR= *_i32(a,uint32(oQ)+72)
oS=int32(*_u8(a,uint32(oR+h)))
if int32(1)<<(uint(oS)%32)&7864320==0{goto fG
}
fH:cy=P| -2147483648
goto fm
fG:oT= *_i32(a,uint32(b)+760)
an=ct+oT<<4
*_u8(a,uint32(an)+8)=uint8(c)
*_i32(a,uint32(an))=h
oU=int32(*_u16(a,uint32(an)+4))
*_u16(a,uint32(an)+6)=uint16(oU)
jY=127
if uint32(e&jY)<uint32(c&jY){goto fI
}
jZ=e
fJ:eO=jZ&1
*_u8(a,uint32(an)+10)=uint8(eO)
*_i32(a,uint32(an)+12)=eO
*_u8(a,uint32(an)+9)=uint8(eO)
goto fH
fI:jZ=c
goto fJ
fn:oV=9
*_u8(a,uint32(bk))=uint8(oV)
cz=l
eQ=cy
eR=h
eS=o
eT=v
eU=s-1
goto ab
fo:eP=b+l<<1
j0=l
fK:j1=j0-1
oW=int32(*_u16(a,uint32(eP)))
if uint32(oW)<256{eP=eP-2
j0=j1
goto fK
}
oX= *_i32(a,uint32(b)+760)
j2=1
j3=oX-j2
*_i32(a,uint32(b)+760)=j3
oY=10
*_u8(a,uint32(j3<<4+b+774))=uint8(oY)
j4=0
cz=j1
eQ=cy|4194304
eR=k
eS=o-j2
eT=j4
eU=j4
goto ab
fL:eX=0
cB= *_i32(a,uint32(l0)+132)
if cB<=eX{cC=eX
goto ad
}
eY=eW
eZ=eX
fM:o5= *_i32(a,uint32(eY))
if k<o5{cC=eZ
goto ad
}
j7=eZ+1
if cB!=j7{eY=eY+8
eZ=j7
goto fM
}
cC=cB
ad:j8=cB-1
if cC<j8{goto fN
}
j9=j8
fO:o6= *_i32(a,uint32(eW+j9<<3)+4)
ka=o6
goto fj
fh:eW= *_i32(a,uint32(l0)+136)
o3= *_i32(a,uint32(eW))
if o3<=k{goto fL
}
goto fi
fN:j9=cC
goto fO
fk:w=c
x=e
y=l
p=eV
z=h
A=s
B=o
C=v
goto c
aa:o9=int32(*_u8(a,uint32(l0)+94))
if o9!=0{goto fP
}
fQ:pb=int32(*_u8(a,uint32(l0)+93))
aO=pb
fR:bn=0
*_u16(a,uint32(b)+770)=uint16(bn)
*_i64(a,uint32(b)+760)=0
*_u8(a,uint32(b)+772)=uint8(aO)
e4=aO&1
*_u8(a,uint32(b)+774)=uint8(e4)
pe=aO&255
*_u16(a,uint32(b))=uint16(pe)
*_i32(a,uint32(b)+776)=e4
*_u8(a,uint32(b)+773)=uint8(e4)
w=aO
x=aO
y=bn
p=eV
z=h
A=bn
B=bn
C=bn
goto c
fS:e1=0
cE= *_i32(a,uint32(l0)+132)
if cE<=e1{cF=e1
goto ae
}
e2=e0
e3=e1
fT:pc= *_i32(a,uint32(e2))
if cD<pc{cF=e3
goto ae
}
kb=e3+1
if cE!=kb{e2=e2+8
e3=kb
goto fT
}
cF=cE
ae:kc=cE-1
if cF<kc{goto fU
}
kd=kc
fV:pd= *_i32(a,uint32(e0+kd<<3)+4)
aO=pd
goto fR
fP:e0= *_i32(a,uint32(l0)+136)
pa= *_i32(a,uint32(e0))
if pa<=cD{goto fS
}
goto fQ
fU:kd=cF
goto fV
ei:pf= *_i32(a,uint32(b)+268)
pg= *_i32(a,uint32(pf)+72)
ph=int32(*_u8(a,uint32(pg+h)))
if int32(1)<<(uint(ph)%32)&7864320==0{goto fW
}
fX:if 0<=base.I32_extend8_s(c){goto fY
}
ki=25989948
fZ:pk= *_i32(a,uint32(c&1<<2+ki))
kj=P|pk| -2147483648
goto ej
fW:pi= *_i32(a,uint32(b)+760)
ao=ct+pi<<4
*_u8(a,uint32(ao)+8)=uint8(c)
*_i32(a,uint32(ao))=h
pj=int32(*_u16(a,uint32(ao)+4))
*_u16(a,uint32(ao)+6)=uint16(pj)
if uint32(kg)<uint32(kf){goto f0
}
kh=e
f1:e5=kh&1
*_u8(a,uint32(ao)+10)=uint8(e5)
*_i32(a,uint32(ao)+12)=e5
*_u8(a,uint32(ao)+9)=uint8(e5)
goto fX
f0:kh=c
goto f1
fY:ki=25989956
goto fZ
ek:t= -1
goto b
em:e6=0
if ap&32==e6{t=e6
goto b
}
if ap&6103000==0{t=e6
goto b
}
goto en
eo:kp=2
goto ep
dJ:kt=l0+248
goto dM
dK:pt=Fn34872(m,kr,l0+40,1,ks)
a=m.M
pu=m.ExcPending
if pu!=0{goto a
}
if pt==0{goto cV
}
goto dL
I:bq= *_i32(a,uint32(l0)+88)
qo=int32(*_u8(a,uint32(l0)+94))
if qo==0{bt=bq
goto r
}
if bq&1==0{bt=bq
goto r
}
qp= *_i32(a,uint32(l0)+84)
if 1<uint32(qp-5){bt=bq
goto r
}
ll= *_i32(a,uint32(l0)+132)
if ll<=0{bt=bq
goto r
}
cV=0
br=ll
f2:qq= *_i32(a,uint32(l0)+136)
fI=qq+cV<<3
qr=int32(*_u8(a,uint32(fI)+4))
if qr==0{aQ=br
goto s
}
fJ= *_i32(a,uint32(fI))
if cV!=0{goto f3
}
fK=0
f4:if fJ<=fK{aQ=br
goto s
}
fL=fJ-1
bs=fL
f5:lm=int32(*_u8(a,uint32(bs+cc)))
if lm==0{goto f6
}
if int32(1)<<(uint(lm)%32)&8194!=0{aQ=br
goto s
}
if fK<bs{bs=bs-1
goto f5
}
aQ=br
s:lp=cV+1
if lp<aQ{cV=lp
br=aQ
goto f2
}
qw= *_i32(a,uint32(l0)+88)
bt=qw
r:if bt&2!=0{goto f7
}
qz= *_i32(a,uint32(l0)+16)
qA= *_i32(a,uint32(l0)+332)
lq=qz+qA
f8:lr=0
*_i32(a,uint32(l0)+108)=lr
*_i32(a,uint32(l0)+100)=lr
*_i32(a,uint32(l0)+16)=lq
goto R
dO: *_i32(a,uint32(l0)+128)=0
goto I
dN: *_i32(a,uint32(l0)+128)=0
goto I
f:e7= *_i32(a,uint32(l0)+132)
if 1<e7{goto af
}
pz= *_i32(a,uint32(l0)+120)
if pz<0{goto af
}
pA=int32(*_u8(a,uint32(l0)+94))
if pA==0{goto f9
}
kv= *_i32(a,uint32(l0)+136)
pB= *_i32(a,uint32(kv))
if pB<=0{goto ga
}
pD=int32(*_u8(a,uint32(l0)+93))
kw=pD
gb:kx=kw&1
ky= *_i32(a,uint32(l0)+136)
pE= *_i32(a,uint32(ky))
if N<=pE{goto gc
}
pG= *_i32(a,uint32(ky+e7<<3-4))
e8=kx
e9=pG
ag:Fn34874(m,l0,0,N,e8,e9&1)
a=m.M
pH=m.ExcPending
if pH!=0{goto a
}
gd:k6= *_i32(a,uint32(l0)+340)
if 0<k6{goto ge
}
qa= *_i32(a,uint32(l0)+120)
if qa&8248192==0{goto k
}
k7= *_i32(a,uint32(l0)+128)
if k7<=0{goto k
}
fu= *_i32(a,uint32(l0)+76)
k8= *_i32(a,uint32(l0)+72)
k9=int32(*_u8(a,uint32(l0)+92))
X=k7
ah:la=1
fv=X-la
qb=int32(*_u8(a,uint32(k8+fv)))
lb=la<<(uint(qb)%32)
if lb&8248192!=0{goto gf
}
if X<2{goto k
}
R=X-2
gg:qh=int32(*_u8(a,uint32(R+k8)))
fB=int32(1)<<(uint(qh)%32)
if fB&382976!=0{goto gh
}
if k9==0{goto ai
}
if fB&128==0{goto ai
}
fG=0
aj: *_u8(a,uint32(R+fu))=uint8(fG)
lk=1
if lk<R+lk{X=R
goto ah
}
k:goto I
dP: *_i32(a,uint32(l0)+112)=25989820
goto f
dU:py=int32(*_u8(a,uint32(l0)+88))
if py&1!=0{goto gi
}
*_i32(a,uint32(l0)+112)=25989932
goto f
dT:px=int32(*_u8(a,uint32(l0)+88))
if px&1!=0{goto gj
}
*_i32(a,uint32(l0)+112)=25989900
goto f
dS: *_i32(a,uint32(l0)+112)=25989868
goto f
dR: *_i32(a,uint32(l0)+112)=25989852
goto f
dQ: *_i32(a,uint32(l0)+112)=25989836
goto f
gj: *_i32(a,uint32(l0)+112)=25989884
goto f
gi: *_i32(a,uint32(l0)+112)=25989916
goto f
af:cG= *_i32(a,uint32(l0)+76)
pI=int32(*_u8(a,uint32(l0)+94))
if pI!=0{goto gk
}
gl:pK=int32(*_u8(a,uint32(l0)+93))
kC=pK
gm:kD=kC&255
fd=int32(*_u8(a,uint32(cG)))
if uint32(fd)<uint32(kD){goto gn
}
kE=fd
gp:kF=1
D=0
bo=fd
fe=kE&kF
gq:if D<=0{fj=fe
goto ak
}
pN=int32(*_u8(a,uint32(D+cc-1)))
if pN!=7{fj=fe
goto ak
}
pO=int32(*_u8(a,uint32(l0)+94))
if pO!=0{goto gr
}
gs:pQ=int32(*_u8(a,uint32(l0)+93))
kJ=pQ
gt:fj=kJ&1
ak:fk=D+1
if N<=fk{goto gu
}
aP=fk
gv:kK=int32(*_u8(a,uint32(cG+aP)))
if kK!=bo&255{goto gw
}
gx:kL=aP+1
if N!=kL{aP=kL
goto gv
}
fl=N
fm=N-kF
gy:pU=int32(*_u8(a,uint32(l0)+94))
if pU!=0{goto gz
}
gA:pW=int32(*_u8(a,uint32(l0)+93))
cO=fl
bp=pW
cP=fm
fq=0
al:kQ=127
if uint32(bo&kQ)<uint32(bp&kQ){goto gB
}
kR=bo
gC:kS=kR&1
if base.I32_extend8_s(bo)<0{goto gD
}
Fn34874(m,l0,D,cO,fj&255,kS)
a=m.M
p9=m.ExcPending
if p9!=0{goto a
}
am:if fq!=0{D=cO
bo=bp
fe=kS
goto gq
}
goto gd
f9:ku=int32(*_u8(a,uint32(l0)+93))
e8=ku&1
e9=ku
goto ag
ga:pC= *_i32(a,uint32(kv+e7<<3-4))
kw=pC
goto gb
gc:pF=int32(*_u8(a,uint32(l0)+93))
e8=kx
e9=pF
goto ag
gE:cH= *_i32(a,uint32(l0)+132)
if cH<=0{goto gF
}
fb=0
fc=fa
gG:pL= *_i32(a,uint32(fc))
if 0<pL{cI=fb
goto an
}
kz=fb+1
if cH!=kz{fb=kz
fc=fc+8
goto gG
}
cI=cH
an:kA=cH-1
if cI<kA{goto gH
}
kB=kA
gI:pM= *_i32(a,uint32(fa+kB<<3)+4)
kC=pM
goto gm
gk:fa= *_i32(a,uint32(l0)+136)
pJ= *_i32(a,uint32(fa))
if pJ<=0{goto gE
}
goto gl
gF:cI=0
goto an
gH:kB=cI
goto gI
gn:kE=kD
goto gp
gJ:fg=0
cJ= *_i32(a,uint32(l0)+132)
if cJ<=fg{cK=fg
goto ao
}
fh=ff
fi=fg
gK:pR= *_i32(a,uint32(fh))
if D<pR{cK=fi
goto ao
}
kG=fi+1
if cJ!=kG{fh=fh+8
fi=kG
goto gK
}
cK=cJ
ao:kH=cJ-1
if cK<kH{goto gL
}
kI=kH
gM:pS= *_i32(a,uint32(ff+kI<<3)+4)
kJ=pS
goto gt
gr:ff= *_i32(a,uint32(l0)+136)
pP= *_i32(a,uint32(ff))
if pP<=D{goto gJ
}
goto gs
gL:kI=cK
goto gM
gN:kP=1
cO=aP
bp=kK
cP=aP-kP
fq=kP
goto al
gu:fl=fk
fm=D
goto gy
gw:pT=int32(*_u8(a,uint32(aP+cc)))
if int32(1)<<(uint(pT)%32)&382976==0{goto gN
}
goto gx
gO:cL=0
cM= *_i32(a,uint32(l0)+132)
if cM<=cL{cN=cL
goto ap
}
fo=cL
fp=fn
gP:pX= *_i32(a,uint32(fp))
if N<=pX{cN=fo
goto ap
}
kM=fo+1
if cM!=kM{fo=kM
fp=fp+8
goto gP
}
cN=cM
ap:kN=cM-1
if cN<kN{goto gQ
}
kO=kN
gR:pY= *_i32(a,uint32(fn+kO<<3)+4)
cO=fl
bp=pY
cP=fm
fq=cL
goto al
gz:fn= *_i32(a,uint32(l0)+136)
pV= *_i32(a,uint32(fn))
if pV<N{goto gO
}
goto gA
gQ:kO=cN
goto gR
gB:kR=bp
goto gC
gD:if D<cP{goto gS
}
fr=D
gT:kT=fr-D
kU=(kT+1)&3
if kU!=0{goto gU
}
ft=D
gV:if uint32(kT)<3{goto am
}
k0=fr-ft+1
aq=cG+ft
gW:p1=int32(*_u8(a,uint32(aq)))
cQ=127
p2=p1&cQ
*_u8(a,uint32(aq))=uint8(p2)
k1=aq+1
p3=int32(*_u8(a,uint32(k1)))
p4=p3&cQ
*_u8(a,uint32(k1))=uint8(p4)
k2=aq+2
p5=int32(*_u8(a,uint32(k2)))
p6=p5&cQ
*_u8(a,uint32(k2))=uint8(p6)
k3=aq+3
p7=int32(*_u8(a,uint32(k3)))
p8=p7&cQ
*_u8(a,uint32(k3))=uint8(p8)
k4=4
k5=k0-k4
if k5!=0{k0=k5
aq=aq+k4
goto gW
}
goto am
gS:fr=cP
goto gT
gU:fs=D
kV=kU
gX:kW=cG+fs
pZ=int32(*_u8(a,uint32(kW)))
p0=pZ&127
*_u8(a,uint32(kW))=uint8(p0)
kX=1
kY=fs+kX
kZ=kV-kX
if kZ!=0{fs=kY
kV=kZ
goto gX
}
ft=kY
goto gV
ge: *_i32(a,uint32(l4))=k6
goto e
gf:if k9!=0{goto gY
}
gZ:qc=int32(*_u8(a,uint32(l0)+94))
if qc!=0{goto g0
}
g1:qe=int32(*_u8(a,uint32(l0)+93))
fA=qe
aq: *_u8(a,uint32(fv+fu))=uint8(fA)
if 1<X{X=fv
goto ah
}
goto k
gY:if lb&128!=0{fA=0
goto aq
}
goto gZ
g2:fx=0
cR= *_i32(a,uint32(l0)+132)
if cR<=fx{cS=fx
goto ar
}
fy=fw
fz=fx
g3:qf= *_i32(a,uint32(fy))
if X<=qf{cS=fz
goto ar
}
lc=fz+1
if cR!=lc{fy=fy+8
fz=lc
goto g3
}
cS=cR
ar:ld=cR-1
if cS<ld{goto g4
}
le=ld
g5:qg= *_i32(a,uint32(fw+le<<3)+4)
fA=qg
goto aq
g0:fw= *_i32(a,uint32(l0)+136)
qd= *_i32(a,uint32(fw))
if qd<X{goto g2
}
goto g1
g4:le=cS
goto g5
as:fH=1
if uint32(fH)<uint32(R+fH){R=R-fH
goto gg
}
goto k
gh:lf=R+fu
qi=int32(*_u8(a,uint32(lf+1)))
*_u8(a,uint32(lf))=uint8(qi)
goto as
ai:if fB&384==0{goto as
}
qj=int32(*_u8(a,uint32(l0)+94))
if qj!=0{goto g6
}
g7:ql=int32(*_u8(a,uint32(l0)+93))
fG=ql
goto aj
g8:fD=0
cT= *_i32(a,uint32(l0)+132)
if cT<=fD{cU=fD
goto at
}
fE=fC
fF=fD
g9:qm= *_i32(a,uint32(fE))
if lg<=qm{cU=fF
goto at
}
lh=fF+1
if cT!=lh{fE=fE+8
fF=lh
goto g9
}
cU=cT
at:li=cT-1
if cU<li{goto ha
}
lj=li
hb:qn= *_i32(a,uint32(fC+lj<<3)+4)
fG=qn
goto aj
g6:lg=R+1
fC= *_i32(a,uint32(l0)+136)
qk= *_i32(a,uint32(fC))
if qk<lg{goto g8
}
goto g7
ha:lj=cU
goto hb
f3:qs= *_i32(a,uint32(fI-8))
fK=qs
goto f4
f6:if bs<fL{goto hc
}
lo=fL
hd:Fn34875(m,l0,lo,4)
a=m.M
qu=m.ExcPending
if qu!=0{goto a
}
qv= *_i32(a,uint32(l0)+132)
aQ=qv
goto s
hc:fM=fJ
he:ln=fM-1
qt=int32(*_u8(a,uint32(fM+(cc-1))))
if qt==7{fM=ln
goto he
}
lo=ln
goto hd
f7:qx= *_i32(a,uint32(l0)+16)
qy= *_i32(a,uint32(l0)+348)
lq=qx-qy
goto f8
}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
