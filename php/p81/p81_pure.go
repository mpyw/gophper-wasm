//go:build !arm64 && !amd64

package p81
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p80"
"unsafe"
)
func Fn1266(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,dD,b,dE,dF,dG,dH,az,dI,dJ,aA,dK,dL,t,dM,dN int32
var dO,dP,dQ,dR,bt,bu,dS,dT,bv,bw,dU,e,dV,aB,dW,bx int32
var aC,by,aa,ab,bz,dX,dY,bA,aD,bB,aE,ac,bC,dZ,d0,d1 int32
var d2,bD,d3,d4,d5,d6,bE,d7,d8,x,y,d9,bF,ea,i,aF int32
var eb,aG,ec,bG,aH,bH,ad,ae,bI,ed,ee,bJ,aI,bK,aJ,aK int32
var ef,eg,eh,ei,ej,ek,el,em,bL,en,c,aL,k,aM,bM,aN int32
var z,A,aO,eo,ep,bN,bO,bP,af,ag,eq,er,es,bQ,bR,et int32
var eu,ev,bS,ew,aP,bT,aQ,B,C,aR,ex,ey,bU,bV,bW,ah int32
var ai,ez,eA,eB,aS,bX,aT,D,E,aU,eC,eD,bY,bZ,b0,aj int32
var ak,eE,eF,eG,aV,b1,aW,F,G,aX,eH,eI,b2,b3,b4,al int32
var am,eJ,eK,eL,eM,eN,eO,b5,eP,f,n,an,eQ,eR,eS,b6 int32
var eT,eU,eV,eW,eX,b7,eY,aY,u,b8,b9,ca,eZ,cb,aZ,a0 int32
var e0,e1,e2,e3,e4,e5,cc,e6,e7,cd,e8,e9,fa,fb,fc,ce int32
var fd,cf,cg,g,H,I,J,h,fe,ch,ci,cj,ck,a1,cl,cm int32
var cn,co,ff,fg,fh,cp,fi,cq,cr,K,o,p,L,q,fj,fk int32
var fl,cs,fm,ct,fn,fo,fp,fq,cu,fr,fs,ft,fu,cv,fv,v int32
var fw,a2,fx,cw,a3,cx,ao,ap,cy,fy,fz,cz,a4,cA,a5,w int32
var fA,fB,fC,a6,N,cB,fD,aq,fE,fF,fG,cC,cD,fH,fI,cE int32
var fJ,fK,cF,O,cG,cH,r,cI,fL,fM,cJ,l,cK,fN,fO,cL int32
var P,Q,fP,cM,fQ,cN,fR,ar,fS,cO,fT,fU,cP,d,fV,cQ int32
var fW,a7,fX,as,cR,fY,fZ,a8,a9,ba,f0,bb,bc,bd,cS,cT int32
var cU,be,cV,bf,cW,cX,cY,cZ,c0,at,f1,f2,f3,f4,f5,f6 int32
var f7,f8,f9,au,ga,c1,bg,gb,gc,gd,R,ge,c2,c3,c4,c5 int32
var c6,gf,bh,gg,gh,gi,gj,gk,S,gl,gm,c7,c8,gn,av,gp int32
var c9,da,bi,db,gq,gr,gs,aw,gt,gu,dc,bj,gv,gw,T,dd int32
var de,s,df,gx,bk,gy,U,gz,gA,dg,gB,gC,gD,gE,dh,gF int32
var gG,gH,gI,gJ,gK,gL,gM,bl,gN,bm,ax,bn,gO,di,V,gP int32
var bo,gQ,dj,gR,ay,bp,dk,dl,gS,dm,gT,gU,dn,gV,gW,gX int32
var gY,gZ,g0,g1,g2,g3,g4,g5,g6,g7,g8,do,dp,g9,dq,ha int32
var hb,hc,W,X,hd,he,hf,dr,hg,hh,hi,ds,hj,dt,hk,du int32
var hl,dv,hm,hn,Y,ho,hp,dw,hq,hr,hs,ht,hu,hv,hw,dx int32
var hx,hy,hz,hA,dy,hB,Z,hC,hD,dz,hE,hF,hG,hH int32
var hI,hJ,dA,hK,hL,bq,hM,dB,hN,hO,br,hP,dC,hQ,hR,bs int64
var hS,hT,hU,hV int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=dR,dU,d5,eb,eg,ej,fw,fB,f6,g2,hm,ht,hK,hN,hQ
j=0
dD=m.G0
b=dD-304
m.G0=b
*_i32(a,uint32(b)+300)=j
*_i32(a,uint32(b)+284)=j
*_i64(a,uint32(b)+272)=420
*_i64(a,uint32(b)+264)=0
*_i64(a,uint32(b)+256)= -1
dE=1
*_u8(a,uint32(b)+255)=uint8(dE)
dF= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+224))=b+264
*_i32(a,uint32(b+228))=b+256
*_i32(a,uint32(b+232))=b+255
*_i32(a,uint32(b)+208)=b+292
*_i32(a,uint32(b)+212)=b+288
*_i32(a,uint32(b)+216)=b+284
*_i32(a,uint32(b)+220)=b+272
dG=Fn11538(m,dF,9600727,b+208)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
if dG== -1{goto b
}
az= *_i32(a,uint32(b)+292)
dI= *_i32(a,uint32(az)+16)
if dI==0{goto ad
}
aA= *_i32(a,uint32(b)+288)
dK= *_i32(a,uint32(aA)+16)
if dK==0{goto ae
}
t= *_i32(a,uint32(b)+284)
if t==0{goto v
}
dM= *_i32(a,uint32(t)+16)
if dM!=0{goto v
}
Fn11516(m,3)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
b:m.G0=b+304
return
a:return
ad:Fn11516(m,1)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
goto b
ae:Fn11516(m,2)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
goto b
v:hI= *_i64(a,uint32(b)+264)
if hI<0{goto af
}
dP=int32(*_u8(a,uint32(b)+255))
if dP!=0{goto w
}
hJ= *_i64(a,uint32(b)+256)
if 0<=hJ{goto w
}
Fn11511(m,6,9434711,0)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
goto b
af:Fn11511(m,5,9434711,0)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto b
w:if l2==0{goto ag
}
if t!=0{goto ah
}
bv=9844351
ai: *_i32(a,uint32(b+160))=bv
*_i32(a,uint32(b)+156)=aA
*_i32(a,uint32(b)+152)=az
bw=0
*_i32(a,uint32(b)+148)=bw
*_i32(a,uint32(b)+144)=l2
dU=28089568
e=Fn13852(m,bw,8607140,b+144)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
dA= *_i64(a,uint32(e)+8)
if dA==0{goto aj
}
bq=dA
ak:aB= *(*int32)(unsafe.Add(a,_consts[0]))
dW= *(*int32)(unsafe.Add(a,_consts[1]))
bx= *_i32(a,uint32(aB+(dW|base.I32_wrap_i64(bq))<<2))
if bx== -1{goto al
}
aC=bx+aB
by= *_i32(a,uint32(aC)+24)
if by==e{aE=aC
goto x
}
aa=aC
ab=by
am:hM= *_i64(a,uint32(aa)+16)
if hM!=bq{goto k
}
if ab==0{goto k
}
bz= *_i32(a,uint32(ab)+16)
dX= *_i32(a,uint32(e)+16)
if bz!=dX{goto k
}
dY=Fn37983(m,ab+20,e+20,bz)
a=m.M
if dY==0{aE=aa
goto x
}
k:bA= *_i32(a,uint32(aa)+12)
if bA== -1{goto an
}
aD=bA+aB
bB= *_i32(a,uint32(aD)+24)
if bB!=e{aa=aD
ab=bB
goto am
}
aE=aD
x:ac=aE
y:if ac==0{c=e
goto z
}
bC= *_i32(a,uint32(ac))
dZ= *_i32(a,uint32(bC)+16)
d0= *(*int32)(unsafe.Add(a,_consts[2]))
if dZ!=d0{goto ao
}
d4= *(*int32)(unsafe.Add(a,_consts[3]))
d5=Fn11547(m,l1,d4)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
bE= *_i32(a,uint32(l1))
d7= *_i32(a,uint32(bC)+20)
*_i32(a,uint32(bE-8))=d7
d8=int32(*_u8(a,uint32(e)+4))
if d8&64==0{goto ap
}
i=e
aq:aF=bE-4
*_i32(a,uint32(aF))=i
eb=27971168
dB= *_i64(a,uint32(i)+8)
if dB==0{goto ar
}
br=dB
as:aG= *(*int32)(unsafe.Add(a,_consts[4]))
ec= *(*int32)(unsafe.Add(a,_consts[5]))
bG= *_i32(a,uint32(aG+(ec|base.I32_wrap_i64(br))<<2))
if bG== -1{goto at
}
aH=bG+aG
bH= *_i32(a,uint32(aH)+24)
if bH==i{aJ=aH
goto A
}
ad=aH
ae=bH
au:hP= *_i64(a,uint32(ad)+16)
if hP!=br{goto l
}
if ae==0{goto l
}
bI= *_i32(a,uint32(ae)+16)
ed= *_i32(a,uint32(i)+16)
if bI!=ed{goto l
}
ee=Fn37983(m,ae+20,i+20,bI)
a=m.M
if ee==0{aJ=ad
goto A
}
l:bJ= *_i32(a,uint32(ad)+12)
if bJ== -1{goto av
}
aI=bJ+aG
bK= *_i32(a,uint32(aI)+24)
if bK!=i{ad=aI
ae=bK
goto au
}
aJ=aI
A:aK=aJ
B:if aK!=0{goto aw
}
ax:ei= *_i32(a,uint32(aF))
ej=Fn13285(m,27971168,ei,l1)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
el=int32(*_u8(a,uint32(e)+4))
if el&64!=0{goto b
}
em= *_i32(a,uint32(e))
bL=em-1
*_i32(a,uint32(e))=bL
if bL!=0{goto b
}
Fn11415(m,e)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
goto b
z:aL= *_i32(a,uint32(b)+284)
if aL!=0{goto ay
}
bQ= *(*int32)(unsafe.Add(a,_consts[6]))
if bQ!=0{f=bQ
goto c
}
bR=0
Fn10898(m,bR,2,9039331,bR)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
eu=int32(*_u8(a,uint32(c)+4))
if eu&64!=0{goto C
}
ev= *_i32(a,uint32(c))
bS=ev-1
*_i32(a,uint32(c))=bS
if bS!=0{goto C
}
Fn11415(m,c)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
C: *_i32(a,uint32(l1)+8)=2
goto b
ag:dR=27971224
bt= *(*int32)(unsafe.Add(a,_consts[7]))
*(*int32)(unsafe.Add(a,_consts[7]))=bt+1
if t!=0{goto az
}
bu=9844351
aA: *_i32(a,uint32(b+192))=bu
*_i32(a,uint32(b)+176)=l2
*_i32(a,uint32(b)+184)=az
*_i32(a,uint32(b)+188)=aA
*_i32(a,uint32(b)+180)=bt
dS=Fn13852(m,0,8607140,b+176)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
c=dS
goto z
az:bu=t+20
goto aA
ah:bv=t+20
goto ai
aj:hK=Fn13772(m,e)
a=m.M
hL= *_i64(a,uint32(e)+8)
bq=hL
goto ak
al:ac=0
goto y
an:ac=0
goto y
ao:d1=int32(*_u8(a,uint32(e)+4))
if d1&64!=0{goto D
}
d2= *_i32(a,uint32(e))
bD=d2-1
*_i32(a,uint32(e))=bD
if bD!=0{goto D
}
Fn11415(m,e)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
D: *_i32(a,uint32(l1)+8)=2
goto b
ap:x= *_i32(a,uint32(e)+16)
y=Fn11413(m,(x+28)&-8)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
*_i32(a,uint32(y)+16)=x
*_i64(a,uint32(y)+8)=0
*_i64(a,uint32(y))=644245094401
bF=y+20
if x!=0{goto aB
}
aC:ea=0
*_u8(a,uint32(x+bF))=uint8(ea)
i=y
goto aq
aB:base.MemoryCopy(m,bF,e+20,x)
goto aC
ar:hN=Fn13772(m,i)
a=m.M
hO= *_i64(a,uint32(i)+8)
br=hO
goto as
at:aK=0
goto B
av:aK=0
goto B
aw:ef= *_i32(a,uint32(aF))
eg=Fn13309(m,27971168,ef)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
goto ax
c:n= *_i32(a,uint32(b)+288)
an= *_i32(a,uint32(n)+16)
if 4<=uint32(an){goto aD
}
if an==3{goto aE
}
if uint32(an)<2{goto aF
}
aG:aY=base.B2i32(an==3)
u=0
b8=int32(*_u8(a,uint32(n)+21))
switch b8-100{case 0:goto aH
case 1,2,3,4,5,6,7,9,10,11,12,13,14,15:goto aI
case 8:goto aJ
case 16:g=u
H=n
I=1
J=u
h=j
goto d
default:}
if b8==45{goto aK
}
aI:Fn11511(m,2,9583750,0)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
e4=int32(*_u8(a,uint32(c)+4))
if e4&64!=0{goto b
}
e5= *_i32(a,uint32(c))
cc=e5-1
*_i32(a,uint32(c))=cc
if cc!=0{goto b
}
Fn11415(m,c)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
goto b
aL:aP=0
bT=int32(*(*uint8)(unsafe.Add(a,_consts[8])))
if bT==aP{ah=k
ai=aP
goto m
}
aQ=8956940
B=k
C=bT
aM:aR=int32(*_u8(a,uint32(B)))
if aR==0{goto aN
}
if C==aR{goto E
}
ex=Fn37838(m,C)
a=m.M
ey=Fn37838(m,aR)
a=m.M
if ex==ey{goto E
}
ah=B
ai=C
m:ez=Fn37838(m,ai)
a=m.M
eA=int32(*_u8(a,uint32(ah)))
eB=Fn37838(m,eA)
a=m.M
if ez-eB==0{goto aO
}
aS=0
bX=int32(*(*uint8)(unsafe.Add(a,_consts[9])))
if bX==aS{aj=k
ak=aS
goto n
}
aT=8942907
D=k
E=bX
aP:aU=int32(*_u8(a,uint32(D)))
if aU==0{goto aQ
}
if E==aU{goto F
}
eC=Fn37838(m,E)
a=m.M
eD=Fn37838(m,aU)
a=m.M
if eC==eD{goto F
}
aj=D
ak=E
n:eE=Fn37838(m,ak)
a=m.M
eF=int32(*_u8(a,uint32(aj)))
eG=Fn37838(m,eF)
a=m.M
if eE-eG==0{goto aR
}
aV=0
b1=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
if b1==aV{al=k
am=aV
goto o
}
aW=8942378
F=k
G=b1
aS:aX=int32(*_u8(a,uint32(F)))
if aX==0{goto aT
}
if G==aX{goto G
}
eH=Fn37838(m,G)
a=m.M
eI=Fn37838(m,aX)
a=m.M
if eH==eI{goto G
}
al=F
am=G
o:eJ=Fn37838(m,am)
a=m.M
eK=int32(*_u8(a,uint32(al)))
eL=Fn37838(m,eK)
a=m.M
if eJ-eL==0{goto aU
}
*_i32(a,uint32(b)+128)=aL
Fn10898(m,0,2,8953829,b+128)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN=int32(*_u8(a,uint32(c)+4))
if eN&64!=0{goto H
}
eO= *_i32(a,uint32(c))
b5=eO-1
*_i32(a,uint32(c))=b5
if b5!=0{goto H
}
Fn11415(m,c)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
H: *_i32(a,uint32(l1)+8)=2
goto b
ay:k=aL+20
aM=0
bM=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if bM==aM{af=k
ag=aM
goto p
}
aN=9139581
z=k
A=bM
aV:aO=int32(*_u8(a,uint32(z)))
if aO==0{goto aW
}
if A==aO{goto I
}
eo=Fn37838(m,A)
a=m.M
ep=Fn37838(m,aO)
a=m.M
if eo==ep{goto I
}
af=z
ag=A
p:eq=Fn37838(m,ag)
a=m.M
er=int32(*_u8(a,uint32(af)))
es=Fn37838(m,er)
a=m.M
if eq-es!=0{goto aL
}
f=10398128
goto c
aX:af=bO
ag=aM
goto p
aW:af=z
ag=A
goto p
I:bN=1
bO=z+bN
bP=int32(*_u8(a,uint32(aN)))
if bP!=0{aN=aN+bN
z=bO
A=bP
goto aV
}
goto aX
aY:ah=bV
ai=aP
goto m
aN:ah=B
ai=C
goto m
E:bU=1
bV=B+bU
bW=int32(*_u8(a,uint32(aQ)))
if bW!=0{aQ=aQ+bU
B=bV
C=bW
goto aM
}
goto aY
aO:f=10398180
goto c
aZ:aj=bZ
ak=aS
goto n
aQ:aj=D
ak=E
goto n
F:bY=1
bZ=D+bY
b0=int32(*_u8(a,uint32(aT)))
if b0!=0{aT=aT+bY
D=bZ
E=b0
goto aP
}
goto aZ
aR:f=10398232
goto c
a0:al=b3
am=aV
goto o
aT:al=F
am=G
goto o
G:b2=1
b3=F+b2
b4=int32(*_u8(a,uint32(aW)))
if b4!=0{aW=aW+b2
F=b3
G=b4
goto aS
}
goto a0
aU:f=10398284
goto c
aD:Fn11511(m,2,8554286,0)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
eR=int32(*_u8(a,uint32(c)+4))
if eR&64!=0{goto b
}
eS= *_i32(a,uint32(c))
b6=eS-1
*_i32(a,uint32(c))=b6
if b6!=0{goto b
}
Fn11415(m,c)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
goto b
d:fe=int32(*_u8(a,uint32(H)+20))
switch fe-99{case 0:goto a1
default:case 11:goto a2
case 15:goto a3
case 20:goto a4
}
Fn11511(m,2,9594657,0)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
fg=int32(*_u8(a,uint32(c)+4))
if fg&64!=0{goto b
}
fh= *_i32(a,uint32(c))
cp=fh-1
*_i32(a,uint32(c))=cp
if cp!=0{goto b
}
Fn11415(m,c)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
goto b
J:g=u
H=n
I=aY
J=cf
h=cg
goto d
aK:e8=int32(*_u8(a,uint32(f)+4))
if e8&15!=0{goto a5
}
e9= *_i32(a,uint32(f))
*_i32(a,uint32(b)+96)=e9
Fn10898(m,0,2,8613762,b+96)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
fb=int32(*_u8(a,uint32(c)+4))
if fb&64!=0{goto K
}
fc= *_i32(a,uint32(c))
ce=fc-1
*_i32(a,uint32(c))=ce
if ce!=0{goto K
}
Fn11415(m,c)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
K: *_i32(a,uint32(l1)+8)=2
goto b
aF:e7= *_i32(a,uint32(f)+4)
cd=0
g=e7&15
H=n
I=cd
J=cd
h=1
goto d
aE:eU=int32(*_u8(a,uint32(n)+22))
if eU==116{goto aG
}
Fn11511(m,2,9583804,0)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
eW=int32(*_u8(a,uint32(c)+4))
if eW&64!=0{goto b
}
eX= *_i32(a,uint32(c))
b7=eX-1
*_i32(a,uint32(c))=b7
if b7!=0{goto b
}
Fn11415(m,c)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
goto b
L:a0=15
if cb&a0!=0{goto a6
}
e0= *_i32(a,uint32(f))
*_i32(a,uint32(b)+112)=e0
Fn10898(m,0,8,8408992,b+112)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
e2= *_i32(a,uint32(b)+288)
g=a0
H=e2
I=aY
J=u
h=aZ
goto d
aJ:eZ= *_i32(a,uint32(f)+4)
cb=eZ
aZ=0
goto L
aH:b9=1
ca= *_i32(a,uint32(f)+4)
if ca&15!=0{cb=ca
aZ=b9
goto L
}
cf=u
cg=b9
goto J
a6:g=a0
H=n
I=aY
J=u
h=aZ
goto d
a5:cf=1
cg=j
goto J
e:if I!=0{goto a7
}
v=o
a8:fw=27971168
dC= *_i64(a,uint32(c)+8)
if dC==0{goto a9
}
bs=dC
ba:a2= *(*int32)(unsafe.Add(a,_consts[4]))
fx= *(*int32)(unsafe.Add(a,_consts[5]))
cw= *_i32(a,uint32(a2+(fx|base.I32_wrap_i64(bs))<<2))
if cw== -1{goto bb
}
a3=cw+a2
cx= *_i32(a,uint32(a3)+24)
if cx==c{a5=a3
goto M
}
ao=a3
ap=cx
bc:hS= *_i64(a,uint32(ao)+16)
if hS!=bs{goto q
}
if ap==0{goto q
}
cy= *_i32(a,uint32(ap)+16)
fy= *_i32(a,uint32(c)+16)
if cy!=fy{goto q
}
fz=Fn37983(m,ap+20,c+20,cy)
a=m.M
if fz==0{a5=ao
goto M
}
q:cz= *_i32(a,uint32(ao)+12)
if cz== -1{goto bd
}
a4=cz+a2
cA= *_i32(a,uint32(a4)+24)
if cA!=c{ao=a4
ap=cA
goto bc
}
a5=a4
M:w=a5
N:if w==0{goto be
}
ar= *_i32(a,uint32(w))
fS= *_i32(a,uint32(w)+4)
cO= *_i32(a,uint32(w)+8)
*_i32(a,uint32(l1)+8)=cO
*_i32(a,uint32(l1)+4)=fS
*_i32(a,uint32(l1))=ar
if cO&65280!=0{goto bf
}
cP=ar
bg:d=cP-8
O:fV=int32(*_u8(a,uint32(f)+4))
if fV&15==0{goto h
}
cQ= *(*int32)(unsafe.Add(a,_consts[12]))
if cQ==0{goto h
}
fW= *_i32(a,uint32(d))
a7= *_i32(a,uint32(fW)+4)
fX= *(*int32)(unsafe.Add(a,_consts[4]))
as=fX
cR=cQ<<5
bh:fY=int32(*_u8(a,uint32(as+8)))
if fY==0{goto r
}
fZ= *_i32(a,uint32(as))
a8= *_i32(a,uint32(fZ-8))
if a8==0{goto r
}
a9= *_i32(a,uint32(a8)+4)
if a7==a9{goto P
}
ba= *_i32(a,uint32(a7)+16)
f0= *_i32(a,uint32(a9)+16)
if ba!=f0{goto r
}
bb=0
if ba==bb{bf=bb
goto Q
}
bc=a7+20
bd=a9+20
cS=ba
bi:cT=int32(*_u8(a,uint32(bc)))
cU=int32(*_u8(a,uint32(bd)))
if cT==cU{goto bj
}
bf=cT-cU
Q:if bf==0{goto P
}
r:cW=32
cX=cR-cW
if cX!=0{as=as+cW
cR=cX
goto bh
}
h:if l2!=0{goto bk
}
at=0
bl:if v==0{goto R
}
if h!=0{goto bm
}
f4= *_i32(a,uint32(d))
f5= *_i32(a,uint32(f4)+4)
*_i32(a,uint32(b)+80)=f5+20
f6=Fn13850(m,b+296,0,8809938,b+80)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
f8=int32(*_u8(a,uint32(q)))
if f8!=114{R=p
goto i
}
f9=int32(*_u8(a,uint32(q)+1))
if f9!=0{R=p
goto i
}
au=9137603
ga= *_i32(a,uint32(b)+296)
c1=0
bg=Fn11241(m,ga,au,at|16,c1,c1)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
gc= *_i32(a,uint32(d))
*_i32(a,uint32(gc)+48)=bg
if l2!=0{R=au
goto i
}
if bg==0{R=au
goto i
}
Fn1267(m,bg)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
R=au
i:ge= *_i32(a,uint32(d))
c2= *_i32(a,uint32(ge)+48)
if c2!=0{goto bn
}
c3=9140529
bo:c4=c2
c5=c3
bp:if c4!=0{goto f
}
c6=0
*_i32(a,uint32(b)+248)=c6
gf= *_i32(a,uint32(b)+296)
bh=Fn11241(m,gf,c5,at|24,b+248,c6)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
gh= *_i32(a,uint32(d))
*_i32(a,uint32(gh)+48)=bh
if bh==0{goto S
}
if l2==0{goto bq
}
br:if h==0{goto S
}
gj= *_i32(a,uint32(b)+248)
if gj==0{goto bs
}
gk= *_i32(a,uint32(d))
S= *_i32(a,uint32(gk)+4)
gl=int32(*_u8(a,uint32(S)+4))
if gl&64!=0{goto T
}
gm= *_i32(a,uint32(S))
c7=gm-1
*_i32(a,uint32(S))=c7
if c7!=0{goto T
}
if l2==0{goto bt
}
Fn38023(m,S)
a=m.M
c8= *_i32(a,uint32(b)+248)
gn= *_i32(a,uint32(c8)+16)
bi=gn
db=c8+20
bu:gq=Fn11413(m,(bi+28)&-8)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
T=bi
dd=150
de=db
s=gq
bv: *_i32(a,uint32(s)+16)=T
*_i64(a,uint32(s)+8)=0
*_i32(a,uint32(s)+4)=dd
*_i32(a,uint32(s))=1
df=s+20
if T!=0{goto bw
}
bx:gx=0
*_u8(a,uint32(T+df))=uint8(gx)
bk=s
U:gy= *_i32(a,uint32(d))
*_i32(a,uint32(gy)+4)=bk
S:U= *_i32(a,uint32(b)+248)
if U==0{goto f
}
gz=int32(*_u8(a,uint32(U)+4))
if gz&64!=0{goto f
}
gA= *_i32(a,uint32(U))
dg=gA-1
*_i32(a,uint32(U))=dg
if dg!=0{goto f
}
Fn11415(m,U)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
f:if h==0{goto by
}
bz:gE= *_i32(a,uint32(d))
dh= *_i32(a,uint32(gE)+48)
if dh==0{goto g
}
gF= *_i32(a,uint32(b)+300)
if gF!=0{goto j
}
gG=Fn11214(m,dh,6,0,1)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
if gG!=0{goto bA
}
gI= *_i32(a,uint32(b)+300)
if gI!=0{goto j
}
gJ= *_i32(a,uint32(d))
gK= *_i32(a,uint32(gJ)+48)
gL=Fn11214(m,gK,6,v,0)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
if gL==0{goto R
}
bl=8809750
V: *_i32(a,uint32(b)+300)=bl
j:g8= *(*int32)(unsafe.Add(a,_consts[13]))
if g8!=0{goto g
}
do= *_i32(a,uint32(f))
dp= *_i32(a,uint32(b)+300)
if dp==0{goto bB
}
*_i32(a,uint32(b)+52)=dp
*_i32(a,uint32(b)+48)=do
Fn10898(m,0,2,8623128,b+48)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
g:hz=int32(*_u8(a,uint32(c)+4))
if hz&64!=0{goto W
}
hA= *_i32(a,uint32(c))
dy=hA-1
*_i32(a,uint32(c))=dy
if dy!=0{goto W
}
Fn11415(m,c)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
W:Z= *_i32(a,uint32(d)+4)
hC=int32(*_u8(a,uint32(Z)+4))
if hC&64!=0{goto s
}
hD= *_i32(a,uint32(Z))
dz=hD-1
*_i32(a,uint32(Z))=dz
if dz!=0{goto s
}
if l2!=0{goto bC
}
Fn11415(m,Z)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
s:hF= *_i32(a,uint32(d))
Fn1264(m,hF)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
*_i32(a,uint32(d))=0
Fn13803(m,l1)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
bD:if h!=0{goto bE
}
cq=9140521
bF:if h!=0{goto bG
}
cr=9140529
bH:K=a1
o=2
p=cq
L=cl
q=cr
goto e
a2:cn=2
co=9140521
K=3
o=int32(uint32(g)>>(uint(cn)%32))&cn
p=co
L=j
q=co
goto e
a1:a1=4
cl=1
if g&a1!=0{goto bD
}
cm=9140529
K=a1
o=j
p=cm
L=cl
q=cm
goto e
a4:cj=2
ck=9140525
K=cj
o=g&cj
p=ck
L=j
q=ck
goto e
a3:ch=1
ci=8685424
K=ch
o=g&ch
p=ci
L=j
q=ci
goto e
bE:cq=9140529
goto bF
bG:cr=9140525
goto bH
a7:if J!=0{goto bI
}
if o==0{goto bJ
}
v=o|4
goto a8
bI:Fn11511(m,2,9526604,0)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
fk=int32(*_u8(a,uint32(c)+4))
if fk&64!=0{goto b
}
fl= *_i32(a,uint32(c))
cs=fl-1
*_i32(a,uint32(c))=cs
if cs!=0{goto b
}
Fn11415(m,c)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
goto b
bJ:ct= *_i32(a,uint32(f))
fn=int32(*_u8(a,uint32(f)+4))
if fn&15==0{goto bK
}
*_i32(a,uint32(b)+16)=ct
Fn10898(m,0,2,8890476,b+16)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
ft=int32(*_u8(a,uint32(c)+4))
if ft&64!=0{goto X
}
fu= *_i32(a,uint32(c))
cv=fu-1
*_i32(a,uint32(c))=cv
if cv!=0{goto X
}
Fn11415(m,c)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
X: *_i32(a,uint32(l1)+8)=2
goto b
bK: *_i32(a,uint32(b))=ct
Fn10898(m,0,2,9526522,b)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
fp=int32(*_u8(a,uint32(c)+4))
if fp&64!=0{goto Y
}
fq= *_i32(a,uint32(c))
cu=fq-1
*_i32(a,uint32(c))=cu
if cu!=0{goto Y
}
Fn11415(m,c)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
Y: *_i32(a,uint32(l1)+8)=2
goto b
a9:hQ=Fn13772(m,c)
a=m.M
hR= *_i64(a,uint32(c)+8)
bs=hR
goto ba
bb:w=0
goto N
bd:w=0
goto N
be:fA= *(*int32)(unsafe.Add(a,_consts[3]))
fB=Fn11547(m,l1,fA)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
a6= *_i32(a,uint32(l1))
N=a6-8
if l2==0{goto bL
}
fF=Fn11492(m,1,56)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
*_i32(a,uint32(N))=fF
cC= *_i32(a,uint32(b)+292)
cD= *_i32(a,uint32(cC)+16)
fH=Fn11413(m,(cD+28)&-8)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
cF=g|32
O=cD
cG=150
cH=cC
r=fH
bM: *_i32(a,uint32(r)+16)=O
*_i64(a,uint32(r)+8)=0
*_i32(a,uint32(r)+4)=cG
*_i32(a,uint32(r))=1
cI=r+20
if O!=0{goto bN
}
bO:fL=0
*_u8(a,uint32(O+cI))=uint8(fL)
fM= *_i32(a,uint32(N))
cJ=cF
l=fM
cK=r
bP: *_i32(a,uint32(l)+52)=v
*_i32(a,uint32(l)+8)=K
*_i32(a,uint32(l)+4)=cK
hT= *_i64(a,uint32(b)+272)
*_u32(a,uint32(l)+20)=uint32(hT)
hU= *_i64(a,uint32(b)+264)
*_i64(a,uint32(l)+24)=hU
hV= *_i64(a,uint32(b)+256)
*_i64(a,uint32(l)+32)=hV
fN= *_i32(a,uint32(f)+4)
*_i32(a,uint32(l)+40)=cJ|fN&-16
fO= *_i32(a,uint32(c)+4)
cL=fO&64
if l2!=0{goto bQ
}
if cL==0{goto bR
}
bS: *_i32(a,uint32(a6-4))=c
d=N
goto O
bT:cE= *_i32(a,uint32(aq)+16)
fJ=Fn11462(m,(cE+28)&-8)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
cF=g
O=cE
cG=22
cH=aq
r=fJ
goto bM
bL:cB=Fn11470(m,1,56)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
*_i32(a,uint32(N))=cB
aq= *_i32(a,uint32(b)+292)
fE=int32(*_u8(a,uint32(aq)+4))
if fE&64==0{goto bT
}
cJ=g
l=cB
cK=aq
goto bP
bN:base.MemoryCopy(m,cI,cH+20,O)
goto bO
bQ:if cL==0{goto bU
}
cN=c
bV: *_i32(a,uint32(a6-4))=cN
d=N
goto O
bU:P= *_i32(a,uint32(c)+16)
Q=Fn11413(m,(P+28)&-8)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
*_i32(a,uint32(Q)+16)=P
*_i64(a,uint32(Q)+8)=0
*_i64(a,uint32(Q))=644245094401
cM=Q+20
if P!=0{goto bW
}
bX:fQ=0
*_u8(a,uint32(P+cM))=uint8(fQ)
cN=Q
goto bV
bW:base.MemoryCopy(m,cM,c+20,P)
goto bX
bR:fR= *_i32(a,uint32(c))
*_i32(a,uint32(c))=fR+1
goto bS
bf:fT= *_i32(a,uint32(ar))
*_i32(a,uint32(ar))=fT+1
fU= *_i32(a,uint32(l1))
cP=fU
goto bg
bB: *_i32(a,uint32(b)+32)=do
Fn10898(m,0,2,8624118,b+32)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
goto g
bY:dq= *_i32(a,uint32(d))
*_i32(a,uint32(dq)+44)=f
if l2==0{goto Z
}
ha= *_i32(a,uint32(d)+4)
hb= *(*int32)(unsafe.Add(a,_consts[2]))
hc=m.G0
W=hc-16
m.G0=W
X=Fn38022(m,24)
a=m.M
*_i32(a,uint32(X)+20)=dq
*_i32(a,uint32(X)+16)=hb
*_i64(a,uint32(X)+8)= -1
*_i64(a,uint32(X))=657129996289
*_i32(a,uint32(W)+8)=265
*_i32(a,uint32(W))=X
hd=Fn13286(m,28089568,ha,W)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
hf= *_i32(a,uint32(hd))
m.G0=W+16
if hf!=0{goto Z
}
dr=0
Fn10898(m,dr,2,8986988,dr)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
hh=int32(*_u8(a,uint32(c)+4))
if hh&64!=0{goto aa
}
hi= *_i32(a,uint32(c))
ds=hi-1
*_i32(a,uint32(c))=ds
if ds!=0{goto aa
}
Fn11415(m,c)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
aa:dt= *_i32(a,uint32(d))
hk= *_i32(a,uint32(dt)+40)
du=hk&32
if du==0{goto bZ
}
b0: *_i32(a,uint32(d))=0
dv= *_i32(a,uint32(d)+4)
if dv!=0{goto b1
}
b2:Fn13803(m,l1)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
R:gN=int32(*_u8(a,uint32(f)+4))
if gN&16==0{goto t
}
bm=0
ax= *_i32(a,uint32(d))
bn= *_i32(a,uint32(ax)+48)
if base.B2i32(h==bm)|base.B2i32(bn==bm)==bm{goto b3
}
gO= *_i32(a,uint32(ax)+4)
di=0
V=Fn11241(m,gO+20,q,at|24,di,di)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
bo= *_i32(a,uint32(d))
*_i32(a,uint32(bo)+12)=V
if l2!=0{ay=V
bp=bo
goto ab
}
if V==0{ay=V
bp=bo
goto ab
}
Fn1267(m,V)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
dj= *_i32(a,uint32(d))
gR= *_i32(a,uint32(dj)+12)
ay=gR
bp=dj
ab:if ay==0{goto g
}
dk=ay
dl=bp
b4:gS=int32(*_u8(a,uint32(f)+4))
if gS&208==0{goto t
}
dm=1
gT=Fn11115(m,dk,dm,dl+16,dm)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
if gT!=0{goto b5
}
if L==0{goto t
}
gW= *_i32(a,uint32(d))
gX= *_i32(a,uint32(gW)+16)
gY=Fn14043(m,gX,3,0)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
g0= *_i32(a,uint32(d))
g1= *_i32(a,uint32(g0)+16)
*_i32(a,uint32(b)+64)=gY& -2
g2=Fn14043(m,g1,4,b- -64)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
t:g4= *_i32(a,uint32(d))
g5= *_i32(a,uint32(f)+8)
g6=m.T0[g5].(func(*base.Module,int32,int32)int32)(m,g4,b+300)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
if g6!= -1{goto bY
}
goto j
b6:cY=9525825
cZ= *_i32(a,uint32(a8)+52)
if cZ&3!=0{goto b7
}
c0=0
b8:if c0!=0{bl=cY
goto V
}
if cZ&2==0{goto h
}
if v&3!=0{bl=cY
goto V
}
goto h
P:goto b6
bj:be=1
cV=cS-be
if cV!=0{bc=bc+be
bd=bd+be
cS=cV
goto bi
}
bf=bb
goto Q
b7:c0=v&2
goto b8
bk:at=2048
goto bl
bm:f1= *_i32(a,uint32(b)+292)
*_i32(a,uint32(b)+296)=f1+20
f2= *_i32(a,uint32(d))
f3= *_i32(a,uint32(f2)+48)
c4=f3
c5=p
goto bp
bn:c3=R
goto bo
bs: *_i32(a,uint32(b)+300)=8854629
goto f
bq:Fn1267(m,bh)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
goto br
ac:gv=Fn11462(m,(bj+28)&-8)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
T=bj
dd=22
de=dc
s=gv
goto bv
bt:Fn11415(m,S)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
aw= *_i32(a,uint32(b)+248)
gt=int32(*_u8(a,uint32(aw)+4))
if gt&64!=0{bk=aw
goto U
}
gu= *_i32(a,uint32(aw)+16)
dc=aw+20
bj=gu
goto ac
T:av= *_i32(a,uint32(b)+248)
if l2==0{goto b9
}
ca:c9=av+20
da= *_i32(a,uint32(av)+16)
if l2==0{dc=c9
bj=da
goto ac
}
bi=da
db=c9
goto bu
b9:gp= *_i32(a,uint32(av)+4)
if gp&64!=0{bk=av
goto U
}
goto ca
bw:base.MemoryCopy(m,df,de,T)
goto bx
by:gC= *_i32(a,uint32(b)+296)
Fn11415(m,gC)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
goto bz
bA: *_i32(a,uint32(b)+300)=8854597
goto j
b3: *_i32(a,uint32(ax)+12)=bn
dk=bn
dl=ax
goto b4
b5:dn=0
Fn10898(m,dn,2,8781974,dn)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
goto g
Z:hs= *_i32(a,uint32(d)+4)
ht=Fn13285(m,27971168,hs,l1)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
hv=int32(*_u8(a,uint32(c)+4))
if hv&64!=0{goto b
}
hw= *_i32(a,uint32(c))
dx=hw-1
*_i32(a,uint32(c))=dx
if dx!=0{goto b
}
Fn11415(m,c)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
goto b
bZ:Fn1264(m,dt)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
goto b0
b1:hm=Fn13309(m,27971168,dv)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
Y= *_i32(a,uint32(d)+4)
ho=int32(*_u8(a,uint32(Y)+4))
if ho&64!=0{goto u
}
hp= *_i32(a,uint32(Y))
dw=hp-1
*_i32(a,uint32(Y))=dw
if dw!=0{goto u
}
if du!=0{goto cb
}
Fn11415(m,Y)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
u: *_i32(a,uint32(d)+4)=0
goto b2
cb:Fn38023(m,Y)
a=m.M
goto u
bC:Fn38023(m,Z)
a=m.M
goto s
}
func Fn2871(m*base.Module,l0 int32,l1 int32){a:=m.M
var dk,o,e,f,g,h,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3 int32
var b4,b5,b6,b7,b8,b9,u,bc,U,bd,V,be,W,bf,X,bg int32
var Y,bh,E,bi,F,bj,Z,bk,bl,bm,aa,bn,ab,bo,bp,bq int32
var br,bs,bt,bu,bv,bw,bx,by,ca,bz,cb,cc,ac,p,q,ad int32
var n,r,ae,d,af,G,ag,ah,i,dl,cd,dm,j,b,dn,k int32
var do,l,dp,ce,v,ai,aj,dq,dr,ds,dt,cf,ak,al,du,dv int32
var dw,dx,cg,am,an,dy,dz,dA,dB,ch,ao,ap,aq,ar,as,at int32
var dC,dD,dE,dF,ci,au,av,dG,dH,dI,dJ,cj,aw,ax,dK,dL int32
var dM,dN,ck,ay,az,dO,dP,dQ,dR,cl,aA,dS,dT,dU,dV,cm int32
var aB,dW,dX,dY,dZ,cn,aC,d0,d1,d2,d3,co,aD,d4,d5,d6 int32
var d7,cp,aE,d8,d9,ea,eb,cq,aF,ec,ed,ee,ef,cr,aG,eg int32
var eh,ei,ej,cs,aH,ek,el,em,en,ct,aI,eo,ep,eq,er,cu int32
var aJ,es,et,eu,ev,cv,aK,ew,ex,ey,ez,cw,aL,eA,eB,eC int32
var eD,cx,aM,eE,eF,eG,eH,cy,aN,eI,eJ,eK,eL,cz,aO,eM int32
var eN,eO,eP,cA,aP,eQ,eR,eS,eT,cB,aQ,eU,eV,eW,eX,cC int32
var aR,eY,eZ,e0,e1,cD,aS,e2,e3,e4,e5,cE,aT,e6,e7,e8 int32
var e9,cF,aU,fa,fb,fc,fd,cG,aV,fe,ff,fg,fh,cH,aW,fi int32
var fj,fk,fl,cI,aX,fm,fn,fo,fp,cJ,cK,cL,cM,cN,cO,cP int32
var cQ,cR,cS,cT,cU,cV,cW,s,c,aY,w,H,cX,x,bA,bB int32
var cY,bC,bD,bE,bF,y,bG,bH,cZ,aZ,a0,bI,t,c0,c1,a1 int32
var bJ,a2,c2,bK,c3,a3,c4,I,z,a4,bL,a5,bM,bN,c5,c6 int32
var bO,bP,c7,a6,c8,bQ,bR,J,c9,a7,da,db,dc,dd,K,de int32
var df,A,a8,B,dg,dh,bS,a9,di,L,bT,N,O,ba,P,C int32
var Q,R,bb,S,T,D,dj int32
dk=m.G0
o=dk-32
e= *_i32(a,uint32(l0)+108)
f=e+3072
g=e+2048
h=e+1024
bU= *_i32(a,uint32(l0)+28)
bV= *_i32(a,uint32(l0)+24)
bW= *_i32(a,uint32(l0)+20)
bX= *_i32(a,uint32(l0)+16)
bY= *_i32(a,uint32(l0)+12)
bZ= *_i32(a,uint32(l0)+8)
b0= *_i32(a,uint32(l0)+4)
b1= *_i32(a,uint32(l1))
b2= *_i32(a,uint32(l1)+4)
b3= *_i32(a,uint32(l1)+8)
b4= *_i32(a,uint32(l1)+12)
b5= *_i32(a,uint32(l1)+16)
b6= *_i32(a,uint32(l1)+20)
b7= *_i32(a,uint32(l1)+24)
b8= *_i32(a,uint32(l1)+28)
b9= *_i32(a,uint32(l0))
bc=0
bd=bX
be=b3
bf=b4
bg=b5
bh=b6
bi=bY
bj=bZ
bk=bU
bm=b0
bn=bV
bo=bW
bq=b1
bs=b9
bu=b2
bw=b7
by=b8
bz= -2
u=bc
U=bd
V=be
W=bf
X=bg
Y=bh
E=bi
F=bj
Z=bk
bl=bm
aa=bn
ab=bo
bp=bq
br=bs
bt=bu
bv=bw
bx=by
ca=bz
a:cb=l0+u
cc= *_i32(a,uint32(cb))
ac=U^X
p=16
q=16711680
ad=V^F
n=8
r=65280
ae=bp^br
d=255
af=aa^bv
G=24
ag=ac<<(uint(p)%32)&q|(ad<<(uint(n)%32)&r|ae&d)|af<<(uint(G)%32)
ah=cc+ag
i=2
dl= *_i32(a,uint32(e+ah&d<<(uint(i)%32)))
cd=4
dm= *_i32(a,uint32(cb+cd))
j=6
b=1020
dn= *_i32(a,uint32(h+int32(uint32(ah)>>(uint(j)%32))&b))
k=14
do= *_i32(a,uint32(g+int32(uint32(ah)>>(uint(k)%32))&b))
l=22
dp= *_i32(a,uint32(f+int32(uint32(ah)>>(uint(l)%32))&b))
ce=dl^dm^dn^do^dp
v= -16777216
ai=af<<(uint(p)%32)&v|(ac<<(uint(n)%32)&q|(ad&r|int32(uint32(ae)>>(uint(n)%32))&d))
aj=ce+ai
dq= *_i32(a,uint32(e+aj&d<<(uint(i)%32)))
dr= *_i32(a,uint32(h+int32(uint32(aj)>>(uint(j)%32))&b))
ds= *_i32(a,uint32(g+int32(uint32(aj)>>(uint(k)%32))&b))
dt= *_i32(a,uint32(f+int32(uint32(aj)>>(uint(l)%32))&b))
cf=dq^dr^ds^dt^cc
ak=af<<(uint(n)%32)&v|(ac&q|(int32(uint32(ad)>>(uint(n)%32))&r|int32(uint32(ae)>>(uint(p)%32))&d))
al=cf+ak
du= *_i32(a,uint32(e+al&d<<(uint(i)%32)))
dv= *_i32(a,uint32(h+int32(uint32(al)>>(uint(j)%32))&b))
dw= *_i32(a,uint32(g+int32(uint32(al)>>(uint(k)%32))&b))
dx= *_i32(a,uint32(f+int32(uint32(al)>>(uint(l)%32))&b))
cg=du^dv^dw^dx^ce
am=af&v|(int32(uint32(ac)>>(uint(n)%32))&q|(int32(uint32(ad)>>(uint(p)%32))&r|int32(uint32(ae)>>(uint(G)%32))))
an=cg+am
dy= *_i32(a,uint32(e+an&d<<(uint(i)%32)))
dz= *_i32(a,uint32(h+int32(uint32(an)>>(uint(j)%32))&b))
dA= *_i32(a,uint32(g+int32(uint32(an)>>(uint(k)%32))&b))
dB= *_i32(a,uint32(f+int32(uint32(an)>>(uint(l)%32))&b))
ch=dy^dz^dA^dB^cf
ao=Y^ab
ap=W^E
aq=bl^bt
ar=Z^bx
as=ao<<(uint(p)%32)&q|(ap<<(uint(n)%32)&r|aq&d)|ar<<(uint(G)%32)
at=ch+as
dC= *_i32(a,uint32(e+at&d<<(uint(i)%32)))
dD= *_i32(a,uint32(h+int32(uint32(at)>>(uint(j)%32))&b))
dE= *_i32(a,uint32(g+int32(uint32(at)>>(uint(k)%32))&b))
dF= *_i32(a,uint32(f+int32(uint32(at)>>(uint(l)%32))&b))
ci=dC^dD^dE^dF^cg
au=ar<<(uint(p)%32)&v|(ao<<(uint(n)%32)&q|(ap&r|int32(uint32(aq)>>(uint(n)%32))&d))
av=ci+au
dG= *_i32(a,uint32(e+av&d<<(uint(i)%32)))
dH= *_i32(a,uint32(h+int32(uint32(av)>>(uint(j)%32))&b))
dI= *_i32(a,uint32(g+int32(uint32(av)>>(uint(k)%32))&b))
dJ= *_i32(a,uint32(f+int32(uint32(av)>>(uint(l)%32))&b))
cj=dG^dH^dI^dJ^ch
aw=ar<<(uint(n)%32)&v|(ao&q|(int32(uint32(ap)>>(uint(n)%32))&r|int32(uint32(aq)>>(uint(p)%32))&d))
ax=cj+aw
dK= *_i32(a,uint32(e+ax&d<<(uint(i)%32)))
dL= *_i32(a,uint32(h+int32(uint32(ax)>>(uint(j)%32))&b))
dM= *_i32(a,uint32(g+int32(uint32(ax)>>(uint(k)%32))&b))
dN= *_i32(a,uint32(f+int32(uint32(ax)>>(uint(l)%32))&b))
ck=dK^dL^dM^dN^ci
ay=ar&v|(int32(uint32(ao)>>(uint(n)%32))&q|(int32(uint32(ap)>>(uint(p)%32))&r|int32(uint32(aq)>>(uint(G)%32))))
az=ck+ay
dO= *_i32(a,uint32(e+az&d<<(uint(i)%32)))
dP= *_i32(a,uint32(h+int32(uint32(az)>>(uint(j)%32))&b))
dQ= *_i32(a,uint32(g+int32(uint32(az)>>(uint(k)%32))&b))
dR= *_i32(a,uint32(f+int32(uint32(az)>>(uint(l)%32))&b))
cl=dO^dP^dQ^dR^cj
aA=cl+ag
dS= *_i32(a,uint32(e+aA&d<<(uint(i)%32)))
dT= *_i32(a,uint32(h+int32(uint32(aA)>>(uint(j)%32))&b))
dU= *_i32(a,uint32(g+int32(uint32(aA)>>(uint(k)%32))&b))
dV= *_i32(a,uint32(f+int32(uint32(aA)>>(uint(l)%32))&b))
cm=dS^dT^dU^dV^ck
aB=cm+ai
dW= *_i32(a,uint32(e+aB&d<<(uint(i)%32)))
dX= *_i32(a,uint32(h+int32(uint32(aB)>>(uint(j)%32))&b))
dY= *_i32(a,uint32(g+int32(uint32(aB)>>(uint(k)%32))&b))
dZ= *_i32(a,uint32(f+int32(uint32(aB)>>(uint(l)%32))&b))
cn=dW^dX^dY^dZ^cl
aC=cn+ak
d0= *_i32(a,uint32(e+aC&d<<(uint(i)%32)))
d1= *_i32(a,uint32(h+int32(uint32(aC)>>(uint(j)%32))&b))
d2= *_i32(a,uint32(g+int32(uint32(aC)>>(uint(k)%32))&b))
d3= *_i32(a,uint32(f+int32(uint32(aC)>>(uint(l)%32))&b))
co=d0^d1^d2^d3^cm
aD=co+am
d4= *_i32(a,uint32(e+aD&d<<(uint(i)%32)))
d5= *_i32(a,uint32(h+int32(uint32(aD)>>(uint(j)%32))&b))
d6= *_i32(a,uint32(g+int32(uint32(aD)>>(uint(k)%32))&b))
d7= *_i32(a,uint32(f+int32(uint32(aD)>>(uint(l)%32))&b))
cp=d4^d5^d6^d7^cn
aE=cp+as
d8= *_i32(a,uint32(e+aE&d<<(uint(i)%32)))
d9= *_i32(a,uint32(h+int32(uint32(aE)>>(uint(j)%32))&b))
ea= *_i32(a,uint32(g+int32(uint32(aE)>>(uint(k)%32))&b))
eb= *_i32(a,uint32(f+int32(uint32(aE)>>(uint(l)%32))&b))
cq=d8^d9^ea^eb^co
aF=cq+au
ec= *_i32(a,uint32(e+aF&d<<(uint(i)%32)))
ed= *_i32(a,uint32(h+int32(uint32(aF)>>(uint(j)%32))&b))
ee= *_i32(a,uint32(g+int32(uint32(aF)>>(uint(k)%32))&b))
ef= *_i32(a,uint32(f+int32(uint32(aF)>>(uint(l)%32))&b))
cr=ec^ed^ee^ef^cp
aG=cr+aw
eg= *_i32(a,uint32(e+aG&d<<(uint(i)%32)))
eh= *_i32(a,uint32(h+int32(uint32(aG)>>(uint(j)%32))&b))
ei= *_i32(a,uint32(g+int32(uint32(aG)>>(uint(k)%32))&b))
ej= *_i32(a,uint32(f+int32(uint32(aG)>>(uint(l)%32))&b))
cs=eg^eh^ei^ej^cq
aH=cs+ay
ek= *_i32(a,uint32(e+aH&d<<(uint(i)%32)))
el= *_i32(a,uint32(h+int32(uint32(aH)>>(uint(j)%32))&b))
em= *_i32(a,uint32(g+int32(uint32(aH)>>(uint(k)%32))&b))
en= *_i32(a,uint32(f+int32(uint32(aH)>>(uint(l)%32))&b))
ct=ek^el^em^en^cr
aI=ct+ag
eo= *_i32(a,uint32(e+aI&d<<(uint(i)%32)))
ep= *_i32(a,uint32(h+int32(uint32(aI)>>(uint(j)%32))&b))
eq= *_i32(a,uint32(g+int32(uint32(aI)>>(uint(k)%32))&b))
er= *_i32(a,uint32(f+int32(uint32(aI)>>(uint(l)%32))&b))
cu=eo^ep^eq^er^cs
aJ=cu+ai
es= *_i32(a,uint32(e+aJ&d<<(uint(i)%32)))
et= *_i32(a,uint32(h+int32(uint32(aJ)>>(uint(j)%32))&b))
eu= *_i32(a,uint32(g+int32(uint32(aJ)>>(uint(k)%32))&b))
ev= *_i32(a,uint32(f+int32(uint32(aJ)>>(uint(l)%32))&b))
cv=es^et^eu^ev^ct
aK=cv+ak
ew= *_i32(a,uint32(e+aK&d<<(uint(i)%32)))
ex= *_i32(a,uint32(h+int32(uint32(aK)>>(uint(j)%32))&b))
ey= *_i32(a,uint32(g+int32(uint32(aK)>>(uint(k)%32))&b))
ez= *_i32(a,uint32(f+int32(uint32(aK)>>(uint(l)%32))&b))
cw=ew^ex^ey^ez^cu
aL=cw+am
eA= *_i32(a,uint32(e+aL&d<<(uint(i)%32)))
eB= *_i32(a,uint32(h+int32(uint32(aL)>>(uint(j)%32))&b))
eC= *_i32(a,uint32(g+int32(uint32(aL)>>(uint(k)%32))&b))
eD= *_i32(a,uint32(f+int32(uint32(aL)>>(uint(l)%32))&b))
cx=eA^eB^eC^eD^cv
aM=cx+as
eE= *_i32(a,uint32(e+aM&d<<(uint(i)%32)))
eF= *_i32(a,uint32(h+int32(uint32(aM)>>(uint(j)%32))&b))
eG= *_i32(a,uint32(g+int32(uint32(aM)>>(uint(k)%32))&b))
eH= *_i32(a,uint32(f+int32(uint32(aM)>>(uint(l)%32))&b))
cy=eE^eF^eG^eH^cw
aN=cy+au
eI= *_i32(a,uint32(e+aN&d<<(uint(i)%32)))
eJ= *_i32(a,uint32(h+int32(uint32(aN)>>(uint(j)%32))&b))
eK= *_i32(a,uint32(g+int32(uint32(aN)>>(uint(k)%32))&b))
eL= *_i32(a,uint32(f+int32(uint32(aN)>>(uint(l)%32))&b))
cz=eI^eJ^eK^eL^cx
aO=cz+aw
eM= *_i32(a,uint32(e+aO&d<<(uint(i)%32)))
eN= *_i32(a,uint32(h+int32(uint32(aO)>>(uint(j)%32))&b))
eO= *_i32(a,uint32(g+int32(uint32(aO)>>(uint(k)%32))&b))
eP= *_i32(a,uint32(f+int32(uint32(aO)>>(uint(l)%32))&b))
cA=eM^eN^eO^eP^cy
aP=cA+ay
eQ= *_i32(a,uint32(e+aP&d<<(uint(i)%32)))
eR= *_i32(a,uint32(h+int32(uint32(aP)>>(uint(j)%32))&b))
eS= *_i32(a,uint32(g+int32(uint32(aP)>>(uint(k)%32))&b))
eT= *_i32(a,uint32(f+int32(uint32(aP)>>(uint(l)%32))&b))
cB=eQ^eR^eS^eT^cz
aQ=cB+ay
eU= *_i32(a,uint32(e+aQ&d<<(uint(i)%32)))
eV= *_i32(a,uint32(h+int32(uint32(aQ)>>(uint(j)%32))&b))
eW= *_i32(a,uint32(g+int32(uint32(aQ)>>(uint(k)%32))&b))
eX= *_i32(a,uint32(f+int32(uint32(aQ)>>(uint(l)%32))&b))
cC=eU^eV^eW^eX^cA
aR=cC+aw
eY= *_i32(a,uint32(e+aR&d<<(uint(i)%32)))
eZ= *_i32(a,uint32(h+int32(uint32(aR)>>(uint(j)%32))&b))
e0= *_i32(a,uint32(g+int32(uint32(aR)>>(uint(k)%32))&b))
e1= *_i32(a,uint32(f+int32(uint32(aR)>>(uint(l)%32))&b))
cD=eY^eZ^e0^e1^cB
aS=cD+au
e2= *_i32(a,uint32(e+aS&d<<(uint(i)%32)))
e3= *_i32(a,uint32(h+int32(uint32(aS)>>(uint(j)%32))&b))
e4= *_i32(a,uint32(g+int32(uint32(aS)>>(uint(k)%32))&b))
e5= *_i32(a,uint32(f+int32(uint32(aS)>>(uint(l)%32))&b))
cE=e2^e3^e4^e5^cC
aT=cE+as
e6= *_i32(a,uint32(e+aT&d<<(uint(i)%32)))
e7= *_i32(a,uint32(h+int32(uint32(aT)>>(uint(j)%32))&b))
e8= *_i32(a,uint32(g+int32(uint32(aT)>>(uint(k)%32))&b))
e9= *_i32(a,uint32(f+int32(uint32(aT)>>(uint(l)%32))&b))
cF=e6^e7^e8^e9^cD
aU=cF+am
fa= *_i32(a,uint32(e+aU&d<<(uint(i)%32)))
fb= *_i32(a,uint32(h+int32(uint32(aU)>>(uint(j)%32))&b))
fc= *_i32(a,uint32(g+int32(uint32(aU)>>(uint(k)%32))&b))
fd= *_i32(a,uint32(f+int32(uint32(aU)>>(uint(l)%32))&b))
cG=fa^fb^fc^fd^cE
aV=cG+ak
fe= *_i32(a,uint32(e+aV&d<<(uint(i)%32)))
ff= *_i32(a,uint32(h+int32(uint32(aV)>>(uint(j)%32))&b))
fg= *_i32(a,uint32(g+int32(uint32(aV)>>(uint(k)%32))&b))
fh= *_i32(a,uint32(f+int32(uint32(aV)>>(uint(l)%32))&b))
cH=fe^ff^fg^fh^cF
aW=cH+ai
fi= *_i32(a,uint32(e+aW&d<<(uint(i)%32)))
fj= *_i32(a,uint32(h+int32(uint32(aW)>>(uint(j)%32))&b))
fk= *_i32(a,uint32(g+int32(uint32(aW)>>(uint(k)%32))&b))
fl= *_i32(a,uint32(f+int32(uint32(aW)>>(uint(l)%32))&b))
cI=fi^fj^fk^fl^cG
aX=cI+ag
fm= *_i32(a,uint32(f+int32(uint32(aX)>>(uint(l)%32))&b))
fn= *_i32(a,uint32(g+int32(uint32(aX)>>(uint(k)%32))&b))
fo= *_i32(a,uint32(h+int32(uint32(aX)>>(uint(j)%32))&b))
fp= *_i32(a,uint32(e+aX&d<<(uint(i)%32)))
cJ=u+o
*_i32(a,uint32(cJ))=cI
*_i32(a,uint32(cJ+cd))=fm^(fn^(fp^fo))^cH
if u==G{goto b
}
cK=E^bl
cL=F^br
if u!=8{goto c
}
cM= -16711936
cN=16711935
cO=aa^16776960
cP=ab^cN
cQ=U^cN
cR=E^cM
cS=cL^255
cT=Z^ -16776961
cU=F^cM
cV=cK^ -16711681
d:cW=ca+2
if uint32(cW)<6{bc=u+8
bd=cO
be=bv
bf=bx
bg=V^bp
bh=W^bt
bi=cP
bj=cQ
bk=cV
bm=cR
bn=cS
bo=cT
bq=X
bs=cU
bu=Y
bw=V^X
by=W^Y
bz=cW
u=bc
U=bd
V=be
W=bf
X=bg
Y=bh
E=bi
F=bj
Z=bk
bl=bm
aa=bn
ab=bo
bp=bq
br=bs
bt=bu
bv=bw
bx=by
ca=bz
goto a
}
b:s= *_i32(a,uint32(o)+28)
c=16
aY=int32(uint32(s)>>(uint(c)%32))
w= *_i32(a,uint32(o)+24)
H= *_i32(a,uint32(o)+4)
cX=int32(uint32(H)>>(uint(c)%32))
x= *_i32(a,uint32(o))
bA=x<<(uint(c)%32)
bB=cX|bA
cY=w^(bB^b3)
bC=int32(uint32(x)>>(uint(c)%32))
bD=(aY^(cY^bC^x^H))<<(uint(c)%32)^b0
bE=s^b2
bF=bD^int32(uint32(bE)>>(uint(c)%32))
y=65535
bG=w^b1
bH=int32(uint32(bG)>>(uint(c)%32))^b9
cZ=bE<<(uint(c)%32)
aZ=bH^cZ
a0=int32(uint32(aZ)>>(uint(c)%32))
bI=bH<<(uint(c)%32)
t= -65536
c0=aZ&t
c1=a0|bI^c0
a1=int32(uint32(w)>>(uint(c)%32))
bJ= *_i32(a,uint32(o)+8)
a2=bJ<<(uint(c)%32)
c2=H<<(uint(c)%32)
bK=H&y
c3=a2^(c2^(bK^(b4^x&y^bB^w)))
a3=int32(uint32(bJ)>>(uint(c)%32))
c4=(a1^(c3^a3)^aY^s)<<(uint(c)%32)^bZ
I=w<<(uint(c)%32)
z=c4^int32(uint32(I^(cY^a2)^s)>>(uint(c)%32))
a4=int32(uint32(c4)>>(uint(c)%32))
bL= *_i32(a,uint32(o)+12)
a5=bL<<(uint(c)%32)
bM=x&t
bN=int32(uint32(bL)>>(uint(c)%32))
c5=a5^(bM^(s&t^b6^bA^bC)^bK^bJ^a3)^bN
c6=aY^a1
bO= *_i32(a,uint32(o)+16)
bP=int32(uint32(bO)>>(uint(c)%32))
c7=(c5^(c6^bP))<<(uint(c)%32)^bX
a6=int32(uint32(c7)>>(uint(c)%32))
c8= *_i32(a,uint32(o)+20)
bQ=c8<<(uint(c)%32)
bR=bO<<(uint(c)%32)
J=s<<(uint(c)%32)
c9=int32(uint32(bQ^(I^(c5^bR)^J))>>(uint(c)%32))^bW
a7=c9<<(uint(c)%32)
da=int32(uint32(c8)>>(uint(c)%32))
db=b8^(bM|s&y)^a1^bA^bK^c2^a3^a5^bO^bP^bQ^da
dc=(db^aY)<<(uint(c)%32)^bV
dd=w^b7^x^cX^a2^bL^bN
K=dc^int32(uint32(I^(dd^bR^bQ)^J)>>(uint(c)%32))
de=bB^H&t^b5^bM^bC^a2^a3
df=(de^(s^c6^bN))<<(uint(c)%32)^bY
A=df^int32(uint32(I^(a5^c3)^J)>>(uint(c)%32))
a8=A<<(uint(c)%32)
B=K<<(uint(c)%32)
dg=(dd^bP^da^a1)<<(uint(c)%32)
dh=J^db
bS=bG&t^bG<<(uint(c)%32)|int32(uint32(dh)>>(uint(c)%32))^bU
a9=dg^(cZ^(dh^bE)&t)^bS
di=a9&t
L=int32(uint32(a9)>>(uint(c)%32))
*_i32(a,uint32(l0)+4)=bF&y^c1^z^a4^a6^a7^K^a8^B^di^L
bT=bS&y
N=c7^int32(uint32(I^(a5^de)^J^bR)>>(uint(c)%32))
O=int32(uint32(bD)>>(uint(c)%32))
ba=bD&t
P=z<<(uint(c)%32)
*_i32(a,uint32(l0)+12)=bT^(N^(O^(ba^c1)^a4^z^a6)^a7^P^a8^B)^L
C=bS<<(uint(c)%32)
Q=N<<(uint(c)%32)
R=int32(uint32(df)>>(uint(c)%32))
bb=bF<<(uint(c)%32)
S=dg^c9
T=int32(uint32(S)>>(uint(c)%32))
D=int32(uint32(dc)>>(uint(c)%32))
*_i32(a,uint32(l0)+8)=C^(Q^(R^(bb^(O^(bH&y|bI)^ba)^P)^A)^T^K^D^bT)^L
*_i32(a,uint32(l0)+16)=a0|bb^bF^a4^z^S^R^A^Q^T^D^a8^B^C
dj=bI^c0
*_i32(a,uint32(l0))=O^(dj|a0)^ba^S^P^R^Q^T^D^C^bT^L
*_i32(a,uint32(l0)+28)=aZ^a0^O^bb^N^S^P^R^A^Q^T^D^B^C^a9
*_i32(a,uint32(l0)+24)=z^aZ^a4^N^a6^a7^S^A^T^D^K^a8^B^C^a9
*_i32(a,uint32(l0)+20)=bb^dj|O^ba^z^a6^N^a7^P^R^A^Q^D^K^B^C^L^di
return
c:cO=aa
cP=ab
cQ=U
cR=E
cS=cL
cT=Z
cU=F
cV=cK
goto d
}
func Fn3634(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var G,en,b,H,bD,I,eo,J,ep,eq,bE,er,bF,bG,bH,es int32
var et,eu,K,ev,ew,bI,ex,L,ey,N,ez,eA,bJ,O,eB,P int32
var B,Q,bK,R,eC,S,eD,eE,bL,eF,bM,bN,bO,eG,eH,eI int32
var eJ,h,bP,bQ,eK,bR,bS,eL,bT,eM,d,T,bU,U,eN,V int32
var eO,eP,bV,eQ,bW,bX,bY,eR,W,X,bZ,eS,Y,Z,b0,eT int32
var eU,b1,aa,ab,eV,ac,eW,ad,b2,eX,eY,eZ,b3,ae,u,e0 int32
var e1,b4,b5,e,i,v,b6,e2,b7,b8,j,C,f,b9,ca,e3 int32
var cb,af,cc,cd,e4,ce,ag,w,ah,cf,ai,e5,aj,e6,e7,cg int32
var e8,ch,ak,ci,cj,x,g,e9,fa,al,ck,am,fb,an,fc,fd int32
var cl,fe,cm,cn,co,ff,fg,k,cp,l,fh,c,cq,ao,fi,ap int32
var fj,fk,cr,fl,cs,ct,cu,cv,fm,fn,fo,cw,aq,fp,ar,fq int32
var fr,cx,fs,cy,cz,cA,cB,ft,fu,fv,as,fw,fx,fy,cC,fz int32
var cD,cE,fA,D,at,cF,au,fB,av,fC,fD,cG,fE,cH,cI,cJ int32
var fF,cK,cL,cM,aw,cN,ax,fG,ay,fH,fI,cO,fJ,az,cP,cQ int32
var y,fK,aA,fL,fM,fN,fO,n,aB,cR,aC,fP,aD,fQ,fR,cS int32
var fS,aE,cT,cU,z,fT,aF,fU,fV,fW,fX,cV,aG,o,cW,aH int32
var fY,aI,fZ,f0,cX,f1,cY,cZ,c0,c1,f2,f3,f4,c2,aJ,f5 int32
var aK,f6,f7,c3,f8,c4,c5,c6,f9,ga,aL,c7,aM,gb,aN,gc int32
var gd,c8,ge,c9,da,db,gf,gg,p,gh,aO,gi,aP,gj,gk,gl int32
var dc,aQ,gm,gn,dd,aR,gp,aS,gq,gr,de,gs,df,dg,dh,gt int32
var gu,aT,di,aU,gv,aV,gw,gx,dj,gy,dk,dl,dm,gz,gA,aW int32
var dn,aX,gB,aY,gC,gD,do,gE,dp,dq,dr,gF,gG,aZ,ds,a0 int32
var gH,a1,gI,gJ,dt,gK,du,dv,dw,gL,gM,a2,dx,a3,gN,a4 int32
var gO,gP,dy,gQ,dz,dA,dB,gR,gS,a5,dC,a6,gT,a7,gU,gV int32
var dD,gW,dE,dF,dG,gX,gY,q,dH,a8,gZ,a9,g0,g1,dI,g2 int32
var dJ,dK,dL,dM,g3,g4,g5,g6,ba,g7,bb,g8,g9,ha,dN,bc int32
var hb,hc,r,dO,bd,hd,be,he,hf,dP,hg,dQ,dR,dS,dT,hh int32
var hi,hj,hk,bf,hl,bg,hm,hn,ho,dU,bh,hp,hq,s,dV,bi int32
var hr,bj,hs,ht,dW,hu,dX,dY,dZ,d0,hv,hw,hx,hy,bk,hz int32
var bl,hA,hB,hC,d1,bm,hD,hE,t,d2,bn,hF,bo,hG,hH,d3 int32
var hI,d4,d5,d6,d7,hJ,hK,hL,hM,bp,hN,bq,hO,hP,hQ,d8 int32
var br,hR,hS,bs,d9,bt,hT,bu,hU,hV,ea,hW,bv,eb,ec,bw int32
var hX,hY,ed,bx,ee,hZ,by,h0,ef,eg,bz,h1,bA,h2,h3,h4 int32
var eh,bB,h5,h6,A int32
var bC,E,ei,ej,F,ek,el int64
var em float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ep,eD,eI,eO,eX,e6,fc,fj,fq,fx,fC,fH,fQ,fZ,f6,gc
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=gj,gq,gw,gC,gI,gO,gU,g0,g8,he,hm,hs,hA,hG,hO,hU
_=h2
G=0
en=m.G0
b=en-1104
m.G0=b
if l2==G{goto k
}
if l3&32==0{goto e
}
eu=int32(*_i8(a,uint32(l1)))
if 57<eu{goto e
}
K=0
ev=Fn13637(m,l1,l2,b,b+8,K,K,K)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
switch ev-4{case 0:goto l
case 1:goto m
default:}
e:W= *_i32(a,uint32(l0))
if W==0{goto n
}
X= *_i32(a,uint32(W)+16)
bZ=l2+X+2
eS= *_i32(a,uint32(l0)+4)
if uint32(bZ)<uint32(eS){aa=W
ab=X
goto i
}
Y=bZ
Z=X
o:b0= -1
eT=Fn13743(m,l0,Y,1)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
if Y== -1{A=b0
goto c
}
if eT==0{A=b0
goto c
}
b1= *_i32(a,uint32(l0))
if b1!=0{aa=b1
ab=Z
goto i
}
ad=1
b2=Z
p:eX=Fn13743(m,l0,ad,0)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
eZ= *_i32(a,uint32(l0))
b3=eZ
ae=ad
u=b2
q:e0=34
*_u8(a,uint32(b3+ae+19))=uint8(e0)
e1= *_i32(a,uint32(l0))
*_i32(a,uint32(e1)+16)=ae
*_i32(a,uint32(b)+16)=0
b4=l3&256
b5=l3&1
e=l1
i=l2
v=G
r:if i&1!=0{goto s
}
j=v
C=i
t:if i!=1{goto u
}
w=j
v:ah= *_i32(a,uint32(l0))
if ah!=0{goto w
}
aj=w
x:e6=Fn13743(m,l0,aj,0)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
cg= *_i32(a,uint32(l0))
e8= *_i32(a,uint32(cg)+16)
ch=cg
ak=aj
ci=e8
y:if w!=0{goto z
}
A:cj= *_i32(a,uint32(l0))
*_i32(a,uint32(cj)+16)=ak
ef=cj
eg=ak
B:bz=eg+1
h1= *_i32(a,uint32(l0)+4)
if uint32(bz)<uint32(h1){eh=ef
bB=bz
goto C
}
bA=bz
D:h2=Fn13743(m,l0,bA,0)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
h4= *_i32(a,uint32(l0))
eh=h4
bB=bA
C:h5=34
*_u8(a,uint32(eh+bB+19))=uint8(h5)
h6= *_i32(a,uint32(l0))
*_i32(a,uint32(h6)+16)=bB
f:A=0
c:m.G0=b+1104
return A
k:H= *_i32(a,uint32(l0))
if H==0{goto E
}
bD= *_i32(a,uint32(H)+16)
I=bD+2
eo= *_i32(a,uint32(l0)+4)
if uint32(I)<uint32(eo){bF=I
bG=H
bH=bD
goto F
}
J=I
G:ep=Fn13743(m,l0,J,0)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
bE= *_i32(a,uint32(l0))
er= *_i32(a,uint32(bE)+16)
bF=J
bG=bE
bH=er
F:es=8738
*_u16(a,uint32(bG+bH)+20)=uint16(es)
et= *_i32(a,uint32(l0))
*_i32(a,uint32(et)+16)=bF
goto f
E:J=2
goto G
a:return 0
m:em= *_f64(a,uint32(b)+8)
if 18437736874454810623<uint64(base.I64_reinterpret_f64(em)<<1){goto e
}
eH= *(*int32)(unsafe.Add(a,_consts[14]))
eI=Fn13800(m,em,eH,46,101,b+16)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
h=Fn37997(m,b+16)
a=m.M
if l3&1024==0{d=h
goto g
}
bP=46
bQ=Fn37989(m,b+16,bP)
a=m.M
eK=int32(*_u8(a,uint32(bQ)))
if eK==bP{goto H
}
bR=0
I:if bR!=0{d=h
goto g
}
if 1074<uint32(h){d=h
goto g
}
bS=b+16
eL=12334
*_u16(a,uint32(bS+h))=uint16(eL)
bT=h+2
eM=0
*_u8(a,uint32(bT+bS))=uint8(eM)
d=bT
g:T= *_i32(a,uint32(l0))
if T!=0{goto J
}
V=d
K:eO=Fn13743(m,l0,V,0)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
bV= *_i32(a,uint32(l0))
eQ= *_i32(a,uint32(bV)+16)
bW=V
bX=bV
bY=eQ
L:if d!=0{goto M
}
N:eR= *_i32(a,uint32(l0))
*_i32(a,uint32(eR)+16)=bW
goto f
l:bI=b+47
bC= *_i64(a,uint32(b))
if bC<0{goto O
}
eA=0
*_u8(a,uint32(b)+47)=uint8(eA)
bJ=bI
F=bC
P:O=bJ-1
ek=10
el=base.I64_div_u_s(F,ek)
eB=base.I32_wrap_i64(F-el*ek)|48
*_u8(a,uint32(O))=uint8(eB)
if 9<uint64(F){bJ=O
F=el
goto P
}
P=O
Q:B=bI-P
Q= *_i32(a,uint32(l0))
if Q!=0{goto R
}
S=B
S:eD=Fn13743(m,l0,S,0)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
bL= *_i32(a,uint32(l0))
eF= *_i32(a,uint32(bL)+16)
bM=S
bN=bL
bO=eF
T:if B!=0{goto U
}
V:eG= *_i32(a,uint32(l0))
*_i32(a,uint32(eG)+16)=bM
goto f
O:ex=0
*_u8(a,uint32(b)+47)=uint8(ex)
L=b+46
E=0-bC
W:ei=10
ej=base.I64_div_u_s(E,ei)
ey=base.I32_wrap_i64(E-ej*ei)|48
*_u8(a,uint32(L))=uint8(ey)
N=L-1
if 9<uint64(E){L=N
E=ej
goto W
}
ez=45
*_u8(a,uint32(N))=uint8(ez)
P=N
goto Q
R:bK= *_i32(a,uint32(Q)+16)
R=bK+B
eC= *_i32(a,uint32(l0)+4)
if uint32(R)<uint32(eC){bM=R
bN=Q
bO=bK
goto T
}
S=R
goto S
U:base.MemoryCopy(m,bN+bO+20,P,B)
goto V
H:bR=bQ
goto I
J:bU= *_i32(a,uint32(T)+16)
U=bU+d
eN= *_i32(a,uint32(l0)+4)
if uint32(U)<uint32(eN){bW=U
bX=T
bY=bU
goto L
}
V=U
goto K
M:base.MemoryCopy(m,bX+bY+20,b+16,d)
goto N
i:eV= *_i32(a,uint32(aa)+16)
ac=eV+1
eW= *_i32(a,uint32(l0)+4)
if uint32(ac)<uint32(eW){b3=aa
ae=ac
u=ab
goto q
}
ad=ac
b2=ab
goto p
n:Y=l2+2
Z=G
goto o
X:by= *_i32(a,uint32(l0))
if by==0{bA=1
goto D
}
h0= *_i32(a,uint32(by)+16)
ef=by
eg=h0
goto B
h:e9= *(*int32)(unsafe.Add(a,_consts[15]))
if e9!=0{goto Y
}
if g!=0{goto Z
}
k=e
aa:cp=int32(*_i8(a,uint32(k)))
if cp<0{goto ab
}
aG=cp&255
switch aG-8{case 0:goto ac
case 1:goto ad
case 2:goto ae
default:case 4:goto af
case 5:goto ag
case 26:goto ah
case 30:goto ai
case 31:goto aj
case 39:goto ak
case 52:goto al
case 54:goto am
case 84:goto an
}
bs= *_i32(a,uint32(l0))
if bs==0{goto ao
}
d9= *_i32(a,uint32(bs)+16)
bt=d9+6
hT= *_i32(a,uint32(l0)+4)
if uint32(bt)<uint32(hT){bv=bs
eb=bt
ec=d9
goto ap
}
bu=bt
aq:hU=Fn13743(m,l0,bu,0)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
ea= *_i32(a,uint32(l0))
hW= *_i32(a,uint32(ea)+16)
bv=ea
eb=bu
ec=hW
ap: *_i32(a,uint32(bv)+16)=eb
bw=bv+ec
*_i32(a,uint32(bw)+20)=808482140
hX=int32(*_u8(a,uint32(aG&15)+uint32(_consts[16])))
*_u8(a,uint32(bw)+25)=uint8(hX)
hY=int32(*_u8(a,uint32(int32(uint32(aG)>>4))+uint32(_consts[16])))
*_u8(a,uint32(bw)+24)=uint8(hY)
b:ed=1
bx=x-ed
ee=k+ed
ar:if bx!=0{goto as
}
goto X
s:b6=int32(*_u8(a,uint32(e+v)))
e2= *_i32(a,uint32(int32(uint32(b6)>>3)&28)+uint32(_consts[17]))
if int32(uint32(e2)>>(uint(b6)%32))&1==0{b7=1
b8=v+b7
*_i32(a,uint32(b)+16)=b8
j=b8
C=i-b7
goto t
}
x=i
g=v
goto h
at:x=C-f
g=f+j
goto h
au:x=f^ -1+C
g=cc
goto h
u:f=0
av:b9=f+(e+j)
ca=int32(*_u8(a,uint32(b9)))
e3= *_i32(a,uint32(int32(uint32(ca)>>3)&28)+uint32(_consts[17]))
if int32(uint32(e3)>>(uint(ca)%32))&1!=0{goto at
}
cb=f+j
af=1
cc=cb+af
*_i32(a,uint32(b)+16)=cc
cd=int32(*_u8(a,uint32(b9+af)))
e4= *_i32(a,uint32(int32(uint32(cd)>>3)&28)+uint32(_consts[17]))
if int32(uint32(e4)>>(uint(cd)%32))&af!=0{goto au
}
ce=2
*_i32(a,uint32(b)+16)=cb+ce
ag=f+ce
if C!=ag{f=ag
goto av
}
w=ag+j
goto v
w:cf= *_i32(a,uint32(ah)+16)
ai=cf+w
e5= *_i32(a,uint32(l0)+4)
if uint32(ai)<uint32(e5){ch=ah
ak=ai
ci=cf
goto y
}
aj=ai
goto x
z:base.MemoryCopy(m,ch+ci+20,e,w)
goto A
Y:fa= *_i32(a,uint32(l0))
*_i32(a,uint32(fa)+16)=u
A= -1
goto c
Z:al= *_i32(a,uint32(l0))
if al!=0{goto aw
}
an=g
ax:fc=Fn13743(m,l0,an,0)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
cl= *_i32(a,uint32(l0))
fe= *_i32(a,uint32(cl)+16)
cm=an
cn=cl
co=fe
ay:if g!=0{goto az
}
aA:ff= *_i32(a,uint32(l0))
*_i32(a,uint32(ff)+16)=cm
fg= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=0
k=e+fg
goto aa
aw:ck= *_i32(a,uint32(al)+16)
am=ck+g
fb= *_i32(a,uint32(l0)+4)
if uint32(am)<uint32(fb){cm=am
cn=al
co=ck
goto ay
}
an=am
goto ax
az:base.MemoryCopy(m,cn+co+20,e,g)
goto aA
ab:l=Fn8951(m,0,k,x,b+16,b+8)
a=m.M
fh= *_i32(a,uint32(b)+8)
if fh!=0{goto aB
}
if b4!=0{goto aC
}
if uint32(l)<65536{n=l
goto j
}
cK=l+16711680
cL=int32(uint32(cK)>>10)
cM=cL&10239|55296
aw= *_i32(a,uint32(l0))
if aw==0{goto aD
}
cN= *_i32(a,uint32(aw)+16)
ax=cN+6
fG= *_i32(a,uint32(l0)+4)
if uint32(ax)<uint32(fG){az=aw
cP=ax
cQ=cN
goto aE
}
ay=ax
aF:fH=Fn13743(m,l0,ay,0)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
cO= *_i32(a,uint32(l0))
fJ= *_i32(a,uint32(cO)+16)
az=cO
cP=ay
cQ=fJ
aE: *_i32(a,uint32(az)+16)=cP
y=az+cQ
fK=30044
*_u16(a,uint32(y)+20)=uint16(fK)
aA=15
fL=int32(*_u8(a,uint32(cL&aA)+uint32(_consts[16])))
*_u8(a,uint32(y)+25)=uint8(fL)
fM=int32(*_u8(a,uint32(int32(uint32(cM)>>12))+uint32(_consts[16])))
*_u8(a,uint32(y)+22)=uint8(fM)
fN=int32(*_u8(a,uint32(int32(uint32(cK)>>14)&aA)+uint32(_consts[16])))
*_u8(a,uint32(y)+24)=uint8(fN)
fO=int32(*_u8(a,uint32(int32(uint32(cM)>>8)&aA)+uint32(_consts[16])))
*_u8(a,uint32(y)+23)=uint8(fO)
n=l&1023|56320
j:aB= *_i32(a,uint32(l0))
if aB==0{goto aG
}
cR= *_i32(a,uint32(aB)+16)
aC=cR+6
fP= *_i32(a,uint32(l0)+4)
if uint32(aC)<uint32(fP){aE=aB
cT=aC
cU=cR
goto aH
}
aD=aC
aI:fQ=Fn13743(m,l0,aD,0)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
cS= *_i32(a,uint32(l0))
fS= *_i32(a,uint32(cS)+16)
aE=cS
cT=aD
cU=fS
aH: *_i32(a,uint32(aE)+16)=cT
z=aE+cU
fT=30044
*_u16(a,uint32(z)+20)=uint16(fT)
aF=15
fU=int32(*_u8(a,uint32(n&aF)+uint32(_consts[16])))
*_u8(a,uint32(z)+25)=uint8(fU)
fV=int32(*_u8(a,uint32(int32(uint32(n)>>12))+uint32(_consts[16])))
*_u8(a,uint32(z)+22)=uint8(fV)
fW=int32(*_u8(a,uint32(int32(uint32(n)>>4)&aF)+uint32(_consts[16])))
*_u8(a,uint32(z)+24)=uint8(fW)
fX=int32(*_u8(a,uint32(int32(uint32(n)>>8)&aF)+uint32(_consts[16])))
*_u8(a,uint32(z)+23)=uint8(fX)
d:cV= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=0
bx=x-cV
ee=k+cV
goto ar
aB:if l3&1048576!=0{goto d
}
c= *_i32(a,uint32(l0))
if l3&2097152!=0{goto aJ
}
*_i32(a,uint32(l4)+8)=5
*_i32(a,uint32(c)+16)=u
if l3&512!=0{goto aK
}
aL:A= -1
goto c
aJ:if b4!=0{goto aM
}
if c==0{goto aN
}
cw= *_i32(a,uint32(c)+16)
aq=cw+6
fp= *_i32(a,uint32(l0)+4)
if uint32(aq)<uint32(fp){cy=c
cz=aq
cA=cw
goto aO
}
ar=aq
aP:fq=Fn13743(m,l0,ar,0)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
cx= *_i32(a,uint32(l0))
fs= *_i32(a,uint32(cx)+16)
cy=cx
cz=ar
cA=fs
aO:cB=cy+cA
ft=int32(*(*uint16)(unsafe.Add(a,_consts[18])))
*_u16(a,uint32(cB)+24)=uint16(ft)
fu= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(cB)+20)=fu
fv= *_i32(a,uint32(l0))
*_i32(a,uint32(fv)+16)=cz
goto d
aM:if c==0{goto aQ
}
cq= *_i32(a,uint32(c)+16)
ao=cq+3
fi= *_i32(a,uint32(l0)+4)
if uint32(ao)<uint32(fi){cs=c
ct=ao
cu=cq
goto aR
}
ap=ao
aS:fj=Fn13743(m,l0,ap,0)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
cr= *_i32(a,uint32(l0))
fl= *_i32(a,uint32(cr)+16)
cs=cr
ct=ap
cu=fl
aR:cv=cs+cu
fm=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
*_u8(a,uint32(cv)+22)=uint8(fm)
fn=int32(*(*uint16)(unsafe.Add(a,_consts[21])))
*_u16(a,uint32(cv)+20)=uint16(fn)
fo= *_i32(a,uint32(l0))
*_i32(a,uint32(fo)+16)=ct
goto d
aQ:ap=3
goto aS
aN:ar=6
goto aP
aK:as=u+4
fw= *_i32(a,uint32(l0)+4)
if uint32(fw)<=uint32(as){goto aT
}
cD=c
cE=u
aU: *_i32(a,uint32(cD+cE)+20)=1819047278
fA= *_i32(a,uint32(l0))
*_i32(a,uint32(fA)+16)=as
goto aL
aT:fx=Fn13743(m,l0,as,0)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
cC= *_i32(a,uint32(l0))
fz= *_i32(a,uint32(cC)+16)
cD=cC
cE=fz
goto aU
aC:if base.B2i32(l3&2048==0)&base.B2i32(4294967293<uint32(l-8234))!=0{n=l
goto j
}
D= *_i32(a,uint32(b)+16)
at= *_i32(a,uint32(l0))
if at!=0{goto aV
}
av=D
aW:fC=Fn13743(m,l0,av,0)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
cG= *_i32(a,uint32(l0))
fE= *_i32(a,uint32(cG)+16)
cH=av
cI=cG
cJ=fE
aX:if D!=0{goto aY
}
aZ:fF= *_i32(a,uint32(l0))
*_i32(a,uint32(fF)+16)=cH
goto d
aV:cF= *_i32(a,uint32(at)+16)
au=cF+D
fB= *_i32(a,uint32(l0)+4)
if uint32(au)<uint32(fB){cH=au
cI=at
cJ=cF
goto aX
}
av=au
goto aW
aY:base.MemoryCopy(m,cI+cJ+20,k,D)
goto aZ
aD:ay=6
goto aF
aG:aD=6
goto aI
aj:t= *_i32(a,uint32(l0))
if l3&4!=0{goto a0
}
if t==0{goto a1
}
hM= *_i32(a,uint32(t)+16)
bp=hM+1
hN= *_i32(a,uint32(l0)+4)
if uint32(bp)<uint32(hN){d8=t
br=bp
goto a2
}
bq=bp
a3:hO=Fn13743(m,l0,bq,0)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
hQ= *_i32(a,uint32(l0))
d8=hQ
br=bq
a2:hR=39
*_u8(a,uint32(d8+br+19))=uint8(hR)
hS= *_i32(a,uint32(l0))
*_i32(a,uint32(hS)+16)=br
goto b
ai:s= *_i32(a,uint32(l0))
if l3&2!=0{goto a4
}
if s==0{goto a5
}
hy= *_i32(a,uint32(s)+16)
bk=hy+1
hz= *_i32(a,uint32(l0)+4)
if uint32(bk)<uint32(hz){d1=s
bm=bk
goto a6
}
bl=bk
a7:hA=Fn13743(m,l0,bl,0)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
hC= *_i32(a,uint32(l0))
d1=hC
bm=bl
a6:hD=38
*_u8(a,uint32(d1+bm+19))=uint8(hD)
hE= *_i32(a,uint32(l0))
*_i32(a,uint32(hE)+16)=bm
goto b
am:r= *_i32(a,uint32(l0))
if b5!=0{goto a8
}
if r==0{goto a9
}
hk= *_i32(a,uint32(r)+16)
bf=hk+1
hl= *_i32(a,uint32(l0)+4)
if uint32(bf)<uint32(hl){dU=r
bh=bf
goto ba
}
bg=bf
bb:hm=Fn13743(m,l0,bg,0)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
ho= *_i32(a,uint32(l0))
dU=ho
bh=bg
ba:hp=62
*_u8(a,uint32(dU+bh+19))=uint8(hp)
hq= *_i32(a,uint32(l0))
*_i32(a,uint32(hq)+16)=bh
goto b
al:q= *_i32(a,uint32(l0))
if b5!=0{goto bc
}
if q==0{goto bd
}
g6= *_i32(a,uint32(q)+16)
ba=g6+1
g7= *_i32(a,uint32(l0)+4)
if uint32(ba)<uint32(g7){dN=q
bc=ba
goto be
}
bb=ba
bf:g8=Fn13743(m,l0,bb,0)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
ha= *_i32(a,uint32(l0))
dN=ha
bc=bb
be:hb=60
*_u8(a,uint32(dN+bc+19))=uint8(hb)
hc= *_i32(a,uint32(l0))
*_i32(a,uint32(hc)+16)=bc
goto b
ad:a5= *_i32(a,uint32(l0))
if a5==0{goto bg
}
dC= *_i32(a,uint32(a5)+16)
a6=dC+2
gT= *_i32(a,uint32(l0)+4)
if uint32(a6)<uint32(gT){dE=a5
dF=a6
dG=dC
goto bh
}
a7=a6
bi:gU=Fn13743(m,l0,a7,0)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
dD= *_i32(a,uint32(l0))
gW= *_i32(a,uint32(dD)+16)
dE=dD
dF=a7
dG=gW
bh:gX=29788
*_u16(a,uint32(dE+dG)+20)=uint16(gX)
gY= *_i32(a,uint32(l0))
*_i32(a,uint32(gY)+16)=dF
goto b
ag:a2= *_i32(a,uint32(l0))
if a2==0{goto bj
}
dx= *_i32(a,uint32(a2)+16)
a3=dx+2
gN= *_i32(a,uint32(l0)+4)
if uint32(a3)<uint32(gN){dz=a2
dA=a3
dB=dx
goto bk
}
a4=a3
bl:gO=Fn13743(m,l0,a4,0)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
dy= *_i32(a,uint32(l0))
gQ= *_i32(a,uint32(dy)+16)
dz=dy
dA=a4
dB=gQ
bk:gR=29276
*_u16(a,uint32(dz+dB)+20)=uint16(gR)
gS= *_i32(a,uint32(l0))
*_i32(a,uint32(gS)+16)=dA
goto b
ae:aZ= *_i32(a,uint32(l0))
if aZ==0{goto bm
}
ds= *_i32(a,uint32(aZ)+16)
a0=ds+2
gH= *_i32(a,uint32(l0)+4)
if uint32(a0)<uint32(gH){du=aZ
dv=a0
dw=ds
goto bn
}
a1=a0
bo:gI=Fn13743(m,l0,a1,0)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
dt= *_i32(a,uint32(l0))
gK= *_i32(a,uint32(dt)+16)
du=dt
dv=a1
dw=gK
bn:gL=28252
*_u16(a,uint32(du+dw)+20)=uint16(gL)
gM= *_i32(a,uint32(l0))
*_i32(a,uint32(gM)+16)=dv
goto b
af:aW= *_i32(a,uint32(l0))
if aW==0{goto bp
}
dn= *_i32(a,uint32(aW)+16)
aX=dn+2
gB= *_i32(a,uint32(l0)+4)
if uint32(aX)<uint32(gB){dp=aW
dq=aX
dr=dn
goto bq
}
aY=aX
br:gC=Fn13743(m,l0,aY,0)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
do= *_i32(a,uint32(l0))
gE= *_i32(a,uint32(do)+16)
dp=do
dq=aY
dr=gE
bq:gF=26204
*_u16(a,uint32(dp+dr)+20)=uint16(gF)
gG= *_i32(a,uint32(l0))
*_i32(a,uint32(gG)+16)=dq
goto b
ac:aT= *_i32(a,uint32(l0))
if aT==0{goto bs
}
di= *_i32(a,uint32(aT)+16)
aU=di+2
gv= *_i32(a,uint32(l0)+4)
if uint32(aU)<uint32(gv){dk=aT
dl=aU
dm=di
goto bt
}
aV=aU
bu:gw=Fn13743(m,l0,aV,0)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
dj= *_i32(a,uint32(l0))
gy= *_i32(a,uint32(dj)+16)
dk=dj
dl=aV
dm=gy
bt:gz=25180
*_u16(a,uint32(dk+dm)+20)=uint16(gz)
gA= *_i32(a,uint32(l0))
*_i32(a,uint32(gA)+16)=dl
goto b
ak:p= *_i32(a,uint32(l0))
if l3&64!=0{goto bv
}
if p==0{goto bw
}
dd= *_i32(a,uint32(p)+16)
aR=dd+2
gp= *_i32(a,uint32(l0)+4)
if uint32(aR)<uint32(gp){df=p
dg=aR
dh=dd
goto bx
}
aS=aR
by:gq=Fn13743(m,l0,aS,0)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
de= *_i32(a,uint32(l0))
gs= *_i32(a,uint32(de)+16)
df=de
dg=aS
dh=gs
bx:gt=12124
*_u16(a,uint32(df+dh)+20)=uint16(gt)
gu= *_i32(a,uint32(l0))
*_i32(a,uint32(gu)+16)=dg
goto b
an:aL= *_i32(a,uint32(l0))
if aL==0{goto bz
}
c7= *_i32(a,uint32(aL)+16)
aM=c7+2
gb= *_i32(a,uint32(l0)+4)
if uint32(aM)<uint32(gb){c9=aL
da=aM
db=c7
goto bA
}
aN=aM
bB:gc=Fn13743(m,l0,aN,0)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
c8= *_i32(a,uint32(l0))
ge= *_i32(a,uint32(c8)+16)
c9=c8
da=aN
db=ge
bA:gf=23644
*_u16(a,uint32(c9+db)+20)=uint16(gf)
gg= *_i32(a,uint32(l0))
*_i32(a,uint32(gg)+16)=da
goto b
ah:o= *_i32(a,uint32(l0))
if l3&8!=0{goto bC
}
if o==0{goto bD
}
c2= *_i32(a,uint32(o)+16)
aJ=c2+2
f5= *_i32(a,uint32(l0)+4)
if uint32(aJ)<uint32(f5){c4=o
c5=aJ
c6=c2
goto bE
}
aK=aJ
bF:f6=Fn13743(m,l0,aK,0)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
c3= *_i32(a,uint32(l0))
f8= *_i32(a,uint32(c3)+16)
c4=c3
c5=aK
c6=f8
bE:f9=8796
*_u16(a,uint32(c4+c6)+20)=uint16(f9)
ga= *_i32(a,uint32(l0))
*_i32(a,uint32(ga)+16)=c5
goto b
bC:if o==0{goto bG
}
cW= *_i32(a,uint32(o)+16)
aH=cW+6
fY= *_i32(a,uint32(l0)+4)
if uint32(aH)<uint32(fY){cY=o
cZ=aH
c0=cW
goto bH
}
aI=aH
bI:fZ=Fn13743(m,l0,aI,0)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
cX= *_i32(a,uint32(l0))
f1= *_i32(a,uint32(cX)+16)
cY=cX
cZ=aI
c0=f1
bH:c1=cY+c0
f2=int32(*(*uint16)(unsafe.Add(a,_consts[22])))
*_u16(a,uint32(c1)+24)=uint16(f2)
f3= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(c1)+20)=f3
f4= *_i32(a,uint32(l0))
*_i32(a,uint32(f4)+16)=cZ
goto b
bG:aI=6
goto bI
bD:aK=2
goto bF
bz:aN=2
goto bB
bv:if p==0{goto bJ
}
gh= *_i32(a,uint32(p)+16)
aO=gh+1
gi= *_i32(a,uint32(l0)+4)
if uint32(aO)<uint32(gi){dc=p
aQ=aO
goto bK
}
aP=aO
bL:gj=Fn13743(m,l0,aP,0)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
gl= *_i32(a,uint32(l0))
dc=gl
aQ=aP
bK:gm=47
*_u8(a,uint32(dc+aQ+19))=uint8(gm)
gn= *_i32(a,uint32(l0))
*_i32(a,uint32(gn)+16)=aQ
goto b
bJ:aP=1
goto bL
bw:aS=2
goto by
bs:aV=2
goto bu
bp:aY=2
goto br
bm:a1=2
goto bo
bj:a4=2
goto bl
bg:a7=2
goto bi
bc:if q==0{goto bM
}
dH= *_i32(a,uint32(q)+16)
a8=dH+6
gZ= *_i32(a,uint32(l0)+4)
if uint32(a8)<uint32(gZ){dJ=q
dK=a8
dL=dH
goto bN
}
a9=a8
bO:g0=Fn13743(m,l0,a9,0)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
dI= *_i32(a,uint32(l0))
g2= *_i32(a,uint32(dI)+16)
dJ=dI
dK=a9
dL=g2
bN:dM=dJ+dL
g3=int32(*(*uint16)(unsafe.Add(a,_consts[24])))
*_u16(a,uint32(dM)+24)=uint16(g3)
g4= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(dM)+20)=g4
g5= *_i32(a,uint32(l0))
*_i32(a,uint32(g5)+16)=dK
goto b
bM:a9=6
goto bO
bd:bb=1
goto bf
a8:if r==0{goto bP
}
dO= *_i32(a,uint32(r)+16)
bd=dO+6
hd= *_i32(a,uint32(l0)+4)
if uint32(bd)<uint32(hd){dQ=r
dR=bd
dS=dO
goto bQ
}
be=bd
bR:he=Fn13743(m,l0,be,0)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
dP= *_i32(a,uint32(l0))
hg= *_i32(a,uint32(dP)+16)
dQ=dP
dR=be
dS=hg
bQ:dT=dQ+dS
hh=int32(*(*uint16)(unsafe.Add(a,_consts[26])))
*_u16(a,uint32(dT)+24)=uint16(hh)
hi= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(dT)+20)=hi
hj= *_i32(a,uint32(l0))
*_i32(a,uint32(hj)+16)=dR
goto b
bP:be=6
goto bR
a9:bg=1
goto bb
a4:if s==0{goto bS
}
dV= *_i32(a,uint32(s)+16)
bi=dV+6
hr= *_i32(a,uint32(l0)+4)
if uint32(bi)<uint32(hr){dX=s
dY=bi
dZ=dV
goto bT
}
bj=bi
bU:hs=Fn13743(m,l0,bj,0)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
dW= *_i32(a,uint32(l0))
hu= *_i32(a,uint32(dW)+16)
dX=dW
dY=bj
dZ=hu
bT:d0=dX+dZ
hv=int32(*(*uint16)(unsafe.Add(a,_consts[28])))
*_u16(a,uint32(d0)+24)=uint16(hv)
hw= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(d0)+20)=hw
hx= *_i32(a,uint32(l0))
*_i32(a,uint32(hx)+16)=dY
goto b
bS:bj=6
goto bU
a5:bl=1
goto a7
a0:if t==0{goto bV
}
d2= *_i32(a,uint32(t)+16)
bn=d2+6
hF= *_i32(a,uint32(l0)+4)
if uint32(bn)<uint32(hF){d4=t
d5=bn
d6=d2
goto bW
}
bo=bn
bX:hG=Fn13743(m,l0,bo,0)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
d3= *_i32(a,uint32(l0))
hI= *_i32(a,uint32(d3)+16)
d4=d3
d5=bo
d6=hI
bW:d7=d4+d6
hJ=int32(*(*uint16)(unsafe.Add(a,_consts[30])))
*_u16(a,uint32(d7)+24)=uint16(hJ)
hK= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(d7)+20)=hK
hL= *_i32(a,uint32(l0))
*_i32(a,uint32(hL)+16)=d5
goto b
bV:bo=6
goto bX
a1:bq=1
goto a3
ao:bu=6
goto aq
as:hZ= *_i32(a,uint32(b)+16)
e=ee
i=bx
v=hZ
goto r
}
func Fn4557(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var F,cx,c,K,L,aQ,aR,aS,aT,aU,aV,aW,ah,cy,cz,aX int32
var aY,N,aZ,ai,aj,ak,al,h,g,O,b,u,k,v,a0,cA int32
var cB,cC,a1,a2,cD,cE,P,G,am,y,z,cF,cG,cH,cI,a3 int32
var cJ,cK,cL,a4,a5,cM,cN,an,ao,i,j,ap,H,A,aq,Q int32
var x,ar,R,as,S,T,at,B,a6,a7,a8,au,a9,ba,cO,cP int32
var bb,bc,bd,cQ,cR,av,aw,be,cS,I,bf,bg,bh,ax,bi,bj int32
var bk,cT,cU,bl,bm,bn,bo,bp,cV,U,V,bq,br,bs,bt,bu int32
var bv,ay,cW,cX,bw,bx,by,bz,bA,az,aA,bB,bC,aB,aC,bD int32
var bE,bF,aD,aE,W,bG,bH,bI,bJ,bK,bL,aF,cY,cZ,bM,bN int32
var X,c0,c1,c2,c3,c4,c5,c6,c7,c8,Y,e,l,n,c9,bO int32
var bP,bQ,bR,bS,bT,bU,bV,C,bW,bX,bY,bZ,aG,da,f,b0 int32
var b1,b2,db,d,aH,dc,dd,de,Z,aa,b3,b4,b5,b6,b7,b8 int32
var aI,df,dg,b9,ca,cb,cc,cd,aJ,aK,aL,aM,aN,ab,ce,cf int32
var cg,ch,ci,cj,aO,dh,di,ck,cl,ac,ad,cm,dj,dk,cn,co int32
var dl,dm,cp,ae,af,dn,do,cq,o,dp,dq,D,E,dr,ds,dt int32
var du,cr,ag,dv,cs,J,aP,ct,cu,dw,dx,cv,cw,dy,p,q int32
var r,s,t,w int32
F=0
cx=m.G0
c=cx-16
m.G0=c
K= *_i32(a,uint32(l2))
*_i32(a,uint32(c)+12)=K
L= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(c)+8)=L
aQ=l2+4
if uint32(L-K)<uint32(l1){goto H
}
I:N= *_i32(a,uint32(l2)+8)
if N==0{goto J
}
aZ=N&65535
if 16777215<uint32(N){goto K
}
*_i32(a,uint32(l2)+8)=0
ai=aZ
aj=F
ak=F
al=1
x:h=l0
g=l1
O=al
b=ai
u=aj
k=N
v=ak
o:switch O{case 0:goto L
case 1:goto M
default:}
*_i32(a,uint32(l2)+8)=0
H=int32(uint32(k)>>16)&255
A=int32(uint32(k)>>24)
aq=u
Q=k
x=v
N:ar= *_i32(a,uint32(b<<2)+uint32(_consts[32]))
if ar<H{goto O
}
R=H+x
as=1
S=as-x
T=H
at=A*12+H<<(uint(as)%32)+23001392
B=aq
P:if S==1{goto Q
}
be= *_i32(a,uint32(B))
cS=int32(*_u16(a,uint32(at)))
if be!=cS{goto R
}
by=B+4
bz=1
bA=T+bz
if ar+as!=bA{S=S+bz
T=bA
at=at+2
B=by
goto P
}
az=R+(ar^ -1)
aA=by
S:bB=int32(*_u16(a,uint32(A*12)+uint32(_consts[33])))
bC=94
aB=base.I32_div_u_s(bB,bC)
aC=bB-aB*bC
bD=1
if aB&bD!=0{goto T
}
if uint32(aC&65535)<63{goto U
}
bE=33
V:bF=aC+bE+32
W:aD=az+2
aE= *_i32(a,uint32(c)+8)
W= *_i32(a,uint32(c)+12)
if uint32(aE-W)<uint32(aD){goto X
}
X=W
Y: *_u8(a,uint32(X)+1)=uint8(bF)
c0=int32(uint32(aB)>>(uint(bD)%32))+129
*_u8(a,uint32(X))=uint8(c0)
*_i32(a,uint32(c)+12)=X+2
p=aA
q=az
r=aA
s=Q
t=x
e:h=p
g=q
O=0
u=r
k=s
v=t
goto o
m:m.G0=c+16
return
f: *_i32(a,uint32(aQ))=w
goto m
K:ai=aZ
aj=l0
ak=l1
al=2
goto x
J:ai=F
aj=F
ak=F
al=0
goto x
Z: *_i32(a,uint32(l2))=K
w=L
goto f
H:aR= *_i32(a,uint32(l2)+24)
aS=1
aT=L-aR-20
aU=int32(uint32(aT)>>(uint(aS)%32))
if uint32(l1)<uint32(aU){goto aa
}
aV=l1
ab:aW=aV+aT
ah=Fn11479(m,aR,aS,aW,21)
a=m.M
cy=m.ExcPending
if cy!=0{goto c
}
if ah==0{goto Z
}
cz= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ah
aX=20
aY=ah+aX
*_i32(a,uint32(c)+8)=aY+aW
*_i32(a,uint32(c)+12)=K-cz+aY-aX
goto I
aa:aV=aU
goto ab
c:return
y:if uint32(J)<=255{goto ac
}
dw=Fn4558(m,l2,c+12,c+8,aP+2)
a=m.M
dx=m.ExcPending
if dx!=0{goto c
}
if dw!=0{goto m
}
cv= *_i32(a,uint32(c)+12)
cw=8
dy=J<<(uint(cw)%32)|int32(uint32(J)>>(uint(cw)%32))
*_u16(a,uint32(cv))=uint16(dy)
*_i32(a,uint32(c)+12)=cv+2
ad:p=ct
q=aP
r=u
s=k
t=v
goto e
i:D=23002544
E=3
ae:dr=int32(*_u16(a,uint32(D)))
if dr==b{goto af
}
ds=int32(*_u16(a,uint32(D+2)))
if b==ds{goto ag
}
dt=int32(*_u16(a,uint32(D+4)))
if dt!=b{goto ah
}
ag=E-1
p:dv=int32(*_u16(a,uint32(ag<<1)+uint32(_consts[34])))
cs=dv
ai:J=cs
aP=g
ct=h
goto y
q:dq= *_i32(a,uint32(c)+8)
w=dq
goto f
n:if g==0{goto aj
}
cp= *_i32(a,uint32(h))
switch cp-63610{case 0:goto ak
case 1,2,3:goto i
case 4:goto al
case 5:goto am
default:}
if cp!=8413{goto i
}
if b==22823{o=37
goto g
}
if b==23567{goto an
}
if b!=25511{goto i
}
o=39
g:dp=int32(*_u16(a,uint32(o<<1)+uint32(_consts[35])))
J=dp
aP=g-1
ct=h+4
goto y
ao:ad=z-2
goto n
ap:ad=z-1
goto n
r:aM=g+2
aN= *_i32(a,uint32(c)+8)
ab= *_i32(a,uint32(c)+12)
if uint32(aN-ab)<uint32(aM){goto aq
}
ac=ab
ar: *_u8(a,uint32(ac)+1)=uint8(aL)
*_u8(a,uint32(ac))=uint8(aK)
*_i32(a,uint32(c)+12)=ac+2
p=h
q=g
r=u
s=k
t=v
goto e
a:if uint32(d)<=32895{goto as
}
at:dc= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l2))=dc
dd= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l2)+4)=dd
Fn4757(m,b,3343,l2)
a=m.M
de=m.ExcPending
if de!=0{goto c
}
Z= *_i32(a,uint32(l2))
*_i32(a,uint32(c)+12)=Z
aa= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(c)+8)=aa
if uint32(g)<=uint32(aa-Z){p=h
q=g
r=u
s=k
t=v
goto e
}
b3= *_i32(a,uint32(l2)+24)
b4=1
b5=aa-b3-20
b6=int32(uint32(b5)>>(uint(b4)%32))
if uint32(g)<uint32(b6){goto au
}
b7=g
av:b8=b7+b5
aI=Fn11479(m,b3,b4,b8,21)
a=m.M
df=m.ExcPending
if df!=0{goto c
}
if aI!=0{goto aw
}
*_i32(a,uint32(l2))=Z
w=aa
goto f
ax:d=92
goto a
ay: *_i32(a,uint32(l2))=W
w=aE
goto f
az:db= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l2))=db
goto q
s:if Y!=0{d=Y
goto a
}
switch b-160{case 0:d=b
goto a
case 1,2,3,4:goto aA
case 5:goto ax
default:}
if b==65340{aK=385
aL=95
goto r
}
aA:if 8544<=uint32(b){goto aB
}
bZ=0
aG=b-8457
if 24<uint32(aG){d=bZ
goto a
}
if int32(base.Ui32(int32(16786433))>>(uint(aG)%32))&1==0{d=bZ
goto a
}
da= *_i32(a,uint32(aG<<2)+uint32(_consts[36]))
f=da
b:b0=int32(*_u16(a,uint32(f)+2))
b1=94
b2=base.I32_div_u_s(b0,b1)
d=b2<<8+(b0-b2*b1+33)&65535+8448
goto a
aC:c8=int32(*_u16(a,uint32(b<<1)+uint32(_consts[37])))
Y=c8
goto s
j:c1= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l2))=c1
c2= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l2)+4)=c2
Fn4757(m,b,3343,l2)
a=m.M
c3=m.ExcPending
if c3!=0{goto c
}
c4= *_i32(a,uint32(l2))
*_i32(a,uint32(c)+12)=c4
c5= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(c)+8)=c5
c6=Fn4558(m,l2,c+12,c+8,g)
a=m.M
c7=m.ExcPending
if c7!=0{goto c
}
if c6==0{p=h
q=g
r=ao
s=k
t=an
goto e
}
goto m
d:ap= *_i32(a,uint32(l2)+8)
if ap==0{H=3
A=j
aq=ao
Q=ap
x=an
goto N
}
O=2
u=ao
k=ap
v=an
goto o
aD:if i<=26376{goto aE
}
if i==26377{goto aF
}
if i!=36001{goto j
}
j=11
goto d
aG:switch i-70{case 0:j=5
goto d
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17:goto j
case 18:goto aH
default:}
if i!=120{goto j
}
j=7
goto d
M:if uint32(b)<=1119{goto aI
}
if uint32(b+-8192)<=4351{goto aJ
}
if uint32(b-19968)<=20991{goto aK
}
a1=0
a2= *(*int32)(unsafe.Add(a,_consts[38]))
if uint32(b)<uint32(a2){P=a1
goto z
}
cD= *(*int32)(unsafe.Add(a,_consts[39]))
if uint32(cD)<=uint32(b){P=a1
goto z
}
cE=int32(*_u16(a,uint32((b-a2)<<1)+uint32(_consts[40])))
P=cE
z:if 8192<=uint32(b){am=P
goto A
}
Y=P
goto s
L:if g==0{goto az
}
a0=1
cA= *_i32(a,uint32(h))
h=h+4
g=g-a0
O=a0
b=cA
goto o
aI:if b==92{d=128
goto a
}
if b!=169{goto aC
}
d=253
goto a
A:y=23002544
z=3
aL:cF=int32(*_u16(a,uint32(y)))
if cF==b{goto aM
}
cG=int32(*_u16(a,uint32(y+2)))
if b==cG{goto ao
}
cH=int32(*_u16(a,uint32(y+4)))
if b==cH{goto ap
}
cI=int32(*_u16(a,uint32(y+6)))
if b==cI{ad=z
goto n
}
a3=z+4
if a3!=47{y=y+8
z=a3
goto aL
}
if 2<uint32(b-63584){Y=am
goto s
}
if g==0{goto aN
}
an=g-1
ao=h+4
i= *_i32(a,uint32(h))
switch b-63584{case 0:goto aO
case 1:goto aG
default:goto aD
}
k:am=G&65535
goto A
aP:G=11293
goto k
aJ:switch b-8470{case 0:goto aP
case 1,2,3,4,5,6,7,8,9,10,11:goto aQ
case 12:G=254
goto k
default:}
if b==8212{G=8509
goto k
}
aQ:cB=int32(*_u16(a,uint32(b<<1)+uint32(_consts[41])))
G=cB
goto k
aK:cC=int32(*_u16(a,uint32(b<<1)+uint32(_consts[42])))
G=cC
goto k
aM:ad=z-3
goto n
aN:if l3!=0{goto aR
}
*_i32(a,uint32(l2)+8)=b
a4=c+8
a5=c+12
aS:cM= *_i32(a,uint32(a5))
*_i32(a,uint32(l2))=cM
cN= *_i32(a,uint32(a4))
w=cN
goto f
aR:cJ= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l2))=cJ
cK= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l2)+4)=cK
Fn4757(m,b,3343,l2)
a=m.M
cL=m.ExcPending
if cL!=0{goto c
}
a4=aQ
a5=l2
goto aS
aO:if i<=119{goto aT
}
if i==120{goto aU
}
if i!=8595{goto j
}
j=4
goto d
aU:j=3
goto d
aV:j=2
goto d
aW:j=1
goto d
aT:switch i-84{case 0:goto aW
case 1,2,3:goto j
case 4:goto aV
default:}
if i==48{j=0
goto d
}
goto j
aH:j=6
goto d
aE:if i==88{j=8
goto d
}
if i!=120{goto j
}
j=9
goto d
aF:j=10
goto d
O:az=x
aA=aq
goto S
Q:if l3!=0{goto aX
}
*_i32(a,uint32(l2)+8)=A<<24|R<<16|b
cQ= *_i32(a,uint32(c)+8)
cR= *_i32(a,uint32(c)+12)
av=cQ
aw=cR
B: *_i32(a,uint32(l2))=aw
w=av
goto f
aX:a6= *_i32(a,uint32(c)+8)
a7= *_i32(a,uint32(c)+12)
if uint32(R)<2{av=a6
aw=a7
goto B
}
a8=a6
au=A*12+23001394
a9=R-1
ba=a7
aY: *_i32(a,uint32(l2)+4)=a8
*_i32(a,uint32(l2))=ba
cO=int32(*_u16(a,uint32(au)))
Fn4757(m,cO,3343,l2)
a=m.M
cP=m.ExcPending
if cP!=0{goto c
}
bb= *_i32(a,uint32(l2)+4)
bc= *_i32(a,uint32(l2))
bd=a9-1
if bd!=0{a8=bb
au=au+2
a9=bd
ba=bc
goto aY
}
av=bb
aw=bc
goto B
R:I=0-S
bf=B+4
bg= *_i32(a,uint32(c)+8)
bh= *_i32(a,uint32(c)+12)
if 2<=uint32(T){goto aZ
}
bo=bg
bp=bh
a0: *_i32(a,uint32(l2)+4)=bo
*_i32(a,uint32(l2))=bp
Fn4757(m,be,3343,l2)
a=m.M
cV=m.ExcPending
if cV!=0{goto c
}
U= *_i32(a,uint32(l2))
*_i32(a,uint32(c)+12)=U
V= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(c)+8)=V
if uint32(I)<=uint32(V-U){p=bf
q=I
r=B
s=Q
t=x
goto e
}
bq= *_i32(a,uint32(l2)+24)
br=1
bs=V-bq-20
bt=int32(uint32(bs)>>(uint(br)%32))
if uint32(I)<uint32(bt){goto a1
}
bu=I
a2:bv=bu+bs
ay=Fn11479(m,bq,br,bv,21)
a=m.M
cW=m.ExcPending
if cW!=0{goto c
}
if ay!=0{goto a3
}
*_i32(a,uint32(l2))=U
w=V
goto f
aZ:ax=A*12+23001394
bi=bg
bj=1
bk=bh
a4: *_i32(a,uint32(l2)+4)=bi
*_i32(a,uint32(l2))=bk
cT=int32(*_u16(a,uint32(ax)))
Fn4757(m,cT,3343,l2)
a=m.M
cU=m.ExcPending
if cU!=0{goto c
}
bl= *_i32(a,uint32(l2)+4)
bm= *_i32(a,uint32(l2))
bn=bj+1
if T!=bn{ax=ax+2
bi=bl
bj=bn
bk=bm
goto a4
}
bo=bl
bp=bm
goto a0
a1:bu=bt
goto a2
a3:cX= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ay
bw=20
bx=ay+bw
*_i32(a,uint32(c)+8)=bx+bv
*_i32(a,uint32(c)+12)=U-cX+bx-bw
p=bf
q=I
r=B
s=Q
t=x
goto e
T:bF=aC-97
goto W
U:bE=32
goto V
X:bG= *_i32(a,uint32(l2)+24)
bH=1
bI=aE-bG-20
bJ=int32(uint32(bI)>>(uint(bH)%32))
if uint32(aD)<uint32(bJ){goto a5
}
bK=aD
a6:bL=bK+bI
aF=Fn11479(m,bG,bH,bL,21)
a=m.M
cY=m.ExcPending
if cY!=0{goto c
}
if aF==0{goto ay
}
cZ= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aF
bM=20
bN=aF+bM
*_i32(a,uint32(c)+8)=bN+bL
X=W-cZ+bN-bM
goto Y
a5:bK=bJ
goto a6
t:f=23002908
goto b
a7:if b!=12436{d=e
goto a
}
goto t
u:f=23002904
goto b
v:f=23002900
goto b
C:f=23002896
goto b
w:f=23002892
goto b
D:f=23002888
goto b
E:f=23002884
goto b
F:f=23002880
goto b
a8:f=23002876
goto b
G:f=23002872
goto b
a9:if b!=8895{d=e
goto a
}
f=23002868
goto b
ba:f=23002864
goto b
bb:f=23002860
goto b
bc:f=23002856
goto b
bd:f=23002852
goto b
be:f=23002848
goto b
bf:f=23002844
goto b
bg:f=23002840
goto b
bh:f=23002836
goto b
bi:switch b-12292{case 0:goto w
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,26:d=e
goto a
case 25:f=23002896
goto b
case 27:goto v
case 28:goto u
default:}
if b==12436{goto t
}
d=e
goto a
bj:switch b-9742{case 0:goto G
case 1,2,3,4,5,6,7,8,9,10,11,12,13:d=e
goto a
case 14:f=23002876
goto b
case 15:goto F
case 16:goto E
case 17:goto D
default:}
switch b-12292{case 0:goto w
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,26:d=e
goto a
case 25:goto C
case 27:goto v
case 28:goto u
default:}
if b==12436{goto t
}
d=e
goto a
bk:if b<=9741{goto bl
}
switch b-9742{case 0:goto G
case 1,2,3,4,5,6,7,8,9,10,11,12,13:d=e
goto a
case 14:goto a8
case 15:goto F
case 16:goto E
case 17:goto D
default:}
switch b-12292{case 0:goto w
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,26:d=e
goto a
case 25:goto C
case 27:goto v
case 28:goto u
default:goto a7
}
aB:if uint32(b)<=8555{l= -8544
n=23002752
goto h
}
e=0
if uint32(b)<8560{d=e
goto a
}
if uint32(b)<8572{l= -8560
n=23002758
goto h
}
if uint32(b)<9312{goto bk
}
if uint32(b)<9332{l= -9312
n=23002764
goto h
}
if uint32(b)<9352{l= -9332
n=23002770
goto h
}
if uint32(b)<9361{l= -9352
n=23002776
goto h
}
if uint32(b)<9372{d=e
goto a
}
if uint32(b)<9398{l= -9372
n=23002782
goto h
}
if uint32(b)<10102{goto bm
}
if uint32(b)<10111{l= -10102
n=23002788
goto h
}
if uint32(b)<12535{goto bi
}
if uint32(b)<12539{l= -12535
n=23002794
goto h
}
if uint32(b)<12964{goto bn
}
if 12969<uint32(b){goto bo
}
l= -12964
n=23002800
h:c9=int32(*_u16(a,uint32(n)+4))
bO=c9+(l+b)
bP=94
bQ=base.I32_div_u_s(bO,bP)
d=bQ<<8|(bO-bQ*bP)+8481
goto a
l:bW=65535
bX=94
bY=base.I32_div_u_s(C&bW,bX)
d=bY<<8+(C-bY*bX+33)&bW+8448
goto a
bp:if uint32(b-65093)<4294967275{d=e
goto a
}
bV=int32(*_u16(a,uint32(b<<1)+uint32(_consts[43])))
if bV==0{d=e
goto a
}
C=bV
goto l
bn:if uint32(b)<12842{d=e
goto a
}
if uint32(b)<=12867{goto bq
}
if uint32(b-12959)<4294967287{d=e
goto a
}
bU=int32(*_u16(a,uint32(b<<1)+uint32(_consts[44])))
if bU!=0{C=bU
goto l
}
d=e
goto a
bm:if uint32(b)<9824{goto bj
}
if 9831<uint32(b){d=e
goto a
}
bS=int32(*_u16(a,uint32(b<<1)+uint32(_consts[45])))
if bS==0{d=e
goto a
}
C=bS
goto l
bo:if uint32(b)<13056{d=e
goto a
}
if 13268<uint32(b){goto bp
}
bR=int32(*_u16(a,uint32(b<<1)+uint32(_consts[46])))
if bR!=0{C=bR
goto l
}
d=e
goto a
bq:bT=int32(*_u16(a,uint32(b<<1)+uint32(_consts[47])))
if bT!=0{C=bT
goto l
}
d=e
goto a
bl:switch b-8644{case 0:f=23002832
goto b
case 1:goto bh
case 2:goto bg
case 3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33:d=e
goto a
case 34:goto bf
case 35:goto be
case 36:goto bd
case 37:goto bc
default:}
switch b-8735{case 0:goto bb
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:d=e
goto a
case 15:goto ba
default:goto a9
}
br:if uint32(d)<=255{goto bs
}
if uint32(d)<24320{goto bt
}
cc=177
bu:cd=int32(uint32(int32(uint32(d)>>8)+511)>>1)+cc
aJ=d&255
if d&256!=0{aK=cd
aL=aJ-base.B2i32(uint32(aJ)<96)+32
goto r
}
aK=cd
aL=aJ+126
goto r
as:aH=0
if base.B2i32(d==aH)&base.B2i32(b!=aH)==aH{goto br
}
goto at
au:b7=b6
goto av
aw:dg= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aI
b9=20
ca=aI+b9
*_i32(a,uint32(c)+8)=ca+b8
*_i32(a,uint32(c)+12)=Z-dg+ca-b9
p=h
q=g
r=u
s=k
t=v
goto e
bs:cb= *_i32(a,uint32(c)+12)
*_u8(a,uint32(cb))=uint8(d)
*_i32(a,uint32(c)+12)=cb+1
p=h
q=g
r=u
s=k
t=v
goto e
bt:cc=113
goto bu
bv: *_i32(a,uint32(l2))=ab
w=aN
goto f
aq:ce= *_i32(a,uint32(l2)+24)
cf=1
cg=aN-ce-20
ch=int32(uint32(cg)>>(uint(cf)%32))
if uint32(aM)<uint32(ch){goto bw
}
ci=aM
bx:cj=ci+cg
aO=Fn11479(m,ce,cf,cj,21)
a=m.M
dh=m.ExcPending
if dh!=0{goto c
}
if aO==0{goto bv
}
di= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aO
ck=20
cl=aO+ck
*_i32(a,uint32(c)+8)=cl+cj
ac=ab-di+cl-ck
goto ar
bw:ci=ch
goto bx
aj:if l3==0{*_i32(a,uint32(l2)+8)=b
dm= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l2))=dm
goto q
}
cm=int32(*_u16(a,uint32(ad<<1)+uint32(_consts[34])))
dj=Fn4558(m,l2,c+12,c+8,2)
a=m.M
dk=m.ExcPending
if dk!=0{goto c
}
if dj!=0{goto m
}
cn= *_i32(a,uint32(c)+12)
co=8
dl=cm<<(uint(co)%32)|int32(uint32(cm&65280)>>(uint(co)%32))
*_u16(a,uint32(cn))=uint16(dl)
*_i32(a,uint32(l2))=cn+2
goto q
al:ae=23002544
af=0
by:dn=int32(*_u16(a,uint32(ae)))
if b==dn{o=af
goto g
}
do=int32(*_u16(a,uint32(ae+2)))
if do!=b{goto bz
}
o=af+1
goto g
bA:o=36
goto g
bB:o=35
goto g
an:o=38
goto g
ak:if 4<=uint32(b-8678){goto i
}
o=b-8638
goto g
am:switch b-65351{case 0:goto bB
case 1,2,3,4,5:goto i
case 6:goto bA
default:}
if b!=8230{goto i
}
o=34
goto g
bz:cq=af+2
if cq==34{goto i
}
ae=ae+4
af=cq
goto by
ag:ag=E-2
goto p
af:ag=E-3
goto p
ah:du=int32(*_u16(a,uint32(D+6)))
if b==du{ag=E
goto p
}
cr=E+4
if cr!=47{D=D+8
E=cr
goto ae
}
cs=am
goto ai
ac:cu= *_i32(a,uint32(c)+12)
*_u8(a,uint32(cu))=uint8(J)
*_i32(a,uint32(c)+12)=cu+1
goto ad
}
func Fn5858(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var a5,a6,a7,a8,a9,ba,bb,bc,bd,b,be,bf,bg,bh,v,bi int32
var bj,bk,bl,bm,bn,bo,bp,c,bq,br,bs,d,bt,bu,bv,bw int32
var bx,w,by,e,bz,bA,bB,bC,bD,x,y,bE,f,bF,bG,bH int32
var bI,bJ,z,A,bK,g,bL,bM,bN,bO,bP,B,bQ,h,bR,bS int32
var bT,bU,bV,C,bW,i,bX,bY,bZ,b0,b1,D,b2,j,b3,b4 int32
var b5,b6,b7,E,b8,k,b9,ca,cb,cc,cd,F,G,ce,l,cf int32
var cg,ch,ci,cj,H,ck,n,cl,cm,cn,co,cp,I,cq,o,cr int32
var cs,ct,cu,cv,J,cw,p,cx,cy,cz,cA,cB,K,cC,q,cD int32
var cE,cF,cG,cH,L,N,cI,r,cJ,cK,cL,cM,cN,O,cO,s int32
var cP,cQ,cR,cS,cT,P,cU,t,cV,cW,cX,cY,cZ,Q,c0,R int32
var c1,c2,S,c3,T,c4,c5,c6,c7,c8,c9,da,db,u,dc,dd int32
var de,U,df,dg,V,dh,W,di,dj,dk,dl,dm,dn,do,dp,dq int32
var X,Y,dr,ds,Z,aa,dt,du,ab,ac,dv,dw,ad,ae,dx,dy int32
var af,ag,dz,dA,ah,ai,dB,dC,aj,ak,dD,dE,al,am,dF,dG int32
var an,ao,dH,dI,ap,aq,dJ,dK,ar,as,dL,dM,at,au,dN,dO int32
var av,aw,dP,dQ,ax,ay,dR,dS,az,aA,dT,dU,aB,aC,dV,dW int32
var aD,aE,dX,dY,aF,aG,dZ,d0,aH,aI,d1,d2,aJ,aK,d3,d4 int32
var aL,aM,d5,d6,aN,aO,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg int32
var eh,ei,ej int32
var aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4 int64
var ek,el,em,en,eo,ep,eq int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=a9,bb,bu,bA,bG,bM,bS,bY,b4,ca,cg,cm,cs,cy,cE,cK
_,_,_,_=cQ,cW,c4,di
a5=m.G0
a6=m.G4
if a5-a6<65536{goto r
}
a7=m.G0
m.G0=a7-32
Fn13406(m,23309024,l1,l0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=28090760
ba= *(*int32)(unsafe.Add(a,_consts[48]))
*(*int32)(unsafe.Add(a,_consts[49]))=ba
*(*int32)(unsafe.Add(a,_consts[48]))=4417
bb=28100248
bc= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[50]))=4418
*(*int32)(unsafe.Add(a,_consts[51]))=bc
bd=m.G0
b=bd-912
m.G0=b
be= *(*int32)(unsafe.Add(a,_consts[52]))
base.MemoryFill(m,b+536,int32(0),int32(376))
bf= *(*int32)(unsafe.Add(a,_consts[53]))
bg=m.T0[bf].(func(*base.Module,int32,int32,int32)int32)(m,8715995,13,1)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
v=0
*_i32(a,uint32(b)+896)=v
*_i32(a,uint32(b)+816)=23768808
*_i32(a,uint32(b)+540)=bg
bi=Fn11597(m,b+536,be,v)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[54]))=bi
bk= *(*int32)(unsafe.Add(a,_consts[55]))
bl= *(*int32)(unsafe.Add(a,_consts[56]))
bm= *(*int32)(unsafe.Add(a,_consts[57]))
base.MemoryFill(m,b+536,int32(0),int32(376))
bn= *(*int32)(unsafe.Add(a,_consts[53]))
bo=m.T0[bn].(func(*base.Module,int32,int32,int32)int32)(m,8683694,4,1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(b)+896)=23295952
*_i32(a,uint32(b)+816)=23768808
*_i32(a,uint32(b)+540)=bo
c=Fn11597(m,b+536,bm,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(b)+148)=bl
*_i32(a,uint32(b)+144)=bk
Fn11598(m,c,2,b+144)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(b)+528)=4
*_i64(a,uint32(b)+520)=8192
bs= *(*int32)(unsafe.Add(a,_consts[53]))
d=m.T0[bs].(func(*base.Module,int32,int32,int32)int32)(m,9404952,3,1)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
aP=68719476736
*_i64(a,uint32(b)+136)=aP
*_i64(a,uint32(b)+512)=aP
bu=Fn11625(m,c,d,b+520,1,0,b+136)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=int32(*_u8(a,uint32(d)+4))
if bw&64!=0{goto b
}
bx= *_i32(a,uint32(d))
w=bx-1
*_i32(a,uint32(d))=w
if w!=0{goto b
}
Fn38023(m,d)
a=m.M
b: *_i32(a,uint32(b)+504)=4
*_i64(a,uint32(b)+496)=4096
by= *(*int32)(unsafe.Add(a,_consts[53]))
e=m.T0[by].(func(*base.Module,int32,int32,int32)int32)(m,9166347,2,1)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
aQ=68719476736
*_i64(a,uint32(b)+128)=aQ
*_i64(a,uint32(b)+488)=aQ
bA=Fn11625(m,c,e,b+496,1,0,b+128)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC=int32(*_u8(a,uint32(e)+4))
if bC&64!=0{goto c
}
bD= *_i32(a,uint32(e))
x=bD-1
*_i32(a,uint32(e))=x
if x!=0{goto c
}
Fn38023(m,e)
a=m.M
c:y=4
*_i32(a,uint32(b)+480)=y
*_i64(a,uint32(b)+472)=0
bE= *(*int32)(unsafe.Add(a,_consts[53]))
f=m.T0[bE].(func(*base.Module,int32,int32,int32)int32)(m,9298180,y,1)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
aR=68719476736
*_i64(a,uint32(b)+120)=aR
*_i64(a,uint32(b)+464)=aR
bG=Fn11625(m,c,f,b+472,1,0,b+120)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI=int32(*_u8(a,uint32(f)+4))
if bI&64!=0{goto d
}
bJ= *_i32(a,uint32(f))
z=bJ-1
*_i32(a,uint32(f))=z
if z!=0{goto d
}
Fn38023(m,f)
a=m.M
d:A=4
*_i32(a,uint32(b)+456)=A
*_i64(a,uint32(b)+448)=1
bK= *(*int32)(unsafe.Add(a,_consts[53]))
g=m.T0[bK].(func(*base.Module,int32,int32,int32)int32)(m,9235433,A,1)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
aS=68719476736
*_i64(a,uint32(b)+112)=aS
*_i64(a,uint32(b)+440)=aS
bM=Fn11625(m,c,g,b+448,1,0,b+112)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=int32(*_u8(a,uint32(g)+4))
if bO&64!=0{goto e
}
bP= *_i32(a,uint32(g))
B=bP-1
*_i32(a,uint32(g))=B
if B!=0{goto e
}
Fn38023(m,g)
a=m.M
e: *_i32(a,uint32(b)+432)=4
*_i64(a,uint32(b)+424)=2
bQ= *(*int32)(unsafe.Add(a,_consts[53]))
h=m.T0[bQ].(func(*base.Module,int32,int32,int32)int32)(m,9235322,3,1)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
aT=68719476736
*_i64(a,uint32(b)+104)=aT
*_i64(a,uint32(b)+416)=aT
bS=Fn11625(m,c,h,b+424,1,0,b+104)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU=int32(*_u8(a,uint32(h)+4))
if bU&64!=0{goto f
}
bV= *_i32(a,uint32(h))
C=bV-1
*_i32(a,uint32(h))=C
if C!=0{goto f
}
Fn38023(m,h)
a=m.M
f: *_i32(a,uint32(b)+408)=4
*_i64(a,uint32(b)+400)=3
bW= *(*int32)(unsafe.Add(a,_consts[53]))
i=m.T0[bW].(func(*base.Module,int32,int32,int32)int32)(m,9239208,3,1)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
aU=68719476736
*_i64(a,uint32(b)+96)=aU
*_i64(a,uint32(b)+392)=aU
bY=Fn11625(m,c,i,b+400,1,0,b+96)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0=int32(*_u8(a,uint32(i)+4))
if b0&64!=0{goto g
}
b1= *_i32(a,uint32(i))
D=b1-1
*_i32(a,uint32(i))=D
if D!=0{goto g
}
Fn38023(m,i)
a=m.M
g: *_i32(a,uint32(b)+384)=4
*_i64(a,uint32(b)+376)=61440
b2= *(*int32)(unsafe.Add(a,_consts[53]))
j=m.T0[b2].(func(*base.Module,int32,int32,int32)int32)(m,9316354,10,1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
aV=68719476736
*_i64(a,uint32(b)+88)=aV
*_i64(a,uint32(b)+368)=aV
b4=Fn11625(m,c,j,b+376,1,0,b+88)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6=int32(*_u8(a,uint32(j)+4))
if b6&64!=0{goto h
}
b7= *_i32(a,uint32(j))
E=b7-1
*_i32(a,uint32(j))=E
if E!=0{goto h
}
Fn38023(m,j)
a=m.M
h: *_i32(a,uint32(b)+360)=4
*_i64(a,uint32(b)+352)=0
b8= *(*int32)(unsafe.Add(a,_consts[53]))
k=m.T0[b8].(func(*base.Module,int32,int32,int32)int32)(m,9240020,3,1)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
aW=68719476736
*_i64(a,uint32(b)+80)=aW
*_i64(a,uint32(b)+344)=aW
ca=Fn11625(m,c,k,b+352,1,0,b+80)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc=int32(*_u8(a,uint32(k)+4))
if cc&64!=0{goto i
}
cd= *_i32(a,uint32(k))
F=cd-1
*_i32(a,uint32(k))=F
if F!=0{goto i
}
Fn38023(m,k)
a=m.M
i:G=4
*_i32(a,uint32(b)+336)=G
*_i64(a,uint32(b)+328)=1
ce= *(*int32)(unsafe.Add(a,_consts[53]))
l=m.T0[ce].(func(*base.Module,int32,int32,int32)int32)(m,9210840,G,1)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
aX=68719476736
*_i64(a,uint32(b)+72)=aX
*_i64(a,uint32(b)+320)=aX
cg=Fn11625(m,c,l,b+328,1,0,b+72)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci=int32(*_u8(a,uint32(l)+4))
if ci&64!=0{goto j
}
cj= *_i32(a,uint32(l))
H=cj-1
*_i32(a,uint32(l))=H
if H!=0{goto j
}
Fn38023(m,l)
a=m.M
j: *_i32(a,uint32(b)+312)=4
*_i64(a,uint32(b)+304)=1
ck= *(*int32)(unsafe.Add(a,_consts[53]))
n=m.T0[ck].(func(*base.Module,int32,int32,int32)int32)(m,9385462,3,1)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
aY=68719476736
*_i64(a,uint32(b)+64)=aY
*_i64(a,uint32(b)+296)=aY
cm=Fn11625(m,c,n,b+304,1,0,b- -64)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co=int32(*_u8(a,uint32(n)+4))
if co&64!=0{goto k
}
cp= *_i32(a,uint32(n))
I=cp-1
*_i32(a,uint32(n))=I
if I!=0{goto k
}
Fn38023(m,n)
a=m.M
k: *_i32(a,uint32(b)+288)=4
*_i64(a,uint32(b)+280)=16
cq= *(*int32)(unsafe.Add(a,_consts[53]))
o=m.T0[cq].(func(*base.Module,int32,int32,int32)int32)(m,9256374,7,1)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
aZ=68719476736
*_i64(a,uint32(b)+56)=aZ
*_i64(a,uint32(b)+272)=aZ
cs=Fn11625(m,c,o,b+280,1,0,b+56)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu=int32(*_u8(a,uint32(o)+4))
if cu&64!=0{goto l
}
cv= *_i32(a,uint32(o))
J=cv-1
*_i32(a,uint32(o))=J
if J!=0{goto l
}
Fn38023(m,o)
a=m.M
l: *_i32(a,uint32(b)+264)=4
*_i64(a,uint32(b)+256)=17
cw= *(*int32)(unsafe.Add(a,_consts[53]))
p=m.T0[cw].(func(*base.Module,int32,int32,int32)int32)(m,9377643,14,1)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
a0=68719476736
*_i64(a,uint32(b)+48)=a0
*_i64(a,uint32(b)+248)=a0
cy=Fn11625(m,c,p,b+256,1,0,b+48)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA=int32(*_u8(a,uint32(p)+4))
if cA&64!=0{goto m
}
cB= *_i32(a,uint32(p))
K=cB-1
*_i32(a,uint32(p))=K
if K!=0{goto m
}
Fn38023(m,p)
a=m.M
m: *_i32(a,uint32(b)+240)=4
*_i64(a,uint32(b)+232)=18
cC= *(*int32)(unsafe.Add(a,_consts[53]))
q=m.T0[cC].(func(*base.Module,int32,int32,int32)int32)(m,9409436,14,1)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
a1=68719476736
*_i64(a,uint32(b)+40)=a1
*_i64(a,uint32(b)+224)=a1
cE=Fn11625(m,c,q,b+232,1,0,b+40)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG=int32(*_u8(a,uint32(q)+4))
if cG&64!=0{goto n
}
cH= *_i32(a,uint32(q))
L=cH-1
*_i32(a,uint32(q))=L
if L!=0{goto n
}
Fn38023(m,q)
a=m.M
n:N=4
*_i32(a,uint32(b)+216)=N
*_i64(a,uint32(b)+208)=2
cI= *(*int32)(unsafe.Add(a,_consts[53]))
r=m.T0[cI].(func(*base.Module,int32,int32,int32)int32)(m,9420218,N,1)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
a2=68719476736
*_i64(a,uint32(b)+32)=a2
*_i64(a,uint32(b)+200)=a2
cK=Fn11625(m,c,r,b+208,1,0,b+32)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM=int32(*_u8(a,uint32(r)+4))
if cM&64!=0{goto o
}
cN= *_i32(a,uint32(r))
O=cN-1
*_i32(a,uint32(r))=O
if O!=0{goto o
}
Fn38023(m,r)
a=m.M
o: *_i32(a,uint32(b)+192)=4
*_i64(a,uint32(b)+184)=3
cO= *(*int32)(unsafe.Add(a,_consts[53]))
s=m.T0[cO].(func(*base.Module,int32,int32,int32)int32)(m,9380371,6,1)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
a3=68719476736
*_i64(a,uint32(b)+24)=a3
*_i64(a,uint32(b)+176)=a3
cQ=Fn11625(m,c,s,b+184,1,0,b+24)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
cS=int32(*_u8(a,uint32(s)+4))
if cS&64!=0{goto p
}
cT= *_i32(a,uint32(s))
P=cT-1
*_i32(a,uint32(s))=P
if P!=0{goto p
}
Fn38023(m,s)
a=m.M
p: *_i32(a,uint32(b)+168)=4
*_i64(a,uint32(b)+160)=4
cU= *(*int32)(unsafe.Add(a,_consts[53]))
t=m.T0[cU].(func(*base.Module,int32,int32,int32)int32)(m,9409721,6,1)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
a4=68719476736
*_i64(a,uint32(b)+16)=a4
*_i64(a,uint32(b)+152)=a4
cW=Fn11625(m,c,t,b+160,1,0,b+16)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
cY=int32(*_u8(a,uint32(t)+4))
if cY&64!=0{goto q
}
cZ= *_i32(a,uint32(t))
Q=cZ-1
*_i32(a,uint32(t))=Q
if Q!=0{goto q
}
Fn38023(m,t)
a=m.M
q:c0=Fn13251(m,c+48,8775388,21)
a=m.M
R= *_i32(a,uint32(c0))
c1= *(*int32)(unsafe.Add(a,_consts[58]))
c2= *_i32(a,uint32(c1)+328)
S=0
c3=int32(*_u8(a,uint32(R)))
T=2
c4=Fn11708(m,R+32,c2,S,base.B2i32(c3!=T),T,S)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[59]))=c
c6= *(*int32)(unsafe.Add(a,_consts[55]))
c7= *(*int32)(unsafe.Add(a,_consts[56]))
c8= *(*int32)(unsafe.Add(a,_consts[57]))
base.MemoryFill(m,b+536,int32(0),int32(376))
c9= *(*int32)(unsafe.Add(a,_consts[53]))
da=m.T0[c9].(func(*base.Module,int32,int32,int32)int32)(m,9148077,8,1)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
*_i32(a,uint32(b)+896)=23299552
*_i32(a,uint32(b)+816)=23768808
*_i32(a,uint32(b)+540)=da
u=Fn11597(m,b+536,c8,0)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
*_i32(a,uint32(b)+4)=c7
*_i32(a,uint32(b))=c6
Fn11598(m,u,2,b)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
de=Fn13251(m,u+48,8775388,21)
a=m.M
U= *_i32(a,uint32(de))
df= *(*int32)(unsafe.Add(a,_consts[58]))
dg= *_i32(a,uint32(df)+328)
V=0
dh=int32(*_u8(a,uint32(U)))
W=2
di=Fn11708(m,U+32,dg,V,base.B2i32(dh!=W),W,V)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[60]))=u
dk= *(*int32)(unsafe.Add(a,_consts[61]))
base.MemoryFill(m,b+536,int32(0),int32(376))
dl= *(*int32)(unsafe.Add(a,_consts[53]))
dm=m.T0[dl].(func(*base.Module,int32,int32,int32)int32)(m,8705940,12,1)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
*_i32(a,uint32(b)+896)=23301664
*_i32(a,uint32(b)+816)=23768808
*_i32(a,uint32(b)+540)=dm
do=Fn11597(m,b+536,dk,0)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[62]))=do
m.G0=b+912
*(*int32)(unsafe.Add(a,_consts[63]))=0
dq= *(*int32)(unsafe.Add(a,_consts[64]))
X=Fn13251(m,dq,8761504,5)
a=m.M
if X!=0{goto s
}
t: *(*int32)(unsafe.Add(a,_consts[65]))=0
ds= *(*int32)(unsafe.Add(a,_consts[64]))
Z=Fn13251(m,ds,8535854,17)
a=m.M
if Z!=0{goto u
}
v: *(*int32)(unsafe.Add(a,_consts[66]))=0
du= *(*int32)(unsafe.Add(a,_consts[64]))
ab=Fn13251(m,du,8943244,7)
a=m.M
if ab!=0{goto w
}
x: *(*int32)(unsafe.Add(a,_consts[67]))=0
dw= *(*int32)(unsafe.Add(a,_consts[64]))
ad=Fn13251(m,dw,8807893,7)
a=m.M
if ad!=0{goto y
}
z: *(*int32)(unsafe.Add(a,_consts[68]))=0
dy= *(*int32)(unsafe.Add(a,_consts[64]))
af=Fn13251(m,dy,8651686,6)
a=m.M
if af!=0{goto A
}
B: *(*int32)(unsafe.Add(a,_consts[69]))=0
dA= *(*int32)(unsafe.Add(a,_consts[64]))
ah=Fn13251(m,dA,8651495,7)
a=m.M
if ah!=0{goto C
}
D: *(*int32)(unsafe.Add(a,_consts[70]))=0
dC= *(*int32)(unsafe.Add(a,_consts[64]))
aj=Fn13251(m,dC,8532111,11)
a=m.M
if aj!=0{goto E
}
F: *(*int32)(unsafe.Add(a,_consts[71]))=0
dE= *(*int32)(unsafe.Add(a,_consts[64]))
al=Fn13251(m,dE,8566627,9)
a=m.M
if al!=0{goto G
}
H: *(*int32)(unsafe.Add(a,_consts[72]))=0
dG= *(*int32)(unsafe.Add(a,_consts[64]))
an=Fn13251(m,dG,8968224,9)
a=m.M
if an!=0{goto I
}
J: *(*int32)(unsafe.Add(a,_consts[73]))=0
dI= *(*int32)(unsafe.Add(a,_consts[64]))
ap=Fn13251(m,dI,8869593,8)
a=m.M
if ap!=0{goto K
}
L: *(*int32)(unsafe.Add(a,_consts[74]))=0
dK= *(*int32)(unsafe.Add(a,_consts[64]))
ar=Fn13251(m,dK,8662114,9)
a=m.M
if ar!=0{goto M
}
N: *(*int32)(unsafe.Add(a,_consts[75]))=0
dM= *(*int32)(unsafe.Add(a,_consts[64]))
at=Fn13251(m,dM,8687314,9)
a=m.M
if at!=0{goto O
}
P: *(*int32)(unsafe.Add(a,_consts[76]))=0
dO= *(*int32)(unsafe.Add(a,_consts[64]))
av=Fn13251(m,dO,8929889,9)
a=m.M
if av!=0{goto Q
}
R: *(*int32)(unsafe.Add(a,_consts[77]))=0
dQ= *(*int32)(unsafe.Add(a,_consts[64]))
ax=Fn13251(m,dQ,8929566,9)
a=m.M
if ax!=0{goto S
}
T: *(*int32)(unsafe.Add(a,_consts[78]))=0
dS= *(*int32)(unsafe.Add(a,_consts[64]))
az=Fn13251(m,dS,8929869,9)
a=m.M
if az!=0{goto U
}
V: *(*int32)(unsafe.Add(a,_consts[79]))=0
dU= *(*int32)(unsafe.Add(a,_consts[64]))
aB=Fn13251(m,dU,8914814,8)
a=m.M
if aB!=0{goto W
}
X: *(*int32)(unsafe.Add(a,_consts[80]))=0
dW= *(*int32)(unsafe.Add(a,_consts[64]))
aD=Fn13251(m,dW,8950853,11)
a=m.M
if aD!=0{goto Y
}
Z: *(*int32)(unsafe.Add(a,_consts[81]))=0
dY= *(*int32)(unsafe.Add(a,_consts[64]))
aF=Fn13251(m,dY,8955979,11)
a=m.M
if aF!=0{goto aa
}
ab: *(*int32)(unsafe.Add(a,_consts[82]))=0
d0= *(*int32)(unsafe.Add(a,_consts[64]))
aH=Fn13251(m,d0,8950711,13)
a=m.M
if aH!=0{goto ac
}
ad: *(*int32)(unsafe.Add(a,_consts[83]))=0
d2= *(*int32)(unsafe.Add(a,_consts[64]))
aJ=Fn13251(m,d2,8524304,5)
a=m.M
if aJ!=0{goto ae
}
af: *(*int32)(unsafe.Add(a,_consts[84]))=0
d4= *(*int32)(unsafe.Add(a,_consts[64]))
aL=Fn13251(m,d4,8524384,4)
a=m.M
if aL!=0{goto ag
}
ah: *(*int32)(unsafe.Add(a,_consts[85]))=0
d6= *(*int32)(unsafe.Add(a,_consts[64]))
aN=Fn13251(m,d6,8943004,8)
a=m.M
if aN!=0{goto ai
}
aj:d8=0
*(*uint8)(unsafe.Add(a,_consts[86]))=uint8(d8)
d9= *(*int32)(unsafe.Add(a,_consts[63]))
*(*int32)(unsafe.Add(a,_consts[87]))=d9
ek= *(*int64)(unsafe.Add(a,_consts[65]))
*(*int64)(unsafe.Add(a,_consts[88]))=ek
el= *(*int64)(unsafe.Add(a,_consts[67]))
*(*int64)(unsafe.Add(a,_consts[89]))=el
em= *(*int64)(unsafe.Add(a,_consts[69]))
*(*int64)(unsafe.Add(a,_consts[90]))=em
en= *(*int64)(unsafe.Add(a,_consts[71]))
*(*int64)(unsafe.Add(a,_consts[91]))=en
eo= *(*int64)(unsafe.Add(a,_consts[73]))
*(*int64)(unsafe.Add(a,_consts[92]))=eo
ep= *(*int64)(unsafe.Add(a,_consts[75]))
*(*int64)(unsafe.Add(a,_consts[93]))=ep
eq= *(*int64)(unsafe.Add(a,_consts[77]))
*(*int64)(unsafe.Add(a,_consts[94]))=eq
ea= *(*int32)(unsafe.Add(a,_consts[79]))
*(*int32)(unsafe.Add(a,_consts[95]))=ea
eb= *(*int32)(unsafe.Add(a,_consts[80]))
*(*int32)(unsafe.Add(a,_consts[96]))=eb
ec= *(*int32)(unsafe.Add(a,_consts[81]))
*(*int32)(unsafe.Add(a,_consts[97]))=ec
ed= *(*int32)(unsafe.Add(a,_consts[82]))
*(*int32)(unsafe.Add(a,_consts[98]))=ed
ee= *(*int32)(unsafe.Add(a,_consts[83]))
*(*int32)(unsafe.Add(a,_consts[99]))=ee
ef= *(*int32)(unsafe.Add(a,_consts[85]))
*(*int32)(unsafe.Add(a,_consts[100]))=ef
eg= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[101]))=eg
eh=Fn11232(m,8683553,23309340)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
ej=m.G0
m.G0=ej+32
return eh
r:base.Wasm_trap_unreachable()
for{}
a:return 0
s:Y= *_i32(a,uint32(X))
dr= *_i32(a,uint32(Y)+56)
*(*int32)(unsafe.Add(a,_consts[63]))=dr
*_i32(a,uint32(Y)+56)=4311
goto t
u:aa= *_i32(a,uint32(Z))
dt= *_i32(a,uint32(aa)+56)
*(*int32)(unsafe.Add(a,_consts[65]))=dt
*_i32(a,uint32(aa)+56)=4312
goto v
w:ac= *_i32(a,uint32(ab))
dv= *_i32(a,uint32(ac)+56)
*(*int32)(unsafe.Add(a,_consts[66]))=dv
*_i32(a,uint32(ac)+56)=4313
goto x
y:ae= *_i32(a,uint32(ad))
dx= *_i32(a,uint32(ae)+56)
*(*int32)(unsafe.Add(a,_consts[67]))=dx
*_i32(a,uint32(ae)+56)=4314
goto z
A:ag= *_i32(a,uint32(af))
dz= *_i32(a,uint32(ag)+56)
*(*int32)(unsafe.Add(a,_consts[68]))=dz
*_i32(a,uint32(ag)+56)=4315
goto B
C:ai= *_i32(a,uint32(ah))
dB= *_i32(a,uint32(ai)+56)
*(*int32)(unsafe.Add(a,_consts[69]))=dB
*_i32(a,uint32(ai)+56)=4316
goto D
E:ak= *_i32(a,uint32(aj))
dD= *_i32(a,uint32(ak)+56)
*(*int32)(unsafe.Add(a,_consts[70]))=dD
*_i32(a,uint32(ak)+56)=4317
goto F
G:am= *_i32(a,uint32(al))
dF= *_i32(a,uint32(am)+56)
*(*int32)(unsafe.Add(a,_consts[71]))=dF
*_i32(a,uint32(am)+56)=4318
goto H
I:ao= *_i32(a,uint32(an))
dH= *_i32(a,uint32(ao)+56)
*(*int32)(unsafe.Add(a,_consts[72]))=dH
*_i32(a,uint32(ao)+56)=4319
goto J
K:aq= *_i32(a,uint32(ap))
dJ= *_i32(a,uint32(aq)+56)
*(*int32)(unsafe.Add(a,_consts[73]))=dJ
*_i32(a,uint32(aq)+56)=4320
goto L
M:as= *_i32(a,uint32(ar))
dL= *_i32(a,uint32(as)+56)
*(*int32)(unsafe.Add(a,_consts[74]))=dL
*_i32(a,uint32(as)+56)=4321
goto N
O:au= *_i32(a,uint32(at))
dN= *_i32(a,uint32(au)+56)
*(*int32)(unsafe.Add(a,_consts[75]))=dN
*_i32(a,uint32(au)+56)=4322
goto P
Q:aw= *_i32(a,uint32(av))
dP= *_i32(a,uint32(aw)+56)
*(*int32)(unsafe.Add(a,_consts[76]))=dP
*_i32(a,uint32(aw)+56)=4323
goto R
S:ay= *_i32(a,uint32(ax))
dR= *_i32(a,uint32(ay)+56)
*(*int32)(unsafe.Add(a,_consts[77]))=dR
*_i32(a,uint32(ay)+56)=4324
goto T
U:aA= *_i32(a,uint32(az))
dT= *_i32(a,uint32(aA)+56)
*(*int32)(unsafe.Add(a,_consts[78]))=dT
*_i32(a,uint32(aA)+56)=4325
goto V
W:aC= *_i32(a,uint32(aB))
dV= *_i32(a,uint32(aC)+56)
*(*int32)(unsafe.Add(a,_consts[79]))=dV
*_i32(a,uint32(aC)+56)=4326
goto X
Y:aE= *_i32(a,uint32(aD))
dX= *_i32(a,uint32(aE)+56)
*(*int32)(unsafe.Add(a,_consts[80]))=dX
*_i32(a,uint32(aE)+56)=4327
goto Z
aa:aG= *_i32(a,uint32(aF))
dZ= *_i32(a,uint32(aG)+56)
*(*int32)(unsafe.Add(a,_consts[81]))=dZ
*_i32(a,uint32(aG)+56)=4328
goto ab
ac:aI= *_i32(a,uint32(aH))
d1= *_i32(a,uint32(aI)+56)
*(*int32)(unsafe.Add(a,_consts[82]))=d1
*_i32(a,uint32(aI)+56)=4329
goto ad
ae:aK= *_i32(a,uint32(aJ))
d3= *_i32(a,uint32(aK)+56)
*(*int32)(unsafe.Add(a,_consts[83]))=d3
*_i32(a,uint32(aK)+56)=4330
goto af
ag:aM= *_i32(a,uint32(aL))
d5= *_i32(a,uint32(aM)+56)
*(*int32)(unsafe.Add(a,_consts[84]))=d5
*_i32(a,uint32(aM)+56)=4331
goto ah
ai:aO= *_i32(a,uint32(aN))
d7= *_i32(a,uint32(aO)+56)
*(*int32)(unsafe.Add(a,_consts[85]))=d7
*_i32(a,uint32(aO)+56)=4332
goto aj
}
func Fn9147(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,cZ,b,ax,bb,c0,Y,c1,c2,bc,bd,c3,ay,r,c4,be int32
var az,aA,aB,aC,c5,t,A,j,c6,k,c7,h,c8,Z,L,n int32
var aa,s,aD,ab,c9,bf,w,x,ac,F,bg,bh,bi,ad,N,aE int32
var bj,bk,bl,da,bm,bn,bo,bp,bq,aF,br,bs,bt,bu,db,bv int32
var aG,bw,ae,bx,dc,o,O,dd,de,df,dg,dh,di,dj,dk,dl int32
var dm,dn,do,dp,aH,dq,dr,ds,dt,du,dv,dw,dx,by,dy,dz int32
var dA,dB,af,bz,dC,dD,dE,dF,ag,bA,dG,dH,dI,dJ,ah,bB int32
var dK,dL,dM,dN,ai,bC,dO,dP,dQ,dR,dS,dT,dU,dV,B,D int32
var bD,bE,aI,P,dW,aj,bF,l,aJ,aK,aL,i,y,bG,aM,bH int32
var dX,dY,dZ,d0,bI,d1,d2,d3,d4,d5,d6,d7,d8,d9,ea,eb int32
var ec,ed,ee,ef,eg,eh,ei,ej,ek,el,em,en,eo,ep,eq,er int32
var es,bJ,bK,et,q,aN,bL,aO,E,eu,p,bM,f,d,ak,G int32
var c,al,z,bN,bO,aP,aQ,ev,ew,bP,ex,H,aR,bQ,bR,bS int32
var bT,aS,am,an,ey,ez,bU,eA,aT,eB,eC,bV,eD,I,ao,bW int32
var eE,eF,eG,aU,bX,aV,aW,aX,ap,bY,bZ,J,b0,b1,eH,aq int32
var eI,aY,b2,ar,b3,b4,aZ,eJ,b5,Q,as,eK,eL,b6,eM,a0 int32
var b7,R,eN,eO,b8,b9,ca,eP,a1,a2,cb,S,eQ,eR,cc,cd int32
var a3,ce,T,eS,eT,cf,cg,eU,a4,a5,ch,U,eV,eW,ci,cj int32
var eX,a6,a7,ck,V,eY,eZ,cl,cm,at,cn,W,e0,e1,co,cp int32
var cq,a8,cr,cs,ct,au,cu,X,e2,e3,cv,cw,cx,cy,cz,cA int32
var cB,cC,cD,e,g,cE,a9,e4,e5,e6,e7 int32
var e8,e9,cF,fa,fb,av,cG,fc,fd,cH,fe,ff,K,cI,fg,fh int64
var u,cJ,cK,cL,cM,cN,cO,cP,cQ,C,cR,cS,cT,cU,cV,cW int64
var cX int64
var fi,fj,cY,fk,fl,aw float64
var ba float32
v=0
cZ=m.G0
b=cZ-352
m.G0=b
ax= *_i32(a,uint32(l0)+28)
if ax==v{goto y
}
Y=l0+48
c1=int32(*_u8(a,uint32(l0)+56))
if c1==6{goto z
}
bc=1
bd=Fn11520(m,Y,bc)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if bd!=0{ay=bd
goto m
}
az=9
aA=Y
aB=bc
aC=4
n:Fn11503(m,az,aB,0,aC,aA)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c:m.G0=b+352
return
A:if r!=0{goto B
}
t=0
C:A= *_i32(a,uint32(ay)+16)
j=Fn11465(m,A,1,0)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
k=Fn11465(m,A,4,0)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
h=Fn11465(m,A,4,0)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
if A!=0{goto D
}
aI=v
P=v
E:if aI<r{goto F
}
G:aj=0
if P!=0{goto H
}
aO=aj
I:E=Fn11462(m,(aO+28)&-8)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
*_i32(a,uint32(E)+16)=aO
*_i64(a,uint32(E)+8)=0
*_i64(a,uint32(E))=94489280513
if P!=0{goto J
}
a9=aj
K:Fn11415(m,j)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
Fn11415(m,k)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
Fn11415(m,h)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
e7=0
*_u8(a,uint32(a9+E+20))=uint8(e7)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=E
*_i32(a,uint32(E)+16)=a9
goto c
y:bb=1
Fn11502(m,bb,-1)
a=m.M
c0=m.ExcPending
if c0==0{az=bb
aA=v
aB=v
aC=v
goto n
}
a:return
m:r=ax-1
c4=int32(*_u8(a,uint32(l0)+27))
if c4&8==0{goto A
}
if r!=0{goto L
}
be=1
M:az=10
aA=Y
aB=be
aC=v
goto n
z:c2= *_i32(a,uint32(Y))
ay=c2
goto m
L:be=ax
goto M
B:t=l0- -64
goto C
D:Z=ay+20
L=0
n=v
aa=v
N:s=int32(*_i8(a,uint32(L+Z)))
aD=62
ab=L+1
if uint32(A)<=uint32(ab){goto O
}
c9=int32(*_u8(a,uint32(ab+Z)))
switch c9-60{case 0:goto P
default:w=ab
x=1
ac=2
F=aD
case 2:goto Q
}
g:bg=1
if uint32(A)<=uint32(w){o=bg
O=w
goto h
}
bh=w+Z
bi=int32(*_u8(a,uint32(bh)))
if bi==42{goto R
}
if 9<uint32((bi-48)&255){o=bg
O=w
goto h
}
ad=bh
o:N=ad+1
aE=int32(*_i8(a,uint32(ad)))
bj=aE&255
if bj==32{ad=N
goto o
}
if 4294967290<uint32(aE-14){ad=N
goto o
}
bk=1
switch bj-43{case 0:bl=bk
goto p
default:case 2:goto S
}
bm=N-1
bn=aE
bo=bk
T:bp=0
bq=bn-48
if uint32(bq)<=9{goto U
}
aG=bp
V:if bo!=0{goto W
}
bw=aG
X:ae=w
Y:bx=ae+1
dc=int32(*_u8(a,uint32(ae+Z)))
if 9<uint32((dc-48)&255){goto Z
}
if uint32(ae)<uint32(A){ae=bx
goto Y
}
Z:o=bw
O=bx-1
h:switch s&255+ -64{case 0,24,56:goto aa
case 1,8,26,33,40:goto ab
default:case 3,9,35,41:goto ac
case 5,7,37,39:goto ad
case 10,16:goto ae
case 12,19,44,51:goto q
case 14,22,46,54:goto af
case 17,49:goto r
case 36,38:goto s
}
Fn11415(m,j)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
Fn11415(m,k)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
Fn11415(m,h)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
*_i32(a,uint32(b)+192)=s
Fn13880(m,8984239,b+192)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
goto c
ag:aI=B
P=bE
goto E
O:w=ab
x=1
ac=2
F=aD
goto g
Q:w=L+2
x=0
ac=1
F=aD
goto g
P:bf=0
w=L+2
x=bf
ac=bf
F=60
goto g
R:o= -1
O=w+1
goto h
p:da=int32(*_i8(a,uint32(N)))
bm=N
bn=da
bo=bl
goto T
S:bl=0
goto p
U:aF=bm+1
br=bq
bs=bp
ah:bt=10
bu=bs*bt-br
db=int32(*_i8(a,uint32(aF)))
bv=db-48
if uint32(bv)<uint32(bt){aF=aF+1
br=bv
bs=bu
goto ah
}
aG=bu
goto V
W:bw=0-aG
goto X
f: *_u8(a,uint32(j+aa))=uint8(s)
bD=aa<<2
*_i32(a,uint32(k+bD))=D
*_i32(a,uint32(bD+h))=ac
bE=aa+1
if uint32(O)<uint32(A){L=O
n=B
aa=bE
goto N
}
goto ag
e:Fn11415(m,j)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
Fn11415(m,k)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
Fn11415(m,h)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
*_i32(a,uint32(b)+272)=s
Fn13880(m,8536369,b+272)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
goto c
s:if o<0{goto ai
}
ai=o
aj:if ai^2147483647<n{goto e
}
bC=n+ai
if bC<=r{B=bC
D=ai
goto f
}
goto e
ad:if x!=0{goto s
}
Fn11415(m,j)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
Fn11415(m,k)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
Fn11415(m,h)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
*_i32(a,uint32(b)+340)=s
*_i32(a,uint32(b)+336)=F
Fn13880(m,8545983,b+336)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
goto c
ac:if x==0{goto ak
}
if o<0{goto al
}
ah=o
am:if ah^2147483647<n{goto e
}
bB=n+ah
if r<bB{goto e
}
B=bB
D=ah
goto f
q:if o<0{goto an
}
ag=o
ao:if ag^2147483647<n{goto e
}
bA=n+ag
if bA<=r{B=bA
D=ag
goto f
}
goto e
af:if x!=0{goto q
}
Fn11415(m,j)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
Fn11415(m,k)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
Fn11415(m,h)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
*_i32(a,uint32(b)+308)=s
*_i32(a,uint32(b)+304)=F
Fn13880(m,8545983,b+304)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
goto c
r:if o<0{goto ap
}
af=o
aq:if af^2147483647<n{goto e
}
bz=n+af
if bz<=r{B=bz
D=af
goto f
}
goto e
ae:if x!=0{goto r
}
Fn11415(m,j)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
Fn11415(m,k)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
Fn11415(m,h)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
*_i32(a,uint32(b)+292)=s
*_i32(a,uint32(b)+288)=F
Fn13880(m,8545983,b+288)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
goto c
ab:if x==0{goto ar
}
if r<=n{goto as
}
if o<0{goto at
}
by=o
au:B=n+1
D=by
goto f
aa:if x==0{goto av
}
if 0<=o{B=n
D=o
goto f
}
*_i32(a,uint32(b)+208)=s
Fn10898(m,0,2,9050644,b+208)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
B=n
D=1
goto f
av:Fn11415(m,j)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
Fn11415(m,k)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
Fn11415(m,h)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
*_i32(a,uint32(b)+224)=s
Fn13880(m,9575441,b+224)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto c
ar:Fn11415(m,j)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
Fn11415(m,k)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
Fn11415(m,h)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
*_i32(a,uint32(b)+256)=s
Fn13880(m,9575441,b+256)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
goto c
as:Fn11415(m,j)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
Fn11415(m,k)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
Fn11415(m,h)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
*_i32(a,uint32(b)+240)=s
Fn13880(m,8536805,b+240)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
goto c
at:aH=t+n<<4
dq=int32(*_u8(a,uint32(aH)+8))
if dq==6{goto t
}
dr=Fn13648(m,aH)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if dr!=0{goto t
}
Fn11415(m,j)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
Fn11415(m,k)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
Fn11415(m,h)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
goto c
t:dw= *_i32(a,uint32(aH))
dx= *_i32(a,uint32(dw)+16)
by=dx+base.B2i32(s==90)
goto au
ap:af=r-n
goto aq
an:ag=r-n
goto ao
ak:Fn11415(m,j)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
Fn11415(m,k)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
Fn11415(m,h)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
*_i32(a,uint32(b)+320)=s
Fn13880(m,9575441,b+320)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
goto c
al:ah=r-n
goto am
ai:ai=r-n
goto aj
F: *_i32(a,uint32(b)+176)=r-aI
Fn10898(m,0,2,9045621,b+176)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
goto G
H:bF=0
l=bF
aJ=aj
aK=bF
aL=k
aw:i= *_i32(a,uint32(aL))
y=int32(*_u8(a,uint32(aK+j)))
switch y+ -64{case 0:goto ax
case 1,3,26,33,35,56:goto ay
default:q=l
case 5,36,37:goto az
case 7,38,39:goto aA
case 8,40:goto aB
case 9,41:goto aC
case 10,16,17,49:goto aD
case 12,14,22,44:goto aE
case 19,46,51,54:goto aF
case 24:goto aG
}
d:if q<aJ{goto aH
}
aN=q
aI:bL=aK+1
if P!=bL{l=q
aJ=aN
aK=bL
aL=aL+4
goto aw
}
aO=aN
goto I
ax:q=i
goto d
aG:bJ=l-i
if 0<=bJ{q=bJ
goto d
}
*_i32(a,uint32(b)+160)=88
bK=0
Fn10898(m,bK,2,8849061,b+160)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
q=bK
goto d
az:if 0<=i{goto aJ
}
aK:Fn11415(m,j)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
Fn11415(m,k)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
Fn11415(m,h)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
*_i32(a,uint32(b)+144)=y
Fn13880(m,8848074,b+144)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
goto c
aA:if 0<=i{goto aL
}
aM:Fn11415(m,j)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
Fn11415(m,k)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
Fn11415(m,h)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
*_i32(a,uint32(b)+128)=y
Fn13880(m,8848074,b+128)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
goto c
aD:if 0<=i{goto aN
}
aO:Fn11415(m,j)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
Fn11415(m,k)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
Fn11415(m,h)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
*_i32(a,uint32(b)+112)=y
Fn13880(m,8848074,b+112)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
goto c
aE:if 0<=i{goto aP
}
aQ:Fn11415(m,j)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
Fn11415(m,k)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
Fn11415(m,h)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
*_i32(a,uint32(b)+96)=y
Fn13880(m,8848074,b+96)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
goto c
aC:if 0<=i{goto aR
}
aS:Fn11415(m,j)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
Fn11415(m,k)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
Fn11415(m,h)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
*_i32(a,uint32(b)+80)=y
Fn13880(m,8848074,b+80)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
goto c
aF:if 0<=i{goto aT
}
aU:Fn11415(m,j)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
Fn11415(m,k)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
Fn11415(m,h)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
*_i32(a,uint32(b)+64)=y
Fn13880(m,8848074,b- -64)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
goto c
ay:bI=0
if base.B2i32(bI<=i)&base.B2i32(i<=l^2147483647)==bI{goto aV
}
q=l+i
goto d
aB:bG=base.I32_div_s(i,int32(2))
aM=bG+(i-bG<<1)
bH=0
if base.B2i32(bH<=aM)&base.B2i32(aM<=l^2147483647)!=bH{q=l+aM
goto d
}
Fn11415(m,j)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
Fn11415(m,k)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
Fn11415(m,h)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
*_i32(a,uint32(b)+32)=y
Fn13880(m,8848074,b+32)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
goto c
aV:Fn11415(m,j)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
Fn11415(m,k)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
Fn11415(m,h)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
*_i32(a,uint32(b)+48)=y
Fn13880(m,8848074,b+48)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto c
aW:q=i<<1+l
goto d
aT:if uint32(i)<=uint32(int32(uint32(l^2147483646)>>1)){goto aW
}
goto aU
aX:q=i<<2+l
goto d
aR:if uint32(i)<=uint32(int32(uint32(l^2147483644)>>2)){goto aX
}
goto aS
aY:q=i<<2+l
goto d
aP:if uint32(i)<=uint32(int32(uint32(l^2147483644)>>2)){goto aY
}
goto aQ
aZ:q=i<<3+l
goto d
aN:if uint32(i)<=uint32(int32(uint32(l^2147483640)>>3)){goto aZ
}
goto aO
a0:q=i<<2+l
goto d
aL:if uint32(i)<=uint32(int32(uint32(l^2147483644)>>2)){goto a0
}
goto aM
a1:q=i<<3+l
goto d
aJ:if uint32(i)<=uint32(int32(uint32(l^2147483640)>>3)){goto a1
}
goto aK
aH:aN=aJ
goto aI
J:p=E+20
bM=0
f=aj
d=bM
ak=bM
a2:G=ak<<2
c= *_i32(a,uint32(k+G))
al=0
z=int32(*_u8(a,uint32(j+ak)))
switch z+ -64{case 0:goto a3
case 1,33:aP=c
goto u
default:e=f
g=d
case 3,35:goto a4
case 5,36,37:goto a5
case 7,38,39:goto a6
case 8,40:goto a7
case 9,41:goto a8
case 10:a6=al
goto i
case 12,44:goto a9
case 14:a4=al
goto j
case 16:goto ba
case 17,49:goto bb
case 19,51:goto bc
case 22:goto bd
case 24:goto be
case 26:goto bf
case 46:a1=al
goto k
case 54:goto bg
case 56:goto bh
}
b:cE=ak+1
if cE!=P{f=e
d=g
ak=cE
goto a2
}
a9=e
goto K
a3:if c<=f{goto v
}
cD=c-f
if cD==0{goto v
}
base.MemoryFill(m,f+p,int32(0),cD)
v:e=c
g=d
goto b
be:cA=f-c
cB=0
if cB<cA{goto bi
}
cC=cB
bj:e=cC
g=d
goto b
bh:if c!=0{goto bk
}
bl:e=f+c
g=d
goto b
a5:if c<=0{e=f
g=d
goto b
}
au=f
cu=c
X=t+d<<4
bm:e2=int32(*_u8(a,uint32(X+8)))
if e2==5{goto bn
}
fl=Fn13654(m,X)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
aw=fl
bo:if base.B2i32(z==101)==0{goto bp
}
bq: *_f64(a,uint32(au+p))=aw
w:cy=au+8
cz=cu-1
if cz!=0{au=cy
cu=cz
X=X+16
goto bm
}
e=cy
g=c+d
goto b
a6:if c<=0{e=f
g=d
goto b
}
at=f
cn=c
W=t+d<<4
br:e0=int32(*_u8(a,uint32(W+8)))
if e0==5{goto bs
}
fj=Fn13654(m,W)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
cY=fj
bt:ba=base.F32_demote_f64(cY)
if base.B2i32(z==103)==0{goto bu
}
bv: *_f32(a,uint32(at+p))=ba
x:cs=at+4
ct=cn-1
if ct!=0{at=cs
cn=ct
W=W+16
goto br
}
e=cs
g=c+d
goto b
i:if c<=0{e=f
g=d
goto b
}
a7=f
ck=c
V=t+d<<4
bw:eY=int32(*_u8(a,uint32(V+8)))
if eY==4{goto bx
}
fh=Fn13641(m,V,0)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
u=fh
by:cJ=56
cK=65280
cL=40
cM=16711680
cN=24
cO=4278190080
cP=8
if a6!=0{goto bz
}
cQ=u<<(uint(cJ)%64)|u&cK<<(uint(cL)%64)|(u&cM<<(uint(cN)%64)|u&cO<<(uint(cP)%64))|(int64(uint64(u)>>(uint(cP)%64))&cO|int64(uint64(u)>>(uint(cN)%64))&cM|(int64(uint64(u)>>(uint(cL)%64))&cK|int64(uint64(u)>>(uint(cJ)%64))))
bA: *_i64(a,uint32(a7+p))=cQ
cl=a7+8
cm=ck-1
if cm!=0{a7=cl
ck=cm
V=V+16
goto bw
}
e=cl
g=c+d
goto b
bb:eX= *_i32(a,uint32(h+G))
a6=base.B2i32(eX&-3==0)
goto i
ba:a6=1
goto i
j:if c<=0{e=f
g=d
goto b
}
a5=f
ch=c
U=t+d<<4
bB:eV=int32(*_u8(a,uint32(U+8)))
if eV==4{goto bC
}
ff=Fn13641(m,U,0)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
K=ff
bD:if a4!=0{goto bE
}
cI=int64(uint64(K<<56|K&65280<<40|(K&16711680<<24|K&4278190080<<8))>>32)
bF: *_u32(a,uint32(a5+p))=uint32(cI)
ci=a5+4
cj=ch-1
if cj!=0{a5=ci
ch=cj
U=U+16
goto bB
}
e=ci
g=c+d
goto b
a9:eU= *_i32(a,uint32(h+G))
a4=base.B2i32(eU&-3==0)
goto j
bd:a4=1
goto j
a8:if c<=0{e=f
g=d
goto b
}
a3=f
ce=c
T=t+d<<4
bG:eS=int32(*_u8(a,uint32(T+8)))
if eS==4{goto bH
}
fd=Fn13641(m,T,0)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
cH=fd
bI: *_u32(a,uint32(a3+p))=uint32(cH)
cf=a3+4
cg=ce-1
if cg!=0{a3=cf
ce=cg
T=T+16
goto bG
}
e=cf
g=c+d
goto b
k:if c<=0{e=f
g=d
goto b
}
a2=f
cb=c
S=t+d<<4
bJ:eQ=int32(*_u8(a,uint32(S+8)))
if eQ==4{goto bK
}
fb=Fn13641(m,S,0)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
av=fb
bL:if a1!=0{goto bM
}
cG=int64(uint64(av<<56|av&65280<<40)>>48)
bN: *_u16(a,uint32(a2+p))=uint16(cG)
cc=a2+2
cd=cb-1
if cd!=0{a2=cc
cb=cd
S=S+16
goto bJ
}
e=cc
g=c+d
goto b
bc:eP= *_i32(a,uint32(h+G))
a1=base.B2i32(eP&-3==0)
goto k
bg:a1=1
goto k
a4:if c<=0{e=f
g=d
goto b
}
a0=f
b7=c
R=t+d<<4
bO:eN=int32(*_u8(a,uint32(R+8)))
if eN==4{goto bP
}
e9=Fn13641(m,R,0)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
cF=e9
bQ: *_u8(a,uint32(a0+p))=uint8(cF)
b8=1
b9=a0+b8
ca=b7-b8
if ca!=0{a0=b9
b7=ca
R=R+16
goto bO
}
e=b9
g=c+d
goto b
a7:aT=t+d<<4
eB=int32(*_u8(a,uint32(aT)+8))
if eB==6{goto bR
}
bV=Fn13655(m,aT)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
I=bV
ao=bV
bS:bW=base.I32_extend8_s(z)
eE= *_i32(a,uint32(ao)+16)
if uint32(eE)<uint32(c){goto bT
}
aU=c
bU:if 0<aU{goto bV
}
Q=f
bW:as=d+1
if I==0{e=Q
g=as
goto b
}
eK=int32(*_u8(a,uint32(I)+4))
if eK&64!=0{e=Q
g=as
goto b
}
eL= *_i32(a,uint32(I))
b6=eL-1
*_i32(a,uint32(I))=b6
if b6!=0{e=Q
g=as
goto b
}
Fn11415(m,I)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
e=Q
g=as
goto b
u:aQ=t+d<<4
ev=int32(*_u8(a,uint32(aQ)+8))
if ev==6{goto bX
}
bP=Fn13655(m,aQ)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
H=bP
aR=bP
bY:bQ=f+p
if c!=0{goto bZ
}
b0:bT= *_i32(a,uint32(aR)+16)
if uint32(bT)<uint32(aP){goto b1
}
aS=aP
b2:if aS!=0{goto b3
}
b4:am=d+1
an=f+c
if H==0{e=an
g=am
goto b
}
ey=int32(*_u8(a,uint32(H)+4))
if ey&64!=0{e=an
g=am
goto b
}
ez= *_i32(a,uint32(H))
bU=ez-1
*_i32(a,uint32(H))=bU
if bU!=0{e=an
g=am
goto b
}
Fn11415(m,H)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
e=an
g=am
goto b
bf:bN=1
if c<=bN{goto b5
}
bO=c
b6:aP=bO-1
goto u
b5:bO=bN
goto b6
bX:ew= *_i32(a,uint32(aQ))
H=al
aR=ew
goto bY
bZ:if z!=90{goto b7
}
bR=0
b8:if z!=97{goto b9
}
bS=0
ca:base.MemoryFill(m,bQ,bS,c)
goto b0
b7:bR=32
goto b8
b9:bS=bR
goto ca
b1:aS=bT
goto b2
b3:base.MemoryCopy(m,bQ,aR+20,aS)
goto b4
bR:eC= *_i32(a,uint32(aT))
I=0
ao=eC
goto bS
bT: *_i32(a,uint32(b)+16)=bW
Fn10898(m,0,2,8848811,b+16)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
eG= *_i32(a,uint32(ao)+16)
aU=eG
goto bU
bV:if z!=104{goto cb
}
bX=0
cc:aV=1
aW=ao+20
aX=bX
ap=f-aV
bY=aV
bZ=aU+aV
cd:J=int32(*_i8(a,uint32(aW)))
b0=J-48
if uint32(b0&255)<10{aq=b0
goto l
}
if uint32((J-65)&255)<=5{goto ce
}
if uint32((J-97)&255)<=5{goto cf
}
*_i32(a,uint32(b)+4)=J
*_i32(a,uint32(b))=bW
b1=0
Fn10898(m,b1,2,9135946,b)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
aq=b1
l:if bY==0{goto cg
}
aY=0
b2=ap+1
*_u8(a,uint32(p+b2))=uint8(aY)
ar=b2
b3=aY
b4=aY
ch:aZ=1
eJ=int32(int64(b4)|int64(aq<<(uint(aX)%32)))
*_u8(a,uint32(ar+p))=uint8(eJ)
b5=bZ-aZ
if uint32(aZ)<uint32(b5){aW=aW+aZ
aX=aX^4
ap=ar
bY=b3
bZ=b5
goto cd
}
Q=ar+1
goto bW
cb:bX=4
goto cc
ce:aq=J-55
goto l
cf:aq=J-87
goto l
cg:eI=int32(*_u8(a,uint32(ap+p)))
ar=ap
b3=1
b4=eI
goto ch
bP:e8= *_i64(a,uint32(R))
cF=e8
goto bQ
bK:fa= *_i64(a,uint32(S))
av=fa
goto bL
bM:cG=av
goto bN
bH:fc= *_i64(a,uint32(T))
cH=fc
goto bI
bC:fe= *_i64(a,uint32(U))
K=fe
goto bD
bE:cI=K
goto bF
bx:fg= *_i64(a,uint32(V))
u=fg
goto by
bz:cQ=u
goto bA
bs:fi= *_f64(a,uint32(W))
cY=fi
goto bt
ci:cp=at+p
cq=0
if base.B2i32(base.B2i32(z==71)==cq)&base.B2i32(co!=1)==cq{goto cj
}
*_f32(a,uint32(cp))=ba
goto x
bu:co= *_i32(a,uint32(h+G))
if co!=0{goto ci
}
goto bv
cj:a8=base.I32_reinterpret_f32(ba)
cr=8
*_i32(a,uint32(cp))=int32(uint32((a8^base.I32_rotr(a8,int32(16)))&-16711936)>>(uint(cr)%32))^base.I32_rotr(a8,cr)
goto x
bn:fk= *_f64(a,uint32(X))
aw=fk
goto bo
ck:cw=au+p
cx=0
if base.B2i32(base.B2i32(z==69)==cx)&base.B2i32(cv!=1)==cx{goto cl
}
*_f64(a,uint32(cw))=aw
goto w
bp:cv= *_i32(a,uint32(h+G))
if cv!=0{goto ck
}
goto bq
cl:C=base.I64_reinterpret_f64(aw)
cR=56
cS=65280
cT=40
cU=16711680
cV=24
cW=4278190080
cX=8
*_i64(a,uint32(cw))=C<<(uint(cR)%64)|C&cS<<(uint(cT)%64)|(C&cU<<(uint(cV)%64)|C&cW<<(uint(cX)%64))|(int64(uint64(C)>>(uint(cX)%64))&cW|int64(uint64(C)>>(uint(cV)%64))&cU|(int64(uint64(C)>>(uint(cT)%64))&cS|int64(uint64(C)>>(uint(cR)%64))))
goto w
bk:base.MemoryFill(m,f+p,int32(0),c)
goto bl
bi:cC=cA
goto bj
}
func Fn9931(m*base.Module,l0 int32,l1 int32){a:=m.M
var d2,d3,d4,b,bC,bD,d5,bE,an,d6,bF,bG,d7,bH,bI,bJ int32
var bK,d8,bL,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,ek,el int32
var em,en,eo,ep,eq,er,es,et,eu,ev,ew,ex,ey,ez,eA,eB int32
var eC,eD,eE,eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO,eP,eQ,eR int32
var eS,eT,eU,eV,eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5,e6,e7 int32
var e8,e9,fa,fb,fc,fd,fe,bM,ff,ao,bN,fg,fh,fi,bO,fj int32
var bP,bQ,fk,fl,fm,fn,fo,fp,fq,fr,fs,bR,bS,ft,fu,fv int32
var fw,fx,E,F,bT,ap,fy,aq,bU,ar,as,fz,bV,fA,bW,p int32
var at,bX,bY,bZ,fB,au,b0,fC,fD,fE,fF,fG,fH,fI,b1,b2 int32
var fJ,fK,fL,fM,q,fN,fO,fP,fQ,fR,fS,fT,b3,fU,fV,b4 int32
var fW,fX,b5,fY,fZ,b6,f0,f1,b7,f2,f3,b8,f4,f5,b9,f6 int32
var f7,f8,f9,ga,gb,av,ca,gc,gd,ge,gf,gg,gh,gi,cb,cc int32
var gj,g,gk,gl,gm,gn,gp,gq,gr,gs,gt,cd,gu,gv,ce,gw int32
var gx,cf,gy,gz,cg,gA,gB,ch,gC,gD,ci,gE,gF,cj,gG,gH int32
var gI,aw,gJ,gK,f,gL,gM,gN,gO,ck,cl,cm,ax,h,ay,r int32
var cn,az,co,cp,G,H,cq,cr,gP,cs,I,J,ct,aA,gQ,aB int32
var cu,aC,aD,gR,cv,gS,cw,s,aE,cx,gT,K,L,cy,aF,gU int32
var aG,cz,aH,aI,gV,cA,gW,cB,t,aJ,cC,gX,gY,cD,cE,cF int32
var aK,i,aL,u,cG,aM,cH,cI,N,O,cJ,cK,gZ,g0,g1,g2 int32
var g3,g4,g5,cL,P,cM,cN,cO,g6,g7,e,g8,g9,ha,hb,cP int32
var cQ,cR,aN,j,aO,v,cS,aP,cT,cU,Q,R,cV,cW,hc,cX int32
var S,T,cY,aQ,hd,aR,cZ,aS,aT,he,c0,hf,c1,w,aU,c2 int32
var hg,U,V,c3,aV,hh,aW,c4,aX,aY,hi,c5,hj,c6,x,aZ int32
var c7,hk,hl,c8,c9,da,a0,k,a1,y,db,a2,dc,dd,W,X int32
var de,df,hm,hn,ho,hp,hq,hr,hs,ht,hu,hv,hw,hx,hy,hz int32
var hA,hB,hC,dg,dh,hD,di,dj,hE,dk,dl,hF,hG,c,hH,hI int32
var hJ,hK,hL,a3,hM,dm,a4,dn,Y,Z,do,hN,hO,dp,a5,dq int32
var a6,aa,hP,a7,dr,hQ,ds,hR,hS,hT,hU,hV,hW,a8,dt,hX int32
var hY,ab,du,hZ,d,h0,a9,dv,dw,ba,l,bb,z,dx,bc,dy int32
var dz,ac,ad,dA,dB,h1,h2,h3,h4,h5,h6,dC,h7,h8,h9,ia int32
var ib,ic,id,ie,ig,ih,ii,bd,ij,ik,ae,af,dD,be,il,bf int32
var dE,bg,bh,im,dF,in,dG,A,bi,io,ip,iq,ir,is,ag,it int32
var bj,dH,dI,bk,n,bl,B,dJ,bm,dK,dL,ah,ai,dM,dN,iu int32
var iv,iw,ix,iy,iz,iA,iB,iC,iD,aj,ak,dO,bn,iE,bo,dP int32
var bp,bq,iF,dQ,iG,dR,C,br,bs,iH,iI,iJ,iK,iL,dS,iM int32
var iN,iO,iP,iQ,dT,iR,iS,iT,iU,iV,iW,iX,iY,iZ,i0,i1 int32
var i2,i3,al,am,dU,bt,i4,bu,dV,bv,bw,i5,dW,i6,dX,D int32
var bx,i7,i8,i9,ja,jb,jc,jd,je,jf,dY,jg,jh,ji,jj,o int32
var jk,jl,jm,jn,dZ,jo,jp,by,jq,jr,bz,js,jt,bA,ju,jv int32
var bB,jw,jx,d0,jy,jz,jA,jB,jC int32
var jD,d1,jE,jF,jG int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ea,ec,ee,eg,ei,ek,em,eo,eq,es,eu,ew,ey,eA,eC,eE
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=eG,eI,eK,eM,eO,eQ,eS,eU,eW,eY,e0,e2,e4,e6,e8,fa
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=fh,fl,fo,fq,fv,fL,f8,ga,gk,gN,g2,ha,hp,hL,h3,h5
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=h8,id,ig,ip,iw,iz,iC,iI,iK,iN,iP,iS,iX,iZ,i8,jb
_,_,_=je,ji,jD
d2=m.G0
d3=m.G4
if d2-d3<65536{goto N
}
d4=m.G0
b=d4-768
m.G0=b
bC= *_i32(a,uint32(l0)+28)
if 2<=uint32(bC){goto O
}
if bC==0{goto y
}
an=l0+48
d6=int32(*_u8(a,uint32(l0)+56))
if d6==6{goto P
}
bF=1
bG=Fn11520(m,an,bF)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
if bG!=0{o=bG
goto z
}
bH=9
bI=an
bJ=bF
bK=4
Q:Fn11503(m,bH,bJ,0,bK,bI)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
b:m.G0=b+768
return
N:base.Wasm_trap_unreachable()
for{}
z:jk= *_i32(a,uint32(o)+16)
switch jk-4{case 0:goto R
default:case 11:goto S
}
A: *_i32(a,uint32(b)+752)=o+20
Fn10898(m,0,2,8953785,b+752)
a=m.M
jC=m.ExcPending
if jC!=0{goto a
}
goto b
y:d9= *(*int32)(unsafe.Add(a,_consts[102]))
if d9==0{goto T
}
U:Fn9929(m)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
Fn9005(m)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
fe= *(*int32)(unsafe.Add(a,_consts[102]))
if fe!=0{goto V
}
bM=3
W:Fn9019(m,bM,8836903)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
ao= *(*int32)(unsafe.Add(a,_consts[103]))
if ao==0{goto B
}
bN= *_i32(a,uint32(ao))
if bN==0{goto B
}
fg= *(*int32)(unsafe.Add(a,_consts[102]))
if fg==0{goto X
}
bP=ao
bQ=bN
Y:fk= *_i32(a,uint32(bP)+8)
fl=Fn10962(m,fk,bQ)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
C:Fn9008(m)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
bR= *(*int32)(unsafe.Add(a,_consts[104]))
if bR&4!=0{goto Z
}
aw=bR
aa:if aw&16!=0{goto ab
}
cL=aw
ac:if cL&32!=0{goto ad
}
ae:Fn9005(m)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
Fn9019(m,2,9240020)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
Fn9019(m,2,8730019)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
*_i32(a,uint32(b)+144)=9529283
hv= *(*int32)(unsafe.Add(a,_consts[105]))
*_i32(a,uint32(b)+148)=hv
Fn9007(m,2,b+144)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
*_i32(a,uint32(b)+128)=9529302
hx= *(*int32)(unsafe.Add(a,_consts[106]))
*_i32(a,uint32(b)+132)=hx
Fn9007(m,2,b+128)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
*_i32(a,uint32(b)+116)=8699616
*_i32(a,uint32(b)+112)=9013100
Fn9007(m,2,b+112)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
*_i32(a,uint32(b)+100)=9065878
*_i32(a,uint32(b)+96)=8398360
Fn9007(m,2,b+96)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
Fn9019(m,2,8575748)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
*_i32(a,uint32(b)+84)=8662101
*_i32(a,uint32(b)+80)=8828252
Fn9007(m,2,b+80)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
*_i32(a,uint32(b)+64)=8947847
dg= *(*int32)(unsafe.Add(a,_consts[107]))
if dg!=0{goto af
}
dh=9529276
ag: *_i32(a,uint32(b)+68)=dh
Fn9007(m,2,b- -64)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
*_i32(a,uint32(b)+48)=8592328
di= *(*int32)(unsafe.Add(a,_consts[108]))
if di!=0{goto ah
}
dj=9529276
ai: *_i32(a,uint32(b)+52)=dj
Fn9007(m,2,b+48)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
*_i32(a,uint32(b)+32)=9047439
dk= *(*int32)(unsafe.Add(a,_consts[109]))
if dk!=0{goto aj
}
dl=9529276
ak: *_i32(a,uint32(b)+36)=dl
Fn9007(m,2,b+32)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
Fn9008(m)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
c=Fn11437(m)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
*_i32(a,uint32(c)+16)=6
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
hI=0
*_u8(a,uint32(c)+26)=uint8(hI)
hJ= *(*int32)(unsafe.Add(a,_consts[110]))
*_i32(a,uint32(c)+20)=hJ
hK=int32(*(*uint16)(unsafe.Add(a,_consts[111])))
*_u16(a,uint32(c)+24)=uint16(hK)
hL=28088176
jD=Fn13772(m,c)
a=m.M
d1= *_i64(a,uint32(c)+8)
a3= *(*int32)(unsafe.Add(a,_consts[112]))
hM= *(*int32)(unsafe.Add(a,_consts[113]))
dm= *_i32(a,uint32(a3+(hM|base.I32_wrap_i64(d1))<<2))
if dm== -1{goto al
}
a4=dm+a3
dn= *_i32(a,uint32(a4)+24)
if dn==c{a6=a4
goto D
}
Y=a4
Z=dn
am:jE= *_i64(a,uint32(Y)+16)
if jE!=d1{goto n
}
if Z==0{goto n
}
do= *_i32(a,uint32(Z)+16)
hN= *_i32(a,uint32(c)+16)
if do!=hN{goto n
}
hO=Fn37983(m,Z+20,c+20,do)
a=m.M
if hO==0{a6=Y
goto D
}
n:dp= *_i32(a,uint32(Y)+12)
if dp== -1{goto an
}
a5=dp+a3
dq= *_i32(a,uint32(a5)+24)
if dq!=c{Y=a5
Z=dq
goto am
}
a6=a5
D:aa=a6
E:if aa!=0{goto ao
}
a7=0
ap:dr= *_i32(a,uint32(c)+4)
if dr&64!=0{goto o
}
hQ= *_i32(a,uint32(c))
ds=hQ-1
*_i32(a,uint32(c))=ds
if ds!=0{goto o
}
if dr&128!=0{goto aq
}
Fn11415(m,c)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
o:if a7!=0{goto ar
}
as:jh= *(*int32)(unsafe.Add(a,_consts[102]))
if jh!=0{goto b
}
ji=Fn10962(m,9338785,20)
a=m.M
jj=m.ExcPending
if jj!=0{goto a
}
goto b
P:bL= *_i32(a,uint32(an))
if bL!=0{o=bL
goto z
}
goto y
O:bD=1
Fn11502(m,0,bD)
a=m.M
d5=m.ExcPending
if d5==0{bE=0
bH=bD
bI=bE
bJ=0
bK=bE
goto Q
}
a:return
T:ea=Fn10962(m,9791014,94)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
ec=Fn10962(m,9358159,43)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
ee=Fn10962(m,9783848,7)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
eg=Fn10962(m,9790961,24)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
ei=Fn10962(m,9718877,69)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek=Fn10962(m,9719261,41)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
em=Fn10962(m,9719189,71)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
eo=Fn10962(m,9719708,163)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
eq=Fn10962(m,9718686,30)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
es=Fn10962(m,9718633,52)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
eu=Fn10962(m,9718490,44)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
ew=Fn10962(m,9718947,130)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
ey=Fn10962(m,9718275,52)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
eA=Fn10962(m,9720000,22)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
eC=Fn10962(m,9719977,22)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
eE=Fn10962(m,9718609,23)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
eG=Fn10962(m,9719455,65)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
eI=Fn10962(m,9719570,51)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
eK=Fn10962(m,9719303,88)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
eM=Fn10962(m,9718779,97)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
eO=Fn10962(m,9719622,20)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
eQ=Fn10962(m,9718717,61)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
eS=Fn10962(m,9719643,32)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
eU=Fn10962(m,9719676,31)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
eW=Fn10962(m,9718422,67)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
eY=Fn10962(m,9783779,9)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
e0=Fn10962(m,9605968,14)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
e2=Fn10962(m,8438485,15)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
e4=Fn10962(m,9342214,8)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
e6=Fn10962(m,9357862,59)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
e8=Fn10962(m,9783856,8)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
fa=Fn10962(m,9790986,27)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
goto U
V:bM=2
goto W
B:fn= *(*int32)(unsafe.Add(a,_consts[102]))
if fn==0{goto at
}
fq=Fn10962(m,9731649,12)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
goto C
X:fh=Fn10962(m,9778287,61)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
bO= *(*int32)(unsafe.Add(a,_consts[103]))
fj= *_i32(a,uint32(bO))
bP=bO
bQ=fj
goto Y
at:fo=Fn10962(m,9779541,52)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
goto C
Z:bS=int32(*(*uint8)(unsafe.Add(a,_consts[114])))
Fn9005(m)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
fu= *(*int32)(unsafe.Add(a,_consts[102]))
if fu==0{goto au
}
Fn9019(m,2,8855332)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
if bS&1!=0{goto av
}
ga=Fn10962(m,9757325,23)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
aw:av= *(*int32)(unsafe.Add(a,_consts[115]))
if av==0{goto F
}
ca= *(*int32)(unsafe.Add(a,_consts[116]))
gc= *(*int32)(unsafe.Add(a,_consts[117]))
gd=int32(*_u8(a,uint32(gc)))
if gd==0{goto ax
}
*_i32(a,uint32(b)+740)=ca
*_i32(a,uint32(b)+736)=av
Fn9004(m,9770297,b+736)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
gg= *(*int32)(unsafe.Add(a,_consts[117]))
*_i32(a,uint32(b)+720)=gg
Fn9004(m,9739863,b+720)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
F:gi=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if gi==1{goto ay
}
g= *(*int32)(unsafe.Add(a,_consts[119]))
if g==0{goto c
}
gk=Fn10962(m,9731174,15)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
gm= *_i32(a,uint32(g))
*_i32(a,uint32(b)+688)=gm
Fn9004(m,9772653,b+688)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
gp= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b)+672)=gp
Fn9004(m,9772690,b+672)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
gr= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+656)=gr
Fn9004(m,9772673,b+656)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
gt= *_i32(a,uint32(g)+12)
if gt!=0{goto az
}
cd=8707334
aA: *_i32(a,uint32(b)+640)=cd
Fn9004(m,9739757,b+640)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
gv= *_i32(a,uint32(g)+16)
if gv!=0{goto aB
}
ce=8707334
aC: *_i32(a,uint32(b)+624)=ce
Fn9004(m,9739787,b+624)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
gx= *(*int32)(unsafe.Add(a,_consts[120]))
if gx!=0{goto aD
}
cf=8707334
aE: *_i32(a,uint32(b)+608)=cf
Fn9004(m,9739668,b+608)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
gz= *(*int32)(unsafe.Add(a,_consts[121]))
if gz!=0{goto aF
}
cg=8707334
aG: *_i32(a,uint32(b)+592)=cg
Fn9004(m,9739640,b+592)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
gB= *(*int32)(unsafe.Add(a,_consts[122]))
if gB!=0{goto aH
}
ch=8707334
aI: *_i32(a,uint32(b)+576)=ch
Fn9004(m,9739689,b+576)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
gD= *(*int32)(unsafe.Add(a,_consts[123]))
if gD!=0{goto aJ
}
ci=8707334
aK: *_i32(a,uint32(b)+560)=ci
Fn9004(m,9739716,b+560)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
gF= *(*int32)(unsafe.Add(a,_consts[124]))
if gF!=0{goto aL
}
cj=8707334
aM: *_i32(a,uint32(b)+544)=cj
Fn9004(m,9739814,b+544)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
c:Fn9008(m)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
gI= *(*int32)(unsafe.Add(a,_consts[104]))
aw=gI
goto aa
au:fv=Fn10962(m,9778147,68)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
fx=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
E=9294394
F=0
Fn37763(m)
a=m.M
bT=Fn37989(m,E,61)
a=m.M
if E==bT{goto aN
}
ap=bT-E
fy=int32(*_u8(a,uint32(ap)+uint32(_consts[125])))
if fy!=0{p=F
goto e
}
aq= *(*int32)(unsafe.Add(a,_consts[126]))
if aq==0{p=F
goto e
}
bU= *_i32(a,uint32(aq))
if bU==0{p=F
goto e
}
ar=bU
as=aq+4
aO:fz=Fn38000(m,E,ar,ap)
a=m.M
if fz==0{goto aP
}
aQ:bW= *_i32(a,uint32(as))
if bW!=0{ar=bW
as=as+4
goto aO
}
p=F
e:at=p
aR:if at!=0{goto aS
}
bX=9437124
aT: *_i32(a,uint32(b)+516)=bX
if fx!=0{goto aU
}
bY=8876469
aV:if bS&1!=0{goto aW
}
bZ=bY
aX: *_i32(a,uint32(b)+512)=bZ
Fn9004(m,9780705,b+512)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
au= *(*int32)(unsafe.Add(a,_consts[115]))
if au==0{goto G
}
b0= *(*int32)(unsafe.Add(a,_consts[116]))
fC= *(*int32)(unsafe.Add(a,_consts[117]))
fD=int32(*_u8(a,uint32(fC)))
if fD==0{goto aY
}
*_i32(a,uint32(b)+500)=b0
*_i32(a,uint32(b)+496)=au
Fn9004(m,9782519,b+496)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
fG= *(*int32)(unsafe.Add(a,_consts[117]))
*_i32(a,uint32(b)+480)=fG
Fn9004(m,9782171,b+480)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
G:fI=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if fI==1{goto aZ
}
fK= *(*int32)(unsafe.Add(a,_consts[119]))
if fK==0{goto c
}
fL=Fn10962(m,9778029,54)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[119]))
fN= *_i32(a,uint32(q))
*_i32(a,uint32(b)+448)=fN
Fn9004(m,9782262,b+448)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
fP= *_i32(a,uint32(q)+4)
*_i32(a,uint32(b)+432)=fP
Fn9004(m,9782435,b+432)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
fR= *_i32(a,uint32(q)+8)
*_i32(a,uint32(b)+416)=fR
Fn9004(m,9782350,b+416)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
fT= *_i32(a,uint32(q)+12)
if fT!=0{goto a0
}
b3=8707334
a1: *_i32(a,uint32(b)+400)=b3
Fn9004(m,9781793,b+400)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
fV= *_i32(a,uint32(q)+16)
if fV!=0{goto a2
}
b4=8707334
a3: *_i32(a,uint32(b)+384)=b4
Fn9004(m,9781891,b+384)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
fX= *(*int32)(unsafe.Add(a,_consts[120]))
if fX!=0{goto a4
}
b5=8707334
a5: *_i32(a,uint32(b)+368)=b5
Fn9004(m,9781500,b+368)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
fZ= *(*int32)(unsafe.Add(a,_consts[121]))
if fZ!=0{goto a6
}
b6=8707334
a7: *_i32(a,uint32(b)+352)=b6
Fn9004(m,9781404,b+352)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
f1= *(*int32)(unsafe.Add(a,_consts[122]))
if f1!=0{goto a8
}
b7=8707334
a9: *_i32(a,uint32(b)+336)=b7
Fn9004(m,9781589,b+336)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
f3= *(*int32)(unsafe.Add(a,_consts[123]))
if f3!=0{goto ba
}
b8=8707334
bb: *_i32(a,uint32(b)+320)=b8
Fn9004(m,9781684,b+320)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
f5= *(*int32)(unsafe.Add(a,_consts[124]))
if f5!=0{goto bc
}
b9=8707334
bd: *_i32(a,uint32(b)+304)=b9
Fn9004(m,9781986,b+304)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
goto c
aN:at=0
goto aR
be:p=bV+1
goto e
aP:bV=ar+ap
fA=int32(*_u8(a,uint32(bV)))
if fA==61{goto be
}
goto aQ
aS:bX=at
goto aT
aU:bY=9071275
goto aV
aW:bZ=8876473
goto aX
aY: *_i32(a,uint32(b)+468)=b0
*_i32(a,uint32(b)+464)=au
Fn9004(m,9782615,b+464)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
goto G
aZ:b1= *(*int32)(unsafe.Add(a,_consts[127]))
if b1!=0{goto bf
}
b2=8598662
bg: *_i32(a,uint32(b)+288)=b2
Fn9004(m,9782087,b+288)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
goto c
bf:b2=b1
goto bg
a0:b3=8598662
goto a1
a2:b4=8598662
goto a3
a4:b5=8598662
goto a5
a6:b6=8598662
goto a7
a8:b7=8598662
goto a9
ba:b8=8598662
goto bb
bc:b9=8598662
goto bd
av:f8=Fn10962(m,9757381,19)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
goto aw
ax: *_i32(a,uint32(b)+708)=ca
*_i32(a,uint32(b)+704)=av
Fn9004(m,9770325,b+704)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
goto F
ay:cb= *(*int32)(unsafe.Add(a,_consts[127]))
if cb!=0{goto bh
}
cc=8598662
bi: *_i32(a,uint32(b)+528)=cc
Fn9004(m,9739847,b+528)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
goto c
bh:cc=cb
goto bi
az:cd=8598662
goto aA
aB:ce=8598662
goto aC
aD:cf=8598662
goto aE
aF:cg=8598662
goto aG
aH:ch=8598662
goto aI
aJ:ci=8598662
goto aK
aL:cj=8598662
goto aM
ab:gJ= *(*int32)(unsafe.Add(a,_consts[128]))
gK=int32(*(*uint8)(unsafe.Add(a,_consts[129])))
if gK!=0{goto bj
}
f=0
bk:Fn9005(m)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
gM= *(*int32)(unsafe.Add(a,_consts[102]))
if gM==0{goto bl
}
Fn9019(m,2,8663127)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
if f!=0{goto bm
}
g2=Fn10962(m,9757301,23)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
p:Fn9008(m)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
g5= *(*int32)(unsafe.Add(a,_consts[104]))
cL=g5
goto ac
bj:f=gJ
goto bk
bl:gN=Fn10962(m,9778084,62)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
if f!=0{goto bn
}
K=9294394
L=0
Fn37763(m)
a=m.M
cy=Fn37989(m,K,61)
a=m.M
if K==cy{goto bo
}
aF=cy-K
gU=int32(*_u8(a,uint32(aF)+uint32(_consts[125])))
if gU!=0{t=L
goto f
}
aG= *(*int32)(unsafe.Add(a,_consts[126]))
if aG==0{t=L
goto f
}
cz= *_i32(a,uint32(aG))
if cz==0{t=L
goto f
}
aH=cz
aI=aG+4
bp:gV=Fn38000(m,K,aH,aF)
a=m.M
if gV==0{goto bq
}
br:cB= *_i32(a,uint32(aI))
if cB!=0{aH=cB
aI=aI+4
goto bp
}
t=L
f:aJ=t
bs:if aJ!=0{goto bt
}
cC=9437124
bu: *_i32(a,uint32(b)+224)=cC
Fn9004(m,9780594,b+224)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
goto p
bn:ck= *(*int32)(unsafe.Add(a,_consts[130]))
if ck!=0{goto bv
}
bw:cs=9844351
bx:I=9294394
J=0
Fn37763(m)
a=m.M
ct=Fn37989(m,I,61)
a=m.M
if I==ct{goto by
}
aA=ct-I
gQ=int32(*_u8(a,uint32(aA)+uint32(_consts[125])))
if gQ!=0{s=J
goto g
}
aB= *(*int32)(unsafe.Add(a,_consts[126]))
if aB==0{s=J
goto g
}
cu= *_i32(a,uint32(aB))
if cu==0{s=J
goto g
}
aC=cu
aD=aB+4
bz:gR=Fn38000(m,I,aC,aA)
a=m.M
if gR==0{goto bA
}
bB:cw= *_i32(a,uint32(aD))
if cw!=0{aC=cw
aD=aD+4
goto bz
}
s=J
g:aE=s
bC: *_i32(a,uint32(b)+244)=f
*_i32(a,uint32(b)+240)=cs
if aE!=0{goto bD
}
cx=9437124
bE: *_i32(a,uint32(b)+248)=cx
Fn9004(m,9780482,b+240)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
goto p
bv:cl=8690538
cm=int32(*_u8(a,uint32(f)))
if cm==0{goto bF
}
ax=f+1
h=cl
ay=3
r=cm
bG:cn=int32(*_u8(a,uint32(h)))
if r!=cn{G=h
H=r
goto q
}
if cn==0{G=h
H=r
goto q
}
if ay==0{G=h
H=r
goto q
}
az=1
co=h+az
cp=int32(*_u8(a,uint32(ax)))
if cp!=0{ax=ax+az
h=co
ay=ay-az
r=cp
goto bG
}
G=co
H=0
q:cq=G
cr=H
bH:gP=int32(*_u8(a,uint32(cq)))
if cr-gP==0{cs=ck
goto bx
}
goto bw
bF:cq=cl
cr=0
goto bH
by:aE=0
goto bC
bI:s=cv+1
goto g
bA:cv=aC+aA
gS=int32(*_u8(a,uint32(cv)))
if gS==61{goto bI
}
goto bB
bD:cx=aE
goto bE
bo:aJ=0
goto bs
bJ:t=cA+1
goto f
bq:cA=aH+aF
gW=int32(*_u8(a,uint32(cA)))
if gW==61{goto bJ
}
goto br
bt:cC=aJ
goto bu
bm:cD= *(*int32)(unsafe.Add(a,_consts[130]))
if cD==0{goto H
}
cE=8690538
cF=int32(*_u8(a,uint32(f)))
if cF==0{goto bK
}
aK=f+1
i=cE
aL=3
u=cF
bL:cG=int32(*_u8(a,uint32(i)))
if u!=cG{N=i
O=u
goto r
}
if cG==0{N=i
O=u
goto r
}
if aL==0{N=i
O=u
goto r
}
aM=1
cH=i+aM
cI=int32(*_u8(a,uint32(aK)))
if cI!=0{aK=aK+aM
i=cH
aL=aL-aM
u=cI
goto bL
}
N=cH
O=0
r:cJ=N
cK=O
bM:gZ=int32(*_u8(a,uint32(cJ)))
if cK-gZ!=0{goto H
}
*_i32(a,uint32(b)+276)=cD
*_i32(a,uint32(b)+272)=8401718
Fn9007(m,2,b+272)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
H: *_i32(a,uint32(b)+260)=f
*_i32(a,uint32(b)+256)=8947873
Fn9007(m,2,b+256)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
goto p
bK:cJ=cE
cK=0
goto bM
ad:P=0
cM= *(*int32)(unsafe.Add(a,_consts[131]))
if cM==P{e=P
goto s
}
cN= *(*int32)(unsafe.Add(a,_consts[132]))
if cN==0{e=P
goto s
}
cO= *_i32(a,uint32(cN)+16)
if cO==0{e=P
goto s
}
g6=m.T0[cO].(func(*base.Module,int32)int32)(m,cM)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
e=g6
s:Fn9005(m)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
g9= *(*int32)(unsafe.Add(a,_consts[102]))
if g9==0{goto bN
}
Fn9019(m,2,8859563)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
if e!=0{goto bO
}
hp=Fn10962(m,9757349,31)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
t:Fn9008(m)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
goto ae
bN:ha=Fn10962(m,9778216,70)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
if e!=0{goto bP
}
U=9294394
V=0
Fn37763(m)
a=m.M
c3=Fn37989(m,U,61)
a=m.M
if U==c3{goto bQ
}
aV=c3-U
hh=int32(*_u8(a,uint32(aV)+uint32(_consts[125])))
if hh!=0{x=V
goto h
}
aW= *(*int32)(unsafe.Add(a,_consts[126]))
if aW==0{x=V
goto h
}
c4= *_i32(a,uint32(aW))
if c4==0{x=V
goto h
}
aX=c4
aY=aW+4
bR:hi=Fn38000(m,U,aX,aV)
a=m.M
if hi==0{goto bS
}
bT:c6= *_i32(a,uint32(aY))
if c6!=0{aX=c6
aY=aY+4
goto bR
}
x=V
h:aZ=x
bU:if aZ!=0{goto bV
}
c7=9437124
bW: *_i32(a,uint32(b)+160)=c7
Fn9004(m,9780920,b+160)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
goto t
bP:cP= *(*int32)(unsafe.Add(a,_consts[130]))
if cP!=0{goto bX
}
bY:cX=9844351
bZ:S=9294394
T=0
Fn37763(m)
a=m.M
cY=Fn37989(m,S,61)
a=m.M
if S==cY{goto b0
}
aQ=cY-S
hd=int32(*_u8(a,uint32(aQ)+uint32(_consts[125])))
if hd!=0{w=T
goto i
}
aR= *(*int32)(unsafe.Add(a,_consts[126]))
if aR==0{w=T
goto i
}
cZ= *_i32(a,uint32(aR))
if cZ==0{w=T
goto i
}
aS=cZ
aT=aR+4
b1:he=Fn38000(m,S,aS,aQ)
a=m.M
if he==0{goto b2
}
b3:c1= *_i32(a,uint32(aT))
if c1!=0{aS=c1
aT=aT+4
goto b1
}
w=T
i:aU=w
b4: *_i32(a,uint32(b)+180)=e
*_i32(a,uint32(b)+176)=cX
if aU!=0{goto b5
}
c2=9437124
b6: *_i32(a,uint32(b)+184)=c2
Fn9004(m,9780813,b+176)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
goto t
bX:cQ=8690538
cR=int32(*_u8(a,uint32(e)))
if cR==0{goto b7
}
aN=e+1
j=cQ
aO=3
v=cR
b8:cS=int32(*_u8(a,uint32(j)))
if v!=cS{Q=j
R=v
goto u
}
if cS==0{Q=j
R=v
goto u
}
if aO==0{Q=j
R=v
goto u
}
aP=1
cT=j+aP
cU=int32(*_u8(a,uint32(aN)))
if cU!=0{aN=aN+aP
j=cT
aO=aO-aP
v=cU
goto b8
}
Q=cT
R=0
u:cV=Q
cW=R
b9:hc=int32(*_u8(a,uint32(cV)))
if cW-hc==0{cX=cP
goto bZ
}
goto bY
b7:cV=cQ
cW=0
goto b9
b0:aU=0
goto b4
ca:w=c0+1
goto i
b2:c0=aS+aQ
hf=int32(*_u8(a,uint32(c0)))
if hf==61{goto ca
}
goto b3
b5:c2=aU
goto b6
bQ:aZ=0
goto bU
cb:x=c5+1
goto h
bS:c5=aX+aV
hj=int32(*_u8(a,uint32(c5)))
if hj==61{goto cb
}
goto bT
bV:c7=aZ
goto bW
bO:c8= *(*int32)(unsafe.Add(a,_consts[130]))
if c8==0{goto I
}
c9=8690538
da=int32(*_u8(a,uint32(e)))
if da==0{goto cc
}
a0=e+1
k=c9
a1=3
y=da
cd:db=int32(*_u8(a,uint32(k)))
if y!=db{W=k
X=y
goto v
}
if db==0{W=k
X=y
goto v
}
if a1==0{W=k
X=y
goto v
}
a2=1
dc=k+a2
dd=int32(*_u8(a,uint32(a0)))
if dd!=0{a0=a0+a2
k=dc
a1=a1-a2
y=dd
goto cd
}
W=dc
X=0
v:de=W
df=X
ce:hm=int32(*_u8(a,uint32(de)))
if df-hm!=0{goto I
}
*_i32(a,uint32(b)+212)=c8
*_i32(a,uint32(b)+208)=8401741
Fn9007(m,2,b+208)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
I: *_i32(a,uint32(b)+196)=e
*_i32(a,uint32(b)+192)=8947886
Fn9007(m,2,b+192)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
goto t
cc:de=c9
df=0
goto ce
af:dh=dg
goto ag
ah:dj=di
goto ai
aj:dl=dk
goto ak
al:aa=0
goto E
an:aa=0
goto E
ao:hP= *_i32(a,uint32(aa))
a7=hP
goto ap
aq:Fn38023(m,c)
a=m.M
goto o
ar:hS= *_i32(a,uint32(a7)+84)
Fn9005(m)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
hU= *(*int32)(unsafe.Add(a,_consts[102]))
if hU==0{goto cf
}
*_i32(a,uint32(b)+24)=8885576
*_i32(a,uint32(b)+20)=8885589
*_i32(a,uint32(b)+16)=8875179
Fn9006(m,3,b+16)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
cg:a8= *(*int32)(unsafe.Add(a,_consts[133]))
dt= *_i32(a,uint32(a8)+20)
if dt!=0{goto ch
}
ci:Fn9008(m)
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
goto as
cf: *_i32(a,uint32(b)+12)=8600595
*_i32(a,uint32(b)+8)=8885576
*_i32(a,uint32(b)+4)=8885589
*_i32(a,uint32(b))=8875179
Fn9006(m,4,b)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
goto cg
ch:hX= *_i32(a,uint32(a8)+8)
hY= *_i32(a,uint32(a8)+16)
ab=hY
du=dt
cj:hZ=int32(*_u8(a,uint32(ab+8)))
if hZ==0{goto j
}
d= *_i32(a,uint32(ab))
h0= *_i32(a,uint32(d)+32)
if h0!=hS{goto j
}
a9= *_i32(a,uint32(d)+20)
if a9!=0{goto ck
}
cl:h2= *(*int32)(unsafe.Add(a,_consts[102]))
if h2==0{goto cm
}
dT= *_i32(a,uint32(d))
iR= *_i32(a,uint32(dT)+16)
iS=Fn10962(m,dT+20,iR)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
iU= *_i32(a,uint32(d))
iV=Fn37990(m,8969554,iU+20)
a=m.M
if iV!=0{goto J
}
iW= *(*int32)(unsafe.Add(a,_consts[134]))
if iW==0{goto J
}
iX=Fn10962(m,9542645,22)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
J:iZ=Fn10962(m,9611024,4)
a=m.M
i0=m.ExcPending
if i0!=0{goto a
}
i1= *_i32(a,uint32(d))
i2=Fn37990(m,8969554,i1+20)
a=m.M
if i2!=0{goto K
}
i3= *(*int32)(unsafe.Add(a,_consts[134]))
if i3==0{goto K
}
al=9306943
am=0
Fn37763(m)
a=m.M
dU=Fn37989(m,al,61)
a=m.M
if al==dU{goto cn
}
bt=dU-al
i4=int32(*_u8(a,uint32(bt)+uint32(_consts[135])))
if i4!=0{D=am
goto k
}
bu= *(*int32)(unsafe.Add(a,_consts[126]))
if bu==0{D=am
goto k
}
dV= *_i32(a,uint32(bu))
if dV==0{D=am
goto k
}
bv=dV
bw=bu+4
co:i5=Fn38000(m,al,bv,bt)
a=m.M
if i5==0{goto cp
}
cq:dX= *_i32(a,uint32(bw))
if dX!=0{bv=dX
bw=bw+4
goto co
}
D=am
k:bx=D
cr:i7=Fn37997(m,bx)
a=m.M
i8=Fn10962(m,bx,i7)
a=m.M
i9=m.ExcPending
if i9!=0{goto a
}
cs:jb=Fn10962(m,9611024,4)
a=m.M
jc=m.ExcPending
if jc!=0{goto a
}
Fn9932(m,d,1)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
je=Fn10962(m,9843598,1)
a=m.M
jf=m.ExcPending
if jf!=0{goto a
}
j:dY=du-1
if dY!=0{ab=ab+(32-hX<<2&16)
du=dY
goto cj
}
goto ci
ck:dv=8603203
dw=int32(*_u8(a,uint32(a9+20)))
if dw==0{goto ct
}
ba=a9+21
l=dv
bb=15
z=dw
cu:dx=int32(*_u8(a,uint32(l)))
if z!=dx{ac=l
ad=z
goto w
}
if dx==0{ac=l
ad=z
goto w
}
if bb==0{ac=l
ad=z
goto w
}
bc=1
dy=l+bc
dz=int32(*_u8(a,uint32(ba)))
if dz!=0{ba=ba+bc
l=dy
bb=bb-bc
z=dz
goto cu
}
ac=dy
ad=0
w:dA=ac
dB=ad
cv:h1=int32(*_u8(a,uint32(dA)))
if dB-h1==0{goto j
}
goto cl
ct:dA=dv
dB=0
goto cv
cm:h3=Fn10962(m,9337670,4)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
h5=Fn10962(m,9358268,14)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
dC= *_i32(a,uint32(d))
h7= *_i32(a,uint32(dC)+16)
h8=Fn10962(m,dC+20,h7)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
ia= *_i32(a,uint32(d))
ib=Fn37990(m,8969554,ia+20)
a=m.M
if ib!=0{goto L
}
ic= *(*int32)(unsafe.Add(a,_consts[134]))
if ic==0{goto L
}
id=Fn10962(m,9338944,37)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
L:ig=Fn10962(m,9358068,19)
a=m.M
ih=m.ExcPending
if ih!=0{goto a
}
ii= *_i32(a,uint32(d))
bd=ii+20
ij=Fn37990(m,8969554,bd)
a=m.M
if ij!=0{goto M
}
ik= *(*int32)(unsafe.Add(a,_consts[134]))
if ik==0{goto M
}
ae=9306943
af=0
Fn37763(m)
a=m.M
dD=Fn37989(m,ae,61)
a=m.M
if ae==dD{goto cw
}
be=dD-ae
il=int32(*_u8(a,uint32(be)+uint32(_consts[135])))
if il!=0{A=af
goto l
}
bf= *(*int32)(unsafe.Add(a,_consts[126]))
if bf==0{A=af
goto l
}
dE= *_i32(a,uint32(bf))
if dE==0{A=af
goto l
}
bg=dE
bh=bf+4
cx:im=Fn38000(m,ae,bg,be)
a=m.M
if im==0{goto cy
}
cz:dG= *_i32(a,uint32(bh))
if dG!=0{bg=dG
bh=bh+4
goto cx
}
A=af
l:bi=A
cA:io=Fn37997(m,bi)
a=m.M
ip=Fn10962(m,bi,io)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
cB:iz=Fn10962(m,9358068,19)
a=m.M
iA=m.ExcPending
if iA!=0{goto a
}
Fn9932(m,d,1)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
iC=Fn10962(m,9596707,28)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
aj=9294394
ak=0
Fn37763(m)
a=m.M
dO=Fn37989(m,aj,61)
a=m.M
if aj==dO{goto cC
}
bn=dO-aj
iE=int32(*_u8(a,uint32(bn)+uint32(_consts[125])))
if iE!=0{C=ak
goto m
}
bo= *(*int32)(unsafe.Add(a,_consts[126]))
if bo==0{C=ak
goto m
}
dP= *_i32(a,uint32(bo))
if dP==0{C=ak
goto m
}
bp=dP
bq=bo+4
cD:iF=Fn38000(m,aj,bp,bn)
a=m.M
if iF==0{goto cE
}
cF:dR= *_i32(a,uint32(bq))
if dR!=0{bp=dR
bq=bq+4
goto cD
}
C=ak
m:br=C
cG:if br!=0{goto cH
}
bs=9437124
cI:iH=Fn37997(m,bs)
a=m.M
iI=Fn10962(m,bs,iH)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
iK=Fn10962(m,9582916,13)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
dS= *_i32(a,uint32(d))
iM= *_i32(a,uint32(dS)+16)
iN=Fn10962(m,dS+20,iM)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
iP=Fn10962(m,9781015,20)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
goto j
M:ir=Fn37990(m,bd,8651638)
a=m.M
if ir!=0{goto cJ
}
cK:ag= *_i32(a,uint32(d)+20)
if ag==0{goto d
}
it=int32(*_u8(a,uint32(ag)+20))
if it==0{goto d
}
bj= *(*int32)(unsafe.Add(a,_consts[130]))
if bj==0{goto d
}
dH=8690538
dI=int32(*_u8(a,uint32(ag+20)))
if dI==0{goto cL
}
bk=ag+21
n=dH
bl=3
B=dI
cM:dJ=int32(*_u8(a,uint32(n)))
if B!=dJ{ah=n
ai=B
goto x
}
if dJ==0{ah=n
ai=B
goto x
}
if bl==0{ah=n
ai=B
goto x
}
bm=1
dK=n+bm
dL=int32(*_u8(a,uint32(bk)))
if dL!=0{bk=bk+bm
n=dK
bl=bl-bm
B=dL
goto cM
}
ah=dK
ai=0
x:dM=ah
dN=ai
cN:iu=int32(*_u8(a,uint32(dM)))
if dN-iu!=0{goto d
}
iv=Fn37997(m,bj)
a=m.M
iw=Fn10962(m,bj,iv)
a=m.M
ix=m.ExcPending
if ix!=0{goto a
}
d:Fn9932(m,d,2)
a=m.M
iy=m.ExcPending
if iy!=0{goto a
}
goto cB
cw:bi=0
goto cA
cO:A=dF+1
goto l
cy:dF=bg+be
in=int32(*_u8(a,uint32(dF)))
if in==61{goto cO
}
goto cz
cJ:is=Fn37990(m,bd,8836876)
a=m.M
if is!=0{goto d
}
goto cK
cL:dM=dH
dN=0
goto cN
cC:br=0
goto cG
cP:C=dQ+1
goto m
cE:dQ=bp+bn
iG=int32(*_u8(a,uint32(dQ)))
if iG==61{goto cP
}
goto cF
cH:bs=br
goto cI
K:Fn9932(m,d,2)
a=m.M
ja=m.ExcPending
if ja!=0{goto a
}
goto cs
cn:bx=0
goto cr
cQ:D=dW+1
goto k
cp:dW=bv+bt
i6=int32(*_u8(a,uint32(dW)))
if i6==61{goto cQ
}
goto cq
S:jF= *_i64(a,uint32(o)+20)
jG= *_i64(a,uint32(o+27))
if jF^8028074728750348389|(jG^8315722355161525871)!=0{goto A
}
jz=Fn13254(m)
a=m.M
jA=m.ExcPending
if jA!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=jz
Fn11572(m,l1,8739496,11)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
goto b
R:jl= *_i32(a,uint32(o)+20)
if jl!=1701080941{goto A
}
jm=Fn13254(m)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
*_i32(a,uint32(l1))=jm
*_i32(a,uint32(l1)+8)=775
dZ= *(*int32)(unsafe.Add(a,_consts[104]))
if dZ&2!=0{goto cR
}
by=dZ
cS:if by&4!=0{goto cT
}
bz=by
cU:if bz&1!=0{goto cV
}
bA=bz
cW:if bA&8!=0{goto cX
}
bB=bA
cY:if bB&16!=0{goto cZ
}
d0=bB
c0:if d0&32==0{goto b
}
Fn11572(m,l1,8993585,5)
a=m.M
jy=m.ExcPending
if jy!=0{goto a
}
goto b
cR:Fn11572(m,l1,8965893,8)
a=m.M
jo=m.ExcPending
if jo!=0{goto a
}
jp= *(*int32)(unsafe.Add(a,_consts[104]))
by=jp
goto cS
cT:Fn11572(m,l1,8835718,5)
a=m.M
jq=m.ExcPending
if jq!=0{goto a
}
jr= *(*int32)(unsafe.Add(a,_consts[104]))
bz=jr
goto cU
cV:Fn11572(m,l1,8690115,7)
a=m.M
js=m.ExcPending
if js!=0{goto a
}
jt= *(*int32)(unsafe.Add(a,_consts[104]))
bA=jt
goto cW
cX:Fn11572(m,l1,8542833,7)
a=m.M
ju=m.ExcPending
if ju!=0{goto a
}
jv= *(*int32)(unsafe.Add(a,_consts[104]))
bB=jv
goto cY
cZ:Fn11572(m,l1,8942718,7)
a=m.M
jw=m.ExcPending
if jw!=0{goto a
}
jx= *(*int32)(unsafe.Add(a,_consts[104]))
d0=jx
goto c0
}
func Fn14220(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var f,U,a,w,V,W,X,Y,Z,aa,o,x,i,c,h,g int32
var j,y,z,ab,A,ac,p,B,k,ad,C,D,E,F,d,G int32
var q,H,I,J,r,K,s,ae,L,N,O,P,t,u,e,l int32
var n,Q,R,S,v,T,af,ag,ah int32
_=X
f=0
U=m.G0
a=U-544
m.G0=a
base.MemoryFill(m,a+272,f,int32(256))
*(*int32)(unsafe.Add(b,uint32(a)+12))=f
w=Fn33813(m,l1,l2,l0,f,f,a+12)
b=m.M
V=m.ExcPending
if V!=0{goto b
}
W= *(*int32)(unsafe.Add(b,uint32(a)+12))
if 0<W{goto c
}
X=Fn33818(m,w,a+272,127,a+12)
b=m.M
Y=m.ExcPending
if Y!=0{goto b
}
Fn32794(m,w)
b=m.M
Z=m.ExcPending
if Z!=0{goto b
}
aa= *(*int32)(unsafe.Add(b,uint32(a)+12))
if 0<aa{goto c
}
o=0
x=int32(*(*uint16)(unsafe.Add(b,uint32(a)+272)))
if x==o{v=o
goto f
}
i=x
c=o
h=f
g=f
i:j=i&65535
if j==39{goto j
}
if g!=0{goto g
}
if 25<uint32((i&65503-65)&65535){goto g
}
p=a+272|2+h<<1
B=0
k:k=B-1
ad=int32(*(*uint16)(unsafe.Add(b,uint32(p))))
if ad==j{p=p+2
B=k
goto k
}
C=0-k
switch j-66{case 0,31,32:goto l
default:case 3,33:goto m
case 6,41:goto n
case 9,38:goto o
case 10,11:goto p
case 34:goto q
case 43:goto r
case 48,51,55:d=9173506
goto a
case 49:goto s
}
d=9844351
a:G=k^ -1+h
q=0
H=int32(*(*uint8)(unsafe.Add(b,uint32(d))))
if H==q{e=c
l=G
n=q
goto d
}
I=1
J=H
r=d+I
K=c
s=a+16+c<<(uint(I)%32)
t:ae=base.I32_extend8_s(J)
*(*uint16)(unsafe.Add(b,uint32(s)))=uint16(ae)
L=1
N=K+L
O=int32(*(*uint8)(unsafe.Add(b,uint32(r))))
if O!=0{J=O
r=r+L
K=N
s=s+2
goto t
}
e=N
l=G
n=q
d:Q=1
R=l+Q
S=int32(*(*uint16)(unsafe.Add(b,uint32(a+272+R<<(uint(Q)%32)))))
if S==0{v=e
goto f
}
if e<125{i=S
c=e
h=R
g=n
goto i
}
v=e
f:T=0
*(*int32)(unsafe.Add(b,uint32(a)+540))=T
*(*int32)(unsafe.Add(b,uint32(a)+536))=T
Fn35786(m,l3,128,a+536,a+16,v,-1,a+540)
b=m.M
af= *(*int32)(unsafe.Add(b,uint32(a)+540))
if af<=0{goto u
}
h:ah=0
*(*uint8)(unsafe.Add(b,uint32(l3)))=uint8(ah)
c:m.G0=a+544
return
b:return
e:e=t
l=h
n=u
goto d
j:y=1
z=h+y
ab=int32(*(*uint16)(unsafe.Add(b,uint32(a+272+z<<(uint(y)%32)))))
if ab!=39{t=c
u=base.B2i32(g==0)
goto e
}
A=1
ac=39
*(*uint16)(unsafe.Add(b,uint32(a+16+c<<(uint(A)%32))))=uint16(ac)
e=c+A
l=z
n=g
goto d
g:if j==37{goto v
}
P=1
*(*uint16)(unsafe.Add(b,uint32(a+16+c<<(uint(P)%32))))=uint16(i)
t=c+P
u=g
goto e
l:d=8696500
goto a
s:d=9223054
goto a
r:d=9255867
goto a
o:d=9272565
goto a
n:d=9277427
goto a
m:if 3<uint32(C){goto w
}
F=9154925
x:d=F
goto a
q:d=9106399
goto a
p:if k== -3{goto y
}
D=8784279
z:if 3<uint32(C){goto A
}
E=D
B:d=E
goto a
y:D=9140533
goto z
A:E=9327095
goto B
w:F=9332645
goto x
v: *(*int32)(unsafe.Add(b,uint32(a+16+c<<1)))=2424869
t=c+2
u=g
goto e
u:ag= *(*int32)(unsafe.Add(b,uint32(a)+536))
if ag<128{goto c
}
goto h
goto h
}
func Fn14487(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bm,dw,bn,W,bo,dx,bp,d,bq,X,br,dy,bs,b,dz,af int32
var dA,dB,dC,dD,dE,dF,dG,dH,bt,dI,dJ,h,c,ag,bu,i int32
var bv,dK,dL,dM,ah,dN,bw,bx,by,bz,bA,bB,j,k,dO,dP int32
var bC,dQ,dR,ai,aj,ak,al,bD,dS,bE,bF,dT,dU,dV,l,am int32
var dW,bG,dX,e,Y,an,bH,n,bI,dY,dZ,d0,ao,d1,bJ,bK int32
var bL,bM,bN,bO,o,ap,Z,d2,bP,d3,d4,d5,aq,ar,as,at int32
var bQ,d6,bR,bS,J,d7,d8,d9,p,K,au,bT,q,bU,ea,eb int32
var ec,av,ed,bV,bW,bX,bY,bZ,b0,r,s,ee,ef,b1,eg,eh int32
var aw,ax,ay,az,b2,ei,b3,b4,ej,b5,aA,b6,t,b7,ek,el int32
var em,aB,en,b8,b9,eo,aC,ca,L,aD,ep,cb,eq,f,N,aE int32
var cc,u,cd,er,es,et,aF,eu,ce,cf,cg,ch,ci,v,aG,aa int32
var ev,ew,cj,ex,ey,aH,aI,ck,aJ,aK,cl,ez,cm,cn,eA,co int32
var aL,cp,w,cq,eB,eC,eD,aM,eE,cr,cs,eF,eG,O,eH,ab int32
var aN,eI,ct,eJ,aO,cu,aP,aQ,aR,eK,cv,eL,aS,cw,aT,eM int32
var eN,eO,eP,eQ,eR,eS,aU,cx,aV,cy,x,cz,eT,eU,eV,aW int32
var eW,cA,cB,eX,eY,P,ac,eZ,e0,e1,y,Q,aX,cC,z,cD int32
var e2,e3,e4,aY,e5,cE,cF,cG,cH,cI,cJ,A,B,e6,e7,cK int32
var e8,e9,aZ,a0,a1,a2,cL,fa,cM,cN,R,S,fb,fc,cO,a3 int32
var cP,C,cQ,fd,fe,ff,a4,fg,cR,cS,fh,a5,cT,T,a6,fi int32
var cU,fj,g,U,a7,cV,D,cW,fk,fl,fm,a8,fn,cX,cY,cZ int32
var c0,c1,E,a9,ad,fo,fp,c2,fq,fr,ba,bb,c3,bc,bd,c4 int32
var fs,c5,c6,ft,c7,be,c8,F,c9,fu,fv,fw,bf,fx,da,db int32
var fy,fz,dc,ae,fA,fB,fC,fD,fE,fF,fG,dd,de,bg,df,G int32
var dg,fH,fI,fJ,bh,fK,dh,di,fL,fM,fN,fO,dj,dk,bi,dl int32
var H,dm,fP,fQ,fR,bj,fS,dn,do,fT,fU,dp,V,fV,fW,fX int32
var dq,bk,dr,I,ds,fY,fZ,f0,bl,f1,dt,du,f2,f3,dv,f4 int32
var f5,f6,f7,f8,f9 int32
bm= *_i32(a,uint32(l0)+224)
dw= *_i32(a,uint32(l0)+444)
bn= *_i32(a,uint32(l2)+20)
if bn!=0{goto M
}
N:d=0
O:bq= *_i32(a,uint32(l2)+20)
if bq!=0{goto P
}
Q:b=0
R:dz= *_i32(a,uint32(l0)+444)
af= *_i32(a,uint32(l0)+uint32(_consts[136]))
if uint32(af+l1)<uint32(dz){goto S
}
dB= *_i32(a,uint32(l0)+uint32(_consts[137]))
if dB!=0{goto d
}
*_i32(a,uint32(l0)+uint32(_consts[137]))=1
*_i32(a,uint32(l0)+uint32(_consts[138]))=l1
d:if af==0{goto e
}
Fn14482(m,l0)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
dD= *_i32(a,uint32(l0)+420)
if dD==2{goto e
}
dE= *_i32(a,uint32(l0)+uint32(_consts[139]))
Fn14471(m,10,dE)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG= *_i32(a,uint32(l0)+uint32(_consts[140]))
*_i32(a,uint32(l0)+uint32(_consts[140]))=dG+1
e:dH= *_i32(a,uint32(l0)+uint32(_consts[141]))
if l1!=dH{goto T
}
U:bt= *_i32(a,uint32(l0)+uint32(_consts[136]))
dI=int32(*(*uint8)(unsafe.Add(a,_consts[142])))
if dI==0{h=0
goto V
}
dJ=Fn37997(m,9609054)
a=m.M
h=dJ+1
V:c=bt+h
ag= *_i32(a,uint32(l0)+uint32(_consts[143]))
if uint32(c)<uint32(ag){goto f
}
if ag!=0{goto W
}
bu=256
X:i=bu
Y:if uint32(i)<=uint32(c){i=i<<1
goto Y
}
bv= *_i32(a,uint32(l0)+uint32(_consts[144]))
dK= *_i32(a,uint32(l0)+uint32(_consts[145]))
dL= *_i32(a,uint32(bv))
dM= *_i32(a,uint32(dL)+4)
ah=m.T0[dM].(func(*base.Module,int32,int32,int32)int32)(m,bv,dK,i<<2)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if ah==0{goto f
}
bw= *_i32(a,uint32(l0)+uint32(_consts[143]))
bx=(i-bw)<<2
if bx!=0{goto Z
}
aa: *_i32(a,uint32(l0)+uint32(_consts[145]))=ah
*_i32(a,uint32(l0)+uint32(_consts[143]))=i
f:if h==0{goto g
}
by=h&3
bz=bt<<2
bA= *_i32(a,uint32(l0)+uint32(_consts[145]))
bB=0
if 4<=uint32(h){goto ab
}
aj=bB
ac:ak=aj+9609053
al=bA+(aj<<2+bz)
bD=by
ad:dS=int32(*_i8(a,uint32(ak)))
*_i32(a,uint32(al))=dS
bE=1
bF=bD-bE
if bF!=0{ak=ak+bE
al=al+4
bD=bF
goto ad
}
g: *_i32(a,uint32(l0)+uint32(_consts[136]))=c
dT= *_i32(a,uint32(l0)+444)
if uint32(l1+c)<uint32(dT){goto ae
}
dV= *_i32(a,uint32(l0)+uint32(_consts[137]))
if dV!=0{goto h
}
*_i32(a,uint32(l0)+uint32(_consts[137]))=1
*_i32(a,uint32(l0)+uint32(_consts[138]))=l1
h:l= *_i32(a,uint32(l2)+32)
if l==0{goto af
}
am=0
if l==am{e=am
goto i
}
dW=int32(*_u8(a,uint32(l)))
if dW==0{e=am
goto i
}
bG=1
dX=Fn37997(m,l+bG)
a=m.M
e=dX+bG
i:Y=e+c
an= *_i32(a,uint32(l0)+uint32(_consts[143]))
if uint32(Y)<uint32(an){goto j
}
if an!=0{goto ag
}
bH=256
ah:n=bH
ai:if uint32(n)<=uint32(Y){n=n<<1
goto ai
}
bI= *_i32(a,uint32(l0)+uint32(_consts[144]))
dY= *_i32(a,uint32(l0)+uint32(_consts[145]))
dZ= *_i32(a,uint32(bI))
d0= *_i32(a,uint32(dZ)+4)
ao=m.T0[d0].(func(*base.Module,int32,int32,int32)int32)(m,bI,dY,n<<2)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if ao==0{goto j
}
bJ= *_i32(a,uint32(l0)+uint32(_consts[143]))
bK=(n-bJ)<<2
if bK!=0{goto aj
}
ak: *_i32(a,uint32(l0)+uint32(_consts[145]))=ao
*_i32(a,uint32(l0)+uint32(_consts[143]))=n
j:if e==0{goto k
}
bL=e&3
bM=c<<2
bN= *_i32(a,uint32(l0)+uint32(_consts[145]))
bO=0
if 4<=uint32(e){goto al
}
ar=bO
am:as=bN+(ar<<2+bM)
at=ar+l
bQ=bL
an:d6=int32(*_i8(a,uint32(at)))
*_i32(a,uint32(as))=d6
bR=1
bS=bQ-bR
if bS!=0{as=as+4
at=at+bR
bQ=bS
goto an
}
k: *_i32(a,uint32(l0)+uint32(_consts[136]))=Y
J=Y
ao:if d==0{P=J
goto b
}
d7= *_i32(a,uint32(d)+24)
if d7==0{P=J
goto b
}
d8=int32(*(*uint8)(unsafe.Add(a,_consts[146])))
if d8==0{p=0
goto ap
}
d9=Fn37997(m,9609297)
a=m.M
p=d9+1
ap:K=p+J
au= *_i32(a,uint32(l0)+uint32(_consts[143]))
if uint32(K)<uint32(au){goto l
}
if au!=0{goto aq
}
bT=256
ar:q=bT
as:if uint32(q)<=uint32(K){q=q<<1
goto as
}
bU= *_i32(a,uint32(l0)+uint32(_consts[144]))
ea= *_i32(a,uint32(l0)+uint32(_consts[145]))
eb= *_i32(a,uint32(bU))
ec= *_i32(a,uint32(eb)+4)
av=m.T0[ec].(func(*base.Module,int32,int32,int32)int32)(m,bU,ea,q<<2)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
if av==0{goto l
}
bV= *_i32(a,uint32(l0)+uint32(_consts[143]))
bW=(q-bV)<<2
if bW!=0{goto at
}
au: *_i32(a,uint32(l0)+uint32(_consts[145]))=av
*_i32(a,uint32(l0)+uint32(_consts[143]))=q
l:if p==0{goto m
}
bX=p&3
bY=J<<2
bZ= *_i32(a,uint32(l0)+uint32(_consts[145]))
b0=0
if 4<=uint32(p){goto av
}
ax=b0
aw:ay=ax+9609296
az=bZ+(bY+ax<<2)
b2=bX
ax:ei=int32(*_i8(a,uint32(ay)))
*_i32(a,uint32(az))=ei
b3=1
b4=b2-b3
if b4!=0{ay=ay+b3
az=az+4
b2=b4
goto ax
}
m: *_i32(a,uint32(l0)+uint32(_consts[136]))=K
ej= *_i32(a,uint32(d)+16)
b5=K+1
aA= *_i32(a,uint32(l0)+uint32(_consts[143]))
if uint32(b5)<uint32(aA){goto n
}
if aA!=0{goto ay
}
b6=256
az:t=b6
aA:if uint32(t)<=uint32(b5){t=t<<1
goto aA
}
b7= *_i32(a,uint32(l0)+uint32(_consts[144]))
ek= *_i32(a,uint32(l0)+uint32(_consts[145]))
el= *_i32(a,uint32(b7))
em= *_i32(a,uint32(el)+4)
aB=m.T0[em].(func(*base.Module,int32,int32,int32)int32)(m,b7,ek,t<<2)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
if aB==0{goto n
}
b8= *_i32(a,uint32(l0)+uint32(_consts[143]))
b9=(t-b8)<<2
if b9!=0{goto aB
}
aC: *_i32(a,uint32(l0)+uint32(_consts[145]))=aB
*_i32(a,uint32(l0)+uint32(_consts[143]))=t
n:eo= *_i32(a,uint32(l0)+uint32(_consts[145]))
*_i32(a,uint32(eo+K<<2))=ej
aC= *_i32(a,uint32(l0)+uint32(_consts[136]))
ca=aC+1
*_i32(a,uint32(l0)+uint32(_consts[136]))=ca
L= *_i32(a,uint32(d)+24)
aD=0
if L==aD{f=aD
goto o
}
ep=int32(*_u8(a,uint32(L)))
if ep==0{f=aD
goto o
}
cb=1
eq=Fn37997(m,L+cb)
a=m.M
f=eq+cb
o:N=f+ca
aE= *_i32(a,uint32(l0)+uint32(_consts[143]))
if uint32(N)<uint32(aE){goto p
}
if aE!=0{goto aD
}
cc=256
aE:u=cc
aF:if uint32(u)<=uint32(N){u=u<<1
goto aF
}
cd= *_i32(a,uint32(l0)+uint32(_consts[144]))
er= *_i32(a,uint32(l0)+uint32(_consts[145]))
es= *_i32(a,uint32(cd))
et= *_i32(a,uint32(es)+4)
aF=m.T0[et].(func(*base.Module,int32,int32,int32)int32)(m,cd,er,u<<2)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if aF==0{goto p
}
ce= *_i32(a,uint32(l0)+uint32(_consts[143]))
cf=(u-ce)<<2
if cf!=0{goto aG
}
aH: *_i32(a,uint32(l0)+uint32(_consts[145]))=aF
*_i32(a,uint32(l0)+uint32(_consts[143]))=u
p:if f==0{goto q
}
cg=f&3
ch= *_i32(a,uint32(l0)+uint32(_consts[145]))
ci=0
if 4<=uint32(f){goto aI
}
aI=ci
aJ:ck=2
aJ=aI<<(uint(ck)%32)+aC<<(uint(ck)%32)+ch+4
aK=aI+L
cl=cg
aK:ez=int32(*_i8(a,uint32(aK)))
*_i32(a,uint32(aJ))=ez
cm=1
cn=cl-cm
if cn!=0{aJ=aJ+4
aK=aK+cm
cl=cn
goto aK
}
q: *_i32(a,uint32(l0)+uint32(_consts[136]))=N
eA= *_i32(a,uint32(d)+16)
co=N+1
aL= *_i32(a,uint32(l0)+uint32(_consts[143]))
if uint32(co)<uint32(aL){goto r
}
if aL!=0{goto aL
}
cp=256
aM:w=cp
aN:if uint32(w)<=uint32(co){w=w<<1
goto aN
}
cq= *_i32(a,uint32(l0)+uint32(_consts[144]))
eB= *_i32(a,uint32(l0)+uint32(_consts[145]))
eC= *_i32(a,uint32(cq))
eD= *_i32(a,uint32(eC)+4)
aM=m.T0[eD].(func(*base.Module,int32,int32,int32)int32)(m,cq,eB,w<<2)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
if aM==0{goto r
}
cr= *_i32(a,uint32(l0)+uint32(_consts[143]))
cs=(w-cr)<<2
if cs!=0{goto aO
}
aP: *_i32(a,uint32(l0)+uint32(_consts[145]))=aM
*_i32(a,uint32(l0)+uint32(_consts[143]))=w
r:eF= *_i32(a,uint32(l0)+uint32(_consts[145]))
*_i32(a,uint32(eF+N<<2))=eA
eG= *_i32(a,uint32(l0)+uint32(_consts[136]))
O=eG+1
*_i32(a,uint32(l0)+uint32(_consts[136]))=O
eH= *_i32(a,uint32(d)+24)
if eH==0{P=O
goto b
}
if b==0{P=O
goto b
}
ab= *_i32(a,uint32(b)+24)
if ab==0{ac=O
goto s
}
aN=0
if ab==aN{aO=aN
goto t
}
eI=int32(*_u8(a,uint32(ab)))
if eI==0{aO=aN
goto t
}
ct=1
eJ=Fn37997(m,ab+ct)
a=m.M
aO=eJ+ct
t:cu=O-aO
aP=cu-3
if aP==0{goto u
}
aQ= *_i32(a,uint32(b)+24)
aR=0
if aQ==aR{aS=aR
goto v
}
eK=int32(*_u8(a,uint32(aQ)))
if eK==0{aS=aR
goto v
}
cv=1
eL=Fn37997(m,aQ+cv)
a=m.M
aS=eL+cv
v:if uint32(dw)<=uint32(aS+cu-1){goto u
}
if bm!=0{goto aQ
}
cw=4
aR:if uint32(aP)<=uint32(cw){aT=aP
goto aS
}
u:aT=0
aS:eM= *_i32(a,uint32(l0)+uint32(_consts[136]))
if eM==0{goto w
}
Fn14482(m,l0)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
eO= *_i32(a,uint32(l0)+420)
if eO==2{goto w
}
eP= *_i32(a,uint32(l0)+uint32(_consts[139]))
Fn14471(m,10,eP)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
eR= *_i32(a,uint32(l0)+uint32(_consts[140]))
*_i32(a,uint32(l0)+uint32(_consts[140]))=eR+1
w:eS= *_i32(a,uint32(l0)+uint32(_consts[141]))
if aT!=eS{goto aT
}
aU:aU= *_i32(a,uint32(l0)+uint32(_consts[136]))
if aU==0{goto aV
}
cx=aU+1
aV= *_i32(a,uint32(l0)+uint32(_consts[143]))
if uint32(cx)<uint32(aV){goto x
}
if aV!=0{goto aW
}
cy=256
aX:x=cy
aY:if uint32(x)<=uint32(cx){x=x<<1
goto aY
}
cz= *_i32(a,uint32(l0)+uint32(_consts[144]))
eT= *_i32(a,uint32(l0)+uint32(_consts[145]))
eU= *_i32(a,uint32(cz))
eV= *_i32(a,uint32(eU)+4)
aW=m.T0[eV].(func(*base.Module,int32,int32,int32)int32)(m,cz,eT,x<<2)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
if aW==0{goto x
}
cA= *_i32(a,uint32(l0)+uint32(_consts[143]))
cB=(x-cA)<<2
if cB!=0{goto aZ
}
a0: *_i32(a,uint32(l0)+uint32(_consts[145]))=aW
*_i32(a,uint32(l0)+uint32(_consts[143]))=x
x:eX= *_i32(a,uint32(l0)+uint32(_consts[145]))
*_i32(a,uint32(eX+aU<<2))=32
eY= *_i32(a,uint32(l0)+uint32(_consts[136]))
R=eY+1
c: *_i32(a,uint32(l0)+uint32(_consts[136]))=R
S=R
y:fb= *_i32(a,uint32(b)+24)
if fb==0{goto a1
}
fc= *_i32(a,uint32(b)+16)
cO=S+1
a3= *_i32(a,uint32(l0)+uint32(_consts[143]))
if uint32(cO)<uint32(a3){goto z
}
if a3!=0{goto a2
}
cP=256
a3:C=cP
a4:if uint32(C)<=uint32(cO){C=C<<1
goto a4
}
cQ= *_i32(a,uint32(l0)+uint32(_consts[144]))
fd= *_i32(a,uint32(l0)+uint32(_consts[145]))
fe= *_i32(a,uint32(cQ))
ff= *_i32(a,uint32(fe)+4)
a4=m.T0[ff].(func(*base.Module,int32,int32,int32)int32)(m,cQ,fd,C<<2)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
if a4==0{goto z
}
cR= *_i32(a,uint32(l0)+uint32(_consts[143]))
cS=(C-cR)<<2
if cS!=0{goto a5
}
a6: *_i32(a,uint32(l0)+uint32(_consts[145]))=a4
*_i32(a,uint32(l0)+uint32(_consts[143]))=C
z:fh= *_i32(a,uint32(l0)+uint32(_consts[145]))
*_i32(a,uint32(fh+S<<2))=fc
a5= *_i32(a,uint32(l0)+uint32(_consts[136]))
cT=a5+1
*_i32(a,uint32(l0)+uint32(_consts[136]))=cT
T= *_i32(a,uint32(b)+24)
a6=0
if T==a6{g=a6
goto A
}
fi=int32(*_u8(a,uint32(T)))
if fi==0{g=a6
goto A
}
cU=1
fj=Fn37997(m,T+cU)
a=m.M
g=fj+cU
A:U=g+cT
a7= *_i32(a,uint32(l0)+uint32(_consts[143]))
if uint32(U)<uint32(a7){goto B
}
if a7!=0{goto a7
}
cV=256
a8:D=cV
a9:if uint32(D)<=uint32(U){D=D<<1
goto a9
}
cW= *_i32(a,uint32(l0)+uint32(_consts[144]))
fk= *_i32(a,uint32(l0)+uint32(_consts[145]))
fl= *_i32(a,uint32(cW))
fm= *_i32(a,uint32(fl)+4)
a8=m.T0[fm].(func(*base.Module,int32,int32,int32)int32)(m,cW,fk,D<<2)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
if a8==0{goto B
}
cX= *_i32(a,uint32(l0)+uint32(_consts[143]))
cY=(D-cX)<<2
if cY!=0{goto ba
}
bb: *_i32(a,uint32(l0)+uint32(_consts[145]))=a8
*_i32(a,uint32(l0)+uint32(_consts[143]))=D
B:if g==0{goto C
}
cZ=g&3
c0= *_i32(a,uint32(l0)+uint32(_consts[145]))
c1=0
if 4<=uint32(g){goto bc
}
bb=c1
bd:c3=2
bc=bb<<(uint(c3)%32)+a5<<(uint(c3)%32)+c0+4
bd=bb+T
c4=cZ
be:fs=int32(*_i8(a,uint32(bd)))
*_i32(a,uint32(bc))=fs
c5=1
c6=c4-c5
if c6!=0{bc=bc+4
bd=bd+c5
c4=c6
goto be
}
C: *_i32(a,uint32(l0)+uint32(_consts[136]))=U
ft= *_i32(a,uint32(b)+16)
c7=U+1
be= *_i32(a,uint32(l0)+uint32(_consts[143]))
if uint32(c7)<uint32(be){goto D
}
if be!=0{goto bf
}
c8=256
bg:F=c8
bh:if uint32(F)<=uint32(c7){F=F<<1
goto bh
}
c9= *_i32(a,uint32(l0)+uint32(_consts[144]))
fu= *_i32(a,uint32(l0)+uint32(_consts[145]))
fv= *_i32(a,uint32(c9))
fw= *_i32(a,uint32(fv)+4)
bf=m.T0[fw].(func(*base.Module,int32,int32,int32)int32)(m,c9,fu,F<<2)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
if bf==0{goto D
}
da= *_i32(a,uint32(l0)+uint32(_consts[143]))
db=(F-da)<<2
if db!=0{goto bi
}
bj: *_i32(a,uint32(l0)+uint32(_consts[145]))=bf
*_i32(a,uint32(l0)+uint32(_consts[143]))=F
D:fy= *_i32(a,uint32(l0)+uint32(_consts[145]))
*_i32(a,uint32(fy+U<<2))=ft
fz= *_i32(a,uint32(l0)+uint32(_consts[136]))
dc=fz+1
*_i32(a,uint32(l0)+uint32(_consts[136]))=dc
ae=dc
E:fA= *_i32(a,uint32(l2)+12)
if fA!=0{goto bk
}
V=ae
bl:fV= *_i32(a,uint32(l0)+444)
if uint32(V)<uint32(fV){goto bm
}
fX= *_i32(a,uint32(l0)+uint32(_consts[137]))
if fX!=0{goto F
}
*_i32(a,uint32(l0)+uint32(_consts[137]))=1
*_i32(a,uint32(l0)+uint32(_consts[138]))=0
F:dq=V+1
bk= *_i32(a,uint32(l0)+uint32(_consts[143]))
if uint32(dq)<uint32(bk){goto G
}
if bk!=0{goto bn
}
dr=256
bo:I=dr
bp:if uint32(I)<=uint32(dq){I=I<<1
goto bp
}
ds= *_i32(a,uint32(l0)+uint32(_consts[144]))
fY= *_i32(a,uint32(l0)+uint32(_consts[145]))
fZ= *_i32(a,uint32(ds))
f0= *_i32(a,uint32(fZ)+4)
bl=m.T0[f0].(func(*base.Module,int32,int32,int32)int32)(m,ds,fY,I<<2)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
if bl==0{goto G
}
dt= *_i32(a,uint32(l0)+uint32(_consts[143]))
du=(I-dt)<<2
if du!=0{goto bq
}
br: *_i32(a,uint32(l0)+uint32(_consts[145]))=bl
*_i32(a,uint32(l0)+uint32(_consts[143]))=I
G:f2= *_i32(a,uint32(l0)+uint32(_consts[145]))
*_i32(a,uint32(f2+V<<2))=62
f3= *_i32(a,uint32(l0)+uint32(_consts[136]))
dv=f3+1
*_i32(a,uint32(l0)+uint32(_consts[136]))=dv
if dv==0{goto H
}
Fn14482(m,l0)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
f5= *_i32(a,uint32(l0)+420)
if f5==2{goto H
}
f6= *_i32(a,uint32(l0)+uint32(_consts[139]))
Fn14471(m,10,f6)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
f8= *_i32(a,uint32(l0)+uint32(_consts[140]))
*_i32(a,uint32(l0)+uint32(_consts[140]))=f8+1
H:f9= *_i32(a,uint32(l0)+uint32(_consts[141]))
if l1!=f9{goto bs
}
bt:return
M:W=bn
bu:bo= *_i32(a,uint32(W)+20)
if bo==0{goto bv
}
dx=Fn14443(m,bo,9322431)
a=m.M
if dx==0{d=W
goto O
}
bv:bp= *_i32(a,uint32(W))
if bp!=0{W=bp
goto bu
}
goto N
P:X=bq
bw:br= *_i32(a,uint32(X)+20)
if br==0{goto bx
}
dy=Fn14443(m,br,9254358)
a=m.M
if dy==0{b=X
goto R
}
bx:bs= *_i32(a,uint32(X))
if bs!=0{X=bs
goto bw
}
goto Q
S:dA= *_i32(a,uint32(l0)+uint32(_consts[141]))
if dA<0{goto by
}
bz: *_i32(a,uint32(l0)+uint32(_consts[147]))=af
goto d
by: *_i32(a,uint32(l0)+uint32(_consts[141]))=l1
goto bz
a:return
T: *_i32(a,uint32(l0)+uint32(_consts[141]))=l1
goto U
W:bu=ag
goto X
Z:base.MemoryFill(m,ah+bw<<2,int32(0),bx)
goto aa
ab:j=bB
k=bA+bz
bA:dO=int32(*_i8(a,uint32(j)+uint32(_consts[148])))
*_i32(a,uint32(k+12))=dO
dP=int32(*_i8(a,uint32(j)+uint32(_consts[149])))
*_i32(a,uint32(k+8))=dP
bC=4
dQ=int32(*_i8(a,uint32(j)+uint32(_consts[150])))
*_i32(a,uint32(k+bC))=dQ
dR=int32(*_i8(a,uint32(j)+uint32(_consts[142])))
*_i32(a,uint32(k))=dR
ai=j+bC
if h&-4!=ai{j=ai
k=k+16
goto bA
}
if by==0{goto g
}
aj=ai
goto ac
ae:dU= *_i32(a,uint32(l0)+uint32(_consts[141]))
if dU<0{goto bB
}
bC: *_i32(a,uint32(l0)+uint32(_consts[147]))=c
goto h
bB: *_i32(a,uint32(l0)+uint32(_consts[141]))=l1
goto bC
af:J=c
goto ao
ag:bH=an
goto ah
aj:base.MemoryFill(m,ao+bJ<<2,int32(0),bK)
goto ak
al:o=bM+bN
ap=bO
bD:Z=ap+l
d2=int32(*_i8(a,uint32(Z)))
*_i32(a,uint32(o))=d2
bP=4
d3=int32(*_i8(a,uint32(Z+1)))
*_i32(a,uint32(o+bP))=d3
d4=int32(*_i8(a,uint32(Z+2)))
*_i32(a,uint32(o+8))=d4
d5=int32(*_i8(a,uint32(Z+3)))
*_i32(a,uint32(o+12))=d5
aq=ap+bP
if e&-4!=aq{o=o+16
ap=aq
goto bD
}
if bL==0{goto k
}
ar=aq
goto am
s:eZ= *_i32(a,uint32(b)+24)
if eZ==0{goto bE
}
e0=int32(*(*uint8)(unsafe.Add(a,_consts[151])))
if e0==0{y=0
goto bF
}
e1=Fn37997(m,9608264)
a=m.M
y=e1+1
bF:Q=y+ac
aX= *_i32(a,uint32(l0)+uint32(_consts[143]))
if uint32(Q)<uint32(aX){goto I
}
if aX!=0{goto bG
}
cC=256
bH:z=cC
bI:if uint32(z)<=uint32(Q){z=z<<1
goto bI
}
cD= *_i32(a,uint32(l0)+uint32(_consts[144]))
e2= *_i32(a,uint32(l0)+uint32(_consts[145]))
e3= *_i32(a,uint32(cD))
e4= *_i32(a,uint32(e3)+4)
aY=m.T0[e4].(func(*base.Module,int32,int32,int32)int32)(m,cD,e2,z<<2)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
if aY==0{goto I
}
cE= *_i32(a,uint32(l0)+uint32(_consts[143]))
cF=(z-cE)<<2
if cF!=0{goto bJ
}
bK: *_i32(a,uint32(l0)+uint32(_consts[145]))=aY
*_i32(a,uint32(l0)+uint32(_consts[143]))=z
I:if y==0{R=Q
goto c
}
cG=y&3
cH=ac<<2
cI= *_i32(a,uint32(l0)+uint32(_consts[145]))
cJ=0
if 4<=uint32(y){goto bL
}
a0=cJ
bM:a1=a0+9608263
a2=cI+(cH+a0<<2)
cL=cG
bN:fa=int32(*_i8(a,uint32(a1)))
*_i32(a,uint32(a2))=fa
cM=1
cN=cL-cM
if cN!=0{a1=a1+cM
a2=a2+4
cL=cN
goto bN
}
R=Q
goto c
b:if b==0{ae=P
goto E
}
ac=P
goto s
aq:bT=au
goto ar
at:base.MemoryFill(m,av+bV<<2,int32(0),bW)
goto au
av:r=b0
s=bY+bZ
bO:ee=int32(*_i8(a,uint32(r)+uint32(_consts[152])))
*_i32(a,uint32(s+12))=ee
ef=int32(*_i8(a,uint32(r)+uint32(_consts[153])))
*_i32(a,uint32(s+8))=ef
b1=4
eg=int32(*_i8(a,uint32(r)+uint32(_consts[154])))
*_i32(a,uint32(s+b1))=eg
eh=int32(*_i8(a,uint32(r)+uint32(_consts[146])))
*_i32(a,uint32(s))=eh
aw=r+b1
if p&-4!=aw{r=aw
s=s+16
goto bO
}
if bX==0{goto m
}
ax=aw
goto aw
ay:b6=aA
goto az
aB:base.MemoryFill(m,aB+b8<<2,int32(0),b9)
goto aC
aD:cc=aE
goto aE
aG:base.MemoryFill(m,aF+ce<<2,int32(0),cf)
goto aH
aI:v=aC<<2+ch+16
aG=ci
bP:aa=aG+L
ev=int32(*_i8(a,uint32(aa)))
*_i32(a,uint32(v-12))=ev
ew=int32(*_i8(a,uint32(aa+1)))
*_i32(a,uint32(v-8))=ew
cj=4
ex=int32(*_i8(a,uint32(aa+2)))
*_i32(a,uint32(v-cj))=ex
ey=int32(*_i8(a,uint32(aa+3)))
*_i32(a,uint32(v))=ey
aH=aG+cj
if f&-4!=aH{v=v+16
aG=aH
goto bP
}
if cg==0{goto q
}
aI=aH
goto aJ
aL:cp=aL
goto aM
aO:base.MemoryFill(m,aM+cr<<2,int32(0),cs)
goto aP
aQ:cw=bm<<1
goto aR
aT: *_i32(a,uint32(l0)+uint32(_consts[141]))=aT
goto aU
aV:S=0
goto y
aW:cy=aV
goto aX
aZ:base.MemoryFill(m,aW+cA<<2,int32(0),cB)
goto a0
bE:S=ac
goto y
bG:cC=aX
goto bH
bJ:base.MemoryFill(m,aY+cE<<2,int32(0),cF)
goto bK
bL:A=cJ
B=cH+cI
bQ:e6=int32(*_i8(a,uint32(A)+uint32(_consts[155])))
*_i32(a,uint32(B+12))=e6
e7=int32(*_i8(a,uint32(A)+uint32(_consts[156])))
*_i32(a,uint32(B+8))=e7
cK=4
e8=int32(*_i8(a,uint32(A)+uint32(_consts[157])))
*_i32(a,uint32(B+cK))=e8
e9=int32(*_i8(a,uint32(A)+uint32(_consts[151])))
*_i32(a,uint32(B))=e9
aZ=A+cK
if y&-4!=aZ{A=aZ
B=B+16
goto bQ
}
if cG==0{R=Q
goto c
}
a0=aZ
goto bM
a1:ae=S
goto E
a2:cP=a3
goto a3
a5:base.MemoryFill(m,a4+cR<<2,int32(0),cS)
goto a6
a7:cV=a7
goto a8
ba:base.MemoryFill(m,a8+cX<<2,int32(0),cY)
goto bb
bc:E=a5<<2+c0+16
a9=c1
bR:ad=a9+T
fo=int32(*_i8(a,uint32(ad)))
*_i32(a,uint32(E-12))=fo
fp=int32(*_i8(a,uint32(ad+1)))
*_i32(a,uint32(E-8))=fp
c2=4
fq=int32(*_i8(a,uint32(ad+2)))
*_i32(a,uint32(E-c2))=fq
fr=int32(*_i8(a,uint32(ad+3)))
*_i32(a,uint32(E))=fr
ba=a9+c2
if g&-4!=ba{E=E+16
a9=ba
goto bR
}
if cZ==0{goto C
}
bb=ba
goto bd
bf:c8=be
goto bg
bi:base.MemoryFill(m,bf+da<<2,int32(0),db)
goto bj
bk:if ae==0{goto J
}
Fn14482(m,l0)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
fC= *_i32(a,uint32(l0)+420)
if fC==2{goto J
}
fD= *_i32(a,uint32(l0)+uint32(_consts[139]))
Fn14471(m,10,fD)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
fF= *_i32(a,uint32(l0)+uint32(_consts[140]))
*_i32(a,uint32(l0)+uint32(_consts[140]))=fF+1
J:fG= *_i32(a,uint32(l0)+uint32(_consts[141]))
if l1!=fG{goto bS
}
bT:dd= *_i32(a,uint32(l0)+uint32(_consts[136]))
de=dd+1
bg= *_i32(a,uint32(l0)+uint32(_consts[143]))
if uint32(de)<uint32(bg){goto K
}
if bg!=0{goto bU
}
df=256
bV:G=df
bW:if uint32(G)<=uint32(de){G=G<<1
goto bW
}
dg= *_i32(a,uint32(l0)+uint32(_consts[144]))
fH= *_i32(a,uint32(l0)+uint32(_consts[145]))
fI= *_i32(a,uint32(dg))
fJ= *_i32(a,uint32(fI)+4)
bh=m.T0[fJ].(func(*base.Module,int32,int32,int32)int32)(m,dg,fH,G<<2)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
if bh==0{goto K
}
dh= *_i32(a,uint32(l0)+uint32(_consts[143]))
di=(G-dh)<<2
if di!=0{goto bX
}
bY: *_i32(a,uint32(l0)+uint32(_consts[145]))=bh
*_i32(a,uint32(l0)+uint32(_consts[143]))=G
K:fL= *_i32(a,uint32(l0)+uint32(_consts[145]))
*_i32(a,uint32(fL+dd<<2))=91
fM= *_i32(a,uint32(l0)+uint32(_consts[136]))
*_i32(a,uint32(l0)+uint32(_consts[136]))=fM+1
fN= *_i32(a,uint32(l2)+12)
Fn14485(m,l0,16,0,fN)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
dj= *_i32(a,uint32(l0)+uint32(_consts[136]))
dk=dj+1
bi= *_i32(a,uint32(l0)+uint32(_consts[143]))
if uint32(dk)<uint32(bi){goto L
}
if bi!=0{goto bZ
}
dl=256
b0:H=dl
b1:if uint32(H)<=uint32(dk){H=H<<1
goto b1
}
dm= *_i32(a,uint32(l0)+uint32(_consts[144]))
fP= *_i32(a,uint32(l0)+uint32(_consts[145]))
fQ= *_i32(a,uint32(dm))
fR= *_i32(a,uint32(fQ)+4)
bj=m.T0[fR].(func(*base.Module,int32,int32,int32)int32)(m,dm,fP,H<<2)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
if bj==0{goto L
}
dn= *_i32(a,uint32(l0)+uint32(_consts[143]))
do=(H-dn)<<2
if do!=0{goto b2
}
b3: *_i32(a,uint32(l0)+uint32(_consts[145]))=bj
*_i32(a,uint32(l0)+uint32(_consts[143]))=H
L:fT= *_i32(a,uint32(l0)+uint32(_consts[145]))
*_i32(a,uint32(fT+dj<<2))=93
fU= *_i32(a,uint32(l0)+uint32(_consts[136]))
dp=fU+1
*_i32(a,uint32(l0)+uint32(_consts[136]))=dp
V=dp
goto bl
bS: *_i32(a,uint32(l0)+uint32(_consts[141]))=l1
goto bT
bU:df=bg
goto bV
bX:base.MemoryFill(m,bh+dh<<2,int32(0),di)
goto bY
bZ:dl=bi
goto b0
b2:base.MemoryFill(m,bj+dn<<2,int32(0),do)
goto b3
bm:fW= *_i32(a,uint32(l0)+uint32(_consts[141]))
if fW<0{goto b4
}
b5: *_i32(a,uint32(l0)+uint32(_consts[147]))=V
goto F
b4: *_i32(a,uint32(l0)+uint32(_consts[141]))=0
goto b5
bn:dr=bk
goto bo
bq:base.MemoryFill(m,bl+dt<<2,int32(0),du)
goto br
bs: *_i32(a,uint32(l0)+uint32(_consts[141]))=l1
goto bt
}
func Fn20679(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var e,kp,kq,kr,b,ks,kt,ku,eD,kv,kw,q,kx,ky,kz,eE int32
var kA,kB,kC,bq,eF,g,aw,kD,kE,eG,kF,br,kG,c,eH,d int32
var eI,eJ,j,bs,ax,eK,r,kH,f,kI,bt,s,eL,ay,P,t int32
var bu,Q,bv,R,eM,eN,kJ,kK,kL,kM,kN,kO,kP,kQ,kR,kS int32
var kT,kU,kV,kW,kX,eO,kY,eP,bw,kZ,u,bx,S,T,eQ,eR int32
var az,by,bz,U,eS,eT,eU,bA,bB,eV,v,bC,bD,eW,eX,bE int32
var eY,bF,eZ,bG,e0,bH,e1,e2,e3,e4,e5,k0,e6,k1,e7,bI int32
var k2,w,bJ,V,W,e8,e9,aA,bK,bL,X,fa,fb,fc,bM,bN int32
var fd,x,bO,bP,fe,ff,bQ,fg,bR,fh,bS,fi,bT,fj,fk,fl int32
var fm,fn,k3,fo,k4,fp,bU,k5,y,bV,Y,Z,fq,fr,aB,bW int32
var bX,aa,fs,ft,fu,bY,bZ,fv,z,b0,b1,fw,fx,b2,fy,b3 int32
var fz,b4,fA,b5,fB,fC,fD,fE,fF,k6,fG,k7,b6,aC,b7,b8 int32
var k8,aD,b9,k9,la,A,lb,lc,ld,le,aE,lf,lg,lh,n,aF int32
var li,k,lj,ca,cb,fH,fI,aG,lk,cc,aH,fJ,fK,fL,fM,aI int32
var cd,aJ,fN,aK,aL,fO,fP,fQ,ce,fR,fS,fT,fU,fV,cf,fW int32
var fX,fY,cg,fZ,f0,aM,ll,l,lm,aN,ch,f1,f2,aO,ln,ci int32
var aP,f3,f4,f5,f6,aQ,cj,aR,f7,aS,aT,f8,f9,ck,ga,gb int32
var gc,gd,cl,ge,gf,gg,cm,gh,lo,gi,lp,lq,lr,gj,gk,cn int32
var ls,lt,B,co,ab,ac,gl,gm,aU,cp,cq,ad,gn,gp,gq,cr int32
var cs,gr,C,ct,cu,gs,gt,cv,gu,cw,gv,cx,gw,cy,gx,gy int32
var gz,gA,gB,lu,lv,lw,gC,gD,cz,lx,gE,ly,D,cA,E,cB int32
var gF,cC,cD,lz,ae,gG,gH,gI,gJ,cE,cF,gK,aV,gL,cG,gM int32
var cH,gN,cI,gO,gP,gQ,cJ,cK,gR,cL,gS,gT,cM,gU,gV,gW int32
var lA,lB,gX,aW,gY,lC,lD,aX,lE,gZ,g0,g1,g2,g3,g4,lF int32
var lG,o,lH,lI,lJ,lK,lL,lM,lN,lO,lP,lQ,lR,lS,lT,lU int32
var F,cN,af,ag,g5,g6,aY,cO,cP,ah,g7,g8,g9,cQ,cR,ha int32
var G,cS,cT,hb,hc,cU,hd,cV,he,cW,hf,cX,hg,hh,hi,hj int32
var hk,aZ,lV,lW,hl,ai,cY,hm,hn,cZ,ho,hp,hq,lX,hr,hs int32
var c0,lY,ht,lZ,H,c1,I,c2,hu,c3,c4,ma,aj,hv,hw,hx int32
var hy,c5,c6,hz,a0,hA,c7,hB,c8,hC,c9,hD,hE,hF,da,db int32
var hG,dc,hH,hI,dd,hJ,hK,hL,mb,de,hM,df,mc,hN,ak,dg int32
var hO,hP,dh,hQ,hR,hS,hT,hU,a1,md,J,di,K,dj,hV,dk int32
var dl,me,al,hW,hX,hY,hZ,dm,dn,h0,a2,h1,do,h2,dp,h3 int32
var dq,h4,h5,h6,dr,ds,h7,dt,h8,h9,du,ia,ib,ic,mf,dv int32
var dw,id,dx,am,mg,mh,dy,ie,ig,dz,ih,ii,dA,ij,ik,mi int32
var mj,dB,dC,il,dD,an,mk,ml,dE,im,in,dF,io,ip,dG,iq int32
var dH,mm,ir,is,dI,mn,dJ,it,iu,iv,iw,ix,iy,iz,iA,iB int32
var iC,iD,a3,iE,dK,iF,dL,ao,a4,iG,dM,iH,iI,a5,dN,iJ int32
var dO,iK,iL,a6,iM,mo,dP,iN,iO,dQ,ap,dR,dS,iP,dT,iQ int32
var a7,dU,iR,dV,iS,iT,a8,iU,dW,dX,iV,iW,a9,mp,mq,iX int32
var aq,dY,iY,iZ,dZ,i0,i1,i2,mr,i3,i4,i5,d0,ms,i6,mt int32
var L,d1,N,d2,i7,d3,d4,mu,ar,i8,i9,ja,jb,d5,d6,jc int32
var ba,jd,d7,je,d8,jf,d9,jg,jh,ji,ea,eb,jj,ec,jk,jl int32
var ed,jm,jn,jo,jp,jq,jr,js,bb,ee,ef,mv,mw,O,mx,my int32
var bc,mz,mA,bd,jt,eg,eh,ju,jv,ei,ej,jw,ek,jx,jy,jz int32
var jA,jB,jC,jD,jE,jF,jG,jH,jI,jJ,jK,el,jL,mB,em,be int32
var mC,en,jM,jN,eo,as,bf,jO,ep,jP,jQ,bg,eq,jR,er,jS int32
var jT,bh,jU,jV,es,jW,et,bi,mD,mE,mF,jX,mG,eu,jY,jZ int32
var bj,ev,ew,p,bk,mH,h,mI,mJ,mK,mL,mM,mN,mO,mP,mQ int32
var j0,ex,j1,mR,mS,mT,j2,mU,mV,ey,j3,ez,mW,mX,mY,j4 int32
var eA,j5,eB,bl,bm,bn,mZ,m0,bo,m1,m2,j6,m3,bp,j7,m4 int32
var j8,m5,m6,m7,m8,m9,na,eC,i,nb,nc,nd,ne,at,au,nf int32
var ng,av int32
var nh,ni,j9,nj,nk,ka,nl,nm,kb,nn,no,np,nq,nr,ns,nt int64
var nu,nv,nw,kc,kd,ke,nx,ny,kf,nz,nA,kg,kh,ki,nB,nC int64
var kj,kk,kl,nD,nE,km,kn,ko int64
_,_=m5,m7
e=0
kp=m.G0
kq=m.G4
if kp-kq<65536{goto k
}
kr=m.G0
b=kr-336
m.G0=b
ks= *_i32(a,uint32(l0)+148)
if ks==0{av=e
goto c
}
if l9!=0{goto l
}
m:if l8==0{goto n
}
eD= *_i32(a,uint32(l0)+4)
kv= *_i32(a,uint32(eD)+56)
if uint32(l10)<uint32(kv){av=e
goto c
}
if l1==0{goto o
}
bq=l2
eF=l3
g=eD
aw=e
p:if eF!=64{goto q
}
br= *_i32(a,uint32(g)+16)
kG= *_i32(a,uint32(g)+12)
c= *_i32(a,uint32(g)+24)
eH=c*5
d= *_i32(a,uint32(g)+28)
eI=d*3
eJ=c*d
j= *_i32(a,uint32(g)+20)
if j==95232{goto r
}
bs=128
s:ax=bs*c
eK=(eH+eI+eJ)<<10+c<<11+ax+1024
r=Fn18826(m,eK,9125920,197)
a=m.M
kH=m.ExcPending
if kH!=0{goto a
}
if r==0{at=e
au=aw
goto d
}
f=Fn17984(m)
a=m.M
kI=m.ExcPending
if kI!=0{goto a
}
if f==0{i=e
goto b
}
*_i32(a,uint32(b)+228)=d
*_i32(a,uint32(b)+224)=c
*_i32(a,uint32(b)+252)=c
*_i32(a,uint32(b)+244)=c
*_i32(a,uint32(b)+236)=d
bt=kG>>2
*_i32(a,uint32(b)+216)=bt
*_i32(a,uint32(b)+208)=c
*_i32(a,uint32(b)+200)=d
s=r+ax
eL=s+1024
*_i32(a,uint32(b)+220)=eL
ay=10
P=eL+eJ<<(uint(ay)%32)
t=P+eH<<(uint(ay)%32)
*_i32(a,uint32(b)+232)=t+d<<11
bu=t+eI<<(uint(ay)%32)
*_i32(a,uint32(b)+204)=bu
Q=c<<(uint(ay)%32)
bv=bu+Q
*_i32(a,uint32(b)+196)=bv
R=Q+P
eM=R+Q
*_i32(a,uint32(b)+248)=eM
eN=Q+eM
*_i32(a,uint32(b)+240)=eN
*_i32(a,uint32(b)+212)=b- -64
kJ= *_i32(a,uint32(l0)+8)
kK=Fn20659(m,f,kJ,l0+16,b+220)
a=m.M
kL=m.ExcPending
if kL!=0{goto a
}
if kK==0{i=e
goto b
}
kM= *_i32(a,uint32(l0)+12)
kN=Fn17987(m,f,kM,0)
a=m.M
kO=m.ExcPending
if kO!=0{goto a
}
if kN==0{i=e
goto b
}
kP=Fn17992(m,f,l0+112,32)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
if kP==0{i=e
goto b
}
kR=Fn17992(m,f,l6,32)
a=m.M
kS=m.ExcPending
if kS!=0{goto a
}
if kR==0{i=e
goto b
}
kT=Fn17992(m,f,bq,64)
a=m.M
kU=m.ExcPending
if kU!=0{goto a
}
if kT==0{i=e
goto b
}
kV=Fn17997(m,f,b+128,64)
a=m.M
kW=m.ExcPending
if kW!=0{goto a
}
if kV==0{i=e
goto b
}
kX= *_i32(a,uint32(l0)+188)
eO=kX<<10
if eO!=0{goto t
}
u:if d!=0{goto v
}
w:k0= *_i32(a,uint32(l0)+180)
e6=k0<<10
if e6!=0{goto x
}
y:if c!=0{goto z
}
k6= *_i32(a,uint32(l0)+172)
fG=k6<<10
if fG==0{goto h
}
k7= *_i32(a,uint32(l0)+168)
base.MemoryCopy(m,R,k7,fG)
h:b6=d<<10+t
aC=eN+Q
b7=d<<10
b8=e
A:k8= *_i32(a,uint32(l0)+12)
nn= *_i64(a,uint32(b)+184)
*_i64(a,uint32(b)+312)=nn
no= *_i64(a,uint32(b)+176)
*_i64(a,uint32(b)+304)=no
np= *_i64(a,uint32(b)+168)
*_i64(a,uint32(b)+296)=np
nq= *_i64(a,uint32(b)+160)
*_i64(a,uint32(b)+288)=nq
nr= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+280)=nr
ns= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+272)=ns
nt= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+264)=nt
nu= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+256)=nu
if d!=0{goto B
}
C:Fn18832(m,b+256,66)
a=m.M
lp=m.ExcPending
if lp!=0{goto a
}
if b7!=0{goto D
}
E:lr= *_i32(a,uint32(b)+236)
if lr!=0{goto F
}
G:Fn20667(m,b+220,b+232,b+248)
a=m.M
lv=m.ExcPending
if lv!=0{goto a
}
lw= *_i32(a,uint32(b)+252)
if lw!=0{goto H
}
I:lB= *_i32(a,uint32(b)+244)
if lB!=0{goto J
}
K:Fn20656(m,b+240,j,r,ax)
a=m.M
lG=m.ExcPending
if lG!=0{goto a
}
o=0
lH= *_i32(a,uint32(l0)+12)
lI=Fn17987(m,f,lH,o)
a=m.M
lJ=m.ExcPending
if lJ!=0{goto a
}
if lI==0{i=o
goto b
}
lK=Fn17992(m,f,bq,64)
a=m.M
lL=m.ExcPending
if lL!=0{goto a
}
if lK==0{i=o
goto b
}
lM=Fn17992(m,f,r,ax)
a=m.M
lN=m.ExcPending
if lN!=0{goto a
}
if lM==0{i=o
goto b
}
lO=Fn17997(m,f,b- -64,bt)
a=m.M
lP=m.ExcPending
if lP!=0{goto a
}
if lO==0{i=o
goto b
}
lQ= *_i32(a,uint32(l0)+12)
lR= *_i32(a,uint32(g)+8)
lS=Fn20663(m,s,b- -64,bt,f,lQ,lR)
a=m.M
lT=m.ExcPending
if lT!=0{goto a
}
if lS==0{i=o
goto b
}
lU=m.G0
F=lU-16
cN=256
af=1
L:ag=int32(uint32(cN)>>1)
if 0<af{goto M
}
N:hj=af<<1
if hj<256{cN=ag
af=hj
goto L
}
if d!=0{goto O
}
P:lX= *_i32(a,uint32(b)+236)
if lX!=0{goto Q
}
R:if c!=0{goto S
}
T:if d!=0{goto U
}
V:ik= *_i32(a,uint32(b)+252)
if ik!=0{goto W
}
X:dH=0
mm= *_i32(a,uint32(b)+244)
if mm!=0{goto Y
}
a3=dH
Z:if d!=0{goto aa
}
a6=dH
ab:if a3==0{goto ac
}
iM=0
mo= *_i32(a,uint32(b)+240)
dP=mo
iN=iM
iO=iM
ad:dQ=0
ap=iO
ae:dR= *_i32(a,uint32(dQ+dP))
dS= -1
iP=31
dT=(dR^dS)>>(uint(iP)%32)
*_i32(a,uint32(b)+256)=dT
iQ=dT^dS
*_i32(a,uint32(b)+256)=iQ
a7=iQ&(0-dR)|dT&dR
dU=(ap-a7^a7|(ap^a7)^ap)>>(uint(iP)%32)
*_i32(a,uint32(b)+256)=dU
iR=dU^dS
*_i32(a,uint32(b)+256)=iR
dV=iR&ap|dU&a7
iS=dQ+4
if iS!=1024{dQ=iS
ap=dV
goto ae
}
iT=iN+1
if iT!=a3{dP=dP+1024
iN=iT
iO=dV
goto ad
}
a8=dV
af:iU= *_i32(a,uint32(g)+36)
dW=br-iU
dX=j-iU
iV=((a6-dW^dW|(dW^a6)^a6)&(a8-dX^dX|(a8^dX)^a8)^ -1)>>31
*_i32(a,uint32(b)+256)=iV
if iV!=0{goto i
}
if c!=0{goto ag
}
i3=a3
ah:if i3==0{goto ai
}
i4=0
i5=i4
d0=i4
aj:ms= *_i32(a,uint32(b)+240)
i6=ms+d0
mt=m.G0
L=mt-16
d1=256
N=1
ak:d2=int32(uint32(d1)>>1)
if d2!=0{goto al
}
ea=N<<1
am:if ea<256{d1=d2
N=ea
goto ak
}
eb=0
an:jj=i6+eb
ko=int64(*_u32(a,uint32(jj)))
ec=base.I32_wrap_i64(int64(uint64(ko*8395782&4294967294*8380417+ko*41978)>>32))
jk=ec-8380417
jl= -1
ed=jk&(ec^jl)>>31
*_i32(a,uint32(L)+12)=ed
jm=ed^jl
*_i32(a,uint32(L)+12)=jm
*_i32(a,uint32(jj))=jk&jm|ec&ed
jn=eb+4
if jn!=1024{eb=jn
goto an
}
jo=i5+1
jp= *_i32(a,uint32(b)+244)
if uint32(jo)<uint32(jp){i5=jo
d0=d0+1024
goto aj
}
jq=jp
ao:if c!=0{goto ap
}
em=jq
aq:be=0
if em!=0{goto ar
}
bh=be
as:if c!=0{goto at
}
bj=be
au:ev= *_i32(a,uint32(g)+40)
if 0<=bh-j^j|(j^bh)^bh{goto av
}
ew=(ev-bj^bj|(bj^ev)^ev)>>31
aw: *_i32(a,uint32(b)+256)=ew
if ew!=0{goto i
}
p=b+196
bk=0
mH=m.G0
h=mH-32
m.G0=h
if l8==bk{eC=bk
goto j
}
mI= *_i32(a,uint32(g)+16)
mJ= *_i32(a,uint32(g)+56)
mK=Fn18862(m,h,l8,mJ)
a=m.M
mL=m.ExcPending
if mL!=0{goto a
}
if mK==0{goto e
}
mM= *_i32(a,uint32(p)+16)
mN= *_i32(a,uint32(p)+20)
mO=Fn18872(m,h,mM,mN)
a=m.M
mP=m.ExcPending
if mP!=0{goto a
}
if mO==0{goto e
}
mQ= *_i32(a,uint32(p)+4)
if mQ!=0{goto ax
}
ay:mV= *_i32(a,uint32(p)+8)
ey= *_i32(a,uint32(p)+12)
j3= *_i32(a,uint32(g)+40)
ez=ey+j3
mW=Fn18855(m,h,ez,h+28)
a=m.M
mX=m.ExcPending
if mX!=0{goto a
}
if mW==0{goto e
}
if ez!=0{goto az
}
aA:if 0<ey{goto aB
}
aC:m5=Fn18868(m,h)
a=m.M
m6=m.ExcPending
if m6!=0{goto a
}
eC=1
j:m.G0=h+32
i=eC
b:Fn17985(m,f)
a=m.M
nb=m.ExcPending
if nb!=0{goto a
}
Fn18831(m,r,eK,9125920,303)
a=m.M
nc=m.ExcPending
if nc!=0{goto a
}
Fn18832(m,b+128,64)
a=m.M
nd=m.ExcPending
if nd!=0{goto a
}
Fn18832(m,b- -64,64)
a=m.M
ne=m.ExcPending
if ne!=0{goto a
}
at=i
au=aw
d:Fn17985(m,au)
a=m.M
nf=m.ExcPending
if nf!=0{goto a
}
Fn18832(m,b,64)
a=m.M
ng=m.ExcPending
if ng!=0{goto a
}
av=at
c:m.G0=b+336
return av
k:base.Wasm_trap_unreachable()
for{}
l:kt= *_i32(a,uint32(l0)+4)
ku= *_i32(a,uint32(kt)+56)
*_i32(a,uint32(l9))=ku
goto m
n:av=base.B2i32(l9!=0)
goto c
o:kw= *_i32(a,uint32(l0)+12)
q=Fn20677(m,kw,l0+48,l7,0,l4,l5)
a=m.M
kx=m.ExcPending
if kx!=0{goto a
}
if q==0{av=e
goto c
}
ky=Fn17992(m,q,l2,l3)
a=m.M
kz=m.ExcPending
if kz!=0{goto a
}
if ky==0{at=e
au=q
goto d
}
eE=64
kA=Fn17997(m,q,b,eE)
a=m.M
kB=m.ExcPending
if kB!=0{goto a
}
if kA==0{at=e
au=q
goto d
}
kC= *_i32(a,uint32(l0)+4)
bq=b
eF=eE
g=kC
aw=q
goto p
a:return 0
q:Fn17928(m)
a=m.M
kD=m.ExcPending
if kD!=0{goto a
}
Fn17929(m,9125920,186,8802221)
a=m.M
kE=m.ExcPending
if kE!=0{goto a
}
eG=0
Fn17930(m,57,142,eG,eG)
a=m.M
kF=m.ExcPending
if kF!=0{goto a
}
at=e
au=aw
goto d
r:bs=192
goto s
t:kY= *_i32(a,uint32(l0)+184)
base.MemoryCopy(m,t,kY,eO)
goto u
v:eP=d
bw=t
aD:kZ=m.G0
u=kZ-16
bx=256
S=1
aE:T=int32(uint32(bx)>>1)
if 0<S{goto aF
}
aG:e4=S<<1
if e4<256{bx=T
S=e4
goto aE
}
e5=eP-1
if e5!=0{eP=e5
bw=bw+1024
goto aD
}
goto w
aF:eQ=2
eR=0
az=eR
by=bw
bz=eR
aH:if T!=0{goto aI
}
aJ:e3=bz+1
if e3!=S{az=az+bx&510
by=by+T<<3
bz=e3
goto aH
}
goto aG
aI:nh=int64(*_u32(a,uint32(S<<(uint(eQ)%32)+24439360+bz<<2)))
U=by
eS=az
aK:eT= *_i32(a,uint32(U))
eU=U+T<<(uint(eQ)%32)
ni=int64(*_u32(a,uint32(eU)))
j9=ni*nh
bA=base.I32_wrap_i64(int64(uint64(j9*4236238847&4294967295*8380417+j9)>>32))
bB=8380417
eV=bA-bB
v= -1
bC=31
bD=eV&(bA^v)>>(uint(bC)%32)
*_i32(a,uint32(u)+12)=bD
eW=bD^v
*_i32(a,uint32(u)+12)=eW
eX=eV&eW|bA&bD
bE=eT+eX
eY=bE-bB
bF=eY&(bE^v)>>(uint(bC)%32)
*_i32(a,uint32(u)+12)=bF
eZ=bF^v
*_i32(a,uint32(u)+12)=eZ
*_i32(a,uint32(U))=eZ&eY|bE&bF
bG=eT-eX
e0=bG+bB
bH=bG&(e0^v)>>(uint(bC)%32)
*_i32(a,uint32(u)+12)=bH
e1=bH^v
*_i32(a,uint32(u)+12)=e1
*_i32(a,uint32(eU))=e1&bG|e0&bH
e2=eS+1
if uint32(e2)<uint32(T+az){U=U+4
eS=e2
goto aK
}
goto aJ
x:k1= *_i32(a,uint32(l0)+176)
base.MemoryCopy(m,P,k1,e6)
goto y
z:e7=c
bI=P
aL:k2=m.G0
w=k2-16
bJ=256
V=1
aM:W=int32(uint32(bJ)>>1)
if 0<V{goto aN
}
aO:fm=V<<1
if fm<256{bJ=W
V=fm
goto aM
}
fn=e7-1
if fn!=0{e7=fn
bI=bI+1024
goto aL
}
k3= *_i32(a,uint32(l0)+172)
fo=k3<<10
if fo!=0{goto aP
}
aQ:fp=c
bU=R
aR:k5=m.G0
y=k5-16
bV=256
Y=1
aS:Z=int32(uint32(bV)>>1)
if 0<Y{goto aT
}
aU:fE=Y<<1
if fE<256{bV=Z
Y=fE
goto aS
}
fF=fp-1
if fF!=0{fp=fF
bU=bU+1024
goto aR
}
goto h
aN:e8=2
e9=0
aA=e9
bK=bI
bL=e9
aV:if W!=0{goto aW
}
aX:fl=bL+1
if fl!=V{aA=aA+bJ&510
bK=bK+W<<3
bL=fl
goto aV
}
goto aO
aW:nj=int64(*_u32(a,uint32(V<<(uint(e8)%32)+24439360+bL<<2)))
X=bK
fa=aA
aY:fb= *_i32(a,uint32(X))
fc=X+W<<(uint(e8)%32)
nk=int64(*_u32(a,uint32(fc)))
ka=nk*nj
bM=base.I32_wrap_i64(int64(uint64(ka*4236238847&4294967295*8380417+ka)>>32))
bN=8380417
fd=bM-bN
x= -1
bO=31
bP=fd&(bM^x)>>(uint(bO)%32)
*_i32(a,uint32(w)+12)=bP
fe=bP^x
*_i32(a,uint32(w)+12)=fe
ff=fd&fe|bM&bP
bQ=fb+ff
fg=bQ-bN
bR=fg&(bQ^x)>>(uint(bO)%32)
*_i32(a,uint32(w)+12)=bR
fh=bR^x
*_i32(a,uint32(w)+12)=fh
*_i32(a,uint32(X))=fh&fg|bQ&bR
bS=fb-ff
fi=bS+bN
bT=bS&(fi^x)>>(uint(bO)%32)
*_i32(a,uint32(w)+12)=bT
fj=bT^x
*_i32(a,uint32(w)+12)=fj
*_i32(a,uint32(fc))=fj&bS|fi&bT
fk=fa+1
if uint32(fk)<uint32(W+aA){X=X+4
fa=fk
goto aY
}
goto aX
aP:k4= *_i32(a,uint32(l0)+168)
base.MemoryCopy(m,R,k4,fo)
goto aQ
aT:fq=2
fr=0
aB=fr
bW=bU
bX=fr
aZ:if Z!=0{goto a0
}
a1:fD=bX+1
if fD!=Y{aB=aB+bV&510
bW=bW+Z<<3
bX=fD
goto aZ
}
goto aU
a0:nl=int64(*_u32(a,uint32(Y<<(uint(fq)%32)+24439360+bX<<2)))
aa=bW
fs=aB
a2:ft= *_i32(a,uint32(aa))
fu=aa+Z<<(uint(fq)%32)
nm=int64(*_u32(a,uint32(fu)))
kb=nm*nl
bY=base.I32_wrap_i64(int64(uint64(kb*4236238847&4294967295*8380417+kb)>>32))
bZ=8380417
fv=bY-bZ
z= -1
b0=31
b1=fv&(bY^z)>>(uint(b0)%32)
*_i32(a,uint32(y)+12)=b1
fw=b1^z
*_i32(a,uint32(y)+12)=fw
fx=fv&fw|bY&b1
b2=ft+fx
fy=b2-bZ
b3=fy&(b2^z)>>(uint(b0)%32)
*_i32(a,uint32(y)+12)=b3
fz=b3^z
*_i32(a,uint32(y)+12)=fz
*_i32(a,uint32(aa))=fz&fy|b2&b3
b4=ft-fx
fA=b4+bZ
b5=b4&(fA^z)>>(uint(b0)%32)
*_i32(a,uint32(y)+12)=b5
fB=b5^z
*_i32(a,uint32(y)+12)=fB
*_i32(a,uint32(fu))=fB&b4|fA&b5
fC=fs+1
if uint32(fC)<uint32(Z+aB){aa=aa+4
fs=fC
goto a2
}
goto a1
B:aD=b6
b9=0
a3:k9=b9+b8
*_u16(a,uint32(b)+320)=uint16(k9)
la=m.G0
A=la-640
m.G0=A
lb=Fn17987(m,f,k8,0)
a=m.M
lc=m.ExcPending
if lc!=0{goto a
}
if lb!=1{goto f
}
ld=Fn17992(m,f,b+256,66)
a=m.M
le=m.ExcPending
if le!=0{goto a
}
if ld!=1{goto f
}
if br==524288{goto a4
}
aE=576
a5:lf=Fn17997(m,f,A,aE)
a=m.M
lg=m.ExcPending
if lg!=0{goto a
}
if lf!=1{goto f
}
lh=m.G0
n=lh-16
m.G0=n
if aE<0{goto g
}
*_i32(a,uint32(n)+12)=aE
*_i32(a,uint32(n)+4)=A
*_i32(a,uint32(n)+8)=A
if br==524288{goto a6
}
aM=n+4
ll=m.G0
l=ll-16
lm= *_i32(a,uint32(aM)+8)
aN=0
ch=lm
a7:if uint32(ch)<9{goto g
}
f1=9
f2=ch-f1
*_i32(a,uint32(aM)+8)=f2
aO= *_i32(a,uint32(aM))
*_i32(a,uint32(aM))=aO+f1
ln=int32(*_u8(a,uint32(aO)+8))
ci= *_i32(a,uint32(aO)+4)
aP=131072
f3= *_i32(a,uint32(aO))
f4=262143
f5=f3&f4
f6=aP-f5
aQ=31
cj=f6>>(uint(aQ)%32)
*_i32(a,uint32(l)+12)=cj
aR= -1
f7=cj^aR
*_i32(a,uint32(l)+12)=f7
aS=aD+aN
aT=8511489
*_i32(a,uint32(aS))=f7&f6|cj&(aT-f5)
f8=ci<<14&245760|int32(uint32(f3)>>18)
f9=aP-f8
ck=f9>>(uint(aQ)%32)
*_i32(a,uint32(l)+12)=ck
ga=ck^aR
*_i32(a,uint32(l)+12)=ga
gb=4
*_i32(a,uint32(aS+gb))=ga&f9|ck&(aT-f8)
gc=int32(uint32(ci)>>(uint(gb)%32))&f4
gd=aP-gc
cl=gd>>(uint(aQ)%32)
*_i32(a,uint32(l)+12)=cl
ge=cl^aR
*_i32(a,uint32(l)+12)=ge
*_i32(a,uint32(aS+8))=ge&gd|cl&(aT-gc)
gf=ln<<10|int32(uint32(ci)>>22)
gg=aP-gf
cm=gg>>(uint(aQ)%32)
*_i32(a,uint32(l)+12)=cm
gh=cm^aR
*_i32(a,uint32(l)+12)=gh
*_i32(a,uint32(aS+12))=gh&gg|cm&(aT-gf)
if uint32(aN)<1008{aN=aN+16
ch=f2
goto a7
}
g:m.G0=n+16
f:Fn18832(m,A,640)
a=m.M
lo=m.ExcPending
if lo!=0{goto a
}
m.G0=A+640
gi=b9+1
if d!=gi{aD=aD+1024
b9=gi
goto a3
}
goto C
a4:aE=640
goto a5
a6:aF=n+4
li=m.G0
k=li-16
lj= *_i32(a,uint32(aF)+8)
ca=lj
cb=0
a8:if uint32(ca)<10{goto a9
}
fH=10
fI=ca-fH
*_i32(a,uint32(aF)+8)=fI
aG= *_i32(a,uint32(aF))
*_i32(a,uint32(aF))=aG+fH
lk=int32(*_u16(a,uint32(aG)+8))
cc= *_i32(a,uint32(aG)+4)
aH=524288
fJ= *_i32(a,uint32(aG))
fK=1048575
fL=fJ&fK
fM=aH-fL
aI=31
cd=fM>>(uint(aI)%32)
*_i32(a,uint32(k)+12)=cd
aJ= -1
fN=cd^aJ
*_i32(a,uint32(k)+12)=fN
aK=aD+cb
aL=8904705
*_i32(a,uint32(aK))=fN&fM|cd&(aL-fL)
fO=12
fP=cc<<(uint(fO)%32)&1044480|int32(uint32(fJ)>>20)
fQ=aH-fP
ce=fQ>>(uint(aI)%32)
*_i32(a,uint32(k)+12)=ce
fR=ce^aJ
*_i32(a,uint32(k)+12)=fR
fS=4
*_i32(a,uint32(aK+fS))=fR&fQ|ce&(aL-fP)
fT=8
fU=int32(uint32(cc)>>(uint(fT)%32))&fK
fV=aH-fU
cf=fV>>(uint(aI)%32)
*_i32(a,uint32(k)+12)=cf
fW=cf^aJ
*_i32(a,uint32(k)+12)=fW
*_i32(a,uint32(aK+fT))=fW&fV|cf&(aL-fU)
fX=lk<<(uint(fS)%32)|int32(uint32(cc)>>28)
fY=aH-fX
cg=fY>>(uint(aI)%32)
*_i32(a,uint32(k)+12)=cg
fZ=cg^aJ
*_i32(a,uint32(k)+12)=fZ
*_i32(a,uint32(aK+fO))=fZ&fY|cg&(aL-fX)
f0=cb+16
if f0!=1024{ca=fI
cb=f0
goto a8
}
a9:goto g
D:lq= *_i32(a,uint32(b)+232)
base.MemoryCopy(m,lq,b6,b7)
goto E
F:gj=0
gk=gj
cn=gj
ba:ls= *_i32(a,uint32(b)+232)
lt=m.G0
B=lt-16
co=256
ab=1
bb:ac=int32(uint32(co)>>1)
if 0<ab{goto bc
}
bd:gA=ab<<1
if gA<256{co=ac
ab=gA
goto bb
}
gB=gk+1
lu= *_i32(a,uint32(b)+236)
if uint32(gB)<uint32(lu){gk=gB
cn=cn+1024
goto ba
}
goto G
bc:gl=2
gm=0
aU=gm
cp=ls+cn
cq=gm
be:if ac!=0{goto bf
}
bg:gz=cq+1
if gz!=ab{aU=aU+co&510
cp=cp+ac<<3
cq=gz
goto be
}
goto bd
bf:nv=int64(*_u32(a,uint32(ab<<(uint(gl)%32)+24439360+cq<<2)))
ad=cp
gn=aU
bh:gp= *_i32(a,uint32(ad))
gq=ad+ac<<(uint(gl)%32)
nw=int64(*_u32(a,uint32(gq)))
kc=nw*nv
cr=base.I32_wrap_i64(int64(uint64(kc*4236238847&4294967295*8380417+kc)>>32))
cs=8380417
gr=cr-cs
C= -1
ct=31
cu=gr&(cr^C)>>(uint(ct)%32)
*_i32(a,uint32(B)+12)=cu
gs=cu^C
*_i32(a,uint32(B)+12)=gs
gt=gr&gs|cr&cu
cv=gp+gt
gu=cv-cs
cw=gu&(cv^C)>>(uint(ct)%32)
*_i32(a,uint32(B)+12)=cw
gv=cw^C
*_i32(a,uint32(B)+12)=gv
*_i32(a,uint32(ad))=gv&gu|cv&cw
cx=gp-gt
gw=cx+cs
cy=cx&(gw^C)>>(uint(ct)%32)
*_i32(a,uint32(B)+12)=cy
gx=cy^C
*_i32(a,uint32(B)+12)=gx
*_i32(a,uint32(gq))=gx&cx|gw&cy
gy=gn+1
if uint32(gy)<uint32(ac+aU){ad=ad+4
gn=gy
goto bh
}
goto bg
H:gC=0
gD=gC
cz=gC
bi:lx= *_i32(a,uint32(b)+248)
gE=lx+cz
ly=m.G0
D=ly-16
cA=256
E=1
bj:cB=int32(uint32(cA)>>1)
if cB!=0{goto bk
}
cJ=E<<1
bl:if cJ<256{cA=cB
E=cJ
goto bj
}
cK=0
bm:gR=gE+cK
ke=int64(*_u32(a,uint32(gR)))
cL=base.I32_wrap_i64(int64(uint64(ke*8395782&4294967294*8380417+ke*41978)>>32))
gS=cL-8380417
gT= -1
cM=gS&(cL^gT)>>31
*_i32(a,uint32(D)+12)=cM
gU=cM^gT
*_i32(a,uint32(D)+12)=gU
*_i32(a,uint32(gR))=gS&gU|cL&cM
gV=cK+4
if gV!=1024{cK=gV
goto bm
}
gW=gD+1
lA= *_i32(a,uint32(b)+252)
if uint32(gW)<uint32(lA){gD=gW
cz=cz+1024
goto bi
}
goto I
bk:gF=2
cC=0
cD=gE
bn:lz= *_i32(a,uint32(cA&510<<(uint(gF)%32)+24439360+(cC^-1)<<2))
ae=cD
gG=E
bo:gH=ae+E<<(uint(gF)%32)
gI= *_i32(a,uint32(gH))
gJ= *_i32(a,uint32(ae))
cE=gI+gJ
cF=8380417
gK=cE-cF
aV= -1
gL=31
cG=gK&(cE^aV)>>(uint(gL)%32)
*_i32(a,uint32(D)+12)=cG
gM=cG^aV
*_i32(a,uint32(D)+12)=gM
*_i32(a,uint32(ae))=gM&gK|cE&cG
kd=base.I64_extend_i32_u(gJ-gI+cF)*base.I64_extend_i32_u(8380417-lz)
cH=base.I32_wrap_i64(int64(uint64(kd*4236238847&4294967295*8380417+kd)>>32))
gN=cH-cF
cI=gN&(cH^aV)>>(uint(gL)%32)
*_i32(a,uint32(D)+12)=cI
gO=cI^aV
*_i32(a,uint32(D)+12)=gO
*_i32(a,uint32(gH))=gO&gN|cH&cI
gP=gG-1
if gP!=0{ae=ae+4
gG=gP
goto bo
}
gQ=cC+1
if gQ!=cB{cC=gQ
cD=cD+E<<3
goto bn
}
cJ=E<<1
goto bl
J:gX=0
aW=gX
gY=gX
bp:lC= *_i32(a,uint32(b)+248)
lD= *_i32(a,uint32(b)+240)
aX=0
bq:lE= *_i32(a,uint32(lC+aW+aX))
gZ=lE+127
g0=int32(uint32(gZ)>>7)
if uint32(gZ)<=8285311{goto br
}
g1=0
bs:if j==261888{goto bt
}
g2=g1
bu: *_i32(a,uint32(lD+aW+aX))=g2
g3=aX+4
if g3!=1024{aX=g3
goto bq
}
g4=gY+1
lF= *_i32(a,uint32(b)+244)
if uint32(g4)<uint32(lF){aW=aW+1024
gY=g4
goto bp
}
goto K
br:g1=int32(uint32(g0*11275+8388608)>>24)
goto bs
bt:g2=int32(uint32(g0*1025+2097152)>>22)&15
goto bu
M:g5=2
g6=0
aY=g6
cO=s
cP=g6
bv:if ag!=0{goto bw
}
bx:hi=cP+1
if hi!=af{aY=aY+cN&510
cO=cO+ag<<3
cP=hi
goto bv
}
goto N
bw:nx=int64(*_u32(a,uint32(af<<(uint(g5)%32)+24439360+cP<<2)))
ah=cO
g7=aY
by:g8= *_i32(a,uint32(ah))
g9=ah+ag<<(uint(g5)%32)
ny=int64(*_u32(a,uint32(g9)))
kf=ny*nx
cQ=base.I32_wrap_i64(int64(uint64(kf*4236238847&4294967295*8380417+kf)>>32))
cR=8380417
ha=cQ-cR
G= -1
cS=31
cT=ha&(cQ^G)>>(uint(cS)%32)
*_i32(a,uint32(F)+12)=cT
hb=cT^G
*_i32(a,uint32(F)+12)=hb
hc=ha&hb|cQ&cT
cU=g8+hc
hd=cU-cR
cV=hd&(cU^G)>>(uint(cS)%32)
*_i32(a,uint32(F)+12)=cV
he=cV^G
*_i32(a,uint32(F)+12)=he
*_i32(a,uint32(ah))=he&hd|cU&cV
cW=g8-hc
hf=cW+cR
cX=cW&(hf^G)>>(uint(cS)%32)
*_i32(a,uint32(F)+12)=cX
hg=cX^G
*_i32(a,uint32(F)+12)=hg
*_i32(a,uint32(g9))=hg&cW|hf&cX
hh=g7+1
if uint32(hh)<uint32(ag+aY){ah=ah+4
g7=hh
goto by
}
goto bx
O:hk=d
aZ=o
bz:lV= *_i32(a,uint32(b)+232)
lW=m.G0
hl=lW-16
ai=0
bA:nz=int64(*_u32(a,uint32(s+ai)))
nA=int64(*_u32(a,uint32(aZ+t+ai)))
kg=nz*nA
cY=base.I32_wrap_i64(int64(uint64(kg*4236238847&4294967295*8380417+kg)>>32))
hm=cY-8380417
hn= -1
cZ=hm&(cY^hn)>>31
*_i32(a,uint32(hl)+8)=cZ
ho=cZ^hn
*_i32(a,uint32(hl)+12)=ho
*_i32(a,uint32(lV+aZ+ai))=hm&ho|cY&cZ
hp=ai+4
if hp!=1024{ai=hp
goto bA
}
hq=hk-1
if hq!=0{hk=hq
aZ=aZ+1024
goto bz
}
goto P
Q:hr=0
hs=hr
c0=hr
bB:lY= *_i32(a,uint32(b)+232)
ht=lY+c0
lZ=m.G0
H=lZ-16
c1=256
I=1
bC:c2=int32(uint32(c1)>>1)
if c2!=0{goto bD
}
da=I<<1
bE:if da<256{c1=c2
I=da
goto bC
}
db=0
bF:hG=ht+db
ki=int64(*_u32(a,uint32(hG)))
dc=base.I32_wrap_i64(int64(uint64(ki*8395782&4294967294*8380417+ki*41978)>>32))
hH=dc-8380417
hI= -1
dd=hH&(dc^hI)>>31
*_i32(a,uint32(H)+12)=dd
hJ=dd^hI
*_i32(a,uint32(H)+12)=hJ
*_i32(a,uint32(hG))=hH&hJ|dc&dd
hK=db+4
if hK!=1024{db=hK
goto bF
}
hL=hs+1
mb= *_i32(a,uint32(b)+236)
if uint32(hL)<uint32(mb){hs=hL
c0=c0+1024
goto bB
}
goto R
bD:hu=2
c3=0
c4=ht
bG:ma= *_i32(a,uint32(c1&510<<(uint(hu)%32)+24439360+(c3^-1)<<2))
aj=c4
hv=I
bH:hw=aj+I<<(uint(hu)%32)
hx= *_i32(a,uint32(hw))
hy= *_i32(a,uint32(aj))
c5=hx+hy
c6=8380417
hz=c5-c6
a0= -1
hA=31
c7=hz&(c5^a0)>>(uint(hA)%32)
*_i32(a,uint32(H)+12)=c7
hB=c7^a0
*_i32(a,uint32(H)+12)=hB
*_i32(a,uint32(aj))=hB&hz|c5&c7
kh=base.I64_extend_i32_u(hy-hx+c6)*base.I64_extend_i32_u(8380417-ma)
c8=base.I32_wrap_i64(int64(uint64(kh*4236238847&4294967295*8380417+kh)>>32))
hC=c8-c6
c9=hC&(c8^a0)>>(uint(hA)%32)
*_i32(a,uint32(H)+12)=c9
hD=c9^a0
*_i32(a,uint32(H)+12)=hD
*_i32(a,uint32(hw))=hD&hC|c8&c9
hE=hv-1
if hE!=0{aj=aj+4
hv=hE
goto bH
}
hF=c3+1
if hF!=c2{c3=hF
c4=c4+I<<3
goto bG
}
da=I<<1
goto bE
S:de=aC
hM=c
df=P
bI:mc=m.G0
hN=mc-16
ak=0
bJ:nB=int64(*_u32(a,uint32(s+ak)))
nC=int64(*_u32(a,uint32(df+ak)))
kj=nB*nC
dg=base.I32_wrap_i64(int64(uint64(kj*4236238847&4294967295*8380417+kj)>>32))
hO=dg-8380417
hP= -1
dh=hO&(dg^hP)>>31
*_i32(a,uint32(hN)+8)=dh
hQ=dh^hP
*_i32(a,uint32(hN)+12)=hQ
*_i32(a,uint32(de+ak))=hO&hQ|dg&dh
hR=ak+4
if hR!=1024{ak=hR
goto bJ
}
hS=1024
hT=hM-1
if hT!=0{de=de+hS
hM=hT
df=df+hS
goto bI
}
hU=c
a1=aC
bK:md=m.G0
J=md-16
di=256
K=1
bL:dj=int32(uint32(di)>>1)
if dj!=0{goto bM
}
dr=K<<1
bN:if dr<256{di=dj
K=dr
goto bL
}
ds=0
bO:h7=a1+ds
kl=int64(*_u32(a,uint32(h7)))
dt=base.I32_wrap_i64(int64(uint64(kl*8395782&4294967294*8380417+kl*41978)>>32))
h8=dt-8380417
h9= -1
du=h8&(dt^h9)>>31
*_i32(a,uint32(J)+12)=du
ia=du^h9
*_i32(a,uint32(J)+12)=ia
*_i32(a,uint32(h7))=h8&ia|dt&du
ib=ds+4
if ib!=1024{ds=ib
goto bO
}
ic=hU-1
if ic!=0{hU=ic
a1=a1+1024
goto bK
}
goto T
bM:hV=2
dk=0
dl=a1
bP:me= *_i32(a,uint32(di&510<<(uint(hV)%32)+24439360+(dk^-1)<<2))
al=dl
hW=K
bQ:hX=al+K<<(uint(hV)%32)
hY= *_i32(a,uint32(hX))
hZ= *_i32(a,uint32(al))
dm=hY+hZ
dn=8380417
h0=dm-dn
a2= -1
h1=31
do=h0&(dm^a2)>>(uint(h1)%32)
*_i32(a,uint32(J)+12)=do
h2=do^a2
*_i32(a,uint32(J)+12)=h2
*_i32(a,uint32(al))=h2&h0|dm&do
kk=base.I64_extend_i32_u(hZ-hY+dn)*base.I64_extend_i32_u(8380417-me)
dp=base.I32_wrap_i64(int64(uint64(kk*4236238847&4294967295*8380417+kk)>>32))
h3=dp-dn
dq=h3&(dp^a2)>>(uint(h1)%32)
*_i32(a,uint32(J)+12)=dq
h4=dq^a2
*_i32(a,uint32(J)+12)=h4
*_i32(a,uint32(hX))=h4&h3|dp&dq
h5=hW-1
if h5!=0{al=al+4
hW=h5
goto bQ
}
h6=dk+1
if h6!=dj{dk=h6
dl=dl+K<<3
goto bP
}
dr=K<<1
goto bN
U:mf= *_i32(a,uint32(b)+232)
dv=b6
dw=mf
id=0
dx=bv
bR:am=0
bS:mg= *_i32(a,uint32(dw+am))
mh= *_i32(a,uint32(dv+am))
dy=mg+mh
ie=dy-8380417
ig= -1
dz=ie&(dy^ig)>>31
*_i32(a,uint32(b)+256)=dz
ih=dz^ig
*_i32(a,uint32(b)+256)=ih
*_i32(a,uint32(am+dx))=ih&ie|dz&dy
ii=am+4
if ii!=1024{am=ii
goto bS
}
dA=1024
ij=id+1
if ij!=d{dv=dv+dA
dw=dw+dA
id=ij
dx=dx+dA
goto bR
}
goto V
W:mi= *_i32(a,uint32(b)+240)
mj= *_i32(a,uint32(b)+248)
dB=mj
dC=mi
il=0
dD=aC
bT:an=0
bU:mk= *_i32(a,uint32(dB+an))
ml= *_i32(a,uint32(an+dD))
dE=mk-ml
im=dE+8380417
in= -1
dF=dE&(im^in)>>31
*_i32(a,uint32(b)+256)=dF
io=dF^in
*_i32(a,uint32(b)+256)=io
*_i32(a,uint32(dC+an))=io&dE|dF&im
ip=an+4
if ip!=1024{an=ip
goto bU
}
dG=1024
iq=il+1
if iq!=ik{dB=dB+dG
dC=dC+dG
il=iq
dD=dD+dG
goto bT
}
goto X
Y:ir=0
is=ir
dI=ir
bV:mn= *_i32(a,uint32(b)+240)
dJ=0
bW:it=mn+dI+dJ
iu= *_i32(a,uint32(it))
iv=iu+127
iw=int32(uint32(iv)>>7)
if j==261888{goto bX
}
if uint32(iv)<=8285311{goto bY
}
ix=0
bZ:iy=ix
b0:iz=iu-iy*j<<1
if 4190208<iz{goto b1
}
iA=0
b2: *_i32(a,uint32(it))=iA+iz
iB=dJ+4
if iB!=1024{dJ=iB
goto bW
}
iC=is+1
iD= *_i32(a,uint32(b)+244)
if uint32(iC)<uint32(iD){is=iC
dI=dI+1024
goto bV
}
a3=iD
goto Z
bX:iy=int32(uint32(iw*1025+2097152)>>22)&15
goto b0
bY:ix=int32(uint32(iw*11275+8388608)>>24)
goto bZ
b1:iA= -8380417
goto b2
aa:iE=0
dK=bv
iF=dH
b3:dL=0
ao=iF
b4:a4= *_i32(a,uint32(dK+dL))
iG=31
dM=(4190208-a4|a4)>>(uint(iG)%32)
*_i32(a,uint32(b)+256)=dM
iH= -1
iI=dM^iH
*_i32(a,uint32(b)+256)=iI
a5=a4&iI|dM&(8380417-a4)
dN=(ao-a5^a5|(a5^ao)^ao)>>(uint(iG)%32)
*_i32(a,uint32(b)+256)=dN
iJ=dN^iH
*_i32(a,uint32(b)+256)=iJ
dO=iJ&ao|dN&a5
iK=dL+4
if iK!=1024{dL=iK
ao=dO
goto b4
}
iL=iE+1
if iL!=d{iE=iL
dK=dK+1024
iF=dO
goto b3
}
a6=dO
goto ab
ac:a8=0
goto af
i:b8=d+b8
goto A
ag:iW=c
a9=0
b5:mp= *_i32(a,uint32(b)+240)
mq=m.G0
iX=mq-16
aq=0
b6:nD=int64(*_u32(a,uint32(s+aq)))
nE=int64(*_u32(a,uint32(a9+R+aq)))
km=nD*nE
dY=base.I32_wrap_i64(int64(uint64(km*4236238847&4294967295*8380417+km)>>32))
iY=dY-8380417
iZ= -1
dZ=iY&(dY^iZ)>>31
*_i32(a,uint32(iX)+8)=dZ
i0=dZ^iZ
*_i32(a,uint32(iX)+12)=i0
*_i32(a,uint32(mp+a9+aq))=iY&i0|dY&dZ
i1=aq+4
if i1!=1024{aq=i1
goto b6
}
i2=iW-1
if i2!=0{iW=i2
a9=a9+1024
goto b5
}
mr= *_i32(a,uint32(b)+244)
i3=mr
goto ah
ai:jq=0
goto ao
al:i7=2
d3=0
d4=i6
b7:mu= *_i32(a,uint32(d1&510<<(uint(i7)%32)+24439360+(d3^-1)<<2))
ar=d4
i8=N
b8:i9=ar+N<<(uint(i7)%32)
ja= *_i32(a,uint32(i9))
jb= *_i32(a,uint32(ar))
d5=ja+jb
d6=8380417
jc=d5-d6
ba= -1
jd=31
d7=jc&(d5^ba)>>(uint(jd)%32)
*_i32(a,uint32(L)+12)=d7
je=d7^ba
*_i32(a,uint32(L)+12)=je
*_i32(a,uint32(ar))=je&jc|d5&d7
kn=base.I64_extend_i32_u(jb-ja+d6)*base.I64_extend_i32_u(8380417-mu)
d8=base.I32_wrap_i64(int64(uint64(kn*4236238847&4294967295*8380417+kn)>>32))
jf=d8-d6
d9=jf&(d8^ba)>>(uint(jd)%32)
*_i32(a,uint32(L)+12)=d9
jg=d9^ba
*_i32(a,uint32(L)+12)=jg
*_i32(a,uint32(i9))=jg&jf|d8&d9
jh=i8-1
if jh!=0{ar=ar+4
i8=jh
goto b8
}
ji=d3+1
if ji!=d2{d3=ji
d4=d4+N<<3
goto b7
}
ea=N<<1
goto am
ap:jr=0
js=jr
bb=jr
ee=aC
ef=bu
b9:mv= *_i32(a,uint32(b)+240)
mw= *_i32(a,uint32(b)+248)
O=0
ca:mx= *_i32(a,uint32(mv+bb+O))
my=m.G0
bc=my-16
mz= *_i32(a,uint32(mw+bb+O))
mA= *_i32(a,uint32(ee+O))
bd=mz-mA
jt=31
eg=bd&(-8380418-bd)>>(uint(jt)%32)
*_i32(a,uint32(bc)+12)=eg
eh= -1
ju=eg^eh
*_i32(a,uint32(bc)+12)=ju
jv=8380417
ei=ju&bd|eg&(bd+jv)
ej=ei+mx
jw=ej-jv
ek=jw&(ej^eh)>>(uint(jt)%32)
*_i32(a,uint32(bc)+12)=ek
jx=ek^eh
*_i32(a,uint32(bc)+12)=jx
jy=127
jz=jx&jw|ej&ek+jy
jA=7
jB=int32(uint32(jz)>>(uint(jA)%32))
jC=1025
jD=2097152
jE=22
jF=15
if j==261888{jJ=base.B2i32(int32(uint32(jB*jC+jD)>>(uint(jE)%32))&jF!=int32(uint32(int32(uint32(ei+jy)>>(uint(jA)%32))*jC+jD)>>(uint(jE)%32))&jF)
goto cb
}
if uint32(jz)<=8285311{goto cc
}
jG=0
cd:jH=ei+127
if uint32(jH)<=8285311{goto ce
}
jI=0
cf:jJ=base.B2i32(jG!=jI)
cb: *_i32(a,uint32(ef+O))=jJ
jK=O+4
if jK!=1024{O=jK
goto ca
}
el=1024
jL=js+1
if jL!=c{js=jL
bb=bb+el
ee=ee+el
ef=ef+el
goto b9
}
mB= *_i32(a,uint32(b)+244)
em=mB
goto aq
cc:jG=int32(uint32(jB*11275+8388608)>>24)
goto cd
ce:jI=int32(uint32(int32(uint32(jH)>>7)*11275+8388608)>>24)
goto cf
ar:mC= *_i32(a,uint32(b)+240)
en=mC
jM=0
jN=be
cg:eo=0
as=jN
ch:bf= *_i32(a,uint32(en+eo))
jO=31
ep=(4190208-bf|bf)>>(uint(jO)%32)
*_i32(a,uint32(b)+256)=ep
jP= -1
jQ=ep^jP
*_i32(a,uint32(b)+256)=jQ
bg=bf&jQ|ep&(8380417-bf)
eq=(as-bg^bg|(bg^as)^as)>>(uint(jO)%32)
*_i32(a,uint32(b)+256)=eq
jR=eq^jP
*_i32(a,uint32(b)+256)=jR
er=jR&as|eq&bg
jS=eo+4
if jS!=1024{eo=jS
as=er
goto ch
}
jT=jM+1
if jT!=em{en=en+1024
jM=jT
jN=er
goto cg
}
bh=er
goto as
at:jU=be
jV=0
es=r+(c*(bs|b7+5120)+d*3072)
ci:jW=jU
et=0
cj:bi=es+et
mD= *_i32(a,uint32(bi+1036))
mE= *_i32(a,uint32(bi+1032))
mF= *_i32(a,uint32(bi+1028))
jX=1024
mG= *_i32(a,uint32(bi+jX))
eu=mD+(mE+(mF+(mG+jW)))
jY=et+16
if jY!=jX{jW=eu
et=jY
goto cj
}
jZ=jV+1
if jZ!=c{jU=eu
jV=jZ
es=es+1024
goto ci
}
bj=eu
goto au
av:ew= -1
goto aw
e:m7=Fn18868(m,h)
a=m.M
m8=m.ExcPending
if m8!=0{goto a
}
m9= *_i32(a,uint32(g)+56)
Fn18832(m,l8,m9)
a=m.M
na=m.ExcPending
if na!=0{goto a
}
eC=bk
goto j
ax:if mI==524288{goto ck
}
j0=12908
cl:ex=0
j1=bk
cm:mR= *_i32(a,uint32(p))
mS=m.T0[j0].(func(*base.Module,int32,int32)int32)(m,mR+ex,h)
a=m.M
mT=m.ExcPending
if mT!=0{goto a
}
if mS==0{goto e
}
j2=j1+1
mU= *_i32(a,uint32(p)+4)
if uint32(j2)<uint32(mU){ex=ex+1024
j1=j2
goto cm
}
goto ay
ck:j0=12907
goto cl
az:mY= *_i32(a,uint32(h)+28)
base.MemoryFill(m,mY,int32(0),ez)
goto aA
aB:j4=0
eA=mV
j5=j4
eB=j4
cn:bl=eA
bm=j5
bn=0
co:mZ= *_i32(a,uint32(bl))
if mZ!=0{goto cp
}
bo=bm
cq:m1= *_i32(a,uint32(bl+4))
if m1!=0{goto cr
}
bp=bo
cs:j7=bn+2
if j7!=256{bl=bl+8
bm=bp
bn=j7
goto co
}
m4= *_i32(a,uint32(h)+28)
*_u8(a,uint32(m4+j3+eB))=uint8(bp)
j8=eB+1
if j8!=ey{eA=eA+1024
j5=bp
eB=j8
goto cn
}
goto aC
cp:m0= *_i32(a,uint32(h)+28)
*_u8(a,uint32(m0+bm))=uint8(bn)
bo=bm+1
goto cq
cr:m2= *_i32(a,uint32(h)+28)
j6=1
m3=bn+j6
*_u8(a,uint32(m2+bo))=uint8(m3)
bp=bo+j6
goto cs
}
func Fn23499(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,af,ag,ah,c,ai,aj,ak,al,d,v,w,am,an,x,i int32
var y,ao,r,z,A,ap,B,C,D,aq,E,ar,F,as,G,k int32
var l,at,au,s,H,b,I,av,aw,ax,J,j,K,ay,L,az int32
var e,n,o,N,O,g,P,f,aA,Q,R,aB,aC,S,T,U int32
var V,aD,aE,aF,W,aG,aH,X,aI,aJ,aK,aL,h,Y,aM,aN int32
var t,Z,aa,aO,aP,ab,aQ,aR,u,ac,ad,ae,aS,aT,p,aU int32
q=0
af=m.G0
ag=m.G4
if af-ag<65536{goto l
}
ah=m.G0
c=ah-16
m.G0=c
if l3!=0{goto m
}
if l2!=0{goto n
}
E=56
ar=int32(*_u8(a,uint32(l1)+5))
if ar&8!=0{k=q
l=E
goto c
}
F= *_i32(a,uint32(l1)+8)
if F==0{k=q
l=E
goto c
}
as=Fn37997(m,F)
a=m.M
G=as&1073741823
k=G+1
l=(G+60)&2147483640
c:at=Fn22872(m,l0,base.I64_extend_i32_u(l))
a=m.M
au=m.ExcPending
if au!=0{goto a
}
s=k
H=q
b=at
o: *_i32(a,uint32(c)+12)=b
if b==0{goto g
}
I=52
if l2==0{j=I
goto d
}
av=int32(*_u8(a,uint32(l1)+6))
if av&2!=0{j=I
goto d
}
aw= *_i32(a,uint32(l1)+12)
if aw!=0{j=16412
goto d
}
ax= *_i32(a,uint32(l1)+20)
if ax!=0{goto p
}
J=65548
q:j=J
d:if 0<=s{e=s
goto e
}
K=0
ay=int32(*_u8(a,uint32(l1)+5))
if ay&8!=0{e=K
goto e
}
L= *_i32(a,uint32(l1)+8)
if L==0{e=K
goto e
}
az=Fn37997(m,L)
a=m.M
e=az&1073741823+1
e:if l2!=0{goto r
}
o=52
N= *_i32(a,uint32(l1)+4)
if N&16384!=0{goto s
}
O=o
t:if N&65536!=0{goto u
}
g=O
v:if g!=0{goto w
}
x:if 51<uint32(g){f=o
goto b
}
P=52-g
if P==0{f=o
goto b
}
base.MemoryFill(m,b+g,int32(0),P)
f=o
b:aA= *_i32(a,uint32(b)+4)
Q=aA&-134299649|(j&81920|H)
*_i32(a,uint32(b)+4)=Q
if e!=0{goto y
}
S=Q
T=f
z: *_i32(a,uint32(c)+12)=b+(T+7)&-8
U= *_i32(a,uint32(l1)+4)
if(S|U)&8454144!=0{goto g
}
V= *_i32(a,uint32(l1)+20)
if U&4096!=0{goto A
}
aF=int32(*_u8(a,uint32(l1)))
if aF!=146{goto B
}
W=0
C:aG=Fn23514(m,l0,V,W)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
X=aG
D: *_i32(a,uint32(b)+20)=X
aI=int32(*_u8(a,uint32(l1)+7))
if aI&1!=0{goto E
}
F:h= *_i32(a,uint32(l1)+12)
Y=int32(*_u8(a,uint32(l1)))
if l2!=0{goto G
}
if Y&255==178{u=h
goto h
}
if h==0{goto H
}
ab=0
aQ=Fn23499(m,l0,h,ab,ab)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
u=aQ
h: *_i32(a,uint32(b)+12)=u
ac=0
ad= *_i32(a,uint32(l1)+16)
if ad==ac{p=ac
goto f
}
ae=0
aS=Fn23499(m,l0,ad,ae,ae)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
p=aS
f: *_i32(a,uint32(b)+16)=p
g:if l3!=0{goto I
}
J:m.G0=c+16
return b
l:base.Wasm_trap_unreachable()
for{}
m:ai= *_i32(a,uint32(l3))
s= -1
H=134217728
b=ai
goto o
n:aj=m.G0
ak=m.G4
if aj-ak<65536{goto K
}
al=m.G0
m.G0=al-32
d=l1
v=0
L:w= *_i32(a,uint32(d)+4)
if w&131072!=0{i=52
goto i
}
am= *_i32(a,uint32(d)+12)
if am!=0{i=28
goto i
}
an= *_i32(a,uint32(d)+20)
if an!=0{goto M
}
x=12
N:i=x
i:if w&2048!=0{r=i
goto j
}
y= *_i32(a,uint32(d)+8)
if y==0{r=i
goto j
}
ao=Fn37997(m,y)
a=m.M
r=ao&1073741823+i+1
j:z=(r+7)& -8
A= *_i32(a,uint32(d)+12)
if A!=0{goto O
}
B=z
P:C=B+v
D= *_i32(a,uint32(d)+16)
if D!=0{d=D
v=C
goto L
}
aq=m.G0
m.G0=aq+32
k= -1
l=C
goto c
K:base.Wasm_trap_unreachable()
for{}
M:x=28
goto N
O:ap=Fn23675(m,A)
a=m.M
B=ap+z
goto P
a:return 0
p:J=16412
goto q
r:n=j&60
if n==0{f=n
goto b
}
base.MemoryCopy(m,b,l1,n)
f=n
goto b
s:O=28
goto t
u:g=12
goto v
w:base.MemoryCopy(m,b,l1,g)
goto x
y:R=b+f
*_i32(a,uint32(b)+8)=R
if e!=0{goto Q
}
R:aC= *_i32(a,uint32(b)+4)
S=aC
T=e+f
goto z
Q:aB= *_i32(a,uint32(l1)+8)
base.MemoryCopy(m,R,aB,e)
goto R
A:aD=Fn23513(m,l0,V,l2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
X=aD
goto D
B:W=l2
goto C
E:aJ= *_i32(a,uint32(l1)+44)
aK=Fn23670(m,l0,b,aJ)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(b)+44)=aK
goto F
G:if Y&255==178{t=h
goto k
}
if h==0{goto S
}
aM=Fn23499(m,l0,h,1,c+12)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
t=aM
k: *_i32(a,uint32(b)+12)=t
Z=0
aa= *_i32(a,uint32(l1)+16)
if aa==Z{p=Z
goto f
}
aO=Fn23499(m,l0,aa,1,c+12)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
p=aO
goto f
S:t=0
goto k
H:u=0
goto h
I:aU= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l3))=aU
goto J
}
func Fn23513(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,C,D,d,h,c,i,j,b,E,F,G,H,I,J,K int32
var e,k,L,N,l,O,P,Q,n,R,S,o,T,U,V,p int32
var W,q,X,Y,r,Z,aa,ab,ac,ad,s,t,f,u,g,ae int32
var v,af,w,x,ag,ah,y,ai,aj,ak,z,al,am,A,an int32
_=ai
B=m.G0
C=m.G4
if B-C<65536{goto c
}
D=m.G0
d=D-32
m.G0=d
h=0
*_i32(a,uint32(d))=h
if l1==h{goto b
}
c=l1
i=0
j=d
d:b=Fn22872(m,l0,68)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if b==0{goto b
}
F= *_i32(a,uint32(c)+20)
G=Fn23514(m,l0,F,l2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+20)=G
I= *_i32(a,uint32(c)+24)
J=Fn23623(m,l0,I,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+24)=J
e=0
k= *_i32(a,uint32(c)+28)
if k!=0{goto e
}
l=e
f: *_i32(a,uint32(b)+28)=l
O= *_i32(a,uint32(c)+32)
P=Fn23514(m,l0,O,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+32)=P
n= *_i32(a,uint32(c)+36)
if n!=0{goto g
}
o=e
h: *_i32(a,uint32(b)+36)=o
T= *_i32(a,uint32(c)+40)
U=Fn23514(m,l0,T,l2)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+40)=U
*_i32(a,uint32(b)+48)=i
p=0
*_i32(a,uint32(b)+44)=p
W=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(b))=uint8(W)
q= *_i32(a,uint32(c)+52)
if q!=0{goto i
}
r=e
j: *_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+52)=r
Z= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+4)=Z
aa=int32(*_u16(a,uint32(c)+2))
*_u16(a,uint32(b)+2)=uint16(aa)
ab= *_i32(a,uint32(c)+56)
ac=Fn23669(m,l0,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
s=0
*_i32(a,uint32(b)+60)=s
*_i32(a,uint32(b)+56)=ac
t= *_i32(a,uint32(c)+64)
*_i32(a,uint32(d)+4)=s
if t!=0{goto k
}
w=p
l: *_i32(a,uint32(b)+64)=w
x=int32(*_u8(a,uint32(l0)+87))
ag= *_i32(a,uint32(c)+60)
if ag!=0{goto m
}
z=x
n:al= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+16)=al
if z&255==0{goto o
}
p: *_i32(a,uint32(b)+48)=0
Fn23322(m,l0,b,1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
b:an= *_i32(a,uint32(d))
m.G0=d+32
return an
c:base.Wasm_trap_unreachable()
for{}
q:goto b
a:return 0
e:L=Fn23499(m,l0,k,l2,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
l=L
goto f
g:R=Fn23499(m,l0,n,l2,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
o=R
goto h
i:X=Fn23499(m,l0,q,l2,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
r=X
goto j
k:f=t
u=d+4
r:g=Fn23670(m,l0,0,f)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(u))=g
if g==0{goto s
}
v= *_i32(a,uint32(f)+36)
if v!=0{f=v
u=g+36
goto r
}
s:af= *_i32(a,uint32(d)+4)
w=af
goto l
o: *_i32(a,uint32(j))=b
A= *_i32(a,uint32(c)+44)
if A!=0{c=A
i=b
j=b+44
goto d
}
goto q
m:if x&255!=0{goto t
}
y=0
*_i32(a,uint32(d)+16)=y
*_i32(a,uint32(d)+12)=15646
*_i32(a,uint32(d)+8)=15647
*_i32(a,uint32(d)+28)=b
*_i32(a,uint32(d)+4)=y
ai=Fn23505(m,d+4,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=int32(*_u8(a,uint32(l0)+87))
z=ak
goto n
t:ah= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+16)=ah
goto p
}
func Fn23514(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,E,F,G,H,I,J,K,L,N,O,p,e,P,Q,R int32
var S,k,c,f,y,g,l,h,d,T,U,q,V,n,W,X int32
var r,z,s,i,j,t,u,Y,v,Z,aa,ab,ac,o,w,A int32
var B,ad,ae,C,af,x,ag int32
var D int64
b=0
E=m.G0
F=m.G4
if E-F<65536{goto g
}
G=m.G0
m.G0=G-32
if l1==0{x=b
goto d
}
if l0==0{goto c
}
H= *_i32(a,uint32(l0)+360)
if uint32(H)<=uint32(l1){goto c
}
I= *_i32(a,uint32(l0)+348)
if uint32(I)<=uint32(l1){p=128
goto e
}
J= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(J){goto c
}
K=int32(*_u16(a,uint32(l0)+310))
p=K
e:e=Fn22872(m,l0,base.I64_extend_i32_s(p))
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if e==0{x=b
goto d
}
Q= *_i32(a,uint32(l1))
*_i32(a,uint32(e))=Q
R= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(e)+4)=R
S= *_i32(a,uint32(l1))
if 0<S{goto h
}
i:x=e
d:ag=m.G0
m.G0=ag+32
return x
g:base.Wasm_trap_unreachable()
for{}
c:L= *(*int32)(unsafe.Add(a,_consts[158]))
N=m.T0[L].(func(*base.Module,int32)int32)(m,l1)
a=m.M
O=m.ExcPending
if O==0{p=N
goto e
}
a:return 0
h:k=b
c=b
f=b
y=b
j:g=e+k
l=k+(l1+8)
h= *_i32(a,uint32(l))
if h==0{goto k
}
d=Fn23499(m,l0,h,l2,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(g+8))=d
U=int32(*_u8(a,uint32(h)))
if U!=178{i=c
j=f
goto b
}
if d==0{i=c
j=f
goto b
}
q= *_i32(a,uint32(d)+16)
if q!=0{goto l
}
n= *_i32(a,uint32(h)+12)
if c!=n{goto m
}
z=c
s=f
n: *_i32(a,uint32(d)+12)=s
i=z
j=s
b:t=0
u= *_i32(a,uint32(l+4))
if u==t{w=t
goto f
}
Y=Fn37997(m,u)
a=m.M
v=Y+1
D=base.I64_extend_i32_u(v)
if l0!=0{goto o
}
ab=Fn22859(m,D)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
o=ab
p:if o==0{w=t
goto f
}
if v!=0{goto q
}
r:w=o
f:A=12
*_i32(a,uint32(g+A))=w
B=16
ad= *_i32(a,uint32(l+8))
*_i32(a,uint32(g+B))=ad
ae= *_i32(a,uint32(l+A))
*_i32(a,uint32(g+20))=ae
C=y+1
af= *_i32(a,uint32(l1))
if C<af{k=k+B
c=i
f=j
y=C
goto j
}
goto i
k: *_i32(a,uint32(g+8))=0
i=c
j=f
goto b
l: *_i32(a,uint32(d)+12)=q
V= *_i32(a,uint32(h)+16)
i=V
j=q
goto b
m:if n!=0{goto s
}
r=0
t: *_i32(a,uint32(d)+16)=r
z=n
s=r
goto n
s:W=Fn23499(m,l0,n,l2,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
r=W
goto t
o:Z=Fn22872(m,l0,D)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
o=Z
goto p
q:base.MemoryCopy(m,o,u,v)
goto r
}
func Fn23623(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,an,ao,ap,aq,f,ar,K,as,h,L,d,N,b,at,au int32
var av,aw,ax,ay,O,az,aA,aB,i,aC,aD,aE,aF,aG,r,aH int32
var aI,aJ,s,aK,aL,aM,aN,t,c,P,Q,aO,aP,aQ,aR,aS int32
var aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,R,a6,a7 int32
var j,a8,u,a9,v,ba,bb,bc,bd,k,e,l,S,w,be,x int32
var bf,bg,bh,bi,n,T,y,z,bj,A,bk,bl,bm,bn,o,B int32
var U,bo,V,C,D,bp,E,bq,br,bs,bt,p,F,W,bu,bv int32
var bw,X,bx,Y,G,by,bz,Z,q,bA,aa,H,bB,bC,bD,ab int32
var bE,bF,I,ac,ad,bG,J,bH int32
var ae,af,ag,ah,bI,ai,aj,ak,al,am,bJ int64
_,_,_=aI,a0,a2
g=0
an=m.G0
ao=m.G4
if an-ao<65536{goto n
}
ap=m.G0
m.G0=ap-32
if l1==0{J=g
goto e
}
aq= *_i32(a,uint32(l1))
f=Fn22872(m,l0,base.I64_extend_i32_u(aq*48|8))
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if f==0{J=g
goto e
}
K= *_i32(a,uint32(l1))
*_i32(a,uint32(f))=K
*_i32(a,uint32(f)+4)=K
as= *_i32(a,uint32(l1))
if 0<as{goto o
}
p:J=f
e:bH=m.G0
m.G0=bH+32
return J
n:base.Wasm_trap_unreachable()
for{}
a:return 0
o:h=g
L=g
q:d=f+h
N=20
b=l1+h
at= *_i32(a,uint32(b+N))
*_i32(a,uint32(d+N))=at
au=int32(*_u8(a,uint32(b+21)))
if au&4!=0{goto r
}
j= *_i32(a,uint32(b+52))
a8=int32(*_u8(a,uint32(b+23)))
if a8&1!=0{goto s
}
u=0
if j==u{e=u
goto c
}
a9=Fn37997(m,j)
a=m.M
v=a9+1
aj=base.I64_extend_i32_u(v)
if l0!=0{goto t
}
bc=Fn22859(m,aj)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
k=bc
u:if k==0{e=u
goto c
}
if v!=0{goto v
}
w:e=k
c: *_i32(a,uint32(d+52))=e
l=0
S=8
w= *_i32(a,uint32(b+S))
if w==l{y=l
goto f
}
be=Fn37997(m,w)
a=m.M
x=be+1
ak=base.I64_extend_i32_u(x)
if l0!=0{goto x
}
bh=Fn22859(m,ak)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
n=bh
y:T=0
if n==T{y=T
goto f
}
if x!=0{goto z
}
A:y=n
f: *_i32(a,uint32(d+S))=y
z= *_i32(a,uint32(b+12))
if z==0{B=l
goto g
}
bj=Fn37997(m,z)
a=m.M
A=bj+1
al=base.I64_extend_i32_u(A)
if l0!=0{goto B
}
bm=Fn22859(m,al)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
o=bm
C:if o==0{B=l
goto g
}
if A!=0{goto D
}
E:B=o
g: *_i32(a,uint32(d+12))=B
U=24
bo= *_i32(a,uint32(b+U))
*_i32(a,uint32(d+U))=bo
V=int32(*_u16(a,uint32(d+21)))
if V&2!=0{goto F
}
if V&8!=0{goto G
}
X=40
bx= *_i32(a,uint32(b+X))
*_i32(a,uint32(d+X))=bx
h:Y=44
G= *_i32(a,uint32(b+Y))
*_i32(a,uint32(d+Y))=G
by=int32(*_u8(a,uint32(d+22)))
if by&2!=0{goto H
}
I:Z=16
q= *_i32(a,uint32(b+Z))
*_i32(a,uint32(d+Z))=q
if q!=0{goto J
}
K:aa=48
H= *_i32(a,uint32(b+aa))
bB=int32(*_u8(a,uint32(b+22)))
if bB&8!=0{goto L
}
ab=0
if H==ab{I=ab
goto i
}
bE=Fn23499(m,l0,H,l2,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
I=bE
i: *_i32(a,uint32(d+aa))=I
ac=32
bJ= *_i64(a,uint32(b+ac))
*_i64(a,uint32(d+ac))=bJ
ad=L+1
bG= *_i32(a,uint32(l1))
if ad<bG{h=h+48
L=ad
goto q
}
goto p
r:if l0!=0{goto M
}
ax= *(*int32)(unsafe.Add(a,_consts[159]))
if ax!=0{goto N
}
aL= *(*int32)(unsafe.Add(a,_consts[160]))
aM=m.T0[aL].(func(*base.Module,int32)int32)(m,16)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
t=aM
O:if t==0{goto b
}
c=t
j:P= *_i32(a,uint32(b+52))
bI= *_i64(a,uint32(P)+8)
*_i64(a,uint32(c)+8)=bI
ai= *_i64(a,uint32(P))
*_i64(a,uint32(c))=ai
Q=Fn23513(m,l0,base.I32_wrap_i64(ai),l2)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(c))=Q
if Q!=0{e=c
goto c
}
if l0==0{goto k
}
aP= *_i32(a,uint32(l0)+356)
if uint32(aP)<=uint32(c){goto l
}
aQ= *_i32(a,uint32(l0)+348)
if uint32(aQ)<=uint32(c){goto P
}
aS= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(aS){goto l
}
aT= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=aT
*_i32(a,uint32(l0)+336)=c
b:R=d+21
a6=int32(*_u16(a,uint32(R)))
a7=a6&65531
*_u16(a,uint32(R))=uint16(a7)
e=0
goto c
M:av=Fn22872(m,l0,16)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
t=av
goto O
N:ay= *(*int32)(unsafe.Add(a,_consts[161]))
O=m.T0[ay].(func(*base.Module,int32)int32)(m,16)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *(*int32)(unsafe.Add(a,_consts[162]))
if uint32(aA)<=15{goto Q
}
R:ae= *(*int64)(unsafe.Add(a,_consts[163]))
if ae<=0{goto d
}
af=base.I64_extend_i32_s(O)
ag=int64(*(*uint32)(unsafe.Add(a,_consts[164])))
if ae-af<=ag{goto S
}
*(*int32)(unsafe.Add(a,_consts[165]))=0
d:aB= *(*int32)(unsafe.Add(a,_consts[160]))
i=m.T0[aB].(func(*base.Module,int32)int32)(m,O)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if i==0{goto b
}
aD= *(*int32)(unsafe.Add(a,_consts[158]))
aE=m.T0[aD].(func(*base.Module,int32)int32)(m,i)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *(*int32)(unsafe.Add(a,_consts[164]))
r=aE+aG
*(*int32)(unsafe.Add(a,_consts[164]))=r
aH= *(*int32)(unsafe.Add(a,_consts[166]))
if uint32(aH)<uint32(r){goto T
}
U:aI=28166884
aJ= *(*int32)(unsafe.Add(a,_consts[167]))
s=aJ+1
*(*int32)(unsafe.Add(a,_consts[167]))=s
aK= *(*int32)(unsafe.Add(a,_consts[168]))
if uint32(s)<=uint32(aK){c=i
goto j
}
*(*int32)(unsafe.Add(a,_consts[168]))=s
c=i
goto j
Q: *(*int32)(unsafe.Add(a,_consts[162]))=16
goto R
S: *(*int32)(unsafe.Add(a,_consts[165]))=1
ah= *(*int64)(unsafe.Add(a,_consts[169]))
if ah==0{goto d
}
if ag<ah-af{goto d
}
goto b
T: *(*int32)(unsafe.Add(a,_consts[166]))=r
goto U
k:aW= *(*int32)(unsafe.Add(a,_consts[159]))
if aW!=0{goto V
}
W:a4= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[a4].(func(*base.Module,int32))(m,c)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
l:aU= *_i32(a,uint32(l0)+528)
if aU==0{goto k
}
Fn22852(m,l0,c)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
P:aR= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=aR
*_i32(a,uint32(l0)+344)=c
goto b
V:aX= *(*int32)(unsafe.Add(a,_consts[158]))
aY=m.T0[aX].(func(*base.Module,int32)int32)(m,c)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=28166848
a1= *(*int32)(unsafe.Add(a,_consts[164]))
*(*int32)(unsafe.Add(a,_consts[164]))=a1-aY
a2=28166884
a3= *(*int32)(unsafe.Add(a,_consts[167]))
*(*int32)(unsafe.Add(a,_consts[167]))=a3-1
goto W
s:e=j
goto c
t:ba=Fn22872(m,l0,aj)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
k=ba
goto u
v:base.MemoryCopy(m,k,j,v)
goto w
x:bf=Fn22872(m,l0,ak)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
n=bf
goto y
z:base.MemoryCopy(m,n,w,x)
goto A
B:bk=Fn22872(m,l0,al)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
o=bk
goto C
D:base.MemoryCopy(m,o,z,A)
goto E
F:C=0
D= *_i32(a,uint32(b+40))
if D==C{F=C
goto m
}
bp=Fn37997(m,D)
a=m.M
E=bp+1
am=base.I64_extend_i32_u(E)
if l0!=0{goto X
}
bs=Fn22859(m,am)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
p=bs
Y:if p==0{F=C
goto m
}
if E!=0{goto Z
}
aa:F=p
m: *_i32(a,uint32(d+40))=F
goto h
X:bq=Fn22872(m,l0,am)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
p=bq
goto Y
Z:base.MemoryCopy(m,p,D,E)
goto aa
G:W=40
bu= *_i32(a,uint32(b+W))
bv=Fn23514(m,l0,bu,l2)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
*_i32(a,uint32(d+W))=bv
goto h
H:bz= *_i32(a,uint32(G))
*_i32(a,uint32(G))=bz+1
goto I
J:bA= *_i32(a,uint32(q)+24)
*_i32(a,uint32(q)+24)=bA+1
goto K
L:bC=Fn23673(m,l0,H)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
I=bC
goto i
}
func Fn23669(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,x,h,y,z,A,B,b,n,d,o,e,p,f,C,D int32
var E,q,F,G,H,r,s,i,I,j,J,K,L,N,g,k int32
var t,O,u,P,l int32
var v,w int64
c=0
if l1==c{l=c
goto b
}
x= *_i32(a,uint32(l1))
h=x*24+12
v=base.I64_extend_i32_u(h)
if l0!=0{goto d
}
A=Fn22859(m,v)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b=A
e:if b==0{l=c
goto b
}
if h!=0{goto f
}
g:n= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=n
if 0<n{goto h
}
i:l=b
b:return l
d:y=Fn22872(m,l0,v)
a=m.M
z=m.ExcPending
if z==0{b=y
goto e
}
a:return 0
f:base.MemoryFill(m,b,int32(0),h)
goto g
h:d=0
o=c
j:e=d+b
p=20
f=l1+d
C= *_i32(a,uint32(f+p))
D=Fn23513(m,l0,C,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(e+p))=D
q=16
F= *_i32(a,uint32(f+q))
G=Fn23514(m,l0,F,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(e+q))=G
r=12
s=0
i= *_i32(a,uint32(f+r))
if i==s{k=s
goto c
}
I=Fn37997(m,i)
a=m.M
j=I+1
w=base.I64_extend_i32_u(j)
if l0!=0{goto k
}
L=Fn22859(m,w)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
g=L
l:if g==0{k=0
goto c
}
if j!=0{goto m
}
n:k=g
c: *_i32(a,uint32(e+r))=k
t=32
O=int32(*_u8(a,uint32(f+t)))
*_u8(a,uint32(e+t))=uint8(O)
u=o+1
P= *_i32(a,uint32(l1))
if u<P{d=d+24
o=u
goto j
}
goto i
k:J=Fn22872(m,l0,w)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
g=J
goto l
m:base.MemoryCopy(m,g,i,j)
goto n
}
func Fn23670(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,K,L,N,O,P,Q,R,s,S,T,U,e,V,W,X int32
var Y,Z,h,aa,ab,ac,i,ad,ae,af,ag,j,b,k,l,ah int32
var n,ai,aj,ak,al,f,t,o,p,am,q,an,ao,ap,aq,g int32
var r,u,v,w,ar,as,x,at,au,av,aw,ax,ay,az,aA,aB int32
var aC,aD,aE,aF,y,z,aG,aH,A,B,C,aI,aJ,D,aK,d int32
var aL int32
var E,F,G,H,I,J,aM int64
_=ab
c=0
K=m.G0
L=m.G4
if K-L<65536{goto g
}
N=m.G0
m.G0=N-32
if l2==0{d=c
goto b
}
if l0!=0{goto h
}
Q= *(*int32)(unsafe.Add(a,_consts[159]))
if Q!=0{goto i
}
ae= *(*int32)(unsafe.Add(a,_consts[160]))
af=m.T0[ae].(func(*base.Module,int32)int32)(m,100)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
j=af
j:if j==0{d=c
goto b
}
b=j
d:k=0
base.MemoryFill(m,b,k,int32(100))
l= *_i32(a,uint32(l2))
if l==k{o=k
goto e
}
ah=Fn37997(m,l)
a=m.M
n=ah+1
I=base.I64_extend_i32_u(n)
if l0!=0{goto k
}
ak=Fn22859(m,I)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
f=ak
l:t=0
if f==t{o=t
goto e
}
if n!=0{goto m
}
n:o=f
e: *_i32(a,uint32(b))=o
p= *_i32(a,uint32(l2)+4)
if p==0{r=c
goto f
}
am=Fn37997(m,p)
a=m.M
q=am+1
J=base.I64_extend_i32_u(q)
if l0!=0{goto o
}
ap=Fn22859(m,J)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
g=ap
p:if g==0{r=c
goto f
}
if q!=0{goto q
}
r:r=g
f: *_i32(a,uint32(b)+4)=r
u=0
v= *_i32(a,uint32(l2)+40)
if v!=0{goto s
}
x=u
t: *_i32(a,uint32(b)+40)=x
at= *_i32(a,uint32(l2)+44)
*_i32(a,uint32(b)+44)=at
au= *_i32(a,uint32(l2)+8)
av=Fn23514(m,l0,au,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(b)+8)=av
ax= *_i32(a,uint32(l2)+12)
ay=Fn23514(m,l0,ax,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aM= *_i64(a,uint32(l2)+48)
*_i64(a,uint32(b)+48)=aM
*_i32(a,uint32(b)+12)=ay
aA=int32(*_u8(a,uint32(l2)+16))
*_u8(a,uint32(b)+16)=uint8(aA)
aB=int32(*_u16(a,uint32(l2)+17))
*_u16(a,uint32(b)+17)=uint16(aB)
aC=int32(*_u8(a,uint32(l2)+20))
*_u8(a,uint32(b)+20)=uint8(aC)
aD= *_i32(a,uint32(l2)+56)
*_i32(a,uint32(b)+56)=aD
aE= *_i32(a,uint32(l2)+80)
*_i32(a,uint32(b)+80)=aE
aF=int32(*_u8(a,uint32(l2)+96))
*_u8(a,uint32(b)+96)=uint8(aF)
y= *_i32(a,uint32(l2)+24)
if y!=0{goto u
}
A=u
v: *_i32(a,uint32(b)+24)=A
B= *_i32(a,uint32(l2)+28)
if B!=0{goto w
}
D=0
x: *_i32(a,uint32(b)+72)=l1
*_i32(a,uint32(b)+28)=D
aK=int32(*_u8(a,uint32(l2)+19))
*_u8(a,uint32(b)+19)=uint8(aK)
d=b
b:aL=m.G0
m.G0=aL+32
return d
g:base.Wasm_trap_unreachable()
for{}
h:O=Fn22872(m,l0,100)
a=m.M
P=m.ExcPending
if P==0{j=O
goto j
}
a:return 0
i:R= *(*int32)(unsafe.Add(a,_consts[161]))
s=m.T0[R].(func(*base.Module,int32)int32)(m,100)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *(*int32)(unsafe.Add(a,_consts[162]))
if uint32(T)<=99{goto y
}
z:E= *(*int64)(unsafe.Add(a,_consts[163]))
if E<=0{goto c
}
F=base.I64_extend_i32_s(s)
G=int64(*(*uint32)(unsafe.Add(a,_consts[164])))
if E-F<=G{goto A
}
*(*int32)(unsafe.Add(a,_consts[165]))=0
c:U= *(*int32)(unsafe.Add(a,_consts[160]))
e=m.T0[U].(func(*base.Module,int32)int32)(m,s)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if e==0{d=c
goto b
}
W= *(*int32)(unsafe.Add(a,_consts[158]))
X=m.T0[W].(func(*base.Module,int32)int32)(m,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *(*int32)(unsafe.Add(a,_consts[164]))
h=X+Z
*(*int32)(unsafe.Add(a,_consts[164]))=h
aa= *(*int32)(unsafe.Add(a,_consts[166]))
if uint32(aa)<uint32(h){goto B
}
C:ab=28166884
ac= *(*int32)(unsafe.Add(a,_consts[167]))
i=ac+1
*(*int32)(unsafe.Add(a,_consts[167]))=i
ad= *(*int32)(unsafe.Add(a,_consts[168]))
if uint32(i)<=uint32(ad){b=e
goto d
}
*(*int32)(unsafe.Add(a,_consts[168]))=i
b=e
goto d
y: *(*int32)(unsafe.Add(a,_consts[162]))=100
goto z
A: *(*int32)(unsafe.Add(a,_consts[165]))=1
H= *(*int64)(unsafe.Add(a,_consts[169]))
if H==0{goto c
}
if G<H-F{goto c
}
d=c
goto b
B: *(*int32)(unsafe.Add(a,_consts[166]))=h
goto C
k:ai=Fn22872(m,l0,I)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
f=ai
goto l
m:base.MemoryCopy(m,f,l,n)
goto n
o:an=Fn22872(m,l0,J)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
g=an
goto p
q:base.MemoryCopy(m,g,p,q)
goto r
s:w=0
ar=Fn23499(m,l0,v,w,w)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
x=ar
goto t
u:z=0
aG=Fn23499(m,l0,y,z,z)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
A=aG
goto v
w:C=0
aI=Fn23499(m,l0,B,C,C)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
D=aI
goto x
}
func Fn23853(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,dI,dJ,dK,b,dL,c,b3,ae,b4,b5,dM,dN,dO,dP,f int32
var af,b6,b7,dQ,dR,dS,dT,ag,ah,b8,b9,dU,dV,dW,dX,y int32
var z,a7,dY,dZ,ca,ai,d0,d1,d2,d3,aj,cb,cc,d4,d5,d6 int32
var d7,g,A,a8,d8,d9,cd,ak,ea,eb,ec,ed,B,a9,ee,ef int32
var ce,al,eg,eh,ei,ej,o,i,ap,cf,aq,cg,ba,ek,el,bb int32
var em,en,bc,ch,bd,eo,ep,C,eq,ci,er,k,es,cj,ck,et int32
var j,eu,ar,ev,cl,ew,ex,ey,be,ez,eA,cm,bf,bg,bh,cn int32
var eB,eC,bi,as,eD,eE,eF,co,bj,at,eG,au,cp,eH,eI,eJ int32
var eK,av,cq,eL,bk,aw,eM,ax,cr,eN,eO,eP,eQ,eR,eS,eT int32
var cs,bl,bm,ct,ay,bn,cu,eU,eV,cv,cw,bo,bp,cx,az,bq int32
var cy,eW,eX,cz,cA,br,eY,bs,cB,n,eZ,bt,e0,bu,e1,cC int32
var e2,e3,e4,p,cD,e5,cE,e6,e7,e8,e9,cF,fa,fb,cG,fc int32
var cH,cI,cJ,U,am,fd,fe,ff,cK,cL,bv,cM,cN,fg,cO,cP int32
var fh,fi,fj,cQ,aA,cR,aB,cS,cT,bw,D,cU,fk,aC,aD,bx int32
var cV,aE,fl,by,aF,fm,aG,cW,fn,fo,fp,fq,fr,fs,q,cX int32
var aH,cY,ft,bz,V,E,aI,aJ,bA,cZ,aK,fu,bB,aL,fv,an int32
var c0,fw,fx,fy,fz,fA,F,W,c1,aM,c2,fB,bC,G,r,c3 int32
var fC,aN,aO,bD,c4,aP,fD,bE,aQ,fE,ao,c5,fF,fG,fH,fI int32
var fJ,s,H,c6,c7,fK,c8,bF,c9,I,da,db,dc,dd,fL,aR int32
var de,aS,df,dg,bG,X,aT,aU,bH,dh,aV,fM,bI,aW,fN,aX int32
var di,fO,fP,fQ,fR,fS,fT,J,dj,fU,dk,fV,bJ,bK,dl,dm int32
var fW,fX,aY,Y,bL,dn,do,dp,aZ,bM,bN,bO,fY,a0,fZ,bP int32
var a1,f0,Z,dq,f1,dr,ds,bQ,bR,bS,bT,bU,dt,a2,a3,bV int32
var du,a4,f2,bW,a5,f3,aa,dv,f4,dw,f5,f6,f7,f8,dx,bX int32
var dy,bY,dz,dA,dB,dC,t,K,u,L,N,O,P,f9,ga,v int32
var w,ab,x,d,a6,gb,gc,gd,ge,gf,gg,gh,gi,dD,bZ,gj int32
var ac,gk,gl,dE,h,dF,gm,gn,gp,gq,gr,gs,gt,gu,gv,gw int32
var gx,gy,gz,gA,gB,gC,gD,Q int32
var ad,gE,gF,R,gG,gH,e,gI,gJ,S,dG,dH,T,gK int64
var b0,b1,b2 float64
_,_,_,_,_,_,_,_,_,_=d3,ed,ej,ez,eR,e2,e7,fa,gy,gA
l=0
ad=0
dI=m.G0
dJ=m.G4
if dI-dJ<65536{goto O
}
dK=m.G0
b=dK-336
m.G0=b
dL= *_i32(a,uint32(l0))
c= *_i32(a,uint32(dL)+20)
b3=0
ae= *_i32(a,uint32(l2))
if ae==b3{f=b3
goto t
}
b4=int32(*_u16(a,uint32(ae)+16))
b5=514
if b4&b5!=b5{goto F
}
dM=int32(*_u8(a,uint32(ae)+18))
if dM!=1{goto F
}
dN= *_i32(a,uint32(ae)+8)
f=dN
t:af= *_i32(a,uint32(l2)+12)
if af==0{ag=l
goto u
}
b6=int32(*_u16(a,uint32(af)+16))
b7=514
if b6&b7!=b7{goto G
}
dQ=int32(*_u8(a,uint32(af)+18))
if dQ!=1{goto G
}
dR= *_i32(a,uint32(af)+8)
ag=dR
u:ah= *_i32(a,uint32(l2)+16)
if ah==0{y=l
goto v
}
b8=int32(*_u16(a,uint32(ah)+16))
b9=514
if b8&b9!=b9{goto H
}
dU=int32(*_u8(a,uint32(ah)+18))
if dU!=1{goto H
}
dV= *_i32(a,uint32(ah)+8)
y=dV
v:z= *_i32(a,uint32(l2)+20)
a7=int32(*_u16(a,uint32(z)+16))
if a7&36!=0{goto P
}
if a7&8!=0{goto Q
}
if a7&18==0{R=ad
goto e
}
dY= *_i32(a,uint32(z)+8)
if dY==0{R=ad
goto e
}
dZ=m.G0
ca=16
ai=dZ-ca
m.G0=ai
*_i64(a,uint32(ai)+8)=0
d0= *_i32(a,uint32(z)+8)
d1= *_i32(a,uint32(z)+12)
d2=int32(*_u8(a,uint32(z)+18))
d3=Fn23037(m,d0,ai+8,d1,d2)
a=m.M
gF= *_i64(a,uint32(ai)+8)
m.G0=ai+ca
R=gF
e:aj= *_i32(a,uint32(l2)+24)
if aj==0{g=l
goto w
}
cb=int32(*_u16(a,uint32(aj)+16))
cc=514
if cb&cc!=cc{goto I
}
d4=int32(*_u8(a,uint32(aj)+18))
if d4!=1{goto I
}
d5= *_i32(a,uint32(aj)+8)
g=d5
w:A= *_i32(a,uint32(l2)+28)
a8=int32(*_u16(a,uint32(A)+16))
if a8&36!=0{goto R
}
if a8&8!=0{goto S
}
if a8&18==0{e=ad
goto f
}
d8= *_i32(a,uint32(A)+8)
if d8==0{e=ad
goto f
}
d9=m.G0
cd=16
ak=d9-cd
m.G0=ak
*_i64(a,uint32(ak)+8)=0
ea= *_i32(a,uint32(A)+8)
eb= *_i32(a,uint32(A)+12)
ec=int32(*_u8(a,uint32(A)+18))
ed=Fn23037(m,ea,ak+8,eb,ec)
a=m.M
gH= *_i64(a,uint32(ak)+8)
m.G0=ak+cd
e=gH
f:B= *_i32(a,uint32(l2)+32)
a9=int32(*_u16(a,uint32(B)+16))
if a9&36!=0{goto T
}
if a9&8!=0{goto U
}
if a9&18==0{S=ad
goto g
}
ee= *_i32(a,uint32(B)+8)
if ee==0{S=ad
goto g
}
ef=m.G0
ce=16
al=ef-ce
m.G0=al
*_i64(a,uint32(al)+8)=0
eg= *_i32(a,uint32(B)+8)
eh= *_i32(a,uint32(B)+12)
ei=int32(*_u8(a,uint32(B)+18))
ej=Fn23037(m,eg,al+8,eh,ei)
a=m.M
gJ= *_i64(a,uint32(al)+8)
m.G0=al+ce
S=gJ
g:if f==0{Q=b
goto h
}
if y==0{Q=b
goto h
}
if g==0{Q=b
goto h
}
o=base.I32_wrap_i64(R)
if o<0{Q=b
goto h
}
i= *_i32(a,uint32(c)+364)
ap= *_i32(a,uint32(c)+20)
if ap<=0{goto x
}
cf= *_i32(a,uint32(c)+16)
if ap!=1{goto V
}
ch=l
W:bd= *_i32(a,uint32(cf+ch<<4)+4)
if bd==0{goto x
}
eo= *_i32(a,uint32(bd)+4)
ep= *_i32(a,uint32(bd))
*_i32(a,uint32(eo)+4)=ep
x:C=Fn23050(m,c,y,ag)
a=m.M
if C==0{Q=b
goto h
}
eq=int32(*_i16(a,uint32(C)+34))
if eq<=o{Q=b
goto h
}
ci=0
*_i32(a,uint32(c)+364)=ci
er= *_i32(a,uint32(C)+4)
k= *_i32(a,uint32(er+o*12))
dG=0
*_i64(a,uint32(b)+320)=dG
*_i32(a,uint32(b)+328)=ci
*_i64(a,uint32(b)+312)=dG
es=int32(*_i16(a,uint32(C)+32))
if o==es{goto X
}
cj=o
Y: *_i32(a,uint32(b)+320)=cj
ck=Fn23854(m,b+28,ag,c,f,base.I32_wrap_i64(S))
a=m.M
et=m.ExcPending
if et!=0{goto a
}
*_i32(a,uint32(b)+20)=0
*_i64(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)=15681
*_i32(a,uint32(b)+4)=15682
*_i32(a,uint32(b)+324)=C
*_i32(a,uint32(b)+24)=b+312
*_i32(a,uint32(b))=b+28
if ck!=0{v=l0
w=ck
ab=l2
x=b
d=c
a6=i
goto y
}
j= *_i32(a,uint32(b)+276)
if j!=0{goto Z
}
cE= *_i32(a,uint32(b)+280)
if cE!=0{goto aa
}
cG=Fn23857(m,b+28)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
if cG!=0{v=l0
w=cG
ab=l2
x=b
d=c
a6=i
goto y
}
cH= *_i32(a,uint32(b)+284)
cI= *_i32(a,uint32(cH)+28)
if cI!=0{goto ab
}
c8=l0
bF=cH
c9=l2
I=b
da=c
dH=e
db=f
dc=g
dd=i
ac:fL= *_i32(a,uint32(I)+152)
if C==fL{goto ad
}
dk=bF
ae:Fn23858(m,I,dk)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
t=c8
K=c9
u=I
L=da
T=dH
N=db
O=dc
P=dd
i:f9=Fn23859(m,t,u+312,N,O,base.I32_wrap_i64(T))
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
v=t
w=f9
ab=K
x=u
d=L
a6=P
y:switch w{case 0:goto r
case 1:goto af
default:}
ag:gd= *_i32(a,uint32(x)+32)
if gd!=0{goto ah
}
*_i32(a,uint32(v)+20)=w
gh= *_i32(a,uint32(v))
gi=int32(*_u8(a,uint32(gh)+16))
if gi&1==0{goto r
}
switch w-100{case 0:goto ai
case 1:goto aj
default:}
if w==516{ac=9269090
goto l
}
dD=8646069
bZ=w&255
if 28<uint32(bZ){ac=dD
goto l
}
if int32(1)<<(uint(bZ)%32)&21037060!=0{ac=dD
goto l
}
gj= *_i32(a,uint32(bZ<<2)+uint32(_consts[171]))
ac=gj
l:Fn22991(m,v,ac,-1,1,0)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
r:Fn23861(m,x+28)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
dE= *_i32(a,uint32(x)+312)
if dE!=0{goto ak
}
al: *_i32(a,uint32(d)+364)=a6
Q=x
h:m.G0=Q+336
return
O:base.Wasm_trap_unreachable()
for{}
F:if b4&1!=0{f=0
goto t
}
dO=Fn22866(m,ae,1)
a=m.M
dP=m.ExcPending
if dP==0{f=dO
goto t
}
a:return
G:if b6&1!=0{ag=l
goto u
}
dS=Fn22866(m,af,1)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
ag=dS
goto u
H:if b8&1!=0{y=l
goto v
}
dW=Fn22866(m,ah,1)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
y=dW
goto v
P:gE= *_i64(a,uint32(z))
R=gE
goto e
Q:b0= *_f64(a,uint32(z))
if base.F64_lt(b0,float64(-9.223372036854775e+18))!=0{goto am
}
if base.F64_gt(b0,float64(9.223372036854775e+18))!=0{goto an
}
R=base.I64_trunc_sat_f64_s(b0)
goto e
am:R=int64(-9223372036854775807-1)
goto e
an:R=9223372036854775807
goto e
I:if cb&1!=0{g=l
goto w
}
d6=Fn22866(m,aj,1)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
g=d6
goto w
R:gG= *_i64(a,uint32(A))
e=gG
goto f
S:b1= *_f64(a,uint32(A))
if base.F64_lt(b1,float64(-9.223372036854775e+18))!=0{goto ao
}
if base.F64_gt(b1,float64(9.223372036854775e+18))!=0{goto ap
}
e=base.I64_trunc_sat_f64_s(b1)
goto f
ao:e=int64(-9223372036854775807-1)
goto f
ap:e=9223372036854775807
goto f
T:gI= *_i64(a,uint32(B))
S=gI
goto g
U:b2= *_f64(a,uint32(B))
if base.F64_lt(b2,float64(-9.223372036854775e+18))!=0{goto aq
}
if base.F64_gt(b2,float64(9.223372036854775e+18))!=0{goto ar
}
S=base.I64_trunc_sat_f64_s(b2)
goto g
aq:S=int64(-9223372036854775807-1)
goto g
ar:S=9223372036854775807
goto g
V:aq=cf+20
cg=l
as:ba= *_i32(a,uint32(aq-16))
if ba!=0{goto at
}
au:bb= *_i32(a,uint32(aq))
if bb!=0{goto av
}
aw:bc=cg+2
if ap&2147483646!=bc{aq=aq+32
cg=bc
goto as
}
if ap&1==0{goto x
}
ch=bc
goto W
at:ek= *_i32(a,uint32(ba)+4)
el= *_i32(a,uint32(ba))
*_i32(a,uint32(ek)+4)=el
goto au
av:em= *_i32(a,uint32(bb)+4)
en= *_i32(a,uint32(bb))
*_i32(a,uint32(em)+4)=en
goto aw
X:cj= -1
goto Y
z:dl= *_i32(a,uint32(bJ)+48)
if dl==0{t=l0
K=l2
u=b
L=c
T=e
N=f
O=g
P=i
goto i
}
dm=b+308
fW= *_i32(a,uint32(b)+312)
fX= *_i32(a,uint32(b)+316)
aY=fW
Y=dl
bL=fX
ax:dn= *_i32(a,uint32(Y)+20)
if 0<dn{goto ay
}
dA=aY
dB=bL
az:dC= *_i32(a,uint32(Y)+4)
if dC!=0{aY=dA
Y=dC
bL=dB
goto ax
}
t=l0
K=l2
u=b
L=c
T=e
N=f
O=g
P=i
goto i
J: *_i32(a,uint32(b)+324)=j
bJ=j
bK=l
goto z
Z:eu=int32(*_u8(a,uint32(j)+43))
switch eu{case 0:default:t=l0
K=l2
u=b
L=c
T=e
N=f
O=g
P=i
goto i
case 2:goto aA
}
cm= *_i32(a,uint32(j))
if cm==0{goto J
}
bf=cm
bg=y
aB:bh=int32(*_u8(a,uint32(bg)))
cn=int32(*_u8(a,uint32(bf)))
if bh==cn{goto aC
}
eE=int32(*_u8(a,uint32(bh)+uint32(_consts[172])))
eF=int32(*_u8(a,uint32(cn)+uint32(_consts[172])))
if eE!=eF{goto J
}
aD:co=1
bf=bf+co
bg=bg+co
goto aB
aA:ar= *_i32(a,uint32(j)+44)
ev= *_i32(a,uint32(ar)+4)
*_i32(a,uint32(ar)+4)=ev& -2097153
cl=0
*_i32(a,uint32(b)+40)=cl
Fn23517(m,b+28,ar,cl)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
ex= *_i32(a,uint32(b)+40)
ey=int32(*_u8(a,uint32(c)+87))
if ey!=0{goto aE
}
be=ex
aF:if be!=0{v=l0
w=be
ab=l2
x=b
d=c
a6=i
goto y
}
ez=Fn23505(m,b,ar)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
t=l0
K=l2
u=b
L=c
T=e
N=f
O=g
P=i
goto i
aE:be=7
goto aF
m:eK= *_i32(a,uint32(b)+320)
if 0<=eK{goto A
}
av= *_i32(a,uint32(b)+308)
if av==0{goto A
}
cq=j+32
eL= *_i32(a,uint32(av))
if cq==eL{goto aG
}
bk=av
aH:aw= *_i32(a,uint32(bk)+12)
if aw==0{goto A
}
eM= *_i32(a,uint32(aw))
if eM!=cq{bk=aw
goto aH
}
ax=aw
cr=bk+12
aI:eN= *_i32(a,uint32(ax)+12)
*_i32(a,uint32(cr))=eN
eO= *_i32(a,uint32(b)+312)
*_i32(a,uint32(ax)+12)=eO
*_i32(a,uint32(b)+312)=ax
eP= *_i32(a,uint32(b)+316)
*_i32(a,uint32(b)+316)=eP+1
A:eQ= *_i32(a,uint32(j)+16)
eR=Fn23522(m,b,eQ)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
eT= *_i32(a,uint32(b)+276)
cs= *_i32(a,uint32(eT)+8)
if cs!=0{goto aJ
}
aK:cw= *_i32(a,uint32(b)+280)
if cw!=0{goto aL
}
aM:cA=1
br= *_i32(a,uint32(b)+276)
eY=int32(*_i16(a,uint32(br)+34))
if eY<=0{bJ=br
bK=cA
goto z
}
bs=8
cB=0
n=br
aN:eZ= *_i32(a,uint32(n)+4)
bt=int32(*_u16(a,uint32(eZ+bs)))
if bt==0{p=n
goto n
}
e0=int32(*_u8(a,uint32(n)+43))
if e0!=0{p=n
goto n
}
bu= *_i32(a,uint32(n)+52)
if bu==0{p=n
goto n
}
e1= *_i32(a,uint32(bu))
if e1<bt{p=n
goto n
}
cC= *_i32(a,uint32(bu+bt<<4-8))
if cC==0{p=n
goto n
}
e2=Fn23462(m,b,cC)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
e4= *_i32(a,uint32(b)+276)
p=e4
n:cD=cB+1
e5=int32(*_i16(a,uint32(p)+34))
if cD<e5{bs=bs+12
cB=cD
n=p
goto aN
}
bJ=p
bK=cA
goto z
K:eH= *_i32(a,uint32(au)+12)
*_i32(a,uint32(cp))=eH
eI= *_i32(a,uint32(b)+312)
*_i32(a,uint32(au)+12)=eI
*_i32(a,uint32(b)+312)=au
eJ= *_i32(a,uint32(b)+316)
*_i32(a,uint32(b)+316)=eJ+1
goto m
aO:bj=as
aP:at= *_i32(a,uint32(bj)+12)
if at==0{goto m
}
eG= *_i32(a,uint32(at))
if eG!=bi{bj=at
goto aP
}
au=at
cp=bj+12
goto K
aC:if bh!=0{goto aD
}
*_i32(a,uint32(b)+324)=j
eB=int32(*_i16(a,uint32(j)+34))
if eB<=o{goto m
}
eC= *_i32(a,uint32(j)+4)
bi= *_i32(a,uint32(eC+o*12))
if bi==0{goto m
}
as= *_i32(a,uint32(b)+308)
if as==0{goto m
}
eD= *_i32(a,uint32(as))
if eD!=bi{goto aO
}
au=as
cp=b+308
goto K
aG:ax=av
cr=b+308
goto aI
aJ:bl=cs
aQ:bm= *_i32(a,uint32(bl)+40)
if bm==0{goto o
}
ct= *_i32(a,uint32(bm))
if ct<=0{goto o
}
ay=ct
bn=bm+8
aR:cu= *_i32(a,uint32(bn))
if cu!=0{goto aS
}
if ay<2{goto o
}
aT:ay=ay-1
bn=bn+16
goto aR
o:cv= *_i32(a,uint32(bl)+20)
if cv!=0{bl=cv
goto aQ
}
goto aK
aS:eU=Fn23462(m,b,cu)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
if eU!=0{goto o
}
if 1<ay{goto aT
}
goto o
aL:bo=cw
aU:bp= *_i32(a,uint32(bo)+40)
if bp==0{goto p
}
cx= *_i32(a,uint32(bp))
if cx<=0{goto p
}
az=cx
bq=bp+8
aV:cy= *_i32(a,uint32(bq))
if cy!=0{goto aW
}
if az<2{goto p
}
aX:az=az-1
bq=bq+16
goto aV
p:cz= *_i32(a,uint32(bo)+20)
if cz!=0{bo=cz
goto aU
}
goto aM
aW:eW=Fn23462(m,b,cy)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
if eW!=0{goto p
}
if 1<az{goto aX
}
goto p
aa:e6= *_i32(a,uint32(cE)+40)
e7=Fn23522(m,b,e6)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
e9= *_i32(a,uint32(b)+280)
cF= *_i32(a,uint32(e9)+36)
if cF==0{t=l0
K=l2
u=b
L=c
T=e
N=f
O=g
P=i
goto i
}
fa=Fn23462(m,b,cF)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
t=l0
K=l2
u=b
L=c
T=e
N=f
O=g
P=i
goto i
ab:cJ=b+308
U=cI
aY:am= *_i32(a,uint32(U)+12)
if am==0{goto q
}
fd= *_i32(a,uint32(am)+8)
fe=int32(*_u8(a,uint32(am)+23))
if fe&1!=0{goto aZ
}
cP=am+52
a0:fh= *_i32(a,uint32(cP))
fi=Fn23040(m,b+28,0,fd,fh)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
if fi!=C{goto q
}
cQ= *_i32(a,uint32(U)+28)
if cQ!=0{goto a1
}
a2:aH= *_i32(a,uint32(U)+24)
if aH==0{goto B
}
cY= *_i32(a,uint32(aH))
if cY<=0{goto B
}
ft= *_i32(a,uint32(b)+312)
bz=0
V=cY
E=ft
a3:if k==0{F=V
W=E
goto j
}
aI= *_i32(a,uint32(aH+4+bz<<2))
if aI==0{F=V
W=E
goto j
}
aJ=0
a4:bA=int32(*_u8(a,uint32(aJ+aI)))
cZ=int32(*_u8(a,uint32(aJ+k)))
if bA==cZ{goto a5
}
fz=int32(*_u8(a,uint32(bA)+uint32(_consts[172])))
fA=int32(*_u8(a,uint32(cZ)+uint32(_consts[172])))
if fz!=fA{F=V
W=E
goto j
}
a6:aJ=aJ+1
goto a4
a7:fK= *_i32(a,uint32(b)+284)
c8=l0
bF=fK
c9=l2
I=b
da=c
dH=e
db=f
dc=g
dd=i
goto ac
q:c7= *_i32(a,uint32(U)+36)
if c7!=0{U=c7
goto aY
}
goto a7
aZ:ff= *_i32(a,uint32(b)+28)
cK= *_i32(a,uint32(ff)+16)
cL= *_i32(a,uint32(am)+52)
if cL==0{goto a8
}
bv=cK+12
cM= -1
a9:cN=cM+1
fg= *_i32(a,uint32(bv))
if fg!=cL{bv=bv+16
cM=cN
goto a9
}
cO=cN
ba:cP=cK+cO<<4
goto a0
a8:cO= -32768
goto ba
a1:aA=b+312
cR=0
aB= *_i32(a,uint32(cQ)+8)
if aB==cR{goto C
}
cS= *_i32(a,uint32(aB))
if cS<=0{goto C
}
cT=b+308
bw=cR
D=cS
bb:if k==0{q=D
goto b
}
cU=aB+8+bw<<4
fk=int32(*_u16(a,uint32(cU)+9))
if fk&3!=0{q=D
goto b
}
aC= *_i32(a,uint32(cU)+4)
if aC==0{q=D
goto b
}
aD=0
bc:bx=int32(*_u8(a,uint32(aD+aC)))
cV=int32(*_u8(a,uint32(aD+k)))
if bx==cV{goto bd
}
fr=int32(*_u8(a,uint32(bx)+uint32(_consts[172])))
fs=int32(*_u8(a,uint32(cV)+uint32(_consts[172])))
if fr!=fs{q=D
goto b
}
be:aD=aD+1
goto bc
C:goto a2
b:cX=bw+1
if cX<q{bw=cX
D=q
goto bb
}
goto C
bd:if bx!=0{goto be
}
aE= *_i32(a,uint32(cT))
if aE==0{q=D
goto b
}
fl= *_i32(a,uint32(aE))
if aC!=fl{goto bf
}
aG=aE
cW=cT
bg:fn= *_i32(a,uint32(aG)+12)
*_i32(a,uint32(cW))=fn
fo= *_i32(a,uint32(aA)+4)
*_i32(a,uint32(aA)+4)=fo+1
fp= *_i32(a,uint32(aA))
*_i32(a,uint32(aG)+12)=fp
*_i32(a,uint32(aA))=aG
fq= *_i32(a,uint32(aB))
q=fq
goto b
bf:by=aE
bh:aF= *_i32(a,uint32(by)+12)
if aF==0{q=D
goto b
}
fm= *_i32(a,uint32(aF))
if fm!=aC{by=aF
goto bh
}
aG=aF
cW=by+12
goto bg
B:aM= *_i32(a,uint32(U)+20)
if aM==0{goto q
}
c2= *_i32(a,uint32(aM))
if c2<=0{goto q
}
fB= *_i32(a,uint32(b)+312)
bC=0
G=c2
r=fB
bi:if k==0{s=G
H=r
goto c
}
c3=aM+8+bC<<4
fC=int32(*_u16(a,uint32(c3)+9))
if fC&3!=0{s=G
H=r
goto c
}
aN= *_i32(a,uint32(c3)+4)
if aN==0{s=G
H=r
goto c
}
aO=0
bj:bD=int32(*_u8(a,uint32(aO+aN)))
c4=int32(*_u8(a,uint32(aO+k)))
if bD==c4{goto bk
}
fI=int32(*_u8(a,uint32(bD)+uint32(_consts[172])))
fJ=int32(*_u8(a,uint32(c4)+uint32(_consts[172])))
if fI!=fJ{s=G
H=r
goto c
}
bl:aO=aO+1
goto bj
j:c1=bz+1
if c1<F{bz=c1
V=F
E=W
goto a3
}
goto B
a5:if bA!=0{goto a6
}
aK= *_i32(a,uint32(b)+308)
if aK==0{F=V
W=E
goto j
}
fu= *_i32(a,uint32(aK))
if aI!=fu{goto bm
}
an=aK
c0=cJ
bn:fw= *_i32(a,uint32(an)+12)
*_i32(a,uint32(c0))=fw
*_i32(a,uint32(an)+12)=E
fx= *_i32(a,uint32(b)+316)
*_i32(a,uint32(b)+316)=fx+1
*_i32(a,uint32(b)+312)=an
fy= *_i32(a,uint32(aH))
F=fy
W=an
goto j
bm:bB=aK
bo:aL= *_i32(a,uint32(bB)+12)
if aL==0{F=V
W=E
goto j
}
fv= *_i32(a,uint32(aL))
if fv!=aI{bB=aL
goto bo
}
an=aL
c0=bB+12
goto bn
c:c6=bC+1
if c6<s{bC=c6
G=s
r=H
goto bi
}
goto q
bk:if bD!=0{goto bl
}
aP= *_i32(a,uint32(b)+308)
if aP==0{s=G
H=r
goto c
}
fD= *_i32(a,uint32(aP))
if aN!=fD{goto bp
}
ao=aP
c5=cJ
bq:fF= *_i32(a,uint32(ao)+12)
*_i32(a,uint32(c5))=fF
*_i32(a,uint32(ao)+12)=r
fG= *_i32(a,uint32(b)+316)
*_i32(a,uint32(b)+316)=fG+1
*_i32(a,uint32(b)+312)=ao
fH= *_i32(a,uint32(aM))
s=fH
H=ao
goto c
bp:bE=aP
br:aQ= *_i32(a,uint32(bE)+12)
if aQ==0{s=G
H=r
goto c
}
fE= *_i32(a,uint32(aQ))
if fE!=aN{bE=aQ
goto br
}
ao=aQ
c5=bE+12
goto bq
ad:aR=I+312
de=0
aS= *_i32(a,uint32(bF)+16)
if aS==de{goto D
}
df= *_i32(a,uint32(aS))
if df<=0{goto D
}
dg=I+308
bG=de
X=df
bs:if k==0{J=X
goto k
}
aT= *_i32(a,uint32(aS+4+bG<<2))
if aT==0{J=X
goto k
}
aU=0
bt:bH=int32(*_u8(a,uint32(aU+aT)))
dh=int32(*_u8(a,uint32(aU+k)))
if bH==dh{goto bu
}
fS=int32(*_u8(a,uint32(bH)+uint32(_consts[172])))
fT=int32(*_u8(a,uint32(dh)+uint32(_consts[172])))
if fS!=fT{J=X
goto k
}
bv:aU=aU+1
goto bt
D:fU= *_i32(a,uint32(I)+284)
dk=fU
goto ae
k:dj=bG+1
if dj<J{bG=dj
X=J
goto bs
}
goto D
bu:if bH!=0{goto bv
}
aV= *_i32(a,uint32(dg))
if aV==0{J=X
goto k
}
fM= *_i32(a,uint32(aV))
if aT!=fM{goto bw
}
aX=aV
di=dg
bx:fO= *_i32(a,uint32(aX)+12)
*_i32(a,uint32(di))=fO
fP= *_i32(a,uint32(aR)+4)
*_i32(a,uint32(aR)+4)=fP+1
fQ= *_i32(a,uint32(aR))
*_i32(a,uint32(aX)+12)=fQ
*_i32(a,uint32(aR))=aX
fR= *_i32(a,uint32(aS))
J=fR
goto k
bw:bI=aV
by:aW= *_i32(a,uint32(bI)+12)
if aW==0{J=X
goto k
}
fN= *_i32(a,uint32(aW))
if fN!=aT{bI=aW
goto by
}
aX=aW
di=bI+12
goto bx
ay:do= *_i32(a,uint32(Y)+8)
dp=aY
aZ=0
bM=aY
bN=bL
bz:if bK==0{goto s
}
bO=Y+36+aZ<<3
fY= *_i32(a,uint32(bO))
if fY!=o{goto s
}
a0= *_i32(a,uint32(b)+308)
if a0==0{goto s
}
fZ= *_i32(a,uint32(a0))
if bO!=fZ{goto bA
}
Z=a0
dq=dm
bB:f1= *_i32(a,uint32(Z)+12)
*_i32(a,uint32(dq))=f1
*_i32(a,uint32(Z)+12)=bM
*_i32(a,uint32(b)+312)=Z
dr=bN+1
*_i32(a,uint32(b)+316)=dr
ds=Z
bQ=Z
bR=dr
bC:if do==0{goto d
}
bS=y
bT=do
bD:bU=int32(*_u8(a,uint32(bT)))
dt=int32(*_u8(a,uint32(bS)))
if bU==dt{goto bE
}
f7=int32(*_u8(a,uint32(bU)+uint32(_consts[172])))
f8=int32(*_u8(a,uint32(dt)+uint32(_consts[172])))
if f7!=f8{goto d
}
bF:dx=1
bS=bS+dx
bT=bT+dx
goto bD
bG:dA=bX
dB=bY
goto az
s:ds=dp
bQ=bM
bR=bN
goto bC
bA:bP=a0
bH:a1= *_i32(a,uint32(bP)+12)
if a1==0{goto s
}
f0= *_i32(a,uint32(a1))
if f0!=bO{bP=a1
goto bH
}
Z=a1
dq=bP+12
goto bB
L:dz=aZ+1
if dz<dn{dp=bX
aZ=dz
bM=dy
bN=bY
goto bz
}
goto bG
d:bX=ds
dy=bQ
bY=bR
goto L
bE:if bU!=0{goto bF
}
a2= *_i32(a,uint32(Y+aZ<<3)+40)
if a2==0{goto d
}
if k==0{goto d
}
a3=0
bI:bV=int32(*_u8(a,uint32(a3+a2)))
du=int32(*_u8(a,uint32(a3+k)))
if bV==du{goto bJ
}
f5=int32(*_u8(a,uint32(bV)+uint32(_consts[172])))
f6=int32(*_u8(a,uint32(du)+uint32(_consts[172])))
if f5!=f6{goto d
}
bK:a3=a3+1
goto bI
bJ:if bV!=0{goto bK
}
a4= *_i32(a,uint32(b)+308)
if a4==0{goto d
}
f2= *_i32(a,uint32(a4))
if a2!=f2{goto bL
}
aa=a4
dv=dm
bM:f4= *_i32(a,uint32(aa)+12)
*_i32(a,uint32(dv))=f4
*_i32(a,uint32(aa)+12)=bQ
*_i32(a,uint32(b)+312)=aa
dw=bR+1
*_i32(a,uint32(b)+316)=dw
bX=aa
dy=aa
bY=dw
goto L
bL:bW=a4
bN:a5= *_i32(a,uint32(bW)+12)
if a5==0{goto d
}
f3= *_i32(a,uint32(a5))
if f3!=a2{bW=a5
goto bN
}
aa=a5
dv=bW+12
goto bM
af:gK= *_i64(a,uint32(d)+32)
if gK&268435457!=1{goto ag
}
gb= *_i32(a,uint32(ab))
Fn23002(m,v,gb)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
goto r
ah:ge= *_i32(a,uint32(ab)+4)
gf= *_i32(a,uint32(ab)+8)
Fn23860(m,v,9844351,ge,gf,x+28)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
goto r
aj:ac=8953956
goto l
ai:ac=8953370
goto l
ak:h=dE
bO:dF= *_i32(a,uint32(h)+12)
if d==0{goto M
}
gm= *_i32(a,uint32(d)+356)
if uint32(gm)<=uint32(h){goto N
}
gn= *_i32(a,uint32(d)+348)
if uint32(gn)<=uint32(h){goto bP
}
gq= *_i32(a,uint32(d)+352)
if uint32(h)<uint32(gq){goto N
}
gr= *_i32(a,uint32(d)+336)
*_i32(a,uint32(h))=gr
*_i32(a,uint32(d)+336)=h
E:if dF!=0{h=dF
goto bO
}
goto al
M:gu= *(*int32)(unsafe.Add(a,_consts[159]))
if gu!=0{goto bQ
}
bR:gC= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[gC].(func(*base.Module,int32))(m,h)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
goto E
N:gs= *_i32(a,uint32(d)+528)
if gs==0{goto M
}
Fn22852(m,d,h)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
goto E
bP:gp= *_i32(a,uint32(d)+344)
*_i32(a,uint32(h))=gp
*_i32(a,uint32(d)+344)=h
goto E
bQ:gv= *(*int32)(unsafe.Add(a,_consts[158]))
gw=m.T0[gv].(func(*base.Module,int32)int32)(m,h)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
gy=28166848
gz= *(*int32)(unsafe.Add(a,_consts[164]))
*(*int32)(unsafe.Add(a,_consts[164]))=gz-gw
gA=28166884
gB= *(*int32)(unsafe.Add(a,_consts[167]))
*(*int32)(unsafe.Add(a,_consts[167]))=gB-1
goto bR
}
func Fn30700(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var D,ci,b,aZ,a0,T,a1,n,a2,o,a3,p,cj,ck,v,a4 int32
var w,U,x,y,cl,E,V,cm,W,cn,X,co,Y,Z,cp,cq int32
var cr,aa,a5,ab,ac,ad,ae,q,a6,a7,a8,z,af,a9,r,ba int32
var bb,bc,A,ag,bd,s,be,bf,bg,ah,ai,bh,bi,B,aj,bj int32
var bk,F,G,H,cs,bl,I,ct,ak,cu,J,al,am,K,cv,bm int32
var C,cw,L,an,cx,ao,bn,bo,ap,aq,cy,ar,bp,as,t,cz int32
var at,bq,au,br,av,cA,cB,cC,aw,bs,f,ax,cD,ay,cE,az int32
var cF,aA,j,k,l,bt,bu,bv,bw,bx,by,d,aB,aC,aD,u int32
var aE,aF,aG,g,cG,aH,bz,cH,aI,bA,cI,bB,bC,cJ,N,bD int32
var cK,aJ,bE,cL,aK,bF,cM,bG,bH,cN,O,bI,cO,aL,bJ,cP int32
var aM,bK,cQ,bL,bM,cR,P,bN,cS,aN,bO,cT,aO,bP,cU,bQ int32
var bR,cV,Q,bS,cW,aP,bT,cX,aQ,bU,cY,bV,bW,cZ,R,bX int32
var c0,aR,bY,c1,aS,bZ,c2,b0,b1,c3,S,b2,c4,aT,b3,c5 int32
var aU,b4,c6,b5,b6,c7,aV,b7,c8,aW,b8,c9,aX,b9,da,ca int32
var cb,db,cc,cd,e,aY,dc,h,dd,i,de,df,dg,ce,dh,di int32
var dj,dk,cf,dl,dm,dn,do,dp,dq,dr,ds,cg,dt,du,dv,dw int32
var dx,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM int32
var dN,dO,dP,dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1,d2 int32
var d3,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ch int32
var c int64
D=0
ci=m.G0
b=ci-24832
m.G0=b
aZ=7
a0=l3<<(uint(aZ)%32)
T= -512
a1=64
n=a0&T|a1
a2=l2<<6
o=a2&T|32
a3=l1<<(uint(aZ)%32)
p=a3&T|a1
cj= *_i32(a,uint32(l0)+460)
ck= *_i32(a,uint32(cj)+28)
v= *_i32(a,uint32(l0)+132)
if v<=D{goto e
}
a4=448
w=a0|a4
U=1
x=a2|480
y=a3|a4
cl= *_i32(a,uint32(l0)+44)
E=2
V=cl<<(uint(E)%32)
cm= *_i32(a,uint32(V)+uint32(_consts[173]))
W= *_i32(a,uint32(cm<<(uint(E)%32))+uint32(_consts[174]))
cn= *_i32(a,uint32(V)+uint32(_consts[175]))
X= *_i32(a,uint32(cn<<(uint(E)%32))+uint32(_consts[174]))
co= *_i32(a,uint32(V)+uint32(_consts[176]))
Y= *_i32(a,uint32(co<<(uint(E)%32))+uint32(_consts[174]))
Z= *_i32(a,uint32(l0)+136)
cp= *_i32(a,uint32(Z)+8)
cq= *_i32(a,uint32(Z)+4)
cr= *_i32(a,uint32(Z))
aa=2147483647
a5=v
ab=cp
ac=cq
ad=cr
ae=b+8448
f:q=int32(*_i16(a,uint32(ad)))
if q<p{goto g
}
if y<q{goto h
}
if(p+y)>>(uint(U)%32)<q{goto i
}
a8=y
j:z=0
af=a8
b:a9=(q-af)*Y
r=int32(*_i16(a,uint32(ac)))
if r<o{goto k
}
if x<r{goto l
}
if(o+x)>>(uint(U)%32)<r{goto m
}
bc=x
n:A=z
ag=bc
c:bd=(r-ag)*X
s=int32(*_i16(a,uint32(ab)))
if s<n{goto o
}
if w<s{goto p
}
if(n+w)>>(uint(U)%32)<s{goto q
}
bg=w
r:ah=A
ai=bg
d: *_i32(a,uint32(ae))=ah
bh=(s-ai)*W
bi=bd*bd+a9*a9+bh*bh
if bi<aa{goto s
}
B=aa
t:aj=2
bj=a5-1
if bj!=0{aa=B
a5=bj
ab=ab+aj
ac=ac+aj
ad=ad+aj
ae=ae+4
goto f
}
bk=0
if v!=1{goto u
}
am=bk
K=D
v:cv= *_i32(a,uint32(b+8448+am<<2))
if B<cv{C=K
goto a
}
bm=1
*_u16(a,uint32(b+256+K<<(uint(bm)%32)))=uint16(am)
C=K+bm
a:c=9223372034707292159
*_i64(a,uint32(b)+uint32(_consts[177]))=c
*_i64(a,uint32(b)+uint32(_consts[178]))=c
*_i64(a,uint32(b)+uint32(_consts[179]))=c
*_i64(a,uint32(b)+uint32(_consts[180]))=c
*_i64(a,uint32(b)+uint32(_consts[181]))=c
*_i64(a,uint32(b)+uint32(_consts[182]))=c
*_i64(a,uint32(b)+uint32(_consts[183]))=c
*_i64(a,uint32(b)+uint32(_consts[184]))=c
*_i64(a,uint32(b)+uint32(_consts[185]))=c
*_i64(a,uint32(b)+uint32(_consts[186]))=c
*_i64(a,uint32(b)+uint32(_consts[187]))=c
*_i64(a,uint32(b)+uint32(_consts[188]))=c
*_i64(a,uint32(b)+uint32(_consts[189]))=c
*_i64(a,uint32(b)+uint32(_consts[190]))=c
*_i64(a,uint32(b)+uint32(_consts[191]))=c
*_i64(a,uint32(b)+uint32(_consts[192]))=c
*_i64(a,uint32(b)+uint32(_consts[193]))=c
*_i64(a,uint32(b)+uint32(_consts[194]))=c
*_i64(a,uint32(b)+uint32(_consts[195]))=c
*_i64(a,uint32(b)+uint32(_consts[196]))=c
*_i64(a,uint32(b)+uint32(_consts[197]))=c
*_i64(a,uint32(b)+uint32(_consts[198]))=c
*_i64(a,uint32(b)+uint32(_consts[199]))=c
*_i64(a,uint32(b)+uint32(_consts[200]))=c
*_i64(a,uint32(b)+uint32(_consts[201]))=c
*_i64(a,uint32(b)+uint32(_consts[202]))=c
*_i64(a,uint32(b)+uint32(_consts[203]))=c
*_i64(a,uint32(b)+uint32(_consts[204]))=c
*_i64(a,uint32(b)+uint32(_consts[205]))=c
*_i64(a,uint32(b)+uint32(_consts[206]))=c
*_i64(a,uint32(b)+uint32(_consts[207]))=c
*_i64(a,uint32(b)+uint32(_consts[208]))=c
*_i64(a,uint32(b)+uint32(_consts[209]))=c
*_i64(a,uint32(b)+uint32(_consts[210]))=c
*_i64(a,uint32(b)+uint32(_consts[211]))=c
*_i64(a,uint32(b)+uint32(_consts[212]))=c
*_i64(a,uint32(b)+uint32(_consts[213]))=c
*_i64(a,uint32(b)+uint32(_consts[214]))=c
*_i64(a,uint32(b)+uint32(_consts[215]))=c
*_i64(a,uint32(b)+uint32(_consts[216]))=c
*_i64(a,uint32(b)+uint32(_consts[217]))=c
*_i64(a,uint32(b)+uint32(_consts[218]))=c
*_i64(a,uint32(b)+uint32(_consts[219]))=c
*_i64(a,uint32(b)+uint32(_consts[220]))=c
*_i64(a,uint32(b)+uint32(_consts[221]))=c
*_i64(a,uint32(b)+uint32(_consts[222]))=c
*_i64(a,uint32(b)+uint32(_consts[223]))=c
*_i64(a,uint32(b)+uint32(_consts[224]))=c
*_i64(a,uint32(b)+uint32(_consts[225]))=c
*_i64(a,uint32(b)+uint32(_consts[226]))=c
*_i64(a,uint32(b)+uint32(_consts[227]))=c
*_i64(a,uint32(b)+uint32(_consts[228]))=c
*_i64(a,uint32(b)+uint32(_consts[229]))=c
*_i64(a,uint32(b)+uint32(_consts[230]))=c
*_i64(a,uint32(b)+uint32(_consts[231]))=c
*_i64(a,uint32(b)+uint32(_consts[232]))=c
*_i64(a,uint32(b)+uint32(_consts[233]))=c
*_i64(a,uint32(b)+uint32(_consts[234]))=c
*_i64(a,uint32(b)+uint32(_consts[235]))=c
*_i64(a,uint32(b)+uint32(_consts[236]))=c
*_i64(a,uint32(b)+uint32(_consts[237]))=c
*_i64(a,uint32(b)+uint32(_consts[238]))=c
*_i64(a,uint32(b)+uint32(_consts[239]))=c
*_i64(a,uint32(b)+uint32(_consts[240]))=c
if 0<C{goto w
}
x:e=b
aY=0
y:dc= *_i32(a,uint32(aY+(ck+l1&1073741820<<2)))
h=dc+l2&-8<<6+l3&-4<<1
dd=int32(*_u16(a,uint32(e)))
i=1
de=dd+i
*_u16(a,uint32(h))=uint16(de)
df=int32(*_u16(a,uint32(e+2)))
dg=df+i
*_u16(a,uint32(h)+2)=uint16(dg)
ce=4
dh=int32(*_u16(a,uint32(e+ce)))
di=dh+i
*_u16(a,uint32(h)+4)=uint16(di)
dj=int32(*_u16(a,uint32(e+6)))
dk=dj+i
*_u16(a,uint32(h)+6)=uint16(dk)
cf= -64
dl=int32(*_u16(a,uint32(e+8)))
dm=dl+i
*_u16(a,uint32(h-cf))=uint16(dm)
dn=int32(*_u16(a,uint32(e+10)))
do=dn+i
*_u16(a,uint32(h+66))=uint16(do)
dp=int32(*_u16(a,uint32(e+12)))
dq=dp+i
*_u16(a,uint32(h+68))=uint16(dq)
dr=int32(*_u16(a,uint32(e+14)))
ds=dr+i
*_u16(a,uint32(h+70))=uint16(ds)
cg=16
dt=int32(*_u16(a,uint32(e+cg)))
du=dt+i
*_u16(a,uint32(h+128))=uint16(du)
dv=int32(*_u16(a,uint32(e+18)))
dw=dv+i
*_u16(a,uint32(h+130))=uint16(dw)
dx=int32(*_u16(a,uint32(e+20)))
dy=dx+i
*_u16(a,uint32(h+132))=uint16(dy)
dz=int32(*_u16(a,uint32(e+22)))
dA=dz+i
*_u16(a,uint32(h+134))=uint16(dA)
dB=int32(*_u16(a,uint32(e+24)))
dC=dB+i
*_u16(a,uint32(h+192))=uint16(dC)
dD=int32(*_u16(a,uint32(e+26)))
dE=dD+i
*_u16(a,uint32(h+194))=uint16(dE)
dF=int32(*_u16(a,uint32(e+28)))
dG=dF+i
*_u16(a,uint32(h+196))=uint16(dG)
dH=int32(*_u16(a,uint32(e+30)))
dI=dH+i
*_u16(a,uint32(h+198))=uint16(dI)
dJ=int32(*_u16(a,uint32(e+32)))
dK=dJ+i
*_u16(a,uint32(h+256))=uint16(dK)
dL=int32(*_u16(a,uint32(e+34)))
dM=dL+i
*_u16(a,uint32(h+258))=uint16(dM)
dN=int32(*_u16(a,uint32(e+36)))
dO=dN+i
*_u16(a,uint32(h+260))=uint16(dO)
dP=int32(*_u16(a,uint32(e+38)))
dQ=dP+i
*_u16(a,uint32(h+262))=uint16(dQ)
dR=int32(*_u16(a,uint32(e+40)))
dS=dR+i
*_u16(a,uint32(h+320))=uint16(dS)
dT=int32(*_u16(a,uint32(e+42)))
dU=dT+i
*_u16(a,uint32(h+322))=uint16(dU)
dV=int32(*_u16(a,uint32(e+44)))
dW=dV+i
*_u16(a,uint32(h+324))=uint16(dW)
dX=int32(*_u16(a,uint32(e+46)))
dY=dX+i
*_u16(a,uint32(h+326))=uint16(dY)
dZ=int32(*_u16(a,uint32(e+48)))
d0=dZ+i
*_u16(a,uint32(h+384))=uint16(d0)
d1=int32(*_u16(a,uint32(e+50)))
d2=d1+i
*_u16(a,uint32(h+386))=uint16(d2)
d3=int32(*_u16(a,uint32(e+52)))
d4=d3+i
*_u16(a,uint32(h+388))=uint16(d4)
d5=int32(*_u16(a,uint32(e+54)))
d6=d5+i
*_u16(a,uint32(h+390))=uint16(d6)
d7=int32(*_u16(a,uint32(e+56)))
d8=d7+i
*_u16(a,uint32(h+448))=uint16(d8)
d9=int32(*_u16(a,uint32(e+58)))
ea=d9+i
*_u16(a,uint32(h+450))=uint16(ea)
eb=int32(*_u16(a,uint32(e+60)))
ec=eb+i
*_u16(a,uint32(h+452))=uint16(ec)
ed=int32(*_u16(a,uint32(e+62)))
ee=ed+i
*_u16(a,uint32(h+454))=uint16(ee)
ch=aY+ce
if ch!=cg{e=e-cf
aY=ch
goto y
}
m.G0=b+24832
return
e:C=D
goto a
g:a6=Y*(q-p)
z=a6*a6
af=y
goto b
h:a7=Y*(q-y)
z=a7*a7
af=p
goto b
i:a8=p
goto j
k:ba=X*(r-o)
A=ba*ba+z
ag=x
goto c
l:bb=X*(r-x)
A=bb*bb+z
ag=o
goto c
m:bc=o
goto n
o:be=W*(s-n)
ah=be*be+A
ai=w
goto d
p:bf=W*(s-w)
ah=bf*bf+A
ai=n
goto d
q:bg=n
goto r
s:B=bi
goto t
u:F=b+8448
G=bk
H=D
z:cs= *_i32(a,uint32(F))
if cs<=B{goto A
}
I=H
B:ct= *_i32(a,uint32(F+4))
if ct<=B{goto C
}
J=I
D:al=G+2
if v&2147483646!=al{F=F+8
G=al
H=J
goto z
}
if v&1==0{C=J
goto a
}
am=al
K=J
goto v
A:bl=1
*_u16(a,uint32(b+256+H<<(uint(bl)%32)))=uint16(G)
I=H+bl
goto B
C:ak=1
cu=G+ak
*_u16(a,uint32(b+256+I<<(uint(ak)%32)))=uint16(cu)
J=I+ak
goto D
w:cw= *_i32(a,uint32(l0)+44)
L=2
an=cw<<(uint(L)%32)
cx= *_i32(a,uint32(an)+uint32(_consts[176]))
ao= *_i32(a,uint32(cx<<(uint(L)%32))+uint32(_consts[174]))
bn=8
bo=ao<<(uint(bn)%32)
ap=7
aq=ao<<(uint(ap)%32)
cy= *_i32(a,uint32(an)+uint32(_consts[175]))
ar= *_i32(a,uint32(cy<<(uint(L)%32))+uint32(_consts[174]))
bp=ar<<(uint(ap)%32)
as=ar<<6
t=bp*as
cz= *_i32(a,uint32(an)+uint32(_consts[173]))
at= *_i32(a,uint32(cz<<(uint(L)%32))+uint32(_consts[174]))
bq=at<<(uint(bn)%32)
au=at<<(uint(ap)%32)
br=bq*au
av= *_i32(a,uint32(l0)+136)
cA= *_i32(a,uint32(av)+8)
cB= *_i32(a,uint32(av)+4)
cC= *_i32(a,uint32(av))
aw=0
E:bs=1
f=int32(*_i16(a,uint32(b+256+aw<<(uint(bs)%32))))
ax=f<<(uint(bs)%32)
cD=int32(*_i16(a,uint32(cB+ax)))
ay=(o-cD)*ar
cE=int32(*_i16(a,uint32(ax+cC)))
az=(p-cE)*ao
cF=int32(*_i16(a,uint32(ax+cA)))
aA=(n-cF)*at
j=aA*bq+au*au
k=j+br
l=k+br
bt=ay*bp+as*as
bu=bt+t
bv=bu+t
bw=bv+t
bx=bw+t
by=bx+t
aB=b+8448
aD=0
aE=ay*ay+az*az+aA*aA
aG=az*bo+aq*aq
d=aB
aC=aD
u=aE
aF=aG
F:g=b+aC
cG= *_i32(a,uint32(d))
if u<cG{goto G
}
H:aH=j+u
bz=d+4
cH= *_i32(a,uint32(bz))
if aH<cH{goto I
}
J:aI=aH+k
bA=d+8
cI= *_i32(a,uint32(bA))
if aI<cI{goto K
}
L:bB=aI+l
bC=d+12
cJ= *_i32(a,uint32(bC))
if bB<cJ{goto M
}
N:N=u+bt
bD=d+16
cK= *_i32(a,uint32(bD))
if N<cK{goto O
}
P:aJ=N+j
bE=d+20
cL= *_i32(a,uint32(bE))
if aJ<cL{goto Q
}
R:aK=aJ+k
bF=d+24
cM= *_i32(a,uint32(bF))
if aK<cM{goto S
}
T:bG=aK+l
bH=d+28
cN= *_i32(a,uint32(bH))
if bG<cN{goto U
}
V:O=N+bu
bI=d+32
cO= *_i32(a,uint32(bI))
if O<cO{goto W
}
X:aL=O+j
bJ=d+36
cP= *_i32(a,uint32(bJ))
if aL<cP{goto Y
}
Z:aM=aL+k
bK=d+40
cQ= *_i32(a,uint32(bK))
if aM<cQ{goto aa
}
ab:bL=aM+l
bM=d+44
cR= *_i32(a,uint32(bM))
if bL<cR{goto ac
}
ad:P=O+bv
bN=d+48
cS= *_i32(a,uint32(bN))
if P<cS{goto ae
}
af:aN=P+j
bO=d+52
cT= *_i32(a,uint32(bO))
if aN<cT{goto ag
}
ah:aO=aN+k
bP=d+56
cU= *_i32(a,uint32(bP))
if aO<cU{goto ai
}
aj:bQ=aO+l
bR=d+60
cV= *_i32(a,uint32(bR))
if bQ<cV{goto ak
}
al:Q=P+bw
bS=d- -64
cW= *_i32(a,uint32(bS))
if Q<cW{goto am
}
an:aP=Q+j
bT=d+68
cX= *_i32(a,uint32(bT))
if aP<cX{goto ao
}
ap:aQ=aP+k
bU=d+72
cY= *_i32(a,uint32(bU))
if aQ<cY{goto aq
}
ar:bV=aQ+l
bW=d+76
cZ= *_i32(a,uint32(bW))
if bV<cZ{goto as
}
at:R=Q+bx
bX=d+80
c0= *_i32(a,uint32(bX))
if R<c0{goto au
}
av:aR=R+j
bY=d+84
c1= *_i32(a,uint32(bY))
if aR<c1{goto aw
}
ax:aS=aR+k
bZ=d+88
c2= *_i32(a,uint32(bZ))
if aS<c2{goto ay
}
az:b0=aS+l
b1=d+92
c3= *_i32(a,uint32(b1))
if b0<c3{goto aA
}
aB:S=R+by
b2=d+96
c4= *_i32(a,uint32(b2))
if S<c4{goto aC
}
aD:aT=S+j
b3=d+100
c5= *_i32(a,uint32(b3))
if aT<c5{goto aE
}
aF:aU=aT+k
b4=d+104
c6= *_i32(a,uint32(b4))
if aU<c6{goto aG
}
aH:b5=aU+l
b6=d+108
c7= *_i32(a,uint32(b6))
if b5<c7{goto aI
}
aJ:aV=S+(by+t)
b7=d+112
c8= *_i32(a,uint32(b7))
if aV<c8{goto aK
}
aL:aW=aV+j
b8=d+116
c9= *_i32(a,uint32(b8))
if aW<c9{goto aM
}
aN:aX=aW+k
b9=d+120
da= *_i32(a,uint32(b9))
if aX<da{goto aO
}
aP:ca=aX+l
cb=d+124
db= *_i32(a,uint32(cb))
if ca<db{goto aQ
}
aR:cc=aC- -64
if cc!=256{aB=d+128
aD=cc
aE=u+aF
aG=aF+bo*aq
d=aB
aC=aD
u=aE
aF=aG
goto F
}
cd=aw+1
if cd!=C{aw=cd
goto E
}
goto x
G: *_u16(a,uint32(g))=uint16(f)
*_i32(a,uint32(d))=u
goto H
I: *_i32(a,uint32(bz))=aH
*_u16(a,uint32(g+2))=uint16(f)
goto J
K: *_i32(a,uint32(bA))=aI
*_u16(a,uint32(g+4))=uint16(f)
goto L
M: *_i32(a,uint32(bC))=bB
*_u16(a,uint32(g+6))=uint16(f)
goto N
O: *_i32(a,uint32(bD))=N
*_u16(a,uint32(g+8))=uint16(f)
goto P
Q: *_i32(a,uint32(bE))=aJ
*_u16(a,uint32(g+10))=uint16(f)
goto R
S: *_i32(a,uint32(bF))=aK
*_u16(a,uint32(g+12))=uint16(f)
goto T
U: *_i32(a,uint32(bH))=bG
*_u16(a,uint32(g+14))=uint16(f)
goto V
W: *_i32(a,uint32(bI))=O
*_u16(a,uint32(g+16))=uint16(f)
goto X
Y: *_i32(a,uint32(bJ))=aL
*_u16(a,uint32(g+18))=uint16(f)
goto Z
aa: *_i32(a,uint32(bK))=aM
*_u16(a,uint32(g+20))=uint16(f)
goto ab
ac: *_i32(a,uint32(bM))=bL
*_u16(a,uint32(g+22))=uint16(f)
goto ad
ae: *_i32(a,uint32(bN))=P
*_u16(a,uint32(g+24))=uint16(f)
goto af
ag: *_i32(a,uint32(bO))=aN
*_u16(a,uint32(g+26))=uint16(f)
goto ah
ai: *_i32(a,uint32(bP))=aO
*_u16(a,uint32(g+28))=uint16(f)
goto aj
ak: *_i32(a,uint32(bR))=bQ
*_u16(a,uint32(g+30))=uint16(f)
goto al
am: *_i32(a,uint32(bS))=Q
*_u16(a,uint32(g+32))=uint16(f)
goto an
ao: *_i32(a,uint32(bT))=aP
*_u16(a,uint32(g+34))=uint16(f)
goto ap
aq: *_i32(a,uint32(bU))=aQ
*_u16(a,uint32(g+36))=uint16(f)
goto ar
as: *_i32(a,uint32(bW))=bV
*_u16(a,uint32(g+38))=uint16(f)
goto at
au: *_i32(a,uint32(bX))=R
*_u16(a,uint32(g+40))=uint16(f)
goto av
aw: *_i32(a,uint32(bY))=aR
*_u16(a,uint32(g+42))=uint16(f)
goto ax
ay: *_i32(a,uint32(bZ))=aS
*_u16(a,uint32(g+44))=uint16(f)
goto az
aA: *_i32(a,uint32(b1))=b0
*_u16(a,uint32(g+46))=uint16(f)
goto aB
aC: *_i32(a,uint32(b2))=S
*_u16(a,uint32(g+48))=uint16(f)
goto aD
aE: *_i32(a,uint32(b3))=aT
*_u16(a,uint32(g+50))=uint16(f)
goto aF
aG: *_i32(a,uint32(b4))=aU
*_u16(a,uint32(g+52))=uint16(f)
goto aH
aI: *_i32(a,uint32(b6))=b5
*_u16(a,uint32(g+54))=uint16(f)
goto aJ
aK: *_i32(a,uint32(b7))=aV
*_u16(a,uint32(g+56))=uint16(f)
goto aL
aM: *_i32(a,uint32(b8))=aW
*_u16(a,uint32(g+58))=uint16(f)
goto aN
aO: *_i32(a,uint32(b9))=aX
*_u16(a,uint32(g+60))=uint16(f)
goto aP
aQ: *_i32(a,uint32(cb))=ca
*_u16(a,uint32(g+62))=uint16(f)
goto aR
}
func Fn30946(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var y,fn,c,cr,af,f,b,aA,g,k,cs,aB,aC,aD,fo,aE int32
var ct,fp,cu,fq,cv,fr,aF,cw,cx,fs,cy,cz,ft,fu,cA,fv int32
var fw,cB,cC,bh,cD,fx,aG,bi,fy,fz,cE,fA,ag,fB,cF,cG int32
var cH,cI,fC,fD,H,fE,fF,fG,cJ,cK,fH,aH,cL,cM,cN,cO int32
var bj,cP,bk,cQ,cR,fI,I,ah,bl,cS,cT,fJ,fK,i,ai,J int32
var bm,bn,K,cU,cV,fL,aI,aJ,aK,fM,aj,fN,fO,fP,aL,cW int32
var cX,fQ,cY,fR,cZ,fS,bo,c0,c1,fT,fU,fV,bp,c2,bq,br int32
var c3,bs,c4,aM,bt,c5,c6,c7,c8,fW,c9,da,fX,aN,fY,p int32
var d,q,j,fZ,ak,L,db,N,aO,aP,z,dc,f0,bu,al,f1 int32
var dd,aQ,f2,bv,bw,bx,aR,aS,f3,de,df,r,dg,dh,di,f4 int32
var f5,f6,f7,f8,A,f9,ga,gb,dj,gc,B,dk,dl,by,O,gd int32
var dm,aT,aU,dn,do,am,aV,dp,dq,bz,bA,bB,dr,bC,ds,dt int32
var du,dv,ge,dw,C,s,bD,gf,dx,dy,dz,aW,aX,dA,dB,an int32
var aY,dC,dD,bE,bF,bG,dE,bH,dF,dG,bI,aZ,a0,dH,dI,ao int32
var a1,dJ,dK,bJ,bK,bL,dL,bM,dM,dN,ap,dO,gg,P,Q,dP int32
var t,R,gh,h,dQ,gi,bN,bO,gj,gk,S,dR,gl,T,a2,gm int32
var a3,aq,gn,bP,dS,dT,dU,gp,gq,dV,a4,ar,as,bQ,at,gr int32
var au,gs,bR,bS,bT,dW,bU,a5,a6,a7,a8,bV,dX,dY,dZ,d0 int32
var bW,a9,d1,gt,d2,d3,bX,bY,bZ,d4,b0,gu,ba,gv,gw,d5 int32
var d6,d7,gx,e,b1,gy,o,d8,d9,bb,b2,b3,l,gz,n,gA int32
var ea,eb,ec,av,bc,bd,gB,U,b4,aw,b5,ed,ee,ef,be,eg int32
var eh,ei,V,W,bf,gC,gD,b6,ej,D,gE,ek,gF,el,gG,em int32
var gH,en,eo,ep,gI,eq,gJ,b7,er,E,gK,es,et,gL,eu,gM int32
var ev,gN,ew,X,b8,ex,gO,b9,ca,cb,cc,ey,ez,gP,eA,gQ int32
var eB,gR,gS,gT,eC,gU,eD,eE,eF,Y,eG,gV,eH,gW,eI,eJ int32
var gX,cd,gY,eK,gZ,eL,eM,eN,ce,cf,eO,F,ax,Z,cg,ch int32
var aa,ay,ci,cj,ck,eP,cl,eQ,eR,cm,eS,eT,eU,eV,bg,az int32
var cn,g0,g1,eW,eX,co,eY,g2,eZ,g3,cp,g4,g5,e0,e1,e2 int32
var g6,g7,e3,cq,e4,g8,g9,ha,hb,e5,e6,e7,hc,e8,hd,he int32
var hf,u,v,ab,w,ac,hg,G,x,hh,hi,ad,ae int32
var hj,hk,hl,hm,hn,e9,ho,fa,fb,fc,fd,hp,fe,ff,hq,hr int64
var fg,fh,fi,fj,fk,fl,fm,hs,ht,hu,hv int64
y=0
fn=m.G0
c=fn-16
m.G0=c
*_i32(a,uint32(c)+12)=y
cr= *_i32(a,uint32(l0)+20)
af= *_i32(a,uint32(l0))
f= *_i32(a,uint32(af)+784)
b= *_i32(a,uint32(af)+104)
aA= *_i32(a,uint32(b)+28)
g=int32(*_u16(a,uint32(l1)+2))
*_i32(a,uint32(c)+4)=y
k=g+4
cs= *_i32(a,uint32(l1)+4)
aB=y
s:aC=l2+aB
aD=aB+cs
fo= *_i32(a,uint32(aD))
aE=6
*_i32(a,uint32(aC))=fo<<(uint(aE)%32)
ct=4
fp= *_i32(a,uint32(aD+ct))
*_i32(a,uint32(aC+ct))=fp<<(uint(aE)%32)
cu=8
fq= *_i32(a,uint32(aD+cu))
*_i32(a,uint32(aC+cu))=fq<<(uint(aE)%32)
cv=12
fr= *_i32(a,uint32(aD+cv))
*_i32(a,uint32(aC+cv))=fr<<(uint(aE)%32)
aF=aB+16
if k<<3&1048560!=aF{aB=aF
goto s
}
if g&1!=0{goto t
}
u:fu=int32(*_u8(a,uint32(af)+781))
if fu==0{G=b
x=c
goto b
}
if f==0{goto v
}
cA=0
fv= *_i32(a,uint32(f)+72)
if uint32(fv)<=uint32(cr){ad=cA
ae=c
goto d
}
fw= *_i32(a,uint32(f)+80)
cB=fw+cr<<2
cC= *_i32(a,uint32(cB+4))
bh= *_i32(a,uint32(cB))
if cC==bh{ad=cA
ae=c
goto d
}
cD=Fn30803(m,b,bh)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
if cD!=0{ad=cD
ae=c
goto d
}
aG=cC-bh
bi=Fn30819(m,b,aG)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
*_i32(a,uint32(c)+12)=bi
if bi!=0{ad=bi
ae=c
goto d
}
fz=int32(*_u8(a,uint32(f)+76))
if fz!=0{goto w
}
cE=4
x:if uint32(aG)<uint32(cE){goto y
}
fA= *_i32(a,uint32(b))
ag= *_i32(a,uint32(b)+32)
fB= *_i32(a,uint32(b)+36)
if uint32(ag+1)<uint32(fB){goto z
}
cH=0
cI=ag
A: *_i32(a,uint32(b)+32)=cI
fC=int32(*_u8(a,uint32(f)+76))
if fC!=0{goto B
}
fH= *_i32(a,uint32(b)+36)
aH= *_i32(a,uint32(b)+32)
if uint32(aH+1)<uint32(fH){goto C
}
cN=0
cO=aH
D: *_i32(a,uint32(b)+32)=cO
bj=cN&65535
E:if uint32(bj)<=uint32(aG){goto F
}
G: *_i32(a,uint32(c)+12)=8
G=b
x=c
b:Fn30821(m,G)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
hi= *_i32(a,uint32(x)+12)
ad=hi
ae=x
d:m.G0=ae+16
return ad
t:cw=l2+aF
cx=aF+cs
fs= *_i32(a,uint32(cx))
cy=6
*_i32(a,uint32(cw))=fs<<(uint(cy)%32)
cz=4
ft= *_i32(a,uint32(cx+cz))
*_i32(a,uint32(cw+cz))=ft<<(uint(cy)%32)
goto u
v:ad=6
ae=c
goto d
a:return 0
w:cE=5
goto x
y: *_i32(a,uint32(c)+12)=8
G=b
x=c
goto b
z:cF=int32(*_u16(a,uint32(ag)))
cG=8
cH=cF<<(uint(cG)%32)|int32(uint32(cF)>>(uint(cG)%32))
cI=ag+2
goto A
H:cR= *_i32(a,uint32(f)+88)
fI= *_i32(a,uint32(f))
I=fI*12
ah=k<<2
bl=I+(ah+(g+7)&131068+k<<5)
cS= *_i32(a,uint32(f)+92)
if uint32(cS)<uint32(bl){goto I
}
i=cR
J:ai=I+i
J=k<<3
if J!=0{goto K
}
L:bm=bj+(ag-fA)
bn=J+ai
K=bn+J
cU=K+ah
cV= *_i32(a,uint32(l1)+4)
fL= *_i32(a,uint32(f))
aI=0
M:aJ=aI+(i+(g*20+I))
aK=aI+cV
fM= *_i32(a,uint32(aK))
aj=16
*_i32(a,uint32(aJ+80))=fM<<(uint(aj)%32)
fN= *_i32(a,uint32(aK+4))
*_i32(a,uint32(aJ+84))=fN<<(uint(aj)%32)
fO= *_i32(a,uint32(aK+8))
*_i32(a,uint32(aJ+88))=fO<<(uint(aj)%32)
fP= *_i32(a,uint32(aK+12))
*_i32(a,uint32(aJ+92))=fP<<(uint(aj)%32)
aL=aI+aj
if k<<3&1048560!=aL{aI=aL
goto M
}
if g&1!=0{goto N
}
O:cZ= *_i32(a,uint32(b)+32)
if 0<=cP{goto P
}
bo= *_i32(a,uint32(b))
c0= *_i32(a,uint32(b)+36)
if uint32(bm)<uint32(c0-bo){goto Q
}
c1=c0
R: *_i32(a,uint32(b)+32)=c1
fT=Fn30927(m,b,c+4,K,k)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
fV= *_i32(a,uint32(b)+32)
bp= *_i32(a,uint32(b))
c2=cZ-bo
bq= *_i32(a,uint32(b)+36)
if uint32(c2)<uint32(bq-bp){goto S
}
br=bq
T: *_i32(a,uint32(b)+32)=br
c3=bq
bs=br
c4=fV-bp
aM=fT
U:if uint32(cQ)<=uint32(c3-bs){goto V
}
*_i32(a,uint32(c)+12)=8
u=b
v=c
ab=aA
w=aM
ac=K
e:if w== -1{G=u
x=v
goto b
}
if w==ac{G=u
x=v
goto b
}
Fn30730(m,ab,w)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
G=u
x=v
goto b
B:fD= *_i32(a,uint32(b)+36)
H= *_i32(a,uint32(b)+32)
if uint32(H+2)<uint32(fD){goto W
}
cJ=y
cK=H
X: *_i32(a,uint32(b)+32)=cK
bj=cJ
goto E
W:fE=int32(*_u8(a,uint32(H)+2))
fF=int32(*_u8(a,uint32(H)+1))
fG=int32(*_u8(a,uint32(H)))
cJ=fE|(fF<<8|fG<<16)
cK=H+3
goto X
C:cL=int32(*_u16(a,uint32(aH)))
cM=8
cN=cL<<(uint(cM)%32)|int32(uint32(cL)>>(uint(cM)%32))
cO=aH+2
goto D
F:cP=base.I32_extend16_s(cH&65535)
bk=cP&4095
cQ=bk<<2
if uint32(cQ)<=uint32(aG){goto H
}
goto G
I:cT=Fn30786(m,aA,1,cS,bl,cR,c+12)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
*_i32(a,uint32(f)+88)=cT
fK= *_i32(a,uint32(c)+12)
if fK!=0{G=b
x=c
goto b
}
*_i32(a,uint32(f)+92)=bl
i=cT
goto J
K:base.MemoryFill(m,ai,int32(0),J)
goto L
N:cW=i+(g*20+I)+aL
cX=aL+cV
fQ= *_i32(a,uint32(cX))
cY=16
*_i32(a,uint32(cW+80))=fQ<<(uint(cY)%32)
fR= *_i32(a,uint32(cX+4))
*_i32(a,uint32(cW+84))=fR<<(uint(cY)%32)
goto O
P:fS= *_i32(a,uint32(b)+36)
c3=fS
bs=cZ
c4=bm
aM=y
goto U
Q:c1=bo+bm
goto R
S:br=bp+c2
goto T
Y: *_i32(a,uint32(j)+12)=8
u=d
v=j
ab=z
w=al
ac=aQ
goto e
Z: *_i32(a,uint32(j)+12)=8
u=d
v=j
ab=z
w=al
ac=aQ
goto e
V:bt=k<<2
if bk!=0{goto aa
}
F=l0
ax=l1
Z=l2
cg=b
ch=c
aa=g
ay=ai
ci=aA
cj=af
ck=aM
eP=ah
cl=K
eQ=bt
ab:eR=ay+eQ
cm= *_i32(a,uint32(cj)+788)
eS=cm&2
if eS!=0{goto ac
}
ad:if cm&16!=0{goto ae
}
af:eV= *_i32(a,uint32(ax)+4)
bg=0
az=ay
ag:cn=Z+bg
g0= *_i32(a,uint32(cn))
g1= *_i32(a,uint32(az))
eW=512
eX=10
*_i32(a,uint32(cn))=g0+(g1+eW)>>(uint(eX)%32)
co=4
eY=cn+co
g2= *_i32(a,uint32(eY))
eZ=az+eP
g3= *_i32(a,uint32(eZ))
*_i32(a,uint32(eY))=g2+(g3+eW)>>(uint(eX)%32)
cp=bg+eV
g4= *_i32(a,uint32(cp))
g5= *_i32(a,uint32(az))
e0=32768
e1=16
*_i32(a,uint32(cp))=g4+(g5+e0)>>(uint(e1)%32)
e2=cp+co
g6= *_i32(a,uint32(e2))
g7= *_i32(a,uint32(eZ))
*_i32(a,uint32(e2))=g6+(g7+e0)>>(uint(e1)%32)
e3=bg+8
if aa<<3+32!=e3{bg=e3
az=az+co
goto ag
}
if eS!=0{goto ah
}
cq=aa<<3
hs= *_i64(a,uint32(eV+cq))
*_i64(a,uint32(F)+68)=hs
e4=cq+8
g8= *_i32(a,uint32(ax)+4)
ht= *_i64(a,uint32(e4+g8))
*_i64(a,uint32(F)+76)=ht
g9= *_i32(a,uint32(Z+e4))
ha= *_i32(a,uint32(Z+cq))
*_i32(a,uint32(F)+60)=(g9-ha+32)>>6
hb= *_i32(a,uint32(cj)+788)
e5=hb
ai:if e5&16!=0{u=cg
v=ch
ab=ci
w=ck
ac=cl
goto e
}
e6=aa<<3
e7=e6+16
hc= *_i32(a,uint32(ax)+4)
hu= *_i64(a,uint32(e7+hc))
*_i64(a,uint32(F)+160)=hu
e8=e6+24
hd= *_i32(a,uint32(ax)+4)
hv= *_i64(a,uint32(e8+hd))
*_i64(a,uint32(F)+168)=hv
he= *_i32(a,uint32(Z+e8)+4)
hf= *_i32(a,uint32(Z+e7)+4)
*_i32(a,uint32(F)+156)=(he-hf+32)>>6
u=cg
v=ch
ab=ci
w=ck
ac=cl
goto e
aa:c5=2
c6=fL<<(uint(c5)%32)
c7=i+c6
c8=J+cU
fW= *_i32(a,uint32(f)+68)
c9=g<<(uint(c5)%32)
da=g*36
fX=l0
aN=l1
fY=l2
p=I
d=b
q=f
j=c
fZ=g
ak=i
L=k
db=ai
N=bs
aO=c4
aP=y
z=aA
dc=i+g*28
f0=af
bu=bk
al=aM
f1=ah
dd=bn
aQ=K
f2=k&131068
bv=c7
bw=c7+c6
bx=c8+J
aR=y
aS=cU
f3=bt
de=K+k<<1
df=bn+bt
r=c8
dg=fW
dh=g&3
di=i+g*20
f4=i+ah
f5=ai+c9
f6=c9+16
f7=i+da
f8=da+I+i+148
aj:A=N+4
f9=int32(*_u8(a,uint32(N)))
ga=int32(*_u8(a,uint32(N)+1))
gb=int32(*_u8(a,uint32(N)+2))
dj=gb<<8
gc=int32(*_u8(a,uint32(N)+3))
B=dj|gc
dk=B&57343
dl= *_i32(a,uint32(q)+60)
if uint32(dk)<uint32(dl){goto ak
}
al:if base.I32_extend16_s(dj)<0{goto am
}
dv=B&4095
if uint32(dl)<=uint32(dv){goto Y
}
ge= *_i32(a,uint32(q)+64)
dw= *_i32(a,uint32(q))
C=A
s=dw
bD=ge+dw*dv<<2
l:if B&16384==0{ap=C
goto g
}
gf= *_i32(a,uint32(d)+36)
if uint32((aR^-1+bu+s)<<2)<=uint32(gf-C){goto an
}
*_i32(a,uint32(j)+12)=8
u=d
v=j
ab=z
w=al
ac=aQ
goto e
ao:F=fX
ax=aN
Z=fY
cg=d
ch=j
aa=fZ
ay=db
ci=z
cj=f0
ck=al
eP=f1
cl=aQ
eQ=f3
goto ab
j:eO=aR+1
if eO!=bu{N=ce
aO=f9<<8|ga+aO
aP=cf
aR=eO
goto aj
}
goto ao
k:if aq==0{ce=a3
cf=aP
goto j
}
gn= *_i32(a,uint32(d)+32)
bP= *_i32(a,uint32(d))
dS= *_i32(a,uint32(d)+36)
if uint32(aO)<uint32(dS-bP){goto ap
}
dT=dS
aq: *_i32(a,uint32(d)+32)=dT
if B&8192!=0{goto ar
}
dV= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+8)=dV
a4=al
ar=dV
as=aP
as:if ar!=0{goto at
}
bQ=L
au:at=Fn30929(m,d,bQ,dd,L)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
au=Fn30929(m,d,bQ,df,L)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
if a4==0{goto h
}
if au==0{goto h
}
if at==0{goto h
}
if a4!= -1{goto av
}
ff=base.I64_extend_i32_s(aq)
Y=0
aw:hq=int64(*_i32(a,uint32(Y+au)))
eG=Y+db
gV= *_i32(a,uint32(eG))
hr=int64(*_i32(a,uint32(Y+at)))
fg=hr*ff
fh=63
fi=32768
fj=16
*_i32(a,uint32(eG))=gV+base.I32_wrap_i64(int64(uint64(fg+fg>>(uint(fh)%64)+fi)>>(uint(fj)%64)))
eH=Y+f5+16
gW= *_i32(a,uint32(eH))
fk=hq*ff
*_i32(a,uint32(eH))=gW+base.I32_wrap_i64(int64(uint64(fk+fk>>(uint(fh)%64)+fi)>>(uint(fj)%64)))
eI=Y+4
if f6!=eI{Y=eI
goto aw
}
h:eJ= -1
if as==eJ{cd=eJ
goto m
}
if as==de{cd=as
goto m
}
Fn30730(m,z,as)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
cd=0
m:if at!=dd{goto ax
}
ay:eK=gn-bP
if au!=df{goto az
}
aA:eL= *_i32(a,uint32(d))
eM= *_i32(a,uint32(d)+36)
if uint32(eK)<uint32(eM-eL){goto aB
}
eN=eM
aC: *_i32(a,uint32(d)+32)=eN
ce=a3
cf=cd
goto j
ak:by= *_i32(a,uint32(dg+B&4095<<2))
if by==0{goto aD
}
if by!= -131072{a3=A
aq=by
goto k
}
goto al
aD:ce=A
cf=aP
goto j
am:O= *_i32(a,uint32(q))
gd= *_i32(a,uint32(d)+36)
if uint32(gd-A)<uint32(O<<1+(aR^-1+bu)<<2){goto Z
}
if O==0{goto aE
}
dm=0
if O!=1{goto aF
}
bB=A
dr=dm
aG:bC=2
ds=int32(*_u16(a,uint32(bB)))
dt=8
*_i32(a,uint32(ak+dr<<(uint(bC)%32)))=base.I32_extend16_s(ds<<(uint(dt)%32)|int32(uint32(ds)>>(uint(dt)%32)))<<(uint(bC)%32)
du=bB+bC
aH:C=du
s=O
bD=ak
goto l
aE:C=A
s=0
bD=ak
goto l
aF:aT=A
aU=ak
dn=dm
aI:do=int32(*_u16(a,uint32(aT)))
am=8
aV=2
*_i32(a,uint32(aU))=base.I32_extend16_s(do<<(uint(am)%32)|int32(uint32(do)>>(uint(am)%32)))<<(uint(aV)%32)
dp=4
dq=int32(*_u16(a,uint32(aT+aV)))
*_i32(a,uint32(aU+dp))=base.I32_extend16_s(dq<<(uint(am)%32)|int32(uint32(dq)>>(uint(am)%32)))<<(uint(aV)%32)
bz=aT+dp
bA=dn+aV
if O&-2!=bA{aT=bz
aU=aU+am
dn=bA
goto aI
}
if O&1==0{du=bz
goto aH
}
bB=bz
dr=bA
goto aG
g:dO=0
gg= *_i32(a,uint32(q))
if gg==dO{goto aJ
}
P=0
Q=65536
dP=dO
aK:t= *_i32(a,uint32(P+bD))
if t==0{S=Q
goto i
}
R=0
gh= *_i32(a,uint32(q)+8)
h= *_i32(a,uint32(gh+P))
if h==R{T=R
goto f
}
if h==t{S=Q
goto i
}
if B&16384==0{goto aL
}
bN= *_i32(a,uint32(P+bv))
if h<=bN{T=R
goto f
}
bO= *_i32(a,uint32(P+bw))
if bO<=h{T=R
goto f
}
if h<t{goto aM
}
gk=Fn30762(m,Q,bO-h,bO-t)
a=m.M
S=gk
i:dR=dP+1
gl= *_i32(a,uint32(q))
if uint32(dR)<uint32(gl){P=P+4
Q=S
dP=dR
goto aK
}
T=S
f:a2=T
aN:gm= *_i32(a,uint32(q)+60)
if uint32(gm)<=uint32(dk){a3=ap
aq=a2
goto k
}
*_i32(a,uint32(dg+B&4095<<2))=a2
a3=ap
aq=a2
goto k
n:if dz==0{goto aO
}
aZ=bI
a0=bw
dH=0
aP:dI=int32(*_u16(a,uint32(aZ)))
ao=8
a1=2
*_i32(a,uint32(a0))=base.I32_extend16_s(dI<<(uint(ao)%32)|int32(uint32(dI)>>(uint(ao)%32)))<<(uint(a1)%32)
dJ=4
dK=int32(*_u16(a,uint32(aZ+a1)))
*_i32(a,uint32(a0+dJ))=base.I32_extend16_s(dK<<(uint(ao)%32)|int32(uint32(dK)>>(uint(ao)%32)))<<(uint(a1)%32)
bJ=aZ+dJ
bK=dH+a1
if s&-2!=bK{aZ=bJ
a0=a0+ao
dH=bK
goto aP
}
if dy==0{ap=bJ
goto g
}
bL=bJ
dL=bK
aQ:bM=2
dM=int32(*_u16(a,uint32(bL)))
dN=8
*_i32(a,uint32(bw+dL<<(uint(bM)%32)))=base.I32_extend16_s(dM<<(uint(dN)%32)|int32(uint32(dM)>>(uint(dN)%32)))<<(uint(bM)%32)
ap=bL+bM
goto g
o:bH=2
dF=int32(*_u16(a,uint32(bG)))
dG=8
*_i32(a,uint32(bv+dE<<(uint(bH)%32)))=base.I32_extend16_s(dF<<(uint(dG)%32)|int32(uint32(dF)>>(uint(dG)%32)))<<(uint(bH)%32)
bI=bG+bH
goto n
aR:aW=C
aX=bv
dA=0
aS:dB=int32(*_u16(a,uint32(aW)))
an=8
aY=2
*_i32(a,uint32(aX))=base.I32_extend16_s(dB<<(uint(an)%32)|int32(uint32(dB)>>(uint(an)%32)))<<(uint(aY)%32)
dC=4
dD=int32(*_u16(a,uint32(aW+aY)))
*_i32(a,uint32(aX+dC))=base.I32_extend16_s(dD<<(uint(an)%32)|int32(uint32(dD)>>(uint(an)%32)))<<(uint(aY)%32)
bE=aW+dC
bF=dA+aY
if s&-2!=bF{aW=bE
aX=aX+an
dA=bF
goto aS
}
if dy==0{bI=bE
goto n
}
bG=bE
dE=bF
goto o
an:if s==0{ap=C
goto g
}
dx=1
dy=s&dx
dz=s-dx
if dz!=0{goto aR
}
bG=C
dE=0
goto o
aO:bL=bI
dL=0
goto aQ
aJ:a2=65536
goto aN
aL:dQ=0
if base.B2i32(h<t)&base.B2i32(dQ<h)==dQ{goto aT
}
aU:gi=Fn30762(m,Q,h,t)
a=m.M
S=gi
goto i
aT:if h<=t{T=R
goto f
}
if 0<=h{T=R
goto f
}
goto aU
aM:gj=Fn30762(m,Q,h-bN,t-bN)
a=m.M
S=gj
goto i
ap:dT=bP+aO
goto aq
ar:dU=Fn30927(m,d,j+8,de,L)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
gq= *_i32(a,uint32(j)+8)
a4=dU
ar=gq
as=dU
goto as
at:bQ=ar
goto au
av:bR=di
bS=f7
bT=dc
dW=0
bU=f8
aV:a5=bS+p
a6=0
*_u8(a,uint32(a5+144))=uint8(a6)
a7=p+bT
a8=bR+p
hj= *_i64(a,uint32(a8+80))
*_i64(a,uint32(a7+112))=hj
*_u8(a,uint32(a5+145))=uint8(a6)
hk= *_i64(a,uint32(a8+88))
*_i64(a,uint32(a7+120))=hk
*_u8(a,uint32(a5+146))=uint8(a6)
hl= *_i64(a,uint32(a8+96))
*_i64(a,uint32(a7+128))=hl
*_u8(a,uint32(a5+147))=uint8(a6)
hm= *_i64(a,uint32(a8+104))
*_i64(a,uint32(a7+136))=hm
bV=4
dX=32
dY=bR+dX
dZ=bT+dX
d0=dW+bV
if f2!=d0{bR=dY
bS=bS+bV
bT=dZ
dW=d0
bU=bU+bV
goto aV
}
if dh!=0{goto aW
}
aX:if ar!=0{goto aY
}
aZ:d7=0
gx=int32(*_u16(a,uint32(aN)))
if gx!=0{goto a0
}
a1:b9=ak
ca=f4
cb=dc
cc=di
ey=L
a2:ez=cc+p
gP= *_i32(a,uint32(ez+84))
eA=cb+p
gQ= *_i32(a,uint32(eA+116))
eB=b9+p
gR= *_i32(a,uint32(eA+112))
gS= *_i32(a,uint32(eB))
gT= *_i32(a,uint32(ez+80))
*_i32(a,uint32(eB))=gR+gS-gT
eC=ca+p
gU= *_i32(a,uint32(eC))
*_i32(a,uint32(eC))=gQ+gU-gP
eD=4
eE=8
eF=ey-1
if eF!=0{b9=b9+eD
ca=ca+eD
cb=cb+eE
cc=cc+eE
ey=eF
goto a2
}
goto h
aW:bW=bU
a9=p
d1=dh
a3:gt=0
*_u8(a,uint32(bW))=uint8(gt)
hn= *_i64(a,uint32(a9+dY+80))
*_i64(a,uint32(a9+dZ+112))=hn
d2=1
d3=d1-d2
if d3!=0{bW=bW+d2
a9=a9+8
d1=d3
goto a3
}
goto aX
aY:e9=base.I64_extend_i32_s(aq)
bX=at
bY=au
bZ=a4
d4=ar
a4:b0=int32(*_u16(a,uint32(bZ)))
if uint32(b0)<uint32(L){goto a5
}
a6:d5=4
d6=d4-1
if d6!=0{bX=bX+d5
bY=bY+d5
bZ=bZ+2
d4=d6
goto a4
}
goto aZ
a5:gu=1
*_u8(a,uint32(b0+bx))=uint8(gu)
ba=r+b0<<3
gv= *_i32(a,uint32(ba))
ho=int64(*_i32(a,uint32(bX)))
fa=ho*e9
fb=63
fc=32768
fd=16
*_i32(a,uint32(ba))=gv+base.I32_wrap_i64(int64(uint64(fa+fa>>(uint(fb)%64)+fc)>>(uint(fd)%64)))
gw= *_i32(a,uint32(ba)+4)
hp=int64(*_i32(a,uint32(bY)))
fe=hp*e9
*_i32(a,uint32(ba)+4)=gw+base.I32_wrap_i64(int64(uint64(fe+fe>>(uint(fb)%64)+fc)>>(uint(fd)%64)))
goto a6
a0:e=d7
b1=d7
a7:gy= *_i32(a,uint32(aN)+12)
o=int32(*_u16(a,uint32(gy+b1<<1)))
if uint32(o)<uint32(e){b8=e
goto p
}
d8=1
d9=o-e
bb=e
b2=aS
b3=r
l=0
a8:gz=int32(*_u8(a,uint32(e+bx+l)))
if gz!=0{goto a9
}
ea=1
eb=8
ec=l+ea
if d9+d8!=ec{bb=bb+ea
b2=b2+eb
b3=b3+eb
l=ec
goto a8
}
b8=o+d8
p:ex=b1+1
gO=int32(*_u16(a,uint32(aN)))
if uint32(ex)<uint32(gO){e=b8
b1=ex
goto a7
}
goto a1
c:b8=X
goto p
ba:Fn30964(m,U+1,o,U,n,aS,r)
a=m.M
if n==0{X=b4
goto c
}
Fn30964(m,e,n-1,U,n,aS,r)
a=m.M
X=b4
goto c
q:b5=e<<3
ed=b2+b5
ee=4
ef= *_i32(a,uint32(ed+ee))
be=b5+b3
eg= *_i32(a,uint32(be+ee))
eh= *_i32(a,uint32(be))
ei= *_i32(a,uint32(ed))
if base.B2i32(eh==ei)&base.B2i32(ef==eg)!=0{X=aw
goto c
}
V=eh-ei
W=eg-ef
if uint32(n)<=uint32(e){goto r
}
if l&1!=0{goto bb
}
b6=e
bc:if l==1{goto r
}
ej=b6
D=r+b6<<3
bd:gE= *_i32(a,uint32(D))
*_i32(a,uint32(D))=gE+V
ek=D+4
gF= *_i32(a,uint32(ek))
*_i32(a,uint32(ek))=gF+W
el=D+8
gG= *_i32(a,uint32(el))
*_i32(a,uint32(el))=gG+V
em=D+12
gH= *_i32(a,uint32(em))
*_i32(a,uint32(em))=gH+W
en=ej+2
if bb!=en{ej=en
D=D+16
goto bd
}
r:if uint32(o)<=uint32(n){X=aw
goto c
}
eo=1
if(d9-l)&eo!=0{goto be
}
b7=n
bf:if e-o+l+eo==0{X=aw
goto c
}
er=o-b7
E=r+12+b7<<3
bg:gK= *_i32(a,uint32(E))
*_i32(a,uint32(E))=gK+W
es=4
et=E-es
gL= *_i32(a,uint32(et))
*_i32(a,uint32(et))=gL+V
eu=E+es
gM= *_i32(a,uint32(eu))
*_i32(a,uint32(eu))=gM+V
ev=E+8
gN= *_i32(a,uint32(ev))
*_i32(a,uint32(ev))=gN+W
ew=er-2
if ew!=0{er=ew
E=E+16
goto bg
}
X=aw
goto c
bh:av=bb
bc=n
bi:bd=av+1
gB=int32(*_u8(a,uint32(av+(bx+1))))
if gB!=0{goto bj
}
U=bc
bk:if uint32(bd)<uint32(o){av=bd
bc=U
goto bi
}
b4=av+2
if e-U+l!=0{goto ba
}
aw=b4
goto q
a9:n=e+l
gA=base.B2i32(uint32(o)<=uint32(n))
if gA==0{goto bh
}
aw=n+1
goto q
bj:Fn30964(m,bc+1,av,bc,bd,aS,r)
a=m.M
U=bd
goto bk
bb:bf=b5+r
gC= *_i32(a,uint32(bf))
*_i32(a,uint32(bf))=gC+V
gD= *_i32(a,uint32(bf)+4)
*_i32(a,uint32(bf)+4)=gD+W
b6=e+1
goto bc
be:ep=be+8
gI= *_i32(a,uint32(ep))
*_i32(a,uint32(ep))=gI+V
eq=be+12
gJ= *_i32(a,uint32(eq))
*_i32(a,uint32(eq))=gJ+W
b7=e+l+1
goto bf
ax:Fn30730(m,z,at)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
goto ay
az:Fn30730(m,z,au)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
goto aA
aB:eN=eL+eK
goto aC
ac:eT=aa<<2
fl=0
*_i64(a,uint32(eR+eT))=fl
*_i64(a,uint32(eT+ay))=fl
goto ad
ae:eU=aa<<2+8
fm=0
*_i64(a,uint32(eR+eU))=fm
*_i64(a,uint32(eU+ay))=fm
goto af
ah:e5=cm
goto ai
}
func Fn31606(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,fo,fp,j,s,fq,fr,bq,fs,l,x,ft,ai,fu,fv,fw int32
var br,bs,aj,bt,fx,fy,fz,fA,c,fB,fC,fD,bu,fE,bv,fF int32
var bw,fG,bx,fH,fI,by,fJ,bz,fK,R,ak,al,fL,am,fM,bA int32
var bB,fN,fO,fP,bC,bD,fQ,fR,fS,fT,bE,bF,fU,bG,bH,fV int32
var fW,fX,fY,bI,bJ,fZ,f0,f1,f2,bK,bL,f3,bM,bN,f4,an int32
var ao,ap,f5,bO,bP,f6,f7,aq,bQ,bR,f8,bS,bT,f9,bU,bV int32
var ga,bW,bX,gb,gc,ar,as,gd,ge,gf,bY,bZ,at,b0,gg,gh int32
var b1,E,b2,b3,gi,gj,au,av,b4,b5,b6,b7,b8,F,b9,ca int32
var gk,S,cb,cc,gl,f,gm,T,gn,b,gp,gq,cd,gr,ce,gs int32
var cf,gt,gu,gv,gw,cg,gx,gy,gz,ch,gA,ci,gB,U,aw,ax int32
var gC,ay,gD,cj,ck,V,az,aA,gE,aB,gF,cl,cm,gG,gH,gI int32
var cn,co,gJ,gK,gL,gM,gN,gO,gP,cp,cq,gQ,cr,cs,gR,ct int32
var cu,gS,cv,cw,gT,gU,gV,gW,cx,cy,gX,gY,gZ,g0,g1,g2 int32
var g3,cz,cA,g4,cB,cC,g5,cD,cE,g6,cF,cG,g7,aC,aD,aE int32
var g8,cH,cI,g9,ha,aF,cJ,cK,hb,cL,cM,hc,cN,cO,hd,cP int32
var cQ,he,cR,cS,hf,cT,cU,hg,hh,aG,aH,hi,hj,hk,cV,cW int32
var aI,cX,aJ,cY,hl,hm,hn,cZ,c0,aK,c1,c2,G,c3,c4,ho int32
var hp,aL,aM,c5,c6,c7,c8,c9,H,da,db,hq,W,dc,dd,hr int32
var e,hs,X,aN,aO,aP,de,ht,df,aQ,hu,hv,aR,hw,t,dg int32
var dh,y,di,dj,hx,Y,dk,hy,hz,hA,aS,aT,dl,dm,aU,dn int32
var do,hB,dp,dq,dr,ds,dt,hC,hD,du,dv,hE,aV,dw,hF,dx int32
var aW,aX,aY,dy,dz,dA,hG,dB,dC,aZ,hH,dD,a0,a1,dE,dF int32
var hI,dG,a2,hJ,dH,dI,Z,aa,hK,a3,hL,hM,z,hN,d,dJ int32
var dK,dL,hO,dM,dN,u,dO,k,o,hP,dP,hQ,a4,v,a5,h int32
var hR,a6,ab,hS,dQ,hT,a7,dR,hU,dS,hV,dT,hW,A,dU,dV int32
var dW,dX,a8,hX,hY,dY,hZ,i,dZ,d0,d1,h0,d2,d3,d4,d5 int32
var d6,d7,d8,h1,d9,a9,ba,h2,bb,h3,ea,eb,ec,ed,ee,h4 int32
var I,ef,eg,h5,h6,bc,bd,eh,ei,ej,ek,el,J,em,h7,en int32
var K,eo,h8,B,h9,ep,ia,eq,ib,ic,id,er,ie,be,es,ig int32
var ih,ii,p,et,ij,eu,ev,ew,ik,ex,ey,ez,eA,il,eB,im int32
var in,io,bf,ip,bg,eC,iq,eD,ir,ac,bh,bi,is,bj,it,eE int32
var eF,eG,iu,n,ad,eH,iv,eI,eJ,eK,eL,iw,ix,eM,iy,eN int32
var eO,bk,eP,bl,eQ,iz,iA,eR,iB,eS,iC,eT,eU,w,L,N int32
var q,O,ae,eV,iD,iE,bm,P,Q,eW,af,eX,bn,eY,eZ,iF int32
var iG,e0,iH,bo,e1,e2,e3,e4,iI,iJ,e5,iK,e6,e7,e8,iL int32
var e9,iM,fa,iN,fb,fc,fd,fe,iO,iP,ff,iQ,fg,fh,fi,iR int32
var iS,fj,iT,fk,iU,fl,iV,ag,g,iW,C,iX,bp,fm,iY,fn int32
var ah,iZ,i0,D int32
var i1,i2,i3,i4,i5,i6,i7,i8,i9,ja,jb,jc int64
r=0
fo=m.G0
fp=m.G4
if fo-fp<65536{goto T
}
j=m.G0
s=j+ -64
m.G0=s
fq= *_i32(a,uint32(l2)+8)
if fq==1{D= -3
goto e
}
fr= *_i32(a,uint32(l1)+8)
if fr==1{goto U
}
t= *_i32(a,uint32(l2))
if uint32(t)<2{goto V
}
if 2<=t{goto W
}
ds=0
X:dt=ds
Y:if dt==1{goto Z
}
du=0
dv= *_i32(a,uint32(l2))
if dv<2{aW=du
goto u
}
hE= *_i32(a,uint32(l2)+12)
aV=hE+4
dw=dv-1
aa:hF= *_i32(a,uint32(aV))
if hF!=268435455{aW=du
goto u
}
dx=dw-1
if dx!=0{aV=aV+4
dw=dx
goto aa
}
aW=1
u:if aW!=0{z=1
goto n
}
aX= *_i32(a,uint32(l2))
if uint32(aX)<2{Z=aX
goto o
}
aY=1
if aX<2{Z=aY
goto o
}
dy= *_i32(a,uint32(l2))
if dy==0{goto ab
}
dz=dy-1
dA=dz*28
hG= *_i32(a,uint32(l2)+12)
dB= *_i32(a,uint32(hG+dz<<2))
if dB!=0{goto ac
}
dC=dA
ad:aZ=dC
ae:if aZ<29{Z=aY
goto o
}
hH= *_i32(a,uint32(l2)+12)
dD=1
a0=dD
a1=dD
dE=aZ-28
af:dF=0
hI= *_i32(a,uint32(hH+a1<<2))
if hI&a0==dF{aa=dF
goto ag
}
dG=1
a2=a0<<(uint(dG)%32)
hJ=base.B2i32(268435455<uint32(a2))
if 268435455<uint32(a2){goto ah
}
dH=a2
ai:dI=dE-1
if dI!=0{a0=dH
a1=a1+hJ
dE=dI
goto af
}
Z=aY
o:aa=Z
ag:hK= *_i32(a,uint32(l2))
if 0<hK{goto aj
}
if aa!=1{goto v
}
z=2
n:hN=m.G0
d=hN-4128
m.G0=d
dJ= *_i32(a,uint32(l1))
if dJ==0{goto ak
}
dK=dJ-1
dL=dK*28
hO= *_i32(a,uint32(l1)+12)
dM= *_i32(a,uint32(hO+dK<<2))
if dM!=0{goto al
}
dN=dL
am:u=dN
an:if u<8{k=2
goto f
}
if uint32(u)<37{k=3
goto f
}
if uint32(u)<141{k=4
goto f
}
if uint32(u)<451{k=5
goto f
}
if uint32(u)<1304{k=6
goto f
}
if uint32(u)<3530{goto ao
}
dO=8
ap:k=dO
f:o=d+48
hP= *_i32(a,uint32(l2)+4)
dP=Fn31610(m,o,hP)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
if dP!=0{ah=dP
goto p
}
a4=1
v=a4<<(uint(k)%32)
a5=k-a4
h=a4<<(uint(a5)%32)
hR=base.B2i32(uint32(v)<=uint32(h))
if hR==0{goto aq
}
ar:if z==0{goto as
}
if z==1{goto at
}
ii=m.G0
p=ii-16
m.G0=p
et=Fn31608(m,p)
a=m.M
ij=m.ExcPending
if ij!=0{goto a
}
if et==0{goto au
}
bg=et
av:m.G0=p+16
if bg!=0{C=bg
goto g
}
eC=20295
aw:iq= *_i32(a,uint32(l2)+4)
eD=Fn31610(m,d+16,iq)
a=m.M
ir=m.ExcPending
if ir!=0{goto a
}
if eD!=0{C=eD
goto g
}
ac=d+16
bh=0
bi= *_i32(a,uint32(ac)+12)
*_i32(a,uint32(bi))=1
*_i32(a,uint32(ac)+8)=bh
is= *_i32(a,uint32(bi))
bj=base.B2i32(is!=bh)
*_i32(a,uint32(ac))=bj
it= *_i32(a,uint32(ac)+4)
eE=it-bj
if eE<=bh{goto w
}
eF=eE<<2
if eF==0{goto w
}
base.MemoryFill(m,bi+bj<<2,int32(0),eF)
w:eG=Fn31616(m,l0,l2,o)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
if eG!=0{g=eG
goto c
}
n=eC
ax:ad=d+32+h<<4
eH=Fn31601(m,o,ad)
a=m.M
iv=m.ExcPending
if iv!=0{goto a
}
if eH!=0{g=eH
goto c
}
eI=1
if a5<=eI{goto ay
}
eJ=a5
az:eK=eJ
aA:eL=Fn31622(m,ad,ad)
a=m.M
iw=m.ExcPending
if iw!=0{goto a
}
if eL!=0{g=eL
goto c
}
ix= *_i32(a,uint32(d)+12)
eM=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,ad,l2,ix)
a=m.M
iy=m.ExcPending
if iy!=0{goto a
}
if eM!=0{g=eM
goto c
}
eN=eK-1
if eN!=0{eK=eN
goto aA
}
eO=int32(int64(h)+int64(int32(1)))
if uint32(eO)<uint32(v){goto aB
}
aC:iC= *_i32(a,uint32(l1))
eT=1
eU=0
w=eU
L=eU
N=eT
q=iC-eT
O=r
ae=r
h:eV=N-1
if eV!=0{goto aD
}
if q== -1{goto aE
}
iD= *_i32(a,uint32(l1)+12)
iE= *_i32(a,uint32(iD+q<<2))
bm=iE
P=28
Q=q-1
aF:eW=1
af=bm<<(uint(eW)%32)
eX=0
bn=int32(uint32(bm)>>27)&eW
if w|bn==eX{w=eX
L=af
N=P
q=Q
goto h
}
if w!=1{goto x
}
if bn!=0{goto x
}
eY=d+16
eZ=Fn31622(m,eY,eY)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
if eZ!=0{g=eZ
goto c
}
iG= *_i32(a,uint32(d)+12)
e0=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,d+16,l2,iG)
a=m.M
iH=m.ExcPending
if iH!=0{goto a
}
if e0==0{w=1
L=af
N=P
q=Q
goto h
}
g=e0
c:Fn31597(m,d+16)
a=m.M
iW=m.ExcPending
if iW!=0{goto a
}
C=g
g:Fn31597(m,o)
a=m.M
iX=m.ExcPending
if iX!=0{goto a
}
if uint32(v)<=uint32(h){ah=C
goto p
}
bp=d+32+h<<4
fm=v-h
aG:Fn31597(m,bp)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
fn=fm-1
if fn!=0{bp=bp+16
fm=fn
goto aG
}
ah=C
p:m.G0=d+4128
D=ah
e:m.G0=s- -64
return D
T:base.Wasm_trap_unreachable()
for{}
U: *_i32(a,uint32(s)+20)=0
*_i32(a,uint32(s)+16)=j+ -32
bq=Fn31609(m,j+-16,j+-48)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
if bq!=0{D=bq
goto e
}
l=j+ -16
x= -3
ft= *_i32(a,uint32(l2)+8)
if ft==1{aN=x
goto q
}
ai=1
fu= *_i32(a,uint32(l2)+8)
if fu==ai{aj= -1
goto y
}
fv= *_i32(a,uint32(l2))
if 1<fv{goto aH
}
fw= *_i32(a,uint32(l2)+12)
br= *_i32(a,uint32(fw))
if uint32(ai)<uint32(br){aj=1
goto y
}
if uint32(br)<uint32(ai){goto aI
}
bs=0
aJ:aj=bs
y:bt=aj
aK:if bt!=1{aN=x
goto q
}
fx= *_i32(a,uint32(l2))
if fx<=0{goto z
}
fy= *_i32(a,uint32(l2)+12)
fz=int32(*_u8(a,uint32(fy)))
if fz&1==0{goto z
}
fA=m.G0
c=fA-160
m.G0=c
fB= *_i32(a,uint32(l2))
if fB==0{T=x
goto r
}
fC= *_i32(a,uint32(l2)+12)
fD=int32(*_u8(a,uint32(fC)))
if fD&1==0{T=x
goto r
}
*_i32(a,uint32(c+52))=0
*_i32(a,uint32(c+48))=c- -64
*_i32(a,uint32(c)+44)=c+80
*_i32(a,uint32(c)+40)=c+96
*_i32(a,uint32(c)+36)=c+112
*_i32(a,uint32(c)+32)=c+128
bu=Fn31609(m,c+144,c+32)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
if bu!=0{T=bu
goto r
}
bv=Fn31601(m,l2,c+144)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
if bv!=0{f=bv
goto d
}
bw=Fn31616(m,l0,l2,c+128)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
if bw!=0{f=bw
goto d
}
bx= -3
fH= *_i32(a,uint32(c)+144)
if fH==0{f=bx
goto d
}
fI= *_i32(a,uint32(c)+128)
if fI==0{f=bx
goto d
}
by=Fn31601(m,c+144,c+112)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
if by!=0{f=by
goto d
}
bz=Fn31601(m,c+128,c+96)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
if bz!=0{f=bz
goto d
}
R=c- -64
ak=0
al= *_i32(a,uint32(R)+12)
*_i32(a,uint32(al))=1
*_i32(a,uint32(R)+8)=ak
fL= *_i32(a,uint32(al))
am=base.B2i32(fL!=ak)
*_i32(a,uint32(R))=am
fM= *_i32(a,uint32(R)+4)
bA=fM-am
if bA<=ak{goto i
}
bB=bA<<2
if bB==0{goto i
}
base.MemoryFill(m,al+am<<2,int32(0),bB)
i:fN= *_i32(a,uint32(c)+112)
if fN!=0{goto aL
}
aM:bC=c+112
bD=Fn31635(m,bC,bC)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
if bD!=0{f=bD
goto d
}
fR= *_i32(a,uint32(c)+80)
if fR<=0{goto A
}
fS= *_i32(a,uint32(c)+92)
fT=int32(*_u8(a,uint32(fS)))
if fT&1==0{goto A
}
bE=c+80
bF=Fn31623(m,bE,c+144,bE)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
if bF!=0{f=bF
goto d
}
A:bG=c+80
bH=Fn31635(m,bG,bG)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
if bH==0{goto i
}
f=bH
d: *_i32(a,uint32(c+20))=0
*_i32(a,uint32(c+16))=c- -64
*_i32(a,uint32(c)+12)=c+80
*_i32(a,uint32(c)+8)=c+96
*_i32(a,uint32(c)+4)=c+112
*_i32(a,uint32(c))=c+128
Fn31605(m,c+144,c)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
T=f
r:m.G0=c+160
aO=T
aN:if aO!=0{aR=aO
goto B
}
aP=j+ -32
if aP!=l1{goto aO
}
aP:df=0
*_i32(a,uint32(aP)+8)=df
aQ=df
aQ:if aQ!=0{aR=aQ
goto B
}
hu=Fn31606(m,j+-16,j+-32,l2,l3)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
aR=hu
B: *_i32(a,uint32(s)+4)=0
*_i32(a,uint32(s))=j+ -32
Fn31605(m,j+-16,s)
a=m.M
hw=m.ExcPending
if hw==0{D=aR
goto e
}
a:return 0
q:aO=aN
goto aN
aH:bt=1
goto aK
aI:bs= -1
goto aJ
z:gn=m.G0
b=gn-192
m.G0=b
gp= *_i32(a,uint32(l2)+8)
if gp==1{X=x
goto s
}
gq= *_i32(a,uint32(l2))
if gq==0{X=x
goto s
}
*_i32(a,uint32(b+60))=0
*_i32(a,uint32(b+56))=b- -64
*_i32(a,uint32(b+52))=b+80
*_i32(a,uint32(b+48))=b+96
*_i32(a,uint32(b)+44)=b+112
*_i32(a,uint32(b)+40)=b+128
*_i32(a,uint32(b)+36)=b+144
*_i32(a,uint32(b)+32)=b+160
cd=Fn31609(m,b+176,b+32)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
if cd!=0{X=cd
goto s
}
ce=Fn31616(m,l0,l2,b+176)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
if ce!=0{e=ce
goto b
}
cf=Fn31601(m,l2,b+160)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
if cf!=0{e=cf
goto b
}
gu= *_i32(a,uint32(b)+176)
if gu!=0{goto aR
}
aS:cg= -3
gx= *_i32(a,uint32(b)+160)
if gx==0{e=cg
goto b
}
gy= *_i32(a,uint32(b)+172)
gz=int32(*_u8(a,uint32(gy)))
if gz&1==0{e=cg
goto b
}
aT:ch=Fn31601(m,b+176,b+144)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
if ch!=0{e=ch
goto b
}
ci=Fn31601(m,b+160,b+128)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
if ci!=0{e=ci
goto b
}
U=b+112
aw=0
ax= *_i32(a,uint32(U)+12)
*_i32(a,uint32(ax))=1
*_i32(a,uint32(U)+8)=aw
gC= *_i32(a,uint32(ax))
ay=base.B2i32(gC!=aw)
*_i32(a,uint32(U))=ay
gD= *_i32(a,uint32(U)+4)
cj=gD-ay
if cj<=aw{goto C
}
ck=cj<<2
if ck==0{goto C
}
base.MemoryFill(m,ax+ay<<2,int32(0),ck)
C:V=b- -64
az=0
aA= *_i32(a,uint32(V)+12)
*_i32(a,uint32(aA))=1
*_i32(a,uint32(V)+8)=az
gE= *_i32(a,uint32(aA))
aB=base.B2i32(gE!=az)
*_i32(a,uint32(V))=aB
gF= *_i32(a,uint32(V)+4)
cl=gF-aB
if cl<=az{goto j
}
cm=cl<<2
if cm==0{goto j
}
base.MemoryFill(m,aA+aB<<2,int32(0),cm)
j:gG= *_i32(a,uint32(b)+144)
if gG!=0{goto aU
}
aV:cn=b+144
co=Fn31635(m,cn,cn)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
if co!=0{e=co
goto b
}
gK= *_i32(a,uint32(b)+112)
if 0<gK{goto aW
}
aX:gN= *_i32(a,uint32(b)+96)
if gN<=0{goto D
}
gO= *_i32(a,uint32(b)+108)
gP=int32(*_u8(a,uint32(gO)))
if gP&1==0{goto D
}
aY:cp=b+112
cq=Fn31595(m,cp,b+160,cp)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
if cq!=0{e=cq
goto b
}
cr=b+96
cs=Fn31623(m,cr,b+176,cr)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
if cs!=0{e=cs
goto b
}
D:ct=b+112
cu=Fn31635(m,ct,ct)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
if cu!=0{e=cu
goto b
}
cv=b+96
cw=Fn31635(m,cv,cv)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
if cw==0{goto j
}
e=cw
b: *_i32(a,uint32(b+28))=0
*_i32(a,uint32(b+24))=b- -64
*_i32(a,uint32(b+20))=b+80
*_i32(a,uint32(b+16))=b+96
*_i32(a,uint32(b)+12)=b+112
*_i32(a,uint32(b)+8)=b+128
*_i32(a,uint32(b)+4)=b+144
*_i32(a,uint32(b))=b+160
Fn31605(m,b+176,b)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
X=e
s:m.G0=b+192
aN=X
goto q
aZ:ar=c+96
as=1
gd= *_i32(a,uint32(ar)+8)
if gd==as{at= -1
goto E
}
ge= *_i32(a,uint32(ar))
if 1<ge{goto a0
}
gf= *_i32(a,uint32(ar)+12)
bY= *_i32(a,uint32(gf))
if uint32(as)<uint32(bY){at=1
goto E
}
if uint32(bY)<uint32(as){goto a1
}
bZ=0
a2:at=bZ
E:b0=at
a3:if b0!=0{f= -3
goto d
}
gg= *_i32(a,uint32(l0)+8)
a4:gh= *_i32(a,uint32(c)+72)
if gh!=1{goto F
}
cb=c- -64
cc=Fn31595(m,cb,l2,cb)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
if cc==0{goto a4
}
f=cc
goto d
G:fW= *_i32(a,uint32(c)+96)
if fW!=0{goto a5
}
a6:bI=c+96
bJ=Fn31635(m,bI,bI)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
if bJ!=0{f=bJ
goto d
}
f0= *_i32(a,uint32(c)+64)
if f0<=0{goto H
}
f1= *_i32(a,uint32(c)+76)
f2=int32(*_u8(a,uint32(f1)))
if f2&1==0{goto H
}
bK=c- -64
bL=Fn31623(m,bK,c+144,bK)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
if bL!=0{f=bL
goto d
}
H:bM=c- -64
bN=Fn31635(m,bM,bM)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
if bN==0{goto G
}
f=bN
goto d
aL:fO= *_i32(a,uint32(c)+124)
fP=int32(*_u8(a,uint32(fO)))
if fP&1!=0{goto G
}
goto aM
a7:an=c+112
ao=c+96
ap= *_i32(a,uint32(an)+8)
f5= *_i32(a,uint32(ao)+8)
if ap!=f5{goto a8
}
if ap==1{goto a9
}
f7=Fn31599(m,an,ao)
a=m.M
aq=f7
I:if aq!= -1{goto ba
}
bU=c+96
bV=Fn31623(m,bU,c+112,bU)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
if bV!=0{f=bV
goto d
}
bW=c- -64
bX=Fn31623(m,bW,c+80,bW)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
if bX!=0{f=bX
goto d
}
bb:gc= *_i32(a,uint32(c)+112)
if gc!=0{goto i
}
goto aZ
a5:fX= *_i32(a,uint32(c)+108)
fY=int32(*_u8(a,uint32(fX)))
if fY&1!=0{goto a7
}
goto a6
a8:bO=1
if ap==bO{goto bc
}
bP=bO
bd:aq=bP
goto I
bc:bP= -1
goto bd
a9:f6=Fn31599(m,ao,an)
a=m.M
aq=f6
goto I
ba:bQ=c+112
bR=Fn31623(m,bQ,c+96,bQ)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
if bR!=0{f=bR
goto d
}
bS=c+80
bT=Fn31623(m,bS,c- -64,bS)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
if bT==0{goto bb
}
f=bT
goto d
a0:b0=1
goto a3
a1:bZ= -1
goto a2
F:b1=c- -64
E= *_i32(a,uint32(b1))
b2= *_i32(a,uint32(l2))
if b2<E{goto be
}
if E<b2{goto bf
}
if 0<E{goto bg
}
bh:F=0
k:if F!= -1{goto bi
}
S=c- -64
i1= *_i64(a,uint32(S)+8)
i2= *_i64(a,uint32(l)+8)
*_i64(a,uint32(S)+8)=i2
i3= *_i64(a,uint32(S))
i4= *_i64(a,uint32(l))
*_i64(a,uint32(S))=i4
*_i64(a,uint32(l))=i3
*_i64(a,uint32(l)+8)=i1
*_i32(a,uint32(l)+8)=gg
f=0
goto d
be:F=1
goto k
bf:F= -1
goto k
bg:b3=E<<2-4
gi= *_i32(a,uint32(b1)+12)
gj= *_i32(a,uint32(l2)+12)
au=b3+gi
av=gj+b3
b4=E
bj:b5= *_i32(a,uint32(au))
b6= *_i32(a,uint32(av))
if uint32(b6)<uint32(b5){goto bk
}
if uint32(b5)<uint32(b6){goto bl
}
b7=4
b8=b4-1
if b8!=0{au=au-b7
av=av-b7
b4=b8
goto bj
}
goto bh
bk:F=1
goto k
bl:F= -1
goto k
bi:b9=c- -64
ca=Fn31623(m,b9,l2,b9)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
if ca==0{goto F
}
f=ca
goto d
aR:gv= *_i32(a,uint32(b)+188)
gw=int32(*_u8(a,uint32(gv)))
if gw&1!=0{goto aT
}
goto aS
bm:aG=b+128
aH=1
hi= *_i32(a,uint32(aG)+8)
if hi==aH{aI= -1
goto J
}
hj= *_i32(a,uint32(aG))
if 1<hj{goto bn
}
hk= *_i32(a,uint32(aG)+12)
cV= *_i32(a,uint32(hk))
if uint32(aH)<uint32(cV){aI=1
goto J
}
if uint32(cV)<uint32(aH){goto bo
}
cW=0
bp:aI=cW
J:cX=aI
bq:if cX!=0{e= -3
goto b
}
br:aJ=b+80
cY=0
hl= *_i32(a,uint32(aJ)+8)
if hl==1{aK= -1
goto K
}
hm= *_i32(a,uint32(aJ))
if 1<hm{goto bs
}
hn= *_i32(a,uint32(aJ)+12)
cZ= *_i32(a,uint32(hn))
if uint32(cY)<uint32(cZ){aK=1
goto K
}
if uint32(cZ)<uint32(cY){goto bt
}
c0=0
bu:aK=c0
K:c1=aK
bv:if c1!= -1{goto L
}
dc=b+80
dd=Fn31595(m,dc,l2,dc)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
if dd==0{goto br
}
e=dd
goto b
M:gU= *_i32(a,uint32(b)+128)
if gU!=0{goto bw
}
bx:cx=b+128
cy=Fn31635(m,cx,cx)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
if cy!=0{e=cy
goto b
}
gY= *_i32(a,uint32(b)+80)
if 0<gY{goto by
}
bz:g1= *_i32(a,uint32(b)+64)
if g1<=0{goto N
}
g2= *_i32(a,uint32(b)+76)
g3=int32(*_u8(a,uint32(g2)))
if g3&1==0{goto N
}
bA:cz=b+80
cA=Fn31595(m,cz,b+160,cz)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
if cA!=0{e=cA
goto b
}
cB=b- -64
cC=Fn31623(m,cB,b+176,cB)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
if cC!=0{e=cC
goto b
}
N:cD=b+80
cE=Fn31635(m,cD,cD)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
if cE!=0{e=cE
goto b
}
cF=b- -64
cG=Fn31635(m,cF,cF)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
if cG==0{goto M
}
e=cG
goto b
aU:gH= *_i32(a,uint32(b)+156)
gI=int32(*_u8(a,uint32(gH)))
if gI&1!=0{goto M
}
goto aV
aW:gL= *_i32(a,uint32(b)+124)
gM=int32(*_u8(a,uint32(gL)))
if gM&1!=0{goto aY
}
goto aX
bB:aC=b+144
aD=b+128
aE= *_i32(a,uint32(aC)+8)
g8= *_i32(a,uint32(aD)+8)
if aE!=g8{goto bC
}
if aE==1{goto bD
}
ha=Fn31599(m,aC,aD)
a=m.M
aF=ha
O:if aF!= -1{goto bE
}
cP=b+128
cQ=Fn31623(m,cP,b+144,cP)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
if cQ!=0{e=cQ
goto b
}
cR=b+80
cS=Fn31623(m,cR,b+112,cR)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
if cS!=0{e=cS
goto b
}
cT=b- -64
cU=Fn31623(m,cT,b+96,cT)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
if cU!=0{e=cU
goto b
}
bF:hh= *_i32(a,uint32(b)+144)
if hh!=0{goto j
}
goto bm
bw:gV= *_i32(a,uint32(b)+140)
gW=int32(*_u8(a,uint32(gV)))
if gW&1!=0{goto bB
}
goto bx
by:gZ= *_i32(a,uint32(b)+92)
g0=int32(*_u8(a,uint32(gZ)))
if g0&1!=0{goto bA
}
goto bz
bC:cH=1
if aE==cH{goto bG
}
cI=cH
bH:aF=cI
goto O
bG:cI= -1
goto bH
bD:g9=Fn31599(m,aD,aC)
a=m.M
aF=g9
goto O
bE:cJ=b+144
cK=Fn31623(m,cJ,b+128,cJ)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
if cK!=0{e=cK
goto b
}
cL=b+112
cM=Fn31623(m,cL,b+80,cL)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
if cM!=0{e=cM
goto b
}
cN=b+96
cO=Fn31623(m,cN,b- -64,cN)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
if cO==0{goto bF
}
e=cO
goto b
bn:cX=1
goto bq
bo:cW= -1
goto bp
bs:c1=1
goto bv
bt:c0= -1
goto bu
L:c2=b+80
G= *_i32(a,uint32(c2))
c3= *_i32(a,uint32(l2))
if c3<G{goto bI
}
if G<c3{goto bJ
}
if 0<G{goto bK
}
bL:H=0
l:if H!= -1{goto bM
}
W=b+80
i5= *_i64(a,uint32(W)+8)
i6= *_i64(a,uint32(l)+8)
*_i64(a,uint32(W)+8)=i6
i7= *_i64(a,uint32(W))
i8= *_i64(a,uint32(l))
*_i64(a,uint32(W))=i8
*_i64(a,uint32(l))=i7
*_i64(a,uint32(l)+8)=i5
e=0
goto b
bI:H=1
goto l
bJ:H= -1
goto l
bK:c4=G<<2-4
ho= *_i32(a,uint32(c2)+12)
hp= *_i32(a,uint32(l2)+12)
aL=c4+ho
aM=hp+c4
c5=G
bN:c6= *_i32(a,uint32(aL))
c7= *_i32(a,uint32(aM))
if uint32(c7)<uint32(c6){goto bO
}
if uint32(c6)<uint32(c7){goto bP
}
c8=4
c9=c5-1
if c9!=0{aL=aL-c8
aM=aM-c8
c5=c9
goto bN
}
goto bL
bO:H=1
goto l
bP:H= -1
goto l
bM:da=b+80
db=Fn31623(m,da,l2,da)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
if db==0{goto L
}
e=db
goto b
aO:de=Fn31601(m,l1,aP)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
if de!=0{aQ=de
goto aQ
}
goto aP
V:dt=t
goto Y
W:dg=t&3
dh= *_i32(a,uint32(l2)+12)
if 4<=uint32(t){goto bQ
}
dl=r
dm=r
bR:aU=dh+dl<<2
dn=dg
do=dm
bS:hB= *_i32(a,uint32(aU))
dp=do+base.B2i32(hB==268435455)
dq=dn-1
if dq!=0{aU=aU+4
dn=dq
do=dp
goto bS
}
dr=dp
bT:ds=base.B2i32(uint32(int32(uint32(t)>>1))<=uint32(dr))
goto X
bQ:y=dh
di=r
dj=r
bU:hx= *_i32(a,uint32(y))
Y=268435455
dk=4
hy= *_i32(a,uint32(y+dk))
hz= *_i32(a,uint32(y+8))
hA= *_i32(a,uint32(y+12))
aS=dj+base.B2i32(hx==Y)+base.B2i32(hy==Y)+base.B2i32(hz==Y)+base.B2i32(hA==Y)
aT=di+dk
if t&2147483644!=aT{y=y+16
di=aT
dj=aS
goto bU
}
if dg==0{dr=aS
goto bT
}
dl=aT
dm=aS
goto bR
Z:hC=Fn31630(m,l0,l1,l2,l3,1)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
D=hC
goto e
v:iZ=Fn31630(m,l0,l1,l2,l3,0)
a=m.M
i0=m.ExcPending
if i0!=0{goto a
}
D=iZ
goto e
ab:aZ=0
goto ae
ac:dC=dA-base.I32_clz(dB)+32
goto ad
ah:dH=dG
goto ai
aj:if aa==1{goto bV
}
a3=0
bW:hL= *_i32(a,uint32(l2)+12)
hM= *_i32(a,uint32(hL))
if hM&1!=0{z=a3
goto n
}
if aa==1{z=a3
goto n
}
goto v
bV:a3=2
goto bW
ak:u=0
goto an
al:dN=dL-base.I32_clz(dM)+32
goto am
ao:dO=7
goto ap
aq:a6=d+32+h<<4
ab=r
bX:hS= *_i32(a,uint32(l2)+4)
dQ=Fn31610(m,a6,hS)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
if dQ!=0{goto bY
}
dT=ab-1
if h-v!=dT{a6=a6+16
ab=dT
goto bX
}
goto ar
bY:if uint32(h)<uint32(h-ab){goto bZ
}
b0:Fn31597(m,o)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
ah=dQ
goto p
bZ:a7=d+32+h<<4
dR=0-ab
b1:Fn31597(m,a7)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
dS=dR-1
if dS!=0{a7=a7+16
dR=dS
goto b1
}
goto b0
as:hW= *_i32(a,uint32(l2)+12)
A= *_i32(a,uint32(hW))
if A&1!=0{goto b2
}
a8= -3
b3:if a8!=0{C=a8
goto g
}
hX= *_i32(a,uint32(l2))
hY= *_i32(a,uint32(l2)+4)
dY=Fn31610(m,d+16,hY)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
if dY!=0{C=dY
goto g
}
i=d+16
dZ= *_i32(a,uint32(l2))
if dZ==0{goto b4
}
d0=dZ-1
d1=d0*28
h0= *_i32(a,uint32(l2)+12)
d2= *_i32(a,uint32(h0+d0<<2))
if d2!=0{goto b5
}
d3=d1
b6:d4=d3
b7:d5= *_i32(a,uint32(l2))
if 2<=d5{goto b8
}
d9=1
a9=0
ba= *_i32(a,uint32(i)+12)
*_i32(a,uint32(ba))=d9
*_i32(a,uint32(i)+8)=a9
h2= *_i32(a,uint32(ba))
bb=base.B2i32(h2!=a9)
*_i32(a,uint32(i))=bb
h3= *_i32(a,uint32(i)+4)
ea=h3-bb
if ea<=a9{goto P
}
eb=ea<<2
if eb==0{goto P
}
base.MemoryFill(m,ba+bb<<2,int32(0),eb)
P:ec=d9
b9:ed=ec-2
ca:ee=Fn31631(m,i,i)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
if ee!=0{K=ee
goto t
}
I= *_i32(a,uint32(i))
ef= *_i32(a,uint32(l2))
if ef<I{goto cb
}
if I<ef{goto cc
}
if 0<I{goto cd
}
ce:J=0
m:if J!= -1{goto cf
}
cg:en=ed+1
if en<27{ed=en
goto ca
}
K=0
t:if K!=0{g=K
goto c
}
eo=16
h8=m.G0
B=h8-eo
m.G0=B
h9= *_i32(a,uint32(l2))
ep=Fn31610(m,B,h9)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
if ep==0{goto ch
}
be=ep
ci:m.G0=B+16
if be!=0{g=be
goto c
}
if hX<256{goto cj
}
es=20293
ck:n=es
goto ax
b2:dU=2
dV=(A<<1+4)&8+A
dW=(dU-A*dV)*dV
dX=(dU-A*dW)*dW
*_i32(a,uint32(d+12))=(A*dX+268435454)*dX&268435455
a8=0
goto b3
b4:d4=0
goto b7
b5:d3=d1-base.I32_clz(d2)+32
goto b6
b8:d6=28
d7=base.I32_rem_s(d4,d6)
d8=Fn31626(m,i,d7+d5*d6-29)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
if d8==0{ec=d7
goto b9
}
K=d8
goto t
cb:J=1
goto m
cc:J= -1
goto m
cd:eg=I<<2-4
h5= *_i32(a,uint32(i)+12)
h6= *_i32(a,uint32(l2)+12)
bc=eg+h5
bd=h6+eg
eh=I
cl:ei= *_i32(a,uint32(bc))
ej= *_i32(a,uint32(bd))
if uint32(ej)<uint32(ei){goto cm
}
if uint32(ei)<uint32(ej){goto cn
}
ek=4
el=eh-1
if el!=0{bc=bc-ek
bd=bd-ek
eh=el
goto cl
}
goto ce
cm:J=1
goto m
cn:J= -1
goto m
cf:em=Fn31639(m,i,l2,i)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
if em!=0{K=em
goto t
}
goto cg
ch:eq=Fn31618(m,l0,d+eo,B)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
if eq==0{goto co
}
er=eq
cp:Fn31597(m,B)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
be=er
goto ci
co:ic=Fn31616(m,B,l2,o)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
er=ic
goto cp
cj:es=20292
goto ck
at:ig= *_i32(a,uint32(l2)+12)
ih= *_i32(a,uint32(ig))
*_i32(a,uint32(d+12))=268435456-ih
eC=20294
goto aw
au:eu= *_i32(a,uint32(l2))
if eu==0{goto cq
}
ev=eu-1
ew=ev*28
ik= *_i32(a,uint32(l2)+12)
ex= *_i32(a,uint32(ik+ev<<2))
if ex!=0{goto cr
}
ey=ew
cs:ez=ey
ct:eA=Fn31626(m,p,ez)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
if eA!=0{bf=eA
goto Q
}
eB=Fn31639(m,p,l2,p)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
if eB!=0{bf=eB
goto Q
}
in= *_i32(a,uint32(p)+12)
io= *_i32(a,uint32(in))
*_i32(a,uint32(d+12))=io
bf=0
Q:Fn31597(m,p)
a=m.M
ip=m.ExcPending
if ip!=0{goto a
}
bg=bf
goto av
cq:ez=0
goto ct
cr:ey=ew-base.I32_clz(ex)+32
goto cs
ay:eJ=eI
goto az
aB:bk=d+32+h<<4
eP=eO
cu:bl=bk+16
eQ=Fn31618(m,bk,o,bl)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
if eQ!=0{g=eQ
goto c
}
iA= *_i32(a,uint32(d)+12)
eR=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,bl,l2,iA)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
if eR!=0{g=eR
goto c
}
eS=eP+1
if uint32(eS)<uint32(v){bk=bl
eP=eS
goto cu
}
goto aC
aE:if O<=0{goto R
}
if w!=2{goto R
}
fb=O
fc=ae
cv:fd=d+16
fe=Fn31622(m,fd,fd)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
if fe!=0{g=fe
goto c
}
iP= *_i32(a,uint32(d)+12)
ff=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,d+16,l2,iP)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
if ff!=0{g=ff
goto c
}
fg=fc<<1
if fg&v!=0{goto cw
}
cx:fk=fb-1
if fk!=0{fb=fk
fc=fg
goto cv
}
R:if z==0{goto cy
}
S:ag=d+16
i9= *_i64(a,uint32(ag)+8)
ja= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(ag)+8)=ja
jb= *_i64(a,uint32(ag))
jc= *_i64(a,uint32(l3))
*_i64(a,uint32(ag))=jc
*_i64(a,uint32(l3))=jb
*_i64(a,uint32(l3)+8)=i9
g=0
goto c
aD:bm=L
P=eV
Q=q
goto aF
x:bo=O+1
e1=int32(int64(bn<<(uint(k-bo)%32))|int64(ae))
if bo!=k{w=2
L=af
N=P
q=Q
O=bo
ae=e1
goto h
}
e2=k
cz:e3=d+16
e4=Fn31622(m,e3,e3)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
if e4!=0{g=e4
goto c
}
iJ= *_i32(a,uint32(d)+12)
e5=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,d+16,l2,iJ)
a=m.M
iK=m.ExcPending
if iK!=0{goto a
}
if e5!=0{g=e5
goto c
}
e6=e2-1
if e6!=0{e2=e6
goto cz
}
e7=d+16
e8=Fn31618(m,e7,d+32+e1<<4,e7)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
if e8!=0{g=e8
goto c
}
e9=0
iM= *_i32(a,uint32(d)+12)
fa=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,d+16,l2,iM)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
if fa==0{w=1
L=af
N=P
q=Q
O=e9
ae=e9
goto h
}
g=fa
goto c
cw:fh=d+16
fi=Fn31618(m,fh,o,fh)
a=m.M
iR=m.ExcPending
if iR!=0{goto a
}
if fi!=0{g=fi
goto c
}
iS= *_i32(a,uint32(d)+12)
fj=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,d+16,l2,iS)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
if fj!=0{g=fj
goto c
}
goto cx
cy:iU= *_i32(a,uint32(d)+12)
fl=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,d+16,l2,iU)
a=m.M
iV=m.ExcPending
if iV!=0{goto a
}
if fl!=0{g=fl
goto c
}
goto S
goto S
}
func Fn34416(m*base.Module)int32{a:=m.M
var aw,b,ax,ay,az,c,aA,ak,aB,aC,aD,aE,aF,aG,aH,aI int32
var aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY int32
var aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,ab int32
var be,bf,e,f,G,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,ac int32
var bq,br,d,H,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD int32
var ad,bE,bF,g,h,I,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP int32
var ae,bQ,bR,i,J,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,af int32
var b2,b3,j,k,K,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ag int32
var ce,cf,l,L,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,ah,cq int32
var cr,n,o,N,cs,ct,cu,cv,cw,cx,cy,cz,cA,cB,ai,cC int32
var cD,p,O,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,al,cO,cP int32
var q,r,P,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,am,c0,c1 int32
var s,Q,c2,c3,c4,c5,c6,c7,c8,c9,da,db,an,dc,dd,t int32
var u,R,de,df,dg,dh,di,dj,dk,dl,dm,dn,ao,do,dp,v int32
var S,dq,dr,ds,dt,du,dv,dw,dx,dy,dz,ap,dA,dB,w,x int32
var T,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,aq,dM,dN,y,U int32
var dO,dP,dQ,dR,dS,dT,dU,dV,dW,dX,ar,dY,dZ,z,A,V int32
var d0,d1,d2,d3,d4,d5,d6,d7,d8,d9,as,ea,eb,B,W,ec int32
var ed,ee,ef,eg,eh,ei,ej,ek,el,at,em,en,C,D,X,eo int32
var ep,eq,er,es,et,eu,ev,ew,ex,au,ey,ez,E,Y,eA,eB int32
var eC,eD,eE,eF,eG,eH,eI,eJ,aj,eK,eL,F,Z,eM,eN,eO int32
var eP,eQ,eR,eS,eT,aa,eU,eV,av,eW,eX int32
var eY,eZ,e0,e1,e2,e3,e4,e5,e6,e7,e8,e9,fa,fb,fc,fd int64
var fe,ff,fg,fh,fi,fj,fk,fl,fm,fn,fo,fp,fq,fr,fs,ft int64
var fu,fv,fw,fx,fy,fz,fA,fB,fC,fD,fE,fF,fG,fH,fI,fJ int64
var fK,fL,fM,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW,fX,fY,fZ int64
var f0,f1,f2,f3,f4,f5,f6,f7,f8,f9,ga,gb,gc,gd,ge,gf int64
var gg,gh,gi,gj,gk,gl,gm,gn,gp,gq,gr,gs,gt,gu,gv,gw int64
var gx,gy,gz,gA,gB,gC,gD,gE,gF,gG,gH,gI,gJ,gK,gL,gM int64
var gN int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aB,aD,aF,aH,aJ,aL,aN,aP,aR,aT,aV,aX,aZ,a1,a3,a5
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=a7,a9,bb,be,bo,bq,bC,bE,bO,bQ,b0,b2,cc,ce,co,cq
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=cA,cC,cM,cO,cY,c0,da,dc,dm,do,dy,dA,dK,dM,dW,dY
_,_,_,_,_,_,_,_,_=d8,ea,ek,em,ew,ey,eI,eK,eU
aw=m.G0
b=aw-48
m.G0=b
ax= *(*int32)(unsafe.Add(a,_consts[241]))
if ax==2{goto v
}
ay=Fn35370(m,28249936)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{goto v
}
c=Fn34278(m,688)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if c!=0{goto w
}
*(*int32)(unsafe.Add(a,_consts[242]))=0
av=7
x: *(*int32)(unsafe.Add(a,_consts[243]))=av
Fn35371(m,28249936)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
v:eX= *(*int32)(unsafe.Add(a,_consts[242]))
m.G0=b+48
return eX
a:return 0
w: *_i32(a,uint32(c))=19
ak=c+4
aB=Fn34399(m,ak)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn34399(m,c+40)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF=Fn34399(m,c+76)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn34399(m,c+112)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=Fn34399(m,c+148)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=Fn34399(m,c+184)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=Fn34399(m,c+220)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=Fn34399(m,c+256)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=Fn34399(m,c+292)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=Fn34399(m,c+328)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=Fn34399(m,c+364)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=Fn34399(m,c+400)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn34399(m,c+436)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=Fn34399(m,c+472)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=Fn34399(m,c+508)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=Fn34399(m,c+544)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7=Fn34399(m,c+580)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=Fn34399(m,c+616)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=Fn34399(m,c+652)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[242]))=ak
Fn34999(m,6,22343)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
ab=0
be=Fn34401(m,b+12,9844351,ab,ab,ab)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
e=b+16
f= *(*int32)(unsafe.Add(a,_consts[242]))
if f==b-636{goto c
}
G=f+652
Fn34395(m,G)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=0
*_u8(a,uint32(G))=uint8(bh)
bi=int32(*_u8(a,uint32(b)+16))
switch bi{case 0:goto c
case 1:goto y
case 2:goto z
default:}
b:base.Wasm_trap_unreachable()
for{}
d:eU=Fn34397(m,b+12)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
av=aj
goto x
A:aa=b+16
gK= *_i64(a,uint32(aa)+24)
*_i64(a,uint32(Z)+24)=gK
gL= *_i64(a,uint32(aa)+16)
*_i64(a,uint32(Z)+16)=gL
gM= *_i64(a,uint32(aa)+8)
*_i64(a,uint32(Z)+8)=gM
gN= *_i64(a,uint32(aa))
*_i64(a,uint32(Z))=gN
goto d
c:bo=Fn34397(m,b+12)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
ac=0
bq=Fn34401(m,b+12,8765670,ac,ac,ac)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[242]))
if d==b+12{goto e
}
H=d+4
Fn34395(m,H)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt=0
*_u8(a,uint32(H))=uint8(bt)
bu=int32(*_u8(a,uint32(b)+16))
switch bu{case 0:goto e
case 1:goto B
case 2:goto C
default:goto b
}
y:e0= *_i64(a,uint32(e)+24)
*_i64(a,uint32(G)+24)=e0
e1= *_i64(a,uint32(e)+16)
*_i64(a,uint32(G)+16)=e1
e2= *_i64(a,uint32(e)+8)
*_i64(a,uint32(G)+8)=e2
e3= *_i64(a,uint32(e))
*_i64(a,uint32(G))=e3
goto c
z:bj= *_i32(a,uint32(b)+40)
*_i32(a,uint32(f)+676)=bj
bk=2
*_u8(a,uint32(f)+652)=uint8(bk)
eY= *_i64(a,uint32(b)+17)
*_i64(a,uint32(f)+653)=eY
eZ= *_i64(a,uint32(b)+25)
*_i64(a,uint32(f)+661)=eZ
bl=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(f)+669)=uint16(bl)
bm= *_i32(a,uint32(b)+35)
*_i32(a,uint32(f)+671)=bm
bn=0
*_u8(a,uint32(b)+16)=uint8(bn)
goto c
e:bC=Fn34397(m,b+12)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
ad=0
bE=Fn34401(m,b+12,8652924,ad,ad,ad)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
g=b+16
h= *(*int32)(unsafe.Add(a,_consts[242]))
if h==b-24{goto f
}
I=h+40
Fn34395(m,I)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=0
*_u8(a,uint32(I))=uint8(bH)
bI=int32(*_u8(a,uint32(b)+16))
switch bI{case 0:goto f
case 1:goto D
case 2:goto E
default:goto b
}
B:e5= *_i64(a,uint32(e)+24)
*_i64(a,uint32(H)+24)=e5
e6= *_i64(a,uint32(e)+16)
*_i64(a,uint32(H)+16)=e6
e7= *_i64(a,uint32(e)+8)
*_i64(a,uint32(H)+8)=e7
e8= *_i64(a,uint32(e))
*_i64(a,uint32(H))=e8
goto e
C:bv=2
*_u8(a,uint32(d)+4)=uint8(bv)
bw= *_i32(a,uint32(b)+40)
bx= *_i32(a,uint32(b)+25)
*_i32(a,uint32(d)+13)=bx
e4= *_i64(a,uint32(b)+17)
*_i64(a,uint32(d)+5)=e4
by= *_i32(a,uint32(b)+29)
*_i32(a,uint32(d)+17)=by
bz=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(d)+21)=uint16(bz)
*_i32(a,uint32(d)+28)=bw
bA= *_i32(a,uint32(b)+35)
*_i32(a,uint32(d)+23)=bA
bB=0
*_u8(a,uint32(b)+16)=uint8(bB)
goto e
f:bO=Fn34397(m,b+12)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
ae=0
bQ=Fn34401(m,b+12,8986816,ae,ae,ae)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
i= *(*int32)(unsafe.Add(a,_consts[242]))
if i==b-60{goto g
}
J=i+76
Fn34395(m,J)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT=0
*_u8(a,uint32(J))=uint8(bT)
bU=int32(*_u8(a,uint32(b)+16))
switch bU{case 0:goto g
case 1:goto F
case 2:goto G
default:goto b
}
D:fb= *_i64(a,uint32(g)+24)
*_i64(a,uint32(I)+24)=fb
fc= *_i64(a,uint32(g)+16)
*_i64(a,uint32(I)+16)=fc
fd= *_i64(a,uint32(g)+8)
*_i64(a,uint32(I)+8)=fd
fe= *_i64(a,uint32(g))
*_i64(a,uint32(I))=fe
goto f
E:bJ= *_i32(a,uint32(b)+40)
*_i32(a,uint32(h)+64)=bJ
bK=2
*_u8(a,uint32(h)+40)=uint8(bK)
e9= *_i64(a,uint32(b)+17)
*_i64(a,uint32(h)+41)=e9
fa= *_i64(a,uint32(b)+25)
*_i64(a,uint32(h)+49)=fa
bL=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(h)+57)=uint16(bL)
bM= *_i32(a,uint32(b)+35)
*_i32(a,uint32(h)+59)=bM
bN=0
*_u8(a,uint32(b)+16)=uint8(bN)
goto f
g:b0=Fn34397(m,b+12)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
af=0
b2=Fn34401(m,b+12,8503791,af,af,af)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
j=b+16
k= *(*int32)(unsafe.Add(a,_consts[242]))
if k==b-96{goto h
}
K=k+112
Fn34395(m,K)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5=0
*_u8(a,uint32(K))=uint8(b5)
b6=int32(*_u8(a,uint32(b)+16))
switch b6{case 0:goto h
case 1:goto H
case 2:goto I
default:goto b
}
F:fh= *_i64(a,uint32(g)+24)
*_i64(a,uint32(J)+24)=fh
fi= *_i64(a,uint32(g)+16)
*_i64(a,uint32(J)+16)=fi
fj= *_i64(a,uint32(g)+8)
*_i64(a,uint32(J)+8)=fj
fk= *_i64(a,uint32(g))
*_i64(a,uint32(J))=fk
goto g
G:bV= *_i32(a,uint32(b)+40)
*_i32(a,uint32(i)+100)=bV
bW=2
*_u8(a,uint32(i)+76)=uint8(bW)
ff= *_i64(a,uint32(b)+17)
*_i64(a,uint32(i)+77)=ff
fg= *_i64(a,uint32(b)+25)
*_i64(a,uint32(i)+85)=fg
bX=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(i)+93)=uint16(bX)
bY= *_i32(a,uint32(b)+35)
*_i32(a,uint32(i)+95)=bY
bZ=0
*_u8(a,uint32(b)+16)=uint8(bZ)
goto g
h:cc=Fn34397(m,b+12)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ag=0
ce=Fn34401(m,b+12,9152607,ag,ag,ag)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[242]))
if l==b-132{goto i
}
L=l+148
Fn34395(m,L)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch=0
*_u8(a,uint32(L))=uint8(ch)
ci=int32(*_u8(a,uint32(b)+16))
switch ci{case 0:goto i
case 1:goto J
case 2:goto K
default:goto b
}
H:fn= *_i64(a,uint32(j)+24)
*_i64(a,uint32(K)+24)=fn
fo= *_i64(a,uint32(j)+16)
*_i64(a,uint32(K)+16)=fo
fp= *_i64(a,uint32(j)+8)
*_i64(a,uint32(K)+8)=fp
fq= *_i64(a,uint32(j))
*_i64(a,uint32(K))=fq
goto h
I:b7= *_i32(a,uint32(b)+40)
*_i32(a,uint32(k)+136)=b7
b8=2
*_u8(a,uint32(k)+112)=uint8(b8)
fl= *_i64(a,uint32(b)+17)
*_i64(a,uint32(k)+113)=fl
fm= *_i64(a,uint32(b)+25)
*_i64(a,uint32(k)+121)=fm
b9=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(k)+129)=uint16(b9)
ca= *_i32(a,uint32(b)+35)
*_i32(a,uint32(k)+131)=ca
cb=0
*_u8(a,uint32(b)+16)=uint8(cb)
goto h
i:co=Fn34397(m,b+12)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
ah=0
cq=Fn34401(m,b+12,8700192,ah,ah,ah)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
n=b+16
o= *(*int32)(unsafe.Add(a,_consts[242]))
if o==b-168{goto j
}
N=o+184
Fn34395(m,N)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct=0
*_u8(a,uint32(N))=uint8(ct)
cu=int32(*_u8(a,uint32(b)+16))
switch cu{case 0:goto j
case 1:goto L
case 2:goto M
default:goto b
}
J:ft= *_i64(a,uint32(j)+24)
*_i64(a,uint32(L)+24)=ft
fu= *_i64(a,uint32(j)+16)
*_i64(a,uint32(L)+16)=fu
fv= *_i64(a,uint32(j)+8)
*_i64(a,uint32(L)+8)=fv
fw= *_i64(a,uint32(j))
*_i64(a,uint32(L))=fw
goto i
K:cj= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l)+172)=cj
ck=2
*_u8(a,uint32(l)+148)=uint8(ck)
fr= *_i64(a,uint32(b)+17)
*_i64(a,uint32(l)+149)=fr
fs= *_i64(a,uint32(b)+25)
*_i64(a,uint32(l)+157)=fs
cl=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(l)+165)=uint16(cl)
cm= *_i32(a,uint32(b)+35)
*_i32(a,uint32(l)+167)=cm
cn=0
*_u8(a,uint32(b)+16)=uint8(cn)
goto i
j:cA=Fn34397(m,b+12)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
ai=0
cC=Fn34401(m,b+12,8821687,ai,ai,ai)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[242]))
if p==b-204{goto k
}
O=p+220
Fn34395(m,O)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
cF=0
*_u8(a,uint32(O))=uint8(cF)
cG=int32(*_u8(a,uint32(b)+16))
switch cG{case 0:goto k
case 1:goto N
case 2:goto O
default:goto b
}
L:fz= *_i64(a,uint32(n)+24)
*_i64(a,uint32(N)+24)=fz
fA= *_i64(a,uint32(n)+16)
*_i64(a,uint32(N)+16)=fA
fB= *_i64(a,uint32(n)+8)
*_i64(a,uint32(N)+8)=fB
fC= *_i64(a,uint32(n))
*_i64(a,uint32(N))=fC
goto j
M:cv= *_i32(a,uint32(b)+40)
*_i32(a,uint32(o)+208)=cv
cw=2
*_u8(a,uint32(o)+184)=uint8(cw)
fx= *_i64(a,uint32(b)+17)
*_i64(a,uint32(o)+185)=fx
fy= *_i64(a,uint32(b)+25)
*_i64(a,uint32(o)+193)=fy
cx=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(o)+201)=uint16(cx)
cy= *_i32(a,uint32(b)+35)
*_i32(a,uint32(o)+203)=cy
cz=0
*_u8(a,uint32(b)+16)=uint8(cz)
goto j
k:cM=Fn34397(m,b+12)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
al=0
cO=Fn34401(m,b+12,8652924,9229777,al,al)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
q=b+16
r= *(*int32)(unsafe.Add(a,_consts[242]))
if r==b-240{goto l
}
P=r+256
Fn34395(m,P)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR=0
*_u8(a,uint32(P))=uint8(cR)
cS=int32(*_u8(a,uint32(b)+16))
switch cS{case 0:goto l
case 1:goto P
case 2:goto Q
default:goto b
}
N:fF= *_i64(a,uint32(n)+24)
*_i64(a,uint32(O)+24)=fF
fG= *_i64(a,uint32(n)+16)
*_i64(a,uint32(O)+16)=fG
fH= *_i64(a,uint32(n)+8)
*_i64(a,uint32(O)+8)=fH
fI= *_i64(a,uint32(n))
*_i64(a,uint32(O))=fI
goto k
O:cH= *_i32(a,uint32(b)+40)
*_i32(a,uint32(p)+244)=cH
cI=2
*_u8(a,uint32(p)+220)=uint8(cI)
fD= *_i64(a,uint32(b)+17)
*_i64(a,uint32(p)+221)=fD
fE= *_i64(a,uint32(b)+25)
*_i64(a,uint32(p)+229)=fE
cJ=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(p)+237)=uint16(cJ)
cK= *_i32(a,uint32(b)+35)
*_i32(a,uint32(p)+239)=cK
cL=0
*_u8(a,uint32(b)+16)=uint8(cL)
goto k
l:cY=Fn34397(m,b+12)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
am=0
c0=Fn34401(m,b+12,8986816,9307637,am,am)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
s= *(*int32)(unsafe.Add(a,_consts[242]))
if s==b-276{goto m
}
Q=s+292
Fn34395(m,Q)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
c3=0
*_u8(a,uint32(Q))=uint8(c3)
c4=int32(*_u8(a,uint32(b)+16))
switch c4{case 0:goto m
case 1:goto R
case 2:goto S
default:goto b
}
P:fL= *_i64(a,uint32(q)+24)
*_i64(a,uint32(P)+24)=fL
fM= *_i64(a,uint32(q)+16)
*_i64(a,uint32(P)+16)=fM
fN= *_i64(a,uint32(q)+8)
*_i64(a,uint32(P)+8)=fN
fO= *_i64(a,uint32(q))
*_i64(a,uint32(P))=fO
goto l
Q:cT= *_i32(a,uint32(b)+40)
*_i32(a,uint32(r)+280)=cT
cU=2
*_u8(a,uint32(r)+256)=uint8(cU)
fJ= *_i64(a,uint32(b)+17)
*_i64(a,uint32(r)+257)=fJ
fK= *_i64(a,uint32(b)+25)
*_i64(a,uint32(r)+265)=fK
cV=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(r)+273)=uint16(cV)
cW= *_i32(a,uint32(b)+35)
*_i32(a,uint32(r)+275)=cW
cX=0
*_u8(a,uint32(b)+16)=uint8(cX)
goto l
m:da=Fn34397(m,b+12)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
an=0
dc=Fn34401(m,b+12,8503791,9193706,an,an)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
t=b+16
u= *(*int32)(unsafe.Add(a,_consts[242]))
if u==b-312{goto n
}
R=u+328
Fn34395(m,R)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
df=0
*_u8(a,uint32(R))=uint8(df)
dg=int32(*_u8(a,uint32(b)+16))
switch dg{case 0:goto n
case 1:goto T
case 2:goto U
default:goto b
}
R:fR= *_i64(a,uint32(q)+24)
*_i64(a,uint32(Q)+24)=fR
fS= *_i64(a,uint32(q)+16)
*_i64(a,uint32(Q)+16)=fS
fT= *_i64(a,uint32(q)+8)
*_i64(a,uint32(Q)+8)=fT
fU= *_i64(a,uint32(q))
*_i64(a,uint32(Q))=fU
goto m
S:c5= *_i32(a,uint32(b)+40)
*_i32(a,uint32(s)+316)=c5
c6=2
*_u8(a,uint32(s)+292)=uint8(c6)
fP= *_i64(a,uint32(b)+17)
*_i64(a,uint32(s)+293)=fP
fQ= *_i64(a,uint32(b)+25)
*_i64(a,uint32(s)+301)=fQ
c7=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(s)+309)=uint16(c7)
c8= *_i32(a,uint32(b)+35)
*_i32(a,uint32(s)+311)=c8
c9=0
*_u8(a,uint32(b)+16)=uint8(c9)
goto m
n:dm=Fn34397(m,b+12)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
ao=0
do=Fn34401(m,b+12,9152607,9238754,ao,ao)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[242]))
if v==b-348{goto o
}
S=v+364
Fn34395(m,S)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
dr=0
*_u8(a,uint32(S))=uint8(dr)
ds=int32(*_u8(a,uint32(b)+16))
switch ds{case 0:goto o
case 1:goto V
case 2:goto W
default:goto b
}
T:fX= *_i64(a,uint32(t)+24)
*_i64(a,uint32(R)+24)=fX
fY= *_i64(a,uint32(t)+16)
*_i64(a,uint32(R)+16)=fY
fZ= *_i64(a,uint32(t)+8)
*_i64(a,uint32(R)+8)=fZ
f0= *_i64(a,uint32(t))
*_i64(a,uint32(R))=f0
goto n
U:dh= *_i32(a,uint32(b)+40)
*_i32(a,uint32(u)+352)=dh
di=2
*_u8(a,uint32(u)+328)=uint8(di)
fV= *_i64(a,uint32(b)+17)
*_i64(a,uint32(u)+329)=fV
fW= *_i64(a,uint32(b)+25)
*_i64(a,uint32(u)+337)=fW
dj=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(u)+345)=uint16(dj)
dk= *_i32(a,uint32(b)+35)
*_i32(a,uint32(u)+347)=dk
dl=0
*_u8(a,uint32(b)+16)=uint8(dl)
goto n
o:dy=Fn34397(m,b+12)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
ap=0
dA=Fn34401(m,b+12,8700192,9228963,ap,ap)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
w=b+16
x= *(*int32)(unsafe.Add(a,_consts[242]))
if x==b-384{goto p
}
T=x+400
Fn34395(m,T)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
dD=0
*_u8(a,uint32(T))=uint8(dD)
dE=int32(*_u8(a,uint32(b)+16))
switch dE{case 0:goto p
case 1:goto X
case 2:goto Y
default:goto b
}
V:f3= *_i64(a,uint32(t)+24)
*_i64(a,uint32(S)+24)=f3
f4= *_i64(a,uint32(t)+16)
*_i64(a,uint32(S)+16)=f4
f5= *_i64(a,uint32(t)+8)
*_i64(a,uint32(S)+8)=f5
f6= *_i64(a,uint32(t))
*_i64(a,uint32(S))=f6
goto o
W:dt= *_i32(a,uint32(b)+40)
*_i32(a,uint32(v)+388)=dt
du=2
*_u8(a,uint32(v)+364)=uint8(du)
f1= *_i64(a,uint32(b)+17)
*_i64(a,uint32(v)+365)=f1
f2= *_i64(a,uint32(b)+25)
*_i64(a,uint32(v)+373)=f2
dv=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(v)+381)=uint16(dv)
dw= *_i32(a,uint32(b)+35)
*_i32(a,uint32(v)+383)=dw
dx=0
*_u8(a,uint32(b)+16)=uint8(dx)
goto o
p:dK=Fn34397(m,b+12)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
aq=0
dM=Fn34401(m,b+12,8821687,9251653,aq,aq)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
y= *(*int32)(unsafe.Add(a,_consts[242]))
if y==b-420{goto q
}
U=y+436
Fn34395(m,U)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
dP=0
*_u8(a,uint32(U))=uint8(dP)
dQ=int32(*_u8(a,uint32(b)+16))
switch dQ{case 0:goto q
case 1:goto Z
case 2:goto aa
default:goto b
}
X:f9= *_i64(a,uint32(w)+24)
*_i64(a,uint32(T)+24)=f9
ga= *_i64(a,uint32(w)+16)
*_i64(a,uint32(T)+16)=ga
gb= *_i64(a,uint32(w)+8)
*_i64(a,uint32(T)+8)=gb
gc= *_i64(a,uint32(w))
*_i64(a,uint32(T))=gc
goto p
Y:dF= *_i32(a,uint32(b)+40)
*_i32(a,uint32(x)+424)=dF
dG=2
*_u8(a,uint32(x)+400)=uint8(dG)
f7= *_i64(a,uint32(b)+17)
*_i64(a,uint32(x)+401)=f7
f8= *_i64(a,uint32(b)+25)
*_i64(a,uint32(x)+409)=f8
dH=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(x)+417)=uint16(dH)
dI= *_i32(a,uint32(b)+35)
*_i32(a,uint32(x)+419)=dI
dJ=0
*_u8(a,uint32(b)+16)=uint8(dJ)
goto p
q:dW=Fn34397(m,b+12)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
ar=0
dY=Fn34401(m,b+12,8821687,9176797,ar,ar)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
z=b+16
A= *(*int32)(unsafe.Add(a,_consts[242]))
if A==b-456{goto r
}
V=A+472
Fn34395(m,V)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
d1=0
*_u8(a,uint32(V))=uint8(d1)
d2=int32(*_u8(a,uint32(b)+16))
switch d2{case 0:goto r
case 1:goto ab
case 2:goto ac
default:goto b
}
Z:gf= *_i64(a,uint32(w)+24)
*_i64(a,uint32(U)+24)=gf
gg= *_i64(a,uint32(w)+16)
*_i64(a,uint32(U)+16)=gg
gh= *_i64(a,uint32(w)+8)
*_i64(a,uint32(U)+8)=gh
gi= *_i64(a,uint32(w))
*_i64(a,uint32(U))=gi
goto q
aa:dR= *_i32(a,uint32(b)+40)
*_i32(a,uint32(y)+460)=dR
dS=2
*_u8(a,uint32(y)+436)=uint8(dS)
gd= *_i64(a,uint32(b)+17)
*_i64(a,uint32(y)+437)=gd
ge= *_i64(a,uint32(b)+25)
*_i64(a,uint32(y)+445)=ge
dT=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(y)+453)=uint16(dT)
dU= *_i32(a,uint32(b)+35)
*_i32(a,uint32(y)+455)=dU
dV=0
*_u8(a,uint32(b)+16)=uint8(dV)
goto q
r:d8=Fn34397(m,b+12)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
as=0
ea=Fn34401(m,b+12,8765670,9325985,as,as)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[242]))
if B==b-492{goto s
}
W=B+508
Fn34395(m,W)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
ed=0
*_u8(a,uint32(W))=uint8(ed)
ee=int32(*_u8(a,uint32(b)+16))
switch ee{case 0:goto s
case 1:goto ad
case 2:goto ae
default:goto b
}
ab:gl= *_i64(a,uint32(z)+24)
*_i64(a,uint32(V)+24)=gl
gm= *_i64(a,uint32(z)+16)
*_i64(a,uint32(V)+16)=gm
gn= *_i64(a,uint32(z)+8)
*_i64(a,uint32(V)+8)=gn
gp= *_i64(a,uint32(z))
*_i64(a,uint32(V))=gp
goto r
ac:d3= *_i32(a,uint32(b)+40)
*_i32(a,uint32(A)+496)=d3
d4=2
*_u8(a,uint32(A)+472)=uint8(d4)
gj= *_i64(a,uint32(b)+17)
*_i64(a,uint32(A)+473)=gj
gk= *_i64(a,uint32(b)+25)
*_i64(a,uint32(A)+481)=gk
d5=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(A)+489)=uint16(d5)
d6= *_i32(a,uint32(b)+35)
*_i32(a,uint32(A)+491)=d6
d7=0
*_u8(a,uint32(b)+16)=uint8(d7)
goto r
s:ek=Fn34397(m,b+12)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
at=0
em=Fn34401(m,b+12,8765670,9205799,at,at)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
C=b+16
D= *(*int32)(unsafe.Add(a,_consts[242]))
if D==b-528{goto t
}
X=D+544
Fn34395(m,X)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
ep=0
*_u8(a,uint32(X))=uint8(ep)
eq=int32(*_u8(a,uint32(b)+16))
switch eq{case 0:goto t
case 1:goto af
case 2:goto ag
default:goto b
}
ad:gs= *_i64(a,uint32(z)+24)
*_i64(a,uint32(W)+24)=gs
gt= *_i64(a,uint32(z)+16)
*_i64(a,uint32(W)+16)=gt
gu= *_i64(a,uint32(z)+8)
*_i64(a,uint32(W)+8)=gu
gv= *_i64(a,uint32(z))
*_i64(a,uint32(W))=gv
goto s
ae:ef= *_i32(a,uint32(b)+40)
*_i32(a,uint32(B)+532)=ef
eg=2
*_u8(a,uint32(B)+508)=uint8(eg)
gq= *_i64(a,uint32(b)+17)
*_i64(a,uint32(B)+509)=gq
gr= *_i64(a,uint32(b)+25)
*_i64(a,uint32(B)+517)=gr
eh=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(B)+525)=uint16(eh)
ei= *_i32(a,uint32(b)+35)
*_i32(a,uint32(B)+527)=ei
ej=0
*_u8(a,uint32(b)+16)=uint8(ej)
goto s
t:ew=Fn34397(m,b+12)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
au=0
ey=Fn34401(m,b+12,8765670,9332305,au,au)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[242]))
if E==b-564{goto u
}
Y=E+580
Fn34395(m,Y)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
eB=0
*_u8(a,uint32(Y))=uint8(eB)
eC=int32(*_u8(a,uint32(b)+16))
switch eC{case 0:goto u
case 1:goto ah
case 2:goto ai
default:goto b
}
af:gy= *_i64(a,uint32(C)+24)
*_i64(a,uint32(X)+24)=gy
gz= *_i64(a,uint32(C)+16)
*_i64(a,uint32(X)+16)=gz
gA= *_i64(a,uint32(C)+8)
*_i64(a,uint32(X)+8)=gA
gB= *_i64(a,uint32(C))
*_i64(a,uint32(X))=gB
goto t
ag:er= *_i32(a,uint32(b)+40)
*_i32(a,uint32(D)+568)=er
es=2
*_u8(a,uint32(D)+544)=uint8(es)
gw= *_i64(a,uint32(b)+17)
*_i64(a,uint32(D)+545)=gw
gx= *_i64(a,uint32(b)+25)
*_i64(a,uint32(D)+553)=gx
et=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(D)+561)=uint16(et)
eu= *_i32(a,uint32(b)+35)
*_i32(a,uint32(D)+563)=eu
ev=0
*_u8(a,uint32(b)+16)=uint8(ev)
goto t
u:eI=Fn34397(m,b+12)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
aj=0
eK=Fn34401(m,b+12,8652924,9332305,aj,aj)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[242]))
if F==b-600{goto d
}
Z=F+616
Fn34395(m,Z)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN=0
*_u8(a,uint32(Z))=uint8(eN)
eO=int32(*_u8(a,uint32(b)+16))
switch eO{case 0:goto d
case 1:goto A
case 2:goto aj
default:goto b
}
ah:gE= *_i64(a,uint32(C)+24)
*_i64(a,uint32(Y)+24)=gE
gF= *_i64(a,uint32(C)+16)
*_i64(a,uint32(Y)+16)=gF
gG= *_i64(a,uint32(C)+8)
*_i64(a,uint32(Y)+8)=gG
gH= *_i64(a,uint32(C))
*_i64(a,uint32(Y))=gH
goto u
ai:eD= *_i32(a,uint32(b)+40)
*_i32(a,uint32(E)+604)=eD
eE=2
*_u8(a,uint32(E)+580)=uint8(eE)
gC= *_i64(a,uint32(b)+17)
*_i64(a,uint32(E)+581)=gC
gD= *_i64(a,uint32(b)+25)
*_i64(a,uint32(E)+589)=gD
eF=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(E)+597)=uint16(eF)
eG= *_i32(a,uint32(b)+35)
*_i32(a,uint32(E)+599)=eG
eH=0
*_u8(a,uint32(b)+16)=uint8(eH)
goto u
aj:eP= *_i32(a,uint32(b)+40)
*_i32(a,uint32(F)+640)=eP
eQ=2
*_u8(a,uint32(F)+616)=uint8(eQ)
gI= *_i64(a,uint32(b)+17)
*_i64(a,uint32(F)+617)=gI
gJ= *_i64(a,uint32(b)+25)
*_i64(a,uint32(F)+625)=gJ
eR=int32(*_u16(a,uint32(b)+33))
*_u16(a,uint32(F)+633)=uint16(eR)
eS= *_i32(a,uint32(b)+35)
*_i32(a,uint32(F)+635)=eS
eT=0
*_u8(a,uint32(b)+16)=uint8(eT)
goto d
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
