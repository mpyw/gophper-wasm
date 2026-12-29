//go:build !arm64 && !amd64

package p80
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p79"
"unsafe"
)
func Fn895(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var cS,cT,cU,aj,cV,cW,q,cX,cY,cZ,c0,c1,c2,r,c3,c4 int32
var c5,c6,c7,s,c8,c9,da,db,dc,S,dd,de,df,dg,dh,T int32
var di,dj,dk,dl,dm,t,dn,do,dp,dq,dr,ds,dt,I,du,dv int32
var dw,dx,dy,u,dz,dA,dB,dC,dD,dE,dF,J,dG,dH,dI,dJ int32
var dK,v,dL,dM,dN,dO,dP,dQ,U,dR,dS,dT,dU,dV,w,dW int32
var dX,dY,dZ,d0,d1,d2,V,d3,d4,d5,d6,d7,W,d8,d9,ea int32
var eb,ec,x,ed,ee,ef,eg,eh,ei,ej,ek,el,em,en,eo,ep int32
var eq,er,es,a1,y,et,eu,e,ev,h,a2,a3,ew,ex,a4,ey int32
var ez,ak,eA,eB,eC,aI,a5,eD,eE,z,A,a6,a7,al,a8,a9 int32
var K,ba,bb,bc,B,aJ,am,an,X,eF,aK,bd,C,be,eG,bf int32
var L,bg,bh,bi,D,aL,ao,ap,Y,eH,aM,bj,E,g,eI,eJ int32
var eK,eL,aN,bk,eM,eN,eO,eP,eQ,eR,Z,aO,bl,bm,aq,eS int32
var eT,eU,bn,bo,bp,aP,eV,eW,eX,eY,eZ,e0,e1,e2,e3,e4 int32
var e5,e6,e7,e8,e9,fa,f,fb,ar,bq,fc,br,bs,fd,fe,as int32
var ff,b,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG int32
var bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW int32
var bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,c int32
var j,fg,at,i,fh,cc,fi,aa,fj,fk,aQ,fl,d,cd,ce,fm int32
var au,cf,fn,aR,aS,fo,cg,fp,fq,fr,ch,fs,F,ft,av,N int32
var aT,ci,cj,ck,aw,cl,cm,cn,co,ax,cp,cq,cr,ay,cs,o int32
var l,p,ab,fu,az,aA,aU,aV,ct,aW,cu,cv,aX,ac,ad,ae int32
var O,P,Q,aB,aC,cw,cx,aY,cy,cz,cA,aD,aE,fv,fw,cB int32
var fx,cC,fy,af,aF,fz,fA,ag,fB,aZ,G,fC,fD,fE,fF,fG int32
var fH,fI,fJ,fK,fL,fM,fN,fO,fP,fQ,fR,R,k,fS,cD,fT int32
var fU,fV,cE,fW,cF,fX,fY,cG,fZ,cH,f0,f1,f2,f3,a0,cI int32
var f4,f5,n,f6,f7,f8,ah,f9,ga,gb,gc,gd,ge,gf,gg,gh int32
var gi,gj,gk,gl,gm,gn,gp,gq,gr,gs,gt,gu,gv,gw,gx,gy int32
var gz,gA,gB,gC,gD,gE,gF,gG,gH,gI,cJ,gJ int32
var cK,gK,gL,gM,gN,gO,gP,ai,gQ,cL,cM,aG,cN,aH,cO,cP int64
var gR,gS,H,cQ,gT,gU,gV,cR int64
var gW float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=el,eE,eI,eK,eN,eT,fj,fq,fw,fC,fG,fM,fQ,fU,gd,gf
_,_,_,_,_,_,_,_,_,_,_,_,_=gh,gj,gl,gn,gq,gs,gu,gw,gy,gA,gC,gE,gG
cS=m.G0
cT=m.G4
if cS-cT<65536{goto v
}
cU=m.G0
m.G0=cU-32
cK=0
*(*int64)(unsafe.Add(a,_consts[0]))=cK
*(*int64)(unsafe.Add(a,_consts[1]))=cK
aj=0
*(*uint8)(unsafe.Add(a,_consts[2]))=uint8(aj)
*(*uint8)(unsafe.Add(a,_consts[3]))=uint8(aj)
*(*uint16)(unsafe.Add(a,_consts[4]))=uint16(aj)
*(*int32)(unsafe.Add(a,_consts[5]))=aj
Fn13406(m,10386544,l1,l0)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW= *(*int32)(unsafe.Add(a,_consts[6]))
q=Fn11413(m,32)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
*_i32(a,uint32(q)+16)=11
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=644245094401
cY=0
*_u8(a,uint32(q)+31)=uint8(cY)
gK= *(*int64)(unsafe.Add(a,_consts[7]))
*_i64(a,uint32(q)+20)=gK
cZ= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(q)+27)=cZ
c0=m.T0[cW].(func(*base.Module,int32)int32)(m,q)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[9]))=c0
c2= *(*int32)(unsafe.Add(a,_consts[6]))
r=Fn11413(m,40)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
*_i32(a,uint32(r)+16)=13
*_i64(a,uint32(r)+8)=0
*_i64(a,uint32(r))=644245094401
c4=0
*_u8(a,uint32(r)+33)=uint8(c4)
gL= *(*int64)(unsafe.Add(a,_consts[10]))
*_i64(a,uint32(r)+20)=gL
gM= *(*int64)(unsafe.Add(a,_consts[11]))
*_i64(a,uint32(r)+25)=gM
c5=m.T0[c2].(func(*base.Module,int32)int32)(m,r)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[12]))=c5
c7= *(*int32)(unsafe.Add(a,_consts[6]))
s=Fn11413(m,40)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
*_i32(a,uint32(s)+16)=13
*_i64(a,uint32(s)+8)=0
*_i64(a,uint32(s))=644245094401
c9=0
*_u8(a,uint32(s)+33)=uint8(c9)
gN= *(*int64)(unsafe.Add(a,_consts[13]))
*_i64(a,uint32(s)+20)=gN
gO= *(*int64)(unsafe.Add(a,_consts[14]))
*_i64(a,uint32(s)+25)=gO
da=m.T0[c7].(func(*base.Module,int32)int32)(m,s)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[15]))=da
dc= *(*int32)(unsafe.Add(a,_consts[6]))
S=Fn11413(m,32)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
de=0
*_u8(a,uint32(S)+24)=uint8(de)
*_i64(a,uint32(S)+16)=8319390307057664004
*_i64(a,uint32(S)+8)=0
*_i64(a,uint32(S))=644245094401
df=m.T0[dc].(func(*base.Module,int32)int32)(m,S)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[16]))=df
dh= *(*int32)(unsafe.Add(a,_consts[6]))
T=Fn11413(m,32)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
dj=0
*_u8(a,uint32(T)+24)=uint8(dj)
*_i64(a,uint32(T)+16)=8027224783085109252
*_i64(a,uint32(T)+8)=0
*_i64(a,uint32(T))=644245094401
dk=m.T0[dh].(func(*base.Module,int32)int32)(m,T)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[17]))=dk
dm= *(*int32)(unsafe.Add(a,_consts[6]))
t=Fn11413(m,24)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
*_i32(a,uint32(t)+16)=3
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=644245094401
do=0
*_u8(a,uint32(t)+23)=uint8(do)
dp=int32(*(*uint16)(unsafe.Add(a,_consts[18])))
*_u16(a,uint32(t)+20)=uint16(dp)
dq=int32(*(*uint8)(unsafe.Add(a,_consts[19])))
*_u8(a,uint32(t)+22)=uint8(dq)
dr=m.T0[dm].(func(*base.Module,int32)int32)(m,t)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[20]))=dr
dt= *(*int32)(unsafe.Add(a,_consts[6]))
I=Fn11413(m,32)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
dv=0
*_u8(a,uint32(I)+28)=uint8(dv)
*_i64(a,uint32(I)+20)=7312272889232581997
*_i32(a,uint32(I)+16)=8
*_i64(a,uint32(I)+8)=0
*_i64(a,uint32(I))=644245094401
dw=m.T0[dt].(func(*base.Module,int32)int32)(m,I)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[21]))=dw
dy= *(*int32)(unsafe.Add(a,_consts[6]))
u=Fn11413(m,32)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
*_i32(a,uint32(u)+16)=5
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=644245094401
dA=0
*_u8(a,uint32(u)+25)=uint8(dA)
dB= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(u)+20)=dB
dC=int32(*(*uint8)(unsafe.Add(a,_consts[23])))
*_u8(a,uint32(u)+24)=uint8(dC)
dD=m.T0[dy].(func(*base.Module,int32)int32)(m,u)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[24]))=dD
dF= *(*int32)(unsafe.Add(a,_consts[6]))
J=Fn11413(m,32)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
dH=0
*_u8(a,uint32(J)+28)=uint8(dH)
*_i64(a,uint32(J)+20)=8319390308658673006
*_i32(a,uint32(J)+16)=8
*_i64(a,uint32(J)+8)=0
*_i64(a,uint32(J))=644245094401
dI=m.T0[dF].(func(*base.Module,int32)int32)(m,J)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[25]))=dI
dK= *(*int32)(unsafe.Add(a,_consts[6]))
v=Fn11413(m,32)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
*_i32(a,uint32(v)+16)=9
*_i64(a,uint32(v)+8)=0
*_i64(a,uint32(v))=644245094401
dM=0
*_u8(a,uint32(v)+29)=uint8(dM)
gP= *(*int64)(unsafe.Add(a,_consts[26]))
*_i64(a,uint32(v)+20)=gP
dN=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
*_u8(a,uint32(v)+28)=uint8(dN)
dO=m.T0[dK].(func(*base.Module,int32)int32)(m,v)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[28]))=dO
dQ= *(*int32)(unsafe.Add(a,_consts[6]))
U=Fn11413(m,32)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
dS=0
*_u8(a,uint32(U)+24)=uint8(dS)
*_i64(a,uint32(U)+16)=8315445302286876676
*_i64(a,uint32(U)+8)=0
*_i64(a,uint32(U))=644245094401
dT=m.T0[dQ].(func(*base.Module,int32)int32)(m,U)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[29]))=dT
dV= *(*int32)(unsafe.Add(a,_consts[6]))
w=Fn11413(m,24)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
*_i32(a,uint32(w)+16)=3
*_i64(a,uint32(w)+8)=0
*_i64(a,uint32(w))=644245094401
dX=0
*_u8(a,uint32(w)+23)=uint8(dX)
dY=int32(*(*uint16)(unsafe.Add(a,_consts[30])))
*_u16(a,uint32(w)+20)=uint16(dY)
dZ=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
*_u8(a,uint32(w)+22)=uint8(dZ)
d0=m.T0[dV].(func(*base.Module,int32)int32)(m,w)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[32]))=d0
d2= *(*int32)(unsafe.Add(a,_consts[6]))
V=Fn11413(m,32)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
d4=0
*_u8(a,uint32(V)+24)=uint8(d4)
*_i64(a,uint32(V)+16)=7309475734345482244
*_i64(a,uint32(V)+8)=0
*_i64(a,uint32(V))=644245094401
d5=m.T0[d2].(func(*base.Module,int32)int32)(m,V)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[33]))=d5
d7= *(*int32)(unsafe.Add(a,_consts[6]))
W=Fn11413(m,32)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
d9=0
*_u8(a,uint32(W)+24)=uint8(d9)
*_i64(a,uint32(W)+16)=8243121639319928836
*_i64(a,uint32(W)+8)=0
*_i64(a,uint32(W))=644245094401
ea=m.T0[d7].(func(*base.Module,int32)int32)(m,W)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[34]))=ea
ec= *(*int32)(unsafe.Add(a,_consts[6]))
x=Fn11413(m,32)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
*_i32(a,uint32(x)+16)=5
*_i64(a,uint32(x)+8)=0
*_i64(a,uint32(x))=644245094401
ee=0
*_u8(a,uint32(x)+25)=uint8(ee)
ef= *(*int32)(unsafe.Add(a,_consts[35]))
*_i32(a,uint32(x)+20)=ef
eg=int32(*(*uint8)(unsafe.Add(a,_consts[36])))
*_u8(a,uint32(x)+24)=uint8(eg)
eh=m.T0[ec].(func(*base.Module,int32)int32)(m,x)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[37]))=eh
ej=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if ej==0{goto w
}
x:em=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if em!=0{goto s
}
en= *(*int32)(unsafe.Add(a,_consts[40]))
eo=Fn37990(m,en,8816925)
a=m.M
if eo!=0{goto s
}
ep=0
*(*uint8)(unsafe.Add(a,_consts[41]))=uint8(ep)
s:eq=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if eq!=1{goto h
}
er=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
if er&1!=0{goto h
}
es=1
*(*uint8)(unsafe.Add(a,_consts[3]))=uint8(es)
a1= *(*int32)(unsafe.Add(a,_consts[42]))
y= *(*int32)(unsafe.Add(a,_consts[43]))
ai= *(*int64)(unsafe.Add(a,_consts[44]))
et=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if et==0{goto y
}
z:eT=Fn11936(m,10386512,26,505,1,l1)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
bn=8693501
bo=506
bp=507
aP=0
eV= *(*int32)(unsafe.Add(a,_consts[46]))
if eV==aP{goto A
}
eW= *(*int32)(unsafe.Add(a,_consts[47]))
if eW==0{goto B
}
eX= *(*int32)(unsafe.Add(a,_consts[48]))
if eX==0{goto C
}
eY= *(*int32)(unsafe.Add(a,_consts[49]))
if eY==0{goto D
}
eZ= *(*int32)(unsafe.Add(a,_consts[50]))
if eZ==0{goto E
}
e0= *(*int32)(unsafe.Add(a,_consts[51]))
if e0==0{goto F
}
e1= *(*int32)(unsafe.Add(a,_consts[52]))
if e1==0{goto G
}
e2= *(*int32)(unsafe.Add(a,_consts[53]))
if e2==0{goto H
}
e3= *(*int32)(unsafe.Add(a,_consts[54]))
if e3==0{goto I
}
e4= *(*int32)(unsafe.Add(a,_consts[55]))
if e4==0{goto J
}
e5= *(*int32)(unsafe.Add(a,_consts[56]))
if e5==0{goto K
}
e6= *(*int32)(unsafe.Add(a,_consts[57]))
if e6==0{goto L
}
e7= *(*int32)(unsafe.Add(a,_consts[58]))
if e7==0{goto M
}
e8= *(*int32)(unsafe.Add(a,_consts[59]))
if e8==0{goto N
}
e9= *(*int32)(unsafe.Add(a,_consts[60]))
if e9==0{goto O
}
fa= *(*int32)(unsafe.Add(a,_consts[61]))
if fa!=0{goto t
}
*(*int32)(unsafe.Add(a,_consts[62]))=aP
*(*int32)(unsafe.Add(a,_consts[63]))=bp
*(*int32)(unsafe.Add(a,_consts[64]))=bo
*(*int32)(unsafe.Add(a,_consts[61]))=bn
t:fb= *(*int32)(unsafe.Add(a,_consts[0]))
ar=0
P:bq= *_i32(a,uint32(ar)+uint32(_consts[46]))
if bq!=0{goto Q
}
R:br=ar+16
if br!=256{ar=br
goto P
}
bs=0
S:cP= *(*int64)(unsafe.Add(a,_consts[65]))
gR= *(*int64)(unsafe.Add(a,_consts[66]))
gS= *(*int64)(unsafe.Add(a,_consts[67]))
gW= *(*float64)(unsafe.Add(a,_consts[1]))
fd=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
fe=m.G0
as=fe-16
m.G0=as
if 0<cP{goto T
}
ff= *(*int32)(unsafe.Add(a,_consts[68]))
b=int32(uint32(ff)>>11)
U:if b<257{c=257
goto b
}
bt=521
if uint32(b)<uint32(bt){c=bt
goto b
}
bu=1031
if uint32(b)<uint32(bu){c=bu
goto b
}
bv=2053
if uint32(b)<uint32(bv){c=bv
goto b
}
bw=3079
if uint32(b)<uint32(bw){c=bw
goto b
}
bx=4099
if uint32(b)<uint32(bx){c=bx
goto b
}
by=5147
if uint32(b)<uint32(by){c=by
goto b
}
bz=6151
if uint32(b)<uint32(bz){c=bz
goto b
}
bA=7177
if uint32(b)<uint32(bA){c=bA
goto b
}
bB=8209
if uint32(b)<uint32(bB){c=bB
goto b
}
bC=9221
if uint32(b)<uint32(bC){c=bC
goto b
}
bD=10243
if uint32(b)<uint32(bD){c=bD
goto b
}
bE=11273
if uint32(b)<uint32(bE){c=bE
goto b
}
bF=12289
if uint32(b)<uint32(bF){c=bF
goto b
}
bG=13313
if uint32(b)<uint32(bG){c=bG
goto b
}
bH=14341
if uint32(b)<uint32(bH){c=bH
goto b
}
bI=15361
if uint32(b)<uint32(bI){c=bI
goto b
}
bJ=16411
if uint32(b)<uint32(bJ){c=bJ
goto b
}
bK=17417
if uint32(b)<uint32(bK){c=bK
goto b
}
bL=18433
if uint32(b)<uint32(bL){c=bL
goto b
}
bM=19457
if uint32(b)<uint32(bM){c=bM
goto b
}
bN=20483
if uint32(b)<uint32(bN){c=bN
goto b
}
bO=30727
if uint32(b)<uint32(bO){c=bO
goto b
}
bP=40961
if uint32(b)<uint32(bP){c=bP
goto b
}
bQ=61441
if uint32(b)<uint32(bQ){c=bQ
goto b
}
bR=81929
if uint32(b)<uint32(bR){c=bR
goto b
}
bS=122887
if uint32(b)<uint32(bS){c=bS
goto b
}
bT=163841
if uint32(b)<uint32(bT){c=bT
goto b
}
bU=245771
if uint32(b)<uint32(bU){c=bU
goto b
}
bV=327689
if uint32(b)<uint32(bV){c=bV
goto b
}
bW=491527
if uint32(b)<uint32(bW){c=bW
goto b
}
bX=655373
if uint32(b)<uint32(bX){c=bX
goto b
}
bY=983063
if uint32(b)<uint32(bY){c=bY
goto b
}
bZ=1310627
if uint32(b)<uint32(bZ){c=bZ
goto b
}
b0=1474489
if uint32(b)<uint32(b0){c=b0
goto b
}
b1=1965983
if uint32(b)<uint32(b1){c=b1
goto b
}
b2=2621347
if uint32(b)<uint32(b2){c=b2
goto b
}
b3=3276719
if uint32(b)<uint32(b3){c=b3
goto b
}
b4=3932063
if uint32(b)<uint32(b4){c=b4
goto b
}
b5=4587431
if uint32(b)<uint32(b5){c=b5
goto b
}
b6=5242801
if uint32(b)<uint32(b6){c=b6
goto b
}
b7=6553511
if uint32(b)<uint32(b7){c=b7
goto b
}
b8=7864243
if uint32(b)<uint32(b8){c=b8
goto b
}
b9=8847271
if uint32(b)<uint32(b9){c=b9
goto b
}
ca=9830321
if uint32(b)<uint32(ca){goto V
}
cb=10485667
W:c=cb
b:j=Fn11413(m,56)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
at=c<<2+136
i=Fn923(m,27970096,at,0)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
*_i32(a,uint32(j))=i
if i!=0{goto X
}
*_i64(a,uint32(as))=base.I64_extend_i32_u(at)
Fn13872(m,16,8959188,as)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
v:base.Wasm_trap_unreachable()
for{}
Y:gJ=m.G0
m.G0=gJ+32
return cJ
a:return 0
w:ek=1
*(*uint8)(unsafe.Add(a,_consts[38]))=uint8(ek)
el=27969988
*(*int32)(unsafe.Add(a,_consts[69]))=0
*(*int32)(unsafe.Add(a,_consts[69]))=128
*(*int32)(unsafe.Add(a,_consts[69]))=129
goto x
h:f5=m.G0
n=f5-384
m.G0=n
base.MemoryFill(m,n+8,int32(0),int32(376))
f6= *(*int32)(unsafe.Add(a,_consts[70]))
f7=m.T0[f6].(func(*base.Module,int32,int32,int32)int32)(m,8641994,12,1)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
*_i32(a,uint32(n)+368)=10387088
*_i32(a,uint32(n)+288)=23768808
*_i32(a,uint32(n)+12)=f7
ah=Fn11599(m,n+8)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
*_i32(a,uint32(ah)+292)=535
ga= *_i32(a,uint32(ah)+16)
*_i32(a,uint32(ah)+16)=ga|536870912
*(*int32)(unsafe.Add(a,_consts[71]))=ah
gb= *(*int32)(unsafe.Add(a,_consts[72]))
*_i32(a,uint32(n))=gb
Fn11598(m,ah,1,n)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
gd=Fn11936(m,9288907,15,1,1,l1)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
gf=Fn11936(m,9315435,16,2,1,l1)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
gh=Fn11936(m,9296331,13,1,1,l1)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
gj=Fn11936(m,9170333,12,2,1,l1)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
gl=Fn11936(m,9290165,14,4,1,l1)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
gn=Fn11936(m,9206948,17,8,1,l1)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
gq=Fn11936(m,9299067,14,16,1,l1)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
gs=Fn11936(m,9299239,14,32,1,l1)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
gu=Fn11936(m,9299203,14,64,1,l1)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
gw=Fn11936(m,9299262,14,128,1,l1)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
gy=Fn11936(m,9187510,17,256,1,l1)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
gA=Fn11936(m,9287536,17,512,1,l1)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
gC=Fn11936(m,9256109,12,1024,1,l1)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
gE=Fn11936(m,9297862,13,0,1,l1)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
gG=Fn11936(m,9261435,12,4294967295,1,l1)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
gI=27970192
base.MemoryCopy(m,gI,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[73]))=536
*(*int32)(unsafe.Add(a,_consts[74]))=96
cJ=0
*(*int32)(unsafe.Add(a,_consts[75]))=cJ
m.G0=n+384
goto Y
y: *(*int32)(unsafe.Add(a,_consts[76]))=27969992
*(*int32)(unsafe.Add(a,_consts[77]))=504
eu=1
*(*uint8)(unsafe.Add(a,_consts[45]))=uint8(eu)
if a1!=0{goto Z
}
e=31457280
aa: *(*int32)(unsafe.Add(a,_consts[68]))=e
ev=m.G0
h=ev-80
m.G0=h
a2=33
a3= -1
if y==0{z=a2
A=a3
goto k
}
ew=int32(*_u8(a,uint32(y)))
if ew==0{z=a2
A=a3
goto k
}
ex=Fn37990(m,y,8698454)
a=m.M
if ex==0{goto ab
}
ak=Fn14008(m,y)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
if ak== -1{goto ac
}
eB=Fn14069(m,ak,base.I64_extend_i32_u(e))
a=m.M
if eB<0{goto ad
}
eC=m.G0
aI=eC-16
m.G0=aI
a5=Fn14097(m,y,aI+12,28254700,28254704,1)
a=m.M
if a5== -1{goto ae
}
eD= *(*int32)(unsafe.Add(a,_consts[78]))
eE=Fn37760(m,a5,eD)
a=m.M
af:m.G0=aI+16
z=1
A=ak
k:if ai!=0{goto ag
}
bf=33
if z&bf==bf{goto ah
}
L=z
ai:if L&1327360!=0{goto l
}
bg=3
bh=L&bg
if bh==bg{goto l
}
if bh==0{goto l
}
if L&16==0{goto aj
}
l: *(*int32)(unsafe.Add(a,_consts[79]))=28
E= -1
e:if E== -1{goto ak
}
g=E
al:if A!= -1{goto am
}
an:m.G0=h+80
*(*int32)(unsafe.Add(a,_consts[80]))=g
Fn37799(m,g,27969988)
a=m.M
Z=0
*_i32(a,uint32(g)+32)=Z
aO= *(*int32)(unsafe.Add(a,_consts[68]))
bl=aO+ -64
*_i32(a,uint32(g)+48)=bl
*_i64(a,uint32(g)+36)=206158430208
bm=aO-16
*_i32(a,uint32(g)+56)=bm
*_i32(a,uint32(g)+44)=Z
*_i32(a,uint32(g)+60)=32
aq=g+bm
*_i32(a,uint32(aq))=Z
*_i32(a,uint32(g)+52)=Z
*_i32(a,uint32(g)+24)=128
*_i32(a,uint32(g)+28)=bl
*(*int32)(unsafe.Add(a,_consts[81]))=aO-80
*_i32(a,uint32(aq)+8)=Z
*_i32(a,uint32(aq)+12)=48
eS= *_i32(a,uint32(g)+48)
*_i32(a,uint32(aq)+4)=eS
goto z
Z:e=(a1+7)& -8
goto aa
ak: *_i32(a,uint32(h))=e
Fn13872(m,16,9474490,h)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ao: *_i64(a,uint32(h)+32)=ai
Fn13872(m,16,9012869,h+32)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ap:Fn13872(m,16,8870483,0)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ad:eK=Fn14042(m,ak)
a=m.M
eL=m.G0
aN=eL-16
m.G0=aN
bk=Fn14097(m,y,aN+12,28254700,28254704,1)
a=m.M
if bk== -1{goto aq
}
eM= *(*int32)(unsafe.Add(a,_consts[78]))
eN=Fn37760(m,bk,eM)
a=m.M
ar:m.G0=aN+16
Fn13872(m,16,9062597,0)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ac: *_i32(a,uint32(h)+64)=y
Fn13872(m,16,9059474,h- -64)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ab: *_i32(a,uint32(h)+48)=384
a4=Fn14064(m,8698454,335544320,h+48)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
if a4!= -1{z=1
A=a4
goto k
}
Fn13872(m,16,9060074,0)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ae: *(*int32)(unsafe.Add(a,_consts[79]))=44
goto af
ag:gQ=base.I64_rem_s(base.I64_extend_i32_u(e),ai)
if gQ!=0{goto ap
}
a6=z| -66846720
a7= -2
cL=ai
as:al=a6+67108864
a8=a7+1
cM=cL>>1
if cM!=0{a6=al
a7=a8
cL=cM
goto as
}
if 63<=uint32(a8){goto ao
}
a9=33
if al&a9==a9{goto at
}
K=al
au:if K&1327360!=0{goto m
}
ba=3
bb=K&ba
if bb==ba{goto m
}
if bb==0{goto m
}
if K&16==0{goto av
}
m: *(*int32)(unsafe.Add(a,_consts[79]))=28
C= -1
f:if C!= -1{g=C
goto al
}
*_i64(a,uint32(h)+24)=ai
*_i32(a,uint32(h)+16)=e
be=16
Fn13872(m,be,9451719,h+be)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
av:if e==0{goto aw
}
bc=e+24
if uint32(bc)<uint32(e){goto ax
}
B=Fn38022(m,bc)
a=m.M
if B==0{goto ay
}
*_i32(a,uint32(B)+16)=e
*_i64(a,uint32(B)+8)=0
*_i32(a,uint32(B)+4)=K
*_i32(a,uint32(B))=3
aJ=B+24
if K&32==0{goto az
}
if e==0{goto n
}
base.MemoryFill(m,aJ,int32(0),e)
n:C=aJ
goto f
at:K=al&-4|2
goto au
aw: *(*int32)(unsafe.Add(a,_consts[79]))=28
C= -1
goto f
ax: *(*int32)(unsafe.Add(a,_consts[79]))=48
C= -1
goto f
ay: *(*int32)(unsafe.Add(a,_consts[79]))=48
C= -1
goto f
az:am=e
an=aJ
aG=0
aA:X=Fn37739(m,A,an,am,aG)
a=m.M
if X<0{goto aB
}
if X==0{goto n
}
aK=am-X
bd=an+X
cN=aG+base.I64_extend_i32_u(X)
aC:if aK!=0{am=aK
an=bd
aG=cN
goto aA
}
goto n
aB:eF= *(*int32)(unsafe.Add(a,_consts[79]))
if eF==27{aK=am
bd=an
cN=aG
goto aC
}
Fn38023(m,B)
a=m.M
C= -1
goto f
aj:if e==0{goto aD
}
bi=e+24
if uint32(bi)<uint32(e){goto aE
}
D=Fn38022(m,bi)
a=m.M
if D==0{goto aF
}
*_i32(a,uint32(D)+16)=e
*_i64(a,uint32(D)+8)=0
*_i32(a,uint32(D)+4)=L
*_i32(a,uint32(D))=3
aL=D+24
if L&32==0{goto aG
}
if e==0{goto o
}
base.MemoryFill(m,aL,int32(0),e)
o:E=aL
goto e
ah:L=z&-4|2
goto ai
aD: *(*int32)(unsafe.Add(a,_consts[79]))=28
E= -1
goto e
aE: *(*int32)(unsafe.Add(a,_consts[79]))=48
E= -1
goto e
aF: *(*int32)(unsafe.Add(a,_consts[79]))=48
E= -1
goto e
aG:ao=e
ap=aL
aH=0
aH:Y=Fn37739(m,A,ap,ao,aH)
a=m.M
if Y<0{goto aI
}
if Y==0{goto o
}
aM=ao-Y
bj=ap+Y
cO=aH+base.I64_extend_i32_u(Y)
aJ:if aM!=0{ao=aM
ap=bj
aH=cO
goto aH
}
goto o
aI:eH= *(*int32)(unsafe.Add(a,_consts[79]))
if eH==27{aM=ao
bj=ap
cO=aH
goto aJ
}
Fn38023(m,D)
a=m.M
E= -1
goto e
am:eI=Fn14042(m,A)
a=m.M
goto an
aq: *(*int32)(unsafe.Add(a,_consts[79]))=44
goto ar
c: *_i32(a,uint32(f)+16)=0
*_i32(a,uint32(f)+12)=aP
*_i32(a,uint32(f)+8)=bp
*_i32(a,uint32(f)+4)=bo
*_i32(a,uint32(f))=bn
goto t
A:f=27969728
goto c
B:f=27969744
goto c
C:f=27969760
goto c
D:f=27969776
goto c
E:f=27969792
goto c
F:f=27969808
goto c
G:f=27969824
goto c
H:f=27969840
goto c
I:f=27969856
goto c
J:f=27969872
goto c
K:f=27969888
goto c
L:f=27969904
goto c
M:f=27969920
goto c
N:f=27969936
goto c
O:f=27969952
goto c
aK: *(*int32)(unsafe.Add(a,_consts[82]))=j
aQ= *(*int32)(unsafe.Add(a,_consts[5]))
if aQ==0{goto h
}
fl=m.G0
d=fl-8416
m.G0=d
cd=0
base.MemoryFill(m,d+16,cd,int32(4096))
*_i32(a,uint32(d)+12)=cd
ce=Fn37777(m,aQ,d+12)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
if 0<ce{goto aL
}
aM:m.G0=d+8416
goto h
aN:bs=ar+27969728
goto S
Q:fc=Fn37990(m,bq,fb)
a=m.M
if fc==0{goto aN
}
goto R
T:b=base.I32_wrap_i64(cP)
goto U
V:cb=ca
goto W
X:if at!=0{goto aO
}
aP:H=0
*_i64(a,uint32(i)+24)=H
cc=0
*_i32(a,uint32(i)+128)=cc
*_i64(a,uint32(i)+32)=H
*_i64(a,uint32(i)+48)=H
*_i64(a,uint32(i)+56)=H
*_i64(a,uint32(i)+64)=H
*_i64(a,uint32(i)+72)=H
fi=m.G0
aa=fi-16
m.G0=aa
*_i64(a,uint32(aa)+8)=H
cQ=1000000000
fj=Fn37745(m,cc,cQ,aa+8)
a=m.M
gT= *_i64(a,uint32(aa)+8)
gU=base.I64_div_u_s(gT,cQ)
m.G0=aa+16
*_u8(a,uint32(j)+48)=uint8(fd)
*_f64(a,uint32(j)+40)=gW
*_i64(a,uint32(j)+32)=gS
*_i64(a,uint32(j)+24)=gR
*_i32(a,uint32(j)+16)=c
*_i32(a,uint32(j)+12)=bs
*_i32(a,uint32(j)+8)=27970096
*_i32(a,uint32(j)+4)=i+136
*_i64(a,uint32(i)+88)=gU
Fn37799(m,i,27969988)
a=m.M
m.G0=as+16
goto aK
aO:base.MemoryFill(m,i,int32(0),at)
goto aP
aL:au=0
cf=ce
aQ:fn= *_i32(a,uint32(d)+12)
aR= *_i32(a,uint32(fn+au))
aS=aR+9
fo=Fn37997(m,aS)
a=m.M
cg=Fn37984(m,aS,46,fo+1)
a=m.M
if cg==0{a0=aR
goto u
}
fp=Fn37990(m,cg,9144063)
a=m.M
if fp!=0{a0=aR
goto u
}
*_i32(a,uint32(d)+8)=aS
*_i32(a,uint32(d)+4)=47
*_i32(a,uint32(d))=aQ
fq=Fn11088(m,d+16,4096,8607028,d)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
base.MemoryFill(m,d+4144,int32(0),int32(4096))
ch=d+16
fs=Fn37997(m,ch)
a=m.M
F=Fn37984(m,ch,47,fs+1)
a=m.M
if F==0{goto d
}
ft=int32(*_u8(a,uint32(F)+1))
if ft==0{goto d
}
av=d+4144
N=F+1
aT=4095
if(av^N)&3!=0{goto aR
}
if N&3==0{goto aS
}
ci=int32(*_u8(a,uint32(N)))
*_u8(a,uint32(d)+uint32(_consts[83]))=uint8(ci)
if ci==0{goto aT
}
cj=d+4145
ck=4094
aw=F+2
if aw&3==0{o=cj
l=aw
p=ck
ab=1
goto i
}
cl=int32(*_u8(a,uint32(aw)))
*_u8(a,uint32(d)+uint32(_consts[84]))=uint8(cl)
if cl==0{O=cj
P=aw
Q=ck
goto g
}
cm=d+4146
cn=3
co=4093
ax=F+cn
if ax&cn==0{o=cm
l=ax
p=co
ab=1
goto i
}
cp=int32(*_u8(a,uint32(ax)))
*_u8(a,uint32(d)+uint32(_consts[85]))=uint8(cp)
if cp==0{O=cm
P=ax
Q=co
goto g
}
cq=d+4147
cr=4092
ay=F+4
if ay&3==0{o=cq
l=ay
p=cr
ab=1
goto i
}
cs=int32(*_u8(a,uint32(ay)))
*_u8(a,uint32(d)+uint32(_consts[86]))=uint8(cs)
if cs==0{O=cq
P=ay
Q=cr
goto g
}
o=d+4148
l=F+5
p=4091
ab=1
i:if ab==0{aD=o
aE=l
goto p
}
fu=int32(*_u8(a,uint32(l)))
if fu==0{ac=o
ad=l
ae=p
goto q
}
if uint32(p)<4{ac=o
ad=l
ae=p
goto q
}
az=o
aA=l
aU=p
aU:aV= *_i32(a,uint32(aA))
ct= -2139062144
if(16843008-aV|aV)&ct!=ct{O=az
P=aA
Q=aU
goto g
}
*_i32(a,uint32(az))=aV
aW=4
cu=az+aW
cv=aA+aW
aX=aU-aW
if 3<uint32(aX){az=cu
aA=cv
aU=aX
goto aU
}
ac=cu
ad=cv
ae=aX
q:if ae==0{aD=ac
aE=ad
goto p
}
O=ac
P=ad
Q=ae
g:aB=O
aC=P
cw=Q
aV:cx=int32(*_u8(a,uint32(aC)))
*_u8(a,uint32(aB))=uint8(cx)
if cx==0{aD=aB
aE=aC
goto p
}
aY=1
cy=aB+aY
cz=aC+aY
cA=cw-aY
if cA!=0{aB=cy
aC=cz
cw=cA
goto aV
}
aD=cy
aE=cz
p:fv=0
*_u8(a,uint32(aD))=uint8(fv)
fw=Fn37997(m,aE)
a=m.M
cB=d+4144
fx=Fn37997(m,cB)
a=m.M
cC=Fn37984(m,cB,46,fx+1)
a=m.M
if cC==0{goto d
}
fy=0
*_u8(a,uint32(cC))=uint8(fy)
af=Fn37997(m,d+4144)
a=m.M
aF=28089048
fz=Fn14104(m,d+16,d+8256)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
if fz== -1{R=aF
goto j
}
ag=Fn37934(m,d+16,9137603)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
aZ= *_i32(a,uint32(d)+uint32(_consts[87]))
G=Fn38022(m,aZ)
a=m.M
*_i32(a,uint32(d)+uint32(_consts[88]))=G
if G==0{goto aW
}
fE=Fn37944(m,G,1,aZ,ag)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
if fE==0{goto aX
}
*_i32(a,uint32(d)+uint32(_consts[89]))=0
fI=Fn9432(m)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
*_i32(a,uint32(d)+uint32(_consts[90]))=fI
fK=Fn9440(m,d+8400,d+8252,G+aZ,d+8248)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
if fK==0{goto aY
}
fO= *_i32(a,uint32(d)+uint32(_consts[90]))
Fn9433(m,fO)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
Fn38023(m,G)
a=m.M
fQ=Fn37923(m,ag)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
R=d+8400
j:gV= *_i64(a,uint32(R))
*_i64(a,uint32(d)+uint32(_consts[91]))=gV
cR= *_i64(a,uint32(R)+8)
*_i64(a,uint32(d)+uint32(_consts[92]))=cR
if base.I32_wrap_i64(cR)&255==0{goto d
}
k=Fn11462(m,(af+28)&-8)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
*_i32(a,uint32(k)+16)=af
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
cD=k+20
if af!=0{goto aZ
}
a0:fT=0
*_u8(a,uint32(cD+af))=uint8(fT)
fU=Fn904(m,j,k,d+4128,0,1)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
cE= *_i32(a,uint32(k)+4)
if cE&64!=0{goto r
}
fW= *_i32(a,uint32(k))
cF=fW-1
*_i32(a,uint32(k))=cF
if cF!=0{goto r
}
if cE&128!=0{goto a1
}
Fn11415(m,k)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
r:fY=int32(*_u8(a,uint32(d)+uint32(_consts[93])))
if fY==0{goto d
}
cG= *_i32(a,uint32(d)+uint32(_consts[91]))
fZ= *_i32(a,uint32(cG))
cH=fZ-1
*_i32(a,uint32(cG))=cH
if cH!=0{goto d
}
f0= *_i32(a,uint32(d)+uint32(_consts[91]))
Fn13802(m,f0)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
d:f2= *_i32(a,uint32(d)+12)
f3= *_i32(a,uint32(f2+au))
a0=f3
u:Fn38023(m,a0)
a=m.M
cI=cf-1
if cI!=0{au=au+4
cf=cI
goto aQ
}
f4= *_i32(a,uint32(d)+12)
Fn38023(m,f4)
a=m.M
goto aM
aR:ac=av
ad=N
ae=aT
goto q
aS:o=av
l=N
p=aT
ab=1
goto i
aT:O=av
P=N
Q=aT
goto g
aW:fC=Fn37923(m,ag)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
R=aF
goto j
aX:fG=Fn37923(m,ag)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
Fn38023(m,G)
a=m.M
R=aF
goto j
aY:fM=Fn37923(m,ag)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
Fn38023(m,G)
a=m.M
R=aF
goto j
aZ:base.MemoryCopy(m,cD,d+4144,af)
goto a0
a1:Fn38023(m,k)
a=m.M
goto r
}
func Fn959(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var al,am,an,b,f,g,p,ao,B,ap,C,aq,ar,as,at,D int32
var au,av,aw,E,ax,ay,az,aA,j,aB,aC,F,aD,G,aE,aF int32
var k,aG,aH,aI,q,aJ,aK,r,H,l,I,J,K,s,t,L int32
var aL,N,aM,O,u,P,v,aN,aO,Q,R,S,w,x,T,aP int32
var U,aQ,V,y,W,z,aR,A,X,Y,aS,Z,aT,aU,aV,aW int32
var aX,c,d,aY,aZ,a0,n,e,aa,a1,ab,o,a2,ac,ad,a3 int32
var ae,a4,a5,a6,a7,af,a8,ag,h,a9,ah,ai,ba,bb,bc,bd int32
var i,be,aj,ak,bf,bg,bh,bi,bj int32
var bk,bl,bm,bn,bo,bp,bq,br,bs,bt int64
_,_,_,_=aZ,a6,bc,bh
al=m.G0
am=m.G4
if al-am<65536{goto i
}
an=m.G0
b=an-144
m.G0=b
if l1==0{goto j
}
f=int32(*_u16(a,uint32(l1)))
if uint32(f)<=507{goto k
}
g=521
switch f-508{case 0,1:goto l
case 2,3,4,5,6,7,9,10,11,12,13,18,19,20,21,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41:goto a
case 8:goto m
case 14:c=256
d=g
goto c
case 15:goto n
case 16:goto o
case 17:goto p
case 22:goto q
case 23:goto r
case 42:goto s
default:}
switch f-774{case 0:goto t
default:case 2:goto u
}
a:aY= *(*int32)(unsafe.Add(a,_consts[94]))
aZ=Fn11547(m,l0,aY)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
n=int32(*_u16(a,uint32(l1)))
e= *_i32(a,uint32(l0))
aa=4
*_i32(a,uint32(e)+40)=aa
*_i64(a,uint32(e)+32)=base.I64_extend_i32_u(n)
a1=int32(*_u16(a,uint32(l1)))
if a1&65534==64{goto v
}
ab=aa
w:bq=int64(*_u32(a,uint32(l1+ab)))
*_i32(a,uint32(e)+72)=4
*_i64(a,uint32(e)+64)=bq
o=Fn13254(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
*_i32(a,uint32(e)+88)=775
*_i32(a,uint32(e)+80)=o
if uint32((n-68)&65535)<=5{goto x
}
bt=int64(*_u16(a,uint32(l1)+2))
*_i32(a,uint32(e)+56)=4
*_i64(a,uint32(e)+48)=bt
y:Fn963(m,o,l1,l2)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
d:m.G0=b+144
return
i:base.Wasm_trap_unreachable()
for{}
j: *_i32(a,uint32(l0)+8)=1
goto d
c: *_u16(a,uint32(l1)+2)=uint16(c)
*_u16(a,uint32(l1))=uint16(d)
goto a
n:c=257
d=g
goto c
l:bp= *_i64(a,uint32(l2))
if bp<120{goto a
}
A= *_i32(a,uint32(l1)+4)
if f&65535==508{goto z
}
X=27970352
A:Y= *_i32(a,uint32(X))
*_i32(a,uint32(b)+128)=Y
aS= *_i32(a,uint32(Y)+4)
if aS&64!=0{goto B
}
Z=262
C: *_i32(a,uint32(b)+136)=Z
aT= *_i32(a,uint32(l1)+8)
Fn959(m,b+80,aT,l2)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
*_i32(a,uint32(b)+64)=b+128
Fn961(m,b+112,2048,0,A,1,b- -64)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
*_i32(a,uint32(b)+48)=b+80
Fn961(m,b+96,128,0,A,1,b+48)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
*_i32(a,uint32(b)+36)=b+96
*_i32(a,uint32(b)+32)=b+112
Fn961(m,l0,516,0,A,2,b+32)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
goto d
m:bo= *_i64(a,uint32(l2))
if 119<bo{goto a
}
k= *_i32(a,uint32(l1)+8)
aG=int32(*_u16(a,uint32(k)))
if aG!=64{goto a
}
aH=int32(*_u16(a,uint32(k)+2))
if aH!=0{goto a
}
aI=int32(*_u8(a,uint32(k)+16))
if aI!=6{goto a
}
q= *_i32(a,uint32(l1)+12)
aJ=int32(*_u16(a,uint32(q)))
if aJ!=128{goto a
}
aK= *_i32(a,uint32(q)+8)
if aK!=1{goto a
}
r= *_i32(a,uint32(q)+12)
H=int32(*_u16(a,uint32(r)))
if H==258{goto a
}
if H==549{goto a
}
l= *_i32(a,uint32(k)+8)
I= *_i32(a,uint32(l)+16)
if I==5{goto D
}
Q=I
E:if Q!=4{goto a
}
R=l+20
S=8498201
if R==S{goto F
}
w=R
x=S
T=4
G:aP=int32(*_u8(a,uint32(w)))
U=int32(*_u8(a,uint32(aP)+uint32(_consts[95])))
aQ=int32(*_u8(a,uint32(x)))
V=int32(*_u8(a,uint32(aQ)+uint32(_consts[95])))
if U==V{goto H
}
z=U-V
f:if z!=0{goto a
}
Fn962(m,l0,509,r,l2)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
goto d
I:c=14
d=261
goto c
J:bn= *_i64(a,uint32(l2))
if 69<bn{goto a
}
au= *_i32(a,uint32(l1)+8)
Fn959(m,b+128,au,l2)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
aw=int32(*_u16(a,uint32(l1)))
if aw&65534==64{goto K
}
E=4
L:ax= *_i32(a,uint32(l1+E))
ay= *_i32(a,uint32(l1)+8)
az=int32(*_u16(a,uint32(ay)+2))
*_i32(a,uint32(b)+16)=b+128
Fn961(m,b+112,2048,az,ax,1,b+16)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
j= *(*int32)(unsafe.Add(a,_consts[96]))
*_i32(a,uint32(b)+96)=j
aB=int32(*_u8(a,uint32(j)+4))
if aB&64!=0{goto M
}
aC= *_i32(a,uint32(j))
*_i32(a,uint32(j))=aC+1
F=262
N: *_i32(a,uint32(b)+104)=F
aD=int32(*_u16(a,uint32(l1)))
if aD&65534==64{goto O
}
G=4
P:aE= *_i32(a,uint32(l1+G))
*_i32(a,uint32(b)+4)=b+96
*_i32(a,uint32(b))=b+112
Fn961(m,l0,517,0,aE,2,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
goto d
r:c=260
d=520
goto c
t:bl= *_i64(a,uint32(l2))
if 69<bl{goto a
}
as= *_i32(a,uint32(l1)+12)
Fn959(m,l0,as,l2)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
bm=int64(*_u16(a,uint32(l1)+2))
D= *_i32(a,uint32(l0))
*_i32(a,uint32(D)+56)=4
*_i64(a,uint32(D)+48)=bm
goto d
u:bk= *_i64(a,uint32(l2))
if 79<bk{goto a
}
C= *_i32(a,uint32(l1)+8)
aq=int32(*_u16(a,uint32(l1)+2))
*_u16(a,uint32(C)+2)=uint16(aq)
Fn959(m,l0,C,l2)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
goto d
Q:c=262
d=269
goto c
R:c=261
d=269
goto c
S:c=260
d=269
goto c
s:c=261
d=g
goto c
q:c=260
d=g
goto c
o:c=259
d=g
goto c
p:c=258
d=g
goto c
T:if f!=64{goto a
}
p= *_i32(a,uint32(l1)+8)
ao= *_i32(a,uint32(l1)+12)
B= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+8)=B
*_i32(a,uint32(l0)+4)=ao
*_i32(a,uint32(l0))=p
if B&65280==0{goto d
}
ap= *_i32(a,uint32(p))
*_i32(a,uint32(p))=ap+1
goto d
k:switch f-259{case 0:goto R
case 1:goto Q
case 2,4,5,7,8,9,10,11,12,13,14,15:goto a
case 3:goto I
case 6:goto S
case 16:goto J
default:goto T
}
b:return
K:E=20
goto L
M:F=6
goto N
O:G=20
goto P
D:J=l+20
K=8926617
if J==K{goto U
}
s=J
t=K
L=5
V:aL=int32(*_u8(a,uint32(s)))
N=int32(*_u8(a,uint32(aL)+uint32(_consts[95])))
aM=int32(*_u8(a,uint32(t)))
O=int32(*_u8(a,uint32(aM)+uint32(_consts[95])))
if N==O{goto W
}
v=N-O
g:if v==0{goto X
}
aO= *_i32(a,uint32(l)+16)
Q=aO
goto E
U:v=0
goto g
Y:v=0
goto g
W:u=1
P=L-u
if P!=0{s=s+u
t=t+u
L=P
goto V
}
goto Y
X:Fn962(m,l0,508,r,l2)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
goto d
F:z=0
goto f
Z:z=0
goto f
H:y=1
W=T-y
if W!=0{w=w+y
x=x+y
T=W
goto G
}
goto Z
z:X=27970348
goto A
B:Z=6
goto C
v:ab=20
goto w
x:ac= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(e)+56)=4
if n==71{goto aa
}
ad=ac
ab: *_i64(a,uint32(e)+48)=base.I64_extend_i32_u(ad)
a3= *(*int32)(unsafe.Add(a,_consts[97]))
br=int64(*_u32(a,uint32(l1)+8))
*_i32(a,uint32(b)+136)=4
*_i64(a,uint32(b)+128)=br
ae= *_i32(a,uint32(l0))
a4= *_i32(a,uint32(ae)+20)
a5= *_i32(a,uint32(a4)+24)
a6=m.T0[a5].(func(*base.Module,int32,int32,int32,int32)int32)(m,ae,a3,b+128,0)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
switch n-69{case 0,3:goto ac
default:}
h= *_i32(a,uint32(l1)+20)
if h==0{goto ad
}
*_i32(a,uint32(b)+128)=h
a9= *_i32(a,uint32(h)+4)
ah=a9&64
if ah!=0{goto ae
}
ai=262
af: *_i32(a,uint32(b)+136)=ai
if ah!=0{goto e
}
ba= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ba+1
e:bb= *(*int32)(unsafe.Add(a,_consts[98]))
bc=Fn13285(m,o,bb,b+128)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
ag:i= *_i32(a,uint32(l1)+16)
if i!=0{goto ah
}
*_i32(a,uint32(b)+136)=1
h:bg= *(*int32)(unsafe.Add(a,_consts[99]))
bh=Fn13285(m,o,bg,b+128)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
goto y
aa:ad=ac& -8193
goto ab
ad: *_i32(a,uint32(b)+136)=1
goto e
ai: *_i32(a,uint32(b)+136)=0
goto ag
ac:bs= *_i64(a,uint32(l2))
if 109<bs{goto ai
}
af= *(*int32)(unsafe.Add(a,_consts[100]))
*_i32(a,uint32(b)+128)=af
a8= *_i32(a,uint32(af)+4)
if a8&64!=0{goto aj
}
ag=262
ak: *_i32(a,uint32(b)+136)=ag
goto e
aj:ag=6
goto ak
ae:ai=6
goto af
ah: *_i32(a,uint32(b)+128)=i
be= *_i32(a,uint32(i)+4)
aj=be&64
if aj!=0{goto al
}
ak=262
am: *_i32(a,uint32(b)+136)=ak
if aj!=0{goto h
}
bf= *_i32(a,uint32(i))
*_i32(a,uint32(i))=bf+1
goto h
al:ak=6
goto am
}
func Fn962(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var d,a,e,f,c,g,h int32
d=m.G0
a=d-32
m.G0=a
Fn959(m,a+16,l2,l3)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
f=int32(*(*uint16)(unsafe.Add(b,uint32(l2))))
if f&65534==64{goto b
}
c=4
c:g= *(*int32)(unsafe.Add(b,uint32(l2+c)))
*(*int32)(unsafe.Add(b,uint32(a)))=a+16
Fn961(m,l0,l1,0,g,1,a)
b=m.M
h=m.ExcPending
if h==0{m.G0=a+32
return
}
a:return
b:c=20
goto c
}
func Fn963(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var cw,cx,cy,d,h,aJ,aK,aL,aM,aN,cz,aO,x,aP,y,z int32
var aQ,cA,c,A,e,aR,g,cB,aS,cC,aT,cD,cE,cF,cG,cH int32
var cI,cJ,cK,cL,cM,cN,aU,cO,aV,cP,aW,cQ,aX,cR,aY,cS int32
var aZ,cT,cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7 int32
var c8,c9,da,db,dc,dd,de,df,dg,dh,di,dj,dk,dl,dm,dn int32
var do,dp,dq,dr,ds,dt,du,dv,dw,dx,dy,dz,dA,dB,dC,dD int32
var dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT int32
var dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4,d5,d6,d7,d8,d9 int32
var ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,ek,el,em,f,b,B int32
var en,eo,a0,o,n,a1,ep,l,a2,a3,a4,a5,a6,a7,eq,er int32
var es,a8,et,eu,ev,ew,ex,a9,ey,ez,ba,p,eA,eB,bb,eC int32
var eD,eE,C,eF,eG,eH,eI,eJ,eK,eL,bc,eM,eN,D,bd,be int32
var E,F,eO,bf,s,eP,u,bg,eQ,t,bh,eR,bi,eS,eT,bj int32
var q,bk,j,i,bl,bm,G,H,bn,eU,bo,eV,bp,I,bq,J int32
var eW,K,br,L,N,bs,eX,bt,eY,bu,O,bv,P,eZ,Q,bw int32
var R,S,bx,e0,by,e1,bz,T,bA,U,e2,V,bB,W,X,bC int32
var e3,bD,e4,bE,Y,bF,Z,bG,bH,aa,ab,bI,e5,bJ,e6,bK int32
var ac,bL,ad,e7,v,bM,ae,af,bN,e8,bO,e9,bP,ag,bQ,ah int32
var fa,ai,bR,aj,ak,bS,fb,bT,fc,bU,al,bV,am,fd,an,bW int32
var ao,ap,bX,fe,bY,ff,bZ,aq,b0,ar,fg,as,b1,at,au,b2 int32
var fh,b3,fi,b4,av,b5,aw,b6,b7,ax,ay,b8,fj,b9,fk,ca int32
var az,cb,aA,cc,cd,aB,aC,ce,fl,cf,fm,cg,aD,ch,aE,fn int32
var w,ci,aF,aG,cj,fo,ck,fp,cl,aH,cm,aI,k,cn,fq,co int32
var fr,cp,fs,ft,fu,fv,cq,fw,fx,fy,fz,cr,fA,fB,cs,fC int32
var fD,ct,fE,fF,fG,fH,fI,fJ,cu,fK,fL,fM int32
var fN,r,fO,fP,fQ,cv int64
_,_,_,_=cA,fG,fI,fL
cw=m.G0
cx=m.G4
if cw-cx<65536{goto R
}
cy=m.G0
d=cy-144
m.G0=d
h=int32(*_u16(a,uint32(l1)))
aJ=h&128
aK=5
aL=h-68
if uint32(aL&65535)<=uint32(aK){goto S
}
if aJ!=0{goto T
}
aO=8
x=int32(uint32(h)>>(uint(aO)%32))
aP=aO
U:if x==0{goto t
}
y=aP
z=x
u:aQ=68
cA=base.B2i32(h!=1536)
c=0
A=l1+y
V:e= *_i32(a,uint32(A))
aR=0
if aJ==aR{goto W
}
B=aR
X:if h!=132{goto v
}
if e==0{goto d
}
en=int32(*_u16(a,uint32(e)))
if en!=132{goto v
}
Fn963(m,l0,e,l2)
a=m.M
eo=m.ExcPending
if eo!=0{goto c
}
d:cu=c+1
if z!=cu{c=cu
A=A+4
goto V
}
if 5<uint32(aL&65535){goto t
}
cv= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(l2)+8)=cv+1
*_i32(a,uint32(d)+136)=4
*_i64(a,uint32(d)+128)=cv
fK= *(*int32)(unsafe.Add(a,_consts[101]))
fL=Fn13285(m,l0,fK,d+128)
a=m.M
fM=m.ExcPending
if fM!=0{goto c
}
t:m.G0=d+144
return
R:base.Wasm_trap_unreachable()
for{}
S:aM=24
if h!=71{y=aM
z=aK
goto u
}
fN= *_i64(a,uint32(l2))
if 84<fN{goto Y
}
aN=4
Z:y=aM
z=aN
goto u
Y:aN=5
goto Z
T:cz= *_i32(a,uint32(l1)+8)
x=cz
aP=12
goto U
W:g=0
if h<=1023{goto aa
}
switch h-1024{case 0:goto ab
case 1:goto ac
case 2:goto ad
case 3:goto ae
default:}
switch h-2048{case 0,1:goto w
case 2:goto af
default:}
if h!=1536{f=g
goto b
}
switch c{case 0:goto ag
case 1:goto ah
case 2:goto ai
case 3:goto aj
case 4:goto ak
case 5:goto al
default:f=g
}
b:b=f
a:B=b
goto X
al:em= *(*int32)(unsafe.Add(a,_consts[102]))
f=em
goto b
ak:el= *(*int32)(unsafe.Add(a,_consts[99]))
b=el
goto a
aj:ek= *(*int32)(unsafe.Add(a,_consts[103]))
b=ek
goto a
ai:ej= *(*int32)(unsafe.Add(a,_consts[104]))
b=ej
goto a
ah:ei= *(*int32)(unsafe.Add(a,_consts[98]))
b=ei
goto a
ag:eh= *(*int32)(unsafe.Add(a,_consts[105]))
b=eh
goto a
ad:switch c{case 0:goto am
case 1:goto an
case 2:goto ao
case 3:goto ap
default:f=g
goto b
}
ac:switch c{case 0:goto aq
case 1:goto ar
case 2:goto as
case 3:goto at
default:f=g
goto b
}
ab:switch c{case 0:goto au
case 1:goto av
case 2:goto aw
case 3:goto ax
default:f=g
goto b
}
ay:switch c{case 0:goto az
case 1:goto aA
case 2:goto aB
default:f=g
goto b
}
aC:switch c{case 0:goto aD
case 1:goto aE
case 2:goto aF
default:f=g
goto b
}
aG:switch c{case 0:goto aH
case 1:goto aI
case 2:goto aJ
default:f=g
goto b
}
aK:switch c{case 0:goto aL
case 1:goto aM
case 2:goto aN
default:f=g
goto b
}
aO:switch c{case 0:goto aP
case 1:goto aQ
case 2:goto aR
default:f=g
goto b
}
aS:switch c{case 0:goto aT
case 1:goto aU
default:f=g
goto b
}
aV:switch c{case 0:goto aW
case 1:goto aX
default:f=g
goto b
}
aY:switch c{case 0:goto aZ
case 1:goto a0
default:f=g
goto b
}
a1:switch c{case 0:goto a2
case 1:goto a3
default:f=g
goto b
}
a4:switch c{case 0:goto a5
case 1:goto a6
default:f=g
goto b
}
a7:switch c{case 0:goto a8
case 1:goto a9
default:f=g
goto b
}
ba:switch c{case 0:goto bb
case 1:goto bc
default:f=g
goto b
}
bd:switch c{case 0:goto be
case 1:goto bf
default:f=g
goto b
}
bg:switch c{case 0:goto bh
case 1:goto bi
default:f=g
goto b
}
bj:switch c{case 0:goto bk
case 1:goto bl
case 2:goto bm
default:f=g
goto b
}
bn:switch c{case 0:goto bo
case 1:goto bp
case 2:goto bq
default:f=g
goto b
}
ae:switch c{case 0:goto br
case 1:goto bs
case 2:goto bt
case 3:goto bu
default:f=g
goto b
}
bv:switch c{case 0:goto bw
case 1:goto bx
default:f=g
goto b
}
by:switch c{case 0:goto bz
case 1:goto bA
default:f=g
goto b
}
bB:switch c{case 0:goto bC
case 1:goto bD
default:f=g
goto b
}
bE:switch c{case 0:goto bF
case 1:goto bG
default:f=g
goto b
}
bH:switch c{case 0:goto bI
case 1:goto bJ
default:f=g
goto b
}
bK:switch c{case 0:goto bL
case 1:goto bM
default:f=g
goto b
}
bN:switch c{case 0:goto bO
case 1:goto bP
default:f=g
goto b
}
bQ:switch c{case 0:goto bR
case 1:goto bS
default:f=g
goto b
}
bT:switch c{case 0:goto bU
case 1:goto bV
default:f=g
goto b
}
bW:switch c{case 0:goto bX
case 1:goto bY
default:f=g
goto b
}
bZ:switch c{case 0:goto b0
case 1:goto b1
default:f=g
goto b
}
b2:switch c{case 0:goto b3
case 1:goto b4
default:f=g
goto b
}
b5:switch c{case 0:goto b6
case 1:goto b7
default:f=g
goto b
}
b8:switch c{case 0:goto b9
case 1:goto ca
default:f=g
goto b
}
cb:switch c{case 0:goto cc
case 1:goto cd
case 2:goto ce
default:f=g
goto b
}
cf:cS= *(*int32)(unsafe.Add(a,_consts[96]))
if c!=0{goto cg
}
aZ=cS
ch:b=aZ
goto a
ci:cR= *(*int32)(unsafe.Add(a,_consts[106]))
if c!=0{goto cj
}
aY=cR
ck:b=aY
goto a
cl:cQ= *(*int32)(unsafe.Add(a,_consts[107]))
if c!=0{goto cm
}
aX=cQ
cn:b=aX
goto a
co:cP= *(*int32)(unsafe.Add(a,_consts[108]))
if c!=0{goto cp
}
aW=cP
cq:b=aW
goto a
cr:cO= *(*int32)(unsafe.Add(a,_consts[109]))
if c!=0{goto cs
}
aV=cO
ct:b=aV
goto a
cu:cN= *(*int32)(unsafe.Add(a,_consts[110]))
if c!=0{goto cv
}
aU=cN
cw:b=aU
goto a
cx:switch c{case 0:goto cy
case 1:goto cz
case 2:goto cA
case 3:goto cB
case 4:goto cC
default:f=g
goto b
}
cD:switch c{case 0:goto cE
case 1:goto cF
case 2:goto cG
case 3:goto cH
case 4:goto cI
default:f=g
goto b
}
af:cC= *(*int32)(unsafe.Add(a,_consts[105]))
if c!=0{goto cJ
}
aT=cC
cK:b=aT
goto a
w:cB= *(*int32)(unsafe.Add(a,_consts[98]))
if c!=0{goto cL
}
aS=cB
cM:b=aS
goto a
aa:switch h-68{case 0,1,2,4,5:goto cD
case 3:goto cx
default:f=g
goto b
case 188,189,211:goto w
case 190,193,195,198,199,200,201,206,210,214,215,219,440,441:goto cu
case 196,202,203,204,205,208,209,212:goto cr
case 207:goto cf
case 213:goto co
case 216:goto cl
case 217,218:goto ci
case 444:goto b8
case 445,446:goto b5
case 447:goto b2
case 448:goto bZ
case 449:goto bW
case 450,451,452:goto bT
case 453:goto bQ
case 458,461:goto bN
case 459,478:goto bK
case 460:goto bH
case 464:goto bE
case 465,467,468,469,479:goto bB
case 466:goto by
case 470:goto bv
case 471:goto bg
case 472:goto bd
case 473:goto ba
case 474:goto a7
case 475:goto a4
case 476:goto a1
case 477:goto aY
case 480:goto aV
case 481:goto aS
case 700,701:goto aO
case 702:goto aK
case 703:goto aG
case 704:goto aC
case 705:goto ay
case 706:goto bn
case 707:goto bj
case 708:goto cb
}
cL:aS=0
goto cM
cJ:aT=0
goto cK
cI:cH= *(*int32)(unsafe.Add(a,_consts[103]))
b=cH
goto a
cH:cG= *(*int32)(unsafe.Add(a,_consts[111]))
b=cG
goto a
cG:cF= *(*int32)(unsafe.Add(a,_consts[112]))
b=cF
goto a
cF:cE= *(*int32)(unsafe.Add(a,_consts[113]))
b=cE
goto a
cE:cD= *(*int32)(unsafe.Add(a,_consts[114]))
b=cD
goto a
cC:cM= *(*int32)(unsafe.Add(a,_consts[105]))
b=cM
goto a
cB:cL= *(*int32)(unsafe.Add(a,_consts[103]))
b=cL
goto a
cA:cK= *(*int32)(unsafe.Add(a,_consts[112]))
b=cK
goto a
cz:cJ= *(*int32)(unsafe.Add(a,_consts[115]))
b=cJ
goto a
cy:cI= *(*int32)(unsafe.Add(a,_consts[116]))
b=cI
goto a
cv:aU=0
goto cw
cs:aV=0
goto ct
cp:aW=0
goto cq
cm:aX=0
goto cn
cj:aY=0
goto ck
cg:aZ=0
goto ch
ce:cV= *(*int32)(unsafe.Add(a,_consts[105]))
b=cV
goto a
cd:cU= *(*int32)(unsafe.Add(a,_consts[103]))
b=cU
goto a
cc:cT= *(*int32)(unsafe.Add(a,_consts[117]))
b=cT
goto a
ca:cX= *(*int32)(unsafe.Add(a,_consts[118]))
b=cX
goto a
b9:cW= *(*int32)(unsafe.Add(a,_consts[110]))
b=cW
goto a
b7:cZ= *(*int32)(unsafe.Add(a,_consts[119]))
b=cZ
goto a
b6:cY= *(*int32)(unsafe.Add(a,_consts[110]))
b=cY
goto a
b4:c1= *(*int32)(unsafe.Add(a,_consts[119]))
b=c1
goto a
b3:c0= *(*int32)(unsafe.Add(a,_consts[96]))
b=c0
goto a
b1:c3= *(*int32)(unsafe.Add(a,_consts[120]))
b=c3
goto a
b0:c2= *(*int32)(unsafe.Add(a,_consts[110]))
b=c2
goto a
bY:c5= *(*int32)(unsafe.Add(a,_consts[117]))
b=c5
goto a
bX:c4= *(*int32)(unsafe.Add(a,_consts[96]))
b=c4
goto a
bV:c7= *(*int32)(unsafe.Add(a,_consts[110]))
b=c7
goto a
bU:c6= *(*int32)(unsafe.Add(a,_consts[109]))
b=c6
goto a
bS:c9= *(*int32)(unsafe.Add(a,_consts[121]))
b=c9
goto a
bR:c8= *(*int32)(unsafe.Add(a,_consts[122]))
b=c8
goto a
bP:db= *(*int32)(unsafe.Add(a,_consts[123]))
b=db
goto a
bO:da= *(*int32)(unsafe.Add(a,_consts[124]))
b=da
goto a
bM:dd= *(*int32)(unsafe.Add(a,_consts[120]))
b=dd
goto a
bL:dc= *(*int32)(unsafe.Add(a,_consts[96]))
b=dc
goto a
bJ:df= *(*int32)(unsafe.Add(a,_consts[96]))
b=df
goto a
bI:de= *(*int32)(unsafe.Add(a,_consts[110]))
b=de
goto a
bG:dh= *(*int32)(unsafe.Add(a,_consts[104]))
b=dh
goto a
bF:dg= *(*int32)(unsafe.Add(a,_consts[109]))
b=dg
goto a
bD:dj= *(*int32)(unsafe.Add(a,_consts[112]))
b=dj
goto a
bC:di= *(*int32)(unsafe.Add(a,_consts[125]))
b=di
goto a
bA:dl= *(*int32)(unsafe.Add(a,_consts[125]))
b=dl
goto a
bz:dk= *(*int32)(unsafe.Add(a,_consts[112]))
b=dk
goto a
bx:dn= *(*int32)(unsafe.Add(a,_consts[112]))
b=dn
goto a
bw:dm= *(*int32)(unsafe.Add(a,_consts[126]))
b=dm
goto a
bu:dr= *(*int32)(unsafe.Add(a,_consts[102]))
b=dr
goto a
bt:dq= *(*int32)(unsafe.Add(a,_consts[99]))
b=dq
goto a
bs:dp= *(*int32)(unsafe.Add(a,_consts[104]))
b=dp
goto a
br:do= *(*int32)(unsafe.Add(a,_consts[98]))
b=do
goto a
bq:du= *(*int32)(unsafe.Add(a,_consts[103]))
b=du
goto a
bp:dt= *(*int32)(unsafe.Add(a,_consts[127]))
b=dt
goto a
bo:ds= *(*int32)(unsafe.Add(a,_consts[105]))
b=ds
goto a
bm:dx= *(*int32)(unsafe.Add(a,_consts[99]))
b=dx
goto a
bl:dw= *(*int32)(unsafe.Add(a,_consts[124]))
b=dw
goto a
bk:dv= *(*int32)(unsafe.Add(a,_consts[98]))
b=dv
goto a
bi:dz= *(*int32)(unsafe.Add(a,_consts[128]))
b=dz
goto a
bh:dy= *(*int32)(unsafe.Add(a,_consts[129]))
b=dy
goto a
bf:dB= *(*int32)(unsafe.Add(a,_consts[130]))
b=dB
goto a
be:dA= *(*int32)(unsafe.Add(a,_consts[131]))
b=dA
goto a
bc:dD= *(*int32)(unsafe.Add(a,_consts[131]))
b=dD
goto a
bb:dC= *(*int32)(unsafe.Add(a,_consts[96]))
b=dC
goto a
a9:dF= *(*int32)(unsafe.Add(a,_consts[112]))
b=dF
goto a
a8:dE= *(*int32)(unsafe.Add(a,_consts[98]))
b=dE
goto a
a6:dH= *(*int32)(unsafe.Add(a,_consts[132]))
b=dH
goto a
a5:dG= *(*int32)(unsafe.Add(a,_consts[98]))
b=dG
goto a
a3:dJ= *(*int32)(unsafe.Add(a,_consts[132]))
b=dJ
goto a
a2:dI= *(*int32)(unsafe.Add(a,_consts[131]))
b=dI
goto a
a0:dL= *(*int32)(unsafe.Add(a,_consts[113]))
b=dL
goto a
aZ:dK= *(*int32)(unsafe.Add(a,_consts[133]))
b=dK
goto a
aX:dN= *(*int32)(unsafe.Add(a,_consts[110]))
b=dN
goto a
aW:dM= *(*int32)(unsafe.Add(a,_consts[125]))
b=dM
goto a
aU:dP= *(*int32)(unsafe.Add(a,_consts[110]))
b=dP
goto a
aT:dO= *(*int32)(unsafe.Add(a,_consts[98]))
b=dO
goto a
aR:dS= *(*int32)(unsafe.Add(a,_consts[120]))
b=dS
goto a
aQ:dR= *(*int32)(unsafe.Add(a,_consts[131]))
b=dR
goto a
aP:dQ= *(*int32)(unsafe.Add(a,_consts[110]))
b=dQ
goto a
aN:dV= *(*int32)(unsafe.Add(a,_consts[120]))
b=dV
goto a
aM:dU= *(*int32)(unsafe.Add(a,_consts[131]))
b=dU
goto a
aL:dT= *(*int32)(unsafe.Add(a,_consts[96]))
b=dT
goto a
aJ:dY= *(*int32)(unsafe.Add(a,_consts[134]))
b=dY
goto a
aI:dX= *(*int32)(unsafe.Add(a,_consts[135]))
b=dX
goto a
aH:dW= *(*int32)(unsafe.Add(a,_consts[125]))
b=dW
goto a
aF:d1= *(*int32)(unsafe.Add(a,_consts[136]))
b=d1
goto a
aE:d0= *(*int32)(unsafe.Add(a,_consts[137]))
b=d0
goto a
aD:dZ= *(*int32)(unsafe.Add(a,_consts[138]))
b=dZ
goto a
aB:d4= *(*int32)(unsafe.Add(a,_consts[112]))
b=d4
goto a
aA:d3= *(*int32)(unsafe.Add(a,_consts[109]))
b=d3
goto a
az:d2= *(*int32)(unsafe.Add(a,_consts[96]))
b=d2
goto a
ax:d8= *(*int32)(unsafe.Add(a,_consts[112]))
b=d8
goto a
aw:d7= *(*int32)(unsafe.Add(a,_consts[139]))
b=d7
goto a
av:d6= *(*int32)(unsafe.Add(a,_consts[125]))
b=d6
goto a
au:d5= *(*int32)(unsafe.Add(a,_consts[140]))
b=d5
goto a
at:ec= *(*int32)(unsafe.Add(a,_consts[112]))
b=ec
goto a
as:eb= *(*int32)(unsafe.Add(a,_consts[123]))
b=eb
goto a
ar:ea= *(*int32)(unsafe.Add(a,_consts[124]))
b=ea
goto a
aq:d9= *(*int32)(unsafe.Add(a,_consts[110]))
b=d9
goto a
ap:eg= *(*int32)(unsafe.Add(a,_consts[103]))
b=eg
goto a
ao:ef= *(*int32)(unsafe.Add(a,_consts[99]))
b=ef
goto a
an:ee= *(*int32)(unsafe.Add(a,_consts[110]))
b=ee
goto a
am:ed= *(*int32)(unsafe.Add(a,_consts[98]))
b=ed
goto a
v:r= *_i64(a,uint32(l2))
if 79<r{goto x
}
switch h-aQ{case 0,1,2,4:goto cN
case 3:goto cO
default:}
if h==774{goto cP
}
if h!=1536{goto x
}
if uint32(c)<=2{goto n
}
goto d
c:return
i:if e==0{goto e
}
a1=int32(*_u16(a,uint32(e)))
if a1!=1{goto cQ
}
a7=int32(*_u16(a,uint32(e)+2))
if a7&256==0{goto e
}
eq=a7&65279
*_u16(a,uint32(e)+2)=uint16(eq)
Fn959(m,d+128,e,l2)
a=m.M
er=m.ExcPending
if er!=0{goto c
}
es=int32(*_u16(a,uint32(e)))
if es&65534==64{goto cR
}
a8=4
cS:et= *_i32(a,uint32(e+a8))
*_i32(a,uint32(d)+96)=d+128
Fn961(m,d+112,2050,0,et,1,d+96)
a=m.M
eu=m.ExcPending
if eu!=0{goto c
}
j:if B!=0{goto cT
}
fI=Fn13301(m,l0,d+112)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto c
}
goto d
o:if h!=1027{goto y
}
if c!=3{goto y
}
if 110<=r{n=o
goto i
}
goto d
z:a0=base.B2i32(c==2)
if h!=776{o=a0
goto o
}
if c!=2{o=a0
goto o
}
if r<100{goto d
}
n=1
goto i
n:o=base.B2i32(c==2)
goto o
cO:if 2<uint32(c){goto d
}
goto n
x:if h!=71{goto z
}
if c!=4{goto z
}
if r<85{goto d
}
n=0
goto i
cP:if c!=2{goto n
}
goto d
cN:if c==4{goto d
}
n=base.B2i32(c==2)
goto i
y:if base.B2i32(h!=73)==0{goto cU
}
if h!=1536{n=o
goto i
}
if c!=5{n=o
goto i
}
if r<110{goto d
}
n=o
goto i
cU:switch c-1{case 0,2:goto d
default:n=o
goto i
}
h:D=int32(*_u16(a,uint32(e)+2))
bd=D&256
if bd!=0{goto cV
}
E=D
cW:if E!=0{goto cX
}
F= *_i32(a,uint32(e)+8)
eO=int32(*_u8(a,uint32(F)+20))
if eO!=92{goto f
}
bf= *_i32(a,uint32(F)+16)
s=Fn11462(m,(bf+27)&-8)
a=m.M
eP=m.ExcPending
if eP!=0{goto c
}
u=bf-1
*_i32(a,uint32(s)+16)=u
*_i64(a,uint32(s)+8)=0
*_i64(a,uint32(s))=94489280513
bg=s+20
if u!=0{goto cY
}
cZ:eQ=0
*_u8(a,uint32(u+bg))=uint8(eQ)
t= *_i32(a,uint32(e)+8)
bh= *_i32(a,uint32(t)+4)
if bh&64!=0{goto p
}
eR= *_i32(a,uint32(t))
bi=eR-1
*_i32(a,uint32(t))=bi
if bi!=0{goto p
}
if bh&128!=0{goto c0
}
Fn11415(m,t)
a=m.M
eS=m.ExcPending
if eS!=0{goto c
}
p: *_i32(a,uint32(e)+8)=s
eT=int32(*_u16(a,uint32(e)+2))
bj=eT
c1:if bj&65535!=1{goto f
}
q=int32(*_u16(a,uint32(l1)))
if q&65534==144{goto k
}
switch c{case 0:goto c2
default:case 2:goto c3
case 3:goto c4
case 4:goto c5
}
f:ft=int32(*_u16(a,uint32(e)+2))
Fn959(m,d+128,e,l2)
a=m.M
fu=m.ExcPending
if fu!=0{goto c
}
fv=int32(*_u16(a,uint32(e)))
if fv&65534==64{goto c6
}
cq=4
c7:fw= *_i32(a,uint32(e+cq))
*_i32(a,uint32(d)+80)=d+128
Fn961(m,d+112,2048,ft,fw,1,d+80)
a=m.M
fx=m.ExcPending
if fx!=0{goto c
}
c8:if bd==0{goto j
}
fy= *_i32(a,uint32(d)+120)
*_i32(a,uint32(d)+136)=fy
fP= *_i64(a,uint32(d)+112)
*_i64(a,uint32(d)+128)=fP
fz=int32(*_u16(a,uint32(e)))
if fz&65534==64{goto c9
}
cr=4
da:fA= *_i32(a,uint32(e+cr))
*_i32(a,uint32(d)+64)=d+128
Fn961(m,d+112,2050,0,fA,1,d- -64)
a=m.M
fB=m.ExcPending
if fB!=0{goto c
}
goto j
e:if base.B2i32(h!=137)==0{goto db
}
ba=0
p=int32(*_u16(a,uint32(l1)))
if base.B2i32(c==ba)&base.B2i32(p==532)==ba{goto dc
}
dd:Fn959(m,d+128,e,l2)
a=m.M
eA=m.ExcPending
if eA!=0{goto c
}
eB=int32(*_u16(a,uint32(e)))
if eB&65534==64{goto de
}
bb=4
df:eC= *_i32(a,uint32(e+bb))
*_i32(a,uint32(d)+32)=d+128
Fn961(m,d+112,256,0,eC,1,d+32)
a=m.M
eD=m.ExcPending
if eD!=0{goto c
}
goto j
A:switch l-257{case 0,18:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17:goto e
default:}
if l==71{goto h
}
goto e
B:if l==1536{goto h
}
goto e
cQ:if a1!=64{goto e
}
ep=int32(*_u8(a,uint32(e)+16))
if ep!=6{goto e
}
l=int32(*_u16(a,uint32(l1)))
a2=l-141
if int32(1)<<(uint(a2)%32)&25!=0{goto dg
}
a3=0
dh:if a3!=0{goto h
}
switch c{case 0:goto di
case 1:goto dj
case 2:goto dk
case 3:goto dl
case 4:goto dm
default:goto e
}
dg:a3=base.B2i32(uint32(a2)<=4)
goto dh
dm:if l!=71{goto e
}
goto h
dl:a6=l-68
if 4<uint32(a6){goto e
}
if a6!=3{goto h
}
goto e
dj:if l==528{goto h
}
goto e
dk:if l==776{goto h
}
goto e
di:if l<=769{goto dn
}
a5=l-770
if 4<uint32(a5){goto B
}
if int32(1)<<(uint(a5)%32)&25==0{goto B
}
goto h
dn:a4=l-515
if 31<uint32(a4){goto A
}
if int32(1)<<(uint(a4)%32)&-2080370681==0{goto A
}
goto h
cR:a8=20
goto cS
db:ev=int32(*_u16(a,uint32(e)+2))
Fn959(m,d+128,e,l2)
a=m.M
ew=m.ExcPending
if ew!=0{goto c
}
ex=int32(*_u16(a,uint32(e)))
if ex&65534==64{goto do
}
a9=4
dp:ey= *_i32(a,uint32(e+a9))
*_i32(a,uint32(d)+16)=d+128
Fn961(m,d+112,2049,ev,ey,1,d+16)
a=m.M
ez=m.ExcPending
if ez!=0{goto c
}
goto j
do:a9=20
goto dp
q:if e!=0{goto dq
}
dr:switch c{case 0:goto ds
case 1:goto dt
case 2:goto du
case 3:goto dv
default:}
l:if h!=255{goto C
}
if e==0{goto C
}
eH= *_i32(a,uint32(e)+8)
Fn959(m,d+112,eH,l2)
a=m.M
eI=m.ExcPending
if eI!=0{goto c
}
goto j
dc:if e==0{goto q
}
if c!=1{goto q
}
if p!=773{goto q
}
goto dd
de:bb=20
goto df
D:Fn959(m,d+128,e,l2)
a=m.M
eK=m.ExcPending
if eK!=0{goto c
}
eL=int32(*_u16(a,uint32(e)))
if eL&65534==64{goto dw
}
bc=4
dx:eM= *_i32(a,uint32(e+bc))
*_i32(a,uint32(d)+48)=d+128
Fn961(m,d+112,132,0,eM,1,d+48)
a=m.M
eN=m.ExcPending
if eN!=0{goto c
}
goto j
r:if c!=1{goto l
}
if base.B2i32(h==72)|base.B2i32(h&65533==aQ)&base.B2i32(59<r)!=0{goto d
}
goto l
dq:eE=int32(*_u16(a,uint32(e)))
if eE==132{goto r
}
goto dr
dy:if e!=0{goto D
}
goto r
m:if e!=0{goto D
}
C=0
eF= *_i32(a,uint32(l1)+4)
Fn961(m,d+112,132,C,eF,C,C)
a=m.M
eG=m.ExcPending
if eG!=0{goto c
}
goto j
ds:if p!=534{goto l
}
goto m
dv:if p&65534==1024{goto m
}
goto l
du:if p==773{goto m
}
goto l
dt:switch p-533{case 0,2:goto m
default:goto r
case 5:goto dy
}
C:Fn959(m,d+112,e,l2)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto c
}
goto j
dw:bc=20
goto dx
cV:be=D&65279
*_u16(a,uint32(e)+2)=uint16(be)
E=be
goto cW
cX:bj=E
goto c1
cY:base.MemoryCopy(m,bg,F+21,u)
goto cZ
c0:Fn38023(m,t)
a=m.M
goto p
k:j= *_i32(a,uint32(e)+8)
i=j+20
bl= *_i32(a,uint32(j)+16)
if bl==3{goto dz
}
K=bl
dA:if K==5{goto dB
}
Q=K
dC:if Q==6{goto dD
}
V=Q
dE:if V!=4{v=V
goto E
}
bB=8787396
if i==bB{goto dF
}
W=i
X=bB
bC=4
dG:e3=int32(*_u8(a,uint32(W)))
bD=int32(*_u8(a,uint32(e3)+uint32(_consts[95])))
e4=int32(*_u8(a,uint32(X)))
bE=int32(*_u8(a,uint32(e4)+uint32(_consts[95])))
if bD==bE{goto dH
}
Z=bD-bE
F:if Z==0{k=10387988
goto g
}
bG= *_i32(a,uint32(j)+16)
if bG!=4{v=bG
goto E
}
bH=9017202
if i==bH{goto dI
}
aa=i
ab=bH
bI=4
dJ:e5=int32(*_u8(a,uint32(aa)))
bJ=int32(*_u8(a,uint32(e5)+uint32(_consts[95])))
e6=int32(*_u8(a,uint32(ab)))
bK=int32(*_u8(a,uint32(e6)+uint32(_consts[95])))
if bJ==bK{goto dK
}
ad=bJ-bK
G:if ad==0{k=10388000
goto g
}
e7= *_i32(a,uint32(j)+16)
v=e7
E:if v==8{goto dL
}
ai=v
dM:if ai==6{goto dN
}
an=ai
dO:if an==4{goto dP
}
as=an
dQ:if as!=5{w=as
goto s
}
b1=8905609
if i==b1{goto dR
}
at=i
au=b1
b2=5
dS:fh=int32(*_u8(a,uint32(at)))
b3=int32(*_u8(a,uint32(fh)+uint32(_consts[95])))
fi=int32(*_u8(a,uint32(au)))
b4=int32(*_u8(a,uint32(fi)+uint32(_consts[95])))
if b3==b4{goto dT
}
aw=b3-b4
H:if aw==0{k=10388048
goto g
}
b6= *_i32(a,uint32(j)+16)
if b6!=5{w=b6
goto s
}
b7=9023364
if i==b7{goto dU
}
ax=i
ay=b7
b8=5
dV:fj=int32(*_u8(a,uint32(ax)))
b9=int32(*_u8(a,uint32(fj)+uint32(_consts[95])))
fk=int32(*_u8(a,uint32(ay)))
ca=int32(*_u8(a,uint32(fk)+uint32(_consts[95])))
if b9==ca{goto dW
}
aA=b9-ca
I:if aA==0{k=10388060
goto g
}
cc= *_i32(a,uint32(j)+16)
if cc!=5{w=cc
goto s
}
cd=8655220
if i==cd{goto dX
}
aB=i
aC=cd
ce=5
dY:fl=int32(*_u8(a,uint32(aB)))
cf=int32(*_u8(a,uint32(fl)+uint32(_consts[95])))
fm=int32(*_u8(a,uint32(aC)))
cg=int32(*_u8(a,uint32(fm)+uint32(_consts[95])))
if cf==cg{goto dZ
}
aE=cf-cg
J:if aE==0{k=10388072
goto g
}
fn= *_i32(a,uint32(j)+16)
w=fn
s:if w!=4{goto f
}
ci=8879606
if i==ci{goto d0
}
aF=i
aG=ci
cj=4
d1:fo=int32(*_u8(a,uint32(aF)))
ck=int32(*_u8(a,uint32(fo)+uint32(_consts[95])))
fp=int32(*_u8(a,uint32(aG)))
cl=int32(*_u8(a,uint32(fp)+uint32(_consts[95])))
if ck==cl{goto d2
}
aI=ck-cl
K:if aI!=0{goto f
}
k=10388084
g:cn=int32(*_u8(a,uint32(k)+8))
switch cn{case 0:goto f
default:case 16:goto d3
}
d4:fq=int32(*_u16(a,uint32(e)))
if fq&65534==64{goto d5
}
co=4
d6:fr= *_i32(a,uint32(e+co))
cp=0
Fn961(m,d+112,1,cn,fr,cp,cp)
a=m.M
fs=m.ExcPending
if fs!=0{goto c
}
goto c8
c3:if q!=776{goto f
}
goto k
c5:if q!=71{goto f
}
goto k
c4:bk=q-68
if 4<uint32(bk){goto f
}
if bk!=3{goto k
}
goto f
c2:if q==774{goto k
}
if q==1536{goto k
}
goto f
d3:fO= *_i64(a,uint32(l2))
if fO<80{goto f
}
goto d4
dz:bm=8482294
if i==bm{goto d7
}
G=i
H=bm
bn=3
d8:eU=int32(*_u8(a,uint32(G)))
bo=int32(*_u8(a,uint32(eU)+uint32(_consts[95])))
eV=int32(*_u8(a,uint32(H)))
bp=int32(*_u8(a,uint32(eV)+uint32(_consts[95])))
if bo==bp{goto d9
}
J=bo-bp
L:if J==0{k=10387952
goto g
}
eW= *_i32(a,uint32(j)+16)
K=eW
goto dA
d7:J=0
goto L
ea:J=0
goto L
d9:I=1
bq=bn-I
if bq!=0{G=G+I
H=H+I
bn=bq
goto d8
}
goto ea
dB:br=8524692
if i==br{goto eb
}
L=i
N=br
bs=5
ec:eX=int32(*_u8(a,uint32(L)))
bt=int32(*_u8(a,uint32(eX)+uint32(_consts[95])))
eY=int32(*_u8(a,uint32(N)))
bu=int32(*_u8(a,uint32(eY)+uint32(_consts[95])))
if bt==bu{goto ed
}
P=bt-bu
M:if P==0{k=10387964
goto g
}
eZ= *_i32(a,uint32(j)+16)
Q=eZ
goto dC
eb:P=0
goto M
ee:P=0
goto M
ed:O=1
bv=bs-O
if bv!=0{L=L+O
N=N+O
bs=bv
goto ec
}
goto ee
dD:bw=8850815
if i==bw{goto ef
}
R=i
S=bw
bx=6
eg:e0=int32(*_u8(a,uint32(R)))
by=int32(*_u8(a,uint32(e0)+uint32(_consts[95])))
e1=int32(*_u8(a,uint32(S)))
bz=int32(*_u8(a,uint32(e1)+uint32(_consts[95])))
if by==bz{goto eh
}
U=by-bz
N:if U==0{k=10387976
goto g
}
e2= *_i32(a,uint32(j)+16)
V=e2
goto dE
ef:U=0
goto N
ei:U=0
goto N
eh:T=1
bA=bx-T
if bA!=0{R=R+T
S=S+T
bx=bA
goto eg
}
goto ei
dF:Z=0
goto F
ej:Z=0
goto F
dH:Y=1
bF=bC-Y
if bF!=0{W=W+Y
X=X+Y
bC=bF
goto dG
}
goto ej
dI:ad=0
goto G
ek:ad=0
goto G
dK:ac=1
bL=bI-ac
if bL!=0{aa=aa+ac
ab=ab+ac
bI=bL
goto dJ
}
goto ek
dL:bM=8952703
if i==bM{goto el
}
ae=i
af=bM
bN=8
em:e8=int32(*_u8(a,uint32(ae)))
bO=int32(*_u8(a,uint32(e8)+uint32(_consts[95])))
e9=int32(*_u8(a,uint32(af)))
bP=int32(*_u8(a,uint32(e9)+uint32(_consts[95])))
if bO==bP{goto en
}
ah=bO-bP
O:if ah==0{k=10388012
goto g
}
fa= *_i32(a,uint32(j)+16)
ai=fa
goto dM
el:ah=0
goto O
eo:ah=0
goto O
en:ag=1
bQ=bN-ag
if bQ!=0{ae=ae+ag
af=af+ag
bN=bQ
goto em
}
goto eo
dN:bR=8522623
if i==bR{goto ep
}
aj=i
ak=bR
bS=6
eq:fb=int32(*_u8(a,uint32(aj)))
bT=int32(*_u8(a,uint32(fb)+uint32(_consts[95])))
fc=int32(*_u8(a,uint32(ak)))
bU=int32(*_u8(a,uint32(fc)+uint32(_consts[95])))
if bT==bU{goto er
}
am=bT-bU
P:if am==0{k=10388024
goto g
}
fd= *_i32(a,uint32(j)+16)
an=fd
goto dO
ep:am=0
goto P
es:am=0
goto P
er:al=1
bV=bS-al
if bV!=0{aj=aj+al
ak=ak+al
bS=bV
goto eq
}
goto es
dP:bW=8793884
if i==bW{goto et
}
ao=i
ap=bW
bX=4
eu:fe=int32(*_u8(a,uint32(ao)))
bY=int32(*_u8(a,uint32(fe)+uint32(_consts[95])))
ff=int32(*_u8(a,uint32(ap)))
bZ=int32(*_u8(a,uint32(ff)+uint32(_consts[95])))
if bY==bZ{goto ev
}
ar=bY-bZ
Q:if ar==0{k=10388036
goto g
}
fg= *_i32(a,uint32(j)+16)
as=fg
goto dQ
et:ar=0
goto Q
ew:ar=0
goto Q
ev:aq=1
b0=bX-aq
if b0!=0{ao=ao+aq
ap=ap+aq
bX=b0
goto eu
}
goto ew
dR:aw=0
goto H
ex:aw=0
goto H
dT:av=1
b5=b2-av
if b5!=0{at=at+av
au=au+av
b2=b5
goto dS
}
goto ex
dU:aA=0
goto I
ey:aA=0
goto I
dW:az=1
cb=b8-az
if cb!=0{ax=ax+az
ay=ay+az
b8=cb
goto dV
}
goto ey
dX:aE=0
goto J
ez:aE=0
goto J
dZ:aD=1
ch=ce-aD
if ch!=0{aB=aB+aD
aC=aC+aD
ce=ch
goto dY
}
goto ez
d0:aI=0
goto K
eA:aI=0
goto K
d2:aH=1
cm=cj-aH
if cm!=0{aF=aF+aH
aG=aG+aH
cj=cm
goto d1
}
goto eA
d5:co=20
goto d6
c6:cq=20
goto c7
c9:cr=20
goto da
cT:cs=0
if base.B2i32(n==cs)|base.B2i32(h!=72)==cs{goto eB
}
eC:fG=Fn13285(m,l0,B,d+112)
a=m.M
fH=m.ExcPending
if fH!=0{goto c
}
goto d
eB:fC= *_i32(a,uint32(d)+120)
*_i32(a,uint32(d)+136)=fC
fQ= *_i64(a,uint32(d)+112)
*_i64(a,uint32(d)+128)=fQ
fD=int32(*_u16(a,uint32(e)))
if fD&65534==64{goto eD
}
ct=4
eE:fE= *_i32(a,uint32(e+ct))
*_i32(a,uint32(d))=d+128
Fn961(m,d+112,278,0,fE,1,d)
a=m.M
fF=m.ExcPending
if fF!=0{goto c
}
goto eC
eD:ct=20
goto eE
}
func Fn2245(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,eG,c,d,eH,bK,eI,f,eJ,bL,O,aH,eK,eL,aI,eM int32
var bM,bN,eN,eO,eP,eQ,eR,eS,eT,eU,eV,eW,eX,eY,n,bO int32
var P,eZ,e0,e1,e2,e3,bP,e4,Q,R,e5,e6,e7,e8,e9,fa int32
var fb,fc,fd,fe,ff,fg,aJ,fh,fi,g,k,F,D,bQ,fj,aK int32
var bR,fk,aL,fl,aM,fm,fn,fo,fp,fq,fr,S,bS,ae,bT,bU int32
var aN,aO,bV,bW,aP,bX,af,ag,fs,aQ,bY,aR,bZ,ah,T,b0 int32
var ft,i,b1,b2,b3,fu,b4,aS,b5,b6,b7,aT,b8,b9,aU,ca int32
var fv,cb,aV,cc,cd,aW,ce,cf,cg,ch,fw,aX,fx,j,ci,cj int32
var ck,fy,cl,aY,cm,cn,co,aZ,cp,cq,a0,cr,fz,cs,a1,ct int32
var cu,a2,cv,cw,cx,cy,a3,a4,fA,G,H,ai,aj,cz,fB,cA int32
var cB,fC,a5,fD,a6,cC,cD,cE,cF,cG,cH,cI,cJ,fE,a7,cK int32
var a8,a9,cL,cM,h,E,U,cN,V,fF,fG,W,fH,b,fI,r int32
var fJ,fK,fL,fM,fN,s,fO,fP,fQ,X,Y,ak,ba,fR,fS,fT int32
var fU,fV,fW,fX,fY,fZ,f0,f1,f2,f3,f4,cO,cP,cQ,cR,f5 int32
var f6,f7,f8,f9,al,cS,cT,cU,ga,gb,cV,gc,gd,ge,gf,am int32
var an,gg,ao,cW,gh,gi,gj,gk,cX,gl,gm,gn,gp,gq,gr,cY int32
var cZ,c0,bb,c1,c2,l,e,ap,bc,c3,gs,Z,aq,ar,I,c4 int32
var gt,gu,bd,c5,be,bf,as,bg,J,aa,at,c6,u,c7,gv,c8 int32
var t,c9,da,db,K,dc,au,dd,gw,gx,av,de,df,dg,dh,di int32
var bh,bi,dj,bj,bk,dk,dl,o,dm,dn,aw,gy,ab,gz,gA,gB int32
var do,dp,dq,gC,gD,dr,gE,bl,ax,ds,dt,gF,gG,gH,du,dv int32
var gI,ay,gJ,bm,bn,bo,dw,gK,gL,az,bp,bq,br,gM,gN,dx int32
var aA,gO,gP,gQ,dy,dz,dA,aB,L,dB,dC,gR,gS,gT,gU,bs int32
var bt,dD,dE,bu,dF,dG,gV,dH,dI,ac,dJ,gW,dK,dL,dM,dN int32
var dO,ad,gX,aC,N,bv,dP,dQ,gY,dR,gZ,g0,dS,dT,g1,dU int32
var g2,g3,bw,bx,by,dV,bz,g4,dW,g5,g6,dX,g7,g8,dY,v int32
var bA,dZ,bB,d0,g9,ha,d1,hb,bC,d2,bD,d3,hc,hd,d4,he int32
var bE,d5,hf,d6,d7,hg,hh,aD,w,p,bF,aE,x,hi,bG,d8 int32
var hj,d9,ea,hk,hl,eb,hm,hn,aF,y,ho,ec,ed,hp,hq,hr int32
var hs,ht,hu,hv,bH,bI int32
var aG,z,ee,ef,eg,eh,ei,ej,ek,A,el,em,en,eo,ep,eq int64
var er,B,es,et,eu,ev,ew,ex,ey,C,ez,eA,eB,eC,eD,eE int64
var eF,bJ int64
_,_,_,_,_,_,_,_,_,_,_=eO,eV,fc,ff,fW,f3,f7,ge,gm,gC,gG
q=0
eG=m.G0
c=eG-656
m.G0=c
d=Fn11470(m,1,28)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
if l1==0{goto M
}
eI=m.G0
f=eI-32
m.G0=f
eJ=Fn37997(m,l1)
a=m.M
bL=eJ+l1
if uint32(bL)<uint32(l1){goto i
}
O=21234223
aH=bL
N:eK=int32(*_u8(a,uint32(O+1)))
eL=int32(*_u8(a,uint32(aH)))
if eK!=eL{goto i
}
aI=aH-1
if 21234220<=uint32(O){goto O
}
P:if uint32(O)<21234220{bM=aI
goto Q
}
i:eM=Fn37997(m,l1)
a=m.M
bM=eM+l1
Q:bN=bM-l1+1
eN=int32(*_u16(a,uint32(l0)+40))
if eN&1040!=0{goto R
}
S: *_i32(a,uint32(f)+8)=21234220
*_i32(a,uint32(f)+4)=l1
*_i32(a,uint32(f))=bN
eV=Fn13850(m,f+28,4096,8605471,f)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
eX=Fn38006(m,l1,8931260)
a=m.M
if eX==0{goto T
}
U:eY= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=eY&16
T:n= *_i32(a,uint32(f)+28)
m.G0=f+32
if n==0{goto j
}
bO=0
P=Fn11241(m,l1,9137603,8,bO,bO)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
if P==0{goto j
}
e0=Fn11219(m,P,c+224)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
if e0<0{goto V
}
aG= *_i64(a,uint32(c)+272)
if uint64(aG-2147483648)<=18446744071562067975{goto W
}
*_i32(a,uint32(d)+8)=1
Q=base.I32_wrap_i64(aG)
*_i32(a,uint32(d)+4)=Q
R=Fn11462(m,Q)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
*_i32(a,uint32(d))=R
e6= *_i32(a,uint32(c)+272)
e7=Fn11211(m,P,R,e6)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
e9= *_i32(a,uint32(c)+272)
if e7==e9{goto X
}
fa= *(*int32)(unsafe.Add(a,_consts[79]))
Fn2270(m,l0,fa,8859290,0)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
k:fc=Fn11207(m,P,3)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
j:if d==0{a6=n
goto Y
}
fe= *_i32(a,uint32(d))
G=fe
H=n
e:if G==10438120{a5=H
goto l
}
ai=G
aj=H
m:if ai==0{goto Z
}
cB=ai
aa:Fn11415(m,cB)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
a5=aj
l:Fn11415(m,d)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
a6=a5
Y:cC=0
if a6==cC{h=l0
E=l1
U=c
cN=q
V=q
goto ab
}
cD=l0
cE=l1
cF=a6
cG=cC
cH=c
cI=q
cJ=q
ac:Fn11415(m,cF)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
a7=cD
cK=cE
a8=cG
a9=cH
cL=cI
cM=cJ
ad:if a8!=0{w=a7
p=a8
bF=a9
goto n
}
h=a7
E=cK
U=a9
cN=cL
V=cM
ab:fF=int32(*_u8(a,uint32(h)+40))
if fF&64!=0{goto ae
}
af:W=0
fH=m.G0
b=fH-8448
m.G0=b
*_i32(a,uint32(b)+uint32(_consts[141]))=W
base.MemoryFill(m,b+8296,W,int32(144))
fI= *_i32(a,uint32(h)+40)
*_i32(a,uint32(h)+40)=fI|64
bJ=0
*_i64(a,uint32(b)+uint32(_consts[142]))=bJ
*_i64(a,uint32(b)+uint32(_consts[143]))=bJ
*_i64(a,uint32(b)+uint32(_consts[144]))=bJ
r=Fn11470(m,1,28)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
if r==0{goto ag
}
*_i32(a,uint32(r)+8)=1
fL=Fn14104(m,E,b+8296)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
if fL!=0{goto o
}
fN= *_i32(a,uint32(b)+uint32(_consts[145]))
if fN&61440!=16384{goto o
}
s=Fn11239(m,E,8,0)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
if s==0{v=V
goto c
}
fP=Fn11240(m,s,b+4175)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
if fP!=0{goto ah
}
gm=Fn11207(m,s,3)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
p:gp= *_i32(a,uint32(b)+uint32(_consts[141]))
if gp==0{goto q
}
v=V
c:bA= *_i32(a,uint32(b)+uint32(_consts[142]))
if bA!=0{goto ai
}
aj:bC= *_i32(a,uint32(b)+uint32(_consts[146]))
if bC!=0{goto ak
}
al:if v!=0{goto am
}
bE= *_i32(a,uint32(r))
if bE==10438120{goto r
}
if bE==0{goto an
}
d7=bE
ao:Fn11415(m,d7)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
r:Fn11415(m,r)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
aD=0
s:m.G0=b+8448
if aD!=0{w=h
p=aD
bF=U
goto n
}
bH=U
bI= -1
t:m.G0=bH+656
return bI
a:return 0
n:aE= *_i32(a,uint32(w))
*_i32(a,uint32(aE)+8)=0
x=Fn11436(m)
a=m.M
hi=m.ExcPending
if hi!=0{goto a
}
if x==0{goto ap
}
eb= *_i32(a,uint32(aE)+16)
*_i32(a,uint32(x)+16)=eb
*_i32(a,uint32(eb)+12)=x
*_i32(a,uint32(aE)+16)=x
*_i32(a,uint32(x)+8)=p
hm= *_i32(a,uint32(p)+12)
*_i32(a,uint32(x))=hm
hn= *_i32(a,uint32(p)+20)
*_i32(a,uint32(x)+4)=hn
*_i32(a,uint32(x)+12)=aE
aF= *_i32(a,uint32(w)+4)
*_i32(a,uint32(aF)+8)=0
y=Fn11436(m)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
if y!=0{goto aq
}
hr= *_i32(a,uint32(w))
Fn2243(m,hr)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
*_i32(a,uint32(w))=0
ht= *_i32(a,uint32(w)+4)
Fn2243(m,ht)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
*_i32(a,uint32(w)+4)=0
ar:Fn2273(m,w,20)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
bH=bF
bI= -1
goto t
u:D= *_i32(a,uint32(g))
if D!= -249691108{goto as
}
fk= *_i32(a,uint32(g)+4)
aL=fk
at:if aL!=21{goto au
}
if l1!=0{goto v
}
if D== -249691108{goto v
}
aM= *(*int32)(unsafe.Add(a,_consts[147]))
fm= *_i32(a,uint32(aM))
if fm!=0{goto av
}
fq=Fn11426(m,aM,10793984)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
S=fq
aw:base.MemoryCopy(m,S,int32(10438120),int32(10793984))
bS=S+432
*_i32(a,uint32(d)+12)=bS
*_i32(a,uint32(d))=S
aN=bS
aO=S
bV=d+16
bW=d+20
ax:aP= *_i32(a,uint32(g)+8)
bX=8
af=int32(uint32((aP^base.I32_rotr(aP,int32(16)))&-16711936)>>(uint(bX)%32))^base.I32_rotr(aP,bX)
*_i32(a,uint32(bW))=af
if uint32(af)<=uint32(F){goto ay
}
a3=aO
a4=0
w: *_i32(a,uint32(c)+100)=k
*_i32(a,uint32(c)+96)=a4
Fn2270(m,l0,0,9562199,c+96)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
G=a3
H=k
goto e
M:bK=10438120
*_i32(a,uint32(d))=bK
g=bK
k=q
F=24986
goto u
O:if uint32(l1)<=uint32(aI){O=O-1
aH=aI
goto N
}
goto P
R: *_i32(a,uint32(f)+24)=21234220
*_i32(a,uint32(f)+20)=l1
*_i32(a,uint32(f)+16)=bN
eO=Fn13850(m,f+28,4096,8606876,f+16)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
eQ= *_i32(a,uint32(f)+28)
eR=Fn14106(m,eQ,4)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
if eR!= -1{goto U
}
eT= *_i32(a,uint32(f)+28)
Fn11415(m,eT)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
goto S
X:ff=Fn11207(m,P,3)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
aJ=base.I32_div_u_s(Q,int32(432))
if uint64(aG)<=863{goto az
}
if aJ*432==Q{g=R
k=n
F=aJ
goto u
}
*_i32(a,uint32(c)+216)=432
*_i32(a,uint32(c)+212)=Q
*_i32(a,uint32(c)+208)=n
Fn2270(m,l0,0,8440466,c+208)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
ai=R
aj=n
goto m
V: *_i32(a,uint32(c)+160)=n
e2= *(*int32)(unsafe.Add(a,_consts[79]))
Fn2270(m,l0,e2,9561927,c+160)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
goto k
W: *_i32(a,uint32(c)+176)=n
if aG<8{goto aA
}
bP=8959949
aB: *_i32(a,uint32(c)+180)=bP
Fn2270(m,l0,0,8614864,c+176)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
goto k
aA:bP=8795776
goto aB
az: *_i32(a,uint32(c)+196)=n
*_i32(a,uint32(c)+192)=aJ
Fn2270(m,l0,0,9562166,c+192)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
ai=R
aj=n
goto m
as:bQ=8
if int32(uint32((D^base.I32_rotr(D,int32(16)))&-16711936)>>(uint(bQ)%32))^base.I32_rotr(D,bQ)== -249691108{aK= *_i32(a,uint32(g)+4)
bR=8
aL=int32(uint32((aK^base.I32_rotr(aK,int32(16)))&-16711936)>>(uint(bR)%32))^base.I32_rotr(aK,bR)
goto at
}
*_i32(a,uint32(c)+144)=k
Fn2270(m,l0,0,9562229,c+144)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
G=g
H=k
goto e
au: *_i32(a,uint32(c)+140)=aL
*_i32(a,uint32(c)+136)=k
*_i64(a,uint32(c)+128)=90194313764
Fn2270(m,l0,0,9099178,c+128)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
G=g
H=k
goto e
x: *_i32(a,uint32(d)+24)=T
if uint32(F)<uint32(T){goto aC
}
if l1==0{goto y
}
b0=ah+T+1
if F==b0{goto y
}
*_i32(a,uint32(c)+120)=b0
*_i32(a,uint32(c)+116)=F
*_i32(a,uint32(c)+112)=k
Fn2270(m,l0,0,8447250,c+112)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
G=aR
H=k
goto e
ay: *_i32(a,uint32(bV))=aN+af*432
aQ= *_i32(a,uint32(g)+12)
bY=8
aR=aO
bZ=aN
ah=af
T=int32(uint32((aQ^base.I32_rotr(aQ,int32(16)))&-16711936)>>(uint(bY)%32))^base.I32_rotr(aQ,bY)
goto x
aD:ag= *_i32(a,uint32(g)+8)
*_i32(a,uint32(bU))=ag
if uint32(F)<uint32(ag){goto aE
}
*_i32(a,uint32(bT))=ae+ag*432
fs= *_i32(a,uint32(g)+12)
aR=g
bZ=ae
ah=ag
T=fs
goto x
v:ae=g+432
*_i32(a,uint32(d)+12)=ae
bT=d+16
bU=d+20
if D== -249691108{goto aD
}
aN=ae
aO=g
bV=bT
bW=bU
goto ax
av:fn= *_i32(a,uint32(aM)+216)
fo=m.T0[fn].(func(*base.Module,int32)int32)(m,10793984)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
S=fo
goto aw
aE:a3=g
a4=0
goto w
aC:a3=aR
a4=1
goto w
y:if D== -249691108{goto z
}
if ah!=0{goto aF
}
aX=T
aG:if aX==0{goto z
}
fx= *_i32(a,uint32(d)+16)
j=fx
ci=aX
aH:cj=int32(*_u16(a,uint32(j)))
ck=8
fy=(cj<<(uint(ck)%32)|int32(uint32(cj)>>(uint(ck)%32)))&65535
*_u16(a,uint32(j))=uint16(fy)
cl=j+12
aY= *_i32(a,uint32(cl))
cm=8
*_i32(a,uint32(cl))=int32(uint32((aY^base.I32_rotr(aY,int32(16)))&-16711936)>>(uint(cm)%32))^base.I32_rotr(aY,cm)
cn=16
co=j+cn
aZ= *_i32(a,uint32(co))
cp=8
*_i32(a,uint32(co))=int32(uint32((aZ^base.I32_rotr(aZ,cn))&-16711936)>>(uint(cp)%32))^base.I32_rotr(aZ,cp)
cq=j+20
a0= *_i32(a,uint32(cq))
cr=8
*_i32(a,uint32(cq))=int32(uint32((a0^base.I32_rotr(a0,int32(16)))&-16711936)>>(uint(cr)%32))^base.I32_rotr(a0,cr)
fz=int32(*_u8(a,uint32(j+6)))
switch fz-5{case 0,8,12,13,14,15,36,40,41,56:goto aI
default:}
cw=j+32
B= *_i64(a,uint32(cw))
es=56
et=65280
eu=40
ev=16711680
ew=24
ex=4278190080
ey=8
*_i64(a,uint32(cw))=B<<(uint(es)%64)|B&et<<(uint(eu)%64)|(B&ev<<(uint(ew)%64)|B&ex<<(uint(ey)%64))|(int64(uint64(B)>>(uint(ey)%64))&ex|int64(uint64(B)>>(uint(ew)%64))&ev|(int64(uint64(B)>>(uint(eu)%64))&et|int64(uint64(B)>>(uint(es)%64))))
cx=j+24
C= *_i64(a,uint32(cx))
ez=56
eA=65280
eB=40
eC=16711680
eD=24
eE=4278190080
eF=8
*_i64(a,uint32(cx))=C<<(uint(ez)%64)|C&eA<<(uint(eB)%64)|(C&eC<<(uint(eD)%64)|C&eE<<(uint(eF)%64))|(int64(uint64(C)>>(uint(eF)%64))&eE|int64(uint64(C)>>(uint(eD)%64))&eC|(int64(uint64(C)>>(uint(eB)%64))&eA|int64(uint64(C)>>(uint(ez)%64))))
aJ:cy=ci-1
if cy!=0{j=j+432
ci=cy
goto aH
}
z:if k==0{a7=l0
cK=l1
a8=d
a9=c
cL=q
cM=q
goto ad
}
cD=l0
cE=l1
cF=k
cG=d
cH=c
cI=q
cJ=q
goto ac
aF:i=bZ
b1=ah
aK:b2=int32(*_u16(a,uint32(i)))
b3=8
fu=(b2<<(uint(b3)%32)|int32(uint32(b2)>>(uint(b3)%32)))&65535
*_u16(a,uint32(i))=uint16(fu)
b4=i+12
aS= *_i32(a,uint32(b4))
b5=8
*_i32(a,uint32(b4))=int32(uint32((aS^base.I32_rotr(aS,int32(16)))&-16711936)>>(uint(b5)%32))^base.I32_rotr(aS,b5)
b6=16
b7=i+b6
aT= *_i32(a,uint32(b7))
b8=8
*_i32(a,uint32(b7))=int32(uint32((aT^base.I32_rotr(aT,b6))&-16711936)>>(uint(b8)%32))^base.I32_rotr(aT,b8)
b9=i+20
aU= *_i32(a,uint32(b9))
ca=8
*_i32(a,uint32(b9))=int32(uint32((aU^base.I32_rotr(aU,int32(16)))&-16711936)>>(uint(ca)%32))^base.I32_rotr(aU,ca)
fv=int32(*_u8(a,uint32(i+6)))
switch fv-5{case 0,8,12,13,14,15,36,40,41,56:goto aL
default:}
cf=i+32
z= *_i64(a,uint32(cf))
ee=56
ef=65280
eg=40
eh=16711680
ei=24
ej=4278190080
ek=8
*_i64(a,uint32(cf))=z<<(uint(ee)%64)|z&ef<<(uint(eg)%64)|(z&eh<<(uint(ei)%64)|z&ej<<(uint(ek)%64))|(int64(uint64(z)>>(uint(ek)%64))&ej|int64(uint64(z)>>(uint(ei)%64))&eh|(int64(uint64(z)>>(uint(eg)%64))&ef|int64(uint64(z)>>(uint(ee)%64))))
cg=i+24
A= *_i64(a,uint32(cg))
el=56
em=65280
en=40
eo=16711680
ep=24
eq=4278190080
er=8
*_i64(a,uint32(cg))=A<<(uint(el)%64)|A&em<<(uint(en)%64)|(A&eo<<(uint(ep)%64)|A&eq<<(uint(er)%64))|(int64(uint64(A)>>(uint(er)%64))&eq|int64(uint64(A)>>(uint(ep)%64))&eo|(int64(uint64(A)>>(uint(en)%64))&em|int64(uint64(A)>>(uint(el)%64))))
aM:ch=b1-1
if ch!=0{i=i+432
b1=ch
goto aK
}
fw= *_i32(a,uint32(d)+24)
aX=fw
goto aG
aL:cb=i+24
aV= *_i32(a,uint32(cb))
cc=8
*_i32(a,uint32(cb))=int32(uint32((aV^base.I32_rotr(aV,int32(16)))&-16711936)>>(uint(cc)%32))^base.I32_rotr(aV,cc)
cd=i+28
aW= *_i32(a,uint32(cd))
ce=8
*_i32(a,uint32(cd))=int32(uint32((aW^base.I32_rotr(aW,int32(16)))&-16711936)>>(uint(ce)%32))^base.I32_rotr(aW,ce)
goto aM
aI:cs=j+24
a1= *_i32(a,uint32(cs))
ct=8
*_i32(a,uint32(cs))=int32(uint32((a1^base.I32_rotr(a1,int32(16)))&-16711936)>>(uint(ct)%32))^base.I32_rotr(a1,ct)
cu=j+28
a2= *_i32(a,uint32(cu))
cv=8
*_i32(a,uint32(cu))=int32(uint32((a2^base.I32_rotr(a2,int32(16)))&-16711936)>>(uint(cv)%32))^base.I32_rotr(a2,cv)
goto aJ
Z:cz= *_i32(a,uint32(d)+12)
if cz!=0{goto aN
}
aO:cA= *_i32(a,uint32(d)+16)
if cA==0{a5=aj
goto l
}
cB=cA
goto aa
aN:Fn11415(m,cz)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
goto aO
ae: *_i32(a,uint32(U)+80)=E
Fn2297(m,9562655,U+80)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
goto af
ag:Fn2273(m,h,28)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
aD=W
goto s
q:cY=b+8272
cZ=12
c0= *(*int32)(unsafe.Add(a,_consts[148]))
bb=cY
c1=1
c2=V
aP:l= *_i32(a,uint32(bb))
e= *_i32(a,uint32(bb)+4)
if e!=0{goto aQ
}
if l==0{goto h
}
Fn37972(m,l,e,12,1513)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
h:dY=1
if c1!=0{bb=cY|cZ
c1=0
c2=dY
goto aP
}
v=dY
goto c
o:Fn2252(m,h,E,b+8444,b+8272)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
gr= *_i32(a,uint32(b)+uint32(_consts[141]))
if gr==0{goto q
}
v=V
goto c
ah:X=W
Y=W
ak=cN
A: *_i32(a,uint32(b)+32)=E
*_i32(a,uint32(b)+36)=b+4175
ba=Fn11088(m,b- -64,4096,8609615,b+32)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
if ba<0{goto aR
}
fY=Fn14104(m,b- -64,b+8296)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
if fY!= -1{goto aS
}
aT:f1=Fn11240(m,s,b+4175)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
if f1!=0{goto A
}
f3=Fn11207(m,s,3)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
if X!=0{am=X
an=Y
goto B
}
goto p
B:Fn37972(m,am,an,4,1512)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
if an!=0{goto aU
}
aV:Fn11415(m,am)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
goto p
aW:ge=Fn11207(m,s,3)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
am=al
an=cV
goto B
aR:fS=Fn37997(m,E)
a=m.M
fT=Fn37997(m,b+4175)
a=m.M
Fn2273(m,h,fS+fT+2)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
fV= *_i32(a,uint32(b)+uint32(_consts[141]))
fW=Fn11207(m,s,3)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
v=base.B2i32(fV== -1)
goto c
aX:if uint32(Y)<uint32(ak){al=X
cS=ak
goto C
}
cO=2
cP=ak<<1|cO
cQ=cP<<(uint(cO)%32)
cR=Fn11463(m,X,cQ)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
if cR!=0{al=cR
cS=cP
goto C
}
Fn2273(m,h,cQ)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
f7=Fn11207(m,s,3)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
f9= *_i32(a,uint32(b)+uint32(_consts[141]))
v=base.B2i32(f9== -1)
goto c
aS:f0= *_i32(a,uint32(b)+uint32(_consts[145]))
if f0&61440==32768{goto aX
}
goto aT
C:cT=4095
if uint32(cT)<=uint32(ba){goto aY
}
cU=ba
aZ:ga=Fn11472(m,b- -64,cU)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
*_i32(a,uint32(al+Y<<2))=ga
cV=Y+1
gc=Fn11240(m,s,b+4175)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
if gc!=0{X=al
Y=cV
ak=cS
goto A
}
goto aW
aY:cU=cT
goto aZ
aU:ao=am
cW=an
a0:gh= *_i32(a,uint32(ao))
Fn2252(m,h,gh,b+8444,b+8272)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
gj= *_i32(a,uint32(ao))
Fn11415(m,gj)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
cX=cW-1
if cX!=0{ao=ao+4
cW=cX
goto a0
}
goto aV
aQ:ap=0
a1:bc=l+ap*12
c3= *_i32(a,uint32(bc))
gs=int32(*_u8(a,uint32(c3)+2))
if gs==0{goto a2
}
ay=ap+1
D:if uint32(ay)<uint32(e){ap=ay
goto a1
}
Fn37972(m,l,e,12,1513)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
bm=l
bn=l+12
bo=0
a3:dw= *_i32(a,uint32(bm))
gK=int32(*_u8(a,uint32(dw)+2))
if gK!=0{goto E
}
gL=int32(*_u8(a,uint32(dw)+6))
if gL!=3{goto E
}
az=bo+1
if uint32(az)<uint32(e){goto a4
}
bp=az
a5:if uint32(e)<=uint32(az){aA=bp
goto F
}
bq=az
br=bn
a6:gM= *_i32(a,uint32(br))
gN=int32(*_u8(a,uint32(gM)+2))
if gN!=0{goto a7
}
aA=bq
F:if aA==e{goto G
}
gO= *_i32(a,uint32(l+aA*12))
gP= *_i32(a,uint32(gO)+20)
*_i32(a,uint32(h)+52)=gP
Fn2297(m,8465516,0)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
G:dA=e&3
aB=0
if 4<=uint32(e){goto a8
}
dD=aB
dE=aB
a9:bu=l+dE*12+4
dF=dD
dG=dA
ba:gV= *_i32(a,uint32(bu))
dH=gV+dF
dI=dG-1
if dI!=0{bu=bu+12
dF=dH
dG=dI
goto ba
}
ac=dH
bb:if 9942054<=uint32(ac){goto bc
}
dK=c2<<2
dL=r+20+dK
dM=dK+(r+cZ)
if ac==0{goto bd
}
dO=ac*432
ad=Fn11462(m,dO)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
*_i32(a,uint32(dM))=ad
if ad!=0{goto be
}
Fn2273(m,h,dO)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
v=0
goto c
a2:Z=ap+1
aq=c3
ar=bc
bf:I= *_i32(a,uint32(bc))
c4=int32(*_u8(a,uint32(aq)+6))
switch c4-1{case 0,1,3,5,6,7,8,9,10,11,13,14,15,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,41,42,43,47,48,49,50,51,52,53,54,55,56,57,58,59,60:goto bg
default:case 4,12,16,17,18,19:goto bh
}
H:gy=int32(*_u8(a,uint32(h)+40))
if gy&1==0{goto d
}
ab= *_i32(a,uint32(ar))
gz=int32(*_u16(a,uint32(ab)))
gA=int32(*_u8(a,uint32(ab)+224))
gB=int32(*_u8(a,uint32(ab)+160))
*_i32(a,uint32(b)+16)=ab+224
if gB!=0{goto bi
}
do=9524716
bj: *_i32(a,uint32(b)+24)=do
if gA!=0{goto bk
}
dp=9844351
bl: *_i32(a,uint32(b)+20)=dp
if gz&32!=0{goto bm
}
dq=21234208
bn: *_i32(a,uint32(b)+28)=dq
gC=Fn37939(m,c0,9740168,b+16)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
dr= *_i32(a,uint32(ar))
gE=int32(*_u8(a,uint32(dr)))
if gE&32==0{goto d
}
bl=dr+160
ax=Fn38006(m,bl,21234208)
a=m.M
if ax==0{goto d
}
if ax==bl{goto I
}
ds=int32(*_u8(a,uint32(ax-1)))
if uint32(ds-9)<5{goto I
}
if ds!=32{goto d
}
I:dt=ax+5
if dt-bl==128{goto J
}
gF=int32(*_u8(a,uint32(dt)))
switch gF{case 0,9,10,11,12,13,32:goto J
default:}
d:if uint32(e)<=uint32(Z){goto bo
}
du=ar+12
dv= *_i32(a,uint32(du))
gI=int32(*_u8(a,uint32(dv)+2))
if gI!=0{Z=Z+1
aq=dv
ar=du
goto bf
}
ay=Z
goto D
f: *_u16(a,uint32(I))=uint16(aw)
goto H
bh:gu=int32(*_u16(a,uint32(I)))
bd= *_i32(a,uint32(I)+28)
c5=1
be=gu|int32(uint32(bd)>>(uint(c5)%32))&32|bd<<(uint(c5)%32)&64
if bd&96!=0{goto bp
}
bq:if be&96!=0{goto H
}
switch c4-17{case 0,3:goto br
default:}
aw=be|32
goto f
bg:gt=int32(*_u16(a,uint32(I)))
aw=gt|32
goto f
bp: *_u16(a,uint32(I))=uint16(be)
goto bq
br:bf=aq+32
as=int32(*_u8(a,uint32(aq)+5))
bg=0
if as==0{goto bs
}
J=bg
aa=bg
at=bg
bt:c6=int32(*_i8(a,uint32(bf+J)))
u=c6&255
if 0<=c6{goto bu
}
t= -1
if u&64==0{o=t
goto b
}
c9=int32(*_u8(a,uint32(u)+uint32(_consts[149])))
if c9==241{o=t
goto b
}
da=u&32
if da==0{goto bv
}
if u&16==0{goto bw
}
if u&8==0{goto bx
}
db=4
if u&db==0{K=db
goto g
}
if u&2!=0{o=t
goto b
}
K=5
g:dc=J+1
if uint32(as)<=uint32(dc){bj=aa
bk=at
goto K
}
au=int32(*_u8(a,uint32(bf+dc)))
dd=int32(uint32(c9)>>3)&30
gw=int32(*_u8(a,uint32(dd)+uint32(_consts[150])))
if uint32(au)<uint32(gw){o=t
goto b
}
gx=int32(*_u8(a,uint32(dd)+uint32(_consts[151])))
if uint32(gx)<uint32(au){o=t
goto b
}
if 0<=base.I32_extend8_s(au){o=t
goto b
}
if au&64!=0{o=t
goto b
}
if da!=0{goto by
}
bz:di=J+K
bh=aa
bi=1
bA:dj=di+1
if uint32(dj)<uint32(as){J=dj
aa=bh
at=bi
goto bt
}
bj=bh
bk=bi
K:if bk!=0{goto bB
}
dk=1
bC:if bj!=0{goto bD
}
dl=dk
bE:o=dl
b:dm=o
bF:dn=int32(*_u16(a,uint32(I)))
if dm<=0{aw=dn|32
goto f
}
aw=dn|64
goto f
bs:dm=1
goto bF
bu:c7=1
gv=int32(*_u8(a,uint32(u)+uint32(_consts[152])))
if gv!=c7{goto bG
}
c8=aa
bH:di=J
bh=c8
bi=at
goto bA
bG:c8=c7
goto bH
bv:K=1
goto g
bw:K=2
goto g
bx:K=3
goto g
by:av=J+2
de=K-1
bI:if uint32(as)<=uint32(av){bj=aa
bk=at
goto K
}
df=int32(*_i8(a,uint32(bf+av)))
if 0<=df{o=t
goto b
}
if df&64!=0{o=t
goto b
}
dg=1
dh=de-dg
if dh!=0{av=av+dg
de=dh
goto bI
}
goto bz
bB:dk=2
goto bC
bD:dl=0
goto bE
bi:do=ab+160
goto bj
bk:dp=9612205
goto bl
bm:dq=21234213
goto bn
J:gG=Fn37951(m,9760181,39,1,c0)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
goto d
bo:ay=Z
goto D
E:dy=12
dz=bo+1
if e!=dz{bm=bm+dy
bn=bn+dy
bo=dz
goto a3
}
goto G
a4:bp=e
goto a5
a7:dx=bq+1
if uint32(dx)<uint32(e){bq=dx
br=br+12
goto a6
}
aA=bp
goto F
a8:L=l+40
dB=aB
dC=aB
bJ:gR= *_i32(a,uint32(L))
gS= *_i32(a,uint32(L-12))
gT= *_i32(a,uint32(L-24))
gU= *_i32(a,uint32(L-36))
bs=gR+(gS+(gT+(gU+dB)))
bt=dC+4
if e&-4!=bt{L=L+48
dB=bs
dC=bt
goto bJ
}
if dA==0{ac=bs
goto bb
}
dD=bs
dE=bt
goto a9
bc: *_i32(a,uint32(b))=ac
dJ=0
Fn2270(m,h,dJ,9513468,b)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
v=dJ
goto c
bd:dN=0
*_i32(a,uint32(dL))=dN
*_i32(a,uint32(dM))=dN
goto h
be:aC=0
if e!=1{goto bK
}
by=aC
dV=aC
bL:bz=l+dV*12
g4= *_i32(a,uint32(bz)+4)
dW=g4*432
if dW!=0{goto bM
}
bN:g6= *_i32(a,uint32(bz)+4)
dX=g6+by
bO: *_i32(a,uint32(dL))=dX
goto h
bK:N=l
bv=aC
dP=aC
bP:dQ=N+4
gY= *_i32(a,uint32(dQ))
dR=gY*432
if dR!=0{goto bQ
}
bR:g0= *_i32(a,uint32(dQ))
dS=g0+bv
dT=N+16
g1= *_i32(a,uint32(dT))
dU=g1*432
if dU!=0{goto bS
}
bT:g3= *_i32(a,uint32(dT))
bw=g3+dS
bx=dP+2
if e&-2!=bx{N=N+24
bv=bw
dP=bx
goto bP
}
if e&1==0{dX=bw
goto bO
}
by=bw
dV=bx
goto bL
bQ:gZ= *_i32(a,uint32(N))
base.MemoryCopy(m,ad+bv*432,gZ,dR)
goto bR
bS:g2= *_i32(a,uint32(N+12))
base.MemoryCopy(m,ad+dS*432,g2,dU)
goto bT
bM:g5= *_i32(a,uint32(bz))
base.MemoryCopy(m,ad+by*432,g5,dW)
goto bN
ai:dZ= *_i32(a,uint32(b)+uint32(_consts[153]))
if dZ!=0{goto bU
}
bV:Fn11415(m,bA)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
goto aj
bU:bB=bA
d0=dZ
bW:g9= *_i32(a,uint32(bB))
Fn11415(m,g9)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
d1=d0-1
if d1!=0{bB=bB+12
d0=d1
goto bW
}
goto bV
ak:d2= *_i32(a,uint32(b)+uint32(_consts[144]))
if d2!=0{goto bX
}
bY:Fn11415(m,bC)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
goto al
bX:bD=bC
d3=d2
bZ:hc= *_i32(a,uint32(bD))
Fn11415(m,hc)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
d4=d3-1
if d4!=0{bD=bD+12
d3=d4
goto bZ
}
goto bY
am:aD=r
goto s
an:d5= *_i32(a,uint32(r)+12)
if d5!=0{goto b0
}
b1:d6= *_i32(a,uint32(r)+16)
if d6==0{goto r
}
d7=d6
goto ao
b0:Fn11415(m,d5)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
goto b1
ap:bG= *_i32(a,uint32(p))
if bG==10438120{goto L
}
if bG==0{goto b2
}
ea=bG
b3:Fn11415(m,ea)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
L:Fn11415(m,p)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
goto ar
b2:d8= *_i32(a,uint32(p)+12)
if d8!=0{goto b4
}
b5:d9= *_i32(a,uint32(p)+16)
if d9==0{goto L
}
ea=d9
goto b3
b4:Fn11415(m,d8)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
goto b5
aq:ec= *_i32(a,uint32(aF)+16)
*_i32(a,uint32(y)+16)=ec
*_i32(a,uint32(ec)+12)=y
ed=0
*_i32(a,uint32(y)+8)=ed
hp= *_i32(a,uint32(p)+16)
*_i32(a,uint32(y))=hp
hq= *_i32(a,uint32(p)+24)
*_i32(a,uint32(y)+4)=hq
*_i32(a,uint32(aF)+16)=y
*_i32(a,uint32(y)+12)=aF
bH=bF
bI=ed
goto t
}
func Fn2304(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,bw,fe,ff,fg,fh,fi,fj,cD,ay,cE,cF,cG,az,fk,fl int64
var aA,fm,fn,aB,fo,fp,aC,fq,w,aD,aE,aF,aG,aH,aI,aJ int64
var cH,x,cI,y,aK,aL,aM,aN,aO,aP,aQ,cJ,z,cK,fr,aR int64
var cL,cM,cN,g,d,k int64
var fs,b,o,r,bx,aS,cO,by,ft,bz,fu,fv,fw,cP,cQ,bA int32
var bB,bC,cR,s,cS,aa,h,fx,cT,cU,bD,cV,cW,cX,J,fy int32
var bE,cY,cZ,c0,c1,fz,bF,ab,fA,bG,bH,bI,c2,c3,c4,bJ int32
var c5,bK,c6,bL,fB,t,c7,A,bM,B,c8,c9,da,K,bN,aT int32
var fC,L,db,fD,fE,dc,fF,dd,bO,bP,bQ,bR,de,fG,bS,df int32
var bT,H,ac,fH,fI,dg,dh,fJ,fK,di,N,bU,fL,fM,dj,dk int32
var dl,dm,fN,fO,dn,ad,aU,fP,fQ,do,dp,fR,fS,dq,f,fT int32
var dr,fU,aV,ds,fV,dt,fW,du,fX,ae,p,fY,dv,dw,fZ,dx int32
var f0,dy,f1,f2,dz,f3,dA,f4,f5,af,dB,f6,f7,dC,f8,dD int32
var f9,dE,dF,aW,ga,dG,bV,O,gb,ag,dH,gc,gd,dI,ge,dJ int32
var gf,dK,dL,aX,gg,dM,bW,ah,ai,dN,gh,gi,dO,gj,dP,gk int32
var dQ,dR,aY,gl,dS,bX,P,gm,gn,gp,dT,gq,dU,gr,gs,gt int32
var gu,gv,gw,gx,gy,dV,gz,dW,gA,bY,gB,c,C,Q,gC,dX int32
var dY,aZ,a0,dZ,d0,d1,aj,R,a1,d2,ak,bZ,d3,d4,d5,d6 int32
var d7,b0,d8,d9,ea,eb,ec,b1,ed,gD,ee,ef,eg,eh,al,a2 int32
var a3,I,ei,am,q,b2,ej,b3,ek,a4,el,b4,em,a5,en,eo int32
var b5,ep,a6,eq,D,u,E,an,gE,a7,a8,b6,b7,er,b8,es int32
var et,b9,ao,ap,aq,S,T,U,a9,ba,eu,ev,ca,ew,ex,ey int32
var bb,bc,gF,gG,ez,gH,gI,bd,gJ,gK,gL,gM,eA,cb,eB,cc int32
var V,cd,ar,eC,ce,eD,eE,be,bf,eF,eG,gN,eH,eI,as,bg int32
var n,gO,gP,gQ,gR,gS,gT,gU,gV,gW,gX,gY,gZ,g0,g1,g2 int32
var g3,eJ,cf,cg,bh,g4,g5,g6,eK,eL,eM,eN,ch,g7,g8,g9 int32
var ha,eO,eP,eQ,eR,eS,eT,eU,ci,cj,eV,hb,hc,hd,he,eW int32
var at,W,ck,eX,cl,eY,bi,eZ,cm,e0,bj,e1,cn,e2,bk,e3 int32
var F,v,G,au,hf,bl,bm,co,cp,e4,cq,e5,e6,cr,av,aw int32
var ax,X,Y,Z,bn,bo,e7,e8,cs,e9,fa,fb,bp,bq,hg,hh int32
var l,ct,hi,hj,hk,hl,hm,hn,br,cu,ho,hp,hq,hr,cv,hs int32
var ht,hu,hv,cw,hw,hx,hy,hz,hA,fc,hB,cx,hC,hD,hE,cy int32
var hF,hG,hH,hI,fd,hJ,cz,hK,hL,hM,cA,hN,hO,hP,cB,hQ int32
var hR,hS,hT,cC,hU,hV,hW,hX,i,hY,hZ,h0,h1,h2,h3,h4 int32
var e int32
var bs,bt float32
var bu,bv float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=gG,gH,gL,gO,g2,g5,g8,hc,hh,hk,hq,hu,hy,hD,hG,hL
_,_,_,_=hO,hS,hW,h2
j=0
fs=m.G0
b=fs-384
m.G0=b
o=l0+80
r=l1+32
bw= *_i64(a,uint32(l1)+32)
bx=base.I32_wrap_i64(bw)
aS=1
cO=int32(*_u8(a,uint32(l1)+6))
switch cO-aS{case 0:goto O
case 1,6,9,54,55,56,57,58,59:goto P
case 2,46:g=j
d=j
goto c
case 3,5,7,8,10,11,13,14,15,20,21,22:goto Q
case 4,12,60:goto R
case 16:goto S
case 17,18:goto T
case 19:goto U
case 23,24,25,26,27,28,29,30,31,41,42,43,51:goto V
case 32,33,34:goto W
case 35,36,37:goto X
default:case 40,44:e=aS
goto b
case 45:goto Y
case 47:goto Z
case 48,49,50:goto aa
}
*_i32(a,uint32(b))=cO
Fn2272(m,l0,9555505,b)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
e= -1
b:m.G0=b+384
return e
c:k=Fn2248(m,l0,l1,g)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
br=int32(*_u8(a,uint32(l1)+4))
switch br-33{case 0:goto ab
case 1,2,3,4,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26:goto y
case 5:goto ac
case 27:goto ad
case 28:goto ae
case 29:goto af
default:}
if br==94{goto ag
}
if br!=120{goto y
}
cu=1
ho=int32(*_u8(a,uint32(l0)+40))
if ho&cu==0{i=cu
goto d
}
*_i64(a,uint32(b)+48)=k
hp= *(*int32)(unsafe.Add(a,_consts[148]))
hq=Fn37939(m,hp,9426677,b+48)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
i=cu
d:hY=int32(*_u8(a,uint32(l0)+40))
if hY&1==0{e=i
goto b
}
hZ=Fn2246(m,l1)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
*_i32(a,uint32(b)+32)=hZ
h1= *(*int32)(unsafe.Add(a,_consts[148]))
h2=Fn37939(m,h1,9723712,b+32)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
e=i
goto b
z:if uint64(cM)<uint64(cL){goto ah
}
cN=1
ai:g=cN
d=j
goto c
i:g=aR
d=bw
goto c
O:fr=int64(*_u8(a,uint32(o)))
aR=fr
goto i
aa:w= *_i64(a,uint32(r))
aD=56
aE=65280
aF=40
aG=16711680
aH=24
aI=4278190080
aJ=8
cH=w<<(uint(aD)%64)|w&aE<<(uint(aF)%64)|(w&aG<<(uint(aH)%64)|w&aI<<(uint(aJ)%64))|(int64(uint64(w)>>(uint(aJ)%64))&aI|int64(uint64(w)>>(uint(aH)%64))&aG|(int64(uint64(w)>>(uint(aF)%64))&aE|int64(uint64(w)>>(uint(aD)%64))))
x= *_i64(a,uint32(o))
cI=x<<(uint(aD)%64)|x&aE<<(uint(aF)%64)|(x&aG<<(uint(aH)%64)|x&aI<<(uint(aJ)%64))|(int64(uint64(x)>>(uint(aJ)%64))&aI|int64(uint64(x)>>(uint(aH)%64))&aG|(int64(uint64(x)>>(uint(aF)%64))&aE|int64(uint64(x)>>(uint(aD)%64))))
if cH!=cI{cL=cI
cM=cH
goto z
}
y= *_i64(a,uint32(l1+40))
aK=56
aL=65280
aM=40
aN=16711680
aO=24
aP=4278190080
aQ=8
cJ=y<<(uint(aK)%64)|y&aL<<(uint(aM)%64)|(y&aN<<(uint(aO)%64)|y&aP<<(uint(aQ)%64))|(int64(uint64(y)>>(uint(aQ)%64))&aP|int64(uint64(y)>>(uint(aO)%64))&aN|(int64(uint64(y)>>(uint(aM)%64))&aL|int64(uint64(y)>>(uint(aK)%64))))
z= *_i64(a,uint32(l0+88))
cK=z<<(uint(aK)%64)|z&aL<<(uint(aM)%64)|(z&aN<<(uint(aO)%64)|z&aP<<(uint(aQ)%64))|(int64(uint64(z)>>(uint(aQ)%64))&aP|int64(uint64(z)>>(uint(aO)%64))&aN|(int64(uint64(z)>>(uint(aM)%64))&aL|int64(uint64(z)>>(uint(aK)%64))))
if cJ!=cK{cL=cK
cM=cJ
goto z
}
g=0
d=j
goto c
Z:bY=0
gB=m.G0
c=gB-272
m.G0=c
C= *_i32(a,uint32(l0)+64)
if C==bY{goto aj
}
Q= *_i32(a,uint32(l0)+68)
if Q==0{goto ak
}
gC=int32(*_u8(a,uint32(C)))
dX=31
dY=gC&dX
if dY!=dX{goto al
}
if uint32(Q)<2{goto am
}
aZ=31
a0=1
an:dZ=int32(*_i8(a,uint32(a0+C)))
if 0<=dZ{goto ao
}
d0=a0+1
if Q!=d0{aZ=dZ&255+aZ<<7-128
a0=d0
goto an
}
l= -1
e:m.G0=c+272
if l!= -1{e=l
goto b
}
ct=0
hi=int32(*_u8(a,uint32(l0)+40))
if hi&1==ct{e=ct
goto b
}
hj= *(*int32)(unsafe.Add(a,_consts[148]))
hk=Fn37951(m,9731622,26,1,hj)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
e=ct
goto b
Y:fq= *_i64(a,uint32(o))
e=base.B2i32(fq!=0)
goto b
S:fR=int32(*_u8(a,uint32(l1)+5))
fS= *_i32(a,uint32(l1)+28)
if fS&12!=0{goto ap
}
dq=1024
aq:f=Fn2242(m,r,fR,dq)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
dr=Fn693(m,f)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
if dr==0{goto ar
}
du=1
*_i32(a,uint32(b)+376)=du
*_i32(a,uint32(b)+360)=du
fX= *_i32(a,uint32(l0)+64)
ae= *_i32(a,uint32(l0)+68)
p=Fn11462(m,(ae+28)&-8)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
*_i32(a,uint32(p)+16)=ae
*_i64(a,uint32(p)+8)=0
*_i64(a,uint32(p))=94489280513
dv=p+20
if ae!=0{goto as
}
at:dw=0
*_u8(a,uint32(ae+dv))=uint8(dw)
Fn697(m,dr,p,b+368,b+352,dw,256,0)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
dx= *_i32(a,uint32(p)+4)
if dx&64!=0{goto n
}
f0= *_i32(a,uint32(p))
dy=f0-1
*_i32(a,uint32(p))=dy
if dy!=0{goto n
}
if dx&128!=0{goto au
}
Fn11415(m,p)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
n:cF= *_i64(a,uint32(b)+368)
if cF<0{goto av
}
cG=1
if cF==0{aC=cG
goto o
}
f5=int32(*_u8(a,uint32(b)+360))
if f5!=7{aC=cG
goto o
}
af= *_i32(a,uint32(b)+352)
az=0
dB=0
f6=int32(*_u8(a,uint32(af)+8))
if f6&4!=0{goto aw
}
dD= *_i32(a,uint32(af)+16)
f9= *_i32(a,uint32(af)+12)
dE= *_i32(a,uint32(dD+(f9|base.I32_wrap_i64(az))<<2))
if dE== -1{bV=dB
goto p
}
dF=dE
ax:aW=dF+dD
fl= *_i64(a,uint32(aW)+16)
if fl!=az{goto A
}
ga= *_i32(a,uint32(aW)+24)
if ga!=0{goto A
}
O=aW
B:if O==0{goto j
}
gb=int32(*_u8(a,uint32(O)+8))
if gb!=7{goto j
}
ag= *_i32(a,uint32(O))
aA=0
dH=0
gc=int32(*_u8(a,uint32(ag)+8))
if gc&4!=0{goto ay
}
dJ= *_i32(a,uint32(ag)+16)
gf= *_i32(a,uint32(ag)+12)
dK= *_i32(a,uint32(dJ+(gf|base.I32_wrap_i64(aA))<<2))
if dK== -1{bW=dH
goto q
}
dL=dK
az:aX=dL+dJ
fn= *_i64(a,uint32(aX)+16)
if fn!=aA{goto C
}
gg= *_i32(a,uint32(aX)+24)
if gg!=0{goto C
}
ah=aX
D:if ah==0{goto j
}
ai= *_i32(a,uint32(O))
aB=1
dN=0
gh=int32(*_u8(a,uint32(ai)+8))
if gh&4!=0{goto aA
}
dP= *_i32(a,uint32(ai)+16)
gk= *_i32(a,uint32(ai)+12)
dQ= *_i32(a,uint32(dP+(gk|base.I32_wrap_i64(aB))<<2))
if dQ== -1{bX=dN
goto r
}
dR=dQ
aB:aY=dR+dP
fp= *_i64(a,uint32(aY)+16)
if fp!=aB{goto E
}
gl= *_i32(a,uint32(aY)+24)
if gl!=0{goto E
}
P=aY
F:if P==0{goto j
}
gm=int32(*_u8(a,uint32(ah)+8))
if gm==6{goto G
}
gn=int32(*_u8(a,uint32(P)+8))
if gn==4{goto G
}
j:Fn13803(m,b+352)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
dT= *_i32(a,uint32(f)+4)
if dT&64!=0{goto k
}
gq= *_i32(a,uint32(f))
dU=gq-1
*_i32(a,uint32(f))=dU
if dU!=0{goto k
}
if dT&128==0{goto aC
}
aD:Fn38023(m,f)
a=m.M
k:e= -1
goto b
U:s= *_i32(a,uint32(l0)+64)
if s==0{goto aE
}
cS=128
aa=int32(*_u8(a,uint32(l1)+5))
if uint32(cS)<=uint32(aa){goto aF
}
h=aa
aG:if aa==0{goto H
}
fx= *_i32(a,uint32(l1)+28)
if fx!=0{goto H
}
cT= *_i32(a,uint32(l1)+24)
if cT==0{goto aH
}
bD= *_i32(a,uint32(l0)+68)
cV=cT+h
if uint32(bD)<uint32(cV){goto aI
}
cW=cV
aJ:cX=bD
J=cW
aK:if aa==1{goto aL
}
ay=1
if uint32(J)<uint32(h){g=ay
d=j
goto c
}
bE=J+s
if base.B2i32(1023<uint32(J))&base.B2i32(9<=uint32(aa))==0{goto aM
}
bL=0
fB=m.G0
t=fB-1024
m.G0=t
c7=h-1
if uint32(bE-s)<=uint32(c7){goto aN
}
A=h+1
bM= -1024
aO:B=t+bM
*_i32(a,uint32(B+1052))=A
*_i32(a,uint32(B+1048))=A
*_i32(a,uint32(B+1044))=A
*_i32(a,uint32(B+1040))=A
*_i32(a,uint32(B+1036))=A
*_i32(a,uint32(B+1032))=A
*_i32(a,uint32(B+1028))=A
*_i32(a,uint32(B+1024))=A
c8=bM+32
if c8!=0{bM=c8
goto aO
}
c9=3
da=h&c9
if uint32(c9)<=uint32(c7){goto aP
}
bP=bL
aQ:bQ=h-bP
bR=r+bP
de=da
aR:fG=int32(*_u8(a,uint32(bR)))
*_i32(a,uint32(t+fG<<2))=bQ
bS=1
df=de-bS
if df!=0{bQ=bQ-bS
bR=bR+bS
de=df
goto aR
}
aS:bT=bE-h
if uint32(bT)<uint32(s){goto aT
}
H=s
aU:ac=0
aV:fH=int32(*_u8(a,uint32(r+ac)))
fI=int32(*_u8(a,uint32(H+ac)))
if fH!=fI{goto aW
}
dg=ac+1
if h!=dg{ac=dg
goto aV
}
N=H
f:m.G0=t+1024
bU=N
aX:if bU==0{goto aY
}
fL= *_i32(a,uint32(l0)+68)
fM= *_i32(a,uint32(l0)+64)
dj=bU
dk=fM
dl=fL
aZ:dm=dj-dk
*_i32(a,uint32(l0)+76)=dl-dm
fN= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=dm+fN
g=0
d=j
goto c
T:cP=int32(*_u8(a,uint32(l1)+5))
if cP==0{g=j
d=j
goto c
}
cQ=cP
bA=o
bB=r
a0:fi=int64(*_u8(a,uint32(bA)))
fj=int64(*_u8(a,uint32(bB)))
cD=fi-fj
if cD!=0{g=cD
d=j
goto c
}
bC=1
cR=cQ-bC
if cR!=0{cQ=cR
bA=bA+bC
bB=bB+bC
goto a0
}
g=0
d=j
goto c
R:fv=int32(*_u8(a,uint32(l1)+5))
fw= *_i32(a,uint32(l1)+28)
fh=Fn2318(m,r,o,fv,128,fw)
a=m.M
g=fh
d=j
goto c
X:bu=base.F64_reinterpret_i64(bw)
bv= *_f64(a,uint32(o))
bz=int32(*_u8(a,uint32(l1)+4))
switch bz-33{case 0:goto a1
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26:goto a2
case 27:goto a3
case 28:goto a4
case 29:goto a5
default:}
if bz==120{e=aS
goto b
}
a2: *_i32(a,uint32(b)+336)=bz
Fn2272(m,l0,9575237,b+336)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
e= -1
goto b
W:bs=base.F32_reinterpret_i32(bx)
bt= *_f32(a,uint32(o))
by=int32(*_u8(a,uint32(l1)+4))
switch by-33{case 0:goto a6
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26:goto a7
case 27:goto a8
case 28:goto a9
case 29:goto ba
default:}
if by==120{e=aS
goto b
}
a7: *_i32(a,uint32(b)+320)=by
Fn2272(m,l0,9575152,b+320)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
e= -1
goto b
V:fg= *_i64(a,uint32(o))
aR=fg
goto i
Q:ff=int64(*_u32(a,uint32(o)))
aR=ff
goto i
P:fe=int64(*_u16(a,uint32(o)))
aR=fe
goto i
a8:e=base.F32_gt(bs,bt)
goto b
ba:e=base.F32_lt(bs,bt)
goto b
a9:e=base.F32_eq(bs,bt)
goto b
a6:e=base.F32_ne(bs,bt)
goto b
a:return 0
a3:e=base.F64_gt(bu,bv)
goto b
a5:e=base.F64_lt(bu,bv)
goto b
a4:e=base.F64_eq(bu,bv)
goto b
a1:e=base.F64_ne(bu,bv)
goto b
aE:e=0
goto b
aF:h=cS
goto aG
H:fO= *_i32(a,uint32(l1)+24)
dn= *_i32(a,uint32(l0)+68)
ad=0
aU=dn
bb:if uint32(dn)<uint32(ad+h){goto bc
}
fP= *_i32(a,uint32(l1)+28)
cE=Fn2318(m,r,ad+s,h,aU,fP)
a=m.M
if cE==0{goto bd
}
do=1
dp=ad+do
if uint32(dp)<=uint32(fO-1){ad=dp
aU=aU-do
goto bb
}
g=cE
d=j
goto c
aH:cU= *_i32(a,uint32(l0)+68)
cX=cU
J=cU
goto aK
aI:cW=bD
goto aJ
aL:fy=Fn37982(m,s,base.I32_extend8_s(bx),J)
a=m.M
bU=fy
goto aX
aM:if J<h{g=ay
d=j
goto c
}
cY=h-2
cZ=bE-h
c0=1
c1=h-c0
fz=int32(*_u8(a,uint32(r+c1)))
bF=s
be:ab=Fn37982(m,bF,base.I32_extend8_s(bx),cZ+c0-bF)
a=m.M
if ab==0{g=ay
d=j
goto c
}
fA=int32(*_u8(a,uint32(ab+c1)))
if fA==fz{goto bf
}
bg:c6=ab+1
if uint32(c6)<=uint32(cZ){bF=c6
goto be
}
g=ay
d=j
goto c
bf:bG=0
if cY==bG{bK=bG
goto I
}
bH=l1+33
bI=ab+1
c2=cY
bh:c3=int32(*_u8(a,uint32(bH)))
c4=int32(*_u8(a,uint32(bI)))
if c3==c4{goto bi
}
bK=c3-c4
I:if bK==0{dj=ab
dk=s
dl=cX
goto aZ
}
goto bg
bi:bJ=1
c5=c2-bJ
if c5!=0{bH=bH+bJ
bI=bI+bJ
c2=c5
goto bh
}
bK=bG
goto I
aN:N=bL
goto f
aP:K=h
bN=bL
bj:aT=r+bN
fC=int32(*_u8(a,uint32(aT)))
L=2
*_i32(a,uint32(t+fC<<(uint(L)%32)))=K
db=1
fD=int32(*_u8(a,uint32(aT+db)))
*_i32(a,uint32(t+fD<<(uint(L)%32)))=K-db
fE=int32(*_u8(a,uint32(aT+L)))
*_i32(a,uint32(t+fE<<(uint(L)%32)))=K-L
dc=3
fF=int32(*_u8(a,uint32(aT+dc)))
*_i32(a,uint32(t+fF<<(uint(L)%32)))=K-dc
dd=4
bO=bN+dd
if h&-4!=bO{K=K-dd
bN=bO
goto bj
}
if da==0{goto aS
}
bP=bO
goto aQ
aT:N=0
goto f
bk:N=dh
goto f
aW:if h==ac{goto bl
}
dh=0
if H==bT{N=dh
goto f
}
fJ=int32(*_u8(a,uint32(H+h)))
fK= *_i32(a,uint32(t+fJ<<2))
di=H+fK
if uint32(di)<=uint32(bT){H=di
goto aU
}
goto bk
bl:N=H
goto f
aY:g=1
d=j
goto c
bc:g=1
d=j
goto c
bd: *_i32(a,uint32(l0)+76)=aU
fQ= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=fQ+ad
g=0
d=j
goto c
ap:dq=1032
goto aq
ar:aV= -1
ds= *_i32(a,uint32(f)+4)
if ds&64!=0{e=aV
goto b
}
fV= *_i32(a,uint32(f))
dt=fV-1
*_i32(a,uint32(f))=dt
if dt!=0{e=aV
goto b
}
if ds&128!=0{goto bm
}
Fn11415(m,f)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
e=aV
goto b
bm:Fn38023(m,f)
a=m.M
e=aV
goto b
as:base.MemoryCopy(m,dv,fX,ae)
goto at
au:Fn38023(m,p)
a=m.M
goto n
o:Fn13803(m,b+352)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
dV= *_i32(a,uint32(f)+4)
if dV&64!=0{goto J
}
gz= *_i32(a,uint32(f))
dW=gz-1
*_i32(a,uint32(f))=dW
if dW!=0{goto J
}
if dV&128!=0{goto bn
}
Fn11415(m,f)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
J:g=aC
d=0
goto c
G:gs= *_i32(a,uint32(l0)+64)
gt= *_i32(a,uint32(P))
*_i32(a,uint32(l0)+64)=gs+gt
gu= *_i32(a,uint32(l0)+72)
gv= *_i32(a,uint32(P))
*_i32(a,uint32(l0)+72)=gu+gv
gw= *_i32(a,uint32(ah))
gx= *_i32(a,uint32(gw)+16)
*_i32(a,uint32(l0)+76)=gx
aC=0
goto o
aC:Fn11415(m,f)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
e= -1
goto b
av:Fn13803(m,b+352)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
dz= *_i32(a,uint32(f)+4)
if dz&64!=0{goto k
}
f3= *_i32(a,uint32(f))
dA=f3-1
*_i32(a,uint32(f))=dA
if dA!=0{goto k
}
if dz&128!=0{goto aD
}
Fn11415(m,f)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
e= -1
goto b
p:O=bV
goto B
aw:fk=int64(*_u32(a,uint32(af)+20))
if uint64(az)<uint64(fk){goto bo
}
bp:O=0
goto B
bo:f7= *_i32(a,uint32(af)+16)
dC=f7+base.I32_wrap_i64(az)<<4
f8=int32(*_u8(a,uint32(dC)+8))
if f8!=0{bV=dC
goto p
}
goto bp
bq:bV=dB
goto p
A:dG= *_i32(a,uint32(aW)+12)
if dG!= -1{dF=dG
goto ax
}
goto bq
q:ah=bW
goto D
ay:fm=int64(*_u32(a,uint32(ag)+20))
if uint64(aA)<uint64(fm){goto br
}
bs:ah=0
goto D
br:gd= *_i32(a,uint32(ag)+16)
dI=gd+base.I32_wrap_i64(aA)<<4
ge=int32(*_u8(a,uint32(dI)+8))
if ge!=0{bW=dI
goto q
}
goto bs
bt:bW=dH
goto q
C:dM= *_i32(a,uint32(aX)+12)
if dM!= -1{dL=dM
goto az
}
goto bt
r:P=bX
goto F
aA:fo=int64(*_u32(a,uint32(ai)+20))
if uint64(aB)<uint64(fo){goto bu
}
bv:P=0
goto F
bu:gi= *_i32(a,uint32(ai)+16)
dO=gi+base.I32_wrap_i64(aB)<<4
gj=int32(*_u8(a,uint32(dO)+8))
if gj!=0{bX=dO
goto r
}
goto bv
bw:bX=dN
goto r
E:dS= *_i32(a,uint32(aY)+12)
if dS!= -1{dR=dS
goto aB
}
goto bw
bn:Fn38023(m,f)
a=m.M
g=aC
d=0
goto c
aj:l= -1
goto e
ak:l= -1
goto e
K:if uint32(Q)<=uint32(R){goto bx
}
a1=R+1
d2=int32(*_u8(a,uint32(R+C)))
ak=d2&127
if uint32(Q)<=uint32(a1+ak){l= -1
goto e
}
bZ=base.I32_extend8_s(d2)
if 0<=bZ{goto by
}
if ak!=0{goto bz
}
al=bY
a2=a1
bA:a3= -1
if al==a3{l=a3
goto e
}
if uint32(a2^-1)<uint32(al){l=a3
goto e
}
if uint32(Q)<uint32(al+a2){l=a3
goto e
}
I=al
ei=a2
bB:if uint32(aj)<=36{goto bC
}
*_i32(a,uint32(c)+128)=aj
ez=128
gH=Fn11088(m,c+144,ez,8433093,c+ez)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
bD:bd=l1+32
gJ=int32(*_u8(a,uint32(l0)+40))
if gJ&1!=0{goto bE
}
bF:eA=c+144
cb=Fn37997(m,eA)
a=m.M
if cb==0{goto bG
}
eB=int32(*_u8(a,uint32(eA)))
if eB==0{goto bH
}
cc=c+145
V=bd
cd=cb-1
ar=eB
bI:eC=int32(*_u8(a,uint32(V)))
if ar!=eC{be=V
bf=ar
goto s
}
if eC==0{be=V
bf=ar
goto s
}
if cd==0{be=V
bf=ar
goto s
}
ce=1
eD=V+ce
eE=int32(*_u8(a,uint32(cc)))
if eE!=0{cc=cc+ce
V=eD
cd=cd-ce
ar=eE
goto bI
}
be=eD
bf=0
s:eF=be
eG=bf
bJ:gN=int32(*_u8(a,uint32(eF)))
eH=eG-gN
bK:if eH!=0{goto bL
}
eI= *(*int32)(unsafe.Add(a,_consts[148]))
as=cb+bd
bM:bg=int32(*_u8(a,uint32(as)))
if bg==0{goto L
}
if bg==61{goto bN
}
if 9<uint32((bg-48)&255){goto bO
}
eP=0
eQ=as
eR=bg
bP:eS=10
eT=255
eU=48
ci=eP*eS+eR&eT-eU
cj=eQ+1
eV=int32(*_u8(a,uint32(cj)))
if uint32((eV-eU)&eT)<uint32(eS){eP=ci
eQ=cj
eR=eV
goto bP
}
hb=int32(*_u8(a,uint32(l0)+40))
if hb&1!=0{goto bQ
}
bR:if I==ci{as=cj
goto bM
}
l=0
goto e
al:aj=dY
R=1
goto K
am:l= -1
goto e
ao:d1= -1
if aZ==d1{l=d1
goto e
}
aj=aZ
R=a0
goto K
bx:l= -1
goto e
by:I=ak
ei=a1
goto bB
bz:d3=bZ&3
if 4<=uint32(ak){goto bS
}
ea=bY
eb=a1
bT:ec=ea
b1=eb+C
ed=0
bU:gD=int32(*_u8(a,uint32(b1)))
ee=gD|ec<<8
ef=1
eg=ed+ef
if eg&255!=d3{ec=ee
b1=b1+ef
ed=eg
goto bU
}
eh=ee
bV:al=eh
a2=R+(ak-1)&255+2
goto bA
bS:d4=bZ&124
d5=R+(d4-4)&252+5
d6=0
bW:d7=d6+4
if d7&255!=d4{d6=d7
goto bW
}
b0= *_i32(a,uint32(d5+C-4))
d8=8
d9=int32(uint32((b0^base.I32_rotr(b0,int32(16)))&-16711936)>>(uint(d8)%32))^base.I32_rotr(b0,d8)
if d3==0{eh=d9
goto bV
}
ea=d9
eb=d5
goto bT
bC:am=c+144
q= *_i32(a,uint32(aj<<2)+uint32(_consts[154]))
b2=127
if(am^q)&3!=0{goto bX
}
if q&3==0{goto bY
}
ej=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(am))=uint8(ej)
if ej==0{goto bZ
}
b3=c+145
ek=126
a4=q+1
if a4&3==0{D=b3
u=a4
E=ek
an=1
goto l
}
el=int32(*_u8(a,uint32(a4)))
*_u8(a,uint32(b3))=uint8(el)
if el==0{S=b3
T=a4
U=ek
goto g
}
b4=c+146
em=125
a5=q+2
if a5&3==0{D=b4
u=a5
E=em
an=1
goto l
}
en=int32(*_u8(a,uint32(a5)))
*_u8(a,uint32(b4))=uint8(en)
if en==0{S=b4
T=a5
U=em
goto g
}
eo=3
b5=c+147
ep=124
a6=q+eo
if a6&eo==0{D=b5
u=a6
E=ep
an=1
goto l
}
eq=int32(*_u8(a,uint32(a6)))
*_u8(a,uint32(b5))=uint8(eq)
if eq==0{S=b5
T=a6
U=ep
goto g
}
D=c+148
u=q+4
E=123
an=1
l:if an==0{bb=D
bc=u
goto t
}
gE=int32(*_u8(a,uint32(u)))
if gE==0{ao=D
ap=u
aq=E
goto u
}
if uint32(E)<4{ao=D
ap=u
aq=E
goto u
}
a7=D
a8=u
b6=E
b0:b7= *_i32(a,uint32(a8))
er= -2139062144
if(16843008-b7|b7)&er!=er{S=a7
T=a8
U=b6
goto g
}
*_i32(a,uint32(a7))=b7
b8=4
es=a7+b8
et=a8+b8
b9=b6-b8
if 3<uint32(b9){a7=es
a8=et
b6=b9
goto b0
}
ao=es
ap=et
aq=b9
u:if aq==0{bb=ao
bc=ap
goto t
}
S=ao
T=ap
U=aq
g:a9=S
ba=T
eu=U
b1:ev=int32(*_u8(a,uint32(ba)))
*_u8(a,uint32(a9))=uint8(ev)
if ev==0{bb=a9
bc=ba
goto t
}
ca=1
ew=a9+ca
ex=ba+ca
ey=eu-ca
if ey!=0{a9=ew
ba=ex
eu=ey
goto b1
}
bb=ew
bc=ex
t:gF=0
*_u8(a,uint32(bb))=uint8(gF)
gG=Fn37997(m,bc)
a=m.M
goto bD
bX:ao=am
ap=q
aq=b2
goto u
bY:D=am
u=q
E=b2
an=1
goto l
bZ:S=am
T=q
U=b2
goto g
bE: *_i32(a,uint32(c)+124)=bd
*_i32(a,uint32(c)+116)=C
*_i32(a,uint32(c)+112)=8691027
*_i32(a,uint32(c)+120)=c+144
gK= *(*int32)(unsafe.Add(a,_consts[148]))
gL=Fn37939(m,gK,9733113,c+112)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
goto bF
bG:eH=0
goto bK
bH:eF=bd
eG=0
goto bJ
bL:l=0
goto e
L:l=1
goto e
M:at=l0+80
W=c+144
ck=127
if(at^W)&3!=0{goto b2
}
if W&3==0{goto b3
}
eX=int32(*_u8(a,uint32(W)))
*_u8(a,uint32(at))=uint8(eX)
if eX==0{goto b4
}
cl=l0+81
eY=126
bi=c+145
if bi&3==0{F=cl
v=bi
G=eY
au=1
goto m
}
eZ=int32(*_u8(a,uint32(bi)))
*_u8(a,uint32(cl))=uint8(eZ)
if eZ==0{X=cl
Y=bi
Z=eY
goto h
}
cm=l0+82
e0=125
bj=c+146
if bj&3==0{F=cm
v=bj
G=e0
au=1
goto m
}
e1=int32(*_u8(a,uint32(bj)))
*_u8(a,uint32(cm))=uint8(e1)
if e1==0{X=cm
Y=bj
Z=e0
goto h
}
cn=l0+83
e2=124
bk=c+147
if bk&3==0{F=cn
v=bk
G=e2
au=1
goto m
}
e3=int32(*_u8(a,uint32(bk)))
*_u8(a,uint32(cn))=uint8(e3)
if e3==0{X=cn
Y=bk
Z=e2
goto h
}
F=l0+84
v=c+148
G=123
au=1
m:if au==0{bp=F
bq=v
goto v
}
hf=int32(*_u8(a,uint32(v)))
if hf==0{av=F
aw=v
ax=G
goto w
}
if uint32(G)<4{av=F
aw=v
ax=G
goto w
}
bl=F
bm=v
co=G
b5:cp= *_i32(a,uint32(bm))
e4= -2139062144
if(16843008-cp|cp)&e4!=e4{X=bl
Y=bm
Z=co
goto h
}
*_i32(a,uint32(bl))=cp
cq=4
e5=bl+cq
e6=bm+cq
cr=co-cq
if 3<uint32(cr){bl=e5
bm=e6
co=cr
goto b5
}
av=e5
aw=e6
ax=cr
w:if ax==0{bp=av
bq=aw
goto v
}
X=av
Y=aw
Z=ax
h:bn=X
bo=Y
e7=Z
b6:e8=int32(*_u8(a,uint32(bo)))
*_u8(a,uint32(bn))=uint8(e8)
if e8==0{bp=bn
bq=bo
goto v
}
cs=1
e9=bn+cs
fa=bo+cs
fb=e7-cs
if fb!=0{bn=e9
bo=fa
e7=fb
goto b6
}
bp=e9
bq=fa
v:hg=0
*_u8(a,uint32(bp))=uint8(hg)
hh=Fn37997(m,bq)
a=m.M
goto L
N:if eW==0{goto M
}
l=0
goto e
b7:he=int32(*_u8(a,uint32(as)+2))
eW=0-he
goto N
bN:n=ei+C
switch aj-12{case 0,7,10:goto b8
default:case 11:goto b9
}
ca:if I==0{goto x
}
eJ=I
cf=128
cg=n
bh=0
cb:if uint32(bh)<=125{goto cc
}
cd:eK=2
eL=1
eM=eJ-eL
if eM!=0{eJ=eM
cf=cf-eK
cg=cg+eL
bh=bh+eK
goto cb
}
x:eN=1
ch=as+eN
g7=int32(*_u8(a,uint32(l0)+40))
if g7&eN!=0{goto ce
}
cf:ha=Fn37990(m,c+144,ch)
a=m.M
if ha==0{goto M
}
eO=int32(*_u8(a,uint32(ch)))
if eO==120{goto b7
}
eW=120-eO
goto N
b9:if uint32(I)<12{goto ca
}
gQ=int32(*_u8(a,uint32(n)))
gR=int32(*_u8(a,uint32(n)+1))
gS=int32(*_u8(a,uint32(n)+2))
gT=int32(*_u8(a,uint32(n)+3))
gU=int32(*_u8(a,uint32(n)+4))
gV=int32(*_u8(a,uint32(n)+5))
gW=int32(*_u8(a,uint32(n)+6))
gX=int32(*_u8(a,uint32(n)+7))
gY=int32(*_u8(a,uint32(n)+8))
gZ=int32(*_u8(a,uint32(n)+9))
g0=int32(*_u8(a,uint32(n)+10))
g1=int32(*_u8(a,uint32(n)+11))
*_i32(a,uint32(c+108))=g1
*_i32(a,uint32(c+104))=g0
*_i32(a,uint32(c+100))=gZ
*_i32(a,uint32(c+96))=gY
*_i32(a,uint32(c+92))=gX
*_i32(a,uint32(c+88))=gW
*_i32(a,uint32(c+84))=gV
*_i32(a,uint32(c+80))=gU
*_i32(a,uint32(c)+76)=gT
*_i32(a,uint32(c)+72)=gS
*_i32(a,uint32(c)+68)=gR
*_i32(a,uint32(c)+64)=gQ
g2=Fn11088(m,c+144,128,9190733,c- -64)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
goto x
b8: *_i32(a,uint32(c)+52)=n
*_i32(a,uint32(c)+48)=I
gO=Fn11088(m,c+144,128,8605243,c+48)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
goto x
cc:g4=int32(*_u8(a,uint32(cg)))
*_i32(a,uint32(c)+32)=g4
g5=Fn11088(m,c+144+bh,cf,8432610,c+32)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
goto cd
ce: *_i32(a,uint32(c)+24)=ch
*_i32(a,uint32(c)+16)=8691027
*_i32(a,uint32(c)+20)=c+144
g8=Fn37939(m,eI,9736051,c+16)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
goto cf
bO:l=0
goto e
bQ: *_i32(a,uint32(c)+8)=I
*_i32(a,uint32(c)+4)=ci
*_i32(a,uint32(c))=8691027
hc=Fn37939(m,eI,9724212,c)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
goto bR
b2:av=at
aw=W
ax=ck
goto w
b3:F=at
v=W
G=ck
au=1
goto m
b4:X=at
Y=W
Z=ck
goto h
ah:cN= -1
goto ai
y: *_i32(a,uint32(b)+16)=br
Fn2272(m,l0,9575200,b+16)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
e= -1
goto b
ag:cC=base.B2i32(k&d!=d)
hU=int32(*_u8(a,uint32(l0)+40))
if hU&1==0{i=cC
goto d
}
*_i32(a,uint32(b+312))=cC
*_i64(a,uint32(b+304))=d
*_i64(a,uint32(b)+296)=d
*_i64(a,uint32(b)+288)=k
hV= *(*int32)(unsafe.Add(a,_consts[148]))
hW=Fn37939(m,hV,9104522,b+288)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
i=cC
goto d
ac:cB=base.B2i32(k&d==d)
hQ=int32(*_u8(a,uint32(l0)+40))
if hQ&1==0{i=cB
goto d
}
*_i32(a,uint32(b+280))=cB
*_i64(a,uint32(b+272))=d
*_i64(a,uint32(b)+264)=d
*_i64(a,uint32(b)+256)=k
hR= *(*int32)(unsafe.Add(a,_consts[148]))
hS=Fn37939(m,hR,9104493,b+256)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
i=cB
goto d
ad:hI= *_i32(a,uint32(l0)+40)
fd=hI&1
hJ=int32(*_u8(a,uint32(l1)))
if hJ&8!=0{goto cg
}
cA=base.B2i32(k<d)
if fd==0{i=cA
goto d
}
*_i32(a,uint32(b+208))=cA
*_i64(a,uint32(b)+200)=d
*_i64(a,uint32(b)+192)=k
hN= *(*int32)(unsafe.Add(a,_consts[148]))
hO=Fn37939(m,hN,9104476,b+192)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
i=cA
goto d
af:hA= *_i32(a,uint32(l0)+40)
fc=hA&1
hB=int32(*_u8(a,uint32(l1)))
if hB&8!=0{goto ch
}
cy=base.B2i32(d<k)
if fc==0{i=cy
goto d
}
*_i32(a,uint32(b+144))=cy
*_i64(a,uint32(b)+136)=d
*_i64(a,uint32(b)+128)=k
hF= *(*int32)(unsafe.Add(a,_consts[148]))
hG=Fn37939(m,hF,9104459,b+128)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
i=cy
goto d
ae:cw=base.B2i32(k==d)
hw=int32(*_u8(a,uint32(l0)+40))
if hw&1==0{i=cw
goto d
}
*_i32(a,uint32(b+112))=cw
*_i64(a,uint32(b)+104)=d
*_i64(a,uint32(b)+96)=k
hx= *(*int32)(unsafe.Add(a,_consts[148]))
hy=Fn37939(m,hx,9104287,b+96)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
i=cw
goto d
ab:cv=base.B2i32(k!=d)
hs=int32(*_u8(a,uint32(l0)+40))
if hs&1==0{i=cv
goto d
}
*_i32(a,uint32(b+80))=cv
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=k
ht= *(*int32)(unsafe.Add(a,_consts[148]))
hu=Fn37939(m,ht,9104305,b- -64)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
i=cv
goto d
ch:cx=base.B2i32(uint64(d)<uint64(k))
if fc==0{i=cx
goto d
}
*_i32(a,uint32(b+176))=cx
*_i64(a,uint32(b)+168)=d
*_i64(a,uint32(b)+160)=k
hC= *(*int32)(unsafe.Add(a,_consts[148]))
hD=Fn37939(m,hC,9104270,b+160)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
i=cx
goto d
cg:cz=base.B2i32(uint64(k)<uint64(d))
if fd==0{i=cz
goto d
}
*_i32(a,uint32(b+240))=cz
*_i64(a,uint32(b)+232)=d
*_i64(a,uint32(b)+224)=k
hK= *(*int32)(unsafe.Add(a,_consts[148]))
hL=Fn37939(m,hK,9104323,b+224)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
i=cz
goto d
}
func Fn2705(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,gb,gc,gd,k,b6,b7,b8,aX,au,ge,A,K,b9,gf,B int32
var ca,gg,aY,cb,cc,gh,d,aZ,gi,a0,cd,ce,cf,cg,ch,ci int32
var cj,av,gj,v,p,w,gk,gl,ck,U,C,cl,gm,a1,cm,cn int32
var gn,f,co,cp,gp,l,V,cq,cr,gq,gr,cs,ct,gs,cu,gt int32
var cv,a2,cw,a3,cx,gu,g,cy,gv,gw,gx,a4,a5,a6,gy,gz int32
var gA,gB,a7,cz,a8,cA,cB,a9,cC,q,cD,gC,cE,cF,cG,gD int32
var cH,cI,cJ,gE,cK,cL,cM,gF,cN,cO,cP,gG,cQ,gH,cR,cS int32
var gI,aw,gJ,cT,cU,gK,ax,cV,ay,cW,ba,cX,cY,bb,cZ,gL int32
var gM,b,c0,c1,gN,c,W,gO,bc,X,r,gP,c2,c3,az,bd int32
var c4,be,n,gQ,c5,c6,bf,c7,bg,c8,c9,da,db,gR,gS,gT int32
var D,dc,gU,gV,gW,gX,gY,gZ,g0,g1,g2,g3,g4,dd,g5,de int32
var g6,g7,bh,o,g8,g9,ha,bi,aA,bj,s,hb,i,df,aB,e int32
var hc,hd,he,aC,dg,dh,hf,di,hg,j,x,t,Y,aD,bk,L int32
var dj,bl,dk,dl,aE,dm,bm,dn,do,dp,dq,dr,ds,hh,hi,bn int32
var hj,hk,dt,du,dv,dw,hl,dx,dy,dz,dA,hm,Z,aF,aG,dB int32
var aa,ab,hn,E,dC,bo,bp,dD,dE,dF,dG,dH,dI,dJ,bq,br int32
var dK,dL,aH,dM,dN,dO,dP,dQ,dR,dS,dT,ac,ad,dU,bs,bt int32
var dV,dW,dX,dY,dZ,d0,d1,bu,bv,d2,d3,aI,d4,d5,d6,d7 int32
var d8,d9,ea,eb,ec,ae,ed,af,ho,ee,ef,F,hp,ag,eg,bw int32
var bx,eh,ei,ej,ek,el,em,en,by,bz,eo,ep,aJ,eq,er,es int32
var et,eu,ev,ew,ex,ey,ah,ez,ai,hq,eA,eB,G,hr,aj,eC int32
var bA,bB,eD,eE,eF,eG,eH,eI,eJ,bC,bD,eK,eL,aK,eM,eN int32
var eO,eP,eQ,eR,eS,eT,bE,eU,eV,eW,ak,eX,al,H,am,eY int32
var bF,bG,eZ,e0,e1,e2,e3,e4,e5,bH,bI,e6,e7,aL,e8,e9 int32
var fa,fb,fc,fd,fe,ff,bJ,fg,aM,hs,ht,hu,hv,I,y,fh int32
var hw,hx,fi,hy,bK,an,bL,hz,aN,fj,hA,aO,hB,N,ao,hC int32
var bM,bN,aP,aQ,aR,fk,hD,hE,hF,aS,bO,fl,hG,hH,hI,fm int32
var hJ,bP,hK,hL,fn,hM,hN,hO,hP,fo,hQ,fp,hR,hS,fq,hT int32
var aT,hU,fr,fs,ft,fu,fv,fw,hV,u,bQ,fx,fy,fz,z,fA int32
var fB,fC,fD,fE,fF,fG,fH,fI,fJ,bR,fK,hW,hX,O,P,Q int32
var bS,hY,bT,bU,bV,R,fL,ap,hZ,h0,fM,bW,h1,bX,S,fN int32
var h2,h3,h4,fO,h5,fP,fQ,fR,fS,aq,bY,aU,fT,bZ,fU,fV int32
var b0,fW,h6,h7,b1 int32
var ar,b2,h8,fX,as,b3,h9,fY,b4,ia,fZ,b5,ib,f0,aV,ic int64
var f1,aW,id,f2,J,ie,ig,ih,f3,f4,ii,f5,at,T,ij,ik int64
var f6,f7,il,f8,f9,im,in,io,ip,iq,ir,is,it,iu,iv,iw int64
var ga,ix,iy,iz,iA int64
_=hC
h=0
gb=m.G0
gc=m.G4
if gb-gc<65536{goto T
}
gd=m.G0
k=gd-96
m.G0=k
b6=0
*_i32(a,uint32(k)+48)=b6
*_i32(a,uint32(k)+44)=b6
b7=k+52
if b7!=0{goto U
}
b8=0
V:if b8==0{b1=h
goto s
}
*_i32(a,uint32(k)+92)=l1
*_i32(a,uint32(k)+88)=l0
*_i32(a,uint32(k)+52)=1
aX=k+52
au=0
ge=m.G0
A=ge-48
m.G0=A
K=k+88
if K==au{b=au
goto i
}
b9= *_i32(a,uint32(K))
gf= *_i32(a,uint32(K)+4)
B=A+8
ca=2
if b9==0{aY=ca
goto t
}
if B==0{aY=ca
goto t
}
ar=0
*_i64(a,uint32(B)+32)=ar
*_i64(a,uint32(B)+24)=ar
*_i64(a,uint32(B)+16)=ar
*_i64(a,uint32(B)+8)=ar
*_i64(a,uint32(B))=ar
gg=Fn29852(m,b9,gf,B,A+12,A+16,A+20,A+24,0)
a=m.M
aY=gg
t:if aY!=0{b=au
goto i
}
b2=1
cb=328
cc=0
h8=base.I64_div_u_s(int64(2147418112),b2)
fX=base.I64_extend_i32_u(cb)
if 4294967295<uint64(b2*fX){d=cc
goto u
}
if uint64(h8)<uint64(fX){d=cc
goto u
}
gh=Fn38024(m,base.I32_wrap_i64(b2),cb)
a=m.M
d=gh
u:if d==0{b=au
goto i
}
if aX==0{goto W
}
aZ= *_i32(a,uint32(aX))
if 8<uint32(aZ){goto c
}
if int32(1)<<(uint(aZ)%32)&394==0{goto c
}
gi= *_i32(a,uint32(aX)+4)
a0=aZ
cd=gi
X:if a0&13==1{goto Y
}
ce=19028
Z: *_i32(a,uint32(d)+204)=ce
cf=d+4
if cf!=0{goto aa
}
cj=0
ab:if cj==0{goto c
}
*_i32(a,uint32(d)+168)=cd
*_i32(a,uint32(d)+56)=1
*_i32(a,uint32(d)+44)=a0
av=0
gj=m.G0
v=gj-48
m.G0=v
if K==av{q=av
goto b
}
p= *_i32(a,uint32(K))
if p==0{q=av
goto b
}
w= *_i32(a,uint32(K)+4)
if w==0{q=av
goto b
}
if uint32(w)<20{goto j
}
gk= *_i32(a,uint32(p))
if gk!=1179011410{goto m
}
gl= *_i32(a,uint32(p)+8)
if gl!=1346520407{goto m
}
ck= *_i32(a,uint32(p)+4)
if uint32(ck+9)<17{goto m
}
U=ck+8
if uint32(U)<uint32(w){a2=U
cw=h
goto ac
}
if uint32(w)<uint32(U){q=0
goto b
}
a2=w
cw=base.B2i32(uint32(w)<uint32(U))
ac:a3=0
b5=1
cx=68
ib=base.I64_div_u_s(int64(2147418112),b5)
f0=base.I64_extend_i32_u(cx)
if 4294967295<uint64(b5*f0){g=a3
goto v
}
if uint64(ib)<uint64(f0){g=a3
goto v
}
gu=Fn38024(m,base.I32_wrap_i64(b5),cx)
a=m.M
g=gu
v:if g==0{q=a3
goto b
}
*_i64(a,uint32(g)+40)= -4294967295
*_i32(a,uint32(g)+20)=0
*_i64(a,uint32(g)+32)= -1
*_i32(a,uint32(g)+16)=p
*_i32(a,uint32(g)+12)=a2
*_i32(a,uint32(g)+8)=U
*_i32(a,uint32(g)+4)=a2
*_i32(a,uint32(g))=12
*_i32(a,uint32(g)+64)=g+60
*_i32(a,uint32(g)+56)=g+52
cy=19029
gv= *_i32(a,uint32(p)+12)
if gv==540561494{a4=cy
a5=25651792
goto w
}
gw= *_i32(a,uint32(p)+12)
if gw==1278758998{a4=cy
a5=25651804
goto w
}
gx= *_i32(a,uint32(p)+12)
if gx!=1480085590{goto ad
}
a4=19030
a5=25651816
w:a6=m.T0[a4].(func(*base.Module,int32)int32)(m,g)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
if a6==0{goto ae
}
af:if a6==2{goto n
}
if cw|base.B2i32(a6!=1)==0{goto n
}
gz= *_i32(a,uint32(a5)+8)
gA=m.T0[gz].(func(*base.Module,int32)int32)(m,g)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
if gA==0{goto n
}
a7=0
x:if a7==0{goto ag
}
if g!=0{goto ah
}
j:q=0
b:m.G0=v+48
*_i32(a,uint32(d))=q
if q==0{goto c
}
cD=0
if q==cD{cE=cD
goto ai
}
gC= *_i32(a,uint32(q+4)+28)
cE=gC
ai: *_i32(a,uint32(d)+208)=cE
cF= *_i32(a,uint32(d))
cG=0
if cF==cG{cH=cG
goto aj
}
gD= *_i32(a,uint32(cF+8)+28)
cH=gD
aj: *_i32(a,uint32(d)+212)=cH
cI= *_i32(a,uint32(d))
cJ=0
if cI==cJ{cK=cJ
goto ak
}
gE= *_i32(a,uint32(cI+12)+28)
cK=gE
ak: *_i32(a,uint32(d)+216)=cK
cL= *_i32(a,uint32(d))
cM=0
if cL==cM{cN=cM
goto al
}
gF= *_i32(a,uint32(cL+16)+28)
cN=gF
al: *_i32(a,uint32(d)+220)=cN
cO= *_i32(a,uint32(d))
cP=0
if cO==cP{cQ=cP
goto am
}
gG= *_i32(a,uint32(cO+20)+28)
cQ=gG
am: *_i32(a,uint32(d)+224)=cQ
gH= *_i32(a,uint32(d)+208)
aV=base.I64_extend_i32_u(gH<<2)
cR= *_i32(a,uint32(d)+212)
cS=0
if aV!=0{goto an
}
ao:gI=Fn38024(m,base.I32_wrap_i64(aV),cR)
a=m.M
aw=gI
y: *_i32(a,uint32(d)+244)=aw
if aw==0{goto c
}
gJ= *_i32(a,uint32(d)+208)
aW=base.I64_extend_i32_u(gJ<<2)
cT= *_i32(a,uint32(d)+212)
cU=0
if aW!=0{goto ap
}
aq:gK=Fn38024(m,base.I32_wrap_i64(aW),cT)
a=m.M
ax=gK
z: *_i32(a,uint32(d)+248)=ax
if ax==0{goto c
}
cV=0
*_i32(a,uint32(d)+252)=cV
base.MemoryFill(m,d+256,cV,int32(68))
*_i32(a,uint32(d)+324)=1
b=d
i:m.G0=A+48
if b==0{b1=h
goto s
}
c0=k+48
c1=k+44
gN=m.G0
c=gN+ -64
m.G0=c
if b==0{P=h
goto f
}
if c0==0{P=h
goto f
}
if c1==0{P=h
goto f
}
W= *_i32(a,uint32(b)+324)
gO= *_i32(a,uint32(b)+224)
if gO<W{P=h
goto f
}
bc= *_i32(a,uint32(b)+204)
X= *_i32(a,uint32(b)+212)
r= *_i32(a,uint32(b)+208)
gP= *_i32(a,uint32(b))
c2=0
if c==c2{dc=c2
goto ar
}
c3=0
*_i32(a,uint32(c)+56)=c3
J=0
*_i64(a,uint32(c)+48)=J
*_i64(a,uint32(c)+40)=J
*_i64(a,uint32(c)+32)=J
*_i64(a,uint32(c)+24)=J
*_i64(a,uint32(c)+16)=J
*_i64(a,uint32(c)+8)=J
*_i64(a,uint32(c))=J
*_i32(a,uint32(c)+60)=gP
if W<c3{D=h
goto d
}
az= *_i32(a,uint32(c)+60)
if az==0{D=h
goto d
}
bd= *_i32(a,uint32(az)+48)
if bd<W{D=h
goto d
}
c4= *_i32(a,uint32(az)+52)
if c4==0{D=h
goto d
}
if W!=0{goto as
}
be=bd
at:n=c4
au:gQ= *_i32(a,uint32(n)+32)
if gQ!=be{goto av
}
c6= *_i32(a,uint32(n)+44)
bf= *_i32(a,uint32(n)+40)
c7= *_i32(a,uint32(az)+16)
bg= *_i32(a,uint32(n)+52)
if bg==0{goto aw
}
c8= *_i32(a,uint32(n)+48)
if bf!=0{goto ax
}
c9=0
ay:da=c6+bg+c9
db=c8
az:if c7==0{D=h
goto d
}
*_i32(a,uint32(c)+4)=bd
*_i32(a,uint32(c))=be
ie= *_i64(a,uint32(n))
*_i64(a,uint32(c)+8)=ie
ig= *_i64(a,uint32(n)+8)
*_i64(a,uint32(c)+16)=ig
gR= *_i32(a,uint32(n)+16)
*_i32(a,uint32(c)+44)=gR
ih= *_i64(a,uint32(n)+20)
*_i64(a,uint32(c)+24)=ih
gS= *_i32(a,uint32(n)+28)
*_i32(a,uint32(c)+48)=gS
gT= *_i32(a,uint32(n)+36)
*_i32(a,uint32(c)+32)=gT
*_i32(a,uint32(c)+36)=c7+db
*_i32(a,uint32(c)+40)=da
D=1
d:dc=D
ar:if dc==0{P=h
goto f
}
gU= *_i32(a,uint32(b)+252)
gV= *_i32(a,uint32(c)+24)
gW= *_i32(a,uint32(c))
if gW==1{goto A
}
gX= *_i32(a,uint32(b)+320)
gY= *_i32(a,uint32(c)+44)
if gY!=0{goto aA
}
aB:g0= *_i32(a,uint32(c)+16)
if g0!=r{goto B
}
g1= *_i32(a,uint32(c)+20)
if g1==X{goto A
}
B:g2= *_i32(a,uint32(b)+284)
if g2!=1{goto C
}
g3= *_i32(a,uint32(b)+272)
g4= *_i32(a,uint32(b)+276)
if gX|base.B2i32(g3==r)&base.B2i32(g4==X)==0{goto C
}
A:f3=base.I64_extend_i32_u(r)*base.I64_extend_i32_u(X)<<2
if 4294967295<uint64(f3){O=h
goto g
}
dd=base.I32_wrap_i64(f3)
if dd!=0{goto aC
}
aD:bh=1
aE:ii=int64(*_i32(a,uint32(c)+20))
o=r<<2
f5=ii*base.I64_extend_i32_u(o)
if 4294967295<uint64(f5){O=h
goto g
}
*_u32(a,uint32(b)+68)=uint32(f5)
*_i32(a,uint32(b)+64)=o
g8= *_i32(a,uint32(b)+244)
g9= *_i32(a,uint32(c)+12)
ha= *_i32(a,uint32(c)+8)
bi=2
*_i32(a,uint32(b)+60)=g8+g9*o+ha<<(uint(bi)%32)
aA= *_i32(a,uint32(c)+36)
bj= *_i32(a,uint32(c)+40)
s=b+4
hb=m.G0
i=hb-144
m.G0=i
if aA==0{I=bi
goto e
}
if s==0{I=bi
goto e
}
at=0
*_i64(a,uint32(s)+32)=at
*_i64(a,uint32(s)+24)=at
*_i64(a,uint32(s)+16)=at
*_i64(a,uint32(s)+8)=at
*_i64(a,uint32(s))=at
df=Fn29852(m,aA,bj,s,b+8,b+12,b+16,b+20,0)
a=m.M
switch df{case 0:goto aF
default:case 7:I=3
goto e
}
I=df
e:m.G0=i+144
if I!=0{O=h
goto g
}
y=b+256
fh=gV+gU
hw= *_i32(a,uint32(c))
if hw<2{goto h
}
hx= *_i32(a,uint32(c)+48)
if hx|bh!=0{goto h
}
fi= *_i32(a,uint32(c)+20)
hy= *_i32(a,uint32(b)+284)
if hy!=0{goto aG
}
if fi<=0{goto h
}
bP=0
aH:hK= *_i32(a,uint32(c)+8)
hL= *_i32(a,uint32(c)+12)
fn=(hK+(bP+hL)*r)<<2
hM= *_i32(a,uint32(b)+244)
hN= *_i32(a,uint32(b)+248)
hO= *_i32(a,uint32(c)+16)
m.T0[bc].(func(*base.Module,int32,int32,int32))(m,fn+hM,hN+fn,hO)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
fo=bP+1
hQ= *_i32(a,uint32(c)+20)
if fo<hQ{bP=fo
goto aH
}
h: *_i32(a,uint32(b)+252)=fh
*_i32(a,uint32(b)+320)=bh
ip= *_i64(a,uint32(c)+56)
*_i64(a,uint32(y)+56)=ip
iq= *_i64(a,uint32(c)+48)
*_i64(a,uint32(y)+48)=iq
ir= *_i64(a,uint32(c)+40)
*_i64(a,uint32(y)+40)=ir
is= *_i64(a,uint32(c)+32)
*_i64(a,uint32(y)+32)=is
it= *_i64(a,uint32(c)+24)
*_i64(a,uint32(y)+24)=it
iu= *_i64(a,uint32(c)+16)
*_i64(a,uint32(y)+16)=iu
iv= *_i64(a,uint32(c)+8)
*_i64(a,uint32(y)+8)=iv
iw= *_i64(a,uint32(c))
*_i64(a,uint32(y))=iw
ga=base.I64_extend_i32_u(r)*base.I64_extend_i32_u(X)<<2
if 4294967295<uint64(ga){O=h
goto g
}
fp=base.I32_wrap_i64(ga)
if fp!=0{goto aI
}
aJ:fq=1
hT= *_i32(a,uint32(b)+284)
if hT!=fq{goto o
}
aT= *_i32(a,uint32(b)+276)
if aT<=0{goto o
}
hU= *_i32(a,uint32(b)+264)
fr=2
fs=hU<<(uint(fr)%32)
ft= *_i32(a,uint32(b)+268)
fu=ft*o
fv= *_i32(a,uint32(b)+248)
fw=aT&7
hV= *_i32(a,uint32(b)+272)
u=hV<<(uint(fr)%32)
if uint32(aT)<8{goto aK
}
bQ=fv+fs
fx=aT&2147483640
aL:fy=fu+bQ
fz=0
z=base.B2i32(u==fz)
if z==fz{goto aM
}
aN:fA=fy+o
if z==0{goto aO
}
aP:fB=fA+o
if z==0{goto aQ
}
aR:fC=fB+o
if z==0{goto aS
}
aT:fD=fC+o
if z==0{goto aU
}
aV:fE=fD+o
if z==0{goto aW
}
aX:fF=fE+o
if z==0{goto aY
}
aZ:if z==0{goto a0
}
a1:fG=bQ+r<<5
fH=fx-8
if fH!=0{bQ=fG
fx=fH
goto aL
}
if fw==0{goto o
}
fI=fG+ft*r<<2
a2:fJ=fw
bR=fI
a3:if u!=0{goto a4
}
a5:fK=fJ-1
if fK!=0{fJ=fK
bR=o+bR
goto a3
}
o:hW= *_i32(a,uint32(b)+324)
*_i32(a,uint32(b)+324)=hW+1
hX= *_i32(a,uint32(b)+244)
*_i32(a,uint32(c0))=hX
*_i32(a,uint32(c1))=fh
O=fq
g:P=O
f:m.G0=c- -64
if P==0{bY=h
goto D
}
Q=k+8
bS=0
if b==bS{bT=bS
goto E
}
if Q==0{bT=bS
goto E
}
hY= *_i32(a,uint32(b)+240)
*_i32(a,uint32(Q)+32)=hY
ix= *_i64(a,uint32(b)+232)
*_i64(a,uint32(Q)+24)=ix
iy= *_i64(a,uint32(b)+224)
*_i64(a,uint32(Q)+16)=iy
iz= *_i64(a,uint32(b)+216)
*_i64(a,uint32(Q)+8)=iz
iA= *_i64(a,uint32(b)+208)
*_i64(a,uint32(Q))=iA
bT=1
E:if bT==0{bY=h
goto D
}
bU= *_i32(a,uint32(k)+8)
bV= *_i32(a,uint32(k)+12)
R=0
fL= *_i32(a,uint32(k)+48)
if fL==R{aq=R
goto k
}
if bU<=0{aq=R
goto k
}
if bV<=0{aq=R
goto k
}
ap=Fn2712(m,bU,bV)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
if ap==0{aq=R
goto k
}
*_i32(a,uint32(ap)+uint32(_consts[155]))=0
*_i32(a,uint32(ap)+uint32(_consts[156]))=1
h0= *_i32(a,uint32(ap)+uint32(_consts[157]))
fM=fL
bW=R
a6:h1= *_i32(a,uint32(h0+bW<<2))
bX=h1
S=fM
fN=bU
a7:h2=int32(*_u8(a,uint32(S+2)))
h3=int32(*_u8(a,uint32(S+3)))
h4=int32(*_u8(a,uint32(S)))
fO=1
h5=int32(*_u8(a,uint32(S+fO)))
*_i32(a,uint32(bX))=h2|((h3^-1)&254<<23|h4<<16|h5<<8)
fP=4
fQ=S+fP
fR=fN-fO
if fR!=0{bX=bX+fP
S=fQ
fN=fR
goto a7
}
fS=bW+1
if fS!=bV{fM=fQ
bW=fS
goto a6
}
aq=ap
k:bY=aq
D:if b!=0{goto a8
}
a9:b1=bY
s:m.G0=k+96
return b1
T:base.Wasm_trap_unreachable()
for{}
U: *_i64(a,uint32(b7))=1
b8=1
goto V
c:ay= *_i32(a,uint32(d))
if ay!=0{goto ba
}
bb:gL= *_i32(a,uint32(d)+244)
Fn38023(m,gL)
a=m.M
gM= *_i32(a,uint32(d)+248)
Fn38023(m,gM)
a=m.M
Fn38023(m,d)
a=m.M
b=0
goto i
W:a0=1
cd=0
goto X
Y:ce=19027
goto Z
aa:cg=0
base.MemoryFill(m,cf,cg,int32(200))
ch=d+44
if ch!=0{goto bc
}
ci=cg
bd:cj=base.B2i32(ci!=0)
goto ab
bc:base.MemoryFill(m,ch,int32(0),int32(84))
ci=1
goto bd
m:C=v+8
cl=2
if p==0{a1=cl
goto F
}
if C==0{a1=cl
goto F
}
as=0
*_i64(a,uint32(C)+32)=as
*_i64(a,uint32(C)+24)=as
*_i64(a,uint32(C)+16)=as
*_i64(a,uint32(C)+8)=as
*_i64(a,uint32(C))=as
gm=Fn29852(m,p,w,C,v+12,v+16,v+20,v+24,0)
a=m.M
a1=gm
F:if a1!=0{goto j
}
b3=1
cm=68
cn=0
h9=base.I64_div_u_s(int64(2147418112),b3)
fY=base.I64_extend_i32_u(cm)
if 4294967295<uint64(b3*fY){f=cn
goto G
}
if uint64(h9)<uint64(fY){f=cn
goto G
}
gn=Fn38024(m,base.I32_wrap_i64(b3),cm)
a=m.M
f=gn
G:b4=1
co=60
cp=0
ia=base.I64_div_u_s(int64(2147418112),b4)
fZ=base.I64_extend_i32_u(co)
if 4294967295<uint64(b4*fZ){l=cp
goto H
}
if uint64(ia)<uint64(fZ){l=cp
goto H
}
gp=Fn38024(m,base.I32_wrap_i64(b4),co)
a=m.M
l=gp
H:if f==0{goto I
}
if l==0{goto I
}
*_i64(a,uint32(f)+40)= -4294967295
V=0
*_i32(a,uint32(f)+20)=V
*_i64(a,uint32(f)+32)= -1
*_i32(a,uint32(f)+12)=w
*_i32(a,uint32(f)+8)=V
*_i32(a,uint32(f)+4)=w
*_i32(a,uint32(f))=V
*_i32(a,uint32(f)+16)=p
*_i32(a,uint32(f)+64)=f+60
*_i32(a,uint32(f)+56)=f+52
*_i64(a,uint32(l)+32)=4294967297
cq= *_i32(a,uint32(v)+8)
*_i32(a,uint32(l)+8)=cq
cr= *_i32(a,uint32(v)+12)
*_i32(a,uint32(l)+12)=cr
*_i32(a,uint32(l)+40)=V
*_i32(a,uint32(l)+44)=w
gq= *_i32(a,uint32(l)+16)
gr= *_i32(a,uint32(v)+16)
cs=gq|gr
*_i32(a,uint32(l)+16)=cs
ct= *_i32(a,uint32(f)+52)
if ct==V{goto J
}
gs= *_i32(a,uint32(ct)+36)
if gs!=0{goto J
}
I:Fn38023(m,f)
a=m.M
Fn38023(m,l)
a=m.M
goto j
J: *_i32(a,uint32(f)+52)=l
*_i32(a,uint32(f)+36)=cr
*_i32(a,uint32(f)+32)=cq
*_i32(a,uint32(f)+20)=2
*_i32(a,uint32(f)+48)=1
*_i32(a,uint32(f)+56)=l+56
cu=0
*_i32(a,uint32(l)+56)=cu
gt= *_i32(a,uint32(f)+28)
if cs!=0{goto be
}
cv=cu
bf: *_i32(a,uint32(f)+28)=gt|cv
q=f
goto b
be:cv=16
goto bf
ad:a7=1
goto x
a:return 0
ae: *_i32(a,uint32(g)+20)=2
goto af
n: *_i32(a,uint32(g)+20)= -1
a7=1
goto x
ag:q=g
goto b
ah:cz= *_i32(a,uint32(g)+52)
if cz!=0{goto bg
}
bh:cB= *_i32(a,uint32(g)+60)
if cB!=0{goto bi
}
bj:Fn38023(m,g)
a=m.M
goto j
bg:a8=cz
bk:cA= *_i32(a,uint32(a8)+56)
Fn38023(m,a8)
a=m.M
if cA!=0{a8=cA
goto bk
}
goto bh
bi:a9=cB
bl:cC= *_i32(a,uint32(a9)+8)
Fn38023(m,a9)
a=m.M
if cC!=0{a9=cC
goto bl
}
goto bj
an:ic=base.I64_div_u_s(int64(2147418112),aV)
f1=base.I64_extend_i32_u(cR)
if 4294967295<uint64(aV*f1){aw=cS
goto y
}
if uint64(ic)<uint64(f1){aw=cS
goto y
}
goto ao
ap:id=base.I64_div_u_s(int64(2147418112),aW)
f2=base.I64_extend_i32_u(cT)
if 4294967295<uint64(aW*f2){ax=cU
goto z
}
if uint64(id)<uint64(f2){ax=cU
goto z
}
goto aq
ba:cW= *_i32(a,uint32(ay)+52)
if cW!=0{goto bm
}
bn:cY= *_i32(a,uint32(ay)+60)
if cY!=0{goto bo
}
bp:Fn38023(m,ay)
a=m.M
goto bb
bm:ba=cW
bq:cX= *_i32(a,uint32(ba)+56)
Fn38023(m,ba)
a=m.M
if cX!=0{ba=cX
goto bq
}
goto bn
bo:bb=cY
br:cZ= *_i32(a,uint32(bb)+8)
Fn38023(m,bb)
a=m.M
if cZ!=0{bb=cZ
goto br
}
goto bp
as:be=W
goto at
av:c5= *_i32(a,uint32(n)+56)
if c5!=0{n=c5
goto au
}
D=h
goto d
aw:da=c6
db=bf
goto az
ax:c9=bf-(bg+c8)
goto ay
C:f4=base.I64_extend_i32_u(r)*base.I64_extend_i32_u(X)<<2
if 4294967295<uint64(f4){O=h
goto g
}
de=base.I32_wrap_i64(f4)
if de!=0{goto bs
}
bt:bh=0
goto aE
aA:gZ= *_i32(a,uint32(c)+48)
if gZ!=1{goto B
}
goto aB
aC:g5= *_i32(a,uint32(b)+244)
base.MemoryFill(m,g5,int32(0),dd)
goto aD
bs:g6= *_i32(a,uint32(b)+244)
g7= *_i32(a,uint32(b)+248)
base.MemoryCopy(m,g6,g7,de)
goto bt
aF:T=0
*_i64(a,uint32(i)+108)=T
aB=0
*_i32(a,uint32(i)+140)=aB
*_i64(a,uint32(i)+132)=T
*_i64(a,uint32(i)+124)=T
*_i64(a,uint32(i)+116)=T
*_i64(a,uint32(i)+100)=T
*_i64(a,uint32(i)+92)=T
*_i32(a,uint32(i)+108)=b+128
e=b+44
*_i32(a,uint32(i)+88)=e
hc= *_i32(a,uint32(e)+12)
if hc<2{aC=aB
goto p
}
if s==0{aC=aB
goto p
}
hd= *_i32(a,uint32(e))
if 3<uint32(hd-7){aC=aB
goto p
}
he= *_i32(a,uint32(s)+8)
aC=base.B2i32(he!=0)
p:if aC!=0{goto bu
}
hu=Fn29853(m,aA,bj,i+88)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
I=hu
goto e
bv:I=2
goto e
bu:dg=i+4
if dg!=0{goto bw
}
dh=0
bx:if dh==0{goto bv
}
hf= *_i32(a,uint32(s)+40)
*_i32(a,uint32(i)+4)=hf
ij= *_i64(a,uint32(s))
*_i64(a,uint32(i)+8)=ij
*_i32(a,uint32(i)+88)=i+4
di=Fn29853(m,aA,bj,i+88)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
if di==0{goto by
}
fg=di
bz:aM=i+4
if aM!=0{goto bA
}
bB:I=fg
goto e
bw:base.MemoryFill(m,dg,int32(0),int32(84))
dh=1
goto bx
by:j=i+4
x= *_i32(a,uint32(j)+4)
*_i32(a,uint32(e)+4)=x
t= *_i32(a,uint32(j)+8)
*_i32(a,uint32(e)+8)=t
Y=2
aD= *_i32(a,uint32(e))
if 12<uint32(aD){Z=Y
goto l
}
bk= *_i32(a,uint32(e)+8)
L= *_i32(a,uint32(e)+4)
if 11<=uint32(aD){goto bC
}
dx= *_i32(a,uint32(e)+20)
dy=dx>>31
dz=dx^dy-dy
dA=int32(*_u8(a,uint32(aD)+uint32(_consts[158])))
io=int64(*_u32(a,uint32(e)+24))
hm= *_i32(a,uint32(e)+16)
if base.B2i32(L*dA<=dz)&base.B2i32(uint64(base.I64_extend_i32_s(bk-1)*base.I64_extend_i32_u(dz)+base.I64_extend_i32_s(L)*base.I64_extend_i32_u(dA))<=uint64(io))&base.B2i32(hm!=0)!=0{goto q
}
Z=Y
l:if Z!=0{bJ=Y
goto K
}
aF= *_i32(a,uint32(e)+16)
aG= *_i32(a,uint32(j)+16)
dB= *_i32(a,uint32(j))
if uint32(dB)<=10{goto bD
}
ac= *_i32(a,uint32(j)+32)
ad= *_i32(a,uint32(e)+32)
if t<=0{goto L
}
dU=t&3
if dU==0{goto bE
}
bs=aG
bt=aF
dV=dU
bF:if x!=0{goto bG
}
bH:dW=bt+ad
dX=bs+ac
dY=dV-1
if dY!=0{bs=dX
bt=dW
dV=dY
goto bF
}
dZ=dX
d0=dW
d1=t& -4
bI:if uint32(t)<4{goto L
}
bu=dZ
bv=d0
d2=d1+4
bJ:d3=0
aI=base.B2i32(x==d3)
if aI==d3{goto bK
}
bL:d4=bu+ac
d5=bv+ad
if aI==0{goto bM
}
bN:d6=d4+ac
d7=d5+ad
if aI==0{goto bO
}
bP:d8=d6+ac
d9=d7+ad
if aI==0{goto bQ
}
bR:ea=4
eb=d2-ea
if ea<eb{bu=d8+ac
bv=d9+ad
d2=eb
goto bJ
}
L:ec= *_i32(a,uint32(j)+20)
ae= *_i32(a,uint32(j)+36)
ed= *_i32(a,uint32(e)+20)
af= *_i32(a,uint32(e)+36)
ho= *_i32(a,uint32(j)+4)
ee=1
ef=2
F=base.I32_div_s(ho+ee,ef)
hp= *_i32(a,uint32(j)+8)
ag=base.I32_div_s(hp+ee,ef)
if ag<=0{goto M
}
eg=ag&3
if eg==0{goto bS
}
bw=ec
bx=ed
eh=eg
bT:if F!=0{goto bU
}
bV:ei=bx+af
ej=bw+ae
ek=eh-1
if ek!=0{bw=ej
bx=ei
eh=ek
goto bT
}
el=ej
em=ei
en=ag& -4
bW:if uint32(ag)<4{goto M
}
by=el
bz=em
eo=en+4
bX:ep=0
aJ=base.B2i32(F==ep)
if aJ==ep{goto bY
}
bZ:eq=by+ae
er=bz+af
if aJ==0{goto b0
}
b1:es=eq+ae
et=er+af
if aJ==0{goto b2
}
b3:eu=es+ae
ev=et+af
if aJ==0{goto b4
}
b5:ew=4
ex=eo-ew
if ew<ex{by=eu+ae
bz=ev+af
eo=ex
goto bX
}
M:ey= *_i32(a,uint32(j)+24)
ah= *_i32(a,uint32(j)+40)
ez= *_i32(a,uint32(e)+24)
ai= *_i32(a,uint32(e)+40)
hq= *_i32(a,uint32(j)+4)
eA=1
eB=2
G=base.I32_div_s(hq+eA,eB)
hr= *_i32(a,uint32(j)+8)
aj=base.I32_div_s(hr+eA,eB)
if aj<=0{goto N
}
eC=aj&3
if eC==0{goto b6
}
bA=ey
bB=ez
eD=eC
b7:if G!=0{goto b8
}
b9:eE=bB+ai
eF=bA+ah
eG=eD-1
if eG!=0{bA=eF
bB=eE
eD=eG
goto b7
}
eH=eF
eI=eE
eJ=aj& -4
ca:if uint32(aj)<4{goto N
}
bC=eH
bD=eI
eK=eJ+4
cb:eL=0
aK=base.B2i32(G==eL)
if aK==eL{goto cc
}
cd:eM=bC+ah
eN=bD+ai
if aK==0{goto ce
}
cf:eO=eM+ah
eP=eN+ai
if aK==0{goto cg
}
ch:eQ=eO+ah
eR=eP+ai
if aK==0{goto ci
}
cj:eS=4
eT=eK-eS
if eS<eT{bC=eQ+ah
bD=eR+ai
eK=eT
goto cb
}
N:bE= *_i32(a,uint32(j))
if int32(1)<<(uint(bE)%32)&4154!=0{goto ck
}
eU=0
cl:eV=0
if base.B2i32(eU==eV)&base.B2i32(uint32(bE-11)<4294967292)==eV{goto cm
}
cn:bJ=0
K:fg=bJ
goto bz
q:Z=0
goto l
co:if dt&1==0{Z=Y
goto l
}
goto q
bC:dj= *_i32(a,uint32(e)+40)
bl=31
dk=dj>>(uint(bl)%32)
dl=dj^dk-dk
aE=1
dm=2
bm=base.I32_div_s(L+aE,dm)
dn= *_i32(a,uint32(e)+36)
do=dn>>(uint(bl)%32)
dp=dn^do-do
dq= *_i32(a,uint32(e)+32)
dr=dq>>(uint(bl)%32)
ds=dq^dr-dr
ik=int64(*_u32(a,uint32(e)+48))
f6=base.I64_extend_i32_s(L)
f7=base.I64_extend_i32_s(bk-aE)
il=int64(*_u32(a,uint32(e)+52))
f8=base.I64_extend_i32_s(bm)
hh=base.I32_div_s(bk+aE,dm)
f9=base.I64_extend_i32_s(hh-aE)
im=int64(*_u32(a,uint32(e)+56))
hi= *_i32(a,uint32(e)+16)
bn=0
hj= *_i32(a,uint32(e)+20)
hk= *_i32(a,uint32(e)+24)
dt=base.B2i32(bm<=dl)&(base.B2i32(bm<=dp)&(base.B2i32(L<=ds)&(base.B2i32(uint64(f6+f7*base.I64_extend_i32_u(ds))<=uint64(ik))&base.B2i32(uint64(f8+f9*base.I64_extend_i32_u(dp))<=uint64(il))&base.B2i32(uint64(base.I64_extend_i32_u(dl)*f9+f8)<=uint64(im)))))&base.B2i32(hi!=bn)&base.B2i32(hj!=bn)&base.B2i32(hk!=bn)
if aD!=12{goto co
}
du= *_i32(a,uint32(e)+44)
dv=du>>31
dw=du^dv-dv
in=int64(*_u32(a,uint32(e)+60))
hl= *_i32(a,uint32(e)+28)
if base.B2i32(L<=dw)&base.B2i32(uint64(base.I64_extend_i32_u(dw)*f7+f6)<=uint64(in))&base.B2i32(hl!=0)&dt!=0{goto q
}
Z=Y
goto l
bD:aa= *_i32(a,uint32(j)+20)
ab= *_i32(a,uint32(e)+20)
hn=int32(*_u8(a,uint32(dB)+uint32(_consts[158])))
E=x*hn
if t<=0{goto O
}
dC=t&3
if dC==0{goto cp
}
bo=aG
bp=aF
dD=dC
cq:if E!=0{goto cr
}
cs:dE=bp+ab
dF=bo+aa
dG=dD-1
if dG!=0{bo=dF
bp=dE
dD=dG
goto cq
}
dH=dF
dI=dE
dJ=t& -4
ct:if uint32(t)<4{goto O
}
bq=dH
br=dI
dK=dJ+4
cu:dL=0
aH=base.B2i32(E==dL)
if aH==dL{goto cv
}
cw:dM=bq+aa
dN=br+ab
if aH==0{goto cx
}
cy:dO=dM+aa
dP=dN+ab
if aH==0{goto cz
}
cA:dQ=dO+aa
dR=dP+ab
if aH==0{goto cB
}
cC:dS=4
dT=dK-dS
if dS<dT{bq=dQ+aa
br=dR+ab
dK=dT
goto cu
}
O:bJ=0
goto K
cp:dH=aG
dI=aF
dJ=t
goto ct
cr:base.MemoryCopy(m,bp,bo,E)
goto cs
cv:base.MemoryCopy(m,br,bq,E)
goto cw
cx:base.MemoryCopy(m,dN,dM,E)
goto cy
cz:base.MemoryCopy(m,dP,dO,E)
goto cA
cB:base.MemoryCopy(m,dR,dQ,E)
goto cC
bE:dZ=aG
d0=aF
d1=t
goto bI
bG:base.MemoryCopy(m,bt,bs,x)
goto bH
bK:base.MemoryCopy(m,bv,bu,x)
goto bL
bM:base.MemoryCopy(m,d5,d4,x)
goto bN
bO:base.MemoryCopy(m,d7,d6,x)
goto bP
bQ:base.MemoryCopy(m,d9,d8,x)
goto bR
bS:el=ec
em=ed
en=ag
goto bW
bU:base.MemoryCopy(m,bx,bw,F)
goto bV
bY:base.MemoryCopy(m,bz,by,F)
goto bZ
b0:base.MemoryCopy(m,er,eq,F)
goto b1
b2:base.MemoryCopy(m,et,es,F)
goto b3
b4:base.MemoryCopy(m,ev,eu,F)
goto b5
b6:eH=ey
eI=ez
eJ=aj
goto ca
b8:base.MemoryCopy(m,bB,bA,G)
goto b9
cc:base.MemoryCopy(m,bD,bC,G)
goto cd
ce:base.MemoryCopy(m,eN,eM,G)
goto cf
cg:base.MemoryCopy(m,eP,eO,G)
goto ch
ci:base.MemoryCopy(m,eR,eQ,G)
goto cj
ck:eU=base.B2i32(uint32(bE)<=12)
goto cl
cm:eW= *_i32(a,uint32(j)+28)
ak= *_i32(a,uint32(j)+44)
eX= *_i32(a,uint32(e)+28)
al= *_i32(a,uint32(e)+44)
H= *_i32(a,uint32(j)+4)
am= *_i32(a,uint32(j)+8)
if am<=0{goto P
}
eY=am&3
if eY==0{goto cD
}
bF=eW
bG=eX
eZ=eY
cE:if H!=0{goto cF
}
cG:e0=bG+al
e1=bF+ak
e2=eZ-1
if e2!=0{bF=e1
bG=e0
eZ=e2
goto cE
}
e3=e1
e4=e0
e5=am& -4
cH:if uint32(am)<4{goto P
}
bH=e3
bI=e4
e6=e5+4
cI:e7=0
aL=base.B2i32(H==e7)
if aL==e7{goto cJ
}
cK:e8=bH+ak
e9=bI+al
if aL==0{goto cL
}
cM:fa=e8+ak
fb=e9+al
if aL==0{goto cN
}
cO:fc=fa+ak
fd=fb+al
if aL==0{goto cP
}
cQ:fe=4
ff=e6-fe
if fe<ff{bH=fc+ak
bI=fd+al
e6=ff
goto cI
}
P:goto cn
cD:e3=eW
e4=eX
e5=am
goto cH
cF:base.MemoryCopy(m,bG,bF,H)
goto cG
cJ:base.MemoryCopy(m,bI,bH,H)
goto cK
cL:base.MemoryCopy(m,e9,e8,H)
goto cM
cN:base.MemoryCopy(m,fb,fa,H)
goto cO
cP:base.MemoryCopy(m,fd,fc,H)
goto cQ
bA:hs= *_i32(a,uint32(aM)+12)
if hs<=0{goto cR
}
cS: *_i32(a,uint32(aM)+80)=0
goto bB
cR:ht= *_i32(a,uint32(aM)+80)
Fn38023(m,ht)
a=m.M
goto cS
aG:if fi<=0{goto h
}
bK=h
cT:an= *_i32(a,uint32(c)+8)
bL= *_i32(a,uint32(c)+16)
hz= *_i32(a,uint32(c)+12)
aN=bK+hz
fj= *_i32(a,uint32(b)+268)
if aN<fj{goto r
}
hA= *_i32(a,uint32(b)+276)
if hA+fj<=aN{goto r
}
aO= *_i32(a,uint32(b)+264)
hB= *_i32(a,uint32(b)+272)
N=aO+hB
if N<=an{goto r
}
ao=bL+an
if ao<=aO{aP=0
aQ=bL
aR= -1
goto Q
}
hC=base.B2i32(N<ao)
if N<ao{goto cU
}
bM=0
cV:if N<ao{goto cW
}
bN= -1
cX:if aO<=an{aS=bM
bO=bN
goto R
}
aP=bM
aQ=aO-an
aR=bN
Q:if aQ<=0{aS=aP
bO=aR
goto R
}
fk=(an+aN*r)<<2
hD= *_i32(a,uint32(b)+244)
hE= *_i32(a,uint32(b)+248)
m.T0[bc].(func(*base.Module,int32,int32,int32))(m,fk+hD,hE+fk,aQ)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
aS=aP
bO=aR
R:if 0<aS{goto cY
}
cZ:fm=bK+1
hJ= *_i32(a,uint32(c)+20)
if fm<hJ{bK=fm
goto cT
}
goto h
r:aP=0
aQ=bL
aR= -1
goto Q
cU:bM=ao-N
goto cV
cW:bN=N
goto cX
cY:fl=(bO+aN*r)<<2
hG= *_i32(a,uint32(b)+244)
hH= *_i32(a,uint32(b)+248)
m.T0[bc].(func(*base.Module,int32,int32,int32))(m,fl+hG,hH+fl,aS)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
goto cZ
aI:hR= *_i32(a,uint32(b)+248)
hS= *_i32(a,uint32(b)+244)
base.MemoryCopy(m,hR,hS,fp)
goto aJ
aK:fI=fv+fu+fs
goto a2
aM:base.MemoryFill(m,fy,int32(0),u)
goto aN
aO:base.MemoryFill(m,fA,int32(0),u)
goto aP
aQ:base.MemoryFill(m,fB,int32(0),u)
goto aR
aS:base.MemoryFill(m,fC,int32(0),u)
goto aT
aU:base.MemoryFill(m,fD,int32(0),u)
goto aV
aW:base.MemoryFill(m,fE,int32(0),u)
goto aX
aY:base.MemoryFill(m,fF,int32(0),u)
goto aZ
a0:base.MemoryFill(m,fF+o,int32(0),u)
goto a1
a4:base.MemoryFill(m,bR,int32(0),u)
goto a5
a8:aU= *_i32(a,uint32(b))
if aU!=0{goto c0
}
c1:h6= *_i32(a,uint32(b)+244)
Fn38023(m,h6)
a=m.M
h7= *_i32(a,uint32(b)+248)
Fn38023(m,h7)
a=m.M
Fn38023(m,b)
a=m.M
goto a9
c0:fT= *_i32(a,uint32(aU)+52)
if fT!=0{goto c2
}
c3:fV= *_i32(a,uint32(aU)+60)
if fV!=0{goto c4
}
S:Fn38023(m,aU)
a=m.M
goto c1
c2:bZ=fT
c5:fU= *_i32(a,uint32(bZ)+56)
Fn38023(m,bZ)
a=m.M
if fU!=0{bZ=fU
goto c5
}
goto c3
c4:b0=fV
c6:fW= *_i32(a,uint32(b0)+8)
Fn38023(m,b0)
a=m.M
if fW!=0{b0=fW
goto c6
}
goto S
goto S
}
func Fn4462(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int64)int32{a:=m.M
var ag,eb,b,bx,by,ec,bz,l,ed,bA,ee,bB,ef,bC,eg,bD int32
var eh,bE,ei,bF,ej,ek,bG,c,ah,el,bH,em,bI,ai,bJ,T int32
var aj,bK,ak,al,en,am,eo,an,U,V,bL,bM,ep,eq,er,bN int32
var i,bO,W,ao,es,bP,bQ,B,bR,C,H,j,t,I,et,J int32
var bS,x,ap,X,aq,bT,bU,bV,bW,bX,bY,ar,eu,ev,bZ,b0 int32
var ew,e,ex,b1,ey,b2,ez,b3,eA,b4,eB,b5,eC,b6,eD,b7 int32
var eE,n,eF,as,eG,at,b8,b9,ca,cb,cc,cd,au,eH,eI,ce int32
var cf,eJ,av,eK,cg,aw,K,ax,ay,eL,ch,az,ci,aA,Y,eM int32
var aB,D,L,E,cj,aC,ck,o,aD,eN,aE,N,aF,Z,aG,cl int32
var cm,cn,aH,co,cp,cq,cr,cs,aI,eO,eP,ct,cu,eQ,f,eR int32
var eS,eT,eU,eV,eW,eX,eY,aJ,cv,cw,cx,cy,cz,aK,eZ,e0 int32
var cA,cB,e1,k,e2,e3,aL,aM,e4,cC,cD,aN,e5,e6,e7,r int32
var aO,e8,e9,fa,O,u,F,fb,fc,y,aP,aa,aQ,cE,cF,cG int32
var cH,cI,cJ,aR,fd,fe,cK,cL,ff,g,fg,cM,fh,cN,fi,cO int32
var fj,cP,fk,cQ,fl,cR,fm,cS,fn,p,fo,cT,fp,fq,ab,cU int32
var cV,cW,cX,aS,fr,fs,cY,cZ,ft,aT,fu,aU,c0,c1,fv,c2 int32
var aV,c3,c4,aW,aX,c5,aY,aZ,c6,fw,fx,fy,c7,a0,a1,a2 int32
var a3,c8,c9,fz,fA,a4,da,db,dc,dd,de,df,a5,fB,fC,dg int32
var dh,fD,a6,fE,a7,di,dj,a8,dk,a9,dl,dm,dn,P,do,dp int32
var fF,fG,v,dq,dr,ba,ac,bb,bc,fH,fI,z,fJ,fK,fL,fM int32
var fN,ds,fO,fP,fQ,dt,fR,G,ad,bd,du,dv,be,dw,bf,dx int32
var bg,fS,dy,bh,bi,fT,dz,bj,bk,bl,dA,dB,dC,bm,fU,dD int32
var bn,bo,Q,dE,fV,bp,dF,fW,dG,dH,dI,dJ,dK,dL,dM,dN int32
var dO,bq,fX,fY,dP,dQ,fZ,ae,f0,dR,f1,f2,w,f3,f4,f5 int32
var dS,dT,dU,f6,f7,f8,dV,dW,dX,dY,dZ,d0,d1,d2,br,f9 int32
var ga,d3,d4,gb,d,gc,gd,ge,gf,gg,gh,gi,gj,gk,q,gl int32
var d5,gm,bs,bt,gn,bu,d6,d7,d8,gp,gq,gr,h int32
var d9,bv,s,R,S,af,A,bw,ea int64
ag=0
eb=m.G0
b=eb-448
m.G0=b
bx=l0+20
*_i32(a,uint32(b)+444)=bx
by= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+440)=by
if by==ag{goto x
}
bz=8
if uint32(bz)<=uint32(l5){goto y
}
l=l5
z:if l5==0{goto A
}
ed=int32(*_u8(a,uint32(l4)))
if ed==0{goto B
}
bA=1
if l5==bA{goto C
}
ee=int32(*_u8(a,uint32(l4)+1))
if ee==0{c=bA
goto b
}
bB=2
if l5==bB{goto D
}
ef=int32(*_u8(a,uint32(l4)+2))
if ef==0{c=bB
goto b
}
bC=3
if l5==bC{goto E
}
eg=int32(*_u8(a,uint32(l4)+3))
if eg==0{c=bC
goto b
}
bD=4
if l5==bD{goto F
}
eh=int32(*_u8(a,uint32(l4)+4))
if eh==0{c=bD
goto b
}
bE=5
if l5==bE{goto G
}
ei=int32(*_u8(a,uint32(l4)+5))
if ei==0{c=bE
goto b
}
bF=6
if l5==bF{goto H
}
ej=int32(*_u8(a,uint32(l4)+6))
if ej==0{c=bF
goto b
}
if l5==7{goto I
}
ek=int32(*_u8(a,uint32(l4)+7))
if ek!=0{goto J
}
bG=7
K:c=bG
b:if 73<uint64(l6){goto L
}
d9=l6
M: *_i32(a,uint32(b)+436)=0
ah=1
N:el= *_i32(a,uint32(l1)+32)
bH=m.T0[el].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+444,b+440,b- -64,90,b+436)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if bH==0{d8=ah
goto O
}
bI=b- -64
ai=bI
bJ=ah
P:T= *_i32(a,uint32(ai))
aj=bJ&base.B2i32(T==32)
if aj!=0{goto l
}
if uint32(T-127)<4294967202{goto i
}
switch T-61{case 0,2:goto i
case 1:goto l
default:}
if T==95{goto i
}
l:bK=ai+4
if uint32(bK)<uint32(bI+bH<<2){ai=bK
bJ=aj
goto P
}
d8=aj
O:gp= *_i32(a,uint32(b)+440)
if gp!=0{ah=d8
goto N
}
gq=int32(*_u8(a,uint32(l0)+4))
if gq&64!=0{h=l0
goto c
}
gr= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=gr+1
h=l0
c:m.G0=b+448
return h
x:ec= *(*int32)(unsafe.Add(a,_consts[159]))
h=ec
goto c
y:l=bz
goto z
A:c=l
goto b
B:c=ag
goto b
C:c=l
goto b
D:c=l
goto b
E:c=l
goto b
F:c=l
goto b
G:c=l
goto b
H:c=l
goto b
I:c=l
goto b
J:bG=l
goto K
L:d9=0
goto M
a:return 0
Q: *_i32(a,uint32(b)+444)=bx
*_i64(a,uint32(b)+44)=0
ak= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+440)=ak
al=Fn11462(m,ak+21)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
*_i64(a,uint32(b)+52)=4294967359
*_i32(a,uint32(b)+60)=al
am=al+20
*_i32(a,uint32(b)+36)=am
*_i32(a,uint32(b)+40)=ak+am
eo= *_i32(a,uint32(b)+440)
if eo!=0{goto R
}
r=al
aO=am
S: *_i64(a,uint32(r)+8)=0
*_i64(a,uint32(r))=94489280513
*_i32(a,uint32(r)+16)=aO-r-20
e8=0
*_u8(a,uint32(aO))=uint8(e8)
e9= *_i32(a,uint32(b)+56)
if e9==4{h=r
goto c
}
fa= *_i32(a,uint32(r)+4)
*_i32(a,uint32(r)+4)=fa|512
h=r
goto c
i:goto Q
h:fb= *_i32(a,uint32(l2)+8)
fc=Fn37997(m,fb)
a=m.M
y= *_i32(a,uint32(b)+36)
aP= *_i32(a,uint32(b)+60)
aa=aP+20
if 56<=A+base.I64_extend_i32_u(fc)+base.I64_extend_i32_u(O+y-aa){goto T
}
if y==aa{bw=A
aU=F
goto m
}
fq= *_i32(a,uint32(b)+40)
if y==fq{goto U
}
aT=y
V:fu=32
*_u8(a,uint32(aT))=uint8(fu)
*_i32(a,uint32(b)+36)=aT+1
bw=A
aU=F
m: *_i64(a,uint32(b)+16)=0
c0= *_i32(a,uint32(b)+440)
c1=Fn11462(m,c0+21)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
*_i64(a,uint32(b)+24)=4294967359
*_i32(a,uint32(b)+32)=c1
c2=c1+20
*_i32(a,uint32(b)+8)=c2
*_i32(a,uint32(b)+12)=c2+c0
aV=i-u
c3=aV>>2
if 5<=uint32(c3-86){goto W
}
c4=1
X:aW=c4
ea=bw
aX=u
c5=aU
aY=i
aZ=c3
n:if aW==0{goto Y
}
if l3!=0{goto Z
}
c7=81
aa:a0=c+3
a1=base.I32_wrap_i64(ea)
a2=aX
a3=c5
o:c8= *_i32(a,uint32(b)+40)
c9= *_i32(a,uint32(b)+36)
fz= *_i32(a,uint32(l2)+8)
fA=Fn37997(m,fz)
a=m.M
a4=fA+5
if uint32(c8-c9)<uint32(a4){goto ab
}
a6=c9
ac:fE=16189
*_u16(a,uint32(a6))=uint16(fE)
a7=a6+2
*_i32(a,uint32(b)+36)=a7
di= *_i32(a,uint32(l2)+8)
dj=int32(*_u8(a,uint32(di)))
if dj!=0{goto ad
}
P=a7
ae:do=63
*_u8(a,uint32(P)+2)=uint8(do)
*_u8(a,uint32(P)+1)=uint8(c7)
*_u8(a,uint32(P))=uint8(do)
dp=P+3
*_i32(a,uint32(b)+36)=dp
fF= *_i32(a,uint32(b)+60)
fG= *_i32(a,uint32(b)+8)
v=a2
dq=12
dr=fG
af:ba=aY-v
ac=ba>>2
bb=dq
bc=dr
ag:fH= *_i32(a,uint32(b)+16)
fI= *_i32(a,uint32(b)+32)
if uint32(bb)<uint32(ac){goto ah
}
z=ac
ai:fJ= *_i32(a,uint32(l2)+36)
m.T0[fJ].(func(*base.Module,int32,int32,int32,int32))(m,v,z,b+8,0)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
fL= *_i32(a,uint32(b)+16)
fM= *_i32(a,uint32(b)+32)
fN= *_i32(a,uint32(b)+8)
ds=0
fO= *_i32(a,uint32(l2)+36)
m.T0[fO].(func(*base.Module,int32,int32,int32,int32))(m,ds,ds,b+8,1)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
if l3!=0{goto aj
}
G= *_i32(a,uint32(b)+32)
ad=G+20
bd= *_i32(a,uint32(b)+8)
if uint32(bd)<=uint32(ad){bp=G
goto p
}
du=0
if G!=bd-21{goto ak
}
dA=du
dB=ad
al:dC=3
bm=int32(*_i8(a,uint32(dB)))
if bm<0{bn=dC
goto q
}
if bm==61{bn=dC
goto q
}
fU=int32(*_u8(a,uint32(bm)+uint32(_consts[160])))
if fU!=0{goto am
}
dD=1
an:bn=dD
q:bo=bn+dA
Q=G
r:if uint32(bo)<=uint32(fF+(a3-(a1+dp))+93){bp=Q
goto p
}
dE=fI+20
fV=base.B2i32(z!=1)
if z!=1{goto s
}
if dE!=bc{goto s
}
bp=Q
p:dF=v+z<<2
if aY==dF{goto ao
}
*_i32(a,uint32(b)+16)=fL
dS=fN-fM+bp
*_i32(a,uint32(b)+8)=dS
v=dF
dq=z
dr=dS
goto af
R:an=c+1
bv=d9
U=0
V=ag
ap:bL=V<<2
bM=bL+(b- -64)
ep= *_i32(a,uint32(l1)+32)
eq=m.T0[ep].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+444,b+440,bM,90-V,b+436)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
bN=eq<<2
i=bN+bM
bO=b- -64
if bN|bL==0{B=bO
goto j
}
W=0
aq:ao=b- -64+W
if 299<W{B=ao
goto j
}
es= *_i32(a,uint32(ao))
if es!=32{B=ao
goto j
}
bP=W+4
bQ=bP+(b- -64)
if uint32(bQ)<uint32(i){W=bP
goto aq
}
B=bQ
j:bR=0-U
if uint32(B)<uint32(i){goto ar
}
aC=bR
af=bv
ck=B
o=bO
aD=U
as:eN= *_i32(a,uint32(b)+440)
if eN!=0{goto at
}
if uint32(i)<=uint32(o){goto au
}
N= *_i32(a,uint32(b)+36)
aF= *_i32(a,uint32(b)+60)
Z=aF+20
if N!=Z{goto av
}
aw:e3= *_i32(a,uint32(b)+36)
aL=e3
aM=o
ax:e4= *_i32(a,uint32(aM))
*_u8(a,uint32(aL))=uint8(e4)
cC=aL+1
cD=aM+4
if uint32(cD)<uint32(i){aL=cC
aM=cD
goto ax
}
*_i32(a,uint32(b)+36)=cC
aN=V
t:e5= *_i32(a,uint32(b)+440)
if e5!=0{bv=af
U=aD
V=aN
goto ap
}
au:e6= *_i32(a,uint32(b)+36)
e7= *_i32(a,uint32(b)+60)
r=e7
aO=e6
goto S
ar:C=bR
s=bv
H=B
j=b- -64
t=U
ay:I= *_i32(a,uint32(H))
if uint32(I-127)<4294967201{O=C
A=s
u=j
F=t
goto h
}
switch I-61{case 0,2:O=C
A=s
u=j
F=t
goto h
case 1:goto az
default:}
if I==95{O=C
A=s
u=j
F=t
goto h
}
az:et=base.B2i32(I!=32)
J=H+4
bS=J-j
if base.B2i32(et==0)&base.B2i32(297<=bS)!=0{O=C
A=s
u=j
F=t
goto h
}
if I!=32{S=s
D=J
L=j
E=t
goto k
}
x= *_i32(a,uint32(b)+36)
ap= *_i32(a,uint32(b)+60)
X=ap+20
if 76<=s+base.I64_extend_i32_u(x+(bS>>2+C)-X){goto aA
}
if X==x{aw=x
R=s
K=t
goto u
}
at=(i-j)>>2+1
b8= *_i32(a,uint32(b)+40)
if uint32(b8-x)<uint32(at){goto aB
}
av=x
aC:eK=32
*_u8(a,uint32(av))=uint8(eK)
cg=av+1
*_i32(a,uint32(b)+36)=cg
aw=cg
R=s
K=t
u:if uint32(j)<uint32(H){goto aD
}
ci=j
aE:aA=ci+4
if uint32(i)<=uint32(J){S=R
D=J
L=aA
E=K
goto k
}
Y=J
aF:eM= *_i32(a,uint32(Y))
if eM!=32{S=R
D=Y
L=aA
E=K
goto k
}
aB=Y+4
if uint32(aB)<uint32(i){Y=aB
goto aF
}
S=R
D=aB
L=aA
E=K
k:cj=0-E
if uint32(D)<uint32(i){C=cj
s=S
H=D
j=L
t=E
goto ay
}
aC=cj
af=S
ck=D
o=L
aD=E
goto as
aA:aq=an+(i-j)>>2
bT= *_i32(a,uint32(b)+40)
if uint32(bT-x)<uint32(aq){goto aG
}
e=x
aH:if c==0{n=e
goto e
}
ex=int32(*_u8(a,uint32(l4)))
*_u8(a,uint32(e))=uint8(ex)
b1=1
if c==b1{n=e+b1
goto e
}
ey=int32(*_u8(a,uint32(l4)+1))
*_u8(a,uint32(e)+1)=uint8(ey)
b2=2
if c==b2{n=e+b2
goto e
}
ez=int32(*_u8(a,uint32(l4)+2))
*_u8(a,uint32(e)+2)=uint8(ez)
b3=3
if c==b3{n=e+b3
goto e
}
eA=int32(*_u8(a,uint32(l4)+3))
*_u8(a,uint32(e)+3)=uint8(eA)
b4=4
if c==b4{n=e+b4
goto e
}
eB=int32(*_u8(a,uint32(l4)+4))
*_u8(a,uint32(e)+4)=uint8(eB)
b5=5
if c==b5{n=e+b5
goto e
}
eC=int32(*_u8(a,uint32(l4)+5))
*_u8(a,uint32(e)+5)=uint8(eC)
b6=6
if c==b6{n=e+b6
goto e
}
eD=int32(*_u8(a,uint32(l4)+6))
*_u8(a,uint32(e)+6)=uint8(eD)
b7=7
if c==b7{n=e+b7
goto e
}
eE=int32(*_u8(a,uint32(l4)+7))
*_u8(a,uint32(e)+7)=uint8(eE)
n=e+8
e:eF=32
*_u8(a,uint32(n))=uint8(eF)
as=n+1
*_i32(a,uint32(b)+36)=as
eG= *_i32(a,uint32(b)+60)
aw=as
R=0
K=as-eG-20
goto u
aG:bU=1
bV=bT-X
bW=int32(uint32(bV)>>(uint(bU)%32))
if uint32(aq)<uint32(bW){goto aI
}
bX=aq
aJ:bY=bX+bV
ar=Fn11479(m,ap,bU,bY,21)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if ar==0{goto aK
}
ev= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=ar
bZ=20
b0=ar+bZ
*_i32(a,uint32(b)+40)=b0+bY
ew= *_i32(a,uint32(b)+36)
e=ew-ev+b0-bZ
goto aH
aI:bX=bW
goto aJ
aK:h=0
goto c
aB:b9=1
ca=b8-X
cb=int32(uint32(ca)>>(uint(b9)%32))
if uint32(at)<uint32(cb){goto aL
}
cc=at
aM:cd=cc+ca
au=Fn11479(m,ap,b9,cd,21)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
if au==0{goto aN
}
eI= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=au
ce=20
cf=au+ce
*_i32(a,uint32(b)+40)=cf+cd
eJ= *_i32(a,uint32(b)+36)
av=eJ-eI+cf-ce
goto aC
aL:cc=cb
goto aM
aN:h=0
goto c
aD:ax=aw
ay=j
aO:eL= *_i32(a,uint32(ay))
*_u8(a,uint32(ax))=uint8(eL)
ch=ax+1
*_i32(a,uint32(b)+36)=ch
az=ay+4
if uint32(az)<uint32(H){ax=ch
ay=az
goto aO
}
ci=az
goto aE
at:if o-(b- -64)<17{O=aC
A=af
u=o
F=aD
goto h
}
if o==i{goto aP
}
aE=i-o
if aE!=0{goto aQ
}
aR:aN=aE>>2
goto t
aP:aN=0
goto t
aQ:base.MemoryCopy(m,b- -64,o,aE)
goto aR
av:aG= *_i32(a,uint32(b)+40)
cl=aG-N
cm=2
cn=(i-o)>>(uint(cm)%32)
if 75<=af+base.I64_extend_i32_u((ck-o)>>(uint(cm)%32)+aC+N-Z){goto aS
}
aJ=cn+1
if uint32(aJ)<=uint32(cl){k=N
goto d
}
cv=1
cw=aG-Z
cx=int32(uint32(cw)>>(uint(cv)%32))
if uint32(aJ)<uint32(cx){goto aT
}
cy=aJ
aU:cz=cy+cw
aK=Fn11479(m,aF,cv,cz,21)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
if aK==0{goto aV
}
e0= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=aK
cA=20
cB=aK+cA
*_i32(a,uint32(b)+40)=cB+cz
e1= *_i32(a,uint32(b)+36)
k=e1-e0+cB-cA
d:e2=32
*_u8(a,uint32(k))=uint8(e2)
*_i32(a,uint32(b)+36)=k+1
goto aw
aS:aH=cn+an
if uint32(cl)<uint32(aH){goto aW
}
f=N
aX:if c==0{k=f
goto d
}
eR=int32(*_u8(a,uint32(l4)))
*_u8(a,uint32(f))=uint8(eR)
if c==1{goto aY
}
eS=int32(*_u8(a,uint32(l4)+1))
*_u8(a,uint32(f)+1)=uint8(eS)
if c==2{goto aZ
}
eT=int32(*_u8(a,uint32(l4)+2))
*_u8(a,uint32(f)+2)=uint8(eT)
if c==3{goto a0
}
eU=int32(*_u8(a,uint32(l4)+3))
*_u8(a,uint32(f)+3)=uint8(eU)
if c==4{goto a1
}
eV=int32(*_u8(a,uint32(l4)+4))
*_u8(a,uint32(f)+4)=uint8(eV)
if c==5{goto a2
}
eW=int32(*_u8(a,uint32(l4)+5))
*_u8(a,uint32(f)+5)=uint8(eW)
if c==6{goto a3
}
eX=int32(*_u8(a,uint32(l4)+6))
*_u8(a,uint32(f)+6)=uint8(eX)
if c==7{goto a4
}
eY=int32(*_u8(a,uint32(l4)+7))
*_u8(a,uint32(f)+7)=uint8(eY)
k=f+8
goto d
aW:co=1
cp=aG-Z
cq=int32(uint32(cp)>>(uint(co)%32))
if uint32(aH)<uint32(cq){goto a5
}
cr=aH
a6:cs=cr+cp
aI=Fn11479(m,aF,co,cs,21)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
if aI==0{goto a7
}
eP= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=aI
ct=20
cu=aI+ct
*_i32(a,uint32(b)+40)=cu+cs
eQ= *_i32(a,uint32(b)+36)
f=eQ-eP+cu-ct
goto aX
a5:cr=cq
goto a6
a7:h=0
goto c
aY:k=f+1
goto d
aZ:k=f+2
goto d
a0:k=f+3
goto d
a1:k=f+4
goto d
a2:k=f+5
goto d
a3:k=f+6
goto d
a4:k=f+7
goto d
aT:cy=cx
goto aU
aV:h=0
goto c
T:aQ=an+(i-u)>>2
cE= *_i32(a,uint32(b)+40)
if uint32(cE-y)<uint32(aQ){goto a8
}
g=y
a9:if c==0{p=g
goto f
}
fg=int32(*_u8(a,uint32(l4)))
*_u8(a,uint32(g))=uint8(fg)
cM=1
if c==cM{p=g+cM
goto f
}
fh=int32(*_u8(a,uint32(l4)+1))
*_u8(a,uint32(g)+1)=uint8(fh)
cN=2
if c==cN{p=g+cN
goto f
}
fi=int32(*_u8(a,uint32(l4)+2))
*_u8(a,uint32(g)+2)=uint8(fi)
cO=3
if c==cO{p=g+cO
goto f
}
fj=int32(*_u8(a,uint32(l4)+3))
*_u8(a,uint32(g)+3)=uint8(fj)
cP=4
if c==cP{p=g+cP
goto f
}
fk=int32(*_u8(a,uint32(l4)+4))
*_u8(a,uint32(g)+4)=uint8(fk)
cQ=5
if c==cQ{p=g+cQ
goto f
}
fl=int32(*_u8(a,uint32(l4)+5))
*_u8(a,uint32(g)+5)=uint8(fl)
cR=6
if c==cR{p=g+cR
goto f
}
fm=int32(*_u8(a,uint32(l4)+6))
*_u8(a,uint32(g)+6)=uint8(fm)
cS=7
if c==cS{p=g+cS
goto f
}
fn=int32(*_u8(a,uint32(l4)+7))
*_u8(a,uint32(g)+7)=uint8(fn)
p=g+8
f:fo=32
*_u8(a,uint32(p))=uint8(fo)
cT=p+1
*_i32(a,uint32(b)+36)=cT
fp= *_i32(a,uint32(b)+60)
bw=0
aU=cT-fp-20
goto m
a8:cF=1
cG=cE-aa
cH=int32(uint32(cG)>>(uint(cF)%32))
if uint32(aQ)<uint32(cH){goto ba
}
cI=aQ
bb:cJ=cI+cG
aR=Fn11479(m,aP,cF,cJ,21)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
if aR==0{goto bc
}
fe= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=aR
cK=20
cL=aR+cK
*_i32(a,uint32(b)+40)=cL+cJ
ff= *_i32(a,uint32(b)+36)
g=ff-fe+cL-cK
goto a9
ba:cI=cH
goto bb
bc:h=0
goto c
U:ab=1
cU=y-aa
cV=int32(uint32(cU)>>(uint(ab)%32))
if uint32(cV)<=uint32(ab){goto bd
}
cW=cV
be:cX=cW+cU
aS=Fn11479(m,aP,ab,cX,21)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
if aS==0{goto bf
}
fs= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=aS
cY=20
cZ=aS+cY
*_i32(a,uint32(b)+40)=cZ+cX
ft= *_i32(a,uint32(b)+36)
aT=ft-fs+cZ-cY
goto V
bd:cW=ab
goto be
bf:h=0
goto c
W:if aV!=0{goto bg
}
bh:c4=0
goto X
bg:base.MemoryCopy(m,b- -64,u,aV)
goto bh
Y:c6=b- -64+aZ<<2
fw= *_i32(a,uint32(l1)+32)
fx=m.T0[fw].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+444,b+440,c6,90-aZ,b+436)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
aW=1
aX=b- -64
aY=fx<<2+c6
goto n
Z:c7=66
goto aa
bi:aW=0
ea=0
aX=v
c5=bs
aZ=ac
goto n
ab:da= *_i32(a,uint32(b)+60)
db=1
dc=c8-da-20
dd=int32(uint32(dc)>>(uint(db)%32))
if uint32(a4)<uint32(dd){goto bj
}
de=a4
bk:df=de+dc
a5=Fn11479(m,da,db,df,21)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
if a5==0{goto bl
}
fC= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=a5
dg=20
dh=a5+dg
*_i32(a,uint32(b)+40)=dh+df
fD= *_i32(a,uint32(b)+36)
a6=fD-fC+dh-dg
goto ac
bj:de=dd
goto bk
bl:h=0
goto c
ad:a8=a7
dk=dj
a9=di+1
bm: *_u8(a,uint32(a8))=uint8(dk)
dl=1
dm=a8+dl
dn=int32(*_u8(a,uint32(a9)))
if dn!=0{a8=dm
dk=dn
a9=a9+dl
goto bm
}
P=dm
goto ae
ah:z=bb
goto ai
s: *_i32(a,uint32(b)+16)=fH
dT=Q+(bc-dE)+20
*_i32(a,uint32(b)+8)=dT
if fV==0{goto bn
}
bu=1
d6=int32(uint32(z)>>(uint(bu)%32))
if uint32(d6)<=uint32(bu){goto bo
}
d7=d6
bp:bb=d7
bc=dT
goto ag
aj:fQ= *_i32(a,uint32(b)+8)
dt= *_i32(a,uint32(b)+32)
fR=base.I32_div_u_s(fQ-dt-18,int32(3))
bo=fR<<2
Q=dt
goto r
ak:dv=bd-G-20
be=0
dw=du
bq:bf=3
dx=be+ad
bg=int32(*_i8(a,uint32(dx)))
if bg<0{bh=bf
goto v
}
if bg==61{bh=3
goto v
}
fS=int32(*_u8(a,uint32(bg)+uint32(_consts[160])))
if fS!=0{goto br
}
dy=1
bs:bh=dy
v:bi=int32(*_i8(a,uint32(dx+1)))
if bi<0{bj=bf
goto w
}
if bi==61{bj=bf
goto w
}
fT=int32(*_u8(a,uint32(bi)+uint32(_consts[160])))
if fT!=0{goto bt
}
dz=1
bu:bj=dz
w:bk=bj+(bh+dw)
bl=be+2
if dv&-2!=bl{be=bl
dw=bk
goto bq
}
if dv&1==0{bo=bk
Q=G
goto r
}
dA=bk
dB=bl+ad
goto al
br:dy=3
goto bs
bt:dz=3
goto bu
am:dD=3
goto an
ao:Fn4463(m,b+8,b+36,l3)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
dG= *_i32(a,uint32(b)+40)
dH= *_i32(a,uint32(b)+36)
if uint32(dG-dH)<=1{goto bv
}
ae=dH
bw:f0=15679
*_u16(a,uint32(ae))=uint16(f0)
dR=ae+2
*_i32(a,uint32(b)+36)=dR
f1= *_i32(a,uint32(b)+32)
Fn11415(m,f1)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
w= *_i32(a,uint32(b)+60)
*_i64(a,uint32(w)+8)=0
*_i64(a,uint32(w))=94489280513
*_i32(a,uint32(w)+16)=dR-w-20
f3=0
*_u8(a,uint32(ae)+2)=uint8(f3)
f4= *_i32(a,uint32(b)+56)
if f4==4{h=w
goto c
}
f5= *_i32(a,uint32(w)+4)
*_i32(a,uint32(w)+4)=f5|512
h=w
goto c
bv:dI= *_i32(a,uint32(b)+60)
dJ=1
dK=2
dL=dG-dI-20
dM=int32(uint32(dL)>>(uint(dJ)%32))
if uint32(dM)<=uint32(dK){goto bx
}
dN=dM
by:dO=dN+dL
bq=Fn11479(m,dI,dJ,dO,21)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
if bq==0{goto bz
}
fY= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=bq
dP=20
dQ=bq+dP
*_i32(a,uint32(b)+40)=dQ+dO
fZ= *_i32(a,uint32(b)+36)
ae=fZ-fY+dQ-dP
goto bw
bx:dN=dK
goto by
bz:h=0
goto c
bn:dU=0
f6= *_i32(a,uint32(l2)+36)
m.T0[f6].(func(*base.Module,int32,int32,int32,int32))(m,dU,dU,b+8,1)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
Fn4463(m,b+8,b+36,l3)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
*_i32(a,uint32(b)+16)=0
dV= *_i32(a,uint32(b)+40)
dW= *_i32(a,uint32(b)+36)
if uint32(dV-dW)<uint32(a0){goto bA
}
d=dW
bB:gc=15679
*_u16(a,uint32(d))=uint16(gc)
if c==0{q=d+2
goto g
}
gd=int32(*_u8(a,uint32(l4)))
*_u8(a,uint32(d)+2)=uint8(gd)
if c==1{q=d+3
goto g
}
ge=int32(*_u8(a,uint32(l4)+1))
*_u8(a,uint32(d)+3)=uint8(ge)
if c==2{q=d+4
goto g
}
gf=int32(*_u8(a,uint32(l4)+2))
*_u8(a,uint32(d)+4)=uint8(gf)
if c==3{q=d+5
goto g
}
gg=int32(*_u8(a,uint32(l4)+3))
*_u8(a,uint32(d)+5)=uint8(gg)
if c==4{q=d+6
goto g
}
gh=int32(*_u8(a,uint32(l4)+4))
*_u8(a,uint32(d)+6)=uint8(gh)
if c==5{q=d+7
goto g
}
gi=int32(*_u8(a,uint32(l4)+5))
*_u8(a,uint32(d)+7)=uint8(gi)
if c==6{q=d+8
goto g
}
gj=int32(*_u8(a,uint32(l4)+6))
*_u8(a,uint32(d)+8)=uint8(gj)
if c==7{q=d+9
goto g
}
gk=int32(*_u8(a,uint32(l4)+7))
*_u8(a,uint32(d)+9)=uint8(gk)
q=d+10
g:gl=32
*_u8(a,uint32(q))=uint8(gl)
d5=q+1
*_i32(a,uint32(b)+36)=d5
gm= *_i32(a,uint32(b)+60)
bs=d5-gm-20
bt=0
gn= *_i32(a,uint32(b)+440)
if gn==bt{a1=bt
a2=v
a3=bs
goto o
}
if 4294967290<uint32(ac-91){a1=bt
a2=v
a3=bs
goto o
}
if ba!=0{goto bC
}
bD:goto bi
bA:dX= *_i32(a,uint32(b)+60)
dY=1
dZ=dV-dX-20
d0=int32(uint32(dZ)>>(uint(dY)%32))
if uint32(a0)<uint32(d0){goto bE
}
d1=a0
bF:d2=d1+dZ
br=Fn11479(m,dX,dY,d2,21)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
if br==0{goto bG
}
ga= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=br
d3=20
d4=br+d3
*_i32(a,uint32(b)+40)=d4+d2
gb= *_i32(a,uint32(b)+36)
d=gb-ga+d4-d3
goto bB
bE:d1=d0
goto bF
bG:h=0
goto c
bC:base.MemoryCopy(m,b- -64,v,ba)
goto bD
bo:d7=bu
goto bp
}
func Fn7376(m*base.Module,l0 int32,l1 int32){a:=m.M
var bI,b,as,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV int32
var at,au,bW,bX,bY,bZ,s,b0,b1,b2,b3,b4,b5,b6,b7,av int32
var aw,b8,b9,ca,cb,i,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl int32
var ax,ay,cm,cn,co,cp,t,cq,cr,cs,ct,cu,cv,cw,cx,az int32
var aA,cy,cz,cA,cB,j,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL int32
var aB,aC,cM,cN,cO,cP,k,cQ,cR,cS,cT,cU,cV,cW,cX,cY int32
var cZ,aD,aE,c0,c1,c2,c3,n,c4,c5,c6,c7,c8,c9,da,db int32
var dc,o,d,dd,de,df,dg,dh,v,p,di,aF,dj,I,J,aG int32
var aH,aI,w,aJ,x,aK,dk,dl,dm,aL,aM,dn,do,dp,dq,dr int32
var ds,dt,K,du,aN,L,aO,y,z,aP,dv,dw,aQ,N,aR,O int32
var P,dx,dy,dz,aS,aT,dA,dB,dC,dD,dE,dF,dG,aU,dH,dI int32
var dJ,aV,dK,dL,dM,dN,dO,e,dP,dQ,dR,f,dS,dT,dU,dV int32
var A,q,dW,aW,dX,Q,R,aX,aY,aZ,B,a0,C,a1,dY,dZ int32
var d0,a2,a3,d1,d2,d3,d4,d5,d6,d7,S,d8,a4,T,a5,D int32
var E,a6,d9,ea,a7,U,a8,V,W,eb,ec,ed,a9,ba,ee,ef int32
var eg,eh,ei,ej,ek,bb,el,X,em,bc,Y,bd,F,G,be,en int32
var eo,bf,Z,bg,aa,ab,ep,eq,er,bh,bi,es,et,eu,ev,l int32
var ew,ex,ey,ez,eA,bj,eB,eC,eD,bk,eE,bl,eF,eG,bm,eH int32
var bn,H,eI,u,bo,bp,eJ,bq,eK,eL,ac,eM,eN,eO,eP,eQ int32
var r,eR,eS,eT,eU,eV,eW,eX,eY,g,eZ,e0,br,e1,e2,e3 int32
var e4,e5,e6,bs,e7,bt,e8,e9,fa,fb,fc,ad,fd,fe,ff,fg int32
var fh,fi,fj,fk,h,fl,fm,bu,fn,fo,fp,fq,fr,fs,bv,ft int32
var fu,fv,bw,fw,ae,fx,fy,fz,bx,fA,af,fB,fC,fD,by,fE int32
var ag,fF,fG,fH,bz,fI,ah,fJ,fK,fL,bA,fM,ai,fN,fO,fP int32
var bB,fQ,aj,fR,fS,fT,fU,bC,fV,ak,fW,fX,fY,fZ,bD,f0 int32
var al,f1,f2,f3,f4,bE,f5,am,f6,f7,an int32
var f8,bF,f9,ga,ao,gb,gc,gd,ge,bG,gf,gg,ap,gh,bH,gi int64
var gj,aq,gk,gl,gm,ar,gn,gp,gq,gr,gs,c,gt,gu int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bV,bY,b7,ca,cl,co,cx,cA,cL,cO,cZ,c2,dm,dp,dz,dC
_,_,_,_,_,_,_,_,_,_,_,_=d0,d3,ed,eg,er,eu,eS,e2,fo,f9,gf,gi
bI=m.G0
b=bI-736
m.G0=b
as= *_i32(a,uint32(l0)+28)
if uint32(as)<=2{goto y
}
bt=0
Fn10898(m,bt,8192,9044441,bt)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
e9= *(*int32)(unsafe.Add(a,_consts[161]))
if e9!=0{goto b
}
c=0
*_i64(a,uint32(b)+728)=c
*_i64(a,uint32(b)+720)=c
*_i64(a,uint32(b)+712)=c
*_i64(a,uint32(b)+704)=c
*_i64(a,uint32(b)+696)=c
*_i64(a,uint32(b)+688)=c
*_i64(a,uint32(b)+656)=c
*_i64(a,uint32(b)+648)=c
*_i64(a,uint32(b)+640)=c
*_i64(a,uint32(b)+632)=c
*_i64(a,uint32(b)+624)=c
*_i64(a,uint32(b)+616)=c
*_i64(a,uint32(b)+584)=c
*_i64(a,uint32(b)+576)=c
*_i64(a,uint32(b)+568)=c
*_i64(a,uint32(b)+560)=c
*_i64(a,uint32(b)+552)=c
*_i64(a,uint32(b)+544)=c
*_i64(a,uint32(b)+512)=c
*_i64(a,uint32(b)+504)=c
*_i64(a,uint32(b)+496)=c
*_i64(a,uint32(b)+488)=c
*_i64(a,uint32(b)+480)=c
*_i64(a,uint32(b)+472)=c
*_i64(a,uint32(b)+440)=c
*_i64(a,uint32(b)+432)=c
*_i64(a,uint32(b)+424)=c
*_i64(a,uint32(b)+416)=c
*_i64(a,uint32(b)+408)=c
*_i64(a,uint32(b)+400)=c
*_i64(a,uint32(b)+368)=c
*_i64(a,uint32(b)+360)=c
*_i64(a,uint32(b)+352)=c
*_i64(a,uint32(b)+344)=c
*_i64(a,uint32(b)+336)=c
*_i64(a,uint32(b)+328)=c
*_i64(a,uint32(b)+296)=c
*_i64(a,uint32(b)+288)=c
*_i64(a,uint32(b)+280)=c
*_i64(a,uint32(b)+272)=c
*_i64(a,uint32(b)+264)=c
*_i64(a,uint32(b)+256)=c
*_i64(a,uint32(b)+224)=c
*_i64(a,uint32(b)+216)=c
*_i64(a,uint32(b)+208)=c
*_i64(a,uint32(b)+200)=c
*_i64(a,uint32(b)+192)=c
*_i64(a,uint32(b)+184)=c
*_i64(a,uint32(b)+152)=c
*_i64(a,uint32(b)+144)=c
*_i64(a,uint32(b)+136)=c
*_i64(a,uint32(b)+128)=c
*_i64(a,uint32(b)+120)=c
*_i64(a,uint32(b)+112)=c
fa= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+84))=b+92
*_i32(a,uint32(b+80))=b+112
*_i32(a,uint32(b+76))=b+164
*_i32(a,uint32(b+72))=b+184
*_i32(a,uint32(b+68))=b+236
*_i32(a,uint32(b- -64))=b+256
*_i32(a,uint32(b+60))=b+308
*_i32(a,uint32(b+56))=b+328
*_i32(a,uint32(b+52))=b+380
*_i32(a,uint32(b+48))=b+400
*_i32(a,uint32(b+44))=b+452
*_i32(a,uint32(b+40))=b+472
*_i32(a,uint32(b+36))=b+524
*_i32(a,uint32(b+32))=b+544
*_i32(a,uint32(b)+28)=b+596
*_i32(a,uint32(b)+24)=b+616
*_i32(a,uint32(b)+20)=b+668
*_i32(a,uint32(b)+16)=b+688
fb=Fn11538(m,fa,9600985,b+16)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
if fb== -1{goto b
}
ad=2
fd= *(*int32)(unsafe.Add(a,_consts[162]))
if fd==ad{goto z
}
ff=int32(*(*uint8)(unsafe.Add(a,_consts[163])))
if ff==1{goto A
}
Fn8724(m)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
fi= *(*int32)(unsafe.Add(a,_consts[164]))
if fi!=23377752{goto B
}
C:fu=int32(*(*uint8)(unsafe.Add(a,_consts[165])))
if fu!=0{goto D
}
E:bw= *_i32(a,uint32(b)+704)
*(*int32)(unsafe.Add(a,_consts[165]))=bw
fw= *_i32(a,uint32(b)+700)
*(*int32)(unsafe.Add(a,_consts[166]))=fw
ae= *_i32(a,uint32(b)+696)
*(*int32)(unsafe.Add(a,_consts[167]))=ae
if bw&65280!=0{goto F
}
G:fy=int32(*(*uint8)(unsafe.Add(a,_consts[168])))
if fy!=0{goto H
}
I:bx= *_i32(a,uint32(b)+632)
*(*int32)(unsafe.Add(a,_consts[168]))=bx
fA= *_i32(a,uint32(b)+628)
*(*int32)(unsafe.Add(a,_consts[169]))=fA
af= *_i32(a,uint32(b)+624)
*(*int32)(unsafe.Add(a,_consts[170]))=af
if bx&65280!=0{goto J
}
K:fC=int32(*(*uint8)(unsafe.Add(a,_consts[171])))
if fC!=0{goto L
}
M:by= *_i32(a,uint32(b)+560)
*(*int32)(unsafe.Add(a,_consts[171]))=by
fE= *_i32(a,uint32(b)+556)
*(*int32)(unsafe.Add(a,_consts[172]))=fE
ag= *_i32(a,uint32(b)+552)
*(*int32)(unsafe.Add(a,_consts[173]))=ag
if by&65280!=0{goto N
}
O:fG=int32(*(*uint8)(unsafe.Add(a,_consts[174])))
if fG!=0{goto P
}
Q:bz= *_i32(a,uint32(b)+488)
*(*int32)(unsafe.Add(a,_consts[174]))=bz
fI= *_i32(a,uint32(b)+484)
*(*int32)(unsafe.Add(a,_consts[175]))=fI
ah= *_i32(a,uint32(b)+480)
*(*int32)(unsafe.Add(a,_consts[176]))=ah
if bz&65280!=0{goto R
}
S:fK=int32(*(*uint8)(unsafe.Add(a,_consts[177])))
if fK!=0{goto T
}
U:bA= *_i32(a,uint32(b)+416)
*(*int32)(unsafe.Add(a,_consts[177]))=bA
fM= *_i32(a,uint32(b)+412)
*(*int32)(unsafe.Add(a,_consts[178]))=fM
ai= *_i32(a,uint32(b)+408)
*(*int32)(unsafe.Add(a,_consts[179]))=ai
if bA&65280!=0{goto V
}
W:fO=int32(*(*uint8)(unsafe.Add(a,_consts[180])))
if fO!=0{goto X
}
Y:bB= *_i32(a,uint32(b)+344)
*(*int32)(unsafe.Add(a,_consts[180]))=bB
fQ= *_i32(a,uint32(b)+340)
*(*int32)(unsafe.Add(a,_consts[181]))=fQ
aj= *_i32(a,uint32(b)+336)
*(*int32)(unsafe.Add(a,_consts[182]))=aj
if bB&65280!=0{goto Z
}
aa:fS= *_i32(a,uint32(b)+256)
if fS==0{goto i
}
fT=int32(*(*uint8)(unsafe.Add(a,_consts[183])))
if fT!=0{goto ab
}
ac:bC= *_i32(a,uint32(b)+272)
*(*int32)(unsafe.Add(a,_consts[183]))=bC
fV= *_i32(a,uint32(b)+268)
*(*int32)(unsafe.Add(a,_consts[184]))=fV
ak= *_i32(a,uint32(b)+264)
*(*int32)(unsafe.Add(a,_consts[185]))=ak
if bC&65280==0{goto i
}
fW= *_i32(a,uint32(ak))
*_i32(a,uint32(ak))=fW+1
i:fX= *_i32(a,uint32(b)+184)
if fX==0{goto j
}
fY=int32(*(*uint8)(unsafe.Add(a,_consts[186])))
if fY!=0{goto ad
}
ae:bD= *_i32(a,uint32(b)+200)
*(*int32)(unsafe.Add(a,_consts[186]))=bD
f0= *_i32(a,uint32(b)+196)
*(*int32)(unsafe.Add(a,_consts[187]))=f0
al= *_i32(a,uint32(b)+192)
*(*int32)(unsafe.Add(a,_consts[188]))=al
if bD&65280==0{goto j
}
f1= *_i32(a,uint32(al))
*_i32(a,uint32(al))=f1+1
j:f2= *_i32(a,uint32(b)+112)
if f2==0{goto k
}
f3=int32(*(*uint8)(unsafe.Add(a,_consts[189])))
if f3!=0{goto af
}
l:bE= *_i32(a,uint32(b)+128)
*(*int32)(unsafe.Add(a,_consts[189]))=bE
f5= *_i32(a,uint32(b)+124)
*(*int32)(unsafe.Add(a,_consts[190]))=f5
am= *_i32(a,uint32(b)+120)
*(*int32)(unsafe.Add(a,_consts[191]))=am
if bE&65280==0{goto k
}
f6= *_i32(a,uint32(am))
*_i32(a,uint32(am))=f6+1
k:f7=0
*(*uint8)(unsafe.Add(a,_consts[192]))=uint8(f7)
an=3
m: *_i32(a,uint32(l1)+8)=an
b:m.G0=b+736
return
y: *_i32(a,uint32(b)+616)=0
bJ=1
*_u8(a,uint32(b)+544)=uint8(bJ)
bK= *(*int32)(unsafe.Add(a,_consts[193]))
*_i32(a,uint32(b)+4)=bK
*_i32(a,uint32(b))=b+616
*_i32(a,uint32(b)+8)=b+544
bL=Fn11538(m,as,9136265,b)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL== -1{goto b
}
bN= *(*int32)(unsafe.Add(a,_consts[162]))
if bN==2{goto ag
}
bP=int32(*(*uint8)(unsafe.Add(a,_consts[163])))
if bP!=1{goto ah
}
Fn7365(m,8485410)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
ai: *_i32(a,uint32(l1)+8)=2
goto b
a:return
ah:bR=int32(*(*uint8)(unsafe.Add(a,_consts[165])))
if bR!=0{goto aj
}
ak:bT=Fn13254(m)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[165]))=775
bV=27997048
*(*int32)(unsafe.Add(a,_consts[167]))=bT
at= *_i32(a,uint32(b)+616)
au= *_i32(a,uint32(at))
bW= *_i32(a,uint32(au))
*_i32(a,uint32(au))=bW+1
bX= *(*int32)(unsafe.Add(a,_consts[167]))
bY=Fn13301(m,bX,at)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
s=Fn11437(m)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1=0
*_u8(a,uint32(s)+24)=uint8(b1)
*_i64(a,uint32(s)+16)=7954887938863529988
*_i64(a,uint32(s)+8)=0
*_i64(a,uint32(s))=94489280513
Fn11570(m,27997048,s)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3=int32(*(*uint8)(unsafe.Add(a,_consts[168])))
if b3!=0{goto al
}
am:b5=Fn13254(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[168]))=775
b7=27997064
*(*int32)(unsafe.Add(a,_consts[170]))=b5
av= *_i32(a,uint32(b)+616)
aw= *_i32(a,uint32(av))
b8= *_i32(a,uint32(aw))
*_i32(a,uint32(aw))=b8+1
b9= *(*int32)(unsafe.Add(a,_consts[170]))
ca=Fn13301(m,b9,av)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
i=Fn11437(m)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(i)+16)=5
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
cd=0
*_u8(a,uint32(i)+25)=uint8(cd)
ce= *(*int32)(unsafe.Add(a,_consts[194]))
*_i32(a,uint32(i)+20)=ce
cf=int32(*(*uint8)(unsafe.Add(a,_consts[195])))
*_u8(a,uint32(i)+24)=uint8(cf)
Fn11570(m,27997064,i)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch=int32(*(*uint8)(unsafe.Add(a,_consts[171])))
if ch!=0{goto an
}
ao:cj=Fn13254(m)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[171]))=775
cl=27997080
*(*int32)(unsafe.Add(a,_consts[173]))=cj
ax= *_i32(a,uint32(b)+616)
ay= *_i32(a,uint32(ax))
cm= *_i32(a,uint32(ay))
*_i32(a,uint32(ay))=cm+1
cn= *(*int32)(unsafe.Add(a,_consts[173]))
co=Fn13301(m,cn,ax)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
t=Fn11437(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr=0
*_u8(a,uint32(t)+24)=uint8(cr)
*_i64(a,uint32(t)+16)=7233174016834404356
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=94489280513
Fn11570(m,27997080,t)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct=int32(*(*uint8)(unsafe.Add(a,_consts[174])))
if ct!=0{goto ap
}
aq:cv=Fn13254(m)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[174]))=775
cx=27997096
*(*int32)(unsafe.Add(a,_consts[176]))=cv
az= *_i32(a,uint32(b)+616)
aA= *_i32(a,uint32(az))
cy= *_i32(a,uint32(aA))
*_i32(a,uint32(aA))=cy+1
cz= *(*int32)(unsafe.Add(a,_consts[176]))
cA=Fn13301(m,cz,az)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
j=Fn11437(m)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
*_i32(a,uint32(j)+16)=5
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
cD=0
*_u8(a,uint32(j)+25)=uint8(cD)
cE= *(*int32)(unsafe.Add(a,_consts[196]))
*_i32(a,uint32(j)+20)=cE
cF=int32(*(*uint8)(unsafe.Add(a,_consts[197])))
*_u8(a,uint32(j)+24)=uint8(cF)
Fn11570(m,27997096,j)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH=int32(*(*uint8)(unsafe.Add(a,_consts[177])))
if cH!=0{goto ar
}
as:cJ=Fn13254(m)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[177]))=775
cL=27997112
*(*int32)(unsafe.Add(a,_consts[179]))=cJ
aB= *_i32(a,uint32(b)+616)
aC= *_i32(a,uint32(aB))
cM= *_i32(a,uint32(aC))
*_i32(a,uint32(aC))=cM+1
cN= *(*int32)(unsafe.Add(a,_consts[179]))
cO=Fn13301(m,cN,aB)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
k=Fn11437(m)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
*_i32(a,uint32(k)+16)=7
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
cR=0
*_u8(a,uint32(k)+27)=uint8(cR)
cS= *(*int32)(unsafe.Add(a,_consts[198]))
*_i32(a,uint32(k)+20)=cS
cT= *(*int32)(unsafe.Add(a,_consts[199]))
*_i32(a,uint32(k)+23)=cT
Fn11570(m,27997112,k)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV=int32(*(*uint8)(unsafe.Add(a,_consts[180])))
if cV!=0{goto at
}
au:cX=Fn13254(m)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[180]))=775
cZ=27997128
*(*int32)(unsafe.Add(a,_consts[182]))=cX
aD= *_i32(a,uint32(b)+616)
aE= *_i32(a,uint32(aD))
c0= *_i32(a,uint32(aE))
*_i32(a,uint32(aE))=c0+1
c1= *(*int32)(unsafe.Add(a,_consts[182]))
c2=Fn13301(m,c1,aD)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
n=Fn11436(m)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
c5=0
*_u8(a,uint32(n)+22)=uint8(c5)
c6=25447
*_u16(a,uint32(n)+20)=uint16(c6)
*_i32(a,uint32(n)+16)=2
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
Fn11570(m,27997128,n)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c8= *_i32(a,uint32(b)+616)
c9= *_i32(a,uint32(c8))
da= *_i32(a,uint32(c9)+16)
db=int32(*(*uint8)(unsafe.Add(a,_consts[183])))
if db!=0{goto av
}
aw:o=da+48
d=Fn11437(m)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
*_i32(a,uint32(d)+16)=10
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
de=0
*_u8(a,uint32(d)+30)=uint8(de)
df=int32(*(*uint16)(unsafe.Add(a,_consts[200])))
*_u16(a,uint32(d)+28)=uint16(df)
f8= *(*int64)(unsafe.Add(a,_consts[201]))
*_i64(a,uint32(d)+20)=f8
dg= *_i32(a,uint32(b)+616)
dh= *_i32(a,uint32(dg))
v= *_i32(a,uint32(dh)+16)
p= *(*int32)(unsafe.Add(a,_consts[202]))
if v!=p{goto ax
}
ay:dk=Fn13254(m)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[183]))=775
dm=27997144
*(*int32)(unsafe.Add(a,_consts[185]))=dk
aL= *_i32(a,uint32(b)+616)
aM= *_i32(a,uint32(aL))
dn= *_i32(a,uint32(aM))
*_i32(a,uint32(aM))=dn+1
do= *(*int32)(unsafe.Add(a,_consts[185]))
dp=Fn13301(m,do,aL)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
dr=int32(*_u8(a,uint32(d)+4))
if dr&64==0{goto az
}
aA:Fn11570(m,27997144,d)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
n:dI=int32(*_u8(a,uint32(d)+4))
if dI&64!=0{goto o
}
dJ= *_i32(a,uint32(d))
aV=dJ-1
*_i32(a,uint32(d))=aV
if aV!=0{goto o
}
Fn11415(m,d)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
o:dL=int32(*(*uint8)(unsafe.Add(a,_consts[186])))
if dL!=0{goto aB
}
aC:dN=int32(*(*uint8)(unsafe.Add(a,_consts[189])))
if dN!=0{goto aD
}
aE:e=Fn11437(m)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
*_i32(a,uint32(e)+16)=10
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
dQ=0
*_u8(a,uint32(e)+30)=uint8(dQ)
gc= *(*int64)(unsafe.Add(a,_consts[203]))
*_i64(a,uint32(e)+20)=gc
dR=int32(*(*uint16)(unsafe.Add(a,_consts[204])))
*_u16(a,uint32(e)+28)=uint16(dR)
f=Fn11438(m)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
*_i32(a,uint32(f)+16)=15
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
dT=0
*_u8(a,uint32(f)+35)=uint8(dT)
gd= *(*int64)(unsafe.Add(a,_consts[205]))
*_i64(a,uint32(f)+27)=gd
ge= *(*int64)(unsafe.Add(a,_consts[206]))
*_i64(a,uint32(f)+20)=ge
dU= *_i32(a,uint32(b)+616)
dV= *_i32(a,uint32(dU))
A= *_i32(a,uint32(dV)+16)
q= *(*int32)(unsafe.Add(a,_consts[207]))
if A!=q{goto aF
}
aG:dY=Fn13254(m)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[186]))=775
d0=27997160
*(*int32)(unsafe.Add(a,_consts[188]))=dY
a2= *_i32(a,uint32(b)+616)
a3= *_i32(a,uint32(a2))
d1= *_i32(a,uint32(a3))
*_i32(a,uint32(a3))=d1+1
d2= *(*int32)(unsafe.Add(a,_consts[188]))
d3=Fn13301(m,d2,a2)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
d5=int32(*_u8(a,uint32(e)+4))
if d5&64==0{goto aH
}
aI:Fn11570(m,27997160,e)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
aJ:ep=Fn13254(m)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[189]))=775
er=27997176
*(*int32)(unsafe.Add(a,_consts[191]))=ep
bh= *_i32(a,uint32(b)+616)
bi= *_i32(a,uint32(bh))
es= *_i32(a,uint32(bi))
*_i32(a,uint32(bi))=es+1
et= *(*int32)(unsafe.Add(a,_consts[191]))
eu=Fn13301(m,et,bh)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
l=Fn11438(m)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
*_i32(a,uint32(l)+16)=15
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
ex=0
*_u8(a,uint32(l)+35)=uint8(ex)
gl= *(*int64)(unsafe.Add(a,_consts[208]))
*_i64(a,uint32(l)+20)=gl
gm= *(*int64)(unsafe.Add(a,_consts[209]))
*_i64(a,uint32(l)+27)=gm
Fn11570(m,27997176,l)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
aK:ez=int32(*_u8(a,uint32(e)+4))
if ez&64!=0{goto p
}
eA= *_i32(a,uint32(e))
bj=eA-1
*_i32(a,uint32(e))=bj
if bj!=0{goto p
}
Fn11415(m,e)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
p:eC=int32(*_u8(a,uint32(f)+4))
if eC&64!=0{goto q
}
eD= *_i32(a,uint32(f))
bk=eD-1
*_i32(a,uint32(f))=bk
if bk!=0{goto q
}
Fn11415(m,f)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
q:bl=1
*(*uint8)(unsafe.Add(a,_consts[192]))=uint8(bl)
eF=int32(*_u8(a,uint32(b)+544))
if eF==bl{goto aL
}
Fn8724(m)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
aM:eV= *(*int32)(unsafe.Add(a,_consts[162]))
if eV==2{goto c
}
eW= *(*int32)(unsafe.Add(a,_consts[164]))
if eW==23377752{goto c
}
eX= *(*int32)(unsafe.Add(a,_consts[210]))
eY= *_i32(a,uint32(eX)+140)
g=Fn11439(m)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
*_i32(a,uint32(g)+16)=20
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
e0=0
*_u8(a,uint32(g)+40)=uint8(e0)
br=1
*(*uint8)(unsafe.Add(a,_consts[211]))=uint8(br)
gr= *(*int64)(unsafe.Add(a,_consts[212]))
*_i64(a,uint32(g)+20)=gr
gs= *(*int64)(unsafe.Add(a,_consts[213]))
*_i64(a,uint32(g)+28)=gs
e1= *(*int32)(unsafe.Add(a,_consts[214]))
*_i32(a,uint32(g)+36)=e1
e2=Fn13409(m,g,eY,br,16)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
e4=0
*(*uint8)(unsafe.Add(a,_consts[211]))=uint8(e4)
e5=int32(*_u8(a,uint32(g)+4))
if e5&64!=0{goto c
}
e6= *_i32(a,uint32(g))
bs=e6-1
*_i32(a,uint32(g))=bs
if bs!=0{goto c
}
Fn11415(m,g)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=3
goto b
ag:Fn7367(m,2,8875728)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto ai
aj:Fn13803(m,27997048)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto ak
al:Fn13803(m,27997064)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto am
an:Fn13803(m,27997080)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
goto ao
ap:Fn13803(m,27997096)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto aq
ar:Fn13803(m,27997112)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto as
at:Fn13803(m,27997128)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
goto au
av:Fn13803(m,27997144)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[183]))=0
goto aw
aN:bF= *_i64(a,uint32(d)+8)
if bF==0{goto aO
}
ao=bF
aP:K= *_i32(a,uint32(o)+16)
du= *_i32(a,uint32(o)+12)
aN= *_i32(a,uint32(K+(du|base.I32_wrap_i64(ao))<<2))
if aN== -1{goto aQ
}
L=aN+K
aO= *_i32(a,uint32(L)+24)
if aO==d{O=L
goto r
}
y=L
z=aO
aR:gb= *_i64(a,uint32(y)+16)
if gb!=ao{goto d
}
if z==0{goto d
}
aP= *_i32(a,uint32(z)+16)
dv= *_i32(a,uint32(d)+16)
if aP!=dv{goto d
}
dw=Fn37983(m,z+20,d+20,aP)
a=m.M
if dw==0{O=y
goto r
}
d:aQ= *_i32(a,uint32(y)+12)
if aQ== -1{goto aS
}
N=aQ+K
aR= *_i32(a,uint32(N)+24)
if aR!=d{y=N
z=aR
goto aR
}
O=N
r:P=O
s:if P!=0{goto aT
}
aU=0
Fn10898(m,aU,8192,9044784,aU)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
goto n
ax:di=int32(*_u8(a,uint32(p)+16))
if di&1!=0{goto aU
}
aI=v
aV:w= *_i32(a,uint32(aI)+8)
aJ=base.B2i32(w==p)
if w==p{x=aJ
goto e
}
if w!=0{aI=w
goto aV
}
x=aJ
e:aK=x
aW:if aK==0{goto aN
}
goto ay
aU:aF= *_i32(a,uint32(v)+312)
if aF==0{goto aX
}
dj= *_i32(a,uint32(v)+328)
I=dj
J=aF-1
aY:aG= *_i32(a,uint32(I))
aH=base.B2i32(aG==p)
if aG==p{x=aH
goto e
}
if J!=0{I=I+4
J=J-1
goto aY
}
x=aH
goto e
aX:aK=0
goto aW
az:ds= *_i32(a,uint32(d))
*_i32(a,uint32(d))=ds+1
goto aA
aO:f9=Fn13772(m,d)
a=m.M
ga= *_i64(a,uint32(d)+8)
ao=ga
goto aP
aQ:P=0
goto s
aS:P=0
goto s
aT:dx=Fn13254(m)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[183]))=775
dz=27997144
*(*int32)(unsafe.Add(a,_consts[185]))=dx
aS= *_i32(a,uint32(b)+616)
aT= *_i32(a,uint32(aS))
dA= *_i32(a,uint32(aT))
*_i32(a,uint32(aT))=dA+1
dB= *(*int32)(unsafe.Add(a,_consts[185]))
dC=Fn13301(m,dB,aS)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE=int32(*_u8(a,uint32(d)+4))
if dE&64==0{goto aZ
}
a0:Fn11570(m,27997144,d)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
goto n
aZ:dF= *_i32(a,uint32(d))
*_i32(a,uint32(d))=dF+1
goto a0
aB:Fn13803(m,27997160)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[186]))=0
goto aC
aD:Fn13803(m,27997176)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[189]))=0
goto aE
a1:bG= *_i64(a,uint32(e)+8)
if bG==0{goto a2
}
ap=bG
a3:S= *_i32(a,uint32(o)+16)
d8= *_i32(a,uint32(o)+12)
a4= *_i32(a,uint32(S+(d8|base.I32_wrap_i64(ap))<<2))
if a4== -1{goto a4
}
T=a4+S
a5= *_i32(a,uint32(T)+24)
if a5==e{V=T
goto t
}
D=T
E=a5
a5:gh= *_i64(a,uint32(D)+16)
if gh!=ap{goto f
}
if E==0{goto f
}
a6= *_i32(a,uint32(E)+16)
d9= *_i32(a,uint32(e)+16)
if a6!=d9{goto f
}
ea=Fn37983(m,E+20,e+20,a6)
a=m.M
if ea==0{V=D
goto t
}
f:a7= *_i32(a,uint32(D)+12)
if a7== -1{goto a6
}
U=a7+S
a8= *_i32(a,uint32(U)+24)
if a8!=e{D=U
E=a8
goto a5
}
V=U
t:W=V
u:if W!=0{goto a7
}
bb=0
Fn10898(m,bb,8192,9044903,bb)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
a8:bH= *_i64(a,uint32(f)+8)
if bH==0{goto a9
}
aq=bH
ba:X= *_i32(a,uint32(o)+16)
em= *_i32(a,uint32(o)+12)
bc= *_i32(a,uint32(X+(em|base.I32_wrap_i64(aq))<<2))
if bc== -1{goto bb
}
Y=bc+X
bd= *_i32(a,uint32(Y)+24)
if bd==f{aa=Y
goto v
}
F=Y
G=bd
bc:gk= *_i64(a,uint32(F)+16)
if gk!=aq{goto g
}
if G==0{goto g
}
be= *_i32(a,uint32(G)+16)
en= *_i32(a,uint32(f)+16)
if be!=en{goto g
}
eo=Fn37983(m,G+20,f+20,be)
a=m.M
if eo==0{aa=F
goto v
}
g:bf= *_i32(a,uint32(F)+12)
if bf== -1{goto bd
}
Z=bf+X
bg= *_i32(a,uint32(Z)+24)
if bg!=f{F=Z
G=bg
goto bc
}
aa=Z
v:ab=aa
w:if ab==0{goto aK
}
goto aJ
aF:dW=int32(*_u8(a,uint32(q)+16))
if dW&1!=0{goto be
}
aZ=A
bf:B= *_i32(a,uint32(aZ)+8)
a0=base.B2i32(B==q)
if B==q{C=a0
goto h
}
if B!=0{aZ=B
goto bf
}
C=a0
h:a1=C
bg:if a1==0{goto a1
}
goto aG
be:aW= *_i32(a,uint32(A)+312)
if aW==0{goto bh
}
dX= *_i32(a,uint32(A)+328)
Q=dX
R=aW-1
bi:aX= *_i32(a,uint32(Q))
aY=base.B2i32(aX==q)
if aX==q{C=aY
goto h
}
if R!=0{Q=Q+4
R=R-1
goto bi
}
C=aY
goto h
bh:a1=0
goto bg
aH:d6= *_i32(a,uint32(e))
*_i32(a,uint32(e))=d6+1
goto aI
a2:gf=Fn13772(m,e)
a=m.M
gg= *_i64(a,uint32(e)+8)
ap=gg
goto a3
a4:W=0
goto u
a6:W=0
goto u
a7:eb=Fn13254(m)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[186]))=775
ed=27997160
*(*int32)(unsafe.Add(a,_consts[188]))=eb
a9= *_i32(a,uint32(b)+616)
ba= *_i32(a,uint32(a9))
ee= *_i32(a,uint32(ba))
*_i32(a,uint32(ba))=ee+1
ef= *(*int32)(unsafe.Add(a,_consts[188]))
eg=Fn13301(m,ef,a9)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
ei=int32(*_u8(a,uint32(e)+4))
if ei&64==0{goto bj
}
bk:Fn11570(m,27997160,e)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
goto a8
bj:ej= *_i32(a,uint32(e))
*_i32(a,uint32(e))=ej+1
goto bk
a9:gi=Fn13772(m,f)
a=m.M
gj= *_i64(a,uint32(f)+8)
aq=gj
goto ba
bb:ab=0
goto w
bd:ab=0
goto w
aL:ar=0
*_i64(a,uint32(b)+708)=ar
*_i64(a,uint32(b)+700)=ar
*_i64(a,uint32(b)+692)=ar
eG= *(*int32)(unsafe.Add(a,_consts[215]))
bm=Fn13251(m,eG,8708126,25)
a=m.M
if bm!=0{goto bl
}
bn=0
bm: *_i32(a,uint32(b)+688)=bn
H=b+688
eI=m.G0
u=eI-16
m.G0=u
bo= *(*int32)(unsafe.Add(a,_consts[216]))
if bo==0{goto bn
}
ac=bo
bo:eM=int32(*_u8(a,uint32(ac)+4))
if eM&128!=0{goto bp
}
eP=Fn11437(m)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
r=eP
bq:eR= *_i32(a,uint32(H)+24)
*_i32(a,uint32(r)+24)=eR
gn= *_i64(a,uint32(H)+16)
*_i64(a,uint32(r)+16)=gn
gp= *_i64(a,uint32(H)+8)
*_i64(a,uint32(r)+8)=gp
gq= *_i64(a,uint32(H))
*_i64(a,uint32(r))=gq
*_i32(a,uint32(u)+8)=13
*_i32(a,uint32(u))=r
eS=Fn13293(m,ac,8708152,16,u)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
m.G0=u+16
goto aM
bl:eH= *_i32(a,uint32(bm))
bn=eH
goto bm
bn:bp=Fn11440(m)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[216]))=bp
bq=0
Fn13253(m,bp,bq,6649,bq)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
eL= *(*int32)(unsafe.Add(a,_consts[216]))
ac=eL
goto bo
bp:eN=Fn11413(m,28)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
r=eN
goto bq
z:Fn7367(m,2,8875728)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
an=ad
goto m
A:Fn7365(m,8485410)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
an=ad
goto m
B:fj= *(*int32)(unsafe.Add(a,_consts[210]))
fk= *_i32(a,uint32(fj)+140)
h=Fn11439(m)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
*_i32(a,uint32(h)+16)=20
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
fm=0
*_u8(a,uint32(h)+40)=uint8(fm)
bu=1
*(*uint8)(unsafe.Add(a,_consts[211]))=uint8(bu)
gt= *(*int64)(unsafe.Add(a,_consts[212]))
*_i64(a,uint32(h)+20)=gt
gu= *(*int64)(unsafe.Add(a,_consts[213]))
*_i64(a,uint32(h)+28)=gu
fn= *(*int32)(unsafe.Add(a,_consts[214]))
*_i32(a,uint32(h)+36)=fn
fo=Fn13409(m,h,fk,bu,16)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
fq=0
*(*uint8)(unsafe.Add(a,_consts[211]))=uint8(fq)
fr=int32(*_u8(a,uint32(h)+4))
if fr&64!=0{goto x
}
fs= *_i32(a,uint32(h))
bv=fs-1
*_i32(a,uint32(h))=bv
if bv!=0{goto x
}
Fn11415(m,h)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
x:goto C
D:Fn13803(m,27997048)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
goto E
F:fx= *_i32(a,uint32(ae))
*_i32(a,uint32(ae))=fx+1
goto G
H:Fn13803(m,27997064)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
goto I
J:fB= *_i32(a,uint32(af))
*_i32(a,uint32(af))=fB+1
goto K
L:Fn13803(m,27997080)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
goto M
N:fF= *_i32(a,uint32(ag))
*_i32(a,uint32(ag))=fF+1
goto O
P:Fn13803(m,27997096)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
goto Q
R:fJ= *_i32(a,uint32(ah))
*_i32(a,uint32(ah))=fJ+1
goto S
T:Fn13803(m,27997112)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
goto U
V:fN= *_i32(a,uint32(ai))
*_i32(a,uint32(ai))=fN+1
goto W
X:Fn13803(m,27997128)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
goto Y
Z:fR= *_i32(a,uint32(aj))
*_i32(a,uint32(aj))=fR+1
goto aa
ab:Fn13803(m,27997144)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
goto ac
ad:Fn13803(m,27997160)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
goto ae
af:Fn13803(m,27997176)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
goto l
goto l
}
func Fn9980(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var H,c9,da,db,b,dc,i,I,dd,a9,ba,de,df,bb,dg,ag int32
var ah,dh,bc,di,e,bd,dj,be,bf,bg,bh,dk,dl,bi,bj,bk int32
var bl,dm,dn,bm,bn,bo,bp,do,dp,dq,bq,br,bs,bt,dr,ds int32
var dt,bu,bv,bw,bx,du,dv,by,D,f,dw,bz,dx,dy,bA,bB int32
var j,dz,dA,q,dB,r,bC,dC,bD,dD,bE,dE,bF,dF,dG,ai int32
var aj,dH,dI,bG,J,dJ,bH,bI,ak,al,dK,dL,dM,dN,dO,dP int32
var am,E,an,ao,ap,dQ,dR,aq,dS,dT,dU,dV,s,ar,as,dW int32
var dX,bJ,K,dY,bK,bL,at,au,dZ,d0,d1,d2,d3,d4,d5,av int32
var aw,d6,g,d7,d8,L,bM,d9,ea,t,eb,bN,ec,bO,bP,ed int32
var h,bQ,F,bR,ee,bS,bT,ef,eg,N,ax,ay,u,eh,az,aA int32
var O,ei,ej,ek,el,em,n,en,eo,k,ep,bU,eq,bV,er,es int32
var aB,aC,bW,et,eu,bX,P,ev,bY,bZ,aD,aE,ew,ex,b0,ey int32
var ez,v,aF,aG,eA,eB,b1,Q,eC,b2,b3,aH,aI,eD,eE,eF int32
var eG,b4,eH,b5,eI,R,aJ,aK,eJ,eK,b6,S,eL,b7,b8,aL int32
var aM,eM,eN,eO,eP,eQ,b9,eR,T,U,eS,eT,ca,eU,cb,cc int32
var cd,ce,eV,eW,eX,eY,eZ,cf,V,e0,e1,e2,e3,o,W,cg int32
var X,e4,aN,e5,ch,ci,e6,e7,cj,e8,e9,fa,aO,aP,ck,fb int32
var fc,cl,Y,fd,cm,cn,aQ,aR,fe,ff,co,fg,fh,c,fi,fj int32
var fk,w,d,aS,x,y,fl,cp,fm,fn,cq,cr,fo,fp,fq,z int32
var fr,cs,fs,ct,cu,ft,p,cv,Z,cw,fu,fv,cx,G,cy,fw int32
var fx,aT,aU,aa,fy,fz,fA,fB,A,fC,fD,l,fE,cz,fF,fG int32
var B,fH,aV,aW,fI,fJ,cA,ab,fK,cB,cC,aX,aY,fL,fM,fN int32
var fO,fP,fQ,cD,cE,cF,fR,C,fS,aZ,a0,fT,fU,cG,ac,fV int32
var cH,cI,a1,a2,fW,fX,fY,fZ,f0,f1,cJ,cK,f2,f3,f4,cL int32
var f5,ad,ae,f6,f7,cM,f8,cN,cO,cP,cQ,f9,ga,gb,gc,gd int32
var ge,gf,gg,cR,gh,gi,gj,cS,gk,gl,a3,gm,gn,cT,gp,cU int32
var cV,cW,cX,gq,gr,cY,cZ,gs,gt,c0,c1,gu,gv,a4,a5,c2 int32
var gw,gx,c3,af,gy,c4,c5,a6,a7,gz,gA,c6,gB,gC int32
var gD,gE,c7,a8,gF,gG,c8,gH,gI int64
var gJ float64
_,_,_,_,_,_,_,_,_,_,_,_,_=dj,dl,dn,dq,dt,dy,dP,d5,e3,fk,gp,gr,gt
H=0
c9=m.G0
da=m.G4
if c9-da<65536{goto F
}
db=m.G0
b=db-864
m.G0=b
dc= *_i32(a,uint32(l0))
if dc!=0{goto G
}
H:m.G0=b+864
return
F:base.Wasm_trap_unreachable()
for{}
G: *_i32(a,uint32(b)+836)=9844351
i=l3<<1
I=i-2
*_i32(a,uint32(b)+832)=I
Fn9948(m,l1,8605332,b+832)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
a9= *_i32(a,uint32(l0))
ba=int32(*_u8(a,uint32(a9)+8))
if l4!=0{goto I
}
J:if ba&255==12{goto K
}
ag=l0
ah=ba
L:if ah&255==10{goto M
}
e=ag
bd=ah
N:switch bd&255{case 0:goto O
case 1:goto P
case 2:goto Q
case 3:goto R
case 4:goto S
case 5:goto T
case 6:goto U
case 7:goto V
case 8:goto W
case 9:goto X
default:}
gt=base.B2i32(l2==1)
if l2==1{goto Y
}
c0=9844351
Z: *_i32(a,uint32(b)+4)=c0
if l2==1{goto aa
}
c1=9844351
ab: *_i32(a,uint32(b))=c1
Fn9948(m,l1,8607204,b)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
b:gv=10
a4= *_i32(a,uint32(l1)+4)
if a4==0{goto d
}
a5= *_i32(a,uint32(l1))
if a5==0{goto d
}
c2=1
if uint32(a4-c2)<uint32(a5+c2){goto d
}
gw= *_i32(a,uint32(l1)+8)
a6=gw
a7=a5
p: *_u8(a,uint32(a6+a7))=uint8(gv)
gz= *_i32(a,uint32(l1)+8)
gA= *_i32(a,uint32(l1))
c6=1
gB=0
*_u8(a,uint32(gz+gA+c6))=uint8(gB)
gC= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=gC+c6
goto H
a:return
I:Fn9971(m,l1,a9,0)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto J
K:df= *_i32(a,uint32(l0))
bb= *_i32(a,uint32(df))
*_i32(a,uint32(b)+848)=bb
dg=int32(*_u8(a,uint32(bb)+8))
ag=b+848
ah=dg
goto L
M:dh= *_i32(a,uint32(ag))
bc= *_i32(a,uint32(dh))
*_i32(a,uint32(b)+848)=bc+8
di=int32(*_u8(a,uint32(bc)+16))
e=b+848
bd=di
goto N
O:gr=base.B2i32(l2==1)
if l2==1{goto ac
}
cY=9844351
ad: *_i32(a,uint32(b)+820)=cY
if l2==1{goto ae
}
cZ=9844351
af: *_i32(a,uint32(b)+816)=cZ
Fn9948(m,l1,8610289,b+816)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
goto b
X:gi= *_i32(a,uint32(e))
gj= *_i32(a,uint32(gi))
gH=int64(*_i32(a,uint32(gj)+16))
cS=Fn13327(m,28094152,gH)
a=m.M
if cS==0{goto ag
}
gk= *_i32(a,uint32(cS))
gl= *_i32(a,uint32(gk)+8)
a3=gl
ah:gm= *_i32(a,uint32(e))
gn= *_i32(a,uint32(gm))
gI= *_i64(a,uint32(gn)+8)
if a3!=0{goto ai
}
cT=8707961
aj: *_i32(a,uint32(b+812))=cT
gp=base.B2i32(l2==1)
if l2==1{goto ak
}
cU=9844351
al: *_i32(a,uint32(b+808))=cU
*_i64(a,uint32(b+800))=gI
if l2==1{goto am
}
cV=9844351
an: *_i32(a,uint32(b)+792)=cV
if l2==1{goto ao
}
cW=9844351
ap: *_i32(a,uint32(b)+788)=cW
if l2==1{goto aq
}
cX=9844351
ar: *_i32(a,uint32(b)+784)=cX
Fn9948(m,l1,9521394,b+784)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
goto b
W:eZ= *_i32(a,uint32(e))
cf= *_i32(a,uint32(eZ))
V= *_i32(a,uint32(cf)+16)
e0=int32(*_u8(a,uint32(V)+19))
if e0&16!=0{goto as
}
c=Fn9962(m,e,1)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
if c!=0{goto at
}
au:fk=base.B2i32(l2==1)
if l2==1{goto av
}
w=9844351
aw:if l2==1{goto ax
}
d=9844351
ay:if l2==1{goto az
}
aS=9844351
aA:if l2==1{goto aB
}
x=9844351
aC:if l2==1{goto aD
}
y=9844351
aE:fl= *_i32(a,uint32(e))
cp= *_i32(a,uint32(fl))
fm= *_i32(a,uint32(cp)+16)
fn= *_i32(a,uint32(fm)+4)
cq=fn+20
cr= *_i32(a,uint32(cp)+8)
if c!=0{goto aF
}
*_i32(a,uint32(b+416))=d
*_i32(a,uint32(b+412))=0
*_i32(a,uint32(b+408))=w
*_i32(a,uint32(b+404))=cr
*_i32(a,uint32(b+400))=d
*_i32(a,uint32(b)+396)=cq
*_i32(a,uint32(b)+392)=aS
*_i32(a,uint32(b)+388)=x
*_i32(a,uint32(b)+384)=y
Fn9948(m,l1,9720917,b+384)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
*_i32(a,uint32(b)+372)=9844351
*_i32(a,uint32(b)+368)=I
Fn9948(m,l1,8390009,b+368)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
goto b
V:d5=base.B2i32(l2==1)
if l2==1{goto aG
}
av=9844351
aH:if l2==1{goto aI
}
aw=9844351
aJ:d6= *_i32(a,uint32(e))
g= *_i32(a,uint32(d6))
d7=int32(*_u8(a,uint32(g)+4))
if int32(uint32(d7&32)>>5)==0{goto aK
}
*_i32(a,uint32(b)+244)=av
*_i32(a,uint32(b)+240)=aw
Fn9948(m,l1,8605378,b+240)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
goto b
U:dv= *_i32(a,uint32(e))
by= *_i32(a,uint32(dv))
D= *_i32(a,uint32(by)+16)
f=Fn11462(m,(D+28)&-8)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
*_i32(a,uint32(f)+16)=D
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
bz=f+20
if D!=0{goto aL
}
aM:dx=0
*_u8(a,uint32(bz+D))=uint8(dx)
dy=base.B2i32(l2==1)
if l2==1{goto aN
}
bA=23640007
aO:if l2==1{goto aP
}
bB=1
aQ:j=Fn9327(m,f,bA,bB)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
dA= *_i32(a,uint32(j)+16)
q=Fn11472(m,j+20,dA)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
r= *_i32(a,uint32(j)+16)
bC= *_i32(a,uint32(j)+4)
if bC&64!=0{goto e
}
dC= *_i32(a,uint32(j))
bD=dC-1
*_i32(a,uint32(j))=bD
if bD!=0{goto e
}
if bC&128!=0{goto aR
}
Fn11415(m,j)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
e:bE= *_i32(a,uint32(f)+4)
if bE&64!=0{goto f
}
dE= *_i32(a,uint32(f))
bF=dE-1
*_i32(a,uint32(f))=bF
if bF!=0{goto f
}
if bE&128!=0{goto aS
}
Fn11415(m,f)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
f:dG= *_i32(a,uint32(l5)+32)
if dG!=0{goto aT
}
dP=base.B2i32(l2==1)
if l2==1{goto aU
}
am=9844351
aV:if l2==1{goto aW
}
E=9844351
aX:if l2==1{goto aY
}
an=9844351
aZ:if l2==1{goto a0
}
ao=9844351
a1:if l2==1{goto a2
}
ap=9844351
a3:dQ= *_i32(a,uint32(e))
dR= *_i32(a,uint32(dQ))
aq= *_i32(a,uint32(dR)+16)
dS= *_i32(a,uint32(l5)+4)
if uint32(aq)<=uint32(dS){goto a4
}
*_i32(a,uint32(b+196))=am
*_i32(a,uint32(b+192))=E
*_i32(a,uint32(b)+188)=aq
*_i32(a,uint32(b)+184)=an
*_i32(a,uint32(b)+180)=ao
*_i32(a,uint32(b)+176)=ap
Fn9948(m,l1,8611077,b+176)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
s= *_i32(a,uint32(l5)+4)
ar= *_i32(a,uint32(l1)+4)
if ar==0{goto g
}
as= *_i32(a,uint32(l1))
if as==0{goto g
}
if uint32(ar-1)<uint32(s+as){goto g
}
dW= *_i32(a,uint32(l1)+8)
at=dW
au=as
q:if s!=0{goto a5
}
a6:dZ= *_i32(a,uint32(l1)+8)
d0= *_i32(a,uint32(l1))
d1=0
*_u8(a,uint32(dZ+d0+s))=uint8(d1)
d2= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=d2+s
*_i32(a,uint32(b)+160)=E
Fn9948(m,l1,9490596,b+160)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
Fn11415(m,q)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto b
T:ds= *_i32(a,uint32(e))
gJ= *_f64(a,uint32(ds))
*_f64(a,uint32(b+144))=gJ
dt=base.B2i32(l2==1)
if l2==1{goto a7
}
bu=9844351
a8: *_i32(a,uint32(b+152))=bu
if l2==1{goto a9
}
bv=9844351
ba: *_i32(a,uint32(b)+128)=bv
if l2==1{goto bb
}
bw=9844351
bc: *_i32(a,uint32(b)+132)=bw
if l2==1{goto bd
}
bx=9844351
be: *_i32(a,uint32(b)+136)=bx
gE= *(*int64)(unsafe.Add(a,_consts[217]))
*_u32(a,uint32(b)+140)=uint32(gE)
Fn9948(m,l1,9519635,b+128)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
goto b
S:dp= *_i32(a,uint32(e))
gD= *_i64(a,uint32(dp))
dq=base.B2i32(l2==1)
if l2==1{goto bf
}
bq=9844351
bg: *_i32(a,uint32(b+120))=bq
*_i64(a,uint32(b+112))=gD
if l2==1{goto bh
}
br=9844351
bi: *_i32(a,uint32(b)+104)=br
if l2==1{goto bj
}
bs=9844351
bk: *_i32(a,uint32(b)+100)=bs
if l2==1{goto bl
}
bt=9844351
bm: *_i32(a,uint32(b)+96)=bt
Fn9948(m,l1,9519597,b+96)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
goto b
P:dn=base.B2i32(l2==1)
if l2==1{goto bn
}
bm=9844351
bo: *_i32(a,uint32(b)+92)=bm
if l2==1{goto bp
}
bn=9844351
bq: *_i32(a,uint32(b)+88)=bn
if l2==1{goto br
}
bo=9844351
bs: *_i32(a,uint32(b)+84)=bo
if l2==1{goto bt
}
bp=9844351
bu: *_i32(a,uint32(b)+80)=bp
Fn9948(m,l1,8606170,b+80)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto b
Q:dl=base.B2i32(l2==1)
if l2==1{goto bv
}
bi=9844351
bw: *_i32(a,uint32(b- -64))=bi
*_i32(a,uint32(b)+60)=8905609
if l2==1{goto bx
}
bj=9844351
by: *_i32(a,uint32(b)+56)=bj
if l2==1{goto bz
}
bk=9844351
bA: *_i32(a,uint32(b)+52)=bk
if l2==1{goto bB
}
bl=9844351
bC: *_i32(a,uint32(b)+48)=bl
Fn9948(m,l1,9519549,b+48)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
goto b
R:dj=base.B2i32(l2==1)
if l2==1{goto bD
}
be=9844351
bE: *_i32(a,uint32(b+32))=be
*_i32(a,uint32(b)+28)=8879606
if l2==1{goto bF
}
bf=9844351
bG: *_i32(a,uint32(b)+24)=bf
if l2==1{goto bH
}
bg=9844351
bI: *_i32(a,uint32(b)+20)=bg
if l2==1{goto bJ
}
bh=9844351
bK: *_i32(a,uint32(b)+16)=bh
Fn9948(m,l1,9519549,b+16)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
goto b
bD:be=8784183
goto bE
bF:bf=8783794
goto bG
bH:bg=8783828
goto bI
bJ:bh=8783834
goto bK
bv:bi=8784183
goto bw
bx:bj=8783794
goto by
bz:bk=8783828
goto bA
bB:bl=8783834
goto bC
bn:bm=8783828
goto bo
bp:bn=8784183
goto bq
br:bo=8783800
goto bs
bt:bp=8783834
goto bu
bf:bq=8784183
goto bg
bh:br=8783822
goto bi
bj:bs=8783828
goto bk
bl:bt=8783834
goto bm
a7:bu=8784183
goto a8
a9:bv=8783834
goto ba
bb:bw=8783828
goto bc
bd:bx=8783816
goto be
aL:base.MemoryCopy(m,bz,by+20,D)
goto aM
aN:bA=23640000
goto aO
aP:bB=7
goto aQ
aR:Fn38023(m,j)
a=m.M
goto e
aS:Fn38023(m,f)
a=m.M
goto f
aT:ai= *_i32(a,uint32(l1)+4)
if ai==0{goto h
}
aj= *_i32(a,uint32(l1))
if aj==0{goto h
}
if uint32(ai-1)<uint32(r+aj){goto h
}
dH= *_i32(a,uint32(l1)+8)
ak=dH
al=aj
r:if r!=0{goto bL
}
bM:dK= *_i32(a,uint32(l1)+8)
dL= *_i32(a,uint32(l1))
dM=0
*_u8(a,uint32(dK+dL+r))=uint8(dM)
dN= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=dN+r
Fn11415(m,q)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto b
h:dI= *_i32(a,uint32(l1)+8)
bG=r+1024
J=Fn38025(m,dI,ai+bG)
a=m.M
*_i32(a,uint32(l1)+8)=J
dJ= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=dJ+bG
bH= *_i32(a,uint32(l1))
if bH!=0{ak=J
al=bH
goto r
}
bI=0
*_u8(a,uint32(J))=uint8(bI)
ak=J
al=bI
goto r
bL:base.MemoryCopy(m,ak+al,q,r)
goto bM
aU:am=8783839
goto aV
aW:E=8784183
goto aX
aY:an=8783822
goto aZ
a0:ao=8783828
goto a1
a2:ap=8783834
goto a3
a4: *_i32(a,uint32(b+236))=E
*_i32(a,uint32(b+232))=q
*_i32(a,uint32(b+228))=am
*_i32(a,uint32(b+224))=E
*_i32(a,uint32(b)+220)=aq
*_i32(a,uint32(b)+216)=an
*_i32(a,uint32(b)+212)=ao
*_i32(a,uint32(b)+208)=ap
Fn9948(m,l1,9584475,b+208)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
Fn11415(m,q)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
goto b
g:dX= *_i32(a,uint32(l1)+8)
bJ=s+1024
K=Fn38025(m,dX,ar+bJ)
a=m.M
*_i32(a,uint32(l1)+8)=K
dY= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=dY+bJ
bK= *_i32(a,uint32(l1))
if bK!=0{at=K
au=bK
goto q
}
bL=0
*_u8(a,uint32(K))=uint8(bL)
at=K
au=bL
goto q
a5:base.MemoryCopy(m,at+au,q,s)
goto a6
aG:av=8783828
goto aH
aI:aw=8783834
goto aJ
aK:d8= *_i32(a,uint32(g)+24)
if l2==1{goto bN
}
L=9844351
bO: *_i32(a,uint32(b+352))=L
*_i32(a,uint32(b)+348)=d8
*_i32(a,uint32(b)+340)=av
*_i32(a,uint32(b)+336)=aw
if l2==1{goto bP
}
bM=9844351
bQ: *_i32(a,uint32(b)+344)=bM
Fn9948(m,l1,9720896,b+336)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
ea= *_i32(a,uint32(l5)+8)
if l3<=ea{goto bR
}
eV= *_i32(a,uint32(g)+24)
if eV==0{goto s
}
*_i32(a,uint32(b)+276)=9844351
*_i32(a,uint32(b)+272)=i
Fn9948(m,l1,9818875,b+272)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
s: *_i32(a,uint32(b)+260)=9844351
*_i32(a,uint32(b)+256)=I
Fn9948(m,l1,8390009,b+256)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
goto b
bN:L=8784183
goto bO
bP:bM=8783822
goto bQ
bR:t=l3<<4
eb= *_i32(a,uint32(l5)+28)
bN=t+eb
*_i64(a,uint32(bN)+4)=0
ec= *_i32(a,uint32(l5))
*_i32(a,uint32(bN)+12)=ec
bO= *_i32(a,uint32(g)+4)
if bO&96==0{goto bS
}
bT:bP= *_i32(a,uint32(g)+20)
if bP!=0{goto bU
}
bV:ce= *_i32(a,uint32(g)+4)
if ce&96==32{goto bW
}
bX:goto s
bS: *_i32(a,uint32(g)+4)=bO|32
goto bT
bU:ed= *_i32(a,uint32(g)+16)
h=ed
bQ=bP
F=H
bR=H
bY:ee=int32(*_u8(a,uint32(g)+8))
if ee&4!=0{goto bZ
}
bS=h+32
bT= *_i32(a,uint32(h)+24)
c7= *_i64(a,uint32(h)+16)
ef=int32(*_u8(a,uint32(h)+8))
if ef!=12{N=h
ax=bS
a8=c7
ay=F
u=bT
goto t
}
eg= *_i32(a,uint32(h))
N=eg
ax=bS
a8=c7
ay=F
u=bT
t:eh=int32(*_u8(a,uint32(N)+8))
if eh!=0{goto b0
}
b1:cd=bQ-1
if cd!=0{h=ax
bQ=cd
F=ay
bR=u
goto bY
}
goto bV
bZ:N=h
ax=h+16
a8=base.I64_extend_i32_u(F)
ay=F+1
u=bR
goto t
b0: *_i32(a,uint32(b)+860)=N
az= *_i32(a,uint32(l5)+28)
aA=az+t
O= *_i32(a,uint32(aA)+4)
ei= *_i32(a,uint32(aA)+8)
if O<ei{T=O
U=az
goto u
}
ej= *_i32(a,uint32(aA)+12)
if ej<=O{T=O
U=az
goto u
}
*_i32(a,uint32(b)+324)=9844351
*_i32(a,uint32(b)+320)=i
Fn9948(m,l1,8605332,b+320)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
if u==0{goto b2
}
em= *_i32(a,uint32(u)+16)
n=Fn9310(m,u+20,em,9582284,9575773,2)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
eo= *_i32(a,uint32(n)+16)
k=Fn9310(m,n+20,eo,23640007,9427227,2)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
bU= *_i32(a,uint32(n)+4)
if bU&64!=0{goto i
}
eq= *_i32(a,uint32(n))
bV=eq-1
*_i32(a,uint32(n))=bV
if bV!=0{goto i
}
if bU&128!=0{goto b3
}
Fn11415(m,n)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
i:es=39
aB= *_i32(a,uint32(l1)+4)
if aB==0{goto j
}
aC= *_i32(a,uint32(l1))
if aC==0{goto j
}
bW=1
if uint32(aB-bW)<uint32(aC+bW){goto j
}
et= *_i32(a,uint32(l1)+8)
aD=et
aE=aC
v: *_u8(a,uint32(aD+aE))=uint8(es)
ew= *_i32(a,uint32(l1)+8)
ex= *_i32(a,uint32(l1))
b0=1
ey=0
*_u8(a,uint32(ew+ex+b0))=uint8(ey)
ez= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ez+b0
if k==0{goto c
}
v= *_i32(a,uint32(k)+16)
aF= *_i32(a,uint32(l1)+4)
if aF==0{goto k
}
aG= *_i32(a,uint32(l1))
if aG==0{goto k
}
if uint32(aF-1)<uint32(v+aG){goto k
}
eA= *_i32(a,uint32(l1)+8)
aH=eA
aI=aG
w:if v!=0{goto b4
}
b5:eD= *_i32(a,uint32(l1)+8)
eE= *_i32(a,uint32(l1))
eF=0
*_u8(a,uint32(eD+eE+v))=uint8(eF)
eG= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=eG+v
b4= *_i32(a,uint32(k)+4)
if b4&64!=0{goto c
}
eH= *_i32(a,uint32(k))
b5=eH-1
*_i32(a,uint32(k))=b5
if b5!=0{goto c
}
if b4&128!=0{goto b6
}
Fn11415(m,k)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
c:R=5
aJ= *_i32(a,uint32(l1)+4)
if aJ==0{goto l
}
aK= *_i32(a,uint32(l1))
if aK==0{goto l
}
if uint32(aJ-1)<uint32(R+aK){goto l
}
eJ= *_i32(a,uint32(l1)+8)
aL=eJ
aM=aK
x:base.MemoryCopy(m,aL+aM,int32(9790136),R)
eM= *_i32(a,uint32(l1)+8)
eN= *_i32(a,uint32(l1))
eO=0
*_u8(a,uint32(eM+eN+R))=uint8(eO)
eP= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=eP+R
b7:Fn9980(m,b+860,l1,l2,l3+1,l4,l5)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
b9= *_i32(a,uint32(l5)+28)
eR= *_i32(a,uint32(b9+t)+4)
T=eR
U=b9
u:eS= *_i32(a,uint32(U+t)+12)
if eS==T{goto b8
}
cb=T
cc=U
b9: *_i32(a,uint32(cc+t)+4)=cb+1
goto b1
b2: *_i32(a,uint32(b)+316)=L
*_i32(a,uint32(b)+312)=L
*_i64(a,uint32(b)+304)=a8
Fn9948(m,l1,9732978,b+304)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
goto b7
b3:Fn38023(m,n)
a=m.M
goto i
j:eu= *_i32(a,uint32(l1)+8)
bX=1025
P=Fn38025(m,eu,aB+bX)
a=m.M
*_i32(a,uint32(l1)+8)=P
ev= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=ev+bX
bY= *_i32(a,uint32(l1))
if bY!=0{aD=P
aE=bY
goto v
}
bZ=0
*_u8(a,uint32(P))=uint8(bZ)
aD=P
aE=bZ
goto v
k:eB= *_i32(a,uint32(l1)+8)
b1=v+1024
Q=Fn38025(m,eB,aF+b1)
a=m.M
*_i32(a,uint32(l1)+8)=Q
eC= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=eC+b1
b2= *_i32(a,uint32(l1))
if b2!=0{aH=Q
aI=b2
goto w
}
b3=0
*_u8(a,uint32(Q))=uint8(b3)
aH=Q
aI=b3
goto w
b4:base.MemoryCopy(m,aH+aI,k+20,v)
goto b5
b6:Fn38023(m,k)
a=m.M
goto c
l:eK= *_i32(a,uint32(l1)+8)
b6=1029
S=Fn38025(m,eK,aJ+b6)
a=m.M
*_i32(a,uint32(l1)+8)=S
eL= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=eL+b6
b7= *_i32(a,uint32(l1))
if b7!=0{aL=S
aM=b7
goto x
}
b8=0
*_u8(a,uint32(S))=uint8(b8)
aL=S
aM=b8
goto x
b8: *_i32(a,uint32(b)+292)=9844351
*_i32(a,uint32(b)+288)=i
Fn9948(m,l1,9818950,b+288)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
ca= *_i32(a,uint32(l5)+28)
eU= *_i32(a,uint32(ca+t)+4)
cb=eU
cc=ca
goto b9
bW: *_i32(a,uint32(g)+4)=ce& -97
goto bX
as:e1= *_i32(a,uint32(V)+4)
e2= *_i32(a,uint32(cf)+32)
e3=base.B2i32(l2==1)
if l2==1{goto ca
}
o=9844351
cb: *_i32(a,uint32(b+780))=o
*_i32(a,uint32(b+776))=e2+20
if l2==1{goto cc
}
W=9844351
cd: *_i32(a,uint32(b+772))=W
*_i32(a,uint32(b+768))=o
*_i32(a,uint32(b)+764)=e1+20
*_i32(a,uint32(b)+760)=W
if l2==1{goto ce
}
cg=9844351
cf: *_i32(a,uint32(b)+756)=cg
if l2==1{goto cg
}
X=9844351
ch: *_i32(a,uint32(b)+752)=X
Fn9948(m,l1,8605929,b+752)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
aN= *_i32(a,uint32(V)+348)
if aN==0{goto y
}
e5= *_i32(a,uint32(e))
ch= *_i32(a,uint32(e5))
if aN==4{goto ci
}
cj=aN
cj:if cj!=6{goto y
}
e8= *_i32(a,uint32(ch)+48)
*_i32(a,uint32(b+708))=o
*_i32(a,uint32(b+704))=e8+20
*_i32(a,uint32(b)+700)=W
*_i32(a,uint32(b)+696)=o
*_i32(a,uint32(b)+692)=8850815
*_i32(a,uint32(b)+688)=X
Fn9948(m,l1,9522139,b+688)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
y:fa=59
aO= *_i32(a,uint32(l1)+4)
if aO==0{goto m
}
aP= *_i32(a,uint32(l1))
if aP==0{goto m
}
ck=1
if uint32(aO-ck)<uint32(aP+ck){goto m
}
fb= *_i32(a,uint32(l1)+8)
aQ=fb
aR=aP
z: *_u8(a,uint32(aQ+aR))=uint8(fa)
fe= *_i32(a,uint32(l1)+8)
ff= *_i32(a,uint32(l1))
co=1
fg=0
*_u8(a,uint32(fe+ff+co))=uint8(fg)
fh= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=fh+co
goto b
ca:o=8784183
goto cb
cc:W=8783839
goto cd
ce:cg=8783828
goto cf
cg:X=8783834
goto ch
ci:gF= *_i64(a,uint32(ch)+48)
*_i32(a,uint32(b+744))=o
*_i64(a,uint32(b+736))=gF
*_i32(a,uint32(b)+728)=o
*_i32(a,uint32(b)+724)=8482294
*_i32(a,uint32(b)+720)=X
if l2==1{goto ck
}
ci=9844351
cl: *_i32(a,uint32(b)+732)=ci
Fn9948(m,l1,9519615,b+720)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
e7= *_i32(a,uint32(V)+348)
cj=e7
goto cj
ck:ci=8783822
goto cl
m:fc= *_i32(a,uint32(l1)+8)
cl=1025
Y=Fn38025(m,fc,aO+cl)
a=m.M
*_i32(a,uint32(l1)+8)=Y
fd= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=fd+cl
cm= *_i32(a,uint32(l1))
if cm!=0{aQ=Y
aR=cm
goto z
}
cn=0
*_u8(a,uint32(Y))=uint8(cn)
aQ=Y
aR=cn
goto z
A:gf=int32(*_u8(a,uint32(c)+4))
if gf&64!=0{goto b
}
gg= *_i32(a,uint32(c))
cR=gg-1
*_i32(a,uint32(c))=cR
if cR!=0{goto b
}
Fn13315(m,c)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
goto b
cm: *_i32(a,uint32(b)+676)=9844351
*_i32(a,uint32(b)+672)=i
Fn9948(m,l1,9818875,b+672)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
goto A
at:fj=int32(*_u8(a,uint32(c)+4))
if int32(uint32(fj&32)>>5)!=0{goto cm
}
goto au
av:w=8783822
goto aw
ax:d=8784183
goto ay
az:aS=8783839
goto aA
aB:x=8783828
goto aC
aD:y=8783834
goto aE
aF:fo= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b+656))=d
*_i32(a,uint32(b+652))=fo
*_i32(a,uint32(b+648))=w
*_i32(a,uint32(b+644))=cr
*_i32(a,uint32(b+640))=d
*_i32(a,uint32(b)+636)=cq
*_i32(a,uint32(b)+632)=aS
*_i32(a,uint32(b)+628)=x
*_i32(a,uint32(b)+624)=y
Fn9948(m,l1,9720917,b+624)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
fq= *_i32(a,uint32(l5)+8)
if l3<=fq{goto cn
}
f9= *_i32(a,uint32(c)+24)
if f9==0{goto B
}
*_i32(a,uint32(b)+452)=9844351
*_i32(a,uint32(b)+448)=i
Fn9948(m,l1,9818875,b+448)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
B: *_i32(a,uint32(b)+436)=9844351
*_i32(a,uint32(b)+432)=I
Fn9948(m,l1,8390009,b+432)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
goto A
cn:z=l3<<4
fr= *_i32(a,uint32(l5)+28)
cs=z+fr
*_i64(a,uint32(cs)+4)=0
fs= *_i32(a,uint32(l5))
*_i32(a,uint32(cs)+12)=fs
ct= *_i32(a,uint32(c)+4)
if ct&96==0{goto co
}
cp:cu= *_i32(a,uint32(c)+20)
if cu!=0{goto cq
}
cr:cQ= *_i32(a,uint32(c)+4)
if cQ&96==32{goto cs
}
ct:goto B
co: *_i32(a,uint32(c)+4)=ct|32
goto cp
cq:ft= *_i32(a,uint32(c)+16)
p=ft
cv=cu
Z=H
cw=H
cu:fu=int32(*_u8(a,uint32(c)+8))
if fu&4!=0{goto cv
}
fv= *_i32(a,uint32(p)+24)
gG= *_i64(a,uint32(p)+16)
c8=gG
cx=Z
G=fv
cy=p+32
cw:fw=int32(*_u8(a,uint32(p)+8))
if fw!=0{goto cx
}
cy:cP=cv-1
if cP!=0{p=cy
cv=cP
Z=cx
cw=G
goto cu
}
goto cr
cv:c8=base.I64_extend_i32_u(Z)
cx=Z+1
G=cw
cy=p+16
goto cw
cx:fx= *_i32(a,uint32(e))
*_i32(a,uint32(b)+860)=p
aT= *_i32(a,uint32(l5)+28)
aU=aT+z
aa= *_i32(a,uint32(aU)+4)
fy= *_i32(a,uint32(aU)+8)
if aa<fy{ad=aT
ae=aa
goto C
}
fz= *_i32(a,uint32(aU)+12)
if fz<=aa{ad=aT
ae=aa
goto C
}
*_i32(a,uint32(b)+612)=9844351
*_i32(a,uint32(b)+608)=i
Fn9948(m,l1,8605332,b+608)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
if G!=0{goto cz
}
*_i32(a,uint32(b+508))=d
*_i32(a,uint32(b+504))=d
*_i64(a,uint32(b+496))=c8
*_i32(a,uint32(b)+492)=d
*_i32(a,uint32(b)+488)=x
*_i32(a,uint32(b)+484)=y
*_i32(a,uint32(b)+480)=w
Fn9948(m,l1,9732947,b+480)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
cA:Fn9980(m,b+860,l1,l2,l3+1,l4,l5)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
cL= *_i32(a,uint32(l5)+28)
f5= *_i32(a,uint32(cL+z)+4)
ad=cL
ae=f5
C:f6= *_i32(a,uint32(ad+z)+12)
if f6==ae{goto cB
}
cN=ad
cO=ae
cC: *_i32(a,uint32(cN+z)+4)=cO+1
goto cy
cz:fB= *_i32(a,uint32(b)+860)
A=Fn9968(m,fx,fB)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
fD= *_i32(a,uint32(G)+16)
l=Fn9969(m,G+20,fD+1,b+852,b+856)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
cz= *_i32(a,uint32(b)+852)
if A!=0{goto cD
}
*_i32(a,uint32(b+552))=d
cF=9844351
*_i32(a,uint32(b+548))=cF
*_i32(a,uint32(b+544))=cF
*_i32(a,uint32(b)+540)=x
*_i32(a,uint32(b)+536)=cz
*_i32(a,uint32(b)+532)=y
*_i32(a,uint32(b)+528)=w
Fn9948(m,l1,9582597,b+528)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
C= *_i32(a,uint32(l))
fS= *_i32(a,uint32(l)+8)
aZ= *_i32(a,uint32(l1)+4)
if aZ==0{goto n
}
a0= *_i32(a,uint32(l1))
if a0==0{goto n
}
if uint32(aZ-1)<uint32(a0+C){goto n
}
fT= *_i32(a,uint32(l1)+8)
a1=a0
a2=fT
D:if C!=0{goto cE
}
cF:fW= *_i32(a,uint32(l1)+8)
fX= *_i32(a,uint32(l1))
fY=0
*_u8(a,uint32(fW+fX+C))=uint8(fY)
fZ= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=fZ+C
*_i32(a,uint32(b)+516)=d
*_i32(a,uint32(b)+512)=d
Fn9948(m,l1,9732984,b+512)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
cG:f1= *_i32(a,uint32(l)+12)
cJ=f1-1
*_i32(a,uint32(l)+12)=cJ
if cJ==0{goto cH
}
cI:f2= *_i32(a,uint32(b)+856)
Fn38023(m,f2)
a=m.M
goto cA
cD:fF= *_i32(a,uint32(A)+8)
*_i32(a,uint32(b+600))=d
*_i32(a,uint32(b+596))=fF
*_i32(a,uint32(b+592))=9718121
*_i32(a,uint32(b)+588)=x
*_i32(a,uint32(b)+584)=cz
*_i32(a,uint32(b)+580)=y
*_i32(a,uint32(b)+576)=w
Fn9948(m,l1,9582597,b+576)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
B= *_i32(a,uint32(l))
fH= *_i32(a,uint32(l)+8)
aV= *_i32(a,uint32(l1)+4)
if aV==0{goto o
}
aW= *_i32(a,uint32(l1))
if aW==0{goto o
}
if uint32(aV-1)<uint32(aW+B){goto o
}
fI= *_i32(a,uint32(l1)+8)
aX=aW
aY=fI
E:if B!=0{goto cJ
}
cK:fL= *_i32(a,uint32(l1)+8)
fM= *_i32(a,uint32(l1))
fN=0
*_u8(a,uint32(fL+fM+B))=uint8(fN)
fO= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=fO+B
*_i32(a,uint32(b)+564)=d
*_i32(a,uint32(b)+560)=d
Fn9948(m,l1,9732984,b+560)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
fQ= *_i32(a,uint32(A)+12)
cD=fQ-1
*_i32(a,uint32(A)+12)=cD
if cD==0{goto cL
}
cM:goto cG
o:fJ= *_i32(a,uint32(l1)+8)
cA=B+1024
ab=Fn38025(m,fJ,aV+cA)
a=m.M
*_i32(a,uint32(l1)+8)=ab
fK= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=fK+cA
cB= *_i32(a,uint32(l1))
if cB!=0{aX=cB
aY=ab
goto E
}
cC=0
*_u8(a,uint32(ab))=uint8(cC)
aX=cC
aY=ab
goto E
cJ:base.MemoryCopy(m,aX+aY,fH,B)
goto cK
cL:cE= *_i32(a,uint32(A)+8)
if cE!=0{goto cN
}
cO:Fn38023(m,A)
a=m.M
goto cM
cN:Fn38023(m,cE)
a=m.M
goto cO
n:fU= *_i32(a,uint32(l1)+8)
cG=C+1024
ac=Fn38025(m,fU,aZ+cG)
a=m.M
*_i32(a,uint32(l1)+8)=ac
fV= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=fV+cG
cH= *_i32(a,uint32(l1))
if cH!=0{a1=cH
a2=ac
goto D
}
cI=0
*_u8(a,uint32(ac))=uint8(cI)
a1=cI
a2=ac
goto D
cE:base.MemoryCopy(m,a1+a2,fS,C)
goto cF
cH:cK= *_i32(a,uint32(l)+8)
if cK!=0{goto cP
}
cQ:Fn38023(m,l)
a=m.M
goto cI
cP:Fn38023(m,cK)
a=m.M
goto cQ
cB: *_i32(a,uint32(b)+468)=9844351
*_i32(a,uint32(b)+464)=i
Fn9948(m,l1,9818950,b+464)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
cM= *_i32(a,uint32(l5)+28)
f8= *_i32(a,uint32(cM+z)+4)
cN=cM
cO=f8
goto cC
cs: *_i32(a,uint32(c)+4)=cQ& -97
goto ct
ag:a3=0
goto ah
ai:cT=a3
goto aj
ak:cU=8784183
goto al
am:cV=8783788
goto an
ao:cW=8783828
goto ap
aq:cX=8783834
goto ar
ac:cY=8784183
goto ad
ae:cZ=8783800
goto af
Y:c0=8784183
goto Z
aa:c1=8783800
goto ab
d:gx= *_i32(a,uint32(l1)+8)
c3=1025
af=Fn38025(m,gx,a4+c3)
a=m.M
*_i32(a,uint32(l1)+8)=af
gy= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=gy+c3
c4= *_i32(a,uint32(l1))
if c4!=0{a6=af
a7=c4
goto p
}
c5=0
*_u8(a,uint32(af))=uint8(c5)
a6=af
a7=c5
goto p
}
func Fn14825(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var eT,q,b5,e,eU,af,w,o,b6,eV,eW,b7,a0,b8,b9,a1 int32
var ca,a2,x,eX,eY,cb,cc,cd,ce,a3,cf,a4,cg,ch,ci,ag int32
var f,cj,eZ,ck,e0,y,z,e1,cl,e2,cm,cn,co,cp,cq,r int32
var s,d,cr,e3,e4,e5,a5,cs,e6,e7,e8,ah,e9,A,ct,a6 int32
var fa,cu,fb,i,a7,a8,ai,cv,fc,a9,cw,ba,bb,fd,cx,cy int32
var fe,cz,bc,cA,cB,t,ff,fg,fh,cC,fi,cD,cE,cF,cG,fj int32
var bd,cH,fk,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,k,cS,fl int32
var b,fm,fn,fo,cT,cU,cV,aj,be,cW,cX,fp,fq,cY,fr,fs int32
var ft,fu,j,cZ,ak,c0,fv,al,fw,am,fx,fy,bf,fz,fA,bg int32
var c1,fB,bh,g,h,c,fC,fD,B,C,fE,D,c2,c3,c4,fF int32
var bi,fG,c5,c6,c7,u,c8,fH,fI,fJ,bj,c9,da,p,db,dc int32
var an,bk,fK,dd,de,E,ao,bl,fL,fM,bm,bn,df,dg,F,G int32
var bo,fN,fO,dh,di,dj,dk,bp,dl,dm,H,dn,ap,do,bq,fP int32
var fQ,v,br,fR,bs,dp,aq,fS,ar,fT,bt,fU,bu,dq,dr,ds int32
var I,dt,fV,l,fW,fX,du,dv,bv,as,fY,dw,dx,bw,dy,fZ int32
var dz,bx,dA,dB,at,f0,J,f1,f2,f3,dC,by,dD,dE,au,f4 int32
var K,f5,f6,f7,dF,bz,dG,dH,av,f8,L,f9,ga,gb,dI,bA int32
var dJ,dK,aw,gc,N,gd,ge,gf,bB,bC,dL,dM,ax,gg,O,gh int32
var gi,gj,dN,bD,dO,dP,ay,gk,P,gl,gm,gn,bE,gp,gq,dQ int32
var bF,bG,bH,dR,bI,dS,az,dT,aA,dU,dV,gr,Q,gs,gt,gu int32
var R,aB,gv,gw,bJ,bK,dW,dX,dY,aC,dZ,d0,gx,S,gy,gz int32
var gA,T,bL,bM,d1,bN,d2,aD,d3,aE,d4,d5,gB,U,gC,gD int32
var gE,aF,aG,d6,d7,aH,gF,gG,d8,bO,d9,bP,ea,aI,eb,aJ int32
var ec,ed,gH,V,gI,gJ,gK,aK,aL,aM,bQ,ee,ef,aN,eg,eh int32
var gL,W,gM,gN,gO,bR,ei,bS,ej,ek,aO,el,em,en,gP,X int32
var gQ,gR,gS,bT,aP,bU,eo,ep,aQ,eq,aR,er,gT,Y,gU,gV int32
var gW,Z,aS,gX,gY,gZ,bV,bW,es,et,eu,aT,g0,aa,g1,g2 int32
var g3,aU,g4,bX,ev,bY,ew,ex,aV,g5,ab,g6,g7,g8,ey,ez int32
var bZ,eA,eB,aW,g9,ac,ha,hb,hc,eC,b0,b1,eD,eE,aX,hd int32
var ad,he,hf,hg,aY,n int32
var hh,eF,eG,hi,hj,hk,hl,hm,hn,ho,hp,hq,eH,eI,ae,b2 int64
var hr,hs,ht,eJ,eK,hu,b3,eL,eM,aZ,eN,eO,eP,b4,eQ,eR int64
var hv,hw,hx,eS int64
_,_=fa,fj
eT=m.G0
q=eT-32
m.G0=q
b5=1
*_i32(a,uint32(l0)+756)=b5
base.MemoryCopy(m,l0+188,l1,int32(180))
e=l0+272
eU= *_i32(a,uint32(l0)+272)
if eU==b5{goto I
}
J:ch= *_i32(a,uint32(l0)+324)
hh=int64(*_u32(a,uint32(l0)+192))
eF=int64(1)<<(uint(hh)%64)
if uint64(eF)<uint64(l2){goto K
}
eG=l2
L:ci=base.I32_wrap_i64(eG)
if ci!=0{goto M
}
ag=1
N:if uint32(ch)<uint32(ag){goto O
}
f=ag
P:cj=3
eZ= *_i32(a,uint32(l0)+360)
if eZ!=0{goto Q
}
ck=4
R:e0= *_i32(a,uint32(l0)+208)
if e0==3{goto S
}
y=ck
T:z=base.I32_div_u_s(f,y)
if l5!=0{goto U
}
r=0
s=0
V:d=l0+192
hi= *_i64(a,uint32(e)+16)
*_i64(a,uint32(q)+24)=hi
hj= *_i64(a,uint32(e)+8)
*_i64(a,uint32(q)+16)=hj
hk= *_i64(a,uint32(e))
*_i64(a,uint32(q)+8)=hk
cr=q+8
e3= *_i32(a,uint32(cr))
if e3==1{goto W
}
a5=0
X:cs=1
if 2197815295<uint32(l3){ah=cs
goto k
}
e6= *_i32(a,uint32(l0)+2160)
e7= *_i32(a,uint32(l0)+2164)
if 2080374784<uint32(e6-e7){ah=cs
goto k
}
e8= *_i32(a,uint32(l0)+760)
ah=base.B2i32(e8==0)
k:e9= *_i32(a,uint32(l0)+736)
A=0
ct= *_i32(a,uint32(l0)+328)
a6= *_i32(a,uint32(l0)+360)
fa=base.B2i32(a6!=A)
cu= *_i32(a,uint32(l0)+324)
fb=m.G0
i=fb-48
m.G0=i
a7= *_i32(a,uint32(d)+16)
a8= *_i32(a,uint32(d))
ai= *_i32(a,uint32(d)+24)
if ai==1{a9=A
goto l
}
if ct==1{goto Y
}
Z:fc= *_i32(a,uint32(d)+4)
a9=int32(4)<<(uint(fc)%32)
l:cw= *_i32(a,uint32(d)+8)
hl= *_i64(a,uint32(e)+16)
*_i64(a,uint32(i)+40)=hl
hm= *_i64(a,uint32(e)+8)
*_i64(a,uint32(i)+32)=hm
hn= *_i64(a,uint32(e))
*_i64(a,uint32(i)+24)=hn
ba=i+24
bb= *_i32(a,uint32(ba)+4)
fd= *_i32(a,uint32(ba)+8)
cx=bb-fd
if uint32(cx)<=uint32(bb){goto aa
}
cy=0
ab:fe= *_i32(a,uint32(ba))
if fe==1{goto ac
}
cz=0
ad:ho= *_i64(a,uint32(e)+16)
*_i64(a,uint32(i)+16)=ho
hp= *_i64(a,uint32(e)+8)
*_i64(a,uint32(i)+8)=hp
hq= *_i64(a,uint32(e))
*_i64(a,uint32(i))=hq
if cu!=0{goto ae
}
bc=131072
af:eH=int64(1)<<(uint(base.I64_extend_i32_u(a8))%64)
if uint64(eH)<uint64(l2){goto ag
}
eI=l2
ah:cA=base.I32_wrap_i64(eI)
if uint32(bc)<uint32(cA){goto ai
}
cB=cA
aj:if l2==0{goto ak
}
t=cB
al:ff= *_i32(a,uint32(i))
if ff==1{goto am
}
cC=0
an:fi= *_i32(a,uint32(e))
m.G0=i+48
if e9!=A{goto ao
}
cD=18112
ap:if uint32(ai)<7{goto aq
}
cE=149376
ar:cF=17
if uint32(cF)<=uint32(a8){goto as
}
cG=a8
at:fj=base.B2i32(a7==3)
if a7==3{goto au
}
bd=0
av:if bd!=0{goto aw
}
cH=0
ax:fk=base.I32_div_u_s(t,int32(3))
if a6!=A{goto ay
}
cI=0
az:cJ=3
if a7==3{goto aA
}
cK=4
aB:if a6!=A{goto aC
}
cL=cK
aD:cM=base.I32_div_u_s(t,cL)
cN=3
cO= -64
if 4294967293<=uint32(ai-6){goto aE
}
cP=0
aF:if ct==1{goto aG
}
cQ=0
aH:if fi==1{goto aI
}
cR=0
aJ:k=cz+int32(int64(r+cD+s+cE+cH+t+cI+a9+cM*cN)+int64(int32(4)<<(uint(cw)%32)))+(cM<<(uint(cN)%32)+56)&cO+cQ+cR+32
if 4294967176<uint32(k){goto aK
}
cS= *_i32(a,uint32(l0)+736)
if cS==0{goto aL
}
aM:b=l0+556
fm= *_i32(a,uint32(l0)+576)
fn= *_i32(a,uint32(l0)+568)
if uint32(k*3)<=uint32(fm-fn){goto aN
}
cT=0
aO:cU=0
cV= *_i32(a,uint32(l0)+560)
aj= *_i32(a,uint32(l0)+556)
if base.B2i32(cT==cU)&base.B2i32(uint32(k)<=uint32(cV-aj))==cU{goto aP
}
fz=0
*_u8(a,uint32(l0)+584)=uint8(fz)
*_i32(a,uint32(l0)+576)=cV& -64
fA= *_i32(a,uint32(l0)+564)
*_i32(a,uint32(l0)+568)=fA
bg=l0+592
c1=l0+584
fB= *_i32(a,uint32(l0)+592)
if uint32(fB)<2{bh=ah
g=bg
h=c1
goto m
}
*_i32(a,uint32(bg))=1
bh=ah
g=bg
h=c1
m:c=l0+2160
b2=0
*_i64(a,uint32(l0)+616)=b2
*_i64(a,uint32(l0)+624)=b2
fC= *_i32(a,uint32(d)+24)
*_i32(a,uint32(l0)+2368)=fC
hr= *_i64(a,uint32(d)+16)
*_i64(a,uint32(l0)+2360)=hr
hs= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l0)+2352)=hs
ht= *_i64(a,uint32(d))
*_i64(a,uint32(l0)+2344)=ht
eJ=l2+1
*_i64(a,uint32(l0)+608)=eJ
fD= *_i32(a,uint32(l0)+348)
*_i32(a,uint32(l0)+2376)=base.B2i32(fD==1)
if eJ==b2{goto aQ
}
aR: *_i32(a,uint32(l0)+600)=f
B=l0+632
base.MemoryFill(m,B,int32(0),int32(88))
*_i64(a,uint32(B)+32)=7046029288634856825
*_i64(a,uint32(B)+24)=0
*_i64(a,uint32(B)+16)= -4417276706812531889
*_i64(a,uint32(B)+8)=6983438078262162902
eK=0
*_i64(a,uint32(l0)+548)=eK
*_i32(a,uint32(l0))=1
C= *_i32(a,uint32(l0)+2152)
fE= *(*int32)(unsafe.Add(a,_consts[218]))
*_i32(a,uint32(C)+uint32(_consts[219]))=fE
hu= *(*int64)(unsafe.Add(a,_consts[220]))
*_i64(a,uint32(C)+uint32(_consts[221]))=hu
D=0
*_i32(a,uint32(C)+uint32(_consts[222]))=D
*_i64(a,uint32(C)+uint32(_consts[223]))=eK
*_i32(a,uint32(C)+1028)=D
c2= *_i32(a,uint32(l0)+328)
c3= *_i32(a,uint32(d)+24)
if c3==1{bi=D
goto n
}
if c2!=1{goto aS
}
c4=3
if uint32(c3-c4)<uint32(c4){bi=D
goto n
}
aS:fF= *_i32(a,uint32(d)+4)
bi=int32(4)<<(uint(fF)%32)
n:fG= *_i32(a,uint32(d)+16)
if fG!=3{u=D
goto aT
}
c5=17
c6= *_i32(a,uint32(d))
if uint32(c5)<=uint32(c6){goto aU
}
c7=c6
aV:u=c7
aT:c8= *_i32(a,uint32(d)+8)
if bh==0{goto aW
}
*_i32(a,uint32(c)+20)=0
bj=9718121
*_i32(a,uint32(c)+8)=bj
*_i32(a,uint32(c)+4)=bj
c9= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+16)=c9
da=9718123
*_i32(a,uint32(c))=da
p=c9
db=bj
dc=da
aX:an=0
*_i32(a,uint32(c)+220)=an
*_i32(a,uint32(c)+32)=u
*_i32(a,uint32(c)+180)=an
*_i32(a,uint32(c)+140)=an
*_i32(a,uint32(c)+24)=an
*_i32(a,uint32(b)+12)=p
bk=dc-db
*_i32(a,uint32(c)+16)=bk
*_i32(a,uint32(c)+28)=bk
*_i32(a,uint32(c)+12)=bk
fK= *_i32(a,uint32(b)+36)
if fK!=0{goto aY
}
*_i32(a,uint32(b)+16)=p
dd= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+24)=dd& -64
de=(0-p)&63
E=p+de
if uint32(dd)<uint32(E){goto aZ
}
*_i32(a,uint32(b)+12)=E
*_i32(a,uint32(b)+8)=E
if de!=0{goto a0
}
a1: *_i32(a,uint32(b)+36)=1
ao=E
a2:bl=int32(int64(ao)+int64(int32(4)<<(uint(c8)%32)))
fL= *_i32(a,uint32(b)+20)
if uint32(fL)<uint32(bl){goto a3
}
*_i32(a,uint32(b)+12)=bl
*_i32(a,uint32(c)+92)=ao
G=bl
o:bo=G+bi
fN= *_i32(a,uint32(b)+20)
if uint32(fN)<uint32(bo){goto a4
}
*_i32(a,uint32(b)+12)=bo
dh=bo
di=G
a5: *_i32(a,uint32(c)+100)=di
if u!=0{goto a6
}
dj=0
a7:ap=dh
do=dj
a8:bq=do+ap
fP= *_i32(a,uint32(b)+20)
if uint32(fP)<uint32(bq){goto a9
}
*_i32(a,uint32(b)+12)=bq
v=bq
br=ap
p: *_i32(a,uint32(c)+96)=br
fR=int32(*_u8(a,uint32(b)+28))
if fR!=0{goto ba
}
if l4!=0{ar=v
goto b
}
bs= *_i32(a,uint32(b)+16)
if uint32(v)<=uint32(bs){ar=v
goto b
}
dp=v-bs
if dp!=0{goto bb
}
bc:aq= *_i32(a,uint32(b)+12)
fS= *_i32(a,uint32(b)+16)
if uint32(aq)<=uint32(fS){ar=aq
goto b
}
*_i32(a,uint32(b)+16)=aq
ar=aq
b:if c2!=1{goto q
}
fT= *_i32(a,uint32(d)+24)
if uint32(fT-6)<4294967293{goto q
}
bt=int32(int64(int32(1)<<(uint(c8)%32))+int64(int32(63)))& -64
fU= *_i32(a,uint32(b)+36)
if fU==0{goto bd
}
dt=ar
be:fV= *_i32(a,uint32(b)+20)
l=fV-bt
if uint32(l)<uint32(dt){goto bf
}
fX= *_i32(a,uint32(b)+16)
if uint32(l)<uint32(fX){goto bg
}
bh: *_i32(a,uint32(b)+20)=l
du= *_i32(a,uint32(b)+24)
if uint32(du)<=uint32(l){as=l
goto c
}
dv=du-l
if uint32(dv)<uint32(bt){goto bi
}
bv=bt
bj:if bv!=0{goto bk
}
bl: *_i32(a,uint32(b)+24)=l
as=l
c: *_i32(a,uint32(c)+40)=as
b3= *_i64(a,uint32(c)+80)
eL=40
eM=15
aZ= -6939452855193903323
eN=(base.I64_rotl(b3,eL)^base.I64_rotl(b3,eM)^b3)*aZ
eO=35
eP=(int64(uint64(eN)>>(uint(eO)%64))+8^eN)*aZ
b4=int64(*_u32(a,uint32(c)+88))
eQ=(base.I64_rotl(b4,eL)^b4<<(uint(eM)%64)^b4)*aZ
eR=(int64(uint64(eQ)>>(uint(eO)%64))+4^eQ)*aZ
*_i64(a,uint32(c)+80)=eP^int64(uint64(eP^eR)>>28)^eR
fY= *_i32(a,uint32(d)+8)
dw=4
dx= *_i32(a,uint32(d)+12)
if uint32(dx)<=uint32(dw){goto bm
}
bw=dx
bn:if 6<=uint32(bw){goto bo
}
dy=bw
bp: *_i32(a,uint32(c)+36)=fY-dy
q:fZ= *_i32(a,uint32(d)+24)
if uint32(fZ)<7{goto bq
}
dz= *_i32(a,uint32(b)+36)
if uint32(dz)<=1{goto br
}
bs:f0= *_i32(a,uint32(b)+20)
J=f0-1024
f1= *_i32(a,uint32(b)+12)
if uint32(J)<uint32(f1){goto bt
}
f3= *_i32(a,uint32(b)+16)
if uint32(J)<uint32(f3){goto bu
}
bv: *_i32(a,uint32(b)+20)=J
*_i32(a,uint32(c)+112)=J
r:f4= *_i32(a,uint32(b)+20)
K=f4-192
f5= *_i32(a,uint32(b)+12)
if uint32(K)<uint32(f5){goto bw
}
f7= *_i32(a,uint32(b)+16)
if uint32(K)<uint32(f7){goto bx
}
by: *_i32(a,uint32(b)+20)=K
*_i32(a,uint32(c)+116)=K
s:f8= *_i32(a,uint32(b)+20)
L=f8-256
f9= *_i32(a,uint32(b)+12)
if uint32(L)<uint32(f9){goto bz
}
gb= *_i32(a,uint32(b)+16)
if uint32(L)<uint32(gb){goto bA
}
bB: *_i32(a,uint32(b)+20)=L
*_i32(a,uint32(c)+120)=L
t:gc= *_i32(a,uint32(b)+20)
N=gc-128
gd= *_i32(a,uint32(b)+12)
if uint32(N)<uint32(gd){goto bC
}
gf= *_i32(a,uint32(b)+16)
if uint32(N)<uint32(gf){goto bD
}
bE: *_i32(a,uint32(b)+20)=N
*_i32(a,uint32(c)+124)=N
u:gg= *_i32(a,uint32(b)+20)
O=gg-32832
gh= *_i32(a,uint32(b)+12)
if uint32(O)<uint32(gh){goto bF
}
gj= *_i32(a,uint32(b)+16)
if uint32(O)<uint32(gj){goto bG
}
bH: *_i32(a,uint32(b)+20)=O
*_i32(a,uint32(c)+128)=O
v:gk= *_i32(a,uint32(b)+20)
P=gk-114816
gl= *_i32(a,uint32(b)+12)
if uint32(P)<uint32(gl){goto bI
}
gn= *_i32(a,uint32(b)+16)
if uint32(P)<uint32(gn){goto bJ
}
bK: *_i32(a,uint32(b)+20)=P
bE=P
w: *_i32(a,uint32(c)+132)=bE
bq:gp= *_i32(a,uint32(d)+24)
*_i32(a,uint32(c)+208)=gp
hv= *_i64(a,uint32(d)+16)
*_i64(a,uint32(c)+200)=hv
hw= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+192)=hw
hx= *_i64(a,uint32(d))
*_i64(a,uint32(c)+184)=hx
gq=int32(*_u8(a,uint32(b)+28))
if gq!=0{goto bL
}
dQ=0
bM:bF=dQ
bN:if 4294967176<uint32(bF){n=bF
goto a
}
bG= *_i32(a,uint32(g))
if uint32(bG)<=1{goto bO
}
aA=bG
bP:dU=0
dV=(z<<3+56)& -64
if dV==dU{R=aA
aB=dU
goto d
}
gr= *_i32(a,uint32(l0)+576)
Q=gr-dV
gs= *_i32(a,uint32(l0)+568)
if uint32(Q)<uint32(gs){goto bQ
}
gu= *_i32(a,uint32(l0)+572)
if uint32(Q)<uint32(gu){goto bR
}
bS: *_i32(a,uint32(l0)+576)=Q
R=aA
aB=Q
d: *_i32(a,uint32(l0)+764)=aB
gv= *_i32(a,uint32(l0)+272)
if gv==1{goto bT
}
aH=R
bU:gF= *_i32(a,uint32(l0)+360)
if gF!=0{goto bV
}
aM=aH
bW:if uint32(aM)<=2{goto bX
}
eh=aM
bY:if f== -32{bR=0
goto x
}
gL= *_i32(a,uint32(l0)+576)
W=gL-f-32
gM= *_i32(a,uint32(l0)+568)
if uint32(W)<uint32(gM){goto bZ
}
gO= *_i32(a,uint32(l0)+572)
if uint32(W)<uint32(gO){goto b0
}
b1: *_i32(a,uint32(l0)+576)=W
bR=W
x: *_i32(a,uint32(l0)+2400)=r
*_i32(a,uint32(l0)+2392)=l5
*_i32(a,uint32(l0)+796)=f
*_i32(a,uint32(l0)+772)=bR
em=eh
b2:en=0
if r==en{bT=en
goto y
}
gP= *_i32(a,uint32(l0)+576)
X=gP-r
gQ= *_i32(a,uint32(l0)+568)
if uint32(X)<uint32(gQ){goto b3
}
gS= *_i32(a,uint32(l0)+572)
if uint32(X)<uint32(gS){goto b4
}
b5: *_i32(a,uint32(l0)+576)=X
bT=X
y: *_i32(a,uint32(l0)+2420)=s
*_i32(a,uint32(l0)+2396)=bT
aR=em
b6:er=0
if s==er{Z=aR
aS=er
goto e
}
gT= *_i32(a,uint32(l0)+576)
Y=gT-s
gU= *_i32(a,uint32(l0)+568)
if uint32(Y)<uint32(gU){goto b7
}
gW= *_i32(a,uint32(l0)+572)
if uint32(Y)<uint32(gW){goto b8
}
b9: *_i32(a,uint32(l0)+576)=Y
Z=aR
aS=Y
e: *_i32(a,uint32(l0)+2416)=aS
gX= *_i32(a,uint32(l0)+272)
if gX==1{goto ca
}
bX=Z
cb:ev=0
*_i32(a,uint32(l0)+2148)=ev
eS=0
*_i64(a,uint32(l0)+2140)=eS
*_i64(a,uint32(l0)+2132)=eS
*_i32(a,uint32(l0)+792)=z
if uint32(bX)<=2{goto cc
}
cd:if uint32(y)<=uint32(f){goto ce
}
ey=ev
cf: *_i32(a,uint32(l0)+780)=ey
z:if uint32(y)<=uint32(f){goto cg
}
eC=0
ch: *_i32(a,uint32(l0)+784)=eC
A:if uint32(f)<uint32(y){aY=0
goto f
}
hd= *_i32(a,uint32(l0)+576)
ad=hd-z
he= *_i32(a,uint32(l0)+568)
if uint32(ad)<uint32(he){goto ci
}
hg= *_i32(a,uint32(l0)+572)
if uint32(ad)<uint32(hg){goto cj
}
ck: *_i32(a,uint32(l0)+576)=ad
aY=ad
f: *_i32(a,uint32(l0)+760)=1
*_i32(a,uint32(l0)+788)=aY
n=0
a:m.G0=q+32
return n
I:af=l0+192
w= *_i32(a,uint32(af))
*_i32(a,uint32(e)+20)=w
o= *_i32(a,uint32(e)+4)
b6= *_i32(a,uint32(e)+16)
if b6==0{goto cl
}
if o!=0{x=o
goto g
}
a0=b6
cm:if uint32(w)<=uint32(a0){goto cn
}
b8=6
b9=w-a0
if uint32(b9)<=uint32(b8){goto co
}
a1=b9
cp:if 30<=uint32(a1){goto cq
}
ca=a1
cr:a2=ca
cs: *_i32(a,uint32(e)+4)=a2
x=a2
g:eX= *_i32(a,uint32(e)+12)
if eX==0{goto ct
}
cu:cc= *_i32(a,uint32(e)+8)
if cc==0{goto cv
}
a4=cc
cw:if uint32(a4)<uint32(x){goto cx
}
cg=x
cy: *_i32(a,uint32(e)+8)=cg
goto J
cl:if o==0{eV= *_i32(a,uint32(af)+24)
eW=base.I32_div_u_s(eV,int32(3))
b7=7-eW
*_i32(a,uint32(e)+16)=b7
a0=b7
goto cm
}
if uint32(w)<=uint32(o){x=o
goto g
}
*_i32(a,uint32(e)+16)=w-o
x=o
goto g
cn:a2=6
goto cs
co:a1=b8
goto cp
cq:ca=30
goto cr
ct:eY= *_i32(a,uint32(af)+24)
if 7<uint32(eY){goto cz
}
cb=64
cA: *_i32(a,uint32(e)+12)=cb
goto cu
cz:cb=32
goto cA
cv:cd=4
ce= *_i32(a,uint32(af)+24)
if uint32(ce)<=uint32(cd){goto cB
}
a3=ce
cC:if 8<=uint32(a3){goto cD
}
cf=a3
cE:a4=cf
goto cw
cB:a3=cd
goto cC
cD:cf=8
goto cE
cx:cg=a4
goto cy
K:eG=eF
goto L
M:ag=ci
goto N
O:f=ch
goto P
Q:ck=cj
goto R
S:y=cj
goto T
U:e1= *_i32(a,uint32(l0)+300)
if e1!=0{goto cF
}
cl=ag+f
cG:e2= *_i32(a,uint32(l0)+304)
if e2!=0{goto cH
}
if uint32(f)<=4278255359{goto cI
}
cJ:cp= -72
cK:cq=cp+1
cL:r=cl
s=cq
goto V
cF:cl=0
goto cG
cH:cq=0
goto cL
cI:cm=131072
if uint32(f)<uint32(cm){goto cM
}
cn=0
cN:co=int32(uint32(f)>>8)+f+cn
if co!=0{cp=co
goto cK
}
goto cJ
cM:cn=int32(uint32(cm-f)>>11)
goto cN
W:e4= *_i32(a,uint32(cr)+12)
e5=base.I32_div_u_s(f,e4)
a5=e5
goto X
Y:cv=3
if uint32(ai-cv)<uint32(cv){a9=0
goto l
}
goto Z
aa:cy=cx
goto ab
ac:cz=int32(int64(int32(1)<<(uint(cy)%32))+int64(int32(8)<<(uint(bb)%32)))
goto ad
ae:bc=cu
goto af
ag:eI=eH
goto ah
ai:cB=bc
goto aj
ak:t=1
goto al
am:fg= *_i32(a,uint32(i)+12)
fh=base.I32_div_u_s(t,fg)
cC=fh
goto an
ao:cD=21920
goto ap
aq:cE=128
goto ar
as:cG=cF
goto at
au:bd=cG
goto av
aw:cH=int32(4)<<(uint(bd)%32)
goto ax
ay:cI=((fk+int32(uint32(t)>>10))<<4+80)& -64
goto az
aA:cK=cJ
goto aB
aC:cL=cJ
goto aD
aE:cP=int32(int64(int32(1)<<(uint(cw)%32))+int64(int32(63)))&cO
goto aF
aG:cQ=cP
goto aH
aI:cR=(cC*12+60)& -64
goto aJ
aK:n=k
goto a
aL:fl= *_i32(a,uint32(l0)+588)
*_i32(a,uint32(l0)+588)=fl+1
goto aM
aN:fo= *_i32(a,uint32(l0)+588)
cT=base.B2i32(128<fo)
goto aO
aP:be= -64
if cS!=0{n=be
goto a
}
ae=0
*_i64(a,uint32(b))=ae
*_i64(a,uint32(b)+8)=ae
*_i64(a,uint32(b)+16)=ae
*_i64(a,uint32(b)+24)=ae
*_i64(a,uint32(b)+32)=ae
cW=0
*_i32(a,uint32(b)+40)=cW
if aj==cW{goto B
}
cX= *_i32(a,uint32(l0)+724)
if cX!=0{goto cO
}
Fn38023(m,aj)
a=m.M
B:cY= *_i32(a,uint32(l0)+720)
if cY!=0{goto cP
}
fu=Fn38022(m,k)
a=m.M
j=fu
cQ:if j==0{n=be
goto a
}
cZ=0
*_i32(a,uint32(l0)+596)=cZ
*_i32(a,uint32(l0)+572)=j
*_i32(a,uint32(l0)+564)=j
*_i32(a,uint32(l0)+556)=j
*_i64(a,uint32(l0)+588)=0
*_u8(a,uint32(l0)+584)=uint8(cZ)
*_i32(a,uint32(l0)+568)=j
ak=k+j
*_i32(a,uint32(l0)+560)=ak
c0=ak& -64
*_i32(a,uint32(l0)+580)=c0
*_i32(a,uint32(l0)+576)=c0
if uint32(k)<=4595{goto cR
}
*_i32(a,uint32(l0)+2152)=j
al=j+4596
*_i32(a,uint32(l0)+572)=al
*_i32(a,uint32(l0)+568)=al
*_i32(a,uint32(l0)+564)=al
if uint32(k)<=9191{goto cS
}
*_i32(a,uint32(l0)+2156)=al
am=j+9192
*_i32(a,uint32(l0)+572)=am
*_i32(a,uint32(l0)+568)=am
*_i32(a,uint32(l0)+564)=am
if uint32(k)<=18111{goto cT
}
*_i32(a,uint32(l0)+2388)=8920
*_i32(a,uint32(l0)+2384)=am
fy=0
*_u8(a,uint32(l0)+584)=uint8(fy)
bf=j+18112
*_i32(a,uint32(l0)+572)=bf
*_i32(a,uint32(l0)+564)=bf
*_i32(a,uint32(l0)+576)=ak-ak&63
*_i32(a,uint32(l0)+568)=bf
bh=1
g=l0+592
h=l0+584
goto m
cO:fp= *_i32(a,uint32(l0)+728)
m.T0[cX].(func(*base.Module,int32,int32))(m,fp,aj)
a=m.M
fq=m.ExcPending
if fq==0{goto B
}
cU:return 0
cP:fr= *_i32(a,uint32(l0)+728)
fs=m.T0[cY].(func(*base.Module,int32,int32)int32)(m,fr,k)
a=m.M
ft=m.ExcPending
if ft!=0{goto cU
}
j=fs
goto cQ
cR: *_i32(a,uint32(l0)+2152)=0
fv=1
*_u8(a,uint32(l0)+584)=uint8(fv)
n=be
goto a
cS: *_i32(a,uint32(l0)+2156)=0
fw=1
*_u8(a,uint32(l0)+584)=uint8(fw)
n= -64
goto a
cT: *_i32(a,uint32(l0)+2384)=0
fx=1
*_u8(a,uint32(l0)+584)=uint8(fx)
n= -64
goto a
aQ: *_i32(a,uint32(l0)+220)=0
goto aR
aU:c7=c5
goto aV
aW:fH= *_i32(a,uint32(b)+8)
fI= *_i32(a,uint32(c)+4)
fJ= *_i32(a,uint32(c))
p=fH
db=fI
dc=fJ
goto aX
cV:dk=0
*_i32(a,uint32(c)+100)=dk
bp= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+16)=bp
dl= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+24)=dl& -64
dm=(dk-bp)&63
H=bp+dm
if uint32(dl)<uint32(H){v=p
br=bm
goto p
}
*_i32(a,uint32(b)+12)=H
*_i32(a,uint32(b)+8)=H
if dm!=0{goto cW
}
cX: *_i32(a,uint32(b)+36)=1
if u!=0{goto cY
}
dn=0
cZ:ap=H
do=dn
goto a8
aZ:bm=0
*_i32(a,uint32(c)+92)=bm
bn= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+16)=bn
df= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+24)=df& -64
dg=(bm-bn)&63
F=bn+dg
if uint32(df)<uint32(F){goto cV
}
*_i32(a,uint32(b)+12)=F
*_i32(a,uint32(b)+8)=F
if dg!=0{goto c0
}
c1: *_i32(a,uint32(b)+36)=1
G=F
goto o
aY:ao=p
goto a2
a0: *_i32(a,uint32(b)+16)=E
goto a1
a3:fM=1
*_u8(a,uint32(b)+28)=uint8(fM)
*_i32(a,uint32(c)+92)=0
G=ao
goto o
c0: *_i32(a,uint32(b)+16)=F
goto c1
a4:fO=1
*_u8(a,uint32(b)+28)=uint8(fO)
dh=G
di=0
goto a5
a6:dj=int32(4)<<(uint(u)%32)
goto a7
cW: *_i32(a,uint32(b)+16)=H
goto cX
cY:dn=int32(4)<<(uint(u)%32)
goto cZ
a9:fQ=1
*_u8(a,uint32(b)+28)=uint8(fQ)
v=ap
br=0
goto p
ba:bF= -64
goto bN
bb:base.MemoryFill(m,bs,int32(0),dp)
goto bc
bd:bu= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+16)=bu
dq= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+24)=dq& -64
dr=0
ds=(dr-bu)&63
I=bu+ds
if uint32(dq)<uint32(I){as=dr
goto c
}
*_i32(a,uint32(b)+12)=I
*_i32(a,uint32(b)+8)=I
if ds!=0{goto c2
}
c3: *_i32(a,uint32(b)+36)=1
dt=I
goto be
c2: *_i32(a,uint32(b)+16)=I
goto c3
bf:fW=1
*_u8(a,uint32(b)+28)=uint8(fW)
as=0
goto c
bg: *_i32(a,uint32(b)+16)=l
goto bh
bi:bv=dv
goto bj
bk:base.MemoryFill(m,l,int32(0),bv)
goto bl
bm:bw=dw
goto bn
bo:dy=6
goto bp
c4:dN=0
*_i32(a,uint32(c)+128)=dN
bD= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+16)=bD
dO= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+24)=dO& -64
dP=(dN-bD)&63
ay=bD+dP
if uint32(dO)<uint32(ay){bE=bB
goto w
}
*_i32(a,uint32(b)+12)=ay
*_i32(a,uint32(b)+8)=ay
if dP!=0{goto c5
}
c6: *_i32(a,uint32(b)+36)=2
goto v
c7:bB=0
*_i32(a,uint32(c)+124)=bB
bC= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+16)=bC
dL= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+24)=dL& -64
dM=(bB-bC)&63
ax=bC+dM
if uint32(dL)<uint32(ax){goto c4
}
*_i32(a,uint32(b)+12)=ax
*_i32(a,uint32(b)+8)=ax
if dM!=0{goto c8
}
c9: *_i32(a,uint32(b)+36)=2
goto u
da:dI=0
*_i32(a,uint32(c)+120)=dI
bA= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+16)=bA
dJ= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+24)=dJ& -64
dK=(dI-bA)&63
aw=bA+dK
if uint32(dJ)<uint32(aw){goto c7
}
*_i32(a,uint32(b)+12)=aw
*_i32(a,uint32(b)+8)=aw
if dK!=0{goto db
}
dc: *_i32(a,uint32(b)+36)=2
goto t
dd:dF=0
*_i32(a,uint32(c)+116)=dF
bz= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+16)=bz
dG= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+24)=dG& -64
dH=(dF-bz)&63
av=bz+dH
if uint32(dG)<uint32(av){goto da
}
*_i32(a,uint32(b)+12)=av
*_i32(a,uint32(b)+8)=av
if dH!=0{goto de
}
df: *_i32(a,uint32(b)+36)=2
goto s
dg:dC=0
*_i32(a,uint32(c)+112)=dC
by= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+16)=by
dD= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+24)=dD& -64
dE=(dC-by)&63
au=by+dE
if uint32(dD)<uint32(au){goto dd
}
*_i32(a,uint32(b)+12)=au
*_i32(a,uint32(b)+8)=au
if dE!=0{goto dh
}
di: *_i32(a,uint32(b)+36)=2
goto r
br:if dz!=0{goto C
}
bx= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+16)=bx
dA= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+24)=dA& -64
dB=(0-bx)&63
at=bx+dB
if uint32(dA)<uint32(at){goto dg
}
*_i32(a,uint32(b)+12)=at
*_i32(a,uint32(b)+8)=at
if dB==0{goto C
}
*_i32(a,uint32(b)+16)=at
C: *_i32(a,uint32(b)+36)=2
goto bs
bt:f2=1
*_u8(a,uint32(b)+28)=uint8(f2)
*_i32(a,uint32(c)+112)=0
goto r
bu: *_i32(a,uint32(b)+16)=J
goto bv
dh: *_i32(a,uint32(b)+16)=au
goto di
bw:f6=1
*_u8(a,uint32(b)+28)=uint8(f6)
*_i32(a,uint32(c)+116)=0
goto s
bx: *_i32(a,uint32(b)+16)=K
goto by
de: *_i32(a,uint32(b)+16)=av
goto df
bz:ga=1
*_u8(a,uint32(b)+28)=uint8(ga)
*_i32(a,uint32(c)+120)=0
goto t
bA: *_i32(a,uint32(b)+16)=L
goto bB
db: *_i32(a,uint32(b)+16)=aw
goto dc
bC:ge=1
*_u8(a,uint32(b)+28)=uint8(ge)
*_i32(a,uint32(c)+124)=0
goto u
bD: *_i32(a,uint32(b)+16)=N
goto bE
c8: *_i32(a,uint32(b)+16)=ax
goto c9
bF:gi=1
*_u8(a,uint32(b)+28)=uint8(gi)
*_i32(a,uint32(c)+128)=0
goto v
bG: *_i32(a,uint32(b)+16)=O
goto bH
c5: *_i32(a,uint32(b)+16)=ay
goto c6
bI:gm=1
*_u8(a,uint32(b)+28)=uint8(gm)
bE=0
goto w
bJ: *_i32(a,uint32(b)+16)=P
goto bK
bL:dQ= -64
goto bM
bO:if bG!=0{goto D
}
bH= *_i32(a,uint32(l0)+564)
*_i32(a,uint32(l0)+572)=bH
dR= *_i32(a,uint32(l0)+560)
*_i32(a,uint32(l0)+580)=dR& -64
bI=0
dS=(bI-bH)&63
az=bH+dS
if uint32(dR)<uint32(az){R=bI
aB=bI
goto d
}
*_i32(a,uint32(l0)+568)=az
*_i32(a,uint32(l0)+564)=az
if dS==0{goto D
}
*_i32(a,uint32(l0)+572)=az
D:dT=2
*_i32(a,uint32(g))=dT
aA=dT
goto bP
bQ:gt=1
*_u8(a,uint32(h))=uint8(gt)
R=aA
aB=0
goto d
bR: *_i32(a,uint32(l0)+572)=Q
goto bS
bT:gw= *_i32(a,uint32(l0)+276)
bJ=int32(8)<<(uint(gw)%32)
if uint32(R)<=1{goto dj
}
dk:dZ=0
d0=int32(int64(bJ)+int64(int32(56)))& -64
if d0==dZ{T=dZ
goto h
}
gx= *_i32(a,uint32(l0)+576)
S=gx-d0
gy= *_i32(a,uint32(l0)+568)
if uint32(S)<uint32(gy){goto dl
}
gA= *_i32(a,uint32(l0)+572)
if uint32(S)<uint32(gA){goto dm
}
dn: *_i32(a,uint32(l0)+576)=S
T=S
h: *_i32(a,uint32(l0)+832)=T
if bJ!=0{goto do
}
dp:bL= *_i32(a,uint32(l0)+592)
if uint32(bL)<=1{goto dq
}
aE=bL
dr:d4=0
d5=(a5*12+60)& -64
if d5==d4{aF=aE
aG=d4
goto i
}
gB= *_i32(a,uint32(l0)+576)
U=gB-d5
gC= *_i32(a,uint32(l0)+568)
if uint32(U)<uint32(gC){goto ds
}
gE= *_i32(a,uint32(l0)+572)
if uint32(U)<uint32(gE){goto dt
}
du: *_i32(a,uint32(l0)+576)=U
aF=aE
aG=U
i: *_i32(a,uint32(l0)+2128)=a5
*_i32(a,uint32(l0)+2124)=aG
*_i64(a,uint32(l0)+820)=8589934594
d6=0
*_i32(a,uint32(l0)+836)=d6
*_i32(a,uint32(l0)+828)=d6
d7=9718121
*_i32(a,uint32(l0)+816)=d7
*_i32(a,uint32(l0)+812)=d7
*_i32(a,uint32(l0)+808)=9718123
aH=aF
goto bU
dj:bK= *_i32(a,uint32(l0)+564)
*_i32(a,uint32(l0)+572)=bK
dW= *_i32(a,uint32(l0)+560)
*_i32(a,uint32(l0)+580)=dW& -64
dX=0
dY=(dX-bK)&63
aC=bK+dY
if uint32(dW)<uint32(aC){T=dX
goto h
}
*_i32(a,uint32(l0)+568)=aC
*_i32(a,uint32(l0)+564)=aC
if dY!=0{goto dv
}
dw: *_i32(a,uint32(g))=2
goto dk
dv: *_i32(a,uint32(l0)+572)=aC
goto dw
dl:gz=1
*_u8(a,uint32(h))=uint8(gz)
T=0
goto h
dm: *_i32(a,uint32(l0)+572)=S
goto dn
do:base.MemoryFill(m,T,int32(0),bJ)
goto dp
dq:if bL!=0{goto E
}
bM= *_i32(a,uint32(l0)+564)
*_i32(a,uint32(l0)+572)=bM
d1= *_i32(a,uint32(l0)+560)
*_i32(a,uint32(l0)+580)=d1& -64
bN=0
d2=(bN-bM)&63
aD=bM+d2
if uint32(d1)<uint32(aD){aF=bN
aG=bN
goto i
}
*_i32(a,uint32(l0)+568)=aD
*_i32(a,uint32(l0)+564)=aD
if d2==0{goto E
}
*_i32(a,uint32(l0)+572)=aD
E:d3=2
*_i32(a,uint32(g))=d3
aE=d3
goto dr
ds:gD=1
*_u8(a,uint32(h))=uint8(gD)
aF=aE
aG=0
goto i
dt: *_i32(a,uint32(l0)+572)=U
goto du
bV:gG=base.I32_div_u_s(f,int32(3))
d8=gG+int32(uint32(f)>>10)+2
*_i32(a,uint32(l0)+3800)=d8
if uint32(aH)<=1{goto dx
}
aJ=aH
dy:ec=0
ed=(d8<<4+48)& -64
if ed==ec{aK=aJ
aL=ec
goto j
}
gH= *_i32(a,uint32(l0)+576)
V=gH-ed
gI= *_i32(a,uint32(l0)+568)
if uint32(V)<uint32(gI){goto dz
}
gK= *_i32(a,uint32(l0)+572)
if uint32(V)<uint32(gK){goto dA
}
dB: *_i32(a,uint32(l0)+576)=V
aK=aJ
aL=V
j: *_i32(a,uint32(l0)+3796)=aL
aM=aK
goto bW
dx:bO= *_i32(a,uint32(l0)+564)
*_i32(a,uint32(l0)+572)=bO
d9= *_i32(a,uint32(l0)+560)
*_i32(a,uint32(l0)+580)=d9& -64
bP=0
ea=(bP-bO)&63
aI=bO+ea
if uint32(d9)<uint32(aI){aK=bP
aL=bP
goto j
}
*_i32(a,uint32(l0)+568)=aI
*_i32(a,uint32(l0)+564)=aI
if ea!=0{goto dC
}
dD:eb=2
*_i32(a,uint32(g))=eb
aJ=eb
goto dy
dC: *_i32(a,uint32(l0)+572)=aI
goto dD
dz:gJ=1
*_u8(a,uint32(h))=uint8(gJ)
aK=aJ
aL=0
goto j
dA: *_i32(a,uint32(l0)+572)=V
goto dB
dE: *_i32(a,uint32(l0)+2420)=s
aP=0
*_i32(a,uint32(l0)+2396)=aP
bU= *_i32(a,uint32(l0)+564)
*_i32(a,uint32(l0)+572)=bU
eo= *_i32(a,uint32(l0)+560)
*_i32(a,uint32(l0)+580)=eo& -64
ep=(aP-bU)&63
aQ=bU+ep
if uint32(eo)<uint32(aQ){Z=aP
aS=aP
goto e
}
*_i32(a,uint32(l0)+568)=aQ
*_i32(a,uint32(l0)+564)=aQ
if ep!=0{goto dF
}
dG:eq=3
*_i32(a,uint32(g))=eq
aR=eq
goto b6
dH: *_i32(a,uint32(l0)+2400)=r
*_i32(a,uint32(l0)+2392)=l5
*_i32(a,uint32(l0)+796)=f
ei=0
*_i32(a,uint32(l0)+772)=ei
bS= *_i32(a,uint32(l0)+564)
*_i32(a,uint32(l0)+572)=bS
ej= *_i32(a,uint32(l0)+560)
*_i32(a,uint32(l0)+580)=ej& -64
ek=(ei-bS)&63
aO=bS+ek
if uint32(ej)<uint32(aO){goto dE
}
*_i32(a,uint32(l0)+568)=aO
*_i32(a,uint32(l0)+564)=aO
if ek!=0{goto dI
}
dJ:el=3
*_i32(a,uint32(g))=el
em=el
goto b2
bX:if aM!=0{goto F
}
bQ= *_i32(a,uint32(l0)+564)
*_i32(a,uint32(l0)+572)=bQ
ee= *_i32(a,uint32(l0)+560)
*_i32(a,uint32(l0)+580)=ee& -64
ef=(0-bQ)&63
aN=bQ+ef
if uint32(ee)<uint32(aN){goto dH
}
*_i32(a,uint32(l0)+568)=aN
*_i32(a,uint32(l0)+564)=aN
if ef==0{goto F
}
*_i32(a,uint32(l0)+572)=aN
F:eg=3
*_i32(a,uint32(g))=eg
eh=eg
goto bY
bZ:gN=1
*_u8(a,uint32(h))=uint8(gN)
bR=0
goto x
b0: *_i32(a,uint32(l0)+572)=W
goto b1
dI: *_i32(a,uint32(l0)+572)=aO
goto dJ
b3:gR=1
*_u8(a,uint32(h))=uint8(gR)
bT=0
goto y
b4: *_i32(a,uint32(l0)+572)=X
goto b5
dF: *_i32(a,uint32(l0)+572)=aQ
goto dG
b7:gV=1
*_u8(a,uint32(h))=uint8(gV)
Z=aR
aS=0
goto e
b8: *_i32(a,uint32(l0)+572)=Y
goto b9
ca:gY= *_i32(a,uint32(l0)+276)
gZ= *_i32(a,uint32(l0)+280)
bV=int32(1)<<(uint(gY-gZ)%32)
if uint32(Z)<=2{goto dK
}
dL:g0= *_i32(a,uint32(l0)+576)
aa=g0-bV
g1= *_i32(a,uint32(l0)+568)
if uint32(aa)<uint32(g1){goto dM
}
g3= *_i32(a,uint32(l0)+572)
if uint32(aa)<uint32(g3){goto dN
}
dO: *_i32(a,uint32(l0)+576)=aa
aU=aa
G: *_i32(a,uint32(l0)+840)=aU
if bV!=0{goto dP
}
dQ:g4= *_i32(a,uint32(l0)+592)
bX=g4
goto cb
dK:bW= *_i32(a,uint32(l0)+564)
*_i32(a,uint32(l0)+572)=bW
es= *_i32(a,uint32(l0)+560)
*_i32(a,uint32(l0)+580)=es& -64
et=0
eu=(et-bW)&63
aT=bW+eu
if uint32(es)<uint32(aT){aU=et
goto G
}
*_i32(a,uint32(l0)+568)=aT
*_i32(a,uint32(l0)+564)=aT
if eu!=0{goto dR
}
dS: *_i32(a,uint32(g))=3
goto dL
dR: *_i32(a,uint32(l0)+572)=aT
goto dS
dM:g2=1
*_u8(a,uint32(h))=uint8(g2)
aU=0
goto G
dN: *_i32(a,uint32(l0)+572)=aa
goto dO
dP:base.MemoryFill(m,aU,int32(0),bV)
goto dQ
dT:b0=0
*_i32(a,uint32(l0)+784)=b0
b1= *_i32(a,uint32(l0)+564)
*_i32(a,uint32(l0)+572)=b1
eD= *_i32(a,uint32(l0)+560)
*_i32(a,uint32(l0)+580)=eD& -64
eE=(b0-b1)&63
aX=b1+eE
if uint32(eD)<uint32(aX){aY=b0
goto f
}
*_i32(a,uint32(l0)+568)=aX
*_i32(a,uint32(l0)+564)=aX
if eE!=0{goto dU
}
dV: *_i32(a,uint32(g))=3
goto A
dW:ez=0
*_i32(a,uint32(l0)+780)=ez
bZ= *_i32(a,uint32(l0)+564)
*_i32(a,uint32(l0)+572)=bZ
eA= *_i32(a,uint32(l0)+560)
*_i32(a,uint32(l0)+580)=eA& -64
eB=(ez-bZ)&63
aW=bZ+eB
if uint32(eA)<uint32(aW){goto dT
}
*_i32(a,uint32(l0)+568)=aW
*_i32(a,uint32(l0)+564)=aW
if eB!=0{goto dX
}
dY: *_i32(a,uint32(g))=3
goto z
cc:if bX!=0{goto H
}
bY= *_i32(a,uint32(l0)+564)
*_i32(a,uint32(l0)+572)=bY
ew= *_i32(a,uint32(l0)+560)
*_i32(a,uint32(l0)+580)=ew& -64
ex=(0-bY)&63
aV=bY+ex
if uint32(ew)<uint32(aV){goto dW
}
*_i32(a,uint32(l0)+568)=aV
*_i32(a,uint32(l0)+564)=aV
if ex==0{goto H
}
*_i32(a,uint32(l0)+572)=aV
H: *_i32(a,uint32(g))=3
goto cd
ce:g5= *_i32(a,uint32(l0)+576)
ab=g5-z
g6= *_i32(a,uint32(l0)+568)
if uint32(ab)<uint32(g6){goto dZ
}
g8= *_i32(a,uint32(l0)+572)
if uint32(ab)<uint32(g8){goto d0
}
d1: *_i32(a,uint32(l0)+576)=ab
ey=ab
goto cf
dZ:g7=1
*_u8(a,uint32(h))=uint8(g7)
*_i32(a,uint32(l0)+780)=0
goto z
d0: *_i32(a,uint32(l0)+572)=ab
goto d1
dX: *_i32(a,uint32(l0)+572)=aW
goto dY
cg:g9= *_i32(a,uint32(l0)+576)
ac=g9-z
ha= *_i32(a,uint32(l0)+568)
if uint32(ac)<uint32(ha){goto d2
}
hc= *_i32(a,uint32(l0)+572)
if uint32(ac)<uint32(hc){goto d3
}
d4: *_i32(a,uint32(l0)+576)=ac
eC=ac
goto ch
d2:hb=1
*_u8(a,uint32(h))=uint8(hb)
*_i32(a,uint32(l0)+784)=0
goto A
d3: *_i32(a,uint32(l0)+572)=ac
goto d4
dU: *_i32(a,uint32(l0)+572)=aX
goto dV
ci:hf=1
*_u8(a,uint32(h))=uint8(hf)
aY=0
goto f
cj: *_i32(a,uint32(l0)+572)=ad
goto ck
}
func Fn17580(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f2,f3,f4,b,bv,h,f,f5,f6,f7,cV,f8,bw,f9,ga int32
var L,gb,bx,gc,gd,cW,ge,cX,gf,gg,gh,cY,cZ,by,bz,d int32
var c0,bA,c1,N,c2,aL,c3,V,gi,s,c4,gj,gk,gl,aM,gm int32
var gn,aN,gp,bB,c5,gq,c6,c7,gr,gs,bC,bD,c8,gt,gu,gv int32
var aO,aP,gw,gx,gy,bE,gz,c9,gA,da,db,gB,gC,bF,bG,dc int32
var gD,gE,gF,aQ,aR,gG,gH,gI,gJ,gK,gL,gM,bH,aj,bI,bJ int32
var aS,bK,ak,gN,dd,n,al,aT,bL,de,r,O,aU,df,dg,dh int32
var gO,di,gP,dj,aV,gQ,aW,bM,dk,bN,bO,bP,bQ,u,E,am int32
var P,an,Q,dl,aX,gR,gS,dm,dn,D,bR,ao,gT,do,bS,dp int32
var gU,bT,gV,dq,dr,gW,ds,gX,bU,gY,dt,gZ,bV,g0,du,g1 int32
var g2,bW,ap,R,dv,dw,dx,dy,dz,bX,bY,bZ,g3,b0,b1,aY int32
var b2,aZ,aq,z,b3,dA,b4,dB,dC,g4,dD,g5,g6,ar,a0,dE int32
var g7,W,b5,as,X,Y,dF,g8,g9,dG,ha,dH,hb,hc,dI,dJ int32
var hd,dK,he,hf,hg,dL,hh,dM,hi,hj,S,dN,dO,F,dP,dQ int32
var dR,dS,dT,hk,dU,hl,hm,at,dV,G,dW,hn,dX,a1,dY,dZ int32
var H,d0,d1,d2,d3,d4,ho,d5,hp,hq,au,d6,av,hr,hs,b6 int32
var Z,a2,C,d7,ht,b7,b8,hu,b9,ca,d8,d9,t,aw,ea,eb int32
var cb,aa,cc,ax,ec,cd,ed,ee,a3,a4,ef,eg,hv,eh,ei,ej int32
var ce,ab,cf,ay,ek,cg,el,em,a5,a6,en,eo,hw,ep,eq,ch int32
var ac,ci,az,er,cj,es,et,a7,a8,eu,ev,hx,ew,ex,ey,hy int32
var ez,ck,hz,cl,eA,aA,eB,cm,eC,eD,hA,aB,eE,eF,hB,hC int32
var A,hD,eG,hE,eH,hF,hG,hH,hI,eI,hJ,eJ,hK,hL,hM,eK int32
var hN,a9,eL,hO,I,hP,hQ,hR,aC,hS,eM,aD,hT,aE,ba,bb int32
var hU,eN,eO,eP,hV,eQ,eR,hW,hX,hY,hZ,h0,eS,h1,h2,eT int32
var h3,aF,bc,eU,cn,h4,co,eV,cp,cq,h5,eW,h6,eX,aG,cr int32
var h7,T,h8,eY,eZ,h9,e0,cs,ia,ct,e1,ad,e2,cu,e3,e4 int32
var ib,aH,e5,e6,ic,id,ie,ig,B,ih,ii,ij,v,w,ik,il int32
var bd,e7,e8,e9,be,cv,cw,im,fa,in,io,ip,iq,bf,fb,ae int32
var fc,ir,fd,fe,af,ff,fg,cx,cy,cz,is,cA,it,fh,ag,fi int32
var iu,fj,fk,bg,fl,fm,fn,bh,cB,cC,iv,cD,iw,ix,x,iy int32
var iz,iA,iB,fo,iC,iD,fp,iE,J,iF,iG,iH,iI,iJ,iK,iL int32
var iM,iN,iO,iP,fq,iQ,iR,iS,K,iT,iU,bi,iV,iW,iX,cE int32
var iY,iZ,i0,bj,i1,i2,cF,cG,i3,i4,i5,i6,fr,i7,i8,i9 int32
var fs,ja,jb,jc,ft,fu,jd,fv,cH,je,cI,fw,y,fx,cJ,fy int32
var fz,jf,aI,fA,fB,jg,jh,fC,fD,ji,U,jj,jk,jl,fE,jm int32
var fF,fG,jn,fH,cK,fI,fJ,jo,aJ,fK,fL,jp,jq,fM,jr,cL int32
var fN,js,cM,fO,aK,jt,ju,jv,jw,jx,jy,fP,jz,jA,jB,fQ int32
var jC,ah,cN,bk,bl,jD,jE,jF,jG,fR,jH,bm,bn,bo,bp,bq int32
var br,bs,bt,bu,jI,jJ,fS,jK,j,o,k,e,g,p,i,l int32
var q,jL,jM,jN,jO,fT,fU,cO,cP,fV,jP,jQ,jR,cQ,jS,jT int32
var fW,jU,jV,jW,jX,cR,fX,jY,jZ,j0,j1,j2,j3,fY,j4,ai int32
var fZ,f0,f1,j5,j6,j7,j8,j9,ka,kb,cS,kc,kd,ke,kf,kg int32
var cT,cU int32
_,_,_,_,_,_,_,_,_=gT,in,it,iw,iZ,i8,j1,j6,ka
c=0
f2=m.G0
f3=m.G4
if f2-f3<65536{goto as
}
f4=m.G0
b=f4+ -64
m.G0=b
bv=0
*_i32(a,uint32(b)+44)=bv
h= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+40)=bv
*_i32(a,uint32(b)+36)=bv
f=Fn17400(m)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
if f==0{goto at
}
bw=Fn18840(m,8497425,9130627,237)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
*_i32(a,uint32(b)+44)=bw
if bw==0{j=l0
o=l1
k=l2
e=b
g=c
p=f
i=c
l=c
q=h
goto b
}
if l0==0{bx=c
goto v
}
ga= *_i32(a,uint32(l0)+8)
if ga==0{goto au
}
av:bx=1
v:if bx==0{goto aw
}
cX=Fn17575(m,l0,bw)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
if cX!=0{goto ax
}
Fn17928(m)
a=m.M
jF=m.ExcPending
if jF!=0{goto a
}
Fn17929(m,9130627,248,8700868)
a=m.M
jG=m.ExcPending
if jG!=0{goto a
}
fR=0
Fn17930(m,14,103,fR,fR)
a=m.M
jH=m.ExcPending
if jH!=0{goto a
}
j=l0
o=l1
k=l2
e=b
g=c
p=f
i=c
l=c
q=h
b:Fn17401(m,p)
a=m.M
jL=m.ExcPending
if jL!=0{goto a
}
jM= *_i32(a,uint32(e)+44)
Fn18829(m,jM,9130627,571)
a=m.M
jN=m.ExcPending
if jN!=0{goto a
}
if g==0{goto ay
}
jO= *_i32(a,uint32(g))
fT=jO
az:if 0<fT{goto aA
}
aB:Fn19439(m,g)
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
jV= *_i32(a,uint32(e)+40)
Fn18829(m,jV,9130627,584)
a=m.M
jW=m.ExcPending
if jW!=0{goto a
}
jX= *_i32(a,uint32(e)+36)
if jX!=0{goto aC
}
aD:if k!=0{goto aE
}
aF: *_i32(a,uint32(e)+16)=l
j1=Fn17239(m,e+48,13,9016350,e+16)
a=m.M
j2=m.ExcPending
if j2!=0{goto a
}
*_i32(a,uint32(e))=9606443
*_i32(a,uint32(e)+4)=e+48
Fn17926(m,2,e)
a=m.M
j3=m.ExcPending
if j3!=0{goto a
}
fY= *_i32(a,uint32(j)+8)
if fY!=q{goto aG
}
aH:cS=0
if i==cS{cT=cS
cU=e
goto w
}
kc= *_i32(a,uint32(i)+4)
Fn18829(m,kc,9130627,597)
a=m.M
kd=m.ExcPending
if kd!=0{goto a
}
ke= *_i32(a,uint32(i)+8)
Fn18829(m,ke,9130627,598)
a=m.M
kf=m.ExcPending
if kf!=0{goto a
}
Fn18829(m,i,9130627,599)
a=m.M
kg=m.ExcPending
if kg!=0{goto a
}
cT=cS
cU=e
w:m.G0=cU- -64
return cT
as:base.Wasm_trap_unreachable()
for{}
a:return 0
at:Fn17928(m)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
Fn17929(m,9130627,233,8700868)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
cV=0
Fn17930(m,14,524295,cV,cV)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
j=l0
o=l1
k=l2
e=b
g=c
p=f
i=c
l=c
q=h
goto b
au:L=Fn18710(m,11090,11091)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
if L!=0{goto aI
}
aJ: *_i32(a,uint32(l0)+8)=L
if L==0{bx=c
goto v
}
goto av
aI: *_i32(a,uint32(L)+24)=11095
*_i32(a,uint32(L)+20)=11094
*_i32(a,uint32(L)+12)=11092
*_i32(a,uint32(L)+16)=11093
goto aJ
aw:Fn17928(m)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
Fn17929(m,9130627,242,8700868)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
cW=0
Fn17930(m,14,524302,cW,cW)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
j=l0
o=l1
k=l2
e=b
g=c
p=f
i=c
l=c
q=h
goto b
e:Fn17928(m)
a=m.M
jI=m.ExcPending
if jI!=0{goto a
}
Fn17929(m,9130627,256,8700868)
a=m.M
jJ=m.ExcPending
if jJ!=0{goto a
}
fS=0
Fn17930(m,14,524295,fS,fS)
a=m.M
jK=m.ExcPending
if jK!=0{goto a
}
j=bm
o=bn
k=bo
e=bp
g=bq
p=br
i=bs
l=bt
q=bu
goto b
ax:gg=Fn17402(m,f,512)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
if gg==0{bm=l0
bn=l1
bo=l2
bp=b
bq=c
br=f
bs=c
bt=c
bu=h
goto e
}
cY=l0+12
cZ=l0+16
by=l1
bz=1
d=c
c0=cX
bA=c
x:c1=0
N=by
c2=bz
aL=c1
c3=c1
V=bA
aK:gi= *_i32(a,uint32(f)+4)
s=gi+aL
c4=0
*_u8(a,uint32(s))=uint8(c4)
if N==c4{goto y
}
gj=Fn17214(m,N,s,511)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
if 0<=gj{goto y
}
j=l0
o=N
k=l2
e=b
g=d
p=f
i=c
l=V
q=h
goto b
aL:bm=l0
bn=n
bo=l2
bp=b
bq=d
br=f
bs=c
bt=bk
bu=h
goto e
y:gl=0
*_u8(a,uint32(s)+511)=uint8(gl)
aM=Fn37997(m,s)
a=m.M
if base.B2i32(2<aM)&c2!=0{goto aM
}
bB=aM
aN:c5=base.B2i32(bB!=0)
if(c3|c5)&1!=0{bH=N
aj=bB
bI=c5
goto z
}
gq= *_i32(a,uint32(b)+36)
if gq!=0{goto aO
}
aP:bC=0
if d==bC{aO=bC
goto A
}
bD= *_i32(a,uint32(d))
if bD==0{aO=bC
goto A
}
c8=bD-1
*_i32(a,uint32(d))=c8
gt= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=base.B2i32(gt!=0)|base.B2i32(bD<3)
gu= *_i32(a,uint32(d)+4)
gv= *_i32(a,uint32(gu+c8<<2))
aO=gv
A:if aO==0{goto B
}
aP=aO
aQ:Fn17200(m,N)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
gx=Fn17214(m,aP,s,511)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
if gx<0{goto aR
}
bE=aP
aS:gz=0
*_u8(a,uint32(s)+511)=uint8(gz)
c9=Fn37997(m,s)
a=m.M
if c9!=0{goto aT
}
gA= *_i32(a,uint32(b)+36)
if gA!=0{goto aU
}
aV:bF=0
if d==bF{aQ=bF
goto C
}
bG= *_i32(a,uint32(d))
if bG==0{aQ=bF
goto C
}
dc=bG-1
*_i32(a,uint32(d))=dc
gD= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=base.B2i32(gD!=0)|base.B2i32(bG<3)
gE= *_i32(a,uint32(d)+4)
gF= *_i32(a,uint32(gE+dc<<2))
aQ=gF
C:if aQ==0{goto B
}
aR=aQ
aW:Fn17200(m,bE)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
gH=Fn17214(m,aR,s,511)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
if 0<=gH{bE=aR
goto aS
}
j=l0
o=aR
k=l2
e=b
g=d
p=f
i=c
l=V
q=h
goto b
m:if bL==0{goto D
}
if al!=aT{goto D
}
cN=1
bk=V
bl=aT+aL
E:jD=Fn17402(m,f,bl+512)
a=m.M
jE=m.ExcPending
if jE!=0{goto a
}
if jD!=0{N=n
c2=0
aL=bl
c3=cN
V=bk
goto aK
}
goto aL
F:ak=aS
aX:gN=int32(*_u8(a,uint32(ak+(s-1))))
switch gN-10{case 0,3:goto aY
default:n=bJ
al=ak
aT=aS
bL=bK
goto m
}
aM:gm=int32(*_u16(a,uint32(s)))
gn=int32(*_u8(a,uint32(s+2)))
if gm^48111|(gn^191)!=0{bJ=N
aS=aM
bK=1
goto F
}
aN=aM-3
if aN!=0{goto aZ
}
a0:gp=0
*_u8(a,uint32(s+aN))=uint8(gp)
bB=aN
goto aN
aZ:base.MemoryCopy(m,s,s+3,aN)
goto a0
z:if aj<=0{n=bH
al=aj
aT=aj
bL=bI
goto m
}
bJ=bH
aS=aj
bK=bI
goto F
B:Fn17401(m,f)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
gK= *_i32(a,uint32(b)+44)
Fn18829(m,gK,9130627,561)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
Fn19439(m,d)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
cT=1
cU=b
goto w
aO:c6= *_i32(a,uint32(b)+40)
c7=Fn17581(m,c6,b+36)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
if c7!=0{aP=c7
goto aQ
}
Fn18829(m,c6,9130627,293)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
*_i32(a,uint32(b)+40)=0
goto aP
aR:j=l0
o=aP
k=l2
e=b
g=d
p=f
i=c
l=V
q=h
goto b
aT:bH=bE
aj=c9
bI=1
goto z
aU:da= *_i32(a,uint32(b)+40)
db=Fn17581(m,da,b+36)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
if db!=0{aR=db
goto aW
}
Fn18829(m,da,9130627,293)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
*_i32(a,uint32(b)+40)=0
goto aV
a1:n=bJ
al=0
aT=aS
bL=bK
goto m
aY:dd=1
if dd<ak{ak=ak-dd
goto aX
}
goto a1
D:de=0
*_u8(a,uint32(al+s))=uint8(de)
r=V+1
O= *_i32(a,uint32(f)+4)
aU=al+aL
if aU<=de{goto f
}
df=aU+O
dg=int32(*_i8(a,uint32(df-1)))
if dg<0{goto f
}
dh= *_i32(a,uint32(l0)+4)
gO=int32(*_u8(a,uint32(dh+dg<<1)))
if gO&32==0{goto f
}
if aU==1{goto G
}
di=int32(*_i8(a,uint32(df-2)))
if di<0{goto G
}
gP=int32(*_u8(a,uint32(dh+di<<1)))
if gP&32!=0{goto f
}
G:dj=1
cN=dj
bk=r
bl=aU-dj
goto E
f:aV=int32(*_i8(a,uint32(O)))
if aV<0{bP=O
bQ=aV
goto H
}
gQ= *_i32(a,uint32(l0)+4)
aW=O
bM=aV
a2:dk=int32(*_u16(a,uint32(gQ+bM&255<<1)))
if dk&2048!=0{du=aW
goto I
}
if dk&16==0{bP=aW
bQ=bM
goto H
}
bN=aW+1
bO=int32(*_i8(a,uint32(bN)))
if 0<=bO{aW=bN
bM=bO
goto a2
}
bP=bN
bQ=bO
H:u=bP
E=bQ
d:if 0<=base.I32_extend8_s(E){goto a3
}
a4:dt=u+1
gZ=int32(*_u8(a,uint32(dt)))
u=dt
E=gZ
goto d
J:if base.I32_extend8_s(bW)<0{S=O
goto K
}
ap= *_i32(a,uint32(l0)+4)
R=O+1
dv=bW
a5:dw=dv&255
dx=int32(*_u16(a,uint32(ap+dw<<1)))
if dx&24!=16{goto a6
}
dy=int32(*_i8(a,uint32(R)))
dz=R+1
if 0<=dy{R=dz
dv=dy
goto a5
}
S=dz-1
K:dN=int32(*_i8(a,uint32(S)))
if dN<0{G=S
goto n
}
dO= *_i32(a,uint32(l0)+4)
F=S
dP=dN
a7:dQ=dO+dP&255<<1
dR=int32(*_u16(a,uint32(dQ)))
if dR&32!=0{goto a8
}
hl=int32(*_u16(a,uint32(dQ)))
if hl&775==0{goto a9
}
ba:at=F+1
L:dV=int32(*_i8(a,uint32(at)))
if 0<=dV{F=at
dP=dV
goto a7
}
G=at
n:dW=int32(*_u8(a,uint32(G)))
if dW!=58{goto M
}
hn=int32(*_u8(a,uint32(G)+1))
if hn!=58{goto M
}
dX=0
*_u8(a,uint32(G))=uint8(dX)
a1=G+2
dY=int32(*_i8(a,uint32(a1)))
if dY<dX{av=a1
goto o
}
dZ= *_i32(a,uint32(l0)+4)
H=a1
d0=dY
bb:d1=dZ+d0&255<<1
d2=int32(*_u16(a,uint32(d1)))
if d2&32!=0{goto bc
}
hp=int32(*_u16(a,uint32(d1)))
if hp&775==0{goto bd
}
be:au=H+1
N:d6=int32(*_i8(a,uint32(au)))
if 0<=d6{H=au
d0=d6
goto bb
}
av=au
o:hr=int32(*_u8(a,uint32(av)))
b6=hr
Z=S
a2=av
C=a1
bf:d7=0
if d7<=base.I32_extend8_s(b6){goto bg
}
t=a2
aw=d7
bh:ea=9151220
eb=int32(*_u8(a,uint32(C)))
if eb==0{goto bi
}
cb=C+1
aa=ea
cc=6
ax=eb
bj:ec=int32(*_u8(a,uint32(aa)))
if ax!=ec{a3=aa
a4=ax
goto p
}
if ec==0{a3=aa
a4=ax
goto p
}
if cc==0{a3=aa
a4=ax
goto p
}
cd=1
ed=aa+cd
ee=int32(*_u8(a,uint32(cb)))
if ee!=0{cb=cb+cd
aa=ed
cc=cc-cd
ax=ee
goto bj
}
a3=ed
a4=0
p:ef=a3
eg=a4
bk:hv=int32(*_u8(a,uint32(ef)))
if eg-hv==0{goto bl
}
ep=8968077
eq=int32(*_u8(a,uint32(C)))
if eq==0{goto bm
}
ch=C+1
ac=ep
ci=7
az=eq
bn:er=int32(*_u8(a,uint32(ac)))
if az!=er{a7=ac
a8=az
goto q
}
if er==0{a7=ac
a8=az
goto q
}
if ci==0{a7=ac
a8=az
goto q
}
cj=1
es=ac+cj
et=int32(*_u8(a,uint32(ch)))
if et!=0{ch=ch+cj
ac=es
ci=ci-cj
az=et
goto bn
}
a7=es
a8=0
q:eu=a7
ev=a8
bo:hx=int32(*_u8(a,uint32(eu)))
if ev-hx!=0{goto bp
}
if(aw^1)&base.B2i32(t==C+8)!=0{goto g
}
bq:aF=0
*_i32(a,uint32(b)+48)=aF
bc=9306285
Fn37763(m)
a=m.M
eU=Fn37989(m,bc,61)
a=m.M
if bc==eU{goto br
}
cn=eU-bc
h4=int32(*_u8(a,uint32(cn)+uint32(_consts[224])))
if h4!=0{aG=aF
goto h
}
co= *(*int32)(unsafe.Add(a,_consts[225]))
if co==0{aG=aF
goto h
}
eV= *_i32(a,uint32(co))
if eV==0{aG=aF
goto h
}
cp=eV
cq=co+4
bs:h5=Fn38000(m,bc,cp,cn)
a=m.M
if h5==0{goto bt
}
bu:eX= *_i32(a,uint32(cq))
if eX!=0{cp=eX
cq=cq+4
goto bs
}
aG=aF
h:cr=aG
bv:if cr==0{goto bw
}
T=cr
bx:h8=int32(*_u8(a,uint32(t)))
if h8!=61{goto by
}
eY=t+1
eZ=int32(*_i8(a,uint32(t)+1))
if eZ<0{ad=eY
goto r
}
h9= *_i32(a,uint32(l0)+4)
e0=eZ
cs=eY
bz:ia=int32(*_u16(a,uint32(h9+e0&255<<1)))
if ia&24!=16{ad=cs
goto r
}
ct=cs+1
e1=int32(*_i8(a,uint32(ct)))
if 0<=e1{e0=e1
cs=ct
goto bz
}
ad=ct
r:e2= *_i32(a,uint32(l0)+4)
cu=ad-1
bA:e3=cu+1
e4=int32(*_i8(a,uint32(e3)))
if e4<0{goto O
}
ib=int32(*_u8(a,uint32(e2+e4<<1)))
if ib&8==0{goto O
}
aH=cu
bB:if uint32(aH)<uint32(ad){goto P
}
e5=int32(*_i8(a,uint32(aH)))
if e5<0{goto P
}
e6=1
ic=int32(*_u8(a,uint32(e2+e5<<(uint(e6)%32))))
if ic&16!=0{aH=aH-e6
goto bB
}
P:id=0
*_u8(a,uint32(aH+1))=uint8(id)
ie=Fn17582(m,l0,Z,b+48,ad)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
if ie!=0{goto bC
}
fs=d
bD:j=l0
o=n
k=l2
e=b
g=fs
p=f
i=c
l=r
q=h
goto b
I:g1=0
*_u8(a,uint32(du))=uint8(g1)
g2=int32(*_u8(a,uint32(O)))
bW=g2
goto J
Q:g0=int32(*_u8(a,uint32(bV)))
u=bV
E=g0
goto d
a3:am= *_i32(a,uint32(l0)+4)
P=E&255
an=int32(*_u16(a,uint32(am+P<<1)))
if an&128!=0{du=u
goto I
}
if an&1024!=0{goto bE
}
if an&64!=0{goto bF
}
if an&32!=0{goto bG
}
if an&8!=0{bW=aV
goto J
}
goto a4
bE:Q=u
R:dl=Q+1
aX=int32(*_i8(a,uint32(Q)+1))
if 0<=aX{goto bH
}
bI:if aX&255!=P{Q=dl
goto R
}
gS=int32(*_u8(a,uint32(Q)+2))
if gS==P{Q=Q+2
goto R
}
dm=E
bJ:if dm&255==P{goto bK
}
dn=dl
bL:bV=dn
goto Q
bH:gR=int32(*_u8(a,uint32(am+aX<<1)))
if gR&8!=0{dm=aX
goto bJ
}
goto bI
bK:dn=Q+2
goto bL
bF:D=u
i:bR=D+1
ao=int32(*_i8(a,uint32(D)+1))
if ao<0{D=bR
goto i
}
gT=base.B2i32(ao&255==P)
if ao&255==P{goto S
}
do=int32(*_u16(a,uint32(am+ao<<1)))
if do&8!=0{goto S
}
if do&32==0{D=bR
goto i
}
bS=D+2
dp=int32(*_i8(a,uint32(D)+2))
if dp<0{D=bS
goto i
}
gU=int32(*_u8(a,uint32(am+dp<<1)))
if gU&8!=0{bV=bS
goto Q
}
D=bS
goto i
bM:if ao&255==P{goto bN
}
bT=bR
bO:gV=int32(*_u8(a,uint32(bT)))
u=bT
E=gV
goto d
S:goto bM
bN:bT=D+2
goto bO
bG:dq=int32(*_i8(a,uint32(u)+1))
if dq<0{goto bP
}
ds=1
gX=int32(*_u16(a,uint32(am+dq<<(uint(ds)%32))))
if gX&8!=0{goto bQ
}
bU=u+2
bR:gY=int32(*_u8(a,uint32(bU)))
u=bU
E=gY
goto d
bP:dr=u+2
gW=int32(*_u8(a,uint32(dr)))
u=dr
E=gW
goto d
bQ:bU=u+ds
goto bR
c:cN=ah
bk=r
bl=0
goto E
a6:if dx&8!=0{ah=0
goto c
}
if dw!=91{goto bS
}
bX=int32(*_i8(a,uint32(R)))
if bX<0{aY=R
b2=bX
goto T
}
bY=R
bZ=bX
bT:g3=int32(*_u16(a,uint32(ap+bZ&255<<1)))
if g3&24!=16{aY=bY
b2=bZ
goto T
}
b0=bY+1
b1=int32(*_i8(a,uint32(b0)))
if 0<=b1{bY=b0
bZ=b1
goto bT
}
aY=b0
b2=b1
T:aZ=b2
aq=aY
bU:if base.I32_extend8_s(aZ)<0{goto bV
}
z=aq
b3=aZ
bW:dA=ap+b3&255<<1
b4=int32(*_u16(a,uint32(dA)))
if b4&32!=0{goto bX
}
if b4&775==0{goto bY
}
bZ:W=z+1
U:b5=int32(*_i8(a,uint32(W)))
if 0<=b5{z=W
b3=b5
goto bW
}
as=W
X=W
Y=b5
j:dF=Y&255
if dF!=0{goto b0
}
b1:Fn17928(m)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
Fn17929(m,9130627,366,8700868)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
dG=0
Fn17930(m,14,100,dG,dG)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
j=l0
o=n
k=l2
e=b
g=d
p=f
i=c
l=r
q=h
goto b
bS:S=R-1
goto K
b2:dH=0
*_u8(a,uint32(as))=uint8(dH)
hb=Fn17582(m,l0,dH,b+44,aY)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
if hb==0{j=l0
o=n
k=l2
e=b
g=d
p=f
i=c
l=r
q=h
goto b
}
dI= *_i32(a,uint32(b)+44)
dJ=Fn17568(m,l0,dI)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
if dJ!=0{dM=dJ
goto V
}
dK=Fn17575(m,l0,dI)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
if dK!=0{dM=dK
goto V
}
Fn17928(m)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
Fn17929(m,9130627,375,8700868)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
dL=0
Fn17930(m,14,103,dL,dL)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
j=l0
o=n
k=l2
e=b
g=d
p=f
i=c
l=r
q=h
goto b
bV:as=aq
X=aq
Y=aZ
goto j
bX:dB=int32(*_i8(a,uint32(z)+1))
if dB<0{goto b3
}
dC=1
g4=int32(*_u16(a,uint32(ap+dB<<(uint(dC)%32))))
if g4&8!=0{goto b4
}
dD=z+2
b5:W=dD
goto U
b3:W=z+2
goto U
b4:dD=z+dC
goto b5
W:g6=int32(*_u16(a,uint32(dA)))
if g6&24!=16{goto b6
}
ar=z+1
b7:a0=int32(*_i8(a,uint32(ar)))
if a0<0{as=z
X=ar
Y=a0
goto j
}
dE=1
g7=int32(*_u16(a,uint32(ap+a0<<(uint(dE)%32))))
if g7&24==16{ar=ar+dE
goto b7
}
as=z
X=ar
Y=a0
goto j
bY:if b4&4096==0{goto W
}
g5= *_i32(a,uint32(cY))
if g5==0{goto W
}
goto bZ
b6:as=z
X=z
Y=b3
goto j
b0:if dF==93{goto b2
}
if X!=aq{aZ=Y
aq=X
goto bU
}
goto b1
V:hi=Fn17402(m,f,512)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
if hi==0{bm=l0
bn=n
bo=l2
bp=b
bq=d
br=f
bs=c
bt=r
bu=h
goto e
}
by=n
bz=0
c0=dM
bA=r
goto x
M:hs= *_i32(a,uint32(b)+44)
b6=dW
Z=hs
a2=G
C=S
goto bf
a8:dS=int32(*_i8(a,uint32(F)+1))
if dS<0{at=F+2
goto L
}
dT=1
hk=int32(*_u16(a,uint32(dO+dS<<(uint(dT)%32))))
if hk&8!=0{goto b8
}
dU=F+2
b9:at=dU
goto L
b8:dU=F+dT
goto b9
a9:hm= *_i32(a,uint32(l0)+12)
if hm==0{G=F
goto n
}
if dR&4096==0{G=F
goto n
}
goto ba
bc:d3=int32(*_i8(a,uint32(H)+1))
if d3<0{au=H+2
goto N
}
d4=1
ho=int32(*_u16(a,uint32(dZ+d3<<(uint(d4)%32))))
if ho&8!=0{goto ca
}
d5=H+2
cb:au=d5
goto N
ca:d5=H+d4
goto cb
bd:hq= *_i32(a,uint32(l0)+12)
if hq==0{av=H
goto o
}
if d2&4096==0{av=H
goto o
}
goto be
bg:ht= *_i32(a,uint32(l0)+4)
b7=a2
b8=b6
cc:hu=int32(*_u16(a,uint32(ht+b8&255<<1)))
if hu&24==16{goto cd
}
d8=b7
d9=b8
ce:t=d8
aw=base.B2i32(d9&255==61)
goto bh
cd:b9=b7+1
ca=int32(*_i8(a,uint32(b9)))
if 0<=ca{b7=b9
b8=ca
goto cc
}
d8=b9
d9=ca
goto ce
k:fx= *_i32(a,uint32(l0)+4)
cJ=y-1
cf:fy=cJ+1
fz=int32(*_i8(a,uint32(fy)))
if fz<0{goto X
}
jf=int32(*_u8(a,uint32(fx+fz<<1)))
if jf&8==0{goto X
}
aI=cJ
cg:if uint32(aI)<uint32(y){goto Y
}
fA=int32(*_i8(a,uint32(aI)))
if fA<0{goto Y
}
fB=1
jg=int32(*_u8(a,uint32(fx+fA<<(uint(fB)%32))))
if jg&16!=0{aI=aI-fB
goto cg
}
Y:jh=0
*_u8(a,uint32(aI+1))=uint8(jh)
fC=58
fD=Fn37989(m,y,fC)
a=m.M
ji=int32(*_u8(a,uint32(fD)))
if ji==fC{goto ch
}
U=0
ci:if U==0{goto Z
}
if y==U{goto Z
}
jj=int32(*_u8(a,uint32(U)+1))
if jj!=0{goto cj
}
Z:Fn17928(m)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
Fn17929(m,9130627,405,8700868)
a=m.M
jl=m.ExcPending
if jl!=0{goto a
}
fE=0
Fn17930(m,14,122,fE,fE)
a=m.M
jm=m.ExcPending
if jm!=0{goto a
}
j=l0
o=n
k=l2
e=b
g=d
p=f
i=c
l=r
q=h
goto b
aa:ft=t+1
fu=int32(*_i8(a,uint32(t)+1))
if fu<0{y=ft
goto k
}
jd= *_i32(a,uint32(l0)+4)
fv=fu
cH=ft
ck:je=int32(*_u16(a,uint32(jd+fv&255<<1)))
if je&24!=16{y=cH
goto k
}
cI=cH+1
fw=int32(*_i8(a,uint32(cI)))
if 0<=fw{fv=fw
cH=cI
goto ck
}
y=cI
goto k
g:Fn17928(m)
a=m.M
ja=m.ExcPending
if ja!=0{goto a
}
Fn17929(m,9130627,524,8700868)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
*_i32(a,uint32(b)+32)=t
Fn17930(m,14,101,8607280,b+32)
a=m.M
jc=m.ExcPending
if jc!=0{goto a
}
j=l0
o=n
k=l2
e=b
g=d
p=f
i=c
l=r
q=h
goto b
bi:ef=ea
eg=0
goto bk
bl:eh=C+7
if eh==t{goto cl
}
if aw!=0{goto aa
}
y=t
goto k
cm:ei=8968077
ej=int32(*_u8(a,uint32(eh)))
if ej==0{goto cn
}
ce=C+8
ab=ei
cf=7
ay=ej
co:ek=int32(*_u8(a,uint32(ab)))
if ay!=ek{a5=ab
a6=ay
goto s
}
if ek==0{a5=ab
a6=ay
goto s
}
if cf==0{a5=ab
a6=ay
goto s
}
cg=1
el=ab+cg
em=int32(*_u8(a,uint32(ce)))
if em!=0{ce=ce+cg
ab=el
cf=cf-cg
ay=em
goto co
}
a5=el
a6=0
s:en=a5
eo=a6
cp:hw=int32(*_u8(a,uint32(en)))
if eo-hw!=0{goto g
}
if t!=C+15{goto bq
}
goto g
cl:if aw==0{goto cm
}
goto aa
cn:en=ei
eo=0
goto cp
bm:eu=ep
ev=0
goto bo
bp:if aw==0{goto g
}
ew=0
*_u8(a,uint32(a2))=uint8(ew)
ex=t+1
ey=int32(*_i8(a,uint32(t)+1))
if ey<ew{aA=ex
goto ab
}
hy= *_i32(a,uint32(l0)+4)
ez=ey
ck=ex
cq:hz=int32(*_u16(a,uint32(hy+ez&255<<1)))
if hz&24!=16{aA=ck
goto ab
}
cl=ck+1
eA=int32(*_i8(a,uint32(cl)))
if 0<=eA{ez=eA
ck=cl
goto cq
}
aA=cl
ab:eB= *_i32(a,uint32(l0)+4)
cm=aA-1
cr:eC=cm+1
eD=int32(*_i8(a,uint32(eC)))
if eD<0{goto ac
}
hA=int32(*_u8(a,uint32(eB+eD<<1)))
if hA&8==0{goto ac
}
aB=cm
cs:if uint32(aB)<uint32(aA){goto ad
}
eE=int32(*_i8(a,uint32(aB)))
if eE<0{goto ad
}
eF=1
hB=int32(*_u8(a,uint32(eB+eE<<(uint(eF)%32))))
if hB&16!=0{aB=aB-eF
goto cs
}
ad:hC=0
*_u8(a,uint32(aB+1))=uint8(hC)
A=Fn18826(m,12,9130627,533)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
if A==0{j=l0
o=n
k=l2
e=b
g=d
p=f
i=c
l=r
q=h
goto b
}
eG=Fn18840(m,C,9130627,535)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
eH=0
*_i32(a,uint32(A)+8)=eH
*_i32(a,uint32(A)+4)=eG
if eG==eH{goto ct
}
hF=Fn17582(m,l0,Z,A+8,aA)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
if hF==0{goto cu
}
hH= *_i32(a,uint32(b)+44)
hI=Fn37990(m,Z,hH)
a=m.M
if hI==0{a9=c0
goto t
}
eI=Fn17568(m,l0,Z)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
if eI!=0{a9=eI
goto t
}
eJ=Fn17575(m,l0,Z)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
if eJ!=0{a9=eJ
goto t
}
Fn17928(m)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
Fn17929(m,9130627,548,8700868)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
eK=0
Fn17930(m,14,103,eK,eK)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
j=l0
o=n
k=l2
e=b
g=d
p=f
i=A
l=r
q=h
goto b
ac:cm=eC
goto cr
ct:j=l0
o=n
k=l2
e=b
g=d
p=f
i=A
l=r
q=h
goto b
cu:j=l0
o=n
k=l2
e=b
g=d
p=f
i=A
l=r
q=h
goto b
t:eL=0
hO= *_i32(a,uint32(a9))
*_i32(a,uint32(A))=hO
I= *_i32(a,uint32(a9)+8)
hP=Fn19448(m,I,A)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
if hP==0{eS=eL
goto cv
}
hR= *_i32(a,uint32(l0)+8)
aC=Fn18714(m,hR,A)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
if aC!=0{goto cw
}
cx:eS=1
cv:if eS!=0{ah=eL
goto c
}
Fn17928(m)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
Fn17929(m,9130627,554,8700868)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
eT=0
Fn17930(m,14,524302,eT,eT)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
j=l0
o=n
k=l2
e=b
g=d
p=f
i=A
l=r
q=h
goto b
cw:eM=0
if I==eM{goto u
}
aD= *_i32(a,uint32(I))
if aD<=0{goto u
}
hT= *_i32(a,uint32(I)+4)
aE=hT
ba=aD<<2-4
bb=eM
cy:hU= *_i32(a,uint32(aE))
if aC==hU{goto cz
}
eQ=4
eR=bb+1
if aD!=eR{aE=aE+eQ
ba=ba-eQ
bb=eR
goto cy
}
u:hW= *_i32(a,uint32(aC)+4)
Fn18829(m,hW,9128498,59)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
hY= *_i32(a,uint32(aC)+8)
Fn18829(m,hY,9128498,60)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
Fn18829(m,aC,9128498,61)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
goto cx
cz:if bb!=aD-1{goto cA
}
eO=aD
eP=bb
cB: *_i32(a,uint32(I))=eP
hV= *_i32(a,uint32(I)+8)
*_i32(a,uint32(I)+8)=base.B2i32(hV!=0)|base.B2i32(eO<3)
goto u
cA:if ba!=0{goto cC
}
cD:eN= *_i32(a,uint32(I))
eO=eN
eP=eN-1
goto cB
cC:base.MemoryCopy(m,aE,aE+4,ba)
goto cD
br:cr=0
goto bv
cE:aG=eW+1
goto h
bt:eW=cp+cn
h6=int32(*_u8(a,uint32(eW)))
if h6==61{goto cE
}
goto bu
bw:h7= *_i32(a,uint32(l0)+20)
T=h7
goto bx
by:ad=t
goto r
O:cu=e3
goto bA
bC:B= *_i32(a,uint32(b)+48)
if T==0{goto cF
}
ih=int32(*_u8(a,uint32(B)))
if ih==47{goto cG
}
ii=Fn37997(m,T)
a=m.M
ij=Fn37997(m,B)
a=m.M
v=ii+ij+2
w=Fn18826(m,v,9130627,471)
a=m.M
ik=m.ExcPending
if ik!=0{goto a
}
if w==0{goto cH
}
if 2<=uint32(v){goto cI
}
if v==0{fa=T
goto cJ
}
cv=w
cw=T
ae:im=0
*_u8(a,uint32(cv))=uint8(im)
fa=cw
cJ:in=Fn37997(m,fa)
a=m.M
io=int32(*_u8(a,uint32(w)))
if io!=0{goto cK
}
cL:bf=9440401
fb=0
if v==fb{goto cM
}
ae=fb
cN:fc=w+ae
ir=int32(*_u8(a,uint32(fc)))
if ir==0{goto cO
}
fd=ae+1
if v!=fd{ae=fd
goto cN
}
cA=bf
af:it=Fn37997(m,cA)
a=m.M
cP:fh=0
if v==fh{goto cQ
}
ag=fh
cR:fi=w+ag
iu=int32(*_u8(a,uint32(fi)))
if iu==0{goto cS
}
fj=ag+1
if v!=fj{ag=fj
goto cR
}
cD=B
ag:iw=Fn37997(m,cD)
a=m.M
Fn18829(m,B,9130627,481)
a=m.M
ix=m.ExcPending
if ix!=0{goto a
}
x=w
ah:iy= *_i32(a,uint32(cZ))
if iy==0{goto ai
}
iz=int32(*_u8(a,uint32(x)))
if iz==47{goto ai
}
Fn17928(m)
a=m.M
iA=m.ExcPending
if iA!=0{goto a
}
Fn17929(m,9130627,488,8700868)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
fo=0
Fn17930(m,14,125,fo,fo)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
Fn18829(m,x,9130627,489)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
j=l0
o=n
k=l2
e=b
g=d
p=f
i=c
l=r
q=h
goto b
cF:x=B
goto ah
cG:x=B
goto ah
cH:Fn18829(m,B,9130627,473)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
j=l0
o=n
k=l2
e=b
g=d
p=f
i=c
l=r
q=h
goto b
cI:bd=0
cT:e7=w+bd
e8=T+bd
e9=int32(*_u8(a,uint32(e8)))
if e9==0{goto cU
}
*_u8(a,uint32(e7))=uint8(e9)
be=bd+1
if v-1!=be{bd=be
goto cT
}
cv=w+be
cw=T+be
goto ae
cU:cv=e7
cw=e8
goto ae
cK:ip=Fn37997(m,w)
a=m.M
iq=int32(*_u8(a,uint32(ip+w-1)))
if iq==47{goto cP
}
goto cL
cM:cA=bf
goto af
cO:if ae==v-1{goto cV
}
fe=w+ae
af=0
cW:ff=af+fe
fg=int32(*_u8(a,uint32(af)+uint32(_consts[226])))
if fg==0{goto cX
}
*_u8(a,uint32(ff))=uint8(fg)
cx=af+1
if ae^-1+v!=cx{af=cx
goto cW
}
cy=af+9440402
cz=cx+fe
aj:is=0
*_u8(a,uint32(cz))=uint8(is)
cA=cy
goto af
cV:cy=bf
cz=fc
goto aj
cX:cy=bf+af
cz=ff
goto aj
cQ:cD=B
goto ag
cS:if ag==v-1{goto cY
}
fk=w+ag
bg=0
cZ:fl=bg+fk
fm=B+bg
fn=int32(*_u8(a,uint32(fm)))
if fn==0{goto c0
}
*_u8(a,uint32(fl))=uint8(fn)
bh=bg+1
if ag^-1+v!=bh{bg=bh
goto cZ
}
cB=B+bh
cC=bh+fk
ak:iv=0
*_u8(a,uint32(cC))=uint8(iv)
cD=cB
goto ag
cY:cB=B
cC=fi
goto ak
c0:cB=fm
cC=fl
goto ak
ai:fp=b+36
iE=m.G0
J=iE-176
m.G0=J
iF=Fn14104(m,x,J+32)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
if iF<0{goto c1
}
iL= *_i32(a,uint32(J)+56)
if iL&61440==16384{goto c2
}
iR=Fn17250(m,x,8685424)
a=m.M
iS=m.ExcPending
if iS!=0{goto a
}
K=iR
l:m.G0=J+176
iT= *_i32(a,uint32(b)+40)
if iT!=x{goto c3
}
c4:if K!=0{goto c5
}
cF=n
cG=d
c6:i3=Fn17402(m,f,512)
a=m.M
i4=m.ExcPending
if i4!=0{goto a
}
if i3==0{bm=l0
bn=cF
bo=l2
bp=b
bq=cG
br=f
bs=c
bt=r
bu=h
goto e
}
by=cF
bz=0
d=cG
bA=r
goto x
c1:Fn17928(m)
a=m.M
iH=m.ExcPending
if iH!=0{goto a
}
Fn17929(m,9130627,806,8968035)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
*_i32(a,uint32(J))=x
iJ= *(*int32)(unsafe.Add(a,_consts[79]))
Fn17930(m,2,iJ,9519736,J)
a=m.M
iK=m.ExcPending
if iK!=0{goto a
}
K=0
goto l
c2:iM= *_i32(a,uint32(fp))
if iM!=0{goto c7
}
fq=Fn17581(m,x,fp)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
if fq==0{goto c8
}
*_i32(a,uint32(b+40))=x
K=fq
goto l
c7:Fn17928(m)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
Fn17929(m,9130627,813,8968035)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
*_i32(a,uint32(J)+16)=x
Fn17930(m,14,111,8635152,J+16)
a=m.M
iP=m.ExcPending
if iP!=0{goto a
}
K=0
goto l
c8:K=0
goto l
c3:Fn18829(m,x,9130627,498)
a=m.M
iU=m.ExcPending
if iU!=0{goto a
}
goto c4
c9:Fn17928(m)
a=m.M
i5=m.ExcPending
if i5!=0{goto a
}
Fn17929(m,9130627,515,8700868)
a=m.M
i6=m.ExcPending
if i6!=0{goto a
}
fr=0
Fn17930(m,14,524303,fr,fr)
a=m.M
i7=m.ExcPending
if i7!=0{goto a
}
i8=Fn17198(m,K)
a=m.M
i9=m.ExcPending
if i9!=0{goto a
}
fs=bj
goto bD
c5:if d!=0{bj=d
goto al
}
bi=Fn19435(m)
a=m.M
iV=m.ExcPending
if iV!=0{goto a
}
if bi!=0{goto da
}
db:if bi!=0{bj=bi
goto al
}
Fn17928(m)
a=m.M
iW=m.ExcPending
if iW!=0{goto a
}
Fn17929(m,9130627,509,8700868)
a=m.M
iX=m.ExcPending
if iX!=0{goto a
}
cE=0
Fn17930(m,14,524303,cE,cE)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
iZ=Fn17198(m,K)
a=m.M
i0=m.ExcPending
if i0!=0{goto a
}
j=l0
o=n
k=l2
e=b
g=cE
p=f
i=c
l=r
q=h
goto b
al:i1=Fn19448(m,bj,n)
a=m.M
i2=m.ExcPending
if i2!=0{goto a
}
if i1==0{goto c9
}
cF=K
cG=bj
goto c6
da: *_i32(a,uint32(bi)+24)=11100
goto db
X:cJ=fy
goto cf
cj:fF=1
fG=U+fF
jn=0
*_u8(a,uint32(U))=uint8(jn)
fH= *_i32(a,uint32(l0)+4)
cK=y-fF
dc:fI=cK+1
fJ=int32(*_i8(a,uint32(fI)))
if fJ<0{goto am
}
jo=int32(*_u8(a,uint32(fH+fJ<<1)))
if jo&8==0{goto am
}
aJ=cK
dd:if uint32(aJ)<uint32(y){goto an
}
fK=int32(*_i8(a,uint32(aJ)))
if fK<0{goto an
}
fL=1
jp=int32(*_u8(a,uint32(fH+fK<<(uint(fL)%32))))
if jp&16!=0{aJ=aJ-fL
goto dd
}
an:jq=0
*_u8(a,uint32(aJ+1))=uint8(jq)
fM=int32(*_i8(a,uint32(U)+1))
if fM<0{aK=fG
goto ao
}
jr= *_i32(a,uint32(l0)+4)
cL=fG
fN=fM
de:js=int32(*_u16(a,uint32(jr+fN&255<<1)))
if js&24!=16{aK=cL
goto ao
}
cM=cL+1
fO=int32(*_i8(a,uint32(cM)))
if 0<=fO{cL=cM
fN=fO
goto de
}
aK=cM
ao:jt=Fn37990(m,y,9017069)
a=m.M
if jt==0{goto df
}
jw=Fn37990(m,y,8827018)
a=m.M
if jw==0{goto dg
}
fP=0
jz=Fn37990(m,y,8651593)
a=m.M
if jz!=0{ah=fP
goto c
}
jA= *_i32(a,uint32(l0)+20)
Fn18829(m,jA,9130627,427)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
fQ=Fn18840(m,aK,9130627,428)
a=m.M
jC=m.ExcPending
if jC!=0{goto a
}
*_i32(a,uint32(l0)+20)=fQ
if fQ!=0{ah=fP
goto c
}
j=l0
o=n
k=l2
e=b
g=d
p=f
i=c
l=r
q=h
goto b
ch:U=fD
goto ci
am:cK=fI
goto dc
df:ju=Fn17585(m,aK,cY)
a=m.M
jv=m.ExcPending
if jv!=0{goto a
}
if ju!=0{ah=0
goto c
}
j=l0
o=n
k=l2
e=b
g=d
p=f
i=c
l=r
q=h
goto b
dg:jx=Fn17585(m,aK,cZ)
a=m.M
jy=m.ExcPending
if jy!=0{goto a
}
if jx!=0{ah=0
goto c
}
j=l0
o=n
k=l2
e=b
g=d
p=f
i=c
l=r
q=h
goto b
ay:fT= -1
goto az
aA:fU=o
dh:cO=0
if g==cO{cQ=cO
goto ap
}
cP= *_i32(a,uint32(g))
if cP==0{cQ=cO
goto ap
}
fV=cP-1
*_i32(a,uint32(g))=fV
jP= *_i32(a,uint32(g)+8)
*_i32(a,uint32(g)+8)=base.B2i32(jP!=0)|base.B2i32(cP<3)
jQ= *_i32(a,uint32(g)+4)
jR= *_i32(a,uint32(jQ+fV<<2))
cQ=jR
ap:Fn17200(m,fU)
a=m.M
jS=m.ExcPending
if jS!=0{goto a
}
if g==0{goto di
}
jT= *_i32(a,uint32(g))
fW=jT
dj:if 0<fW{fU=cQ
goto dh
}
goto aB
di:fW= -1
goto dj
aC:cR=e+36
if cR==0{goto aq
}
fX= *_i32(a,uint32(cR))
if fX==0{goto aq
}
jY= *_i32(a,uint32(fX))
jZ=Fn37725(m,jY)
a=m.M
j0= *_i32(a,uint32(cR))
Fn38023(m,j0)
a=m.M
switch jZ+1{case 0:goto ar
case 1:goto ar
default:}
aq: *(*int32)(unsafe.Add(a,_consts[79]))=28
ar:goto aD
aE: *_i32(a,uint32(k))=l
goto aF
aG:j4=m.G0
ai=j4-32
m.G0=ai
fZ= *(*int32)(unsafe.Add(a,_consts[227]))
if fZ==0{goto dk
}
f1=fZ
dl:j5= *_i32(a,uint32(f1)+8)
j6=m.T0[j5].(func(*base.Module,int32)int32)(m,ai+4)
a=m.M
j7=m.ExcPending
if j7!=0{goto a
}
*_i32(a,uint32(ai)+12)=fY
j8= *_i32(a,uint32(ai)+4)
j9= *_i32(a,uint32(j8)+16)
ka=m.T0[j9].(func(*base.Module,int32)int32)(m,ai+4)
a=m.M
kb=m.ExcPending
if kb!=0{goto a
}
m.G0=ai+32
*_i32(a,uint32(j)+8)=0
goto aH
dk:f0=27910572
*(*int32)(unsafe.Add(a,_consts[227]))=f0
f1=f0
goto dl
}
func Fn20516(m*base.Module,l0 int32,l1 int32,l2 int32){e:=m.M
var dN,dO,dP,dQ,dR,j,dx,n,o,p,aq,bu,bv,k,l,d int32
var q,bw,r,bx,by,bz,bA,bB,bC,bD,bE,bF,ar,c,s,t int32
var bG,as,bH,at,bI,bJ,bK,bL,bM,dy,bN,u,v,w,x,y int32
var z,bO,au,bP,av,bQ,dz,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,aw,bR,al,am,an int32
var ao,bS,bT,dA,dB,ap,bU,ax,a,f,bV,b,ay,az,bW,aA int32
var bX,bY,aB,aC,bZ,b0,aD,aE,b1,aF,b2,b3,aG,aH,b4,b5 int32
var aI,aJ,b6,aK,b7,b8,aL,aM,b9,ca,aN,aO,aP,cb,cc,cd int32
var ce,cf,cg,g,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs int32
var ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI int32
var cJ,cK,cL,cM,cN,cO,cP,cQ,aQ,aR,cR,aS,h,aT,aU,aV int32
var aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb int32
var bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br int32
var bs,cS,bt,cT,cU,i,cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4 int32
var c5,c6,c7,c8,c9,da,db,dc,dd,de,df,dg,dh,di,dj,dk int32
var dl,dm,dn,do,dC,dp,dD,dq,dr,ds,dE,dF,dt,du,dG,dH int32
var dv,dw,dI,dJ,dK,dL,dM int32
dN= *(*int32)(unsafe.Add(e,uint32(l0)+16))
dO= *(*int32)(unsafe.Add(e,uint32(l0)+12))
dP= *(*int32)(unsafe.Add(e,uint32(l0)+8))
dQ= *(*int32)(unsafe.Add(e,uint32(l0)+4))
dR= *(*int32)(unsafe.Add(e,uint32(l0)))
j=l1
dx=l2
n=dP
o=dO
p=dR
aq=dQ
bu=dN
for{bv= *(*int32)(unsafe.Add(e,uint32(j+60)))
k=16
l= -16711936
d=8
q=int32(uint32((bv^base.I32_rotr(bv,k))&l)>>(uint(d)%32))^base.I32_rotr(bv,d)
bw= *(*int32)(unsafe.Add(e,uint32(j+52)))
r=int32(uint32((bw^base.I32_rotr(bw,k))&l)>>(uint(d)%32))^base.I32_rotr(bw,d)
bx= *(*int32)(unsafe.Add(e,uint32(j+28)))
by=int32(uint32((bx^base.I32_rotr(bx,k))&l)>>(uint(d)%32))^base.I32_rotr(bx,d)
bz= *(*int32)(unsafe.Add(e,uint32(j+20)))
bA=int32(uint32((bz^base.I32_rotr(bz,k))&l)>>(uint(d)%32))^base.I32_rotr(bz,d)
bB= *(*int32)(unsafe.Add(e,uint32(j+k)))
bC=int32(uint32((bB^base.I32_rotr(bB,k))&l)>>(uint(d)%32))^base.I32_rotr(bB,d)
bD= *(*int32)(unsafe.Add(e,uint32(j+d)))
bE=int32(uint32((bD^base.I32_rotr(bD,k))&l)>>(uint(d)%32))^base.I32_rotr(bD,d)
bF= *(*int32)(unsafe.Add(e,uint32(j+40)))
ar=int32(uint32((bF^base.I32_rotr(bF,k))&l)>>(uint(d)%32))^base.I32_rotr(bF,d)
c=1
s=base.I32_rotl(bC^bE^ar^q,c)
t=base.I32_rotl(by^bA^r^s,c)
bG= *(*int32)(unsafe.Add(e,uint32(j+48)))
as=int32(uint32((bG^base.I32_rotr(bG,k))&l)>>(uint(d)%32))^base.I32_rotr(bG,d)
bH= *(*int32)(unsafe.Add(e,uint32(j+36)))
at=int32(uint32((bH^base.I32_rotr(bH,k))&l)>>(uint(d)%32))^base.I32_rotr(bH,d)
bI= *(*int32)(unsafe.Add(e,uint32(j+24)))
bJ=int32(uint32((bI^base.I32_rotr(bI,k))&l)>>(uint(d)%32))^base.I32_rotr(bI,d)
bK= *(*int32)(unsafe.Add(e,uint32(j+12)))
bL=int32(uint32((bK^base.I32_rotr(bK,k))&l)>>(uint(d)%32))^base.I32_rotr(bK,d)
bM= *(*int32)(unsafe.Add(e,uint32(j+4)))
dy=int32(uint32((bM^base.I32_rotr(bM,k))&l)>>(uint(d)%32))^base.I32_rotr(bM,d)
bN= *(*int32)(unsafe.Add(e,uint32(j+56)))
u=int32(uint32((bN^base.I32_rotr(bN,k))&l)>>(uint(d)%32))^base.I32_rotr(bN,d)
v=base.I32_rotl(bL^dy^at^u,c)
w=base.I32_rotl(bJ^bC^as^v,c)
x=base.I32_rotl(at^by^q^w,c)
y=base.I32_rotl(as^ar^s^x,c)
z=base.I32_rotl(q^r^t^y,c)
bO= *(*int32)(unsafe.Add(e,uint32(j+44)))
au=int32(uint32((bO^base.I32_rotr(bO,k))&l)>>(uint(d)%32))^base.I32_rotr(bO,d)
bP= *(*int32)(unsafe.Add(e,uint32(j+32)))
av=int32(uint32((bP^base.I32_rotr(bP,k))&l)>>(uint(d)%32))^base.I32_rotr(bP,d)
bQ= *(*int32)(unsafe.Add(e,uint32(j)))
dz=int32(uint32((bQ^base.I32_rotr(bQ,k))&l)>>(uint(d)%32))^base.I32_rotr(bQ,d)
A=base.I32_rotl(bE^dz^av^r,c)
B=base.I32_rotl(A^(bA^bL^au),c)
C=base.I32_rotl(av^bJ^u^B,c)
D=base.I32_rotl(au^at^v^C,c)
E=base.I32_rotl(D^(u^as^w),c)
F=base.I32_rotl(E^(q^v^x),c)
G=base.I32_rotl(s^w^y^F,c)
H=base.I32_rotl(G^(t^x^z),c)
I=base.I32_rotl(ar^av^A^t,c)
J=base.I32_rotl(I^(r^au^B),c)
K=base.I32_rotl(J^(u^A^C),c)
L=base.I32_rotl(K^(v^B^D),c)
N=base.I32_rotl(L^(w^C^E),c)
O=base.I32_rotl(N^(x^D^F),c)
P=base.I32_rotl(O^(y^E^G),c)
Q=base.I32_rotl(z^F^H^P,c)
R=base.I32_rotl(s^A^I^z,c)
S=base.I32_rotl(R^(t^B^J),c)
T=base.I32_rotl(y^I^R^H,c)
U=base.I32_rotl(S^(z^J)^T,c)
V=base.I32_rotl(G^R^T^Q,c)
W=base.I32_rotl(V^(H^S^U),c)
X=base.I32_rotl(C^I^K^S,c)
Y=base.I32_rotl(X^(D^J^L),c)
Z=base.I32_rotl(Y^(E^K^N),c)
aa=base.I32_rotl(Z^(F^L^O),c)
ab=base.I32_rotl(aa^(G^N^P),c)
ac=base.I32_rotl(ab^(H^O^Q),c)
ad=base.I32_rotl(ac^(P^T^V),c)
ae=base.I32_rotl(Q^U^W^ad,c)
af=base.I32_rotl(K^R^X^U,c)
ag=base.I32_rotl(af^(L^S^Y),c)
ah=base.I32_rotl(ag^(N^X^Z),c)
ai=base.I32_rotl(ah^(O^Y^aa),c)
aj=base.I32_rotl(ai^(P^Z^ab),c)
ak=base.I32_rotl(aj^(Q^aa^ac),c)
aw=base.I32_rotl(V^ab^ad^ak,c)
bR=base.I32_rotl(aw^(W^ac^ae),c)
al=base.I32_rotl(T^X^af^W,c)
am=base.I32_rotl(al^(U^Y^ag),c)
an=base.I32_rotl(am^(Z^af^ah),c)
ao=base.I32_rotl(an^(aa^ag^ai),c)
bS=base.I32_rotl(ao^(ab^ah^aj),c)
bT=base.I32_rotl(bS^(ac^ai^ak),c)
dA=base.I32_rotl(bT^(ad^aj^aw),c)
dB=base.I32_rotl(ae^ak^bR^dA,c)
ap=base.I32_rotl(V^af^al^ae,c)
bU=base.I32_rotl(ap^(ad^al)^bR,c)
ax=base.I32_rotl(W^ag^am^ap,c)
a=5
f=1518500249
bV=bu+base.I32_rotl(p,a)+((n^o)&aq^o)+dz+f
b=30
ay=base.I32_rotl(bV,b)
az=base.I32_rotl(aq,b)
bW=o+((az^n)&p^n)+dy+base.I32_rotl(bV,a)+f
aA=base.I32_rotl(p,b)
bX=n+(bV&(az^aA)^az)+bE+base.I32_rotl(bW,a)+f
bY=az+(bW&(ay^aA)^aA)+bL+base.I32_rotl(bX,a)+f
aB=base.I32_rotl(bX,b)
aC=base.I32_rotl(bW,b)
bZ=aA+(bX&(ay^aC)^ay)+bC+base.I32_rotl(bY,a)+f
b0=bA+(ay+(bY&(aB^aC)^aC))+base.I32_rotl(bZ,a)+f
aD=base.I32_rotl(b0,b)
aE=base.I32_rotl(bY,b)
b1=aC+(bZ&(aB^aE)^aB)+bJ+base.I32_rotl(b0,a)+f
aF=base.I32_rotl(bZ,b)
b2=aB+(b0&(aE^aF)^aE)+by+base.I32_rotl(b1,a)+f
b3=aE+(b1&(aD^aF)^aF)+av+base.I32_rotl(b2,a)+f
aG=base.I32_rotl(b2,b)
aH=base.I32_rotl(b1,b)
b4=aF+(b2&(aH^aD)^aD)+at+base.I32_rotl(b3,a)+f
b5=ar+(aD+(b3&(aG^aH)^aH))+base.I32_rotl(b4,a)+f
aI=base.I32_rotl(b5,b)
aJ=base.I32_rotl(b3,b)
b6=aH+(b4&(aJ^aG)^aG)+au+base.I32_rotl(b5,a)+f
aK=base.I32_rotl(b4,b)
b7=aG+(b5&(aJ^aK)^aJ)+as+base.I32_rotl(b6,a)+f
b8=aJ+(b6&(aI^aK)^aK)+r+base.I32_rotl(b7,a)+f
aL=base.I32_rotl(b7,b)
aM=base.I32_rotl(b6,b)
b9=aK+(b7&(aI^aM)^aI)+u+base.I32_rotl(b8,a)+f
ca=q+(aI+(b8&(aL^aM)^aM))+base.I32_rotl(b9,a)+f
aN=base.I32_rotl(ca,b)
aO=base.I32_rotl(b9,b)
aP=base.I32_rotl(b8,b)
cb=A+aM+(b9&(aL^aP)^aL)+base.I32_rotl(ca,a)+f
cc=aL+v+(ca&(aO^aP)^aP)+base.I32_rotl(cb,a)+f
cd=base.I32_rotl(cc,b)
ce=base.I32_rotl(cb,b)
cf=s+aP+(cb&(aN^aO)^aO)+base.I32_rotl(cc,a)+f
cg=aO+B+(cc&(aN^ce)^aN)+base.I32_rotl(cf,a)+f
g=1859775393
ch=w+aN+(cd^ce^cf)+base.I32_rotl(cg,a)+g
ci=base.I32_rotl(ch,b)
cj=base.I32_rotl(cg,b)
ck=base.I32_rotl(cf,b)
cl=t+ce+(ck^cd^cg)+base.I32_rotl(ch,a)+g
cm=cd+C+(cj^ck^ch)+base.I32_rotl(cl,a)+g
cn=base.I32_rotl(cm,b)
co=base.I32_rotl(cl,b)
cp=ck+x+(ci^cj^cl)+base.I32_rotl(cm,a)+g
cq=cj+I+(ci^co^cm)+base.I32_rotl(cp,a)+g
cr=D+ci+(cn^co^cp)+base.I32_rotl(cq,a)+g
cs=base.I32_rotl(cr,b)
ct=base.I32_rotl(cq,b)
cu=base.I32_rotl(cp,b)
cv=co+y+(cu^cn^cq)+base.I32_rotl(cr,a)+g
cw=cn+J+(ct^cu^cr)+base.I32_rotl(cv,a)+g
cx=base.I32_rotl(cw,b)
cy=base.I32_rotl(cv,b)
cz=cu+E+(cs^ct^cv)+base.I32_rotl(cw,a)+g
cA=ct+z+(cs^cy^cw)+base.I32_rotl(cz,a)+g
cB=K+cs+(cx^cy^cz)+base.I32_rotl(cA,a)+g
cC=base.I32_rotl(cB,b)
cD=base.I32_rotl(cA,b)
cE=base.I32_rotl(cz,b)
cF=cy+F+(cE^cx^cA)+base.I32_rotl(cB,a)+g
cG=cx+R+(cD^cE^cB)+base.I32_rotl(cF,a)+g
cH=base.I32_rotl(cG,b)
cI=base.I32_rotl(cF,b)
cJ=cE+L+(cC^cD^cF)+base.I32_rotl(cG,a)+g
cK=cD+G+(cC^cI^cG)+base.I32_rotl(cJ,a)+g
cL=S+cC+(cH^cI^cJ)+base.I32_rotl(cK,a)+g
cM=base.I32_rotl(cL,b)
cN=base.I32_rotl(cJ,b)
cO=cI+N+(cN^cH^cK)+base.I32_rotl(cL,a)+g
cP=base.I32_rotl(cK,b)
cQ=cH+H+(cN^cP^cL)+base.I32_rotl(cO,a)+g
aQ=X+cN+(cO^(cM^cP))+base.I32_rotl(cQ,a)+g
aR=base.I32_rotl(cQ,b)
cR=base.I32_rotl(cO,b)
aS=cP+O+(cM^cR^cQ)+base.I32_rotl(aQ,a)+g
h=1894007588
aT=T+cM+((aQ|aR)&cR|aQ&aR)+base.I32_rotl(aS,a)-h
aU=base.I32_rotl(aT,b)
aV=base.I32_rotl(aQ,b)
aW=cR+Y+((aV|aS)&aR|aV&aS)+base.I32_rotl(aT,a)-h
aX=base.I32_rotl(aS,b)
aY=aR+P+((aX|aT)&aV|aX&aT)+base.I32_rotl(aW,a)-h
aZ=U+aV+((aW|aU)&aX|aU&aW)+base.I32_rotl(aY,a)-h
a0=base.I32_rotl(aY,b)
a1=base.I32_rotl(aW,b)
a2=aX+Z+((aY|a1)&aU|aY&a1)+base.I32_rotl(aZ,a)-h
a3=Q+aU+((aZ|a0)&a1|aZ&a0)+base.I32_rotl(a2,a)-h
a4=base.I32_rotl(a3,b)
a5=base.I32_rotl(aZ,b)
a6=a1+af+((a2|a5)&a0|a2&a5)+base.I32_rotl(a3,a)-h
a7=base.I32_rotl(a2,b)
a8=a0+aa+((a7|a3)&a5|a7&a3)+base.I32_rotl(a6,a)-h
a9=V+a5+((a6|a4)&a7|a4&a6)+base.I32_rotl(a8,a)-h
ba=base.I32_rotl(a8,b)
bb=base.I32_rotl(a6,b)
bc=a7+ag+((a8|bb)&a4|a8&bb)+base.I32_rotl(a9,a)-h
bd=ab+a4+((a9|ba)&bb|a9&ba)+base.I32_rotl(bc,a)-h
be=base.I32_rotl(bd,b)
bf=base.I32_rotl(a9,b)
bg=bb+W+((bc|bf)&ba|bc&bf)+base.I32_rotl(bd,a)-h
bh=base.I32_rotl(bc,b)
bi=ba+ah+((bh|bd)&bf|bh&bd)+base.I32_rotl(bg,a)-h
bj=ac+bf+((bg|be)&bh|be&bg)+base.I32_rotl(bi,a)-h
bk=base.I32_rotl(bi,b)
bl=base.I32_rotl(bg,b)
bm=bh+al+((bi|bl)&be|bi&bl)+base.I32_rotl(bj,a)-h
bn=ai+be+((bj|bk)&bl|bj&bk)+base.I32_rotl(bm,a)-h
bo=base.I32_rotl(bn,b)
bp=base.I32_rotl(bj,b)
bq=base.I32_rotl(bm,b)
br=bl+ad+((bm|bp)&bk|bm&bp)+base.I32_rotl(bn,a)-h
bs=bk+am+(bp&(bn|bq)|bn&bq)+base.I32_rotl(br,a)-h
cS=base.I32_rotl(bs,b)
bt=base.I32_rotl(br,b)
cT=bp+aj+((br|bo)&bq|br&bo)+base.I32_rotl(bs,a)-h
cU=bq+ae+((bs|bt)&bo|bs&bt)+base.I32_rotl(cT,a)-h
i=899497514
cV=an+bo+(cS^bt^cT)+base.I32_rotl(cU,a)-i
cW=base.I32_rotl(cV,b)
cX=base.I32_rotl(cU,b)
cY=base.I32_rotl(cT,b)
cZ=bt+ak+(cY^cS^cU)+base.I32_rotl(cV,a)-i
c0=cS+ap+(cX^cY^cV)+base.I32_rotl(cZ,a)-i
c1=base.I32_rotl(c0,b)
c2=base.I32_rotl(cZ,b)
c3=cY+ao+(cW^cX^cZ)+base.I32_rotl(c0,a)-i
c4=cX+aw+(cW^c2^c0)+base.I32_rotl(c3,a)-i
c5=ax+cW+(c1^c2^c3)+base.I32_rotl(c4,a)-i
c6=base.I32_rotl(c5,b)
c7=base.I32_rotl(c4,b)
c8=base.I32_rotl(c3,b)
c9=c2+bS+(c8^c1^c4)+base.I32_rotl(c5,a)-i
da=c1+bR+(c7^c8^c5)+base.I32_rotl(c9,a)-i
db=base.I32_rotl(da,b)
dc=base.I32_rotl(c9,b)
dd=base.I32_rotl(ah^al^an^ax,c)
de=dd+c8+(c6^c7^c9)+base.I32_rotl(da,a)-i
df=c7+bT+(c6^dc^da)+base.I32_rotl(de,a)-i
dg=bU+c6+(db^dc^de)+base.I32_rotl(df,a)-i
dh=base.I32_rotl(dg,b)
di=base.I32_rotl(df,b)
dj=base.I32_rotl(de,b)
dk=base.I32_rotl(ai^am^ao^dd,c)
dl=dk+dc+(dj^db^df)+base.I32_rotl(dg,a)-i
dm=db+dA+(di^dj^dg)+base.I32_rotl(dl,a)-i
dn=base.I32_rotl(dm,b)
do=base.I32_rotl(dl,b)
dC=base.I32_rotl(ae^am^ax^bU,c)
dp=dC+dj+(dh^di^dl)+base.I32_rotl(dm,a)-i
dD=base.I32_rotl(aj^an^bS^dk,c)
dq=dD+di+(dh^do^dm)+base.I32_rotl(dp,a)-i
dr=dB+dh+(dn^do^dp)+base.I32_rotl(dq,a)-i
ds=base.I32_rotl(dr,b)
dE=ds+bu
*(*int32)(unsafe.Add(e,uint32(l0)+16))=dE
dF=base.I32_rotl(an^ap^dd^dC,c)
dt=base.I32_rotl(dp,b)
du=dF+do+(dt^dn^dq)+base.I32_rotl(dr,a)-i
dG=base.I32_rotl(du,b)
dH=dG+o
*(*int32)(unsafe.Add(e,uint32(l0)+12))=dH
dv=base.I32_rotl(dq,b)
dw=base.I32_rotl(ak^ao^bT^dD,c)+dn+(dv^dt^dr)+base.I32_rotl(du,a)-i
dI=base.I32_rotl(dw,b)+n
*(*int32)(unsafe.Add(e,uint32(l0)+8))=dI
dJ=base.I32_rotl(ap^aw^bU^dB,c)+dt+(dv^ds^du)+base.I32_rotl(dw,a)-i
dK=dJ+aq
*(*int32)(unsafe.Add(e,uint32(l0)+4))=dK
dL=p+base.I32_rotl(ao^ax^dk^dF,c)+dv+(ds^dG^dw)+base.I32_rotl(dJ,a)-i
*(*int32)(unsafe.Add(e,uint32(l0)))=dL
dM=dx-c
if dM!=0{j=j- -64
dx=dM
n=dI
o=dH
p=dL
aq=dK
bu=dE
continue
}
break
break
}
return
}
func Fn23543(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var A,cG,B,cH,aa,cI,ba,e,f,n,b,ao,ap,cJ,cK,cL int32
var bb,cM,C,v,g,ab,cN,cO,cP,cQ,bc,cR,bd,aq,be,bf int32
var c,h,D,bg,ar,cS,cT,cU,cV,E,bh,bi,w,as,at,bj int32
var bk,bl,au,av,aw,bm,cW,bn,cX,cY,bo,cZ,ax,bp,bq,c0 int32
var r,ac,br,bs,bt,x,bu,bv,bw,bx,by,ad,ae,ay,az,bz int32
var bA,bB,bC,aA,bD,bE,bF,aB,bG,bH,s,o,k,t,c1,c2 int32
var l,d,bI,c3,c4,c5,c6,c7,c8,aC,aD,c9,da,db,bJ,dc int32
var F,af,bK,dd,bL,bM,de,bN,bO,bP,i,aE,aF,df,dg,dh int32
var di,G,ag,ah,bQ,dj,dk,dl,dm,H,aG,dn,do,dp,dq,I int32
var dr,bR,ds,bS,bT,dt,u,aH,du,dv,dw,dx,J,bU,aI,dy int32
var dz,dA,dB,K,bV,dC,dD,aJ,dE,aK,dF,dG,dH,aL,bW,dI int32
var bX,bY,dJ,L,aM,dK,dL,dM,dN,N,bZ,b0,b1,b2,aN,dO int32
var dP,dQ,dR,O,dS,dT,dU,dV,dW,b3,dX,b4,b5,dY,y,dZ int32
var d0,d1,aO,d2,d3,d4,d5,P,b6,d6,d7,b7,d8,aP,d9,aQ int32
var ea,eb,ec,ed,ai,b8,ee,ef,eg,eh,b9,aR,ei,ca,ej,ek int32
var el,aj,aS,em,en,eo,ep,Q,cb,cc,R,aT,cd,ce,cf,cg int32
var aU,ch,ci,cj,eq,ck,er,cl,aV,cm,z,cn,co,cp,cq,cr int32
var cs,es,aW,ct,p,j,q,aX,aY,cu,ak,et,eu,ev,ew,S int32
var al,am,aZ,ex,ey,ez,eA,T,cv,a0,eB,eC,eD,eE,U,cw int32
var cx,eF,eG,a1,an,cy,eH,cz,a2,eI,eJ,eK,eL,V,cA,cB int32
var cC,a3,eM,eN,eO,eP,W,cD,a4,eQ,eR,eS,eT,X,a5,eU int32
var eV,eW,eX,Y,eY,eZ,e0,e1,cE,a6,e2,a7,e3,e4,a8,a9 int32
var e5,e6,e7,e8,Z,cF int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=cK,cT,da,dg,dk,do,dv,dz,dL,dP,dS,dU,d0,d3,d6,eb
_,_,_,_,_,_,_,_,_,_=ef,ej,en,ey,eC,eJ,eN,eR,eV,e6
A=0
cG=m.G0
B=cG-16
m.G0=B
if l4!=0{goto s
}
aa=A
t:if l3!=0{goto u
}
e=A
v:f= *_i32(a,uint32(l5)+4)
n=int32(*_u8(a,uint32(l5)))
b= *_i32(a,uint32(l0)+8)
if e!=0{goto f
}
if aa!=0{goto f
}
ao= *_i32(a,uint32(l1)+12)
if ao<=0{goto f
}
ap= *_i32(a,uint32(b)+108)
cJ= *_i32(a,uint32(b)+112)
if cJ<=ap{goto w
}
bb=1
*_i32(a,uint32(b)+108)=ap+bb
cM= *_i32(a,uint32(b)+104)
C=cM+ap*20
*_i32(a,uint32(C)+16)=0
*_i32(a,uint32(C)+12)=bb
*_i32(a,uint32(C)+8)=l6
*_i32(a,uint32(C)+4)=ao
*_i32(a,uint32(C))=61
f:v= *_i32(a,uint32(l1)+20)
g= *_i32(a,uint32(v))
ab= *_i32(a,uint32(l5)+12)
if ab==0{goto x
}
bf= *_i32(a,uint32(l0)+48)
if g+ab<=bf{c=ab
h=A
goto l
}
*_i32(a,uint32(l0)+48)=bf+g
c=ab
h=A
l: *_i32(a,uint32(l5)+16)=g
if 0<=l2{goto y
}
bi=1
switch n-bi{case 0:goto z
default:case 6,7,10:w=bi
goto A
}
w=0
A:if e==0{goto B
}
if aa!=0{goto C
}
if n==10{goto D
}
if n==12{goto E
}
as=w|12
at= *_i32(a,uint32(e)+4)
bj= *_i32(a,uint32(e))
bk= *_i32(a,uint32(bj))
if at<bk{goto F
}
r=v
G:ac= *_i32(a,uint32(r))
if ac<=0{goto H
}
br=ac&3
if uint32(ac)<4{goto I
}
bs=0
bt=c
x=r+68
bu=g
J:bv=int32(*_u16(a,uint32(x)))
bw=int32(*_u16(a,uint32(x-16)))
bx=int32(*_u16(a,uint32(x-32)))
by=int32(*_u16(a,uint32(x-48)))
if bv|bw|(bx|by)!=0{goto K
}
ad=bt
L:ae=0
ay=bu-base.B2i32(by!=ae)-base.B2i32(bx!=ae)-base.B2i32(bw!=ae)-base.B2i32(bv!=ae)
az=bs+4
if ac&2147483644!=az{bs=az
bt=ad
x=x- -64
bu=ay
goto J
}
if br==0{s=ad
o=ay
k=as
t=r
goto e
}
bz=az
bA=ad
bB=ay
M:bC=bA
aA=bz<<4+r+20
bD=bB
bE=br
N:bF=int32(*_u16(a,uint32(aA)))
if bF!=0{goto O
}
aB=bC
P:bG=bD-base.B2i32(bF!=0)
bH=bE-1
if bH!=0{bC=aB
aA=aA+16
bD=bG
bE=bH
goto N
}
s=aB
o=bG
k=as
t=r
e: *_u8(a,uint32(B)+12)=uint8(k)
*_i32(a,uint32(B)+8)=c
c1= *_i32(a,uint32(l1)+8)
if c1==0{goto i
}
if k&8==0{goto i
}
if h<=0{goto i
}
*_i32(a,uint32(e)+36)=B+8
l=0
d=o
g:if aa==0{goto h
}
bI=int32(*_u8(a,uint32(l4)+1))
c3= *_i32(a,uint32(l4)+4)
c4= *_i32(a,uint32(l1)+20)
c5=Fn23725(m,l0,bI,c3,l6,c4,c)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
c7= *_i32(a,uint32(l4)+8)
Fn23557(m,l0,bI,c5,c7)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
if e!=0{goto h
}
aC= *_i32(a,uint32(l1)+12)
if aC<=0{goto h
}
aD= *_i32(a,uint32(b)+108)
c9= *_i32(a,uint32(b)+112)
if c9<=aD{goto Q
}
bJ=1
*_i32(a,uint32(b)+108)=aD+bJ
dc= *_i32(a,uint32(b)+104)
F=dc+aD*20
*_i32(a,uint32(F)+16)=0
*_i32(a,uint32(F)+12)=bJ
*_i32(a,uint32(F)+8)=l6
*_i32(a,uint32(F)+4)=aC
*_i32(a,uint32(F))=61
h:switch n-1{case 0:goto R
default:case 2,5,9,11:goto S
case 3,4:goto T
case 6,10:goto U
case 7:goto V
case 8:goto W
case 12:goto X
}
b:if e!=0{goto d
}
c:a8= *_i32(a,uint32(l1)+8)
if a8==0{goto d
}
a9= *_i32(a,uint32(b)+108)
e5= *_i32(a,uint32(b)+112)
if e5<=a9{goto Y
}
*_i32(a,uint32(b)+108)=a9+1
e8= *_i32(a,uint32(b)+104)
Z=e8+a9*20
cF=0
*_i32(a,uint32(Z)+16)=cF
*_i32(a,uint32(Z)+12)=cF
*_i32(a,uint32(Z)+8)=l7
*_i32(a,uint32(Z)+4)=a8
*_i32(a,uint32(Z))=63
d:m.G0=B+16
return
s:cH=int32(*_u8(a,uint32(l4)+1))
aa=cH
goto t
u:cI= *_i32(a,uint32(l3))
if cI!=0{goto Z
}
ba=0
aa:e=ba
goto v
Z:ba=l3
goto aa
w:cK=Fn23055(m,b,61,ao,l6,1)
a=m.M
cL=m.ExcPending
if cL==0{goto f
}
a:return
x:if e==0{goto ab
}
cO= *_i32(a,uint32(e))
cP= *_i32(a,uint32(cO))
cQ=int32(*_u8(a,uint32(e)+32))
bc=cP+(cQ^-1)&1
cR= *_i32(a,uint32(l0)+48)
bd=bc
aq=bc+cR
ac: *_i32(a,uint32(l0)+48)=g+aq
be=aq+1
*_i32(a,uint32(l5)+12)=be
c=be
h=bd
goto l
ab:cN= *_i32(a,uint32(l0)+48)
bd=A
aq=cN
goto ac
y:if g<=0{goto ad
}
D=0
ae:bg=D+c
ar= *_i32(a,uint32(b)+108)
cS= *_i32(a,uint32(b)+112)
if cS<=ar{goto af
}
*_i32(a,uint32(b)+108)=ar+1
cV= *_i32(a,uint32(b)+104)
E=cV+ar*20
*_i32(a,uint32(E)+16)=0
*_i32(a,uint32(E)+12)=bg
*_i32(a,uint32(E)+8)=D
*_i32(a,uint32(E)+4)=l2
*_i32(a,uint32(E))=96
ag:bh=D+1
if g!=bh{D=bh
goto ae
}
l=c
d=g
goto g
ad:l=c
d=g
goto g
af:cT=Fn23055(m,b,96,l2,D,bg)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
goto ag
z:l=c
d=g
goto g
B:s=c
o=g
k=w
t=v
goto e
C:s=c
o=g
k=w
t=v
goto e
D:s=c
o=g
k=w
t=v
goto e
E:s=c
o=g
k=w
t=v
goto e
F:bl=bk
au=at<<4+20
av=at
aw=bj
ah:bm=int32(*_u16(a,uint32(au+aw)))
if bm!=0{goto ai
}
ax=bl
bp=aw
aj:bq=av+1
if bq<ax{bl=ax
au=au+16
av=bq
aw=bp
goto ah
}
c0= *_i32(a,uint32(l1)+20)
r=c0
goto G
ai:cW= *_i32(a,uint32(l1)+20)
bn=4
cX= *_i32(a,uint32(e)+4)
cY=av-cX+1
*_u16(a,uint32(cW+bm<<(uint(bn)%32)+bn))=uint16(cY)
bo= *_i32(a,uint32(e))
cZ= *_i32(a,uint32(bo))
ax=cZ
bp=bo
goto aj
H:s=c
o=g
k=as
t=r
goto e
I:bz=0
bA=c
bB=g
goto M
K:ad=0
goto L
O:aB=0
goto P
i:Fn23550(m,l0,t,c,0,k)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
l=s
d=o
goto g
Q:da=Fn23055(m,b,61,aC,l6,1)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
goto h
T:cc= *_i32(a,uint32(l5)+24)
R= *_i32(a,uint32(cc))
aT=int32(*_u8(a,uint32(l0)+19))
if aT!=0{goto ak
}
er= *_i32(a,uint32(l0)+48)
cl=1
aV=er+cl
*_i32(a,uint32(l0)+48)=aV
cm=R+2
if cm==cl{cs=aV
goto m
}
z=cm
cn=aV
al:co= *_i32(a,uint32(l0)+32)
if z<=co{goto am
}
cq= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=cq+z
cr=cq+1
an:p=z
j=cr
q=cn
aX=0
n:aY=j+R
if n!=4{al=0
goto o
}
cu=f+1
ak= *_i32(a,uint32(b)+108)
et= *_i32(a,uint32(b)+112)
if et<=ak{goto ao
}
*_i32(a,uint32(b)+108)=ak+1
ew= *_i32(a,uint32(b)+104)
S=ew+ak*20
*_i32(a,uint32(S)+16)=d
*_i32(a,uint32(S)+12)=c
*_i32(a,uint32(S)+8)=0
*_i32(a,uint32(S)+4)=cu
*_i32(a,uint32(S))=64797
al=ak
o:am=aY+1
aZ= *_i32(a,uint32(b)+108)
ex= *_i32(a,uint32(b)+112)
if ex<=aZ{goto ap
}
*_i32(a,uint32(b)+108)=aZ+1
eA= *_i32(a,uint32(b)+104)
T=eA+aZ*20
*_i32(a,uint32(T)+16)=0
*_i32(a,uint32(T)+12)=am
*_i32(a,uint32(T)+8)=d
*_i32(a,uint32(T)+4)=c
*_i32(a,uint32(T))=99
aq:if n!=4{goto p
}
cv=f+1
a0= *_i32(a,uint32(b)+108)
eB= *_i32(a,uint32(b)+112)
if eB<=a0{goto ar
}
*_i32(a,uint32(b)+108)=a0+1
eE= *_i32(a,uint32(b)+104)
U=eE+a0*20
cw=0
*_i32(a,uint32(U)+16)=cw
*_i32(a,uint32(U)+12)=cw
*_i32(a,uint32(U)+8)=am
*_i32(a,uint32(U)+4)=cv
*_i32(a,uint32(U))=140
as:cx= *_i32(a,uint32(b)+108)
if cx<=0{goto p
}
eF= *_i32(a,uint32(b)+104)
eG=16
*_u16(a,uint32(eF+cx*20-18))=uint16(eG)
p:if 0<R{goto at
}
au:a3= *_i32(a,uint32(b)+108)
eM= *_i32(a,uint32(b)+112)
if eM<=a3{goto av
}
*_i32(a,uint32(b)+108)=a3+1
eP= *_i32(a,uint32(b)+104)
W=eP+a3*20
cD=0
*_i32(a,uint32(W)+16)=cD
*_i32(a,uint32(W)+12)=cD
*_i32(a,uint32(W)+8)=aY
*_i32(a,uint32(W)+4)=f
*_i32(a,uint32(W))=128
aw:a4= *_i32(a,uint32(b)+108)
eQ= *_i32(a,uint32(b)+112)
if eQ<=a4{goto ax
}
*_i32(a,uint32(b)+108)=a4+1
eT= *_i32(a,uint32(b)+104)
X=eT+a4*20
*_i32(a,uint32(X)+16)=0
*_i32(a,uint32(X)+12)=q
*_i32(a,uint32(X)+8)=p
*_i32(a,uint32(X)+4)=j
*_i32(a,uint32(X))=99
ay:a5= *_i32(a,uint32(b)+108)
eU= *_i32(a,uint32(b)+112)
if eU<=a5{goto az
}
*_i32(a,uint32(b)+108)=a5+1
eX= *_i32(a,uint32(b)+104)
Y=eX+a5*20
*_i32(a,uint32(Y)+16)=p
*_i32(a,uint32(Y)+12)=j
*_i32(a,uint32(Y)+8)=q
*_i32(a,uint32(Y)+4)=f
*_i32(a,uint32(Y))=64908
aA:if al!=0{goto aB
}
aC:if q==0{goto q
}
a6=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(a6){goto q
}
e2=a6+1
*_u8(a,uint32(l0)+19)=uint8(e2)
*_i32(a,uint32(l0+a6<<2)+136)=q
q:if aX!=0{goto aD
}
e4= *_i32(a,uint32(l0)+32)
if p<=e4{goto b
}
*_i32(a,uint32(l0)+36)=j
*_i32(a,uint32(l0)+32)=p
goto b
U:if e!=0{goto aE
}
if n==11{goto aF
}
aS= *_i32(a,uint32(b)+108)
em= *_i32(a,uint32(b)+112)
if em<=aS{goto aG
}
*_i32(a,uint32(b)+108)=aS+1
ep= *_i32(a,uint32(b)+104)
Q=ep+aS*20
cb=0
*_i32(a,uint32(Q)+16)=cb
*_i32(a,uint32(Q)+12)=cb
*_i32(a,uint32(Q)+8)=d
*_i32(a,uint32(Q)+4)=c
*_i32(a,uint32(Q))=86
goto c
V:if e!=0{goto aH
}
if c==f{goto c
}
ef=Fn23356(m,b,82,c,f,d-1)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
goto c
R:aQ= *_i32(a,uint32(b)+108)
ea= *_i32(a,uint32(b)+112)
if ea<=aQ{goto aI
}
*_i32(a,uint32(b)+108)=aQ+1
ed= *_i32(a,uint32(b)+104)
ai=ed+aQ*20
b8=0
*_i32(a,uint32(ai)+16)=b8
*_i32(a,uint32(ai)+12)=b8
*_i32(a,uint32(ai)+8)=f
*_i64(a,uint32(ai))=4294967369
goto b
W:if e!=0{goto aJ
}
b3=int32(*_u8(a,uint32(l0)+19))
if b3==0{goto aK
}
b5=b3-1
*_u8(a,uint32(l0)+19)=uint8(b5)
dY= *_i32(a,uint32(l0+b5&255<<2)+136)
y=dY
aL:dZ= *_i32(a,uint32(l5)+20)
d0=Fn23478(m,b,99,c,d,y,dZ,d)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
aO= *_i32(a,uint32(b)+108)
d2= *_i32(a,uint32(b)+112)
if d2<=aO{goto aM
}
*_i32(a,uint32(b)+108)=aO+1
d5= *_i32(a,uint32(b)+104)
P=d5+aO*20
*_i32(a,uint32(P)+16)=d
*_i32(a,uint32(P)+12)=c
*_i32(a,uint32(P)+8)=y
*_i32(a,uint32(P)+4)=f
*_i32(a,uint32(P))=64908
aN:b6= *_i32(a,uint32(l5)+8)
if b6!=0{goto aO
}
aP:if y==0{goto c
}
aP=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(aP){goto c
}
d9=aP+1
*_u8(a,uint32(l0)+19)=uint8(d9)
*_i32(a,uint32(l0+aP<<2)+136)=y
goto c
X:if e!=0{goto aQ
}
aL= *_i32(a,uint32(l5)+8)
bW=int32(*_u8(a,uint32(l0)+19))
if bW==0{goto aR
}
bY=bW-1
*_u8(a,uint32(l0)+19)=uint8(bY)
dJ= *_i32(a,uint32(l0+bY&255<<2)+136)
L=dJ
aS:aM= *_i32(a,uint32(b)+108)
dK= *_i32(a,uint32(b)+112)
if dK<=aM{goto aT
}
*_i32(a,uint32(b)+108)=aM+1
dN= *_i32(a,uint32(b)+104)
N=dN+aM*20
bZ=0
*_i32(a,uint32(N)+16)=bZ
*_i32(a,uint32(N)+12)=bZ
*_i32(a,uint32(N)+8)=l7
*_i32(a,uint32(N)+4)=c
*_i32(a,uint32(N))=51
aU:b0=int32(uint32(aL)>>31)
b1=d-b0
b2=c+b0
aN= *_i32(a,uint32(b)+108)
dO= *_i32(a,uint32(b)+112)
if dO<=aN{goto aV
}
*_i32(a,uint32(b)+108)=aN+1
dR= *_i32(a,uint32(b)+104)
O=dR+aN*20
*_i32(a,uint32(O)+16)=0
*_i32(a,uint32(O)+12)=L
*_i32(a,uint32(O)+8)=b1
*_i32(a,uint32(O)+4)=b2
*_i32(a,uint32(O))=99
aW:if aL<0{goto aX
}
dU=Fn23056(m,b,140,f,L,c,aL)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
goto c
S:af=h+1
if h==0{goto aY
}
bN= *_i32(a,uint32(l0)+32)
if h<bN{goto aZ
}
bP= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=bP+af
i=bP+1
j:aE=i+h
aF= *_i32(a,uint32(b)+108)
df= *_i32(a,uint32(b)+112)
if df<=aF{goto a0
}
*_i32(a,uint32(b)+108)=aF+1
di= *_i32(a,uint32(b)+104)
G=di+aF*20
*_i32(a,uint32(G)+16)=0
*_i32(a,uint32(G)+12)=aE
*_i32(a,uint32(G)+8)=d
*_i32(a,uint32(G)+4)=c
*_i32(a,uint32(G))=99
a1:if n!=3{goto r
}
ag=f+1
ah= *_i32(a,uint32(b)+108)
bQ=ah+4
dj= *_i32(a,uint32(b)+112)
if dj<=ah{goto a2
}
*_i32(a,uint32(b)+108)=ah+1
dm= *_i32(a,uint32(b)+104)
H=dm+ah*20
*_i32(a,uint32(H)+16)=0
*_i32(a,uint32(H)+12)=i
*_i32(a,uint32(H)+8)=bQ
*_i32(a,uint32(H)+4)=ag
*_i32(a,uint32(H))=64797
a3:aG= *_i32(a,uint32(b)+108)
dn= *_i32(a,uint32(b)+112)
if dn<=aG{goto a4
}
*_i32(a,uint32(b)+108)=aG+1
dq= *_i32(a,uint32(b)+104)
I=dq+aG*20
*_i32(a,uint32(I)+16)=d
*_i32(a,uint32(I)+12)=c
*_i32(a,uint32(I)+8)=i
*_i32(a,uint32(I)+4)=ag
*_i32(a,uint32(I))=64908
r:if e!=0{goto a5
}
bR=int32(*_u8(a,uint32(l0)+19))
if bR==0{goto a6
}
bT=bR-1
*_u8(a,uint32(l0)+19)=uint8(bT)
dt= *_i32(a,uint32(l0+bT&255<<2)+136)
u=dt
a7:aH= *_i32(a,uint32(b)+108)
du= *_i32(a,uint32(b)+112)
if du<=aH{goto a8
}
*_i32(a,uint32(b)+108)=aH+1
dx= *_i32(a,uint32(b)+104)
J=dx+aH*20
bU=0
*_i32(a,uint32(J)+16)=bU
*_i32(a,uint32(J)+12)=bU
*_i32(a,uint32(J)+8)=u
*_i32(a,uint32(J)+4)=f
*_i32(a,uint32(J))=129
a9:aI= *_i32(a,uint32(b)+108)
dy= *_i32(a,uint32(b)+112)
if dy<=aI{goto ba
}
*_i32(a,uint32(b)+108)=aI+1
dB= *_i32(a,uint32(b)+104)
K=dB+aI*20
*_i32(a,uint32(K)+16)=0
*_i32(a,uint32(K)+12)=u
*_i32(a,uint32(K)+8)=i
*_i32(a,uint32(K)+4)=f
*_i32(a,uint32(K))=130
bb:bV= *_i32(a,uint32(b)+108)
if 0<bV{goto bc
}
bd:if u==0{goto k
}
aJ=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(aJ){goto k
}
dE=aJ+1
*_u8(a,uint32(l0)+19)=uint8(dE)
*_i32(a,uint32(l0+aJ<<2)+136)=u
k:if h==0{goto be
}
dG= *_i32(a,uint32(l0)+32)
if h<dG{goto b
}
*_i32(a,uint32(l0)+36)=i
*_i32(a,uint32(l0)+32)=af
goto b
aY:bK=int32(*_u8(a,uint32(l0)+19))
if bK!=0{bM=bK-1
*_u8(a,uint32(l0)+19)=uint8(bM)
de= *_i32(a,uint32(l0+bM&255<<2)+136)
i=de
goto j
}
dd= *_i32(a,uint32(l0)+48)
bL=dd+1
*_i32(a,uint32(l0)+48)=bL
i=bL
goto j
aZ: *_i32(a,uint32(l0)+32)=bN-af
bO= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=bO+af
i=bO
goto j
a0:dg=Fn23055(m,b,99,c,d,aE)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
goto a1
a2:dk=Fn23044(m,b,29,ag,bQ,i,0)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
goto a3
a4:do=Fn23044(m,b,140,ag,i,c,d)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
goto r
a5:Fn23726(m,l0,e,l1,aE,l,1,h)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
goto k
a6:ds= *_i32(a,uint32(l0)+48)
bS=ds+1
*_i32(a,uint32(l0)+48)=bS
u=bS
goto a7
a8:dv=Fn23055(m,b,129,f,u,0)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
goto a9
ba:dz=Fn23055(m,b,130,f,i,u)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
goto bb
bc:dC= *_i32(a,uint32(b)+104)
dD=8
*_u16(a,uint32(dC+bV*20-18))=uint16(dD)
goto bd
be:if i==0{goto b
}
aK=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(aK){goto b
}
dF=aK+1
*_u8(a,uint32(l0)+19)=uint8(dF)
*_i32(a,uint32(l0+aK<<2)+136)=i
goto b
aQ:Fn23726(m,l0,e,l1,c,l,d,h)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
goto d
aR:dI= *_i32(a,uint32(l0)+48)
bX=dI+1
*_i32(a,uint32(l0)+48)=bX
L=bX
goto aS
aT:dL=Fn23055(m,b,51,c,l7,0)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
goto aU
aV:dP=Fn23055(m,b,99,b2,b1,L)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
goto aW
aX:dS=Fn23356(m,b,130,f,L,c)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
goto c
aJ:Fn23726(m,l0,e,l1,c,l,d,h)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
*_i32(a,uint32(l5)+8)=0
goto d
aK:dX= *_i32(a,uint32(l0)+48)
b4=dX+1
*_i32(a,uint32(l0)+48)=b4
y=b4
goto aL
aM:d3=Fn23044(m,b,140,f,y,c,d)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto aN
aO:d6=Fn23056(m,b,185,b6,0,c,d)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
b7=0
Fn23537(m,l0,b7,9231372,b7)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
goto aP
aI:eb=Fn23055(m,b,73,1,f,0)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
goto b
aH:Fn23726(m,l0,e,l1,c,l,d,h)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
*_i32(a,uint32(l5)+4)=c
goto d
aE:Fn23726(m,l0,e,l1,c,l,d,h)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
goto d
aF:b9= *_i32(a,uint32(l5)+4)
aR= *_i32(a,uint32(b)+108)
ei= *_i32(a,uint32(b)+112)
if!(ei<=aR){*_i32(a,uint32(b)+108)=aR+1
el= *_i32(a,uint32(b)+104)
aj=el+aR*20
*_i32(a,uint32(aj)+16)=0
*_i64(a,uint32(aj)+8)=0
*_i32(a,uint32(aj)+4)=b9
*_i32(a,uint32(aj))=12
goto c
}
ca=0
ej=Fn23055(m,b,12,b9,ca,ca)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
goto c
aG:en=Fn23055(m,b,86,c,d,0)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
goto c
m:es= *_i32(a,uint32(l0)+48)
aW=1
ct=es+aW
*_i32(a,uint32(l0)+48)=ct
p=aW
j=ct
q=cs
aX=aW
goto n
ak:cd=1
ce=aT-cd
*_u8(a,uint32(l0)+19)=uint8(ce)
cf=ce&255
cg=2
aU= *_i32(a,uint32(l0+cf<<(uint(cg)%32))+136)
ch=R+cg
if ch!=cd{z=ch
cn=aU
goto al
}
if cf==0{cs=aU
goto m
}
ci=2
cj=aT-ci
*_u8(a,uint32(l0)+19)=uint8(cj)
eq= *_i32(a,uint32(l0+cj&255<<(uint(ci)%32))+136)
ck=1
p=ck
j=eq
q=aU
aX=ck
goto n
am: *_i32(a,uint32(l0)+32)=co-z
cp= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=cp+z
cr=cp
goto an
ao:eu=Fn23044(m,b,29,cu,0,c,d)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
al=eu
goto o
ap:ey=Fn23055(m,b,99,c,d,am)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
goto aq
ar:eC=Fn23055(m,b,140,cv,am,0)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
goto as
at:a1=cc+20
an=j
cy=R
bf:eH=int32(*_u16(a,uint32(a1)))
cz=c-1+eH
a2= *_i32(a,uint32(b)+108)
eI= *_i32(a,uint32(b)+112)
if eI<=a2{goto bg
}
*_i32(a,uint32(b)+108)=a2+1
eL= *_i32(a,uint32(b)+104)
V=eL+a2*20
cA=0
*_i32(a,uint32(V)+16)=cA
*_i32(a,uint32(V)+12)=cA
*_i32(a,uint32(V)+8)=an
*_i32(a,uint32(V)+4)=cz
*_i32(a,uint32(V))=83
bh:cB=1
cC=cy-cB
if cC!=0{a1=a1+16
an=an+cB
cy=cC
goto bf
}
goto au
bg:eJ=Fn23055(m,b,83,cz,an,0)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
goto bh
av:eN=Fn23055(m,b,128,f,aY,0)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
goto aw
ax:eR=Fn23055(m,b,99,j,p,q)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
goto ay
az:eV=Fn23044(m,b,140,f,q,j,p)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
goto aA
aB:eY= *_i32(a,uint32(b)+108)
eZ= *_i32(a,uint32(b))
e0=int32(*_u8(a,uint32(eZ)+87))
if e0!=0{goto bi
}
e1= *_i32(a,uint32(b)+104)
cE=e1+al*20
bj: *_i32(a,uint32(cE)+8)=eY
goto aC
bi:cE=28167352
goto bj
aD:if j==0{goto b
}
a7=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(a7){goto b
}
e3=a7+1
*_u8(a,uint32(l0)+19)=uint8(e3)
*_i32(a,uint32(l0+a7<<2)+136)=j
goto b
Y:e6=Fn23055(m,b,63,a8,l7,0)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
goto d
goto d
}
func Fn29356(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var h,bI,b,bJ,fd,fe,X,ff,fg,x,aK,C,D,fh,bK,fi int32
var bL,bM,Y,i,E,bN,bO,bP,fj,bQ,F,G,bR,fk,bS,fl int32
var fm,fn,H,Z,fo,fp,fq,fr,bT,fs,bU,ft,fu,fv,fw,bV int32
var f,fx,fy,fz,c,bW,fA,bX,aL,fB,fC,fD,fE,bY,fF,bZ int32
var b0,b1,b2,fG,b3,b4,aa,fH,aM,b5,b6,b7,b8,b9,fI,fJ int32
var ca,fK,fL,fM,fN,cb,fO,fP,fQ,ab,fR,d,ac,cc,cd,aN int32
var fS,aO,ce,cf,cg,fT,I,J,r,ch,ci,g,cj,s,ck,cl int32
var cm,cn,ad,co,cp,cq,t,cr,u,K,fU,fV,fW,cs,fX,aP int32
var fY,fZ,L,ct,cu,cv,f0,cw,cx,cy,f1,v,aQ,N,ae,cz int32
var cA,cB,O,aR,f2,f3,cC,af,ag,cD,f4,f5,cE,f6,f7,f8 int32
var cF,aS,cG,cH,cI,ah,aT,ai,cJ,cK,f9,ga,cL,aU,gb,j int32
var gc,gd,ge,gf,aV,cM,gg,gh,cN,cO,y,aW,gi,gj,cP,cQ int32
var gk,cR,gl,cS,aj,P,gm,gn,gp,gq,gr,gs,gt,gu,cT,aX int32
var cU,cV,gv,cW,cX,gw,cY,cZ,Q,aY,gx,c0,z,gy,c1,aZ int32
var c2,R,S,gz,gA,gB,gC,a0,gD,gE,gF,c3,gG,gH,c4,gI int32
var gJ,a1,gK,gL,a2,a3,gM,c5,gN,gO,gP,gQ,e,gR,c6,gS int32
var gT,gU,gV,gW,gX,gY,c7,p,ak,c8,gZ,g0,c9,A,T,U int32
var a4,g1,g2,g3,g4,da,a5,db,a6,a7,dc,al,dd,de,df,g5 int32
var dg,g6,dh,di,dj,dk,dl,dm,dn,g7,g8,do,g9,ha,am,dp int32
var a8,dq,an,a9,ba,dr,bb,ao,ap,aq,hb,hc,hd,k,he,hf int32
var hg,hh,hi,hj,hk,hl,ds,bc,hm,w,hn,dt,ho,du,dv,ar int32
var V,W,dw,hp,hq,hr,hs,bd,dx,q,dy,dz,dA,dB,dC,dD int32
var ht,hu,dE,hv,hw,as,dF,be,dG,at,bf,bg,dH,au,bh,av int32
var aw,hx,dI,dJ,B,bi,hy,hz,dK,dL,hA,dM,hB,hC,hD,hE int32
var hF,dN,hG,dO,hH,hI,hJ,hK,hL,hM,hN,hO,hP,bj,hQ,hR int32
var dP,hS,hT,hU,dQ,hV,hW,ax,ay,dR,dS,hX,hY,hZ,h0,h1 int32
var bk,h2,h3,dT,bl,bm,h4,h5,h6,h7,bn,dU,dV,bo,h8,h9 int32
var ia,ib,bp,ic,id,ie,dW,bq,dX,ig,ih,ii,dY,dZ,d0,d1 int32
var d2,d3,d4,ij,az,d5,d6,d7,d8,br,d9,ea,eb,aA,bs,aB int32
var ec,ed,ik,il,im,ee,in,ef,eg,io,eh,ei,ip,aC,iq,ej int32
var bt,ek,el,ir,em,bu,en,eo,bv,bw,bx,by,is,it,iu,ep int32
var eq,iv,iw,ix,iy,iz,iA,iB,iC,iD,l,iE,iF,er,iG,iH int32
var iI,es,iJ,iK,n,o,iL,iM,iN,iO,aD,bz,et,eu,iP,ev int32
var iQ,iR,iS,bA,iT,iU,ew,ex,ey,ez,eA,eB,eC,eD,eE,iV int32
var iW,aE,aF,iX,iY,iZ,eF,eG,i0,eH,eI,i1,eJ,aG,eK,eL int32
var bB,i2,i3,i4,aH,i5,eM,eN,i6,eO,i7,i8,eP,i9,ja,jb int32
var jc,eQ,bC,jd,je,jf,jg,jh,ji,jj,jk,jl,jm,jn,jo,jp int32
var jq,jr,js,jt,ju,jv,jw,eR,eS,eT,bD,eU,eV,eW,eX,eY int32
var eZ,bE,e0,e1,e2,e3,e4,e5,e6,e7,e8,bF,aI,bG,bH,jx int32
var jy,e9,fa,fb,fc int32
var aJ int64
_=fH
h=l4
bI= *_i32(a,uint32(l2)+uint32(_consts[228]))
b= *_i32(a,uint32(bI))
bJ=int32(*_u16(a,uint32(b)+155))
fd=int32(*_u8(a,uint32(l0)+uint32(_consts[229])))
if fd!=0{goto K
}
X=0
L:ff= *_i32(a,uint32(l0)+uint32(_consts[230]))
if bJ&128==0{goto M
}
x=1
N:aK=int32(*_u8(a,uint32(ff)+77))
C=int32(*_u8(a,uint32(l5)+uint32(_consts[231])))
D=int32(*_u8(a,uint32(l5)+uint32(_consts[232])))
fh= *_i32(a,uint32(l0)+uint32(_consts[233]))
bK=int32(*_u8(a,uint32(l0)+uint32(_consts[234])))
*_u8(a,uint32(l2)+uint32(_consts[235]))=uint8(bK)
fi= *_i32(a,uint32(l0)+uint32(_consts[236]))
if fi!=0{goto O
}
bM=bK
P:if aK!=0{goto Q
}
Y=3
R:i=l2+224
E=l0+243744
bN=0
bO=2
if bM&255==bO{goto S
}
bP=bO
T:fj=int32(*_u8(a,uint32(l0)+uint32(_consts[237])))
if fj!=0{goto U
}
bQ=bP
V: *_u8(a,uint32(l2)+uint32(_consts[238]))=uint8(bQ)
F= *_i32(a,uint32(l2)+228)
G= *_i32(a,uint32(l2)+224)
if x==0{goto W
}
cT=int32(*_i8(a,uint32(b)+16))
aX=int32(*_i8(a,uint32(b)+17))
cU=1
if cT<=cU{goto X
}
cV=cT
Y:gv=Fn26805(m,E,cV)
a=m.M
*_i32(a,uint32(l2)+uint32(_consts[239]))=gv
cW=1
if aX<=cW{goto Z
}
cX=aX
aa:gw=Fn26805(m,E,cX)
a=m.M
*_i32(a,uint32(l2)+uint32(_consts[240]))=gw
cY=0
if cY<aX{goto ab
}
cZ=1
ac:Q=cY
aY=l2+4320
ad:if Q!=cZ{goto ae
}
c4=0
gI=int32(*_u8(a,uint32(l2)+uint32(_consts[241])))
if gI==c4{goto af
}
a1= *_i32(a,uint32(l0)+uint32(_consts[230]))
gK= *_i32(a,uint32(l0)+uint32(_consts[242]))
if gK!=0{a2=a1
a3=0
goto u
}
gL= *_i32(a,uint32(a1)+72)
a2=a1
a3=base.B2i32(gL==8)
u:gM=int32(*_u8(a,uint32(a2)+77))
if gM!=0{goto ag
}
c5=2
ah:Fn29655(m,E,i,G,F,c4,l5,a3,c5)
a=m.M
gN=m.ExcPending
if gN!=0{goto b
}
gO=int32(*_u8(a,uint32(b)+24))
if gO==1{goto ai
}
aj:gQ=m.G0
e=gQ-224
m.G0=e
gR= *_i32(a,uint32(l2)+uint32(_consts[228]))
c6= *_i32(a,uint32(gR))
gS=1
*_u8(a,uint32(c6)+132)=uint8(gS)
gT=int32(*_u8(a,uint32(l2)+uint32(_consts[243])))
if gT!=0{goto k
}
*_u8(a,uint32(e)+28)=uint8(h)
gU=0
*_u16(a,uint32(e)+30)=uint16(gU)
gV=int32(*_u16(a,uint32(c6)+155))
*_i32(a,uint32(e)+8)=l0
gW=int32(*_u8(a,uint32(l0+gV&7)+uint32(_consts[244])))
*_u8(a,uint32(e)+29)=uint8(gW)
gX= *_i32(a,uint32(l0)+uint32(_consts[230]))
gY=int32(*_u8(a,uint32(gX)+77))
if gY!=0{goto ak
}
c7=3
al: *_i32(a,uint32(e)+12)=l2
*_i32(a,uint32(e)+16)=e+32
p=0
am:if p==c7{goto k
}
ak=l2+240+p*1336
c8= *_i32(a,uint32(ak)+8)
gZ= *_i32(a,uint32(ak)+4)
if p!=0{goto an
}
ao:c9=gZ<<1
A=int32(*_u8(a,uint32(l5<<2+24791040+c9+c8)))
T=int32(*_u8(a,uint32(A)+uint32(_consts[245])))
U=int32(*_u8(a,uint32(A)+uint32(_consts[246])))
a4=0
g1= *_i32(a,uint32(l2)+uint32(_consts[228]))
g2= *_i32(a,uint32(g1))
g3=int32(*_u16(a,uint32(g2)+155))
g4= *_i32(a,uint32(l2+7036+g3&7<<2))
if g4==a4{goto ap
}
al=a4
aq:dd=p<<5
de=dd+(e+32)
df=dd+(e+128)
g5= *_i32(a,uint32(ak)+76)
dg=int32(*_u8(a,uint32(A)+uint32(_consts[247])))
if dg!=0{goto ar
}
as:dh=int32(*_u8(a,uint32(A)+uint32(_consts[248])))
if dh!=0{goto at
}
au: *_i32(a,uint32(e)+24)=df
*_i32(a,uint32(e)+20)=de
di=int32(*_u8(a,uint32(c8+c9)+uint32(_consts[249])))
dj=int32(*_u8(a,uint32(di)+uint32(_consts[245])))
if uint32(T)<uint32(dj){goto av
}
dk=dj
aw:dl=int32(*_u8(a,uint32(di)+uint32(_consts[246])))
if uint32(U)<uint32(dl){goto ax
}
dm=dl
ay:dn=al<<2
g7= *_i32(a,uint32(dn)+uint32(_consts[250]))
g8= *_i32(a,uint32(dn)+uint32(_consts[251]))
do=int32(*_u8(a,uint32(al)+uint32(_consts[252])))
g9=int32(*_u8(a,uint32(do)+uint32(_consts[245])))
ha=int32(*_u8(a,uint32(do)+uint32(_consts[246])))
am=a4
dp=0
az:if uint32(am)<uint32(T){goto aA
}
p=p+1
goto am
K:fe=int32(*_u8(a,uint32(l0+bJ&7<<2)+uint32(_consts[253])))
X=int32(uint32(fe&64)>>6)
goto L
M:fg=int32(*_i8(a,uint32(b)+16))
x=base.B2i32(0<fg)
goto N
O:bL=int32(*_u8(a,uint32(l0)+uint32(_consts[254])))
*_u8(a,uint32(l2)+uint32(_consts[235]))=uint8(bL)
bM=bL
goto P
Q:Y=1
goto R
S:bP=1
goto T
U:bQ=bN
goto V
v:if h!=0{goto c
}
hC=int32(*_u8(a,uint32(l0)+uint32(_consts[255])))
if hC&253!=0{goto g
}
hD=int32(*_u8(a,uint32(l0)+uint32(_consts[256])))
if hD!=1{goto g
}
hE=int32(*_u8(a,uint32(l0)+uint32(_consts[257])))
if hE==0{goto g
}
hF=int32(*_u8(a,uint32(b)+155))
if hF&128==0{goto g
}
*_i32(a,uint32(l2)+uint32(_consts[258]))=1
g:dN=int32(*_u8(a,uint32(l2)+uint32(_consts[238])))
if dN!=2{goto l
}
hG=int32(*_u16(a,uint32(b)+155))
dO=hG&7
hH= *_i32(a,uint32(l2+dO<<2)+uint32(_consts[259]))
if hH!=0{goto l
}
hI=int32(*_u8(a,uint32(b)))
if hI==0{goto l
}
if x!=0{goto aB
}
dR=int32(*_u8(a,uint32(b)+133))
dS=int32(*_u8(a,uint32(l5)+uint32(_consts[260])))
if dR!=dS{goto aC
}
aD:if l5==0{goto c
}
hY= *_i32(a,uint32(l2)+uint32(_consts[228]))
hZ= *_i32(a,uint32(hY))
h0=int32(*_u8(a,uint32(hZ)))
h1=int32(*_u8(a,uint32(h0)+uint32(_consts[260])))
bk=int32(*_u8(a,uint32(l2)+uint32(_consts[261])))
h2= *_i32(a,uint32(l2)+uint32(_consts[262]))
h3= *_i32(a,uint32(l2)+uint32(_consts[263]))
dT=int32(*_u8(a,uint32(h3)))
bl=int32(*_u8(a,uint32(l2)+uint32(_consts[264])))
if bl!=1{bn=dT
goto w
}
bm= *_i32(a,uint32(l2)+uint32(_consts[265]))
h4=int32(*_u8(a,uint32(bm)+155))
if h4&128==0{goto aE
}
aF:h6=int32(*_u8(a,uint32(bm)))
h7=int32(*_u8(a,uint32(h6)+uint32(_consts[266])))
bn=h7
w:dU=h1<<2
dV=int32(*_u8(a,uint32(h2)))
if bk&1==0{bp=dV
goto x
}
bo= *_i32(a,uint32(l2)+uint32(_consts[267]))
h8=int32(*_u8(a,uint32(bo)+155))
if h8&128==0{goto aG
}
aH:ia=int32(*_u8(a,uint32(bo)))
ib=int32(*_u8(a,uint32(ia)+uint32(_consts[268])))
bp=ib
x:ic= *_i32(a,uint32(dU)+uint32(_consts[269]))
id= *_i32(a,uint32(dU)+uint32(_consts[270]))
ie=int32(*_u8(a,uint32(l5)+uint32(_consts[271])))
dW=dS
bq=0
aI:dX=dW&255
if dX!=dR{goto aJ
}
ih=int32(*_u8(a,uint32(l1)+uint32(_consts[272])))
if ih==0{goto c
}
ii= *_i32(a,uint32(l2)+uint32(_consts[273]))
dY=255
dZ=base.B2i32(ic<=bp&dY)
d0=base.B2i32(id<=bn&dY)
if bk&1!=0{goto aK
}
d1=0
aL:if bl!=0{goto aM
}
d2=d1
aN:if bl&bk!=0{goto aO
}
d3=d2
aP:d4=ii+ie*24+d3<<3+14990
ij=int32(*_u8(a,uint32(l5)+uint32(_consts[274])))
az=ij+1
d5=0
d6=az-2
if uint32(d6)<=uint32(az){goto aQ
}
d7=d5
aR:d8=1
br=d4+az<<(uint(d8)%32)
d9=int32(*_u16(a,uint32(br)))
ea=4
eb=int32(uint32(d9)>>(uint(ea)%32))+base.B2i32(3<uint32(az))+ea
aA=d4
bs=d5
aS:aB=int32(*_u16(a,uint32(aA)))
if bs<base.I32_extend8_s(bq){goto aT
}
ec=aB-int32(uint32(aB)>>(uint(eb)%32))
aU: *_u16(a,uint32(aA))=uint16(ec)
ed=bs+1
if d7+d8!=ed{aA=aA+2
bs=ed
goto aS
}
ik=int32(*_u16(a,uint32(br)))
il=ik+base.B2i32(uint32(d9)<32)
*_u16(a,uint32(br))=uint16(il)
c:ep=int32(*_u8(a,uint32(l2)+uint32(_consts[238])))
if ep!=2{goto y
}
eq=0
iv=int32(*_u8(a,uint32(b)))
if base.B2i32(x==eq)|base.B2i32(iv==eq)!=0{goto y
}
iw=int32(*_u8(a,uint32(b)+132))
if X|iw!=0{goto m
}
ix=int32(*_u16(a,uint32(b)+155))
iy= *_i32(a,uint32(l2+ix&7<<2)+uint32(_consts[259]))
if iy!=0{goto m
}
if h==0{goto n
}
iz= *_i32(a,uint32(l2)+uint32(_consts[228]))
iA= *_i32(a,uint32(iz))
iB=int32(*_u16(a,uint32(iA)+155))
iC= *_i32(a,uint32(i+iB&7<<2)+uint32(_consts[275]))
if iC!=0{goto aV
}
iD=int32(*_u8(a,uint32(l5)+uint32(_consts[260])))
l=iD
aW:iE= *_i32(a,uint32(l0)+uint32(_consts[276]))
iF= *_i32(a,uint32(l2)+uint32(_consts[277]))
er=2
iG= *_i32(a,uint32(iE+iF<<(uint(er)%32)))
iH= *_i32(a,uint32(l2)+224)
*_i32(a,uint32(l2)+uint32(_consts[262]))=l2+iH&31+4484
iI= *_i32(a,uint32(l2)+228)
*_i32(a,uint32(l2)+uint32(_consts[263]))=iG+iI
es=l<<(uint(er)%32)
iJ= *_i32(a,uint32(es)+uint32(_consts[278]))
iK= *_i32(a,uint32(es)+uint32(_consts[279]))
n=0
aX:if C<=n{goto n
}
o=0
aY:if D<=o{goto aZ
}
iL=m.G0
iM=m.G4
if iL-iM<65536{goto a0
}
iN=m.G0
m.G0=iN-32
iO= *_i32(a,uint32(l2)+uint32(_consts[228]))
aD= *_i32(a,uint32(iO))
bz=int32(*_u8(a,uint32(aD)))
et=Fn29389(m,i,bz)
a=m.M
eu=Fn29390(m,i,bz)
a=m.M
iP=Fn29391(m,bz,n,o)
a=m.M
if et<=n{goto h
}
if eu<=o{goto h
}
ev=iP+aD+134
iQ=int32(*_u8(a,uint32(ev)))
if iQ==l{goto a1
}
if l==1{goto a2
}
ew=l<<2
ex= *_i32(a,uint32(ew)+uint32(_consts[278]))
ey=eu-o
if ex<ey{goto a3
}
ez=ey
a4:eA= *_i32(a,uint32(ew)+uint32(_consts[279]))
eB=et-n
if eA<eB{goto a5
}
eC=eB
a6:eD=int32(*_u8(a,uint32(l)+uint32(_consts[280])))
eE=eD<<2
iV= *_i32(a,uint32(eE)+uint32(_consts[279]))
iW= *_i32(a,uint32(eE)+uint32(_consts[278]))
aE=0
a7:if eC<=aE{goto h
}
aF=0
a8:if ez<=aF{goto a9
}
Fn29368(m,i,eD,n+aE,o+aF)
a=m.M
aF=aF+iW
goto a8
W:if aK!=0{H=bN
goto i
}
bR=1
fk=int32(*_u8(a,uint32(l2)+236))
if fk!=bR{H=bR
goto i
}
bS=0
fl=int32(*_u8(a,uint32(b)+155))
if fl&128!=0{H=bS
goto i
}
fm=int32(*_i8(a,uint32(b)+16))
if 0<fm{H=bS
goto i
}
fn=int32(*_u8(a,uint32(b)+3))
H=base.B2i32(fn==13)
i: *_i32(a,uint32(l2)+uint32(_consts[281]))=H
Z=0
ba:if Z==Y{goto bb
}
gs=int32(*_u16(a,uint32(b)+155))
gt=int32(*_u8(a,uint32(l0+260904+gs&7)))
Fn27618(m,l0,l2,l5,Z,h,gt)
a=m.M
gu=m.ExcPending
if gu!=0{goto b
}
Z=Z+1
goto ba
bb:fo=int32(*_u8(a,uint32(l0)+uint32(_consts[282])))
if fo!=0{goto o
}
fp=int32(*_u8(a,uint32(l0)+uint32(_consts[283])))
if fp==0{goto o
}
fq=int32(*_u8(a,uint32(l0)+uint32(_consts[284])))
if fq!=1{goto o
}
fr=0
*_u8(a,uint32(b)+132)=uint8(fr)
o:bT=0
*_i32(a,uint32(l2)+uint32(_consts[281]))=bT
fs=int32(*_u8(a,uint32(l0)+uint32(_consts[256])))
if fs==bT{goto p
}
if int32(1)<<(uint(l5)%32)&57351!=0{goto bc
}
bU=0
bd:if bU!=0{goto p
}
if h!=0{goto z
}
ft=int32(*_u8(a,uint32(b)+130))
if ft==0{goto z
}
fu= *_i32(a,uint32(l2)+uint32(_consts[285]))
fv=int32(*_u8(a,uint32(l5)+uint32(_consts[268])))
fw=int32(*_u8(a,uint32(l5)+uint32(_consts[266])))
*_i32(a,uint32(l2)+uint32(_consts[285]))=fu+fv*fw
z:if aK!=0{goto be
}
bV=2
bf:f=0
bg:if f==bV{goto p
}
if h!=0{goto A
}
fx=int32(*_u8(a,uint32(f+(b+130))))
if fx==0{goto A
}
fy=int32(*_u8(a,uint32(l1)+uint32(_consts[272])))
fz=m.G0
c=fz-32
m.G0=c
aJ=0
*_i64(a,uint32(c)+24)=aJ
*_i64(a,uint32(c)+16)=aJ
*_i64(a,uint32(c)+8)=aJ
*_i64(a,uint32(c))=aJ
if f!=0{goto bh
}
bW=25872
bi: *_i32(a,uint32(c)+28)=l2+bW
fA= *_i32(a,uint32(l2)+uint32(_consts[273]))
if f!=0{goto bj
}
bX=9944
bk: *_i32(a,uint32(c)+24)=fA+bX
aL=l2+f*1336
fB= *_i32(a,uint32(aL+352))
*_i32(a,uint32(c)+20)=fB
fC= *_i32(a,uint32(l2)+uint32(_consts[228]))
fD= *_i32(a,uint32(fC))
fE=int32(*_u8(a,uint32(fD+f+130)))
bY=aL+248
fF= *_i32(a,uint32(bY))
bZ= *_i32(a,uint32(l2)+uint32(_consts[286]))
b0= *_i32(a,uint32(l2)+uint32(_consts[287]))
b1=int32(*_u8(a,uint32(l5)+uint32(_consts[288])))
b2=aL+244
fG= *_i32(a,uint32(b2))
b3=int32(uint32(b1)>>(uint(fG)%32))
if uint32(b3)<4{goto bl
}
b4=0
bm:aa=0
fH=base.B2i32(aa<f)
if aa<f{goto bn
}
aM=aa
bo: *_i32(a,uint32(c)+12)=aM+b3
b5=int32(*_u8(a,uint32(l5)+uint32(_consts[289])))
if uint32(int32(uint32(b5)>>(uint(fF)%32)))<4{goto bp
}
b6=0
bq:if aa<f{goto br
}
b7=0
bs:b8=31
b9=3
fI= *_i32(a,uint32(bY))
*_i32(a,uint32(c))=b7+(b0&(b0>>(uint(b8)%32))>>(uint(b9)%32)+b5)>>(uint(fI)%32)
*_i32(a,uint32(c)+8)=fE
fJ= *_i32(a,uint32(b2))
*_i32(a,uint32(c)+4)=(b1+bZ&(bZ>>(uint(b8)%32))>>(uint(b9)%32))>>(uint(fJ)%32)+aM
ca= *_i32(a,uint32(l3))
fK=int32(*_u8(a,uint32(ca)))
fL= *_i32(a,uint32(c)+20)
fM=int32(*_u8(a,uint32(fL)))
fN=fK&248|fM&7
*_u8(a,uint32(ca))=uint8(fN)
cb= *_i32(a,uint32(l3))
fO=int32(*_u8(a,uint32(cb)))
fP=fO|240
*_u8(a,uint32(cb))=uint8(fP)
fQ= *_i32(a,uint32(l3))
ab=1
*_i32(a,uint32(l3))=fQ+ab
fR=m.G0
d=fR-16
ac= *_i32(a,uint32(c)+8)
cc=ac-ab
if cc<=ab{goto bt
}
cd=cc
bu:aN=1
fS= *_i32(a,uint32(c)+4)
aO=fS-aN
ce= *_i32(a,uint32(c))
cf=aO+ce
if cf<=aN{goto bv
}
cg=cf
bw:fT= *_i32(a,uint32(c)+24)
I= *_i32(a,uint32(c)+12)
J= *_i32(a,uint32(c)+20)
r=1
bx:if r!=cg{goto by
}
m.G0=c+32
A:f=f+1
goto bg
p:cL=int32(*_u8(a,uint32(l1)+uint32(_consts[272])))
aU=0
gb=m.G0
j=gb-16
m.G0=j
gc= *_i32(a,uint32(l2)+uint32(_consts[228]))
gd= *_i32(a,uint32(gc))
ge= *_i32(a,uint32(l0)+uint32(_consts[230]))
gf=int32(*_u8(a,uint32(ge)+77))
*_u16(a,uint32(j)+14)=uint16(aU)
*_u8(a,uint32(j)+13)=uint8(h)
*_u8(a,uint32(j)+12)=uint8(cL)
*_i32(a,uint32(j)+8)=aU
*_i32(a,uint32(j)+4)=l2
*_i32(a,uint32(j))=l0
if gf!=0{goto bz
}
aV=3
bA:cM=l2+224
gg=int32(*_u8(a,uint32(gd)+132))
if gg!=0{goto bB
}
if cL!=0{goto bC
}
cS=18712
bD:aj=l2+248
P=aU
bE:if aV==P{goto q
}
if P!=0{goto bF
}
bG:gn= *_i32(a,uint32(aj))
gp= *_i32(a,uint32(aj-4))
gq=int32(*_u8(a,uint32(gn+(l5<<2+24791040+gp<<1))))
Fn27610(m,cM,gq,P,cS,j)
a=m.M
gr=m.ExcPending
if gr!=0{goto b
}
aj=aj+1336
P=P+1
goto bE
bc:bU=base.B2i32(uint32(l5)<=15)
goto bd
be:bV=1
goto bf
bh:bW=26992
goto bi
bj:bX=10574
goto bk
bl:b4=2
goto bm
bn:aM=b4
goto bo
bp:b6=2
goto bq
br:b7=b6
goto bs
bt:cd=ab
goto bu
bv:cg=aN
goto bw
by:ch=r-ce
if r<aO{goto bH
}
ci=aO
bI:g=ci
bJ:if g<=ch|ch>>31{goto bK
}
cj=0
s=r-g
if base.B2i32(g!=cj)!=base.B2i32(cj<s){goto bL
}
co=J+s*I
cp=1
cq=g-cp
t=int32(*_u8(a,uint32(co+cq)))
*_u8(a,uint32(d)+13)=uint8(t)
cr=J+(s-cp)*I
u=int32(*_u8(a,uint32(cr+g)))
*_u8(a,uint32(d)+14)=uint8(u)
K=int32(*_u8(a,uint32(cq+cr)))
*_u8(a,uint32(d)+15)=uint8(K)
fU=int32(*(*uint8)(unsafe.Add(a,_consts[290])))
*_u8(a,uint32(d)+12)=uint8(fU)
fV=int32(*(*uint16)(unsafe.Add(a,_consts[291])))
*_u16(a,uint32(d)+10)=uint16(fV)
if u==t{goto bM
}
aP=K&255
if t!=aP{goto bN
}
fY=3
*_u8(a,uint32(d)+10)=uint8(fY)
L=2
bO:if u!=255{goto bP
}
cy=L
bQ: *_u8(a,uint32(d)+14)=uint8(K)
f1=1
*_u8(a,uint32(d)+11)=uint8(f1)
v=cy
d:aQ=int32(*_u8(a,uint32(co+g)))
N=0
ae=aQ
bR:if N!=v{goto bS
}
cA=ae
bT:cB=0
O=cB
aR=cB
bU:if O==v{goto bV
}
f2=int32(*_u8(a,uint32(O)+uint32(_consts[292])))
f3=int32(*_u8(a,uint32(d+10+O)))
O=O+1
aR=f2*f3+aR
goto bU
bH:ci=r
goto bI
bK:r=r+1
goto bx
r:cD= *_i32(a,uint32(l3))
f4=int32(*_u8(a,uint32(cD)))
f5=f4&248|ag&7
*_u8(a,uint32(cD))=uint8(f5)
cE= *_i32(a,uint32(l3))
f6=int32(*_u8(a,uint32(cE)))
f7=f6&15|af<<4
*_u8(a,uint32(cE))=uint8(f7)
f8= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=f8+1
if fy==0{goto bW
}
cF=fT+(ac-2)*90+af*18
aS=cF+ac<<1
cG=int32(*_u16(a,uint32(aS)))
cH=4
cI=int32(uint32(cG)>>(uint(cH)%32))+base.B2i32(3<ac)+cH
ah=cF
aT=0
bX:ai=int32(*_u16(a,uint32(ah)))
if aT<base.I32_extend8_s(ag){goto bY
}
cJ=ai-int32(uint32(ai)>>(uint(cI)%32))
bZ: *_u16(a,uint32(ah))=uint16(cJ)
cK=aT+1
if cd!=cK{ah=ah+2
aT=cK
goto bX
}
f9=int32(*_u16(a,uint32(aS)))
ga=f9+base.B2i32(uint32(cG)<32)
*_u16(a,uint32(aS))=uint16(ga)
bW:g=g-1
goto bJ
b0:cw=0
if ad!=cn{goto b1
}
cx=cw
b2:af=cw
ag=cx
goto r
bL:if 0<s{goto b3
}
ck=s*I
cl=ck
cm=J+ck+g-1
b4:cn=int32(*_u8(a,uint32(cm)))
ad=int32(*_u8(a,uint32(cl+J+g)))
if uint32(cn)<=uint32(ad){goto b0
}
af=0
ag=ad+1
goto r
b3:cl=s*I
cm=J+(s-1)*I+g
goto b4
B: *_u8(a,uint32(d)+13)=uint8(u)
*_u8(a,uint32(d)+10)=uint8(cv)
f0=2
*_u8(a,uint32(d)+11)=uint8(f0)
*_u8(a,uint32(d)+14)=uint8(t)
v=cu
goto d
bP:if uint32(t)<=uint32(u){v=L
goto d
}
if t==aP{v=L
goto d
}
cu=L
cv=2
goto B
b5:ct=2
if u==255{cy=ct
goto bQ
}
cu=ct
cv=3
goto B
bN:if u==aP{goto b5
}
L=3
goto bO
b6:fZ=5
*_u8(a,uint32(d)+10)=uint8(fZ)
v=1
goto d
bM:fW=4
*_u8(a,uint32(d)+10)=uint8(fW)
cs=255
*_u8(a,uint32(d)+14)=uint8(cs)
if t==K&cs{goto b6
}
*_u8(a,uint32(d)+14)=uint8(K)
fX=1
*_u8(a,uint32(d)+11)=uint8(fX)
v=2
goto d
b1:cx=ad
goto b2
C:N=N+1
ae=cC
goto bR
bS:cz=int32(*_u8(a,uint32(d+13+N)))
if uint32(aQ)<uint32(cz){goto b7
}
if aQ!=cz{cC=ae
goto C
}
cA=N
goto bT
b7:cC=ae+1
goto C
bV:af=9-aR&255
ag=cA
goto r
bY:cJ=ai+(32768-ai)>>(uint(cI)%32)
goto bZ
bz:aV=1
goto bA
q:m.G0=j+16
goto v
bB:gh=int32(*_u8(a,uint32(cM)+12))
cN=1
cO=gh*(aV-cN)
y=l2+316
aW=cO|cO>>31+cN
b8:if aW==0{goto q
}
gi= *_i32(a,uint32(y-68))
gj= *_i32(a,uint32(y-72))
cP=int32(*_u8(a,uint32(gi+(l5<<2+24791040+gj<<1))))
cQ=int32(*_u8(a,uint32(cP)+uint32(_consts[293])))
if cQ!=0{goto b9
}
ca:cR=int32(*_u8(a,uint32(cP)+uint32(_consts[294])))
if cR!=0{goto cb
}
cc:y=y+1336
aW=aW-1
goto b8
b9:gk= *_i32(a,uint32(y-4))
base.MemoryFill(m,gk,int32(0),cQ)
goto ca
cb:gl= *_i32(a,uint32(y))
base.MemoryFill(m,gl,int32(0),cR)
goto cc
bC:cS=18711
goto bD
bF:gm=int32(*_u8(a,uint32(l2)+236))
if gm!=1{goto q
}
goto bG
b:return
X:cV=cU
goto Y
Z:cX=cW
goto aa
ab:cZ=2
goto ac
ae:gx=int32(*_i8(a,uint32(b+16+Q)))
c0=Fn26790(m,E,gx)
a=m.M
if c0!=0{goto cd
}
z=0
ce:gy= *_i32(a,uint32(aY))
if z==0{goto D
}
c1=0
if c1<Y{goto cf
}
aZ=c1
cg:if 3<=aZ{goto ch
}
c2=aZ
ci:R=0
S=l2+248
cj:if R==c2<<2{goto D
}
gz= *_i32(a,uint32(l2)+uint32(_consts[228]))
gA= *_i32(a,uint32(gz))
gB=int32(*_u8(a,uint32(gA)))
gC= *_i32(a,uint32(R+(z+40)))
a0=base.B2i32(R!=0)<<2
gD= *_i32(a,uint32(z+16+a0))
gE= *_i32(a,uint32(a0+(z+24)))
gF= *_i32(a,uint32(a0+(z+32)))
c3=4
gG= *_i32(a,uint32(S-c3))
gH= *_i32(a,uint32(S))
Fn26793(m,S+Q*20+24,gB,gC,gD,gE,gF,G,F,gy,gG,gH)
a=m.M
R=R+c3
S=S+1336
goto cj
cd:z=c0+1228
goto ce
ck:Q=Q+1
aY=aY+4
goto ad
D:goto ck
cf:aZ=Y
goto cg
ch:c2=3
goto ci
af:gJ= *_i32(a,uint32(l0)+uint32(_consts[230]))
a2=gJ
a3=0
goto u
ag:c5=0
goto ah
ai:Fn29660(m,E,i)
a=m.M
gP=m.ExcPending
if gP!=0{goto b
}
goto aj
k:m.G0=e+224
hc=int32(*_u8(a,uint32(l1)+uint32(_consts[272])))
hd=m.G0
k=hd-16
m.G0=k
he= *_i32(a,uint32(l2)+224)
hf= *_i32(a,uint32(l0)+uint32(_consts[295]))
if hf<=he{goto j
}
hg= *_i32(a,uint32(l2)+228)
hh= *_i32(a,uint32(l0)+uint32(_consts[296]))
if hh<=hg{goto j
}
hi= *_i32(a,uint32(l2)+uint32(_consts[228]))
hj= *_i32(a,uint32(hi))
hk= *_i32(a,uint32(l0)+uint32(_consts[230]))
hl=int32(*_u8(a,uint32(hk)+77))
ds=0
*_u16(a,uint32(k)+14)=uint16(ds)
*_u8(a,uint32(k)+13)=uint8(h)
*_u8(a,uint32(k)+12)=uint8(hc)
*_i32(a,uint32(k)+8)=ds
*_i32(a,uint32(k)+4)=l2
*_i32(a,uint32(k))=l0
if hl!=0{goto cl
}
bc=3
cm:hm=int32(*_u8(a,uint32(hj)+132))
if hm==0{goto cn
}
hx=int32(*_u8(a,uint32(l2+224)+12))
dI=1
dJ=hx*(bc-dI)
B=l2+316
bi=dJ|dJ>>31+dI
co:if bi!=0{goto cp
}
j:m.G0=k+16
goto v
ak:c7=1
goto al
an:g0=int32(*_u8(a,uint32(l2)+236))
if g0!=1{goto k
}
goto ao
ap:da=int32(*_u8(a,uint32(A)+uint32(_consts[297])))
if p!=0{goto cq
}
dc=da
cr:al=dc&255
goto aq
cq:a5=da&255
db=3
switch a5-11{case 0,1:a6=db
goto E
case 2,3,4,5:goto cs
case 6:goto ct
case 7:goto cu
default:}
if a5==4{a6=db
goto E
}
cs:a6=a5
E:a7=a6
F:dc=a7
goto cr
ct:a7=9
goto F
cu:a7=10
goto F
ar:g6= *_i32(a,uint32(ak)+72)
base.MemoryCopy(m,de,g6,dg)
goto as
at:base.MemoryCopy(m,df,g5,dh)
goto au
av:dk=T
goto aw
ax:dm=U
goto ay
aA:a8=am+dk
if uint32(a8)<uint32(T){goto cv
}
dq=T
cw:an=0
a9=dp
cx:if uint32(U)<=uint32(an){goto cy
}
ba=an+dm
if uint32(ba)<uint32(U){goto cz
}
dr=U
cA:bb=a9
ao=am
cB:if uint32(dq)<=uint32(ao){goto cC
}
ap=an
aq=bb
cD:if uint32(ap)<uint32(dr){goto cE
}
bb=aq
ao=ao+g9
goto cB
cv:dq=a8
goto cw
cy:am=a8
dp=a9
goto az
cz:dr=ba
goto cA
cC:an=ba
a9=bb
goto cx
cE:Fn27614(m,p,aq,ao,ap,A,al,e+8,h)
a=m.M
hb=m.ExcPending
if hb!=0{goto b
}
ap=ap+ha
aq=aq+g7*g8
goto cD
cl:bc=1
goto cm
cn:w=0
cF:if w==bc{goto j
}
if w!=0{goto cG
}
cH:dt=l2+240+w*1336
ho= *_i32(a,uint32(dt)+4)
du=ho<<1
dv= *_i32(a,uint32(dt)+8)
ar=int32(*_u8(a,uint32(l5<<2+24791040+du+dv)))
V=int32(*_u8(a,uint32(ar)+uint32(_consts[298])))
W=int32(*_u8(a,uint32(ar)+uint32(_consts[299])))
dw=0
hp= *_i32(a,uint32(l2)+uint32(_consts[228]))
hq= *_i32(a,uint32(hp))
hr=int32(*_u16(a,uint32(hq)+155))
hs= *_i32(a,uint32(l2+7036+hr&7<<2))
if hs!=0{q=dw
goto e
}
bd=int32(*_u8(a,uint32(ar)+uint32(_consts[300])))
if w==0{goto G
}
dx=3
switch bd-11{case 0,1:q=dx
goto e
case 2,3,4,5:goto G
case 6:goto cI
case 7:goto cJ
default:}
if bd==4{q=dx
goto e
}
G:q=bd
e:dy=int32(*_u8(a,uint32(dv+du)+uint32(_consts[249])))
dz=int32(*_u8(a,uint32(dy)+uint32(_consts[298])))
if uint32(V)<uint32(dz){goto cK
}
dA=dz
cL:dB=int32(*_u8(a,uint32(dy)+uint32(_consts[299])))
if uint32(W)<uint32(dB){goto cM
}
dC=dB
cN:dD=q<<2
ht= *_i32(a,uint32(dD)+uint32(_consts[301]))
hu= *_i32(a,uint32(dD)+uint32(_consts[302]))
dE=int32(*_u8(a,uint32(q)+uint32(_consts[303])))
hv=int32(*_u8(a,uint32(dE)+uint32(_consts[298])))
hw=int32(*_u8(a,uint32(dE)+uint32(_consts[299])))
as=dw
dF=0
cO:if uint32(as)<uint32(V){goto cP
}
w=w+1
goto cF
cG:hn=int32(*_u8(a,uint32(l2)+236))
if hn!=1{goto j
}
goto cH
cI:q=9
goto e
cJ:q=10
goto e
cK:dA=V
goto cL
cM:dC=W
goto cN
cP:be=as+dA
if uint32(be)<uint32(V){goto cQ
}
dG=V
cR:at=0
bf=dF
cS:if uint32(W)<=uint32(at){goto cT
}
bg=at+dC
if uint32(bg)<uint32(W){goto cU
}
dH=W
cV:au=as
bh=bf
cW:if uint32(dG)<=uint32(au){goto cX
}
av=at
aw=bh
cY:if uint32(dH)<=uint32(av){goto cZ
}
Fn29700(m,l2,q,ar,au,av,aw,w,k)
a=m.M
av=av+hw
aw=aw+ht*hu
goto cY
cQ:dG=be
goto cR
cT:as=be
dF=bf
goto cO
cU:dH=bg
goto cV
cX:at=bg
bf=bh
goto cS
cZ:au=au+hv
bh=aw
goto cW
cp:hy= *_i32(a,uint32(B-68))
hz= *_i32(a,uint32(B-72))
dK=int32(*_u8(a,uint32(hy+(l5<<2+24791040+hz<<1))))
dL=int32(*_u8(a,uint32(dK)+uint32(_consts[293])))
if dL!=0{goto c0
}
c1:dM=int32(*_u8(a,uint32(dK)+uint32(_consts[294])))
if dM!=0{goto c2
}
c3:B=B+1336
bi=bi-1
goto co
c0:hA= *_i32(a,uint32(B-4))
base.MemoryFill(m,hA,int32(0),dL)
goto c1
c2:hB= *_i32(a,uint32(B))
base.MemoryFill(m,hB,int32(0),dM)
goto c3
s:iq= *_i32(a,uint32(l0)+uint32(_consts[295]))
ej=iq-G
if ej<C{goto c4
}
bt=C
c5:ek=0
if ek<bt{goto c6
}
el=ek
c7:ir= *_i32(a,uint32(l0)+uint32(_consts[296]))
em=ir-F
if em<D{goto c8
}
bu=D
c9:en=0
if en<bu{goto da
}
eo=en
db:bv=0
bw=bI
dc:if el!=bv{goto dd
}
it=int32(*_u8(a,uint32(l5)+uint32(_consts[260])))
if it==aC&255{goto c
}
iu= *_i32(a,uint32(l2)+uint32(_consts[304]))
*_i32(a,uint32(l2)+uint32(_consts[304]))=iu+1
goto c
de:ip=int32(*_u8(a,uint32(b)+133))
aC=ip
goto s
H:in= *_i32(a,uint32(l2+ee<<2)+uint32(_consts[259]))
if in!=0{aC=0
goto s
}
if l5==0{goto df
}
ef=int32(*_u8(a,uint32(dN)+uint32(_consts[305])))
eg=int32(*_u8(a,uint32(l5)+uint32(_consts[260])))
io=int32(*_u8(a,uint32(eg)+uint32(_consts[306])))
if uint32(ef)<uint32(io){goto dg
}
eh=eg
dh:ei=eh
di:aC=ei
goto s
l:if x==0{goto de
}
im=int32(*_u16(a,uint32(b)+155))
ee=im&7
goto H
aB:hJ=int32(*_u8(a,uint32(b)+132))
if X|hJ!=0{ee=dO
goto H
}
hK=int32(*_u8(a,uint32(l1)+uint32(_consts[272])))
hL= *_i32(a,uint32(l2)+uint32(_consts[228]))
hM= *_i32(a,uint32(hL))
hN=int32(*_u16(a,uint32(hM)+155))
hO= *_i32(a,uint32(i+hN&7<<2)+uint32(_consts[275]))
if hO!=0{goto dj
}
hP=int32(*_u8(a,uint32(l5)+uint32(_consts[260])))
bj=hP
dk:hQ= *_i32(a,uint32(l0)+uint32(_consts[276]))
hR= *_i32(a,uint32(l2)+uint32(_consts[277]))
dP=2
hS= *_i32(a,uint32(hQ+hR<<(uint(dP)%32)))
hT= *_i32(a,uint32(l2)+224)
*_i32(a,uint32(l2)+uint32(_consts[262]))=l2+hT&31+4484
hU= *_i32(a,uint32(l2)+228)
*_i32(a,uint32(l2)+uint32(_consts[263]))=hS+hU
dQ=bj<<(uint(dP)%32)
hV= *_i32(a,uint32(dQ)+uint32(_consts[278]))
hW= *_i32(a,uint32(dQ)+uint32(_consts[279]))
ax=0
dl:if C<=ax{goto c
}
ay=0
dm:if D<=ay{goto dn
}
Fn29365(m,l2,i,bj,0,ax,ay,hK&255)
a=m.M
ay=ay+hV
goto dm
dj:bj=0
goto dk
dn:ax=ax+hW
goto dl
aC:hX= *_i32(a,uint32(l2)+uint32(_consts[304]))
*_i32(a,uint32(l2)+uint32(_consts[304]))=hX+1
goto aD
aE:h5=int32(*_i8(a,uint32(bm)+16))
if h5<=0{bn=dT
goto w
}
goto aF
aG:h9=int32(*_i8(a,uint32(bo)+16))
if h9<=0{bp=dV
goto x
}
goto aH
aJ:ig=int32(*_u8(a,uint32(dX)+uint32(_consts[280])))
dW=ig
bq=bq+1
goto aI
aK:d1=dZ
goto aL
aM:d2=d0
goto aN
aO:d3=dZ+d0
goto aP
aQ:d7=d6
goto aR
aT:ec=aB+(32768-aB)>>(uint(eb)%32)
goto aU
df:ei=0
goto di
dg:eh=ef
goto dh
c4:bt=ej
goto c5
c6:el=bt
goto c7
c8:bu=em
goto c9
da:eo=bu
goto db
dd:bx=eo
by=bw
do:if bx==0{bv=bv+1
bw=fh<<2+bw
goto dc
}
is= *_i32(a,uint32(by))
*_u8(a,uint32(is)+133)=uint8(aC)
bx=bx-1
by=by+4
goto do
n:i9=int32(*_u8(a,uint32(b)+155))
if i9&128==0{goto dp
}
dq:jb=int32(*_u8(a,uint32(l2)+236))
if jb!=0{goto f
}
jc= *_i32(a,uint32(l2)+uint32(_consts[228]))
eQ= *_i32(a,uint32(jc))
bC=int32(*_u8(a,uint32(eQ)))
jd=int32(*_u16(a,uint32(eQ)+155))
je= *_i32(a,uint32(l2+jd&7<<2)+uint32(_consts[259]))
if je!=0{goto dr
}
if int32(1)<<(uint(bC)%32)&2033663==0{goto f
}
if int32(base.Ui32(int32(3083263))>>(uint(bC)%32))&1==0{goto f
}
ds:ji=int32(*_u8(a,uint32(b)))
jj=int32(*_u8(a,uint32(b)+133))
Fn26370(m,i,ji,jj)
a=m.M
jk=m.ExcPending
if jk!=0{goto b
}
f:if h!=0{goto a
}
jl= *_i32(a,uint32(l0)+uint32(_consts[307]))
if jl!=0{goto a
}
jm= *_i32(a,uint32(l0)+uint32(_consts[308]))
if jm!=0{goto a
}
jn= *_i32(a,uint32(l0)+uint32(_consts[309]))
if jn==0{goto a
}
jo= *_i32(a,uint32(l0))
jp= *_i32(a,uint32(jo)+uint32(_consts[310]))
if jp!=0{goto dt
}
du:ju=int32(*_u8(a,uint32(b)+16))
if ju!=1{goto a
}
jv=int32(*_u16(a,uint32(b)+155))
if 2<uint32(jv&7){goto a
}
jw= *_i32(a,uint32(l0)+uint32(_consts[295]))
eR=1
eS=(jw-G)>>(uint(eR)%32)
eT=int32(uint32(C)>>(uint(eR)%32))
if eS<eT{goto dv
}
bD=eT
dw:eU=0
if eU<bD{goto dx
}
eV=eU
dy:eW= *_i32(a,uint32(l0)+uint32(_consts[296]))
eX=1
eY=(eW-F)>>(uint(eX)%32)
eZ=int32(uint32(D)>>(uint(eX)%32))
if eY<eZ{goto dz
}
bE=eZ
dA:e0=0
if e0<bE{goto dB
}
e1=e0
dC:e2=int32(*_u16(a,uint32(b)+8))
e3=15
e4=base.I32_extend16_s(e2)>>(uint(e3)%32)
e5=65535
e6=10
e7=int32(*_u16(a,uint32(b)+10))
e8=base.I32_extend16_s(e7)>>(uint(e3)%32)
bF=1
aI=0
dD:if aI==eV{goto a
}
bG=e1
bH=eW>>(uint(bF)%32)*(G>>(uint(bF)%32))+F>>(uint(bF)%32)
dE:if bG!=0{goto dF
}
aI=aI+1
goto dD
t: *_u8(a,uint32(b)+133)=uint8(aG)
eK=int32(*_u8(a,uint32(l2)+uint32(_consts[311])))
eL=int32(*_u8(a,uint32(l2)+uint32(_consts[312])))
bB=0
i2=int32(*_u8(a,uint32(b)+132))
if X|base.B2i32(i2!=bB)==bB{aH=bB
goto I
}
i3=int32(*_u8(a,uint32(b)+155))
if i3&128!=0{aH=1
goto I
}
i4=int32(*_i8(a,uint32(b)+16))
aH=base.B2i32(0<i4)
I:i5= *_i32(a,uint32(l2)+uint32(_consts[263]))
eM=2
eN=aG&255<<(uint(eM)%32)
i6=int32(*_u8(a,uint32(eN)+uint32(_consts[270])))
if aH!=0{goto dG
}
eO=i6
dH:Fn27133(m,i5,eO&255,eK)
a=m.M
i7= *_i32(a,uint32(l2)+uint32(_consts[262]))
i8=int32(*_u8(a,uint32(eN)+uint32(_consts[269])))
if aH!=0{goto dI
}
eP=i8
dJ:Fn27133(m,i7,eP&255,eL)
a=m.M
goto n
dK:i1=int32(*_u8(a,uint32(b)+133))
if l5!=0{goto dL
}
eJ=0
dM:aG=eJ
goto t
m:iY=int32(*_u16(a,uint32(b)+155))
iZ= *_i32(a,uint32(l2+iY&7<<2)+uint32(_consts[259]))
if iZ!=0{aG=0
goto t
}
if l5==0{goto dN
}
eF=int32(*_u8(a,uint32(ep)+uint32(_consts[305])))
eG=int32(*_u8(a,uint32(l5)+uint32(_consts[260])))
i0=int32(*_u8(a,uint32(eG)+uint32(_consts[306])))
if uint32(eF)<uint32(i0){goto dO
}
eH=eG
dP:eI=eH
dQ:aG=eI
goto t
y:if x==0{goto dK
}
goto m
aV:l=0
goto aW
aZ:n=n+iK
goto aX
dR:o=o+iJ
goto aY
a0:base.Wasm_trap_unreachable()
for{}
J:iX=m.G0
m.G0=iX+32
goto dR
h:goto J
a1: *_u8(a,uint32(aD)+133)=uint8(l)
iR= *_i32(a,uint32(l2)+uint32(_consts[263]))
iS= *_i32(a,uint32(l2)+uint32(_consts[262]))
Fn29392(m,iR+o,iS+n,l,l)
a=m.M
goto J
a2:bA=0
*_u8(a,uint32(ev))=uint8(bA)
*_u8(a,uint32(aD)+133)=uint8(bA)
iT= *_i32(a,uint32(l2)+uint32(_consts[263]))
iU= *_i32(a,uint32(l2)+uint32(_consts[262]))
Fn29392(m,iT+o,iU+n,bA,1)
a=m.M
goto h
a3:ez=ex
goto a4
a5:eC=eA
goto a6
a9:aE=aE+iV
goto a7
dN:eI=0
goto dQ
dO:eH=eF
goto dP
dL:eJ=i1
goto dM
dG:eO=eK<<(uint(eM)%32)
goto dH
dI:eP=eL<<2
goto dJ
dp:ja=int32(*_i8(a,uint32(b)+16))
if ja<=0{goto f
}
goto dq
dr:jf= *_i32(a,uint32(l2)+1584)
jg= *_i32(a,uint32(l2)+1580)
jh=int32(*_u8(a,uint32(jf+(bC<<2+24791040+jg<<1))))
if jh==0{goto ds
}
goto f
a:return
dt:jq= *_i32(a,uint32(l0)+uint32(_consts[313]))
jr= *_i32(a,uint32(jq)+uint32(_consts[314]))
if jr!=0{goto a
}
js= *_i32(a,uint32(l0)+uint32(_consts[315]))
jt= *_i32(a,uint32(l0)+uint32(_consts[316]))
if js!=jt-1{goto a
}
goto du
dv:bD=eS
goto dw
dx:eV=bD
goto dy
dz:bE=eY
goto dA
dB:e1=bE
goto dC
dF:jx= *_i32(a,uint32(l0)+uint32(_consts[317]))
jy= *_i32(a,uint32(l0)+uint32(_consts[296]))
e9=jx+aI*(jy>>1)+bH
if base.B2i32(uint32((e2^e4-e4)&e5)<uint32(e6))&base.B2i32(uint32((e7^e8-e8)&e5)<uint32(e6))!=0{goto dS
}
fb=0
dT: *_u8(a,uint32(e9))=uint8(fb)
dU:fc=1
bG=bG-fc
bH=bH+fc
goto dE
dS:fa=int32(*_u8(a,uint32(e9)))
if fa==255{goto dU
}
fb=fa+1
goto dT
}
func Fn29397(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var a1,gC,f,cW,cX,cY,cZ,c0,gD,a2,a3,c1,a4,gE,c2,c3 int32
var a5,H,gF,c4,gG,gH,gI,ag,d,w,c5,c6,c7,gJ,gK,gL int32
var c8,I,c,c9,n,ah,e,a6,a7,a8,da,a9,ba,bb,bc,bd int32
var gM,db,dc,be,dd,gN,gO,x,y,ai,de,gP,df,dg,gQ,dh int32
var gR,di,gS,gT,gU,dj,gV,gW,gX,gY,gZ,dk,g0,g1,aj,b int32
var bf,dl,ak,al,bg,dm,bh,g2,dn,bi,do,dp,bj,bk,bl,g3 int32
var dq,g4,g5,dr,ds,dt,bm,du,dv,g6,bn,bo,dw,bp,bq,br int32
var bs,bt,g7,dx,dy,dz,g8,am,z,g9,dA,ha,bu,hb,hc,hd int32
var he,dB,dC,dD,dE,dF,dG,dH,hf,bv,an,bw,bx,ao,ap,by int32
var aq,hg,hh,hi,hj,hk,J,hl,hm,hn,h,dI,dJ,dK,dL,ho int32
var hp,dM,bz,p,q,bA,bB,bC,A,hq,g,i,r,ar,dN,hr int32
var dO,dP,hs,dQ,ht,dR,hu,hv,hw,dS,hx,hy,hz,hA,hB,dT int32
var hC,hD,as,B,hE,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,K int32
var d4,L,N,hF,O,hG,bD,bE,d5,bF,at,bG,bH,d6,d7,d8 int32
var bI,bJ,d9,bK,au,bL,bM,av,ea,eb,ec,ed,aw,hH,hI,ee int32
var ef,eg,eh,ei,ej,ek,el,em,en,eo,P,ep,Q,R,hJ,S int32
var hK,bN,eq,er,bO,ax,es,ay,et,eu,bP,az,bQ,ev,aA,ew int32
var ex,aB,hL,hM,ey,ez,eA,eB,eC,eD,eE,eF,eG,eH,eI,eJ int32
var eK,eL,T,eM,U,V,hN,W,hO,bR,bS,eN,aC,bT,bU,bV int32
var eO,eP,eQ,bW,bX,eR,bY,aD,bZ,b0,aE,eS,eT,eU,eV,aF int32
var hP,hQ,eW,eX,eY,eZ,e0,e1,hR,aG,C,hS,e2,hT,b1,hU int32
var hV,hW,hX,X,b2,hY,b3,e3,e4,e5,e6,e7,e8,e9,fa,hZ int32
var aH,fb,fc,b4,b5,aI,b6,h0,fd,h1,b7,aJ,aK,aL,fe,ff int32
var h2,fg,fh,fi,fj,fk,fl,aM,fm,b8,b9,ca,cb,h3,fn,fo int32
var fp,fq,fr,fs,ft,aN,fu,cc,cd,ce,cf,h4,fv,fw,h5,h6 int32
var h7,cg,fx,fy,fz,fA,fB,fC,fD,fE,h8,aO,Y,h9,ch,ci int32
var aP,cj,ia,D,ib,ic,ck,cl,o,id,s,aQ,fF,fG,cm,ie int32
var fH,cn,fI,fJ,co,cp,cq,ig,fK,aR,fL,ih,ii,fM,fN,cr int32
var cs,ct,ij,ik,fO,il,im,fP,fQ,fR,aS,fS,Z,in,io,fT int32
var ip,iq,fU,ir,is,fV,cu,fW,it,iu,fX,cv,fY,aT,cw,aU int32
var fZ,iv,iw,f0,f1,f2,cx,cy,cz,ix,iy,f3,iz,iA,f4,f5 int32
var f6,f7,aV,f8,aa,iB,iC,f9,iD,iE,ga,iF,iG,iH,iI,iJ int32
var iK,gb,ab,cA,t,gc,gd,iL,cB,cC,ge,cD,cE,cF,cG,cH int32
var iM,gf,ac,j,E,iN,gg,aW,gh,iO,iP,gi,gj,gk,cI,cJ int32
var cK,iQ,iR,gl,iS,iT,gm,gn,gp,gq,aX,gr,ad,iU,iV,gs int32
var iW,iX,gt,iY,iZ,i0,cL,i1,cM,i2,aY,F,i3,gu,i4,cN int32
var i5,i6,i7,G,ae,aZ,i8,i9,gv,a0,ja,jb,gw,gx,cO int32
var jc,cP,cQ,k,jd,je,u,jf,cR,cS,l,jg,jh,v,ji,cT float32
var cU,af,jj,jk,cV,jl,jm,gy,gz,gA,gB,jn,jo,jp,jq,jr float32
_,_=hi,hm
a1=0
gC=m.G0
f=gC-10592
m.G0=f
cW=4176
base.MemoryFill(m,f+4208,a1,cW)
base.MemoryFill(m,f+32,a1,cW)
cX= *_i32(a,uint32(l5)+12)
*_i32(a,uint32(f)+16)=cX
cY=1
cZ= *_i32(a,uint32(l5))
if cZ<=cY{goto K
}
c0=cZ
L:gD= *_i32(a,uint32(l5)+4)
a2=c0-1
a3=gD
c1=cX
a4=f+16|4
M:if a2!=0{goto N
}
a5=0
*_i32(a,uint32(f)+12)=a5
*_i32(a,uint32(f)+8)=a5
H=a5
O:if H==4176{goto P
}
gx=0
cO=1044
base.MemoryFill(m,f+4208+H,gx,cO)
base.MemoryFill(m,f+32+H,gx,cO)
H=H+cO
goto O
K:c0=cY
goto L
Q:return G
N:gE= *_i32(a,uint32(a3))
c2=c1+gE<<2
*_i32(a,uint32(a4))=c2
c3=4
a2=a2-1
a3=a3+c3
c1=c2
a4=a4+c3
goto M
P:gF= *_i32(a,uint32(l5)+8)
c4=l0
gG=l1
gH=l2
gI=l3
ag=l4
d=f
w=a1
c5=gF
c6=l2
c7=l1
gJ=f+56
gK=f+32|4
gL=f+52
R:c8= *(*int32)(unsafe.Add(a,_consts[318]))
I=base.B2i32(c8<=w)
if c8<=w{G=I
goto a
}
c=w*84
c9=c+25467284
n= *_i32(a,uint32(c)+uint32(_consts[319]))
ah=n*1044
e=ah+(d+4208)
if w==0{goto S
}
dc=d+8384
be=1044
base.MemoryCopy(m,dc,e,be)
dd=d+32+ah
base.MemoryCopy(m,e,dd,be)
base.MemoryCopy(m,dd,dc,be)
gN= *_i32(a,uint32(e)+12)
gO= *_i32(a,uint32(e)+8)
x=gN
y=gO
T:ai=d+12
de=int32(*_u8(a,uint32(c)+uint32(_consts[320])))
gP= *_i32(a,uint32(c)+uint32(_consts[321]))
if gP==0{goto U
}
switch de{case 0,1:goto V
case 2:goto W
default:}
j:b=d+32+ah
bf= *_i32(a,uint32(c)+uint32(_consts[322]))
dl=base.B2i32(bf!= -1)
if dl==0{goto X
}
g4= *_i32(a,uint32(b))
if g4!=0{goto Y
}
Z:ds=bf<<2
dt= *_i32(a,uint32(ds+(d+16)))
bm= *_i32(a,uint32(c)+uint32(_consts[323]))
du= *_i32(a,uint32(d)+12)
dv= *_i32(a,uint32(d)+8)
g6= *_i32(a,uint32(ds+c5))
*_i32(a,uint32(b)+16)=g6
*_i32(a,uint32(b)+12)=dv
*_i32(a,uint32(b)+8)=du
*_i32(a,uint32(b)+4)=bm
bn=0
*_i32(a,uint32(b))=bn
if bn<bm{goto aa
}
bo=bn
ab:dw=b+20
if dt==0{goto ac
}
br=dw
bs=dt
bt=bo
ad:if bt==0{goto k
}
g7= *_i32(a,uint32(bs))
*_i32(a,uint32(br))=g7
dx=4
br=br+dx
bs=bs+dx
bt=bt-1
goto ad
ae:ae=0
af:if ae!=4176{goto ag
}
m.G0=d+10592
goto Q
a:goto ae
S:a6= *_i32(a,uint32(c)+uint32(_consts[324]))
*_i32(a,uint32(e)+16)=gI
*_i32(a,uint32(e)+12)=gH
*_i32(a,uint32(e)+8)=gG
*_i32(a,uint32(e)+4)=a6
a7=0
*_i32(a,uint32(e))=a7
if a7<a6{goto ah
}
a8=a7
ai:da=e+20
if c4==0{goto aj
}
bb=da
bc=c4
bd=a8
ak:if bd==0{goto l
}
gM= *_i32(a,uint32(bc))
*_i32(a,uint32(bb))=gM
db=4
bb=bb+db
bc=bc+db
bd=bd-1
goto ak
al:x=c6
y=c7
goto T
ah:a8=a6
goto ai
l:goto al
aj:a9=da
ba=a8
am:if ba==0{goto l
}
*_i32(a,uint32(a9))=0
a9=a9+4
ba=ba-1
goto am
d: *_i32(a,uint32(d+8))=aj
goto j
U:switch de{case 0,1:goto an
case 2:default:goto j
}
di= *_i32(a,uint32(c)+uint32(_consts[325]))
gS= *_i32(a,uint32(c)+uint32(_consts[326]))
gT=base.I32_div_s(di+(y-gS),di)
*_i32(a,uint32(ai))=gT
gU= *_i32(a,uint32(c)+uint32(_consts[327]))
dj= *_i32(a,uint32(c)+uint32(_consts[328]))
gV=base.I32_div_s(x-gU+dj,dj)
aj=gV
goto d
an:df= *_i32(a,uint32(c)+uint32(_consts[325]))
dg=1
gQ=base.I32_div_s(y+df-dg,df)
*_i32(a,uint32(ai))=gQ
dh= *_i32(a,uint32(c)+uint32(_consts[328]))
gR=base.I32_div_s(x+dh-dg,dh)
aj=gR
goto d
W:gY= *_i32(a,uint32(c)+uint32(_consts[326]))
gZ= *_i32(a,uint32(c)+uint32(_consts[325]))
dk=1
*_i32(a,uint32(ai))=gY+gZ*(y-dk)
g0= *_i32(a,uint32(c)+uint32(_consts[327]))
g1= *_i32(a,uint32(c)+uint32(_consts[328]))
aj=g0+g1*(x-dk)
goto d
V:gW= *_i32(a,uint32(c)+uint32(_consts[325]))
*_i32(a,uint32(ai))=gW*y
gX= *_i32(a,uint32(c)+uint32(_consts[328]))
aj=gX*x
goto d
m:g8=int32(*_u8(a,uint32(c)+uint32(_consts[329])))
if g8==1{goto ao
}
ap:he= *_i32(a,uint32(c)+uint32(_consts[321]))
if he==0{goto aq
}
dM=20
bz=e+dM
p= *_i32(a,uint32(e)+8)
q= *_i32(a,uint32(e)+12)
bA= *_i32(a,uint32(e)+16)
bB=b+dM
bC= *_i32(a,uint32(b)+16)
A=0
hq=m.G0
g=hq-16
m.G0=g
i= *_i32(a,uint32(c)+uint32(_consts[323]))
r= *_i32(a,uint32(c)+uint32(_consts[324]))
*_i32(a,uint32(g)+12)=A
*_i32(a,uint32(g)+8)=A
ar=g+12
dN=int32(*_u8(a,uint32(c)+uint32(_consts[320])))
hr= *_i32(a,uint32(c)+uint32(_consts[321]))
if hr==A{goto ar
}
switch dN{case 0,1:goto as
case 2:goto at
default:}
n:B=r*i
hE=int32(*_u8(a,uint32(c)+uint32(_consts[320])))
switch hE{case 0:goto au
case 1:goto av
case 2:goto aw
default:}
f:m.G0=g+16
o:hR=int32(*_u8(a,uint32(c)+uint32(_consts[329])))
if hR==2{goto ax
}
ay:hX=int32(*_u8(a,uint32(c)+uint32(_consts[330])))
if hX!=1{goto p
}
X=0
b2=gL
az:if X==4{goto p
}
hY= *_i32(a,uint32(c)+uint32(_consts[331]))
if int32(uint32(hY)>>(uint(X)%32))&1==0{goto q
}
if X==n{goto q
}
b3=0
e3= *_i32(a,uint32(b)+4)
if b3<e3{goto aA
}
e4=b3
aB:e5= *_i32(a,uint32(b)+12)
e6=0
if e6<e5{goto aC
}
e7=e6
aD:e8= *_i32(a,uint32(b)+8)
e9=0
if e9<e8{goto aE
}
fa=e9
aF:hZ= *_i32(a,uint32(b)+16)
aH=b3
aG:if aH!=e4{goto aH
}
q:X=X+1
b2=b2+1044
goto az
X:ak= *_i32(a,uint32(c)+uint32(_consts[323]))
al= *_i32(a,uint32(d)+12)
bg= *_i32(a,uint32(d)+8)
dm=al*bg
bh=dm*ak
g2= *_i32(a,uint32(b))
if g2<bh{goto aI
}
aJ: *_i32(a,uint32(b)+16)=al
*_i32(a,uint32(b)+12)=bg
*_i32(a,uint32(b)+8)=al
*_i32(a,uint32(b)+4)=ak
bi=1
if ak<=bi{goto aK
}
do=ak
aL:dp=dm<<2
bj=do-1
bk=b+24
bl=dp
aM:if bj==0{dq=bi
goto r
}
g3= *_i32(a,uint32(b)+20)
*_i32(a,uint32(bk))=g3+bl
bj=bj-1
bk=bk+4
bl=bl+dp
goto aM
aN:if dq!=0{dy=al
dz=bg
goto m
}
G=I
goto a
r:goto aN
aI:Fn29400(m,b)
a=m.M
dn=Fn26112(m,bh<<2)
a=m.M
*_i32(a,uint32(b)+20)=dn
if dn!=0{*_i32(a,uint32(b))=bh
goto aJ
}
dq=0
goto r
aK:do=bi
goto aL
Y:g5= *_i32(a,uint32(b)+20)
Fn26114(m,g5)
a=m.M
dr=0
*_i32(a,uint32(b))=dr
*_i32(a,uint32(b)+20)=dr
goto Z
aO:dy=du
dz=dv
goto m
aa:bo=bm
goto ab
k:goto aO
ac:bp=dw
bq=bo
aP:if bq==0{goto k
}
*_i32(a,uint32(bp))=0
bp=bp+4
bq=bq-1
goto aP
ao:am=d+32
z=0
aQ:if z==4{goto s
}
if n==z{goto t
}
g9= *_i32(a,uint32(c)+uint32(_consts[332]))
if g9&(int32(1)<<(uint(z)%32))==0{goto t
}
dA= *_i32(a,uint32(c)+uint32(_consts[333]))
if dA<=0{goto aR
}
bu=dA
aS:hb= *_i32(a,uint32(e)+8)
hc= *_i32(a,uint32(e)+12)
hd=Fn29399(m,am,bu,hb,hc)
a=m.M
if hd==0{goto s
}
Fn29404(m,e,bu,0,am)
a=m.M
t:am=am+1044
z=z+1
goto aQ
aT:if base.B2i32(3<uint32(z))==0{G=I
goto a
}
goto ap
s:goto aT
aR:ha= *_i32(a,uint32(e)+4)
bu=ha
goto aS
aU:Fn29403(m,dD,dH,dG,dF,c9,dC,dE,0,1)
a=m.M
goto o
aq:dB=20
dC=b+dB
dD=e+dB
dE= *_i32(a,uint32(b)+16)
dF= *_i32(a,uint32(e)+16)
dG= *_i32(a,uint32(e)+12)
dH= *_i32(a,uint32(e)+8)
hf= *_i32(a,uint32(ag))
if hf<2{goto aU
}
bv=0
an= *_i32(a,uint32(ag))
if bv<an{goto aV
}
bw=bv
aW:if 32<=bw{goto aX
}
bx=bw
aY:ao=bv
ap=1
by=0
aZ:if ao==bx*36{goto a0
}
hk= *_i32(a,uint32(ag)+4)
J=hk+by
hl= *(*int32)(unsafe.Add(a,_consts[334]))
hm=m.T0[hl].(func(*base.Module,int32)int32)(m,J)
a=m.M
hn=m.ExcPending
if hn!=0{goto u
}
h=d+8384+ao
dI=20
*_i32(a,uint32(h+dI))=dC
dJ=16
*_i32(a,uint32(h+dJ))=c9
*_i32(a,uint32(h))=dD
*_i32(a,uint32(J+dI))=0
*_i32(a,uint32(J+dJ))=h
dK=12
*_i32(a,uint32(J+dK))=18767
*_i32(a,uint32(h+dK))=dF
*_i32(a,uint32(h+8))=dG
*_i32(a,uint32(h+4))=dH
*_i32(a,uint32(h+32))=an
*_i32(a,uint32(h+28))=ap-1
*_i32(a,uint32(h+24))=dE
if an==ap{goto a1
}
dL=27922980
a2:ho= *_i32(a,uint32(dL))
m.T0[ho].(func(*base.Module,int32))(m,J)
a=m.M
hp=m.ExcPending
if hp!=0{goto u
}
ao=ao+36
ap=ap+1
by=by+28
goto aZ
aV:bw=an
goto aW
aX:bx=32
goto aY
a0:aq=0
a3:if aq==bx*28{goto o
}
hg= *_i32(a,uint32(ag)+4)
hh= *(*int32)(unsafe.Add(a,_consts[335]))
hi=m.T0[hh].(func(*base.Module,int32)int32)(m,hg+aq)
a=m.M
hj=m.ExcPending
if hj==0{aq=aq+28
goto a3
}
u:return 0
a1:dL=27922984
goto a2
e: *_i32(a,uint32(g+8))=as
goto n
ar:switch dN{case 0,1:goto a4
case 2:default:goto n
}
dR= *_i32(a,uint32(c)+uint32(_consts[325]))
hu= *_i32(a,uint32(c)+uint32(_consts[326]))
hv=base.I32_div_s(dR+(p-hu),dR)
*_i32(a,uint32(ar))=hv
hw= *_i32(a,uint32(c)+uint32(_consts[327]))
dS= *_i32(a,uint32(c)+uint32(_consts[328]))
hx=base.I32_div_s(q-hw+dS,dS)
as=hx
goto e
a4:dO= *_i32(a,uint32(c)+uint32(_consts[325]))
dP=1
hs=base.I32_div_s(p+dO-dP,dO)
*_i32(a,uint32(ar))=hs
dQ= *_i32(a,uint32(c)+uint32(_consts[328]))
ht=base.I32_div_s(q+dQ-dP,dQ)
as=ht
goto e
at:hA= *_i32(a,uint32(c)+uint32(_consts[326]))
hB= *_i32(a,uint32(c)+uint32(_consts[325]))
dT=1
*_i32(a,uint32(ar))=hA+hB*(p-dT)
hC= *_i32(a,uint32(c)+uint32(_consts[327]))
hD= *_i32(a,uint32(c)+uint32(_consts[328]))
as=hC+hD*(q-dT)
goto e
as:hy= *_i32(a,uint32(c)+uint32(_consts[325]))
*_i32(a,uint32(ar))=hy*p
hz= *_i32(a,uint32(c)+uint32(_consts[328]))
as=hz*q
goto e
av:ez=0
if ez<i{goto a5
}
eA=ez
a6:eB= *_i32(a,uint32(g)+8)
eC=0
if eC<eB{goto a7
}
eD=eC
a8:eE= *_i32(a,uint32(g)+12)
eF=0
if eF<eE{goto a9
}
eG=eF
ba:eH=0
if eH<r{goto bb
}
eI=eH
bc:eJ=1
eK=p-eJ
eL=q-eJ
T=A
bd:if T==eA{goto f
}
eM=T<<2
U=0
be:if U!=eD{goto bf
}
T=T+1
goto bd
aw:ef=0
if ef<i{goto bg
}
eg=ef
bh:eh= *_i32(a,uint32(g)+8)
ei=0
if ei<eh{goto bi
}
ej=ei
bj:ek= *_i32(a,uint32(g)+12)
el=0
if el<ek{goto bk
}
em=el
bl:en=0
if en<r{goto bm
}
eo=en
bn:P=A
bo:if P==eg{goto f
}
ep=P<<2
Q=0
bp:if Q!=ej{goto bq
}
P=P+1
goto bo
au:dU=0
if dU<i{goto br
}
dV=dU
bs:dW= *_i32(a,uint32(g)+8)
dX=0
if dX<dW{goto bt
}
dY=dX
bu:dZ= *_i32(a,uint32(g)+12)
d0=0
if d0<dZ{goto bv
}
d1=d0
bw:d2=0
if d2<r{goto bx
}
d3=d2
by:K=A
bz:if K==dV{goto f
}
d4=K<<2
L=0
bA:if L!=dY{goto bB
}
K=K+1
goto bz
br:dV=i
goto bs
bt:dY=dW
goto bu
bv:d1=dZ
goto bw
bx:d3=r
goto by
bB:N=0
bC:if N==d1{goto bD
}
hF= *_i32(a,uint32(c)+uint32(_consts[336]))
jc= *_f32(a,uint32(hF+d4))
O=0
cP=jc
bE:if O==d3{goto bF
}
bD=0
bE= *_i32(a,uint32(c)+uint32(_consts[327]))
if bD<bE{goto bG
}
d5=bD
bH:bF=O*i+K
cQ=cP
at=bD
bI:if at==d5{goto bJ
}
bG=0
bH= *_i32(a,uint32(c)+uint32(_consts[328]))
d6=bE-bH
if bG<d6{goto bK
}
d7=bG
bL:d8=L-at+int32(uint32(d7)>>1)
bI=0
bJ= *_i32(a,uint32(c)+uint32(_consts[326]))
if bI<bJ{goto bM
}
d9=bI
bN:bK=bF<<2
au=bG
bL=bF
k=cQ
bO:if au==bI-d9{goto bP
}
bM= *_i32(a,uint32(c)+uint32(_consts[325]))
av=base.I32_div_s(d8,bH)
if d8-av*bH!=0{u=k
goto b
}
ea=bJ-bM
eb=0
if eb<ea{goto bQ
}
ec=eb
bR:ed=au+N+int32(uint32(ec)>>1)
aw=base.I32_div_s(ed,bM)
if ed-aw*bM!=0{u=k
goto b
}
if av<0{u=k
goto b
}
if q<=av{u=k
goto b
}
if aw<0{u=k
goto b
}
if p<=aw{u=k
goto b
}
hH= *_i32(a,uint32(c)+uint32(_consts[337]))
jd= *_f32(a,uint32(hH+bK))
hI= *_i32(a,uint32(bz+O<<2))
ee=2
je= *_f32(a,uint32(hI+av*bA<<(uint(ee)%32)+aw<<(uint(ee)%32)))
u=base.F32_add(base.F32_mul(jd,je),k)
b:bK=bK+B<<2
au=au-1
bL=bL+B
k=u
goto bO
bD:L=L+1
goto bA
bF:hG= *_i32(a,uint32(bB+d4))
*_f32(a,uint32(hG+L*bC<<2+N<<2))=cP
N=N+1
goto bC
bG:d5=bE
goto bH
bJ:O=O+1
cP=cQ
goto bE
bK:d7=d6
goto bL
bM:d9=bJ
goto bN
bP:bF=bL
cQ=k
at=at+1
goto bI
bQ:ec=ea
goto bR
bg:eg=i
goto bh
bi:ej=eh
goto bj
bk:em=ek
goto bl
bm:eo=r
goto bn
bq:R=0
bS:if R==em{goto bT
}
hJ= *_i32(a,uint32(c)+uint32(_consts[336]))
jf= *_f32(a,uint32(hJ+ep))
S=0
cR=jf
bU:if S==eo{goto bV
}
bN=0
eq= *_i32(a,uint32(c)+uint32(_consts[327]))
if bN<eq{goto bW
}
er=bN
bX:bO=S*i+P
cS=cR
ax=bN
bY:if ax==er{goto bZ
}
es=Q-ax
ay=0
et= *_i32(a,uint32(c)+uint32(_consts[326]))
if ay<et{goto b0
}
eu=ay
b1:bP=bO<<2
az=ay
bQ=bO
l=cS
b2:if az==ay-eu{goto b3
}
ev= *_i32(a,uint32(c)+uint32(_consts[328]))
aA=base.I32_div_s(es,ev)
if es-aA*ev!=0{v=l
goto c
}
ew=az+R
ex= *_i32(a,uint32(c)+uint32(_consts[325]))
aB=base.I32_div_s(ew,ex)
if ew-aB*ex!=0{v=l
goto c
}
if aA<0{v=l
goto c
}
if q<=aA{v=l
goto c
}
if aB<0{v=l
goto c
}
if p<=aB{v=l
goto c
}
hL= *_i32(a,uint32(c)+uint32(_consts[337]))
jg= *_f32(a,uint32(hL+bP))
hM= *_i32(a,uint32(bz+S<<2))
ey=2
jh= *_f32(a,uint32(hM+aA*bA<<(uint(ey)%32)+aB<<(uint(ey)%32)))
v=base.F32_add(base.F32_mul(jg,jh),l)
c:bP=bP+B<<2
az=az-1
bQ=bQ+B
l=v
goto b2
bT:Q=Q+1
goto bp
bV:hK= *_i32(a,uint32(bB+ep))
*_f32(a,uint32(hK+Q*bC<<2+R<<2))=cR
R=R+1
goto bS
bW:er=eq
goto bX
bZ:S=S+1
cR=cS
goto bU
b0:eu=et
goto b1
b3:bO=bQ
cS=l
ax=ax+1
goto bY
a5:eA=i
goto a6
a7:eD=eB
goto a8
a9:eG=eE
goto ba
bb:eI=r
goto bc
bf:V=0
b4:if V==eG{goto b5
}
hN= *_i32(a,uint32(c)+uint32(_consts[336]))
ji= *_f32(a,uint32(hN+eM))
W=0
cT=ji
b6:if W==eI{goto b7
}
bR=0
bS= *_i32(a,uint32(c)+uint32(_consts[327]))
if bR<bS{goto b8
}
eN=bR
b9:aC=bR
bT=W*i+T
cU=cT
ca:if aC==eN{goto cb
}
bU=0
bV= *_i32(a,uint32(c)+uint32(_consts[328]))
eO=bS-bV
if bU<eO{goto cc
}
eP=bU
cd:eQ=U-aC+int32(uint32(eP)>>1)
bW=0
bX= *_i32(a,uint32(c)+uint32(_consts[326]))
if bW<bX{goto ce
}
eR=bW
cf:bY=bT<<2
aD=bU
bZ=bT
af=cU
cg:if aD==bW-eR{goto ch
}
b0= *_i32(a,uint32(c)+uint32(_consts[325]))
aE=base.I32_div_s(eQ,bV)
if eQ-aE*bV!=0{cV=af
goto v
}
eS=bX-b0
eT=0
if eT<eS{goto ci
}
eU=eT
cj:eV=aD+V+int32(uint32(eU)>>1)
aF=base.I32_div_s(eV,b0)
if eV-aF*b0!=0{cV=af
goto v
}
hP= *_i32(a,uint32(c)+uint32(_consts[337]))
jj= *_f32(a,uint32(hP+bY))
hQ= *_i32(a,uint32(bz+W<<2))
if aE<eL{goto ck
}
eW=eL
cl:eX=0
if eX<=aE{goto cm
}
eY=eX
cn:if aF<eK{goto co
}
eZ=eK
cp:e0=0
if e0<=aF{goto cq
}
e1=e0
cr:jk= *_f32(a,uint32(hQ+eY*bA<<2+e1<<2))
cV=base.F32_add(base.F32_mul(jj,jk),af)
v:bY=bY+B<<2
aD=aD-1
bZ=bZ+B
af=cV
goto cg
b5:U=U+1
goto be
b7:hO= *_i32(a,uint32(bB+eM))
*_f32(a,uint32(hO+U*bC<<2+V<<2))=cT
V=V+1
goto b4
b8:eN=bS
goto b9
cb:W=W+1
cT=cU
goto b6
cc:eP=eO
goto cd
ce:eR=bX
goto cf
ch:aC=aC+1
bT=bZ
cU=af
goto ca
ci:eU=eS
goto cj
ck:eW=aE
goto cl
cm:eY=eW
goto cn
co:eZ=aF
goto cp
cq:e1=eZ
goto cr
ax:aG=d+32
C=0
cs:if C==4{goto w
}
if n==C{goto x
}
hS= *_i32(a,uint32(c)+uint32(_consts[332]))
if hS&(int32(1)<<(uint(C)%32))==0{goto x
}
e2= *_i32(a,uint32(c)+uint32(_consts[333]))
if e2<=0{goto ct
}
b1=e2
cu:hU= *_i32(a,uint32(b)+8)
hV= *_i32(a,uint32(b)+12)
hW=Fn29399(m,aG,b1,hU,hV)
a=m.M
if hW==0{goto w
}
Fn29404(m,b,b1,0,aG)
a=m.M
x:aG=aG+1044
C=C+1
goto cs
cv:if base.B2i32(3<uint32(C))==0{G=I
goto a
}
goto ay
w:goto cv
ct:hT= *_i32(a,uint32(b)+4)
b1=hT
goto cu
p:b7=b+20
aJ= *_i32(a,uint32(b)+4)
aK= *_i32(a,uint32(b)+8)
aL= *_i32(a,uint32(b)+12)
fe= *_i32(a,uint32(b)+16)
ff=0
h2=int32(*_u8(a,uint32(c)+uint32(_consts[338])))
switch h2-1{case 0:goto cw
case 1:goto cx
default:}
y:fw= *_i32(a,uint32(c)+uint32(_consts[339]))
if fw!=0{goto cy
}
cz:ia=int32(*_u8(a,uint32(c)+uint32(_consts[330])))
if ia!=2{goto g
}
if dl==0{goto cA
}
iK= *_i32(a,uint32(c)+uint32(_consts[331]))
gb= *_i32(a,uint32(b)+4)
ab=0
cA=gK
t=gb
cB:if ab==4{goto cC
}
if int32(uint32(iK)>>(uint(ab)%32))&1==0{cM=t
goto z
}
if ab==n{cM=t
goto z
}
i1= *_i32(a,uint32(cA))
cM=i1+t
z:ab=ab+1
cA=cA+1044
t=cM
goto cB
aA:e4=e3
goto aB
aC:e7=e5
goto aD
aE:fa=e8
goto aF
aH:fb=aH<<2
fc=0
b4=fc
b5=fc
cD:if b5==e7{goto cE
}
aI=b4
b6=fa
cF:if b6!=0{goto cG
}
b4=b4+hZ<<2
b5=b5+1
goto cD
cE:aH=aH+1
goto aG
cG:h0= *_i32(a,uint32(b+20+fb))
fd=h0+aI
h1= *_i32(a,uint32(b2+fb))
jl= *_f32(a,uint32(h1+aI))
jm= *_f32(a,uint32(fd))
*_f32(a,uint32(fd))=base.F32_add(jl,jm)
aI=aI+4
b6=b6-1
goto cF
cx:fo=0
if fo<aJ{goto cH
}
fp=fo
cI:fq=0
if fq<aL{goto cJ
}
fr=fq
cK:fs=0
if fs<aK{goto cL
}
ft=fs
cM:aN=ff
cN:if aN==fp{goto y
}
fu=0
cc=fu
cd=fu
cO:if cd==fr{goto cP
}
ce=cc
cf=ft
cQ:if cf!=0{goto cR
}
cc=cc+fe<<2
cd=cd+1
goto cO
cw:fg=0
if fg<aJ{goto cS
}
fh=fg
cT:fi=0
if fi<aL{goto cU
}
fj=fi
cV:fk=0
if fk<aK{goto cW
}
fl=fk
cX:aM=ff
cY:if aM==fh{goto y
}
fm=0
b8=fm
b9=fm
cZ:if b9==fj{goto c0
}
ca=b8
cb=fl
c1:if cb!=0{goto c2
}
b8=b8+fe<<2
b9=b9+1
goto cZ
cS:fh=aJ
goto cT
cU:fj=aL
goto cV
cW:fl=aK
goto cX
c0:aM=aM+1
goto cY
c2:h3= *_i32(a,uint32(b7+aM<<2))
fn=h3+ca
gy=float32(0)
gz= *_f32(a,uint32(fn))
if base.F32_lt(gz,gy)!=0{goto c3
}
gA=gz
c4: *_f32(a,uint32(fn))=gA
ca=ca+4
cb=cb-1
goto c1
c3:gA=gy
goto c4
cH:fp=aJ
goto cI
cJ:fr=aL
goto cK
cL:ft=aK
goto cM
cP:aN=aN+1
goto cN
cR:h4= *_i32(a,uint32(b7+aN<<2))
fv=h4+ce
gB= *_f32(a,uint32(fv))
*_f32(a,uint32(fv))=base.F32_div(gB,base.F32_add(base.F32_abs(gB),float32(1)))
ce=ce+4
cf=cf-1
goto cQ
cy:h5= *_i32(a,uint32(c)+uint32(_consts[340]))
h6= *_i32(a,uint32(c)+uint32(_consts[341]))
h7= *_i32(a,uint32(c)+uint32(_consts[342]))
cg=0
fx= *_i32(a,uint32(b)+4)
if cg<fx{goto c5
}
fy=cg
c6:fz= *_i32(a,uint32(b)+12)
fA=0
if fA<fz{goto c7
}
fB=fA
c8:fC= *_i32(a,uint32(b)+8)
fD=0
if fD<fC{goto c9
}
fE=fD
da:h8= *_i32(a,uint32(b)+16)
aO=cg
db:if aO!=fy{goto dc
}
goto cz
c5:fy=fx
goto c6
c7:fB=fz
goto c8
c9:fE=fC
goto da
dc:Y=aO<<2
h9= *_i32(a,uint32(b7+Y))
jn= *_f32(a,uint32(Y+h7))
jo= *_f32(a,uint32(Y+h6))
jp= *_f32(a,uint32(Y+h5))
jq= *_f32(a,uint32(Y+fw))
ch=h9
ci=0
dd:if ci==fB{goto de
}
aP=ch
cj=fE
df:if cj!=0{goto dg
}
ch=ch+h8<<2
ci=ci+1
goto dd
de:aO=aO+1
goto db
dg:jr= *_f32(a,uint32(aP))
*_f32(a,uint32(aP))=base.F32_add(jp,base.F32_div(base.F32_mul(jq,base.F32_sub(jr,jo)),jn))
aP=aP+4
cj=cj-1
goto df
g:i2=int32(*_u8(a,uint32(c)+uint32(_consts[329])))
if i2==3{goto dh
}
di:w=w+1
c6=x
c7=y
goto R
cA:D=0
dj:if D==4{goto g
}
ib= *_i32(a,uint32(c)+uint32(_consts[331]))
if int32(uint32(ib)>>(uint(D)%32))&1==0{goto h
}
if D==n{goto h
}
ic= *_i32(a,uint32(b))
ck= *_i32(a,uint32(b)+12)
cl= *_i32(a,uint32(b)+4)
o=d+32+D*1044
id= *_i32(a,uint32(o)+4)
s=cl+id
aQ= *_i32(a,uint32(b)+8)
if ic<ck*(s*aQ){goto dk
}
dl:cv=1
if s<=cv{goto dm
}
fY=s
dn:aT=cv
cw=ah+gJ
do:if aT==fY{goto dp
}
iH= *_i32(a,uint32(b)+20)
iI= *_i32(a,uint32(b)+12)
iJ= *_i32(a,uint32(b)+8)
*_i32(a,uint32(cw))=iH+iI*(iJ*aT)<<2
aT=aT+1
cw=cw+4
goto do
h:D=D+1
goto dj
dq:G=0
goto a
dk:fF=d+9548
base.MemoryFill(m,fF,int32(0),int32(1044))
fG=aQ*ck
cm=fG*s
ie= *_i32(a,uint32(d)+uint32(_consts[343]))
if ie<cm{goto dr
}
ds: *_i32(a,uint32(d)+uint32(_consts[344]))=aQ
*_i32(a,uint32(d)+uint32(_consts[345]))=ck
*_i32(a,uint32(d)+uint32(_consts[346]))=aQ
*_i32(a,uint32(d)+uint32(_consts[347]))=s
cn=1
if s<=cn{goto dt
}
fI=s
du:fJ=fG<<2
co=fI-1
cp=d+9572
cq=fJ
dv:if co==0{fK=cn
goto A
}
ig= *_i32(a,uint32(d)+uint32(_consts[348]))
*_i32(a,uint32(cp))=ig+cq
co=co-1
cp=cp+4
cq=cq+fJ
goto dv
dw:if fK==0{goto dq
}
aR= *_i32(a,uint32(b)+4)
fL= *_i32(a,uint32(b)+16)
ih= *_i32(a,uint32(d)+uint32(_consts[346]))
if fL!=ih{goto B
}
ii= *_i32(a,uint32(d)+uint32(_consts[344]))
if ii!=fL{goto B
}
fM=0
if fM<aR{goto dx
}
fN=fM
dy:cr=fN
cs=d+9568
ct=b+20
dz:if cr==0{goto C
}
ij= *_i32(a,uint32(b)+8)
ik= *_i32(a,uint32(b)+12)
fO=ij*ik<<2
if fO!=0{goto dA
}
dB:fP=4
cr=cr-1
cs=cs+fP
ct=ct+fP
goto dz
A:goto dw
dr:Fn29400(m,fF)
a=m.M
fH=Fn26112(m,cm<<2)
a=m.M
*_i32(a,uint32(d)+uint32(_consts[348]))=fH
if fH!=0{*_i32(a,uint32(d)+uint32(_consts[343]))=cm
goto ds
}
fK=0
goto A
dt:fI=cn
goto du
dC:fV=d+8384
cu=1044
base.MemoryCopy(m,fV,b,cu)
fW=d+9548
base.MemoryCopy(m,b,fW,cu)
base.MemoryCopy(m,fW,fV,cu)
it= *_i32(a,uint32(d)+uint32(_consts[343]))
if it!=0{goto dD
}
dE:goto dl
C:goto dC
B:fQ=0
if fQ<aR{goto dF
}
fR=fQ
dG:aS=0
dH:if aS==fR{goto C
}
fS=aS<<2
Z=0
dI:in= *_i32(a,uint32(d)+uint32(_consts[345]))
if in<=Z{goto dJ
}
io= *_i32(a,uint32(d)+uint32(_consts[346]))
fT=io<<2
if fT!=0{goto dK
}
dL:Z=Z+1
goto dI
dx:fN=aR
goto dy
dA:il= *_i32(a,uint32(cs))
im= *_i32(a,uint32(ct))
base.MemoryCopy(m,il,im,fO)
goto dB
dF:fR=aR
goto dG
dJ:aS=aS+1
goto dH
dK:ip= *_i32(a,uint32(fS+(d+9568)))
iq= *_i32(a,uint32(d)+uint32(_consts[344]))
fU=2
ir= *_i32(a,uint32(b+20+fS))
is= *_i32(a,uint32(b)+16)
base.MemoryCopy(m,ip+iq*Z<<(uint(fU)%32),ir+is*Z<<(uint(fU)%32),fT)
goto dL
dD:iu= *_i32(a,uint32(d)+uint32(_consts[348]))
Fn26114(m,iu)
a=m.M
fX=0
*_i32(a,uint32(d)+uint32(_consts[343]))=fX
*_i32(a,uint32(d)+uint32(_consts[348]))=fX
goto dE
dm:fY=cv
goto dn
dp:aU= *_i32(a,uint32(o)+4)
fZ= *_i32(a,uint32(o)+16)
iv= *_i32(a,uint32(b)+8)
if fZ!=iv{goto D
}
iw= *_i32(a,uint32(b)+16)
if iw!=fZ{goto D
}
f0=0
if f0<aU{goto dM
}
f1=f0
dN:f2=20
cx=f1
cy=b+cl<<2+f2
cz=o+f2
dO:if cx==0{goto E
}
ix= *_i32(a,uint32(o)+8)
iy= *_i32(a,uint32(o)+12)
f3=ix*iy<<2
if f3!=0{goto dP
}
dQ:f4=4
cx=cx-1
cy=cy+f4
cz=cz+f4
goto dO
E:goto h
D:f5=0
if f5<aU{goto dR
}
f6=f5
dS:f7=20
aV=0
dT:if aV==f6{goto E
}
f8=aV<<2
aa=0
dU:iB= *_i32(a,uint32(b)+12)
if iB<=aa{goto dV
}
iC= *_i32(a,uint32(b)+8)
f9=iC<<2
if f9!=0{goto dW
}
dX:aa=aa+1
goto dU
dM:f1=aU
goto dN
dP:iz= *_i32(a,uint32(cy))
iA= *_i32(a,uint32(cz))
base.MemoryCopy(m,iz,iA,f3)
goto dQ
dR:f6=aU
goto dS
dV:aV=aV+1
goto dT
dW:iD= *_i32(a,uint32(f8+(b+cl<<2+f7)))
iE= *_i32(a,uint32(b)+16)
ga=2
iF= *_i32(a,uint32(o+f7+f8))
iG= *_i32(a,uint32(o)+16)
base.MemoryCopy(m,iD+iE*aa<<(uint(ga)%32),iF+iG*aa<<(uint(ga)%32),f9)
goto dX
cC:gc=bf<<2
gd= *_i32(a,uint32(gc+(d+16)))
iL= *_i32(a,uint32(gc+c5))
*_i32(a,uint32(b)+16)=iL
*_i32(a,uint32(b)+12)=dz
*_i32(a,uint32(b)+8)=dy
*_i32(a,uint32(b)+4)=t
cB=0
*_i32(a,uint32(b))=cB
if cB<t{goto dY
}
cC=cB
dZ:ge=b+20
if gd==0{goto d0
}
cF=ge
cG=gd
cH=cC
d1:if cH==0{goto F
}
iM= *_i32(a,uint32(cG))
*_i32(a,uint32(cF))=iM
gf=4
cF=cF+gf
cG=cG+gf
cH=cH-1
goto d1
d2:ac=0
j=d+32
E=gb
d3:if ac==4{goto g
}
iN= *_i32(a,uint32(c)+uint32(_consts[331]))
if int32(uint32(iN)>>(uint(ac)%32))&1==0{cL=E
goto i
}
if ac==n{cL=E
goto i
}
gg=j+4
aW= *_i32(a,uint32(gg))
gh= *_i32(a,uint32(j)+16)
iO= *_i32(a,uint32(b)+8)
if gh!=iO{goto G
}
iP= *_i32(a,uint32(b)+16)
if iP!=gh{goto G
}
gi=0
if gi<aW{goto d4
}
gj=gi
d5:gk=20
cI=gj
cJ=b+E<<2+gk
cK=j+gk
d6:if cI==0{goto H
}
iQ= *_i32(a,uint32(j)+8)
iR= *_i32(a,uint32(j)+12)
gl=iQ*iR<<2
if gl!=0{goto d7
}
d8:gm=4
cI=cI-1
cJ=cJ+gm
cK=cK+gm
goto d6
dY:cC=t
goto dZ
F:goto d2
d0:cD=ge
cE=cC
d9:if cE==0{goto F
}
*_i32(a,uint32(cD))=0
cD=cD+4
cE=cE-1
goto d9
i:ac=ac+1
j=j+1044
E=cL
goto d3
ea:i0= *_i32(a,uint32(gg))
cL=i0+E
goto i
H:goto ea
G:gn=0
if gn<aW{goto eb
}
gp=gn
ec:gq=20
aX=0
ed:if aX==gp{goto H
}
gr=aX<<2
ad=0
ee:iU= *_i32(a,uint32(b)+12)
if iU<=ad{goto ef
}
iV= *_i32(a,uint32(b)+8)
gs=iV<<2
if gs!=0{goto eg
}
eh:ad=ad+1
goto ee
d4:gj=aW
goto d5
d7:iS= *_i32(a,uint32(cJ))
iT= *_i32(a,uint32(cK))
base.MemoryCopy(m,iS,iT,gl)
goto d8
eb:gp=aW
goto ec
ef:aX=aX+1
goto ed
eg:iW= *_i32(a,uint32(gr+(b+E<<2+gq)))
iX= *_i32(a,uint32(b)+16)
gt=2
iY= *_i32(a,uint32(j+gq+gr))
iZ= *_i32(a,uint32(j)+16)
base.MemoryCopy(m,iW+iX*ad<<(uint(gt)%32),iY+iZ*ad<<(uint(gt)%32),gs)
goto eh
dh:aY=d+32
F=0
ei:if F==4{goto I
}
if n==F{goto J
}
i3= *_i32(a,uint32(c)+uint32(_consts[332]))
if i3&(int32(1)<<(uint(F)%32))==0{goto J
}
gu= *_i32(a,uint32(c)+uint32(_consts[333]))
if gu<=0{goto ej
}
cN=gu
ek:i5= *_i32(a,uint32(b)+8)
i6= *_i32(a,uint32(b)+12)
i7=Fn29399(m,aY,cN,i5,i6)
a=m.M
if i7==0{goto I
}
Fn29404(m,b,cN,0,aY)
a=m.M
J:aY=aY+1044
F=F+1
goto ei
el:if base.B2i32(3<uint32(F))==0{G=I
goto a
}
goto di
I:goto el
ej:i4= *_i32(a,uint32(b)+4)
cN=i4
goto ek
ag:aZ=d+4208+ae
i8= *_i32(a,uint32(aZ))
if i8!=0{goto em
}
en:a0=d+32+ae
ja= *_i32(a,uint32(a0))
if ja!=0{goto eo
}
ep:ae=ae+1044
goto af
em:i9= *_i32(a,uint32(aZ)+20)
Fn26114(m,i9)
a=m.M
gv=0
*_i32(a,uint32(aZ))=gv
*_i32(a,uint32(aZ)+20)=gv
goto en
eo:jb= *_i32(a,uint32(a0)+20)
Fn26114(m,jb)
a=m.M
gw=0
*_i32(a,uint32(a0))=gw
*_i32(a,uint32(a0)+20)=gw
goto ep
}
func Fn35182(m*base.Module,l0 int32,l1 int32){a:=m.M
var eG,f,X,b,p,cD,eH,eI,cE,e,C,eJ,eK,eL,ac,L int32
var g,n,D,k,E,cF,cG,r,bk,au,av,cH,cI,eM,cJ,ad int32
var cK,aw,aP,cL,ax,cM,eN,cN,bl,cO,cP,cQ,d,Q,F,V int32
var cR,eO,eP,eQ,eR,eS,eT,eU,eV,eW,s,cS,cT,bm,ae,eX int32
var cU,bn,cV,bo,ay,bp,eY,cW,bq,eZ,cX,R,br,aQ,N,cY int32
var cZ,bs,c0,c1,bt,bu,aR,c2,bv,af,e0,c3,bw,az,bx,c4 int32
var by,e1,c5,bz,e2,c6,ag,ah,ai,aS,bA,Y,G,j,e3,e4 int32
var e5,e6,e7,e8,e9,fa,t,fb,c7,c8,bB,aj,fc,c9,bC,da int32
var bD,aA,bE,fd,db,bF,fe,dc,ff,dd,de,df,dg,dh,di,dj int32
var dk,dl,H,S,dm,aB,dn,bG,do,bH,ak,fg,dp,bI,dq,bJ int32
var aC,bK,fh,dr,bL,fi,ds,dt,du,dv,W,u,h,bM,o,l int32
var c,dw,bN,aT,I,i,dx,dy,dz,fj,dA,dB,fk,fl,fm,fn int32
var fo,fp,fq,fr,v,dC,dD,bO,al,fs,dE,bP,dF,bQ,aD,bR int32
var ft,dG,bS,fu,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,J,T int32
var dR,aE,dS,bT,dT,bU,am,fv,dU,bV,dV,bW,aF,bX,fw,dW int32
var bY,fx,dX,fy,fz,fA,fB,fC,fD,fE,fF,q,aG,aH,dY,bZ int32
var an,fG,dZ,b0,aI,b1,d0,b2,fH,d1,b3,fI,d2,fJ,fK,fL int32
var fM,fN,fO,fP,fQ,d3,O,fR,U,b4,aU,P,d4,b5,d5,d6 int32
var b6,b7,aV,d7,b8,ao,fS,d8,b9,aJ,ca,d9,cb,fT,ea,cc int32
var fU,eb,fV,fW,ec,ed,ee,ef,eg,w,x,K,y,z,A,B int32
var eh,cd,ce,cf,cg,ch,ci,ap,aq,aK,ar,as,at,Z,ei,ej int32
var ek,el,em,aL,aW,cj,aM,aX,aY,aN,en,fX,ck,eo,ep,eq int32
var cl,er,es,et,fY,cm,eu,ev,ew,cn,ex,ey,ez,eA,fZ,aa int32
var co,aZ,ab,a0,a1,aO,cp,a2,f0,cq,f1,cr,f2,eB,a3,eC int32
var f3,cs,f4,ct,cu,cv,cw,cx,cy,a4,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,eD,eE,eF,cz,cA,cB,cC,bf,bg,bh,bi,bj int32
eG=m.G0
f=eG-16
m.G0=f
X= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(X)+8)
p=b+32
cD=int32(*_u8(a,uint32(b)+73))
eH= *_i32(a,uint32(p+cD<<2))
eI= *_i32(a,uint32(l0)+20)
cE= *_i32(a,uint32(l0)+16)
e=b+76
C= *_i32(a,uint32(l0)+12)
eJ= *_i32(a,uint32(l0)+8)
eK= *_i32(a,uint32(X)+56)
eL=int32(*_u8(a,uint32(b)+72))
ac=eK
L=eJ
g=cD
n=eH
D=cE
k=eL
E=eI-cE
R:cF=0
cG=base.B2i32(ac!=cF)&base.B2i32(cF<E)
if k&255!=0{goto S
}
if cG==0{goto T
}
ag=ac
ah=L
ai=D
aS=E
U:if uint32(C)<=uint32(ah){eD=ag
eE=ah
eF=ai
goto y
}
bA=int32(*_u16(a,uint32(ah)))
if bA&64512!=56320{goto V
}
Y=ah+2
G=ag<<10+bA
j=G-56613888
e3= *_i32(a,uint32(p))
if uint32(j-e3)<128{t=0
goto f
}
e4= *_i32(a,uint32(b)+36)
if uint32(j-e4)<128{t=1
goto f
}
e5= *_i32(a,uint32(b)+40)
if uint32(j-e5)<128{t=2
goto f
}
e6= *_i32(a,uint32(b)+44)
if uint32(j-e6)<128{t=3
goto f
}
e7= *_i32(a,uint32(b)+48)
if uint32(j-e7)<128{t=4
goto f
}
e8= *_i32(a,uint32(b)+52)
if uint32(j-e8)<128{t=5
goto f
}
e9= *_i32(a,uint32(b)+56)
if uint32(j-e9)<128{t=6
goto f
}
fa= *_i32(a,uint32(b)+60)
if 127<uint32(j-fa){goto z
}
t=7
f:if uint32(Y)<uint32(C){goto W
}
X:c7= *_i32(a,uint32(p+t<<2))
c8=int32(*_i8(a,uint32(b)+75))
bB=c8
Y:if bB<=0{goto Z
}
aj=bB-1
aa:fc=int32(*_u8(a,uint32(e+aj)))
if fc!=t{bB=aj
goto Y
}
c9=aj+1
if c9!=8{goto ab
}
bC=0
ac:if c8!=bC{goto ad
}
dc=aj
ae: *_u8(a,uint32(dc+e))=uint8(t)
w=j-c7|t<<8|57472
x=t
K=c7
y=ai
z=Y
A=1
B=aS
a:eh=2
if uint32(eh)<=uint32(B){cm=w
eu= -2
ev=x
ew=K
cn=y
ex=z
ey=A
ez=B
goto A
}
cd=w
ce=eh
cf=x
cg=y
ch=z
ci=A
B:aa=cd
co=ce
aZ=cf
ab=cg
a0=ch
a1=ci
aO=1
C:cp=X+76
a2=co-aO
switch a2-1{case 0:eB=cp
goto D
case 1:cr=cp
goto E
case 2:cq=cp
goto F
case 3:goto af
default:}
ag: *_u8(a,uint32(X)+63)=uint8(a2)
if a2!=4{goto ah
}
a3=0
ai:eC=15
switch aO-1{case 0:ct=ab
goto G
case 1:cs=ab
goto H
case 2:goto aj
default:a9=aZ
ba=ab
bb=a0
bc=a1
bd=aO
be=eC
}
q: *_i32(a,uint32(l1))=be
bf=a9
bg=ba
bh=bb
bi=bc
bj=bd
r: *_u8(a,uint32(b)+73)=uint8(bf)
*_u8(a,uint32(b)+72)=uint8(bi)
*_i32(a,uint32(X)+56)=bj
*_i32(a,uint32(l0)+16)=bg
*_i32(a,uint32(l0)+8)=bh
m.G0=f+16
return
s:bf=g
bg=cB
bh=cA
bi=cC
bj=cz
goto r
y:cz=eD
cA=eE
cB=eF
cC=0
goto s
m:a9=g
ba=a6
bb=a5
bc=a7
bd=a4
be=a8
goto q
t:a9=cu
ba=cy
bb=cv
bc=cw
bd=0
be=cx
goto q
A:eA=8
fZ=cm<<(uint(eA)%32)|int32(uint32(cm&65280)>>(uint(eA)%32))
*_u16(a,uint32(cn))=uint16(fZ)
ac=0
L=ex
g=ev
n=ew
D=cn+2
k=ey
E=eu+ez
goto R
I:fY=int32(uint32(ck)>>16)
*_u8(a,uint32(cl))=uint8(fY)
cm=ck
eu=eo
ev=ep
ew=eq
cn=cl+1
ex=er
ey=es
ez=et
goto A
u:en=4
if uint32(aN)<uint32(en){aa=aL
co=en
aZ=aW
ab=aM
a0=aX
a1=aY
aO=aN
goto C
}
fX=int32(uint32(aL)>>24)
*_u8(a,uint32(aM))=uint8(fX)
ck=aL
eo= -4
ep=aW
eq=cj
cl=aM+1
er=aX
es=aY
et=aN
goto I
J:aL=ej
aW=g
cj=n
aM=ek
aX=el
aY=0
aN=em
goto u
k:ei=3
if uint32(Z)<uint32(ei){aa=ap
co=ei
aZ=aq
ab=ar
a0=as
a1=at
aO=Z
goto C
}
ck=ap
eo= -3
ep=aq
eq=aK
cl=ar
er=as
es=at
et=Z
goto I
K:a9=g
ba=ee
bb=ef
bc=eg
bd=ed
be=12
goto q
L:W=ac
u=L
h=D
bM=dv
o=E
M:if bM==0{goto ak
}
if uint32(C)<=uint32(u){cz=W
cA=u
cB=h
cC=k
goto s
}
bN=int32(*_u16(a,uint32(u)))
if bN&64512!=56320{goto al
}
aT=u+2
I=W<<10+bN
i=I-56613888
dx=i-n
if 128<=uint32(dx){goto am
}
dy=aT
dz=dx
an:fj=dz|128
*_u8(a,uint32(h))=uint8(fj)
dA=dy
ao:dB=1
W=0
u=dA
h=h+dB
bM=0
o=o-dB
goto M
ap:dv=1
goto L
S:if cG!=0{goto ap
}
dv=0
goto L
aq:du=2
cd=ax
ce=du
cf=g
cg=aw+du
ch=aP+4
ci=r
goto B
ar:dt=2
cu=g
cv=L+bl+dt
cw=r
cx=bk
cy=bl+D+dt
goto t
as:ap=d|15728640
aq=g
aK=n
ar=Q
as=F
at=r
Z=V
goto k
T:if uint32(C)<=uint32(L){eD=ac
eE=L
eF=D
goto y
}
r=0
bk=15
if E<=r{a4=ac
a5=L
a6=D
a7=r
a8=bk
goto m
}
au=L+2
av=int32(*_u16(a,uint32(L)))
cH=av-13312
if uint32(cH)<=41983{goto at
}
d=av
Q=D
F=au
V=E
cR=cH
au:if 48896<=uint32(cR){goto av
}
if 57343<uint32(d){goto as
}
if d&1024!=0{ed=d
ee=Q
ef=F
eg=r
goto K
}
ag=d
ah=F
ai=Q
aS=V
goto U
at:if E==1{goto aw
}
cI=8
eM=av<<(uint(cI)%32)|int32(uint32(av)>>(uint(cI)%32))
*_u16(a,uint32(D))=uint16(eM)
cJ=D+2
if uint32(C)<=uint32(au){goto ax
}
if E<3{goto ay
}
ad=0
cK=E+2
az:aw=ad+D
aP=L+ad
cL=aP+4
ax=int32(*_u16(a,uint32(aP+2)))
cM=ax-13312
if 41983<uint32(cM){goto aA
}
if ad==E-3{goto aq
}
eN=int32(uint32(ax)>>8)
*_u8(a,uint32(aw+2))=uint8(eN)
*_u8(a,uint32(aw+3))=uint8(ax)
if uint32(cL)<uint32(C){goto aB
}
cP=4
bf=g
bg=aw+cP
bh=aP+cP
bi=r
bj=0
goto r
aw:cd=av
ce=2
cf=g
cg=D
ch=au
ci=r
goto B
ax:bf=g
bg=cJ
bh=au
bi=r
bj=0
goto r
ay:cu=g
cv=au
cw=r
cx=bk
cy=cJ
goto t
aA:cQ=2
d=ax
Q=aw+cQ
F=cL
V=E-ad-cQ
cR=cM
goto au
aB:cN=2
bl=ad+cN
cO=cK-cN
if cO<5{goto ar
}
ad=bl
cK=cO
goto az
av:if uint32(F)<uint32(C){goto aC
}
aD:if 10<=uint32((d-48)&65535){goto aE
}
aF:w=g&255<<8+57344|d
x=g
K=n
y=Q
z=F
A=1
B=V
goto a
aC:eO=int32(*_u16(a,uint32(F)))
if uint32((eO-13312)&65535)<41984{w=d
x=g
K=n
y=Q
z=F
A=r
B=V
goto a
}
goto aD
aG:eP= *_i32(a,uint32(p))
if uint32(d-eP)<128{s=0
goto g
}
eQ= *_i32(a,uint32(b)+36)
if uint32(d-eQ)<128{s=1
goto g
}
eR= *_i32(a,uint32(b)+40)
if uint32(d-eR)<128{s=2
goto g
}
eS= *_i32(a,uint32(b)+44)
if uint32(d-eS)<128{s=3
goto g
}
eT= *_i32(a,uint32(b)+48)
if uint32(d-eT)<128{s=4
goto g
}
eU= *_i32(a,uint32(b)+52)
if uint32(d-eU)<128{s=5
goto g
}
eV= *_i32(a,uint32(b)+56)
if uint32(d-eV)<128{s=6
goto g
}
eW= *_i32(a,uint32(b)+60)
if 127<uint32(d-eW){goto aH
}
s=7
g:cS= *_i32(a,uint32(p+s<<2))
cT=int32(*_i8(a,uint32(b)+75))
bm=cT
aI:if bm<=0{goto aJ
}
ae=bm-1
aK:eX=int32(*_u8(a,uint32(e+ae)))
if eX!=s{bm=ae
goto aI
}
cU=ae+1
if cU!=8{goto aL
}
bn=0
aM:if cT!=bn{goto aN
}
cX=ae
aO: *_u8(a,uint32(cX+e))=uint8(s)
w=d-cS|s<<8|57472
x=s
K=cS
y=Q
z=F
A=1
B=V
goto a
aE:if 25<uint32((d&65503-65)&65535){goto aG
}
goto aF
aH:R=f+12
if uint32(d-192)<=127{goto aP
}
if uint32(d-592)<128{goto aQ
}
if uint32(d-880)<128{goto aR
}
if uint32(d-1328)<128{goto aS
}
if uint32(d-12352)<128{goto aT
}
if uint32(d-12448)<128{goto aU
}
if uint32(d-65376)<128{goto aV
}
br= -1
if uint32(d)<128{aQ=br
goto n
}
if uint32(d-118784)<12288{goto N
}
if uint32(d)<13312{goto N
}
if d&-16384!=65536{goto aW
}
N: *_i32(a,uint32(R))=d&130944
N=int32(uint32(d)>>7)
b:if N<0{w=d
x=g
K=n
y=Q
z=F
A=r
B=V
goto a
}
cY=1
cZ=int32(*_i8(a,uint32(b)+75))
bs=int32(*_u8(a,uint32(e+cZ)))
c0=cZ+cY
if c0&255!=8{goto aX
}
c1=0
aY: *_u8(a,uint32(b)+75)=uint8(c1)
bt= *_i32(a,uint32(f)+12)
*_i32(a,uint32(p+bs<<2))=bt
bu=base.I32_extend8_s(bs)
aR=b+76
c2=int32(*_i8(a,uint32(b)+75))
bv=c2
aZ:if bv<=0{goto a0
}
af=bv-1
a1:e0=int32(*_u8(a,uint32(aR+af)))
if e0!=bu&255{bv=af
goto aZ
}
c3=af+1
if c3!=8{goto a2
}
bw=0
a3:if c2!=bw{goto a4
}
c6=af
a5: *_u8(a,uint32(c6+aR))=uint8(bu)
ap=d-bt|(bs<<16+15204352|N<<8)|128
aq=bu
aK=bt
ar=Q
as=F
at=cY
Z=V
goto k
aJ:ae=7
goto aK
aL:bn=cU
goto aM
aN:bo=ae
bp=bn
cV=bo
ay=bp
a6:eY=int32(*_u8(a,uint32(e+ay)))
*_u8(a,uint32(cV+e))=uint8(eY)
cW=ay+1
if cW!=8{goto a7
}
bq=0
a8:eZ=int32(*_i8(a,uint32(b)+75))
if bq!=eZ{bo=ay
bp=bq
cV=bo
ay=bp
goto a6
}
cX=ay
goto aO
a7:bq=cW
goto a8
aP: *_i32(a,uint32(R))=192
N=249
goto b
aQ: *_i32(a,uint32(R))=592
N=250
goto b
aR: *_i32(a,uint32(R))=880
N=251
goto b
aS: *_i32(a,uint32(R))=1328
N=252
goto b
aT: *_i32(a,uint32(R))=12352
N=253
goto b
aU: *_i32(a,uint32(R))=12448
N=254
goto b
aV: *_i32(a,uint32(R))=65376
N=255
goto b
n:N=aQ
goto b
aW:if d==65279{aQ=br
goto n
}
if 8175<uint32(d-57344){aQ=br
goto n
}
*_i32(a,uint32(R))=d&65408
aQ=int32(uint32(d-44032)>>7)
goto n
aX:c1=c0
goto aY
a0:af=7
goto a1
a2:bw=c3
goto a3
a4:bx=bw
by=af
az=bx
c4=by
a9:e1=int32(*_u8(a,uint32(aR+az)))
*_u8(a,uint32(c4+aR))=uint8(e1)
c5=az+1
if c5!=8{goto ba
}
bz=0
bb:e2=int32(*_i8(a,uint32(b)+75))
if bz!=e2{bx=bz
by=az
az=bx
c4=by
goto a9
}
c6=az
goto a5
ba:bz=c5
goto bb
V:a4=ag
a5=ah
a6=ai
a7=0
a8=12
goto m
z:if uint32(C)<=uint32(Y){goto l
}
ff=int32(*_u16(a,uint32(Y)))
if ff!=ag&65535{goto l
}
if uint32(G-56614080)<=127{goto bc
}
if uint32(G-56614480)<128{goto bd
}
if uint32(G-56614768)<128{goto be
}
if uint32(G-56615216)<128{goto bf
}
if uint32(G-56626240)<128{goto bg
}
if uint32(G-56626336)<128{goto bh
}
if uint32(G-56679264)<128{goto bi
}
if uint32(j)<128{goto l
}
if uint32(G-56732672)<12288{goto O
}
if uint32(j)<13312{goto O
}
if j&-16384!=65536{goto bj
}
O:dk=j&130944
*_i32(a,uint32(f)+12)=dk
H=dk
S=int32(uint32(j)>>7)
c:dm=int32(*_i8(a,uint32(b)+75))
aB=int32(*_u8(a,uint32(e+dm)))
*_i32(a,uint32(p+aB<<2))=H
dn=dm+1
if dn&255!=8{goto bk
}
bG=0
bl: *_u8(a,uint32(b)+75)=uint8(bG)
do=base.I32_extend8_s(bG)
bH=do
bm:if bH<=0{goto bn
}
ak=bH-1
bo:fg=int32(*_u8(a,uint32(e+ak)))
if fg!=aB{bH=ak
goto bm
}
dp=ak+1
if dp!=8{goto bp
}
bI=0
bq:if do!=bI{goto br
}
ds=ak
bs: *_u8(a,uint32(ds+e))=uint8(aB)
aL=j-H|(S<<8+268304384|aB<<21)| -251658112
aW=aB
cj=H
aM=ai
aX=Y
aY=1
aN=aS
goto u
W:fb=int32(*_u16(a,uint32(Y)))
if uint32((fb-13312)&65535)<41984{goto z
}
goto X
Z:aj=7
goto aa
ab:bC=c9
goto ac
ad:bD=aj
bE=bC
da=bD
aA=bE
bt:fd=int32(*_u8(a,uint32(e+aA)))
*_u8(a,uint32(da+e))=uint8(fd)
db=aA+1
if db!=8{goto bu
}
bF=0
bv:fe=int32(*_i8(a,uint32(b)+75))
if bF!=fe{bD=aA
bE=bF
da=bD
aA=bE
goto bt
}
dc=aA
goto ae
bu:bF=db
goto bv
l:ej=ag<<16|bA
ek=ai
el=Y
em=aS
goto J
bc:dd=192
*_i32(a,uint32(f)+12)=dd
H=dd
S=249
goto c
bd:de=592
*_i32(a,uint32(f)+12)=de
H=de
S=250
goto c
be:df=880
*_i32(a,uint32(f)+12)=df
H=df
S=251
goto c
bf:dg=1328
*_i32(a,uint32(f)+12)=dg
H=dg
S=252
goto c
bg:dh=12352
*_i32(a,uint32(f)+12)=dh
H=dh
S=253
goto c
bh:di=12448
*_i32(a,uint32(f)+12)=di
H=di
S=254
goto c
bi:dj=65376
*_i32(a,uint32(f)+12)=dj
H=dj
S=255
goto c
bj:if j==65279{goto l
}
if 8175<uint32(G-56671232){goto l
}
dl=j&65408
*_i32(a,uint32(f)+12)=dl
H=dl
S=int32(uint32(G-56657920)>>7)
goto c
bk:bG=dn
goto bl
bn:ak=7
goto bo
bp:bI=dp
goto bq
br:bJ=ak
bK=bI
dq=bJ
aC=bK
bw:fh=int32(*_u8(a,uint32(e+aC)))
*_u8(a,uint32(dq+e))=uint8(fh)
dr=aC+1
if dr!=8{goto bx
}
bL=0
by:fi=int32(*_i8(a,uint32(b)+75))
if bL!=fi{bJ=aC
bK=bL
dq=bJ
aC=bK
goto bw
}
ds=aC
goto bs
bx:bL=dr
goto by
v:w=q<<8+384|(c-aG)
x=g
K=n
y=h
z=l
A=k
B=o
goto a
o:ap=c|917504
aq=g
aK=n
ar=h
as=l
at=k
Z=o
goto k
w:fW=15
*_u8(a,uint32(h))=uint8(fW)
ec=1
ej=W<<16|bN
ek=h+ec
el=aT
em=o-ec
goto J
bz:if uint32(c)<=159{goto bA
}
if c==65279{goto o
}
if 65520<=uint32(c){goto o
}
fy= *_i32(a,uint32(p))
if uint32(c-fy)<128{q=0
goto h
}
fz= *_i32(a,uint32(b)+36)
if uint32(c-fz)<128{q=1
goto h
}
fA= *_i32(a,uint32(b)+40)
if uint32(c-fA)<128{q=2
goto h
}
fB= *_i32(a,uint32(b)+44)
if uint32(c-fB)<128{q=3
goto h
}
fC= *_i32(a,uint32(b)+48)
if uint32(c-fC)<128{q=4
goto h
}
fD= *_i32(a,uint32(b)+52)
if uint32(c-fD)<128{q=5
goto h
}
fE= *_i32(a,uint32(b)+56)
if uint32(c-fE)<128{q=6
goto h
}
fF= *_i32(a,uint32(b)+60)
if 127<uint32(c-fF){goto bB
}
q=7
h:aG= *_i32(a,uint32(p+q<<2))
if uint32(C)<=uint32(l){goto x
}
aH=int32(*_u16(a,uint32(l)))
if uint32(aG+127)<uint32(aH){goto v
}
if uint32(aG)<=uint32(aH){goto x
}
if 127<uint32(aH){goto v
}
if 31<uint32(aH){goto x
}
if int32(1)<<(uint(aH)%32)&9729==0{goto v
}
x:dY=int32(*_i8(a,uint32(b)+75))
bZ=dY
bC:if bZ<=0{goto bD
}
an=bZ-1
bE:fG=int32(*_u8(a,uint32(e+an)))
if fG!=q{bZ=an
goto bC
}
dZ=an+1
if dZ!=8{goto bF
}
b0=0
bG:if dY!=b0{goto bH
}
d2=an
bI: *_u8(a,uint32(d2+e))=uint8(q)
w=c-aG|q<<8|4224
x=q
K=aG
y=h
z=l
A=k
B=o
goto a
am:fk= *_i32(a,uint32(p))
if uint32(i-fk)<128{v=0
goto i
}
fl= *_i32(a,uint32(b)+36)
if uint32(i-fl)<128{v=1
goto i
}
fm= *_i32(a,uint32(b)+40)
if uint32(i-fm)<128{v=2
goto i
}
fn= *_i32(a,uint32(b)+44)
if uint32(i-fn)<128{v=3
goto i
}
fo= *_i32(a,uint32(b)+48)
if uint32(i-fo)<128{v=4
goto i
}
fp= *_i32(a,uint32(b)+52)
if uint32(i-fp)<128{v=5
goto i
}
fq= *_i32(a,uint32(b)+56)
if uint32(i-fq)<128{v=6
goto i
}
fr= *_i32(a,uint32(b)+60)
if 127<uint32(i-fr){goto bJ
}
v=7
i:dC= *_i32(a,uint32(p+v<<2))
dD=int32(*_i8(a,uint32(b)+75))
bO=dD
bK:if bO<=0{goto bL
}
al=bO-1
bM:fs=int32(*_u8(a,uint32(e+al)))
if fs!=v{bO=al
goto bK
}
dE=al+1
if dE!=8{goto bN
}
bP=0
bO:if dD!=bP{goto bP
}
dH=al
bQ: *_u8(a,uint32(dH+e))=uint8(v)
w=i-dC|v<<8|4224
x=v
K=dC
y=h
z=aT
A=k
B=o
goto a
ak:if uint32(C)<=uint32(u){cz=W
cA=u
cB=h
cC=k
goto s
}
if o<=0{goto bR
}
l=u+2
c=int32(*_u16(a,uint32(u)))
if 95<uint32((c-32)&65535){goto bS
}
bT: *_u8(a,uint32(h))=uint8(c)
dA=l
goto ao
bR:a4=W
a5=u
a6=h
a7=k
a8=15
goto m
bU:dw=c-n
if uint32(dw)<128{dy=l
dz=dw
goto an
}
if c&63488!=55296{goto bz
}
if c&1024!=0{ed=c
ee=h
ef=l
eg=k
goto K
}
W=c
u=l
bM=1
goto M
bV:w=c|256
x=g
K=n
y=h
z=l
A=k
B=o
goto a
bS:if 31<uint32(c){goto bU
}
if int32(1)<<(uint(c)%32)&9729==0{goto bV
}
goto bT
al:a4=W
a5=u
a6=h
a7=k
a8=12
goto m
bJ:if uint32(I-56614080)<=127{goto bW
}
if uint32(I-56614480)<128{goto bX
}
if uint32(I-56614768)<128{goto bY
}
if uint32(I-56615216)<128{goto bZ
}
if uint32(I-56626240)<128{goto b0
}
if uint32(I-56626336)<128{goto b1
}
if uint32(I-56679264)<128{goto b2
}
if uint32(i)<128{goto w
}
if uint32(I-56732672)<12288{goto P
}
if uint32(i)<13312{goto P
}
if i&-16384!=65536{goto b3
}
P:dP=i&130944
*_i32(a,uint32(f)+12)=dP
J=dP
T=int32(uint32(i)>>7)
d:dR=int32(*_i8(a,uint32(b)+75))
aE=int32(*_u8(a,uint32(e+dR)))
*_i32(a,uint32(p+aE<<2))=J
dS=dR+1
if dS&255!=8{goto b4
}
bT=0
b5: *_u8(a,uint32(b)+75)=uint8(bT)
dT=base.I32_extend8_s(bT)
bU=dT
b6:if bU<=0{goto b7
}
am=bU-1
b8:fv=int32(*_u8(a,uint32(e+am)))
if fv!=aE{bU=am
goto b6
}
dU=am+1
if dU!=8{goto b9
}
bV=0
ca:if dT!=bV{goto cb
}
dX=am
cc: *_u8(a,uint32(dX+e))=uint8(aE)
aL=i-J|(T<<8-131072|aE<<21)|184549504
aW=aE
cj=J
aM=h
aX=aT
aY=k
aN=o
goto u
bL:al=7
goto bM
bN:bP=dE
goto bO
bP:bQ=al
bR=bP
dF=bQ
aD=bR
cd:ft=int32(*_u8(a,uint32(e+aD)))
*_u8(a,uint32(dF+e))=uint8(ft)
dG=aD+1
if dG!=8{goto ce
}
bS=0
cf:fu=int32(*_i8(a,uint32(b)+75))
if bS!=fu{bQ=aD
bR=bS
dF=bQ
aD=bR
goto cd
}
dH=aD
goto bQ
ce:bS=dG
goto cf
bW:dI=192
*_i32(a,uint32(f)+12)=dI
J=dI
T=249
goto d
bX:dJ=592
*_i32(a,uint32(f)+12)=dJ
J=dJ
T=250
goto d
bY:dK=880
*_i32(a,uint32(f)+12)=dK
J=dK
T=251
goto d
bZ:dL=1328
*_i32(a,uint32(f)+12)=dL
J=dL
T=252
goto d
b0:dM=12352
*_i32(a,uint32(f)+12)=dM
J=dM
T=253
goto d
b1:dN=12448
*_i32(a,uint32(f)+12)=dN
J=dN
T=254
goto d
b2:dO=65376
*_i32(a,uint32(f)+12)=dO
J=dO
T=255
goto d
b3:if i==65279{goto w
}
if 8175<uint32(I-56671232){goto w
}
dQ=i&65408
*_i32(a,uint32(f)+12)=dQ
J=dQ
T=int32(uint32(I-56657920)>>7)
goto d
b4:bT=dS
goto b5
b7:am=7
goto b8
b9:bV=dU
goto ca
cb:bW=am
bX=bV
dV=bW
aF=bX
cg:fw=int32(*_u8(a,uint32(e+aF)))
*_u8(a,uint32(dV+e))=uint8(fw)
dW=aF+1
if dW!=8{goto ch
}
bY=0
ci:fx=int32(*_i8(a,uint32(b)+75))
if bY!=fx{bW=aF
bX=bY
dV=bW
aF=bX
goto cg
}
dX=aF
goto cc
ch:bY=dW
goto ci
bA:w=c&127|512
x=g
K=n
y=h
z=l
A=k
B=o
goto a
bB:fJ= *(*int32)(unsafe.Add(a,_consts[349]))
if uint32(c-fJ)<128{goto cj
}
fK= *(*int32)(unsafe.Add(a,_consts[350]))
if uint32(c-fK)<128{goto ck
}
fL= *(*int32)(unsafe.Add(a,_consts[351]))
if uint32(c-fL)<128{goto cl
}
fM= *(*int32)(unsafe.Add(a,_consts[352]))
if uint32(c-fM)<128{goto cm
}
fN= *(*int32)(unsafe.Add(a,_consts[353]))
if uint32(c-fN)<128{goto cn
}
fO= *(*int32)(unsafe.Add(a,_consts[354]))
if uint32(c-fO)<128{goto co
}
fP= *(*int32)(unsafe.Add(a,_consts[355]))
if uint32(c-fP)<128{goto cp
}
fQ= *(*int32)(unsafe.Add(a,_consts[356]))
if uint32(c-fQ)<128{goto cq
}
d3= -1
cr:O=d3
j:if 0<=O{goto cs
}
U=f+12
if uint32(c-192)<=127{goto ct
}
if uint32(c-592)<128{goto cu
}
if uint32(c-880)<128{goto cv
}
if uint32(c-1328)<128{goto cw
}
if uint32(c-12352)<128{goto cx
}
if uint32(c-12448)<128{goto cy
}
if uint32(c-65376)<128{goto cz
}
b4= -1
if uint32(c)<128{aU=b4
goto p
}
if uint32(c-118784)<12288{goto Q
}
if uint32(c)<13312{goto Q
}
if c&-16384!=65536{goto cA
}
Q: *_i32(a,uint32(U))=c&130944
P=int32(uint32(c)>>7)
e:if 0<=P{goto cB
}
if 41983<uint32((c-13312)&65535){goto o
}
if uint32(l)<uint32(C){goto cC
}
cD:ap=c|983040
aq=g
aK=n
ar=h
as=l
at=0
Z=o
goto k
bD:an=7
goto bE
bF:b0=dZ
goto bG
bH:b1=b0
b2=an
aI=b1
d0=b2
cE:fH=int32(*_u8(a,uint32(e+aI)))
*_u8(a,uint32(d0+e))=uint8(fH)
d1=aI+1
if d1!=8{goto cF
}
b3=0
cG:fI=int32(*_i8(a,uint32(b)+75))
if b3!=fI{b1=b3
b2=aI
aI=b1
d0=b2
goto cE
}
d2=aI
goto bI
cF:b3=d1
goto cG
cj:O=0
goto j
ck:O=1
goto j
cl:O=2
goto j
cm:O=3
goto j
cn:O=4
goto j
co:O=5
goto j
cp:O=6
goto j
cq:d3=7
goto cr
cs:fR= *_i32(a,uint32(O<<2)+uint32(_consts[349]))
w=O<<8+256|(c-fR)
x=g
K=n
y=h
z=l
A=k
B=o
goto a
ct: *_i32(a,uint32(U))=192
P=249
goto e
cu: *_i32(a,uint32(U))=592
P=250
goto e
cv: *_i32(a,uint32(U))=880
P=251
goto e
cw: *_i32(a,uint32(U))=1328
P=252
goto e
cx: *_i32(a,uint32(U))=12352
P=253
goto e
cy: *_i32(a,uint32(U))=12448
P=254
goto e
cz: *_i32(a,uint32(U))=65376
P=255
goto e
p:P=aU
goto e
cA:if c==65279{aU=b4
goto p
}
if 8175<uint32(c-57344){aU=b4
goto p
}
*_i32(a,uint32(U))=c&65408
aU=int32(uint32(c-44032)>>7)
goto p
cB:d4=int32(*_i8(a,uint32(b)+75))
b5=int32(*_u8(a,uint32(e+d4)))
d5=d4+1
if d5&255!=8{goto cH
}
d6=0
cI: *_u8(a,uint32(b)+75)=uint8(d6)
b6= *_i32(a,uint32(f)+12)
*_i32(a,uint32(p+b5<<2))=b6
b7=base.I32_extend8_s(b5)
aV=b+76
d7=int32(*_i8(a,uint32(b)+75))
b8=d7
cJ:if b8<=0{goto cK
}
ao=b8-1
cL:fS=int32(*_u8(a,uint32(aV+ao)))
if fS!=b7&255{b8=ao
goto cJ
}
d8=ao+1
if d8!=8{goto cM
}
b9=0
cN:if d7!=b9{goto cO
}
eb=ao
cP: *_u8(a,uint32(eb+aV))=uint8(b7)
ap=c-b6|(b5<<16+1572864|P<<8)|128
aq=b7
aK=b6
ar=h
as=l
at=k
Z=o
goto k
cH:d6=d5
goto cI
cK:ao=7
goto cL
cM:b9=d8
goto cN
cO:ca=b9
cb=ao
aJ=ca
d9=cb
cQ:fT=int32(*_u8(a,uint32(aV+aJ)))
*_u8(a,uint32(d9+aV))=uint8(fT)
ea=aJ+1
if ea!=8{goto cR
}
cc=0
cS:fU=int32(*_i8(a,uint32(b)+75))
if cc!=fU{ca=cc
cb=aJ
aJ=ca
d9=cb
goto cQ
}
eb=aJ
goto cP
cR:cc=ea
goto cS
cC:fV=int32(*_u16(a,uint32(l)))
if 41983<uint32((fV-13312)&65535){goto o
}
goto cD
D: *_u8(a,uint32(eB))=uint8(aa)
goto ag
E:f2=int32(uint32(aa)>>8)
*_u8(a,uint32(cr))=uint8(f2)
eB=cr+1
goto D
F:f1=int32(uint32(aa)>>16)
*_u8(a,uint32(cq))=uint8(f1)
cr=cq+1
goto E
af:f0=int32(uint32(aa)>>24)
*_u8(a,uint32(X)+76)=uint8(f0)
cq=X+77
goto F
ah:a3=int32(uint32(aa)>>(uint(a2<<3)%32))
goto ai
G: *_u8(a,uint32(ct))=uint8(a3)
cu=aZ
cv=a0
cw=a1
cx=eC
cy=ct+1
goto t
H:f4=int32(uint32(a3)>>8)
*_u8(a,uint32(cs))=uint8(f4)
ct=cs+1
goto G
aj:f3=int32(uint32(a3)>>16)
*_u8(a,uint32(ab))=uint8(f3)
cs=ab+1
goto H
}
func _f32(a unsafe.Pointer,x uint32)*float32{return(*float32)(unsafe.Add(a,x))}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
