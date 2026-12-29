//go:build !arm64 && !amd64

package p102
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p101"
"unsafe"
)
func Fn2689(m*base.Module,l0 int32)int32{a:=m.M
var u,c9,da,db,g,aS,b,dc,aT,dd,d,de,df,dg,af,B int32
var v,dh,di,aU,dj,dk,aV,aW,aX,s,ag,aY,aZ,dl,a0,dm int32
var a1,dn,do,a2,dp,a3,dq,dr,ds,a4,a5,ah,dt,du,dv,dw int32
var dx,dy,C,a6,dz,a7,dA,a8,dB,dC,e,o,dD,dE,dF,dG int32
var dH,dI,f,dJ,dK,a9,dL,ba,dM,dN,dO,dP,bb,dQ,dR,bc int32
var ai,bd,dS,dT,dU,l,be,bf,bg,aj,bh,bi,bj,bk,bl,D int32
var bm,dV,dW,dX,dY,dZ,d0,d1,d2,d3,bn,ak,d4,bo,d5,d6 int32
var d7,bp,d8,d9,h,t,ea,eb,w,bq,al,br,ec,ed,ee,ef int32
var bs,eg,eh,bt,n,E,bu,am,bv,bw,bx,i,by,bz,x,bA int32
var an,ei,ej,ek,bB,y,q,el,em,en,F,eo,bC,ep,bD,p int32
var ao,ap,eq,bE,er,G,bF,bG,aq,ar,H,as,bH,I,es,et int32
var eu,ev,J,bI,K,bJ,bK,ew,ex,ey,ez,eA,eB,bL,bM,bN int32
var bO,bP,bQ,r,bR,eC,L,bS,bT,eD,bU,eE,bV,eF,at,bW int32
var N,bX,eG,bY,eH,j,bZ,eI,b0,eJ,b1,eK,eL,eM,b2,eN int32
var b3,eO,b4,eP,b5,eQ,eR,eS,eT,b6,b7,O,au,eU,eV,eW int32
var b8,eX,eY,av,b9,aw,eZ,ca,ax,e0,e1,ay,cb,cc,cd,e2 int32
var c,ce,P,e3,e4,e5,cf,Q,az,cg,ch,R,S,ci,e6,e7 int32
var cj,ck,cl,cm,e8,aA,cn,co,e9,cp,T,aB,fa,cq,U,aC int32
var cr,fb,fc,aD,cs,ct,fd,aE,cu,cv,cw,V,fe,ff,cx,aF int32
var aG,W,aH,cy,fg,fh,cz,z,cA,cB,fi,fj,fk,fl,cC,cD int32
var fm,aI,cE,cF,fn,fo,cG,aJ,X,cH,A,cI,aK,fp,cJ,fq int32
var fr,fs,ft,fu,fv,fw,cK,cL,fx,aL,cM,cN,fy,k,cO,Y int32
var fz,fA,fB,cP,Z,aM,cQ,cR,aa,ab,cS,fC,fD,cT,cU,cV int32
var cW,fE,aN,cX,cY,fF,cZ,ac,aO,fG,c0,ad,aP,c1,fH,fI int32
var aQ,c2,c3,fJ,aR,c4,c5,c6,fK,c7,fL,c8,fM,fN,fO,fP int32
var ae int32
var fQ,fR,fS int64
_=eA
u=0
c9=m.G0
da=m.G4
if c9-da<65536{goto u
}
db=m.G0
g=db-16
m.G0=g
aS=0
*_i32(a,uint32(g)+12)=aS
if l0==aS{ae=u
goto i
}
b=Fn11474(m,52)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if b==0{ae=u
goto i
}
aT=0
*_i32(a,uint32(b)+48)=aT
*_i64(a,uint32(b)+40)=0
*_u8(a,uint32(b)+36)=uint8(aT)
dd=m.G0
d=dd-96
m.G0=d
de=Fn2655(m,d- -64,18,l0)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if de<=17{goto v
}
af=int32(*_u8(a,uint32(d)+64))
*_u8(a,uint32(b))=uint8(af)
B=int32(*_u8(a,uint32(d)+65))
*_u8(a,uint32(b)+1)=uint8(B)
v=int32(*_u8(a,uint32(d)+66))
*_u8(a,uint32(b)+2)=uint8(v)
dh=int32(*_u16(a,uint32(d)+67))
*_i32(a,uint32(b)+4)=dh
di=int32(*_u16(a,uint32(d)+69))
*_i32(a,uint32(b)+8)=di
aU=int32(*_u8(a,uint32(d)+71))
*_u8(a,uint32(b)+12)=uint8(aU)
dj=int32(*_u16(a,uint32(d)+72))
*_i32(a,uint32(b)+16)=dj
dk=int32(*_u16(a,uint32(d)+74))
*_i32(a,uint32(b)+20)=dk
aV=int32(*_u16(a,uint32(d)+76))
*_i32(a,uint32(b)+24)=aV
aW=0
*_u8(a,uint32(b)+36)=uint8(aW)
aX=int32(*_u16(a,uint32(d)+78))
*_i32(a,uint32(b)+28)=aX
s=int32(*_u8(a,uint32(d)+80))
*_u8(a,uint32(b)+32)=uint8(s)
ag=int32(*_u8(a,uint32(d)+81))
aY=ag&15
*_u8(a,uint32(b)+33)=uint8(aY)
aZ=1
dl=int32(uint32(ag)>>4)&aZ
*_u8(a,uint32(b)+34)=uint8(dl)
a0= -1
dm=int32(uint32(ag^a0)>>5)&aZ
*_u8(a,uint32(b)+35)=uint8(dm)
if aX!=0{goto w
}
a1=aW
x:if a1==0{goto y
}
if 2<=uint32(B){goto z
}
if 11<uint32(v){goto q
}
a2=int32(1)<<(uint(v)%32)
if a2&514==0{goto A
}
if B!=1{goto j
}
if s!=8{goto j
}
a3=aU-15
if 17<uint32(a3){goto j
}
if int32(1)<<(uint(a3)%32)&131587!=0{goto g
}
j:Fn2709(m,4,9762265,0)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
d:C= -1
k:m.G0=d+96
if C<0{goto B
}
dC=m.G0
e=dC-16
m.G0=e
o= -1
dD= *_i32(a,uint32(b)+24)
dE= *_i32(a,uint32(b)+28)
dF=Fn2686(m,dD,dE)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
if dF!=0{j=o
goto c
}
dH= *_i32(a,uint32(b)+28)
dI= *_i32(a,uint32(b)+24)
f=dH*dI
dJ=Fn2686(m,f,4)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if dJ!=0{j=o
goto c
}
a9=0
*_i32(a,uint32(e)+12)=a9
dL=int32(*_u8(a,uint32(b)+1))
if dL==a9{goto l
}
ba= *_i32(a,uint32(b)+8)
if ba<=0{j=o
goto c
}
dM=Fn2686(m,ba,4)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if dM!=0{j=o
goto c
}
dO=int32(*_u8(a,uint32(b)+12))
dP= *_i32(a,uint32(b)+8)
bb=Fn11474(m,dP<<2)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
*_i32(a,uint32(b)+48)=bb
if bb==0{j=o
goto c
}
dR= *_i32(a,uint32(b)+8)
if dR<=0{goto l
}
bc=int32(uint32(dO+7)>>3)
ai=0
bd=0
C: *_i32(a,uint32(e)+8)=0
dS=Fn2655(m,e+8,bc,l0)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if dS!=bc{goto D
}
l=e+8
be=int32(*_u8(a,uint32(b)+12))
bf=e+12
switch be-15{case 0,1:goto E
default:bn=0
case 9:goto F
case 17:goto G
}
H:ak=bn
r:d4= *_i32(a,uint32(b)+48)
*_i32(a,uint32(d4+ai))=ak
bo=bd+1
d5= *_i32(a,uint32(b)+8)
if bo<d5{ai=ai+4
bd=bo
goto C
}
d6= *_i32(a,uint32(e)+12)
if d6==0{goto l
}
d7=1
*_u8(a,uint32(b)+36)=uint8(d7)
l:bp=Fn11474(m,f<<2)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
*_i32(a,uint32(b)+44)=bp
if bp==0{j=o
goto c
}
d9=int32(*_u8(a,uint32(b)+2))
if 253<=uint32((d9-12)&255){goto I
}
if f<=0{goto m
}
bA=f
an=0
J:ei= *_i32(a,uint32(b)+44)
ej=Fn2691(m,l0,b,ei+an)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
if ej<0{j=o
goto c
}
bB=bA-1
if bB!=0{bA=bB
an=an+4
goto J
}
m:y=m.G0
q=y+ -64
m.G0=q
el=int32(*_u8(a,uint32(b)+36))
if el==0{goto b
}
em= *_i32(a,uint32(l0)+20)
if em==0{goto b
}
en= *_i32(a,uint32(l0)+16)
if en==0{goto b
}
F=Fn2657(m,l0)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if F<0{goto b
}
bC=Fn2648(m,l0)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if bC== -1{goto b
}
*_u8(a,uint32(q)+32)=uint8(bC)
bD=1
p=2
ao=bD
ap=y+ -32|bD
K:eq=base.I32_div_u_s(ao,int32(26))
bE=Fn2648(m,l0)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if bE== -1{goto L
}
*_u8(a,uint32(eq*-26+q+p+31))=uint8(bE)
G=1
bF=p+G
if bF!=G{p=bF
ao=ao+G
ap=ap+G
goto K
}
b:m.G0=q- -64
j=1
c:m.G0=e+16
if j<0{goto M
}
eL= *_i32(a,uint32(b)+24)
eM= *_i32(a,uint32(b)+28)
b2=Fn2712(m,eL,eM)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
*_i32(a,uint32(g)+12)=b2
if b2==0{goto N
}
eR=int32(*_u8(a,uint32(b)+36))
if eR!=0{goto O
}
P:b6= *_i32(a,uint32(b)+28)
if 0<b6{goto Q
}
R:cd=int32(*_u8(a,uint32(b)+34))
e2=int32(*_u8(a,uint32(b)+35))
if e2!=0{goto S
}
if cd&255==0{goto e
}
k= *_i32(a,uint32(g)+12)
cO=0
Y= *_i32(a,uint32(k)+8)
fz= *_i32(a,uint32(k)+uint32(_consts[0]))
if fz!=0{goto T
}
if Y<=0{goto e
}
fF= *_i32(a,uint32(k)+4)
cZ=Y
ac=fF
aO=cO
U:if 2<=ac{goto V
}
aR=cZ
c4=ac
W:c5=aO+1
if c5<aR{cZ=aR
ac=c4
aO=c5
goto U
}
e:c6= *_i32(a,uint32(b)+40)
if c6!=0{goto X
}
Y:c7= *_i32(a,uint32(b)+44)
if c7!=0{goto Z
}
aa:c8= *_i32(a,uint32(b)+48)
if c8!=0{goto ab
}
s:Fn11415(m,b)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
fO= *_i32(a,uint32(g)+12)
ae=fO
i:m.G0=g+16
return ae
u:base.Wasm_trap_unreachable()
for{}
a:return 0
v:Fn2708(m,8678617,0)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto d
w:a1=aV
goto x
y:Fn2708(m,9730808,0)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
C=a0
goto k
z: *_i32(a,uint32(d))=B
Fn2709(m,4,9724326,d)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto d
g:a4=0
*_i32(a,uint32(b)+40)=a4
a5=1
if af==a4{C=a5
goto k
}
ah=Fn11474(m,af)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
*_i32(a,uint32(b)+40)=ah
if ah==0{goto d
}
du=int32(*_u8(a,uint32(b)))
dv=Fn2655(m,ah,du,l0)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
dx=int32(*_u8(a,uint32(b)))
if dv==dx{C=a5
goto k
}
Fn2708(m,8494147,0)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
goto d
q: *_i32(a,uint32(d)+16)=v
Fn2709(m,4,9724365,d+16)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
goto d
ac:switch s-16{case 0,8:goto g
default:case 16:goto ad
}
ae: *_i32(a,uint32(d)+32)=s
Fn2709(m,4,9724246,d+32)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
goto d
A:if a2&1028!=0{goto ac
}
if int32(1)<<(uint(v)%32)&2056==0{goto q
}
if s==8{goto g
}
*_i32(a,uint32(d)+48)=s
Fn2709(m,4,9724286,d+48)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
goto d
ad:if aY==8{goto g
}
goto ae
f:Fn11415(m,b)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
ae=u
goto i
B:a6= *_i32(a,uint32(b)+40)
if a6!=0{goto af
}
ag:a7= *_i32(a,uint32(b)+44)
if a7!=0{goto ah
}
ai:a8= *_i32(a,uint32(b)+48)
if a8==0{goto f
}
Fn11415(m,a8)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
goto f
af:Fn11415(m,a6)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
goto ag
ah:Fn11415(m,a7)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
goto ai
D:Fn2708(m,9773852,0)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
j=o
goto c
G: *_i32(a,uint32(bf))=1
d0=int32(*_u8(a,uint32(l)))
d1=int32(*_u8(a,uint32(l)+3))
d2=int32(*_u8(a,uint32(l)+2))
d3=int32(*_u8(a,uint32(l)+1))
bn=d0|((d1^-1)&254<<23|d2<<16|d3<<8)
goto H
F:dX=int32(*_u8(a,uint32(l)))
dY=int32(*_u8(a,uint32(l)+1))
dZ=int32(*_u8(a,uint32(l)+2))
ak=dX|(dY<<8|dZ<<16)
goto r
E:bg=int32(*_u8(a,uint32(l)))
aj=int32(*_u8(a,uint32(l)+1))
bh=31
bi=base.I32_div_u_s(int32(uint32(aj)>>2)&bh*255,bh)
if be==32{goto aj
}
bl=bi<<16
ak:D=31
bm=255
dV=base.I32_div_u_s(int32(uint32(bg|aj<<8)>>5)&D*bm,D)
dW=base.I32_div_u_s(bg&D*bm,D)
ak=bl+dV<<8+dW
goto r
aj: *_i32(a,uint32(bf))=1
bj=0
if bj<=base.I32_extend8_s(aj){goto al
}
bk=bj
am:bl=bi<<16+bk
goto ak
al:bk=2130706432
goto am
h:j= -1
goto c
I:if f<=0{goto m
}
h=0
an:t=Fn2648(m,l0)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if t== -1{goto ao
}
w=t& -129
if f-h<=w{goto h
}
if t&128==0{goto ap
}
eg=Fn2691(m,l0,b,e+4)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
if eg<0{goto h
}
if t<0{x=h
goto n
}
bt= *_i32(a,uint32(b)+44)
n= *_i32(a,uint32(e)+4)
E=(t+1)&7
if E!=0{goto aq
}
bw=h
ar:if 7<=uint32(w){goto as
}
at:x=h+w+1
n:if x<f{h=x
goto an
}
goto m
ao:Fn2708(m,9774041,0)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
goto h
ap:if t<0{x=h
goto n
}
bq=w+1
al=h<<2
br=bq
au:ec=Fn2691(m,l0,b,e+4)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
if ec<0{goto h
}
ee= *_i32(a,uint32(b)+44)
ef= *_i32(a,uint32(e)+4)
*_i32(a,uint32(ee+al))=ef
bs=br-1
if bs!=0{al=al+4
br=bs
goto au
}
x=bq+h
goto n
aq:bu=E
am=bt+h<<2
av: *_i32(a,uint32(am))=n
bv=bu-1
if bv!=0{bu=bv
am=am+4
goto av
}
bw=h+E
goto ar
as:bx=w-E+1
i=bt+bw<<2
aw: *_i32(a,uint32(i))=n
*_i32(a,uint32(i+28))=n
*_i32(a,uint32(i+24))=n
*_i32(a,uint32(i+20))=n
*_i32(a,uint32(i+16))=n
*_i32(a,uint32(i+12))=n
by=8
*_i32(a,uint32(i+by))=n
*_i32(a,uint32(i+4))=n
bz=bx-by
if bz!=0{bx=bz
i=i+32
goto aw
}
goto at
L:bG=p-2
if uint32(bG)<25{goto b
}
aq=p-1
ar=y+ -32+p
H=0
as=p
ax:bH=q+H
I=26
es=base.I32_div_u_s(as,I)
et=int32(*_u8(a,uint32(ar+es*-26)))
*_u8(a,uint32(bH+1))=uint8(et)
eu=base.I32_div_u_s(aq,I)
ev=int32(*_u8(a,uint32(ap+(H-eu*I))))
*_u8(a,uint32(bH))=uint8(ev)
J=2
bI=H+J
if bI!=I{aq=aq+J
ar=ar+J
H=bI
as=as+J
goto ax
}
fQ= *_i64(a,uint32(q)+8)
fR= *_i64(a,uint32(y+-48))
fS=int64(*_u16(a,uint32(y+-40)))
if fQ^5283647422714958420|(fR^4993446653322939983)|(fS^46)!=0{goto b
}
K= *_i32(a,uint32(q))
if K==0{goto b
}
if uint32(K)<uint32(F){goto b
}
if 2147483153<uint32(K){goto b
}
if uint32(F^2147483647)<=uint32(bG){goto b
}
bJ=K+494
bK=p+F
if uint32(bK-27)<=uint32(bJ){goto b
}
ew=Fn2656(m,l0,bJ)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
if ew==0{goto b
}
ey=Fn2648(m,l0)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
eA=Fn2656(m,l0,bK-1)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
bL=1
bM=ey+bL
if bL<<(uint(bM)%32)&49!=0{goto ay
}
bN=0
az:if bN!=0{goto b
}
if f<=0{goto t
}
bO=f&3
bP= *_i32(a,uint32(b)+44)
bQ=0
if 4<=uint32(f){goto aA
}
bW=bQ
aB:N=bP+bW<<2
bX=bO
aC:eG= *_i32(a,uint32(N))
*_i32(a,uint32(N))=eG&16777215
bY=bX-1
if bY!=0{N=N+4
bX=bY
goto aC
}
t:eH=0
*_u8(a,uint32(b)+36)=uint8(eH)
goto b
ay:bN=base.B2i32(uint32(bM)<=5)
goto az
aA:r=bP
bR=bQ
aD:eC= *_i32(a,uint32(r))
L=16777215
*_i32(a,uint32(r))=eC&L
bS=4
bT=r+bS
eD= *_i32(a,uint32(bT))
*_i32(a,uint32(bT))=eD&L
bU=r+8
eE= *_i32(a,uint32(bU))
*_i32(a,uint32(bU))=eE&L
bV=r+12
eF= *_i32(a,uint32(bV))
*_i32(a,uint32(bV))=eF&L
at=bR+bS
if f&2147483644!=at{r=r+16
bR=at
goto aD
}
if bO==0{goto t
}
bW=at
goto aB
M:bZ= *_i32(a,uint32(b)+40)
if bZ!=0{goto aE
}
aF:b0= *_i32(a,uint32(b)+44)
if b0!=0{goto aG
}
aH:b1= *_i32(a,uint32(b)+48)
if b1==0{goto f
}
Fn11415(m,b1)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
goto f
aE:Fn11415(m,bZ)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
goto aF
aG:Fn11415(m,b0)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
goto aH
N:b3= *_i32(a,uint32(b)+40)
if b3!=0{goto aI
}
aJ:b4= *_i32(a,uint32(b)+44)
if b4!=0{goto aK
}
aL:b5= *_i32(a,uint32(b)+48)
if b5==0{goto f
}
Fn11415(m,b5)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
goto f
aI:Fn11415(m,b3)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
goto aJ
aK:Fn11415(m,b4)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
goto aL
O:eS= *_i32(a,uint32(g)+12)
*_i32(a,uint32(eS)+uint32(_consts[1]))=0
eT= *_i32(a,uint32(g)+12)
*_i32(a,uint32(eT)+uint32(_consts[2]))=1
goto P
Q:b7=b6
O=u
au=u
aM:eU= *_i32(a,uint32(g)+12)
eV= *_i32(a,uint32(b)+24)
if 0<eV{goto aN
}
ay=b7
cb=O
aO:cc=au+1
if cc<ay{b7=ay
O=cb
au=cc
goto aM
}
goto R
aN:eW= *_i32(a,uint32(b)+44)
b8=2
eX= *_i32(a,uint32(eU)+uint32(_consts[3]))
eY= *_i32(a,uint32(eX+au<<(uint(b8)%32)))
av=eW+O<<(uint(b8)%32)
b9=0
aw=eY
aP:eZ= *_i32(a,uint32(av))
*_i32(a,uint32(aw))=eZ
ca=4
ax=b9+1
e0= *_i32(a,uint32(b)+24)
if ax<e0{av=av+ca
b9=ax
aw=aw+ca
goto aP
}
e1= *_i32(a,uint32(b)+28)
ay=e1
cb=ax+O
goto aO
S:c= *_i32(a,uint32(g)+12)
if cd&255!=0{goto aQ
}
cw=0
V= *_i32(a,uint32(c)+8)
fe= *_i32(a,uint32(c)+uint32(_consts[0]))
if fe!=0{goto aR
}
if V<2{goto o
}
fo= *_i32(a,uint32(c)+4)
cG=V
aJ=fo
X=cw
aS:if 0<aJ{goto aT
}
aL=cG
cM=aJ
aU:cN=X+1
fy=base.I32_div_s(aL,int32(2))
if cN<fy{cG=aL
aJ=cM
X=cN
goto aS
}
o:goto e
aQ:ce=0
Fn2696(m,c)
a=m.M
P= *_i32(a,uint32(c)+8)
e3= *_i32(a,uint32(c)+uint32(_consts[0]))
if e3!=0{goto aV
}
if P<=0{goto p
}
e9= *_i32(a,uint32(c)+4)
cp=P
T=e9
aB=ce
aW:if 2<=T{goto aX
}
aE=cp
cu=T
aY:cv=aB+1
if cv<aE{cp=aE
T=cu
aB=cv
goto aW
}
p:goto e
aV:if P<=0{goto p
}
e4= *_i32(a,uint32(c)+4)
e5= *_i32(a,uint32(c)+uint32(_consts[3]))
cf=P
Q=e4
az=ce
aZ:if 2<=Q{goto a0
}
aA=cf
cn=Q
a1:co=az+1
if co<aA{cf=aA
Q=cn
az=co
goto aZ
}
goto p
a0:cg=2
ch= *_i32(a,uint32(e5+az<<(uint(cg)%32)))
R=ch
S=ch+Q<<(uint(cg)%32)-4
ci=0
a2:e6= *_i32(a,uint32(R))
e7= *_i32(a,uint32(S))
*_i32(a,uint32(R))=e7
*_i32(a,uint32(S))=e6
cj=4
ck=1
cl=ci+ck
cm= *_i32(a,uint32(c)+4)
if cl<cm>>(uint(ck)%32){R=R+cj
S=S-cj
ci=cl
goto a2
}
e8= *_i32(a,uint32(c)+8)
aA=e8
cn=cm
goto a1
aX:fa= *_i32(a,uint32(c))
cq= *_i32(a,uint32(fa+aB<<2))
U=cq+T-1
aC=0
a3:cr=aC+cq
fb=int32(*_u8(a,uint32(cr)))
fc=int32(*_u8(a,uint32(U)))
*_u8(a,uint32(cr))=uint8(fc)
*_u8(a,uint32(U))=uint8(fb)
aD=1
cs=aC+aD
ct= *_i32(a,uint32(c)+4)
if cs<ct>>(uint(aD)%32){U=U-aD
aC=cs
goto a3
}
fd= *_i32(a,uint32(c)+8)
aE=fd
cu=ct
goto aY
aR:if V<2{goto o
}
ff= *_i32(a,uint32(c)+4)
cx= *_i32(a,uint32(c)+uint32(_consts[3]))
aF=V
aG=ff
W=cw
a4:if 0<aG{goto a5
}
aI=aF
cE=aG
a6:cF=W+1
fn=base.I32_div_s(aI,int32(2))
if cF<fn{aF=aI
aG=cE
W=cF
goto a4
}
goto o
a5:aH=2
cy=cx+(W^-1)<<(uint(aH)%32)
fg= *_i32(a,uint32(cy+aF<<(uint(aH)%32)))
fh= *_i32(a,uint32(cx+W<<(uint(aH)%32)))
cz=0
z=cz
cA=cz
a7:cB=z+fh
fi= *_i32(a,uint32(cB))
fj= *_i32(a,uint32(c)+8)
fk= *_i32(a,uint32(cy+fj<<2))
fl= *_i32(a,uint32(fk+z))
*_i32(a,uint32(cB))=fl
*_i32(a,uint32(z+fg))=fi
cC=cA+1
cD= *_i32(a,uint32(c)+4)
if cC<cD{z=z+4
cA=cC
goto a7
}
fm= *_i32(a,uint32(c)+8)
aI=fm
cE=cD
goto a6
aT:cH=(X^ -1)<<2
A=0
a8:cI= *_i32(a,uint32(c))
aK=2
fp= *_i32(a,uint32(cI+X<<(uint(aK)%32)))
cJ=fp+A
fq=int32(*_u8(a,uint32(cJ)))
fr= *_i32(a,uint32(c)+8)
fs= *_i32(a,uint32(cI+fr<<(uint(aK)%32)+cH))
ft=int32(*_u8(a,uint32(fs+A)))
*_u8(a,uint32(cJ))=uint8(ft)
fu= *_i32(a,uint32(c))
fv= *_i32(a,uint32(c)+8)
fw= *_i32(a,uint32(fu+fv<<(uint(aK)%32)+cH))
*_u8(a,uint32(fw+A))=uint8(fq)
cK=A+1
cL= *_i32(a,uint32(c)+4)
if cK<cL{A=cK
goto a8
}
fx= *_i32(a,uint32(c)+8)
aL=fx
cM=cL
goto aU
T:if Y<=0{goto e
}
fA= *_i32(a,uint32(k)+4)
fB= *_i32(a,uint32(k)+uint32(_consts[3]))
cP=Y
Z=fA
aM=cO
a9:if 2<=Z{goto ba
}
aN=cP
cX=Z
bb:cY=aM+1
if cY<aN{cP=aN
Z=cX
aM=cY
goto a9
}
goto e
ba:cQ=2
cR= *_i32(a,uint32(fB+aM<<(uint(cQ)%32)))
aa=cR
ab=cR+Z<<(uint(cQ)%32)-4
cS=0
bc:fC= *_i32(a,uint32(aa))
fD= *_i32(a,uint32(ab))
*_i32(a,uint32(aa))=fD
*_i32(a,uint32(ab))=fC
cT=4
cU=1
cV=cS+cU
cW= *_i32(a,uint32(k)+4)
if cV<cW>>(uint(cU)%32){aa=aa+cT
ab=ab-cT
cS=cV
goto bc
}
fE= *_i32(a,uint32(k)+8)
aN=fE
cX=cW
goto bb
V:fG= *_i32(a,uint32(k))
c0= *_i32(a,uint32(fG+aO<<2))
ad=c0+ac-1
aP=0
bd:c1=aP+c0
fH=int32(*_u8(a,uint32(c1)))
fI=int32(*_u8(a,uint32(ad)))
*_u8(a,uint32(c1))=uint8(fI)
*_u8(a,uint32(ad))=uint8(fH)
aQ=1
c2=aP+aQ
c3= *_i32(a,uint32(k)+4)
if c2<c3>>(uint(aQ)%32){ad=ad-aQ
aP=c2
goto bd
}
fJ= *_i32(a,uint32(k)+8)
aR=fJ
c4=c3
goto W
X:Fn11415(m,c6)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
goto Y
Z:Fn11415(m,c7)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
goto aa
ab:Fn11415(m,c8)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
goto s
goto s
}
func Fn3529(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,cj,c,ck,U,cl,aB,G,cm,V,cn,aC,aD,co,aE,cp int32
var H,aF,cq,W,aG,aH,aI,aJ,aK,aL,cr,I,X,aM,aN,aO int32
var cs,aP,J,ct,cu,aQ,f,K,cv,aR,cw,cx,Y,r,cy,cz int32
var cA,cB,cC,cD,s,aS,cE,aT,e,cF,aU,cG,cH,g,t,aV int32
var aW,aX,cI,aY,L,Z,cJ,aa,aZ,a0,cK,a1,a2,a3,a4,cL int32
var ab,cM,ac,a5,a6,cN,a7,a8,a9,cO,ba,bb,N,ad,bc,u int32
var bd,be,bf,cP,bg,cQ,ae,bh,bi,cR,bj,cS,cT,h,bk,bl int32
var bm,af,bn,bo,d,cU,cV,cW,cX,bp,cY,ag,cZ,c0,bq,c1 int32
var c2,ah,br,bs,c3,bt,O,ai,bu,v,bv,bw,bx,c4,c5,by int32
var c6,c7,bz,c8,bA,bB,c9,aj,bC,bD,da,bE,bF,ak,i,db int32
var dc,dd,de,df,dg,dh,bG,di,al,am,bH,bI,dj,bJ,j,l int32
var an,w,bK,dk,k,dl,ao,P,ap,bL,x,bM,bN,bO,dm,dn int32
var do,dp,bP,dq,dr,bQ,ds,aq,bR,bS,dt,bT,bU,bV,Q,bW int32
var y,du,bX,bY,ar,o,as,z,bZ,at,b0,b1,R,S,b2,b3 int32
var dv,b4,dw,au,A,B,dx,b5,dy,dz,av,b6,b7,dA,b8,b9 int32
var T,ca,cb,dB,aw,ax,cc,cd,dC,ce,b,dD,dE,dF,dG,dH int32
var cf,dI,dJ,dK,dL,ay,dM,cg,dN,ch,C,D,E,F,dO int32
var p,q,ci,az,aA int64
_=cy
n=0
cj=m.G0
c=cj-16
m.G0=c
Fn3096(m,n)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
U= *_i32(a,uint32(l0)+28)
if uint32(U-5)<=4294967292{goto C
}
aB=l0+48
G=9
cm=int32(*_u8(a,uint32(l0)+56))
if cm!=7{goto D
}
V=l0- -64
cn=int32(*_u8(a,uint32(l0)+72))
if cn!=6{goto E
}
aE= *_i32(a,uint32(V))
if aE!=0{H=aE
goto l
}
cp= *_i32(a,16)
W=cp
aG=0
F:if U==2{goto G
}
aH=int32(*_u8(a,uint32(l0)+88))
if aH==3{I=1
goto m
}
aI=2
if aH!=aI{goto H
}
I=0
m:if U!=4{goto n
}
X=l0+96
aM=int32(*_u8(a,uint32(l0)+104))
if aM!=6{goto I
}
aP= *_i32(a,uint32(X))
if aP!=0{J=aP
goto o
}
n:f=0
K=I
p:if W!=0{goto J
}
if f!=0{goto K
}
aR=Fn3107(m)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx=Fn37997(m,aR)
a=m.M
Y=cx
r=aR
q:if 157<=uint32(Y){goto L
}
s= *_i32(a,uint32(aB))
if s!=0{goto M
}
N: *_i32(a,uint32(l1)+8)=6
cE= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(l1))=cE
c:m.G0=c+16
return
a:return
d:Fn11503(m,E,F,0,D,C)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto c
C:Fn11502(m,2,4)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
C=n
D=n
E=1
F=n
goto d
D:C=aB
D=6
E=G
F=1
goto d
r:C=V
D=16
E=G
F=ch
goto d
l:aF= *_i32(a,uint32(H)+16)
cq=Fn37997(m,H+20)
a=m.M
if aF==cq{W=aF
aG=H
goto F
}
ch=2
goto r
E:aC=2
aD=Fn11520(m,V,aC)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if aD!=0{H=aD
goto l
}
ch=aC
goto r
G:f=n
K=n
goto p
H:aJ=3
aK=l0+80
aL=Fn11523(m,aK,aJ)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if aL!=2{I=base.B2i32(aL!=0)
goto m
}
C=aK
D=aI
E=G
F=aJ
goto d
s:C=X
D=17
E=G
F=aQ
goto d
o:ct= *_i32(a,uint32(J)+16)
cu=Fn37997(m,J+20)
a=m.M
if ct==cu{f=J
K=I
goto p
}
aQ=4
goto s
I:if aM==1{goto n
}
aN=4
aO=Fn11520(m,X,aN)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if aO==0{aQ=aN
goto s
}
J=aO
goto o
J:Y=W
r=aG+20
goto q
K:cv= *_i32(a,uint32(f)+16)
Y=cv
r=f+20
goto q
L: *_i32(a,uint32(c))=156
cy=Fn13850(m,c+8,0,8553833,c)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA= *_i32(a,uint32(c)+8)
Fn3101(m,1,cA)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC= *_i32(a,uint32(c)+8)
Fn11415(m,cC)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto c
O: *_i32(a,uint32(c)+12)=0
aT=1
e=Fn11470(m,aS<<(uint(aT)%32),4)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
aU= *_i32(a,uint32(s)+20)
if aU!=0{goto P
}
bl=0
if K!=0{bm=bl
goto t
}
j=bl
l=0
an=aT
w=r
u:bK=1
dk=Fn37997(m,w)
a=m.M
k=Fn11470(m,bK,dk+bK)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
ao=int32(*_u8(a,uint32(w)))
if ao!=0{goto Q
}
R:if l==0{goto g
}
do=int32(*_u8(a,uint32(l)+4))
if do&64!=0{goto g
}
dp= *_i32(a,uint32(l))
bP=dp-1
*_i32(a,uint32(l))=bP
if bP!=0{goto g
}
Fn11415(m,l)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
g:if ao==0{goto S
}
bU=Fn37997(m,k)
a=m.M
if bU==0{goto e
}
p=base.I64_extend_i32_u(bU)
T:if base.B2i32(j<=0)==0{goto U
}
V:if p==0{goto e
}
T=k-3+base.I32_wrap_i64(p)
q=p
W:ca=int32(*_u8(a,uint32(T+2)))
switch ca-45{case 0,19:goto v
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto X
default:}
if ca==95{goto v
}
X:if base.B2i32(q<2)==0{T=T-1
q=q-1
goto W
}
e:Fn11415(m,k)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
aw=0
if j<=aw{b=aw
goto b
}
ax=e
cc=j
Y:cd= *_i32(a,uint32(ax))
if cd!=0{goto Z
}
aa:ce=cc-1
if ce!=0{ax=ax+8
cc=ce
goto Y
}
b=aw
b:Fn11415(m,e)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE= *(*int32)(unsafe.Add(a,_consts[5]))
if dE!=0{goto c
}
dF= *(*int32)(unsafe.Add(a,_consts[6]))
if 0<dF{goto ab
}
if b!=0{goto ac
}
ad:if f==0{goto ae
}
dK=int32(*_u8(a,uint32(f)+4))
if dK&64==0{goto af
}
ag:ay=f
ah: *_i32(a,uint32(l1))=ay
dM= *_i32(a,uint32(ay)+4)
if dM&64!=0{goto ai
}
cg=262
aj: *_i32(a,uint32(l1)+8)=cg
goto c
M:aS= *_i32(a,uint32(s)+24)
if aS!=0{goto O
}
goto N
w:i=Fn3508(m,r,8872902,c+12,0)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if i==0{goto x
}
dc= *_i32(a,uint32(c)+12)
if dc!=1{goto x
}
dd=int32(*_u8(a,uint32(i)+20))
if dd!=0{goto ak
}
Fn3101(m,1,8960191)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
al:dg=int32(*_u8(a,uint32(i)+4))
if dg&64!=0{goto h
}
dh= *_i32(a,uint32(i))
bG=dh-1
*_i32(a,uint32(i))=bG
if bG!=0{goto h
}
Fn11415(m,i)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
h:al=0
if bF==al{b=al
goto b
}
am=e
bH=ak
am:bI= *_i32(a,uint32(am))
if bI!=0{goto an
}
ao:bJ=bH-1
if bJ!=0{am=am+8
bH=bJ
goto am
}
b=al
goto b
ap:af=0
aq:bn=e+af<<3
bo= *_i32(a,uint32(bn))
d=Fn3508(m,bo,8872902,c+12,0)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if d==0{goto y
}
cV= *_i32(a,uint32(c)+12)
if cV!=1{goto y
}
cW=int32(*_u8(a,uint32(d)+20))
if cW==0{goto z
}
cX= *_i32(a,uint32(d)+16)
bp=Fn11463(m,bo,cX+1)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
*_i32(a,uint32(bn))=bp
ag=int32(*_u8(a,uint32(d)+20))
if ag!=0{goto ar
}
by=0
as: *_i32(a,uint32(c)+12)=by
c6=int32(*_u8(a,uint32(d)+4))
if c6&64!=0{goto A
}
c7= *_i32(a,uint32(d))
bz=c7-1
*_i32(a,uint32(d))=bz
if bz!=0{goto A
}
Fn11415(m,d)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
A:if ag!=0{goto at
}
Fn3101(m,1,8861889)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
aj=e
bC=h
au:bD= *_i32(a,uint32(aj))
if bD!=0{goto av
}
aw:bE=bC-1
if bE!=0{aj=aj+8
bC=bE
goto au
}
b=0
goto b
t:bF=0
ak=bm
goto w
ax:if 0<h{goto ap
}
bm=h
goto t
P:cG= *_i32(a,uint32(s)+8)
cH= *_i32(a,uint32(s)+16)
g=0
t=cH
aV=aU
ay:aW=int32(*_u8(a,uint32(t)+8))
switch aW{case 0:h=g
goto B
default:aY=aW
L=t
case 10:goto az
}
aA:if aY&255!=6{goto aB
}
a2= *_i32(a,uint32(L))
a3= *_i32(a,uint32(a2)+16)
a4=a2+20
cL=Fn37997(m,a4)
a=m.M
if a3!=cL{goto aC
}
a8=e+g<<3
a9=Fn11472(m,a4,a3)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
*_i32(a,uint32(a8))=a9
ba= *_i32(a,uint32(L))
bb=int32(*_u8(a,uint32(ba)+20))
if bb!=0{goto aD
}
bg=0
Fn3101(m,1,8861889)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if g<0{b=bg
goto b
}
ae=e
bh=g+1
aE:bi= *_i32(a,uint32(ae))
if bi!=0{goto aF
}
aG:bj=bh-1
if bj!=0{ae=ae+8
bh=bj
goto aE
}
b=bg
goto b
aH:if K!=0{goto ax
}
j=h
l=0
an=1
w=r
goto u
B:bk=aV-1
if bk!=0{g=h
t=t+(32-cG<<2&16)
aV=bk
goto ay
}
goto aH
az:aX= *_i32(a,uint32(t))
cI=int32(*_u8(a,uint32(aX)+16))
aY=cI
L=aX+8
goto aA
aB:Z=0
Fn11510(m,2,8580262,Z)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if g<=0{b=Z
goto b
}
aa=e
aZ=g
aI:a0= *_i32(a,uint32(aa))
if a0!=0{goto aJ
}
aK:a1=aZ-1
if a1!=0{aa=aa+8
aZ=a1
goto aI
}
b=Z
goto b
aJ:Fn11415(m,a0)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto aK
aC:ab=0
Fn11511(m,2,8582139,ab)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if g<=0{b=ab
goto b
}
ac=e
a5=g
aL:a6= *_i32(a,uint32(ac))
if a6!=0{goto aM
}
aN:a7=a5-1
if a7!=0{ac=ac+8
a5=a7
goto aL
}
b=ab
goto b
aM:Fn11415(m,a6)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto aN
aO:cS=0
*_u8(a,uint32(N))=uint8(cS)
*_i32(a,uint32(c)+12)=1
cT= *_i32(a,uint32(L))
*_i32(a,uint32(a8+4))=cT+20
h=g+1
goto B
aD:N=a9
ad=ba+21
bc=bb
aP:u=bc&255
if u!=45{goto aQ
}
be=95
aR: *_u8(a,uint32(N))=uint8(be)
bf=1
cP=int32(*_u8(a,uint32(ad)))
N=N+bf
ad=ad+bf
bc=cP
goto aP
aQ:if u==0{goto aO
}
if uint32(u-65)<26{goto aS
}
bd=u
aT:be=bd
goto aR
aS:bd=u|32
goto aT
aF:Fn11415(m,bi)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto aG
ar:O=bp
ai=d+21
bu=ag
aU:v=bu&255
if v!=45{goto aV
}
bw=95
aW: *_u8(a,uint32(O))=uint8(bw)
bx=1
c4=int32(*_u8(a,uint32(ai)))
O=O+bx
ai=ai+bx
bu=c4
goto aU
f:Fn3101(m,1,8861889)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
ah=e
br=h
aX:bs= *_i32(a,uint32(ah))
if bs!=0{goto aY
}
aZ:bt=br-1
if bt!=0{ah=ah+8
br=bt
goto aX
}
b=0
goto b
z:cZ=int32(*_u8(a,uint32(d)+4))
if cZ&64!=0{goto f
}
c0= *_i32(a,uint32(d))
bq=c0-1
*_i32(a,uint32(d))=bq
if bq!=0{goto f
}
Fn11415(m,d)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto f
y:if d==0{goto f
}
goto z
aY:Fn11415(m,bs)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
goto aZ
a0:c5=0
*_u8(a,uint32(O))=uint8(c5)
by=1
goto as
aV:if v==0{goto a0
}
if uint32(v-65)<26{goto a1
}
bv=v
a2:bw=bv
goto aW
a1:bv=v|32
goto a2
at:bA=1
bB=af+bA
if bB==h{bF=bA
ak=h
goto w
}
af=bB
goto aq
av:Fn11415(m,bD)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
goto aw
x:Fn3101(m,1,8960191)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if i==0{goto h
}
goto al
ak:j=ak
l=i
an=0
w=i+20
goto u
an:Fn11415(m,bI)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
goto ao
Q:P=k
ap=w+1
bL=ao
a3:x=bL&255
if x!=45{goto a4
}
bN=95
a5: *_u8(a,uint32(P))=uint8(bN)
bO=1
dm=int32(*_u8(a,uint32(ap)))
P=P+bO
ap=ap+bO
bL=dm
goto a3
a6:dn=0
*_u8(a,uint32(P))=uint8(dn)
goto R
a4:if x==0{goto a6
}
if uint32(x-65)<26{goto a7
}
bM=x
a8:bN=bM
goto a5
a7:bM=x|32
goto a8
S:Fn11415(m,k)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
bQ=0
Fn3101(m,1,8861889)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if j<=0{b=bQ
goto b
}
aq=e
bR=j
a9:bS= *_i32(a,uint32(aq))
if bS!=0{goto ba
}
bb:bT=bR-1
if bT!=0{aq=aq+8
bR=bT
goto a9
}
b=bQ
goto b
ba:Fn11415(m,bS)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
goto bb
U:bV=base.I32_wrap_i64(p)
Q=e
bW=j
bc:y= *_i32(a,uint32(Q))
if y==0{goto i
}
du=Fn37997(m,y)
a=m.M
if p!=base.I64_extend_i32_u(du){goto i
}
if bV==0{goto bd
}
bX=int32(*_u8(a,uint32(k)))
if bX==0{goto be
}
bY=1
ar=k+bY
o=y
as=bV-bY
z=bX
bf:bZ=int32(*_u8(a,uint32(o)))
if z!=bZ{R=o
S=z
goto j
}
if bZ==0{R=o
S=z
goto j
}
if as==0{R=o
S=z
goto j
}
at=1
b0=o+at
b1=int32(*_u8(a,uint32(ar)))
if b1!=0{ar=ar+at
o=b0
as=as-at
z=b1
goto bf
}
R=b0
S=0
j:b2=R
b3=S
bg:dv=int32(*_u8(a,uint32(b2)))
b4=b3-dv
bh:if b4!=0{goto i
}
if an!=0{goto bi
}
au=y
bj:A=Fn37997(m,au)
a=m.M
B=Fn11462(m,(A+28)&-8)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
*_i32(a,uint32(B)+16)=A
*_i64(a,uint32(B)+8)=0
*_i64(a,uint32(B))=94489280513
b5=B+20
if A!=0{goto bk
}
bl:dy=0
*_u8(a,uint32(A+b5))=uint8(dy)
Fn11415(m,k)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
av=e
b6=j
bm:b7= *_i32(a,uint32(av))
if b7!=0{goto bn
}
bo:b8=b6-1
if b8!=0{av=av+8
b6=b8
goto bm
}
b=B
goto b
i:b9=bW-1
if b9!=0{Q=Q+8
bW=b9
goto bc
}
goto V
bd:b4=0
goto bh
be:b2=y
b3=0
goto bg
bi:dw= *_i32(a,uint32(Q+4))
au=dw
goto bj
bk:base.MemoryCopy(m,b5,au,A)
goto bl
bn:Fn11415(m,b7)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
goto bo
bp:ci=q-1
if 3<=uint64(q){goto bq
}
az=ci
br:if az==0{goto e
}
aA=az
bs:if 0<aA{p=aA
goto T
}
goto e
v:goto bp
bq:cb=int32(*_u8(a,uint32(T)))
if base.B2i32(cb!=45)&base.B2i32(cb!=95)!=0{aA=ci
goto bs
}
az=q-3
goto br
Z:Fn11415(m,cd)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
goto aa
ab:if b==0{goto k
}
dG=int32(*_u8(a,uint32(b)+4))
if dG&64!=0{goto k
}
dH= *_i32(a,uint32(b))
cf=dH-1
*_i32(a,uint32(b))=cf
if cf!=0{goto k
}
Fn11415(m,b)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
k: *_i32(a,uint32(l1)+8)=1
goto c
ae: *_i32(a,uint32(l1)+8)=6
dN= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(l1))=dN
goto c
ac:dJ=int32(*_u8(a,uint32(b)+20))
if dJ!=0{ay=b
goto ah
}
goto ad
af:dL= *_i32(a,uint32(f))
*_i32(a,uint32(f))=dL+1
goto ag
ai:cg=6
goto aj
}
func Fn5216(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bB,b,bC,af,bD,P,ag,bE,bF,ah,bG,Q,j,bH,bI,ai int32
var bJ,bK,k,bL,E,bM,bN,aj,bO,bP,bQ,y,bR,ak,bS,al int32
var bT,am,bU,an,ao,bV,bW,bX,ap,bY,bZ,b0,aq,b1,ar,b2 int32
var b3,as,b4,l,at,b5,e,R,au,b6,b7,av,b8,S,n,b9 int32
var ca,aw,cb,cc,o,cd,F,ce,cf,ax,cg,ch,ci,z,cj,ay int32
var ck,az,cl,aA,cm,aB,aC,cn,co,cp,aD,aE,aF,cq,G,aG int32
var cr,cs,ct,aH,aI,cu,aJ,cv,d,aK,cw,f,T,aL,cx,cy int32
var aM,cz,U,p,cA,cB,aN,cC,cD,q,cE,H,cF,cG,aO,cH int32
var cI,cJ,A,cK,aP,cL,aQ,cM,aR,cN,aS,aT,cO,aU,cP,V int32
var cQ,g,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,aV,aW,c1,c2 int32
var aX,c3,c4,c5,c6,c7,c8,c9,aY,W,X,da,c,aZ,Y,a0 int32
var db,dc,a1,dd,Z,r,de,df,a2,dg,dh,s,di,I,dj,dk int32
var a3,dl,dm,dn,B,do,a4,dp,a5,dq,a6,dr,a7,a8,h,aa int32
var a9,ds,dt,ba,du,ab,t,dv,dw,bb,dx,dy,u,dz,J,dA int32
var dB,bc,dC,dD,dE,C,dF,bd,dG,be,dH,bf,dI,bg,bh,i int32
var ac,bi,dJ,dK,bj,dL,ad,v,dM,dN,bk,dO,dP,w,dQ,K int32
var dR,dS,bl,dT,dU,dV,D,dW,bm,dX,bn,dY,bo,dZ,bp,bq int32
var br,ae,bs,d0,d1,L,bt,d2,N,bu,x,d3,d4,O,bv,bw int32
var d5,d6,bx,by,bz,d7,d8,d9,bA int32
var ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,ek,el,em int64
bB= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(l0)+316)=bB
b=Fn5220(m,l0,360)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[8]))=b
af=0
*_u8(a,uint32(b)+296)=uint8(af)
if l1==af{goto E
}
F:P= *_i32(a,uint32(b))
ag= *(*int32)(unsafe.Add(a,_consts[9]))
bE= *_i32(a,uint32(ag)+152)
if uint32(bE)<=uint32(P){goto G
}
H:ah=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(P),int64(61)))
a=m.M
if ah==0{goto I
}
bG= *_i32(a,uint32(ah))
Q=bG
J:j= *_i32(a,uint32(b))
if Q!=0{goto K
}
bK= *_i32(a,uint32(j)+16)
k=Fn5221(m,j,bK+21)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
E= *_i32(a,uint32(b))
bM=int32(*_u8(a,uint32(E)+4))
if bM&64!=0{goto c
}
bN= *_i32(a,uint32(E))
aj=bN-1
*_i32(a,uint32(E))=aj
if aj!=0{goto c
}
Fn11415(m,E)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
c: *_i32(a,uint32(b))=k
ea= *_i64(a,uint32(k)+8)
if ea==0{goto L
}
y=k
M: *_i32(a,uint32(y))=2
bR= *_i32(a,uint32(y)+4)
ak=bR&512
bS=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
if bS==0{goto N
}
O:am=86
*_i32(a,uint32(y)+4)=am
bU= *_i32(a,uint32(b))
an=bU
ao=ak|am
P: *_i32(a,uint32(an)+4)=ao
d:bV= *(*int32)(unsafe.Add(a,_consts[9]))
bW= *_i32(a,uint32(bV)+68)
Fn13885(m,bW)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if l1!=0{goto Q
}
R:Fn5207(m,b+216)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
as= *_i32(a,uint32(b)+236)
if as==0{goto e
}
b4= *_i32(a,uint32(b)+232)
l=b4
at=as<<5
S:b5=int32(*_u8(a,uint32(l+8)))
if b5!=0{goto T
}
U:aD=32
aE=at-aD
if aE!=0{l=l+aD
at=aE
goto S
}
aF= *_i32(a,uint32(b)+236)
if aF==0{goto e
}
cq= *_i32(a,uint32(b)+232)
G=cq
aG=aF<<5
V:cr=int32(*_u8(a,uint32(G+8)))
switch cr{case 0,14:goto W
default:}
cs= *_i32(a,uint32(G))
Fn5214(m,cs)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
W:aH=32
aI=aG-aH
if aI!=0{G=G+aH
aG=aI
goto V
}
e:Fn5207(m,b+160)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
aJ= *_i32(a,uint32(b)+180)
if aJ!=0{goto X
}
Y:Fn5212(m,b+4,b)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2=int32(*_u8(a,uint32(b)+296))
if c2!=0{goto f
}
aX=0
*_i32(a,uint32(b)+40)=aX
c3= *_i32(a,uint32(b)+80)
if c3==aX{goto f
}
c4=Fn13884(m)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
*_i32(a,uint32(b)+76)=c4
f:c6= *_i32(a,uint32(b)+300)
c7= *_i32(a,uint32(b)+308)
c8=Fn5215(m,c6,c7)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
*_i32(a,uint32(b)+308)=c8
aY= *_i32(a,uint32(b)+312)
if aY==0{goto Z
}
W= *_i32(a,uint32(b)+304)
X=Fn5220(m,aY,W<<4)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if W==0{ae=X
goto g
}
c=X
aZ=W
aa:Y= *_i32(a,uint32(c))
a0= *(*int32)(unsafe.Add(a,_consts[9]))
db= *_i32(a,uint32(a0)+152)
if uint32(db)<=uint32(Y){goto ab
}
ac:a1=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(Y),int64(61)))
a=m.M
if a1==0{goto ad
}
dd= *_i32(a,uint32(a1))
Z=dd
ae:r= *_i32(a,uint32(c))
if Z!=0{goto af
}
dh= *_i32(a,uint32(r)+16)
s=Fn5221(m,r,dh+21)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
I= *_i32(a,uint32(c))
dj=int32(*_u8(a,uint32(I)+4))
if dj&64!=0{goto h
}
dk= *_i32(a,uint32(I))
a3=dk-1
*_i32(a,uint32(I))=a3
if a3!=0{goto h
}
Fn11415(m,I)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
h: *_i32(a,uint32(c))=s
eg= *_i64(a,uint32(s)+8)
if eg==0{goto ag
}
B=s
ah: *_i32(a,uint32(B))=2
do= *_i32(a,uint32(B)+4)
a4=do&512
dp=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
if dp==0{goto ai
}
aj:a6=86
*_i32(a,uint32(B)+4)=a6
dr= *_i32(a,uint32(c))
a7=dr
a8=a4|a6
ak: *_i32(a,uint32(a7)+4)=a8
i:h=c+4
aa= *_i32(a,uint32(h))
a9= *(*int32)(unsafe.Add(a,_consts[9]))
ds= *_i32(a,uint32(a9)+152)
if uint32(ds)<=uint32(aa){goto al
}
am:ba=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(aa),int64(61)))
a=m.M
if ba==0{goto an
}
du= *_i32(a,uint32(ba))
ab=du
ao:t= *_i32(a,uint32(h))
if ab!=0{goto ap
}
dy= *_i32(a,uint32(t)+16)
u=Fn5221(m,t,dy+21)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
J= *_i32(a,uint32(h))
dA=int32(*_u8(a,uint32(J)+4))
if dA&64!=0{goto j
}
dB= *_i32(a,uint32(J))
bc=dB-1
*_i32(a,uint32(J))=bc
if bc!=0{goto j
}
Fn11415(m,J)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
j: *_i32(a,uint32(h))=u
ei= *_i64(a,uint32(u)+8)
if ei==0{goto aq
}
C=u
ar: *_i32(a,uint32(C))=2
dF= *_i32(a,uint32(C)+4)
bd=dF&512
dG=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
if dG==0{goto as
}
at:bf=86
*_i32(a,uint32(C)+4)=bf
dI= *_i32(a,uint32(h))
bg=dI
bh=bd|bf
au: *_i32(a,uint32(bg)+4)=bh
k:i=c+8
ac= *_i32(a,uint32(i))
bi= *(*int32)(unsafe.Add(a,_consts[9]))
dJ= *_i32(a,uint32(bi)+152)
if uint32(dJ)<=uint32(ac){goto av
}
aw:bj=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(ac),int64(61)))
a=m.M
if bj==0{goto ax
}
dL= *_i32(a,uint32(bj))
ad=dL
ay:v= *_i32(a,uint32(i))
if ad!=0{goto az
}
dP= *_i32(a,uint32(v)+16)
w=Fn5221(m,v,dP+21)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
K= *_i32(a,uint32(i))
dR=int32(*_u8(a,uint32(K)+4))
if dR&64!=0{goto l
}
dS= *_i32(a,uint32(K))
bl=dS-1
*_i32(a,uint32(K))=bl
if bl!=0{goto l
}
Fn11415(m,K)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
l: *_i32(a,uint32(i))=w
ek= *_i64(a,uint32(w)+8)
if ek==0{goto aA
}
D=w
aB: *_i32(a,uint32(D))=2
dW= *_i32(a,uint32(D)+4)
bm=dW&512
dX=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
if dX==0{goto aC
}
aD:bo=86
*_i32(a,uint32(D)+4)=bo
dZ= *_i32(a,uint32(i))
bp=dZ
bq=bm|bo
aE: *_i32(a,uint32(bp)+4)=bq
m:br=aZ-1
if br!=0{c=c+16
aZ=br
goto aa
}
ae=X
g: *_i32(a,uint32(b)+312)=ae
if l1==0{goto n
}
bs= *(*int32)(unsafe.Add(a,_consts[9]))
d0= *(*int32)(unsafe.Add(a,_consts[11]))
*_i32(a,uint32(bs)+68)=d0
d1= *(*int32)(unsafe.Add(a,_consts[12]))
*_i32(a,uint32(bs)+72)=d1
L= *(*int32)(unsafe.Add(a,_consts[13]))
bt= *_i32(a,uint32(L)+20)
if bt!=0{goto aF
}
bz=L
aG:Fn13313(m,bz)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
d8= *(*int32)(unsafe.Add(a,_consts[13]))
Fn11415(m,d8)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[13]))=0
n:bA=0
*(*int32)(unsafe.Add(a,_consts[8]))=bA
*_u8(a,uint32(b)+296)=uint8(bA)
return b
a:return 0
E:bD=1
*_u8(a,uint32(b)+296)=uint8(bD)
goto F
G:bF= *_i32(a,uint32(ag)+156)
if uint32(P)<uint32(bF){goto d
}
goto H
I:Q=0
goto J
K:bH=int32(*_u8(a,uint32(j)+4))
if bH&64!=0{goto o
}
bI= *_i32(a,uint32(j))
ai=bI-1
*_i32(a,uint32(j))=ai
if ai!=0{goto o
}
Fn11415(m,j)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
o: *_i32(a,uint32(b))=Q
goto d
L:bP= *_i32(a,uint32(k)+16)
eb=Fn13773(m,k+20,bP)
a=m.M
*_i64(a,uint32(k)+8)=eb
bQ= *_i32(a,uint32(b))
y=bQ
goto M
p:an=y
ao=ak|342
goto P
N:al= *(*int32)(unsafe.Add(a,_consts[8]))
if al==0{goto p
}
bT=int32(*_u8(a,uint32(al)+296))
if bT!=1{goto p
}
goto O
Q:ap= *(*int32)(unsafe.Add(a,_consts[13]))
if ap!=0{goto aH
}
aI:aq=Fn11440(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[13]))=aq
ar=0
Fn13253(m,aq,8,ar,ar)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
goto R
aH:Fn13313(m,ap)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *(*int32)(unsafe.Add(a,_consts[13]))
Fn11415(m,bZ)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[13]))=0
goto aI
T:e=l+24
R= *_i32(a,uint32(e))
au= *(*int32)(unsafe.Add(a,_consts[9]))
b6= *_i32(a,uint32(au)+152)
if uint32(b6)<=uint32(R){goto aJ
}
aK:av=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(R),int64(61)))
a=m.M
if av==0{goto aL
}
b8= *_i32(a,uint32(av))
S=b8
aM:n= *_i32(a,uint32(e))
if S!=0{goto aN
}
cc= *_i32(a,uint32(n)+16)
o=Fn5221(m,n,cc+21)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
F= *_i32(a,uint32(e))
ce=int32(*_u8(a,uint32(F)+4))
if ce&64!=0{goto q
}
cf= *_i32(a,uint32(F))
ax=cf-1
*_i32(a,uint32(F))=ax
if ax!=0{goto q
}
Fn11415(m,F)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
q: *_i32(a,uint32(e))=o
ec= *_i64(a,uint32(o)+8)
if ec==0{goto aO
}
z=o
aP: *_i32(a,uint32(z))=2
cj= *_i32(a,uint32(z)+4)
ay=cj&512
ck=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
if ck==0{goto aQ
}
aR:aA=86
*_i32(a,uint32(z)+4)=aA
cm= *_i32(a,uint32(e))
aB=cm
aC=ay|aA
aS: *_i32(a,uint32(aB)+4)=aC
r:cn= *_i32(a,uint32(l))
co=Fn5206(m,cn)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
*_i32(a,uint32(l))=co
goto U
aJ:b7= *_i32(a,uint32(au)+156)
if uint32(R)<uint32(b7){goto r
}
goto aK
aL:S=0
goto aM
aN:b9=int32(*_u8(a,uint32(n)+4))
if b9&64!=0{goto s
}
ca= *_i32(a,uint32(n))
aw=ca-1
*_i32(a,uint32(n))=aw
if aw!=0{goto s
}
Fn11415(m,n)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
s: *_i32(a,uint32(e))=S
goto r
aO:ch= *_i32(a,uint32(o)+16)
ed=Fn13773(m,o+20,ch)
a=m.M
*_i64(a,uint32(o)+8)=ed
ci= *_i32(a,uint32(e))
z=ci
goto aP
t:aB=z
aC=ay|342
goto aS
aQ:az= *(*int32)(unsafe.Add(a,_consts[8]))
if az==0{goto t
}
cl=int32(*_u8(a,uint32(az)+296))
if cl!=1{goto t
}
goto aR
X:cv= *_i32(a,uint32(b)+176)
d=cv
aK=aJ<<5
aT:cw=int32(*_u8(a,uint32(d+8)))
if cw==0{goto b
}
f=d+24
T= *_i32(a,uint32(f))
aL= *(*int32)(unsafe.Add(a,_consts[9]))
cx= *_i32(a,uint32(aL)+152)
if uint32(cx)<=uint32(T){goto aU
}
aV:aM=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(T),int64(61)))
a=m.M
if aM==0{goto aW
}
cz= *_i32(a,uint32(aM))
U=cz
aX:p= *_i32(a,uint32(f))
if U!=0{goto aY
}
cD= *_i32(a,uint32(p)+16)
q=Fn5221(m,p,cD+21)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
H= *_i32(a,uint32(f))
cF=int32(*_u8(a,uint32(H)+4))
if cF&64!=0{goto u
}
cG= *_i32(a,uint32(H))
aO=cG-1
*_i32(a,uint32(H))=aO
if aO!=0{goto u
}
Fn11415(m,H)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
u: *_i32(a,uint32(f))=q
ee= *_i64(a,uint32(q)+8)
if ee==0{goto aZ
}
A=q
a0: *_i32(a,uint32(A))=2
cK= *_i32(a,uint32(A)+4)
aP=cK&512
cL=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
if cL==0{goto a1
}
a2:aR=86
*_i32(a,uint32(A)+4)=aR
cN= *_i32(a,uint32(f))
aS=cN
aT=aP|aR
a3: *_i32(a,uint32(aS)+4)=aT
v:cO= *_i32(a,uint32(d))
aU=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(cO),int64(61)))
a=m.M
if aU==0{goto a4
}
cP= *_i32(a,uint32(aU))
V=cP
a5:if V==0{goto a6
}
*_i32(a,uint32(d))=V
b:aV=32
aW=aK-aV
if aW!=0{d=d+aV
aK=aW
goto aT
}
goto Y
aU:cy= *_i32(a,uint32(aL)+156)
if uint32(T)<uint32(cy){goto v
}
goto aV
aW:U=0
goto aX
aY:cA=int32(*_u8(a,uint32(p)+4))
if cA&64!=0{goto w
}
cB= *_i32(a,uint32(p))
aN=cB-1
*_i32(a,uint32(p))=aN
if aN!=0{goto w
}
Fn11415(m,p)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
w: *_i32(a,uint32(f))=U
goto v
aZ:cI= *_i32(a,uint32(q)+16)
ef=Fn13773(m,q+20,cI)
a=m.M
*_i64(a,uint32(q)+8)=ef
cJ= *_i32(a,uint32(f))
A=cJ
goto a0
x:aS=A
aT=aP|342
goto a3
a1:aQ= *(*int32)(unsafe.Add(a,_consts[8]))
if aQ==0{goto x
}
cM=int32(*_u8(a,uint32(aQ)+296))
if cM!=1{goto x
}
goto a2
a4:V=0
goto a5
a6:cQ= *_i32(a,uint32(d))
g=Fn5221(m,cQ,156)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
*_i32(a,uint32(d))=g
Fn5212(m,g,0)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
cT= *(*int32)(unsafe.Add(a,_consts[8]))
cU=int32(*_u8(a,uint32(cT)+296))
if cU!=0{goto b
}
cV= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=cV|128
cW=Fn13884(m)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
*_i32(a,uint32(g)+36)=cW
cY= *_i32(a,uint32(g)+76)
if cY==0{goto b
}
cZ=Fn13884(m)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
*_i32(a,uint32(g)+72)=cZ
goto b
Z:ae=0
goto g
ab:dc= *_i32(a,uint32(a0)+156)
if uint32(Y)<uint32(dc){goto i
}
goto ac
ad:Z=0
goto ae
af:de=int32(*_u8(a,uint32(r)+4))
if de&64!=0{goto y
}
df= *_i32(a,uint32(r))
a2=df-1
*_i32(a,uint32(r))=a2
if a2!=0{goto y
}
Fn11415(m,r)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
y: *_i32(a,uint32(c))=Z
goto i
ag:dm= *_i32(a,uint32(s)+16)
eh=Fn13773(m,s+20,dm)
a=m.M
*_i64(a,uint32(s)+8)=eh
dn= *_i32(a,uint32(c))
B=dn
goto ah
z:a7=B
a8=a4|342
goto ak
ai:a5= *(*int32)(unsafe.Add(a,_consts[8]))
if a5==0{goto z
}
dq=int32(*_u8(a,uint32(a5)+296))
if dq!=1{goto z
}
goto aj
al:dt= *_i32(a,uint32(a9)+156)
if uint32(aa)<uint32(dt){goto k
}
goto am
an:ab=0
goto ao
ap:dv=int32(*_u8(a,uint32(t)+4))
if dv&64!=0{goto A
}
dw= *_i32(a,uint32(t))
bb=dw-1
*_i32(a,uint32(t))=bb
if bb!=0{goto A
}
Fn11415(m,t)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
A: *_i32(a,uint32(h))=ab
goto k
aq:dD= *_i32(a,uint32(u)+16)
ej=Fn13773(m,u+20,dD)
a=m.M
*_i64(a,uint32(u)+8)=ej
dE= *_i32(a,uint32(h))
C=dE
goto ar
B:bg=C
bh=bd|342
goto au
as:be= *(*int32)(unsafe.Add(a,_consts[8]))
if be==0{goto B
}
dH=int32(*_u8(a,uint32(be)+296))
if dH!=1{goto B
}
goto at
av:dK= *_i32(a,uint32(bi)+156)
if uint32(ac)<uint32(dK){goto m
}
goto aw
ax:ad=0
goto ay
az:dM=int32(*_u8(a,uint32(v)+4))
if dM&64!=0{goto C
}
dN= *_i32(a,uint32(v))
bk=dN-1
*_i32(a,uint32(v))=bk
if bk!=0{goto C
}
Fn11415(m,v)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
C: *_i32(a,uint32(i))=ad
goto m
aA:dU= *_i32(a,uint32(w)+16)
el=Fn13773(m,w+20,dU)
a=m.M
*_i64(a,uint32(w)+8)=el
dV= *_i32(a,uint32(i))
D=dV
goto aB
D:bp=D
bq=bm|342
goto aE
aC:bn= *(*int32)(unsafe.Add(a,_consts[8]))
if bn==0{goto D
}
dY=int32(*_u8(a,uint32(bn)+296))
if dY!=1{goto D
}
goto aD
aF:d2= *_i32(a,uint32(L)+16)
N=0
bu=bt
x=d2
a7:d3=int32(*_u8(a,uint32(L)+8))
if d3&4!=0{goto a8
}
d4= *_i32(a,uint32(x)+16)
O=d4
bv=N
bw=x+32
a9:d5=int32(*_u8(a,uint32(x)+8))
if d5!=0{goto ba
}
bb:bx=bu-1
if bx!=0{N=bv
bu=bx
x=bw
goto a7
}
by= *(*int32)(unsafe.Add(a,_consts[13]))
if by==0{goto n
}
bz=by
goto aG
a8:O=N
bv=N+1
bw=x+16
goto a9
ba:em= *_i64(a,uint32(x))
*_u32(a,uint32(O))=uint32(em)
d6= *_i32(a,uint32(O)+4)
*_i32(a,uint32(O)+4)=d6|32
goto bb
}
func Fn5245(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aY,aZ,a0,b,X,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb int32
var bc,bd,be,bf,bg,bh,Y,Z,aa,ab,ac,bi,bj,bk,bl,bm int32
var bn,bo,bp,ad,D,bq,br,ae,bs,bt,bu,af,bv,ag,k,bw int32
var x,E,y,ah,g,bx,by,bz,bA,i,bB,bC,bD,bE,ai,bF int32
var bG,bH,bI,bJ,bK,bL,aj,ak,bM,al,l,F,am,bN,bO,an int32
var bP,bQ,ao,G,H,e,bR,I,bS,bT,bU,bV,bW,ap,bX,bY int32
var n,bZ,aq,b0,ar,j,J,as,b1,b2,b3,b4,at,r,o,b5 int32
var b6,b7,b8,b9,s,t,z,K,au,ca,av,L,d,cb,cc,cd int32
var ce,aw,ax,ay,az,aA,cf,cg,ch,ci,cj,ck,cl,cm,cn,co int32
var cp,cq,cr,cs,u,ct,cu,cv,cw,cx,N,cy,aB,cz,cA,cB int32
var cC,aC,O,cD,cE,aD,cF,cG,cH,cI,cJ,cK,cL,aE,P,cM int32
var cN,aF,cO,aG,cP,cQ,cR,cS,v,cT,cU,cV,A,cW,Q,cX int32
var cY,cZ,c0,c1,c2,c3,c4,c5,c6,B,c7,c8,c9,da,db,dc int32
var dd,p,de,df,dg,dh,di,dj,R,dk,dl,dm,dn,do,dp,dq int32
var dr,ds,dt,du,dv,f,aH,aI,S,aJ,dw,T,dx,dy,dz,dA int32
var dB,aK,h,q,dC,dD,dE,U,dF,dG,dH,dI,dJ,dK,dL,C int32
var V,dM,dN,w,dO,dP,dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ int32
var d0,d1,d2,d3,d4,aL,d5,d6,d7,d8,d9,ea,eb,c int32
var aM,ec,aN,ed,aO,ee,ef,eg,aP,eh,aQ,ei,aR,ej,ek,el int64
var aS,em,en,eo,ep,eq,er,es,aT,et,aU,aV,aW,W,eu,ev int64
var aX,ew,ex int64
var ey float64
_,_,_,_,_,_,_=df,dm,dF,dQ,dU,dY,d0
aY=m.G0
aZ=m.G4
if aY-aZ<65536{goto A
}
a0=m.G0
b=a0-240
m.G0=b
X= *_i32(a,uint32(l0)+20)
if X!=0{goto B
}
C: *(*int64)(unsafe.Add(a,_consts[14]))=0
if X==0{goto f
}
a2= *(*int32)(unsafe.Add(a,_consts[15]))
if a2==0{goto f
}
a3=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if a3&1==0{goto f
}
a4=int32(*(*uint8)(unsafe.Add(a,_consts[17])))
if a4&1==0{goto f
}
a5=Fn5246(m,l0,l1)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
c=a5
b:m.G0=b+240
return c
A:base.Wasm_trap_unreachable()
for{}
D:ba=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
if ba==1{goto E
}
bd= *(*int32)(unsafe.Add(a,_consts[9]))
be=int32(*_u8(a,uint32(bd)+113))
if be==1{goto F
}
G:ad= *(*int32)(unsafe.Add(a,_consts[18]))
if ad==0{goto d
}
D= *(*int32)(unsafe.Add(a,_consts[19]))
if D==0{goto H
}
ae= *_i32(a,uint32(D)+12)
if ae==0{goto d
}
bs=int32(*_u8(a,uint32(ae)))
if bs==1{goto d
}
bt= *(*int32)(unsafe.Add(a,_consts[14]))
bu= *_i32(a,uint32(D))
if bt!=bu{goto d
}
I:af= *(*int32)(unsafe.Add(a,_consts[20]))
bv= *_i32(a,uint32(af)+16)
if bv!=0{goto J
}
ag=0
K:s=ad
t=ag
g: *(*int64)(unsafe.Add(a,_consts[14]))=0
K=s
au=t
L:ca=int32(*_u8(a,uint32(K)+296))
if ca!=0{goto M
}
av=K
N:L=au
d=av
p:cb=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if cb==0{goto O
}
P:if d==0{goto h
}
cr=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
if cr&1==0{goto h
}
cs=int32(*_u8(a,uint32(l0)+28))
if cs!=0{goto h
}
u= *_i32(a,uint32(d))
ct= *_i32(a,uint32(u)+16)
if 13<=uint32(ct){goto Q
}
R:cw=Fn14106(m,u+20,4)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
aC=cw
S:if aC==0{goto h
}
O=0
cD= *(*int32)(unsafe.Add(a,_consts[5]))
if cD!=0{c=O
goto b
}
cE= *_i32(a,uint32(l0)+20)
aD=cE+20
if l1==8{goto T
}
Fn13863(m,1,aD)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
c=O
goto b
B:a1=int32(*(*uint8)(unsafe.Add(a,_consts[23])))
if a1&1!=0{goto D
}
goto C
f:a7= *(*int32)(unsafe.Add(a,_consts[24]))
a8=m.T0[a7].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
a9=m.ExcPending
if a9==0{c=a8
goto b
}
a:return 0
E: *(*int64)(unsafe.Add(a,_consts[14]))=0
bb=Fn5246(m,l0,l1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
c=bb
goto b
q:d6= *(*int32)(unsafe.Add(a,_consts[15]))
if d6!=0{goto U
}
*(*int64)(unsafe.Add(a,_consts[14]))=0
d9= *(*int32)(unsafe.Add(a,_consts[24]))
ea=m.T0[d9].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
c=ea
goto b
F: *_i64(a,uint32(b)+104)=1
*_i64(a,uint32(b)+96)=2
*_i32(a,uint32(b)+88)=1
*_i32(a,uint32(b)+80)=b+88
bf= *(*int32)(unsafe.Add(a,_consts[25]))
bg=Fn14043(m,bf,7,b+80)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg== -1{goto V
}
bn=int32(*_u16(a,uint32(b)+88))
if bn!=2{goto q
}
bo= *(*int32)(unsafe.Add(a,_consts[9]))
bp=0
*_u8(a,uint32(bo)+113)=uint8(bp)
goto G
V:Y= *(*int32)(unsafe.Add(a,_consts[26]))
Z= *(*int32)(unsafe.Add(a,_consts[27]))
if Z==0{goto W
}
ab=Z
X:if uint32(Y)<=76{goto Y
}
ac=0
Z:bi=int32(*_u16(a,uint32(ac<<1)+uint32(_consts[28])))
bj= *_i32(a,uint32(ab)+20)
bk=Fn37851(m,bi+26781896,bj)
a=m.M
*_i32(a,uint32(b))=bk
bl= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(b)+4)=bl
Fn5134(m,4,9536933,b)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto q
W:aa=28255024
*(*int32)(unsafe.Add(a,_consts[27]))=aa
ab=aa
goto X
Y:ac=Y
goto Z
aa:z=0
*(*int64)(unsafe.Add(a,_consts[14]))=0
if o==z{L=z
d=z
goto p
}
K=o
au=z
goto L
r: *(*int64)(unsafe.Add(a,_consts[14]))=0
L=e
d=0
goto p
d:k= *_i32(a,uint32(l0)+20)
bw=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
if bw==1{goto ab
}
g=Fn5238(m,k)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if g!=0{goto ac
}
*(*int64)(unsafe.Add(a,_consts[14]))=0
by= *(*int32)(unsafe.Add(a,_consts[24]))
bz=m.T0[by].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
c=bz
goto b
H:bq=int32(*_u8(a,uint32(l0)+29))
if bq!=1{goto d
}
br= *(*int32)(unsafe.Add(a,_consts[14]))
if br==0{goto I
}
goto d
J:ag=af
goto K
c:bR=int32(*_u8(a,uint32(l0)+28))
if bR!=0{goto s
}
I=0
bS= *(*int32)(unsafe.Add(a,_consts[30]))
bT=m.T0[bS].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT!= -1{goto s
}
bV= *(*int32)(unsafe.Add(a,_consts[5]))
if bV!=0{c=I
goto b
}
bW= *_i32(a,uint32(l0)+20)
ap=bW+20
if l1==8{goto ad
}
Fn13863(m,1,ap)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
c=I
goto b
ac:bL= *(*int32)(unsafe.Add(a,_consts[9]))
aj=bL+48
ak=0
aM= *_i64(a,uint32(g)+8)
if aM==0{goto ae
}
aN=aM
af:bM= *_i32(a,uint32(aj))
ed= *(*int64)(unsafe.Add(a,_consts[31]))
aO=ed^aN
ee=int64(*_u32(a,uint32(aj)+12))
ef=base.I64_rem_u_s(aO,ee)
al= *_i32(a,uint32(bM+base.I32_wrap_i64(ef)<<2))
if al==0{G=ak
goto k
}
l=al
ag:eg= *_i64(a,uint32(l))
if eg!=aO{goto l
}
F= *_i32(a,uint32(l)+8)
if g!=F{goto ah
}
ai:an= *_i32(a,uint32(l)+16)
bP=int32(*_u8(a,uint32(l)+20))
if bP!=1{G=an
goto k
}
bQ= *_i32(a,uint32(an)+16)
H=bQ
aj:if H!=0{s=H
t=g
goto g
}
e=g
goto c
t:i=0
if x==i{e=i
goto c
}
if y!=58{e=i
goto c
}
bB=int32(*_u8(a,uint32(E+21)))
if bB!=47{e=i
goto c
}
bC=int32(*_u8(a,uint32(E+22)))
if bC!=47{e=i
goto c
}
bD= *_i32(a,uint32(k)+16)
if 7<=uint32(bD){goto ak
}
al: *(*int64)(unsafe.Add(a,_consts[14]))=0
bI= *(*int32)(unsafe.Add(a,_consts[24]))
bJ=m.T0[bI].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
c=bJ
goto b
ab:x=0
am:E=x+k
y=int32(*_u8(a,uint32(E+20)))
if uint32((y-48)&255)<10{goto u
}
if uint32((y&223-65)&255)<26{goto u
}
ah=y-43
if 3<uint32(ah){goto t
}
if ah==1{goto t
}
u:x=x+1
goto am
ak:bE= *_i32(a,uint32(k)+20)
ai=k+23
bF= *_i32(a,uint32(ai))
if bE^1701603686|(bF^791624293)==0{e=i
goto c
}
bG= *_i32(a,uint32(k)+20)
bH= *_i32(a,uint32(ai))
if bG^1918986352|(bH^791624306)==0{e=i
goto c
}
goto al
ae:ec=Fn13772(m,g)
a=m.M
aN=ec
goto af
k:H=G
goto aj
an:G=ak
goto k
l:ao= *_i32(a,uint32(l)+12)
if ao!=0{l=ao
goto ag
}
goto an
ah:am= *_i32(a,uint32(F)+16)
bN= *_i32(a,uint32(g)+16)
if am!=bN{goto l
}
bO=Fn37983(m,F+20,g+20,am)
a=m.M
if bO!=0{goto l
}
goto ai
s:n= *_i32(a,uint32(l0)+24)
if n==0{goto r
}
bZ= *(*int32)(unsafe.Add(a,_consts[9]))
aq=bZ+48
aP= *_i64(a,uint32(n)+8)
if aP==0{goto ao
}
aQ=aP
ap:b0= *_i32(a,uint32(aq))
ei= *(*int64)(unsafe.Add(a,_consts[31]))
aR=ei^aQ
ej=int64(*_u32(a,uint32(aq)+12))
ek=base.I64_rem_u_s(aR,ej)
ar= *_i32(a,uint32(b0+base.I32_wrap_i64(ek)<<2))
if ar!=0{goto aq
}
ar:r=0
v:if r==0{goto r
}
o= *_i32(a,uint32(r)+16)
if e==0{goto aa
}
b5=int32(*_u8(a,uint32(o)+296))
if b5!=0{s=o
t=e
goto g
}
Fn5224(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Fn5243(m,e,r)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn5223(m)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9=int32(*(*uint8)(unsafe.Add(a,_consts[32])))
if b9!=1{s=o
t=e
goto g
}
s=o
t=e
goto g
ad:Fn13863(m,2,ap)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
c=I
goto b
ao:eh=Fn13772(m,n)
a=m.M
aQ=eh
goto ap
aq:j=ar
as:el= *_i64(a,uint32(j))
if el!=aR{goto m
}
J= *_i32(a,uint32(j)+8)
if n!=J{goto at
}
au:b3=int32(*_u8(a,uint32(j)+20))
if b3!=1{goto av
}
b4= *_i32(a,uint32(j)+16)
r=b4
goto v
m:at= *_i32(a,uint32(j)+12)
if at!=0{j=at
goto as
}
goto ar
at:as= *_i32(a,uint32(J)+16)
b1= *_i32(a,uint32(n)+16)
if as!=b1{goto m
}
b2=Fn37983(m,J+20,n+20,as)
a=m.M
if b2!=0{goto m
}
goto au
av:r=j
goto v
M:av=0
goto N
O:aS=1
*_i64(a,uint32(b)+104)=aS
*_i64(a,uint32(b)+96)=aS
*_i32(a,uint32(b)+64)=b+88
*_i32(a,uint32(b)+88)=0
cc= *(*int32)(unsafe.Add(a,_consts[25]))
cd=Fn14043(m,cc,8,b- -64)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd!= -1{cq=1
*(*uint8)(unsafe.Add(a,_consts[21]))=uint8(cq)
goto P
}
aw= *(*int32)(unsafe.Add(a,_consts[26]))
ax= *(*int32)(unsafe.Add(a,_consts[27]))
if ax==0{goto aw
}
az=ax
ax:if uint32(aw)<=76{goto ay
}
aA=0
az:cf=int32(*_u16(a,uint32(aA<<1)+uint32(_consts[28])))
cg= *_i32(a,uint32(az)+20)
ch=Fn37851(m,cf+26781896,cg)
a=m.M
*_i32(a,uint32(b)+48)=ch
ci= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(b)+52)=ci
Fn5134(m,4,9537038,b+48)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *(*int32)(unsafe.Add(a,_consts[15]))
if ck!=0{goto aA
}
cn= *(*int32)(unsafe.Add(a,_consts[24]))
co=m.T0[cn].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
c=co
goto b
aw:ay=28255024
*(*int32)(unsafe.Add(a,_consts[27]))=ay
az=ay
goto ax
ay:aA=aw
goto az
aA:cl=Fn5246(m,l0,l1)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
c=cl
goto b
h:if d==0{v=d
goto w
}
cH=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if cH&1==0{v=d
goto w
}
em= *_i64(a,uint32(d)+288)
if em==0{f=d
goto i
}
en= *(*int64)(unsafe.Add(a,_consts[34]))
if en!=0{goto aB
}
aC:cI=Fn5236(m,d,l0)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if cI!= -1{goto aD
}
Fn5224(m)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
cL=int32(*_u8(a,uint32(d)+296))
if cL!=0{goto n
}
*_i64(a,uint32(d)+288)=0
aE=1
*_u8(a,uint32(d)+296)=uint8(aE)
P= *(*int32)(unsafe.Add(a,_consts[35]))
cM= *_i32(a,uint32(P)+12)
cN= *_i32(a,uint32(d)+344)
aF=cM+cN
*_i32(a,uint32(P)+12)=aF
cO=int32(*_u8(a,uint32(P)+16))
if cO!=aE{goto n
}
ey= *(*float64)(unsafe.Add(a,_consts[36]))
es= *(*int64)(unsafe.Add(a,_consts[37]))
if base.F64_le(ey,base.F64_div(base.F64_convert_i32_u(aF),base.F64_convert_i64_s(es)))==0{goto n
}
aG= *(*int32)(unsafe.Add(a,_consts[9]))
cP= *_i32(a,uint32(aG)+56)
cQ= *_i32(a,uint32(aG)+60)
Fn5232(m,base.B2i32(cP==cQ))
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
n:Fn5223(m)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
v=0
w:if v!=0{A=v
goto x
}
cT= *(*int32)(unsafe.Add(a,_consts[15]))
if cT==0{A=v
goto x
}
cU=Fn5176(m,l0)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
A=cU
x:if A!=0{f=A
goto i
}
cW= *(*int32)(unsafe.Add(a,_consts[38]))
aT= *_i64(a,uint32(cW)+40)
Q= *(*int32)(unsafe.Add(a,_consts[9]))
et= *_i64(a,uint32(Q)+8)
*_i64(a,uint32(Q)+8)=et+1
cX= *(*int32)(unsafe.Add(a,_consts[35]))
cY=int32(*_u8(a,uint32(cX)+16))
if cY==0{goto aE
}
aF:c0= *(*int32)(unsafe.Add(a,_consts[15]))
if c0!=0{goto aG
}
c3= *(*int32)(unsafe.Add(a,_consts[24]))
c4=m.T0[c3].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c=c4
goto b
aH:N=Fn11471(m,u+27)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
aB=Fn38006(m,N,9437217)
a=m.M
if aB!=0{goto aI
}
aJ:cA=Fn14106(m,N,4)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
Fn11415(m,N)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
aC=cA
goto S
Q:cu= *_i32(a,uint32(u)+20)
cv= *_i32(a,uint32(u+23))
if cu^1918986352|(cv^791624306)==0{goto aH
}
goto R
aI:cz=0
*_u8(a,uint32(aB)+5)=uint8(cz)
goto aJ
T:Fn13863(m,2,aD)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
c=O
goto b
aK:aL=1
*_i32(a,uint32(b)+40)=aL
*_i64(a,uint32(b)+32)= -4294967295
Fn13872(m,aL,9513995,b+32)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aL: *_i32(a,uint32(b)+24)=h
*_i64(a,uint32(b)+16)=30064771073
Fn13872(m,1,9513995,b+16)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
o:dM= *_i32(a,uint32(C)+280)
dN= *(*int32)(unsafe.Add(a,_consts[39]))
w=dM&(dN^ -1)
if w!=0{goto aM
}
aN:d2=Fn5167(m,C,V)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
c=d2
goto b
i:ev= *_i64(a,uint32(f)+336)
aX=1
*_i64(a,uint32(f)+336)=ev+aX
aH= *(*int32)(unsafe.Add(a,_consts[9]))
ew= *_i64(a,uint32(aH))
*_i64(a,uint32(aH))=ew+aX
aI= *_i32(a,uint32(f))
if aI==0{goto j
}
S= *(*int32)(unsafe.Add(a,_consts[19]))
if S==0{goto e
}
aJ= *_i32(a,uint32(S)+12)
if aJ==0{goto e
}
dw=int32(*_u8(a,uint32(aJ)))
if dw==1{goto e
}
T= *_i32(a,uint32(S))
if T==0{goto e
}
dx=int32(*_u8(a,uint32(T)+24))
if dx!=73{goto e
}
dy= *_i32(a,uint32(T)+16)
switch dy-4{case 0,12:goto j
default:}
e:dz=Fn13298(m,28089272,aI)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if dz==0{goto j
}
dB=int32(*_u8(a,uint32(f)+297))
if dB!=1{goto j
}
aK= *_i32(a,uint32(f))
h= *_i32(a,uint32(aK)+16)
if 4294967289<=uint32(h){goto aL
}
if h== -8{goto aK
}
q=Fn11462(m,h+8)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
dD= *(*int32)(unsafe.Add(a,_consts[40]))
*_i32(a,uint32(q)+3)=dD
dE= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(q))=dE
if h==0{goto y
}
if h==0{goto y
}
base.MemoryCopy(m,q+7,aK+20,h)
y:U=0
*_u8(a,uint32(h+q+7))=uint8(U)
dF=Fn11238(m,q,U,b+88,U)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
Fn11415(m,q)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
j:ex= *(*int64)(unsafe.Add(a,_consts[42]))
*_i64(a,uint32(f)+328)=ex
dI= *_i32(a,uint32(f)+300)
dJ= *_i32(a,uint32(f)+308)
Fn13866(m,dI,dJ)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
dL=1
*_u8(a,uint32(b)+239)=uint8(dL)
C=f
V=1
goto o
aB:eo= *_i64(a,uint32(d)+352)
ep= *(*int64)(unsafe.Add(a,_consts[42]))
if ep<=eo{f=d
goto i
}
goto aC
aD:eq= *(*int64)(unsafe.Add(a,_consts[34]))
er= *(*int64)(unsafe.Add(a,_consts[42]))
*_i64(a,uint32(d)+352)=eq+er
f=d
goto i
aO: *(*int32)(unsafe.Add(a,_consts[43]))=0
c6=1
*(*uint8)(unsafe.Add(a,_consts[44]))=uint8(c6)
B=Fn5247(m,l0,l1,b+88)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c8=0
*_u8(a,uint32(b)+239)=uint8(c8)
if B!=0{goto aP
}
aQ:Fn13874(m)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
Fn13875(m)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
dj= *_i32(a,uint32(b)+88)
c=dj
goto b
aE:cZ=int32(*_u8(a,uint32(Q)+105))
if cZ!=1{goto aO
}
goto aF
aG:c1=Fn5246(m,l0,l1)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
c=c1
goto b
aR:R=int32(*_u8(a,uint32(b)+239))
if R!=1{goto z
}
dk= *(*int32)(unsafe.Add(a,_consts[38]))
aU= *_i64(a,uint32(dk)+40)
if uint32(base.I32_wrap_i64(aU))<=uint32(base.I32_wrap_i64(aT)){goto z
}
aV=4294967295
aW=aU&aV
aS:dl= *(*int32)(unsafe.Add(a,_consts[38]))
W=aW-1
dm=Fn13312(m,dl,W)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if uint64(aT&aV)<uint64(W){aW=W
goto aS
}
z:eu= *(*int64)(unsafe.Add(a,_consts[42]))
*_i64(a,uint32(p)+328)=eu
do=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if do==1{goto aT
}
Fn13874(m)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
Fn13875(m)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
C=p
V=R
goto o
aP:c9=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if c9==1{goto aU
}
aV:dc=Fn13206(m,0)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
p=Fn5242(m,B,L,b+239)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
df=Fn13206(m,dc)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if p!=0{goto aR
}
goto aQ
aU:da= *(*int32)(unsafe.Add(a,_consts[43]))
*_i32(a,uint32(B)+300)=da
db= *(*int32)(unsafe.Add(a,_consts[46]))
*_i32(a,uint32(B)+308)=db
goto aV
aT:dp=0
*(*uint8)(unsafe.Add(a,_consts[44]))=uint8(dp)
dq= *_i32(a,uint32(p)+300)
dr= *_i32(a,uint32(p)+308)
Fn13866(m,dq,dr)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
Fn13875(m)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
C=p
V=R
goto o
aM:if w&1!=0{goto aW
}
aX:if w&2!=0{goto aY
}
aZ:if w&4!=0{goto a0
}
a1:d0=27990256
d1= *(*int32)(unsafe.Add(a,_consts[39]))
*(*int32)(unsafe.Add(a,_consts[39]))=d1|w
goto aN
aW:dO= *(*int32)(unsafe.Add(a,_consts[47]))
dP= *_i32(a,uint32(dO)+292)
dQ=Fn11840(m,dP)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
goto aX
aY:dS= *(*int32)(unsafe.Add(a,_consts[47]))
dT= *_i32(a,uint32(dS)+296)
dU=Fn11840(m,dT)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
goto aZ
a0:dW= *(*int32)(unsafe.Add(a,_consts[47]))
dX= *_i32(a,uint32(dW)+300)
dY=Fn11840(m,dX)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
goto a1
U:d7=Fn5246(m,l0,l1)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
c=d7
goto b
}
func Fn7544(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,ea,b,aR,bU,n,bV,eb,aS,ec,ed,bW,aT,ee,I,bX int32
var o,bY,ef,aU,eg,eh,bZ,ab,b0,p,b1,ei,aV,ej,ek,b2 int32
var ac,aW,b3,b4,el,em,ad,en,eo,ep,b5,eq,er,aX,es,b6 int32
var b7,aY,i,aZ,b8,b9,J,et,ca,ae,K,af,a0,cb,cc,eu int32
var ev,cd,ag,ce,q,cf,ew,a1,ex,ey,cg,ah,ch,r,ci,ez int32
var a2,eA,eB,cj,ai,a3,ck,cl,eC,eD,eE,cm,eF,eG,eH,eI int32
var eJ,eK,a4,cn,eL,aj,co,s,cp,eM,a5,eN,eO,cq,ak,cr int32
var t,cs,eP,a6,eQ,eR,ct,al,a7,cu,cv,cw,eS,eT,eU,eV int32
var eW,am,cx,u,cy,eX,a8,eY,eZ,cz,an,cA,v,cB,e0,a9 int32
var e1,e2,cC,ao,ba,cD,L,cE,N,ap,bb,cF,bc,bd,cG,cH int32
var cI,be,bf,aq,bg,e3,O,bh,cJ,e4,e5,cK,cL,bi,ar,e6 int32
var e7,cM,cN,cO,e8,cP,cQ,cR,e9,P,fa,fb,cS,fc,cT,fd int32
var fe,ff,fg,fh,cU,cV,cW,fi,cX,cY,cZ,c0,fj,fk,fl,fm int32
var Q,fn,fo,c1,fp,c2,c3,c4,fq,c5,fr,fs,ft,fu,c6,c7 int32
var c8,fv,c9,da,db,fw,w,fx,fy,R,fz,dc,k,fA,bj,S int32
var fB,fC,bk,bl,fD,dd,fE,bm,bn,fF,de,bo,fG,x,T,U int32
var y,fH,df,fI,bp,bq,fJ,dg,fK,br,bs,fL,dh,as,di,z int32
var bt,fM,fN,dj,l,fO,bu,V,fP,fQ,bv,bw,fR,dk,fS,bx int32
var by,fT,dl,bz,fU,A,W,X,B,fV,dm,fW,bA,bB,fX,dn int32
var fY,bC,bD,fZ,do,at,dp,C,bE,f0,f1,dq,f2,au,av,f3 int32
var f4,f5,f6,dr,ds,f7,f8,g,e,f,d,dt,f9,j,aw,bF int32
var h,ga,ax,du,bG,ay,dv,D,dw,gb,bH,gc,gd,dx,az,dy int32
var E,dz,ge,bI,gf,gg,dA,aA,dB,dC,aB,gh,dD,dE,Y,aC int32
var aD,bJ,bK,dF,gi,gj,gk,dG,gl,gm,dH,aE,dI,bL,dJ,F int32
var gn,aF,dK,G,dL,gp,bM,gq,gr,dM,aG,gs,dN,H,dO,gt int32
var bN,gu,gv,dP,aH,gw,dQ,dR,aI,gx,dS,dT,aJ,Z,aK,bO int32
var bP,dU,gy,gz,gA,dV,aL,bQ,dW,aa,dX,gB,gC,dY,gD,dZ int32
var gE,d0,d1,aM,gF,d2,bR,aN,gG,gH,gI,gJ,gK,bS,gL,d3 int32
var gM,d4,gN,gO,gP,aO,bT,aP,d5,gQ,gR,gS,d6,gT,gU,d7 int32
var d8,gV,d9,gW,gX int32
var aQ,gY,gZ,g0,g1 int64
_=gO
c=0
ea=m.G0
b=ea-32
m.G0=b
*_i32(a,uint32(l0)+8)=1
if l2==c{goto m
}
aR= *_i32(a,uint32(l2)+44)
if aR!=0{goto al
}
I=0
am:bX=9437421
if I!=0{goto an
}
ao:ab=0
I:if ab==0{goto ap
}
aW=ab
aq:b3= *_i32(a,uint32(aW)+12)
if b3==0{goto n
}
b4= *_i32(a,uint32(b3)+40)
if b4==0{goto n
}
Fn7692(m,b4,b+16,b)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
em= *_i32(a,uint32(b)+16)
ad=Fn11471(m,em)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
eo= *_i32(a,uint32(aW)+20)
ep= *_i32(a,uint32(b))
b5=Fn15433(m,eo,ep)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
er=Fn37997(m,ad)
a=m.M
aX=Fn37984(m,ad,91,er+1)
a=m.M
if aX==0{goto ar
}
es=0
*_u8(a,uint32(aX))=uint8(es)
b6=1
b7=aX+b6
aY=b7
i=b6
as:aZ=int32(*_u8(a,uint32(aY)))
if aZ!=44{goto at
}
cd=i+1
au:aY=aY+1
i=cd
goto as
m:m.G0=b+32
return l0
J:h=Fn11465(m,4,j,0)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
ax=j<<2
du=0
bG=base.B2i32(ax==du)
if bG==du{goto av
}
aw:ay= *_i32(a,uint32(l2)+44)
dv=9437421
if ay!=0{goto ax
}
ay:az=0
K:if az==0{goto az
}
dB=az
aA:dC= *_i32(a,uint32(dB)+12)
if dC==0{goto d
}
aB= *_i32(a,uint32(dC)+40)
if aB==0{goto d
}
gh=Fn37997(m,aB)
a=m.M
dD=Fn37984(m,aB,91,gh+1)
a=m.M
if bG==0{goto aB
}
aC:if dD!=0{goto aD
}
dE=aB
aE:Y=dE
aC=0
L:aD=int32(*_u8(a,uint32(Y)))
if aD==0{goto d
}
if aD==93{goto d
}
if j<=aC{goto d
}
bJ=(aD-48)&255
if uint32(bJ)<=9{goto aF
}
Y=Y+1
aC=aC+base.B2i32(aD==44)
goto L
b:dt=Fn11434(m)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
*_i32(a,uint32(dt))=0
j=1
aw=dt
bF=d
goto J
c:if e!=0{j=g
aw=e
bF=f
goto J
}
d=f
goto b
h:if b5!=0{goto aG
}
dr=c
aH:ds= *_i32(a,uint32(b))
if ds!=0{goto aI
}
aJ:Fn11415(m,ad)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
g=au
e=av
f=dr
goto c
n:ag= *_i32(a,uint32(l2)+44)
ce=9437421
if ag!=0{goto aK
}
aL:ah=0
M:if ah==0{goto aM
}
a3=ah
aN:ck= *_i32(a,uint32(a3)+12)
if ck==0{goto o
}
cl= *_i32(a,uint32(ck)+40)
if cl==0{goto o
}
Fn7692(m,cl,b+16,b)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
eD= *_i32(a,uint32(a3)+20)
eE= *_i32(a,uint32(b))
cm=Fn15433(m,eD,eE)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
if cm!=0{goto aO
}
a4=0
aP:cn= *_i32(a,uint32(b))
if cn!=0{goto aQ
}
aR:aj= *_i32(a,uint32(l2)+44)
co=9437421
if aj!=0{goto aS
}
aT:ak=0
N:if ak==0{goto aU
}
a7=ak
aV:cu= *_i32(a,uint32(a7)+12)
if cu==0{goto p
}
cv= *_i32(a,uint32(cu)+40)
if cv==0{goto p
}
cw=Fn7545(m,cv)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
eT= *_i32(a,uint32(a7)+12)
eU= *_i32(a,uint32(eT)+40)
eV=Fn7546(m,cw,eU)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
g=cw
e=eV
f=a4
goto c
aW: *_i32(a,uint32(l0)+8)=1
goto m
al:bU=8991167
if aR!=0{goto aX
}
aY:aT=0
O:if aT!=0{goto aW
}
ee= *_i32(a,uint32(l2)+44)
I=ee
goto am
aX:n=aR
aZ:bV= *_i32(a,uint32(n)+8)
if bV==0{goto q
}
eb=Fn37990(m,bV,8796988)
a=m.M
if eb!=0{goto q
}
aS= *_i32(a,uint32(n)+36)
if aS==0{goto a0
}
ec= *_i32(a,uint32(aS)+8)
ed=Fn37990(m,ec,bU)
a=m.M
if ed==0{aT=n
goto O
}
q:bW= *_i32(a,uint32(n)+24)
if bW!=0{n=bW
goto aZ
}
goto aY
a0:if bU|aS!=0{goto q
}
aT=n
goto O
an:o=I
a1:bY= *_i32(a,uint32(o)+8)
if bY==0{goto r
}
ef=Fn37990(m,bY,8922892)
a=m.M
if ef!=0{goto r
}
aU= *_i32(a,uint32(o)+36)
if aU==0{goto a2
}
eg= *_i32(a,uint32(aU)+8)
eh=Fn37990(m,eg,bX)
a=m.M
if eh==0{ab=o
goto I
}
r:bZ= *_i32(a,uint32(o)+24)
if bZ!=0{o=bZ
goto a1
}
goto ao
a2:if bX|aU!=0{goto r
}
ab=o
goto I
ap:b0=8856155
if I!=0{goto a3
}
a4:ac=0
P:if ac==0{goto n
}
aW=ac
goto aq
a3:p=I
a5:b1= *_i32(a,uint32(p)+8)
if b1==0{goto s
}
ei=Fn37990(m,b1,8922892)
a=m.M
if ei!=0{goto s
}
aV= *_i32(a,uint32(p)+36)
if aV==0{goto a6
}
ej= *_i32(a,uint32(aV)+8)
ek=Fn37990(m,ej,b0)
a=m.M
if ek==0{ac=p
goto P
}
s:b2= *_i32(a,uint32(p)+24)
if b2!=0{p=b2
goto a5
}
goto a4
a6:if b0|aV!=0{goto s
}
ac=p
goto P
a:return 0
ar:au=1
av=c
goto h
at:if aZ!=93{goto a7
}
b8=0
a8:if b8!=0{cd=i
goto au
}
b9=0
J=Fn11465(m,4,i,b9)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
ca=i<<2
if ca!=0{goto a9
}
ba:ae=b9
K=b7
Q:af=int32(*_u8(a,uint32(K)))
if af==0{au=i
av=J
goto h
}
if af==93{au=i
av=J
goto h
}
if i<=ae{au=i
av=J
goto h
}
a0=(af-48)&255
if uint32(a0)<=9{goto bb
}
ae=ae+base.B2i32(af==44)
K=K+1
goto Q
a7:b8=aZ
goto a8
a9:base.MemoryFill(m,J,int32(0),ca)
goto ba
bb:cb=J+ae<<2
cc= *_i32(a,uint32(cb))
eu=base.I32_div_u_s(a0^2147483646,int32(10))
if eu<cc{goto bc
}
bd: *_i32(a,uint32(cb))=cc*10+a0
K=K+1
goto Q
bc:Fn13870(m,1,8960840,0)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
goto bd
p:dq=Fn11434(m)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
*_i32(a,uint32(dq))=0
g=1
e=dq
f=a4
goto c
o:am= *_i32(a,uint32(l2)+44)
cx=9437421
if am!=0{goto be
}
bf:an=0
R:if an==0{goto bg
}
ba=an
bh:cD= *_i32(a,uint32(ba)+12)
if cD==0{goto t
}
L= *_i32(a,uint32(cD)+40)
if L==0{goto t
}
cE=int32(*_u8(a,uint32(L)))
if cE==0{bi=L
ar=1
goto S
}
N=cE
ap=L
bi:if N&255==42{bc=N
bd=ap
goto T
}
if uint32((N-48)&255)<10{bc=N
bd=ap
goto T
}
bb=ap+1
cF=int32(*_u8(a,uint32(bb)))
if cF!=0{N=cF
ap=bb
goto bi
}
bc=0
bd=bb
T:cG=base.B2i32(bc&255==42)
cH=bd+cG
cI=int32(*_u8(a,uint32(cH)))
if cI==0{bi=L
ar=1
goto S
}
be=cI
bf=cH+1
aq=cG
bg=c
bj:if uint32((be-48)&255)<=9{goto bk
}
if be&255!=42{goto bl
}
Fn13870(m,1,8460232,0)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
O=aq
bh=bg
U:cJ=int32(*_u8(a,uint32(bf)))
if cJ!=0{be=cJ
bf=bf+1
aq=O
bg=bh
goto bj
}
e4= *_i32(a,uint32(ba)+12)
e5= *_i32(a,uint32(e4)+40)
cK=1
if uint32(O)<=uint32(cK){goto bm
}
cL=O
bn:bi=e5
ar=cL
S:e6=Fn7546(m,ar,bi)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
g=ar
e=e6
f=c
goto c
aK:q=ag
bo:cf= *_i32(a,uint32(q)+8)
if cf==0{goto u
}
ew=Fn37990(m,cf,8923672)
a=m.M
if ew!=0{goto u
}
a1= *_i32(a,uint32(q)+36)
if a1==0{goto bp
}
ex= *_i32(a,uint32(a1)+8)
ey=Fn37990(m,ex,ce)
a=m.M
if ey==0{ah=q
goto M
}
u:cg= *_i32(a,uint32(q)+24)
if cg!=0{q=cg
goto bo
}
goto aL
bp:if ce|a1!=0{goto u
}
ah=q
goto M
aM:ch=8856155
if ag!=0{goto bq
}
br:ai=0
V:if ai==0{goto o
}
a3=ai
goto aN
bq:r=ag
bs:ci= *_i32(a,uint32(r)+8)
if ci==0{goto v
}
ez=Fn37990(m,ci,8923672)
a=m.M
if ez!=0{goto v
}
a2= *_i32(a,uint32(r)+36)
if a2==0{goto bt
}
eA= *_i32(a,uint32(a2)+8)
eB=Fn37990(m,eA,ch)
a=m.M
if eB==0{ai=r
goto V
}
v:cj= *_i32(a,uint32(r)+24)
if cj!=0{r=cj
goto bs
}
goto br
bt:if ch|a2!=0{goto v
}
ai=r
goto V
aO:eG= *(*int32)(unsafe.Add(a,_consts[48]))
eH= *_i32(a,uint32(cm)+8)
eI= *_i32(a,uint32(b)+16)
eJ=Fn7636(m,eG,eH,eI)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
a4=eJ
goto aP
aQ:Fn11415(m,cn)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
goto aR
aS:s=aj
bu:cp= *_i32(a,uint32(s)+8)
if cp==0{goto w
}
eM=Fn37990(m,cp,8872998)
a=m.M
if eM!=0{goto w
}
a5= *_i32(a,uint32(s)+36)
if a5==0{goto bv
}
eN= *_i32(a,uint32(a5)+8)
eO=Fn37990(m,eN,co)
a=m.M
if eO==0{ak=s
goto N
}
w:cq= *_i32(a,uint32(s)+24)
if cq!=0{s=cq
goto bu
}
goto aT
bv:if co|a5!=0{goto w
}
ak=s
goto N
aU:cr=8856155
if aj!=0{goto bw
}
bx:al=0
W:if al==0{goto p
}
a7=al
goto aV
bw:t=aj
by:cs= *_i32(a,uint32(t)+8)
if cs==0{goto x
}
eP=Fn37990(m,cs,8872998)
a=m.M
if eP!=0{goto x
}
a6= *_i32(a,uint32(t)+36)
if a6==0{goto bz
}
eQ= *_i32(a,uint32(a6)+8)
eR=Fn37990(m,eQ,cr)
a=m.M
if eR==0{al=t
goto W
}
x:ct= *_i32(a,uint32(t)+24)
if ct!=0{t=ct
goto by
}
goto bx
bz:if cr|a6!=0{goto x
}
al=t
goto W
t:cM= *_i32(a,uint32(l1)+16)
if cM==0{d=c
goto b
}
cN= *_i32(a,uint32(cM)+20)
if cN==0{goto i
}
cO=Fn13251(m,cN,8922850,51)
a=m.M
if cO==0{goto i
}
e8= *_i32(a,uint32(cO))
cP= *_i32(a,uint32(e8)+28)
if cP==0{goto i
}
cQ=Fn13251(m,cP,8922807,42)
a=m.M
if cQ==0{goto i
}
cR= *_i32(a,uint32(cQ))
e9= *_i32(a,uint32(cR)+4)
P=Fn11471(m,e9)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
fb=Fn37997(m,P)
a=m.M
cS=Fn37984(m,P,91,fb+1)
a=m.M
if cS!=0{goto bA
}
bB:cT= *_i32(a,uint32(cR))
if cT==0{goto bC
}
fe= *(*int32)(unsafe.Add(a,_consts[48]))
ff=Fn7636(m,fe,cT,P)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
Fn11415(m,P)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
d=ff
goto b
be:u=am
bD:cy= *_i32(a,uint32(u)+8)
if cy==0{goto y
}
eX=Fn37990(m,cy,8872998)
a=m.M
if eX!=0{goto y
}
a8= *_i32(a,uint32(u)+36)
if a8==0{goto bE
}
eY= *_i32(a,uint32(a8)+8)
eZ=Fn37990(m,eY,cx)
a=m.M
if eZ==0{an=u
goto R
}
y:cz= *_i32(a,uint32(u)+24)
if cz!=0{u=cz
goto bD
}
goto bf
bE:if cx|a8!=0{goto y
}
an=u
goto R
bg:cA=8856155
if am!=0{goto bF
}
bG:ao=0
X:if ao==0{goto t
}
ba=ao
goto bh
bF:v=am
bH:cB= *_i32(a,uint32(v)+8)
if cB==0{goto z
}
e0=Fn37990(m,cB,8872998)
a=m.M
if e0!=0{goto z
}
a9= *_i32(a,uint32(v)+36)
if a9==0{goto bI
}
e1= *_i32(a,uint32(a9)+8)
e2=Fn37990(m,e1,cA)
a=m.M
if e2==0{ao=v
goto X
}
z:cC= *_i32(a,uint32(v)+24)
if cC!=0{v=cC
goto bH
}
goto bG
bI:if cA|a9!=0{goto z
}
ao=v
goto X
bk:O=aq+base.B2i32(bg==0)
bh=1
goto U
bl:O=aq
bh=0
goto U
bm:cL=cK
goto bn
i:cU= *_i32(a,uint32(l1)+16)
if cU==0{d=c
goto b
}
cV= *_i32(a,uint32(cU)+20)
if cV==0{goto j
}
cW=Fn13251(m,cV,8923590,48)
a=m.M
if cW==0{goto j
}
fi= *_i32(a,uint32(cW))
cX= *_i32(a,uint32(fi)+28)
if cX==0{goto j
}
cY=Fn13251(m,cX,8923639,41)
a=m.M
if cY==0{goto j
}
cZ= *_i32(a,uint32(cY))
c0= *_i32(a,uint32(cZ))
if c0!=0{goto bJ
}
Q=0
bK:fn= *_i32(a,uint32(l1)+16)
fo= *_i32(a,uint32(fn)+20)
c1=Fn13251(m,fo,8872915,49)
a=m.M
if c1==0{d=Q
goto b
}
fp= *_i32(a,uint32(c1))
c2= *_i32(a,uint32(fp)+28)
if c2==0{d=Q
goto b
}
c3=Fn13251(m,c2,8872965,42)
a=m.M
if c3==0{d=Q
goto b
}
c4= *_i32(a,uint32(c3))
fq= *_i32(a,uint32(c4)+4)
c5=Fn7545(m,fq)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
fs= *_i32(a,uint32(c4)+4)
ft=Fn7546(m,c5,fs)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
g=c5
e=ft
f=Q
goto c
bA:fc=0
*_u8(a,uint32(cS))=uint8(fc)
goto bB
bC:Fn11415(m,P)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
d=c
goto b
j:c6= *_i32(a,uint32(l1)+16)
if c6==0{d=c
goto b
}
c7= *_i32(a,uint32(c6)+20)
if c7==0{goto k
}
c8=Fn13251(m,c7,8872915,49)
a=m.M
if c8==0{goto k
}
fv= *_i32(a,uint32(c8))
c9= *_i32(a,uint32(fv)+28)
if c9==0{goto k
}
da=Fn13251(m,c9,8872965,42)
a=m.M
if da==0{goto k
}
db= *_i32(a,uint32(da))
fw= *_i32(a,uint32(db)+4)
w=Fn7545(m,fw)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
fy= *_i32(a,uint32(db)+4)
R=Fn7546(m,w,fy)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
dc= *_i32(a,uint32(l1)+16)
if dc==0{g=w
e=R
f=c
goto c
}
k= *_i32(a,uint32(dc)+16)
if k==0{g=w
e=R
f=c
goto c
}
fA= *_i32(a,uint32(k)+24)
if fA!=1{g=w
e=R
f=c
goto c
}
bj=k+32
S= *_i32(a,uint32(k)+20)
fB=int32(*_u8(a,uint32(k)+8))
if fB&4!=0{goto bL
}
if S!=0{goto bM
}
*_i32(a,uint32(bj))=0
Y:fG= *_i32(a,uint32(l1)+16)
x= *_i32(a,uint32(fG)+16)
T=0
U= *_i32(a,uint32(x)+20)
y= *_i32(a,uint32(x+32))
fH= *_i32(a,uint32(x)+8)
df=fH&4
if df!=0{goto bN
}
if uint32(U)<=uint32(y){z=T
goto f
}
fK= *_i32(a,uint32(x)+16)
br=y
bs=fK+y<<5+8
bO:fL=int32(*_u8(a,uint32(bs)))
if fL!=0{as=br
goto Z
}
dh=br+1
if U!=dh{br=dh
bs=bs+32
goto bO
}
z=T
f:bt=z
bP:if bt==0{g=w
e=R
f=c
goto c
}
fM= *_i32(a,uint32(bt))
fN= *_i32(a,uint32(fM)+28)
g=w
e=R
f=fN
goto c
bJ:fj= *(*int32)(unsafe.Add(a,_consts[48]))
fk= *_i32(a,uint32(cZ)+4)
fl=Fn7636(m,fj,c0,fk)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
Q=fl
goto bK
k:dj= *_i32(a,uint32(l1)+16)
if dj==0{d=c
goto b
}
l= *_i32(a,uint32(dj)+16)
if l==0{d=c
goto b
}
fO= *_i32(a,uint32(l)+24)
if fO!=1{d=c
goto b
}
bu=l+32
V= *_i32(a,uint32(l)+20)
fP=int32(*_u8(a,uint32(l)+8))
if fP&4!=0{goto bQ
}
if V!=0{goto bR
}
*_i32(a,uint32(bu))=0
aa:fU= *_i32(a,uint32(l1)+16)
A= *_i32(a,uint32(fU)+16)
W=0
X= *_i32(a,uint32(A)+20)
B= *_i32(a,uint32(A+32))
fV= *_i32(a,uint32(A)+8)
dm=fV&4
if dm!=0{goto bS
}
if uint32(X)<=uint32(B){C=W
goto g
}
fY= *_i32(a,uint32(A)+16)
bC=B
bD=fY+B<<5+8
bT:fZ=int32(*_u8(a,uint32(bD)))
if fZ!=0{at=bC
goto ab
}
do=bC+1
if X!=do{bC=do
bD=bD+32
goto bT
}
C=W
g:bE=C
bU:if bE==0{d=c
goto b
}
f0= *_i32(a,uint32(bE))
f1= *_i32(a,uint32(f0)+28)
d=f1
goto b
A: *_i32(a,uint32(bj))=bo
goto Y
ac:bo=S
goto A
bM:fE= *_i32(a,uint32(k)+16)
bm=0
bn=fE+8
bV:fF=int32(*_u8(a,uint32(bn)))
if fF!=0{bo=bm
goto A
}
de=bm+1
if S!=de{bm=de
bn=bn+32
goto bV
}
goto ac
bW:fC= *_i32(a,uint32(k)+16)
bk=0
bl=fC+8
bX:fD=int32(*_u8(a,uint32(bl)))
if fD!=0{bo=bk
goto A
}
dd=bk+1
if S!=dd{bk=dd
bl=bl+16
goto bX
}
goto ac
bL:if S!=0{goto bW
}
*_i32(a,uint32(bj))=0
goto Y
Z:if uint32(U)<=uint32(as){z=T
goto f
}
di= *_i32(a,uint32(x)+16)
if df!=0{goto bY
}
z=di+as<<5
goto f
bN:if uint32(U)<=uint32(y){z=T
goto f
}
fI= *_i32(a,uint32(x)+16)
bp=y
bq=fI+y<<4+8
bZ:fJ=int32(*_u8(a,uint32(bq)))
if fJ!=0{as=bp
goto Z
}
dg=bp+1
if U!=dg{bp=dg
bq=bq+16
goto bZ
}
z=T
goto f
bY:bt=di+as<<4
goto bP
B: *_i32(a,uint32(bu))=bz
goto aa
ad:bz=V
goto B
bR:fS= *_i32(a,uint32(l)+16)
bx=0
by=fS+8
b0:fT=int32(*_u8(a,uint32(by)))
if fT!=0{bz=bx
goto B
}
dl=bx+1
if V!=dl{bx=dl
by=by+32
goto b0
}
goto ad
b1:fQ= *_i32(a,uint32(l)+16)
bv=0
bw=fQ+8
b2:fR=int32(*_u8(a,uint32(bw)))
if fR!=0{bz=bv
goto B
}
dk=bv+1
if V!=dk{bv=dk
bw=bw+16
goto b2
}
goto ad
bQ:if V!=0{goto b1
}
*_i32(a,uint32(bu))=0
goto aa
ab:if uint32(X)<=uint32(at){C=W
goto g
}
dp= *_i32(a,uint32(A)+16)
if dm!=0{goto b3
}
C=dp+at<<5
goto g
bS:if uint32(X)<=uint32(B){C=W
goto g
}
fW= *_i32(a,uint32(A)+16)
bA=B
bB=fW+B<<4+8
b4:fX=int32(*_u8(a,uint32(bB)))
if fX!=0{at=bA
goto ab
}
dn=bA+1
if X!=dn{bA=dn
bB=bB+16
goto b4
}
C=W
goto g
b3:bE=dp+at<<4
goto bU
aG:f3= *(*int32)(unsafe.Add(a,_consts[48]))
f4= *_i32(a,uint32(b5)+8)
f5=Fn7636(m,f3,f4,ad)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
dr=f5
goto aH
aI:Fn11415(m,ds)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
goto aJ
av:base.MemoryFill(m,h,int32(0),ax)
goto aw
d:gl=Fn13254(m)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=gl
dH= *_i32(a,uint32(l2)+12)
if dH==0{goto C
}
aE=j-1
dI=0
if dI<aE{goto b5
}
bL=dI
b6:dJ=2
F=dH
b7:gn= *_i32(a,uint32(F)+4)
if gn!=1{goto l
}
aF= *_i32(a,uint32(F)+44)
dK=9437421
if aF!=0{goto b8
}
b9:aG=0
ae:if aG!=0{goto ca
}
dN=8856155
if aF!=0{goto cb
}
cc:aH=0
af: *_i32(a,uint32(b)+24)=1
Fn7547(m,b+16,bF,F)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
if aH==0{goto e
}
dQ=aH
cd:dR= *_i32(a,uint32(dQ)+12)
if dR==0{goto e
}
aI= *_i32(a,uint32(dR)+40)
if aI==0{goto e
}
gx=Fn37997(m,aI)
a=m.M
dS=Fn37984(m,aI,91,gx+1)
a=m.M
if bG==0{goto ce
}
cf:if dS!=0{goto cg
}
dT=aI
ch:aJ=0
Z=dT
ag:aK=int32(*_u8(a,uint32(Z)))
if aK==0{goto e
}
if aK==93{goto e
}
if j<=aJ{goto e
}
bO=(aK-48)&255
if uint32(bO)<=9{goto ci
}
aJ=aJ+base.B2i32(aK==44)
Z=Z+1
goto ag
ax:D=ay
cj:dw= *_i32(a,uint32(D)+8)
if dw==0{goto D
}
gb=Fn37990(m,dw,8507242)
a=m.M
if gb!=0{goto D
}
bH= *_i32(a,uint32(D)+36)
if bH==0{goto ck
}
gc= *_i32(a,uint32(bH)+8)
gd=Fn37990(m,gc,dv)
a=m.M
if gd==0{az=D
goto K
}
D:dx= *_i32(a,uint32(D)+24)
if dx!=0{D=dx
goto cj
}
goto ay
ck:if dv|bH!=0{goto D
}
az=D
goto K
az:dy=8856155
if ay!=0{goto cl
}
cm:aA=0
ah:if aA==0{goto d
}
dB=aA
goto aA
cl:E=ay
cn:dz= *_i32(a,uint32(E)+8)
if dz==0{goto E
}
ge=Fn37990(m,dz,8507242)
a=m.M
if ge!=0{goto E
}
bI= *_i32(a,uint32(E)+36)
if bI==0{goto co
}
gf= *_i32(a,uint32(bI)+8)
gg=Fn37990(m,gf,dy)
a=m.M
if gg==0{aA=E
goto ah
}
E:dA= *_i32(a,uint32(E)+24)
if dA!=0{E=dA
goto cn
}
goto cm
co:if dy|bI!=0{goto E
}
aA=E
goto ah
aB:base.MemoryFill(m,h,int32(0),ax)
goto aC
aD:dE=dD
goto aE
aF:bK=h+aC<<2
dF= *_i32(a,uint32(bK))
gi=base.I32_div_u_s(bJ^2147483646,int32(10))
if gi<dF{goto cp
}
dG=dF
cq: *_i32(a,uint32(bK))=dG*10+bJ
Y=Y+1
goto L
cp:Fn13870(m,1,8960840,0)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
gk= *_i32(a,uint32(bK))
dG=gk
goto cq
C:Fn11415(m,aw)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
Fn11415(m,h)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
goto m
b5:bL=aE
goto b6
l:d9= *_i32(a,uint32(F)+24)
if d9!=0{F=d9
goto b7
}
goto C
e:if aE<=0{d4=l0
goto ai
}
aL=h
bQ=l0
dW=bL
cr:aa= *_i32(a,uint32(bQ))
aQ=int64(*_i32(a,uint32(aL)))
dX=0
gB=int32(*_u8(a,uint32(aa)+8))
if gB&4!=0{goto cs
}
dZ= *_i32(a,uint32(aa)+16)
gE= *_i32(a,uint32(aa)+12)
d0= *_i32(a,uint32(dZ+(gE|base.I32_wrap_i64(aQ))<<2))
if d0== -1{bR=dX
goto F
}
d1=d0
ct:aM=d1+dZ
gZ= *_i64(a,uint32(aM)+16)
if gZ!=aQ{goto aj
}
gF= *_i32(a,uint32(aM)+24)
if gF!=0{goto aj
}
aN=aM
ak:if aN==0{goto cu
}
bS=aN
cv:gL= *(*int32)(unsafe.Add(a,_consts[49]))
if gL==0{goto cw
}
Fn13803(m,l0)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
*_i32(a,uint32(l0)+8)=1
goto C
b8:G=aF
cx:dL= *_i32(a,uint32(G)+8)
if dL==0{goto G
}
gp=Fn37990(m,dL,8717534)
a=m.M
if gp!=0{goto G
}
bM= *_i32(a,uint32(G)+36)
if bM==0{goto cy
}
gq= *_i32(a,uint32(bM)+8)
gr=Fn37990(m,gq,dK)
a=m.M
if gr==0{aG=G
goto ae
}
G:dM= *_i32(a,uint32(G)+24)
if dM!=0{G=dM
goto cx
}
goto b9
cy:if dK|bM!=0{goto G
}
aG=G
goto ae
ca: *_i32(a,uint32(b)+24)=1
Fn7547(m,b+16,bF,F)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
dQ=aG
goto cd
cb:H=aF
cz:dO= *_i32(a,uint32(H)+8)
if dO==0{goto H
}
gt=Fn37990(m,dO,8717534)
a=m.M
if gt!=0{goto H
}
bN= *_i32(a,uint32(H)+36)
if bN==0{goto cA
}
gu= *_i32(a,uint32(bN)+8)
gv=Fn37990(m,gu,dN)
a=m.M
if gv==0{aH=H
goto af
}
H:dP= *_i32(a,uint32(H)+24)
if dP!=0{H=dP
goto cz
}
goto cc
cA:if dN|bN!=0{goto H
}
aH=H
goto af
ce:base.MemoryFill(m,h,int32(0),ax)
goto cf
cg:dT=dS
goto ch
ci:bP=h+aJ<<2
dU= *_i32(a,uint32(bP))
gy=base.I32_div_u_s(bO^2147483646,int32(10))
if gy<dU{goto cB
}
dV=dU
cC: *_i32(a,uint32(bP))=dV*10+bO
Z=Z+1
goto ag
cB:Fn13870(m,1,8960840,0)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
gA= *_i32(a,uint32(bP))
dV=gA
goto cC
ai:gN= *_i32(a,uint32(d4))
g1=int64(*_i32(a,uint32(h+bL<<(uint(dJ)%32))))
gO=Fn13303(m,gN,g1,b+16)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
if j<=0{goto l
}
aO=j<<(uint(dJ)%32)-4
bT=aE
cD:aP=aO+h
d5= *_i32(a,uint32(aP))
if d5==2147483647{goto cE
}
d7=d5
cF:d8=d7+1
*_i32(a,uint32(aP))=d8
gV= *_i32(a,uint32(aO+aw))
if d8<gV{goto l
}
if bT==0{goto l
}
*_i32(a,uint32(aP))=0
aO=aO-4
bT=bT-1
goto cD
F:aN=bR
goto ak
cs:gY=int64(*_u32(a,uint32(aa)+20))
if uint64(aQ)<uint64(gY){goto cG
}
cH:aN=0
goto ak
cG:gC= *_i32(a,uint32(aa)+16)
dY=gC+base.I32_wrap_i64(aQ)<<4
gD=int32(*_u8(a,uint32(dY)+8))
if gD!=0{bR=dY
goto F
}
goto cH
cI:bR=dX
goto F
aj:d2= *_i32(a,uint32(aM)+12)
if d2!= -1{d1=d2
goto ct
}
goto cI
cu:gG=Fn13254(m)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=gG
gI= *_i32(a,uint32(bQ))
g0=int64(*_i32(a,uint32(aL)))
gJ=Fn13303(m,gI,g0,b)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
bS=gJ
goto cv
cw:d3=dW-1
if d3==0{d4=bS
goto ai
}
aL=aL+4
bQ=bS
dW=d3
goto cr
cE:Fn11415(m,aw)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
Fn11415(m,h)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
Fn13803(m,l0)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
d6=0
*_i32(a,uint32(l0)+8)=d6
Fn13870(m,1,8960840,d6)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
gU= *_i32(a,uint32(aP))
d7=gU
goto cF
}
func Fn8972(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var az,b5,b6,e,b,b7,b8,aA,b9,aB,ca,cb,aC,u,aD,aE int32
var aF,v,aG,w,cc,I,aH,aI,f,x,cd,ce,d,aJ,aK,cf int32
var aL,cg,aM,y,J,aN,ch,ci,cj,ck,cl,aO,aP,cm,cn,aQ int32
var aR,co,g,aS,cp,cq,cr,aT,cs,aU,aV,ct,cu,cv,cw,h int32
var cx,cy,cz,cA,cB,cC,cD,cE,cF,i,cG,cH,aW,p,cI,aX int32
var K,L,aY,aZ,cJ,a0,cK,cL,cM,cN,cO,cP,cQ,a1,cR,cS int32
var cT,cU,z,cV,cW,A,a2,N,cX,cY,a3,cZ,c0,c1,c2,c3 int32
var a4,O,P,a5,c4,a6,c5,c6,a7,Q,a8,R,q,c7,c8,c9 int32
var a9,da,ba,bb,S,bc,T,U,db,bd,V,dc,dd,be,de,bf int32
var bg,W,bh,bi,n,X,df,dg,bj,Y,dh,Z,di,dj,bk,dk int32
var bl,bm,bn,bo,B,dl,aa,dm,ab,dn,do,bp,ac,dp,ad,C int32
var bq,ae,dq,af,dr,ds,br,dt,bs,bt,bu,bv,j,bw,ag,du int32
var ah,dv,dw,bx,dx,by,ai,bz,bA,dy,dz,bB,dA,bC,bD,aj int32
var dB,ak,dC,dD,dE,bE,k,dF,l,o,bF,bG,dG,dH,dI,al int32
var dJ,am,dK,dL,bH,an,dM,ao,D,ap,dN,aq,dO,dP,bI,dQ int32
var bJ,bK,bL,dR,dS,r,bM,bN,bO,dT,dU,s,c,dV,bP,dW int32
var dX,dY,bQ,dZ,d0,bR,d1,ar,d2,as,d3,d4,d5,at,bS,d6 int32
var d7,au,d8,av,d9,ea,eb,aw,bT,ec,ed,bU,bV,ee,ef,eg int32
var bW int32
var eh,t,E,bX,bY,F,bZ,b0,ax,G,b1,b2,H,b3,b4 int64
var ay float64
_,_,_,_,_,_,_,_,_,_,_=cm,c8,dc,di,dr,dv,dC,dO,dT,d3,d9
az=0
b5=m.G0
b6=m.G4
if b5-b6<65536{goto j
}
e=m.G0
b=e+ -64
m.G0=b
b7=int32(*_u8(a,uint32(l0)+4))
if b7&32!=0{goto c
}
b8= *(*int32)(unsafe.Add(a,_consts[50]))
if uint32(b)<=uint32(b8){goto k
}
if l6==0{goto l
}
u=l6
m:aD= *_i32(a,uint32(l0)+20)
if aD==0{goto c
}
aE=0
aF=20
v=l4+aF
aG=e+ -2
w=e+ -1
cc= *_i32(a,uint32(l0)+16)
I=base.B2i32(l7==2)
aH=az
aI=aD
f=cc
x=az
n:cd=int32(*_u8(a,uint32(l0)+8))
if cd&4!=0{goto o
}
ce= *_i32(a,uint32(f)+24)
eh= *_i64(a,uint32(f)+16)
t=eh
d=ce
aJ=x
aK=f+32
p:cf=int32(*_u8(a,uint32(f)+8))
switch cf{case 0:goto b
default:aM=1
y=f
case 12:goto q
}
r:if d!=0{goto s
}
aP=0
*_i32(a,uint32(b)+24)=aP
*_i32(a,uint32(b)+28)=aP
e:aQ=int32(*_u8(a,uint32(y)+8))
if aQ==10{goto t
}
g=y
aS=aQ
u:switch aS&255-1{case 0,8:goto b
default:case 6:goto f
case 7:goto v
}
w:c6= *_i32(a,uint32(b)+24)
a7= *_i32(a,uint32(b)+28)
Q= *_i32(a,uint32(l1))
if Q!=0{goto x
}
if l4==0{goto y
}
bc= *_i32(a,uint32(l4)+16)
bd=bc
V=bc
z:dc=Fn13743(m,l1,V,0)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
be= *_i32(a,uint32(l1))
de= *_i32(a,uint32(be)+16)
bf=de
bg=be
W=bd
bh=V
A:if W!=0{goto B
}
C:bi= *_i32(a,uint32(l1))
*_i32(a,uint32(bi)+16)=bh
n=bi
X=0
g:if a7!=0{goto D
}
if l2!=0{goto E
}
B=n
F:if t<0{goto G
}
do=0
*_u8(a,uint32(b)+63)=uint8(do)
bp=w
F=t
H:ac=bp-1
bZ=10
b0=base.I64_div_u_s(F,bZ)
dp=base.I32_wrap_i64(F-b0*bZ)|48
*_u8(a,uint32(ac))=uint8(dp)
if 9<uint64(F){bp=ac
F=b0
goto H
}
ad=ac
I:C=w-ad
if B!=0{goto J
}
af=C
K:dr=Fn13743(m,l1,af,0)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
br= *_i32(a,uint32(l1))
dt= *_i32(a,uint32(br)+16)
bs=br
bt=dt
bu=af
L:if C!=0{goto M
}
N:bv= *_i32(a,uint32(l1))
*_i32(a,uint32(bv)+16)=bu
j=bv
O:if X==0{goto P
}
if j==0{goto Q
}
dA= *_i32(a,uint32(j)+16)
bC=j
bD=dA
R:aj=bD+1
dB= *_i32(a,uint32(l1)+4)
if uint32(aj)<uint32(dB){bE=bC
k=aj
goto S
}
ak=aj
T:dC=Fn13743(m,l1,ak,0)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE= *_i32(a,uint32(l1))
bE=dE
k=ak
S:dF=61
*_u8(a,uint32(bE+k+19))=uint8(dF)
l= *_i32(a,uint32(l1))
*_i32(a,uint32(l)+16)=k
o=g
U:bF=int32(*_u8(a,uint32(o)+8))
if bF!=8{goto V
}
bU= *_i32(a,uint32(o))
bV= *_i32(a,uint32(bU)+16)
ee= *_i32(a,uint32(bV)+348)
if ee!=0{o=bU+48
goto U
}
ef= *_i32(a,uint32(bV)+4)
*_i32(a,uint32(b))=ef
Fn13880(m,8850022,b)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
b:bW=aI-1
if bW!=0{aH=d
aI=bW
f=aK
x=aJ
goto n
}
c:m.G0=b- -64
return
j:base.Wasm_trap_unreachable()
for{}
k:aA=0
Fn13876(m,aA,9479136,aA)
a=m.M
b9=m.ExcPending
if b9==0{goto c
}
a:return
l:aB= *(*int32)(unsafe.Add(a,_consts[51]))
ca= *(*int32)(unsafe.Add(a,_consts[52]))
cb= *_i32(a,uint32(aB)+16)
if cb!=0{goto W
}
aC=ca
X:u=aC
goto m
W:aC=aB
goto X
o:t=base.I64_extend_i32_u(x)
d=aH
aJ=x+1
aK=f+16
goto p
q:aL= *_i32(a,uint32(f))
cg=int32(*_u8(a,uint32(aL)+8))
if cg==0{goto b
}
aM=0
y=aL
goto r
Y:cm=Fn11837(m,d,e+-32,e+-36,e+-40)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
goto e
s:J=d+20
*_i32(a,uint32(b)+28)=J
aN= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+24)=aN
if l5!=0{goto Z
}
aO=aN
aa: *_i32(a,uint32(b)+24)=aO
*_i32(a,uint32(b)+28)=J
goto e
Z:ch= *_i32(a,uint32(l5))
ci=Fn13549(m,ch,d,aM)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if ci!=0{goto b
}
ck=int32(*_u8(a,uint32(J)))
if ck==0{goto Y
}
cl= *_i32(a,uint32(d)+16)
aO=cl
goto aa
f:if d!=0{goto ab
}
*_i64(a,uint32(b)+16)=t
i=Fn13850(m,e+-32,0,9012999,e+-48)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if base.B2i32(l2!=aE)&base.B2i32(l4!=aE)!=0{goto ac
}
if l4!=0{goto ad
}
a1= *_i32(a,uint32(b)+32)
if l2!=0{goto ae
}
cT=Fn13785(m,a1,i,9326898,3)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
z=cT
d:cV= *_i32(a,uint32(b)+32)
Fn11415(m,cV)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
A=z
h:a2= *_i32(a,uint32(l0)+4)
if a2&64==0{goto af
}
ag:N=0
cX=int32(*_u8(a,uint32(g)+8))
switch cX-7{case 0:goto ah
case 1:goto ai
default:O=N
P=N
}
i:a5=0
Fn8972(m,O,l1,a5,a5,A,P,u,l7)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
a6= *_i32(a,uint32(l0)+4)
if a6&64==0{goto aj
}
ak:Fn11415(m,A)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
goto b
v:cp= *_i32(a,uint32(g))
cq= *_i32(a,uint32(cp)+16)
cr=int32(*_u8(a,uint32(cq)+19))
if cr&16!=0{goto w
}
aT=0
Fn10898(m,aT,8192,9552490,aT)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto f
t:aR= *_i32(a,uint32(y))
co=int32(*_u8(a,uint32(aR)+16))
g=aR+8
aS=co
goto u
ab:aU= *_i32(a,uint32(b)+24)
aV= *_i32(a,uint32(b)+28)
if l7==2{goto al
}
cv=Fn9404(m,aV,aU)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
h=cv
am:if l4!=0{goto an
}
cC= *_i32(a,uint32(h)+16)
cD=Fn13785(m,h+20,cC,9326898,3)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
Fn11415(m,h)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
A=cD
goto h
al:ct=Fn9408(m,aV,aU)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
h=ct
goto am
an:cx= *_i32(a,uint32(l4)+16)
cy= *_i32(a,uint32(h)+16)
cz=Fn13786(m,v,cx,h+20,cy,9326895,6)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
Fn11415(m,h)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
A=cz
goto h
ac:cH= *_i32(a,uint32(l4)+16)
aW=cH+(l3+i)
p=Fn11462(m,(aW+34)&-8)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
aX=aW+6
*_i32(a,uint32(p)+16)=aX
*_i64(a,uint32(p)+8)=0
*_i64(a,uint32(p))=94489280513
K=p+20
L= *_i32(a,uint32(l4)+16)
if L!=0{goto ao
}
ap:aY=K+L
if l3!=0{goto aq
}
ar:aZ=l3+aY
if i!=0{goto as
}
at:a0=i+aZ
cK=int32(*(*uint16)(unsafe.Add(a,_consts[53])))
*_u16(a,uint32(a0)+4)=uint16(cK)
cL= *(*int32)(unsafe.Add(a,_consts[54]))
*_i32(a,uint32(a0))=cL
cM=0
*_u8(a,uint32(K+aX))=uint8(cM)
z=p
goto d
ao:base.MemoryCopy(m,K,v,L)
goto ap
aq:base.MemoryCopy(m,aY,l2,l3)
goto ar
as:cJ= *_i32(a,uint32(b)+32)
base.MemoryCopy(m,aZ,cJ,i)
goto at
ad:cN= *_i32(a,uint32(l4)+16)
cO= *_i32(a,uint32(b)+32)
cP=Fn13786(m,v,cN,cO,i,9326895,6)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
z=cP
goto d
ae:cR=Fn13786(m,l2,l3,a1,i,9326898,3)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
z=cR
goto d
af: *_i32(a,uint32(l0)+4)=a2|32
goto ag
ai:a3= *_i32(a,uint32(g))
cZ= *_i32(a,uint32(a3)+20)
c0= *_i32(a,uint32(cZ)+56)
c1=m.T0[c0].(func(*base.Module,int32)int32)(m,a3)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
c3=int32(*_u8(a,uint32(g)+8))
if c3==8{goto au
}
a4=0
av:O=c1
P=a4
goto i
ah:cY= *_i32(a,uint32(g))
O=cY
P=N
goto i
au:a4=g
goto av
aj: *_i32(a,uint32(l0)+4)=a6& -97
goto ak
aw:T= *_i32(a,uint32(l4)+16)
U=T+q
db= *_i32(a,uint32(l1)+4)
if uint32(U)<uint32(db){bf=q
bg=S
W=T
bh=U
goto A
}
bd=T
V=U
goto z
x:a8= *_i32(a,uint32(Q)+16)
R= *_i32(a,uint32(u)+16)
q=a8+R
c7= *_i32(a,uint32(l1)+4)
if uint32(c7)<=uint32(q){goto ax
}
ba=Q
bb=a8
ay:if R!=0{goto az
}
aA:S= *_i32(a,uint32(l1))
*_i32(a,uint32(S)+16)=q
if l4!=0{goto aw
}
n=S
X=1
goto g
ax:c8=Fn13743(m,l1,q,0)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
a9= *_i32(a,uint32(l1))
da= *_i32(a,uint32(a9)+16)
ba=a9
bb=da
goto ay
az:base.MemoryCopy(m,ba+bb+20,u+aF,R)
goto aA
y:n=0
X=1
goto g
B:base.MemoryCopy(m,bf+bg+20,v,W)
goto C
D:Fn9409(m,l1,a7,c6,I)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg= *_i32(a,uint32(l1))
j=dg
goto O
E:if n!=0{goto aB
}
Z=l3
aC:di=Fn13743(m,l1,Z,0)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
bk= *_i32(a,uint32(l1))
dk= *_i32(a,uint32(bk)+16)
bl=Z
bm=dk
bn=bk
aD:if l3!=0{goto aE
}
aF:bo= *_i32(a,uint32(l1))
*_i32(a,uint32(bo)+16)=bl
B=bo
goto F
aB:bj= *_i32(a,uint32(n)+16)
Y=bj+l3
dh= *_i32(a,uint32(l1)+4)
if uint32(Y)<uint32(dh){bl=Y
bm=bj
bn=n
goto aD
}
Z=Y
goto aC
aE:base.MemoryCopy(m,bm+bn+20,l2,l3)
goto aF
G:dl=0
*_u8(a,uint32(b)+63)=uint8(dl)
aa=aG
E=0-t
aG:bX=10
bY=base.I64_div_u_s(E,bX)
dm=base.I32_wrap_i64(E-bY*bX)|48
*_u8(a,uint32(aa))=uint8(dm)
ab=aa-1
if 9<uint64(E){aa=ab
E=bY
goto aG
}
dn=45
*_u8(a,uint32(ab))=uint8(dn)
ad=ab
goto I
J:bq= *_i32(a,uint32(B)+16)
ae=bq+C
dq= *_i32(a,uint32(l1)+4)
if uint32(ae)<uint32(dq){bs=B
bt=bq
bu=ae
goto L
}
af=ae
goto K
M:base.MemoryCopy(m,bs+bt+20,ad,C)
goto N
P:if j==0{goto aH
}
bw= *_i32(a,uint32(j)+16)
ag=bw+3
du= *_i32(a,uint32(l1)+4)
if uint32(ag)<uint32(du){by=j
ai=ag
bz=bw
goto aI
}
ah=ag
aJ:dv=Fn13743(m,l1,ah,0)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
bx= *_i32(a,uint32(l1))
dx= *_i32(a,uint32(bx)+16)
by=bx
ai=ah
bz=dx
aI:bA=by+bz
dy=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
*_u8(a,uint32(bA)+22)=uint8(dy)
dz=int32(*(*uint16)(unsafe.Add(a,_consts[56])))
*_u16(a,uint32(bA)+20)=uint16(dz)
bB= *_i32(a,uint32(l1))
*_i32(a,uint32(bB)+16)=ai
bC=bB
bD=ai
goto R
aH:ah=3
goto aJ
Q:ak=1
goto T
V:switch bF-3{case 0:goto aK
case 1:goto aL
case 2:goto aM
case 3:goto aN
default:}
if l==0{goto aO
}
ar=k+1
d2= *_i32(a,uint32(l1)+4)
if uint32(ar)<uint32(d2){at=ar
bS=l
goto aP
}
as=ar
aQ:d3=Fn13743(m,l1,as,0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
d5= *_i32(a,uint32(l1))
at=as
bS=d5
aP:d6=48
*_u8(a,uint32(at+bS+19))=uint8(d6)
d7= *_i32(a,uint32(l1))
*_i32(a,uint32(d7)+16)=at
goto b
aK:if l==0{goto aR
}
au=k+1
d8= *_i32(a,uint32(l1)+4)
if uint32(au)<uint32(d8){aw=au
bT=l
goto aS
}
av=au
aT:d9=Fn13743(m,l1,av,0)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
eb= *_i32(a,uint32(l1))
aw=av
bT=eb
aS:ec=49
*_u8(a,uint32(aw+bT+19))=uint8(ec)
ed= *_i32(a,uint32(l1))
*_i32(a,uint32(ed)+16)=aw
goto b
aM:ay= *_f64(a,uint32(o))
dS=m.G0
r=dS-1088
m.G0=r
bM=1
bN= *(*int32)(unsafe.Add(a,_consts[57]))
if uint32(bN)<=uint32(bM){goto aU
}
bO=bN
aV:dT=Fn13800(m,ay,bO,46,69,r)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
s=Fn37997(m,r)
a=m.M
c=Fn11462(m,(s+28)&-8)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
*_i32(a,uint32(c)+16)=s
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
bP=c+20
if s!=0{goto aW
}
aX:dW=0
*_u8(a,uint32(s+bP))=uint8(dW)
if base.F64_ne(ay,ay)!=0{goto aY
}
bQ=534
aZ: *_i32(a,uint32(c)+4)=bQ
m.G0=r+1088
dZ= *_i32(a,uint32(c)+16)
Fn9409(m,l1,c+20,dZ,I)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
bR= *_i32(a,uint32(c)+4)
if bR&64!=0{goto b
}
if bR&128!=0{goto a0
}
Fn11415(m,c)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
goto b
aL:ax= *_i64(a,uint32(o))
if ax<0{goto a1
}
dL=0
*_u8(a,uint32(b)+63)=uint8(dL)
bH=w
H=ax
a2:an=bH-1
b3=10
b4=base.I64_div_u_s(H,b3)
dM=base.I32_wrap_i64(H-b4*b3)|48
*_u8(a,uint32(an))=uint8(dM)
if 9<uint64(H){bH=an
H=b4
goto a2
}
ao=an
a3:D=w-ao
if l!=0{goto a4
}
aq=D
a5:dO=Fn13743(m,l1,aq,0)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
bI= *_i32(a,uint32(l1))
dQ= *_i32(a,uint32(bI)+16)
bJ=dQ
bK=bI
bL=aq
a6:if D!=0{goto a7
}
a8:dR= *_i32(a,uint32(l1))
*_i32(a,uint32(dR)+16)=bL
goto b
aN:bG= *_i32(a,uint32(o))
dG= *_i32(a,uint32(bG)+16)
Fn9409(m,l1,bG+20,dG,I)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
goto b
a1:dI=0
*_u8(a,uint32(b)+63)=uint8(dI)
al=aG
G=0-ax
a9:b1=10
b2=base.I64_div_u_s(G,b1)
dJ=base.I32_wrap_i64(G-b2*b1)|48
*_u8(a,uint32(al))=uint8(dJ)
am=al-1
if 9<uint64(G){al=am
G=b2
goto a9
}
dK=45
*_u8(a,uint32(am))=uint8(dK)
ao=am
goto a3
a4:ap=D+k
dN= *_i32(a,uint32(l1)+4)
if uint32(ap)<uint32(dN){bJ=k
bK=l
bL=ap
goto a6
}
aq=ap
goto a5
a7:base.MemoryCopy(m,bJ+bK+20,ao,D)
goto a8
aU:bO=bM
goto aV
aW:base.MemoryCopy(m,bP,r,s)
goto aX
aY:Fn13644(m,6)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
dY= *_i32(a,uint32(c)+4)
bQ=dY|512
goto aZ
a0:Fn38023(m,c)
a=m.M
goto b
aO:as=1
goto aQ
aR:av=1
goto aT
}
func Fn9852(m*base.Module,l0 int32){a:=m.M
var dv,dw,dx,k,dy,dz,dA,I,C,dB,bp,dC,J,dD,am,dE int32
var bq,dF,dG,dH,br,dI,an,ao,q,dJ,bs,dK,dL,s,dM,bt int32
var dN,b,l,dO,dP,c,dQ,ap,aq,bu,dR,dS,bv,K,dT,bw int32
var bx,ar,as,dU,dV,by,dW,dX,dY,bz,dZ,d0,bA,d1,d2,d3 int32
var bB,d4,d5,d6,d7,d8,d9,ea,eb,n,ec,ed,ee,ef,bC,eg int32
var bD,j,at,eh,ei,au,bE,bF,bG,t,ej,ek,el,av,em,aw int32
var bH,bI,bJ,u,en,eo,ep,eq,er,bK,D,v,es,bL,et,ax int32
var ay,bM,bN,bO,L,bP,N,bQ,bR,eu,bS,bT,az,ev,bU,ew int32
var aA,ex,bV,ey,aB,ez,eA,eB,eC,eD,eE,eF,aC,eG,eH,eI int32
var eJ,o,eK,eL,eM,eN,eO,eP,eQ,eR,p,bW,eS,eT,eU,bX int32
var eV,bY,eW,aD,bZ,b0,b1,E,d,b2,w,aE,aF,eX,eY,b3 int32
var O,eZ,b4,b5,aG,aH,e0,e1,e2,e3,P,b6,e4,e5,b7,b8 int32
var aI,b9,e6,e7,Q,ca,cb,cc,cd,R,e8,ce,e9,cf,cg,ch int32
var aJ,ci,aK,fa,fb,cj,fc,ck,fd,aL,cl,fe,x,ff,cm,fg int32
var aM,aN,cn,co,cp,S,cq,T,cr,cs,fh,fi,fj,aO,fk,fl int32
var fm,fn,fo,fp,fq,ct,fr,cu,fs,cv,aP,U,ft,cw,fu,cx int32
var fv,cy,aQ,V,e,y,aR,aS,fw,fx,cz,W,fy,cA,cB,aT int32
var aU,fz,fA,fB,fC,fD,fE,f,z,aV,aW,fF,fG,cC,X,fH int32
var cD,cE,aX,aY,fI,fJ,fK,fL,fM,aZ,cF,cG,cH,F,g,cI int32
var A,a0,a1,fN,fO,cJ,Y,fP,cK,cL,a2,a3,fQ,fR,fS,fT int32
var h,B,a4,a5,fU,fV,cM,Z,fW,cN,cO,a6,a7,fX,fY,fZ int32
var f0,f1,f2,f3,cP,f4,cQ,f5,i,cR,f6,f7,f8,cS,a8,cT int32
var a9,ba,f9,cU,ga,aa,cV,cW,ab,bb,gb,cX,ac,gc,gd,ge int32
var gf,gg,cY,gh,gi,bc,ad,gj,gk,bd,cZ,c0,c1,be,gl,c2 int32
var c3,gm,gn,gp,bf,gq,c4,bg,ae,gr,gs,gt,c5,gu,gv,gw int32
var c6,bh,bi,af,c7,G,bj,c8,bk,gx,c9,da,db,gy,gz,gA int32
var gB,gC,gD,bl,ag,dc,bm,gE,dd,bn,H,de,gF,gG,gH,df int32
var gI,gJ,gK,dg,ah,dh,r,gL,gM,ai,aj,gN,gO,gP,gQ,bo int32
var gR,gS,ak,gT,gU,gV,gW,gX,di,gY,gZ,g0,g1,g2,g3,g4 int32
var al,g5,dj,dk int32
var dl,g6,g7,g8,dm,dn,g9,ha,do,dp,hb,hc,dq,dr,hd,he int64
var hf,hg,ds,dt,hh,du int64
_,_=f2,g2
dv=m.G0
dw=m.G4
if dv-dw<65536{goto P
}
dx=m.G0
k=dx-32
m.G0=k
if l0==0{goto g
}
dy= *(*int32)(unsafe.Add(a,_consts[58]))
if dy&5==0{goto g
}
dz= *_i32(a,uint32(l0)+16)
if dz==28091176{goto g
}
dA= *_i32(a,uint32(l0)+16)
if dA==28091552{goto g
}
I= *_i32(a,uint32(l0)+16)
C=Fn11640(m,I,l0,8984818,4,0,k+16)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
bp=Fn11640(m,I,l0,8965495,7,0,k+16)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
J=Fn11640(m,I,l0,8947381,4,0,k+16)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
am=Fn11640(m,I,l0,8928476,4,0,k+16)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
bq=0
dF=int32(*_u8(a,uint32(C)+8))
switch dF-4{case 0:goto Q
default:case 2:q=bq
goto q
}
br=9844351
dI=Fn37997(m,br)
a=m.M
an=dI+1
ao=Fn38022(m,an)
a=m.M
if ao==0{goto D
}
if an==0{goto D
}
base.MemoryCopy(m,ao,br,an)
D:q=ao
q:dJ=int32(*_u8(a,uint32(bp)+8))
bs=6
dK=int32(*_u8(a,uint32(J)+8))
if dK!=bs{goto R
}
S:if dJ==bs{goto T
}
s=0
U:Fn13640(m,am)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
bt= *(*int32)(unsafe.Add(a,_consts[58]))
if bt&1!=0{goto V
}
cQ=bt
W:if cQ&4!=0{goto X
}
Y:if q==0{goto g
}
Fn38023(m,q)
a=m.M
g:m.G0=k+32
return
P:base.Wasm_trap_unreachable()
for{}
a:return
Q:dl= *_i64(a,uint32(C))
if dl==0{q=bq
goto q
}
*_i64(a,uint32(k))=dl
dG=Fn9949(m,9012999,k)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
q=dG
goto q
R:Fn13646(m,J)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
goto S
T:s=bp
goto U
V:dN=m.G0
b=dN-112
m.G0=b
l= *_i32(a,uint32(l0)+16)
dO= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(b)+104)=dO
g6= *(*int64)(unsafe.Add(a,_consts[60]))
*_i64(a,uint32(b)+96)=g6
g7= *(*int64)(unsafe.Add(a,_consts[61]))
*_i64(a,uint32(b)+88)=g7
dP=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if dP!=0{goto Z
}
c=b+88
dQ=10
ap= *_i32(a,uint32(c)+4)
if ap==0{goto r
}
aq= *_i32(a,uint32(c))
if aq==0{goto r
}
bu=1
if uint32(ap-bu)<uint32(aq+bu){goto r
}
dR= *_i32(a,uint32(c)+8)
ar=dR
as=aq
E: *_u8(a,uint32(ar+as))=uint8(dQ)
dU= *_i32(a,uint32(c)+8)
dV= *_i32(a,uint32(c))
by=1
dW=0
*_u8(a,uint32(dU+dV+by))=uint8(dW)
dX= *_i32(a,uint32(c))
*_i32(a,uint32(c))=dX+by
dY=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
bz=dY
aa:dZ= *_i32(a,uint32(l)+4)
if s!=0{goto ab
}
bA=9844351
ac:d1= *_i32(a,uint32(J))
d2= *_i32(a,uint32(am))
Fn10154(m,b+88,bz,dZ+20,bA,d1+20,d2)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
bB=0
d4= *(*int32)(unsafe.Add(a,_consts[63]))
if l0==d4{n=bB
goto c
}
d5= *(*int32)(unsafe.Add(a,_consts[64]))
if d5==l0{n=1
goto c
}
d6= *(*int32)(unsafe.Add(a,_consts[65]))
if d6==l0{n=2
goto c
}
d7= *(*int32)(unsafe.Add(a,_consts[66]))
if d7==l0{n=3
goto c
}
d8= *(*int32)(unsafe.Add(a,_consts[67]))
if d8==l0{n=4
goto c
}
d9= *(*int32)(unsafe.Add(a,_consts[68]))
if d9==l0{n=5
goto c
}
ea= *(*int32)(unsafe.Add(a,_consts[69]))
if ea==l0{n=6
goto c
}
eb= *(*int32)(unsafe.Add(a,_consts[70]))
if l0!=eb{goto ad
}
n=7
c:ec=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
Fn10155(m,b+88,bB,n<<4+28082368,ec)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
ae:bC=Fn11640(m,l,l0,8530658,8,1,b+72)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
if bC==0{goto F
}
bD=1
j=bC
at=0
af:eh=int32(*_u8(a,uint32(j)+8))
if eh==8{goto ag
}
bY=at
ah:if bY==0{goto F
}
eW=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if eW!=0{E=23640176
goto j
}
hc= *(*int64)(unsafe.Add(a,_consts[71]))
dq=1
dr=hc-dq
if uint64(dr)<=uint64(dq){goto ai
}
aj:E=23640368
j:d=b+88
b2= *_i32(a,uint32(E)+76)
w=Fn37997(m,b2)
a=m.M
aE= *_i32(a,uint32(d)+4)
if aE==0{goto s
}
aF= *_i32(a,uint32(d))
if aF==0{goto s
}
if uint32(aE-1)<uint32(w+aF){goto s
}
eX= *_i32(a,uint32(d)+8)
aG=eX
aH=aF
G:if w!=0{goto ak
}
al:e0= *_i32(a,uint32(d)+8)
e1= *_i32(a,uint32(d))
e2=0
*_u8(a,uint32(e0+e1+w))=uint8(e2)
e3= *_i32(a,uint32(d))
*_i32(a,uint32(d))=e3+w
F:P= *(*int32)(unsafe.Add(a,_consts[72]))
b6=P<<2
e4= *_i32(a,uint32(b6)+uint32(_consts[63]))
if e4!=0{goto am
}
an: *_i32(a,uint32(b6)+uint32(_consts[63]))=l0
b7=P+1
if b7!=8{goto ao
}
b8=0
ap: *(*int32)(unsafe.Add(a,_consts[72]))=b8
aI=P<<4
b9=aI+28082368
e6=Fn13254(m)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
*_i32(a,uint32(aI)+uint32(_consts[73]))=e6
*_i32(a,uint32(aI)+uint32(_consts[74]))=775
Q= *(*int32)(unsafe.Add(a,_consts[75]))
if Q==0{goto t
}
ca= *_i32(a,uint32(Q)+4)
if ca==0{goto t
}
cb= *_i32(a,uint32(Q)+12)
if cb==0{goto t
}
cc=1
if ca==cc{ci=cc
aK=Q
goto H
}
cd=0
R=cb
aq:e8= *_i32(a,uint32(R+208))
ce=1
Fn10160(m,b9,R,e8,ce,ce)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
cf=1
cg=cd+cf
ch= *(*int32)(unsafe.Add(a,_consts[75]))
aJ= *_i32(a,uint32(ch)+4)
if uint32(cg)<uint32(aJ-cf){cd=cg
R=R+160
goto aq
}
if aJ!=0{ci=aJ
aK=ch
goto H
}
cj=0
ar:fc= *(*int32)(unsafe.Add(a,_consts[19]))
ck=1
Fn10160(m,b9,cj,fc,ck,ck)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
t:aL= *_i32(a,uint32(b)+96)
cl= *(*int32)(unsafe.Add(a,_consts[76]))
if cl!=0{goto as
}
at: *(*int32)(unsafe.Add(a,_consts[76]))=aL
fe=int32(*(*uint8)(unsafe.Add(a,_consts[77])))
if fe==0{goto au
}
av:fi=int32(*(*uint8)(unsafe.Add(a,_consts[78])))
if fi==1{goto aw
}
ax:fo=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
if fo==0{goto k
}
fp= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(b)+64)=fp
he= *(*int64)(unsafe.Add(a,_consts[60]))
*_i64(a,uint32(b)+56)=he
hf= *(*int64)(unsafe.Add(a,_consts[61]))
*_i64(a,uint32(b)+48)=hf
fq= *(*int32)(unsafe.Add(a,_consts[80]))
ct=Fn13251(m,fq,8847392,20)
a=m.M
if ct!=0{goto ay
}
aP=0
az:if aP!=0{goto aA
}
U=0
aB:ft= *(*int32)(unsafe.Add(a,_consts[80]))
cw=Fn13251(m,ft,8847372,19)
a=m.M
if cw!=0{goto aC
}
aQ=0
aD:if aQ!=0{goto aE
}
V=0
aF:if U!=0{goto aG
}
aH:fD=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
Fn10153(m,b+48,fD,8715711)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
f=b+48
z=Fn37997(m,aL)
a=m.M
aV= *_i32(a,uint32(f)+4)
if aV==0{goto u
}
aW= *_i32(a,uint32(f))
if aW==0{goto u
}
if uint32(aV-1)<uint32(z+aW){goto u
}
fF= *_i32(a,uint32(f)+8)
aX=fF
aY=aW
I:if z!=0{goto aI
}
aJ:fI= *_i32(a,uint32(f)+8)
fJ= *_i32(a,uint32(f))
fK=0
*_u8(a,uint32(fI+fJ+z))=uint8(fK)
fL= *_i32(a,uint32(f))
*_i32(a,uint32(f))=fL+z
fM=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if fM!=0{F=23640176
goto l
}
hg= *(*int64)(unsafe.Add(a,_consts[71]))
ds=1
dt=hg-ds
if uint64(dt)<=uint64(ds){goto aK
}
aL:F=23640368
l:g=b+48
cI= *_i32(a,uint32(F)+28)
A=Fn37997(m,cI)
a=m.M
a0= *_i32(a,uint32(g)+4)
if a0==0{goto v
}
a1= *_i32(a,uint32(g))
if a1==0{goto v
}
if uint32(a0-1)<uint32(A+a1){goto v
}
fN= *_i32(a,uint32(g)+8)
a2=fN
a3=a1
J:if A!=0{goto aM
}
aN:fQ= *_i32(a,uint32(g)+8)
fR= *_i32(a,uint32(g))
fS=0
*_u8(a,uint32(fQ+fR+A))=uint8(fS)
fT= *_i32(a,uint32(g))
*_i32(a,uint32(g))=fT+A
if V!=0{goto aO
}
aP:f1= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b))=f1
f2=Fn10895(m,8635152,b)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
cP= *_i32(a,uint32(b+48)+8)
if cP!=0{goto aQ
}
k:m.G0=b+112
f4= *(*int32)(unsafe.Add(a,_consts[58]))
cQ=f4
goto W
Z:bz=1
goto aa
r:dS= *_i32(a,uint32(c)+8)
bv=1025
K=Fn38025(m,dS,ap+bv)
a=m.M
*_i32(a,uint32(c)+8)=K
dT= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=dT+bv
bw= *_i32(a,uint32(c))
if bw!=0{ar=K
as=bw
goto E
}
bx=0
*_u8(a,uint32(K))=uint8(bx)
ar=K
as=bx
goto E
ab:d0= *_i32(a,uint32(s))
bA=d0+20
goto ac
ad:ee=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
Fn10156(m,b+88,ee)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
goto ae
ag:if bD&1!=0{goto aR
}
av=at
aS:em=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if em!=0{u=23640176
goto m
}
ha= *(*int64)(unsafe.Add(a,_consts[71]))
do=1
dp=ha-do
if uint64(dp)<=uint64(do){goto aT
}
aU:u=23640368
m:en= *_i32(a,uint32(u)+84)
*_i32(a,uint32(b)+16)=en
eo= *_i32(a,uint32(u)+68)
Fn9948(m,b+88,eo,b+16)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
eq=int32(*_u8(a,uint32(j)+8))
if eq!=8{goto b
}
er=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
bK= *_i32(a,uint32(j))
D= *_i32(a,uint32(bK)+16)
v= *(*int32)(unsafe.Add(a,_consts[81]))
if D!=v{goto aV
}
bS=bK
bT=D
aW:az=Fn11640(m,bT,bS,8965495,7,1,b+48)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
bU= *_i32(a,uint32(j))
ew= *_i32(a,uint32(bU)+16)
aA=Fn11640(m,ew,bU,8947381,4,1,b+48)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
bV= *_i32(a,uint32(j))
ey= *_i32(a,uint32(bV)+16)
aB=Fn11640(m,ey,bV,8928476,4,1,b+48)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
if az==0{goto b
}
if aA==0{goto b
}
if aB==0{goto b
}
eA=int32(*_u8(a,uint32(az)+8))
if eA!=6{goto b
}
eB=int32(*_u8(a,uint32(aA)+8))
if eB!=6{goto b
}
eC=int32(*_u8(a,uint32(aB)+8))
if eC!=4{goto b
}
eD= *_i32(a,uint32(j))
eE= *_i32(a,uint32(eD)+16)
eF= *_i32(a,uint32(eE)+4)
aC=20
eG= *_i32(a,uint32(az))
eH= *_i32(a,uint32(aA))
eI= *_i32(a,uint32(aB))
Fn10154(m,b+88,er,eF+aC,eG+aC,eH+aC,eI)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
b:o= *_i32(a,uint32(j))
eK= *(*int32)(unsafe.Add(a,_consts[63]))
if o==eK{p=0
goto d
}
eL= *(*int32)(unsafe.Add(a,_consts[64]))
if eL==o{p=1
goto d
}
eM= *(*int32)(unsafe.Add(a,_consts[65]))
if eM==o{p=2
goto d
}
eN= *(*int32)(unsafe.Add(a,_consts[66]))
if eN==o{p=3
goto d
}
eO= *(*int32)(unsafe.Add(a,_consts[67]))
if eO==o{p=4
goto d
}
eP= *(*int32)(unsafe.Add(a,_consts[68]))
if eP==o{p=5
goto d
}
eQ= *(*int32)(unsafe.Add(a,_consts[69]))
if eQ==o{p=6
goto d
}
eR= *(*int32)(unsafe.Add(a,_consts[70]))
if o!=eR{bW=0
goto aX
}
p=7
d:bW=p<<4+28082368
aX:eS=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
Fn10155(m,b+88,1,bW,eS)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
eU= *_i32(a,uint32(j))
bX=Fn11640(m,l,eU,8530658,8,1,b+72)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
if bX!=0{bD=0
j=bX
at=av
goto af
}
bY=av
goto ah
aR:ei=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if ei!=0{t=23640176
goto n
}
g8= *(*int64)(unsafe.Add(a,_consts[71]))
dm=1
dn=g8-dm
if uint64(dn)<=uint64(dm){goto aY
}
aZ:t=23640368
n:ej= *_i32(a,uint32(t)+84)
*_i32(a,uint32(b)+32)=ej
ek= *_i32(a,uint32(t)+72)
Fn9948(m,b+88,ek,b+32)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
av=1
goto aS
aY:au=23640272
if base.I32_wrap_i64(dn)==1{t=au
goto n
}
bE= *(*int32)(unsafe.Add(a,_consts[82]))
if bE== -1{goto a0
}
bG=bE
a1:if bG!=0{t=au
goto n
}
g9= *(*int64)(unsafe.Add(a,_consts[71]))
if g9==2{t=au
goto n
}
goto aZ
a0:bF=Fn14071(m,1)
a=m.M
*(*int32)(unsafe.Add(a,_consts[82]))=bF
bG=bF
goto a1
aT:aw=23640272
if base.I32_wrap_i64(dp)==1{u=aw
goto m
}
bH= *(*int32)(unsafe.Add(a,_consts[82]))
if bH== -1{goto a2
}
bJ=bH
a3:if bJ!=0{u=aw
goto m
}
hb= *(*int64)(unsafe.Add(a,_consts[71]))
if hb==2{u=aw
goto m
}
goto aU
a2:bI=Fn14071(m,1)
a=m.M
*(*int32)(unsafe.Add(a,_consts[82]))=bI
bJ=bI
goto a3
aV:es=int32(*_u8(a,uint32(v)+16))
if es&1!=0{goto a4
}
bO=D
a5:L= *_i32(a,uint32(bO)+8)
bP=base.B2i32(L==v)
if L==v{N=bP
goto w
}
if L!=0{bO=L
goto a5
}
N=bP
w:bQ=N
a6:if bQ==0{goto b
}
bR= *_i32(a,uint32(j))
eu= *_i32(a,uint32(bR)+16)
bS=bR
bT=eu
goto aW
a4:bL= *_i32(a,uint32(D)+312)
if bL==0{goto a7
}
et= *_i32(a,uint32(D)+328)
ax=et
ay=bL-1
a8:bM= *_i32(a,uint32(ax))
bN=base.B2i32(bM==v)
if bM==v{N=bN
goto w
}
if ay!=0{ax=ax+4
ay=ay-1
goto a8
}
N=bN
goto w
a7:bQ=0
goto a6
ai:aD=23640272
if base.I32_wrap_i64(dr)==1{E=aD
goto j
}
bZ= *(*int32)(unsafe.Add(a,_consts[82]))
if bZ== -1{goto a9
}
b1=bZ
ba:if b1!=0{E=aD
goto j
}
hd= *(*int64)(unsafe.Add(a,_consts[71]))
if hd==2{E=aD
goto j
}
goto aj
a9:b0=Fn14071(m,1)
a=m.M
*(*int32)(unsafe.Add(a,_consts[82]))=b0
b1=b0
goto ba
s:eY= *_i32(a,uint32(d)+8)
b3=w+1024
O=Fn38025(m,eY,aE+b3)
a=m.M
*_i32(a,uint32(d)+8)=O
eZ= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=eZ+b3
b4= *_i32(a,uint32(d))
if b4!=0{aG=O
aH=b4
goto G
}
b5=0
*_u8(a,uint32(O))=uint8(b5)
aG=O
aH=b5
goto G
ak:base.MemoryCopy(m,aG+aH,b2,w)
goto al
am:Fn13803(m,P<<4+28082368)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
goto an
ao:b8=b7
goto ap
H:fa= *_i32(a,uint32(aK)+12)
fb= *_i32(a,uint32(aK)+8)
cj=fa+fb*(ci-1)
goto ar
as:Fn38023(m,cl)
a=m.M
goto at
au:x= *(*int32)(unsafe.Add(a,_consts[83]))
if x==l{goto bb
}
ff=int32(*_u8(a,uint32(x)+16))
if ff&1!=0{goto bc
}
cp=l
bd:S= *_i32(a,uint32(cp)+8)
cq=base.B2i32(S==x)
if S==x{T=cq
goto x
}
if S!=0{cp=S
goto bd
}
T=cq
x:cr=T
be:cs=cr
bf:if cs==0{goto k
}
fh=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
if fh&1==0{goto k
}
goto av
bb:cs=1
goto bf
bc:cm= *_i32(a,uint32(l)+312)
if cm==0{goto bg
}
fg= *_i32(a,uint32(l)+328)
aM=fg
aN=cm-1
bh:cn= *_i32(a,uint32(aM))
co=base.B2i32(cn==x)
if cn==x{T=co
goto x
}
if aN!=0{aM=aM+4
aN=aN-1
goto bh
}
T=co
goto x
bg:cr=0
goto be
aw:fj= *_i32(a,uint32(l)+4)
aO=20
fk= *_i32(a,uint32(s))
fl= *_i32(a,uint32(J))
fm= *_i32(a,uint32(am))
Fn10152(m,fj+aO,fk+aO,fl+aO,fm)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
goto ax
ay:fr= *_i32(a,uint32(ct))
cu= *_i32(a,uint32(fr+20))
fs= *(*int32)(unsafe.Add(a,_consts[4]))
if cu!=0{goto bi
}
cv=fs
bj:aP=cv
goto az
bi:cv=cu
goto bj
aA:U=aP+20
goto aB
aC:fu= *_i32(a,uint32(cw))
cx= *_i32(a,uint32(fu+20))
fv= *(*int32)(unsafe.Add(a,_consts[4]))
if cx!=0{goto bk
}
cy=fv
bl:aQ=cy
goto aD
bk:cy=cx
goto bl
aE:V=aQ+20
goto aF
aG:e=b+48
y=Fn37997(m,U)
a=m.M
aR= *_i32(a,uint32(e)+4)
if aR==0{goto y
}
aS= *_i32(a,uint32(e))
if aS==0{goto y
}
if uint32(aR-1)<uint32(y+aS){goto y
}
fw= *_i32(a,uint32(e)+8)
aT=fw
aU=aS
K:if y!=0{goto bm
}
bn:fz= *_i32(a,uint32(e)+8)
fA= *_i32(a,uint32(e))
fB=0
*_u8(a,uint32(fz+fA+y))=uint8(fB)
fC= *_i32(a,uint32(e))
*_i32(a,uint32(e))=fC+y
goto aH
y:fx= *_i32(a,uint32(e)+8)
cz=y+1024
W=Fn38025(m,fx,aR+cz)
a=m.M
*_i32(a,uint32(e)+8)=W
fy= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=fy+cz
cA= *_i32(a,uint32(e))
if cA!=0{aT=W
aU=cA
goto K
}
cB=0
*_u8(a,uint32(W))=uint8(cB)
aT=W
aU=cB
goto K
bm:base.MemoryCopy(m,aT+aU,U,y)
goto bn
u:fG= *_i32(a,uint32(f)+8)
cC=z+1024
X=Fn38025(m,fG,aV+cC)
a=m.M
*_i32(a,uint32(f)+8)=X
fH= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=fH+cC
cD= *_i32(a,uint32(f))
if cD!=0{aX=X
aY=cD
goto I
}
cE=0
*_u8(a,uint32(X))=uint8(cE)
aX=X
aY=cE
goto I
aI:base.MemoryCopy(m,aX+aY,aL,z)
goto aJ
aK:aZ=23640272
if base.I32_wrap_i64(dt)==1{F=aZ
goto l
}
cF= *(*int32)(unsafe.Add(a,_consts[82]))
if cF== -1{goto bo
}
cH=cF
bp:if cH!=0{F=aZ
goto l
}
hh= *(*int64)(unsafe.Add(a,_consts[71]))
if hh==2{F=aZ
goto l
}
goto aL
bo:cG=Fn14071(m,1)
a=m.M
*(*int32)(unsafe.Add(a,_consts[82]))=cG
cH=cG
goto bp
v:fO= *_i32(a,uint32(g)+8)
cJ=A+1024
Y=Fn38025(m,fO,a0+cJ)
a=m.M
*_i32(a,uint32(g)+8)=Y
fP= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=fP+cJ
cK= *_i32(a,uint32(g))
if cK!=0{a2=Y
a3=cK
goto J
}
cL=0
*_u8(a,uint32(Y))=uint8(cL)
a2=Y
a3=cL
goto J
aM:base.MemoryCopy(m,a2+a3,cI,A)
goto aN
aO:h=b+48
B=Fn37997(m,V)
a=m.M
a4= *_i32(a,uint32(h)+4)
if a4==0{goto z
}
a5= *_i32(a,uint32(h))
if a5==0{goto z
}
if uint32(a4-1)<uint32(B+a5){goto z
}
fU= *_i32(a,uint32(h)+8)
a6=fU
a7=a5
L:if B!=0{goto bq
}
br:fX= *_i32(a,uint32(h)+8)
fY= *_i32(a,uint32(h))
fZ=0
*_u8(a,uint32(fX+fY+B))=uint8(fZ)
f0= *_i32(a,uint32(h))
*_i32(a,uint32(h))=f0+B
goto aP
z:fV= *_i32(a,uint32(h)+8)
cM=B+1024
Z=Fn38025(m,fV,a4+cM)
a=m.M
*_i32(a,uint32(h)+8)=Z
fW= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=fW+cM
cN= *_i32(a,uint32(h))
if cN!=0{a6=Z
a7=cN
goto L
}
cO=0
*_u8(a,uint32(Z))=uint8(cO)
a6=Z
a7=cO
goto L
bq:base.MemoryCopy(m,a6+a7,V,B)
goto br
aQ:Fn38023(m,cP)
a=m.M
goto k
X:f5=m.G0
i=f5-16
m.G0=i
cR= *_i32(a,uint32(l0)+16)
Fn10047(m)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
f7=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if f7!=1{goto h
}
f8=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if f8&1==0{goto h
}
cS= *(*int32)(unsafe.Add(a,_consts[87]))
if cS!=0{aa=cS
goto A
}
a8=0
cT= *(*int32)(unsafe.Add(a,_consts[19]))
if cT==a8{aa=a8
goto A
}
a9=cT
bs:ba= *_i32(a,uint32(a9)+12)
if ba!=0{goto bt
}
bu:cU= *_i32(a,uint32(a9)+32)
if cU!=0{a9=cU
goto bs
}
aa=a8
A:cV=0
du= *(*int64)(unsafe.Add(a,_consts[88]))
if du== -1{goto bv
}
ad=base.I32_wrap_i64(du)
B:gj=Fn10055(m,aa,ad,i+8,i+4,i+3)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
if gj==1{goto h
}
bd=1
*(*uint8)(unsafe.Add(a,_consts[89]))=uint8(bd)
cZ= *(*int32)(unsafe.Add(a,_consts[90]))
c0=9511338
c1=5381
be=c0
bw:gl=int32(*_i8(a,uint32(be)))
c2=gl^c1*33
c3=be+1
if uint32(c3)<9511339{c1=c2
be=c3
goto bw
}
gm= *_i32(a,uint32(cZ))
gn= *_i32(a,uint32(cZ)+12)
gp=base.I32_rem_u_s(c2,gn)
bf=0
gq= *_i32(a,uint32(gm+gp<<2))
c4= *_i32(a,uint32(gq))
if c4==bf{bh=bf
goto M
}
bg=c4
bx:ae= *_i32(a,uint32(bg))
gr= *_i32(a,uint32(ae)+12)
if gr==1{goto o
}
gs= *_i32(a,uint32(ae)+8)
if bd!=gs{goto o
}
gt=int32(*(*uint8)(unsafe.Add(a,_consts[91])))
c5= *_i32(a,uint32(ae)+4)
gu=int32(*_u8(a,uint32(c5)))
if gt!=gu{goto o
}
gv=Fn37983(m,c0,c5,bd)
a=m.M
if gv!=0{goto o
}
gw= *_i32(a,uint32(ae))
*_i32(a,uint32(i+12))=gw
bh=1
M:if bh==0{goto by
}
bz:r= *_i32(a,uint32(i)+12)
gL= *_i32(a,uint32(r)+48)
if gL!=0{goto bA
}
bB:gM= *_i32(a,uint32(r)+52)
ai=gM+1
*_i32(a,uint32(r)+52)=ai
aj= *_i32(a,uint32(r)+56)
if aj==0{goto i
}
gN= *_i32(a,uint32(r)+60)
switch gN{case 0:goto i
case 1:goto bC
case 2:goto bD
case 3:goto bE
default:}
e:g4=int32(*_u8(a,uint32(i)+3))
if g4!=1{goto h
}
al= *_i32(a,uint32(i)+8)
g5= *_i32(a,uint32(al)+12)
dj=g5-1
*_i32(a,uint32(al)+12)=dj
if dj==0{goto bF
}
h:m.G0=i+16
goto Y
bG:ga= *_i32(a,uint32(ba)+104)
aa=ga
goto A
bt:f9=int32(*_u8(a,uint32(ba)))
if f9!=1{goto bG
}
goto bu
bv:cW= *(*int32)(unsafe.Add(a,_consts[19]))
if cW==0{bc=cV
goto N
}
ab=cW
bH:bb= *_i32(a,uint32(ab)+12)
if bb!=0{goto bI
}
bJ:cX= *_i32(a,uint32(ab)+32)
if cX!=0{ab=cX
goto bH
}
bc=cV
N:ad=bc
goto B
bK:ac= *_i32(a,uint32(ab))
if ac==0{goto bL
}
ge= *(*int32)(unsafe.Add(a,_consts[5]))
if ge==0{goto p
}
gf=int32(*_u8(a,uint32(ac)+24))
if gf!=149{goto p
}
gg= *_i32(a,uint32(ac)+20)
if gg!=0{goto p
}
cY= *(*int32)(unsafe.Add(a,_consts[92]))
if cY==0{goto p
}
gh= *_i32(a,uint32(cY)+20)
ad=gh
goto B
bI:gb=int32(*_u8(a,uint32(bb)))
if gb!=1{goto bK
}
goto bJ
bL:gc= *_i32(a,uint32(bb)+68)
gd= *_i32(a,uint32(gc)+20)
ad=gd
goto B
p:gi= *_i32(a,uint32(ac)+20)
bc=gi
goto N
bM:bh=bf
goto M
o:c6= *_i32(a,uint32(bg)+8)
if c6!=0{bg=c6
goto bx
}
goto bM
by:bi=cR
bN:af= *(*int32)(unsafe.Add(a,_consts[90]))
c7= *_i32(a,uint32(bi)+4)
G=c7+20
bj= *_i32(a,uint32(c7)+16)
if G!=0{goto bO
}
gB= *_i32(a,uint32(af))
gC= *_i32(a,uint32(af)+12)
gD=base.I32_rem_u_s(int32(-1237862857),gC)
bl=0
ag=0
dc=gB+gD<<2
bP:bm=0
gE= *_i32(a,uint32(dc))
dd= *_i32(a,uint32(gE))
if dd==bm{ah=bm
goto O
}
bn=dd
bQ:H= *_i32(a,uint32(bn))
de= *_i32(a,uint32(H)+12)
if G==0{goto bR
}
if de==1{goto f
}
gG= *_i32(a,uint32(H)+8)
if bl!=gG{goto f
}
gH=int32(*_u8(a,uint32(ag)))
df= *_i32(a,uint32(H)+4)
gI=int32(*_u8(a,uint32(df)))
if gH!=gI{goto f
}
gJ=Fn37983(m,ag,df,bl)
a=m.M
if gJ!=0{goto f
}
bS:gK= *_i32(a,uint32(H))
*_i32(a,uint32(i+12))=gK
ah=1
O:if ah==0{goto bT
}
bU:if ah==0{goto e
}
goto bz
bO:if bj==0{goto bV
}
c8=5381
bk=G
bW:gx=int32(*_i8(a,uint32(bk)))
c9=gx^c8*33
da=bk+1
if uint32(da)<uint32(G+bj){c8=c9
bk=da
goto bW
}
db=c9
bX:gy= *_i32(a,uint32(af))
gz= *_i32(a,uint32(af)+12)
gA=base.I32_rem_u_s(db,gz)
bl=bj
ag=G
dc=gy+gA<<2
goto bP
bV:db=5381
goto bX
bY:ah=bm
goto O
f:dg= *_i32(a,uint32(bn)+8)
if dg!=0{bn=dg
goto bQ
}
goto bY
bR:if de==0{goto f
}
gF= *_i32(a,uint32(H)+4)
if gF==ag{goto bS
}
goto f
bT:dh= *_i32(a,uint32(bi)+8)
if dh!=0{bi=dh
goto bN
}
goto bU
bA: *_i32(a,uint32(r)+44)=1
goto bB
i:gP= *_i32(a,uint32(cR)+4)
gQ= *(*int32)(unsafe.Add(a,_consts[93]))
if q!=0{ak=q
goto C
}
bo=0
if C==bo{ak=bo
goto C
}
gR=int32(*_u8(a,uint32(C)+8))
if gR!=6{ak=bo
goto C
}
gS= *_i32(a,uint32(C))
ak=gS+20
C:gT= *_i32(a,uint32(gQ)+16)
gU= *(*int32)(unsafe.Add(a,_consts[75]))
gV= *_i32(a,uint32(i)+8)
gW= *_i32(a,uint32(i)+4)
if s!=0{goto bZ
}
di=9844351
b0:gY=m.T0[gT].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,28082012,gU,gV,gW,1,gP+20,ak,di,r,0)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
if gY!=0{goto e
}
g0=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if g0==1{goto b1
}
b2: *(*int64)(unsafe.Add(a,_consts[94]))=0
g3=0
*(*uint8)(unsafe.Add(a,_consts[85]))=uint8(g3)
goto e
bE:gO=base.I32_rem_s(ai,aj)
if gO!=0{goto e
}
goto i
bD:if aj==ai{goto i
}
goto e
bC:if aj<=ai{goto i
}
goto e
bZ:gX= *_i32(a,uint32(s))
di=gX+20
goto b0
b1:g1= *(*int32)(unsafe.Add(a,_consts[95]))
g2=Fn14042(m,g1)
a=m.M
goto b2
bF:dk= *_i32(a,uint32(al)+8)
if dk!=0{goto b3
}
b4:Fn38023(m,al)
a=m.M
goto h
b3:Fn38023(m,dk)
a=m.M
goto b4
}
func Fn13466(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,g,h,i,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq int32
var ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc int32
var bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs int32
var bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI int32
var bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY int32
var bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce int32
var cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu int32
var cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK int32
var cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0 int32
var c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de,df,dg int32
var dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du,dv,dw int32
var dx,dy,dz,dA,dB,dC,b,dD,dE,c,dF,dG,dH,dI,dJ,dK int32
var dL,dM,dN,dO,dP,dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0 int32
var d1,d2,d3,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg int32
var eh,ei,ej,ek,el,em,en,eo,ep,eq,er,es,et,eu,ev,ew int32
var ex,ey,ez,eA,eB,eC,eD,eE,eF,eG,eH,eI,eJ,eK,eL int32
switch l0-21{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 8:goto k
case 9:goto l
case 10:goto m
case 11:goto n
default:case 169:goto o
case 170:goto p
case 171:goto q
case 172:goto r
case 173:goto s
case 174:goto t
case 175:goto u
case 176:goto v
case 177:goto w
case 178:goto x
case 179:goto y
case 180:goto z
case 181:goto A
case 185:goto B
case 186:goto C
case 188:goto D
case 189:goto E
case 190:goto F
case 191:goto G
case 192:goto H
case 193:goto I
case 194:goto J
case 195:goto K
case 196:goto L
case 197:goto M
case 199:goto N
case 200:goto O
case 201:goto P
case 202:goto Q
case 203:goto R
case 204:goto S
case 205:goto T
case 206:goto U
case 209:goto V
case 216:goto W
case 218:goto X
case 220:goto Y
case 222:goto Z
case 223:goto aa
case 224:goto ab
case 225:goto ac
case 226:goto ad
case 227:goto ae
case 228:goto af
case 229:goto ag
case 230:goto ah
case 231:goto ai
case 232:goto aj
case 233:goto ak
case 234:goto al
case 235:goto am
case 236:goto an
case 237:goto ao
case 238:goto ap
case 239:goto aq
case 240:goto ar
case 241:goto as
case 242:goto at
case 243:goto au
case 244:goto av
case 245:goto aw
case 246:goto ax
case 248:goto ay
case 249:goto az
case 250:goto aA
case 251:goto aB
case 252:goto aC
case 253:goto aD
case 254:goto aE
case 255:goto aF
case 256:goto aG
case 257:goto aH
case 258:goto aI
case 259:goto aJ
case 260:goto aK
case 261:goto aL
case 262:goto aM
case 263:goto aN
case 264:goto aO
case 265:goto aP
case 266:goto aQ
case 267:goto aR
case 268:goto aS
case 269:goto aT
case 270:goto aU
case 271:goto aV
case 272:goto aW
case 273:goto aX
case 274:goto aY
case 275:goto aZ
case 276:goto a0
case 277:goto a1
case 278:goto a2
case 279:goto a3
case 280:goto a4
case 281:goto a5
case 282:goto a6
case 286:goto a7
case 288:goto a8
case 289:goto a9
case 290:goto ba
case 291:goto bb
case 292:goto bc
case 294:goto bd
case 296:goto be
case 297:goto bf
case 298:goto bg
case 299:goto bh
case 300:goto bi
case 301:goto bj
case 302:goto bk
case 303:goto bl
case 304:goto bm
case 305:goto bn
case 306:goto bo
case 308:goto bp
case 309:goto bq
case 310:goto br
case 311:goto bs
case 314:goto bt
case 317:goto bu
case 318:goto bv
case 319:goto bw
case 320:goto bx
case 322:goto by
case 323:goto bz
case 324:goto bA
case 325:goto bB
case 326:goto bC
case 327:goto bD
case 328:goto bE
case 329:goto bF
case 330:goto bG
case 331:goto bH
case 332:goto bI
case 333:goto bJ
case 334:goto bK
case 335:goto bL
case 336:goto bM
case 337:goto bN
case 338:goto bO
case 339:goto bP
case 340:goto bQ
case 341:goto bR
case 342:goto bS
case 343:goto bT
case 344:goto bU
case 345:goto bV
case 346:goto bW
case 347:goto bX
case 348:goto bY
case 349:goto bZ
case 350:goto b0
case 351:goto b1
}
b:return
b1:eK= *_i32(a,uint32(l1))
Fn11670(m,eK)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
goto b
b0:eI= *_i32(a,uint32(l1))
Fn11670(m,eI)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
return
bZ:eG= *_i32(a,uint32(l1))
Fn11670(m,eG)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
return
bY:eE= *_i32(a,uint32(l1))
Fn11670(m,eE)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
return
bX:eC= *_i32(a,uint32(l1))
Fn11670(m,eC)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
return
bW:eA= *_i32(a,uint32(l1))
Fn11670(m,eA)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
return
bV:ey= *_i32(a,uint32(l1))
Fn11670(m,ey)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
return
bU:ew= *_i32(a,uint32(l1))
Fn11670(m,ew)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
return
bT:eu= *_i32(a,uint32(l1))
Fn11670(m,eu)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
return
bS:es= *_i32(a,uint32(l1))
Fn11670(m,es)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
return
bR:eq= *_i32(a,uint32(l1))
Fn11670(m,eq)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
return
bQ:eo= *_i32(a,uint32(l1))
Fn11670(m,eo)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
return
bP:em= *_i32(a,uint32(l1))
Fn11670(m,em)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
return
bO:ek= *_i32(a,uint32(l1))
Fn11670(m,ek)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
return
bN:ei= *_i32(a,uint32(l1))
Fn11670(m,ei)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
return
bM:eg= *_i32(a,uint32(l1))
Fn11670(m,eg)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
return
bL:ee= *_i32(a,uint32(l1))
Fn11670(m,ee)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
return
bK:ec= *_i32(a,uint32(l1))
Fn11670(m,ec)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
return
bJ:ea= *_i32(a,uint32(l1))
Fn11670(m,ea)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
return
bI:d8= *_i32(a,uint32(l1))
Fn11670(m,d8)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
return
bH:d6= *_i32(a,uint32(l1))
Fn11670(m,d6)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
return
bG:d4= *_i32(a,uint32(l1))
Fn11670(m,d4)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
return
bF:d2= *_i32(a,uint32(l1))
Fn11670(m,d2)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
return
bE:d0= *_i32(a,uint32(l1))
Fn11670(m,d0)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
return
bD:dY= *_i32(a,uint32(l1))
Fn11670(m,dY)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
return
bC:dW= *_i32(a,uint32(l1))
Fn11670(m,dW)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
return
bB:dU= *_i32(a,uint32(l1))
Fn11670(m,dU)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
return
bA:dS= *_i32(a,uint32(l1))
Fn11670(m,dS)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
return
bz:dQ= *_i32(a,uint32(l1))
Fn11670(m,dQ)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
return
by:dO= *_i32(a,uint32(l1))
Fn11670(m,dO)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
return
bx:dM= *_i32(a,uint32(l1))
Fn11670(m,dM)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
return
bw:dK= *_i32(a,uint32(l1))
Fn11670(m,dK)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
return
bv:dI= *_i32(a,uint32(l1))
Fn11670(m,dI)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
return
bu:dG= *_i32(a,uint32(l1))
Fn11670(m,dG)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
return
bt:b= *_i32(a,uint32(l1))
if b==0{goto b
}
dD=int32(*_u8(a,uint32(b)+4))
if dD&64!=0{goto b
}
dE= *_i32(a,uint32(b))
c=dE-1
*_i32(a,uint32(b))=c
if c!=0{goto b
}
Fn11415(m,b)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
return
bs:dB= *_i32(a,uint32(l1))
Fn11670(m,dB)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
return
br:dz= *_i32(a,uint32(l1))
Fn11670(m,dz)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
return
bq:dx= *_i32(a,uint32(l1))
Fn11670(m,dx)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
return
bp:dv= *_i32(a,uint32(l1))
Fn11670(m,dv)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
return
bo:dt= *_i32(a,uint32(l1))
Fn11670(m,dt)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
return
bn:dr= *_i32(a,uint32(l1))
Fn11670(m,dr)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
return
bm:dp= *_i32(a,uint32(l1))
Fn11670(m,dp)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
return
bl:dn= *_i32(a,uint32(l1))
Fn11670(m,dn)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
return
bk:dl= *_i32(a,uint32(l1))
Fn11670(m,dl)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
return
bj:dj= *_i32(a,uint32(l1))
Fn11670(m,dj)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
return
bi:dh= *_i32(a,uint32(l1))
Fn11670(m,dh)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
return
bh:df= *_i32(a,uint32(l1))
Fn11670(m,df)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
return
bg:dd= *_i32(a,uint32(l1))
Fn11670(m,dd)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
return
bf:db= *_i32(a,uint32(l1))
Fn11670(m,db)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
return
be:c9= *_i32(a,uint32(l1))
Fn11670(m,c9)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
return
bd:c7= *_i32(a,uint32(l1))
Fn11670(m,c7)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
return
bc:c5= *_i32(a,uint32(l1))
Fn11670(m,c5)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
return
bb:c3= *_i32(a,uint32(l1))
Fn11670(m,c3)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
return
ba:c1= *_i32(a,uint32(l1))
Fn11670(m,c1)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
return
a9:cZ= *_i32(a,uint32(l1))
Fn11670(m,cZ)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
return
a8:cX= *_i32(a,uint32(l1))
Fn11670(m,cX)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
return
a7:cV= *_i32(a,uint32(l1))
Fn11670(m,cV)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
return
a6:cT= *_i32(a,uint32(l1))
Fn11670(m,cT)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
return
a5:cR= *_i32(a,uint32(l1))
Fn11670(m,cR)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
return
a4:cP= *_i32(a,uint32(l1))
Fn11670(m,cP)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
return
a3:cN= *_i32(a,uint32(l1))
Fn11670(m,cN)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
return
a2:cL= *_i32(a,uint32(l1))
Fn11670(m,cL)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
return
a1:cJ= *_i32(a,uint32(l1))
Fn11670(m,cJ)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
return
a0:cH= *_i32(a,uint32(l1))
Fn11670(m,cH)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
return
aZ:cF= *_i32(a,uint32(l1))
Fn11670(m,cF)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
return
aY:cD= *_i32(a,uint32(l1))
Fn11670(m,cD)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
return
aX:cB= *_i32(a,uint32(l1))
Fn11670(m,cB)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
return
aW:cz= *_i32(a,uint32(l1))
Fn11670(m,cz)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
return
aV:cx= *_i32(a,uint32(l1))
Fn11670(m,cx)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
return
aU:cv= *_i32(a,uint32(l1))
Fn11670(m,cv)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
return
aT:ct= *_i32(a,uint32(l1))
Fn11670(m,ct)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
return
aS:cr= *_i32(a,uint32(l1))
Fn11670(m,cr)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
return
aR:cp= *_i32(a,uint32(l1))
Fn11670(m,cp)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
return
aQ:cn= *_i32(a,uint32(l1))
Fn11670(m,cn)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
return
aP:cl= *_i32(a,uint32(l1))
Fn11670(m,cl)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
return
aO:cj= *_i32(a,uint32(l1))
Fn11670(m,cj)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
return
aN:ch= *_i32(a,uint32(l1))
Fn11670(m,ch)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
return
aM:cf= *_i32(a,uint32(l1))
Fn11670(m,cf)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
return
aL:cd= *_i32(a,uint32(l1))
Fn11670(m,cd)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
return
aK:cb= *_i32(a,uint32(l1))
Fn11670(m,cb)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
return
aJ:b9= *_i32(a,uint32(l1))
Fn11670(m,b9)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
return
aI:b7= *_i32(a,uint32(l1))
Fn11670(m,b7)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
return
aH:b5= *_i32(a,uint32(l1))
Fn11670(m,b5)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
return
aG:b3= *_i32(a,uint32(l1))
Fn11670(m,b3)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
return
aF:b1= *_i32(a,uint32(l1))
Fn11670(m,b1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
return
aE:bZ= *_i32(a,uint32(l1))
Fn11670(m,bZ)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
return
aD:bX= *_i32(a,uint32(l1))
Fn11670(m,bX)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
return
aC:bV= *_i32(a,uint32(l1))
Fn11670(m,bV)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
return
aB:bT= *_i32(a,uint32(l1))
Fn11670(m,bT)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
return
aA:bR= *_i32(a,uint32(l1))
Fn11670(m,bR)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
return
az:bP= *_i32(a,uint32(l1))
Fn11670(m,bP)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
return
ay:bN= *_i32(a,uint32(l1))
Fn11670(m,bN)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
return
ax:bL= *_i32(a,uint32(l1))
Fn11670(m,bL)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
return
aw:bJ= *_i32(a,uint32(l1))
Fn11670(m,bJ)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
return
av:bH= *_i32(a,uint32(l1))
Fn11670(m,bH)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
return
au:bF= *_i32(a,uint32(l1))
Fn11670(m,bF)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
return
at:bD= *_i32(a,uint32(l1))
Fn11670(m,bD)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
return
as:bB= *_i32(a,uint32(l1))
Fn11670(m,bB)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
return
ar:bz= *_i32(a,uint32(l1))
Fn11670(m,bz)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
return
aq:bx= *_i32(a,uint32(l1))
Fn11670(m,bx)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
return
ap:bv= *_i32(a,uint32(l1))
Fn11670(m,bv)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
return
ao:bt= *_i32(a,uint32(l1))
Fn11670(m,bt)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
return
an:br= *_i32(a,uint32(l1))
Fn11670(m,br)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
return
am:bp= *_i32(a,uint32(l1))
Fn11670(m,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
return
al:bn= *_i32(a,uint32(l1))
Fn11670(m,bn)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
return
ak:bl= *_i32(a,uint32(l1))
Fn11670(m,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
return
aj:bj= *_i32(a,uint32(l1))
Fn11670(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
return
ai:bh= *_i32(a,uint32(l1))
Fn11670(m,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
return
ah:bf= *_i32(a,uint32(l1))
Fn11670(m,bf)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
return
ag:bd= *_i32(a,uint32(l1))
Fn11670(m,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
return
af:bb= *_i32(a,uint32(l1))
Fn11670(m,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
return
ae:a9= *_i32(a,uint32(l1))
Fn11670(m,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
return
ad:a7= *_i32(a,uint32(l1))
Fn11670(m,a7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
return
ac:a5= *_i32(a,uint32(l1))
Fn11670(m,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
return
ab:a3= *_i32(a,uint32(l1))
Fn11670(m,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
return
aa:a1= *_i32(a,uint32(l1))
Fn11670(m,a1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
return
Z:aZ= *_i32(a,uint32(l1))
Fn11670(m,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
return
Y:aX= *_i32(a,uint32(l1))
Fn11670(m,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
return
X:aV= *_i32(a,uint32(l1))
Fn11670(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
return
W:aT= *_i32(a,uint32(l1))
Fn11670(m,aT)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
return
V:aR= *_i32(a,uint32(l1))
Fn11670(m,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
return
U:aP= *_i32(a,uint32(l1))
Fn11670(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
return
T:aN= *_i32(a,uint32(l1))
Fn11670(m,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
return
S:aL= *_i32(a,uint32(l1))
Fn11670(m,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
return
R:aJ= *_i32(a,uint32(l1))
Fn11670(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
return
Q:aH= *_i32(a,uint32(l1))
Fn11670(m,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
return
P:aF= *_i32(a,uint32(l1))
Fn11670(m,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
return
O:aD= *_i32(a,uint32(l1))
Fn11670(m,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
return
N:aB= *_i32(a,uint32(l1))
Fn11670(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
return
M:az= *_i32(a,uint32(l1))
Fn11670(m,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
return
L:ax= *_i32(a,uint32(l1))
Fn11670(m,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
return
K:av= *_i32(a,uint32(l1))
Fn11670(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
return
J:at= *_i32(a,uint32(l1))
Fn11670(m,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
return
I:ar= *_i32(a,uint32(l1))
Fn11670(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
return
H:ap= *_i32(a,uint32(l1))
Fn11670(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
return
G:an= *_i32(a,uint32(l1))
Fn11670(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
return
F:al= *_i32(a,uint32(l1))
Fn11670(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
return
E:aj= *_i32(a,uint32(l1))
Fn11670(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
return
D:ah= *_i32(a,uint32(l1))
Fn11670(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
return
C:af= *_i32(a,uint32(l1))
Fn11670(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
return
B:ad= *_i32(a,uint32(l1))
Fn11670(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
return
A:ab= *_i32(a,uint32(l1))
Fn11670(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
return
z:Z= *_i32(a,uint32(l1))
Fn11670(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
return
y:X= *_i32(a,uint32(l1))
Fn11670(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return
x:V= *_i32(a,uint32(l1))
Fn11670(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return
w:T= *_i32(a,uint32(l1))
Fn11670(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return
v:R= *_i32(a,uint32(l1))
Fn11670(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
u:P= *_i32(a,uint32(l1))
Fn11670(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
t:N= *_i32(a,uint32(l1))
Fn11670(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
s:K= *_i32(a,uint32(l1))
Fn11670(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
r:I= *_i32(a,uint32(l1))
Fn11670(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
q:G= *_i32(a,uint32(l1))
Fn11670(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
p:E= *_i32(a,uint32(l1))
Fn11670(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
o:C= *_i32(a,uint32(l1))
Fn11670(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
n:A= *_i32(a,uint32(l1))
Fn11670(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return
m:y= *_i32(a,uint32(l1))
Fn11670(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return
l:w= *_i32(a,uint32(l1))
Fn11670(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return
k:u= *_i32(a,uint32(l1))
Fn11670(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return
j:s= *_i32(a,uint32(l1))
Fn11670(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return
i:q= *_i32(a,uint32(l1))
Fn11670(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
return
h:o= *_i32(a,uint32(l1))
Fn11670(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
return
g:l= *_i32(a,uint32(l1))
Fn11670(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
return
f:j= *_i32(a,uint32(l1))
Fn11670(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
e:h= *_i32(a,uint32(l1))
Fn11670(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
d:f= *_i32(a,uint32(l1))
Fn11670(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
c:d= *_i32(a,uint32(l1))
Fn11670(m,d)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
}
func Fn14405(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,bl,bm,bn,c,ag,bo,ah,bp,ai,bq,br,bs,bt,aj,ak int32
var bu,S,E,F,G,bv,w,al,bw,bx,by,j,bz,bA,bB,T int32
var U,am,bC,bD,bE,an,bF,ao,x,y,ap,bG,bH,bI,s,aq int32
var ar,bJ,bK,V,as,bL,bM,bN,at,au,av,aw,ax,ay,H,k int32
var az,u,l,z,A,B,I,J,K,aA,aB,bO,aC,aD,L,bP int32
var bQ,aE,bR,N,W,aF,X,aG,aH,C,aI,bS,bT,aJ,aK,aL int32
var aM,aN,aO,aP,aQ,aR,aS,aT,Y,bU,aU,b,e,r,t,f int32
var D,g,h,i,O,P,Q,R,bV,aV,bW,Z,bX,bY,aW,bZ int32
var aa,ab,b0,aX,b1,aY,b2,b3,b4,b5,aZ,a0,b6,b7,b8,b9 int32
var a1,ca,a2,a3,ac,a4,cb,a5,cc,cd,a6,a7,ad,ae,af,n int32
var o,p,q int32
var v,ce,cf,a8,a9,ba,bb,bc,bd,be,bf,bg,cg,bh,bi,bj int64
var ch,ci,cj,ck,bk,cl int64
d=0
bl= *_i32(a,uint32(l0)+156)
if bl==d{goto n
}
o:c= *_i32(a,uint32(l0)+144)
if c==0{goto c
}
ag= *_i32(a,uint32(c))
if ag==18{goto p
}
S=1
a8= *_i64(a,uint32(c)+16)
E=base.I32_wrap_i64(a8)
F=base.I32_wrap_i64(int64(uint64(a8)>>32))
G= *_i32(a,uint32(c)+24)
switch ag-19{case 0:goto q
case 1:goto r
default:b=c
e=d
r=S
t=d
f=d
D=d
g=E
h=F
i=G
O=G
P=F
Q=E
}
d:R= *_i32(a,uint32(b))
if l3==0{goto f
}
if R!=14{goto f
}
cg= *_i64(a,uint32(b)+28)
bV= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l0)+204)=10
*_i32(a,uint32(l1))=7
*_i32(a,uint32(l1)+52)=bV
*_i64(a,uint32(l1)+44)=cg
*_i32(a,uint32(l1)+40)=i
*_i32(a,uint32(l1)+28)=0
*_i64(a,uint32(l1)+20)=0
aV=1
*_i32(a,uint32(l1)+16)=aV
*_i32(a,uint32(l1)+12)=r
*_i32(a,uint32(l1)+8)=e
*_i32(a,uint32(l1)+4)=f
*_i64(a,uint32(l1)+32)=base.I64_extend_i32_u(g)|base.I64_extend_i32_u(h)<<32
return aV
c:return 0
n:bm=Fn14413(m,l0)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
if bm==0{goto c
}
goto o
b:return 0
p:bo= *_i32(a,uint32(l0)+200)
ah=bo-4
*_i32(a,uint32(l0)+200)=ah
bp= *_i32(a,uint32(ah))
*_i32(a,uint32(l0)+204)=bp
*_i32(a,uint32(l1))=5
ai=0
*_i32(a,uint32(l1)+52)=ai
v=0
*_i64(a,uint32(l1)+44)=v
*_i64(a,uint32(l1)+36)=v
*_i64(a,uint32(l1)+28)=v
*_i64(a,uint32(l1)+20)=v
*_i64(a,uint32(l1)+12)=v
*_i64(a,uint32(l1)+4)=v
bq= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l1)+40)=bq
ce= *_i64(a,uint32(c)+16)
*_i64(a,uint32(l1)+32)=ce
cf= *_i64(a,uint32(c)+28)
*_i64(a,uint32(l1)+44)=cf
br= *_i32(a,uint32(c)+36)
*_i32(a,uint32(l1)+52)=br
bs= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l1)+4)=bs
*_i32(a,uint32(l0)+156)=ai
bt= *_i32(a,uint32(l0)+152)
aj=1
*_i32(a,uint32(l0)+152)=bt+aj
ak= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=ak+40
bu= *_i32(a,uint32(ak))
*_i32(a,uint32(l0)+128)=base.B2i32(bu==2)
return aj
a:if p!=0{goto s
}
t:if o!=0{goto u
}
v:if q!=0{goto w
}
x:if n!=0{goto y
}
z:goto c
g:n=d
o=0
p=w
q=d
goto a
e:n=ad
o=ae
p=0
q=af
goto a
h:bU=int32(*_u8(a,uint32(Y)))
aU=0
b=H
e=Y
r=base.B2i32(bU==aU)
t=1
f=u
D=aU
g=z
h=A
i=B
O=I
P=J
Q=K
goto d
i:b=aK
e=aT
r=S
t=aL
f=aM
D=0
g=aN
h=aO
i=aP
O=aQ
P=aR
Q=aS
goto d
j:if k==0{goto A
}
bO=int32(*_u8(a,uint32(k)))
if bO!=0{goto B
}
if k!=0{goto C
}
D:if l!=0{Y=l
goto h
}
aJ=0
aK=H
aL=aJ
aM=u
aN=z
aO=A
aP=B
aQ=I
aR=J
aS=K
aT=aJ
goto i
r:bF= *_i32(a,uint32(c)+36)
ao= *_i32(a,uint32(c)+24)
x= *_i32(a,uint32(c)+8)
y= *_i32(a,uint32(c)+4)
bd= *_i64(a,uint32(c)+16)
be= *_i64(a,uint32(c)+28)
ap=0
*_i32(a,uint32(l0)+128)=ap
*_i32(a,uint32(l0)+144)=c+40
*_i32(a,uint32(l0)+156)=ap
bG= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=bG+1
bH=Fn14413(m,l0)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
if bH==0{ad=d
ae=y
af=x
goto e
}
s= *_i32(a,uint32(l0)+144)
if s==0{ad=d
ae=y
af=x
goto e
}
aq=base.I32_wrap_i64(int64(uint64(bd)>>32))
ar=base.I32_wrap_i64(bd)
bJ= *_i32(a,uint32(s))
if bJ!=19{goto E
}
bK= *_i32(a,uint32(s)+36)
V= *_i32(a,uint32(s)+4)
bf= *_i64(a,uint32(s)+28)
as=0
*_i32(a,uint32(l0)+128)=as
*_i32(a,uint32(l0)+144)=s+40
*_i32(a,uint32(l0)+156)=as
bL= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=bL+1
bM=Fn14413(m,l0)
a=m.M
bN=m.ExcPending
if bN!=0{goto b
}
if bM==0{n=d
o=y
p=V
q=x
goto a
}
at= *_i32(a,uint32(l0)+144)
if at==0{n=d
o=y
p=V
q=x
goto a
}
au=at
av=V
aw=bK
ax=base.I32_wrap_i64(int64(uint64(bf)>>32))
ay=base.I32_wrap_i64(bf)
F:H=au
k=y
az=ao
u=av
l=x
z=ar
A=aq
B=ao
I=aw
J=ax
K=ay
aA=ar
aB=aq
goto j
q:bv= *_i32(a,uint32(c)+36)
w= *_i32(a,uint32(c)+4)
a9= *_i64(a,uint32(c)+28)
al=0
*_i32(a,uint32(l0)+128)=al
*_i32(a,uint32(l0)+144)=c+40
*_i32(a,uint32(l0)+156)=al
bw= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=bw+1
bx=Fn14413(m,l0)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
if bx==0{goto g
}
j= *_i32(a,uint32(l0)+144)
if j==0{goto g
}
bz= *_i32(a,uint32(j))
if bz!=20{goto G
}
bA= *_i32(a,uint32(j)+36)
bB= *_i32(a,uint32(j)+24)
T= *_i32(a,uint32(j)+8)
U= *_i32(a,uint32(j)+4)
ba= *_i64(a,uint32(j)+16)
bb= *_i64(a,uint32(j)+28)
am=0
*_i32(a,uint32(l0)+128)=am
*_i32(a,uint32(l0)+144)=j+40
*_i32(a,uint32(l0)+156)=am
bC= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=bC+1
bD=Fn14413(m,l0)
a=m.M
bE=m.ExcPending
if bE!=0{goto b
}
if bD==0{n=d
o=U
p=w
q=T
goto a
}
an= *_i32(a,uint32(l0)+144)
if an==0{n=d
o=U
p=w
q=T
goto a
}
bc=32
H=an
k=U
az=bB
u=w
l=T
z=E
A=F
B=G
I=bA
J=base.I32_wrap_i64(int64(uint64(bb)>>(uint(bc)%64)))
K=base.I32_wrap_i64(bb)
aA=base.I32_wrap_i64(ba)
aB=base.I32_wrap_i64(int64(uint64(ba)>>(uint(bc)%64)))
goto j
G:aK=j
aL=d
aM=w
aN=E
aO=F
aP=G
aQ=bv
aR=base.I32_wrap_i64(int64(uint64(a9)>>32))
aS=base.I32_wrap_i64(a9)
aT=0
goto i
E:au=s
av=d
aw=bF
ax=base.I32_wrap_i64(int64(uint64(be)>>32))
ay=base.I32_wrap_i64(be)
goto F
A:b=H
e=d
r=S
t=0
f=u
D=l
g=z
h=A
i=B
O=I
P=J
Q=K
goto d
B:aC= *_i32(a,uint32(l0)+220)
aD= *_i32(a,uint32(l0)+228)
if aC!=aD{goto H
}
I: *_i32(a,uint32(l0)+28)=8968891
*_i32(a,uint32(l0))=4
*_i32(a,uint32(l0)+4)=8948764
*_i32(a,uint32(l0)+40)=B
*_i32(a,uint32(l0)+24)=az
bg=32
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_u(z)|base.I64_extend_i32_u(A)<<(uint(bg)%64)
*_i64(a,uint32(l0)+16)=base.I64_extend_i32_u(aA)|base.I64_extend_i32_u(aB)<<(uint(bg)%64)
n=0
o=k
p=u
q=l
goto a
J:if N!=0{goto K
}
L:if W!=0{goto M
}
N:bT=0
*_u8(a,uint32(C+aF))=uint8(bT)
if k!=0{goto O
}
P:if l!=0{goto Q
}
R:Y=C
goto h
H:L=aC
S:bP= *_i32(a,uint32(L))
bQ=Fn37990(m,bP,k)
a=m.M
if bQ==0{goto T
}
aI=L+8
if aI!=aD{L=aI
goto S
}
goto I
T:aE=L+4
bR= *_i32(a,uint32(aE))
N=Fn37997(m,bR)
a=m.M
W=Fn37997(m,l)
a=m.M
aF=N+W
X=1
aG=aF+X
if uint32(aG)<=uint32(X){goto U
}
aH=aG
V:C=Fn38022(m,aH)
a=m.M
if C!=0{goto J
}
*_i32(a,uint32(l0))=1
n=0
o=k
p=u
q=l
goto a
U:aH=X
goto V
K:bS= *_i32(a,uint32(aE))
base.MemoryCopy(m,C,bS,N)
goto L
M:base.MemoryCopy(m,C+N,l,W)
goto N
O:Fn38023(m,k)
a=m.M
goto P
Q:Fn38023(m,l)
a=m.M
goto R
C:Fn38023(m,k)
a=m.M
goto D
f:switch R-10{case 0:goto W
default:case 2:goto X
case 11:goto Y
}
if l2==0{goto k
}
if R!=7{goto k
}
cj= *_i64(a,uint32(b)+28)
b9= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l0)+204)=8
*_i32(a,uint32(l1))=7
*_i32(a,uint32(l1)+52)=b9
*_i64(a,uint32(l1)+44)=cj
*_i32(a,uint32(l1)+40)=i
*_i32(a,uint32(l1)+28)=0
*_i64(a,uint32(l1)+20)=0
a1=1
*_i32(a,uint32(l1)+16)=a1
*_i32(a,uint32(l1)+12)=r
*_i32(a,uint32(l1)+8)=e
*_i32(a,uint32(l1)+4)=f
*_i64(a,uint32(l1)+32)=base.I64_extend_i32_u(g)|base.I64_extend_i32_u(h)<<32
return a1
X:ci= *_i64(a,uint32(b)+28)
b8= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l0)+204)=19
*_i32(a,uint32(l1))=9
*_i32(a,uint32(l1)+52)=b8
*_i64(a,uint32(l1)+44)=ci
*_i32(a,uint32(l1)+40)=i
*_i32(a,uint32(l1)+28)=0
*_i64(a,uint32(l1)+20)=0
*_i32(a,uint32(l1)+16)=2
*_i32(a,uint32(l1)+12)=r
*_i32(a,uint32(l1)+8)=e
*_i32(a,uint32(l1)+4)=f
*_i64(a,uint32(l1)+32)=base.I64_extend_i32_u(g)|base.I64_extend_i32_u(h)<<32
return 1
W:ch= *_i64(a,uint32(b)+28)
b7= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l0)+204)=14
*_i32(a,uint32(l1))=7
*_i32(a,uint32(l1)+52)=b7
*_i64(a,uint32(l1)+44)=ch
*_i32(a,uint32(l1)+40)=i
*_i32(a,uint32(l1)+28)=0
*_i64(a,uint32(l1)+20)=0
*_i32(a,uint32(l1)+16)=2
*_i32(a,uint32(l1)+12)=r
*_i32(a,uint32(l1)+8)=e
*_i32(a,uint32(l1)+4)=f
*_i64(a,uint32(l1)+32)=base.I64_extend_i32_u(g)|base.I64_extend_i32_u(h)<<32
return 1
Y:bh= *_i64(a,uint32(b)+28)
bW= *_i32(a,uint32(b)+36)
Z=1
bX= *_i32(a,uint32(b)+12)
if(t^-1)&base.B2i32(bX==Z)!=0{aa=Z
ab=0
goto l
}
if t==0{goto m
}
bY=int32(*_u8(a,uint32(e)))
if bY!=33{goto m
}
aW=0
bZ=int32(*_u8(a,uint32(e)+1))
if bZ==aW{aa=Z
ab=aW
goto l
}
m:aa=0
ab=t^1
l:b0= *_i32(a,uint32(l0)+200)
aX=b0-4
*_i32(a,uint32(l0)+200)=aX
b1= *_i32(a,uint32(aX))
*_i32(a,uint32(l0)+204)=b1
*_i32(a,uint32(l1))=6
*_i32(a,uint32(l1)+52)=bW
bi=32
*_i64(a,uint32(l1)+44)=base.I64_extend_i32_u(base.I32_wrap_i64(bh))|base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(bh)>>32)))<<(uint(bi)%64)
*_i32(a,uint32(l1)+40)=i
*_i64(a,uint32(l1)+32)=base.I64_extend_i32_u(g)|base.I64_extend_i32_u(h)<<(uint(bi)%64)
aY=0
*_i32(a,uint32(l1)+28)=aY
bj=0
*_i64(a,uint32(l1)+20)=bj
*_i64(a,uint32(l1)+12)=bj
*_i32(a,uint32(l1)+8)=e
*_i32(a,uint32(l1)+4)=f
b2= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1)+12)=b2
b3= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+24)=ab
*_i32(a,uint32(l1)+20)=aa
*_i32(a,uint32(l1)+16)=b3
b4= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+28)=b4
*_i32(a,uint32(l0)+156)=aY
b5= *_i32(a,uint32(l0)+152)
aZ=1
*_i32(a,uint32(l0)+152)=b5+aZ
a0= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=a0+40
b6= *_i32(a,uint32(a0))
*_i32(a,uint32(l0)+128)=base.B2i32(b6==2)
return aZ
k:if l2==0{goto Z
}
if R==8{ck= *_i64(a,uint32(b)+28)
ca= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l0)+204)=11
*_i32(a,uint32(l1))=9
*_i32(a,uint32(l1)+52)=ca
*_i64(a,uint32(l1)+44)=ck
*_i32(a,uint32(l1)+40)=i
*_i32(a,uint32(l1)+28)=0
*_i64(a,uint32(l1)+20)=0
a2=1
*_i32(a,uint32(l1)+16)=a2
*_i32(a,uint32(l1)+12)=r
*_i32(a,uint32(l1)+8)=e
*_i32(a,uint32(l1)+4)=f
*_i64(a,uint32(l1)+32)=base.I64_extend_i32_u(g)|base.I64_extend_i32_u(h)<<32
return a2
}
Z:a3=0
if base.B2i32(f==a3)&(t^-1)==a3{goto aa
}
cl= *_i64(a,uint32(b)+16)
cd= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0)+24)=cd
*_i64(a,uint32(l0)+16)=cl
if l2!=0{goto ab
}
a6=8968377
ac: *_i32(a,uint32(l0)+28)=a6
*_i32(a,uint32(l0))=4
*_i32(a,uint32(l0)+4)=8483020
*_i32(a,uint32(l0)+40)=i
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_u(g)|base.I64_extend_i32_u(h)<<32
a7=0
ad=a7
ae=a7
af=D
goto e
aa:ac=Fn38022(m,1)
a=m.M
if ac!=0{a4=0
*_u8(a,uint32(ac))=uint8(a4)
cb= *_i32(a,uint32(l0)+200)
a5=cb-4
*_i32(a,uint32(l0)+200)=a5
cc= *_i32(a,uint32(a5))
*_i32(a,uint32(l0)+204)=cc
*_i32(a,uint32(l1))=6
*_i32(a,uint32(l1)+52)=O
bk=32
*_i64(a,uint32(l1)+44)=base.I64_extend_i32_u(Q)|base.I64_extend_i32_u(P)<<(uint(bk)%64)
*_i32(a,uint32(l1)+40)=i
*_i64(a,uint32(l1)+32)=base.I64_extend_i32_u(g)|base.I64_extend_i32_u(h)<<(uint(bk)%64)
*_i64(a,uint32(l1)+24)=4294967296
*_i32(a,uint32(l1)+20)=r
*_i32(a,uint32(l1)+16)=a4
*_i32(a,uint32(l1)+12)=ac
*_i32(a,uint32(l1)+8)=e
*_i32(a,uint32(l1)+4)=f
return 1
}
*_i32(a,uint32(l0))=1
n=e
o=0
p=f
q=D
goto a
ab:a6=8968501
goto ac
s:Fn38023(m,p)
a=m.M
goto t
u:Fn38023(m,o)
a=m.M
goto v
w:Fn38023(m,q)
a=m.M
goto x
y:Fn38023(m,n)
a=m.M
goto z
}
func Fn16049(m*base.Module)int32{a:=m.M
var aE,aF,aG,aH,aI,P,aJ,n,aK,aL,b,aM,o,aN,Q,R int32
var aO,aP,aQ,aR,aS,g,aT,p,aU,S,aV,aW,j,aX,q,aY int32
var aZ,h,a0,r,a1,a2,f,a3,s,a4,T,a5,i,a6,t,a7 int32
var U,a8,c,a9,u,ba,V,W,bb,bc,bd,be,bf,d,bg,v int32
var bh,X,Y,bi,bj,bk,bl,bm,bn,e,bo,w,bp,Z,aa,bq int32
var br,bs,bt,bu,ab,bv,bw,ac,bx,by,ad,bz,bA,ae,bB,bC int32
var af,bD,bE,ag,bF,bG,ah,bH,bI,ai,bJ,bK,aj,bL,bM,ak int32
var bN,bO,al,bP,bQ,am,bR,bS,an,bT,bU,ao,bV,bW,ap,bX int32
var bY,aq,bZ,b0,ar,b1,b2,x,b3,y,b4,as,b5,b6,z,b7 int32
var A,b8,B,b9,at,ca,cb,C,cc,D,cd,E,ce,F,cf,au int32
var cg,ch,av,ci,cj,G,ck,H,cl,aw,cm,cn,ax,co,cp,ay int32
var cq,cr,I,cs,az,ct,cu,aA,cv,cw,aB,cx,cy,J,cz,cA int32
var cB,K,cC,cD,cE,L,cF,cG,cH,cI,aC,cJ int32
var N,aD,O,k,l int64
aE=m.G0
aF=m.G4
if aE-aF<65536{goto d
}
aG=m.G0
m.G0=aG-32
Fn15344(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
if aI==0{goto e
}
f:aC=0
g:cJ=m.G0
m.G0=cJ+32
return aC
d:base.Wasm_trap_unreachable()
for{}
a:return 0
b:Fn16051(m)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
aC= -1
goto g
e: *(*int64)(unsafe.Add(a,_consts[97]))=9218868437227405312
*(*int64)(unsafe.Add(a,_consts[98]))=9221120237041090560
*(*int64)(unsafe.Add(a,_consts[99]))= -4503599627370496
P=Fn15163(m,40)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[100]))=P
if P==0{goto h
}
aL= *(*int32)(unsafe.Add(a,_consts[101]))
b=m.T0[aL].(func(*base.Module,int32)int32)(m,120)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if b==0{goto i
}
base.MemoryFill(m,b+4,int32(0),int32(116))
Q=9151943
*_i32(a,uint32(b)+112)=Q
R=8922799
*_i32(a,uint32(b)+8)=R
*_i32(a,uint32(b)+52)=6
*_i32(a,uint32(b))=1
aO= *(*int32)(unsafe.Add(a,_consts[100]))
aP=Fn15173(m,aO,R,Q,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if 0<=aP{goto j
}
Fn15879(m,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
k: *(*int32)(unsafe.Add(a,_consts[102]))=0
goto b
h:n=0
Fn15147(m,n,n,n,15,n)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
j: *(*int32)(unsafe.Add(a,_consts[102]))=b
*_i32(a,uint32(b)+88)=45
*_i32(a,uint32(b)+52)=3
*_i32(a,uint32(b)+64)=b
aS= *(*int32)(unsafe.Add(a,_consts[101]))
g=m.T0[aS].(func(*base.Module,int32)int32)(m,28)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if g==0{goto l
}
N=0
*_i64(a,uint32(g)+20)=N
*_i64(a,uint32(g)+12)=N
*_i64(a,uint32(g)+4)=N
*_i32(a,uint32(g))=25
S=1
*_i32(a,uint32(g)+20)=S
*_i32(a,uint32(g)+16)=S
aV= *(*int32)(unsafe.Add(a,_consts[102]))
*_i32(a,uint32(aV)+28)=g
aW= *(*int32)(unsafe.Add(a,_consts[101]))
j=m.T0[aW].(func(*base.Module,int32)int32)(m,20)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if j==0{goto m
}
aD=0
*_i64(a,uint32(j)+12)=aD
*_i64(a,uint32(j)+4)=aD
*_i32(a,uint32(j))=6
*_i32(a,uint32(g)+12)=j
aZ= *(*int32)(unsafe.Add(a,_consts[101]))
h=m.T0[aZ].(func(*base.Module,int32)int32)(m,28)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if h==0{goto n
}
O=0
*_i64(a,uint32(h)+20)=O
*_i64(a,uint32(h)+12)=O
*_i64(a,uint32(h)+4)=O
*_i32(a,uint32(h))=25
*_i32(a,uint32(h)+20)=1073741824
*_i32(a,uint32(h)+16)=0
*_i32(a,uint32(j)+12)=h
a2= *(*int32)(unsafe.Add(a,_consts[101]))
f=m.T0[a2].(func(*base.Module,int32)int32)(m,44)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if f==0{goto o
}
k=0
*_i64(a,uint32(f)+28)=k
*_i64(a,uint32(f)+20)=k
*_i64(a,uint32(f)+36)=k
*_i64(a,uint32(f)+12)=k
*_i64(a,uint32(f)+4)=k
T=2
*_i32(a,uint32(f))=T
*_i32(a,uint32(f)+28)=1
*_i32(a,uint32(f)+24)=T
*_i32(a,uint32(h)+12)=f
a5= *(*int32)(unsafe.Add(a,_consts[101]))
i=m.T0[a5].(func(*base.Module,int32)int32)(m,44)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if i==0{goto p
}
l=0
*_i64(a,uint32(i)+24)=l
*_i32(a,uint32(i)+40)=0
*_i64(a,uint32(i)+32)=l
*_i64(a,uint32(i)+16)=l
*_i64(a,uint32(i)+8)=l
*_i64(a,uint32(i))=l
*_i64(a,uint32(i)+24)=4294967298
U= *(*int32)(unsafe.Add(a,_consts[102]))
*_i32(a,uint32(U)+84)=i
a8= *(*int32)(unsafe.Add(a,_consts[101]))
c=m.T0[a8].(func(*base.Module,int32)int32)(m,120)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if c==0{goto q
}
base.MemoryFill(m,c+4,int32(0),int32(116))
V=9151943
*_i32(a,uint32(c)+112)=V
W=8924224
*_i32(a,uint32(c)+8)=W
*_i32(a,uint32(c)+64)=U
*_i32(a,uint32(c))=1
*_i32(a,uint32(c)+52)=6
bb= *(*int32)(unsafe.Add(a,_consts[100]))
bc=Fn15173(m,bb,W,V,c)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if 0<=bc{goto r
}
Fn15879(m,c)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
s: *(*int32)(unsafe.Add(a,_consts[103]))=0
goto b
i:o=0
Fn15147(m,o,o,o,15,o)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto k
l:p=0
Fn15147(m,p,p,p,15,p)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
m:q=0
Fn15147(m,q,q,q,15,q)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
n:r=0
Fn15147(m,r,r,r,15,r)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
o:s=0
Fn15147(m,s,s,s,15,s)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
p:t=0
Fn15147(m,t,t,t,15,t)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto b
r: *(*int32)(unsafe.Add(a,_consts[103]))=c
*_i32(a,uint32(c)+88)=46
bf= *(*int32)(unsafe.Add(a,_consts[101]))
d=m.T0[bf].(func(*base.Module,int32)int32)(m,120)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if d==0{goto t
}
base.MemoryFill(m,d+4,int32(0),int32(116))
X=9151943
*_i32(a,uint32(d)+112)=X
Y=8850815
*_i32(a,uint32(d)+8)=Y
*_i32(a,uint32(d)+64)=c
*_i32(a,uint32(d))=1
*_i64(a,uint32(d)+48)=25769820416
bi= *(*int32)(unsafe.Add(a,_consts[100]))
bj=Fn15173(m,bi,Y,X,d)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if 0<=bj{goto u
}
Fn15879(m,d)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
v: *(*int32)(unsafe.Add(a,_consts[104]))=0
goto b
q:u=0
Fn15147(m,u,u,u,15,u)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto s
u: *(*int32)(unsafe.Add(a,_consts[104]))=d
*_i32(a,uint32(d)+88)=1
bm= *(*int32)(unsafe.Add(a,_consts[103]))
bn= *(*int32)(unsafe.Add(a,_consts[101]))
e=m.T0[bn].(func(*base.Module,int32)int32)(m,120)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if e==0{goto w
}
base.MemoryFill(m,e+4,int32(0),int32(116))
Z=9151943
*_i32(a,uint32(e)+112)=Z
aa=8803929
*_i32(a,uint32(e)+8)=aa
*_i32(a,uint32(e)+64)=bm
*_i32(a,uint32(e))=1
*_i64(a,uint32(e)+48)=25769820416
bq= *(*int32)(unsafe.Add(a,_consts[100]))
br=Fn15173(m,bq,aa,Z,e)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if 0<=br{goto x
}
Fn15879(m,e)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
c: *(*int32)(unsafe.Add(a,_consts[105]))=0
goto b
t:v=0
Fn15147(m,v,v,v,15,v)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto v
x: *(*int32)(unsafe.Add(a,_consts[105]))=e
*_i32(a,uint32(e)+88)=3
bu= *(*int32)(unsafe.Add(a,_consts[103]))
ab=Fn16050(m,8897176,10,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[106]))=ab
if ab==0{goto b
}
bw= *(*int32)(unsafe.Add(a,_consts[103]))
ac=Fn16050(m,8931560,11,bw)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[107]))=ac
if ac==0{goto b
}
by= *(*int32)(unsafe.Add(a,_consts[103]))
ad=Fn16050(m,8930911,4,by)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[108]))=ad
if ad==0{goto b
}
bA= *(*int32)(unsafe.Add(a,_consts[103]))
ae=Fn16050(m,8684194,8,bA)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[109]))=ae
if ae==0{goto b
}
bC= *(*int32)(unsafe.Add(a,_consts[103]))
af=Fn16050(m,8823055,9,bC)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[110]))=af
if af==0{goto b
}
bE= *(*int32)(unsafe.Add(a,_consts[103]))
ag=Fn16050(m,8823080,6,bE)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[111]))=ag
if ag==0{goto b
}
bG= *(*int32)(unsafe.Add(a,_consts[103]))
ah=Fn16050(m,8424623,7,bG)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[112]))=ah
if ah==0{goto b
}
bI= *(*int32)(unsafe.Add(a,_consts[103]))
ai=Fn16050(m,8424633,5,bI)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[113]))=ai
if ai==0{goto b
}
bK= *(*int32)(unsafe.Add(a,_consts[103]))
aj=Fn16050(m,8730043,12,bK)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[114]))=aj
if aj==0{goto b
}
bM= *(*int32)(unsafe.Add(a,_consts[103]))
ak=Fn16050(m,8524692,13,bM)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[115]))=ak
if ak==0{goto b
}
bO= *(*int32)(unsafe.Add(a,_consts[103]))
al=Fn16050(m,8949786,14,bO)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[116]))=al
if al==0{goto b
}
bQ= *(*int32)(unsafe.Add(a,_consts[103]))
am=Fn16050(m,8767399,15,bQ)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[117]))=am
if am==0{goto b
}
bS= *(*int32)(unsafe.Add(a,_consts[103]))
an=Fn16050(m,9270231,29,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[118]))=an
if an==0{goto b
}
bU= *(*int32)(unsafe.Add(a,_consts[103]))
ao=Fn16050(m,8405502,43,bU)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[119]))=ao
if ao==0{goto b
}
bW= *(*int32)(unsafe.Add(a,_consts[103]))
ap=Fn16050(m,8405512,44,bW)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[120]))=ap
if ap==0{goto b
}
bY= *(*int32)(unsafe.Add(a,_consts[103]))
aq=Fn16050(m,9246512,28,bY)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[121]))=aq
if aq==0{goto b
}
b0= *(*int32)(unsafe.Add(a,_consts[103]))
ar=Fn16050(m,8940809,21,b0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[122]))=ar
if ar==0{goto b
}
b2= *(*int32)(unsafe.Add(a,_consts[105]))
x=Fn16050(m,8668945,30,b2)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[123]))=x
if x==0{goto b
}
y=Fn16050(m,8668969,31,x)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[124]))=y
if y==0{goto b
}
as=Fn16050(m,8668988,32,y)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[125]))=as
if as==0{goto b
}
b6= *(*int32)(unsafe.Add(a,_consts[123]))
z=Fn16050(m,8842416,37,b6)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[126]))=z
if z==0{goto b
}
A=Fn16050(m,8482294,35,z)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[127]))=A
if A==0{goto b
}
B=Fn16050(m,8469573,39,A)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[128]))=B
if B==0{goto b
}
at=Fn16050(m,8886203,41,B)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[129]))=at
if at==0{goto b
}
cb= *(*int32)(unsafe.Add(a,_consts[123]))
C=Fn16050(m,8669007,33,cb)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[130]))=C
if C==0{goto b
}
D=Fn16050(m,8842512,38,C)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[131]))=D
if D==0{goto b
}
E=Fn16050(m,8495607,36,D)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[132]))=E
if E==0{goto b
}
F=Fn16050(m,8469594,40,E)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[133]))=F
if F==0{goto b
}
au=Fn16050(m,8886208,42,F)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[134]))=au
if au==0{goto b
}
ch= *(*int32)(unsafe.Add(a,_consts[130]))
av=Fn16050(m,8668953,34,ch)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[135]))=av
if av==0{goto b
}
cj= *(*int32)(unsafe.Add(a,_consts[104]))
G=Fn16050(m,8851321,2,cj)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[136]))=G
if G==0{goto b
}
H=Fn16050(m,8763907,16,G)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[137]))=H
if H==0{goto b
}
aw=Fn16050(m,8963489,17,H)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[138]))=aw
if aw==0{goto b
}
cn= *(*int32)(unsafe.Add(a,_consts[137]))
ax=Fn16050(m,8941075,20,cn)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[139]))=ax
if ax==0{goto b
}
cp= *(*int32)(unsafe.Add(a,_consts[137]))
ay=Fn16050(m,9250676,18,cp)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[140]))=ay
if ay==0{goto b
}
cr= *(*int32)(unsafe.Add(a,_consts[139]))
I=Fn16050(m,8940823,22,cr)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[141]))=I
if I==0{goto b
}
az=Fn16050(m,9314381,23,I)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[142]))=az
if az==0{goto b
}
cu= *(*int32)(unsafe.Add(a,_consts[141]))
aA=Fn16050(m,9286447,24,cu)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[143]))=aA
if aA==0{goto b
}
cw= *(*int32)(unsafe.Add(a,_consts[141]))
aB=Fn16050(m,9167056,26,cw)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[144]))=aB
if aB==0{goto b
}
cy= *(*int32)(unsafe.Add(a,_consts[103]))
J=Fn16050(m,9220772,27,cy)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[145]))=J
if J==0{goto b
}
cA= *(*int32)(unsafe.Add(a,_consts[144]))
*_i32(a,uint32(J)+28)=cA
cB= *(*int32)(unsafe.Add(a,_consts[103]))
K=Fn16050(m,9215842,25,cB)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[146]))=K
if K==0{goto b
}
cD= *(*int32)(unsafe.Add(a,_consts[143]))
*_i32(a,uint32(K)+28)=cD
cE= *(*int32)(unsafe.Add(a,_consts[103]))
L=Fn16050(m,9212215,19,cE)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[147]))=L
if L==0{goto b
}
cG=1
*(*uint8)(unsafe.Add(a,_consts[96]))=uint8(cG)
cH= *(*int32)(unsafe.Add(a,_consts[140]))
*_i32(a,uint32(L)+28)=cH
goto f
w:w=0
Fn15147(m,w,w,w,15,w)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto c
goto c
}
func Fn16332(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,ck,cl,cm,at,I,cn,co,cp,ah,cq,cr,u,A,J,cs int32
var ct,cu,B,cv,au,q,cw,cx,cy,av,C,K,cz,cA,cB,D int32
var cC,cD,cE,aw,E,L,cF,cG,cH,F,cI,cJ,cK,ax,c,d int32
var f,ay,cL,cM,az,cN,aA,ai,aB,N,O,aC,aD,aE,cO,aF int32
var aG,cP,cQ,cR,aH,aI,cS,aJ,cT,aK,cU,cV,cW,cX,cY,cZ int32
var c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,aL,G,n,dc int32
var dd,de,df,dg,P,aM,aN,aO,dh,Q,aP,aQ,aR,di,aS,aT int32
var dj,dk,dl,aU,aV,dm,aW,dn,aj,aX,aY,aZ,do,a0,a1,dp int32
var dq,dr,a2,a3,ds,a4,dt,ak,a5,a6,R,S,a7,a8,a9,du int32
var ba,bb,dv,dw,dx,bc,bd,dy,be,dz,T,o,bf,bg,bh,dA int32
var bi,bj,dB,dC,dD,bk,bl,dE,bm,dF,dG,dH,dI,v,bn,bo int32
var bp,bq,al,dJ,dK,dL,br,dM,dN,w,dO,dP,dQ,dR,bs,dS int32
var bt,h,am,dT,bu,bv,bw,dU,bx,by,dV,dW,dX,bz,bA,dY int32
var bB,dZ,d0,d1,bC,bD,b,bE,d2,bF,bG,bH,d3,bI,bJ,d4 int32
var d5,d6,bK,bL,d7,bM,d8,d9,ea,bN,bO,r,bP,an,eb,bQ int32
var ec,ao,H,U,V,e,W,ed,ee,ef,p,eg,eh,ei,bR,X int32
var Y,Z,ej,ek,el,bS,bT,bU,bV,bW,bX,aa,em,en,eo,bY int32
var bZ,b0,b1,b2,b3,b4,ep,eq,b5,er,es,et,x,i,eu,b6 int32
var ab,b7,ev,b8,ap,b9,ew,ex,ca,ey,aq,cb,ez,cc,ac,ad int32
var eA,cd,eB,eC,eD,eE,eF,eG,eH,eI,ce,ar,s,t,y,eJ int32
var eK,eL,eM,eN,ae,eO,eP,eQ,af,ag,eR,eS,eT,z,eU,eV int32
var eW,cf,eX,as,eY,eZ,e0,cg,j,k,g,ch,e1,ci,e2 int32
var cj int64
_,_,_,_,_,_,_,_,_,_,_,_=cx,cD,cJ,cU,cW,cY,c0,c2,c4,c6,c8,da
l=0
ck= *_i32(a,uint32(l0)+1784)
cl=int32(*_u8(a,uint32(ck)+18))
if cl&3!=0{goto L
}
cj= *_i64(a,uint32(l0)+2008)
if cj&4194304==0{goto M
}
if cj&2097152==0{goto N
}
if l1==0{goto O
}
cm= *_i32(a,uint32(l1))
at=cm
P:if at<=0{goto Q
}
I=0
if l1==I{ah=I
goto u
}
cn= *_i32(a,uint32(l1))
if cn<=I{ah=I
goto u
}
co= *_i32(a,uint32(l1)+4)
cp= *_i32(a,uint32(co+0))
ah=cp
u:cq= *_i32(a,uint32(ah)+24)
if cq!=524288{goto R
}
if l2==0{goto S
}
cr= *_i32(a,uint32(l2))
u=cr
T:if u<=0{goto U
}
A=l
V:J=0
if l2==J{B=J
goto g
}
if A<0{B=J
goto g
}
cs= *_i32(a,uint32(l2))
if cs<=A{B=J
goto g
}
ct= *_i32(a,uint32(l2)+4)
cu= *_i32(a,uint32(ct+A<<2))
B=cu
g:cv= *_i32(a,uint32(B)+24)
if cv==524288{goto W
}
au=A+1
if u!=au{A=au
goto V
}
c=l2
d=l1
f=l
c:ay= *_i32(a,uint32(l0)+12)
cL= *_i32(a,uint32(ay)+116)
cM=int32(*_u8(a,uint32(cL)+40))
if cM&8!=0{goto h
}
az= *_i32(a,uint32(ay))
if az<772{goto h
}
if az==65536{goto h
}
cN= *_i32(a,uint32(l0)+1976)
if cN==0{goto i
}
aA=0
ai= *_i32(a,uint32(l0)+188)
if ai==aA{an=aA
goto v
}
aB=0
N=aB
O=aB
X:if N<0{goto j
}
if ai<=N{goto j
}
aC= *_i32(a,uint32(l0)+60)
if aC!=0{goto Y
}
aD=4160
Z:aE= *_i32(a,uint32(l0+aD))
if aE==0{goto aa
}
aF= *_i32(a,uint32(l0)+1784)
if aC!=0{goto ab
}
aG=4164
ac:cP= *_i32(a,uint32(l0+aG))
cQ=Fn37982(m,aE,2,cP)
a=m.M
if cQ==0{aH=aF
goto w
}
cR= *_i32(a,uint32(aF)+20)
aJ=cR
ad:cT= *_i32(a,uint32(O+aJ+4))
if cT!=0{goto i
}
j:aK=N+1
if ai!=aK{N=aK
O=O+20
goto X
}
an=0
v:if c==0{goto ae
}
eb= *_i32(a,uint32(c))
bQ=eb
af:if bQ<=0{goto ag
}
ao=0
H=ao
U=ao
V=ao
e=l
ah:W=0
if c==W{p=W
goto k
}
if H<0{p=W
goto k
}
ed= *_i32(a,uint32(c))
if ed<=H{p=W
goto k
}
ee= *_i32(a,uint32(c)+4)
ef= *_i32(a,uint32(ee+H<<2))
p=ef
k:eg= *_i32(a,uint32(l0)+12)
eh= *_i32(a,uint32(eg)+116)
ei= *_i32(a,uint32(eh)+40)
bR=p+ei&8
X= *_i32(a,uint32(bR)+36)
Y= *_i32(a,uint32(l0)+36)
Z= *_i32(a,uint32(bR)+32)
if Y!=Z{goto ai
}
bW=0
aj:bX=bW
ak:if bX<0{j=U
k=V
g=e
goto b
}
aa= *_i32(a,uint32(l0)+36)
if aa!=X{goto al
}
b2=0
am:b3=b2
an:if 0<b3{j=U
k=V
g=e
goto b
}
b4= *_i32(a,uint32(l0)+12)
ep= *_i32(a,uint32(b4)+116)
eq=int32(*_u8(a,uint32(ep)+40))
if eq&8!=0{goto x
}
b5= *_i32(a,uint32(b4))
if b5<772{goto x
}
if b5!=65536{s=U
t=V
goto y
}
x:er= *_i32(a,uint32(l0)+2700)
es= *_i32(a,uint32(l0)+748)
et= *_i32(a,uint32(l0)+752)
x= *_i32(a,uint32(p)+20)
i= *_i32(a,uint32(p)+16)
if i&456!=0{goto ao
}
ap:b6=er&32
ab=0
b7=base.B2i32((b6|es)&i!=ab)&base.B2i32((b6<<1|et)&x!=ab)
ev=base.B2i32(i&258==ab)
b8=b7&ev
if i&258==ab{ad=b8
goto z
}
if b7==0{ad=b8
goto z
}
ap=1
b9=0
ew=Fn16599(m,l0,b9,b9)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
if ew!=0{ac=ap
goto l
}
ca= *_i32(a,uint32(l0)+2164)
if ca==0{ac=ap
goto l
}
ey= *_i32(a,uint32(l0)+2168)
aq=ey
cb=ca
aq:ez=int32(*_u8(a,uint32(aq)+1))
if ez<<8!=256{goto ar
}
ac=0
l:ad=ac
z:if i&132!=0{goto as
}
if ad==0{j=i
k=x
g=e
goto b
}
s=i
t=x
y:y=Fn19446(m,d,p)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
if y<0{j=s
k=t
g=e
goto b
}
eK= *_i32(a,uint32(p)+56)
eL=Fn16383(m,l0,65538,eK,0,p)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
if eL==0{j=s
k=t
g=e
goto b
}
if s&4==0{goto m
}
if t&8==0{goto m
}
eN=int32(*_u8(a,uint32(l0)+928))
if eN==0{goto m
}
if e!=0{j=s
k=t
g=e
goto b
}
ae=0
if d==ae{af=ae
goto n
}
if y<0{af=ae
goto n
}
eO= *_i32(a,uint32(d))
if eO<=y{af=ae
goto n
}
eP= *_i32(a,uint32(d)+4)
eQ= *_i32(a,uint32(eP+y<<2))
af=eQ
n:j=s
k=t
g=af
b:ch=H+1
if c==0{goto at
}
e1= *_i32(a,uint32(c))
ci=e1
au:if ch<ci{H=ch
U=j
V=k
e=g
goto ah
}
Fn19439(m,f)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
return g
L:c=l2
d=l1
f=l
goto c
M:c=l1
d=l2
f=l
goto c
N:c=l2
d=l1
f=l
goto c
O:at= -1
goto P
Q:c=l2
d=l1
f=l
goto c
R:c=l2
d=l1
f=l
goto c
S:u= -1
goto T
U:c=l2
d=l1
f=l
goto c
W:q=Fn19436(m,u)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if q!=0{goto av
}
aw:if q==0{goto ax
}
cx=Fn19448(m,q,B)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
av=A+1
if av<u{goto ay
}
az:E=0
aA:L=0
if l2==L{F=L
goto o
}
if E<0{F=L
goto o
}
cF= *_i32(a,uint32(l2))
if cF<=E{F=L
goto o
}
cG= *_i32(a,uint32(l2)+4)
cH= *_i32(a,uint32(cG+E<<2))
F=cH
o:cI= *_i32(a,uint32(F)+24)
if cI!=524288{goto aB
}
aC:ax=E+1
if u!=ax{E=ax
goto aA
}
c=q
d=l1
f=q
goto c
a:return 0
av: *_i32(a,uint32(q)+20)=10561
goto aw
ax:c=l2
d=l1
f=0
goto c
ay:C=av
aD:K=0
if l2==K{D=K
goto p
}
if C<0{D=K
goto p
}
cz= *_i32(a,uint32(l2))
if cz<=C{D=K
goto p
}
cA= *_i32(a,uint32(l2)+4)
cB= *_i32(a,uint32(cA+C<<2))
D=cB
p:cC= *_i32(a,uint32(D)+24)
if cC==524288{goto aE
}
aF:aw=C+1
if u!=aw{C=aw
goto aD
}
goto az
aE:cD=Fn19448(m,q,D)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto aF
aB:cJ=Fn19448(m,q,F)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto aC
i:an=1
goto v
h:cU=Fn16633(m,l0,0)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW=Fn16633(m,l0,1)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
cY=Fn16633(m,l0,2)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0=Fn16633(m,l0,3)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2=Fn16633(m,l0,4)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4=Fn16633(m,l0,5)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6=Fn16633(m,l0,6)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c8=Fn16633(m,l0,7)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
da=Fn16633(m,l0,8)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
aL=0
G= *_i32(a,uint32(l0)+1784)
if G!=0{goto aG
}
aH:goto i
w:aI= *_i32(a,uint32(aH)+20)
cS= *_i32(a,uint32(aI+O))
if cS==0{goto j
}
aJ=aI
goto ad
Y:aD=4168
goto Z
aa:cO= *_i32(a,uint32(l0)+1784)
aH=cO
goto w
ab:aG=4172
goto ac
aG:n= *_i32(a,uint32(l0)+744)
dc= *_i32(a,uint32(G)+4)
if dc!=0{P=1
goto q
}
dd= *_i32(a,uint32(G)+8)
if dd!=0{P=1
goto q
}
de= *_i32(a,uint32(G)+12)
if de!=0{P=1
goto q
}
df=Fn16599(m,l0,-2,0)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
P=base.B2i32(df!=0)
q:aM= *_i32(a,uint32(n)+12)
aN= *_i32(a,uint32(n))
aO=aN&1
dh= *_i32(a,uint32(n)+8)
Q= *_i32(a,uint32(l0)+188)
if 7<=Q{goto aI
}
if Q==6{goto A
}
if Q<5{T=aL
o=0
goto r
}
R=aL
S=l
aJ:a7= *_i32(a,uint32(l0)+60)
if a7!=0{goto aK
}
a8=4160
aL:a9= *_i32(a,uint32(l0+a8))
if a9==0{goto aM
}
ba= *_i32(a,uint32(l0)+1784)
if a7!=0{goto aN
}
bb=4164
aO:dv= *_i32(a,uint32(l0+bb))
dw=Fn37982(m,a9,2,dv)
a=m.M
if dw==0{bc=ba
goto B
}
dx= *_i32(a,uint32(ba)+20)
be=dx
aP:dz= *_i32(a,uint32(be)+84)
if dz==0{T=R
o=S
goto r
}
T=R|16
o=S|32
r:if aO==0{goto aQ
}
aR:v=o|1
f:bn=aO|T
bo=1
bp=aN&4096
if bp!=0{goto aS
}
bq=4
aT:al=int32(uint32(aM)>>9)&8|(dh<<(uint(bo)%32)&2|bq)|v
dJ= *_i32(a,uint32(l0))
if dJ!=0{w=al
goto s
}
dK= *_i32(a,uint32(l0)+36)
if dK!=771{w=al
goto s
}
dL= *_i32(a,uint32(n)+4)
br=int32(uint32(dL)>>12)&1|al
dM=int32(*_u8(a,uint32(n)+29))
if dM&16==0{goto aU
}
aV:w=br|8
s:if aM&bo!=0{goto aW
}
h=w
aX:if P!=0{goto aY
}
am=bn
aZ:if h&8!=0{b=h
goto d
}
dT= *_i32(a,uint32(l0)+188)
if dT<8{b=h
goto d
}
bu= *_i32(a,uint32(l0)+60)
if bu!=0{goto a0
}
bv=4160
a1:bw= *_i32(a,uint32(l0+bv))
if bw==0{goto a2
}
bx= *_i32(a,uint32(l0)+1784)
if bu!=0{goto a3
}
by=4164
a4:dV= *_i32(a,uint32(l0+by))
dW=Fn37982(m,bw,2,dV)
a=m.M
if dW==0{bz=bx
goto C
}
dX= *_i32(a,uint32(bx)+20)
bB=dX
a5:dZ= *_i32(a,uint32(bB)+144)
if dZ==0{b=h
goto d
}
d0=int32(*_u8(a,uint32(n)+29))
if d0&1==0{b=h
goto d
}
d1= *_i32(a,uint32(l0))
if d1!=0{b=h
goto d
}
bC= *_i32(a,uint32(l0)+36)
if bC&-256!=768{b=h
goto d
}
if bC==771{goto a6
}
bD=h
a7:b=bD
d:bE=int32(uint32(bp)>>12)|am
if b&8!=0{r=b
goto e
}
d2= *_i32(a,uint32(l0)+188)
if d2<9{r=b
goto e
}
bF= *_i32(a,uint32(l0)+60)
if bF!=0{goto a8
}
bG=4160
a9:bH= *_i32(a,uint32(l0+bG))
if bH==0{goto ba
}
bI= *_i32(a,uint32(l0)+1784)
if bF!=0{goto bb
}
bJ=4164
bc:d4= *_i32(a,uint32(l0+bJ))
d5=Fn37982(m,bH,2,d4)
a=m.M
if d5==0{bK=bI
goto D
}
d6= *_i32(a,uint32(bI)+20)
bM=d6
bd:d8= *_i32(a,uint32(bM)+164)
if d8==0{r=b
goto e
}
d9=int32(*_u8(a,uint32(n)+33))
if d9&1==0{r=b
goto e
}
ea= *_i32(a,uint32(l0))
if ea!=0{r=b
goto e
}
bN= *_i32(a,uint32(l0)+36)
if bN&-256!=768{r=b
goto e
}
if bN==771{goto be
}
bO=b
bf:r=bO
e: *_i32(a,uint32(l0)+752)=r|16
if bE&1!=0{goto bg
}
bP=12
bh: *_i32(a,uint32(l0)+748)=am<<7&256|bP|bE|128
goto aH
E:aX= *_i32(a,uint32(l0)+60)
if aX!=0{goto bi
}
aY=4160
bj:aZ= *_i32(a,uint32(l0+aY))
if aZ==0{goto bk
}
a0= *_i32(a,uint32(l0)+1784)
if aX!=0{goto bl
}
a1=4164
bm:dp= *_i32(a,uint32(l0+a1))
dq=Fn37982(m,aZ,2,dp)
a=m.M
if dq==0{a2=a0
goto F
}
dr= *_i32(a,uint32(a0)+20)
a4=dr
bn:dt= *_i32(a,uint32(a4)+104)
ak=base.B2i32(dt==0)&aj
bo:if ak!=0{goto bp
}
a5=528
bq:if ak!=0{goto br
}
a6=128
bs:R=a5
S=a6
goto aJ
A:aj=1
goto E
G:dn= *_i32(a,uint32(aW)+124)
aj=base.B2i32(dn==0)
goto E
H:aV= *_i32(a,uint32(aU)+20)
dm= *_i32(a,uint32(aV)+120)
if dm==0{goto A
}
aW=aV
goto G
aI:aP= *_i32(a,uint32(l0)+60)
if aP!=0{goto bt
}
aQ=4160
bu:aR= *_i32(a,uint32(l0+aQ))
if aR==0{goto bv
}
aS= *_i32(a,uint32(l0)+1784)
if aP!=0{goto bw
}
aT=4164
bx:dj= *_i32(a,uint32(l0+aT))
dk=Fn37982(m,aR,2,dj)
a=m.M
if dk==0{aU=aS
goto H
}
dl= *_i32(a,uint32(aS)+20)
aW=dl
goto G
bt:aQ=4168
goto bu
bv:di= *_i32(a,uint32(l0)+1784)
aU=di
goto H
bw:aT=4172
goto bx
F:a3= *_i32(a,uint32(a2)+20)
ds= *_i32(a,uint32(a3)+100)
if ds==0{ak=aj
goto bo
}
a4=a3
goto bn
bi:aY=4168
goto bj
bk:do= *_i32(a,uint32(l0)+1784)
a2=do
goto F
bl:a1=4172
goto bm
bp:a5=0
goto bq
br:a6=0
goto bs
B:bd= *_i32(a,uint32(bc)+20)
dy= *_i32(a,uint32(bd)+80)
if dy!=0{be=bd
goto aP
}
T=R
o=S
goto r
aK:a8=4168
goto aL
aM:du= *_i32(a,uint32(l0)+1784)
bc=du
goto B
aN:bb=4172
goto aO
aQ:if Q<2{v=o
goto f
}
bf= *_i32(a,uint32(l0)+60)
if bf!=0{goto by
}
bg=4160
bz:bh= *_i32(a,uint32(l0+bg))
if bh==0{goto bA
}
bi= *_i32(a,uint32(l0)+1784)
if bf!=0{goto bB
}
bj=4164
bC:dB= *_i32(a,uint32(l0+bj))
dC=Fn37982(m,bh,2,dB)
a=m.M
if dC==0{bk=bi
goto I
}
dD= *_i32(a,uint32(bi)+20)
bm=dD
bD:dF= *_i32(a,uint32(bm)+24)
if dF==0{v=o
goto f
}
dG=int32(*_u8(a,uint32(n)+5))
if dG&1==0{v=o
goto f
}
dH= *_i32(a,uint32(l0))
if dH!=0{v=o
goto f
}
dI= *_i32(a,uint32(l0)+36)
if dI!=771{v=o
goto f
}
goto aR
I:bl= *_i32(a,uint32(bk)+20)
dE= *_i32(a,uint32(bl)+20)
if dE==0{v=o
goto f
}
bm=bl
goto bD
by:bg=4168
goto bz
bA:dA= *_i32(a,uint32(l0)+1784)
bk=dA
goto I
bB:bj=4172
goto bC
aS:bq=5
goto aT
aU:dN=int32(*_u8(a,uint32(n)+33))
if dN&16==0{w=br
goto s
}
goto aV
aW:dO= *_i32(a,uint32(G)+20)
dP= *_i32(a,uint32(dO)+60)
dQ=Fn19725(m,dP)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
if dQ&128!=0{goto bE
}
bs=w
bF:dS=int32(*_u8(a,uint32(n)+12))
if dS&2!=0{goto bG
}
bt=w
bH:h=bt
goto aX
bE:bs=w|8
goto bF
bG:bt=bs
goto bH
aY:am=bn|2
goto aZ
C:bA= *_i32(a,uint32(bz)+20)
dY= *_i32(a,uint32(bA)+140)
if dY==0{b=h
goto d
}
bB=bA
goto a5
a0:bv=4168
goto a1
a2:dU= *_i32(a,uint32(l0)+1784)
bz=dU
goto C
a3:by=4172
goto a4
a6:bD=h|8
goto a7
D:bL= *_i32(a,uint32(bK)+20)
d7= *_i32(a,uint32(bL)+160)
if d7==0{r=b
goto e
}
bM=bL
goto bd
a8:bG=4168
goto a9
ba:d3= *_i32(a,uint32(l0)+1784)
bK=d3
goto D
bb:bJ=4172
goto bc
be:bO=b|8
goto bf
bg:bP=76
goto bh
ae:bQ= -1
goto af
ag:Fn19439(m,f)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
return 0
ai:ej= *_i32(a,uint32(l0)+12)
ek= *_i32(a,uint32(ej)+116)
el=int32(*_u8(a,uint32(ek)+40))
if el&8==0{goto bI
}
if Y==256{goto bJ
}
bT=Y
bK:if Z==256{goto bL
}
bU=Z
bM:if bU<bT{goto bN
}
bV=1
bO:bW=bV
goto aj
bI:if Y<Z{goto bP
}
bS=1
bQ:bX=bS
goto ak
bP:bS= -1
goto bQ
bJ:bT=65280
goto bK
bL:bU=65280
goto bM
bN:bV= -1
goto bO
al:em= *_i32(a,uint32(l0)+12)
en= *_i32(a,uint32(em)+116)
eo=int32(*_u8(a,uint32(en)+40))
if eo&8==0{goto bR
}
if aa==256{goto bS
}
bZ=aa
bT:if X==256{goto bU
}
b0=X
bV:if b0<bZ{goto bW
}
b1=1
bX:b2=b1
goto am
bR:if aa<X{goto bY
}
bY=1
bZ:b3=bY
goto an
bY:bY= -1
goto bZ
bS:bZ=65280
goto bT
bU:b0=65280
goto bV
bW:b1= -1
goto bX
ao:eu= *_i32(a,uint32(l0)+1976)
if eu==0{j=i
k=x
g=e
goto b
}
goto ap
ar:cc=cb-1
if cc!=0{aq=aq+2
cb=cc
goto aq
}
ac=ap
goto l
as:if ad==0{j=i
k=x
g=e
goto b
}
eA= *_i32(a,uint32(p)+12)
cd=0
eB= *_i32(a,uint32(l0)+1784)
eC=int32(*_u8(a,uint32(eB)+18))
if eC&3==cd{goto b0
}
switch eA-50380843{case 0:goto b1
case 1:goto b2
default:ce=cd
}
b3:ar=ce
J:if ar!=0{s=i
t=x
goto y
}
j=i
k=x
g=e
goto b
b0:eD=Fn16599(m,l0,0,1)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
ar=base.B2i32(eD!=0)
goto J
b2:eH=Fn16604(m,l0,24,1)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
ce=eH
goto b3
b1:eF=Fn16604(m,l0,23,1)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
ar=eF
goto J
m:ag=0
if d==ag{z=ag
goto t
}
if y<0{z=ag
goto t
}
eR= *_i32(a,uint32(d))
if eR<=y{z=ag
goto t
}
eS= *_i32(a,uint32(d)+4)
eT= *_i32(a,uint32(eS+y<<2))
z=eT
t:if an!=0{goto b4
}
eV= *_i32(a,uint32(l0)+4)
eW= *_i32(a,uint32(z)+52)
cf=eW&255
if uint32(cf)<=14{goto b5
}
as=0
b6:if as==0{goto K
}
eY=Fn18072(m,as,9380767)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
if eY==0{goto K
}
Fn19439(m,f)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
return z
b4:Fn19439(m,f)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
return z
K:if e!=0{goto b7
}
cg=z
b8:j=s
k=t
g=cg
goto b
b5:eX= *_i32(a,uint32(eV+cf<<2)+840)
as=eX
goto b6
b7:cg=e
goto b8
at:ci= -1
goto au
}
func Fn18497(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var S,b,u,v,w,g,h,i,j,x,k,l,c,n,o,p int32
var T,y,z,U,V,W,A,B,X,C,Y,D,Z,aa,E,ab int32
var ac,ad,F,G,H,I,ae,J,af,K,q,d,ag,L,N,r int32
var s,ah,ai,aj,ak,al,am,an,e,ao,ap,aq,O,ar,P,Q int32
var R,as,f int32
var t int64
_=ao
S=m.G0
b=S-144
m.G0=b
u=1
if l2==0{f=u
goto c
}
v= *_i32(a,uint32(l2))
if v==0{f=u
goto c
}
w= *_i32(a,uint32(l0))
if w!=0{goto k
}
g= -1
l:h= *_i32(a,uint32(l0)+60)
i=b+16
j=l2
x=v
m:k=0
base.MemoryFill(m,b+40,k,int32(104))
t=0
*_i64(a,uint32(i)+16)=t
*_i64(a,uint32(i)+8)=t
*_i64(a,uint32(i))=t
*_i32(a,uint32(b)+44)=l1
*_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+8)=h
*_i32(a,uint32(b)+12)=g
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b)+28)=x
l=24237936
c=k
n=k
n:o= *_i32(a,uint32(c)+uint32(_consts[148]))
p= -1
T=base.B2i32(o==p)
y= *_i32(a,uint32(c)+uint32(_consts[149]))
if T==base.B2i32(y!=p){goto a
}
z= *_i32(a,uint32(c)+uint32(_consts[150]))
if z!= -1{goto o
}
p:if o==p{goto g
}
V= *_i32(a,uint32(b)+4)
if V==o{goto g
}
W= *_i32(a,uint32(b)+8)
if W!=y{goto a
}
g:A=l+n*40
B= *_i32(a,uint32(b)+16)
if B!=0{goto q
}
C= *_i32(a,uint32(b)+20)
if C!=0{goto r
}
H= *_i32(a,uint32(b)+28)
if H==0{goto s
}
I= *_i32(a,uint32(c)+uint32(_consts[151]))
if I!=0{goto t
}
u:J= *_i32(a,uint32(c)+uint32(_consts[152]))
if J==0{goto v
}
af=Fn18852(m,H,J)
a=m.M
if af==0{q=A
goto d
}
a:K=c+40
if 3440!=K{c=K
n=n+1
goto n
}
d=0
e:if d!=0{goto w
}
r=11527
x: *_i32(a,uint32(b)+72)=j
*_i32(a,uint32(b)+40)=l0
s=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,7,d,b+40)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if s<=0{e=s
goto h
}
ai= *_i32(a,uint32(b)+44)
if ai==0{e=s
goto h
}
aj= *_i32(a,uint32(b)+48)
ak= *_i32(a,uint32(b)+60)
al= *_i32(a,uint32(b)+64)
am=Fn18636(m,l0,h,g,aj,ak,al)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
e=am
h:if e<0{goto y
}
*_i32(a,uint32(b)+60)=e
ao=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,8,d,b+40)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
aq= *_i32(a,uint32(b)+60)
O= *_i32(a,uint32(b)+132)
if O!=0{goto z
}
i:if aq<=0{goto f
}
P=j+20
Q= *_i32(a,uint32(P))
if Q!=0{j=P
x=Q
goto m
}
f=1
c:m.G0=b+144
return f
k:g=w
goto l
f:f=0
goto c
y:R= *_i32(a,uint32(b)+132)
if R==0{goto f
}
Fn18829(m,R,9131175,719)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
goto f
d:d=q
goto e
v:q=l+c
goto d
o:U= *_i32(a,uint32(b)+12)
if U&z==0{goto a
}
goto p
q:X= *_i32(a,uint32(c)+uint32(_consts[153]))
if B!=X{goto a
}
q=A
goto d
r:Y= *_i32(a,uint32(c)+uint32(_consts[151]))
switch Y{case 0,2:default:goto a
}
D= *_i32(a,uint32(c)+uint32(_consts[154]))
if D==0{goto j
}
Z=Fn18852(m,C,D)
a=m.M
if Z!=0{goto j
}
aa= *_i32(a,uint32(b)+20)
F=0
G=aa
A: *_i32(a,uint32(b)+24)=F
*_i32(a,uint32(b)+20)=G
d=l+c
goto e
j:E= *_i32(a,uint32(c)+uint32(_consts[155]))
if E==0{goto a
}
ab= *_i32(a,uint32(b)+24)
ac=Fn18852(m,ab,E)
a=m.M
if ac!=0{goto a
}
ad= *_i32(a,uint32(b)+24)
F=ad
G=0
goto A
s:d=0
goto e
t:ae= *_i32(a,uint32(b))
if ae!=I{goto a
}
goto u
w:ag= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+48)=ag
L= *_i32(a,uint32(d)+36)
if L!=0{goto B
}
N=11527
C:r=N
goto x
B:N=L
goto C
b:return 0
z:Fn18829(m,O,9131175,719)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
goto i
goto i
}
func Fn18629(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,u,v,w,b,g,x,y,z,A,B,h,i,C,D,E int32
var j,k,F,G,H,l,n,I,J,K,f,L,N,o,p,O int32
var P,q,r,s,Q,R,S,T,U,V,t,d,c,W int32
e=0
u=m.G0
v=m.G4
if u-v<65536{goto j
}
w=m.G0
m.G0=w-32
b= *_i32(a,uint32(l0))
if b==0{d=e
goto b
}
g=b&2048
if g!=0{goto k
}
l:if b&49648!=0{goto m
}
n:if b&1536!=0{goto o
}
p:if b&6!=0{goto q
}
r:if b&12288==0{goto i
}
B= *_i32(a,uint32(l0)+24)
if B==0{goto i
}
d:if g==0{goto e
}
s:h= *_i32(a,uint32(l0)+20)
if h==0{goto e
}
i= *_i32(a,uint32(h)+44)
if i==0{goto e
}
C= *_i32(a,uint32(l0)+24)
D=m.T0[i].(func(*base.Module,int32,int32)int32)(m,C,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=D
c:W=m.G0
m.G0=W+32
return c
j:base.Wasm_trap_unreachable()
for{}
b:c=d
goto c
i:T= *_i32(a,uint32(l0)+16)
if T!=0{goto t
}
U=Fn18497(m,l0,2,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
t=U
u:d=t
goto b
e:if b&49648==0{goto f
}
j= *_i32(a,uint32(l0)+20)
if j==0{goto f
}
k= *_i32(a,uint32(j)+120)
if k==0{goto f
}
F= *_i32(a,uint32(l0)+24)
G=m.T0[k].(func(*base.Module,int32,int32)int32)(m,F,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=G
goto c
k:x= *_i32(a,uint32(l0)+24)
if x!=0{goto s
}
goto l
m:y= *_i32(a,uint32(l0)+24)
if y!=0{goto d
}
goto n
o:z= *_i32(a,uint32(l0)+24)
if z!=0{goto d
}
goto p
q:A= *_i32(a,uint32(l0)+20)
if A!=0{goto d
}
goto r
a:return 0
f:if b&1536==0{goto g
}
l= *_i32(a,uint32(l0)+20)
if l==0{goto g
}
n= *_i32(a,uint32(l)+56)
if n==0{goto g
}
I= *_i32(a,uint32(l0)+24)
J=m.T0[n].(func(*base.Module,int32,int32)int32)(m,I,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c=J
goto c
g:if b&6==0{goto h
}
f= *_i32(a,uint32(l0)+16)
if f==0{goto h
}
L= *_i32(a,uint32(f)+72)
if L==0{goto h
}
N= *_i32(a,uint32(l0)+20)
o=0
p= *_i32(a,uint32(f)+72)
if p==o{q=o
goto v
}
O=m.T0[p].(func(*base.Module,int32,int32)int32)(m,N,l1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
q=O
v:c=q
goto c
h:if b&12288==0{d=e
goto b
}
r= *_i32(a,uint32(l0)+20)
if r==0{d=e
goto b
}
s= *_i32(a,uint32(r)+56)
if s==0{d=e
goto b
}
Q= *_i32(a,uint32(l0)+24)
R=m.T0[s].(func(*base.Module,int32,int32)int32)(m,Q,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=R
goto c
t:t=0
goto u
}
func Fn18630(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,v,d,b,f,w,x,y,z,A,g,h,B,C,D int32
var i,j,E,F,G,k,l,H,I,J,n,o,K,L,N,e int32
var O,P,p,q,Q,R,r,S,T,U,s,V,W,X,Y,c int32
t=m.G0
u=m.G4
if t-u<65536{goto j
}
v=m.G0
d=v-16
m.G0=d
b= *_i32(a,uint32(l0))
if b==0{goto c
}
f=b&2048
if f!=0{goto k
}
l:if b&49648!=0{goto m
}
n:if b&1536!=0{goto o
}
p:if b&6!=0{goto q
}
r:if b&12288==0{goto i
}
A= *_i32(a,uint32(l0)+24)
if A==0{goto i
}
d:if f==0{goto e
}
s:g= *_i32(a,uint32(l0)+20)
if g==0{goto e
}
h= *_i32(a,uint32(g)+52)
if h==0{goto e
}
B= *_i32(a,uint32(l0)+24)
C=m.T0[h].(func(*base.Module,int32,int32)int32)(m,B,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=C
b:m.G0=d+16
return c
j:base.Wasm_trap_unreachable()
for{}
c:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9134002,501,8569608)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l0))
*_i32(a,uint32(d))=X
Fn17930(m,6,238,8432784,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c=0
goto b
i:S= *_i32(a,uint32(l0)+16)
if S!=0{goto t
}
T=Fn18497(m,l0,1,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
s=T
u:c=s
goto b
e:if b&49648==0{goto f
}
i= *_i32(a,uint32(l0)+20)
if i==0{goto f
}
j= *_i32(a,uint32(i)+112)
if j==0{goto f
}
E= *_i32(a,uint32(l0)+24)
F=m.T0[j].(func(*base.Module,int32,int32)int32)(m,E,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c=F
goto b
k:w= *_i32(a,uint32(l0)+24)
if w!=0{goto s
}
goto l
m:x= *_i32(a,uint32(l0)+24)
if x!=0{goto d
}
goto n
o:y= *_i32(a,uint32(l0)+24)
if y!=0{goto d
}
goto p
q:z= *_i32(a,uint32(l0)+20)
if z!=0{goto d
}
goto r
a:return 0
f:if b&1536==0{goto g
}
k= *_i32(a,uint32(l0)+20)
if k==0{goto g
}
l= *_i32(a,uint32(k)+48)
if l==0{goto g
}
H= *_i32(a,uint32(l0)+24)
I=m.T0[l].(func(*base.Module,int32,int32)int32)(m,H,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c=I
goto b
g:if b&12288==0{goto h
}
n= *_i32(a,uint32(l0)+20)
if n==0{goto h
}
o= *_i32(a,uint32(n)+48)
if o==0{goto h
}
K= *_i32(a,uint32(l0)+24)
L=m.T0[o].(func(*base.Module,int32,int32)int32)(m,K,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c=L
goto b
h:if b&6==0{goto c
}
e= *_i32(a,uint32(l0)+16)
if e==0{goto c
}
O= *_i32(a,uint32(e)+64)
if O==0{goto c
}
P= *_i32(a,uint32(l0)+20)
p=0
q= *_i32(a,uint32(e)+64)
if q==p{r=p
goto v
}
Q=m.T0[q].(func(*base.Module,int32,int32)int32)(m,P,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
r=Q
v:c=r
goto b
t:s=0
goto u
}
func Fn18632(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,p,c,q,h,d,e,i,f,j,r,k,l,n,o,s int32
var t,g int32
b=0
if l0==b{g=b
goto b
}
if l1==0{g=b
goto b
}
p= *_i32(a,uint32(l0)+16)
if p==0{goto a
}
c=Fn18631(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
h= *_i32(a,uint32(l1))
if h==0{goto a
}
d=h
e=l1+20
e:if c==0{goto c
}
if d==0{goto c
}
i= *_i32(a,uint32(c))
if i==0{goto c
}
f=c
j=i
f:r=Fn37990(m,d,j)
a=m.M
if r==0{goto g
}
k=f+20
l= *_i32(a,uint32(k))
if l!=0{f=k
j=l
goto f
}
c:n=0
h:if n!=0{goto i
}
return-2
b:return g
a:s=Fn18629(m,l0,l1)
a=m.M
t=m.ExcPending
if t==0{g=s
goto b
}
d:return 0
g:n=f
goto h
i:o= *_i32(a,uint32(e))
if o!=0{d=o
e=e+20
goto e
}
goto a
goto a
}
func Fn18633(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,I,J,K,L,c,f,N,q,O,r,P,Q,R,S,T int32
var g,U,s,V,t,W,X,Y,Z,aa,h,ab,u,ac,v,ad int32
var ae,af,ag,ah,i,ai,w,aj,x,ak,al,am,an,ao,d,j int32
var ap,y,aq,z,ar,as,at,au,av,e,b,A,k,l,B,n int32
var C,aw,D,E,F,G,ax,ay,o,H,az int32
p=0
I=m.G0
J=m.G4
if I-J<65536{goto k
}
K=m.G0
m.G0=K-32
if l0==0{o=p
goto d
}
if l1==0{o=p
goto d
}
L= *_i32(a,uint32(l0)+16)
if L==0{goto b
}
c= *_i32(a,uint32(l0))
if c&2048==0{goto e
}
f= *_i32(a,uint32(l0)+20)
if f==0{goto e
}
N= *_i32(a,uint32(f)+56)
if N==0{goto e
}
q= *_i32(a,uint32(f)+12)
if q==0{goto l
}
O= *_i32(a,uint32(q)+108)
r=O
m:P= *_i32(a,uint32(l0)+24)
Q= *_i32(a,uint32(l0)+20)
R= *_i32(a,uint32(Q)+56)
S=m.T0[R].(func(*base.Module,int32,int32)int32)(m,P,r)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b=S
c:A= *_i32(a,uint32(l1))
if A==0{goto b
}
k=A
l=l1+20
n:if b==0{goto f
}
if k==0{goto f
}
B= *_i32(a,uint32(b))
if B==0{goto f
}
n=b
C=B
o:aw=Fn37990(m,k,C)
a=m.M
if aw==0{goto p
}
D=n+20
E= *_i32(a,uint32(D))
if E!=0{n=D
C=E
goto o
}
f:F=0
q:if F!=0{goto r
}
H= -2
s:az=m.G0
m.G0=az+32
return H
k:base.Wasm_trap_unreachable()
for{}
d:H=o
goto s
b:ax=Fn18630(m,l0,l1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
o=ax
goto d
e:if c&49648==0{goto g
}
g= *_i32(a,uint32(l0)+20)
if g==0{goto g
}
U= *_i32(a,uint32(g)+116)
if U==0{goto g
}
s= *_i32(a,uint32(g)+12)
if s==0{goto t
}
V= *_i32(a,uint32(s)+108)
t=V
u:W= *_i32(a,uint32(l0)+24)
X= *_i32(a,uint32(l0)+20)
Y= *_i32(a,uint32(X)+116)
Z=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,W,t)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b=Z
goto c
l:r=0
goto m
a:return 0
g:if c&1536==0{goto h
}
h= *_i32(a,uint32(l0)+20)
if h==0{goto h
}
ab= *_i32(a,uint32(h)+52)
if ab==0{goto h
}
u= *_i32(a,uint32(h)+12)
if u==0{goto v
}
ac= *_i32(a,uint32(u)+108)
v=ac
w:ad= *_i32(a,uint32(l0)+24)
ae= *_i32(a,uint32(l0)+20)
af= *_i32(a,uint32(ae)+52)
ag=m.T0[af].(func(*base.Module,int32,int32)int32)(m,ad,v)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b=ag
goto c
t:t=0
goto u
h:if c&12288==0{goto i
}
i= *_i32(a,uint32(l0)+20)
if i==0{goto i
}
ai= *_i32(a,uint32(i)+52)
if ai==0{goto i
}
w= *_i32(a,uint32(i)+12)
if w==0{goto x
}
aj= *_i32(a,uint32(w)+108)
x=aj
y:ak= *_i32(a,uint32(l0)+24)
al= *_i32(a,uint32(l0)+20)
am= *_i32(a,uint32(al)+52)
an=m.T0[am].(func(*base.Module,int32,int32)int32)(m,ak,x)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
b=an
goto c
v:v=0
goto w
i:d=0
if c&6==d{e=d
goto j
}
j= *_i32(a,uint32(l0)+16)
if j==0{e=d
goto j
}
ap= *_i32(a,uint32(j)+68)
if ap==0{e=d
goto j
}
y= *_i32(a,uint32(j)+20)
if y==0{goto z
}
aq= *_i32(a,uint32(y)+108)
z=aq
A:ar= *_i32(a,uint32(l0)+20)
as= *_i32(a,uint32(l0)+16)
at= *_i32(a,uint32(as)+68)
au=m.T0[at].(func(*base.Module,int32,int32)int32)(m,ar,z)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
e=au
j:b=e
goto c
x:x=0
goto y
z:z=0
goto A
p:F=n
goto q
r:G= *_i32(a,uint32(l))
if G!=0{k=G
l=l+20
goto n
}
goto b
goto b
}
func Fn18635(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var Q,R,S,g,T,U,u,V,W,X,v,Y,Z,aa,ab,ac int32
var ad,ae,b,af,k,d,l,w,c,n,o,p,ag,x,y,ah int32
var ai,aj,z,A,ak,B,al,C,am,an,D,ao,ap,aq,E,F int32
var G,H,ar,I,as,J,q,f,at,au,K,av,aw,L,r,s int32
var ax,ay,az,aA,aB,aC,aD,aE,h,N,aF,aG,aH,i,O,aI int32
var t,aJ,aK,P,aL,j,aM int32
var e int64
_=aF
Q=m.G0
R=m.G4
if Q-R<65536{goto m
}
S=m.G0
m.G0=S-32
g= *_i32(a,uint32(l0))
if g==0{goto n
}
if l2&g==0{goto o
}
if g&2048!=0{goto p
}
q:if g&49648!=0{goto r
}
s:if g&1536!=0{goto t
}
u:if g&6!=0{goto v
}
w:if g&12288==0{goto g
}
ad= *_i32(a,uint32(l0)+24)
if ad==0{goto g
}
c:ae=m.G0
b=ae-192
m.G0=b
base.MemoryFill(m,b+88,int32(0),int32(104))
e=0
*_i64(a,uint32(b)+80)=e
*_i64(a,uint32(b)+72)=e
*_i64(a,uint32(b)+64)=e
*_i64(a,uint32(b)+56)=e
*_i64(a,uint32(b)+48)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
if l1== -1{goto x
}
k=l1
y: *_i32(a,uint32(b)+56)=k
*_i32(a,uint32(b)+64)=l3
*_i32(a,uint32(b)+60)=l2
*_i32(a,uint32(b)+52)=k
d=b+48
l=24237936
w=0
c=w
n=w
z:o= *_i32(a,uint32(c)+uint32(_consts[148]))
p= -1
ag=base.B2i32(o==p)
x= *_i32(a,uint32(c)+uint32(_consts[149]))
if ag==base.B2i32(x!=p){goto b
}
y= *_i32(a,uint32(c)+uint32(_consts[150]))
if y!= -1{goto A
}
B:if o==p{goto h
}
ai= *_i32(a,uint32(d)+4)
if ai==o{goto h
}
aj= *_i32(a,uint32(d)+8)
if aj!=x{goto b
}
h:z=l+n*40
A= *_i32(a,uint32(d)+16)
if A!=0{goto C
}
B= *_i32(a,uint32(d)+20)
if B!=0{goto D
}
G= *_i32(a,uint32(d)+28)
if G==0{goto E
}
H= *_i32(a,uint32(c)+uint32(_consts[151]))
if H!=0{goto F
}
G:I= *_i32(a,uint32(c)+uint32(_consts[152]))
if I==0{goto H
}
as=Fn18852(m,G,I)
a=m.M
if as==0{q=z
goto d
}
b:J=c+40
if 3440!=J{c=J
n=n+1
goto z
}
f=0
e:if f==0{goto I
}
*_i32(a,uint32(b)+112)=l5
*_i32(a,uint32(b)+108)=l4
*_i32(a,uint32(b)+96)=l3
*_i32(a,uint32(b)+88)=l0
aw= *_i32(a,uint32(f))
*_i32(a,uint32(b)+92)=aw
L= *_i32(a,uint32(f)+36)
*_i32(a,uint32(b)+120)=b
if L!=0{goto J
}
r=11527
K:s=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,1,f,b+88)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if s<=0{i=s
goto i
}
ay= *_i32(a,uint32(b)+92)
switch ay-1{case 0:goto L
case 1:goto M
default:N=s
}
N: *_i32(a,uint32(b)+108)=N
aF=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,2,f,b+88)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(b)+108)
i=aH
i:O= *_i32(a,uint32(b)+180)
if O==0{t=i
goto j
}
Fn18829(m,O,9131175,719)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
t=i
j:m.G0=b+192
j=t
f:aM=m.G0
m.G0=aM+32
return j
m:base.Wasm_trap_unreachable()
for{}
n:Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9134002,1052,8481422)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
u=0
Fn17930(m,6,149,u,u)
a=m.M
V=m.ExcPending
if V==0{j= -1
goto f
}
a:return 0
o:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9134002,1057,8481422)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
v=0
Fn17930(m,6,148,v,v)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
j= -1
goto f
g:Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17929(m,9134002,1066,8481422)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
P=0
Fn17930(m,6,147,P,P)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
j= -2
goto f
p:Z= *_i32(a,uint32(l0)+24)
if Z!=0{goto c
}
goto q
r:aa= *_i32(a,uint32(l0)+24)
if aa!=0{goto c
}
goto s
t:ab= *_i32(a,uint32(l0)+24)
if ab!=0{goto c
}
goto u
v:ac= *_i32(a,uint32(l0)+20)
if ac!=0{goto c
}
goto w
x:af= *_i32(a,uint32(l0)+60)
k=af
goto y
d:f=q
goto e
H:q=l+c
goto d
A:ah= *_i32(a,uint32(d)+12)
if ah&y==0{goto b
}
goto B
C:ak= *_i32(a,uint32(c)+uint32(_consts[153]))
if A!=ak{goto b
}
q=z
goto d
D:al= *_i32(a,uint32(c)+uint32(_consts[151]))
switch al{case 0,2:default:goto b
}
C= *_i32(a,uint32(c)+uint32(_consts[154]))
if C==0{goto k
}
am=Fn18852(m,B,C)
a=m.M
if am!=0{goto k
}
an= *_i32(a,uint32(d)+20)
E=0
F=an
O: *_i32(a,uint32(d)+24)=E
*_i32(a,uint32(d)+20)=F
f=l+c
goto e
k:D= *_i32(a,uint32(c)+uint32(_consts[155]))
if D==0{goto b
}
ao= *_i32(a,uint32(d)+24)
ap=Fn18852(m,ao,D)
a=m.M
if ap!=0{goto b
}
aq= *_i32(a,uint32(d)+24)
E=aq
F=0
goto O
E:f=0
goto e
F:ar= *_i32(a,uint32(d))
if ar!=H{goto b
}
goto G
I:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9131175,2750,8780864)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
K=0
Fn17930(m,6,147,K,K)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
t= -2
goto j
J:r=L
goto K
l:if h<=0{i=h
goto i
}
N=h
goto N
M:aC= *_i32(a,uint32(b)+120)
aD=Fn18632(m,l0,aC)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
h=aD
goto l
L:az= *_i32(a,uint32(b)+120)
aA=Fn18633(m,l0,az)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
h=aA
goto l
}
func Fn18636(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,f,d,g,h,i,b,j,k,l,n,o,p,q,r,c int32
_,_,_=h,k,n
if l0==0{goto d
}
h=Fn17932(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
b=Fn18637(m,l0,l1,l2,l3,l5,l4)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b== -2{goto e
}
n=Fn17935(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if b<=0{c=b
goto b
}
p= *_i32(a,uint32(l0))
if p==0{c=1
goto b
}
c:q=Fn18635(m,l0,l1,l2,l3,l4,l5)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
c=q
b:return c
d:Fn17928(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn17929(m,9134002,1078,8785695)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
d=0
Fn17930(m,6,147,d,d)
a=m.M
g=m.ExcPending
if g==0{return-2
}
a:return 0
e:k=Fn17933(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto c
goto c
}
func Fn23712(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var b6,e,b7,U,b8,h,b9,an,w,p,ao,ap,ca,cb,cc,aq int32
var aL,cd,ce,cf,aM,cg,K,D,ch,ci,cj,ck,cl,cm,aN,x int32
var cn,aO,ar,aP,aQ,aR,co,aS,k,aT,aU,aV,l,aW,aX,s int32
var aY,cp,cq,aZ,a0,a1,cr,as,cs,ct,cu,cv,cw,cx,a2,E int32
var a3,cy,L,cz,at,cA,cB,cC,a4,a5,au,q,a6,cD,cE,cF int32
var a7,cG,a8,a9,ba,cH,cI,V,cJ,cK,N,bb,n,o,b,d int32
var c,f,j,i,W,t,bc,cL,cM,cN,cO,cP,X,cQ,av,aw int32
var cR,cS,Y,bd,be,y,ax,bf,r,bg,cT,bh,bi,bj,cU,bk int32
var cV,ay,bl,bm,cW,az,bn,cX,bo,bp,bq,br,Z,cY,cZ,bs int32
var aa,c0,bt,bu,ab,ac,c1,bv,aA,c2,c3,c4,aB,bw,c5,u int32
var bx,by,v,F,bz,bA,c6,bB,c7,bC,c8,c9,bD,da,db,dc int32
var bE,dd,bF,de,bG,df,ad,dg,g,bH,dh,bI,di,aC,bJ,dj int32
var bK,dk,dl,dm,dn,bL,do,bM,O,dp,aD,dq,dr,bN,ds,dt int32
var P,ae,du,dv,dw,dx,dy,dz,dA,dB,dC,dD,dE,Q,dF,dG int32
var dH,bO,bP,dI,dJ,aE,aF,bQ,dK,aG,bR,dL,dM,dN,bS,dO int32
var bT,bU,bV,bW,dP,bX,dQ,R,S,z,A,dR,dS,G,dT,dU int32
var dV,dW,dX,bY,dY,bZ,b0,dZ,d0,d1,af,B,ag,C,T,ah int32
var ai,aj,d2,b1,H,I int32
var aH,b2,ak,aI,b3,b4,d3,d4,d5,d6,J,d7,d8,b5,d9,al int64
var aJ,ea,eb,aK,am int64
_,_,_=cn,dl,dL
b6=m.G0
e=b6-128
m.G0=e
b7=65535
*_u16(a,uint32(e)+10)=uint16(b7)
U= *_i32(a,uint32(l0))
b8= *_i32(a,uint32(U)+4)
h= *_i32(a,uint32(l0)+8)
b9=int32(*_u8(a,uint32(h)+16))
an=b8+b9*48
w=an+8
p= *_i32(a,uint32(an)+16)
ao= *_i32(a,uint32(l0)+4)
ap=int32(*_u16(a,uint32(an)+21))
if ap&2!=0{goto A
}
cb=int32(*_u8(a,uint32(p)+28))
if cb&128!=0{goto B
}
aq=e+16
aL=0
base.MemoryFill(m,aq,aL,int32(72))
cd=3
*_u16(a,uint32(e)+71)=uint16(cd)
*_i32(a,uint32(e)+64)=65539
ce=5
*_u8(a,uint32(e)+70)=uint8(ce)
*_u16(a,uint32(e)+14)=uint16(aL)
*_i32(a,uint32(e)+28)=p
cf=int32(*_u16(a,uint32(p)+38))
*_u16(a,uint32(e)+12)=uint16(cf)
aM=1
*_u16(a,uint32(e)+68)=uint16(aM)
*_i32(a,uint32(e)+24)=e+12
*_i32(a,uint32(e)+20)=e+10
if ap&aM!=0{K=aq
goto m
}
cg= *_i32(a,uint32(p)+8)
*_i32(a,uint32(e)+36)=cg
K=aq
m:D=0
ch= *_i32(a,uint32(l0)+12)
if ch!=0{n=D
goto c
}
ci=int32(*_u16(a,uint32(U)+40))
if ci&4128!=0{n=D
goto c
}
cj= *_i32(a,uint32(U))
ck= *_i32(a,uint32(cj))
cl=int32(*_u8(a,uint32(ck)+33))
if cl&128==0{n=D
goto c
}
if ap&147!=0{n=D
goto c
}
cm=int32(*_u8(a,uint32(w)+12))
if cm&16!=0{n=D
goto c
}
aN= *_i32(a,uint32(ao)+24)
x=int32(*_i16(a,uint32(p)+38))
if 11<=x{goto C
}
aS=0
D:k=base.I32_extend16_s(aS)
aT= *_i32(a,uint32(ao)+12)
if aT<=0{n=D
goto c
}
if k< -6{goto E
}
aU=44
F:aV=x+k
l=aN
G:aW=0
d3= *_i64(a,uint32(h)+8)
aX=l+32
d4= *_i64(a,uint32(aX))
if d3&d4!=0{N=aW
goto t
}
s=0
aY= *_i32(a,uint32(l)+20)
cp= *_i32(a,uint32(w)+16)
if aY!=cp{q=s
goto b
}
cq=int32(*_u8(a,uint32(l)+12))
if cq&130==0{q=s
goto b
}
aZ=int32(*_u8(a,uint32(w)+12))
if aZ&88==0{goto u
}
a0= *_i32(a,uint32(l))
a1= *_i32(a,uint32(a0)+4)
if a1&3==0{q=s
goto b
}
cr= *_i32(a,uint32(a0)+36)
if cr!=aY{q=s
goto b
}
if aZ&24==0{goto u
}
if a1&2!=0{q=s
goto b
}
u:d5= *_i64(a,uint32(l)+32)
if d5&0!=0{q=s
goto b
}
as= *_i32(a,uint32(l)+24)
if as<0{q=s
goto b
}
cs= *_i32(a,uint32(l))
ct= *_i32(a,uint32(w)+8)
cu= *_i32(a,uint32(ct)+4)
cv=int32(*_i8(a,uint32(cu+as*12)+5))
cw=Fn23754(m,cs,cv)
a=m.M
if cw==0{q=s
goto b
}
cx= *_i32(a,uint32(w)+8)
a2= *_i32(a,uint32(cx)+8)
if a2!=0{goto H
}
I:au=1
v:q=au
b:if q==0{N=aW
goto t
}
*_i32(a,uint32(h)+32)=0
a6=1
*_i32(a,uint32(h)+44)=a6
*_u16(a,uint32(h)+24)=uint16(a6)
cD= *_i32(a,uint32(h)+52)
*_i32(a,uint32(cD))=l
cE=int32(*_u8(a,uint32(p)+43))
if cE!=2{goto J
}
K:a7=aV-25
L:cG=43
*_u16(a,uint32(h)+22)=uint16(cG)
a8=base.I32_extend16_s(a7)
a9=0
if a9<a8{goto M
}
ba=a9
N: *_u16(a,uint32(h)+18)=uint16(ba)
if 43<=k{goto O
}
if k<12{V=aU
goto n
}
cI=int32(*_u8(a,uint32(24582411-k)))
V=cI+43
n: *_i32(a,uint32(h)+40)=16384
*_u16(a,uint32(h)+20)=uint16(V)
d6= *_i64(a,uint32(aX))
*_i64(a,uint32(h))=d6|l1
cJ=Fn23757(m,l0,h)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
N=cJ
t:if N!=0{n=N
goto c
}
bb=l+48
if uint32(bb)<uint32(aN+aT*48){l=bb
goto G
}
n=N
c:if n!=0{H=n
I=e
goto g
}
if K==0{H=n
I=e
goto g
}
o=l0
J=l1
b=h
d=e
c=K
f=w
j=p
i=U
W=1
t=ao
P:bc= *_i32(a,uint32(c)+36)
if bc==0{goto w
}
cL= *_i32(a,uint32(f)+16)
cM=int32(*_u8(a,uint32(f)+12))
cN=Fn23758(m,cL,cM,t,bc)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN!=0{goto w
}
af=o
am=J
B=0
ag=b
C=d
T=f
ah=j
ai=i
aj=t
o:d2=int32(*_u8(a,uint32(T)+13))
if d2&2!=0{H=B
I=C
goto g
}
if B!=0{H=B
I=C
goto g
}
b1= *_i32(a,uint32(c)+20)
if b1!=0{o=af
J=am
b=ag
d=C
c=b1
f=T
j=ah
i=ai
W=W+1
t=aj
goto P
}
H=B
I=C
g:m.G0=I+128
return H
A:ca= *_i32(a,uint32(w)+36)
K=ca
goto m
B:cc= *_i32(a,uint32(p)+8)
K=cc
goto m
C:aH=base.I64_extend_i32_s(x)
if 255<uint32(x){goto Q
}
ar=40
ak=aH
R:if 16<=uint64(ak){goto S
}
aR=ar
b4=ak
T:co=int32(*_u16(a,uint32(base.I32_wrap_i64(b4)&7<<1)+uint32(_consts[156])))
aS=aR+co-43
goto D
Q:cn=base.B2i32(4095<uint32(x))
if 4095<uint32(x){goto U
}
b2=int64(uint64(aH)>>4)
V:if 4095<uint32(x){goto W
}
aO=80
X:ar=aO
ak=b2
goto R
U:b2=int64(uint64(aH)>>8)
goto V
W:aO=120
goto X
S:aP=ar
aI=ak
Y:b3=int64(uint64(aI)>>1)
aQ=aP+10
if 31<uint64(aI){aP=aQ
aI=b3
goto Y
}
aR=aQ
b4=b3
goto T
E:aU=43
goto F
H:E=a2
Z:a3=int32(*_u16(a,uint32(E)+50))
if a3==0{goto p
}
cy= *_i32(a,uint32(E)+4)
L=0
aa:cz=int32(*_i16(a,uint32(L+cy)))
if cz==as{goto ab
}
a4=L+2
if a3<<1!=a4{L=a4
goto aa
}
p:a5= *_i32(a,uint32(E)+20)
if a5!=0{E=a5
goto Z
}
goto I
ab:at=0
if L==at{au=at
goto v
}
cA=int32(*_u8(a,uint32(E)+55))
if cA&128==0{goto p
}
cB= *_i32(a,uint32(E)+8)
cC=int32(*_i16(a,uint32(cB+L+2)))
if cC<=20{goto p
}
au=at
goto v
J:cF=int32(*_u8(a,uint32(p)+29))
if cF&64==0{a7=aV+28
goto L
}
goto K
M:ba=a8
goto N
O:if 74<uint32(k){V=k+base.B2i32(uint32(k)<93)
goto n
}
cH=int32(*_u8(a,uint32(k)+uint32(_consts[157])))
V=k+cH
goto n
a:return 0
w:cP=int32(*_u8(a,uint32(c)+56))
if cP&1!=0{goto ac
}
*_i64(a,uint32(b))=J
X=0
*_u8(a,uint32(b)+17)=uint8(X)
cQ= *_i32(a,uint32(c)+8)
av=int32(*_u16(a,uint32(cQ)))
*_i32(a,uint32(b)+36)=X
*_i32(a,uint32(b)+32)=c
*_u16(a,uint32(b)+22)=uint16(av)
*_i32(a,uint32(b)+44)=X
*_i64(a,uint32(b)+24)=0
*_u16(a,uint32(b)+18)=uint16(X)
aw=1
cR=int32(*_u8(a,uint32(c)+55))
if cR&4!=0{v=aw
goto e
}
cS= *_i32(a,uint32(o))
Y= *_i32(a,uint32(cS)+8)
if Y==0{v=aw
goto e
}
bd= *_i32(a,uint32(Y))
if bd<=0{v=aw
goto e
}
be= *_i32(a,uint32(f)+16)
y=bd
ax=0
ad:bf= *_i32(a,uint32(Y+8+ax<<4))
if bf==0{u=y
goto f
}
r=bf
ae:bg= *_i32(a,uint32(r)+4)
if bg&532480!=0{goto af
}
cU=int32(*_u8(a,uint32(r)))
bk=cU
ag:switch bk&255-168{case 0,2:goto ah
default:}
ai:bp= *_i32(a,uint32(c)+40)
if bp==0{u=y
goto f
}
bq=int32(*_u16(a,uint32(c)+50))
if bq==0{u=y
goto f
}
br=bq
Z=0
aj:cY= *_i32(a,uint32(c)+4)
cZ=int32(*_u16(a,uint32(cY+Z<<1)))
if cZ==65534{goto ak
}
aB=br
al:bw=Z+1
if uint32(bw)<uint32(aB&65535){br=aB
Z=bw
goto aj
}
c5= *_i32(a,uint32(Y))
u=c5
f:bx=1
by=ax+bx
if by<u{y=u
ax=by
goto ad
}
v=bx
e:F=base.I32_extend16_s(av)
bz=int32(*_u16(a,uint32(c)+55))
bA=3
if bz&bA==bA{goto am
}
if bz&32!=0{goto an
}
d7= *_i64(a,uint32(c)+64)
d8= *_i64(a,uint32(f)+24)
b5=d7&d8
*_i64(a,uint32(d))=b5
bE= *_i32(a,uint32(c)+36)
if bE!=0{goto ao
}
al=b5
ap: *_i32(a,uint32(b)+40)=512
if al!=int64(-9223372036854775807-1){goto aq
}
ar:df= *_i32(a,uint32(f)+16)
ad=0
dg=m.G0
g=dg-48
m.G0=g
bH= *_i32(a,uint32(i)+16)
if bH==ad{O=ad
goto q
}
dh=int32(*_u8(a,uint32(c)+56))
if dh&8!=0{goto x
}
bI=int32(*_u16(a,uint32(c)+52))
if bI==0{O=ad
goto q
}
di= *_i32(a,uint32(c)+4)
aC=di
bJ=bI
as:dj=int32(*_i16(a,uint32(aC)))
if 63<=dj{goto x
}
bK=bJ-1
if bK!=0{aC=aC+2
bJ=bK
goto as
}
O=ad
q:m.G0=g+48
if O==0{goto j
}
*_i64(a,uint32(d))=0
dp= *_i32(a,uint32(b)+40)
P=dp|O
k: *_i32(a,uint32(b)+40)=P
j:if v==0{Q=W
goto l
}
ae=0
du=int32(*_u8(a,uint32(j)+28))
if du&128!=0{Q=ae
goto l
}
dv= *_i32(a,uint32(c)+36)
if dv!=0{Q=ae
goto l
}
dw=int32(*_u8(a,uint32(f)+13))
if dw&2!=0{Q=ae
goto l
}
ea= *_i64(a,uint32(d))
if ea!=0{goto d
}
dx=int32(*_u8(a,uint32(c)+55))
if dx&4!=0{goto d
}
dy=int32(*_i16(a,uint32(c)+48))
dz=int32(*_i16(a,uint32(j)+40))
if dz<=dy{goto d
}
dA=int32(*_u8(a,uint32(i)+40))
if dA&4!=0{goto d
}
dB=int32(*(*uint8)(unsafe.Add(a,_consts[158])))
if dB==0{goto d
}
dC= *_i32(a,uint32(i))
dD= *_i32(a,uint32(dC))
dE=int32(*_u8(a,uint32(dD)+80))
if dE&32!=0{goto d
}
Q=ae
l: *_u8(a,uint32(b)+17)=uint8(Q)
dF=int32(*_i16(a,uint32(c)+48))
dG=int32(*_i16(a,uint32(j)+40))
dH=base.I32_div_s(dF*15,dG)
bO=av+dH+1
*_u16(a,uint32(b)+20)=uint16(bO)
eb= *_i64(a,uint32(d))
if eb!=0{goto at
}
au:Fn23759(m,t,b,F)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
dU=int32(*_u8(a,uint32(f)+12))
if dU&16==0{goto y
}
dV= *_i32(a,uint32(c)+40)
if dV==0{goto y
}
*_u16(a,uint32(b)+22)=uint16(F)
d:bZ=0
*_u8(a,uint32(o)+16)=uint8(bZ)
b0=Fn23760(m,o,f,c,bZ)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
d0=int32(*_u8(a,uint32(o)+16))
if d0!=1{af=o
am=J
B=b0
ag=b
C=d
T=f
ah=j
ai=i
aj=t
goto o
}
d1= *_i32(a,uint32(j)+28)
*_i32(a,uint32(j)+28)=d1|256
af=o
am=J
B=b0
ag=b
C=d
T=f
ah=j
ai=i
aj=t
goto o
ac:af=o
am=J
B=0
ag=b
C=d
T=f
ah=j
ai=i
aj=t
goto o
af:if bg&524288!=0{goto av
}
bh=int32(*_u8(a,uint32(r)))
if bh!=114{bk=bh
goto ag
}
bi=r+12
aw:bj= *_i32(a,uint32(bi))
if bj!=0{r=bj
goto ae
}
u=y
goto f
av:cT= *_i32(a,uint32(r)+20)
bi=cT+8
goto aw
ah:cV= *_i32(a,uint32(r)+28)
if cV!=be{goto ai
}
ay=0
bl=int32(*_i16(a,uint32(r)+32))
if bl<ay{v=ay
goto e
}
bm=int32(*_u16(a,uint32(c)+50))
if bm==0{u=y
goto f
}
cW= *_i32(a,uint32(c)+4)
az=cW
bn=bm
ax:cX=int32(*_u16(a,uint32(az)))
if bl&65535==cX{v=ay
goto e
}
bo=bn-1
if bo!=0{az=az+2
bn=bo
goto ax
}
u=y
goto f
ak:bs= *_i32(a,uint32(bp+8+Z<<4))
aa=r
ay:c0=int32(*_u8(a,uint32(aa)+5))
if c0&32==0{bu=aa
goto az
}
bt= *_i32(a,uint32(aa)+12)
if bt!=0{aa=bt
goto ay
}
bu=0
az:ab=0
if bs==ab{aA=ab
goto z
}
ac=bs
aA:c1=int32(*_u8(a,uint32(ac)+5))
if c1&32==0{aA=ac
goto z
}
bv= *_i32(a,uint32(ac)+12)
if bv!=0{ac=bv
goto aA
}
aA=0
z:c2=Fn23652(m,ab,bu,aA,be)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if c2==0{v=ab
goto e
}
c4=int32(*_u16(a,uint32(c)+50))
aB=c4
goto al
h:bY=Fn23757(m,o,b)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
*_u16(a,uint32(b)+22)=uint16(F)
if bY!=0{H=bY
I=d
goto g
}
goto d
r:dX=0
*_u16(a,uint32(b)+22)=uint16(dX)
goto h
am: *_i32(a,uint32(b)+40)=256
c6=F+16
*_u16(a,uint32(b)+20)=uint16(c6)
if v!=0{goto aB
}
bB=W
aC: *_u8(a,uint32(b)+17)=uint8(bB)
Fn23759(m,t,b,F)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
bC=int32(*_u16(a,uint32(f)+13))
if bC&4!=0{goto aD
}
dc=int32(*_u8(a,uint32(f)+15))
if dc&4!=0{goto r
}
goto h
aB:bB=0
goto aC
aD:if bC&64!=0{goto aE
}
aF:c9= *_i32(a,uint32(f)+44)
bD= *_i32(a,uint32(c9))
da=int32(*_u8(a,uint32(bD)+5))
if da&32!=0{goto h
}
db= *_i32(a,uint32(bD)+40)
*_i32(a,uint32(b)+36)=db
goto h
aE:c8= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+40)=c8|33554432
goto aF
an: *_i64(a,uint32(d))=0
P=576
goto k
ao:dd= *_i32(a,uint32(i))
bF=0
Fn23716(m,dd,c,bE,d,bF,bF)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
d9= *_i64(a,uint32(d))
al=d9
goto ap
s:if al!=0{goto j
}
aD=576
dq=int32(*_u8(a,uint32(j)+28))
if dq&128==0{P=aD
goto k
}
dr= *_i32(a,uint32(i)+16)
if dr!=0{P=aD
goto k
}
bN= *(*int32)(unsafe.Add(a,_consts[159]))
if bN==0{goto j
}
ds=m.T0[bN].(func(*base.Module,int32)int32)(m,700)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if ds==0{goto j
}
P=aD
goto k
aq:bG=int32(*_u16(a,uint32(c)+55))
if bG&2048==0{goto s
}
if al==0{goto s
}
if bG&1024!=0{goto s
}
goto ar
x:aJ=0
*_i64(a,uint32(g)+8)=aJ
*_i64(a,uint32(g)+16)=aJ
*_i32(a,uint32(g)+40)=df
*_i32(a,uint32(g)+36)=c
*_i64(a,uint32(g)+24)=aJ
*_i32(a,uint32(g)+12)=15676
*_i32(a,uint32(g)+16)=15626
*_i32(a,uint32(g)+32)=g+36
dk=0
*_u16(a,uint32(g)+44)=uint16(dk)
dl=Fn23505(m,g+8,bH)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn=int32(*_u8(a,uint32(g)+44))
if dn!=0{goto aG
}
bL=64
aH:do=int32(*_u8(a,uint32(g)+45))
if do!=0{goto aI
}
bM=bL
aJ:O=bM
goto q
aG:bL=67108864
goto aH
aI:bM=0
goto aJ
at:bP=F+16
dI= *_i32(a,uint32(i)+92)
if 0<dI{goto aK
}
R=bO
S=bP
aL:z=base.I32_extend16_s(R)
A=base.I32_extend16_s(S)
if A<=z{goto aM
}
if z+49<A{goto aN
}
if z+31<A{goto aO
}
dS=int32(*_u8(a,uint32(A-z)+uint32(_consts[160])))
G=S+dS
i: *_u16(a,uint32(b)+20)=uint16(G)
goto au
aK:dJ= *_i32(a,uint32(f)+16)
aE=12
aF=bP
bQ=0
aP:dK= *_i32(a,uint32(i)+104)
aG=dK+aE
bR= *_i32(a,uint32(aG-12))
aK=0
*_i64(a,uint32(d)+96)=aK
*_i64(a,uint32(d)+104)=aK
*_i64(a,uint32(d)+112)=aK
*_i32(a,uint32(d)+100)=15673
*_i32(a,uint32(d)+92)=dJ
*_i32(a,uint32(d)+88)=c
*_i32(a,uint32(d)+120)=d+88
if bR!=0{goto aQ
}
aR:bS=int32(*_i16(a,uint32(aG-4)))
if 0<bS{goto aS
}
bU=bS
aT:bV=bU+aF
bW=bQ+1
dP= *_i32(a,uint32(i)+92)
if bW<dP{aE=aE+48
aF=bV
bQ=bW
goto aP
}
bX=bV
aU:dQ=int32(*_u16(a,uint32(b)+20))
R=dQ
S=bX
goto aL
aQ:dL=Fn23462(m,d+96,bR)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
dN=int32(*_u16(a,uint32(d)+116))
if dN!=0{bX=aF
goto aU
}
goto aR
aS:dO=int32(*_u8(a,uint32(aG)))
if dO&130!=0{goto aV
}
bT= -1
aW:bU=bT
goto aT
aV:bT= -20
goto aW
aM:if A+49<z{G=R
goto i
}
if!(A+31<z){dR=int32(*_u8(a,uint32(z-A)+uint32(_consts[160])))
G=R+dR
goto i
}
G=R+1
goto i
aN:G=S
goto i
aO:G=S+1
goto i
y:dW=int32(*_u8(a,uint32(f)+15))
if dW&4==0{goto h
}
goto r
goto r
}
func Fn24775(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,bF,bG,bH,b,bI,D,bJ,aA,bK,aB,bL,bM,F,X,bN int32
var aC,Y,bO,bP,bQ,bR,Z,bS,bT,E,G,bU,aD,aa,bV,bW int32
var bX,d,u,bY,ab,H,bZ,q,n,b0,aE,b1,aF,ac,I,aG int32
var J,aH,aI,K,aJ,b2,ad,ae,b3,b4,b5,aK,b6,i,b7,b8 int32
var b9,ca,cb,cc,L,cd,aL,ce,cf,cg,ch,ci,N,aM,c,aN int32
var af,r,O,aO,aP,k,ag,aQ,ah,aR,cj,ai,ck,o,cl,cm int32
var l,j,cn,aj,P,co,ak,t,cp,aS,aT,aU,p,al,cq,aV int32
var cr,cs,ct,aW,aX,v,aY,aZ,a0,a1,cu,a2,cv,w,Q,R int32
var cw,cx,a3,cy,a4,cz,cA,S,cB,s,a5,cC,am,a6,cD,a7 int32
var f,cE,cF,cG,a8,cH,cI,cJ,cK,an,T,a9,U,ba,bb,V int32
var ao,bc,W,bd,be,bf,cL,bg,cM,cN,cO,cP,bh,x,bi,bj int32
var bk,bl,cQ,bm,cR,cS,bn,cT,cU,bo,cV,cW,cX,bp,y,bq int32
var br,bs,bt,cY,cZ,bu,c0,bv,c1,e,ap,aq,c2,c3,bw,ar int32
var as,c4,c5,c6,bx,by,bz,at,bA,au,av,aw,c7,c8,c9,bB int32
var da,bC,db,dc,dd,bD,ax,g,h,de,ay,az int32
var df,z,dg,dh,di,dj,dk,dl,dm,dn,do,dp,A,dq,dr,ds int64
var dt,du,dv,B,dw,dx,dy,bE,dz,dA,dB,dC,dD,dE,dF,dG int64
var dH,dI,dJ,dK,dL,dM,dN int64
C=0
bF=m.G0
bG=m.G4
if bF-bG<65536{goto y
}
bH=m.G0
b=bH-128
m.G0=b
if l0==0{ay=b
az=C
goto n
}
bI= *_i32(a,uint32(l0)+148)
if bI==0{ay=b
az=C
goto n
}
D=b+92
bJ=0
*_u16(a,uint32(D)+24)=uint16(bJ)
*_i64(a,uint32(D)+16)= -1
*_i64(a,uint32(D)+8)=8589934592
*_i32(a,uint32(D)+4)=b+116
*_i32(a,uint32(D))=b+108
if l2!=0{goto z
}
Fn24754(m,l1,b+92)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if l1==0{goto A
}
Z=Fn24524(m,l1,8559845)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if Z!=0{E=Z
G=C
goto g
}
bT= *_i32(a,uint32(b)+100)
if bT!=0{goto o
}
E=Z
G=C
g:if E==0{ax=b
goto p
}
d=E
u=G
q:bY= *_i32(a,uint32(b)+100)
if bY!=0{goto B
}
C:cA= *_i32(a,uint32(d)+8)
if cA!=0{goto D
}
E:e=b+92
ap= *_i32(a,uint32(d))
aq=d+16
if ap==aq{goto F
}
c2= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[c2].(func(*base.Module,int32))(m,ap)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
*_i32(a,uint32(d))=aq
bw=aq
G:ar= *_i32(a,uint32(d)+4)
as=d+24
if ar==as{goto H
}
c4= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[c4].(func(*base.Module,int32))(m,ar)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
*_i32(a,uint32(d)+4)=as
c6= *_i32(a,uint32(d))
bx=c6
by=as
I: *_i64(a,uint32(d)+8)=8589934592
bz=0
at=bx
J: *_i32(a,uint32(at))= -1
bA=bz+1
au= *_i32(a,uint32(d)+12)
if uint32(bA)<uint32(au){bz=bA
at=at+4
goto J
}
if au!=0{goto K
}
L:av= *_i32(a,uint32(e))
aw=b+108
if av!=aw{goto M
}
c9= *_i32(a,uint32(d)+12)
bB=c9<<2
if bB!=0{goto N
}
O:bC= *_i32(a,uint32(d)+12)
if bC!=0{goto P
}
Q:dd= *_i32(a,uint32(e)+8)
*_i32(a,uint32(d)+8)=dd
*_i32(a,uint32(e)+12)=2
*_i32(a,uint32(e)+4)=b+116
*_i32(a,uint32(e))=aw
bD=0
*_u16(a,uint32(e)+24)=uint16(bD)
*_i64(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+8)=bD
R:ax=b
p:g=ax
h=0
c:Fn24995(m,g+92)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
ay=g
az=h
n:m.G0=ay+128
return az
y:base.Wasm_trap_unreachable()
for{}
o:aD=3
aa=Fn24994(m)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if aa==0{g=b
h=aD
goto c
}
bW=Fn24522(m,l1,8559845,aa,16292)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW!=0{g=b
h=aD
goto c
}
d=aa
u=base.B2i32(l1==0)
goto q
A:bU= *_i32(a,uint32(b)+100)
if bU==0{ax=b
goto p
}
goto o
z:aA=Fn24332(m,l1,l2,b+92)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if aA!=0{goto S
}
if l1!=0{goto T
}
F=0
U:X=base.B2i32(l1==0)
if F!=0{E=F
G=X
goto g
}
bN= *_i32(a,uint32(b)+100)
if bN==0{E=F
G=X
goto g
}
aC=3
Y=Fn24994(m)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if Y==0{g=b
h=aC
goto c
}
bP=Fn25190(m,l2,8559845,Y,16292)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP==0{d=Y
u=X
goto q
}
g=b
h=aC
goto c
a:return 0
S:if aA==27{goto V
}
aB=4
W:g=b
h=aB
goto c
V:aB=3
goto W
T:bL=Fn25192(m,l2,8559845)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
F=bL
goto U
B:ab=l0+256
H=C
X:bZ= *_i32(a,uint32(b)+92)
q= *_i32(a,uint32(bZ+H<<2))
*_i32(a,uint32(b)+124)=q
if q!= -1{goto Y
}
*_i32(a,uint32(b)+120)= -1
Z:b6= *(*int32)(unsafe.Add(a,_consts[162]))
i=m.T0[b6].(func(*base.Module,int32,int32)int32)(m,1,72)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if i!=0{goto aa
}
ab:g=b
h=3
goto c
f:cw= *_i32(a,uint32(b)+96)
cx=int32(*_u8(a,uint32(cw+H)))
a3=Fn24777(m,l0,l1,Q,q,R&255,cx)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if a3!=0{g=b
h=a3
goto c
}
a4=H+1
cz= *_i32(a,uint32(b)+100)
if uint32(a4)<uint32(cz){H=a4
goto X
}
goto C
d:Q=w
R=0
goto f
r:cq=int32(*_u8(a,uint32(l1)+1075))
if cq&64==0{w=p
goto d
}
aV= *_i32(a,uint32(l1)+2064)
if aV!=0{goto ac
}
ct= *(*int32)(unsafe.Add(a,_consts[163]))
if ct<=0{w=p
goto d
}
ad:if al!=0{goto ae
}
aW=8724239
af:if al==0{goto ag
}
dy=int64(*_u32(a,uint32(l1)+4))
bE=dy
ah:aX=0
if p==aX{goto ai
}
v=p
aY=aX
aj:dz= *_i64(a,uint32(v)+32)
dA= *_i64(a,uint32(v)+24)
dB= *_i64(a,uint32(v)+16)
dC= *_i64(a,uint32(v)+8)
aZ=base.I32_wrap_i64(base.I64_popcnt(dz))+(base.I32_wrap_i64(base.I64_popcnt(dA))+(base.I32_wrap_i64(base.I64_popcnt(dB))+(aY+base.I32_wrap_i64(base.I64_popcnt(dC)))))
a0= *_i32(a,uint32(v))
if a0!=0{v=a0
aY=aZ
goto aj
}
a1=aZ
ak:cu= *_i32(a,uint32(p)+48)
*_i32(a,uint32(b- -64))=a1
a2=0
*_i32(a,uint32(b+68))=base.B2i32(cu!=a2)
*_i64(a,uint32(b)+56)=bE
*_i32(a,uint32(b)+52)=aW
*_i32(a,uint32(b)+48)=q
Fn24494(m,l1,9525310,b+48)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
Q=p
R=a2
goto f
al: *_i32(a,uint32(N)+48)=l2
aU=0
if u!=0{Q=N
R=aU
goto f
}
p=N
al=aU
goto r
s:aN= *_i32(a,uint32(l1)+4)
af=0
if c==af{ak=af
goto h
}
r=aN& -256
O=c
am:aO= *_i32(a,uint32(O)+40)
if r==aO{t=O
goto i
}
if uint32(aO)<=uint32(r){goto an
}
ao:ag=c
ah=0
k=ag
aQ=ah
ap:dg= *_i64(a,uint32(k)+8)
if dg!=0{goto j
}
dh= *_i64(a,uint32(k)+16)
if dh!=0{goto j
}
di= *_i64(a,uint32(k)+24)
if di!=0{goto j
}
dj= *_i64(a,uint32(k)+32)
if dj==0{goto aq
}
j:aR= *_i32(a,uint32(k))
if aR!=0{ag=aR
ah=k
k=ag
aQ=ah
goto ap
}
cj= *(*int32)(unsafe.Add(a,_consts[162]))
ai=m.T0[cj].(func(*base.Module,int32,int32)int32)(m,1,48)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if ai==0{ak=af
goto h
}
*_i32(a,uint32(ai)+40)=r
j=ai
ar:cn= *_i32(a,uint32(c)+40)
if uint32(cn)<=uint32(r){goto as
}
dq= *_i64(a,uint32(c)+40)
*_i64(a,uint32(j)+40)=dq
dr= *_i64(a,uint32(c)+32)
*_i64(a,uint32(j)+32)=dr
ds= *_i64(a,uint32(c)+24)
*_i64(a,uint32(j)+24)=ds
dt= *_i64(a,uint32(c)+16)
*_i64(a,uint32(j)+16)=dt
du= *_i64(a,uint32(c)+8)
*_i64(a,uint32(j)+8)=du
dv= *_i64(a,uint32(c))
*_i64(a,uint32(j))=dv
B=0
*_i64(a,uint32(c))=B
*_i64(a,uint32(c)+40)=B
*_i64(a,uint32(c)+8)=B
*_i64(a,uint32(c)+16)=B
*_i64(a,uint32(c)+24)=B
*_i64(a,uint32(c)+32)=B
*_i32(a,uint32(c))=j
t: *_i32(a,uint32(c)+40)=r
t=c
i:if t!=0{goto at
}
au:if t!=0{p=c
al=1
goto r
}
g=b
h=3
goto c
u:if aM==0{goto al
}
g=b
h=3
goto c
v:if u!=0{goto e
}
cd=int32(*_u8(a,uint32(l1)+1075))
if cd&64==0{goto e
}
aL= *_i32(a,uint32(l1)+2064)
if aL!=0{goto av
}
cg= *(*int32)(unsafe.Add(a,_consts[163]))
if cg<=0{goto e
}
aw: *_i32(a,uint32(b)+80)=q
Fn24494(m,l1,9093808,b+80)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
e:if l2==0{c=L
goto s
}
ci= *_i32(a,uint32(L)+48)
N=L
aM=ci
goto u
w:aJ= *_i32(a,uint32(d)+8)
if aJ==0{w=n
goto d
}
b2= *_i32(a,uint32(d))
ad=b2
ae=0
ax:b3= *_i32(a,uint32(ad))
if b3==q{goto ay
}
aK=ae+1
if aJ!=aK{ad=ad+4
ae=aK
goto ax
}
w=n
goto d
Y:n=Fn24535(m,ab,b+124,4)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if n==0{goto az
}
if l2!=0{goto aA
}
ac= *_i32(a,uint32(l1)+4)
I=0
if n==I{K=I
goto k
}
aG=ac& -256
J=n
aB:aH= *_i32(a,uint32(J)+40)
if aG!=aH{goto aC
}
df= *_i64(a,uint32(J+int32(uint32(ac)>>3)&24)+8)
K=base.I32_wrap_i64(int64(uint64(df)>>(uint(base.I64_extend_i32_u(ac))%64)))&1
k:if K!=0{goto w
}
c=n
goto s
az: *_i32(a,uint32(b)+120)=q
*_i32(a,uint32(b)+124)=q
aE=Fn24535(m,ab,b+124,4)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if aE!=0{L=aE
goto v
}
goto Z
aA:aF= *_i32(a,uint32(n)+48)
if aF!=l2{N=n
aM=aF
goto u
}
goto w
aC:if uint32(aG)<uint32(aH){K=I
goto k
}
aI= *_i32(a,uint32(J))
if aI!=0{J=aI
goto aB
}
K=I
goto k
ay:b4= *_i32(a,uint32(d)+4)
b5=int32(*_u8(a,uint32(b4+ae)))
Q=n
R=b5
goto f
aa:z=0
*_i64(a,uint32(i)+40)=z
*_i64(a,uint32(i)+32)=z
*_i64(a,uint32(i)+24)=z
*_i64(a,uint32(i)+16)=z
*_i64(a,uint32(i)+8)=z
*_i64(a,uint32(i))=z
b8=Fn24533(m,ab,b+120,4,i)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8!=0{L=i
goto v
}
Fn25170(m,i)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb= *(*int32)(unsafe.Add(a,_consts[161]))
m.T0[cb].(func(*base.Module,int32))(m,i)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto ab
av:ce= *_i32(a,uint32(aL)+4)
if ce<=0{goto e
}
cf= *(*int32)(unsafe.Add(a,_consts[163]))
if 0<cf{goto aw
}
goto e
h:t=ak
goto i
an:aP= *_i32(a,uint32(O))
if aP!=0{O=aP
goto am
}
goto ao
as:aj=c
aD:P= *_i32(a,uint32(aj))
if P==0{goto aE
}
co= *_i32(a,uint32(P)+40)
if uint32(co)<=uint32(r){aj=P
goto aD
}
*_i32(a,uint32(j))=P
aE: *_i32(a,uint32(aj))=j
ak=j
goto h
aq:if c==k{goto aF
}
cm= *_i32(a,uint32(k))
*_i32(a,uint32(aQ))=cm
l=k
aG:A=0
*_i64(a,uint32(l)+40)=A
*_i64(a,uint32(l)+32)=A
*_i64(a,uint32(l)+24)=A
*_i64(a,uint32(l)+16)=A
*_i64(a,uint32(l)+8)=A
*_i64(a,uint32(l))=A
*_i32(a,uint32(l)+40)=r
if c!=l{j=l
goto ar
}
t=c
goto i
aF:o= *_i32(a,uint32(c))
if o==0{goto t
}
cl= *_i32(a,uint32(o)+40)
if uint32(r)<uint32(cl){goto t
}
dk= *_i64(a,uint32(o)+40)
*_i64(a,uint32(c)+40)=dk
dl= *_i64(a,uint32(o)+32)
*_i64(a,uint32(c)+32)=dl
dm= *_i64(a,uint32(o)+24)
*_i64(a,uint32(c)+24)=dm
dn= *_i64(a,uint32(o)+16)
*_i64(a,uint32(c)+16)=dn
do= *_i64(a,uint32(o)+8)
*_i64(a,uint32(c)+8)=do
dp= *_i64(a,uint32(o))
*_i64(a,uint32(c))=dp
l=o
goto aG
at:cp= *_i32(a,uint32(t)+40)
aS=aN-cp
aT=t+int32(uint32(aS)>>3)&536870904
dw= *_i64(a,uint32(aT)+8)
*_i64(a,uint32(aT)+8)=dw|int64(1)<<(uint(base.I64_extend_i32_u(aS))%64)
goto au
ac:cr= *_i32(a,uint32(aV)+4)
if cr<=0{w=p
goto d
}
cs= *(*int32)(unsafe.Add(a,_consts[163]))
if 0<cs{goto ad
}
w=p
goto d
ae:aW=8669293
goto af
ag:dx= *_i64(a,uint32(l2))
bE=dx
goto ah
ai:a1=0
goto ak
D:S=0
aH:cB= *_i32(a,uint32(d))
s= *_i32(a,uint32(cB+S<<2))
a5= *_i32(a,uint32(b)+100)
if a5!=0{goto aI
}
aJ: *_i32(a,uint32(b)+124)=s
if s== -1{goto b
}
f=Fn24535(m,l0+256,b+124,4)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if f==0{goto b
}
if l2!=0{goto aK
}
an= *_i32(a,uint32(l1)+4)
T=0
if f==T{V=T
goto l
}
a9=an& -256
U=f
aL:ba= *_i32(a,uint32(U)+40)
if a9!=ba{goto aM
}
dD= *_i64(a,uint32(U+int32(uint32(an)>>3)&24)+8)
V=base.I32_wrap_i64(int64(uint64(dD)>>(uint(base.I64_extend_i32_u(an))%64)))&1
l:if V!=0{goto aN
}
cL=int32(*_u8(a,uint32(l1)+1075))
if cL&64==0{goto b
}
bg= *_i32(a,uint32(l1)+2064)
if bg!=0{goto aO
}
cO= *(*int32)(unsafe.Add(a,_consts[163]))
if cO<=0{goto b
}
aP: *_i32(a,uint32(b)+16)=s
Fn24494(m,l1,9052279,b+16)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
b:bv=S+1
c1= *_i32(a,uint32(d)+8)
if uint32(bv)<uint32(c1){S=bv
goto aH
}
goto E
aI:cC= *_i32(a,uint32(b)+92)
am=cC
a6=a5
aQ:cD= *_i32(a,uint32(am))
if s==cD{goto b
}
a7=a6-1
if a7!=0{am=am+4
a6=a7
goto aQ
}
goto aJ
x:bh=0
if f==bh{goto aR
}
x=f
bi=bh
aS:dF= *_i64(a,uint32(x)+32)
dG= *_i64(a,uint32(x)+24)
dH= *_i64(a,uint32(x)+16)
dI= *_i64(a,uint32(x)+8)
bj=base.I32_wrap_i64(base.I64_popcnt(dF))+(base.I32_wrap_i64(base.I64_popcnt(dG))+(base.I32_wrap_i64(base.I64_popcnt(dH))+(bi+base.I32_wrap_i64(base.I64_popcnt(dI)))))
bk= *_i32(a,uint32(x))
if bk!=0{x=bk
bi=bj
goto aS
}
bl=bj
aT:cQ= *_i32(a,uint32(f)+48)
if cQ!=0{goto aU
}
bm=0
aV:if bl!=bm{goto aW
}
bu=Fn24778(m,l0,l1,s,8926693)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if bu!=0{g=b
h=bu
goto c
}
goto b
aX: *_i32(a,uint32(f)+48)=0
goto x
aK:cF= *_i32(a,uint32(f)+48)
if cF==l2{goto aX
}
if u!=0{goto b
}
cG=int32(*_u8(a,uint32(l1)+1075))
if cG&64==0{goto b
}
a8= *_i32(a,uint32(l1)+2064)
if a8!=0{goto aY
}
cJ= *(*int32)(unsafe.Add(a,_consts[163]))
if cJ<=0{goto b
}
aZ: *_i32(a,uint32(b)+32)=s
Fn24494(m,l1,9052340,b+32)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto b
aY:cH= *_i32(a,uint32(a8)+4)
if cH<=0{goto b
}
cI= *(*int32)(unsafe.Add(a,_consts[163]))
if 0<cI{goto aZ
}
goto b
aM:if uint32(a9)<uint32(ba){V=T
goto l
}
bb= *_i32(a,uint32(U))
if bb!=0{U=bb
goto aL
}
V=T
goto l
aN:ao= *_i32(a,uint32(l1)+4)
if f==0{goto m
}
bc=ao& -256
W=f
a0:bd= *_i32(a,uint32(W)+40)
if bc!=bd{goto a1
}
bf=W+int32(uint32(ao)>>3)&24
dE= *_i64(a,uint32(bf)+8)
*_i64(a,uint32(bf)+8)=dE&base.I64_rotl(int64(-2),base.I64_extend_i32_u(ao))
m:goto x
a1:if uint32(bc)<uint32(bd){goto m
}
be= *_i32(a,uint32(W))
if be!=0{W=be
goto a0
}
goto m
aO:cM= *_i32(a,uint32(bg)+4)
if cM<=0{goto b
}
cN= *(*int32)(unsafe.Add(a,_consts[163]))
if 0<cN{goto aP
}
goto b
aR:bl=0
goto aT
aU:bm= -1
goto aV
aW:cR= *_i32(a,uint32(d)+4)
cS=int32(*_u8(a,uint32(cR+S)))
bn=Fn24777(m,l0,l1,f,s,cS,0)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if bn!=0{g=b
h=bn
goto c
}
if u!=0{goto b
}
cU=int32(*_u8(a,uint32(l1)+1075))
if cU&64==0{goto b
}
bo= *_i32(a,uint32(l1)+2064)
if bo!=0{goto a2
}
cX= *(*int32)(unsafe.Add(a,_consts[163]))
if cX<=0{goto b
}
a3:bp=0
if f==bp{goto a4
}
y=f
bq=bp
a5:dJ= *_i64(a,uint32(y)+32)
dK= *_i64(a,uint32(y)+24)
dL= *_i64(a,uint32(y)+16)
dM= *_i64(a,uint32(y)+8)
br=base.I32_wrap_i64(base.I64_popcnt(dJ))+(base.I32_wrap_i64(base.I64_popcnt(dK))+(base.I32_wrap_i64(base.I64_popcnt(dL))+(bq+base.I32_wrap_i64(base.I64_popcnt(dM)))))
bs= *_i32(a,uint32(y))
if bs!=0{y=bs
bq=br
goto a5
}
bt=br
a6:cY= *_i32(a,uint32(f)+48)
*_i32(a,uint32(b)+4)=bt
*_i32(a,uint32(b))=s
*_i32(a,uint32(b)+8)=base.B2i32(cY!=0)
Fn24494(m,l1,9525252,b)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
goto b
a2:cV= *_i32(a,uint32(bo)+4)
if cV<=0{goto b
}
cW= *(*int32)(unsafe.Add(a,_consts[163]))
if 0<cW{goto a3
}
goto b
a4:bt=0
goto a6
F:bw=ap
goto G
H:bx=bw
by=ar
goto I
K:base.MemoryFill(m,by,int32(0),au)
goto L
M: *_i32(a,uint32(d))=av
c7= *_i32(a,uint32(e)+4)
*_i32(a,uint32(d)+4)=c7
dN= *_i64(a,uint32(e)+8)
*_i64(a,uint32(d)+8)=dN
*_i32(a,uint32(e))=aw
c8=0
*_u16(a,uint32(e)+24)=uint16(c8)
*_i64(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+4)=b+116
*_i64(a,uint32(e)+8)=8589934592
goto R
N:da= *_i32(a,uint32(d))
base.MemoryCopy(m,da,av,bB)
goto O
P:db= *_i32(a,uint32(d)+4)
dc= *_i32(a,uint32(e)+4)
base.MemoryCopy(m,db,dc,bC)
goto Q
}
func Fn26788(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var br,d,bs,g,h,dA,j,o,dB,y,z,A,B,dC,bt,bu int32
var bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,dD,bJ int32
var bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,dE,bU,p,C,dF,dG int32
var dH,bV,K,dI,bW,bX,bY,bZ,b0,b1,L,dJ,dK,b2,N,O int32
var P,Q,R,S,T,U,V,dL,dM,b3,b4,b5,dN,b6,b7,W int32
var b8,b9,ca,q,r,b,c,e,dO,dP,dQ,dR,dS,dT,f,dU int32
var X,cb,i,cc,dV,dW,cd,ce,cf,Y,D,k,cg,ch,ci,cj int32
var E,Z,aa,ab,ac,ad,ck,F,t,dX,cl,dY,cm,cn,ae,co int32
var cp,cq,cr,cs,u,ct,af,ag,ah,ai,aj,ak,al,l,dZ,cu int32
var d0,cv,d1,cw,d2,d3,cx,cy,d4,cz,cA,am,cB,an,cC,cD int32
var cE,cF,cG,cH,ao,ap,aq,ar,G,as,cI,v,w,d5,d6,d7 int32
var cJ,cK,d8,cL,cM,at,cN,cO,cP,cQ,cR,cS,au,av,aw,ax int32
var ay,az,s,d9,cT,ea,aA,eb,cU,ec,cV,cW,aB,cX,cY,ed int32
var ee,aC,aD,n,cZ,c0,c1,c2,aE,aF,aG,aH,aI,aJ,aK,aL int32
var aM,aN,aO,ef,c3,eg,c4,c5,aP,c6,aQ,c7,eh,c8,c9,da int32
var db,H,aR,aS,aT,aU,aV,aW,aX,aY,aZ,x,ei,dc,ej,ek int32
var dd,el,em,de,df,en,dg,dh,a0,di,dj,a1,dk,a2,dl,a3 int32
var dm,dn,do,a4,a5,a6,a7,a8,a9,ba,bb,bc,I,eo,ep,eq int32
var dp,dq,er,dr,ds,bd,dt,be,du,bf,bg,bh,bi,bj,bk,bl int32
var bm,bn,J,es,et,bo,eu,dv,ev,dw,dx,bp,dy,dz,bq int32
br=m.G0
d=(br-32768)& -32
m.G0=d
bs=int32(*_u8(a,uint32(l4)+156))
g= *_i32(a,uint32(l4)+52)
*_i32(a,uint32(l4)+52)=128
h= *_i32(a,uint32(l4)+48)
*_i32(a,uint32(l4)+48)=d
dA= *_i32(a,uint32(l4)+144)
if dA!=0{goto i
}
j=d
j:o=128
dB= *_i32(a,uint32(l4))
switch dB{case 0:goto k
case 1:goto l
default:}
a:p=l4+44
C=l4+148
dF= *_i32(a,uint32(l4)+64)
if dF!=0{goto d
}
dG=int32(*_u8(a,uint32(l4)+155))
if dG!=3{goto d
}
dH= *_i32(a,uint32(l4)+148)
bV= *_i32(a,uint32(l4)+96)
K= *_i32(a,uint32(l4)+92)
dI= *_i32(a,uint32(l4)+140)
bW=int32(*_u8(a,uint32(l4)+154))
switch bW{case 0:bX=bW
goto e
case 1:goto m
default:}
d:q= *_i32(a,uint32(l4)+128)
r= *_i32(a,uint32(l4)+132)
b= *_i32(a,uint32(l4)+92)
c= *_i32(a,uint32(l4)+96)
e=int32(*_u8(a,uint32(bs)+uint32(_consts[164])))
dO=int32(*_u8(a,uint32(C)+7))
if dO==2{goto n
}
dT= *_i32(a,uint32(C))
f=dT
o:dU= *_i32(a,uint32(l4)+144)
if dU!=0{goto p
}
cY= -1
ed= *_i32(a,uint32(p)+16)
ee= *_i32(a,uint32(p)+12)
aC=ed+ee
aD=int32(int64(cY<<(uint(22-aC)%32))+int64(cY<<(uint(21-aC)%32)))
n=14-aC
if q|r==0{goto q
}
eh=base.B2i32(q!=1)
if q!=1{goto f
}
if r!=1{goto f
}
c8=0
if c8<c{goto r
}
c9=c8
s:da=0
if da<b{goto t
}
db=da
u:H=1
aR=l2
aS=0
aT=d
aU=f
aV=h
v:if aS==c9{goto b
}
aW=aT
aX=aR
aY=db
aZ=aV
x=aU
w:if aY!=0{goto x
}
aR=aR+l3
aS=aS+1
aT=aT+256
aU=aU+e<<(uint(H)%32)
aV=g<<(uint(H)%32)+aV
goto v
i:j=int32(uint32(d)>>1)
goto j
l:bI=l4+8
dD= *_i32(a,uint32(l4)+140)
bJ= *_i32(a,uint32(l4)+112)
bK= *_i32(a,uint32(l4)+116)
bL= *_i32(a,uint32(l4)+120)
bM= *_i32(a,uint32(l4)+124)
bN= *_i32(a,uint32(l4)+104)
bO= *_i32(a,uint32(l4)+100)
bP= *_i32(a,uint32(l4)+92)
bQ= *_i32(a,uint32(l4)+96)
bR= *_i32(a,uint32(l4)+128)
bS= *_i32(a,uint32(l4)+132)
bT=l4+44
dE= *_i32(a,uint32(l4)+144)
if dE!=0{goto y
}
Fn26224(m,bI,bJ,bK,bL,bM,j,bN,bO,bP,bQ,o,bR,bS,bT)
a=m.M
z:goto a
k:y=l4+84
z=l4+44
A= *_i32(a,uint32(l4)+96)
B= *_i32(a,uint32(l4)+92)
dC= *_i32(a,uint32(l4)+144)
if dC!=0{goto A
}
bB= *_i32(a,uint32(l5)+12)
bC= *_i32(a,uint32(l5)+8)
bD= *_i32(a,uint32(l5)+4)
bE= *_i32(a,uint32(l5))
bF=1024
if base.B2i32(bE==bF)&base.B2i32(bD==bF)==0{goto B
}
bG=6
bH=16
Fn26153(m,l0,l1,j,o,B,A,y,bC>>(uint(bG)%32),bH,bB>>(uint(bG)%32),bH,0,z)
a=m.M
goto a
A:bt= *_i32(a,uint32(l5)+12)
bu= *_i32(a,uint32(l5)+8)
bv= *_i32(a,uint32(l5)+4)
bw= *_i32(a,uint32(l4)+140)
bx= *_i32(a,uint32(l5))
by=1024
if base.B2i32(bx==by)&base.B2i32(bv==by)!=0{bz=6
bA=16
Fn26154(m,l0,l1,j,o,B,A,y,bu>>(uint(bz)%32),bA,bt>>(uint(bz)%32),bA,0,z,bw)
a=m.M
goto a
}
Fn26154(m,l0,l1,j,o,B,A,y,bu,bx,bt,bv,1,z,bw)
a=m.M
goto a
B:Fn26153(m,l0,l1,j,o,B,A,y,bC,bE,bB,bD,1,z)
a=m.M
goto a
y:bU=1
Fn26223(m,bI,bJ<<(uint(bU)%32),bK,bL,bM,j<<(uint(bU)%32),bN,bO,bP,bQ,o,bR,bS,dD,bT)
a=m.M
goto z
e:bY=0
if bY<bV{goto C
}
bZ=bY
D:b0=0
if b0<K{goto E
}
b1=b0
F:L=1
dJ= *_i32(a,uint32(p)+12)
dK= *_i32(a,uint32(p)+16)
b2=dI-(dJ+dK)+6
N=h
O=d
P=dH
Q=0
G:if Q!=bZ{goto H
}
goto d
m:bX=1
goto e
C:bZ=bV
goto D
E:b1=K
goto F
H:R=P
S=N
T=O
U=b1
I:if U==0{N=N+g<<(uint(L)%32)
O=O+256
P=P+K
Q=Q+1
goto G
}
V=64
dL=int32(*_u16(a,uint32(S)))
dM=int32(*_u16(a,uint32(T)))
b3=dL-dM
b4=b3>>31
b5=(b3^b4-b4+L<<(uint(b2)%32)>>(uint(L)%32))>>(uint(b2)%32)
dN=base.I32_div_s(b5,int32(16))
b6=dN+38
if uint32(V)<=uint32(b6){goto J
}
b7=b6
K:if-623<=b5{goto L
}
W=0
M:if bX!=0{goto N
}
b8=W
O: *_u8(a,uint32(R))=uint8(b8)
b9=1
ca=2
R=R+b9
S=S+ca
T=T+ca
U=U-b9
goto I
J:b7=V
goto K
L:W=b7
goto M
N:b8=V-W
goto O
n:dP= *_i32(a,uint32(bs<<4)+uint32(_consts[165]))
dQ=int32(*_i8(a,uint32(C)+5))
dR=int32(*_i8(a,uint32(C)+4))
dS= *_i32(a,uint32(dP+dQ<<6+dR<<2))
f=dS+24798208
goto o
g:m.G0=br
return
p:X= *_i32(a,uint32(l4)+140)
if X==10{goto P
}
cb=255
Q:if X==12{goto R
}
i=cb
S:cc= -1
dV= *_i32(a,uint32(p)+16)
dW= *_i32(a,uint32(p)+12)
cd=dV+dW
ce=X-cd
cf=14
Y=int32(int64(cc<<(uint(ce+13)%32))+int64(cc<<(uint(ce+cf)%32)))
D=l2<<1
k=cf-cd
if q|r==0{goto T
}
if q!=1{goto h
}
if r!=1{goto h
}
cp=0
if cp<c{goto U
}
cq=cp
V:cr=0
if cr<b{goto W
}
cs=cr
X:u=1
ct=e<<(uint(u)%32)
af=D
ag=f+e
ah=d
ai=f
aj=h
ak=0
Y:if ak==cq{goto c
}
al=cs
l=0
Z:if al!=0{goto aa
}
af=af+l3<<(uint(u)%32)
ag=ct+ag
ah=ah+256
ai=ct+ai
aj=aj+g<<(uint(u)%32)
ak=ak+1
goto Y
P:cb=1023
goto Q
R:i=4095
goto S
c:goto g
T:cg=0
if cg<c{goto ab
}
ch=cg
ac:ci=0
if ci<b{goto ad
}
cj=ci
ae:E=1
Z=0
aa=D
ab=d
ac=f
ad=h
af:if ch==Z{goto c
}
ck=0
F=ck
t=ck
ag:if F==cj{goto ah
}
dX=int32(*_u16(a,uint32(t+ab)))
cl=int32(*_u8(a,uint32(F+ac)))
dY=int32(*_u16(a,uint32(t+ad)))
cm=(Y+E<<(uint(k)%32)>>(uint(E)%32)+(dX*(64-cl)+dY*cl)>>6)>>(uint(k)%32)
cn=0
if cn<cm{goto ai
}
ae=cn
aj:if ae<i{goto ak
}
co=i
al: *_u16(a,uint32(aa+t))=uint16(co)
F=F+1
t=t+2
goto ag
ab:ch=c
goto ac
ad:cj=b
goto ae
ah:Z=Z+1
aa=aa+l3<<(uint(E)%32)
ab=ab+256
ac=ac+e
ad=g<<(uint(E)%32)+ad
goto af
ai:ae=cm
goto aj
ak:co=ae
goto al
h:an=1
cC=Y+an<<(uint(k)%32)>>(uint(an)%32)
cD=0
if base.B2i32(r==cD)&base.B2i32(q==an)==cD{goto am
}
cO=0
if cO<c{goto an
}
cP=cO
ao:cQ=0
if cQ<b{goto ap
}
cR=cQ
aq:cS=1
au=D
av=0
aw=d
ax=f
ay=h
ar:if cP==av{goto c
}
az=cR
s=0
as:if az!=0{goto at
}
au=au+l3<<(uint(cS)%32)
av=av+1
aw=aw+256
ax=ax+e
ay=g<<(uint(cS)%32)+ay
goto ar
U:cq=c
goto V
W:cs=b
goto X
aa:dZ=int32(*_u16(a,uint32(l+ah)))
cu=l+ai
d0=int32(*_u8(a,uint32(cu)))
cv=l+ag
d1=int32(*_u8(a,uint32(cv)))
cw=1
d2=int32(*_u8(a,uint32(cu+cw)))
d3=int32(*_u8(a,uint32(cv+cw)))
cx=2
cy=int32(uint32(d0+d1+d2+d3+cx)>>(uint(cx)%32))
d4=int32(*_u16(a,uint32(l+aj)))
cz=(Y+u<<(uint(k)%32)>>(uint(u)%32)+(dZ*(64-cy)+cy*d4)>>6)>>(uint(k)%32)
cA=0
if cA<cz{goto au
}
am=cA
av:if am<i{goto aw
}
cB=i
ax: *_u16(a,uint32(af+l))=uint16(cB)
al=al-1
l=l+2
goto Z
au:am=cz
goto av
aw:cB=am
goto ax
am:cE=0
if cE<c{goto ay
}
cF=cE
az:cG=0
if cG<b{goto aA
}
cH=cG
aB:ao=1
ap=0
aq=D
ar=d
G=f
as=h
aC:if ap==cF{goto c
}
cI=0
v=cI
w=cI
aD:if w!=cH{goto aE
}
ap=ap+1
aq=aq+l3<<(uint(ao)%32)
ar=ar+256
G=G+e<<(uint(ao)%32)
as=g<<(uint(ao)%32)+as
goto aC
ay:cF=c
goto az
aA:cH=b
goto aB
aE:d5=int32(*_u16(a,uint32(v+ar)))
d6=int32(*_u8(a,uint32(w+G)))
d7=int32(*_u8(a,uint32(G+e+w)))
cJ=1
cK=int32(uint32(d6+d7+cJ)>>(uint(cJ)%32))
d8=int32(*_u16(a,uint32(v+as)))
cL=(cC+(d5*(64-cK)+cK*d8)>>6)>>(uint(k)%32)
cM=0
if cM<cL{goto aF
}
at=cM
aG:if at<i{goto aH
}
cN=i
aI: *_u16(a,uint32(aq+v))=uint16(cN)
v=v+2
w=w+1
goto aD
aF:at=cL
goto aG
aH:cN=at
goto aI
an:cP=c
goto ao
ap:cR=b
goto aq
at:d9=int32(*_u16(a,uint32(s+aw)))
cT=s+ax
ea=int32(*_u8(a,uint32(cT)))
aA=1
eb=int32(*_u8(a,uint32(cT+aA)))
cU=int32(uint32(ea+eb+aA)>>(uint(aA)%32))
ec=int32(*_u16(a,uint32(s+ay)))
cV=(cC+(d9*(64-cU)+cU*ec)>>6)>>(uint(k)%32)
cW=0
if cW<cV{goto aJ
}
aB=cW
aK:if aB<i{goto aL
}
cX=i
aM: *_u16(a,uint32(au+s))=uint16(cX)
az=az-1
s=s+2
goto as
aJ:aB=cV
goto aK
aL:cX=aB
goto aM
b:goto g
q:cZ=0
if cZ<c{goto aN
}
c0=cZ
aO:c1=0
if c1<b{goto aP
}
c2=c1
aQ:aE=1
aF=l2
aG=0
aH=d
aI=f
aJ=h
aR:if aG==c0{goto b
}
aK=aJ
aL=aH
aM=aF
aN=aI
aO=c2
aS:if aO!=0{goto aT
}
aF=aF+l3
aG=aG+1
aH=aH+256
aI=aI+e
aJ=g<<(uint(aE)%32)+aJ
goto aR
aN:c0=c
goto aO
aP:c2=b
goto aQ
aT:ef=int32(*_u16(a,uint32(aL)))
c3=int32(*_u8(a,uint32(aN)))
eg=int32(*_u16(a,uint32(aK)))
c4=(aE<<(uint(n)%32)>>(uint(aE)%32)+aD+(ef*(64-c3)+eg*c3)>>6)>>(uint(n)%32)
c5=0
if c5<c4{goto aU
}
aP=c5
aV:if 255<=aP{goto aW
}
c6=aP
aX: *_u8(a,uint32(aM))=uint8(c6)
aQ=1
c7=2
aK=aK+c7
aL=aL+c7
aM=aM+aQ
aN=aN+aQ
aO=aO-aQ
goto aS
aU:aP=c4
goto aV
aW:c6=255
goto aX
f:dk=0
if dk<c{goto aY
}
a2=dk
aZ:dl=0
if dl<b{goto a0
}
a3=dl
a1:dm=1
dn=dm<<(uint(n)%32)>>(uint(dm)%32)+aD
if r|eh!=0{goto a2
}
bf=l2
bg=0
bh=d
bi=f
bj=h
a3:if bg==a2{goto b
}
bk=bh
bl=bf
bm=a3
bn=bj
J=bi
a4:if bm!=0{goto a5
}
bf=bf+l3
bg=bg+1
bh=bh+256
bi=bi+e
bj=g<<1+bj
goto a3
r:c9=c
goto s
t:db=b
goto u
x:ei=int32(*_u16(a,uint32(aW)))
dc=1
ej=int32(*_u8(a,uint32(x+dc)))
ek=int32(*_u8(a,uint32(x)))
dd=x+e
el=int32(*_u8(a,uint32(dd)))
em=int32(*_u8(a,uint32(dd+dc)))
de=2
df=int32(uint32(ej+(ek+el)+em+de)>>(uint(de)%32))
en=int32(*_u16(a,uint32(aZ)))
dg=(H<<(uint(n)%32)>>(uint(H)%32)+aD+(ei*(64-df)+df*en)>>6)>>(uint(n)%32)
dh=0
if dh<dg{goto a6
}
a0=dh
a7:if 255<=a0{goto a8
}
di=a0
a9: *_u8(a,uint32(aX))=uint8(di)
dj=1
a1=2
aW=aW+a1
aX=aX+dj
aY=aY-dj
aZ=aZ+a1
x=x+a1
goto w
a6:a0=dg
goto a7
a8:di=255
goto a9
aY:a2=c
goto aZ
a0:a3=b
goto a1
a2:do=1
a4=l2
a5=0
a6=d
a7=f
a8=h
ba:if a5==a2{goto b
}
a9=a6
ba=a4
bb=a3
bc=a8
I=a7
bb:if bb==0{a4=a4+l3
a5=a5+1
a6=a6+256
a7=a7+e<<(uint(do)%32)
a8=g<<(uint(do)%32)+a8
goto ba
}
eo=int32(*_u16(a,uint32(a9)))
ep=int32(*_u8(a,uint32(I)))
eq=int32(*_u8(a,uint32(I+e)))
dp=1
dq=int32(uint32(ep+eq+dp)>>(uint(dp)%32))
er=int32(*_u16(a,uint32(bc)))
dr=(dn+(eo*(64-dq)+dq*er)>>6)>>(uint(n)%32)
ds=0
if ds<dr{goto bc
}
bd=ds
bd:if 255<=bd{goto be
}
dt=bd
bf: *_u8(a,uint32(ba))=uint8(dt)
be=1
du=2
a9=a9+du
ba=ba+be
bb=bb-be
bc=bc+du
I=I+be
goto bb
bc:bd=dr
goto bd
be:dt=255
goto bf
a5:es=int32(*_u16(a,uint32(bk)))
et=int32(*_u8(a,uint32(J)))
bo=1
eu=int32(*_u8(a,uint32(J+bo)))
dv=int32(uint32(et+eu+bo)>>(uint(bo)%32))
ev=int32(*_u16(a,uint32(bn)))
dw=(dn+(es*(64-dv)+dv*ev)>>6)>>(uint(n)%32)
dx=0
if dx<dw{goto bg
}
bp=dx
bh:if 255<=bp{goto bi
}
dy=bp
bj: *_u8(a,uint32(bl))=uint8(dy)
dz=1
bq=2
bk=bk+bq
bl=bl+dz
bm=bm-dz
bn=bn+bq
J=J+bq
goto a4
bg:bp=dw
goto bh
bi:dy=255
goto bj
}
func Fn27376(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,cl,b,q,X,Y,Z,aO,i,j,k,l,d,c,w,A int32
var u,x,aP,aQ,aR,cm,aa,cn,G,ab,co,aS,H,ac,ad,aT int32
var I,cp,aU,aV,aW,cq,ae,af,cr,cs,aX,aY,ct,cu,cv,aZ int32
var J,a0,ag,a1,a2,a3,ah,ai,a4,a5,a6,aj,cw,cx,cy,v int32
var a7,a8,K,a9,ba,bb,L,bc,bd,cz,cA,be,bf,cB,cC,bg int32
var cD,ak,al,cE,cF,bh,bi,bj,cG,bk,bl,cH,am,an,ao,ap int32
var bm,aq,ar,N,as,at,bn,O,P,au,cI,y,av,cJ,cK,bo int32
var bp,bq,br,bs,bt,bu,bv,bw,bx,by,cL,bz,bA,bB,g,Q int32
var bC,o,B,bD,cM,bE,cN,cO,bF,bG,bH,f,aw,bI,r,R int32
var bJ,cP,bK,cQ,C,cR,cS,ax,ay,s,bL,D,az,aA,cT,bM int32
var bN,bO,e,cU,aB,cV,cW,cX,cY,S,aC,cZ,c0,bP,bQ,c1 int32
var bR,c2,aD,aE,aF,c3,c4,c5,c6,c7,c8,c9,da,db,dc,T int32
var dd,de,bS,bT,df,dg,bU,aG,bV,bW,n,p,dh,di,dj,dk int32
var dl,dm,dn,do,dp,dq,bX,aH,aI,dr,U,aJ,ds,bY,bZ,E int32
var V,b0,aK,b1,b2,aL,dt,du,dv,dw,b3,b4,aM,b5,b6,dx int32
var aN,dy,dz,dA,dB,dC,dD,dE,h int32
var b7,b8,b9,dF,ca,F,dG,dH,cb,cc,dI,dJ,cd,dK,dL,z int64
var ce,cf,cg,ch,W,ci,dM,cj,dN,ck,dO int64
t=0
cl=m.G0
b=cl-48
m.G0=b
q=l0+2824
X=t
Y=t
Z=t
aO= -1
i=t
j=t
k=t
l=t
s:switch aO-1{case 0:f=X
aw=Y
bI=Z
r=i
R=k
goto h
case 1:g=X
Q=Y
bC=Z
o=j
B=l
goto i
default:}
d= *_i32(a,uint32(l0)+2824)
c= *_i32(a,uint32(d)+228)
w= *_i32(a,uint32(l1))
*_i64(a,uint32(b)+16)=0
A=8
u= *_i32(a,uint32(w))
if uint32(u-5)<4294967292{h=A
goto a
}
x= *_i32(a,uint32(w)+4)
if uint32(x-9)<4294967288{h=A
goto a
}
*_i32(a,uint32(d)+uint32(_consts[166]))=x
*_i32(a,uint32(d)+uint32(_consts[167]))=u
*_i32(a,uint32(c)+uint32(_consts[168]))=x
*_i32(a,uint32(c)+uint32(_consts[169]))=u
aP= *_i32(a,uint32(c)+uint32(_consts[170]))
if aP==0{goto e
}
aQ= *_i32(a,uint32(c)+uint32(_consts[171]))
if aQ==0{goto e
}
if base.B2i32(x==aP)&base.B2i32(aQ==u)!=0{goto e
}
aR=1
*_i32(a,uint32(d)+uint32(_consts[172]))=x*u-aR
cm= *_i32(a,uint32(l0)+2968)
*_i32(a,uint32(l0)+2968)=cm|aR
*_i32(a,uint32(b)+24)=i
*_i32(a,uint32(b)+28)=k
*_i32(a,uint32(b)+32)=j
*_i32(a,uint32(b)+36)=l
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+44)=q
aa=0
cn= *_i32(a,uint32(d)+uint32(_consts[172]))
if cn!=0{goto t
}
*_i32(a,uint32(d)+uint32(_consts[173]))=0
aV=aa
u: *_u8(a,uint32(d)+uint32(_consts[174]))=uint8(aV)
*_i32(a,uint32(b)+28)=k
*_i32(a,uint32(b)+24)=i
*_i32(a,uint32(b)+32)=j
*_i32(a,uint32(b)+36)=l
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+44)=q
aW=0
cq= *_i32(a,uint32(c)+uint32(_consts[175]))
if cq==aW{goto j
}
ae=13540
af=aW
v:cr= *_i32(a,uint32(c)+uint32(_consts[176]))
if cr<=af{goto j
}
cs= *_i32(a,uint32(c)+uint32(_consts[175]))
aX=cs+ae
aY= *_i32(a,uint32(aX))
if aY!=0{goto w
}
x:ae=ae+13568
af=af+1
goto v
y:m.G0=b+48
return h
a:goto y
z:h=du
goto a
c:dw=int32(m.ExcTag)
dO=int64(m.ExcVals[0])
m.ExcPending=0
if dw==0{goto A
}
m.ExcPending=1
B:return 0
C: *_i32(a,uint32(b)+28)=k
*_i32(a,uint32(b)+24)=i
*_i32(a,uint32(b)+32)=j
*_i32(a,uint32(b)+36)=l
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+44)=q
du=Fn27256(m,l0)
a=m.M
dv=m.ExcPending
if dv!=0{goto c
}
goto z
k:n= *_i32(a,uint32(aG))
*_i32(a,uint32(b)+24)=i
*_i32(a,uint32(b)+28)=k
*_i32(a,uint32(b)+32)=bV
*_i32(a,uint32(b)+36)=bW
*_i32(a,uint32(b)+40)=bU
*_i32(a,uint32(b)+44)=aG
p= *_i32(a,uint32(n)+228)
dh= *_i32(a,uint32(p)+uint32(_consts[177]))
if uint32(dh-1)<2{goto b
}
di= *_i32(a,uint32(n)+uint32(_consts[178]))
if di!=0{goto b
}
dj=int32(*_u8(a,uint32(p)+uint32(_consts[179])))
if dj!=0{goto b
}
dk=int32(*_u8(a,uint32(p)+uint32(_consts[180])))
if dk!=0{goto b
}
dl=int32(*_u8(a,uint32(p)+uint32(_consts[181])))
if dl!=0{goto b
}
dm=int32(*_u8(a,uint32(p)+uint32(_consts[182])))
if dm!=0{goto b
}
dn=int32(*_u8(a,uint32(p)+uint32(_consts[183])))
if dn!=0{goto b
}
do= *_i32(a,uint32(p)+uint32(_consts[184]))
if do!=2{goto b
}
dp= *_i32(a,uint32(p)+uint32(_consts[185]))
if dp<2{goto b
}
dq=int32(*_u8(a,uint32(p)+uint32(_consts[186])))
if dq==0{goto b
}
l:h=0
goto a
D:dg= *_i32(a,uint32(d)+240)
if dg==0{goto C
}
bU=c
aG=q
bV=j
bW=l
goto k
E: *_i32(a,uint32(o)+208)=1
*_i32(a,uint32(b)+24)=i
*_i32(a,uint32(b)+28)=k
*_i32(a,uint32(b)+32)=o
*_i32(a,uint32(b)+36)=B
*_i32(a,uint32(b)+40)=g
*_i32(a,uint32(b)+44)=Q
dN= *_i64(a,uint32(b)+16)
Fn29679(m,g,dN)
a=m.M
c9=m.ExcPending
if c9!=0{goto c
}
da= *_i32(a,uint32(B))
*_i32(a,uint32(da)+208)=0
*_i32(a,uint32(b)+24)=i
*_i32(a,uint32(b)+28)=k
*_i32(a,uint32(b)+32)=o
*_i32(a,uint32(b)+36)=B
*_i32(a,uint32(b)+40)=g
*_i32(a,uint32(b)+44)=Q
db= *_i32(a,uint32(g)+uint32(_consts[187]))
dc= *_i32(a,uint32(g)+uint32(_consts[169]))
if uint32(db)<=uint32(dc){goto f
}
T= *_i32(a,uint32(g))
dd= *_i32(a,uint32(T)+uint32(_consts[178]))
if dd!=0{goto F
}
de= *_i32(a,uint32(g)+uint32(_consts[188]))
bS=de>>1
bT= *_i32(a,uint32(g)+uint32(_consts[189]))
df=base.I32_div_s(bT,int32(3))
if base.B2i32(df<=bS)&base.B2i32(bS<=bT)!=0{goto f
}
*_i64(a,uint32(g)+uint32(_consts[190]))=0
ck= *_i64(a,uint32(T)+uint32(_consts[191]))
*_i64(a,uint32(T)+uint32(_consts[192]))=ck
*_i64(a,uint32(T)+uint32(_consts[193]))=ck
f:bU=g
aG=Q
bV=o
bW=B
goto k
h:if bI!=0{goto G
}
*_i32(a,uint32(r)+208)=1
*_i32(a,uint32(b)+24)=r
*_i32(a,uint32(b)+28)=R
*_i32(a,uint32(b)+32)=j
*_i32(a,uint32(b)+36)=l
*_i32(a,uint32(b)+40)=f
*_i32(a,uint32(b)+44)=aw
C=0
*_i32(a,uint32(f)+uint32(_consts[194]))=C
*_i64(a,uint32(f)+uint32(_consts[195]))=4629137466983448576
*_i32(a,uint32(f)+uint32(_consts[196]))=C
*_i64(a,uint32(f)+uint32(_consts[197]))=1
*_i32(a,uint32(f)+uint32(_consts[198]))=C
cR= *_i32(a,uint32(f)+uint32(_consts[199]))
cS= *_i32(a,uint32(f)+uint32(_consts[200]))
ax=cR*cS
ay=C
s=C
H:bL= *_i32(a,uint32(f)+uint32(_consts[169]))
if s<bL{goto I
}
if bL==3{goto J
}
K:c6= *_i32(a,uint32(R))
*_i32(a,uint32(c6)+208)=0
*_i32(a,uint32(b)+24)=r
*_i32(a,uint32(b)+28)=R
*_i32(a,uint32(b)+32)=j
*_i32(a,uint32(b)+36)=l
*_i32(a,uint32(b)+40)=f
*_i32(a,uint32(b)+44)=aw
c7=Fn27256(m,l0)
a=m.M
c8=m.ExcPending
if c8!=0{goto c
}
h=c7
goto a
L:cO= *_i32(a,uint32(d)+uint32(_consts[166]))
*_i32(a,uint32(d)+uint32(_consts[172]))=cO*bm-1
bF= *_i32(a,uint32(c)+uint32(_consts[201]))
bG=bF+212
bH=b+12
if bH==0{goto M
}
*_i32(a,uint32(bG)+4)=1
*_i32(a,uint32(bG))=bH
f=c
aw=q
bI=0
r=bF
R=c+243788
goto h
i:if bC==0{goto E
}
bD=0
*_i32(a,uint32(o)+208)=bD
cM= *_i32(a,uint32(o)+4)
if cM!=0{goto N
}
bE=bD
O: *_i32(a,uint32(l0))=bE
cN= *_i32(a,uint32(o))
h=cN
goto a
m:ag= *_i32(a,uint32(c)+uint32(_consts[202]))
a1=a0-1
if ag<a1{goto P
}
a2=a1
Q:a3=0
if a3<=ag{goto R
}
ah=a3
S: *_i32(a,uint32(c)+uint32(_consts[203]))=ah
*_i32(a,uint32(c)+uint32(_consts[202]))=ah
ai= *_i32(a,uint32(c)+uint32(_consts[204]))
a4=aZ-1
if ai<a4{goto T
}
a5=a4
U:a6=0
if a6<=ai{goto V
}
aj=a6
W: *_i32(a,uint32(c)+uint32(_consts[204]))=aj
*_i32(a,uint32(c)+uint32(_consts[205]))=aj
if uint32(J)<=1{goto X
}
Y:cx= *_i32(a,uint32(c)+uint32(_consts[206]))
if 0<cx{h=A
goto a
}
cy= *_i32(a,uint32(d)+uint32(_consts[166]))
v=cy*J
a7=0
if a7<v{goto Z
}
a8=a7
aa:K=w+136
a9=a8+1
ab:ba=a9-1
if ba==0{goto ac
}
be= *_i32(a,uint32(K-128))
if 63<be{goto n
}
bf= *_i32(a,uint32(K))
if bf<0{goto n
}
if bf<=be{K=K+4
a9=ba
goto ab
}
n:b8=4294967297
*_i64(a,uint32(c)+uint32(_consts[169]))=b8
*_i64(a,uint32(d)+uint32(_consts[166]))=b8
*_i32(a,uint32(d)+uint32(_consts[178]))=0
h=A
goto a
e:aZ=x
J=u
a0=u
goto m
t:G=aa
ab=aa
ad:co= *_i32(a,uint32(d)+uint32(_consts[167]))
if uint32(co)<=uint32(G){aV=1
goto u
}
aS=0
H=aS
ac=d+49924+ab<<2
ad=aS
ae:aT= *_i32(a,uint32(d)+uint32(_consts[166]))
if!(uint32(aT)<=uint32(ad)){I= -1
cp= *_i32(a,uint32(d)+uint32(_consts[167]))
*_i32(a,uint32(ac))=int32(int64(I<<(uint(H+aT)%32))^int64(I))|int32(int64(I<<(uint(cp-G)%32))^int64(I))<<8
aU=1
H=H-aU
ac=ac+4
ad=ad+aU
goto ae
}
G=G+1
ab=ab-H
goto ad
af:ct= *_i32(a,uint32(d)+uint32(_consts[167]))
cu= *_i32(a,uint32(c)+uint32(_consts[168]))
cv= *_i32(a,uint32(c)+uint32(_consts[169]))
aZ=cu
J=ct
a0=cv
goto m
j:goto af
w:Fn26114(m,aY)
a=m.M
*_i32(a,uint32(aX))=0
goto x
P:a2=ag
goto Q
R:ah=a2
goto S
T:a5=ai
goto U
V:aj=a5
goto W
X:cw= *_i32(a,uint32(d)+uint32(_consts[166]))
if uint32(cw)<2{goto D
}
goto Y
Z:a8=v
goto aa
ag: *_i32(a,uint32(b)+28)=k
*_i32(a,uint32(b)+24)=i
*_i32(a,uint32(b)+32)=j
*_i32(a,uint32(b)+36)=l
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+44)=q
cB= *_i32(a,uint32(c)+uint32(_consts[175]))
if cB!=0{goto ah
}
ai:bg=0
cD= *_i32(a,uint32(c)+uint32(_consts[175]))
if cD==bg{goto o
}
ak=13540
al=bg
aj:cE= *_i32(a,uint32(c)+uint32(_consts[176]))
if cE<=al{goto o
}
cF= *_i32(a,uint32(c)+uint32(_consts[175]))
bh=cF+ak
bi= *_i32(a,uint32(bh))
if bi!=0{goto ak
}
al:ak=ak+13568
al=al+1
goto aj
ac:bb=w+280
L=bb
bc=J+1
am:bd=bc-1
if bd==0{goto ag
}
cz= *_i32(a,uint32(L))
cA= *_i32(a,uint32(L-16))
if cA<=cz{L=L+4
bc=bd
goto am
}
b7=4294967297
*_i64(a,uint32(c)+uint32(_consts[169]))=b7
*_i64(a,uint32(d)+uint32(_consts[166]))=b7
*_i32(a,uint32(d)+uint32(_consts[178]))=0
h=A
goto a
g:if ap==0{goto an
}
*_i32(a,uint32(d)+uint32(_consts[178]))=1
bm= *_i32(a,uint32(d)+uint32(_consts[167]))
aq=0
ar=aq
N=aq
as=aq
ao:if N!=bm{goto ap
}
ca= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+uint32(_consts[207]))=ca
*_i64(a,uint32(l0)+1840)=ca
cL= *_i32(a,uint32(d)+240)
if cL==0{goto L
}
*_i32(a,uint32(b)+28)=k
*_i32(a,uint32(b)+24)=i
*_i32(a,uint32(b)+32)=j
*_i32(a,uint32(b)+36)=l
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+44)=q
F= *_i64(a,uint32(c)+uint32(_consts[207]))
dG= *_i64(a,uint32(c)+uint32(_consts[208]))
dH=base.I64_div_s(F*dG,int64(1000))
*_i64(a,uint32(d)+uint32(_consts[209]))=dH
cb= *_i64(a,uint32(c)+uint32(_consts[210]))
cc= *_i64(a,uint32(c)+uint32(_consts[211]))
if cc==0{goto aq
}
dJ=base.I64_div_s(F*cc,int64(1000))
cd=dJ
ar: *_i64(a,uint32(d)+uint32(_consts[191]))=cd
if cb==0{goto as
}
dL=base.I64_div_s(F*cb,int64(1000))
z=dL
at: *_i64(a,uint32(d)+uint32(_consts[212]))=z
ce= *_i64(a,uint32(d)+uint32(_consts[192]))
if ce<z{goto au
}
cf=z
av: *_i64(a,uint32(d)+uint32(_consts[192]))=cf
cg= *_i64(a,uint32(d)+uint32(_consts[193]))
if cg<z{goto aw
}
ch=z
ax: *_i64(a,uint32(d)+uint32(_consts[193]))=ch
bz= *_i32(a,uint32(c)+uint32(_consts[201]))
bA=bz+212
bB=b+12
if bB==0{goto ay
}
*_i32(a,uint32(bA)+4)=2
*_i32(a,uint32(bA))=bB
g=c
Q=q
bC=0
o=bz
B=c+243788
goto i
ah:cC= *_i32(a,uint32(c)+uint32(_consts[176]))
if v<=cC{ap=1
goto g
}
goto ai
az:bj= *_i32(a,uint32(c)+uint32(_consts[175]))
if bj!=0{goto aA
}
aB:bk=0
*_i32(a,uint32(c)+uint32(_consts[176]))=bk
bl=13568
if v!=0{goto aC
}
aD:am=v*bl
an=Fn26112(m,am)
a=m.M
if an==0{goto p
}
if am!=0{goto aE
}
aF:ao=an
aG: *_i32(a,uint32(c)+uint32(_consts[175]))=ao
if ao==0{ap=bk
goto g
}
*_i32(a,uint32(c)+uint32(_consts[176]))=v
ap=1
goto g
o:goto az
ak:Fn26114(m,bi)
a=m.M
*_i32(a,uint32(bh))=0
goto al
aA:cG= *_i32(a,uint32(bj-4))
Fn38023(m,cG)
a=m.M
goto aB
p:ao=0
goto aG
aC:cH=base.I32_div_u_s(int32(2147418101),v)
if uint32(cH)<uint32(bl){goto p
}
goto aD
aE:base.MemoryFill(m,an,int32(0),am)
goto aF
an:h=2
goto a
ap:at= *_i32(a,uint32(d)+uint32(_consts[166]))
bn=N<<2
O=w
P=at
au=at*ar
aH:if P==0{ar=ar+13568
N=N+1
as=as+4
goto ao
}
cI= *_i32(a,uint32(c)+uint32(_consts[175]))
y=cI+au
av=O+at*as
cJ= *_i32(a,uint32(av+8))
*_i32(a,uint32(y)+uint32(_consts[213]))=cJ
cK= *_i32(a,uint32(av+136))
*_i32(a,uint32(y)+uint32(_consts[214]))=cK
bo=1
bp= *_i32(a,uint32(bn+(w+264)))
if bp<=bo{goto aI
}
bq=bp
aJ: *_i32(a,uint32(y)+uint32(_consts[215]))=bq
br=1
bs= *_i32(a,uint32(bb+bn))
if bs<=br{goto aK
}
bt=bs
aL: *_i32(a,uint32(y)+uint32(_consts[216]))=bt
bu= *_i32(a,uint32(av+296))
bv=1
bw= *_i32(a,uint32(O+424))
if bw<=bv{goto aM
}
bx=bw
aN: *_i32(a,uint32(y)+uint32(_consts[217]))=bx
if 2147483<bu{goto aO
}
by=bu*1000
aP:b9=base.I64_extend_i32_s(by)
*_i64(a,uint32(y)+uint32(_consts[218]))=b9
if P==1{goto aQ
}
aR:O=O+4
P=P-1
au=au+13568
goto aH
aI:bq=bo
goto aJ
aK:bt=br
goto aL
aM:bx=bv
goto aN
aO:by=2147483647
goto aP
aQ:dF= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=dF+b9
goto aR
aq:dI=base.I64_div_s(F,int64(8))
cd=dI
goto ar
as:dK=base.I64_div_s(F,int64(8))
z=dK
goto at
au:cf=ce
goto av
aw:ch=cg
goto ax
ay:base.Wasm_trap_unreachable()
for{}
N:bE=o+8
goto O
M:base.Wasm_trap_unreachable()
for{}
G:bJ=0
*_i32(a,uint32(r)+208)=bJ
cP= *_i32(a,uint32(r)+4)
if cP!=0{goto aS
}
bK=bJ
aT: *_i32(a,uint32(l0))=bK
cQ= *_i32(a,uint32(r))
h=cQ
goto a
aS:bK=r+8
goto aT
I:D=0
az=9376
aU:aA= *_i32(a,uint32(f)+uint32(_consts[168]))
if aA<=D{goto aV
}
bN= *_i32(a,uint32(f)+uint32(_consts[175]))
bO=13568
e=bN+aA*s*bO+D*bO
W=0
*_i64(a,uint32(e)+uint32(_consts[219]))=W
cU= *_i32(a,uint32(f)+uint32(_consts[220]))
*_i32(a,uint32(e)+540)=cU
*_i64(a,uint32(e)+uint32(_consts[221]))=W
*_i64(a,uint32(e)+uint32(_consts[222]))=W
aB=0
*_i32(a,uint32(e)+544)=aB
*_i32(a,uint32(e)+uint32(_consts[223]))=aB
*_i64(a,uint32(e)+548)=W
cV= *_i32(a,uint32(e)+uint32(_consts[213]))
cW= *_i32(a,uint32(cV<<2)+uint32(_consts[224]))
*_i32(a,uint32(e)+580)=cW
cX= *_i32(a,uint32(e)+uint32(_consts[214]))
cY= *_i32(a,uint32(cX<<2)+uint32(_consts[224]))
*_i32(a,uint32(e)+648)=0
*_i32(a,uint32(e)+584)=cY
S=aB
aW:if S==32{goto aX
}
*_i64(a,uint32(bN+(az+aA*ay)+S))=4607182418800017408
S=S+8
goto aW
aV:cT=3
*_u8(a,uint32(s+(f+590244)))=uint8(cT)
bM=0
*_u8(a,uint32(s+(f+590276)))=uint8(bM)
*_u8(a,uint32(s+(f+590280)))=uint8(bM)
*_i32(a,uint32(f+590248+s<<2))=8
ay=ay+13568
s=s+1
goto H
aX:aC= *_i32(a,uint32(e)+580)
*_i32(a,uint32(e)+uint32(_consts[225]))=aC
*_i32(a,uint32(e)+uint32(_consts[226]))=aC
*_i32(a,uint32(e)+uint32(_consts[227]))=aC
ci= *_i64(a,uint32(e)+uint32(_consts[218]))
*_i64(a,uint32(e)+uint32(_consts[228]))=ci
dM= *_i64(a,uint32(f)+uint32(_consts[208]))
cj=base.I64_div_s(ci*dM,int64(1000))
*_i64(a,uint32(e)+uint32(_consts[229]))=cj
*_i64(a,uint32(e)+uint32(_consts[230]))=cj
if D!=0{goto d
}
cZ= *_i32(a,uint32(f)+uint32(_consts[169]))
if cZ<=1{goto d
}
c0=int32(*_u8(a,uint32(f)+uint32(_consts[231])))
if c0!=3{goto d
}
bP=0
*_i32(a,uint32(e)+uint32(_consts[232]))=bP
*_i64(a,uint32(e)+uint32(_consts[233]))=0
*_i32(a,uint32(e)+uint32(_consts[234]))=bP
bQ= *_i32(a,uint32(e)+uint32(_consts[235]))
if bQ!=0{goto aY
}
aZ:bR=1
if ax!=0{goto a0
}
a1:aD=ax*bR
aE=Fn26112(m,aD)
a=m.M
if aE==0{goto q
}
if aD!=0{goto a2
}
a3:aF=aE
a4: *_i32(a,uint32(e)+uint32(_consts[235]))=aF
if aF!=0{goto d
}
c3= *_i32(a,uint32(f)+uint32(_consts[201]))
Fn26098(m,c3,2,8695204,0)
a=m.M
c4=m.ExcPending
if c4!=0{goto c
}
d:D=D+1
az=az+13568
goto aU
aY:c1= *_i32(a,uint32(bQ-4))
Fn38023(m,c1)
a=m.M
goto aZ
q:aF=0
goto a4
a0:c2=base.I32_div_u_s(int32(2147418101),ax)
if uint32(c2)<uint32(bR){goto q
}
goto a1
a2:base.MemoryFill(m,aE,int32(0),aD)
goto a3
J:c5=1
*_u8(a,uint32(f)+uint32(_consts[236]))=uint8(c5)
goto K
F:Fn29684(m,g)
a=m.M
goto f
b:bX= *_i32(a,uint32(n)+208)
if bX<2{goto l
}
aH=bX-1
aI=n+4
a5:if aH==0{goto a6
}
b2= *_i32(a,uint32(aI))
aL= *_i32(a,uint32(b2)+uint32(_consts[237]))
if aL!=0{goto a7
}
a8:aH=aH-1
aI=aI+4
goto a5
a6:dr= *_i32(a,uint32(n)+228)
U=int32(*_u8(a,uint32(dr)+uint32(_consts[238])))
aJ=n+U<<2
ds= *_i32(a,uint32(n)+uint32(_consts[239]))
bY=ds-U
bZ=0
if bZ<bY{goto a9
}
E=bZ
ba:V=E<<2
b0=0
aK=base.B2i32(V==b0)
if aK==b0{goto bb
}
bc:if E!=0{goto bd
}
be:if aK==0{goto bf
}
bg:b1=E<<5
if b1!=0{goto bh
}
bi:if aK==0{goto bj
}
bk: *_i32(a,uint32(n)+208)=1
goto l
a9:E=bY
goto ba
bb:base.MemoryFill(m,aJ+12524,int32(0),V)
goto bc
bd:base.MemoryFill(m,n+U+13524,int32(0),E)
goto be
bf:base.MemoryFill(m,aJ+6524,int32(0),V)
goto bg
bh:base.MemoryFill(m,n+U<<5+14024,int32(255),b1)
goto bi
bj:base.MemoryFill(m,aJ+22024,int32(255),V)
goto bk
a7: *_i32(a,uint32(b2)+uint32(_consts[237]))=0
dt= *_i32(a,uint32(aL))
*_i32(a,uint32(aL))=dt-1
goto a8
A:b3=int32(dO)
m.G0=b
b4= *_i32(a,uint32(b3+4))
aM= *_i32(a,uint32(b3))
b5=b+12
b6= *_i32(a,uint32(aM)+4)
if b6==0{goto r
}
if b5==0{goto r
}
dx= *_i32(a,uint32(aM))
if dx==b5{goto bl
}
aN=0
bm:if aN!=0{goto bn
}
Fn14365(m,aM,b4)
a=m.M
dE=m.ExcPending
if dE!=0{goto B
}
base.Wasm_trap_unreachable()
for{}
r:base.Wasm_trap_unreachable()
for{}
bl:aN=b6
goto bm
bn:dy= *_i32(a,uint32(b)+44)
dz= *_i32(a,uint32(b)+40)
dA= *_i32(a,uint32(b)+36)
dB= *_i32(a,uint32(b)+32)
dC= *_i32(a,uint32(b)+28)
dD= *_i32(a,uint32(b)+24)
X=dz
Y=dy
Z=b4
aO=aN
i=dD
j=dB
k=dC
l=dA
goto s
}
func Fn29208(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,d,c,b,g,bz,bA,bB,bC,bD,bE,bF,bG,bH,Q,bI int32
var bJ,at,au,av,R,f,S,T,h,aw,D,bK,bL,bM,bN,ax int32
var bO,bP,ay,bQ,az,bR,E,F,bS,aA,aB,bT,bU,aC,U,aD int32
var aE,bV,aF,r,bW,aG,aH,aI,s,V,l,bX,n,W,G,j int32
var bY,aJ,aK,aL,X,Y,bZ,Z,H,b0,aM,aN,aa,ab,aO,i int32
var aP,o,ac,aQ,p,aR,ad,aS,aT,b1,b2,aU,b3,t,b4,b5 int32
var ae,b6,b7,b8,aV,af,b9,ag,ca,aW,cb,ah,cc,q,aX,aY int32
var aZ,a0,a1,a2,a3,a4,ai,I,a5,cd,u,k,J,v,K,ce int32
var aj,a6,a7,a8,a9,ba,cf,bb,cg,w,ch,ci,ak,cj,al,bc int32
var ck,e,am,bd,L,x,N,an,be,cl,bf,bg,bh,cm,bi,ao int32
var ap,aq,bj,bk,bl,O,P,ar,y,cn,co,as,bm,bn,bo,bp int32
var cp,cq,z,bq,br,A,bs,B,bt,bu,bv,bw,cr,bx,by,cs int32
C=0
d=m.G0
c=d+ -64
m.G0=c
b= *_i32(a,uint32(l0))
g=b+256
bz= *_i32(a,uint32(l0)+uint32(_consts[240]))
bA= *_i32(a,uint32(l0)+uint32(_consts[241]))
if bA==C{goto a
}
bB=int32(*_u8(a,uint32(l0)+uint32(_consts[252])))
if bB&2==0{goto a
}
if l1==0{goto a
}
bC= *_i32(a,uint32(l0)+uint32(_consts[253]))
if bC==0{goto a
}
bD=int32(*_u8(a,uint32(l0)+uint32(_consts[252])))
if bD&2!=0{goto i
}
Q=8
j:if Q!=0{goto k
}
l:at= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+uint32(_consts[239]))=at
au=b+8524
av=at
R=au
f=C
S=C
m:T= *_i32(a,uint32(c)+40)
if av<=f{goto n
}
h=T+f*120
aw=int32(*_u8(a,uint32(h)+28))
*_u8(a,uint32(f+g))=uint8(aw)
D=f<<2
bK= *_i32(a,uint32(h)+108)
*_i32(a,uint32(b+1008+D))=bK
bL= *_i32(a,uint32(h)+36)
*_i32(a,uint32(D+(b+10524)))=bL
bM= *_i32(a,uint32(h))
*_i32(a,uint32(D+(b+7524)))=bM
bN= *_i32(a,uint32(h)+8)
*_u8(a,uint32(f+(b+756)))=uint8(bN)
ax=0
switch aw-3{case 0,3:goto o
default:ay=ax
}
p: *_u8(a,uint32(f+(b+506)))=uint8(ay)
bQ= *_i32(a,uint32(h)+24)
az=0
*_u8(a,uint32(f+(b+6016)))=uint8(base.B2i32(bQ==az))
bR= *_i32(a,uint32(h)+24)
*_i32(a,uint32(D+(b+23028)))=1
*_u8(a,uint32(f+(b+6266)))=uint8(base.B2i32(bR==az))
E=ax
q:if E==8{goto r
}
bU=255
*_u8(a,uint32(E+R))=uint8(bU)
E=E+1
goto q
b:m.G0=c- -64
return
n:cs= *_i32(a,uint32(T)+24)
if cs==0{goto b
}
*_i32(a,uint32(l0)+uint32(_consts[240]))=0
goto b
a:if bz==0{goto s
}
bV= *_i32(a,uint32(b)+uint32(_consts[243]))
if bV!=0{goto t
}
aF=2
u:r=aF
e:bW= *_i32(a,uint32(l0)+uint32(_consts[244]))
if bW==3{goto v
}
w:s= *_i32(a,uint32(b)+uint32(_consts[245]))
V=0
*_i32(a,uint32(c)+8)=V
*_i32(a,uint32(c)+60)=V
l=s-1
if r!=0{goto x
}
n=V
y: *_i32(a,uint32(c)+56)=n
W=0
base.MemoryFill(m,b+6524,W,int32(1000))
G=b+12524
base.MemoryFill(m,G,W,int32(1500))
base.MemoryFill(m,b+14024,int32(255),int32(9000))
if r==W{goto z
}
if r!=2{goto A
}
Z=1
*_u8(a,uint32(b)+uint32(_consts[247]))=uint8(Z)
*_u8(a,uint32(b)+uint32(_consts[248]))=uint8(Z)
H=0
*_i32(a,uint32(b)+1008)=H
*_u8(a,uint32(b)+756)=uint8(H)
*_u8(a,uint32(b)+506)=uint8(H)
b0=2
*_u8(a,uint32(b)+256)=uint8(b0)
*_i32(a,uint32(b)+3008)=H
aM=7268
aN=Z
B: *_i32(a,uint32(aM+g))=n
aa=aN
C: *_i32(a,uint32(c)+8)=aa
ab=1
*_i32(a,uint32(c)+60)=ab
aO=n+ab
*_i32(a,uint32(c)+56)=aO
i=aa
aP=aO
o=ab
ac=l
D:aQ= *_i32(a,uint32(l0)+uint32(_consts[254]))
p= *_i32(a,uint32(b)+3012)
aR= *_i32(a,uint32(l0)+uint32(_consts[255]))
ad=0
aS= *_i32(a,uint32(l0)+uint32(_consts[256]))
aT=base.B2i32(ad<aR)&base.B2i32(ad<aS)
if aT==ad{goto c
}
switch aR-1{case 0:goto E
case 1:goto F
default:}
c:if 0<p{goto G
}
*_i32(a,uint32(b)+uint32(_consts[257]))= -1
H: *_i32(a,uint32(c)+52)=1
aW=0
cb= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(cb)+208)
if ah<2{q=aW
goto f
}
if p<=0{q=aW
goto f
}
cc= *_i32(a,uint32(b)+3012)
q=base.B2i32(3<cc)
f:aX=l0+442808
aY=b+24208
aZ=b+36544
*_i32(a,uint32(c)+48)=o
a0=int32(*_u8(a,uint32(l0)+uint32(_consts[181])))
if q!=0{goto I
}
if 0<p{goto J
}
a4=1
K:Fn29210(m,aY,l0+590544,g,aZ,aX,o,l,d+-4,d+-56,d+-12,ah,q,d+-16,d+-8,a4,base.B2i32(a0&255!=1))
a=m.M
L:if p<=0{goto M
}
w= *_i32(a,uint32(c)+8)
ch=0
*_u8(a,uint32(w+(b+506)))=uint8(ch)
ci=4
*_u8(a,uint32(w+g))=uint8(ci)
ak=b+w
cj= *_i32(a,uint32(c)+60)
*_u8(a,uint32(ak+756))=uint8(cj)
al=b+w<<2
*_i32(a,uint32(al+2008))=100
*_i32(a,uint32(al+1008))=6
*_u8(a,uint32(ak)+uint32(_consts[247]))=uint8(base.B2i32(l!=aQ))
bc=1
*_u8(a,uint32(ak)+uint32(_consts[248]))=uint8(bc)
ck= *_i32(a,uint32(c)+56)
*_i32(a,uint32(al)+uint32(_consts[249]))=ck
e=w+bc
N:if q==0{goto d
}
am=0
if am<e{goto O
}
bd=am
P:L=G
x=0
N=2147483647
an=am
Q:if x==bd{goto R
}
bf= *_i32(a,uint32(L))
if bf!=1{goto S
}
bg=0
bh=1
if N!=2147483647{goto T
}
bi=bh
U:ao=bi
ap=bg
aq=x
g:L=L+4
x=x+1
N=aq
an=ap+base.B2i32(ao==2)
goto Q
i:bE= *_i32(a,uint32(l0)+uint32(_consts[258]))
bF= *_i32(a,uint32(l0)+uint32(_consts[253]))
bG=m.T0[bF].(func(*base.Module,int32,int32)int32)(m,bE,d+-56)
a=m.M
bH=m.ExcPending
if bH==0{Q=base.B2i32(bG==1)
goto j
}
V:return
k:bI= *_i32(a,uint32(l0)+uint32(_consts[201]))
Fn26098(m,bI,Q,9064207,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto V
}
goto l
o:bO= *_i32(a,uint32(h))
bP= *_i32(a,uint32(h)+8)
ay=bO-bP
goto p
r:F=0
W:if F==32{goto X
}
aA=F+(T+S)
aB= *_i32(a,uint32(aA+76))
if uint32(aB-1)<=6{goto Y
}
Z:F=F+4
goto W
X:bS= *_i32(a,uint32(b)+uint32(_consts[239]))
av=bS
R=R+8
f=f+1
S=S+120
goto m
Y:bT= *_i32(a,uint32(aA+44))
*_u8(a,uint32(aB+(au+f<<3)))=uint8(bT)
goto Z
s:aC=0
U= *_i32(a,uint32(l0)+uint32(_consts[242]))
if U== -1{r=aC
goto e
}
aD= *_i32(a,uint32(b)+3012)
if U<aD{goto aa
}
aE=aD
ab: *_i32(a,uint32(b)+3012)=aE
r=aC
goto e
aa:aE=U
goto ab
t:aF=3
goto u
v:aG=2
aH= *_i32(a,uint32(b)+3012)
if aG<=aH{goto ac
}
aI=aH
ad: *_i32(a,uint32(b)+3012)=aI
goto w
ac:aI=aG
goto ad
x:bX= *_i32(a,uint32(l0)+uint32(_consts[187]))
n=bX
goto y
z:j=0
*_i32(a,uint32(b)+3008)=j
bY= *_i32(a,uint32(l0)+uint32(_consts[246]))
*_u8(a,uint32(b)+uint32(_consts[247]))=uint8(j)
*_u8(a,uint32(b)+uint32(_consts[248]))=uint8(j)
*_i32(a,uint32(b)+1008)=j
*_u8(a,uint32(b)+756)=uint8(j)
*_u8(a,uint32(b)+506)=uint8(j)
*_i32(a,uint32(b)+uint32(_consts[249]))=n
aJ=1
aK=base.B2i32(s!=250)&base.B2i32(aJ<bY)
if aK!=0{goto ae
}
aL=j
af: *_u8(a,uint32(b)+256)=uint8(aL)
if aK!=1{aa=aJ
goto C
}
X=1
*_u8(a,uint32(b)+uint32(_consts[250]))=uint8(X)
*_u8(a,uint32(b)+uint32(_consts[251]))=uint8(X)
Y=0
*_i32(a,uint32(b)+1012)=Y
*_u8(a,uint32(b)+757)=uint8(Y)
*_u8(a,uint32(b)+507)=uint8(Y)
bZ=4
*_u8(a,uint32(b)+257)=uint8(bZ)
*_i32(a,uint32(c)+8)=X
aM=7272
aN=2
goto B
ae:aL=3
goto af
A:i=0
aP=n
o=C
ac=s
goto D
F:b1=int32(*_u8(a,uint32(b)+uint32(_consts[259])))
if i!=0{goto ag
}
aU=1
ah:b3=b1|base.B2i32(aU==0)
*_u8(a,uint32(b)+uint32(_consts[259]))=uint8(b3)
goto c
E: *_u8(a,uint32(b)+uint32(_consts[259]))=uint8(base.B2i32(0<p))
goto c
ag:b2=base.I32_rem_u_s(i,aS)
aU=b2
goto ah
G:t=i+b
b4=l-o
*_u8(a,uint32(t)+506)=uint8(b4)
b5=3
*_u8(a,uint32(i+g))=uint8(b5)
*_u8(a,uint32(t)+756)=uint8(o)
ae=b+i<<2
*_i32(a,uint32(ae)+1008)=1
b6= *_i32(a,uint32(l0))
b7= *_i32(a,uint32(b6)+uint32(_consts[260]))
*_i32(a,uint32(ae)+2008)=b7
if l!=aQ{goto ai
}
af=0
aj: *_u8(a,uint32(t)+uint32(_consts[248]))=uint8(af)
b9=aT&base.B2i32(af&255!=3)
*_u8(a,uint32(b)+uint32(_consts[259]))=uint8(b9)
ag=1
*_u8(a,uint32(t)+uint32(_consts[247]))=uint8(ag)
*_i32(a,uint32(b)+3008)=ag
*_i32(a,uint32(b)+uint32(_consts[257]))=i
ca=int32(*_u8(a,uint32(t+506)))
*_i32(a,uint32(ae)+uint32(_consts[249]))=aP+ca
*_i32(a,uint32(c)+8)=i+ag
goto H
ai:b8=int32(*_u8(a,uint32(b)+uint32(_consts[259])))
if b8!=0{goto ak
}
aV=1
al:af=aV
goto aj
ak:aV=3
goto al
I:if ac==32{goto am
}
a1=2147483647
an:if ac==16{goto ao
}
a2=a1
ap:if 0<p{goto aq
}
a3=1
ar:Fn29209(m,aY,l0+590544,g,aZ,aX,o,l,d+-4,d+-56,d+-12,ah,q,d+-16,a2,d+-8,a3,base.B2i32(a0&255!=1))
a=m.M
goto L
am:a1=4
goto an
ao:a2=3
goto ap
aq:a3=2
goto ar
J:a4=2
goto K
M:ai= *_i32(a,uint32(c)+8)
I= *_i32(a,uint32(c)+60)
if s<I{goto as
}
a5=s
at:cd= *_i32(a,uint32(c)+56)
u=ai<<2+b+7524
k=0
au:J=k+ai
if k+(I-a5)==0{e=J
goto N
}
v=b+ai+k
K=k+I
*_u8(a,uint32(v+756))=uint8(K)
ce=0
*_u8(a,uint32(v+506))=uint8(ce)
aj=1
*_u8(a,uint32(v+256))=uint8(aj)
*_i32(a,uint32(u-5516))=100
*_i32(a,uint32(u-6516))=6
*_u8(a,uint32(v)+uint32(_consts[247]))=uint8(aj)
*_u8(a,uint32(v)+uint32(_consts[248]))=uint8(aj)
a6=2
a7= *_i32(a,uint32(b)+3008)
if a7<=a6{goto av
}
a8=a7
aw: *_i32(a,uint32(b)+3008)=a8
a9=d+ -16
ba= *_i32(a,uint32(g+J<<2)+uint32(_consts[261]))
if 0<ba{goto ax
}
ay: *_i32(a,uint32(u))=k+cd
u=u+4
k=k+1
goto au
as:a5=I
goto at
av:a8=a6
goto aw
ax:if ba!=1{goto az
}
*_i32(a,uint32(a9))=K
bb=K
aA:cg=int32(*_u8(a,uint32(g+J+250)))
*_i32(a,uint32(g+J<<2)+uint32(_consts[262]))=K+cg-bb
goto ay
az:cf= *_i32(a,uint32(a9))
bb=cf
goto aA
d:bj=b+1008
bk=250
if e<=bk{goto aB
}
bl=e
aC:O=0
P=bj+e<<2
ar=b
aD:if O+(e-bl)!=0{goto aE
}
*_i32(a,uint32(b)+uint32(_consts[239]))=e
cp= *_i32(a,uint32(b)+3012)
if cp!=0{goto b
}
cq= *_i32(a,uint32(b)+uint32(_consts[245]))
z=0
aF:bq=1
br=z+bq
if bq<<(uint(z)%32)<cq{z=br
goto aF
}
A=0
bs=e
aG:if A<bs{goto aH
}
bx=6
if uint32(bx)<=uint32(z){goto aI
}
by=z
aJ: *_i32(a,uint32(b)+3008)=by
goto b
O:bd=e
goto P
R:be=G+e<<2-8
cl= *_i32(a,uint32(be))
if cl!=1{goto d
}
*_i32(a,uint32(be))=0
goto d
S:ao=bf
ap=an
aq=N
goto g
T:if an!=0{ao=bh
ap=bg
aq=x
goto g
}
*_i32(a,uint32(G+N<<2))=0
cm= *_i32(a,uint32(L))
bi=cm
goto U
aB:bl=bk
goto aC
aE:y=ar+e
cn=O+e
*_u8(a,uint32(y+756))=uint8(cn)
co=0
*_u8(a,uint32(y+506))=uint8(co)
as=1
*_u8(a,uint32(y+256))=uint8(as)
*_i32(a,uint32(P+1000))=100
*_i32(a,uint32(P))=6
*_u8(a,uint32(y)+uint32(_consts[247]))=uint8(as)
*_u8(a,uint32(y)+uint32(_consts[248]))=uint8(as)
bm=2
bn= *_i32(a,uint32(b)+3008)
if bn<=bm{goto aK
}
bo=bn
aL: *_i32(a,uint32(b)+3008)=bo
bp=1
O=O+bp
P=P+4
ar=ar+bp
goto aD
aK:bo=bm
goto aL
aH:B=1
aM:if B==7{goto h
}
bt=1
if int32(uint32(A)>>(uint(B-bt)%32))&bt!=0{goto h
}
B=B+1
goto aM
aN:bu=br-B
bv=0
if bv<bu{goto aO
}
bw=bv
aP: *_i32(a,uint32(bj+A<<2))=bw
cr= *_i32(a,uint32(b)+uint32(_consts[239]))
A=A+1
bs=cr
goto aG
h:goto aN
aO:bw=bu
goto aP
aI:by=bx
goto aJ
}
func Fn29272(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var dq,dr,ds,b,aG,aH,aI,K,aJ,aK,aL,dt,du,aM,aN,aO int32
var dv,dw,aP,aQ,aR,dx,dy,aS,dz,dA,aT,dB,dC,dD,dE,L int32
var e,aU,ai,aV,aW,aX,aY,aj,aZ,a0,a1,ak,a2,dF,al,a3 int32
var a4,am,a5,c,dG,x,dH,dI,dJ,dK,dL,a6,N,dM,dN,O int32
var dO,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl int32
var y,dP,dQ,dR,dS,dT,dU,dV,dW,bm,dX,bn,dY,dZ,d0,d1 int32
var d2,P,k,d3,an,d4,bo,d5,d6,d7,ao,bp,h,l,d8,d9 int32
var ap,n,ea,Q,aq,eb,ec,ed,ar,R,ee,ef,eg,eh,o,ei int32
var ej,ek,el,em,en,eo,ep,eq,p,er,bq,es,br,et,bs,as int32
var bt,eu,ev,bu,ew,ex,S,ey,ez,eA,eB,eC,eD,eE,bv,eF int32
var bw,eG,z,eH,eI,eJ,eK,eL,bx,T,eM,eN,U,eO,by,bz int32
var bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,A,q,bN int32
var bO,eP,eQ,eR,eS,bP,eT,B,eU,eV,eW,eX,eY,bQ,V,eZ int32
var e0,W,e1,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3 int32
var b4,b5,C,d,b6,b7,e2,e3,e4,e5,r,e6,e7,e8,e9,b8 int32
var b9,ca,cb,fa,fb,cc,cd,ce,cf,cg,at,fc,ch,fd,fe,ff int32
var ci,cj,ck,fg,cl,fh,au,fi,cm,X,fj,fk,fl,fm,fn,cn int32
var co,cp,cq,cr,cs,fo,fp,fq,fr,D,av,E,F,fs,ft,ct int32
var cu,cv,cw,cx,cy,aw,cz,Y,ax,fu,cA,Z,cB,ay,az,fv int32
var aA,cC,cD,cE,cF,cG,fw,fx,fy,cH,fz,fA,aa,cI,fB,fC int32
var aB,i,s,fD,fE,aC,t,fF,ab,aD,fG,fH,fI,aE,g,ac int32
var fJ,fK,fL,fM,u,fN,fO,fP,fQ,fR,fS,fT,fU,fV,v,fW int32
var cJ,fX,cK,fY,cL,aF,cM,fZ,f0,cN,f1,f2,ad,f3,f4,f5 int32
var f6,f7,f8,f9,cO,ga,cP,f,gb,G,gc,gd,ge,gf,gg,cQ int32
var ae,gh,gi,af,gj,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1 int32
var c2,c3,c4,c5,H,w,c6,c7,gk,gl,gm,gn,c8,gp,I,gq int32
var gr,gs,gt,gu,c9,ag,gv,gw,ah,gx,da,db,dc,dd,de,df int32
var dg,dh,di,dj,dk,dl,dm,dn,do,J,gy,gz,j int32
var dp,gA,gB,gC int64
dq=m.G0
dr=m.G4
if dq-dr<65536{goto s
}
ds=m.G0
b=ds-224
m.G0=b
aG= *_i32(a,uint32(l1)+64)
aH= *_i32(a,uint32(l1)+92)
aI=int32(*_u8(a,uint32(l1)+40))
K=int32(*_u8(a,uint32(l1)))
*_i32(a,uint32(l4))= -2147450880
if l6!=0{goto t
}
u:if l3!=0{goto v
}
w:switch aI{case 0,1,2,3:goto x
case 4:goto y
case 5:goto z
case 6:goto A
case 7:goto B
case 8:goto C
default:d=0
}
b:if aG!=0{r=aG
goto i
}
b6=0
b7=1
if uint32(b7)<uint32((aI-b7)&255){r=b6
goto i
}
e2= *_i32(a,uint32(l1)+16)
if e2!=0{r=b6
goto i
}
e3= *_i32(a,uint32(l1)+76)
e4=int32(*_u8(a,uint32(K)+uint32(_consts[263])))
e5=int32(*_u8(a,uint32(K)+uint32(_consts[264])))
r=base.B2i32(e3>>(uint(10-(e4+e5))%32)<d)
i:if aH!=0{at=r
goto n
}
e6= *_i32(a,uint32(l1)+68)
if e6==0{at=r
goto n
}
e7= *_i32(a,uint32(l1)+72)
e8=int32(*_i16(a,uint32(l0)))
e9=int32(*_i16(a,uint32(l4)))
b8=e8-e9
b9=31
ca=b8>>(uint(b9)%32)
cb=b8^ca-ca
fa=int32(*_i16(a,uint32(l0)+2))
fb=int32(*_i16(a,uint32(l4)+2))
cc=fa-fb
cd=cc>>(uint(b9)%32)
ce=cc^cd-cd
if uint32(ce)<uint32(cb){goto D
}
cf=ce
E:if e7<cf{goto F
}
cg=0
G:at=cg
n:fc= *_i32(a,uint32(l1)+4)
ch= *_i32(a,uint32(fc))
fd= *_i32(a,uint32(l1)+132)
if ch==fd{goto j
}
fe=int32(*_u8(a,uint32(K)+uint32(_consts[263])))
ff=int32(*_u8(a,uint32(K)+uint32(_consts[264])))
ci= *_i32(a,uint32(l1)+12)
cj= *_i32(a,uint32(ci))
ck= *_i32(a,uint32(ci)+16)
fg=int32(*_i16(a,uint32(l4)+2))
cl= *_i32(a,uint32(l1)+8)
fh= *_i32(a,uint32(cl))
au= *_i32(a,uint32(cl)+16)
fi=int32(*_i16(a,uint32(l4)))
cm=fg+(fh+au*fi)
X=m.T0[ch].(func(*base.Module,int32,int32,int32,int32)int32)(m,cj,ck,cm,au)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
fk= *_i32(a,uint32(l1)+4)
fl= *_i32(a,uint32(fk)+4)
fm=m.T0[fl].(func(*base.Module,int32,int32,int32,int32)int32)(m,cj,ck,cm,au)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
if X<=int32(1)<<(uint(fe+ff)%32){goto j
}
cn=fm-X
co=cn>>31
cp=1
if X<=cp{goto H
}
cq=X
I:if uint32((cn^co-co)*10)<uint32(cq*9){goto j
}
cr=b+56
base.MemoryCopy(m,cr,l1,int32(144))
cs= *_i32(a,uint32(b)+60)
fo= *_i32(a,uint32(cs))
*_i32(a,uint32(b)+188)=fo
gB= *_i64(a,uint32(cs)+24)
*_i64(a,uint32(b)+192)=gB
fp= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+20)=fp
fq=Fn29272(m,b+20,cr,l2,l3,l4,l5,l6)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
j=fq
c:m.G0=b+224
return j
s:base.Wasm_trap_unreachable()
for{}
t: *_i32(a,uint32(l6))= -2147450880
goto u
v: *_i32(a,uint32(l3)+16)=2147483647
dp=9223372034707292159
*_i64(a,uint32(l3)+8)=dp
*_i64(a,uint32(l3))=dp
goto w
x:dD= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+200)=dD
dE= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(b)+204)=0
L=b+200
e=l1+48
aU= *_i32(a,uint32(e))
ai=int32(*_i16(a,uint32(L)+2))
aV= *_i32(a,uint32(e)+4)
if ai<aV{goto J
}
aW=aV
K:if ai<aU{goto L
}
aX=aW
M: *_u16(a,uint32(L)+2)=uint16(aX)
aY= *_i32(a,uint32(e)+8)
aj=int32(*_i16(a,uint32(L)))
aZ= *_i32(a,uint32(e)+12)
if aj<aZ{goto N
}
a0=aZ
O:if aj<aY{goto P
}
a1=a0
Q: *_u16(a,uint32(L))=uint16(a1)
ak= *_i32(a,uint32(b)+200)
*_i32(a,uint32(b)+56)=ak
a2= *_i32(a,uint32(l1)+8)
dF= *_i32(a,uint32(a2))
al= *_i32(a,uint32(a2)+16)
a3=16
a4=dF+al*base.I32_extend16_s(ak)+ak>>(uint(a3)%32)
am= *_i32(a,uint32(l1)+12)
a5=b+56
c=l1+100
dG=m.G0
x=dG-a3
m.G0=x
dH= *_i32(a,uint32(c)+28)
dI= *_i32(a,uint32(c)+12)
dJ=int32(*_u8(a,uint32(c)+8))
dK=int32(*_u16(a,uint32(a5)))
dL=int32(*_u16(a,uint32(c)+4))
a6=3
N=(dK-dL)<<(uint(a6)%32)
*_u16(a,uint32(x)+12)=uint16(N)
dM=int32(*_u16(a,uint32(a5)+2))
dN=int32(*_u16(a,uint32(c)+6))
O=(dM-dN)<<(uint(a6)%32)
*_u16(a,uint32(x)+14)=uint16(O)
switch dJ{case 0:goto R
case 1:goto S
case 2:goto T
case 3:goto U
default:y=0
}
d:m.G0=x+16
dP= *_i32(a,uint32(l1)+16)
if dP!=0{goto V
}
dS= *_i32(a,uint32(am))
dT= *_i32(a,uint32(am)+16)
dU= *_i32(a,uint32(l1)+132)
dV=m.T0[dU].(func(*base.Module,int32,int32,int32,int32)int32)(m,dS,dT,a4,al)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
bm=dV
W:dX= *_i32(a,uint32(b)+200)
*_i32(a,uint32(b)+52)=dX
bn=bm+y
Fn29274(m,b+52,bn,l1,l2,b+208,l4,l6)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
dZ=Fn29275(m,l1,l4,l5)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
d1= *_i32(a,uint32(dE)+2992)
d2= *_i32(a,uint32(b)+208)
P=d2
k=dZ
o:if P<d1+(l2^-1){goto X
}
if l3==0{d=k
goto b
}
h= *_i32(a,uint32(l4))
*_i32(a,uint32(b)+216)=h
l= *_i32(a,uint32(l1)+12)
d8= *_i32(a,uint32(l))
d9= *_i32(a,uint32(l)+16)
ap=h>>16
n= *_i32(a,uint32(l1)+8)
ea= *_i32(a,uint32(n))
Q= *_i32(a,uint32(n)+16)
aq=base.I32_extend16_s(h)
eb= *_i32(a,uint32(l1)+132)
ec=m.T0[eb].(func(*base.Module,int32,int32,int32,int32)int32)(m,d8,d9,ap+(ea+Q*aq),Q)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
*_i32(a,uint32(l3))=ec
ar=int32(uint32(h)>>16)
R=1
ee= *_i32(a,uint32(e)+8)
ef= *_i32(a,uint32(e))
eg= *_i32(a,uint32(e)+12)
eh= *_i32(a,uint32(e)+4)
if base.B2i32(ee<=aq-R)&base.B2i32(ef<=ap-R)&base.B2i32(aq+R<=eg)&base.B2i32(ap+R<=eh)!=0{goto Y
}
p=0
Z:if p==16{goto p
}
er=int32(*_u16(a,uint32(p)+uint32(_consts[265])))
bq=er+ar
*_u16(a,uint32(b)+58)=uint16(bq)
es=int32(*_u16(a,uint32(p)+uint32(_consts[266])))
br=es+h
*_u16(a,uint32(b)+56)=uint16(br)
et= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+48)=et
bs=b+48
as=0
bt=int32(*_i16(a,uint32(bs)+2))
eu= *_i32(a,uint32(e))
if bt<eu{S=as
goto k
}
ev= *_i32(a,uint32(e)+4)
if ev<bt{S=as
goto k
}
bu=int32(*_i16(a,uint32(bs)))
ew= *_i32(a,uint32(e)+8)
if bu<ew{S=as
goto k
}
ex= *_i32(a,uint32(e)+12)
S=base.B2i32(bu<=ex)
k:if S!=0{goto aa
}
bv=2147483647
ab: *_i32(a,uint32(p+(l3+4)))=bv
p=p+4
goto Z
z:aT= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+56)=aT
*_i32(a,uint32(b)+40)=aT
dB=Fn29273(m,b+40,l1,l2,1,l3,l4,l5)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
d=dB
goto b
y:aS= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+56)=aS
*_i32(a,uint32(b)+36)=aS
dz=Fn29273(m,b+36,l1,l2,1,l3,l4,l5)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
d=dz
goto b
A:aP= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+32)=aP
*_i32(a,uint32(b)+56)=aP
aQ=9
if l2<=aQ{goto ac
}
aR=l2
ad:dx=Fn29273(m,b+32,l1,aR,0,l3,l4,l5)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
d=dx
goto b
C:aM= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+28)=aM
*_i32(a,uint32(b)+56)=aM
aN=10
if l2<=aN{goto ae
}
aO=l2
af:dv=Fn29273(m,b+28,l1,aO,0,l3,l4,l5)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
d=dv
goto b
B:aJ= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+24)=aJ
*_i32(a,uint32(b)+56)=aJ
aK=8
if l2<=aK{goto ag
}
aL=l2
ah:dt=Fn29273(m,b+24,l1,aL,0,l3,l4,l5)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
d=dt
goto b
ag:aL=aK
goto ah
a:return 0
ae:aO=aN
goto af
ac:aR=aQ
goto ad
J:aW=ai
goto K
L:aX=aU
goto M
N:a0=aj
goto O
P:a1=aY
goto Q
U:bh=base.I32_extend16_s(O)
bi=31
bj=bh>>(uint(bi)%32)
bk=base.I32_extend16_s(N)
bl=bk>>(uint(bi)%32)
y=bh^bj-bj+(bk^bl-bl)
goto d
T:bc=base.I32_extend16_s(O)
bd=31
be=bc>>(uint(bd)%32)
bf=base.I32_extend16_s(N)
bg=bf>>(uint(bd)%32)
y=int32(uint32((bc^be-be+(bf^bg-bg))*15)>>3)
goto d
S:a7=base.I32_extend16_s(O)
a8=31
a9=a7>>(uint(a8)%32)
ba=base.I32_extend16_s(N)
bb=ba>>(uint(a8)%32)
y=(a7^a9-a9+(ba^bb-bb))<<2
goto d
R:dO=Fn29264(m,x+12,dI,l1+116)
a=m.M
y=int32(uint32(dO*dH+256)>>9)
goto d
V:dQ=Fn29269(m,l1,am,a4,al)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
bm=dQ
goto W
X:d3= *_i32(a,uint32(b)+200)
*_i32(a,uint32(b)+44)=d3
an=P+1
Fn29274(m,b+44,bn,l1,an+l2,b+204,b+216,l6)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
bo=Fn29275(m,l1,b+216,b+56)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if bo<k{goto ai
}
ao=k
aj:bp= *_i32(a,uint32(b)+204)
if bp==0{P=an
k=ao
goto o
}
*_i32(a,uint32(b)+204)=0
P=an+bp
k=ao
goto o
ai:d6= *_i32(a,uint32(b)+216)
*_i32(a,uint32(l4))=d6
gA= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l5))=gA
d7= *_i32(a,uint32(b)+64)
*_i32(a,uint32(l5)+8)=d7
ao=bo
goto aj
p:eF= *_i32(a,uint32(l3))
bw=b+216
eG=m.G0
z=eG-16
m.G0=z
eH= *_i32(a,uint32(c)+28)
eI= *_i32(a,uint32(c)+12)
eJ=int32(*_u8(a,uint32(c)+8))
eK=int32(*_u16(a,uint32(bw)))
eL=int32(*_u16(a,uint32(c)+4))
bx=3
T=(eK-eL)<<(uint(bx)%32)
*_u16(a,uint32(z)+12)=uint16(T)
eM=int32(*_u16(a,uint32(bw)+2))
eN=int32(*_u16(a,uint32(c)+6))
U=(eM-eN)<<(uint(bx)%32)
*_u16(a,uint32(z)+14)=uint16(U)
switch eJ{case 0:goto ak
case 1:goto al
case 2:goto am
case 3:goto an
default:A=0
}
e:m.G0=z+16
*_i32(a,uint32(l3))=eF+A
q=0
ao:if q==16{d=k
goto b
}
bN=q+(l3+4)
bO= *_i32(a,uint32(bN))
if bO!=2147483647{goto ap
}
aq:q=q+4
goto ao
Y:o=0
ar:if o==16{goto p
}
ei= *_i32(a,uint32(l))
ej= *_i32(a,uint32(l)+16)
ek=int32(*_u16(a,uint32(o)+uint32(_consts[265])))
el= *_i32(a,uint32(n))
em= *_i32(a,uint32(n)+16)
en=int32(*_u16(a,uint32(o)+uint32(_consts[266])))
eo= *_i32(a,uint32(l1)+132)
ep=m.T0[eo].(func(*base.Module,int32,int32,int32,int32)int32)(m,ei,ej,base.I32_extend16_s(ek+ar)+(el+em*base.I32_extend16_s(en+h)),Q)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
*_i32(a,uint32(o+(l3+4)))=ep
o=o+4
goto ar
aa:ey= *_i32(a,uint32(l))
ez= *_i32(a,uint32(l)+16)
eA= *_i32(a,uint32(n))
eB= *_i32(a,uint32(n)+16)
eC= *_i32(a,uint32(l1)+132)
eD=m.T0[eC].(func(*base.Module,int32,int32,int32,int32)int32)(m,ey,ez,base.I32_extend16_s(bq)+(eA+eB*base.I32_extend16_s(br)),Q)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
bv=eD
goto ab
an:bI=base.I32_extend16_s(U)
bJ=31
bK=bI>>(uint(bJ)%32)
bL=base.I32_extend16_s(T)
bM=bL>>(uint(bJ)%32)
A=bI^bK-bK+(bL^bM-bM)
goto e
am:bD=base.I32_extend16_s(U)
bE=31
bF=bD>>(uint(bE)%32)
bG=base.I32_extend16_s(T)
bH=bG>>(uint(bE)%32)
A=int32(uint32((bD^bF-bF+(bG^bH-bH))*15)>>3)
goto e
al:by=base.I32_extend16_s(U)
bz=31
bA=by>>(uint(bz)%32)
bB=base.I32_extend16_s(T)
bC=bB>>(uint(bz)%32)
A=(by^bA-bA+(bB^bC-bC))<<2
goto e
ak:eO=Fn29264(m,z+12,eI,l1+116)
a=m.M
A=int32(uint32(eO*eH+256)>>9)
goto e
ap:eP=int32(*_u16(a,uint32(q)+uint32(_consts[265])))
eQ=eP+ar
*_u16(a,uint32(b)+58)=uint16(eQ)
eR=int32(*_u16(a,uint32(q)+uint32(_consts[266])))
eS=eR+h
*_u16(a,uint32(b)+56)=uint16(eS)
bP=b+56
eT=m.G0
B=eT-16
m.G0=B
eU= *_i32(a,uint32(c)+28)
eV= *_i32(a,uint32(c)+12)
eW=int32(*_u8(a,uint32(c)+8))
eX=int32(*_u16(a,uint32(bP)))
eY=int32(*_u16(a,uint32(c)+4))
bQ=3
V=(eX-eY)<<(uint(bQ)%32)
*_u16(a,uint32(B)+12)=uint16(V)
eZ=int32(*_u16(a,uint32(bP)+2))
e0=int32(*_u16(a,uint32(c)+6))
W=(eZ-e0)<<(uint(bQ)%32)
*_u16(a,uint32(B)+14)=uint16(W)
switch eW{case 0:goto as
case 1:goto at
case 2:goto au
case 3:goto av
default:C=0
}
f:m.G0=B+16
*_i32(a,uint32(bN))=C+bO
goto aq
av:b1=base.I32_extend16_s(W)
b2=31
b3=b1>>(uint(b2)%32)
b4=base.I32_extend16_s(V)
b5=b4>>(uint(b2)%32)
C=b1^b3-b3+(b4^b5-b5)
goto f
au:bW=base.I32_extend16_s(W)
bX=31
bY=bW>>(uint(bX)%32)
bZ=base.I32_extend16_s(V)
b0=bZ>>(uint(bX)%32)
C=int32(uint32((bW^bY-bY+(bZ^b0-b0))*15)>>3)
goto f
at:bR=base.I32_extend16_s(W)
bS=31
bT=bR>>(uint(bS)%32)
bU=base.I32_extend16_s(V)
bV=bU>>(uint(bS)%32)
C=(bR^bT-bT+(bU^bV-bV))<<2
goto f
as:e1=Fn29264(m,B+12,eV,l1+116)
a=m.M
C=int32(uint32(e1*eU+256)>>9)
goto f
D:cf=cb
goto E
F:cg=r
goto G
j:if at==0{j=d
goto c
}
D= *_i32(a,uint32(l4))
*_i32(a,uint32(b)+204)=D
av= *_i32(a,uint32(l1+aH<<2+80))
E= *_i32(a,uint32(av))
if uint32(E-257)<4294967046{j=d
goto c
}
F= *_i32(a,uint32(av)+4)
if F<=0{j=d
goto c
}
if E<F{j=d
goto c
}
fs= *_i32(a,uint32(l1)+88)
ft= *_i32(a,uint32(b)+204)
*_i32(a,uint32(b)+16)=ft
ct=16
cu=base.I32_extend16_s(D)>>15
cv=65535
cw=(D^cu-cu)&cv
cx=D>>31
cy=(int32(uint32(D)>>(uint(ct)%32))^cx-cx)&cv
if uint32(cy)<uint32(cw){goto aw
}
aw=cy
ax:cz=int32(uint32(aw)>>2)+aw
if uint32(cz)<uint32(E){goto ay
}
Y=cz
az:if 256<=uint32(Y){goto aA
}
ax=Y
aB:fu=base.I32_div_u_s(E,F)
cA=base.I32_div_u_s(ax,fu&65535)
if uint32(cA)<uint32(F){goto aC
}
Z=cA
aD:if 4<=uint32(Z){goto aE
}
cB=Z
aF:if fs!=0{goto aG
}
ay=Z
aH:az=Fn29277(m,b+ct,l1,ax,ay,b+204,l6)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
if uint32(Y)<8{aa=az
goto l
}
if uint32(ay)<2{aa=az
goto l
}
aA=0
cC=az
aI:cD=aA+8
if cD==32{aa=cC
goto l
}
cE=aA+av
cF=12
cG=cE+cF
fw= *_i32(a,uint32(cG))
fx= *_i32(a,uint32(cE+8))
fy= *_i32(a,uint32(b)+204)
*_i32(a,uint32(b)+12)=fy
cH=Fn29277(m,b+cF,l1,fx,fw,b+204,l6)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
fA= *_i32(a,uint32(cG))
if fA!=1{aA=cD
cC=cH
goto aI
}
aa=cH
l:cI=2147483647
if aa!=cI{goto aJ
}
aB=cI
aK:if l3==0{goto q
}
i= *_i32(a,uint32(b)+204)
*_i32(a,uint32(b)+208)=i
s= *_i32(a,uint32(l1)+12)
fD= *_i32(a,uint32(s))
fE= *_i32(a,uint32(s)+16)
aC=i>>16
t= *_i32(a,uint32(l1)+8)
fF= *_i32(a,uint32(t))
ab= *_i32(a,uint32(t)+16)
aD=base.I32_extend16_s(i)
fG= *_i32(a,uint32(l1)+132)
fH=m.T0[fG].(func(*base.Module,int32,int32,int32,int32)int32)(m,fD,fE,aC+(fF+ab*aD),ab)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
*_i32(a,uint32(l3))=fH
aE=int32(uint32(i)>>16)
g=l1+48
ac=1
fJ= *_i32(a,uint32(g)+8)
fK= *_i32(a,uint32(g))
fL= *_i32(a,uint32(g)+12)
fM= *_i32(a,uint32(g)+4)
if base.B2i32(fJ<=aD-ac)&base.B2i32(fK<=aC-ac)&base.B2i32(aD+ac<=fL)&base.B2i32(aC+ac<=fM)!=0{goto aL
}
v=0
aM:if v==16{goto r
}
fW=int32(*_u16(a,uint32(v)+uint32(_consts[265])))
cJ=fW+aE
*_u16(a,uint32(b)+218)=uint16(cJ)
fX=int32(*_u16(a,uint32(v)+uint32(_consts[266])))
cK=fX+i
*_u16(a,uint32(b)+216)=uint16(cK)
fY= *_i32(a,uint32(b)+216)
*_i32(a,uint32(b)+8)=fY
cL=b+8
aF=0
cM=int32(*_i16(a,uint32(cL)+2))
fZ= *_i32(a,uint32(g))
if cM<fZ{ad=aF
goto m
}
f0= *_i32(a,uint32(g)+4)
if f0<cM{ad=aF
goto m
}
cN=int32(*_i16(a,uint32(cL)))
f1= *_i32(a,uint32(g)+8)
if cN<f1{ad=aF
goto m
}
f2= *_i32(a,uint32(g)+12)
ad=base.B2i32(cN<=f2)
m:if ad!=0{goto aN
}
cO=2147483647
aO: *_i32(a,uint32(v+(l3+4)))=cO
v=v+4
goto aM
H:cq=cp
goto I
aw:aw=cw
goto ax
ay:Y=E
goto az
aA:ax=256
goto aB
aC:Z=F
goto aD
aE:cB=4
goto aF
aG:ay=cB
goto aH
aJ:fB=Fn29278(m,l1,b+204,b+56)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
aB=fB
goto aK
q:if d<=aB{j=d
goto c
}
gy= *_i32(a,uint32(b)+64)
*_i32(a,uint32(l5)+8)=gy
gC= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l5))=gC
gz= *_i32(a,uint32(b)+204)
*_i32(a,uint32(l4))=gz
j=aB
goto c
r:ga= *_i32(a,uint32(l3))
cP=b+208
f=l1+100
gb=m.G0
G=gb-16
m.G0=G
gc= *_i32(a,uint32(f)+28)
gd= *_i32(a,uint32(f)+12)
ge=int32(*_u8(a,uint32(f)+8))
gf=int32(*_u16(a,uint32(cP)))
gg=int32(*_u16(a,uint32(f)+4))
cQ=3
ae=(gf-gg)<<(uint(cQ)%32)
*_u16(a,uint32(G)+12)=uint16(ae)
gh=int32(*_u16(a,uint32(cP)+2))
gi=int32(*_u16(a,uint32(f)+6))
af=(gh-gi)<<(uint(cQ)%32)
*_u16(a,uint32(G)+14)=uint16(af)
switch ge{case 0:goto aP
case 1:goto aQ
case 2:goto aR
case 3:goto aS
default:H=0
}
g:m.G0=G+16
*_i32(a,uint32(l3))=ga+H
w=0
aT:if w==16{goto q
}
c6=w+(l3+4)
c7= *_i32(a,uint32(c6))
if c7!=2147483647{goto aU
}
aV:w=w+4
goto aT
aL:u=0
aW:if u==16{goto r
}
fN= *_i32(a,uint32(s))
fO= *_i32(a,uint32(s)+16)
fP=int32(*_u16(a,uint32(u)+uint32(_consts[265])))
fQ= *_i32(a,uint32(t))
fR= *_i32(a,uint32(t)+16)
fS=int32(*_u16(a,uint32(u)+uint32(_consts[266])))
fT= *_i32(a,uint32(l1)+132)
fU=m.T0[fT].(func(*base.Module,int32,int32,int32,int32)int32)(m,fN,fO,base.I32_extend16_s(fP+aE)+(fQ+fR*base.I32_extend16_s(fS+i)),ab)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
*_i32(a,uint32(u+(l3+4)))=fU
u=u+4
goto aW
aN:f3= *_i32(a,uint32(s))
f4= *_i32(a,uint32(s)+16)
f5= *_i32(a,uint32(t))
f6= *_i32(a,uint32(t)+16)
f7= *_i32(a,uint32(l1)+132)
f8=m.T0[f7].(func(*base.Module,int32,int32,int32,int32)int32)(m,f3,f4,base.I32_extend16_s(cJ)+(f5+f6*base.I32_extend16_s(cK)),ab)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
cO=f8
goto aO
aS:c1=base.I32_extend16_s(af)
c2=31
c3=c1>>(uint(c2)%32)
c4=base.I32_extend16_s(ae)
c5=c4>>(uint(c2)%32)
H=c1^c3-c3+(c4^c5-c5)
goto g
aR:cW=base.I32_extend16_s(af)
cX=31
cY=cW>>(uint(cX)%32)
cZ=base.I32_extend16_s(ae)
c0=cZ>>(uint(cX)%32)
H=int32(uint32((cW^cY-cY+(cZ^c0-c0))*15)>>3)
goto g
aQ:cR=base.I32_extend16_s(af)
cS=31
cT=cR>>(uint(cS)%32)
cU=base.I32_extend16_s(ae)
cV=cU>>(uint(cS)%32)
H=(cR^cT-cT+(cU^cV-cV))<<2
goto g
aP:gj=Fn29264(m,G+12,gd,l1+116)
a=m.M
H=int32(uint32(gj*gc+256)>>9)
goto g
aU:gk=int32(*_u16(a,uint32(w)+uint32(_consts[265])))
gl=gk+aE
*_u16(a,uint32(b)+218)=uint16(gl)
gm=int32(*_u16(a,uint32(w)+uint32(_consts[266])))
gn=gm+i
*_u16(a,uint32(b)+216)=uint16(gn)
c8=b+216
gp=m.G0
I=gp-16
m.G0=I
gq= *_i32(a,uint32(f)+28)
gr= *_i32(a,uint32(f)+12)
gs=int32(*_u8(a,uint32(f)+8))
gt=int32(*_u16(a,uint32(c8)))
gu=int32(*_u16(a,uint32(f)+4))
c9=3
ag=(gt-gu)<<(uint(c9)%32)
*_u16(a,uint32(I)+12)=uint16(ag)
gv=int32(*_u16(a,uint32(c8)+2))
gw=int32(*_u16(a,uint32(f)+6))
ah=(gv-gw)<<(uint(c9)%32)
*_u16(a,uint32(I)+14)=uint16(ah)
switch gs{case 0:goto aX
case 1:goto aY
case 2:goto aZ
case 3:goto a0
default:J=0
}
h:m.G0=I+16
*_i32(a,uint32(c6))=J+c7
goto aV
a0:dk=base.I32_extend16_s(ah)
dl=31
dm=dk>>(uint(dl)%32)
dn=base.I32_extend16_s(ag)
do=dn>>(uint(dl)%32)
J=dk^dm-dm+(dn^do-do)
goto h
aZ:df=base.I32_extend16_s(ah)
dg=31
dh=df>>(uint(dg)%32)
di=base.I32_extend16_s(ag)
dj=di>>(uint(dg)%32)
J=int32(uint32((df^dh-dh+(di^dj-dj))*15)>>3)
goto h
aY:da=base.I32_extend16_s(ah)
db=31
dc=da>>(uint(db)%32)
dd=base.I32_extend16_s(ag)
de=dd>>(uint(db)%32)
J=(da^dc-dc+(dd^de-de))<<2
goto h
aX:gx=Fn29264(m,I+12,gr,l1+116)
a=m.M
J=int32(uint32(gx*gq+256)>>9)
goto h
}
func Fn29840(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,O,i,b,c,w,P,Q,aw,R,S,x,y,z,T,U int32
var A,d,p,B,q,f,ax,ay,az,aA,aB,aC,aD,aE,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,e,C,a7,a8,a9,ba int32
var D,V,W,j,E,F,G,k,bb,r,bc,bd,be,bf,bg,bh int32
var bi,bj,bk,X,Y,Z,aa,s,ab,bl,bm,H,I,l,bn,J int32
var bo,bp,bq,br,bs,bt,ac,ad,K,t,ae,af,ag,bu,bv,bw int32
var bx,ah,by,bz,ai,bA,bB,bC,bD,bE,aj,bF,bG,bH,u,n int32
var bI,ak,al,bJ,am,an,ao,L,ap,g,h,bK,bL,bM,N,bN int32
var bO,bP,bQ,aq,bR,bS,ar,bT,bU,as,bV,bW,at,bX,au,av int32
var bY int32
var o,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd int64
var ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq int64
v=0
O= *_i32(a,uint32(l1))
i= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(l0)+2308)
c=129
*_u8(a,uint32(b)+823)=uint8(c)
*_u8(a,uint32(b)+807)=uint8(c)
*_u8(a,uint32(b)+791)=uint8(c)
*_u8(a,uint32(b)+775)=uint8(c)
*_u8(a,uint32(b)+759)=uint8(c)
*_u8(a,uint32(b)+743)=uint8(c)
*_u8(a,uint32(b)+727)=uint8(c)
*_u8(a,uint32(b)+711)=uint8(c)
*_u8(a,uint32(b)+695)=uint8(c)
*_u8(a,uint32(b)+679)=uint8(c)
*_u8(a,uint32(b)+663)=uint8(c)
*_u8(a,uint32(b)+647)=uint8(c)
*_u8(a,uint32(b)+631)=uint8(c)
*_u8(a,uint32(b)+615)=uint8(c)
*_u8(a,uint32(b)+599)=uint8(c)
*_u8(a,uint32(b)+583)=uint8(c)
*_u8(a,uint32(b+519))=uint8(c)
*_u8(a,uint32(b+487))=uint8(c)
*_u8(a,uint32(b+455))=uint8(c)
*_u8(a,uint32(b+423))=uint8(c)
*_u8(a,uint32(b+391))=uint8(c)
*_u8(a,uint32(b+359))=uint8(c)
*_u8(a,uint32(b+327))=uint8(c)
*_u8(a,uint32(b+295))=uint8(c)
*_u8(a,uint32(b+263))=uint8(c)
*_u8(a,uint32(b+231))=uint8(c)
*_u8(a,uint32(b+199))=uint8(c)
*_u8(a,uint32(b+167))=uint8(c)
*_u8(a,uint32(b+135))=uint8(c)
*_u8(a,uint32(b+103))=uint8(c)
*_u8(a,uint32(b+71))=uint8(c)
*_u8(a,uint32(b+39))=uint8(c)
if v<i{goto g
}
o=9187201950435737471
*_i64(a,uint32(b)+20)=o
*_i64(a,uint32(b)+15)=o
*_i64(a,uint32(b)+7)=o
P=b+551
*_i64(a,uint32(P))=o
Q=127
*_u8(a,uint32(P)+8)=uint8(Q)
*_i64(a,uint32(b)+567)=o
*_u8(a,uint32(b)+575)=uint8(Q)
h:aw= *_i32(a,uint32(l0)+300)
if 0<aw{goto i
}
j:return
g:w=129
*_u8(a,uint32(b)+551)=uint8(w)
*_u8(a,uint32(b)+567)=uint8(w)
*_u8(a,uint32(b)+7)=uint8(w)
goto h
i:R=b+600
S=b+584
x=b+40
if i!=0{goto k
}
y=6
l:if i!=0{goto m
}
z=4
n:T=b+520
U=b+8
A=b+24
d=v
p=v
B=769
o:q= *_i32(a,uint32(l1)+16)
f=q+d*800
if d!=0{goto p
}
q:a6= *_i32(a,uint32(l0)+2296)
e=a6+d<<5
C= *_i32(a,uint32(f)+788)
if base.B2i32(i<=0)==0{goto r
}
a8=int32(*_u8(a,uint32(f)+768))
if a8==0{goto d
}
a9= *_i32(a,uint32(A))
j=a9
e: *_i32(a,uint32(b)+280)=j
*_i32(a,uint32(b)+408)=j
*_i32(a,uint32(b)+152)=j
E=q+B
F=C
G= -32
k=q+p
s:bb=int32(*_u16(a,uint32(G)+uint32(_consts[267])))
r=x+bb
bc=int32(*_u8(a,uint32(E)))
bd= *_i32(a,uint32(bc<<2)+uint32(_consts[268]))
m.T0[bd].(func(*base.Module,int32))(m,r)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
switch int32(uint32(F)>>30)-1{case 0:goto t
case 1:goto u
case 2:goto v
default:}
b:X=2
Y=G+X
if Y!=0{E=E+1
F=F<<(uint(X)%32)
G=Y
k=k+32
goto s
}
if d!=0{goto w
}
Z=y
x:K=Z
f:t= *_i32(a,uint32(f)+792)
ae=int32(*_u8(a,uint32(f)+785))
if ae!=0{goto y
}
af=K
z:ag=af<<2
bu= *_i32(a,uint32(ag)+uint32(_consts[269]))
m.T0[bu].(func(*base.Module,int32))(m,S)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *_i32(a,uint32(ag)+uint32(_consts[269]))
m.T0[bw].(func(*base.Module,int32))(m,R)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if t&255!=0{goto A
}
B:if t&65280!=0{goto C
}
D:bC= *_i32(a,uint32(l0)+304)
if i<bC-1{goto E
}
F:bD= *_i32(a,uint32(l0)+2312)
bE= *_i32(a,uint32(l0)+2324)
aj=bD+d<<4+O<<4*bE
bF= *_i32(a,uint32(l0)+2320)
bG= *_i32(a,uint32(l0)+2316)
bH= *_i32(a,uint32(l0)+2328)
u=0
n=b+72
G:bI= *_i32(a,uint32(l0)+2324)
ak=aj+bI*u
al=n-32
b7= *_i64(a,uint32(al)+8)
*_i64(a,uint32(ak)+8)=b7
b8= *_i64(a,uint32(al))
*_i64(a,uint32(ak))=b8
bJ= *_i32(a,uint32(l0)+2324)
am=aj+bJ*(u+1)
b9= *_i64(a,uint32(n)+8)
*_i64(a,uint32(am)+8)=b9
ca= *_i64(a,uint32(n))
*_i64(a,uint32(am))=ca
an=u+2
if an!=16{u=an
n=n- -64
goto G
}
ao=O<<3*bH
L=3
ap=d<<(uint(L)%32)
g=ao+(bG+ap)
cb= *_i64(a,uint32(b)+584)
*_i64(a,uint32(g))=cb
h=ap+bF+ao
cc= *_i64(a,uint32(b)+600)
*_i64(a,uint32(h))=cc
bK= *_i32(a,uint32(l0)+2328)
cd= *_i64(a,uint32(b)+616)
*_i64(a,uint32(g+bK))=cd
bL= *_i32(a,uint32(l0)+2328)
ce= *_i64(a,uint32(b)+632)
*_i64(a,uint32(h+bL))=ce
bM= *_i32(a,uint32(l0)+2328)
N=1
cf= *_i64(a,uint32(b)+648)
*_i64(a,uint32(g+bM<<(uint(N)%32)))=cf
bN= *_i32(a,uint32(l0)+2328)
cg= *_i64(a,uint32(b)+664)
*_i64(a,uint32(h+bN<<(uint(N)%32)))=cg
bO= *_i32(a,uint32(l0)+2328)
ch= *_i64(a,uint32(b)+680)
*_i64(a,uint32(g+bO*L))=ch
bP= *_i32(a,uint32(l0)+2328)
ci= *_i64(a,uint32(b)+696)
*_i64(a,uint32(h+bP*L))=ci
bQ= *_i32(a,uint32(l0)+2328)
aq=2
cj= *_i64(a,uint32(b)+712)
*_i64(a,uint32(g+bQ<<(uint(aq)%32)))=cj
bR= *_i32(a,uint32(l0)+2328)
ck= *_i64(a,uint32(b)+728)
*_i64(a,uint32(h+bR<<(uint(aq)%32)))=ck
bS= *_i32(a,uint32(l0)+2328)
ar=5
cl= *_i64(a,uint32(b)+744)
*_i64(a,uint32(g+bS*ar))=cl
bT= *_i32(a,uint32(l0)+2328)
cm= *_i64(a,uint32(b)+760)
*_i64(a,uint32(h+bT*ar))=cm
bU= *_i32(a,uint32(l0)+2328)
as=6
cn= *_i64(a,uint32(b)+776)
*_i64(a,uint32(g+bU*as))=cn
bV= *_i32(a,uint32(l0)+2328)
co= *_i64(a,uint32(b)+792)
*_i64(a,uint32(h+bV*as))=co
bW= *_i32(a,uint32(l0)+2328)
at=7
cp= *_i64(a,uint32(b)+808)
*_i64(a,uint32(g+bW*at))=cp
bX= *_i32(a,uint32(l0)+2328)
cq= *_i64(a,uint32(b)+824)
*_i64(a,uint32(h+bX*at))=cq
au=800
av=d+N
bY= *_i32(a,uint32(l0)+300)
if av<bY{d=av
p=p+au
B=B+au
goto o
}
goto j
k:y=5
goto l
m:z=0
goto n
p:ax= *_i32(a,uint32(b+20))
*_i32(a,uint32(b+4))=ax
ay= *_i32(a,uint32(b+52))
*_i32(a,uint32(b+36))=ay
az= *_i32(a,uint32(b+84))
*_i32(a,uint32(b+68))=az
aA= *_i32(a,uint32(b+116))
*_i32(a,uint32(b+100))=aA
aB= *_i32(a,uint32(b+148))
*_i32(a,uint32(b+132))=aB
aC= *_i32(a,uint32(b+180))
*_i32(a,uint32(b+164))=aC
aD= *_i32(a,uint32(b+212))
*_i32(a,uint32(b+196))=aD
aE= *_i32(a,uint32(b+244))
*_i32(a,uint32(b+228))=aE
aF= *_i32(a,uint32(b+276))
*_i32(a,uint32(b+260))=aF
aG= *_i32(a,uint32(b+308))
*_i32(a,uint32(b+292))=aG
aH= *_i32(a,uint32(b+340))
*_i32(a,uint32(b+324))=aH
aI= *_i32(a,uint32(b+372))
*_i32(a,uint32(b+356))=aI
aJ= *_i32(a,uint32(b+404))
*_i32(a,uint32(b+388))=aJ
aK= *_i32(a,uint32(b+436))
*_i32(a,uint32(b+420))=aK
aL= *_i32(a,uint32(b+468))
*_i32(a,uint32(b+452))=aL
aM= *_i32(a,uint32(b+500))
*_i32(a,uint32(b+484))=aM
aN= *_i32(a,uint32(b+532))
*_i32(a,uint32(b+516))=aN
aO= *_i32(a,uint32(b)+556)
*_i32(a,uint32(b)+548)=aO
aP= *_i32(a,uint32(b)+572)
*_i32(a,uint32(b)+564)=aP
aQ= *_i32(a,uint32(b)+588)
*_i32(a,uint32(b)+580)=aQ
aR= *_i32(a,uint32(b)+604)
*_i32(a,uint32(b)+596)=aR
aS= *_i32(a,uint32(b)+620)
*_i32(a,uint32(b)+612)=aS
aT= *_i32(a,uint32(b)+636)
*_i32(a,uint32(b)+628)=aT
aU= *_i32(a,uint32(b)+652)
*_i32(a,uint32(b)+644)=aU
aV= *_i32(a,uint32(b)+668)
*_i32(a,uint32(b)+660)=aV
aW= *_i32(a,uint32(b)+684)
*_i32(a,uint32(b)+676)=aW
aX= *_i32(a,uint32(b)+700)
*_i32(a,uint32(b)+692)=aX
aY= *_i32(a,uint32(b)+716)
*_i32(a,uint32(b)+708)=aY
aZ= *_i32(a,uint32(b)+732)
*_i32(a,uint32(b)+724)=aZ
a0= *_i32(a,uint32(b)+748)
*_i32(a,uint32(b)+740)=a0
a1= *_i32(a,uint32(b)+764)
*_i32(a,uint32(b)+756)=a1
a2= *_i32(a,uint32(b)+780)
*_i32(a,uint32(b)+772)=a2
a3= *_i32(a,uint32(b)+796)
*_i32(a,uint32(b)+788)=a3
a4= *_i32(a,uint32(b)+812)
*_i32(a,uint32(b)+804)=a4
a5= *_i32(a,uint32(b)+828)
*_i32(a,uint32(b)+820)=a5
goto q
d:aa=int32(*_u8(a,uint32(f)+769))
if d!=0{goto H
}
s=y
I:if aa!=0{goto J
}
ab=s
K:bl= *_i32(a,uint32(ab<<2)+uint32(_consts[270]))
m.T0[bl].(func(*base.Module,int32))(m,x)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if C==0{K=s
goto f
}
H= -32
I=C
l=q+p
L:bn=int32(*_u16(a,uint32(H)+uint32(_consts[267])))
J=x+bn
switch int32(uint32(I)>>30)-1{case 0:goto M
case 1:goto N
case 2:goto O
default:}
c:ac=2
ad=H+ac
if ad!=0{H=ad
I=I<<(uint(ac)%32)
l=l+32
goto L
}
K=s
goto f
P:ba= *_i32(a,uint32(l0)+300)
if ba-1<=d{goto Q
}
W= *_i32(a,uint32(e)+32)
*_i32(a,uint32(A))=W
j=W
goto e
r:bZ= *_i64(a,uint32(e)+8)
*_i64(a,uint32(U)+8)=bZ
b0= *_i64(a,uint32(e))
*_i64(a,uint32(U))=b0
b1= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b)+552)=b1
b2= *_i64(a,uint32(e)+24)
*_i64(a,uint32(b)+568)=b2
a7=int32(*_u8(a,uint32(f)+768))
if a7!=0{goto P
}
goto d
Q:D=int32(*_u8(a,uint32(e)+15))
*_i32(a,uint32(A))=D*16843009
V=D|D<<8
j=V|V<<16
goto e
a:return
t:bj= *(*int32)(unsafe.Add(a,_consts[271]))
m.T0[bj].(func(*base.Module,int32,int32))(m,k,r)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto b
u:bh= *(*int32)(unsafe.Add(a,_consts[272]))
m.T0[bh].(func(*base.Module,int32,int32))(m,k,r)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto b
v:bf= *(*int32)(unsafe.Add(a,_consts[273]))
m.T0[bf].(func(*base.Module,int32,int32,int32))(m,k,r,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto b
w:Z=z
goto x
H:s=z
goto I
J:ab=aa
goto K
M:bs= *(*int32)(unsafe.Add(a,_consts[271]))
m.T0[bs].(func(*base.Module,int32,int32))(m,l,J)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto c
N:bq= *(*int32)(unsafe.Add(a,_consts[272]))
m.T0[bq].(func(*base.Module,int32,int32))(m,l,J)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto c
O:bo= *(*int32)(unsafe.Add(a,_consts[273]))
m.T0[bo].(func(*base.Module,int32,int32,int32))(m,l,J,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto c
y:af=ae
goto z
A:if t&170!=0{goto R
}
ah=28238412
S:by= *_i32(a,uint32(ah))
m.T0[by].(func(*base.Module,int32,int32))(m,f+512,S)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto B
R:ah=28238404
goto S
C:if t&43520!=0{goto T
}
ai=28238412
U:bA= *_i32(a,uint32(ai))
m.T0[bA].(func(*base.Module,int32,int32))(m,f+640,R)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto D
T:ai=28238404
goto U
E:b3= *_i64(a,uint32(T)+8)
*_i64(a,uint32(e)+8)=b3
b4= *_i64(a,uint32(T))
*_i64(a,uint32(e))=b4
b5= *_i64(a,uint32(b)+808)
*_i64(a,uint32(e)+16)=b5
b6= *_i64(a,uint32(b)+824)
*_i64(a,uint32(e)+24)=b6
goto F
}
func Fn31139(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var u,b3,b4,b5,b,aA,b6,aB,b7,b8,Q,D,aC,aD,R,b9 int32
var aE,ca,cb,aF,cc,i,E,aG,S,c,cd,ce,cf,aH,T,cg int32
var U,ch,V,aI,ci,cj,W,ck,p,cl,cm,cn,co,X,cp,cq int32
var aJ,cr,aK,Y,cs,aL,aM,j,ct,cu,cv,aN,aO,cw,Z,aP int32
var g,cx,cy,aQ,k,aR,aS,aT,aa,q,ab,v,aU,ac,aV,aW int32
var F,G,aX,aY,cz,cA,cB,cC,cD,w,x,cE,aZ,a0,ad,r int32
var ae,y,a1,af,a2,a3,H,I,a4,a5,cF,cG,cH,a6,cI,cJ int32
var a7,cK,cL,cM,cN,cO,cP,a8,ag,J,cQ,cR,a9,ah,K,ba int32
var h,bb,ai,aj,ak,bc,bd,be,al,bf,am,bg,cS,cT,cU,bh int32
var bi,bj,bk,cV,cW,cX,bl,cY,cZ,c0,z,an,bm,c1,c2,bn int32
var c3,c4,bo,bp,c5,ao,c6,c7,bq,c8,L,ap,c9,br,da,db int32
var dc,l,n,o,bs,bt,bu,bv,bw,aq,ar,as,dd,de,bx,by int32
var bz,bA,s,t,bB,bC,bD,df,d,bE,dg,bF,dh,bG,di,bH int32
var dj,dk,dl,dm,dn,bI,do,dp,dq,bJ,bK,dr,at,ds,dt,bL int32
var au,bM,A,B,bN,bO,av,bP,aw,N,bQ,bR,du,ax,bS,bT int32
var ay,bU,dv,dw,dx,bV,O,dy,dz,bW,dA,dB,dC,dD,e,dE int32
var dF,dG,dH,dI,dJ,dK,dL,dM,bX,dN,dO,dP,C,dQ,bY,az int32
var dR,bZ,dS,b0,dT,dU,dV,dW,dX,P,b1,b2,dY,dZ,f int32
var d0,d1,d2,d3,d4,d5,d6 int64
u=0
b3=m.G0
b4=m.G4
if b3-b4<65536{goto v
}
b5=m.G0
b=b5-304
m.G0=b
aA=1
*_i32(a,uint32(l1))=aA
*_i32(a,uint32(l1)+504)=0
b6= *_i32(a,uint32(l1)+96)
aB=Fn30793(m,b6,8559681,aA)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_i32(a,uint32(l1)+488)=aB
b8= *_i32(a,uint32(l1)+96)
Q= *_i32(a,uint32(b8)+4)
D=0
if Q==D{i=D
goto i
}
aC= *_i32(a,uint32(Q)+16)
if aC==0{i=D
goto i
}
aD=Q+20
R=aD
w:b9= *_i32(a,uint32(R))
aE= *_i32(a,uint32(b9))
ca= *_i32(a,uint32(aE)+8)
cb=Fn37990(m,ca,8424998)
a=m.M
if cb!=0{goto x
}
cc= *_i32(a,uint32(aE)+20)
i=cc
i: *_i32(a,uint32(l1)+492)=i
if i==0{goto y
}
E= *_i32(a,uint32(l1)+100)
aG=b+4
S=0
base.MemoryFill(m,aG,S,int32(288))
*_i64(a,uint32(l1)+496)=0
c= *_i32(a,uint32(l1)+104)
cd= *_i32(a,uint32(i)+4)
ce= *_i32(a,uint32(cd))
m.T0[ce].(func(*base.Module,int32,int32,int32,int32))(m,aG,S,S,E)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i64(a,uint32(b)+80)=0
*_i32(a,uint32(b)+76)=c
aH=0
*_u8(a,uint32(b)+88)=uint8(aH)
T=Fn30803(m,c,aH)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(b)+292)=T
if T!=0{j=T
goto d
}
U=Fn30819(m,c,17)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(b)+292)=U
if U!=0{j=U
goto d
}
V= *_i32(a,uint32(c)+32)
d0= *_i64(a,uint32(V))
d1= *_i64(a,uint32(V+8))
d2=int64(*_u8(a,uint32(V+16)))
if d0^8462919203430605093|(d1^7957656468079596645)|(d2^116)!=0{goto z
}
Fn30821(m,c)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
W=Fn30803(m,c,0)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i32(a,uint32(b)+292)=W
if W!=0{j=W
goto d
}
p= *_i32(a,uint32(c)+4)
cl= *_i32(a,uint32(c)+20)
if cl==0{goto A
}
aJ=Fn30775(m,E,p,b+292)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
*_i32(a,uint32(b)+80)=aJ
aK= *_i32(a,uint32(b)+292)
if aK!=0{j=aK
goto d
}
Y=Fn30801(m,c,aJ,p)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
*_i32(a,uint32(b)+292)=Y
if Y!=0{j=Y
goto d
}
*_i32(a,uint32(b)+84)=p
aL=p
B:aM= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+8)=aM
Z=aM
aP=aL
C: *_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+4)=Z
g=Z+aP
*_i32(a,uint32(b)+12)=g
cx= *_i32(a,uint32(b)+32)
m.T0[cx].(func(*base.Module,int32))(m,b+4)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
aQ= *_i32(a,uint32(b)+4)
if uint32(aQ)<uint32(g){goto D
}
E:bp= *_i32(a,uint32(b)+16)
if bp!=0{d=bp
goto b
}
c5=int32(*_u8(a,uint32(l1)+437))
if c5!=42{d=2
goto b
}
ao= *_i32(a,uint32(b)+144)
*_i32(a,uint32(l1)+420)=ao
c6= *_i32(a,uint32(b)+196)
*_i32(a,uint32(l1)+396)=c6
d3= *_i64(a,uint32(b)+216)
*_i64(a,uint32(l1)+428)=d3
c7= *_i32(a,uint32(b)+148)
*_i32(a,uint32(l1)+400)=c7
bq= *_i32(a,uint32(b)+168)
*_i32(a,uint32(l1)+424)=bq
c8= *_i32(a,uint32(b)+208)
L=0
*_i32(a,uint32(b)+208)=L
*_i32(a,uint32(b)+148)=L
*_i32(a,uint32(b)+168)=L
if c8!=0{goto F
}
ap=3
G:c9= *_i32(a,uint32(l1)+368)
if c9!=1{d=ap
goto b
}
br= *_i32(a,uint32(b)+112)
if 0<br{goto H
}
bC=u
bD=u
I: *_i32(a,uint32(l1)+380)=bC
*_i32(a,uint32(l1)+376)=bD
df= *_i32(a,uint32(b)+92)
*_i32(a,uint32(l1)+372)=df
d=ap
b:bE= *_i32(a,uint32(b)+140)
if bE!=0{goto J
}
K:bF= *_i32(a,uint32(b)+240)
if bF!=0{goto L
}
M:bG= *_i32(a,uint32(b)+192)
if bG!=0{goto N
}
O:bH= *_i32(a,uint32(b)+288)
if bH!=0{goto P
}
Q:dk=int32(*_u8(a,uint32(b)+88))
if dk==0{goto R
}
S:bI= *_i32(a,uint32(b)+28)
if bI!=0{goto T
}
U:if d!=0{goto V
}
bJ=0
if l2<bJ{f=bJ
goto c
}
if l2&65535!=0{goto W
}
bK=0
*_i32(a,uint32(l1)+36)=bK
*_i32(a,uint32(l1)+4)=bK
*_i32(a,uint32(l1)+24)=8682731
dr= *_i32(a,uint32(l1)+420)
*_i32(a,uint32(l1)+16)=dr
at= *_i32(a,uint32(l1)+144)
*_i32(a,uint32(l1)+20)=at
ds= *_i32(a,uint32(l1)+8)
dt=int32(*_u8(a,uint32(l1)+156))
if dt!=0{goto X
}
bL=529
Y: *_i32(a,uint32(l1)+8)=ds|bL|2048
if at!=0{goto Z
}
bR= *_i32(a,uint32(l1)+364)
if bR==0{goto e
}
*_i32(a,uint32(l1)+20)=bR
e: *_i64(a,uint32(l1)+28)=0
*_i32(a,uint32(b)+4)=9
du= *_i32(a,uint32(l1)+96)
ax= *_i32(a,uint32(du)+4)
if ax==0{goto aa
}
bS= *_i32(a,uint32(ax)+16)
if bS==0{goto ab
}
bT=ax+20
ay=bT
ac:bU= *_i32(a,uint32(ay))
dv= *_i32(a,uint32(bU))
dw= *_i32(a,uint32(dv)+8)
dx=Fn37990(m,dw,8914679)
a=m.M
if dx==0{goto ad
}
bV=ay+4
if uint32(bV)<uint32(bT+bS<<2){ay=bV
goto ac
}
O=0
j: *_i32(a,uint32(b)+24)=O
d4= *_i64(a,uint32(l1)+496)
*_i64(a,uint32(b)+8)=d4
if l3!=0{goto ae
}
af:dy= *_i32(a,uint32(l1)+96)
dz= *_i32(a,uint32(dy)+4)
bW=Fn30767(m,dz,b+4,0,l1+504,1)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if bW!=0{f=bW
goto c
}
dB= *_i32(a,uint32(l1)+504)
dC= *_i32(a,uint32(dB)+88)
Fn30776(m,dC)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
e= *_i32(a,uint32(l1)+504)
d5= *_i64(a,uint32(e)+52)
*_i64(a,uint32(l1)+52)=d5
d6= *_i64(a,uint32(e)+60)
*_i64(a,uint32(l1)+60)=d6
dE=int32(*_u16(a,uint32(l1)+158))
*_u16(a,uint32(l1)+80)=uint16(dE)
dF=int32(*_u16(a,uint32(e)+76))
*_u16(a,uint32(l1)+76)=uint16(dF)
dG=int32(*_u16(a,uint32(e)+78))
*_u16(a,uint32(l1)+78)=uint16(dG)
dH=int32(*_u16(a,uint32(e)+68))
*_u16(a,uint32(l1)+68)=uint16(dH)
dI=int32(*_u16(a,uint32(e)+70))
*_u16(a,uint32(l1)+70)=uint16(dI)
dJ=int32(*_u16(a,uint32(e)+72))
*_u16(a,uint32(l1)+72)=uint16(dJ)
dK=int32(*_u16(a,uint32(e)+74))
*_u16(a,uint32(l1)+74)=uint16(dK)
dL=int32(*_u16(a,uint32(l1)+160))
*_u16(a,uint32(l1)+82)=uint16(dL)
dM= *_i32(a,uint32(l1)+152)
bX=base.B2i32(dM!=0)
*_i32(a,uint32(l1)+12)=bX
dN=int32(*_u8(a,uint32(e)+12))
if dN&2!=0{goto ag
}
ah:dO=int32(*_u8(a,uint32(e)+8))
if dO&32!=0{goto ai
}
aj:if aB==0{goto ak
}
*_i32(a,uint32(b)+4)=l1
*_i64(a,uint32(b)+8)=281489831782755
C= *_i32(a,uint32(i)+32)
dQ= *_i32(a,uint32(C)+12)
bY=0
az=Fn30787(m,dQ,bY,b+4,bY)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
if az==0{goto o
}
bZ=az&255
if bZ==163{goto o
}
if bZ!=7{f=az
goto c
}
o:dS=7
*_u16(a,uint32(b)+12)=uint16(dS)
b0=0
dT= *_i32(a,uint32(l1)+368)
switch dT-1{case 0:goto al
case 1:goto am
case 2:goto an
case 3:goto ao
default:f=b0
}
c:m.G0=b+304
return f
v:base.Wasm_trap_unreachable()
for{}
a:return 0
x:aF=R+4
if uint32(aF)<uint32(aD+aC<<2){R=aF
goto w
}
i=D
goto i
y:f=11
goto c
d:ct=int32(*_u8(a,uint32(b)+88))
if ct!=0{d=j
goto b
}
cu= *_i32(a,uint32(b)+80)
Fn30730(m,E,cu)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
aN=0
*_i32(a,uint32(b)+80)=aN
aO= *_i32(a,uint32(b)+292)
if aO!=0{d=aO
goto b
}
cw= *_i32(a,uint32(b)+84)
Z=aN
aP=cw
goto C
z:aI=2
*_i32(a,uint32(b)+292)=aI
Fn30821(m,c)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
j=aI
goto d
A:cm=1
*_u8(a,uint32(b)+88)=uint8(cm)
*_i32(a,uint32(b)+84)=p
cn= *_i32(a,uint32(c))
co= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+80)=cn+co
X=Fn30804(m,c,p)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
*_i32(a,uint32(b)+292)=X
if X!=0{j=X
goto d
}
cq= *_i32(a,uint32(b)+84)
aL=cq
goto B
D:k=aQ
ap:aR=int32(*_u8(a,uint32(k)))
if aR!=70{goto p
}
if uint32(g)<=uint32(k+25){goto p
}
aS=8401612
aT=int32(*_u8(a,uint32(k)))
if aT==0{goto aq
}
aa=k+1
q=aS
ab=12
v=aT
ar:aU=int32(*_u8(a,uint32(q)))
if v!=aU{F=q
G=v
goto k
}
if aU==0{F=q
G=v
goto k
}
if ab==0{F=q
G=v
goto k
}
ac=1
aV=q+ac
aW=int32(*_u8(a,uint32(aa)))
if aW!=0{aa=aa+ac
q=aV
ab=ab-ac
v=aW
goto ar
}
F=aV
G=0
k:aX=F
aY=G
as:cz=int32(*_u8(a,uint32(aX)))
if aY-cz!=0{goto l
}
cA= *_i32(a,uint32(b)+36)
m.T0[cA].(func(*base.Module,int32))(m,b+4)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC= *_i32(a,uint32(b)+32)
m.T0[cC].(func(*base.Module,int32))(m,b+4)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
w= *_i32(a,uint32(b)+4)
if uint32(g)<=uint32(w){ag=w
goto q
}
x=w
at:cE=int32(*_u8(a,uint32(x)))
if cE!=107{goto r
}
if uint32(g)<=uint32(x+5){goto r
}
aZ=8708055
a0=int32(*_u8(a,uint32(x)))
if a0==0{goto au
}
ad=x+1
r=aZ
ae=4
y=a0
av:a1=int32(*_u8(a,uint32(r)))
if y!=a1{H=r
I=y
goto m
}
if a1==0{H=r
I=y
goto m
}
if ae==0{H=r
I=y
goto m
}
af=1
a2=r+af
a3=int32(*_u8(a,uint32(ad)))
if a3!=0{ad=ad+af
r=a2
ae=ae-af
y=a3
goto av
}
H=a2
I=0
m:a4=H
a5=I
aw:cF=int32(*_u8(a,uint32(a4)))
if a5-cF==0{goto ax
}
r:cG= *_i32(a,uint32(b)+36)
m.T0[cG].(func(*base.Module,int32))(m,b+4)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
a6= *_i32(a,uint32(b)+16)
if a6!=0{d=a6
goto b
}
cI= *_i32(a,uint32(b)+32)
m.T0[cI].(func(*base.Module,int32))(m,b+4)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
a7= *_i32(a,uint32(b)+4)
if uint32(a7)<uint32(g){x=a7
goto at
}
ag=w
q: *_i32(a,uint32(b)+4)=ag
f:c3= *_i32(a,uint32(b)+32)
m.T0[c3].(func(*base.Module,int32))(m,b+4)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
bo= *_i32(a,uint32(b)+4)
if uint32(bo)<uint32(g){k=bo
goto ap
}
goto E
l:c1= *_i32(a,uint32(b)+36)
m.T0[c1].(func(*base.Module,int32))(m,b+4)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
bn= *_i32(a,uint32(b)+16)
if bn!=0{d=bn
goto b
}
goto f
p:if aR!=47{goto l
}
if uint32(g)<=uint32(k+2){goto l
}
J=k+1
*_i32(a,uint32(b)+4)=J
cQ= *_i32(a,uint32(b)+36)
m.T0[cQ].(func(*base.Module,int32))(m,b+4)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
a9= *_i32(a,uint32(b)+16)
if a9!=0{d=a9
goto b
}
ah= *_i32(a,uint32(b)+4)
if ah==J{goto f
}
K=ah-J
if 21<uint32(K){goto f
}
if uint32(g)<=uint32(ah){goto f
}
ba=7
h=25735952
ay:bb= *_i32(a,uint32(h)+4)
if bb!=0{goto az
}
an=h
aA:bm= *_i32(a,uint32(an))
if bm!=0{ba=bm
h=an
goto ay
}
goto f
aq:aX=aS
aY=0
goto as
ax:cK= *_i32(a,uint32(b)+36)
m.T0[cK].(func(*base.Module,int32))(m,b+4)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM= *_i32(a,uint32(b)+60)
m.T0[cM].(func(*base.Module,int32,int32))(m,b+4,b+292)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO= *_i32(a,uint32(b)+4)
cP= *_i32(a,uint32(b)+300)
if cP==3{goto aB
}
a8=w
aC:ag=a8
goto q
au:a4=aZ
a5=0
goto aw
aB:a8=cO
goto aC
az:if ba!=K{goto s
}
ai=0
if K==ai{am=ai
goto t
}
aj=J
ak=bb
bc=K
aD:bd=int32(*_u8(a,uint32(aj)))
be=int32(*_u8(a,uint32(ak)))
if bd==be{goto aE
}
am=bd-be
t:if am!=0{goto s
}
bg= *_i32(a,uint32(h)+12)
if bg==11{goto aF
}
bh= *_i32(a,uint32(h)+8)
if bh==3{goto aG
}
bi=132
aH:if bh==6{goto aI
}
bj=bi
aJ: *_i32(a,uint32(b)+292)=l1+bj
if uint32(bg-9)<=1{goto aK
}
bl=0
cY= *_i32(a,uint32(b)+68)
cZ=m.T0[cY].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+4,h,b+292,bl,bl)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
z=cZ
u: *_i32(a,uint32(b)+16)=z
if z==0{goto f
}
d=z
goto b
s:an=h+40
goto aA
aE:al=1
bf=bc-al
if bf!=0{aj=aj+al
ak=ak+al
bc=bf
goto aD
}
am=ai
goto t
aF:cS= *_i32(a,uint32(h)+16)
m.T0[cS].(func(*base.Module,int32,int32))(m,l1,b+4)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU= *_i32(a,uint32(b)+16)
z=cU
goto u
aG:bi=164
goto aH
aI:bj=464
goto aJ
aK:bk=0
cV= *_i32(a,uint32(b)+72)
cW=m.T0[cV].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+4,h,b+292,bk,bk)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
z=cW
goto u
F:ap=L
goto G
H:da= *_i32(a,uint32(l1)+388)
db= *_i32(a,uint32(l1)+384)
dc= *_i32(a,uint32(b)+116)
l=u
n=u
o=u
aL:bs=db+l<<1
bt=0
*_u16(a,uint32(bs))=uint16(bt)
bu=l<<2
bv= *_i32(a,uint32(dc+bu))
bw=bu+da
*_i32(a,uint32(bw))=8867835
if bv==bt{s=n
t=o
goto g
}
if ao<=0{s=n
t=o
goto g
}
aq=bq
ar=0
aM:as= *_i32(a,uint32(aq))
dd=Fn37990(m,bv,as)
a=m.M
if dd==0{goto aN
}
bA=ar+1
if ao!=bA{aq=aq+4
ar=bA
goto aM
}
s=n
t=o
g:bB=l+1
if bB!=br{l=bB
n=s
o=t
goto aL
}
bC=s
bD=t
goto I
aN: *_i32(a,uint32(bw))=as
*_u16(a,uint32(bs))=uint16(ar)
de=Fn37990(m,8867835,as)
a=m.M
if de==0{s=n
t=o
goto g
}
bx=l+1
if bx<n{goto aO
}
by=bx
aP:if l<o{goto aQ
}
bz=o
aR:s=by
t=bz
goto g
aO:by=n
goto aP
aQ:bz=l
goto aR
J:m.T0[bE].(func(*base.Module,int32))(m,b+96)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto K
L:m.T0[bF].(func(*base.Module,int32))(m,b+196)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
goto M
N:m.T0[bG].(func(*base.Module,int32))(m,b+148)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
goto O
P:m.T0[bH].(func(*base.Module,int32))(m,b+244)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
goto Q
R:dl= *_i32(a,uint32(b)+20)
dm= *_i32(a,uint32(b)+80)
Fn30730(m,dl,dm)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
*_i32(a,uint32(b)+80)=0
goto S
T:m.T0[bI].(func(*base.Module,int32))(m,b+4)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto U
V:dp= *_i32(a,uint32(l1)+496)
Fn30730(m,E,dp)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
*_i64(a,uint32(l1)+496)=0
f=d
goto c
W:f=6
goto c
X:bL=533
goto Y
Z:au= *_i32(a,uint32(l1)+140)
if au==0{goto e
}
bM=int32(*_u8(a,uint32(au)))
if bM==0{goto e
}
A=at
B=au
bN=bM
aS:bO=bN&255
av=int32(*_u8(a,uint32(A)))
if bO==av{goto aT
}
switch bO-32{case 0,13:goto aU
default:}
switch av-32{case 0,13:goto aV
case 1,2,3,4,5,6,7,8,9,10,11,12:goto e
default:}
if av!=0{goto e
}
*_i32(a,uint32(l1)+24)=B
goto e
n:bQ=int32(*_u8(a,uint32(N)))
if bQ!=0{A=aw
B=N
bN=bQ
goto aS
}
goto e
aT:bP=1
aw=A+bP
N=B+bP
goto n
aU:aw=A
N=B+1
goto n
aV:aw=A+1
N=B
goto n
aa:O=0
goto j
ab:O=0
goto j
ad:O=bU
goto j
ae: *_i32(a,uint32(b)+32)=l4
*_i32(a,uint32(b)+28)=l3
*_i32(a,uint32(b)+4)=25
goto af
ag: *_i32(a,uint32(l1)+12)=bX|2
goto ah
ai:dP= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=dP|32
goto aj
ak:f=0
goto c
h:b1= *_i32(a,uint32(P))
if b1==0{f=b0
goto c
}
b2=0
dY=Fn30787(m,b1,b2,b+4,b2)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
f=dY
goto c
an:dX=3
*_u16(a,uint32(b)+14)=uint16(dX)
*_i32(a,uint32(b)+8)=1818326065
P=C+12
goto h
al:dW=2
*_u16(a,uint32(b)+14)=uint16(dW)
*_i32(a,uint32(b)+8)=1094992451
P=C+8
goto h
ao:dV=1
*_u16(a,uint32(b)+14)=uint16(dV)
*_i32(a,uint32(b)+8)=1094992453
P=C+4
goto h
am:dU=0
*_u16(a,uint32(b)+14)=uint16(dU)
*_i32(a,uint32(b)+8)=1094995778
P=C
goto h
}
func Fn34569(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var bc,aL,aa,bd,be,I,dG,dH,bf,dI,bg,bh,bi,bj,aM,bk int32
var bl,ab,bm,l,r,dJ,dK,dL,dM,dN,dO,dP,ac,ad,s,dQ int32
var dR,dS,dT,aN,ae,bn,aO,bo,dU,bp,dV,dW,bq,br,dX,n int32
var e,bs,d,c,t,u,bt,bu,dY,dZ,bv,bw,J,bx,v,d0 int32
var d1,af,d2,by,d3,bz,bA,aP,bB,bC,d4,aQ,bD,bE,d5,bF int32
var d6,bG,d7,bH,bI,bJ,bK,K,L,b,f,d8,d9,bL,w,ea int32
var bM,eb,ec,bN,bO,bP,ag,ed,ee,ef,eg,bQ,eh,ah,ai,bR int32
var ei,bS,ej,bT,ek,el,aj,em,en,eo,aR,ep,eq,er,es,bU int32
var et,eu,ev,bV,x,ew,bW,ex,ey,bX,bY,bZ,ak,ez,eA,eB int32
var eC,b0,eD,al,am,b1,eE,b2,eF,b3,eG,eH,an,eI,eJ,b4 int32
var eK,b5,b6,eL,eM,eN,eO,b7,y,eP,b8,eQ,eR,b9,ca,cb int32
var ao,eS,eT,eU,eV,cc,eW,ap,aq,cd,eX,ce,eY,cf,eZ,e0 int32
var ar,cg,N,ch,e1,e2,ci,O,P,e3,e4,as,e5,cj,e6,ck int32
var cl,aS,cm,cn,e7,aT,co,cp,e8,cq,e9,cr,fa,cs,fb,at int32
var au,ct,fc,cu,z,cv,fd,fe,ff,fg,aU,av,fh,fi,Q,aV int32
var cw,cx,cy,A,fj,cz,fk,fl,cA,cB,cC,aw,fm,fn,fo,fp int32
var cD,fq,ax,ay,cE,fr,cF,fs,cG,ft,fu,az,aW,cH,fv,fw int32
var cI,fx,fy,cJ,fz,fA,fB,fC,fD,cK,R,cL,g,fE,fF,cM int32
var B,fG,fH,fI,fJ,fK,fL,fM,aA,S,fN,aX,fO,C,fP,fQ int32
var cN,D,fR,fS,E,fT,fU,fV,fW,fX,fY,aB,fZ,o,cO,cP int32
var f0,f1,f2,f3,cQ,cR,cS,cT,cU,f4,T,aY,cV,p,cW,aC int32
var U,cX,f5,f6,cY,f7,F,cZ,c0,V,f8,f9,aD,ga,c1,gb int32
var c2,c3,aZ,c4,c5,gc,a0,c6,c7,gd,c8,ge,c9,gf,a1,gg int32
var aE,W,aF,gh,G,da,db,gi,gj,gk,h,gl,gm,gn,aG,X int32
var dc,gp,gq,dd,gr,H,de,df,Y,gs,gt,aH,gu,dg,gv,dh int32
var di,a2,dj,dk,gw,a3,dl,dm,gx,dn,gy,do,gz,dp,dq,gA int32
var dr,a4,gB,a5,Z,a6,gC,ds,aI,a7,gD,gE,gF,gG,i,gH int32
var gI,gJ,gK,gL,gM,dt,a8,gN,gO,du,gP,a9,dv,dw,ba,bb int32
var gQ,gR,dx,dy,dz,dA,dB,dC,gS,gT,gU,dD,aJ,j,k,aK int32
var dE,q,dF,gV,gW int32
_,_,_=dG,gL,gV
bc=int32(*_u16(a,uint32(l0)+6))
if l2!=0{n=l1
e=l2
goto k
}
aL=0
ab:aa=aL+2
bd=int32(*_u16(a,uint32(l1+aL)))
if bd==0{goto ac
}
if uint32(bd)<uint32(bc){aL=aa
goto ab
}
ac:be=l1+aa
I=be-2
if l4==0{goto N
}
if aa==2{goto N
}
dG=Fn34550(m,l5,l1,I,l6)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
N:bf=0
dI= *_i32(a,uint32(l6))
if bf<dI{q=bf
goto e
}
bg=0
bh=int32(*_u16(a,uint32(I)))
if bh==bg{bl=I
goto ad
}
bi=I
bj=bh
ae:if bj==0{goto af
}
aM=bi+2
bk=int32(*_u16(a,uint32(aM)))
if bk!=bg{bi=aM
bj=bk
goto ae
}
bl=aM
ad:ab=bl
ag:if aa==2{n=l1
e=ab
goto k
}
bm=be-4
l=int32(*_u16(a,uint32(bm)))
if l&-1024==55296{goto ah
}
r= *_i32(a,uint32(l0)+32)
dJ= *_i32(a,uint32(r)+4)
if uint32(l)<=65535{goto ai
}
if uint32(l)<=1114111{goto aj
}
dP= *_i32(a,uint32(r)+12)
ac=dP-1
l:ad=1
s=int32(*_u16(a,uint32(dJ+ac<<(uint(ad)%32))))
if s&ad==0{goto ak
}
if l3==0{aN=ad
goto m
}
if s==1{aN=ad
goto m
}
dQ=int32(*_u16(a,uint32(l0)+22))
if uint32(s)<uint32(dQ){goto O
}
dR=int32(*_u16(a,uint32(l0)+26))
if uint32(dR)<=uint32(s){goto O
}
ae=base.B2i32(uint32(s&6)<3)
n:if ae!=0{goto al
}
bn= *_i32(a,uint32(l5)+16)
aO= *_i32(a,uint32(l5)+8)
if 3<=bn-aO{goto am
}
*_i32(a,uint32(l5)+16)=aO
bp= *_i32(a,uint32(l5)+4)
dV= *_i32(a,uint32(bp)+12)
dW=int32(*_u16(a,uint32(bp)+4))
if dW&2!=0{goto an
}
bq=dV
ao: *_i32(a,uint32(l5)+20)=bq
br=aO
ap: *_i32(a,uint32(l5)+12)=br
dX=0
*_u8(a,uint32(l5)+24)=uint8(dX)
n=bm
e=ab
k:if n==e{goto aq
}
bs=n
d=n
ar:c=bs
as:t=int32(*_u16(a,uint32(c)))
if uint32(bc)<=uint32(t){goto at
}
au:K=c+2
o:if e!=K{c=K
goto as
}
aK=d
P:dE=1
if l4==0{q=dE
goto e
}
if e!=aK{dF=aK
goto Q
}
q=dE
e:return q
b:return 1
Q:gV=Fn34550(m,l5,dF,e,l6)
a=m.M
gW=m.ExcPending
if gW==0{goto b
}
a:return 0
af:ab=0
goto ag
ah:ae=1
goto n
ai:dK= *_i32(a,uint32(r))
dL=int32(*_u16(a,uint32(dK+int32(uint32(l)>>5)&134217726)))
ac=dL+l&63
goto l
aj:dM= *_i32(a,uint32(r)+16)
if!(dM<=l){dO=Fn35190(m,r,l)
a=m.M
ac=dO
goto l
}
dN= *_i32(a,uint32(r)+12)
ac=dN-2
goto l
ak:ae=0
goto n
m:ae=aN
goto n
O:dS= *_i32(a,uint32(l0)+36)
dT=int32(*_u16(a,uint32(dS+s&65534)))
aN=base.B2i32(uint32(dT)<512)
goto m
al:n=I
e=ab
goto k
am:bo=bn-2
*_i32(a,uint32(l5)+16)=bo
dU= *_i32(a,uint32(l5)+20)
*_i32(a,uint32(l5)+20)=dU+1
br=bo
goto ap
an:bq=29
goto ao
aq:aK=n
goto P
av:aK=k
goto P
R:d8=int32(*_u16(a,uint32(l0)+26))
if uint32(f)<uint32(d8){goto aw
}
if f!=65024{goto S
}
if c==d{goto S
}
Q=c-2
aV=int32(*_u16(a,uint32(Q)))
if uint32(L)<=4518{goto ax
}
cJ=aV-44032
fz=base.I32_rem_u_s(cJ&65535,int32(28))
if 11171<uint32(cJ){h=b
goto c
}
if fz!=0{h=b
goto c
}
if l4==0{goto ay
}
if Q!=d{goto az
}
aA:fC=Fn34549(m,l5,(L+aV-4519)&65535,0,l6)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
if fC==0{goto b
}
j=b
k=b
f:if j!=e{bs=j
d=k
goto ar
}
goto av
aB:J=c+2
if t&64512!=55296{L=t
b=J
f=bv
goto R
}
if e==J{K=J
goto o
}
bx=int32(*_u16(a,uint32(J)))
if bx&64512!=56320{K=J
goto o
}
v=t<<10+bx-56613888
d0= *_i32(a,uint32(u)+16)
if d0<=v{goto aC
}
af= *_i32(a,uint32(u))
d2=int32(*_u8(a,uint32(u)+22))
if d2!=0{goto aD
}
by=2040
aE:d3=int32(*_u16(a,uint32(af+v>>14<<1+by)))
bz=int32(*_i16(a,uint32(af+int32(uint32(v)>>8)&62+d3<<1)))
bA=bz&65535
aP=int32(uint32(v)>>4)
bB=aP&31
if 0<=bz{goto aF
}
aQ=1
bD=2
bE=af+bA&32767<<(uint(aQ)%32)+aP&24<<(uint(aQ)%32)+int32(uint32(bB)>>(uint(bD)%32))&6
d5=int32(*_u16(a,uint32(bE)))
bF=aP&7<<(uint(aQ)%32)
d6=int32(*_u16(a,uint32(bE+bF)+2))
bG=d5<<(uint(bF+bD)%32)&196608|d6
aG:d7=int32(*_u16(a,uint32(l0)+14))
bH=bG+v&15
bI=d7
aH:bJ=c+4
bK=int32(*_u16(a,uint32(bt+bH<<1)))
if uint32(bI&65535)<=uint32(bK){L=v
b=bJ
f=bK
goto R
}
K=bJ
goto o
at:u= *_i32(a,uint32(l0)+32)
bt= *_i32(a,uint32(u)+4)
bu=1
dY= *_i32(a,uint32(u))
dZ=int32(*_u16(a,uint32(dY+int32(uint32(t)>>5)&2046)))
bv=int32(*_u16(a,uint32(bt+t&63<<(uint(bu)%32)+dZ<<(uint(bu)%32))))
bw=int32(*_u16(a,uint32(l0)+14))
if uint32(bw)<=uint32(bv){goto aB
}
goto au
aC:d1= *_i32(a,uint32(u)+12)
bH=d1-2
bI=bw
goto aH
aD:by=128
goto aE
aF:bC=1
d4=int32(*_u16(a,uint32(af+bB<<(uint(bC)%32)+bA<<(uint(bC)%32))))
bG=d4
goto aG
p:j=aJ
k=aJ
goto f
i:if l4==0{goto T
}
if i==d{goto T
}
gH=Fn34550(m,l5,d,i,l6)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
if gH==0{goto b
}
T:gJ= *_i32(a,uint32(l5)+8)
gK= *_i32(a,uint32(l5)+16)
gL=Fn34563(m,l0,i,h,0,l3,l5,l6)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
dt=1
a8=Fn34563(m,l0,h,e,dt,l3,l5,l6)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
gO= *_i32(a,uint32(l6))
if 0<gO{q=dt
goto e
}
Fn34568(m,l0,l5,(gK-gJ)>>1,l3)
a=m.M
if l4!=0{aJ=a8
goto p
}
du=0
gP= *_i32(a,uint32(l5)+16)
a9= *_i32(a,uint32(l5)+8)
dv=gP-a9
if dv!=a8-i{q=du
goto e
}
dw=dv>>1
if 0<dw{goto aI
}
aJ:dA=0
aK:if dA!=0{q=du
goto e
}
dB= *_i32(a,uint32(l5)+8)
*_i32(a,uint32(l5)+16)=dB
*_i32(a,uint32(l5)+12)=dB
dC= *_i32(a,uint32(l5)+4)
gS= *_i32(a,uint32(dC)+12)
gT=int32(*_u16(a,uint32(dC)+4))
gU=0
*_u8(a,uint32(l5)+24)=uint8(gU)
if gT&2!=0{goto aL
}
dD=gS
aM: *_i32(a,uint32(l5)+20)=dD
aJ=a8
goto p
d:i=c
goto i
q:gC= *_i32(a,uint32(a5)+4)
ds=1
aI=int32(*_u16(a,uint32(gC+a6<<(uint(ds)%32))))
if aI&ds==0{i=Z
goto i
}
if l3==0{goto d
}
a7=aI&65535
if a7==1{goto d
}
gD=int32(*_u16(a,uint32(l0)+22))
if uint32(gD)<=uint32(a7){goto aN
}
aO:gF= *_i32(a,uint32(l0)+36)
gG=int32(*_u16(a,uint32(gF+aI&65534)))
if uint32(gG)<512{goto d
}
i=Z
goto i
U:gB= *_i32(a,uint32(a4)+12)
a5=a4
Z=aG
a6=gB-1
goto q
V:gA=int32(*_u16(a,uint32(l0)+14))
if uint32(G)<uint32(gA){goto aP
}
dr=p
aQ:j=dr
k=d
goto f
c:if c==d{goto d
}
gl=int32(*_u16(a,uint32(l0)+18))
if uint32(f)<uint32(gl){goto d
}
gm=int32(*_u16(a,uint32(l0)+22))
if uint32(gm)<=uint32(f){goto aR
}
aS:aG=c-2
X=int32(*_u16(a,uint32(aG)))
if X&63488!=55296{goto aT
}
if X&1024!=0{goto aU
}
dd=0
aV:if dd==0{goto aW
}
H= *_i32(a,uint32(l0)+32)
de=c-4
df=int32(*_u16(a,uint32(de)))
if df&64512!=55296{a4=H
goto U
}
Y=X+df<<10-56613888
gs= *_i32(a,uint32(H)+16)
if gs<=Y{goto aX
}
aH= *_i32(a,uint32(H))
gu=int32(*_u8(a,uint32(H)+22))
if gu!=0{goto aY
}
dg=2040
aZ:gv=int32(*_u16(a,uint32(aH+Y>>14<<1+dg)))
dh=int32(*_i16(a,uint32(aH+int32(uint32(Y)>>8)&62+gv<<1)))
di=dh&65535
a2=int32(uint32(Y)>>4)
dj=a2&31
if 0<=dh{goto a0
}
a3=1
dl=2
dm=aH+di&32767<<(uint(a3)%32)+a2&24<<(uint(a3)%32)+int32(uint32(dj)>>(uint(dl)%32))&6
gx=int32(*_u16(a,uint32(dm)))
dn=a2&7<<(uint(a3)%32)
gy=int32(*_u16(a,uint32(dm+dn)+2))
do=gx<<(uint(dn+dl)%32)&196608|gy
a1:gz= *_i32(a,uint32(l0)+32)
dp=gz
dq=do+Y&15
a2:a5=dp
Z=de
a6=dq
goto q
aw:if l4==0{goto a3
}
d9=int32(*_u16(a,uint32(l0)+22))
if uint32(d9)<=uint32(f){goto a4
}
et=int32(*_u16(a,uint32(l0)+16))
if uint32(f)<uint32(et){goto a5
}
eO=int32(*_u16(a,uint32(l0)+20))
if uint32(f)<uint32(eO){h=b
goto c
}
b7=1
if b==e{ar=b7
goto r
}
y=int32(*_u16(a,uint32(b)))
eP=int32(*_u16(a,uint32(l0)+6))
if uint32(y)<uint32(eP){ar=b7
goto r
}
if y&63488!=55296{goto a6
}
if y&1024!=0{goto s
}
b9=b+2
if b9==e{goto s
}
ca=int32(*_u16(a,uint32(b9)))
if ca&64512!=56320{goto s
}
cb=y<<10+ca-56613888
ao= *_i32(a,uint32(l0)+32)
eS= *_i32(a,uint32(ao)+16)
if eS<=cb{goto a7
}
eU=Fn35190(m,ao,cb)
a=m.M
eV= *_i32(a,uint32(l0)+32)
ap=eV
aq=eU
t:cd=1
eX= *_i32(a,uint32(ap)+4)
ce=int32(*_u16(a,uint32(eX+aq<<(uint(cd)%32))))
eY=int32(*_u16(a,uint32(l0)+18))
if uint32(ce)<uint32(eY){ar=cd
goto r
}
cf=ce&65535
eZ=int32(*_u16(a,uint32(l0)+22))
e0=int32(*_u16(a,uint32(l0)+26))
ar=base.B2i32(uint32(eZ)<=uint32(cf))&base.B2i32(uint32(cf)<uint32(e0))
r:if ar==0{goto a8
}
a9:if c==d{aJ=b
goto p
}
fh=Fn34550(m,l5,d,c,l6)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
if fh==0{goto b
}
j=b
k=b
goto f
a3:return 0
a4:if f&1!=0{goto ba
}
bb:bL=1
if b==e{aj=bL
goto u
}
w=int32(*_u16(a,uint32(b)))
ea=int32(*_u16(a,uint32(l0)+6))
if uint32(w)<uint32(ea){aj=bL
goto u
}
if w&63488!=55296{goto bc
}
if w&1024!=0{goto v
}
bN=b+2
if bN==e{goto v
}
bO=int32(*_u16(a,uint32(bN)))
if bO&64512!=56320{goto v
}
bP=w<<10+bO-56613888
ag= *_i32(a,uint32(l0)+32)
ed= *_i32(a,uint32(ag)+16)
if ed<=bP{goto bd
}
ef=Fn35190(m,ag,bP)
a=m.M
eg= *_i32(a,uint32(l0)+32)
ah=eg
ai=ef
w:bR=1
ei= *_i32(a,uint32(ah)+4)
bS=int32(*_u16(a,uint32(ei+ai<<(uint(bR)%32))))
ej=int32(*_u16(a,uint32(l0)+18))
if uint32(bS)<uint32(ej){aj=bR
goto u
}
bT=bS&65535
ek=int32(*_u16(a,uint32(l0)+22))
el=int32(*_u16(a,uint32(l0)+26))
aj=base.B2i32(uint32(ek)<=uint32(bT))&base.B2i32(uint32(bT)<uint32(el))
u:if aj==0{h=b
goto c
}
x:if c!=d{goto be
}
bf:eo=int32(*_u16(a,uint32(l0)+24))
aR=L+int32(uint32(f)>>3)-eo
if aR<=65535{goto bg
}
er=Fn34547(m,l5,aR,0,l6)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
bU=er
bh:if bU==0{goto b
}
j=b
k=b
goto f
ba:if l3==0{goto x
}
if f==1{goto x
}
if uint32(f&6)<3{goto x
}
goto bb
bc:bM= *_i32(a,uint32(l0)+32)
eb= *_i32(a,uint32(bM))
ec=int32(*_u16(a,uint32(eb+int32(uint32(w)>>5)&2046)))
ah=bM
ai=ec+w&63
goto w
v:bQ= *_i32(a,uint32(l0)+32)
eh= *_i32(a,uint32(bQ)+12)
ah=bQ
ai=eh-1
goto w
bd:ee= *_i32(a,uint32(ag)+12)
ah=ag
ai=ee-2
goto w
be:em=Fn34550(m,l5,d,c,l6)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
if em==0{goto b
}
goto bf
bg:ep=Fn34549(m,l5,aR&65535,0,l6)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
bU=ep
goto bh
a5:if f&1!=0{goto bi
}
bj:bV=1
if b==e{an=bV
goto y
}
x=int32(*_u16(a,uint32(b)))
ew=int32(*_u16(a,uint32(l0)+6))
if uint32(x)<uint32(ew){an=bV
goto y
}
if x&63488!=55296{goto bk
}
if x&1024!=0{goto z
}
bX=b+2
if bX==e{goto z
}
bY=int32(*_u16(a,uint32(bX)))
if bY&64512!=56320{goto z
}
bZ=x<<10+bY-56613888
ak= *_i32(a,uint32(l0)+32)
ez= *_i32(a,uint32(ak)+16)
if ez<=bZ{goto bl
}
eB=Fn35190(m,ak,bZ)
a=m.M
eC= *_i32(a,uint32(l0)+32)
al=eC
am=eB
A:b1=1
eE= *_i32(a,uint32(al)+4)
b2=int32(*_u16(a,uint32(eE+am<<(uint(b1)%32))))
eF=int32(*_u16(a,uint32(l0)+18))
if uint32(b2)<uint32(eF){an=b1
goto y
}
b3=b2&65535
eG=int32(*_u16(a,uint32(l0)+22))
eH=int32(*_u16(a,uint32(l0)+26))
an=base.B2i32(uint32(eG)<=uint32(b3))&base.B2i32(uint32(b3)<uint32(eH))
y:if an==0{h=b
goto c
}
B:if c!=d{goto bm
}
bn:b4=1
eK= *_i32(a,uint32(l0)+36)
b5=eK+f&65534
b6=b5+2
eL=int32(*_u16(a,uint32(b5)))
eM=Fn34550(m,l5,b6,b6+eL&31<<(uint(b4)%32),l6)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
if eM!=0{j=b
k=b
goto f
}
q=b4
goto e
bi:if l3==0{goto B
}
if f==1{goto B
}
eu= *_i32(a,uint32(l0)+36)
ev=int32(*_u16(a,uint32(eu+f&65534)))
if uint32(ev)<512{goto B
}
goto bj
bk:bW= *_i32(a,uint32(l0)+32)
ex= *_i32(a,uint32(bW))
ey=int32(*_u16(a,uint32(ex+int32(uint32(x)>>5)&2046)))
al=bW
am=ey+x&63
goto A
z:b0= *_i32(a,uint32(l0)+32)
eD= *_i32(a,uint32(b0)+12)
al=b0
am=eD-1
goto A
bl:eA= *_i32(a,uint32(ak)+12)
al=ak
am=eA-2
goto A
bm:eI=Fn34550(m,l5,d,c,l6)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
if eI==0{goto b
}
goto bn
a6:b8= *_i32(a,uint32(l0)+32)
eQ= *_i32(a,uint32(b8))
eR=int32(*_u16(a,uint32(eQ+int32(uint32(y)>>5)&2046)))
ap=b8
aq=eR+y&63
goto t
s:cc= *_i32(a,uint32(l0)+32)
eW= *_i32(a,uint32(cc)+12)
ap=cc
aq=eW-1
goto t
a7:eT= *_i32(a,uint32(ao)+12)
ap=ao
aq=eT-2
goto t
a8:if d==c{av=1
goto C
}
cg=c-2
N=int32(*_u16(a,uint32(cg)))
if N&63488!=55296{goto bo
}
if d==cg{goto D
}
if N&1024==0{goto D
}
ci=int32(*_u16(a,uint32(c-4)))
if ci&64512!=55296{goto D
}
O=N+ci<<10-56613888
P= *_i32(a,uint32(l0)+32)
e3= *_i32(a,uint32(P)+16)
if e3<=O{goto bp
}
as= *_i32(a,uint32(P))
e5=int32(*_u8(a,uint32(P)+22))
if e5!=0{goto bq
}
cj=2040
br:e6=int32(*_u16(a,uint32(as+O>>14<<1+cj)))
ck=int32(*_i16(a,uint32(as+int32(uint32(O)>>8)&62+e6<<1)))
cl=ck&65535
aS=int32(uint32(O)>>4)
cm=aS&31
if 0<=ck{goto bs
}
aT=1
co=2
cp=as+cl&32767<<(uint(aT)%32)+aS&24<<(uint(aT)%32)+int32(uint32(cm)>>(uint(co)%32))&6
e8=int32(*_u16(a,uint32(cp)))
cq=aS&7<<(uint(aT)%32)
e9=int32(*_u16(a,uint32(cp+cq)+2))
cr=e8<<(uint(cq+co)%32)&196608|e9
bt:fa= *_i32(a,uint32(l0)+32)
at=fa
au=cr+O&15
E:ct=0
fc= *_i32(a,uint32(at)+4)
cu=1
z=int32(*_u16(a,uint32(fc+au<<(uint(cu)%32))))
if z&cu==ct{aU=ct
goto F
}
if l3==0{av=1
goto C
}
cv=1
if z==cv{aU=cv
goto F
}
fd=int32(*_u16(a,uint32(l0)+22))
if uint32(z)<uint32(fd){goto W
}
fe=int32(*_u16(a,uint32(l0)+26))
if uint32(fe)<=uint32(z){goto W
}
av=base.B2i32(uint32(z&6)<3)
C:if av==0{h=b
goto c
}
goto a9
bo:ch= *_i32(a,uint32(l0)+32)
e1= *_i32(a,uint32(ch))
e2=int32(*_u16(a,uint32(e1+int32(uint32(N)>>5)&2046)))
at=ch
au=e2+N&63
goto E
D:cs= *_i32(a,uint32(l0)+32)
fb= *_i32(a,uint32(cs)+12)
at=cs
au=fb-1
goto E
bp:e4= *_i32(a,uint32(P)+12)
at=P
au=e4-2
goto E
bq:cj=128
goto br
bs:cn=1
e7=int32(*_u16(a,uint32(as+cm<<(uint(cn)%32)+cl<<(uint(cn)%32))))
cr=e7
goto bt
F:av=aU
goto C
W:ff= *_i32(a,uint32(l0)+36)
fg=int32(*_u16(a,uint32(ff+z&65534)))
aU=base.B2i32(uint32(fg)<512)
goto F
S:if uint32(f)<65025{h=b
goto c
}
cK=int32(uint32(f)>>1)
if l3==0{goto g
}
if c==d{goto g
}
R=int32(*_u16(a,uint32(c-2)))
if c-d<3{g=R
goto G
}
if R&64512!=56320{g=R
goto G
}
cL=int32(*_u16(a,uint32(c-4)))
if cL&64512!=55296{g=R
goto G
}
g=R+cL<<10-56613888
G:fE=int32(*_u16(a,uint32(l0)+4))
if uint32(g)<uint32(fE){goto g
}
if uint32(g)<=65535{goto bu
}
bv:if g&-1024!=55296{goto bw
}
aX=1
fO=int32(*_u16(a,uint32(l0)+22))
if uint32(aX)<uint32(fO){o=aX
goto j
}
C=aX
bx:fP=int32(*_u16(a,uint32(l0)+30))
if uint32(fP)<=uint32(C){T=0
goto h
}
fQ=int32(*_u16(a,uint32(l0)+26))
if uint32(fQ)<=uint32(C){o=C
goto j
}
cN=C&6
if 3<=uint32(cN){goto by
}
aY=int32(uint32(cN)>>1)
X:cV=255
if uint32(aY&cV)<=uint32(cK&cV){goto g
}
if l4!=0{h=b
goto c
}
return 0
ax:cw=aV-4352
if 18<uint32(cw&65535){h=b
goto c
}
if l4==0{goto bz
}
if e==b{goto Y
}
cx=int32(*_u16(a,uint32(b)))
if 26<uint32((cx-4520)&65535){goto Y
}
aW=b+2
cH=cx-4519
bA:if Q!=d{goto bB
}
bC:cI=65535
fx=Fn34549(m,l5,((L+cw*21&cI)*28+cH+1754468)&cI,0,l6)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
if fx==0{goto b
}
j=aW
k=aW
goto f
bz:return 0
Y:cy=1
if b==e{az=cy
goto H
}
A=int32(*_u16(a,uint32(b)))
fj=int32(*_u16(a,uint32(l0)+6))
if uint32(A)<uint32(fj){az=cy
goto H
}
if A&63488!=55296{goto bD
}
if A&1024!=0{goto I
}
cA=b+2
if cA==e{goto I
}
cB=int32(*_u16(a,uint32(cA)))
if cB&64512!=56320{goto I
}
cC=A<<10+cB-56613888
aw= *_i32(a,uint32(l0)+32)
fm= *_i32(a,uint32(aw)+16)
if fm<=cC{goto bE
}
fo=Fn35190(m,aw,cC)
a=m.M
fp= *_i32(a,uint32(l0)+32)
ax=fp
ay=fo
J:cE=1
fr= *_i32(a,uint32(ax)+4)
cF=int32(*_u16(a,uint32(fr+ay<<(uint(cE)%32))))
fs=int32(*_u16(a,uint32(l0)+18))
if uint32(cF)<uint32(fs){az=cE
goto H
}
cG=cF&65535
ft=int32(*_u16(a,uint32(l0)+22))
fu=int32(*_u16(a,uint32(l0)+26))
az=base.B2i32(uint32(ft)<=uint32(cG))&base.B2i32(uint32(cG)<uint32(fu))
H:if az==0{h=b
goto c
}
aW=b
cH=0
goto bA
bD:cz= *_i32(a,uint32(l0)+32)
fk= *_i32(a,uint32(cz))
fl=int32(*_u16(a,uint32(fk+int32(uint32(A)>>5)&2046)))
ax=cz
ay=fl+A&63
goto J
I:cD= *_i32(a,uint32(l0)+32)
fq= *_i32(a,uint32(cD)+12)
ax=cD
ay=fq-1
goto J
bE:fn= *_i32(a,uint32(aw)+12)
ax=aw
ay=fn-2
goto J
bB:fv=Fn34550(m,l5,d,Q,l6)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
if fv==0{goto b
}
goto bC
ay:return 0
az:fA=Fn34550(m,l5,d,Q,l6)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
if fA==0{goto b
}
goto aA
g:p=b
cW=cK
bF:if e==p{goto bG
}
aC=p+2
U=int32(*_u16(a,uint32(p)))
if U&63488!=55296{goto bH
}
cY=0
if base.B2i32(U&1024==cY)&base.B2i32(e!=aC)==cY{goto bI
}
F= *_i32(a,uint32(l0)+32)
cZ=int32(*_u16(a,uint32(aC)))
if cZ&64512!=56320{a1=F
goto Z
}
c0=p+4
V=U<<10+cZ-56613888
f8= *_i32(a,uint32(F)+16)
if f8<=V{goto bJ
}
aD= *_i32(a,uint32(F))
ga=int32(*_u8(a,uint32(F)+22))
if ga!=0{goto bK
}
c1=2040
bL:gb=int32(*_u16(a,uint32(aD+V>>14<<1+c1)))
c2=int32(*_i16(a,uint32(aD+int32(uint32(V)>>8)&62+gb<<1)))
c3=c2&65535
aZ=int32(uint32(V)>>4)
c4=aZ&31
if 0<=c2{goto bM
}
a0=1
c6=2
c7=aD+c3&32767<<(uint(a0)%32)+aZ&24<<(uint(a0)%32)+int32(uint32(c4)>>(uint(c6)%32))&6
gd=int32(*_u16(a,uint32(c7)))
c8=aZ&7<<(uint(a0)%32)
ge=int32(*_u16(a,uint32(c7+c8)+2))
c9=gd<<(uint(c8+c6)%32)&196608|ge
bN:gf= *_i32(a,uint32(l0)+32)
aE=gf
W=c0
aF=c9+V&15
K:gh= *_i32(a,uint32(aE)+4)
G=int32(*_u16(a,uint32(gh+aF<<1)))
if uint32(G)<65026{goto aa
}
da=255
db=int32(uint32(G)>>1)
if uint32(cW&da)<=uint32(db&da){p=W
cW=db
goto bF
}
if l4!=0{goto aa
}
return 0
bu:fF= *_i32(a,uint32(l0)+40)
cM=int32(*_u8(a,uint32(fF+int32(uint32(g)>>8))))
if cM==0{goto g
}
if int32(1)<<(uint(int32(uint32(g)>>5)&7)%32)&cM==0{goto g
}
goto bv
h:aY=T
goto X
j:cO=0
cP=o&65535
f0=int32(*_u16(a,uint32(l0)+10))
if uint32(cP)<=uint32(f0){T=cO
goto h
}
f1=int32(*_u16(a,uint32(l0)+12))
if cP==f1|1{T=cO
goto h
}
f2= *_i32(a,uint32(l0)+36)
f3=int32(*_u16(a,uint32(l0)+22))
cQ=int32(*_u16(a,uint32(l0)+26))
if uint32(o&65535)<uint32(cQ){goto bO
}
cR=f3+(o-cQ)
bP:cS=f2+cR&65534
cT=int32(*_u16(a,uint32(cS)))
cU=int32(uint32(cT)>>8)
if cT&128==0{T=cU
goto h
}
f4=int32(*_u8(a,uint32(cS-1)))
T=f4<<8|cU
goto h
bw:B= *_i32(a,uint32(l0)+32)
fG= *_i32(a,uint32(B)+4)
if uint32(g)<=65535{goto bQ
}
if uint32(g)<=1114111{goto bR
}
fM= *_i32(a,uint32(B)+12)
aA=fM-1
L:S=int32(*_u16(a,uint32(fG+aA<<1)))
fN=int32(*_u16(a,uint32(l0)+22))
if uint32(S)<uint32(fN){o=S
goto j
}
if uint32(S)<64512{C=S
goto bx
}
aY=int32(uint32(S)>>1)&255*257
goto X
bQ:fH= *_i32(a,uint32(B))
fI=int32(*_u16(a,uint32(fH+int32(uint32(g)>>5)&134217726)))
aA=fI+g&63
goto L
bR:fJ= *_i32(a,uint32(B)+16)
if!(fJ<=g){fL=Fn35190(m,B,g)
a=m.M
aA=fL
goto L
}
fK= *_i32(a,uint32(B)+12)
aA=fK-2
goto L
by:D= *_i32(a,uint32(l0)+32)
fR= *_i32(a,uint32(D)+4)
fS=int32(*_u16(a,uint32(l0)+24))
E=g+int32(uint32(C)>>3)-fS
if uint32(E)<=65535{goto bS
}
if uint32(E)<=1114111{goto bT
}
fY= *_i32(a,uint32(D)+12)
aB=fY-1
M:fZ=int32(*_u16(a,uint32(fR+aB<<1)))
o=fZ
goto j
bS:fT= *_i32(a,uint32(D))
fU=int32(*_u16(a,uint32(fT+int32(uint32(E)>>5)&134217726)))
aB=fU+E&63
goto M
bT:fV= *_i32(a,uint32(D)+16)
if!(fV<=E){fX=Fn35190(m,D,E)
a=m.M
aB=fX
goto M
}
fW= *_i32(a,uint32(D)+12)
aB=fW-2
goto M
bO:cR=o
goto bP
aa:gi=int32(*_u16(a,uint32(l0)+18))
if uint32(G)<uint32(gi){goto V
}
gj=int32(*_u16(a,uint32(l0)+22))
if uint32(gj)<=uint32(G){goto bU
}
bV:h=p
goto c
bG:if l4==0{goto b
}
dF=d
goto Q
bH:cX= *_i32(a,uint32(l0)+32)
f5= *_i32(a,uint32(cX))
f6=int32(*_u16(a,uint32(f5+int32(uint32(U)>>5)&2046)))
aE=cX
W=aC
aF=f6+U&63
goto K
Z:gg= *_i32(a,uint32(a1)+12)
aE=a1
W=aC
aF=gg-1
goto K
bI:f7= *_i32(a,uint32(l0)+32)
a1=f7
goto Z
bJ:f9= *_i32(a,uint32(F)+12)
aE=F
W=c0
aF=f9-2
goto K
bK:c1=128
goto bL
bM:c5=1
gc=int32(*_u16(a,uint32(aD+c4<<(uint(c5)%32)+c3<<(uint(c5)%32))))
c9=gc
goto bN
bU:gk=int32(*_u16(a,uint32(l0)+26))
if uint32(G)<uint32(gk){goto V
}
goto bV
aR:gn=int32(*_u16(a,uint32(l0)+26))
if uint32(f)<uint32(gn){goto d
}
goto aS
aT:dc= *_i32(a,uint32(l0)+32)
gp= *_i32(a,uint32(dc))
gq=int32(*_u16(a,uint32(gp+int32(uint32(X)>>5)&2046)))
a5=dc
Z=aG
a6=gq+X&63
goto q
aU:dd=base.B2i32(aG!=d)
goto aV
aW:gr= *_i32(a,uint32(l0)+32)
a4=gr
goto U
aX:gt= *_i32(a,uint32(H)+12)
dp=H
dq=gt-2
goto a2
aY:dg=128
goto aZ
a0:dk=1
gw=int32(*_u16(a,uint32(aH+dj<<(uint(dk)%32)+di<<(uint(dk)%32))))
do=gw
goto a1
aP:dr=W
goto aQ
bW:if 2<uint32(aI&6){i=Z
goto i
}
goto d
aN:gE=int32(*_u16(a,uint32(l0)+26))
if uint32(a7)<uint32(gE){goto bW
}
goto aO
aI:ba=a9
bb=i
bX:gQ=int32(*_u16(a,uint32(ba)))
gR=int32(*_u16(a,uint32(bb)))
dx=gQ-gR
if dx!=0{dA=dx
goto aK
}
dy=2
dz=ba+dy
if uint32(dz)<uint32(a9+dw<<1){ba=dz
bb=bb+dy
goto bX
}
goto aJ
aL:dD=29
goto aM
}
func Fn35303(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var f,c8,c9,da,b,db,dc,dd,p,e,aA,aB,bv,A,W,bw int32
var bx,by,bz,aC,bA,bB,X,aD,aE,bC,B,Y,bD,bE,bF,bG int32
var aF,bH,bI,Z,aG,aH,bJ,C,aa,bK,bL,bM,bN,aI,bO,bP int32
var ab,bQ,aJ,aK,aL,ac,q,j,r,aM,bR,bS,bT,w,x,y int32
var ad,D,s,aN,bU,g,bV,bW,aO,bX,de,df,z,dg,ae,aP int32
var bY,bZ,b0,dh,di,af,b1,dj,b2,aQ,b3,b4,aR,dk,b5,b6 int32
var dl,dm,dn,b7,b8,do,dp,dq,dr,b9,E,ds,ca,cb,t,u int32
var cc,cd,d,dt,F,aS,G,H,ag,ah,ai,aj,ak,ce,aT,du int32
var dv,I,dw,al,aU,cf,dx,aV,cg,aW,ch,aX,ci,dy,dz,dA int32
var c,cj,aY,am,J,K,aZ,L,l,n,ck,a0,k,dB,N,a1 int32
var an,ao,a2,a3,O,a4,P,ap,a5,i,o,cl,a6,dC,dD,Q int32
var dE,dF,aq,a7,cm,dG,cn,dH,co,ar,dI,cp,a8,cq,cr,a9 int32
var dJ,cs,ct,dK,dL,dM,cu,cv,dN,dO,dP,dQ,h,cw,ba,as int32
var bb,bc,bd,cx,cy,R,cz,be,S,cA,dR,bf,dS,dT,dU,at int32
var au,bg,cB,cC,cD,cE,av,dV,cF,dW,cG,cH,bh,cI,cJ,T int32
var aw,cK,cL,cM,bi,dX,bj,dY,dZ,d0,ax,cN,bk,cO,d1,cP int32
var bl,cQ,cR,cS,bm,cT,cU,cV,cW,v,d2,d3,cX,cY,bn,cZ int32
var bo,bp,c0,U,ay,c1,c2,c3,c4,bq,c5,c6,V,d4,d5,d6 int32
var d7,d8,d9,ea,eb,ec,ed,c7,ee,br int32
var bs,bt,ef,eg,az,eh,bu,ei int64
_=d3
f=0
c8=m.G0
c9=m.G4
if c8-c9<65536{goto K
}
da=m.G0
b=da-112
m.G0=b
db= *_i32(a,uint32(l6))
if 0<db{goto b
}
if l5!=0{goto L
}
if l1!=0{goto f
}
if l2!=0{goto f
}
if l3!=0{goto f
}
if l4==0{goto b
}
f:dd= *_i32(a,uint32(l0)+4)
if dd==0{goto b
}
bs= *_i64(a,uint32(l0))
bt=int64(uint64(bs)>>32)
p=base.I32_wrap_i64(bt)
e=base.I32_wrap_i64(bs)
if bt==4{goto M
}
if uint64(bs)<12884901888{goto N
}
if e==0{goto O
}
aD=e
aE=9005765
bC=3
P:B=int32(*_u8(a,uint32(aE)))
Y=int32(*_u8(a,uint32(aD)))
if Y==0{goto Q
}
if B&255==0{goto R
}
if uint32((Y-65)&255)<26{goto S
}
bE=Y
T:if uint32((B-65)&255)<26{goto U
}
bF=B
V:bG=bE-bF&255
if bG!=0{bI=bG
goto W
}
aF=1
bH=bC-aF
if bH!=0{aD=aD+aF
aE=aE+aF
bC=bH
goto P
}
bI=0
W:Z=bI
k:if Z==0{goto X
}
q=p
j=e
r=f
g:aM=1
bR=int32(*_u8(a,uint32(j)))
switch bR-73{case 0,15:goto v
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:w=q
x=j
y=f
ad=aM
D=r
goto l
default:}
switch bR-105{case 0,15:goto v
default:w=q
x=j
y=f
ad=aM
D=r
}
l:if uint32(w)<=uint32(y){g=y
goto h
}
s=y
Y:aN=int32(*_u8(a,uint32(x+s)))
if uint32(aN-45)<2{g=s
goto h
}
if aN==64{g=s
goto h
}
if aN==95{g=s
goto h
}
if s==11{goto Z
}
bU=s+1
if w!=bU{s=bU
goto Y
}
g=w
h:if g!=0{goto aa
}
bV=0
ab:if bV==0{E=g+D
goto w
}
bW=4
if bW<g{goto ac
}
aO=bW
ad:bX=0
*_i32(a,uint32(b)+48)=bX
de= *_i32(a,uint32(l1))
df= *_i32(a,uint32(de)+12)
z=m.T0[df].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l1,aO,aO,b+96,11,b+48)
a=m.M
dg=m.ExcPending
if dg!=0{goto c
}
ae=bX
ae:aP=int32(*_i8(a,uint32(ae+x)))
if uint32((aP-65)&255)<26{goto af
}
bY=aP
ag: *_u8(a,uint32(ae+z))=uint8(bY)
bZ=ae+1
if g!=bZ{ae=bZ
goto ae
}
if ad==0{goto x
}
b0=int32(*_u8(a,uint32(x)+1))
if base.B2i32(b0!=95)&base.B2i32(b0!=45)!=0{goto x
}
dh=45
*_u8(a,uint32(z)+1)=uint8(dh)
x:if g!=3{goto y
}
di=0
*_u8(a,uint32(z)+3)=uint8(di)
af=26247428
b1=8685012
ah:dj=Fn37990(m,z,b1)
a=m.M
if dj==0{goto ai
}
b2= *_i32(a,uint32(af))
aQ=af+4
if b2!=0{af=aQ
b1=b2
goto ah
}
b3= *_i32(a,uint32(aQ))
if b3==0{goto y
}
b4=b3
aR=aQ
aj:dk=Fn37990(m,z,b4)
a=m.M
if dk==0{b7=aR
goto z
}
b5=aR+4
b6= *_i32(a,uint32(b5))
if b6!=0{b4=b6
aR=b5
goto aj
}
y:dl= *_i32(a,uint32(l1))
dm= *_i32(a,uint32(dl)+8)
m.T0[dm].(func(*base.Module,int32,int32,int32))(m,l1,z,g)
a=m.M
dn=m.ExcPending
if dn!=0{goto c
}
b9=g
ak:E=b9+D
w:ds= *_i32(a,uint32(l6))
if 0<ds{goto b
}
if E!=0{goto al
}
t=e
u=p
am:if l5!=0{goto an
}
if l2|l3|l4==0{goto b
}
if u==0{goto b
}
ao:cc=int32(*_u8(a,uint32(t)))
if base.B2i32(cc!=95)&base.B2i32(cc!=45)!=0{J=t
K=u
goto m
}
cd=1
*_i32(a,uint32(b)+92)=u-cd
*_i32(a,uint32(b)+88)=t+cd
ef= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+40)=ef
d=0
dt=m.G0
F=dt-16
m.G0=F
aS=b+40
G= *_i32(a,uint32(aS)+4)
if G==d{c=d
goto a
}
H= *_i32(a,uint32(aS))
ag=int32(*_u8(a,uint32(H)))
if uint32(ag-45)<2{c=d
goto a
}
if ag==64{c=d
goto a
}
if ag==95{c=d
goto a
}
if base.B2i32(uint32((base.I32_extend8_s(ag)&223-65)&255)<26)==0{c=d
goto a
}
if G==1{c=d
goto a
}
ah=int32(*_u8(a,uint32(H)+1))
if uint32(ah-45)<2{c=d
goto a
}
if ah==64{c=d
goto a
}
if ah==95{c=d
goto a
}
if base.B2i32(uint32((base.I32_extend8_s(ah)&223-65)&255)<26)==0{c=d
goto a
}
if G==2{c=d
goto a
}
ai=int32(*_u8(a,uint32(H)+2))
if uint32(ai-45)<2{c=d
goto a
}
if ai==64{c=d
goto a
}
if ai==95{c=d
goto a
}
if base.B2i32(uint32((base.I32_extend8_s(ai)&223-65)&255)<26)==0{c=d
goto a
}
if G==3{c=d
goto a
}
aj=int32(*_u8(a,uint32(H)+3))
if uint32(aj-45)<2{c=d
goto a
}
if aj==64{c=d
goto a
}
if aj==95{c=d
goto a
}
if base.B2i32(uint32((base.I32_extend8_s(aj)&223-65)&255)<26)==0{c=d
goto a
}
if G==4{goto i
}
ak=int32(*_u8(a,uint32(H)+4))
if uint32(ak-45)<2{goto i
}
if ak==64{goto i
}
if ak==95{goto i
}
if uint32((base.I32_extend8_s(ak)&223-65)&255)<26{c=d
goto a
}
i:ce=4
if l2==0{c=ce
goto a
}
*_i32(a,uint32(F)+8)=0
aT=4
du= *_i32(a,uint32(l2))
dv= *_i32(a,uint32(du)+12)
I=m.T0[dv].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l2,aT,aT,F+12,aT,F+8)
a=m.M
dw=m.ExcPending
if dw!=0{goto c
}
al= *_i32(a,uint32(aS))
aU=int32(*_i8(a,uint32(al)))
if uint32((aU-97)&255)<26{goto ap
}
cf=aU
aq:dx=base.I32_extend8_s(cf)
*_u8(a,uint32(I))=uint8(dx)
aV=int32(*_i8(a,uint32(al)+1))
if uint32((aV-65)&255)<26{goto ar
}
cg=aV
as: *_u8(a,uint32(I)+1)=uint8(cg)
aW=int32(*_i8(a,uint32(al)+2))
if uint32((aW-65)&255)<26{goto at
}
ch=aW
au: *_u8(a,uint32(I)+2)=uint8(ch)
aX=int32(*_i8(a,uint32(al)+3))
if uint32((aX-65)&255)<26{goto av
}
ci=aX
aw: *_u8(a,uint32(I)+3)=uint8(ci)
dy= *_i32(a,uint32(l2))
dz= *_i32(a,uint32(dy)+8)
m.T0[dz].(func(*base.Module,int32,int32,int32))(m,l2,I,4)
a=m.M
dA=m.ExcPending
if dA!=0{goto c
}
c=ce
a:m.G0=F+16
if c==0{J=t
K=u
goto m
}
cj=c+1
aY=u-cj
*_i32(a,uint32(l0)+4)=aY
am=cj+t
*_i32(a,uint32(l0))=am
if l5==0{J=am
K=aY
goto m
}
*_i32(a,uint32(l5))=am
L=base.B2i32(l4==0)
l=am
n=aY
n:if n==0{goto b
}
ck=int32(*_u8(a,uint32(l)))
if ck==95{goto A
}
if ck==45{goto A
}
bb=1
bc=l
bd=n
B:if base.B2i32(l5==0)&L!=0{goto b
}
cx=bb
cy=bc
R=bd
ax:if R==0{goto b
}
cz=int32(*_u8(a,uint32(cy)))
if cz==95{goto C
}
if cz==45{goto C
}
cK=R
cL=0
ay:bu= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+56)=bu
*_i64(a,uint32(b)+8)=bu
cM=b+8
bi=0
dX= *_i32(a,uint32(cM)+4)
if uint32(dX)<3{ax=bi
goto o
}
bj= *_i32(a,uint32(cM))
dY=int32(*_u8(a,uint32(bj)))
if dY!=45{ax=bi
goto o
}
dZ=int32(*_u8(a,uint32(bj)+1))
switch dZ-84{case 0,1,4,32,33,36:goto az
default:ax=bi
}
o:if ax==0{goto b
}
cN=2
bk=cK-cN
*_i32(a,uint32(l0)+4)=bk
cO=base.I32_wrap_i64(bu)+cN
*_i32(a,uint32(l0))=cO
d1=int32(*(*uint16)(unsafe.Add(a,_consts[274])))
*_u16(a,uint32(b)+104)=uint16(d1)
ei= *(*int64)(unsafe.Add(a,_consts[275]))
*_i64(a,uint32(b)+96)=ei
if bk==0{goto b
}
cP=bk
bl=cO
aA:cQ=1
cR=Fn37982(m,bl+cQ,45,cP-cQ)
a=m.M
if cR==0{goto b
}
cS=cR-bl
if cS== -1{goto b
}
bm=cS+1
cT= *_i32(a,uint32(l0)+4)
if uint32(bm)<=uint32(cT){goto aB
}
v= -1
aC:d2= *_i32(a,uint32(l0)+4)
d3=base.B2i32(v== -1)
if v== -1{goto aD
}
cX=v
aE:if cX!=9{goto p
}
cY= *_i32(a,uint32(l0))
bn=b+96
if cY==0{goto aF
}
if bn==0{goto aG
}
bo=cY
bp=bn
c0=9
aH:U=int32(*_u8(a,uint32(bp)))
ay=int32(*_u8(a,uint32(bo)))
if ay==0{goto aI
}
if U&255==0{goto aJ
}
if uint32((ay-65)&255)<26{goto aK
}
c2=ay
aL:if uint32((U-65)&255)<26{goto aM
}
c3=U
aN:c4=c2-c3&255
if c4!=0{c6=c4
goto aO
}
bq=1
c5=c0-bq
if c5!=0{bo=bo+bq
bp=bp+bq
c0=c5
goto aH
}
c6=0
aO:V=c6
j:if V!=0{goto p
}
if L==0{goto aP
}
aQ:if l5==0{goto p
}
ec= *_i32(a,uint32(l0))
*_i32(a,uint32(l5))=ec+9
p:if v== -1{goto b
}
ed= *_i32(a,uint32(l0))
c7=ed+v
*_i32(a,uint32(l0))=c7
ee= *_i32(a,uint32(l0)+4)
br=ee-v
*_i32(a,uint32(l0)+4)=br
if br!=0{cP=br
bl=c7
goto aA
}
b:m.G0=b+112
return
K:base.Wasm_trap_unreachable()
for{}
L:dc= *_i32(a,uint32(l0))
*_i32(a,uint32(l5))=dc
goto f
aR: *_i32(a,uint32(l5))=as
cx=0
cy=as
R=ba
goto ax
Z: *_i32(a,uint32(l6))=1
goto b
D:if uint32(ac)<2{w=ac
x=aK
y=f
ad=f
D=aL
goto l
}
q=ac
j=aK
r=aL
goto g
q:aJ=3
aK=e+aJ
aL=aJ
ac=p-aJ
goto D
E:bQ=int32(*_u8(a,uint32(e)+3))
switch bQ-45{case 0,19:goto q
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:q=p
j=e
r=f
goto g
default:}
if bQ!=95{q=p
j=e
r=f
goto g
}
goto q
X:if bt==3{goto q
}
goto E
aS:if e==0{goto aT
}
aG=e
aH=9005765
bJ=3
aU:C=int32(*_u8(a,uint32(aH)))
aa=int32(*_u8(a,uint32(aG)))
if aa==0{goto aV
}
if C&255==0{goto aW
}
if uint32((aa-65)&255)<26{goto aX
}
bL=aa
aY:if uint32((C-65)&255)<26{goto aZ
}
bM=C
a0:bN=bL-bM&255
if bN!=0{bP=bN
goto a1
}
aI=1
bO=bJ-aI
if bO!=0{aG=aG+aI
aH=aH+aI
bJ=bO
goto aU
}
bP=0
a1:ab=bP
r:if ab==0{goto E
}
q=4
j=e
r=f
goto g
M:if e==0{goto a2
}
aA=e
aB=8476035
bv=4
a3:A=int32(*_u8(a,uint32(aB)))
W=int32(*_u8(a,uint32(aA)))
if W==0{goto a4
}
if A&255==0{goto a5
}
if uint32((W-65)&255)<26{goto a6
}
bx=W
a7:if uint32((A-65)&255)<26{goto a8
}
by=A
a9:bz=bx-by&255
if bz!=0{bB=bz
goto ba
}
aC=1
bA=bv-aC
if bA!=0{aA=aA+aC
aB=aB+aC
bv=bA
goto a3
}
bB=0
ba:X=bB
s:if X!=0{goto aS
}
E=4
goto w
a2:X= -1
goto s
a4:if A&255!=0{goto bb
}
bw=0
bc:X=bw
goto s
bb:bw= -1
goto bc
a5:X=1
goto s
a6:bx=W|32
goto a7
a8:by=A|32
goto a9
N:aK=e
aL=f
ac=p
goto D
O:Z= -1
goto k
Q:if B&255!=0{goto bd
}
bD=0
be:Z=bD
goto k
bd:bD= -1
goto be
R:Z=1
goto k
S:bE=Y|32
goto T
U:bF=B|32
goto V
aT:ab= -1
goto r
aV:if C&255!=0{goto bf
}
bK=0
bg:ab=bK
goto r
bf:bK= -1
goto bg
aW:ab=1
goto r
aX:bL=aa|32
goto aY
aZ:bM=C|32
goto a0
v:bS=int32(*_u8(a,uint32(j)+1))
if base.B2i32(bS==95)|base.B2i32(bS==45)!=0{goto bh
}
bT=0
bi:w=q
x=j
y=bT
ad=aM
D=r
goto l
bh:bT=2
goto bi
aa:bV=l1
goto ab
ac:aO=g
goto ad
c:return
af:bY=aP|32
goto ag
z:b8= *_i32(a,uint32((b7-26247424)<<14>>16<<2)+uint32(_consts[276]))
do=Fn37997(m,b8)
a=m.M
dp= *_i32(a,uint32(l1))
dq= *_i32(a,uint32(dp)+8)
m.T0[dq].(func(*base.Module,int32,int32,int32))(m,l1,b8,do)
a=m.M
dr=m.ExcPending
if dr!=0{goto c
}
b9=3
goto ak
ai:b7=af-4
goto z
al:ca=p-E
*_i32(a,uint32(l0)+4)=ca
cb=E+e
*_i32(a,uint32(l0))=cb
t=cb
u=ca
goto am
an: *_i32(a,uint32(l5))=t
if u!=0{goto ao
}
goto b
m:aZ=base.B2i32(l4==0)
if l3!=0{L=aZ
l=J
n=K
goto n
}
if l4!=0{L=aZ
l=J
n=K
goto n
}
if l5==0{goto b
}
L=aZ
l=J
n=K
goto n
ap:cf=aU-32
goto aq
ar:cg=aV|32
goto as
at:ch=aW|32
goto au
av:ci=aX|32
goto aw
A:a0=1
*_i32(a,uint32(b)+84)=n-a0
*_i32(a,uint32(b)+80)=l+a0
eg= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+32)=eg
k=0
dB=m.G0
N=dB-16
m.G0=N
a1=b+32
an= *_i32(a,uint32(a1)+4)
if an==k{h=k
goto d
}
ao= *_i32(a,uint32(a1))
a2=int32(*_u8(a,uint32(ao)))
if uint32(a2-45)<2{h=k
goto d
}
if a2==64{h=k
goto d
}
if a2==95{h=k
goto d
}
if an==1{h=k
goto d
}
a3=int32(*_u8(a,uint32(ao)+1))
if uint32(a3-45)<2{h=k
goto d
}
if a3==64{h=k
goto d
}
if a3==95{h=k
goto d
}
O=2
if an==O{i=O
o=f
goto e
}
a4=int32(*_u8(a,uint32(ao)+2))
if uint32(a4-45)<2{i=O
o=f
goto e
}
if a4==64{i=O
o=f
goto e
}
if a4==95{i=O
o=f
goto e
}
P=3
ap=1
if an==P{i=P
o=ap
goto e
}
a5=int32(*_u8(a,uint32(ao)+3))
if uint32(a5-45)<2{i=P
o=ap
goto e
}
if a5==95{i=P
o=ap
goto e
}
if a5!=64{h=0
goto d
}
i=P
o=ap
e:if l3==0{goto F
}
cl=0
*_i32(a,uint32(N)+8)=cl
a6=4
dC= *_i32(a,uint32(l3))
dD= *_i32(a,uint32(dC)+12)
Q=m.T0[dD].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l3,a6,a6,N+12,a6,N+8)
a=m.M
dE=m.ExcPending
if dE!=0{goto c
}
dF= *_i32(a,uint32(a1))
aq=cl
bj:a7=int32(*_i8(a,uint32(aq+dF)))
if uint32((a7-97)&255)<26{goto bk
}
cm=a7
bl:dG=base.I32_extend8_s(cm)
*_u8(a,uint32(aq+Q))=uint8(dG)
cn=aq+1
if i!=cn{aq=cn
goto bj
}
if o==0{goto G
}
dH=0
*_u8(a,uint32(Q)+3)=uint8(dH)
co=9312331
ar=26250948
bm:dI=Fn37990(m,Q,co)
a=m.M
if dI==0{goto bn
}
cp= *_i32(a,uint32(ar))
a8=ar+4
if cp!=0{co=cp
ar=a8
goto bm
}
cq= *_i32(a,uint32(a8))
if cq==0{goto G
}
cr=cq
a9=a8
bo:dJ=Fn37990(m,Q,cr)
a=m.M
if dJ==0{cu=a9
goto H
}
cs=a9+4
ct= *_i32(a,uint32(cs))
if ct!=0{cr=ct
a9=cs
goto bo
}
G:dK= *_i32(a,uint32(l3))
dL= *_i32(a,uint32(dK)+8)
m.T0[dL].(func(*base.Module,int32,int32,int32))(m,l3,Q,i)
a=m.M
dM=m.ExcPending
if dM!=0{goto c
}
F:h=i
d:m.G0=N+16
if h==0{bb=a0
bc=l
bd=n
goto B
}
cw=h+1
ba=n-cw
*_i32(a,uint32(l0)+4)=ba
as=cw+l
*_i32(a,uint32(l0))=as
if l5!=0{goto aR
}
bb=0
bc=as
bd=ba
goto B
bk:cm=a7-32
goto bl
H:cv= *_i32(a,uint32((cu-26250944)<<14>>16<<2)+uint32(_consts[277]))
dN=Fn37997(m,cv)
a=m.M
dO= *_i32(a,uint32(l3))
dP= *_i32(a,uint32(dO)+8)
m.T0[dP].(func(*base.Module,int32,int32,int32))(m,l3,cv,dN)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto c
}
goto F
bn:cu=ar-4
goto H
C:az= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+72)=az
*_i64(a,uint32(b)+24)=az
be=base.I32_wrap_i64(int64(uint64(az)>>32))
S=0
cA=b+24
dR= *_i32(a,uint32(cA)+4)
if uint32(dR)<3{at=S
goto t
}
bf= *_i32(a,uint32(cA))
dS=int32(*_u8(a,uint32(bf)))
if dS!=45{at=S
goto t
}
dT=int32(*_u8(a,uint32(bf)+1))
switch dT-84{case 0,1,4,32,33,36:goto bp
default:at=S
}
t:if at!=0{T=be
aw=S
goto u
}
au=base.I32_wrap_i64(az)
bg=1
if cx^bg|base.B2i32(R==bg)==0{goto bq
}
av=bg
br: *_i32(a,uint32(b)+68)=R-av
*_i32(a,uint32(b)+64)=au+av
dV=int32(*_i8(a,uint32(au)))
eh= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+16)=eh
cF=Fn35309(m,b+16,dV,l4,0,l6)
a=m.M
dW=m.ExcPending
if dW!=0{goto c
}
cG= *_i32(a,uint32(l6))
if cF==0{goto I
}
if 0<cG{goto I
}
cH=av+cF
bh=be-cH
*_i32(a,uint32(l0)+4)=bh
cI=au+cH
*_i32(a,uint32(l0))=cI
cJ=1
if l5==0{T=bh
aw=cJ
goto u
}
*_i32(a,uint32(l5))=cI
T=bh
aw=cJ
u:if T==0{goto b
}
cK=T
cL=aw
goto ay
bp:dU=int32(*_u8(a,uint32(bf)+2))
at=base.B2i32(dU==45)
goto t
bq:cB=2
cC=int32(*_u8(a,uint32(au)+1))
if cC==45{goto bs
}
cD=1
bt:if cC==95{goto bu
}
cE=cD
bv:av=cE
goto br
bs:cD=cB
goto bt
bu:cE=cB
goto bv
I:if 0<cG{goto b
}
T=be
aw=S
goto u
az:d0=int32(*_u8(a,uint32(bj)+2))
ax=base.B2i32(d0==45)
goto o
aB:cU= *_i32(a,uint32(l0))
cV=Fn37982(m,cU+bm,45,cT-bm)
a=m.M
if cV!=0{goto bw
}
cW= -1
bx:v=cW
goto aC
bw:cW=cV-cU
goto bx
aD:cX=d2
goto aE
aF:if bn!=0{goto by
}
cZ=0
bz:V=cZ
goto j
by:cZ= -1
goto bz
aG:V=1
goto j
aI:if U&255!=0{goto bA
}
c1=0
bB:V=c1
goto j
bA:c1= -1
goto bB
aJ:V=1
goto j
aK:c2=ay|32
goto aL
aM:c3=U|32
goto aN
aP:if cL!=0{goto bC
}
J:d7=int32(*(*uint16)(unsafe.Add(a,_consts[278])))
*_u16(a,uint32(b)+52)=uint16(d7)
d8= *(*int32)(unsafe.Add(a,_consts[279]))
*_i32(a,uint32(b)+48)=d8
d9= *_i32(a,uint32(l4))
ea= *_i32(a,uint32(d9)+8)
m.T0[ea].(func(*base.Module,int32,int32,int32))(m,l4,b+48,5)
a=m.M
eb=m.ExcPending
if eb!=0{goto c
}
goto aQ
bC:d4= *_i32(a,uint32(l4))
d5= *_i32(a,uint32(d4)+8)
m.T0[d5].(func(*base.Module,int32,int32,int32))(m,l4,9155648,1)
a=m.M
d6=m.ExcPending
if d6!=0{goto c
}
goto J
goto J
}
func Fn36168(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var H,b8,n,d,b9,U,ca,i,cb,an,cc,g,e,b,V,o int32
var I,w,cd,J,x,ao,ce,ap,aq,cf,ar,as,at,y,h,au int32
var W,p,cg,ch,ci,cj,ck,cl,av,cm,aw,z,cn,co,cp,ax int32
var cq,ay,cr,cs,az,aA,X,q,ct,cu,cv,cw,cx,cy,aB,cz int32
var aC,A,cA,cB,cC,aD,cD,aE,cE,cF,aF,aG,r,cG,cH,cI int32
var cJ,cK,cL,aH,cM,aI,s,cN,cO,cP,cQ,cR,cS,aJ,cT,aK int32
var cU,cV,aL,aM,B,K,j,aN,aO,L,aP,aQ,Y,t,cW,aR int32
var aS,aT,aU,cX,aV,aW,aX,N,aY,f,Z,aZ,aa,a0,C,a1 int32
var cY,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,cZ,bd,D,be int32
var bf,bg,c0,ab,bh,bi,c1,bj,E,bk,O,bl,bm,bn,bo,bp int32
var bq,k,br,bs,ac,bt,c2,bu,F,bv,bw,bx,c3,ad,by,bz int32
var c4,bA,bB,P,Q,ae,bC,bD,bE,bF,bG,bH,bI,af,c5,bJ int32
var u,ag,ah,c6,bK,R,bL,c7,bM,ai,c8,c9,bN,bO,bP,v int32
var bQ,S,da,db,bR,bS,l,bT,bU,aj,bV,dc,bW,G,bX,bY int32
var bZ,dd,ak,b0,b1,de,b2,b3,T,al,b4,b5,df,am,b6,b7 int32
var dg,c int32
H=0
b8=m.G0
n=b8-16
m.G0=n
d= *_i32(a,uint32(l3)+8)
if l1<H{i=H
goto g
}
if uint32(l1)<=13{goto u
}
v:switch l1-4{case 0:goto w
default:i=0
case 5:goto x
case 8:U=589824
goto h
}
g:cb= *_i32(a,uint32(d)+52)
an=m.T0[cb].(func(*base.Module,int32,int32,int32)int32)(m,l1,n+8,n+12)
a=m.M
cc=m.ExcPending
if cc!=0{goto c
}
switch an+2{case 0:goto y
default:c=an
case 2:goto z
}
a:m.G0=n+16
return c
u:b9=int32(*_u8(a,uint32(l3)+2))
if b9&8!=0{i=1
goto g
}
goto v
h:ca= *_i32(a,uint32(l3))
i=base.B2i32(ca&U!=0)
goto g
x:U=786432
goto h
w:U=655360
goto h
b:c=0
goto a
e:if 0<e{goto A
}
b7=b
B:dg=Fn36144(m,l0+48,b7,-1)
a=m.M
c=dg
goto a
j:if uint32(b)<=uint32(l){goto e
}
bT=1
bU=l+bT
aj=l0+16
if(b-l)&bT!=0{goto C
}
bW=l
D:if bU==b{goto e
}
G=bW
E:bX=3
bY=536870908
bZ=aj+int32(uint32(G)>>(uint(bX)%32))&bY
dd= *_i32(a,uint32(bZ))
ak=1
*_i32(a,uint32(bZ))=int32(int64(dd)|int64(ak<<(uint(G)%32)))
b0=G+ak
b1=aj+int32(uint32(b0)>>(uint(bX)%32))&bY
de= *_i32(a,uint32(b1))
*_i32(a,uint32(b1))=int32(int64(de)|int64(ak<<(uint(b0)%32)))
b2=G+2
if b!=b2{G=b2
goto E
}
goto e
f:if e<=v{goto b
}
bQ=e-v
S=v<<3+g+8
F:da= *_i32(a,uint32(S-4))
db= *_i32(a,uint32(S))
bR=Fn36144(m,l0+48,da,db)
a=m.M
if bR!=0{c=bR
goto a
}
bS=bQ-1
if bS!=0{bQ=bS
S=S+8
goto F
}
goto b
G:bJ=0
u=bJ
ag=bJ
H:ah=g+ag<<3
c6= *_i32(a,uint32(ah)+4)
if uint32(c6)<=uint32(u){goto k
}
if uint32(b)<=uint32(u){goto e
}
if uint32(b)<uint32(u){goto I
}
bK=b
J:R=u
K:bL=l0+16+int32(uint32(R)>>3)&536870908
c7= *_i32(a,uint32(bL))
bM=1
*_i32(a,uint32(bL))=int32(int64(c7)|int64(bM<<(uint(R)%32)))
ai=R+bM
c8= *_i32(a,uint32(ah)+4)
if uint32(c8)<=uint32(ai){goto k
}
if ai!=bK{R=ai
goto K
}
goto e
L:if l2!=0{goto M
}
if e<=0{E=H
goto i
}
B=H
N:K=g+B<<3
j= *_i32(a,uint32(K)+4)
aN= *_i32(a,uint32(K)+8)
if uint32(aN)<uint32(j){goto l
}
aO=0
if 127<uint32(j){c=aO
goto a
}
if uint32(b)<uint32(j){goto O
}
L=b
P:aP=128
if uint32(j)<=uint32(aP){goto Q
}
aQ=j
R:Y=aN
t=j
S:if t==L{goto T
}
aU=l0+16+int32(uint32(t)>>3)&536870908
cX= *_i32(a,uint32(aU))
*_i32(a,uint32(aU))=int32(int64(cX)|int64(int32(1)<<(uint(t)%32)))
aV= *_i32(a,uint32(K)+8)
if uint32(aV)<=uint32(t){goto l
}
aW=t+1
if aW!=aQ{Y=aV
t=aW
goto S
}
c=aO
goto a
y:at= -11
if 14<uint32(l1){c=at
goto a
}
if i!=0{goto U
}
y=256
V:h= *_i32(a,uint32(d)+8)
au=int32(1)<<(uint(l1)%32)
if au&28510==0{goto W
}
X=l0+16
if l2!=0{goto X
}
r=0
Y:if base.B2i32(h==1)==0{goto Z
}
aa:cJ= *_i32(a,uint32(d)+48)
cK=m.T0[cJ].(func(*base.Module,int32,int32)int32)(m,r,l1)
a=m.M
cL=m.ExcPending
if cL!=0{goto c
}
if cK==0{goto m
}
aH=X+int32(uint32(r)>>3)&536870908
cM= *_i32(a,uint32(aH))
*_i32(a,uint32(aH))=int32(int64(cM)|int64(int32(1)<<(uint(r)%32)))
m:aI=r+1
if y!=aI{r=aI
goto Y
}
goto b
z:g= *_i32(a,uint32(n)+12)
e= *_i32(a,uint32(g))
b= *_i32(a,uint32(n)+8)
if i!=0{goto L
}
if l2!=0{goto ab
}
V=0
if e<=V{v=V
goto f
}
o=V
ac:I=g+o<<3
w= *_i32(a,uint32(I)+4)
cd= *_i32(a,uint32(I)+8)
if uint32(cd)<uint32(w){goto n
}
if uint32(b)<=uint32(w){v=o
goto f
}
if uint32(b)<uint32(w){goto ad
}
J=b
ae:x=w
af:ao=l0+16+int32(uint32(x)>>3)&536870908
ce= *_i32(a,uint32(ao))
*_i32(a,uint32(ao))=int32(int64(ce)|int64(int32(1)<<(uint(x)%32)))
ap= *_i32(a,uint32(I)+8)
if uint32(ap)<=uint32(x){goto n
}
aq=x+1
if J!=aq{x=aq
goto af
}
cf= *_i32(a,uint32(I)+4)
if uint32(J)<=uint32(cf){v=o
goto f
}
ar=Fn36144(m,l0+48,J,ap)
a=m.M
if ar!=0{c=ar
goto a
}
v=o+1
goto f
c:return 0
ab:if 0<e{goto G
}
l=0
goto j
ag:c=0
goto a
n:as=o+1
if as!=e{o=as
goto ac
}
goto ag
ad:J=w
goto ae
U:y=127
goto V
ah:s=0
ai:if base.B2i32(h==1)==0{goto aj
}
ak:cQ= *_i32(a,uint32(d)+48)
cR=m.T0[cQ].(func(*base.Module,int32,int32)int32)(m,s,l1)
a=m.M
cS=m.ExcPending
if cS!=0{goto c
}
if cR==0{goto o
}
aJ=W+int32(uint32(s)>>3)&536870908
cT= *_i32(a,uint32(aJ))
*_i32(a,uint32(aJ))=int32(int64(cT)|int64(int32(1)<<(uint(s)%32)))
o:aK=s+1
if y!=aK{s=aK
goto ai
}
if i|base.B2i32(h==1)!=0{goto b
}
cU= *_i32(a,uint32(d)+8)
if cU==1{goto b
}
cV= *_i32(a,uint32(d)+12)
if cV<=1{goto al
}
aL=0
am:aM=Fn36144(m,l0+48,aL,-1)
a=m.M
if aM!=0{c=aM
goto a
}
goto b
W:if au&4256==0{c=at
goto a
}
W=l0+16
if l2==0{goto ah
}
p=0
an:if base.B2i32(h==1)==0{goto ao
}
ap:cj= *_i32(a,uint32(d)+48)
ck=m.T0[cj].(func(*base.Module,int32,int32)int32)(m,p,l1)
a=m.M
cl=m.ExcPending
if cl!=0{goto c
}
if ck!=0{goto p
}
av=W+int32(uint32(p)>>3)&536870908
cm= *_i32(a,uint32(av))
*_i32(a,uint32(av))=int32(int64(cm)|int64(int32(1)<<(uint(p)%32)))
p:aw=p+1
if y!=aw{p=aw
goto an
}
if i==0{goto b
}
z=127
aq:if base.B2i32(h==1)==0{goto ar
}
as:ax=W+int32(uint32(z)>>3)&536870908
cq= *_i32(a,uint32(ax))
*_i32(a,uint32(ax))=int32(int64(cq)|int64(int32(1)<<(uint(z)%32)))
at:ay=z+1
if ay!=256{z=ay
goto aq
}
if h==1{goto b
}
cr= *_i32(a,uint32(d)+8)
if cr==1{goto b
}
cs= *_i32(a,uint32(d)+12)
if cs<=1{goto au
}
az=0
av:aA=Fn36144(m,l0+48,az,-1)
a=m.M
if aA==0{goto b
}
c=aA
goto a
ao:cg= *_i32(a,uint32(d)+24)
ch=m.T0[cg].(func(*base.Module,int32)int32)(m,p)
a=m.M
ci=m.ExcPending
if ci!=0{goto c
}
if ch!=1{goto p
}
goto ap
ar:cn= *_i32(a,uint32(d)+24)
co=m.T0[cn].(func(*base.Module,int32)int32)(m,z)
a=m.M
cp=m.ExcPending
if cp!=0{goto c
}
if co!=1{goto at
}
goto as
au:az=128
goto av
X:q=0
aw:if base.B2i32(h==1)==0{goto ax
}
ay:cw= *_i32(a,uint32(d)+48)
cx=m.T0[cw].(func(*base.Module,int32,int32)int32)(m,q,l1)
a=m.M
cy=m.ExcPending
if cy!=0{goto c
}
if cx!=0{goto q
}
aB=X+int32(uint32(q)>>3)&536870908
cz= *_i32(a,uint32(aB))
*_i32(a,uint32(aB))=int32(int64(cz)|int64(int32(1)<<(uint(q)%32)))
q:aC=q+1
if y!=aC{q=aC
goto aw
}
if i!=0{goto az
}
aA:if h==1{goto b
}
cE= *_i32(a,uint32(d)+8)
if cE==1{goto b
}
cF= *_i32(a,uint32(d)+12)
if cF<=1{goto aB
}
aF=0
aC:aG=Fn36144(m,l0+48,aF,-1)
a=m.M
if aG==0{goto b
}
c=aG
goto a
ax:ct= *_i32(a,uint32(d)+24)
cu=m.T0[ct].(func(*base.Module,int32)int32)(m,q)
a=m.M
cv=m.ExcPending
if cv!=0{goto c
}
if cu!=1{goto q
}
goto ay
az:A=127
aD:if base.B2i32(h==1)==0{goto aE
}
aF:aD=X+int32(uint32(A)>>3)&536870908
cD= *_i32(a,uint32(aD))
*_i32(a,uint32(aD))=int32(int64(cD)|int64(int32(1)<<(uint(A)%32)))
aG:aE=A+1
if aE!=256{A=aE
goto aD
}
goto aA
aE:cA= *_i32(a,uint32(d)+24)
cB=m.T0[cA].(func(*base.Module,int32)int32)(m,A)
a=m.M
cC=m.ExcPending
if cC!=0{goto c
}
if cB!=1{goto aG
}
goto aF
aB:aF=128
goto aC
Z:cG= *_i32(a,uint32(d)+24)
cH=m.T0[cG].(func(*base.Module,int32)int32)(m,r)
a=m.M
cI=m.ExcPending
if cI!=0{goto c
}
if cH!=1{goto m
}
goto aa
aj:cN= *_i32(a,uint32(d)+24)
cO=m.T0[cN].(func(*base.Module,int32)int32)(m,s)
a=m.M
cP=m.ExcPending
if cP!=0{goto c
}
if cO!=1{goto o
}
goto ak
al:aL=128
goto am
d:if e<=0{af=b
goto r
}
bB=e
P=g+8
Q=b
aH:ae= *_i32(a,uint32(P-4))
if 127<uint32(ae){af=Q
goto r
}
if uint32(Q)<uint32(ae){goto aI
}
aJ:bD=127
bE= *_i32(a,uint32(P))
if uint32(bD)<=uint32(bE){goto aK
}
bF=bE
aL:bG=1
bH=bF+bG
bI=bB-bG
if bI!=0{bB=bI
P=P+8
Q=bH
goto aH
}
af=bH
r:c5=Fn36144(m,l0+48,af,-1)
a=m.M
c=c5
goto a
s:if uint32(b)<=uint32(k){goto d
}
br=1
bs=k+br
ac=l0+16
if(b-k)&br!=0{goto aM
}
bu=k
aN:if bs==b{goto d
}
F=bu
aO:bv=3
bw=536870908
bx=ac+int32(uint32(F)>>(uint(bv)%32))&bw
c3= *_i32(a,uint32(bx))
ad=1
*_i32(a,uint32(bx))=int32(int64(c3)|int64(ad<<(uint(F)%32)))
by=F+ad
bz=ac+int32(uint32(by)>>(uint(bv)%32))&bw
c4= *_i32(a,uint32(bz))
*_i32(a,uint32(bz))=int32(int64(c4)|int64(ad<<(uint(by)%32)))
bA=F+2
if b!=bA{F=bA
goto aO
}
goto d
i:if e<=E{goto b
}
bk=e-E
O=E<<3+g+8
aP:bl= *_i32(a,uint32(O-4))
if 127<uint32(bl){goto b
}
bm=127
bn= *_i32(a,uint32(O))
if uint32(bm)<=uint32(bn){goto aQ
}
bo=bn
aR:bp=Fn36144(m,l0+48,bl,bo)
a=m.M
if bp!=0{c=bp
goto a
}
bq=bk-1
if bq!=0{bk=bq
O=O+8
goto aP
}
goto b
aS:N=l0+16
aY=0
f=aY
Z=aY
aT:aZ=g+Z<<3
aa= *_i32(a,uint32(aZ)+4)
if uint32(aa)<=127{goto aU
}
if uint32(b)<=uint32(f){goto d
}
ba=1
bb=f+ba
if(b-f)&ba!=0{goto aV
}
bd=f
aW:if bb==b{goto d
}
D=bd
aX:be=3
bf=536870908
bg=N+int32(uint32(D)>>(uint(be)%32))&bf
c0= *_i32(a,uint32(bg))
ab=1
*_i32(a,uint32(bg))=int32(int64(c0)|int64(ab<<(uint(D)%32)))
bh=D+ab
bi=N+int32(uint32(bh)>>(uint(be)%32))&bf
c1= *_i32(a,uint32(bi))
*_i32(a,uint32(bi))=int32(int64(c1)|int64(ab<<(uint(bh)%32)))
bj=D+2
if b!=bj{D=bj
goto aX
}
goto d
M:if 0<e{goto aS
}
k=0
goto s
aY:c=0
goto a
l:aX=B+1
if aX!=e{B=aX
goto N
}
goto aY
O:L=j
goto P
Q:aQ=aP
goto R
T:cW= *_i32(a,uint32(K)+4)
if uint32(L)<=uint32(cW){E=B
goto i
}
aR=127
if uint32(aR)<=uint32(Y){goto aZ
}
aS=Y
a0:aT=Fn36144(m,l0+48,L,aS)
a=m.M
if aT!=0{c=aT
goto a
}
E=B+1
goto i
aZ:aS=aR
goto a0
aU:if uint32(f)<uint32(aa){goto a1
}
a2:a4=127
a5= *_i32(a,uint32(aZ)+8)
if uint32(a4)<=uint32(a5){goto a3
}
a6=a5
a4:a7=1
a8=a6+a7
a9=Z+a7
if e!=a9{f=a8
Z=a9
goto aT
}
k=a8
goto s
a1:if uint32(b)<uint32(f){goto a5
}
a0=b
a6:C=f
a7:if C==a0{goto d
}
a1=N+int32(uint32(C)>>3)&536870908
cY= *_i32(a,uint32(a1))
a2=1
*_i32(a,uint32(a1))=int32(int64(cY)|int64(a2<<(uint(C)%32)))
a3=C+a2
if aa!=a3{C=a3
goto a7
}
goto a2
a5:a0=f
goto a6
a3:a6=a4
goto a4
aV:bc=N+int32(uint32(f)>>3)&536870908
cZ= *_i32(a,uint32(bc))
*_i32(a,uint32(bc))=int32(int64(cZ)|int64(int32(1)<<(uint(f)%32)))
bd=bb
goto aW
aQ:bo=bm
goto aR
aM:bt=ac+int32(uint32(k)>>3)&536870908
c2= *_i32(a,uint32(bt))
*_i32(a,uint32(bt))=int32(int64(c2)|int64(int32(1)<<(uint(k)%32)))
bu=bs
goto aN
aI:bC=Fn36144(m,l0+48,Q,ae-1)
a=m.M
if bC!=0{c=bC
goto a
}
goto aJ
aK:bF=bD
goto aL
a8:l=bO
goto j
k:c9= *_i32(a,uint32(ah)+8)
bN=1
bO=c9+bN
bP=ag+bN
if e!=bP{u=bO
ag=bP
goto H
}
goto a8
I:bK=u
goto J
C:bV=aj+int32(uint32(l)>>3)&536870908
dc= *_i32(a,uint32(bV))
*_i32(a,uint32(bV))=int32(int64(dc)|int64(int32(1)<<(uint(l)%32)))
bW=bU
goto D
A:b3=e
T=g+8
al=b
a9:b4= *_i32(a,uint32(T-4))
if uint32(al)<uint32(b4){goto ba
}
t:df= *_i32(a,uint32(T))
am=df+1
if am==0{goto b
}
b6=b3-1
if b6!=0{b3=b6
T=T+8
al=am
goto a9
}
b7=am
goto B
ba:b5=Fn36144(m,l0+48,al,b4-1)
a=m.M
if b5!=0{c=b5
goto a
}
goto t
goto t
}
func Fn36760(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ac,bb,c,d,bc,bd,q,be,bf,ad,bg,ae,bh,A,u,bi int32
var B,v,w,bj,af,bk,ag,bl,bm,C,ah,ai,D,E,x,aj int32
var F,bn,ak,bo,bp,G,al,am,bq,H,r,I,an,br,bs,ao int32
var bt,bu,bv,ap,bw,J,s,bx,by,bz,bA,bB,K,g,bC,L int32
var l,aq,N,bD,ar,bE,b,bF,bG,bH,bI,i,as,O,bJ,at int32
var P,bK,au,bL,bM,bN,bO,bP,bQ,bR,bS,y,bT,bU,bV,bW int32
var av,Q,j,bX,aw,ax,bY,e,ay,k,az,aA,aB,R,bZ,aC int32
var n,aD,S,b0,aE,b1,aF,b2,b3,b4,b5,b6,b7,aG,b8,b9 int32
var ca,aH,cb,cc,cd,aI,ce,cf,cg,aJ,ch,ci,cj,aK,ck,cl int32
var cm,aL,cn,co,cp,aM,cq,cr,cs,aN,ct,cu,cv,aO,cw,cx int32
var cy,aP,cz,z,cA,cB,aQ,T,cC,cD,h,U,cE,aR,aS,cF int32
var cG,aT,cH,cI,aU,cJ,cK,cL,cM,aV,cN,V,aW,cO,cP,cQ int32
var aX,cR,cS,cT,cU,cV,cW,cX,cY,cZ,aY,aZ,c0,c1,a0,c2 int32
var c3,a1,c4,c5,c6,c7,a2,c8,W,a3,c9,da,db,a4,dc,dd int32
var de,df,dg,dh,di,dj,dk,a5,X,t,dl,a6,dm,dn,do,Y int32
var Z,dp,dq,dr,ds,dt,du,a7,dv,aa,a8,dw,dx,dy,o,dz int32
var dA,dB,ab,dC,dD,dE,dF,dG,dH,dI,dJ,a9,ba,dK,f int32
var p int64
ac=0
bb=m.G0
c=bb-160
m.G0=c
d= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l4))=ac
*_i32(a,uint32(l5))=ac
bc= *_i32(a,uint32(l0))
switch bc{case 0:goto D
case 1:goto E
case 2:goto F
case 3:goto G
default:}
Fn36713(m,d,8892365,0)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
f=1
b:m.G0=c+160
return f
m:Fn36713(m,d,ba,0)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
f=1
goto b
n:Fn36713(m,d,8763718,0)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
a9=1
*_u8(a,uint32(d)+216)=uint8(a9)
f=a9
goto b
e:dz= *_i32(a,uint32(c)+108)
Fn38023(m,dz)
a=m.M
dA= *_i32(a,uint32(c)+112)
Fn38023(m,dA)
a=m.M
dB= *_i32(a,uint32(c)+116)
Fn38023(m,dB)
a=m.M
ab=1
if o==0{f=ab
goto b
}
dC= *_i32(a,uint32(d)+212)
if dC!=0{goto H
}
dD= *_i32(a,uint32(d)+664)
if dD==0{goto I
}
J: *_i32(a,uint32(l0))=2
f=3
goto b
o:o=0
goto e
f:a7= *_i32(a,uint32(c)+112)
if a7==0{goto p
}
dv= *_i32(a,uint32(d)+208)
if dv!=0{goto p
}
*_i32(a,uint32(d)+208)=a7
*_i32(a,uint32(c)+112)=0
p:aa= *_i32(a,uint32(c)+108)
if aa==0{goto K
}
dx=Fn37990(m,aa,8763496)
a=m.M
if dx==0{goto L
}
*_i32(a,uint32(c)+16)=aa
Fn36713(m,d,8625602,c+16)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
goto o
G:Fn36713(m,d,8645539,0)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
f=1
goto b
F:dr= *_i32(a,uint32(d)+212)
if dr!=0{goto n
}
Fn36713(m,d,8763818,0)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
f=1
goto b
E:if l1!=0{goto M
}
ap=9844350
bw=Fn37997(m,ap)
a=m.M
J=bw+1
s=Fn38022(m,J)
a=m.M
if s==0{goto q
}
if J==0{goto q
}
base.MemoryCopy(m,s,ap,J)
q: *_i32(a,uint32(l4))=s
if s==0{goto N
}
by=Fn37997(m,s)
a=m.M
*_i32(a,uint32(l5))=by
*_i32(a,uint32(c)+152)=0
p=0
*_i64(a,uint32(c)+144)=p
*_i64(a,uint32(c)+112)=p
*_i64(a,uint32(c)+104)=p
*_i64(a,uint32(c)+96)=p
*_i64(a,uint32(c)+88)=p
*_i64(a,uint32(c)+80)=p
bz=Fn37997(m,l2)
a=m.M
if bz!=l3{goto O
}
bA=Fn36844(m,6,l2,l3)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA!=l3{goto P
}
K=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(68)))
g=Fn38022(m,K)
a=m.M
if g==0{goto g
}
bC=int32(*_u8(a,uint32(g-4)))
if bC&3==0{goto g
}
if K==0{goto g
}
base.MemoryFill(m,g,int32(0),K)
g:if g!=0{goto Q
}
b=28253452
R:bF=int32(*_u8(a,uint32(b)+24))
if bF==1{goto S
}
T:bI= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=bI&-5|4
U:i=c+80|4
as=256
O=Fn38022(m,as)
a=m.M
*_i32(a,uint32(i))=O
if O==0{goto V
}
bJ=0
*_u8(a,uint32(O))=uint8(bJ)
at=as
W: *_i32(a,uint32(i)+4)=0
*_i32(a,uint32(i)+8)=at
*_i32(a,uint32(c)+140)=23376
*_i32(a,uint32(c)+128)=23377
*_i32(a,uint32(c)+124)=23378
*_i32(a,uint32(c)+156)=23379
*_i32(a,uint32(c)+136)=23380
*_i32(a,uint32(c)+132)=23381
*_i32(a,uint32(c)+120)=c+80
P=c+120
if b==28253452{j=16
goto h
}
bK=int32(*_u8(a,uint32(b)+24))
if bK!=0{j=2
goto h
}
au=Fn36780(m,b)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if au!=0{Q=au
goto r
}
bM= *_i32(a,uint32(b)+28)
switch bM-3{case 0:goto X
default:case 2:goto Y
}
bR=Fn36783(m,b,P)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
y=bR
s:if y!=0{Q=y
goto r
}
bT= *_i32(a,uint32(b)+28)
if bT==12{goto Z
}
bW= *_i32(a,uint32(b)+12)
if bW!=0{goto aa
}
av=11
ab:Q=av
r:j=Q
h:if j==0{goto t
}
if j==23{goto ac
}
bY=m.G0
e=bY-192
m.G0=e
ay=8402340
if j==16{h=ay
goto c
}
if b==28253452{h=ay
goto c
}
k= *_i32(a,uint32(b)+64)
if k!=0{goto ad
}
n=Fn38022(m,12)
a=m.M
if n!=0{goto ae
}
af: *_i32(a,uint32(b)+64)=n
ag:switch j-2{case 0:goto ah
case 1:h=9489663
goto c
case 2:goto ai
case 3:goto aj
case 4:goto ak
case 5:goto al
case 6:goto am
case 7:goto an
case 8:goto ao
case 9:goto ap
case 10:goto aq
case 11:goto ar
case 12:goto as
case 13:goto at
default:case 15:goto au
case 16:goto av
case 17:goto aw
case 19:goto ax
case 20:goto ay
}
d:z= *_i32(a,uint32(b)+64)
if z==0{goto az
}
cA= *_i32(a,uint32(z)+4)
if cA!=0{T=z
goto u
}
*_i32(a,uint32(e))=j
Fn36745(m,z,9105437,e)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
aQ= *_i32(a,uint32(b)+64)
if aQ!=0{T=aQ
goto u
}
h=8715052
c:m.G0=e+192
if h==0{goto t
}
U=h
v: *_i32(a,uint32(c)+64)=U
Fn36713(m,d,8626628,c- -64)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
aR= *_i32(a,uint32(i))
if aR!=26626304{goto aA
}
aB: *_i64(a,uint32(i)+4)=0
*_i32(a,uint32(i))=26626304
aS=0
if b==aS{goto i
}
if b==28253452{goto i
}
cF=int32(*_u8(a,uint32(b)+36))
if cF&2!=0{goto aC
}
aD:aT= *_i32(a,uint32(b)+64)
if aT!=0{goto aE
}
aF:cH=int32(*_u8(a,uint32(b)+24))
if cH==1{goto aG
}
aH:cZ=int32(*_u8(a,uint32(b)+36))
if cZ&1!=0{goto aI
}
base.MemoryFill(m,b,int32(0),int32(68))
i:goto o
D:bd= *_i32(a,uint32(d)+192)
if bd!=0{goto j
}
q= *_i32(a,uint32(d)+188)
if q==0{w=8510117
goto k
}
be= *_i32(a,uint32(d)+200)
if be==0{w=8510117
goto k
}
bf=Fn38006(m,q,9437310)
a=m.M
if bf!=0{goto aJ
}
bi=Fn37997(m,q)
a=m.M
B=bi+1
v=Fn38022(m,B)
a=m.M
if v==0{goto w
}
if B==0{goto w
}
base.MemoryCopy(m,v,q,B)
w: *_i32(a,uint32(d)+192)=v
if v!=0{goto j
}
w=8402340
k:Fn36713(m,d,w,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
f=1
goto b
j:af= *_i32(a,uint32(d)+212)
if af!=0{goto aK
}
bk= *_i32(a,uint32(d)+196)
if bk==0{goto aL
}
bl=Fn36762(m,d,l0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{goto aM
}
C= *_i32(a,uint32(d)+212)
if C!=0{goto aN
}
ah=9844351
aO:if C!=0{goto aP
}
ai=9844351
aQ:D=ah
E=ai
x:x=c+120
aj=256
F=Fn38022(m,aj)
a=m.M
*_i32(a,uint32(x))=F
if F==0{goto aR
}
bn=0
*_u8(a,uint32(F))=uint8(bn)
ak=aj
aS: *_i32(a,uint32(x)+4)=0
*_i32(a,uint32(x)+8)=ak
*_i32(a,uint32(c)+4)=E
*_i32(a,uint32(c))=D
Fn36745(m,c+120,9844236,c)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(c)+128)
if bp==0{goto aT
}
am= *_i32(a,uint32(c)+120)
bq=Fn37997(m,am)
a=m.M
H=bq+1
r=Fn38022(m,H)
a=m.M
if r==0{goto y
}
if H==0{goto y
}
base.MemoryCopy(m,r,am,H)
y:I=c+120
an= *_i32(a,uint32(I))
if an!=26626304{goto aU
}
aV: *_i64(a,uint32(I)+4)=0
*_i32(a,uint32(I))=26626304
if r!=0{goto aW
}
aX:Fn36713(m,d,8402340,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(l4))=0
f=1
goto b
aJ:ad=Fn36761(m,d,q)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(d)+192)=ad
if ad==0{goto aY
}
ae= *_i32(a,uint32(d)+188)
bh=Fn37997(m,ae)
a=m.M
A=bh+1
u=Fn38022(m,A)
a=m.M
if u==0{goto z
}
if A==0{goto z
}
base.MemoryCopy(m,u,ae,A)
z: *_i32(a,uint32(d)+196)=u
if u!=0{goto j
}
w=8402340
goto k
a:return 0
aY:f=1
goto b
aK:D=9604975
E=af
goto x
aL:ag=9844351
D=ag
E=ag
goto x
aM:f=1
goto b
aN:ah=9604975
goto aO
aP:ai=C
goto aQ
aR: *_i32(a,uint32(x))=26626304
ak=0
goto aS
aW: *_i32(a,uint32(l4))=r
bs=Fn37997(m,r)
a=m.M
*_i32(a,uint32(l5))=bs
*_i32(a,uint32(l0))=1
ao=2
bt= *_i32(a,uint32(d)+212)
if bt==0{f=ao
goto b
}
bu=1
*_u8(a,uint32(d)+660)=uint8(bu)
f=ao
goto b
aT:G=c+120
al= *_i32(a,uint32(G))
if al!=26626304{goto aZ
}
a0: *_i64(a,uint32(G)+4)=0
*_i32(a,uint32(G))=26626304
goto aX
aZ:Fn38023(m,al)
a=m.M
goto a0
aU:Fn38023(m,an)
a=m.M
goto aV
M:Fn36713(m,d,9146034,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
f=1
goto b
N:Fn36713(m,d,8402340,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
f=1
goto b
O:ba=9072790
goto m
P:ba=9370870
goto m
Q:L=1
*_i32(a,uint32(g)+36)=L
*_i32(a,uint32(g)+44)=l2
*_i32(a,uint32(g)+64)=0
*_i32(a,uint32(g)+16)=l2
*_i32(a,uint32(g)+40)=L
*_i32(a,uint32(g))=l2
*_u8(a,uint32(g)+56)=uint8(L)
*_i32(a,uint32(g)+8)=6
*_i32(a,uint32(g)+4)=l3
l=Fn38022(m,12)
a=m.M
if l!=0{goto a1
}
a2: *_i32(a,uint32(g)+60)=l
bE= *_i32(a,uint32(g)+36)
*_i32(a,uint32(g)+36)=bE|2
b=g
goto R
a1:aq=256
N=Fn38022(m,aq)
a=m.M
*_i32(a,uint32(l))=N
if N==0{goto a3
}
bD=0
*_u8(a,uint32(N))=uint8(bD)
ar=aq
a4: *_i32(a,uint32(l)+4)=0
*_i32(a,uint32(l)+8)=ar
goto a2
a3: *_i32(a,uint32(l))=26626304
ar=0
goto a4
S:bG= *_i32(a,uint32(b)+52)
bH=int32(*_u8(a,uint32(bG)))
if bH!=0{goto U
}
goto T
V: *_i32(a,uint32(i))=26626304
at=0
goto W
t:aY= *_i32(a,uint32(i))
if aY!=26626304{goto a5
}
a6: *_i64(a,uint32(i)+4)=0
*_i32(a,uint32(i))=26626304
aZ=0
if b==aZ{goto l
}
if b==28253452{goto l
}
c0=int32(*_u8(a,uint32(b)+36))
if c0&2!=0{goto a7
}
a8:a0= *_i32(a,uint32(b)+64)
if a0!=0{goto a9
}
ba:c2=int32(*_u8(a,uint32(b)+24))
if c2==1{goto bb
}
bc:dk=int32(*_u8(a,uint32(b)+36))
if dk&1!=0{goto bd
}
base.MemoryFill(m,b,int32(0),int32(68))
l:a5= *_i32(a,uint32(c)+116)
if a5==0{goto f
}
X=0
t=Fn36761(m,d,a5)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if t==0{o=X
goto e
}
a6= *_i32(a,uint32(d)+192)
dm=Fn37990(m,a6,t)
a=m.M
if dm!=0{goto be
}
Fn38023(m,t)
a=m.M
Y= *_i32(a,uint32(c)+116)
Z= *_i32(a,uint32(d)+196)
if Z==0{goto bf
}
dp=Fn37990(m,Z,Y)
a=m.M
if dp==0{goto f
}
*_i32(a,uint32(c)+36)=Z
*_i32(a,uint32(c)+32)=Y
Fn36713(m,d,9522375,c+32)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
o=X
goto e
Y:bP=Fn36782(m,b,P)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
y=bP
goto s
X:bN=Fn36781(m,b,P)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
y=bN
goto s
Z:bU=Fn36780(m,b)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
j=bU
goto h
aa:av=9
goto ab
ac:bX= *_i32(a,uint32(c)+92)
if bX==0{goto bg
}
aw= *_i32(a,uint32(c)+80)
if aw!=0{goto bh
}
ax=9337702
bi:U=ax
goto v
bg:U=8402340
goto v
bh:ax=aw
goto bi
ad:if k!=0{goto bj
}
A:goto ag
bj:az= *_i32(a,uint32(k))
if az!=26626304{goto bk
}
aB=256
R=Fn38022(m,aB)
a=m.M
*_i32(a,uint32(k))=R
if R==0{goto bl
}
bZ=0
*_u8(a,uint32(R))=uint8(bZ)
aC=aB
bm: *_i32(a,uint32(k)+4)=0
*_i32(a,uint32(k)+8)=aC
goto A
bk:aA=0
*_i32(a,uint32(k)+4)=aA
*_u8(a,uint32(az))=uint8(aA)
goto A
bl: *_i32(a,uint32(k))=26626304
aC=0
goto bm
ae:aD=256
S=Fn38022(m,aD)
a=m.M
*_i32(a,uint32(n))=S
if S==0{goto bn
}
b0=0
*_u8(a,uint32(S))=uint8(b0)
aE=aD
bo: *_i32(a,uint32(n)+4)=0
*_i32(a,uint32(n)+8)=aE
goto af
bn: *_i32(a,uint32(n))=26626304
aE=0
goto bo
ai:cx= *_i32(a,uint32(b)+64)
cy= *_i32(a,uint32(b)+16)
aP= *_i32(a,uint32(b)+12)
*_i32(a,uint32(e)+20)=aP
*_i32(a,uint32(e)+16)=cy-aP
Fn36745(m,cx,9476523,e+16)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
goto d
ay:h=9471988
goto c
ax:h=9472040
goto c
aw:h=9488609
goto c
av:h=9448783
goto c
au:h=9443521
goto c
at:cu= *_i32(a,uint32(b)+64)
cv= *_i32(a,uint32(b)+16)
aO= *_i32(a,uint32(b)+12)
*_i32(a,uint32(e)+180)=aO
*_i32(a,uint32(e)+176)=cv-aO
Fn36745(m,cu,9476559,e+176)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto d
as:cr= *_i32(a,uint32(b)+64)
cs= *_i32(a,uint32(b)+16)
aN= *_i32(a,uint32(b)+12)
*_i32(a,uint32(e)+164)=aN
*_i32(a,uint32(e)+160)=cs-aN
Fn36745(m,cr,9509759,e+160)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto d
ar:co= *_i32(a,uint32(b)+64)
cp= *_i32(a,uint32(b)+16)
aM= *_i32(a,uint32(b)+12)
*_i32(a,uint32(e)+148)=aM
*_i32(a,uint32(e)+144)=cp-aM
Fn36745(m,co,9509875,e+144)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto d
aq:cl= *_i32(a,uint32(b)+64)
cm= *_i32(a,uint32(b)+16)
aL= *_i32(a,uint32(b)+12)
*_i32(a,uint32(e)+132)=aL
*_i32(a,uint32(e)+128)=cm-aL
Fn36745(m,cl,9509833,e+128)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
goto d
ap:h=9441579
goto c
ao:ci= *_i32(a,uint32(b)+64)
cj= *_i32(a,uint32(b)+16)
aK= *_i32(a,uint32(b)+12)
*_i32(a,uint32(e)+116)=aK
*_i32(a,uint32(e)+112)=cj-aK
Fn36745(m,ci,9509794,e+112)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto d
am:cf= *_i32(a,uint32(b)+64)
cg= *_i32(a,uint32(b)+16)
aJ= *_i32(a,uint32(b)+12)
*_i32(a,uint32(e)+100)=aJ
*_i32(a,uint32(e)+96)=cg-aJ
Fn36745(m,cf,9510002,e+96)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto d
al:cc= *_i32(a,uint32(b)+64)
cd= *_i32(a,uint32(b)+16)
aI= *_i32(a,uint32(b)+12)
*_i32(a,uint32(e)+84)=aI
*_i32(a,uint32(e)+80)=cd-aI
Fn36745(m,cc,9509963,e+80)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto d
ak:b9= *_i32(a,uint32(b)+64)
ca= *_i32(a,uint32(b)+16)
aH= *_i32(a,uint32(b)+12)
*_i32(a,uint32(e)+68)=aH
*_i32(a,uint32(e)+64)=ca-aH
Fn36745(m,b9,9509914,e- -64)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto d
an:b6= *_i32(a,uint32(b)+64)
b7= *_i32(a,uint32(b)+16)
aG= *_i32(a,uint32(b)+12)
*_i32(a,uint32(e)+52)=aG
*_i32(a,uint32(e)+48)=b7-aG
Fn36745(m,b6,9509718,e+48)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto d
aj:b2= *_i32(a,uint32(b)+64)
b3= *_i32(a,uint32(b)+16)
b4=int32(*_u8(a,uint32(b3)))
*_i32(a,uint32(e)+32)=b4
Fn36745(m,b2,9478013,e+32)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto d
ah:b1=int32(*_u8(a,uint32(b)+24))
if b1!=0{goto bp
}
aF=9454255
bq:h=aF
goto c
bp:aF=9454302
goto bq
az:h=8715052
goto c
u:cC= *_i32(a,uint32(T)+8)
if cC!=0{cD= *_i32(a,uint32(T))
h=cD
goto c
}
h=8715052
goto c
aA:Fn38023(m,aR)
a=m.M
goto aB
aC:cG= *_i32(a,uint32(b)+60)
Fn36740(m,cG)
a=m.M
goto aD
aE:Fn36740(m,aT)
a=m.M
goto aF
aG:cI= *_i32(a,uint32(b)+52)
aU=4
Fn36741(m,cI+aU)
a=m.M
cJ= *_i32(a,uint32(b)+52)
Fn38023(m,cJ)
a=m.M
cK= *_i32(a,uint32(b)+48)
cL= *_i32(a,uint32(cK)+4)
Fn38023(m,cL)
a=m.M
cM=int32(*_u8(a,uint32(b)+36))
if cM&aU==0{goto B
}
aV=0
cN= *_i32(a,uint32(b)+32)
if cN<aV{goto B
}
V=aV
aW=aS
br:cO= *_i32(a,uint32(b)+48)
cP= *_i32(a,uint32(cO)+12)
cQ= *_i32(a,uint32(cP+V))
Fn38023(m,cQ)
a=m.M
aX=aW+1
cR= *_i32(a,uint32(b)+32)
if aX<=cR{V=V+4
aW=aX
goto br
}
B:cS= *_i32(a,uint32(b)+48)
cT= *_i32(a,uint32(cS)+12)
Fn38023(m,cT)
a=m.M
cU= *_i32(a,uint32(b)+48)
cV= *_i32(a,uint32(cU)+16)
Fn38023(m,cV)
a=m.M
cW= *_i32(a,uint32(b)+48)
cX= *_i32(a,uint32(cW)+24)
Fn38023(m,cX)
a=m.M
cY= *_i32(a,uint32(b)+48)
Fn38023(m,cY)
a=m.M
goto aH
aI:Fn38023(m,b)
a=m.M
goto i
a5:Fn38023(m,aY)
a=m.M
goto a6
a7:c1= *_i32(a,uint32(b)+60)
Fn36740(m,c1)
a=m.M
goto a8
a9:Fn36740(m,a0)
a=m.M
goto ba
bb:c3= *_i32(a,uint32(b)+52)
a1=4
Fn36741(m,c3+a1)
a=m.M
c4= *_i32(a,uint32(b)+52)
Fn38023(m,c4)
a=m.M
c5= *_i32(a,uint32(b)+48)
c6= *_i32(a,uint32(c5)+4)
Fn38023(m,c6)
a=m.M
c7=int32(*_u8(a,uint32(b)+36))
if c7&a1==0{goto C
}
a2=0
c8= *_i32(a,uint32(b)+32)
if c8<a2{goto C
}
W=a2
a3=aZ
bs:c9= *_i32(a,uint32(b)+48)
da= *_i32(a,uint32(c9)+12)
db= *_i32(a,uint32(da+W))
Fn38023(m,db)
a=m.M
a4=a3+1
dc= *_i32(a,uint32(b)+32)
if a4<=dc{W=W+4
a3=a4
goto bs
}
C:dd= *_i32(a,uint32(b)+48)
de= *_i32(a,uint32(dd)+12)
Fn38023(m,de)
a=m.M
df= *_i32(a,uint32(b)+48)
dg= *_i32(a,uint32(df)+16)
Fn38023(m,dg)
a=m.M
dh= *_i32(a,uint32(b)+48)
di= *_i32(a,uint32(dh)+24)
Fn38023(m,di)
a=m.M
dj= *_i32(a,uint32(b)+48)
Fn38023(m,dj)
a=m.M
goto bc
bd:Fn38023(m,b)
a=m.M
goto l
be:dn= *_i32(a,uint32(c)+116)
*_i32(a,uint32(c)+48)=dn
*_i32(a,uint32(c)+52)=t
*_i32(a,uint32(c)+56)=a6
Fn36713(m,d,9520718,c+48)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
Fn38023(m,t)
a=m.M
o=X
goto e
bf: *_i32(a,uint32(d)+196)=Y
*_i32(a,uint32(c)+116)=0
goto f
K:a8=0
Fn36713(m,d,8530246,a8)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
o=a8
goto e
L:o=1
goto e
H: *_i32(a,uint32(l0))=3
f=2
goto b
I:dE= *_i32(a,uint32(d)+196)
if dE==0{goto bt
}
dG=Fn36762(m,d,l0)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
if dG==0{f=ab
goto b
}
dI= *_i32(a,uint32(d)+212)
if dI!=0{goto n
}
goto J
bt:Fn36713(m,d,9073874,0)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
f=ab
goto b
}
func Fn36987(m*base.Module,l0 int32){a:=m.M
var bI,ah,ai,aj,O,p,ak,X,al,o,am,Y,an,P,ao,ap int32
var aq,ar,Z,aa,as,at,au,av,aw,ax,ay,az,ab,ac,aA,aB int32
var aC int32
var q,f,bJ,bK,l,ad,aD,c,aE,b,r,bL,s,d,t,g int64
var bM,n,bN,u,v,h,bO,bP,w,i,bQ,Q,x,j,bR,bS int64
var G,y,k,aF,aG,e,bT,bU,aH,aI,aJ,aK,aL,aM,bV,bW int64
var H,aN,aO,aP,aQ,z,bX,bY,aR,aS,aT,aU,A,aV,aW,aX int64
var aY,bZ,b0,aZ,a0,a1,a2,B,C,a3,a4,a5,a6,b1,b2,b3 int64
var a7,a8,D,a9,ba,bb,bc,bd,be,E,b4,b5,b6,bf,bg,bh int64
var bi,b7,b8,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv int64
var bw,bx,ae,F,R,b9,I,by,ca,cb,bz,af,cc,S,cd,bA int64
var bB,ce,J,bC,cf,cg,bD,bE,ch,K,ci,bF,cj,bG,ck,T int64
var cl,cm,L,cn,co,cp,U,cq,cr,V,cs,ct,N,cu,cv,cw int64
var W,cx,cy,bH,ag,cz,cA,cB,cC int64
bI= *_i32(a,uint32(l0+60))
ah=3
q=base.I64_extend_i32_u(int32(uint32(bI)>>(uint(ah)%32)))
f= -683901
bJ=int64(*_u16(a,uint32(l0+42)))
ai=l0+44
bK=int64(*_u8(a,uint32(ai)))
l=16
ad=2031616
aD=q*f+(bJ|bK<<(uint(l)%64)&ad)
c= -1048576
aE=aD-c
b=21
aj= *_i32(a,uint32(ai))
O=5
p=2097151
r=aE>>(uint(b)%64)+base.I64_extend_i32_u(int32(uint32(aj)>>(uint(O)%32))&p)
ak=l0+49
bL=int64(*_u32(a,uint32(ak)))
s=7
d=2097151
t=int64(uint64(bL)>>(uint(s)%64))&d
g= -997805
X=l0+23
al= *_i32(a,uint32(X))
o=24
am=l0+27
bM=int64(*_u8(a,uint32(am)))
n=8
Y=l0+28
bN=int64(*_u8(a,uint32(Y)))
u=2
an= *_i32(a,uint32(l0+52))
P=4
v=base.I64_extend_i32_u(int32(uint32(an)>>(uint(P)%32))&p)
h=654183
bO=int64(*_u8(a,uint32(l0+48)))
bP=int64(*_u8(a,uint32(ak)))
w=int64(uint64(base.I64_extend_i32_u(int32(uint32(aj)>>(uint(o)%32)))|bO<<(uint(n)%64)|bP<<(uint(l)%64))>>(uint(u)%64))&d
i=136657
ao=l0+57
bQ=int64(*_u32(a,uint32(ao)))
Q=6
x=int64(uint64(bQ)>>(uint(Q)%64))&d
j=666643
bR=int64(*_u8(a,uint32(l0+56)))
bS=int64(*_u8(a,uint32(ao)))
G=1
y=int64(uint64(base.I64_extend_i32_u(int32(uint32(an)>>(uint(o)%32)))|bR<<(uint(n)%64)|bS<<(uint(l)%64))>>(uint(G)%64))&d
k=470296
aF=t*g+int64(uint64(base.I64_extend_i32_u(int32(uint32(al)>>(uint(o)%32)))|bM<<(uint(n)%64)|bN<<(uint(l)%64))>>(uint(u)%64))&d+v*h+w*i+x*j+y*k
aG=aF-c
e= -2097152
ap=l0+21
bT=int64(*_u16(a,uint32(ap)))
bU=int64(*_u8(a,uint32(X)))
aH=t*k+(bT|bU<<(uint(l)%64)&ad)+v*j+w*h
aI=aH-c
aJ=base.I64_extend_i32_u(int32(uint32(al)>>(uint(O)%32))&p)+t*h+v*k+w*g+y*j+int64(uint64(aI)>>(uint(b)%64))
aK=aJ-c
aL=r*f+aF-aG&e+aK>>(uint(b)%64)
aM=aL-c
aq=l0+36
ar= *_i32(a,uint32(aq))
bV=int64(*_u8(a,uint32(l0+40)))
bW=int64(*_u8(a,uint32(l0+41)))
H=3
Z=6
aN=base.I64_extend_i32_u(int32(uint32(ar)>>(uint(Z)%32))&p)+q*g+x*i+y*f
aO=aN-c
aP=q*i+int64(uint64(base.I64_extend_i32_u(int32(uint32(ar)>>(uint(o)%32)))|bV<<(uint(n)%64)|bW<<(uint(l)%64))>>(uint(H)%64))+x*f+aO>>(uint(b)%64)
aQ=aP-c
z=aD-aE&e+aQ>>(uint(b)%64)
aa=l0+15
as= *_i32(a,uint32(aa))
at=l0+19
bX=int64(*_u8(a,uint32(at)))
au=l0+20
bY=int64(*_u8(a,uint32(au)))
aR=base.I64_extend_i32_u(int32(uint32(as)>>(uint(Z)%32))&p)+w*j
aS=aR-c
aT=t*j+int64(uint64(base.I64_extend_i32_u(int32(uint32(as)>>(uint(o)%32)))|bX<<(uint(n)%64)|bY<<(uint(l)%64))>>(uint(H)%64))+w*k+int64(uint64(aS)>>(uint(b)%64))
aU=aT-c
A=aP-aQ&e
aV=aH-aI&17592183947264+int64(uint64(aU)>>(uint(b)%64))+r*g+z*i+A*f
aW=aV-c
aX=aJ+r*i-aK&e+z*f+aW>>(uint(b)%64)
aY=aX-c
av=l0+31
aw= *_i32(a,uint32(av))
bZ=int64(*_u8(a,uint32(l0+35)))
b0=int64(*_u8(a,uint32(aq)))
aZ=base.I64_extend_i32_u(int32(uint32(aw)>>(uint(P)%32))&p)+t*f+v*i+q*k+x*h+y*g
a0=aZ-c
a1=v*f+int64(uint64(base.I64_extend_i32_u(int32(uint32(aw)>>(uint(o)%32)))|bZ<<(uint(n)%64)|b0<<(uint(l)%64))>>(uint(G)%64))&d+q*h+x*g+y*i+a0>>(uint(b)%64)
a2=a1-c
B=aN-aO&e+a2>>(uint(b)%64)
C=a1-a2&e
a3=aR-aS&8796090925056+r*k+z*h+A*g+B*i+C*f
a4=a3-c
a5=aT-aU&9223372036852678656+r*h+z*g+A*i+B*f+a4>>(uint(b)%64)
a6=a5-c
ax=l0+10
ay= *_i32(a,uint32(ax))
az=l0+14
b1=int64(*_u8(a,uint32(az)))
b2=int64(*_u8(a,uint32(aa)))
b3=int64(*_u32(a,uint32(Y)))
a7=t*i+int64(uint64(b3)>>(uint(s)%64))&d+v*g+w*f+q*j+x*k+y*h+aG>>(uint(b)%64)
a8=a7-c
D=aZ-a0&e+a8>>(uint(b)%64)
a9=base.I64_extend_i32_u(int32(uint32(ay)>>(uint(P)%32))&p)+z*j+A*k+B*h+C*g+D*i
ba=a9-c
bb=r*j+int64(uint64(base.I64_extend_i32_u(int32(uint32(ay)>>(uint(o)%32)))|b1<<(uint(n)%64)|b2<<(uint(l)%64))>>(uint(G)%64))&d+z*k+A*h+B*g+C*i+D*f+ba>>(uint(b)%64)
bc=bb-c
bd=a7-a8&e+aM>>(uint(b)%64)
be=bd-c
E=be>>(uint(b)%64)
ab=l0+7
b4=int64(*_u32(a,uint32(ab)))
ac=l0+2
aA= *_i32(a,uint32(ac))
aB=l0+Z
b5=int64(*_u8(a,uint32(aB)))
b6=int64(*_u8(a,uint32(ab)))
bf=B*j+int64(uint64(base.I64_extend_i32_u(int32(uint32(aA)>>(uint(o)%32)))|b5<<(uint(n)%64)|b6<<(uint(l)%64))>>(uint(u)%64))&d+C*k+D*h
bg=bf-c
bh=A*j+int64(uint64(b4)>>(uint(s)%64))&d+B*k+C*h+D*g+bg>>(uint(b)%64)
bi=bh-c
b7=int64(*_u16(a,uint32(l0)))
b8=int64(*_u8(a,uint32(ac)))
bj=D*j+(b7|b8<<(uint(l)%64)&ad)
bk=bj-c
bl=base.I64_extend_i32_u(int32(uint32(aA)>>(uint(O)%32))&p)+C*j+D*k+bk>>(uint(b)%64)
bm=bl-c
bn=bj-bk&e+E*j
bo=E*k+bl-bm&e+bn>>(uint(b)%64)
bp=E*h+bf-bg&e+bm>>(uint(b)%64)+bo>>(uint(b)%64)
bq=bh+E*g-bi&e+bp>>(uint(b)%64)
br=E*i+a9-ba&e+bi>>(uint(b)%64)+bq>>(uint(b)%64)
bs=bb+E*f-bc&e+br>>(uint(b)%64)
bt=a3-a4&e+bc>>(uint(b)%64)+bs>>(uint(b)%64)
bu=a5-a6&e+bt>>(uint(b)%64)
bv=aV-aW&e+a6>>(uint(b)%64)+bu>>(uint(b)%64)
bw=aX-aY&e+bv>>(uint(b)%64)
bx=aL-aM&e+aY>>(uint(b)%64)+bw>>(uint(b)%64)
ae=bx>>(uint(b)%64)+(bd-be&e)
F=ae>>(uint(b)%64)
R=F*j+bn&d
*_u8(a,uint32(l0))=uint8(R)
aC=1
b9=int64(uint64(R)>>(uint(n)%64))
*_u8(a,uint32(l0+aC))=uint8(b9)
I=F*k+bo&d+R>>(uint(b)%64)
by=11
ca=int64(uint64(I)>>(uint(by)%64))
*_u8(a,uint32(l0+P))=uint8(ca)
cb=int64(uint64(I)>>(uint(H)%64))
*_u8(a,uint32(l0+ah))=uint8(cb)
bz=31
af=5
cc=int64(uint64(R)>>(uint(l)%64))&bz|I<<(uint(af)%64)
*_u8(a,uint32(ac))=uint8(cc)
S=F*h+bp&d+I>>(uint(b)%64)
cd=int64(uint64(S)>>(uint(Q)%64))
*_u8(a,uint32(aB))=uint8(cd)
bA=1572864
bB=19
ce=S<<(uint(u)%64)|int64(uint64(I&bA)>>(uint(bB)%64))
*_u8(a,uint32(l0+O))=uint8(ce)
J=F*g+bq&d+S>>(uint(b)%64)
bC=9
cf=int64(uint64(J)>>(uint(bC)%64))
*_u8(a,uint32(l0+9))=uint8(cf)
cg=int64(uint64(J)>>(uint(G)%64))
*_u8(a,uint32(l0+8))=uint8(cg)
bD=2080768
bE=14
ch=J<<(uint(s)%64)|int64(uint64(S&bD)>>(uint(bE)%64))
*_u8(a,uint32(ab))=uint8(ch)
K=F*i+br&d+J>>(uint(b)%64)
ci=int64(uint64(K)>>12)
*_u8(a,uint32(l0+12))=uint8(ci)
bF=4
cj=int64(uint64(K)>>(uint(bF)%64))
*_u8(a,uint32(l0+11))=uint8(cj)
bG=17
ck=K<<(uint(bF)%64)|int64(uint64(J&1966080)>>(uint(bG)%64))
*_u8(a,uint32(ax))=uint8(ck)
T=F*f+bs&d+K>>(uint(b)%64)
cl=int64(uint64(T)>>(uint(s)%64))
*_u8(a,uint32(az))=uint8(cl)
cm=T<<(uint(G)%64)|int64(uint64(K&1048576)>>20)
*_u8(a,uint32(l0+13))=uint8(cm)
L=bt&d+T>>(uint(b)%64)
cn=int64(uint64(L)>>10)
*_u8(a,uint32(l0+17))=uint8(cn)
co=int64(uint64(L)>>(uint(u)%64))
*_u8(a,uint32(l0+16))=uint8(co)
cp=L<<(uint(Q)%64)|int64(uint64(T&2064384)>>15)
*_u8(a,uint32(aa))=uint8(cp)
U=bu&d+L>>(uint(b)%64)
cq=int64(uint64(U)>>13)
*_u8(a,uint32(au))=uint8(cq)
cr=int64(uint64(U)>>(uint(af)%64))
*_u8(a,uint32(at))=uint8(cr)
V=bv&d+U>>(uint(b)%64)
*_u8(a,uint32(ap))=uint8(V)
cs=U<<(uint(H)%64)|int64(uint64(L&1835008)>>18)
*_u8(a,uint32(l0+18))=uint8(cs)
ct=int64(uint64(V)>>(uint(n)%64))
*_u8(a,uint32(l0+22))=uint8(ct)
N=bw&d+V>>(uint(b)%64)
cu=int64(uint64(N)>>(uint(by)%64))
*_u8(a,uint32(l0+25))=uint8(cu)
cv=int64(uint64(N)>>(uint(H)%64))
*_u8(a,uint32(l0+o))=uint8(cv)
cw=int64(uint64(V)>>(uint(l)%64))&bz|N<<(uint(af)%64)
*_u8(a,uint32(X))=uint8(cw)
W=bx&d+N>>(uint(b)%64)
cx=int64(uint64(W)>>(uint(Q)%64))
*_u8(a,uint32(am))=uint8(cx)
cy=W<<(uint(u)%64)|int64(uint64(N&bA)>>(uint(bB)%64))
*_u8(a,uint32(l0+26))=uint8(cy)
bH=W>>(uint(b)%64)
ag=bH+ae&d
cz=int64(uint64(ag)>>(uint(bG)%64))
*_u8(a,uint32(av))=uint8(cz)
cA=int64(uint64(ag)>>(uint(bC)%64))
*_u8(a,uint32(l0+30))=uint8(cA)
cB=ag<<(uint(s)%64)|int64(uint64(W&bD)>>(uint(bE)%64))
*_u8(a,uint32(Y))=uint8(cB)
cC=base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(bH)+base.I32_wrap_i64(ae))>>(uint(aC)%32)))
*_u8(a,uint32(l0+29))=uint8(cC)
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
