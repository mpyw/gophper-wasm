//go:build !arm64 && !amd64

package p71
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p70"
"math"
"unsafe"
)
func Fn2211(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,dA,b,l,bs,dB,Y,bt,bu,bv,dC,dD,n,Z,bw,bx int32
var by,bz,bA,dE,e,bB,bC,bD,bE,bF,dF,bG,bH,bI,aa,ab int32
var ac,ad,dG,f,g,bJ,dH,dI,dJ,o,bK,ae,af,bL,dK,dL int32
var dM,bM,dN,bN,bO,bP,dO,dP,p,c,h,ag,dQ,dR,dS,dT int32
var bQ,dU,dV,dW,dX,dY,bR,bS,dZ,bT,d0,d1,bU,ah,d2,ai int32
var d3,d4,d5,d6,d7,aj,d8,bV,i,d9,bW,ak,al,q,ea,eb int32
var ec,ed,r,bX,ee,ef,bY,eg,bZ,eh,ei,ej,b0,s,ek,el int32
var em,b1,am,b2,en,eo,an,b3,ao,ep,eq,er,es,et,eu,t int32
var ev,ew,ex,b4,ap,b5,ey,ez,aq,b6,ar,eA,eB,eC,eD,u int32
var eE,eF,eG,b7,as,b8,eH,eI,at,b9,au,eJ,eK,eL,eM,v int32
var eN,eO,eP,ca,av,cb,eQ,eR,aw,cc,ax,eS,eT,eU,cd,w int32
var ce,eV,eW,eX,x,y,eY,eZ,e0,cf,ay,cg,e1,e2,az,ch int32
var aA,e3,e4,e5,e6,e7,ci,cj,z,e8,e9,fa,ck,aB,cl,fb int32
var fc,aC,cm,aD,fd,fe,ff,fg,fh,cn,co,fi,fj,A,fk,fl int32
var fm,cp,aE,cq,fn,fo,aF,cr,aG,fp,fq,fr,fs,B,ft,fu int32
var fv,cs,aH,ct,fw,fx,aI,cu,aJ,fy,fz,fA,fB,C,fC,fD int32
var fE,cv,aK,cw,fF,fG,aL,cx,aM,fH,fI,fJ,cy,D,fK,fL int32
var fM,cz,aN,cA,fN,fO,aO,cB,aP,fP,fQ,fR,fS,fT,fU,fV int32
var fW,fX,E,fY,fZ,f0,cC,aQ,cD,f1,f2,aR,cE,aS,f3,f4 int32
var f5,f6,f7,f8,cF,j,F,f9,ga,gb,cG,aT,cH,gc,gd,aU int32
var cI,G,ge,gf,cJ,aV,gg,cK,gh,aW,gi,H,gj,gk,gl,cL int32
var aX,cM,gm,gn,aY,cN,aZ,gp,gq,gr,gs,gt,cO,I,gu,gv int32
var gw,cP,a0,cQ,gx,gy,a1,cR,a2,gz,gA,gB,gC,gD,cS,J int32
var gE,gF,gG,cT,a3,cU,gH,gI,a4,cV,a5,gJ,gK,gL,gM,gN int32
var cW,K,gO,gP,gQ,cX,a6,cY,gR,gS,a7,cZ,a8,gT,gU,gV int32
var gW,gX,gY,c0,L,c1,gZ,k,g0,c2,g1,g2,c3,g3,c4,g4 int32
var c5,c6,N,g5,c7,a9,O,g6,ba,g7,c8,c9,P,g8,g9,ha int32
var da,bb,db,hb,hc,bc,dc,bd,hd,he,hf,hg,hh,dd,hi,be int32
var hj,hk,hl,hm,hn,ho,hp,Q,hq,hr,hs,de,bf,df,ht,hu int32
var bg,dg,bh,hv,hw,hx,R,dh,hy,hz,hA,S,T,hB,hC,hD int32
var di,bi,dj,hE,hF,bj,dk,bk,hG,hH,hI,hJ,hK,hL,dl,U int32
var hM,hN,hO,dm,bl,dn,hP,hQ,bm,do,bn,hR,hS,hT,hU,V int32
var hV,hW,hX,dp,bo,dq,hY,hZ,bp,dr,bq,h0,h1,h2,ds,h3 int32
var h4,h5,dt,h6,h7,h8,h9,ia,ib,ic,id,ie,ig,ih,ii,ij int32
var ik,il,im,in,io,ip,iq,ir,is,it,iu,iv,iw,ix int32
var du,dv,iy,dw,W,dx,dy,br float32
var dz float64
var X,iz,iA int64
_,_,_,_,_=dH,dL,d6,eb,hn
d=0
dA=m.G0
b=dA-640
m.G0=b
l= *_i32(a,uint32(l0)+28)
if uint32(l-5)<=4294967291{goto y
}
if l==1{goto z
}
Y=l0- -64
bt=int32(*_u8(a,uint32(l0)+72))
if bt!=6{goto A
}
dD= *_i32(a,uint32(Y))
n=dD
h:Z=0
if uint32(l)<3{f=d
g=Z
goto d
}
bw=int32(*_u8(a,uint32(l0)+88))
if bw==3{e=1
goto i
}
bx=2
if bw!=bx{goto B
}
e=0
i:if l!=4{goto j
}
bB=int32(*_u8(a,uint32(l0)+104))
if bB==3{f=e
g=1
goto d
}
bC=2
if bB==bC{goto j
}
bD=4
bE=l0+96
bF=Fn11523(m,bE,bD)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if bF!=2{goto C
}
bG=bE
bH=bD
bI=bC
D:aa=9
ab=bG
ac=bH
ad=bI
k:Fn11503(m,aa,ac,0,ad,ab)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
c:m.G0=b+640
return
e:ag=l0+48
dQ=int32(*_u8(a,uint32(l0)+56))
switch dQ-6{case 0:goto E
default:case 3:goto F
}
dX=Fn13648(m,ag)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if dX==0{goto c
}
E:bR= *_i32(a,uint32(ag))
bS= *_i32(a,uint32(bR)+16)
if bS==0{goto G
}
bT=bR+20
d0=Fn37997(m,bT)
a=m.M
if d0!=bS{goto H
}
bU=0
ah=Fn11241(m,bT,9137603,16,bU,bU)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
if ah==0{goto I
}
d4=Fn2212(m,b+256,ah,h)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
d6=Fn11207(m,ah,3)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
aj=d4
l:d8= *_i32(a,uint32(b)+432)
bV=1
i=Fn11465(m,108,bV,bV)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
bW=0
*_u8(a,uint32(i))=uint8(bW)
ak=0
al=10436976
q=bW
J:if int32(uint32(d8)>>(uint(ak)%32))&1!=0{goto K
}
r=q
L:bX=ak+1
if bX!=14{ak=bX
al=al+4
q=r
goto J
}
if 3<=r{goto M
}
N: *_i32(a,uint32(b)+252)=i
ef= *_i32(a,uint32(b)+432)
bY=ef|3
*_i32(a,uint32(b)+432)=bY
if aj!=0{goto O
}
P:Fn2214(m,b+256)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
bZ= *_i32(a,uint32(b)+252)
if bZ!=0{goto Q
}
R: *_i32(a,uint32(l1)+8)=2
goto c
d:bJ=0
base.MemoryFill(m,b+256,bJ,int32(384))
if n==bJ{p=Z
c=f
h=g
goto e
}
*_i32(a,uint32(b)+160)=n+20
dH=Fn13850(m,b+252,0,9510608,b+160)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
dJ= *_i32(a,uint32(b)+252)
o=dJ+1
S:bK=int32(*_u8(a,uint32(o)))
if bK!=32{goto T
}
dP=44
*_u8(a,uint32(o))=uint8(dP)
U:o=o+1
goto S
C:f=e
g=base.B2i32(bF!=0)
goto d
j:f=e
g=0
goto d
y:bs=1
Fn11502(m,bs,4)
a=m.M
dB=m.ExcPending
if dB==0{aa=bs
ab=d
ac=d
ad=d
goto k
}
a:return
z:base.MemoryFill(m,b+256,int32(0),int32(384))
p=d
c=d
h=d
goto e
A:if bt==1{n=d
goto h
}
bu=2
bv=Fn11520(m,Y,bu)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if bv!=0{n=bv
goto h
}
aa=9
ab=Y
ac=bu
ad=5
goto k
B:by=3
bz=l0+80
bA=Fn11523(m,bz,by)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if bA==2{bG=bz
bH=by
bI=bx
goto D
}
e=base.B2i32(bA!=0)
goto i
T:if bK!=0{goto U
}
ae=10436976
af=0
bL=Z
V:dK= *_i32(a,uint32(ae))
*_i32(a,uint32(b)+144)=dK
dL=Fn11088(m,b+176,64,9510608,b+144)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
bM= *_i32(a,uint32(b)+252)
dN=Fn38006(m,bM,b+176)
a=m.M
if dN!=0{goto W
}
bN=0
X:bO=bN|bL
bP=af+1
if bP!=14{ae=ae+4
af=bP
bL=bO
goto V
}
Fn11415(m,bM)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
p=bO
c=f
h=g
goto e
W:bN=int32(1)<<(uint(af)%32)
goto X
F:dR= *_i32(a,uint32(ag))
dS= *(*int32)(unsafe.Add(a,_consts[0]))
dT= *(*int32)(unsafe.Add(a,_consts[1]))
bQ=Fn13503(m,dR,8783558,dS,dT)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if bQ==0{goto c
}
dV=Fn2212(m,b+256,bQ,h)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
aj=dV
goto l
G:Fn11516(m,1)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
goto c
H:Fn11511(m,1,8582139,0)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
goto c
I:ai=0
Fn2213(m,ai,ai,2,8945516,ai)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
aj=d
goto l
K:ea= *_i32(a,uint32(al))
*_i32(a,uint32(b)+128)=ea
eb=Fn11088(m,i+q,108-q,9716512,b+128)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
ed=Fn37997(m,i)
a=m.M
r=ed
goto L
M:ee=0
*_u8(a,uint32(i+r-2))=uint8(ee)
goto N
m:ei=Fn13254(m)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ei
b0= *_i32(a,uint32(b)+260)
if b0!=0{goto Y
}
Z:eu= *_i32(a,uint32(b)+264)
t= *_i32(a,uint32(b)+436)
ev= *_i32(a,uint32(b)+440)
if t!=ev{goto aa
}
ex= *_i32(a,uint32(b)+444)
b4=1
if t!=0{goto ab
}
ap=b4
ac:b5=Fn11467(m,ex,ap,24,0)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
*_i32(a,uint32(b)+440)=ap
*_i32(a,uint32(b)+444)=b5
ez= *_i32(a,uint32(b)+436)
aq=ez
b6=b5
ad:ar=b6+aq*24
*_i64(a,uint32(ar))=4295622655
*_i32(a,uint32(b)+436)=aq+1
eA=Fn11471(m,8931642)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
*_i32(a,uint32(ar)+16)=eu
*_i32(a,uint32(ar)+12)=eA
eC= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=eC|1
eD= *_i32(a,uint32(b)+272)
u= *_i32(a,uint32(b)+436)
eE= *_i32(a,uint32(b)+440)
if u!=eE{goto ae
}
eG= *_i32(a,uint32(b)+444)
b7=1
if u!=0{goto af
}
as=b7
ag:b8=Fn11467(m,eG,as,24,0)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
*_i32(a,uint32(b)+440)=as
*_i32(a,uint32(b)+444)=b8
eI= *_i32(a,uint32(b)+436)
at=eI
b9=b8
ah:au=b9+at*24
*_i64(a,uint32(au))=4295622655
*_i32(a,uint32(b)+436)=at+1
eJ=Fn11471(m,8873073)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
*_i32(a,uint32(au)+16)=eD
*_i32(a,uint32(au)+12)=eJ
eL= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=eL|1
eM= *_i32(a,uint32(b)+276)
v= *_i32(a,uint32(b)+436)
eN= *_i32(a,uint32(b)+440)
if v!=eN{goto ai
}
eP= *_i32(a,uint32(b)+444)
ca=1
if v!=0{goto aj
}
av=ca
ak:cb=Fn11467(m,eP,av,24,0)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
*_i32(a,uint32(b)+440)=av
*_i32(a,uint32(b)+444)=cb
eR= *_i32(a,uint32(b)+436)
aw=eR
cc=cb
al:ax=cc+aw*24
*_i64(a,uint32(ax))=4295622655
*_i32(a,uint32(b)+436)=aw+1
eS=Fn11471(m,8924277)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
*_i32(a,uint32(ax)+16)=eM
*_i32(a,uint32(ax)+12)=eS
eU= *_i32(a,uint32(b)+432)
cd=1
*_i32(a,uint32(b)+432)=eU|cd
w= *_i32(a,uint32(b)+276)
if int32(base.Ui32(int32(2091007))>>(uint(w)%32))&cd&base.B2i32(uint32(w)<=20)==0{goto am
}
eX= *_i32(a,uint32(w<<2)+uint32(_consts[2]))
x=eX
n:if x!=0{goto an
}
ao:ci= *_i32(a,uint32(b)+252)
if ci!=0{goto ap
}
cj=9298180
aq:z= *_i32(a,uint32(b)+436)
e8= *_i32(a,uint32(b)+440)
if z!=e8{goto ar
}
fa= *_i32(a,uint32(b)+444)
ck=1
if z!=0{goto as
}
aB=ck
at:cl=Fn11467(m,fa,aB,24,0)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
*_i32(a,uint32(b)+440)=aB
*_i32(a,uint32(b)+444)=cl
fc= *_i32(a,uint32(b)+436)
aC=fc
cm=cl
au:aD=cm+aC*24
*_i64(a,uint32(aD))=4295163903
*_i32(a,uint32(b)+436)=aC+1
fd=Fn11471(m,9005711)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
*_i32(a,uint32(aD)+12)=fd
ff=Fn11471(m,cj)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
*_i32(a,uint32(aD)+16)=ff
fh= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=fh|1
cn= *_i32(a,uint32(b)+284)
if cn<=0{goto o
}
co= *_i32(a,uint32(b)+280)
if co<=0{goto o
}
*_i32(a,uint32(b)+116)=co
*_i32(a,uint32(b)+112)=cn
Fn2215(m,b+256,8792282,9595234,b+112)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
fj= *_i32(a,uint32(b)+280)
A= *_i32(a,uint32(b)+448)
fk= *_i32(a,uint32(b)+452)
if A!=fk{goto av
}
fm= *_i32(a,uint32(b)+456)
cp=1
if A!=0{goto aw
}
aE=cp
ax:cq=Fn11467(m,fm,aE,24,0)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
*_i32(a,uint32(b)+452)=aE
*_i32(a,uint32(b)+456)=cq
fo= *_i32(a,uint32(b)+448)
aF=fo
cr=cq
ay:aG=cr+aF*24
*_i64(a,uint32(aG))=4295622655
*_i32(a,uint32(b)+448)=aF+1
fp=Fn11471(m,8504685)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
*_i32(a,uint32(aG)+16)=fj
*_i32(a,uint32(aG)+12)=fp
fr= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=fr|2
fs= *_i32(a,uint32(b)+284)
B= *_i32(a,uint32(b)+448)
ft= *_i32(a,uint32(b)+452)
if B!=ft{goto az
}
fv= *_i32(a,uint32(b)+456)
cs=1
if B!=0{goto aA
}
aH=cs
aB:ct=Fn11467(m,fv,aH,24,0)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
*_i32(a,uint32(b)+452)=aH
*_i32(a,uint32(b)+456)=ct
fx= *_i32(a,uint32(b)+448)
aI=fx
cu=ct
aC:aJ=cu+aI*24
*_i64(a,uint32(aJ))=4295622655
*_i32(a,uint32(b)+448)=aI+1
fy=Fn11471(m,8826982)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
*_i32(a,uint32(aJ)+16)=fs
*_i32(a,uint32(aJ)+12)=fy
fA= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=fA|2
o:fB= *_i32(a,uint32(b)+288)
C= *_i32(a,uint32(b)+448)
fC= *_i32(a,uint32(b)+452)
if C!=fC{goto aD
}
fE= *_i32(a,uint32(b)+456)
cv=1
if C!=0{goto aE
}
aK=cv
aF:cw=Fn11467(m,fE,aK,24,0)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
*_i32(a,uint32(b)+452)=aK
*_i32(a,uint32(b)+456)=cw
fG= *_i32(a,uint32(b)+448)
aL=fG
cx=cw
aG:aM=cx+aL*24
*_i64(a,uint32(aM))=4295622655
*_i32(a,uint32(b)+448)=aL+1
fH=Fn11471(m,8650848)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
*_i32(a,uint32(aM)+16)=fB
*_i32(a,uint32(aM)+12)=fH
fJ= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=fJ|2
cy= *_i32(a,uint32(b)+348)
if cy!= -1{goto aH
}
aI:du= *_f32(a,uint32(b)+340)
if base.F32_eq(du,float32(0))!=0{goto p
}
*_f64(a,uint32(b)+96)=base.F64_promote_f32(du)
Fn2215(m,b+256,8826470,8774818,b+96)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
dv= *_f32(a,uint32(b)+320)
if base.F32_eq(dv,float32(0))!=0{goto p
}
iy= *_f32(a,uint32(b)+340)
*_i32(a,uint32(b)+80)=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_promote_f32(base.F32_mul(base.F32_div(iy,dv),float32(35))),float64(0.5)))
Fn2215(m,b+256,8826466,8774806,b+80)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
p:dw= *_f32(a,uint32(b)+320)
if base.F32_ne(dw,float32(0))!=0{goto aJ
}
aK:W= *_f32(a,uint32(b)+304)
if base.F32_gt(W,float32(0))==0{goto q
}
dz=base.F64_promote_f32(W)
if base.F32_le(W,float32(0.5))==0{goto r
}
dx=base.F32_add(base.F32_div(float32(1),W),float32(0.5))
if base.F32_lt(dx,float32(2.1474836e+09))==0{goto r
}
*_f64(a,uint32(b)+32)=dz
*_i32(a,uint32(b)+40)=base.I32_trunc_sat_f32_s(dx)
Fn2215(m,b+256,8931655,9534775,b+32)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
q:dy= *_f32(a,uint32(b)+300)
if base.F32_ne(dy,float32(0))!=0{goto aL
}
aM:br= *_f32(a,uint32(b)+344)
if base.F32_eq(br,float32(0))!=0{goto s
}
if base.F32_lt(br,float32(0))!=0{goto aN
}
*_f64(a,uint32(b))=base.F64_promote_f32(br)
Fn2215(m,b+256,8991787,8783771,b)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
s:cF= *_i32(a,uint32(b)+352)
if cF==0{goto f
}
j= *_i32(a,uint32(b)+356)
F= *_i32(a,uint32(b)+448)
f9= *_i32(a,uint32(b)+452)
if F!=f9{goto aO
}
gb= *_i32(a,uint32(b)+456)
cG=1
if F!=0{goto aP
}
aT=cG
aQ:cH=Fn11467(m,gb,aT,24,0)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
*_i32(a,uint32(b)+452)=aT
*_i32(a,uint32(b)+456)=cH
gd= *_i32(a,uint32(b)+448)
aU=gd
cI=cH
aR:G=cI+aU*24
*_i32(a,uint32(G)+4)=j
*_i32(a,uint32(G))=524287
*_i32(a,uint32(b)+448)=aU+1
ge=Fn11471(m,8489634)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
*_i32(a,uint32(G)+12)=ge
cJ=1
aV=Fn11465(m,j,cJ,cJ)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
*_i32(a,uint32(G)+16)=aV
if j!=0{goto aS
}
aT:cK=0
*_u8(a,uint32(j+aV))=uint8(cK)
gh= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=gh|2
aW= *_i32(a,uint32(b)+360)
if aW==cK{goto f
}
gi=int32(*_u8(a,uint32(aW)))
if gi==0{goto f
}
H= *_i32(a,uint32(b)+448)
gj= *_i32(a,uint32(b)+452)
if H!=gj{goto aU
}
gl= *_i32(a,uint32(b)+456)
cL=1
if H!=0{goto aV
}
aX=cL
aW:cM=Fn11467(m,gl,aX,24,0)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
*_i32(a,uint32(b)+452)=aX
*_i32(a,uint32(b)+456)=cM
gn= *_i32(a,uint32(b)+448)
aY=gn
cN=cM
aX:aZ=cN+aY*24
*_i64(a,uint32(aZ))=4295163903
*_i32(a,uint32(b)+448)=aY+1
gp=Fn11471(m,8857494)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
*_i32(a,uint32(aZ)+12)=gp
gr=Fn11471(m,aW)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
*_i32(a,uint32(aZ)+16)=gr
gt= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=gt|2
f:cO= *_i32(a,uint32(b)+388)
if cO!=0{goto aY
}
aZ:cS= *_i32(a,uint32(b)+392)
if cS!=0{goto a0
}
a1:cW= *_i32(a,uint32(b)+396)
if cW!=0{goto a2
}
a3:gY= *_i32(a,uint32(b)+400)
if 0<gY{goto a4
}
a5:be= *_i32(a,uint32(b)+420)
if be==0{goto t
}
if h!=0{goto a6
}
a7:hl= *_i32(a,uint32(b)+412)
if hl!=0{goto a8
}
a9:hn=Fn2217(m,b+256)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
ba:hp= *_i32(a,uint32(b)+408)
Q= *_i32(a,uint32(b)+448)
hq= *_i32(a,uint32(b)+452)
if Q!=hq{goto bb
}
hs= *_i32(a,uint32(b)+456)
de=1
if Q!=0{goto bc
}
bf=de
bd:df=Fn11467(m,hs,bf,24,0)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
*_i32(a,uint32(b)+452)=bf
*_i32(a,uint32(b)+456)=df
hu= *_i32(a,uint32(b)+448)
bg=hu
dg=df
be:bh=dg+bg*24
*_i64(a,uint32(bh))=4295622655
*_i32(a,uint32(b)+448)=bg+1
hv=Fn11471(m,8924267)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
*_i32(a,uint32(bh)+16)=hp
*_i32(a,uint32(bh)+12)=hv
hx= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=hx|2
R= *_i32(a,uint32(b)+408)
if int32(base.Ui32(int32(2091007))>>(uint(R)%32))&1&base.B2i32(uint32(R)<=20)==0{goto bf
}
hA= *_i32(a,uint32(R<<2)+uint32(_consts[2]))
S=hA
u:if S==0{goto t
}
T= *_i32(a,uint32(b)+448)
hB= *_i32(a,uint32(b)+452)
if T!=hB{goto bg
}
hD= *_i32(a,uint32(b)+456)
di=1
if T!=0{goto bh
}
bi=di
bi:dj=Fn11467(m,hD,bi,24,0)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
*_i32(a,uint32(b)+452)=bi
*_i32(a,uint32(b)+456)=dj
hF= *_i32(a,uint32(b)+448)
bj=hF
dk=dj
bj:bk=dk+bj*24
*_i64(a,uint32(bk))=4295163903
*_i32(a,uint32(b)+448)=bj+1
hG=Fn11471(m,8924019)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
*_i32(a,uint32(bk)+12)=hG
hI=Fn11471(m,S)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
*_i32(a,uint32(bk)+16)=hI
hK= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=hK|2
t:hL= *_i32(a,uint32(b)+412)
if hL==0{goto v
}
dl= *_i32(a,uint32(b)+416)
if dl==0{goto v
}
U= *_i32(a,uint32(b)+448)
hM= *_i32(a,uint32(b)+452)
if U!=hM{goto bk
}
hO= *_i32(a,uint32(b)+456)
dm=1
if U!=0{goto bl
}
bl=dm
bm:dn=Fn11467(m,hO,bl,24,0)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
*_i32(a,uint32(b)+452)=bl
*_i32(a,uint32(b)+456)=dn
hQ= *_i32(a,uint32(b)+448)
bm=hQ
do=dn
bn:bn=do+bm*24
*_i64(a,uint32(bn))=4295622655
*_i32(a,uint32(b)+448)=bm+1
hR=Fn11471(m,8504675)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
*_i32(a,uint32(bn)+16)=dl
*_i32(a,uint32(bn)+12)=hR
hT= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=hT|2
hU= *_i32(a,uint32(b)+412)
V= *_i32(a,uint32(b)+448)
hV= *_i32(a,uint32(b)+452)
if V!=hV{goto bo
}
hX= *_i32(a,uint32(b)+456)
dp=1
if V!=0{goto bp
}
bo=dp
bq:dq=Fn11467(m,hX,bo,24,0)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
*_i32(a,uint32(b)+452)=bo
*_i32(a,uint32(b)+456)=dq
hZ= *_i32(a,uint32(b)+448)
bp=hZ
dr=dq
br:bq=dr+bp*24
*_i64(a,uint32(bq))=4295622655
*_i32(a,uint32(b)+448)=bp+1
h0=Fn11471(m,8826972)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
*_i32(a,uint32(bq)+16)=hU
*_i32(a,uint32(bq)+12)=h0
h2= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=h2|2
v:ds= *_i32(a,uint32(b)+252)
if ds!=0{goto bs
}
bt:h4=Fn2218(m,l1,c,b+256,0)
a=m.M
h5=m.ExcPending
if h5!=0{goto a
}
if h4== -1{goto b
}
dt=1
h6=Fn2218(m,l1,dt,b+256,dt)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
if h6== -1{goto b
}
h8=Fn2218(m,l1,c,b+256,2)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
if h8== -1{goto b
}
ia=Fn2218(m,l1,c,b+256,3)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
if ia== -1{goto b
}
ic=Fn2218(m,l1,1,b+256,4)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
if ic== -1{goto b
}
ie=Fn2218(m,l1,1,b+256,5)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
if ie== -1{goto b
}
ih=Fn2218(m,l1,c,b+256,7)
a=m.M
ii=m.ExcPending
if ii!=0{goto a
}
if ih== -1{goto b
}
ij=Fn2218(m,l1,c,b+256,9)
a=m.M
ik=m.ExcPending
if ik!=0{goto a
}
if ij== -1{goto b
}
il=Fn2218(m,l1,c,b+256,10)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
if il== -1{goto b
}
in=Fn2218(m,l1,c,b+256,8)
a=m.M
io=m.ExcPending
if io!=0{goto a
}
if in== -1{goto b
}
ip=Fn2218(m,l1,c,b+256,11)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
if ip== -1{goto b
}
ir=Fn2218(m,l1,c,b+256,12)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
if ir== -1{goto b
}
it=Fn2218(m,l1,c,b+256,13)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
if it== -1{goto b
}
Fn2214(m,b+256)
a=m.M
iv=m.ExcPending
if iv!=0{goto a
}
goto c
O:if p==0{goto m
}
if bY&p!=0{goto m
}
goto P
Q:Fn11415(m,bZ)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
goto R
Y:s= *_i32(a,uint32(b)+436)
ek= *_i32(a,uint32(b)+440)
if s!=ek{goto bu
}
em= *_i32(a,uint32(b)+444)
b1=1
if s!=0{goto bv
}
am=b1
bw:b2=Fn11467(m,em,am,24,0)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
*_i32(a,uint32(b)+440)=am
*_i32(a,uint32(b)+444)=b2
eo= *_i32(a,uint32(b)+436)
an=eo
b3=b2
bx:ao=b3+an*24
*_i64(a,uint32(ao))=4295163903
*_i32(a,uint32(b)+436)=an+1
ep=Fn11471(m,8940447)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
*_i32(a,uint32(ao)+12)=ep
er=Fn11471(m,b0)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
*_i32(a,uint32(ao)+16)=er
et= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=et|1
goto Z
bu:el= *_i32(a,uint32(b)+444)
an=s
b3=el
goto bx
bv:am=s<<(uint(b1)%32)
goto bw
aa:ew= *_i32(a,uint32(b)+444)
aq=t
b6=ew
goto ad
ab:ap=t<<(uint(b4)%32)
goto ac
ae:eF= *_i32(a,uint32(b)+444)
at=u
b9=eF
goto ah
af:as=u<<(uint(b7)%32)
goto ag
ai:eO= *_i32(a,uint32(b)+444)
aw=v
cc=eO
goto al
aj:av=v<<(uint(ca)%32)
goto ak
am:ce=Fn13327(m,28010096,base.I64_extend_i32_s(w))
a=m.M
if ce!=0{eV= *_i32(a,uint32(ce))
eW= *_i32(a,uint32(eV))
x=eW
goto n
}
x=8781707
goto n
an:y= *_i32(a,uint32(b)+436)
eY= *_i32(a,uint32(b)+440)
if y!=eY{goto by
}
e0= *_i32(a,uint32(b)+444)
cf=1
if y!=0{goto bz
}
ay=cf
bA:cg=Fn11467(m,e0,ay,24,0)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
*_i32(a,uint32(b)+440)=ay
*_i32(a,uint32(b)+444)=cg
e2= *_i32(a,uint32(b)+436)
az=e2
ch=cg
bB:aA=ch+az*24
*_i64(a,uint32(aA))=4295163903
*_i32(a,uint32(b)+436)=az+1
e3=Fn11471(m,8924029)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
*_i32(a,uint32(aA)+12)=e3
e5=Fn11471(m,x)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
*_i32(a,uint32(aA)+16)=e5
e7= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=e7|1
goto ao
by:eZ= *_i32(a,uint32(b)+444)
az=y
ch=eZ
goto bB
bz:ay=y<<(uint(cf)%32)
goto bA
ap:cj=ci
goto aq
ar:e9= *_i32(a,uint32(b)+444)
aC=z
cm=e9
goto au
as:aB=z<<(uint(ck)%32)
goto at
av:fl= *_i32(a,uint32(b)+456)
aF=A
cr=fl
goto ay
aw:aE=A<<(uint(cp)%32)
goto ax
az:fu= *_i32(a,uint32(b)+456)
aI=B
cu=fu
goto aC
aA:aH=B<<(uint(cs)%32)
goto aB
aD:fD= *_i32(a,uint32(b)+456)
aL=C
cx=fD
goto aG
aE:aK=C<<(uint(cv)%32)
goto aF
aH:D= *_i32(a,uint32(b)+448)
fK= *_i32(a,uint32(b)+452)
if D!=fK{goto bC
}
fM= *_i32(a,uint32(b)+456)
cz=1
if D!=0{goto bD
}
aN=cz
bE:cA=Fn11467(m,fM,aN,24,0)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
*_i32(a,uint32(b)+452)=aN
*_i32(a,uint32(b)+456)=cA
fO= *_i32(a,uint32(b)+448)
aO=fO
cB=cA
bF:aP=cB+aO*24
*_i64(a,uint32(aP))=4295622655
*_i32(a,uint32(b)+448)=aO+1
fP=Fn11471(m,9152255)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
*_i32(a,uint32(aP)+16)=cy
*_i32(a,uint32(aP)+12)=fP
fR= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=fR|2
goto aI
bC:fL= *_i32(a,uint32(b)+456)
aO=D
cB=fL
goto bF
bD:aN=D<<(uint(cz)%32)
goto bE
aJ: *_i32(a,uint32(b)+64)=base.I32_trunc_sat_f32_s(dw)
Fn2215(m,b+256,8826963,8774806,b- -64)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
goto aK
r: *_f64(a,uint32(b)+48)=dz
Fn2215(m,b+256,8931655,8635174,b+48)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
goto q
aL: *_f64(a,uint32(b)+16)=base.F64_promote_f32(dy)
Fn2215(m,b+256,8680723,9286846,b+16)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
goto aM
aN:E= *_i32(a,uint32(b)+448)
fY= *_i32(a,uint32(b)+452)
if E!=fY{goto bG
}
f0= *_i32(a,uint32(b)+456)
cC=1
if E!=0{goto bH
}
aQ=cC
bI:cD=Fn11467(m,f0,aQ,24,0)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
*_i32(a,uint32(b)+452)=aQ
*_i32(a,uint32(b)+456)=cD
f2= *_i32(a,uint32(b)+448)
aR=f2
cE=cD
bJ:aS=cE+aR*24
*_i64(a,uint32(aS))=4295163903
*_i32(a,uint32(b)+448)=aR+1
f3=Fn11471(m,8991787)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
*_i32(a,uint32(aS)+12)=f3
f5=Fn11471(m,8890005)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
*_i32(a,uint32(aS)+16)=f5
f7= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=f7|2
goto s
bG:fZ= *_i32(a,uint32(b)+456)
aR=E
cE=fZ
goto bJ
bH:aQ=E<<(uint(cC)%32)
goto bI
aO:ga= *_i32(a,uint32(b)+456)
aU=F
cI=ga
goto aR
aP:aT=F<<(uint(cG)%32)
goto aQ
aS:base.MemoryCopy(m,aV,cF,j)
goto aT
aU:gk= *_i32(a,uint32(b)+456)
aY=H
cN=gk
goto aX
aV:aX=H<<(uint(cL)%32)
goto aW
aY:I= *_i32(a,uint32(b)+448)
gu= *_i32(a,uint32(b)+452)
if I!=gu{goto bK
}
gw= *_i32(a,uint32(b)+456)
cP=1
if I!=0{goto bL
}
a0=cP
bM:cQ=Fn11467(m,gw,a0,24,0)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
*_i32(a,uint32(b)+452)=a0
*_i32(a,uint32(b)+456)=cQ
gy= *_i32(a,uint32(b)+448)
a1=gy
cR=cQ
bN:a2=cR+a1*24
*_i64(a,uint32(a2))=4295163903
*_i32(a,uint32(b)+448)=a1+1
gz=Fn11471(m,8503846)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
*_i32(a,uint32(a2)+12)=gz
gB=Fn11471(m,cO)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
*_i32(a,uint32(a2)+16)=gB
gD= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=gD|2
goto aZ
bK:gv= *_i32(a,uint32(b)+456)
a1=I
cR=gv
goto bN
bL:a0=I<<(uint(cP)%32)
goto bM
a0:J= *_i32(a,uint32(b)+448)
gE= *_i32(a,uint32(b)+452)
if J!=gE{goto bO
}
gG= *_i32(a,uint32(b)+456)
cT=1
if J!=0{goto bP
}
a3=cT
bQ:cU=Fn11467(m,gG,a3,24,0)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
*_i32(a,uint32(b)+452)=a3
*_i32(a,uint32(b)+456)=cU
gI= *_i32(a,uint32(b)+448)
a4=gI
cV=cU
bR:a5=cV+a4*24
*_i64(a,uint32(a5))=4295163903
*_i32(a,uint32(b)+448)=a4+1
gJ=Fn11471(m,8667475)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
*_i32(a,uint32(a5)+12)=gJ
gL=Fn11471(m,cS)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
*_i32(a,uint32(a5)+16)=gL
gN= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=gN|2
goto a1
bO:gF= *_i32(a,uint32(b)+456)
a4=J
cV=gF
goto bR
bP:a3=J<<(uint(cT)%32)
goto bQ
a2:K= *_i32(a,uint32(b)+448)
gO= *_i32(a,uint32(b)+452)
if K!=gO{goto bS
}
gQ= *_i32(a,uint32(b)+456)
cX=1
if K!=0{goto bT
}
a6=cX
bU:cY=Fn11467(m,gQ,a6,24,0)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
*_i32(a,uint32(b)+452)=a6
*_i32(a,uint32(b)+456)=cY
gS= *_i32(a,uint32(b)+448)
a7=gS
cZ=cY
bV:a8=cZ+a7*24
*_i64(a,uint32(a8))=4295163903
*_i32(a,uint32(b)+448)=a7+1
gT=Fn11471(m,8638358)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
*_i32(a,uint32(a8)+12)=gT
gV=Fn11471(m,cW)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
*_i32(a,uint32(a8)+16)=gV
gX= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=gX|2
goto a3
bS:gP= *_i32(a,uint32(b)+456)
a7=K
cZ=gP
goto bV
bT:a6=K<<(uint(cX)%32)
goto bU
a4:c0=0
L=c0
c1=c0
bW:gZ= *_i32(a,uint32(b)+404)
X=int64(*_i32(a,uint32(gZ+L+8)))
k=Fn2210(m,10430288)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
c2=0
g1=int32(*_u8(a,uint32(k)+8))
if g1&4!=0{goto bX
}
c4= *_i32(a,uint32(k)+16)
g4= *_i32(a,uint32(k)+12)
c5= *_i32(a,uint32(c4+(g4|base.I32_wrap_i64(X))<<2))
if c5== -1{a9=c2
goto g
}
c6=c5
bY:N=c6+c4
iA= *_i64(a,uint32(N)+16)
if iA!=X{goto w
}
g5= *_i32(a,uint32(N)+24)
if g5!=0{goto w
}
O=N
x:if O!=0{goto bZ
}
ba=0
b0:g7= *_i32(a,uint32(b)+404)
c8= *_i32(a,uint32(g7+L))
if c8!=0{goto b1
}
b2:dd=c1+1
hi= *_i32(a,uint32(b)+400)
if dd<hi{L=L+12
c1=dd
goto bW
}
goto a5
g:O=a9
goto x
bX:iz=int64(*_u32(a,uint32(k)+20))
if uint64(X)<uint64(iz){goto b3
}
b4:O=0
goto x
b3:g2= *_i32(a,uint32(k)+16)
c3=g2+base.I32_wrap_i64(X)<<4
g3=int32(*_u8(a,uint32(c3)+8))
if g3!=0{a9=c3
goto g
}
goto b4
b5:a9=c2
goto g
w:c7= *_i32(a,uint32(N)+12)
if c7!= -1{c6=c7
goto bY
}
goto b5
bZ:g6= *_i32(a,uint32(O))
ba=g6
goto b0
b1:if ba!=0{goto b6
}
c9=8862912
b7:P= *_i32(a,uint32(b)+580)
g8= *_i32(a,uint32(b)+584)
if P!=g8{goto b8
}
ha= *_i32(a,uint32(b)+588)
da=1
if P!=0{goto b9
}
bb=da
ca:db=Fn11467(m,ha,bb,24,0)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
*_i32(a,uint32(b)+584)=bb
*_i32(a,uint32(b)+588)=db
hc= *_i32(a,uint32(b)+580)
bc=hc
dc=db
cb:bd=dc+bc*24
*_i64(a,uint32(bd))=4295163903
*_i32(a,uint32(b)+580)=bc+1
hd=Fn11471(m,c9)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
*_i32(a,uint32(bd)+12)=hd
hf=Fn11471(m,c8)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
*_i32(a,uint32(bd)+16)=hf
hh= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=hh|4096
goto b2
b6:c9=ba
goto b7
b8:g9= *_i32(a,uint32(b)+588)
bc=P
dc=g9
goto cb
b9:bb=P<<(uint(da)%32)
goto ca
a6:hj= *_i32(a,uint32(b)+428)
Fn2216(m,b+256,4,9262784,-1,7,be,hj,be)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
goto a7
a8:hm= *_i32(a,uint32(b)+416)
if hm!=0{goto ba
}
goto a9
bb:hr= *_i32(a,uint32(b)+456)
bg=Q
dg=hr
goto be
bc:bf=Q<<(uint(de)%32)
goto bd
bf:dh=Fn13327(m,28010096,base.I64_extend_i32_s(R))
a=m.M
if dh!=0{hy= *_i32(a,uint32(dh))
hz= *_i32(a,uint32(hy))
S=hz
goto u
}
S=8781707
goto u
bg:hC= *_i32(a,uint32(b)+456)
bj=T
dk=hC
goto bj
bh:bi=T<<(uint(di)%32)
goto bi
bk:hN= *_i32(a,uint32(b)+456)
bm=U
do=hN
goto bn
bl:bl=U<<(uint(dm)%32)
goto bm
bo:hW= *_i32(a,uint32(b)+456)
bp=V
dr=hW
goto br
bp:bo=V<<(uint(dp)%32)
goto bq
bs:Fn11415(m,ds)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
goto bt
b:Fn2214(m,b+256)
a=m.M
iw=m.ExcPending
if iw!=0{goto a
}
Fn13803(m,l1)
a=m.M
ix=m.ExcPending
if ix!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto c
}
func Fn2563(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,eQ,c,aO,eR,Y,eS,Z,r,eT,eU,aa,eV,bU,eW,aP int32
var aQ,bV,bW,bX,ab,bY,ac,bZ,eX,aR,eY,aS,eZ,e0,e1,b0 int32
var e2,e3,e4,aT,e5,e6,e7,b1,e8,aU,e9,fa,fb,b2,fc,fd int32
var fe,b,ff,aV,aW,fg,fh,fi,fj,F,aX,aY,fk,fl,aZ,fm int32
var fn,d,e,b3,ad,fo,fp,fq,fr,fs,a0,ft,fu,a1,G,b4 int32
var fv,fw,b5,a2,fx,b6,b7,b8,b9,fy,a3,fz,ca,cb,cc,cd int32
var fA,ce,fB,cf,a4,fC,cg,ch,ci,cj,fD,a5,fE,ck,cl,cm int32
var cn,fF,ae,fG,fH,fI,fJ,co,cp,fK,fL,H,fM,fN,a6,a7 int32
var fO,cq,a8,a9,fP,cr,cs,ct,j,fQ,cu,cv,cw,s,cx,fR int32
var cy,cz,fS,fT,cA,fU,cB,fV,cC,o,R,fW,cD,fX,cE,fY int32
var cF,fZ,cG,cH,g,I,z,ba,f0,cI,f1,cJ,f2,cK,f3,cL int32
var f4,cM,S,f5,cN,f6,cO,f7,cP,f8,cQ,t,u,T,af,cR int32
var cS,cT,ag,ah,cU,cV,cW,ai,aj,cX,cY,cZ,ak,c0,c1,c2 int32
var c3,c4,f9,c5,U,bb,ga,gb,c6,gc,gd,ge,c7,J,gf,bc int32
var gg,gh,gi,gj,v,gk,K,gl,bd,gm,gn,gp,gq,gr,gs,gt int32
var c8,gu,L,c9,gv,gw,gx,N,gy,da,al,am,gz,gA,be,bf int32
var db,dc,bg,gB,bh,bi,dd,de,bj,bk,bl,df,dg,dh,gC,bm int32
var bn,di,dj,dk,an,bo,dl,dm,dn,do,dp,dq,dr,ds,dt,du int32
var dv,dw,dx,dy,dz,dA,dB,O,gD,ao,gE,gF,gG,gH,dC,ap int32
var aq,ar,as,gI,bp,bq,gJ,dD,dE,dF,w,br,gK,dG,bs,bt int32
var gL,dH,dI,dJ,k,dK,gM,bu,dL,gN,gO,gP,dM,gQ,at,gR int32
var gS,gT,gU,l,P,gV,dN,gW,gX,dO,gY,au,gZ,g0,g1,g2 int32
var dP,f,A,x,g3,dQ,g4,dR,g5,g6,dS,g7,av,g8,g9,ha int32
var hb,B,hc,dT,hd,he,dU,hf,aw,hg,hh,hi,hj,p,q,V int32
var ax,dV,dW,dX,ay,az,dY,dZ,d0,aA,aB,d1,d2,d3,aC,d4 int32
var d5,d6,d7,d8,h,n,hk,hl,hm,hn,ho,hp int32
var aD,d9,bv,bw,bx,ea,eb,by,ec,bz,ed,bA,ee,bB,ef,aE float64
var aF,aG,aH,eg,eh,ei,ej,bC,ek,bD,el,aI,em,en,eo,ep float64
var bE,bF,C,eq,hq,bG,bH,er,es,et,eu,bI,D,ev,hr,bJ float64
var aJ,bK,bL,bM,bN,ew,ex,ey,ez,bO,eA,bP,eB,bQ,eC,bR float64
var eD,aK,aL,aM,aN,eE,eF,eG,eH float64
var hs,eI,ht,eJ,hu,bS,bT,y,Q,eK,eL,eM,E,eN,eO,eP int64
var W,X int64
_,_,_=gd,gw,hn
i=0
aD=float64(0)
eQ=m.G0
c=eQ-80
m.G0=c
*_i64(a,uint32(c)+64)= -1
*_i64(a,uint32(c)+56)=3
aO= *_i32(a,uint32(l0)+28)
if uint32(aO-5)<=4294967292{goto G
}
Z=l0+48
r= *(*int32)(unsafe.Add(a,_consts[3]))
eT=int32(*_u8(a,uint32(l0)+56))
if eT==8{goto H
}
aR=r
I:if aR!=0{goto J
}
Fn11503(m,9,1,0,18,Z)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
b:m.G0=c+80
return
G:Fn11502(m,2,4)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
Y=0
Fn11503(m,1,Y,Y,Y,Y)
a=m.M
eS=m.ExcPending
if eS==0{goto b
}
a:return
p:eI=3
if aO==2{bT=eI
goto i
}
aT=l0+80
e5=int32(*_u8(a,uint32(l0)+88))
if e5==4{goto K
}
e6=Fn11526(m,aT,c- -64,3)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
if e6!=0{goto q
}
b1=0
Fn11503(m,9,3,b1,b1,aT)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
goto b
J:e3= *_i32(a,uint32(aR)+4)
Fn11503(m,3,1,e3+20,0,Z)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
goto b
j:aS=l0- -64
eZ=int32(*_u8(a,uint32(l0)+72))
if eZ==4{goto L
}
e0=Fn11526(m,aS,c+72,2)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
if e0!=0{goto p
}
b0=0
Fn11503(m,9,2,b0,b0,aS)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
goto b
H:if r==0{goto j
}
eU= *_i32(a,uint32(Z))
aa= *_i32(a,uint32(eU)+16)
if aa==r{goto j
}
eV=int32(*_u8(a,uint32(r)+16))
if eV&1!=0{goto M
}
bX=aa
N:ab= *_i32(a,uint32(bX)+8)
bY=base.B2i32(ab==r)
if ab==r{ac=bY
goto k
}
if ab!=0{bX=ab
goto N
}
ac=bY
k:bZ=ac
O:if bZ!=0{goto j
}
eX= *(*int32)(unsafe.Add(a,_consts[3]))
aR=eX
goto I
M:bU= *_i32(a,uint32(aa)+312)
if bU==0{goto P
}
eW= *_i32(a,uint32(aa)+328)
aP=eW
aQ=bU-1
Q:bV= *_i32(a,uint32(aP))
bW=base.B2i32(bV==r)
if bV==r{ac=bW
goto k
}
if aQ!=0{aP=aP+4
aQ=aQ-1
goto Q
}
ac=bW
goto k
P:bZ=0
goto O
L:hs= *_i64(a,uint32(aS))
*_i64(a,uint32(c)+72)=hs
goto p
i:fe= *_i32(a,uint32(Z))
b= *_i32(a,uint32(fe-8))
y= *_i64(a,uint32(c)+72)
Q= *_i64(a,uint32(c)+64)
if 0<=Q{goto r
}
if 0<=y{goto r
}
Fn13880(m,8876756,0)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
goto b
q:if aO!=4{bT=eI
goto i
}
aU=l0+96
e9=int32(*_u8(a,uint32(l0)+104))
if e9==4{goto R
}
fa=Fn11526(m,aU,c+56,4)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
if fa==0{goto S
}
hu= *_i64(a,uint32(c)+56)
bS=hu
T:if uint64(bS)<30{bT=bS
goto i
}
Fn11511(m,4,8540087,0)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
goto b
K:ht= *_i64(a,uint32(aT))
*_i64(a,uint32(c)+64)=ht
goto q
R:eJ= *_i64(a,uint32(aU))
*_i64(a,uint32(c)+56)=eJ
bS=eJ
goto T
S:b2=0
Fn11503(m,9,4,b2,b2,aU)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
goto b
r:if 0<=y|Q{W=y
X=Q
goto l
}
aV= *_i32(a,uint32(b)+8)
aW= *_i32(a,uint32(b)+4)
if 0<=Q{E=Q
goto s
}
if aW==0{E=Q
goto s
}
eK=base.I64_extend_i32_s(aV)
eL=base.I64_div_s(int64(9223372036854775807),eK)
if eL<y{goto U
}
eM=base.I64_div_s(y*eK,base.I64_extend_i32_s(aW))
*_i64(a,uint32(c)+64)=eM
E=eM
s:if aV==0{W=y
X=E
goto l
}
if 0<=y{W=y
X=E
goto l
}
eN=base.I64_extend_i32_s(aW)
eO=base.I64_div_s(int64(9223372036854775807),eN)
if eO<E{goto V
}
eP=base.I64_div_s(eN*E,base.I64_extend_i32_s(aV))
*_i64(a,uint32(c)+72)=eP
W=eP
X=E
l:if uint64(W-2147483648)<=18446744071562067968{goto W
}
if uint64(X-2147483648)<=18446744071562067968{goto X
}
F= *_i32(a,uint32(b)+uint32(_consts[4]))
aX=base.I32_wrap_i64(bT)
aY=0
if b==aY{aZ=aY
goto t
}
if 30<uint32(aX){aZ=aY
goto t
}
fk=int32(*_u8(a,uint32(aX)+uint32(_consts[5])))
*_i32(a,uint32(b)+uint32(_consts[4]))=fk
fl= *_i32(a,uint32(aX<<2)+uint32(_consts[6]))
*_i32(a,uint32(b)+uint32(_consts[7]))=fl
aZ=1
t:if aZ==0{goto Y
}
d=base.I32_wrap_i64(W)
e=base.I32_wrap_i64(X)
if b==0{h=i
goto c
}
b3= *_i32(a,uint32(b)+uint32(_consts[4]))
if 29<uint32(b3){h=i
goto c
}
if d==0{h=i
goto c
}
if e==0{h=i
goto c
}
ad= *_i32(a,uint32(b)+4)
if d!=ad{goto u
}
fo= *_i32(a,uint32(b)+8)
if e!=fo{goto u
}
fp=Fn2739(m,b)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
n=fp
d:if b==0{goto v
}
if 30<uint32(F){goto v
}
hk=int32(*_u8(a,uint32(F)+uint32(_consts[5])))
*_i32(a,uint32(b)+uint32(_consts[4]))=hk
hl= *_i32(a,uint32(F<<2)+uint32(_consts[6]))
*_i32(a,uint32(b)+uint32(_consts[7]))=hl
v:if n!=0{goto Z
}
aa: *_i32(a,uint32(l1)+8)=2
goto b
U: *_i64(a,uint32(c))=eL
Fn11511(m,2,9011899,c)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
goto b
V: *_i64(a,uint32(c)+16)=eO
Fn11511(m,3,9011899,c+16)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
goto b
W: *_i32(a,uint32(c)+32)=2147483647
Fn11511(m,2,9101694,c+32)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
goto b
X: *_i32(a,uint32(c)+48)=2147483647
Fn11511(m,3,9101694,c+48)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
goto b
Z:hm= *(*int32)(unsafe.Add(a,_consts[3]))
hn=Fn11547(m,l1,hm)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
hp= *_i32(a,uint32(l1))
*_i32(a,uint32(hp-8))=n
goto b
Y:if b==0{goto w
}
if 30<uint32(F){goto w
}
fm=int32(*_u8(a,uint32(F)+uint32(_consts[5])))
*_i32(a,uint32(b)+uint32(_consts[4]))=fm
fn= *_i32(a,uint32(F<<2)+uint32(_consts[6]))
*_i32(a,uint32(b)+uint32(_consts[7]))=fn
w:goto aa
c:n=h
goto d
u:switch b3-3{case 0,19:goto ab
case 1,2:goto ac
default:case 13:goto ad
}
f9= *_i32(a,uint32(b)+uint32(_consts[7]))
if f9==0{h=i
goto c
}
c5= *_i32(a,uint32(b)+uint32(_consts[4]))
U= *_i32(a,uint32(b)+8)
bb= *_i32(a,uint32(b)+4)
if bb!=d{goto x
}
if U!=e{goto x
}
ga=Fn2739(m,b)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
L=ga
e:h=L
goto c
ae:dB= *_i32(a,uint32(b)+uint32(_consts[8]))
O=Fn2712(m,d,e)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
if O==0{h=i
goto c
}
if dB<0{goto af
}
ao=b+dB<<2
gE= *_i32(a,uint32(ao)+16)
gF= *_i32(a,uint32(ao)+uint32(_consts[9]))
gG= *_i32(a,uint32(ao)+1040)
gH= *_i32(a,uint32(ao)+2064)
dC=gE<<16+gF<<24+gG<<8+gH
ag: *_i32(a,uint32(O)+uint32(_consts[8]))=dC
if e<=0{n=O
goto d
}
if d<=0{n=O
goto d
}
ap=b+2064
aq=b+1040
ar=b+16
as=b+6200
gI= *_i32(a,uint32(O)+uint32(_consts[10]))
bp=i
bO=aD
ah:eA=base.F64_mul(eb,bO)
bq=base.I32_trunc_sat_f64_s(eA)
gJ= *_i32(a,uint32(b)+8)
dD=gJ-1
if bq<dD{goto ai
}
dE=dD
aj:dF=0
if dF<=bq{goto ak
}
w=dF
al:br=w+1
bP=base.F64_sub(eA,base.F64_convert_i32_s(w))
eB=base.F64_sub(float64(1),bP)
gK= *_i32(a,uint32(gI+bp<<2))
dG=d
bs=gK
bQ=float64(0)
am:eC=base.F64_mul(ea,bQ)
bt=base.I32_trunc_sat_f64_s(eC)
gL= *_i32(a,uint32(b)+4)
dH=gL-1
if bt<dH{goto an
}
dI=dH
ao:dJ=0
if dJ<=bt{goto ap
}
k=dJ
aq:bR=base.F64_sub(eC,base.F64_convert_i32_s(k))
eD=base.F64_sub(float64(1),bR)
dK= *_i32(a,uint32(b)+uint32(_consts[11]))
if w<dK{goto y
}
gM= *_i32(a,uint32(b)+uint32(_consts[12]))
if gM<w{goto y
}
bu=0
dL= *_i32(a,uint32(b)+uint32(_consts[13]))
if k<dL{l=bu
goto m
}
gN= *_i32(a,uint32(b)+uint32(_consts[14]))
if gN<k{l=bu
goto m
}
gO= *_i32(a,uint32(b))
gP= *_i32(a,uint32(gO+w<<2))
dM=int32(*_u8(a,uint32(gP+k)))
gQ= *_i32(a,uint32(b)+uint32(_consts[8]))
if dM==gQ{l=bu
goto m
}
at=dM<<2
gR= *_i32(a,uint32(ar+at))
gS= *_i32(a,uint32(at+as))
gT= *_i32(a,uint32(at+aq))
gU= *_i32(a,uint32(at+ap))
l=gR<<16+gS<<24+gT<<8+gU
m:P=k+1
if P<dL{f=l
A=P
x=l
goto g
}
gV= *_i32(a,uint32(b)+uint32(_consts[14]))
if gV<=k{f=l
A=P
x=l
goto g
}
if l== -1{goto ar
}
dN=l
as:gW= *_i32(a,uint32(b))
gX= *_i32(a,uint32(gW+w<<2))
dO=int32(*_u8(a,uint32(gX+P)))
gY= *_i32(a,uint32(b)+uint32(_consts[8]))
if dO==gY{f=l
A=P
x=dN
goto g
}
au=dO<<2
gZ= *_i32(a,uint32(ar+au))
g0= *_i32(a,uint32(au+as))
g1= *_i32(a,uint32(au+aq))
g2= *_i32(a,uint32(au+ap))
f=l
A=P
x=gZ<<16+g0<<24+g1<<8+g2
g:aK=base.F64_mul(bP,bR)
aL=base.F64_mul(eB,bR)
aM=base.F64_mul(bP,eD)
aN=base.F64_mul(eB,eD)
if br<dK{p=f
q=f
goto f
}
g3= *_i32(a,uint32(b)+uint32(_consts[12]))
if g3<=w{p=f
q=f
goto f
}
dQ= *_i32(a,uint32(b)+uint32(_consts[13]))
if k<dQ{B=f
goto n
}
g4= *_i32(a,uint32(b)+uint32(_consts[14]))
if g4<k{B=f
goto n
}
if f== -1{goto at
}
dR=f
au:g5= *_i32(a,uint32(b))
g6= *_i32(a,uint32(g5+br<<2))
dS=int32(*_u8(a,uint32(g6+k)))
g7= *_i32(a,uint32(b)+uint32(_consts[8]))
if dS==g7{B=dR
goto n
}
av=dS<<2
g8= *_i32(a,uint32(ar+av))
g9= *_i32(a,uint32(av+as))
ha= *_i32(a,uint32(av+aq))
hb= *_i32(a,uint32(av+ap))
B=g8<<16+g9<<24+ha<<8+hb
n:if A<dQ{p=B
q=f
goto f
}
hc= *_i32(a,uint32(b)+uint32(_consts[14]))
if hc<A{p=B
q=f
goto f
}
if f== -1{goto av
}
dT=f
aw:hd= *_i32(a,uint32(b))
he= *_i32(a,uint32(hd+br<<2))
dU=int32(*_u8(a,uint32(he+A)))
hf= *_i32(a,uint32(b)+uint32(_consts[8]))
if dU==hf{p=B
q=dT
goto f
}
aw=dU<<2
hg= *_i32(a,uint32(ar+aw))
hh= *_i32(a,uint32(aw+as))
hi= *_i32(a,uint32(aw+aq))
hj= *_i32(a,uint32(aw+ap))
p=B
q=hg<<16+hh<<24+hi<<8+hj
f:V=127
ax=24
eE=base.F64_add(base.F64_add(base.F64_add(base.F64_mul(aN,base.F64_convert_i32_u(int32(uint32(f)>>(uint(ax)%32))&V)),base.F64_mul(aL,base.F64_convert_i32_u(int32(uint32(x)>>(uint(ax)%32))&V))),base.F64_mul(aM,base.F64_convert_i32_u(int32(uint32(p)>>(uint(ax)%32))&V))),base.F64_mul(aK,base.F64_convert_i32_u(int32(uint32(q)>>(uint(ax)%32))&V)))
if base.F64_lt(eE,float64(0))!=0{goto ax
}
dV=V
ay:dW=base.I32_trunc_sat_f64_s(base.F64_add(eE,float64(0.5)))
if 127<uint32(dW){goto az
}
dX=dW
aA:ay=16
az=255
eF=base.F64_add(base.F64_add(base.F64_add(base.F64_mul(aN,base.F64_convert_i32_u(int32(uint32(f)>>(uint(ay)%32))&az)),base.F64_mul(aL,base.F64_convert_i32_u(int32(uint32(x)>>(uint(ay)%32))&az))),base.F64_mul(aM,base.F64_convert_i32_u(int32(uint32(p)>>(uint(ay)%32))&az))),base.F64_mul(aK,base.F64_convert_i32_u(int32(uint32(q)>>(uint(ay)%32))&az)))
if base.F64_lt(eF,float64(0))!=0{goto aB
}
dY= -1
aC:dZ=base.I32_trunc_sat_f64_s(base.F64_add(eF,float64(0.5)))
if 255<uint32(dZ){goto aD
}
d0=dZ
aE:aA=8
aB=255
eG=base.F64_add(base.F64_add(base.F64_add(base.F64_mul(aN,base.F64_convert_i32_u(int32(uint32(f)>>(uint(aA)%32))&aB)),base.F64_mul(aL,base.F64_convert_i32_u(int32(uint32(x)>>(uint(aA)%32))&aB))),base.F64_mul(aM,base.F64_convert_i32_u(int32(uint32(p)>>(uint(aA)%32))&aB))),base.F64_mul(aK,base.F64_convert_i32_u(int32(uint32(q)>>(uint(aA)%32))&aB)))
if base.F64_lt(eG,float64(0))!=0{goto aF
}
d1= -1
aG:d2=base.I32_trunc_sat_f64_s(base.F64_add(eG,float64(0.5)))
if 255<uint32(d2){goto aH
}
d3=d2
aI:aC=255
eH=base.F64_add(base.F64_add(base.F64_add(base.F64_mul(aN,base.F64_convert_i32_u(f&aC)),base.F64_mul(aL,base.F64_convert_i32_u(x&aC))),base.F64_mul(aM,base.F64_convert_i32_u(p&aC))),base.F64_mul(aK,base.F64_convert_i32_u(q&aC)))
if base.F64_lt(eH,float64(0))!=0{goto aJ
}
d4= -1
aK:d5=base.I32_trunc_sat_f64_s(base.F64_add(eH,float64(0.5)))
if 255<uint32(d5){goto aL
}
d6=d5
aM: *_i32(a,uint32(bs))=dX<<24|d0<<16&16711680|d3<<8&65280|d6&255
d7=dG-1
if d7!=0{dG=d7
bs=bs+4
bQ=base.F64_add(bQ,float64(1))
goto am
}
d8=bp+1
if d8!=e{bp=d8
bO=base.F64_add(bO,float64(1))
goto ah
}
n=O
goto d
ac:c9= *_i32(a,uint32(b)+8)
gv= *_i32(a,uint32(b)+uint32(_consts[15]))
if gv==0{goto aN
}
aO:N=Fn2712(m,d,e)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
if N==0{h=i
goto c
}
*_i32(a,uint32(N)+uint32(_consts[16]))=1
if e<=0{n=N
goto d
}
if d<=0{n=N
goto d
}
da=1
al=ad-da
am=c9-da
gz= *_i32(a,uint32(b)+uint32(_consts[10]))
gA= *_i32(a,uint32(N)+uint32(_consts[10]))
be=i
bC=aD
aP:ek=base.F64_mul(base.F64_div(base.F64_convert_i32_s(c9),base.F64_convert_i32_s(e)),bC)
bf=base.I32_trunc_sat_f64_s(ek)
if bf<am{goto aQ
}
db=am
aR:dc=0
if dc<=bf{goto aS
}
bg=dc
aT:gB= *_i32(a,uint32(gA+be<<2))
bh=0
bD=float64(0)
aU:el=base.F64_mul(base.F64_div(base.F64_convert_i32_s(ad),base.F64_convert_i32_s(d)),bD)
bi=base.I32_trunc_sat_f64_s(el)
if bi<al{goto aV
}
dd=al
aW:de=0
if de<=bi{goto aX
}
bj=de
aY:aI=float64(0)
bk= -1
em=aI
en=aI
eo=aI
ep=aI
bE=float64(-1)
aZ:bl=bk+bg
if bl<am{goto a0
}
df=am
a1:dg=0
if dg<=bl{goto a2
}
dh=dg
a3:bF=base.F64_add(base.F64_sub(base.F64_convert_i32_s(bg),ek),bE)
if base.F64_lt(bF,float64(0))!=0{goto a4
}
C=bF
a5:if base.F64_lt(C,float64(1))!=0{goto a6
}
if base.F64_lt(C,float64(2))==0{bG=float64(0)
goto z
}
hq=Fn37887(m,base.F64_sub(float64(2),C),float64(3))
a=m.M
bG=base.F64_div(hq,float64(6))
z:gC= *_i32(a,uint32(gz+dh<<2))
bm= -1
bH=float64(-1)
er=em
es=en
et=eo
eu=ep
a7:bn=bm+bj
if bn<al{goto a8
}
di=al
a9:dj=0
if dj<=bn{goto ba
}
dk=dj
bb:bI=base.F64_add(base.F64_sub(base.F64_convert_i32_s(bj),el),bH)
if base.F64_lt(bI,float64(0))!=0{goto bc
}
D=bI
bd:if base.F64_lt(D,float64(1))!=0{goto be
}
if base.F64_lt(D,float64(2))==0{bJ=float64(0)
goto A
}
hr=Fn37887(m,base.F64_sub(float64(2),D),float64(3))
a=m.M
bJ=base.F64_div(hr,float64(6))
A:aJ=base.F64_mul(bG,bJ)
an= *_i32(a,uint32(gC+dk<<2))
bo=255
bK=base.F64_add(eu,base.F64_mul(aJ,base.F64_convert_i32_u(an&bo)))
bL=base.F64_add(es,base.F64_mul(aJ,base.F64_convert_i32_u(int32(uint32(an)>>24)&127)))
bM=base.F64_add(et,base.F64_mul(aJ,base.F64_convert_i32_u(int32(uint32(an)>>8)&bo)))
bN=base.F64_add(er,base.F64_mul(aJ,base.F64_convert_i32_u(int32(uint32(an)>>16)&bo)))
dl=bm+1
if dl!=3{bm=dl
bH=base.F64_add(bH,float64(1))
er=bN
es=bL
et=bM
eu=bK
goto a7
}
dm=bk+1
if dm!=3{bk=dm
em=bN
en=bL
eo=bM
ep=bK
bE=base.F64_add(bE,float64(1))
goto aZ
}
ew=base.F64_mul(bN,float64(1.04))
if base.F64_lt(ew,float64(0))!=0{goto bf
}
dn= -1
bg:do=base.I32_trunc_sat_f64_s(base.F64_add(ew,float64(0.5)))
if 255<uint32(do){goto bh
}
dp=do
bi:ex=base.F64_mul(bL,float64(1.04))
if base.F64_lt(ex,float64(0))!=0{goto bj
}
dq=127
bk:dr=base.I32_trunc_sat_f64_s(base.F64_add(ex,float64(0.5)))
if 127<uint32(dr){goto bl
}
ds=dr
bm:ey=base.F64_mul(bM,float64(1.04))
if base.F64_lt(ey,float64(0))!=0{goto bn
}
dt= -1
bo:du=base.I32_trunc_sat_f64_s(base.F64_add(ey,float64(0.5)))
if 255<uint32(du){goto bp
}
dv=du
bq:ez=base.F64_mul(bK,float64(1.04))
if base.F64_lt(ez,float64(0))!=0{goto br
}
dw= -1
bs:dx=base.I32_trunc_sat_f64_s(base.F64_add(ez,float64(0.5)))
if 255<uint32(dx){goto bt
}
dy=dx
bu: *_i32(a,uint32(gB+bh<<2))=dp<<16&16711680|ds<<24|dv<<8&65280|dy&255
dz=bh+1
if dz!=d{bh=dz
bD=base.F64_add(bD,float64(1))
goto aU
}
dA=be+1
if dA!=e{be=dA
bC=base.F64_add(bC,float64(1))
goto aP
}
n=N
goto d
ab:ea=base.F64_div(base.F64_convert_i32_s(ad),base.F64_convert_i32_s(d))
fK= *_i32(a,uint32(b)+8)
eb=base.F64_div(base.F64_convert_i32_s(fK),base.F64_convert_i32_s(e))
fL= *_i32(a,uint32(b)+uint32(_consts[15]))
if fL==0{goto ae
}
H=Fn2712(m,d,e)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
if e<=0{h=H
goto c
}
if H==0{h=H
goto c
}
if d<=0{h=H
goto c
}
fN= *_i32(a,uint32(H)+uint32(_consts[10]))
a6=i
by=aD
bv:ec=base.F64_mul(eb,by)
a7=base.I32_trunc_sat_f64_s(ec)
fO= *_i32(a,uint32(fN+a6<<2))
cq=d
a8=fO
bz=float64(0)
bw:ed=base.F64_mul(ea,bz)
a9=base.I32_trunc_sat_f64_s(ed)
fP= *_i32(a,uint32(b)+4)
cr=fP-1
if a9<cr{goto bx
}
cs=cr
by:ct=0
if ct<=a9{goto bz
}
j=ct
bA:bA=base.F64_sub(ed,base.F64_convert_i32_s(j))
ee=base.F64_sub(float64(1),bA)
fQ= *_i32(a,uint32(b)+8)
cu=fQ-1
if a7<cu{goto bB
}
cv=cu
bC:cw=0
if cw<=a7{goto bD
}
s=cw
bE:bB=base.F64_sub(ec,base.F64_convert_i32_s(s))
ef=base.F64_sub(float64(1),bB)
cx= *_i32(a,uint32(b)+uint32(_consts[11]))
if s<cx{goto B
}
fR= *_i32(a,uint32(b)+uint32(_consts[12]))
if fR<s{goto B
}
cy=0
cz= *_i32(a,uint32(b)+uint32(_consts[13]))
if j<cz{o=cy
goto C
}
fS= *_i32(a,uint32(b)+uint32(_consts[14]))
if fS<j{o=cy
goto C
}
fT= *_i32(a,uint32(b)+uint32(_consts[10]))
cA=2
fU= *_i32(a,uint32(fT+s<<(uint(cA)%32)))
cB= *_i32(a,uint32(fU+j<<(uint(cA)%32)))
fV= *_i32(a,uint32(b)+uint32(_consts[8]))
if cB!=fV{goto bF
}
cC=0
bG:o=cC
C:R=j+1
if R<cz{g=o
I=R
z=o
goto o
}
fW= *_i32(a,uint32(b)+uint32(_consts[14]))
if fW<=j{g=o
I=R
z=o
goto o
}
if o== -1{goto bH
}
cD=o
bI:fX= *_i32(a,uint32(b)+uint32(_consts[10]))
cE=2
fY= *_i32(a,uint32(fX+s<<(uint(cE)%32)))
cF= *_i32(a,uint32(fY+R<<(uint(cE)%32)))
fZ= *_i32(a,uint32(b)+uint32(_consts[8]))
if cF==fZ{goto bJ
}
cG=cF
bK:g=o
I=R
z=cG
o:aE=base.F64_mul(bB,bA)
aF=base.F64_mul(bB,ee)
aG=base.F64_mul(ef,bA)
aH=base.F64_mul(ef,ee)
ba=s+1
if ba<cx{t=g
u=g
goto h
}
f0= *_i32(a,uint32(b)+uint32(_consts[12]))
if f0<=s{t=g
u=g
goto h
}
cI= *_i32(a,uint32(b)+uint32(_consts[13]))
if j<cI{S=g
goto D
}
f1= *_i32(a,uint32(b)+uint32(_consts[14]))
if f1<j{S=g
goto D
}
if g== -1{goto bL
}
cJ=g
bM:f2= *_i32(a,uint32(b)+uint32(_consts[10]))
cK=2
f3= *_i32(a,uint32(f2+ba<<(uint(cK)%32)))
cL= *_i32(a,uint32(f3+j<<(uint(cK)%32)))
f4= *_i32(a,uint32(b)+uint32(_consts[8]))
if cL==f4{goto bN
}
cM=cL
bO:S=cM
D:if I<cI{t=S
u=g
goto h
}
f5= *_i32(a,uint32(b)+uint32(_consts[14]))
if f5<I{t=S
u=g
goto h
}
if g== -1{goto bP
}
cN=g
bQ:f6= *_i32(a,uint32(b)+uint32(_consts[10]))
cO=2
f7= *_i32(a,uint32(f6+ba<<(uint(cO)%32)))
cP= *_i32(a,uint32(f7+I<<(uint(cO)%32)))
f8= *_i32(a,uint32(b)+uint32(_consts[8]))
if cP==f8{goto bR
}
cQ=cP
bS:t=S
u=cQ
h:T=127
af=24
eg=base.F64_add(base.F64_add(base.F64_add(base.F64_mul(aH,base.F64_convert_i32_u(int32(uint32(g)>>(uint(af)%32))&T)),base.F64_mul(aG,base.F64_convert_i32_u(int32(uint32(z)>>(uint(af)%32))&T))),base.F64_mul(aF,base.F64_convert_i32_u(int32(uint32(t)>>(uint(af)%32))&T))),base.F64_mul(aE,base.F64_convert_i32_u(int32(uint32(u)>>(uint(af)%32))&T)))
if base.F64_lt(eg,float64(0))!=0{goto bT
}
cR=T
bU:cS=base.I32_trunc_sat_f64_s(base.F64_add(eg,float64(0.5)))
if 127<uint32(cS){goto bV
}
cT=cS
bW:ag=16
ah=255
eh=base.F64_add(base.F64_add(base.F64_add(base.F64_mul(aH,base.F64_convert_i32_u(int32(uint32(g)>>(uint(ag)%32))&ah)),base.F64_mul(aG,base.F64_convert_i32_u(int32(uint32(z)>>(uint(ag)%32))&ah))),base.F64_mul(aF,base.F64_convert_i32_u(int32(uint32(t)>>(uint(ag)%32))&ah))),base.F64_mul(aE,base.F64_convert_i32_u(int32(uint32(u)>>(uint(ag)%32))&ah)))
if base.F64_lt(eh,float64(0))!=0{goto bX
}
cU= -1
bY:cV=base.I32_trunc_sat_f64_s(base.F64_add(eh,float64(0.5)))
if 255<uint32(cV){goto bZ
}
cW=cV
b0:ai=8
aj=255
ei=base.F64_add(base.F64_add(base.F64_add(base.F64_mul(aH,base.F64_convert_i32_u(int32(uint32(g)>>(uint(ai)%32))&aj)),base.F64_mul(aG,base.F64_convert_i32_u(int32(uint32(z)>>(uint(ai)%32))&aj))),base.F64_mul(aF,base.F64_convert_i32_u(int32(uint32(t)>>(uint(ai)%32))&aj))),base.F64_mul(aE,base.F64_convert_i32_u(int32(uint32(u)>>(uint(ai)%32))&aj)))
if base.F64_lt(ei,float64(0))!=0{goto b1
}
cX= -1
b2:cY=base.I32_trunc_sat_f64_s(base.F64_add(ei,float64(0.5)))
if 255<uint32(cY){goto b3
}
cZ=cY
b4:ak=255
ej=base.F64_add(base.F64_add(base.F64_add(base.F64_mul(aH,base.F64_convert_i32_u(g&ak)),base.F64_mul(aG,base.F64_convert_i32_u(z&ak))),base.F64_mul(aF,base.F64_convert_i32_u(t&ak))),base.F64_mul(aE,base.F64_convert_i32_u(u&ak)))
if base.F64_lt(ej,float64(0))!=0{goto b5
}
c0= -1
b6:c1=base.I32_trunc_sat_f64_s(base.F64_add(ej,float64(0.5)))
if 255<uint32(c1){goto b7
}
c2=c1
b8: *_i32(a,uint32(a8))=cT<<24|cW<<16&16711680|cZ<<8&65280|c2&255
c3=cq-1
if c3!=0{cq=c3
a8=a8+4
bz=base.F64_add(bz,float64(1))
goto bw
}
c4=a6+1
if c4!=e{a6=c4
by=base.F64_add(by,float64(1))
goto bv
}
h=H
goto c
ad:fr= *_i32(a,uint32(b)+8)
fs= *_i32(a,uint32(b)+4)
a0=Fn2712(m,d,e)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
if a0!=0{goto b9
}
ca:n=a0
goto d
b9:d9=base.F64_div(base.F64_convert_i32_s(fs),base.F64_convert_i32_u(d))
fu= *_i32(a,uint32(a0)+uint32(_consts[10]))
a1=i
bv=aD
cb:G=base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(fr),base.F64_convert_i32_u(e)),bv))
b4= *_i32(a,uint32(fu+a1<<2))
fv= *_i32(a,uint32(b)+uint32(_consts[15]))
if fv!=0{goto cc
}
fB= *_i32(a,uint32(b))
cf=d
a4=b4
bx=float64(0)
cd:fC= *_i32(a,uint32(b)+8)
cg=fC-1
if G<cg{goto ce
}
ch=cg
cf:ci=0
if ci<=G{goto cg
}
cj=ci
ch:fD= *_i32(a,uint32(fB+cj<<2))
a5=base.I32_trunc_sat_f64_s(base.F64_mul(d9,bx))
fE= *_i32(a,uint32(b)+4)
ck=fE-1
if a5<ck{goto ci
}
cl=ck
cj:cm=0
if cm<=a5{goto ck
}
cn=cm
cl:fF=int32(*_u8(a,uint32(fD+cn)))
ae=fF<<2
fG= *_i32(a,uint32(b+16+ae))
fH= *_i32(a,uint32(ae+(b+6200)))
fI= *_i32(a,uint32(ae+(b+1040)))
fJ= *_i32(a,uint32(ae+(b+2064)))
*_i32(a,uint32(a4))=fG<<16+fH<<24+fI<<8+fJ
co=cf-1
if co!=0{cf=co
a4=a4+4
bx=base.F64_add(bx,float64(1))
goto cd
}
cm:cp=a1+1
if cp!=e{a1=cp
bv=base.F64_add(bv,float64(1))
goto cb
}
goto ca
cc:fw= *_i32(a,uint32(b)+uint32(_consts[10]))
b5=d
a2=b4
bw=float64(0)
cn:fx= *_i32(a,uint32(b)+8)
b6=fx-1
if G<b6{goto co
}
b7=b6
cp:b8=0
if b8<=G{goto cq
}
b9=b8
cr:fy= *_i32(a,uint32(fw+b9<<2))
a3=base.I32_trunc_sat_f64_s(base.F64_mul(d9,bw))
fz= *_i32(a,uint32(b)+4)
ca=fz-1
if a3<ca{goto cs
}
cb=ca
ct:cc=0
if cc<=a3{goto cu
}
cd=cc
cv:fA= *_i32(a,uint32(fy+cd<<2))
*_i32(a,uint32(a2))=fA
ce=b5-1
if ce!=0{b5=ce
a2=a2+4
bw=base.F64_add(bw,float64(1))
goto cn
}
goto cm
co:b7=G
goto cp
cq:b9=b7
goto cr
cs:cb=a3
goto ct
cu:cd=cb
goto cv
ce:ch=G
goto cf
cg:cj=ch
goto ch
ci:cl=a5
goto cj
ck:cn=cl
goto cl
bx:cs=a9
goto by
bz:j=cs
goto bA
bB:cv=a7
goto bC
bD:s=cv
goto bE
B:cH=0
g=cH
I=j+1
z=cH
goto o
bF:cC=cB
goto bG
bH:cD=2130706432
goto bI
bJ:cG=cD
goto bK
bL:cJ=2130706432
goto bM
bN:cM=cJ
goto bO
bP:cN=2130706432
goto bQ
bR:cQ=cN
goto bS
bT:cR=0
goto bU
bV:cT=cR
goto bW
bX:cU=0
goto bY
bZ:cW=cU
goto b0
b1:cX=0
goto b2
b3:cZ=cX
goto b4
b5:c0=0
goto b6
b7:c2=c0
goto b8
x:if uint32(c5)<=29{goto cw
}
c6=0
cx:gc= *_i32(a,uint32(b)+uint32(_consts[15]))
if gc==0{goto cy
}
cz:c7=c6<<4+21252832
if bb!=d{goto cA
}
v=b
cB:if U==e{goto cC
}
K=Fn2712(m,d,e)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
if K==0{goto E
}
bd= *_i32(a,uint32(b)+uint32(_consts[4]))
if uint32(bd)<=30{goto cD
}
cE:gp=Fn2600(m,v,U,K,e,d,1,c7)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
if gp!=0{goto E
}
Fn2713(m,K)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
if b==v{L=0
goto e
}
Fn2713(m,v)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
L=0
goto e
cw:c6=c5
goto cx
cy:gd=Fn2746(m,b)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
goto cz
cF:Fn2713(m,J)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
L=0
goto e
cA:J=Fn2712(m,d,U)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
if J==0{L=0
goto e
}
bc= *_i32(a,uint32(b)+uint32(_consts[4]))
if uint32(bc)<=30{goto cG
}
cH:gi=Fn2600(m,b,bb,J,d,U,0,c7)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
if gi==0{goto cF
}
v=J
goto cB
cG:gg=int32(*_u8(a,uint32(bc)+uint32(_consts[5])))
*_i32(a,uint32(J)+uint32(_consts[4]))=gg
gh= *_i32(a,uint32(bc<<2)+uint32(_consts[6]))
*_i32(a,uint32(J)+uint32(_consts[7]))=gh
goto cH
F:L=c8
goto e
cC:if b!=v{c8=v
goto F
}
Fn37790(m,9107068,9125737,1088,8549526)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
E:if b!=v{goto cI
}
cJ:c8=K
goto F
cD:gm=int32(*_u8(a,uint32(bd)+uint32(_consts[5])))
*_i32(a,uint32(K)+uint32(_consts[4]))=gm
gn= *_i32(a,uint32(bd<<2)+uint32(_consts[6]))
*_i32(a,uint32(K)+uint32(_consts[7]))=gn
goto cE
cI:Fn2713(m,v)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
goto cJ
aN:gw=Fn2746(m,b)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
goto aO
aQ:db=bf
goto aR
aS:bg=db
goto aT
aV:dd=bi
goto aW
aX:bj=dd
goto aY
a0:df=bl
goto a1
a2:dh=df
goto a3
a4:C=base.F64_neg(bF)
goto a5
a6:eq=base.F64_mul(C,C)
bG=base.F64_add(base.F64_sub(base.F64_mul(C,base.F64_mul(eq,float64(0.5))),eq),float64(0.6666666666666666))
goto z
a8:di=bn
goto a9
ba:dk=di
goto bb
bc:D=base.F64_neg(bI)
goto bd
be:ev=base.F64_mul(D,D)
bJ=base.F64_add(base.F64_sub(base.F64_mul(D,base.F64_mul(ev,float64(0.5))),ev),float64(0.6666666666666666))
goto A
bf:dn=0
goto bg
bh:dp=dn
goto bi
bj:dq=0
goto bk
bl:ds=dq
goto bm
bn:dt=0
goto bo
bp:dv=dt
goto bq
br:dw=0
goto bs
bt:dy=dw
goto bu
af:dC= -1
goto ag
ai:dE=bq
goto aj
ak:w=dE
goto al
an:dI=bt
goto ao
ap:k=dI
goto aq
y:dP=0
f=dP
A=k+1
x=dP
goto g
ar:dN=2130706432
goto as
at:dR=2130706432
goto au
av:dT=2130706432
goto aw
ax:dV=0
goto ay
az:dX=dV
goto aA
aB:dY=0
goto aC
aD:d0=dY
goto aE
aF:d1=0
goto aG
aH:d3=d1
goto aI
aJ:d4=0
goto aK
aL:d6=d4
goto aM
}
func Fn9189(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,eU,b,cE,eV,c,aW,l,cF,t,eW,eX,aX,bs,cG,cH int32
var bt,aa,K,z,T,aY,bu,bv,bw,aZ,bx,cI,eY,by,eZ,cJ int32
var ab,cK,cL,bz,cM,cN,a0,a1,ac,U,a2,bA,a3,cO,e0,bB int32
var cP,e1,bC,ap,cQ,cR,cS,bD,L,bE,cT,cU,a4,cV,cW,e2 int32
var aq,cX,cY,e3,cZ,c0,bF,e4,a5,c1,c2,bG,c3,e5,e6,N int32
var E,e7,e8,e9,ar,c4,a6,as,c5,fa,c6,fb,a7,c7,bH,bI int32
var c8,fc,fd,fe,a8,c9,da,db,a9,dc,dd,de,ad,ba,df,bJ int32
var dg,dh,ff,di,fg,dj,O,dk,dl,dm,fh,bK,fi,fj,fk,fl int32
var dn,do,fm,fn,fo,dp,dq,dr,ds,at,dt,au,n,P,u,F int32
var v,bL,du,bb,dv,bM,bc,dw,dx,fp,bN,fq,dy,bd,bO,w int32
var d,dz,fr,dA,dB,fs,be,av,Q,dC,dD,ft,bP,ae,dE,bf int32
var dF,dG,bQ,aw,fu,fv,fw,fx,dH,fy,dI,dJ,bR,bg,dK,dL int32
var dM,ax,ay,az,dN,bh,G,af,V,q,k,dO,o,bS,fz,dP int32
var bT,fA,W,A,bU,r,bV,dQ,dR,bi,bW,dS,bX,R,S,bY int32
var bZ,dT,bj,aA,aB,x,b0,fB,dU,C,H,dV,fC,fD,fE,fF int32
var b1,aC,fG,fH,fI,aD,aE,fJ,dW,fK,fL,fM,b2,aF,fN,fO int32
var fP,fQ,fR,dX,b3,fS,ag,b4,s,ah,ai,b5,b6,aG,bk,dY int32
var dZ,d0,I,J,D,d1,b7,fT,d2,d3,b8,X,aH,d4,fU,fV int32
var aI,fW,fX,fY,fZ,d5,f0,d6,f1,B,b9,aj,d7,ak,al,ca int32
var cb,d8,f2,d9,aJ,f3,f4,cc,aK,f5,f6,f7,f8,aL,aM,f9 int32
var ea,ga,gb,gc,gd,y,cd,eb,ce,cf,ec,j,ed,ee,ge,bl int32
var Y,ef,aN,gf,cg,eg,ch,ci,cj,ck,eh,cl,aO,cm,ei,gg int32
var gh,ej,gi,gj,ek,el,aP,em,en,gk,gl,eo,cn,co,ep,bm int32
var am,an,bn,eq,er,gm,gn,es,gp,gq,et,cp,gr,eu,ev,ew int32
var gs,cq,gt,cr,ex,cs,ey,ez,ct,gu,gv,eA,gw,eB,aQ,eC int32
var bo,cu,eD,gx,eE,eF,bp,eG,gy,eH,gz,eI,cv,cw,eJ,eK int32
var eL,Z,eM,gA,gB,eN,gC,gD,cx,aR,gE,gF,gG,aS,aT,gH int32
var eO,gI,gJ,bq,gK,e,f,g,h,i,eP,cy,cz,cA,cB,br int32
var cC,eQ,eR,eS,ao,gL,gM,aU int32
var gN,gO,gP,gQ,gR,gS,gT,gU,gV,gW,gX,gY,aV,eT int64
var cD float64
_,_,_,_=fj,fD,gf,gO
p=0
eU=m.G0
b=eU-112
m.G0=b
*_i32(a,uint32(b)+104)= -1
cE=b+104
eV=m.G0
c=eV-144
m.G0=c
*_i32(a,uint32(c)+140)=l1
if l2<p{goto ac
}
aW=p
ad:l=l2-aW
cF=0
if cF<l{goto ae
}
t=cF
af:if t<17{goto ag
}
eW=Fn11465(m,4,t,0)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
aX=eW
bs=t
ah:cG=bs<<2
if cG!=0{goto ai
}
aj:cH=int32(*_u8(a,uint32(l1)))
if cH==0{goto ak
}
bt=cH
aa=l1
K=bs
z=aX
T=p
aY=p
bu=p
bv=p
q:bw=aa+1
if bt&255!=37{goto al
}
aZ=aa+2
bx=int32(*_u8(a,uint32(aa)+1))
if bx==37{goto am
}
if bx==42{goto an
}
*_i32(a,uint32(c)+140)=aZ
if 9<uint32((bx-48)&255){goto r
}
gN=Fn37978(m,bw,c+136,10)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
by= *_i32(a,uint32(c)+136)
eZ=int32(*_u8(a,uint32(by)))
if eZ!=36{goto r
}
cJ=by+2
*_i32(a,uint32(c)+140)=cJ
if bv!=0{goto s
}
ab=base.I32_wrap_i64(gN)
if ab<=0{goto n
}
if base.B2i32(t!=0)&base.B2i32(t<ab)!=0{goto n
}
if t==0{goto ao
}
cL=T
ap:bz=1
cM=0
a0=by+bz
a1=cJ
ac=cL
U=ab-bz
a2=bz
bA=cM
a3=cM
t:cO=int32(*_u8(a,uint32(a0)))
if uint32((cO-48)&255)<=9{goto aq
}
bC=a0
ap=a1
cQ=cO
ar:cR=cQ&255
switch cR-104{case 0,4:goto u
case 1,2,3:bD=bC
L=ap
goto v
default:}
if cR==76{goto u
}
bD=bC
L=ap
v:bE=0
if base.B2i32(base.B2i32(t==bE)|a3==bE)&base.B2i32(t<=U)==bE{goto as
}
if a2==0{goto at
}
n: *_i32(a,uint32(c)+16)=8960887
Fn13880(m,8635152,c+16)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
O=z
e:dk= -2
if O==c- -64{bK=dk
goto w
}
dl=dk
dm=O
au:Fn11415(m,dm)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
bK=dl
w:m.G0=c+144
if bK!=0{goto av
}
fj=base.B2i32(l<=0)
if l<=0{goto aw
}
dq=aW-1
ax:dr=int32(*_u8(a,uint32(l1)))
if dr==0{ao=p
goto g
}
if l<=0{goto ay
}
ds=aW
az:at=l1
dt=dr
au=ds
n=l0
P=p
u=p
F=p
v=p
aA:bL=at+1
*_i32(a,uint32(b)+108)=bL
du=dt&255
switch du-9{case 0,1,2,3,4,23:goto aB
default:case 28:goto aC
}
aD:eP=int32(*_u8(a,uint32(n)))
if eP==0{goto c
}
if eP!=du{ao=F
goto g
}
cy=au
cz=n+1
cA=P
cB=u
br=F
cC=v
x:eQ= *_i32(a,uint32(b)+108)
eR=int32(*_u8(a,uint32(eQ)))
if eR!=0{at=eQ
dt=eR
au=cy
n=cz
P=cA
u=cB
F=br
v=cC
goto aA
}
ao=br
g:if l<=0{aU=p
goto j
}
Fn13803(m,l4)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
*_i32(a,uint32(l4)+8)=4
*_i64(a,uint32(l4))=base.I64_extend_i32_s(ao)
aU=p
j:m.G0=b+112
return aU
ac:aW=256
goto ad
ae:t=l
goto af
ag:aX=c- -64
bs=16
goto ah
a:return 0
ai:base.MemoryFill(m,aX,int32(0),cG)
goto aj
y:if cE!=0{goto aE
}
aF:if ba<=0{goto z
}
bJ=ad
dg=ba
aG:dh= *_i32(a,uint32(bJ))
if 2<=dh{goto aH
}
if dh|df!=0{goto aI
}
Fn13880(m,8555511,0)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
O=ad
goto e
ak: *_i32(a,uint32(c)+140)=l1
ad=aX
ba=t
df=p
goto y
aJ: *_i32(a,uint32(c)+140)=da
if a9!=0{goto aK
}
dd=dc
aL:if t!=0{goto aM
}
de=dd
aN:ad=db
ba=de
df=a9
goto y
A:goto aJ
B:c9=int32(*_u8(a,uint32(a8)))
if c9!=0{bt=c9
aa=a8
goto q
}
da=a8
db=z
a9=T
dc=aY
goto A
al:a8=bw
goto B
am:a8=aZ
goto B
s: *_i32(a,uint32(c)+48)=8555626
Fn13880(m,8635152,c+48)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
O=z
goto e
at:Fn13880(m,8555730,0)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
O=z
goto e
an:cI=aa+3
*_i32(a,uint32(c)+140)=cI
a0=aZ
a1=cI
ac=T
U=aY
a2=bu
bA=bv
a3=1
goto t
r:if bu!=0{goto s
}
cN=0
a0=bw
a1=aZ
ac=T
U=aY
a2=cN
bA=1
a3=cN
goto t
ao:if 255<uint32(ab){goto n
}
if ab<T{goto aO
}
cK=ab
aP:cL=cK
goto ap
aO:cK=T
goto aP
aq:gO=Fn37978(m,a1-1,c+140,10)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
bB= *_i32(a,uint32(c)+140)
cP=bB+1
*_i32(a,uint32(c)+140)=cP
e1=int32(*_u8(a,uint32(bB)))
bC=bB
ap=cP
cQ=e1
goto ar
u:cS=ap+1
*_i32(a,uint32(c)+140)=cS
bD=ap
L=cS
goto v
as:cT=int32(*_u8(a,uint32(bD)))
switch cT-68{case 0,1,20,31,32,33,34,35,37,42,43,47,49,52:c3=L
goto C
default:case 23:goto aQ
}
*_i32(a,uint32(c)+32)=base.I32_extend8_s(cT)
Fn13880(m,9595364,c+32)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
O=z
goto e
D:c8=int32(*_u8(a,uint32(a7)))
if c8==0{da=a7
db=bH
a9=ac
dc=bI
goto A
}
bt=c8
aa=a7
K=c7
z=bH
T=ac
aY=bI
bu=a2
bv=bA
goto q
aR:if U<K{goto aS
}
if ac!=0{goto aT
}
N=K+16
aU:if c- -64==z{goto aV
}
e8=Fn11463(m,z,N<<2)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
ar=e8
aW:if N<=K{a6=N
as=ar
goto o
}
c4=(N-K)<<2
if c4==0{a6=N
as=ar
goto o
}
base.MemoryFill(m,ar+K<<2,int32(0),c4)
a6=N
as=ar
o:c5=as+U<<2
fa= *_i32(a,uint32(c5))
c6=1
*_i32(a,uint32(c5))=fa+c6
fb= *_i32(a,uint32(c)+140)
a7=fb
c7=a6
bH=as
bI=U+c6
goto D
k:Fn13880(m,8848117,0)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
O=z
goto e
aX: *_i32(a,uint32(c)+140)=a5
goto k
C:if a3==0{goto aR
}
a7=c3
c7=K
bH=z
bI=U
goto D
aQ:cU=int32(*_u8(a,uint32(L)))
if cU==0{goto k
}
a4=L+1
*_i32(a,uint32(c)+140)=a4
if cU==94{goto aY
}
e2=int32(*_u8(a,uint32(L)))
aq=a4
cX=e2
cY=L
aZ:if cX&255!=93{goto a0
}
e3=int32(*_u8(a,uint32(aq)))
if e3==0{goto k
}
cZ=aq+1
*_i32(a,uint32(c)+140)=cZ
c0=aq
bF=cZ
a1:e4=int32(*_u8(a,uint32(c0)))
if e4!=93{goto a2
}
bG=bF
a3: *_i32(a,uint32(c)+140)=bG
c3=bG
goto C
aY:cV=int32(*_u8(a,uint32(a4)))
if cV==0{goto k
}
cW=L+2
*_i32(a,uint32(c)+140)=cW
aq=cW
cX=cV
cY=a4
goto aZ
a0:c0=cY
bF=aq
goto a1
a2:a5=bF
a4:c1=int32(*_u8(a,uint32(a5)))
if c1==0{goto aX
}
c2=a5+1
if c1!=93{a5=c2
goto a4
}
bG=c2
goto a3
aS:a6=K
as=z
goto o
aT:N=ac
goto aU
aV:E=Fn11465(m,N,4,0)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
gP= *_i64(a,uint32(c)+120)
*_i64(a,uint32(E)+56)=gP
gQ= *_i64(a,uint32(c)+112)
*_i64(a,uint32(E)+48)=gQ
gR= *_i64(a,uint32(c)+104)
*_i64(a,uint32(E)+40)=gR
gS= *_i64(a,uint32(c)+96)
*_i64(a,uint32(E)+32)=gS
gT= *_i64(a,uint32(c)+88)
*_i64(a,uint32(E)+24)=gT
gU= *_i64(a,uint32(c)+80)
*_i64(a,uint32(E)+16)=gU
gV= *_i64(a,uint32(c)+72)
*_i64(a,uint32(E)+8)=gV
gW= *_i64(a,uint32(c)+64)
*_i64(a,uint32(E))=gW
ar=E
goto aW
aK:dd=a9
goto aL
aM:de=t
goto aN
aE: *_i32(a,uint32(cE))=ba
goto aF
z:dj=0
if ad!=c- -64{dl=dj
dm=ad
goto au
}
bK=dj
goto w
aH: *_i32(a,uint32(c))=8555565
Fn13880(m,8635152,c)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
O=ad
goto e
aI:di=dg-1
if di==0{goto z
}
bJ=bJ+4
dg=di
goto aG
E:aU= -2
goto j
av:if 0<l{goto a5
}
Fn13643(m,l4)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
goto E
a5: *_i32(a,uint32(l4)+8)=4
*_i64(a,uint32(l4))= -1
goto E
F:Fn13643(m,l4)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
aU= -1
goto j
aw:fk=Fn13254(m)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
*_i32(a,uint32(l4)+8)=775
*_i32(a,uint32(l4))=fk
dn= *_i32(a,uint32(b)+104)
if 0<dn{goto a6
}
a7:dq= -1
goto ax
a6:do=dn
a8: *_i32(a,uint32(b)+40)=1
fm= *_i32(a,uint32(l4))
fn=Fn13301(m,fm,b+32)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
if fn==0{goto F
}
dp=do-1
if dp!=0{do=dp
goto a8
}
goto a7
ay:ds=0
goto az
G:if eS==0{ao=F
goto g
}
if F!=0{ao=F
goto g
}
if l<=0{goto F
}
*_i32(a,uint32(l4)+8)=4
*_i64(a,uint32(l4))= -1
aU= -1
goto j
a9:eS=1
goto G
c:goto a9
aC:bM=at+2
*_i32(a,uint32(b)+108)=bM
bc=int32(*_u8(a,uint32(at)+1))
if bc==37{goto aD
}
if bc==42{goto ba
}
dx=0
if 9<uint32((bc-48)&255){goto H
}
gX=Fn37978(m,bL,b+100,10)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
bN= *_i32(a,uint32(b)+100)
fq=int32(*_u8(a,uint32(bN)))
if fq!=36{goto H
}
dy=bN+2
*_i32(a,uint32(b)+108)=dy
bd=dy
bO=bN+1
w=dx
d=dq+base.I32_wrap_i64(gX)
I:dz=int32(*_u8(a,uint32(bO)))
if uint32((dz-48)&255)<=9{goto bb
}
be=dz
av=bd
Q=0
bc:dC=be&255
switch dC-104{case 0,4:goto bd
case 1,2,3:bP=be
ae=av
goto J
default:}
if dC!=76{bP=be
ae=av
goto J
}
bd:dD=av+1
*_i32(a,uint32(b)+108)=dD
ft=int32(*_u8(a,uint32(av)))
bP=ft
ae=dD
J:dE=10
bf=7325
switch bP&255-68{case 0,32:ax=dE
ay=bf
az=w
goto h
case 1,33,34,35:goto be
default:case 20,52:goto bf
case 23:goto bg
case 31:goto bh
case 37:goto bi
case 42:goto bj
case 43:goto bk
case 47:bR=Q
bg=w
goto K
case 49:goto bl
}
bm:dH=int32(*_u8(a,uint32(n)))
if dH!=0{bh=dH
G=Q
af=P
V=w
q=u
k=v
goto l
}
goto c
aB:bb=n
bn:dv=int32(*_u8(a,uint32(bb)))
if base.B2i32(5<=uint32(dv-9))&base.B2i32(dv!=32)!=0{cy=au
cz=bb
cA=P
cB=u
br=F
cC=v
goto x
}
bb=bb+1
goto bn
ba:dw=at+3
*_i32(a,uint32(b)+108)=dw
bd=dw
bO=bM
w=2
d=au
goto I
H:bd=bM
bO=bL
w=dx
d=au
goto I
bb:gY=Fn37978(m,bd-1,b+108,10)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
dA= *_i32(a,uint32(b)+108)
dB=dA+1
*_i32(a,uint32(b)+108)=dB
fs=int32(*_u8(a,uint32(dA)))
be=fs
av=dB
Q=base.I32_wrap_i64(gY)
goto bc
b:cy=e
cz=f
cA=g
cB=h
br=F+1
cC=i
goto x
L: *_i32(a,uint32(b)+100)=y
ec=0
j=b+12
*_i32(a,uint32(j)+16)=ec
eT=0
*_i64(a,uint32(j)+8)=eT
*_i64(a,uint32(j))=eT
ed=int32(*_u8(a,uint32(ae)))
if ed!=94{goto bo
}
ee=1
*_i32(a,uint32(j))=ee
ge=int32(*_u8(a,uint32(ae)+1))
bl=ge
Y=ae+ee
bp:ef=Y+2
aN=Y+1
gf=base.B2i32(bl&255==93)
if bl&255==93{goto bq
}
cg=aN
br:if bl&255==93{goto bs
}
eg=Y
bt:ci=cg
ck=cg+(Y^ -1)
cl=eg
cm=ec
ch=ci
cj=ck
eh=cl
aO=cm
bu:ei=int32(*_u8(a,uint32(eh)))
if ei!=45{goto bv
}
em=aO+1
bw:en=1
ci=ch+en
ck=cj+en
cl=ch
cm=em
ch=ci
cj=ck
eh=cl
aO=cm
goto bu
M: *_i32(a,uint32(b)+100)=B
if b9!=0{goto bx
}
ca= -1
by:cb=0
bz:d8=cb+B
f2=int32(*_u8(a,uint32(d8)))
switch f2{case 0,9,10,11,12,13,32:aJ=d8
goto bA
default:}
d9=cb+1
if ca!=d9{cb=d9
goto bz
}
aJ=B+ca
bA: *_i32(a,uint32(b)+100)=aJ
if d7&2!=0{goto bB
}
f4=base.B2i32(l<=0)
if l<=0{goto N
}
if d<l2{goto N
}
e=d
f=B
g=aj
h=ak
i=al
goto b
l:dO=bh
o=n
bC:bS=dO&255
if uint32(bS-9)<5{goto O
}
if bS==32{goto O
}
if bS==0{goto c
}
switch af&255-91{case 0:y=o
cd=G
eb=V
ce=q
cf=k
goto L
default:case 8,24:B=o
b9=G
aj=af
d7=V
ak=q
al=k
goto M
case 11:goto bD
case 14:goto bE
}
e=d
f=o
g=af
h=q
i=k
goto b
h:dN=int32(*_u8(a,uint32(n)))
if dN==0{goto c
}
bh=dN
G=Q
af=105
V=az
q=ax
k=ay
goto l
bi:ax=0
ay=bf
az=w
goto h
be:dM=int32(*_u8(a,uint32(n)))
if dM==0{goto c
}
bh=dM
G=Q
af=102
V=w
q=u
k=v
goto l
K:dK=int32(*_u8(a,uint32(n)))
if dK==0{goto c
}
dL=115
if bg&1==0{bh=dK
G=bR
af=dL
V=bg
q=u
k=v
goto l
}
B=n
b9=bR
aj=dL
d7=bg
ak=u
al=v
goto M
bh:dI=1
if uint32(Q)<=uint32(dI){goto bF
}
dJ=Q
bG:bR=dJ
bg=w|1
goto K
bg:fy=int32(*_u8(a,uint32(n)))
if fy==0{goto c
}
y=n
cd=Q
eb=w|1
ce=u
cf=v
goto L
bl:ax=dE
ay=7326
az=w|4
goto h
bf:ax=16
ay=bf
az=w
goto h
bk:ax=8
ay=bf
az=w
goto h
bj:if bc==42{goto bH
}
dF=0
dG=base.B2i32(l<=dF)
if base.B2i32(dG==dF)&base.B2i32(l2<=d)!=0{goto bm
}
bQ=d+1
if dG==0{goto bI
}
Fn11558(m,l4,base.I64_extend_i32_s(d),base.I64_extend_i32_s(n-l0))
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
e=bQ
f=n
g=P
h=u
i=v
goto b
bH:e=d
f=n
g=P
h=u
i=v
goto b
bI:aw= *_i32(a,uint32(l3+d<<4))
fu= *_i32(a,uint32(aw)+24)
if fu!=0{goto bJ
}
Fn13804(m,aw+8)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
*_i32(a,uint32(aw)+16)=4
*_i64(a,uint32(aw)+8)=base.I64_extend_i32_s(n-l0)
e=bQ
f=n
g=P
h=u
i=v
goto b
bJ:Fn11616(m,aw,base.I64_extend_i32_s(n-l0))
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
e=bQ
f=n
g=P
h=u
i=v
goto b
bF:dJ=dI
goto bG
bK:f1=int32(*_u8(a,uint32(d6)))
eS=base.B2i32(f1==0)
goto G
P:goto bK
O:d5=o+1
f0=int32(*_u8(a,uint32(d5)))
dO=f0
o=d5
goto bC
bD:fR=0
*_u8(a,uint32(b)+32)=uint8(fR)
dX=V|816
*_i32(a,uint32(b)+100)=b+32
if uint32(G+-64)<4294967233{goto bL
}
b3=G
bM:if b3==0{goto bN
}
fS=int32(*_u8(a,uint32(o)))
ag=0
b4=fS
s=dX
ah=b+32
ai=o
bO:b5=b+32+ag
b6=b4&255
if 10<=uint32(b6-48){goto bP
}
aG=s& -49
p: *_u8(a,uint32(b5))=uint8(b4)
bk=1
*_i32(a,uint32(b)+100)=b5+bk
dY=ag+bk
dZ=ah+bk
d0=int32(*_u8(a,uint32(ag+o+bk)))
if d0!=0{goto bQ
}
bR:I=aG
J=dZ
D=o+dY
f:if I&32==0{goto bS
}
if I&512!=0{d6=D
goto P
}
d1=1
b7=J-d1
*_i32(a,uint32(b)+100)=b7
fT=int32(*_u8(a,uint32(b7)))
if fT|32==101{b8=b7
X=D-d1
goto Q
}
d2=2
d3=J-d2
*_i32(a,uint32(b)+100)=d3
b8=d3
X=D-d2
Q:aH=102
if I&2!=0{goto bT
}
d4=0
*_u8(a,uint32(b8))=uint8(d4)
cD=Fn13787(m,b+32,d4)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
fV=base.B2i32(l<=0)
if l<=0{goto R
}
if d<l2{goto R
}
e=d
f=X
g=aH
h=q
i=k
goto b
bE:fz=0
*_u8(a,uint32(b)+32)=uint8(fz)
dP=V|112
*_i32(a,uint32(b)+100)=b+32
if uint32(G+-64)<4294967233{goto bU
}
bT=G
bV:if bT==0{goto bW
}
fA=int32(*_u8(a,uint32(o)))
W=0
A=dP
bU=fA
r=q
bX:bV=b+32+W
switch bU&255-43{case 0,2:goto bY
default:case 5:goto bZ
case 6,7,8,9,10,11,12:goto b0
case 13,14:goto b1
case 22,23,24,25,26,27,54,55,56,57,58,59:goto b2
case 45,77:goto b3
}
i:bj=bV
aA=A
aB=W+o
x=r
S:if aA&32!=0{goto b4
}
b0=bj-1
fB=int32(*_u8(a,uint32(b0)))
if fB|32!=120{goto b5
}
*_i32(a,uint32(b)+100)=b0
dU=b0
C=aB-1
b6:H=105
if aA&2!=0{goto b7
}
dV=0
*_u8(a,uint32(dU))=uint8(dV)
aV=m.T0[k].(func(*base.Module,int32,int32,int32)int64)(m,b+32,dV,x)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
if aA&4==0{goto T
}
if 0<=aV{goto T
}
*_i64(a,uint32(b))=aV
fD=Fn11088(m,b+32,64,8442292,b)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
fF=base.B2i32(l<=0)
if l<=0{goto U
}
if d<l2{goto U
}
e=d
f=C
g=H
h=x
i=k
goto b
bU:bT=63
goto bV
bW:bj=b+32
aA=dP
aB=o
x=q
goto S
b8:bj=b+32+bZ
aA=S
aB=bZ+o
x=R
goto S
d: *_u8(a,uint32(bV))=uint8(bU)
bY=1
*_i32(a,uint32(b)+100)=bV+bY
bZ=W+bY
dT=int32(*_u8(a,uint32(W+o+bY)))
if dT!=0{goto b9
}
ca:goto b8
b3:if A&128==0{goto i
}
if W!=1{goto i
}
R=16
S=A& -129
goto d
bY:if A&16==0{goto i
}
R=r
S=A& -17
goto d
b2:if r<11{goto i
}
R=r
S=A& -177
goto d
b1:if r!=0{goto cb
}
bX=10
cc:if bX<9{goto i
}
R=bX
S=A& -177
goto d
b0:if r!=0{goto cd
}
dS=10
ce:R=dS
S=A& -177
goto d
bZ:dQ=A|128
if r==16{goto cf
}
dR=A
cg:if r!=0{goto ch
}
bi=dQ
ci:if r!=0{goto cj
}
bW=8
ck:if bi&64!=0{R=bW
S=bi& -113
goto d
}
R=bW
S=bi& -241
goto d
cf:dR=dQ
goto cg
ch:bi=dR
goto ci
cj:bW=r
goto ck
cd:dS=r
goto ce
cb:bX=r
goto cc
b9:if base.B2i32(W==bT-1)==0{W=bZ
A=S
bU=dT
r=R
goto bX
}
goto ca
b4:d6=aB
goto P
b5:dU=bj
C=aB
goto b6
b7:e=d
f=C
g=H
h=x
i=k
goto b
T:fM=base.B2i32(l<=0)
if l<=0{goto V
}
if d<l2{goto V
}
e=d
f=C
g=H
h=x
i=k
goto b
U:b1=d+1
if fF==0{goto cl
}
Fn11563(m,l4,base.I64_extend_i32_s(d),b+32)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
e=b1
f=C
g=H
h=x
i=k
goto b
cl:aC= *_i32(a,uint32(l3+d<<4))
fG= *_i32(a,uint32(aC)+24)
if fG!=0{goto cm
}
Fn13804(m,aC+8)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
aD=Fn37997(m,b+32)
a=m.M
aE=Fn11462(m,(aD+28)&-8)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
*_i32(a,uint32(aE)+16)=aD
*_i64(a,uint32(aE)+8)=0
*_i64(a,uint32(aE))=94489280513
dW=aE+20
if aD!=0{goto cn
}
co:fK=0
*_u8(a,uint32(aD+dW))=uint8(fK)
*_i32(a,uint32(aC)+16)=262
*_i32(a,uint32(aC)+8)=aE
e=b1
f=C
g=H
h=x
i=k
goto b
cm:Fn11620(m,aC,b+32)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
e=b1
f=C
g=H
h=x
i=k
goto b
cn:base.MemoryCopy(m,dW,b+32,aD)
goto co
V:b2=d+1
if fM==0{goto cp
}
Fn11558(m,l4,base.I64_extend_i32_s(d),aV)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
e=b2
f=C
g=H
h=x
i=k
goto b
cp:aF= *_i32(a,uint32(l3+d<<4))
fN= *_i32(a,uint32(aF)+24)
if fN!=0{goto cq
}
Fn13804(m,aF+8)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
*_i32(a,uint32(aF)+16)=4
*_i64(a,uint32(aF)+8)=aV
e=b2
f=C
g=H
h=x
i=k
goto b
cq:Fn11616(m,aF,aV)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
e=b2
f=C
g=H
h=x
i=k
goto b
bL:b3=63
goto bM
bN:I=dX
J=b+32
D=o
goto f
cr:I=s
J=b5
D=ag+o
goto f
W:if s&544!=512{goto cr
}
aG=s&-817|48
goto p
cs:if b6!=101{I=s
J=ah
D=ai
goto f
}
goto W
ct:if s&256==0{I=s
J=ah
D=ai
goto f
}
aG=s& -273
goto p
cu:if s&16==0{I=s
J=ah
D=ai
goto f
}
aG=s& -17
goto p
bP:switch b6-43{case 0,2:goto cu
case 1,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25:I=s
J=ah
D=ai
goto f
case 3:goto ct
case 26:goto W
default:goto cs
}
bQ:if ag!=b3-1{ag=dY
b4=d0
s=aG
ah=dZ
ai=ai+1
goto bO
}
goto bR
bS:b8=J
X=D
goto Q
bT:e=d
f=X
g=aH
h=q
i=k
goto b
R:if fV==0{goto cv
}
Fn11561(m,l4,base.I64_extend_i32_s(d),cD)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
e=d+1
f=X
g=aH
h=q
i=k
goto b
cv:aI= *_i32(a,uint32(l3+d<<4))
fW= *_i32(a,uint32(aI)+24)
if fW!=0{goto cw
}
Fn13804(m,aI+8)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
*_i32(a,uint32(aI)+16)=5
*_f64(a,uint32(aI)+8)=cD
e=d+1
f=X
g=aH
h=q
i=k
goto b
cw:Fn11617(m,aI,cD)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
e=d+1
f=X
g=aH
h=q
i=k
goto b
bx:ca=b9
goto by
bB:f3= *_i32(a,uint32(b)+100)
e=d
f=f3
g=aj
h=ak
i=al
goto b
N:cc=d+1
if f4==0{goto cx
}
Fn11564(m,l4,base.I64_extend_i32_s(d),B,aJ-B)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
gd= *_i32(a,uint32(b)+100)
e=cc
f=gd
g=aj
h=ak
i=al
goto b
cx:aK= *_i32(a,uint32(l3+d<<4))
f5= *_i32(a,uint32(aK)+24)
if f5!=0{goto cy
}
Fn13804(m,aK+8)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
aL=aJ-B
aM=Fn11462(m,(aL+28)&-8)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
*_i32(a,uint32(aM)+16)=aL
*_i64(a,uint32(aM)+8)=0
*_i64(a,uint32(aM))=94489280513
ea=aM+20
if aL!=0{goto cz
}
cA:ga=0
*_u8(a,uint32(aL+ea))=uint8(ga)
*_i32(a,uint32(aK)+16)=262
*_i32(a,uint32(aK)+8)=aM
gb= *_i32(a,uint32(b)+100)
e=cc
f=gb
g=aj
h=ak
i=al
goto b
cy:Fn11621(m,aK,B,aJ-B)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
f7= *_i32(a,uint32(b)+100)
e=cc
f=f7
g=aj
h=ak
i=al
goto b
cz:base.MemoryCopy(m,ea,B,aL)
goto cA
bo:bl=ed
Y=ae
goto bp
bq:cg=ef
goto br
bs:eg=aN
goto bt
X:if co&255!=93{goto cB
}
ez=cn
cC: *_i32(a,uint32(b)+108)=ez
if cd!=0{goto cD
}
ct= -1
cE:gu= *_i32(a,uint32(b)+12)
gv= *_i32(a,uint32(b)+28)
eA= *_i32(a,uint32(b)+24)
gw= *_i32(a,uint32(b)+20)
eB= *_i32(a,uint32(b)+16)
aQ=y
eC=ct
cF:bo=int32(*_i8(a,uint32(aQ)))
if bo==0{Z=aQ
goto Y
}
if 0<eB{goto cG
}
cH:if 0<eA{goto cI
}
cJ:cv=0
cw=1
Z:if gu!=0{goto cK
}
eJ=cv
cL:if eJ==0{Z=aQ
goto Y
}
eK=1
eL=eC-eK
if eL!=0{aQ=aQ+eK
eC=eL
goto cF
}
Z=y+ct
Y: *_i32(a,uint32(b)+100)=Z
eM=b+12
gA= *_i32(a,uint32(eM)+8)
Fn11415(m,gA)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
eN= *_i32(a,uint32(eM)+16)
if eN!=0{goto cM
}
cN:if y==Z{ao=F
goto g
}
if eb&2!=0{goto cO
}
gD=base.B2i32(l<=0)
if l<=0{goto aa
}
if d<l2{goto aa
}
e=d
f=y
g=91
h=ce
i=cf
goto b
cP: *_i32(a,uint32(j)+4)=1
gk= *_i32(a,uint32(j)+8)
*_u8(a,uint32(gk))=uint8(aP)
gl=int32(*_u8(a,uint32(aN)))
eo=aN
cn=ef
co=gl
goto X
ab:goto cP
bv:if ei!=93{em=aO
goto bw
}
gg=Fn11465(m,1,cj,0)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
*_i32(a,uint32(j)+8)=gg
ej=0
if ej<aO{goto cQ
}
ek=ej
cR:el=0
*_i32(a,uint32(j)+12)=el
*_i32(a,uint32(j)+16)=ek
*_i32(a,uint32(j)+4)=el
aP=int32(*_u8(a,uint32(Y)))
if aP==93{goto ab
}
if aP==45{goto ab
}
eo=Y
cn=aN
co=aP
goto X
cQ:gi=Fn11465(m,2,aO,0)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
ek=gi
goto cR
cB:ep=eo
bm=co
am=aP
an=cn
cS:bn=int32(*_i8(a,uint32(an)))
if bn==45{goto cT
}
if bm&255==45{goto cU
}
ew= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=ew+1
gs= *_i32(a,uint32(j)+8)
*_u8(a,uint32(ew+gs))=uint8(bm)
cV:cq=an
cW:gt=int32(*_u8(a,uint32(cq)))
cr=cq
ex=am
cs=gt
cX:ey=cr+1
if cs&255!=93{ep=cr
bm=cs
am=ex
an=ey
goto cS
}
ez=ey
goto cC
cT:cr=an
ex=bm
cs=45
goto cX
cU:if bn==93{goto cY
}
gq= *_i32(a,uint32(j)+16)
et= *_i32(a,uint32(j)+12)
cp=gq+et<<1
if base.I32_extend8_s(am)<bn{goto cZ
}
*_u8(a,uint32(cp))=uint8(bn)
eu=am
c0: *_u8(a,uint32(cp)+1)=uint8(eu)
ev=1
*_i32(a,uint32(j)+12)=et+ev
cq=an+ev
goto cW
cY:eq= *_i32(a,uint32(j)+4)
er=1
*_i32(a,uint32(j)+4)=eq+er
gm= *_i32(a,uint32(j)+8)
*_u8(a,uint32(eq+gm))=uint8(am)
gn=int32(*_u8(a,uint32(ep)))
es= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=es+er
gp= *_i32(a,uint32(j)+8)
*_u8(a,uint32(es+gp))=uint8(gn)
goto cV
cZ: *_u8(a,uint32(cp))=uint8(am)
gr=int32(*_u8(a,uint32(an)))
eu=gr
goto c0
cD:ct=cd
goto cE
cG:cu=gw
eD=eB
c1:gx=int32(*_u8(a,uint32(cu)))
if gx==bo&255{goto c2
}
eE=1
eF=eD-eE
if eF!=0{cu=cu+eE
eD=eF
goto c1
}
goto cH
c2:cv=1
cw=0
goto Z
cI:bp=gv
eG=eA
c3:gy=int32(*_i8(a,uint32(bp)))
if bo<gy{goto c4
}
eH=1
gz=int32(*_i8(a,uint32(bp+eH)))
if!(gz<bo){cv=eH
cw=0
goto Z
}
c4:eI=eG-1
if eI!=0{bp=bp+2
eG=eI
goto c3
}
goto cJ
cK:eJ=cw
goto cL
cM:Fn11415(m,eN)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
goto cN
m:gK= *_i32(a,uint32(b)+100)
e=bq
f=gK
g=91
h=ce
i=cf
goto b
cO:bq=d
goto m
aa:cx=d+1
if gD==0{goto c5
}
Fn11564(m,l4,base.I64_extend_i32_s(d),y,Z-y)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
bq=cx
goto m
c5:aR= *_i32(a,uint32(l3+d<<4))
gE= *_i32(a,uint32(aR)+24)
if gE!=0{goto c6
}
Fn13804(m,aR+8)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
aS=Z-y
aT=Fn11462(m,(aS+28)&-8)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
*_i32(a,uint32(aT)+16)=aS
*_i64(a,uint32(aT)+8)=0
*_i64(a,uint32(aT))=94489280513
eO=aT+20
if aS!=0{goto c7
}
c8:gI=0
*_u8(a,uint32(aS+eO))=uint8(gI)
*_i32(a,uint32(aR)+16)=262
*_i32(a,uint32(aR)+8)=aT
bq=cx
goto m
c6:Fn11621(m,aR,y,Z-y)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
bq=cx
goto m
c7:base.MemoryCopy(m,eO,y,aS)
goto c8
}
func Fn9391(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var i,F,cS,gC,gD,n,a0,cT,a1,cU,gE,a2,cV,gF,gG,cW int32
var gH,cX,ap,cY,d,cZ,a3,aq,f,S,o,gI,ar,a4,T,a5 int32
var a6,q,a7,c0,a8,c1,gJ,a9,gK,gL,c2,gM,c3,as,c4,c5 int32
var c6,at,c7,gN,gO,gP,c8,gQ,c9,da,db,gR,gS,U,gT,gU int32
var gV,dc,gW,dd,de,V,gX,gY,df,gZ,dg,g0,g1,x,y,z int32
var b,r,g,ba,au,g2,dh,di,bb,bc,bd,A,g3,s,W,be int32
var g4,dj,dk,av,bf,dl,bg,g5,bh,g6,g7,dm,g8,bi,dn,do int32
var dp,dq,g9,dr,bj,ha,ds,dt,bk,bl,bm,hb,du,bn,dv,hc int32
var hd,dw,he,hf,dx,dy,dz,dA,dB,hg,dC,bo,dD,hh,dE,dF int32
var aw,bp,dG,dH,bq,dI,hi,br,hj,hk,dJ,hl,hm,dK,dL,dM int32
var dN,hn,B,ho,hp,dO,bs,dP,bt,hq,bu,hr,hs,dQ,ht,dR int32
var X,dS,bv,dT,bw,dU,bx,dV,dW,by,dX,dY,dZ,hu,d0,d1 int32
var hv,bz,hw,d2,d3,bA,G,bB,H,bC,hx,hy,bD,d4,d5,d6 int32
var ax,ay,hz,hA,hB,hC,hD,d7,az,d8,d9,Y,bE,h,Z,c int32
var aa,I,hE,ab,t,ea,hF,hG,eb,bF,bG,ec,bH,hH,bI,hI int32
var hJ,ed,hK,ee,ef,eg,hL,eh,hM,bJ,aA,bK,ei,bL,hN,bM int32
var hO,hP,ej,hQ,ek,el,em,hR,en,l,aB,bN,eo,bO,hS,bP int32
var hT,hU,ep,hV,eq,er,es,hW,hX,hY,bQ,hZ,et,eu,bR,J int32
var bS,K,bT,h0,h1,bU,ev,ew,ex,aC,aD,h2,h3,h4,ey,ez int32
var bV,eA,eB,eC,u,h5,bW,aE,eD,eE,eF,bX,bY,eG,h6,eH int32
var h7,eI,bZ,eJ,b0,eK,h8,eL,eM,eN,eO,b1,b2,eP,h9,eQ int32
var ia,eR,b3,eS,b4,ib,eT,eU,ic,id,ie,C,b5,ig,eV,b6 int32
var eW,aF,aG,eX,ih,ii,eY,b7,eZ,b8,ac,ij,ik,b9,il,e0 int32
var e1,ad,v,im,ae,e2,e3,e4,in,aH,io,ca,e5,cb,af,ag int32
var cc,ip,iq,e6,e7,e8,aI,aJ,ir,is,it,iu,D,cd,iv,e9 int32
var ce,fa,aK,aL,fb,iw,ix,fc,cf,fd,cg,ch,iy,iz,ci,ah int32
var cj,fe,ck,iA,cl,iB,iC,ff,iD,fg,fh,fi,iE,fj,fk,fl int32
var aM,fm,fn,aN,fo,aO,ai,iF,fp,fq,cm,fr,cn,aP,co,fs int32
var cp,ft,iG,cq,iH,iI,fu,iJ,fv,fw,fx,iK,aj,iL,iM,fy int32
var iN,fz,fA,fB,fC,L,cr,fD,iO,iP,N,cs,fE,iQ,O,ct int32
var fF,aQ,aR,cu,fG,cv,fH,iR,cw,iS,iT,fI,iU,fJ,fK,fL int32
var iV,iW,j,k,aS,fM,fN,fO,fP,aT,cx,fQ,fR,cy,fS,iX int32
var cz,iY,iZ,fT,i0,i1,fU,fV,fW,fX,i2,w,fY,E,i3,i4 int32
var fZ,i5,cA,f0,cB,i6,cC,f1,i7,i8,f2,i9,f3,P,f4,cD int32
var f5,ja,f6,f7,cE,Q,cF,R,cG,jb,jc,cH,f8,f9,ga,aU int32
var aV,jd,je,jf,gb,gc,e,gd,ak,jg,ge,gf,cI,p,cJ,jh int32
var cK,ji,jj,gg,aW,gh,jk,aX,gi,aY,gj,cL,gk,jl,cM,jm int32
var jn,gl,jo,gm,gn,gp,gq,jp,al,jq,jr,js,gr,jt,aZ,gs int32
var cN,am,ju,jv,gt,jw,gu,cO,an,jx,jy,gv,jz,gw,jA,gx int32
var cP,jB,jC,jD,ao,jE,jF,gy,jG,gz int32
var gA,jH,jI,cQ,jJ,gB,jK,jL,cR,jM int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=gF,gK,gO,g6,hc,hj,hr,hI,hO,hT,id,iB,iH,iS,iY,i7
_,_,_,_=ji,jm,jH,jK
i=0
F=l5&1
if F!=0{goto P
}
cS=1000
Q:gC= *_i32(a,uint32(cS)+uint32(_consts[17]))
gD= *_i32(a,uint32(gC)+16)
if gD!=0{goto R
}
if F!=0{goto S
}
ar=976
T:a4= *_i32(a,uint32(ar)+uint32(_consts[17]))
if a4==0{goto s
}
T= *_i32(a,uint32(a4)+16)
if T==0{goto s
}
a5=l5&1
if a5!=0{goto U
}
a6=28001432
V:if a5!=0{goto W
}
q=984
X:a7= *_i32(a,uint32(q)+uint32(_consts[17]))
if a7!=0{goto Y
}
a9=T
Z:gK=Fn13743(m,a6,a9,0)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
c2= *_i32(a,uint32(q)+uint32(_consts[17]))
gM= *_i32(a,uint32(c2)+16)
c3=c2
as=a9
c4=gM
aa:if T!=0{goto ab
}
ac:c6= *_i32(a,uint32(q)+uint32(_consts[17]))
*_i32(a,uint32(c6)+16)=as
at=l1+as
if l5&1!=0{goto ad
}
c7=988
ae:gN= *_i32(a,uint32(c7)+uint32(_consts[17]))
if uint32(gN)<=uint32(at){goto af
}
c9=c6
da=as
ag:if l1!=0{goto ah
}
ai:db= *_i32(a,uint32(q)+uint32(_consts[17]))
*_i32(a,uint32(db)+16)=at
gR=Fn11472(m,db+20,at)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
*_i32(a,uint32(l2))=gR
U= *_i32(a,uint32(ar)+uint32(_consts[17]))
gT= *_i32(a,uint32(U)+16)
*_i32(a,uint32(l3))=gT+l1
gU=int32(*_u8(a,uint32(U)+4))
if gU&64!=0{goto t
}
gV= *_i32(a,uint32(U))
dc=gV-1
*_i32(a,uint32(U))=dc
if dc!=0{goto t
}
Fn11415(m,U)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
t: *_i32(a,uint32(ar)+uint32(_consts[17]))=0
dd=l5&1
if dd!=0{goto aj
}
de=28001428
ak: *_i32(a,uint32(de))=0
V= *_i32(a,uint32(q)+uint32(_consts[17]))
if V!=0{goto al
}
am:if dd!=0{goto an
}
dg=28001436
ao: *_i32(a,uint32(dg))=0
return
e:b=aq
r=z
g=x
ba=y
f:switch r{case 0:goto ap
case 1:goto aq
case 2:goto ar
case 3:goto as
case 4:goto at
case 5:goto au
default:}
if f-b<2{goto av
}
fj=int32(*_u8(a,uint32(b)))
if fj==61{aN=b
goto j
}
if fj!=32{w=b
goto d
}
fk=int32(*_u8(a,uint32(b)+1))
if fk==61{goto aw
}
if fk!=32{w=b
goto d
}
fl=b+2
if uint32(f)<=uint32(fl){goto ax
}
aM=fl
ay:fm=int32(*_u8(a,uint32(aM)))
if fm!=32{goto az
}
fn=aM+1
if uint32(fn)<uint32(f){aM=fn
goto ay
}
e=b
b:gd= *_i32(a,uint32(n)+uint32(_consts[17]))
if uint32(e)<=uint32(f){goto aA
}
ak=0
aB:if ak!=0{goto aC
}
ge=gd
aD: *_i32(a,uint32(ge)+16)=ak
gf=l5&1
if gf!=0{goto aE
}
cI=28001432
aF:if gf!=0{goto aG
}
p=984
aH:cJ= *_i32(a,uint32(p)+uint32(_consts[17]))
if cJ!=0{goto aI
}
cK=0
ji=Fn13743(m,cI,cK,cK)
a=m.M
jj=m.ExcPending
if jj!=0{goto a
}
gg= *_i32(a,uint32(p)+uint32(_consts[17]))
*_i32(a,uint32(gg)+16)=0
aW=cK
gh=gg
aJ:jk=0
*_u8(a,uint32(aW+gh)+20)=uint8(jk)
aX= *_i32(a,uint32(p)+uint32(_consts[17]))
if l4&12!=0{goto aK
}
gx=aW
cP=aX
aL:jB= *_i32(a,uint32(cP)+16)
jC=Fn11472(m,cP+20,jB)
a=m.M
jD=m.ExcPending
if jD!=0{goto a
}
ao= *_i32(a,uint32(p)+uint32(_consts[17]))
if ao!=0{goto aM
}
aN:if l5&1!=0{goto aO
}
gz=28001436
aP: *_i32(a,uint32(gz))=0
*_i32(a,uint32(l2))=jC
*_i32(a,uint32(l3))=gx
return
aQ:x=i
y=i
z=6
goto e
aR:x=i
y=i
z=5
goto e
aS:x=i
y=i
z=4
goto e
aT:x=i
y=i
z=3
goto e
aU:x=i
y=i
z=2
goto e
aV:x=i
y=i
z=1
goto e
P:cS=848
goto Q
R:if F!=0{goto aW
}
n=976
aX:a0= *_i32(a,uint32(n)+uint32(_consts[17]))
if a0!=0{goto aY
}
a2=l1
aZ:if F!=0{goto a0
}
cV=28001424
a1:gF=Fn13743(m,cV,a2,0)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
cW= *_i32(a,uint32(n)+uint32(_consts[17]))
gH= *_i32(a,uint32(cW)+16)
cX=cW
ap=a2
cY=gH
a2:if l1!=0{goto a3
}
a4:if F!=0{goto a5
}
d=28001400
a6:if F!=0{goto a7
}
cZ=952
a8:a3= *_i32(a,uint32(n)+uint32(_consts[17]))
*_i32(a,uint32(a3)+16)=ap
aq=a3+20
f=aq+ap
S=l5&1
if S!=0{goto a9
}
o=1016
ba:gI= *_i32(a,uint32(o)+uint32(_consts[17]))
switch gI{case 0:goto aU
case 1:goto aT
case 2:goto aS
case 3:goto aR
case 4:goto aQ
case 5:goto bb
default:goto aV
}
aW:n=824
goto aX
aY:cT= *_i32(a,uint32(a0)+16)
a1=cT+l1
if l5&1!=0{goto bc
}
cU=980
bd:gE= *_i32(a,uint32(cU)+uint32(_consts[17]))
if uint32(a1)<uint32(gE){cX=a0
ap=a1
cY=cT
goto a2
}
a2=a1
goto aZ
bc:cU=828
goto bd
a0:cV=28001272
goto a1
a:return
a3:base.MemoryCopy(m,cX+cY+20,l0,l1)
goto a4
a5:d=28001248
goto a6
a7:cZ=800
goto a8
bb:x=aq
y=aq
z=0
goto e
a9:o=864
goto ba
s: *_i32(a,uint32(l3))=l1
g0=Fn11472(m,l0,l1)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
*_i32(a,uint32(l2))=g0
return
S:ar=824
goto T
U:a6=28001280
goto V
W:q=832
goto X
Y:c0= *_i32(a,uint32(a7)+16)
a8=c0+T
if a5!=0{goto be
}
c1=988
bf:gJ= *_i32(a,uint32(c1)+uint32(_consts[17]))
if uint32(a8)<uint32(gJ){c3=a7
as=a8
c4=c0
goto aa
}
a9=a8
goto Z
be:c1=836
goto bf
ab:c5=20
base.MemoryCopy(m,c3+c4+c5,a4+c5,T)
goto ac
ad:c7=836
goto ae
af:gO=Fn13743(m,a6,at,0)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
c8= *_i32(a,uint32(q)+uint32(_consts[17]))
gQ= *_i32(a,uint32(c8)+16)
c9=c8
da=gQ
goto ag
ah:base.MemoryCopy(m,c9+da+20,l0,l1)
goto ai
aj:de=28001276
goto ak
al:gX=int32(*_u8(a,uint32(V)+4))
if gX&64!=0{goto u
}
gY= *_i32(a,uint32(V))
df=gY-1
*_i32(a,uint32(V))=df
if df!=0{goto u
}
Fn11415(m,V)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
u: *_i32(a,uint32(q)+uint32(_consts[17]))=0
goto am
an:dg=28001284
goto ao
bg:E=fM
bh:i3=int32(*_u8(a,uint32(E)))
i4=int32(*_i8(a,uint32(i3)+uint32(_consts[18])))
if 0<=i4{goto bi
}
fZ=E+1
if uint32(fZ)<uint32(f){E=fZ
goto bh
}
e=b
goto b
v:b=fY
r=4
goto f
d: *_i32(a,uint32(o)+uint32(_consts[17]))=2
fY=w
goto v
au:if uint32(f)<=uint32(b){goto bj
}
aS=int32(*_u8(a,uint32(b)))
if uint32(aS)<65{goto w
}
if 91<=uint32(aS){goto bk
}
bl:fM=b+1
if uint32(fM)<uint32(f){goto bg
}
e=b
goto b
c:b=j
r=1
g=k
goto f
bm:r=0
g=aO
ba=ai
goto f
bn:base.Wasm_trap_unreachable()
for{}
bo:Fn9393(m,d,g,N,1,39)
a=m.M
iW=m.ExcPending
if iW!=0{goto a
}
w=N
goto d
g:ct=l5&1
if ct!=0{goto bp
}
fF=28001432
bq:aQ=O-ba
if ct!=0{goto br
}
aR=984
bs:cu= *_i32(a,uint32(aR)+uint32(_consts[17]))
if cu!=0{goto bt
}
cw=aQ
bu:iS=Fn13743(m,fF,cw,0)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
fI= *_i32(a,uint32(aR)+uint32(_consts[17]))
iU= *_i32(a,uint32(fI)+16)
fJ=cw
fK=fI
fL=iU
bv:if aQ!=0{goto bw
}
bx:iV= *_i32(a,uint32(aR)+uint32(_consts[17]))
*_i32(a,uint32(iV)+16)=fJ
w=O
goto d
by:N=g+2
cs=fC
bz:fE=cs&255
if fE==39{goto x
}
if fE==62{goto x
}
if uint32(f)<=uint32(N){e=g
goto b
}
iQ=int32(*_u8(a,uint32(N)))
N=N+1
cs=iQ
goto bz
bA:L=g+2
cr=fA
bB:fD=cr&255
if fD==34{goto y
}
if fD==62{goto y
}
if uint32(f)<=uint32(L){e=g
goto b
}
iO=int32(*_u8(a,uint32(L)))
L=L+1
cr=iO
goto bB
bC:fB=g+1
fC=int32(*_u8(a,uint32(g)+1))
if fC==62{O=fB
goto g
}
goto by
bD:fz=g+1
fA=int32(*_u8(a,uint32(g)+1))
if fA==62{O=fz
goto g
}
goto bA
bE:aj=dh
bF:iL=int32(*_u8(a,uint32(aj)))
iM=int32(*_u8(a,uint32(iL)+uint32(_consts[19])))
if iM&32!=0{goto bG
}
Fn9393(m,d,g,aj,0,32)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
w=aj
goto d
bH:if 33<=uint32(au){goto bI
}
bJ:O=g+1
goto g
at:if f-b<2{goto bK
}
if S!=0{goto bL
}
Y=28001432
bM:if S!=0{goto bN
}
bE=992
bO:if S!=0{goto bP
}
h=984
bQ:if S!=0{goto bR
}
Z=988
bS:c=b
aa=b
bT:I=int32(*_u8(a,uint32(c)))
hE=int32(*_i8(a,uint32(I)+uint32(_consts[20])))
if hE<0{goto bU
}
if uint32(I)<=62{goto bV
}
if uint32(I)<=90{goto bW
}
if 26<=uint32((I-97)&255){goto k
}
bX: *_i32(a,uint32(o)+uint32(_consts[17]))=3
b=c
r=5
g=c
goto f
z:b=d9
r=2
goto f
as:if uint32(f)<=uint32(b){goto bY
}
dC=1
bo=b+dC
dD=int32(*_u8(a,uint32(b)))
hh=int32(*_i8(a,uint32(dD)+uint32(_consts[21])))
if hh<0{goto bZ
}
dE=l5&1
if dE!=0{goto b0
}
dF=28001432
b1:if dE!=0{goto b2
}
aw=984
b3:bp= *_i32(a,uint32(aw)+uint32(_consts[17]))
if bp!=0{goto b4
}
br=dC
b5:hj=Fn13743(m,dF,br,0)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
dJ= *_i32(a,uint32(aw)+uint32(_consts[17]))
hl= *_i32(a,uint32(dJ)+16)
hm=int32(*_u8(a,uint32(b)))
dK=br
dL=dJ
dM=hl
dN=hm
b6: *_u8(a,uint32(dL+dM)+20)=uint8(dN)
hn= *_i32(a,uint32(aw)+uint32(_consts[17]))
*_i32(a,uint32(hn)+16)=dK
az=bo
d8=9
b7:switch d8-4{case 0,2,3,4:goto bn
case 1:fY=az
goto v
case 5:j=az
k=g
goto c
default:d9=az
goto z
}
ar:if uint32(f)<=uint32(b){goto b8
}
di=1
bb=l5&di
if bb!=0{goto b9
}
bc=28001432
ca:if bb!=0{goto cb
}
bd=988
cc:if bb!=0{goto cd
}
A=984
ce:g3=int32(*_u8(a,uint32(b)))
if g3!=60{goto cf
}
dr=b+1
bj= *_i32(a,uint32(A)+uint32(_consts[17]))
if bj==0{du=b
bn=di
dv=dr
goto cg
}
ha= *_i32(a,uint32(bj)+16)
ds=b
dt=bj
bk=ha
bl=dr
ch:bm=bk+1
hb= *_i32(a,uint32(bd)+uint32(_consts[17]))
if uint32(bm)<uint32(hb){dx=dt
dy=bm
dz=bk
dA=bl
dB=60
goto ci
}
du=ds
bn=bm
dv=bl
cg:hc=Fn13743(m,bc,bn,0)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
dw= *_i32(a,uint32(A)+uint32(_consts[17]))
he= *_i32(a,uint32(dw)+16)
hf=int32(*_u8(a,uint32(du)))
dx=dw
dy=bn
dz=he
dA=dv
dB=hf
ci: *_u8(a,uint32(dx+dz)+20)=uint8(dB)
*_i32(a,uint32(o)+uint32(_consts[17]))=1
hg= *_i32(a,uint32(A)+uint32(_consts[17]))
*_i32(a,uint32(hg)+16)=dy
b=dA
r=3
goto f
aq: *_i32(a,uint32(o)+uint32(_consts[17]))=0
d9=b
goto z
ap:if f-ba<2{e=g
goto b
}
au=int32(*_u8(a,uint32(g)))
g2=int32(*_u8(a,uint32(au)+uint32(_consts[19])))
if g2&32==0{goto bH
}
dh=g+1
if uint32(f)<=uint32(dh){e=g
goto b
}
goto bE
b8:e=b
goto b
b9:bc=28001280
goto ca
cb:bd=836
goto cc
cd:A=832
goto ce
cf:s=b
cj:if uint32(f)<=uint32(s+1){goto ck
}
W=0
cl:be=s+W
g4=int32(*_u8(a,uint32(be+1)))
if g4==60{goto cm
}
dj=1
dk=W+dj
if uint32(s+dk+dj)<uint32(f){W=dk
goto cl
}
e=s
goto b
cn:ds=be+1
dt=dq
bk=bi
bl=be+2
goto ch
ck:e=s
goto b
cm:av=W+1
bf= *_i32(a,uint32(A)+uint32(_consts[17]))
if bf!=0{goto co
}
bh=av
cp:g6=Fn13743(m,bc,bh,0)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
dm= *_i32(a,uint32(A)+uint32(_consts[17]))
g8= *_i32(a,uint32(dm)+16)
bi=bh
dn=dm
do=g8
cq:dp=s+av
if av!=0{goto cr
}
cs:dq= *_i32(a,uint32(A)+uint32(_consts[17]))
*_i32(a,uint32(dq)+16)=bi
g9=int32(*_u8(a,uint32(dp)))
if g9!=60{s=dp
goto cj
}
goto cn
co:dl= *_i32(a,uint32(bf)+16)
bg=dl+W+1
g5= *_i32(a,uint32(bd)+uint32(_consts[17]))
if uint32(bg)<uint32(g5){bi=bg
dn=bf
do=dl
goto cq
}
bh=bg
goto cp
cr:base.MemoryCopy(m,dn+do+20,s,av)
goto cs
bY:e=b
goto b
ct:B=bo
cu:ho=int32(*_u8(a,uint32(B)))
hp=int32(*_i8(a,uint32(ho)+uint32(_consts[21])))
if 0<=hp{goto cv
}
dO=B+1
if uint32(dO)<uint32(f){B=dO
goto cu
}
e=b
goto b
bZ:if uint32(bo)<uint32(f){goto ct
}
e=b
goto b
b0:dF=28001280
goto b1
b2:aw=832
goto b3
b4:dG= *_i32(a,uint32(bp)+16)
dH=1
bq=dG+dH
if l5&dH!=0{goto cw
}
dI=988
cx:hi= *_i32(a,uint32(dI)+uint32(_consts[17]))
if uint32(bq)<uint32(hi){dK=bq
dL=bp
dM=dG
dN=dD
goto b6
}
br=bq
goto b5
cw:dI=836
goto cx
cv:bs= *_i32(a,uint32(d))
if bs==0{goto cy
}
dP=0
*_i32(a,uint32(bs)+16)=dP
bt=B-b
hq= *_i32(a,uint32(d)+4)
if uint32(bt)<uint32(hq){dR=bs
X=bt
dS=dP
goto cz
}
bu=bt
cA:hr=Fn13743(m,d,bu,0)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
dQ= *_i32(a,uint32(d))
ht= *_i32(a,uint32(dQ)+16)
dR=dQ
X=bu
dS=ht
cz:if X!=0{goto cB
}
cC:bv= *_i32(a,uint32(d))
*_i32(a,uint32(bv)+16)=X
if X==0{goto cD
}
dT=bv
bw=0
cE:dU=dT+bw+20
bx=int32(*_u8(a,uint32(dU)))
if uint32(bx-65)<26{goto cF
}
dV=bx
cG: *_u8(a,uint32(dU))=uint8(dV)
dW=bw+1
by= *_i32(a,uint32(d))
dX= *_i32(a,uint32(by)+16)
if uint32(dW)<uint32(dX){dT=by
bw=dW
goto cE
}
dY=dX
dZ=by
cH:hu= *_i32(a,uint32(d)+88)
d0=Fn13251(m,hu,dZ+20,dY)
a=m.M
if d0==0{goto cI
}
hv= *_i32(a,uint32(d0))
*_i32(a,uint32(d)+60)=hv
bz= *_i32(a,uint32(d))
hw= *_i32(a,uint32(bz)+16)
if hw!=4{goto A
}
d2=8772937
d3=int32(*_u8(a,uint32(bz+20)))
if d3!=0{goto cJ
}
d6=d2
cK:ax=d6
ay=0
l:hz=Fn37838(m,ay)
a=m.M
hA=int32(*_u8(a,uint32(ax)))
hB=Fn37838(m,hA)
a=m.M
if hz-hB!=0{goto A
}
*_i32(a,uint32(d)+80)=1
cL: *_i32(a,uint32(d)+64)=2
cM:Fn9392(m,d,b,B)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
hD= *_i32(a,uint32(o)+uint32(_consts[17]))
if hD!=0{goto cN
}
d7=3
cO:az=B
d8=d7
goto b7
cy:bu=B-b
goto cA
cB:base.MemoryCopy(m,dR+dS+20,b,X)
goto cC
cD:dY=0
dZ=bv
goto cH
cF:dV=bx|32
goto cG
cI:d1=0
*_i32(a,uint32(d)+60)=d1
*_i32(a,uint32(d)+64)=d1
goto cM
A: *_i32(a,uint32(d)+80)=0
goto cL
cJ:bA=bz+21
G=d2
bB=3
H=d3
cP:bC=int32(*_u8(a,uint32(G)))
if bC==0{ax=G
ay=H
goto l
}
if bB==0{ax=G
ay=H
goto l
}
if H!=bC{goto cQ
}
cR:bD=1
d4=G+bD
d5=int32(*_u8(a,uint32(bA)))
if d5!=0{bA=bA+bD
G=d4
bB=bB-bD
H=d5
goto cP
}
d6=d4
goto cK
cQ:hx=Fn37838(m,H)
a=m.M
hy=Fn37838(m,bC)
a=m.M
if hx!=hy{ax=G
ay=H
goto l
}
goto cR
cN:d7=5
goto cO
bK:e=b
goto b
bL:Y=28001280
goto bM
bN:bE=840
goto bO
bP:h=832
goto bQ
bR:Z=836
goto bS
B:l=en+1
aB=l-aa
bN= *_i32(a,uint32(h)+uint32(_consts[17]))
if bN!=0{goto cS
}
bP=aB
cT:hT=Fn13743(m,Y,bP,0)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
ep= *_i32(a,uint32(h)+uint32(_consts[17]))
hV= *_i32(a,uint32(ep)+16)
eq=bP
er=ep
es=hV
cU:if aB!=0{goto cV
}
cW:hW= *_i32(a,uint32(h)+uint32(_consts[17]))
*_i32(a,uint32(hW)+16)=eq
hX= *_i32(a,uint32(bE)+uint32(_consts[17]))
hY= *_i32(a,uint32(hX)+16)
if hY==0{j=l
k=c
goto c
}
bQ= *_i32(a,uint32(cZ)+uint32(_consts[17]))
hZ= *_i32(a,uint32(bQ)+16)
if hZ!=4{j=l
k=c
goto c
}
et=8772937
eu=int32(*_u8(a,uint32(bQ+20)))
if eu!=0{goto cX
}
ex=et
cY:aC=ex
aD=0
m:h2=Fn37838(m,aD)
a=m.M
h3=int32(*_u8(a,uint32(aC)))
h4=Fn37838(m,h3)
a=m.M
if h2-h4!=0{j=l
k=c
goto c
}
ey=l5&1
if ey!=0{goto cZ
}
ez=28001472
c0:bV= *_i32(a,uint32(ez))
if bV==0{goto i
}
eA= *_i32(a,uint32(bV)+16)
if eA==0{goto i
}
if ey!=0{goto c1
}
eB=28001468
c2:eC= *_i32(a,uint32(eB))
u=Fn9402(m,bV+20,eA)
a=m.M
h5=m.ExcPending
if h5!=0{goto a
}
if u==0{j=l
k=c
goto c
}
if eC!=0{goto c3
}
bW=28001496
c4:aE= *_i32(a,uint32(u))
if aE==0{goto n
}
eD= *_i32(a,uint32(aE)+16)
if eD==4{goto c5
}
eL=aE
eM=eD
c6:if eM==5{goto c7
}
c8:Fn9400(m,u)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
j=l
k=c
goto c
C:aA=bJ-aa
bK= *_i32(a,uint32(h)+uint32(_consts[17]))
if bK!=0{goto c9
}
bM=aA
da:hO=Fn13743(m,Y,bM,0)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
ej= *_i32(a,uint32(h)+uint32(_consts[17]))
hQ= *_i32(a,uint32(ej)+16)
ek=bM
el=ej
em=hQ
db:if aA!=0{goto dc
}
dd:hR= *_i32(a,uint32(h)+uint32(_consts[17]))
*_i32(a,uint32(hR)+16)=ek
j=bJ
k=c
goto c
de:eh=c+1
hM=int32(*_u8(a,uint32(c)+1))
if hM==62{en=eh
goto B
}
bJ=eh
goto C
df:e=t+c+1
goto b
dg:t=0
dh:ea=t+ab
hF=int32(*_u8(a,uint32(ea)))
hG=int32(*_i8(a,uint32(hF)+uint32(_consts[20])))
if hG<0{goto di
}
bF=ab-aa+t
bG= *_i32(a,uint32(h)+uint32(_consts[17]))
if bG!=0{goto dj
}
bI=bF
dk:hI=Fn13743(m,Y,bI,0)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
ed= *_i32(a,uint32(h)+uint32(_consts[17]))
hK= *_i32(a,uint32(ed)+16)
ee=hK
ef=bI
eg=ed
dl:if bF!=0{goto dm
}
dn:hL= *_i32(a,uint32(h)+uint32(_consts[17]))
*_i32(a,uint32(hL)+16)=ef
if 1<ap+a3+19-c-t{c=ea
aa=t+ab
goto bT
}
goto df
bU:ab=c+1
if uint32(f)<=uint32(ab){e=c
goto b
}
goto dg
k:bJ=c+1
goto C
bV:switch I-47{case 0:goto de
default:goto k
case 15:en=c
goto B
}
bW:if uint32(I)<=64{goto k
}
goto bX
di:eb=t+1
if uint32(ab+eb)<uint32(f){t=eb
goto dh
}
e=c
goto b
dj:ec= *_i32(a,uint32(bG)+16)
bH=c-aa+ec+t+1
hH= *_i32(a,uint32(Z)+uint32(_consts[17]))
if uint32(bH)<uint32(hH){ee=ec
ef=bH
eg=bG
goto dl
}
bI=bH
goto dk
dm:base.MemoryCopy(m,ee+eg+20,c,bF)
goto dn
c9:ei= *_i32(a,uint32(bK)+16)
bL=ei+aA
hN= *_i32(a,uint32(Z)+uint32(_consts[17]))
if uint32(bL)<uint32(hN){ek=bL
el=bK
em=ei
goto db
}
bM=bL
goto da
dc:base.MemoryCopy(m,el+em+20,c,aA)
goto dd
cS:eo= *_i32(a,uint32(bN)+16)
bO=eo+aB
hS= *_i32(a,uint32(Z)+uint32(_consts[17]))
if uint32(bO)<uint32(hS){eq=bO
er=bN
es=eo
goto cU
}
bP=bO
goto cT
cV:base.MemoryCopy(m,er+es+20,c,aB)
goto cW
cX:bR=bQ+21
J=et
bS=3
K=eu
do:bT=int32(*_u8(a,uint32(J)))
if bT==0{aC=J
aD=K
goto m
}
if bS==0{aC=J
aD=K
goto m
}
if K!=bT{goto dp
}
dq:bU=1
ev=J+bU
ew=int32(*_u8(a,uint32(bR)))
if ew!=0{bR=bR+bU
J=ev
bS=bS-bU
K=ew
goto do
}
ex=ev
goto cY
dp:h0=Fn37838(m,K)
a=m.M
h1=Fn37838(m,bT)
a=m.M
if h0!=h1{aC=J
aD=K
goto m
}
goto dq
i:ci= *_i32(a,uint32(bE)+uint32(_consts[17]))
if ci==0{j=l
k=c
goto c
}
ah= *_i32(a,uint32(ci)+16)
if ah==0{j=l
k=c
goto c
}
cj= *_i32(a,uint32(h)+uint32(_consts[17]))
if cj!=0{goto dr
}
cl=ah
ds:iB=Fn13743(m,Y,cl,0)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
ff= *_i32(a,uint32(h)+uint32(_consts[17]))
iD= *_i32(a,uint32(ff)+16)
fg=cl
fh=ff
fi=iD
dt:if ah!=0{goto du
}
dv:iE= *_i32(a,uint32(h)+uint32(_consts[17]))
*_i32(a,uint32(iE)+16)=fg
j=l
k=c
goto c
cZ:ez=28001320
goto c0
c1:eB=28001316
goto c2
c3:bW=28001344
goto c4
n:eT= *_i32(a,uint32(u)+12)
if eT==0{goto D
}
if eC!=0{goto dw
}
eU=1072
dx:ic= *_i32(a,uint32(eU)+uint32(_consts[17]))
if ic!=0{goto h
}
id=28089216
ie= *(*int32)(unsafe.Add(a,_consts[22]))
C= *_i32(a,uint32(ie)+292)
gA= *_i64(a,uint32(C)+8)
if gA==0{goto dy
}
cQ=gA
dz:b5= *(*int32)(unsafe.Add(a,_consts[23]))
ig= *(*int32)(unsafe.Add(a,_consts[24]))
eV= *_i32(a,uint32(b5+(ig|base.I32_wrap_i64(cQ))<<2))
if eV== -1{goto dA
}
b6=eV+b5
eW= *_i32(a,uint32(b6)+24)
if eW==C{b8=b6
goto E
}
aF=b6
aG=eW
dB:jJ= *_i64(a,uint32(aF)+16)
if jJ!=cQ{goto o
}
if aG==0{goto o
}
eX= *_i32(a,uint32(aG)+16)
ih= *_i32(a,uint32(C)+16)
if eX!=ih{goto o
}
ii=Fn37983(m,aG+20,C+20,eX)
a=m.M
if ii==0{b8=aF
goto E
}
o:eY= *_i32(a,uint32(aF)+12)
if eY== -1{goto dC
}
b7=eY+b5
eZ= *_i32(a,uint32(b7)+24)
if eZ!=C{aF=b7
aG=eZ
goto dB
}
b8=b7
E:ac=b8
F:if ac==0{goto h
}
ij=int32(*_u8(a,uint32(ac)+8))
if ij!=7{goto h
}
ik= *_i32(a,uint32(ac))
b9=Fn13251(m,ik,9182162,9)
a=m.M
if b9==0{goto h
}
il=int32(*_u8(a,uint32(b9)+8))
if il!=6{goto h
}
e0=eT+20
e1= *_i32(a,uint32(b9))
ad= *_i32(a,uint32(e1)+16)
v=Fn11462(m,(ad+28)&-8)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
*_i32(a,uint32(v)+16)=ad
*_i64(a,uint32(v)+8)=0
*_i64(a,uint32(v))=94489280513
ae=v+20
if ad!=0{goto dD
}
dE:e2=0
*_u8(a,uint32(ae+ad))=uint8(e2)
e3=58
e4=Fn37989(m,ae,e3)
a=m.M
in=int32(*_u8(a,uint32(e4)))
if in==e3{goto dF
}
aH=e2
dG:if aH!=0{goto dH
}
dI:ca=0
e5=int32(*_u8(a,uint32(ae)))
if e5==ca{aI=e0
aJ=ca
goto p
}
cb=v+21
af=e0
ag=e5
dJ:cc=int32(*_u8(a,uint32(af)))
if cc==0{goto dK
}
if ag==cc{goto G
}
ip=Fn37838(m,ag)
a=m.M
iq=Fn37838(m,cc)
a=m.M
if ip==iq{goto G
}
aI=af
aJ=ag
p:ir=Fn37838(m,aJ)
a=m.M
is=int32(*_u8(a,uint32(aI)))
it=Fn37838(m,is)
a=m.M
*_i32(a,uint32(v))=0
Fn11415(m,v)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
if ir-it==0{goto D
}
h:D= *_i32(a,uint32(u)+12)
gB= *_i64(a,uint32(D)+8)
if gB==0{goto dL
}
cR=gB
dM:cd= *_i32(a,uint32(bW)+16)
iv= *_i32(a,uint32(bW)+12)
e9= *_i32(a,uint32(cd+(iv|base.I32_wrap_i64(cR))<<2))
if e9== -1{goto dN
}
ce=e9+cd
fa= *_i32(a,uint32(ce)+24)
if fa==D{cg=ce
goto H
}
aK=ce
aL=fa
dO:jM= *_i64(a,uint32(aK)+16)
if jM!=cR{goto q
}
if aL==0{goto q
}
fb= *_i32(a,uint32(aL)+16)
iw= *_i32(a,uint32(D)+16)
if fb!=iw{goto q
}
ix=Fn37983(m,aL+20,D+20,fb)
a=m.M
if ix==0{cg=aK
goto H
}
q:fc= *_i32(a,uint32(aK)+12)
if fc== -1{goto dP
}
cf=fc+cd
fd= *_i32(a,uint32(cf)+24)
if fd!=D{aK=cf
aL=fd
goto dO
}
cg=cf
H:ch=cg
I:Fn9400(m,u)
a=m.M
iy=m.ExcPending
if iy!=0{goto a
}
if ch==0{j=l
k=c
goto c
}
goto i
c5:eE=aE+20
eF=8688729
if eE==eF{goto dQ
}
bX=eE
bY=eF
eG=4
dR:h6=int32(*_u8(a,uint32(bX)))
eH=int32(*_u8(a,uint32(h6)+uint32(_consts[25])))
h7=int32(*_u8(a,uint32(bY)))
eI=int32(*_u8(a,uint32(h7)+uint32(_consts[25])))
if eH==eI{goto dS
}
b0=eH-eI
J:if b0==0{goto n
}
eK= *_i32(a,uint32(u))
h8= *_i32(a,uint32(eK)+16)
eL=eK
eM=h8
goto c6
dQ:b0=0
goto J
dT:b0=0
goto J
dS:bZ=1
eJ=eG-bZ
if eJ!=0{bX=bX+bZ
bY=bY+bZ
eG=eJ
goto dR
}
goto dT
c7:eN=eL+20
eO=8559508
if eN==eO{goto dU
}
b1=eN
b2=eO
eP=5
dV:h9=int32(*_u8(a,uint32(b1)))
eQ=int32(*_u8(a,uint32(h9)+uint32(_consts[25])))
ia=int32(*_u8(a,uint32(b2)))
eR=int32(*_u8(a,uint32(ia)+uint32(_consts[25])))
if eQ==eR{goto dW
}
b4=eQ-eR
K:if b4==0{goto n
}
goto c8
dU:b4=0
goto K
dX:b4=0
goto K
dW:b3=1
eS=eP-b3
if eS!=0{b1=b1+b3
b2=b2+b3
eP=eS
goto dV
}
goto dX
D:Fn9400(m,u)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
goto i
dw:eU=920
goto dx
dy:jH=Fn13772(m,C)
a=m.M
jI= *_i64(a,uint32(C)+8)
cQ=jI
goto dz
dA:ac=0
goto F
dC:ac=0
goto F
dD:base.MemoryCopy(m,ae,e1+20,ad)
goto dE
dF:aH=e4
goto dG
dH:io=0
*_u8(a,uint32(aH))=uint8(io)
*_i32(a,uint32(v)+16)=aH-ae
goto dI
dY:aI=e7
aJ=ca
goto p
dK:aI=af
aJ=ag
goto p
G:e6=1
e7=af+e6
e8=int32(*_u8(a,uint32(cb)))
if e8!=0{cb=cb+e6
af=e7
ag=e8
goto dJ
}
goto dY
dL:jK=Fn13772(m,D)
a=m.M
jL= *_i64(a,uint32(D)+8)
cR=jL
goto dM
dN:ch=0
goto I
dP:ch=0
goto I
dr:fe= *_i32(a,uint32(cj)+16)
ck=fe+ah
iA= *_i32(a,uint32(Z)+uint32(_consts[17]))
if uint32(ck)<uint32(iA){fg=ck
fh=cj
fi=fe
goto dt
}
cl=ck
goto ds
du:base.MemoryCopy(m,fh+fi+20,ci+20,ah)
goto dv
av:e=b
goto b
j:fo=aN+1
if uint32(f)<=uint32(fo){goto dZ
}
aO=fo
ai=aN+1
d0:iF=int32(*_u8(a,uint32(aO)))
if iF!=32{goto d1
}
fp=1
fq=aO+fp
if uint32(fq)<uint32(f){aO=fq
ai=ai+fp
goto d0
}
e=b
goto b
aw:aN=b+1
goto j
ax:e=b
goto b
az:if fm!=61{w=b
goto d
}
aN=aM
goto j
dZ:e=b
goto b
d1:cm=l5&1
if cm!=0{goto d2
}
fr=28001432
d3:cn=ai-b
if cm!=0{goto d4
}
aP=984
d5:co= *_i32(a,uint32(aP)+uint32(_consts[17]))
if co!=0{goto d6
}
cq=cn
d7:iH=Fn13743(m,fr,cq,0)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
fu= *_i32(a,uint32(aP)+uint32(_consts[17]))
iJ= *_i32(a,uint32(fu)+16)
fv=cq
fw=fu
fx=iJ
d8:if cn!=0{goto d9
}
ea: *_i32(a,uint32(o)+uint32(_consts[17]))=5
iK= *_i32(a,uint32(aP)+uint32(_consts[17]))
*_i32(a,uint32(iK)+16)=fv
goto bm
d2:fr=28001280
goto d3
d4:aP=832
goto d5
d6:fs= *_i32(a,uint32(co)+16)
cp=fs-b+ai
if cm!=0{goto eb
}
ft=988
ec:iG= *_i32(a,uint32(ft)+uint32(_consts[17]))
if uint32(cp)<uint32(iG){fv=cp
fw=co
fx=fs
goto d8
}
cq=cp
goto d7
eb:ft=836
goto ec
d9:base.MemoryCopy(m,fw+fx+20,b,cn)
goto ea
bI:if uint32(au)<35{goto bD
}
if uint32(au)<40{goto bC
}
goto bJ
bG:fy=aj+1
if uint32(fy)<uint32(f){aj=fy
goto bF
}
e=g
goto b
ed:if 34<uint32(cr&255){O=fz
goto g
}
Fn9393(m,d,g,L,1,34)
a=m.M
iP=m.ExcPending
if iP!=0{goto a
}
w=L
goto d
y:goto ed
ee:if uint32(cs&255)<=39{goto bo
}
O=fB
goto g
x:goto ee
bp:fF=28001280
goto bq
br:aR=832
goto bs
bt:fG= *_i32(a,uint32(cu)+16)
cv=fG+aQ
if ct!=0{goto ef
}
fH=988
eg:iR= *_i32(a,uint32(fH)+uint32(_consts[17]))
if uint32(cv)<uint32(iR){fJ=cv
fK=cu
fL=fG
goto bv
}
cw=cv
goto bu
ef:fH=836
goto eg
bw:base.MemoryCopy(m,fK+fL+20,g,aQ)
goto bx
bj:e=b
goto b
w:fN=1
fO=l5&fN
if fO!=0{goto eh
}
fP=28001432
ei:if fO!=0{goto ej
}
aT=984
ek:cx= *_i32(a,uint32(aT)+uint32(_consts[17]))
if cx!=0{goto el
}
cz=fN
em:iY=Fn13743(m,fP,cz,0)
a=m.M
iZ=m.ExcPending
if iZ!=0{goto a
}
fT= *_i32(a,uint32(aT)+uint32(_consts[17]))
i0= *_i32(a,uint32(fT)+16)
i1=int32(*_u8(a,uint32(b)))
fU=i1
fV=cz
fW=fT
fX=i0
en: *_u8(a,uint32(fW+fX)+20)=uint8(fU)
i2= *_i32(a,uint32(aT)+uint32(_consts[17]))
*_i32(a,uint32(i2)+16)=fV
w=b+1
goto d
bk:if 25<uint32((aS-97)&255){goto w
}
goto bl
eh:fP=28001280
goto ei
ej:aT=832
goto ek
el:fQ= *_i32(a,uint32(cx)+16)
fR=1
cy=fQ+fR
if l5&fR!=0{goto eo
}
fS=988
ep:iX= *_i32(a,uint32(fS)+uint32(_consts[17]))
if uint32(cy)<uint32(iX){fU=aS
fV=cy
fW=cx
fX=fQ
goto en
}
cz=cy
goto em
eo:fS=836
goto ep
bi:Fn9392(m,d,b,E)
a=m.M
i5=m.ExcPending
if i5!=0{goto a
}
cA= *_i32(a,uint32(d)+8)
if cA==0{goto eq
}
f0=0
*_i32(a,uint32(cA)+16)=f0
cB=E-b
i6= *_i32(a,uint32(d)+12)
if uint32(cB)<uint32(i6){f3=cA
P=cB
f4=f0
goto er
}
cC=cB
es:f1=d+8
i7=Fn13743(m,f1,cC,0)
a=m.M
i8=m.ExcPending
if i8!=0{goto a
}
f2= *_i32(a,uint32(f1))
i9= *_i32(a,uint32(f2)+16)
f3=f2
P=cC
f4=i9
er:if P!=0{goto et
}
eu:cD= *_i32(a,uint32(d)+8)
*_i32(a,uint32(cD)+16)=P
f5=1
ja= *_i32(a,uint32(d)+80)
if ja==f5{goto ev
}
ew:gc=0
ex: *_i32(a,uint32(d)+84)=gc
*_i32(a,uint32(o)+uint32(_consts[17]))=4
b=E
r=6
goto f
eq:cC=E-b
goto es
et:base.MemoryCopy(m,f3+f4+20,b,P)
goto eu
ev:f6=8725641
if P==0{goto ey
}
f7=int32(*_u8(a,uint32(cD+20)))
if f7!=0{goto ez
}
ga=f6
eA:aU=ga
aV=0
r:jd=Fn37838(m,aV)
a=m.M
je=int32(*_u8(a,uint32(aU)))
jf=Fn37838(m,je)
a=m.M
gb=jd-jf
eB:if gb==0{gc=f5
goto ex
}
goto ew
ey:gb=0
goto eB
ez:cE=cD+21
Q=f6
cF=P-1
R=f7
eC:cG=int32(*_u8(a,uint32(Q)))
if cG==0{aU=Q
aV=R
goto r
}
if cF==0{aU=Q
aV=R
goto r
}
if R!=cG{goto eD
}
eE:cH=1
f8=Q+cH
f9=int32(*_u8(a,uint32(cE)))
if f9!=0{cE=cE+cH
Q=f8
cF=cF-cH
R=f9
goto eC
}
ga=f8
goto eA
eD:jb=Fn37838(m,R)
a=m.M
jc=Fn37838(m,cG)
a=m.M
if jb!=jc{aU=Q
aV=R
goto r
}
goto eE
aA:ak=f-e
goto aB
aC:if ak!=0{goto eF
}
eG:jg= *_i32(a,uint32(n)+uint32(_consts[17]))
ge=jg
goto aD
eF:base.MemoryCopy(m,gd+20,e,ak)
goto eG
aE:cI=28001280
goto aF
aG:p=832
goto aH
aI:jh= *_i32(a,uint32(cJ)+16)
aW=jh
gh=cJ
goto aJ
aK:gi= *_i32(a,uint32(n)+uint32(_consts[17]))
aY= *_i32(a,uint32(gi)+16)
if aX!=0{goto eH
}
cM=aY
eI:jm=Fn13743(m,cI,cM,0)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
gl= *_i32(a,uint32(p)+uint32(_consts[17]))
jo= *_i32(a,uint32(gl)+16)
gm=gl
gn=jo
gp=cM
eJ:if aY!=0{goto eK
}
eL:jp= *_i32(a,uint32(p)+uint32(_consts[17]))
*_i32(a,uint32(jp)+16)=gp
al= *_i32(a,uint32(n)+uint32(_consts[17]))
jq= *_i32(a,uint32(al)+16)
jr=int32(*_u8(a,uint32(al)+4))
if jr&64!=0{goto L
}
js= *_i32(a,uint32(al))
gr=js-1
*_i32(a,uint32(al))=gr
if gr!=0{goto L
}
Fn11415(m,al)
a=m.M
jt=m.ExcPending
if jt!=0{goto a
}
L: *_i32(a,uint32(n)+uint32(_consts[17]))=0
aZ=l5&1
if aZ!=0{goto eM
}
gs=28001428
eN: *_i32(a,uint32(gs))=0
if aZ!=0{goto eO
}
cN=968
eP:am= *_i32(a,uint32(cN)+uint32(_consts[17]))
if am!=0{goto eQ
}
eR:if aZ!=0{goto eS
}
gu=28001420
eT: *_i32(a,uint32(gu))=0
if aZ!=0{goto eU
}
cO=1024
eV:an= *_i32(a,uint32(cO)+uint32(_consts[17]))
if an!=0{goto eW
}
eX:if l5&1!=0{goto eY
}
gw=28001476
eZ: *_i32(a,uint32(gw))=0
jA= *_i32(a,uint32(p)+uint32(_consts[17]))
gx=aW+jq
cP=jA
goto aL
eH:gj= *_i32(a,uint32(aX)+16)
cL=gj+aY
if l5&1!=0{goto e0
}
gk=988
e1:jl= *_i32(a,uint32(gk)+uint32(_consts[17]))
if uint32(cL)<uint32(jl){gm=aX
gn=gj
gp=cL
goto eJ
}
cM=cL
goto eI
e0:gk=836
goto e1
eK:gq=20
base.MemoryCopy(m,gm+gn+gq,gi+gq,aY)
goto eL
eM:gs=28001276
goto eN
eO:cN=816
goto eP
eQ:ju=int32(*_u8(a,uint32(am)+4))
if ju&64!=0{goto M
}
jv= *_i32(a,uint32(am))
gt=jv-1
*_i32(a,uint32(am))=gt
if gt!=0{goto M
}
Fn11415(m,am)
a=m.M
jw=m.ExcPending
if jw!=0{goto a
}
M: *_i32(a,uint32(cN)+uint32(_consts[17]))=0
goto eR
eS:gu=28001268
goto eT
eU:cO=872
goto eV
eW:jx=int32(*_u8(a,uint32(an)+4))
if jx&64!=0{goto N
}
jy= *_i32(a,uint32(an))
gv=jy-1
*_i32(a,uint32(an))=gv
if gv!=0{goto N
}
Fn11415(m,an)
a=m.M
jz=m.ExcPending
if jz!=0{goto a
}
N: *_i32(a,uint32(cO)+uint32(_consts[17]))=0
goto eX
eY:gw=28001324
goto eZ
aM:jE=int32(*_u8(a,uint32(ao)+4))
if jE&64!=0{goto O
}
jF= *_i32(a,uint32(ao))
gy=jF-1
*_i32(a,uint32(ao))=gy
if gy!=0{goto O
}
Fn11415(m,ao)
a=m.M
jG=m.ExcPending
if jG!=0{goto a
}
O: *_i32(a,uint32(p)+uint32(_consts[17]))=0
goto aN
aO:gz=28001284
goto aP
}
func Fn14388(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ct,fB,ad,ak,ae,aC,bc,aD,al,fC,bd,cu,be,fD,fE,af int32
var fF,fG,fH,fI,fJ,fK,fL,fM,ag,aE,bf,bg,cv,fN,fO,fP int32
var cw,cx,cy,fQ,cz,fR,X,cA,cB,h,i,j,bh,bi,l,bj int32
var fS,bk,fT,ap,bl,cC,cD,aq,cE,fU,bm,bn,bo,aF,cF,aG int32
var bp,bq,aH,cG,ar,fV,fW,fX,aI,cH,cI,aJ,cJ,aK,fY,cK int32
var fZ,cL,br,b,bs,e,aL,cM,f0,f1,cN,f2,f3,as,cO,cP int32
var cQ,cR,aM,bt,bu,aN,cS,at,f4,f5,aO,cT,cU,aP,cV,aQ int32
var f6,cW,f7,cX,bv,aR,bw,bx,aS,cY,au,f8,f9,aT,cZ,c0 int32
var aU,c1,aV,ga,c2,gb,c3,by,c4,c5,aW,av,aX,n,gc,c6 int32
var gd,c7,ge,c8,aY,aZ,a0,gf,gg,gh,gi,gj,gk,gl,gm,c9 int32
var da,gn,db,dc,gp,gq,dd,a1,gr,de,gs,df,dg,gt,dh,di int32
var gu,dj,gv,dk,dl,Y,gw,p,bz,T,v,d,w,J,x,U int32
var V,K,y,q,z,r,s,A,W,B,dm,bA,dn,do,dp,dq int32
var dr,ds,dt,du,am,bB,dv,dw,gx,dx,dy,dz,dA,dB,dC,L int32
var an,N,C,dD,gy,gz,gA,gB,gC,gD,ah,a2,dE,dF,gE,gF int32
var dG,gG,bC,bD,dH,a3,dI,dJ,dK,dL,dM,dN,bE,bF,bG,dO int32
var dP,dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,gH,gI,gJ,d0,a4 int32
var d1,Z,aa,bH,O,P,t,u,D,E,F,G,H,I,Q,c int32
var f,R,bI,bJ,d2,gK,d3,gL,d4,bK,d5,d6,d7,bL,d8,aw int32
var bM,d9,gM,gN,gO,ea,eb,ec,gP,ed,gQ,ee,a5,gR,ef,gS int32
var eg,eh,gT,bN,gU,ei,ej,ab,gV,gW,ek,a6,gX,el,gY,em int32
var en,gZ,g0,bO,g1,eo,ep,ao,g2,k,ac,g3,g4,eq,er,es int32
var bP,et,eu,ev,ew,ex,ey,g5,g6,ez,g7,g8,g9,bQ,bR,ha int32
var eA,hb,eB,hc,hd,he,eC,hf,eD,hg,bS,eE,bT,eF,bU,hh int32
var hi,ax,hj,hk,eG,hl,hm,bV,hn,bW,eH,bX,ho,hp,hq,hr int32
var hs,ht,eI,hu,hv,hw,hx,hy,hz,hA,eJ,hB,bY,eK,eL,eM int32
var eN,hC,hD,hE,hF,hG,hH,hI,hJ,hK,bZ,hL,hM,eO,hN,eP int32
var hO,b0,eQ,b1,eR,b2,hP,hQ,ay,hR,hS,eS,hT,hU,b3,hV int32
var b4,b5,hW,hX,hY,hZ,h0,h1,h2,eT,h3,h4,eU,h5,eV,h6 int32
var b6,eW,b7,eX,b8,h7,h8,az,h9,ia,eY,ib,ic,b9,id,ca int32
var cb,ie,ig,ih,ii,ij,ik,il,im,in,io,cc,ip,iq,eZ,ir int32
var e0,is,cd,e1,ce,e2,cf,it,iu,aA,iv,iw,e3,ix,iy,cg int32
var iz,ch,ci,iA,iB,iC,iD,e4,iE,iF,e5,iG,e6,iH,cj,e7 int32
var ck,e8,cl,iI,iJ,aB,iK,iL,e9,iM,iN,cm,iO,cn,co,iP int32
var iQ,iR,iS,o,fa,g,iT,fb,cp,iU,a7,fc,fd,fe,iV,iW int32
var cq,ff,fg,fh,fi,fj,fk,fl,a8,fm,fn,S,iX,fo,cr,iY int32
var a9,fp,fq,fr,iZ,i0,cs,fs,ft,fu,fv,fw,fx,fy,ba int32
var i1,i2,i3,i4,i5,i6,i7,bb,fz,fA,ai,aj int64
_,_,_,_,_,_,_,_,_,_,_=gd,ge,gq,gr,gx,gK,gL,gQ,gR,gW,gX
ct= *_i32(a,uint32(l0)+112)
fB= *_i32(a,uint32(l0)+104)
if ct==fB{goto au
}
X=ct
av: *_i32(a,uint32(l0)+112)=X+56
i1= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(X)+48)=i1
i2= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(X)+40)=i2
i3= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(X)+32)=i3
i4= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(X)+24)=i4
i5= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(X)+16)=i5
i6= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(X)+8)=i6
i7= *_i64(a,uint32(l1))
*_i64(a,uint32(X))=i7
cA= *_i32(a,uint32(l0)+108)
cB= *_i32(a,uint32(l0)+112)
if cA==cB{goto C
}
h=l0+84
i=l0+88
j=l0+92
bh=l0+224
bi=l0+196
l=cA
bj=cB
aw:fS= *_i32(a,uint32(l))
switch fS-3{case 0:bk=1
goto D
default:case 4:goto ax
case 6:goto ay
}
J:bb=0
*_i64(a,uint32(bi))=bb
*_i64(a,uint32(bi)+8)=bb
*_i64(a,uint32(bi)+16)=bb
*_i64(a,uint32(l0)+184)=bb
fU= *_i32(a,uint32(l))
switch fU-5{case 0:goto az
case 1:goto aA
case 2:goto aB
default:case 4:goto aC
}
d:k= *_i32(a,uint32(l0)+108)
ac=0
g3= *_i32(a,uint32(l0)+96)
switch g3{case 0:goto aD
case 1:goto aE
case 2:goto aF
case 3:goto aG
case 4:goto aH
case 5:goto aI
case 6:goto aJ
case 7:goto aK
case 8:goto aL
case 9:goto aM
case 10:goto aN
case 11:goto aO
case 12:goto aP
case 13:goto aQ
case 14:goto aR
case 15:goto aS
case 16:goto aT
case 17:goto aU
default:S=ac
}
e:return S
aV: *_i32(a,uint32(l0))=1
iX= *_i32(a,uint32(l1))
switch iX-3{case 0:goto aW
default:case 2:goto aX
case 3:goto aY
case 4:goto aZ
case 6:goto a0
}
k:aj=0
*_i64(a,uint32(l1)+48)=aj
*_i64(a,uint32(l1)+40)=aj
*_i64(a,uint32(l1)+32)=aj
*_i64(a,uint32(l1)+24)=aj
*_i64(a,uint32(l1)+16)=aj
*_i64(a,uint32(l1)+8)=aj
*_i64(a,uint32(l1))=aj
return 0
au:ad=l0+100
ak=l0+108
ae=l0+112
aC=l0+104
bc= *_i32(a,uint32(aC))
aD= *_i32(a,uint32(ae))
al= *_i32(a,uint32(ad))
fC= *_i32(a,uint32(ak))
if al!=fC{ag=bc
aE=al
bf=aD
goto K
}
if bc!=aD{ag=bc
aE=al
bf=aD
goto K
}
bd=1
cu=(aD-al)<<(uint(bd)%32)
if uint32(cu)<=uint32(bd){goto a1
}
be=cu
a2:if al!=0{goto a3
}
fE=Fn38022(m,be)
a=m.M
af=fE
a4:if af==0{goto a5
}
fF= *_i32(a,uint32(ak))
fG= *_i32(a,uint32(ad))
*_i32(a,uint32(ak))=af+(fF-fG)
fH= *_i32(a,uint32(ae))
fI= *_i32(a,uint32(ad))
*_i32(a,uint32(ae))=af+(fH-fI)
fJ= *_i32(a,uint32(aC))
fK= *_i32(a,uint32(ad))
*_i32(a,uint32(aC))=af+(fJ-fK)<<1
*_i32(a,uint32(ad))=af
fL= *_i32(a,uint32(aC))
fM= *_i32(a,uint32(ae))
ag=fL
aE=af
bf=fM
K:if ag==bf{goto a6
}
a7:cz=1
a8:if cz==0{goto aV
}
fR= *_i32(a,uint32(ae))
X=fR
goto av
a1:be=bd
goto a2
a3:fD=Fn38025(m,al,be)
a=m.M
af=fD
goto a4
a5:cz=0
goto a8
a6:bg= *_i32(a,uint32(ak))
if ag==bg{goto a9
}
cv=ag-bg
if cv!=0{goto ba
}
bb:fN= *_i32(a,uint32(ad))
fO= *_i32(a,uint32(ak))
fP= *_i32(a,uint32(ae))
cw=fO
cx=fN
cy=fP
bc: *_i32(a,uint32(ae))=cy-cw+cx
fQ= *_i32(a,uint32(ad))
*_i32(a,uint32(ak))=fQ
goto a7
a9:cw=ag
cx=aE
cy=ag
goto bc
ba:base.MemoryCopy(m,aE,bg,cv)
goto bb
C:S=1
goto e
D:fT=base.I32_div_s(bj-l,int32(56))
if bk<fT{goto J
}
ap=0
bl=l
bd:cC= *_i32(a,uint32(bl))
if 10<uint32(cC){aq=ap
goto E
}
cD=int32(1)<<(uint(cC)%32)
if cD&650==0{goto be
}
aq=ap+1
E:if aq==0{goto J
}
cE=bl+56
if bj!=cE{ap=aq
bl=cE
goto bd
}
goto C
ay:bk=3
goto D
ax:bk=2
goto D
be:if cD&1300==0{aq=ap
goto E
}
aq=ap-1
goto E
q:n=1
gc=int32(*_u8(a,uint32(aW+b)))
if gc==32{p=n
goto c
}
if aX==0{goto bf
}
a0=int32(*_u8(a,uint32(b)+1))
if 13<uint32(a0){goto L
}
if int32(1)<<(uint(a0)%32)&9728==0{goto L
}
p=n
c:bz=bs+b
T=0
v=p
d=b
w=av
J=aL
x=av
U=n
V=T
K=T
y=T
q=T
z=T
r=T
s=T
A=T
W=T
B=T
f:if d==b{goto bg
}
am=J&255
switch am-91{case 0,2,32,34:goto M
case 1,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,33:bB=x
goto N
default:}
switch am-44{case 0,19:goto M
default:bB=x
}
N:dv=1
if v!=0{goto bh
}
dw=w
bi:gx=base.B2i32(am==58)
if am==58{goto bj
}
dx=w
bk:dy=base.B2i32(am==35)&U
if dy!=0{goto bl
}
dz=dx
bm:dA=1
if dy!=0{goto bn
}
dB=bB
bo:if am==58{goto bp
}
dC=dB
bq:L=dz
an=J
N=dC
br:C=an&255
if C==10{goto bs
}
if uint32((an-32)&255)<95{ah=B
goto O
}
if C==194{goto bt
}
if uint32((an+61)&255)<42{goto i
}
switch C-237{case 0:goto bu
case 1:goto i
case 2:goto bv
default:}
l:ah=1
O:a2=1
dE=C-10
switch dE{case 0,3:a3=a2
goto P
case 1,2:goto Q
default:}
if C!=226{goto bw
}
gF=int32(*_u8(a,uint32(d)+1))
if gF!=128{goto bx
}
dG=3
gG=int32(*_u8(a,uint32(d)+2))
if gG&254==168{dN=dG
goto R
}
bC=dG
bD=0
S:dH=0
bH=bC
O=bD
P=dH
t=K
u=y
D=q
E=z
F=r
G=s
H=A
I=ah
Q=dH
T:c=bH+d
if bz!=c{goto by
}
fz=4294967297
*_i64(a,uint32(l0)+232)=fz
*_i64(a,uint32(l0)+224)=fz
*_i32(a,uint32(l0)+220)=t
if H!=0{goto F
}
if G!=0{goto F
}
if u!=0{goto F
}
if F==0{goto U
}
F: *_i64(a,uint32(l0)+224)=0
if u==0{goto U
}
*_i32(a,uint32(l0)+236)=0
U:if E!=0{goto bz
}
bA:if D|I!=0{goto bB
}
bC:if t!=0{goto bD
}
bE:if N!=0{goto bF
}
bG:if L==0{goto d
}
*_i32(a,uint32(l0)+228)=0
goto d
V:c5=0
aW=c4
av=c5
aX=c5
goto q
bH: *_i32(a,uint32(l0)+4)=8395410
*_i32(a,uint32(l0))=7
return 0
bI: *_i32(a,uint32(l0)+4)=8395410
*_i32(a,uint32(l0))=7
return 0
bJ: *_i32(a,uint32(l0)+4)=8395410
*_i32(a,uint32(l0))=7
return 0
bK: *_i32(a,uint32(l0)+4)=8395380
*_i32(a,uint32(l0))=7
return 0
aC:aR= *_i32(a,uint32(l)+4)
if aR!=0{goto bL
}
bM:au= *_i32(a,uint32(l)+8)
if au==0{goto d
}
f8= *_i32(a,uint32(l0)+64)
if f8==0{goto bN
}
bO:aT=Fn37997(m,au)
a=m.M
if aT==0{goto bP
}
cZ= *_i32(a,uint32(l0)+128)
c0= *_i32(a,uint32(l0)+136)
if cZ!=c0{goto bQ
}
bR: *_i32(a,uint32(l0)+208)=aT
*_i32(a,uint32(l0)+204)=au
by=1
W:if by!=0{goto d
}
return 0
aB:aM= *_i32(a,uint32(l)+4)
if aM!=0{goto bS
}
bT:at= *_i32(a,uint32(l)+8)
if at==0{goto d
}
f4= *_i32(a,uint32(l0)+64)
if f4==0{goto bU
}
bV:aO=Fn37997(m,at)
a=m.M
if aO==0{goto bW
}
cT= *_i32(a,uint32(l0)+128)
cU= *_i32(a,uint32(l0)+136)
if cT!=cU{goto bX
}
bY: *_i32(a,uint32(l0)+208)=aO
*_i32(a,uint32(l0)+204)=at
bv=1
X:if bv!=0{goto d
}
return 0
aA:aG= *_i32(a,uint32(l)+4)
if aG!=0{goto bZ
}
b0:ar= *_i32(a,uint32(l)+8)
if ar==0{goto r
}
fV= *_i32(a,uint32(l0)+64)
if fV==0{goto b1
}
b2:aI=Fn37997(m,ar)
a=m.M
if aI==0{goto b3
}
cH= *_i32(a,uint32(l0)+128)
cI= *_i32(a,uint32(l0)+136)
if cH!=cI{goto b4
}
b5: *_i32(a,uint32(l0)+208)=aI
*_i32(a,uint32(l0)+204)=ar
br=1
Y:if br!=0{goto r
}
return 0
az:bm= *_i32(a,uint32(l)+4)
bn=Fn37997(m,bm)
a=m.M
if bn==0{goto bK
}
bo=0
b6:aF=int32(*_u8(a,uint32(bo+bm)))
if uint32((aF-48)&255)<10{goto s
}
if uint32((aF&223-65)&255)<26{goto s
}
if aF==45{goto s
}
if aF==95{goto s
}
*_i32(a,uint32(l0)+4)=8408269
*_i32(a,uint32(l0))=7
return 0
b7: *_i32(a,uint32(l0)+192)=1
*_i32(a,uint32(l0)+188)=bn
*_i32(a,uint32(l0)+184)=bm
goto d
s:cF=bo+1
if bn!=cF{bo=cF
goto b6
}
goto b7
bZ:bp=Fn37997(m,aG)
a=m.M
if bp==0{goto bJ
}
bq=0
b8:aH=int32(*_u8(a,uint32(bq+aG)))
if uint32((aH-48)&255)<10{goto t
}
if uint32((aH&223-65)&255)<26{goto t
}
if aH==45{goto t
}
if aH==95{goto t
}
*_i32(a,uint32(l0)+4)=8408325
*_i32(a,uint32(l0))=7
return 0
b9: *_i32(a,uint32(l0)+192)=0
*_i32(a,uint32(l0)+188)=bp
*_i32(a,uint32(l0)+184)=aG
goto b0
t:cG=bq+1
if bp!=cG{bq=cG
goto b8
}
goto b9
r:b= *_i32(a,uint32(l)+12)
bs= *_i32(a,uint32(l)+16)
*_i32(a,uint32(l0)+216)=bs
*_i32(a,uint32(l0)+212)=b
if bs==0{goto ca
}
e=int32(*_u8(a,uint32(b)))
aL=base.I32_extend8_s(e)
switch e-45{case 0:goto cb
case 1:goto cc
default:}
if 0<=aL{goto cd
}
if e&224==192{goto ce
}
if e&240==224{goto cf
}
cQ=0
if e&248==240{goto cg
}
cR=cQ
ch:aW=cR
av=cQ
aX=0
goto q
b1:fW= *_i32(a,uint32(l)+20)
if fW!=0{goto r
}
fX= *_i32(a,uint32(l)+24)
if fX!=0{goto r
}
goto b2
b3: *_i32(a,uint32(l0)+4)=8395441
*_i32(a,uint32(l0))=7
br=0
goto Y
b4:aJ=cH
ci:cJ= *_i32(a,uint32(aJ+4))
aK=Fn37997(m,cJ)
a=m.M
if uint32(aI)<=uint32(aK){goto cj
}
fY=Fn38000(m,cJ,ar,aK)
a=m.M
if fY==0{cK= *_i32(a,uint32(aJ))
*_i32(a,uint32(l0)+196)=cK
fZ=Fn37997(m,cK)
a=m.M
*_i32(a,uint32(l0)+208)=aI-aK
*_i32(a,uint32(l0)+204)=ar+aK
*_i32(a,uint32(l0)+200)=fZ
br=1
goto Y
}
cj:cL=aJ+8
if cL!=cI{aJ=cL
goto ci
}
goto b5
ca: *_i32(a,uint32(l0)+236)=0
*_i64(a,uint32(l0)+228)=4294967297
*_i64(a,uint32(l0)+220)=0
goto d
m:cO=1
aW=cO
av=as
aX=cO
goto q
Z:as=1
goto m
cc:cN=0
f2=int32(*_u8(a,uint32(b)+1))
if f2!=46{as=cN
goto m
}
f3=int32(*_u8(a,uint32(b)+2))
if f3!=46{as=cN
goto m
}
goto Z
cb:cM=0
f0=int32(*_u8(a,uint32(b)+1))
if f0!=45{as=cM
goto m
}
f1=int32(*_u8(a,uint32(b)+2))
if f1==45{goto Z
}
as=cM
goto m
cd:cP=1
aW=cP
av=0
aX=cP
goto q
ce:c4=2
goto V
cf:c4=3
goto V
cg:cR=4
goto ch
bS:bt=Fn37997(m,aM)
a=m.M
if bt==0{goto bI
}
bu=0
ck:aN=int32(*_u8(a,uint32(bu+aM)))
if uint32((aN-48)&255)<10{goto u
}
if uint32((aN&223-65)&255)<26{goto u
}
if aN==45{goto u
}
if aN==95{goto u
}
*_i32(a,uint32(l0)+4)=8408325
*_i32(a,uint32(l0))=7
return 0
cl: *_i32(a,uint32(l0)+192)=0
*_i32(a,uint32(l0)+188)=bt
*_i32(a,uint32(l0)+184)=aM
goto bT
u:cS=bu+1
if bt!=cS{bu=cS
goto ck
}
goto cl
bU:f5= *_i32(a,uint32(l)+12)
if f5!=0{goto d
}
goto bV
bW: *_i32(a,uint32(l0)+4)=8395441
*_i32(a,uint32(l0))=7
bv=0
goto X
bX:aP=cT
cm:cV= *_i32(a,uint32(aP+4))
aQ=Fn37997(m,cV)
a=m.M
if uint32(aO)<=uint32(aQ){goto cn
}
f6=Fn38000(m,cV,at,aQ)
a=m.M
if f6==0{cW= *_i32(a,uint32(aP))
*_i32(a,uint32(l0)+196)=cW
f7=Fn37997(m,cW)
a=m.M
*_i32(a,uint32(l0)+208)=aO-aQ
*_i32(a,uint32(l0)+204)=at+aQ
*_i32(a,uint32(l0)+200)=f7
bv=1
goto X
}
cn:cX=aP+8
if cX!=cU{aP=cX
goto cm
}
goto bY
bL:bw=Fn37997(m,aR)
a=m.M
if bw==0{goto bH
}
bx=0
co:aS=int32(*_u8(a,uint32(bx+aR)))
if uint32((aS-48)&255)<10{goto v
}
if uint32((aS&223-65)&255)<26{goto v
}
if aS==45{goto v
}
if aS==95{goto v
}
*_i32(a,uint32(l0)+4)=8408325
*_i32(a,uint32(l0))=7
return 0
cp: *_i32(a,uint32(l0)+192)=0
*_i32(a,uint32(l0)+188)=bw
*_i32(a,uint32(l0)+184)=aR
goto bM
v:cY=bx+1
if bw!=cY{bx=cY
goto co
}
goto cp
bN:f9= *_i32(a,uint32(l)+12)
if f9!=0{goto d
}
goto bO
bP: *_i32(a,uint32(l0)+4)=8395441
*_i32(a,uint32(l0))=7
by=0
goto W
bQ:aU=cZ
cq:c1= *_i32(a,uint32(aU+4))
aV=Fn37997(m,c1)
a=m.M
if uint32(aT)<=uint32(aV){goto cr
}
ga=Fn38000(m,c1,au,aV)
a=m.M
if ga==0{c2= *_i32(a,uint32(aU))
*_i32(a,uint32(l0)+196)=c2
gb=Fn37997(m,c2)
a=m.M
*_i32(a,uint32(l0)+208)=aT-aV
*_i32(a,uint32(l0)+204)=au+aV
*_i32(a,uint32(l0)+200)=gb
by=1
goto W
}
cr:c3=aU+8
if c3!=c0{aU=c3
goto cq
}
goto bR
g:gw=int32(*_u8(a,uint32(Y+b)))
p=base.B2i32(gw==0)
goto c
aa:if dk==224{goto cs
}
if e&248==240{goto ct
}
dl=0
cu:Y=dl
goto g
n:if e&224==192{goto cv
}
dk=e&240
goto aa
ab:gv=int32(*_u8(a,uint32(dj+b)))
if gv==169{p=1
goto c
}
goto n
cw:if e&248==240{goto cx
}
dh=1
cy:if e&240==224{goto cz
}
di=dh
cA:gu=int32(*_u8(a,uint32(b+di)))
if gu==133{p=n
goto c
}
goto n
w:if c6==0{goto cB
}
gt=int32(*_u8(a,uint32(b)+3))
if gt==128{dj=4
goto ab
}
Y=2
goto g
ac:if aY==194{goto cw
}
if aY!=226{goto n
}
if e&248==240{goto cC
}
c9=1
cD:if e&240==224{goto cE
}
da=c9
cF:gn=int32(*_u8(a,uint32(b+da)))
if gn!=128{goto w
}
if e&248==240{goto cG
}
db=2
cH:if e&240==224{goto cI
}
dc=db
cJ:gp=int32(*_u8(a,uint32(b+dc)))
if gp==168{p=n
goto c
}
goto w
ad:if aZ!=194{goto cK
}
gm=int32(*_u8(a,uint32(b)+3))
if gm!=133{goto n
}
p=n
goto c
L:if a0!=194{goto cL
}
gj=int32(*_u8(a,uint32(b)+2))
if gj!=133{Y=n
goto g
}
p=n
goto c
cM:if int32(1)<<(uint(aZ)%32)&9728==0{goto ad
}
p=n
goto c
cN:if int32(1)<<(uint(aY)%32)&9728==0{goto ac
}
p=n
goto c
bf:c6=base.B2i32(e&224==192)
if c6==0{goto cO
}
aZ=int32(*_u8(a,uint32(b)+2))
if uint32(aZ)<=13{goto cM
}
goto ad
cO:gd=base.B2i32(e&248==240)
if e&248==240{goto cP
}
c7=0
cQ:ge=base.B2i32(e&240==224)
if e&240==224{goto cR
}
c8=c7
cS:aY=int32(*_u8(a,uint32(b+c8)))
if uint32(aY)<=13{goto cN
}
goto ac
cP:c7=4
goto cQ
cR:c8=3
goto cS
cL:if a0!=226{Y=n
goto g
}
gf=int32(*_u8(a,uint32(b)+2))
if gf==128{goto cT
}
cU:gh=int32(*_u8(a,uint32(b)+2))
if gh!=128{Y=n
goto g
}
gi=int32(*_u8(a,uint32(b)+3))
if gi!=169{Y=n
goto g
}
p=n
goto c
cT:gg=int32(*_u8(a,uint32(b)+3))
if gg==168{p=n
goto c
}
goto cU
cK:if aZ!=226{goto n
}
gk=int32(*_u8(a,uint32(b)+3))
if gk!=128{goto w
}
gl=int32(*_u8(a,uint32(b)+4))
if gl!=168{goto w
}
p=n
goto c
cC:c9=5
goto cD
cE:da=4
goto cF
cG:db=6
goto cH
cI:dc=5
goto cJ
cB:gq=base.B2i32(e&248==240)
if e&248==240{goto cV
}
dd=1
cW:a1=e&240
gr=base.B2i32(a1==224)
if a1==224{goto cX
}
de=dd
cY:gs=int32(*_u8(a,uint32(b+de)))
if gs!=128{dk=a1
goto aa
}
if e&248==240{goto cZ
}
df=2
c0:if a1==224{goto c1
}
dg=df
c2:dj=dg
goto ab
cV:dd=5
goto cW
cX:de=4
goto cY
cZ:df=6
goto c0
c1:dg=5
goto c2
cx:dh=5
goto cy
cz:di=4
goto cA
cv:Y=2
goto g
cs:Y=3
goto g
ct:dl=4
goto cu
bg:switch e-33{case 0,1,2,4,5,6,9,11,29,31,58,60,63,90,91,92:goto c3
default:bA=w
dn=x
}
c4:switch e-58{case 0,5:goto c5
default:dq=bA
dr=dn
}
c6:ds=base.B2i32(aL==45)&base.B2i32(v!=0)
if ds!=0{goto c7
}
dt=dr
c8:if ds!=0{goto c9
}
du=dq
da:L=du
an=aL
N=dt
goto br
c3:dm=1
bA=dm
dn=dm
goto c4
c5:do=1
if v!=0{goto db
}
dp=bA
dc:dq=dp
dr=do
goto c6
db:dp=do
goto dc
c7:dt=1
goto c8
c9:du=1
goto da
M:bB=1
goto N
bh:dw=dv
goto bi
bj:dx=dw
goto bk
bl:dz=dv
goto bm
bn:dB=dA
goto bo
bp:dC=dA
goto bq
ae:dX=1
dY=C-9
if 23<uint32(dY){goto af
}
if int32(1)<<(uint(dY)%32)&8388627==0{goto af
}
Z=dX
aa=1
j:bH=Z
O=aa
P=0
t=dS
u=y
D=dT
E=z
F=dU
G=dV
H=A
I=dW
Q=dR
goto T
G:if V!=0{goto dd
}
dO=q
de:if d==b{goto df
}
dP=s
dg:if bE+d==bz{goto dh
}
dQ=r
di:dR=1
dS=bF
dT=dO
dU=dQ
dV=dP
dW=bG
goto ae
bs:dD=1
bE=dD
bF=dD
bG=B
goto G
i:gD= *_i32(a,uint32(l0)+76)
if gD!=0{ah=B
goto O
}
goto l
bt:gy=int32(*_u8(a,uint32(d)+1))
if 159<uint32(gy){goto i
}
goto l
bv:gA=int32(*_u8(a,uint32(d)+1))
switch gA-187{case 0:goto dj
default:goto i
case 4:goto dk
}
bu:gz=int32(*_u8(a,uint32(d)+1))
if uint32(gz)<160{goto i
}
goto l
dk:gC=int32(*_u8(a,uint32(d)+2))
if gC&254==190{goto l
}
goto i
dj:gB=int32(*_u8(a,uint32(d)+2))
if gB!=191{goto i
}
goto l
R:bE=dN
bF=a2
bG=ah
goto G
P:switch dE{case 0,3:bE=a2
bF=a3
bG=ah
goto G
default:dR=0
dS=a3
dT=q
dU=r
dV=s
dW=ah
goto ae
case 22:goto dl
}
Q:a3=K
goto P
bw:if C!=194{goto Q
}
dF=2
gE=int32(*_u8(a,uint32(d)+1))
if gE!=133{bC=dF
bD=0
goto S
}
dN=dF
goto R
bx:bC=3
bD=0
goto S
dl:dI=1
if W!=0{goto dm
}
dJ=z
dn:if d==b{goto do
}
dK=A
dp:dL=1
if d+dL==bz{goto dq
}
dM=y
dr:bH=a2
O=dI
P=1
t=a3
u=dM
D=q
E=dJ
F=r
G=s
H=dK
I=ah
Q=0
goto T
dm:dJ=dI
goto dn
do:dK=1
goto dp
dq:dM=dL
goto dr
dd:dO=1
goto de
df:dP=1
goto dg
dh:dQ=1
goto di
af:if C==226{goto ds
}
if C==194{gI=int32(*_u8(a,uint32(d)+1))
Z=2
aa=base.B2i32(gI==133)
goto j
}
d0=0
a4=base.B2i32(C==d0)
if d0<=base.I32_extend8_s(an){Z=dX
aa=a4
goto j
}
if an&224==192{goto dt
}
if C&240==224{goto du
}
if C&248==240{goto dv
}
d1=0
dw:Z=d1
aa=a4
goto j
dx:gJ=int32(*_u8(a,uint32(d)+2))
Z=dZ
aa=base.B2i32(gJ&254==168)
goto j
ds:dZ=3
gH=int32(*_u8(a,uint32(d)+1))
if gH==128{goto dx
}
Z=dZ
aa=0
goto j
dt:Z=2
aa=a4
goto j
du:Z=3
aa=a4
goto j
dv:d1=4
goto dw
h:gV=int32(*_u8(a,uint32(ab+c)))
if gV==226{goto dy
}
dz:if bI<=R{ao=1
goto o
}
if f&224==192{ao=2
goto o
}
eo=f&240
dA:if eo==224{ao=3
goto o
}
if f&248==240{goto dB
}
ep=0
dC:ao=ep
o:g2=int32(*_u8(a,uint32(ao+c)))
v=base.B2i32(g2==0)
d=c
w=L
J=R
x=N
U=O
V=P
K=t
y=u
q=D
z=E
r=F
s=G
A=H
W=Q
B=I
goto f
ag:if ei==224{goto dD
}
if f&248==240{goto dE
}
ej=0
dF:ab=ej
goto h
H:if f&224==192{goto dG
}
ei=f&240
goto ag
ah:if bJ==0{goto H
}
ab=1
goto h
I:gU=int32(*_u8(a,uint32(c+bN)))
if gU==168{v=1
d=c
w=L
J=R
x=N
U=O
V=P
K=t
y=u
q=D
z=E
r=F
s=G
A=H
W=Q
B=I
goto f
}
goto ah
ai:if ed!=226{goto ah
}
if d2==0{goto dH
}
gT=int32(*_u8(a,uint32(c)+3))
if gT!=128{goto dI
}
bN=4
goto I
aj:if bK!=194{ed=bK
goto ai
}
ea=1
if f&248==240{goto dJ
}
eb=ea
dK:if f&240==224{goto dL
}
ec=eb
dM:gP=int32(*_u8(a,uint32(c+ec)))
if gP==133{v=ea
d=c
w=L
J=R
x=N
U=O
V=P
K=t
y=u
q=D
z=E
r=F
s=G
A=H
W=Q
B=I
goto f
}
goto H
ak:if bL!=194{ed=bL
goto ai
}
gO=int32(*_u8(a,uint32(c)+3))
if gO==133{v=d7
d=c
w=L
J=R
x=N
U=O
V=P
K=t
y=u
q=D
z=E
r=F
s=G
A=H
W=Q
B=I
goto f
}
goto H
al:if bM!=194{goto dN
}
gN=int32(*_u8(a,uint32(c)+2))
if gN==133{v=aw
d=c
w=L
J=R
x=N
U=O
V=P
K=t
y=u
q=D
z=E
r=F
s=G
A=H
W=Q
B=I
goto f
}
ab=aw
goto h
dO:if int32(1)<<(uint(d9)%32)&8388627!=0{v=aw
d=c
w=L
J=R
x=N
U=O
V=P
K=t
y=u
q=D
z=E
r=F
s=G
A=H
W=Q
B=I
goto f
}
goto al
by:f=int32(*_u8(a,uint32(c)))
R=base.I32_extend8_s(f)
bI=0
bJ=base.B2i32(bI<=R)
if bJ==bI{goto dP
}
aw=1
bM=int32(*_u8(a,uint32(c)+1))
d9=bM-9
if uint32(d9)<=23{goto dO
}
goto al
dP:d2=base.B2i32(f&224==192)
if d2==0{goto dQ
}
d7=1
bL=int32(*_u8(a,uint32(c)+2))
d8=bL-9
if 23<uint32(d8){goto ak
}
if int32(1)<<(uint(d8)%32)&8388627!=0{v=d7
d=c
w=L
J=R
x=N
U=O
V=P
K=t
y=u
q=D
z=E
r=F
s=G
A=H
W=Q
B=I
goto f
}
goto ak
dQ:gK=base.B2i32(f&248==240)
if f&248==240{goto dR
}
d3=0
dS:gL=base.B2i32(f&240==224)
if f&240==224{goto dT
}
d4=d3
dU:bK=int32(*_u8(a,uint32(c+d4)))
d5=bK-9
if 23<uint32(d5){goto aj
}
d6=1
if d6<<(uint(d5)%32)&8388627!=0{v=d6
d=c
w=L
J=R
x=N
U=O
V=P
K=t
y=u
q=D
z=E
r=F
s=G
A=H
W=Q
B=I
goto f
}
goto aj
dR:d3=4
goto dS
dT:d4=3
goto dU
bz: *_i32(a,uint32(l0)+232)=0
*_i64(a,uint32(l0)+224)=0
goto bA
bB:fA=0
*_i64(a,uint32(bh)+8)=fA
*_i64(a,uint32(bh))=fA
goto bC
bD: *_i64(a,uint32(l0)+224)=0
goto bE
bF: *_i32(a,uint32(bh))=0
goto bG
dN:if bM!=226{ab=aw
goto h
}
gM=int32(*_u8(a,uint32(c)+2))
if gM!=128{ab=aw
goto h
}
bN=3
goto I
dJ:eb=5
goto dK
dL:ec=4
goto dM
dH:gQ=base.B2i32(f&248==240)
if f&248==240{goto dV
}
ee=1
dW:a5=f&240
gR=base.B2i32(a5==224)
if a5==224{goto dX
}
ef=ee
dY:gS=int32(*_u8(a,uint32(c+ef)))
if gS!=128{ei=a5
goto ag
}
if f&248==240{goto dZ
}
eg=2
d0:if a5==224{goto d1
}
eh=eg
d2:bN=eh
goto I
dV:ee=5
goto dW
dX:ef=4
goto dY
dZ:eg=6
goto d0
d1:eh=5
goto d2
dI:ab=2
goto h
dG:ab=2
goto h
dD:ab=3
goto h
dE:ej=4
goto dF
dy:if bJ==0{goto d3
}
g0=int32(*_u8(a,uint32(c)+2))
if g0!=128{ao=1
goto o
}
bO=3
am:g1=int32(*_u8(a,uint32(c+bO)))
if g1==169{v=1
d=c
w=L
J=R
x=N
U=O
V=P
K=t
y=u
q=D
z=E
r=F
s=G
A=H
W=Q
B=I
goto f
}
goto dz
d3:if f&224!=192{goto d4
}
gZ=int32(*_u8(a,uint32(c)+3))
if gZ!=128{ao=2
goto o
}
bO=4
goto am
d4:gW=base.B2i32(f&248==240)
if f&248==240{goto d5
}
ek=1
d6:a6=f&240
gX=base.B2i32(a6==224)
if a6==224{goto d7
}
el=ek
d8:gY=int32(*_u8(a,uint32(c+el)))
if gY!=128{eo=a6
goto dA
}
if f&248==240{goto d9
}
em=2
ea:if a6==224{goto eb
}
en=em
ec:bO=en
goto am
d5:ek=5
goto d6
d7:el=4
goto d8
d9:em=6
goto ea
eb:en=5
goto ec
dB:ep=4
goto dC
x:g= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=g+56
iT= *_i32(a,uint32(g))
switch iT-3{case 0:goto ed
default:case 2:goto ee
case 3:goto ef
case 4:goto eg
case 6:goto eh
}
p:ai=0
*_i64(a,uint32(g)+48)=ai
*_i64(a,uint32(g)+40)=ai
*_i64(a,uint32(g)+32)=ai
*_i64(a,uint32(g)+24)=ai
*_i64(a,uint32(g)+16)=ai
*_i64(a,uint32(g)+8)=ai
*_i64(a,uint32(g))=ai
fm= *_i32(a,uint32(l0)+108)
fn= *_i32(a,uint32(l0)+112)
if fm!=fn{l=fm
bj=fn
goto aw
}
goto C
b:fa=0
if o==fa{S=fa
goto e
}
goto x
aE:iR=Fn14390(m,l0,k,1)
a=m.M
iS=m.ExcPending
if iS!=0{goto a
}
o=iR
goto b
aU: *_i32(a,uint32(l0)+4)=9311985
*_i32(a,uint32(l0))=7
return 0
aT:iC=Fn14392(m,l0)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
if iC==0{goto ei
}
e4=1
iE=Fn14393(m,l0,9362624,e4,0,e4)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
if iE==0{S=ac
goto e
}
e5= *_i32(a,uint32(j))
iG= *_i32(a,uint32(i))
if e5==iG{goto ej
}
cn=e5
ek: *_i32(a,uint32(cn))=14
*_i32(a,uint32(l0)+92)=cn+4
co=0
iP=Fn14391(m,l0,k,co,co,1,co)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
o=iP
goto b
aS:cc=0
ip=Fn14393(m,l0,9362624,cc,cc,cc)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
if ip==0{S=ac
goto e
}
eZ= *_i32(a,uint32(j))
ir= *_i32(a,uint32(i))
if eZ==ir{goto el
}
ch=eZ
em: *_i32(a,uint32(ch))=14
*_i32(a,uint32(l0)+92)=ch+4
ci=0
iA=Fn14391(m,l0,k,ci,ci,1,ci)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
o=iA
goto b
aR:in=Fn14397(m,l0,k,0)
a=m.M
io=m.ExcPending
if io!=0{goto a
}
o=in
goto b
aQ:il=Fn14397(m,l0,k,1)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
o=il
goto b
aP:ij=Fn14396(m,l0,k,0)
a=m.M
ik=m.ExcPending
if ik!=0{goto a
}
o=ij
goto b
aO:ih=Fn14396(m,l0,k,1)
a=m.M
ii=m.ExcPending
if ii!=0{goto a
}
o=ih
goto b
aN:hY= *_i32(a,uint32(l0)+64)
if hY==0{goto en
}
eo:h1=Fn14392(m,l0)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
if h1!=0{goto an
}
return 0
aM:bZ=0
hL=Fn14393(m,l0,9362624,bZ,bZ,bZ)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
if hL==0{S=ac
goto e
}
eO= *_i32(a,uint32(j))
hN= *_i32(a,uint32(i))
if eO==hN{goto ep
}
b4=eO
eq: *_i32(a,uint32(b4))=8
*_i32(a,uint32(l0)+92)=b4+4
b5=0
hW=Fn14391(m,l0,k,b5,b5,1,b5)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
o=hW
goto b
aL:hJ=Fn14395(m,l0,k,0)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
o=hJ
goto b
aK:hH=Fn14395(m,l0,k,1)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
o=hH
goto b
aJ:hF=Fn14394(m,l0,k,0)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
o=hF
goto b
aI:hD=Fn14394(m,l0,k,1)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
o=hD
goto b
aH:hq= *_i32(a,uint32(k))
if hq==4{goto er
}
*_i32(a,uint32(l0)+4)=9311925
*_i32(a,uint32(l0))=7
return 0
aG:eC= *_i32(a,uint32(j))
hf= *_i32(a,uint32(i))
if eC==hf{goto es
}
bW=eC
et:eH=4
*_i32(a,uint32(bW))=eH
*_i32(a,uint32(l0)+92)=bW+eH
bX=0
ho=Fn14391(m,l0,k,1,bX,bX,bX)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
o=ho
goto b
aF:hd=Fn14390(m,l0,k,0)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
o=hd
goto b
aD: *_i32(a,uint32(l0)+180)=0
g4= *_i32(a,uint32(k))
if g4!=1{*_i32(a,uint32(l0)+4)=9186262
*_i32(a,uint32(l0))=7
return 0
}
eq= *_i32(a,uint32(l0)+60)
if eq==0{goto eu
}
et=eq
ev:eu= *_i32(a,uint32(l0)+68)
if uint32(eu-10)<=4294967287{goto ew
}
ew=eu
ex:ex= *_i32(a,uint32(l0)+72)
if ex<0{goto ey
}
if uint32(ew<<1)<uint32(ex){goto ez
}
ey=80
eA: *_i32(a,uint32(l0)+72)=ey
ez:g5= *_i32(a,uint32(l0)+80)
if g5==0{goto eB
}
eC: *_i64(a,uint32(l0)+172)=4294967297
*_i64(a,uint32(l0)+164)=0
*_i32(a,uint32(l0)+140)= -1
if et!=1{goto eD
}
eE: *_i32(a,uint32(l0)+96)=1
goto x
eu:er=1
es= *_i32(a,uint32(k)+4)
if uint32(es)<=uint32(er){goto eF
}
bP=es
eG: *_i32(a,uint32(l0)+60)=bP
et=bP
goto ev
eF:bP=er
goto eG
ew:ev=2
*_i32(a,uint32(l0)+68)=ev
ew=ev
goto ex
ey:ey=2147483647
goto eA
eB: *_i32(a,uint32(l0)+80)=2
goto eC
eD:g6= *_i32(a,uint32(l0)+32)
ez= *_i32(a,uint32(l0)+36)
if uint32(g6)<=uint32(ez+5){goto eH
}
bQ=ez
eI:bR=1
*_i32(a,uint32(l0)+36)=bQ+bR
ha=239
*_u8(a,uint32(bQ))=uint8(ha)
eA= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=eA+bR
hb=187
*_u8(a,uint32(eA))=uint8(hb)
eB= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=eB+bR
hc=191
*_u8(a,uint32(eB))=uint8(hc)
goto eE
eH:g7=Fn14424(m,l0)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
if g7==0{S=0
goto e
}
g9= *_i32(a,uint32(l0)+36)
bQ=g9
goto eI
a:return 0
eJ: *_i32(a,uint32(l0))=1
return 0
es:eD=0
hg= *_i32(a,uint32(i))
bS= *_i32(a,uint32(h))
eE=hg-bS
if 1073741822<eE{bV=eD
goto ao
}
bT=1
eF=eE<<(uint(bT)%32)
if uint32(eF)<=uint32(bT){goto eK
}
bU=eF
eL:if bS!=0{goto eM
}
hi=Fn38022(m,bU)
a=m.M
ax=hi
eN:if ax==0{bV=eD
goto ao
}
hj= *_i32(a,uint32(j))
hk= *_i32(a,uint32(h))
*_i32(a,uint32(j))=ax+(hj-hk)
eG=1
hl= *_i32(a,uint32(i))
hm= *_i32(a,uint32(h))
*_i32(a,uint32(i))=ax+(hl-hm)<<(uint(eG)%32)
*_i32(a,uint32(h))=ax
bV=eG
ao:if bV==0{goto eJ
}
hn= *_i32(a,uint32(j))
bW=hn
goto et
eK:bU=bT
goto eL
eM:hh=Fn38025(m,bS,bU)
a=m.M
ax=hh
goto eN
er:hr=Fn14392(m,l0)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
if hr==0{goto eO
}
ht= *_i32(a,uint32(k)+4)
if ht==0{goto eP
}
hy= *_i32(a,uint32(l0)+180)
if hy!=0{goto ap
}
*_i32(a,uint32(l0)+180)=1
ap:hz=Fn14424(m,l0)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
if hz==0{S=ac
goto e
}
*_i32(a,uint32(l0)+96)=2
eJ= *_i32(a,uint32(l0)+136)
hB= *_i32(a,uint32(l0)+128)
if eJ==hB{goto x
}
bY=eJ
eQ:eK=bY-8
*_i32(a,uint32(l0)+136)=eK
eL= *_i32(a,uint32(bY-4))
eM= *_i32(a,uint32(eK))
if eM!=0{goto eR
}
eS:if eL!=0{goto eT
}
eU:eN= *_i32(a,uint32(l0)+136)
hC= *_i32(a,uint32(l0)+128)
if eN!=hC{bY=eN
goto eQ
}
goto x
eO:return 0
eP:eI=0
hu=Fn14393(m,l0,9490605,1,eI,eI)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
if hu==0{S=ac
goto e
}
*_i32(a,uint32(l0)+180)=0
hw=Fn14392(m,l0)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
if hw!=0{goto ap
}
S=ac
goto e
eR:Fn38023(m,eM)
a=m.M
goto eS
eT:Fn38023(m,eL)
a=m.M
goto eU
eV: *_i32(a,uint32(l0))=1
return 0
ep:eP=0
hO= *_i32(a,uint32(i))
b0= *_i32(a,uint32(h))
eQ=hO-b0
if 1073741822<eQ{b3=eP
goto aq
}
b1=1
eR=eQ<<(uint(b1)%32)
if uint32(eR)<=uint32(b1){goto eW
}
b2=eR
eX:if b0!=0{goto eY
}
hQ=Fn38022(m,b2)
a=m.M
ay=hQ
eZ:if ay==0{b3=eP
goto aq
}
hR= *_i32(a,uint32(j))
hS= *_i32(a,uint32(h))
*_i32(a,uint32(j))=ay+(hR-hS)
eS=1
hT= *_i32(a,uint32(i))
hU= *_i32(a,uint32(h))
*_i32(a,uint32(i))=ay+(hT-hU)<<(uint(eS)%32)
*_i32(a,uint32(h))=ay
b3=eS
aq:if b3==0{goto eV
}
hV= *_i32(a,uint32(j))
b4=hV
goto eq
eW:b2=b1
goto eX
eY:hP=Fn38025(m,b0,b2)
a=m.M
ay=hP
goto eZ
an:eT=0
h3=Fn14393(m,l0,9362624,1,eT,eT)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
if h3==0{S=ac
goto e
}
eU= *_i32(a,uint32(j))
h5= *_i32(a,uint32(i))
if eU==h5{goto e0
}
ca=eU
e1: *_i32(a,uint32(ca))=8
*_i32(a,uint32(l0)+92)=ca+4
cb=0
ie=Fn14391(m,l0,k,cb,cb,1,cb)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
o=ie
goto b
en:hZ= *_i32(a,uint32(l0)+168)
h0= *_i32(a,uint32(l0)+72)
if hZ<=h0{goto an
}
goto eo
e2: *_i32(a,uint32(l0))=1
return 0
e0:eV=0
h6= *_i32(a,uint32(i))
b6= *_i32(a,uint32(h))
eW=h6-b6
if 1073741822<eW{b9=eV
goto ar
}
b7=1
eX=eW<<(uint(b7)%32)
if uint32(eX)<=uint32(b7){goto e3
}
b8=eX
e4:if b6!=0{goto e5
}
h8=Fn38022(m,b8)
a=m.M
az=h8
e6:if az==0{b9=eV
goto ar
}
h9= *_i32(a,uint32(j))
ia= *_i32(a,uint32(h))
*_i32(a,uint32(j))=az+(h9-ia)
eY=1
ib= *_i32(a,uint32(i))
ic= *_i32(a,uint32(h))
*_i32(a,uint32(i))=az+(ib-ic)<<(uint(eY)%32)
*_i32(a,uint32(h))=az
b9=eY
ar:if b9==0{goto e2
}
id= *_i32(a,uint32(j))
ca=id
goto e1
e3:b8=b7
goto e4
e5:h7=Fn38025(m,b6,b8)
a=m.M
az=h7
goto e6
e7: *_i32(a,uint32(l0))=1
return 0
el:e0=0
is= *_i32(a,uint32(i))
cd= *_i32(a,uint32(h))
e1=is-cd
if 1073741822<e1{cg=e0
goto as
}
ce=1
e2=e1<<(uint(ce)%32)
if uint32(e2)<=uint32(ce){goto e8
}
cf=e2
e9:if cd!=0{goto fa
}
iu=Fn38022(m,cf)
a=m.M
aA=iu
fb:if aA==0{cg=e0
goto as
}
iv= *_i32(a,uint32(j))
iw= *_i32(a,uint32(h))
*_i32(a,uint32(j))=aA+(iv-iw)
e3=1
ix= *_i32(a,uint32(i))
iy= *_i32(a,uint32(h))
*_i32(a,uint32(i))=aA+(ix-iy)<<(uint(e3)%32)
*_i32(a,uint32(h))=aA
cg=e3
as:if cg==0{goto e7
}
iz= *_i32(a,uint32(j))
ch=iz
goto em
e8:cf=ce
goto e9
fa:it=Fn38025(m,cd,cf)
a=m.M
aA=it
goto fb
ei:return 0
fc: *_i32(a,uint32(l0))=1
return 0
ej:e6=0
iH= *_i32(a,uint32(i))
cj= *_i32(a,uint32(h))
e7=iH-cj
if 1073741822<e7{cm=e6
goto at
}
ck=1
e8=e7<<(uint(ck)%32)
if uint32(e8)<=uint32(ck){goto fd
}
cl=e8
fe:if cj!=0{goto ff
}
iJ=Fn38022(m,cl)
a=m.M
aB=iJ
fg:if aB==0{cm=e6
goto at
}
iK= *_i32(a,uint32(j))
iL= *_i32(a,uint32(h))
*_i32(a,uint32(j))=aB+(iK-iL)
e9=1
iM= *_i32(a,uint32(i))
iN= *_i32(a,uint32(h))
*_i32(a,uint32(i))=aB+(iM-iN)<<(uint(e9)%32)
*_i32(a,uint32(h))=aB
cm=e9
at:if cm==0{goto fc
}
iO= *_i32(a,uint32(j))
cn=iO
goto ek
fd:cl=ck
goto fe
ff:iI=Fn38025(m,cj,cl)
a=m.M
aB=iI
goto fg
y:Fn38023(m,a8)
a=m.M
goto p
z:fl= *_i32(a,uint32(g)+8)
if fl==0{goto p
}
a8=fl
goto y
eh:fk= *_i32(a,uint32(g)+4)
if fk==0{goto z
}
Fn38023(m,fk)
a=m.M
goto z
eg:fj= *_i32(a,uint32(g)+4)
if fj==0{goto z
}
Fn38023(m,fj)
a=m.M
goto z
ef:fg= *_i32(a,uint32(g)+4)
if fg!=0{goto fh
}
fi:fh= *_i32(a,uint32(g)+8)
if fh!=0{goto fj
}
fk:fi= *_i32(a,uint32(g)+12)
if fi!=0{a8=fi
goto y
}
goto p
ee:ff= *_i32(a,uint32(g)+4)
if ff!=0{a8=ff
goto y
}
goto p
ed:fb= *_i32(a,uint32(g)+4)
if fb!=0{goto fl
}
fm:cp= *_i32(a,uint32(g)+8)
iU= *_i32(a,uint32(g)+12)
if cp!=iU{goto fn
}
cq=cp
fo:if cq!=0{a8=cq
goto y
}
goto p
fl:Fn38023(m,fb)
a=m.M
goto fm
fn:a7=cp
fp:fc= *_i32(a,uint32(a7))
if fc!=0{goto fq
}
fr:fd= *_i32(a,uint32(a7+4))
if fd!=0{goto fs
}
ft:fe=a7+8
iV= *_i32(a,uint32(g)+12)
if fe!=iV{a7=fe
goto fp
}
iW= *_i32(a,uint32(g)+8)
cq=iW
goto fo
fq:Fn38023(m,fc)
a=m.M
goto fr
fs:Fn38023(m,fd)
a=m.M
goto ft
fh:Fn38023(m,fg)
a=m.M
goto fi
fj:Fn38023(m,fh)
a=m.M
goto fk
A:Fn38023(m,ba)
a=m.M
goto k
B:fy= *_i32(a,uint32(l1)+8)
if fy==0{goto k
}
ba=fy
goto A
a0:fx= *_i32(a,uint32(l1)+4)
if fx==0{goto B
}
Fn38023(m,fx)
a=m.M
goto B
aZ:fw= *_i32(a,uint32(l1)+4)
if fw==0{goto B
}
Fn38023(m,fw)
a=m.M
goto B
aY:ft= *_i32(a,uint32(l1)+4)
if ft!=0{goto fu
}
fv:fu= *_i32(a,uint32(l1)+8)
if fu!=0{goto fw
}
fx:fv= *_i32(a,uint32(l1)+12)
if fv!=0{ba=fv
goto A
}
goto k
aX:fs= *_i32(a,uint32(l1)+4)
if fs!=0{ba=fs
goto A
}
goto k
aW:fo= *_i32(a,uint32(l1)+4)
if fo!=0{goto fy
}
fz:cr= *_i32(a,uint32(l1)+8)
iY= *_i32(a,uint32(l1)+12)
if cr!=iY{goto fA
}
cs=cr
fB:if cs!=0{ba=cs
goto A
}
goto k
fy:Fn38023(m,fo)
a=m.M
goto fz
fA:a9=cr
fC:fp= *_i32(a,uint32(a9))
if fp!=0{goto fD
}
fE:fq= *_i32(a,uint32(a9+4))
if fq!=0{goto fF
}
fG:fr=a9+8
iZ= *_i32(a,uint32(l1)+12)
if fr!=iZ{a9=fr
goto fC
}
i0= *_i32(a,uint32(l1)+8)
cs=i0
goto fB
fD:Fn38023(m,fp)
a=m.M
goto fE
fF:Fn38023(m,fq)
a=m.M
goto fG
fu:Fn38023(m,ft)
a=m.M
goto fv
fw:Fn38023(m,fu)
a=m.M
goto fx
}
func Fn14484(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ag,gn,gp,gq,gr,ax,cp,gs,gt,gu,gv,gw,gx,gy,cq,ay int32
var gz,cr,gA,gB,gC,gD,gE,gF,gG,gH,cs,gI,gJ,ct,az,gK int32
var cu,gL,aA,cv,gM,aB,cw,gN,aC,cx,gO,aD,gP,n,cy,cz int32
var cA,gQ,gR,gS,cB,v,gT,cC,gU,cD,gV,gW,gX,gY,cE,ah int32
var gZ,aE,g0,g1,g2,g3,cF,g4,g5,g6,cG,aF,g7,cH,g8,g9 int32
var ha,cI,cJ,aG,cK,hb,cL,hc,hd,he,hf,hg,hh,hi,hj,hk int32
var hl,hm,hn,ho,hp,hq,hr,hs,ht,hu,hv,hw,hx,hy,cM,hz int32
var cN,o,cO,ai,cP,hA,cQ,S,aj,cR,cS,hB,hC,hD,cT,cU int32
var cV,cW,aH,cX,hE,aI,hF,hG,cY,cZ,hH,hI,c0,c1,ak,c2 int32
var c3,hJ,hK,hL,c4,c5,c6,c7,aJ,c8,hM,aK,hN,hO,c9,da int32
var hP,hQ,db,dc,al,dd,de,hR,hS,hT,df,dg,dh,di,aL,dj int32
var hU,aM,hV,hW,dk,dl,hX,hY,dm,dn,do,c,d,aN,hZ,dp int32
var dq,h0,h1,aO,h2,h3,h4,am,dr,ds,aP,aQ,w,dt,h5,aR int32
var aS,aT,du,aU,dv,h6,dw,dx,dy,dz,x,h7,h8,h9,dA,aV int32
var ia,dB,ib,p,T,aW,dC,y,dD,ic,id,ie,aX,ig,dE,dF int32
var dG,dH,dI,dJ,z,aY,an,ih,dK,ii,ij,ik,aZ,a0,a1,a2 int32
var dL,il,dM,dN,im,in,A,U,a3,dO,B,dP,io,ip,iq,a4 int32
var ir,dQ,dR,dS,dT,dU,dV,C,D,is,it,dW,iu,iv,a5,a6 int32
var a7,a8,dX,iw,dY,dZ,a9,ix,d0,iy,q,ao,ba,d1,E,d2 int32
var iz,iA,iB,bb,iC,d3,d4,d5,d6,d7,d8,F,bc,ap,iD,iE int32
var iF,d9,iG,bd,be,bf,bg,ea,iH,eb,ec,iI,iJ,iK,iL,iM int32
var iN,iO,iP,bh,bi,bj,ed,ee,j,iQ,iR,iS,ef,iT,eg,aq int32
var V,eh,bk,W,iU,ei,ej,bl,bm,iV,ek,X,el,iW,iX,iY int32
var iZ,i0,i1,i2,i3,G,em,H,bn,i4,i5,i6,en,bo,i7,eo int32
var i8,r,Y,bp,ep,I,eq,i9,ja,jb,bq,jc,er,es,et,eu int32
var ev,ew,J,br,ar,jd,ex,je,jf,jg,bs,bt,bu,bv,ey,jh int32
var ez,eA,ji,jj,K,Z,bw,eB,L,eC,jk,jl,jm,bx,jn,eD int32
var eE,eF,eG,eH,eI,N,O,jo,jp,eJ,jq,jr,by,bz,bA,bB int32
var eK,js,eL,eM,bC,jt,eN,ju,s,bD,bE,eO,P,eP,jv,jw int32
var jx,bF,jy,eQ,eR,eS,eT,eU,eV,Q,bG,as,jz,eW,jA,jB int32
var jC,bH,bI,bJ,bK,eX,jD,eY,eZ,jE,jF,jG,jH,jI,jJ,jK int32
var jL,jM,at,bL,bM,jN,bN,k,b,R,jO,jP,jQ,jR,bO,e0 int32
var jS,bP,jT,e1,jU,jV,jW,jX,jY,jZ,j0,bQ,e2,j1,bR,j2 int32
var e3,j3,e4,bS,j4,e5,j5,e6,e7,j6,j7,j8,e8,bT,j9,e9 int32
var ka,fa,bU,fb,fc,kb,fd,kc,fe,kd,ke,kf,aa,e,ff,kg int32
var fg,bV,kh,fh,ki,kj,fi,bW,kk,fj,kl,au,fk,ab,fl,km int32
var fm,kn,ko,fn,fo,kp,kq,kr,fp,bX,ks,fq,kt,fr,bY,fs int32
var ft,ku,fu,kv,fv,kw,kx,ky,ac,f,kz,fw,l,bZ,fx,kA int32
var b0,kB,kC,fy,fz,kD,kE,kF,fA,b1,kG,fB,kH,fC,b2,fD int32
var fE,kI,fF,kJ,fG,kK,kL,kM,ad,g,fH,kN,fI,kO,fJ,kP int32
var b3,fK,kQ,b4,fL,kR,b5,fM,kS,b6,fN,kT,kU,fO,fP,fQ int32
var kV,kW,kX,fR,b7,kY,fS,kZ,fT,b8,fU,fV,k0,fW,k1,fX int32
var k2,k3,k4,ae,h,fY,t,fZ,av,b9,u,ca,k5,f0,k6,cb int32
var f1,k7,cc,k8,k9,f2,f3,f4,la,lb,lc,f5,cd,ld,f6,le int32
var f7,ce,f8,f9,lf,ga,lg,gb,lh,li,lj,af,i,cf,gc,lk int32
var cg,gd,ll,ch,ge,lm,ci,gf,ln,lo,lp,lq,cj,gg,lr,ck int32
var ls,cl,gh,lt,cm,gi,aw,lu,gj,gk,lv,lw,lx,ly,gl,lz int32
var lA,cn,gm,lB,co,lC,lD int32
_,_,_,_=h8,iO,i5,jE
ag=0
gn=m.G0
gp=m.G4
if gn-gp<65536{goto aR
}
gq=m.G0
m.G0=gq-32
if l3==0{goto c
}
gr= *_i32(a,uint32(l0)+464)
ax= *_i32(a,uint32(l0)+224)
cp= *_i32(a,uint32(l0)+uint32(_consts[26]))
if cp!=0{goto aS
}
aT:gw= *_i32(a,uint32(l3)+44)
switch gw{case 0:goto aU
case 1:goto aV
case 2:goto aW
case 3:goto aX
case 4:goto aY
default:case 8:goto aZ
case 9:goto a0
case 10:goto a1
case 11:goto a2
case 12:goto a3
case 13:goto a4
}
cs= *_i32(a,uint32(l3)+28)
if cs==0{goto K
}
gI= *_i32(a,uint32(cs))
if gI!=65{goto K
}
Fn14497(m,l0,4,l2,l3)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
ct= *_i32(a,uint32(l3)+12)
if ct!=0{goto a5
}
a6:Fn14498(m,l0,l3)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
b:lD=m.G0
m.G0=lD+32
return
aR:base.Wasm_trap_unreachable()
for{}
c:goto b
aS:gs= *_i32(a,uint32(l3)+48)
gt= *_i32(a,uint32(l3)+52)
gu= *_i32(a,uint32(l0)+uint32(_consts[27]))
m.T0[cp].(func(*base.Module,int32,int32,int32,int32))(m,l0,gs,gt,gu+1)
a=m.M
gv=m.ExcPending
if gv==0{goto aT
}
a:return
a3:Fn14494(m,l0,l2,l3)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
goto b
a2:Fn14493(m,l0,l2,l3)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
goto b
a1:Fn14492(m,l0,l2,l3)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
goto b
a0:Fn14491(m,l0,l2,l3)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
goto b
aZ:Fn14490(m,l0,l2,l3)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
goto b
a4:Fn14489(m,l0,l2,l3)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
goto b
aX:Fn14488(m,l0,l2,l3)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
goto b
aV:Fn14487(m,l0,l2,l3)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
goto b
aU:cq= *_i32(a,uint32(l3)+12)
if cq==0{goto c
}
ay=cq
a7:Fn14484(m,l0,l1,l2,ay)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
cr= *_i32(a,uint32(ay)+8)
if cr!=0{ay=cr
goto a7
}
goto c
aW:Fn14486(m,l0,l2,l3)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
goto b
aY:Fn14485(m,l0,l1,l2,l3)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
goto b
K:aA=0
if l3==aA{aB=aA
goto L
}
cv= *_i32(a,uint32(l3)+28)
if cv==0{aB=aA
goto L
}
gM= *_i32(a,uint32(cv)+16)
aB=gM&1
L:if aB==0{goto a8
}
a9:aC=0
if l3==aC{aD=aC
goto M
}
cx= *_i32(a,uint32(l3)+28)
if cx==0{aD=aC
goto M
}
gO= *_i32(a,uint32(cx)+16)
aD=base.B2i32(gO&16!=0)
M:if aD==0{goto ba
}
bb:n= *_i32(a,uint32(l3)+28)
if n==0{goto n
}
cy= *_i32(a,uint32(n))
if cy==17{goto bc
}
cC=cy
bd:if cC!=47{goto n
}
gU= *_i32(a,uint32(l0)+420)
if gU!=1{goto n
}
cD= *_i32(a,uint32(l3))
if cD==0{goto n
}
gV= *_i32(a,uint32(cD)+12)
if gV==l3{goto n
}
Fn14496(m,l0,l2)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
n:Fn14497(m,l0,l1,l2,l3)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
gY= *_i32(a,uint32(l3)+8)
if gY==0{goto c
}
cE= *_i32(a,uint32(l3)+28)
if cE==0{goto c
}
ah= *_i32(a,uint32(cE))
if base.B2i32(ah!=81)&base.B2i32(ah!=7)==0{goto be
}
if base.B2i32(l1&1==0)&base.B2i32(ah==17)!=0{goto o
}
if ah==47{goto o
}
goto c
a5:az=ct
bf:Fn14484(m,l0,4,l2,az)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
cu= *_i32(a,uint32(az)+8)
if cu!=0{az=cu
goto bf
}
goto a6
o:Fn14496(m,l0,l2)
a=m.M
lC=m.ExcPending
if lC!=0{goto a
}
goto c
N:if gN==0{goto bg
}
bh:aE= *_i32(a,uint32(l3)+28)
if aE==0{goto bi
}
g0= *_i32(a,uint32(aE)+20)
if g0==10135{goto O
}
g1= *_i32(a,uint32(aE))
switch g1-94{case 0,9:goto bj
default:case 16:goto O
}
bi:bQ=0
if l3==bQ{bR=bQ
goto P
}
e2= *_i32(a,uint32(l3)+28)
if e2==0{bR=bQ
goto P
}
j1= *_i32(a,uint32(e2)+16)
bR=int32(uint32(j1)>>4)&1
P:if bR!=0{goto bk
}
au= *_i32(a,uint32(l0)+308)
fk= *_i32(a,uint32(l0)+220)
ab= *_i32(a,uint32(l0)+420)
if ab!=1{goto B
}
fl= *_i32(a,uint32(l3))
if fl==0{goto B
}
km= *_i32(a,uint32(fl)+12)
if km==l3{goto B
}
fm= *_i32(a,uint32(l3)+28)
if fm!=0{goto bl
}
bm:Fn14496(m,l0,l2)
a=m.M
ko=m.ExcPending
if ko!=0{goto a
}
B:fn= *_i32(a,uint32(l0)+220)
if fn==0{goto bn
}
fo= *_i32(a,uint32(l3)+28)
if fo==0{goto Q
}
kp= *_i32(a,uint32(fo))
if kp!=110{goto Q
}
f=0
d:Fn14495(m,l0,l2)
a=m.M
kz=m.ExcPending
if kz!=0{goto a
}
if f!=0{goto bo
}
fw=0
bp:l=fw+l2
if au==0{goto R
}
bZ=0
if l3==bZ{b0=bZ
goto S
}
fx= *_i32(a,uint32(l3)+28)
if fx==0{b0=bZ
goto S
}
kA= *_i32(a,uint32(fx)+16)
b0=base.B2i32(kA&2097152!=0)
S:if b0==0{goto R
}
kB= *_i32(a,uint32(l3)+20)
if kB==0{goto bq
}
R:Fn14497(m,l0,l1,l2,l3)
a=m.M
kC=m.ExcPending
if kC!=0{goto a
}
fy= *_i32(a,uint32(l0)+220)
if fy==0{goto br
}
fz= *_i32(a,uint32(l3)+28)
if fz==0{goto T
}
kD= *_i32(a,uint32(fz))
if kD!=110{goto T
}
g=0
e:if g!=0{goto bs
}
b3=0
if l3==b3{b4=b3
goto U
}
fK= *_i32(a,uint32(l3)+28)
if fK==0{b4=b3
goto U
}
kQ= *_i32(a,uint32(fK)+16)
b4=base.B2i32(kQ&2!=0)
U:if b4!=0{goto D
}
fL= *_i32(a,uint32(l3)+28)
if fL!=0{goto bt
}
bu:b5=0
if l3==b5{b6=b5
goto V
}
fM= *_i32(a,uint32(l3)+28)
if fM==0{b6=b5
goto V
}
kS= *_i32(a,uint32(fM)+16)
b6=base.B2i32(kS&4!=0)
V:if b6==0{t=l
goto r
}
fN= *_i32(a,uint32(l3)+28)
if fN==0{goto D
}
kT= *_i32(a,uint32(fN))
if kT==114{t=l
goto r
}
D:Fn14496(m,l0,l)
a=m.M
kU=m.ExcPending
if kU!=0{goto a
}
t=l
r:fZ= *_i32(a,uint32(l3)+12)
if fZ!=0{goto bv
}
bw:f3= *_i32(a,uint32(l0)+220)
if f3==0{goto bx
}
f4= *_i32(a,uint32(l3)+28)
if f4==0{goto W
}
la= *_i32(a,uint32(f4))
if la!=110{goto W
}
i=0
f:if i==0{goto by
}
Fn14495(m,l0,l2)
a=m.M
lq=m.ExcPending
if lq!=0{goto a
}
if au!=0{goto bz
}
bA:Fn14498(m,l0,l3)
a=m.M
ls=m.ExcPending
if ls!=0{goto a
}
p:if fk|au!=0{goto X
}
gl= *_i32(a,uint32(l3)+28)
if gl==0{goto bB
}
if ab==1{goto X
}
lz= *_i32(a,uint32(gl))
if lz!=48{goto o
}
X:if ab==1{goto E
}
goto c
a8:cw= *_i32(a,uint32(l3)+44)
gN=base.B2i32(cw!=7)
if cw!=7{goto N
}
if gr!=0{goto N
}
goto a9
ba:Fn14495(m,l0,l2)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
goto bb
bc:cz= *_i32(a,uint32(l3)+4)
if cz==0{v=n
goto s
}
cA= *_i32(a,uint32(cz)+28)
if cA!=0{goto bC
}
if l1&1!=0{v=n
goto s
}
bD:gR= *_i32(a,uint32(l0)+100)
if gR==0{v=n
goto s
}
Fn14496(m,l0,l2)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
cB= *_i32(a,uint32(l3)+28)
if cB==0{goto n
}
v=cB
s:gT= *_i32(a,uint32(v))
cC=gT
goto bd
bC:if l1&1!=0{v=n
goto s
}
gQ= *_i32(a,uint32(cA))
if gQ!=17{goto bD
}
v=n
goto s
be:Fn14495(m,l0,l2)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
goto b
bg: *_i32(a,uint32(l3)+44)=5
goto bh
bj:cI=l1|25
cJ= *_i32(a,uint32(l0)+464)
aG=l3
bE:cK= *_i32(a,uint32(aG)+28)
if cK!=0{goto bF
}
bG:cL= *_i32(a,uint32(aG))
if cL!=0{aG=cL
goto bE
}
Y:hj= *_i32(a,uint32(l0)+uint32(_consts[28]))
if hj==0{goto Z
}
Fn14482(m,l0)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
hl= *_i32(a,uint32(l0)+420)
if hl==2{goto Z
}
hm= *_i32(a,uint32(l0)+uint32(_consts[29]))
Fn14471(m,10,hm)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
ho= *_i32(a,uint32(l0)+uint32(_consts[27]))
*_i32(a,uint32(l0)+uint32(_consts[27]))=ho+1
Z:hp= *_i32(a,uint32(l0)+uint32(_consts[30]))
if l2!=hp{goto bH
}
bI:Fn14497(m,l0,cI,l2,l3)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
hr= *_i32(a,uint32(l3)+12)
if hr==0{goto aa
}
hs= *_i32(a,uint32(l0)+uint32(_consts[28]))
if hs!=0{goto bJ
}
bK:hu= *_i32(a,uint32(l0)+420)
if hu!=2{goto bL
}
bM:hy= *_i32(a,uint32(l0)+uint32(_consts[30]))
if hy==l2{goto aa
}
*_i32(a,uint32(l0)+uint32(_consts[30]))=l2
aa:if cJ==0{goto bN
}
hz= *_i32(a,uint32(l3)+12)
if hz==0{goto bO
}
o=9844351
cO= *_i32(a,uint32(l3)+20)
if cO!=0{goto bP
}
bQ:S=0
bR:if S==0{c=o
d=o
goto q
}
aj= *_i32(a,uint32(S)+24)
if aj==0{c=o
d=9844351
goto q
}
cR=8474823
cS=int32(*_i8(a,uint32(aj)))
hB=Fn14713(m,cS)
a=m.M
hC=int32(*(*int8)(unsafe.Add(a,_consts[31])))
hD=Fn14713(m,hC)
a=m.M
if hB==hD{goto bS
}
cY=aj
cZ=cR
bT:hH=int32(*_i8(a,uint32(cY)))
hI=int32(*_i8(a,uint32(cZ)))
if hI<hH{goto bU
}
c0= -1
bV:c1=c0
bW:if c1==0{c=o
d=9440391
goto q
}
ak= *_i32(a,uint32(S)+24)
if ak==0{c=o
d=9844351
goto q
}
c2=8547120
c3=int32(*_i8(a,uint32(ak)))
hJ=Fn14713(m,c3)
a=m.M
hK=int32(*(*int8)(unsafe.Add(a,_consts[32])))
hL=Fn14713(m,hK)
a=m.M
if hJ==hL{goto bX
}
c9=ak
da=c2
bY:hP=int32(*_i8(a,uint32(c9)))
hQ=int32(*_i8(a,uint32(da)))
if hQ<hP{goto bZ
}
db= -1
b0:dc=db
b1:if dc==0{goto b2
}
al= *_i32(a,uint32(S)+24)
if al==0{c=o
d=9844351
goto q
}
dd=8474799
de=int32(*_i8(a,uint32(al)))
hR=Fn14713(m,de)
a=m.M
hS=int32(*(*int8)(unsafe.Add(a,_consts[33])))
hT=Fn14713(m,hS)
a=m.M
if hR==hT{goto b3
}
dk=al
dl=dd
b4:hX=int32(*_i8(a,uint32(dk)))
hY=int32(*_i8(a,uint32(dl)))
if hY<hX{goto b5
}
dm= -1
b6:dn=dm
b7:if dn!=0{goto b8
}
do=9582284
b9:c=o
d=do
q:aN= *_i32(a,uint32(l3)+12)
hZ= *_i32(a,uint32(aN)+44)
if hZ==4{goto ca
}
cb:h7= *_i32(a,uint32(l0)+444)
h8=Fn14597(m,l0,93,-1)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
dA= *_i32(a,uint32(l0)+uint32(_consts[28]))
aV=0
if d==aV{p=aV
goto ab
}
ia=int32(*_u8(a,uint32(d)))
if ia==0{p=aV
goto ab
}
dB=1
ib=Fn37997(m,d+dB)
a=m.M
p=ib+dB
ab:T=dA+p
aW= *_i32(a,uint32(l0)+uint32(_consts[34]))
if uint32(T)<uint32(aW){goto ac
}
if aW!=0{goto cc
}
dC=256
cd:y=dC
ce:if uint32(y)<=uint32(T){y=y<<1
goto ce
}
dD= *_i32(a,uint32(l0)+uint32(_consts[35]))
ic= *_i32(a,uint32(l0)+uint32(_consts[36]))
id= *_i32(a,uint32(dD))
ie= *_i32(a,uint32(id)+4)
aX=m.T0[ie].(func(*base.Module,int32,int32,int32)int32)(m,dD,ic,y<<2)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
if aX==0{goto ac
}
dE= *_i32(a,uint32(l0)+uint32(_consts[34]))
dF=(y-dE)<<2
if dF!=0{goto cf
}
cg: *_i32(a,uint32(l0)+uint32(_consts[36]))=aX
*_i32(a,uint32(l0)+uint32(_consts[34]))=y
ac:if p==0{goto ad
}
dG=p&3
dH=dA<<2
dI= *_i32(a,uint32(l0)+uint32(_consts[36]))
dJ=0
if 4<=uint32(p){goto ch
}
a0=dJ
ci:a1=a0+d
a2=dI+(a0<<2+dH)
dL=dG
cj:il=int32(*_i8(a,uint32(a1)))
*_i32(a,uint32(a2))=il
dM=1
dN=dL-dM
if dN!=0{a1=a1+dM
a2=a2+4
dL=dN
goto cj
}
ad: *_i32(a,uint32(l0)+uint32(_consts[28]))=T
im=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
if im==0{A=0
goto ck
}
in=Fn37997(m,9165884)
a=m.M
A=in+1
ck:U=A+T
a3= *_i32(a,uint32(l0)+uint32(_consts[34]))
if uint32(U)<uint32(a3){goto ae
}
if a3!=0{goto cl
}
dO=256
cm:B=dO
cn:if uint32(B)<=uint32(U){B=B<<1
goto cn
}
dP= *_i32(a,uint32(l0)+uint32(_consts[35]))
io= *_i32(a,uint32(l0)+uint32(_consts[36]))
ip= *_i32(a,uint32(dP))
iq= *_i32(a,uint32(ip)+4)
a4=m.T0[iq].(func(*base.Module,int32,int32,int32)int32)(m,dP,io,B<<2)
a=m.M
ir=m.ExcPending
if ir!=0{goto a
}
if a4==0{goto ae
}
dQ= *_i32(a,uint32(l0)+uint32(_consts[34]))
dR=(B-dQ)<<2
if dR!=0{goto co
}
cp: *_i32(a,uint32(l0)+uint32(_consts[36]))=a4
*_i32(a,uint32(l0)+uint32(_consts[34]))=B
ae:if A==0{goto af
}
dS=A&3
dT=T<<2
dU= *_i32(a,uint32(l0)+uint32(_consts[36]))
dV=0
if 4<=uint32(A){goto cq
}
a6=dV
cr:a7=dU+(a6<<2+dT)
a8=a6+9165883
dX=dS
cs:iw=int32(*_i8(a,uint32(a8)))
*_i32(a,uint32(a7))=iw
dY=1
dZ=dX-dY
if dZ!=0{a7=a7+4
a8=a8+dY
dX=dZ
goto cs
}
af: *_i32(a,uint32(l0)+uint32(_consts[28]))=U
a9=0
if c==a9{q=a9
goto ag
}
ix=int32(*_u8(a,uint32(c)))
if ix==0{q=a9
goto ag
}
d0=1
iy=Fn37997(m,c+d0)
a=m.M
q=iy+d0
ag:ao=q+U
ba= *_i32(a,uint32(l0)+uint32(_consts[34]))
if uint32(ao)<uint32(ba){goto ah
}
if ba!=0{goto ct
}
d1=256
cu:E=d1
cv:if uint32(E)<=uint32(ao){E=E<<1
goto cv
}
d2= *_i32(a,uint32(l0)+uint32(_consts[35]))
iz= *_i32(a,uint32(l0)+uint32(_consts[36]))
iA= *_i32(a,uint32(d2))
iB= *_i32(a,uint32(iA)+4)
bb=m.T0[iB].(func(*base.Module,int32,int32,int32)int32)(m,d2,iz,E<<2)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
if bb==0{goto ah
}
d3= *_i32(a,uint32(l0)+uint32(_consts[34]))
d4=(E-d3)<<2
if d4!=0{goto cw
}
cx: *_i32(a,uint32(l0)+uint32(_consts[36]))=bb
*_i32(a,uint32(l0)+uint32(_consts[34]))=E
ah:if q==0{goto ai
}
d5=q&3
d6=U<<2
d7= *_i32(a,uint32(l0)+uint32(_consts[36]))
d8=0
if 4<=uint32(q){goto cy
}
be=d8
cz:bf=be+c
bg=d7+(be<<2+d6)
ea=d5
cA:iH=int32(*_i8(a,uint32(bf)))
*_i32(a,uint32(bg))=iH
eb=1
ec=ea-eb
if ec!=0{bf=bf+eb
bg=bg+4
ea=ec
goto cA
}
ai: *_i32(a,uint32(l0)+uint32(_consts[28]))=ao
if ao==0{goto aj
}
Fn14482(m,l0)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
iJ= *_i32(a,uint32(l0)+420)
if iJ==2{goto aj
}
iK= *_i32(a,uint32(l0)+uint32(_consts[29]))
Fn14471(m,10,iK)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
iM= *_i32(a,uint32(l0)+uint32(_consts[27]))
*_i32(a,uint32(l0)+uint32(_consts[27]))=iM+1
aj:iN= *_i32(a,uint32(l0)+uint32(_consts[30]))
if l2!=iN{goto cB
}
cC:iO=Fn14597(m,l0,93,h7)
a=m.M
iP=m.ExcPending
if iP!=0{goto a
}
bh=d
bi=0
bj=c
ak:ed= *_i32(a,uint32(l3)+12)
if ed==0{goto C
}
ee= -1
j=ed
cD:Fn14484(m,l0,cI|25,l2,j)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
iR= *_i32(a,uint32(l3)+16)
if j!=iR{X=ee
goto F
}
iS= *_i32(a,uint32(l0)+68)
ef= -1
if j==0{goto cE
}
iT= *_i32(a,uint32(j)+44)
eg=base.B2i32(iT==4)
cF:if eg==0{X=ef
goto F
}
aq= *_i32(a,uint32(j)+40)
V= *_i32(a,uint32(j)+36)
if uint32(aq)<=uint32(V){X=ef
goto F
}
eh= *_i32(a,uint32(iS)+84)
bk=aq-1
if uint32(bk)<=uint32(V){goto cG
}
W=bk
cH:iU=int32(*_u8(a,uint32(W+eh)))
ei=iU-9
if 23<uint32(ei){goto al
}
if int32(1)<<(uint(ei)%32)&8388625==0{goto al
}
ej=W-1
if uint32(V)<uint32(ej){W=ej
goto cH
}
bl=V
bm=V+1
am:iV=int32(*_u8(a,uint32(bl+eh)))
if iV!=10{goto cI
}
ek=aq-bm
cJ:X=ek
F:el= *_i32(a,uint32(j)+8)
if el!=0{ee=X
j=el
goto cD
}
if 0<=X{goto C
}
iW= *_i32(a,uint32(l3)+12)
if iW==0{goto C
}
iX= *_i32(a,uint32(l0)+uint32(_consts[28]))
if iX==0{goto an
}
Fn14482(m,l0)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
iZ= *_i32(a,uint32(l0)+420)
if iZ==2{goto an
}
i0= *_i32(a,uint32(l0)+uint32(_consts[29]))
Fn14471(m,10,i0)
a=m.M
i1=m.ExcPending
if i1!=0{goto a
}
i2= *_i32(a,uint32(l0)+uint32(_consts[27]))
*_i32(a,uint32(l0)+uint32(_consts[27]))=i2+1
an:i3= *_i32(a,uint32(l0)+uint32(_consts[30]))
if i3==l2{goto C
}
*_i32(a,uint32(l0)+uint32(_consts[30]))=l2
C:if cJ==0{at=l3
bL=l0
bM=l2
goto ao
}
G=bh
em=bi
H=bj
cK:bn= *_i32(a,uint32(l3)+12)
if em!=0{bN=bn
k=l3
b=l0
R=l2
goto ap
}
if bn==0{bN=bn
k=l3
b=l0
R=l2
goto ap
}
i4= *_i32(a,uint32(l0)+444)
i5=Fn14597(m,l0,93,-1)
a=m.M
i6=m.ExcPending
if i6!=0{goto a
}
en= *_i32(a,uint32(l0)+uint32(_consts[28]))
bo=0
if G==bo{r=bo
goto aq
}
i7=int32(*_u8(a,uint32(G)))
if i7==0{r=bo
goto aq
}
eo=1
i8=Fn37997(m,G+eo)
a=m.M
r=i8+eo
aq:Y=en+r
bp= *_i32(a,uint32(l0)+uint32(_consts[34]))
if uint32(Y)<uint32(bp){goto ar
}
if bp!=0{goto cL
}
ep=256
cM:I=ep
cN:if uint32(I)<=uint32(Y){I=I<<1
goto cN
}
eq= *_i32(a,uint32(l0)+uint32(_consts[35]))
i9= *_i32(a,uint32(l0)+uint32(_consts[36]))
ja= *_i32(a,uint32(eq))
jb= *_i32(a,uint32(ja)+4)
bq=m.T0[jb].(func(*base.Module,int32,int32,int32)int32)(m,eq,i9,I<<2)
a=m.M
jc=m.ExcPending
if jc!=0{goto a
}
if bq==0{goto ar
}
er= *_i32(a,uint32(l0)+uint32(_consts[34]))
es=(I-er)<<2
if es!=0{goto cO
}
cP: *_i32(a,uint32(l0)+uint32(_consts[36]))=bq
*_i32(a,uint32(l0)+uint32(_consts[34]))=I
ar:if r==0{goto as
}
et=r&3
eu=en<<2
ev= *_i32(a,uint32(l0)+uint32(_consts[36]))
ew=0
if 4<=uint32(r){goto cQ
}
bt=ew
cR:bu=bt+G
bv=ev+(bt<<2+eu)
ey=et
cS:jh=int32(*_i8(a,uint32(bu)))
*_i32(a,uint32(bv))=jh
ez=1
eA=ey-ez
if eA!=0{bu=bu+ez
bv=bv+4
ey=eA
goto cS
}
as: *_i32(a,uint32(l0)+uint32(_consts[28]))=Y
ji=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if ji==0{K=0
goto cT
}
jj=Fn37997(m,9357597)
a=m.M
K=jj+1
cT:Z=K+Y
bw= *_i32(a,uint32(l0)+uint32(_consts[34]))
if uint32(Z)<uint32(bw){goto at
}
if bw!=0{goto cU
}
eB=256
cV:L=eB
cW:if uint32(L)<=uint32(Z){L=L<<1
goto cW
}
eC= *_i32(a,uint32(l0)+uint32(_consts[35]))
jk= *_i32(a,uint32(l0)+uint32(_consts[36]))
jl= *_i32(a,uint32(eC))
jm= *_i32(a,uint32(jl)+4)
bx=m.T0[jm].(func(*base.Module,int32,int32,int32)int32)(m,eC,jk,L<<2)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
if bx==0{goto at
}
eD= *_i32(a,uint32(l0)+uint32(_consts[34]))
eE=(L-eD)<<2
if eE!=0{goto cX
}
cY: *_i32(a,uint32(l0)+uint32(_consts[36]))=bx
*_i32(a,uint32(l0)+uint32(_consts[34]))=L
at:if K==0{goto au
}
eF=K&3
eG=Y<<2
eH= *_i32(a,uint32(l0)+uint32(_consts[36]))
eI=0
if 4<=uint32(K){goto cZ
}
bz=eI
c0:bA=eH+(bz<<2+eG)
bB=bz+9357596
eK=eF
c1:js=int32(*_i8(a,uint32(bB)))
*_i32(a,uint32(bA))=js
eL=1
eM=eK-eL
if eM!=0{bA=bA+4
bB=bB+eL
eK=eM
goto c1
}
au: *_i32(a,uint32(l0)+uint32(_consts[28]))=Z
bC=0
if H==bC{s=bC
goto av
}
jt=int32(*_u8(a,uint32(H)))
if jt==0{s=bC
goto av
}
eN=1
ju=Fn37997(m,H+eN)
a=m.M
s=ju+eN
av:bD=s+Z
bE= *_i32(a,uint32(l0)+uint32(_consts[34]))
if uint32(bD)<uint32(bE){goto aw
}
if bE!=0{goto c2
}
eO=256
c3:P=eO
c4:if uint32(P)<=uint32(bD){P=P<<1
goto c4
}
eP= *_i32(a,uint32(l0)+uint32(_consts[35]))
jv= *_i32(a,uint32(l0)+uint32(_consts[36]))
jw= *_i32(a,uint32(eP))
jx= *_i32(a,uint32(jw)+4)
bF=m.T0[jx].(func(*base.Module,int32,int32,int32)int32)(m,eP,jv,P<<2)
a=m.M
jy=m.ExcPending
if jy!=0{goto a
}
if bF==0{goto aw
}
eQ= *_i32(a,uint32(l0)+uint32(_consts[34]))
eR=(P-eQ)<<2
if eR!=0{goto c5
}
c6: *_i32(a,uint32(l0)+uint32(_consts[36]))=bF
*_i32(a,uint32(l0)+uint32(_consts[34]))=P
aw:if s==0{goto ax
}
eS=s&3
eT=Z<<2
eU= *_i32(a,uint32(l0)+uint32(_consts[36]))
eV=0
if 4<=uint32(s){goto c7
}
bI=eV
c8:bJ=bI+H
bK=eU+(bI<<2+eT)
eX=eS
c9:jD=int32(*_i8(a,uint32(bJ)))
*_i32(a,uint32(bK))=jD
eY=1
eZ=eX-eY
if eZ!=0{bJ=bJ+eY
bK=bK+4
eX=eZ
goto c9
}
ax: *_i32(a,uint32(l0)+uint32(_consts[28]))=bD
jE=Fn14597(m,l0,93,i4)
a=m.M
jF=m.ExcPending
if jF!=0{goto a
}
jG= *_i32(a,uint32(l0)+uint32(_consts[28]))
if jG==0{goto ay
}
Fn14482(m,l0)
a=m.M
jH=m.ExcPending
if jH!=0{goto a
}
jI= *_i32(a,uint32(l0)+420)
if jI==2{goto ay
}
jJ= *_i32(a,uint32(l0)+uint32(_consts[29]))
Fn14471(m,10,jJ)
a=m.M
jK=m.ExcPending
if jK!=0{goto a
}
jL= *_i32(a,uint32(l0)+uint32(_consts[27]))
*_i32(a,uint32(l0)+uint32(_consts[27]))=jL+1
ay:jM= *_i32(a,uint32(l0)+uint32(_consts[30]))
if jM==l2{at=l3
bL=l0
bM=l2
goto ao
}
*_i32(a,uint32(l0)+uint32(_consts[30]))=l2
at=l3
bL=l0
bM=l2
ao:jN= *_i32(a,uint32(at)+12)
bN=jN
k=at
b=bL
R=bM
ap:if bN==0{goto az
}
jO= *_i32(a,uint32(b)+uint32(_consts[30]))
if jO==R{goto az
}
*_i32(a,uint32(b)+uint32(_consts[30]))=R
az:Fn14498(m,b,k)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
jQ= *_i32(a,uint32(b)+220)
if jQ!=0{goto t
}
jR= *_i32(a,uint32(k)+8)
if jR==0{goto t
}
bO=0
if k==bO{bP=bO
goto aA
}
e0= *_i32(a,uint32(k)+28)
if e0==0{bP=bO
goto aA
}
jS= *_i32(a,uint32(e0)+16)
bP=base.B2i32(jS&16!=0)
aA:if bP!=0{goto t
}
if k==0{goto da
}
jT= *_i32(a,uint32(k)+44)
e1=base.B2i32(jT==4)
db:if e1!=0{goto t
}
jU= *_i32(a,uint32(b)+uint32(_consts[28]))
if jU!=0{goto dc
}
dd:jW= *_i32(a,uint32(b)+420)
if jW!=2{goto de
}
df:j0= *_i32(a,uint32(b)+uint32(_consts[30]))
if j0==R{goto t
}
*_i32(a,uint32(b)+uint32(_consts[30]))=R
t:goto b
O:g2= *_i32(a,uint32(l0)+420)
Fn14495(m,l0,l2)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
if g2!=1{goto G
}
cF= *_i32(a,uint32(l3))
if cF==0{goto G
}
g4= *_i32(a,uint32(cF)+12)
if g4==l3{goto G
}
Fn14496(m,l0,l2)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
G:Fn14497(m,l0,l1|8,l2,l3)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
cG= *_i32(a,uint32(l3)+12)
if cG!=0{goto dg
}
dh:Fn14498(m,l0,l3)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
g9= *_i32(a,uint32(l0)+220)
if g9!=0{goto c
}
ha= *_i32(a,uint32(l3)+8)
if ha!=0{goto o
}
goto c
dg:aF=cG
di:Fn14484(m,l0,l1|9,0,aF)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
cH= *_i32(a,uint32(aF)+8)
if cH!=0{aF=cH
goto di
}
goto dh
dj:hc= *_i32(a,uint32(l0)+uint32(_consts[28]))
if hc!=0{goto dk
}
dl:he= *_i32(a,uint32(l0)+420)
if he!=2{goto dm
}
dn:hi= *_i32(a,uint32(l0)+uint32(_consts[30]))
if hi==l2{goto Y
}
*_i32(a,uint32(l0)+uint32(_consts[30]))=l2
goto Y
bF:hb= *_i32(a,uint32(cK))
if hb==46{goto dj
}
goto bG
dk:Fn14482(m,l0)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
goto dl
dm:hf= *_i32(a,uint32(l0)+uint32(_consts[29]))
Fn14471(m,10,hf)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
hh= *_i32(a,uint32(l0)+uint32(_consts[27]))
*_i32(a,uint32(l0)+uint32(_consts[27]))=hh+1
goto dn
bH: *_i32(a,uint32(l0)+uint32(_consts[30]))=l2
goto bI
bJ:Fn14482(m,l0)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
goto bK
bL:hv= *_i32(a,uint32(l0)+uint32(_consts[29]))
Fn14471(m,10,hv)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
hx= *_i32(a,uint32(l0)+uint32(_consts[27]))
*_i32(a,uint32(l0)+uint32(_consts[27]))=hx+1
goto bM
bN:cM=9844351
bh=cM
bi=ag
bj=cM
goto ak
bO:cN=9844351
G=cN
em=ag
H=cN
goto cK
bP:ai=cO
do:cP= *_i32(a,uint32(ai)+4)
if cP==0{goto dp
}
hA= *_i32(a,uint32(cP))
if hA==153{S=ai
goto bR
}
dp:cQ= *_i32(a,uint32(ai))
if cQ!=0{ai=cQ
goto do
}
goto bQ
bS:cT=aj
cU=cR
cV=cS
dq:if cV&255==0{goto dr
}
cW=1
aH=cT+cW
cX=int32(*_i8(a,uint32(aH)))
hE=Fn14713(m,cX)
a=m.M
aI=cU+cW
hF=int32(*_i8(a,uint32(aI)))
hG=Fn14713(m,hF)
a=m.M
if hE==hG{cT=aH
cU=aI
cV=cX
goto dq
}
cY=aH
cZ=aI
goto bT
dr:c1=0
goto bW
bU:c0=1
goto bV
bX:c4=ak
c5=c2
c6=c3
ds:if c6&255==0{goto dt
}
c7=1
aJ=c4+c7
c8=int32(*_i8(a,uint32(aJ)))
hM=Fn14713(m,c8)
a=m.M
aK=c5+c7
hN=int32(*_i8(a,uint32(aK)))
hO=Fn14713(m,hN)
a=m.M
if hM==hO{c4=aJ
c5=aK
c6=c8
goto ds
}
c9=aJ
da=aK
goto bY
dt:dc=0
goto b1
bZ:db=1
goto b0
b2:c=9440397
d=9511179
goto q
b3:df=al
dg=dd
dh=de
du:if dh&255==0{goto dv
}
di=1
aL=df+di
dj=int32(*_i8(a,uint32(aL)))
hU=Fn14713(m,dj)
a=m.M
aM=dg+di
hV=int32(*_i8(a,uint32(aM)))
hW=Fn14713(m,hV)
a=m.M
if hU==hW{df=aL
dg=aM
dh=dj
goto du
}
dk=aL
dl=aM
goto b4
dv:dn=0
goto b7
b5:dm=1
goto b6
b8:do=9844351
goto b9
ca:dp=1
dq= *_i32(a,uint32(aN)+36)
h0= *_i32(a,uint32(l0)+68)
h1= *_i32(a,uint32(h0)+84)
aO=dq+h1
h2= *_i32(a,uint32(aN)+40)
h3=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
if h3!=0{goto dw
}
am=0
dx:dr=h2-dq+dp-am
if dr<0{x=ag
goto u
}
ds=1
aP=aO+ds
aQ=ag
dy:w=aO+aQ
if base.B2i32(aO==0)==0{goto dz
}
if w==9165883{x=w
goto u
}
dA:dy=1
dz=aQ+dy
if dz!=dr+ds{aP=aP+dy
aQ=dz
goto dy
}
x=0
u:if x!=0{bh=d
bi=dp
bj=c
goto ak
}
goto cb
dw:h4=Fn37997(m,9165884)
a=m.M
am=h4+1
goto dx
dz:dt=int32(*_u8(a,uint32(w)))
h5=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
if dt==h5{goto dB
}
dx=am
dC:if dx==0{x=w
goto u
}
goto dA
dB:aR=am
aS=aP
aT=9165884
du=dt
dD:if du==0{x=w
goto u
}
if aR==0{x=w
goto u
}
aU=1
dv=aR-aU
h6=int32(*_u8(a,uint32(aT)))
dw=int32(*_u8(a,uint32(aS)))
if dw==h6{aR=dv
aS=aS+aU
aT=aT+aU
du=dw
goto dD
}
dx=dv
goto dC
cc:dC=aW
goto cd
cf:base.MemoryFill(m,aX+dE<<2,int32(0),dF)
goto cg
ch:z=dH+dI
aY=dJ
dE:an=aY+d
ih=int32(*_i8(a,uint32(an)))
*_i32(a,uint32(z))=ih
dK=4
ii=int32(*_i8(a,uint32(an+1)))
*_i32(a,uint32(z+dK))=ii
ij=int32(*_i8(a,uint32(an+2)))
*_i32(a,uint32(z+8))=ij
ik=int32(*_i8(a,uint32(an+3)))
*_i32(a,uint32(z+12))=ik
aZ=aY+dK
if p&-4!=aZ{z=z+16
aY=aZ
goto dE
}
if dG==0{goto ad
}
a0=aZ
goto ci
cl:dO=a3
goto cm
co:base.MemoryFill(m,a4+dQ<<2,int32(0),dR)
goto cp
cq:C=dT+dU
D=dV
dF:is=int32(*_i8(a,uint32(D)+uint32(_consts[39])))
*_i32(a,uint32(C+12))=is
it=int32(*_i8(a,uint32(D)+uint32(_consts[40])))
*_i32(a,uint32(C+8))=it
dW=4
iu=int32(*_i8(a,uint32(D)+uint32(_consts[41])))
*_i32(a,uint32(C+dW))=iu
iv=int32(*_i8(a,uint32(D)+uint32(_consts[37])))
*_i32(a,uint32(C))=iv
a5=D+dW
if A&-4!=a5{C=C+16
D=a5
goto dF
}
if dS==0{goto af
}
a6=a5
goto cr
ct:d1=ba
goto cu
cw:base.MemoryFill(m,bb+d3<<2,int32(0),d4)
goto cx
cy:F=d6+d7
bc=d8
dG:ap=bc+c
iD=int32(*_i8(a,uint32(ap)))
*_i32(a,uint32(F))=iD
iE=int32(*_i8(a,uint32(ap+3)))
*_i32(a,uint32(F+12))=iE
iF=int32(*_i8(a,uint32(ap+2)))
*_i32(a,uint32(F+8))=iF
d9=4
iG=int32(*_i8(a,uint32(ap+1)))
*_i32(a,uint32(F+d9))=iG
bd=bc+d9
if q&-4!=bd{F=F+16
bc=bd
goto dG
}
if d5==0{goto ai
}
be=bd
goto cz
cB: *_i32(a,uint32(l0)+uint32(_consts[30]))=l2
goto cC
cE:eg=0
goto cF
cG:bl=bk
bm=aq
goto am
al:bl=W
bm=W+1
goto am
cI:ek= -1
goto cJ
cL:ep=bp
goto cM
cO:base.MemoryFill(m,bq+er<<2,int32(0),es)
goto cP
cQ:J=eu+ev
br=ew
dH:ar=br+G
jd=int32(*_i8(a,uint32(ar)))
*_i32(a,uint32(J))=jd
ex=4
je=int32(*_i8(a,uint32(ar+1)))
*_i32(a,uint32(J+ex))=je
jf=int32(*_i8(a,uint32(ar+2)))
*_i32(a,uint32(J+8))=jf
jg=int32(*_i8(a,uint32(ar+3)))
*_i32(a,uint32(J+12))=jg
bs=br+ex
if r&-4!=bs{J=J+16
br=bs
goto dH
}
if et==0{goto as
}
bt=bs
goto cR
cU:eB=bw
goto cV
cX:base.MemoryFill(m,bx+eD<<2,int32(0),eE)
goto cY
cZ:N=eH+eG
O=eI
dI:jo=int32(*_i8(a,uint32(O)+uint32(_consts[42])))
*_i32(a,uint32(N+12))=jo
jp=int32(*_i8(a,uint32(O)+uint32(_consts[43])))
*_i32(a,uint32(N+8))=jp
eJ=4
jq=int32(*_i8(a,uint32(O)+uint32(_consts[44])))
*_i32(a,uint32(N+eJ))=jq
jr=int32(*_i8(a,uint32(O)+uint32(_consts[38])))
*_i32(a,uint32(N))=jr
by=O+eJ
if K&-4!=by{N=N+16
O=by
goto dI
}
if eF==0{goto au
}
bz=by
goto c0
c2:eO=bE
goto c3
c5:base.MemoryFill(m,bF+eQ<<2,int32(0),eR)
goto c6
c7:Q=eU+eT
bG=eV
dJ:as=bG+H
jz=int32(*_i8(a,uint32(as)))
*_i32(a,uint32(Q))=jz
eW=4
jA=int32(*_i8(a,uint32(as+1)))
*_i32(a,uint32(Q+eW))=jA
jB=int32(*_i8(a,uint32(as+2)))
*_i32(a,uint32(Q+8))=jB
jC=int32(*_i8(a,uint32(as+3)))
*_i32(a,uint32(Q+12))=jC
bH=bG+eW
if s&-4!=bH{Q=Q+16
bG=bH
goto dJ
}
if eS==0{goto ax
}
bI=bH
goto c8
da:e1=0
goto db
dc:Fn14482(m,b)
a=m.M
jV=m.ExcPending
if jV!=0{goto a
}
goto dd
de:jX= *_i32(a,uint32(b)+uint32(_consts[29]))
Fn14471(m,10,jX)
a=m.M
jY=m.ExcPending
if jY!=0{goto a
}
jZ= *_i32(a,uint32(b)+uint32(_consts[27]))
*_i32(a,uint32(b)+uint32(_consts[27]))=jZ+1
goto df
bk:j2= *_i32(a,uint32(l0)+264)
if j2==0{goto H
}
e3= *_i32(a,uint32(l3)+28)
if e3==0{goto H
}
j3= *_i32(a,uint32(e3))
if j3!=70{goto H
}
e4= *_i32(a,uint32(l3)+12)
if e4==0{goto c
}
bS=e4
dK:Fn14484(m,l0,l1|8,l2,bS)
a=m.M
j4=m.ExcPending
if j4!=0{goto a
}
e5= *_i32(a,uint32(bS)+8)
if e5!=0{bS=e5
goto dK
}
goto c
H:Fn14497(m,l0,l1,l2,l3)
a=m.M
j5=m.ExcPending
if j5!=0{goto a
}
e6= *_i32(a,uint32(l0)+220)
if e6==0{goto dL
}
e7= *_i32(a,uint32(l3)+28)
if e7==0{goto aB
}
j6= *_i32(a,uint32(e7))
if j6!=110{goto aB
}
e=0
g:if e!=0{goto dM
}
fi= *_i32(a,uint32(l3)+12)
if fi!=0{goto dN
}
dO:Fn14498(m,l0,l3)
a=m.M
kl=m.ExcPending
if kl!=0{goto a
}
goto b
dL:e=0
goto g
aB:if e6!=2{goto i
}
j7= *_i32(a,uint32(l3)+12)
if j7==0{goto aC
}
j8=Fn14581(m,l3,262144)
a=m.M
if j8==0{goto aC
}
e8= *_i32(a,uint32(l3)+12)
if e8==0{goto dP
}
bT=e8
dQ:j9=Fn14581(m,bT,8)
a=m.M
if j9!=0{goto dR
}
e9= *_i32(a,uint32(bT)+8)
if e9!=0{bT=e9
goto dQ
}
e=0
goto g
v:e=aa
goto g
i:fd=1
kc=Fn14581(m,l3,3072)
a=m.M
if kc!=0{aa=fd
goto v
}
fe= *_i32(a,uint32(l3)+28)
if fe!=0{goto dS
}
dT:ke=Fn14581(m,l3,16)
a=m.M
if ke!=0{aa=0
goto v
}
kf= *_i32(a,uint32(l3)+12)
aa=base.B2i32(kf!=0)
goto v
aC:ka=Fn14581(m,l3,16384)
a=m.M
if ka!=0{goto dU
}
fa= *_i32(a,uint32(l3)+28)
if fa==0{goto i
}
bU= *_i32(a,uint32(fa))
switch bU-30{case 0:goto dV
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17:goto i
case 18:aa=0
goto v
default:}
if bU==80{goto dW
}
if bU!=114{goto i
}
e=0
goto g
dP:e=0
goto g
dR:e=1
goto g
dU:e=0
goto g
dV:fb= *_i32(a,uint32(l3)+16)
if fb==0{goto i
}
fc= *_i32(a,uint32(fb)+28)
if fc==0{goto i
}
kb= *_i32(a,uint32(fc))
if kb!=52{goto i
}
e=0
goto g
dW:e=0
goto g
dS:kd= *_i32(a,uint32(fe))
if kd==64{aa=fd
goto v
}
goto dT
dM:ff=l2+ax
Fn14495(m,l0,ff)
a=m.M
kg=m.ExcPending
if kg!=0{goto a
}
fg= *_i32(a,uint32(l3)+12)
if fg!=0{goto dX
}
dY:Fn14495(m,l0,l2)
a=m.M
ki=m.ExcPending
if ki!=0{goto a
}
Fn14498(m,l0,l3)
a=m.M
kj=m.ExcPending
if kj!=0{goto a
}
goto b
dX:bV=fg
dZ:Fn14484(m,l0,l1,ff,bV)
a=m.M
kh=m.ExcPending
if kh!=0{goto a
}
fh= *_i32(a,uint32(bV)+8)
if fh!=0{bV=fh
goto dZ
}
goto dY
dN:bW=fi
d0:Fn14484(m,l0,l1,l2,bW)
a=m.M
kk=m.ExcPending
if kk!=0{goto a
}
fj= *_i32(a,uint32(bW)+8)
if fj!=0{bW=fj
goto d0
}
goto dO
bl:kn= *_i32(a,uint32(fm))
if kn==48{goto B
}
goto bm
bn:f=0
goto d
Q:if fn!=2{goto j
}
kq= *_i32(a,uint32(l3)+12)
if kq==0{goto aD
}
kr=Fn14581(m,l3,262144)
a=m.M
if kr==0{goto aD
}
fp= *_i32(a,uint32(l3)+12)
if fp==0{goto d1
}
bX=fp
d2:ks=Fn14581(m,bX,8)
a=m.M
if ks!=0{goto d3
}
fq= *_i32(a,uint32(bX)+8)
if fq!=0{bX=fq
goto d2
}
f=0
goto d
w:f=ac
goto d
j:fu=1
kv=Fn14581(m,l3,3072)
a=m.M
if kv!=0{ac=fu
goto w
}
fv= *_i32(a,uint32(l3)+28)
if fv!=0{goto d4
}
d5:kx=Fn14581(m,l3,16)
a=m.M
if kx!=0{ac=0
goto w
}
ky= *_i32(a,uint32(l3)+12)
ac=base.B2i32(ky!=0)
goto w
aD:kt=Fn14581(m,l3,16384)
a=m.M
if kt!=0{goto d6
}
fr= *_i32(a,uint32(l3)+28)
if fr==0{goto j
}
bY= *_i32(a,uint32(fr))
switch bY-30{case 0:goto d7
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17:goto j
case 18:ac=0
goto w
default:}
if bY==80{goto d8
}
if bY!=114{goto j
}
f=0
goto d
d1:f=0
goto d
d3:f=1
goto d
d6:f=0
goto d
d7:fs= *_i32(a,uint32(l3)+16)
if fs==0{goto j
}
ft= *_i32(a,uint32(fs)+28)
if ft==0{goto j
}
ku= *_i32(a,uint32(ft))
if ku!=52{goto j
}
f=0
goto d
d8:f=0
goto d
d4:kw= *_i32(a,uint32(fv))
if kw==64{ac=fu
goto w
}
goto d5
bo:fw=ax
goto bp
bq:fO=0
fP= *_i32(a,uint32(l0)+220)
if fP==fO{goto d9
}
fQ= *_i32(a,uint32(l3)+28)
if fQ==0{goto aE
}
kV= *_i32(a,uint32(fQ))
if kV!=110{goto aE
}
h=0
h:if h!=0{goto ea
}
fY=fO
eb:t=l-fY
goto r
br:g=0
goto e
T:if fy!=2{goto k
}
kE= *_i32(a,uint32(l3)+12)
if kE==0{goto aF
}
kF=Fn14581(m,l3,262144)
a=m.M
if kF==0{goto aF
}
fA= *_i32(a,uint32(l3)+12)
if fA==0{goto ec
}
b1=fA
ed:kG=Fn14581(m,b1,8)
a=m.M
if kG!=0{goto ee
}
fB= *_i32(a,uint32(b1)+8)
if fB!=0{b1=fB
goto ed
}
g=0
goto e
x:g=ad
goto e
k:fF=1
kJ=Fn14581(m,l3,3072)
a=m.M
if kJ!=0{ad=fF
goto x
}
fG= *_i32(a,uint32(l3)+28)
if fG!=0{goto ef
}
eg:kL=Fn14581(m,l3,16)
a=m.M
if kL!=0{ad=0
goto x
}
kM= *_i32(a,uint32(l3)+12)
ad=base.B2i32(kM!=0)
goto x
aF:kH=Fn14581(m,l3,16384)
a=m.M
if kH!=0{goto eh
}
fC= *_i32(a,uint32(l3)+28)
if fC==0{goto k
}
b2= *_i32(a,uint32(fC))
switch b2-30{case 0:goto ei
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17:goto k
case 18:ad=0
goto x
default:}
if b2==80{goto ej
}
if b2!=114{goto k
}
g=0
goto e
ec:g=0
goto e
ee:g=1
goto e
eh:g=0
goto e
ei:fD= *_i32(a,uint32(l3)+16)
if fD==0{goto k
}
fE= *_i32(a,uint32(fD)+28)
if fE==0{goto k
}
kI= *_i32(a,uint32(fE))
if kI!=52{goto k
}
g=0
goto e
ej:g=0
goto e
ef:kK= *_i32(a,uint32(fG))
if kK==64{ad=fF
goto x
}
goto eg
bs:fH= *_i32(a,uint32(l3)+28)
if fH==0{goto aG
}
kN= *_i32(a,uint32(fH))
if kN!=61{goto aG
}
fI= *_i32(a,uint32(l3)+12)
if fI==0{goto ek
}
kO= *_i32(a,uint32(fI)+44)
fJ=base.B2i32(kO==4)
el:if fJ!=0{t=l
goto r
}
aG:Fn14495(m,l0,l)
a=m.M
kP=m.ExcPending
if kP!=0{goto a
}
t=l
goto r
ek:fJ=0
goto el
bt:kR= *_i32(a,uint32(fL))
if kR==72{goto D
}
goto bu
d9:h=0
goto h
aE:if fP!=2{goto l
}
kW= *_i32(a,uint32(l3)+12)
if kW==0{goto aH
}
kX=Fn14581(m,l3,262144)
a=m.M
if kX==0{goto aH
}
fR= *_i32(a,uint32(l3)+12)
if fR==0{goto em
}
b7=fR
en:kY=Fn14581(m,b7,8)
a=m.M
if kY!=0{goto eo
}
fS= *_i32(a,uint32(b7)+8)
if fS!=0{b7=fS
goto en
}
h=0
goto h
y:h=ae
goto h
l:fW=1
k1=Fn14581(m,l3,3072)
a=m.M
if k1!=0{ae=fW
goto y
}
fX= *_i32(a,uint32(l3)+28)
if fX!=0{goto ep
}
eq:k3=Fn14581(m,l3,16)
a=m.M
if k3!=0{ae=0
goto y
}
k4= *_i32(a,uint32(l3)+12)
ae=base.B2i32(k4!=0)
goto y
aH:kZ=Fn14581(m,l3,16384)
a=m.M
if kZ!=0{goto er
}
fT= *_i32(a,uint32(l3)+28)
if fT==0{goto l
}
b8= *_i32(a,uint32(fT))
switch b8-30{case 0:goto es
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17:goto l
case 18:ae=0
goto y
default:}
if b8==80{goto et
}
if b8!=114{goto l
}
h=0
goto h
em:h=0
goto h
eo:h=1
goto h
er:h=0
goto h
es:fU= *_i32(a,uint32(l3)+16)
if fU==0{goto l
}
fV= *_i32(a,uint32(fU)+28)
if fV==0{goto l
}
k0= *_i32(a,uint32(fV))
if k0!=52{goto l
}
h=0
goto h
et:h=0
goto h
ep:k2= *_i32(a,uint32(fX))
if k2==64{ae=fW
goto y
}
goto eq
ea:fY=ax
goto eb
bv:b9=0
ca=fZ
av=b9
u=ca
eu:if av==0{goto z
}
if fk!=0{goto z
}
if av==0{goto ev
}
k5= *_i32(a,uint32(av)+44)
f0=base.B2i32(k5==4)
ew:if f0==0{goto z
}
k6= *_i32(a,uint32(u)+28)
if k6==0{goto z
}
cb=0
if u==cb{cc=cb
goto aI
}
f1= *_i32(a,uint32(u)+28)
if f1==0{cc=cb
goto aI
}
k7= *_i32(a,uint32(f1)+16)
cc=base.B2i32(k7&16!=0)
aI:if cc!=0{goto z
}
Fn14496(m,l0,t)
a=m.M
k8=m.ExcPending
if k8!=0{goto a
}
z:Fn14484(m,l0,l1,t,u)
a=m.M
k9=m.ExcPending
if k9!=0{goto a
}
f2= *_i32(a,uint32(u)+8)
if f2!=0{b9=u
ca=f2
av=b9
u=ca
goto eu
}
goto bw
ev:f0=0
goto ew
aJ:Fn14496(m,l0,l2)
a=m.M
lx=m.ExcPending
if lx!=0{goto a
}
Fn14498(m,l0,l3)
a=m.M
ly=m.ExcPending
if ly!=0{goto a
}
goto p
ex:lw= *_i32(a,uint32(l0)+uint32(_consts[30]))
if lw==l2{goto p
}
*_i32(a,uint32(l0)+uint32(_consts[30]))=l2
goto p
I:if ab!=1{goto aK
}
gi= *_i32(a,uint32(l3)+12)
if gi==0{goto aJ
}
aw=gi
ey:if aw==0{goto ez
}
lu= *_i32(a,uint32(aw)+44)
gj=base.B2i32(lu==4)
eA:if gj!=0{goto aK
}
gk= *_i32(a,uint32(aw)+8)
if gk!=0{aw=gk
goto ey
}
goto aJ
eB:cl=0
if l3==cl{cm=cl
goto aL
}
gh= *_i32(a,uint32(l3)+28)
if gh==0{cm=cl
goto aL
}
lt= *_i32(a,uint32(gh)+16)
cm=base.B2i32(lt&32768!=0)
aL:if cm!=0{goto ex
}
goto I
bx:i=0
goto f
W:if f3!=2{goto m
}
lb= *_i32(a,uint32(l3)+12)
if lb==0{goto aM
}
lc=Fn14581(m,l3,262144)
a=m.M
if lc==0{goto aM
}
f5= *_i32(a,uint32(l3)+12)
if f5==0{goto eC
}
cd=f5
eD:ld=Fn14581(m,cd,8)
a=m.M
if ld!=0{goto eE
}
f6= *_i32(a,uint32(cd)+8)
if f6!=0{cd=f6
goto eD
}
i=0
goto f
A:i=af
goto f
m:ga=1
lg=Fn14581(m,l3,3072)
a=m.M
if lg!=0{af=ga
goto A
}
gb= *_i32(a,uint32(l3)+28)
if gb!=0{goto eF
}
eG:li=Fn14581(m,l3,16)
a=m.M
if li!=0{af=0
goto A
}
lj= *_i32(a,uint32(l3)+12)
af=base.B2i32(lj!=0)
goto A
aM:le=Fn14581(m,l3,16384)
a=m.M
if le!=0{goto eH
}
f7= *_i32(a,uint32(l3)+28)
if f7==0{goto m
}
ce= *_i32(a,uint32(f7))
switch ce-30{case 0:goto eI
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17:goto m
case 18:af=0
goto A
default:}
if ce==80{goto eJ
}
if ce!=114{goto m
}
i=0
goto f
eC:i=0
goto f
eE:i=1
goto f
eH:i=0
goto f
eI:f8= *_i32(a,uint32(l3)+16)
if f8==0{goto m
}
f9= *_i32(a,uint32(f8)+28)
if f9==0{goto m
}
lf= *_i32(a,uint32(f9))
if lf!=52{goto m
}
i=0
goto f
eJ:i=0
goto f
eF:lh= *_i32(a,uint32(gb))
if lh==64{af=ga
goto A
}
goto eG
by:if au!=0{goto eB
}
cf=0
if l3==cf{cg=cf
goto aN
}
gc= *_i32(a,uint32(l3)+28)
if gc==0{cg=cf
goto aN
}
lk= *_i32(a,uint32(gc)+16)
cg=base.B2i32(lk&2!=0)
aN:if cg!=0{goto J
}
gd= *_i32(a,uint32(l3)+28)
if gd!=0{goto eK
}
eL:ch=0
if l3==ch{ci=ch
goto aO
}
ge= *_i32(a,uint32(l3)+28)
if ge==0{ci=ch
goto aO
}
lm= *_i32(a,uint32(ge)+16)
ci=base.B2i32(lm&4!=0)
aO:if ci==0{goto I
}
gf= *_i32(a,uint32(l3)+28)
if gf==0{goto J
}
ln= *_i32(a,uint32(gf))
if ln==114{goto I
}
J:Fn14495(m,l0,l2)
a=m.M
lo=m.ExcPending
if lo!=0{goto a
}
Fn14498(m,l0,l3)
a=m.M
lp=m.ExcPending
if lp!=0{goto a
}
goto p
eK:ll= *_i32(a,uint32(gd))
if ll==72{goto J
}
goto eL
bz:cj=0
if l3==cj{ck=cj
goto aP
}
gg= *_i32(a,uint32(l3)+28)
if gg==0{ck=cj
goto aP
}
lr= *_i32(a,uint32(gg)+16)
ck=base.B2i32(lr&32768!=0)
aP:if ck!=0{goto p
}
goto bA
aK:Fn14498(m,l0,l3)
a=m.M
lv=m.ExcPending
if lv!=0{goto a
}
goto p
ez:gj=0
goto eA
E:lA= *_i32(a,uint32(l3)+8)
if lA==0{goto c
}
cn=0
if l3==cn{co=cn
goto aQ
}
gm= *_i32(a,uint32(l3)+28)
if gm==0{co=cn
goto aQ
}
lB= *_i32(a,uint32(gm)+16)
co=base.B2i32(lB&232!=0)
aQ:if co==0{goto c
}
goto o
bB:if ab!=1{goto o
}
goto E
goto E
}
func Fn15834(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,W,X,Y,g,y,z,h,Z,A,l,B,n,o,p,C int32
var D,E,c,F,i,G,H,aa,ab,ac,d,ad,I,ae,J,af int32
var K,ag,ah,b,ai,aj,L,N,q,r,O,s,ak,t,al,P int32
var am,Q,an,ao,ap,aq,ar,u,as,R,at,S,au,av,aw,j int32
var T,ax,U,v,w,V,x,e int32
var k int64
f=0
W=m.G0
X=m.G4
if W-X<65536{goto h
}
Y=m.G0
g=Y-80
m.G0=g
if l1==0{goto i
}
B= *_i32(a,uint32(l1)+44)
if B==0{goto j
}
n=g
o=f
p=B
k:if uint32(o)<=19{goto l
}
m:C=o+1
D= *_i32(a,uint32(p)+24)
if D!=0{n=n+4
o=C
p=D
goto k
}
E=C
n:c=E
F=0
o:i= *_i32(a,uint32(l0)+68)
if i==0{goto c
}
G= *_i32(a,uint32(i))
if G<=0{goto c
}
H=G-1
*_i32(a,uint32(i))=H
aa= *_i32(a,uint32(i)+8)
ab= *_i32(a,uint32(aa+H<<2))
b=ab
p: *_i64(a,uint32(b)+20)=0
if l1==0{goto q
}
aj= *_i32(a,uint32(l1)+12)
L=aj
N=l1
r:q=0
*_i32(a,uint32(b)+8)=q
*_i32(a,uint32(b)+4)=L
*_i32(a,uint32(b))=N
if c==q{x=q
goto d
}
r= *_i32(a,uint32(b)+28)
if r==0{goto s
}
aq= *_i32(a,uint32(b)+12)
if c<=aq{j=r
goto e
}
ar= *(*int32)(unsafe.Add(a,_consts[45]))
u=m.T0[ar].(func(*base.Module,int32,int32)int32)(m,r,c<<2)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if u==0{goto t
}
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+28)=u
j=u
e: *_i32(a,uint32(b)+8)=c
if uint32(c)<=19{goto u
}
U= *_i32(a,uint32(l1)+44)
if U!=0{goto v
}
f:x=c
d: *_i32(a,uint32(b)+16)=x
e=b
b:m.G0=g+80
return e
h:base.Wasm_trap_unreachable()
for{}
i:y= *_i32(a,uint32(l0)+24)
if y==0{goto g
}
z= *_i32(a,uint32(y)+12)
if z==0{goto g
}
h=z
w:Z= *_i32(a,uint32(h)+4)
if Z==1{goto x
}
A= *_i32(a,uint32(h)+24)
if A!=0{h=A
goto w
}
g:l=0
y:if l==0{e=f
goto b
}
c=f
F=l
goto o
x:l=h
goto y
j:E=f
goto n
l: *_i32(a,uint32(n))=p
goto m
c:ac= *(*int32)(unsafe.Add(a,_consts[46]))
d=m.T0[ac].(func(*base.Module,int32)int32)(m,32)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if d==0{goto z
}
k=0
*_i64(a,uint32(d)+24)=k
*_i64(a,uint32(d)+16)=k
*_i64(a,uint32(d)+8)=k
*_i64(a,uint32(d))=k
b=d
goto p
a:return 0
z:I= *_i32(a,uint32(l0)+12)
if I==0{goto A
}
J=0
B:af= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=af+1
K=0
ag= *_i32(a,uint32(l0))
Fn15147(m,I,J,ag,19,K)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
e=K
goto b
A:ae= *_i32(a,uint32(l0)+4)
J=ae
goto B
q:ai= *_i32(a,uint32(l0)+24)
L=F
N=ai
goto r
s:O=4
if uint32(c)<=uint32(O){goto C
}
s=c
D: *_i32(a,uint32(b)+12)=s
ak= *(*int32)(unsafe.Add(a,_consts[46]))
t=m.T0[ak].(func(*base.Module,int32)int32)(m,s<<2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(b)+28)=t
if t!=0{j=t
goto e
}
P= *_i32(a,uint32(l0)+12)
if P==0{goto E
}
Q=0
F:an= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=an+1
ao= *_i32(a,uint32(l0))
Fn15147(m,P,Q,ao,19,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
e=b
goto b
C:s=O
goto D
E:am= *_i32(a,uint32(l0)+4)
Q=am
goto F
t:R= *_i32(a,uint32(l0)+12)
if R==0{goto G
}
S=0
H:au= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=au+1
av= *_i32(a,uint32(l0))
Fn15147(m,R,S,av,19,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
e=b
goto b
G:at= *_i32(a,uint32(l0)+4)
S=at
goto H
u:T=c<<2
if T!=0{goto I
}
J:ax= *_i32(a,uint32(b)+8)
x=ax
goto d
I:base.MemoryCopy(m,j,g,T)
goto J
v:v=U
w=j
K: *_i32(a,uint32(w))=v
V= *_i32(a,uint32(v)+24)
if V!=0{v=V
w=w+4
goto K
}
goto f
goto f
}
func Fn24127(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64)int32{a:=m.M
var lo,b,aQ,lp,aR,lq,lr,ls,lt,eY,eZ,lu,e0,lv,lw,lx int32
var ly,lz,lA,lB,lC,lD,lE,lF,e1,lG,lH,lI,lJ,lK,lL,e2 int32
var lM,lN,x,lO,lP,lQ,lR,lS,lT,e3,lU,lV,lW,e4,cB,cC int32
var cD,k,A,c,lX,bq,lY,lZ,l5,l6,br,l7,e5,l,l8,d int32
var e6,l9,ma,mb,mc,aD,e7,md,me,mf,mg,mh,mi,mj,mk,ml int32
var mm,mn,mo,D,E,cE,e8,e9,fa,cF,fb,aS,fc,bs,fd,cG int32
var fe,ff,cH,bt,fg,fh,fi,fj,fk,fl,mp,fm,F,aT,fn,cI int32
var mq,cJ,fo,mr,cK,G,H,cL,fp,fq,fr,cM,fs,aU,ft,bu int32
var fu,cN,fv,fw,cO,bv,fx,fy,fz,fA,fB,fC,ms,fD,I,cP int32
var aV,cQ,fE,mt,aW,mu,n,fF,cR,fG,fH,fI,J,cS,fJ,fK int32
var fL,cT,fM,aX,fN,bw,fO,cU,fP,fQ,cV,bx,fR,fS,fT,fU int32
var fV,fW,mv,fX,K,mw,by,bz,cW,fY,fZ,f0,cX,L,N,cY int32
var f1,f2,f3,cZ,f4,aY,f5,bA,f6,c0,f7,f8,c1,bB,f9,ga int32
var gb,gc,gd,ge,mx,gf,O,gg,o,gh,c2,gi,gj,gk,P,c3 int32
var gl,gm,gn,c4,gp,aZ,gq,bC,gr,c5,gs,gt,c6,bD,gu,gv int32
var gw,gx,gy,gz,my,gA,Q,mz,bE,bF,c7,gB,gC,mA,bG,p int32
var mB,gD,mC,gE,aB,i,mD,a0,mE,gF,mF,mG,gG,B,gH,mH int32
var mI,mJ,q,gI,gJ,gK,r,gL,c8,gM,gN,gO,R,c9,gP,gQ int32
var gR,da,gS,a1,gT,bH,gU,db,gV,gW,dc,bI,gX,gY,gZ,g0 int32
var g1,mK,g2,mL,a2,mM,mN,mO,mP,mQ,mR,mS,mT,mU,mV,mW int32
var mX,dd,aE,g3,mY,mZ,g4,g5,s,g6,de,g7,g8,g9,S,df int32
var ha,hb,hc,dg,hd,a3,he,bJ,hf,dh,hg,hh,di,bK,hi,hj int32
var hk,hl,hm,hn,m0,ho,T,m1,a4,bL,hp,m2,m3,m4,m5,m6 int32
var dj,e,m7,bM,aF,m8,m9,na,a5,a6,dk,bN,nb,dl,dm,nc int32
var nd,hq,hr,aG,dn,bO,hs,ne,ht,hu,nf,ng,nh,hv,bP,hw int32
var hx,do,dp,hy,ni,dq,hz,dr,aw,nj,nk,nl,nm,nn,no,np int32
var nq,hA,a7,hB,hC,nr,aH,aI,ns,aJ,hD,hE,nt,nu,nv,nw int32
var hF,nx,ny,nz,nA,nB,nC,nD,nE,nF,nG,nH,nI,hG,nJ,nK int32
var nL,nM,nN,nO,nP,ds,nQ,nR,a8,f,bQ,nS,nT,hH,dt,hI int32
var hJ,t,hK,du,hL,hM,hN,U,dv,hO,hP,hQ,dw,hR,a9,hS int32
var bR,hT,dx,hU,hV,dy,bS,hW,hX,hY,hZ,h0,h1,nU,h2,V int32
var nV,bT,bU,h3,dz,h4,bV,nW,nX,h5,nY,g,h6,nZ,n0,n1 int32
var ba,bb,dA,bW,n2,dB,dC,n3,n4,h7,h8,aK,dD,bX,h9,n5 int32
var ia,ib,n6,n7,n8,ic,bY,id,ie,dE,dF,ig,n9,dG,ih,dH int32
var ax,oa,ob,oc,od,oe,of,og,oh,ii,dI,ij,ik,il,W,X int32
var dJ,im,in,io,dK,ip,bc,iq,bZ,ir,dL,is,it,dM,b0,iu int32
var iv,iw,ix,iy,iz,oi,iA,Y,b1,iB,oj,ok,ol,dN,dO,om int32
var on,iC,dP,dQ,dR,dS,u,iD,dT,iE,iF,iG,Z,dU,iH,iI int32
var iJ,dV,iK,bd,iL,b2,iM,dW,iN,iO,dX,b3,iP,iQ,iR,iS int32
var iT,iU,oo,iV,aa,op,b4,b5,dY,iW,iX,iY,iZ,C,dZ,ab int32
var ac,d0,i0,i1,i2,d1,i3,be,i4,b6,i5,d2,i6,i7,d3,b7 int32
var i8,i9,ja,jb,jc,jd,oq,je,ad,jf,ae,af,d4,jg,jh,ji int32
var d5,jj,bf,jk,b8,jl,d6,jm,jn,d7,b9,jo,jp,jq,jr,js int32
var jt,or,ju,ag,ah,ai,d8,jv,jw,jx,d9,jy,bg,jz,ca,jA int32
var ea,jB,jC,eb,cb,jD,jE,jF,jG,jH,jI,os,jJ,aj,ec,cc int32
var ak,al,ed,jK,jL,jM,ee,jN,bh,jO,cd,jP,ef,jQ,jR,eg int32
var ce,jS,jT,jU,jV,jW,jX,ot,jY,am,jZ,ou,ov,cf,j0,ow int32
var ox,oy,eh,ei,cg,j1,oz,oA,oB,ej,ch,j2,oC,oD,ek,oE int32
var ci,cj,el,em,an,oF,en,oG,j3,oH,oI,j4,eo,j5,oJ,oK int32
var oL,oM,oN,oO,oP,oQ,oR,oS,oT,oU,oV,oW,oX,oY,oZ,o0 int32
var o1,o2,o3,o4,j6,o5,o6,bi,ay,o7,j7,o8,j8,o9,pa,j9 int32
var ep,ka,pb,pc,pd,pe,pf,pg,ph,pi,pj,pk,pl,pm,ao,ck int32
var pn,po,kb,kc,aC,v,kd,eq,ke,kf,kg,ap,er,kh,ki,kj int32
var es,kk,bj,kl,cl,km,et,kn,ko,eu,cm,kp,kq,kr,ks,kt int32
var ku,pp,kv,aq,pq,cn,co,kw,kx,pr,ps,cp,pt,ky,pu,pv int32
var pw,px,py,pz,y,z,ar,pA,kz,ev,aL,kA,pB,ew,kB,ex int32
var cq,ey,w,kC,ez,kD,kE,kF,as,eA,kG,kH,kI,eB,kJ,bk int32
var kK,cr,kL,eC,kM,kN,eD,cs,kO,kP,kQ,kR,kS,kT,pC,kU int32
var at,pD,ct,cu,kV,cv,h,kW,kX,aM,pE,pF,pG,bl,bm,eE int32
var cw,pH,eF,eG,pI,pJ,kY,kZ,aN,eH,cx,k0,pK,k1,k2,pL int32
var pM,pN,k3,cy,k4,k5,eI,eJ,k6,pO,eK,k7,eL,az,pP,pQ int32
var pR,pS,pT,pU,pV,pW,k8,eM,cz,k9,eN,la,pX,pY,eO,eP int32
var pZ,p0,p1,p2,p3,p4,p5,p6,p7,p8,p9,qa,qb,qc int32
var qd,qe,lb,qf,lc,ld,le,aO,qg,eQ,lf,eR,au,eS,lg,j int64
var eT,lh,qh,qi,bn,qj,cA,li,bo,aA,lj,eU,aP,qk,lk,bp int64
var ql,ll,eV,lm,eW,av,eX,ln int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=lz,lB,lG,mj,ml,mR,mT,nB,nD,nM,nO,oP,oR,oZ,o1,ph
_,_,_=pj,p4,p6
lo=m.G0
b=lo-192
m.G0=b
*_i32(a,uint32(b)+148)=0
aQ= *_i32(a,uint32(l0))
lp= *_i32(a,uint32(aQ)+112)
if lp==5{goto u
}
*_i32(a,uint32(b)+184)=0
qd= *_i64(a,uint32(aQ)+8)
*_i32(a,uint32(b)+136)=5
*_i64(a,uint32(b)+128)=qd
aR=Fn22877(m,9538572,b+128)
a=m.M
lq=m.ExcPending
if lq!=0{goto a
}
lr= *_i32(a,uint32(l0)+44)
if lr==0{goto ac
}
if aR==0{goto u
}
ad:lv= *(*int32)(unsafe.Add(a,_consts[47]))
if lv!=0{goto ae
}
af:lD= *(*int32)(unsafe.Add(a,_consts[48]))
m.T0[lD].(func(*base.Module,int32))(m,aR)
a=m.M
lE=m.ExcPending
if lE!=0{goto a
}
lF= *_i32(a,uint32(l0)+44)
if lF!=0{goto u
}
e1= *_i32(a,uint32(b)+184)
lG=Fn22901(m,e1)
a=m.M
lH=m.ExcPending
if lH!=0{goto a
}
lI=Fn22907(m,e1)
a=m.M
lJ=m.ExcPending
if lJ!=0{goto a
}
lK= *_i32(a,uint32(l0)+44)
if lK==0{goto ag
}
ah: *_i32(a,uint32(aQ)+112)=5
lL= *_i32(a,uint32(aQ)+116)
*_i32(a,uint32(aQ)+116)=lL+1
u:e2=0
Fn24107(m,l0,l1,64,e2,l2,l3,-1,e2,b+148)
a=m.M
lM=m.ExcPending
if lM!=0{goto a
}
lN= *_i32(a,uint32(l0)+44)
if lN!=0{goto b
}
x= *_i32(a,uint32(b)+148)
lO=int32(*_u8(a,uint32(x)+16))
if lO!=0{goto b
}
lP= *_i32(a,uint32(x)+72)
lQ=int32(*_u16(a,uint32(lP)+4))
qe= *_i64(a,uint32(x+lQ*104)+168)
if l4<=qe{goto I
}
J:Fn24078(m,l0,x,1,l4)
a=m.M
lR=m.ExcPending
if lR!=0{goto a
}
lS= *_i32(a,uint32(l0)+44)
if lS!=0{goto b
}
lT=int32(*_u8(a,uint32(x)+16))
if lT!=0{goto b
}
e3= *_i32(a,uint32(x)+56)
lU= *_i32(a,uint32(x)+72)
lV=int32(*_u16(a,uint32(lU)+4))
lb= *_i64(a,uint32(x+lV*104)+168)
if base.B2i32(e3==0)&base.B2i32(l4<=lb)!=0{goto I
}
if e3==0{goto J
}
if l4<lb{goto J
}
I:lW= *_i32(a,uint32(x)+72)
e4=int32(*_u16(a,uint32(lW)+4))
qf= *_i64(a,uint32(x+e4*104)+168)
if l4!=qf{goto b
}
cB=x+e4*104
cC= *_i32(a,uint32(cB)+92)
cD= *_i32(a,uint32(cC)+4)
k= *_i32(a,uint32(cC)+8)
A=cD-k
c= *_i32(a,uint32(cC))
lX= *_i32(a,uint32(cB)+80)
bq= *_i32(a,uint32(lX))
lY= *_i32(a,uint32(l0))
lZ= *_i32(a,uint32(lY)+68)
l5=Fn22857(m)
a=m.M
l6=m.ExcPending
if l6!=0{goto a
}
if l5==0{goto ai
}
aj:if A< -15{l=0
goto x
}
*_i32(a,uint32(l0)+44)=7
b:qa= *_i32(a,uint32(b)+148)
Fn24061(m,qa)
a=m.M
qb=m.ExcPending
if qb==0{qc= *_i32(a,uint32(l0)+44)
m.G0=b+192
return qc
}
a:return 0
ac:if aR==0{*_i32(a,uint32(l0)+44)=7
goto u
}
ls= *_i32(a,uint32(l0))
lt= *_i32(a,uint32(ls))
eY=0
eZ=Fn22900(m,lt,aR,-1,133,eY,b+184,eY)
a=m.M
lu=m.ExcPending
if lu!=0{goto a
}
if eZ==1{goto ak
}
e0=eZ
al: *_i32(a,uint32(l0)+44)=e0
goto ad
ak:e0=11
goto al
ae:lw= *(*int32)(unsafe.Add(a,_consts[49]))
lx=m.T0[lw].(func(*base.Module,int32)int32)(m,aR)
a=m.M
ly=m.ExcPending
if ly!=0{goto a
}
lz=28166848
lA= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[50]))=lA-lx
lB=28166884
lC= *(*int32)(unsafe.Add(a,_consts[51]))
*(*int32)(unsafe.Add(a,_consts[51]))=lC-1
goto af
ag: *_i32(a,uint32(l0)+44)=lI
goto ah
x:l8= *_i32(a,uint32(l0)+44)
if l8!=0{goto b
}
if A!=0{goto am
}
an:d=cB+80
e6= *_i32(a,uint32(d)+8)
l9= *_i32(a,uint32(d)+40)
if e6==l9{goto ao
}
mb=int32(*_u8(a,uint32(c)+1))
mc=int32(*_u8(a,uint32(c)))
aD=mb|mc<<8
ap:if cD<aD{goto aq
}
D=aD+c
E=b+176
cE=int32(*_i8(a,uint32(D)))
if 0<=cE{goto ar
}
e8=255
e9=cE&e8
fa=int32(*_i8(a,uint32(D)+1))
cF=fa&e8
if 0<=fa{goto as
}
fb=int32(*_i8(a,uint32(D)+2))
aS=(fb&127|e9<<14)&2080895
if 0<=fb{goto at
}
fc=int32(*_i8(a,uint32(D)+3))
bs=(cF<<14|fc&127)&2080895
if 0<=fc{goto au
}
fd=int32(*_u8(a,uint32(D)+4))
cG=fd|aS<<14
fe=base.I32_extend8_s(fd)
if 0<=fe{goto av
}
ff=int32(*_i8(a,uint32(D)+5))
cH=ff&255|bs<<14
bt=bs|aS<<7
if 0<=ff{goto aw
}
fg=int32(*_i8(a,uint32(D)+6))
fh=fg&255|cG<<14
if 0<=fg{goto ax
}
fj=int32(*_i8(a,uint32(D)+7))
fk=fj&255|cH<<14
fl=fh&2080895
if 0<=fj{goto ay
}
mp=int32(*_u8(a,uint32(D)+8))
fm=15
*_i64(a,uint32(E))=base.I64_extend_i32_u(fk<<8&532709120|(mp|fl<<(uint(fm)%32)))|base.I64_extend_i32_u(int32(uint32(fe)>>3)&fm|bt<<4)<<32
F=9
c:aT=F+aD
fn=1
if lZ==fn{goto az
}
n=aT+c
fF=int32(*_i8(a,uint32(n)))
cR=fF&255
if 0<=fF{by=cR
bz=fn
goto y
}
fG=int32(*_i8(a,uint32(n)+1))
fH=fG&255
if 0<=fG{goto aA
}
fI=int32(*_i8(a,uint32(n)+2))
if 0<=fI{goto aB
}
J=b+184
cS=int32(*_i8(a,uint32(n)))
if 0<=cS{goto aC
}
fJ=255
fK=cS&fJ
fL=int32(*_i8(a,uint32(n)+1))
cT=fL&fJ
if 0<=fL{goto aD
}
fM=int32(*_i8(a,uint32(n)+2))
aX=(fM&127|fK<<14)&2080895
if 0<=fM{goto aE
}
fN=int32(*_i8(a,uint32(n)+3))
bw=(cT<<14|fN&127)&2080895
if 0<=fN{goto aF
}
fO=int32(*_u8(a,uint32(n)+4))
cU=fO|aX<<14
fP=base.I32_extend8_s(fO)
if 0<=fP{goto aG
}
fQ=int32(*_i8(a,uint32(n)+5))
cV=fQ&255|bw<<14
bx=bw|aX<<7
if 0<=fQ{goto aH
}
fR=int32(*_i8(a,uint32(n)+6))
fS=fR&255|cU<<14
if 0<=fR{goto aI
}
fU=int32(*_i8(a,uint32(n)+7))
fV=fU&255|cV<<14
fW=fS&2080895
if 0<=fU{goto aJ
}
mv=int32(*_u8(a,uint32(n)+8))
fX=15
*_i64(a,uint32(J))=base.I64_extend_i32_u(fV<<8&532709120|(mv|fW<<(uint(fX)%32)))|base.I64_extend_i32_u(int32(uint32(fP)>>3)&fX|bx<<4)<<32
K=9
d:mw= *_i32(a,uint32(b)+184)
by=mw&2147483647
bz=K
y:le= *_i64(a,uint32(d)+24)
cW=aT+bz
if base.I64_extend_i32_s(cW)<le{goto aK
}
gB=aD
gC=cW
aL:mA= *_i32(a,uint32(d)+96)
bG=mA+gC
p=gB
K:if bG<k{goto aM
}
mB= *_i32(a,uint32(l0)+44)
if mB!=0{goto aN
}
gD= *_i32(a,uint32(d))
mC= *_i32(a,uint32(l0))
gE= *_i32(a,uint32(mC)+68)
aB=1
aO=base.I64_extend_i32_s(e6+aB)
aO:qg=int64(*_i32(a,uint32(gD)+8))
if qg<aO{a8=aB
goto v
}
eQ=int64(*_u32(a,uint32(gD)))
lf=aO+eQ<<37
i=Fn24094(m,l0,lf)
a=m.M
mD=m.ExcPending
if mD!=0{goto a
}
if i==0{a8=aB
goto v
}
a0= *_i32(a,uint32(i)+4)
if a0<=3{goto aP
}
gF= *_i32(a,uint32(i))
mF=int32(*_u8(a,uint32(gF)+2))
mG=int32(*_u8(a,uint32(gF)+3))
gG=mF<<8|mG
*_i32(a,uint32(i)+8)=gG
B=gG
aQ:if base.B2i32(B<=a0)&base.B2i32(4<=B)==0{goto aR
}
q= *_i32(a,uint32(i))
gI=int32(*_u16(a,uint32(q)))
gJ=8
gK=gI<<(uint(gJ)%32)|int32(uint32(gI)>>(uint(gJ)%32))
if gK&65535!=0{goto aS
}
if a0<=B{goto L
}
r=B+q
gL=int32(*_i8(a,uint32(r)))
c8=gL&255
if 0<=gL{a2=c8
goto z
}
gM=int32(*_i8(a,uint32(r)+1))
gN=gM&255
if 0<=gM{goto aT
}
gO=int32(*_i8(a,uint32(r)+2))
if 0<=gO{goto aU
}
R=b+184
c9=int32(*_i8(a,uint32(r)))
if 0<=c9{goto aV
}
gP=255
gQ=c9&gP
gR=int32(*_i8(a,uint32(r)+1))
da=gR&gP
if 0<=gR{goto aW
}
gS=int32(*_i8(a,uint32(r)+2))
a1=(gS&127|gQ<<14)&2080895
if 0<=gS{goto aX
}
gT=int32(*_i8(a,uint32(r)+3))
bH=(da<<14|gT&127)&2080895
if 0<=gT{goto aY
}
gU=int32(*_u8(a,uint32(r)+4))
db=gU|a1<<14
gV=base.I32_extend8_s(gU)
if 0<=gV{goto aZ
}
gW=int32(*_i8(a,uint32(r)+5))
dc=gW&255|bH<<14
bI=bH|a1<<7
if 0<=gW{goto a0
}
gX=int32(*_i8(a,uint32(r)+6))
gY=gX&255|db<<14
if 0<=gX{goto a1
}
gZ=int32(*_i8(a,uint32(r)+7))
g0=gZ&255|dc<<14
g1=gY&2080895
if 0<=gZ{goto a2
}
mK=int32(*_u8(a,uint32(r)+8))
g2=15
*_i64(a,uint32(R))=base.I64_extend_i32_u(g0<<8&532709120|(mK|g1<<(uint(g2)%32)))|base.I64_extend_i32_u(int32(uint32(gV)>>3)&g2|bI<<4)<<32
e:mL= *_i32(a,uint32(b)+184)
a2=mL&2147483647
z:if a2==0{goto L
}
dd=aB
aE=a2
a3:if gE==1{goto t
}
eR=eQ<<37+aO
if base.B2i32(uint32(aE)<uint32(B))&base.B2i32(3<uint32(aE))==0{goto a4
}
g4=aE-4
g5=0
if uint32(a0)<=uint32(B){aH=g5
aI=g5
goto A
}
s=B+q
g6=int32(*_i8(a,uint32(s)))
de=g6&255
if 0<=g6{a4=de
bL=1
goto B
}
g7=int32(*_i8(a,uint32(s)+1))
g8=g7&255
if 0<=g7{goto a5
}
g9=int32(*_i8(a,uint32(s)+2))
if 0<=g9{goto a6
}
S=b+184
df=int32(*_i8(a,uint32(s)))
if 0<=df{goto a7
}
ha=255
hb=df&ha
hc=int32(*_i8(a,uint32(s)+1))
dg=hc&ha
if 0<=hc{goto a8
}
hd=int32(*_i8(a,uint32(s)+2))
a3=(hd&127|hb<<14)&2080895
if 0<=hd{goto a9
}
he=int32(*_i8(a,uint32(s)+3))
bJ=(dg<<14|he&127)&2080895
if 0<=he{goto ba
}
hf=int32(*_u8(a,uint32(s)+4))
dh=hf|a3<<14
hg=base.I32_extend8_s(hf)
if 0<=hg{goto bb
}
hh=int32(*_i8(a,uint32(s)+5))
di=hh&255|bJ<<14
bK=bJ|a3<<7
if 0<=hh{goto bc
}
hi=int32(*_i8(a,uint32(s)+6))
hj=hi&255|dh<<14
if 0<=hi{goto bd
}
hl=int32(*_i8(a,uint32(s)+7))
hm=hl&255|di<<14
hn=hj&2080895
if 0<=hl{goto be
}
m0=int32(*_u8(a,uint32(s)+8))
ho=15
*_i64(a,uint32(S))=base.I64_extend_i32_u(hm<<8&532709120|(m0|hn<<(uint(ho)%32)))|base.I64_extend_i32_u(int32(uint32(hg)>>3)&ho|bK<<4)<<32
T=9
f:m1= *_i32(a,uint32(b)+184)
a4=m1&2147483647
bL=T
B:if uint32(a4)<uint32(aE){goto bf
}
m4= *_i32(a,uint32(l0)+44)
if m4!=0{goto t
}
m5=Fn22857(m)
a=m.M
m6=m.ExcPending
if m6!=0{goto a
}
if m5==0{goto bg
}
bh: *_i32(a,uint32(l0)+44)=7
t:nI= *(*int32)(unsafe.Add(a,_consts[47]))
if nI==0{ds=dd
goto M
}
hG=dd
bi:nJ= *(*int32)(unsafe.Add(a,_consts[49]))
nK=m.T0[nJ].(func(*base.Module,int32)int32)(m,i)
a=m.M
nL=m.ExcPending
if nL!=0{goto a
}
nM=28166848
nN= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[50]))=nN-nK
nO=28166884
nP= *(*int32)(unsafe.Add(a,_consts[51]))
*(*int32)(unsafe.Add(a,_consts[51]))=nP-1
ds=hG
M:nQ= *(*int32)(unsafe.Add(a,_consts[48]))
m.T0[nQ].(func(*base.Module,int32))(m,i)
a=m.M
nR=m.ExcPending
if nR!=0{goto a
}
a8=ds
v:f=k
bQ=a8
bj:nS=int32(*_u8(a,uint32(d)+100))
if nS==0{goto bk
}
bl:g=p+c
j= *_i64(a,uint32(b)+176)
if uint64(j)<=127{goto bm
}
if uint64(j)<=16383{goto bn
}
if uint64(j)<=72057594037927935{goto bo
}
*_u8(a,uint32(g)+8)=uint8(j)
dH=base.I32_wrap_i64(j)
ax=128
oa=int32(uint32(dH)>>8)|ax
*_u8(a,uint32(g)+7)=uint8(oa)
ob=int32(uint32(dH)>>15)|ax
*_u8(a,uint32(g)+6)=uint8(ob)
oc=int32(uint32(dH)>>22)|ax
*_u8(a,uint32(g)+5)=uint8(oc)
od=base.I32_wrap_i64(int64(uint64(j)>>29))|ax
*_u8(a,uint32(g)+4)=uint8(od)
oe=base.I32_wrap_i64(int64(uint64(j)>>36))|ax
*_u8(a,uint32(g)+3)=uint8(oe)
of=base.I32_wrap_i64(int64(uint64(j)>>43))|ax
*_u8(a,uint32(g)+2)=uint8(of)
og=base.I32_wrap_i64(int64(uint64(j)>>50))|ax
*_u8(a,uint32(g)+1)=uint8(og)
oh=base.I32_wrap_i64(int64(uint64(j)>>57))|ax
*_u8(a,uint32(g))=uint8(oh)
ii=9
bp:dI=ii
N:ij=dI+p
ik=1
*_u8(a,uint32(c+ij))=uint8(ik)
y=f
z=ij+ik
ar=0
g:pA= *_i32(a,uint32(l0)+44)
if pA==0{goto bq
}
br:if l==0{goto b
}
p0= *(*int32)(unsafe.Add(a,_consts[47]))
if p0!=0{goto bs
}
bt:p8= *(*int32)(unsafe.Add(a,_consts[48]))
m.T0[p8].(func(*base.Module,int32))(m,l)
a=m.M
p9=m.ExcPending
if p9!=0{goto a
}
goto b
bu:e5=base.I32_wrap_i64(lc)
if e5==0{l=br
goto x
}
base.MemoryFill(m,br,int32(0),e5)
l=br
goto x
ai:lc=base.I64_extend_i32_s(A)+16
br=Fn22859(m,lc)
a=m.M
l7=m.ExcPending
if l7!=0{goto a
}
if br!=0{goto bu
}
goto aj
am:base.MemoryCopy(m,l,c+k,A)
goto an
ao:ma= *_i32(a,uint32(d)+44)
aD=ma
goto ap
aq: *_i32(a,uint32(l0)+44)=267
e7= *_i32(a,uint32(l0))
md= *_i32(a,uint32(e7)+12)
*_i32(a,uint32(b))=md
Fn24032(m,e7,9593061,b)
a=m.M
me=m.ExcPending
if me!=0{goto a
}
if l==0{goto b
}
mf= *(*int32)(unsafe.Add(a,_consts[47]))
if mf!=0{goto bv
}
bw:mn= *(*int32)(unsafe.Add(a,_consts[48]))
m.T0[mn].(func(*base.Module,int32))(m,l)
a=m.M
mo=m.ExcPending
if mo!=0{goto a
}
goto b
bv:mg= *(*int32)(unsafe.Add(a,_consts[49]))
mh=m.T0[mg].(func(*base.Module,int32)int32)(m,l)
a=m.M
mi=m.ExcPending
if mi!=0{goto a
}
mj=28166848
mk= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[50]))=mk-mh
ml=28166884
mm= *(*int32)(unsafe.Add(a,_consts[51]))
*(*int32)(unsafe.Add(a,_consts[51]))=mm-1
goto bw
ar: *_i64(a,uint32(E))=base.I64_extend_i32_u(cE)&255
F=1
goto c
as: *_i64(a,uint32(E))=base.I64_extend_i32_u(e9<<7&16256|cF)
F=2
goto c
at: *_i64(a,uint32(E))=base.I64_extend_i32_u(aS|cF<<7&16256)
F=3
goto c
au: *_i64(a,uint32(E))=base.I64_extend_i32_u(bs|aS<<7)
F=4
goto c
av: *_i64(a,uint32(E))=base.I64_extend_i32_u(cG|bs<<7)|base.I64_extend_i32_u(int32(uint32(aS)>>18))<<32
F=5
goto c
aw: *_i64(a,uint32(E))=base.I64_extend_i32_u(cH|cG<<7&266354560)|base.I64_extend_i32_u(int32(uint32(bt)>>18))<<32
F=6
goto c
ax:fi=7
*_i64(a,uint32(E))=base.I64_extend_i32_u(fh&-266354561|cH<<(uint(fi)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(bt)>>11))<<32
F=fi
goto c
ay: *_i64(a,uint32(E))=base.I64_extend_i32_u(fk&-266354561|fl<<7)|base.I64_extend_i32_u(int32(uint32(bt)>>4))<<32
F=8
goto c
az:ld= *_i64(a,uint32(d)+24)
if base.I64_extend_i32_s(aT)<ld{goto bx
}
aV=aT
cQ=aD
by:fE= *_i32(a,uint32(d)+52)
if aV<fE{goto bz
}
aW=aV
bA:if fE<=aW{bG=aW
p=cQ
goto K
}
mu=int32(*_u8(a,uint32(aW+c)))
bG=aW+base.B2i32(mu==0)
p=cQ
goto K
bx:cI=aT
bB:mq=int32(*_u8(a,uint32(cI+c)))
cJ=0
fo=cI+base.B2i32(mq==cJ)
mr=int32(*_u8(a,uint32(fo+c)))
cK=fo+base.B2i32(mr==cJ)
G=c+cK
H=b+176
cL=int32(*_i8(a,uint32(G)))
if cJ<=cL{goto bC
}
fp=255
fq=cL&fp
fr=int32(*_i8(a,uint32(G)+1))
cM=fr&fp
if 0<=fr{goto bD
}
fs=int32(*_i8(a,uint32(G)+2))
aU=(fs&127|fq<<14)&2080895
if 0<=fs{goto bE
}
ft=int32(*_i8(a,uint32(G)+3))
bu=(cM<<14|ft&127)&2080895
if 0<=ft{goto bF
}
fu=int32(*_u8(a,uint32(G)+4))
cN=fu|aU<<14
fv=base.I32_extend8_s(fu)
if 0<=fv{goto bG
}
fw=int32(*_i8(a,uint32(G)+5))
cO=fw&255|bu<<14
bv=bu|aU<<7
if 0<=fw{goto bH
}
fx=int32(*_i8(a,uint32(G)+6))
fy=fx&255|cN<<14
if 0<=fx{goto bI
}
fA=int32(*_i8(a,uint32(G)+7))
fB=fA&255|cO<<14
fC=fy&2080895
if 0<=fA{goto bJ
}
ms=int32(*_u8(a,uint32(G)+8))
fD=15
*_i64(a,uint32(H))=base.I64_extend_i32_u(fB<<8&532709120|(ms|fC<<(uint(fD)%32)))|base.I64_extend_i32_u(int32(uint32(fv)>>3)&fD|bv<<4)<<32
I=9
h:cP=I+cK
if base.I64_extend_i32_s(cP)<ld{cI=cP
goto bB
}
aV=cP
cQ=cK
goto by
bC: *_i64(a,uint32(H))=base.I64_extend_i32_u(cL)&255
I=1
goto h
bD: *_i64(a,uint32(H))=base.I64_extend_i32_u(fq<<7&16256|cM)
I=2
goto h
bE: *_i64(a,uint32(H))=base.I64_extend_i32_u(aU|cM<<7&16256)
I=3
goto h
bF: *_i64(a,uint32(H))=base.I64_extend_i32_u(bu|aU<<7)
I=4
goto h
bG: *_i64(a,uint32(H))=base.I64_extend_i32_u(cN|bu<<7)|base.I64_extend_i32_u(int32(uint32(aU)>>18))<<32
I=5
goto h
bH: *_i64(a,uint32(H))=base.I64_extend_i32_u(cO|cN<<7&266354560)|base.I64_extend_i32_u(int32(uint32(bv)>>18))<<32
I=6
goto h
bI:fz=7
*_i64(a,uint32(H))=base.I64_extend_i32_u(fy&-266354561|cO<<(uint(fz)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(bv)>>11))<<32
I=fz
goto h
bJ: *_i64(a,uint32(H))=base.I64_extend_i32_u(fB&-266354561|fC<<7)|base.I64_extend_i32_u(int32(uint32(bv)>>4))<<32
I=8
goto h
bz:mt=int32(*_u8(a,uint32(aV+c)))
aW=aV+base.B2i32(mt==0)
goto bA
aA:by=cR<<7&16256|fH
bz=2
goto y
aB:by=fH<<7&16256|cR<<14&2080768|fI
bz=3
goto y
aC: *_i64(a,uint32(J))=base.I64_extend_i32_u(cS)&255
K=1
goto d
aD: *_i64(a,uint32(J))=base.I64_extend_i32_u(fK<<7&16256|cT)
K=2
goto d
aE: *_i64(a,uint32(J))=base.I64_extend_i32_u(aX|cT<<7&16256)
K=3
goto d
aF: *_i64(a,uint32(J))=base.I64_extend_i32_u(bw|aX<<7)
K=4
goto d
aG: *_i64(a,uint32(J))=base.I64_extend_i32_u(cU|bw<<7)|base.I64_extend_i32_u(int32(uint32(aX)>>18))<<32
K=5
goto d
aH: *_i64(a,uint32(J))=base.I64_extend_i32_u(cV|cU<<7&266354560)|base.I64_extend_i32_u(int32(uint32(bx)>>18))<<32
K=6
goto d
aI:fT=7
*_i64(a,uint32(J))=base.I64_extend_i32_u(fS&-266354561|cV<<(uint(fT)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(bx)>>11))<<32
K=fT
goto d
aJ: *_i64(a,uint32(J))=base.I64_extend_i32_u(fV&-266354561|fW<<7)|base.I64_extend_i32_u(int32(uint32(bx)>>4))<<32
K=8
goto d
aK:fY=by
fZ=cW
bK:f0=1
cX=int32(uint32(fY)>>(uint(f0)%32))+fZ
L=c+cX
N=b+176
cY=int32(*_i8(a,uint32(L)))
if 0<=cY{goto bL
}
f1=255
f2=cY&f1
f3=int32(*_i8(a,uint32(L)+1))
cZ=f3&f1
if 0<=f3{goto bM
}
f4=int32(*_i8(a,uint32(L)+2))
aY=(f4&127|f2<<14)&2080895
if 0<=f4{goto bN
}
f5=int32(*_i8(a,uint32(L)+3))
bA=(cZ<<14|f5&127)&2080895
if 0<=f5{goto bO
}
f6=int32(*_u8(a,uint32(L)+4))
c0=f6|aY<<14
f7=base.I32_extend8_s(f6)
if 0<=f7{goto bP
}
f8=int32(*_i8(a,uint32(L)+5))
c1=f8&255|bA<<14
bB=bA|aY<<7
if 0<=f8{goto bQ
}
f9=int32(*_i8(a,uint32(L)+6))
ga=f9&255|c0<<14
if 0<=f9{goto bR
}
gc=int32(*_i8(a,uint32(L)+7))
gd=gc&255|c1<<14
ge=ga&2080895
if 0<=gc{goto bS
}
mx=int32(*_u8(a,uint32(L)+8))
gf=15
*_i64(a,uint32(N))=base.I64_extend_i32_u(gd<<8&532709120|(mx|ge<<(uint(gf)%32)))|base.I64_extend_i32_u(int32(uint32(f7)>>3)&gf|bB<<4)<<32
O=9
i:gg=O+cX
o=c+gg
gh=int32(*_i8(a,uint32(o)))
c2=gh&255
if 0<=gh{bE=f0
bF=c2
goto C
}
gi=int32(*_i8(a,uint32(o)+1))
gj=gi&255
if 0<=gi{goto bT
}
gk=int32(*_i8(a,uint32(o)+2))
if 0<=gk{goto bU
}
P=b+184
c3=int32(*_i8(a,uint32(o)))
if 0<=c3{goto bV
}
gl=255
gm=c3&gl
gn=int32(*_i8(a,uint32(o)+1))
c4=gn&gl
if 0<=gn{goto bW
}
gp=int32(*_i8(a,uint32(o)+2))
aZ=(gp&127|gm<<14)&2080895
if 0<=gp{goto bX
}
gq=int32(*_i8(a,uint32(o)+3))
bC=(c4<<14|gq&127)&2080895
if 0<=gq{goto bY
}
gr=int32(*_u8(a,uint32(o)+4))
c5=gr|aZ<<14
gs=base.I32_extend8_s(gr)
if 0<=gs{goto bZ
}
gt=int32(*_i8(a,uint32(o)+5))
c6=gt&255|bC<<14
bD=bC|aZ<<7
if 0<=gt{goto b0
}
gu=int32(*_i8(a,uint32(o)+6))
gv=gu&255|c5<<14
if 0<=gu{goto b1
}
gx=int32(*_i8(a,uint32(o)+7))
gy=gx&255|c6<<14
gz=gv&2080895
if 0<=gx{goto b2
}
my=int32(*_u8(a,uint32(o)+8))
gA=15
*_i64(a,uint32(P))=base.I64_extend_i32_u(gy<<8&532709120|(my|gz<<(uint(gA)%32)))|base.I64_extend_i32_u(int32(uint32(gs)>>3)&gA|bD<<4)<<32
Q=9
j:mz= *_i32(a,uint32(b)+184)
bE=Q
bF=mz&2147483647
C:c7=bE+gg
if base.I64_extend_i32_s(c7)<le{fY=bF
fZ=c7
goto bK
}
gB=cX
gC=c7
goto aL
bL: *_i64(a,uint32(N))=base.I64_extend_i32_u(cY)&255
O=1
goto i
bM: *_i64(a,uint32(N))=base.I64_extend_i32_u(f2<<7&16256|cZ)
O=2
goto i
bN: *_i64(a,uint32(N))=base.I64_extend_i32_u(aY|cZ<<7&16256)
O=3
goto i
bO: *_i64(a,uint32(N))=base.I64_extend_i32_u(bA|aY<<7)
O=4
goto i
bP: *_i64(a,uint32(N))=base.I64_extend_i32_u(c0|bA<<7)|base.I64_extend_i32_u(int32(uint32(aY)>>18))<<32
O=5
goto i
bQ: *_i64(a,uint32(N))=base.I64_extend_i32_u(c1|c0<<7&266354560)|base.I64_extend_i32_u(int32(uint32(bB)>>18))<<32
O=6
goto i
bR:gb=7
*_i64(a,uint32(N))=base.I64_extend_i32_u(ga&-266354561|c1<<(uint(gb)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(bB)>>11))<<32
O=gb
goto i
bS: *_i64(a,uint32(N))=base.I64_extend_i32_u(gd&-266354561|ge<<7)|base.I64_extend_i32_u(int32(uint32(bB)>>4))<<32
O=8
goto i
bT:bE=2
bF=c2<<7&16256|gj
goto C
bU:bE=3
bF=gj<<7&16256|c2<<14&2080768|gk
goto C
bV: *_i64(a,uint32(P))=base.I64_extend_i32_u(c3)&255
Q=1
goto j
bW: *_i64(a,uint32(P))=base.I64_extend_i32_u(gm<<7&16256|c4)
Q=2
goto j
bX: *_i64(a,uint32(P))=base.I64_extend_i32_u(aZ|c4<<7&16256)
Q=3
goto j
bY: *_i64(a,uint32(P))=base.I64_extend_i32_u(bC|aZ<<7)
Q=4
goto j
bZ: *_i64(a,uint32(P))=base.I64_extend_i32_u(c5|bC<<7)|base.I64_extend_i32_u(int32(uint32(aZ)>>18))<<32
Q=5
goto j
b0: *_i64(a,uint32(P))=base.I64_extend_i32_u(c6|c5<<7&266354560)|base.I64_extend_i32_u(int32(uint32(bD)>>18))<<32
Q=6
goto j
b1:gw=7
*_i64(a,uint32(P))=base.I64_extend_i32_u(gv&-266354561|c6<<(uint(gw)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(bD)>>11))<<32
Q=gw
goto j
b2: *_i64(a,uint32(P))=base.I64_extend_i32_u(gy&-266354561|gz<<7)|base.I64_extend_i32_u(int32(uint32(bD)>>4))<<32
Q=8
goto j
aM:f=bG
bQ=0
goto bj
aN:a8=1
goto v
aP:mE= *_i32(a,uint32(i)+8)
B=mE
goto aQ
aR: *_i32(a,uint32(l0)+44)=267
gH= *_i32(a,uint32(l0))
mH= *_i32(a,uint32(gH)+12)
*_i32(a,uint32(b)+88)=mH
*_i64(a,uint32(b)+80)=eQ<<37+aO
Fn24032(m,gH,9593092,b+80)
a=m.M
mI=m.ExcPending
if mI!=0{goto a
}
mJ= *(*int32)(unsafe.Add(a,_consts[47]))
if mJ!=0{hG=aB
goto bi
}
ds=aB
goto M
aS:dd=0
aE=gK&65535
goto a3
L: *_i32(a,uint32(b)+184)=67108864
if gE!=1{goto b3
}
b4:mN= *(*int32)(unsafe.Add(a,_consts[47]))
if mN!=0{goto b5
}
b6:mV= *(*int32)(unsafe.Add(a,_consts[48]))
m.T0[mV].(func(*base.Module,int32))(m,i)
a=m.M
mW=m.ExcPending
if mW!=0{goto a
}
mX= *_i32(a,uint32(l0)+44)
if mX==0{aO=aO+1
goto aO
}
a8=aB
goto v
aT:a2=c8<<7&16256|gN
goto z
aU:a2=gN<<7&16256|c8<<14&2080768|gO
goto z
aV: *_i64(a,uint32(R))=base.I64_extend_i32_u(c9)&255
goto e
aW: *_i64(a,uint32(R))=base.I64_extend_i32_u(gQ<<7&16256|da)
goto e
aX: *_i64(a,uint32(R))=base.I64_extend_i32_u(a1|da<<7&16256)
goto e
aY: *_i64(a,uint32(R))=base.I64_extend_i32_u(bH|a1<<7)
goto e
aZ: *_i64(a,uint32(R))=base.I64_extend_i32_u(db|bH<<7)|base.I64_extend_i32_u(int32(uint32(a1)>>18))<<32
goto e
a0: *_i64(a,uint32(R))=base.I64_extend_i32_u(dc|db<<7&266354560)|base.I64_extend_i32_u(int32(uint32(bI)>>18))<<32
goto e
a1: *_i64(a,uint32(R))=base.I64_extend_i32_u(gY&-266354561|dc<<7&266354560)|base.I64_extend_i32_u(int32(uint32(bI)>>11))<<32
goto e
a2: *_i64(a,uint32(R))=base.I64_extend_i32_u(g0&-266354561|g1<<7)|base.I64_extend_i32_u(int32(uint32(bI)>>4))<<32
goto e
b3:Fn24056(m,l0,lf,b+184,4)
a=m.M
mM=m.ExcPending
if mM!=0{goto a
}
goto b4
b5:mO= *(*int32)(unsafe.Add(a,_consts[49]))
mP=m.T0[mO].(func(*base.Module,int32)int32)(m,i)
a=m.M
mQ=m.ExcPending
if mQ!=0{goto a
}
mR=28166848
mS= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[50]))=mS-mP
mT=28166884
mU= *(*int32)(unsafe.Add(a,_consts[51]))
*(*int32)(unsafe.Add(a,_consts[51]))=mU-1
goto b6
a4: *_i32(a,uint32(l0)+44)=267
g3= *_i32(a,uint32(l0))
mY= *_i32(a,uint32(g3)+12)
*_i32(a,uint32(b)+104)=mY
*_i64(a,uint32(b)+96)=eR
Fn24032(m,g3,9593092,b+96)
a=m.M
mZ=m.ExcPending
if mZ!=0{goto a
}
goto t
A:ns= *_i32(a,uint32(i)+8)
aJ=ns-g4
hD=aJ-4
if hD!=0{goto b7
}
b8:hE=8
nt=aJ<<(uint(hE)%32)|int32(uint32(aJ&65280)>>(uint(hE)%32))
*_u16(a,uint32(q)+2)=uint16(nt)
nu=int32(*_u8(a,uint32(q)+1))
nv=int32(*_u8(a,uint32(q)))
if nu|nv!=0{goto b9
}
ca:if 0<aH{goto cb
}
hF=aJ
cc:if aI!=0{goto cd
}
ce:Fn24056(m,l0,eR,q,hF)
a=m.M
nH=m.ExcPending
if nH!=0{goto a
}
goto t
a5:a4=de<<7&16256|g8
bL=2
goto B
a6:a4=g8<<7&16256|de<<14&2080768|g9
bL=3
goto B
a7: *_i64(a,uint32(S))=base.I64_extend_i32_u(df)&255
T=1
goto f
a8: *_i64(a,uint32(S))=base.I64_extend_i32_u(hb<<7&16256|dg)
T=2
goto f
a9: *_i64(a,uint32(S))=base.I64_extend_i32_u(a3|dg<<7&16256)
T=3
goto f
ba: *_i64(a,uint32(S))=base.I64_extend_i32_u(bJ|a3<<7)
T=4
goto f
bb: *_i64(a,uint32(S))=base.I64_extend_i32_u(dh|bJ<<7)|base.I64_extend_i32_u(int32(uint32(a3)>>18))<<32
T=5
goto f
bc: *_i64(a,uint32(S))=base.I64_extend_i32_u(di|dh<<7&266354560)|base.I64_extend_i32_u(int32(uint32(bK)>>18))<<32
T=6
goto f
bd:hk=7
*_i64(a,uint32(S))=base.I64_extend_i32_u(hj&-266354561|di<<(uint(hk)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(bK)>>11))<<32
T=hk
goto f
be: *_i64(a,uint32(S))=base.I64_extend_i32_u(hm&-266354561|hn<<7)|base.I64_extend_i32_u(int32(uint32(bK)>>4))<<32
T=8
goto f
bf: *_i32(a,uint32(l0)+44)=267
hp= *_i32(a,uint32(l0))
m2= *_i32(a,uint32(hp)+12)
*_i32(a,uint32(b)+120)=m2
*_i64(a,uint32(b)+112)=eR
Fn24032(m,hp,9593092,b+112)
a=m.M
m3=m.ExcPending
if m3!=0{goto a
}
goto t
cf:if dj!=0{goto cg
}
ch:bM=B+bL
aF=a4-g4
if uint32(aF)<=127{goto ci
}
if uint32(aF)<=16383{goto cj
}
au=base.I64_extend_i32_s(aF)
if uint64(au)<=72057594037927935{goto ck
}
*_u8(a,uint32(e)+8)=uint8(au)
dr=base.I32_wrap_i64(au)
aw=128
nj=int32(uint32(dr)>>8)|aw
*_u8(a,uint32(e)+7)=uint8(nj)
nk=int32(uint32(dr)>>15)|aw
*_u8(a,uint32(e)+6)=uint8(nk)
nl=int32(uint32(dr)>>22)|aw
*_u8(a,uint32(e)+5)=uint8(nl)
nm=base.I32_wrap_i64(int64(uint64(au)>>29))|aw
*_u8(a,uint32(e)+4)=uint8(nm)
nn=base.I32_wrap_i64(int64(uint64(au)>>36))|aw
*_u8(a,uint32(e)+3)=uint8(nn)
no=base.I32_wrap_i64(int64(uint64(au)>>43))|aw
*_u8(a,uint32(e)+2)=uint8(no)
np=base.I32_wrap_i64(int64(uint64(au)>>50))|aw
*_u8(a,uint32(e)+1)=uint8(np)
nq=base.I32_wrap_i64(int64(uint64(au)>>57))|aw
*_u8(a,uint32(e))=uint8(nq)
hA=9
cl:a7=hA
O:hB= *_i32(a,uint32(i)+4)
if hB<=bM{aH=a7
aI=e
goto A
}
hC=hB-bM
if hC!=0{goto cm
}
cn:nr= *_i32(a,uint32(i)+4)
aH=nr+(a7-bM)
aI=e
goto A
bg:dj=a0-B+2
e=Fn22859(m,base.I64_extend_i32_s(dj))
a=m.M
m7=m.ExcPending
if m7!=0{goto a
}
if e!=0{goto cf
}
goto bh
cg:base.MemoryFill(m,e,int32(0),dj)
goto ch
ci: *_u8(a,uint32(e))=uint8(aF)
a7=1
goto O
cj:m8=aF&127
*_u8(a,uint32(e)+1)=uint8(m8)
m9=int32(uint32(aF)>>7)|128
*_u8(a,uint32(e))=uint8(m9)
a7=2
goto O
ck:na=m.G0
a5=na-16
eS=au
a6=1
dk=a5+3
bN=0
co:nb=base.I32_wrap_i64(eS)|128
*_u8(a,uint32(bN+(a5+6)))=uint8(nb)
dl=1
dm=bN+dl
lg=int64(uint64(eS)>>7)
if lg!=0{eS=lg
a6=a6+dl
dk=dk+dl
bN=dm
goto co
}
nc=int32(*_u8(a,uint32(a5)+6))
nd=nc&127
*_u8(a,uint32(a5)+6)=uint8(nd)
hq=a6&3
hr=0
if 4<=uint32(a6){goto cp
}
hw=bN
hx=hr
cq:do=e+hx
dp=a5+6+hw
hy=hq
cr:ni=int32(*_u8(a,uint32(dp)))
*_u8(a,uint32(do))=uint8(ni)
dq=1
hz=hy-dq
if hz!=0{do=do+dq
dp=dp-dq
hy=hz
goto cr
}
cs:hA=dm
goto cl
cp:aG=dk
dn=hr
ct:bO=e+dn
hs=3
ne=int32(*_u8(a,uint32(aG+hs)))
*_u8(a,uint32(bO))=uint8(ne)
ht=1
hu=2
nf=int32(*_u8(a,uint32(aG+hu)))
*_u8(a,uint32(bO+ht))=uint8(nf)
ng=int32(*_u8(a,uint32(aG+ht)))
*_u8(a,uint32(bO+hu))=uint8(ng)
nh=int32(*_u8(a,uint32(aG)))
*_u8(a,uint32(bO+hs))=uint8(nh)
hv=4
bP=dn+hv
if a6&-4!=bP{aG=aG-hv
dn=bP
goto ct
}
if hq==0{goto cs
}
hw=bP^ -1+dm
hx=bP
goto cq
cm:base.MemoryCopy(m,a7+e,bM+q,hC)
goto cn
b7:base.MemoryCopy(m,q+4,aE+q,hD)
goto b8
b9:nw=1024
*_u16(a,uint32(q))=uint16(nw)
goto ca
cb:if aH!=0{goto cu
}
cv:hF=aJ+aH
goto cc
cu:base.MemoryCopy(m,aJ+q,aI,aH)
goto cv
cd:nx= *(*int32)(unsafe.Add(a,_consts[47]))
if nx!=0{goto cw
}
cx:nF= *(*int32)(unsafe.Add(a,_consts[48]))
m.T0[nF].(func(*base.Module,int32))(m,aI)
a=m.M
nG=m.ExcPending
if nG!=0{goto a
}
goto ce
cw:ny= *(*int32)(unsafe.Add(a,_consts[49]))
nz=m.T0[ny].(func(*base.Module,int32)int32)(m,aI)
a=m.M
nA=m.ExcPending
if nA!=0{goto a
}
nB=28166848
nC= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[50]))=nC-nz
nD=28166884
nE= *(*int32)(unsafe.Add(a,_consts[51]))
*(*int32)(unsafe.Add(a,_consts[51]))=nE-1
goto cx
cy:dO= *_i32(a,uint32(d)+8)
om= *_i32(a,uint32(d)+40)
if dO!=om{goto P
}
on= *_i32(a,uint32(d)+44)
if p!=on{goto P
}
if A<=0{goto cz
}
dP=0
dQ=dP
dR=dP
dS=dP
cA:u=dQ+l
iD=int32(*_i8(a,uint32(u)))
dT=iD&255
if 0<=iD{b4=dT
b5=1
goto D
}
iE=int32(*_i8(a,uint32(u)+1))
iF=iE&255
if 0<=iE{goto cB
}
iG=int32(*_i8(a,uint32(u)+2))
if 0<=iG{goto cC
}
Z=b+184
dU=int32(*_i8(a,uint32(u)))
if 0<=dU{goto cD
}
iH=255
iI=dU&iH
iJ=int32(*_i8(a,uint32(u)+1))
dV=iJ&iH
if 0<=iJ{goto cE
}
iK=int32(*_i8(a,uint32(u)+2))
bd=(iK&127|iI<<14)&2080895
if 0<=iK{goto cF
}
iL=int32(*_i8(a,uint32(u)+3))
b2=(dV<<14|iL&127)&2080895
if 0<=iL{goto cG
}
iM=int32(*_u8(a,uint32(u)+4))
dW=iM|bd<<14
iN=base.I32_extend8_s(iM)
if 0<=iN{goto cH
}
iO=int32(*_i8(a,uint32(u)+5))
dX=iO&255|b2<<14
b3=b2|bd<<7
if 0<=iO{goto cI
}
iP=int32(*_i8(a,uint32(u)+6))
iQ=iP&255|dW<<14
if 0<=iP{goto cJ
}
iS=int32(*_i8(a,uint32(u)+7))
iT=iS&255|dX<<14
iU=iQ&2080895
if 0<=iS{goto cK
}
oo=int32(*_u8(a,uint32(u)+8))
iV=15
*_i64(a,uint32(Z))=base.I64_extend_i32_u(iT<<8&532709120|(oo|iU<<(uint(iV)%32)))|base.I64_extend_i32_u(int32(uint32(iN)>>3)&iV|b3<<4)<<32
aa=9
k:op= *_i32(a,uint32(b)+184)
b4=op&2147483647
b5=aa
D:dY=b4+dR
if uint32(p)<uint32(dY){goto cL
}
iW=dS+1
iX=dQ+b5
if iX<A{dQ=iX
dR=dY
dS=iW
goto cA
}
iY=dY
iZ=iW
cM:C=iY
dZ=base.B2i32(iZ==1)
cN:if f==k{goto cO
}
ab=f+c
ac=b+160
d0=int32(*_i8(a,uint32(ab)))
if 0<=d0{goto cP
}
i0=255
i1=d0&i0
i2=int32(*_i8(a,uint32(ab)+1))
d1=i2&i0
if 0<=i2{goto cQ
}
i3=int32(*_i8(a,uint32(ab)+2))
be=(i3&127|i1<<14)&2080895
if 0<=i3{goto cR
}
i4=int32(*_i8(a,uint32(ab)+3))
b6=(d1<<14|i4&127)&2080895
if 0<=i4{goto cS
}
i5=int32(*_u8(a,uint32(ab)+4))
d2=i5|be<<14
i6=base.I32_extend8_s(i5)
if 0<=i6{goto cT
}
i7=int32(*_i8(a,uint32(ab)+5))
d3=i7&255|b6<<14
b7=b6|be<<7
if 0<=i7{goto cU
}
i8=int32(*_i8(a,uint32(ab)+6))
i9=i8&255|d2<<14
if 0<=i8{goto cV
}
jb=int32(*_i8(a,uint32(ab)+7))
jc=jb&255|d3<<14
jd=i9&2080895
if 0<=jb{goto cW
}
oq=int32(*_u8(a,uint32(ab)+8))
je=15
*_i64(a,uint32(ac))=base.I64_extend_i32_u(jc<<8&532709120|(oq|jd<<(uint(je)%32)))|base.I64_extend_i32_u(int32(uint32(i6)>>3)&je|b7<<4)<<32
ad=9
l:jf=ad+f
ae=c+jf
af=b+152
d4=int32(*_i8(a,uint32(ae)))
if 0<=d4{goto cX
}
jg=255
jh=d4&jg
ji=int32(*_i8(a,uint32(ae)+1))
d5=ji&jg
if 0<=ji{goto cY
}
jj=int32(*_i8(a,uint32(ae)+2))
bf=(jj&127|jh<<14)&2080895
if 0<=jj{goto cZ
}
jk=int32(*_i8(a,uint32(ae)+3))
b8=(d5<<14|jk&127)&2080895
if 0<=jk{goto c0
}
jl=int32(*_u8(a,uint32(ae)+4))
d6=jl|bf<<14
jm=base.I32_extend8_s(jl)
if 0<=jm{goto c1
}
jn=int32(*_i8(a,uint32(ae)+5))
d7=jn&255|b8<<14
b9=b8|bf<<7
if 0<=jn{goto c2
}
jo=int32(*_i8(a,uint32(ae)+6))
jp=jo&255|d6<<14
if 0<=jo{goto c3
}
jr=int32(*_i8(a,uint32(ae)+7))
js=jr&255|d7<<14
jt=jp&2080895
if 0<=jr{goto c4
}
or=int32(*_u8(a,uint32(ae)+8))
ju=15
*_i64(a,uint32(af))=base.I64_extend_i32_u(js<<8&532709120|(or|jt<<(uint(ju)%32)))|base.I64_extend_i32_u(int32(uint32(jm)>>3)&ju|b9<<4)<<32
ag=9
m:if dZ==0{goto c5
}
ec=C
cA=0
c6:cc=jf+ag
ak=ec+c
al=b+168
ed=int32(*_i8(a,uint32(ak)))
if 0<=ed{goto c7
}
jK=255
jL=ed&jK
jM=int32(*_i8(a,uint32(ak)+1))
ee=jM&jK
if 0<=jM{goto c8
}
jN=int32(*_i8(a,uint32(ak)+2))
bh=(jN&127|jL<<14)&2080895
if 0<=jN{goto c9
}
jO=int32(*_i8(a,uint32(ak)+3))
cd=(ee<<14|jO&127)&2080895
if 0<=jO{goto da
}
jP=int32(*_u8(a,uint32(ak)+4))
ef=jP|bh<<14
jQ=base.I32_extend8_s(jP)
if 0<=jQ{goto db
}
jR=int32(*_i8(a,uint32(ak)+5))
eg=jR&255|cd<<14
ce=cd|bh<<7
if 0<=jR{goto dc
}
jS=int32(*_i8(a,uint32(ak)+6))
jT=jS&255|ef<<14
if 0<=jS{goto dd
}
jV=int32(*_i8(a,uint32(ak)+7))
jW=jV&255|eg<<14
jX=jT&2080895
if 0<=jV{goto de
}
ot=int32(*_u8(a,uint32(ak)+8))
jY=15
*_i64(a,uint32(al))=base.I64_extend_i32_u(jW<<8&532709120|(ot|jX<<(uint(jY)%32)))|base.I64_extend_i32_u(int32(uint32(jQ)>>3)&jY|ce<<4)<<32
am=9
n:li=base.I64_extend_i32_s(k)
bo= *_i64(a,uint32(b)+160)
if uint64(cA)<uint64(bo){goto df
}
aA=bo
dg:lj=bo-aA
eU= *_i64(a,uint32(b)+152)
aP=lj+eU
if base.B2i32(uint64(aP+base.I64_extend_i32_s(ec+am))<=uint64(li))&base.B2i32(uint64(eU+base.I64_extend_i32_s(cc))<=uint64(li))==0{goto dh
}
if dZ==0{goto di
}
ei=C
dj:cg=c+ei
if uint64(aP)<=127{goto dk
}
if uint64(aP)<=16383{goto dl
}
oB=Fn23282(m,cg,aP)
a=m.M
ej=oB
Q:ch=ej+ei
qk=int64(*_i32(a,uint32(d)+76))
if uint64(qk)<uint64(bo){goto dm
}
if uint64(bo)<=uint64(cA){ci=ch
goto R
}
ek=base.I32_wrap_i64(lj)
if ek!=0{goto dn
}
do:ci=ek+ch
R:cj=base.I32_wrap_i64(eU)
if cj!=0{goto dp
}
dq:y=cj+cc
z=cj+ci
ar=f
goto g
S:il=0
if f==k{goto dr
}
W=f+c
X=b+184
dJ=int32(*_i8(a,uint32(W)))
if 0<=dJ{goto ds
}
im=255
in=dJ&im
io=int32(*_i8(a,uint32(W)+1))
dK=io&im
if 0<=io{goto dt
}
ip=int32(*_i8(a,uint32(W)+2))
bc=(ip&127|in<<14)&2080895
if 0<=ip{goto du
}
iq=int32(*_i8(a,uint32(W)+3))
bZ=(dK<<14|iq&127)&2080895
if 0<=iq{goto dv
}
ir=int32(*_u8(a,uint32(W)+4))
dL=ir|bc<<14
is=base.I32_extend8_s(ir)
if 0<=is{goto dw
}
it=int32(*_i8(a,uint32(W)+5))
dM=it&255|bZ<<14
b0=bZ|bc<<7
if 0<=it{goto dx
}
iu=int32(*_i8(a,uint32(W)+6))
iv=iu&255|dL<<14
if 0<=iu{goto dy
}
ix=int32(*_i8(a,uint32(W)+7))
iy=ix&255|dM<<14
iz=iv&2080895
if 0<=ix{goto dz
}
oi=int32(*_u8(a,uint32(W)+8))
iA=15
*_i64(a,uint32(X))=base.I64_extend_i32_u(iy<<8&532709120|(oi|iz<<(uint(iA)%32)))|base.I64_extend_i32_u(int32(uint32(is)>>3)&iA|b0<<4)<<32
Y=9
o:b1=p+c
qh= *_i64(a,uint32(b)+184)
qi= *_i64(a,uint32(b)+176)
bn=qh+qi
if uint64(bn)<=127{goto dA
}
if uint64(bn)<=16383{goto dB
}
ol=Fn23282(m,b1,bn)
a=m.M
dN=ol
T:y=f+Y
z=dN+p
ar=il
goto g
U:if bV!=0{goto cy
}
goto S
bk:nT=base.B2i32(f==k)
if f==k{bV=bQ
goto V
}
if A<=0{bV=bQ
goto V
}
hH=0
dt=hH
hI=bQ
hJ=hH
dC:t=dt+l
hK=int32(*_i8(a,uint32(t)))
du=hK&255
if 0<=hK{bT=du
bU=1
goto E
}
hL=int32(*_i8(a,uint32(t)+1))
hM=hL&255
if 0<=hL{goto dD
}
hN=int32(*_i8(a,uint32(t)+2))
if 0<=hN{goto dE
}
U=b+184
dv=int32(*_i8(a,uint32(t)))
if 0<=dv{goto dF
}
hO=255
hP=dv&hO
hQ=int32(*_i8(a,uint32(t)+1))
dw=hQ&hO
if 0<=hQ{goto dG
}
hR=int32(*_i8(a,uint32(t)+2))
a9=(hR&127|hP<<14)&2080895
if 0<=hR{goto dH
}
hS=int32(*_i8(a,uint32(t)+3))
bR=(dw<<14|hS&127)&2080895
if 0<=hS{goto dI
}
hT=int32(*_u8(a,uint32(t)+4))
dx=hT|a9<<14
hU=base.I32_extend8_s(hT)
if 0<=hU{goto dJ
}
hV=int32(*_i8(a,uint32(t)+5))
dy=hV&255|bR<<14
bS=bR|a9<<7
if 0<=hV{goto dK
}
hW=int32(*_i8(a,uint32(t)+6))
hX=hW&255|dx<<14
if 0<=hW{goto dL
}
hZ=int32(*_i8(a,uint32(t)+7))
h0=hZ&255|dy<<14
h1=hX&2080895
if 0<=hZ{goto dM
}
nU=int32(*_u8(a,uint32(t)+8))
h2=15
*_i64(a,uint32(U))=base.I64_extend_i32_u(h0<<8&532709120|(nU|h1<<(uint(h2)%32)))|base.I64_extend_i32_u(int32(uint32(hU)>>3)&h2|bS<<4)<<32
V=9
p:nV= *_i32(a,uint32(b)+184)
bT=nV&2147483647
bU=V
E:h3=bT+hJ
if h3==f{goto dN
}
dz=hI
dO:h4=dt+bU
if h4<A{dt=h4
hI=dz
hJ=h3
goto dC
}
bV=dz
V:nW=int32(*_u8(a,uint32(c)+1))
nX=int32(*_u8(a,uint32(c)))
if p!=nW|nX<<8{goto U
}
if bV|nT==0{goto S
}
h5=0
*_u16(a,uint32(c))=uint16(h5)
nY=int32(*_u8(a,uint32(d)+100))
if nY==h5{goto U
}
goto bl
dD:bT=du<<7&16256|hM
bU=2
goto E
dE:bT=hM<<7&16256|du<<14&2080768|hN
bU=3
goto E
dF: *_i64(a,uint32(U))=base.I64_extend_i32_u(dv)&255
V=1
goto p
dG: *_i64(a,uint32(U))=base.I64_extend_i32_u(hP<<7&16256|dw)
V=2
goto p
dH: *_i64(a,uint32(U))=base.I64_extend_i32_u(a9|dw<<7&16256)
V=3
goto p
dI: *_i64(a,uint32(U))=base.I64_extend_i32_u(bR|a9<<7)
V=4
goto p
dJ: *_i64(a,uint32(U))=base.I64_extend_i32_u(dx|bR<<7)|base.I64_extend_i32_u(int32(uint32(a9)>>18))<<32
V=5
goto p
dK: *_i64(a,uint32(U))=base.I64_extend_i32_u(dy|dx<<7&266354560)|base.I64_extend_i32_u(int32(uint32(bS)>>18))<<32
V=6
goto p
dL:hY=7
*_i64(a,uint32(U))=base.I64_extend_i32_u(hX&-266354561|dy<<(uint(hY)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(bS)>>11))<<32
V=hY
goto p
dM: *_i64(a,uint32(U))=base.I64_extend_i32_u(h0&-266354561|h1<<7)|base.I64_extend_i32_u(int32(uint32(bS)>>4))<<32
V=8
goto p
dN:dz=1
goto dO
bm: *_u8(a,uint32(g))=uint8(j)
dI=1
goto N
bn:h6=base.I32_wrap_i64(j)
nZ=h6&127
*_u8(a,uint32(g)+1)=uint8(nZ)
n0=int32(uint32(h6)>>7)|128
*_u8(a,uint32(g))=uint8(n0)
dI=2
goto N
bo:n1=m.G0
ba=n1-16
eT=j
bb=1
dA=ba+3
bW=0
dP:n2=base.I32_wrap_i64(eT)|128
*_u8(a,uint32(bW+(ba+6)))=uint8(n2)
dB=1
dC=bW+dB
lh=int64(uint64(eT)>>7)
if lh!=0{eT=lh
bb=bb+dB
dA=dA+dB
bW=dC
goto dP
}
n3=int32(*_u8(a,uint32(ba)+6))
n4=n3&127
*_u8(a,uint32(ba)+6)=uint8(n4)
h7=bb&3
h8=0
if 4<=uint32(bb){goto dQ
}
id=bW
ie=h8
dR:dE=g+ie
dF=ba+6+id
ig=h7
dS:n9=int32(*_u8(a,uint32(dF)))
*_u8(a,uint32(dE))=uint8(n9)
dG=1
ih=ig-dG
if ih!=0{dE=dE+dG
dF=dF-dG
ig=ih
goto dS
}
dT:ii=dC
goto bp
dQ:aK=dA
dD=h8
dU:bX=g+dD
h9=3
n5=int32(*_u8(a,uint32(aK+h9)))
*_u8(a,uint32(bX))=uint8(n5)
ia=1
ib=2
n6=int32(*_u8(a,uint32(aK+ib)))
*_u8(a,uint32(bX+ia))=uint8(n6)
n7=int32(*_u8(a,uint32(aK+ia)))
*_u8(a,uint32(bX+ib))=uint8(n7)
n8=int32(*_u8(a,uint32(aK)))
*_u8(a,uint32(bX+h9))=uint8(n8)
ic=4
bY=dD+ic
if bb&-4!=bY{aK=aK-ic
dD=bY
goto dU
}
if h7==0{goto dT
}
id=bY^ -1+dC
ie=bY
goto dR
dr:y=k
z=p
ar=il
goto g
ds: *_i64(a,uint32(X))=base.I64_extend_i32_u(dJ)&255
Y=1
goto o
dt: *_i64(a,uint32(X))=base.I64_extend_i32_u(in<<7&16256|dK)
Y=2
goto o
du: *_i64(a,uint32(X))=base.I64_extend_i32_u(bc|dK<<7&16256)
Y=3
goto o
dv: *_i64(a,uint32(X))=base.I64_extend_i32_u(bZ|bc<<7)
Y=4
goto o
dw: *_i64(a,uint32(X))=base.I64_extend_i32_u(dL|bZ<<7)|base.I64_extend_i32_u(int32(uint32(bc)>>18))<<32
Y=5
goto o
dx: *_i64(a,uint32(X))=base.I64_extend_i32_u(dM|dL<<7&266354560)|base.I64_extend_i32_u(int32(uint32(b0)>>18))<<32
Y=6
goto o
dy:iw=7
*_i64(a,uint32(X))=base.I64_extend_i32_u(iv&-266354561|dM<<(uint(iw)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(b0)>>11))<<32
Y=iw
goto o
dz: *_i64(a,uint32(X))=base.I64_extend_i32_u(iy&-266354561|iz<<7)|base.I64_extend_i32_u(int32(uint32(b0)>>4))<<32
Y=8
goto o
dA: *_u8(a,uint32(b1))=uint8(bn)
dN=1
goto T
dB:iB=base.I32_wrap_i64(bn)
oj=iB&127
*_u8(a,uint32(b1)+1)=uint8(oj)
ok=int32(uint32(iB)>>7)|128
*_u8(a,uint32(b1))=uint8(ok)
dN=2
goto T
P:el=0
if p!=4{goto dV
}
lk=base.I64_extend_i32_u(bq)<<37
em=dO-1
bp=base.I64_extend_i32_s(dO)-1
dW:ql=int64(*_i32(a,uint32(d)+40))
if bp<=ql{goto F
}
ll=bp+lk
an=Fn24094(m,l0,ll)
a=m.M
oF=m.ExcPending
if oF!=0{goto a
}
if an==0{goto F
}
en= *_i32(a,uint32(an)+4)
if en<=3{goto dX
}
j3= *_i32(a,uint32(an))
oH=int32(*_u8(a,uint32(j3)+2))
oI=int32(*_u8(a,uint32(j3)+3))
j4=oH<<8|oI
*_i32(a,uint32(an)+8)=j4
eo=j4
dY:if base.B2i32(eo<=en)&base.B2i32(4<=eo)==0{goto dZ
}
oV= *(*int32)(unsafe.Add(a,_consts[47]))
if oV!=0{goto d0
}
d1:o3= *(*int32)(unsafe.Add(a,_consts[48]))
m.T0[o3].(func(*base.Module,int32))(m,an)
a=m.M
o4=m.ExcPending
if o4!=0{goto a
}
if en==4{em=em-1
bp=bp-1
goto dW
}
F:j6=4
o5= *_i32(a,uint32(d)+40)
if o5!=em{y=f
z=j6
ar=el
goto g
}
o6=m.G0
bi=o6-16
m.G0=bi
eV=bp+lk
ay=Fn24094(m,l0,eV)
a=m.M
o7=m.ExcPending
if o7!=0{goto a
}
if ay==0{goto d2
}
j7= *_i32(a,uint32(ay)+4)
if j7<=3{goto d3
}
j8= *_i32(a,uint32(ay))
o9=int32(*_u8(a,uint32(j8)+2))
pa=int32(*_u8(a,uint32(j8)+3))
j9=o9<<8|pa
*_i32(a,uint32(ay)+8)=j9
ep=j9
d4:if ep<4{goto W
}
if j7<ep{goto W
}
ao=ay
X:m.G0=bi+16
if ao==0{goto w
}
ck= *_i32(a,uint32(ao)+8)
pn= *_i32(a,uint32(d)+44)
if ck!=pn{goto w
}
po= *_i32(a,uint32(ao)+4)
kb= *_i32(a,uint32(ao))
kc=kb+ck
aC=0
lm=0
d5:v=kc+aC
kd=int32(*_i8(a,uint32(v)))
eq=kd&255
if 0<=kd{cn=eq
co=1
goto G
}
ke=int32(*_i8(a,uint32(v)+1))
kf=ke&255
if 0<=ke{goto d6
}
kg=int32(*_i8(a,uint32(v)+2))
if 0<=kg{goto d7
}
ap=b+184
er=int32(*_i8(a,uint32(v)))
if 0<=er{goto d8
}
kh=255
ki=er&kh
kj=int32(*_i8(a,uint32(v)+1))
es=kj&kh
if 0<=kj{goto d9
}
kk=int32(*_i8(a,uint32(v)+2))
bj=(kk&127|ki<<14)&2080895
if 0<=kk{goto ea
}
kl=int32(*_i8(a,uint32(v)+3))
cl=(es<<14|kl&127)&2080895
if 0<=kl{goto eb
}
km=int32(*_u8(a,uint32(v)+4))
et=km|bj<<14
kn=base.I32_extend8_s(km)
if 0<=kn{goto ec
}
ko=int32(*_i8(a,uint32(v)+5))
eu=ko&255|cl<<14
cm=cl|bj<<7
if 0<=ko{goto ed
}
kp=int32(*_i8(a,uint32(v)+6))
kq=kp&255|et<<14
if 0<=kp{goto ee
}
ks=int32(*_i8(a,uint32(v)+7))
kt=ks&255|eu<<14
ku=kq&2080895
if 0<=ks{goto ef
}
pp=int32(*_u8(a,uint32(v)+8))
kv=15
*_i64(a,uint32(ap))=base.I64_extend_i32_u(kt<<8&532709120|(pp|ku<<(uint(kv)%32)))|base.I64_extend_i32_u(int32(uint32(kn)>>3)&kv|cm<<4)<<32
aq=9
q:pq= *_i32(a,uint32(b)+184)
cn=pq&2147483647
co=aq
G:eW=lm+base.I64_extend_i32_u(cn)
kw=co+aC
if kw<po-ck{aC=kw
lm=eW
goto d5
}
if base.I64_extend_i32_s(ck)<eW{goto eg
}
cp=base.I32_wrap_i64(eW)
if aC!=0{goto eh
}
ei:pt= *_i32(a,uint32(ao))
ky=8
pu=cp<<(uint(ky)%32)|int32(uint32(cp&65280)>>(uint(ky)%32))
*_u16(a,uint32(pt)+2)=uint16(pu)
pv= *_i32(a,uint32(ao))
Fn24056(m,l0,eV,pv,cp+aC)
a=m.M
pw=m.ExcPending
if pw!=0{goto a
}
if aC!=0{goto w
}
px= *_i32(a,uint32(d)+40)
Fn24134(m,l0,bq,px)
a=m.M
py=m.ExcPending
if py!=0{goto a
}
w:Fn22860(m,ao)
a=m.M
pz=m.ExcPending
if pz!=0{goto a
}
y=f
z=j6
ar=el
goto g
cz:iC=0
C=iC
dZ=iC
goto cN
cB:b4=dT<<7&16256|iF
b5=2
goto D
cC:b4=iF<<7&16256|dT<<14&2080768|iG
b5=3
goto D
cD: *_i64(a,uint32(Z))=base.I64_extend_i32_u(dU)&255
aa=1
goto k
cE: *_i64(a,uint32(Z))=base.I64_extend_i32_u(iI<<7&16256|dV)
aa=2
goto k
cF: *_i64(a,uint32(Z))=base.I64_extend_i32_u(bd|dV<<7&16256)
aa=3
goto k
cG: *_i64(a,uint32(Z))=base.I64_extend_i32_u(b2|bd<<7)
aa=4
goto k
cH: *_i64(a,uint32(Z))=base.I64_extend_i32_u(dW|b2<<7)|base.I64_extend_i32_u(int32(uint32(bd)>>18))<<32
aa=5
goto k
cI: *_i64(a,uint32(Z))=base.I64_extend_i32_u(dX|dW<<7&266354560)|base.I64_extend_i32_u(int32(uint32(b3)>>18))<<32
aa=6
goto k
cJ:iR=7
*_i64(a,uint32(Z))=base.I64_extend_i32_u(iQ&-266354561|dX<<(uint(iR)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(b3)>>11))<<32
aa=iR
goto k
cK: *_i64(a,uint32(Z))=base.I64_extend_i32_u(iT&-266354561|iU<<7)|base.I64_extend_i32_u(int32(uint32(b3)>>4))<<32
aa=8
goto k
cL:iY=dR
iZ=dS
goto cM
cO:y=k
z=C
ar=C
goto g
cP: *_i64(a,uint32(ac))=base.I64_extend_i32_u(d0)&255
ad=1
goto l
cQ: *_i64(a,uint32(ac))=base.I64_extend_i32_u(i1<<7&16256|d1)
ad=2
goto l
cR: *_i64(a,uint32(ac))=base.I64_extend_i32_u(be|d1<<7&16256)
ad=3
goto l
cS: *_i64(a,uint32(ac))=base.I64_extend_i32_u(b6|be<<7)
ad=4
goto l
cT: *_i64(a,uint32(ac))=base.I64_extend_i32_u(d2|b6<<7)|base.I64_extend_i32_u(int32(uint32(be)>>18))<<32
ad=5
goto l
cU: *_i64(a,uint32(ac))=base.I64_extend_i32_u(d3|d2<<7&266354560)|base.I64_extend_i32_u(int32(uint32(b7)>>18))<<32
ad=6
goto l
cV:ja=7
*_i64(a,uint32(ac))=base.I64_extend_i32_u(i9&-266354561|d3<<(uint(ja)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(b7)>>11))<<32
ad=ja
goto l
cW: *_i64(a,uint32(ac))=base.I64_extend_i32_u(jc&-266354561|jd<<7)|base.I64_extend_i32_u(int32(uint32(b7)>>4))<<32
ad=8
goto l
cX: *_i64(a,uint32(af))=base.I64_extend_i32_u(d4)&255
ag=1
goto m
cY: *_i64(a,uint32(af))=base.I64_extend_i32_u(jh<<7&16256|d5)
ag=2
goto m
cZ: *_i64(a,uint32(af))=base.I64_extend_i32_u(bf|d5<<7&16256)
ag=3
goto m
c0: *_i64(a,uint32(af))=base.I64_extend_i32_u(b8|bf<<7)
ag=4
goto m
c1: *_i64(a,uint32(af))=base.I64_extend_i32_u(d6|b8<<7)|base.I64_extend_i32_u(int32(uint32(bf)>>18))<<32
ag=5
goto m
c2: *_i64(a,uint32(af))=base.I64_extend_i32_u(d7|d6<<7&266354560)|base.I64_extend_i32_u(int32(uint32(b9)>>18))<<32
ag=6
goto m
c3:jq=7
*_i64(a,uint32(af))=base.I64_extend_i32_u(jp&-266354561|d7<<(uint(jq)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(b9)>>11))<<32
ag=jq
goto m
c4: *_i64(a,uint32(af))=base.I64_extend_i32_u(js&-266354561|jt<<7)|base.I64_extend_i32_u(int32(uint32(b9)>>4))<<32
ag=8
goto m
c5:ah=C+c
ai=b+184
d8=int32(*_i8(a,uint32(ah)))
if 0<=d8{goto ej
}
jv=255
jw=d8&jv
jx=int32(*_i8(a,uint32(ah)+1))
d9=jx&jv
if 0<=jx{goto ek
}
jy=int32(*_i8(a,uint32(ah)+2))
bg=(jy&127|jw<<14)&2080895
if 0<=jy{goto el
}
jz=int32(*_i8(a,uint32(ah)+3))
ca=(d9<<14|jz&127)&2080895
if 0<=jz{goto em
}
jA=int32(*_u8(a,uint32(ah)+4))
ea=jA|bg<<14
jB=base.I32_extend8_s(jA)
if 0<=jB{goto en
}
jC=int32(*_i8(a,uint32(ah)+5))
eb=jC&255|ca<<14
cb=ca|bg<<7
if 0<=jC{goto eo
}
jD=int32(*_i8(a,uint32(ah)+6))
jE=jD&255|ea<<14
if 0<=jD{goto ep
}
jG=int32(*_i8(a,uint32(ah)+7))
jH=jG&255|eb<<14
jI=jE&2080895
if 0<=jG{goto eq
}
os=int32(*_u8(a,uint32(ah)+8))
jJ=15
*_i64(a,uint32(ai))=base.I64_extend_i32_u(jH<<8&532709120|(os|jI<<(uint(jJ)%32)))|base.I64_extend_i32_u(int32(uint32(jB)>>3)&jJ|cb<<4)<<32
aj=9
r:qj= *_i64(a,uint32(b)+184)
ec=aj+C
cA=qj
goto c6
ej: *_i64(a,uint32(ai))=base.I64_extend_i32_u(d8)&255
aj=1
goto r
ek: *_i64(a,uint32(ai))=base.I64_extend_i32_u(jw<<7&16256|d9)
aj=2
goto r
el: *_i64(a,uint32(ai))=base.I64_extend_i32_u(bg|d9<<7&16256)
aj=3
goto r
em: *_i64(a,uint32(ai))=base.I64_extend_i32_u(ca|bg<<7)
aj=4
goto r
en: *_i64(a,uint32(ai))=base.I64_extend_i32_u(ea|ca<<7)|base.I64_extend_i32_u(int32(uint32(bg)>>18))<<32
aj=5
goto r
eo: *_i64(a,uint32(ai))=base.I64_extend_i32_u(eb|ea<<7&266354560)|base.I64_extend_i32_u(int32(uint32(cb)>>18))<<32
aj=6
goto r
ep:jF=7
*_i64(a,uint32(ai))=base.I64_extend_i32_u(jE&-266354561|eb<<(uint(jF)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(cb)>>11))<<32
aj=jF
goto r
eq: *_i64(a,uint32(ai))=base.I64_extend_i32_u(jH&-266354561|jI<<7)|base.I64_extend_i32_u(int32(uint32(cb)>>4))<<32
aj=8
goto r
c7: *_i64(a,uint32(al))=base.I64_extend_i32_u(ed)&255
am=1
goto n
c8: *_i64(a,uint32(al))=base.I64_extend_i32_u(jL<<7&16256|ee)
am=2
goto n
c9: *_i64(a,uint32(al))=base.I64_extend_i32_u(bh|ee<<7&16256)
am=3
goto n
da: *_i64(a,uint32(al))=base.I64_extend_i32_u(cd|bh<<7)
am=4
goto n
db: *_i64(a,uint32(al))=base.I64_extend_i32_u(ef|cd<<7)|base.I64_extend_i32_u(int32(uint32(bh)>>18))<<32
am=5
goto n
dc: *_i64(a,uint32(al))=base.I64_extend_i32_u(eg|ef<<7&266354560)|base.I64_extend_i32_u(int32(uint32(ce)>>18))<<32
am=6
goto n
dd:jU=7
*_i64(a,uint32(al))=base.I64_extend_i32_u(jT&-266354561|eg<<(uint(jU)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(ce)>>11))<<32
am=jU
goto n
de: *_i64(a,uint32(al))=base.I64_extend_i32_u(jW&-266354561|jX<<7)|base.I64_extend_i32_u(int32(uint32(ce)>>4))<<32
am=8
goto n
df:aA=cA
goto dg
dh: *_i32(a,uint32(l0)+44)=267
jZ= *_i32(a,uint32(l0))
ou= *_i32(a,uint32(jZ)+12)
*_i32(a,uint32(b)+16)=ou
Fn24032(m,jZ,9593061,b+16)
a=m.M
ov=m.ExcPending
if ov!=0{goto a
}
y=cc
z=C
ar=f
goto g
di:cf=c+C
if uint64(aA)<=127{goto er
}
if uint64(aA)<=16383{goto es
}
oy=Fn23282(m,cf,aA)
a=m.M
eh=oy
Y:ei=eh+C
goto dj
er: *_u8(a,uint32(cf))=uint8(aA)
eh=1
goto Y
es:j0=base.I32_wrap_i64(aA)
ow=j0&127
*_u8(a,uint32(cf)+1)=uint8(ow)
ox=int32(uint32(j0)>>7)|128
*_u8(a,uint32(cf))=uint8(ox)
eh=2
goto Y
dk: *_u8(a,uint32(cg))=uint8(aP)
ej=1
goto Q
dl:j1=base.I32_wrap_i64(aP)
oz=j1&127
*_u8(a,uint32(cg)+1)=uint8(oz)
oA=int32(uint32(j1)>>7)|128
*_u8(a,uint32(cg))=uint8(oA)
ej=2
goto Q
dm: *_i32(a,uint32(l0)+44)=267
j2= *_i32(a,uint32(l0))
oC= *_i32(a,uint32(j2)+12)
*_i32(a,uint32(b)+32)=oC
Fn24032(m,j2,9593061,b+32)
a=m.M
oD=m.ExcPending
if oD!=0{goto a
}
ci=ch
goto R
dn:oE= *_i32(a,uint32(d)+72)
base.MemoryCopy(m,c+ch,oE+base.I32_wrap_i64(aA),ek)
goto do
dp:base.MemoryCopy(m,c+ci,c+cc,cj)
goto dq
dV:y=f
z=p
ar=el
goto g
dX:oG= *_i32(a,uint32(an)+8)
eo=oG
goto dY
dZ: *_i32(a,uint32(l0)+44)=267
j5= *_i32(a,uint32(l0))
oJ= *_i32(a,uint32(j5)+12)
*_i32(a,uint32(b)+72)=oJ
*_i64(a,uint32(b)+64)=ll
Fn24032(m,j5,9593092,b- -64)
a=m.M
oK=m.ExcPending
if oK!=0{goto a
}
oL= *(*int32)(unsafe.Add(a,_consts[47]))
if oL!=0{goto et
}
eu:oT= *(*int32)(unsafe.Add(a,_consts[48]))
m.T0[oT].(func(*base.Module,int32))(m,an)
a=m.M
oU=m.ExcPending
if oU!=0{goto a
}
goto F
et:oM= *(*int32)(unsafe.Add(a,_consts[49]))
oN=m.T0[oM].(func(*base.Module,int32)int32)(m,an)
a=m.M
oO=m.ExcPending
if oO!=0{goto a
}
oP=28166848
oQ= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[50]))=oQ-oN
oR=28166884
oS= *(*int32)(unsafe.Add(a,_consts[51]))
*(*int32)(unsafe.Add(a,_consts[51]))=oS-1
goto eu
d0:oW= *(*int32)(unsafe.Add(a,_consts[49]))
oX=m.T0[oW].(func(*base.Module,int32)int32)(m,an)
a=m.M
oY=m.ExcPending
if oY!=0{goto a
}
oZ=28166848
o0= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[50]))=o0-oX
o1=28166884
o2= *(*int32)(unsafe.Add(a,_consts[51]))
*(*int32)(unsafe.Add(a,_consts[51]))=o2-1
goto d1
d2:ao=0
goto X
d3:o8= *_i32(a,uint32(ay)+8)
ep=o8
goto d4
W: *_i32(a,uint32(l0)+44)=267
ka= *_i32(a,uint32(l0))
pb= *_i32(a,uint32(ka)+12)
*_i32(a,uint32(bi)+8)=pb
*_i64(a,uint32(bi))=eV
Fn24032(m,ka,9593092,bi)
a=m.M
pc=m.ExcPending
if pc!=0{goto a
}
pd= *(*int32)(unsafe.Add(a,_consts[47]))
if pd!=0{goto ev
}
ew:pl= *(*int32)(unsafe.Add(a,_consts[48]))
m.T0[pl].(func(*base.Module,int32))(m,ay)
a=m.M
pm=m.ExcPending
if pm!=0{goto a
}
ao=0
goto X
ev:pe= *(*int32)(unsafe.Add(a,_consts[49]))
pf=m.T0[pe].(func(*base.Module,int32)int32)(m,ay)
a=m.M
pg=m.ExcPending
if pg!=0{goto a
}
ph=28166848
pi= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[50]))=pi-pf
pj=28166884
pk= *(*int32)(unsafe.Add(a,_consts[51]))
*(*int32)(unsafe.Add(a,_consts[51]))=pk-1
goto ew
d6:cn=eq<<7&16256|kf
co=2
goto G
d7:cn=kf<<7&16256|eq<<14&2080768|kg
co=3
goto G
d8: *_i64(a,uint32(ap))=base.I64_extend_i32_u(er)&255
aq=1
goto q
d9: *_i64(a,uint32(ap))=base.I64_extend_i32_u(ki<<7&16256|es)
aq=2
goto q
ea: *_i64(a,uint32(ap))=base.I64_extend_i32_u(bj|es<<7&16256)
aq=3
goto q
eb: *_i64(a,uint32(ap))=base.I64_extend_i32_u(cl|bj<<7)
aq=4
goto q
ec: *_i64(a,uint32(ap))=base.I64_extend_i32_u(et|cl<<7)|base.I64_extend_i32_u(int32(uint32(bj)>>18))<<32
aq=5
goto q
ed: *_i64(a,uint32(ap))=base.I64_extend_i32_u(eu|et<<7&266354560)|base.I64_extend_i32_u(int32(uint32(cm)>>18))<<32
aq=6
goto q
ee:kr=7
*_i64(a,uint32(ap))=base.I64_extend_i32_u(kq&-266354561|eu<<(uint(kr)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(cm)>>11))<<32
aq=kr
goto q
ef: *_i64(a,uint32(ap))=base.I64_extend_i32_u(kt&-266354561|ku<<7)|base.I64_extend_i32_u(int32(uint32(cm)>>4))<<32
aq=8
goto q
eg: *_i32(a,uint32(l0)+44)=267
kx= *_i32(a,uint32(l0))
pr= *_i32(a,uint32(kx)+12)
*_i32(a,uint32(b)+48)=pr
Fn24032(m,kx,9593061,b+48)
a=m.M
ps=m.ExcPending
if ps!=0{goto a
}
goto w
eh:base.MemoryCopy(m,cp+kb,kc,aC)
goto ei
bq:kz=y-z
ev=cD-y
if ev<=0{goto Z
}
if ev==0{goto Z
}
base.MemoryCopy(m,c+z,y+c,ev)
Z:aL=k-kz
kA=8
pB=aL<<(uint(kA)%32)|int32(uint32(aL&65280)>>(uint(kA)%32))
*_u16(a,uint32(c)+2)=uint16(pB)
if 0<A{goto ex
}
ey:pY= *_i32(a,uint32(d)+8)
eO=aL
eP=pY
aa:Fn24056(m,l0,base.I64_extend_i32_s(eP)+base.I64_extend_i32_u(bq)<<37,c,eO)
a=m.M
pZ=m.ExcPending
if pZ!=0{goto a
}
goto br
ex:ew=0
kB=ew
ex=ew
cq=aL
ey=ew
ez:w=ex+l
kC=int32(*_i8(a,uint32(w)))
ez=kC&255
if 0<=kC{ct=ez
cu=1
goto H
}
kD=int32(*_i8(a,uint32(w)+1))
kE=kD&255
if 0<=kD{goto eA
}
kF=int32(*_i8(a,uint32(w)+2))
if 0<=kF{goto eB
}
as=b+184
eA=int32(*_i8(a,uint32(w)))
if 0<=eA{goto eC
}
kG=255
kH=eA&kG
kI=int32(*_i8(a,uint32(w)+1))
eB=kI&kG
if 0<=kI{goto eD
}
kJ=int32(*_i8(a,uint32(w)+2))
bk=(kJ&127|kH<<14)&2080895
if 0<=kJ{goto eE
}
kK=int32(*_i8(a,uint32(w)+3))
cr=(eB<<14|kK&127)&2080895
if 0<=kK{goto eF
}
kL=int32(*_u8(a,uint32(w)+4))
eC=kL|bk<<14
kM=base.I32_extend8_s(kL)
if 0<=kM{goto eG
}
kN=int32(*_i8(a,uint32(w)+5))
eD=kN&255|cr<<14
cs=cr|bk<<7
if 0<=kN{goto eH
}
kO=int32(*_i8(a,uint32(w)+6))
kP=kO&255|eC<<14
if 0<=kO{goto eI
}
kR=int32(*_i8(a,uint32(w)+7))
kS=kR&255|eD<<14
kT=kP&2080895
if 0<=kR{goto eJ
}
pC=int32(*_u8(a,uint32(w)+8))
kU=15
*_i64(a,uint32(as))=base.I64_extend_i32_u(kS<<8&532709120|(pC|kT<<(uint(kU)%32)))|base.I64_extend_i32_u(int32(uint32(kM)>>3)&kU|cs<<4)<<32
at=9
s:pD= *_i32(a,uint32(b)+184)
ct=pD&2147483647
cu=at
H:kV=ex+cu
cv=kB+ct
if ar!=cv{goto eK
}
cz=cq
k9=ey
eL:if kV<A{kB=cv
ex=kV
cq=cz
ey=k9
goto ez
}
eN= *_i32(a,uint32(d)+8)
if cz!=aL{goto eM
}
la=1
if eN==la{eO=aL
eP=la
goto aa
}
Fn24134(m,l0,bq,eN)
a=m.M
pX=m.ExcPending
if pX!=0{goto a
}
goto ey
eA:ct=ez<<7&16256|kE
cu=2
goto H
eB:ct=kE<<7&16256|ez<<14&2080768|kF
cu=3
goto H
eC: *_i64(a,uint32(as))=base.I64_extend_i32_u(eA)&255
at=1
goto s
eD: *_i64(a,uint32(as))=base.I64_extend_i32_u(kH<<7&16256|eB)
at=2
goto s
eE: *_i64(a,uint32(as))=base.I64_extend_i32_u(bk|eB<<7&16256)
at=3
goto s
eF: *_i64(a,uint32(as))=base.I64_extend_i32_u(cr|bk<<7)
at=4
goto s
eG: *_i64(a,uint32(as))=base.I64_extend_i32_u(eC|cr<<7)|base.I64_extend_i32_u(int32(uint32(bk)>>18))<<32
at=5
goto s
eH: *_i64(a,uint32(as))=base.I64_extend_i32_u(eD|eC<<7&266354560)|base.I64_extend_i32_u(int32(uint32(cs)>>18))<<32
at=6
goto s
eI:kQ=7
*_i64(a,uint32(as))=base.I64_extend_i32_u(kP&-266354561|eD<<(uint(kQ)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(cs)>>11))<<32
at=kQ
goto s
eJ: *_i64(a,uint32(as))=base.I64_extend_i32_u(kS&-266354561|kT<<7)|base.I64_extend_i32_u(int32(uint32(cs)>>4))<<32
at=8
goto s
eK:h=c+cq
if z<cv{goto eN
}
kW=0
eO:kX=cv-kW
aM=kX-ey
if uint32(aM)<=127{goto eP
}
if uint32(aM)<=16383{goto eQ
}
av=base.I64_extend_i32_s(aM)
if uint64(av)<=72057594037927935{goto eR
}
*_u8(a,uint32(h)+8)=uint8(av)
eL=base.I32_wrap_i64(av)
az=128
pP=int32(uint32(eL)>>8)|az
*_u8(a,uint32(h)+7)=uint8(pP)
pQ=int32(uint32(eL)>>15)|az
*_u8(a,uint32(h)+6)=uint8(pQ)
pR=int32(uint32(eL)>>22)|az
*_u8(a,uint32(h)+5)=uint8(pR)
pS=base.I32_wrap_i64(int64(uint64(av)>>29))|az
*_u8(a,uint32(h)+4)=uint8(pS)
pT=base.I32_wrap_i64(int64(uint64(av)>>36))|az
*_u8(a,uint32(h)+3)=uint8(pT)
pU=base.I32_wrap_i64(int64(uint64(av)>>43))|az
*_u8(a,uint32(h)+2)=uint8(pU)
pV=base.I32_wrap_i64(int64(uint64(av)>>50))|az
*_u8(a,uint32(h)+1)=uint8(pV)
pW=base.I32_wrap_i64(int64(uint64(av)>>57))|az
*_u8(a,uint32(h))=uint8(pW)
k8=9
eS:eM=k8
ab:cz=eM+cq
k9=kX
goto eL
eN:kW=kz
goto eO
eP: *_u8(a,uint32(h))=uint8(aM)
eM=1
goto ab
eQ:pE=aM&127
*_u8(a,uint32(h)+1)=uint8(pE)
pF=int32(uint32(aM)>>7)|128
*_u8(a,uint32(h))=uint8(pF)
eM=2
goto ab
eR:pG=m.G0
bl=pG-16
eX=av
bm=1
eE=bl+3
cw=0
eT:pH=base.I32_wrap_i64(eX)|128
*_u8(a,uint32(cw+(bl+6)))=uint8(pH)
eF=1
eG=cw+eF
ln=int64(uint64(eX)>>7)
if ln!=0{eX=ln
bm=bm+eF
eE=eE+eF
cw=eG
goto eT
}
pI=int32(*_u8(a,uint32(bl)+6))
pJ=pI&127
*_u8(a,uint32(bl)+6)=uint8(pJ)
kY=bm&3
kZ=0
if 4<=uint32(bm){goto eU
}
k4=cw
k5=kZ
eV:eI=h+k5
eJ=bl+6+k4
k6=kY
eW:pO=int32(*_u8(a,uint32(eJ)))
*_u8(a,uint32(eI))=uint8(pO)
eK=1
k7=k6-eK
if k7!=0{eI=eI+eK
eJ=eJ-eK
k6=k7
goto eW
}
eX:k8=eG
goto eS
eU:aN=eE
eH=kZ
eY:cx=h+eH
k0=3
pK=int32(*_u8(a,uint32(aN+k0)))
*_u8(a,uint32(cx))=uint8(pK)
k1=1
k2=2
pL=int32(*_u8(a,uint32(aN+k2)))
*_u8(a,uint32(cx+k1))=uint8(pL)
pM=int32(*_u8(a,uint32(aN+k1)))
*_u8(a,uint32(cx+k2))=uint8(pM)
pN=int32(*_u8(a,uint32(aN)))
*_u8(a,uint32(cx+k0))=uint8(pN)
k3=4
cy=eH+k3
if bm&-4!=cy{aN=aN-k3
eH=cy
goto eY
}
if kY==0{goto eX
}
k4=cy^ -1+eG
k5=cy
goto eV
eM:eO=cz
eP=eN
goto aa
bs:p1= *(*int32)(unsafe.Add(a,_consts[49]))
p2=m.T0[p1].(func(*base.Module,int32)int32)(m,l)
a=m.M
p3=m.ExcPending
if p3!=0{goto a
}
p4=28166848
p5= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[50]))=p5-p2
p6=28166884
p7= *(*int32)(unsafe.Add(a,_consts[51]))
*(*int32)(unsafe.Add(a,_consts[51]))=p7-1
goto bt
}
func Fn29775(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var V,ia,b,ib,e,ic,d8,id,o,ie,ig,ih,d9,bC,ii,ij int32
var ik,il,im,bD,in,io,ip,iq,ir,ea,bE,is,it,iu,iv,iw int32
var bF,aA,eb,v,h,ix,iy,bG,iz,D,ec,ed,aB,aC,iA,c int32
var E,iB,n,t,A,W,X,r,ee,iC,ef,eg,eh,iD,ei,bH int32
var ej,ek,bI,el,iE,iF,iG,iH,Y,Z,bJ,F,bK,bL,em,en int32
var eo,ep,eq,er,bM,bN,es,bO,bP,et,eu,ev,iI,ew,iJ,bQ int32
var aD,iK,ex,ey,bR,bS,bT,iL,bU,G,bV,bW,ez,eA,eB,eC int32
var eD,eE,bX,bY,eF,bZ,b0,eG,eH,eI,iM,eJ,iN,b1,aE,iO int32
var eK,eL,b2,b3,b4,iP,aa,ab,b5,aF,eM,eN,eO,b6,b7,eP int32
var b8,b9,iQ,eQ,iR,ca,aG,cb,iS,cc,aH,eR,eS,eT,cd,ce int32
var eU,cf,cg,iT,eV,iU,ch,aI,ci,iV,iW,iX,p,u,H,aJ int32
var iY,iZ,eW,cj,eX,i0,ck,ac,cl,eY,i1,cm,eZ,e0,e1,cn int32
var e2,aK,aL,e3,q,ad,I,co,e4,aM,aN,i2,e5,i3,e6,cp int32
var e7,e8,e9,ae,cq,fa,aO,fb,cr,aP,cs,fc,fd,i4,af,fe int32
var ct,aQ,ff,aR,cu,cv,fg,fh,i5,cw,cx,cy,fi,cz,fj,fk int32
var fl,fm,fn,fo,fp,fq,i6,i7,i8,i9,cA,cB,y,fr,fs,ft int32
var fu,fv,aS,aT,cC,ag,cD,cE,cF,ah,cG,aU,cH,cI,ai,aj int32
var ak,cJ,cK,J,cL,cM,K,ja,fw,jb,fx,B,z,fy,fz,jc int32
var fA,fB,jd,fC,fD,fE,aV,fF,fG,fH,fI,cN,cO,fJ,al,aW int32
var w,fK,s,l,aX,cP,cQ,aY,fL,cR,je,jf,jg,jh,ji,jj int32
var am,jk,d,an,fM,fN,fO,fP,ao,fQ,jl,fR,jm,cS,aZ,a0 int32
var fS,fT,fU,fV,fW,fX,a1,fY,ap,fZ,aq,a2,f0,ar,jn,cT int32
var a3,cU,f1,f2,f3,jo,cV,a4,jp,jq,jr,js,cW,cX,a5,cY int32
var f4,cZ,a6,c0,jt,ju,f5,jv,jw,f6,jx,c1,c2,c3,f7,f8 int32
var f9,c4,ga,c5,gb,as,gc,gd,ge,gf,at,gg,jy,gh,jz,c6 int32
var a7,a8,gi,gj,c7,c8,c9,gk,gl,gm,jA,jB,gn,a9,gp,gq int32
var gr,jC,gs,gt,L,ba,da,db,jD,jE,gu,gv,bb,jF,gw,gx int32
var gy,N,dc,gz,bc,gA,dd,bd,be,bf,de,gB,gC,df,jG,jH int32
var gD,jI,gE,gF,gG,gH,au,gI,jJ,gJ,jK,dg,bg,dh,gK,gL int32
var gM,gN,di,gO,dj,bh,dk,gP,dl,dm,gQ,jL,jM,dn,do,dp int32
var dq,bi,bj,jN,gR,C,gS,gT,gU,gV,gW,gX,dr,gY,ds,gZ int32
var g0,jO,jP,bk,g1,bl,jQ,jR,jS,jT,dt,jU,g2,jV,jW,jX int32
var jY,jZ,g3,j0,j1,j2,j3,j4,O,g4,j5,j6,bm,j7,j8,g5 int32
var j9,ka,g6,kb,bn,g7,bo,kc,kd,ke,kf,du,kg,g8,kh,ki int32
var kj,kk,kl,g9,km,kn,ko,kp,kq,P,ha,kr,ks,dv,dw,kt int32
var ku,kv,kw,kx,hb,av,dx,hc,ky,dy,kz,kA,hd,kB,kC,kD int32
var kE,kF,kG,kH,kI,kJ,he,kK,kL,hf,kM,kN,kO,kP,dz,bp int32
var Q,aw,hg,kQ,bq,kR,br,kS,hh,hi,dA,hj,hk,hl,hm,kT int32
var kU,dB,hn,ho,hp,hq,hr,hs,dC,kV,kW,kX,ht,dD,kY,kZ int32
var k0,k1,k2,hu,k3,k4,k5,k6,dE,R,hv,hw,k7,dF,hx,hy int32
var hz,dG,dH,ax,ay,az,hA,hB,hC,hD,dI,dJ,hE,hF,hG,hH int32
var dK,k8,k9,la,lb,lc,hI,hJ,ld,le,hK,x,bs,lf,lg,lh int32
var li,hL,dL,lj,lk,ll,S,lm,ln,hM,lo,dM,dN,bt,hN,T int32
var dO,dP,dQ,dR,hO,lp,dS,bu,dT,bv,dU,hP,lq,lr,ls,lt int32
var bw,dV,lu,lv,lw,lx,ly,lz,bx,lA,lB,dW,lC,by,hQ,bz int32
var lD,lE,lF,lG,dX,lH,hR,lI,lJ,lK,lL,lM,hS,lN,lO,lP int32
var lQ,lR,U,hT,lS,lT,dY,hU,lU,lV,dZ,i int32
var hV,f,g,lW,lX,bA,lY,lZ,hW,l8,l9,hX,ma,hY,mb,mc int64
var md,d0,me,mf,d1,d2,hZ,h0,h1,mg,mh,h2,h3,d3,mi,h4 int64
var d4,mj,mk,h5,h6,d5,h7,d6,d7,h8,ml,mm,mn,h9,mo,bB int64
var j,k int64
var mp float32
_,_,_,_,_,_=jc,jd,jF,j7,j9,mn
V=0
ia=m.G0
b=ia-3024
m.G0=b
ib= *_i32(a,uint32(l1)+uint32(_consts[52]))
e= *_i32(a,uint32(ib))
base.MemoryCopy(m,b+168,e,int32(160))
*_u8(a,uint32(e)+131)=uint8(V)
*_u8(a,uint32(e)+3)=uint8(V)
hV=9223372036854775807
*_i64(a,uint32(b)+160)=hV
ic=int32(*_u8(a,uint32(l1)+236))
if ic==V{goto O
}
o=l1+224
ie= *_i32(a,uint32(l0)+uint32(_consts[53]))
ig=int32(*_u8(a,uint32(ie)+77))
if ig!=0{goto P
}
ih= *_i32(a,uint32(l1)+uint32(_consts[52]))
d9= *_i32(a,uint32(ih))
bC=int32(*_u8(a,uint32(d9)))
ii=int32(*_u16(a,uint32(d9)+155))
ij= *_i32(a,uint32(o+ii&7<<2)+uint32(_consts[54]))
if ij!=0{goto Q
}
bD=int32(base.Ui32(int32(3083263))>>(uint(bC)%32))&base.B2i32(int32(1)<<(uint(bC)%32)&2033663!=0)
R: *_i32(a,uint32(l1)+uint32(_consts[55]))=bD
if bD==0{goto n
}
in=int32(*_u8(a,uint32(e)))
io=int32(*_u16(a,uint32(e)+155))
ip=int32(*_u8(a,uint32(l0+io&7)+uint32(_consts[56])))
Fn27618(m,l0,l1,in,0,1,ip)
a=m.M
iq=m.ExcPending
if iq!=0{goto b
}
*_i32(a,uint32(l1)+uint32(_consts[55]))=0
n:base.MemoryFill(m,b+56,int32(0),int32(104))
*_i32(a,uint32(b)+84)=2147483647
ir= *_i32(a,uint32(l1)+uint32(_consts[52]))
ea= *_i32(a,uint32(ir))
bE=int32(*_u8(a,uint32(ea)))
is=int32(*_u16(a,uint32(ea)+155))
it= *_i32(a,uint32(o+is&7<<2)+uint32(_consts[54]))
if it!=0{goto S
}
bF=int32(base.Ui32(int32(3083263))>>(uint(bE)%32))&base.B2i32(int32(1)<<(uint(bE)%32)&2033663!=0)
T:aA=l1+bF*728+22572
eb=b- -64
v=0
f=hV
g=9223372036854775807
h=V
U:if v==14{goto V
}
mc=int64(*_i32(a,uint32(l1)+uint32(_consts[57])))
av=int32(*_u8(a,uint32(v)+uint32(_consts[58])))
dx=av<<2
hc=int32(*_u8(a,uint32(e)+2))
md=int64(*_i32(a,uint32(dx+(aA+hc*56))))
if f<(mc*md+256)>>9{j=f
k=g
i=h
goto a
}
ky=int32(*_u8(a,uint32(av)+uint32(_consts[59])))
dy=(ky-9)&255
if 250<=uint32(dy){goto W
}
if uint32(dy)<248{goto X
}
Y:kA=int32(*_u8(a,uint32(l0)+uint32(_consts[60])))
if kA!=1{j=f
k=g
i=h
goto a
}
X:hd=int32(1)<<(uint(av)%32)
kB=int32(*_u8(a,uint32(l7)+uint32(_consts[61])))
kC= *_i32(a,uint32(l0+384908+kB<<2))
if hd&kC==0{j=f
k=g
i=h
goto a
}
if v&11==1{goto o
}
kD=int32(*_u8(a,uint32(l0)+uint32(_consts[62])))
if kD&1!=0{goto o
}
if int32(base.Ui32(int32(242))>>(uint(v)%32))&1!=0{j=f
k=g
i=h
goto a
}
o:if v==5{goto Z
}
aa:kF= *_i32(a,uint32(l0)+uint32(_consts[63]))
if kF!=0{goto ab
}
ac:kH=0
*_u8(a,uint32(e)+77)=uint8(kH)
*_u8(a,uint32(e)+3)=uint8(av)
if v==1{goto ad
}
if uint32(dy)<248{goto c
}
lh=int32(*_u8(a,uint32(e)))
if uint32(lh)<3{goto c
}
li=int32(*_u8(a,uint32(l0)+uint32(_consts[64])))
if li!=1{goto c
}
hL= *_i32(a,uint32(l0)+uint32(_consts[65]))
if hL==0{S=h
goto p
}
if h!=0{S=h
goto p
}
dL=1
lj= *_i32(a,uint32(l0)+uint32(_consts[53]))
lk=int32(*_u8(a,uint32(lj)+28))
ll=int32(*_u8(a,uint32(l0)+uint32(_consts[66])))
mp= *_f32(a,uint32(base.B2i32(ll&253==0)<<4+hL<<2)+uint32(_consts[67]))
Fn29780(m,l1,l6,lk,mp,eb,dL)
a=m.M
*_i32(a,uint32(b)+80)=dL
S=dL
p:lm=int32(*_u8(a,uint32(av+eb)))
if lm!=0{j=f
k=g
i=S
goto a
}
ln=int32(*_u8(a,uint32(e)+2))
hM= *_i32(a,uint32(aA+ln*56+dx))
*_i64(a,uint32(b)+368)=f
lo= *_i32(a,uint32(l1)+uint32(_consts[52]))
dM= *_i32(a,uint32(lo))
dN=0
*_i32(a,uint32(b)+328)=dN
*_u8(a,uint32(b)+40)=uint8(dN)
*_i32(a,uint32(b)+8)=2147483647
*_i64(a,uint32(b)+16)=9223372036854775807
bt=dN
ae:if bt==80{goto af
}
*_i64(a,uint32(b+1696+bt))=9223372036854775807
bt=bt+8
goto ae
q:m.G0=b+3024
return
O:d8=0
*_i32(a,uint32(l2))=d8
*_i64(a,uint32(l4))=0
*_i32(a,uint32(l3))=d8
id=1
*_u8(a,uint32(l5))=uint8(id)
goto q
P: *_i32(a,uint32(l1)+uint32(_consts[55]))=0
goto n
Q:ik= *_i32(a,uint32(o)+1360)
il= *_i32(a,uint32(o)+1356)
im=int32(*_u8(a,uint32(ik+(bC<<2+24791040+il<<1))))
bD=base.B2i32(im==0)
goto R
b:return
S:iu= *_i32(a,uint32(o)+1360)
iv= *_i32(a,uint32(o)+1356)
iw=int32(*_u8(a,uint32(iu+(bE<<2+24791040+iv<<1))))
bF=base.B2i32(iw==0)
goto T
V:ix=int32(*_u8(a,uint32(l0)+uint32(_consts[68])))
if ix==0{goto d
}
iy=int32(*_u8(a,uint32(l0)+uint32(_consts[69])))
bG=int32(*_u8(a,uint32(e)))
if base.B2i32(bG&253!=13)&base.B2i32(2<uint32(bG))&(base.B2i32(iy!=0)&base.B2i32(bG&254!=14))==0{goto d
}
iz=int32(*_u8(a,uint32(e)+2))
D= *_i32(a,uint32(aA+iz*56))
ec= *_i32(a,uint32(l1)+uint32(_consts[70]))
ed=b+168
aB=b+160
aC=0
iA=m.G0
c=iA-17472
m.G0=c
E= *_i32(a,uint32(l0)+uint32(_consts[53]))
iB= *_i32(a,uint32(l1)+uint32(_consts[52]))
n= *_i32(a,uint32(iB))
t=int32(*_u8(a,uint32(n)))
*_i32(a,uint32(c)+uint32(_consts[71]))=aC
*_i32(a,uint32(c)+uint32(_consts[72]))=aC
A= *_i32(a,uint32(l1)+112)
W= *_i32(a,uint32(l1)+96)
X= *_i32(a,uint32(l1)+168)
r= *_i32(a,uint32(l1)+1688)
ee=l1+1560
iC= *_i32(a,uint32(ee)+24)
ef= *_i32(a,uint32(l1)+uint32(_consts[73]))
eg= *_i32(a,uint32(l1)+uint32(_consts[74]))
eh=int32(*_u8(a,uint32(t)+uint32(_consts[75])))
iD= *_i32(a,uint32(ee)+20)
ei=int32(uint32(eh)>>(uint(iD)%32))
if uint32(ei)<4{goto ag
}
bH=aC
ah: *_i32(a,uint32(c)+uint32(_consts[76]))=bH+ei
ej=int32(*_u8(a,uint32(t)+uint32(_consts[77])))
ek=int32(uint32(ej)>>(uint(iC)%32))
if uint32(ek)<4{goto ai
}
bI=0
aj: *_i32(a,uint32(c)+uint32(_consts[78]))=bI+ek
el=l1+1576
if c+17444!=0{goto ak
}
al:if c+17440!=0{goto am
}
an:iG=0
*_u8(a,uint32(n)+3)=uint8(iG)
iH=int32(*_u8(a,uint32(E)+76))
if iH!=0{goto ao
}
aa= *_i32(a,uint32(c)+uint32(_consts[79]))
ab= *_i32(a,uint32(c)+uint32(_consts[80]))
b5=c+1056
aF=0
base.MemoryFill(m,b5,aF,int32(1024))
if aF<aa{goto ap
}
eM=aF
aq:eN=0
if eN<ab{goto ar
}
eO=eN
as:b6=W
b7=aF
at:if b7==eM{goto au
}
b8=eO
b9=b6
av:if b8!=0{goto aw
}
b6=b6+A
b7=b7+1
goto at
d:base.MemoryCopy(m,e,b+168,int32(160))
goto q
ag:bH=2
goto ah
ai:bI=2
goto aj
ak:iE= *_i32(a,uint32(el)+8)
*_i32(a,uint32(c)+uint32(_consts[79]))=(ef&(ef>>31)>>3+ej)>>(uint(iE)%32)+bI
goto al
am:iF= *_i32(a,uint32(el)+4)
*_i32(a,uint32(c)+uint32(_consts[80]))=(eg&(eg>>31)>>3+eh)>>(uint(iF)%32)+bH
goto an
r:H=c+32
aJ=0
iY= *_i32(a,uint32(l1)+uint32(_consts[81]))
if(aJ-iY)&504==aJ{goto ax
}
eW= *_i32(a,uint32(l1)+uint32(_consts[82]))
cj= *_i32(a,uint32(l1)+uint32(_consts[83]))
if cj!=0{goto ay
}
eX=eW
az:ck=aJ
ac=eX
cl=0
aA:eY=0
if ac!=0{goto aB
}
cm=aJ
aC:if cl|cm==0{cz=eY
goto s
}
eZ=82
e0=8
e1=eY
cn=e0
e2=cl
aK=cm
aL=e0
aD:e3=1
q=e1
ad=cn
I=e2
co=ck+eZ+cn<<(uint(e3)%32)
aE:if aK!=0{goto aF
}
e4=0
aG:if e4==0{goto aH
}
aM=int32(*_u16(a,uint32(ac+eZ+aL<<(uint(e3)%32))))
aN=int32(*_u16(a,uint32(co)))
if uint32(aM)<uint32(aN){goto aI
}
if 0<q{goto aJ
}
aK:e6=1
*_u16(a,uint32(H+q<<(uint(e6)%32)))=uint16(aN)
cp=q+e6
aL:e7=1
e8=I-e7
e9=ad+e7
if aN!=aM{q=cp
ad=e9
I=e8
co=co+2
goto aE
}
cw=cp
cx=e9
cy=e8
t:fi=1
e1=cw
cn=cx
e2=cy
aK=aK-fi
aL=aL+fi
goto aD
ao:Y= *_i32(a,uint32(c)+uint32(_consts[79]))
Z= *_i32(a,uint32(c)+uint32(_consts[80]))
bJ= *_i32(a,uint32(E)+72)
F=c+1056
bK=c+32
bL=0
base.MemoryFill(m,bK,bL,int32(1024))
if F==bL{goto u
}
em=int32(4)<<(uint(bJ)%32)
if em==0{goto u
}
base.MemoryFill(m,F,int32(0),em)
u:en=int32(1)<<(uint(bJ)%32)
eo=0
if eo<Y{goto aM
}
ep=eo
aN:eq=0
if eq<Z{goto aO
}
er=eq
aP:bM=bL
bN=W<<1
aQ:if bM==ep{goto aR
}
bO=bN
bP=er
aS:if bP!=0{goto aT
}
bM=bM+1
bN=bN+A<<1
goto aQ
aU:bU= *_i32(a,uint32(E)+72)
G=c+1056
bV=c+32
bW=0
base.MemoryFill(m,bV,bW,int32(1024))
if G==bW{goto v
}
ez=int32(4)<<(uint(bU)%32)
if ez==0{goto v
}
base.MemoryFill(m,G,int32(0),ez)
v:eA=int32(1)<<(uint(bU)%32)
eB=0
if eB<Y{goto aV
}
eC=eB
aW:eD=0
if eD<Z{goto aX
}
eE=eD
aY:bX=bW
bY=X<<1
aZ:if bX==eC{goto a0
}
bZ=bY
b0=eE
a1:if b0!=0{goto a2
}
bX=bX+1
bY=bY+A<<1
goto aZ
aM:ep=Y
goto aN
aO:er=Z
goto aP
a3:bQ=es
aD=es
a4:if base.B2i32(aD==1024)==0{goto a5
}
*_i32(a,uint32(c)+uint32(_consts[71]))=bQ
if F!=0{goto a6
}
a7:goto aU
aR:es=0
goto a3
aT:et=int32(*_u16(a,uint32(bO)))
eu=int32(uint32(et)>>(uint(bJ-8)%32))
if 255<uint32(eu){goto w
}
ev=bK+eu<<2
iI= *_i32(a,uint32(ev))
*_i32(a,uint32(ev))=iI+1
if F==0{goto w
}
ew=F+et<<2
iJ= *_i32(a,uint32(ew))
*_i32(a,uint32(ew))=iJ+1
w:bO=bO+2
bP=bP-1
goto aS
a5:iK= *_i32(a,uint32(aD+bK))
bQ=bQ+base.B2i32(iK!=0)
aD=aD+4
goto a4
a6:ex=0
if ex<en{goto a8
}
ey=ex
a9:bR=0
bS=ey
bT=F
ba:if bS!=0{goto bb
}
*_i32(a,uint32(c)+uint32(_consts[84]))=bR
goto a7
a8:ey=en
goto a9
bb:iL= *_i32(a,uint32(bT))
bR=bR+base.B2i32(iL!=0)
bS=bS-1
bT=bT+4
goto ba
bc:p=Z
u=Y
goto r
aV:eC=Y
goto aW
aX:eE=Z
goto aY
bd:b1=eF
aE=eF
be:if base.B2i32(aE==1024)==0{goto bf
}
*_i32(a,uint32(c)+uint32(_consts[72]))=b1
if G!=0{goto bg
}
bh:goto bc
a0:eF=0
goto bd
a2:eG=int32(*_u16(a,uint32(bZ)))
eH=int32(uint32(eG)>>(uint(bU-8)%32))
if 255<uint32(eH){goto x
}
eI=bV+eH<<2
iM= *_i32(a,uint32(eI))
*_i32(a,uint32(eI))=iM+1
if G==0{goto x
}
eJ=G+eG<<2
iN= *_i32(a,uint32(eJ))
*_i32(a,uint32(eJ))=iN+1
x:bZ=bZ+2
b0=b0-1
goto a1
bf:iO= *_i32(a,uint32(aE+bV))
b1=b1+base.B2i32(iO!=0)
aE=aE+4
goto be
bg:eK=0
if eK<eA{goto bi
}
eL=eK
bj:b2=0
b3=eL
b4=G
bk:if b3!=0{goto bl
}
*_i32(a,uint32(c)+uint32(_consts[85]))=b2
goto bh
bi:eL=eA
goto bj
bl:iP= *_i32(a,uint32(b4))
b2=b2+base.B2i32(iP!=0)
b3=b3-1
b4=b4+4
goto bk
bm:cc=c+1056
aH=0
base.MemoryFill(m,cc,aH,int32(1024))
if aH<aa{goto bn
}
eR=aH
bo:eS=0
if eS<ab{goto bp
}
eT=eS
bq:cd=X
ce=aH
br:if ce==eR{goto bs
}
cf=eT
cg=cd
bt:if cf!=0{goto bu
}
cd=cd+A
ce=ce+1
goto br
ap:eM=aa
goto aq
ar:eO=ab
goto as
bv:aG=eP
cb=eP
bw:if base.B2i32(aG==1024)==0{goto bx
}
*_i32(a,uint32(c)+uint32(_consts[84]))=cb
goto bm
au:eP=0
goto bv
aw:iQ=int32(*_u8(a,uint32(b9)))
eQ=b5+iQ<<2
iR= *_i32(a,uint32(eQ))
ca=1
*_i32(a,uint32(eQ))=iR+ca
b8=b8-ca
b9=b9+ca
goto av
bx:iS= *_i32(a,uint32(aG+b5))
aG=aG+4
cb=cb+base.B2i32(iS!=0)
goto bw
by:iW= *_i32(a,uint32(c)+uint32(_consts[84]))
*_i32(a,uint32(c)+uint32(_consts[71]))=iW
iX= *_i32(a,uint32(c)+uint32(_consts[85]))
*_i32(a,uint32(c)+uint32(_consts[72]))=iX
p=ab
u=aa
goto r
bn:eR=aa
goto bo
bp:eT=ab
goto bq
bz:aI=eU
ci=eU
bA:if base.B2i32(aI==1024)==0{goto bB
}
*_i32(a,uint32(c)+uint32(_consts[85]))=ci
goto by
bs:eU=0
goto bz
bu:iT=int32(*_u8(a,uint32(cg)))
eV=cc+iT<<2
iU= *_i32(a,uint32(eV))
ch=1
*_i32(a,uint32(eV))=iU+ch
cf=cf-ch
cg=cg+ch
goto bt
bB:iV= *_i32(a,uint32(aI+cc))
aI=aI+4
ci=ci+base.B2i32(iV!=0)
goto bA
bC:fj= *_i32(a,uint32(c)+uint32(_consts[71]))
fk= *_i32(a,uint32(c)+uint32(_consts[72]))
if fk<fj{goto bD
}
fl=fk
bE:if 62<uint32(fl-2){goto e
}
fm=1
fn=X<<(uint(fm)%32)
fo=W<<(uint(fm)%32)
fp= *_i32(a,uint32(l1)+uint32(_consts[70]))
fq=int32(*_u8(a,uint32(E)+76))
if fq!=0{goto bF
}
i8=int32(*_u8(a,uint32(X)))
i9=int32(*_u8(a,uint32(W)))
cA=i8
cB=i9
bG:y=fp+4096
fr=0
if fr<u{goto bH
}
fs=fr
bI:ft=0
if ft<p{goto bJ
}
fu=ft
bK:fv=A<<1
aS=cB
aT=cA
cC=fn
ag=cA
cD=W
cE=X
cF=fo
ah=cB
cG=aC
aU=V
bL:if aU!=fs{goto bM
}
fG=8
fH= *_i32(a,uint32(c)+uint32(_consts[84]))
fI= *_i32(a,uint32(c)+uint32(_consts[85]))
if fI<fH{goto bN
}
cN=fI
bO:if cN<=1{goto bP
}
cO=cN
bQ:if 8<=cO{goto bR
}
fJ=cO
bS:al=1
aW= *_i32(a,uint32(c)+uint32(_consts[78]))
w= *_i32(a,uint32(c)+uint32(_consts[76]))
fK=aW*w
s=p*u
l=2
aX=fG
bT:if l==fJ+al{goto e
}
cP=aS-ah
cQ=aT-ag
aY=0
bU:if aY!=aX{goto bV
}
am=0
jk=m.G0
d=jk-4256
m.G0=d
*_i32(a,uint32(d)+24)=c
*_i32(a,uint32(d)+28)=d+4128
*_i32(a,uint32(d)+16)=r
*_i32(a,uint32(d)+20)=d+32
an=d+8
if an!=0{goto bW
}
bX:fM=0
if fM<s{goto bY
}
fN=fM
bZ:fO=1
if l<=fO{goto b0
}
fP=l
b1:ao=am
b2:if ao!=fN{goto b3
}
fU=0
if fU<l{goto b4
}
fV=fU
b5:fW=0
if fW<s{goto b6
}
fX=fW
b7:a1=l<<2
fY=l<<3
ap=am
fZ=r
aq=am
b8:if aq==50{goto b9
}
a2=ap^1
f0=a2<<2
ar= *_i32(a,uint32(f0+(d+24)))
lX= *_i64(a,uint32(d)+8)
bA=0
*_i64(a,uint32(d)+uint32(_consts[86]))=bA
*_i64(a,uint32(d)+uint32(_consts[87]))=bA
*_i64(a,uint32(d)+uint32(_consts[88]))=bA
*_i64(a,uint32(d)+uint32(_consts[89]))=bA
jn=int32(*_i16(a,uint32(fp)+uint32(_consts[90])))
if fY!=0{goto ca
}
cb:cT=fX
a3=y
cU=fZ
cc:if cT!=0{goto cd
}
cW=ar
cX=d+4160
a5=0
cY=jn
ce:if fV!=a5{goto cf
}
jx= *_i32(a,uint32(d+24+ap<<2))
c1=0
if a1==c1{c5=c1
goto y
}
c2=ar
c3=jx
f7=a1
cg:f8=int32(*_u8(a,uint32(c2)))
f9=int32(*_u8(a,uint32(c3)))
if f8==f9{goto ch
}
c5=f8-f9
y:if c5==0{c7=a2
c8=am
c9=aq
goto z
}
gb= *_i32(a,uint32(d+16+f0))
as=d+8
if as!=0{goto ci
}
cj:gc=0
if gc<s{goto ck
}
gd=gc
cl:ge=1
if l<=ge{goto cm
}
gf=l
cn:at=0
co:if at!=gd{goto cp
}
lZ= *_i64(a,uint32(d)+8)
if lZ<=lX{goto cq
}
c7=a2
c8=ap
c9=aq
z:if c9==50{goto cr
}
gk=c8
cs:if gk==0{goto A
}
if a1!=0{goto ct
}
cu:if s==0{goto A
}
base.MemoryCopy(m,r,d+32,s)
A:m.G0=d+4256
gl=c+32
gm=2
jA= *_i32(a,uint32(l0)+uint32(_consts[53]))
jB= *_i32(a,uint32(jA)+72)
gn=0
if cz<=gn{goto B
}
a9=gn
cv:if l*gm<=a9{goto B
}
gp=1
gq=c+a9<<(uint(gp)%32)
gr=int32(*_i16(a,uint32(gq)))
jC=int32(*_u16(a,uint32(gl)))
gs=gr-jC
gt=gs>>31
L=gs^gt-gt
ba=gp
da=0
db=c+34
cw:if cz==ba{goto cx
}
jE=int32(*_u16(a,uint32(db)))
gu=gr-jE
gv=gu>>31
bb=gu^gv-gv
jF=base.B2i32(uint32(bb)<uint32(L))
if uint32(bb)<uint32(L){goto cy
}
gw=L
cz:if uint32(bb)<uint32(L){goto cA
}
gx=da
cB:L=gw
ba=ba+1
da=gx
db=db+2
goto cw
ay:i0=int32(*_u8(a,uint32(cj+1)+130))
ck=cj
ac=eW
cl=i0
goto aA
ax:iZ= *_i32(a,uint32(l1)+uint32(_consts[82]))
eX=iZ
goto az
aB:i1=int32(*_u8(a,uint32(ac+1)+130))
cm=i1
goto aC
s:goto bC
aH:ae=q
cq=ad
fa=I
cC:aO=1
fb=H+ae<<(uint(aO)%32)
cr=ck+82+cq<<(uint(aO)%32)
aP=fa-aO
cs=cq+aO
cD:if aP+1<=0{goto cE
}
fc=int32(*_u16(a,uint32(cr)))
if 0<ae{goto cF
}
cG: *_u16(a,uint32(fb))=uint16(fc)
ae=ae+1
cq=cs
fa=aP
goto cC
aF:e4=I
goto aG
aI:if 0<q{goto cH
}
cI:e5=1
*_u16(a,uint32(H+q<<(uint(e5)%32)))=uint16(aM)
cw=q+e5
cx=ad
cy=I
goto t
cH:i2=int32(*_u16(a,uint32(H+q<<1-2)))
if aM==i2{cw=q
cx=ad
cy=I
goto t
}
goto cI
aJ:i3=int32(*_u16(a,uint32(H+q<<1-2)))
if aN==i3{cp=q
goto aL
}
goto aK
cE:af=ae
fe=aK
ct=aL
cJ:aQ=1
ff=H+af<<(uint(aQ)%32)
aR=fe-aQ
cu=ac+82+ct<<(uint(aQ)%32)
cv=ct+aQ
cK:if aR+1<=0{cz=af
goto s
}
fg=int32(*_u16(a,uint32(cu)))
if 0<af{goto cL
}
cM: *_u16(a,uint32(ff))=uint16(fg)
af=af+1
fe=aR
ct=cv
goto cJ
cF:fd=1
i4=int32(*_u16(a,uint32(fb-2)))
if i4==fc&65535{cr=cr+2
aP=aP-fd
cs=cs+fd
goto cD
}
goto cG
cL:fh=1
i5=int32(*_u16(a,uint32(ff-2)))
if i5==fg&65535{aR=aR-fh
cu=cu+2
cv=cv+fh
goto cK
}
goto cM
e:kv=int32(*_u8(a,uint32(ed)+131))
if kv==0{goto C
}
kw= *_i32(a,uint32(c)+uint32(_consts[78]))
kx= *_i32(a,uint32(c)+uint32(_consts[76]))
hb=kw*kx
if hb==0{goto C
}
base.MemoryCopy(m,r,ec,hb)
C:m.G0=c+17472
goto d
bD:fl=fj
goto bE
bF:i6=int32(*_u16(a,uint32(fn)))
i7=int32(*_u16(a,uint32(fo)))
cA=i6
cB=i7
goto bG
bH:fs=u
goto bI
bJ:fu=p
goto bK
bM:cH=cC
cI=cF
ai=aS
aj=cG
ak=aT
cJ=cD
cK=cE
J=ag
cL=fu
cM=0
K=ah
cN:if cL==0{aS=ai
aT=ak
cC=cC+fv
ag=J
cD=cD+A
cE=A+cE
cF=cF+fv
ah=K
cG=p<<2+cG
aU=aU+1
goto bL
}
if fq!=0{goto cO
}
jb=int32(*_u8(a,uint32(cK)))
fx=int32(*_u8(a,uint32(cJ)))
*_u16(a,uint32(aj+y))=uint16(fx)
B=fx
z=jb
fy=aj
cP: *_u16(a,uint32(fy+y+2))=uint16(z)
if ak<z{goto cQ
}
fz=ak
cR:jc=base.B2i32(z<J)
if z<J{goto cS
}
fA=fz
cT:if ai<B{goto cU
}
fB=ai
cV:jd=base.B2i32(B<K)
if B<K{goto cW
}
fC=fB
cX:if z<J{goto cY
}
fD=J
cZ:if B<K{goto c0
}
fE=K
c1:aV=1
fF=2
cH=cH+fF
cI=cI+fF
ai=fC
aj=aj+4
ak=fA
cJ=cJ+aV
cK=cK+aV
J=fD
cL=cL-aV
cM=cM+aV
K=fE
goto cN
cO:ja=int32(*_u16(a,uint32(cH)))
fw=int32(*_u16(a,uint32(cI)))
*_u16(a,uint32(aj+y))=uint16(fw)
B=fw
z=ja
fy=(cM+p*aU)<<2
goto cP
cQ:fz=z
goto cR
cS:fA=ak
goto cT
cU:fB=B
goto cV
cW:fC=ai
goto cX
cY:fD=z
goto cZ
c0:fE=B
goto c1
bN:cN=fH
goto bO
bP:cO=1
goto bQ
bR:fJ=fG
goto bS
bV:fL=c+aY
cR=2
je=base.I32_div_s(cQ,l)
jf=base.I32_div_s(je,cR)
jg=jf+ag
*_u16(a,uint32(fL+cR))=uint16(jg)
jh=base.I32_div_s(cP,l)
ji=base.I32_div_s(jh,cR)
jj=ji+ah
*_u16(a,uint32(fL))=uint16(jj)
cP=cP+(aS<<(uint(al)%32)-ah<<(uint(al)%32))
cQ=cQ+(aT<<(uint(al)%32)-ag<<(uint(al)%32))
aY=aY+4
goto bU
bW: *_i64(a,uint32(an))=0
goto bX
bY:fN=s
goto bZ
b0:fP=fO
goto b1
b3:fQ=y+ao<<2
jl=Fn29318(m,fQ,c)
a=m.M
fR=r+ao
jm=0
*_u8(a,uint32(fR))=uint8(jm)
cS=c+4
aZ=1
a0=jl
c2:if aZ==fP{goto c3
}
fS=Fn29318(m,fQ,cS)
a=m.M
if fS<a0{goto c4
}
fT=a0
c5:cS=cS+4
aZ=aZ+1
a0=fT
goto c2
c3:if an!=0{goto c6
}
c7:ao=ao+1
goto b2
c6:lW= *_i64(a,uint32(an))
*_i64(a,uint32(an))=lW+base.I64_extend_i32_s(a0)
goto c7
c4: *_u8(a,uint32(fR))=uint8(aZ)
fT=fS
goto c5
b4:fV=l
goto b5
b6:fX=s
goto b7
b9:c7=ap
c8=am
c9=50
goto z
ca:base.MemoryFill(m,d+4160,int32(0),fY)
goto cb
cq:ap=a2
fZ=gb
aq=aq+1
goto b8
cd:f1=int32(*_u8(a,uint32(cU)))
f2=2
f3=d+4224+f1<<(uint(f2)%32)
jo= *_i32(a,uint32(f3))
cV=1
*_i32(a,uint32(f3))=jo+cV
a4=d+4160+f1<<3
jp= *_i32(a,uint32(a4))
jq=int32(*_i16(a,uint32(a3)))
*_i32(a,uint32(a4))=jp+jq
jr= *_i32(a,uint32(a4)+4)
js=int32(*_i16(a,uint32(a3+f2)))
*_i32(a,uint32(a4)+4)=jr+js
cT=cT-cV
a3=a3+4
cU=cU+cV
goto cc
cf:f4=a5<<2
cZ= *_i32(a,uint32(f4+(d+4224)))
if cZ!=0{goto c8
}
f5=cY*1103515245+12345
jv=base.I32_rem_u_s(int32(uint32(f5)>>16)&32767,s)
jw= *_i32(a,uint32(y+jv<<2))
*_i32(a,uint32(ar+f4))=jw
f6=f5
c9:cW=cW+4
cX=cX+8
a5=a5+1
cY=f6
goto ce
c8:a6=0
c0=cX
da:if a6==4{f6=cY
goto c9
}
jt= *_i32(a,uint32(c0))
ju=base.I32_div_s(jt+cZ>>1,cZ)
*_u16(a,uint32(cW+a6))=uint16(ju)
a6=a6+2
c0=c0+4
goto da
ch:c4=1
ga=f7-c4
if ga!=0{c2=c2+c4
c3=c3+c4
f7=ga
goto cg
}
c5=c1
goto y
ci: *_i64(a,uint32(as))=0
goto cj
ck:gd=s
goto cl
cm:gf=ge
goto cn
cp:gg=y+at<<2
jy=Fn29318(m,gg,ar)
a=m.M
gh=gb+at
jz=0
*_u8(a,uint32(gh))=uint8(jz)
c6=ar+4
a7=1
a8=jy
db:if a7==gf{goto dc
}
gi=Fn29318(m,gg,c6)
a=m.M
if gi<a8{goto dd
}
gj=a8
de:c6=c6+4
a7=a7+1
a8=gj
goto db
dc:if as!=0{goto df
}
dg:at=at+1
goto co
df:lY= *_i64(a,uint32(as))
*_i64(a,uint32(as))=lY+base.I64_extend_i32_s(a8)
goto dg
dd: *_u8(a,uint32(gh))=uint8(a7)
gj=gi
goto de
cr:gk=c7
goto cs
ct:base.MemoryCopy(m,c,d+4128,a1)
goto cu
dh:gy=l<<1
N=0
dc=c|4
di:if uint32(N)<uint32(gy-2){goto dj
}
gE=0
if gE<s{goto dk
}
gF=gE
dl:gG=1
if l<=gG{goto dm
}
gH=l
dn:au=0
do:if au!=gF{goto dp
}
if base.B2i32(p==w)&base.B2i32(u==aW)!=0{goto D
}
gM=0
gN=w-p
di=u-1
gO=w*di
dj=di
bh=r+gO
dk=r+p*di
dq:if dj<0{goto dr
}
if p!=0{goto ds
}
dt:if gN!=0{goto du
}
dv:dj=dj-1
bh=bh+(gM-w)
dk=dk+(gM-p)
goto dq
B:goto dh
cx:if L<=int32(4)<<(uint(jB-8)%32){goto dw
}
dx:a9=gm+a9
goto cv
dw:jD=int32(*_u16(a,uint32(gl+da<<1)))
*_u16(a,uint32(gq))=uint16(jD)
goto dx
cy:gw=bb
goto cz
cA:gx=ba
goto cB
dj:gz=N+2
bc=c+N<<1
gA=int32(*_i16(a,uint32(bc)))
dd=dc
bd=N
be=gA
bf=gz
dy:if uint32(bf)<uint32(gy){goto dz
}
if N!=bd{goto dA
}
dB:N=gz
dc=dc+4
goto di
dz:de=int32(*_i16(a,uint32(dd)))
if de<be{goto dC
}
gB=bd
dD:if be<de{goto dE
}
gC=de
dF:dd=dd+4
bd=gB
be=gC
bf=bf+2
goto dy
dC:gB=bf
goto dD
dE:gC=be
goto dF
dA:df=c+bd<<1
jG=int32(*_u16(a,uint32(df)))
*_u16(a,uint32(bc))=uint16(jG)
jH=int32(*_u16(a,uint32(bc)+2))
gD=df+2
jI=int32(*_u16(a,uint32(gD)))
*_u16(a,uint32(bc)+2)=uint16(jI)
*_u16(a,uint32(gD))=uint16(jH)
*_u16(a,uint32(df))=uint16(gA)
goto dB
dk:gF=s
goto dl
dm:gH=gG
goto dn
dp:gI=y+au<<2
jJ=Fn29318(m,gI,c)
a=m.M
gJ=r+au
jK=0
*_u8(a,uint32(gJ))=uint8(jK)
dg=c+4
bg=1
dh=jJ
dG:if bg==gH{goto dH
}
gK=Fn29318(m,gI,dg)
a=m.M
if gK<dh{goto dI
}
gL=dh
dJ:dg=dg+4
bg=bg+1
dh=gL
goto dG
dH:au=au+1
goto do
dI: *_u8(a,uint32(gJ))=uint8(bg)
gL=gK
goto dJ
dK: *_u8(a,uint32(n)+131)=uint8(l)
jM=int32(*_u8(a,uint32(E)+76))
dn=n+98
do=c
dp=1
dL:if dp!=3{goto dM
}
jO= *_i32(a,uint32(l0)+uint32(_consts[91]))
if jO!=0{goto dN
}
l9= *_i64(a,uint32(aB))
j9=Fn29743(m,l0,l1,c+1056,t,l9)
a=m.M
ka=m.ExcPending
if ka!=0{goto b
}
g6= *_i32(a,uint32(c)+1056)
if g6==2147483647{goto f
}
kb=m.G0
bn=kb-32
m.G0=bn
g7=int32(*_u8(a,uint32(n)+3))
bo=int32(*_u8(a,uint32(n)+131))
kc=int32(*_u8(a,uint32(l0)+uint32(_consts[69])))
kd=int32(*_u8(a,uint32(n)))
ke=Fn27170(m,kc,kd)
a=m.M
if ke==0{P=D
goto g
}
if g7!=0{P=D
goto g
}
kf=int32(*_u8(a,uint32(n)+130))
du=0
kg= *_i32(a,uint32(l1+base.B2i32(kf!=du)<<3+base.B2i32(bo!=du)<<2)+uint32(_consts[92]))
g8=kg+D
if bo==du{P=g8
goto g
}
kh=int32(*_u8(a,uint32(t)+uint32(_consts[93])))
ki= *_i32(a,uint32(l1+kh*28+bo<<2)+uint32(_consts[94]))
kj= *_i32(a,uint32(l1)+1688)
kk=int32(*_u8(a,uint32(kj)))
kl=Fn29335(m,bo,kk)
a=m.M
g9=1
km=Fn27146(m,l1+224,g9,bn)
a=m.M
kn= *_i32(a,uint32(l0)+uint32(_consts[53]))
ko= *_i32(a,uint32(kn)+72)
kp=Fn29323(m,n+82,bn,km,ko)
a=m.M
kq=Fn29697(m,l1,g9,t)
a=m.M
P=ki+g8+kl+kp+kq
g:if uint32(t)<3{dv=P
goto E
}
ha=int32(*_u8(a,uint32(g7)+uint32(_consts[95])))
if uint32((ha-9)&255)<248{dv=P
goto E
}
kr=int32(*_i8(a,uint32(n)+77))
ks= *_i32(a,uint32(l1+ha*28+kr<<2)+uint32(_consts[96]))
dv=ks+P
E:m.G0=bn+32
dw=dv+g6
dO:hX= *_i64(a,uint32(c)+1064)
ma=int64(*_i32(a,uint32(l1)+uint32(_consts[57])))
hY=hX<<7+(ma*base.I64_extend_i32_s(dw)+256)>>9
mb= *_i64(a,uint32(aB))
if mb<=hY{goto f
}
*_i64(a,uint32(aB))=hY
base.MemoryCopy(m,ed,n,int32(160))
if fK!=0{goto dP
}
dQ: *_i32(a,uint32(l2))=dw
*_i64(a,uint32(l4))=hX
kt= *_i32(a,uint32(c)+1056)
*_i32(a,uint32(l3))=kt
ku=int32(*_u8(a,uint32(c)+1088))
*_u8(a,uint32(l5))=uint8(ku)
f:l=l+1
aX=aX+4
goto bT
D:goto dK
dr:if u<aW{goto dR
}
gP=u
dS:dl=gP-u
dm=r+u*w
dT:if dl==0{goto D
}
if w!=0{goto dU
}
dV:dl=dl-1
dm=w+dm
goto dT
dR:gP=aW
goto dS
dU:base.MemoryCopy(m,dm,r+gO,w)
goto dV
ds:base.MemoryCopy(m,bh,dk,p)
goto dt
du:gQ=p+bh
jL=int32(*_u8(a,uint32(gQ-1)))
base.MemoryFill(m,gQ,jL,gN)
goto dv
dM:dq=dn
bi=0
dW:if bi==aX{dn=dn+16
do=do+2
dp=dp+1
goto dL
}
bj=int32(*_i16(a,uint32(do+bi)))
if jM!=0{goto dX
}
gY=0
if gY<bj{goto dY
}
ds=gY
dZ:if 255<=ds{goto d0
}
gZ=ds
d1:g0=gZ
d2: *_u16(a,uint32(dq))=uint16(g0)
dq=dq+2
bi=bi+4
goto dW
dX:jN= *_i32(a,uint32(E)+72)
gR=0
if gR<bj{goto d3
}
C=gR
d4:switch jN-10{case 0:goto d5
default:case 2:goto d6
}
gS=255
if uint32(gS)<=uint32(C){goto d7
}
gT=C
d8:dr=gT
F:g0=dr
goto d2
d3:C=bj
goto d4
d6:gW=4095
if uint32(gW)<=uint32(C){goto d9
}
gX=C
ea:dr=gX
goto F
d5:gU=1023
if uint32(gU)<=uint32(C){goto eb
}
gV=C
ec:dr=gV
goto F
d7:gT=gS
goto d8
eb:gV=gU
goto ec
d9:gX=gW
goto ea
dY:ds=bj
goto dZ
d0:gZ=255
goto d1
dN:jP=m.G0
bk=jP-32
m.G0=bk
g1=int32(*_u8(a,uint32(n)+3))
bl=int32(*_u8(a,uint32(n)+131))
jQ=int32(*_u8(a,uint32(l0)+uint32(_consts[69])))
jR=int32(*_u8(a,uint32(n)))
jS=Fn27170(m,jQ,jR)
a=m.M
if jS==0{O=D
goto h
}
if g1!=0{O=D
goto h
}
jT=int32(*_u8(a,uint32(n)+130))
dt=0
jU= *_i32(a,uint32(l1+base.B2i32(jT!=dt)<<3+base.B2i32(bl!=dt)<<2)+uint32(_consts[92]))
g2=jU+D
if bl==dt{O=g2
goto h
}
jV=int32(*_u8(a,uint32(t)+uint32(_consts[93])))
jW= *_i32(a,uint32(l1+jV*28+bl<<2)+uint32(_consts[94]))
jX= *_i32(a,uint32(l1)+1688)
jY=int32(*_u8(a,uint32(jX)))
jZ=Fn29335(m,bl,jY)
a=m.M
g3=1
j0=Fn27146(m,l1+224,g3,bk)
a=m.M
j1= *_i32(a,uint32(l0)+uint32(_consts[53]))
j2= *_i32(a,uint32(j1)+72)
j3=Fn29323(m,n+82,bk,j0,j2)
a=m.M
j4=Fn29697(m,l1,g3,t)
a=m.M
O=jW+g2+jZ+j3+j4
h:if uint32(t)<3{bm=O
goto G
}
g4=int32(*_u8(a,uint32(g1)+uint32(_consts[95])))
if uint32((g4-9)&255)<248{bm=O
goto G
}
j5=int32(*_i8(a,uint32(n)+77))
j6= *_i32(a,uint32(l1+g4*28+j5<<2)+uint32(_consts[96]))
bm=j6+O
G:m.G0=bk+32
hW= *_i64(a,uint32(aB))
l8=int64(*_i32(a,uint32(l1)+uint32(_consts[57])))
if hW<=(l8*base.I64_extend_i32_s(bm)+256)>>9{goto e
}
j7=Fn29743(m,l0,l1,c+1056,t,hW)
a=m.M
j8=m.ExcPending
if j8!=0{goto b
}
g5= *_i32(a,uint32(c)+1056)
if g5==2147483647{goto f
}
dw=g5+bm
goto dO
dP:base.MemoryCopy(m,ec,r,fK)
goto dQ
a:v=v+1
f=j
g=k
h=i
goto U
W:kz=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
if kz!=0{goto Y
}
j=f
k=g
i=h
goto a
Z:kE=int32(*_u8(a,uint32(l0)+uint32(_consts[98])))
if kE&1==0{j=f
k=g
i=h
goto a
}
goto aa
ab:kG=int32(*_u16(a,uint32(hc<<1)+uint32(_consts[99])))
if hd&kG==0{j=f
k=g
i=h
goto a
}
goto ac
H:dZ=0
*_u16(a,uint32(e)+80)=uint16(dZ)
*_u16(a,uint32(l1)+uint32(_consts[100]))=uint16(dZ)
*_u8(a,uint32(l1)+uint32(_consts[101]))=uint8(dZ)
j=f
k=g
i=h
goto a
i:lA= *_i32(a,uint32(b)+8)
lB=int32(*_u8(a,uint32(e)+2))
dW= *_i32(a,uint32(aA+lB*56+dx))
lC=m.G0
by=lC-32
m.G0=by
hQ=int32(*_u8(a,uint32(e)+3))
bz=int32(*_u8(a,uint32(e)+131))
lD=int32(*_u8(a,uint32(l0)+uint32(_consts[69])))
lE=int32(*_u8(a,uint32(e)))
lF=Fn27170(m,lD,lE)
a=m.M
if lF==0{U=dW
goto j
}
if hQ!=0{U=dW
goto j
}
lG=int32(*_u8(a,uint32(e)+130))
dX=0
lH= *_i32(a,uint32(l1+base.B2i32(lG!=dX)<<3+base.B2i32(bz!=dX)<<2)+uint32(_consts[92]))
hR=lH+dW
if bz==dX{U=hR
goto j
}
lI=int32(*_u8(a,uint32(l6)+uint32(_consts[102])))
lJ= *_i32(a,uint32(l1+lI*28+bz<<2)+uint32(_consts[94]))
lK= *_i32(a,uint32(l1)+1688)
lL=int32(*_u8(a,uint32(lK)))
lM=Fn29335(m,bz,lL)
a=m.M
hS=1
lN=Fn27146(m,l1+224,hS,by)
a=m.M
lO= *_i32(a,uint32(l0)+uint32(_consts[53]))
lP= *_i32(a,uint32(lO)+72)
lQ=Fn29323(m,e+82,by,lN,lP)
a=m.M
lR=Fn29697(m,l1,hS,l6)
a=m.M
U=lJ+hR+lM+lQ+lR
j:if uint32(l6)<3{dY=U
goto I
}
hT=int32(*_u8(a,uint32(hQ)+uint32(_consts[59])))
if uint32((hT-9)&255)<248{dY=U
goto I
}
lS=int32(*_i8(a,uint32(e)+77))
lT= *_i32(a,uint32(l1+hT*28+lS<<2)+uint32(_consts[96]))
dY=lT+U
I:m.G0=by+32
h9= *_i64(a,uint32(b)+16)
mo=int64(*_i32(a,uint32(l1)+uint32(_consts[57])))
hU=lA+dY
bB=h9<<7+(mo*base.I64_extend_i32_s(hU)+256)>>9
if g<=bB{goto ed
}
base.MemoryCopy(m,b+168,e,int32(160))
*_i32(a,uint32(l2))=hU
*_i64(a,uint32(l4))=h9
lU= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l3))=lU
lV=int32(*_u8(a,uint32(b)+40))
*_u8(a,uint32(l5))=uint8(lV)
*_i64(a,uint32(b)+160)=bB
j=bB
k=bB
i=bx
goto a
ad:if bF==0{j=f
k=g
i=h
goto a
}
kI=int32(*_u8(a,uint32(l0)+uint32(_consts[103])))
if kI!=1{j=f
k=g
i=h
goto a
}
kJ= *_i32(a,uint32(l1)+uint32(_consts[52]))
he= *_i32(a,uint32(kJ))
kK=int32(*_u16(a,uint32(he)+155))
kL= *_i32(a,uint32(o+kK&7<<2)+uint32(_consts[54]))
if kL!=0{bp=0
goto k
}
hf=3
kM= *_i32(a,uint32(o)+1360)
kN=int32(*_u8(a,uint32(he)))
kO= *_i32(a,uint32(o)+1356)
kP=int32(*_u8(a,uint32(kM+(kN<<2+24791040+kO<<1))))
dz=int32(*_u8(a,uint32(kP)+uint32(_consts[104])))
switch dz-11{case 0,1:bp=hf
goto k
case 2,3,4,5:goto ee
case 6:goto ef
case 7:goto eg
default:}
if dz==4{bp=hf
goto k
}
ee:bp=dz
k:Q=bp
J:aw= *_i32(a,uint32(l0)+uint32(_consts[105]))
hg=1
*_u8(a,uint32(l1)+uint32(_consts[101]))=uint8(hg)
kQ=0
*_u8(a,uint32(b)+40)=uint8(kQ)
d0=9223372036854775807
*_i64(a,uint32(b)+32)=d0
*_i64(a,uint32(b)+24)=d0
*_i64(a,uint32(b)+16)=d0
*_i64(a,uint32(b)+8)=2147483647
bq=Fn29777(m,l0,l1,hg,Q,aw)
a=m.M
kR=m.ExcPending
if kR!=0{goto b
}
br=Fn29777(m,l0,l1,2,Q,aw)
a=m.M
kS=m.ExcPending
if kS!=0{goto b
}
if aw==1{goto eh
}
ei:Fn29778(m,l0,l1,1,Q,aw,b+1696,bq)
a=m.M
k5=m.ExcPending
if k5!=0{goto b
}
Fn29778(m,l0,l1,2,Q,aw,b+368,br)
a=m.M
k6=m.ExcPending
if k6!=0{goto b
}
dE=0
*_u16(a,uint32(l1)+uint32(_consts[100]))=uint16(dE)
*_u8(a,uint32(l1)+uint32(_consts[101]))=uint8(dE)
R=dE
ej:if R==33{goto ek
}
hw=b+1696+R*40
k7= *_i32(a,uint32(hw))
if k7==2147483647{goto K
}
dF=R-16
if dF==0{goto el
}
hy=dF>>31
if 16<uint32(R){goto em
}
hz=1
en:dG=hy^ -1+(dF^hy)
dH=hz
eo:ax= -1320
ay= -16
ep:if ax==0{goto K
}
az=b+368+ax
hA= *_i32(a,uint32(az+1320))
if hA==2147483647{goto l
}
if ax!= -680{goto eq
}
dI=0
if dH==dI{goto l
}
dJ=dI
hE=dI
er:base.MemoryCopy(m,b+328,hw,int32(40))
hF=hE+(dH*3-1)
hG= *_i32(a,uint32(b)+328)
if hG==2147483647{goto es
}
hZ=2147483647
h0=base.I64_extend_i32_s(hG)+base.I64_extend_i32_s(hA)
if hZ<=h0{goto et
}
h1=h0
eu:dK=base.I32_wrap_i64(h1)
*_i32(a,uint32(b)+328)=dK
k8= *_i32(a,uint32(b)+332)
if k8==0{goto ev
}
ew:mg= *_i64(a,uint32(b)+336)
mh= *_i64(a,uint32(az+1328))
*_i64(a,uint32(b)+336)=mg+mh
h2= *_i64(a,uint32(b)+352)
if h2==9223372036854775807{goto L
}
h3= *_i64(a,uint32(az+1344))
if h3==9223372036854775807{goto L
}
*_i64(a,uint32(b)+352)=h2+h3
L:la=int32(*_u8(a,uint32(b)+360))
lb=int32(*_u8(a,uint32(az+1352)))
lc=la&lb
*_u8(a,uint32(b)+360)=uint8(lc)
if dK==2147483647{goto M
}
hI=l1+24448+hF<<7
hJ=2
ld= *_i32(a,uint32(hI+dG<<(uint(hJ)%32)))
le= *_i32(a,uint32(hI+dJ<<(uint(hJ)%32)- -64))
*_i32(a,uint32(b)+328)=ld+dK+le
M:hK= *_i32(a,uint32(l1)+uint32(_consts[57]))
x=b+328
bs= *_i32(a,uint32(x))
if bs==2147483647{goto m
}
d3= *_i64(a,uint32(x)+8)
if d3==9223372036854775807{goto m
}
mi= *_i64(a,uint32(x)+16)
if mi==9223372036854775807{goto m
}
if 0<=bs{goto ex
}
h4=d3<<7-(base.I64_extend_i32_s(hK)*base.I64_extend_i32_u(0-bs)+256)>>9
ey: *_i64(a,uint32(x)+16)=h4
ez:mj= *_i64(a,uint32(b)+344)
mk= *_i64(a,uint32(b)+24)
if mk<=mj{goto l
}
base.MemoryCopy(m,b+8,b+328,int32(40))
*_u8(a,uint32(e)+80)=uint8(hF)
lg=dJ+dG<<4
*_u8(a,uint32(e)+81)=uint8(lg)
l:ax=ax+40
ay=ay+1
goto ep
ef:Q=9
goto J
eg:Q=10
goto J
eh:hh=16
if base.B2i32(bq==hh)&base.B2i32(br==hh)!=0{goto H
}
hi=0
dA=bq-16
if dA!=0{goto eA
}
hl=hi
hm=hi
eB:kT= *_i32(a,uint32(l1)+uint32(_consts[52]))
kU= *_i32(a,uint32(kT))
dB=br-16
if dB!=0{goto eC
}
hp=0
hq=0
eD:hr=7
hs=hl+(l1+24320)+hq<<(uint(hr)%32)
dC=2
kV= *_i32(a,uint32(hs+hp<<(uint(dC)%32)- -64))
kW= *_i32(a,uint32(hs+hm<<(uint(dC)%32)))
kX= *_i32(a,uint32(l1)+uint32(_consts[52]))
ht= *_i32(a,uint32(kX))
dD=int32(*_u8(a,uint32(ht)))
kY=int32(*_u16(a,uint32(ht)+155))
kZ= *_i32(a,uint32(o+kY&hr<<(uint(dC)%32))+uint32(_consts[54]))
if kZ!=0{goto eE
}
hu=int32(base.Ui32(int32(3083263))>>(uint(dD)%32))&base.B2i32(int32(1)<<(uint(dD)%32)&2033663!=0)
eF:k3=int32(*_u8(a,uint32(kU)+2))
k4= *_i32(a,uint32(l1+hu*728+k3*56)+uint32(_consts[106]))
me=int64(*_i32(a,uint32(l1)+uint32(_consts[57])))
if f<(base.I64_extend_i32_s(kV+kW+k4)*me+256)>>9{goto H
}
goto ei
eA:hj=dA>>31
if 16<bq{goto eG
}
hk=384
eH:hl=hk
hm=hj^ -1+(hj^dA)
goto eB
eG:hk=768
goto eH
eC:hn=dB>>31
if 16<br{goto eI
}
ho=1
eJ:hp=hn^ -1+(hn^dB)
hq=ho
goto eD
eI:ho=2
goto eJ
eE:k0= *_i32(a,uint32(o)+1360)
k1= *_i32(a,uint32(o)+1356)
k2=int32(*_u8(a,uint32(k0+(dD<<2+24791040+k1<<1))))
hu=base.B2i32(k2==0)
goto eF
ek:mf= *_i64(a,uint32(b)+24)
if mf<f{bx=h
goto i
}
hv=0
*_u16(a,uint32(e)+80)=uint16(hv)
*_u8(a,uint32(b)+40)=uint8(hv)
d1=9223372036854775807
*_i64(a,uint32(b)+32)=d1
*_i64(a,uint32(b)+24)=d1
*_i64(a,uint32(b)+16)=d1
*_i64(a,uint32(b)+8)=2147483647
j=f
k=g
i=h
goto a
K:R=R+1
goto ej
el:hx=0
dG=hx
dH=hx
goto eo
em:hz=2
goto en
eq:hB=ay>>31
hC=16
if uint32(hC)<uint32(ay+hC){goto eK
}
hD=1
eL:dJ=hB^ -1+(ay^hB)
hE=hD
goto er
eK:hD=2
goto eL
es:hH=0
*_u8(a,uint32(b)+360)=uint8(hH)
d2=9223372036854775807
*_i64(a,uint32(b)+352)=d2
*_i64(a,uint32(b)+344)=d2
*_i64(a,uint32(b)+336)=d2
*_i32(a,uint32(b)+332)=hH
goto M
et:h1=hZ
goto eu
ev:k9= *_i32(a,uint32(az+1324))
*_i32(a,uint32(b)+332)=k9
goto ew
m:lf=0
*_u8(a,uint32(x)+32)=uint8(lf)
d4=9223372036854775807
*_i64(a,uint32(x)+24)=d4
*_i64(a,uint32(x)+16)=d4
*_i64(a,uint32(x)+8)=d4
*_i64(a,uint32(x))=2147483647
goto ez
ex:h4=d3<<7+(base.I64_extend_i32_s(hK)*base.I64_extend_i32_u(bs)+256)>>9
goto ey
c:if v!=4{goto N
}
lt=int32(*_u8(a,uint32(l0)+uint32(_consts[107])))
if lt!=1{goto N
}
bw=1
dV=l1+96
eM:lu= *_i32(a,uint32(l0)+uint32(_consts[53]))
lv=int32(*_u8(a,uint32(lu)+77))
if lv!=0{j=f
k=g
i=h
goto a
}
if 2<uint32(bw){j=f
k=g
i=h
goto a
}
lw=Fn27557(m,l0,o,dV,l6,bw)
a=m.M
lx=m.ExcPending
if lx!=0{goto b
}
if uint32(lw)<20{bw=bw+1
dV=dV+72
goto eM
}
N:ly=Fn29743(m,l0,l1,b+8,l6,f)
a=m.M
lz=m.ExcPending
if lz!=0{goto b
}
if ly==0{j=f
k=g
i=h
goto a
}
bx=h
goto i
af:hN=0
T=hN
dO=hN
dP=b+1696
eN:if 4<=uint32(T){goto eO
}
if T!=0{goto eP
}
h5=3
eQ:dQ=0
dR=T
eR:hO=dQ+8
if hO==24{goto eS
}
*_u8(a,uint32(dM)+77)=uint8(dR)
h6=9223372036854775807
d5= *_i64(a,uint32(b)+368)
if d5==h6{goto eT
}
h7=d5>>(uint(h5)%64)+d5
eU:d6=Fn29781(m,l0,l1,l6,hM,h7,b+52,b+8,b+328,b+368)
a=m.M
lp=m.ExcPending
if lp!=0{goto b
}
*_i64(a,uint32(dQ+dP))=d6
if T!=0{dQ=hO
dR=dR+dO
goto eR
}
if d6==9223372036854775807{j=f
k=g
i=S
goto a
}
*_i64(a,uint32(b)+1704)=d6
eS:T=T+2
dO=dO-4
dP=dP+32
goto eN
eO:dS=b+1696
bu=1
dT= -2
eV:if uint32(bu)<=3{goto eW
}
lr= *_i32(a,uint32(b)+328)
*_u8(a,uint32(dM)+77)=uint8(lr)
ls= *_i32(a,uint32(b)+8)
if ls!=2147483647{bx=S
goto i
}
j=f
k=g
i=S
goto a
eP:h5=5
goto eQ
eT:h7=h6
goto eU
eX:dS=dS+32
bu=bu+2
dT=dT-4
goto eV
eW:bv=0
dU=bu
eY:if bv==16{goto eX
}
d7= *_i64(a,uint32(b)+368)
h8=d7>>5+d7
hP=bv+dS
ml= *_i64(a,uint32(hP+32))
if h8<ml{goto eZ
}
e0: *_u8(a,uint32(dM)+77)=uint8(dU)
mn=Fn29781(m,l0,l1,l6,hM,d7,b+52,b+8,b+328,b+368)
a=m.M
lq=m.ExcPending
if lq!=0{goto b
}
e1:bv=bv+8
dU=dU+dT
goto eY
eZ:mm= *_i64(a,uint32(hP))
if h8<mm{goto e1
}
goto e0
ed:j=g
k=g
i=bx
goto a
}
func Fn30047(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var a6,mm,b,mn,bT,mo,mp,mq,fr,mr,ms,fs,mt,mu,mv,mw int32
var mx,ft,my,mz,fu,mA,mB,mC,mD,mE,cM,bU,aR,mF,bV,cN int32
var bW,bX,mG,mH,mI,mJ,mK,mL,mM,mN,fv,a7,fw,cO,mO,mP int32
var mQ,mR,mS,mT,mU,mV,mW,mX,s,g,fx,fy,mY,fz,t,mZ int32
var fA,m0,fB,m1,fC,m2,fD,m3,fE,m4,fF,m5,fG,m6,fH,m7 int32
var fI,m8,fJ,m9,fK,na,fL,nb,fM,nc,fN,cP,fO,u,fP,cQ int32
var c,bY,cR,fQ,bZ,cS,nd,ne,nf,ng,nh,ni,nj,nk,nl,nm int32
var h,i,fR,fS,nn,fT,v,no,fU,np,fV,nq,fW,nr,fX,ns int32
var fY,nt,fZ,nu,f0,nv,f1,nw,f2,nx,f3,ny,f4,nz,f5,nA int32
var f6,nB,f7,cT,f8,w,f9,cU,ga,b0,gb,nC,gc,b1,nD,nE int32
var gd,nF,nG,ge,nH,nI,gf,nJ,nK,nL,gg,cV,gh,cW,gi,gj int32
var gk,gl,gm,gn,gp,cX,cY,nM,a8,gq,gr,b2,nN,nO,cZ,gs int32
var gt,gu,aq,j,nP,nQ,nR,nS,nT,nU,nV,nW,nX,nY,nZ,n0 int32
var n1,n2,n3,n4,gv,n5,n6,d,n7,n8,n9,oa,ob,oc,od,oe int32
var of,og,oh,oi,oj,ok,ol,a9,om,on,oo,op,oq,or,gw,gx int32
var V,H,k,gy,gz,gA,gB,gC,gD,gE,ba,gF,os,gG,gH,gI int32
var ot,gJ,ou,c0,ov,gK,ow,gL,ox,oy,oz,gM,b3,b4,ar,b5 int32
var aS,c1,b6,oA,oB,oC,oD,gN,oE,oF,c2,bb,oG,as,gO,oH int32
var oI,c3,oJ,oK,D,gP,bc,oL,gQ,gR,bd,oM,gS,c4,c5,gT int32
var gU,c6,W,c7,I,c8,X,c9,be,da,Y,db,b7,dc,bf,dd int32
var bg,de,gV,oN,aT,df,gW,oO,gX,oP,gY,Z,dg,oQ,gZ,dh int32
var g0,g1,oR,g2,g3,g4,g5,aU,g6,g7,g8,g9,ha,oS,oT,oU int32
var oV,hb,oW,hc,oX,at,au,av,hd,aw,di,oY,he,hf,hg,hh int32
var oZ,o0,o1,o2,hi,o3,hj,o4,bh,bi,bj,hk,aV,dj,hl,hm int32
var hn,ho,dk,dl,b8,hp,hq,dm,dn,o5,do,o6,hr,hs,o7,o8 int32
var ht,o9,dp,pa,pb,pc,hu,pd,pe,pf,pg,ph,pi,pj,pk,pl int32
var x,l,hv,hw,pm,hx,y,pn,hy,po,hz,pp,hA,pq,hB,pr int32
var hC,ps,hD,pt,hE,pu,hF,pv,hG,pw,hH,px,hI,py,hJ,pz int32
var hK,pA,hL,dq,hM,z,hN,pB,pC,J,hO,dr,pD,hP,pE,pF int32
var pG,pH,pI,pJ,pK,b9,ds,bk,ca,bl,hQ,pL,hR,pM,hS,pN int32
var hT,pO,pP,pQ,dt,hU,pR,cb,hV,K,pS,hW,pT,ax,pU,pV int32
var pW,pX,pY,pZ,p0,p1,p2,hX,cc,p3,p4,p5,hY,p6,p7,p8 int32
var hZ,p9,qa,qb,h0,qc,qd,qe,qf,h1,qg,qh,qi,h2,qj,du int32
var qk,ql,qm,h3,h4,h5,h6,qn,qo,dv,qp,qq,h7,qr,qs,qt int32
var qu,qv,qw,h8,dw,cd,ce,qx,qy,qz,dx,bm,dy,bn,dz,h9 int32
var ia,qA,qB,qC,qD,qE,qF,qG,A,n,ib,ic,qH,id,B,qI int32
var ie,qJ,ig,qK,ih,qL,ii,qM,ij,qN,ik,qO,il,qP,im,qQ int32
var in,qR,io,qS,ip,qT,iq,qU,ir,qV,is,dA,it,C,iu,qW int32
var qX,qY,qZ,iv,cf,dB,dC,iw,ix,q0,q1,q2,q3,q4,iy,q5 int32
var q6,q7,dD,cg,q8,q9,iz,iA,iB,iC,iD,iE,ra,rb,rc,iF int32
var rd,re,rf,rg,rh,ri,rj,iG,o,rk,rl,rm,rn,ro,rp,rq int32
var rr,rs,rt,ru,rv,rw,rx,ry,rz,iH,rA,e,rB,rC,rD,rE int32
var rF,rG,rH,rI,rJ,rK,rL,rM,rN,rO,rP,bo,rQ,rR,rS,rT int32
var rU,rV,iI,iJ,aa,L,p,iK,iL,iM,iN,rW,dE,rX,rY,rZ int32
var r0,r1,r2,r3,r4,ch,r5,r6,dF,iO,iP,r7,r8,iQ,r9,sa int32
var iR,aW,dG,bp,sb,ay,sc,sd,dH,se,sf,E,iS,bq,sg,iT int32
var iU,br,sh,iV,dI,dJ,iW,iX,dK,ab,dL,N,dM,ac,dN,bs int32
var dO,ad,dP,ci,dQ,bt,dR,bu,dS,iY,si,aX,dT,iZ,sj,i0 int32
var sk,i1,ae,dU,sl,i2,dV,i3,i4,sm,i5,i6,i7,i8,aY,i9 int32
var ja,jb,jc,jd,sn,so,sp,sq,je,sr,jf,ss,az,aA,aB,jg int32
var aC,dW,st,jh,ji,jj,jk,su,sv,sw,sx,jl,sy,jm,sz,bv int32
var bw,bx,jn,aZ,dX,jo,jp,jq,jr,dY,dZ,cj,js,jt,d0,d1 int32
var sA,d2,sB,ju,jv,sC,sD,jw,sE,d3,sF,sG,sH,jx,sI,sJ int32
var jy,jz,sK,O,jA,sL,aD,sM,d4,sN,sO,sP,sQ,sR,sS,sT int32
var sU,jB,ck,sV,sW,jC,sX,sY,sZ,s0,s1,s2,d5,jD,s3,jE int32
var a0,cl,s4,s5,s6,s7,s8,s9,ta,tb,tc,td,te,tf,tg,th int32
var ti,tj,jF,tk,tl,d6,cm,tm,tn,to,tp,tq,tr,ts,tt,jG int32
var jH,jI,cn,tu,tv,jJ,tw,tx,jK,ty,tz,jL,tA,tB,jM,jN int32
var d7,jO,jP,jQ,co,tC,tD,jR,tE,tF,jS,tG,tH,jT,tI,tJ int32
var aE,q,tK,tL,tM,tN,tO,tP,tQ,tR,tS,tT,tU,tV,tW,tX int32
var tY,tZ,jU,t0,t1,f,t2,t3,t4,t5,t6,t7,t8,t9,ua,ub int32
var uc,ud,ue,uf,ug,by,uh,ui,uj,uk,ul,um,jV,jW,af,P int32
var r,jX,jY,jZ,j0,bz,j1,un,j2,uo,j3,up,j4,uq,ur,j5 int32
var us,j6,ut,uu,uv,uw,ux,j7,cp,d8,j8,uy,uz,uA,uB,uC int32
var uD,cq,j9,bA,ka,cr,uE,uF,uG,uH,uI,kb,uJ,uK,kc,a1 int32
var uL,d9,bB,uM,aF,uN,uO,ea,uP,uQ,F,kd,bC,uR,ke,kf int32
var bD,uS,kg,eb,ec,kh,ki,ed,ag,ee,Q,ef,ah,eg,bE,eh int32
var ai,ei,cs,ej,bF,ek,bG,el,kj,uT,a2,em,kk,uU,kl,uV int32
var km,aj,en,uW,kn,eo,ko,kp,uX,kq,kr,ks,kt,a3,ku,kv int32
var kw,kx,ky,uY,uZ,u0,u1,kz,u2,kA,u3,aG,aH,aI,kB,aJ int32
var ep,u4,kC,kD,kE,kF,u5,u6,u7,u8,kG,u9,kH,va,bH,bI int32
var bJ,kI,a4,eq,kJ,kK,kL,kM,er,es,ct,kN,kO,et,eu,vb int32
var ev,vc,kP,kQ,vd,ve,kR,vf,ew,vg,vh,vi,kS,vj,vk,kT int32
var kU,vl,R,kV,vm,aK,vn,ex,vo,vp,vq,vr,vs,vt,vu,vv int32
var kW,cu,vw,vx,kX,vy,vz,vA,kY,vB,vC,vD,kZ,vE,vF,vG int32
var vH,k0,vI,vJ,vK,vL,vM,vN,vO,k1,vP,vQ,cv,vR,vS,vT int32
var vU,ey,vV,vW,vX,vY,vZ,ez,cw,v0,v1,v2,v3,v4,eA,k2 int32
var v5,v6,v7,v8,v9,k3,k4,k5,wa,wb,wc,wd,we,wf,wg,eB int32
var k6,k7,k8,wh,wi int32
var cx,k9,la,wj,lb,wk,wl,lc,ld,le,lf,lg,eC,eD,wm,wn int64
var lh,wo,li,wp,wq,lj,lk,ll,lm,ln,eE,eF,wr,lo,ws,wt int64
var wu,wv,ww,wx,wy,wz,wA,lp,eG,lq,wB,cy,bK,eH,eI,eJ int64
var eK,ak,wC,cz,wD,lr,eL,aL,eM,ls,wE,eN,eO,lt,aM,wF int64
var lu,lv,bL,S,wG,eP,wH,eQ,lw,eR,wI,lx,ly,cA,al,eS int64
var lz,eT,eU,lA,lB,lC,wJ,wK,wL,wM,eV,a5,bM,bN,bO,wN int64
var wO,wP,wQ,wR,wS,lD,wT,wU,wV,wW,wX,wY,lE,wZ,eW,lF int64
var lG,lH,lI,eX,lJ,lK,lL,lM,w0,eY,lN,lO,eZ,lP,lQ,e0 int64
var e1,e2,e3,e4,w1,w2,w3,w4,w5,am,w6,cB,w7,lR,e5,aN int64
var e6,lS,w8,e7,e8,lT,aO,w9,lU,lV,bP,T,xa,e9,xb,fa int64
var lW,fb,xc,lX,lY,cC,an,xd,xe,lZ,fc,l3,G,fd,l4,fe int64
var xf,cD,l5,bQ,cE,ff,l6,bR,cF,fg,l7,cG,l8,cH,l9,ma int64
var mb,cI,fh,fi,fj,xg,mc,ao,xh,cJ,xi,md,fk,aP,fl,me int64
var xj,fm,fn,mf,aQ,xk,mg,mh,bS,U,xl,fo,xm,fp,mi,fq int64
var xn,mj,mk,cK,ap,xo,cL,ml int64
_,_,_,_,_,_=pB,p3,sV,tf,tj,vw
a6=0
cx=0
mm=m.G0
b=mm-944
m.G0=b
*_i32(a,uint32(l1)+864)=a6
*_i64(a,uint32(l1)+32)=36028797018963967
mn= *_i32(a,uint32(l0)+24)
bT= *_i32(a,uint32(mn)+uint32(_consts[108]))
*_i64(a,uint32(l1))=cx
*_i64(a,uint32(l1)+8)=cx
*_i64(a,uint32(l1)+16)=cx
*_i64(a,uint32(l1)+24)=cx
mo= *_i32(a,uint32(l0)+20)
mp= *_i32(a,uint32(l0))
if mp!=0{goto z
}
fr=0
A:mr= *_i32(a,uint32(l0)+4)
if mr!=0{goto B
}
fs=0
C:mt= *(*int32)(unsafe.Add(a,_consts[109]))
m.T0[mt].(func(*base.Module,int32,int32,int32))(m,mo,fr,fs)
a=m.M
mu=m.ExcPending
if mu!=0{goto a
}
mv= *_i32(a,uint32(l0)+20)
mw= *_i32(a,uint32(l0))
if mw!=0{goto D
}
ft=0
E:my= *_i32(a,uint32(l0)+4)
if my!=0{goto F
}
fu=0
G:mA= *(*int32)(unsafe.Add(a,_consts[110]))
m.T0[mA].(func(*base.Module,int32,int32,int32))(m,mv,ft,fu)
a=m.M
mB=m.ExcPending
if mB!=0{goto a
}
if l2!=0{goto H
}
s2= *_i32(a,uint32(l0)+28)
d5=int32(*_u8(a,uint32(s2)))
if 2<=bT{goto I
}
s3= *_i32(a,uint32(l0)+24)
jE=3
lZ= *_i64(a,uint32(s3+int32(uint32(d5)>>5)&jE*744)+1144)
fc=36028797018963967
if d5&jE!=1{l8=lZ
cH=fc
l9=fc
goto p
}
l3=lZ
G=fc
J:a0= *_i32(a,uint32(l0)+8)
cl= *_i32(a,uint32(l0)+20)
s4= *(*int32)(unsafe.Add(a,_consts[111]))
s5=m.T0[s4].(func(*base.Module,int32,int32)int32)(m,a0,cl)
a=m.M
s6=m.ExcPending
if s6!=0{goto a
}
fd=int64(*(*uint16)(unsafe.Add(a,_consts[112])))
s7= *(*int32)(unsafe.Add(a,_consts[111]))
s8=m.T0[s7].(func(*base.Module,int32,int32)int32)(m,a0,cl+16)
a=m.M
s9=m.ExcPending
if s9!=0{goto a
}
l4=8
fe=fd*106+base.I64_extend_i32_s(s8)<<(uint(l4)%64)
xf=int64(*(*uint16)(unsafe.Add(a,_consts[113])))
cD=xf*106+base.I64_extend_i32_s(s5)<<(uint(l4)%64)
ta=base.B2i32(fe<cD)
if fe<cD{goto K
}
l5=cD
L:tb=base.B2i32(fd<=G)
if fd<=G{goto M
}
bQ=cD
N:cE=int64(*(*uint16)(unsafe.Add(a,_consts[114])))
tc= *(*int32)(unsafe.Add(a,_consts[111]))
td=m.T0[tc].(func(*base.Module,int32,int32)int32)(m,a0,cl+512)
a=m.M
te=m.ExcPending
if te!=0{goto a
}
ff=cE*106+base.I64_extend_i32_s(td)<<8
if ff<bQ{goto O
}
l6=bQ
P:tf=base.B2i32(G<cE)
if G<cE{goto Q
}
bR=l6
R:cF=int64(*(*uint16)(unsafe.Add(a,_consts[115])))
tg= *(*int32)(unsafe.Add(a,_consts[111]))
th=m.T0[tg].(func(*base.Module,int32,int32)int32)(m,a0,cl+528)
a=m.M
ti=m.ExcPending
if ti!=0{goto a
}
fg=cF*106+base.I64_extend_i32_s(th)<<8
if fg<bR{goto S
}
l7=bR
T:tj=base.B2i32(G<cF)
if G<cF{goto U
}
cG=l7
V:jF= *_i32(a,uint32(l0))
if jF!=0{goto W
}
X:tl=int32(*_u8(a,uint32(a0)))
*_i32(a,uint32(b)+64)=tl*16843009
d6=0
Y:cm=d6+a0
tm= *_i32(a,uint32(cm))
tn= *_i32(a,uint32(b)+64)
if tm!=tn{goto f
}
to= *_i32(a,uint32(cm+4))
tp= *_i32(a,uint32(b)+64)
if to!=tp{goto f
}
tq= *_i32(a,uint32(cm+8))
tr= *_i32(a,uint32(b)+64)
if tq!=tr{goto f
}
ts= *_i32(a,uint32(cm+12))
tt= *_i32(a,uint32(b)+64)
if ts!=tt{goto f
}
jG=d6+32
if jG!=512{d6=jG
goto Y
}
if jF!=0{goto Z
}
jH=0
aa:jI= *_i32(a,uint32(l0)+36)
cn=jH&255*16843009
*_i32(a,uint32(jI))=cn
tu= *_i32(a,uint32(l0)+24)
tv= *_i32(a,uint32(tu)+48)
jJ=jI+tv
*_i32(a,uint32(jJ))=cn
tw= *_i32(a,uint32(l0)+24)
tx= *_i32(a,uint32(tw)+48)
jK=jJ+tx
*_i32(a,uint32(jK))=cn
ty= *_i32(a,uint32(l0)+24)
tz= *_i32(a,uint32(ty)+48)
*_i32(a,uint32(jK+tz))=cn
jL= *_i32(a,uint32(l0)+28)
tA=int32(*_u8(a,uint32(jL)))
tB=tA&252|1
*_u8(a,uint32(jL))=uint8(tB)
cL=cG
k:vK= *_i32(a,uint32(l0)+12)
vL= *_i32(a,uint32(l0)+36)
vM=int32(*_u8(a,uint32(vL)))
vN=Fn30048(m,l0,l1,vK,vM)
a=m.M
vO=m.ExcPending
if vO!=0{goto a
}
k1=vN
ml=cL
ab:if 0<bT{goto ac
}
ad:wc= *_i32(a,uint32(l0)+12)
wd= *_i32(a,uint32(l0)+28)
we=int32(*_u8(a,uint32(wd)))
wf=Fn30051(m,l0,l1,wc+16,int32(uint32(we)>>2)&3)
a=m.M
wg=m.ExcPending
if wg!=0{goto a
}
*_i64(a,uint32(l1)+32)=ml
eB=wf|k1
ae: *_i32(a,uint32(l1)+864)=eB
k6=eB
af:k7=base.B2i32(k6==0)
k8= *_i32(a,uint32(l0)+28)
wh=int32(*_u8(a,uint32(k8)))
wi=wh&239|k7<<4&16
*_u8(a,uint32(k8))=uint8(wi)
m.G0=b+944
return k7
z:mq= *_i32(a,uint32(l0)+308)
fr=mq
goto A
B:ms= *_i32(a,uint32(l0)+320)
fs=ms
goto C
a:return 0
D:mx= *_i32(a,uint32(l0)+312)
ft=mx
goto E
F:mz= *_i32(a,uint32(l0)+324)
fu=mz
goto G
H: *_i32(a,uint32(l0)+284)=base.B2i32(2<uint32(l2))
mC= *_i32(a,uint32(l0)+24)
mD= *_i32(a,uint32(l0)+28)
mE=int32(*_u8(a,uint32(mD)))
cM=mC+int32(uint32(mE)>>5)&3*744
k9=int64(*_i32(a,uint32(cM)+1104))
bU= *_i32(a,uint32(cM)+1124)
aR= *_i32(a,uint32(l0)+8)
mF=int32(*_u8(a,uint32(aR)))
*_i32(a,uint32(b)+64)=mF*16843009
bV=cM+408
cN=a6
ag:bW=1
bX=cN+aR
mG= *_i32(a,uint32(bX))
mH= *_i32(a,uint32(b)+64)
if mG!=mH{a7=bW
goto g
}
mI= *_i32(a,uint32(bX+4))
mJ= *_i32(a,uint32(b)+64)
if mI!=mJ{a7=bW
goto g
}
mK= *_i32(a,uint32(bX+8))
mL= *_i32(a,uint32(b)+64)
if mK!=mL{a7=bW
goto g
}
mM= *_i32(a,uint32(bX+12))
mN= *_i32(a,uint32(b)+64)
if mM!=mN{a7=bW
goto g
}
fv=cN+32
if fv!=512{cN=fv
goto ag
}
a7=0
g: *_i32(a,uint32(l1)+840)= -1
fw=0
*_i32(a,uint32(b)+904)=fw
cO= *_i32(a,uint32(l0)+16)
mO=Fn30048(m,l0,b- -64,cO,fw)
a=m.M
mP=m.ExcPending
if mP!=0{goto a
}
*_i32(a,uint32(b)+928)=mO
mQ= *(*int32)(unsafe.Add(a,_consts[111]))
mR=m.T0[mQ].(func(*base.Module,int32,int32)int32)(m,aR,cO)
a=m.M
mS=m.ExcPending
if mS!=0{goto a
}
*_i64(a,uint32(b)+64)=base.I64_extend_i32_s(mR)
if bU!=0{goto ah
}
la=0
ai: *_i64(a,uint32(b)+72)=la
wj=int64(*(*uint16)(unsafe.Add(a,_consts[113])))
*_i64(a,uint32(b)+80)=wj
mW=Fn30044(m,l0,b- -64)
a=m.M
mX=m.ExcPending
if mX!=0{goto a
}
lb=base.I64_extend_i32_s(mW)
*_i64(a,uint32(b)+88)=lb
if a7!=0{goto aj
}
lc= *_i64(a,uint32(b)+72)
ld= *_i64(a,uint32(b)+64)
s=0
g=b+136
fx=s
fy=17
ak:mY=int32(*_u16(a,uint32(g+2)))
fz=fx+base.B2i32(mY!=0)
if s<fz{goto al
}
t=0
mZ=int32(*_u16(a,uint32(g+4)))
fA=fz+base.B2i32(mZ!=t)
if s<fA{u=t
goto b
}
m0=int32(*_u16(a,uint32(g+6)))
fB=fA+base.B2i32(m0!=0)
if s<fB{u=t
goto b
}
m1=int32(*_u16(a,uint32(g+8)))
fC=fB+base.B2i32(m1!=0)
if s<fC{u=t
goto b
}
m2=int32(*_u16(a,uint32(g+10)))
fD=fC+base.B2i32(m2!=0)
if s<fD{u=t
goto b
}
m3=int32(*_u16(a,uint32(g+12)))
fE=fD+base.B2i32(m3!=0)
if s<fE{u=t
goto b
}
m4=int32(*_u16(a,uint32(g+14)))
fF=fE+base.B2i32(m4!=0)
if s<fF{u=t
goto b
}
m5=int32(*_u16(a,uint32(g+16)))
fG=fF+base.B2i32(m5!=0)
if s<fG{u=t
goto b
}
m6=int32(*_u16(a,uint32(g+18)))
fH=fG+base.B2i32(m6!=0)
if s<fH{u=t
goto b
}
m7=int32(*_u16(a,uint32(g+20)))
fI=fH+base.B2i32(m7!=0)
if s<fI{u=t
goto b
}
m8=int32(*_u16(a,uint32(g+22)))
fJ=fI+base.B2i32(m8!=0)
if s<fJ{u=t
goto b
}
m9=int32(*_u16(a,uint32(g+24)))
fK=fJ+base.B2i32(m9!=0)
if s<fK{u=t
goto b
}
na=int32(*_u16(a,uint32(g+26)))
fL=fK+base.B2i32(na!=0)
if s<fL{u=t
goto b
}
nb=int32(*_u16(a,uint32(g+28)))
fM=fL+base.B2i32(nb!=0)
if s<fM{u=t
goto b
}
nc=int32(*_u16(a,uint32(g+30)))
fN=fM+base.B2i32(nc!=0)
if s<fN{u=t
goto b
}
cP=1
fO=fy-cP
if uint32(cP)<uint32(fO){g=g+32
fx=fN
fy=fO
goto ak
}
u=cP
b:fP=u
am:if fP==0{cQ=a6
eC=lc
eD=ld
goto q
}
le=1
lf=lc<<(uint(le)%64)
*_i64(a,uint32(b)+72)=lf
lg=ld<<(uint(le)%64)
*_i64(a,uint32(b)+64)=lg
cQ=1
eC=lf
eD=lg
q:wm= *_i64(a,uint32(l0)+12)
*_i64(a,uint32(l0)+12)=base.I64_rotl(wm,int64(32))
wn= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+96)=(wn+lb)*k9+(eC+eD)<<8
c=l1
bY=1
cR=25639580
fQ=cQ
bZ=b- -64
an: *_i32(a,uint32(c)+840)=bY
cS= *_i32(a,uint32(l0)+16)
nd=Fn30048(m,l0,c,cS,bY)
a=m.M
ne=m.ExcPending
if ne!=0{goto a
}
*_i32(a,uint32(c)+864)=nd
nf= *(*int32)(unsafe.Add(a,_consts[111]))
ng=m.T0[nf].(func(*base.Module,int32,int32)int32)(m,aR,cS)
a=m.M
nh=m.ExcPending
if nh!=0{goto a
}
*_i64(a,uint32(c))=base.I64_extend_i32_s(ng)
if bU!=0{goto ao
}
lh=0
ap: *_i64(a,uint32(c)+8)=lh
wo=int64(*_u16(a,uint32(cR)))
*_i64(a,uint32(c)+16)=wo
nl=Fn30044(m,l0,c)
a=m.M
nm=m.ExcPending
if nm!=0{goto a
}
li=base.I64_extend_i32_s(nl)
*_i64(a,uint32(c)+24)=li
if fQ==0{goto aq
}
h=0
lj= *_i64(a,uint32(c)+8)
lk= *_i64(a,uint32(c))
i=c+72
fR=h
fS=17
ar:nn=int32(*_u16(a,uint32(i+2)))
fT=fR+base.B2i32(nn!=0)
if h<fT{goto as
}
v=0
no=int32(*_u16(a,uint32(i+4)))
fU=fT+base.B2i32(no!=v)
if h<fU{w=v
goto c
}
np=int32(*_u16(a,uint32(i+6)))
fV=fU+base.B2i32(np!=0)
if h<fV{w=v
goto c
}
nq=int32(*_u16(a,uint32(i+8)))
fW=fV+base.B2i32(nq!=0)
if h<fW{w=v
goto c
}
nr=int32(*_u16(a,uint32(i+10)))
fX=fW+base.B2i32(nr!=0)
if h<fX{w=v
goto c
}
ns=int32(*_u16(a,uint32(i+12)))
fY=fX+base.B2i32(ns!=0)
if h<fY{w=v
goto c
}
nt=int32(*_u16(a,uint32(i+14)))
fZ=fY+base.B2i32(nt!=0)
if h<fZ{w=v
goto c
}
nu=int32(*_u16(a,uint32(i+16)))
f0=fZ+base.B2i32(nu!=0)
if h<f0{w=v
goto c
}
nv=int32(*_u16(a,uint32(i+18)))
f1=f0+base.B2i32(nv!=0)
if h<f1{w=v
goto c
}
nw=int32(*_u16(a,uint32(i+20)))
f2=f1+base.B2i32(nw!=0)
if h<f2{w=v
goto c
}
nx=int32(*_u16(a,uint32(i+22)))
f3=f2+base.B2i32(nx!=0)
if h<f3{w=v
goto c
}
ny=int32(*_u16(a,uint32(i+24)))
f4=f3+base.B2i32(ny!=0)
if h<f4{w=v
goto c
}
nz=int32(*_u16(a,uint32(i+26)))
f5=f4+base.B2i32(nz!=0)
if h<f5{w=v
goto c
}
nA=int32(*_u16(a,uint32(i+28)))
f6=f5+base.B2i32(nA!=0)
if h<f6{w=v
goto c
}
nB=int32(*_u16(a,uint32(i+30)))
f7=f6+base.B2i32(nB!=0)
if h<f7{w=v
goto c
}
cT=1
f8=fS-cT
if uint32(cT)<uint32(f8){i=i+32
fR=f7
fS=f8
goto ar
}
w=cT
c:f9=w
at:if f9==0{cU=h
eE=lj
eF=lk
goto r
}
ll=1
lm=lj<<(uint(ll)%64)
*_i64(a,uint32(c)+8)=lm
ln=lk<<(uint(ll)%64)
*_i64(a,uint32(c))=ln
cU=1
eE=lm
eF=ln
r:wr= *_i64(a,uint32(c)+16)
lo=(wr+li)*k9+(eE+eF)<<8
*_i64(a,uint32(c)+32)=lo
ws= *_i64(a,uint32(bZ)+32)
if lo<ws{goto au
}
ga=c
b0=bZ
av:gb=bY+1
if gb!=4{c=ga
bY=gb
cR=cR+2
fQ=cU
bZ=b0
goto an
}
if l1!=b0{goto aw
}
ax:wu=int64(*_i32(a,uint32(bV)+708))
wv= *_i64(a,uint32(l1)+16)
ww= *_i64(a,uint32(l1)+24)
wx= *_i64(a,uint32(l1)+8)
wy= *_i64(a,uint32(l1))
*_i64(a,uint32(l1)+32)=wu*(wv+ww)+(wx+wy)<<8
nC= *_i32(a,uint32(l1)+840)
gc= *_i32(a,uint32(l0)+36)
b1=nC&255*16843009
*_i32(a,uint32(gc))=b1
nD= *_i32(a,uint32(l0)+24)
nE= *_i32(a,uint32(nD)+48)
gd=gc+nE
*_i32(a,uint32(gd))=b1
nF= *_i32(a,uint32(l0)+24)
nG= *_i32(a,uint32(nF)+48)
ge=gd+nG
*_i32(a,uint32(ge))=b1
nH= *_i32(a,uint32(l0)+24)
nI= *_i32(a,uint32(nH)+48)
*_i32(a,uint32(ge+nI))=b1
gf= *_i32(a,uint32(l0)+28)
nJ=int32(*_u8(a,uint32(gf)))
nK=nJ&252|1
*_u8(a,uint32(gf))=uint8(nK)
nL= *_i32(a,uint32(l1)+864)
if nL&16842751!=16777216{goto l
}
wz= *_i64(a,uint32(l1))
wA=int64(*_i32(a,uint32(bV)+692))
if wz<=wA{goto l
}
gg=int32(*_u16(a,uint32(l1)+48))
cV=15
gh=base.I32_extend16_s(gg)>>(uint(cV)%32)
cW=65535
gi=(gg^gh-gh)&cW
gj=int32(*_u16(a,uint32(l1)+44))
gk=base.I32_extend16_s(gj)>>(uint(cV)%32)
gl=(gj^gk-gk)&cW
gm=int32(*_u16(a,uint32(l1)+42))
gn=base.I32_extend16_s(gm)>>(uint(cV)%32)
gp=(gm^gn-gn)&cW
if uint32(gp)<uint32(gl){goto ay
}
cX=gp
az:if uint32(cX)<uint32(gi){goto aA
}
cY=cX
aB:nM= *_i32(a,uint32(bV)+688)
if cY<=nM{goto l
}
*_i32(a,uint32(bV)+688)=cY
l:a8= *_i32(a,uint32(l0)+16)
gq= *_i32(a,uint32(l0)+8)
gr= *_i32(a,uint32(l0)+28)
b2= *_i32(a,uint32(l0)+24)
if 2<=bT{goto aC
}
h3=a8
h4=b2
h5=gq
h6=gr
aD:qn=int32(*_u8(a,uint32(h6)))
lE=int64(*_i32(a,uint32(int32(uint32(qn)>>5)&3*744+h4)+1112))
qo= *_i32(a,uint32(l0)+12)
dv=h3+16
qp=Fn30051(m,l0,b- -64,dv,0)
a=m.M
qq=m.ExcPending
if qq!=0{goto a
}
*_i32(a,uint32(b)+928)=qp
h7=h5+16
qr= *(*int32)(unsafe.Add(a,_consts[116]))
qs=m.T0[qr].(func(*base.Module,int32,int32)int32)(m,h7,dv)
a=m.M
qt=m.ExcPending
if qt!=0{goto a
}
wZ=int64(*(*uint16)(unsafe.Add(a,_consts[117])))
*_i64(a,uint32(b)+80)=wZ
*_i64(a,uint32(b)+72)=0
*_i64(a,uint32(b)+64)=base.I64_extend_i32_s(qs)
qu=Fn30045(m,l0,b- -64)
a=m.M
qv=m.ExcPending
if qv!=0{goto a
}
*_i32(a,uint32(l1)+860)=0
eW=base.I64_extend_i32_s(qu)
*_i64(a,uint32(b)+88)=eW
lF= *_i64(a,uint32(b)+80)
lG= *_i64(a,uint32(b)+72)
lH= *_i64(a,uint32(b)+64)
lI=lE*(lF+eW)+(lG+lH)<<8
*_i64(a,uint32(b)+96)=lI
qw= *_i32(a,uint32(b)+928)
h8=l1+584
dw=b+648
base.MemoryCopy(m,h8,dw,int32(256))
cd=l1+868
ce=b+932
qx= *_i32(a,uint32(l0)+304)
if qx!=0{goto aE
}
aF:dx=qo+16
bm=1
dy=25639572
bn=dx
dz=dv
eX=lI
h9=0
ia=qw
lJ=lG
lK=lH
lL=lF
lM=eW
aG:qA=Fn30051(m,l0,b- -64,bn,bm)
a=m.M
qB=m.ExcPending
if qB!=0{goto a
}
*_i32(a,uint32(b)+928)=qA
w0=int64(*_u16(a,uint32(dy)))
qC= *(*int32)(unsafe.Add(a,_consts[116]))
qD=m.T0[qC].(func(*base.Module,int32,int32)int32)(m,h7,bn)
a=m.M
qE=m.ExcPending
if qE!=0{goto a
}
*_i64(a,uint32(b)+80)=w0
*_i64(a,uint32(b)+72)=0
*_i64(a,uint32(b)+64)=base.I64_extend_i32_s(qD)
qF=Fn30045(m,l0,b- -64)
a=m.M
qG=m.ExcPending
if qG!=0{goto a
}
eY=base.I64_extend_i32_s(qF)
*_i64(a,uint32(b)+88)=eY
lN= *_i64(a,uint32(b)+72)
lO= *_i64(a,uint32(b)+64)
A=2
n=dw
ib=0
ic=9
aH:qH=int32(*_u16(a,uint32(n+2)))
id=ib+base.B2i32(qH!=0)
if A<id{goto aI
}
B=0
qI=int32(*_u16(a,uint32(n+4)))
ie=id+base.B2i32(qI!=B)
if A<ie{C=B
goto d
}
qJ=int32(*_u16(a,uint32(n+6)))
ig=ie+base.B2i32(qJ!=0)
if A<ig{C=B
goto d
}
qK=int32(*_u16(a,uint32(n+8)))
ih=ig+base.B2i32(qK!=0)
if A<ih{C=B
goto d
}
qL=int32(*_u16(a,uint32(n+10)))
ii=ih+base.B2i32(qL!=0)
if A<ii{C=B
goto d
}
qM=int32(*_u16(a,uint32(n+12)))
ij=ii+base.B2i32(qM!=0)
if A<ij{C=B
goto d
}
qN=int32(*_u16(a,uint32(n+14)))
ik=ij+base.B2i32(qN!=0)
if A<ik{C=B
goto d
}
qO=int32(*_u16(a,uint32(n+16)))
il=ik+base.B2i32(qO!=0)
if A<il{C=B
goto d
}
qP=int32(*_u16(a,uint32(n+18)))
im=il+base.B2i32(qP!=0)
if A<im{C=B
goto d
}
qQ=int32(*_u16(a,uint32(n+20)))
in=im+base.B2i32(qQ!=0)
if A<in{C=B
goto d
}
qR=int32(*_u16(a,uint32(n+22)))
io=in+base.B2i32(qR!=0)
if A<io{C=B
goto d
}
qS=int32(*_u16(a,uint32(n+24)))
ip=io+base.B2i32(qS!=0)
if A<ip{C=B
goto d
}
qT=int32(*_u16(a,uint32(n+26)))
iq=ip+base.B2i32(qT!=0)
if A<iq{C=B
goto d
}
qU=int32(*_u16(a,uint32(n+28)))
ir=iq+base.B2i32(qU!=0)
if A<ir{C=B
goto d
}
qV=int32(*_u16(a,uint32(n+30)))
is=ir+base.B2i32(qV!=0)
if A<is{C=B
goto d
}
dA=1
it=ic-dA
if uint32(dA)<uint32(it){n=n+32
ib=is
ic=it
goto aH
}
C=dA
d:iu=C
aJ:if iu!=0{goto aK
}
eZ=eY
aL:lP= *_i64(a,uint32(b)+80)
lQ=(lN+lO)<<8+(eZ+lP)*lE
if eX<=lQ{goto aM
}
*_i32(a,uint32(l1)+860)=bm
qW= *_i32(a,uint32(b)+928)
base.MemoryCopy(m,h8,dw,int32(256))
qX= *_i32(a,uint32(l0)+304)
if qX!=0{goto aN
}
aO:iv=dz
cf=bn
e0=lQ
dB=bm
dC=qW
e1=lN
e2=lO
e3=lP
e4=eZ
aP:iw=bm+1
if iw!=4{bm=iw
dy=dy+2
bn=iv
dz=cf
eX=e0
h9=dB
ia=dC
lJ=e1
lK=e2
lL=e3
lM=e4
goto aG
}
ix= *_i32(a,uint32(l0)+28)
q0=int32(*_u8(a,uint32(ix)))
q1=q0&243|dB<<2&12
*_u8(a,uint32(ix))=uint8(q1)
w1= *_i64(a,uint32(l1))
*_i64(a,uint32(l1))=w1+e2
w2= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l1)+8)=w2+e1
w3= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l1)+24)=w3+e4
w4= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l1)+16)=w4+e3
q2= *_i32(a,uint32(l1)+864)
*_i32(a,uint32(l1)+864)=q2|dC
w5= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(l1)+32)=w5+e0
if cf!=dx{goto aQ
}
aR:iy= *_i32(a,uint32(l0)+304)
if iy!=0{goto aS
}
aT:if l2!=2{goto aU
}
iF=1
*_i32(a,uint32(l0)+284)=iF
rd= *_i32(a,uint32(l0)+28)
re=int32(*_u8(a,uint32(rd)))
if re&3==iF{goto aV
}
iG= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+88)=0
*_i32(a,uint32(l0)+84)=l0+61
o= *_i32(a,uint32(l0)+308)
rk=int32(*_u8(a,uint32(o)+15))
*_u8(a,uint32(l0)+44)=uint8(rk)
rl=int32(*_u8(a,uint32(o)+14))
*_u8(a,uint32(l0)+45)=uint8(rl)
rm=int32(*_u8(a,uint32(o)+13))
*_u8(a,uint32(l0)+46)=uint8(rm)
rn=int32(*_u8(a,uint32(o)+12))
*_u8(a,uint32(l0)+47)=uint8(rn)
ro=int32(*_u8(a,uint32(o)+11))
*_u8(a,uint32(l0)+48)=uint8(ro)
rp=int32(*_u8(a,uint32(o)+10))
*_u8(a,uint32(l0)+49)=uint8(rp)
rq=int32(*_u8(a,uint32(o)+9))
*_u8(a,uint32(l0)+50)=uint8(rq)
rr=int32(*_u8(a,uint32(o)+8))
*_u8(a,uint32(l0)+51)=uint8(rr)
rs=int32(*_u8(a,uint32(o)+7))
*_u8(a,uint32(l0)+52)=uint8(rs)
rt=int32(*_u8(a,uint32(o)+6))
*_u8(a,uint32(l0)+53)=uint8(rt)
ru=int32(*_u8(a,uint32(o)+5))
*_u8(a,uint32(l0)+54)=uint8(ru)
rv=int32(*_u8(a,uint32(o)+4))
*_u8(a,uint32(l0)+55)=uint8(rv)
rw=int32(*_u8(a,uint32(o)+3))
*_u8(a,uint32(l0)+56)=uint8(rw)
rx=int32(*_u8(a,uint32(o)+2))
*_u8(a,uint32(l0)+57)=uint8(rx)
ry=int32(*_u8(a,uint32(o)+1))
*_u8(a,uint32(l0)+58)=uint8(ry)
rz=int32(*_u8(a,uint32(o)))
*_u8(a,uint32(l0)+59)=uint8(rz)
iH=1
rA=int32(*_u8(a,uint32(o-iH)))
*_u8(a,uint32(l0)+60)=uint8(rA)
e= *_i32(a,uint32(l0)+320)
rB=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(l0)+61)=uint8(rB)
rC=int32(*_u8(a,uint32(e)+1))
*_u8(a,uint32(l0)+62)=uint8(rC)
rD=int32(*_u8(a,uint32(e)+2))
*_u8(a,uint32(l0)+63)=uint8(rD)
rE=int32(*_u8(a,uint32(e)+3))
*_u8(a,uint32(l0)+64)=uint8(rE)
rF=int32(*_u8(a,uint32(e)+4))
*_u8(a,uint32(l0)+65)=uint8(rF)
rG=int32(*_u8(a,uint32(e)+5))
*_u8(a,uint32(l0)+66)=uint8(rG)
rH=int32(*_u8(a,uint32(e)+6))
*_u8(a,uint32(l0)+67)=uint8(rH)
rI=int32(*_u8(a,uint32(e)+7))
*_u8(a,uint32(l0)+68)=uint8(rI)
rJ=int32(*_u8(a,uint32(e)+8))
*_u8(a,uint32(l0)+69)=uint8(rJ)
rK=int32(*_u8(a,uint32(e)+9))
*_u8(a,uint32(l0)+70)=uint8(rK)
rL=int32(*_u8(a,uint32(e)+10))
*_u8(a,uint32(l0)+71)=uint8(rL)
rM=int32(*_u8(a,uint32(e)+11))
*_u8(a,uint32(l0)+72)=uint8(rM)
rN=int32(*_u8(a,uint32(e)+12))
*_u8(a,uint32(l0)+73)=uint8(rN)
rO=int32(*_u8(a,uint32(e)+13))
*_u8(a,uint32(l0)+74)=uint8(rO)
rP=int32(*_u8(a,uint32(e)+14))
*_u8(a,uint32(l0)+75)=uint8(rP)
bo=int32(*_u8(a,uint32(e)+15))
*_u8(a,uint32(l0)+76)=uint8(bo)
rQ= *_i32(a,uint32(l0))
rR= *_i32(a,uint32(iG)+40)
if rR-iH<=rQ{goto aW
}
rS=int32(*_u8(a,uint32(e)+16))
*_u8(a,uint32(l0)+77)=uint8(rS)
rT=int32(*_u8(a,uint32(e)+17))
*_u8(a,uint32(l0)+78)=uint8(rT)
rU=int32(*_u8(a,uint32(e)+18))
*_u8(a,uint32(l0)+79)=uint8(rU)
rV=int32(*_u8(a,uint32(e)+19))
iI=rV
aX: *_u8(a,uint32(l0)+80)=uint8(iI)
iJ= *_i32(a,uint32(l0)+40)
aa= *_i32(a,uint32(iJ-4))
L= *_i32(a,uint32(iJ))
p=1
*_i32(a,uint32(l0)+124)=int32(uint32(L)>>24)&p
iK=23
*_i32(a,uint32(l0)+120)=int32(uint32(L)>>(uint(iK)%32))&p
*_i32(a,uint32(l0)+116)=int32(uint32(L)>>22)&p
iL=19
*_i32(a,uint32(l0)+112)=int32(uint32(L)>>(uint(iL)%32))&p
*_i32(a,uint32(l0)+108)=int32(uint32(L)>>18)&p
iM=15
*_i32(a,uint32(l0)+104)=int32(uint32(L)>>(uint(iM)%32))&p
*_i32(a,uint32(l0)+100)=int32(uint32(L)>>14)&p
*_i32(a,uint32(l0)+96)=int32(uint32(L)>>13)&p
*_i32(a,uint32(l0)+92)=int32(uint32(L)>>12)&p
*_i32(a,uint32(l0)+156)=int32(uint32(aa)>>(uint(iK)%32))&p
*_i32(a,uint32(l0)+152)=int32(uint32(aa)>>21)&p
*_i32(a,uint32(l0)+148)=int32(uint32(aa)>>(uint(iL)%32))&p
*_i32(a,uint32(l0)+144)=int32(uint32(aa)>>17)&p
*_i32(a,uint32(l0)+140)=int32(uint32(aa)>>(uint(iM)%32))&p
*_i32(a,uint32(l0)+136)=int32(uint32(aa)>>11)&p
*_i32(a,uint32(l0)+132)=int32(uint32(aa)>>7)&p
*_i32(a,uint32(l0)+128)=int32(uint32(aa)>>3)&p
iN=0
aY:rW= *_i32(a,uint32(l0)+36)
dE= *_i32(a,uint32(l0)+88)
rX= *_i32(a,uint32(iG)+48)
rY=int32(*_u8(a,uint32(rW+dE&3+rX*(dE>>2))))
rZ= *_i32(a,uint32(l0)+12)
r0= *_i32(a,uint32(l0)+8)
r1= *_i32(a,uint32(l0)+20)
r2= *_i32(a,uint32(l0)+84)
r3= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[r3].(func(*base.Module,int32,int32))(m,r1,r2)
a=m.M
r4=m.ExcPending
if r4!=0{goto a
}
ch= *_i32(a,uint32(l0)+24)
r5= *_i32(a,uint32(l0)+28)
r6=int32(*_u8(a,uint32(r5)))
dF= *_i32(a,uint32(l0)+88)
iO=1
iP=int32(*_u16(a,uint32(dE<<(uint(iO)%32))+uint32(_consts[119])))
r7= *_i32(a,uint32(l0)+20)
r8=int32(*_u16(a,uint32(rY<<(uint(iO)%32))+uint32(_consts[120])))
iQ=r7+r8
r9= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[r9].(func(*base.Module,int32,int32,int32))(m,r0+iP,iQ,b- -64)
a=m.M
sa=m.ExcPending
if sa!=0{goto a
}
iR=5
aW=l1+72+dF<<(uint(iR)%32)
dG=ch+int32(uint32(r6)>>(uint(iR)%32))&3*744
bp=dG+408
sb= *_i32(a,uint32(l0)+284)
if sb!=0{goto aZ
}
sF= *(*int32)(unsafe.Add(a,_consts[122]))
sG=m.T0[sF].(func(*base.Module,int32,int32,int32)int32)(m,b- -64,aW,bp)
a=m.M
sH=m.ExcPending
if sH!=0{goto a
}
jx=sG
a0:sI= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[sI].(func(*base.Module,int32,int32,int32,int32))(m,iQ,b- -64,iP+rZ,0)
a=m.M
sJ=m.ExcPending
if sJ!=0{goto a
}
jy= *_i32(a,uint32(l0)+88)
jz=int32(int64(jx<<(uint(jy)%32))|int64(iN))
sK= *_i32(a,uint32(l0)+12)
O= *_i32(a,uint32(l0)+84)
jA=1
sL=int32(*_u16(a,uint32(jy<<(uint(jA)%32))+uint32(_consts[119])))
aD=sK+sL
sM=int32(*_u8(a,uint32(aD)+96))
*_u8(a,uint32(O-4))=uint8(sM)
d4=3
sN=int32(*_u8(a,uint32(aD)+97))
*_u8(a,uint32(O-d4))=uint8(sN)
sO=int32(*_u8(a,uint32(aD)+98))
*_u8(a,uint32(O-2))=uint8(sO)
sP=int32(*_u8(a,uint32(aD)+99))
*_u8(a,uint32(O-jA))=uint8(sP)
sQ= *_i32(a,uint32(l0)+88)
if sQ&d4!=d4{goto a1
}
sU= *_i32(a,uint32(O+4))
*_i32(a,uint32(O))=sU
a2:jB= *_i32(a,uint32(l0)+88)
ck=jB+1
*_i32(a,uint32(l0)+88)=ck
sV=base.B2i32(ck!=16)
if ck!=16{goto a3
}
a4:if ck!=16{iN=jz
goto aY
}
jC=jz
a5:sX= *_i32(a,uint32(l0)+12)
sY= *_i32(a,uint32(l0)+28)
sZ=int32(*_u8(a,uint32(sY)))
s0=Fn30051(m,l0,l1,sX+16,int32(uint32(sZ)>>2)&3)
a=m.M
s1=m.ExcPending
if s1!=0{goto a
}
eB=s0|jC
goto ae
ah:mT= *(*int32)(unsafe.Add(a,_consts[124]))
mU=m.T0[mT].(func(*base.Module,int32,int32,int32)int32)(m,aR,cO,25642592)
a=m.M
mV=m.ExcPending
if mV!=0{goto a
}
la=base.I64_extend_i32_s((mU*bU+128)>>8)
goto ai
aj:wk= *_i64(a,uint32(b)+72)
wl= *_i64(a,uint32(b)+64)
cQ=a6
eC=wk
eD=wl
goto q
al:fP=0
goto am
ao:ni= *(*int32)(unsafe.Add(a,_consts[124]))
nj=m.T0[ni].(func(*base.Module,int32,int32,int32)int32)(m,aR,cS,25642592)
a=m.M
nk=m.ExcPending
if nk!=0{goto a
}
lh=base.I64_extend_i32_s((nj*bU+128)>>8)
goto ap
aq:wp= *_i64(a,uint32(c)+8)
wq= *_i64(a,uint32(c))
cU=0
eE=wp
eF=wq
goto r
as:f9=0
goto at
au:wt= *_i64(a,uint32(l0)+12)
*_i64(a,uint32(l0)+12)=base.I64_rotl(wt,int64(32))
ga=bZ
b0=c
goto av
aw:base.MemoryCopy(m,l1,b0,int32(880))
goto ax
ay:cX=gl
goto az
aA:cY=gi
goto aB
aC:nN= *_i32(a,uint32(b2)+uint32(_consts[125]))
if nN==0{du=a8
goto s
}
nO=int32(*_u8(a,uint32(gr)))
cZ=b2+int32(uint32(nO)>>5)&3*744
gs= *_i32(a,uint32(cZ)+1124)
lp=int64(*_i32(a,uint32(cZ)+1108))
eG=0
*_i64(a,uint32(b)+64)=eG
gt=0
*_i32(a,uint32(b)+928)=gt
*_i64(a,uint32(b)+72)=eG
*_i64(a,uint32(b)+88)=eG
lq=211
*_i64(a,uint32(b)+80)=lq
gu=cZ+408
wB=int64(*_i32(a,uint32(gu)+708))
*_i64(a,uint32(b)+96)=wB*lq
aq=l1+844
*_i32(a,uint32(l0)+88)=gt
*_i32(a,uint32(l0)+84)=l0+61
j= *_i32(a,uint32(l0)+308)
nP=int32(*_u8(a,uint32(j)+15))
*_u8(a,uint32(l0)+44)=uint8(nP)
nQ=int32(*_u8(a,uint32(j)+14))
*_u8(a,uint32(l0)+45)=uint8(nQ)
nR=int32(*_u8(a,uint32(j)+13))
*_u8(a,uint32(l0)+46)=uint8(nR)
nS=int32(*_u8(a,uint32(j)+12))
*_u8(a,uint32(l0)+47)=uint8(nS)
nT=int32(*_u8(a,uint32(j)+11))
*_u8(a,uint32(l0)+48)=uint8(nT)
nU=int32(*_u8(a,uint32(j)+10))
*_u8(a,uint32(l0)+49)=uint8(nU)
nV=int32(*_u8(a,uint32(j)+9))
*_u8(a,uint32(l0)+50)=uint8(nV)
nW=int32(*_u8(a,uint32(j)+8))
*_u8(a,uint32(l0)+51)=uint8(nW)
nX=int32(*_u8(a,uint32(j)+7))
*_u8(a,uint32(l0)+52)=uint8(nX)
nY=int32(*_u8(a,uint32(j)+6))
*_u8(a,uint32(l0)+53)=uint8(nY)
nZ=int32(*_u8(a,uint32(j)+5))
*_u8(a,uint32(l0)+54)=uint8(nZ)
n0=int32(*_u8(a,uint32(j)+4))
*_u8(a,uint32(l0)+55)=uint8(n0)
n1=int32(*_u8(a,uint32(j)+3))
*_u8(a,uint32(l0)+56)=uint8(n1)
n2=int32(*_u8(a,uint32(j)+2))
*_u8(a,uint32(l0)+57)=uint8(n2)
n3=int32(*_u8(a,uint32(j)+1))
*_u8(a,uint32(l0)+58)=uint8(n3)
n4=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(l0)+59)=uint8(n4)
gv=1
n5=int32(*_u8(a,uint32(j-gv)))
*_u8(a,uint32(l0)+60)=uint8(n5)
n6= *_i32(a,uint32(l0)+24)
d= *_i32(a,uint32(l0)+320)
n7=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(l0)+61)=uint8(n7)
n8=int32(*_u8(a,uint32(d)+1))
*_u8(a,uint32(l0)+62)=uint8(n8)
n9=int32(*_u8(a,uint32(d)+2))
*_u8(a,uint32(l0)+63)=uint8(n9)
oa=int32(*_u8(a,uint32(d)+3))
*_u8(a,uint32(l0)+64)=uint8(oa)
ob=int32(*_u8(a,uint32(d)+4))
*_u8(a,uint32(l0)+65)=uint8(ob)
oc=int32(*_u8(a,uint32(d)+5))
*_u8(a,uint32(l0)+66)=uint8(oc)
od=int32(*_u8(a,uint32(d)+6))
*_u8(a,uint32(l0)+67)=uint8(od)
oe=int32(*_u8(a,uint32(d)+7))
*_u8(a,uint32(l0)+68)=uint8(oe)
of=int32(*_u8(a,uint32(d)+8))
*_u8(a,uint32(l0)+69)=uint8(of)
og=int32(*_u8(a,uint32(d)+9))
*_u8(a,uint32(l0)+70)=uint8(og)
oh=int32(*_u8(a,uint32(d)+10))
*_u8(a,uint32(l0)+71)=uint8(oh)
oi=int32(*_u8(a,uint32(d)+11))
*_u8(a,uint32(l0)+72)=uint8(oi)
oj=int32(*_u8(a,uint32(d)+12))
*_u8(a,uint32(l0)+73)=uint8(oj)
ok=int32(*_u8(a,uint32(d)+13))
*_u8(a,uint32(l0)+74)=uint8(ok)
ol=int32(*_u8(a,uint32(d)+14))
*_u8(a,uint32(l0)+75)=uint8(ol)
a9=int32(*_u8(a,uint32(d)+15))
*_u8(a,uint32(l0)+76)=uint8(a9)
om= *_i32(a,uint32(l0))
on= *_i32(a,uint32(n6)+40)
if on-gv<=om{goto a6
}
oo=int32(*_u8(a,uint32(d)+16))
*_u8(a,uint32(l0)+77)=uint8(oo)
op=int32(*_u8(a,uint32(d)+17))
*_u8(a,uint32(l0)+78)=uint8(op)
oq=int32(*_u8(a,uint32(d)+18))
*_u8(a,uint32(l0)+79)=uint8(oq)
or=int32(*_u8(a,uint32(d)+19))
gw=or
a7: *_u8(a,uint32(l0)+80)=uint8(gw)
gx= *_i32(a,uint32(l0)+40)
V= *_i32(a,uint32(gx-4))
H= *_i32(a,uint32(gx))
k=1
*_i32(a,uint32(l0)+124)=int32(uint32(H)>>24)&k
gy=23
*_i32(a,uint32(l0)+120)=int32(uint32(H)>>(uint(gy)%32))&k
*_i32(a,uint32(l0)+116)=int32(uint32(H)>>22)&k
gz=19
*_i32(a,uint32(l0)+112)=int32(uint32(H)>>(uint(gz)%32))&k
*_i32(a,uint32(l0)+108)=int32(uint32(H)>>18)&k
gA=15
*_i32(a,uint32(l0)+104)=int32(uint32(H)>>(uint(gA)%32))&k
*_i32(a,uint32(l0)+100)=int32(uint32(H)>>14)&k
*_i32(a,uint32(l0)+96)=int32(uint32(H)>>13)&k
*_i32(a,uint32(l0)+92)=int32(uint32(H)>>12)&k
*_i32(a,uint32(l0)+156)=int32(uint32(V)>>(uint(gy)%32))&k
*_i32(a,uint32(l0)+152)=int32(uint32(V)>>21)&k
*_i32(a,uint32(l0)+148)=int32(uint32(V)>>(uint(gz)%32))&k
*_i32(a,uint32(l0)+144)=int32(uint32(V)>>17)&k
*_i32(a,uint32(l0)+140)=int32(uint32(V)>>(uint(gA)%32))&k
*_i32(a,uint32(l0)+136)=int32(uint32(V)>>11)&k
*_i32(a,uint32(l0)+132)=int32(uint32(V)>>7)&k
*_i32(a,uint32(l0)+128)=int32(uint32(V)>>3)&k
gB=l0+128
gC=l0+92
gD=b+136
gE=a6
a8:ba= *_i32(a,uint32(l0)+88)
gF=ba>>2
os= *_i32(a,uint32(l0)+24)
gG= *_i32(a,uint32(os)+48)
gH=int32(*_u16(a,uint32(ba<<1)+uint32(_consts[119])))
gI=ba&3
if gI==0{goto a9
}
gJ=ba+aq
ba:ou=int32(*_u8(a,uint32(gJ-1)))
c0=gH+gq
if gF==0{goto bb
}
gK=ba+aq-4
bc:ow=int32(*_u8(a,uint32(gK)))
gL= *_i32(a,uint32(l0)+20)
ox= *_i32(a,uint32(l0)+84)
oy= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[oy].(func(*base.Module,int32,int32))(m,gL,ox)
a=m.M
oz=m.ExcPending
if oz!=0{goto a
}
cy=0
gM=0
b3=gM
b4=0
ar=gL+1672
b5=gH+a8
bK=36028797018963967
aS= -1
eH=cy
eI=cy
eJ=cy
c1=gM
eK=cy
bd:b6= *_i32(a,uint32(l0)+24)
oA= *_i32(a,uint32(l0)+28)
oB=int32(*_u8(a,uint32(oA)))
oC= *_i32(a,uint32(l0)+20)
oD=int32(*_u16(a,uint32(b3)+uint32(_consts[120])))
gN=oC+oD
oE= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[oE].(func(*base.Module,int32,int32,int32))(m,c0,gN,b+32)
a=m.M
oF=m.ExcPending
if oF!=0{goto a
}
c2=b6+int32(uint32(oB)>>5)&3*744
bb=c2+408
oG= *_i32(a,uint32(l0)+284)
if oG!=0{goto be
}
pa= *(*int32)(unsafe.Add(a,_consts[122]))
pb=m.T0[pa].(func(*base.Module,int32,int32,int32)int32)(m,b+32,b,bb)
a=m.M
pc=m.ExcPending
if pc!=0{goto a
}
hu=pb
bf:pd= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[pd].(func(*base.Module,int32,int32,int32,int32))(m,gN,b+32,ar,0)
a=m.M
pe=m.ExcPending
if pe!=0{goto a
}
pf= *_i32(a,uint32(l0)+88)
pg= *(*int32)(unsafe.Add(a,_consts[126]))
ph=m.T0[pg].(func(*base.Module,int32,int32)int32)(m,c0,ar)
a=m.M
pi=m.ExcPending
if pi!=0{goto a
}
if gs!=0{goto bg
}
eS=0
bh:lz=base.I64_extend_i32_s(ph)
eT=int64(*_u16(a,uint32(b3+(ow*200+25639600+ou*20))))
if b4!=0{goto bi
}
bj:eU=0
bk:lA=(lz+eS)<<8
pB=base.B2i32(aS<0)
if aS<0{goto t
}
if(eT+eU)*lp+lA<bK{goto t
}
ds=ar
bk=b5
eV=bK
ca=aS
a5=eH
bM=eI
bN=eJ
bl=c1
bO=eK
u:hQ=b4+1
if hQ!=10{b3=b3+2
b4=hQ
ar=ds
b5=bk
bK=eV
aS=ca
eH=a5
eI=bM
eJ=bN
c1=bl
eK=bO
goto bd
}
wN= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+64)=wN+bM
wO= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+72)=wO+bN
wP= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+88)=wP+bO
wQ= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+80)=wQ+a5
pL= *_i32(a,uint32(b)+928)
*_i32(a,uint32(b)+928)=pL|bl
wR= *_i64(a,uint32(b)+96)
wS=int64(*_i32(a,uint32(gu)+708))
lD=wR+(wS*(a5+bO)+(bM+bN)<<8)
*_i64(a,uint32(b)+96)=lD
wT= *_i64(a,uint32(l1)+32)
if wT<=lD{goto v
}
hR=gE+base.I32_wrap_i64(a5)
pM= *_i32(a,uint32(b2)+uint32(_consts[125]))
if pM<hR{goto v
}
hS= *_i32(a,uint32(l0)+88)
pN=int32(*_u16(a,uint32(hS<<1)+uint32(_consts[119])))
hT=a8+pN
if hT!=bk{goto bl
}
dt=hS
bm:hU=base.B2i32(bl!=0)
*_i32(a,uint32(gB+dt&-4))=hU
*_u8(a,uint32(dt+aq))=uint8(ca)
pR= *_i32(a,uint32(l0)+88)
cb=3
hV=2
*_i32(a,uint32(gC+pR&cb<<(uint(hV)%32)))=hU
K= *_i32(a,uint32(l0)+84)
pS= *_i32(a,uint32(l0)+88)
hW=1
pT=int32(*_u16(a,uint32(pS<<(uint(hW)%32))+uint32(_consts[119])))
ax=a8+pT
pU=int32(*_u8(a,uint32(ax)+96))
*_u8(a,uint32(K-4))=uint8(pU)
pV=int32(*_u8(a,uint32(ax)+97))
*_u8(a,uint32(K-cb))=uint8(pV)
pW=int32(*_u8(a,uint32(ax)+98))
*_u8(a,uint32(K-hV))=uint8(pW)
pX=int32(*_u8(a,uint32(ax)+99))
*_u8(a,uint32(K-hW))=uint8(pX)
pY= *_i32(a,uint32(l0)+88)
if pY&cb!=cb{goto bn
}
p2= *_i32(a,uint32(K+4))
*_i32(a,uint32(K))=p2
bo:hX= *_i32(a,uint32(l0)+88)
cc=hX+1
*_i32(a,uint32(l0)+88)=cc
p3=base.B2i32(cc!=16)
if cc!=16{goto bp
}
bq:if cc!=16{gE=hR
goto a8
}
wU= *_i64(a,uint32(b)+64)
*_i64(a,uint32(l1))=wU
wV= *_i64(a,uint32(b)+72)
*_i64(a,uint32(l1)+8)=wV
wW= *_i64(a,uint32(b)+88)
*_i64(a,uint32(l1)+24)=wW
wX= *_i64(a,uint32(b)+80)
*_i64(a,uint32(l1)+16)=wX
p5= *_i32(a,uint32(b)+928)
*_i32(a,uint32(l1)+864)=p5
wY= *_i64(a,uint32(b)+96)
*_i64(a,uint32(l1)+32)=wY
hY= *_i32(a,uint32(l0)+36)
p6= *_i32(a,uint32(aq))
*_i32(a,uint32(hY))=p6
p7= *_i32(a,uint32(l0)+24)
p8= *_i32(a,uint32(p7)+48)
hZ=hY+p8
p9= *_i32(a,uint32(aq)+4)
*_i32(a,uint32(hZ))=p9
qa= *_i32(a,uint32(l0)+24)
qb= *_i32(a,uint32(qa)+48)
h0=hZ+qb
qc= *_i32(a,uint32(aq)+8)
*_i32(a,uint32(h0))=qc
qd= *_i32(a,uint32(l0)+24)
qe= *_i32(a,uint32(qd)+48)
qf= *_i32(a,uint32(aq)+12)
*_i32(a,uint32(h0+qe))=qf
h1= *_i32(a,uint32(l0)+28)
qg=int32(*_u8(a,uint32(h1)))
qh=qg&252
*_u8(a,uint32(h1))=uint8(qh)
qi= *_i32(a,uint32(l0)+16)
h2= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+16)=h2
*_i32(a,uint32(l0)+12)=qi
base.MemoryCopy(m,l1+72,gD,int32(512))
du=h2
s:qk= *_i32(a,uint32(l0)+8)
ql= *_i32(a,uint32(l0)+24)
qm= *_i32(a,uint32(l0)+28)
h3=du
h4=ql
h5=qk
h6=qm
goto aD
a6: *_u8(a,uint32(l0)+79)=uint8(a9)
*_u8(a,uint32(l0)+78)=uint8(a9)
*_u8(a,uint32(l0)+77)=uint8(a9)
gw=a9
goto a7
v:qj= *_i32(a,uint32(l0)+16)
du=qj
goto s
a9:ot= *_i32(a,uint32(l0)+36)
gJ=ot+gF*gG
goto ba
bb:ov= *_i32(a,uint32(l0)+36)
gK=ov+(gI-gG)
goto bc
be:as=b+32
gO= *_i32(a,uint32(l0)+88)
oH= *_i32(a,uint32(gB+gO&-4))
oI= *_i32(a,uint32(gC+gO&3<<2))
c3=oH+oI
oJ= *_i32(a,uint32(bb)+724)
oK=m.G0
D=oK-192
m.G0=D
gP=b6+4212
bc=0
oL=int32(*(*uint8)(unsafe.Add(a,_consts[127])))
gQ=int32(*_u8(a,uint32(gP+oL*33+c3*11)))
gR=int32(*_u16(a,uint32(bb)+2))
bd=15
br:oM=int32(*_u8(a,uint32(bd)+uint32(_consts[128])))
gS=int32(*_i16(a,uint32(as+oM<<1)))
if uint32(int32(uint32(gR*gR)>>2))<uint32(gS*gS){c4=bd
goto bs
}
if uint32(bc)<uint32(bd){bd=bd-1
goto br
}
c4= -1
bs:c5= *_i32(a,uint32(b6+22332+c3<<2))
ak=base.I64_extend_i32_s(oJ)
if c3!=0{goto bt
}
*_i32(a,uint32(D)+8)=c5
wC=int64(*_u16(a,uint32((gQ^255)<<1)+uint32(_consts[129])))
cz=wC*ak
bu: *_i64(a,uint32(D))=cz
wD=int64(*_u16(a,uint32(gQ<<1)+uint32(_consts[129])))
*_i32(a,uint32(D)+24)=c5
*_i64(a,uint32(D)+16)=cz
gT=c4+base.B2i32(c4<15)
if gT<bc{goto bv
}
c6= -1
c7=bc
c8=D
c9=D- -64|0
da=c6
db=D+32
dc=b6+22344
eL=cz
eM=ak*wD
dd=c6
de=c6
W=c7
I=c8
X=c9
be=da
Y=db
b7=dc
lr=eL
aL=eM
bf=dd
bg=de
bw:gV=2
oN=int32(*_u8(a,uint32(W)+uint32(_consts[128])))
aT=oN<<1
df=int32(*_i16(a,uint32(as+aT)))
gW=df>>31
oO=int32(*_u16(a,uint32(aT+(c2+600))))
gX=df^gW-gW+oO
oP=int32(*_u16(a,uint32(aT+(c2+440))))
gY=gX*oP
Z=int32(uint32(gY)>>17)
if uint32(gV)<=uint32(Z){goto bx
}
dg=Z
by:oQ= *_i32(a,uint32(b7+dg<<2))
*_i32(a,uint32(Y)+8)=oQ
gZ=2047
dh=int32(uint32(gY+65536)>>17)
if uint32(gZ)<=uint32(dh){goto bz
}
g0=dh
bA:g1=gX<<1
oR=int32(*_u8(a,uint32(W)+uint32(_consts[130])))
g2=gP+oR*33
g3=int32(uint32(df&32768)>>15)
g4=int32(*_u16(a,uint32(aT+bb)))
g5=2047
if uint32(g5)<=uint32(Z){goto bB
}
aU=Z
bC:if uint32(dh)<uint32(aU){goto bD
}
*_u16(a,uint32(X+2))=uint16(aU)
g6=1
*_u8(a,uint32(X+g6))=uint8(g3)
wE= *_i64(a,uint32(I)+16)
g7=int32(*_u16(a,uint32(aU<<(uint(g6)%32))+uint32(_consts[131])))
g8=67
if uint32(g8)<=uint32(Z){goto bE
}
g9=Z
bF:ha=g9<<1
oS= *_i32(a,uint32(I)+24)
oT=int32(*_u16(a,uint32(ha+oS)))
eN=wE+base.I64_extend_i32_u(g7+oT)*ak
oU= *_i32(a,uint32(I)+8)
oV=int32(*_u16(a,uint32(oU+ha)))
eO=base.I64_extend_i32_u(oV+g7)*ak+lr
hb=base.B2i32(eN<eO)
*_u8(a,uint32(X))=uint8(hb)
oW=int32(*_u16(a,uint32(aT)+uint32(_consts[132])))
hc=aU*g4
if eN<eO{goto bG
}
lt=eO
bH:aM=base.I64_extend_i32_s(oW*((hc-g1)*hc))<<8+lt
*_i64(a,uint32(Y))=aM
if Z==0{at=be
bL=aM
S=aL
au=bf
av=bg
goto h
}
if aL<=aM{at=be
bL=aM
S=aL
au=bf
av=bg
goto h
}
if uint32(W)<=14{goto bI
}
lu=0
bJ:lv=lu+aM
if aL<=lv{at=be
bL=aM
S=aL
au=bf
av=bg
goto h
}
at=W
bL=aM
S=lv
au=0
av=hb
h:hd=2
aw=aU+1
if uint32(hd)<=uint32(aw){goto bK
}
di=aw
bL:oY= *_i32(a,uint32(b7+di<<2))
*_i32(a,uint32(Y)+24)=oY
if uint32(Z)<uint32(g0){goto bM
}
*_i64(a,uint32(Y)+16)=36028797018963967
bh=at
cA=S
bi=au
bj=av
m:hk=W+1
if gT+1!=hk{c7=hk
c8=Y
c9=X+8
da=bh
db=I
dc=b7+12
eL=bL
eM=cA
dd=bi
de=bj
W=c7
I=c8
X=c9
be=da
Y=db
b7=dc
lr=eL
aL=eM
bf=dd
bg=de
goto bw
}
aV=bh
dj=bi
hl=bj
bN:al=0
*_i64(a,uint32(as)+24)=al
*_i64(a,uint32(as)+16)=al
*_i64(a,uint32(as)+8)=al
*_i64(a,uint32(as))=al
*_i64(a,uint32(b)+24)=al
*_i64(a,uint32(b)+16)=al
*_i64(a,uint32(b)+8)=al
*_i64(a,uint32(b))=al
hm=0
if aV== -1{dp=hm
goto w
}
hn=D- -64+aV<<3
*_u8(a,uint32(hn+dj<<2))=uint8(hl)
if aV<bc{dp=hm
goto w
}
ho=0
dk=hn
dl=b+aV<<1
b8=aV
hp=dj
bO:hq=2
dm=dk+hp<<(uint(hq)%32)
dn=int32(*_i16(a,uint32(dm+hq)))
o5=int32(*_u8(a,uint32(dm+1)))
if o5!=0{goto bP
}
do=dn
bQ: *_u16(a,uint32(dl))=uint16(do)
o6=int32(*_u8(a,uint32(b8)+uint32(_consts[128])))
hr=1
hs=o6<<(uint(hr)%32)
o7=int32(*_u16(a,uint32(bb+hs)))
o8=o7*do
*_u16(a,uint32(as+hs))=uint16(o8)
ht=ho|dn
o9=int32(*_i8(a,uint32(dm)))
if bc<b8{ho=ht
dk=dk-8
dl=dl-2
b8=b8-hr
hp=o9
goto bO
}
dp=base.B2i32(ht!=0)
w:m.G0=D+192
hu=dp
goto bf
bt: *_i32(a,uint32(D)+8)=c5
cz=0
goto bu
bv:gU= -1
aV=gU
dj=gU
hl=255
goto bN
bx:dg=gV
goto by
bz:g0=gZ
goto bA
bB:aU=g5
goto bC
bD:ls=36028797018963967
*_i64(a,uint32(Y))=ls
at=be
bL=ls
S=aL
au=bf
av=bg
goto h
bE:g9=g8
goto bF
bG:lt=eN
goto bH
bI:oX=int32(*_u8(a,uint32(g2+dg*11)))
wF=int64(*_u16(a,uint32(oX<<1)+uint32(_consts[129])))
lu=wF*ak
goto bJ
bK:di=hd
goto bL
bM: *_u16(a,uint32(X+6))=uint16(aw)
*_u8(a,uint32(X+5))=uint8(g3)
wG= *_i64(a,uint32(I)+16)
he=int32(*_u16(a,uint32(aw<<1)+uint32(_consts[131])))
hf=67
if uint32(hf)<=uint32(aw){goto bR
}
hg=aw
bS:hh=hg<<1
oZ= *_i32(a,uint32(I)+24)
o0=int32(*_u16(a,uint32(hh+oZ)))
eP=wG+base.I64_extend_i32_u(he+o0)*ak
wH= *_i64(a,uint32(I))
o1= *_i32(a,uint32(I)+8)
o2=int32(*_u16(a,uint32(o1+hh)))
eQ=wH+base.I64_extend_i32_u(o2+he)*ak
hi=base.B2i32(eP<eQ)
*_u8(a,uint32(X+4))=uint8(hi)
o3=int32(*_u16(a,uint32(aT)+uint32(_consts[132])))
hj=aw*g4
if eP<eQ{goto bT
}
lw=eQ
bU:eR=base.I64_extend_i32_s(o3*((hj-g1)*hj))<<8+lw
*_i64(a,uint32(Y)+16)=eR
if S<=eR{bh=at
cA=S
bi=au
bj=av
goto m
}
if uint32(W)<=14{goto bV
}
lx=0
bW:ly=lx+eR
if S<=ly{bh=at
cA=S
bi=au
bj=av
goto m
}
bh=W
cA=ly
bi=1
bj=hi
goto m
bR:hg=hf
goto bS
bT:lw=eP
goto bU
bV:o4=int32(*_u8(a,uint32(g2+di*11)))
wI=int64(*_u16(a,uint32(o4<<1)+uint32(_consts[129])))
lx=wI*ak
goto bW
bP:do=0-dn
goto bQ
bg:pj= *(*int32)(unsafe.Add(a,_consts[133]))
pk=m.T0[pj].(func(*base.Module,int32,int32,int32)int32)(m,c0,ar,25642592)
a=m.M
pl=m.ExcPending
if pl!=0{goto a
}
eS=base.I64_extend_i32_s((pk*gs+128)>>8)
goto bh
bi:x=3
l=b
hv=0
hw=2
bX:pm=int32(*_u16(a,uint32(l+2)))
hx=hv+base.B2i32(pm!=0)
if x<hx{goto bY
}
y=0
pn=int32(*_u16(a,uint32(l+4)))
hy=hx+base.B2i32(pn!=y)
if x<hy{z=y
goto e
}
po=int32(*_u16(a,uint32(l+6)))
hz=hy+base.B2i32(po!=0)
if x<hz{z=y
goto e
}
pp=int32(*_u16(a,uint32(l+8)))
hA=hz+base.B2i32(pp!=0)
if x<hA{z=y
goto e
}
pq=int32(*_u16(a,uint32(l+10)))
hB=hA+base.B2i32(pq!=0)
if x<hB{z=y
goto e
}
pr=int32(*_u16(a,uint32(l+12)))
hC=hB+base.B2i32(pr!=0)
if x<hC{z=y
goto e
}
ps=int32(*_u16(a,uint32(l+14)))
hD=hC+base.B2i32(ps!=0)
if x<hD{z=y
goto e
}
pt=int32(*_u16(a,uint32(l+16)))
hE=hD+base.B2i32(pt!=0)
if x<hE{z=y
goto e
}
pu=int32(*_u16(a,uint32(l+18)))
hF=hE+base.B2i32(pu!=0)
if x<hF{z=y
goto e
}
pv=int32(*_u16(a,uint32(l+20)))
hG=hF+base.B2i32(pv!=0)
if x<hG{z=y
goto e
}
pw=int32(*_u16(a,uint32(l+22)))
hH=hG+base.B2i32(pw!=0)
if x<hH{z=y
goto e
}
px=int32(*_u16(a,uint32(l+24)))
hI=hH+base.B2i32(px!=0)
if x<hI{z=y
goto e
}
py=int32(*_u16(a,uint32(l+26)))
hJ=hI+base.B2i32(py!=0)
if x<hJ{z=y
goto e
}
pz=int32(*_u16(a,uint32(l+28)))
hK=hJ+base.B2i32(pz!=0)
if x<hK{z=y
goto e
}
pA=int32(*_u16(a,uint32(l+30)))
hL=hK+base.B2i32(pA!=0)
if x<hL{z=y
goto e
}
dq=1
hM=hw-dq
if uint32(dq)<uint32(hM){l=l+32
hv=hL
hw=hM
goto bX
}
z=dq
e:hN=z
bZ:if hN!=0{eU=140
goto bk
}
goto bj
bY:hN=0
goto bZ
t:pC=m.G0
J=pC-32
m.G0=J
hO= *_i32(a,uint32(l0)+88)
dr= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(J)+28)=dr+22332
*_i32(a,uint32(J)+24)=dr+7644
*_i32(a,uint32(J)+20)=dr+4212
pD= *_i32(a,uint32(l0+hO&-4+128))
hP=3
*_i32(a,uint32(J)+16)=hP
pE= *_i32(a,uint32(l0+hO&hP<<2)+92)
*_i32(a,uint32(J)+4)=0
pF= *(*int32)(unsafe.Add(a,_consts[134]))
m.T0[pF].(func(*base.Module,int32,int32))(m,b,J+4)
a=m.M
pG=m.ExcPending
if pG!=0{goto a
}
pH= *(*int32)(unsafe.Add(a,_consts[135]))
pI=m.T0[pH].(func(*base.Module,int32,int32)int32)(m,pE+pD,J+4)
a=m.M
pJ=m.ExcPending
if pJ!=0{goto a
}
m.G0=J+32
lB=eU+base.I64_extend_i32_s(pI)
lC=(lB+eT)*lp+lA
if aS<0{goto b0
}
if!(lC<bK){ds=ar
bk=b5
eV=bK
ca=aS
a5=eH
bM=eI
bN=eJ
bl=c1
bO=eK
goto u
}
b0:pK= *_i32(a,uint32(l0)+88)
b9=gD+pK<<5
wJ= *_i64(a,uint32(b))
*_i64(a,uint32(b9))=wJ
wK= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b9)+8)=wK
wL= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b9)+16)=wL
wM= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b9)+24)=wM
ds=b5
bk=ar
eV=lC
ca=b4
a5=eT
bM=lz
bN=eS
bl=hu<<(uint(pf)%32)
bO=lB
goto u
bl:pO= *(*int32)(unsafe.Add(a,_consts[136]))
m.T0[pO].(func(*base.Module,int32,int32))(m,bk,hT)
a=m.M
pP=m.ExcPending
if pP!=0{goto a
}
pQ= *_i32(a,uint32(l0)+88)
dt=pQ
goto bm
bn:pZ=int32(*_u8(a,uint32(ax)+67))
*_u8(a,uint32(K))=uint8(pZ)
p0=int32(*_u8(a,uint32(ax)+35))
*_u8(a,uint32(K+1))=uint8(p0)
p1=int32(*_u8(a,uint32(ax)+3))
*_u8(a,uint32(K+2))=uint8(p1)
goto bo
bp:p4=int32(*_u8(a,uint32(hX)+uint32(_consts[137])))
*_i32(a,uint32(l0)+84)=l0+p4+44
goto bq
aE:qy=int32(*_u16(a,uint32(ce)+4))
*_u16(a,uint32(cd)+4)=uint16(qy)
qz= *_i32(a,uint32(ce))
*_i32(a,uint32(cd))=qz
goto aF
aI:iu=0
goto aJ
aK:eZ=eY+1120
goto aL
aM:iv=bn
cf=dz
e0=eX
dB=h9
dC=ia
e1=lJ
e2=lK
e3=lL
e4=lM
goto aP
aN:qY=int32(*_u16(a,uint32(ce)+4))
*_u16(a,uint32(cd)+4)=uint16(qY)
qZ= *_i32(a,uint32(ce))
*_i32(a,uint32(cd))=qZ
goto aO
aQ:q3= *(*int32)(unsafe.Add(a,_consts[138]))
m.T0[q3].(func(*base.Module,int32,int32))(m,cf,dx)
a=m.M
q4=m.ExcPending
if q4!=0{goto a
}
goto aR
aS:q5=int32(*_u8(a,uint32(l1)+868))
*_u8(a,uint32(l0)+300)=uint8(q5)
q6=int32(*_u8(a,uint32(l1)+871))
*_u8(a,uint32(l0)+302)=uint8(q6)
q7= *_i32(a,uint32(l0))
dD=2
cg=iy+q7<<(uint(dD)%32)
q8=int32(*_u8(a,uint32(l1)+869))
*_u8(a,uint32(cg))=uint8(q8)
q9=int32(*_u8(a,uint32(l1)+872))
*_u8(a,uint32(cg)+2)=uint8(q9)
iz=int32(*_i8(a,uint32(l1)+870))
iA=3
iB=65532
iC=int32(uint32(iz*iA&iB)>>(uint(dD)%32))
*_u8(a,uint32(l0)+301)=uint8(iC)
iD=int32(*_i8(a,uint32(l1)+873))
iE=int32(uint32(iD*iA&iB)>>(uint(dD)%32))
*_u8(a,uint32(l0)+303)=uint8(iE)
ra=iz-iC
*_u8(a,uint32(cg)+1)=uint8(ra)
rb=iD-iE
*_u8(a,uint32(cg)+3)=uint8(rb)
goto aT
aU:rc= *_i32(a,uint32(l1)+864)
k6=rc
goto af
aV:rf= *_i32(a,uint32(l0)+12)
rg= *_i32(a,uint32(l0)+36)
rh=int32(*_u8(a,uint32(rg)))
ri=Fn30048(m,l0,l1,rf,rh)
a=m.M
rj=m.ExcPending
if rj!=0{goto a
}
jC=ri
goto a5
aW: *_u8(a,uint32(l0)+79)=uint8(bo)
*_u8(a,uint32(l0)+78)=uint8(bo)
*_u8(a,uint32(l0)+77)=uint8(bo)
iI=bo
goto aX
aZ:ay=b- -64
sc= *_i32(a,uint32(l0+128+dF&-4))
sd= *_i32(a,uint32(l0+92+dF&3<<2))
dH=sc+sd
se= *_i32(a,uint32(bp)+724)
sf=m.G0
E=sf-192
m.G0=E
iS=ch+4212
bq=0
sg=int32(*(*uint8)(unsafe.Add(a,_consts[127])))
iT=int32(*_u8(a,uint32(iS+sg*33+dH*11)))
iU=int32(*_u16(a,uint32(bp)+2))
br=15
b1:sh=int32(*_u8(a,uint32(br)+uint32(_consts[128])))
iV=int32(*_i16(a,uint32(ay+sh<<1)))
if uint32(int32(uint32(iU*iU)>>2))<uint32(iV*iV){dI=br
goto b2
}
if uint32(bq)<uint32(br){br=br-1
goto b1
}
dI= -1
b2:dJ= *_i32(a,uint32(ch+22332+dH<<2))
am=base.I64_extend_i32_s(se)
if dH!=0{goto b3
}
*_i32(a,uint32(E)+8)=dJ
w6=int64(*_u16(a,uint32((iT^255)<<1)+uint32(_consts[129])))
cB=w6*am
b4: *_i64(a,uint32(E))=cB
w7=int64(*_u16(a,uint32(iT<<1)+uint32(_consts[129])))
*_i32(a,uint32(E)+24)=dJ
*_i64(a,uint32(E)+16)=cB
iW=dI+base.B2i32(dI<15)
if iW<bq{goto b5
}
dK= -1
dL=bq
dM=E
dN=E- -64|0
dO=dK
dP=E+32
dQ=ch+22344
e5=cB
e6=am*w7
dR=dK
dS=dK
ab=dL
N=dM
ac=dN
bs=dO
ad=dP
ci=dQ
lR=e5
aN=e6
bt=dR
bu=dS
b6:iY=2
si=int32(*_u8(a,uint32(ab)+uint32(_consts[128])))
aX=si<<1
dT=int32(*_i16(a,uint32(ay+aX)))
iZ=dT>>31
sj=int32(*_u16(a,uint32(aX+(dG+600))))
i0=dT^iZ-iZ+sj
sk=int32(*_u16(a,uint32(aX+(dG+440))))
i1=i0*sk
ae=int32(uint32(i1)>>17)
if uint32(iY)<=uint32(ae){goto b7
}
dU=ae
b8:sl= *_i32(a,uint32(ci+dU<<2))
*_i32(a,uint32(ad)+8)=sl
i2=2047
dV=int32(uint32(i1+65536)>>17)
if uint32(i2)<=uint32(dV){goto b9
}
i3=dV
ca:i4=i0<<1
sm=int32(*_u8(a,uint32(ab)+uint32(_consts[130])))
i5=iS+sm*33
i6=int32(uint32(dT&32768)>>15)
i7=int32(*_u16(a,uint32(aX+bp)))
i8=2047
if uint32(i8)<=uint32(ae){goto cb
}
aY=ae
cc:if uint32(dV)<uint32(aY){goto cd
}
*_u16(a,uint32(ac+2))=uint16(aY)
i9=1
*_u8(a,uint32(ac+i9))=uint8(i6)
w8= *_i64(a,uint32(N)+16)
ja=int32(*_u16(a,uint32(aY<<(uint(i9)%32))+uint32(_consts[131])))
jb=67
if uint32(jb)<=uint32(ae){goto ce
}
jc=ae
cf:jd=jc<<1
sn= *_i32(a,uint32(N)+24)
so=int32(*_u16(a,uint32(jd+sn)))
e7=w8+base.I64_extend_i32_u(ja+so)*am
sp= *_i32(a,uint32(N)+8)
sq=int32(*_u16(a,uint32(sp+jd)))
e8=base.I64_extend_i32_u(sq+ja)*am+lR
je=base.B2i32(e7<e8)
*_u8(a,uint32(ac))=uint8(je)
sr=int32(*_u16(a,uint32(aX)+uint32(_consts[132])))
jf=aY*i7
if e7<e8{goto cg
}
lT=e8
ch:aO=base.I64_extend_i32_s(sr*((jf-i4)*jf))<<8+lT
*_i64(a,uint32(ad))=aO
if ae==0{az=bs
bP=aO
T=aN
aA=bt
aB=bu
goto i
}
if aN<=aO{az=bs
bP=aO
T=aN
aA=bt
aB=bu
goto i
}
if uint32(ab)<=14{goto ci
}
lU=0
cj:lV=lU+aO
if aN<=lV{az=bs
bP=aO
T=aN
aA=bt
aB=bu
goto i
}
az=ab
bP=aO
T=lV
aA=0
aB=je
i:jg=2
aC=aY+1
if uint32(jg)<=uint32(aC){goto ck
}
dW=aC
cl:st= *_i32(a,uint32(ci+dW<<2))
*_i32(a,uint32(ad)+24)=st
if uint32(ae)<uint32(i3){goto cm
}
*_i64(a,uint32(ad)+16)=36028797018963967
bv=az
cC=T
bw=aA
bx=aB
n:jn=ab+1
if iW+1!=jn{dL=jn
dM=ad
dN=ac+8
dO=bv
dP=N
dQ=ci+12
e5=bP
e6=cC
dR=bw
dS=bx
ab=dL
N=dM
ac=dN
bs=dO
ad=dP
ci=dQ
lR=e5
aN=e6
bt=dR
bu=dS
goto b6
}
aZ=bv
dX=bw
jo=bx
cn:an=0
*_i64(a,uint32(ay)+24)=an
*_i64(a,uint32(ay)+16)=an
*_i64(a,uint32(ay)+8)=an
*_i64(a,uint32(ay))=an
*_i64(a,uint32(aW)+24)=an
*_i64(a,uint32(aW)+16)=an
*_i64(a,uint32(aW)+8)=an
*_i64(a,uint32(aW))=an
jp=0
if aZ== -1{d3=jp
goto x
}
jq=E- -64+aZ<<3
*_u8(a,uint32(jq+dX<<2))=uint8(jo)
if aZ<bq{d3=jp
goto x
}
jr=0
dY=jq
dZ=aW+aZ<<1
cj=aZ
js=dX
co:jt=2
d0=dY+js<<(uint(jt)%32)
d1=int32(*_i16(a,uint32(d0+jt)))
sA=int32(*_u8(a,uint32(d0+1)))
if sA!=0{goto cp
}
d2=d1
cq: *_u16(a,uint32(dZ))=uint16(d2)
sB=int32(*_u8(a,uint32(cj)+uint32(_consts[128])))
ju=1
jv=sB<<(uint(ju)%32)
sC=int32(*_u16(a,uint32(bp+jv)))
sD=sC*d2
*_u16(a,uint32(ay+jv))=uint16(sD)
jw=jr|d1
sE=int32(*_i8(a,uint32(d0)))
if bq<cj{jr=jw
dY=dY-8
dZ=dZ-2
cj=cj-ju
js=sE
goto co
}
d3=base.B2i32(jw!=0)
x:m.G0=E+192
jx=d3
goto a0
b3: *_i32(a,uint32(E)+8)=dJ
cB=0
goto b4
b5:iX= -1
aZ=iX
dX=iX
jo=255
goto cn
b7:dU=iY
goto b8
b9:i3=i2
goto ca
cb:aY=i8
goto cc
cd:lS=36028797018963967
*_i64(a,uint32(ad))=lS
az=bs
bP=lS
T=aN
aA=bt
aB=bu
goto i
ce:jc=jb
goto cf
cg:lT=e7
goto ch
ci:ss=int32(*_u8(a,uint32(i5+dU*11)))
w9=int64(*_u16(a,uint32(ss<<1)+uint32(_consts[129])))
lU=w9*am
goto cj
ck:dW=jg
goto cl
cm: *_u16(a,uint32(ac+6))=uint16(aC)
*_u8(a,uint32(ac+5))=uint8(i6)
xa= *_i64(a,uint32(N)+16)
jh=int32(*_u16(a,uint32(aC<<1)+uint32(_consts[131])))
ji=67
if uint32(ji)<=uint32(aC){goto cr
}
jj=aC
cs:jk=jj<<1
su= *_i32(a,uint32(N)+24)
sv=int32(*_u16(a,uint32(jk+su)))
e9=xa+base.I64_extend_i32_u(jh+sv)*am
xb= *_i64(a,uint32(N))
sw= *_i32(a,uint32(N)+8)
sx=int32(*_u16(a,uint32(sw+jk)))
fa=xb+base.I64_extend_i32_u(sx+jh)*am
jl=base.B2i32(e9<fa)
*_u8(a,uint32(ac+4))=uint8(jl)
sy=int32(*_u16(a,uint32(aX)+uint32(_consts[132])))
jm=aC*i7
if e9<fa{goto ct
}
lW=fa
cu:fb=base.I64_extend_i32_s(sy*((jm-i4)*jm))<<8+lW
*_i64(a,uint32(ad)+16)=fb
if T<=fb{bv=az
cC=T
bw=aA
bx=aB
goto n
}
if uint32(ab)<=14{goto cv
}
lX=0
cw:lY=lX+fb
if T<=lY{bv=az
cC=T
bw=aA
bx=aB
goto n
}
bv=ab
cC=lY
bw=1
bx=jl
goto n
cr:jj=ji
goto cs
ct:lW=e9
goto cu
cv:sz=int32(*_u8(a,uint32(i5+dW*11)))
xc=int64(*_u16(a,uint32(sz<<1)+uint32(_consts[129])))
lX=xc*am
goto cw
cp:d2=0-d1
goto cq
a1:sR=int32(*_u8(a,uint32(aD)+67))
*_u8(a,uint32(O))=uint8(sR)
sS=int32(*_u8(a,uint32(aD)+35))
*_u8(a,uint32(O+1))=uint8(sS)
sT=int32(*_u8(a,uint32(aD)+3))
*_u8(a,uint32(O+2))=uint8(sT)
goto a2
a3:sW=int32(*_u8(a,uint32(jB)+uint32(_consts[137])))
*_i32(a,uint32(l0)+84)=l0+sW+44
goto a4
p:aE=l1+844
*_i32(a,uint32(l0)+88)=0
*_i32(a,uint32(l0)+84)=l0+61
q= *_i32(a,uint32(l0)+308)
tK=int32(*_u8(a,uint32(q)+15))
*_u8(a,uint32(l0)+44)=uint8(tK)
tL=int32(*_u8(a,uint32(q)+14))
*_u8(a,uint32(l0)+45)=uint8(tL)
tM=int32(*_u8(a,uint32(q)+13))
*_u8(a,uint32(l0)+46)=uint8(tM)
tN=int32(*_u8(a,uint32(q)+12))
*_u8(a,uint32(l0)+47)=uint8(tN)
tO=int32(*_u8(a,uint32(q)+11))
*_u8(a,uint32(l0)+48)=uint8(tO)
tP=int32(*_u8(a,uint32(q)+10))
*_u8(a,uint32(l0)+49)=uint8(tP)
tQ=int32(*_u8(a,uint32(q)+9))
*_u8(a,uint32(l0)+50)=uint8(tQ)
tR=int32(*_u8(a,uint32(q)+8))
*_u8(a,uint32(l0)+51)=uint8(tR)
tS=int32(*_u8(a,uint32(q)+7))
*_u8(a,uint32(l0)+52)=uint8(tS)
tT=int32(*_u8(a,uint32(q)+6))
*_u8(a,uint32(l0)+53)=uint8(tT)
tU=int32(*_u8(a,uint32(q)+5))
*_u8(a,uint32(l0)+54)=uint8(tU)
tV=int32(*_u8(a,uint32(q)+4))
*_u8(a,uint32(l0)+55)=uint8(tV)
tW=int32(*_u8(a,uint32(q)+3))
*_u8(a,uint32(l0)+56)=uint8(tW)
tX=int32(*_u8(a,uint32(q)+2))
*_u8(a,uint32(l0)+57)=uint8(tX)
tY=int32(*_u8(a,uint32(q)+1))
*_u8(a,uint32(l0)+58)=uint8(tY)
tZ=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(l0)+59)=uint8(tZ)
jU=1
t0=int32(*_u8(a,uint32(q-jU)))
*_u8(a,uint32(l0)+60)=uint8(t0)
t1= *_i32(a,uint32(l0)+24)
f= *_i32(a,uint32(l0)+320)
t2=int32(*_u8(a,uint32(f)))
*_u8(a,uint32(l0)+61)=uint8(t2)
t3=int32(*_u8(a,uint32(f)+1))
*_u8(a,uint32(l0)+62)=uint8(t3)
t4=int32(*_u8(a,uint32(f)+2))
*_u8(a,uint32(l0)+63)=uint8(t4)
t5=int32(*_u8(a,uint32(f)+3))
*_u8(a,uint32(l0)+64)=uint8(t5)
t6=int32(*_u8(a,uint32(f)+4))
*_u8(a,uint32(l0)+65)=uint8(t6)
t7=int32(*_u8(a,uint32(f)+5))
*_u8(a,uint32(l0)+66)=uint8(t7)
t8=int32(*_u8(a,uint32(f)+6))
*_u8(a,uint32(l0)+67)=uint8(t8)
t9=int32(*_u8(a,uint32(f)+7))
*_u8(a,uint32(l0)+68)=uint8(t9)
ua=int32(*_u8(a,uint32(f)+8))
*_u8(a,uint32(l0)+69)=uint8(ua)
ub=int32(*_u8(a,uint32(f)+9))
*_u8(a,uint32(l0)+70)=uint8(ub)
uc=int32(*_u8(a,uint32(f)+10))
*_u8(a,uint32(l0)+71)=uint8(uc)
ud=int32(*_u8(a,uint32(f)+11))
*_u8(a,uint32(l0)+72)=uint8(ud)
ue=int32(*_u8(a,uint32(f)+12))
*_u8(a,uint32(l0)+73)=uint8(ue)
uf=int32(*_u8(a,uint32(f)+13))
*_u8(a,uint32(l0)+74)=uint8(uf)
ug=int32(*_u8(a,uint32(f)+14))
*_u8(a,uint32(l0)+75)=uint8(ug)
by=int32(*_u8(a,uint32(f)+15))
*_u8(a,uint32(l0)+76)=uint8(by)
uh= *_i32(a,uint32(l0))
ui= *_i32(a,uint32(t1)+40)
if ui-jU<=uh{goto cx
}
uj=int32(*_u8(a,uint32(f)+16))
*_u8(a,uint32(l0)+77)=uint8(uj)
uk=int32(*_u8(a,uint32(f)+17))
*_u8(a,uint32(l0)+78)=uint8(uk)
ul=int32(*_u8(a,uint32(f)+18))
*_u8(a,uint32(l0)+79)=uint8(ul)
um=int32(*_u8(a,uint32(f)+19))
jV=um
cy: *_u8(a,uint32(l0)+80)=uint8(jV)
jW= *_i32(a,uint32(l0)+40)
af= *_i32(a,uint32(jW-4))
P= *_i32(a,uint32(jW))
r=1
*_i32(a,uint32(l0)+124)=int32(uint32(P)>>24)&r
jX=23
*_i32(a,uint32(l0)+120)=int32(uint32(P)>>(uint(jX)%32))&r
*_i32(a,uint32(l0)+116)=int32(uint32(P)>>22)&r
jY=19
*_i32(a,uint32(l0)+112)=int32(uint32(P)>>(uint(jY)%32))&r
*_i32(a,uint32(l0)+108)=int32(uint32(P)>>18)&r
jZ=15
*_i32(a,uint32(l0)+104)=int32(uint32(P)>>(uint(jZ)%32))&r
*_i32(a,uint32(l0)+100)=int32(uint32(P)>>14)&r
*_i32(a,uint32(l0)+96)=int32(uint32(P)>>13)&r
*_i32(a,uint32(l0)+92)=int32(uint32(P)>>12)&r
*_i32(a,uint32(l0)+156)=int32(uint32(af)>>(uint(jX)%32))&r
*_i32(a,uint32(l0)+152)=int32(uint32(af)>>21)&r
*_i32(a,uint32(l0)+148)=int32(uint32(af)>>(uint(jY)%32))&r
*_i32(a,uint32(l0)+144)=int32(uint32(af)>>17)&r
*_i32(a,uint32(l0)+140)=int32(uint32(af)>>(uint(jZ)%32))&r
*_i32(a,uint32(l0)+136)=int32(uint32(af)>>11)&r
*_i32(a,uint32(l0)+132)=int32(uint32(af)>>7)&r
*_i32(a,uint32(l0)+128)=int32(uint32(af)>>3)&r
j0=0
ma=0
mb=l8
cz:bz= *_i32(a,uint32(l0)+88)
j1=bz>>2
un= *_i32(a,uint32(l0)+24)
j2= *_i32(a,uint32(un)+48)
uo=int32(*_u16(a,uint32(bz<<1)+uint32(_consts[119])))
j3=bz&3
if j3==0{goto cA
}
j4=bz+aE
cB:uq=int32(*_u8(a,uint32(j4-1)))
if j1==0{goto cC
}
j5=bz+aE-4
cD:us= *_i32(a,uint32(l0)+8)
j6=us+uo
ut=int32(*_u8(a,uint32(j5)))
uu= *_i32(a,uint32(l0)+20)
uv= *_i32(a,uint32(l0)+84)
uw= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[uw].(func(*base.Module,int32,int32))(m,uu,uv)
a=m.M
ux=m.ExcPending
if ux!=0{goto a
}
j7=ut*200+25639600+uq*20
cp=0
d8=0
j8= -1
cI=36028797018963967
cE:uy=int32(*_u16(a,uint32(cp+j7)))
uz= *_i32(a,uint32(l0)+20)
uA=int32(*_u16(a,uint32(cp)+uint32(_consts[120])))
uB= *(*int32)(unsafe.Add(a,_consts[126]))
uC=m.T0[uB].(func(*base.Module,int32,int32)int32)(m,j6,uz+uA)
a=m.M
uD=m.ExcPending
if uD!=0{goto a
}
fh=base.I64_extend_i32_s(uy*11+uC<<8)
if fh<cI{goto cF
}
cq=j8
cG:if cI<fh{goto cH
}
fi=fh
cI:j9=d8+1
if j9!=10{cp=cp+2
d8=j9
j8=cq
cI=fi
goto cE
}
bA= *_i32(a,uint32(l0)+88)
*_u8(a,uint32(aE+bA))=uint8(cq)
fj=fi+mb
if cH<=fj{cL=cH
goto k
}
ka=cq<<1
xg=int64(*_u16(a,uint32(j7+ka)))
mc=ma+xg
if l9<mc{cL=cH
goto k
}
cr= *_i32(a,uint32(l0)+24)
uE= *_i32(a,uint32(l0)+28)
uF=int32(*_u8(a,uint32(uE)))
uG= *_i32(a,uint32(l0)+16)
uH= *_i32(a,uint32(l0)+20)
uI=int32(*_u16(a,uint32(ka)+uint32(_consts[120])))
kb=uH+uI
uJ= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[uJ].(func(*base.Module,int32,int32,int32))(m,j6,kb,b- -64)
a=m.M
uK=m.ExcPending
if uK!=0{goto a
}
kc=5
a1=l1+72+bA<<(uint(kc)%32)
uL=int32(*_u16(a,uint32(bA<<1)+uint32(_consts[119])))
d9=cr+int32(uint32(uF)>>(uint(kc)%32))&3*744
bB=d9+408
uM= *_i32(a,uint32(l0)+284)
if uM!=0{goto cJ
}
vg= *(*int32)(unsafe.Add(a,_consts[122]))
vh=m.T0[vg].(func(*base.Module,int32,int32,int32)int32)(m,b- -64,a1,bB)
a=m.M
vi=m.ExcPending
if vi!=0{goto a
}
kS=vh
cK:vj= *(*int32)(unsafe.Add(a,_consts[123]))
m.T0[vj].(func(*base.Module,int32,int32,int32,int32))(m,kb,b- -64,uG+uL,0)
a=m.M
vk=m.ExcPending
if vk!=0{goto a
}
kT= *_i32(a,uint32(l0)+88)
kU=int32(int64(kS<<(uint(kT)%32))|int64(j0))
vl= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(l0)+84)
kV=1
vm=int32(*_u16(a,uint32(kT<<(uint(kV)%32))+uint32(_consts[119])))
aK=vl+vm
vn=int32(*_u8(a,uint32(aK)+96))
*_u8(a,uint32(R-4))=uint8(vn)
ex=3
vo=int32(*_u8(a,uint32(aK)+97))
*_u8(a,uint32(R-ex))=uint8(vo)
vp=int32(*_u8(a,uint32(aK)+98))
*_u8(a,uint32(R-2))=uint8(vp)
vq=int32(*_u8(a,uint32(aK)+99))
*_u8(a,uint32(R-kV))=uint8(vq)
vr= *_i32(a,uint32(l0)+88)
if vr&ex!=ex{goto cL
}
vv= *_i32(a,uint32(R+4))
*_i32(a,uint32(R))=vv
cM:kW= *_i32(a,uint32(l0)+88)
cu=kW+1
*_i32(a,uint32(l0)+88)=cu
vw=base.B2i32(cu!=16)
if cu!=16{goto cN
}
cO:if cu!=16{j0=kU
ma=mc
mb=fj
goto cz
}
kX= *_i32(a,uint32(l0)+36)
vy= *_i32(a,uint32(aE))
*_i32(a,uint32(kX))=vy
vz= *_i32(a,uint32(l0)+24)
vA= *_i32(a,uint32(vz)+48)
kY=kX+vA
vB= *_i32(a,uint32(aE)+4)
*_i32(a,uint32(kY))=vB
vC= *_i32(a,uint32(l0)+24)
vD= *_i32(a,uint32(vC)+48)
kZ=kY+vD
vE= *_i32(a,uint32(aE)+8)
*_i32(a,uint32(kZ))=vE
vF= *_i32(a,uint32(l0)+24)
vG= *_i32(a,uint32(vF)+48)
vH= *_i32(a,uint32(aE)+12)
*_i32(a,uint32(kZ+vG))=vH
k0= *_i32(a,uint32(l0)+28)
vI=int32(*_u8(a,uint32(k0)))
vJ=vI&252
*_u8(a,uint32(k0))=uint8(vJ)
xo= *_i64(a,uint32(l0)+12)
*_i64(a,uint32(l0)+12)=base.I64_rotl(xo,int64(32))
k1=kU
ml=fj
goto ab
I:jD= *_i32(a,uint32(l0)+24)
xd= *_i64(a,uint32(jD+int32(uint32(d5)>>5)&3*744)+1144)
xe=int64(*_i32(a,uint32(jD)+uint32(_consts[139])))
l3=xd
G=xe
goto J
K:l5=fe
goto L
M:bQ=l5
goto N
O:l6=ff
goto P
Q:bR=bQ
goto R
S:l7=fg
goto T
U:cG=bR
goto V
f:jM=tb&ta
if ff<bQ{goto cP
}
jN=jM
cQ:if G<cE{goto cR
}
d7=jN
cS:if fg<bR{goto cT
}
jO=d7
cU:if G<cF{goto cV
}
jP=jO
cW:jQ= *_i32(a,uint32(l0)+36)
co=jP&255*16843009
*_i32(a,uint32(jQ))=co
tC= *_i32(a,uint32(l0)+24)
tD= *_i32(a,uint32(tC)+48)
jR=jQ+tD
*_i32(a,uint32(jR))=co
tE= *_i32(a,uint32(l0)+24)
tF= *_i32(a,uint32(tE)+48)
jS=jR+tF
*_i32(a,uint32(jS))=co
tG= *_i32(a,uint32(l0)+24)
tH= *_i32(a,uint32(tG)+48)
*_i32(a,uint32(jS+tH))=co
jT= *_i32(a,uint32(l0)+28)
tI=int32(*_u8(a,uint32(jT)))
tJ=tI&252|1
*_u8(a,uint32(jT))=uint8(tJ)
if bT<2{cL=cG
goto k
}
l8=l3
cH=cG
l9=G
goto p
W:tk= *_i32(a,uint32(l0)+4)
if tk!=0{goto f
}
goto X
Z:jH=2
goto aa
cP:jN=2
goto cQ
cR:d7=jM
goto cS
cT:jO=3
goto cU
cV:jP=d7
goto cW
cx: *_u8(a,uint32(l0)+79)=uint8(by)
*_u8(a,uint32(l0)+78)=uint8(by)
*_u8(a,uint32(l0)+77)=uint8(by)
jV=by
goto cy
cA:up= *_i32(a,uint32(l0)+36)
j4=up+j1*j2
goto cB
cC:ur= *_i32(a,uint32(l0)+36)
j5=ur+(j3-j2)
goto cD
cF:cq=d8
goto cG
cH:fi=cI
goto cI
cJ:aF=b- -64
uN= *_i32(a,uint32(l0+128+bA&-4))
uO= *_i32(a,uint32(l0+92+bA&3<<2))
ea=uN+uO
uP= *_i32(a,uint32(bB)+724)
uQ=m.G0
F=uQ-192
m.G0=F
kd=cr+4212
bC=0
uR=int32(*(*uint8)(unsafe.Add(a,_consts[127])))
ke=int32(*_u8(a,uint32(kd+uR*33+ea*11)))
kf=int32(*_u16(a,uint32(bB)+2))
bD=15
cX:uS=int32(*_u8(a,uint32(bD)+uint32(_consts[128])))
kg=int32(*_i16(a,uint32(aF+uS<<1)))
if uint32(int32(uint32(kf*kf)>>2))<uint32(kg*kg){eb=bD
goto cY
}
if uint32(bC)<uint32(bD){bD=bD-1
goto cX
}
eb= -1
cY:ec= *_i32(a,uint32(cr+22332+ea<<2))
ao=base.I64_extend_i32_s(uP)
if ea!=0{goto cZ
}
*_i32(a,uint32(F)+8)=ec
xh=int64(*_u16(a,uint32((ke^255)<<1)+uint32(_consts[129])))
cJ=xh*ao
c0: *_i64(a,uint32(F))=cJ
xi=int64(*_u16(a,uint32(ke<<1)+uint32(_consts[129])))
*_i32(a,uint32(F)+24)=ec
*_i64(a,uint32(F)+16)=cJ
kh=eb+base.B2i32(eb<15)
if kh<bC{goto c1
}
ed= -1
ee=bC
ef=F
eg=F- -64|0
eh=ed
ei=F+32
ej=cr+22344
fk=cJ
fl=ao*xi
ek=ed
el=ed
ag=ee
Q=ef
ah=eg
bE=eh
ai=ei
cs=ej
md=fk
aP=fl
bF=ek
bG=el
c2:kj=2
uT=int32(*_u8(a,uint32(ag)+uint32(_consts[128])))
a2=uT<<1
em=int32(*_i16(a,uint32(aF+a2)))
kk=em>>31
uU=int32(*_u16(a,uint32(a2+(d9+600))))
kl=em^kk-kk+uU
uV=int32(*_u16(a,uint32(a2+(d9+440))))
km=kl*uV
aj=int32(uint32(km)>>17)
if uint32(kj)<=uint32(aj){goto c3
}
en=aj
c4:uW= *_i32(a,uint32(cs+en<<2))
*_i32(a,uint32(ai)+8)=uW
kn=2047
eo=int32(uint32(km+65536)>>17)
if uint32(kn)<=uint32(eo){goto c5
}
ko=eo
c6:kp=kl<<1
uX=int32(*_u8(a,uint32(ag)+uint32(_consts[130])))
kq=kd+uX*33
kr=int32(uint32(em&32768)>>15)
ks=int32(*_u16(a,uint32(a2+bB)))
kt=2047
if uint32(kt)<=uint32(aj){goto c7
}
a3=aj
c8:if uint32(eo)<uint32(a3){goto c9
}
*_u16(a,uint32(ah+2))=uint16(a3)
ku=1
*_u8(a,uint32(ah+ku))=uint8(kr)
xj= *_i64(a,uint32(Q)+16)
kv=int32(*_u16(a,uint32(a3<<(uint(ku)%32))+uint32(_consts[131])))
kw=67
if uint32(kw)<=uint32(aj){goto da
}
kx=aj
db:ky=kx<<1
uY= *_i32(a,uint32(Q)+24)
uZ=int32(*_u16(a,uint32(ky+uY)))
fm=xj+base.I64_extend_i32_u(kv+uZ)*ao
u0= *_i32(a,uint32(Q)+8)
u1=int32(*_u16(a,uint32(u0+ky)))
fn=base.I64_extend_i32_u(u1+kv)*ao+md
kz=base.B2i32(fm<fn)
*_u8(a,uint32(ah))=uint8(kz)
u2=int32(*_u16(a,uint32(a2)+uint32(_consts[132])))
kA=a3*ks
if fm<fn{goto dc
}
mf=fn
dd:aQ=base.I64_extend_i32_s(u2*((kA-kp)*kA))<<8+mf
*_i64(a,uint32(ai))=aQ
if aj==0{aG=bE
bS=aQ
U=aP
aH=bF
aI=bG
goto j
}
if aP<=aQ{aG=bE
bS=aQ
U=aP
aH=bF
aI=bG
goto j
}
if uint32(ag)<=14{goto de
}
mg=0
df:mh=mg+aQ
if aP<=mh{aG=bE
bS=aQ
U=aP
aH=bF
aI=bG
goto j
}
aG=ag
bS=aQ
U=mh
aH=0
aI=kz
j:kB=2
aJ=a3+1
if uint32(kB)<=uint32(aJ){goto dg
}
ep=aJ
dh:u4= *_i32(a,uint32(cs+ep<<2))
*_i32(a,uint32(ai)+24)=u4
if uint32(aj)<uint32(ko){goto di
}
*_i64(a,uint32(ai)+16)=36028797018963967
bH=aG
cK=U
bI=aH
bJ=aI
o:kI=ag+1
if kh+1!=kI{ee=kI
ef=ai
eg=ah+8
eh=bH
ei=Q
ej=cs+12
fk=bS
fl=cK
ek=bI
el=bJ
ag=ee
Q=ef
ah=eg
bE=eh
ai=ei
cs=ej
md=fk
aP=fl
bF=ek
bG=el
goto c2
}
a4=bH
eq=bI
kJ=bJ
dj:ap=0
*_i64(a,uint32(aF)+24)=ap
*_i64(a,uint32(aF)+16)=ap
*_i64(a,uint32(aF)+8)=ap
*_i64(a,uint32(aF))=ap
*_i64(a,uint32(a1)+24)=ap
*_i64(a,uint32(a1)+16)=ap
*_i64(a,uint32(a1)+8)=ap
*_i64(a,uint32(a1))=ap
kK=0
if a4== -1{ew=kK
goto y
}
kL=F- -64+a4<<3
*_u8(a,uint32(kL+eq<<2))=uint8(kJ)
if a4<bC{ew=kK
goto y
}
kM=0
er=kL
es=a1+a4<<1
ct=a4
kN=eq
dk:kO=2
et=er+kN<<(uint(kO)%32)
eu=int32(*_i16(a,uint32(et+kO)))
vb=int32(*_u8(a,uint32(et+1)))
if vb!=0{goto dl
}
ev=eu
dm: *_u16(a,uint32(es))=uint16(ev)
vc=int32(*_u8(a,uint32(ct)+uint32(_consts[128])))
kP=1
kQ=vc<<(uint(kP)%32)
vd=int32(*_u16(a,uint32(bB+kQ)))
ve=vd*ev
*_u16(a,uint32(aF+kQ))=uint16(ve)
kR=kM|eu
vf=int32(*_i8(a,uint32(et)))
if bC<ct{kM=kR
er=er-8
es=es-2
ct=ct-kP
kN=vf
goto dk
}
ew=base.B2i32(kR!=0)
y:m.G0=F+192
kS=ew
goto cK
cZ: *_i32(a,uint32(F)+8)=ec
cJ=0
goto c0
c1:ki= -1
a4=ki
eq=ki
kJ=255
goto dj
c3:en=kj
goto c4
c5:ko=kn
goto c6
c7:a3=kt
goto c8
c9:me=36028797018963967
*_i64(a,uint32(ai))=me
aG=bE
bS=me
U=aP
aH=bF
aI=bG
goto j
da:kx=kw
goto db
dc:mf=fm
goto dd
de:u3=int32(*_u8(a,uint32(kq+en*11)))
xk=int64(*_u16(a,uint32(u3<<1)+uint32(_consts[129])))
mg=xk*ao
goto df
dg:ep=kB
goto dh
di: *_u16(a,uint32(ah+6))=uint16(aJ)
*_u8(a,uint32(ah+5))=uint8(kr)
xl= *_i64(a,uint32(Q)+16)
kC=int32(*_u16(a,uint32(aJ<<1)+uint32(_consts[131])))
kD=67
if uint32(kD)<=uint32(aJ){goto dn
}
kE=aJ
do:kF=kE<<1
u5= *_i32(a,uint32(Q)+24)
u6=int32(*_u16(a,uint32(kF+u5)))
fo=xl+base.I64_extend_i32_u(kC+u6)*ao
xm= *_i64(a,uint32(Q))
u7= *_i32(a,uint32(Q)+8)
u8=int32(*_u16(a,uint32(u7+kF)))
fp=xm+base.I64_extend_i32_u(u8+kC)*ao
kG=base.B2i32(fo<fp)
*_u8(a,uint32(ah+4))=uint8(kG)
u9=int32(*_u16(a,uint32(a2)+uint32(_consts[132])))
kH=aJ*ks
if fo<fp{goto dp
}
mi=fp
dq:fq=base.I64_extend_i32_s(u9*((kH-kp)*kH))<<8+mi
*_i64(a,uint32(ai)+16)=fq
if U<=fq{bH=aG
cK=U
bI=aH
bJ=aI
goto o
}
if uint32(ag)<=14{goto dr
}
mj=0
ds:mk=mj+fq
if U<=mk{bH=aG
cK=U
bI=aH
bJ=aI
goto o
}
bH=ag
cK=mk
bI=1
bJ=kG
goto o
dn:kE=kD
goto do
dp:mi=fo
goto dq
dr:va=int32(*_u8(a,uint32(kq+ep*11)))
xn=int64(*_u16(a,uint32(va<<1)+uint32(_consts[129])))
mj=xn*ao
goto ds
dl:ev=0-eu
goto dm
cL:vs=int32(*_u8(a,uint32(aK)+67))
*_u8(a,uint32(R))=uint8(vs)
vt=int32(*_u8(a,uint32(aK)+35))
*_u8(a,uint32(R+1))=uint8(vt)
vu=int32(*_u8(a,uint32(aK)+3))
*_u8(a,uint32(R+2))=uint8(vu)
goto cM
cN:vx=int32(*_u8(a,uint32(kW)+uint32(_consts[137])))
*_i32(a,uint32(l0)+84)=l0+vx+44
goto cO
ac:vP=int32(*(*uint16)(unsafe.Add(a,_consts[117])))
vQ= *_i32(a,uint32(l0)+8)
cv=vQ+16
vR= *_i32(a,uint32(l0)+20)
vS= *(*int32)(unsafe.Add(a,_consts[116]))
vT=m.T0[vS].(func(*base.Module,int32,int32)int32)(m,cv,vR+1024)
a=m.M
vU=m.ExcPending
if vU!=0{goto a
}
ey=vP*120+vT<<8
vV=int32(*(*uint16)(unsafe.Add(a,_consts[140])))
vW= *_i32(a,uint32(l0)+20)
vX= *(*int32)(unsafe.Add(a,_consts[116]))
vY=m.T0[vX].(func(*base.Module,int32,int32)int32)(m,cv,vW+1040)
a=m.M
vZ=m.ExcPending
if vZ!=0{goto a
}
ez=vV*120+vY<<8
if ey<ez{goto dt
}
cw=ez
du:v0=int32(*(*uint16)(unsafe.Add(a,_consts[141])))
v1= *_i32(a,uint32(l0)+20)
v2= *(*int32)(unsafe.Add(a,_consts[116]))
v3=m.T0[v2].(func(*base.Module,int32,int32)int32)(m,cv,v1+1280)
a=m.M
v4=m.ExcPending
if v4!=0{goto a
}
eA=v0*120+v3<<8
if eA<cw{goto dv
}
k2=base.B2i32(ez<ey)
dw:v5=int32(*(*uint16)(unsafe.Add(a,_consts[142])))
v6= *_i32(a,uint32(l0)+20)
v7= *(*int32)(unsafe.Add(a,_consts[116]))
v8=m.T0[v7].(func(*base.Module,int32,int32)int32)(m,cv,v6+1296)
a=m.M
v9=m.ExcPending
if v9!=0{goto a
}
if cw<eA{goto dx
}
k3=eA
dy:if v5*120+v8<<8<k3{goto dz
}
k4=k2
dA:k5= *_i32(a,uint32(l0)+28)
wa=int32(*_u8(a,uint32(k5)))
wb=wa&243|k4<<2&12
*_u8(a,uint32(k5))=uint8(wb)
goto ad
dt:cw=ey
goto du
dv:k2=2
goto dw
dx:k3=cw
goto dy
dz:k4=3
goto dA
}
func Fn30884(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var D,a8,fZ,f0,f1,c,d,b,f2,f3,f4,bQ,f5,al,f6,f7 int32
var f8,bR,f9,bS,P,ga,bT,gb,bU,bV,am,bW,gc,bX,bY,bZ int32
var a9,ba,bb,bc,b0,b1,b2,an,gd,ge,b3,gf,gg,b4,b5,Q int32
var ao,ap,b6,bd,b7,be,b8,b9,ca,cb,cc,bf,bg,cd,gh,gi int32
var gj,ce,gk,gl,gm,gn,gp,gq,gr,gs,gt,h,cf,R,gu,gv int32
var gw,gx,gy,gz,gA,gB,cg,gC,ch,gD,gE,ci,cj,gF,ck,gG int32
var gH,cl,cm,gI,cn,gJ,aq,S,bh,bi,gK,gL,gM,gN,bj,gO int32
var bk,gP,co,ar,gQ,gR,gS,gT,gU,gV,gW,bl,cp,gX,gY,cq int32
var cr,cs,ct,gZ,bm,bn,as,bo,bp,at,g0,cu,g1,cv,g2,g3 int32
var cw,g4,cx,cy,g5,g6,g7,cz,g8,g9,ha,cA,hb,cB,hc,cC int32
var hd,cD,he,hf,hg,au,hh,s,hi,cE,e,hj,av,aw,hk,hl int32
var hm,cF,cG,hn,ho,cH,ax,hp,hq,cI,hr,ay,cJ,hs,ht,hu int32
var cK,cL,hv,cM,cN,hw,bq,az,aA,cO,hx,cP,aB,aC,hy,hz int32
var T,cQ,cR,aD,aE,cS,cT,cU,cV,cW,aF,br,bs,cX,cY,hA int32
var hB,cZ,c0,hC,hD,hE,hF,aG,hG,c1,c2,hH,hI,aH,c3,hJ int32
var hK,hL,c4,c5,c6,hM,bt,hN,hO,c7,hP,c8,hQ,c9,da,db int32
var dc,dd,bu,de,df,dg,hR,hS,hT,dh,di,hU,aI,dj,bv,aJ int32
var E,t,n,bw,dk,dl,aK,hV,dm,dn,do,aL,hW,dp,dq,w int32
var hX,hY,bx,dr,x,hZ,ds,h0,h1,h2,h3,h4,h5,U,f,dt int32
var o,h6,aM,h7,du,p,h8,h9,dv,u,ia,ib,dw,V,ic,id int32
var dx,dy,aN,W,aO,aP,dz,dA,aQ,dB,ie,dC,by,dD,X,dE int32
var aR,Y,bz,dF,ig,ih,dG,aS,Z,ii,dH,ij,ik,dI,y,z int32
var A,il,im,in,io,ip,dJ,dK,iq,ir,aT,dL,is,it,iu,dM int32
var dN,dO,iv,bA,iw,ix,dP,iy,dQ,iz,dR,dS,dT,dU,dV,bB int32
var dW,dX,dY,iA,iB,iC,dZ,d0,iD,iE,iF,iG,d1,d2,iH,iI int32
var aU,d3,iJ,iK,iL,d4,d5,d6,iM,bC,iN,iO,d7,iP,d8,iQ int32
var d9,ea,eb,ec,ed,bD,ee,ef,eg,iR,iS,iT,eh,ei,ej,aV int32
var ek,aa,iU,iV,iW,iX,el,iY,em,i,iZ,en,i0,F,aW,i1 int32
var i2,i3,eo,ep,bE,ab,bF,eq,ac,er,es,i4,bG,ad,ae,et int32
var eu,ev,i5,ew,ex,ey,i6,ez,i7,i8,i9,ja,jb,jc,eA,af int32
var jd,je,jf,jg,eB,ag,jh,aX,aY,eC,ji,eD,bH,aZ,jj,eE int32
var jk,jl,jm,jn,jo,eF,k,l,bI,bJ,a0,eG,eH,j,eI,jp int32
var eJ,eK,jq,eL,jr,eM,js,eN,jt,eO,ju,eP,jv,eQ,jw,eR int32
var eS,eT,ah,eU,jx,eV,jy,eW,G,eX,eY,eZ,bK,jz,jA,jB int32
var v,g,e0,jC,jD,e1,jE,jF,e2,jG,a1,jH,jI,jJ,jK,jL int32
var jM,bL,B,e3,jN,jO,jP,jQ,bM,jR,ai,jS,e4,jT,e5,e6 int32
var jU,e7,bN,jV,C,jW,jX,bO,jY,jZ,j0,j1,j2,e8,j3,bP int32
var j4,e9,j5,j6,fa,j7,j8,j9,q,ka,kb,kc,kd,ke,kf,kg int32
var kh,fb,ki,kj,kk,kl,km,kn int32
var fc,ko,kp,r,aj,H,fd,ak,kq,kr,ks,kt,ku,fe,I,J int64
var K,kv,kw,ff,kx,ky,fg,kz,kA,fh,kB,kC,fi,kD,kE,fj int64
var kF,kG,kH,kI,kJ,kK,kL,fk,fl,fm,fn,kM,kN,fo,kO,kP int64
var fp,fq,fr,fs,kQ,ft,fu,kR,fv,fw,fx,fy,kS,kT,fz,kU int64
var kV,kW,fA,kX,fB,a2,a3,a4,kY,fC,kZ,fD,k0,k1,fE,k2 int64
var k3,fF,k4,k5,k6,k7,k8,k9,la,lb,lc,ld,le,fG,L,N int64
var O,lf,lg,fH,lh,li,fI,lj,lk,fJ,ll,lm,fK,ln,lo,fL int64
var lp,lq,lr,ls,lt,lu,lv,lw,lx,fM,fN,a5,a6,a7,fO,fP int64
var fQ,fR,fS,fT,ly,fU,fV,fW,fX,lz,fY,lA,lB,lC,lD int64
D=l2
a8=0
fZ=m.G0
f0=m.G4
if fZ-f0<65536{goto H
}
f1=m.G0
c=f1-160
m.G0=c
*_i32(a,uint32(c)+152)=0
d= *_i32(a,uint32(l0))
if 101<=uint32(D){goto I
}
b= *_i32(a,uint32(l0)+12)
f2=int32(*_u16(a,uint32(d)+298))
if uint32(f2)<uint32(D){goto J
}
K: *_i32(a,uint32(l0)+20)=l1
fc=65536
f3=int32(*_u8(a,uint32(l0)+16))
if f3&1==0{goto L
}
r=fc
aj=fc
M:f5= *_i32(a,uint32(d)+128)
al= *_i32(a,uint32(f5)+52)
if al!=0{goto N
}
bU=c+112
bV=0
am= *_i32(a,uint32(d)+816)
if uint32(l1)<uint32(am){goto O
}
be=bV
b8=bV
P:b9=b8-be
ca=be
Q: *_i32(a,uint32(bU))=b9
cb=ca
R:cc= *_i32(a,uint32(c)+112)
*_i32(a,uint32(l0)+28)=cc
bf=cc
bg=cb
S:if bf==0{goto i
}
cd= *_i32(a,uint32(d)+776)
if cd!=0{goto p
}
gh= *_i32(a,uint32(d)+128)
gi= *_i32(a,uint32(gh)+52)
if gi!=0{goto p
}
*_i32(a,uint32(c)+152)=8
b:kg= *_i32(a,uint32(d)+104)
*_i32(a,uint32(l0)+24)=kg
if al==0{goto q
}
kh= *_i32(a,uint32(d)+128)
fb= *_i32(a,uint32(kh)+52)
ki= *_i32(a,uint32(fb)+4)
kj= *_i32(a,uint32(fb))
kk= *_i32(a,uint32(kj)+4)
m.T0[kk].(func(*base.Module,int32,int32))(m,ki,c+104)
a=m.M
kl=m.ExcPending
if kl!=0{goto a
}
q:kn= *_i32(a,uint32(c)+152)
m.G0=c+160
return kn
H:base.Wasm_trap_unreachable()
for{}
r:km= *_i32(a,uint32(d)+104)
*_i32(a,uint32(l0)+24)=km
goto q
I: *_i32(a,uint32(c)+152)=21
goto r
J: *_u16(a,uint32(d)+298)=uint16(D)
goto K
L:f4= *_i32(a,uint32(l0)+4)
bQ= *_i32(a,uint32(f4)+44)
ko=int64(*_i32(a,uint32(bQ)+8))
kp=int64(*_i32(a,uint32(bQ)+4))
r=kp
aj=ko
goto M
N:f6= *_i32(a,uint32(al)+4)
f7= *_i32(a,uint32(al))
f8= *_i32(a,uint32(f7))
bR=m.T0[f8].(func(*base.Module,int32,int32,int32)int32)(m,f6,l1,c+104)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
*_i32(a,uint32(c)+152)=bR
if bR!=0{goto r
}
bS= *_i32(a,uint32(c)+108)
*_i32(a,uint32(l0)+28)=bS
H=0
*_i64(a,uint32(c)+112)=H
*_i64(a,uint32(c)+120)=H
*_i64(a,uint32(c)+128)=H
*_i64(a,uint32(c)+136)=H
*_i64(a,uint32(c)+144)=H
P=c+112
ga= *_i32(a,uint32(c)+104)
bT=0
*_i32(a,uint32(P)+32)=bT
*_i32(a,uint32(P)+8)=bT
*_i32(a,uint32(P)+4)=bS
*_i32(a,uint32(P))=ga
*_i64(a,uint32(P)+20)=H
*_i32(a,uint32(l0)+24)=c+112
gb= *_i32(a,uint32(l0)+28)
bf=gb
bg=a8
goto S
a:return 0
O:bW= *_i32(a,uint32(d)+820)
gc=int32(*_u16(a,uint32(d)+210))
if gc!=0{goto T
}
b1=1
b2=l1<<(uint(b1)%32)
an=bW+b2
gd=int32(*_u8(a,uint32(an)))
ge=int32(*_u8(a,uint32(an)+1))
b3=gd<<8|ge
if uint32(b2+4)<=uint32(am<<(uint(b1)%32)){goto U
}
b4=b3
V:b5=1
Q=b3<<(uint(b5)%32)
ao=b4<<(uint(b5)%32)
s:ap= *_i32(a,uint32(d)+772)
if uint32(ap)<uint32(Q){goto W
}
if uint32(ap)<uint32(ao){goto X
}
bd=ao
Y:if uint32(bd)<uint32(Q){goto Z
}
b7=bd
aa:be=Q
b8=b7
goto P
T:bX=2
bY=l1<<(uint(bX)%32)
bZ=bW+bY
a9= *_i32(a,uint32(bZ))
ba=8
bb=int32(uint32((a9^base.I32_rotr(a9,int32(16)))&-16711936)>>(uint(ba)%32))^base.I32_rotr(a9,ba)
if!(uint32(am<<(uint(bX)%32))<uint32(bY+ba)){bc= *_i32(a,uint32(bZ)+4)
b0=8
Q=bb
ao=int32(uint32((bc^base.I32_rotr(bc,int32(16)))&-16711936)>>(uint(b0)%32))^base.I32_rotr(bc,b0)
goto s
}
Q=bb
ao=bb
goto s
U:gf=int32(*_u8(a,uint32(an)+3))
gg=int32(*_u8(a,uint32(an)+2))
b4=gf|gg<<8
goto V
W:b6=0
*_i32(a,uint32(bU))=b6
cb=b6
goto R
X:if l1!=am-2{b9=0
ca=0
goto Q
}
bd=ap
goto Y
Z:b7=ap
goto aa
t:h= *_i32(a,uint32(l0))
cf= *_i32(a,uint32(l0)+24)
R=0
*_u16(a,uint32(c)+64)=uint16(R)
*_u16(a,uint32(c))=uint16(R)
*_u16(a,uint32(c)+44)=uint16(R)
*_u16(a,uint32(c)+158)=uint16(R)
gu= *_i32(a,uint32(cf)+8)
gv= *_i32(a,uint32(h)+580)
gw= *_i32(a,uint32(gv)+168)
m.T0[gw].(func(*base.Module,int32,int32,int32,int32,int32))(m,h,R,l1,c- -64,c+44)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
gy=int32(*_u8(a,uint32(h)+305))
if gy!=0{goto ab
}
cg= *_i32(a,uint32(l0)+48)
gC=int32(*_u16(a,uint32(h)+388))
if gC!=65535{goto ac
}
ck=int32(*_i16(a,uint32(h)+220))
gG=ck-cg
*_u16(a,uint32(c))=uint16(gG)
gH=int32(*_i16(a,uint32(h)+222))
cl=ck-gH
cm=cl>>31
gI=cl^cm-cm
*_u16(a,uint32(c)+158)=uint16(gI)
u:cn=Fn30803(m,cf,gu)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
if cn!=0{goto ad
}
aq=int32(*_i16(a,uint32(c)+64))
*_i32(a,uint32(l0)+52)=aq
S=int32(*_u16(a,uint32(c)+44))
*_i32(a,uint32(l0)+56)=S
bh=int32(*_i16(a,uint32(c)))
*_i32(a,uint32(l0)+152)=bh
bi=int32(*_u16(a,uint32(c)+158))
*_i32(a,uint32(l0)+156)=bi
gK= *_i32(a,uint32(h)+128)
gL= *_i32(a,uint32(gK)+52)
if gL!=0{goto v
}
gM=int32(*_u8(a,uint32(l0)+64))
if gM!=0{goto v
}
*_i32(a,uint32(l0)+60)=S
gN=1
*_u8(a,uint32(l0)+64)=uint8(gN)
v: *_i32(a,uint32(c)+152)=0
if l3!=0{goto b
}
bj= *_i32(a,uint32(l0))
gO= *_i32(a,uint32(bj)+128)
bk= *_i32(a,uint32(gO)+52)
if bk==0{bm=bj
bn=aq
as=S
bo=bh
bp=bi
goto w
}
gP= *_i32(a,uint32(bk))
co= *_i32(a,uint32(gP)+8)
if co==0{bm=bj
bn=aq
as=S
bo=bh
bp=bi
goto w
}
ar=0
*_i32(a,uint32(c)+76)=ar
*_i32(a,uint32(c)+72)=S
*_i32(a,uint32(c)+68)=ar
*_i32(a,uint32(c)+64)=aq
gQ= *_i32(a,uint32(bk)+4)
gR=m.T0[co].(func(*base.Module,int32,int32,int32,int32)int32)(m,gQ,l1,ar,c- -64)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
if gR!=0{goto ae
}
*_i64(a,uint32(l0)+152)=0
bl=int32(*_u16(a,uint32(c)+72))
*_i32(a,uint32(l0)+56)=bl
cp=int32(*_i16(a,uint32(c)+64))
*_i32(a,uint32(l0)+52)=cp
gX=int32(*_u8(a,uint32(l0)+64))
if gX==0{goto af
}
ag:cq=cp
cr=bl
cs=ar
ct=0
ah:gZ= *_i32(a,uint32(l0))
bm=gZ
bn=cq
as=cr
bo=ct
bp=cs
w:at=0
*_i32(a,uint32(l0)+160)=at
*_i32(a,uint32(l0)+80)=at
*_i32(a,uint32(l0)+72)=at
*_i32(a,uint32(l0)+168)=at
g0= *_i32(a,uint32(l0)+36)
cu=g0-bn
*_i32(a,uint32(l0)+68)=cu
g1= *_i32(a,uint32(l0)+48)
cv=bo+g1
*_i32(a,uint32(l0)+164)=cv
*_i32(a,uint32(l0)+76)=cu+as
*_i32(a,uint32(l0)+172)=cv-bp
g2= *_i32(a,uint32(bm)+96)
g3= *_i32(a,uint32(g2)+56)
if g3!=40{goto j
}
cw= *_i32(a,uint32(l0)+140)
if cw==0{goto j
}
g4= *_i32(a,uint32(cw)+520)
if uint32(g4-2)<3{goto j
}
cx=base.I32_div_s(as,int32(2))
*_i32(a,uint32(l0)+168)=cx
*_i32(a,uint32(l0)+160)=cx
j:cy= *_i32(a,uint32(l0)+28)
if cy!=0{goto ai
}
aj:g6=int32(*_u16(a,uint32(d)+6))
if g6&32767==0{goto ak
}
al:ak=0
*_i64(a,uint32(c)+52)=ak
*_i32(a,uint32(c)+44)=0
*_i64(a,uint32(c)+24)=ak
*_i64(a,uint32(c)+16)=ak
*_i64(a,uint32(c)+8)=ak
*_i64(a,uint32(c))=ak
kq= *_i64(a,uint32(l0)+68)
*_i64(a,uint32(c)+64)=kq
kr= *_i64(a,uint32(l0)+76)
*_i64(a,uint32(c)+72)=kr
ks= *_i64(a,uint32(l0)+160)
*_i64(a,uint32(c)+80)=ks
kt= *_i64(a,uint32(l0)+168)
*_i64(a,uint32(c)+88)=kt
*_i32(a,uint32(c)+48)=c- -64
cz=Fn30946(m,l0,c+44,c)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
*_i32(a,uint32(c)+152)=cz
if cz!=0{goto b
}
am:g9=int32(*_u8(a,uint32(l0)+16))
if g9&1==0{goto an
}
ao: *_i32(a,uint32(c)+152)=0
goto b
i:fd=0
*_i64(a,uint32(l0)+44)=fd
*_i64(a,uint32(l0)+36)=fd
goto t
p:gj= *_i32(a,uint32(d)+560)
ce=m.T0[gj].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,cd+bg,bf)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
*_i32(a,uint32(c)+152)=ce
if ce!=0{goto b
}
gl= *_i32(a,uint32(d)+568)
gm=m.T0[gl].(func(*base.Module,int32)int32)(m,l0)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
*_i32(a,uint32(c)+152)=gm
gp= *_i32(a,uint32(d)+564)
m.T0[gp].(func(*base.Module,int32))(m,l0)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
gr= *_i32(a,uint32(c)+152)
if gr!=0{goto b
}
gs= *_i32(a,uint32(l0)+28)
if gs==0{goto i
}
gt=int32(*_u16(a,uint32(l0)+32))
if gt!=0{goto t
}
goto i
ab:gz= *_i32(a,uint32(h)+580)
gA= *_i32(a,uint32(gz)+168)
m.T0[gA].(func(*base.Module,int32,int32,int32,int32,int32))(m,h,1,l1,c,c+158)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
goto u
ac:ch=int32(*_i16(a,uint32(h)+458))
gD=ch-cg
*_u16(a,uint32(c))=uint16(gD)
gE=int32(*_i16(a,uint32(h)+460))
ci=ch-gE
cj=ci>>31
gF=ci^cj-cj
*_u16(a,uint32(c)+158)=uint16(gF)
goto u
ad: *_i32(a,uint32(c)+152)=cn
goto b
ae:gT= *_i32(a,uint32(l0)+156)
gU= *_i32(a,uint32(l0)+56)
gV= *_i32(a,uint32(l0)+52)
gW= *_i32(a,uint32(l0)+152)
cq=gV
cr=gU
cs=gT
ct=gW
goto ah
af: *_i32(a,uint32(l0)+60)=bl
gY=1
*_u8(a,uint32(l0)+64)=uint8(gY)
goto ag
ap:ha= *_i32(a,uint32(d)+776)
cA=10
hb= *_i32(a,uint32(d)+560)
cB=m.T0[hb].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,bg+ha+cA,cy-cA)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
*_i32(a,uint32(c)+152)=cB
if cB!=0{goto b
}
cC=int32(*_i16(a,uint32(l0)+32))
if 0<cC{goto aq
}
if 0<=cC{goto e
}
hU=65535
*_u16(a,uint32(l0)+32)=uint16(hU)
aI= *_i32(a,uint32(l0)+184)
if D==0{E=aI
goto k
}
if aI==0{E=aI
goto k
}
dj=aI
bv=D-1
ar:aJ= *_i32(a,uint32(dj)+4)
if aJ==0{E=aJ
goto k
}
if bv!=0{dj=aJ
bv=bv-1
goto ar
}
E=aJ
k:t=l0+184
n= *_i32(a,uint32(d)+100)
if E!=0{goto as
}
if t==0{goto x
}
do= *_i32(a,uint32(t))
if do==0{goto x
}
aL=do
at:hW= *_i32(a,uint32(aL)+8)
if l1==hW{goto au
}
dp= *_i32(a,uint32(aL)+4)
if dp!=0{aL=dp
goto at
}
x:dq=0
av:if dq!=0{goto y
}
w=Fn30775(m,n,12,c+152)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
hY= *_i32(a,uint32(c)+152)
if hY!=0{goto e
}
*_i32(a,uint32(w)+8)=l1
if t==0{goto l
}
if w==0{goto l
}
*_i32(a,uint32(w)+4)=0
bx= *_i32(a,uint32(t)+4)
*_i32(a,uint32(w))=bx
if bx!=0{goto aw
}
*_i32(a,uint32(t))=w
ax: *_i32(a,uint32(t)+4)=w
l:dr=int32(*_u16(a,uint32(b)+20))
x=int32(*_u16(a,uint32(b)+22))
hZ= *_i32(a,uint32(d)+576)
ds=m.T0[hZ].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
*_i32(a,uint32(c)+152)=ds
if ds!=0{goto e
}
h1= *_i32(a,uint32(l0)+144)
h2= *_i32(a,uint32(d)+564)
m.T0[h2].(func(*base.Module,int32))(m,l0)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
h4=int32(*_u16(a,uint32(d)+6))
if h4&32767==0{goto ay
}
az:U=0
*_i32(a,uint32(c)+80)=U
f=int32(*_u16(a,uint32(b)+84))
dt=f+4
o=Fn30786(m,n,8,U,dt,U,c+152)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
*_i32(a,uint32(c)+68)=o
aM=0
h7= *_i32(a,uint32(c)+152)
if h7!=0{y=aM
z=U
A=aM
goto d
}
du=0
p=Fn30786(m,n,1,du,f,du,c+152)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
*_i32(a,uint32(c)+72)=p
h9= *_i32(a,uint32(c)+152)
if h9!=0{y=p
z=U
A=aM
goto d
}
dv=0
u=Fn30786(m,n,2,dv,f,dv,c+152)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
*_i32(a,uint32(c)+76)=u
ib= *_i32(a,uint32(c)+152)
if ib!=0{y=p
z=u
A=aM
goto d
}
dw=0
V=Fn30786(m,n,8,dw,dt,dw,c+152)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
id= *_i32(a,uint32(c)+152)
if id!=0{y=p
z=u
A=V
goto d
}
*_u16(a,uint32(c)+64)=uint16(f)
*_u16(a,uint32(c)+66)=uint16(f)
if f!=0{goto aA
}
aR=a8
aB:Y=3
la= *_i64(a,uint32(l0)+68)
*_i64(a,uint32(o+f<<(uint(Y)%32)))=la
bz=65535
lb= *_i64(a,uint32(l0)+76)
*_i64(a,uint32(o+(aR+1)&bz<<(uint(Y)%32)))=lb
lc= *_i64(a,uint32(l0)+160)
*_i64(a,uint32(o+(aR+2)&bz<<(uint(Y)%32)))=lc
ld= *_i64(a,uint32(l0)+168)
*_i64(a,uint32(o+(aR+Y)&bz<<(uint(Y)%32)))=ld
dF=Fn30946(m,l0,c- -64,V)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
*_i32(a,uint32(c)+152)=dF
if dF!=0{y=p
z=u
A=V
goto d
}
if f==0{y=p
z=u
A=V
goto d
}
ih= *_i32(a,uint32(b)+88)
dG=f
aS=o
Z=ih+12
aC:ii=int32(*_u8(a,uint32(Z-8)))
if ii&2!=0{goto aD
}
aE:dI=dG-1
if dI!=0{dG=dI
aS=aS+8
Z=Z+32
goto aC
}
y=p
z=u
A=V
d:Fn30730(m,n,o)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
Fn30730(m,n,y)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
Fn30730(m,n,z)
a=m.M
in=m.ExcPending
if in!=0{goto a
}
Fn30730(m,n,A)
a=m.M
io=m.ExcPending
if io!=0{goto a
}
ip= *_i32(a,uint32(c)+152)
if ip!=0{goto b
}
aF:dJ= *_i32(a,uint32(l0)+16)
if dJ&1==0{goto aG
}
aH:if dJ&1024!=0{goto aI
}
iE= *_i32(a,uint32(l0)+28)
iF= *_i32(a,uint32(l0)+24)
iG= *_i32(a,uint32(b)+48)
d1= *_i32(a,uint32(b)+84)
d2=0
if b!=0{goto aJ
}
aK:if d1==0{goto aL
}
aV=iG<<5
ek=d1
aM:aa=int32(*_u16(a,uint32(b)+22))
iU= *_i32(a,uint32(l0)+156)
iV= *_i32(a,uint32(l0)+60)
lq= *_i64(a,uint32(l0)+168)
lr= *_i64(a,uint32(l0)+160)
ls= *_i64(a,uint32(l0)+76)
lt= *_i64(a,uint32(l0)+68)
iW= *_i32(a,uint32(b)+52)
iX= *_i32(a,uint32(iW+aV))
el=Fn30884(m,l0,iX,D+1,0)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
*_i32(a,uint32(c)+152)=el
if el!=0{goto b
}
em= *_i32(a,uint32(b)+52)
i=em+aV
iZ=int32(*_u8(a,uint32(i+5)))
if iZ&2==0{goto aN
}
aO:en=int32(*_u16(a,uint32(b)+22))
if aa!=en{goto aP
}
aQ:eX=aV+32
eY=ek-1
if eY!=0{aV=eX
ek=eY
goto aM
}
eZ=base.B2i32(uint32(x)<uint32(en))
bK=eX+em-32
aR: *_i32(a,uint32(l0)+144)=h1
*_i32(a,uint32(l0)+28)=iE
*_i32(a,uint32(l0)+24)=iF
if bK==0{goto m
}
jz= *_i32(a,uint32(l0)+16)
if jz&2!=0{goto m
}
jA=int32(*_u8(a,uint32(bK)+5))
if jA&eZ&1==0{goto m
}
jB=m.G0
v=jB-16
m.G0=v
g= *_i32(a,uint32(l0)+12)
e0=int32(*_u16(a,uint32(g)+22))
jC=int32(*_u16(a,uint32(g)+58))
jD= *_i32(a,uint32(g)+4)
if uint32(jD)<uint32(e0+jC+4){goto aS
}
e2=e0
aT:jG= *_i32(a,uint32(g)+24)
a1=3
lA= *_i64(a,uint32(l0)+68)
*_i64(a,uint32(jG+e2<<(uint(a1)%32)))=lA
jH= *_i32(a,uint32(g)+24)
jI=int32(*_u16(a,uint32(g)+22))
lB= *_i64(a,uint32(l0)+76)
*_i64(a,uint32(jH+jI<<(uint(a1)%32))+8)=lB
jJ= *_i32(a,uint32(g)+24)
jK=int32(*_u16(a,uint32(g)+22))
lC= *_i64(a,uint32(l0)+160)
*_i64(a,uint32(jJ+jK<<(uint(a1)%32))+16)=lC
jL= *_i32(a,uint32(g)+24)
jM=int32(*_u16(a,uint32(g)+22))
lD= *_i64(a,uint32(l0)+168)
*_i64(a,uint32(jL+jM<<(uint(a1)%32))+24)=lD
bL= *_i32(a,uint32(l0)+24)
B= *_i32(a,uint32(l0)+140)
e3= *_i32(a,uint32(B)+8)
jN= *_i32(a,uint32(B)+352)
if jN!=0{goto aU
}
aV: *_i32(a,uint32(B)+352)=0
jQ= *_i32(a,uint32(l0)+144)
bM=Fn30803(m,bL,jQ)
a=m.M
jR=m.ExcPending
if jR!=0{goto a
}
*_i32(a,uint32(v)+12)=bM
if bM!=0{q=bM
goto c
}
ai=Fn30802(m,bL,v+12)
a=m.M
jS=m.ExcPending
if jS!=0{goto a
}
e4= *_i32(a,uint32(v)+12)
if e4!=0{q=e4
goto c
}
if ai==0{goto aW
}
jT= *_i32(a,uint32(l0)+28)
if uint32(jT)<uint32(ai){goto aX
}
e5=0
e6=Fn30786(m,e3,1,e5,ai,e5,v+12)
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
*_i32(a,uint32(B)+356)=e6
e7= *_i32(a,uint32(v)+12)
if e7!=0{q=e7
goto c
}
bN=Fn30801(m,bL,e6,ai)
a=m.M
jV=m.ExcPending
if jV!=0{goto a
}
*_i32(a,uint32(v)+12)=bN
if bN!=0{q=bN
goto c
}
*_i32(a,uint32(B)+352)=ai
*_u16(a,uint32(l0)+136)=uint16(x)
C= *_i32(a,uint32(l0)+12)
jW=int32(*_u16(a,uint32(C)+20))
jX=jW-dr
*_u16(a,uint32(l0)+114)=uint16(jX)
bO=x<<3
jY= *_i32(a,uint32(C)+40)
*_i32(a,uint32(l0)+116)=bO+jY
jZ= *_i32(a,uint32(C)+24)
*_i32(a,uint32(l0)+120)=jZ+bO
j0= *_i32(a,uint32(C)+44)
*_i32(a,uint32(l0)+124)=j0+bO
j1= *_i32(a,uint32(C)+28)
*_i32(a,uint32(l0)+128)=j1+x
j2= *_i32(a,uint32(C)+32)
*_i32(a,uint32(l0)+132)=j2+dr<<1
e8=int32(*_u16(a,uint32(C)+22))
j3=e8-x+4
*_u16(a,uint32(l0)+112)=uint16(j3)
if x&65535!=e8{goto aY
}
z:j8=Fn30963(m,l0,1)
a=m.M
j9=m.ExcPending
if j9!=0{goto a
}
q=j8
c:m.G0=v+16
*_i32(a,uint32(c)+152)=q
if q!=0{goto b
}
m:ka= *_i32(a,uint32(b)+48)
if ka==0{goto b
}
kb= *_i32(a,uint32(b)+52)
kc=int32(*_u8(a,uint32(kb)+5))
if kc&4==0{goto b
}
kd= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=kd|64
goto b
ai:g5=int32(*_u16(a,uint32(l0)+32))
if g5!=0{goto ap
}
goto aj
ak:g7=int32(*_u8(a,uint32(d)+9))
if g7&128==0{goto am
}
goto al
an:ku=int64(*_i32(a,uint32(l0)+68))
fe=r*ku
I=63
J=32768
K=16
kv=int64(uint64(fe+fe>>(uint(I)%64)+J)>>(uint(K)%64))
*_u32(a,uint32(l0)+68)=uint32(kv)
kw=int64(*_i32(a,uint32(l0)+76))
ff=r*kw
kx=int64(uint64(ff+ff>>(uint(I)%64)+J)>>(uint(K)%64))
*_u32(a,uint32(l0)+76)=uint32(kx)
ky=int64(*_i32(a,uint32(l0)+160))
fg=r*ky
kz=int64(uint64(fg+fg>>(uint(I)%64)+J)>>(uint(K)%64))
*_u32(a,uint32(l0)+160)=uint32(kz)
kA=int64(*_i32(a,uint32(l0)+164))
fh=aj*kA
kB=int64(uint64(fh+fh>>(uint(I)%64)+J)>>(uint(K)%64))
*_u32(a,uint32(l0)+164)=uint32(kB)
kC=int64(*_i32(a,uint32(l0)+168))
fi=r*kC
kD=int64(uint64(fi+fi>>(uint(I)%64)+J)>>(uint(K)%64))
*_u32(a,uint32(l0)+168)=uint32(kD)
kE=int64(*_i32(a,uint32(l0)+172))
fj=aj*kE
kF=int64(uint64(fj+fj>>(uint(I)%64)+J)>>(uint(K)%64))
*_u32(a,uint32(l0)+172)=uint32(kF)
goto ao
e:ke= *_i32(a,uint32(d)+564)
m.T0[ke].(func(*base.Module,int32))(m,l0)
a=m.M
kf=m.ExcPending
if kf!=0{goto a
}
goto b
aq:hd= *_i32(a,uint32(d)+572)
cD=m.T0[hd].(func(*base.Module,int32)int32)(m,l0)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
*_i32(a,uint32(c)+152)=cD
if cD!=0{goto e
}
hf= *_i32(a,uint32(d)+564)
m.T0[hf].(func(*base.Module,int32))(m,l0)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
au=0
hh=m.G0
s=hh-16
m.G0=s
hi= *_i32(a,uint32(l0))
cE= *_i32(a,uint32(hi)+100)
e= *_i32(a,uint32(l0)+12)
hj= *_i32(a,uint32(e)+60)
av=int32(*_u16(a,uint32(e)+58))
aw=av<<3
kG= *_i64(a,uint32(l0)+68)
*_i64(a,uint32(hj+aw))=kG
hk= *_i32(a,uint32(e)+60)
kH= *_i64(a,uint32(l0)+76)
*_i64(a,uint32(hk+aw)+8)=kH
hl= *_i32(a,uint32(e)+60)
kI= *_i64(a,uint32(l0)+160)
*_i64(a,uint32(hl+aw)+16)=kI
hm= *_i32(a,uint32(e)+60)
kJ= *_i64(a,uint32(l0)+168)
*_i64(a,uint32(hm+aw)+24)=kJ
*_i32(a,uint32(s)+12)=au
cF=av+4
cG= *_i32(a,uint32(l0))
hn=int32(*_u16(a,uint32(cG)+6))
if hn&32767==au{goto aZ
}
a0:cH=0
ax=Fn30786(m,cE,8,cH,cF,cH,s+12)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
hq= *_i32(a,uint32(s)+12)
if hq!=0{aG=ax
goto n
}
cI=Fn30946(m,l0,e+56,ax)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
*_i32(a,uint32(s)+12)=cI
if cI!=0{aG=ax
goto n
}
ay=ax
a1:cJ= *_i32(a,uint32(l0)+16)
if cJ&2==0{goto a2
}
bq=cJ
a3:az= *_i32(a,uint32(e)+60)
aA= *_i32(a,uint32(l0))
if bq&1!=0{aF=au
br=a8
goto A
}
cO=az+cF<<3
hx= *_i32(a,uint32(l0)+4)
cP= *_i32(a,uint32(hx)+44)
aB= *_i32(a,uint32(cP)+8)
aC= *_i32(a,uint32(cP)+4)
hy=int32(*_u16(a,uint32(aA)+6))
if hy&32767!=0{goto B
}
hz=int32(*_u8(a,uint32(aA)+9))
if hz&128!=0{goto B
}
T=az
a4:kL=int64(*_i32(a,uint32(T)))
fk=kL*base.I64_extend_i32_s(aC)
fl=63
fm=32768
fn=16
kM=int64(uint64(fk+fk>>(uint(fl)%64)+fm)>>(uint(fn)%64))
*_u32(a,uint32(T))=uint32(kM)
cQ=T+4
kN=int64(*_i32(a,uint32(cQ)))
fo=kN*base.I64_extend_i32_s(aB)
kO=int64(uint64(fo+fo>>(uint(fl)%64)+fm)>>(uint(fn)%64))
*_u32(a,uint32(cQ))=uint32(kO)
cR=T+8
if uint32(cR)<uint32(cO){T=cR
goto a4
}
aF=aC
br=aB
A:bs=bq&2
if bs!=0{goto C
}
cX= *_i32(a,uint32(aA)+788)
if cX&2==0{goto C
}
fu=base.I64_extend_i32_s(aF)
kR=int64(*_i32(a,uint32(l0)+68))
fv=fu*kR
fw=63
fx=32768
fy=16
kS=int64(uint64(fv+fv>>(uint(fw)%64)+fx)>>(uint(fy)%64))
*_u32(a,uint32(l0)+68)=uint32(kS)
kT=int64(*_i32(a,uint32(l0)+76))
fz=kT*fu
kU=int64(uint64(fz+fz>>(uint(fw)%64)+fx)>>(uint(fy)%64))
*_u32(a,uint32(l0)+76)=uint32(kU)
cZ=cX
a5:if bs!=0{goto D
}
if cZ&16==0{goto D
}
fA=base.I64_extend_i32_s(aF)
kX=int64(*_i32(a,uint32(l0)+160))
fB=fA*kX
a2=63
a3=32768
a4=16
kY=int64(uint64(fB+fB>>(uint(a2)%64)+a3)>>(uint(a4)%64))
*_u32(a,uint32(l0)+160)=uint32(kY)
fC=base.I64_extend_i32_s(br)
kZ=int64(*_i32(a,uint32(l0)+164))
fD=fC*kZ
k0=int64(uint64(fD+fD>>(uint(a2)%64)+a3)>>(uint(a4)%64))
*_u32(a,uint32(l0)+164)=uint32(k0)
k1=int64(*_i32(a,uint32(l0)+168))
fE=k1*fA
k2=int64(uint64(fE+fE>>(uint(a2)%64)+a3)>>(uint(a4)%64))
*_u32(a,uint32(l0)+168)=uint32(k2)
k3=int64(*_i32(a,uint32(l0)+172))
fF=k3*fC
k4=int64(uint64(fF+fF>>(uint(a2)%64)+a3)>>(uint(a4)%64))
*_u32(a,uint32(l0)+172)=uint32(k4)
a6:hE=Fn30963(m,l0,0)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
*_i32(a,uint32(s)+12)=hE
aG=ay
n:Fn30730(m,cE,aG)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
c1= *_i32(a,uint32(s)+12)
m.G0=s+16
*_i32(a,uint32(c)+152)=c1
if c1!=0{goto b
}
c2=0
if b!=0{goto a7
}
a8:goto b
aZ:ho=int32(*_u8(a,uint32(cG)+9))
if ho&128==0{ay=au
goto a1
}
goto a0
a2:hs=0
*_u16(a,uint32(l0)+136)=uint16(hs)
ht=int32(*_u16(a,uint32(e)+56))
*_u16(a,uint32(l0)+114)=uint16(ht)
hu= *_i32(a,uint32(e)+76)
*_i32(a,uint32(l0)+116)=hu
cK= *_i32(a,uint32(e)+60)
*_i32(a,uint32(l0)+120)=cK
cL= *_i32(a,uint32(e)+80)
*_i32(a,uint32(l0)+124)=cL
kK= *_i64(a,uint32(e)+64)
*_i64(a,uint32(l0)+128)=kK
hv=int32(*_u16(a,uint32(e)+58))
cM=hv+4
*_u16(a,uint32(l0)+112)=uint16(cM)
cN=cM&65535<<3
if cN!=0{goto a9
}
ba:hw= *_i32(a,uint32(l0)+16)
bq=hw
goto a3
a9:base.MemoryCopy(m,cL,cK,cN)
goto ba
B:aD=ay
aE=az
bb:kP=int64(*_i32(a,uint32(aD)))
fp=kP*base.I64_extend_i32_s(aC)
fq=63
fr=32768
fs=16
cS=32
cT=6
*_i32(a,uint32(aE))=(base.I32_wrap_i64(int64(uint64(fp+fp>>(uint(fq)%64)+fr)>>(uint(fs)%64)))+cS)>>(uint(cT)%32)
cU=4
kQ=int64(*_i32(a,uint32(aD+cU)))
ft=kQ*base.I64_extend_i32_s(aB)
*_i32(a,uint32(aE+cU))=(base.I32_wrap_i64(int64(uint64(ft+ft>>(uint(fq)%64)+fr)>>(uint(fs)%64)))+cS)>>(uint(cT)%32)
cV=8
cW=aE+cV
if uint32(cW)<uint32(cO){aD=aD+cV
aE=cW
goto bb
}
aF=aC
br=aB
goto A
C:cY=av<<3
kV= *_i64(a,uint32(az+cY))
*_i64(a,uint32(l0)+68)=kV
hA= *_i32(a,uint32(e)+60)
kW= *_i64(a,uint32(hA+cY)+8)
*_i64(a,uint32(l0)+76)=kW
hB= *_i32(a,uint32(aA)+788)
cZ=hB
goto a5
D:c0=av<<3
hC= *_i32(a,uint32(e)+60)
k5= *_i64(a,uint32(c0+hC)+16)
*_i64(a,uint32(l0)+160)=k5
hD= *_i32(a,uint32(e)+60)
k6= *_i64(a,uint32(hD+c0)+24)
*_i64(a,uint32(l0)+168)=k6
if bs!=0{aG=ay
goto n
}
goto a6
a7:hH=int32(*_u16(a,uint32(b)+56))
if hH!=0{goto bc
}
c6=c2
bd:hM= *_i32(a,uint32(b)+84)
bt=0
*_i32(a,uint32(b)+84)=bt
hN=int32(*_u16(a,uint32(b)+58))
*_i32(a,uint32(b)+56)=bt
hO=int32(*_u16(a,uint32(b)+22))
c7=hN+hO
*_u16(a,uint32(b)+22)=uint16(c7)
hP=int32(*_u16(a,uint32(b)+20))
c8=hP+c6
*_u16(a,uint32(b)+20)=uint16(c8)
hQ= *_i32(a,uint32(b)+48)
c9=hM+hQ
*_i32(a,uint32(b)+48)=c9
da= *_i32(a,uint32(b)+28)
db=c7&65535
if da!=0{goto be
}
dc=bt
bf: *_i32(a,uint32(b)+64)=dc
dd= *_i32(a,uint32(b)+24)
bu=db<<3
if dd!=0{goto bg
}
de=0
bh: *_i32(a,uint32(b)+60)=de
df= *_i32(a,uint32(b)+32)
if df!=0{goto bi
}
dg=0
bj: *_i32(a,uint32(b)+68)=dg
hR=int32(*_u8(a,uint32(b)+16))
if hR!=0{goto bk
}
bl:dh= *_i32(a,uint32(b)+52)
if dh!=0{goto bm
}
di=0
bn: *_i32(a,uint32(b)+88)=di
goto a8
bc:hI= *_i32(a,uint32(b)+68)
aH=hI
c3=c2
bo:hJ=int32(*_u16(a,uint32(aH)))
hK=int32(*_u16(a,uint32(b)+22))
hL=hJ+hK
*_u16(a,uint32(aH))=uint16(hL)
c4=c3+1
c5=int32(*_u16(a,uint32(b)+56))
if uint32(c4)<uint32(c5){aH=aH+2
c3=c4
goto bo
}
c6=c5
goto bd
be:dc=da+db
goto bf
bg:de=dd+bu
goto bh
bi:dg=df+c8&65535<<1
goto bj
bk:hS= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+76)=hS+bu
hT= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+80)=hT+bu
goto bl
bm:di=dh+c9<<5
goto bn
y: *_i32(a,uint32(c)+152)=21
goto e
as:bw=E
bp: *_i32(a,uint32(bw)+8)= -1
dk= *_i32(a,uint32(bw)+4)
if dk!=0{bw=dk
goto bp
}
if t==0{goto E
}
dl= *_i32(a,uint32(t))
if dl==0{goto E
}
aK=dl
bq:hV= *_i32(a,uint32(aK)+8)
if l1==hV{goto br
}
dm= *_i32(a,uint32(aK)+4)
if dm!=0{aK=dm
goto bq
}
E:dn=0
bs:if dn!=0{goto y
}
*_i32(a,uint32(E)+8)=l1
goto l
br:dn=aK
goto bs
au:dq=aL
goto av
aw: *_i32(a,uint32(bx)+4)=w
goto ax
ay:h5=int32(*_u8(a,uint32(d)+9))
if h5&128==0{goto aF
}
goto az
aA:dx= *_i32(a,uint32(b)+88)
dy=0
if f!=1{goto bt
}
dD=dx
X=dy
bu:k9= *_i64(a,uint32(dD)+8)
*_i64(a,uint32(o+X<<3))=k9
dE=1
*_u8(a,uint32(p+X))=uint8(dE)
*_u16(a,uint32(u+X<<(uint(dE)%32)))=uint16(X)
bv:aR=f
goto aB
bt:aN=dx
W=dy
aO=o
aP=u
bw:dz=8
k7= *_i64(a,uint32(aN+dz))
*_i64(a,uint32(aO))=k7
dA=p+W
aQ=1
*_u8(a,uint32(dA))=uint8(aQ)
*_u16(a,uint32(aP))=uint16(W)
k8= *_i64(a,uint32(aN+40))
*_i64(a,uint32(aO+dz))=k8
*_u8(a,uint32(dA+aQ))=uint8(aQ)
dB=2
ie=W+aQ
*_u16(a,uint32(aP+dB))=uint16(ie)
dC=aN- -64
by=W+dB
if by!=f&65534{aN=dC
W=by
aO=aO+16
aP=aP+4
goto bw
}
if f&1==0{goto bv
}
dD=dC
X=by
goto bu
aD:dH=4
ij=int32(*_i16(a,uint32(aS)))
*_i32(a,uint32(Z-dH))=ij
ik=int32(*_i16(a,uint32(aS+dH)))
*_i32(a,uint32(Z))=ik
goto aE
aG:le=int64(*_i32(a,uint32(l0)+68))
fG=r*le
L=63
N=32768
O=16
lf=int64(uint64(fG+fG>>(uint(L)%64)+N)>>(uint(O)%64))
*_u32(a,uint32(l0)+68)=uint32(lf)
lg=int64(*_i32(a,uint32(l0)+76))
fH=r*lg
lh=int64(uint64(fH+fH>>(uint(L)%64)+N)>>(uint(O)%64))
*_u32(a,uint32(l0)+76)=uint32(lh)
li=int64(*_i32(a,uint32(l0)+160))
fI=r*li
lj=int64(uint64(fI+fI>>(uint(L)%64)+N)>>(uint(O)%64))
*_u32(a,uint32(l0)+160)=uint32(lj)
lk=int64(*_i32(a,uint32(l0)+164))
fJ=aj*lk
ll=int64(uint64(fJ+fJ>>(uint(L)%64)+N)>>(uint(O)%64))
*_u32(a,uint32(l0)+164)=uint32(ll)
lm=int64(*_i32(a,uint32(l0)+168))
fK=r*lm
ln=int64(uint64(fK+fK>>(uint(L)%64)+N)>>(uint(O)%64))
*_u32(a,uint32(l0)+168)=uint32(ln)
lo=int64(*_i32(a,uint32(l0)+172))
fL=aj*lo
lp=int64(uint64(fL+fL>>(uint(L)%64)+N)>>(uint(O)%64))
*_u32(a,uint32(l0)+172)=uint32(lp)
goto aH
aI:dK=0
if b!=0{goto bx
}
by:iD= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(iD)+72)=1668246896
goto b
bx:iq=int32(*_u16(a,uint32(b)+56))
if iq!=0{goto bz
}
dO=dK
bA:iv= *_i32(a,uint32(b)+84)
bA=0
*_i32(a,uint32(b)+84)=bA
iw=int32(*_u16(a,uint32(b)+58))
*_i32(a,uint32(b)+56)=bA
ix=int32(*_u16(a,uint32(b)+22))
dP=iw+ix
*_u16(a,uint32(b)+22)=uint16(dP)
iy=int32(*_u16(a,uint32(b)+20))
dQ=iy+dO
*_u16(a,uint32(b)+20)=uint16(dQ)
iz= *_i32(a,uint32(b)+48)
dR=iv+iz
*_i32(a,uint32(b)+48)=dR
dS= *_i32(a,uint32(b)+28)
dT=dP&65535
if dS!=0{goto bB
}
dU=bA
bC: *_i32(a,uint32(b)+64)=dU
dV= *_i32(a,uint32(b)+24)
bB=dT<<3
if dV!=0{goto bD
}
dW=0
bE: *_i32(a,uint32(b)+60)=dW
dX= *_i32(a,uint32(b)+32)
if dX!=0{goto bF
}
dY=0
bG: *_i32(a,uint32(b)+68)=dY
iA=int32(*_u8(a,uint32(b)+16))
if iA!=0{goto bH
}
bI:dZ= *_i32(a,uint32(b)+52)
if dZ!=0{goto bJ
}
d0=0
bK: *_i32(a,uint32(b)+88)=d0
goto by
bz:ir= *_i32(a,uint32(b)+68)
aT=ir
dL=dK
bL:is=int32(*_u16(a,uint32(aT)))
it=int32(*_u16(a,uint32(b)+22))
iu=is+it
*_u16(a,uint32(aT))=uint16(iu)
dM=dL+1
dN=int32(*_u16(a,uint32(b)+56))
if uint32(dM)<uint32(dN){aT=aT+2
dL=dM
goto bL
}
dO=dN
goto bA
bB:dU=dS+dT
goto bC
bD:dW=dV+bB
goto bE
bF:dY=dX+dQ&65535<<1
goto bG
bH:iB= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+76)=iB+bB
iC= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+80)=iC+bB
goto bI
bJ:d0=dZ+dR<<5
goto bK
aJ:iH=int32(*_u16(a,uint32(b)+56))
if iH!=0{goto bM
}
d6=d2
bN:iM= *_i32(a,uint32(b)+84)
bC=0
*_i32(a,uint32(b)+84)=bC
iN=int32(*_u16(a,uint32(b)+58))
*_i32(a,uint32(b)+56)=bC
iO=int32(*_u16(a,uint32(b)+22))
d7=iN+iO
*_u16(a,uint32(b)+22)=uint16(d7)
iP=int32(*_u16(a,uint32(b)+20))
d8=iP+d6
*_u16(a,uint32(b)+20)=uint16(d8)
iQ= *_i32(a,uint32(b)+48)
d9=iM+iQ
*_i32(a,uint32(b)+48)=d9
ea= *_i32(a,uint32(b)+28)
eb=d7&65535
if ea!=0{goto bO
}
ec=bC
bP: *_i32(a,uint32(b)+64)=ec
ed= *_i32(a,uint32(b)+24)
bD=eb<<3
if ed!=0{goto bQ
}
ee=0
bR: *_i32(a,uint32(b)+60)=ee
ef= *_i32(a,uint32(b)+32)
if ef!=0{goto bS
}
eg=0
bT: *_i32(a,uint32(b)+68)=eg
iR=int32(*_u8(a,uint32(b)+16))
if iR!=0{goto bU
}
bV:eh= *_i32(a,uint32(b)+52)
if eh!=0{goto bW
}
ei=0
bX: *_i32(a,uint32(b)+88)=ei
goto aK
bM:iI= *_i32(a,uint32(b)+68)
aU=iI
d3=d2
bY:iJ=int32(*_u16(a,uint32(aU)))
iK=int32(*_u16(a,uint32(b)+22))
iL=iJ+iK
*_u16(a,uint32(aU))=uint16(iL)
d4=d3+1
d5=int32(*_u16(a,uint32(b)+56))
if uint32(d4)<uint32(d5){aU=aU+2
d3=d4
goto bY
}
d6=d5
goto bN
bO:ec=ea+eb
goto bP
bQ:ee=ed+bD
goto bR
bS:eg=ef+d8&65535<<1
goto bT
bU:iS= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+76)=iS+bD
iT= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+80)=iT+bD
goto bV
bW:ei=eh+d9<<5
goto bX
aL:ej=0
eZ=ej
bK=ej
goto aR
aN: *_i64(a,uint32(l0)+168)=lq
*_i64(a,uint32(l0)+160)=lr
*_i64(a,uint32(l0)+76)=ls
*_i64(a,uint32(l0)+68)=lt
*_i32(a,uint32(l0)+156)=iU
*_i32(a,uint32(l0)+60)=iV
goto aO
aP:i0=m.G0
F=i0-32
m.G0=F
aW= *_i32(a,uint32(l0)+12)
i1= *_i32(a,uint32(aW)+24)
*_i32(a,uint32(F)+16)=i1+aa<<3
i2=int32(*_u16(a,uint32(aW)+22))
i3=i2-aa
*_u16(a,uint32(F)+14)=uint16(i3)
eo=int32(*_u16(a,uint32(i)+4))
ep=eo&200
if ep!=0{goto bZ
}
bG=eo
b0:ad= *_i32(a,uint32(i)+12)
ae= *_i32(a,uint32(i)+8)
if bG&2==0{goto b1
}
if ae|ad==0{G=0
goto f
}
if ep==0{aX=ae
aY=ad
goto F
}
if bG&2048==0{aX=ae
aY=ad
goto F
}
ja= *_i32(a,uint32(i)+16)
jb= *_i32(a,uint32(i)+20)
jc=m.G0
eA=16
af=jc-eA
m.G0=af
*_i32(a,uint32(af)+12)=jb
*_i32(a,uint32(af)+8)=ja
jd=Fn30833(m,af+8)
a=m.M
m.G0=af+eA
fS=base.I64_extend_i32_s(jd)*base.I64_extend_i32_s(ae)
je= *_i32(a,uint32(i)+28)
jf= *_i32(a,uint32(i)+24)
jg=m.G0
eB=16
ag=jg-eB
m.G0=ag
*_i32(a,uint32(ag)+12)=jf
*_i32(a,uint32(ag)+8)=je
jh=Fn30833(m,ag+8)
a=m.M
m.G0=ag+eB
fT=base.I64_extend_i32_s(jh)*base.I64_extend_i32_s(ad)
aX=base.I32_wrap_i64(int64(uint64(fS+fS>>63+32768)>>16))
aY=base.I32_wrap_i64(int64(uint64(fT+fT>>63+32768)>>16))
F:eC= *_i32(a,uint32(l0)+16)
if eC&1!=0{k=aX
l=aY
goto g
}
ji= *_i32(a,uint32(l0)+4)
eD= *_i32(a,uint32(ji)+44)
ly=int64(*_i32(a,uint32(eD)+8))
fU=ly*base.I64_extend_i32_s(aY)
fV=63
fW=32768
fX=16
bH=base.I32_wrap_i64(int64(uint64(fU+fU>>(uint(fV)%64)+fW)>>(uint(fX)%64)))
lz=int64(*_i32(a,uint32(eD)+4))
fY=lz*base.I64_extend_i32_s(aX)
aZ=base.I32_wrap_i64(int64(uint64(fY+fY>>(uint(fV)%64)+fW)>>(uint(fX)%64)))
if eC&2!=0{k=aZ
l=bH
goto g
}
jj=int32(*_u16(a,uint32(i)+4))
if jj&4==0{k=aZ
l=bH
goto g
}
eE= *_i32(a,uint32(l0))
jk= *_i32(a,uint32(eE)+96)
jl= *_i32(a,uint32(jk)+56)
if jl!=40{goto G
}
jm= *_i32(a,uint32(l0)+140)
jn= *_i32(a,uint32(jm)+520)
if jn==2{goto G
}
jo=int32(*_u8(a,uint32(eE)+9))
if jo&32==0{eF=aZ
goto b2
}
G:eF=(aZ+32)& -64
b2:k=eF
l=(bH+32)& -64
g:bI=0
if k|l==bI{G=bI
goto f
}
bJ=F+12
if bJ==0{goto o
}
a0=int32(*_u16(a,uint32(bJ)+2))
if a0==0{goto o
}
eG=a0&3
eH= *_i32(a,uint32(bJ)+4)
if 4<=uint32(a0){goto b3
}
eT=eH
b4:ah=eT
eU=0
b5:jx= *_i32(a,uint32(ah))
*_i32(a,uint32(ah))=jx+k
eV=ah+4
jy= *_i32(a,uint32(eV))
*_i32(a,uint32(eV))=jy+l
eW=eU+1
if eW&65535!=eG{ah=ah+8
eU=eW
goto b5
}
o:G=bI
f:m.G0=F+32
*_i32(a,uint32(c)+152)=G
if G!=0{goto b
}
goto aQ
bZ:bE=F+12
ab=i+16
if bE==0{goto h
}
if ab==0{goto h
}
bF= *_i32(a,uint32(bE)+4)
if bF==0{goto h
}
eq=int32(*_u16(a,uint32(bE)+2))
if eq==0{goto h
}
lu=int64(*_i32(a,uint32(ab)+12))
lv=int64(*_i32(a,uint32(ab)+8))
lw=int64(*_i32(a,uint32(ab)+4))
lx=int64(*_i32(a,uint32(ab)))
ac=bF
b6:er=ac+4
fM=int64(*_i32(a,uint32(er)))
fN=lu*fM
a5=63
a6=32768
a7=16
fO=int64(*_i32(a,uint32(ac)))
fP=lv*fO
*_i32(a,uint32(er))=base.I32_wrap_i64(int64(uint64(fN+fN>>(uint(a5)%64)+a6)>>(uint(a7)%64)))+base.I32_wrap_i64(int64(uint64(fP+fP>>(uint(a5)%64)+a6)>>(uint(a7)%64)))
fQ=fM*lw
fR=fO*lx
*_i32(a,uint32(ac))=base.I32_wrap_i64(int64(uint64(fQ+fQ>>(uint(a5)%64)+a6)>>(uint(a7)%64)))+base.I32_wrap_i64(int64(uint64(fR+fR>>(uint(a5)%64)+a6)>>(uint(a7)%64)))
es=ac+8
if uint32(es)<uint32(bF+eq<<3){ac=es
goto b6
}
h:i4=int32(*_u16(a,uint32(i)+4))
bG=i4
goto b0
b1:et=21
eu=ae+x
if uint32(aa)<=uint32(eu){G=et
goto f
}
ev=aa+ad
i5=int32(*_u16(a,uint32(aW)+22))
if uint32(i5)<=uint32(ev){G=et
goto f
}
ew= *_i32(a,uint32(aW)+24)
ex=3
ey=ew+eu<<(uint(ex)%32)
i6= *_i32(a,uint32(ey)+4)
ez=ew+ev<<(uint(ex)%32)
i7= *_i32(a,uint32(ez)+4)
i8= *_i32(a,uint32(ey))
i9= *_i32(a,uint32(ez))
k=i8-i9
l=i6-i7
goto g
b3:j=eH
eI=0
b7:jp= *_i32(a,uint32(j))
*_i32(a,uint32(j))=jp+k
eJ=4
eK=j+eJ
jq= *_i32(a,uint32(eK))
*_i32(a,uint32(eK))=jq+l
eL=j+8
jr= *_i32(a,uint32(eL))
*_i32(a,uint32(eL))=jr+k
eM=j+12
js= *_i32(a,uint32(eM))
*_i32(a,uint32(eM))=js+l
eN=j+16
jt= *_i32(a,uint32(eN))
*_i32(a,uint32(eN))=jt+k
eO=j+20
ju= *_i32(a,uint32(eO))
*_i32(a,uint32(eO))=ju+l
eP=j+24
jv= *_i32(a,uint32(eP))
*_i32(a,uint32(eP))=jv+k
eQ=j+28
jw= *_i32(a,uint32(eQ))
*_i32(a,uint32(eQ))=jw+l
eR=j+32
eS=eI+eJ
if eS&65535!=a0&65532{j=eR
eI=eS
goto b7
}
if eG==0{goto o
}
eT=eR
goto b4
aS:e1=Fn30733(m,g,4,0)
a=m.M
jE=m.ExcPending
if jE!=0{goto a
}
if e1!=0{q=e1
goto c
}
jF=int32(*_u16(a,uint32(g)+22))
e2=jF
goto aT
aU:jO= *_i32(a,uint32(B)+356)
Fn30730(m,e3,jO)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
*_i32(a,uint32(B)+356)=0
goto aV
aW:q=0
goto c
aX:q=22
goto c
aY:bP=0
b8:j4= *_i32(a,uint32(l0)+128)
e9=j4+bP
j5=int32(*_u8(a,uint32(e9)))
j6=j5&231
*_u8(a,uint32(e9))=uint8(j6)
fa=bP+1
j7=int32(*_u16(a,uint32(l0)+112))
if uint32(fa)<uint32(j7-4){bP=fa
goto b8
}
goto z
goto z
}
func Fn33506(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var W,hc,hd,a3,h,dV,A,dW,dX,a4,he,dY,hf,hg,dZ,hh int32
var hi,hj,v,hk,hl,a5,hm,d0,d1,hn,ho,bN,hp,hq,hr,hs int32
var ht,I,X,d2,hu,hv,d3,hw,hx,hy,d4,hz,hA,Y,d5,k int32
var hB,bO,bP,ay,d6,R,B,ah,Z,aa,hC,bQ,d7,J,hD,bR int32
var az,hE,a6,bS,d8,d9,ea,eb,hF,u,S,ab,ec,bT,hG,bU int32
var bV,hH,ed,hI,ee,bW,ef,eg,a7,hJ,eh,ei,ej,ek,el,bX int32
var bY,hK,em,hL,en,eo,ep,a8,bZ,hM,b0,a9,aA,ba,bb,eq int32
var er,b1,es,et,hN,b2,bc,hO,hP,b3,hQ,hR,hS,hT,hU,hV int32
var hW,hX,hY,eu,hZ,l,h0,b4,ev,b5,b6,bd,b7,ew,be,T int32
var h1,b8,aB,h2,aC,ex,h3,bf,bg,h4,h5,h6,h7,b9,ca,ey int32
var bh,ez,cb,aD,aE,K,eA,h8,cc,bi,h9,aF,y,eB,bj,ai int32
var eC,o,bk,eD,ia,eE,ib,ic,id,bl,ie,cd,eF,ce,ig,eG int32
var cf,eH,ih,cg,ii,ch,aG,eI,aH,aI,eJ,ci,p,eK,ij,eL int32
var ik,il,im,bm,in,cj,eM,bn,ck,bo,io,ip,iq,cl,cm,eN int32
var cn,bp,eO,ir,eP,is,q,eQ,it,eR,iu,iv,iw,bq,ix,co int32
var eS,cp,iy,cq,cr,aJ,aK,iz,cs,ct,cu,eT,L,ac,eU,iA int32
var eV,eW,iB,eX,iC,aj,cv,iD,cw,eY,cx,iE,cy,cz,eZ,br int32
var cA,e0,iF,e1,iG,ak,cB,iH,cC,e2,cD,iI,cE,cF,aL,iJ int32
var cG,cH,bs,e3,e4,cI,iK,e5,iL,r,iM,e6,iN,iO,iP,bt int32
var e7,iQ,iR,cJ,iS,cK,e8,cL,iT,cM,cN,aM,iU,e9,fa,z int32
var ad,bu,ae,bv,bw,iV,cO,fb,iW,fc,iX,fd,iY,fe,iZ,ff int32
var i0,i1,fg,i2,bx,cP,fh,i3,cQ,fi,i4,fj,i5,cR,fk,i6 int32
var fl,fm,fn,fo,cS,cT,i7,fp,i8,fq,fr,fs,i9,ft,fu,fv int32
var ja,aN,by,bz,fw,jb,fx,jc,al,cU,jd,cV,fy,cW,aO,fz int32
var je,cX,cY,aP,aQ,fA,jf,cZ,fB,jg,fC,jh,fD,fE,fF,fG int32
var bA,bB,ji,U,jj,jk,jl,jm,n,jn,bC,jo,s,fH,jp,C int32
var jq,c0,jr,js,jt,ju,jv,jw,jx,jy,jz,fI,jA,D,jB,c1 int32
var jC,jD,jE,jF,jG,jH,jI,jJ,jK,fJ,jL,E,jM,c2,jN,jO int32
var jP,jQ,jR,jS,jT,jU,jV,c3,jW,jX,jY,jZ,j0,j1,j2,j3 int32
var j4,j5,j6,j7,j8,fK,j9,ka,kb,fL,kc,kd,ke,kf,fM,fN int32
var kg,kh,ki,kj,c4,fO,kk,kl,km,am,c5,aR,kn,c6,c7,fP int32
var c8,bD,fQ,ko,fR,kp,fS,kq,kr,c9,ks,da,db,aS,fT,bE int32
var kt,ku,kv,aT,aU,aV,dc,kw,fU,bF,kx,dd,de,ky,fV,kz int32
var an,df,kA,dg,fW,bG,dh,di,kB,dj,dk,kC,fX,kD,ao,dl int32
var kE,dm,fY,dn,fZ,f0,aW,aX,aY,aZ,do,kF,dp,dq,kG,j int32
var af,V,i,ap,aq,ar,as,kH,dr,f1,kI,f2,kJ,kK,kL,kM int32
var kN,kO,f3,a0,ds,f4,kP,dt,f5,kQ,f6,kR,du,f7,kS,f8 int32
var f9,ga,gb,dv,dw,kT,gc,kU,gd,ge,gf,kV,gg,gh,gi,a1 int32
var b,c,kW,kX,kY,gj,kZ,k0,gk,at,k1,k2,gl,gm,k3,k4 int32
var k5,k6,k7,k8,k9,la,lb,lc,ld,le,lf,lg,lh,li,lj,lk int32
var ll,lm,ln,lo,lp,lq,lr,ls,lt,lu,lv,lw,lx,ly,lz,lA int32
var lB,lC,lD,lE,lF,lG,lH,lI,lJ,dx,lK,dy,dz,d,lL,gn int32
var gp,lM,lN,lO,lP,lQ,lR,lS,lT,lU,lV,lW,lX,lY,lZ,l4 int32
var l5,l6,l7,l8,l9,ma,mb,mc,md,me,mf,mg,mh,mi,mj,mk int32
var ml,mm,mn,mo,mp,mq,mr,ms,mt,mu,mv,mw,dA,mx,dB,dC int32
var e,my,mz,mA,gq,mB,mC,mD,gr,mE,mF,gs,mG,gt,au,gu int32
var mH,mI,mJ,av,mK,mL,gv,gw,mM,mN,mO,mP,mQ,mR,mS,mT int32
var mU,mV,mW,mX,mY,mZ,m0,m1,m2,m3,m4,m5,m6,m7,m8,m9 int32
var na,nb,nc,nd,ne,nf,ng,nh,ni,nj,nk,nl,nm,nn,no,np int32
var nq,nr,ns,dD,nt,dE,dF,f,nu,gx,gy,nv,nw,nx,ny,nz int32
var nA,nB,nC,nD,nE,nF,nG,nH,nI,nJ,nK,nL,nM,nN,nO,nP int32
var nQ,nR,nS,nT,nU,nV,nW,nX,nY,nZ,n0,n1,n2,n3,n4,n5 int32
var n6,n7,n8,n9,oa,ob,dG,oc,dH,dI,g,od,oe,gz,of,og int32
var gA,gB,oh,oi,bH,oj,ok,ol,om,on,oo,op,oq,or,gC,os int32
var ot,aw,ou,N,ov,ow,ox,oy,gD,oz,oA,oB,oC,w,oD,oE int32
var oF,oG,gE,oH,oI,oJ,oK,oL,oM,oN,gF,oO,F,oP,oQ,oR int32
var oS,oT,gG,oU,oV,oW,oX,oY,gH,oZ,o0,o1,o2,dJ,o3,o4 int32
var o5,o6,o7,o8,dK,gI,dL,o9,pa,pb,pc,pd,pe,t,O,x int32
var G,H,P,Q,pf,pg,ph,pi,bI,pj,gJ,gK,pk,pl,dM,pm int32
var pn,po,pp,pq,gL,gM,dN,gN,pr,ps,pt,gO,bJ,gP,pu,dO int32
var dP,gQ,pv,dQ,pw int32
var bK,gR,gS,dR,gT,gU,dS,ag,gV,gW,dT,a2,gX,px,py,bL float64
var ax,gY,gZ,g0,g1,g2,pz,g3,bM,g4,g5,dU float64
var g6,g7,g8,g9,ha,hb int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_=h4,io,jx,jI,jT,jY,j1,j4,kt,lK,mx,nt,oc,o3
W=0
hc=m.G0
hd=m.G4
if hc-hd<65536{goto aF
}
a3=m.G0
h=a3+ -64
m.G0=h
dV=0
*_i32(a,uint32(h)+60)=dV
A= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(h)+56)=A
if A<dV{goto aG
}
dW= -1
*_i32(a,uint32(h)+52)=dW
dX=0
*_u8(a,uint32(h)+51)=uint8(dX)
*_i32(a,uint32(h)+44)=dW
*_i32(a,uint32(h)+40)=dX
a4= *_i32(a,uint32(l0)+76)
if a4==l2{goto aH
}
if a4==0{goto aI
}
he= *_i32(a,uint32(l2))
dY=4
hf= *_i32(a,uint32(he-dY))
hg= *_i32(a,uint32(hf)+4)
dZ= *_i32(a,uint32(a4))
hh= *_i32(a,uint32(dZ-dY))
hi= *_i32(a,uint32(hh)+4)
if hg==hi{I=l2
X=W
goto G
}
hj= *_i32(a,uint32(dZ)+12)
v=m.T0[hj].(func(*base.Module,int32)int32)(m,a4)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
if v==0{dO=l3
dP=h
gQ=A
goto aJ
}
bK=Fn31681(m,l2,a3+-4)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
a5=a3+ -4
hm= *_i32(a,uint32(a5))
if hm<=0{goto aK
}
k:hr= *_i32(a,uint32(h)+60)
if 0<hr{goto aL
}
hs= *_i32(a,uint32(l2)+136)
Fn31678(m,v,hs)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
I=v
X=v
G:d2= *_i32(a,uint32(l0)+320)
hu= *_i32(a,uint32(d2)+276)
if hu==0{Y=W
goto H
}
hv= *_i32(a,uint32(d2)+280)
if hv<7{Y=W
goto H
}
d3=Fn34278(m,284)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
if d3==0{goto aM
}
hx= *_i32(a,uint32(l0)+320)
hy= *_i32(a,uint32(hx)+276)
d4=Fn32311(m,d3,hy+384,l0+284,a3+-4)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
hA= *_i32(a,uint32(h)+60)
if 0<hA{t=l2
O=l3
x=h
G=I
H=d4
P=X
Q=A
goto f
}
Y=d4
H:d5=0
*_i32(a,uint32(h)+8)=d5
k=l0+92
hB= *_i32(a,uint32(l0)+100)
bO=int32(*_i16(a,uint32(l0)+96))
if bO<d5{goto aN
}
bP=bO>>5
aO:if 0<bP{goto aP
}
j=l2
af=l3
V=A
i=h
ap=I
aq=Y
ar=X
as=A
aQ:kH= *_i32(a,uint32(l1)+8)
dr=int32(*_i16(a,uint32(l1)+4))
if dr<0{goto aR
}
f1=dr>>5
aS:if uint32(f1)<=uint32(V){a1=V
goto l
}
kI= *_i32(a,uint32(l1)+16)
if dr&2!=0{goto aT
}
f2=kI
aU:kJ=int32(*_u16(a,uint32(V<<1+f2)))
if kJ!=46{a1=V
goto l
}
kK= *_i32(a,uint32(l0))
kL= *_i32(a,uint32(kK)+112)
kM=m.T0[kL].(func(*base.Module,int32,int32,int32)int32)(m,l0,0,i+60)
a=m.M
kN=m.ExcPending
if kN!=0{goto a
}
if kM==0{a1=V
goto l
}
kO= *_i32(a,uint32(l0)+100)
f3=int32(*_i16(a,uint32(l0)+96))
if f3<0{goto aV
}
a0=f3>>5
aW:ds=0
if a0<=ds{goto aX
}
f4=a0-1
kP= *_i32(a,uint32(k)+8)
dt=int32(*_i16(a,uint32(k)+4))
if dt<0{goto aY
}
f5=dt>>5
aZ:if uint32(f4)<uint32(f5){goto a0
}
du=65535
a1:f7=Fn33464(m,du)
a=m.M
if f7!=38{goto a2
}
gg=ds
a3:gh=gg
a4:if gh==0{a1=V
goto l
}
gi=V+1
*_i32(a,uint32(i)+56)=gi
a1=gi
l:b= *_i32(a,uint32(i)+52)
if b<0{goto g
}
c=Fn33481(m,l0+284,i+60)
a=m.M
kW=m.ExcPending
if kW!=0{goto a
}
kX=int32(*_u8(a,uint32(j)+140))
if kX&8!=0{gj=1
goto a5
}
kY=int32(*_u8(a,uint32(j+10)+100))
gj=base.B2i32(kY!=0)
a5:if gj!=0{goto I
}
kZ=int32(*_u8(a,uint32(j)+140))
if kZ&8!=0{gk=1
goto a6
}
k0=int32(*_u8(a,uint32(j+11)+100))
gk=base.B2i32(k0!=0)
a6:if gk!=0{goto I
}
at=i+60
gT=float64(-1)
k1= *_i32(a,uint32(at))
if 0<k1{ag=gT
goto m
}
k2= *_i32(a,uint32(at))
if k2<=0{goto a7
}
a8:dz= -1
J:d=dz
b:lL= *_i32(a,uint32(at))
if lL<=0{goto a9
}
ba:dC= -1
K:e=dC
c:my= *_i32(a,uint32(at))
if 0<my{ag=gT
goto m
}
gU=base.F64_mul(base.F64_convert_i32_s(e+d),float64(0.5))
if d<=e{ag=gU
goto m
}
dS=base.F64_add(gU,float64(12))
if base.F64_ge(dS,float64(24))==0{ag=dS
goto m
}
ag=base.F64_add(dS,float64(-24))
m:mz= *_i32(a,uint32(i)+60)
if 0<mz{goto g
}
Fn31688(m,j,11,base.I32_trunc_sat_f64_s(ag))
a=m.M
mA=m.ExcPending
if mA!=0{goto a
}
if base.F64_gt(ag,base.F64_trunc(ag))!=0{goto bb
}
gq=0
bc:Fn31688(m,j,12,gq)
a=m.M
mB=m.ExcPending
if mB!=0{goto a
}
g: *_i32(a,uint32(af)+4)=a1
gA=int32(*_u8(a,uint32(i)+51))
gB= *_i32(a,uint32(i)+40)
if gA|gB==0{t=j
O=af
x=i
G=ap
H=aq
P=ar
Q=as
goto f
}
if gA!=0{goto bd
}
gC=gB
be:if gC==0{t=j
O=af
x=i
G=ap
H=aq
P=ar
Q=as
goto f
}
os= *_i32(a,uint32(j))
ot= *_i32(a,uint32(os)+12)
aw=m.T0[ot].(func(*base.Module,int32)int32)(m,j)
a=m.M
ou=m.ExcPending
if ou!=0{goto a
}
if aw==0{goto bf
}
N= *_i32(a,uint32(j)+136)
ov=Fn15043(m,N,25885348,25866540,0)
a=m.M
ow=m.ExcPending
if ow!=0{goto a
}
if ov!=0{goto t
}
ox=Fn15043(m,N,25885348,25882064,0)
a=m.M
oy=m.ExcPending
if oy!=0{goto a
}
if ox!=0{goto t
}
gD=0
oz=Fn15043(m,N,25885348,25880176,gD)
a=m.M
oA=m.ExcPending
if oA!=0{goto a
}
if oz!=0{goto t
}
oB=Fn15043(m,N,25885348,25894624,0)
a=m.M
oC=m.ExcPending
if oC!=0{goto a
}
if oB==0{w=gD
goto bg
}
t:w=N
bg:Fn31688(m,aw,15,0)
a=m.M
oD=m.ExcPending
if oD!=0{goto a
}
Fn31688(m,aw,16,0)
a=m.M
oE=m.ExcPending
if oE!=0{goto a
}
bL=Fn31681(m,aw,i+60)
a=m.M
oF=m.ExcPending
if oF!=0{goto a
}
if w!=0{goto bh
}
oK= *_i32(a,uint32(N))
oL= *_i32(a,uint32(oK)+24)
m.T0[oL].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,N,bL,1,i+36,i+32,i+60)
a=m.M
oM=m.ExcPending
if oM!=0{goto a
}
L:oN= *_i32(a,uint32(i)+40)
if oN==1{dL=0
goto M
}
gF= *_i32(a,uint32(i)+32)
if gF!=0{dL=gF
goto M
}
if w!=0{goto bi
}
o5= *_i32(a,uint32(N))
o6= *_i32(a,uint32(o5)+52)
o7=m.T0[o6].(func(*base.Module,int32)int32)(m,N)
a=m.M
o8=m.ExcPending
if o8!=0{goto a
}
dK=o7
bj:if dK!=0{goto bk
}
gI=3600000
bl:dL=gI
M:o9= *_i32(a,uint32(i)+36)
Fn31688(m,j,15,o9)
a=m.M
pa=m.ExcPending
if pa!=0{goto a
}
Fn31688(m,j,16,dL)
a=m.M
pb=m.ExcPending
if pb!=0{goto a
}
pc= *_i32(a,uint32(aw))
pd= *_i32(a,uint32(pc)+4)
m.T0[pd].(func(*base.Module,int32))(m,aw)
a=m.M
pe=m.ExcPending
if pe!=0{goto a
}
t=j
O=af
x=i
G=ap
H=aq
P=ar
Q=as
f:if t==G{goto h
}
pf= *_i32(a,uint32(x)+60)
if 0<pf{goto h
}
pg= *_i32(a,uint32(G)+136)
Fn31678(m,t,pg)
a=m.M
ph=m.ExcPending
if ph!=0{goto a
}
bM=Fn31681(m,G,x+60)
a=m.M
pi=m.ExcPending
if pi!=0{goto a
}
bI=x+60
pj= *_i32(a,uint32(bI))
if pj<=0{goto bm
}
h:if H!=0{goto bn
}
N:if P==0{gO=O
bJ=x
gP=Q
goto bo
}
gL=O
gM=x
dN=P
gN=Q
bp:pr= *_i32(a,uint32(dN))
ps= *_i32(a,uint32(pr)+4)
m.T0[ps].(func(*base.Module,int32))(m,dN)
a=m.M
pt=m.ExcPending
if pt!=0{goto a
}
gO=gL
bJ=gM
gP=gN
bo:pu= *_i32(a,uint32(bJ)+60)
if pu<=0{dQ=bJ
goto O
}
dO=gO
dP=bJ
gQ=gP
aJ:pv= *_i32(a,uint32(dP)+56)
*_i32(a,uint32(dO)+8)=pv
*_i32(a,uint32(dO)+4)=gQ
dQ=dP
O:m.G0=dQ- -64
return
aF:base.Wasm_trap_unreachable()
for{}
aI:Fn33479(m)
a=m.M
pw=m.ExcPending
if pw!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aG: *_i32(a,uint32(l3)+8)=0
dQ=h
goto O
aH:I=l2
X=W
goto G
a:return
bq: *_i32(a,uint32(a5))=1
goto k
aK:gR=float64(1.838821689216e+17)
if base.F64_gt(bK,gR)!=0{goto br
}
gS=float64(-1.84303902528e+17)
if base.F64_lt(bK,gS)!=0{goto bs
}
hn=Fn34592(m,bK)
a=m.M
if hn!=0{goto bq
}
ho=int32(*_u8(a,uint32(v)+140))
dR=bK
bN=ho
P: *_f64(a,uint32(v)+128)=dR
hp=bN&240|9
*_u8(a,uint32(v)+140)=uint8(hp)
base.MemoryFill(m,v+4,int32(0),int32(120))
hq=2
*_u8(a,uint32(v)+124)=uint8(hq)
goto k
br:d0=int32(*_u8(a,uint32(v)+140))
if d0&16!=0{dR=gR
bN=d0
goto P
}
*_i32(a,uint32(a5))=1
goto k
bs:d1=int32(*_u8(a,uint32(v)+140))
if d1&16!=0{dR=gS
bN=d1
goto P
}
*_i32(a,uint32(a5))=1
goto k
aL:gL=l3
gM=h
dN=v
gN=A
goto bp
aM: *_i32(a,uint32(h)+60)=7
t=l2
O=l3
x=h
G=I
H=W
P=X
Q=A
goto f
aN:bP=hB
goto aO
aP:ay=l0+98
d6=bO
R=bP
B=0
ah= -1
Z=W
aa=W
bt:if uint32(R)<=uint32(B){goto u
}
hC= *_i32(a,uint32(l0)+108)
if d6&2!=0{goto bu
}
bQ=hC
bv:d7=bQ+B<<1
J=int32(*_u16(a,uint32(d7)))
if 127<uint32(J){goto u
}
hD=int32(*_u8(a,uint32(J)+uint32(_consts[143])))
if hD==0{goto u
}
bR=1
az=B+bR
if base.B2i32(R<=az)|base.B2i32(uint32(R)<=uint32(az))!=0{goto bw
}
hE=int32(*_u16(a,uint32(bQ+az<<1)))
if hE!=J{u=B
S=az
ab=bR
goto v
}
a6=B
bS=d7+4
d8= -1
bx:if a6!=R-2{goto by
}
u=R-1
S=R
ab=R-B
v:ec=0
if 127<uint32(J){bT=ec
goto Q
}
g6=int64(*_i8(a,uint32(J)+uint32(_consts[144])))
if g6== -1{bT=ec
goto Q
}
g7=int64(1)<<(uint(g6)%64)
g8=0
bT=base.B2i32(g7&17187585530!=g8)|base.B2i32(ab<3)&base.B2i32(g7&503840772!=g8)
Q:if bT==0{goto bz
}
if ah<0{goto bA
}
aA=ah
ba=Z
bb=aa
bB:if B==aA{goto bC
}
er=ab
b1=ba
bD:es=0
et=Fn33507(m,l0,l1,h+56,J,er,1,es,h+51,h+44,I,u,Y,h+40,es)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
*_i32(a,uint32(h)+56)=et
if 0<=et{aW=u
aX=aA
aY=b1
aZ=bb
goto n
}
*_i32(a,uint32(h)+56)=bb
aW=aA-1
aX=aA
aY=b1
aZ=bb
n:do=aW+1
*_i32(a,uint32(h)+8)=do
kF= *_i32(a,uint32(l0)+100)
dp=int32(*_i16(a,uint32(l0)+96))
if dp<0{goto bE
}
dq=dp>>5
bF:if do<dq{d6=dp
R=dq
B=do
ah=aX
Z=aY
aa=aZ
goto bt
}
kG= *_i32(a,uint32(h)+56)
j=l2
af=l3
V=kG
i=h
ap=I
aq=Y
ar=X
as=A
goto aQ
R: *_i32(a,uint32(h)+56)=f0
aW=fZ
aX=aT
aY=aU
aZ=aV
goto n
w: *_i32(a,uint32(h)+60)=9
t=l2
O=l3
x=h
G=I
H=Y
P=X
Q=A
goto f
o:if J==108{aW=u
aX=aT
aY=aU
aZ=aV
goto n
}
dc=Fn33507(m,l0,l1,h+56,J,ab,0,1,h+51,h+44,I,u,Y,h+40,h+52)
a=m.M
kw=m.ExcPending
if kw!=0{goto a
}
fU= *_i32(a,uint32(h)+56)
if dc^fU== -1{goto bG
}
if 0<dc{fZ=u
f0=dc
goto R
}
goto w
u:b2=h+8
bc=h+56
hO= *_i32(a,uint32(l0))
hP= *_i32(a,uint32(hO)+112)
b3=m.T0[hP].(func(*base.Module,int32,int32,int32)int32)(m,l0,0,h+60)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
hR= *_i32(a,uint32(l0))
hS= *_i32(a,uint32(hR)+112)
hT=m.T0[hS].(func(*base.Module,int32,int32,int32)int32)(m,l0,2,h+60)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
hV= *_i32(a,uint32(l0))
hW= *_i32(a,uint32(hV)+48)
hX=m.T0[hW].(func(*base.Module,int32)int32)(m,l0)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
eu=0
hZ=m.G0
l=hZ-80
m.G0=l
h0=2
*_u16(a,uint32(l)+16)=uint16(h0)
*_i32(a,uint32(l)+12)=26254004
b4= *_i32(a,uint32(b2))
ev= *_i32(a,uint32(k)+8)
b5=int32(*_i16(a,uint32(k)+4))
if b5<eu{goto bH
}
b6=b5>>5
bI:if b6<=b4{aD=b4
goto S
}
bd=b6
b7=b5
ew=ev
be=eu
T=b4
bJ:if uint32(bd)<=uint32(T){bf=65535
bg=T
goto p
}
h1= *_i32(a,uint32(k)+16)
if b7&2!=0{goto bK
}
b8=h1
bL:aB=int32(*_u16(a,uint32(b8+T<<1)))
if be&255==0{goto bM
}
bN:if aB!=39{bf=aB
bg=T
goto p
}
aC=T+1
if base.B2i32(bd<=aC)|base.B2i32(uint32(bd)<=uint32(aC))==0{goto bO
}
bP:b9=b7
ca=ew
ey=be^1
bh=aC
bQ:ez=base.I32_extend16_s(b9)
if ez<0{goto bR
}
cb=ez>>5
bS:if bh<cb{bd=cb
b7=b9
ew=ca
be=ey
T=bh
goto bJ
}
aD=bh
S:aE= *_i32(a,uint32(bc))
if b3==0{aJ=aE
goto x
}
K=l+12
eA=int32(*_u16(a,uint32(K)+4))
if eA&1!=0{goto q
}
h8= *_i32(a,uint32(K)+8)
cc=base.I32_extend16_s(eA)
if cc<0{goto bT
}
bi=cc>>5
bU:if bi<=0{goto q
}
h9= *_i32(a,uint32(K)+16)
if cc&2!=0{goto bV
}
aF=h9
bW:y=bi
bX:eB=1
bj=y-eB
ai=int32(*_u16(a,uint32(aF+bj<<(uint(eB)%32))))
if ai&64512==56320{goto bY
}
if ai==32{ce=bj
goto bZ
}
o=ai
bk=bj
y:eD=1
if uint32(o)<=55295{goto b0
}
if uint32(o)<=65535{goto b1
}
if 1114111<uint32(o){bl=4756
goto z
}
ic=int32(*_u16(a,uint32(int32(uint32(o)>>10)&4194302)+uint32(_consts[145])))
id=int32(*_u16(a,uint32(int32(uint32(o)>>4)&126+ic<<1)+uint32(_consts[146])))
bl=o&31+id<<2
z:ie=int32(*_u16(a,uint32(bl<<1)+uint32(_consts[146])))
if eD<<(uint(ie)%32)&28672!=0{goto b2
}
if 22<uint32(o-9){cd=0
goto T
}
cd=base.B2i32(uint32(o-28)<4294967282)
T:eF=cd
b3:if eF==0{goto b4
}
ce=bk
bZ:if 0<ce{y=ce
goto bX
}
ig=int32(*_u16(a,uint32(K)+4))
cf=0
eH=ig
b5:ih=eH&31|cf<<5
*_u16(a,uint32(K)+4)=uint16(ih)
cg=cf
b6:if cg<=0{goto q
}
ch=cg
b7:aG=0
b8:eI=1
aH=aG+eI
aI=int32(*_u16(a,uint32(aF+aG<<(uint(eI)%32))))
if aI&64512!=55296{goto U
}
if ch==aH{goto U
}
eJ=int32(*_u16(a,uint32(aF+aH<<1)))
if eJ&64512!=56320{ci=aH
p=aI
goto V
}
ci=aG+2
p=aI<<10+eJ-56613888
V:eK=1
if uint32(p)<=55295{goto b9
}
if uint32(p)<=65535{goto ca
}
if 1114111<uint32(p){bm=4756
goto A
}
il=int32(*_u16(a,uint32(int32(uint32(p)>>10)&4194302)+uint32(_consts[145])))
im=int32(*_u16(a,uint32(int32(uint32(p)>>4)&126+il<<1)+uint32(_consts[146])))
bm=p&31+im<<2
A:in=int32(*_u16(a,uint32(bm<<1)+uint32(_consts[146])))
if eK<<(uint(in)%32)&28672!=0{goto cb
}
if 22<uint32(p-9){cj=0
goto W
}
cj=base.B2i32(uint32(p-28)<4294967282)
W:eM=cj
cc:if eM==0{ck=aG
goto cd
}
bn=ci
ce:if bn<ch{aG=bn
goto b8
}
ck=bn
cd:if ck<=0{goto q
}
bo=0
io=Fn35518(m,K,bo,ck,bo,bo,bo)
a=m.M
ip=m.ExcPending
if ip!=0{goto a
}
q:iq= *_i32(a,uint32(l1)+8)
cl=int32(*_i16(a,uint32(l1)+4))
if cl<0{goto cf
}
cm=cl>>5
cg:if cm<=aE{aJ=aE
goto x
}
eN=cl
cn=aE<<1
bp=aE
eO=cm
ch:if uint32(bp)<uint32(eO){goto ci
}
q=65535
cj:eQ=1
if uint32(q)<=55295{goto ck
}
if uint32(q)<=65535{goto cl
}
if 1114111<uint32(q){bq=4756
goto B
}
iv=int32(*_u16(a,uint32(int32(uint32(q)>>10)&4194302)+uint32(_consts[145])))
iw=int32(*_u16(a,uint32(int32(uint32(q)>>4)&126+iv<<1)+uint32(_consts[146])))
bq=q&31+iw<<2
B:ix=int32(*_u16(a,uint32(bq<<1)+uint32(_consts[146])))
if eQ<<(uint(ix)%32)&28672!=0{goto cm
}
if 22<uint32(q-9){co=0
goto X
}
co=base.B2i32(uint32(q-28)<4294967282)
X:eS=co
cn:if eS==0{aJ=bp
goto x
}
cp=bp+1
iy= *_i32(a,uint32(l1)+8)
cq=int32(*_i16(a,uint32(l1)+4))
if cq<0{goto co
}
cr=cq>>5
cp:if cp<cr{eN=cq
cn=cn+2
bp=cp
eO=cr
goto ch
}
aJ=cp
x:aK=l1+6
iz= *_i32(a,uint32(l)+20)
cs=int32(*_i16(a,uint32(l)+16))
if cs<0{goto cq
}
ct=cs>>5
cr:if ct<=0{goto cs
}
cu=l+18
eT=cs
L=aJ
ac=0
eU=ct
ct:iA= *_i32(a,uint32(l1)+8)
eV=int32(*_i16(a,uint32(l1)+4))
if eV<0{goto cu
}
eW=eV>>5
cv:if eW<=L{aP=L
aQ=ac
goto i
}
if uint32(ac)<uint32(eU){goto cw
}
aj=65535
cx:cv=0
if aj<cv{cw=cv
goto Y
}
if uint32(aj)<=255{goto cy
}
if 27<uint32(aj-8206){cw=cv
goto Y
}
cw=base.B2i32(uint32(aj-8232)<4294967272)
Y:eY=cw
cz:if eY==0{goto cA
}
cx=ac+1
iE= *_i32(a,uint32(l)+20)
cy=int32(*_i16(a,uint32(l)+16))
if cy<0{goto cB
}
cz=cy>>5
cC:if cz<=cx{goto cD
}
eZ=cy
br=cx
cA=ac<<1+2
e0=cz
cE:if uint32(br)<uint32(e0){goto cF
}
ak=65535
cG:cB=0
if ak<cB{cC=cB
goto Z
}
if uint32(ak)<=255{goto cH
}
if 27<uint32(ak-8206){cC=cB
goto Z
}
cC=base.B2i32(uint32(ak-8232)<4294967272)
Z:e2=cC
cI:if e2==0{aL=br
goto aa
}
cD=br+1
iI= *_i32(a,uint32(l)+20)
cE=int32(*_i16(a,uint32(l)+16))
if cE<0{goto cJ
}
cF=cE>>5
cK:if cD<cF{eZ=cE
br=cD
cA=cA+2
e0=cF
goto cE
}
aL=cD
aa:iJ= *_i32(a,uint32(l1)+8)
cG=int32(*_i16(a,uint32(l1)+4))
if cG<0{goto cL
}
cH=cG>>5
cM:if cH<=L{aM=L
goto ab
}
bs=L
e3=cG
e4=cH
cI=L<<1
cN:if uint32(bs)<uint32(e4){goto cO
}
r=65535
cP:if uint32(r)<=55295{goto cQ
}
if uint32(r)<=65535{goto cR
}
if 1114111<uint32(r){bt=6052
goto C
}
iO=int32(*_u16(a,uint32(int32(uint32(r)>>10)&4194302)+uint32(_consts[147])))
iP=int32(*_u16(a,uint32(int32(uint32(r)>>4)&126+iO<<1)+uint32(_consts[148])))
bt=r&31+iP<<2
C:e7=1
iQ=int32(*_u16(a,uint32(bt<<(uint(e7)%32))+uint32(_consts[148])))
iR= *_i32(a,uint32(iQ<<2)+uint32(_consts[149]))
if iR&e7==0{goto cS
}
cT:cL=bs+1
iT= *_i32(a,uint32(l1)+8)
cM=int32(*_i16(a,uint32(l1)+4))
if cM<0{goto cU
}
cN=cM>>5
cV:if cL<cN{bs=cL
e3=cM
e4=cN
cI=cI+2
goto cN
}
aM=cL
ab:if b3!=0{goto ac
}
if aM!=L{goto ac
}
bE=0
D:kt=Fn35521(m,l+12)
a=m.M
ku=m.ExcPending
if ku!=0{goto a
}
m.G0=l+80
if bE==0{goto w
}
kv= *_i32(a,uint32(h)+8)
aW=kv
aX= -1
aY=Z
aZ=aa
goto n
bu:bQ=ay
goto bv
bw:u=B
S=az
ab=bR
goto v
cW:u=ea
S=a6+2
ab=0-eb
goto v
by:d9=1
ea=a6+d9
eb=d8-d9
hF=int32(*_u16(a,uint32(bS)))
if hF==J{a6=ea
bS=bS+2
d8=eb
goto bx
}
goto cW
bz:aT= -1
aU=Z
aV=aa
goto o
bA:hG= *_i32(a,uint32(l0)+100)
bU=int32(*_i16(a,uint32(l0)+96))
if bU<0{goto cX
}
bV=bU>>5
cY:if bV<=S{aT=ah
aU=Z
aV=aa
goto o
}
if uint32(S)<uint32(bV){goto cZ
}
ee=65535
c0:bW=ee&65535
if uint32(bW)<=127{goto c1
}
a7=38
c2:if a7==38{aT=ah
aU=Z
aV=aa
goto o
}
hJ= *_i32(a,uint32(l0)+100)
eh=int32(*_u16(a,uint32(l0)+96))
ei=base.I32_extend16_s(eh)
if ei<0{goto c3
}
ej=ei>>5
c4:ek=1
el=2
bX=S-ek
bY=S<<(uint(ek)%32)+el
c5:if uint32(bX+2)<uint32(ej){goto c6
}
en=65535
c7:eo=bX+1
if en&65535==bW{bX=eo
bY=bY+2
goto c5
}
ep=0
if a7!=38{goto c8
}
a8=ep
c9:if a8!=0{goto da
}
bZ=Z
db:hM= *_i32(a,uint32(h)+56)
if a8!=0{goto dc
}
b0=aa
dd:if a8!=0{goto de
}
a9=ah
df:if a9<0{aT=a9
aU=bZ
aV=b0
goto o
}
aA=a9
ba=bZ
bb=b0
goto bB
cX:bV=hG
goto cY
cZ:hH= *_i32(a,uint32(l0)+108)
if bU&2!=0{goto dg
}
ed=hH
dh:hI=int32(*_u16(a,uint32(S<<1+ed)))
ee=hI
goto c0
dg:ed=ay
goto dh
c1:ef=int32(*_u8(a,uint32(bW)+uint32(_consts[144])))
if ef==255{goto di
}
eg=ef
dj:a7=base.I32_extend8_s(eg)
goto c2
di:eg=38
goto dj
c3:ej=hJ
goto c4
c6:hK= *_i32(a,uint32(l0)+108)
if eh&el!=0{goto dk
}
em=hK
dl:hL=int32(*_u16(a,uint32(em+bY)))
en=hL
goto c7
dk:em=ay
goto dl
c8:g9=int64(1)<<(uint(base.I64_extend_i32_u(a7))%64)
ha=0
a8=base.B2i32(g9&17187585530!=ha)|base.B2i32(eo-u<3)&base.B2i32(g9&503840772!=ha)
goto c9
da:bZ=ep
goto db
dc:b0=hM
goto dd
de:a9=B
goto df
bC:eq=ab-ba
if eq==0{goto w
}
er=eq
b1=ba+1
goto bD
bH:b6=ev
goto bI
p: *_u16(a,uint32(l)+78)=uint16(bf)
h4=Fn35502(m,l+12,l+78,0,1)
a=m.M
h5=m.ExcPending
if h5!=0{goto a
}
h6= *_i32(a,uint32(k)+8)
h7=int32(*_u16(a,uint32(k)+4))
b9=h7
ca=h6
ey=be
bh=bg+1
goto bQ
bK:b8=k+6
goto bL
bM:if 127<uint32(aB){bf=aB
bg=T
goto p
}
h2=int32(*_u8(a,uint32(aB)+uint32(_consts[143])))
if h2!=0{aD=T
goto S
}
goto bN
bO:ex=39
h3=int32(*_u16(a,uint32(b8+aC<<1)))
if h3==ex{bf=ex
bg=aC
goto p
}
goto bP
bR:cb=ca
goto bS
bT:bi=h8
goto bU
bV:aF=l+18
goto bW
dm: *_i32(a,uint32(K)+8)=y
ii=eG|65504
*_u16(a,uint32(K)+4)=uint16(ii)
ch=y
goto b7
b4:if bi<=y{cg=y
goto b6
}
eG=int32(*_u16(a,uint32(K)+4))
if 1023<uint32(y){goto dm
}
cf=y
eH=eG
goto b5
bY:if y==1{goto dn
}
eC=int32(*_u16(a,uint32(aF+y<<1-4)))
if eC&64512!=55296{o=ai
bk=bj
goto y
}
o=ai+eC<<10-56613888
bk=y-2
goto y
dn:o=ai
bk=0
goto y
b0:ia=int32(*_u16(a,uint32(int32(uint32(o)>>4)&268435454)+uint32(_consts[146])))
bl=o&31+ia<<2
goto z
b1:if uint32(o)<56320{goto do
}
eE=0
dp:ib=int32(*_u16(a,uint32(int32(uint32(o)>>4)&268435454+eE)+uint32(_consts[146])))
bl=o&31+ib<<2
goto z
do:eE=640
goto dp
b2:if o==160{goto ad
}
if o==8239{goto ad
}
if o!=8199{cd=eD
goto T
}
ad:eF=0
goto b3
U:if aI==32{bn=aH
goto ce
}
ci=aH
p=aI
goto V
b9:ij=int32(*_u16(a,uint32(int32(uint32(p)>>4)&268435454)+uint32(_consts[146])))
bm=p&31+ij<<2
goto A
ca:if uint32(p)<56320{goto dq
}
eL=0
dr:ik=int32(*_u16(a,uint32(int32(uint32(p)>>4)&268435454+eL)+uint32(_consts[146])))
bm=p&31+ik<<2
goto A
dq:eL=640
goto dr
cb:if p==160{goto ae
}
if p==8239{goto ae
}
if p!=8199{cj=eK
goto W
}
ae:eM=0
goto cc
cf:cm=iq
goto cg
ci:ir= *_i32(a,uint32(l1)+16)
if eN&2!=0{goto ds
}
eP=ir
dt:is=int32(*_u16(a,uint32(eP+cn)))
q=is
goto cj
ds:eP=l1+6
goto dt
ck:it=int32(*_u16(a,uint32(int32(uint32(q)>>4)&268435454)+uint32(_consts[146])))
bq=q&31+it<<2
goto B
cl:if uint32(q)<56320{goto du
}
eR=0
dv:iu=int32(*_u16(a,uint32(int32(uint32(q)>>4)&268435454+eR)+uint32(_consts[146])))
bq=q&31+iu<<2
goto B
du:eR=640
goto dv
cm:if q==160{goto af
}
if q==8239{goto af
}
if q!=8199{co=eQ
goto X
}
af:eS=0
goto cn
co:cr=iy
goto cp
i:if 0<aQ{aS=aP
goto r
}
fA=0
jf= *_i32(a,uint32(k)+8)
cZ=int32(*_i16(a,uint32(k)+4))
if cZ<fA{goto dw
}
fB=cZ>>5
dx:if uint32(aD)<uint32(fB){goto dy
}
fD=65535
dz:fE=fD&65535
if uint32(fE)<=127{goto dA
}
bA=38
dB:if bA!=38{goto dC
}
c5=fA
dD:aR= *_i32(a,uint32(bc))
kn= *_i32(a,uint32(l1)+8)
c6=int32(*_i16(a,uint32(l1)+4))
if c6<0{goto dE
}
c7=c6>>5
dF:if c7<=aR{goto dG
}
fP=c6
c8=aR<<1
bD=aR
fQ=c7
dH:if uint32(bD)<uint32(fQ){goto dI
}
fS=65535
dJ:if c5==0{goto dK
}
kq=Fn35425(m,c5,fS)
a=m.M
kr=m.ExcPending
if kr!=0{goto a
}
if kq==0{aS=bD
goto r
}
c9=bD+1
ks= *_i32(a,uint32(l1)+8)
da=int32(*_i16(a,uint32(l1)+4))
if da<0{goto dL
}
db=da>>5
dM:if c9<db{fP=da
c8=c8+2
bD=c9
fQ=db
goto dH
}
aS=c9
r:fT=1
*_i32(a,uint32(b2))=aD-fT
*_i32(a,uint32(bc))=aS
bE=fT
goto D
cq:ct=iz
goto cr
cs:aP=aJ
aQ=0
goto i
dN:aP=fz
aQ=aO
goto i
cu:eW=iA
goto cv
ag:bu= *_i32(a,uint32(l1)+8)
ae=int32(*_i16(a,uint32(l1)+4))
bv=ae>>5
if ae<0{goto dO
}
bw=bv
dP:if z<bw{goto dQ
}
dR:if b3!=0{goto dS
}
dT:cW=0
if hT==cW{bE=cW
goto D
}
if hX!=0{aP=z
aQ=ad
goto i
}
bE=cW
goto D
cw:iB= *_i32(a,uint32(l)+28)
if eT&2!=0{goto dU
}
eX=iB
dV:iC=int32(*_u16(a,uint32(ac<<1+eX)))
aj=iC
goto cx
dU:eX=cu
goto dV
cy:iD=int32(*_u8(a,uint32(aj)+uint32(_consts[150])))
eY=int32(uint32(iD)>>2)&1
goto cz
cA:z=L
ad=ac
goto ag
cB:cz=iE
goto cC
cD:aL=cx
goto aa
cF:iF= *_i32(a,uint32(l)+28)
if eZ&2!=0{goto dW
}
e1=iF
dX:iG=int32(*_u16(a,uint32(e1+cA)))
ak=iG
goto cG
dW:e1=cu
goto dX
cH:iH=int32(*_u8(a,uint32(ak)+uint32(_consts[150])))
e2=int32(uint32(iH)>>2)&1
goto cI
cJ:cF=iI
goto cK
cL:cH=iJ
goto cM
cO:iK= *_i32(a,uint32(l1)+16)
if e3&2!=0{goto dY
}
e5=iK
dZ:iL=int32(*_u16(a,uint32(e5+cI)))
r=iL
goto cP
dY:e5=aK
goto dZ
cQ:iM=int32(*_u16(a,uint32(int32(uint32(r)>>4)&268435454)+uint32(_consts[148])))
bt=r&31+iM<<2
goto C
cR:if uint32(r)<56320{goto d0
}
e6=0
d1:iN=int32(*_u16(a,uint32(int32(uint32(r)>>4)&268435454+e6)+uint32(_consts[148])))
bt=r&31+iN<<2
goto C
d0:e6=640
goto d1
cS:cJ=0
if r<cJ{cK=cJ
goto ah
}
if uint32(r)<=255{goto d2
}
if 27<uint32(r-8206){cK=cJ
goto ah
}
cK=base.B2i32(uint32(r-8232)<4294967272)
ah:e8=cK
d3:if e8==0{aM=bs
goto ab
}
goto cT
d2:iS=int32(*_u8(a,uint32(r)+uint32(_consts[150])))
e8=int32(uint32(iS)>>2)&1
goto d3
cU:cN=iT
goto cV
ac:iU= *_i32(a,uint32(l)+20)
e9=int32(*_i16(a,uint32(l)+16))
if e9<0{goto d4
}
fa=e9>>5
d5:if fa<=aL{aP=aM
aQ=aL
goto i
}
z=aM
ad=aL
goto ag
d4:fa=iU
goto d5
E:fz=z+1
je= *_i32(a,uint32(l)+20)
cX=int32(*_i16(a,uint32(l)+16))
if cX<0{goto d6
}
cY=cX>>5
d7:if aO<cY{eT=cX
L=fz
ac=aO
eU=cY
goto ct
}
goto dN
d8:aO=ad+1
goto E
dO:bw=bu
goto dP
dQ:iV= *_i32(a,uint32(l)+20)
cO=int32(*_i16(a,uint32(l)+16))
if cO<0{goto d9
}
fb=cO>>5
ea:if uint32(ad)<uint32(fb){goto eb
}
fd=65535
ec:if uint32(z)<uint32(bw){goto ed
}
ff=65535
ee:if fd==ff&65535{goto d8
}
goto dR
d9:fb=iV
goto ea
eb:iW= *_i32(a,uint32(l)+28)
if cO&2!=0{goto ef
}
fc=iW
eg:iX=int32(*_u16(a,uint32(ad<<1+fc)))
fd=iX
goto ec
ef:fc=cu
goto eg
ed:iY= *_i32(a,uint32(l1)+16)
if ae&2!=0{goto eh
}
fe=iY
ei:iZ=int32(*_u16(a,uint32(z<<1+fe)))
ff=iZ
goto ee
eh:fe=aK
goto ei
dS:if uint32(bw)<=uint32(z){aN=ae
by=bv
bz=bu
goto F
}
i0= *_i32(a,uint32(bc))
if z!=i0{aN=ae
by=bv
bz=bu
goto F
}
i1= *_i32(a,uint32(l1)+16)
if ae&2!=0{goto ej
}
fg=i1
ek:i2=int32(*_u16(a,uint32(z<<1+fg)))
if i2!=46{aN=ae
by=bv
bz=bu
goto F
}
bx= *_i32(a,uint32(b2))
cP=0
if bx<=cP{goto el
}
fh=bx-1
i3= *_i32(a,uint32(k)+8)
cQ=int32(*_i16(a,uint32(k)+4))
if cQ<0{goto em
}
fi=cQ>>5
en:if uint32(fh)<uint32(fi){goto eo
}
cR=65535
ep:fk=Fn33464(m,cR)
a=m.M
if fk!=38{goto eq
}
ft=cP
er:fu=ft
es:if fu!=0{aO=ad
goto E
}
fv=int32(*_i16(a,uint32(l1)+4))
ja= *_i32(a,uint32(l1)+8)
aN=fv
by=fv>>5
bz=ja
F:if aN<0{goto et
}
fw=by
eu:if uint32(z)<uint32(fw){goto ev
}
al=65535
ew:cU=0
if al<cU{cV=cU
goto ai
}
if uint32(al)<=255{goto ex
}
if 27<uint32(al-8206){cV=cU
goto ai
}
cV=base.B2i32(uint32(al-8232)<4294967272)
ai:fy=cV
ey:if fy!=0{aO=ad
goto E
}
goto dT
ej:fg=aK
goto ek
el:fu=0
goto es
em:fi=i3
goto en
eo:i4= *_i32(a,uint32(k)+16)
if cQ&2!=0{goto ez
}
fj=i4
eA:i5=int32(*_u16(a,uint32(fh<<1+fj)))
cR=i5
goto ep
ez:fj=k+6
goto eA
eq:i6= *_i32(a,uint32(k)+8)
fl=int32(*_u16(a,uint32(k)+4))
fm=base.I32_extend16_s(fl)
if fm<0{goto eB
}
fn=fm>>5
eC:fo=2
cS=bx<<1-4
cT=cP
eD:if uint32(cT+(bx-fo))<uint32(fn){goto eE
}
fq=65535
eF:fr=cT-1
if fq&65535==cR{cS=cS-2
cT=fr
goto eD
}
fs=0
i9=Fn33465(m,fk,fs-fr)
a=m.M
ft=base.B2i32(i9==fs)
goto er
eB:fn=i6
goto eC
eE:i7= *_i32(a,uint32(k)+16)
if fl&fo!=0{goto eG
}
fp=i7
eH:i8=int32(*_u16(a,uint32(fp+cS)))
fq=i8
goto eF
eG:fp=k+6
goto eH
et:fw=bz
goto eu
ev:jb= *_i32(a,uint32(l1)+16)
if aN&2!=0{goto eI
}
fx=jb
eJ:jc=int32(*_u16(a,uint32(z<<1+fx)))
al=jc
goto ew
eI:fx=aK
goto eJ
ex:jd=int32(*_u8(a,uint32(al)+uint32(_consts[150])))
fy=int32(uint32(jd)>>2)&1
goto ey
d6:cY=je
goto d7
dw:fB=jf
goto dx
dy:jg= *_i32(a,uint32(k)+16)
if cZ&2!=0{goto eK
}
fC=jg
eL:jh=int32(*_u16(a,uint32(aD<<1+fC)))
fD=jh
goto dz
eK:fC=k+6
goto eL
dA:fF=int32(*_u8(a,uint32(fE)+uint32(_consts[144])))
if fF==255{goto eM
}
fG=fF
eN:bA=base.I32_extend8_s(fG)
goto dB
eM:fG=38
goto eN
dC:bB=0
ji=m.G0
U=ji-16
m.G0=U
*_i32(a,uint32(U)+12)=bB
jj= *(*int32)(unsafe.Add(a,_consts[151]))
if jj==2{goto aj
}
jk=Fn35370(m,28248480)
a=m.M
jl=m.ExcPending
if jl!=0{goto a
}
if jk==0{goto aj
}
Fn33793(m,26,21737)
a=m.M
jm=m.ExcPending
if jm!=0{goto a
}
n=Fn34278(m,12)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
if n!=0{goto eO
}
fM=7
*_i32(a,uint32(U)+12)=fM
fN=fM
eP: *(*int32)(unsafe.Add(a,_consts[152]))=fN
*(*int32)(unsafe.Add(a,_consts[153]))=n
Fn35371(m,28248480)
a=m.M
kg=m.ExcPending
if kg!=0{goto a
}
kh= *_i32(a,uint32(U)+12)
if kh<=0{goto ak
}
am=bB
j:m.G0=U+16
c5=am
goto dD
ak:c4= *(*int32)(unsafe.Add(a,_consts[153]))
if 26<uint32(bA){goto al
}
fO=int32(1)<<(uint(bA)%32)
if fO&98544==0{goto eQ
}
kl= *_i32(a,uint32(c4)+4)
am=kl
goto j
aj:ki= *(*int32)(unsafe.Add(a,_consts[152]))
if 0<ki{am=bB
goto j
}
kj= *_i32(a,uint32(U)+12)
if 0<kj{am=bB
goto j
}
goto ak
eO:bC=U+12
jo=m.G0
s=jo-96
m.G0=s
*_i32(a,uint32(n)+8)=0
*_i64(a,uint32(n))=0
fH=Fn34278(m,152)
a=m.M
jp=m.ExcPending
if jp!=0{goto a
}
if fH==0{goto eR
}
*_i32(a,uint32(s)+28)=25884676
C=s+32
jq=8
*_u16(a,uint32(C)+4)=uint16(jq)
*_i32(a,uint32(C))=26254004
c0= *_i32(a,uint32(s+28))
if c0==0{goto eS
}
js=int32(*_u16(a,uint32(c0+40)))
if js!=0{goto eT
}
ju=648
*_i32(a,uint32(C)+16)=c0
*_u16(a,uint32(C)+4)=uint16(ju)
*_i32(a,uint32(C)+12)=21
am:jv=Fn35481(m,fH,C,bC)
a=m.M
jw=m.ExcPending
if jw!=0{goto a
}
*_i32(a,uint32(n))=jv
jx=Fn35521(m,C)
a=m.M
jy=m.ExcPending
if jy!=0{goto a
}
jz= *_i32(a,uint32(s)+28)
*_i32(a,uint32(s)+16)=jz
eU:fI=Fn34278(m,152)
a=m.M
jA=m.ExcPending
if jA!=0{goto a
}
if fI==0{goto eV
}
*_i32(a,uint32(s)+24)=25884718
D=s+32
jB=8
*_u16(a,uint32(D)+4)=uint16(jB)
*_i32(a,uint32(D))=26254004
c1= *_i32(a,uint32(s+24))
if c1==0{goto eW
}
jD=int32(*_u16(a,uint32(c1+38)))
if jD!=0{goto eX
}
jF=616
*_i32(a,uint32(D)+16)=c1
*_u16(a,uint32(D)+4)=uint16(jF)
*_i32(a,uint32(D)+12)=20
an:jG=Fn35481(m,fI,D,bC)
a=m.M
jH=m.ExcPending
if jH!=0{goto a
}
*_i32(a,uint32(n)+4)=jG
jI=Fn35521(m,D)
a=m.M
jJ=m.ExcPending
if jJ!=0{goto a
}
jK= *_i32(a,uint32(s)+24)
*_i32(a,uint32(s)+12)=jK
eY:fJ=Fn34278(m,152)
a=m.M
jL=m.ExcPending
if jL!=0{goto a
}
if fJ==0{goto eZ
}
*_i32(a,uint32(s)+20)=25884758
E=s+32
jM=8
*_u16(a,uint32(E)+4)=uint16(jM)
*_i32(a,uint32(E))=26254004
c2= *_i32(a,uint32(s+20))
if c2==0{goto e0
}
jO=int32(*_u16(a,uint32(c2+28)))
if jO!=0{goto e1
}
jQ=456
*_i32(a,uint32(E)+16)=c2
*_u16(a,uint32(E)+4)=uint16(jQ)
*_i32(a,uint32(E)+12)=15
ao:jR=Fn35481(m,fJ,E,bC)
a=m.M
jS=m.ExcPending
if jS!=0{goto a
}
*_i32(a,uint32(n)+8)=jR
jT=Fn35521(m,E)
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
jV= *_i32(a,uint32(s)+20)
*_i32(a,uint32(s)+8)=jV
e2:c3= *_i32(a,uint32(n))
if c3!=0{goto e3
}
e4: *_i32(a,uint32(n))=0
fK= *_i32(a,uint32(n)+4)
if fK!=0{goto e5
}
e6: *_i32(a,uint32(n)+4)=0
fL= *_i32(a,uint32(n)+8)
if fL!=0{goto e7
}
e8: *_i32(a,uint32(bC))=7
*_i32(a,uint32(n)+8)=0
e9:m.G0=s+96
kf= *_i32(a,uint32(U)+12)
fN=kf
goto eP
eR: *_i32(a,uint32(n))=0
goto eU
eS:jr=2
*_u16(a,uint32(C)+4)=uint16(jr)
goto am
eT:jt=1
*_u16(a,uint32(C)+4)=uint16(jt)
*_i64(a,uint32(C)+12)=0
goto am
eV: *_i32(a,uint32(n)+4)=0
goto eY
eW:jC=2
*_u16(a,uint32(D)+4)=uint16(jC)
goto an
eX:jE=1
*_u16(a,uint32(D)+4)=uint16(jE)
*_i64(a,uint32(D)+12)=0
goto an
eZ: *_i32(a,uint32(n)+8)=0
goto e2
e0:jN=2
*_u16(a,uint32(E)+4)=uint16(jN)
goto ao
e1:jP=1
*_u16(a,uint32(E)+4)=uint16(jP)
*_i64(a,uint32(E)+12)=0
goto ao
e3:jW= *_i32(a,uint32(n)+4)
if jW==0{goto ap
}
jX= *_i32(a,uint32(n)+8)
if jX==0{goto ap
}
jY=Fn35455(m,c3)
a=m.M
jZ=m.ExcPending
if jZ!=0{goto a
}
j0= *_i32(a,uint32(n)+4)
j1=Fn35455(m,j0)
a=m.M
j2=m.ExcPending
if j2!=0{goto a
}
j3= *_i32(a,uint32(n)+8)
j4=Fn35455(m,j3)
a=m.M
j5=m.ExcPending
if j5!=0{goto a
}
goto e9
ap:j6=Fn35414(m,c3)
a=m.M
j7=m.ExcPending
if j7!=0{goto a
}
Fn33742(m,j6)
a=m.M
j8=m.ExcPending
if j8!=0{goto a
}
goto e4
e5:j9=Fn35414(m,fK)
a=m.M
ka=m.ExcPending
if ka!=0{goto a
}
Fn33742(m,j9)
a=m.M
kb=m.ExcPending
if kb!=0{goto a
}
goto e6
e7:kc=Fn35414(m,fL)
a=m.M
kd=m.ExcPending
if kd!=0{goto a
}
Fn33742(m,kc)
a=m.M
ke=m.ExcPending
if ke!=0{goto a
}
goto e8
al:km= *_i32(a,uint32(c4)+8)
am=km
goto j
eQ:if fO&100663310==0{goto al
}
kk= *_i32(a,uint32(c4))
am=kk
goto j
dE:c7=kn
goto dF
dG:aS=aR
goto r
dI:ko= *_i32(a,uint32(l1)+16)
if fP&2!=0{goto fa
}
fR=ko
fb:kp=int32(*_u16(a,uint32(fR+c8)))
fS=kp
goto dJ
fa:fR=aK
goto fb
dK:aS=aR
goto r
dL:db=ks
goto dM
bG:bF=u+1
kx= *_i32(a,uint32(l0)+100)
dd=int32(*_i16(a,uint32(l0)+96))
if dd<0{goto fc
}
de=dd>>5
fd:if de<=bF{dn=u
goto aq
}
if uint32(bF)<uint32(de){goto fe
}
an=65535
ff:df=0
if an<df{dg=df
goto ar
}
if uint32(an)<=255{goto fg
}
if 27<uint32(an-8206){dg=df
goto ar
}
dg=base.B2i32(uint32(an-8232)<4294967272)
ar:fW=dg
fh:if fW==0{dn=u
goto aq
}
bG=bF
dh=u<<1+4
fi:di=bG+1
kB= *_i32(a,uint32(l0)+100)
dj=int32(*_i16(a,uint32(l0)+96))
if dj<0{goto fj
}
dk=dj>>5
fk:if di<dk{goto fl
}
fm: *_i32(a,uint32(h)+8)=bG
dn=bG
aq:fZ=dn
f0=fU
goto R
fc:de=kx
goto fd
fe:ky= *_i32(a,uint32(l0)+108)
if dd&2!=0{goto fn
}
fV=ky
fo:kz=int32(*_u16(a,uint32(bF<<1+fV)))
an=kz
goto ff
fn:fV=ay
goto fo
fg:kA=int32(*_u8(a,uint32(an)+uint32(_consts[150])))
fW=int32(uint32(kA)>>2)&1
goto fh
fj:dk=kB
goto fk
fl:if uint32(di)<uint32(dk){goto fp
}
ao=65535
fq:dl=0
if ao<dl{dm=dl
goto as
}
if uint32(ao)<=255{goto fr
}
if 27<uint32(ao-8206){dm=dl
goto as
}
dm=base.B2i32(uint32(ao-8232)<4294967272)
as:fY=dm
fs:if fY!=0{bG=di
dh=dh+2
goto fi
}
goto fm
fp:kC= *_i32(a,uint32(l0)+108)
if dj&2!=0{goto ft
}
fX=kC
fu:kD=int32(*_u16(a,uint32(fX+dh)))
ao=kD
goto fq
ft:fX=ay
goto fu
fr:kE=int32(*_u8(a,uint32(ao)+uint32(_consts[150])))
fY=int32(uint32(kE)>>2)&1
goto fs
bE:dq=kF
goto bF
aR:f1=kH
goto aS
aT:f2=l1+6
goto aU
aV:a0=kO
goto aW
aX:gh=0
goto a4
aY:f5=kP
goto aZ
a0:kQ= *_i32(a,uint32(k)+16)
if dt&2!=0{goto fv
}
f6=kQ
fw:kR=int32(*_u16(a,uint32(f4<<1+f6)))
du=kR
goto a1
fv:f6=k+6
goto fw
a2:kS= *_i32(a,uint32(k)+8)
f8=int32(*_u16(a,uint32(k)+4))
f9=base.I32_extend16_s(f8)
if f9<0{goto fx
}
ga=f9>>5
fy:gb=2
dv=a0<<1-4
dw=ds
fz:if uint32(dw+(a0-gb))<uint32(ga){goto fA
}
gd=65535
fB:ge=dw-1
if gd&65535==du{dv=dv-2
dw=ge
goto fz
}
gf=0
kV=Fn33465(m,f7,gf-ge)
a=m.M
gg=base.B2i32(kV==gf)
goto a3
fx:ga=kS
goto fy
fA:kT= *_i32(a,uint32(k)+16)
if f8&gb!=0{goto fC
}
gc=kT
fD:kU=int32(*_u16(a,uint32(gc+dv)))
gd=kU
goto fB
fC:gc=k+6
goto fD
I:mC=int32(*_u8(a,uint32(j)+140))
if mC&8!=0{gr=1
goto fE
}
mD=int32(*_u8(a,uint32(j+11)+100))
gr=base.B2i32(mD!=0)
fE:if gr!=0{goto fF
}
gs=Fn31686(m,j,10,i+60)
a=m.M
mG=m.ExcPending
if mG!=0{goto a
}
if gs!=0{goto fG
}
gt=12
fH:au=gt
fI:if 10<uint32(au-13){goto fJ
}
gu=0
fK:if gu==0{goto fL
}
mI=Fn31686(m,j,12,i+60)
a=m.M
mJ=m.ExcPending
if mJ!=0{goto a
}
av=i+60
gV=float64(-1)
mK= *_i32(a,uint32(av))
if 0<mK{a2=gV
goto s
}
mL= *_i32(a,uint32(av))
if mL<=0{goto fM
}
fN:dF= -1
at:f=dF
d:nu= *_i32(a,uint32(av))
if nu<=0{goto fO
}
fP:dI= -1
au:g=dI
e:od= *_i32(a,uint32(av))
if 0<od{a2=gV
goto s
}
gW=base.F64_mul(base.F64_convert_i32_s(g+f),float64(0.5))
if f<=g{a2=gW
goto s
}
dT=base.F64_add(gW,float64(12))
if base.F64_ge(dT,float64(24))==0{a2=dT
goto s
}
a2=base.F64_add(dT,float64(-24))
s:oe= *_i32(a,uint32(i)+60)
if 0<oe{goto g
}
if au!=12{goto fQ
}
gz=0
fR:gX=base.F64_sub(base.F64_add(base.F64_div(base.F64_convert_i32_s(mI),float64(60)),base.F64_convert_i32_s(gz)),a2)
if base.F64_ge(gX,float64(-6))==0{goto av
}
if base.F64_lt(gX,float64(6))==0{goto av
}
Fn31688(m,j,9,0)
a=m.M
of=m.ExcPending
if of!=0{goto a
}
goto g
a7:switch b{case 0:dz=b
goto J
case 1:goto fS
default:}
gl= *_i32(a,uint32(c)+4)
gm= *_i32(a,uint32(c)+96)
if base.B2i32(b==gl)&base.B2i32(gm==b)==0{goto fT
}
k3= *_i32(a,uint32(c)+92)
if b!=k3{d=23
goto b
}
k4= *_i32(a,uint32(c)+88)
if b!=k4{d=22
goto b
}
k5= *_i32(a,uint32(c)+84)
if b!=k5{d=21
goto b
}
k6= *_i32(a,uint32(c)+80)
if b!=k6{d=20
goto b
}
k7= *_i32(a,uint32(c)+76)
if b!=k7{d=19
goto b
}
k8= *_i32(a,uint32(c)+72)
if b!=k8{d=18
goto b
}
k9= *_i32(a,uint32(c)+68)
if b!=k9{d=17
goto b
}
la= *_i32(a,uint32(c)+64)
if b!=la{d=16
goto b
}
lb= *_i32(a,uint32(c)+60)
if b!=lb{d=15
goto b
}
lc= *_i32(a,uint32(c)+56)
if b!=lc{d=14
goto b
}
ld= *_i32(a,uint32(c)+52)
if b!=ld{d=13
goto b
}
le= *_i32(a,uint32(c)+48)
if b!=le{d=12
goto b
}
lf= *_i32(a,uint32(c)+44)
if b!=lf{d=11
goto b
}
lg= *_i32(a,uint32(c)+40)
if b!=lg{d=10
goto b
}
lh= *_i32(a,uint32(c)+36)
if b!=lh{d=9
goto b
}
li= *_i32(a,uint32(c)+32)
if b!=li{d=8
goto b
}
lj= *_i32(a,uint32(c)+28)
if b!=lj{d=7
goto b
}
lk= *_i32(a,uint32(c)+24)
if b!=lk{d=6
goto b
}
ll= *_i32(a,uint32(c)+20)
if b!=ll{d=5
goto b
}
lm= *_i32(a,uint32(c)+16)
if b!=lm{d=4
goto b
}
ln= *_i32(a,uint32(c)+12)
if b!=ln{d=3
goto b
}
lo= *_i32(a,uint32(c)+8)
if lo==b{goto aw
}
d=2
goto b
fS:d=12
goto b
aw: *_i32(a,uint32(at))=1
goto a8
fU:lp= *_i32(a,uint32(c)+8)
if b==lp{d=1
goto b
}
lq= *_i32(a,uint32(c)+12)
if b==lq{d=2
goto b
}
lr= *_i32(a,uint32(c)+16)
if b==lr{d=3
goto b
}
ls= *_i32(a,uint32(c)+20)
if b==ls{d=4
goto b
}
lt= *_i32(a,uint32(c)+24)
if b==lt{d=5
goto b
}
lu= *_i32(a,uint32(c)+28)
if b==lu{d=6
goto b
}
lv= *_i32(a,uint32(c)+32)
if b==lv{d=7
goto b
}
lw= *_i32(a,uint32(c)+36)
if b==lw{d=8
goto b
}
lx= *_i32(a,uint32(c)+40)
if b==lx{d=9
goto b
}
ly= *_i32(a,uint32(c)+44)
if b==ly{d=10
goto b
}
lz= *_i32(a,uint32(c)+48)
if b==lz{d=11
goto b
}
lA= *_i32(a,uint32(c)+52)
if b==lA{d=12
goto b
}
lB= *_i32(a,uint32(c)+56)
if b==lB{d=13
goto b
}
lC= *_i32(a,uint32(c)+60)
if b==lC{d=14
goto b
}
lD= *_i32(a,uint32(c)+64)
if b==lD{d=15
goto b
}
lE= *_i32(a,uint32(c)+68)
if b==lE{d=16
goto b
}
lF= *_i32(a,uint32(c)+72)
if b==lF{d=17
goto b
}
lG= *_i32(a,uint32(c)+76)
if b==lG{d=18
goto b
}
lH= *_i32(a,uint32(c)+80)
if b==lH{d=19
goto b
}
lI= *_i32(a,uint32(c)+84)
if b==lI{d=20
goto b
}
lJ= *_i32(a,uint32(c)+88)
if b==lJ{d=21
goto b
}
dx= *_i32(a,uint32(c)+92)
lK=base.B2i32(dx==b)
if dx==b{goto fV
}
dy=23
fW:if dx==b{d=dy
goto b
}
if b==gm{dz=dy
goto J
}
goto aw
fT:if b!=gl{goto fU
}
d=0
goto b
fV:dy=22
goto fW
a9:switch b{case 0:dC=b
goto K
case 1:goto fX
default:}
gn= *_i32(a,uint32(c)+4)
gp= *_i32(a,uint32(c)+96)
if base.B2i32(b==gn)&base.B2i32(gp==b)==0{goto fY
}
lM= *_i32(a,uint32(c)+8)
if b!=lM{e=1
goto c
}
lN= *_i32(a,uint32(c)+12)
if b!=lN{e=2
goto c
}
lO= *_i32(a,uint32(c)+16)
if b!=lO{e=3
goto c
}
lP= *_i32(a,uint32(c)+20)
if b!=lP{e=4
goto c
}
lQ= *_i32(a,uint32(c)+24)
if b!=lQ{e=5
goto c
}
lR= *_i32(a,uint32(c)+28)
if b!=lR{e=6
goto c
}
lS= *_i32(a,uint32(c)+32)
if b!=lS{e=7
goto c
}
lT= *_i32(a,uint32(c)+36)
if b!=lT{e=8
goto c
}
lU= *_i32(a,uint32(c)+40)
if b!=lU{e=9
goto c
}
lV= *_i32(a,uint32(c)+44)
if b!=lV{e=10
goto c
}
lW= *_i32(a,uint32(c)+48)
if b!=lW{e=11
goto c
}
lX= *_i32(a,uint32(c)+52)
if b!=lX{e=12
goto c
}
lY= *_i32(a,uint32(c)+56)
if b!=lY{e=13
goto c
}
lZ= *_i32(a,uint32(c)+60)
if b!=lZ{e=14
goto c
}
l4= *_i32(a,uint32(c)+64)
if b!=l4{e=15
goto c
}
l5= *_i32(a,uint32(c)+68)
if b!=l5{e=16
goto c
}
l6= *_i32(a,uint32(c)+72)
if b!=l6{e=17
goto c
}
l7= *_i32(a,uint32(c)+76)
if b!=l7{e=18
goto c
}
l8= *_i32(a,uint32(c)+80)
if b!=l8{e=19
goto c
}
l9= *_i32(a,uint32(c)+84)
if b!=l9{e=20
goto c
}
ma= *_i32(a,uint32(c)+88)
if b!=ma{e=21
goto c
}
mb= *_i32(a,uint32(c)+92)
if mb==b{goto ax
}
e=22
goto c
fX:e=12
goto c
ax: *_i32(a,uint32(at))=1
goto ba
fZ:mc= *_i32(a,uint32(c)+92)
if b==mc{e=23
goto c
}
md= *_i32(a,uint32(c)+88)
if b==md{e=22
goto c
}
me= *_i32(a,uint32(c)+84)
if b==me{e=21
goto c
}
mf= *_i32(a,uint32(c)+80)
if b==mf{e=20
goto c
}
mg= *_i32(a,uint32(c)+76)
if b==mg{e=19
goto c
}
mh= *_i32(a,uint32(c)+72)
if b==mh{e=18
goto c
}
mi= *_i32(a,uint32(c)+68)
if b==mi{e=17
goto c
}
mj= *_i32(a,uint32(c)+64)
if b==mj{e=16
goto c
}
mk= *_i32(a,uint32(c)+60)
if b==mk{e=15
goto c
}
ml= *_i32(a,uint32(c)+56)
if b==ml{e=14
goto c
}
mm= *_i32(a,uint32(c)+52)
if b==mm{e=13
goto c
}
mn= *_i32(a,uint32(c)+48)
if b==mn{e=12
goto c
}
mo= *_i32(a,uint32(c)+44)
if b==mo{e=11
goto c
}
mp= *_i32(a,uint32(c)+40)
if b==mp{e=10
goto c
}
mq= *_i32(a,uint32(c)+36)
if b==mq{e=9
goto c
}
mr= *_i32(a,uint32(c)+32)
if b==mr{e=8
goto c
}
ms= *_i32(a,uint32(c)+28)
if b==ms{e=7
goto c
}
mt= *_i32(a,uint32(c)+24)
if b==mt{e=6
goto c
}
mu= *_i32(a,uint32(c)+20)
if b==mu{e=5
goto c
}
mv= *_i32(a,uint32(c)+16)
if b==mv{e=4
goto c
}
mw= *_i32(a,uint32(c)+12)
if b==mw{e=3
goto c
}
dA= *_i32(a,uint32(c)+8)
mx=base.B2i32(dA==b)
if dA==b{goto f0
}
dB=1
f1:if dA==b{e=dB
goto c
}
if b==gn{dC=dB
goto K
}
goto ax
fY:if b!=gp{goto fZ
}
e=24
goto c
f0:dB=2
goto f1
bb:gq=30
goto bc
fF:mE=Fn31686(m,j,11,i+60)
a=m.M
mF=m.ExcPending
if mF!=0{goto a
}
au=mE
goto fI
fG:gt=gs
goto fH
fJ:gu=au
goto fK
fL:Fn31688(m,j,11,au)
a=m.M
mH=m.ExcPending
if mH!=0{goto a
}
goto g
fM:switch b{case 0:dF=b
goto at
case 1:goto f2
default:}
gv= *_i32(a,uint32(c)+4)
gw= *_i32(a,uint32(c)+96)
if base.B2i32(b==gv)&base.B2i32(gw==b)==0{goto f3
}
mM= *_i32(a,uint32(c)+92)
if b!=mM{f=23
goto d
}
mN= *_i32(a,uint32(c)+88)
if b!=mN{f=22
goto d
}
mO= *_i32(a,uint32(c)+84)
if b!=mO{f=21
goto d
}
mP= *_i32(a,uint32(c)+80)
if b!=mP{f=20
goto d
}
mQ= *_i32(a,uint32(c)+76)
if b!=mQ{f=19
goto d
}
mR= *_i32(a,uint32(c)+72)
if b!=mR{f=18
goto d
}
mS= *_i32(a,uint32(c)+68)
if b!=mS{f=17
goto d
}
mT= *_i32(a,uint32(c)+64)
if b!=mT{f=16
goto d
}
mU= *_i32(a,uint32(c)+60)
if b!=mU{f=15
goto d
}
mV= *_i32(a,uint32(c)+56)
if b!=mV{f=14
goto d
}
mW= *_i32(a,uint32(c)+52)
if b!=mW{f=13
goto d
}
mX= *_i32(a,uint32(c)+48)
if b!=mX{f=12
goto d
}
mY= *_i32(a,uint32(c)+44)
if b!=mY{f=11
goto d
}
mZ= *_i32(a,uint32(c)+40)
if b!=mZ{f=10
goto d
}
m0= *_i32(a,uint32(c)+36)
if b!=m0{f=9
goto d
}
m1= *_i32(a,uint32(c)+32)
if b!=m1{f=8
goto d
}
m2= *_i32(a,uint32(c)+28)
if b!=m2{f=7
goto d
}
m3= *_i32(a,uint32(c)+24)
if b!=m3{f=6
goto d
}
m4= *_i32(a,uint32(c)+20)
if b!=m4{f=5
goto d
}
m5= *_i32(a,uint32(c)+16)
if b!=m5{f=4
goto d
}
m6= *_i32(a,uint32(c)+12)
if b!=m6{f=3
goto d
}
m7= *_i32(a,uint32(c)+8)
if m7==b{goto ay
}
f=2
goto d
f2:f=12
goto d
ay: *_i32(a,uint32(av))=1
goto fN
f4:m8= *_i32(a,uint32(c)+8)
if b==m8{f=1
goto d
}
m9= *_i32(a,uint32(c)+12)
if b==m9{f=2
goto d
}
na= *_i32(a,uint32(c)+16)
if b==na{f=3
goto d
}
nb= *_i32(a,uint32(c)+20)
if b==nb{f=4
goto d
}
nc= *_i32(a,uint32(c)+24)
if b==nc{f=5
goto d
}
nd= *_i32(a,uint32(c)+28)
if b==nd{f=6
goto d
}
ne= *_i32(a,uint32(c)+32)
if b==ne{f=7
goto d
}
nf= *_i32(a,uint32(c)+36)
if b==nf{f=8
goto d
}
ng= *_i32(a,uint32(c)+40)
if b==ng{f=9
goto d
}
nh= *_i32(a,uint32(c)+44)
if b==nh{f=10
goto d
}
ni= *_i32(a,uint32(c)+48)
if b==ni{f=11
goto d
}
nj= *_i32(a,uint32(c)+52)
if b==nj{f=12
goto d
}
nk= *_i32(a,uint32(c)+56)
if b==nk{f=13
goto d
}
nl= *_i32(a,uint32(c)+60)
if b==nl{f=14
goto d
}
nm= *_i32(a,uint32(c)+64)
if b==nm{f=15
goto d
}
nn= *_i32(a,uint32(c)+68)
if b==nn{f=16
goto d
}
no= *_i32(a,uint32(c)+72)
if b==no{f=17
goto d
}
np= *_i32(a,uint32(c)+76)
if b==np{f=18
goto d
}
nq= *_i32(a,uint32(c)+80)
if b==nq{f=19
goto d
}
nr= *_i32(a,uint32(c)+84)
if b==nr{f=20
goto d
}
ns= *_i32(a,uint32(c)+88)
if b==ns{f=21
goto d
}
dD= *_i32(a,uint32(c)+92)
nt=base.B2i32(dD==b)
if dD==b{goto f5
}
dE=23
f6:if dD==b{f=dE
goto d
}
if b==gw{dF=dE
goto at
}
goto ay
f3:if b!=gv{goto f4
}
f=0
goto d
f5:dE=22
goto f6
fO:switch b{case 0:dI=b
goto au
case 1:goto f7
default:}
gx= *_i32(a,uint32(c)+4)
gy= *_i32(a,uint32(c)+96)
if base.B2i32(b==gx)&base.B2i32(gy==b)==0{goto f8
}
nv= *_i32(a,uint32(c)+8)
if b!=nv{g=1
goto e
}
nw= *_i32(a,uint32(c)+12)
if b!=nw{g=2
goto e
}
nx= *_i32(a,uint32(c)+16)
if b!=nx{g=3
goto e
}
ny= *_i32(a,uint32(c)+20)
if b!=ny{g=4
goto e
}
nz= *_i32(a,uint32(c)+24)
if b!=nz{g=5
goto e
}
nA= *_i32(a,uint32(c)+28)
if b!=nA{g=6
goto e
}
nB= *_i32(a,uint32(c)+32)
if b!=nB{g=7
goto e
}
nC= *_i32(a,uint32(c)+36)
if b!=nC{g=8
goto e
}
nD= *_i32(a,uint32(c)+40)
if b!=nD{g=9
goto e
}
nE= *_i32(a,uint32(c)+44)
if b!=nE{g=10
goto e
}
nF= *_i32(a,uint32(c)+48)
if b!=nF{g=11
goto e
}
nG= *_i32(a,uint32(c)+52)
if b!=nG{g=12
goto e
}
nH= *_i32(a,uint32(c)+56)
if b!=nH{g=13
goto e
}
nI= *_i32(a,uint32(c)+60)
if b!=nI{g=14
goto e
}
nJ= *_i32(a,uint32(c)+64)
if b!=nJ{g=15
goto e
}
nK= *_i32(a,uint32(c)+68)
if b!=nK{g=16
goto e
}
nL= *_i32(a,uint32(c)+72)
if b!=nL{g=17
goto e
}
nM= *_i32(a,uint32(c)+76)
if b!=nM{g=18
goto e
}
nN= *_i32(a,uint32(c)+80)
if b!=nN{g=19
goto e
}
nO= *_i32(a,uint32(c)+84)
if b!=nO{g=20
goto e
}
nP= *_i32(a,uint32(c)+88)
if b!=nP{g=21
goto e
}
nQ= *_i32(a,uint32(c)+92)
if nQ==b{goto az
}
g=22
goto e
f7:g=12
goto e
az: *_i32(a,uint32(av))=1
goto fP
f9:nR= *_i32(a,uint32(c)+92)
if b==nR{g=23
goto e
}
nS= *_i32(a,uint32(c)+88)
if b==nS{g=22
goto e
}
nT= *_i32(a,uint32(c)+84)
if b==nT{g=21
goto e
}
nU= *_i32(a,uint32(c)+80)
if b==nU{g=20
goto e
}
nV= *_i32(a,uint32(c)+76)
if b==nV{g=19
goto e
}
nW= *_i32(a,uint32(c)+72)
if b==nW{g=18
goto e
}
nX= *_i32(a,uint32(c)+68)
if b==nX{g=17
goto e
}
nY= *_i32(a,uint32(c)+64)
if b==nY{g=16
goto e
}
nZ= *_i32(a,uint32(c)+60)
if b==nZ{g=15
goto e
}
n0= *_i32(a,uint32(c)+56)
if b==n0{g=14
goto e
}
n1= *_i32(a,uint32(c)+52)
if b==n1{g=13
goto e
}
n2= *_i32(a,uint32(c)+48)
if b==n2{g=12
goto e
}
n3= *_i32(a,uint32(c)+44)
if b==n3{g=11
goto e
}
n4= *_i32(a,uint32(c)+40)
if b==n4{g=10
goto e
}
n5= *_i32(a,uint32(c)+36)
if b==n5{g=9
goto e
}
n6= *_i32(a,uint32(c)+32)
if b==n6{g=8
goto e
}
n7= *_i32(a,uint32(c)+28)
if b==n7{g=7
goto e
}
n8= *_i32(a,uint32(c)+24)
if b==n8{g=6
goto e
}
n9= *_i32(a,uint32(c)+20)
if b==n9{g=5
goto e
}
oa= *_i32(a,uint32(c)+16)
if b==oa{g=4
goto e
}
ob= *_i32(a,uint32(c)+12)
if b==ob{g=3
goto e
}
dG= *_i32(a,uint32(c)+8)
oc=base.B2i32(dG==b)
if dG==b{goto ga
}
dH=1
gb:if dG==b{g=dH
goto e
}
if b==gx{dI=dH
goto au
}
goto az
f8:if b!=gy{goto f9
}
g=24
goto e
ga:dH=2
goto gb
av:Fn31688(m,j,9,1)
a=m.M
og=m.ExcPending
if og!=0{goto a
}
goto g
fQ:gz=au
goto fR
bd:oh= *_i32(a,uint32(j))
oi= *_i32(a,uint32(oh)+12)
bH=m.T0[oi].(func(*base.Module,int32)int32)(m,j)
a=m.M
oj=m.ExcPending
if oj!=0{goto a
}
if bH==0{goto gc
}
px=Fn31681(m,bH,i+60)
a=m.M
ok=m.ExcPending
if ok!=0{goto a
}
ol=int32(*_u8(a,uint32(l0)+352))
if ol==0{goto aA
}
py= *_f64(a,uint32(l0)+328)
if base.F64_lt(px,py)==0{goto aA
}
om= *_i32(a,uint32(l0)+340)
Fn31688(m,j,1,om+100)
a=m.M
on=m.ExcPending
if on!=0{goto a
}
aA:oo= *_i32(a,uint32(bH))
op= *_i32(a,uint32(oo)+4)
m.T0[op].(func(*base.Module,int32))(m,bH)
a=m.M
oq=m.ExcPending
if oq!=0{goto a
}
or= *_i32(a,uint32(i)+40)
gC=or
goto be
gc: *_i32(a,uint32(i)+60)=7
t=j
O=af
x=i
G=ap
H=aq
P=ar
Q=as
goto f
bf: *_i32(a,uint32(i)+60)=7
t=j
O=af
x=i
G=ap
H=aq
P=ar
Q=as
goto f
bh:oG= *_i32(a,uint32(w))
gE= *_i32(a,uint32(oG)+80)
oH= *_i32(a,uint32(i)+40)
if oH==1{goto gd
}
m.T0[gE].(func(*base.Module,int32,float64,int32,int32,int32,int32,int32))(m,w,bL,7,15,i+36,i+32,i+60)
a=m.M
oJ=m.ExcPending
if oJ!=0{goto a
}
goto L
gd:m.T0[gE].(func(*base.Module,int32,float64,int32,int32,int32,int32,int32))(m,w,bL,5,13,i+36,i+32,i+60)
a=m.M
oI=m.ExcPending
if oI!=0{goto a
}
goto L
bi:oO= *_i32(a,uint32(i)+36)
F=i+8
hb=0
*_i64(a,uint32(F)+8)=hb
*_i64(a,uint32(F)+16)=hb
*_i32(a,uint32(F))=25887940
ax=base.F64_add(bL,base.F64_convert_i32_s(oO))
gY=base.F64_add(ax,float64(9.4608e+11))
if base.F64_lt(ax,gY)==0{goto aB
}
gZ=ax
ge:oP= *_i32(a,uint32(w))
oQ= *_i32(a,uint32(oP)+56)
oR=m.T0[oQ].(func(*base.Module,int32,float64,int32,int32)int32)(m,w,gZ,0,F)
a=m.M
oS=m.ExcPending
if oS!=0{goto a
}
if oR==0{goto aB
}
oT= *_i32(a,uint32(F)+20)
gG= *_i32(a,uint32(oT)+72)
if gG!=0{dJ=gG
goto aC
}
g0= *_f64(a,uint32(F)+8)
if base.F64_lt(g0,gY)!=0{gZ=g0
goto ge
}
aB:g1=base.F64_add(ax,float64(-9.4608e+11))
if base.F64_gt(ax,g1)==0{goto aD
}
g2=ax
gf:oU= *_i32(a,uint32(w))
oV= *_i32(a,uint32(oU)+60)
oW=m.T0[oV].(func(*base.Module,int32,float64,int32,int32)int32)(m,w,g2,1,F)
a=m.M
oX=m.ExcPending
if oX!=0{goto a
}
if oW==0{goto aD
}
oY= *_i32(a,uint32(F)+16)
gH= *_i32(a,uint32(oY)+72)
if gH!=0{dJ=gH
goto aC
}
pz= *_f64(a,uint32(F)+8)
g3=base.F64_add(pz,float64(-1))
if base.F64_gt(g3,g1)!=0{g2=g3
goto gf
}
aD:oZ= *_i32(a,uint32(w))
o0= *_i32(a,uint32(oZ)+52)
o1=m.T0[o0].(func(*base.Module,int32)int32)(m,w)
a=m.M
o2=m.ExcPending
if o2!=0{goto a
}
dJ=o1
aC:o3=Fn33785(m,F)
a=m.M
o4=m.ExcPending
if o4!=0{goto a
}
dK=dJ
goto bj
bk:gI=dK
goto bl
gg: *_i32(a,uint32(bI))=1
goto h
bm:g4=float64(1.838821689216e+17)
if base.F64_gt(bM,g4)!=0{goto gh
}
g5=float64(-1.84303902528e+17)
if base.F64_lt(bM,g5)!=0{goto gi
}
pk=Fn34592(m,bM)
a=m.M
if pk!=0{goto gg
}
pl=int32(*_u8(a,uint32(t)+140))
dU=bM
dM=pl
aE: *_f64(a,uint32(t)+128)=dU
pm=dM&240|9
*_u8(a,uint32(t)+140)=uint8(pm)
base.MemoryFill(m,t+4,int32(0),int32(120))
pn=2
*_u8(a,uint32(t)+124)=uint8(pn)
goto h
gh:gJ=int32(*_u8(a,uint32(t)+140))
if gJ&16!=0{dU=g4
dM=gJ
goto aE
}
*_i32(a,uint32(bI))=1
goto h
gi:gK=int32(*_u8(a,uint32(t)+140))
if gK&16!=0{dU=g5
dM=gK
goto aE
}
*_i32(a,uint32(bI))=1
goto h
bn:po= *_i32(a,uint32(H))
pp= *_i32(a,uint32(po)+4)
m.T0[pp].(func(*base.Module,int32))(m,H)
a=m.M
pq=m.ExcPending
if pq!=0{goto a
}
goto N
goto N
}
func Fn38016(m*base.Module,l0 int32,l1 int32,l2 int32)float64{a:=m.M
var f,gW,b,dn,o,z,bq,gX,gY,gZ,g0,am,br,bs,g1,g2 int32
var g3,g4,N,d,do,bt,g5,g6,g7,g8,dp,bu,g9,ha,hb,hc int32
var dq,bv,hd,he,hf,hg,dr,ds,bw,hh,hi,hj,hk,dt,bx,hl int32
var hm,hn,ho,du,by,hp,hq,hr,hs,dv,bz,ht,hu,hv,hw,dw int32
var aN,dx,hx,hy,bA,hz,hA,hB,hC,dy,bB,hD,hE,hF,hG,dz int32
var bC,hH,hI,hJ,hK,dA,hL,aO,bD,hM,hN,hO,hP,O,hQ,hR int32
var hS,hT,hU,hV,hW,hX,hY,bE,hZ,h0,h1,h2,dB,bF,h3,h4 int32
var h5,h6,bG,bH,h7,h8,h9,ia,dC,an,bI,ib,ic,id,ie,dD int32
var bJ,ig,ih,ii,ij,bK,bL,ik,il,im,in,bM,dE,aP,aQ,aR int32
var q,aS,E,r,P,dF,dG,dH,aT,dI,dJ,dK,bN,bO,bP,bQ int32
var bR,bS,bT,io,ip,iq,ir,bU,is,it,iu,dL,dM,dN,Q,iv int32
var iw,ix,iy,iz,dO,dP,dQ,dR,bV,dS,dT,dU,aU,i,dV,dW int32
var dX,dY,ao,dZ,j,d0,d1,d2,d3,ap,d4,d5,aV,bW,iA,iB int32
var bX,d6,iC,iD,d7,d8,aq,bY,iE,iF,iG,iH,bZ,d9,b0,b1 int32
var iI,iJ,iK,iL,b2,b3,iM,iN,iO,iP,b4,ea,A,ar,aW,as int32
var at,eb,iQ,au,b5,b6,R,B,s,S,T,ec,ed,iR,ee,ef int32
var b7,iS,eg,iT,U,V,W,X,Y,b8,iU,iV,iW,iX,F,b9 int32
var eh,ca,ei,aX,aY,aZ,cb,iY,iZ,ej,ek,cc,cd,ce,cf,i0 int32
var cg,ch,ci,cj,i1,i2,i3,i4,i5,i6,G,a0,ck,cl,el,em int32
var en,eo,ep,eq,er,es,et,eu,cm,ev,ew,ex,ey,ez,eA,cn int32
var C,i7,i8,i9,eB,eC,eD,ja,co,eE,Z,eF,jb,eG,cp,cq int32
var eH,a1,cr,jc,a2,cs,a3,eI,ct,eJ,eK,eL,eM,a4,a5,cu int32
var eN,cv,cw,cx,eO,eP,eQ,aa,eR,av,eS,a6,cy,jd,t,eT int32
var eU,ab,eV,a7,eW,cz,eX,eY,eZ,cA,e0,e1,je,jf,e2,e3 int32
var e,e4,e5,cB,cC,e6,e7,cD,p,u,H,e8,cE,e9,jg,I int32
var cF,fa,a8,fb,a9,cG,fc,fd,fe,ff,ac,aw,cH,fg,fh,ba int32
var cI,jh,fi,fj,fk,fl,fm,ji,bb,ax,D,ad,fn,fo,fp,bc int32
var jj,fq,ay,fr,fs,jk,ae,jl,k,ft,fu,fv,fw,az,l,fx int32
var fy,fz,fA,aA,fB,cJ,fC,fD,fE,fF,cK,bd,fG,fH,fI,cL int32
var be,fJ,fK,cM,fL,fM,bf,fN,cN,cO,cP,g,fO,fP,fQ,fR int32
var aB int32
var J,fS,v,K,fT,fU,cQ,cR,cS,cT,fV,aC,fW,fX,cU,cV float64
var fY,fZ,aD,f0,cW,cX,f1,f2,bg,f3,f4,aE,f5,af,f6,f7 float64
var aF,w,cY,f8,f9,aG,ga,cZ,gb,gc,aH,bh,gd,ge,ag,L float64
var gf,gg,x,gh,gi,c0,bi,c1,aI,gj,gk,aJ,c float64
var n,jm,jn,gl,jo,gm,gn,bj,h,bk,c2,c3,jp,gp,gq,gr int64
var gs,gt,gu,gv,gw,gx,gy,gz,jq,gA,jr,c4,gB,bl,gC,gD int64
var c5,gE,js,gF,gG,aK,ah,ai,bm,aj,ak,gH,aL,bn,gI,c6 int64
var jt,c7,c8,c9,ju,da,db,y,dc,jv,bo,gJ,gK,dd,aM,de int64
var al,gL,gM,gN,gO,df,gP,gQ,gR,dg,dh,di,gS,gT,dj,dk int64
var bp,dl,gU,dm,gV int64
f=0
J=float64(0)
n=0
gW=m.G0
b=gW-512
m.G0=b
switch l1{case 0:dn=f
o=24
z= -149
goto e
case 1,2:goto aa
default:c=J
}
b:m.G0=b+512
return c
e:bq= *_i32(a,uint32(l0)+4)
gX= *_i32(a,uint32(l0)+92)
if bq!=gX{goto ab
}
gZ=Fn37976(m,l0)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
am=gZ
ac:if uint32(am-9)<5{goto e
}
switch am-32{case 0:goto e
default:case 11,13:goto ad
}
N=am
d=1
z:do=N& -33
if do==73{goto ae
}
if do!=78{goto af
}
bA= *_i32(a,uint32(l0)+4)
hz= *_i32(a,uint32(l0)+92)
if bA!=hz{goto ag
}
hB=Fn37976(m,l0)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
dy=hB
ah:if dy&-33!=65{goto d
}
bB= *_i32(a,uint32(l0)+4)
hD= *_i32(a,uint32(l0)+92)
if bB!=hD{goto ai
}
hF=Fn37976(m,l0)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
dz=hF
aj:if dz&-33!=78{goto d
}
bC= *_i32(a,uint32(l0)+4)
hH= *_i32(a,uint32(l0)+92)
if bC!=hH{goto ak
}
hJ=Fn37976(m,l0)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
dA=hJ
al:if dA==40{goto am
}
fS=math.Float64frombits(uint64(0x7ff8000000000000))
jn= *_i64(a,uint32(l0)+96)
if jn<0{c=fS
goto b
}
hL= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=hL-1
c=fS
goto b
aa:dn=1
o=53
z= -1074
goto e
ad:if am==45{goto an
}
br=1
ao:bs= *_i32(a,uint32(l0)+4)
g1= *_i32(a,uint32(l0)+92)
if bs!=g1{goto ap
}
g3=Fn37976(m,l0)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
N=g3
d=br
goto z
ab: *_i32(a,uint32(l0)+4)=bq+1
gY=int32(*_u8(a,uint32(bq)))
am=gY
goto ac
a:return float64(0)
an:br= -1
goto ao
ap: *_i32(a,uint32(l0)+4)=bs+1
g2=int32(*_u8(a,uint32(bs)))
N=g2
d=br
goto z
af:if N==48{goto aq
}
bX=0-z
d6=bX-o
if N==46{bZ=bX
d9=f
b0=d6
goto A
}
A=N
aK=n
ar=f
aW=bX
as=f
at=d6
r: *_i32(a,uint32(b))=0
eb=A-48
iQ=base.B2i32(A==46)
if A==46{goto B
}
if uint32(eb)<=9{goto B
}
ca=A
gH=aK
ei=ar
aX=f
aY=f
aL=n
aZ=f
cb=as
ar:if ei!=0{goto as
}
bn=aL
at:if cb==0{goto C
}
if ca&-33!=69{goto C
}
gI=Fn38017(m,l0,l2)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
if gI!=int64(-9223372036854775807-1){c7=gI
goto D
}
if l2==0{goto au
}
c6=0
jt= *_i64(a,uint32(l0)+96)
if jt<c6{c7=c6
goto D
}
iZ= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=iZ-1
c7=c6
D:y=bn+c7
G=aX
a0=aY
dc=aL
ck=aZ
av:cl= *_i32(a,uint32(b))
if cl==0{goto aw
}
if 9<dc{goto s
}
if y!=dc{goto s
}
if dn|base.B2i32(int32(uint32(cl)>>(uint(o)%32))==0)!=1{goto s
}
c=base.F64_mul(base.F64_convert_i32_s(d),base.F64_convert_i32_u(cl))
goto b
d:jo= *_i64(a,uint32(l0)+96)
if 0<=jo{goto ax
}
ay: *(*int32)(unsafe.Add(a,_consts[154]))=28
*_i64(a,uint32(l0)+96)=0
hW= *_i32(a,uint32(l0)+40)
hX= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(l0)+104)=base.I64_extend_i32_s(hW-hX)
hY= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+92)=hY
c=J
goto b
ae:bt= *_i32(a,uint32(l0)+4)
g5= *_i32(a,uint32(l0)+92)
if bt!=g5{goto az
}
g7=Fn37976(m,l0)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
dp=g7
aA:if dp&-33!=78{goto d
}
bu= *_i32(a,uint32(l0)+4)
g9= *_i32(a,uint32(l0)+92)
if bu!=g9{goto aB
}
hb=Fn37976(m,l0)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
dq=hb
aC:if dq&-33!=70{goto d
}
bv= *_i32(a,uint32(l0)+4)
hd= *_i32(a,uint32(l0)+92)
if bv!=hd{goto aD
}
hf=Fn37976(m,l0)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
dr=hf
aE:ds=dr& -33
if ds==73{goto aF
}
dx= -3
aG:jm= *_i64(a,uint32(l0)+96)
if jm<0{goto f
}
hx= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=hx-1
if l2==0{goto f
}
if ds!=73{goto f
}
hy= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=hy+dx+3
f:c=base.F64_promote_f32(base.F32_mul(base.F32_convert_i32_s(d),math.Float32frombits(uint32(0x7f800000))))
goto b
az: *_i32(a,uint32(l0)+4)=bt+1
g6=int32(*_u8(a,uint32(bt)))
dp=g6
goto aA
aB: *_i32(a,uint32(l0)+4)=bu+1
ha=int32(*_u8(a,uint32(bu)))
dq=ha
goto aC
aD: *_i32(a,uint32(l0)+4)=bv+1
he=int32(*_u8(a,uint32(bv)))
dr=he
goto aE
aF:bw= *_i32(a,uint32(l0)+4)
hh= *_i32(a,uint32(l0)+92)
if bw!=hh{goto aH
}
hj=Fn37976(m,l0)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
dt=hj
aI:if dt&-33!=78{aN= -4
goto t
}
bx= *_i32(a,uint32(l0)+4)
hl= *_i32(a,uint32(l0)+92)
if bx!=hl{goto aJ
}
hn=Fn37976(m,l0)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
du=hn
aK:if du&-33!=73{aN= -5
goto t
}
by= *_i32(a,uint32(l0)+4)
hp= *_i32(a,uint32(l0)+92)
if by!=hp{goto aL
}
hr=Fn37976(m,l0)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
dv=hr
aM:if dv&-33!=84{aN= -6
goto t
}
bz= *_i32(a,uint32(l0)+4)
ht= *_i32(a,uint32(l0)+92)
if bz!=ht{goto aN
}
hv=Fn37976(m,l0)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
dw=hv
aO:if dw&-33==89{goto f
}
aN= -7
t:if l2==0{goto d
}
dx=aN
goto aG
aH: *_i32(a,uint32(l0)+4)=bw+1
hi=int32(*_u8(a,uint32(bw)))
dt=hi
goto aI
aJ: *_i32(a,uint32(l0)+4)=bx+1
hm=int32(*_u8(a,uint32(bx)))
du=hm
goto aK
aL: *_i32(a,uint32(l0)+4)=by+1
hq=int32(*_u8(a,uint32(by)))
dv=hq
goto aM
aN: *_i32(a,uint32(l0)+4)=bz+1
hu=int32(*_u8(a,uint32(bz)))
dw=hu
goto aO
ag: *_i32(a,uint32(l0)+4)=bA+1
hA=int32(*_u8(a,uint32(bA)))
dy=hA
goto ah
ai: *_i32(a,uint32(l0)+4)=bB+1
hE=int32(*_u8(a,uint32(bB)))
dz=hE
goto aj
am:aO=1
aP:bD= *_i32(a,uint32(l0)+4)
hM= *_i32(a,uint32(l0)+92)
if bD!=hM{goto aQ
}
hO=Fn37976(m,l0)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
O=hO
aR:if uint32(O-48)<10{goto u
}
if uint32(O-65)<26{goto u
}
if O==95{goto u
}
if 26<=uint32(O-97){goto aS
}
u:aO=aO+1
goto aP
ak: *_i32(a,uint32(l0)+4)=bC+1
hI=int32(*_u8(a,uint32(bC)))
dA=hI
goto al
aS:if O==41{goto aT
}
gl= *_i64(a,uint32(l0)+96)
if 0<=gl{goto aU
}
aV:if l2!=0{goto aW
}
*(*int32)(unsafe.Add(a,_consts[154]))=28
*_i64(a,uint32(l0)+96)=0
hS= *_i32(a,uint32(l0)+40)
hT= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(l0)+104)=base.I64_extend_i32_s(hS-hT)
hU= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+92)=hU
c=J
goto b
aQ: *_i32(a,uint32(l0)+4)=bD+1
hN=int32(*_u8(a,uint32(bD)))
O=hN
goto aR
aT:c=math.Float64frombits(uint64(0x7ff8000000000000))
goto b
aU:hQ= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=hQ-1
goto aV
aW:if aO==0{goto aX
}
if gl<0{goto aY
}
hR= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=hR-aO
c=math.Float64frombits(uint64(0x7ff8000000000000))
goto b
aX:c=math.Float64frombits(uint64(0x7ff8000000000000))
goto b
aY:c=math.Float64frombits(uint64(0x7ff8000000000000))
goto b
ax:hV= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=hV-1
goto ay
A:b1= *_i32(a,uint32(l0)+4)
iI= *_i32(a,uint32(l0)+92)
if b1!=iI{goto aZ
}
iK=Fn37976(m,l0)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
b2=iK
a0:if b2!=48{goto a1
}
gF=n
a2:b3= *_i32(a,uint32(l0)+4)
iM= *_i32(a,uint32(l0)+92)
if b3!=iM{goto a3
}
iO=Fn37976(m,l0)
a=m.M
iP=m.ExcPending
if iP!=0{goto a
}
b4=iO
a4:gG=gF-1
if b4==48{gF=gG
goto a2
}
ea=1
A=b4
aK=gG
ar=ea
aW=bZ
as=ea
at=b0
goto r
E:d8=bW-o
aq=d7
F:if aq!=48{goto a5
}
bY= *_i32(a,uint32(l0)+4)
iE= *_i32(a,uint32(l0)+92)
if bY!=iE{goto a6
}
iG=Fn37976(m,l0)
a=m.M
iH=m.ExcPending
if iH!=0{goto a
}
aq=iG
goto F
a7:iC=Fn37976(m,l0)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
d7=iC
goto E
aq:bE= *_i32(a,uint32(l0)+4)
hZ= *_i32(a,uint32(l0)+92)
if bE!=hZ{goto a8
}
h1=Fn37976(m,l0)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
dB=h1
a9:if dB&-33==88{goto ba
}
d4= *_i32(a,uint32(l0)+4)
js= *_i64(a,uint32(l0)+96)
if 0<=js{goto bb
}
aV=d4
bc:bW=0-z
iA= *_i32(a,uint32(l0)+92)
if aV==iA{goto a7
}
*_i32(a,uint32(l0)+4)=aV+1
iB=int32(*_u8(a,uint32(aV)))
d7=iB
goto E
a8: *_i32(a,uint32(l0)+4)=bE+1
h0=int32(*_u8(a,uint32(bE)))
dB=h0
goto a9
ba:bF= *_i32(a,uint32(l0)+4)
h3= *_i32(a,uint32(l0)+92)
if bF!=h3{goto bd
}
h5=Fn37976(m,l0)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
bG=h5
be:switch bG-46{case 0:dD=0
goto G
default:aP=bG
aQ=f
aR=f
bj=n
case 2:goto bf
}
v:q=aP
aS=aQ
v=J
h=n
E=f
r=f
K=float64(1)
P=aR
bk=bj
H:dF=q-48
if uint32(dF)<10{dH=q
goto I
}
dG=q|32
if base.B2i32(q!=46)&base.B2i32(5<uint32(dG-97))!=0{goto J
}
if q!=46{dH=dG
goto I
}
if P!=0{goto J
}
bP=aS
cS=v
c2=h
bQ=E
bR=r
cT=K
bS=1
c3=h
bg:bT= *_i32(a,uint32(l0)+4)
io= *_i32(a,uint32(l0)+92)
if bT!=io{goto bh
}
iq=Fn37976(m,l0)
a=m.M
ir=m.ExcPending
if ir!=0{goto a
}
q=iq
aS=bP
v=cS
h=c2
E=bQ
r=bR
K=cT
P=bS
bk=c3
goto H
c:c=af
goto b
G:bJ= *_i32(a,uint32(l0)+4)
ig= *_i32(a,uint32(l0)+92)
if bJ!=ig{goto bi
}
ii=Fn37976(m,l0)
a=m.M
ij=m.ExcPending
if ij!=0{goto a
}
bK=ii
bj:if bK!=48{goto bk
}
gm=n
bl:bL= *_i32(a,uint32(l0)+4)
ik= *_i32(a,uint32(l0)+92)
if bL!=ik{goto bm
}
im=Fn37976(m,l0)
a=m.M
in=m.ExcPending
if in!=0{goto a
}
bM=im
bn:gn=gm-1
if bM==48{gm=gn
goto bl
}
dE=1
aP=bM
aQ=dE
aR=dE
bj=gn
goto v
bf:bH= *_i32(a,uint32(l0)+4)
h7= *_i32(a,uint32(l0)+92)
if bH!=h7{goto bo
}
h9=Fn37976(m,l0)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
dC=h9
bp:an=dC
K:if an!=48{goto bq
}
bI= *_i32(a,uint32(l0)+4)
ib= *_i32(a,uint32(l0)+92)
if bI!=ib{goto br
}
id=Fn37976(m,l0)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
an=id
goto K
bd: *_i32(a,uint32(l0)+4)=bF+1
h4=int32(*_u8(a,uint32(bF)))
bG=h4
goto be
bo: *_i32(a,uint32(l0)+4)=bH+1
h8=int32(*_u8(a,uint32(bH)))
dC=h8
goto bp
bs:aP=an
aQ=1
aR=f
bj=n
goto v
bq:if an!=46{goto bs
}
dD=1
goto G
br: *_i32(a,uint32(l0)+4)=bI+1
ic=int32(*_u8(a,uint32(bI)))
an=ic
goto K
bi: *_i32(a,uint32(l0)+4)=bJ+1
ih=int32(*_u8(a,uint32(bJ)))
bK=ih
goto bj
bk:aP=bK
aQ=dD
aR=1
bj=n
goto v
bm: *_i32(a,uint32(l0)+4)=bL+1
il=int32(*_u8(a,uint32(bL)))
bM=il
goto bn
bt:if aS==0{goto bu
}
if 7<h{Q=r
goto L
}
gp=0
gq=(gp-h)&7
if gq==gp{goto bv
}
dL=r
gr=h
gs=gq
bw:gt=1
gu=gr+gt
dM=dL<<4
gv=gs-gt
if gv!=0{dL=dM
gr=gu
gs=gv
goto bw
}
dN=dM
gw=gu
bx:if uint64(h-1)<7{Q=dN
goto L
}
gx=gw-8
by:gy=gx+8
if gy!=0{gx=gy
goto by
}
Q=0
L:if q&-33==80{goto bz
}
gA=0
jr= *_i64(a,uint32(l0)+96)
if jr<gA{c4=gA
goto M
}
bA:iz= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=iz-1
bB:c4=0
M:if Q==0{af=base.F64_copysign(float64(0),base.F64_convert_i32_s(d))
goto c
}
if P!=0{goto bC
}
gB=h
bD:bl=gB<<2+c4-32
if base.I64_extend_i32_u(0-z)<bl{goto bE
}
if base.I64_extend_i32_s(z-106)<=bl{goto bF
}
*(*int32)(unsafe.Add(a,_consts[154]))=68
f5=float64(2.2250738585072014e-308)
af=base.F64_mul(base.F64_mul(base.F64_convert_i32_s(d),f5),f5)
goto c
J:goto bt
I:if 57<q{goto bG
}
aT=dF
bH:if h<=7{goto bI
}
if uint64(h)<=13{goto bJ
}
dI=0
dJ=base.B2i32(aT==dI)|base.B2i32(E!=dI)
if dJ!=0{goto bK
}
fU=base.F64_add(base.F64_mul(K,float64(0.5)),v)
bL:if dJ!=0{goto bM
}
dK=1
bN:cQ=fU
bN=dK
bO=r
cR=K
N:bP=1
cS=cQ
c2=h+1
bQ=bN
bR=bO
cT=cR
bS=P
c3=bk
goto bg
bG:aT=dH-87
goto bH
bI:cQ=v
bN=E
bO=aT+r<<4
cR=K
goto N
bJ:fT=base.F64_mul(K,float64(0.0625))
cQ=base.F64_add(base.F64_mul(base.F64_convert_i32_s(aT),fT),v)
bN=E
bO=r
cR=fT
goto N
bK:fU=v
goto bL
bM:dK=E
goto bN
bh: *_i32(a,uint32(l0)+4)=bT+1
ip=int32(*_u8(a,uint32(bT)))
q=ip
aS=bP
v=cS
h=c2
E=bQ
r=bR
K=cT
P=bS
bk=c3
goto H
bu:jp= *_i64(a,uint32(l0)+96)
if 0<=jp{goto bO
}
if l2!=0{goto w
}
bP: *_i64(a,uint32(l0)+96)=0
is= *_i32(a,uint32(l0)+40)
it= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(l0)+104)=base.I64_extend_i32_s(is-it)
iu= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+92)=iu
w:af=base.F64_copysign(float64(0),base.F64_convert_i32_s(d))
goto c
bO:bU= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bU-1
if l2==0{goto bP
}
*_i32(a,uint32(l0)+4)=bU-2
if P==0{goto w
}
*_i32(a,uint32(l0)+4)=bU-3
goto w
bv:dN=r
gw=h
goto bx
bz:gz=Fn38017(m,l0,l2)
a=m.M
iv=m.ExcPending
if iv!=0{goto a
}
if gz!=int64(-9223372036854775807-1){c4=gz
goto M
}
if l2==0{*_i64(a,uint32(l0)+96)=0
iw= *_i32(a,uint32(l0)+40)
ix= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(l0)+104)=base.I64_extend_i32_s(iw-ix)
iy= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+92)=iy
af=float64(0)
goto c
}
jq= *_i64(a,uint32(l0)+96)
if 0<=jq{goto bA
}
goto bB
bC:gB=bk
goto bD
bE: *(*int32)(unsafe.Add(a,_consts[154]))=68
fV=float64(1.7976931348623157e+308)
af=base.F64_mul(base.F64_mul(base.F64_convert_i32_s(d),fV),fV)
goto c
bF:if 0<=Q{goto bQ
}
cU=v
c5=bl
bV=Q
bR:gE=c5+base.I64_extend_i32_u(32-z)
dS=base.I32_wrap_i64(gE)
dT=0
if dT<dS{goto bS
}
dU=dT
bT:if gE<base.I64_extend_i32_u(o){goto bU
}
aU=o
bV:if 53<=uint32(aU){goto bW
}
cV=float64(1)
i=84-aU
if 1024<=i{goto bX
}
if-1023<i{aD=cV
ao=i
goto g
}
fZ=base.F64_mul(cV,float64(2.004168360008973e-292))
if 4294965304<uint32(i){goto bY
}
dX= -2960
if uint32(i)<=uint32(dX){goto bZ
}
dY=i
b0:aD=base.F64_mul(fZ,float64(2.004168360008973e-292))
ao=dY+1938
g:f0=base.F64_convert_i32_s(d)
cW=f0
cX=base.F64_copysign(base.F64_mul(aD,base.F64_reinterpret_i64(base.I64_extend_i32_u(ao+1023)<<52)),f0)
b1:f1=float64(0)
dZ=base.B2i32(bV&1==0)&(base.B2i32(uint32(aU)<32)&base.F64_ne(cU,f1))
if dZ!=0{goto b2
}
f2=cU
b3:bg=base.F64_sub(base.F64_add(base.F64_mul(cW,f2),base.F64_add(base.F64_mul(cW,base.F64_convert_i32_u(dZ|bV)),cX)),cX)
if base.F64_eq(bg,float64(0))!=0{goto b4
}
b5:j=base.I32_wrap_i64(c5)
if 1024<=j{goto b6
}
if-1023<j{aE=bg
ap=j
goto h
}
f4=base.F64_mul(bg,float64(2.004168360008973e-292))
if 4294965304<uint32(j){goto b7
}
d2= -2960
if uint32(j)<=uint32(d2){goto b8
}
d3=j
b9:aE=base.F64_mul(f4,float64(2.004168360008973e-292))
ap=d3+1938
h:af=base.F64_mul(aE,base.F64_reinterpret_i64(base.I64_extend_i32_u(ap+1023)<<52))
goto c
bQ:aC=v
gC=bl
dO=Q
ca:dP=dO<<1
dQ=base.F64_ge(aC,float64(0.5))
dR=dP|dQ
if dQ!=0{goto cb
}
fW=aC
cc:fX=base.F64_add(aC,fW)
gD=gC-1
if 0<=dP{aC=fX
gC=gD
dO=dR
goto ca
}
cU=fX
c5=gD
bV=dR
goto bR
cb:fW=base.F64_add(aC,float64(-1))
goto cc
bS:dU=dS
goto bT
bU:aU=dU
goto bV
bW:cW=base.F64_convert_i32_s(d)
cX=float64(0)
goto b1
bX:fY=base.F64_mul(cV,float64(8.98846567431158e+307))
if uint32(i)<2047{goto cd
}
dV=3069
if uint32(dV)<=uint32(i){goto ce
}
dW=i
cf:aD=base.F64_mul(fY,float64(8.98846567431158e+307))
ao=dW-2046
goto g
cd:aD=fY
ao=i-1023
goto g
ce:dW=dV
goto cf
bY:aD=fZ
ao=i+969
goto g
bZ:dY=dX
goto b0
b2:f2=f1
goto b3
b4: *(*int32)(unsafe.Add(a,_consts[154]))=68
goto b5
b6:f3=base.F64_mul(bg,float64(8.98846567431158e+307))
if uint32(j)<2047{goto cg
}
d0=3069
if uint32(d0)<=uint32(j){goto ch
}
d1=j
ci:aE=base.F64_mul(f3,float64(8.98846567431158e+307))
ap=d1-2046
goto h
cg:aE=f3
ap=j-1023
goto h
ch:d1=d0
goto ci
b7:aE=f4
ap=j+969
goto h
b8:d3=d2
goto b9
bb:d5=d4-1
*_i32(a,uint32(l0)+4)=d5
aV=d5
goto bc
cj:A=aq
aK=n
ar=f
aW=bW
as=1
at=d8
goto r
a5:if aq!=46{goto cj
}
bZ=bW
d9=1
b0=d8
goto A
a6: *_i32(a,uint32(l0)+4)=bY+1
iF=int32(*_u8(a,uint32(bY)))
aq=iF
goto F
aZ: *_i32(a,uint32(l0)+4)=b1+1
iJ=int32(*_u8(a,uint32(b1)))
b2=iJ
goto a0
a1:A=b2
aK=n
ar=1
aW=bZ
as=d9
at=b0
goto r
a3: *_i32(a,uint32(l0)+4)=b3+1
iN=int32(*_u8(a,uint32(b3)))
b4=iN
goto a4
au: *_i64(a,uint32(l0)+96)=0
i4= *_i32(a,uint32(l0)+40)
i5= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(l0)+104)=base.I64_extend_i32_s(i4-i5)
i6= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+92)=i6
c=J
goto b
x:if cg==0{y=da
G=ch
a0=ci
dc=db
ck=cj
goto av
}
*(*int32)(unsafe.Add(a,_consts[154]))=28
*_i64(a,uint32(l0)+96)=0
i1= *_i32(a,uint32(l0)+40)
i2= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(l0)+104)=base.I64_extend_i32_s(i1-i2)
i3= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+92)=i3
c=J
goto b
O:ju= *_i64(a,uint32(l0)+96)
if ju<0{cg=cc
da=c8
ch=cd
ci=ce
db=c9
cj=cf
goto x
}
i0= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=i0-1
cg=cc
da=c8
ch=cd
ci=ce
db=c9
cj=cf
goto x
B:au=A
b5=iQ
b6=eb
ah=aK
R=ar
B=f
s=f
ai=n
S=f
T=as
P:if b5&1!=0{goto ck
}
bm=ai+1
if s<=124{goto cl
}
if au==48{aj=ah
U=R
V=B
W=s
ak=bm
X=S
Y=T
goto y
}
iT= *_i32(a,uint32(b)+496)
*_i32(a,uint32(b)+496)=iT|1
aj=ah
U=R
V=B
W=s
ak=bm
X=1116
Y=T
y:b8= *_i32(a,uint32(l0)+4)
iU= *_i32(a,uint32(l0)+92)
if b8!=iU{goto cm
}
iW=Fn37976(m,l0)
a=m.M
iX=m.ExcPending
if iX!=0{goto a
}
F=iW
cn:b9=F-48
eh=base.B2i32(F==46)
if F==46{au=F
b5=eh
b6=b9
ah=aj
R=U
B=V
s=W
ai=ak
S=X
T=Y
goto P
}
if uint32(b9)<10{au=F
b5=eh
b6=b9
ah=aj
R=U
B=V
s=W
ai=ak
S=X
T=Y
goto P
}
ca=F
gH=aj
ei=U
aX=V
aY=W
aL=ak
aZ=X
cb=Y
goto ar
ck:if R!=0{cc=base.B2i32(T==0)
c8=ah
cd=B
ce=s
c9=ai
cf=S
goto O
}
aj=ai
U=1
V=B
W=s
ak=ai
X=S
Y=T
goto y
cl:if au==48{goto co
}
ec=base.I32_wrap_i64(bm)
cp:ed=b+s<<2
if B!=0{goto cq
}
ee=b6
cr: *_i32(a,uint32(ed))=ee
ef=1
b7=B+ef
iS=base.B2i32(b7==9)
if b7==9{goto cs
}
eg=b7
ct:aj=ah
U=R
V=eg
W=iS+s
ak=bm
X=ec
Y=ef
goto y
co:ec=S
goto cp
cq:iR= *_i32(a,uint32(ed))
ee=au+iR*10-48
goto cr
cs:eg=0
goto ct
cm: *_i32(a,uint32(l0)+4)=b8+1
iV=int32(*_u8(a,uint32(b8)))
F=iV
goto cn
as:bn=gH
goto at
C:ej=0
ek=base.B2i32(cb==ej)
if ca<ej{cg=ek
da=bn
ch=aX
ci=aY
db=aL
cj=aZ
goto x
}
cc=ek
c8=bn
cd=aX
ce=aY
c9=aL
cf=aZ
goto O
aw:c=base.F64_copysign(float64(0),base.F64_convert_i32_s(d))
goto b
s:if base.I64_extend_i32_u(int32(uint32(aW)>>1))<y{goto cu
}
if y<base.I64_extend_i32_s(z-106){goto cv
}
if G!=0{goto cw
}
cn=a0
cx:C=base.I32_wrap_i64(y)
if 9<=ck{goto i
}
if 17<y{goto i
}
if C<ck{goto i
}
if y==9{goto cy
}
if y<=8{goto cz
}
eB=o+C*-3+27
eC= *_i32(a,uint32(b))
if int32(uint32(eC)>>(uint(eB)%32))!=0{goto cA
}
eD=0
cB:if eD!=0{goto i
}
ja= *_i32(a,uint32(C<<2)+uint32(_consts[155]))
c=base.F64_mul(base.F64_mul(base.F64_convert_i32_s(d),base.F64_convert_i32_u(eC)),base.F64_convert_i32_s(ja))
goto b
cu: *(*int32)(unsafe.Add(a,_consts[154]))=68
f6=float64(1.7976931348623157e+308)
c=base.F64_mul(base.F64_mul(base.F64_convert_i32_s(d),f6),f6)
goto b
cv: *(*int32)(unsafe.Add(a,_consts[154]))=68
f7=float64(2.2250738585072014e-308)
c=base.F64_mul(base.F64_mul(base.F64_convert_i32_s(d),f7),f7)
goto b
cw:if G<=8{goto cC
}
cD:cn=a0+1
goto cx
cC:el=b+a0<<2
em= *_i32(a,uint32(el))
en=(1-G)&7
if en==0{goto cE
}
eo=em
ep=G
eq=en
cF:er=1
es=ep+er
et=eo*10
eu=eq-er
if eu!=0{eo=et
ep=es
eq=eu
goto cF
}
cm=et
ev=es
cG:if 7<=uint32(G-2){goto cH
}
eA=cm
cI: *_i32(a,uint32(el))=eA
goto cD
cE:cm=em
ev=G
goto cG
cH:ew=cm
ex=ev-9
cJ:ey=ew*100000000
ez=ex+8
if ez!=0{ew=ey
ex=ez
goto cJ
}
eA=ey
goto cI
i:co=cn<<2+b+4
eE=cn+1
cK:Z=eE-1
eF=co-4
jb= *_i32(a,uint32(co-8))
if jb==0{co=eF
eE=Z
goto cK
}
eG=0
cp=base.I32_rem_s(C,int32(9))
if cp==eG{goto cL
}
if y<0{goto cM
}
cq=cp
cN:if Z==0{goto cO
}
a1=0
cr= *_i32(a,uint32((a1-cq)<<2)+uint32(_consts[156]))
jc=base.I32_div_s(int32(1000000000),cr)
a2=b
cs=a1
a3=a1
eI=a1
ct=C
cP:eJ= *_i32(a,uint32(a2))
eK=base.I32_div_u_s(eJ,cr)
eL=eK+eI
*_i32(a,uint32(a2))=eL
eM=base.B2i32(eL==0)&base.B2i32(cs==a3)
if eM!=0{goto cQ
}
a4=a3
cR:if eM!=0{goto cS
}
a5=ct
cT:cu=(eJ-cr*eK)*jc
eN=cs+1
if Z!=eN{a2=a2+4
cs=eN
a3=a4
eI=cu
ct=a5
goto cP
}
if cu==0{cv=a4
cw=Z
cx=a5
goto Q
}
*_i32(a,uint32(eF))=cu
cv=a4
cw=Z+1
cx=a5
Q:eO=cv
eP=cw
eQ=cx-cq+9
cU:aa=eO
eR=eP
av=eQ
eS=eG
cV:a6=eR
cy=eS
cW:if base.B2i32(av<18)==0{goto cX
}
cY:t=a6
eT=a6+127
eU=0
cZ:ab=eT&127
eV=b+ab<<2
jv=int64(*_u32(a,uint32(eV)))
bo=base.I64_extend_i32_u(eU)+jv<<29
if uint64(bo)<1000000001{goto c0
}
gJ=1000000000
gK=base.I64_div_u_s(bo,gJ)
dd=bo-gK*gJ
a7=base.I32_wrap_i64(gK)
c1: *_u32(a,uint32(eV))=uint32(dd)
if dd!=0{goto c2
}
eW=ab
c3:cz=(t-1)&127
if ab!=cz{goto c4
}
eX=eW
c5:if ab==aa{goto c6
}
eY=eX
c7:if ab!=aa{t=eY
eT=ab-1
eU=a7
goto cZ
}
eZ=cy-29
if a7==0{a6=t
cy=eZ
goto cW
}
cA=(aa-1)&127
if t!=cA{goto c8
}
e0=2
e1=b+(t+126)&127<<(uint(e0)%32)
je= *_i32(a,uint32(e1))
jf= *_i32(a,uint32(b+cz<<(uint(e0)%32)))
*_i32(a,uint32(e1))=je|jf
e2=cz
c9: *_i32(a,uint32(b+cA<<2))=a7
aa=cA
eR=e2
av=av+9
eS=eZ
goto cV
cy:i7= *_i32(a,uint32(b))
c=base.F64_mul(base.F64_convert_i32_s(d),base.F64_convert_i32_u(i7))
goto b
cz:i8= *_i32(a,uint32(b))
i9= *_i32(a,uint32((8-C)<<2)+uint32(_consts[157]))
c=base.F64_div(base.F64_mul(base.F64_convert_i32_s(d),base.F64_convert_i32_u(i8)),base.F64_convert_i32_s(i9))
goto b
cA:eD=base.B2i32(eB<=30)
goto cB
cL:eO=0
eP=Z
eQ=C
goto cU
cM:cq=cp+9
goto cN
cO:eH=0
cv=eH
cw=eH
cx=C
goto Q
cQ:a4=(a3+1)&127
goto cR
cS:a5=ct-9
goto cT
da:e3=aa
e=a6
e4=av
e5=cy
db:cB=127
cC=2
e6=1
e7=b+(e-e6)&cB<<(uint(cC)%32)
cD=(e+e6)&cB
p=e3
u=e4
H=e5
R:e8=p&127
if e!=e8{goto dc
}
if u==18{fj=p
fk=H
goto S
}
j:if 27<u{goto dd
}
I=1
de:if p!=e{goto df
}
fh=base.B2i32(u==18)
ba=I+H
dg:if base.B2i32(uint32(e)<128)==0{goto dh
}
if u==18{goto di
}
k:ba=I+ba
goto dg
T:goto da
cX:if av!=18{goto T
}
jd= *_i32(a,uint32(b+aa<<2))
if 9007198<uint32(jd){goto T
}
goto cY
c0:dd=bo
a7=0
goto c1
c2:eW=t
goto c3
c4:eX=t
goto c5
c6:eY=t
goto c7
c8:e2=t
goto c9
U:fN=(D+2)&127
if bc!=fN{goto dj
}
c0=L
dk:bi=base.F64_sub(base.F64_add(gf,c0),gg)
if fq&2147483647<=at-2{aI=bi
g=ad
goto V
}
cO=base.F64_ge(base.F64_abs(bi),float64(9.007199254740992e+15))
if cO!=0{goto dl
}
c1=bi
dm:cP=cO+ad
if cP+50<=at{goto dn
}
do: *(*int32)(unsafe.Add(a,_consts[154]))=68
aI=c1
g=cP
V:if 1024<=g{goto dp
}
if-1023<g{aJ=aI
aB=g
goto l
}
gk=base.F64_mul(aI,float64(2.004168360008973e-292))
if 4294965304<uint32(g){goto dq
}
fQ= -2960
if uint32(g)<=uint32(fQ){goto dr
}
fR=g
ds:aJ=base.F64_mul(gk,float64(2.004168360008973e-292))
aB=fR+1938
l:c=base.F64_mul(aJ,base.F64_reinterpret_i64(base.I64_extend_i32_u(aB+1023)<<52))
goto b
dt:cY=float64(1)
k=105-ae
if 1024<=k{goto du
}
if-1023<k{aG=cY
az=k
goto m
}
f9=base.F64_mul(cY,float64(2.004168360008973e-292))
if 4294965304<uint32(k){goto dv
}
fv= -2960
if uint32(k)<=uint32(fv){goto dw
}
fw=k
dx:aG=base.F64_mul(f9,float64(2.004168360008973e-292))
az=fw+1938
m:ga=base.F64_copysign(base.F64_mul(aG,base.F64_reinterpret_i64(base.I64_extend_i32_u(az+1023)<<52)),w)
cZ=float64(1)
l=53-ae
if 1024<=l{goto dy
}
if-1023<l{aH=cZ
aA=l
goto n
}
gc=base.F64_mul(cZ,float64(2.004168360008973e-292))
if 4294965304<uint32(l){goto dz
}
fz= -2960
if uint32(l)<=uint32(fz){goto dA
}
fA=l
dB:aH=base.F64_mul(gc,float64(2.004168360008973e-292))
aA=fA+1938
n:bh=base.F64_mul(aH,base.F64_reinterpret_i64(base.I64_extend_i32_u(aA+1023)<<52))
aM=base.I64_reinterpret_f64(bh)
de=aM<<1
if de==0{goto W
}
if base.F64_ne(bh,bh)!=0{goto W
}
al=base.I64_reinterpret_f64(w)
fB=2047
cJ=base.I32_wrap_i64(int64(uint64(al)>>52))&fB
if cJ!=fB{goto dC
}
W:gd=base.F64_mul(w,bh)
ag=base.F64_div(gd,gd)
o:L=ag
gf=base.F64_add(ga,base.F64_sub(w,ag))
gg=ga
goto U
dD:if ac!=cD{goto dE
}
jl= *_i32(a,uint32(e7))
*_i32(a,uint32(e7))=jl|1
p=ac
u=aw
H=cF
goto R
p:fn=(D+1)&127
if ax==fn{goto dF
}
bc=ax
dG:jj= *_i32(a,uint32(b+fn<<2))
aF=base.F64_convert_i32_s(d)
w=base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_u(bb),float64(1e+09)),base.F64_convert_i32_u(jj)),aF)
fq=ad+53
ay=fq-z
fr=0
if fr<ay{goto dH
}
fs=fr
dI:jk=base.B2i32(ay<o)
if ay<o{goto dJ
}
ae=o
dK:if uint32(ae)<=52{goto dt
}
L=float64(0)
gf=w
gg=J
goto U
S:fl=(e+1)&127
fm=2
*_i32(a,uint32(b+fl<<(uint(fm)%32)-4))=0
ji= *_i32(a,uint32(b+e<<(uint(fm)%32)))
bb=ji
ax=fl
D=fj
ad=fk
goto p
dc:cE= *_i32(a,uint32(b+e8<<2))
if uint32(cE)<9007199{goto X
}
if cE!=9007199{goto j
}
e9=(p+1)&127
if e9==e{goto X
}
jg= *_i32(a,uint32(b+e9<<2))
if 254740991<uint32(jg){goto j
}
if u!=18{goto j
}
bb=9007199
ax=e
D=p
ad=H
goto p
X:if u!=18{goto j
}
bb=cE
ax=e
D=p
ad=H
goto p
dd:I=9
goto de
df:cF=I+H
fa= -1
a8=p
fb=0
a9=p
cG=u
dL:fc=b+a8<<2
fd= *_i32(a,uint32(fc))
fe=int32(uint32(fd)>>(uint(I)%32))+fb
*_i32(a,uint32(fc))=fe
ff=base.B2i32(fe==0)&base.B2i32(a8==a9)
if ff!=0{goto dM
}
ac=a9
dN:if ff!=0{goto dO
}
aw=cG
dP:cH=int32(int64(fa<<(uint(I)%32))^int64(fa))&fd*int32(base.Ui32(int32(1000000000))>>(uint(I)%32))
fg=(a8+1)&127
if fg!=e{a8=fg
fb=cH
a9=ac
cG=aw
goto dL
}
if cH!=0{goto dD
}
p=ac
u=aw
H=cF
goto R
dM:ac=(a9+1)&127
goto dN
dO:aw=cG-9
goto dP
di:fj=e
fk=ba
goto S
dh:cI= *_i32(a,uint32(b+e&cB<<(uint(cC)%32)))
if 9007199<=uint32(cI){goto dQ
}
if fh==0{goto k
}
fi=cI
dR:bb=fi
ax=e
D=e
ad=ba
goto p
dQ:if cI!=9007199{goto k
}
jh= *_i32(a,uint32(b+cD<<(uint(cC)%32)))
if 254740991<uint32(jh){goto k
}
if fh==0{goto k
}
fi=9007199
goto dR
dF:fo=2
fp=(D+fo)&127
*_i32(a,uint32(b+fp<<(uint(fo)%32)-4))=0
bc=fp
goto dG
dH:fs=ay
goto dI
dJ:ae=fs
goto dK
dE: *_i32(a,uint32(b+e<<2))=cH
e3=ac
e=cD
e4=aw
e5=cF
goto db
du:f8=base.F64_mul(cY,float64(8.98846567431158e+307))
if uint32(k)<2047{goto dS
}
ft=3069
if uint32(ft)<=uint32(k){goto dT
}
fu=k
dU:aG=base.F64_mul(f8,float64(8.98846567431158e+307))
az=fu-2046
goto m
dS:aG=f8
az=k-1023
goto m
dT:fu=ft
goto dU
dv:aG=f9
az=k+969
goto m
dw:fw=fv
goto dx
dy:gb=base.F64_mul(cZ,float64(8.98846567431158e+307))
if uint32(l)<2047{goto dV
}
fx=3069
if uint32(fx)<=uint32(l){goto dW
}
fy=l
dX:aH=base.F64_mul(gb,float64(8.98846567431158e+307))
aA=fy-2046
goto n
dV:aH=gb
aA=l-1023
goto n
dW:fy=fx
goto dX
dz:aH=gc
aA=l+969
goto n
dA:fA=fz
goto dB
dC:gL=al<<1
if uint64(gL)<=uint64(de){goto dY
}
fC=base.I32_wrap_i64(int64(uint64(aM)>>52))&2047
if cJ==0{goto dZ
}
bd=cJ
df=al&4503599627370495|4503599627370496
d0:if fC==0{goto d1
}
be=fC
dg=aM&4503599627370495|4503599627370496
d2:if be<bd{goto d3
}
dj=df
cM=bd
d4:dk=dj-dg
if dk<0{bp=dj
goto Y
}
if dk!=0{bp=dk
goto Y
}
ag=base.F64_mul(w,float64(0))
goto o
dY:if de==gL{goto d5
}
ge=w
d6:ag=ge
goto o
d5:ge=base.F64_mul(w,float64(0))
goto d6
dZ:fD=0
gM=al<<12
if 0<=gM{goto d7
}
cK=fD
d8:bd=cK
df=al<<(uint(base.I64_extend_i32_u(1-cK))%64)
goto d0
d7:gN=gM
fE=fD
d9:fF=fE-1
gO=gN<<1
if 0<=gO{gN=gO
fE=fF
goto d9
}
cK=fF
goto d8
d1:fG=0
gP=aM<<12
if 0<=gP{goto ea
}
cL=fG
eb:be=cL
dg=aM<<(uint(base.I64_extend_i32_u(1-cL))%64)
goto d2
ea:gQ=gP
fH=fG
ec:fI=fH-1
gR=gQ<<1
if 0<=gR{gQ=gR
fH=fI
goto ec
}
cL=fI
goto eb
d3:dh=df
fJ=bd
ed:di=dh-dg
if di<0{gS=dh
goto Z
}
if di!=0{gS=di
goto Z
}
ag=base.F64_mul(w,float64(0))
goto o
ee:dj=gT
cM=be
goto d4
Z:gT=gS<<1
fK=fJ-1
if be<fK{dh=gT
fJ=fK
goto ed
}
goto ee
Y:if uint64(bp)<=4503599627370495{goto ef
}
dm=bp
bf=cM
eg:if 0<bf{goto eh
}
gV=int64(uint64(dm)>>(uint(base.I64_extend_i32_u(1-bf))%64))
ei:ag=base.F64_reinterpret_i64(gV|al&int64(-9223372036854775807-1))
goto o
ef:dl=bp
fL=cM
ej:fM=fL-1
gU=dl<<1
if uint64(dl)<2251799813685248{dl=gU
fL=fM
goto ej
}
dm=gU
bf=fM
goto eg
eh:gV=dm-4503599627370496|base.I64_extend_i32_u(bf)<<52
goto ei
dj:cN= *_i32(a,uint32(b+fN<<2))
if uint32(cN)<=499999999{goto ek
}
if cN!=500000000{goto el
}
if bc==(D+3)&127{goto em
}
x=base.F64_add(base.F64_mul(aF,float64(0.75)),L)
q:if base.F64_ne(base.F64_sub(x,base.F64_trunc(x)),float64(0))!=0{goto en
}
gh=base.F64_add(x,float64(1))
eo:if 51<uint32(ae){goto ep
}
gi=gh
eq:c0=gi
goto dk
ek:if cN==0{goto er
}
es:x=base.F64_add(base.F64_mul(aF,float64(0.25)),L)
goto q
er:if(D+3)&127==bc{x=L
goto q
}
goto es
el:x=base.F64_add(base.F64_mul(aF,float64(0.75)),L)
goto q
em:x=base.F64_add(base.F64_mul(aF,float64(0.5)),L)
goto q
en:gh=x
goto eo
ep:gi=x
goto eq
dl:c1=base.F64_mul(bi,float64(0.5))
goto dm
dn:if jk&(cO^-1|base.B2i32(ay!=ae))&base.F64_ne(c0,float64(0))==0{aI=c1
g=cP
goto V
}
goto do
dp:gj=base.F64_mul(aI,float64(8.98846567431158e+307))
if uint32(g)<2047{goto et
}
fO=3069
if uint32(fO)<=uint32(g){goto eu
}
fP=g
ev:aJ=base.F64_mul(gj,float64(8.98846567431158e+307))
aB=fP-2046
goto l
et:aJ=gj
aB=g-1023
goto l
eu:fP=fO
goto ev
dq:aJ=gk
aB=g+969
goto l
dr:fR=fQ
goto ds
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
