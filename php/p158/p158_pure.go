//go:build !arm64 && !amd64

package p158
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p157"
"unsafe"
)
func Fn181(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,q,c,P,Q,aR,w,aS,aT,R,S,aU,r,s,x,T int32
var U,aV,aW,V,W,X,Y,Z,aa,ab,aX,aY,y,aZ,z,a0 int32
var i,a1,a2,b,a3,A,ac,ad,a4,a5,a6,B,a7,a8,ae,af int32
var C,a9,ag,D,ah,t,ba,bb,bc,bd,ai,aj,ak,al,u,be int32
var d,j,am,an,e,bf,g,bg,bh,k,bi,bj,l,bk,bl,ao int32
var bm,bn,E,ap,f,aq,bo,bp,bq,br,n,bs,bt,h,bu,ar int32
var as,bv,bw,F,bx int32
var by,at,au,av,bz,G,H,aw,ax,ay,az,aA,I,aB,aC,aD int64
var o,bA,bB,aE,bC,J,bD,bE,aF,aG,aH,aI,aJ,aK,aL,bF int64
var bG,bH,bI,bJ,aM,aN,v,K,L,bK,N,aO,aP,aQ,bL,O int64
var bM,bN,bO,bP,bQ,bR,bS int64
_=a1
p=0
q=m.G0
c=q+ -64
m.G0=c
P= *_i32(a,uint32(l0)+28)
if uint32(P-3)<=4294967293{goto m
}
w=l0+48
aS=int32(*_u8(a,uint32(l0)+56))
if aS==6{goto n
}
R=1
S=Fn11520(m,w,R)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if S!=0{r=S
goto e
}
V=w
W=4
X=R
o:Y=9
Z=V
aa=W
ab=X
p:Fn11503(m,Y,ab,0,aa,Z)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
b:m.G0=c- -64
return
c:b=Fn368(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if l2!=0{goto q
}
B=Fn166(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if B==0{goto b
}
*_i32(a,uint32(b)+216)=3
*_i32(a,uint32(b)+64)=B
bG= *_i64(a,uint32(c)+56)
Fn391(m,b,bG)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
ae=B
r:bH= *_i64(a,uint32(b)+40)
*_u32(a,uint32(c)+8)=uint32(bH)
bI= *_i64(a,uint32(b)+32)
*_u32(a,uint32(c)+12)=uint32(bI)
bJ= *_i64(a,uint32(b)+24)
*_u32(a,uint32(c)+16)=uint32(bJ)
aM= *_i64(a,uint32(b)+16)
*_u32(a,uint32(c)+20)=uint32(aM)
aN= *_i64(a,uint32(b)+8)
*_i32(a,uint32(c)+24)=base.I32_wrap_i64(aN)-1
v= *_i64(a,uint32(b))
*_i32(a,uint32(c)+28)=base.I32_wrap_i64(v)-1900
K=base.I64_rem_s(v,int64(100))
L=base.I64_rem_s(v,int64(400))
if v&3==0{goto s
}
t:C=9854432
f:bK=int64(*_i32(a,uint32(C+base.I32_wrap_i64(aN)<<2)))
N=63
aO=K>>(uint(N)%64)&100+K
a9=base.I32_div_u_s(base.I32_wrap_i64(L>>(uint(N)%64)&400+L)&65535,int32(100))
aP=7
aQ=base.I64_rem_s(bK+(aM+aO+int64(uint64(aO)>>2)-base.I64_extend_i32_u(a9<<1))+6,aP)
bL=aQ>>(uint(N)%64)&aP+aQ
*_u32(a,uint32(c)+32)=uint32(bL)
O= *_i64(a,uint32(b))
bM= *_i64(a,uint32(b)+8)
bN= *_i64(a,uint32(b)+16)
if O&3==0{goto u
}
v:D=9854176
g:bQ=int64(*_i32(a,uint32(D+base.I32_wrap_i64(bM)<<2)))
bR=bN+bQ-1
*_u32(a,uint32(c)+36)=uint32(bR)
if l2!=0{goto w
}
bS= *_i64(a,uint32(c)+56)
t=Fn359(m,bS,ae)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(t)+12)
bc= *_i32(a,uint32(t))
bd= *_i32(a,uint32(t)+8)
ai=bb
aj=bc
ak=t
al=bd
x: *_i32(a,uint32(c)+48)=ai
*_i32(a,uint32(c)+44)=aj
*_i32(a,uint32(c)+40)=al
u=Fn11450(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(u)+16)=256
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
d=u
j=256
am= -5
y:an=d+20
e=Fn37822(m,an,j,r+20,q+-56)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if e&j==e{goto z
}
f=d
aq=j
A:Fn369(m,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if l2==0{goto B
}
C:if e==0{goto h
}
if aq==e{goto h
}
bq=int32(*_u8(a,uint32(f)+4))
if bq&64!=0{goto i
}
br= *_i32(a,uint32(f))
if br!=1{goto i
}
n=Fn11467(m,f,1,e,24)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i64(a,uint32(n)+8)=0
*_i32(a,uint32(n)+16)=e
bt= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=bt& -513
F=n
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=F
goto b
D: *_i64(a,uint32(c)+56)=bz
goto c
E:bz= *_i64(a,uint32(c)+8)
goto D
k: *_i32(a,uint32(l1)+8)=2
goto b
d:aZ= *_i32(a,uint32(r)+16)
if aZ==0{goto k
}
if y==0{goto c
}
z=q+ -56
a0=m.G0
i=a0-16
m.G0=i
if z!=0{goto F
}
G:m.G0=i+16
goto E
H:aY= *_i32(a,uint32(r)+16)
if aY!=0{goto c
}
goto k
m:Q=1
Fn11502(m,Q,2)
a=m.M
aR=m.ExcPending
if aR==0{Y=Q
Z=p
aa=p
ab=p
goto p
}
a:return
e:s=1
if P==s{y=s
goto d
}
x=l0- -64
T=int32(*_u8(a,uint32(l0)+72))
if T!=4{goto I
}
by= *_i64(a,uint32(x))
*_i64(a,uint32(c)+56)=by
y=0
goto d
n:aT= *_i32(a,uint32(w))
r=aT
goto e
J:U=2
aV=Fn11526(m,x,q+-8,U)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV!=0{goto H
}
V=x
W=s
X=U
goto o
I:if T!=1{goto J
}
*_i64(a,uint32(c)+56)=0
y=s
goto d
F: *_i64(a,uint32(i)+8)=0
a1=Fn37745(m,0,1000,i+8)
a=m.M
at= *_i64(a,uint32(i)+8)
au=1000000000
av=base.I64_div_u_s(at,au)
*_i64(a,uint32(z))=av
a2=base.I32_div_u_s(base.I32_wrap_i64(at-av*au),int32(1000))
*_i64(a,uint32(z)+8)=base.I64_extend_i32_u(a2)
goto G
q:G= *_i64(a,uint32(c)+56)
A=0
*_i32(a,uint32(b)+212)=A
*_i64(a,uint32(b)+204)=4294967297
*_i64(a,uint32(b)+176)=G
*_i32(a,uint32(b)+68)=A
*_i32(a,uint32(b)+56)=A
H=86400
aw=base.I64_div_s(G,H)
ax=G-aw*H
ay=ax>>63
az=ay&H+ax
ac=base.I32_wrap_i64(az)
ad=60
a4=base.I32_rem_u_s(ac,ad)
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(a4)
a5=base.I32_div_u_s(ac,int32(3600))
aA=base.I64_extend_i32_u(a5)
*_i64(a,uint32(b)+24)=aA
a6=base.I32_div_s(base.I32_wrap_i64(aA*4294963696+az),ad)
*_i64(a,uint32(b)+32)=base.I64_extend_i32_s(a6)
I=aw+ay
aB=I+719468
if I< -719468{goto K
}
aC=aB
L:aD=base.I64_div_s(aC,int64(146097))
o=aD*-146097+aB
bA=base.I64_div_u_s(o,int64(36524))
bB=base.I64_div_u_s(o,int64(146096))
aE=1460
bC=base.I64_div_u_s(o,aE)
J=o+bA-(bB+bC)
bD=base.I64_div_u_s(J,aE)
bE=base.I64_div_u_s(J,int64(36500))
aF=base.I64_div_u_s(J,int64(365))
aG=o-bD+bE+aF*-365
aH=aG*5+2
if uint64(aH)<1530{goto M
}
aI= -9
N:aJ=153
aK=base.I64_div_u_s(aH,aJ)
aL=aI+aK
*_i64(a,uint32(b)+8)=aL
bF=base.I64_div_u_s(aK*aJ+2,int64(5))
*_i64(a,uint32(b)+16)=aG-bF+1
*_i64(a,uint32(b))=base.I64_extend_i32_u(base.B2i32(aL<3))+(aF+aD*400)
ae=0
goto r
K:aC=I+573372
goto L
M:aI=3
goto N
s:af=9854368
if K!=0{C=af
goto f
}
if L==0{C=af
goto f
}
goto t
u:ag=9854112
bO=base.I64_rem_s(O,int64(100))
if bO!=0{D=ag
goto g
}
bP=base.I64_rem_s(O,int64(400))
if bP==0{D=ag
goto g
}
goto v
w:ah=0
ai=9190804
aj=ah
ak=p
al=ah
goto x
z:g=j<<1
bg=int32(*_u8(a,uint32(d)+4))
if bg&64!=0{goto l
}
bh= *_i32(a,uint32(d))
if bh!=1{goto l
}
k=Fn11467(m,d,1,g,24)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i64(a,uint32(k)+8)=0
*_i32(a,uint32(k)+16)=g
bj= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=bj& -513
E=k
O:ap=am+1
if ap!=0{d=E
j=g
am=ap
goto y
}
f=E
aq=g
goto A
l:l=Fn11462(m,g|24)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(l)+16)=g
*_i64(a,uint32(l))=94489280513
*_i64(a,uint32(l)+8)=0
bl= *_i32(a,uint32(d)+16)
ao=bl+1
if ao!=0{goto P
}
Q:bm=int32(*_u8(a,uint32(d)+4))
if bm&64==0{goto R
}
S:E=l
goto O
P:base.MemoryCopy(m,l+20,an,ao)
goto Q
R:bn= *_i32(a,uint32(d))
*_i32(a,uint32(d))=bn-1
goto S
B:Fn377(m,ak)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto C
h:Fn11415(m,f)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:h=Fn11462(m,(e+28)&-8)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(h)+16)=e
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
ar=e+1
if ar!=0{goto T
}
U:bv=int32(*_u8(a,uint32(f)+4))
if bv&64!=0{F=h
goto j
}
bw= *_i32(a,uint32(f))
*_i32(a,uint32(f))=bw-1
F=h
goto j
T:as=20
base.MemoryCopy(m,h+as,f+as,ar)
goto U
}
func Fn398(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var dU,f,dV,dW,dX,dY,dZ,d0,d1,b,d2,bf,bg,g,h,d3 int32
var d4,d5,d6,d7,d8,d9,d,e,ea,eb,ar,ec,q,bh,ed,ee int32
var ef,bi,eg,eh,ei,ej,ek,el,em,I,bj,as,en,u,eo,ep int32
var eq,er,v,es,et,eu,ev,bk,bl,at,bm,bn,ew,bo,bp,bq int32
var o,ex,br,au,ey,ez,bs,av,eA,eB,eC,eD,aw,bt,bu,ax int32
var eE,J,bv,eF,bw,K,bx,by,bz,ay,eG,L,bA,eH,bB,N int32
var eI,eJ,c,eK,bC,i,j,eL,eM,eN,eO,eP,eQ,eR,k,l int32
var eS,eT,az,eU,r,bD,eV,eW,eX,bE,eY,eZ,e0,e1,e2,e3 int32
var e4,O,bF,aA,e5,w,e6,e7,e8,e9,x,fa,fb,fc,fd,bG int32
var bH,fe,p,ff,bI,aB,fg,fh,bJ,aC,n int32
var bK,bL,bM,bN,fi,fj,fk,fl,fm,fn,fo,fp,fq,fr,fs,ft int64
var fu,fv,fw,fx,fy,fz,fA,fB,fC,fD,fE,fF,fG,fH,fI,fJ int64
var fK,fL,bO,bP,fM,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW,fX int64
var fY,fZ,f0,f1,f2,f3,bQ,bR,f4,f5,P,f6,f7,f8,f9,aD int64
var bS,bT,aE,ga,bU,gb,bV,bW,Q,gc,bX,aF,bY,bZ,R,b0 int64
var b1,gd,b2,ge,y,gf,b3,aG,b4,b5,S,b6,b7,gg,b8,gh int64
var z,gi,b9,aH,ca,cb,T,cc,cd,gj,ce,gk,A,gl,cf,aI int64
var cg,ch,U,ci,cj,gm,V,gn,ck,aJ,cl,cm,W,cn,co,gp int64
var cp,X,aK,cq,cr,cs,aL,B,ct,cu,cv,cw,aM,aN,Y,Z int64
var C,aa,cx,cy,gq,gr,aO,cz,cA,gs,aP,cB,aQ,cC,cD,aR int64
var aS,ab,gt,gu,cE,gv,aT,aU,cF,s,gw,cG,aV,cH,cI,ac int64
var cJ,cK,gx,gy,gz,gA,gB,gC,gD,cL,cM,ad,aW,gE,gF,gG int64
var cN,gH,gI,gJ,cO,cP,gK,cQ,cR,cS,cT,gL,gM,gN,gO,gP int64
var gQ,gR,gS,gT,gU,gV,gW,gX,gY,gZ,g0,g1,g2,g3,g4,g5 int64
var g6,g7,g8,g9,ha,hb,hc,hd,he,cU,cV,hf,hg,hh,hi,hj int64
var hk,hl,hm,hn,ho,aX,hp,cW,cX,hq,hr,hs,ht,hu,hv,hw int64
var hx,hy,hz,hA,cY,cZ,hB,hC,ae,hD,c0,aY,c1,c2,af,c3 int64
var c4,hE,c5,hF,D,hG,c6,aZ,c7,c8,ag,c9,da,hH,db,hI int64
var E,hJ,dc,a0,dd,de,ah,df,dg,hK,dh,hL,F,hM,di,a1 int64
var dj,dk,ai,dl,dm,hN,aj,hO,dn,a2,do,dp,ak,dq,dr,hP int64
var ds,al,a3,dt,du,dv,a4,G,dw,dx,dy,dz,a5,a6,am,an int64
var H,ao,dA,dB,hQ,hR,a7,dC,dD,hS,a8,dE,a9,dF,dG,ba int64
var bb,ap,hT,hU,dH,hV,bc,bd,dI,t,hW,dJ,be,dK,dL,aq int64
var dM,dN,hX int64
var hY,hZ,dO,dP,dQ,h0,h1,dR,dS,dT float64
_,_=en,e5
dU=m.G0
f=dU-32
m.G0=f
*_i32(a,uint32(f))=l1
*_i32(a,uint32(f)+4)=l0
dV= *_i32(a,uint32(l0)+216)
if dV!=3{goto f
}
dW= *_i32(a,uint32(l1)+216)
if dW!=3{goto f
}
dX= *_i32(a,uint32(l0)+64)
dY= *_i32(a,uint32(dX))
dZ= *_i32(a,uint32(l1)+64)
d0= *_i32(a,uint32(dZ))
d1=Fn37990(m,dY,d0)
a=m.M
if d1!=0{goto f
}
*_i32(a,uint32(f)+28)=l0
*_i32(a,uint32(f)+24)=l1
b=Fn372(m)
a=m.M
d2=m.ExcPending
if d2!=0{goto o
}
*_i32(a,uint32(b)+68)=0
bf=f+28
bg=f+24
g= *_i32(a,uint32(bg))
h= *_i32(a,uint32(bf))
d3= *_i32(a,uint32(h)+216)
if d3!=3{goto g
}
d4= *_i32(a,uint32(g)+216)
if d4!=3{goto g
}
d5= *_i32(a,uint32(h)+64)
d6= *_i32(a,uint32(d5))
d7= *_i32(a,uint32(g)+64)
d8= *_i32(a,uint32(d7))
d9=Fn37990(m,d6,d8)
a=m.M
if d9!=0{goto g
}
bK= *_i64(a,uint32(h))
bL= *_i64(a,uint32(g))
if bL<bK{goto b
}
if bK!=bL{goto c
}
bM= *_i64(a,uint32(h)+8)
bN= *_i64(a,uint32(g)+8)
if bN<bM{goto b
}
if bM!=bN{goto c
}
fi= *_i64(a,uint32(h)+16)
fj= *_i64(a,uint32(g)+16)
if fj<fi{goto b
}
fk= *_i64(a,uint32(h)+16)
fl= *_i64(a,uint32(g)+16)
if fk==fl{goto y
}
z:fo= *_i64(a,uint32(h)+16)
fp= *_i64(a,uint32(g)+16)
if fo!=fp{goto p
}
fq= *_i64(a,uint32(h)+24)
fr= *_i64(a,uint32(g)+24)
if fq!=fr{goto p
}
fs= *_i64(a,uint32(h)+32)
ft= *_i64(a,uint32(g)+32)
if ft<fs{goto b
}
p:fu= *_i64(a,uint32(h)+16)
fv= *_i64(a,uint32(g)+16)
if fu!=fv{goto h
}
fw= *_i64(a,uint32(h)+24)
fx= *_i64(a,uint32(g)+24)
if fw!=fx{goto h
}
fy= *_i64(a,uint32(h)+32)
fz= *_i64(a,uint32(g)+32)
if fy!=fz{goto h
}
fA= *_i64(a,uint32(h)+40)
fB= *_i64(a,uint32(g)+40)
if fB<fA{goto b
}
h:fC= *_i64(a,uint32(h)+16)
fD= *_i64(a,uint32(g)+16)
if fC!=fD{goto c
}
fE= *_i64(a,uint32(h)+24)
fF= *_i64(a,uint32(g)+24)
if fE!=fF{goto c
}
fG= *_i64(a,uint32(h)+32)
fH= *_i64(a,uint32(g)+32)
if fG!=fH{goto c
}
fI= *_i64(a,uint32(h)+40)
fJ= *_i64(a,uint32(g)+40)
if fI!=fJ{goto c
}
fK= *_i64(a,uint32(h)+48)
fL= *_i64(a,uint32(g)+48)
if fL<fK{goto b
}
c:d= *_i32(a,uint32(f)+24)
fO= *_i64(a,uint32(d))
e= *_i32(a,uint32(f)+28)
fP= *_i64(a,uint32(e))
*_i64(a,uint32(b))=fO-fP
fQ= *_i64(a,uint32(d)+8)
fR= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+8)=fQ-fR
fS= *_i64(a,uint32(d)+16)
fT= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b)+16)=fS-fT
fU= *_i64(a,uint32(d)+24)
fV= *_i64(a,uint32(e)+24)
*_i64(a,uint32(b)+24)=fU-fV
ea= *_i32(a,uint32(e)+56)
eb= *_i32(a,uint32(d)+56)
fW= *_i64(a,uint32(d)+32)
fX= *_i64(a,uint32(e)+32)
*_i64(a,uint32(b)+32)=fW-fX
fY= *_i64(a,uint32(d)+40)
fZ= *_i64(a,uint32(e)+40)
*_i64(a,uint32(b)+40)=fY-fZ
f0= *_i64(a,uint32(d)+48)
f1= *_i64(a,uint32(e)+48)
*_i64(a,uint32(b)+48)=f0-f1
ar=0
ec=m.G0
q=ec-16
m.G0=q
bh= *_i32(a,uint32(e)+216)
ed= *_i32(a,uint32(d)+216)
if bh!=ed{I=ar
goto i
}
switch bh-1{case 0,1:goto A
case 2:goto B
default:I=ar
}
i:bj=I
C:if bj!=0{goto D
}
f4= *_i64(a,uint32(e)+176)
f5= *_i64(a,uint32(d)+176)
dO=base.F64_abs(base.F64_div(base.F64_convert_i64_s(f4-f5),float64(86400)))
dP=float64(2.147483647e+09)
if base.F64_le(dO,dP)!=0{goto E
}
dQ=dP
F:bl=base.I32_trunc_sat_f64_s(dQ)
G:m.G0=q+16
*_i64(a,uint32(b)+72)=base.I64_extend_i32_s(bl)
at=eb-ea
bm=3600
bn=base.I32_div_s(at,bm)
ew=base.I32_div_s(base.I32_extend16_s(at-bn*bm),int32(60))
P=base.I64_extend_i32_s(at)
bo= *_i32(a,uint32(b)+68)
f6= *_i64(a,uint32(d)+176)
f7= *_i64(a,uint32(e)+176)
if f6<f7{goto H
}
bq=bo
I:bV=base.I64_extend16_s(base.I64_extend_i32_u(ew))
bW=base.I64_extend_i32_s(bn)
if bq!=0{goto J
}
o=d
K:Q= *_i64(a,uint32(b)+48)
if Q<0{goto L
}
R=Q
M:if 1000000<=R{goto N
}
ge= *_i64(a,uint32(b)+40)
y=ge
O:if y<0{goto P
}
S=y
Q:if 60<=S{goto R
}
gh= *_i64(a,uint32(b)+32)
z=gh
S:if z<0{goto T
}
T=z
U:if 60<=T{goto V
}
gk= *_i64(a,uint32(b)+24)
A=gk
W:if A<0{goto X
}
U=A
Y:if 24<=U{goto Z
}
aa:V= *_i64(a,uint32(b)+8)
if V<0{goto ab
}
W=V
ac:if 12<=W{goto ad
}
ae:cp= *_i64(a,uint32(o))
ex= *_i32(a,uint32(b)+68)
X= *_i64(a,uint32(o)+8)
if X<=0{goto af
}
aL=cp
B=X
ag:if 13<=B{goto ah
}
aM=aL
aN=B
ai:Y= *_i64(a,uint32(b)+8)
Z= *_i64(a,uint32(b)+16)
if ex!=0{goto aj
}
if 0<=Z{s=Y
goto q
}
cB=aM
aQ=aN
cC=Y
cD=Z
ak:aR=aQ-1
ez=base.B2i32(aR<=0)
if aR<=0{goto al
}
aS=aR
am:ab=cB-base.I64_extend_i32_u(ez)
if ab&3==0{goto an
}
ao:av=10237328
r:cE=cC-1
gv=int64(*_i32(a,uint32(av+base.I32_wrap_i64(aS)<<2)))
aT=cD+gv
if aT<0{cB=ab
aQ=aS
cC=cE
cD=aT
goto ak
}
aU=cE
cF=aT
ap: *_i64(a,uint32(b)+8)=aU
*_i64(a,uint32(b)+16)=cF
s=aU
q:if s<0{goto aq
}
ac=s
ar:if 12<=ac{goto as
}
at:eA= *_i32(a,uint32(e)+68)
switch eA{case 0:goto au
case 1:goto av
default:}
s:cN= *_i64(a,uint32(d)+176)
gH= *_i64(a,uint32(e)+176)
if cN-gH<86400{n=b
goto a
}
gI=int64(*_i32(a,uint32(d)+56))
bx= *_i32(a,uint32(d)+64)
by=f+20
bz=f+8
ay=0
eG=m.G0
L=eG-16
m.G0=L
if bx==ay{N=ay
goto j
}
bA=Fn358(m,bx,cN-gI,L+8)
a=m.M
if bA==0{N=ay
goto j
}
if by!=0{goto aw
}
ax:bB=1
if bz==0{N=bB
goto j
}
gJ= *_i64(a,uint32(L)+8)
*_i64(a,uint32(bz))=gJ
N=bB
j:m.G0=L+16
if N==0{n=b
goto a
}
cO= *_i64(a,uint32(d)+176)
cP= *_i64(a,uint32(f)+8)
if cP<=cO{n=b
goto a
}
eI= *_i32(a,uint32(e)+56)
eJ= *_i32(a,uint32(f)+20)
if cO<cP-base.I64_extend_i32_s(eI-eJ){n=b
goto a
}
*_i64(a,uint32(b)+24)=24
gK= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=gK-1
n=b
a:m.G0=f+32
return n
f:c=Fn372(m)
a=m.M
eK=m.ExcPending
if eK!=0{goto o
}
*_i32(a,uint32(c)+68)=0
bC=f+4
i= *_i32(a,uint32(f))
j= *_i32(a,uint32(bC))
eL= *_i32(a,uint32(j)+216)
if eL!=3{goto k
}
eM= *_i32(a,uint32(i)+216)
if eM!=3{goto k
}
eN= *_i32(a,uint32(j)+64)
eO= *_i32(a,uint32(eN))
eP= *_i32(a,uint32(i)+64)
eQ= *_i32(a,uint32(eP))
eR=Fn37990(m,eO,eQ)
a=m.M
if eR!=0{goto k
}
cQ= *_i64(a,uint32(j))
cR= *_i64(a,uint32(i))
if cR<cQ{goto d
}
if cQ!=cR{goto e
}
cS= *_i64(a,uint32(j)+8)
cT= *_i64(a,uint32(i)+8)
if cT<cS{goto d
}
if cS!=cT{goto e
}
gL= *_i64(a,uint32(j)+16)
gM= *_i64(a,uint32(i)+16)
if gM<gL{goto d
}
gN= *_i64(a,uint32(j)+16)
gO= *_i64(a,uint32(i)+16)
if gN==gO{goto ay
}
az:gR= *_i64(a,uint32(j)+16)
gS= *_i64(a,uint32(i)+16)
if gR!=gS{goto t
}
gT= *_i64(a,uint32(j)+24)
gU= *_i64(a,uint32(i)+24)
if gT!=gU{goto t
}
gV= *_i64(a,uint32(j)+32)
gW= *_i64(a,uint32(i)+32)
if gW<gV{goto d
}
t:gX= *_i64(a,uint32(j)+16)
gY= *_i64(a,uint32(i)+16)
if gX!=gY{goto l
}
gZ= *_i64(a,uint32(j)+24)
g0= *_i64(a,uint32(i)+24)
if gZ!=g0{goto l
}
g1= *_i64(a,uint32(j)+32)
g2= *_i64(a,uint32(i)+32)
if g1!=g2{goto l
}
g3= *_i64(a,uint32(j)+40)
g4= *_i64(a,uint32(i)+40)
if g4<g3{goto d
}
l:g5= *_i64(a,uint32(j)+16)
g6= *_i64(a,uint32(i)+16)
if g5!=g6{goto e
}
g7= *_i64(a,uint32(j)+24)
g8= *_i64(a,uint32(i)+24)
if g7!=g8{goto e
}
g9= *_i64(a,uint32(j)+32)
ha= *_i64(a,uint32(i)+32)
if g9!=ha{goto e
}
hb= *_i64(a,uint32(j)+40)
hc= *_i64(a,uint32(i)+40)
if hb!=hc{goto e
}
hd= *_i64(a,uint32(j)+48)
he= *_i64(a,uint32(i)+48)
if he<hd{goto d
}
e:k= *_i32(a,uint32(f))
hh= *_i64(a,uint32(k))
l= *_i32(a,uint32(f)+4)
hi= *_i64(a,uint32(l))
*_i64(a,uint32(c))=hh-hi
hj= *_i64(a,uint32(k)+8)
hk= *_i64(a,uint32(l)+8)
*_i64(a,uint32(c)+8)=hj-hk
hl= *_i64(a,uint32(k)+16)
hm= *_i64(a,uint32(l)+16)
*_i64(a,uint32(c)+16)=hl-hm
hn= *_i64(a,uint32(k)+24)
ho= *_i64(a,uint32(l)+24)
aX=hn-ho
*_i64(a,uint32(c)+24)=aX
eS= *_i32(a,uint32(l)+216)
if eS!=3{goto aA
}
cX=aX
aB:eT= *_i32(a,uint32(k)+216)
if eT!=3{goto aC
}
aD:hr= *_i64(a,uint32(k)+32)
hs= *_i64(a,uint32(l)+32)
*_i64(a,uint32(c)+32)=hr-hs
ht= *_i64(a,uint32(k)+48)
hu= *_i64(a,uint32(l)+48)
*_i64(a,uint32(c)+48)=ht-hu
hv=int64(*_i32(a,uint32(l)+56))
hw= *_i64(a,uint32(k)+40)
hx= *_i64(a,uint32(l)+40)
hy=int64(*_i32(a,uint32(k)+56))
*_i64(a,uint32(c)+40)=hv+(hw-(hx+hy))
az=0
eU=m.G0
r=eU-16
m.G0=r
bD= *_i32(a,uint32(l)+216)
eV= *_i32(a,uint32(k)+216)
if bD!=eV{O=az
goto m
}
switch bD-1{case 0,1:goto aE
case 2:goto aF
default:O=az
}
m:bF=O
aG:if bF!=0{goto aH
}
hB= *_i64(a,uint32(l)+176)
hC= *_i64(a,uint32(k)+176)
dR=base.F64_abs(base.F64_div(base.F64_convert_i64_s(hB-hC),float64(86400)))
dS=float64(2.147483647e+09)
if base.F64_le(dR,dS)!=0{goto aI
}
dT=dS
aJ:bH=base.I32_trunc_sat_f64_s(dT)
aK:m.G0=r+16
*_i64(a,uint32(c)+72)=base.I64_extend_i32_s(bH)
fe= *_i32(a,uint32(c)+68)
if fe!=0{goto aL
}
p=k
aM:ae= *_i64(a,uint32(c)+48)
if ae<0{goto aN
}
af=ae
aO:if 1000000<=af{goto aP
}
hF= *_i64(a,uint32(c)+40)
D=hF
aQ:if D<0{goto aR
}
ag=D
aS:if 60<=ag{goto aT
}
hI= *_i64(a,uint32(c)+32)
E=hI
aU:if E<0{goto aV
}
ah=E
aW:if 60<=ah{goto aX
}
hL= *_i64(a,uint32(c)+24)
F=hL
aY:if F<0{goto aZ
}
ai=F
a0:if 24<=ai{goto a1
}
a2:aj= *_i64(a,uint32(c)+8)
if aj<0{goto a3
}
ak=aj
a4:if 12<=ak{goto a5
}
a6:ds= *_i64(a,uint32(p))
ff= *_i32(a,uint32(c)+68)
al= *_i64(a,uint32(p)+8)
if al<=0{goto a7
}
a4=ds
G=al
a8:if 13<=G{goto a9
}
a5=a4
a6=G
ba:am= *_i64(a,uint32(c)+8)
an= *_i64(a,uint32(c)+16)
if ff!=0{goto bb
}
if 0<=an{t=am
goto u
}
dE=a5
a9=a6
dF=am
dG=an
bc:ba=a9-1
fh=base.B2i32(ba<=0)
if ba<=0{goto bd
}
bb=ba
be:ap=dE-base.I64_extend_i32_u(fh)
if ap&3==0{goto bf
}
bg:aC=10237328
v:dH=dF-1
hV=int64(*_i32(a,uint32(aC+base.I32_wrap_i64(bb)<<2)))
bc=dG+hV
if bc<0{dE=ap
a9=bb
dF=dH
dG=bc
goto bc
}
bd=dH
dI=bc
bh: *_i64(a,uint32(c)+8)=bd
*_i64(a,uint32(c)+16)=dI
t=bd
u:if t<0{goto bi
}
aq=t
bj:if 12<=aq{goto bk
}
bl:n=c
goto a
o:return 0
b: *_i32(a,uint32(bg))=h
*_i32(a,uint32(b)+68)=1
*_i32(a,uint32(bf))=g
goto c
g:bO= *_i64(a,uint32(h)+176)
bP= *_i64(a,uint32(g)+176)
if bP<bO{goto b
}
if bO!=bP{goto c
}
fM= *_i64(a,uint32(h)+48)
fN= *_i64(a,uint32(g)+48)
if fM<=fN{goto c
}
goto b
y:fm= *_i64(a,uint32(h)+24)
fn= *_i64(a,uint32(g)+24)
if fn<fm{goto b
}
goto z
B:ei= *_i32(a,uint32(e)+64)
ej= *_i32(a,uint32(ei))
ek= *_i32(a,uint32(d)+64)
el= *_i32(a,uint32(ek))
em=Fn37990(m,ej,el)
a=m.M
if em!=0{I=ar
goto i
}
I=1
goto i
A:ee= *_i32(a,uint32(e)+56)
ef= *_i32(a,uint32(e)+68)
bi=3600
eg= *_i32(a,uint32(d)+56)
eh= *_i32(a,uint32(d)+68)
bj=base.B2i32(ee+ef*bi==eg+eh*bi)
goto C
D:as=Fn370(m,e,d)
a=m.M
en=base.B2i32(as<0)
if as<0{goto bm
}
u=d
bn:eo= *_i32(a,uint32(u)+24)
ep= *_i32(a,uint32(u)+32)
eq= *_i32(a,uint32(u)+40)
er= *_i32(a,uint32(u)+48)
Fn380(m,eo,ep,eq,er,q+8)
a=m.M
if as<0{goto bo
}
v=e
bp:es= *_i32(a,uint32(v)+24)
et= *_i32(a,uint32(v)+32)
eu= *_i32(a,uint32(v)+40)
ev= *_i32(a,uint32(v)+48)
Fn380(m,es,et,eu,ev,q)
a=m.M
f2=Fn386(m,e)
a=m.M
f3=Fn386(m,d)
a=m.M
bQ=f2-f3
bR=bQ>>63
bk=base.I32_wrap_i64(bQ^bR-bR)
hY= *_f64(a,uint32(q))
hZ= *_f64(a,uint32(q)+8)
bl=bk-base.B2i32(0<bk)&base.F64_lt(hY,hZ)
goto G
bm:u=e
goto bn
bo:v=d
goto bp
E:dQ=dO
goto F
H:bp=1-bo
*_i32(a,uint32(b)+68)=bp
f8= *_i64(a,uint32(b)+40)
f9= *_i64(a,uint32(b)+32)
aD=60
bS=f8-P+f9*aD
bT=bS>>63
aE=bS^bT-bT
ga=base.I64_rem_s(aE,aD)
*_i64(a,uint32(b)+40)=ga
bU=base.I64_div_s(aE,int64(3600))
*_i64(a,uint32(b)+24)=bU
gb=base.I64_div_s(bU*-3600+aE,aD)
*_i64(a,uint32(b)+32)=gb
bq=bp
goto I
J:o=e
goto K
L:gc= *_i64(a,uint32(b)+40)
bX= -1
aF=1000000
bY=base.I64_div_u_s(Q^bX,aF)
*_i64(a,uint32(b)+40)=gc+(bY^bX)
bZ=Q+bY*aF+aF
*_i64(a,uint32(b)+48)=bZ
R=bZ
goto M
N:b0=1000000
b1=base.I64_div_u_s(R,b0)
gd= *_i64(a,uint32(b)+40)
b2=b1+gd
*_i64(a,uint32(b)+40)=b2
*_i64(a,uint32(b)+48)=R-b1*b0
y=b2
goto O
P:gf= *_i64(a,uint32(b)+32)
b3= -1
aG=60
b4=base.I64_div_u_s(y^b3,aG)
*_i64(a,uint32(b)+32)=gf+(b4^b3)
b5=y+b4*aG+aG
*_i64(a,uint32(b)+40)=b5
S=b5
goto Q
R:b6=60
b7=base.I64_div_u_s(S,b6)
gg= *_i64(a,uint32(b)+32)
b8=b7+gg
*_i64(a,uint32(b)+32)=b8
*_i64(a,uint32(b)+40)=S-b7*b6
z=b8
goto S
T:gi= *_i64(a,uint32(b)+24)
b9= -1
aH=60
ca=base.I64_div_u_s(z^b9,aH)
*_i64(a,uint32(b)+24)=gi+(ca^b9)
cb=z+ca*aH+aH
*_i64(a,uint32(b)+32)=cb
T=cb
goto U
V:cc=60
cd=base.I64_div_u_s(T,cc)
gj= *_i64(a,uint32(b)+24)
ce=cd+gj
*_i64(a,uint32(b)+24)=ce
*_i64(a,uint32(b)+32)=T-cd*cc
A=ce
goto W
X:gl= *_i64(a,uint32(b)+16)
cf= -1
aI=24
cg=base.I64_div_u_s(A^cf,aI)
*_i64(a,uint32(b)+16)=gl+(cg^cf)
ch=A+cg*aI+aI
*_i64(a,uint32(b)+24)=ch
U=ch
goto Y
Z:ci=24
cj=base.I64_div_u_s(U,ci)
gm= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=cj+gm
*_i64(a,uint32(b)+24)=U-cj*ci
goto aa
ab:gn= *_i64(a,uint32(b))
ck= -1
aJ=12
cl=base.I64_div_u_s(V^ck,aJ)
*_i64(a,uint32(b))=gn+(cl^ck)
cm=V+cl*aJ+aJ
*_i64(a,uint32(b)+8)=cm
W=cm
goto ac
ad:cn=12
co=base.I64_div_u_s(W,cn)
gp= *_i64(a,uint32(b))
*_i64(a,uint32(b))=co+gp
*_i64(a,uint32(b)+8)=W-co*cn
goto ae
af:aK=12
cq=base.I64_div_s(0-X,aK)
cr=cp+(cq^ -1)
*_i64(a,uint32(o))=cr
cs=X+cq*aK+aK
*_i64(a,uint32(o)+8)=cs
aL=cr
B=cs
goto ag
ah:ct=12
cu=base.I64_div_u_s(B,ct)
cv=aL+cu
*_i64(a,uint32(o))=cv
cw=B-cu*ct
*_i64(a,uint32(o)+8)=cw
aM=cv
aN=cw
goto ai
aj:if 0<=Z{s=Y
goto q
}
C=aM
aa=aN
cx=Y
cy=Z
bq:if C&3==0{goto br
}
bs:au=10237328
w:aO=aa+1
ey=base.B2i32(12<aO)
if 12<aO{goto bt
}
cz=aO
bu:cA=cx-1
gs=int64(*_i32(a,uint32(au+base.I32_wrap_i64(aa)<<2)))
aP=cy+gs
if aP<0{C=C+base.I64_extend_i32_u(ey)
aa=cz
cx=cA
cy=aP
goto bq
}
aU=cA
cF=aP
goto ap
br:gq=base.I64_rem_s(C,int64(400))
br=10237264
gr=base.I64_rem_s(C,int64(100))
if gr!=0{au=br
goto w
}
if gq==0{au=br
goto w
}
goto bs
bt:cz=aa-11
goto bu
al:aS=aQ+11
goto am
an:gt=base.I64_rem_s(ab,int64(400))
bs=10237264
gu=base.I64_rem_s(ab,int64(100))
if gu!=0{av=bs
goto r
}
if gt==0{av=bs
goto r
}
goto ao
aq:gw= *_i64(a,uint32(b))
cG= -1
aV=12
cH=base.I64_div_u_s(s^cG,aV)
*_i64(a,uint32(b))=gw+(cH^cG)
cI=s+cH*aV+aV
*_i64(a,uint32(b)+8)=cI
ac=cI
goto ar
as:cJ=12
cK=base.I64_div_u_s(ac,cJ)
gx= *_i64(a,uint32(b))
*_i64(a,uint32(b))=cK+gx
*_i64(a,uint32(b)+8)=ac-cK*cJ
goto at
au:eD= *_i32(a,uint32(d)+68)
if eD!=1{goto s
}
aw= *_i32(a,uint32(d)+64)
if aw==0{n=b
goto a
}
gC= *_i64(a,uint32(d)+176)
bt=f+20
bu=f+8
ax=0
eE=m.G0
J=eE-16
m.G0=J
if aw==ax{K=ax
goto n
}
bv=Fn358(m,aw,gC,J+8)
a=m.M
if bv==0{K=ax
goto n
}
if bt!=0{goto bv
}
bw:bw=1
if bu==0{K=bw
goto n
}
gD= *_i64(a,uint32(J)+8)
*_i64(a,uint32(bu))=gD
K=bw
n:m.G0=J+16
if K==0{n=b
goto a
}
cL= *_i64(a,uint32(e)+176)
cM=cL+86400
ad= *_i64(a,uint32(f)+8)
if base.B2i32(ad<cM)&base.B2i32(cM<=P+ad)!=0{n=b
goto a
}
aW= *_i64(a,uint32(d)+176)
if aW<ad{n=b
goto a
}
gE=base.I64_rem_s(P-cL+aW,int64(86400))
if gE<=aW-ad{n=b
goto a
}
gF= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+24)=gF-bW
gG= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+32)=gG-bV
n=b
goto a
av:eB= *_i32(a,uint32(d)+68)
if eB!=0{goto s
}
eC= *_i32(a,uint32(d)+64)
if eC==0{n=b
goto a
}
gy= *_i64(a,uint32(d)+176)
gz= *_i64(a,uint32(e)+176)
if 86399<gy+P-gz{n=b
goto a
}
gA= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+24)=gA-bW
gB= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+32)=gB-bV
n=b
goto a
bv:eF= *_i32(a,uint32(bv))
*_i32(a,uint32(bt))=eF
goto bw
aw:eH= *_i32(a,uint32(bA))
*_i32(a,uint32(by))=eH
goto ax
d: *_i32(a,uint32(f))=j
*_i32(a,uint32(c)+68)=1
*_i32(a,uint32(bC))=i
goto e
k:cU= *_i64(a,uint32(j)+176)
cV= *_i64(a,uint32(i)+176)
if cV<cU{goto d
}
if cU!=cV{goto e
}
hf= *_i64(a,uint32(j)+48)
hg= *_i64(a,uint32(i)+48)
if hf<=hg{goto e
}
goto d
ay:gP= *_i64(a,uint32(j)+24)
gQ= *_i64(a,uint32(i)+24)
if gQ<gP{goto d
}
goto az
aA:hp=int64(*_i32(a,uint32(l)+68))
cW=aX+hp
*_i64(a,uint32(c)+24)=cW
cX=cW
goto aB
aC:hq=int64(*_i32(a,uint32(k)+68))
*_i64(a,uint32(c)+24)=cX-hq
goto aD
aF:e0= *_i32(a,uint32(l)+64)
e1= *_i32(a,uint32(e0))
e2= *_i32(a,uint32(k)+64)
e3= *_i32(a,uint32(e2))
e4=Fn37990(m,e1,e3)
a=m.M
if e4!=0{O=az
goto m
}
O=1
goto m
aE:eW= *_i32(a,uint32(l)+56)
eX= *_i32(a,uint32(l)+68)
bE=3600
eY= *_i32(a,uint32(k)+56)
eZ= *_i32(a,uint32(k)+68)
bF=base.B2i32(eW+eX*bE==eY+eZ*bE)
goto aG
aH:aA=Fn370(m,l,k)
a=m.M
e5=base.B2i32(aA<0)
if aA<0{goto bx
}
w=k
by:e6= *_i32(a,uint32(w)+24)
e7= *_i32(a,uint32(w)+32)
e8= *_i32(a,uint32(w)+40)
e9= *_i32(a,uint32(w)+48)
Fn380(m,e6,e7,e8,e9,r+8)
a=m.M
if aA<0{goto bz
}
x=l
bA:fa= *_i32(a,uint32(x)+24)
fb= *_i32(a,uint32(x)+32)
fc= *_i32(a,uint32(x)+40)
fd= *_i32(a,uint32(x)+48)
Fn380(m,fa,fb,fc,fd,r)
a=m.M
hz=Fn386(m,l)
a=m.M
hA=Fn386(m,k)
a=m.M
cY=hz-hA
cZ=cY>>63
bG=base.I32_wrap_i64(cY^cZ-cZ)
h0= *_f64(a,uint32(r))
h1= *_f64(a,uint32(r)+8)
bH=bG-base.B2i32(0<bG)&base.F64_lt(h0,h1)
goto aK
bx:w=l
goto by
bz:x=k
goto bA
aI:dT=dR
goto aJ
aL:p=l
goto aM
aN:hD= *_i64(a,uint32(c)+40)
c0= -1
aY=1000000
c1=base.I64_div_u_s(ae^c0,aY)
*_i64(a,uint32(c)+40)=hD+(c1^c0)
c2=ae+c1*aY+aY
*_i64(a,uint32(c)+48)=c2
af=c2
goto aO
aP:c3=1000000
c4=base.I64_div_u_s(af,c3)
hE= *_i64(a,uint32(c)+40)
c5=c4+hE
*_i64(a,uint32(c)+40)=c5
*_i64(a,uint32(c)+48)=af-c4*c3
D=c5
goto aQ
aR:hG= *_i64(a,uint32(c)+32)
c6= -1
aZ=60
c7=base.I64_div_u_s(D^c6,aZ)
*_i64(a,uint32(c)+32)=hG+(c7^c6)
c8=D+c7*aZ+aZ
*_i64(a,uint32(c)+40)=c8
ag=c8
goto aS
aT:c9=60
da=base.I64_div_u_s(ag,c9)
hH= *_i64(a,uint32(c)+32)
db=da+hH
*_i64(a,uint32(c)+32)=db
*_i64(a,uint32(c)+40)=ag-da*c9
E=db
goto aU
aV:hJ= *_i64(a,uint32(c)+24)
dc= -1
a0=60
dd=base.I64_div_u_s(E^dc,a0)
*_i64(a,uint32(c)+24)=hJ+(dd^dc)
de=E+dd*a0+a0
*_i64(a,uint32(c)+32)=de
ah=de
goto aW
aX:df=60
dg=base.I64_div_u_s(ah,df)
hK= *_i64(a,uint32(c)+24)
dh=dg+hK
*_i64(a,uint32(c)+24)=dh
*_i64(a,uint32(c)+32)=ah-dg*df
F=dh
goto aY
aZ:hM= *_i64(a,uint32(c)+16)
di= -1
a1=24
dj=base.I64_div_u_s(F^di,a1)
*_i64(a,uint32(c)+16)=hM+(dj^di)
dk=F+dj*a1+a1
*_i64(a,uint32(c)+24)=dk
ai=dk
goto a0
a1:dl=24
dm=base.I64_div_u_s(ai,dl)
hN= *_i64(a,uint32(c)+16)
*_i64(a,uint32(c)+16)=dm+hN
*_i64(a,uint32(c)+24)=ai-dm*dl
goto a2
a3:hO= *_i64(a,uint32(c))
dn= -1
a2=12
do=base.I64_div_u_s(aj^dn,a2)
*_i64(a,uint32(c))=hO+(do^dn)
dp=aj+do*a2+a2
*_i64(a,uint32(c)+8)=dp
ak=dp
goto a4
a5:dq=12
dr=base.I64_div_u_s(ak,dq)
hP= *_i64(a,uint32(c))
*_i64(a,uint32(c))=dr+hP
*_i64(a,uint32(c)+8)=ak-dr*dq
goto a6
a7:a3=12
dt=base.I64_div_s(0-al,a3)
du=ds+(dt^ -1)
*_i64(a,uint32(p))=du
dv=al+dt*a3+a3
*_i64(a,uint32(p)+8)=dv
a4=du
G=dv
goto a8
a9:dw=12
dx=base.I64_div_u_s(G,dw)
dy=a4+dx
*_i64(a,uint32(p))=dy
dz=G-dx*dw
*_i64(a,uint32(p)+8)=dz
a5=dy
a6=dz
goto ba
bb:if 0<=an{t=am
goto u
}
H=a5
ao=a6
dA=am
dB=an
bB:if H&3==0{goto bC
}
bD:aB=10237328
x:a7=ao+1
fg=base.B2i32(12<a7)
if 12<a7{goto bE
}
dC=a7
bF:dD=dA-1
hS=int64(*_i32(a,uint32(aB+base.I32_wrap_i64(ao)<<2)))
a8=dB+hS
if a8<0{H=H+base.I64_extend_i32_u(fg)
ao=dC
dA=dD
dB=a8
goto bB
}
bd=dD
dI=a8
goto bh
bC:hQ=base.I64_rem_s(H,int64(400))
bI=10237264
hR=base.I64_rem_s(H,int64(100))
if hR!=0{aB=bI
goto x
}
if hQ==0{aB=bI
goto x
}
goto bD
bE:dC=ao-11
goto bF
bd:bb=a9+11
goto be
bf:hT=base.I64_rem_s(ap,int64(400))
bJ=10237264
hU=base.I64_rem_s(ap,int64(100))
if hU!=0{aC=bJ
goto v
}
if hT==0{aC=bJ
goto v
}
goto bg
bi:hW= *_i64(a,uint32(c))
dJ= -1
be=12
dK=base.I64_div_u_s(t^dJ,be)
*_i64(a,uint32(c))=hW+(dK^dJ)
dL=t+dK*be+be
*_i64(a,uint32(c)+8)=dL
aq=dL
goto bj
bk:dM=12
dN=base.I64_div_u_s(aq,dM)
hX= *_i64(a,uint32(c))
*_i64(a,uint32(c))=dN+hX
*_i64(a,uint32(c)+8)=aq-dN*dM
goto bl
}
func Fn1078(m*base.Module,l0 int32,l1 int32){a:=m.M
var V,W,g,c,X,Y,Z,aa,ab,q,ac,x,l,ad,f,ae int32
var r,n,y,s,z,af,b,t,A,B,ag,ah,e,C,o,ai int32
var aj,D,ak,al,am,an,ao,ap,aq,ar,as,at,u,j,au,E int32
var av,aw,ax,F,ay,az,aA,G,H,I,k,aB,J,aC,aD,aE int32
var K,aF,aG,aH,L,N,O,h,i,aI,P,aJ,aK,aL,Q,aM int32
var aN,aO,R,v,w,aP,aQ,aR,p,aS,aT,aU,aV,d,aW,S int32
var aX int32
var T,U int64
V=m.G0
W=m.G4
if V-W<65536{goto i
}
g=m.G0
c=g+ -64
m.G0=c
*_i64(a,uint32(c)+48)=4
*_i64(a,uint32(c)+40)=0
X= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+28)=g+ -24
*_i32(a,uint32(c)+24)=g+ -16
*_i32(a,uint32(c)+20)=g+ -28
*_i32(a,uint32(c)+16)=g+ -4
Y=Fn11538(m,X,8792687,g+-48)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y== -1{goto c
}
T= *_i64(a,uint32(c)+48)
if uint64(T-10)<=18446744073709551606{goto j
}
U= *_i64(a,uint32(c)+40)
if 251<=uint64(U){goto k
}
q= *_i32(a,uint32(c)+36)
ac=base.I32_div_u_s(q,int32(100))
x=ac+q
l=x+600
if base.B2i32(uint32(q)<=uint32(l))&base.B2i32(uint32(l)<4294967272)==0{goto l
}
*_i32(a,uint32(c)+32)=l
f=Fn11474(m,(x+628)&-8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if f==0{goto c
}
*_i32(a,uint32(f)+16)=l
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
r=f+20
n=g+ -32
y= *_i32(a,uint32(c)+60)
s= *_i32(a,uint32(c)+36)
z=base.I32_wrap_i64(T)
af=m.G0
b=af-48
m.G0=b
t=base.I32_wrap_i64(U)
if 250<uint32(t){goto m
}
if r==0{goto n
}
if n==0{goto o
}
if y==0{goto p
}
if uint32(z-10)<4294967287{goto q
}
*_i32(a,uint32(b)+44)=0
*_i64(a,uint32(b)+36)=0
if t!=0{goto r
}
A=30
s:B=Fn15057(m,b,z,A)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if B!=0{d=B
goto b
}
*_i32(a,uint32(b)+16)=r
*_i32(a,uint32(b))=y
*_i32(a,uint32(b)+4)=s
ah= *_i32(a,uint32(n))
*_i32(a,uint32(b)+20)=ah
e= *_i32(a,uint32(b)+32)
if e==0{goto t
}
C= *_i32(a,uint32(e))
if C!=b{d= -2
goto b
}
o= -1
ai= *_i32(a,uint32(e)+4)
switch ai-1{case 0,2:h=e
i=o
goto d
case 1:goto u
case 3:goto v
default:}
h=e
i=0
d:aI= *_i32(a,uint32(h))
if aI!=b{d=i
goto b
}
P= *_i32(a,uint32(h)+16)
if P!=0{goto w
}
x:Q= *_i32(a,uint32(h)+20)
if Q!=0{goto y
}
z:R= *_i32(a,uint32(h)+24)
if R==0{p=i
goto e
}
v=R
w=i
g:aP= *_i32(a,uint32(b)+44)
aQ= *_i32(a,uint32(b)+40)
m.T0[aQ].(func(*base.Module,int32,int32))(m,aP,v)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
p=w
e:aS= *_i32(a,uint32(b)+44)
aT= *_i32(a,uint32(b)+32)
aU= *_i32(a,uint32(b)+40)
m.T0[aU].(func(*base.Module,int32,int32))(m,aS,aT)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
d=p
b:m.G0=b+48
if d!=0{goto A
}
S= *_i32(a,uint32(c)+32)
*_i32(a,uint32(f)+16)=S
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
aX=0
*_u8(a,uint32(S+r))=uint8(aX)
c:m.G0=c- -64
return
i:base.Wasm_trap_unreachable()
for{}
a:return
j:Fn11511(m,2,9365193,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto c
k:Fn11511(m,3,9429392,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto c
l: *_i32(a,uint32(c))= -25
Fn11511(m,1,8439604,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto c
m:d= -2
goto b
n:d= -2
goto b
o:d= -2
goto b
p:d= -2
goto b
q:d= -2
goto b
r:A=t
goto s
t:d= -2
goto b
h:ak= *_i32(a,uint32(C)+4)
if D!=ak{h=e
i=o
goto d
}
al=Fn15059(m,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{goto B
}
O= *_i32(a,uint32(b)+32)
if O==0{d=o
goto b
}
h=O
i=o
goto d
u: *_i32(a,uint32(e)+4)=4
*_i32(a,uint32(e)+12)=s
D=s
goto h
v:aj= *_i32(a,uint32(e)+12)
D=aj
goto h
B:an= *_i32(a,uint32(e)+12)
if an!=0{goto f
}
ao= *_i32(a,uint32(e)+52)
if uint32(ao)<=255{goto C
}
D:aq= *_i32(a,uint32(e)+80)
ar= *_i32(a,uint32(e)+76)
if aq<ar{goto f
}
*_i32(a,uint32(e)+4)=1
as= *_i32(a,uint32(n))
at= *_i32(a,uint32(b)+20)
*_i32(a,uint32(n))=as-at
u=0
j= *_i32(a,uint32(b)+32)
if j==u{d=u
goto b
}
au= *_i32(a,uint32(j))
if au!=b{d=u
goto b
}
E= *_i32(a,uint32(j)+16)
if E!=0{goto E
}
F:F= *_i32(a,uint32(j)+20)
if F!=0{goto G
}
H:G=0
H= *_i32(a,uint32(j)+24)
if H!=0{v=H
w=G
goto g
}
p=G
goto e
f:I= -8
k= *_i32(a,uint32(b)+32)
if k==0{d=I
goto b
}
aB= *_i32(a,uint32(k))
if aB!=b{d=I
goto b
}
J= *_i32(a,uint32(k)+16)
if J!=0{goto I
}
J:K= *_i32(a,uint32(k)+20)
if K!=0{goto K
}
L:L= -8
N= *_i32(a,uint32(k)+24)
if N!=0{v=N
w=L
goto g
}
p=L
goto e
C:ap= *_i32(a,uint32(e)+56)
if 0<ap{goto f
}
goto D
E:av= *_i32(a,uint32(b)+44)
aw= *_i32(a,uint32(b)+40)
m.T0[aw].(func(*base.Module,int32,int32))(m,av,E)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto F
G:ay= *_i32(a,uint32(b)+44)
az= *_i32(a,uint32(b)+40)
m.T0[az].(func(*base.Module,int32,int32))(m,ay,F)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto H
I:aC= *_i32(a,uint32(b)+44)
aD= *_i32(a,uint32(b)+40)
m.T0[aD].(func(*base.Module,int32,int32))(m,aC,J)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto J
K:aF= *_i32(a,uint32(b)+44)
aG= *_i32(a,uint32(b)+40)
m.T0[aG].(func(*base.Module,int32,int32))(m,aF,K)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto L
w:aJ= *_i32(a,uint32(b)+44)
aK= *_i32(a,uint32(b)+40)
m.T0[aK].(func(*base.Module,int32,int32))(m,aJ,P)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto x
y:aM= *_i32(a,uint32(b)+44)
aN= *_i32(a,uint32(b)+40)
m.T0[aN].(func(*base.Module,int32,int32))(m,aM,Q)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto z
A:Fn11415(m,f)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(d)
goto c
}
func Fn3315(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,aV,b,U,V,W,aW,X,aX,B,aY,aZ,Y,Z,a0,aa int32
var ab,ac,ad,a1,C,a2,a3,a4,a5,a6,a7,c,D,ae,af,d int32
var a8,a9,k,ba,ag,bb,g,bc,bd,be,bf,bg,bh,bi,ah,ai int32
var e,bj,bk,E,bl,bm,aj,bn,bo,ak,al,i,bp,bq,am,br int32
var bs,an,bt,bu,bv,ao,ap,s,bw,h,aq,ar,as,at,F,au int32
var av,t,G,bx,aw,u,by,H,ax,ay,az,bz,I,v,J,aA int32
var aB,aC,l,bA,aD,aE,bB,o,bC,K,L,aF,aG,N,aH,O int32
var aI,aJ,aK,aL,aM,p,aN,bD,aO,aP,bE,bF,bG,bH,bI,q int32
var bJ,bK,aQ,P,Q,R,bL,aR,bM,bN,aS,w,bO,bP,x,y int32
var z,bQ,bR,n,f,aT,bS,bT,bU,aU,bV,A,S,bW,bX,T int32
var bY,bZ,b0,b1,b2,j,b3,b4,b5,b6 int32
_,_,_,_,_,_=be,bF,bH,bQ,b3,b5
r=0
aV=m.G0
b=aV-144
m.G0=b
U=2
*_u16(a,uint32(b)+84)=uint16(U)
V=26254004
*_i32(a,uint32(b)+80)=V
*_u16(a,uint32(b)+20)=uint16(U)
*_i32(a,uint32(b)+16)=V
W=1
aW= *_i32(a,uint32(l0)+28)
if aW!=W{goto m
}
B=l0+48
aY=int32(*_u8(a,uint32(l0)+56))
if aY==6{goto n
}
Y=1
Z=Fn11520(m,B,Y)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if Z!=0{C=Z
goto f
}
aa=B
ab=9
ac=Y
ad=4
o:Fn11503(m,ab,ac,0,ad,aa)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
j=b
b:b3=Fn35521(m,j+16)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5=Fn35521(m,j+80)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
m.G0=j+144
return
f: *_i32(a,uint32(b)+12)=0
a2= *_i32(a,uint32(C)+16)
a3=Fn3115(m,b+80,C+20,a2,b+12)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3== -1{goto p
}
*_i32(a,uint32(b)+12)=0
a7=m.G0
c=a7-144
m.G0=c
D=b+16
ae=int32(*_u16(a,uint32(D)+4))
if ae&1!=0{goto q
}
af=ae&30
r: *_u16(a,uint32(D)+4)=uint16(af)
d=b+12
a8= *_i32(a,uint32(d))
if a8<=0{goto s
}
n=l1
f=b
aT=c
t:m.G0=aT+144
bS= *_i32(a,uint32(f)+12)
*(*int32)(unsafe.Add(a,_consts[0]))=bS
bT= *_i32(a,uint32(f)+12)
if 0<bT{goto u
}
aU=0
bV= *_i32(a,uint32(f)+24)
A=int32(*_i16(a,uint32(f)+20))
if A<aU{goto v
}
S=A>>5
w:if S==0{goto x
}
*_i32(a,uint32(f)+12)=0
if A&17!=0{T=aU
goto g
}
if A&2!=0{goto y
}
bX= *_i32(a,uint32(f)+32)
T=bX
g:bY=Fn3090(m,T,S,f+12)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *_i32(a,uint32(f)+12)
*(*int32)(unsafe.Add(a,_consts[0]))=b0
b1= *_i32(a,uint32(f)+12)
if 0<b1{goto z
}
*_i32(a,uint32(n)+8)=262
*_i32(a,uint32(n))=bY
j=f
goto b
m:X=1
Fn11502(m,X,X)
a=m.M
aX=m.ExcPending
if aX==0{aa=r
ab=W
ac=r
ad=0
goto o
}
a:return
n:aZ= *_i32(a,uint32(B))
C=aZ
goto f
p:a5= *_i32(a,uint32(b)+12)
Fn3101(m,a5,9383050)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
j=b
goto b
q:af=2
goto r
s:a9=2
*_u16(a,uint32(c)+84)=uint16(a9)
*_i32(a,uint32(c)+80)=26254004
k=Fn33589(m,b+80,c+80,c+79,d)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
ag= *_i32(a,uint32(d))
if ag<=0{goto A
}
B:if ag!=1{x=l1
y=b
z=c
goto d
}
*_i32(a,uint32(d))=0
x=l1
y=b
z=c
d:bQ=Fn35521(m,k)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
n=x
f=y
aT=z
goto t
C:g=Fn35679(m,0,8588741,d)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(d))
if 0<bd{goto h
}
be=Fn35666(m,g,8588728,g,d)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(d))
if 0<bg{goto h
}
if g==0{goto D
}
bh= *_i32(a,uint32(g)+104)
bi= *_i32(a,uint32(g)+108)
ah=base.B2i32(bh<bi-1)
E:if ah==0{w=r
goto e
}
ai=r
F:e=Fn35654(m,g,ai,d)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(d))
if 0<bk{w=e
goto e
}
E=1
if e==0{goto G
}
bl= *_i32(a,uint32(e)+88)
bm=int32(*_i8(a,uint32(int32(uint32(bl)>>28))+uint32(_consts[1])))
aj=bm
H:if aj==2{goto I
}
aR=E
J:if g==0{goto K
}
bM= *_i32(a,uint32(g)+104)
bN= *_i32(a,uint32(g)+108)
aS=base.B2i32(bM<bN-1)
L:if aR==0{w=e
goto e
}
if aS!=0{ai=e
goto F
}
w=e
e:Fn35641(m,w)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
h:if g==0{x=l1
y=b
z=c
goto d
}
Fn35641(m,g)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
x=l1
y=b
z=c
goto d
A:bb=int32(*_u8(a,uint32(c)+79))
if bb!=0{goto C
}
goto B
D:ah=0
goto E
G:aj= -1
goto H
I:if e==0{goto M
}
bn= *_i32(a,uint32(e)+104)
bo= *_i32(a,uint32(e)+108)
ak=base.B2i32(bn<bo-1)
N:if ak==0{goto O
}
al=0
P:i=Fn35654(m,e,al,d)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(d))
if 0<bq{goto Q
}
am=0
if i==am{goto R
}
br= *_i32(a,uint32(i)+88)
bs=int32(*_i8(a,uint32(int32(uint32(br)>>28))+uint32(_consts[1])))
an=bs
S:if an!=0{q=am
goto i
}
if d!=0{goto T
}
U:s=0
j:bw= *_i32(a,uint32(d))
if 0<bw{Q=i
R=E
goto k
}
h=s
V:aq=32
ar=int32(*_u16(a,uint32(h)))
if ar==aq{av=h
goto W
}
as=h
at=ar
X:if at==0{goto Y
}
F=as+2
au=int32(*_u16(a,uint32(F)))
if au!=aq{as=F
at=au
goto X
}
av=F
W:t=av
Z:G=0
bx= *_i32(a,uint32(k)+8)
aw=int32(*_i16(a,uint32(c)+84))
if aw<G{goto aa
}
u=aw>>5
ab:by= *_i32(a,uint32(c)+72)
if t!=0{goto ac
}
H=s+by<<1
ad:ax=1
ay=(H-h)>>(uint(ax)%32)
az=int32(*_u16(a,uint32(k)+4))
if az&ax!=0{p=255
goto c
}
bz= *_i32(a,uint32(k)+8)
I=base.I32_extend16_s(az)
if I<0{goto ae
}
v=I>>5
af:if G<v{goto ag
}
J=v
ah:aA=v-J
if u<aA{goto ai
}
aB=aA
aj:aC=0
if aC<=u{goto ak
}
l=aC
al:if h==0{goto am
}
bA= *_i32(a,uint32(k)+16)
aD=0
aE=h+aD
if ay<aD{goto an
}
o=ay
ao:bC=base.B2i32(l<o)
K=base.B2i32(o<l)-bC
if l<o{goto ap
}
L=o
aq:if L<=0{p=K
goto c
}
if I&2!=0{goto ar
}
aF=bA
as:aG=J<<1+aF
if aG==aE{p=K
goto c
}
N=aG
aH=L+1
O=aE
at:aI=int32(*_u16(a,uint32(N)))
aJ=int32(*_u16(a,uint32(O)))
if aI==aJ{goto au
}
p=int32(uint32(aI-aJ)>>15)|1
c:aN=base.I32_extend8_s(p)
av: *_i32(a,uint32(c)+4)=h
if aN==0{goto aw
}
if t!=0{h=H+2
goto V
}
q=0
i:if e==0{goto ax
}
bJ= *_i32(a,uint32(e)+104)
bK= *_i32(a,uint32(e)+108)
aQ=base.B2i32(bJ<bK-1)
ay:if q!=0{P=q
goto l
}
if aQ!=0{al=i
goto P
}
P=q
l:Q=i
R=base.B2i32(P==0)
k:Fn35641(m,Q)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
aR=R
goto J
M:ak=0
goto N
O:Q=0
R=E
goto k
Q:P=0
goto l
R:an= -1
goto S
T:bt= *_i32(a,uint32(d))
if 0<bt{s=0
goto j
}
if i!=0{goto az
}
ap=1
aA: *_i32(a,uint32(d))=ap
goto U
az:bu= *_i32(a,uint32(i)+4)
bv= *_i32(a,uint32(i)+88)
ao=Fn35694(m,bu+20,bv,c+72)
a=m.M
if ao!=0{s=ao
goto j
}
ap=17
goto aA
aw:if e==0{goto aB
}
bD= *_i32(a,uint32(e))
aO=bD
aC:aP=Fn35512(m,c+8,aO,-1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=Fn35529(m,D,aP)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=Fn35521(m,aP)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
q=1
goto i
Y:t=0
goto Z
aa:u=bx
goto ab
ac:H=t
goto ad
ae:v=bz
goto af
ag:J=G
goto ah
ai:aB=u
goto aj
ak:l=aB
goto al
am:aN=base.I32_extend8_s(base.B2i32(l!=0))
goto av
an:bB=Fn35766(m,h+0)
a=m.M
o=bB
goto ao
ap:L=l
goto aq
ar:aF=k+6
goto as
au:aK=2
aL=1
aM=aH-aL
if aL<aM{N=N+aK
aH=aM
O=O+aK
goto at
}
p=K
goto c
aB:aO=0
goto aC
ax:aQ=0
goto ay
K:aS=0
goto L
u:Fn3097(m,0,9313997)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
*_i32(a,uint32(n)+8)=2
j=f
goto b
v:S=bV
goto w
x:Fn3101(m,1,8926097)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
*_i32(a,uint32(n)+8)=2
j=f
goto b
y:T=f+22
goto g
z:Fn3097(m,0,9370642)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(n)+8)=2
j=f
goto b
}
func Fn3522(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,L,b,N,q,O,r,P,s,Q,t,u,v,w,R,c int32
var S,x,T,n,U,V,W,y,X,Y,d,Z,aa,z,ab,A int32
var ac,ad,e,ae,af,B,ag,ah,ai,f,aj,ak,C,al,am,an int32
var ao,ap,g,aq,ar,D,as,at,au,av,aw,h,ax,ay,E,az int32
var aA,aB,aC,aD,i,aE,aF,F,aG,aH,aI,aJ,aK,j,aL,aM int32
var G,aN,aO,aP,o,aQ,aR,k,aS,aT,H,aU,I,J,p,aV int32
var aW,aX,K int32
l=0
L=m.G0
b=L-16
m.G0=b
Fn3096(m,l)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i64(a,uint32(b)+8)=0
q=1
O= *_i32(a,uint32(l0)+28)
if O!=q{goto j
}
s=l0+48
Q=int32(*_u8(a,uint32(l0)+56))
if Q==7{goto k
}
t=s
u=9
v=1
w=6
l:Fn11503(m,u,v,0,w,t)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:m.G0=b+16
return
a:return
k:c= *_i32(a,uint32(s))
if c!=0{goto m
}
n: *_i32(a,uint32(l1)+8)=2
goto b
j:r=1
Fn11502(m,r,r)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
t=l
u=q
v=l
w=0
goto l
o:x=Fn3523(m,b+8,c,9052750)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if x==0{goto p
}
Fn3096(m,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if x== -1{goto q
}
A=Fn3523(m,b+8,c,8963489)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if A==1{goto r
}
Fn3096(m,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if A== -1{goto s
}
am=Fn3524(m,b+8,c,8859673)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn3096(m,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if am== -1{goto t
}
at=Fn3523(m,b+8,c,8475327)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn3096(m,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if at== -1{goto u
}
aA=Fn3523(m,b+8,c,8745670)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn3096(m,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aA== -1{goto v
}
aH=Fn3524(m,b+8,c,8495110)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn3096(m,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aH== -1{goto w
}
aO=Fn3524(m,b+8,c,8891405)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
o=b+8
Fn3096(m,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aO== -1{goto x
}
J=1
y:if J==0{goto z
}
p= *_i32(a,uint32(b)+8)
if p!=0{goto A
}
K=0
B: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=K
goto b
m:S= *_i32(a,uint32(c)+24)
if S!=0{goto o
}
goto n
p:n= *_i32(a,uint32(b)+8)
if n!=0{goto C
}
y=0
D: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=y
goto b
C:U= *_i32(a,uint32(n)+16)
V=0
*_u8(a,uint32(n+U)+20)=uint8(V)
W= *_i32(a,uint32(b)+8)
y=W
goto D
q:Fn3101(m,1,8849555)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d= *_i32(a,uint32(b)+8)
if d==0{goto c
}
Z=int32(*_u8(a,uint32(d)+4))
if Z&64!=0{goto c
}
aa= *_i32(a,uint32(d))
z=aa-1
*_i32(a,uint32(d))=z
if z!=0{goto c
}
Fn11415(m,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
goto b
r: *_i32(a,uint32(b))=8963489
Fn11511(m,1,8418089,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e= *_i32(a,uint32(b)+8)
if e==0{goto b
}
ae=int32(*_u8(a,uint32(e)+4))
if ae&64!=0{goto b
}
af= *_i32(a,uint32(e))
B=af-1
*_i32(a,uint32(e))=B
if B!=0{goto b
}
Fn11415(m,e)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
s:Fn3101(m,1,8849555)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f= *_i32(a,uint32(b)+8)
if f==0{goto d
}
aj=int32(*_u8(a,uint32(f)+4))
if aj&64!=0{goto d
}
ak= *_i32(a,uint32(f))
C=ak-1
*_i32(a,uint32(f))=C
if C!=0{goto d
}
Fn11415(m,f)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d: *_i32(a,uint32(l1)+8)=2
goto b
t:Fn3101(m,1,8849555)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
g= *_i32(a,uint32(b)+8)
if g==0{goto e
}
aq=int32(*_u8(a,uint32(g)+4))
if aq&64!=0{goto e
}
ar= *_i32(a,uint32(g))
D=ar-1
*_i32(a,uint32(g))=D
if D!=0{goto e
}
Fn11415(m,g)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=2
goto b
u:Fn3101(m,1,8849555)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
h= *_i32(a,uint32(b)+8)
if h==0{goto f
}
ax=int32(*_u8(a,uint32(h)+4))
if ax&64!=0{goto f
}
ay= *_i32(a,uint32(h))
E=ay-1
*_i32(a,uint32(h))=E
if E!=0{goto f
}
Fn11415(m,h)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=2
goto b
v:Fn3101(m,1,8849555)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
i= *_i32(a,uint32(b)+8)
if i==0{goto g
}
aE=int32(*_u8(a,uint32(i)+4))
if aE&64!=0{goto g
}
aF= *_i32(a,uint32(i))
F=aF-1
*_i32(a,uint32(i))=F
if F!=0{goto g
}
Fn11415(m,i)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
g: *_i32(a,uint32(l1)+8)=2
goto b
w:Fn3101(m,1,8849555)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
j= *_i32(a,uint32(b)+8)
if j==0{goto h
}
aL=int32(*_u8(a,uint32(j)+4))
if aL&64!=0{goto h
}
aM= *_i32(a,uint32(j))
G=aM-1
*_i32(a,uint32(j))=G
if G!=0{goto h
}
Fn11415(m,j)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
goto b
x:Fn3101(m,1,8849555)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
k= *_i32(a,uint32(o))
if k!=0{goto E
}
F:I=0
*_i32(a,uint32(o)+4)=I
J=I
goto y
E:aS=int32(*_u8(a,uint32(k)+4))
if aS&64!=0{goto i
}
aT= *_i32(a,uint32(k))
H=aT-1
*_i32(a,uint32(k))=H
if H!=0{goto i
}
Fn11415(m,k)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
i: *_i32(a,uint32(o))=0
goto F
z: *_i32(a,uint32(l1)+8)=2
goto b
A:aV= *_i32(a,uint32(p)+16)
aW=0
*_u8(a,uint32(p+aV)+20)=uint8(aW)
aX= *_i32(a,uint32(b)+8)
K=aX
goto B
}
func Fn4449(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,ag,b,y,C,ah,z,ai,aj,D,E,ak,r,s,F,al int32
var G,H,am,an,e,f,I,J,K,L,N,ao,t,u,v,w int32
var ap,j,aq,ar,as,at,au,av,O,P,aw,Q,R,ax,S,T int32
var U,V,c,g,x,k,h,W,X,ay,i,Y,az,l,A,n int32
var B,Z,aA,o,aB,aC,aD,aa,aE,aF,aG,aH,ab,ac,aI,aJ int32
var aK,aL,ad,ae,p,q,aM,af,aN int32
d=0
ag=m.G0
b=ag-16
m.G0=b
y= *_i32(a,uint32(l0)+28)
if uint32(y-4)<=4294967292{goto n
}
z=l0+48
ai=int32(*_u8(a,uint32(l0)+56))
if ai==6{goto o
}
D=1
E=Fn11520(m,z,D)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if E!=0{r=E
goto h
}
t=9
u=z
v=4
w=D
d:Fn11503(m,t,w,0,v,u)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
b:m.G0=b+16
return
i:c= *_i32(a,uint32(b)+4)
g= *_i32(a,uint32(V))
if g!=0{goto p
}
Fn11415(m,c)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn11511(m,2,8856889,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
j:aw= *(*int32)(unsafe.Add(a,_consts[2]))
Q= *(*int32)(unsafe.Add(a,_consts[3]))
R=Fn11465(m,Q,4,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
S=Q<<2
if S!=0{goto q
}
r: *_i32(a,uint32(b)+4)=R
T=P
U=1
V=27983500
goto i
c:if e!=0{goto s
}
if f==0{P=j
goto j
}
at= *_i32(a,uint32(f)+16)
au=Fn4408(m,f+20,at,b+4,b,0,2)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au== -1{goto b
}
O=1
t:T=j
U=O
V=b
goto i
u:j=base.B2i32(N!=0)
goto c
v:j=0
goto c
n:C=1
Fn11502(m,C,3)
a=m.M
ah=m.ExcPending
if ah==0{t=C
u=d
v=0
w=d
goto d
}
a:return
h:if y==1{P=d
goto j
}
s=l0- -64
F=int32(*_u8(a,uint32(l0)+72))
if F!=6{goto w
}
an= *_i32(a,uint32(s))
e=d
f=an
e:if y!=3{j=0
goto c
}
I=int32(*_u8(a,uint32(l0)+88))
if I==3{j=1
goto c
}
J=2
if I==J{goto v
}
K=3
L=l0+80
N=Fn11523(m,L,K)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if N!=2{goto u
}
t=9
u=L
v=J
w=K
goto d
o:aj= *_i32(a,uint32(z))
r=aj
goto h
w:switch F-1{case 0:e=d
f=d
goto e
default:case 6:goto x
}
G=2
H=Fn11520(m,s,G)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if H!=0{e=d
f=H
goto e
}
t=9
u=s
v=27
w=G
goto d
x:al= *_i32(a,uint32(s))
e=al
f=d
goto e
s:aq= *(*int32)(unsafe.Add(a,_consts[4]))
ar=Fn4407(m,e,b+4,b,2)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar== -1{goto b
}
O=base.B2i32(e!=aq)
goto t
q:base.MemoryCopy(m,R,aw,S)
goto r
k:ae= *_i32(a,uint32(ad)+4)
p=Fn37997(m,ae)
a=m.M
q=Fn11462(m,(p+28)&-8)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(q)+16)=p
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=94489280513
af=q+20
if p!=0{goto y
}
z: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=q
aN=0
*_u8(a,uint32(p+af))=uint8(aN)
goto b
p:x=0
if g!=1{goto A
}
n=x
B=x
B:Z= *_i32(a,uint32(c+B<<2))
aA= *_i32(a,uint32(Z))
if 9<=aA{goto C
}
o=n+1
f:if o==g{goto D
}
aC= *_i32(a,uint32(l0)+28)
aD=int32(*(*uint8)(unsafe.Add(a,_consts[5])))
aa=g-o
if aa!=1{goto g
}
aE= *_i32(a,uint32(c))
if aE!=23248256{goto g
}
aF=int32(*_u8(a,uint32(r)+5))
if aF&2==0{goto g
}
Fn11415(m,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
ad=23248256
goto k
A:k=x
h=c
W=x
E:X= *_i32(a,uint32(h))
ay= *_i32(a,uint32(X))
if ay<=8{goto F
}
if k==0{goto G
}
*_i32(a,uint32(h-k<<2))=X
i=k
l:Y= *_i32(a,uint32(h+4))
az= *_i32(a,uint32(Y))
if 9<=az{goto H
}
l=i+1
m:A=W+2
if g&-2!=A{k=l
h=h+8
W=A
goto E
}
if g&1==0{o=l
goto f
}
n=l
B=A
goto B
F:i=k+1
goto l
G:i=0
goto l
H:if i!=0{*_i32(a,uint32(h-i<<2+4))=Y
l=i
goto m
}
l=0
goto m
C:if n!=0{*_i32(a,uint32(c+(B-n)<<2))=Z
o=n
goto f
}
o=0
goto f
D:Fn11415(m,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:aH= *_i32(a,uint32(r)+16)
*_i32(a,uint32(b)+12)=r+20
*_i32(a,uint32(b)+8)=aH
if uint32(aC)<3{goto I
}
ab=T
J:ac=Fn4434(m,b+12,b+8,1,c,aa,ab&1,U)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn11415(m,c)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if ac!=0{ad=ac
goto k
}
*_i32(a,uint32(l1)+8)=2
goto b
I:ab=aD
goto J
y:base.MemoryCopy(m,af,ae,p)
goto z
}
func Fn4569(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var r,j,k,L,N,O,P,Q,R,s,au,av,S,T,t,u int32
var v,U,d,i,b,aw,ax,ay,V,az,aA,W,w,X,Y,e int32
var f,x,aB,c,Z,y,z,A,aa,ab,B,C,D,E,F,ac int32
var ad,G,H,aC,I,l,n,ae,af,ag,ah,ai,aj,J,aD,aE int32
var ak,al,am,an,ao,ap,aq,o,ar,as,aF,K,at,g,h,p int32
var q int32
r=l1<<1
j= *_i32(a,uint32(l2)+4)
k= *_i32(a,uint32(l2))
if uint32(j-k)<uint32(r){goto j
}
t=k
u=j
k:if l1==0{p=t
q=u
goto d
}
v=l0
U=l1
d=t
i=u
l:b= *_i32(a,uint32(v))
if uint32(b)<=1119{goto m
}
if uint32(b+-8192)<=4351{goto n
}
if uint32(b-19968)<=20991{goto o
}
V= *(*int32)(unsafe.Add(a,_consts[6]))
if uint32(b)<uint32(V){goto f
}
az= *(*int32)(unsafe.Add(a,_consts[7]))
if uint32(az)<=uint32(b){goto f
}
aA=int32(*_u16(a,uint32((b-V)<<1)+uint32(_consts[8])))
e=0
f=aA
b:x=U-1
if b<=65292{goto p
}
switch b-65504{case 0:goto q
case 1:goto r
case 2:goto s
default:}
if b!=65293{goto t
}
c=8541
a:if e|base.B2i32(uint32(c)<32896)!=0{goto u
}
Z=0
v:if Z==0{goto w
}
if 255<uint32(c){o=c
goto g
}
*_u8(a,uint32(d))=uint8(c)
g=d+1
h=i
c:if x!=0{v=v+4
U=x
d=g
i=h
goto l
}
p=g
q=h
d: *_i32(a,uint32(l2)+4)=q
*_i32(a,uint32(l2))=p
return
j:L= *_i32(a,uint32(l2)+24)
N=1
O=j-L-20
P=int32(uint32(O)>>(uint(N)%32))
if uint32(r)<uint32(P){goto x
}
Q=r
y:R=Q+O
s=Fn11479(m,L,N,R,21)
a=m.M
au=m.ExcPending
if au!=0{goto e
}
if s==0{p=k
q=j
goto d
}
av= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=s
S=20
T=s+S
t=T+(k-av)-S
u=R+T
goto k
x:Q=P
goto y
e:return
m:aw=int32(*_u16(a,uint32(b<<1)+uint32(_consts[9])))
e=0
f=aw
goto b
n:ax=int32(*_u16(a,uint32(b<<1)+uint32(_consts[10])))
e=0
f=ax
goto b
o:ay=int32(*_u16(a,uint32(b<<1)+uint32(_consts[11])))
e=0
f=ay
goto b
f:W=0
w=b-57344
if 1879<uint32(w){e=W
f=W
goto b
}
X=94
Y=base.I32_div_u_s(w&65535,X)
e=1
f=Y<<8|(w-Y*X)+32545
goto b
g:ar=int32(uint32(o)>>8)&255
if uint32(ar)<95{goto z
}
as=177
A:aF=int32(uint32(ar+511)>>1)+as
K=o&255
if o&256!=0{goto B
}
at=K+126
C: *_u8(a,uint32(d)+1)=uint8(at)
*_u8(a,uint32(d))=uint8(aF)
g=d+2
h=i
goto c
h:ao=int32(*_u16(a,uint32(an)+2))
ap=94
aq=base.I32_div_u_s(ao,ap)
o=aq<<8+(ao-aq*ap+am)&65535
goto g
D:c=8514
goto a
i:c=f&65535
goto a
E:if b==8741{goto D
}
goto i
F:aB=0
*_u8(a,uint32(d))=uint8(aB)
g=d+1
h=i
goto c
p:if b==0{goto F
}
if b!=165{goto E
}
c=8559
goto a
s:c=8780
goto a
r:c=8562
goto a
q:c=8561
goto a
t:if b!=65340{goto i
}
c=8512
goto a
u:Z=c
goto v
w:y=84
z=0
G:A=(y+z)>>1
aa=A<<2
ab=int32(*_u16(a,uint32(aa)+uint32(_consts[12])))
if uint32(b)<uint32(ab){goto H
}
if uint32(b)<=uint32(ab){goto I
}
B=y
C=A+1
J:if C<B{y=B
z=C
goto G
}
D=388
E=0
K:F=(D+E)>>1
ac=F<<2
ad=int32(*_u16(a,uint32(ac)+uint32(_consts[13])))
if uint32(b)<uint32(ad){goto L
}
if uint32(b)<=uint32(ad){goto M
}
G=D
H=F+1
N:if H<G{D=G
E=H
goto K
}
*_i32(a,uint32(l2)+4)=i
*_i32(a,uint32(l2))=d
Fn4757(m,b,3348,l2)
a=m.M
aC=m.ExcPending
if aC!=0{goto e
}
I=x<<1
l= *_i32(a,uint32(l2)+4)
n= *_i32(a,uint32(l2))
if uint32(I)<=uint32(l-n){g=n
h=l
goto c
}
ae= *_i32(a,uint32(l2)+24)
af=1
ag=l-ae-20
ah=int32(uint32(ag)>>(uint(af)%32))
if uint32(I)<uint32(ah){goto O
}
ai=I
P:aj=ai+ag
J=Fn11479(m,ae,af,aj,21)
a=m.M
aD=m.ExcPending
if aD!=0{goto e
}
if J==0{p=n
q=l
goto d
}
aE= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=J
ak=20
al=J+ak
g=al+(n-aE)-ak
h=aj+al
goto c
H:B=A
C=z
goto J
I:am=11553
an=aa+22656752
goto h
L:G=F
H=E
goto N
M:am=37665
an=ac+22658624
goto h
O:ai=ah
goto P
z:as=113
goto A
B:at=K-base.B2i32(uint32(K)<96)+32
goto C
}
func Fn4599(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,z,A,h,n,o,b,B,C,D,E,F,G,H,I,i int32
var J,K,L,N,p,O,f,q,r,j,P,Q,R,S,s,T int32
var U,V,W,t,X,Y,Z,aa,k,ab,ac,ad,ae,af,ag,ah int32
var ai,u,g,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,l int32
var av,aw,ax,ay,az,aA,aB,aC,aD,v,d,aE,aF,aG,aH,w int32
var aI,aJ,aK,x,aL,aM,aN,c,e,aO int32
y=m.G0
z=m.G4
if y-z<65536{goto m
}
A=m.G0
m.G0=A-32
h=l0-66
n=l0& -3
o=l0+ -64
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
B= *_i32(a,uint32(l1)+24)
C= *_i32(a,uint32(l1)+16)
D=m.T0[C].(func(*base.Module,int32,int32)int32)(m,165,B)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if 0<=D{goto d
}
e= -1
e:aO=m.G0
m.G0=aO+32
return e
m:base.Wasm_trap_unreachable()
for{}
b:e=c
goto e
d:c=0
goto b
g:if uint32(l0)<=127{goto u
}
w= *_i32(a,uint32(l1)+16)
if uint32(l0-161)<=62{goto v
}
x= -1
aL= *_i32(a,uint32(l1)+24)
aM=m.T0[w].(func(*base.Module,int32,int32)int32)(m,x,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM<0{c=x
goto b
}
goto d
c: *_i32(a,uint32(l1)+28)=d
goto d
w:if n==64{goto x
}
v=144
y:d=v
goto c
z:aD=int32(*_u8(a,uint32(h)+uint32(_consts[14])))
d=aD
goto c
s:d=0
goto c
r:if base.B2i32(uint32(h)<9)&int32(base.Ui32(int32(449))>>(uint(h)%32))!=0{goto z
}
*_i32(a,uint32(l1)+28)=b& -16
l= -1
av= *_i32(a,uint32(l1)+24)
aw= *_i32(a,uint32(l1)+16)
ax=m.T0[aw].(func(*base.Module,int32,int32)int32)(m,l,av)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax<0{c=l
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
c=l
goto b
q:if int32(1)<<(uint(o)%32)&21!=0{goto A
}
u=1
B:if u==0{goto w
}
*_i32(a,uint32(l1)+28)=b& -16
g= -1
aj= *_i32(a,uint32(l1)+24)
ak= *_i32(a,uint32(l1)+16)
al=m.T0[ak].(func(*base.Module,int32,int32)int32)(m,g,aj)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al<0{c=g
goto b
}
an= *_i32(a,uint32(l1)+24)
ao= *_i32(a,uint32(l1)+16)
ap=m.T0[ao].(func(*base.Module,int32,int32)int32)(m,36,an)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap<0{c=g
goto b
}
ar= *_i32(a,uint32(l1)+24)
as= *_i32(a,uint32(l1)+16)
at=m.T0[as].(func(*base.Module,int32,int32)int32)(m,40,ar)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if 0<=at{goto f
}
c=g
goto b
p:if n==64{goto C
}
if base.B2i32(l0!=40)==0{goto D
}
*_i32(a,uint32(l1)+28)=b& -16
k= -1
ab= *_i32(a,uint32(l1)+24)
ac= *_i32(a,uint32(l1)+16)
ad=m.T0[ac].(func(*base.Module,int32,int32)int32)(m,k,ab)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad<0{c=k
goto b
}
af= *_i32(a,uint32(l1)+24)
ag= *_i32(a,uint32(l1)+16)
ah=m.T0[ag].(func(*base.Module,int32,int32)int32)(m,36,af)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if 0<=ah{goto f
}
c=k
goto b
o:switch l0-36{case 0:goto E
default:case 4:goto F
}
*_i32(a,uint32(l1)+28)=b& -16
t= -1
X= *_i32(a,uint32(l1)+24)
Y= *_i32(a,uint32(l1)+16)
Z=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,t,X)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if 0<=Z{goto f
}
c=t
goto b
n:p=b& -16
*_i32(a,uint32(l1)+28)=p
if uint32(l0-33)<=93{goto G
}
s= -1
T= *_i32(a,uint32(l1)+24)
U= *_i32(a,uint32(l1)+16)
V=m.T0[U].(func(*base.Module,int32,int32)int32)(m,s,T)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if 0<=V{goto d
}
c=s
goto b
t:d=b+2
goto c
i:if l0!=126{goto j
}
if b!=16{goto j
}
F= *_i32(a,uint32(l1)+24)
G= *_i32(a,uint32(l1)+16)
H=m.T0[G].(func(*base.Module,int32,int32)int32)(m,8254,F)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if 0<=H{goto d
}
e= -1
goto e
a:return 0
j:i=l0-33
if 62<uint32(i){goto k
}
if b!=32{goto k
}
J= *_i32(a,uint32(l1)+24)
K= *_i32(a,uint32(l1)+16)
L=m.T0[K].(func(*base.Module,int32,int32)int32)(m,l0+65344,J)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto d
}
e= -1
goto e
k:if b!=128{goto H
}
if 93<uint32(i){goto g
}
I: *_i32(a,uint32(l1)+32)=l0
d=b+1
goto c
H:if 93<uint32(i){goto g
}
if b==144{goto I
}
goto g
G:O= *_i32(a,uint32(l1)+32)
f=l0+O*94-3135
if p==128{goto J
}
if 7210<uint32(f){goto h
}
r=int32(*_u16(a,uint32(f<<1)+uint32(_consts[15])))
if r!=0{j=r
goto l
}
h:j= -1
l:P= *_i32(a,uint32(l1)+24)
Q= *_i32(a,uint32(l1)+16)
R=m.T0[Q].(func(*base.Module,int32,int32)int32)(m,j,P)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if 0<=R{goto d
}
e= -1
goto e
J:if 7807<uint32(f){goto h
}
q=int32(*_u16(a,uint32(f<<1)+uint32(_consts[16])))
if q==0{goto h
}
j=q
goto l
F:d=b+3
goto c
E:d=b+1
goto c
C:d=128
goto c
D:d=b+1
goto c
A:u=base.B2i32(4<uint32(o))
goto B
x:v=128
goto y
u:aE= *_i32(a,uint32(l1)+24)
aF= *_i32(a,uint32(l1)+16)
aG=m.T0[aF].(func(*base.Module,int32,int32)int32)(m,l0,aE)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if 0<=aG{goto d
}
e= -1
goto e
v:aI= *_i32(a,uint32(l1)+24)
aJ=m.T0[w].(func(*base.Module,int32,int32)int32)(m,l0+65216,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if 0<=aJ{goto d
}
e= -1
goto e
}
func Fn5146(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,an,g,w,k,ao,x,ap,y,z,A,h,aq,ar,B,as int32
var at,l,C,au,D,av,aw,b,n,ax,i,d,E,ay,az,aA int32
var aB,F,G,aC,aD,H,I,J,K,L,aE,aF,N,o,c,p int32
var q,aG,j,e,O,P,aH,aI,aJ,Q,R,aK,aL,S,T,U int32
var V,W,aM,aN,X,r,aO,Y,aP,Z,f,aQ,aa,ab,s,ac int32
var aR,t,ad,ae,af,aS,ag,ah,aT,ai,aj,u,ak,aU,al,aV int32
var aW,aX,aY,aZ,a0,a1,am,a2,a3,a4 int32
_=aV
v=0
Fn13408(m,l1,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
g= *(*int32)(unsafe.Add(a,_consts[17]))
if g==0{goto d
}
w= *(*int32)(unsafe.Add(a,_consts[18]))
if 0<w{goto o
}
y=g
p:Fn38023(m,y)
a=m.M
z=0
*(*int32)(unsafe.Add(a,_consts[17]))=z
A= *(*int32)(unsafe.Add(a,_consts[19]))
if A==z{goto d
}
h=A
q:aq= *_i32(a,uint32(h))
Fn641(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
B= *_i32(a,uint32(h)+4)
Fn38023(m,h)
a=m.M
if B!=0{h=B
goto q
}
d:as=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if as==1{goto r
}
s:l= *(*int32)(unsafe.Add(a,_consts[21]))
C= *_i32(a,uint32(l)+4)
if C&64!=0{goto e
}
if C&128!=0{goto t
}
Fn11415(m,l)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
e:D= *(*int32)(unsafe.Add(a,_consts[22]))
if D==0{goto f
}
Fn38023(m,D)
a=m.M
f:return 0
a:return 0
o:k=g
u:ao= *_i32(a,uint32(k))
Fn38023(m,ao)
a=m.M
x=k+12
if uint32(x)<uint32(g+w*12){k=x
goto u
}
ap= *(*int32)(unsafe.Add(a,_consts[17]))
y=ap
goto p
v:av= *(*int32)(unsafe.Add(a,_consts[23]))
aw= *_i32(a,uint32(av)+116)
if aw==0{goto g
}
b= *(*int32)(unsafe.Add(a,_consts[24]))
if b!=0{goto w
}
x:c= *(*int32)(unsafe.Add(a,_consts[25]))
if c==0{goto g
}
p=0
q= *_i32(a,uint32(c)+20)
if q==p{r=p
goto h
}
aG= *_i32(a,uint32(c)+16)
j=q
e=aG+q<<5
y:O=e-32
P=int32(*_u8(a,uint32(e-24)))
if P==0{goto b
}
if P==14{goto i
}
aH= *_i32(a,uint32(O))
aI=int32(*_u8(a,uint32(aH)))
if aI!=1{goto i
}
r=j
h: *_i32(a,uint32(c)+20)=r
g:aO=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
Y= *(*int32)(unsafe.Add(a,_consts[27]))
if Y!=0{goto z
}
A:u= *(*int32)(unsafe.Add(a,_consts[21]))
ak= *_i32(a,uint32(u)+4)
if ak&64!=0{goto j
}
if ak&128!=0{goto B
}
Fn11415(m,u)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
j:al= *(*int32)(unsafe.Add(a,_consts[22]))
if al!=0{goto C
}
D:if aO&1==0{goto E
}
aX= *(*int32)(unsafe.Add(a,_consts[23]))
Fn38023(m,aX)
a=m.M
F:aY= *(*int32)(unsafe.Add(a,_consts[28]))
*(*int32)(unsafe.Add(a,_consts[29]))=aY
aZ= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[31]))=aZ
a0= *(*int32)(unsafe.Add(a,_consts[32]))
*(*int32)(unsafe.Add(a,_consts[33]))=a0
a1= *(*int32)(unsafe.Add(a,_consts[34]))
am=Fn13251(m,a1,8827380,12)
a=m.M
if am!=0{goto G
}
H:a4=0
*(*uint8)(unsafe.Add(a,_consts[35]))=uint8(a4)
goto f
r:at=int32(*(*uint8)(unsafe.Add(a,_consts[35])))
if at&1!=0{goto v
}
goto s
t:Fn38023(m,l)
a=m.M
goto e
w:n= *_i32(a,uint32(b)+20)
if n==0{o=v
goto k
}
ax= *_i32(a,uint32(b)+16)
i=n
d=ax+n<<5
I:E=d-32
ay=int32(*_u8(a,uint32(d-24)))
if ay==0{goto l
}
az= *_i32(a,uint32(E))
aA=int32(*_u8(a,uint32(az)))
if aA==1{goto J
}
aB= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=aB-1
F=i<<5-32
G= *_i32(a,uint32(b)+16)
aC= *_i32(a,uint32(b)+12)
aD= *_i32(a,uint32(d-16))
H=G+(aC|aD)<<2
I= *_i32(a,uint32(H))
if F!=I{goto K
}
aF= *_i32(a,uint32(d-20))
*_i32(a,uint32(H))=aF
l:N=i-1
if N!=0{i=N
d=E
goto I
}
o=v
k: *_i32(a,uint32(b)+20)=o
goto x
J:o=i
goto k
K:J=I
L:K=J+G
L= *_i32(a,uint32(K)+12)
if L!=F{J=L
goto L
}
aE= *_i32(a,uint32(d-20))
*_i32(a,uint32(K)+12)=aE
goto l
M:r=p
goto h
b:X=j-1
if X!=0{j=X
e=O
goto y
}
goto M
i:aJ= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=aJ-1
Q=j<<5-32
R= *_i32(a,uint32(c)+16)
aK= *_i32(a,uint32(c)+12)
aL= *_i32(a,uint32(e-16))
S=R+(aK|aL)<<2
T= *_i32(a,uint32(S))
if Q==T{aN= *_i32(a,uint32(e-20))
*_i32(a,uint32(S))=aN
goto b
}
U=T
N:V=U+R
W= *_i32(a,uint32(V)+12)
if W!=Q{U=W
goto N
}
aM= *_i32(a,uint32(e-20))
*_i32(a,uint32(V)+12)=aM
goto b
z:aP= *(*int32)(unsafe.Add(a,_consts[36]))
Z=Y<<5
f=aP
O:aQ=int32(*_u8(a,uint32(f+8)))
if aQ==0{goto m
}
aa=f+24
ab= *_i32(a,uint32(aa))
s= *(*int32)(unsafe.Add(a,_consts[37]))
if s==0{goto c
}
ac= *_i32(a,uint32(s)+4)
if ac<=0{goto c
}
aR= *_i32(a,uint32(s))
t=aR
ad=ac
P:ae= *_i32(a,uint32(t))
af= *_i32(a,uint32(ae)+12)
if uint32(ab)<uint32(af){goto n
}
aS= *_i32(a,uint32(ae)+4)
if uint32(af+aS)<=uint32(ab){goto n
}
ah=1
Q:if ah==0{goto m
}
*_i32(a,uint32(aa))=0
Fn13308(m,27968928,f)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
m:ai=32
aj=Z-ai
if aj!=0{Z=aj
f=f+ai
goto O
}
goto A
c:ah=0
goto Q
n:ag=ad-1
if ag!=0{t=t+4
ad=ag
goto P
}
goto c
B:Fn38023(m,u)
a=m.M
goto j
C:Fn38023(m,al)
a=m.M
goto D
E:aV=28100184
aW= *(*int32)(unsafe.Add(a,_consts[38]))
*(*int32)(unsafe.Add(a,_consts[39]))=aW
*(*int32)(unsafe.Add(a,_consts[38]))=3897
goto F
G:a2= *_i32(a,uint32(am))
a3= *(*int32)(unsafe.Add(a,_consts[40]))
*_i32(a,uint32(a2)+4)=a3
goto H
}
func Fn5513(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,by,q,e,av,bz,bA,bB,aw,bC,bD,b,bE,bF,bG,c int32
var bH,bI,ax,bJ,ay,G,r,Z,az,aA,aB,bK,aC,aD,aE,aF int32
var aa,aG,bL,aH,ab,bM,bN,bO,bP,aI,bQ,H,bR,s,h,bS int32
var bT,aJ,bU,j,bV,bW,bX,aK,bY,bZ,b0,b1,b2,b3,i,I int32
var b4,b5,ac,aL,aM,t,aN,aO,ad,f,J,aP,u,aQ,ae,aR int32
var b6,v,K,b7,L,af,N,aS,O,w,k,x,ag,aT,ah,aU int32
var aV,ai,aj,y,z,P,Q,aW,R,A,B,d,b8,aX,b9,aY int32
var ak,ca,cb,cc,cd,aZ,ce,a0,cf,C,cg,a1,ch,ci,cj,ck int32
var S,cl,a2,a3,a4,a5,al,l,am,D,a6,an,a7,a8,T,U int32
var a9,ba,cm,bb,bc,bd,be,ao,n,ap,E,bf,aq,bg,bh,V int32
var W,bi,bj,cn,bk,bl,bm,bn,ar,o,as,F,bo,at,bp,bq int32
var X,Y,br,bs,co,bt,cp,g int32
var bu,bv,bw,au,bx,cq int64
var cr float64
_=bY
p=0
by=m.G0
q=by-16
m.G0=q
e= *_i32(a,uint32(l0)+4)
av= *_i32(a,uint32(e)+4)
if av==p{g=p
goto c
}
bz= *_i32(a,uint32(e)+40)
bA=Fn36675(m,av,bz-1,l1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA!=0{goto s
}
bC= *_i32(a,uint32(e)+4)
bD= *_i32(a,uint32(e)+40)
b=Fn36673(m,bC,bD-1,l1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(e)+4)
bG= *_i32(a,uint32(e)+40)
c=Fn36674(m,bF,bG-1,l1)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(e)+8)
ax= *_i32(a,uint32(bI+l1<<2))
switch ax-16{case 0:goto t
case 1:goto u
case 2,3,6,8,9:goto v
case 4,5,7:goto w
case 10:goto x
default:}
if uint32(ax-700)<2{goto y
}
v:if 2<=uint32(c){goto z
}
if c==0{goto A
}
cj=int32(*_u8(a,uint32(b)))
ck= *_i32(a,uint32(cj<<2)+uint32(_consts[41]))
S=ck
j: *_i32(a,uint32(l2))=S
cl= *_i32(a,uint32(S)+4)
if cl&64!=0{goto B
}
a2=262
C: *_i32(a,uint32(l2)+8)=a2
b:g=1
c:m.G0=q+16
return g
a:return 0
s:aw=1
*_i32(a,uint32(l2)+8)=aw
g=aw
goto c
y:a3=8397116
if c==0{goto D
}
a4=int32(*_u8(a,uint32(b)))
if a4==0{goto E
}
a5=1
al=b+a5
l=a3
am=c-a5
D=a4
F:a6=int32(*_u8(a,uint32(l)))
if D!=a6{T=l
U=D
goto d
}
if a6==0{T=l
U=D
goto d
}
if am==0{T=l
U=D
goto d
}
an=1
a7=l+an
a8=int32(*_u8(a,uint32(al)))
if a8!=0{al=al+an
l=a7
am=am-an
D=a8
goto F
}
T=a7
U=0
d:a9=T
ba=U
G:cm=int32(*_u8(a,uint32(a9)))
bb=ba-cm
H:if bb==0{goto I
}
bc=8397115
if c==0{goto J
}
bd=int32(*_u8(a,uint32(b)))
if bd==0{goto K
}
be=1
ao=b+be
n=bc
ap=c-be
E=bd
L:bf=int32(*_u8(a,uint32(n)))
if E!=bf{V=n
W=E
goto e
}
if bf==0{V=n
W=E
goto e
}
if ap==0{V=n
W=E
goto e
}
aq=1
bg=n+aq
bh=int32(*_u8(a,uint32(ao)))
if bh!=0{ao=ao+aq
n=bg
ap=ap-aq
E=bh
goto L
}
V=bg
W=0
e:bi=V
bj=W
M:cn=int32(*_u8(a,uint32(bi)))
bk=bj-cn
N:if bk==0{goto O
}
bl=9242706
if c==0{goto P
}
bm=int32(*_u8(a,uint32(b)))
if bm==0{goto Q
}
bn=1
ar=b+bn
o=bl
as=c-bn
F=bm
R:bo=int32(*_u8(a,uint32(o)))
if F!=bo{X=o
Y=F
goto f
}
if bo==0{X=o
Y=F
goto f
}
if as==0{X=o
Y=F
goto f
}
at=1
bp=o+at
bq=int32(*_u8(a,uint32(ar)))
if bq!=0{ar=ar+at
o=bp
as=as-at
F=bq
goto R
}
X=bp
Y=0
f:br=X
bs=Y
S:co=int32(*_u8(a,uint32(br)))
bt=bs-co
T:if bt==0{goto U
}
cr=Fn13787(m,b,0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
*_i32(a,uint32(l2)+8)=5
*_f64(a,uint32(l2))=cr
goto b
k: *_i32(a,uint32(l2)+8)=4
*_i64(a,uint32(l2))=base.I64_extend_i32_u(ab)
goto b
u:i=0
if b==i{R=i
goto g
}
I=Fn37997(m,b)
a=m.M
b4=int32(*_u8(a,uint32(b)))
if b4!=92{goto l
}
b5=int32(*_u8(a,uint32(b)+1))
if b5!=120{goto l
}
ac=1
aL=int32(uint32(I-2)>>(uint(ac)%32))
if uint32(aL)<=uint32(ac){goto V
}
aM=aL
W:t=Fn38022(m,aM)
a=m.M
if t==0{R=i
goto g
}
aN=int32(*_u8(a,uint32(b)+2))
if aN!=0{goto X
}
aS=t
Y:P=aS-t
Q=t
m:aW=Fn38025(m,Q,P+1)
a=m.M
if aW==0{goto Z
}
*_i32(a,uint32(q+8))=P
R=aW
g:A=R
aa:if A==0{g=p
goto c
}
B= *_i32(a,uint32(q)+8)
d=Fn11462(m,(B+28)&-8)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(d)+16)=B
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
aX=d+20
if B!=0{goto ab
}
ac:b9=0
*_u8(a,uint32(aX+B))=uint8(b9)
aY=1
ak=Fn11147(m,d)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb= *_i32(a,uint32(ak)+104)
*_i32(a,uint32(l2)+8)=265
*_i32(a,uint32(l2))=cb
cc=int32(*_u16(a,uint32(ak)+80))
cd=cc|16
*_u16(a,uint32(ak)+80)=uint16(cd)
aZ= *_i32(a,uint32(d)+4)
if aZ&64!=0{goto n
}
ce= *_i32(a,uint32(d))
a0=ce-1
*_i32(a,uint32(d))=a0
if a0!=0{goto n
}
if aZ&128!=0{goto ad
}
Fn11415(m,d)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
n:Fn38023(m,A)
a=m.M
g=aY
goto c
x:ab=Fn37980(m,b,q+12,10)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if l3==0{goto k
}
bN= *_i32(a,uint32(l3))
if bN!=3{goto k
}
bO= *_i32(a,uint32(e))
bP= *_i32(a,uint32(bO))
aI=Fn36687(m,bP,ab,262144)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if aI<0{g=p
goto c
}
H= *_i32(a,uint32(l0)+68)
bR=m.G0
s=bR-16
m.G0=s
h=Fn11470(m,1,32)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(H-8))
aJ= *_i32(a,uint32(bT)+4)
*_i32(a,uint32(h)+8)=776
*_i32(a,uint32(h))=H
*_i32(a,uint32(h)+24)=ab
*_i32(a,uint32(h)+20)=aI
bU= *_i32(a,uint32(aJ))
*_i32(a,uint32(h)+16)=bU
j=Fn11205(m,23285520,h,0,9140525)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if j!=0{goto ae
}
Fn11415(m,h)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
af:m.G0=s+16
if j==0{g=p
goto c
}
b1= *_i32(a,uint32(j)+104)
*_i32(a,uint32(l2)+8)=265
*_i32(a,uint32(l2))=b1
b2=int32(*_u16(a,uint32(j)+80))
b3=b2|16
*_u16(a,uint32(j)+80)=uint16(b3)
goto b
w:bu=0
G=b
o:r=G+1
Z=int32(*_i8(a,uint32(G)))
az=Z&255
if az==32{G=r
goto o
}
if 4294967290<uint32(Z-14){G=r
goto o
}
aA=1
switch az-43{case 0:aB=aA
goto p
default:case 2:goto ag
}
aC=r-1
aD=Z
aE=aA
ah:aF=aD-48
if uint32(aF)<=9{goto ai
}
au=bu
aj:if aE!=0{goto ak
}
bx=au
al: *_i32(a,uint32(l2)+8)=4
*_i64(a,uint32(l2))=bx
goto b
t:bJ=int32(*_u8(a,uint32(b)))
if bJ==116{goto am
}
ay=2
an: *_i32(a,uint32(l2)+8)=ay
goto b
am:ay=3
goto an
p:bK=int32(*_i8(a,uint32(r)))
aC=r
aD=bK
aE=aB
goto ah
ag:aB=0
goto p
ai:aa=aC+1
aG=aF
bv=bu
ao:bw=bv*10-base.I64_extend_i32_u(aG)
bL=int32(*_i8(a,uint32(aa)))
aH=bL-48
if uint32(aH)<10{aa=aa+1
aG=aH
bv=bw
goto ao
}
au=bw
goto aj
ak:bx=0-au
goto al
ae:bW= *_i32(a,uint32(H))
*_i32(a,uint32(H))=bW+1
bX= *_i32(a,uint32(aJ)+36)
aK= *_i32(a,uint32(j)+104)
cq= *_i64(a,uint32(aK)+8)
*_i32(a,uint32(s)+8)=13
*_i32(a,uint32(s))=aK
bY=Fn13297(m,bX,cq,s)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto af
l:O=Fn38022(m,I+1)
a=m.M
if O==0{R=i
goto g
}
if I==0{P=i
Q=O
goto m
}
w=i
k=i
ap:x=w+1
ag=b+w
aT=int32(*_u8(a,uint32(ag)))
if aT!=92{ai=aT
aj=x
goto q
}
ah=int32(*_u8(a,uint32(b+x)))
if ah==92{goto aq
}
if ah&252!=48{goto ar
}
aU=int32(*_u8(a,uint32(ag+2)))
if aU&248!=48{goto as
}
aV=int32(*_u8(a,uint32(ag+3)))
if aV&248!=48{goto at
}
ai=ah<<6+aU<<3+aV+80
aj=w+4
q: *_u8(a,uint32(k+O))=uint8(ai)
y=aj
z=k+1
h:if uint32(y)<uint32(I){w=y
k=z
goto ap
}
P=z
Q=O
goto m
V:aM=ac
goto W
X:aO=aN
ad=b+2
f=t
au:J=ad+1
aP=aO&255
if 126<uint32(aP){goto av
}
u=int32(*_u8(a,uint32(J)))
if u==0{goto aw
}
aQ=int32(*_u8(a,uint32(aP)+uint32(_consts[42])))
if aQ==255{goto ax
}
ae=ad+2
if 126<uint32(u){v=ae
K=f
goto i
}
aR=int32(*_u8(a,uint32(u)+uint32(_consts[42])))
if aR==255{v=ae
K=f
goto i
}
b6=aR|aQ<<4
*_u8(a,uint32(f))=uint8(b6)
v=ae
K=f+1
i:b7=int32(*_u8(a,uint32(v)))
L=b7
af=v
N=K
r:if L&255!=0{aO=L
ad=af
f=N
goto au
}
aS=N
goto Y
av:v=J
K=f
goto i
aw:L=u
af=J
N=f
goto r
ax:L=u
af=J
N=f
goto r
aq:ai=92
aj=w+2
goto q
ar:y=x
z=k
goto h
as:y=x
z=k
goto h
at:y=x
z=k
goto h
Z:Fn38023(m,Q)
a=m.M
A=0
goto aa
ab:base.MemoryCopy(m,aX,A,B)
goto ac
ad:Fn38023(m,d)
a=m.M
Fn38023(m,A)
a=m.M
g=aY
goto c
z:C=Fn11465(m,c,1,24)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(C)+16)=c
*_i64(a,uint32(C)+8)=0
*_i64(a,uint32(C))=94489280513
a1=C+20
if c!=0{goto ay
}
az:ch=0
*_u8(a,uint32(a1+c))=uint8(ch)
S=C
goto j
ay:base.MemoryCopy(m,a1,b,c)
goto az
A:ci= *(*int32)(unsafe.Add(a,_consts[43]))
S=ci
goto j
B:a2=6
goto C
D:bb=0
goto H
E:a9=a3
ba=0
goto G
I: *_i32(a,uint32(l2)+8)=5
*_i64(a,uint32(l2))=9218868437227405312
goto b
J:bk=0
goto N
K:bi=bc
bj=0
goto M
O: *_i32(a,uint32(l2)+8)=5
*_i64(a,uint32(l2))= -4503599627370496
goto b
P:bt=0
goto T
Q:br=bl
bs=0
goto S
U: *_i32(a,uint32(l2)+8)=5
*_i64(a,uint32(l2))=9221120237041090560
goto b
}
func Fn5514(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var N,aT,O,aU,c,aV,i,g,s,P,Q,R,aW,S,T,U int32
var V,t,W,aX,X,u,v,aY,Y,w,Z,j,k,aa,aZ,a0 int32
var ab,x,ac,y,l,a1,ad,a2,a3,e,ae,a4,a5,af,a6,ag int32
var a7,ah,ai,n,a8,aj,z,A,a9,ba,ak,b,bb,bc,bd,be int32
var bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,d,bt int32
var bu,bv,bw,o,bx,by,bz,al,am,bA,B,C,an,bB,p,bC int32
var bD,ao,bE,bF,D,bG,bH,ap,bI,bJ,bK,aq,bL,ar,as,bM int32
var at,bN,E,bO,bP,au,bQ,bR,F,bS,bT,bU,bV,bW,bX,bY int32
var av,bZ,b0,aw,b1,b2,b3,b4,f,b5,b6,ax,b7,q,h,G int32
var ay,az,aA,b8,aB,aC,aD,aE,H,aF,b9,aG int32
var aH,aI,aJ,I,aK,aL,ca,cb,J,cc,r,cd,ce,cf,aM,aN int64
var aO,K,aP,aQ,aR,L,aS int64
_=ca
N= *_i32(a,uint32(l1)+68)
aT=int32(*_u16(a,uint32(l0)+14))
if aT&12==4{goto q
}
if l2!=6{goto b
}
if N==0{goto b
}
b1= *_i32(a,uint32(l1)+64)
if b1&-2147418113!=5{goto b
}
b2=Fn13668(m,l1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*_i32(a,uint32(l1)+64)=2
Fn13803(m,l1)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
f=Fn11436(m)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6=0
*_u8(a,uint32(f)+21)=uint8(b6)
if b2!=0{goto r
}
ax=102
s: *_u8(a,uint32(f)+20)=uint8(ax)
*_i32(a,uint32(f)+16)=1
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
b:return 1
t:b7= *_i32(a,uint32(l))
aP=0
q=b7+21
f:h=q+1
G=int32(*_i8(a,uint32(q)))
ay=G&255
if ay==32{q=h
goto f
}
if 4294967290<uint32(G-14){q=h
goto f
}
az=1
switch ay-43{case 0:aA=az
goto g
default:case 2:goto u
}
aB=h-1
aC=G
aD=az
v:aE=aC-48
if uint32(aE)<=9{goto w
}
L=aP
x:if aD!=0{goto y
}
aS=L
z: *_i64(a,uint32(l1)+32)=aS-1
return 1
q:if N==0{goto b
}
switch l2{case 0:goto A
case 1:goto B
case 2:default:goto b
case 6:goto C
}
ak= *_i32(a,uint32(l0)+20)
if ak==0{goto b
}
b= *_i32(a,uint32(l0)+4)
bb= *_i32(a,uint32(b)+24)
if bb==0{goto D
}
E:cf= *_i64(a,uint32(l1)+32)
if cf<0{goto b
}
br=int32(*_u8(a,uint32(l1)+8))
if br==10{goto F
}
d=l1
G:bt=int32(*_u16(a,uint32(l1)+64))
if bt!=3{goto c
}
bu=int32(*_u8(a,uint32(d)+8))
if bu!=9{goto c
}
bv= *(*int32)(unsafe.Add(a,_consts[44]))
bw= *(*int32)(unsafe.Add(a,_consts[45]))
o=Fn13506(m,d,8783558,bv,bw)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if o!=0{goto H
}
bI= *_i32(a,uint32(l0)+64)
Fn5482(m,bI,l0,7,9388305,0,9121528,587)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
return 0
A:e= *_i32(a,uint32(l0)+20)
if e==0{goto b
}
r= *_i64(a,uint32(l1)+32)
ae=0
a4=int32(*_u8(a,uint32(e)+8))
if a4&4!=0{goto I
}
ag= *_i32(a,uint32(e)+16)
a7= *_i32(a,uint32(e)+12)
ah= *_i32(a,uint32(ag+(a7|base.I32_wrap_i64(r))<<2))
if ah== -1{z=ae
goto d
}
ai=ah
J:n=ai+ag
ce= *_i64(a,uint32(n)+16)
if ce!=r{goto h
}
a8= *_i32(a,uint32(n)+24)
if a8!=0{goto h
}
A=n
i:if A!=0{goto b
}
a9= *_i32(a,uint32(l0)+64)
Fn5482(m,a9,l0,0,9399926,9056163,9121528,514)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
return 0
C:c= *_i32(a,uint32(l1)+40)
if c==0{goto b
}
aV=int32(*_u8(a,uint32(c)+20))
if aV==36{goto K
}
u= *_i32(a,uint32(l0)+20)
if u!=0{goto L
}
ad=c
M:a2= *_i32(a,uint32(l0)+64)
Fn5482(m,a2,l0,0,9399926,ad+20,9121528,502)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
return 0
B:O= *_i32(a,uint32(l1)+56)
if O==0{goto b
}
Fn11415(m,O)
a=m.M
aU=m.ExcPending
if aU==0{return 1
}
a:return 0
K:aH=0
i=c+21
j:g=i+1
s=int32(*_i8(a,uint32(i)))
P=s&255
if P==32{i=g
goto j
}
if 4294967290<uint32(s-14){i=g
goto j
}
Q=1
switch P-43{case 0:R=Q
goto k
default:case 2:goto N
}
S=g-1
T=s
U=Q
O:V=T-48
if uint32(V)<=9{goto P
}
I=aH
Q:if U!=0{goto R
}
aK=I
S: *_i64(a,uint32(l1)+32)=aK
return 1
k:aW=int32(*_i8(a,uint32(g)))
S=g
T=aW
U=R
goto O
N:R=0
goto k
P:t=S+1
W=V
aI=aH
T:aJ=aI*10-base.I64_extend_i32_u(W)
aX=int32(*_i8(a,uint32(t)))
X=aX-48
if uint32(X)<10{t=t+1
W=X
aI=aJ
goto T
}
I=aJ
goto Q
R:aK=0-I
goto S
L:aL= *_i64(a,uint32(c)+8)
if aL==0{goto U
}
J=aL
V:v= *_i32(a,uint32(u)+16)
aY= *_i32(a,uint32(u)+12)
Y= *_i32(a,uint32(v+(aY|base.I32_wrap_i64(J))<<2))
if Y== -1{goto W
}
w=Y+v
Z= *_i32(a,uint32(w)+24)
if Z==c{y=w
goto l
}
j=w
k=Z
X:cc= *_i64(a,uint32(j)+16)
if cc!=J{goto e
}
if k==0{goto e
}
aa= *_i32(a,uint32(k)+16)
aZ= *_i32(a,uint32(c)+16)
if aa!=aZ{goto e
}
a0=Fn37983(m,k+20,c+20,aa)
a=m.M
if a0==0{y=j
goto l
}
e:ab= *_i32(a,uint32(j)+12)
if ab== -1{goto Y
}
x=ab+v
ac= *_i32(a,uint32(x)+24)
if ac!=c{j=x
k=ac
goto X
}
y=x
l:l=y
m:if l!=0{goto t
}
a1= *_i32(a,uint32(l1)+40)
ad=a1
goto M
U:ca=Fn13772(m,c)
a=m.M
cb= *_i64(a,uint32(c)+8)
J=cb
goto V
W:l=0
goto m
Y:l=0
goto m
d:A=z
goto i
I:cd=int64(*_u32(a,uint32(e)+20))
if uint64(r)<uint64(cd){goto Z
}
aa:A=0
goto i
Z:a5= *_i32(a,uint32(e)+16)
af=a5+base.I32_wrap_i64(r)<<4
a6=int32(*_u8(a,uint32(af)+8))
if a6!=0{z=af
goto d
}
goto aa
ab:z=ae
goto d
h:aj= *_i32(a,uint32(n)+12)
if aj!= -1{ai=aj
goto J
}
goto ab
D:bc= *_i32(a,uint32(ak)+24)
bd=Fn11470(m,bc,4)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(b)+24)=bd
bf= *_i32(a,uint32(l0)+20)
bg= *_i32(a,uint32(bf)+24)
bh=Fn11470(m,bg,4)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(b)+28)=bh
bj= *_i32(a,uint32(l0)+20)
bk= *_i32(a,uint32(bj)+24)
bl=Fn11470(m,bk,4)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(b)+32)=bl
bn= *_i32(a,uint32(l0)+20)
bo= *_i32(a,uint32(bn)+24)
bp=Fn11470(m,bo,4)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(b)+36)=bp
goto E
F:bs= *_i32(a,uint32(l1))
d=bs+8
goto G
c:bL=int32(*_u16(a,uint32(l1)+64))
if bL==0{goto n
}
ar=int32(*_u8(a,uint32(d)+8))
switch ar-1{case 0:goto n
case 1,2:goto ac
default:case 5:goto ad
}
Fn13646(m,d)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
ad:aO= *_i64(a,uint32(l1)+32)
F=base.I32_wrap_i64(aO)<<2
bS= *_i32(a,uint32(b)+24)
bT= *_i32(a,uint32(d))
*_i32(a,uint32(F+bS))=bT+20
bU= *_i32(a,uint32(b)+28)
bV= *_i32(a,uint32(d))
bW= *_i32(a,uint32(bV)+16)
*_i32(a,uint32(bU+F))=bW
bX= *_i32(a,uint32(b)+32)
*_i32(a,uint32(bX+F))=0
K=aO
o:bY=int32(*_u16(a,uint32(l1)+64))
av=base.I32_wrap_i64(K)<<2
bZ= *_i32(a,uint32(b)+36)
*_i32(a,uint32(av+bZ))=0
if bY!=3{goto b
}
b0= *_i32(a,uint32(b)+32)
aw=1
*_i32(a,uint32(b0+av))=aw
return aw
p: *_i32(a,uint32(d)+8)=aq
goto c
ae:bK= *(*int32)(unsafe.Add(a,_consts[43]))
*_i32(a,uint32(d))=bK
aq=6
goto p
H:by= *_i32(a,uint32(o))
if by==23285520{goto af
}
D=Fn11229(m,o,-1)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if D==0{goto ae
}
*_i32(a,uint32(d))=D
bH=int32(*_u8(a,uint32(D)+4))
if bH&64!=0{goto ag
}
ap=262
ah:aq=ap
goto p
af:bz= *_i32(a,uint32(o)+4)
al= *_i32(a,uint32(l1)+56)
if al==0{goto ai
}
B=al
aj:C= *_i32(a,uint32(bz)+24)
an=8
*_i32(a,uint32(B))=int32(uint32((C^base.I32_rotr(C,int32(16)))&-16711936)>>(uint(an)%32))^base.I32_rotr(C,an)
bB= *_i32(a,uint32(l1)+32)
p=bB<<2
bC= *_i32(a,uint32(b)+28)
*_i32(a,uint32(p+bC))=4
bD= *_i32(a,uint32(b)+32)
ao=1
*_i32(a,uint32(bD+p))=ao
bE= *_i32(a,uint32(b)+24)
*_i32(a,uint32(bE+p))=B
bF= *_i32(a,uint32(b)+36)
*_i32(a,uint32(bF+p))=26
return ao
ai:am=Fn11470(m,1,4)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(l1)+56)=am
B=am
goto aj
ag:ap=6
goto ah
ac:aN= *_i64(a,uint32(l1)+32)
E=base.I32_wrap_i64(aN)<<2
bO= *_i32(a,uint32(b)+28)
*_i32(a,uint32(E+bO))=1
bP= *_i32(a,uint32(b)+24)
if ar==3{goto ak
}
au=8869253
al: *_i32(a,uint32(bP+E))=au
bQ= *_i32(a,uint32(b)+32)
*_i32(a,uint32(bQ+E))=0
K=aN
goto o
n:aM= *_i64(a,uint32(l1)+32)
as=base.I32_wrap_i64(aM)<<2
bM= *_i32(a,uint32(b)+24)
at=0
*_i32(a,uint32(as+bM))=at
bN= *_i32(a,uint32(b)+28)
*_i32(a,uint32(bN+as))=at
K=aM
goto o
ak:au=8527470
goto al
r:ax=116
goto s
g:b8=int32(*_i8(a,uint32(h)))
aB=h
aC=b8
aD=aA
goto v
u:aA=0
goto g
w:H=aB+1
aF=aE
aQ=aP
am:aR=aQ*10-base.I64_extend_i32_u(aF)
b9=int32(*_i8(a,uint32(H)))
aG=b9-48
if uint32(aG)<10{H=H+1
aF=aG
aQ=aR
goto am
}
L=aR
goto x
y:aS=0-L
goto z
}
func Fn5849(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var J,ao,ap,K,g,aq,t,ar,k,as,at,u,b,au,L,N int32
var l,f,O,n,P,v,av,C,Q,R,S,T,U,w,aw,ax int32
var ay,az,aA,aB,aC,aD,o,aE,V,aF,x,y,D,z,E,c int32
var A,h,F,aG,W,X,B,aH,Y,Z,G,p,aI,aJ,aK,aL int32
var H,aa,e,i,ab,j,ac,q,aM,I,ad,ae,af,ag,ah,ai int32
var aj,d,ak,aN,aO,aP,r,aQ,aR,s,aS,al,am,an,aT,aU int32
if uint32(l1)<3{goto b
}
if l2==0{goto b
}
J= *(*int32)(unsafe.Add(a,_consts[46]))
if J==0{goto b
}
ao=int32(*_u8(a,uint32(l0)))
if ao!=46{goto b
}
ap=int32(*_u8(a,uint32(l0)+1))
if ap!=47{goto b
}
K=l1+J
g=Fn11462(m,(K+29)&-8)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(g)+16)=K+1
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
t= *(*int32)(unsafe.Add(a,_consts[46]))
if t==0{u=t
b=g
goto f
}
ar= *(*int32)(unsafe.Add(a,_consts[47]))
base.MemoryCopy(m,g+20,ar,t)
u=t
b=g
f:au=int32(*_u8(a,uint32(l0)))
L=47
N=base.B2i32(au==L)
l=l0+N
f=l0+l1
O=Fn37982(m,l,L,f-l)
a=m.M
if O==0{goto l
}
n=O
P=l0+N
v=l
m:if n!=v{goto g
}
av=int32(*_u8(a,uint32(n)))
if av!=47{goto g
}
C=1
Q=P+C
R=v+C
S=n+C
T=Fn37982(m,S,47,f-S)
a=m.M
if T!=0{n=T
P=Q
v=R
goto m
}
U=Q
w=R
n:switch f-U{case 0:d=u
goto c
case 1:goto o
case 2:goto p
default:}
d: *_i32(a,uint32(b))=0
Fn11415(m,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
o=Fn11462(m,(l1+28)&-8)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(o)+16)=l1
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
V=o+20
if l1!=0{goto q
}
r:aF=0
*_u8(a,uint32(l1+V))=uint8(aF)
return o
b:k=Fn11462(m,(l1+30)&-8)
a=m.M
as=m.ExcPending
if as==0{at=47
*_u8(a,uint32(k)+20)=uint8(at)
*_i32(a,uint32(k)+16)=l1+2
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
u=1
b=k
goto f
}
a:return 0
c:ak=b+20
aN=0
*_u8(a,uint32(ak+d))=uint8(aN)
aO=int32(*_u8(a,uint32(b)+4))
if aO&64!=0{goto h
}
aP= *_i32(a,uint32(b))
if aP!=1{goto h
}
r=Fn11467(m,b,1,d,24)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i64(a,uint32(r)+8)=0
*_i32(a,uint32(r)+16)=d
aR= *_i32(a,uint32(r)+4)
*_i32(a,uint32(r)+4)=aR& -513
return r
g:x=b+20
y=n
D=u
z=v
i:E=y
c=D
A=z
h=y-z
s:if uint32(h)<2{goto j
}
F=h
t:aG=int32(*_u8(a,uint32(F+(A-1))))
if aG!=46{goto j
}
W=F-1
if W!=0{F=W
goto t
}
X=0
if uint32(c)<2{G=X
p=c
goto k
}
B=c
u:aH=int32(*_u8(a,uint32(B+(b+19))))
if aH==47{goto v
}
Y=1
Z=B-Y
if uint32(Y)<uint32(Z){B=Z
goto u
}
G=X
p=1
k:aI=int32(*_u8(a,uint32(x)))
if aI!=47{goto w
}
e=G+p
e:if E==f{d=e
goto c
}
i=E+1
ab=Fn37982(m,i,47,f-i)
a=m.M
if ab==0{goto x
}
j=ab
ac=i
q=i
y:if j!=q{y=j
D=e
z=q
goto i
}
aM=int32(*_u8(a,uint32(j)))
if aM!=47{y=j
D=e
z=q
goto i
}
I=1
ad=ac+I
ae=q+I
af=j+I
ag=Fn37982(m,af,47,f-af)
a=m.M
if ag!=0{j=ag
ac=ad
q=ae
goto y
}
ah=ad
ai=ae
z:aj=l0-ah+l1
if aj!=0{E=f
c=e
A=ai
h=aj
goto s
}
d=e
goto c
l:U=l
w=l
goto n
p:az=int32(*_u8(a,uint32(w)))
if az!=46{goto d
}
aA=int32(*_u8(a,uint32(w)+1))
if aA!=46{goto d
}
*_i32(a,uint32(b))=0
Fn11415(m,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *(*int32)(unsafe.Add(a,_consts[48]))
return aC
o:aw=int32(*_u8(a,uint32(w)))
if aw!=46{goto d
}
*_i32(a,uint32(b))=0
Fn11415(m,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *(*int32)(unsafe.Add(a,_consts[48]))
return ay
q:base.MemoryCopy(m,V,l0,l1)
goto r
j:if h==1{goto A
}
B:if 2<=uint32(c){goto C
}
H=c
D:aa=h+1
if aa!=0{goto E
}
F:e=H+h
goto e
v:G= -1
p=B
goto k
w:aJ=0
*_u8(a,uint32(p+x))=uint8(aJ)
e=p
goto e
A:aK=int32(*_u8(a,uint32(A)))
if aK==46{e=c
goto e
}
goto B
C:aL=47
*_u8(a,uint32(c+x))=uint8(aL)
H=c+1
goto D
E:base.MemoryCopy(m,H+x,A,aa)
goto F
x:ah=i
ai=i
goto z
h:s=Fn11462(m,(d+28)&-8)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(s)+16)=d
*_i64(a,uint32(s)+8)=0
*_i64(a,uint32(s))=94489280513
al= *_i32(a,uint32(b)+16)
if uint32(d)<uint32(al){goto G
}
am=al
H:an=am+1
if an!=0{goto I
}
J:aT=int32(*_u8(a,uint32(b)+4))
if aT&64==0{goto K
}
L:return s
G:am=d
goto H
I:base.MemoryCopy(m,s+20,ak,an)
goto J
K:aU= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aU-1
goto L
}
func Fn6262(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,aH,d,aI,aJ,b,aK,aL,aM,aN,aO,aP,aQ,c,N,O int32
var aR,q,aS,aT,P,Q,aU,e,r,aV,R,aW,aX,S,T,U int32
var V,W,X,Y,aY,Z,k,aa,s,t,ab,aZ,ac,a0,ad,u int32
var ae,v,af,ag,w,x,ah,a1,ai,a2,aj,y,ak,z,a3,A int32
var al,am,B,C,an,a4,ao,a5,ap,D,aq,E,a6,ar,a7,as int32
var a8,a9,ba,bb,bc,bd,be,bf,F,f,l,bg,at,bh,au,bi int32
var bj,bk,G,av,bl,bm,bn,bo,aw,bp,bq,br,n,bs,ax,ay int32
var H,g,I,i,az,J,aA,aB,o,p,aC,aD,bt,bu,bv,K int32
var bw,bx,h,by,bz,aE,bA,L,bB,aF,bC int32
var aG,bD,bE int64
_,_=aL,bq
j=0
aH=m.G0
d=aH-16
m.G0=d
*_i32(a,uint32(d)+8)=j
aI=int32(*_u8(a,uint32(l0)+24))
if aI==8{goto o
}
p:aK= *(*int32)(unsafe.Add(a,_consts[49]))
aL=Fn11970(m,aK,8421528,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
q: *_i32(a,uint32(l1)+8)=2
b:m.G0=d+16
return
r:aQ=m.G0
c=aQ-32
m.G0=c
*_i32(a,uint32(c)+24)=0
aG=0
*_i64(a,uint32(c)+16)=aG
*_i64(a,uint32(c)+8)=aG
N= *_i32(a,uint32(l0)+28)
if uint32(N-3)<=4294967293{goto s
}
q=l0+48
aS=int32(*_u8(a,uint32(l0)+56))
if aS==6{goto t
}
P=1
Q=Fn11520(m,q,P)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if Q!=0{e=Q
goto f
}
S=q
T=P
U=4
u:V=9
W=U
X=S
Y=T
v:Fn11503(m,V,Y,0,W,X)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
F= -1
g:m.G0=c+32
if F== -1{goto w
}
f= *_i32(a,uint32(d)+4)
l= *_i32(a,uint32(d))
bg=int32(*_u8(a,uint32(b)+148))
if bg&2!=0{goto x
}
bl=Fn6489(m,b,l,f)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if 0<=bl{goto h
}
Fn11415(m,l)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
y:aN=Fn6590(m,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if 0<=aN{goto r
}
Fn6055(m,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto q
o:aJ= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(aJ-8))
if b!=0{goto y
}
goto p
a:return
c:Z= *_i32(a,uint32(e)+16)
if Z!=3{A=Z
goto i
}
k=e+20
aa=9196094
if k==aa{goto z
}
s=k
t=aa
ab=3
A:aZ=int32(*_u8(a,uint32(s)))
ac=int32(*_u8(a,uint32(aZ)+uint32(_consts[50])))
a0=int32(*_u8(a,uint32(t)))
ad=int32(*_u8(a,uint32(a0)+uint32(_consts[50])))
if ac==ad{goto B
}
v=ac-ad
j:if v==0{goto C
}
af= *_i32(a,uint32(e)+16)
if af!=3{A=af
goto i
}
ag=9250559
if k==ag{goto D
}
w=k
x=ag
ah=3
E:a1=int32(*_u8(a,uint32(w)))
ai=int32(*_u8(a,uint32(a1)+uint32(_consts[50])))
a2=int32(*_u8(a,uint32(x)))
aj=int32(*_u8(a,uint32(a2)+uint32(_consts[50])))
if ai==aj{goto F
}
z=ai-aj
k:if z==0{goto l
}
a3= *_i32(a,uint32(e)+16)
A=a3
i:if A==5{goto G
}
H: *_i32(a,uint32(c))=e+20
Fn10898(m,0,2,9566207,c)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
F= -1
goto g
s:O=1
Fn11502(m,O,2)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
V=O
W=j
X=j
Y=j
goto v
f:if N==1{goto c
}
r=l0- -64
aV=int32(*_u8(a,uint32(l0)+72))
if aV==4{goto I
}
R=2
aW=Fn11526(m,r,c+8,R)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW!=0{goto c
}
S=r
T=R
U=0
goto u
t:aT= *_i32(a,uint32(q))
e=aT
goto f
I:bD= *_i64(a,uint32(r))
*_i64(a,uint32(c)+8)=bD
goto c
d:be= *_i32(a,uint32(c)+16)
*_i32(a,uint32(d))=be
bf= *_i32(a,uint32(c)+20)
*_i32(a,uint32(d+4))=bf
F=0
goto g
l:Fn6483(m,c+16,1,9277982,7)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn6524(m,c+16,e)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto d
C:ar=2
a7= *_i32(a,uint32(l0)+28)
if a7==ar{goto J
}
as=1
K:Fn6483(m,c+16,as,9277982,7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn6524(m,c+16,e)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(l0)+28)
if ba!=2{goto d
}
bE= *_i64(a,uint32(c)+8)
Fn6521(m,c+16,bE)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto d
z:v=0
goto j
L:v=0
goto j
B:u=1
ae=ab-u
if ae!=0{s=s+u
t=t+u
ab=ae
goto A
}
goto L
D:z=0
goto k
M:z=0
goto k
F:y=1
ak=ah-y
if ak!=0{w=w+y
x=x+y
ah=ak
goto E
}
goto M
G:al=e+20
am=9194817
if al==am{goto N
}
B=al
C=am
an=5
O:a4=int32(*_u8(a,uint32(B)))
ao=int32(*_u8(a,uint32(a4)+uint32(_consts[50])))
a5=int32(*_u8(a,uint32(C)))
ap=int32(*_u8(a,uint32(a5)+uint32(_consts[50])))
if ao==ap{goto P
}
E=ao-ap
m:if E==0{goto l
}
goto H
N:E=0
goto m
Q:E=0
goto m
P:D=1
aq=an-D
if aq!=0{B=B+D
C=C+D
an=aq
goto O
}
goto Q
J:as=ar
goto K
w: *_i32(a,uint32(l1)+8)=2
goto b
h:Fn11415(m,l)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
aw=int32(*_u16(a,uint32(b)+148))
if aw==0{goto R
}
if aw&2!=0{goto n
}
n=Fn6501(m,b,d+12)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if n!=0{goto S
}
T: *_i32(a,uint32(l1)+8)=2
goto b
x:at= *_i32(a,uint32(b)+164)
if at!=0{goto U
}
V:Fn13748(m,b+164,f)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(b)+164)
bk= *_i32(a,uint32(b)+168)
G=bk
av=bj
W:if f!=0{goto X
}
Y: *_i32(a,uint32(b)+168)=f+G
goto h
U:bh= *_i32(a,uint32(b)+172)
au= *_i32(a,uint32(b)+168)
if uint32(f)<uint32(bh-au){G=au
av=at
goto W
}
goto V
X:base.MemoryCopy(m,G+av,l,f)
goto Y
R:bp= *_i32(a,uint32(d)+8)
bq=Fn6508(m,l0,l1,b,0,bp)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto b
n:bv= *_i32(a,uint32(d)+8)
K=Fn6595(m,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
*_i32(a,uint32(K)+8)=bv
*_i32(a,uint32(K))=4582
bx=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(K)+4)=uint8(bx)
h= *_i32(a,uint32(l0)+16)
by=int32(*_u8(a,uint32(l0)+24))
if by!=10{goto Z
}
L= *_i32(a,uint32(h)+8)
bB= *_i32(a,uint32(h)+12)
aF= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l1)+8)=aF
*_i32(a,uint32(l1)+4)=bB
*_i32(a,uint32(l1))=L
if aF&65280==0{goto b
}
bC= *_i32(a,uint32(L))
*_i32(a,uint32(L))=bC+1
goto b
S:ax=9314852
ay=int32(*_u8(a,uint32(n)))
if ay==0{goto aa
}
H=n+1
g=ax
I=6
i=ay
ab:az=int32(*_u8(a,uint32(g)))
if i!=az{o=g
p=i
goto e
}
if az==0{o=g
p=i
goto e
}
if I==0{o=g
p=i
goto e
}
J=1
aA=g+J
aB=int32(*_u8(a,uint32(H)))
if aB!=0{H=H+J
g=aA
I=I-J
i=aB
goto ab
}
o=aA
p=0
e:aC=o
aD=p
ac:bt=int32(*_u8(a,uint32(aC)))
Fn11415(m,n)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if aD-bt==0{goto n
}
goto T
aa:aC=ax
aD=0
goto ac
Z:bz= *_i32(a,uint32(l0)+20)
aE= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=aE
*_i32(a,uint32(l1)+4)=bz
*_i32(a,uint32(l1))=h
if aE&65280==0{goto b
}
bA= *_i32(a,uint32(h))
*_i32(a,uint32(h))=bA+1
goto b
}
func Fn6437(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,bl,b,af,bm,u,bn,bo,ag,ah,bp,ai,aj,ak,bq,g int32
var al,am,an,ao,k,l,n,o,br,bs,h,bt,ap,bu,aq,e int32
var ar,bv,as,c,at,bw,bx,d,au,av,i,aw,p,ax,v,w int32
var ay,by,az,bz,aA,x,aB,y,aC,aD,z,A,aE,bA,aF,bB int32
var aG,B,aH,C,bC,bD,D,aI,aJ,E,F,aK,bE,aL,bF,aM int32
var G,aN,H,aO,q,aP,I,J,aQ,bG,aR,bH,aS,K,aT,L int32
var aU,aV,N,O,aW,bI,aX,bJ,aY,P,aZ,Q,bK,R,r,a0 int32
var S,T,a1,bL,a2,bM,a3,U,a4,V,bN,a5,W,X,a6,bO int32
var a7,bP,a8,Y,a9,Z,bQ,bR,ba,bS,bb,aa,ab,bc,bT,bU int32
var bV,bW,bX,bY,bZ,b0,bd,b1,be,f,bf,s,bg,b2,b3,t int32
var bh,bi,b4,b5,b6,b7,bj,b8,b9,ac int32
var ca,cb,ad,ae,cc,cd,bk int64
j=0
bl=m.G0
b=bl-32
m.G0=b
*_i32(a,uint32(b)+8)=j
*_i64(a,uint32(b))=0
af= *_i32(a,uint32(l0)+28)
if af&-2!=2{goto t
}
u=l0+48
bn=int32(*_u8(a,uint32(l0)+56))
if bn==6{goto u
}
ag=1
ah=Fn11520(m,u,ag)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if ah!=0{ai=ah
goto g
}
k=u
l=ag
n=9
o=4
c:Fn11503(m,n,l,0,o,k)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
ac= -1
h:m.G0=b+32
return ac
d:bt= *_i32(a,uint32(g)+24)
if bt==0{goto v
}
aq=0
e=b+16
*_i64(a,uint32(e)+8)= -1
*_i64(a,uint32(e))=0
if h==aq{goto i
}
ar= *_i32(a,uint32(h)+20)
if ar==0{goto i
}
bv= *_i32(a,uint32(h)+16)
as=aq
c=bv
at=ar
w:bw=int32(*_u8(a,uint32(h)+8))
if bw&4!=0{goto x
}
bx= *_i32(a,uint32(c)+24)
d=bx
au=c+32
y:av=int32(*_u8(a,uint32(c)+8))
if av==0{goto b
}
if d==0{goto z
}
aO= *_i32(a,uint32(d)+16)
if aO!=2{R=aO
goto j
}
q=d+20
aP=9175169
if q==aP{goto A
}
I=q
J=aP
aQ=2
B:bG=int32(*_u8(a,uint32(I)))
aR=int32(*_u8(a,uint32(bG)+uint32(_consts[50])))
bH=int32(*_u8(a,uint32(J)))
aS=int32(*_u8(a,uint32(bH)+uint32(_consts[50])))
if aR==aS{goto C
}
L=aR-aS
k:if L==0{goto e
}
aU= *_i32(a,uint32(d)+16)
if aU!=2{R=aU
goto j
}
aV=9174012
if q==aV{goto D
}
N=q
O=aV
aW=2
E:bI=int32(*_u8(a,uint32(N)))
aX=int32(*_u8(a,uint32(bI)+uint32(_consts[50])))
bJ=int32(*_u8(a,uint32(O)))
aY=int32(*_u8(a,uint32(bJ)+uint32(_consts[50])))
if aX==aY{goto F
}
Q=aX-aY
l:if Q==0{goto e
}
bK= *_i32(a,uint32(d)+16)
R=bK
j:if R!=4{goto b
}
r=d+20
a0=9197455
if r==a0{goto G
}
S=r
T=a0
a1=4
H:bL=int32(*_u8(a,uint32(S)))
a2=int32(*_u8(a,uint32(bL)+uint32(_consts[50])))
bM=int32(*_u8(a,uint32(T)))
a3=int32(*_u8(a,uint32(bM)+uint32(_consts[50])))
if a2==a3{goto I
}
V=a2-a3
m:if V==0{goto e
}
bN= *_i32(a,uint32(d)+16)
if bN!=4{goto b
}
a5=9197450
if r==a5{goto J
}
W=r
X=a5
a6=4
K:bO=int32(*_u8(a,uint32(W)))
a7=int32(*_u8(a,uint32(bO)+uint32(_consts[50])))
bP=int32(*_u8(a,uint32(X)))
a8=int32(*_u8(a,uint32(bP)+uint32(_consts[50])))
if a7==a8{goto L
}
Z=a7-a8
n:if Z!=0{goto b
}
e:bQ=int32(*_u8(a,uint32(c)+8))
if bQ==4{goto M
}
cb=Fn13641(m,c,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
ad=cb
N:if 0<=ad{goto O
}
ba=0
Fn10898(m,ba,2,9436087,ba)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
b:bb=at-1
if bb!=0{as=d
c=au
at=bb
goto w
}
i:aa= *_i32(a,uint32(b)+20)
ab= *_i32(a,uint32(b)+16)
if ab!=0{goto P
}
bc=3
Q:ae= *_i64(a,uint32(b)+24)
bT= *_i32(a,uint32(g)+24)
Fn6483(m,b,base.B2i32(aa!=0)+bc+base.B2i32(0<=ae)+bT<<1,9174651,6)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn6526(m,b,ai,l1,l4)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if ab!=0{goto R
}
S:if aa==0{goto o
}
Fn6524(m,b,aa)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if ae<0{goto o
}
Fn6521(m,b,ae)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
o:Fn6484(m,b,9221794,6)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
cc=int64(*_u32(a,uint32(g)+24))
Fn6521(m,b,cc)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
bd= *_i32(a,uint32(g)+20)
if bd!=0{goto T
}
U:b8= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=b8
b9= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3))=b9
ac=0
goto h
V:bs= *_i32(a,uint32(am))
h=bs
goto d
t:Fn11502(m,2,3)
a=m.M
bm=m.ExcPending
if bm==0{k=j
l=j
n=1
o=j
goto c
}
a:return 0
g:aj=l0- -64
ak=9
bq=int32(*_u8(a,uint32(l0)+72))
if bq!=7{goto W
}
g= *_i32(a,uint32(aj))
al=0
if af==2{h=al
goto d
}
am=l0+80
an=7
ao=int32(*_u8(a,uint32(l0)+88))
if ao==an{goto V
}
if ao==1{h=al
goto d
}
k=am
l=3
n=ak
o=an
goto c
u:bo= *_i32(a,uint32(u))
ai=bo
goto g
W:k=aj
l=2
n=ak
o=6
goto c
v:ap=0
Fn10898(m,ap,2,9014891,ap)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
ac= -1
goto h
x:d=as
au=c+16
goto y
z:if av!=6{goto b
}
i= *_i32(a,uint32(c))
aw= *_i32(a,uint32(i)+16)
if aw!=3{D=aw
goto f
}
p=i+20
ax=9174082
if p==ax{goto X
}
v=p
w=ax
ay=3
Y:by=int32(*_u8(a,uint32(v)))
az=int32(*_u8(a,uint32(by)+uint32(_consts[50])))
bz=int32(*_u8(a,uint32(w)))
aA=int32(*_u8(a,uint32(bz)+uint32(_consts[50])))
if az==aA{goto Z
}
y=az-aA
p:if y!=0{goto aa
}
ab:bC= *_i32(a,uint32(c))
*_i32(a,uint32(e))=bC
goto b
f:if D!=7{goto b
}
aI=i+20
aJ=9256135
if aI==aJ{goto ac
}
E=aI
F=aJ
aK=7
ad:bE=int32(*_u8(a,uint32(E)))
aL=int32(*_u8(a,uint32(bE)+uint32(_consts[50])))
bF=int32(*_u8(a,uint32(F)))
aM=int32(*_u8(a,uint32(bF)+uint32(_consts[50])))
if aL==aM{goto ae
}
H=aL-aM
q:if H!=0{goto b
}
*_i64(a,uint32(e)+8)= -1
*_i32(a,uint32(e)+4)=i
goto b
af:bD= *_i32(a,uint32(i)+16)
D=bD
goto f
X:y=0
goto p
ag:y=0
goto p
Z:x=1
aB=ay-x
if aB!=0{v=v+x
w=w+x
ay=aB
goto Y
}
goto ag
aa:aC= *_i32(a,uint32(i)+16)
if aC!=3{D=aC
goto f
}
aD=9173864
if p==aD{goto ah
}
z=p
A=aD
aE=3
ai:bA=int32(*_u8(a,uint32(z)))
aF=int32(*_u8(a,uint32(bA)+uint32(_consts[50])))
bB=int32(*_u8(a,uint32(A)))
aG=int32(*_u8(a,uint32(bB)+uint32(_consts[50])))
if aF==aG{goto aj
}
C=aF-aG
r:if C!=0{goto af
}
goto ab
ah:C=0
goto r
ak:C=0
goto r
aj:B=1
aH=aE-B
if aH!=0{z=z+B
A=A+B
aE=aH
goto ai
}
goto ak
ac:H=0
goto q
al:H=0
goto q
ae:G=1
aN=aK-G
if aN!=0{E=E+G
F=F+G
aK=aN
goto ad
}
goto al
A:L=0
goto k
am:L=0
goto k
C:K=1
aT=aQ-K
if aT!=0{I=I+K
J=J+K
aQ=aT
goto B
}
goto am
D:Q=0
goto l
an:Q=0
goto l
F:P=1
aZ=aW-P
if aZ!=0{N=N+P
O=O+P
aW=aZ
goto E
}
goto an
G:V=0
goto m
ao:V=0
goto m
I:U=1
a4=a1-U
if a4!=0{S=S+U
T=T+U
a1=a4
goto H
}
goto ao
J:Z=0
goto n
ap:Z=0
goto n
L:Y=1
a9=a6-Y
if a9!=0{W=W+Y
X=X+Y
a6=a9
goto K
}
goto ap
M:ca= *_i64(a,uint32(c))
ad=ca
goto N
O: *_i64(a,uint32(e)+8)=ad
*_i32(a,uint32(e)+4)=d
goto b
P:bc=4
goto Q
R:Fn6524(m,b,ab)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto S
T:b1= *_i32(a,uint32(g)+16)
be=0
f=b1
bf=be
s=be
bg=bd
aq:b2=int32(*_u8(a,uint32(g)+8))
if b2&4!=0{goto ar
}
b3= *_i32(a,uint32(f)+24)
cd= *_i64(a,uint32(f)+16)
t=b3
bh=s
bk=cd
bi=f+32
as:b4=int32(*_u8(a,uint32(f)+8))
if b4!=0{goto at
}
au:bj=bg-1
if bj!=0{f=bi
bf=t
s=bh
bg=bj
goto aq
}
goto U
ar:t=bf
bh=s+1
bk=base.I64_extend_i32_u(s)
bi=f+16
goto as
at:if t!=0{goto av
}
Fn6521(m,b,bk)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
s:Fn6523(m,b,f,l1)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto au
av:Fn6524(m,b,t)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto s
goto s
}
func Fn8490(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,aw,bc,bd,be,bf,ax,bg,bh,ay,bi,bj,bk,bl,c int32
var E,u,bm,bn,F,G,bo,az,bp,H,I,bq,aA,J,i,j int32
var br,aB,bs,K,L,bt,aC,aD,bu,N,O,bv,aE,n,bw,P int32
var bx,by,aF,v,aG,w,x,o,bz,aH,bA,Q,R,bB,aI,bC int32
var S,T,bD,aJ,C,aK,p,U,y,bE,bF,aL,bG,bH,bI,D int32
var bJ,V,aM,bK,bL,bM,W,bN,X,bO,Y,bP,bQ,bR,Z,aN int32
var bS,bT,bU,aa,bV,ab,bW,ac,bX,bY,bZ,ad,aO,b0,b1,aP int32
var e,q,b2,aQ,b3,ae,af,b4,aR,b5,ag,ah,b6,aS,h,aT int32
var b7,b8,ai,aj,b9,aU,ak,al,ca,aV,r,cb,k,l,cc,aW int32
var cd,am,an,ce,aX,aY,cf,ao,ap,cg,aZ,s,ch,aq,ci,cj int32
var a0,z,a1,ar,a2,as,ck,at,cl,cm,a3,cn,a4,a5,a6,co int32
var cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,au,av,cz,f,g,cA int32
var cB,cC,A,cD,cE,B,cF,a7,a8,a9,ba,cG,cH,cI,t,cJ int32
var bb int32
var cK int64
_,_,_,_,_,_=bg,bw,bP,bX,ch,cl
d=m.G0
b=d+ -64
m.G0=b
aw= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=0
bc= *_i32(a,uint32(l0)+28)
if bc!=0{goto s
}
be=Fn9457(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(b)+24)=be
ax=2
bg=Fn13743(m,d+-48,ax,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
ay= *_i32(a,uint32(b)+16)
bi= *_i32(a,uint32(ay)+16)
bj=14968
*_u16(a,uint32(ay+bi)+20)=uint16(bj)
bk= *_i32(a,uint32(b)+16)
*_i32(a,uint32(bk)+16)=2
cK=int64(*_u32(a,uint32(aw+-64)))
*_i64(a,uint32(b)+32)=cK
*_i32(a,uint32(b)+40)=4
Fn9452(m,d+-48,d+-32,d+-40)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
c=aw-88
E=d+ -36
u= *_i32(a,uint32(c)+20)
bm=int32(*_u8(a,uint32(c)+8))
if bm&4!=0{goto t
}
if u!=0{goto u
}
*_i32(a,uint32(E))=0
k:i= *_i32(a,uint32(c)+20)
j= *_i32(a,uint32(d+-36))
br= *_i32(a,uint32(c)+8)
aB=br&4
if aB==0{goto v
}
aD=3
if uint32(i)<=uint32(j){v=aD
goto e
}
bu= *_i32(a,uint32(c)+16)
N=j
O=bu+j<<4+8
w:bv=int32(*_u8(a,uint32(O)))
if bv!=0{n=N
goto h
}
aE=N+1
if i!=aE{N=aE
O=O+16
goto w
}
v=aD
e:aG=v
x:if aG!=3{goto l
}
y:ar= *_i32(a,uint32(b)+16)
if ar!=0{goto z
}
at=ax
A:cl=Fn13743(m,d+-48,at,0)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
a3= *_i32(a,uint32(b)+16)
cn= *_i32(a,uint32(a3)+16)
a4=a3
a5=cn
a6=at
B:co=14957
*_u16(a,uint32(a4+a5)+20)=uint16(co)
cp= *_i32(a,uint32(b)+16)
*_i32(a,uint32(cp)+16)=a6
cq= *_i32(a,uint32(l0)+16)
cr=Fn13540(m,cq)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct=Fn13279(m,cr)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=ct
Fn9452(m,d+-48,d+-16,d+-40)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
Fn13803(m,d+-16)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx= *_i32(a,uint32(b)+24)
Fn9459(m,cx)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
au= *_i32(a,uint32(b)+16)
if au!=0{goto C
}
cI= *(*int32)(unsafe.Add(a,_consts[43]))
t=cI
f: *_i32(a,uint32(l1))=t
cJ= *_i32(a,uint32(t)+4)
if cJ&64!=0{goto D
}
bb=262
E: *_i32(a,uint32(l1)+8)=bb
m:m.G0=b- -64
return
s:Fn11501(m)
a=m.M
bd=m.ExcPending
if bd==0{goto m
}
a:return
i: *_i32(a,uint32(E))=J
goto k
n:J=u
goto i
u:bp= *_i32(a,uint32(c)+16)
H=0
I=bp+8
F:bq=int32(*_u8(a,uint32(I)))
if bq!=0{J=H
goto i
}
aA=H+1
if u!=aA{H=aA
I=I+32
goto F
}
goto n
G:bn= *_i32(a,uint32(c)+16)
F=0
G=bn+8
H:bo=int32(*_u8(a,uint32(G)))
if bo!=0{J=F
goto i
}
az=F+1
if u!=az{F=az
G=G+16
goto H
}
goto n
t:if u!=0{goto G
}
*_i32(a,uint32(E))=0
goto k
h:bw=base.B2i32(uint32(i)<=uint32(n))
if uint32(i)<=uint32(n){goto I
}
P=2
J:if aB!=0{v=P
goto e
}
if uint32(i)<=uint32(n){v=P
goto e
}
bx= *_i32(a,uint32(c)+16)
by= *_i32(a,uint32(bx+n<<5)+24)
if by!=0{goto K
}
aF=2
L:v=aF
goto e
v:if uint32(i)<=uint32(j){n=j
goto h
}
bs= *_i32(a,uint32(c)+16)
K=j
L=bs+j<<5+8
M:bt=int32(*_u8(a,uint32(L)))
if bt!=0{n=K
goto h
}
aC=K+1
if i!=aC{K=aC
L=L+32
goto M
}
aG=3
goto x
I:P=3
goto J
K:aF=1
goto L
l:w=0
x= *_i32(a,uint32(c)+20)
o= *_i32(a,uint32(d+-36))
bz= *_i32(a,uint32(c)+8)
aH=bz&4
if aH!=0{goto N
}
if uint32(x)<=uint32(o){p=w
goto b
}
bC= *_i32(a,uint32(c)+16)
S=o
T=bC+o<<5+8
O:bD=int32(*_u8(a,uint32(T)))
if bD!=0{C=S
goto o
}
aJ=S+1
if x!=aJ{S=aJ
T=T+32
goto O
}
p=w
b:U=p
P:if U==0{goto Q
}
D= *_i32(a,uint32(U))
bJ= *_i32(a,uint32(D))
*_i32(a,uint32(b)+56)=776
*_i32(a,uint32(b)+48)=bJ
V= *_i32(a,uint32(D)+8)
aM= *_i32(a,uint32(D)+16)
*_i32(a,uint32(b)+8)=aM
bK= *_i32(a,uint32(D)+12)
*_i32(a,uint32(b)+4)=bK
*_i32(a,uint32(b))=V
if aM&65280!=0{goto R
}
S:Fn9452(m,d+-48,d+-16,d+-40)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
W= *_i32(a,uint32(b)+16)
if W==0{goto T
}
bN= *_i32(a,uint32(W)+16)
X=bN+1
bO= *_i32(a,uint32(b)+20)
if uint32(X)<uint32(bO){Z=X
aN=W
goto U
}
Y=X
V:bP=Fn13743(m,d+-48,Y,0)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(b)+16)
Z=Y
aN=bR
U:bS=44
*_u8(a,uint32(Z+aN+19))=uint8(bS)
bT= *_i32(a,uint32(b)+16)
*_i32(a,uint32(bT)+16)=Z
Fn9452(m,d+-48,b,d+-40)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
aa= *_i32(a,uint32(b)+16)
if aa==0{goto W
}
bV= *_i32(a,uint32(aa)+16)
ab=bV+1
bW= *_i32(a,uint32(b)+20)
if uint32(ab)<uint32(bW){ad=ab
aO=aa
goto X
}
ac=ab
Y:bX=Fn13743(m,d+-48,ac,0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *_i32(a,uint32(b)+16)
ad=ac
aO=bZ
X:b0=59
*_u8(a,uint32(ad+aO+19))=uint8(b0)
b1= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b1)+16)=ad
aP=d+ -36
e= *_i32(a,uint32(c)+20)
q= *_i32(a,uint32(aP))
b2= *_i32(a,uint32(c)+8)
aQ=b2&4
if aQ!=0{goto Z
}
if uint32(e)<=uint32(q){goto c
}
b5= *_i32(a,uint32(c)+16)
ag=q
ah=b5+q<<5+8
aa:b6=int32(*_u8(a,uint32(ah)))
if b6!=0{h=ag
goto p
}
aS=ag+1
if e!=aS{ag=aS
ah=ah+32
goto aa
}
c:Fn13803(m,b)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
k= *_i32(a,uint32(c)+20)
l= *_i32(a,uint32(d+-36))
cc= *_i32(a,uint32(c)+8)
aW=cc&4
if aW==0{goto ab
}
aY=3
if uint32(k)<=uint32(l){z=aY
goto g
}
cf= *_i32(a,uint32(c)+16)
ao=l
ap=cf+l<<4+8
ac:cg=int32(*_u8(a,uint32(ap)))
if cg!=0{s=ao
goto j
}
aZ=ao+1
if k!=aZ{ao=aZ
ap=ap+16
goto ac
}
z=aY
g:a1=z
ad:if a1!=3{goto l
}
goto y
o:if uint32(x)<=uint32(C){p=w
goto b
}
aK= *_i32(a,uint32(c)+16)
if aH!=0{goto ae
}
p=aK+C<<5
goto b
N:if uint32(x)<=uint32(o){p=w
goto b
}
bA= *_i32(a,uint32(c)+16)
Q=o
R=bA+o<<4+8
af:bB=int32(*_u8(a,uint32(R)))
if bB!=0{C=Q
goto o
}
aI=Q+1
if x!=aI{Q=aI
R=R+16
goto af
}
p=w
goto b
ae:U=aK+C<<4
goto P
Q:y= *_i32(a,uint32(b)+16)
if y!=0{goto ag
}
ah: *_i32(a,uint32(b)+20)=0
bH= *_i32(a,uint32(b)+24)
Fn9459(m,bH)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto m
ag:bE=int32(*_u8(a,uint32(y)+4))
if bE&64!=0{goto q
}
bF= *_i32(a,uint32(y))
aL=bF-1
*_i32(a,uint32(y))=aL
if aL!=0{goto q
}
Fn11415(m,y)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
q: *_i32(a,uint32(b)+16)=0
goto ah
R:bL= *_i32(a,uint32(V))
*_i32(a,uint32(V))=bL+1
goto S
T:Y=1
goto V
W:ac=1
goto Y
p:if uint32(e)<=uint32(h){goto c
}
aT=e-1
if aQ!=0{goto ai
}
if h==aT{r=e
goto d
}
b8= *_i32(a,uint32(c)+16)
ak=b8+h<<5+40
al=h+1
aj:ca=int32(*_u8(a,uint32(ak)))
if ca==0{goto ak
}
r=al
d: *_i32(a,uint32(aP))=r
goto c
Z:if uint32(e)<=uint32(q){goto c
}
b3= *_i32(a,uint32(c)+16)
ae=q
af=b3+q<<4+8
al:b4=int32(*_u8(a,uint32(af)))
if b4!=0{h=ae
goto p
}
aR=ae+1
if e!=aR{ae=aR
af=af+16
goto al
}
goto c
am:ai=b7+h<<4+24
aj=h+1
an:b9=int32(*_u8(a,uint32(ai)))
if b9==0{goto ao
}
r=aj
goto d
ai:if h==aT{r=e
goto d
}
b7= *_i32(a,uint32(c)+16)
goto am
ao:aU=aj+1
if aU!=e{ai=ai+16
aj=aU
goto an
}
r=e
goto d
ak:aV=al+1
if aV!=e{ak=ak+32
al=aV
goto aj
}
r=e
goto d
j:ch=base.B2i32(uint32(k)<=uint32(s))
if uint32(k)<=uint32(s){goto ap
}
aq=2
aq:if aW!=0{z=aq
goto g
}
if uint32(k)<=uint32(s){z=aq
goto g
}
ci= *_i32(a,uint32(c)+16)
cj= *_i32(a,uint32(ci+s<<5)+24)
if cj!=0{goto ar
}
a0=2
as:z=a0
goto g
ab:if uint32(k)<=uint32(l){s=l
goto j
}
cd= *_i32(a,uint32(c)+16)
am=l
an=cd+l<<5+8
at:ce=int32(*_u8(a,uint32(an)))
if ce!=0{s=am
goto j
}
aX=am+1
if k!=aX{am=aX
an=an+32
goto at
}
a1=3
goto ad
ap:aq=3
goto aq
ar:a0=1
goto as
z:a2= *_i32(a,uint32(ar)+16)
as=a2+2
ck= *_i32(a,uint32(b)+20)
if uint32(as)<uint32(ck){a4=ar
a5=a2
a6=as
goto B
}
at=as
goto A
C:av=0
cz= *_i32(a,uint32(au)+16)
*_u8(a,uint32(au+cz)+20)=uint8(av)
f= *_i32(a,uint32(b)+16)
if f==av{t=av
goto f
}
g= *_i32(a,uint32(f)+16)
cA= *_i32(a,uint32(b)+20)
if uint32(cA)<=uint32(g){goto au
}
cB=int32(*_u8(a,uint32(f)+4))
if cB&64!=0{goto r
}
cC= *_i32(a,uint32(f))
if cC!=1{goto r
}
A=Fn11467(m,f,1,g,24)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
*_i64(a,uint32(A)+8)=0
*_i32(a,uint32(A)+16)=g
cE= *_i32(a,uint32(A)+4)
*_i32(a,uint32(A)+4)=cE& -513
*_i32(a,uint32(b)+20)=g
t=A
goto f
au:t=f
goto f
r:B=Fn11462(m,(g+28)&-8)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*_i32(a,uint32(B)+16)=g
*_i64(a,uint32(B))=94489280513
*_i64(a,uint32(B)+8)=0
a7= *_i32(a,uint32(f)+16)
if uint32(g)<uint32(a7){goto av
}
a8=a7
aw:a9=a8+1
if a9!=0{goto ax
}
ay:cG=int32(*_u8(a,uint32(f)+4))
if cG&64==0{goto az
}
aA: *_i32(a,uint32(b)+20)=g
t=B
goto f
av:a8=g
goto aw
ax:ba=20
base.MemoryCopy(m,B+ba,f+ba,a9)
goto ay
az:cH= *_i32(a,uint32(f))
*_i32(a,uint32(f))=cH-1
goto aA
D:bb=6
goto E
}
func Fn8586(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aq,ar,B,as,at,au,d,av,C,aw,D,ax,g,E,F,G int32
var ay,H,I,J,K,az,h,L,aA,N,O,aB,P,Q,R,aC int32
var aD,aE,S,T,c,e,aF,aG,U,i,aH,V,aI,aJ,W,X int32
var aK,Y,b,aL,f,Z,j,k,aM,aN,p,aO,aa,q,r,s int32
var ab,ac,ad,t,ae,u,aP,aQ,aR,aS,af,ag,aT,ah,l,aU int32
var ai,aV,aW,n,o,aX,aY,v,aZ,aj,w,x,y,ak,al,am int32
var z,an,A,a0,a1,ao,ap int32
var a2,a3,a4,a5,a6,a7,a8,a9 int64
var ba,bb,bc,bd float64
aq=int32(*_u8(a,uint32(l2)+8))
if aq!=7{goto o
}
B=int32(*_u8(a,uint32(l3)+8))
if B==3{goto p
}
if B==2{goto i
}
as=Fn11524(m,l3,3)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
switch as{case 0:goto i
default:case 2:goto q
}
p:d= *_i32(a,uint32(l2))
av=int32(*_u8(a,uint32(l1)+8))
if av==4{goto r
}
K= *_i32(a,uint32(d)+20)
if K==0{goto a
}
az= *_i32(a,uint32(d)+16)
h=az
L=K
s:aA=int32(*_u8(a,uint32(d)+8))
N=int32(*_u8(a,uint32(h)+8))
switch N{case 0:goto j
default:P=N
Q=h
case 10:goto t
}
u:R=P&255
aC=int32(*_u8(a,uint32(l1)+8))
if R!=aC{goto j
}
if uint32(R)<4{goto k
}
aD=Fn13691(m,l1,Q)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if aD!=0{goto k
}
j:if aA&4!=0{goto v
}
S=32
w:T=L-1
if T!=0{h=h+S
L=T
goto s
}
a: *_i32(a,uint32(l0)+8)=2
return
o:Fn11508(m,2,6,l2)
a=m.M
ar=m.ExcPending
if ar==0{return
}
b:return
f: *_i32(a,uint32(l0)+8)=3
return
i:c= *_i32(a,uint32(l2))
e= *_i32(a,uint32(c)+20)
aF=int32(*_u8(a,uint32(l1)+8))
switch aF-4{case 0:goto x
default:case 2:goto y
}
if e==0{goto a
}
aK= *_i32(a,uint32(c)+16)
Y=e
b=aK
z:aL=int32(*_u8(a,uint32(c)+8))
f=int32(*_u8(a,uint32(b)+8))
if f==0{goto c
}
Z=int32(*_u8(a,uint32(l1)+8))
if Z!=4{goto A
}
if f==4{goto B
}
if f==5{goto C
}
g:aR=Fn13685(m,l1,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
if aR==0{goto d
}
c:if aL&4!=0{goto D
}
af=32
E:ag=Y-1
if ag!=0{Y=ag
b=b+af
goto z
}
goto a
q:Fn11508(m,3,2,l3)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
return
r:C= *_i32(a,uint32(d)+20)
if C==0{goto a
}
aw=int32(*_u8(a,uint32(d)+8))
if aw&4!=0{goto F
}
D=32
G:ax= *_i32(a,uint32(d)+16)
g=ax
E=C
H:F=int32(*_u8(a,uint32(g+8)))
switch F{case 0:goto l
default:H=g
I=F
case 10:goto I
}
J:if I&255!=4{goto l
}
a2= *_i64(a,uint32(H))
a3= *_i64(a,uint32(l1))
if a2==a3{goto K
}
l:J=E-1
if J!=0{g=g+D
E=J
goto H
}
goto a
F:D=16
goto G
K: *_i32(a,uint32(l0)+8)=3
return
I:G= *_i32(a,uint32(g))
ay=int32(*_u8(a,uint32(G)+16))
H=G+8
I=ay
goto J
L: *_i32(a,uint32(l0)+8)=3
return
k:goto L
t:O= *_i32(a,uint32(h))
aB=int32(*_u8(a,uint32(O)+16))
P=aB
Q=O+8
goto u
v:S=16
goto w
y:if e==0{goto a
}
aT= *_i32(a,uint32(c)+16)
ah=e
l=aT
M:aU=int32(*_u8(a,uint32(c)+8))
ai=int32(*_u8(a,uint32(l)+8))
if ai!=6{goto N
}
n= *_i32(a,uint32(l1))
o= *_i32(a,uint32(l))
if n==o{goto f
}
aX=int32(*_i8(a,uint32(n)+20))
if aX<=57{goto O
}
P:v= *_i32(a,uint32(n)+16)
aZ= *_i32(a,uint32(o)+16)
if v!=aZ{goto e
}
aj=20
w=0
if v==w{A=w
goto m
}
x=n+aj
y=o+aj
ak=v
Q:al=int32(*_u8(a,uint32(x)))
am=int32(*_u8(a,uint32(y)))
if al==am{goto R
}
A=al-am
m:if A!=0{goto e
}
goto f
x:if e==0{goto a
}
aG= *_i32(a,uint32(c)+16)
U=e
i=aG
S:aH=int32(*_u8(a,uint32(c)+8))
V=int32(*_u8(a,uint32(i)+8))
if V!=4{goto T
}
a4= *_i64(a,uint32(l1))
a5= *_i64(a,uint32(i))
if a4!=a5{goto h
}
U: *_i32(a,uint32(l0)+8)=3
return
h:if aH&4!=0{goto V
}
W=32
W:X=U-1
if X!=0{U=X
i=i+W
goto S
}
goto a
T:if V==0{goto h
}
aI=Fn13685(m,l1,i)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
if aI==0{goto U
}
goto h
V:W=16
goto W
X: *_i32(a,uint32(l0)+8)=3
return
d:goto X
Y:bc= *_f64(a,uint32(l1))
bd= *_f64(a,uint32(b))
if base.F64_ne(bc,bd)!=0{goto c
}
goto d
B:a8= *_i64(a,uint32(l1))
a9= *_i64(a,uint32(b))
if a8!=a9{goto c
}
goto d
C:bb= *_f64(a,uint32(b))
a7= *_i64(a,uint32(l1))
if base.F64_eq(bb,base.F64_convert_i64_s(a7))!=0{goto d
}
goto c
Z:if f!=6{goto g
}
j= *_i32(a,uint32(l1))
k= *_i32(a,uint32(b))
if j==k{goto d
}
aM=int32(*_i8(a,uint32(j)+20))
if aM<=57{goto aa
}
ab:p= *_i32(a,uint32(j)+16)
aO= *_i32(a,uint32(k)+16)
if p!=aO{goto c
}
aa=20
q=0
if p==q{u=q
goto n
}
r=j+aa
s=k+aa
ab=p
ac:ac=int32(*_u8(a,uint32(r)))
ad=int32(*_u8(a,uint32(s)))
if ac==ad{goto ad
}
u=ac-ad
n:if u!=0{goto c
}
goto d
ae:if f==5{goto Y
}
if f!=4{goto g
}
ba= *_f64(a,uint32(l1))
a6= *_i64(a,uint32(b))
if base.F64_ne(ba,base.F64_convert_i64_s(a6))!=0{goto c
}
goto d
A:switch Z-5{case 0:goto ae
case 1:goto Z
default:goto g
}
af:aP=Fn13716(m,j,k)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
if aP==0{goto c
}
goto d
aa:aN=int32(*_i8(a,uint32(k)+20))
if aN<58{goto af
}
goto ab
ad:t=1
ae=ab-t
if ae!=0{r=r+t
s=s+t
ab=ae
goto ac
}
u=q
goto n
D:af=16
goto E
e:if aU&4!=0{goto ag
}
ao=32
ah:ap=ah-1
if ap!=0{ah=ap
l=l+ao
goto M
}
goto a
N:if ai==0{goto e
}
aV=Fn13685(m,l1,l)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
if aV==0{goto f
}
goto e
ai:a0=Fn13716(m,n,o)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
if a0!=0{goto f
}
goto e
O:aY=int32(*_i8(a,uint32(o)+20))
if aY<58{goto ai
}
goto P
R:z=1
an=ak-z
if an!=0{x=x+z
y=y+z
ak=an
goto Q
}
A=w
goto m
ag:ao=16
goto ah
}
func Fn8595(m*base.Module,l0 int32,l1 int32){a:=m.M
var as,at,au,av,y,K,o,aw,ax,ay,z,az,bF,aA,A,p int64
var q,L,aB,aC,aD,aE,B,aF,bG,aG int64
var b,c,aH,aI,N,aJ,bH,C,d,aK,bI,aL,bJ,bK,bL,aM int32
var O,bM,P,Q,aN,D,bN,bO,aO,R,bP,bQ,bR,aP,S,T int32
var bS,bT,bU,aQ,E,bV,aR,aS,U,bW,bX,aT,bY,bZ,aU,F int32
var e,aV,r,V,aW,aX,b0,b1,W,aY,aZ,a0,X,a1,s,f int32
var b2,Y,a2,a3,t,b3,Z,a4,a5,aa,a6,ab,ac,b4,ad,g int32
var a7,a8,G,b5,b6,H,a9,ae,b7,b8,b9,af,ba,h,ag,bb int32
var bc,ca,cb,cc,bd,i,cd,be,ce,cf,bf,cg,bg,j,bh,u int32
var ah,bi,bj,ch,ci,ai,bk,bl,bm,aj,bn,v,k,cj,ak,bo int32
var bp,w,ck,al,bq,br,am,bs,an,cl,ao,ap,x,cm,cn,co int32
var bt,I,cp,J,bu,bv,aq,cq,cr,bw,cs,ct,bx,cu,by,l int32
var ar,bz,bA,cv,cw,cx,bB,n,cy,bC,cz,cA,bD,cB,bE int32
as=0
b= *_i32(a,uint32(l1))
c= *_i32(a,uint32(b)+24)
if c==0{goto a
}
aH= *_i32(a,uint32(l0)+4)
aI= *_i32(a,uint32(l0))
N= *_i32(a,uint32(b)+8)
if N&4!=0{goto r
}
if N&16!=0{goto e
}
aJ= *_i32(a,uint32(b)+20)
if aJ==0{goto e
}
bH= *_i32(a,uint32(b)+16)
C=bH+24
at=base.I64_extend_i32_u(aJ)+1
s:d= *_i32(a,uint32(C))
if d!=0{goto t
}
u:au=1
av=at-au
if au<av{C=C+32
at=av
goto s
}
e:Fn13269(m,b)
a=m.M
bK=m.ExcPending
if bK!=0{goto b
}
bL=int32(*_u8(a,uint32(b)+10))
aM=bL
v:y=base.I64_extend_i32_u(c)
if aM&255==0{goto w
}
F=0
e= *_i32(a,uint32(b)+20)
aV= *(*int32)(unsafe.Add(a,_consts[51]))
if aV==F{ab=e
goto f
}
r= *(*int32)(unsafe.Add(a,_consts[52]))
V=12
aW=aV*V
aX=aW-V
b0=base.I32_div_u_s(aX,V)
if b0&1!=0{goto x
}
b1= *_i32(a,uint32(r))
if b==b1{goto y
}
a0=e
z:X=a0
a1=r+12
A:if uint32(aX)<12{ab=X
goto f
}
s=X
f=a1
B:b2= *_i32(a,uint32(f))
if b==b2{goto C
}
t=s
D:b3= *_i32(a,uint32(f+12))
if b==b3{goto E
}
aa=t
F:a6=f+24
if a6!=r+aW{s=aa
f=a6
goto B
}
ab=aa
f:ac= *_i32(a,uint32(b)+20)
b4= *_i32(a,uint32(b)+24)
if ac==b4{goto g
}
if ac==0{goto g
}
ad=8
g=1
A=0
a7=ac
p=as
q=base.I64_extend_i32_u(ab)
G:a8= *_i32(a,uint32(b)+16)
G=a8+ad
b5=int32(*_u8(a,uint32(G)))
if b5!=0{goto H
}
ao=a7
aB=p
aC=q
I:aD=A+1
if uint64(aD)<uint64(base.I64_extend_i32_u(ao)){ad=ad+16
g=g+1
A=aD
a7=ao
p=aB
q=aC
goto G
}
g: *_i64(a,uint32(b)+40)=y
*_i32(a,uint32(b)+32)=0
*_i32(a,uint32(b)+20)=c
aE=y-1
if aE==0{goto a
}
ap=c<<4-8
x=c-1
B=aE
J:cm= *_i32(a,uint32(aI)+8)
aF=m.T0[cm].(func(*base.Module,int32,int64,int64)int64)(m,aH,0,B)
a=m.M
cn=m.ExcPending
if cn!=0{goto b
}
co= *(*int32)(unsafe.Add(a,_consts[53]))
if co!=0{goto a
}
if B==aF{goto c
}
bt= *_i32(a,uint32(b)+16)
I=bt+ap
cp= *_i32(a,uint32(I))
J=base.I32_wrap_i64(aF)
bu=4
bv=J<<(uint(bu)%32)
aq=bt+bv
cq= *_i32(a,uint32(aq))
cr= *_i32(a,uint32(aq)+8)
*_i32(a,uint32(I))=cr
bw=I-8
bG= *_i64(a,uint32(bw))
cs= *_i32(a,uint32(aq)+4)
*_i32(a,uint32(I-bu))=cs
*_i32(a,uint32(bw))=cq
ct= *_i32(a,uint32(b)+16)
bx=ct+bv
*_i32(a,uint32(bx)+8)=cp
*_i64(a,uint32(bx))=bG
cu=int32(*_u8(a,uint32(b)+10))
if cu==0{goto c
}
by= *(*int32)(unsafe.Add(a,_consts[51]))
if by==0{goto c
}
l= *(*int32)(unsafe.Add(a,_consts[52]))
ar=12
bz=by*ar
bA=bz-ar
cv=base.I32_div_u_s(bA,ar)
if cv&1==0{goto K
}
bB=l
L:if uint32(bA)<12{goto c
}
n=bB
M:cy= *_i32(a,uint32(n))
if cy!=b{goto h
}
bC=n+4
cz= *_i32(a,uint32(bC))
if cz!=J{goto h
}
*_i32(a,uint32(bC))=x
h:cA= *_i32(a,uint32(n+12))
if cA!=b{goto i
}
bD=n+16
cB= *_i32(a,uint32(bD))
if cB!=J{goto i
}
*_i32(a,uint32(bD))=x
i:bE=n+24
if bE!=l+bz{n=bE
goto M
}
c:aG=B-1
if aG!=0{ap=ap-16
x=x-1
B=aG
goto J
}
a:return
r:aM=int32(uint32(N)>>16)
goto v
t:aK= *_i32(a,uint32(d)+4)
if aK&64!=0{goto d
}
bI= *_i32(a,uint32(d))
aL=bI-1
*_i32(a,uint32(d))=aL
if aL!=0{goto d
}
if aK&128!=0{goto N
}
Fn11415(m,d)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
d: *_i32(a,uint32(C))=0
goto u
N:Fn38023(m,d)
a=m.M
goto d
b:return
w:O= *_i32(a,uint32(b)+20)
bM= *_i32(a,uint32(b)+24)
if O==bM{goto j
}
if O==0{goto j
}
P=8
Q=O
K=0
o=as
O:aN= *_i32(a,uint32(b)+16)
D=aN+P
bN=int32(*_u8(a,uint32(D)))
if bN!=0{goto P
}
S=Q
aw=o
Q:ax=K+1
if uint64(ax)<uint64(base.I64_extend_i32_u(S)){P=P+16
Q=S
K=ax
o=aw
goto O
}
j: *_i64(a,uint32(b)+40)=y
*_i32(a,uint32(b)+32)=0
*_i32(a,uint32(b)+20)=c
ay=y-1
if ay==0{goto a
}
T=c<<4-8
z=ay
R:bS= *_i32(a,uint32(aI)+8)
az=m.T0[bS].(func(*base.Module,int32,int64,int64)int64)(m,aH,0,z)
a=m.M
bT=m.ExcPending
if bT!=0{goto b
}
bU= *(*int32)(unsafe.Add(a,_consts[53]))
if bU!=0{goto a
}
if z!=az{goto S
}
T:aA=z-1
if aA!=0{T=T-16
z=aA
goto R
}
goto a
P:if K!=o{goto U
}
aP=Q
V:S=aP
aw=o+1
goto Q
U:bO= *_i32(a,uint32(D-8))
aO=4
R=aN+base.I32_wrap_i64(o)<<(uint(aO)%32)
bP= *_i32(a,uint32(D))
*_i32(a,uint32(R)+8)=bP
bQ= *_i32(a,uint32(D-aO))
*_i32(a,uint32(R)+4)=bQ
*_i32(a,uint32(R))=bO
bR= *_i32(a,uint32(b)+20)
aP=bR
goto V
S:aQ= *_i32(a,uint32(b)+16)
E=aQ+T
bV= *_i32(a,uint32(E))
aR=4
aS=base.I32_wrap_i64(az)<<(uint(aR)%32)
U=aQ+aS
bW= *_i32(a,uint32(U))
bX= *_i32(a,uint32(U)+8)
*_i32(a,uint32(E))=bX
aT=E-8
bF= *_i64(a,uint32(aT))
bY= *_i32(a,uint32(U)+4)
*_i32(a,uint32(E-aR))=bY
*_i32(a,uint32(aT))=bW
bZ= *_i32(a,uint32(b)+16)
aU=bZ+aS
*_i32(a,uint32(aU)+8)=bV
*_i64(a,uint32(aU))=bF
goto T
x:X=e
a1=r
goto A
y:W= *_i32(a,uint32(r)+4)
if uint32(W)<uint32(e){goto W
}
aY=e
X:if uint32(W)<uint32(F){goto Y
}
aZ=aY
Z:a0=aZ
goto z
W:aY=W
goto X
Y:aZ=e
goto Z
C:Y= *_i32(a,uint32(f+4))
if uint32(Y)<uint32(s){goto aa
}
a2=s
ab:if uint32(Y)<uint32(F){goto ac
}
a3=a2
ad:t=a3
goto D
aa:a2=Y
goto ab
ac:a3=s
goto ad
E:Z= *_i32(a,uint32(f+16))
if uint32(Z)<uint32(t){goto ae
}
a4=t
af:if uint32(Z)<uint32(F){goto ag
}
a5=a4
ah:aa=a5
goto F
ae:a4=Z
goto af
ag:a5=t
goto ah
H:if A==p{L=q
goto k
}
b6= *_i32(a,uint32(G-8))
H=base.I32_wrap_i64(p)
a9=4
ae=a8+H<<(uint(a9)%32)
b7= *_i32(a,uint32(G))
*_i32(a,uint32(ae)+8)=b7
b8= *_i32(a,uint32(G-a9))
*_i32(a,uint32(ae)+4)=b8
*_i32(a,uint32(ae))=b6
if A!=q{L=q
goto k
}
b9=int32(*_u8(a,uint32(b)+10))
if b9!=0{goto ai
}
aj:j= *_i32(a,uint32(b)+20)
bh= *(*int32)(unsafe.Add(a,_consts[51]))
if bh==0{an=j
goto l
}
u= *(*int32)(unsafe.Add(a,_consts[52]))
ah=12
bi=bh*ah
bj=bi-ah
ch=base.I32_div_u_s(bj,ah)
if ch&1!=0{goto ak
}
ci= *_i32(a,uint32(u))
if b==ci{goto al
}
bm=j
am:aj=bm
bn=u+12
an:if uint32(bj)<12{an=aj
goto l
}
v=aj
k=bn
ao:cj= *_i32(a,uint32(k))
if b==cj{goto ap
}
w=v
aq:ck= *_i32(a,uint32(k+12))
if b==ck{goto ar
}
am=w
as:bs=k+24
if bs!=u+bi{v=am
k=bs
goto ao
}
an=am
l:L=base.I64_extend_i32_u(an)
k:cl= *_i32(a,uint32(b)+20)
ao=cl
aB=p+1
aC=L
goto I
ai:af=g-1
ba= *(*int32)(unsafe.Add(a,_consts[51]))
if ba==0{goto m
}
h= *(*int32)(unsafe.Add(a,_consts[52]))
ag=12
bb=ba*ag
bc=bb-ag
ca=base.I32_div_u_s(bc,ag)
if ca&1==0{goto at
}
bd=h
au:if uint32(bc)<12{goto m
}
i=bd
av:cd= *_i32(a,uint32(i))
if cd!=b{goto n
}
be=i+4
ce= *_i32(a,uint32(be))
if ce!=af{goto n
}
*_i32(a,uint32(be))=H
n:cf= *_i32(a,uint32(i+12))
if cf!=b{goto o
}
bf=i+16
cg= *_i32(a,uint32(bf))
if cg!=af{goto o
}
*_i32(a,uint32(bf))=H
o:bg=i+24
if bg!=h+bb{i=bg
goto av
}
m:goto aj
at:cb= *_i32(a,uint32(h))
if cb!=b{goto p
}
cc= *_i32(a,uint32(h)+4)
if cc!=af{goto p
}
*_i32(a,uint32(h)+4)=H
p:bd=h+12
goto au
ak:aj=j
bn=u
goto an
al:ai= *_i32(a,uint32(u)+4)
if uint32(ai)<uint32(j){goto aw
}
bk=j
ax:if uint32(ai)<uint32(g){goto ay
}
bl=bk
az:bm=bl
goto am
aw:bk=ai
goto ax
ay:bl=j
goto az
ap:ak= *_i32(a,uint32(k+4))
if uint32(ak)<uint32(v){goto aA
}
bo=v
aB:if uint32(ak)<uint32(g){goto aC
}
bp=bo
aD:w=bp
goto aq
aA:bo=ak
goto aB
aC:bp=v
goto aD
ar:al= *_i32(a,uint32(k+16))
if uint32(al)<uint32(w){goto aE
}
bq=w
aF:if uint32(al)<uint32(g){goto aG
}
br=bq
aH:am=br
goto as
aE:bq=al
goto aF
aG:br=w
goto aH
K:cw= *_i32(a,uint32(l))
if cw!=b{goto q
}
cx= *_i32(a,uint32(l)+4)
if cx!=J{goto q
}
*_i32(a,uint32(l)+4)=x
q:bB=l+12
goto L
}
func Fn9527(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ac,b,ad,y,ae,u,e,z,o,af,A,B,j,p,ag,ah int32
var C,c,ai,aj,D,ak,al,E,am,an,F,ao,g,G,ap,H int32
var I,J,aq,ar,K,q,as,at,L,au,N,O,av,k,P,aw int32
var v,ax,r,h,w,ay,az,Q,aA,aB,aC,R,aD,aE,aF,aG int32
var S,aH,aI,aJ,i,aK,aL,T,aM,aN,aO,U,aP,aQ,aR,aS int32
var aT,V,aU,aV,d,s,W,X,aW,l,t,aX,aY,Y,aZ,a0 int32
var a1,a2,f int32
var n float64
var Z,x,a3,a4,aa,a5,a6,ab int64
ac=m.G0
b=ac-112
m.G0=b
if l2!=0{goto i
}
l=0
if l1==l{f=l
goto c
}
t=l1+20
aX=Fn10881(m,t)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX!=0{goto j
}
Y=Fn14747(m,l0,t)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if Y<0{goto k
}
if Y==0{f=l
goto c
}
*_i32(a,uint32(b)+16)=t
Fn10898(m,0,8,9592476,b+16)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
f=l
c:m.G0=b+112
return f
l:Fn11510(m,2,8848175,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
f= -1
goto c
i:ad=int32(*_u8(a,uint32(l2)+8))
if ad&4==0{goto m
}
Fn11510(m,2,8848175,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
f= -1
goto c
m:y= *_i32(a,uint32(l2)+20)
if y==0{goto n
}
ae= *_i32(a,uint32(l2)+16)
u=0
e=ae
z=y<<5
o:o=e+8
af=int32(*_u8(a,uint32(o)))
if af==0{s=u
goto d
}
A= *_i32(a,uint32(e+24))
if A==0{goto l
}
B=1
if u&B!=0{s=B
goto d
}
j=A+20
p= -32
p:ag= *_i32(a,uint32(p)+uint32(_consts[54]))
ah=Fn14444(m,j,ag)
a=m.M
if ah==0{goto q
}
C=p+32
if uint32(C)<=3295{p=C
goto p
}
c=0
r:if c==0{goto s
}
if c!=0{goto t
}
D= -1
u:if D==312{goto v
}
if c==0{goto w
}
al= *_i32(a,uint32(c)+12)
E=al
x:switch E{case 0:goto y
case 1:goto z
default:}
aR=int32(*_u8(a,uint32(o)))
if aR==4{goto A
}
a6=Fn13641(m,e,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
ab=a6
B:if c==0{goto C
}
aT= *_i32(a,uint32(c))
V=aT
D:aU=Fn14754(m,l0,V,base.I32_wrap_i64(ab))
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
d=base.B2i32(aU!=0)
b:s=d^1
d:W=32
X=z-W
if X!=0{u=s
e=e+W
z=X
goto o
}
f=0-s&1
goto c
n:f=0
goto c
q:c=p+24002336
goto r
s: *_i32(a,uint32(b)+32)=j
Fn11511(m,2,9590250,b+32)
a=m.M
ai=m.ExcPending
if ai==0{d=0
goto b
}
a:return 0
t:aj= *_i32(a,uint32(c)+4)
D=aj
goto u
v: *_i32(a,uint32(b)+48)=j
Fn11511(m,2,9590125,b+48)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d=0
goto b
z:N=int32(*_u8(a,uint32(o)))
if N==10{goto E
}
k=e
P=N
F:switch P&255-4{case 0:goto G
default:case 2:goto H
case 4:goto I
}
a4=Fn13641(m,k,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aa=a4
J:if c==0{goto K
}
aO= *_i32(a,uint32(c))
U=aO
L:aP=Fn14753(m,l0,U,base.I32_wrap_i64(aa))
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
d=base.B2i32(aP!=0)
goto b
y:am=int32(*_u8(a,uint32(o)))
if am==6{goto M
}
F=Fn13655(m,e)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
g=F
G=F
N:if c==0{goto O
}
ap= *_i32(a,uint32(c))
H=ap
P:I=G+20
J=Fn14752(m,l0,H,I)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if J==0{goto Q
}
R:K=0
q=base.B2i32(J!=K)
if g==K{d=q
goto b
}
as=int32(*_u8(a,uint32(g)+4))
if as&64!=0{d=q
goto b
}
at= *_i32(a,uint32(g))
L=at-1
*_i32(a,uint32(g))=L
if L!=0{d=q
goto b
}
Fn11415(m,g)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
d=q
goto b
w:E= -1
goto x
M:an= *_i32(a,uint32(e))
g=0
G=an
goto N
O:H=104
goto P
Q: *_i32(a,uint32(b)+68)=I
*_i32(a,uint32(b)+64)=j
Fn11510(m,2,8884664,b- -64)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto R
G:a3= *_i64(a,uint32(k))
aa=a3
goto J
e:w=r+20
ay=int32(*_i8(a,uint32(r)+20))
if 57<ay{goto S
}
az= *_i32(a,uint32(r)+16)
Q=0
aA=Fn13637(m,w,az,b+104,b+96,1,Q,Q)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
switch aA-4{case 0:goto f
case 1:goto T
default:}
S:if c==0{goto U
}
aG= *_i32(a,uint32(c))
S=aG
V:aH=Fn14752(m,l0,S,w)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{i=1
goto g
}
*_i32(a,uint32(b)+84)=w
*_i32(a,uint32(b)+80)=j
Fn11510(m,2,8884664,b+80)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
i=0
g:if h==0{d=i
goto b
}
aK=int32(*_u8(a,uint32(h)+4))
if aK&64!=0{d=i
goto b
}
aL= *_i32(a,uint32(h))
T=aL-1
*_i32(a,uint32(h))=T
if T!=0{d=i
goto b
}
Fn11415(m,h)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
d=i
goto b
I:v=Fn13649(m,k)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if v==0{d=0
goto b
}
r=v
h=v
goto e
H:aw= *_i32(a,uint32(k))
r=aw
h=0
goto e
E:O= *_i32(a,uint32(e))
av=int32(*_u8(a,uint32(O)+16))
k=O+8
P=av
goto F
f:if c==0{goto W
}
aC= *_i32(a,uint32(c))
R=aC
X:aD= *_i32(a,uint32(b)+104)
aE=Fn14753(m,l0,R,aD)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
i=base.B2i32(aE!=0)
goto g
T:n= *_f64(a,uint32(b)+96)
if 18437736874454810623<uint64(base.I64_reinterpret_f64(n)<<1){x=0
goto h
}
if base.F64_gt(n,float64(0))!=0{goto Y
}
Z=int64(-9223372036854775807-1)
Z:if base.F64_lt(n,float64(-9.223372036854776e+18))|base.F64_ge(n,float64(9.223372036854776e+18))!=0{x=Z
goto h
}
x=base.I64_trunc_sat_f64_s(n)
h: *_i64(a,uint32(b)+104)=x
goto f
Y:Z=9223372036854775807
goto Z
W:R=104
goto X
U:S=104
goto V
K:U=104
goto L
A:a5= *_i64(a,uint32(e))
ab=a5
goto B
C:V=104
goto D
j:f= -1
goto c
k: *_i32(a,uint32(b))=t
Fn10898(m,0,2,9592541,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
f=l
goto c
}
func Fn9927(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var eH,b,eI,eJ,cM,cN,eK,eL,cO,eM,eN,eO,eP,eQ,eR,eS int32
var eT,eU,cP,eV,eW,eX,eY,eZ,e0,e1,e2,e3,V,c,e4,cQ int32
var E,aM,aN,e5,e6,cR,Y,e7,cS,cT,aO,aP,e8,e9,fa,fb int32
var d,cU,F,aQ,aR,fc,fd,cV,Z,fe,cW,cX,aS,aT,ff,fg int32
var fh,fi,e,G,aU,aV,fj,fk,cY,aa,fl,cZ,c0,aW,aX,fm int32
var fn,fo,fp,ab,aY,aZ,fq,fr,c1,ac,fs,c2,c3,a0,a1,ft int32
var fu,fv,fw,f,c4,c5,H,a2,a3,fx,fy,c6,ad,fz,c7,c8 int32
var a4,a5,fA,fB,fC,fD,g,ae,a6,a7,fE,fF,c9,af,fG,da int32
var db,a8,a9,fH,fI,fJ,fK,h,dc,dd,I,ba,bb,fL,fM,de int32
var ag,fN,df,dg,bc,bd,fO,fP,fQ,fR,i,J,be,bf,fS,fT int32
var dh,ah,fU,di,dj,bg,bh,fV,fW,fX,fY,j,ai,bi,bj,fZ int32
var f0,dk,aj,f1,dl,dm,bk,bl,f2,f3,f4,f5,k,ak,al,dn int32
var bm,f6,bn,do,bo,bp,f7,dp,f8,dq,W,bq,br,K,bs,bt int32
var f9,ga,dr,am,gb,ds,dt,bu,bv,gc,gd,ge,gf,l,an,bw int32
var bx,gg,gh,du,ao,gi,dv,dw,by,bz,gj,gk,gl,gm,n,dx int32
var L,bA,bB,gn,gp,dy,ap,gq,dz,dA,bC,bD,gr,gs,gt,gu int32
var o,dB,N,bE,bF,gv,gw,dC,aq,gx,dD,dE,bG,bH,gy,gz int32
var gA,gB,p,gC,bI,bJ,dF,gD,gE,dG,ar,gF,dH,dI,bK,bL int32
var gG,gH,dJ,gI,gJ,q,O,bM,bN,gK,gL,dK,as,gM,dL,dM int32
var bO,bP,gN,gO,gP,gQ,r,at,bQ,bR,gR,gS,dN,au,gT,dO int32
var dP,bS,bT,gU,gV,gW,gX,s,gY,bU,bV,dQ,gZ,g0,dR,av int32
var g1,dS,dT,bW,bX,g2,g3,dU,g4,g5,dV,g6,t,aw,bY,bZ int32
var g7,g8,dW,ax,g9,dX,dY,b0,b1,ha,hb,hc,hd,u,dZ,P int32
var b2,b3,he,hf,d0,ay,hg,d1,d2,b4,b5,hh,hi,hj,hk,v int32
var Q,b6,b7,hl,hm,d3,az,hn,d4,d5,b8,b9,ho,hp,hq,hr int32
var w,aA,ca,cb,hs,ht,d6,aB,hu,d7,d8,cc,cd,hv,hw,hx int32
var hy,x,aC,aD,d9,ce,hz,cf,ea,cg,ch,hA,eb,hB,ec,X int32
var ci,cj,R,ck,cl,hC,hD,ed,aE,hE,ee,ef,cm,cn,hF,hG int32
var hH,hI,y,aF,co,cp,hJ,hK,eg,aG,hL,eh,ei,cq,cr,hM int32
var hN,hO,hP,z,ej,S,cs,ct,hQ,hR,ek,aH,hS,el,em,cu int32
var cv,hT,hU,hV,hW,A,en,T,cw,cx,hX,hY,eo,aI,hZ,ep int32
var eq,cy,cz,h0,h1,h2,h3,B,h4,cA,cB,er,h5,h6,es,aJ int32
var h7,et,eu,cC,cD,h8,h9,ev,ia,ib,C,U,cE,cF,ic,id int32
var ew,aK,ie,ex,ey,cG,cH,ig,ih,ii,ij,D,ik,cI,cJ,ez int32
var il,im,eA,aL,in,eB,eC,cK,cL,io,ip,eD,iq,ir,is,it int32
var eE,eF int32
var iu,iv,iw,eG,ix,iy,iz int64
_,_,_,_,_=eO,eR,eT,eY,e1
eH=m.G0
b=eH-112
m.G0=b
eI= *(*int32)(unsafe.Add(a,_consts[55]))
*_i32(a,uint32(b)+80)=eI
iu= *(*int64)(unsafe.Add(a,_consts[56]))
*_i64(a,uint32(b)+72)=iu
iv= *(*int64)(unsafe.Add(a,_consts[57]))
*_i64(a,uint32(b)+64)=iv
iw= *(*int64)(unsafe.Add(a,_consts[58]))
if base.I64_extend_i32_s(l1)<=iw{goto al
}
am:m.G0=b+112
return
al: *_i32(a,uint32(b)+60)=l4
Fn9947(m,b- -64,l3,l4)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
cM= *_i32(a,uint32(b)+72)
cN= *(*int32)(unsafe.Add(a,_consts[59]))
if cN!=0{goto an
}
V=cM
ao:if 3<l1{goto G
}
c= *(*int32)(unsafe.Add(a,_consts[60]))
if c==0{goto G
}
e4= *(*int32)(unsafe.Add(a,_consts[61]))
if e4!=0{goto ap
}
ab=18
aY= *_i32(a,uint32(c)+4)
if aY==0{goto d
}
aZ= *_i32(a,uint32(c))
if aZ==0{goto d
}
if uint32(aY-1)<uint32(ab+aZ){goto d
}
fq= *_i32(a,uint32(c)+8)
a0=fq
a1=aZ
H:base.MemoryCopy(m,a0+a1,int32(9358234),ab)
ft= *_i32(a,uint32(c)+8)
fu= *_i32(a,uint32(c))
fv=0
*_u8(a,uint32(ft+fu+ab))=uint8(fv)
fw= *_i32(a,uint32(c))
*_i32(a,uint32(c))=fw+ab
f= *(*int32)(unsafe.Add(a,_consts[60]))
c4=l1<<2
c5= *_i32(a,uint32(c4)+uint32(_consts[62]))
H=Fn37997(m,c5)
a=m.M
a2= *_i32(a,uint32(f)+4)
if a2==0{goto e
}
a3= *_i32(a,uint32(f))
if a3==0{goto e
}
if uint32(a2-1)<uint32(H+a3){goto e
}
fx= *_i32(a,uint32(f)+8)
a4=fx
a5=a3
I:if H!=0{goto aq
}
ar:fA= *_i32(a,uint32(f)+8)
fB= *_i32(a,uint32(f))
fC=0
*_u8(a,uint32(fA+fB+H))=uint8(fC)
fD= *_i32(a,uint32(f))
*_i32(a,uint32(f))=fD+H
g= *(*int32)(unsafe.Add(a,_consts[60]))
ae=19
a6= *_i32(a,uint32(g)+4)
if a6==0{goto f
}
a7= *_i32(a,uint32(g))
if a7==0{goto f
}
if uint32(a6-1)<uint32(ae+a7){goto f
}
fE= *_i32(a,uint32(g)+8)
a8=fE
a9=a7
J:base.MemoryCopy(m,a8+a9,int32(9358068),ae)
fH= *_i32(a,uint32(g)+8)
fI= *_i32(a,uint32(g))
fJ=0
*_u8(a,uint32(fH+fI+ae))=uint8(fJ)
fK= *_i32(a,uint32(g))
*_i32(a,uint32(g))=fK+ae
h= *(*int32)(unsafe.Add(a,_consts[60]))
dc=l0<<2
dd= *_i32(a,uint32(dc)+uint32(_consts[63]))
I=Fn37997(m,dd)
a=m.M
ba= *_i32(a,uint32(h)+4)
if ba==0{goto g
}
bb= *_i32(a,uint32(h))
if bb==0{goto g
}
if uint32(ba-1)<uint32(I+bb){goto g
}
fL= *_i32(a,uint32(h)+8)
bc=fL
bd=bb
K:if I!=0{goto as
}
at:fO= *_i32(a,uint32(h)+8)
fP= *_i32(a,uint32(h))
fQ=0
*_u8(a,uint32(fO+fP+I))=uint8(fQ)
fR= *_i32(a,uint32(h))
*_i32(a,uint32(h))=fR+I
i= *(*int32)(unsafe.Add(a,_consts[60]))
J=Fn37997(m,V)
a=m.M
be= *_i32(a,uint32(i)+4)
if be==0{goto h
}
bf= *_i32(a,uint32(i))
if bf==0{goto h
}
if uint32(be-1)<uint32(J+bf){goto h
}
fS= *_i32(a,uint32(i)+8)
bg=fS
bh=bf
L:if J!=0{goto au
}
av:fV= *_i32(a,uint32(i)+8)
fW= *_i32(a,uint32(i))
fX=0
*_u8(a,uint32(fV+fW+J))=uint8(fX)
fY= *_i32(a,uint32(i))
*_i32(a,uint32(i))=fY+J
j= *(*int32)(unsafe.Add(a,_consts[60]))
ai=28
bi= *_i32(a,uint32(j)+4)
if bi==0{goto i
}
bj= *_i32(a,uint32(j))
if bj==0{goto i
}
if uint32(bi-1)<uint32(ai+bj){goto i
}
fZ= *_i32(a,uint32(j)+8)
bk=fZ
bl=bj
M:base.MemoryCopy(m,bk+bl,int32(9596707),ai)
f2= *_i32(a,uint32(j)+8)
f3= *_i32(a,uint32(j))
f4=0
*_u8(a,uint32(f2+f3+ai))=uint8(f4)
f5= *_i32(a,uint32(j))
*_i32(a,uint32(j))=f5+ai
k= *(*int32)(unsafe.Add(a,_consts[60]))
ak=9294394
al=0
Fn37763(m)
a=m.M
dn=Fn37989(m,ak,61)
a=m.M
if ak==dn{goto aw
}
bm=dn-ak
f6=int32(*_u8(a,uint32(bm)+uint32(_consts[64])))
if f6!=0{W=al
goto b
}
bn= *(*int32)(unsafe.Add(a,_consts[65]))
if bn==0{W=al
goto b
}
do= *_i32(a,uint32(bn))
if do==0{W=al
goto b
}
bo=do
bp=bn+4
ax:f7=Fn38000(m,ak,bo,bm)
a=m.M
if f7==0{goto ay
}
az:dq= *_i32(a,uint32(bp))
if dq!=0{bo=dq
bp=bp+4
goto ax
}
W=al
b:bq=W
aA:if bq!=0{goto aB
}
br=9437124
aC:K=Fn37997(m,br)
a=m.M
bs= *_i32(a,uint32(k)+4)
if bs==0{goto j
}
bt= *_i32(a,uint32(k))
if bt==0{goto j
}
if uint32(bs-1)<uint32(K+bt){goto j
}
f9= *_i32(a,uint32(k)+8)
bu=f9
bv=bt
N:if K!=0{goto aD
}
aE:gc= *_i32(a,uint32(k)+8)
gd= *_i32(a,uint32(k))
ge=0
*_u8(a,uint32(gc+gd+K))=uint8(ge)
gf= *_i32(a,uint32(k))
*_i32(a,uint32(k))=gf+K
l= *(*int32)(unsafe.Add(a,_consts[60]))
an=7
bw= *_i32(a,uint32(l)+4)
if bw==0{goto k
}
bx= *_i32(a,uint32(l))
if bx==0{goto k
}
if uint32(bw-1)<uint32(an+bx){goto k
}
gg= *_i32(a,uint32(l)+8)
by=gg
bz=bx
O:base.MemoryCopy(m,by+bz,int32(9582908),an)
gj= *_i32(a,uint32(l)+8)
gk= *_i32(a,uint32(l))
gl=0
*_u8(a,uint32(gj+gk+an))=uint8(gl)
gm= *_i32(a,uint32(l))
*_i32(a,uint32(l))=gm+an
n= *(*int32)(unsafe.Add(a,_consts[60]))
dx= *_i32(a,uint32(dc)+uint32(_consts[66]))
L=Fn37997(m,dx)
a=m.M
bA= *_i32(a,uint32(n)+4)
if bA==0{goto l
}
bB= *_i32(a,uint32(n))
if bB==0{goto l
}
if uint32(bA-1)<uint32(L+bB){goto l
}
gn= *_i32(a,uint32(n)+8)
bC=gn
bD=bB
P:if L!=0{goto aF
}
aG:gr= *_i32(a,uint32(n)+8)
gs= *_i32(a,uint32(n))
gt=0
*_u8(a,uint32(gr+gs+L))=uint8(gt)
gu= *_i32(a,uint32(n))
*_i32(a,uint32(n))=gu+L
o= *(*int32)(unsafe.Add(a,_consts[60]))
dB= *_i32(a,uint32(c4)+uint32(_consts[67]))
N=Fn37997(m,dB)
a=m.M
bE= *_i32(a,uint32(o)+4)
if bE==0{goto m
}
bF= *_i32(a,uint32(o))
if bF==0{goto m
}
if uint32(bE-1)<uint32(N+bF){goto m
}
gv= *_i32(a,uint32(o)+8)
bG=gv
bH=bF
Q:if N!=0{goto aH
}
aI:gy= *_i32(a,uint32(o)+8)
gz= *_i32(a,uint32(o))
gA=0
*_u8(a,uint32(gy+gz+N))=uint8(gA)
gB= *_i32(a,uint32(o))
*_i32(a,uint32(o))=gB+N
if l2!=0{goto aJ
}
aK:r= *(*int32)(unsafe.Add(a,_consts[60]))
at=19
bQ= *_i32(a,uint32(r)+4)
if bQ==0{goto n
}
bR= *_i32(a,uint32(r))
if bR==0{goto n
}
if uint32(bQ-1)<uint32(at+bR){goto n
}
gR= *_i32(a,uint32(r)+8)
bS=gR
bT=bR
R:base.MemoryCopy(m,bS+bT,int32(9337675),at)
gU= *_i32(a,uint32(r)+8)
gV= *_i32(a,uint32(r))
gW=0
*_u8(a,uint32(gU+gV+at))=uint8(gW)
gX= *_i32(a,uint32(r))
*_i32(a,uint32(r))=gX+at
aL:s= *(*int32)(unsafe.Add(a,_consts[60]))
gY=10
bU= *_i32(a,uint32(s)+4)
if bU==0{goto o
}
bV= *_i32(a,uint32(s))
if bV==0{goto o
}
dQ=1
if uint32(bU-dQ)<uint32(bV+dQ){goto o
}
gZ= *_i32(a,uint32(s)+8)
bW=gZ
bX=bV
S: *_u8(a,uint32(bW+bX))=uint8(gY)
g2= *_i32(a,uint32(s)+8)
g3= *_i32(a,uint32(s))
dU=1
g4=0
*_u8(a,uint32(g2+g3+dU))=uint8(g4)
g5= *_i32(a,uint32(s))
*_i32(a,uint32(s))=g5+dU
G:if cN!=0{goto aM
}
aN:dV= *_i32(a,uint32(b)+72)
g6= *(*int32)(unsafe.Add(a,_consts[55]))
*_i32(a,uint32(b)+104)=g6
iy= *(*int64)(unsafe.Add(a,_consts[56]))
*_i64(a,uint32(b)+96)=iy
iz= *(*int64)(unsafe.Add(a,_consts[57]))
*_i64(a,uint32(b)+88)=iz
if 1<l1{goto p
}
t=b+88
aw=8
bY= *_i32(a,uint32(t)+4)
if bY==0{goto q
}
bZ= *_i32(a,uint32(t))
if bZ==0{goto q
}
if uint32(bY-1)<uint32(aw+bZ){goto q
}
g7= *_i32(a,uint32(t)+8)
b0=g7
b1=bZ
T:base.MemoryCopy(m,b0+b1,int32(9613652),aw)
ha= *_i32(a,uint32(t)+8)
hb= *_i32(a,uint32(t))
hc=0
*_u8(a,uint32(ha+hb+aw))=uint8(hc)
hd= *_i32(a,uint32(t))
*_i32(a,uint32(t))=hd+aw
u=b+88
dZ= *_i32(a,uint32(l0<<2)+uint32(_consts[63]))
P=Fn37997(m,dZ)
a=m.M
b2= *_i32(a,uint32(u)+4)
if b2==0{goto r
}
b3= *_i32(a,uint32(u))
if b3==0{goto r
}
if uint32(b2-1)<uint32(P+b3){goto r
}
he= *_i32(a,uint32(u)+8)
b4=he
b5=b3
U:if P!=0{goto aO
}
aP:hh= *_i32(a,uint32(u)+8)
hi= *_i32(a,uint32(u))
hj=0
*_u8(a,uint32(hh+hi+P))=uint8(hj)
hk= *_i32(a,uint32(u))
*_i32(a,uint32(u))=hk+P
v=b+88
Q=Fn37997(m,dV)
a=m.M
b6= *_i32(a,uint32(v)+4)
if b6==0{goto s
}
b7= *_i32(a,uint32(v))
if b7==0{goto s
}
if uint32(b6-1)<uint32(Q+b7){goto s
}
hl= *_i32(a,uint32(v)+8)
b8=hl
b9=b7
V:if Q!=0{goto aQ
}
aR:ho= *_i32(a,uint32(v)+8)
hp= *_i32(a,uint32(v))
hq=0
*_u8(a,uint32(ho+hp+Q))=uint8(hq)
hr= *_i32(a,uint32(v))
*_i32(a,uint32(v))=hr+Q
if l1!=0{goto W
}
if l2==0{goto W
}
w=b+88
aA=7
ca= *_i32(a,uint32(w)+4)
if ca==0{goto t
}
cb= *_i32(a,uint32(w))
if cb==0{goto t
}
if uint32(ca-1)<uint32(aA+cb){goto t
}
hs= *_i32(a,uint32(w)+8)
cc=hs
cd=cb
X:base.MemoryCopy(m,cc+cd,int32(9614051),aA)
hv= *_i32(a,uint32(w)+8)
hw= *_i32(a,uint32(w))
hx=0
*_u8(a,uint32(hv+hw+aA))=uint8(hx)
hy= *_i32(a,uint32(w))
*_i32(a,uint32(w))=hy+aA
x=b+88
aC=9294394
aD=0
Fn37763(m)
a=m.M
d9=Fn37989(m,aC,61)
a=m.M
if aC==d9{goto aS
}
ce=d9-aC
hz=int32(*_u8(a,uint32(ce)+uint32(_consts[64])))
if hz!=0{X=aD
goto c
}
cf= *(*int32)(unsafe.Add(a,_consts[65]))
if cf==0{X=aD
goto c
}
ea= *_i32(a,uint32(cf))
if ea==0{X=aD
goto c
}
cg=ea
ch=cf+4
aT:hA=Fn38000(m,aC,cg,ce)
a=m.M
if hA==0{goto aU
}
aV:ec= *_i32(a,uint32(ch))
if ec!=0{cg=ec
ch=ch+4
goto aT
}
X=aD
c:ci=X
aW:if ci!=0{goto aX
}
cj=9437124
aY:R=Fn37997(m,cj)
a=m.M
ck= *_i32(a,uint32(x)+4)
if ck==0{goto u
}
cl= *_i32(a,uint32(x))
if cl==0{goto u
}
if uint32(ck-1)<uint32(R+cl){goto u
}
hC= *_i32(a,uint32(x)+8)
cm=hC
cn=cl
Y:if R!=0{goto aZ
}
a0:hF= *_i32(a,uint32(x)+8)
hG= *_i32(a,uint32(x))
hH=0
*_u8(a,uint32(hF+hG+R))=uint8(hH)
hI= *_i32(a,uint32(x))
*_i32(a,uint32(x))=hI+R
y=b+88
aF=7
co= *_i32(a,uint32(y)+4)
if co==0{goto v
}
cp= *_i32(a,uint32(y))
if cp==0{goto v
}
if uint32(co-1)<uint32(aF+cp){goto v
}
hJ= *_i32(a,uint32(y)+8)
cq=hJ
cr=cp
Z:base.MemoryCopy(m,cq+cr,int32(9582908),aF)
hM= *_i32(a,uint32(y)+8)
hN= *_i32(a,uint32(y))
hO=0
*_u8(a,uint32(hM+hN+aF))=uint8(hO)
hP= *_i32(a,uint32(y))
*_i32(a,uint32(y))=hP+aF
z=b+88
ej= *_i32(a,uint32(l0<<2)+uint32(_consts[66]))
S=Fn37997(m,ej)
a=m.M
cs= *_i32(a,uint32(z)+4)
if cs==0{goto w
}
ct= *_i32(a,uint32(z))
if ct==0{goto w
}
if uint32(cs-1)<uint32(S+ct){goto w
}
hQ= *_i32(a,uint32(z)+8)
cu=hQ
cv=ct
aa:if S!=0{goto a1
}
a2:hT= *_i32(a,uint32(z)+8)
hU= *_i32(a,uint32(z))
hV=0
*_u8(a,uint32(hT+hU+S))=uint8(hV)
hW= *_i32(a,uint32(z))
*_i32(a,uint32(z))=hW+S
A=b+88
en= *(*int32)(unsafe.Add(a,_consts[67]))
T=Fn37997(m,en)
a=m.M
cw= *_i32(a,uint32(A)+4)
if cw==0{goto x
}
cx= *_i32(a,uint32(A))
if cx==0{goto x
}
if uint32(cw-1)<uint32(T+cx){goto x
}
hX= *_i32(a,uint32(A)+8)
cy=hX
cz=cx
ab:if T!=0{goto a3
}
a4:h0= *_i32(a,uint32(A)+8)
h1= *_i32(a,uint32(A))
h2=0
*_u8(a,uint32(h0+h1+T))=uint8(h2)
h3= *_i32(a,uint32(A))
*_i32(a,uint32(A))=h3+T
B=b+88
h4=45
cA= *_i32(a,uint32(B)+4)
if cA==0{goto y
}
cB= *_i32(a,uint32(B))
if cB==0{goto y
}
er=1
if uint32(cA-er)<uint32(cB+er){goto y
}
h5= *_i32(a,uint32(B)+8)
cC=h5
cD=cB
ac: *_u8(a,uint32(cC+cD))=uint8(h4)
h8= *_i32(a,uint32(B)+8)
h9= *_i32(a,uint32(B))
ev=1
ia=0
*_u8(a,uint32(h8+h9+ev))=uint8(ia)
ib= *_i32(a,uint32(B))
*_i32(a,uint32(B))=ib+ev
C=b+88
U=Fn37997(m,l2)
a=m.M
cE= *_i32(a,uint32(C)+4)
if cE==0{goto z
}
cF= *_i32(a,uint32(C))
if cF==0{goto z
}
if uint32(cE-1)<uint32(U+cF){goto z
}
ic= *_i32(a,uint32(C)+8)
cG=ic
cH=cF
ad:if U!=0{goto a5
}
a6:ig= *_i32(a,uint32(C)+8)
ih= *_i32(a,uint32(C))
ii=0
*_u8(a,uint32(ig+ih+U))=uint8(ii)
ij= *_i32(a,uint32(C))
*_i32(a,uint32(C))=ij+U
D=b+88
ik=41
cI= *_i32(a,uint32(D)+4)
if cI==0{goto A
}
cJ= *_i32(a,uint32(D))
if cJ==0{goto A
}
ez=1
if uint32(cI-ez)<uint32(cJ+ez){goto A
}
il= *_i32(a,uint32(D)+8)
cK=il
cL=cJ
ae: *_u8(a,uint32(cK+cL))=uint8(ik)
io= *_i32(a,uint32(D)+8)
ip= *_i32(a,uint32(D))
eD=1
iq=0
*_u8(a,uint32(io+ip+eD))=uint8(iq)
ir= *_i32(a,uint32(D))
*_i32(a,uint32(D))=ir+eD
W:is= *_i32(a,uint32(b)+96)
Fn10894(m,is,5)
a=m.M
it=m.ExcPending
if it!=0{goto a
}
eE= *_i32(a,uint32(b+88)+8)
if eE!=0{goto a7
}
p:eF= *_i32(a,uint32(b- -64)+8)
if eF!=0{goto a8
}
a9:goto am
a:return
an:eK=Fn14000(m)
a=m.M
eG=base.I64_extend_i32_s(eK)
eL=int32(*(*uint8)(unsafe.Add(a,_consts[68])))
if eL!=0{goto af
}
cO= *(*int32)(unsafe.Add(a,_consts[69]))
if cO==0{goto af
}
eM=1
*(*uint8)(unsafe.Add(a,_consts[68]))=uint8(eM)
*_i64(a,uint32(b)+32)=eG
*_i32(a,uint32(b)+40)=cO
eN= *(*int32)(unsafe.Add(a,_consts[59]))
eO=Fn37939(m,eN,9735618,b+32)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
eQ= *(*int32)(unsafe.Add(a,_consts[59]))
eR=Fn37926(m,eQ)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
eT=28082552
eU= *(*int32)(unsafe.Add(a,_consts[69]))
Fn38023(m,eU)
a=m.M
*(*int32)(unsafe.Add(a,_consts[69]))=0
af:cP=2
eV= *_i32(a,uint32(l1<<(uint(cP)%32))+uint32(_consts[70]))
eW= *_i32(a,uint32(l0<<(uint(cP)%32))+uint32(_consts[63]))
*_i32(a,uint32(b+16))=cM
*_i64(a,uint32(b))=eG
*_i32(a,uint32(b)+8)=eW
*_i32(a,uint32(b)+12)=eV
eX= *(*int32)(unsafe.Add(a,_consts[59]))
eY=Fn37939(m,eX,9732704,b)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
e0= *(*int32)(unsafe.Add(a,_consts[59]))
e1=Fn37926(m,e0)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
e3= *_i32(a,uint32(b)+72)
V=e3
goto ao
ap:cQ= *_i32(a,uint32(l0<<2)+uint32(_consts[63]))
E=Fn37997(m,cQ)
a=m.M
aM= *_i32(a,uint32(c)+4)
if aM==0{goto B
}
aN= *_i32(a,uint32(c))
if aN==0{goto B
}
if uint32(aM-1)<uint32(E+aN){goto B
}
e5= *_i32(a,uint32(c)+8)
aO=e5
aP=aN
ag:if E!=0{goto ba
}
bb:e8= *_i32(a,uint32(c)+8)
e9= *_i32(a,uint32(c))
fa=0
*_u8(a,uint32(e8+e9+E))=uint8(fa)
fb= *_i32(a,uint32(c))
*_i32(a,uint32(c))=fb+E
d= *(*int32)(unsafe.Add(a,_consts[60]))
cU= *_i32(a,uint32(l1<<2)+uint32(_consts[70]))
F=Fn37997(m,cU)
a=m.M
aQ= *_i32(a,uint32(d)+4)
if aQ==0{goto C
}
aR= *_i32(a,uint32(d))
if aR==0{goto C
}
if uint32(aQ-1)<uint32(F+aR){goto C
}
fc= *_i32(a,uint32(d)+8)
aS=fc
aT=aR
ah:if F!=0{goto bc
}
bd:ff= *_i32(a,uint32(d)+8)
fg= *_i32(a,uint32(d))
fh=0
*_u8(a,uint32(ff+fg+F))=uint8(fh)
fi= *_i32(a,uint32(d))
*_i32(a,uint32(d))=fi+F
e= *(*int32)(unsafe.Add(a,_consts[60]))
G=Fn37997(m,V)
a=m.M
aU= *_i32(a,uint32(e)+4)
if aU==0{goto D
}
aV= *_i32(a,uint32(e))
if aV==0{goto D
}
if uint32(aU-1)<uint32(G+aV){goto D
}
fj= *_i32(a,uint32(e)+8)
aW=fj
aX=aV
ai:if G!=0{goto be
}
bf:fm= *_i32(a,uint32(e)+8)
fn= *_i32(a,uint32(e))
fo=0
*_u8(a,uint32(fm+fn+G))=uint8(fo)
fp= *_i32(a,uint32(e))
*_i32(a,uint32(e))=fp+G
goto aL
B:e6= *_i32(a,uint32(c)+8)
cR=E+1024
Y=Fn38025(m,e6,aM+cR)
a=m.M
*_i32(a,uint32(c)+8)=Y
e7= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=e7+cR
cS= *_i32(a,uint32(c))
if cS!=0{aO=Y
aP=cS
goto ag
}
cT=0
*_u8(a,uint32(Y))=uint8(cT)
aO=Y
aP=cT
goto ag
ba:base.MemoryCopy(m,aO+aP,cQ,E)
goto bb
C:fd= *_i32(a,uint32(d)+8)
cV=F+1024
Z=Fn38025(m,fd,aQ+cV)
a=m.M
*_i32(a,uint32(d)+8)=Z
fe= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=fe+cV
cW= *_i32(a,uint32(d))
if cW!=0{aS=Z
aT=cW
goto ah
}
cX=0
*_u8(a,uint32(Z))=uint8(cX)
aS=Z
aT=cX
goto ah
bc:base.MemoryCopy(m,aS+aT,cU,F)
goto bd
D:fk= *_i32(a,uint32(e)+8)
cY=G+1024
aa=Fn38025(m,fk,aU+cY)
a=m.M
*_i32(a,uint32(e)+8)=aa
fl= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=fl+cY
cZ= *_i32(a,uint32(e))
if cZ!=0{aW=aa
aX=cZ
goto ai
}
c0=0
*_u8(a,uint32(aa))=uint8(c0)
aW=aa
aX=c0
goto ai
be:base.MemoryCopy(m,aW+aX,V,G)
goto bf
d:fr= *_i32(a,uint32(c)+8)
c1=1042
ac=Fn38025(m,fr,aY+c1)
a=m.M
*_i32(a,uint32(c)+8)=ac
fs= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=fs+c1
c2= *_i32(a,uint32(c))
if c2!=0{a0=ac
a1=c2
goto H
}
c3=0
*_u8(a,uint32(ac))=uint8(c3)
a0=ac
a1=c3
goto H
e:fy= *_i32(a,uint32(f)+8)
c6=H+1024
ad=Fn38025(m,fy,a2+c6)
a=m.M
*_i32(a,uint32(f)+8)=ad
fz= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=fz+c6
c7= *_i32(a,uint32(f))
if c7!=0{a4=ad
a5=c7
goto I
}
c8=0
*_u8(a,uint32(ad))=uint8(c8)
a4=ad
a5=c8
goto I
aq:base.MemoryCopy(m,a4+a5,c5,H)
goto ar
f:fF= *_i32(a,uint32(g)+8)
c9=1043
af=Fn38025(m,fF,a6+c9)
a=m.M
*_i32(a,uint32(g)+8)=af
fG= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=fG+c9
da= *_i32(a,uint32(g))
if da!=0{a8=af
a9=da
goto J
}
db=0
*_u8(a,uint32(af))=uint8(db)
a8=af
a9=db
goto J
g:fM= *_i32(a,uint32(h)+8)
de=I+1024
ag=Fn38025(m,fM,ba+de)
a=m.M
*_i32(a,uint32(h)+8)=ag
fN= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=fN+de
df= *_i32(a,uint32(h))
if df!=0{bc=ag
bd=df
goto K
}
dg=0
*_u8(a,uint32(ag))=uint8(dg)
bc=ag
bd=dg
goto K
as:base.MemoryCopy(m,bc+bd,dd,I)
goto at
h:fT= *_i32(a,uint32(i)+8)
dh=J+1024
ah=Fn38025(m,fT,be+dh)
a=m.M
*_i32(a,uint32(i)+8)=ah
fU= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=fU+dh
di= *_i32(a,uint32(i))
if di!=0{bg=ah
bh=di
goto L
}
dj=0
*_u8(a,uint32(ah))=uint8(dj)
bg=ah
bh=dj
goto L
au:base.MemoryCopy(m,bg+bh,V,J)
goto av
i:f0= *_i32(a,uint32(j)+8)
dk=1052
aj=Fn38025(m,f0,bi+dk)
a=m.M
*_i32(a,uint32(j)+8)=aj
f1= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=f1+dk
dl= *_i32(a,uint32(j))
if dl!=0{bk=aj
bl=dl
goto M
}
dm=0
*_u8(a,uint32(aj))=uint8(dm)
bk=aj
bl=dm
goto M
aw:bq=0
goto aA
bg:W=dp+1
goto b
ay:dp=bo+bm
f8=int32(*_u8(a,uint32(dp)))
if f8==61{goto bg
}
goto az
aB:br=bq
goto aC
j:ga= *_i32(a,uint32(k)+8)
dr=K+1024
am=Fn38025(m,ga,bs+dr)
a=m.M
*_i32(a,uint32(k)+8)=am
gb= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=gb+dr
ds= *_i32(a,uint32(k))
if ds!=0{bu=am
bv=ds
goto N
}
dt=0
*_u8(a,uint32(am))=uint8(dt)
bu=am
bv=dt
goto N
aD:base.MemoryCopy(m,bu+bv,br,K)
goto aE
k:gh= *_i32(a,uint32(l)+8)
du=1031
ao=Fn38025(m,gh,bw+du)
a=m.M
*_i32(a,uint32(l)+8)=ao
gi= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=gi+du
dv= *_i32(a,uint32(l))
if dv!=0{by=ao
bz=dv
goto O
}
dw=0
*_u8(a,uint32(ao))=uint8(dw)
by=ao
bz=dw
goto O
l:gp= *_i32(a,uint32(n)+8)
dy=L+1024
ap=Fn38025(m,gp,bA+dy)
a=m.M
*_i32(a,uint32(n)+8)=ap
gq= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=gq+dy
dz= *_i32(a,uint32(n))
if dz!=0{bC=ap
bD=dz
goto P
}
dA=0
*_u8(a,uint32(ap))=uint8(dA)
bC=ap
bD=dA
goto P
aF:base.MemoryCopy(m,bC+bD,dx,L)
goto aG
m:gw= *_i32(a,uint32(o)+8)
dC=N+1024
aq=Fn38025(m,gw,bE+dC)
a=m.M
*_i32(a,uint32(o)+8)=aq
gx= *_i32(a,uint32(o)+4)
*_i32(a,uint32(o)+4)=gx+dC
dD= *_i32(a,uint32(o))
if dD!=0{bG=aq
bH=dD
goto Q
}
dE=0
*_u8(a,uint32(aq))=uint8(dE)
bG=aq
bH=dE
goto Q
aH:base.MemoryCopy(m,bG+bH,dB,N)
goto aI
aJ:p= *(*int32)(unsafe.Add(a,_consts[60]))
gC=45
bI= *_i32(a,uint32(p)+4)
if bI==0{goto E
}
bJ= *_i32(a,uint32(p))
if bJ==0{goto E
}
dF=1
if uint32(bI-dF)<uint32(bJ+dF){goto E
}
gD= *_i32(a,uint32(p)+8)
bK=gD
bL=bJ
aj: *_u8(a,uint32(bK+bL))=uint8(gC)
gG= *_i32(a,uint32(p)+8)
gH= *_i32(a,uint32(p))
dJ=1
gI=0
*_u8(a,uint32(gG+gH+dJ))=uint8(gI)
gJ= *_i32(a,uint32(p))
*_i32(a,uint32(p))=gJ+dJ
q= *(*int32)(unsafe.Add(a,_consts[60]))
O=Fn37997(m,l2)
a=m.M
bM= *_i32(a,uint32(q)+4)
if bM==0{goto F
}
bN= *_i32(a,uint32(q))
if bN==0{goto F
}
if uint32(bM-1)<uint32(O+bN){goto F
}
gK= *_i32(a,uint32(q)+8)
bO=gK
bP=bN
ak:if O!=0{goto bh
}
bi:gN= *_i32(a,uint32(q)+8)
gO= *_i32(a,uint32(q))
gP=0
*_u8(a,uint32(gN+gO+O))=uint8(gP)
gQ= *_i32(a,uint32(q))
*_i32(a,uint32(q))=gQ+O
goto aK
E:gE= *_i32(a,uint32(p)+8)
dG=1025
ar=Fn38025(m,gE,bI+dG)
a=m.M
*_i32(a,uint32(p)+8)=ar
gF= *_i32(a,uint32(p)+4)
*_i32(a,uint32(p)+4)=gF+dG
dH= *_i32(a,uint32(p))
if dH!=0{bK=ar
bL=dH
goto aj
}
dI=0
*_u8(a,uint32(ar))=uint8(dI)
bK=ar
bL=dI
goto aj
F:gL= *_i32(a,uint32(q)+8)
dK=O+1024
as=Fn38025(m,gL,bM+dK)
a=m.M
*_i32(a,uint32(q)+8)=as
gM= *_i32(a,uint32(q)+4)
*_i32(a,uint32(q)+4)=gM+dK
dL= *_i32(a,uint32(q))
if dL!=0{bO=as
bP=dL
goto ak
}
dM=0
*_u8(a,uint32(as))=uint8(dM)
bO=as
bP=dM
goto ak
bh:base.MemoryCopy(m,bO+bP,l2,O)
goto bi
n:gS= *_i32(a,uint32(r)+8)
dN=1043
au=Fn38025(m,gS,bQ+dN)
a=m.M
*_i32(a,uint32(r)+8)=au
gT= *_i32(a,uint32(r)+4)
*_i32(a,uint32(r)+4)=gT+dN
dO= *_i32(a,uint32(r))
if dO!=0{bS=au
bT=dO
goto R
}
dP=0
*_u8(a,uint32(au))=uint8(dP)
bS=au
bT=dP
goto R
o:g0= *_i32(a,uint32(s)+8)
dR=1025
av=Fn38025(m,g0,bU+dR)
a=m.M
*_i32(a,uint32(s)+8)=av
g1= *_i32(a,uint32(s)+4)
*_i32(a,uint32(s)+4)=g1+dR
dS= *_i32(a,uint32(s))
if dS!=0{bW=av
bX=dS
goto S
}
dT=0
*_u8(a,uint32(av))=uint8(dT)
bW=av
bX=dT
goto S
aM:ix= *(*int64)(unsafe.Add(a,_consts[58]))
if ix!=0{goto p
}
goto aN
q:g8= *_i32(a,uint32(t)+8)
dW=1032
ax=Fn38025(m,g8,bY+dW)
a=m.M
*_i32(a,uint32(t)+8)=ax
g9= *_i32(a,uint32(t)+4)
*_i32(a,uint32(t)+4)=g9+dW
dX= *_i32(a,uint32(t))
if dX!=0{b0=ax
b1=dX
goto T
}
dY=0
*_u8(a,uint32(ax))=uint8(dY)
b0=ax
b1=dY
goto T
r:hf= *_i32(a,uint32(u)+8)
d0=P+1024
ay=Fn38025(m,hf,b2+d0)
a=m.M
*_i32(a,uint32(u)+8)=ay
hg= *_i32(a,uint32(u)+4)
*_i32(a,uint32(u)+4)=hg+d0
d1= *_i32(a,uint32(u))
if d1!=0{b4=ay
b5=d1
goto U
}
d2=0
*_u8(a,uint32(ay))=uint8(d2)
b4=ay
b5=d2
goto U
aO:base.MemoryCopy(m,b4+b5,dZ,P)
goto aP
s:hm= *_i32(a,uint32(v)+8)
d3=Q+1024
az=Fn38025(m,hm,b6+d3)
a=m.M
*_i32(a,uint32(v)+8)=az
hn= *_i32(a,uint32(v)+4)
*_i32(a,uint32(v)+4)=hn+d3
d4= *_i32(a,uint32(v))
if d4!=0{b8=az
b9=d4
goto V
}
d5=0
*_u8(a,uint32(az))=uint8(d5)
b8=az
b9=d5
goto V
aQ:base.MemoryCopy(m,b8+b9,dV,Q)
goto aR
t:ht= *_i32(a,uint32(w)+8)
d6=1031
aB=Fn38025(m,ht,ca+d6)
a=m.M
*_i32(a,uint32(w)+8)=aB
hu= *_i32(a,uint32(w)+4)
*_i32(a,uint32(w)+4)=hu+d6
d7= *_i32(a,uint32(w))
if d7!=0{cc=aB
cd=d7
goto X
}
d8=0
*_u8(a,uint32(aB))=uint8(d8)
cc=aB
cd=d8
goto X
aS:ci=0
goto aW
bj:X=eb+1
goto c
aU:eb=cg+ce
hB=int32(*_u8(a,uint32(eb)))
if hB==61{goto bj
}
goto aV
aX:cj=ci
goto aY
u:hD= *_i32(a,uint32(x)+8)
ed=R+1024
aE=Fn38025(m,hD,ck+ed)
a=m.M
*_i32(a,uint32(x)+8)=aE
hE= *_i32(a,uint32(x)+4)
*_i32(a,uint32(x)+4)=hE+ed
ee= *_i32(a,uint32(x))
if ee!=0{cm=aE
cn=ee
goto Y
}
ef=0
*_u8(a,uint32(aE))=uint8(ef)
cm=aE
cn=ef
goto Y
aZ:base.MemoryCopy(m,cm+cn,cj,R)
goto a0
v:hK= *_i32(a,uint32(y)+8)
eg=1031
aG=Fn38025(m,hK,co+eg)
a=m.M
*_i32(a,uint32(y)+8)=aG
hL= *_i32(a,uint32(y)+4)
*_i32(a,uint32(y)+4)=hL+eg
eh= *_i32(a,uint32(y))
if eh!=0{cq=aG
cr=eh
goto Z
}
ei=0
*_u8(a,uint32(aG))=uint8(ei)
cq=aG
cr=ei
goto Z
w:hR= *_i32(a,uint32(z)+8)
ek=S+1024
aH=Fn38025(m,hR,cs+ek)
a=m.M
*_i32(a,uint32(z)+8)=aH
hS= *_i32(a,uint32(z)+4)
*_i32(a,uint32(z)+4)=hS+ek
el= *_i32(a,uint32(z))
if el!=0{cu=aH
cv=el
goto aa
}
em=0
*_u8(a,uint32(aH))=uint8(em)
cu=aH
cv=em
goto aa
a1:base.MemoryCopy(m,cu+cv,ej,S)
goto a2
x:hY= *_i32(a,uint32(A)+8)
eo=T+1024
aI=Fn38025(m,hY,cw+eo)
a=m.M
*_i32(a,uint32(A)+8)=aI
hZ= *_i32(a,uint32(A)+4)
*_i32(a,uint32(A)+4)=hZ+eo
ep= *_i32(a,uint32(A))
if ep!=0{cy=aI
cz=ep
goto ab
}
eq=0
*_u8(a,uint32(aI))=uint8(eq)
cy=aI
cz=eq
goto ab
a3:base.MemoryCopy(m,cy+cz,en,T)
goto a4
y:h6= *_i32(a,uint32(B)+8)
es=1025
aJ=Fn38025(m,h6,cA+es)
a=m.M
*_i32(a,uint32(B)+8)=aJ
h7= *_i32(a,uint32(B)+4)
*_i32(a,uint32(B)+4)=h7+es
et= *_i32(a,uint32(B))
if et!=0{cC=aJ
cD=et
goto ac
}
eu=0
*_u8(a,uint32(aJ))=uint8(eu)
cC=aJ
cD=eu
goto ac
z:id= *_i32(a,uint32(C)+8)
ew=U+1024
aK=Fn38025(m,id,cE+ew)
a=m.M
*_i32(a,uint32(C)+8)=aK
ie= *_i32(a,uint32(C)+4)
*_i32(a,uint32(C)+4)=ie+ew
ex= *_i32(a,uint32(C))
if ex!=0{cG=aK
cH=ex
goto ad
}
ey=0
*_u8(a,uint32(aK))=uint8(ey)
cG=aK
cH=ey
goto ad
a5:base.MemoryCopy(m,cG+cH,l2,U)
goto a6
A:im= *_i32(a,uint32(D)+8)
eA=1025
aL=Fn38025(m,im,cI+eA)
a=m.M
*_i32(a,uint32(D)+8)=aL
in= *_i32(a,uint32(D)+4)
*_i32(a,uint32(D)+4)=in+eA
eB= *_i32(a,uint32(D))
if eB!=0{cK=aL
cL=eB
goto ae
}
eC=0
*_u8(a,uint32(aL))=uint8(eC)
cK=aL
cL=eC
goto ae
a7:Fn38023(m,eE)
a=m.M
goto p
a8:Fn38023(m,eF)
a=m.M
goto a9
}
func Fn10215(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,A,d,b,B,C,n,D,E,q,F,G,c,H,i,r int32
var o,I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X int32
var Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,j,ak,al,s int32
var am,an,ao,ap,aq,ar,as,at,au,k,av,aw,t,ax,ay,az int32
var aA,aB,aC,aD,aE,aF,l,aG,aH,u,aI,aJ,aK,aL,e,f int32
var g,p,v,aM,aN,w,x,aO,aP,y,aQ,aR,z,aS,aT int32
h=0
A=m.G0
d=A-96
m.G0=d
b= *_i32(a,uint32(l1))
B= *(*int32)(unsafe.Add(a,_consts[71]))
if B==h{goto d
}
C=int32(*(*uint8)(unsafe.Add(a,_consts[72])))
if C&1==0{goto d
}
n= *_i32(a,uint32(l1)+12)
D= *_i32(a,uint32(n)+104)
E= *_i32(a,uint32(b)+20)
q=31
F=int32(*_u8(a,uint32(b)+24))
if F==q{goto f
}
g:c=Fn10216(m,l1,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
i=int32(*_i8(a,uint32(b)+24))
r=255
o=i&r
if uint32((i-34)&r)<=3{goto h
}
if i&-4== -124{goto i
}
if uint32((i-38)&255)<=3{goto j
}
if i&-2==32{goto e
}
Y=int32(*_u8(a,uint32(b)+52))
if Y!=137{goto e
}
Z=int32(*_u8(a,uint32(b)+53))
aa=Fn12065(m,Z,b+32,l1)
a=m.M
e=0
f=c
g=aa
b:p= *(*int32)(unsafe.Add(a,_consts[73]))
v= *_i32(a,uint32(p)+4)
if v!=0{goto k
}
w=0
l:x= *(*int32)(unsafe.Add(a,_consts[71]))
if x==0{goto c
}
aO=int32(*(*uint8)(unsafe.Add(a,_consts[72])))
if aO&1==0{goto c
}
aP= *(*int32)(unsafe.Add(a,_consts[74]))
y= *_i32(a,uint32(aP)+36)
if y==0{goto c
}
m.T0[y].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32))(m,x,w,f,g,e,l0,D+20,E)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
c:Fn38023(m,f)
a=m.M
Fn38023(m,e)
a=m.M
d:aR=int32(*_u8(a,uint32(b)+24))
z=aR
m:aS=Fn9916(m,z,l1)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
m.G0=d+96
return aS
f:G=int32(*_u8(a,uint32(b)+27))
if G!=8{z=q
goto m
}
goto g
a:return 0
h: *_i32(a,uint32(d))=c
I= *_i32(a,uint32(o<<2)+uint32(_consts[75]))
J=Fn9949(m,I,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn38023(m,c)
a=m.M
L=int32(*_u8(a,uint32(b)+25))
N=Fn12065(m,L,b+4,l1)
a=m.M
e=0
f=J
g=N
goto b
i: *_i32(a,uint32(d)+16)=c
O= *_i32(a,uint32(i<<2)+uint32(_consts[76]))
P=Fn9949(m,O,d+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn38023(m,c)
a=m.M
R=int32(*_u8(a,uint32(b)+26))
S=Fn12065(m,R,b+8,l1)
a=m.M
e=0
f=P
g=S
goto b
j: *_i32(a,uint32(d)+32)=c
T= *_i32(a,uint32(o<<2)+uint32(_consts[77]))
U=Fn9949(m,T,d+32)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn38023(m,c)
a=m.M
W=int32(*_u8(a,uint32(b)+26))
X=Fn12065(m,W,b+8,l1)
a=m.M
e=0
f=U
g=X
goto b
e:switch o-30{case 0:goto n
case 1:goto o
case 2:goto p
case 3:goto q
default:}
aK=int32(*_u8(a,uint32(b)+26))
aL=Fn12065(m,aK,b+8,l1)
a=m.M
e=0
f=c
g=aL
goto b
q:az=int32(*_u8(a,uint32(b)+53))
switch az-4{case 0:goto r
default:u=0
case 4:goto s
}
t:aI=Fn10216(m,l1,u)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
e=aI
f=c
g=h
goto b
p:ao=int32(*_u8(a,uint32(b)+53))
switch ao-4{case 0:goto u
default:t=0
case 4:goto v
}
w:ax=Fn10216(m,l1,t)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
e=ax
f=c
g=h
goto b
n:ad=int32(*_u8(a,uint32(b)+26))
switch ad-4{case 0:goto x
default:s=0
case 4:goto y
}
z:am=Fn10216(m,l1,s)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
e=am
f=c
g=h
goto b
o:ab=int32(*_u8(a,uint32(b)+25))
ac=Fn12065(m,ab,b+4,l1)
a=m.M
e=0
f=c
g=ac
goto b
x:aj= *_i32(a,uint32(b)+8)
j=b-28
A:ak=int32(*_u8(a,uint32(j+27)))
if ak==4{goto B
}
C:j=j-28
goto A
y:ae= *_i32(a,uint32(b)+8)
af= *_i32(a,uint32(n)+80)
ag= *_i32(a,uint32(af+int32(uint32(ae)>>2)&1073741820-12))
*_i32(a,uint32(d)+48)=ag+20
ah=Fn9949(m,8610999,d+48)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
e=ah
f=c
g=h
goto b
B:al= *_i32(a,uint32(j+12))
if al==aj{s=j
goto z
}
goto C
u:au= *_i32(a,uint32(b)+32)
k=b
D:av=int32(*_u8(a,uint32(k+27)))
if av==4{goto E
}
F:k=k-28
goto D
v:ap= *_i32(a,uint32(b)+32)
aq= *_i32(a,uint32(n)+80)
ar= *_i32(a,uint32(aq+int32(uint32(ap)>>2)&1073741820-12))
*_i32(a,uint32(d)+64)=ar+20
as=Fn9949(m,8610999,d- -64)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
e=as
f=c
g=h
goto b
E:aw= *_i32(a,uint32(k+12))
if aw==au{t=k
goto w
}
goto F
r:aF= *_i32(a,uint32(b)+32)
l=b
G:aG=int32(*_u8(a,uint32(l+27)))
if aG==4{goto H
}
I:l=l-28
goto G
s:aA= *_i32(a,uint32(b)+32)
aB= *_i32(a,uint32(n)+80)
aC= *_i32(a,uint32(aB+int32(uint32(aA)>>2)&1073741820-12))
*_i32(a,uint32(d)+80)=aC+20
aD=Fn9949(m,8610999,d+80)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
e=aD
f=c
g=h
goto b
H:aH= *_i32(a,uint32(l+12))
if aH==aF{u=l
goto t
}
goto I
k:aM= *_i32(a,uint32(p)+12)
aN= *_i32(a,uint32(p)+8)
w=aM+aN*(v-1)
goto l
}
func Fn11749(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,d,e,F,ar,G,as,H,at,I,J,K,L,au,i,b int32
var av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,N,aG,f,O,o int32
var P,aH,aI,c,Q,R,aJ,t,S,T,k,U,u,aK,aL,aM int32
var v,V,aN,w,aO,x,W,p,aP,aQ,aR,aS,aT,aU,X,l int32
var g,aV,Y,aW,aX,aY,aZ,a0,a1,Z,a2,a3,a4,a5,aa,a6 int32
var a7,h,a8,ab,a9,ba,bb,bc,bd,ac,be,bf,bg,bh,bi,bj int32
var y,ad,ae,q,bk,z,A,n,af,B,ag,ah,ai,C,bl,aj int32
var ak,al,bm,j,bn,bo,bp,bq,br,am,bs,bt,an,bu int32
var bv,ao,ap,D,aq,E,r,bw int64
_,_,_,_,_=aT,bb,be,bn,bp
s=0
d=m.G0
e=d+ -64
m.G0=e
F=1
ar= *_i32(a,uint32(l0)+28)
if ar!=F{goto m
}
H=l0+48
at=int32(*_u8(a,uint32(l0)+56))
if at==8{goto n
}
I=H
J=9
K=18
L=1
o:Fn11503(m,J,L,0,K,I)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b:m.G0=e- -64
return
n:i= *_i32(a,uint32(H))
*_i32(a,uint32(e)+40)=776
*_i32(a,uint32(e)+32)=i
b=Fn13592(m,d+-32,5)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if b==0{goto p
}
aw= *_i32(a,uint32(i)+16)
ax= *_i32(a,uint32(aw)+24)
if ax!=0{goto f
}
ay= *_i32(a,uint32(i)+24)
if b!=ay{goto f
}
az=int32(*_u8(a,uint32(b)+4))
if az&32!=0{goto f
}
aA= *_i32(a,uint32(i)+20)
aB=Fn13345(m,b,base.B2i32(aA!=23768808))
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aB
h:bs=int32(*_u8(a,uint32(b)+4))
if bs&64!=0{goto b
}
bt= *_i32(a,uint32(b))
an=bt-1
*_i32(a,uint32(b))=an
if an!=0{goto b
}
Fn13315(m,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto b
m:G=1
Fn11502(m,G,G)
a=m.M
as=m.ExcPending
if as==0{I=s
J=F
K=s
L=0
goto o
}
a:return
p: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
f:aD= *_i32(a,uint32(b)+24)
aE=Fn13257(m,aD)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aE
N= *_i32(a,uint32(b)+20)
if N==0{goto h
}
aG= *_i32(a,uint32(b)+16)
f=aG
O=0
o=s
P=N
q:aH=int32(*_u8(a,uint32(b)+8))
if aH&4!=0{goto r
}
aI= *_i32(a,uint32(f)+24)
bv= *_i64(a,uint32(f)+16)
c=aI
Q=o
ao=bv
R=f+32
s:aJ=int32(*_u8(a,uint32(f)+8))
if aJ==0{goto c
}
*_i32(a,uint32(e)+24)=0
t=int32(*_u8(a,uint32(f)+8))
if t==12{goto t
}
k=f
U=t
u=base.B2i32(t!=13)
u:if c!=0{goto v
}
v=U
w:if v&255==10{goto x
}
x=k
W=v
y:if W&255!=13{h=x
goto i
}
p= *_i32(a,uint32(x))
aP=int32(*_u8(a,uint32(p)+5))
if aP&2!=0{goto z
}
A:aS= *_i32(a,uint32(p)+8)
aT=Fn11837(m,aS,d+-8,d+-12,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
X= *_i32(a,uint32(e)+52)
l=Fn37997(m,X)
a=m.M
g=Fn11462(m,(l+28)&-8)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(g)+16)=l
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
Y=g+20
if l!=0{goto B
}
C:aW=0
*_u8(a,uint32(l+Y))=uint8(aW)
aX= *_i32(a,uint32(p)+20)
aY=Fn11639(m,aX,i,g,1,d+-48)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=int32(*_u8(a,uint32(g)+4))
if a0&64!=0{goto j
}
a1= *_i32(a,uint32(g))
Z=a1-1
*_i32(a,uint32(g))=Z
if Z!=0{goto j
}
Fn11415(m,g)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
j:a3= *(*int32)(unsafe.Add(a,_consts[53]))
if a3==0{h=aY
goto i
}
a4=int32(*_u8(a,uint32(b)+4))
if a4&64!=0{goto k
}
a5= *_i32(a,uint32(b))
aa=a5-1
*_i32(a,uint32(b))=aa
if aa!=0{goto k
}
Fn13315(m,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
k:Fn13803(m,l1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(l1)+8)=0
goto b
r:c=O
Q=o+1
ao=base.I64_extend_i32_u(o)
R=f+16
goto s
c:am=P-1
if am!=0{f=R
O=c
o=Q
P=am
goto q
}
goto h
t:S= *_i32(a,uint32(f))
T=int32(*_u8(a,uint32(S)+8))
if T!=0{k=S
U=T
u=0
goto u
}
goto c
v:aK=Fn13549(m,i,c,u)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK== -1{goto c
}
aM=int32(*_u8(a,uint32(k)+8))
v=aM
goto w
i:a8=int32(*_u8(a,uint32(h)+9))
if a8!=0{goto D
}
E:if c==0{goto F
}
if u!=0{goto G
}
ac=int32(*_u8(a,uint32(c)+20))
if ac!=0{y=ac
goto l
}
be=Fn11837(m,c,d+-12,d+-8,d+-52)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(l1))
bh= *_i32(a,uint32(e)+56)
bi= *_i32(a,uint32(e)+12)
Fn13292(m,bg,bh,bi,h)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
g:Fn13803(m,d+-48)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto c
x:V= *_i32(a,uint32(k))
aN= *_i32(a,uint32(V))
if aN==1{goto H
}
w=k
I:aO=int32(*_u8(a,uint32(w)+8))
x=w
W=aO
goto y
H:w=V+8
goto I
z:aQ= *_i32(a,uint32(p)+36)
aR= *_i32(a,uint32(aQ))
if aR==0{goto c
}
goto A
B:base.MemoryCopy(m,Y,X,l)
goto C
D:ab= *_i32(a,uint32(h))
a9= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=a9+1
goto E
F:ba= *_i32(a,uint32(l1))
bb=Fn13297(m,ba,ao,h)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto g
l:ad= *_i32(a,uint32(l1))
ae=base.I32_extend8_s(y)
if 57<ae{goto e
}
q= *_i32(a,uint32(c)+16)
if ae<=47{goto J
}
K:z=c+20
A=d+ -8
n=0
af=int32(*_u8(a,uint32(z)))
B=base.B2i32(af==45)
ag=z+B
ap=int64(*_i8(a,uint32(ag)))
if base.B2i32(1<uint32(q))&base.B2i32(ap==48)!=0{j=n
goto d
}
if 19<q-B{j=n
goto d
}
D=ap-48
*_i64(a,uint32(A))=D
if af==45{goto L
}
ah=1
M:if q!=ah{goto N
}
r=D
O:bm=int32(*_u8(a,uint32(z)))
if bm==45{goto P
}
if r<0{j=n
goto d
}
Q:j=1
d:if j==0{goto e
}
bw= *_i64(a,uint32(e)+56)
bn=Fn13300(m,ad,bw,h)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto g
G:bd=int32(*_u8(a,uint32(c)+20))
y=bd
goto l
e:bp=Fn13285(m,ad,c,h)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto g
J:if y&255!=45{goto e
}
bk=int32(*_u8(a,uint32(c)+21))
if uint32((bk-58)&255)<246{goto e
}
goto K
L:ah=2
goto M
N:ai=B^ -1+q
aq=D
C=ag+1
R:bl=int32(*_u8(a,uint32(C)))
aj=bl-48
if 9<uint32(aj&255){j=n
goto d
}
E=aq*10+base.I64_extend_i32_u(aj)&255
*_i64(a,uint32(A))=E
ak=1
al=ai-ak
if al!=0{ai=al
aq=E
C=C+ak
goto R
}
r=E
goto O
P:if r-1<0{j=n
goto d
}
*_i64(a,uint32(A))=0-r
goto Q
}
func Fn11810(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,s,d,U,V,t,u,v,W,w,X,x,Y,Z,y int32
var g,aa,ab,n,h,z,ac,ad,A,ae,af,ag,ah,i,ai,aj int32
var B,ak,al,am,an,C,D,ao,ap,aq,ar,as,at,o,au,av int32
var p,E,aw,F,ax,e,G,H,ay,I,az,J,j,q,aA,K int32
var aB,aC,aD,aE,L,N,aF,O,aG,aH,aI,aJ,aK,aL,k,aM int32
var aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,P,r,l,aY,aZ int32
var Q,f,a0,R,a1,a2,a3,a4,a5,a6,a7,S,a8,T,a9,ba int32
var bb int64
_,_,_,_,_,_,_,_=ag,am,aq,aD,aJ,aP,a4,a9
c=m.G0
b=c+ -64
m.G0=b
s= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l1))=1
d=Fn13254(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=int32(*_u8(a,uint32(l0)+54))
if V&128!=0{goto f
}
h= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(b)+48)=h
z=6
ac=int32(*_u8(a,uint32(h)+4))
if ac&64!=0{goto g
}
ad= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ad+1
A=262
h: *_i32(a,uint32(b)+56)=A
ae= *(*int32)(unsafe.Add(a,_consts[78]))
af= *_i32(a,uint32(ae)+196)
ag=Fn13286(m,d,af,c+-16)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
i= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(b)+48)=i
ai=int32(*_u8(a,uint32(i)+4))
if ai&64!=0{goto i
}
aj= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aj+1
B=262
j: *_i32(a,uint32(b)+56)=B
ak= *(*int32)(unsafe.Add(a,_consts[78]))
al= *_i32(a,uint32(ak))
am=Fn13286(m,d,al,c+-16)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
C=4
*_i32(a,uint32(b)+56)=C
bb=int64(*_u32(a,uint32(l0)+156))
*_i64(a,uint32(b)+48)=bb
D=C
k:ao= *(*int32)(unsafe.Add(a,_consts[78]))
ap= *_i32(a,uint32(D+ao))
aq=Fn13286(m,d,ap,c+-16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=int32(*_u8(a,uint32(l0)+48))
if as!=2{goto b
}
at= *_i32(a,uint32(l0)+124)
if at==0{goto b
}
o= *_i32(a,uint32(l0)+120)
if o&1!=0{goto l
}
p=o
m:E=Fn13254(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=E
F= *_i32(a,uint32(p)+20)
if F!=0{goto n
}
O=E
o:aG= *_i32(a,uint32(O)+24)
if aG!=0{goto p
}
Fn13803(m,c+-16)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
b:k= *_i32(a,uint32(l0)+204)
if k!=0{goto q
}
r:if s==0{goto c
}
aR= *_i32(a,uint32(l0)+68)
if aR==0{goto s
}
t:aT= *_i32(a,uint32(l0)+72)
aU=Fn13254(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=aU
aW= *_i32(a,uint32(l0)+68)
aX= *_i32(a,uint32(l0)+52)
P=aW+int32(uint32(aX)>>14)&1
if P!=0{goto u
}
v:a9=Fn13293(m,d,8660121,9,c+-16)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
c:m.G0=b- -64
return d
a:return 0
f:t= *_i32(a,uint32(l0)+60)
if t!=0{goto w
}
g= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(b)+48)=g
aa=int32(*_u8(a,uint32(g)+4))
if aa&64!=0{n=6
goto d
}
ab= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ab+1
n=262
d: *_i32(a,uint32(b)+56)=n
D=8
goto k
w:u= *_i32(a,uint32(t)+4)
v=20
W= *_i32(a,uint32(u)+16)
w= *_i32(a,uint32(l0)+56)
X= *_i32(a,uint32(w)+16)
x=Fn13786(m,u+v,W,9362338,2,w+v,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+48)=x
Z=int32(*_u8(a,uint32(x)+4))
if Z&64!=0{goto x
}
y=262
y:n=y
goto d
x:y=6
goto y
g:A=z
goto h
i:B=z
goto j
l:au= *(*int32)(unsafe.Add(a,_consts[79]))
av= *_i32(a,uint32(au+o))
p=av
goto m
n:ax= *_i32(a,uint32(p)+16)
e=ax
G=F<<5
z:H=int32(*_u8(a,uint32(e+8)))
if H!=0{goto A
}
B:L=32
N=G-L
if N!=0{e=e+L
G=N
goto z
}
aF= *_i32(a,uint32(b)+48)
O=aF
goto o
A:ay= *_i32(a,uint32(e+24))
if H==10{goto C
}
j=e
D:q= *_i32(a,uint32(j))
aA= *_i32(a,uint32(j)+4)
K= *_i32(a,uint32(j)+8)
*_i32(a,uint32(b)+40)=K
*_i32(a,uint32(b)+36)=aA
*_i32(a,uint32(b)+32)=q
if K&65280!=0{goto E
}
F:aC= *_i32(a,uint32(b)+48)
aD=Fn13285(m,aC,ay,c+-32)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto B
C:I= *_i32(a,uint32(e))
az= *_i32(a,uint32(I))
if az==1{goto G
}
J=e
H:j=J
goto D
G:J=I+8
goto H
E:aB= *_i32(a,uint32(q))
*_i32(a,uint32(q))=aB+1
goto F
p:aH= *(*int32)(unsafe.Add(a,_consts[78]))
aI= *_i32(a,uint32(aH)+84)
aJ=Fn13286(m,d,aI,c+-16)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
q:aM= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aM+1
*_i32(a,uint32(b)+40)=776
*_i32(a,uint32(b)+32)=k
aN= *(*int32)(unsafe.Add(a,_consts[78]))
aO= *_i32(a,uint32(aN)+88)
aP=Fn13286(m,d,aO,c+-32)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto r
s:aS=int32(*_u8(a,uint32(l0)+53))
if aS&64==0{goto c
}
goto t
u:r=0
l=s
I:aY= *_i32(a,uint32(l+8))
aZ= *_i32(a,uint32(l))
*_i32(a,uint32(b)+20)=aZ
if aY&100663296!=0{goto J
}
Q=9844351
K: *_i32(a,uint32(b)+16)=Q
f=Fn13852(m,0,9199355,c+-48)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if uint32(r)<uint32(aT){goto L
}
R=9338982
M: *_i32(a,uint32(b))=R
a1=Fn13852(m,0,8635152,b)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=a1
a3= *_i32(a,uint32(b)+48)
a4=Fn13286(m,a3,f,c+-32)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=int32(*_u8(a,uint32(f)+4))
if a6&64!=0{goto e
}
a7= *_i32(a,uint32(f))
S=a7-1
*_i32(a,uint32(f))=S
if S!=0{goto e
}
Fn11415(m,f)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
e:T=r+1
if P!=T{r=T
l=l+20
goto I
}
goto v
J:Q=9582293
goto K
L:R=9342810
goto M
}
func Fn11921(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var af,b,d,B,ag,o,C,ah,D,ai,E,p,e,q,r,aj int32
var ak,al,F,am,an,ao,ap,aq,ar,G,as,f,k,at,s,au int32
var av,H,aw,I,c,J,K,L,N,ax,O,g,h,t,P,Q int32
var R,u,ay,S,az,aA,aB,T,U,aC,aD,l,aE,aF,aG,v int32
var w,V,W,i,j,x,X,Y,Z,y,aH,aa,aI,aJ,aK,ab int32
var ac,aL,aM,n,aN,aO,aP,z,A,ad,ae,aQ,aR int32
var aS,aT int64
_,_=aq,aQ
af=m.G0
b=af-80
m.G0=b
d= *_i32(a,uint32(l3)+4)
B= *(*int32)(unsafe.Add(a,_consts[80]))
if B!=0{goto g
}
D= -1
h:ai= *(*int32)(unsafe.Add(a,_consts[81]))
if d==0{goto i
}
E=0
p=E
e=b
q=E
r=l1+12
j:aj= *_i32(a,uint32(l1)+8)
if uint32(p)<uint32(aj){goto k
}
ao=1
*_u8(a,uint32(e))=uint8(ao)
ap= *_i32(a,uint32(l2)+28)
aq=Fn11646(m,e+8,ap+q)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
l:G=p+1
if d!=G{p=G
e=e+24
q=q+20
r=r+4
goto j
}
i:f= *(*int32)(unsafe.Add(a,_consts[82]))
k= *_i32(a,uint32(f)+64)
*_i32(a,uint32(f)+64)=k+1
at=d-52
s= *(*int32)(unsafe.Add(a,_consts[83]))
if uint32(k)<uint32(s){goto m
}
*(*int32)(unsafe.Add(a,_consts[83]))=s<<2
av= *_i32(a,uint32(f)+68)
H=Fn11463(m,av,s*112)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(f)+68)=H
I=H
n:c=I+k*28
*_i32(a,uint32(c)+4)= -1
J=0
*_u16(a,uint32(c)+25)=uint16(J)
*_u8(a,uint32(c)+27)=uint8(J)
*_u8(a,uint32(c)+24)=uint8(at)
*_i64(a,uint32(c)+8)= -1
if l0!=0{goto o
}
p: *_i32(a,uint32(c)+20)=ai
*_i32(a,uint32(c)+16)=D
if d==0{goto b
}
O=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(c)+25)=uint8(O)
if O==1{goto q
}
aA= *_i32(a,uint32(b)+8)
V=aA
r: *_i32(a,uint32(c)+4)=V
if d==1{goto b
}
W=int32(*_u8(a,uint32(b)+24))
*_u8(a,uint32(c)+26)=uint8(W)
if W==1{goto s
}
aJ= *_i32(a,uint32(b)+32)
ad=aJ
t: *_i32(a,uint32(c)+8)=ad
if uint32(d)<3{goto b
}
ae=0
aQ=Fn11847(m,ae,137,b+48,ae)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
b:m.G0=b+80
return k
g:ag= *_i32(a,uint32(l3))
o=0
u:C=o+4
ah= *_i32(a,uint32(o+B))
if ah!=ag{o=C
goto u
}
D=(C-4)>>2
goto h
v:Fn11863(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
w:goto v
k:ak= *(*int32)(unsafe.Add(a,_consts[84]))
if uint32(b)<=uint32(ak){goto w
}
al= *(*int32)(unsafe.Add(a,_consts[85]))
F= *_i32(a,uint32(r))
Fn11891(m,e,F)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn11892(m,al,e,F)
a=m.M
an=m.ExcPending
if an==0{goto l
}
a:return 0
m:au= *_i32(a,uint32(f)+68)
I=au
goto n
o:K= *(*int32)(unsafe.Add(a,_consts[82]))
L= *_i32(a,uint32(K)+44)
*_i32(a,uint32(K)+44)=L+1
*_i32(a,uint32(c)+12)=L
N=2
*_u8(a,uint32(l0))=uint8(N)
*_u8(a,uint32(c)+27)=uint8(N)
ax= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+8)=ax
goto p
c:U= *_i32(a,uint32(b)+8)
aC=int32(*_u8(a,uint32(b)+16))
if aC!=6{v=U
goto d
}
aD= *(*int32)(unsafe.Add(a,_consts[86]))
l=m.T0[aD].(func(*base.Module,int32)int32)(m,U)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(b)+8)=l
aF=int32(*_u8(a,uint32(l)+4))
if aF&64==0{v=l
goto d
}
aG=0
*_u8(a,uint32(b)+17)=uint8(aG)
v=l
d:aS= *_i64(a,uint32(b)+12)
w=T+h<<4
*_i32(a,uint32(w)+12)=0
*_i64(a,uint32(w)+4)=aS
*_i32(a,uint32(w))=v
V=h
goto r
x:aB= *_i32(a,uint32(g)+124)
T=aB
goto c
q:g= *(*int32)(unsafe.Add(a,_consts[82]))
h= *_i32(a,uint32(g)+116)
*_i32(a,uint32(g)+116)=h+1
t= *(*int32)(unsafe.Add(a,_consts[87]))
if uint32(h)<uint32(t){goto x
}
P=t
Q=t<<4
y:R=Q+256
u=P+16
if uint32(u)<=uint32(h){P=u
Q=R
goto y
}
*(*int32)(unsafe.Add(a,_consts[87]))=u
ay= *_i32(a,uint32(g)+124)
S=Fn11463(m,ay,R)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(g)+124)=S
T=S
goto c
e:ac= *_i32(a,uint32(b)+32)
aL=int32(*_u8(a,uint32(b)+40))
if aL!=6{z=ac
goto f
}
aM= *(*int32)(unsafe.Add(a,_consts[86]))
n=m.T0[aM].(func(*base.Module,int32)int32)(m,ac)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(b)+32)=n
aO=int32(*_u8(a,uint32(n)+4))
if aO&64==0{z=n
goto f
}
aP=0
*_u8(a,uint32(b)+41)=uint8(aP)
z=n
f:aT= *_i64(a,uint32(b)+36)
A=ab+j<<4
*_i32(a,uint32(A)+12)=0
*_i64(a,uint32(A)+4)=aT
*_i32(a,uint32(A))=z
ad=j
goto t
z:aK= *_i32(a,uint32(i)+124)
ab=aK
goto e
s:i= *(*int32)(unsafe.Add(a,_consts[82]))
j= *_i32(a,uint32(i)+116)
*_i32(a,uint32(i)+116)=j+1
x= *(*int32)(unsafe.Add(a,_consts[87]))
if uint32(j)<uint32(x){goto z
}
X=x
Y=x<<4
A:Z=Y+256
y=X+16
if uint32(y)<=uint32(j){X=y
Y=Z
goto A
}
*(*int32)(unsafe.Add(a,_consts[87]))=y
aH= *_i32(a,uint32(i)+124)
aa=Fn11463(m,aH,Z)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(i)+124)=aa
ab=aa
goto e
}
func Fn12282(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Z,f,aa,q,B,C,ab,k,o,D,E,F,G,b,r,H int32
var ac,ad,ae,g,af,I,J,ag,K,L,s,ah,ai,aj,t,ak int32
var al,N,am,O,an,ao,ap,aq,ar,h,as,at,au,av,aw,P int32
var ax,ay,c,i,az,Q,aA,aB,aC,aD,u,aE,d,aF,R,S int32
var aG,aH,l,aI,aJ,v,aK,aL,aM,aN,aO,T,aP,w,aQ,e int32
var aR,aS,p,x,aT,U,aU,n,aV,y,aW,aX,z,V,aY,j int32
var aZ,W,a0,a1,a2,a3,a4,a5,A,a6,X,a7,Y,a8,a9,ba int32
Z=m.G0
f=Z-16
m.G0=f
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(f)+12)=0
aa= *_i32(a,uint32(l1)+4)
q=l0+aa
B=int32(*_u8(a,uint32(q)+8))
if B==12{goto l
}
k=q
o=B
m:D=o&255
if D==7{goto n
}
if D==10{goto o
}
b=k
r=o
p:H=r&255
if H!=8{goto q
}
g= *_i32(a,uint32(b))
af= *_i32(a,uint32(g))
I=1
*_i32(a,uint32(g))=af+I
J= *_i32(a,uint32(l1)+8)
ag= *_i32(a,uint32(J)+12)
if ag==I{goto r
}
K=0
s:L= *_i32(a,uint32(l1)+32)
s=l0+L
ah=int32(*_u8(a,uint32(s)+8))
switch ah{case 0:goto t
default:t=s
case 10:goto u
}
f:Fn12278(m,g,J+K,t,l1,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(g))
N=al-1
*_i32(a,uint32(g))=N
if N!=0{goto b
}
Fn13596(m,g)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
b:a5= *_i32(a,uint32(l1)+4)
A=l0+a5
a6=int32(*_u8(a,uint32(A)+9))
if a6==0{goto g
}
X= *_i32(a,uint32(A))
a7= *_i32(a,uint32(X))
Y=a7-1
*_i32(a,uint32(X))=Y
if Y!=0{goto g
}
a8= *_i32(a,uint32(A))
Fn13802(m,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
g:ba= *_i32(a,uint32(l0))
m.G0=f+16
return ba+56
l:C= *_i32(a,uint32(q))
ab=int32(*_u8(a,uint32(C)+8))
k=C
o=ab
goto m
d:a3=int32(*_u8(a,uint32(l1)+27))
if a3==0{goto b
}
a4= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+a4)+8)=1
goto b
c:i= *_i32(a,uint32(c))
az= *_i32(a,uint32(i))
if uint32(az)<2{goto v
}
Q=Fn13279(m,i)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=Q
aB=int32(*_u8(a,uint32(i)+4))
if aB&64!=0{u=Q
goto h
}
aC= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aC-1
aD= *_i32(a,uint32(c))
u=aD
h:aE= *_i32(a,uint32(l1)+8)
d=Fn12280(m,u,aE,l0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if d==0{goto d
}
R= *_i32(a,uint32(l1)+32)
S=l0+R
aG=int32(*_u8(a,uint32(S)+8))
if aG==0{goto w
}
l=S
x:aI=int32(*_u8(a,uint32(d)+9))
if aI==0{e=d
goto i
}
aJ=int32(*_u8(a,uint32(d)+8))
if aJ==10{goto y
}
w=d
z:aQ= *_i32(a,uint32(w))
*_i32(a,uint32(f)+12)=aQ
e=w
i:aR=int32(*_u8(a,uint32(l)+8))
if aR==10{goto A
}
p=l
B:x= *_i32(a,uint32(p))
aT= *_i32(a,uint32(p)+4)
U= *_i32(a,uint32(p)+8)
*_i32(a,uint32(e)+8)=U
*_i32(a,uint32(e)+4)=aT
*_i32(a,uint32(e))=x
if U&65280==0{n=e
goto j
}
aU= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aU+1
n=e
j:aV=int32(*_u8(a,uint32(l1)+27))
if aV==0{goto k
}
y= *_i32(a,uint32(n))
aW= *_i32(a,uint32(n)+4)
aX= *_i32(a,uint32(l1)+12)
z=l0+aX
V= *_i32(a,uint32(n)+8)
*_i32(a,uint32(z)+8)=V
*_i32(a,uint32(z)+4)=aW
*_i32(a,uint32(z))=y
if V&65280==0{goto k
}
aY= *_i32(a,uint32(y))
*_i32(a,uint32(y))=aY+1
k:j= *_i32(a,uint32(f)+12)
if j==0{goto b
}
aZ= *_i32(a,uint32(j))
W=aZ-1
*_i32(a,uint32(j))=W
if W==0{goto C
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
n:c=k
goto c
o:E= *_i32(a,uint32(k))
F=E+8
G=int32(*_u8(a,uint32(E)+16))
if G==7{c=F
goto c
}
b=F
r=G
goto p
D:if uint32(r&255)<=2{goto E
}
Fn12279(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto d
q:if H!=6{goto D
}
ac= *_i32(a,uint32(l1)+8)
ad= *_i32(a,uint32(l1)+32)
Fn12277(m,b,ac,l0+ad,l1,l0)
a=m.M
ae=m.ExcPending
if ae==0{goto b
}
a:return 0
r:K=16
goto s
u:aj= *_i32(a,uint32(s))
t=aj+8
goto f
t:Fn12090(m,L,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
t=28089048
goto f
E:if o&255!=10{goto e
}
O= *_i32(a,uint32(k))
an= *_i32(a,uint32(O)+24)
if an==0{goto e
}
ao=Fn12087(m,O)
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
P=aw-1
*_i32(a,uint32(h))=P
if P!=0{c=b
goto c
}
Fn13315(m,h)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto d
v:u=i
goto h
w:Fn12090(m,R,l0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
l=28089048
goto x
y:v= *_i32(a,uint32(d))
aK= *_i32(a,uint32(v)+24)
if aK!=0{goto F
}
T=v+8
aP=int32(*_u8(a,uint32(v)+17))
if aP==0{e=T
goto i
}
w=T
goto z
F:aL= *_i32(a,uint32(l0)+12)
aM= *_i32(a,uint32(aL)+4)
aN=Fn12092(m,d,l,8,int32(uint32(aM)>>31),f+12)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
n=aN
goto j
A:aS= *_i32(a,uint32(l))
p=aS+8
goto B
C:Fn13802(m,j)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
goto b
}
func Fn12327(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ao,ap,aq,f,ar,as,n,O,P,at,Q,b,c,R,au,av int32
var o,aw,p,ax,ay,h,az,v,aA,aB,d,w,aC,aD,aE,aF int32
var i,S,aG,T,aH,x,y,aI,U,z,V,q,r,W,aJ,aK int32
var X,A,Y,B,s,Z,aL,aM,aN,aO,aP,aQ,C,aR,aS,D int32
var aa,aT,E,aU,ab,aV,aW,aX,F,ac,G,aY,aZ,a0,g,a1 int32
var a2,H,a3,a4,a5,a6,a7,ad,a8,I,a9,l,ba,t,bb,J int32
var bc,bd,K,ae,be,j,bf,bg,bh,bi,bj,bk,bl,bm,e,bn int32
var af,ag,ah,bo,L,ai,bp,u,bq,aj,br,bs,N,bt,ak,bu int32
var al,bv,bw,k,bx,am,by,bz,bA,bB int32
var an,bC,bD,bE int64
_,_=aE,aO
ao=m.G0
ap=m.G4
if ao-ap<65536{goto o
}
aq=m.G0
f=aq-16
m.G0=f
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(f)+12)=0
ar= *_i32(a,uint32(l1)+32)
as= *_i32(a,uint32(l1)+4)
n=l0+as
O=int32(*_u8(a,uint32(n)+8))
if O!=8{goto p
}
Q=n
q:b=l0+ar
c= *_i32(a,uint32(Q))
R= *_i32(a,uint32(c)+16)
au= *_i32(a,uint32(l0)+40)
av= *_i32(a,uint32(l1)+16)
o=au+av
aw= *_i32(a,uint32(o))
if R!=aw{j=c
goto c
}
p= *_i32(a,uint32(o)+4)
if 16<=p{goto r
}
if p<0{goto s
}
if p&4==0{j=c
goto c
}
E= *_i32(a,uint32(o)+8)
aU= *_i32(a,uint32(E)+28)
if aU&33554431!=0{goto t
}
ab=0
u:aV= *_i32(a,uint32(E))
F=ab
ac=aV
v:G=c+ac
aY=int32(*_u8(a,uint32(G)+8))
if aY==0{j=c
goto c
}
if F==0{g=G
goto g
}
aZ=Fn12308(m,F,G,b,f+12,0,l0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
e=aZ
e:bn=int32(*_u8(a,uint32(l1)+27))
if bn==0{goto h
}
if e==0{goto h
}
af= *_i32(a,uint32(e)+8)
if af&65280==0{u=e
goto i
}
if af&255==10{goto w
}
L=e
x:ai= *_i32(a,uint32(L))
bp= *_i32(a,uint32(ai))
*_i32(a,uint32(ai))=bp+1
u=L
i:bE= *_i64(a,uint32(u))
bq= *_i32(a,uint32(l1)+12)
aj=l0+bq
br= *_i32(a,uint32(u)+8)
*_i32(a,uint32(aj)+8)=br
*_i64(a,uint32(aj))=bE
h:bs= *_i32(a,uint32(l1)+32)
N=l0+bs
bt=int32(*_u8(a,uint32(N)+9))
if bt==0{goto b
}
ak= *_i32(a,uint32(N))
bu= *_i32(a,uint32(ak))
al=bu-1
*_i32(a,uint32(ak))=al
if al!=0{goto b
}
bv= *_i32(a,uint32(N))
Fn13802(m,bv)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
b:k= *_i32(a,uint32(f)+12)
if k==0{goto d
}
bx= *_i32(a,uint32(k))
am=bx-1
*_i32(a,uint32(k))=am
if am==0{goto y
}
bz= *_i32(a,uint32(k)+4)
if bz&-1008!=0{goto d
}
Fn13207(m,k)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
d:bB= *_i32(a,uint32(l0))
m.G0=f+16
return bB+56
o:base.Wasm_trap_unreachable()
for{}
c:bf= *_i32(a,uint32(l1)+8)
bg= *_i32(a,uint32(bf))
bh= *_i32(a,uint32(l0)+40)
bi= *_i32(a,uint32(l1)+16)
bj= *_i32(a,uint32(j)+20)
bk= *_i32(a,uint32(bj)+24)
bl=m.T0[bk].(func(*base.Module,int32,int32,int32,int32)int32)(m,j,bg,b,bh+bi)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
e=bl
goto e
g:a1=int32(*_u8(a,uint32(g)+9))
if a1==0{l=g
goto j
}
a2=int32(*_u8(a,uint32(g)+8))
if a2==10{goto z
}
I=g
A:a9= *_i32(a,uint32(I))
*_i32(a,uint32(f)+12)=a9
l=I
j:bD= *_i64(a,uint32(b))
ba= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l)+8)=ba
*_i64(a,uint32(l))=bD
t=l
B:bb=int32(*_u8(a,uint32(l1)+27))
if bb==0{goto b
}
J= *_i32(a,uint32(t))
bc= *_i32(a,uint32(t)+4)
bd= *_i32(a,uint32(l1)+12)
K=l0+bd
ae= *_i32(a,uint32(t)+8)
*_i32(a,uint32(K)+8)=ae
*_i32(a,uint32(K)+4)=bc
*_i32(a,uint32(K))=J
if ae&65280==0{goto b
}
be= *_i32(a,uint32(J))
*_i32(a,uint32(J))=be+1
goto b
k:aW= *_i32(a,uint32(l1)+8)
Fn12307(m,n,aW,l1,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
e=28089048
goto e
p:if O!=10{goto k
}
P= *_i32(a,uint32(n))
at=int32(*_u8(a,uint32(P)+16))
if at!=8{goto k
}
Q=P+8
goto q
r:ax= *_i32(a,uint32(o)+8)
F=ax
ac=p
goto v
s:ay= *_i32(a,uint32(l1)+8)
h= *_i32(a,uint32(ay))
az= *_i32(a,uint32(c)+12)
if 1073741824<=uint32(az){goto C
}
d=c
w=R
D:aC= *_i32(a,uint32(w)+244)
if aC!=0{goto l
}
aD=int32(*_u8(a,uint32(w)+17))
if aD&128==0{goto l
}
aE=Fn13538(m,d)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
l:i= *_i32(a,uint32(d)+24)
if i!=0{goto E
}
F:Z= *_i32(a,uint32(d)+16)
aL= *_i32(a,uint32(Z)+244)
if aL!=0{j=d
goto c
}
aM=int32(*_u8(a,uint32(Z)+17))
if aM&128==0{j=d
goto c
}
aN= *_i32(a,uint32(d)+24)
aO=Fn13285(m,aN,h,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=int32(*_u8(a,uint32(l1)+27))
if aQ==0{goto b
}
C= *_i32(a,uint32(b))
aR= *_i32(a,uint32(b)+4)
aS= *_i32(a,uint32(l1)+12)
D=l0+aS
aa= *_i32(a,uint32(b)+8)
*_i32(a,uint32(D)+8)=aa
*_i32(a,uint32(D)+4)=aR
*_i32(a,uint32(D))=C
if aa&65280==0{goto b
}
aT= *_i32(a,uint32(C))
*_i32(a,uint32(C))=aT+1
goto b
C:v=Fn13494(m,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if v==0{e=28089048
goto e
}
aB= *_i32(a,uint32(v)+16)
d=v
w=aB
goto D
a:return 0
E:S= *_i32(a,uint32(i))
if 2<=uint32(S){goto G
}
x=i
H:y= *_i32(a,uint32(x)+16)
aI= *_i32(a,uint32(x)+12)
an= *_i64(a,uint32(h)+8)
U= *_i32(a,uint32(y+(aI|base.I32_wrap_i64(an))<<2))
if U== -1{goto I
}
z=U+y
V= *_i32(a,uint32(z)+24)
if V==h{B=z
goto m
}
q=z
r=V
J:bC= *_i64(a,uint32(q)+16)
if bC!=an{goto f
}
if r==0{goto f
}
W= *_i32(a,uint32(r)+16)
aJ= *_i32(a,uint32(h)+16)
if W!=aJ{goto f
}
aK=Fn37983(m,r+20,h+20,W)
a=m.M
if aK==0{B=q
goto m
}
f:X= *_i32(a,uint32(q)+12)
if X== -1{goto K
}
A=X+y
Y= *_i32(a,uint32(A)+24)
if Y!=h{q=A
r=Y
goto J
}
B=A
m:s=B
n:if s!=0{g=s
goto g
}
goto F
G:aG=int32(*_u8(a,uint32(i)+4))
if aG&64==0{goto L
}
M:T=Fn13279(m,i)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(d)+24)=T
x=T
goto H
L: *_i32(a,uint32(i))=S-1
goto M
I:s=0
goto n
K:s=0
goto n
t:ab=E
goto u
z:H= *_i32(a,uint32(g))
a3= *_i32(a,uint32(H)+24)
if a3!=0{goto N
}
ad=H+8
a8=int32(*_u8(a,uint32(H)+17))
if a8==0{l=ad
goto j
}
I=ad
goto A
N:a4= *_i32(a,uint32(l0)+12)
a5= *_i32(a,uint32(a4)+4)
a6=Fn12092(m,g,b,2,int32(uint32(a5)>>31),f+12)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
t=a6
goto B
w:ag= *_i32(a,uint32(e))
ah=ag+8
bo=int32(*_u8(a,uint32(ag)+17))
if bo==0{u=ah
goto i
}
L=ah
goto x
y:Fn13802(m,k)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto d
goto d
}
func Fn13357(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var al,bG,bH,bI,b,y,bJ,am,an,bK,ao,ap,t,z,bL,bM int32
var aq,c,l,bN,ar,as,at,A,B,au,bO,av,bP,aw,C,ax int32
var D,E,bQ,bR,ay,d,bS,az,aA,aB,F,G,aC,bT,aD,bU int32
var aE,H,aF,I,aG,aH,q,aI,bV,u,aJ,aK,aL,aM,bW,aN int32
var aO,aP,r,v,aQ,bX,bY,bZ,aR,e,n,b0,aS,aT,aU,J int32
var K,aV,b1,aW,b2,aX,L,aY,N,O,b3,b4,aZ,f,b5,a0 int32
var a1,a2,P,Q,a3,b6,a4,b7,a5,R,a6,S,a7,a8,g,a9 int32
var ba,b8,bb,bc,bd,be,bf,T,U,b9,bg,h,o,ca,bh,bi int32
var bj,V,W,bk,cb,bl,cc,bm,X,bn,Y,Z,cd,ce,bo,i int32
var cf,bp,bq,br,aa,ab,bs,cg,bt,ch,bu,ac,bv,ad,bw,ci int32
var j,k,cj,bx,ae,af,by,ck,bz,cl,bA,ag,bB,ah,cm,cn int32
var s,bC,ai,co,cp,cq,cr,cs,w,bD,p,x,bE,bF,ct,aj int32
var cu,cv,ak int64
al=0
bG=m.G0
bH=m.G4
if bG-bH<65536{goto E
}
bI=m.G0
b=bI-32
m.G0=b
y= *_i32(a,uint32(l3)+4)
if y&256!=0{goto F
}
aK=al
G:if y&4194304!=0{goto H
}
aN=l3
aO=l3+8
I:aP=int32(uint32(y)>>18)&2
r=aN
v=aK
J:aQ= *_i32(a,uint32(r)+4)
if aQ&524288!=0{goto K
}
if aQ&16777216==0{x=v
goto j
}
bZ= *(*int32)(unsafe.Add(a,_consts[78]))
aR= *_i32(a,uint32(bZ)+264)
e= *_i32(a,uint32(aR)+16)
n= *_i32(a,uint32(r))
b0= *_i32(a,uint32(n)+16)
if e!=b0{goto b
}
aS=20
aT=n+aS
aU=aR+aS
if aT==aU{goto L
}
if e==0{goto k
}
J=aT
K=aU
aV=e
M:b1=int32(*_u8(a,uint32(J)))
aW=int32(*_u8(a,uint32(b1)+uint32(_consts[50])))
b2=int32(*_u8(a,uint32(K)))
aX=int32(*_u8(a,uint32(b2)+uint32(_consts[50])))
if aW==aX{goto N
}
N=aW-aX
l:if N!=0{goto b
}
O= *_i32(a,uint32(l2)+8)
if O==0{goto b
}
b3=int32(*_u8(a,uint32(l2)+18))
if b3&2!=0{a7=O
goto m
}
g=O
c:ak= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+24)=ak
if base.I32_wrap_i64(int64(uint64(ak)>>32))&4194304!=0{goto O
}
bb=b+24
bc=b+32
P:bd=g+20
be=0
bf=be
T=bb
U=be
Q:b9= *(*int32)(unsafe.Add(a,_consts[78]))
bg= *_i32(a,uint32(b9)+264)
h= *_i32(a,uint32(bg)+16)
o= *_i32(a,uint32(T))
ca= *_i32(a,uint32(o)+16)
if h!=ca{goto d
}
bh=20
bi=o+bh
bj=bg+bh
if bi==bj{goto R
}
if h==0{goto n
}
V=bi
W=bj
bk=h
S:cb=int32(*_u8(a,uint32(V)))
bl=int32(*_u8(a,uint32(cb)+uint32(_consts[50])))
cc=int32(*_u8(a,uint32(W)))
bm=int32(*_u8(a,uint32(cc)+uint32(_consts[50])))
if bl==bm{goto T
}
Y=bl-bm
o:if Y!=0{goto d
}
Z= *_i32(a,uint32(l0)+8)
if Z==0{goto d
}
cd=int32(*_u8(a,uint32(l0)+18))
if cd&2!=0{bw=Z
goto p
}
j=Z
e:k= *_i32(a,uint32(g)+16)
cj= *_i32(a,uint32(j)+16)
if k!=cj{goto q
}
bx=j+20
if bx==bd{goto U
}
if k==0{goto r
}
ae=bx
af=bd
by=k
V:ck=int32(*_u8(a,uint32(ae)))
bz=int32(*_u8(a,uint32(ck)+uint32(_consts[50])))
cl=int32(*_u8(a,uint32(af)))
bA=int32(*_u8(a,uint32(cl)+uint32(_consts[50])))
if bz==bA{goto W
}
ah=bz-bA
s:if ah!=0{goto q
}
p=2
f:if aP^p==2{aj=p
goto t
}
x=base.B2i32(p== -1)|v
j:bE=r+8
if uint32(bE)<uint32(aO){r=bE
v=x
goto J
}
if x&1!=0{goto X
}
bF=aP
Y:aj=bF
t:m.G0=b+32
return aj
E:base.Wasm_trap_unreachable()
for{}
Z:Fn13385(m,aI,q)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
aj=2
goto t
F:bJ=int32(*_u8(a,uint32(l1)+6))
if bJ&64!=0{goto aa
}
ao=l1
ap=l1+8
ab:t=ao
z=al
ac:bL=int32(*_u8(a,uint32(t+7)))
if bL&1==0{u=z
goto u
}
bM= *(*int32)(unsafe.Add(a,_consts[78]))
aq= *_i32(a,uint32(bM)+264)
c= *_i32(a,uint32(aq)+16)
l= *_i32(a,uint32(t))
bN= *_i32(a,uint32(l)+16)
if c!=bN{goto g
}
ar=20
as=l+ar
at=aq+ar
if as==at{goto ad
}
if c==0{goto v
}
A=as
B=at
au=c
ae:bO=int32(*_u8(a,uint32(A)))
av=int32(*_u8(a,uint32(bO)+uint32(_consts[50])))
bP=int32(*_u8(a,uint32(B)))
aw=int32(*_u8(a,uint32(bP)+uint32(_consts[50])))
if av==aw{goto af
}
D=av-aw
w:if D!=0{goto g
}
E= *_i32(a,uint32(l0)+8)
if E==0{goto g
}
bQ=int32(*_u8(a,uint32(l0)+18))
if bQ&2!=0{aG=E
goto x
}
q=E
h:aI=Fn13355(m,l0,q,0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if aI!=0{goto Z
}
u=1
u:aJ=t+8
if uint32(aJ)<uint32(ap){t=aJ
z=u
goto ac
}
aK=u
goto G
aa:am= *_i32(a,uint32(l1))
an=am+4
bK= *_i32(a,uint32(am))
ao=an
ap=an+bK<<3
goto ab
x:aH= *_i32(a,uint32(aG)+4)
if aH==0{u=z
goto u
}
q=aH
goto h
g:bR= *(*int32)(unsafe.Add(a,_consts[78]))
ay= *_i32(a,uint32(bR)+260)
d= *_i32(a,uint32(ay)+16)
bS= *_i32(a,uint32(l)+16)
if d!=bS{q=l
goto h
}
az=20
aA=l+az
aB=ay+az
if aA==aB{goto ag
}
if d==0{goto y
}
F=aA
G=aB
aC=d
ah:bT=int32(*_u8(a,uint32(F)))
aD=int32(*_u8(a,uint32(bT)+uint32(_consts[50])))
bU=int32(*_u8(a,uint32(G)))
aE=int32(*_u8(a,uint32(bU)+uint32(_consts[50])))
if aD==aE{goto ai
}
I=aD-aE
z:if I!=0{q=l
goto h
}
aG=l0
goto x
ad:D=0
goto w
v:D=base.B2i32(uint32(c)<uint32(c))-base.B2i32(uint32(c)<uint32(c))
goto w
af:C=1
ax=au-C
if ax!=0{A=A+C
B=B+C
au=ax
goto ae
}
goto v
ag:I=0
goto z
y:I=base.B2i32(uint32(d)<uint32(d))-base.B2i32(uint32(d)<uint32(d))
goto z
ai:H=1
aF=aC-H
if aF!=0{F=F+H
G=G+H
aC=aF
goto ah
}
goto y
a:return 0
H:aL= *_i32(a,uint32(l3))
aM=aL+4
bW= *_i32(a,uint32(aL))
aN=aM
aO=aM+bW<<3
goto I
K:cu= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+16)=cu
cv= *_i64(a,uint32(r))
*_i64(a,uint32(b)+8)=cv
bX=Fn13357(m,l0,b+16,l2,b+8)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
p=bX
goto f
m:a8= *_i32(a,uint32(a7)+4)
if a8==0{x=v
goto j
}
g=a8
goto c
b:b4= *(*int32)(unsafe.Add(a,_consts[78]))
aZ= *_i32(a,uint32(b4)+260)
f= *_i32(a,uint32(aZ)+16)
b5= *_i32(a,uint32(n)+16)
if f!=b5{g=n
goto c
}
a0=20
a1=n+a0
a2=aZ+a0
if a1==a2{goto aj
}
if f==0{goto A
}
P=a1
Q=a2
a3=f
ak:b6=int32(*_u8(a,uint32(P)))
a4=int32(*_u8(a,uint32(b6)+uint32(_consts[50])))
b7=int32(*_u8(a,uint32(Q)))
a5=int32(*_u8(a,uint32(b7)+uint32(_consts[50])))
if a4==a5{goto al
}
S=a4-a5
B:if S!=0{g=n
goto c
}
a7=l2
goto m
L:N=0
goto l
k:N=base.B2i32(uint32(e)<uint32(e))-base.B2i32(uint32(e)<uint32(e))
goto l
N:L=1
aY=aV-L
if aY!=0{J=J+L
K=K+L
aV=aY
goto M
}
goto k
aj:S=0
goto B
A:S=base.B2i32(uint32(f)<uint32(f))-base.B2i32(uint32(f)<uint32(f))
goto B
al:R=1
a6=a3-R
if a6!=0{P=P+R
Q=Q+R
a3=a6
goto ak
}
goto A
O:a9=base.I32_wrap_i64(ak)
ba=a9+4
b8= *_i32(a,uint32(a9))
bb=ba
bc=ba+b8<<3
goto P
am:p=0-w&1
goto f
p:ci= *_i32(a,uint32(bw)+4)
j=ci
goto e
d:ce= *(*int32)(unsafe.Add(a,_consts[78]))
bo= *_i32(a,uint32(ce)+260)
i= *_i32(a,uint32(bo)+16)
cf= *_i32(a,uint32(o)+16)
if i!=cf{j=o
goto e
}
bp=20
bq=o+bp
br=bo+bp
if bq==br{goto an
}
if i==0{goto C
}
aa=bq
ab=br
bs=i
ao:cg=int32(*_u8(a,uint32(aa)))
bt=int32(*_u8(a,uint32(cg)+uint32(_consts[50])))
ch=int32(*_u8(a,uint32(ab)))
bu=int32(*_u8(a,uint32(ch)+uint32(_consts[50])))
if bt==bu{goto ap
}
ad=bt-bu
D:if ad!=0{j=o
goto e
}
bw=l0
goto p
R:Y=0
goto o
n:Y=base.B2i32(uint32(h)<uint32(h))-base.B2i32(uint32(h)<uint32(h))
goto o
T:X=1
bn=bk-X
if bn!=0{V=V+X
W=W+X
bk=bn
goto S
}
goto n
an:ad=0
goto D
C:ad=base.B2i32(uint32(i)<uint32(i))-base.B2i32(uint32(i)<uint32(i))
goto D
ap:ac=1
bv=bs-ac
if bv!=0{aa=aa+ac
ab=ab+ac
bs=bv
goto ao
}
goto C
q:if U==0{goto aq
}
s=U
ar:bC=1
ai=Fn13355(m,l0,j,0)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if ai==0{w=bC
goto i
}
if s==0{w=bC
goto i
}
cp=Fn13356(m,ai,s)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if cp==0{w=bf
goto i
}
Fn13385(m,ai,j)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
Fn13385(m,s,g)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
p=2
goto f
U:ah=0
goto s
r:ah=base.B2i32(uint32(k)<uint32(k))-base.B2i32(uint32(k)<uint32(k))
goto s
W:ag=1
bB=by-ag
if bB!=0{ae=ae+ag
af=af+ag
by=bB
goto V
}
goto r
aq:cm=Fn13355(m,l2,g,0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
s=cm
goto ar
i:bD=T+8
if uint32(bD)<uint32(bc){bf=w
T=bD
U=s
goto Q
}
goto am
X:bF= -1
goto Y
}
func Fn14467(m*base.Module,l0 int32)int32{a:=m.M
var T,U,k,V,l,v,n,W,w,x,X,Y,Z,y,z,A int32
var aa,ab,B,o,ac,ad,C,D,d,ae,E,af,F,ag,p,ah int32
var ai,G,H,aj,I,ak,al,J,am,e,an,q,ao,r,g,K int32
var h,ap,aq,s,ar,b,f,L,as,N,O,at,c,P,t,Q int32
var R,i,au,av,u,aw,j,S int32
var ax int64
T= *_i32(a,uint32(l0)+4)
if T!=0{goto l
}
B=int32(*_u16(a,uint32(l0)+284))
o=(B+1)&63
*_u16(a,uint32(l0)+284)=uint16(o)
ac=int32(*_u16(a,uint32(l0)+286))
if ac==o{goto m
}
n:C= *_i32(a,uint32(l0)+288)
*_i32(a,uint32(l0+o<<2)+28)=C
D= *_i32(a,uint32(l0)+24)
if 0<D{goto o
}
c:d=Fn14468(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
switch d+1{case 0,28:j=d
goto d
default:case 10:goto p
case 11:goto q
case 14:goto r
}
if uint32(d)<32{goto c
}
e= *_i32(a,uint32(l0)+296)
if 3<=uint32(e-9){goto s
}
if base.B2i32(uint32(d)<1114112)==0{goto t
}
if base.B2i32(d&-1024==55296)==0{s=d
goto g
}
q=Fn14468(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if q== -1{j= -1
goto d
}
r=0
if base.B2i32(q&-1024==56320)==0{h=r
goto e
}
g=q+d<<10-56613888
K=65534
if g==0{h=r
goto e
}
if base.B2i32(g&K!=K)&base.B2i32(65535<uint32(g))!=0{s=g
goto g
}
h=r
e:ap= *_i32(a,uint32(l0)+320)
Fn14613(m,ap,588,h,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
s=0
g:ar= *_i32(a,uint32(l0)+296)
b=s
f=ar
h:switch f-2{case 0:goto u
default:c=b
case 4:goto v
case 6:goto w
}
b:if c&-32!=128{goto x
}
P=f& -2
t= *_i32(a,uint32(l0)+320)
Q= *_i32(a,uint32(t)+68)
if Q!=0{goto y
}
z:if f==6{goto A
}
R=23816560
B:i= *_i32(a,uint32(c<<2+R-512))
if P!=6{goto i
}
if i!=0{goto i
}
Fn14613(m,t,655,c,1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto c
o:S=1
*_i32(a,uint32(l0)+24)=D-S
*_i32(a,uint32(l0)+288)=C+S
return 32
d:return j
l:U= *_i32(a,uint32(l0)+16)
k=U-1
*_i32(a,uint32(l0)+16)=k
V= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(V+k<<2))
if k==0{goto C
}
D:v=10
if l==v{goto E
}
Z= *_i32(a,uint32(l0)+288)
y=1
*_i32(a,uint32(l0)+288)=Z+y
z=int32(*_u16(a,uint32(l0)+284))
A=(z+y)&63
*_u16(a,uint32(l0)+284)=uint16(A)
aa=int32(*_u16(a,uint32(l0)+286))
if aa!=A{goto F
}
ab=(z+2)&63
*_u16(a,uint32(l0)+286)=uint16(ab)
return l
C: *_i32(a,uint32(l0)+4)=0
goto D
E:n=1
*_i32(a,uint32(l0)+288)=n
W= *_i32(a,uint32(l0)+292)
*_i32(a,uint32(l0)+292)=W+n
w=int32(*_u16(a,uint32(l0)+284))
x=(w+n)&63
*_u16(a,uint32(l0)+284)=uint16(x)
X=int32(*_u16(a,uint32(l0)+286))
if x!=X{j=v
goto d
}
Y=(w+2)&63
*_u16(a,uint32(l0)+286)=uint16(Y)
return 10
F:return l
m:ad=(B+2)&63
*_u16(a,uint32(l0)+286)=uint16(ad)
goto n
G:aw= *_i32(a,uint32(l0)+288)
*_i32(a,uint32(l0)+288)=aw+1
j=u
goto d
a:return 0
r:I=Fn14468(m,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if I!=10{goto H
}
I:J=1
*_i32(a,uint32(l0)+288)=J
am= *_i32(a,uint32(l0)+292)
*_i32(a,uint32(l0)+292)=am+J
return 10
p:F= *_i32(a,uint32(l0)+320)
ag= *_i32(a,uint32(F)+244)
if ag==0{goto J
}
H=9
K:aj= *_i32(a,uint32(l0)+288)
*_i32(a,uint32(l0)+288)=aj+1
return H
q:E=1
*_i32(a,uint32(l0)+288)=E
af= *_i32(a,uint32(l0)+292)
*_i32(a,uint32(l0)+292)=af+E
return 10
J:p= *_i32(a,uint32(F)+404)
if p!=0{goto L
}
G=0
M: *_i32(a,uint32(l0)+24)=G
H=32
goto K
L:ah= *_i32(a,uint32(l0)+288)
ai=base.I32_rem_u_s(ah-1,p)
G=p+(ai^ -1)
goto M
H:Fn14469(m,I,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto I
s:if 13<uint32(e){b=d
f=e
goto h
}
if int32(1)<<(uint(e)%32)&12337==0{b=d
f=e
goto h
}
an= *_i32(a,uint32(l0)+288)
*_i32(a,uint32(l0)+288)=an+1
return d
t:h=d
goto e
f:goto G
u:if 26<uint32(b-164){c=b
goto b
}
N=b+92
O=N&255
if 27<=uint32(O){c=b
goto b
}
if int32(base.Ui32(int32(118554645))>>(uint(O)%32))&1==0{c=b
goto b
}
at=int32(*_u16(a,uint32(N&255<<1)+uint32(_consts[88])))
u=at
goto f
j:as= *_i32(a,uint32(L+b<<2-512))
c=as
goto b
w:if b&-128!=128{c=b
goto b
}
L=23817376
goto j
v:if b&-128!=128{c=b
goto b
}
L=23816688
goto j
x:if c==0{goto c
}
u=c
goto f
y:ax= *_i64(a,uint32(l0)+288)
*_i64(a,uint32(Q))=base.I64_rotl(ax,int64(32))
goto z
A:R=23816688
goto B
i:if P!=6{goto N
}
k:if i==0{goto c
}
u=i
goto f
N:Fn14613(m,t,586,c,base.B2i32(i==0))
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto k
goto k
}
func Fn14939(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var bp,G,y,bq,br,z,ah,ai,S,H,aj,bs,bt,bu,bv,T int32
var j,k,ak,al,U,V,am,an,ao,ap,W,aq,X,I,ar,as int32
var at,au,b,J,A,K,B,C,L,av,e,aw,c,ax,ay,az int32
var aA,N,aB,Y,aC,aD,aE,l,aF,O,aG,aH,aI,aJ,n,aK int32
var aL,aM,aN,aO,D,o,bw,bx,aP,Z,p,by,bz,aQ,f,P int32
var aR,aS,aT,aU,aV,q,aW,aX,aY,aZ,a0,E,r,bA,bB,a1 int32
var aa,s,bC,bD,a2,ab,a3,a4,a5,a6,F,t,bE,bF,a7,ac int32
var u,bG,bH,a8,ad,a9,d,ba,bb,bc,bI,g,h,bd,ae,bJ int32
var bK,be,bf,bg,Q,R,bh,bi,bj,v,i,w,x,bk,bl,bm int32
var af,ag,bn,bo int32
var bL,bM,bN,bO int64
_=bI
bp=m.G0
G=bp-16
m.G0=G
y= *_i32(a,uint32(l0)+192)
bq= *_i32(a,uint32(l0)+92)
switch l4-5{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
default:}
br= *_i32(a,uint32(l1))
z=int32(uint32(br*-1640531535)>>(uint(32-y)%32))
b:ah=bq+z<<2
ai= *_i32(a,uint32(ah))
S= *_i32(a,uint32(l0)+8)
H= *_i32(a,uint32(l0)+12)
aj= *_i32(a,uint32(l0)+100)
bs= *_i32(a,uint32(l0)+188)
bt= *_i32(a,uint32(l0)+196)
bu= *_i32(a,uint32(l0)+24)
bv= *_i32(a,uint32(l0)+184)
T= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(l0)+4)
k=l1-j
*_i32(a,uint32(ah))=k
ak= -1
al=1
U=int32(int64(ak<<(uint(bs-al)%32))^int64(ak))
V=aj+k&U<<3
am=V+4
an=k+9
ao=al<<(uint(bv)%32)
if uint32(ao)<uint32(l3-T){goto p
}
ap=T
q:if bu!=0{goto r
}
W=ap
s:if uint32(ai)<uint32(W){goto t
}
aq=k-U
if uint32(aq)<=uint32(k){goto u
}
X=0
v:I=j+H
ar=H+S
as=4
at=1
au=l2-3
b=ai
J=an
A=8
K=0
B=V
C=am
L=0
av=at<<(uint(bt)%32)
w:if uint32(L)<uint32(K){goto x
}
e=K
y:aw=b+e
c=l1+e
if uint32(aw)<uint32(H){goto z
}
ax=0
A:if ax==0{goto B
}
l=b+S+e
aF=c+(ar-l)
if uint32(aF)<uint32(l2){goto C
}
O=l2
D:aG=O-3
if uint32(c)<uint32(aG){goto E
}
D=l
o=c
F:if uint32(O-1)<=uint32(o){Z=D
p=o
goto e
}
bw=int32(*_u16(a,uint32(D)))
bx=int32(*_u16(a,uint32(o)))
if bw!=bx{Z=D
p=o
goto e
}
aP=2
Z=D+aP
p=o+aP
e:if uint32(p)<uint32(O){goto G
}
aQ=p
H:f=aQ-c
f:if ar==f+l{goto I
}
a3=f
J:a4=a3+e
a5=a4+b
if uint32(a5)<uint32(H){goto K
}
a6=j
L:d=a4
ba=a5
bb=a6
M:if uint32(J-b)<uint32(d){goto N
}
bc=J
O:bI=base.B2i32(uint32(A)<uint32(d))
if uint32(A)<uint32(d){goto P
}
g=J
Q:if uint32(A)<uint32(d){goto R
}
h=A
S:bd=d+l1
if bd==l2{v=g
i=h
w=B
x=C
goto a
}
ae=aj+b&U<<3
bJ=int32(*_u8(a,uint32(bb+b+d)))
bK=int32(*_u8(a,uint32(bd)))
if uint32(bJ)<uint32(bK){goto T
}
*_i32(a,uint32(C))=b
if uint32(X)<uint32(b){goto U
}
v=g
i=h
w=B
x=G+12
a:bk=0
*_i32(a,uint32(x))=bk
*_i32(a,uint32(w))=bk
m.G0=G+16
bl=192
bm=i-384
if uint32(bl)<=uint32(bm){goto V
}
af=bm
W:ag=v-k-8
if uint32(ag)<uint32(af){goto X
}
bn=ag
Y:if 384<uint32(i){goto Z
}
bo=ag
aa:return bo
o:bO= *_i64(a,uint32(l1))
z=base.I32_wrap_i64(int64(uint64(bO*-3523014627327384477)>>(uint(base.I64_extend_i32_u(64-y))%64)))
goto b
n:bN= *_i64(a,uint32(l1))
z=base.I32_wrap_i64(int64(uint64(bN*-3523014627193167104)>>(uint(base.I64_extend_i32_u(64-y))%64)))
goto b
m:bM= *_i64(a,uint32(l1))
z=base.I32_wrap_i64(int64(uint64(bM*-3523014627193847808)>>(uint(base.I64_extend_i32_u(64-y))%64)))
goto b
l:bL= *_i64(a,uint32(l1))
z=base.I32_wrap_i64(int64(uint64(bL*-3523014627271114752)>>(uint(base.I64_extend_i32_u(64-y))%64)))
goto b
p:ap=l3-ao
goto q
r:W=T
goto s
t:v=an
i=8
w=V
x=am
goto a
u:X=aq
goto v
ab:v=g
i=h
w=Q
x=R
goto a
x:e=L
goto y
c:a9=ad+e
d=a9
ba=a9+b
bb=j
goto M
g:if uint32(l2-at)<=uint32(t){ac=F
u=t
goto h
}
bE=int32(*_u16(a,uint32(F)))
bF=int32(*_u16(a,uint32(t)))
if bE!=bF{ac=F
u=t
goto h
}
a7=2
ac=F+a7
u=t+a7
h:if uint32(u)<uint32(l2){goto ac
}
a8=u
ad:ad=a8-c
goto c
ae:ad=int32(uint32(base.I32_ctz(aA^az))>>3)
goto c
z:ax=l5
goto A
B:ay=b+j+e
if uint32(au)<=uint32(c){goto af
}
az= *_i32(a,uint32(ay))
aA= *_i32(a,uint32(c))
if az!=aA{goto ae
}
N=0
ag:aB=N+(aw+(j+as))
Y=N+(e+(l1+as))
if uint32(au)<=uint32(Y){F=aB
t=Y
goto g
}
aC=N+4
aD= *_i32(a,uint32(aB))
aE= *_i32(a,uint32(Y))
if aD==aE{N=aC
goto ag
}
ad=int32(uint32(base.I32_ctz(aD^aE))>>3)+aC
goto c
af:F=ay
t=c
goto g
ah:f=int32(uint32(base.I32_ctz(aH^aI))>>3)
goto f
C:O=aF
goto D
E:aH= *_i32(a,uint32(l))
aI= *_i32(a,uint32(c))
if aH!=aI{goto ah
}
aJ=4
n=0
ai:aK=n+(c+aJ)
if uint32(aG)<=uint32(aK){goto aj
}
aL=n+4
aM= *_i32(a,uint32(n+(l+aJ)))
aN= *_i32(a,uint32(aK))
if aM==aN{n=aL
goto ai
}
f=int32(uint32(base.I32_ctz(aN^aM))>>3)+aL
goto f
aj:aO=4
D=l+n+aO
o=c+n+aO
goto F
G:by=int32(*_u8(a,uint32(Z)))
bz=int32(*_u8(a,uint32(p)))
aQ=p+base.B2i32(by==bz)
goto H
I:P=c+f
aR=l2-3
if uint32(aR)<=uint32(P){goto ak
}
aS= *_i32(a,uint32(I))
aT= *_i32(a,uint32(P))
if aS!=aT{goto al
}
aU=4
aV=c+f
q=0
am:aW=aV+aU+q
if uint32(aR)<=uint32(aW){goto an
}
aX=q+4
aY= *_i32(a,uint32(q+(I+aU)))
aZ= *_i32(a,uint32(aW))
if aY==aZ{q=aX
goto am
}
ab=int32(uint32(base.I32_ctz(aY^aZ))>>3)+aX
i:a3=ab+f
goto J
al:ab=int32(uint32(base.I32_ctz(aS^aT))>>3)
goto i
d:if uint32(s)<uint32(l2){goto ao
}
a2=s
ap:ab=a2-P
goto i
j:if uint32(l2-1)<=uint32(r){aa=E
s=r
goto d
}
bA=int32(*_u16(a,uint32(E)))
bB=int32(*_u16(a,uint32(r)))
if bA!=bB{aa=E
s=r
goto d
}
a1=2
aa=E+a1
s=r+a1
goto d
ak:E=I
r=P
goto j
an:a0=4
E=I+q+a0
r=aV+q+a0
goto j
ao:bC=int32(*_u8(a,uint32(aa)))
bD=int32(*_u8(a,uint32(s)))
a2=s+base.B2i32(bC==bD)
goto ap
K:a6=S
goto L
ac:bG=int32(*_u8(a,uint32(ac)))
bH=int32(*_u8(a,uint32(u)))
a8=u+base.B2i32(bG==bH)
goto ad
N:bc=ba
goto O
P:g=bc
goto Q
R:h=d
goto S
k:bi=av-1
if bi==0{v=g
i=h
w=Q
x=R
goto a
}
bj= *_i32(a,uint32(bf))
if uint32(W)<=uint32(bj){b=bj
J=g
A=h
K=bg
B=Q
C=R
L=bh
av=bi
goto w
}
goto ab
aq:be=ae+4
bf=be
bg=K
Q=be
R=C
bh=d
goto k
T: *_i32(a,uint32(B))=b
if uint32(X)<uint32(b){goto aq
}
v=g
i=h
w=G+12
x=C
goto a
U:bf=ae
bg=d
Q=B
R=ae
bh=L
goto k
V:af=bl
goto W
X:bn=af
goto Y
Z:bo=bn
goto aa
}
func Fn15197(m*base.Module,l0 int32)int32{a:=m.M
var O,ak,i,c,d,al,am,an,P,ao,ap,aq,ar,as,j,at int32
var au,av,aw,ax,ay,p,Q,R,az,f,q,y,S,aA,z,aB int32
var aC,aD,aE,aF,u,k,aG,e,v,A,aH,B,T,aI,U,aJ int32
var aK,aL,aM,aN,l,aO,aP,aQ,aR,aS,aT,r,V,C,aU,n int32
var W,D,X,E,aV,aW,aX,aY,aZ,w,x,a0,Y,Z,aa,F int32
var a1,G,H,a2,I,a3,ab,ac,a4,s,J,K,ad,a5,ae,af int32
var a6,a7,a8,a9,ag,ba,ah,bb,bc,g,t,ai,bd,aj,be,b int32
var L,bf,h,N,bg,o int32
_,_,_,_,_,_,_=aq,aw,aD,aL,aR,aX,a8
O=0
ak=m.G0
i=ak-32
m.G0=i
c= *_i32(a,uint32(l0)+36)
d= *_i32(a,uint32(c)+16)
al=int32(*_u8(a,uint32(d)))
if al!=38{goto i
}
am=int32(*_u8(a,uint32(d)+1))
if am==35{goto n
}
ae=1
af=d+ae
*_i32(a,uint32(c)+16)=af
a6= *_i32(a,uint32(c)+32)
*_i32(a,uint32(c)+32)=a6+ae
a7=int32(*_u8(a,uint32(af)))
if a7!=0{goto i
}
a8=Fn15280(m,l0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
i:ag=0
Fn15278(m,l0,8,ag)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
h=ag
d: *_i32(a,uint32(i)+16)=h
N=0
Fn15275(m,l0,1,9,3,N,N,N,h,9771511,i+16)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
o=h
b:m.G0=i+32
return o
f:if 1114112<=b{goto o
}
if b<=255{goto p
}
if uint32(b-65536)<4294957056{o=b
goto b
}
if uint32(b-57344)<8190{o=b
goto b
}
h=b
goto d
e:ai= *_i32(a,uint32(g)+16)
bd=int32(*_u8(a,uint32(ai)))
if bd!=59{b=t
goto f
}
aj=1
*_i32(a,uint32(g)+16)=ai+aj
be= *_i32(a,uint32(g)+32)
*_i32(a,uint32(g)+32)=be+aj
b=t
goto f
c:ah=0
Fn15278(m,l0,6,ah)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(l0)+36)
g=bc
t=ah
goto e
n:an=int32(*_u8(a,uint32(d)+2))
if an==120{goto q
}
U=2
*_i32(a,uint32(c)+16)=d+U
aJ= *_i32(a,uint32(c)+32)
*_i32(a,uint32(c)+32)=aJ+U
aK=int32(*_u8(a,uint32(d)+2))
if aK==0{goto r
}
l=c
s:aO=int32(*_u8(a,uint32(l)+52))
if aO&64!=0{r=l
goto j
}
aP= *_i32(a,uint32(l)+20)
aQ= *_i32(a,uint32(l)+16)
if 249<aP-aQ{r=l
goto j
}
aR=Fn15280(m,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(l0)+36)
r=aT
j:V=0
C= *_i32(a,uint32(r)+16)
aU=int32(*_u8(a,uint32(C)))
if aU==59{s=r
J=V
K=C
goto k
}
n=r
W=V
D=O
X=C
t:if D<21{goto u
}
E=0
aV=int32(*_u8(a,uint32(n)+52))
if aV&64!=0{w=n
x=E
goto g
}
aW= *_i32(a,uint32(n)+20)
if 249<aW-X{w=n
x=E
goto g
}
aX=Fn15280(m,l0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(l0)+36)
w=aZ
x=E
g:a0= *_i32(a,uint32(w)+16)
Y=int32(*_u8(a,uint32(a0)))
if uint32((Y-48)&255)<=9{goto v
}
I=0
Fn15278(m,l0,7,I)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
ab= *_i32(a,uint32(l0)+36)
ac= *_i32(a,uint32(ab)+16)
a4=int32(*_u8(a,uint32(ac)))
if a4!=59{h=I
goto d
}
s=ab
J=I
K=ac
k:ad=1
*_i32(a,uint32(s)+16)=K+ad
a5= *_i32(a,uint32(s)+32)
*_i32(a,uint32(s)+32)=a5+ad
b=J
goto f
q:P=3
*_i32(a,uint32(c)+16)=d+P
ao= *_i32(a,uint32(c)+32)
*_i32(a,uint32(c)+32)=ao+P
ap=int32(*_u8(a,uint32(d)+3))
if ap==0{goto w
}
j=c
x:at=int32(*_u8(a,uint32(j)+52))
if at&64!=0{p=j
goto l
}
au= *_i32(a,uint32(j)+20)
av= *_i32(a,uint32(j)+16)
if 249<au-av{p=j
goto l
}
aw=Fn15280(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l0)+36)
p=ay
l:Q=0
R= *_i32(a,uint32(p)+16)
az=int32(*_u8(a,uint32(R)))
if az==59{g=p
t=Q
goto e
}
f=p
q=Q
y=O
S=R
y:aA= *_i32(a,uint32(l0)+212)
if 1<aA{g=f
t=q
goto e
}
if y<21{goto z
}
z=0
aB=int32(*_u8(a,uint32(f)+52))
if aB&64!=0{u=f
k=z
goto h
}
aC= *_i32(a,uint32(f)+20)
if 249<aC-S{u=f
k=z
goto h
}
aD=Fn15280(m,l0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l0)+36)
u=aF
k=z
h:aG= *_i32(a,uint32(u)+16)
e=int32(*_u8(a,uint32(aG)))
if uint32((e-48)&255)<=9{goto A
}
if 97<=uint32(e){goto B
}
if uint32(e)<65{goto c
}
if 70<uint32(e){goto c
}
if 19<k{goto c
}
v=q<<4+e-55
m:if 1114112<=v{goto C
}
A=v
D:Fn15283(m,l0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
B= *_i32(a,uint32(l0)+36)
T= *_i32(a,uint32(B)+16)
aI=int32(*_u8(a,uint32(T)))
if aI!=59{f=B
q=A
y=k+1
S=T
goto y
}
g=B
t=A
goto e
w:aq=Fn15280(m,l0)
a=m.M
ar=m.ExcPending
if ar==0{as= *_i32(a,uint32(l0)+36)
j=as
goto x
}
a:return 0
z:u=f
k=y+1
goto h
A:v=e+q<<4-48
goto m
B:if 102<uint32(e){goto c
}
if 19<k{goto c
}
v=q<<4+e-87
goto m
C:A=1114112
goto D
r:aL=Fn15280(m,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(l0)+36)
l=aN
goto s
u:w=n
x=D+1
goto g
v:Z=1114112
aa=W*10+Y-48
if Z<=aa{goto E
}
F=aa
F:Fn15283(m,l0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
G= *_i32(a,uint32(l0)+36)
H= *_i32(a,uint32(G)+16)
a2=int32(*_u8(a,uint32(H)))
if a2!=59{n=G
W=F
D=x+1
X=H
goto t
}
s=G
J=F
K=H
goto k
E:F=Z
goto F
o: *_i32(a,uint32(i))=b
L=0
Fn15275(m,l0,1,9,3,L,L,L,b,9732092,i)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
o=65533
goto b
p:if 31<b{o=b
goto b
}
if 13<uint32(b){h=b
goto d
}
if int32(1)<<(uint(b)%32)&9728==0{h=b
goto d
}
o=b
goto b
}
func Fn18031(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var S,T,s,b,U,t,k,l,V,W,n,X,Y,Z,aa,h int32
var ab,u,ac,ad,v,w,i,ae,f,af,x,y,ag,ah,ai,aj int32
var ak,al,am,an,o,ao,d,e,ap,aq,ar,z,A,as,at,au int32
var av,aw,ax,ay,B,az,C,D,aA,aB,aC,p,aD,E,F,G int32
var aE,aF,aG,aH,aI,j,H,I,aJ,aK,aL,J,aM,aN,aO,aP int32
var q,aQ,aR,aS,aT,K,aU,aV,L,aW,aX,N,O,aY,aZ,a0 int32
var P,a1,a2,a3,a4,r,a5,a6,a7,a8,Q,a9,ba,R,bb,bc int32
var c int32
var g int64
_=Z
S=m.G0
T=m.G4
if S-T<65536{goto j
}
s=m.G0
b=s+ -64
m.G0=b
if l4== -1{goto k
}
t=base.B2i32(l4!=0)
*_i32(a,uint32(l0)+4)=t
k=t
l:l= *_i32(a,uint32(l0))
if l1==0{goto m
}
if l!=0{goto n
}
o:h=l1
p:ab= *_i32(a,uint32(h)+36)
if ab!=0{d=h
goto e
}
u= *_i32(a,uint32(h))
if u!=0{goto q
}
v=9260975
r:w=0
i=Fn18051(m,w,2,v,9844351,11327,11328,11329)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if i==0{c=w
goto b
}
f= *_i32(a,uint32(l0)+148)
if f==0{goto c
}
af= *_i32(a,uint32(f)+20)
if af!=0{goto c
}
x= *_i32(a,uint32(f)+40)
y=1
*_i32(a,uint32(f)+40)=x-y
if y<x{goto c
}
ag= *_i32(a,uint32(f)+28)
Fn18829(m,ag,9133085,1569)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(f)+36)
Fn18963(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn18829(m,f,9133085,1572)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c: *_i32(a,uint32(l0)+148)=i
al= *_i32(a,uint32(i)+36)
if al!=0{d=i
goto e
}
Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9133085,127,8801917)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
o=0
Fn17930(m,6,134,o,o)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c=o
b:m.G0=b- -64
return c
j:base.Wasm_trap_unreachable()
for{}
k:U= *_i32(a,uint32(l0)+4)
k=U
goto l
m:if l!=0{h=l
goto p
}
Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9133085,90,8801917)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
n=0
Fn17930(m,6,131,n,n)
a=m.M
X=m.ExcPending
if X==0{c=n
goto b
}
a:return 0
n:Y= *_i32(a,uint32(l0)+92)
Z=Fn18027(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l0)+92)=Y
*_i32(a,uint32(l0)+4)=k
goto o
e:e= *_i32(a,uint32(l0)+148)
if e!=d{goto s
}
t: *_i32(a,uint32(l0))=d
ax= *_i32(a,uint32(l0)+144)
if ax!=0{goto f
}
ay= *_i32(a,uint32(d)+44)
B= *_i32(a,uint32(d)+36)
if B==0{goto u
}
az= *_i32(a,uint32(B)+108)
C=az
v:D=m.T0[ay].(func(*base.Module,int32)int32)(m,C)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(l0)+144)=D
if D!=0{goto f
}
Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9133085,151,8801917)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
p=0
Fn17930(m,6,134,p,p)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c=p
goto b
q:ac=Fn19057(m,u)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
v=ac
goto r
s:ap= *_i32(a,uint32(d)+20)
if ap==0{goto w
}
x:if e==0{goto d
}
ar= *_i32(a,uint32(e)+20)
if ar!=0{goto d
}
z= *_i32(a,uint32(e)+40)
A=1
*_i32(a,uint32(e)+40)=z-A
if A<z{goto d
}
as= *_i32(a,uint32(e)+28)
Fn18829(m,as,9133085,1569)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(e)+36)
Fn18963(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn18829(m,e,9133085,1572)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d: *_i32(a,uint32(l0)+148)=d
goto t
w:aq= *_i32(a,uint32(d)+40)
*_i32(a,uint32(d)+40)=aq+1
goto x
f:E= *_i32(a,uint32(l0)+92)
if E&256==0{goto g
}
g=0
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
*_i32(a,uint32(l0)+92)=E
F=0
*_i32(a,uint32(b)+60)=F
G= *_i32(a,uint32(l0))
if G!=0{goto y
}
z: *_i64(a,uint32(b)+12)= -4294967292
*_i32(a,uint32(b)+8)=s+ -4
*_i32(a,uint32(b)+4)=2
*_i32(a,uint32(b))=8859218
aF= *_i32(a,uint32(l0))
aG= *_i32(a,uint32(l0)+144)
aH=Fn18394(m,aF,aG,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{c=F
goto b
}
g:j= *_i32(a,uint32(l0))
if k!=0{goto A
}
N= *_i32(a,uint32(j)+52)
if N==0{goto B
}
a6= *_i32(a,uint32(l0)+144)
if l2!=0{goto C
}
Q=0
D:if l3!=0{goto E
}
R=0
F:bb=m.T0[N].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,a6,l2,Q,l3,R,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
c=bb
goto b
u:C=0
goto v
y:aE= *_i32(a,uint32(G)+36)
if aE==0{goto g
}
goto z
A:H= *_i32(a,uint32(j)+48)
if H==0{goto G
}
aR= *_i32(a,uint32(l0)+144)
if l2!=0{goto H
}
K=0
I:if l3!=0{goto J
}
L=0
K:aW=m.T0[H].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,aR,l2,K,l3,L,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
c=aW
goto b
G:if l2!=0{goto h
}
I= *_i32(a,uint32(j)+116)
if I==0{goto h
}
aJ= *_i32(a,uint32(l0)+144)
if l3!=0{goto L
}
J=0
M:aM=m.T0[I].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,aJ,0,l3,J,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
c=aM
goto b
h:Fn17928(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn17929(m,9133085,217,8801917)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
q=0
Fn17930(m,6,134,q,q)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
c=q
goto b
L:aK=Fn18070(m,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
J=aK
goto M
H:aS=Fn18078(m,l0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
K=aS
goto I
J:aU=Fn18070(m,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
L=aU
goto K
B:if l2!=0{goto i
}
O= *_i32(a,uint32(j)+120)
if O==0{goto i
}
aY= *_i32(a,uint32(l0)+144)
if l3!=0{goto N
}
P=0
O:a1=m.T0[O].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,aY,0,l3,P,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
c=a1
goto b
i:Fn17928(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn17929(m,9133085,243,8801917)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
r=0
Fn17930(m,6,134,r,r)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
c=r
goto b
N:aZ=Fn18070(m,l0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
P=aZ
goto O
C:a7=Fn18078(m,l0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Q=a7
goto D
E:a9=Fn18070(m,l0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
R=a9
goto F
}
func Fn19064(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,aP,h,aQ,aR,J,aS,ak,aT,al,am,aU,an,n,u,ao int32
var ap,aq,v,K,L,aV,ar,aW,aX,N,aY,aZ,g,o,O,as int32
var P,Q,at,au,av,R,S,b,p,T,i,w,s,U,aw,a0 int32
var a1,e,ax,a2,a3,a4,a5,ay,V,W,a6,az,X,Y,d,c int32
var aA,Z,j,a7,x,a8,aB,q,k,y,aC,aD,aE,z,aa,ab int32
var a9,aF,ba,ac,ad,bb,bc,bd,A,B,C,aG,aH,aI,D,ae int32
var af,be,aJ,bf,E,F,aK,aL,ag,bg,G,bh,bi,t,bj,bk int32
var H,ah,ai,I,aM,aj,aN,aO,f,bl,r int32
_,_,_,_=aW,ba,bc,bf
l=0
aP=m.G0
h=aP-48
m.G0=h
if l0==l{goto f
}
if l1<=0{goto f
}
aQ=0
*_u8(a,uint32(l0))=uint8(aQ)
f:if l2==0{r=l
goto c
}
aR= *_i32(a,uint32(l2)+16)
if aR==0{r=l
goto c
}
if l3!=0{goto d
}
J=Fn19065(m,l2)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if J==0{goto d
}
ak=Fn19055(m,J)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if ak!=0{goto r
}
s:am=Fn19055(m,J)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if am==0{goto d
}
an= *_i32(a,uint32(am))
if an==0{goto d
}
n=an
t:if l0!=0{goto u
}
v:aX=Fn37997(m,n)
a=m.M
r=aX
c:m.G0=h+48
return r
d:N= *_i32(a,uint32(l2)+12)
if 586<N{goto w
}
if N<=0{goto x
}
aZ= *_i32(a,uint32(l2)+16)
g=l0
o=l1
O=0
as=N
P=aZ
Q=l
at=l
y:au=as-1
av=0
R=int32(*_i8(a,uint32(P)))
if base.B2i32(au==av)&base.B2i32(R<av)!=0{f=O
goto b
}
S=0
b=O
p=au
T=R
i=S
w=S
s=P+1
U=base.B2i32(S<=R)
g:aw=T&127
if i!=0{goto z
}
e=aw|w
A:if U==0{goto B
}
if at==0{goto C
}
d=g
c=o
aA=e
Z=Q
D:if i!=0{goto E
}
*_i32(a,uint32(h))=aA
bc=Fn17239(m,h+16,26,8442303,h)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
A=Fn37997(m,h+16)
a=m.M
if d==0{E=d
F=c
goto e
}
if c<=0{E=d
F=c
goto e
}
B=h+16
if 2<=uint32(c){goto F
}
if c==0{aJ=B
goto G
}
ae=d
af=B
h:be=0
*_u8(a,uint32(ae))=uint8(be)
aJ=af
G:bf=Fn37997(m,aJ)
a=m.M
if c<A{goto H
}
E=d+A
F=c-A
e:aK=E
aL=F
ag=A+Z
I:if 0<p{g=aK
o=aL
O=b
as=p
P=s
Q=ag
at=1
goto y
}
Fn17307(m,b)
a=m.M
bg=m.ExcPending
if bg==0{r=ag
goto c
}
a:return 0
r:al= *_i32(a,uint32(ak)+4)
if al!=0{n=al
goto t
}
goto s
u:if 2<=uint32(l1){goto J
}
if l1==0{ar=n
goto K
}
K=l0
L=n
i:aV=0
*_u8(a,uint32(K))=uint8(aV)
ar=L
K:aW=Fn37997(m,ar)
a=m.M
goto v
J:u=0
L:ao=l0+u
ap=n+u
aq=int32(*_u8(a,uint32(ap)))
if aq==0{goto M
}
*_u8(a,uint32(ao))=uint8(aq)
v=u+1
if l1-1!=v{u=v
goto L
}
K=l0+v
L=n+v
goto i
M:K=ao
L=ap
goto i
b:Fn17307(m,f)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
r= -1
goto c
w:f=0
goto b
x:Fn17307(m,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
r=l
goto c
N:f=H
goto b
z:a0=Fn17397(m,b,aw)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0!=0{e=w
goto A
}
f=b
goto b
j:I=int32(*_i8(a,uint32(s)))
aM=base.B2i32(0<=I)
aj=1
aN=s+aj
aO=p-aj
if p!=aj{b=H
p=aO
T=I
i=ah
w=ai
s=aN
U=aM
goto g
}
if 0<=I{b=H
p=aO
T=I
i=ah
w=ai
s=aN
U=aM
goto g
}
goto N
k:bj=Fn17387(m,t,t,7)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{f=t
goto b
}
H=t
ah=1
ai=e
goto j
l:bh=Fn17316(m,G,e)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh==0{f=G
goto b
}
t=G
goto k
B:if i!=0{goto m
}
if uint32(e)<33554432{goto m
}
if b!=0{G=b
goto l
}
ax=Fn17308(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if ax!=0{G=ax
goto l
}
f=0
goto b
m:if i!=0{t=b
goto k
}
H=b
ah=0
ai=e<<7
goto j
C:if 80<=uint32(e){goto O
}
a5=base.B2i32(39<uint32(e))
if 39<uint32(e){goto P
}
ay=0
Q:V=a5|48
W=ay+e
n:if g==0{X=g
Y=o
goto o
}
if o<2{X=g
Y=o
goto o
}
a6=0
*_u8(a,uint32(g)+1)=uint8(a6)
*_u8(a,uint32(g))=uint8(V)
az=1
X=g+az
Y=o-az
o:d=X
c=Y
aA=W
Z=Q+1
goto D
O:if i==0{V=50
W=e-80
goto n
}
a3=Fn17398(m,b,80)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!=0{V=50
W=e
goto n
}
f=b
goto b
P:ay= -40
goto Q
E:j=Fn17278(m,b)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if j==0{f=b
goto b
}
x=Fn37997(m,j)
a=m.M
if d==0{goto R
}
if 2<=c{goto S
}
q=d
k=c
T:if 2<=uint32(k){goto U
}
if k==0{aF=j
goto V
}
aa=q
ab=j
p:a9=0
*_u8(a,uint32(aa))=uint8(a9)
aF=ab
V:ba=Fn37997(m,aF)
a=m.M
if k<x{goto W
}
ac=q+x
ad=k-x
q:Fn18829(m,j,9122570,522)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
aK=ac
aL=ad
ag=x+Z+1
goto I
R:ac=0
ad=c
goto q
S:a8=46
*_u16(a,uint32(d))=uint16(a8)
aB=1
q=d+aB
k=c-aB
goto T
U:y=0
X:aC=q+y
aD=j+y
aE=int32(*_u8(a,uint32(aD)))
if aE==0{goto Y
}
*_u8(a,uint32(aC))=uint8(aE)
z=y+1
if k-1!=z{y=z
goto X
}
aa=q+z
ab=j+z
goto p
Y:aa=aC
ab=aD
goto p
W:ac=q+k
ad=0
goto q
F:C=0
Z:aG=d+C
aH=B+C
aI=int32(*_u8(a,uint32(aH)))
if aI==0{goto aa
}
*_u8(a,uint32(aG))=uint8(aI)
D=C+1
if c-1!=D{C=D
goto Z
}
ae=d+D
af=B+D
goto h
aa:ae=aG
af=aH
goto h
H:E=d+c
F=0
goto e
}
func Fn20350(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var cn,b,fl,fm,ad,co,fn,cp,fo,aA,cq,aJ,cr,bE,fp,ah int32
var V,aF,I,fq,aK,aL,J,fr,aM,fs,aN,ft,aO,fu,cs,fv int32
var ct,cu,bF,fw,W,fx,aP,fy,fz,fA,fB,cv,cw,fC,cx,cy int32
var bG,fD,X,fE,aQ,fF,fG,fH,fI,cz,cA,cB,fJ,cC,cD,bH int32
var fK,Y,fL,aR,fM,fN,fO,fP,cE,bI,cF,cG,cH,bJ,cI,cJ int32
var bK,bL,bM,fQ,bN,cK,cL,aS,cM,bO,cN,bP,cO,cP,aT,bQ int32
var g,bR,h,bS,l,e,n,o,p,q,r,s,fR,aU,ai,c int32
var fS,aj,fT,ak,fU,al,am,fV,cQ,fW,aV,fX,fY,fZ,f0,cR int32
var cS,f1,aW,f2,f3,f4,f5,cT,bT,aX,aY,an,f6,aZ,f7,f8 int32
var f9,ga,cU,cV,cW,cX,cY,cZ,A,c0,c1,c2,c3,B,C,D int32
var gb,a0,gc,gd,ge,gf,c4,gg,a1,gh,gi,gj,gk,c5,c6,gl int32
var a2,gm,gn,gp,gq,c7,c8,gr,a3,gs,gt,gu,gv,c9,bU,da int32
var db,dc,K,a4,bV,dd,L,de,N,O,ao,ap,a5,a6,a7,a8 int32
var aB,ae,df,gw,dg,gx,aC,dh,a9,di,bW,gy,aq,Z,aG,P int32
var gz,ba,bb,Q,gA,bc,gB,bd,gC,be,gD,dj,gE,dk,dl,bX int32
var gF,aa,gG,bf,gH,gI,gJ,gK,dm,dn,gL,do,dp,bY,gM,ab int32
var gN,bg,gO,gP,gQ,gR,dq,dr,ds,gS,dt,du,bZ,gT,ac,gU int32
var bh,gV,gW,gX,gY,dv,b0,dw,dx,dy,b1,dz,dA,b2,b3,b4 int32
var gZ,b5,dB,dC,bi,dD,b6,dE,b7,dF,dG,bj,b8,i,b9,j int32
var ca,t,f,u,v,w,x,y,z,g0,bk,ar,d,g1,as,g2 int32
var at,g3,au,av,g4,dH,g5,bl,g6,g7,g8,g9,dI,dJ,ha,bm int32
var hb,hc,hd,he,dK,cb,bn,bo,aw,hf,bp,hg,hh,hi,hj,dL int32
var dM,dN,dO,dP,dQ,E,dR,dS,dT,dU,F,G,H,hk,bq,hl int32
var hm,hn,ho,dV,hp,br,hq,hr,hs,ht,dW,dX,hu,bs,hv,hw int32
var hx,hy,dY,dZ,hz,bt,hA,hB,hC,hD,d0,cc,d1,d2,d3,R int32
var bu,cd,d4,S,d5,T,U,ax,ay,bv,bw,bx,by,az,d6,d7 int32
var aD,ce,cf,bz,k,d8,d9,aH,ea,eb,af,ec,ed,ag,ee,ef int32
var eg,eh,ei,ej,ek,el,em,en,bA,eo,ep,eq,er,es,cg,et int32
var eu,ev,ew,ex,ch,ey,ez,eA,eB,eC,eD,eE,eF,eG,eH,eI int32
var eJ,eK,eL,eM,eN,ci,eO,eP,eQ,cj,eR,eS,eT,eU,ck,eV int32
var eW,bB,bC,eX,eY,eZ,bD,e0,aE,e1,e2,e3,e4,e5,e6,e7 int32
var e8,e9,aI,fa,fb,fc,fd,cl,fe,ff,fg,cm,fh,fi,fj,hE int32
var hF,fk,hG int32
var hH,hI,hJ,hK int64
_,_=fQ,gZ
cn=0
b=l0+128
fl=int32(*_u8(a,uint32(l0)+80))
if fl&2==cn{goto h
}
i:ad=l2<<3
co=0
fn=base.I32_div_s(ad+256,int32(32))
cp= -1
if l1==co{aB=cp
goto a
}
if b==0{aB=cp
goto a
}
if ad==128{goto c
}
if ad==256{goto c
}
if ad!=192{aB= -2
goto a
}
c: *_i32(a,uint32(b)+272)=fn
fo=int32(*_u8(a,uint32(l1)+13))
aA=16
cq=int32(*_u8(a,uint32(l1)+12))
aJ=24
cr=fo<<(uint(aA)%32)|cq<<(uint(aJ)%32)
bE=int32(*_u8(a,uint32(l1)+15))
fp=int32(*_u8(a,uint32(l1)+14))
ah=8
V=cr|(bE|fp<<(uint(ah)%32))
aF=2
I=int32(uint32(ad-128)>>(uint(aF)%32))
fq= *_i32(a,uint32(I)+uint32(_consts[89]))
aK=V^fq
aL=14
J=1020
fr= *_i32(a,uint32(int32(uint32(aK)>>(uint(aL)%32))&J)+uint32(_consts[90]))
aM=22
fs= *_i32(a,uint32(int32(uint32(aK)>>(uint(aM)%32))&J)+uint32(_consts[91]))
aN=6
ft= *_i32(a,uint32(int32(uint32(aK)>>(uint(aN)%32))&J)+uint32(_consts[92]))
aO=255
fu= *_i32(a,uint32(aK&aO<<(uint(aF)%32))+uint32(_consts[93]))
cs=fr^fs^ft^fu
fv=int32(*_u8(a,uint32(l1)+9))
ct=int32(*_u8(a,uint32(l1)+8))
cu=fv<<(uint(aA)%32)|ct<<(uint(aJ)%32)
bF=int32(*_u8(a,uint32(l1)+11))
fw=int32(*_u8(a,uint32(l1)+10))
W=cu|(bF|fw<<(uint(ah)%32))
fx= *_i32(a,uint32(I)+uint32(_consts[94]))
aP=W^fx
fy= *_i32(a,uint32(int32(uint32(aP)>>(uint(aL)%32))&J)+uint32(_consts[90]))
fz= *_i32(a,uint32(int32(uint32(aP)>>(uint(aM)%32))&J)+uint32(_consts[91]))
fA= *_i32(a,uint32(int32(uint32(aP)>>(uint(aN)%32))&J)+uint32(_consts[92]))
fB= *_i32(a,uint32(aP&aO<<(uint(aF)%32))+uint32(_consts[93]))
cv=fy^fz^fA^fB
cw=cs^cv
fC=int32(*_u8(a,uint32(l1)+1))
cx=int32(*_u8(a,uint32(l1)))
cy=fC<<(uint(aA)%32)|cx<<(uint(aJ)%32)
bG=int32(*_u8(a,uint32(l1)+3))
fD=int32(*_u8(a,uint32(l1)+2))
X=cy|(bG|fD<<(uint(ah)%32))
fE= *_i32(a,uint32(I)+uint32(_consts[95]))
aQ=X^fE
fF= *_i32(a,uint32(int32(uint32(aQ)>>(uint(aL)%32))&J)+uint32(_consts[90]))
fG= *_i32(a,uint32(int32(uint32(aQ)>>(uint(aM)%32))&J)+uint32(_consts[91]))
fH= *_i32(a,uint32(int32(uint32(aQ)>>(uint(aN)%32))&J)+uint32(_consts[92]))
fI= *_i32(a,uint32(aQ&aO<<(uint(aF)%32))+uint32(_consts[93]))
cz=fF^fG^fH^fI
cA=cw^cz
cB= -16711936
fJ=int32(*_u8(a,uint32(l1)+5))
cC=int32(*_u8(a,uint32(l1)+4))
cD=fJ<<(uint(aA)%32)|cC<<(uint(aJ)%32)
bH=int32(*_u8(a,uint32(l1)+7))
fK=int32(*_u8(a,uint32(l1)+6))
Y=cD|(bH|fK<<(uint(ah)%32))
fL= *_i32(a,uint32(I)+uint32(_consts[96]))
aR=Y^fL
fM= *_i32(a,uint32(int32(uint32(aR)>>(uint(aL)%32))&J)+uint32(_consts[90]))
fN= *_i32(a,uint32(int32(uint32(aR)>>(uint(aM)%32))&J)+uint32(_consts[91]))
fO= *_i32(a,uint32(int32(uint32(aR)>>(uint(aN)%32))&J)+uint32(_consts[92]))
fP= *_i32(a,uint32(aR&aO<<(uint(aF)%32))+uint32(_consts[93]))
cE=fM^fN^fO^fP^cv
bI=cE^cz
cF=base.I32_rotl(cw^bI,aA)
cG=cA<<(uint(ah)%32)&cB|int32(uint32(cA)>>(uint(ah)%32))&16711935^cF
cH=cG^bI
bJ=cE^cs
cI=int32(uint32((bJ^base.I32_rotr(bJ,aA))&cB)>>(uint(ah)%32))^base.I32_rotr(bJ,ah)
cJ=cF^cI
bK=cH^cJ
bL=cG^cI
bM=0
fQ=base.B2i32(uint32(ad)<129)
if uint32(ad)<129{goto j
}
bN= *_i32(a,uint32(l1)+20)
cK=16
cL= -16711936
aS=8
cM=int32(uint32((bN^base.I32_rotr(bN,cK))&cL)>>(uint(aS)%32))^base.I32_rotr(bN,aS)
bO= *_i32(a,uint32(l1)+16)
cN=int32(uint32((bO^base.I32_rotr(bO,cK))&cL)>>(uint(aS)%32))^base.I32_rotr(bO,aS)
if uint32(ad)<193{g=bK
bR=cN
h=bL
bS=cM
goto d
}
bP= *_i32(a,uint32(l1)+28)
cO=16
cP= -16711936
aT=8
bQ= *_i32(a,uint32(l1)+24)
g=int32(uint32((bQ^base.I32_rotr(bQ,cO))&cP)>>(uint(aT)%32))^base.I32_rotr(bQ,aT)^bK
bR=cN
h=int32(uint32((bP^base.I32_rotr(bP,cO))&cP)>>(uint(aT)%32))^base.I32_rotr(bP,aT)^bL
bS=cM
d:l=31
e=1
*_i32(a,uint32(b)+200)=g<<(uint(l)%32)|int32(uint32(h)>>(uint(e)%32))^W
n=29
o=3
*_i32(a,uint32(b)+132)=g<<(uint(n)%32)|int32(uint32(h)>>(uint(o)%32))^Y
*_i32(a,uint32(b)+76)=g<<(uint(e)%32)|int32(uint32(h)>>(uint(l)%32))^V
p=13
q=19
*_i32(a,uint32(b)+12)=g<<(uint(p)%32)|int32(uint32(h)>>(uint(q)%32))^V
r=bR^cH
*_i32(a,uint32(b)+204)=h<<(uint(l)%32)|int32(uint32(r)>>(uint(e)%32))^V
*_i32(a,uint32(b)+136)=h<<(uint(n)%32)|int32(uint32(r)>>(uint(o)%32))^W
*_i32(a,uint32(b)+64)=h<<(uint(e)%32)|int32(uint32(r)>>(uint(l)%32))^X
*_i32(a,uint32(b))=h<<(uint(p)%32)|int32(uint32(r)>>(uint(q)%32))^X
s=bS^bI^cJ
*_i32(a,uint32(b)+196)=s<<(uint(l)%32)|int32(uint32(g)>>(uint(e)%32))^Y
*_i32(a,uint32(b)+192)=r<<(uint(l)%32)|int32(uint32(s)>>(uint(e)%32))^X
*_i32(a,uint32(b)+140)=r<<(uint(n)%32)|int32(uint32(s)>>(uint(o)%32))^V
*_i32(a,uint32(b)+128)=s<<(uint(n)%32)|int32(uint32(g)>>(uint(o)%32))^X
*_i32(a,uint32(b)+72)=s<<(uint(e)%32)|int32(uint32(g)>>(uint(l)%32))^W
*_i32(a,uint32(b)+68)=r<<(uint(e)%32)|int32(uint32(s)>>(uint(l)%32))^Y
*_i32(a,uint32(b)+8)=s<<(uint(p)%32)|int32(uint32(g)>>(uint(q)%32))^W
*_i32(a,uint32(b)+4)=r<<(uint(p)%32)|int32(uint32(s)>>(uint(q)%32))^Y
fR= *_i32(a,uint32(I)+uint32(_consts[97]))
aU=fR^h
ai=14
c=1020
fS= *_i32(a,uint32(int32(uint32(aU)>>(uint(ai)%32))&c)+uint32(_consts[93]))
aj=22
fT= *_i32(a,uint32(int32(uint32(aU)>>(uint(aj)%32))&c)+uint32(_consts[92]))
ak=6
fU= *_i32(a,uint32(int32(uint32(aU)>>(uint(ak)%32))&c)+uint32(_consts[91]))
al=255
am=2
fV= *_i32(a,uint32(aU&al<<(uint(am)%32))+uint32(_consts[90]))
cQ=fS^fT^fU^fV
fW= *_i32(a,uint32(I)+uint32(_consts[98]))
aV=fW^g
fX= *_i32(a,uint32(int32(uint32(aV)>>(uint(ai)%32))&c)+uint32(_consts[93]))
fY= *_i32(a,uint32(int32(uint32(aV)>>(uint(aj)%32))&c)+uint32(_consts[92]))
fZ= *_i32(a,uint32(int32(uint32(aV)>>(uint(ak)%32))&c)+uint32(_consts[91]))
f0= *_i32(a,uint32(aV&al<<(uint(am)%32))+uint32(_consts[90]))
cR=fX^fY^fZ^f0
cS=cQ^cR
f1= *_i32(a,uint32(I)+uint32(_consts[99]))
aW=f1^r
f2= *_i32(a,uint32(int32(uint32(aW)>>(uint(ai)%32))&c)+uint32(_consts[93]))
f3= *_i32(a,uint32(int32(uint32(aW)>>(uint(aj)%32))&c)+uint32(_consts[92]))
f4= *_i32(a,uint32(int32(uint32(aW)>>(uint(ak)%32))&c)+uint32(_consts[91]))
f5= *_i32(a,uint32(aW&al<<(uint(am)%32))+uint32(_consts[90]))
cT=f2^f3^f4^f5
bT=cS^cT
aX=16
aY= -16711936
an=8
f6= *_i32(a,uint32(I)+uint32(_consts[100]))
aZ=f6^s
f7= *_i32(a,uint32(int32(uint32(aZ)>>(uint(ai)%32))&c)+uint32(_consts[93]))
f8= *_i32(a,uint32(int32(uint32(aZ)>>(uint(aj)%32))&c)+uint32(_consts[92]))
f9= *_i32(a,uint32(int32(uint32(aZ)>>(uint(ak)%32))&c)+uint32(_consts[91]))
ga= *_i32(a,uint32(aZ&al<<(uint(am)%32))+uint32(_consts[90]))
cU=f7^f8^f9^ga^cR
cV=cU^cT
cW=cS^cV
cX=int32(uint32((bT^base.I32_rotr(bT,aX))&aY)>>(uint(an)%32))^base.I32_rotr(bT,an)^cW
cY=base.I32_rotl(cV,aX)
cZ=cX^cY
A=cZ^X
c0=cQ^cU
c1=16711935
c2=c0<<(uint(an)%32)&aY|int32(uint32(c0)>>(uint(an)%32))&c1
c3=c2^cW
B=c3^(cY^Y)
*_i32(a,uint32(b)+156)=A<<(uint(n)%32)|int32(uint32(B)>>(uint(o)%32))^h
C=cX^V^c2
*_i32(a,uint32(b)+152)=C<<(uint(n)%32)|int32(uint32(A)>>(uint(o)%32))^g
*_i32(a,uint32(b)+84)=A<<(uint(e)%32)|int32(uint32(B)>>(uint(l)%32))^s
*_i32(a,uint32(b)+80)=C<<(uint(e)%32)|int32(uint32(A)>>(uint(l)%32))^r
*_i32(a,uint32(b)+20)=A<<(uint(p)%32)|int32(uint32(B)>>(uint(q)%32))^s
*_i32(a,uint32(b)+16)=C<<(uint(p)%32)|int32(uint32(A)>>(uint(q)%32))^r
D=W^cZ^c3
*_i32(a,uint32(b)+148)=D<<(uint(n)%32)|int32(uint32(C)>>(uint(o)%32))^s
*_i32(a,uint32(b)+144)=B<<(uint(n)%32)|int32(uint32(D)>>(uint(o)%32))^r
*_i32(a,uint32(b)+92)=D<<(uint(e)%32)|int32(uint32(C)>>(uint(l)%32))^h
*_i32(a,uint32(b)+88)=B<<(uint(e)%32)|int32(uint32(D)>>(uint(l)%32))^g
*_i32(a,uint32(b)+28)=D<<(uint(p)%32)|int32(uint32(C)>>(uint(q)%32))^h
*_i32(a,uint32(b)+24)=B<<(uint(p)%32)|int32(uint32(D)>>(uint(q)%32))^g
gb= *_i32(a,uint32(I)+uint32(_consts[101]))
a0=C^gb
gc= *_i32(a,uint32(int32(uint32(a0)>>(uint(ai)%32))&c)+uint32(_consts[90]))
gd= *_i32(a,uint32(int32(uint32(a0)>>(uint(aj)%32))&c)+uint32(_consts[91]))
ge= *_i32(a,uint32(int32(uint32(a0)>>(uint(ak)%32))&c)+uint32(_consts[92]))
gf= *_i32(a,uint32(a0&al<<(uint(am)%32))+uint32(_consts[93]))
c4=gc^gd^ge^gf
gg= *_i32(a,uint32(I)+uint32(_consts[102]))
a1=D^gg
gh= *_i32(a,uint32(int32(uint32(a1)>>(uint(ai)%32))&c)+uint32(_consts[90]))
gi= *_i32(a,uint32(int32(uint32(a1)>>(uint(aj)%32))&c)+uint32(_consts[91]))
gj= *_i32(a,uint32(int32(uint32(a1)>>(uint(ak)%32))&c)+uint32(_consts[92]))
gk= *_i32(a,uint32(a1&al<<(uint(am)%32))+uint32(_consts[93]))
c5=gh^gi^gj^gk
c6=c4^c5
gl= *_i32(a,uint32(I)+uint32(_consts[103]))
a2=A^gl
gm= *_i32(a,uint32(int32(uint32(a2)>>(uint(ai)%32))&c)+uint32(_consts[90]))
gn= *_i32(a,uint32(int32(uint32(a2)>>(uint(aj)%32))&c)+uint32(_consts[91]))
gp= *_i32(a,uint32(int32(uint32(a2)>>(uint(ak)%32))&c)+uint32(_consts[92]))
gq= *_i32(a,uint32(a2&al<<(uint(am)%32))+uint32(_consts[93]))
c7=gm^gn^gp^gq
c8=c6^c7
gr= *_i32(a,uint32(I)+uint32(_consts[104]))
a3=B^gr
gs= *_i32(a,uint32(int32(uint32(a3)>>(uint(ai)%32))&c)+uint32(_consts[90]))
gt= *_i32(a,uint32(int32(uint32(a3)>>(uint(aj)%32))&c)+uint32(_consts[91]))
gu= *_i32(a,uint32(int32(uint32(a3)>>(uint(ak)%32))&c)+uint32(_consts[92]))
gv= *_i32(a,uint32(a3&al<<(uint(am)%32))+uint32(_consts[93]))
c9=gs^gt^gu^gv^c5
bU=c9^c7
da=base.I32_rotl(c6^bU,aX)
db=c8<<(uint(an)%32)&aY|int32(uint32(c8)>>(uint(an)%32))&c1^da
dc=db^bU
K=dc^r
*_i32(a,uint32(b)+176)=K^(bH<<(uint(n)%32)|int32(uint32(W)>>(uint(o)%32)))
a4=7
*_i32(a,uint32(b)+112)=K^(V<<(uint(e)%32)|int32(uint32(cx)>>(uint(a4)%32)))
*_i32(a,uint32(b)+48)=K^(V<<(uint(p)%32)|int32(uint32(cy)>>(uint(q)%32)))
bV=c4^c9
dd=int32(uint32((bV^base.I32_rotr(bV,aX))&aY)>>(uint(an)%32))^base.I32_rotr(bV,an)
L=db^(dd^h)
*_i32(a,uint32(b)+188)=L^(bG<<(uint(n)%32)|int32(uint32(Y)>>(uint(o)%32)))
de=dd^da
N=de^(s^bU)
*_i32(a,uint32(b)+180)=N^(bF<<(uint(n)%32)|int32(uint32(V)>>(uint(o)%32)))
*_i32(a,uint32(b)+124)=L^(W<<(uint(e)%32)|int32(uint32(cq)>>(uint(a4)%32)))
*_i32(a,uint32(b)+116)=N^(X<<(uint(e)%32)|int32(uint32(cC)>>(uint(a4)%32)))
*_i32(a,uint32(b)+60)=L^(W<<(uint(p)%32)|int32(uint32(cr)>>(uint(q)%32)))
*_i32(a,uint32(b)+52)=N^(X<<(uint(p)%32)|int32(uint32(cD)>>(uint(q)%32)))
O=g^de^dc
*_i32(a,uint32(b)+184)=O^(bE<<(uint(n)%32)|int32(uint32(X)>>(uint(o)%32)))
*_i32(a,uint32(b)+120)=O^(Y<<(uint(e)%32)|int32(uint32(ct)>>(uint(a4)%32)))
*_i32(a,uint32(b)+56)=O^(Y<<(uint(p)%32)|int32(uint32(cu)>>(uint(q)%32)))
*_i32(a,uint32(b)+172)=K<<(uint(n)%32)|int32(uint32(N)>>(uint(o)%32))^C
*_i32(a,uint32(b)+168)=L<<(uint(n)%32)|int32(uint32(K)>>(uint(o)%32))^D
*_i32(a,uint32(b)+100)=K<<(uint(e)%32)|int32(uint32(N)>>(uint(l)%32))^B
*_i32(a,uint32(b)+96)=L<<(uint(e)%32)|int32(uint32(K)>>(uint(l)%32))^A
*_i32(a,uint32(b)+36)=K<<(uint(p)%32)|int32(uint32(N)>>(uint(q)%32))^B
*_i32(a,uint32(b)+32)=L<<(uint(p)%32)|int32(uint32(K)>>(uint(q)%32))^A
*_i32(a,uint32(b)+164)=O<<(uint(n)%32)|int32(uint32(L)>>(uint(o)%32))^B
*_i32(a,uint32(b)+160)=N<<(uint(n)%32)|int32(uint32(O)>>(uint(o)%32))^A
*_i32(a,uint32(b)+108)=O<<(uint(e)%32)|int32(uint32(L)>>(uint(l)%32))^C
*_i32(a,uint32(b)+104)=N<<(uint(e)%32)|int32(uint32(O)>>(uint(l)%32))^D
*_i32(a,uint32(b)+44)=O<<(uint(p)%32)|int32(uint32(L)>>(uint(q)%32))^C
*_i32(a,uint32(b)+40)=N<<(uint(p)%32)|int32(uint32(O)>>(uint(q)%32))^D
if uint32(ad)<129{aB=bM
goto a
}
ao=31
ap=1
*_i32(a,uint32(b)+236)=L<<(uint(ao)%32)|int32(uint32(K)>>(uint(ap)%32))^C
*_i32(a,uint32(b)+232)=O<<(uint(ao)%32)|int32(uint32(L)>>(uint(ap)%32))^D
*_i32(a,uint32(b)+228)=N<<(uint(ao)%32)|int32(uint32(O)>>(uint(ap)%32))^B
*_i32(a,uint32(b)+224)=K<<(uint(ao)%32)|int32(uint32(N)>>(uint(ap)%32))^A
*_i32(a,uint32(b)+220)=C<<(uint(ao)%32)|int32(uint32(A)>>(uint(ap)%32))^h
*_i32(a,uint32(b)+216)=D<<(uint(ao)%32)|int32(uint32(C)>>(uint(ap)%32))^g
*_i32(a,uint32(b)+212)=B<<(uint(ao)%32)|int32(uint32(D)>>(uint(ap)%32))^s
*_i32(a,uint32(b)+208)=A<<(uint(ao)%32)|int32(uint32(B)>>(uint(ap)%32))^r
if uint32(ad)<193{aB=bM
goto a
}
a5=19
a6=13
*_i32(a,uint32(b)+268)=h<<(uint(a5)%32)|int32(uint32(r)>>(uint(a6)%32))^V
*_i32(a,uint32(b)+264)=g<<(uint(a5)%32)|int32(uint32(h)>>(uint(a6)%32))^W
*_i32(a,uint32(b)+260)=s<<(uint(a5)%32)|int32(uint32(g)>>(uint(a6)%32))^Y
*_i32(a,uint32(b)+256)=r<<(uint(a5)%32)|int32(uint32(s)>>(uint(a6)%32))^X
a7=31
a8=1
*_i32(a,uint32(b)+252)=L^(bE<<(uint(a7)%32)|int32(uint32(X)>>(uint(a8)%32)))
*_i32(a,uint32(b)+248)=O^(bF<<(uint(a7)%32)|int32(uint32(V)>>(uint(a8)%32)))
*_i32(a,uint32(b)+244)=N^(bH<<(uint(a7)%32)|int32(uint32(W)>>(uint(a8)%32)))
*_i32(a,uint32(b)+240)=K^(bG<<(uint(a7)%32)|int32(uint32(Y)>>(uint(a8)%32)))
aB=bM
a:fj=aB
k:if fj<0{goto l
}
*_i32(a,uint32(l0)+48)=12647
*_i32(a,uint32(l0)+116)=b
return 1
m:ae=l2<<3
df=0
gw=base.I32_div_s(ae+256,int32(32))
dg= -1
if l1==df{az=dg
goto b
}
if b==0{az=dg
goto b
}
if ae==128{goto e
}
if ae==256{goto e
}
if ae!=192{az= -2
goto b
}
e: *_i32(a,uint32(b)+272)=gw
gx=int32(*_u8(a,uint32(l1)+13))
aC=16
dh=int32(*_u8(a,uint32(l1)+12))
a9=24
di=gx<<(uint(aC)%32)|dh<<(uint(a9)%32)
bW=int32(*_u8(a,uint32(l1)+15))
gy=int32(*_u8(a,uint32(l1)+14))
aq=8
Z=di|(bW|gy<<(uint(aq)%32))
aG=2
P=int32(uint32(ae-128)>>(uint(aG)%32))
gz= *_i32(a,uint32(P)+uint32(_consts[89]))
ba=Z^gz
bb=14
Q=1020
gA= *_i32(a,uint32(int32(uint32(ba)>>(uint(bb)%32))&Q)+uint32(_consts[90]))
bc=22
gB= *_i32(a,uint32(int32(uint32(ba)>>(uint(bc)%32))&Q)+uint32(_consts[91]))
bd=6
gC= *_i32(a,uint32(int32(uint32(ba)>>(uint(bd)%32))&Q)+uint32(_consts[92]))
be=255
gD= *_i32(a,uint32(ba&be<<(uint(aG)%32))+uint32(_consts[93]))
dj=gA^gB^gC^gD
gE=int32(*_u8(a,uint32(l1)+9))
dk=int32(*_u8(a,uint32(l1)+8))
dl=gE<<(uint(aC)%32)|dk<<(uint(a9)%32)
bX=int32(*_u8(a,uint32(l1)+11))
gF=int32(*_u8(a,uint32(l1)+10))
aa=dl|(bX|gF<<(uint(aq)%32))
gG= *_i32(a,uint32(P)+uint32(_consts[94]))
bf=aa^gG
gH= *_i32(a,uint32(int32(uint32(bf)>>(uint(bb)%32))&Q)+uint32(_consts[90]))
gI= *_i32(a,uint32(int32(uint32(bf)>>(uint(bc)%32))&Q)+uint32(_consts[91]))
gJ= *_i32(a,uint32(int32(uint32(bf)>>(uint(bd)%32))&Q)+uint32(_consts[92]))
gK= *_i32(a,uint32(bf&be<<(uint(aG)%32))+uint32(_consts[93]))
dm=gH^gI^gJ^gK
dn=dj^dm
gL=int32(*_u8(a,uint32(l1)+1))
do=int32(*_u8(a,uint32(l1)))
dp=gL<<(uint(aC)%32)|do<<(uint(a9)%32)
bY=int32(*_u8(a,uint32(l1)+3))
gM=int32(*_u8(a,uint32(l1)+2))
ab=dp|(bY|gM<<(uint(aq)%32))
gN= *_i32(a,uint32(P)+uint32(_consts[95]))
bg=ab^gN
gO= *_i32(a,uint32(int32(uint32(bg)>>(uint(bb)%32))&Q)+uint32(_consts[90]))
gP= *_i32(a,uint32(int32(uint32(bg)>>(uint(bc)%32))&Q)+uint32(_consts[91]))
gQ= *_i32(a,uint32(int32(uint32(bg)>>(uint(bd)%32))&Q)+uint32(_consts[92]))
gR= *_i32(a,uint32(bg&be<<(uint(aG)%32))+uint32(_consts[93]))
dq=gO^gP^gQ^gR
dr=dn^dq
ds= -16711936
gS=int32(*_u8(a,uint32(l1)+5))
dt=int32(*_u8(a,uint32(l1)+4))
du=gS<<(uint(aC)%32)|dt<<(uint(a9)%32)
bZ=int32(*_u8(a,uint32(l1)+7))
gT=int32(*_u8(a,uint32(l1)+6))
ac=du|(bZ|gT<<(uint(aq)%32))
gU= *_i32(a,uint32(P)+uint32(_consts[96]))
bh=ac^gU
gV= *_i32(a,uint32(int32(uint32(bh)>>(uint(bb)%32))&Q)+uint32(_consts[90]))
gW= *_i32(a,uint32(int32(uint32(bh)>>(uint(bc)%32))&Q)+uint32(_consts[91]))
gX= *_i32(a,uint32(int32(uint32(bh)>>(uint(bd)%32))&Q)+uint32(_consts[92]))
gY= *_i32(a,uint32(bh&be<<(uint(aG)%32))+uint32(_consts[93]))
dv=gV^gW^gX^gY^dm
b0=dv^dq
dw=base.I32_rotl(dn^b0,aC)
dx=dr<<(uint(aq)%32)&ds|int32(uint32(dr)>>(uint(aq)%32))&16711935^dw
dy=dx^b0
b1=dv^dj
dz=int32(uint32((b1^base.I32_rotr(b1,aC))&ds)>>(uint(aq)%32))^base.I32_rotr(b1,aq)
dA=dw^dz
b2=dy^dA
b3=dx^dz
b4=0
gZ=base.B2i32(uint32(ae)<129)
if uint32(ae)<129{goto n
}
b5= *_i32(a,uint32(l1)+20)
dB=16
dC= -16711936
bi=8
dD=int32(uint32((b5^base.I32_rotr(b5,dB))&dC)>>(uint(bi)%32))^base.I32_rotr(b5,bi)
b6= *_i32(a,uint32(l1)+16)
dE=int32(uint32((b6^base.I32_rotr(b6,dB))&dC)>>(uint(bi)%32))^base.I32_rotr(b6,bi)
if uint32(ae)<193{i=b2
b9=dE
j=b3
ca=dD
goto f
}
b7= *_i32(a,uint32(l1)+28)
dF=16
dG= -16711936
bj=8
b8= *_i32(a,uint32(l1)+24)
i=int32(uint32((b8^base.I32_rotr(b8,dF))&dG)>>(uint(bj)%32))^base.I32_rotr(b8,bj)^b2
b9=dE
j=int32(uint32((b7^base.I32_rotr(b7,dF))&dG)>>(uint(bj)%32))^base.I32_rotr(b7,bj)^b3
ca=dD
f:t=31
f=1
*_i32(a,uint32(b)+200)=i<<(uint(t)%32)|int32(uint32(j)>>(uint(f)%32))^aa
u=29
v=3
*_i32(a,uint32(b)+132)=i<<(uint(u)%32)|int32(uint32(j)>>(uint(v)%32))^ac
*_i32(a,uint32(b)+76)=i<<(uint(f)%32)|int32(uint32(j)>>(uint(t)%32))^Z
w=13
x=19
*_i32(a,uint32(b)+12)=i<<(uint(w)%32)|int32(uint32(j)>>(uint(x)%32))^Z
y=b9^dy
*_i32(a,uint32(b)+204)=j<<(uint(t)%32)|int32(uint32(y)>>(uint(f)%32))^Z
*_i32(a,uint32(b)+136)=j<<(uint(u)%32)|int32(uint32(y)>>(uint(v)%32))^aa
*_i32(a,uint32(b)+64)=j<<(uint(f)%32)|int32(uint32(y)>>(uint(t)%32))^ab
*_i32(a,uint32(b))=j<<(uint(w)%32)|int32(uint32(y)>>(uint(x)%32))^ab
z=ca^b0^dA
*_i32(a,uint32(b)+196)=z<<(uint(t)%32)|int32(uint32(i)>>(uint(f)%32))^ac
*_i32(a,uint32(b)+192)=y<<(uint(t)%32)|int32(uint32(z)>>(uint(f)%32))^ab
*_i32(a,uint32(b)+140)=y<<(uint(u)%32)|int32(uint32(z)>>(uint(v)%32))^Z
*_i32(a,uint32(b)+128)=z<<(uint(u)%32)|int32(uint32(i)>>(uint(v)%32))^ab
*_i32(a,uint32(b)+72)=z<<(uint(f)%32)|int32(uint32(i)>>(uint(t)%32))^aa
*_i32(a,uint32(b)+68)=y<<(uint(f)%32)|int32(uint32(z)>>(uint(t)%32))^ac
*_i32(a,uint32(b)+8)=z<<(uint(w)%32)|int32(uint32(i)>>(uint(x)%32))^aa
*_i32(a,uint32(b)+4)=y<<(uint(w)%32)|int32(uint32(z)>>(uint(x)%32))^ac
g0= *_i32(a,uint32(P)+uint32(_consts[97]))
bk=g0^j
ar=14
d=1020
g1= *_i32(a,uint32(int32(uint32(bk)>>(uint(ar)%32))&d)+uint32(_consts[93]))
as=22
g2= *_i32(a,uint32(int32(uint32(bk)>>(uint(as)%32))&d)+uint32(_consts[92]))
at=6
g3= *_i32(a,uint32(int32(uint32(bk)>>(uint(at)%32))&d)+uint32(_consts[91]))
au=255
av=2
g4= *_i32(a,uint32(bk&au<<(uint(av)%32))+uint32(_consts[90]))
dH=g1^g2^g3^g4
g5= *_i32(a,uint32(P)+uint32(_consts[98]))
bl=g5^i
g6= *_i32(a,uint32(int32(uint32(bl)>>(uint(ar)%32))&d)+uint32(_consts[93]))
g7= *_i32(a,uint32(int32(uint32(bl)>>(uint(as)%32))&d)+uint32(_consts[92]))
g8= *_i32(a,uint32(int32(uint32(bl)>>(uint(at)%32))&d)+uint32(_consts[91]))
g9= *_i32(a,uint32(bl&au<<(uint(av)%32))+uint32(_consts[90]))
dI=g6^g7^g8^g9
dJ=dH^dI
ha= *_i32(a,uint32(P)+uint32(_consts[99]))
bm=ha^y
hb= *_i32(a,uint32(int32(uint32(bm)>>(uint(ar)%32))&d)+uint32(_consts[93]))
hc= *_i32(a,uint32(int32(uint32(bm)>>(uint(as)%32))&d)+uint32(_consts[92]))
hd= *_i32(a,uint32(int32(uint32(bm)>>(uint(at)%32))&d)+uint32(_consts[91]))
he= *_i32(a,uint32(bm&au<<(uint(av)%32))+uint32(_consts[90]))
dK=hb^hc^hd^he
cb=dJ^dK
bn=16
bo= -16711936
aw=8
hf= *_i32(a,uint32(P)+uint32(_consts[100]))
bp=hf^z
hg= *_i32(a,uint32(int32(uint32(bp)>>(uint(ar)%32))&d)+uint32(_consts[93]))
hh= *_i32(a,uint32(int32(uint32(bp)>>(uint(as)%32))&d)+uint32(_consts[92]))
hi= *_i32(a,uint32(int32(uint32(bp)>>(uint(at)%32))&d)+uint32(_consts[91]))
hj= *_i32(a,uint32(bp&au<<(uint(av)%32))+uint32(_consts[90]))
dL=hg^hh^hi^hj^dI
dM=dL^dK
dN=dJ^dM
dO=int32(uint32((cb^base.I32_rotr(cb,bn))&bo)>>(uint(aw)%32))^base.I32_rotr(cb,aw)^dN
dP=base.I32_rotl(dM,bn)
dQ=dO^dP
E=dQ^ab
dR=dH^dL
dS=16711935
dT=dR<<(uint(aw)%32)&bo|int32(uint32(dR)>>(uint(aw)%32))&dS
dU=dT^dN
F=dU^(dP^ac)
*_i32(a,uint32(b)+156)=E<<(uint(u)%32)|int32(uint32(F)>>(uint(v)%32))^j
G=dO^Z^dT
*_i32(a,uint32(b)+152)=G<<(uint(u)%32)|int32(uint32(E)>>(uint(v)%32))^i
*_i32(a,uint32(b)+84)=E<<(uint(f)%32)|int32(uint32(F)>>(uint(t)%32))^z
*_i32(a,uint32(b)+80)=G<<(uint(f)%32)|int32(uint32(E)>>(uint(t)%32))^y
*_i32(a,uint32(b)+20)=E<<(uint(w)%32)|int32(uint32(F)>>(uint(x)%32))^z
*_i32(a,uint32(b)+16)=G<<(uint(w)%32)|int32(uint32(E)>>(uint(x)%32))^y
H=aa^dQ^dU
*_i32(a,uint32(b)+148)=H<<(uint(u)%32)|int32(uint32(G)>>(uint(v)%32))^z
*_i32(a,uint32(b)+144)=F<<(uint(u)%32)|int32(uint32(H)>>(uint(v)%32))^y
*_i32(a,uint32(b)+92)=H<<(uint(f)%32)|int32(uint32(G)>>(uint(t)%32))^j
*_i32(a,uint32(b)+88)=F<<(uint(f)%32)|int32(uint32(H)>>(uint(t)%32))^i
*_i32(a,uint32(b)+28)=H<<(uint(w)%32)|int32(uint32(G)>>(uint(x)%32))^j
*_i32(a,uint32(b)+24)=F<<(uint(w)%32)|int32(uint32(H)>>(uint(x)%32))^i
hk= *_i32(a,uint32(P)+uint32(_consts[101]))
bq=G^hk
hl= *_i32(a,uint32(int32(uint32(bq)>>(uint(ar)%32))&d)+uint32(_consts[90]))
hm= *_i32(a,uint32(int32(uint32(bq)>>(uint(as)%32))&d)+uint32(_consts[91]))
hn= *_i32(a,uint32(int32(uint32(bq)>>(uint(at)%32))&d)+uint32(_consts[92]))
ho= *_i32(a,uint32(bq&au<<(uint(av)%32))+uint32(_consts[93]))
dV=hl^hm^hn^ho
hp= *_i32(a,uint32(P)+uint32(_consts[102]))
br=H^hp
hq= *_i32(a,uint32(int32(uint32(br)>>(uint(ar)%32))&d)+uint32(_consts[90]))
hr= *_i32(a,uint32(int32(uint32(br)>>(uint(as)%32))&d)+uint32(_consts[91]))
hs= *_i32(a,uint32(int32(uint32(br)>>(uint(at)%32))&d)+uint32(_consts[92]))
ht= *_i32(a,uint32(br&au<<(uint(av)%32))+uint32(_consts[93]))
dW=hq^hr^hs^ht
dX=dV^dW
hu= *_i32(a,uint32(P)+uint32(_consts[103]))
bs=E^hu
hv= *_i32(a,uint32(int32(uint32(bs)>>(uint(ar)%32))&d)+uint32(_consts[90]))
hw= *_i32(a,uint32(int32(uint32(bs)>>(uint(as)%32))&d)+uint32(_consts[91]))
hx= *_i32(a,uint32(int32(uint32(bs)>>(uint(at)%32))&d)+uint32(_consts[92]))
hy= *_i32(a,uint32(bs&au<<(uint(av)%32))+uint32(_consts[93]))
dY=hv^hw^hx^hy
dZ=dX^dY
hz= *_i32(a,uint32(P)+uint32(_consts[104]))
bt=F^hz
hA= *_i32(a,uint32(int32(uint32(bt)>>(uint(ar)%32))&d)+uint32(_consts[90]))
hB= *_i32(a,uint32(int32(uint32(bt)>>(uint(as)%32))&d)+uint32(_consts[91]))
hC= *_i32(a,uint32(int32(uint32(bt)>>(uint(at)%32))&d)+uint32(_consts[92]))
hD= *_i32(a,uint32(bt&au<<(uint(av)%32))+uint32(_consts[93]))
d0=hA^hB^hC^hD^dW
cc=d0^dY
d1=base.I32_rotl(dX^cc,bn)
d2=dZ<<(uint(aw)%32)&bo|int32(uint32(dZ)>>(uint(aw)%32))&dS^d1
d3=d2^cc
R=d3^y
*_i32(a,uint32(b)+176)=R^(bZ<<(uint(u)%32)|int32(uint32(aa)>>(uint(v)%32)))
bu=7
*_i32(a,uint32(b)+112)=R^(Z<<(uint(f)%32)|int32(uint32(do)>>(uint(bu)%32)))
*_i32(a,uint32(b)+48)=R^(Z<<(uint(w)%32)|int32(uint32(dp)>>(uint(x)%32)))
cd=dV^d0
d4=int32(uint32((cd^base.I32_rotr(cd,bn))&bo)>>(uint(aw)%32))^base.I32_rotr(cd,aw)
S=d2^(d4^j)
*_i32(a,uint32(b)+188)=S^(bY<<(uint(u)%32)|int32(uint32(ac)>>(uint(v)%32)))
d5=d4^d1
T=d5^(z^cc)
*_i32(a,uint32(b)+180)=T^(bX<<(uint(u)%32)|int32(uint32(Z)>>(uint(v)%32)))
*_i32(a,uint32(b)+124)=S^(aa<<(uint(f)%32)|int32(uint32(dh)>>(uint(bu)%32)))
*_i32(a,uint32(b)+116)=T^(ab<<(uint(f)%32)|int32(uint32(dt)>>(uint(bu)%32)))
*_i32(a,uint32(b)+60)=S^(aa<<(uint(w)%32)|int32(uint32(di)>>(uint(x)%32)))
*_i32(a,uint32(b)+52)=T^(ab<<(uint(w)%32)|int32(uint32(du)>>(uint(x)%32)))
U=i^d5^d3
*_i32(a,uint32(b)+184)=U^(bW<<(uint(u)%32)|int32(uint32(ab)>>(uint(v)%32)))
*_i32(a,uint32(b)+120)=U^(ac<<(uint(f)%32)|int32(uint32(dk)>>(uint(bu)%32)))
*_i32(a,uint32(b)+56)=U^(ac<<(uint(w)%32)|int32(uint32(dl)>>(uint(x)%32)))
*_i32(a,uint32(b)+172)=R<<(uint(u)%32)|int32(uint32(T)>>(uint(v)%32))^G
*_i32(a,uint32(b)+168)=S<<(uint(u)%32)|int32(uint32(R)>>(uint(v)%32))^H
*_i32(a,uint32(b)+100)=R<<(uint(f)%32)|int32(uint32(T)>>(uint(t)%32))^F
*_i32(a,uint32(b)+96)=S<<(uint(f)%32)|int32(uint32(R)>>(uint(t)%32))^E
*_i32(a,uint32(b)+36)=R<<(uint(w)%32)|int32(uint32(T)>>(uint(x)%32))^F
*_i32(a,uint32(b)+32)=S<<(uint(w)%32)|int32(uint32(R)>>(uint(x)%32))^E
*_i32(a,uint32(b)+164)=U<<(uint(u)%32)|int32(uint32(S)>>(uint(v)%32))^F
*_i32(a,uint32(b)+160)=T<<(uint(u)%32)|int32(uint32(U)>>(uint(v)%32))^E
*_i32(a,uint32(b)+108)=U<<(uint(f)%32)|int32(uint32(S)>>(uint(t)%32))^G
*_i32(a,uint32(b)+104)=T<<(uint(f)%32)|int32(uint32(U)>>(uint(t)%32))^H
*_i32(a,uint32(b)+44)=U<<(uint(w)%32)|int32(uint32(S)>>(uint(x)%32))^G
*_i32(a,uint32(b)+40)=T<<(uint(w)%32)|int32(uint32(U)>>(uint(x)%32))^H
if uint32(ae)<129{az=b4
goto b
}
ax=31
ay=1
*_i32(a,uint32(b)+236)=S<<(uint(ax)%32)|int32(uint32(R)>>(uint(ay)%32))^G
*_i32(a,uint32(b)+232)=U<<(uint(ax)%32)|int32(uint32(S)>>(uint(ay)%32))^H
*_i32(a,uint32(b)+228)=T<<(uint(ax)%32)|int32(uint32(U)>>(uint(ay)%32))^F
*_i32(a,uint32(b)+224)=R<<(uint(ax)%32)|int32(uint32(T)>>(uint(ay)%32))^E
*_i32(a,uint32(b)+220)=G<<(uint(ax)%32)|int32(uint32(E)>>(uint(ay)%32))^j
*_i32(a,uint32(b)+216)=H<<(uint(ax)%32)|int32(uint32(G)>>(uint(ay)%32))^i
*_i32(a,uint32(b)+212)=F<<(uint(ax)%32)|int32(uint32(H)>>(uint(ay)%32))^z
*_i32(a,uint32(b)+208)=E<<(uint(ax)%32)|int32(uint32(F)>>(uint(ay)%32))^y
if uint32(ae)<193{az=b4
goto b
}
bv=19
bw=13
*_i32(a,uint32(b)+268)=j<<(uint(bv)%32)|int32(uint32(y)>>(uint(bw)%32))^Z
*_i32(a,uint32(b)+264)=i<<(uint(bv)%32)|int32(uint32(j)>>(uint(bw)%32))^aa
*_i32(a,uint32(b)+260)=z<<(uint(bv)%32)|int32(uint32(i)>>(uint(bw)%32))^ac
*_i32(a,uint32(b)+256)=y<<(uint(bv)%32)|int32(uint32(z)>>(uint(bw)%32))^ab
bx=31
by=1
*_i32(a,uint32(b)+252)=S^(bW<<(uint(bx)%32)|int32(uint32(ab)>>(uint(by)%32)))
*_i32(a,uint32(b)+248)=U^(bX<<(uint(bx)%32)|int32(uint32(Z)>>(uint(by)%32)))
*_i32(a,uint32(b)+244)=T^(bZ<<(uint(bx)%32)|int32(uint32(aa)>>(uint(by)%32)))
*_i32(a,uint32(b)+240)=R^(bY<<(uint(bx)%32)|int32(uint32(ac)>>(uint(by)%32)))
az=b4
b:if az==0{goto o
}
p:fj=az
goto k
h:fm= *_i32(a,uint32(l0)+56)
if 4294967293<uint32(fm-3){goto m
}
goto i
j:g=bK
bR=0
h=bL
bS=co
goto d
n:i=b2
b9=0
j=b3
ca=df
goto f
o:hH= *_i64(a,uint32(b)+8)
d6= *_i32(a,uint32(b)+272)
d7=d6<<4
aD=b+d7
hI= *_i64(a,uint32(aD)+8)
*_i64(a,uint32(b)+8)=hI
hJ= *_i64(a,uint32(b))
hK= *_i64(a,uint32(aD))
*_i64(a,uint32(b))=hK
*_i64(a,uint32(aD)+8)=hH
*_i64(a,uint32(aD))=hJ
if uint32(d6)<3{goto q
}
ce=d7
cf=cn
r:bz=b+cf
k=16
d8=bz+k
d9= *_i32(a,uint32(d8))
aH=b+ce
ea=aH-4
eb= *_i32(a,uint32(ea))
af=24
ec=base.I32_rotl(eb,af)
ed=base.I32_rotl(ec^eb,k)^ec
ag=8
ee=aH-ag
ef= *_i32(a,uint32(ee))
eg=base.I32_rotl(ef,af)
eh=base.I32_rotl(eg^ef,k)^eg
ei=ed^eh
ej=aH-k
ek= *_i32(a,uint32(ej))
el=base.I32_rotl(ek,af)
em=base.I32_rotl(el^ek,k)^el
en=ei^em
bA= -16711936
eo=16711935
ep=aH-12
eq= *_i32(a,uint32(ep))
er=base.I32_rotl(eq,af)
es=base.I32_rotl(er^eq,k)^er^eh
cg=es^em
et=base.I32_rotl(ei^cg,k)
eu=en<<(uint(ag)%32)&bA|int32(uint32(en)>>(uint(ag)%32))&eo^et
ev=eu^cg
*_i32(a,uint32(d8))=ev
ew=bz+28
ex= *_i32(a,uint32(ew))
ch=ed^es
ey=int32(uint32((ch^base.I32_rotr(ch,k))&bA)>>(uint(ag)%32))^base.I32_rotr(ch,ag)
*_i32(a,uint32(ew))=eu^ey
ez=bz+af
eA= *_i32(a,uint32(ez))
eB=et^ey
*_i32(a,uint32(ez))=ev^eB
eC=bz+20
eD= *_i32(a,uint32(eC))
*_i32(a,uint32(eC))=cg^eB
eE=base.I32_rotl(ex,af)
eF=base.I32_rotl(ex^eE,k)^eE
eG=base.I32_rotl(eA,af)
eH=base.I32_rotl(eA^eG,k)^eG
eI=eF^eH
eJ=base.I32_rotl(d9,af)
eK=base.I32_rotl(d9^eJ,k)^eJ
eL=eI^eK
eM=base.I32_rotl(eD,af)
eN=base.I32_rotl(eD^eM,k)^eM^eH
ci=eN^eK
eO=base.I32_rotl(eI^ci,k)
eP=eL<<(uint(ag)%32)&bA|int32(uint32(eL)>>(uint(ag)%32))&eo^eO
eQ=eP^ci
*_i32(a,uint32(ej))=eQ
cj=eN^eF
eR=int32(uint32((cj^base.I32_rotr(cj,k))&bA)>>(uint(ag)%32))^base.I32_rotr(cj,ag)
*_i32(a,uint32(ea))=eP^eR
eS=eR^eO
*_i32(a,uint32(ee))=eQ^eS
*_i32(a,uint32(ep))=ci^eS
eT=ce-k
eU=cf+k
ck=b+eU
if uint32(ck+k)<uint32(aH-32){ce=eT
cf=eU
goto r
}
eV=b+eT
eW=16
bB=ck
bC=eV
eX=eV-eW
eY=ck+eW
s:eZ= *_i32(a,uint32(bB)+28)
bD=24
e0=base.I32_rotl(eZ,bD)
aE=16
e1=base.I32_rotl(e0^eZ,aE)^e0
e2= *_i32(a,uint32(bB)+24)
e3=base.I32_rotl(e2,bD)
e4=base.I32_rotl(e3^e2,aE)^e3
e5=e1^e4
e6= *_i32(a,uint32(eY))
e7=base.I32_rotl(e6,bD)
e8=base.I32_rotl(e7^e6,aE)^e7
e9=e5^e8
aI=8
fa= -16711936
fb= *_i32(a,uint32(bB)+20)
fc=base.I32_rotl(fb,bD)
fd=base.I32_rotl(fc^fb,aE)^fc^e4
cl=fd^e8
fe=base.I32_rotl(e5^cl,aE)
ff=e9<<(uint(aI)%32)&fa|int32(uint32(e9)>>(uint(aI)%32))&16711935^fe
fg=ff^cl
*_i32(a,uint32(eX))=fg
cm=fd^e1
fh=int32(uint32((cm^base.I32_rotr(cm,aE))&fa)>>(uint(aI)%32))^base.I32_rotr(cm,aI)
*_i32(a,uint32(bC-4))=ff^fh
fi=fh^fe
*_i32(a,uint32(bC-aI))=fg^fi
*_i32(a,uint32(bC-12))=cl^fi
goto p
q:bB=b
bC=aD
eX=aD-16
eY=l0+144
goto s
l:Fn17928(m)
a=m.M
hE=m.ExcPending
if hE!=0{goto g
}
Fn17929(m,9119543,25,8411838)
a=m.M
hF=m.ExcPending
if hF!=0{goto g
}
fk=0
Fn17930(m,57,101,fk,fk)
a=m.M
hG=m.ExcPending
if hG==0{return 0
}
g:return 0
}
func Fn20569(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,Z,aa,ab,ac,x,h,ad,ae,y,af,z,n,ag,ah,ai int32
var aj,ak,A,o,i,al,e,B,C,am,p,D,an,q,E,ao int32
var r,F,ap,s,G,aq,t,H,ar,u,I,as,v,J,at,au int32
var K,L,N,av,aw,ax,ay,O,j,az,P,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,Q,aT int32
var R,aU,aV,aW,w,f,g,S,aX,T,k,U,aY,V,aZ,a0 int32
var a1,a2,a3,W,a4,X,c,d,l,a5 int32
var a6,Y,a7 int64
b=0
Z=m.G0
aa=m.G4
if Z-aa<65536{goto j
}
ab=m.G0
m.G0=ab-32
ac= *_i32(a,uint32(l0)+20)
if ac!= -1{goto k
}
O=int32(*_u8(a,uint32(l0)+52))
if O&4==0{goto e
}
j= *_i32(a,uint32(l0)+204)
az= *_i32(a,uint32(l0)+48)
switch az{case 0:goto l
case 1:goto h
default:case 3:f=b
g=b
goto d
}
m:if l3!=0{goto n
}
aP=int32(*_u8(a,uint32(l0)+52))
if aP&1!=0{goto i
}
aQ= *_i32(a,uint32(l0)+12)
if aQ!= -1{goto i
}
Fn17928(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn17929(m,9126649,491,8802135)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Q=0
Fn17930(m,57,119,Q,Q)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
R=0
*_i32(a,uint32(l2))=R
l=R
f:a5=m.G0
m.G0=a5+32
return l
j:base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(l0)+20)= -1
*_i32(a,uint32(l0)+48)=3
*_i32(a,uint32(l2))=d
l=c
goto f
c: *_i32(a,uint32(l0)+48)=2
aX= *_i32(a,uint32(l0)+20)
T=8
k=l4-24
U=l1+T
aY=int32(*_u8(a,uint32(l0)+52))
if aY&1!=0{goto o
}
V=l3
p:aZ= *_i32(a,uint32(l0)+204)
a0= *_i32(a,uint32(aZ)+20)
a1=m.T0[a0].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l0+181,aX,l3+T,k,U,k+V+8,16)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=int32(*_u8(a,uint32(l0)+52))
W=a3&1
if a1==0{goto q
}
if W!=0{goto r
}
X=k
s:c=1
d=X
goto b
k:x=0
h=int32(*_u8(a,uint32(l0)+52))
if h&4==x{c=b
d=x
goto b
}
if l1!=l3{c=b
d=0
goto b
}
if uint32(l4)<24{c=b
d=0
goto b
}
if h&1!=0{goto t
}
K=20
if h&K!=K{c=b
d=0
goto b
}
L=l0+53
N= *_i32(a,uint32(l0)+8)
a7= *_i64(a,uint32(l1))
*_i64(a,uint32(L+N-8))=a7
av= *_i32(a,uint32(l0)+204)
aw= *_i32(a,uint32(av)+4)
ax=m.T0[aw].(func(*base.Module,int32,int32,int32)int32)(m,l0,L,N)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto c
}
c=b
d=0
goto b
t:a6= *_i64(a,uint32(l0)+24)
Y=a6+1
*_i64(a,uint32(l0)+24)=Y
if Y==0{goto u
}
z=20
if h&z!=z{c=b
d=0
goto b
}
n=l0+53
ag= *_i32(a,uint32(l0)+8)
ah= *_i32(a,uint32(l0)+204)
ai= *_i32(a,uint32(ah)+4)
aj=m.T0[ai].(func(*base.Module,int32,int32,int32)int32)(m,l0,n,ag)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{c=b
d=0
goto b
}
A=8
o= *_i32(a,uint32(l0)+8)
if uint32(A)<=uint32(o){goto v
}
i=o
w:if i!=0{goto x
}
y:al= *_i32(a,uint32(l0)+8)
e=n+al
B=1
C=e-B
am=int32(*_u8(a,uint32(C)))
p=am+B
*_u8(a,uint32(C))=uint8(p)
if p&255==p{goto c
}
D=e-2
an=int32(*_u8(a,uint32(D)))
q=an+1
*_u8(a,uint32(D))=uint8(q)
if q&255==q{goto c
}
E=e-3
ao=int32(*_u8(a,uint32(E)))
r=ao+1
*_u8(a,uint32(E))=uint8(r)
if r&255==r{goto c
}
F=e-4
ap=int32(*_u8(a,uint32(F)))
s=ap+1
*_u8(a,uint32(F))=uint8(s)
if s&255==s{goto c
}
G=e-5
aq=int32(*_u8(a,uint32(G)))
t=aq+1
*_u8(a,uint32(G))=uint8(t)
if t&255==t{goto c
}
H=e-6
ar=int32(*_u8(a,uint32(H)))
u=ar+1
*_u8(a,uint32(H))=uint8(u)
if u&255==u{goto c
}
I=e-7
as=int32(*_u8(a,uint32(I)))
v=as+1
*_u8(a,uint32(I))=uint8(v)
if v&255==v{goto c
}
J=e-8
at=int32(*_u8(a,uint32(J)))
au=at+1
*_u8(a,uint32(J))=uint8(au)
goto c
u:Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9126649,593,8667021)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
y=0
Fn17930(m,57,126,y,y)
a=m.M
af=m.ExcPending
if af==0{c=b
d=0
goto b
}
a:return 0
v:i=A
goto w
x:base.MemoryCopy(m,l1,n+o-i,i)
goto y
e:S=0
*_i32(a,uint32(l2))=S
l=S
goto f
d: *_i32(a,uint32(l2))=f
l=g
goto f
h:aF= *_i32(a,uint32(l0)+8)
aG= *_i32(a,uint32(j)+4)
aH=m.T0[aG].(func(*base.Module,int32,int32,int32)int32)(m,l0,l0+53,aF)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{goto e
}
*_i32(a,uint32(l0)+48)=2
goto m
l:if O&1==0{goto e
}
P= *_i32(a,uint32(l0)+8)
if P<12{goto e
}
aA= *_i32(a,uint32(l0)+200)
aB=Fn19282(m,aA,l0+53,P,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB<=0{f=b
g=b
goto d
}
*_i32(a,uint32(l0)+48)=1
aD=int32(*_u8(a,uint32(l0)+52))
aE=aD|8
*_u8(a,uint32(l0)+52)=uint8(aE)
goto h
g:f=w
g=1
goto d
n:if l1==0{goto z
}
aM= *_i32(a,uint32(j)+12)
aN=m.T0[aM].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l3,l4,l1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN!=0{w=l4
goto g
}
f=b
g=b
goto d
z:aJ= *_i32(a,uint32(j)+8)
aK=m.T0[aJ].(func(*base.Module,int32,int32,int32)int32)(m,l0,l3,l4)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK!=0{w=l4
goto g
}
f=b
g=b
goto d
i:aU= *_i32(a,uint32(j)+16)
aV=m.T0[aU].(func(*base.Module,int32,int32)int32)(m,l0,l0+181)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{f=b
g=b
goto d
}
*_i32(a,uint32(l0)+48)=3
w=0
goto g
o:V=l1
goto p
q:if W!=0{c=b
d=0
goto b
}
Fn18832(m,U,k)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
c=b
d=0
goto b
r:X=l4
goto s
}
func Fn22430(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var c,J,g,K,L,N,O,P,y,Q,b,R,h,S,T,U int32
var j,V,W,X,Y,k,Z,z,aa,ab,A,B,C,ac,ad,l int32
var ae,af,ag,ah,ai,n,aj,ak,al,o,am,p,f,an,ao,q int32
var ap,r,i,aq,ar,s,as,t,u,v,D,E,F,w,G,x int32
var at,au,H,av,d,e,aw,ax,ay,I int32
var az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO int64
var aP,aQ int64
c=0
J=m.G0
g=J-16
m.G0=g
*_i32(a,uint32(g)+12)=c
*_i32(a,uint32(g)+8)=c
K= *_i32(a,uint32(l7)+16)
L=Fn17304(m,K)
a=m.M
N=base.I32_div_s(L+7,int32(8))
if N!=l6{goto l
}
b=Fn18826(m,l6,9125875,358)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if b==0{goto m
}
h=Fn19365(m,l6,l5,b,l7,1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if h<=0{goto n
}
if l0==114{goto o
}
if l0!=95{goto d
}
if h!=18{goto d
}
af=int32(*_u8(a,uint32(b)))
if af!=4{goto d
}
ag=int32(*_u8(a,uint32(b)+1))
if ag!=16{goto d
}
if l3!=0{goto p
}
if l2!=16{goto q
}
aN= *_i64(a,uint32(l1))
aO= *_i64(a,uint32(b)+2)
aP= *_i64(a,uint32(l1+8))
aQ= *_i64(a,uint32(b+10))
if aN^aO|(aP^aQ)==0{goto e
}
Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9125875,410,8410867)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
o=0
Fn17930(m,4,104,o,o)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
d=o
e=c
b:aw= *_i32(a,uint32(g)+8)
Fn18831(m,aw,d,9125875,455)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn18831(m,b,l6,9125875,456)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
I=e
r:m.G0=g+16
return I
l:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9125875,353,8410867)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
y=0
Fn17930(m,4,119,y,y)
a=m.M
Q=m.ExcPending
if Q==0{I=c
goto r
}
a:return 0
m:d=0
e=c
goto b
n:d=0
e=c
goto b
e:d=0
e=1
goto b
o:if h!=36{goto s
}
if l3!=0{goto t
}
if l2!=36{goto u
}
z=32
aa= *_i32(a,uint32(b+z))
ab= *_i32(a,uint32(l1+z))
aD= *_i64(a,uint32(b))
aE= *_i64(a,uint32(l1))
A=8
aF= *_i64(a,uint32(b+A))
aG= *_i64(a,uint32(l1+A))
B=16
aH= *_i64(a,uint32(b+B))
aI= *_i64(a,uint32(l1+B))
C=24
aJ= *_i64(a,uint32(b+C))
aK= *_i64(a,uint32(l1+C))
if base.I64_extend_i32_u(aa^ab)|(aD^aE|(aF^aG)|(aH^aI|(aJ^aK)))==0{goto e
}
Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9125875,390,8410867)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
l=0
Fn17930(m,4,104,l,l)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
d=l
e=c
goto b
s:Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9125875,376,8410867)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
j=0
Fn17930(m,4,104,j,j)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d=j
e=c
goto b
t:W= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l3)+32)=W
az= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l3)+24)=az
aA= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l3)+16)=aA
aB= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l3)+8)=aB
aC= *_i64(a,uint32(b))
*_i64(a,uint32(l3))=aC
*_i32(a,uint32(l4))=36
goto e
u:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9125875,385,8410867)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
k=0
Fn17930(m,4,131,k,k)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d=k
e=c
goto b
d:if l3!=0{goto v
}
r=l1
i=l2
w:aq=Fn22429(m,g+8,g+12,l0,r,i)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
s= *_i32(a,uint32(g)+12)
if aq==0{d=s
e=c
goto b
}
if h==s{goto x
}
y:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9125875,441,8410867)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
H=0
Fn17930(m,4,104,H,H)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
d=s
e=c
goto b
p:aL= *_i64(a,uint32(b)+10)
*_i64(a,uint32(l3)+8)=aL
aM= *_i64(a,uint32(b)+2)
*_i64(a,uint32(l3))=aM
*_i32(a,uint32(l4))=16
goto e
q:Fn17928(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn17929(m,9125875,405,8410867)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
n=0
Fn17930(m,4,131,n,n)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d=n
e=c
goto b
v:if l0<=1093{goto z
}
switch l0-1094{case 0,2:goto f
case 1,3:goto g
case 4:goto h
case 5:goto i
default:d=0
e=c
goto b
}
c:if uint32(h)<uint32(f){goto A
}
r=h+b-f
i=f
goto w
i:f=64
goto c
h:f=48
goto c
g:f=32
goto c
f:f=28
goto c
j:f=20
goto c
z:p=16
if l0<=116{goto B
}
switch l0-672{case 0:goto g
case 1:goto h
case 2:goto i
case 3:goto f
default:}
if l0==117{goto j
}
if l0==257{f=p
goto c
}
d=0
e=c
goto b
B:if l0==4{f=p
goto c
}
if l0==64{goto j
}
if l0==95{f=p
goto c
}
d=0
e=c
goto b
A:Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9125875,429,8410867)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
q=0
Fn17930(m,4,143,q,q)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
d=q
e=c
goto b
C:if l3!=0{goto D
}
E:d=h
e=1
goto b
x:as= *_i32(a,uint32(g)+8)
t=0
if h==t{x=t
goto k
}
u=as
v=b
D=h
F:E=int32(*_u8(a,uint32(u)))
F=int32(*_u8(a,uint32(v)))
if E==F{goto G
}
x=E-F
k:if x==0{goto C
}
goto y
G:w=1
G=D-w
if G!=0{u=u+w
v=v+w
D=G
goto F
}
x=t
goto k
D:if i!=0{goto H
}
I: *_i32(a,uint32(l4))=i
goto E
H:base.MemoryCopy(m,l3,r,i)
goto I
}
func Fn22734(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,V,W,X,h,N,O,d,l,c,r,s,n,o,p,q int32
var t,u,v,Y,Z,aa,ab,ac,ad,P,ae,Q,R,af,C,B int32
var ag,ah,ai,w,e,f,x,y,z,A,i,j,k,S,T,aj int32
var ak,al,am,D,an,ao,ap,aq,ar,E,as,at,au,av,aw,F int32
var ax,ay,az,aA,aB,G,aC,aD,aE,aF,H,aG,aH,aI,aJ,aK int32
var I,aL,aM,aN,J,aO,aP,aQ,aR,K,aS,aT,aU,aV,aW,aX int32
var U,aY,aZ,a0,a1,L,a2,b int32
g=0
V=m.G0
W=m.G4
if V-W<65536{goto i
}
X=m.G0
h=X-16
m.G0=h
if l0==0{b=g
goto b
}
N=1
if l1==0{b=N
goto b
}
O= *_i32(a,uint32(l1))
if O==0{b=N
goto b
}
d=l1
l=0
c=O
r=g
s=g
n=g
o=g
p=g
q=g
t=g
u=g
v=g
j:Y=int32(*_u8(a,uint32(c)))
switch Y-105{case 0:goto k
default:w=l
e=r
f=s
x=n
y=o
z=p
A=q
i=t
j=u
k=v
case 2:goto l
case 4:goto m
case 11:goto n
}
d:S=d+20
T= *_i32(a,uint32(S))
if T!=0{d=S
l=w
c=T
r=e
s=f
n=x
o=y
p=z
q=A
t=i
u=j
v=k
goto j
}
if j==0{goto f
}
aj=Fn18900(m,j,h+12)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto o
}
ao= *_i32(a,uint32(l0)+60)
ap= *_i32(a,uint32(h)+12)
if ao==ap{goto f
}
Fn17928(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17929(m,9134790,155,8568432)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
E=0
Fn17930(m,57,105,E,E)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b=E
b:m.G0=h+16
return b
i:base.Wasm_trap_unreachable()
for{}
c:w=l
e=r
f=s
x=n
y=o
z=p
A=q
i=t
j=u
k=v
goto d
e:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9112567,B,8673943)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(h))=c
Fn17930(m,57,252,9040380,h)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
b=0
goto b
n:ac=int32(*_u8(a,uint32(c)+1))
if ac!=108{goto c
}
ad=int32(*_u8(a,uint32(c)+2))
if ad!=115{goto c
}
P=int32(*_u8(a,uint32(c)+3))
if P!=97{goto p
}
Q=int32(*_u8(a,uint32(c)+4))
if Q!=97{goto q
}
R=int32(*_u8(a,uint32(c)+5))
if R!=100{goto r
}
af=int32(*_u8(a,uint32(c)+6))
C=af
g:if C!=0{goto c
}
if q==0{w=l
e=r
f=d
x=n
y=o
z=p
A=d
i=t
j=u
k=v
goto d
}
B=174
goto e
m:ab=Fn37990(m,8413063,c+1)
a=m.M
if ab!=0{goto c
}
if o==0{w=l
e=d
f=s
x=n
y=d
z=p
A=q
i=t
j=u
k=v
goto d
}
B=140
goto e
l:aa=Fn37990(m,8762351,c+1)
a=m.M
if aa!=0{goto c
}
if p==0{w=l
e=r
f=s
x=n
y=o
z=d
A=q
i=t
j=d
k=v
goto d
}
B=129
goto e
k:Z=Fn37990(m,8762365,c+1)
a=m.M
if Z!=0{goto c
}
if l==0{w=d
e=r
f=s
x=n
y=o
z=p
A=q
i=d
j=u
k=v
goto d
}
B=118
goto e
p:if P!=45{goto c
}
ae=Fn37990(m,8742621,c+4)
a=m.M
if ae!=0{goto c
}
if n==0{w=l
e=r
f=s
x=d
y=o
z=p
A=q
i=t
j=u
k=d
goto d
}
B=163
goto e
q:C=97-Q
goto g
r:C=100-R
goto g
a:return 0
f:if i==0{goto h
}
at=Fn18900(m,i,h+12)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto s
}
ay= *_i32(a,uint32(l0)+64)
az= *_i32(a,uint32(h)+12)
if ay==az{goto h
}
Fn17928(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn17929(m,9134790,166,8568432)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
G=0
Fn17930(m,57,109,G,G)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
b=G
goto b
o:Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9134790,151,8568432)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
D=0
Fn17930(m,57,103,D,D)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
b=D
goto b
h:if f!=0{goto t
}
u:if e!=0{goto v
}
w:U=1
if k==0{b=U
goto b
}
aY=Fn18900(m,k,l0+84)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY!=0{b=U
goto b
}
Fn17928(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn17929(m,9134790,195,8568432)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
L=0
Fn17930(m,57,103,L,L)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
b=L
goto b
s:Fn17928(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17929(m,9134790,162,8568432)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
F=0
Fn17930(m,57,103,F,F)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
b=F
goto b
t:aD= *_i32(a,uint32(f)+4)
if aD!=5{goto x
}
aH= *_i32(a,uint32(f)+8)
aI= *_i32(a,uint32(f)+12)
aJ= *_i32(a,uint32(l0)+112)
aK= *_i32(a,uint32(aJ)+12)
I=m.T0[aK].(func(*base.Module,int32,int32,int32)int32)(m,l0,aH,aI)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(h)+12)=I
if I==0{goto y
}
*_i32(a,uint32(l0)+672)=I
goto u
x:Fn17928(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn17929(m,9134790,173,8568432)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
H=0
Fn17930(m,57,103,H,H)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
b=H
goto b
y:Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9134790,178,8568432)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
J=0
Fn17930(m,57,115,J,J)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
b=J
goto b
v:aP= *_i32(a,uint32(e)+4)
if aP!=5{goto z
}
aT= *_i32(a,uint32(e)+8)
aU= *_i32(a,uint32(e)+12)
aV= *_i32(a,uint32(l0)+112)
aW= *_i32(a,uint32(aV)+16)
m.T0[aW].(func(*base.Module,int32,int32,int32))(m,l0,aT,aU)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto w
z:Fn17928(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn17929(m,9134790,186,8568432)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
K=0
Fn17930(m,57,103,K,K)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
b=K
goto b
}
func Fn23034(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,k,ao,ap,aq,d,z,l,A,ar,B,C,p,as,D,E int32
var q,at,F,r,au,G,H,s,av,I,J,t,aw,K,u,ax int32
var L,N,O,v,ay,P,e,f,az,aA,i,aB,w,n,Q,x int32
var R,c,y,S,T,U,V,W,X,Y,Z,aa,aC,ab,h,ac int32
var j,o,ad,ae,af,ag,ah,ai,aj,ak,al,am,b,an int64
g=0
j=0
k=int32(*_u8(a,uint32(l0)))
if k==45{goto e
}
switch k-43{case 0:goto f
default:w=l0
n=k
ad=j
case 5:goto g
}
h:if uint32((n-58)&255)<246{h=g
goto c
}
if n&255==48{goto i
}
c=w
y=n
j:if 10<=uint32((y-48)&255){b=j
goto a
}
ae=base.I64_extend_i32_u(y)&15
S=int32(*_u8(a,uint32(c)+1))
if 9<uint32((S-48)&255){b=ae
goto a
}
af=ae*10+base.I64_extend_i32_u(S)&15
T=int32(*_u8(a,uint32(c)+2))
if 9<uint32((T-48)&255){b=af
goto a
}
ag=af*10+base.I64_extend_i32_u(T)&15
U=int32(*_u8(a,uint32(c)+3))
if 9<uint32((U-48)&255){b=ag
goto a
}
ah=ag*10+base.I64_extend_i32_u(U)&15
V=int32(*_u8(a,uint32(c)+4))
if 9<uint32((V-48)&255){b=ah
goto a
}
ai=ah*10+base.I64_extend_i32_u(V)&15
W=int32(*_u8(a,uint32(c)+5))
if 9<uint32((W-48)&255){b=ai
goto a
}
aj=ai*10+base.I64_extend_i32_u(W)&15
X=int32(*_u8(a,uint32(c)+6))
if 9<uint32((X-48)&255){b=aj
goto a
}
ak=aj*10+base.I64_extend_i32_u(X)&15
Y=int32(*_u8(a,uint32(c)+7))
if 9<uint32((Y-48)&255){b=ak
goto a
}
al=ak*10+base.I64_extend_i32_u(Y)&15
Z=int32(*_u8(a,uint32(c)+8))
if 9<uint32((Z-48)&255){b=al
goto a
}
am=al*10+base.I64_extend_i32_u(Z)&15
aa=int32(*_u8(a,uint32(c)+9))
if 9<uint32((aa-48)&255){b=am
goto a
}
aC=int32(*_u8(a,uint32(c)+10))
if uint32((aC-48)&255)<10{h=g
goto c
}
b=am*10+base.I64_extend_i32_u(aa)&15
a:if 2147483647<b+ad{h=g
goto c
}
if k==45{goto k
}
an=b
l:ab=base.I32_wrap_i64(an)
m: *_i32(a,uint32(l1))=ab
h=1
c:return h
d:aB=int32(*_u8(a,uint32(i)))
w=i
n=aB
ad=o
goto h
e:i=l0+1
o= -1
goto d
f:i=l0+1
o=j
goto d
g:ao=int32(*_u8(a,uint32(l0)+1))
if ao|32!=120{i=l0
o=j
goto d
}
ap=int32(*_u8(a,uint32(l0)+2))
aq=int32(*_u8(a,uint32(ap)+uint32(_consts[105])))
if aq&8==0{i=l0
o=j
goto d
}
d=l0
n:z=d+1
l=int32(*_u8(a,uint32(d+2)))
if l==48{d=z
goto n
}
A=0
ar=int32(*_u8(a,uint32(l)+uint32(_consts[105])))
if ar&8==A{e=A
f=g
goto b
}
B=1
C=(int32(uint32(base.I32_extend8_s(l<<(uint(B)%32)))>>7)&9+l)&15
p=int32(*_u8(a,uint32(d+3)))
as=int32(*_u8(a,uint32(p)+uint32(_consts[105])))
if as&8==0{e=C
f=B
goto b
}
D=4
E=(int32(uint32(base.I32_extend8_s(p<<1))>>7)&9+p)&15|C<<(uint(D)%32)
q=int32(*_u8(a,uint32(d+D)))
at=int32(*_u8(a,uint32(q)+uint32(_consts[105])))
if at&8==0{goto o
}
F=(int32(uint32(base.I32_extend8_s(q<<1))>>7)&9+q)&15|E<<4
r=int32(*_u8(a,uint32(d+5)))
au=int32(*_u8(a,uint32(r)+uint32(_consts[105])))
if au&8==0{e=F
f=3
goto b
}
G=4
H=(int32(uint32(base.I32_extend8_s(r<<1))>>7)&9+r)&15|F<<(uint(G)%32)
s=int32(*_u8(a,uint32(d+6)))
av=int32(*_u8(a,uint32(s)+uint32(_consts[105])))
if av&8==0{e=H
f=G
goto b
}
I=7
J=(int32(uint32(base.I32_extend8_s(s<<1))>>(uint(I)%32))&9+s)&15|H<<4
t=int32(*_u8(a,uint32(d+I)))
aw=int32(*_u8(a,uint32(t)+uint32(_consts[105])))
if aw&8==0{goto p
}
K=(int32(uint32(base.I32_extend8_s(t<<1))>>7)&9+t)&15|J<<4
ac=8
u=int32(*_u8(a,uint32(d+ac)))
ax=int32(*_u8(a,uint32(u)+uint32(_consts[105])))
if ax&ac==0{e=K
f=6
goto b
}
L=7
N=9
O=(int32(uint32(base.I32_extend8_s(u<<1))>>(uint(L)%32))&N+u)&15|K<<4
v=int32(*_u8(a,uint32(d+N)))
ay=int32(*_u8(a,uint32(v)+uint32(_consts[105])))
if ay&8==0{e=O
f=L
goto b
}
P=O<<4
if P<0{h=g
goto c
}
e=P|(int32(uint32(base.I32_extend8_s(v<<1))>>7)&9+v)&15
f=8
b:az=int32(*_u8(a,uint32(z+f+1)))
aA=int32(*_u8(a,uint32(az)+uint32(_consts[105])))
if aA&8==0{ab=e
goto m
}
h=g
goto c
o:e=E
f=2
goto b
p:e=J
f=5
goto b
i:Q=w
q:x=Q+1
R=int32(*_u8(a,uint32(x)))
if R==48{Q=x
goto q
}
c=x
y=R
goto j
k:an=0-b
goto l
}
func Fn23592(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var an,b,ao,ap,aq,t,ar,as,at,au,J,i,av,u,aw,v int32
var w,K,ax,L,ay,x,N,az,g,O,P,h,Q,R,S,aA int32
var T,aB,y,U,V,W,aC,X,j,z,d,A,B,aD,c,C int32
var aE,Y,D,aF,E,aG,Z,aH,aI,aJ,aK,aL,aM,k,aN,F int32
var l,aa,e,ab,aO,n,o,p,aP,aQ,aR,G,H,ac,ad,ae int32
var I,af,aS,ag,ah,ai,q,aT,aU,r,aV,aW,aX,s,f,aj int32
var ak,al,am,aY,aZ int32
_=aI
an=m.G0
b=an-32
m.G0=b
ao= *_i32(a,uint32(l0)+8)
Fn23494(m,ao,l2,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=int32(*_u8(a,uint32(l2)+28))
if aq&64==0{goto b
}
t= *_i32(a,uint32(l0)+8)
ar= *_i32(a,uint32(t))
as=int32(*_u8(a,uint32(ar)+87))
if as==0{goto i
}
i=28167352
j:av=int32(*_u8(a,uint32(i)))
switch av-97{case 0:goto k
case 1:goto l
default:}
b:g=int32(*_i16(a,uint32(l2)+34))
if g<=0{goto d
}
O= *_i32(a,uint32(l2)+4)
P=0
if g!=1{goto m
}
U=P
n:V=O+U*12
W=int32(*_u16(a,uint32(V)+10))
if W&96==0{goto d
}
aC=W|128
*_u16(a,uint32(V)+10)=uint16(aC)
d: *_i32(a,uint32(l0)+56)=0-l1
*_i64(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)=15661
*_i32(a,uint32(b)+28)=l2
X=g
o:if base.I32_extend16_s(X)<=0{goto f
}
j=0
z=j
d=j
A=j
B=j
p:aD= *_i32(a,uint32(l2)+4)
c=aD+d*12
C=int32(*_u16(a,uint32(c)+10))
if C&128==0{s=z
f=B
goto g
}
aE=C|256
*_u16(a,uint32(c)+10)=uint16(aE)
Y=0
*_u16(a,uint32(b)+24)=uint16(Y)
D=int32(*_u16(a,uint32(c)+8))
if D==Y{goto c
}
aF=int32(*_u8(a,uint32(l2)+43))
if aF!=0{goto c
}
E= *_i32(a,uint32(l2)+52)
if E==0{goto c
}
aG= *_i32(a,uint32(E))
if aG<D{goto c
}
Z= *_i32(a,uint32(E+D<<4-8))
if Z!=0{goto q
}
c:aH=C&65279
*_u16(a,uint32(c)+10)=uint16(aH)
r:k=base.I32_extend16_s(d)
if k<0{r=k
goto e
}
aN= *_i32(a,uint32(l2)+28)
if aN&32==0{r=k
goto e
}
F= *_i32(a,uint32(l2)+4)
if d&65535==0{goto s
}
l=0
if 3<=uint32(d-1){goto t
}
ac=l
ad=l
u:ae=ac
I=F+ad*12+10
af=A&3
v:aS=int32(*_u16(a,uint32(I)))
ag=1
ah=int32(uint32(aS^-1)>>5)&ag+ae
ai=af-ag
if ai!=0{ae=ah
I=I+12
af=ai
goto v
}
q=ah
h:aT=int32(*_u8(a,uint32(F+k*12)+10))
if aT&32==0{goto w
}
aU=int32(*_u16(a,uint32(l2)+36))
r=aU+(d-q)
e:Fn23639(m,l0,l2,c,l1+base.I32_extend16_s(r))
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=int32(*_u16(a,uint32(c)+10))
aX=aW&65407
*_u16(a,uint32(c)+10)=uint16(aX)
s=1
f=B
g:aj=1
ak=d+aj
al=int32(*_i16(a,uint32(l2)+34))
if ak<al{z=s
d=ak
A=A+aj
B=f
goto p
}
if s!=0{goto x
}
am=0
y:if am!=0{X=al
goto o
}
if f==0{goto f
}
aY= *_i32(a,uint32(f))
*_i32(a,uint32(b))=aY
Fn22913(m,l0,9590342,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
f: *_i32(a,uint32(l0)+56)=0
m.G0=b+32
return
a:return
i:at= *_i32(a,uint32(t)+104)
au= *_i32(a,uint32(t)+108)
J=20
i=at+au*J-J
goto j
k: *_i32(a,uint32(i)+12)=1
goto b
l:u= *_i32(a,uint32(i)+16)
aw=int32(*_u8(a,uint32(u)))
if aw==0{goto b
}
v=0
w=10
K=u
z:ax= *_i32(a,uint32(l2)+4)
L=int32(*_u16(a,uint32(ax+w)))
if L&32==0{goto A
}
x=v
B:N=x+u
az=int32(*_u8(a,uint32(N)))
if az!=0{v=x
w=w+12
K=N
goto z
}
goto b
A:if L&64!=0{goto C
}
D:x=v+1
goto B
C:ay=64
*_u8(a,uint32(K))=uint8(ay)
goto D
m:h=O+22
Q=P
E:R=h-12
S=int32(*_u16(a,uint32(R)))
if S&96!=0{goto F
}
G:T=int32(*_u16(a,uint32(h)))
if T&96!=0{goto H
}
I:y=Q+2
if g&32766!=y{h=h+24
Q=y
goto E
}
if g&1==0{goto d
}
U=y
goto n
F:aA=S|128
*_u16(a,uint32(R))=uint16(aA)
goto G
H:aB=T|128
*_u16(a,uint32(h))=uint16(aB)
goto I
q:aI=Fn23462(m,b+4,Z)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=int32(*_u16(a,uint32(c)+10))
aL=aK&65279
*_u16(a,uint32(c)+10)=uint16(aL)
aM=int32(*_u16(a,uint32(b)+24))
if aM&128==0{goto r
}
s=z
f=c
goto g
s:q=0
goto h
t:aa=l
e=F+46
ab=l
J:aO=int32(*_u16(a,uint32(e-36)))
n= -1
o=5
p=1
aP=int32(*_u16(a,uint32(e-24)))
aQ=int32(*_u16(a,uint32(e-12)))
aR=int32(*_u16(a,uint32(e)))
G=int32(uint32(aO^n)>>(uint(o)%32))&p+aa+int32(uint32(aP^n)>>(uint(o)%32))&p+int32(uint32(aQ^n)>>(uint(o)%32))&p+int32(uint32(aR^n)>>(uint(o)%32))&p
H=ab+4
if d&2147450876!=H{aa=G
e=e+48
ab=H
goto J
}
if d&3==0{q=G
goto h
}
ac=G
ad=H
goto u
w:r=q
goto e
x:am=f
goto y
}
func Fn23966(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var A,T,U,c int64
var V,W,X,b,B,Y,Z,aa,d,r,ab,ac,C,i,ad,ae int32
var af,ag,j,k,D,E,ah,ai,aj,ak,n,s,l,F,G,al int32
var am,an,ao,o,ap,p,aq,ar,as,t,at,au,u,av,H,aw int32
var ax,ay,az,aA,aB,aC,aD,f,aE,v,aF,aG,I,aH,J,g int32
var K,L,N,aI,O,aJ,P,aK,w,aL,aM,Q,R,aN,q,x int32
var aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,e,aY,aZ,S,y,a0 int32
var h,a1 int32
var z float64
_,_,_,_=Z,ag,aS,aU
A=0
V=m.G0
W=m.G4
if V-W<65536{goto o
}
X=m.G0
b=X-112
m.G0=b
if l3!=3{goto p
}
d= *_i32(a,uint32(l4))
r=int32(*_u16(a,uint32(d)+16))
if r&36!=0{goto q
}
if r&8!=0{goto r
}
if r&18==0{c=A
goto b
}
ab= *_i32(a,uint32(d)+8)
if ab==0{c=A
goto b
}
ac=m.G0
C=16
i=ac-C
m.G0=i
*_i64(a,uint32(i)+8)=0
ad= *_i32(a,uint32(d)+8)
ae= *_i32(a,uint32(d)+12)
af=int32(*_u8(a,uint32(d)+18))
ag=Fn23037(m,ad,i+8,ae,af)
a=m.M
U= *_i64(a,uint32(i)+8)
m.G0=i+C
c=U
b:j=0
base.MemoryFill(m,b+44,j,int32(68))
k= *_i32(a,uint32(l4)+4)
if k==j{n=j
goto e
}
D=int32(*_u16(a,uint32(k)+16))
E=514
if D&E!=E{goto h
}
ah=int32(*_u8(a,uint32(k)+18))
if ah!=1{goto h
}
ai= *_i32(a,uint32(k)+8)
n=ai
e:s=base.I32_wrap_i64(c)
*_i32(a,uint32(b)+52)=n
l= *_i32(a,uint32(l4)+8)
if l==0{o=j
goto f
}
F=int32(*_u16(a,uint32(l)+16))
G=514
if F&G!=G{goto i
}
al=int32(*_u8(a,uint32(l)+18))
if al!=1{goto i
}
am= *_i32(a,uint32(l)+8)
o=am
f: *_i32(a,uint32(b)+48)= -1
*_i32(a,uint32(b)+56)=o
ap= *_i32(a,uint32(l0)+44)
p=m.T0[ap].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,s,b+60,b- -64)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if p==25{goto s
}
as= *_i32(a,uint32(b)+60)
if as==0{e=p
goto j
}
t=0
*_i32(a,uint32(b)+40)=t
*_i32(a,uint32(b)+36)=t
if p==t{goto t
}
u=p
u:if u!=0{f=u
goto k
}
av= *_i32(a,uint32(l0)+88)
H=m.T0[av].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,s,b+40,b+36)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if H!=0{f=H
goto k
}
ax= *_i32(a,uint32(b)+60)
ay= *_i32(a,uint32(b)+64)
az= *_i32(a,uint32(b)+40)
aA= *_i32(a,uint32(b)+36)
aB= *_i32(a,uint32(l0)+92)
aC=m.T0[aB].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l1,ax,ay,az,aA,b+44,15691)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
f=aC
k:aE= *_i32(a,uint32(b)+104)
if aE==0{g=f
goto g
}
if f!=0{g=f
goto g
}
v= *_i32(a,uint32(b)+56)
if v==0{g=f
goto g
}
aF=Fn37997(m,v)
a=m.M
*_i32(a,uint32(b)+20)=aF
*_i32(a,uint32(b)+24)=v
aG= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+16)=aG
I=Fn22877(m,8604520,b+16)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(b)+108)=I
if I!=0{goto v
}
J=7
w:g=J
g:if g!=0{goto l
}
K= *_i32(a,uint32(b)+60)
if K==0{goto l
}
L= *_i32(a,uint32(b)+100)
N=K+L
aI= *_i32(a,uint32(b)+64)
O=aI-L
if O<0{goto x
}
P=O
y:aK= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b))=aK
*_i32(a,uint32(b)+4)=P
*_i32(a,uint32(b)+8)=N
w=Fn22877(m,8604520,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(b)+108)=w
if w!=0{Q=w
goto m
}
q=7
n:x= *_i32(a,uint32(b)+108)
if x==0{e=q
goto j
}
aO= *(*int32)(unsafe.Add(a,_consts[106]))
if aO!=0{goto z
}
A:aW= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[aW].(func(*base.Module,int32))(m,x)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
e=q
j:if e==0{goto d
}
*_i32(a,uint32(l2)+20)=e
aY= *_i32(a,uint32(l2))
aZ=int32(*_u8(a,uint32(aY)+16))
if aZ&1==0{goto d
}
switch e-100{case 0:goto B
case 1:goto C
default:}
if e==516{h=9269090
goto c
}
S=8646069
y=e&255
if 28<uint32(y){h=S
goto c
}
if int32(1)<<(uint(y)%32)&21037060!=0{h=S
goto c
}
a0= *_i32(a,uint32(y<<2)+uint32(_consts[108]))
h=a0
c:Fn22991(m,l2,h,-1,1,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
d:m.G0=b+112
return
o:base.Wasm_trap_unreachable()
for{}
p:B=1
*_i32(a,uint32(l2)+20)=B
Y= *_i32(a,uint32(l2))
Z=Fn22917(m,Y,9551900,-1,B,-1)
a=m.M
aa=m.ExcPending
if aa==0{goto d
}
a:return
q:T= *_i64(a,uint32(d))
c=T
goto b
r:z= *_f64(a,uint32(d))
if base.F64_lt(z,float64(-9.223372036854775e+18))!=0{goto D
}
if base.F64_gt(z,float64(9.223372036854775e+18))!=0{goto E
}
c=base.I64_trunc_sat_f64_s(z)
goto b
D:c=int64(-9223372036854775807-1)
goto b
E:c=9223372036854775807
goto b
h:if D&1!=0{n=0
goto e
}
aj=Fn22866(m,k,1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
n=aj
goto e
i:if F&1!=0{o=j
goto f
}
an=Fn22866(m,l,1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
o=an
goto f
s:Fn22991(m,l2,9844351,-1,1,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto d
t:at=Fn24181(m,l0,l1,s,b+68)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
u=at
goto u
v:J=0
goto w
m:R= -1
Fn22991(m,l2,Q,R,1,R)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
q=0
goto n
l:if g!=0{q=g
goto n
}
aM= *_i32(a,uint32(b)+108)
Q=aM
goto m
x:aJ=Fn37997(m,N)
a=m.M
P=aJ
goto y
z:aP= *(*int32)(unsafe.Add(a,_consts[109]))
aQ=m.T0[aP].(func(*base.Module,int32)int32)(m,x)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=28166848
aT= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[110]))=aT-aQ
aU=28166884
aV= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=aV-1
goto A
C:h=8953956
goto c
B:h=8953370
goto c
}
func Fn24102(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var cy,cz,cA,r,W,aJ,cB,cC,cD,cE,cF,aK,cG,aL,aM,aN int32
var X,cH,cI,aO,cJ,e,v,cK,cL,cM,g,h,Y,aP,aQ,aR int32
var Z,aS,w,aT,G,aU,aa,aV,aW,ab,H,aX,aY,aZ,a0,a1 int32
var a2,cN,a3,i,cO,I,cP,j,cQ,cR,cS,a4,a5,a6,ac,a7 int32
var cT,a8,ad,cU,cV,cW,J,a9,ae,ba,bb,bc,cX,cY,af,ag int32
var ah,bd,be,cZ,x,c0,bf,bg,c1,c,bh,ai,bi,bj,bk,k int32
var aj,bl,bm,bn,ak,bo,y,bp,K,bq,al,br,bs,am,L,bt int32
var bu,bv,bw,bx,c2,by,c3,N,d,bz,an,bA,bB,bC,l,ao int32
var bD,bE,bF,ap,bG,z,bH,O,bI,aq,bJ,bK,ar,P,bL,bM int32
var bN,bO,bP,bQ,c4,bR,n,c5,Q,R,bS,bT,c6,as,c7,b int32
var s,A,u,c8,c9,bU,bV,da,db,dc,B,t,bW,at,bX,dd int32
var de,bY,df,bZ,dg,dh,b0,C,b1,b2,au,b3,b4,f,di,av int32
var aw,dj,b5,dk,dl,dm,ax,dn,do,b6,b7,dp,ay,dq,dr,ds int32
var dt,du,dv,dw,dx,dy,dz,o,az,b8,b9,ca,aA,cb,D,cc int32
var S,cd,aB,ce,cf,aC,T,cg,ch,ci,cj,ck,cl,dA,cm,p int32
var dB,U,dC,q,dD,dE,dF,cn,co,cp,aD,cq,dG,cr,aE,dH int32
var dI,dJ,V,cs,aF,ct,cu,cv,dK,dL,aG,aH,aI,cw,cx,dM int32
var E int32
var dN,dO,F int64
_,_,_=de,du,dw
cy=m.G0
cz=m.G4
if cy-cz<65536{goto t
}
cA=m.G0
r=cA-16
m.G0=r
W= *_i32(a,uint32(l1)+24)
aJ=1
cB= *_i32(a,uint32(l1))
if cB==0{e=W
v=aJ
goto g
}
cC= *_i32(a,uint32(l1)+12)
cD= *_i32(a,uint32(cC)+8)
if W<cD{goto u
}
Fn24085(m,l0,l1)
a=m.M
cE=m.ExcPending
if cE!=0{goto e
}
cF= *_i32(a,uint32(l0)+44)
if cF!=0{goto f
}
aK= *_i32(a,uint32(l1)+12)
if aK==0{goto f
}
*_i64(a,uint32(l1)+88)=0
cG= *_i32(a,uint32(l1))
if cG==0{goto v
}
aL=aK
w:aM= *_i32(a,uint32(aL)+8)
aN=base.B2i32(aM<5)
X=4
if X<aM{e=X
v=aN
goto g
}
Fn24085(m,l0,l1)
a=m.M
cH=m.ExcPending
if cH!=0{goto e
}
cI= *_i32(a,uint32(l0)+44)
if cI!=0{goto f
}
aO= *_i32(a,uint32(l1)+12)
if aO==0{goto f
}
*_i64(a,uint32(l1)+88)=0
cJ= *_i32(a,uint32(l1))
if cJ!=0{aL=aO
goto w
}
e=X
v=aN
g:cK= *_i32(a,uint32(l1)+52)
if e<cK{goto x
}
c0=int32(*_u8(a,uint32(l1)+4))
if c0&1!=0{goto m
}
if v==0{goto y
}
as= *_i32(a,uint32(l0)+12)
c7= *_i32(a,uint32(as)+16)
b= *_i32(a,uint32(c7)+4)
*_i32(a,uint32(as)+16)=b
if b==0{goto m
}
s= *_i32(a,uint32(b)+20)
A= *_i32(a,uint32(b)+12)
if A==0{goto z
}
u= *_i32(a,uint32(b)+16)
c8= *_i32(a,uint32(as))
if c8==1{goto A
}
dc=int32(*_u8(a,uint32(b)+24))
B=u+(A^ -1)
t=dc+B<<1
if t<=127{goto B
}
if 16384<=uint32(t){goto C
}
if B!=0{goto D
}
E:df= *_i32(a,uint32(b)+12)
bZ=b+df
dg=t&127
*_u8(a,uint32(bZ)+1)=uint8(dg)
dh=int32(uint32(t)>>7)|128
*_u8(a,uint32(bZ))=uint8(dh)
b0=2
F:C=u+b0-1
h:b1=0
*_u16(a,uint32(b)+24)=uint16(b1)
*_i32(a,uint32(b)+12)=b1
*_i32(a,uint32(b)+16)=C
z:b2=0
*_i32(a,uint32(l1)+76)=b2
au= *_i32(a,uint32(l1)+12)
b3=40
b4=b+b3
f=s+b4
*_i32(a,uint32(au))=f
di= *_i32(a,uint32(b)+16)
av=di-s-b3
*_i32(a,uint32(au)+8)=av
*_i32(a,uint32(au)+4)=av
*_i32(a,uint32(l1)+52)=av
if s==b2{goto n
}
aw= *_i32(a,uint32(l1)+80)
if uint32(s)<=uint32(aw){goto G
}
if aw!=0{goto H
}
b5=64
I:F=base.I64_extend_i32_s(b5)
J:if uint64(F)<uint64(base.I64_extend_i32_u(s)){F=F<<1
goto J
}
dk= *_i32(a,uint32(l1)+72)
dl=Fn22857(m)
a=m.M
dm=m.ExcPending
if dm!=0{goto e
}
if dl!=0{goto o
}
ax=Fn22861(m,dk,F)
a=m.M
dn=m.ExcPending
if dn!=0{goto e
}
if ax==0{goto o
}
*_i32(a,uint32(l1)+72)=ax
*_u32(a,uint32(l1)+80)=uint32(F)
do= *_i32(a,uint32(l1)+76)
b6=ax
b7=do
K:if s!=0{goto L
}
M:dp= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(l1)+76)=dp+s
n:o=l1+88
az=int32(*_i8(a,uint32(f)))
if 0<=az{goto N
}
b8=255
b9=az&b8
ca=int32(*_i8(a,uint32(f)+1))
aA=ca&b8
if 0<=ca{goto O
}
cb=int32(*_i8(a,uint32(f)+2))
D=(cb&127|b9<<14)&2080895
if 0<=cb{goto P
}
cc=int32(*_i8(a,uint32(f)+3))
S=(aA<<14|cc&127)&2080895
if 0<=cc{goto Q
}
cd=int32(*_u8(a,uint32(f)+4))
aB=cd|D<<14
ce=base.I32_extend8_s(cd)
if 0<=ce{goto R
}
cf=int32(*_i8(a,uint32(f)+5))
aC=cf&255|S<<14
T=S|D<<7
if 0<=cf{goto S
}
cg=int32(*_i8(a,uint32(f)+6))
ch=cg&255|aB<<14
if 0<=cg{goto T
}
cj=int32(*_i8(a,uint32(f)+7))
ck=cj&255|aC<<14
cl=ch&2080895
if 0<=cj{goto U
}
dA=int32(*_u8(a,uint32(f)+8))
cm=15
*_i64(a,uint32(o))=base.I64_extend_i32_u(ck<<8&532709120|(dA|cl<<(uint(cm)%32)))|base.I64_extend_i32_u(int32(uint32(ce)>>3)&cm|T<<4)<<32
p=9
a: *_i64(a,uint32(l1)+24)=base.I64_extend_i32_u(p)
V:if l2!=0{goto W
}
X:dB=m.G0
U=dB-16
m.G0=U
dC= *_i32(a,uint32(l0)+44)
if dC==0{goto Y
}
Z:m.G0=U+16
f:m.G0=r+16
return
t:base.Wasm_trap_unreachable()
for{}
u:e=W
v=0
goto g
e:return
v:e=4
v=aJ
goto g
x:cL= *_i32(a,uint32(l1)+12)
cM= *_i32(a,uint32(cL))
g=cM+e
h=r+8
Y=int32(*_i8(a,uint32(g)))
if 0<=Y{goto aa
}
aP=255
aQ=Y&aP
aR=int32(*_i8(a,uint32(g)+1))
Z=aR&aP
if 0<=aR{goto ab
}
aS=int32(*_i8(a,uint32(g)+2))
w=(aS&127|aQ<<14)&2080895
if 0<=aS{goto ac
}
aT=int32(*_i8(a,uint32(g)+3))
G=(Z<<14|aT&127)&2080895
if 0<=aT{goto ad
}
aU=int32(*_u8(a,uint32(g)+4))
aa=aU|w<<14
aV=base.I32_extend8_s(aU)
if 0<=aV{goto ae
}
aW=int32(*_i8(a,uint32(g)+5))
ab=aW&255|G<<14
H=G|w<<7
if 0<=aW{goto af
}
aX=int32(*_i8(a,uint32(g)+6))
aY=aX&255|aa<<14
if 0<=aX{goto ag
}
a0=int32(*_i8(a,uint32(g)+7))
a1=a0&255|ab<<14
a2=aY&2080895
if 0<=a0{goto ah
}
cN=int32(*_u8(a,uint32(g)+8))
a3=15
*_i64(a,uint32(h))=base.I64_extend_i32_u(a1<<8&532709120|(cN|a2<<(uint(a3)%32)))|base.I64_extend_i32_u(int32(uint32(aV)>>3)&a3|H<<4)<<32
i=9
b: *_i64(a,uint32(l1)+24)=base.I64_extend_i32_s(i+e)
dN= *_i64(a,uint32(l1)+88)
dO= *_i64(a,uint32(r)+8)
*_i64(a,uint32(l1)+88)=dN+dO
cO=m.G0
I=cO-16
m.G0=I
cP= *_i32(a,uint32(l0)+44)
if cP==0{goto ai
}
aj:m.G0=I+16
goto f
aa: *_i64(a,uint32(h))=base.I64_extend_i32_u(Y)&255
i=1
goto b
ab: *_i64(a,uint32(h))=base.I64_extend_i32_u(aQ<<7&16256|Z)
i=2
goto b
ac: *_i64(a,uint32(h))=base.I64_extend_i32_u(w|Z<<7&16256)
i=3
goto b
ad: *_i64(a,uint32(h))=base.I64_extend_i32_u(G|w<<7)
i=4
goto b
ae: *_i64(a,uint32(h))=base.I64_extend_i32_u(aa|G<<7)|base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
i=5
goto b
af: *_i64(a,uint32(h))=base.I64_extend_i32_u(ab|aa<<7&266354560)|base.I64_extend_i32_u(int32(uint32(H)>>18))<<32
i=6
goto b
ag:aZ=7
*_i64(a,uint32(h))=base.I64_extend_i32_u(aY&-266354561|ab<<(uint(aZ)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(H)>>11))<<32
i=aZ
goto b
ah: *_i64(a,uint32(h))=base.I64_extend_i32_u(a1&-266354561|a2<<7)|base.I64_extend_i32_u(int32(uint32(H)>>4))<<32
i=8
goto b
ai:j= *_i32(a,uint32(l1)+24)
cQ= *_i32(a,uint32(l0))
cR= *_i32(a,uint32(cQ)+68)
if cR==1{goto ak
}
cV= *_i32(a,uint32(l1)+12)
cW= *_i32(a,uint32(cV))
J=cW+j
a9=int32(*_i8(a,uint32(J)))
ae=a9&255
if 0<=a9{goto al
}
ba=int32(*_i8(a,uint32(J)+1))
bb=ba&255
if 0<=ba{goto am
}
bc=int32(*_i8(a,uint32(J)+2))
if 0<=bc{goto an
}
cX=Fn24086(m,J,I+8)
a=m.M
cY= *_i32(a,uint32(I)+8)
af=cX
ag=cY&2147483647
p:ah=ag
bd=af+j
ao:be=1
*_i32(a,uint32(l1)+96)=int32(uint32(ah)>>(uint(be)%32))
cZ=ah&be
*_u8(a,uint32(l1)+100)=uint8(cZ)
x=bd
i: *_i64(a,uint32(l1)+24)=base.I64_extend_i32_s(x)
goto aj
ak:cS=0
*_u8(a,uint32(l1)+100)=uint8(cS)
*_i32(a,uint32(l1)+96)=1
a4= *_i32(a,uint32(l1)+52)
a5= *_i32(a,uint32(l1)+12)
a6= *_i32(a,uint32(a5)+8)
if a4<a6{goto ap
}
ac=a6
aq:if ac<=j{goto ar
}
a7= *_i32(a,uint32(a5))
cT=int32(*_u8(a,uint32(a7+j)))
if cT!=0{goto as
}
a8=1
*_u8(a,uint32(l1)+100)=uint8(a8)
ad=j+a8
if ac<=ad{goto q
}
cU=int32(*_u8(a,uint32(ad+a7)))
if cU!=0{goto q
}
*_i32(a,uint32(l1)+96)=1
x=j+2
goto i
ap:ac=a4
goto aq
ar:x=j
goto i
as:x=j
goto i
q: *_i32(a,uint32(l1)+96)=0
x=ad
goto i
al:ah=ae
bd=j+1
goto ao
am:af=2
ag=ae<<7&16256|bb
goto p
an:af=3
ag=bb<<7&16256|ae<<14&2080768|bc
goto p
o: *_i32(a,uint32(l0)+44)=7
goto n
m:ay= *_i32(a,uint32(l1)+12)
if ay!=0{goto at
}
au: *_i32(a,uint32(l1)+12)=0
goto f
y:bf= *_i32(a,uint32(l1)+12)
bg= *_i32(a,uint32(bf))
c1= *_i32(a,uint32(bf)+8)
c=bg+c1
bh=int32(*_i8(a,uint32(c)))
ai=bh&255
if 0<=bh{N=ai
goto k
}
bi=int32(*_i8(a,uint32(c)+1))
bj=bi&255
if 0<=bi{goto av
}
bk=int32(*_i8(a,uint32(c)+2))
if 0<=bk{goto aw
}
k=r+8
aj=int32(*_i8(a,uint32(c)))
if 0<=aj{goto ax
}
bl=255
bm=aj&bl
bn=int32(*_i8(a,uint32(c)+1))
ak=bn&bl
if 0<=bn{goto ay
}
bo=int32(*_i8(a,uint32(c)+2))
y=(bo&127|bm<<14)&2080895
if 0<=bo{goto az
}
bp=int32(*_i8(a,uint32(c)+3))
K=(ak<<14|bp&127)&2080895
if 0<=bp{goto aA
}
bq=int32(*_u8(a,uint32(c)+4))
al=bq|y<<14
br=base.I32_extend8_s(bq)
if 0<=br{goto aB
}
bs=int32(*_i8(a,uint32(c)+5))
am=bs&255|K<<14
L=K|y<<7
if 0<=bs{goto aC
}
bt=int32(*_i8(a,uint32(c)+6))
bu=bt&255|al<<14
if 0<=bt{goto aD
}
bv=int32(*_i8(a,uint32(c)+7))
bw=bv&255|am<<14
bx=bu&2080895
if 0<=bv{goto aE
}
c2=int32(*_u8(a,uint32(c)+8))
by=15
*_i64(a,uint32(k))=base.I64_extend_i32_u(bw<<8&532709120|(c2|bx<<(uint(by)%32)))|base.I64_extend_i32_u(int32(uint32(br)>>3)&by|L<<4)<<32
c:c3= *_i32(a,uint32(r)+8)
N=c3&2147483647
k:if e!=N{goto aF
}
bS=0
bT=e
aG: *_i64(a,uint32(l1)+24)=base.I64_extend_i32_s(bT)
Fn24104(m,l0,l1,bS)
a=m.M
c6=m.ExcPending
if c6!=0{goto e
}
goto V
av:N=ai<<7&16256|bj
goto k
aw:N=bj<<7&16256|ai<<14&2080768|bk
goto k
ax: *_i64(a,uint32(k))=base.I64_extend_i32_u(aj)&255
goto c
ay: *_i64(a,uint32(k))=base.I64_extend_i32_u(bm<<7&16256|ak)
goto c
az: *_i64(a,uint32(k))=base.I64_extend_i32_u(y|ak<<7&16256)
goto c
aA: *_i64(a,uint32(k))=base.I64_extend_i32_u(K|y<<7)
goto c
aB: *_i64(a,uint32(k))=base.I64_extend_i32_u(al|K<<7)|base.I64_extend_i32_u(int32(uint32(y)>>18))<<32
goto c
aC: *_i64(a,uint32(k))=base.I64_extend_i32_u(am|al<<7&266354560)|base.I64_extend_i32_u(int32(uint32(L)>>18))<<32
goto c
aD: *_i64(a,uint32(k))=base.I64_extend_i32_u(bu&-266354561|am<<7&266354560)|base.I64_extend_i32_u(int32(uint32(L)>>11))<<32
goto c
aE: *_i64(a,uint32(k))=base.I64_extend_i32_u(bw&-266354561|bx<<7)|base.I64_extend_i32_u(int32(uint32(L)>>4))<<32
goto c
aF:d=e+bg
bz=int32(*_i8(a,uint32(d)))
an=bz&255
if 0<=bz{Q=an
R=1
goto l
}
bA=int32(*_i8(a,uint32(d)+1))
bB=bA&255
if 0<=bA{goto aH
}
bC=int32(*_i8(a,uint32(d)+2))
if 0<=bC{goto aI
}
l=r+8
ao=int32(*_i8(a,uint32(d)))
if 0<=ao{goto aJ
}
bD=255
bE=ao&bD
bF=int32(*_i8(a,uint32(d)+1))
ap=bF&bD
if 0<=bF{goto aK
}
bG=int32(*_i8(a,uint32(d)+2))
z=(bG&127|bE<<14)&2080895
if 0<=bG{goto aL
}
bH=int32(*_i8(a,uint32(d)+3))
O=(ap<<14|bH&127)&2080895
if 0<=bH{goto aM
}
bI=int32(*_u8(a,uint32(d)+4))
aq=bI|z<<14
bJ=base.I32_extend8_s(bI)
if 0<=bJ{goto aN
}
bK=int32(*_i8(a,uint32(d)+5))
ar=bK&255|O<<14
P=O|z<<7
if 0<=bK{goto aO
}
bL=int32(*_i8(a,uint32(d)+6))
bM=bL&255|aq<<14
if 0<=bL{goto aP
}
bO=int32(*_i8(a,uint32(d)+7))
bP=bO&255|ar<<14
bQ=bM&2080895
if 0<=bO{goto aQ
}
c4=int32(*_u8(a,uint32(d)+8))
bR=15
*_i64(a,uint32(l))=base.I64_extend_i32_u(bP<<8&532709120|(c4|bQ<<(uint(bR)%32)))|base.I64_extend_i32_u(int32(uint32(bJ)>>3)&bR|P<<4)<<32
n=9
d:c5= *_i32(a,uint32(r)+8)
Q=c5&2147483647
R=n
l:bS=Q
bT=e+R
goto aG
aH:Q=an<<7&16256|bB
R=2
goto l
aI:Q=bB<<7&16256|an<<14&2080768|bC
R=3
goto l
aJ: *_i64(a,uint32(l))=base.I64_extend_i32_u(ao)&255
n=1
goto d
aK: *_i64(a,uint32(l))=base.I64_extend_i32_u(bE<<7&16256|ap)
n=2
goto d
aL: *_i64(a,uint32(l))=base.I64_extend_i32_u(z|ap<<7&16256)
n=3
goto d
aM: *_i64(a,uint32(l))=base.I64_extend_i32_u(O|z<<7)
n=4
goto d
aN: *_i64(a,uint32(l))=base.I64_extend_i32_u(aq|O<<7)|base.I64_extend_i32_u(int32(uint32(z)>>18))<<32
n=5
goto d
aO: *_i64(a,uint32(l))=base.I64_extend_i32_u(ar|aq<<7&266354560)|base.I64_extend_i32_u(int32(uint32(P)>>18))<<32
n=6
goto d
aP:bN=7
*_i64(a,uint32(l))=base.I64_extend_i32_u(bM&-266354561|ar<<(uint(bN)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(P)>>11))<<32
n=bN
goto d
aQ: *_i64(a,uint32(l))=base.I64_extend_i32_u(bP&-266354561|bQ<<7)|base.I64_extend_i32_u(int32(uint32(P)>>4))<<32
n=8
goto d
A:c9=int32(*_u8(a,uint32(b)+24))
if c9==0{C=u
goto h
}
bU=0
*_u8(a,uint32(u+b))=uint8(bU)
bV=u+1
da=int32(*_u8(a,uint32(b)+25))
if da!=bU{db=0
*_u8(a,uint32(bV+b))=uint8(db)
C=u+2
goto h
}
C=bV
goto h
B: *_u8(a,uint32(A+b))=uint8(t)
C=u
goto h
C:if uint32(t)<268435456{goto aR
}
bW=5
aS:if uint32(t)<2097152{goto aT
}
at=bW
aU:if B!=0{goto aV
}
aW:dd= *_i32(a,uint32(b)+12)
de=Fn23282(m,b+dd,base.I64_extend_i32_u(t))
a=m.M
b0=at
goto F
aR:bW=4
goto aS
aT:at=3
goto aU
aV:bX=A+b
base.MemoryCopy(m,bX+at,bX+1,B)
goto aW
D:bY=A+b
base.MemoryCopy(m,bY+2,bY+1,B)
goto E
G:dj= *_i32(a,uint32(l1)+72)
b6=dj
b7=0
goto K
H:b5=aw
goto I
L:base.MemoryCopy(m,b6+b7,b4,s)
goto M
at:dq= *(*int32)(unsafe.Add(a,_consts[106]))
if dq!=0{goto aX
}
aY:dy= *(*int32)(unsafe.Add(a,_consts[107]))
m.T0[dy].(func(*base.Module,int32))(m,ay)
a=m.M
dz=m.ExcPending
if dz!=0{goto e
}
goto au
aX:dr= *(*int32)(unsafe.Add(a,_consts[109]))
ds=m.T0[dr].(func(*base.Module,int32)int32)(m,ay)
a=m.M
dt=m.ExcPending
if dt!=0{goto e
}
du=28166848
dv= *(*int32)(unsafe.Add(a,_consts[110]))
*(*int32)(unsafe.Add(a,_consts[110]))=dv-ds
dw=28166884
dx= *(*int32)(unsafe.Add(a,_consts[111]))
*(*int32)(unsafe.Add(a,_consts[111]))=dx-1
goto aY
N: *_i64(a,uint32(o))=base.I64_extend_i32_u(az)&255
p=1
goto a
O: *_i64(a,uint32(o))=base.I64_extend_i32_u(b9<<7&16256|aA)
p=2
goto a
P: *_i64(a,uint32(o))=base.I64_extend_i32_u(D|aA<<7&16256)
p=3
goto a
Q: *_i64(a,uint32(o))=base.I64_extend_i32_u(S|D<<7)
p=4
goto a
R: *_i64(a,uint32(o))=base.I64_extend_i32_u(aB|S<<7)|base.I64_extend_i32_u(int32(uint32(D)>>18))<<32
p=5
goto a
S: *_i64(a,uint32(o))=base.I64_extend_i32_u(aC|aB<<7&266354560)|base.I64_extend_i32_u(int32(uint32(T)>>18))<<32
p=6
goto a
T:ci=7
*_i64(a,uint32(o))=base.I64_extend_i32_u(ch&-266354561|aC<<(uint(ci)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(T)>>11))<<32
p=ci
goto a
U: *_i64(a,uint32(o))=base.I64_extend_i32_u(ck&-266354561|cl<<7)|base.I64_extend_i32_u(int32(uint32(T)>>4))<<32
p=8
goto a
W: *_i32(a,uint32(l2))=1
goto X
Y:q= *_i32(a,uint32(l1)+24)
dD= *_i32(a,uint32(l0))
dE= *_i32(a,uint32(dD)+68)
if dE==1{goto aZ
}
dI= *_i32(a,uint32(l1)+12)
dJ= *_i32(a,uint32(dI))
V=dJ+q
cs=int32(*_i8(a,uint32(V)))
aF=cs&255
if 0<=cs{goto a0
}
ct=int32(*_i8(a,uint32(V)+1))
cu=ct&255
if 0<=ct{goto a1
}
cv=int32(*_i8(a,uint32(V)+2))
if 0<=cv{goto a2
}
dK=Fn24086(m,V,U+8)
a=m.M
dL= *_i32(a,uint32(U)+8)
aG=dK
aH=dL&2147483647
r:aI=aH
cw=aG+q
a3:cx=1
*_i32(a,uint32(l1)+96)=int32(uint32(aI)>>(uint(cx)%32))
dM=aI&cx
*_u8(a,uint32(l1)+100)=uint8(dM)
E=cw
j: *_i64(a,uint32(l1)+24)=base.I64_extend_i32_s(E)
goto Z
aZ:dF=0
*_u8(a,uint32(l1)+100)=uint8(dF)
*_i32(a,uint32(l1)+96)=1
cn= *_i32(a,uint32(l1)+52)
co= *_i32(a,uint32(l1)+12)
cp= *_i32(a,uint32(co)+8)
if cn<cp{goto a4
}
aD=cp
a5:if aD<=q{goto a6
}
cq= *_i32(a,uint32(co))
dG=int32(*_u8(a,uint32(cq+q)))
if dG!=0{goto a7
}
cr=1
*_u8(a,uint32(l1)+100)=uint8(cr)
aE=q+cr
if aD<=aE{goto s
}
dH=int32(*_u8(a,uint32(aE+cq)))
if dH!=0{goto s
}
*_i32(a,uint32(l1)+96)=1
E=q+2
goto j
a4:aD=cn
goto a5
a6:E=q
goto j
a7:E=q
goto j
s: *_i32(a,uint32(l1)+96)=0
E=aE
goto j
a0:aI=aF
cw=q+1
goto a3
a1:aG=2
aH=aF<<7&16256|cu
goto r
a2:aG=3
aH=cu<<7&16256|aF<<14&2080768|cv
goto r
}
func Fn24572(m*base.Module,l0 int32)int32{a:=m.M
var k,J,l,e,K,L,s,o,t,u,N,b,O,P,Q,R int32
var S,p,v,T,U,f,V,W,w,x,g,y,X,Y,z,Z int32
var aa,ab,ac,ad,ae,af,d,q,A,ag,ah,ai,aj,ak,r,B int32
var al,am,i,C,D,E,F,h,an,ao,ap,aq,ar,as,at,G int32
var au,H,av,aw,ax,ay,az,I,aA,aB,aC,aD,j,n,aE,aF int32
var aG,aH,aI,aJ,aK,c int32
var aL int64
k=0
J=m.G0
l=J-16
m.G0=l
e= *_i32(a,uint32(l0)+2092)
if e!=0{goto o
}
p:s=0
q:o= *_i32(a,uint32(l0)+192)
t=100
if uint32(o-t)<uint32(t){goto r
}
u= *_i32(a,uint32(l0)+2164)
if u&64!=0{goto s
}
b= *_i32(a,uint32(l0)+16)
if e==0{d=k
goto b
}
if o!=401{goto t
}
u:P= *_i32(a,uint32(e))
Q=int32(*_u8(a,uint32(P)))
if Q==0{goto v
}
p=1
w:v=4
T= *_i32(a,uint32(l0)+1712)
U= *_i32(a,uint32(l0)+1720)
f=T&U
if f&v!=0{g=v
goto f
}
if s&f==0{goto j
}
V= *_i32(a,uint32(e)+8)
W=int32(*_u8(a,uint32(V)))
if W==0{goto j
}
g=64
f: *_i32(a,uint32(l0)+1716)=g
*_i32(a,uint32(l0)+2360)=g
*_i32(a,uint32(l0)+1720)=0
d=1
b:q= *_i32(a,uint32(b)+184)
if q==0{goto g
}
A= *_i32(a,uint32(l0)+192)
if A!=407{goto x
}
y:ah= *_i32(a,uint32(q))
ai=int32(*_u8(a,uint32(ah)))
if ai==0{goto z
}
r=1
A:B=4
al= *_i32(a,uint32(l0)+1728)
am= *_i32(a,uint32(l0)+1736)
i=al&am
if i&B!=0{h=B
goto h
}
C=2
if r&int32(uint32(i&C)>>1)!=0{h=C
goto h
}
D=8
if i&D!=0{h=D
goto h
}
E=1
if r&i&E!=0{h=E
goto h
}
F=128
if i&F==0{goto B
}
h=F
h: *_i32(a,uint32(l0)+1732)=h
*_i32(a,uint32(l0)+2356)=h
*_i32(a,uint32(l0)+1736)=0
C:Fn24573(m,l0,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
ap= *_i32(a,uint32(l0)+260)
aq= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[aq].(func(*base.Module,int32))(m,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
as= *_i32(a,uint32(l0+1960)+4)
at= *(*int32)(unsafe.Add(a,_consts[113]))
G=m.T0[at].(func(*base.Module,int32)int32)(m,as)
a=m.M
au=m.ExcPending
if au!=0{goto c
}
*_i32(a,uint32(l0)+260)=G
if G!=0{goto d
}
c=27
a:m.G0=l+16
return c
o:K= *_i32(a,uint32(e)+8)
L=int32(*_u8(a,uint32(K)))
if L!=0{s=64
goto q
}
goto p
r:c=0
goto a
s:N= *_i32(a,uint32(l0)+1072)
c=N<<9>>31&22
goto a
t:if 299<o{d=k
goto b
}
O=int32(*_u8(a,uint32(l0)+279))
if O&2==0{d=k
goto b
}
goto u
v:R= *_i32(a,uint32(e)+4)
S=int32(*_u8(a,uint32(R)))
p=base.B2i32(S!=0)
goto w
D: *_i64(a,uint32(l0)+1716)=1073741824
*_i32(a,uint32(l0)+2164)=u|64
d=k
goto b
E: *_i32(a,uint32(l0)+2360)=8
*_i64(a,uint32(l0)+1716)=8
y=1
X=int32(*_u8(a,uint32(l0)+196))
if uint32(X)<12{d=y
goto b
}
Y=int32(*_u8(a,uint32(l0)+1075))
if Y&64==0{goto k
}
z= *_i32(a,uint32(l0)+2064)
if z!=0{goto F
}
G:Fn24489(m,l0,9253958,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
k:if b==0{goto e
}
switch int32(1){case 0:goto H
case 1:goto I
case 2:goto J
default:}
e:af=257
*_u16(a,uint32(l0)+2105)=uint16(af)
d=y
goto b
j:w=2
if p&int32(uint32(f&w)>>1)!=0{g=w
goto f
}
if f&8!=0{goto E
}
if f&p!=0{g=1
goto f
}
x=128
if f&x==0{goto D
}
g=x
goto f
F:Z= *_i32(a,uint32(z)+4)
if Z<=0{goto k
}
goto G
c:return 0
J:ad=Fn24323(m,b)
a=m.M
if ad!=0{goto e
}
ae= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=ae|4
goto e
I:ac= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=ac|4
goto e
H:ab= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=ab& -5
goto e
l:n=0
if j<400{c=n
goto a
}
aE= *_i32(a,uint32(l0)+1072)
if aE&4194304==0{c=n
goto a
}
aL= *_i64(a,uint32(l0)+1920)
if aL==0{goto m
}
if j!=416{goto m
}
aF=int32(*_u8(a,uint32(l0)+2163))
if aF==0{c=n
goto a
}
m:switch j-401{case 0:goto K
default:case 6:goto L
}
i: *_i32(a,uint32(l))=j
Fn24486(m,l0,9104844,l)
a=m.M
aK=m.ExcPending
if aK!=0{goto c
}
c=22
goto a
d:aD= *_i32(a,uint32(l0)+192)
j=aD
goto l
M:H= *_i32(a,uint32(l0)+192)
if 299<H{j=H
goto l
}
av=int32(*_u8(a,uint32(l0)+1724))
if av&1!=0{goto d
}
aw=int32(*_u8(a,uint32(l0)+279))
if aw&2==0{goto d
}
ax=int32(*_u8(a,uint32(l0)+2163))
switch ax{case 0,5:goto d
default:}
ay= *_i32(a,uint32(l0+1960)+4)
az= *(*int32)(unsafe.Add(a,_consts[113]))
I=m.T0[az].(func(*base.Module,int32)int32)(m,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto c
}
*_i32(a,uint32(l0)+260)=I
if I==0{goto N
}
aB=int32(*_u8(a,uint32(l0)+1724))
aC=aB|1
*_u8(a,uint32(l0)+1724)=uint8(aC)
goto d
g:if d==0{goto M
}
goto C
x:if 299<A{goto g
}
ag=int32(*_u8(a,uint32(l0)+279))
if ag&2==0{goto g
}
goto y
z:aj= *_i32(a,uint32(q)+4)
ak=int32(*_u8(a,uint32(aj)))
r=base.B2i32(ak!=0)
goto A
B: *_i64(a,uint32(l0)+1732)=1073741824
an= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=an|64
goto g
N:c=27
goto a
n:aJ=int32(*_u8(a,uint32(l0)+2164))
if aJ&64==0{c=n
goto a
}
goto i
L:aH= *_i32(a,uint32(l0)+16)
aI= *_i32(a,uint32(aH)+184)
if aI==0{goto i
}
goto n
K:aG= *_i32(a,uint32(l0)+2092)
if aG!=0{goto n
}
goto i
goto i
}
func Fn25849(m*base.Module,l0 int32,l1 int32,l2 int32){c:=m.M
var t,u,v,e,a,w,b,l,d,x,y,n,h,i,j,o int32
var p,g,q,z,r,A,f,B,C,D,E,F,G,k,s,H int32
var I,J,K int32
_=B
t=m.G0
u=m.G4
if t-u<65536{goto i
}
v=m.G0
m.G0=v-32
e=28
a= *(*int32)(unsafe.Add(c,uint32(l0)+388))
if a<=1766015823{goto j
}
if a<=1933787467{goto k
}
if a<=1950701683{goto l
}
if a<=1951551058{goto m
}
if a==1951551059{goto n
}
if a!=2052348020{d=e
goto b
}
b=27
a:l=int32(1)<<(uint(b)%32)
if l&3092==0{goto o
}
d=b
b:x=Fn25847(m,l0,l1,l2,0)
c=m.M
y=m.ExcPending
if y!=0{goto c
}
k=d
s=x
p:if k==28{goto e
}
if uint32(s)<2{goto e
}
H= *(*int32)(unsafe.Add(c,uint32(l0)+356))
*(*int32)(unsafe.Add(c,uint32(l0)+356))=int32(int64(H)|int64(int32(1)<<(uint(k)%32)))
e:K=m.G0
m.G0=K+32
return
i:base.Wasm_trap_unreachable()
for{}
q:Fn25812(m,l0,f)
c=m.M
J=m.ExcPending
if J!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
r:Fn25812(m,l0,9234889)
c=m.M
I=m.ExcPending
if I!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
g:p=8995446
g= *(*int32)(unsafe.Add(c,uint32(j)+4))
if h&int32(uint32(g)>>20)&15!=0{f=p
goto d
}
q=int32(uint32(g)>>24)&15
if h&q!=q{f=p
goto d
}
if i&113210345==0{goto h
}
z= *(*int32)(unsafe.Add(c,uint32(l0)+356))
if z&i==0{goto h
}
f=8897367
d:if a&536870912==0{goto q
}
B=Fn25846(m,l0,l2,0)
c=m.M
C=m.ExcPending
if C!=0{goto c
}
Fn25816(m,l0,f)
c=m.M
D=m.ExcPending
if D!=0{goto c
}
goto e
o:n= *(*int32)(unsafe.Add(c,uint32(l0)+216))
if n&1==0{goto r
}
h=n
i=l
j=b<<3+24778672
o=b
goto g
n:b=26
goto a
s:b=24
goto a
t:b=22
goto a
u:b=21
goto a
v:b=19
goto a
w:b=17
goto a
x:b=15
goto a
y:b=14
goto a
z:b=12
goto a
A:b=10
goto a
B:b=8
goto a
C:b=7
goto a
D:b=5
goto a
E:b=3
goto a
F:b=2
goto a
j:if a<=1665745743{goto G
}
if a<=1717785675{goto H
}
if a<=1732332864{goto I
}
if a==1732332865{goto z
}
if a!=1749635924{d=e
goto b
}
b=13
goto a
G:if a<=1347179588{goto J
}
if a<=1649100611{goto K
}
if a==1649100612{goto D
}
if a!=1665684045{d=e
goto b
}
b=6
goto a
J:if a==1229209940{goto F
}
if a==1229278788{goto E
}
if a!=1229472850{d=e
goto b
}
w= *(*int32)(unsafe.Add(c,uint32(l0)+216))
h=w
i=1
j=24778672
o=0
goto g
K:if a==1347179589{b=1
goto a
}
if a!=1633899596{d=e
goto b
}
b=4
goto a
H:if a==1665745744{goto C
}
if a==1665944649{goto B
}
if a!=1700284774{d=e
goto b
}
b=9
goto a
I:if a==1717785676{goto A
}
if a!=1717846356{d=e
goto b
}
b=11
goto a
k:if a<=1866876530{goto L
}
if a<=1883789682{goto M
}
if a==1883789683{goto v
}
if a!=1933723988{d=e
goto b
}
b=20
goto a
L:if a==1766015824{goto y
}
if a==1767135348{goto x
}
if a!=1833190230{d=e
goto b
}
b=16
goto a
M:if a==1866876531{goto w
}
if a!=1883455820{d=e
goto b
}
b=18
goto a
l:if a==1933787468{goto u
}
if a==1934642260{goto t
}
if a!=1934772034{d=e
goto b
}
b=23
goto a
m:if a==1950701684{goto s
}
if a!=1950960965{d=e
goto b
}
b=25
goto a
c:return
f:E= *(*int32)(unsafe.Add(c,uint32(j)))
F=m.T0[E].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
c=m.M
G=m.ExcPending
if G!=0{goto c
}
k=o
s=F
goto p
h:if uint32(l2)<uint32(int32(uint32(g)>>12)&255){goto N
}
r=g&4095
switch r-2049{case 0:goto f
case 1:goto O
default:}
if uint32(l2)<=uint32(r){goto f
}
f=8842403
goto d
N:f=8469569
goto d
O:A= *(*int32)(unsafe.Add(c,uint32(l0)+792))
if uint32(l2)<=uint32(A){goto f
}
f=8501001
goto d
}
func Fn26160(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aQ,aR,P,aS,Q,aT,aU,h,R,c,d,S,b,T,aV,aW int32
var aX,e,aY,aZ,U,V,i,W,bS,j,k,l,X,bT,a0,bU int32
var a1,a2,bV,a3,a4,a5,Y,a6,Z,aa,n,ab,o,a7,bW,p int32
var q,ac,ad,bX,bY,a8,a9,bZ,ba,f,ae,r,s,af,bb,t int32
var ag,ah,ai,b0,u,v,aj,ak,b1,bc,b2,b3,bd,be,bf,al int32
var bg,am,b4,w,an,ao,ap,b5,b6,b7,bh,bi,bj,aq,bk,x int32
var bl,bm,ar,bn,as,bo,bp,bq,br,y,g,at,z,au,A,B int32
var av,aw,b8,b9,bs,bt,ca,bu,bv,bw,ax,bx,C,D,E,F int32
var ay,az,G,aA,aB,aC,cb,cc,cd,by,bz,aD,aE,aF,aG,H int32
var I,aH,aI,ce,bA,cf,cg,bB,bC,bD,aJ,bE,aK,bF,bG,aL int32
var bH,J,bI,bJ,aM,K,aN,L,N,O,aO,ch,bK,ci,bL,bM int32
var cj,bN,bO,bP,aP,bQ,bR int32
aQ=0
if l1==l3{goto d
}
aR=l1
P=0
e:aS=1
Q=(aR+aS)>>(uint(aS)%32)
if l3<=Q{goto f
}
h=P
g:if 0<h{goto h
}
Fn26162(m,l0,l1,l2,l3)
a=m.M
b:return
d:if l1==0{goto b
}
base.MemoryCopy(m,l2,l0,l1)
return
f:aT=1
aU=P+aT
if Q!=aT{aR=Q
P=aU
goto e
}
h=aU
goto g
h:R=1
c=l1
d=aQ
S=aQ
i:if d==h{goto j
}
if d!=0{goto k
}
b=l0
l:T=1
aV=l4+(0-d&T)&((l1+R)>>(uint(R)%32))
aW=(c+T)>>(uint(T)%32)
if aW==l3{goto m
}
aX=aV
n:if d==h-R{goto o
}
e=aV
p:if c&1!=0{goto q
}
bo=0
bp=4
bq=c+c&1-bp
if bp<=bq{goto r
}
bI=1
bJ=c-bI
aM=e
K=bo
aN=bI
s:if c<=K{goto c
}
L= -8
N=aN
O=K
aO=64
t:if L!=0{goto u
}
bO=aO>>7
bP=0
if bP<bO{goto v
}
aP=bP
w:if 255<=aP{goto x
}
bQ=aP
y: *_u8(a,uint32(aM))=uint8(bQ)
bR=2
aM=aM+1
K=K+bR
aN=aN+bR
goto s
j:if c==l3{goto b
}
Fn26162(m,S,c,l2,l3)
a=m.M
return
k:b=S
goto l
m:aX=l2
goto n
o:e=aX
goto p
a:c=aW
d=d+1
S=e
goto i
q:if 7<=c{goto z
}
aY=1
aZ=c-aY
U= -1
V=aY
i=0
W=e
A:if c<=i{goto a
}
bS=int32(*_u8(a,uint32(i+b)))
j=2
k=V
l=U
X=bS<<6- -64
B:if base.B2i32(j==8)==0{goto C
}
a4=X>>7
a5=0
if a5<a4{goto D
}
Y=a5
E:if 255<=Y{goto F
}
a6=Y
G: *_u8(a,uint32(W))=uint8(a6)
Z=2
U=U+Z
V=V+Z
i=i+Z
W=W+1
goto A
z:aa=b+1
n=0
ab= -1
o=e
H:if 4<=uint32(n){goto I
}
bW=int32(*_u8(a,uint32(n+b)))
p=2
q=ab
ac=aa
ad=bW<<6- -64
J:if p==8{goto K
}
bX=int32(*_i16(a,uint32(p)+uint32(_consts[114])))
bY=int32(*_u8(a,uint32(ac)))
a8=0
if a8<q{goto L
}
a9=a8
M:bZ=int32(*_u8(a,uint32(b+a9)))
ba=1
p=p+2
q=q-ba
ac=ac+ba
ad=bX*(bY+bZ)+ad
goto J
C:bT=int32(*_i16(a,uint32(j)+uint32(_consts[114])))
if k<aZ{goto N
}
a0=aZ
O:bU=int32(*_u8(a,uint32(b+a0)))
a1=0
if a1<l{goto P
}
a2=a1
Q:bV=int32(*_u8(a,uint32(b+a2)))
a3=1
j=j+2
k=k+a3
l=l-a3
X=bT*(bU+bV)+X
goto B
N:a0=k
goto O
P:a2=l
goto Q
D:Y=a4
goto E
F:a6=255
goto G
K:bl=ad>>7
bm=0
if bm<bl{goto R
}
ar=bm
S:if 255<=ar{goto T
}
bn=ar
U: *_u8(a,uint32(o))=uint8(bn)
as=2
aa=aa+as
n=n+as
ab=ab+as
o=o+1
goto H
V:f=4
ae=b+a7
r=b+3
s=o
af=a7
W:if c-3<=f{goto X
}
b4=int32(*_u8(a,uint32(f+b)))
w=2
an=ae
ao=r
ap=b4<<6- -64
Y:if base.B2i32(w==8)==0{goto Z
}
bi=ap>>7
bj=0
if bj<bi{goto aa
}
aq=bj
ab:if 255<=aq{goto ac
}
bk=aq
ad: *_u8(a,uint32(s))=uint8(bk)
x=2
f=f+x
ae=ae+x
r=r+x
s=s+1
af=af+x
goto W
I:a7=5
goto V
L:a9=q
goto M
X:bb=c-1
t=f
ag=r
ah=s
ai=af
ae:if c<=t{goto a
}
b0=int32(*_u8(a,uint32(t+b)))
u=2
v=ai
aj=ag
ak=b0<<6- -64
af:if base.B2i32(u==8)==0{goto ag
}
be=ak>>7
bf=0
if bf<be{goto ah
}
al=bf
ai:if 255<=al{goto aj
}
bg=al
ak: *_u8(a,uint32(ah))=uint8(bg)
am=2
t=t+am
ag=ag+am
ah=ah+1
ai=ai+am
goto ae
ag:b1=int32(*_i16(a,uint32(u)+uint32(_consts[114])))
if v<bb{goto al
}
bc=bb
am:b2=int32(*_u8(a,uint32(b+bc)))
b3=int32(*_u8(a,uint32(aj)))
bd=1
u=u+2
v=v+bd
aj=aj-bd
ak=b1*(b2+b3)+ak
goto af
al:bc=v
goto am
ah:al=be
goto ai
aj:bg=255
goto ak
Z:b5=int32(*_i16(a,uint32(w)+uint32(_consts[114])))
b6=int32(*_u8(a,uint32(an)))
b7=int32(*_u8(a,uint32(ao)))
bh=1
w=w+2
an=an+bh
ao=ao-bh
ap=b5*(b6+b7)+ap
goto Y
aa:aq=bi
goto ab
ac:bk=255
goto ad
R:ar=bl
goto S
T:bn=255
goto U
c:goto a
r:br=1
y=e
g=bo
at=b
z=br+b
au=br
an:if g<4{goto ao
}
D=y
E=g
F=at
ay=z
az=au
ap:if E<bq{goto aq
}
bz=c-1
aD=D
aE=E
aF=F
aG=az
ar:if c<=aE{goto c
}
H= -8
I=aG
aH=aF
aI=64
as:if H!=0{goto at
}
bC=aI>>7
bD=0
if bD<bC{goto au
}
aJ=bD
av:if 255<=aJ{goto aw
}
bE=aJ
ax: *_u8(a,uint32(aD))=uint8(bE)
aK=2
aD=aD+1
aE=aE+aK
aF=aF+aK
aG=aG+aK
goto ar
ao:A= -8
B=g
av=z
aw=64
ay:if A!=0{goto az
}
bv=aw>>7
bw=0
if bw<bv{goto aA
}
ax=bw
aB:if 255<=ax{goto aC
}
bx=ax
aD: *_u8(a,uint32(y))=uint8(bx)
C=2
y=y+1
g=g+C
at=at+C
z=z+C
au=au+C
goto an
az:b8=int32(*_i16(a,uint32(A)+uint32(_consts[114])))
b9=int32(*_u8(a,uint32(av)))
bs=0
if bs<B{goto aE
}
bt=bs
aF:ca=int32(*_u8(a,uint32(b+bt)))
bu=1
A=A+2
B=B-bu
av=av+bu
aw=b8*(b9+ca)+aw
goto ay
aE:bt=B
goto aF
aA:ax=bv
goto aB
aC:bx=255
goto aD
aG:bF=aC>>7
bG=0
if bG<bF{goto aH
}
aL=bG
aI:if 255<=aL{goto aJ
}
bH=aL
aK: *_u8(a,uint32(D))=uint8(bH)
J=2
D=D+1
E=E+J
F=F+J
ay=ay+J
az=az+J
goto ap
aq:G= -8
aA=ay
aB=F
aC=64
aL:if G==0{goto aG
}
cb=int32(*_i16(a,uint32(G)+uint32(_consts[114])))
cc=int32(*_u8(a,uint32(aA)))
cd=int32(*_u8(a,uint32(aB)))
by=1
G=G+2
aA=aA+by
aB=aB-by
aC=cb*(cc+cd)+aC
goto aL
at:ce=int32(*_i16(a,uint32(H)+uint32(_consts[114])))
if I<bz{goto aM
}
bA=bz
aN:cf=int32(*_u8(a,uint32(b+bA)))
cg=int32(*_u8(a,uint32(aH)))
bB=1
H=H+2
I=I+bB
aH=aH-bB
aI=ce*(cf+cg)+aI
goto as
aM:bA=I
goto aN
au:aJ=bC
goto av
aw:bE=255
goto ax
aH:aL=bF
goto aI
aJ:bH=255
goto aK
u:ch=int32(*_i16(a,uint32(L)+uint32(_consts[114])))
if N<bJ{goto aO
}
bK=bJ
aP:ci=int32(*_u8(a,uint32(b+bK)))
bL=0
if bL<O{goto aQ
}
bM=bL
aR:cj=int32(*_u8(a,uint32(b+bM)))
bN=1
L=L+2
N=N+bN
O=O-bN
aO=ch*(ci+cj)+aO
goto t
aO:bK=N
goto aP
aQ:bM=O
goto aR
v:aP=bO
goto w
x:bQ=255
goto y
}
func Fn27232(m*base.Module,l0 int32)int32{a:=m.M
var cl,cm,bf,ae,d,cn,e,co,c,bg,cp,cq,cr,cs,ct,af int32
var O,ag,P,ah,Q,cu,k,ai,aj,ak,al,am,R,S,an,ao int32
var ap,aq,ar,u,h,as,v,cv,cw,cx,cy,cz,cA,w,x,l int32
var at,au,av,aw,ax,T,U,ay,az,aA,aB,aC,y,i,aD,z int32
var cB,cC,cD,cE,cF,cG,A,B,n,aE,aF,aG,aH,aI,V,W int32
var aJ,aK,aL,aM,aN,C,j,aO,D,cH,cI,cJ,cK,cL,cM,E int32
var F,aP,aQ,G,H,bh,bi,cN,cO,aR,cP,bj,cQ,bk,aS,cR int32
var cS,cT,aT,cU,aU,cV,cW,cX,cY,cZ,I,bl,c0,aV,aW,bm int32
var bn,aX,bo,c1,c2,bp,c3,bq,c4,c5,br,c6,bs,c7,c8,c9 int32
var da,db,dc,dd,de,bt,bu,bv,df,dg,bw,dh,di,dj,dk,dl int32
var dm,dn,bx,do,dp,dq,dr,ds,X,by,dt,aY,aZ,bz,a0,bA int32
var du,dv,bB,dw,bC,a1,dx,dy,dz,dA,dB,dC,dD,bD,bE,dE int32
var dF,dG,dH,dI,bF,bG,Y,p,bH,bI,dJ,dK,dL,dM,dN,dO int32
var dP,dQ,a2,dR,b,a3,bJ,a4,dS,Z,dT,dU,a5,bK,bL,bM int32
var bN,aa,bO,bP,bQ,bR,dV,dW,dX,bS,dY,ab,bT,a6,bU,J int32
var bV,dZ,a7,a8,q,bW,d0,bX,a9,f,d1,bY,ba,g,bZ,bb int32
var b0,b1,ac,bc,bd,be,d2,b2,b3,d3,K,b4,d4,d5,d6,d7 int32
var d8,o int32
var d9,ea,eb,ec,r,b5,b6,ed,ee,ef,b7,b8,eg,eh,s,b9 float64
var ca,ei,ej,ek,cb,cc,el,em,t,cd,ce,en,eo,ep,cf,cg float64
var eq,er float64
var es,ch,ad,ci,et,eu,L,cj,N,ck int64
cl= *_i32(a,uint32(l0)+24)
if cl!=0{goto v
}
cm=base.I32_div_u_s(int32(2147418101),int32(1))
if uint32(cm)<46208{goto e
}
bf=46208
ae=Fn26112(m,bf)
a=m.M
if ae==0{goto e
}
base.MemoryFill(m,ae,int32(0),bf)
d=ae
w:if d==0{goto x
}
cn= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(d)+4)=cn
*_i32(a,uint32(l0)+24)=d
e=d+192
co= *_i32(a,uint32(l0)+20)
base.MemoryCopy(m,e,co,int32(884))
*_i32(a,uint32(l0)+20)=e
c=d+1076
base.MemoryCopy(m,c,int32(25350888),int32(588))
bg= *_i32(a,uint32(d)+192)
if bg==2{goto y
}
z:cp= *_i32(a,uint32(d)+288)
cq= *(*int32)(unsafe.Add(a,_consts[115]))
if cq==0{goto A
}
B:cr= *(*int32)(unsafe.Add(a,_consts[116]))
if cr==0{goto C
}
D:cs= *(*int32)(unsafe.Add(a,_consts[117]))
if cs==0{goto E
}
F:Fn26780(m)
a=m.M
ct= *(*int32)(unsafe.Add(a,_consts[118]))
if ct==0{goto G
}
H:if base.B2i32(bg==2)&base.B2i32(cp==3)==0{goto I
}
J:aP= *_i32(a,uint32(e)+12)
if 65535<uint32(aP-1){goto K
}
aQ= *_i32(a,uint32(e)+16)
if 65535<uint32(aQ-1){goto L
}
G= *_i32(a,uint32(e)+24)
if 65536<uint32(G){goto M
}
H= *_i32(a,uint32(e)+28)
if 65536<uint32(H){goto N
}
if G==0{goto f
}
if uint32(aP)<=uint32(G){goto f
}
b=9159946
a: *_i32(a,uint32(d))=b
a3=8
O:if a3!=0{o=a3
goto b
}
*_i32(a,uint32(d)+uint32(_consts[119]))=0
bJ= *_i32(a,uint32(d)+236)
es=int64(*_i32(a,uint32(d)+232))
ch=es*10000000
a4=bJ
ad=ch
P:if 0<a4{goto Q
}
dS=base.I32_div_s(bJ,base.I32_wrap_i64(ad))
*_i32(a,uint32(d)+1672)=dS
eu=base.I64_div_s(ch,base.I64_extend32_s(ad))
*_i64(a,uint32(d)+1664)=eu
Z=d+1696
Fn27229(m,Z,e,c)
a=m.M
dT= *_i32(a,uint32(d)+2776)
if dT!=0{goto R
}
a5= *_i32(a,uint32(d)+248)
bK=32
bL= *_i32(a,uint32(d)+1788)
if bK<=bL{goto S
}
bM=bL
T:bN=bM+16
if a5<bN{goto U
}
aa=bN
V: *_i32(a,uint32(d)+uint32(_consts[119]))=aa
bO=17
if bO<=a5-aa{goto W
}
bP=0
X:bQ=aa
bR=bP
Y:dV= *_i32(a,uint32(d)+380)
*_u8(a,uint32(d)+uint32(_consts[120]))=uint8(base.B2i32(dV!=0))
dW= *_i32(a,uint32(l0)+16)
dX=int32(uint32(dW)>>18)&1
*_u8(a,uint32(d)+2795)=uint8(dX)
bS=Fn29050(m,d+2976,bQ,Z)
a=m.M
dY=m.ExcPending
if dY!=0{goto c
}
*_i32(a,uint32(d)+2824)=bS
ab=2
if bS==0{o=ab
goto b
}
bT=16
a6= *_i32(a,uint32(d)+uint32(_consts[119]))
if uint32(a6)<=uint32(bT){goto Z
}
bU=a6
aa:if a6<=0{goto ab
}
J=bU+1
ac:bV=240
if J!=0{goto ad
}
ae:a7=J*bV
a8=Fn26112(m,a7)
a=m.M
if a8==0{goto g
}
if a7!=0{goto af
}
ag:q=a8
ah: *_i32(a,uint32(d)+uint32(_consts[121]))=q
if q==0{o=ab
goto b
}
*_i32(a,uint32(d)+uint32(_consts[122]))=q
*_i32(a,uint32(d)+uint32(_consts[123]))=q
bW=240
*_i32(a,uint32(d)+uint32(_consts[124]))=q+J*bW
d0=base.I32_div_u_s(int32(2147418101),int32(1))
if uint32(d0)<uint32(bW){goto h
}
bX=240
a9=Fn26112(m,bX)
a=m.M
if a9==0{goto h
}
base.MemoryFill(m,a9,int32(0),bX)
f=a9
ai: *_i32(a,uint32(d)+uint32(_consts[125]))=f
if f==0{o=ab
goto b
}
L=0
*_i64(a,uint32(f)+184)=L
base.MemoryFill(m,f,int32(0),int32(176))
*_i64(a,uint32(f)+232)=L
*_i64(a,uint32(f)+224)=L
*_i64(a,uint32(f)+200)=L
cj=4607182418800017408
*_i64(a,uint32(f)+176)=cj
*_i64(a,uint32(f)+208)=L
*_i64(a,uint32(f)+216)=cj
d1=base.I32_div_u_s(int32(2147418101),int32(1))
if uint32(d1)<240{goto i
}
bY=240
ba=Fn26112(m,bY)
a=m.M
if ba==0{goto i
}
base.MemoryFill(m,ba,int32(0),bY)
g=ba
aj: *_i32(a,uint32(d)+uint32(_consts[126]))=g
if g==0{o=ab
goto b
}
N=0
*_i64(a,uint32(g)+184)=N
base.MemoryFill(m,g,int32(0),int32(176))
*_i64(a,uint32(g)+232)=N
*_i64(a,uint32(g)+224)=N
*_i64(a,uint32(g)+200)=N
ck=4607182418800017408
*_i64(a,uint32(g)+176)=ck
*_i64(a,uint32(g)+208)=N
*_i64(a,uint32(g)+216)=ck
bZ=16
bb= *_i32(a,uint32(d)+uint32(_consts[119]))
if uint32(bb)<=uint32(bZ){goto ak
}
b0=bb
al:if bb<=0{goto am
}
b1=b0+1
an:ac= *_i32(a,uint32(d)+2824)
bc=0
bd=b1
be=ac+24212
ao:if bd!=0{goto ap
}
*_i32(a,uint32(ac)+uint32(_consts[127]))=d+46180
b2=0
b3=Fn27230(m,ac,ac,d+46164,Z,b2,-1)
a=m.M
d3=m.ExcPending
if d3!=0{goto c
}
if b3!=0{goto aq
}
K= *_i32(a,uint32(d)+2824)
b4= *_i32(a,uint32(K))
*_i32(a,uint32(K)+228)=b4
d4= *_i32(a,uint32(K)+uint32(_consts[127]))
d5= *_i32(a,uint32(d4))
*_i32(a,uint32(b4)+uint32(_consts[128]))=d5
d6= *_i32(a,uint32(d)+uint32(_consts[119]))
if d6==0{o=b2
goto b
}
d7=Fn27230(m,K,K+232,d+46168,Z,1,bR)
a=m.M
d8=m.ExcPending
if d8!=0{goto c
}
o=d7
b:return o
v:return 0
e:d=0
goto w
x:return 2
y: *_i32(a,uint32(d)+1652)=2
*_i32(a,uint32(d)+1200)=0
*_i64(a,uint32(d)+1236)=42949672964
goto z
A: *(*int32)(unsafe.Add(a,_consts[115]))=1
goto B
C: *(*int32)(unsafe.Add(a,_consts[116]))=1
goto D
E: *(*int32)(unsafe.Add(a,_consts[117]))=1
goto F
G:af=28235152
O=0
ar:if O!=256{goto as
}
ag=28236176
P=0
at:if P!=256{goto au
}
ah=28237200
Q=0
av:if Q!=256{goto aw
}
*(*int32)(unsafe.Add(a,_consts[118]))=1
goto H
as:d9=Fn29485(m,O,8)
a=m.M
*_i32(a,uint32(af))=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d9,float64(0.0418)),float64(2.4107)))
af=af+4
O=O+1
goto ar
au:ea=Fn29485(m,P,10)
a=m.M
*_i32(a,uint32(ag))=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(ea,float64(0.0418)),float64(2.4107)))
ag=ag+4
P=P+1
goto at
aw:eb=Fn29485(m,Q,12)
a=m.M
*_i32(a,uint32(ah))=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(eb,float64(0.0418)),float64(2.4107)))
ah=ah+4
Q=Q+1
goto av
I:cu= *(*int32)(unsafe.Add(a,_consts[129]))
if cu==0{goto ax
}
ay:goto J
ax:k=8
ai=28170640
aj=28174736
ak=28178832
al=28182928
am=28187024
R=0
az:if R!=2{goto aA
}
l=10
at=28192144
au=28196240
av=28200336
aw=28204432
ax=28208528
T=0
aB:if T!=2{goto aC
}
n=12
aE=28213648
aF=28217744
aG=28221840
aH=28225936
aI=28230032
V=0
aD:if V!=2{goto aE
}
*(*int32)(unsafe.Add(a,_consts[129]))=1
goto ay
aF:x=2048
ai=ai+x
aj=aj+x
ak=ak+x
al=al+x
am=am+x
R=R+1
goto az
aA:S=0
an=am
ao=al
ap=ak
aq=aj
ar=ai
aG:if S==2{goto aF
}
u=R*80+25558304+S*40
h= -1024
as=0
aH:if h==0{w=1024
S=S+1
an=an+w
ao=ao+w
ap=ap+w
aq=aq+w
ar=ar+w
goto aG
}
ec= *_f64(a,uint32(u))
v=1024
r=Fn29485(m,as,k)
a=m.M
cv=Fn29518(m,r,float64(1e-06),float64(-0.0004),ec,k)
a=m.M
*_i32(a,uint32(h+ar+v))=cv
b5=float64(2.1e-06)
b6=float64(-0.00125)
ed= *_f64(a,uint32(u)+8)
cw=Fn29518(m,r,b5,b6,ed,k)
a=m.M
*_i32(a,uint32(h+aq+v))=cw
ee= *_f64(a,uint32(u)+16)
cx=Fn29518(m,r,float64(1.5e-06),float64(-0.0009),ee,k)
a=m.M
*_i32(a,uint32(h+ap+v))=cx
ef= *_f64(a,uint32(u)+24)
cy=Fn29518(m,r,b5,b6,ef,k)
a=m.M
*_i32(a,uint32(h+ao+v))=cy
b7=float64(2.71e-06)
b8=float64(-0.00113)
eg= *_f64(a,uint32(u)+32)
cz=Fn29518(m,r,b7,b8,eg,k)
a=m.M
*_i32(a,uint32(h+an+v))=cz
cA=Fn29518(m,r,b7,b8,float64(0.7),k)
a=m.M
*_i32(a,uint32(h)+uint32(_consts[130]))=cA
h=h+4
as=as+1
goto aH
aI:B=2048
at=at+B
au=au+B
av=av+B
aw=aw+B
ax=ax+B
T=T+1
goto aB
aC:U=0
ay=ax
az=aw
aA=av
aB=au
aC=at
aJ:if U==2{goto aI
}
y=T*80+25558304+U*40
i= -1024
aD=0
aK:if i==0{A=1024
U=U+1
ay=ay+A
az=az+A
aA=aA+A
aB=aB+A
aC=aC+A
goto aJ
}
eh= *_f64(a,uint32(y))
z=1024
s=Fn29485(m,aD,l)
a=m.M
cB=Fn29518(m,s,float64(1e-06),float64(-0.0004),eh,l)
a=m.M
*_i32(a,uint32(i+aC+z))=cB
b9=float64(2.1e-06)
ca=float64(-0.00125)
ei= *_f64(a,uint32(y)+8)
cC=Fn29518(m,s,b9,ca,ei,l)
a=m.M
*_i32(a,uint32(i+aB+z))=cC
ej= *_f64(a,uint32(y)+16)
cD=Fn29518(m,s,float64(1.5e-06),float64(-0.0009),ej,l)
a=m.M
*_i32(a,uint32(i+aA+z))=cD
ek= *_f64(a,uint32(y)+24)
cE=Fn29518(m,s,b9,ca,ek,l)
a=m.M
*_i32(a,uint32(i+az+z))=cE
cb=float64(2.71e-06)
cc=float64(-0.00113)
el= *_f64(a,uint32(y)+32)
cF=Fn29518(m,s,cb,cc,el,l)
a=m.M
*_i32(a,uint32(i+ay+z))=cF
cG=Fn29518(m,s,cb,cc,float64(0.7),l)
a=m.M
*_i32(a,uint32(i)+uint32(_consts[131]))=cG
i=i+4
aD=aD+1
goto aK
aL:F=2048
aE=aE+F
aF=aF+F
aG=aG+F
aH=aH+F
aI=aI+F
V=V+1
goto aD
aE:W=0
aJ=aI
aK=aH
aL=aG
aM=aF
aN=aE
aM:if W==2{goto aL
}
C=V*80+25558304+W*40
j= -1024
aO=0
aN:if j==0{E=1024
W=W+1
aJ=aJ+E
aK=aK+E
aL=aL+E
aM=aM+E
aN=aN+E
goto aM
}
em= *_f64(a,uint32(C))
D=1024
t=Fn29485(m,aO,n)
a=m.M
cH=Fn29518(m,t,float64(1e-06),float64(-0.0004),em,n)
a=m.M
*_i32(a,uint32(j+aN+D))=cH
cd=float64(2.1e-06)
ce=float64(-0.00125)
en= *_f64(a,uint32(C)+8)
cI=Fn29518(m,t,cd,ce,en,n)
a=m.M
*_i32(a,uint32(j+aM+D))=cI
eo= *_f64(a,uint32(C)+16)
cJ=Fn29518(m,t,float64(1.5e-06),float64(-0.0009),eo,n)
a=m.M
*_i32(a,uint32(j+aL+D))=cJ
ep= *_f64(a,uint32(C)+24)
cK=Fn29518(m,t,cd,ce,ep,n)
a=m.M
*_i32(a,uint32(j+aK+D))=cK
cf=float64(2.71e-06)
cg=float64(-0.00113)
eq= *_f64(a,uint32(C)+32)
cL=Fn29518(m,t,cf,cg,eq,n)
a=m.M
*_i32(a,uint32(j+aJ+D))=cL
cM=Fn29518(m,t,cf,cg,float64(0.7),n)
a=m.M
*_i32(a,uint32(j)+uint32(_consts[132]))=cM
j=j+4
aO=aO+1
goto aN
K:b=9162364
goto a
L:b=9162392
goto a
M:b=9162316
goto a
N:b=9162267
goto a
f:if H==0{goto aO
}
if!(uint32(aQ)<=uint32(H)){b=9158142
goto a
}
aO:if H!=0{goto aP
}
bh=aQ
aQ:if G!=0{goto aR
}
bi=aP
aS:if 1073741824<uint64(base.I64_extend_i32_u(bh)*base.I64_extend_i32_u(bi)){goto aT
}
cN= *_i32(a,uint32(e)+44)
if 999999999<uint32(cN-1){goto aU
}
cO= *_i32(a,uint32(e)+40)
if 999999999<uint32(cO-1){goto aV
}
aR= *_i32(a,uint32(e)+8)
if 2<uint32(aR){goto aW
}
cP= *_i32(a,uint32(e)+116)
if 2000000<uint32(cP){goto aX
}
bj= *_i32(a,uint32(e)+124)
if 63<uint32(bj){goto aY
}
cQ= *_i32(a,uint32(e)+120)
if uint32(bj)<uint32(cQ){goto aZ
}
bk= *_i32(a,uint32(c)+120)
if 1<uint32(bk){goto a0
}
aS=int32(*_u8(a,uint32(c)+192))
if 3<uint32(aS){goto a1
}
cR=int32(*_u8(a,uint32(c)+193))
if 6<uint32(cR){goto a2
}
cS= *_i32(a,uint32(c)+200)
if 1<cS{goto a3
}
cT= *_i32(a,uint32(c)+204)
if 1<uint32(cT){goto a4
}
aT= *_i32(a,uint32(e))
if 2<uint32(aT){goto a5
}
cU= *_i32(a,uint32(e)+4)
if 64<uint32(cU){goto a6
}
aU= *_i32(a,uint32(e)+96)
if 3<uint32(aU){goto a7
}
cV= *_i32(a,uint32(e)+128)
if 100<uint32(cV){goto a8
}
cW= *_i32(a,uint32(e)+132)
if 100<uint32(cW){goto a9
}
cX= *_i32(a,uint32(e)+148)
if 100<uint32(cX){goto ba
}
cY= *_i32(a,uint32(e)+164)
if 1<uint32(cY){goto bb
}
cZ= *_i32(a,uint32(e)+60)
if 100<uint32(cZ){goto bc
}
I= *_i32(a,uint32(e)+52)
if 3<uint32(I){goto bd
}
bl= *_i32(a,uint32(e)+56)
if 48<uint32(bl){goto be
}
if aT!=2{goto j
}
if bl!=0{goto bf
}
c0= *_i32(a,uint32(e)+172)
if c0==0{goto j
}
b=9165563
goto a
aP:bh=H
goto aQ
aR:bi=G
goto aS
aT:b=9165196
goto a
aU:b=9165475
goto a
aV:b=9165519
goto a
aW:b=9164869
goto a
aX:b=9165432
goto a
aY:b=9162754
goto a
aZ:b=9159059
goto a
a0:b=8767191
goto a
a1:b=9164720
goto a
a2:b=9164668
goto a
a3:b=9164197
goto a
a4:b=9163766
goto a
a5:b=9161976
goto a
a6:b=9161379
goto a
a7:b=9161495
goto a
a8:b=9165271
goto a
a9:b=9165233
goto a
ba:b=9165310
goto a
bb:b=9161590
goto a
bc:b=9165353
goto a
bd:b=9161273
goto a
be:b=9161330
goto a
j:aV= *_i32(a,uint32(c)+64)
if 47<uint32(aV){goto bg
}
aW= *_i32(a,uint32(c)+68)
if 47<uint32(aW){goto bh
}
if aW==0{goto k
}
bm=2
if uint32(aV)<=uint32(bm){goto bi
}
bn=aV
bj:if uint32(bn)<=uint32(aW){goto k
}
b=9165682
goto a
bf:b=9165594
goto a
bg:b=9164816
goto a
bh:b=9164763
goto a
k:aX= *_i32(a,uint32(c)+72)
if 5<uint32(aX){goto bk
}
bo= *_i32(a,uint32(c)+76)
if 5<uint32(bo){goto bl
}
if uint32(bo)<uint32(aX){goto bm
}
c1= *_i32(a,uint32(e)+64)
if 3<uint32(c1){goto bn
}
c2= *_i32(a,uint32(e)+68)
bp=8
if uint32(bp)<uint32(c2-bp){goto bo
}
c3= *_i32(a,uint32(e)+72)
bq=8
if uint32(bq)<uint32(c3-bq){goto bp
}
c4= *_i32(a,uint32(e)+76)
if 4<uint32(c4){goto bq
}
c5= *_i32(a,uint32(e)+80)
br=8
if uint32(br)<uint32(c5-br){goto br
}
c6= *_i32(a,uint32(e)+84)
bs=8
if uint32(bs)<uint32(c6-bs){goto bs
}
c7= *_i32(a,uint32(e)+88)
if 62<uint32(c7-1){goto bt
}
c8= *_i32(a,uint32(e)+92)
if 62<uint32(c8-1){goto bu
}
c9= *_i32(a,uint32(c)+268)
if 2<uint32(c9){goto bv
}
da= *_i32(a,uint32(c)+264)
if 2<uint32(da){goto bw
}
db= *_i32(a,uint32(c)+528)
if 1<uint32(db){goto bx
}
dc= *_i32(a,uint32(c)+524)
if 1<uint32(dc){goto by
}
dd= *_i32(a,uint32(c)+4)
if 1<uint32(dd){goto bz
}
de= *_i32(a,uint32(c)+8)
if 2<uint32(de){goto bA
}
bt=9162042
bu= *_i32(a,uint32(c))
if bu<0{b=bt
goto a
}
if aT==1{goto bB
}
bv=9
bC:if uint32(bv)<uint32(bu){b=bt
goto a
}
df= *_i32(a,uint32(c)+12)
if 6<uint32(df){goto bD
}
dg= *_i32(a,uint32(c)+240)
if 2<uint32(dg){goto bE
}
bw= *_i32(a,uint32(e)+184)
if 1<uint32(bw){goto bF
}
dh= *_i32(a,uint32(c)+244)
if 1<uint32(dh){goto bG
}
di= *_i32(a,uint32(c)+92)
if 1<uint32(di){goto bH
}
dj= *_i32(a,uint32(c)+28)
if 1<uint32(dj){goto bI
}
dk= *_i32(a,uint32(c)+32)
if 1<uint32(dk){goto bJ
}
dl= *_i32(a,uint32(c)+36)
if 6<uint32(dl){goto bK
}
dm= *_i32(a,uint32(c)+40)
if 6<uint32(dm){goto bL
}
dn= *_i32(a,uint32(c)+44)
if 1<uint32(dn){goto bM
}
bx= *_i32(a,uint32(e)+188)
if 1<uint32(bx){goto bN
}
if aS==0{goto l
}
if bw==0{goto l
}
b=9467908
goto a
bi:bn=bm
goto bj
bk:b=9162668
goto a
bl:b=9162631
goto a
bm:b=8504267
goto a
bn:b=9164913
goto a
bo:b=9164593
goto a
bp:b=9164515
goto a
bq:b=9161538
goto a
br:b=9164358
goto a
bs:b=9164435
goto a
bt:b=9162820
goto a
bu:b=9162861
goto a
bv:b=9163510
goto a
bw:b=9163388
goto a
bx:b=9163806
goto a
by:b=9164018
goto a
bz:b=9164092
goto a
bA:b=9163471
goto a
bB:bv=12
goto bC
bD:b=9162464
goto a
bE:b=9161890
goto a
bF:b=9164161
goto a
bG:b=9164052
goto a
bH:b=9163974
goto a
bI:b=9163848
goto a
bJ:b=9163874
goto a
bK:b=9162530
goto a
bL:b=9162501
goto a
bM:b=9163944
goto a
bN:b=9164131
goto a
l:do= *_i32(a,uint32(c)+16)
if 7<uint32(do){goto bO
}
dp= *_i32(a,uint32(c)+20)
if 1<uint32(dp){goto bP
}
dq= *_i32(a,uint32(c)+56)
if 15<uint32(dq){goto bQ
}
dr= *_i32(a,uint32(c)+60)
if 6<uint32(dr){goto bR
}
ds= *_i32(a,uint32(c)+104)
if 63<uint32(ds){goto bS
}
X= *_i32(a,uint32(e)+32)
if 4<uint32(X-8){goto bT
}
by= *_i32(a,uint32(e)+36)
if 4<uint32(by-8){goto bU
}
if uint32(X)<uint32(by){goto bV
}
dt= *_i32(a,uint32(c)+208)
if 2<uint32(dt){goto bW
}
if uint32(I)<2{goto m
}
aY= *_i32(a,uint32(e)+104)
aZ=base.I32_div_u_s(aY,int32(240))
bz= *_i32(a,uint32(e)+100)
if bz==0{goto bX
}
if aZ*240!=aY{goto bY
}
if uint32(aY)<480{goto bZ
}
er= *_f64(a,uint32(bz+aZ*240-56))
if base.I32_trunc_sat_f64_s(base.F64_add(er,float64(0.5)))==aZ-1{goto m
}
b=8513686
goto a
bO:b=9162197
goto a
bP:b=9163899
goto a
bQ:b=9162595
goto a
bR:b=9162562
goto a
bS:b=9162791
goto a
bT:b=9163298
goto a
bU:b=9163349
goto a
bV:b=8822483
goto a
bW:b=9164962
goto a
m:a0= *_i32(a,uint32(c)+532)
if a0== -1{goto n
}
if I!=0{goto o
}
if a0==1{goto o
}
b=9489493
goto a
bX:b=9448101
goto a
bY:b=9448184
goto a
bZ:b=9448833
goto a
n:if aR==1{goto b0
}
if aR==2{goto d
}
if uint32(X)<=10{goto d
}
b1:b=9413262
goto a
o:if I<=a0{goto n
}
b=9451091
goto a
d:bA= *_i32(a,uint32(e)+720)
if aU==3{goto b2
}
if bA==0{goto p
}
b=8686526
goto a
b3:if 10<uint32(X){goto b1
}
goto d
b0:if bx==0{goto b3
}
b=9426267
goto a
p:du= *_i32(a,uint32(c)+212)
if 21<uint32(du-1){goto b4
}
dv= *_i32(a,uint32(c)+216)
if 17<uint32(dv-1){goto b5
}
bB= *_i32(a,uint32(c)+220)
if 17<uint32(bB){goto b6
}
dw= *_i32(a,uint32(c)+228)
if 1<uint32(dw){goto b7
}
bC= *_i32(a,uint32(c)+464)
if I|aU==0{goto b8
}
if bC==0{goto q
}
b=9475399
goto a
b2:if uint32(bA)<3{goto p
}
b=9163431
goto a
b4:b=9162905
goto a
b5:b=9161797
goto a
b6:b=9161642
goto a
b7:b=9164326
goto a
q:a1= *_i32(a,uint32(c)+80)
if a1==8{goto b9
}
if a1&-4==4{goto ca
}
if 11<uint32(a1){goto cb
}
dx= *_i32(a,uint32(c)+100)
if 1<uint32(dx){goto cc
}
dy= *_i32(a,uint32(c)+176)
if 2<uint32(dy){goto cd
}
dz= *_i32(a,uint32(c)+256)
if 16<uint32(dz){goto ce
}
if bk==0{goto r
}
if aS!=0{goto cf
}
dA= *_i32(a,uint32(c)+188)
if dA==0{goto r
}
b=9489142
goto a
b8:if uint32(bC)<10001{goto q
}
b=9161164
goto a
b9:b=9457428
goto a
ca:b=9457555
goto a
cb:b=9163240
goto a
cc:b=9161422
goto a
cd:b=9161720
goto a
ce:b=9162420
goto a
r:dB= *_i32(a,uint32(c)+316)
if 4<uint32(dB-3){goto cg
}
dC= *_i32(a,uint32(c)+320)
if 1<uint32(dC){goto ch
}
dD= *_i32(a,uint32(c)+428)
if 1<uint32(dD){goto ci
}
bD= *_i32(a,uint32(c)+432)
if 1<uint32(bD){goto cj
}
bE= *_i32(a,uint32(c)+436)
if 1<uint32(bE){goto ck
}
if bB!=0{goto s
}
if bD|bE==0{goto s
}
b=9480299
goto a
cf:b=9489203
goto a
cg:b=9162226
goto a
ch:b=9164277
goto a
ci:b=9164229
goto a
cj:b=9163726
goto a
ck:b=9163686
goto a
s:dE= *_i32(a,uint32(c)+140)
if 3<uint32(dE){goto cl
}
dF= *_i32(a,uint32(c)+508)
if 3<uint32(dF){goto cm
}
dG= *_i32(a,uint32(c)+512)
if 3<uint32(dG){goto cn
}
dH= *_i32(a,uint32(c)+516)
if 3<uint32(dH){goto co
}
dI= *_i32(a,uint32(c)+520)
if 3<uint32(dI){goto cp
}
bF= *_i32(a,uint32(c)+284)
if 124<uint32(bF-4){goto cq
}
bG= *_i32(a,uint32(c)+288)
if 124<uint32(bG-4){goto cr
}
if uint32(bG)<uint32(bF){goto cs
}
Y=0
ct:if Y!=32{goto cu
}
dJ= *_i32(a,uint32(c)+196)
if 1000<uint32(dJ){goto cv
}
dK= *_i32(a,uint32(c)+540)
if 3<uint32(dK){goto cw
}
dL= *_i32(a,uint32(c)+544)
if 1<uint32(dL){goto cx
}
dM= *_i32(a,uint32(c)+548)
if 1<uint32(dM){goto cy
}
dN= *_i32(a,uint32(c)+124)
if 3<uint32(dN){goto cz
}
dO= *_i32(a,uint32(c)+560)
if 1<uint32(dO){goto cA
}
dP= *_i32(a,uint32(c)+564)
if 1<uint32(dP){goto cB
}
dQ= *_i32(a,uint32(c)+572)
if 1<uint32(dQ){goto cC
}
a2= *_i32(a,uint32(c)+568)
if 6<uint32(a2+1){goto cD
}
if a2== -1{goto t
}
if aX<=a2{goto t
}
b=8504418
goto a
cl:b=9162977
goto a
cm:b=9163161
goto a
cn:b=9163201
goto a
co:b=9163087
goto a
cp:b=9163124
goto a
cq:b=9162156
goto a
cr:b=9162115
goto a
cs:b=9160137
goto a
cu:p=int32(*_u8(a,uint32(Y+(d+1544))))
if p==31{goto u
}
if p==32{goto u
}
bH=28
bI=255
if base.B2i32(uint32(p)<uint32(bH))&base.B2i32(uint32((p-12)&bI)<254)&base.B2i32(p&250!=2)&base.B2i32(uint32((p-bH)&bI)<248)==0{b=9017900
goto a
}
u:Y=Y+1
goto ct
cv:b=9165394
goto a
cw:b=9163018
goto a
cx:b=8767246
goto a
cy:b=8767367
goto a
cz:b=9163056
goto a
cA:b=8767287
goto a
cB:b=8767325
goto a
cC:b=8767217
goto a
cD:b=9162705
goto a
t:dR= *_i32(a,uint32(c)+576)
if uint32(dR-1)<2{a3=0
goto O
}
b=9163545
goto a
Q:ci=base.I64_extend_i32_u(a4)
et=base.I64_rem_s(ad,ci)
a4=base.I32_wrap_i64(et)
ad=ci
goto P
R:dU= *_i32(a,uint32(d)+uint32(_consts[119]))
bQ=dU
bR=0
goto Y
S:bM=bK
goto T
U:aa=a5
goto V
W:bP=bO
goto X
c:return 0
Z:bU=bT
goto aa
ab:J=48
goto ac
g:q=0
goto ah
ad:dZ=base.I32_div_u_s(int32(2147418101),J)
if uint32(dZ)<uint32(bV){goto g
}
goto ae
af:base.MemoryFill(m,a8,int32(0),a7)
goto ag
h:f=0
goto ai
i:g=0
goto aj
ak:b0=bZ
goto al
am:b1=48
goto an
ap:d2= *_i32(a,uint32(d)+uint32(_consts[121]))
*_i32(a,uint32(be))=d2+bc
bc=bc+240
bd=bd-1
be=be+4
goto ao
aq: *_i32(a,uint32(d))=9064329
return b3
}
func Fn29310(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var R,S,T,b,c,o,y,z,U,A,B,p,V,i,j,f int32
var g,k,l,C,D,E,W,F,G,X,H,I,Y,Z,aa,ab int32
var J,K,L,e,q,r,h,ac,n,s,d,t,N,O,P,Q int32
var u,v,w,x,ad int32
R=m.G0
S=m.G4
if R-S<65536{goto f
}
T=m.G0
m.G0=T-32
b=l2
c=l3
o=l4
g:y= *_i32(a,uint32(l1)+uint32(_consts[133]))
if y<=b{goto a
}
z= *_i32(a,uint32(l1)+uint32(_consts[134]))
if z<=c{goto a
}
U= *_i32(a,uint32(l1)+uint32(_consts[135]))
A= *_i32(a,uint32(l1)+uint32(_consts[136]))
B=2
p=U+A*b<<(uint(B)%32)+c<<(uint(B)%32)
V= *_i32(a,uint32(p))
i=int32(*_u8(a,uint32(V)))
j=o&255
if i==j{goto h
}
f=int32(*_u8(a,uint32(j)+uint32(_consts[137])))
g=int32(*_u8(a,uint32(j)+uint32(_consts[138])))
k=int32(*_u8(a,uint32(i)+uint32(_consts[137])))
l=int32(*_u8(a,uint32(i)+uint32(_consts[138])))
if uint32(j)<4{goto d
}
C=int32(uint32(f)>>1)
if y<=C+b{goto d
}
D=int32(uint32(g)>>1)
if z<=D+c{goto d
}
E= *_i32(a,uint32(p+D*A<<2))
if f==k{goto i
}
G= *_i32(a,uint32(p+C<<2))
if g==l{goto j
}
I=3
if k<<1!=f{e=I
goto b
}
if l<<1!=g{e=I
goto b
}
Y=int32(*_u8(a,uint32(E)))
Z=int32(*_u8(a,uint32(Y)+uint32(_consts[137])))
if f==Z{goto k
}
aa=int32(*_u8(a,uint32(G)))
ab=int32(*_u8(a,uint32(aa)+uint32(_consts[138])))
if ab==g{goto l
}
J=3
m:e=J
b:q=255
r=o&q
switch r{case 0:h=r
goto c
case 1,2,4,5,7,8:n=q
goto e
case 3:goto n
case 6:goto o
case 9:goto p
default:}
switch r-12{case 0:goto q
default:n=q
case 3:goto r
}
e:s=int32(*_u8(a,uint32(j)+uint32(_consts[137])))
d=int32(uint32(s)>>1)
switch e{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
case 4:goto w
case 5:goto x
case 6:goto y
case 7:goto z
case 8:goto A
case 9:goto B
default:}
a:ad=m.G0
m.G0=ad+32
return
f:base.Wasm_trap_unreachable()
for{}
s:Fn29312(m,l0,l1,b,c)
a=m.M
goto a
B:w=c
x=4
C:if x==0{goto a
}
Fn29312(m,l0,l1,b,w)
a=m.M
w=w+int32(uint32(s)>>2)
x=x-1
goto C
A:u=b
v=4
D:if v==0{goto a
}
Fn29312(m,l0,l1,u,c)
a=m.M
u=u+int32(uint32(s)>>2)
v=v-1
goto D
z:Fn29312(m,l0,l1,b,c)
a=m.M
Q=c+d
Fn29312(m,l0,l1,b,Q)
a=m.M
Fn29312(m,l0,l1,b+d,Q)
a=m.M
goto a
y:Fn29312(m,l0,l1,b,c)
a=m.M
Fn29312(m,l0,l1,b+d,c)
a=m.M
Fn29312(m,l0,l1,b,c+d)
a=m.M
goto a
x:Fn29312(m,l0,l1,b,c)
a=m.M
P=b+d
Fn29312(m,l0,l1,P,c)
a=m.M
Fn29312(m,l0,l1,P,c+d)
a=m.M
goto a
w:Fn29312(m,l0,l1,b,c)
a=m.M
Fn29312(m,l0,l1,b,c+d)
a=m.M
Fn29312(m,l0,l1,b+d,c)
a=m.M
goto a
h:e=0
goto b
d:if uint32(k)<uint32(f){goto E
}
K=0
F:L=int32(*_u8(a,uint32(base.B2i32(uint32(l)<uint32(g))|K)+uint32(_consts[139])))
if L==255{goto a
}
e=L
goto b
i:if g==l<<2{goto G
}
W=int32(*_u8(a,uint32(E)))
if W==i{goto H
}
F=5
I:e=F
goto b
G:e=8
goto b
H:F=1
goto I
j:if f==k<<2{goto J
}
X=int32(*_u8(a,uint32(G)))
if X==i{goto K
}
H=7
L:e=H
goto b
J:e=9
goto b
K:H=2
goto L
k:e=4
goto b
l:J=6
goto m
E:K=2
goto F
c:ac=int32(*_u8(a,uint32(e*6+h)+uint32(_consts[140])))
n=ac
goto e
r:h=5
goto c
q:h=4
goto c
p:h=3
goto c
o:h=2
goto c
n:h=1
goto c
v:t=n&255
Fn29310(m,l0,l1,b,c,t)
a=m.M
N=c+d
Fn29310(m,l0,l1,b,N,t)
a=m.M
O=b+d
Fn29310(m,l0,l1,O,c,t)
a=m.M
b=O
c=N
o=n
goto g
u:Fn29312(m,l0,l1,b,c)
a=m.M
Fn29312(m,l0,l1,b,c+d)
a=m.M
goto a
t:Fn29312(m,l0,l1,b,c)
a=m.M
Fn29312(m,l0,l1,b+d,c)
a=m.M
goto a
}
func Fn30275(m*base.Module,l0 int32){a:=m.M
var Z,aa,ab,ac,t,u,v,ad,o,w,g,x,y,ae,af,ag int32
var ah,j,ai,z,A,aj,ak,B,al,C,h,p,k,am,l,an int32
var D,ao,ap,E,F,G,aq,ar,H,as,I,i,n,at,J,au int32
var K,L,N,av,aw,O,P,Q,ax,ay,R,az,S,b,q,r int32
var c,aA,T,s,aB,U,aC,aD,V,aE,aF,aG,aH,W,X,aI int32
var aJ,Y,aK,aL int32
var d,e,f float64
Z=m.G0
aa=m.G4
if Z-aa<65536{goto c
}
ab=m.G0
m.G0=ab-32
ac= *_i32(a,uint32(l0)+60)
if 0<ac{goto d
}
e:aL=m.G0
m.G0=aL+32
return
c:base.Wasm_trap_unreachable()
for{}
d:t=l0+72
u= *_i32(a,uint32(l0)+360)
v=u+24
ad= *_i32(a,uint32(l0)+68)
o=ad
w=0
f:g= *_i32(a,uint32(o)+16)
if uint32(g)<=3{goto g
}
h:y= *_i32(a,uint32(l0))
*_i32(a,uint32(y)+24)=g
*_i32(a,uint32(y)+20)=52
ae= *_i32(a,uint32(l0))
af= *_i32(a,uint32(ae))
m.T0[af].(func(*base.Module,int32))(m,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(t+g<<2))
j=ah
i:ai= *_i32(a,uint32(l0)+196)
switch ai{case 0:goto j
case 1:goto k
case 2:goto l
default:}
X= *_i32(a,uint32(l0))
*_i32(a,uint32(X)+20)=48
aI= *_i32(a,uint32(X))
m.T0[aI].(func(*base.Module,int32))(m,l0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
b:Y=w+1
aK= *_i32(a,uint32(l0)+60)
if Y<aK{o=o+84
w=Y
goto f
}
goto e
g:x= *_i32(a,uint32(t+g<<2))
if x!=0{j=x
goto i
}
goto h
a:return
l:P=u+56+g<<2
Q= *_i32(a,uint32(P))
if Q==0{goto m
}
S=Q
n:b=S
q=0
r=25652400
o:d=float64(1)
e= *_f64(a,uint32(r))
c=q+j
aA=int32(*_u16(a,uint32(c)))
f=float64(8)
*_f32(a,uint32(b))=base.F32_demote_f64(base.F64_div(d,base.F64_mul(base.F64_mul(e,base.F64_convert_i32_u(aA)),f)))
T=16
s=8
aB=int32(*_u16(a,uint32(c+s)))
*_f32(a,uint32(b+T))=base.F32_demote_f64(base.F64_div(d,base.F64_mul(base.F64_mul(e,base.F64_convert_i32_u(aB)),f)))
U=4
aC=int32(*_u16(a,uint32(c+2)))
*_f32(a,uint32(b+U))=base.F32_demote_f64(base.F64_div(d,base.F64_mul(base.F64_mul(base.F64_mul(e,base.F64_convert_i32_u(aC)),float64(1.387039845)),f)))
aD=int32(*_u16(a,uint32(c+U)))
*_f32(a,uint32(b+s))=base.F32_demote_f64(base.F64_div(d,base.F64_mul(base.F64_mul(base.F64_mul(e,base.F64_convert_i32_u(aD)),float64(1.306562965)),f)))
V=12
aE=int32(*_u16(a,uint32(c+6)))
*_f32(a,uint32(b+V))=base.F32_demote_f64(base.F64_div(d,base.F64_mul(base.F64_mul(base.F64_mul(e,base.F64_convert_i32_u(aE)),float64(1.175875602)),f)))
aF=int32(*_u16(a,uint32(c+10)))
*_f32(a,uint32(b+20))=base.F32_demote_f64(base.F64_div(d,base.F64_mul(base.F64_mul(base.F64_mul(e,base.F64_convert_i32_u(aF)),float64(0.785694958)),f)))
aG=int32(*_u16(a,uint32(c+V)))
*_f32(a,uint32(b+24))=base.F32_demote_f64(base.F64_div(d,base.F64_mul(base.F64_mul(base.F64_mul(e,base.F64_convert_i32_u(aG)),float64(0.5411961)),f)))
aH=int32(*_u16(a,uint32(c+14)))
*_f32(a,uint32(b+28))=base.F32_demote_f64(base.F64_div(d,base.F64_mul(base.F64_mul(base.F64_mul(e,base.F64_convert_i32_u(aH)),float64(0.275899379)),f)))
W=q+T
if W!=128{b=b+32
q=W
r=r+s
goto o
}
goto b
k:F=v+g<<2
G= *_i32(a,uint32(F))
if G==0{goto p
}
I=G
q:i=0
n=I
r:at=int32(*_i16(a,uint32(i)+uint32(_consts[141])))
J=i+j
au=int32(*_u16(a,uint32(J)))
K=1024
L=11
*_i32(a,uint32(n))=(at*au+K)>>(uint(L)%32)
N=4
av=int32(*_i16(a,uint32(i)+uint32(_consts[142])))
aw=int32(*_u16(a,uint32(J+2)))
*_i32(a,uint32(n+N))=(av*aw+K)>>(uint(L)%32)
O=i+N
if O!=128{i=O
n=n+8
goto r
}
goto b
j:z=v+g<<2
A= *_i32(a,uint32(z))
if A==0{goto s
}
C=A
t:h=C
p= -128
u:k=p+j
am=int32(*_u16(a,uint32(k+128)))
l=3
*_i32(a,uint32(h))=am<<(uint(l)%32)
an=int32(*_u16(a,uint32(k+130)))
*_i32(a,uint32(h+4))=an<<(uint(l)%32)
D=8
ao=int32(*_u16(a,uint32(k+132)))
*_i32(a,uint32(h+D))=ao<<(uint(l)%32)
ap=int32(*_u16(a,uint32(k+134)))
*_i32(a,uint32(h+12))=ap<<(uint(l)%32)
E=p+D
if E!=0{h=h+16
p=E
goto u
}
goto b
s:aj= *_i32(a,uint32(l0)+4)
ak= *_i32(a,uint32(aj))
B=m.T0[ak].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,1024)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(z))=B
C=B
goto t
p:aq= *_i32(a,uint32(l0)+4)
ar= *_i32(a,uint32(aq))
H=m.T0[ar].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,1024)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(F))=H
I=H
goto q
m:ax= *_i32(a,uint32(l0)+4)
ay= *_i32(a,uint32(ax))
R=m.T0[ay].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,256)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(P))=R
S=R
goto n
}
func Fn30287(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aI,aJ,aK,e,S,T,aL,U,aM,aN,c,s,V,f,C,p int32
var g,l,t,u,v,q,W,X,Y,D,E,b,aO,aP,Z,d int32
var aa,w,F,G,aQ,aR,aS,ab,aT,H,ac,aU,aV,aW,aX,I int32
var aY,ad,h,J,x,ae,aZ,af,a0,a1,ag,K,i,ah,a2,a3 int32
var y,a4,a5,a6,ai,L,aj,a7,a8,ak,j,al,am,a9,r,an int32
var n,ao,ba,bb,ap,bc,bd,N,aq,O,ar,be,as,k,at,au int32
var bf,bg,P,av,aw,bh,bi,bj,bk,ax,bl,z,ay,Q,A,az int32
var aA,aB,aC,aD,aE,aF,bm,B,o,R,bn,bo,aG,bp,bq,br int32
var bs,aH,bt int32
aI=m.G0
aJ=m.G4
if aI-aJ<65536{goto d
}
aK=m.G0
m.G0=aK-32
e= *_i32(a,uint32(l0)+344)
S= *_i32(a,uint32(e)+24)
T= *_i32(a,uint32(e)+28)
if S<T{goto e
}
B=l0
o=e
R=e
f:bn= *_i32(a,uint32(R)+16)
*_i32(a,uint32(R)+16)=bn+1
bo= *_i32(a,uint32(B)+244)
if 2<=bo{goto g
}
aG= *_i32(a,uint32(B)+248)
bp= *_i32(a,uint32(o)+16)
bq= *_i32(a,uint32(B)+240)
if uint32(bp)<uint32(bq-1){goto h
}
bs= *_i32(a,uint32(aG)+72)
*_i32(a,uint32(o)+28)=bs
b: *_i64(a,uint32(o)+20)=0
aH=1
i:bt=m.G0
m.G0=bt+32
return aH
d:base.Wasm_trap_unreachable()
for{}
e:aL= *_i32(a,uint32(l0)+240)
U=1
aM= *_i32(a,uint32(l0)+264)
aN= *_i32(a,uint32(e)+20)
c=l0
s=l1
V=T
f=e
C=aN
p=S
g=e+32
l=aM-U
t=aL-U
u=e+44
v=l0+248
j:if uint32(C)<=uint32(l){goto k
}
z=c
ay=s
Q=V
A=f
az=g
aA=l
aB=t
aC=u
aD=v
l:aE=0
*_i32(a,uint32(A)+20)=aE
aF=p+1
if aF<Q{c=z
s=ay
V=Q
f=A
C=aE
p=aF
g=az
l=aA
t=aB
u=aC
v=aD
goto j
}
bm= *_i32(a,uint32(z)+344)
B=z
o=bm
R=A
goto f
k:q=C
m:W= *_i32(a,uint32(c)+244)
if 0<W{goto n
}
o:bh= *_i32(a,uint32(c)+364)
bi= *_i32(a,uint32(bh)+4)
bj=m.T0[bi].(func(*base.Module,int32,int32)int32)(m,c,g)
a=m.M
bk=m.ExcPending
if bk!=0{goto c
}
if bj==0{goto p
}
ax=q+1
if uint32(ax)<=uint32(l){q=ax
goto m
}
bl= *_i32(a,uint32(f)+28)
z=c
ay=s
Q=bl
A=f
az=g
aA=l
aB=t
aC=u
aD=v
goto l
n:X=0
Y=W
D=X
E=X
q:b= *_i32(a,uint32(v+E<<2))
aO= *_i32(a,uint32(b)+56)
if 0<aO{goto r
}
P=Y
av=D
s:aw=E+1
if aw<P{Y=P
D=av
E=aw
goto q
}
goto o
r:aP= *_i32(a,uint32(b)+64)
if uint32(q)<uint32(l){goto t
}
Z=68
u:d= *_i32(a,uint32(b+Z))
aa=d<<2
w=D
F=0
G=p<<3
v:aQ= *_i32(a,uint32(f)+16)
if uint32(t)<=uint32(aQ){goto w
}
x:aS= *_i32(a,uint32(b)+4)
ab=2
aT= *_i32(a,uint32(s+aS<<(uint(ab)%32)))
H=w<<(uint(ab)%32)
ac=g+H
aU= *_i32(a,uint32(ac))
aV= *_i32(a,uint32(c)+360)
aW= *_i32(a,uint32(aV)+8)
m.T0[aW].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,c,b,aT,aU,G,aP*q,d)
a=m.M
aX=m.ExcPending
if aX!=0{goto c
}
I= *_i32(a,uint32(b)+52)
if I<=d{k=I
goto a
}
aY= *_i32(a,uint32(ac+aa))
ad=(I-d)<<7
if ad!=0{goto y
}
z:h= *_i32(a,uint32(b)+52)
if h<=d{k=h
goto a
}
J=(h-d)&3
if J!=0{goto A
}
K=d
B:if 4294967292<uint32(d-h){k=h
goto a
}
i=f+(H+K<<2)
ah=K
C:a2= *_i32(a,uint32(i+32))
a3= *_i32(a,uint32(i+28))
y=int32(*_u16(a,uint32(a3)))
*_u16(a,uint32(a2))=uint16(y)
a4= *_i32(a,uint32(i+36))
*_u16(a,uint32(a4))=uint16(y)
a5= *_i32(a,uint32(i+40))
*_u16(a,uint32(a5))=uint16(y)
a6= *_i32(a,uint32(i+44))
*_u16(a,uint32(a6))=uint16(y)
ai=ah+4
if h!=ai{i=i+16
ah=ai
goto C
}
k=h
a:at=k+w
au=F+1
bf= *_i32(a,uint32(b)+56)
if au<bf{w=at
F=au
G=G+8
goto v
}
bg= *_i32(a,uint32(c)+244)
P=bg
av=at
goto s
t:Z=52
goto u
D:L=w<<2
aj=g+L
a7= *_i32(a,uint32(aj))
a8= *_i32(a,uint32(b)+52)
ak=a8<<7
if ak!=0{goto E
}
F:j= *_i32(a,uint32(b)+52)
if j<=0{k=j
goto a
}
al=j&3
am=4
a9= *_i32(a,uint32(aj-am))
r=int32(*_u16(a,uint32(a9)))
an=0
if uint32(am)<=uint32(j){goto G
}
aq=an
H:O=g+(L+aq<<2)
ar=al
I:be= *_i32(a,uint32(O))
*_u16(a,uint32(be))=uint16(r)
as=ar-1
if as!=0{O=O+4
ar=as
goto I
}
k=j
goto a
w:aR= *_i32(a,uint32(b)+72)
if aR<=p+F{goto D
}
goto x
c:return 0
y:base.MemoryFill(m,aY,int32(0),ad)
goto z
A:x=H+(g+aa)
ae=J
J:aZ= *_i32(a,uint32(x))
af=4
a0= *_i32(a,uint32(x-af))
a1=int32(*_u16(a,uint32(a0)))
*_u16(a,uint32(aZ))=uint16(a1)
ag=ae-1
if ag!=0{x=x+af
ae=ag
goto J
}
K=J+d
goto B
E:base.MemoryFill(m,a7,int32(0),ak)
goto F
G:n=L+u
ao=an
K:ba= *_i32(a,uint32(n-12))
*_u16(a,uint32(ba))=uint16(r)
bb= *_i32(a,uint32(n-8))
*_u16(a,uint32(bb))=uint16(r)
ap=4
bc= *_i32(a,uint32(n-ap))
*_u16(a,uint32(bc))=uint16(r)
bd= *_i32(a,uint32(n))
*_u16(a,uint32(bd))=uint16(r)
N=ao+ap
if j&2147483644!=N{n=n+16
ao=N
goto K
}
if al==0{k=j
goto a
}
aq=N
goto H
p: *_i32(a,uint32(f)+20)=q
*_i32(a,uint32(f)+24)=p
aH=0
goto i
g: *_i32(a,uint32(o)+28)=1
goto b
h:br= *_i32(a,uint32(aG)+12)
*_i32(a,uint32(o)+28)=br
goto b
}
func Fn30291(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aI,aJ,aK,e,S,T,aL,U,aM,aN,c,s,V,f,C,p int32
var g,l,t,u,v,q,W,X,Y,D,E,b,aO,aP,Z,d int32
var aa,w,F,G,aQ,aR,aS,ab,aT,H,ac,aU,aV,aW,aX,I int32
var aY,ad,h,J,x,ae,aZ,af,a0,a1,ag,K,i,ah,a2,a3 int32
var y,a4,a5,a6,ai,L,aj,a7,a8,ak,j,al,am,a9,r,an int32
var n,ao,ba,bb,ap,bc,bd,N,aq,O,ar,be,as,k,at,au int32
var bf,bg,P,av,aw,bh,bi,bj,bk,ax,bl,z,ay,Q,A,az int32
var aA,aB,aC,aD,aE,aF,bm,B,o,R,bn,bo,aG,bp,bq,br int32
var bs,aH,bt int32
aI=m.G0
aJ=m.G4
if aI-aJ<65536{goto d
}
aK=m.G0
m.G0=aK-32
e= *_i32(a,uint32(l0)+344)
S= *_i32(a,uint32(e)+24)
T= *_i32(a,uint32(e)+28)
if S<T{goto e
}
B=l0
o=e
R=e
f:bn= *_i32(a,uint32(R)+16)
*_i32(a,uint32(R)+16)=bn+1
bo= *_i32(a,uint32(B)+244)
if 2<=bo{goto g
}
aG= *_i32(a,uint32(B)+248)
bp= *_i32(a,uint32(o)+16)
bq= *_i32(a,uint32(B)+240)
if uint32(bp)<uint32(bq-1){goto h
}
bs= *_i32(a,uint32(aG)+72)
*_i32(a,uint32(o)+28)=bs
b: *_i64(a,uint32(o)+20)=0
aH=1
i:bt=m.G0
m.G0=bt+32
return aH
d:base.Wasm_trap_unreachable()
for{}
e:aL= *_i32(a,uint32(l0)+240)
U=1
aM= *_i32(a,uint32(l0)+264)
aN= *_i32(a,uint32(e)+20)
c=l0
s=l1
V=T
f=e
C=aN
p=S
g=e+32
l=aM-U
t=aL-U
u=e+44
v=l0+248
j:if uint32(C)<=uint32(l){goto k
}
z=c
ay=s
Q=V
A=f
az=g
aA=l
aB=t
aC=u
aD=v
l:aE=0
*_i32(a,uint32(A)+20)=aE
aF=p+1
if aF<Q{c=z
s=ay
V=Q
f=A
C=aE
p=aF
g=az
l=aA
t=aB
u=aC
v=aD
goto j
}
bm= *_i32(a,uint32(z)+344)
B=z
o=bm
R=A
goto f
k:q=C
m:W= *_i32(a,uint32(c)+244)
if 0<W{goto n
}
o:bh= *_i32(a,uint32(c)+364)
bi= *_i32(a,uint32(bh)+4)
bj=m.T0[bi].(func(*base.Module,int32,int32)int32)(m,c,g)
a=m.M
bk=m.ExcPending
if bk!=0{goto c
}
if bj==0{goto p
}
ax=q+1
if uint32(ax)<=uint32(l){q=ax
goto m
}
bl= *_i32(a,uint32(f)+28)
z=c
ay=s
Q=bl
A=f
az=g
aA=l
aB=t
aC=u
aD=v
goto l
n:X=0
Y=W
D=X
E=X
q:b= *_i32(a,uint32(v+E<<2))
aO= *_i32(a,uint32(b)+56)
if 0<aO{goto r
}
P=Y
av=D
s:aw=E+1
if aw<P{Y=P
D=av
E=aw
goto q
}
goto o
r:aP= *_i32(a,uint32(b)+64)
if uint32(q)<uint32(l){goto t
}
Z=68
u:d= *_i32(a,uint32(b+Z))
aa=d<<2
w=D
F=0
G=p<<3
v:aQ= *_i32(a,uint32(f)+16)
if uint32(t)<=uint32(aQ){goto w
}
x:aS= *_i32(a,uint32(b)+4)
ab=2
aT= *_i32(a,uint32(s+aS<<(uint(ab)%32)))
H=w<<(uint(ab)%32)
ac=g+H
aU= *_i32(a,uint32(ac))
aV= *_i32(a,uint32(c)+360)
aW= *_i32(a,uint32(aV)+4)
m.T0[aW].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,c,b,aT,aU,G,aP*q,d)
a=m.M
aX=m.ExcPending
if aX!=0{goto c
}
I= *_i32(a,uint32(b)+52)
if I<=d{k=I
goto a
}
aY= *_i32(a,uint32(ac+aa))
ad=(I-d)<<7
if ad!=0{goto y
}
z:h= *_i32(a,uint32(b)+52)
if h<=d{k=h
goto a
}
J=(h-d)&3
if J!=0{goto A
}
K=d
B:if 4294967292<uint32(d-h){k=h
goto a
}
i=f+(H+K<<2)
ah=K
C:a2= *_i32(a,uint32(i+32))
a3= *_i32(a,uint32(i+28))
y=int32(*_u16(a,uint32(a3)))
*_u16(a,uint32(a2))=uint16(y)
a4= *_i32(a,uint32(i+36))
*_u16(a,uint32(a4))=uint16(y)
a5= *_i32(a,uint32(i+40))
*_u16(a,uint32(a5))=uint16(y)
a6= *_i32(a,uint32(i+44))
*_u16(a,uint32(a6))=uint16(y)
ai=ah+4
if h!=ai{i=i+16
ah=ai
goto C
}
k=h
a:at=k+w
au=F+1
bf= *_i32(a,uint32(b)+56)
if au<bf{w=at
F=au
G=G+8
goto v
}
bg= *_i32(a,uint32(c)+244)
P=bg
av=at
goto s
t:Z=52
goto u
D:L=w<<2
aj=g+L
a7= *_i32(a,uint32(aj))
a8= *_i32(a,uint32(b)+52)
ak=a8<<7
if ak!=0{goto E
}
F:j= *_i32(a,uint32(b)+52)
if j<=0{k=j
goto a
}
al=j&3
am=4
a9= *_i32(a,uint32(aj-am))
r=int32(*_u16(a,uint32(a9)))
an=0
if uint32(am)<=uint32(j){goto G
}
aq=an
H:O=g+(L+aq<<2)
ar=al
I:be= *_i32(a,uint32(O))
*_u16(a,uint32(be))=uint16(r)
as=ar-1
if as!=0{O=O+4
ar=as
goto I
}
k=j
goto a
w:aR= *_i32(a,uint32(b)+72)
if aR<=p+F{goto D
}
goto x
c:return 0
y:base.MemoryFill(m,aY,int32(0),ad)
goto z
A:x=H+(g+aa)
ae=J
J:aZ= *_i32(a,uint32(x))
af=4
a0= *_i32(a,uint32(x-af))
a1=int32(*_u16(a,uint32(a0)))
*_u16(a,uint32(aZ))=uint16(a1)
ag=ae-1
if ag!=0{x=x+af
ae=ag
goto J
}
K=J+d
goto B
E:base.MemoryFill(m,a7,int32(0),ak)
goto F
G:n=L+u
ao=an
K:ba= *_i32(a,uint32(n-12))
*_u16(a,uint32(ba))=uint16(r)
bb= *_i32(a,uint32(n-8))
*_u16(a,uint32(bb))=uint16(r)
ap=4
bc= *_i32(a,uint32(n-ap))
*_u16(a,uint32(bc))=uint16(r)
bd= *_i32(a,uint32(n))
*_u16(a,uint32(bd))=uint16(r)
N=ao+ap
if j&2147483644!=N{n=n+16
ao=N
goto K
}
if al==0{k=j
goto a
}
aq=N
goto H
p: *_i32(a,uint32(f)+20)=q
*_i32(a,uint32(f)+24)=p
aH=0
goto i
g: *_i32(a,uint32(o)+28)=1
goto b
h:br= *_i32(a,uint32(aG)+12)
*_i32(a,uint32(o)+28)=br
goto b
}
func Fn30503(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,aA,aB,aC,c,b,o,w,U,x,V,d,W,g,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,y,z,i,A,aN,aO,aP,aQ int32
var aR,aS,B,C,X,aT,aU,Y,Z,aV,aW,j,D,E,aa,ab int32
var ac,ad,k,ae,F,G,H,af,ag,p,I,q,ah,aX,aY,ai int32
var J,r,s,K,aj,L,ak,al,am,an,aZ,a0,a1,e,l,h int32
var a2,a3,a4,a5,ao,N,O,ap,aq,ar,as,t,P,u,a6,at int32
var au,av,aw,ax,a7,a8,a9,Q,R,S,ay,T,v,az,ba,bb int32
var bc,f int32
n=0
aA=m.G0
aB=m.G4
if aA-aB<65536{goto f
}
aC=m.G0
c=aC-32
m.G0=c
b= *_i32(a,uint32(l0)+444)
o= *_i32(a,uint32(b)+124)
if 0<o{goto g
}
aW= *_i32(a,uint32(b)+16)
if aW!=0{goto c
}
h: *_i32(a,uint32(c)+28)=l0
j= *_i32(a,uint32(l0)+24)
D= *_i32(a,uint32(j))
*_i32(a,uint32(c)+12)=D
E= *_i32(a,uint32(j)+4)
*_i32(a,uint32(c)+16)=E
if l4==0{goto i
}
aa= *_i32(a,uint32(b)+24)
ab= *_i32(a,uint32(b)+20)
ac= *_i32(a,uint32(l0)+356)
if 0<ac{goto j
}
*_i32(a,uint32(j)+4)=E
*_i32(a,uint32(j))=D
*_i32(a,uint32(b)+24)=aa
*_i32(a,uint32(b)+20)=ab
f=l4
a:m.G0=c+32
return f
f:base.Wasm_trap_unreachable()
for{}
c:ba= *_i32(a,uint32(l0)+448)
bb= *_i32(a,uint32(ba))
m.T0[bb].(func(*base.Module,int32))(m,l0)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
f=l4
goto a
g:if o!=1{goto k
}
z=n
l:i=2
A=b+128+z*12
aN= *_i32(a,uint32(A))
aO= *_i32(a,uint32(l1+aN<<(uint(i)%32)))
aP= *_i32(a,uint32(A)+4)
aQ= *_i32(a,uint32(aO+l2<<(uint(i)%32)+aP<<(uint(i)%32)))
aR= *_i32(a,uint32(A)+8)
*_i32(a,uint32(b+84+z<<(uint(i)%32)))=aQ+aR*l3<<(uint(i)%32)
m:aS= *_i32(a,uint32(b)+16)
if aS==0{goto h
}
B=b+136
C=b+84
X=0
n:aT= *_i32(a,uint32(C))
aU= *_i32(a,uint32(B))
Y=l4<<2*aU
if Y!=0{goto o
}
p:Z=X+1
aV= *_i32(a,uint32(b)+124)
if Z<aV{B=B+12
C=C+4
X=Z
goto n
}
goto c
k:w=n
U=n
x=n
q:V=w+b
d=2
W=l2<<(uint(d)%32)
g=x+b
aD= *_i32(a,uint32(g+128))
aE= *_i32(a,uint32(l1+aD<<(uint(d)%32)))
aF= *_i32(a,uint32(g+132))
aG= *_i32(a,uint32(W+aE+aF<<(uint(d)%32)))
aH= *_i32(a,uint32(g+136))
*_i32(a,uint32(V+84))=aG+aH*l3<<(uint(d)%32)
aI= *_i32(a,uint32(g+140))
aJ= *_i32(a,uint32(l1+aI<<(uint(d)%32)))
aK= *_i32(a,uint32(g+144))
aL= *_i32(a,uint32(aJ+W+aK<<(uint(d)%32)))
aM= *_i32(a,uint32(g+148))
*_i32(a,uint32(V+88))=aL+aM*l3<<(uint(d)%32)
y=U+d
if o&2147483646!=y{w=w+8
U=y
x=x+24
goto q
}
if o&1==0{goto m
}
z=y
goto l
o:base.MemoryFill(m,aT,int32(0),Y)
goto p
i:f=0
goto a
j:ad=E
k=0
ae=D
F=aa
G=ac
H=ab
af=j
r:if 0<G{goto s
}
Q=ad
R=ae
S=F
ay=G
T=H
v=af
t: *_i32(a,uint32(v)+4)=Q
*_i32(a,uint32(v))=R
*_i32(a,uint32(b)+24)=S
*_i32(a,uint32(b)+20)=T
az=k+1
if az!=l4{ad=Q
k=az
ae=R
F=S
G=ay
H=T
af=v
goto r
}
f=l4
goto a
s:ag=0
p=F
I=H
q=b+248
u:ah= *_i32(a,uint32(q-204))
if p<=7{goto v
}
r=p
s=I
w:K=8
aj= *_i32(a,uint32(ah+int32(uint32(s)>>(uint(r-K)%32))&255<<2)+148)
L=aj>>(uint(K)%32)
if K<L{ak=L
al=r
am=s
goto d
}
e=aj&255
l=s
h=r-L
x:switch e{case 0:t=h
P=e
u=l
goto e
default:case 16:goto y
}
if h<e{goto z
}
ao=h
N=l
A:O= -1
ap=O<<(uint(e)%32)
aq=ao-e
ar=int32(int64(ap)^int64(O))&int32(uint32(N)>>(uint(aq)%32))
as=1
t=aq
P=int32(int64(ar)+int64(O<<(uint(e-as)%32)))>>31&int32(int64(ap)+int64(as))+ar
u=N
e:a6= *_i32(a,uint32(q))
at=b+84+a6<<2
au= *_i32(a,uint32(at))
*_i32(a,uint32(au))=P
av=4
*_i32(a,uint32(at))=au+av
aw=ag+1
ax= *_i32(a,uint32(l0)+356)
if aw<ax{ag=aw
p=t
I=u
q=q+av
goto u
}
a7= *_i32(a,uint32(l0)+24)
a8= *_i32(a,uint32(c)+12)
a9= *_i32(a,uint32(c)+16)
Q=a9
R=a8
S=t
ay=ax
T=u
v=a7
goto t
d:an=Fn30499(m,c+12,am,al,ah,ak)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
if an<0{goto B
}
a0= *_i32(a,uint32(c)+20)
a1= *_i32(a,uint32(c)+24)
e=an
l=a0
h=a1
goto x
v:aX=Fn30498(m,c+12,I,p,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
if aX==0{goto C
}
ai= *_i32(a,uint32(c)+20)
J= *_i32(a,uint32(c)+24)
if J<8{ak=1
al=J
am=ai
goto d
}
r=J
s=ai
goto w
b:return 0
C:f=k
goto a
B:f=k
goto a
y:t=h
P=32768
u=l
goto e
z:a2=Fn30498(m,c+12,l,h,e)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
if a2!=0{a4= *_i32(a,uint32(c)+20)
a5= *_i32(a,uint32(c)+24)
ao=a5
N=a4
goto A
}
f=k
goto a
}
func Fn30524(m*base.Module,l0 int32,l1 int32){a:=m.M
var au,av,aw,c,ax,ay,K,h,l,L,az,aA,aB,n,v,w int32
var d,e,i,aC,aD,b,o,N,O,j,P,p,q,Q,r,s int32
var R,x,S,y,T,z,U,A,B,C,D,V,W,E,X,Y int32
var F,Z,t,aa,ab,f,ac,ad,ae,aE,af,ag,aF,u,aG,aH int32
var G,H,ah,ai,aj,aI,aJ,ak,k,al,g,am,an,I,ao,ap int32
var J,aq,ar,as,at,aK,aL,aM int32
au=m.G0
av=m.G4
if au-av<65536{goto d
}
aw=m.G0
m.G0=aw-32
c= *_i32(a,uint32(l0)+424)
switch l1{case 0:goto e
default:case 2:goto f
}
at= *_i32(a,uint32(l0))
*_i32(a,uint32(at)+20)=4
aK= *_i32(a,uint32(at))
m.T0[aK].(func(*base.Module,int32))(m,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto g
}
a:aM=m.G0
m.G0=aM+32
return
d:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(c)+4)=19468
goto a
e:ax= *_i32(a,uint32(l0)+452)
ay= *_i32(a,uint32(ax)+32)
if ay!=0{goto h
}
*_i32(a,uint32(c)+4)=19467
i: *_i64(a,uint32(c)+56)=0
goto a
h: *_i32(a,uint32(c)+4)=19466
K= *_i32(a,uint32(l0)+36)
if 0<K{goto j
}
k: *_i32(a,uint32(c)+84)=0
*_i64(a,uint32(c)+72)=0
goto i
j:h= *_i32(a,uint32(l0)+316)
l=2
L=h-l
az= *_i32(a,uint32(c)+68)
aA= *_i32(a,uint32(c)+64)
aB= *_i32(a,uint32(l0)+216)
n=aB
v=0
l:w=v<<2
d= *_i32(a,uint32(c+16+w))
e= *_i32(a,uint32(w+az))
i= *_i32(a,uint32(w+aA))
aC= *_i32(a,uint32(n)+36)
aD= *_i32(a,uint32(n)+12)
b=base.I32_div_s(aC*aD,h)
o=b*(h+l)
if o<=0{goto b
}
N=o&3
O=0
if 4<=uint32(o){goto m
}
U=O
n:A=U<<2
B=d+A
C=A+e
D=A+i
V=N
o:W= *_i32(a,uint32(B))
*_i32(a,uint32(C))=W
*_i32(a,uint32(D))=W
E=4
X=V-1
if X!=0{B=B+E
C=C+E
D=D+E
V=X
goto o
}
b:if b<=0{goto c
}
Y=0
F=1
Z=b<<(uint(F)%32)
if Z<=F{goto p
}
t=Z
q:if t!=1{goto r
}
H=Y
s:ah=2
ai=(H+b*L)<<(uint(ah)%32)
aj=(H+b*h)<<(uint(ah)%32)
aI= *_i32(a,uint32(d+aj))
*_i32(a,uint32(e+ai))=aI
aJ= *_i32(a,uint32(ai+d))
*_i32(a,uint32(aj+e))=aJ
t:ak=b&3
k= *_i32(a,uint32(i))
al=0
if 4<=uint32(b){goto u
}
ao=al
v:ap=2
J=i+(ao<<(uint(ap)%32)-b<<(uint(ap)%32))
aq=ak
w: *_i32(a,uint32(J))=k
ar=aq-1
if ar!=0{J=J+4
aq=ar
goto w
}
c:as=v+1
if as!=K{n=n+84
v=as
goto l
}
goto k
m:j=0
P=O
x:p=j+e
q=j+d
Q= *_i32(a,uint32(q))
*_i32(a,uint32(p))=Q
r=j+i
*_i32(a,uint32(r))=Q
s=4
R= *_i32(a,uint32(q+s))
*_i32(a,uint32(p+s))=R
*_i32(a,uint32(r+s))=R
x=8
S= *_i32(a,uint32(q+x))
*_i32(a,uint32(p+x))=S
*_i32(a,uint32(r+x))=S
y=12
T= *_i32(a,uint32(q+y))
*_i32(a,uint32(p+y))=T
*_i32(a,uint32(r+y))=T
z=P+s
if o&2147483644!=z{j=j+16
P=z
goto x
}
if N==0{goto b
}
U=z
goto n
p:t=F
goto q
r:aa=b*(L<<(uint(l)%32))
ab=b*(h<<(uint(l)%32))
f=0
ac=Y
y:ad=f+(e+aa)
ae=f+(d+ab)
aE= *_i32(a,uint32(ae))
*_i32(a,uint32(ad))=aE
af=f+(ab+e)
ag=f+(aa+d)
aF= *_i32(a,uint32(ag))
*_i32(a,uint32(af))=aF
u=4
aG= *_i32(a,uint32(ae+u))
*_i32(a,uint32(ad+u))=aG
aH= *_i32(a,uint32(ag+u))
*_i32(a,uint32(af+u))=aH
G=ac+2
if t&2147483646!=G{f=f+8
ac=G
goto y
}
if t&1==0{goto t
}
H=G
goto s
u:g=i-b<<2
am=al
z: *_i32(a,uint32(g))=k
*_i32(a,uint32(g+12))=k
*_i32(a,uint32(g+8))=k
an=4
*_i32(a,uint32(g+an))=k
I=am+an
if b&2147483644!=I{g=g+16
am=I
goto z
}
if ak==0{goto c
}
ao=I
goto v
g:return
}
func Fn30528(m*base.Module,l0 int32,l1 int32){a:=m.M
var au,av,aw,c,ax,ay,K,h,l,L,az,aA,aB,n,v,w int32
var d,e,i,aC,aD,b,o,N,O,j,P,p,q,Q,r,s int32
var R,x,S,y,T,z,U,A,B,C,D,V,W,E,X,Y int32
var F,Z,t,aa,ab,f,ac,ad,ae,aE,af,ag,aF,u,aG,aH int32
var G,H,ah,ai,aj,aI,aJ,ak,k,al,g,am,an,I,ao,ap int32
var J,aq,ar,as,at,aK,aL,aM int32
au=m.G0
av=m.G4
if au-av<65536{goto d
}
aw=m.G0
m.G0=aw-32
c= *_i32(a,uint32(l0)+424)
switch l1{case 0:goto e
default:case 2:goto f
}
at= *_i32(a,uint32(l0))
*_i32(a,uint32(at)+20)=4
aK= *_i32(a,uint32(at))
m.T0[aK].(func(*base.Module,int32))(m,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto g
}
a:aM=m.G0
m.G0=aM+32
return
d:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(c)+8)=19472
goto a
e:ax= *_i32(a,uint32(l0)+452)
ay= *_i32(a,uint32(ax)+32)
if ay!=0{goto h
}
*_i32(a,uint32(c)+8)=19471
i: *_i64(a,uint32(c)+56)=0
goto a
h: *_i32(a,uint32(c)+8)=19470
K= *_i32(a,uint32(l0)+36)
if 0<K{goto j
}
k: *_i32(a,uint32(c)+84)=0
*_i64(a,uint32(c)+72)=0
goto i
j:h= *_i32(a,uint32(l0)+316)
l=2
L=h-l
az= *_i32(a,uint32(c)+68)
aA= *_i32(a,uint32(c)+64)
aB= *_i32(a,uint32(l0)+216)
n=aB
v=0
l:w=v<<2
d= *_i32(a,uint32(c+16+w))
e= *_i32(a,uint32(w+az))
i= *_i32(a,uint32(w+aA))
aC= *_i32(a,uint32(n)+36)
aD= *_i32(a,uint32(n)+12)
b=base.I32_div_s(aC*aD,h)
o=b*(h+l)
if o<=0{goto b
}
N=o&3
O=0
if 4<=uint32(o){goto m
}
U=O
n:A=U<<2
B=d+A
C=A+e
D=A+i
V=N
o:W= *_i32(a,uint32(B))
*_i32(a,uint32(C))=W
*_i32(a,uint32(D))=W
E=4
X=V-1
if X!=0{B=B+E
C=C+E
D=D+E
V=X
goto o
}
b:if b<=0{goto c
}
Y=0
F=1
Z=b<<(uint(F)%32)
if Z<=F{goto p
}
t=Z
q:if t!=1{goto r
}
H=Y
s:ah=2
ai=(H+b*L)<<(uint(ah)%32)
aj=(H+b*h)<<(uint(ah)%32)
aI= *_i32(a,uint32(d+aj))
*_i32(a,uint32(e+ai))=aI
aJ= *_i32(a,uint32(ai+d))
*_i32(a,uint32(aj+e))=aJ
t:ak=b&3
k= *_i32(a,uint32(i))
al=0
if 4<=uint32(b){goto u
}
ao=al
v:ap=2
J=i+(ao<<(uint(ap)%32)-b<<(uint(ap)%32))
aq=ak
w: *_i32(a,uint32(J))=k
ar=aq-1
if ar!=0{J=J+4
aq=ar
goto w
}
c:as=v+1
if as!=K{n=n+84
v=as
goto l
}
goto k
m:j=0
P=O
x:p=j+e
q=j+d
Q= *_i32(a,uint32(q))
*_i32(a,uint32(p))=Q
r=j+i
*_i32(a,uint32(r))=Q
s=4
R= *_i32(a,uint32(q+s))
*_i32(a,uint32(p+s))=R
*_i32(a,uint32(r+s))=R
x=8
S= *_i32(a,uint32(q+x))
*_i32(a,uint32(p+x))=S
*_i32(a,uint32(r+x))=S
y=12
T= *_i32(a,uint32(q+y))
*_i32(a,uint32(p+y))=T
*_i32(a,uint32(r+y))=T
z=P+s
if o&2147483644!=z{j=j+16
P=z
goto x
}
if N==0{goto b
}
U=z
goto n
p:t=F
goto q
r:aa=b*(L<<(uint(l)%32))
ab=b*(h<<(uint(l)%32))
f=0
ac=Y
y:ad=f+(e+aa)
ae=f+(d+ab)
aE= *_i32(a,uint32(ae))
*_i32(a,uint32(ad))=aE
af=f+(ab+e)
ag=f+(aa+d)
aF= *_i32(a,uint32(ag))
*_i32(a,uint32(af))=aF
u=4
aG= *_i32(a,uint32(ae+u))
*_i32(a,uint32(ad+u))=aG
aH= *_i32(a,uint32(ag+u))
*_i32(a,uint32(af+u))=aH
G=ac+2
if t&2147483646!=G{f=f+8
ac=G
goto y
}
if t&1==0{goto t
}
H=G
goto s
u:g=i-b<<2
am=al
z: *_i32(a,uint32(g))=k
*_i32(a,uint32(g+12))=k
*_i32(a,uint32(g+8))=k
an=4
*_i32(a,uint32(g+an))=k
I=am+an
if b&2147483644!=I{g=g+16
am=I
goto z
}
if ak==0{goto c
}
ao=I
goto v
g:return
}
func Fn30532(m*base.Module,l0 int32,l1 int32){a:=m.M
var au,av,aw,c,ax,ay,K,h,l,L,az,aA,aB,n,v,w int32
var d,e,i,aC,aD,b,o,N,O,j,P,p,q,Q,r,s int32
var R,x,S,y,T,z,U,A,B,C,D,V,W,E,X,Y int32
var F,Z,t,aa,ab,f,ac,ad,ae,aE,af,ag,aF,u,aG,aH int32
var G,H,ah,ai,aj,aI,aJ,ak,k,al,g,am,an,I,ao,ap int32
var J,aq,ar,as,at,aK,aL,aM int32
au=m.G0
av=m.G4
if au-av<65536{goto d
}
aw=m.G0
m.G0=aw-32
c= *_i32(a,uint32(l0)+424)
switch l1{case 0:goto e
default:case 2:goto f
}
at= *_i32(a,uint32(l0))
*_i32(a,uint32(at)+20)=4
aK= *_i32(a,uint32(at))
m.T0[aK].(func(*base.Module,int32))(m,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto g
}
a:aM=m.G0
m.G0=aM+32
return
d:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(c)+12)=19476
goto a
e:ax= *_i32(a,uint32(l0)+452)
ay= *_i32(a,uint32(ax)+32)
if ay!=0{goto h
}
*_i32(a,uint32(c)+12)=19475
i: *_i64(a,uint32(c)+56)=0
goto a
h: *_i32(a,uint32(c)+12)=19474
K= *_i32(a,uint32(l0)+36)
if 0<K{goto j
}
k: *_i32(a,uint32(c)+84)=0
*_i64(a,uint32(c)+72)=0
goto i
j:h= *_i32(a,uint32(l0)+316)
l=2
L=h-l
az= *_i32(a,uint32(c)+68)
aA= *_i32(a,uint32(c)+64)
aB= *_i32(a,uint32(l0)+216)
n=aB
v=0
l:w=v<<2
d= *_i32(a,uint32(c+16+w))
e= *_i32(a,uint32(w+az))
i= *_i32(a,uint32(w+aA))
aC= *_i32(a,uint32(n)+36)
aD= *_i32(a,uint32(n)+12)
b=base.I32_div_s(aC*aD,h)
o=b*(h+l)
if o<=0{goto b
}
N=o&3
O=0
if 4<=uint32(o){goto m
}
U=O
n:A=U<<2
B=d+A
C=A+e
D=A+i
V=N
o:W= *_i32(a,uint32(B))
*_i32(a,uint32(C))=W
*_i32(a,uint32(D))=W
E=4
X=V-1
if X!=0{B=B+E
C=C+E
D=D+E
V=X
goto o
}
b:if b<=0{goto c
}
Y=0
F=1
Z=b<<(uint(F)%32)
if Z<=F{goto p
}
t=Z
q:if t!=1{goto r
}
H=Y
s:ah=2
ai=(H+b*L)<<(uint(ah)%32)
aj=(H+b*h)<<(uint(ah)%32)
aI= *_i32(a,uint32(d+aj))
*_i32(a,uint32(e+ai))=aI
aJ= *_i32(a,uint32(ai+d))
*_i32(a,uint32(aj+e))=aJ
t:ak=b&3
k= *_i32(a,uint32(i))
al=0
if 4<=uint32(b){goto u
}
ao=al
v:ap=2
J=i+(ao<<(uint(ap)%32)-b<<(uint(ap)%32))
aq=ak
w: *_i32(a,uint32(J))=k
ar=aq-1
if ar!=0{J=J+4
aq=ar
goto w
}
c:as=v+1
if as!=K{n=n+84
v=as
goto l
}
goto k
m:j=0
P=O
x:p=j+e
q=j+d
Q= *_i32(a,uint32(q))
*_i32(a,uint32(p))=Q
r=j+i
*_i32(a,uint32(r))=Q
s=4
R= *_i32(a,uint32(q+s))
*_i32(a,uint32(p+s))=R
*_i32(a,uint32(r+s))=R
x=8
S= *_i32(a,uint32(q+x))
*_i32(a,uint32(p+x))=S
*_i32(a,uint32(r+x))=S
y=12
T= *_i32(a,uint32(q+y))
*_i32(a,uint32(p+y))=T
*_i32(a,uint32(r+y))=T
z=P+s
if o&2147483644!=z{j=j+16
P=z
goto x
}
if N==0{goto b
}
U=z
goto n
p:t=F
goto q
r:aa=b*(L<<(uint(l)%32))
ab=b*(h<<(uint(l)%32))
f=0
ac=Y
y:ad=f+(e+aa)
ae=f+(d+ab)
aE= *_i32(a,uint32(ae))
*_i32(a,uint32(ad))=aE
af=f+(ab+e)
ag=f+(aa+d)
aF= *_i32(a,uint32(ag))
*_i32(a,uint32(af))=aF
u=4
aG= *_i32(a,uint32(ae+u))
*_i32(a,uint32(ad+u))=aG
aH= *_i32(a,uint32(ag+u))
*_i32(a,uint32(af+u))=aH
G=ac+2
if t&2147483646!=G{f=f+8
ac=G
goto y
}
if t&1==0{goto t
}
H=G
goto s
u:g=i-b<<2
am=al
z: *_i32(a,uint32(g))=k
*_i32(a,uint32(g+12))=k
*_i32(a,uint32(g+8))=k
an=4
*_i32(a,uint32(g+an))=k
I=am+an
if b&2147483644!=I{g=g+16
am=I
goto z
}
if ak==0{goto c
}
ao=I
goto v
g:return
}
func Fn30629(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aA,k,aB,aC,b,l,d,j,F,aD,o,aE,p,aF,n,aG int32
var q,G,H,aH,aI,I,J,aJ,r,aK,K,L,s,N,O,aL int32
var aM,t,aN,aO,u,P,aP,aQ,v,Q,aR,aS,w,R,S,e int32
var T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,f,c,x,aT int32
var g,y,af,z,ag,aU,A,B,ah,ai,aV,aj,ak,al,C,D int32
var E,am,an,ao,h,i,aW,aX,ap,aq,ar,as,aY,aZ,at,au int32
var av,aw,a0,a1,ax,ay,a2,a3,a4,az int32
aA=m.G0
k=aA-288
m.G0=k
aB= *_i32(a,uint32(l0)+324)
aC= *_i32(a,uint32(l1)+80)
b=l2
l=0
for{d=l+k
j=l+aC
F=128
aD= *_i32(a,uint32(j+F))
o= -64
aE=int32(*_i16(a,uint32(b-o)))
p=aD*aE
aF= *_i32(a,uint32(j-o))
n=32
aG=int32(*_i16(a,uint32(b+n)))
q=aF*aG
G=(p+q)*10887
H=p*2012
aH=int32(*_i16(a,uint32(b)))
aI= *_i32(a,uint32(j))
I=aH*aI<<13|1024
J=192
aJ= *_i32(a,uint32(j+J))
r=96
aK=int32(*_i16(a,uint32(b+r)))
K=aJ*aK
L=5793
s=I+K*L
N=G-H+s
O=160
aL= *_i32(a,uint32(j+O))
aM=int32(*_i16(a,uint32(b+80)))
t=aL*aM
aN= *_i32(a,uint32(j+n))
aO=int32(*_i16(a,uint32(b+16)))
u=aN*aO
P=(t+u)*7447
aP=int32(*_i16(a,uint32(b+48)))
aQ= *_i32(a,uint32(j+r))
v=aP*aQ* -10033
Q=224
aR= *_i32(a,uint32(j+Q))
aS=int32(*_i16(a,uint32(b+112)))
w=aR*aS
R=(w+u)*3962
S=P-v+R
e=11
*_i32(a,uint32(d+256))=(N-S)>>(uint(e)%32)
*_i32(a,uint32(d))=(N+S)>>(uint(e)%32)
T= -11586
U=K*T+I
V=q-p
W=U+V*L
X=(u-(w+t))*10033
*_i32(a,uint32(d+Q))=(W-X)>>(uint(e)%32)
*_i32(a,uint32(d+n))=(X+W)>>(uint(e)%32)
Y=(t-w)*11409
Z=v-Y+P
aa=q*8875
ab=aa+(s-G)
*_i32(a,uint32(d-o))=(Z+ab)>>(uint(e)%32)
*_i32(a,uint32(d+J))=(ab-Z)>>(uint(e)%32)
ac=Y+v+R
ad=s-aa+H
*_i32(a,uint32(d+r))=(ac+ad)>>(uint(e)%32)
*_i32(a,uint32(d+O))=(ad-ac)>>(uint(e)%32)
*_i32(a,uint32(d+F))=(U+V*T)>>(uint(e)%32)
ae=l+4
if ae!=n{b=b+2
l=ae
continue
}
break
break
}
f=aB+128
c=k
x=0
for{aT= *_i32(a,uint32(l3+x))
g=aT+l4
y= *_i32(a,uint32(c+20))
af=4
z= *_i32(a,uint32(c+af))
ag=(y+z)*7447
aU= *_i32(a,uint32(c+12))
A=aU* -10033
B= *_i32(a,uint32(c+28))
ah=(B+z)*3962
ai=ag-A+ah
aV= *_i32(a,uint32(c))
aj=aV<<13+131072
ak= *_i32(a,uint32(c+24))
al=5793
C=aj+ak*al
D= *_i32(a,uint32(c+16))
E= *_i32(a,uint32(c+8))
am=(D+E)*10887
an=D*2012
ao=C+(am-an)
h=18
i=1023
aW=int32(*_u8(a,uint32(f+int32(uint32(ai+ao)>>(uint(h)%32))&i)))
*_u8(a,uint32(g))=uint8(aW)
aX=int32(*_u8(a,uint32(f+int32(uint32(ao-ai)>>(uint(h)%32))&i)))
*_u8(a,uint32(g)+8)=uint8(aX)
ap=(z-(y+B))*10033
aq=ak*-11586+aj
ar=E-D
as=aq+ar*al
aY=int32(*_u8(a,uint32(f+int32(uint32(ap+as)>>(uint(h)%32))&i)))
*_u8(a,uint32(g)+1)=uint8(aY)
aZ=int32(*_u8(a,uint32(f+int32(uint32(as-ap)>>(uint(h)%32))&i)))
*_u8(a,uint32(g)+7)=uint8(aZ)
at=(y-B)*11409
au=A-at+ag
av=E*8875
aw=av+(C-am)
a0=int32(*_u8(a,uint32(f+int32(uint32(au+aw)>>(uint(h)%32))&i)))
*_u8(a,uint32(g)+2)=uint8(a0)
a1=int32(*_u8(a,uint32(f+int32(uint32(aw-au)>>(uint(h)%32))&i)))
*_u8(a,uint32(g)+6)=uint8(a1)
ax=at+A+ah
ay=C-av+an
a2=int32(*_u8(a,uint32(f+int32(uint32(ax+ay)>>(uint(h)%32))&i)))
*_u8(a,uint32(g)+3)=uint8(a2)
a3=int32(*_u8(a,uint32(f+int32(uint32(ay-ax)>>(uint(h)%32))&i)))
*_u8(a,uint32(g)+5)=uint8(a3)
a4=int32(*_u8(a,uint32(f+int32(uint32(aq+ar*268423870)>>(uint(h)%32))&i)))
*_u8(a,uint32(g)+4)=uint8(a4)
az=x+af
if az!=36{c=c+32
x=az
continue
}
break
break
}
m.G0=k+288
return
}
func Fn31103(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bf,bg,bh,b,i,bi,D,h,X,r,Y,bj,bk,Z,bl,aa int32
var bm,ab,bn,bo,bp,e,f,bq,br,bs,j,ac,ad,bt,bu,ae int32
var bv,d,af,ag,bw,bx,ah,by,bz,E,bA,bB,bC,bD,k,F int32
var ai,l,aj,ak,al,am,s,an,ao,c,ap,bE,aq,ar,bF,as int32
var bG,at,bH,au,bI,av,bJ,aw,bK,ax,bL,ay,az,aA,n,aB int32
var bM,aC,bN,aD,bO,bP,aE,aF,aG,aH,aI,bQ,aJ,aK,bR,aL int32
var o,aM,aN,aO,p,G,t,u,v,w,H,I,J,K,x,L int32
var N,y,O,P,aP,Q,R,S,T,aQ,aR,bS,bT,g,aS,U int32
var z,aT,V,bU,W,bV,bW,bX,bY,bZ,b0,b1,q int32
var b2,b3,b4,b5,b6,b7,b8,b9,ca,aU,aV,A,B,C,aW,aX int64
var aY,aZ,cb,cc,a0,a1,a2,a3,cd,ce,cf,a4,cg,a5,a6,a7 int64
var a8,ch,ci,a9,cj,ba,bb,bc,bd,ck,cl,be,cm int64
bf=m.G0
bg=m.G4
if bf-bg<65536{goto i
}
bh=m.G0
b=bh-1552
m.G0=b
i= *_i32(a,uint32(l0)+4)
bi= *_i32(a,uint32(i)+16)
if uint32(bi)<=uint32(l2){q=6
goto a
}
D= *_i32(a,uint32(i)+136)
b2= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+164)=b2
if l3&1024!=0{goto j
}
h=l3
k:X=h&1
r=0
*_u8(a,uint32(l0)+161)=uint8(base.B2i32(X==r))
Y=base.B2i32(h&3==r)
*_u8(a,uint32(l0)+160)=uint8(Y)
bj= *_i32(a,uint32(D)+12)
bk= *_i32(a,uint32(bj))
Z=m.T0[bk].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,b+36,i,l1,l0,r,r,Y,int32(uint32(h)>>16)&15,19855)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
if Z!=0{q=Z
goto a
}
aa=h&1024
bm=int32(uint32(aa)>>10)
*_u8(a,uint32(b)+105)=uint8(bm)
ab=Fn31104(m,b+36,l2)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
if ab==0{goto l
}
bZ= *_i32(a,uint32(D)+12)
b0= *_i32(a,uint32(bZ)+4)
m.T0[b0].(func(*base.Module,int32))(m,b+36)
a=m.M
b1=m.ExcPending
if b1!=0{goto b
}
q=ab
a:m.G0=b+1552
return q
i:base.Wasm_trap_unreachable()
for{}
j:h=l3|3
goto k
b:return 0
l:b3= *_i64(a,uint32(b)+1424)
*_i64(a,uint32(b)+24)=b3
b4= *_i64(a,uint32(b)+1416)
*_i64(a,uint32(b)+16)=b4
bo=int32(*_u8(a,uint32(l0)+161))
bp=int32(*_u8(a,uint32(l0)+160))
e= *_i32(a,uint32(b)+1432)
f= *_i32(a,uint32(b)+1436)
bq= *_i32(a,uint32(D)+12)
br= *_i32(a,uint32(bq)+4)
m.T0[br].(func(*base.Module,int32))(m,b+36)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
if aa!=0{goto m
}
*_i32(a,uint32(l0)+72)=1869968492
bu= *_i32(a,uint32(l0)+124)
ae=bu&1
*_i32(a,uint32(l0)+124)=ae|4
bv=int32(*_u16(a,uint32(l1)+14))
if uint32(bv)<=23{goto n
}
o:d=l0+108
af= *_i32(a,uint32(b)+76)
*_i32(a,uint32(l0)+40)=(af+af>>31+32768)& -65536>>16
ag= *_i32(a,uint32(b)+76)
bw= *_i32(a,uint32(l0)+156)
bx=0
*_u8(a,uint32(bw)+8)=uint8(bx)
ah=16
*_i32(a,uint32(l0)+56)=(ag+ag>>31+32768)& -65536>>(uint(ah)%32)
by= *_i32(a,uint32(i)+208)
bz= *_i32(a,uint32(i)+200)
E=(by-bz)>>(uint(ah)%32)
*_i32(a,uint32(l0)+60)=E
*_i32(a,uint32(l0)+52)=E
bA= *_i32(a,uint32(b)+16)
if bA!=65536{goto d
}
bB= *_i32(a,uint32(b)+28)
if bB!=65536{goto d
}
bC= *_i32(a,uint32(b)+20)
if bC!=0{goto d
}
bD= *_i32(a,uint32(b)+24)
if bD==0{am=E
goto p
}
d:k=b+16
if d==0{goto c
}
if k==0{goto c
}
F= *_i32(a,uint32(d)+4)
if F==0{goto c
}
ai=int32(*_u16(a,uint32(d)+2))
if ai==0{goto c
}
b7=int64(*_i32(a,uint32(k)+12))
b8=int64(*_i32(a,uint32(k)+8))
b9=int64(*_i32(a,uint32(k)+4))
ca=int64(*_i32(a,uint32(k)))
l=F
q:aj=l+4
aU=int64(*_i32(a,uint32(aj)))
aV=b7*aU
A=63
B=32768
C=16
aW=int64(*_i32(a,uint32(l)))
aX=b8*aW
*_i32(a,uint32(aj))=base.I32_wrap_i64(int64(uint64(aV+aV>>(uint(A)%64)+B)>>(uint(C)%64)))+base.I32_wrap_i64(int64(uint64(aX+aX>>(uint(A)%64)+B)>>(uint(C)%64)))
aY=aU*b9
aZ=aW*ca
*_i32(a,uint32(l))=base.I32_wrap_i64(int64(uint64(aY+aY>>(uint(A)%64)+B)>>(uint(C)%64)))+base.I32_wrap_i64(int64(uint64(aZ+aZ>>(uint(A)%64)+B)>>(uint(C)%64)))
ak=l+8
if uint32(ak)<uint32(F+ai<<3){l=ak
goto q
}
c:cb=int64(*_i32(a,uint32(b)+16))
cc=int64(*_i32(a,uint32(l0)+40))
a0=cb*cc
a1=63
a2=32768
a3=16
cd=int64(uint64(a0+a0>>(uint(a1)%64)+a2)>>(uint(a3)%64))
*_u32(a,uint32(l0)+40)=uint32(cd)
ce=int64(*_i32(a,uint32(b)+28))
cf=int64(*_i32(a,uint32(l0)+52))
a4=ce*cf
al=base.I32_wrap_i64(int64(uint64(a4+a4>>(uint(a1)%64)+a2)>>(uint(a3)%64)))
*_i32(a,uint32(l0)+52)=al
am=al
p:if e|f!=0{goto r
}
aF=am
s:if bo&255!=0{goto t
}
aG=X
u:if aG==0{goto v
}
w:p=0
if d==p{goto f
}
if b==0{goto f
}
G=int32(*_u16(a,uint32(d)+2))
if G==0{goto x
}
t= *_i32(a,uint32(d)+4)
u= *_i32(a,uint32(t)+4)
v= *_i32(a,uint32(t))
if G==1{goto y
}
w=t+8
H=u
I=v
J=u
K=v
z:x= *_i32(a,uint32(w+4))
if J<x{goto A
}
L=J
B:if x<H{goto C
}
N=H
D:y= *_i32(a,uint32(w))
if K<y{goto E
}
O=K
F:if y<I{goto G
}
P=I
H:aP=w+8
if uint32(aP)<uint32(t+G<<3){w=aP
H=N
I=P
J=L
K=O
goto z
}
Q=N
R=P
S=L
T=O
g: *_i32(a,uint32(b)+8)=T
*_i32(a,uint32(b))=R
*_i32(a,uint32(b)+12)=S
*_i32(a,uint32(b)+4)=Q
f:aQ= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+36)=aQ
aR= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+32)=aR
bS= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+24)=bS-aR
bT= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l0)+28)=aQ-bT
if h&16!=0{goto I
}
J:q=0
goto a
m:j= *_i32(a,uint32(l0)+156)
ac= *_i32(a,uint32(b)+68)
*_i32(a,uint32(l0)+32)=(ac+ac>>31+32768)& -65536>>16
ad= *_i32(a,uint32(b)+76)
*_i32(a,uint32(l0)+40)=(ad+ad>>31+32768)& -65536>>16
b5= *_i64(a,uint32(b)+24)
bt=1
*_u8(a,uint32(j)+8)=uint8(bt)
*_i64(a,uint32(j)+20)=b5
b6= *_i64(a,uint32(b)+16)
*_i64(a,uint32(j)+12)=b6
*_i32(a,uint32(j)+32)=f
*_i32(a,uint32(j)+28)=e
q=0
goto a
n: *_i32(a,uint32(l0)+124)=ae|260
goto o
r:if d==0{goto e
}
s=int32(*_u16(a,uint32(d)+2))
if s==0{goto e
}
an=s&3
ao= *_i32(a,uint32(d)+4)
if 4<=uint32(s){goto K
}
aA=ao
L:n=aA
aB=0
M:bM= *_i32(a,uint32(n))
*_i32(a,uint32(n))=bM+e
aC=n+4
bN= *_i32(a,uint32(aC))
*_i32(a,uint32(aC))=bN+f
aD=aB+1
if aD&65535!=an{n=n+8
aB=aD
goto M
}
e:bO= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=bO+e
bP= *_i32(a,uint32(l0)+52)
aE=bP+f
*_i32(a,uint32(l0)+52)=aE
aF=aE
goto s
K:c=ao
ap=0
N:bE= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bE+e
aq=4
ar=c+aq
bF= *_i32(a,uint32(ar))
*_i32(a,uint32(ar))=bF+f
as=c+8
bG= *_i32(a,uint32(as))
*_i32(a,uint32(as))=bG+e
at=c+12
bH= *_i32(a,uint32(at))
*_i32(a,uint32(at))=bH+f
au=c+16
bI= *_i32(a,uint32(au))
*_i32(a,uint32(au))=bI+e
av=c+20
bJ= *_i32(a,uint32(av))
*_i32(a,uint32(av))=bJ+f
aw=c+24
bK= *_i32(a,uint32(aw))
*_i32(a,uint32(aw))=bK+e
ax=c+28
bL= *_i32(a,uint32(ax))
*_i32(a,uint32(ax))=bL+f
ay=c+32
az=ap+aq
if az&65535!=s&65532{c=ay
ap=az
goto N
}
if an==0{goto e
}
aA=ay
goto L
t:aG=0
goto u
v:aH= *_i32(a,uint32(l0)+168)
aI= *_i32(a,uint32(l0)+164)
if bp!=0{goto O
}
P:aJ= *_i32(a,uint32(b)+52)
aK=int32(*_u16(a,uint32(aJ)+2))
if aK==0{goto h
}
bR= *_i32(a,uint32(aJ)+4)
aL=aK+1
o=bR
Q:cg=int64(*_i32(a,uint32(o)))
a5=cg*base.I64_extend_i32_s(aI)
a6=63
a7=32768
a8=16
ch=int64(uint64(a5+a5>>(uint(a6)%64)+a7)>>(uint(a8)%64))
*_u32(a,uint32(o))=uint32(ch)
aM=o+4
ci=int64(*_i32(a,uint32(aM)))
a9=ci*base.I64_extend_i32_s(aH)
cj=int64(uint64(a9+a9>>(uint(a6)%64)+a7)>>(uint(a8)%64))
*_u32(a,uint32(aM))=uint32(cj)
aN=1
aO=aL-aN
if uint32(aN)<uint32(aO){aL=aO
o=o+8
goto Q
}
h:ba=base.I64_extend_i32_s(aF)*base.I64_extend_i32_s(aH)
bb=63
bc=32768
bd=16
ck=int64(uint64(ba+ba>>(uint(bb)%64)+bc)>>(uint(bd)%64))
*_u32(a,uint32(l0)+52)=uint32(ck)
cl=int64(*_i32(a,uint32(l0)+40))
be=cl*base.I64_extend_i32_s(aI)
cm=int64(uint64(be+be>>(uint(bb)%64)+bc)>>(uint(bd)%64))
*_u32(a,uint32(l0)+40)=uint32(cm)
goto w
O:bQ= *_i32(a,uint32(b)+108)
if bQ!=0{goto h
}
goto P
x:Q=p
R=p
S=p
T=p
goto g
y:Q=u
R=v
S=u
T=v
goto g
A:L=x
goto B
C:N=x
goto D
E:O=y
goto F
G:P=y
goto H
I:g=l0+24
aS= *_i32(a,uint32(l0)+52)
U= *_i32(a,uint32(g)+4)
z= *_i32(a,uint32(g)+12)
if z<U{goto R
}
aT=z
S:if z<0{goto T
}
V=U-z
U:if aS==0{goto V
}
W=aS
W: *_i32(a,uint32(g)+28)=W
bV=base.I32_div_s(W-V,int32(2))
*_i32(a,uint32(g)+24)=bV
bW= *_i32(a,uint32(g)+8)
bX= *_i32(a,uint32(g)+16)
bY=base.I32_div_s(bX,int32(-2))
*_i32(a,uint32(g)+20)=bW+bY
goto J
R:aT=U
goto S
T:V=aT
goto U
V:bU=base.I32_div_s(V*12,int32(10))
W=bU
goto W
}
func Fn31528(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,K,g,L,c,e,j,f,h,N,O,l,d,i,P,Q int32
var R,S,T,w,U,V,W,X,x,ay,az,Y,Z,aa,ab,aA int32
var aB,n,aC,ac,k,ad,aD,ae,o,af,aE,aF,aG,aH,ag,y int32
var ah,z,A,aI,B,ai,aj,ak,al,am,aJ,p,C,an,ao,ap int32
var aq,aK,aL,aM,aN,aO,aP,ar,D,E,as,q,at,au,F,G int32
var H,r,I,s,J,t,b int32
var av,u,aw,ax,aQ int64
v=0
*_i32(a,uint32(l0)+1144)=l1
*_i32(a,uint32(l0)+64)=v
*_i32(a,uint32(l0)+1140)=l1
K=l0+1140
*_i32(a,uint32(l0)+1344)=K
g=l0+112
*_i32(a,uint32(l0)+1136)=g
L=l1+l2
*_i32(a,uint32(l0)+1148)=L
c=160
if l2==v{b=c
goto a
}
e=l1
j=L
f=v
h=1140
N=K
g:O=1
l=e+O
d= *_i32(a,uint32(l0)+1136)
i=int32(*_u8(a,uint32(e)))
switch i-O{case 0,2,3,4,5,6,7,8,13,14,20,21,29,30:b=c
goto a
case 1,15,16,17,18,19,22,23,24,25,26,27,28:goto h
case 9:goto i
case 10:goto j
case 11:goto k
case 12:goto l
default:}
if i==255{goto m
}
h:if uint32(i)<32{b=c
goto a
}
if uint32(i)<=246{goto n
}
Q=e+2
if uint32(j)<uint32(Q){b=c
goto a
}
R=i<<8
S=int32(*_u8(a,uint32(l)))
if uint32(i)<=250{goto o
}
T=64148-(R|S)
p:w=T
U=Q
q:V=f&255
if V!=0{goto r
}
W=w<<16
s:F=W
G=U
H=base.B2i32(V!=0)
b:if 1020<d-g{b=c
goto a
}
*_i32(a,uint32(d))=F
r=G
I=d+4
s=j
J=H
t=h
c: *_i32(a,uint32(l0)+1136)=I
if uint32(r)<uint32(s){e=r
j=s
f=J
h=t
N=l0+t
goto g
}
b=c
a:return b
m:D=e+5
if uint32(j)<uint32(D){b=c
goto a
}
E= *_i32(a,uint32(e)+1)
as=8
q=int32(uint32((E^base.I32_rotr(E,int32(16)))&-16711936)>>(uint(as)%32))^base.I32_rotr(E,as)
if uint32(q-32001)<=4294903294{goto t
}
at=f&255
if at!=0{goto u
}
au=q<<16
v:F=au
G=D
H=base.B2i32(at!=0)
goto b
d: *_i32(a,uint32(l0)+44)=ar
b=0
goto a
w:aK= *_i32(a,uint32(d-16))
aL= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=aK+aL
aM= *_i32(a,uint32(d-12))
aN= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=aM+aN
aO= *_i32(a,uint32(d-8))
*_i32(a,uint32(l0)+40)=aO
*_i32(a,uint32(l0)+64)=1
aP= *_i32(a,uint32(d-4))
ar=aP
goto d
e:r=an
I=ao
s=ap
J=0
t=aq
goto c
f: *_i32(a,uint32(k))=p
*_i32(a,uint32(k)+8)=C
if p==0{b=c
goto a
}
*_i32(a,uint32(l0)+1344)=k
an=p
ao=Y
ap=C
aq=ac
goto e
x:aj= *_i32(a,uint32(l0)+1360)
ak=0
if ak<aj{goto y
}
al=ak
z:am=o+al
*_i32(a,uint32(k)+4)=am
aJ= *_i32(a,uint32(ae)+4)
p=am
C=aJ
goto f
A:ag=d-8
y= *_i32(a,uint32(ag))
ah=d-4
z= *_i32(a,uint32(ah))
A=0
av=base.I64_extend_i32_s(z)
aI=base.B2i32(z<A)
if z<A{goto B
}
u=av
C:if u==0{goto D
}
aw=base.I64_extend_i32_s(y)
if y<0{goto E
}
ax=aw
F:aQ=base.I64_div_u_s(ax<<16+int64(uint64(u)>>1),u)
B=base.I32_wrap_i64(aQ)
G:if base.B2i32(y<0)^aI!=0{goto H
}
ai=B
I: *_i32(a,uint32(ag))=ai
an=e+2
ao=ah
ap=j
aq=h
goto e
J:aF= *_i32(a,uint32(d-8))
aG= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=aF+aG
*_i32(a,uint32(l0)+64)=1
aH= *_i32(a,uint32(d-4))
*_i32(a,uint32(l0)+40)=aH
ar=0
goto d
K:Y=d-4
Z=int32(*_i16(a,uint32(Y)+2))
aa= *_i32(a,uint32(l0)+1376)
if aa!=0{goto L
}
n=Z
M:if n<0{b=c
goto a
}
aC= *_i32(a,uint32(l0)+1364)
if aC<=n{b=c
goto a
}
if 1320<h{b=c
goto a
}
*_i32(a,uint32(N))=l
ac=h+12
k=l0+ac
ad=n<<2
aD= *_i32(a,uint32(l0)+1368)
ae=ad+aD
o= *_i32(a,uint32(ae))
*_i32(a,uint32(k)+4)=o
af= *_i32(a,uint32(l0)+1372)
if af==0{goto x
}
aE= *_i32(a,uint32(af+ad))
p=o
C=o+aE
goto f
N:if h<=1140{b=c
goto a
}
X=h-12
x=l0+X
*_i32(a,uint32(l0)+1344)=x
ay= *_i32(a,uint32(x)+8)
az= *_i32(a,uint32(x))
r=az
I=d
s=ay
J=0
t=X
goto c
O:if 5<=d-g{goto A
}
return 161
l:if f&255!=0{b=c
goto a
}
if 5<=d-g{goto J
}
return 161
i:if f&255!=0{b=c
goto a
}
if 4<=d-g{goto K
}
return 161
j:if f&255!=0{b=c
goto a
}
if 0<=d-g{goto N
}
return 161
k:if uint32(j)<=uint32(l){b=c
goto a
}
P=int32(*_u8(a,uint32(e)+1))
if P==12{goto O
}
if P!=7{b=c
goto a
}
if f&255!=0{b=c
goto a
}
if 16<=d-g{goto w
}
return 161
n:w=i-139
U=l
goto q
o:T=R+S-63124
goto p
r:W=w
goto s
L:ab=Fn30744(m,Z,aa)
a=m.M
aA=m.ExcPending
if aA!=0{goto P
}
if ab==0{b=c
goto a
}
aB= *_i32(a,uint32(ab))
n=aB
goto M
P:return 0
B:u=0-av
goto C
D:B=2147483647
goto G
E:ax=0-aw
goto F
H:ai=A-B
goto I
y:al=aj
goto z
t:if f&255==0{F=q
G=D
H=1
goto b
}
b=c
goto a
u:au=q
goto v
}
func Fn32941(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32)int32{a:=m.M
var d,X,Y,Z,b,aa,w,ab,ac,ad,x,ae,af,ag,y,ah int32
var ai,aj,ak,al,z,am,an,ao,ap,A,aq,ar,as,at,o,B int32
var au,e,f,j,p,k,g,av,C,q,aw,ax,D,l,E,ay int32
var az,F,aA,G,h,n,aB,i,aC,H,r,aD,aE,I,J,K int32
var aF,aG,L,aH,N,aI,O,s,aJ,t,P,Q,aK,R,aL,aM int32
var S,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1 int32
var a2,a3,a4,a5,T,a6,a7,a8,a9,U,ba,c int32
var bb,bc,V,W float64
var bd,be,bf,bg,bh,u,bi,bj,bk,bl,bm,v int64
_,_=a6,a8
d=0
X=m.G0
Y=m.G4
if X-Y<65536{goto k
}
Z=m.G0
b=Z-144
m.G0=b
*_i32(a,uint32(b)+140)=0
aa= *_i32(a,uint32(l0)+148)
if aa==2{goto d
}
w=l0+148
ab=Fn35370(m,w)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{goto d
}
Fn32940(m,l0,b+140)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
x= *_i32(a,uint32(b)+140)
*_i32(a,uint32(l0)+152)=x
Fn35371(m,w)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
y=x
l:if 0<y{c=d
goto b
}
ah= *_i32(a,uint32(l0)+100)
if ah==0{goto e
}
if l2==0{goto f
}
ai= *_i32(a,uint32(l0)+132)
bb= *_f64(a,uint32(ai)+8)
if base.F64_ne(l1,bb)!=0{goto f
}
aj= *_i32(a,uint32(l0)+132)
Fn33787(m,l3,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c=1
b:m.G0=b+144
return c
k:base.Wasm_trap_unreachable()
for{}
d:af= *_i32(a,uint32(l0)+152)
if 0<af{c=d
goto b
}
ag= *_i32(a,uint32(b)+140)
y=ag
goto l
a:return 0
e:o= *_i32(a,uint32(l0)+136)
if o==0{c=d
goto b
}
B=int32(*_i16(a,uint32(l0)+128))
au=int32(*_u16(a,uint32(l0)+72))
e=int32(*_i16(a,uint32(l0)+70))
f=int32(*_i16(a,uint32(l0)+68))
j=base.I32_extend16_s(au+(e+f))-1
p=base.I32_extend16_s(j)
if p<B{E=p
goto m
}
k=j
g=p
n:if base.I32_extend16_s(k)<f{goto o
}
q=base.I32_extend16_s(k-f)
if q<e{goto p
}
ax= *_i32(a,uint32(l0)+84)
D=ax+base.I32_extend16_s(q-e)<<3
bg=int64(*_u32(a,uint32(D)))
bh=int64(*_u32(a,uint32(D+4)))
u=bg<<32|bh
g:V=base.F64_mul(base.F64_convert_i64_s(u),float64(1000))
if base.F64_gt(l1,V)!=0{goto h
}
if base.B2i32(l2!=0)|base.F64_ne(l1,V)==0{goto h
}
l=base.I32_extend16_s(k-1)
if B<=l{k=l
g=l
goto n
}
E=l
m:if E==j{goto i
}
ay= *_i32(a,uint32(l0)+124)
Fn33787(m,l3,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
c=1
goto b
f:al= *_i32(a,uint32(l0)+132)
bc= *_f64(a,uint32(al)+8)
if base.F64_ge(l1,bc)==0{goto e
}
z= *_i32(a,uint32(l0)+100)
am= *_i32(a,uint32(z))
an= *_i32(a,uint32(am)+36)
ao=m.T0[an].(func(*base.Module,int32)int32)(m,z)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{c=d
goto b
}
A= *_i32(a,uint32(l0)+144)
aq= *_i32(a,uint32(A))
ar= *_i32(a,uint32(aq)+56)
as=m.T0[ar].(func(*base.Module,int32,float64,int32,int32)int32)(m,A,l1,l2,l3)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c=as
goto b
i:U= *_i32(a,uint32(l0)+132)
if U==0{c=d
goto b
}
Fn33787(m,l3,U)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
c=1
goto b
q:F= *_i32(a,uint32(l0)+96)
aA=int32(*_u8(a,uint32(F+g)))
G=2
h= *_i32(a,uint32(o+aA<<(uint(G)%32)))
n=g+1
aB=int32(*_u8(a,uint32(F+n)))
i= *_i32(a,uint32(o+aB<<(uint(G)%32)))
if base.I32_extend16_s(n)<f{goto r
}
r=base.I32_extend16_s(n-f)
if r<e{goto s
}
aE= *_i32(a,uint32(l0)+84)
I=aE+base.I32_extend16_s(r-e)<<3
bl=int64(*_u32(a,uint32(I)))
bm=int64(*_u32(a,uint32(I+4)))
v=bl<<32|bm
j:J=2
*_u16(a,uint32(b)+80)=uint16(J)
K=26254004
*_i32(a,uint32(b)+76)=K
*_u16(a,uint32(b)+16)=uint16(J)
*_i32(a,uint32(b)+12)=K
Fn33748(m,h,b+76)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn33748(m,i,b+12)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
W=base.F64_mul(base.F64_convert_i64_s(v),float64(1000))
L=int32(*_u16(a,uint32(b)+80))
if L&1!=0{goto t
}
N=int32(*_u16(a,uint32(b)+16))
if N&1!=0{goto c
}
aI= *_i32(a,uint32(b)+84)
O=base.I32_extend16_s(L)
if O<0{goto u
}
s=O>>5
v:aJ= *_i32(a,uint32(b)+20)
t=base.I32_extend16_s(N)
if t<0{goto w
}
P=t>>5
x:if s!=P{goto c
}
Q=b+76
aK= *_i32(a,uint32(b)+28)
if t&2!=0{goto y
}
R=aK
z:aL= *_i32(a,uint32(Q)+16)
aM=int32(*_u16(a,uint32(Q)+4))
if aM&2!=0{goto A
}
S=aL
B:aN=Fn37983(m,S,R,s<<1)
a=m.M
if base.B2i32(aN==0)==0{goto c
}
C:aO= *_i32(a,uint32(h)+68)
aP= *_i32(a,uint32(i)+68)
if aO!=aP{goto c
}
aQ= *_i32(a,uint32(h)+72)
aR= *_i32(a,uint32(i)+72)
if aQ!=aR{goto c
}
aS= *_i32(a,uint32(l0))
aT= *_i32(a,uint32(aS)+56)
aU=m.T0[aT].(func(*base.Module,int32,float64,int32,int32)int32)(m,l0,W,0,l3)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
T=aU
D:a6=Fn35521(m,b+12)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8=Fn35521(m,b+76)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
c=T
goto b
E:if g!=j{goto q
}
goto i
h:goto E
o:av= *_i32(a,uint32(l0)+76)
C=av+g<<3
bd=int64(*_u32(a,uint32(C)))
be=int64(*_u32(a,uint32(C+4)))
u=bd<<32|be
goto g
p:aw= *_i32(a,uint32(l0)+80)
bf=int64(*_i32(a,uint32(aw+q<<2)))
u=bf
goto g
r:aC= *_i32(a,uint32(l0)+76)
H=aC+n<<16>>13
bi=int64(*_u32(a,uint32(H)))
bj=int64(*_u32(a,uint32(H+4)))
v=bi<<32|bj
goto j
s:aD= *_i32(a,uint32(l0)+80)
bk=int64(*_i32(a,uint32(aD+r<<2)))
v=bk
goto j
c: *_f64(a,uint32(l3)+8)=W
aW= *_i32(a,uint32(h))
aX= *_i32(a,uint32(aW)+12)
aY=m.T0[aX].(func(*base.Module,int32)int32)(m,h)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn33790(m,l3,aY)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(i))
a2= *_i32(a,uint32(a1)+12)
a3=m.T0[a2].(func(*base.Module,int32)int32)(m,i)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn33791(m,l3,a3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
T=1
goto D
t:aH=int32(*_u16(a,uint32(b)+16))
if aH&1!=0{goto C
}
goto c
u:s=aI
goto v
w:P=aJ
goto x
y:R=b+18
goto z
A:S=b+82
goto B
}
func Fn34556(m*base.Module,l0 int32,l1 int32){a:=m.M
var ay,f,k,az,aA,aB,P,aC,aD,p,aE,aF,Q,R,S,aG int32
var z,u,T,l,c,aH,aI,aJ,aK,U,b,g,aL,aM,aN,A int32
var aO,aP,aQ,aR,aS,B,aT,aU,d,aV,q,aW,aX,h,aY,aZ int32
var e,a0,a1,a2,a3,v,a4,V,a5,W,X,C,Y,Z,a6,D int32
var aa,ab,a7,ac,a8,ad,a9,ba,w,x,bb,E,ae,F,af,ag int32
var bc,r,ah,G,bd,ai,n,H,be,aj,I,bf,bg,ak,y,al int32
var am,J,bh,o,K,i,bi,bj,bk,L,bl,bm,bn,bo,bp,N int32
var bq,br,s,bs,bt,j,bu,bv,bw,bx,O,an,ao,by,bz,bA int32
var ap,bB,bC,aq,bD,bE,ar,as,bF,t,at,au,bG,bH,bI,bJ int32
var bK,bL,bM,av,aw,ax int32
_,_=aC,bK
ay=m.G0
f=ay-16
m.G0=f
k=Fn34278(m,32)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if k==0{goto k
}
aA=Fn35352(m,l1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
P=0
*_i32(a,uint32(k)+4)=P
*_i32(a,uint32(k))=aA
aC=Fn35873(m,k+8,20621,P,l1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(l0)+52)=k
p=l0+52
aE= *_i32(a,uint32(l1))
if aE<=0{goto l
}
t=k
at=p
au=f
m:bG= *_i32(a,uint32(t))
Fn35353(m,bG)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(t)+4)
Fn34280(m,bI)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK=Fn35874(m,t+8)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn33742(m,t)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
av=at
aw=au
n: *_i32(a,uint32(av))=0
ax=aw
o:m.G0=ax+16
return
a:return
k: *_i32(a,uint32(l1))=7
av=l0+52
aw=f
goto n
l:aF= *_i32(a,uint32(l0)+32)
Q=0
R=1
S=Fn35194(m,aF,Q,R,R,Q,f+12)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if 0<=S{goto p
}
q:bz= *_i32(a,uint32(p))
bA= *_i32(a,uint32(bz))
ap=1
bB=Fn35357(m,bA,ap,ap,l1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
aq= *_i32(a,uint32(p))
*_i32(a,uint32(aq)+4)=bB
bD= *_i32(a,uint32(aq))
Fn35353(m,bD)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
ar= *_i32(a,uint32(p))
as=0
*_i32(a,uint32(ar))=as
bF= *_i32(a,uint32(l1))
if bF<=as{ax=f
goto o
}
t=ar
at=p
au=f
goto m
p:z=0
u=S
r:T= *_i32(a,uint32(f)+12)
if T!=1{goto s
}
t:bx= *_i32(a,uint32(l0)+32)
O=1
an=u+O
ao=Fn35194(m,bx,an,O,O,0,f+12)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if 0<=ao{z=an
u=ao
goto r
}
goto q
s:l= *_i32(a,uint32(l0)+52)
c=T&65535
if c==1{goto c
}
aH=int32(*_u16(a,uint32(l0)+10))
if uint32(aH)<=uint32(c){goto u
}
v:aJ=int32(*_u16(a,uint32(l0)+26))
aK=int32(*_u16(a,uint32(l0)+30))
if base.B2i32(uint32(aJ)<=uint32(c))&base.B2i32(uint32(c)<uint32(aK))!=0{goto c
}
if u<z{goto c
}
if uint32(c)<64512{goto w
}
U= -2147483648
x:b=z
y:g= *_i32(a,uint32(l))
if 1114112<=uint32(b){goto z
}
aM= *_i32(a,uint32(g)+40)
if aM<=b{goto A
}
A=int32(uint32(b)>>4)
aO=int32(*_u8(a,uint32(g+A)+52))
if aO==0{goto B
}
aR= *_i32(a,uint32(g)+12)
aS= *_i32(a,uint32(g))
B=2
aT= *_i32(a,uint32(aS+A<<(uint(B)%32)))
aU= *_i32(a,uint32(aR+aT<<(uint(B)%32)+b&15<<(uint(B)%32)))
d=aU
d:aV=int32(*_u16(a,uint32(l0)+30))
if uint32(aV)<=uint32(c){goto C
}
q=int32(*_u16(a,uint32(l0)+10))
if uint32(c)<uint32(q){goto D
}
aW=int32(*_u16(a,uint32(l0)+22))
if uint32(c)<uint32(aW){goto g
}
aX=int32(*_u16(a,uint32(l0)+26))
if uint32(aX)<=uint32(c){goto g
}
h= *_i32(a,uint32(l0)+32)
aY= *_i32(a,uint32(h)+4)
aZ=int32(*_u16(a,uint32(l0)+24))
e=b+int32(uint32(c)>>3)-aZ
if uint32(e)<=65535{goto E
}
if uint32(e)<=1114111{goto F
}
ba= *_i32(a,uint32(h)+12)
w=ba-1
x=q
e:bb=int32(*_u16(a,uint32(aY+w<<1)))
E=e
ae=x
F=bb
G:af=65535
ag=F&af
if uint32(ag)<=uint32(ae&af){goto H
}
bc= *_i32(a,uint32(l0)+36)
r=bc+F&65534
ah=int32(*_u16(a,uint32(r)))
G=ah&31
if E!=b{n=d
goto h
}
if ah&128==0{n=d
goto h
}
bd=int32(*_u8(a,uint32(r-2)))
if bd!=0{goto I
}
ai=d
J:n=ai
h:if G==0{j=n
goto b
}
H=int32(*_u16(a,uint32(r)+2))
if H&64512==55296{goto K
}
aj=H
I=1
L:Fn34576(m,l,b,aj,l1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg=int32(*_u16(a,uint32(l0)+14))
if uint32(ag)<uint32(bg){j=n
goto b
}
if uint32(G)<=uint32(I){j=n
goto b
}
ak=r+2
y=I
M:al=1
am=y+al
J=int32(*_u16(a,uint32(ak+y<<(uint(al)%32))))
if J&64512!=55296{goto N
}
bh=int32(*_u16(a,uint32(ak+am<<1)))
o=bh+J<<10-56613888
K=y+2
O:i= *_i32(a,uint32(l))
if 1114112<=uint32(o){goto P
}
bj= *_i32(a,uint32(i)+40)
if bj<=o{goto Q
}
L=int32(uint32(o)>>4)
bl=int32(*_u8(a,uint32(i+L)+52))
if bl==0{goto R
}
bo= *_i32(a,uint32(i)+12)
bp= *_i32(a,uint32(i))
N=2
bq= *_i32(a,uint32(bp+L<<(uint(N)%32)))
br= *_i32(a,uint32(bo+bq<<(uint(N)%32)+o&15<<(uint(N)%32)))
s=br
f:if 0<=s{goto S
}
i:if K<G{y=K
goto M
}
j=n
b:if d==j{goto j
}
bu= *_i32(a,uint32(l))
Fn35355(m,bu,b,j,l1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
j:if u!=b{b=b+1
goto y
}
c:goto t
u:aI=int32(*_u16(a,uint32(l0)+14))
if uint32(c)<uint32(aI){goto c
}
goto v
w:U= -1073741824
goto x
z:aL= *_i32(a,uint32(g+36))
d=aL
goto d
A:aN= *_i32(a,uint32(g+44))
d=aN
goto d
B:aP= *_i32(a,uint32(g))
aQ= *_i32(a,uint32(aP+A<<2))
d=aQ
goto d
H:Fn34576(m,l,b,E,l1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto j
C:j=d|U
goto b
D:j=d|1073741824
goto b
g:E=b
ae=q
F=c
goto G
E:a0= *_i32(a,uint32(h))
a1=int32(*_u16(a,uint32(a0+int32(uint32(e)>>5)&134217726)))
w=a1+e&63
x=q
goto e
F:a2= *_i32(a,uint32(h)+16)
if a2<=e{goto T
}
v= *_i32(a,uint32(h))
a4=int32(*_u8(a,uint32(h)+22))
if a4!=0{goto U
}
V=2040
V:a5=int32(*_u16(a,uint32(v+e>>14<<1+V)))
W=int32(*_i16(a,uint32(v+int32(uint32(e)>>8)&62+a5<<1)))
X=W&65535
C=int32(uint32(e)>>4)
Y=C&31
if 0<=W{goto W
}
D=1
aa=2
ab=v+X&32767<<(uint(D)%32)+C&24<<(uint(D)%32)+int32(uint32(Y)>>(uint(aa)%32))&6
a7=int32(*_u16(a,uint32(ab)))
ac=C&7<<(uint(D)%32)
a8=int32(*_u16(a,uint32(ab+ac)+2))
ad=a7<<(uint(ac+aa)%32)&196608|a8
X:a9=int32(*_u16(a,uint32(l0)+10))
w=ad+e&15
x=a9
goto e
T:a3= *_i32(a,uint32(h)+12)
w=a3-2
x=q
goto e
U:V=128
goto V
W:Z=1
a6=int32(*_u16(a,uint32(v+Y<<(uint(Z)%32)+X<<(uint(Z)%32))))
ad=a6
goto X
I:ai=d| -2147483648
goto J
K:be=int32(*_u16(a,uint32(r)+4))
aj=be+H<<10-56613888
I=2
goto L
N:o=J
K=am
goto O
P:bi= *_i32(a,uint32(i+36))
s=bi
goto f
Q:bk= *_i32(a,uint32(i+44))
s=bk
goto f
R:bm= *_i32(a,uint32(i))
bn= *_i32(a,uint32(bm+L<<2))
s=bn
goto f
S:bs= *_i32(a,uint32(l))
Fn35355(m,bs,o,s|-2147483648,l1)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto i
goto i
}
func Fn35913(m*base.Module,l0 int32)int32{c:=m.M
var d,e,a,b int32
d=int32(*(*uint8)(unsafe.Add(c,_consts[143])))
if d&1!=0{goto b
}
c:switch l0+19{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
case 4:goto h
case 5:goto i
case 6:goto j
case 7:goto k
case 8:goto l
case 9:goto m
case 10:goto n
case 11:goto o
case 12:goto p
case 13:goto q
case 14:goto r
case 15:goto s
case 16:goto t
case 17:goto u
case 18:goto v
case 19:b=8546698
goto w
case 20:goto x
case 21:goto y
case 22:goto z
case 23:goto A
case 24:goto B
case 25:goto C
case 26:goto D
case 27:goto E
case 28:goto F
case 29:goto G
case 30:goto H
case 31:goto I
case 32:goto J
case 33:goto K
case 34,41,42,43,44,45,46,47,48,49,50,56,57,58,59,60,61,62,63,64,65,74,75,76,77,78,79,80,81,82,91,92,93,94,96,97,98,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131:goto a
case 35:goto L
case 36:goto M
case 37:goto N
case 38:goto O
case 39:goto P
case 40:goto Q
case 51:goto R
case 52:goto S
case 53:goto T
case 54:goto U
case 55:goto V
case 66:goto W
case 67:goto X
case 68:goto Y
case 69:goto Z
case 70:goto aa
case 71:goto ab
case 72:goto ac
case 73:goto ad
case 83:goto ae
case 84:goto af
case 85:goto ag
case 86:goto ah
case 87:goto ai
case 88:goto aj
case 89:goto ak
case 90:goto al
case 95:goto am
case 99:goto an
case 132:goto ao
case 133:goto ap
case 134:goto aq
case 135:goto ar
case 136:goto as
case 137:goto at
case 138:goto au
case 139:goto av
case 140:goto aw
case 141:goto ax
case 142:goto ay
default:}
switch l0-16640{case 0:goto az
case 1,2,3,4,5,6,7,8,9,10,11,12,13,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31:goto a
case 14:goto aA
case 15:goto aB
case 32:goto aC
case 33:goto aD
default:}
if l0==4096{goto aE
}
a:if l0<0{goto aF
}
if uint32(l0-4096)<12288{goto aG
}
if uint32(l0-16384)<49152{goto aH
}
a=8646096
aI:b=a
w:return b
b:Fn36001(m,1,9756314,0)
c=m.M
e=m.ExcPending
if e==0{goto c
}
return 0
aE:return 9051712
d:return 9539571
e:return 9539607
f:return 9075390
g:return 8690091
h:return 8708953
i:return 9054277
j:return 9002312
k:return 9033297
l:return 8645230
m:return 8402354
n:return 8927676
o:return 8730547
p:return 8658141
q:return 9001138
r:return 8453979
s:return 8647871
t:return 8647816
u:return 8647551
v:return 8654591
aD:return 9018351
aC:return 8424310
as:return 9051759
ar:return 8932584
aq:return 9149077
ap:return 8733146
ao:return 9027826
aA:return 9539590
az:return 9539654
W:return 9539622
ay:return 9067973
aB:return 9539688
ax:return 9065267
aw:return 8799782
av:return 8799819
au:return 8799796
at:return 9057876
ak:return 8959414
U:return 8868502
F:return 9026806
an:return 8649469
am:return 8644796
al:return 8603999
aj:return 8548269
ai:return 8532889
ah:return 9251514
ag:return 8868468
af:return 8732869
ae:return 8732927
ad:return 9037394
ac:return 8772838
ab:return 8953152
aa:return 8398432
Z:return 8546769
Y:return 8571827
X:return 8735084
V:return 8779605
T:return 8431494
S:return 8779591
R:return 8521857
Q:return 8431454
P:return 8533415
O:return 8732796
N:return 8855256
M:return 8920440
L:return 8887391
K:return 8545029
J:return 9050709
I:return 8953174
H:return 9074727
G:return 8801528
E:return 9051237
D:return 9032035
C:return 8879618
B:return 8905615
A:return 9074707
z:return 9074757
y:return 8647063
x:return 8645318
aF:return 8649291
aG:return 8649409
aH:a=8649435
goto aI
}
func Fn36727(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,V,W,v,aE,aF,aG,aH,aI,aJ,X,Y,Z,d,w,aK int32
var aa,ab,aL,x,aM,aN,aO,ac,y,aP,ad,e,z,aQ,ae,af int32
var aR,A,aS,aT,aU,ag,B,aV,ah,f,C,aW,ai,D,aX,aY int32
var aZ,aj,E,a0,ak,b,a1,al,am,n,a2,an,F,a3,G,a4 int32
var H,a5,ao,c,I,a6,ap,aq,J,a7,a8,a9,ar,K,ba,as int32
var o,at,g,h,i,p,au,L,bb,N,av,O,P,bc,aw,bd int32
var ax,j,k,Q,R,l,q,r,S,ay,az,aA,be,bf,aB,bg int32
var bh,s,bi,bj,aC,t,aD,T,bk,U int32
var bl,bm,bn,bo,bp,bq int64
_,_,_,_,_,_,_,_=aI,aN,aT,aY,a4,a8,bf,bi
if l1!=0{goto k
}
l:W=4
v= *_i32(a,uint32(l0)+48)
if v==0{d=W
goto c
}
aE=int32(*_u8(a,uint32(v)))
if aE==0{d=W
goto c
}
if l1!=0{goto m
}
X=v
n:Y=Fn37997(m,X)
a=m.M
Z=Y+10
if uint32(Y+1)<=uint32(Z){d=Z
goto c
}
return 0
k:u= *_i32(a,uint32(l0)+624)
V=8
*_i32(a,uint32(l1))=int32(uint32((u^base.I32_rotr(u,int32(16)))&-16711936)>>(uint(V)%32))^base.I32_rotr(u,V)
goto l
c:w= *_i32(a,uint32(l0)+36)
if w==0{e=d
goto d
}
aK=int32(*_u8(a,uint32(w)))
if aK==0{e=d
goto d
}
if l1==0{goto o
}
ab=l1+d
aL=int32(*(*uint8)(unsafe.Add(a,_consts[144])))
*_u8(a,uint32(ab)+8)=uint8(aL)
bl= *(*int64)(unsafe.Add(a,_consts[145]))
*_i64(a,uint32(ab))=bl
x=d+9
if uint32(x)<uint32(d){goto p
}
aM= *_i32(a,uint32(l0)+36)
aN=Fn37985(m,l1+x,aM)
a=m.M
aO= *_i32(a,uint32(l0)+36)
ac=aO
y=x
q:aP=Fn37997(m,ac)
a=m.M
ad=aP+y+1
if uint32(y)<=uint32(ad){e=ad
goto d
}
return 0
m:aF=int32(*(*uint8)(unsafe.Add(a,_consts[146])))
*_u8(a,uint32(l1)+8)=uint8(aF)
aG= *(*int32)(unsafe.Add(a,_consts[147]))
*_i32(a,uint32(l1)+4)=aG
aH= *_i32(a,uint32(l0)+48)
aI=Fn37985(m,l1+9,aH)
a=m.M
aJ= *_i32(a,uint32(l0)+48)
X=aJ
goto n
d:z= *_i32(a,uint32(l0)+40)
if z==0{f=e
goto e
}
aQ=int32(*_u8(a,uint32(z)))
if aQ==0{f=e
goto e
}
if l1==0{goto r
}
af=l1+e
aR= *(*int32)(unsafe.Add(a,_consts[148]))
*_i32(a,uint32(af)+8)=aR
bm= *(*int64)(unsafe.Add(a,_consts[149]))
*_i64(a,uint32(af))=bm
A=e+12
if uint32(A)<uint32(e){goto s
}
aS= *_i32(a,uint32(l0)+40)
aT=Fn37985(m,l1+A,aS)
a=m.M
aU= *_i32(a,uint32(l0)+40)
ag=aU
B=A
t:aV=Fn37997(m,ag)
a=m.M
ah=aV+B+1
if uint32(B)<=uint32(ah){f=ah
goto e
}
return 0
o:aa=d+9
if uint32(d)<=uint32(aa){ac=w
y=aa
goto q
}
return 0
p:return 0
e:C= *_i32(a,uint32(l0)+24)
if C==0{b=f
goto f
}
aW=int32(*_u8(a,uint32(C)))
if aW==0{b=f
goto f
}
if l1==0{goto u
}
*_i64(a,uint32(l1+f))=32491047111389295
D=f+8
if uint32(D)<uint32(f){goto v
}
aX= *_i32(a,uint32(l0)+24)
aY=Fn37985(m,l1+D,aX)
a=m.M
aZ= *_i32(a,uint32(l0)+24)
aj=aZ
E=D
w:a0=Fn37997(m,aj)
a=m.M
ak=a0+E+1
if uint32(E)<=uint32(ak){b=ak
goto f
}
return 0
r:ae=e+12
if uint32(e)<=uint32(ae){ag=z
B=ae
goto t
}
return 0
s:return 0
f:a1=int32(*_u8(a,uint32(l0)+700))
if a1!=1{c=b
goto a
}
al= *_i32(a,uint32(l0)+28)
if al==0{goto x
}
n=al
y:a2=int32(*_u8(a,uint32(n)))
if a2==0{c=b
goto a
}
if l1==0{goto z
}
F=l1+b
a3=int32(*(*uint8)(unsafe.Add(a,_consts[150])))
*_u8(a,uint32(F)+16)=uint8(a3)
bn= *(*int64)(unsafe.Add(a,_consts[151]))
*_i64(a,uint32(F)+8)=bn
bo= *(*int64)(unsafe.Add(a,_consts[152]))
*_i64(a,uint32(F))=bo
G=b+17
if uint32(G)<uint32(b){goto A
}
a4=Fn37985(m,l1+G,n)
a=m.M
H=G
B:a5=Fn37997(m,n)
a=m.M
ao=a5+H+1
if uint32(H)<=uint32(ao){c=ao
goto a
}
return 0
u:ai=f+8
if uint32(f)<=uint32(ai){aj=C
E=ai
goto w
}
return 0
v:return 0
a:I= *_i32(a,uint32(l0)+20)
if I==0{o=c
goto g
}
a6=int32(*_u8(a,uint32(I)))
if a6==0{o=c
goto g
}
if l1==0{goto C
}
aq=l1+c
bp= *(*int64)(unsafe.Add(a,_consts[153]))
*_i64(a,uint32(aq)+8)=bp
bq= *(*int64)(unsafe.Add(a,_consts[154]))
*_i64(a,uint32(aq))=bq
J=c+16
if uint32(J)<uint32(c){goto D
}
a7= *_i32(a,uint32(l0)+20)
a8=Fn37985(m,l1+J,a7)
a=m.M
a9= *_i32(a,uint32(l0)+20)
ar=a9
K=J
E:ba=Fn37997(m,ar)
a=m.M
as=ba+K+1
if uint32(K)<=uint32(as){o=as
goto g
}
return 0
x:am= *_i32(a,uint32(l0)+32)
if am==0{c=b
goto a
}
n=am
goto y
z:an=b+17
if uint32(b)<=uint32(an){H=an
goto B
}
return 0
A:return 0
g:at= *(*int32)(unsafe.Add(a,_consts[155]))
if at!=0{goto F
}
T=o
G:if l1!=0{goto H
}
I:U=T+1
h:return U
C:ap=c+16
if uint32(c)<=uint32(ap){ar=I
K=ap
goto E
}
return 0
D:return 0
F:g=o
h=at
i=27956916
J:p=0
Fn37763(m)
a=m.M
au=Fn37989(m,h,61)
a=m.M
if h==au{goto K
}
L=au-h
bb=int32(*_u8(a,uint32(h+L)))
if bb!=0{j=p
goto b
}
N= *(*int32)(unsafe.Add(a,_consts[65]))
if N==0{j=p
goto b
}
av= *_i32(a,uint32(N))
if av==0{j=p
goto b
}
O=av
P=N+4
L:bc=Fn38000(m,h,O,L)
a=m.M
if bc==0{goto M
}
N:ax= *_i32(a,uint32(P))
if ax!=0{O=ax
P=P+4
goto L
}
j=p
b:k=j
O:if k==0{t=g
goto i
}
Q=k
R=8497425
P:l=int32(*_u8(a,uint32(Q)))
q=int32(*_u8(a,uint32(R)))
if l==q{ay=l
goto j
}
if uint32((l-65)&255)<26{goto Q
}
r=l
R:if uint32((q-65)&255)<26{goto S
}
S=q
T:if r==S{ay=r
goto j
}
aA=r-S
U:if aA==0{t=g
goto i
}
if l1!=0{goto V
}
W:aB=0
bg= *_i32(a,uint32(i))
bh=Fn37997(m,bg)
a=m.M
s=bh+g+1
if uint32(s)<uint32(g){U=aB
goto h
}
if l1!=0{goto X
}
Y:bj=Fn37997(m,k)
a=m.M
aC=bj+s+1
if uint32(aC)<uint32(s){U=aB
goto h
}
t=aC
i:aD= *_i32(a,uint32(i+4))
if aD!=0{g=t
h=aD
i=i+8
goto J
}
T=t
goto G
K:k=0
goto O
Z:j=aw+1
goto b
M:aw=O+L
bd=int32(*_u8(a,uint32(aw)))
if bd==61{goto Z
}
goto N
aa:aA=0
goto U
j:az=1
if ay!=0{Q=Q+az
R=R+az
goto P
}
goto aa
Q:r=l|32
goto R
S:S=q|32
goto T
V:be= *_i32(a,uint32(i))
bf=Fn37985(m,l1+g,be)
a=m.M
goto W
X:bi=Fn37985(m,l1+s,k)
a=m.M
goto Y
H:bk=0
*_u8(a,uint32(l1+T))=uint8(bk)
goto I
}
func Fn36781(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,e,f,y,g,z,A,h,B,i,j,C,c,k int32
var D,l,n,o,E,p,F,q,G,r,s,t,H,I,J,u int32
var K,b,d,L int32
v=m.G0
w=m.G4
if v-w<65536{goto f
}
x=m.G0
m.G0=x-32
e= *_i32(a,uint32(l1)+8)
f= *_i32(a,uint32(l1)+4)
if f!=0{goto g
}
h:A= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=A+1
h=Fn36780(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if h!=0{b=h
goto a
}
i= *_i32(a,uint32(l0)+28)
switch i-1{case 0:goto i
default:case 3:goto c
}
q=11
G= *_i32(a,uint32(l0)+12)
if G!=0{goto j
}
r=q
k:if i==12{goto l
}
s=r
m:d=s
d:L=m.G0
m.G0=L+32
return d
f:base.Wasm_trap_unreachable()
for{}
a:d=b
goto d
g:y= *_i32(a,uint32(l1))
g=m.T0[f].(func(*base.Module,int32)int32)(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if g!=0{b=g
goto a
}
goto h
b:return 0
c:t=Fn36780(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if t!=0{b=t
goto a
}
I= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=I-1
if e!=0{goto n
}
e:b=0
goto a
i:j=Fn36784(m,l0,l1)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if j!=0{b=j
goto a
}
o:c= *_i32(a,uint32(l0)+28)
if c!=7{goto p
}
o=Fn36780(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if o!=0{b=o
goto a
}
p=Fn36784(m,l0,l1)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if p==0{goto o
}
b=p
goto a
p:if c==4{goto c
}
k=11
D= *_i32(a,uint32(l0)+12)
if D!=0{goto q
}
l=k
r:if c==12{goto s
}
n=l
t:d=n
goto d
q:l=13
goto r
s:n=k
goto t
j:r=12
goto k
l:s=q
goto m
n:J= *_i32(a,uint32(l1))
u=m.T0[e].(func(*base.Module,int32)int32)(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if u!=0{b=u
goto a
}
goto e
goto e
}
func Fn36782(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,e,f,y,g,z,A,h,i,B,j,k,l,C int32
var D,n,E,c,o,F,p,q,r,G,s,H,t,I,J,K int32
var u,L,b,d,N int32
v=m.G0
w=m.G4
if v-w<65536{goto f
}
x=m.G0
m.G0=x-32
e= *_i32(a,uint32(l1)+16)
f= *_i32(a,uint32(l1)+12)
if f!=0{goto g
}
h:A= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=A+1
h= *_i32(a,uint32(l0)+28)
if h!=5{goto i
}
l=Fn36780(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if l!=0{b=l
goto b
}
D= *_i32(a,uint32(l0)+28)
if D==6{goto c
}
n=Fn36785(m,l0,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if n!=0{b=n
goto b
}
j:c= *_i32(a,uint32(l0)+28)
if c!=7{goto k
}
r=Fn36780(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if r!=0{b=r
goto b
}
s=Fn36785(m,l0,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if s==0{goto j
}
b=s
b:d=b
d:N=m.G0
m.G0=N+32
return d
f:base.Wasm_trap_unreachable()
for{}
g:y= *_i32(a,uint32(l1))
g=m.T0[f].(func(*base.Module,int32)int32)(m,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if g!=0{b=g
goto b
}
goto h
a:return 0
i:i=11
B= *_i32(a,uint32(l0)+12)
if B!=0{goto l
}
j=i
m:if h==12{goto n
}
k=j
o:d=k
goto d
l:j=6
goto m
n:k=i
goto o
c:t=Fn36780(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if t!=0{b=t
goto b
}
J= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=J-1
if e!=0{goto p
}
e:b=0
goto b
k:if c==6{goto c
}
o=11
F= *_i32(a,uint32(l0)+12)
if F!=0{goto q
}
p=o
r:if c==12{goto s
}
q=p
t:d=q
goto d
q:p=7
goto r
s:q=o
goto t
p:K= *_i32(a,uint32(l1))
u=m.T0[e].(func(*base.Module,int32)int32)(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if u!=0{b=u
goto b
}
goto e
goto e
}
func Fn36784(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,A,B,C,n,o,D,p,q,g,h,E,F,r,G,i int32
var e,b,s,H,t,u,I,v,w,x,J,j,K,y,L,N int32
var O,P,Q,R,S,c,T,U,V,d,W,f,z,k,X int32
l=0
A=m.G0
B=m.G4
if A-B<65536{goto h
}
C=m.G0
m.G0=C-32
n= *_i32(a,uint32(l0)+28)
if n!=1{goto i
}
g= *_i32(a,uint32(l1)+20)
h= *_i32(a,uint32(l1)+24)
if g|h==0{b=l
goto b
}
E=int32(*_u8(a,uint32(l0)+56))
if E!=1{b=l
goto b
}
F= *_i32(a,uint32(l0)+60)
r= *_i32(a,uint32(F))
G=Fn37997(m,r)
a=m.M
i=G+1
e=Fn38022(m,i)
a=m.M
if e==0{goto e
}
if i==0{goto e
}
base.MemoryCopy(m,e,r,i)
e:if e!=0{b=e
goto b
}
k=16
f:X=m.G0
m.G0=X+32
return k
h:base.Wasm_trap_unreachable()
for{}
i:o=11
D= *_i32(a,uint32(l0)+12)
if D!=0{goto j
}
p=o
k:if n==12{goto l
}
q=p
m:k=q
goto f
j:p=14
goto k
l:q=o
goto m
b:s=Fn36780(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if s!=0{f=s
goto c
}
t= *_i32(a,uint32(l0)+28)
if t!=8{goto n
}
x=Fn36780(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if x!=0{f=x
goto c
}
j= *_i32(a,uint32(l0)+28)
if g!=0{goto o
}
p:switch j-3{case 0:goto q
default:case 2:goto r
}
R=Fn36783(m,l0,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=R
g:if c!=0{d=c
goto d
}
if h==0{d=c
goto d
}
T= *_i32(a,uint32(l1))
U=m.T0[h].(func(*base.Module,int32,int32,int32)int32)(m,T,b,base.B2i32(j==11))
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d=U
d:W=int32(*_u8(a,uint32(l0)+36))
if W&4==0{z=d
goto s
}
f=d
c:Fn38023(m,b)
a=m.M
z=f
s:k=z
goto f
a:return 0
n:u=11
I= *_i32(a,uint32(l0)+12)
if I!=0{goto t
}
v=u
u:if t==12{goto v
}
w=v
w:f=w
goto c
t:v=8
goto u
v:w=u
goto w
o:K= *_i32(a,uint32(l1))
y=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,K,b,base.B2i32(j==11))
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if y!=0{d=y
goto d
}
goto p
r:P=Fn36782(m,l0,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c=P
goto g
q:N=Fn36781(m,l0,l1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto g
}
func Fn36785(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,j,k,d,e,f,l,g,n,o,p,q,r,s,t,b int32
var u,h,v,c,w int32
i=m.G0
j=m.G4
if i-j<65536{goto e
}
k=m.G0
m.G0=k-32
d= *_i32(a,uint32(l0)+28)
e= *_i32(a,uint32(l1)+32)
f= *_i32(a,uint32(l1)+28)
if f!=0{goto f
}
g:switch d-3{case 0:goto h
default:case 2:goto i
}
s=Fn36783(m,l0,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
b=s
c:if b!=0{c=b
goto b
}
if e!=0{goto j
}
d:c=0
b:w=m.G0
m.G0=w+32
return c
e:base.Wasm_trap_unreachable()
for{}
f:l= *_i32(a,uint32(l1))
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l,base.B2i32(d==11))
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if g!=0{c=g
goto b
}
goto g
a:return 0
i:q=Fn36782(m,l0,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b=q
goto c
h:o=Fn36781(m,l0,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b=o
goto c
j:u= *_i32(a,uint32(l1))
h=m.T0[e].(func(*base.Module,int32,int32)int32)(m,u,base.B2i32(d==11))
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if h!=0{c=h
goto b
}
goto d
goto d
}
func Fn36875(m*base.Module,l0 int32,l1 int32){a:=m.M
var bj,b,bk,bl,bm,bn,bo,bp,bq,br,a5,a6,a7,a8,n,o int32
var p,bs,q,r,c,bt,s,t,bu,u,v,bv,w,x,y,bw int32
var bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,a9 int32
var ba,z,A,B,bM,C,D,d,bN,E,F,bO,G,H,bP,I int32
var J,K,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3 int32
var b4,b5,k,l,L,N,O,b6,P,Q,e,b7,R,S,b8,T int32
var U,b9,V,W,X,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck int32
var cl,cm,cn,co,cp,bb,bc,Y,Z,aa,cq,ab,ac,f,cr,ad int32
var ae,cs,af,ag,ct,ah,ai,aj,cu,cv,cw,cx,cy,cz,cA,cB int32
var cC,cD,cE,cF,cG,cH,cI,cJ,bd,be,ak,al,am,cK,an,ao int32
var g,cL,ap,aq,cM,ar,as,cN,at,au,av,cO,cP,cQ,cR,cS int32
var cT,cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3,bf,bg,aw,ax,ay int32
var c4,az,aA,h,c5,aB,aC,c6,aD,aE,c7,aF,aG,aH,c8,c9 int32
var da,db,dc,dd,de,df,dg,dh,di,dj,dk,dl,dm,dn,aI,aJ int32
var aK,do,aL,aM,i,dp,aN,aO,dq,aP,aQ,dr,aR,aS,aT,ds int32
var dt,du,dv,dw,dx,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,aU int32
var aV,dI,aW,aX,j,dJ,aY,aZ,dK,a0,a1,dL,a2,a3,a4,dM int32
var dN,dO,dP,dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1,d2 int32
var d3,d4,d5,d6,bh,d7,d8,bi,d9 int32
var ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,ek,el,em,en,eo,ep int64
var eq,er,es,et,eu,ev,ew,ex,ey,ez,eA,eB,eC,eD,eE,eF int64
var eG,eH,eI,eJ,eK,eL,eM,eN,eO,eP,eQ,eR,eS,eT,eU,eV int64
var eW,eX int64
bj=m.G0
b=bj-288
m.G0=b
bk= *_i32(a,uint32(l0+28))
bl= *_i32(a,uint32(l0+24))
bm= *_i32(a,uint32(l0+20))
bn= *_i32(a,uint32(l0+16))
bo= *_i32(a,uint32(l0+4))
bp= *_i32(a,uint32(l0+8))
bq= *_i32(a,uint32(l0+12))
br= *_i32(a,uint32(l0))
a5=l1+120
ea= *_i64(a,uint32(a5))
*_i64(a,uint32(b)+280)=ea
a6=l1+112
eb= *_i64(a,uint32(a6))
*_i64(a,uint32(b)+272)=eb
a7=l1+96
ec= *_i64(a,uint32(a7))
*_i64(a,uint32(b)+240)=ec
a8=l1+104
ed= *_i64(a,uint32(a8))
*_i64(a,uint32(b)+248)=ed
ee= *_i64(a,uint32(a6))
*_i64(a,uint32(b)+224)=ee
ef= *_i64(a,uint32(a5))
*_i64(a,uint32(b)+232)=ef
n=b+256
o=b+240
p=b+224
bs= *_i32(a,uint32(p))
q= *_i32(a,uint32(o)+12)
r=22
c=1020
bt= *_i32(a,uint32(int32(uint32(q)>>(uint(r)%32))&c)+uint32(_consts[156]))
s= *_i32(a,uint32(o)+8)
t=14
bu= *_i32(a,uint32(int32(uint32(s)>>(uint(t)%32))&c)+uint32(_consts[157]))
u= *_i32(a,uint32(o)+4)
v=6
bv= *_i32(a,uint32(int32(uint32(u)>>(uint(v)%32))&c)+uint32(_consts[158]))
w= *_i32(a,uint32(o))
x=255
y=2
bw= *_i32(a,uint32(w&x<<(uint(y)%32))+uint32(_consts[159]))
*_i32(a,uint32(n))=bs^(bt^(bu^(bv^bw)))
bx= *_i32(a,uint32(p)+4)
by= *_i32(a,uint32(int32(uint32(w)>>(uint(r)%32))&c)+uint32(_consts[156]))
bz= *_i32(a,uint32(int32(uint32(q)>>(uint(t)%32))&c)+uint32(_consts[157]))
bA= *_i32(a,uint32(int32(uint32(s)>>(uint(v)%32))&c)+uint32(_consts[158]))
bB= *_i32(a,uint32(u&x<<(uint(y)%32))+uint32(_consts[159]))
*_i32(a,uint32(n)+4)=bx^(by^(bz^(bA^bB)))
bC= *_i32(a,uint32(p)+8)
bD= *_i32(a,uint32(int32(uint32(u)>>(uint(r)%32))&c)+uint32(_consts[156]))
bE= *_i32(a,uint32(int32(uint32(w)>>(uint(t)%32))&c)+uint32(_consts[157]))
bF= *_i32(a,uint32(int32(uint32(q)>>(uint(v)%32))&c)+uint32(_consts[158]))
bG= *_i32(a,uint32(s&x<<(uint(y)%32))+uint32(_consts[159]))
*_i32(a,uint32(n)+8)=bC^(bD^(bE^(bF^bG)))
bH= *_i32(a,uint32(p)+12)
bI= *_i32(a,uint32(int32(uint32(s)>>(uint(r)%32))&c)+uint32(_consts[156]))
bJ= *_i32(a,uint32(int32(uint32(u)>>(uint(t)%32))&c)+uint32(_consts[157]))
bK= *_i32(a,uint32(int32(uint32(w)>>(uint(v)%32))&c)+uint32(_consts[158]))
bL= *_i32(a,uint32(q&x<<(uint(y)%32))+uint32(_consts[159]))
*_i32(a,uint32(n)+12)=bH^(bI^(bJ^(bK^bL)))
eg= *_i64(a,uint32(b)+264)
*_i64(a,uint32(a5))=eg
eh= *_i64(a,uint32(b)+256)
*_i64(a,uint32(a6))=eh
a9=l1+80
ei= *_i64(a,uint32(a9))
*_i64(a,uint32(b)+208)=ei
ba=l1+88
ej= *_i64(a,uint32(ba))
*_i64(a,uint32(b)+216)=ej
ek= *_i64(a,uint32(a7))
*_i64(a,uint32(b)+192)=ek
el= *_i64(a,uint32(a8))
*_i64(a,uint32(b)+200)=el
z=b+256
A=b+208
B=b+192
bM= *_i32(a,uint32(B))
C= *_i32(a,uint32(A)+12)
D=22
d=1020
bN= *_i32(a,uint32(int32(uint32(C)>>(uint(D)%32))&d)+uint32(_consts[156]))
E= *_i32(a,uint32(A)+8)
F=14
bO= *_i32(a,uint32(int32(uint32(E)>>(uint(F)%32))&d)+uint32(_consts[157]))
G= *_i32(a,uint32(A)+4)
H=6
bP= *_i32(a,uint32(int32(uint32(G)>>(uint(H)%32))&d)+uint32(_consts[158]))
I= *_i32(a,uint32(A))
J=255
K=2
bQ= *_i32(a,uint32(I&J<<(uint(K)%32))+uint32(_consts[159]))
*_i32(a,uint32(z))=bM^(bN^(bO^(bP^bQ)))
bR= *_i32(a,uint32(B)+4)
bS= *_i32(a,uint32(int32(uint32(I)>>(uint(D)%32))&d)+uint32(_consts[156]))
bT= *_i32(a,uint32(int32(uint32(C)>>(uint(F)%32))&d)+uint32(_consts[157]))
bU= *_i32(a,uint32(int32(uint32(E)>>(uint(H)%32))&d)+uint32(_consts[158]))
bV= *_i32(a,uint32(G&J<<(uint(K)%32))+uint32(_consts[159]))
*_i32(a,uint32(z)+4)=bR^(bS^(bT^(bU^bV)))
bW= *_i32(a,uint32(B)+8)
bX= *_i32(a,uint32(int32(uint32(G)>>(uint(D)%32))&d)+uint32(_consts[156]))
bY= *_i32(a,uint32(int32(uint32(I)>>(uint(F)%32))&d)+uint32(_consts[157]))
bZ= *_i32(a,uint32(int32(uint32(C)>>(uint(H)%32))&d)+uint32(_consts[158]))
b0= *_i32(a,uint32(E&J<<(uint(K)%32))+uint32(_consts[159]))
*_i32(a,uint32(z)+8)=bW^(bX^(bY^(bZ^b0)))
b1= *_i32(a,uint32(B)+12)
b2= *_i32(a,uint32(int32(uint32(E)>>(uint(D)%32))&d)+uint32(_consts[156]))
b3= *_i32(a,uint32(int32(uint32(G)>>(uint(F)%32))&d)+uint32(_consts[157]))
b4= *_i32(a,uint32(int32(uint32(I)>>(uint(H)%32))&d)+uint32(_consts[158]))
b5= *_i32(a,uint32(C&J<<(uint(K)%32))+uint32(_consts[159]))
*_i32(a,uint32(z)+12)=b1^(b2^(b3^(b4^b5)))
em= *_i64(a,uint32(b)+264)
*_i64(a,uint32(a8))=em
en= *_i64(a,uint32(b)+256)
*_i64(a,uint32(a7))=en
k=l1- -64
eo= *_i64(a,uint32(k))
*_i64(a,uint32(b)+176)=eo
l=l1+72
ep= *_i64(a,uint32(l))
*_i64(a,uint32(b)+184)=ep
eq= *_i64(a,uint32(a9))
*_i64(a,uint32(b)+160)=eq
er= *_i64(a,uint32(ba))
*_i64(a,uint32(b)+168)=er
L=b+256
N=b+176
O=b+160
b6= *_i32(a,uint32(O))
P= *_i32(a,uint32(N)+12)
Q=22
e=1020
b7= *_i32(a,uint32(int32(uint32(P)>>(uint(Q)%32))&e)+uint32(_consts[156]))
R= *_i32(a,uint32(N)+8)
S=14
b8= *_i32(a,uint32(int32(uint32(R)>>(uint(S)%32))&e)+uint32(_consts[157]))
T= *_i32(a,uint32(N)+4)
U=6
b9= *_i32(a,uint32(int32(uint32(T)>>(uint(U)%32))&e)+uint32(_consts[158]))
V= *_i32(a,uint32(N))
W=255
X=2
ca= *_i32(a,uint32(V&W<<(uint(X)%32))+uint32(_consts[159]))
*_i32(a,uint32(L))=b6^(b7^(b8^(b9^ca)))
cb= *_i32(a,uint32(O)+4)
cc= *_i32(a,uint32(int32(uint32(V)>>(uint(Q)%32))&e)+uint32(_consts[156]))
cd= *_i32(a,uint32(int32(uint32(P)>>(uint(S)%32))&e)+uint32(_consts[157]))
ce= *_i32(a,uint32(int32(uint32(R)>>(uint(U)%32))&e)+uint32(_consts[158]))
cf= *_i32(a,uint32(T&W<<(uint(X)%32))+uint32(_consts[159]))
*_i32(a,uint32(L)+4)=cb^(cc^(cd^(ce^cf)))
cg= *_i32(a,uint32(O)+8)
ch= *_i32(a,uint32(int32(uint32(T)>>(uint(Q)%32))&e)+uint32(_consts[156]))
ci= *_i32(a,uint32(int32(uint32(V)>>(uint(S)%32))&e)+uint32(_consts[157]))
cj= *_i32(a,uint32(int32(uint32(P)>>(uint(U)%32))&e)+uint32(_consts[158]))
ck= *_i32(a,uint32(R&W<<(uint(X)%32))+uint32(_consts[159]))
*_i32(a,uint32(L)+8)=cg^(ch^(ci^(cj^ck)))
cl= *_i32(a,uint32(O)+12)
cm= *_i32(a,uint32(int32(uint32(R)>>(uint(Q)%32))&e)+uint32(_consts[156]))
cn= *_i32(a,uint32(int32(uint32(T)>>(uint(S)%32))&e)+uint32(_consts[157]))
co= *_i32(a,uint32(int32(uint32(V)>>(uint(U)%32))&e)+uint32(_consts[158]))
cp= *_i32(a,uint32(P&W<<(uint(X)%32))+uint32(_consts[159]))
*_i32(a,uint32(L)+12)=cl^(cm^(cn^(co^cp)))
es= *_i64(a,uint32(b)+264)
*_i64(a,uint32(ba))=es
et= *_i64(a,uint32(b)+256)
*_i64(a,uint32(a9))=et
bb=l1+48
eu= *_i64(a,uint32(bb))
*_i64(a,uint32(b)+144)=eu
bc=l1+56
ev= *_i64(a,uint32(bc))
*_i64(a,uint32(b)+152)=ev
ew= *_i64(a,uint32(k))
*_i64(a,uint32(b)+128)=ew
ex= *_i64(a,uint32(l))
*_i64(a,uint32(b)+136)=ex
Y=b+256
Z=b+144
aa=b+128
cq= *_i32(a,uint32(aa))
ab= *_i32(a,uint32(Z)+12)
ac=22
f=1020
cr= *_i32(a,uint32(int32(uint32(ab)>>(uint(ac)%32))&f)+uint32(_consts[156]))
ad= *_i32(a,uint32(Z)+8)
ae=14
cs= *_i32(a,uint32(int32(uint32(ad)>>(uint(ae)%32))&f)+uint32(_consts[157]))
af= *_i32(a,uint32(Z)+4)
ag=6
ct= *_i32(a,uint32(int32(uint32(af)>>(uint(ag)%32))&f)+uint32(_consts[158]))
ah= *_i32(a,uint32(Z))
ai=255
aj=2
cu= *_i32(a,uint32(ah&ai<<(uint(aj)%32))+uint32(_consts[159]))
*_i32(a,uint32(Y))=cq^(cr^(cs^(ct^cu)))
cv= *_i32(a,uint32(aa)+4)
cw= *_i32(a,uint32(int32(uint32(ah)>>(uint(ac)%32))&f)+uint32(_consts[156]))
cx= *_i32(a,uint32(int32(uint32(ab)>>(uint(ae)%32))&f)+uint32(_consts[157]))
cy= *_i32(a,uint32(int32(uint32(ad)>>(uint(ag)%32))&f)+uint32(_consts[158]))
cz= *_i32(a,uint32(af&ai<<(uint(aj)%32))+uint32(_consts[159]))
*_i32(a,uint32(Y)+4)=cv^(cw^(cx^(cy^cz)))
cA= *_i32(a,uint32(aa)+8)
cB= *_i32(a,uint32(int32(uint32(af)>>(uint(ac)%32))&f)+uint32(_consts[156]))
cC= *_i32(a,uint32(int32(uint32(ah)>>(uint(ae)%32))&f)+uint32(_consts[157]))
cD= *_i32(a,uint32(int32(uint32(ab)>>(uint(ag)%32))&f)+uint32(_consts[158]))
cE= *_i32(a,uint32(ad&ai<<(uint(aj)%32))+uint32(_consts[159]))
*_i32(a,uint32(Y)+8)=cA^(cB^(cC^(cD^cE)))
cF= *_i32(a,uint32(aa)+12)
cG= *_i32(a,uint32(int32(uint32(ad)>>(uint(ac)%32))&f)+uint32(_consts[156]))
cH= *_i32(a,uint32(int32(uint32(af)>>(uint(ae)%32))&f)+uint32(_consts[157]))
cI= *_i32(a,uint32(int32(uint32(ah)>>(uint(ag)%32))&f)+uint32(_consts[158]))
cJ= *_i32(a,uint32(ab&ai<<(uint(aj)%32))+uint32(_consts[159]))
*_i32(a,uint32(Y)+12)=cF^(cG^(cH^(cI^cJ)))
ey= *_i64(a,uint32(b)+264)
*_i64(a,uint32(l))=ey
ez= *_i64(a,uint32(b)+256)
*_i64(a,uint32(k))=ez
bd=l1+32
eA= *_i64(a,uint32(bd))
*_i64(a,uint32(b)+112)=eA
be=l1+40
eB= *_i64(a,uint32(be))
*_i64(a,uint32(b)+120)=eB
eC= *_i64(a,uint32(bb))
*_i64(a,uint32(b)+96)=eC
eD= *_i64(a,uint32(bc))
*_i64(a,uint32(b)+104)=eD
ak=b+256
al=b+112
am=b+96
cK= *_i32(a,uint32(am))
an= *_i32(a,uint32(al)+12)
ao=22
g=1020
cL= *_i32(a,uint32(int32(uint32(an)>>(uint(ao)%32))&g)+uint32(_consts[156]))
ap= *_i32(a,uint32(al)+8)
aq=14
cM= *_i32(a,uint32(int32(uint32(ap)>>(uint(aq)%32))&g)+uint32(_consts[157]))
ar= *_i32(a,uint32(al)+4)
as=6
cN= *_i32(a,uint32(int32(uint32(ar)>>(uint(as)%32))&g)+uint32(_consts[158]))
at= *_i32(a,uint32(al))
au=255
av=2
cO= *_i32(a,uint32(at&au<<(uint(av)%32))+uint32(_consts[159]))
*_i32(a,uint32(ak))=cK^(cL^(cM^(cN^cO)))
cP= *_i32(a,uint32(am)+4)
cQ= *_i32(a,uint32(int32(uint32(at)>>(uint(ao)%32))&g)+uint32(_consts[156]))
cR= *_i32(a,uint32(int32(uint32(an)>>(uint(aq)%32))&g)+uint32(_consts[157]))
cS= *_i32(a,uint32(int32(uint32(ap)>>(uint(as)%32))&g)+uint32(_consts[158]))
cT= *_i32(a,uint32(ar&au<<(uint(av)%32))+uint32(_consts[159]))
*_i32(a,uint32(ak)+4)=cP^(cQ^(cR^(cS^cT)))
cU= *_i32(a,uint32(am)+8)
cV= *_i32(a,uint32(int32(uint32(ar)>>(uint(ao)%32))&g)+uint32(_consts[156]))
cW= *_i32(a,uint32(int32(uint32(at)>>(uint(aq)%32))&g)+uint32(_consts[157]))
cX= *_i32(a,uint32(int32(uint32(an)>>(uint(as)%32))&g)+uint32(_consts[158]))
cY= *_i32(a,uint32(ap&au<<(uint(av)%32))+uint32(_consts[159]))
*_i32(a,uint32(ak)+8)=cU^(cV^(cW^(cX^cY)))
cZ= *_i32(a,uint32(am)+12)
c0= *_i32(a,uint32(int32(uint32(ap)>>(uint(ao)%32))&g)+uint32(_consts[156]))
c1= *_i32(a,uint32(int32(uint32(ar)>>(uint(aq)%32))&g)+uint32(_consts[157]))
c2= *_i32(a,uint32(int32(uint32(at)>>(uint(as)%32))&g)+uint32(_consts[158]))
c3= *_i32(a,uint32(an&au<<(uint(av)%32))+uint32(_consts[159]))
*_i32(a,uint32(ak)+12)=cZ^(c0^(c1^(c2^c3)))
eE= *_i64(a,uint32(b)+264)
*_i64(a,uint32(bc))=eE
eF= *_i64(a,uint32(b)+256)
*_i64(a,uint32(bb))=eF
bf=l1+16
eG= *_i64(a,uint32(bf))
*_i64(a,uint32(b)+80)=eG
bg=l1+24
eH= *_i64(a,uint32(bg))
*_i64(a,uint32(b)+88)=eH
eI= *_i64(a,uint32(bd))
*_i64(a,uint32(b)+64)=eI
eJ= *_i64(a,uint32(be))
*_i64(a,uint32(b)+72)=eJ
aw=b+256
ax=b+80
ay=b- -64
c4= *_i32(a,uint32(ay))
az= *_i32(a,uint32(ax)+12)
aA=22
h=1020
c5= *_i32(a,uint32(int32(uint32(az)>>(uint(aA)%32))&h)+uint32(_consts[156]))
aB= *_i32(a,uint32(ax)+8)
aC=14
c6= *_i32(a,uint32(int32(uint32(aB)>>(uint(aC)%32))&h)+uint32(_consts[157]))
aD= *_i32(a,uint32(ax)+4)
aE=6
c7= *_i32(a,uint32(int32(uint32(aD)>>(uint(aE)%32))&h)+uint32(_consts[158]))
aF= *_i32(a,uint32(ax))
aG=255
aH=2
c8= *_i32(a,uint32(aF&aG<<(uint(aH)%32))+uint32(_consts[159]))
*_i32(a,uint32(aw))=c4^(c5^(c6^(c7^c8)))
c9= *_i32(a,uint32(ay)+4)
da= *_i32(a,uint32(int32(uint32(aF)>>(uint(aA)%32))&h)+uint32(_consts[156]))
db= *_i32(a,uint32(int32(uint32(az)>>(uint(aC)%32))&h)+uint32(_consts[157]))
dc= *_i32(a,uint32(int32(uint32(aB)>>(uint(aE)%32))&h)+uint32(_consts[158]))
dd= *_i32(a,uint32(aD&aG<<(uint(aH)%32))+uint32(_consts[159]))
*_i32(a,uint32(aw)+4)=c9^(da^(db^(dc^dd)))
de= *_i32(a,uint32(ay)+8)
df= *_i32(a,uint32(int32(uint32(aD)>>(uint(aA)%32))&h)+uint32(_consts[156]))
dg= *_i32(a,uint32(int32(uint32(aF)>>(uint(aC)%32))&h)+uint32(_consts[157]))
dh= *_i32(a,uint32(int32(uint32(az)>>(uint(aE)%32))&h)+uint32(_consts[158]))
di= *_i32(a,uint32(aB&aG<<(uint(aH)%32))+uint32(_consts[159]))
*_i32(a,uint32(aw)+8)=de^(df^(dg^(dh^di)))
dj= *_i32(a,uint32(ay)+12)
dk= *_i32(a,uint32(int32(uint32(aB)>>(uint(aA)%32))&h)+uint32(_consts[156]))
dl= *_i32(a,uint32(int32(uint32(aD)>>(uint(aC)%32))&h)+uint32(_consts[157]))
dm= *_i32(a,uint32(int32(uint32(aF)>>(uint(aE)%32))&h)+uint32(_consts[158]))
dn= *_i32(a,uint32(az&aG<<(uint(aH)%32))+uint32(_consts[159]))
*_i32(a,uint32(aw)+12)=dj^(dk^(dl^(dm^dn)))
eK= *_i64(a,uint32(b)+264)
*_i64(a,uint32(be))=eK
eL= *_i64(a,uint32(b)+256)
*_i64(a,uint32(bd))=eL
eM= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+48)=eM
eN= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+56)=eN
eO= *_i64(a,uint32(bf))
*_i64(a,uint32(b)+32)=eO
eP= *_i64(a,uint32(bg))
*_i64(a,uint32(b)+40)=eP
aI=b+256
aJ=b+48
aK=b+32
do= *_i32(a,uint32(aK))
aL= *_i32(a,uint32(aJ)+12)
aM=22
i=1020
dp= *_i32(a,uint32(int32(uint32(aL)>>(uint(aM)%32))&i)+uint32(_consts[156]))
aN= *_i32(a,uint32(aJ)+8)
aO=14
dq= *_i32(a,uint32(int32(uint32(aN)>>(uint(aO)%32))&i)+uint32(_consts[157]))
aP= *_i32(a,uint32(aJ)+4)
aQ=6
dr= *_i32(a,uint32(int32(uint32(aP)>>(uint(aQ)%32))&i)+uint32(_consts[158]))
aR= *_i32(a,uint32(aJ))
aS=255
aT=2
ds= *_i32(a,uint32(aR&aS<<(uint(aT)%32))+uint32(_consts[159]))
*_i32(a,uint32(aI))=do^(dp^(dq^(dr^ds)))
dt= *_i32(a,uint32(aK)+4)
du= *_i32(a,uint32(int32(uint32(aR)>>(uint(aM)%32))&i)+uint32(_consts[156]))
dv= *_i32(a,uint32(int32(uint32(aL)>>(uint(aO)%32))&i)+uint32(_consts[157]))
dw= *_i32(a,uint32(int32(uint32(aN)>>(uint(aQ)%32))&i)+uint32(_consts[158]))
dx= *_i32(a,uint32(aP&aS<<(uint(aT)%32))+uint32(_consts[159]))
*_i32(a,uint32(aI)+4)=dt^(du^(dv^(dw^dx)))
dy= *_i32(a,uint32(aK)+8)
dz= *_i32(a,uint32(int32(uint32(aP)>>(uint(aM)%32))&i)+uint32(_consts[156]))
dA= *_i32(a,uint32(int32(uint32(aR)>>(uint(aO)%32))&i)+uint32(_consts[157]))
dB= *_i32(a,uint32(int32(uint32(aL)>>(uint(aQ)%32))&i)+uint32(_consts[158]))
dC= *_i32(a,uint32(aN&aS<<(uint(aT)%32))+uint32(_consts[159]))
*_i32(a,uint32(aI)+8)=dy^(dz^(dA^(dB^dC)))
dD= *_i32(a,uint32(aK)+12)
dE= *_i32(a,uint32(int32(uint32(aN)>>(uint(aM)%32))&i)+uint32(_consts[156]))
dF= *_i32(a,uint32(int32(uint32(aP)>>(uint(aO)%32))&i)+uint32(_consts[157]))
dG= *_i32(a,uint32(int32(uint32(aR)>>(uint(aQ)%32))&i)+uint32(_consts[158]))
dH= *_i32(a,uint32(aL&aS<<(uint(aT)%32))+uint32(_consts[159]))
*_i32(a,uint32(aI)+12)=dD^(dE^(dF^(dG^dH)))
eQ= *_i64(a,uint32(b)+264)
*_i64(a,uint32(bg))=eQ
eR= *_i64(a,uint32(b)+256)
*_i64(a,uint32(bf))=eR
eS= *_i64(a,uint32(b)+272)
*_i64(a,uint32(b)+16)=eS
eT= *_i64(a,uint32(b)+280)
*_i64(a,uint32(b)+24)=eT
eU= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=eU
eV= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=eV
aU=b+256
aV=b+16
dI= *_i32(a,uint32(b))
aW= *_i32(a,uint32(aV)+12)
aX=22
j=1020
dJ= *_i32(a,uint32(int32(uint32(aW)>>(uint(aX)%32))&j)+uint32(_consts[156]))
aY= *_i32(a,uint32(aV)+8)
aZ=14
dK= *_i32(a,uint32(int32(uint32(aY)>>(uint(aZ)%32))&j)+uint32(_consts[157]))
a0= *_i32(a,uint32(aV)+4)
a1=6
dL= *_i32(a,uint32(int32(uint32(a0)>>(uint(a1)%32))&j)+uint32(_consts[158]))
a2= *_i32(a,uint32(aV))
a3=255
a4=2
dM= *_i32(a,uint32(a2&a3<<(uint(a4)%32))+uint32(_consts[159]))
*_i32(a,uint32(aU))=dI^(dJ^(dK^(dL^dM)))
dN= *_i32(a,uint32(b)+4)
dO= *_i32(a,uint32(int32(uint32(a2)>>(uint(aX)%32))&j)+uint32(_consts[156]))
dP= *_i32(a,uint32(int32(uint32(aW)>>(uint(aZ)%32))&j)+uint32(_consts[157]))
dQ= *_i32(a,uint32(int32(uint32(aY)>>(uint(a1)%32))&j)+uint32(_consts[158]))
dR= *_i32(a,uint32(a0&a3<<(uint(a4)%32))+uint32(_consts[159]))
*_i32(a,uint32(aU)+4)=dN^(dO^(dP^(dQ^dR)))
dS= *_i32(a,uint32(b)+8)
dT= *_i32(a,uint32(int32(uint32(a0)>>(uint(aX)%32))&j)+uint32(_consts[156]))
dU= *_i32(a,uint32(int32(uint32(a2)>>(uint(aZ)%32))&j)+uint32(_consts[157]))
dV= *_i32(a,uint32(int32(uint32(aW)>>(uint(a1)%32))&j)+uint32(_consts[158]))
dW= *_i32(a,uint32(aY&a3<<(uint(a4)%32))+uint32(_consts[159]))
*_i32(a,uint32(aU)+8)=dS^(dT^(dU^(dV^dW)))
dX= *_i32(a,uint32(b)+12)
dY= *_i32(a,uint32(int32(uint32(aY)>>(uint(aX)%32))&j)+uint32(_consts[156]))
dZ= *_i32(a,uint32(int32(uint32(a0)>>(uint(aZ)%32))&j)+uint32(_consts[157]))
d0= *_i32(a,uint32(int32(uint32(a2)>>(uint(a1)%32))&j)+uint32(_consts[158]))
d1= *_i32(a,uint32(aW&a3<<(uint(a4)%32))+uint32(_consts[159]))
*_i32(a,uint32(aU)+12)=dX^(dY^(dZ^(d0^d1)))
eW= *_i64(a,uint32(b)+264)
*_i64(a,uint32(l1)+8)=eW
eX= *_i64(a,uint32(b)+256)
*_i64(a,uint32(l1))=eX
d2= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=bq^d2
d3= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=bp^d3
d4= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=bo^d4
d5= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=br^d5
d6= *_i32(a,uint32(k))
*_i32(a,uint32(k))=bn^d6
bh=l1+68
d7= *_i32(a,uint32(bh))
*_i32(a,uint32(bh))=bm^d7
d8= *_i32(a,uint32(l))
*_i32(a,uint32(l))=bl^d8
bi=l1+76
d9= *_i32(a,uint32(bi))
*_i32(a,uint32(bi))=bk^d9
m.G0=b+288
return
}
func Fn36913(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b0,b,by,b1,c,b2,bz,bA,r,bv,s,b3,bw,t,bB,bx int32
var b4,b5,bC,b6,b7,bD,b8,bE,bF,b9,ca,cb,cc,cd,ce,cf int32
var cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv int32
var cw,u,v,w,cx,x,y,d,cy,z,A,cz,B,C,cA,D int32
var E,F,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO int32
var cP,cQ,G,H,I,cR,J,K,e,cS,L,N,cT,O,P,cU int32
var Q,R,S,cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7 int32
var c8,c9,da,T,U,V,db,W,X,f,dc,Y,Z,dd,aa,ab int32
var de,ac,ad,ae,df,dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq int32
var dr,ds,dt,du,af,ag,ah,dv,ai,aj,g,dw,ak,al,dx,am int32
var an,dy,ao,ap,aq,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ int32
var dK,dL,dM,dN,dO,ar,as,at,dP,au,av,h,dQ,aw,ax,dR int32
var ay,az,dS,aA,aB,aC,dT,dU,dV,dW,dX,dY,dZ,d0,d1,d2 int32
var d3,d4,d5,d6,d7,d8,aD,aE,aF,d9,aG,aH,i,ea,aI,aJ int32
var eb,aK,aL,ec,aM,aN,aO,ed,ee,ef,eg,eh,ei,ej,ek,el int32
var em,en,eo,ep,eq,er,es,aP,aQ,aR,et,aS,aT,j,eu,aU int32
var aV,ev,aW,aX,ew,aY,aZ,a0,ex,ey,ez,eA,eB,eC,eD,eE int32
var eF,eG,eH,eI,eJ,eK,eL,eM,a1,a2,a3,eN,a4,a5,k,eO int32
var a6,a7,eP,a8,a9,eQ,ba,bb,bc,eR,eS,eT,eU,eV,eW,eX int32
var eY,eZ,e0,e1,e2,e3,e4,e5,e6,bd,be,bf,e7,bg,bh,l int32
var e8,bi,bj,e9,bk,bl,fa,bm,bn,bo,fb,fc,fd,fe,ff,fg int32
var fh,fi,fj,fk,fl,fm,fn,fo,fp,fq,bp,o,bq,fr,br,p int32
var n,fs,bs,ft,bt,fu,bu,q,fv,fw,fx,fy,fz,fA,fB,fC int32
var fD,fE,fF,fG,fH,fI,fJ,fK int32
var fL,fM,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW,fX,fY,fZ,f0 int64
var f1,f2,f3,bG,bH,f4,f5,bI,bJ,f6,f7,bK,bL,f8,f9,bM int64
var bN,ga,gb,bO,bP,gc,gd,bQ,bR,ge,gf,bS,bT,gg,gh,bU int64
var bV,gi,gj,bW,bX,gk,gl,bY,bZ int64
b0=m.G0
b=b0-528
m.G0=b
by=b+320
b1=m.G0
c=b1-176
m.G0=c
b2= *_i32(a,uint32(l2))
*_i32(a,uint32(c))=b2
bz=4
fL= *_i64(a,uint32(l2+bz))
*_i64(a,uint32(c)+4)=fL
bA= *_i32(a,uint32(l2+12))
*_i32(a,uint32(c)+12)=bA
r=c
bv=bA
s=bz
for{if s&3!=0{bD=bv
}else{b3=int32(*_u8(a,uint32(int32(uint32(s)>>2))+uint32(_consts[160])))
bw=24
t=base.I32_rotl(bv,bw)
bB=8
bx=255
b4=int32(*_u8(a,uint32(int32(uint32(t)>>(uint(bB)%32))&bx)+uint32(_consts[161])))
b5=int32(*_u8(a,uint32(t&bx)+uint32(_consts[161])))
bC=16
b6=int32(*_u8(a,uint32(int32(uint32(t)>>(uint(bC)%32))&bx)+uint32(_consts[161])))
b7=int32(*_u8(a,uint32(int32(uint32(t)>>(uint(bw)%32)))+uint32(_consts[161])))
bD=b3^(b4<<(uint(bB)%32)|b5|b6<<(uint(bC)%32)|b7<<(uint(bw)%32))
}
b8= *_i32(a,uint32(r))
bE=bD^b8
*_i32(a,uint32(r+16))=bE
bF=s+1
if bF!=44{r=r+4
bv=bE
s=bF
continue
}
break
break
}
b9= *_i32(a,uint32(c))
*_i32(a,uint32(by))=b9
fM= *_i64(a,uint32(c)+4)
*_i64(a,uint32(b+324))=fM
fN= *_i64(a,uint32(c)+12)
*_i64(a,uint32(b+332))=fN
fO= *_i64(a,uint32(c)+20)
*_i64(a,uint32(b+340))=fO
fP= *_i64(a,uint32(c)+28)
*_i64(a,uint32(b+348))=fP
fQ= *_i64(a,uint32(c)+36)
*_i64(a,uint32(b+356))=fQ
fR= *_i64(a,uint32(c)+44)
*_i64(a,uint32(b+364))=fR
fS= *_i64(a,uint32(c)+52)
*_i64(a,uint32(b+372))=fS
ca= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b+380))=ca
cb= *_i32(a,uint32(c)+64)
*_i32(a,uint32(by- -64))=cb
fT= *_i64(a,uint32(c)+68)
*_i64(a,uint32(b+388))=fT
fU= *_i64(a,uint32(c)+76)
*_i64(a,uint32(b+396))=fU
fV= *_i64(a,uint32(c)+84)
*_i64(a,uint32(b+404))=fV
fW= *_i64(a,uint32(c)+92)
*_i64(a,uint32(b+412))=fW
fX= *_i64(a,uint32(c)+100)
*_i64(a,uint32(b+420))=fX
fY= *_i64(a,uint32(c)+108)
*_i64(a,uint32(b+428))=fY
fZ= *_i64(a,uint32(c)+116)
*_i64(a,uint32(b+436))=fZ
cc= *_i32(a,uint32(c)+124)
*_i32(a,uint32(b+444))=cc
cd= *_i32(a,uint32(c)+128)
*_i32(a,uint32(b+448))=cd
ce= *_i32(a,uint32(c)+132)
*_i32(a,uint32(b+452))=ce
cf= *_i32(a,uint32(c)+136)
*_i32(a,uint32(b+456))=cf
cg= *_i32(a,uint32(c)+140)
*_i32(a,uint32(b+460))=cg
ch= *_i32(a,uint32(c)+144)
*_i32(a,uint32(b+464))=ch
ci= *_i32(a,uint32(c)+148)
*_i32(a,uint32(b+468))=ci
cj= *_i32(a,uint32(c)+152)
*_i32(a,uint32(b+472))=cj
ck= *_i32(a,uint32(c)+156)
*_i32(a,uint32(b+476))=ck
cl= *_i32(a,uint32(c)+160)
*_i32(a,uint32(b+480))=cl
cm= *_i32(a,uint32(c)+164)
*_i32(a,uint32(b+484))=cm
cn= *_i32(a,uint32(c)+168)
*_i32(a,uint32(b+488))=cn
co= *_i32(a,uint32(c)+172)
*_i32(a,uint32(b+492))=co
m.G0=c+176
cp= *_i32(a,uint32(b)+324)
cq= *_i32(a,uint32(l1+4))
*_i32(a,uint32(b)+516)=cp^cq
cr= *_i32(a,uint32(b)+320)
cs= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+512)=cr^cs
ct= *_i32(a,uint32(b)+332)
cu= *_i32(a,uint32(l1+12))
*_i32(a,uint32(b)+524)=ct^cu
cv= *_i32(a,uint32(b)+328)
cw= *_i32(a,uint32(l1+8))
*_i32(a,uint32(b)+520)=cv^cw
f0= *_i64(a,uint32(b)+512)
*_i64(a,uint32(b)+304)=f0
f1= *_i64(a,uint32(b)+520)
*_i64(a,uint32(b)+312)=f1
f2= *_i64(a,uint32(b)+336)
*_i64(a,uint32(b)+288)=f2
f3= *_i64(a,uint32(b)+344)
*_i64(a,uint32(b)+296)=f3
u=b+496
v=b+304
w=b+288
cx= *_i32(a,uint32(w))
x= *_i32(a,uint32(v)+12)
y=22
d=1020
cy= *_i32(a,uint32(int32(uint32(x)>>(uint(y)%32))&d)+uint32(_consts[156]))
z= *_i32(a,uint32(v)+8)
A=14
cz= *_i32(a,uint32(int32(uint32(z)>>(uint(A)%32))&d)+uint32(_consts[157]))
B= *_i32(a,uint32(v)+4)
C=6
cA= *_i32(a,uint32(int32(uint32(B)>>(uint(C)%32))&d)+uint32(_consts[158]))
D= *_i32(a,uint32(v))
E=255
F=2
cB= *_i32(a,uint32(D&E<<(uint(F)%32))+uint32(_consts[159]))
*_i32(a,uint32(u))=cx^(cy^(cz^(cA^cB)))
cC= *_i32(a,uint32(w)+4)
cD= *_i32(a,uint32(int32(uint32(D)>>(uint(y)%32))&d)+uint32(_consts[156]))
cE= *_i32(a,uint32(int32(uint32(x)>>(uint(A)%32))&d)+uint32(_consts[157]))
cF= *_i32(a,uint32(int32(uint32(z)>>(uint(C)%32))&d)+uint32(_consts[158]))
cG= *_i32(a,uint32(B&E<<(uint(F)%32))+uint32(_consts[159]))
*_i32(a,uint32(u)+4)=cC^(cD^(cE^(cF^cG)))
cH= *_i32(a,uint32(w)+8)
cI= *_i32(a,uint32(int32(uint32(B)>>(uint(y)%32))&d)+uint32(_consts[156]))
cJ= *_i32(a,uint32(int32(uint32(D)>>(uint(A)%32))&d)+uint32(_consts[157]))
cK= *_i32(a,uint32(int32(uint32(x)>>(uint(C)%32))&d)+uint32(_consts[158]))
cL= *_i32(a,uint32(z&E<<(uint(F)%32))+uint32(_consts[159]))
*_i32(a,uint32(u)+8)=cH^(cI^(cJ^(cK^cL)))
cM= *_i32(a,uint32(w)+12)
cN= *_i32(a,uint32(int32(uint32(z)>>(uint(y)%32))&d)+uint32(_consts[156]))
cO= *_i32(a,uint32(int32(uint32(B)>>(uint(A)%32))&d)+uint32(_consts[157]))
cP= *_i32(a,uint32(int32(uint32(D)>>(uint(C)%32))&d)+uint32(_consts[158]))
cQ= *_i32(a,uint32(x&E<<(uint(F)%32))+uint32(_consts[159]))
*_i32(a,uint32(u)+12)=cM^(cN^(cO^(cP^cQ)))
bG= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bG
bH= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bH
*_i64(a,uint32(b)+272)=bH
*_i64(a,uint32(b)+280)=bG
f4= *_i64(a,uint32(b)+352)
*_i64(a,uint32(b)+256)=f4
f5= *_i64(a,uint32(b)+360)
*_i64(a,uint32(b)+264)=f5
G=b+496
H=b+272
I=b+256
cR= *_i32(a,uint32(I))
J= *_i32(a,uint32(H)+12)
K=22
e=1020
cS= *_i32(a,uint32(int32(uint32(J)>>(uint(K)%32))&e)+uint32(_consts[156]))
L= *_i32(a,uint32(H)+8)
N=14
cT= *_i32(a,uint32(int32(uint32(L)>>(uint(N)%32))&e)+uint32(_consts[157]))
O= *_i32(a,uint32(H)+4)
P=6
cU= *_i32(a,uint32(int32(uint32(O)>>(uint(P)%32))&e)+uint32(_consts[158]))
Q= *_i32(a,uint32(H))
R=255
S=2
cV= *_i32(a,uint32(Q&R<<(uint(S)%32))+uint32(_consts[159]))
*_i32(a,uint32(G))=cR^(cS^(cT^(cU^cV)))
cW= *_i32(a,uint32(I)+4)
cX= *_i32(a,uint32(int32(uint32(Q)>>(uint(K)%32))&e)+uint32(_consts[156]))
cY= *_i32(a,uint32(int32(uint32(J)>>(uint(N)%32))&e)+uint32(_consts[157]))
cZ= *_i32(a,uint32(int32(uint32(L)>>(uint(P)%32))&e)+uint32(_consts[158]))
c0= *_i32(a,uint32(O&R<<(uint(S)%32))+uint32(_consts[159]))
*_i32(a,uint32(G)+4)=cW^(cX^(cY^(cZ^c0)))
c1= *_i32(a,uint32(I)+8)
c2= *_i32(a,uint32(int32(uint32(O)>>(uint(K)%32))&e)+uint32(_consts[156]))
c3= *_i32(a,uint32(int32(uint32(Q)>>(uint(N)%32))&e)+uint32(_consts[157]))
c4= *_i32(a,uint32(int32(uint32(J)>>(uint(P)%32))&e)+uint32(_consts[158]))
c5= *_i32(a,uint32(L&R<<(uint(S)%32))+uint32(_consts[159]))
*_i32(a,uint32(G)+8)=c1^(c2^(c3^(c4^c5)))
c6= *_i32(a,uint32(I)+12)
c7= *_i32(a,uint32(int32(uint32(L)>>(uint(K)%32))&e)+uint32(_consts[156]))
c8= *_i32(a,uint32(int32(uint32(O)>>(uint(N)%32))&e)+uint32(_consts[157]))
c9= *_i32(a,uint32(int32(uint32(Q)>>(uint(P)%32))&e)+uint32(_consts[158]))
da= *_i32(a,uint32(J&R<<(uint(S)%32))+uint32(_consts[159]))
*_i32(a,uint32(G)+12)=c6^(c7^(c8^(c9^da)))
bI= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bI
bJ= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bJ
*_i64(a,uint32(b)+240)=bJ
*_i64(a,uint32(b)+248)=bI
f6= *_i64(a,uint32(b)+368)
*_i64(a,uint32(b)+224)=f6
f7= *_i64(a,uint32(b)+376)
*_i64(a,uint32(b)+232)=f7
T=b+496
U=b+240
V=b+224
db= *_i32(a,uint32(V))
W= *_i32(a,uint32(U)+12)
X=22
f=1020
dc= *_i32(a,uint32(int32(uint32(W)>>(uint(X)%32))&f)+uint32(_consts[156]))
Y= *_i32(a,uint32(U)+8)
Z=14
dd= *_i32(a,uint32(int32(uint32(Y)>>(uint(Z)%32))&f)+uint32(_consts[157]))
aa= *_i32(a,uint32(U)+4)
ab=6
de= *_i32(a,uint32(int32(uint32(aa)>>(uint(ab)%32))&f)+uint32(_consts[158]))
ac= *_i32(a,uint32(U))
ad=255
ae=2
df= *_i32(a,uint32(ac&ad<<(uint(ae)%32))+uint32(_consts[159]))
*_i32(a,uint32(T))=db^(dc^(dd^(de^df)))
dg= *_i32(a,uint32(V)+4)
dh= *_i32(a,uint32(int32(uint32(ac)>>(uint(X)%32))&f)+uint32(_consts[156]))
di= *_i32(a,uint32(int32(uint32(W)>>(uint(Z)%32))&f)+uint32(_consts[157]))
dj= *_i32(a,uint32(int32(uint32(Y)>>(uint(ab)%32))&f)+uint32(_consts[158]))
dk= *_i32(a,uint32(aa&ad<<(uint(ae)%32))+uint32(_consts[159]))
*_i32(a,uint32(T)+4)=dg^(dh^(di^(dj^dk)))
dl= *_i32(a,uint32(V)+8)
dm= *_i32(a,uint32(int32(uint32(aa)>>(uint(X)%32))&f)+uint32(_consts[156]))
dn= *_i32(a,uint32(int32(uint32(ac)>>(uint(Z)%32))&f)+uint32(_consts[157]))
do= *_i32(a,uint32(int32(uint32(W)>>(uint(ab)%32))&f)+uint32(_consts[158]))
dp= *_i32(a,uint32(Y&ad<<(uint(ae)%32))+uint32(_consts[159]))
*_i32(a,uint32(T)+8)=dl^(dm^(dn^(do^dp)))
dq= *_i32(a,uint32(V)+12)
dr= *_i32(a,uint32(int32(uint32(Y)>>(uint(X)%32))&f)+uint32(_consts[156]))
ds= *_i32(a,uint32(int32(uint32(aa)>>(uint(Z)%32))&f)+uint32(_consts[157]))
dt= *_i32(a,uint32(int32(uint32(ac)>>(uint(ab)%32))&f)+uint32(_consts[158]))
du= *_i32(a,uint32(W&ad<<(uint(ae)%32))+uint32(_consts[159]))
*_i32(a,uint32(T)+12)=dq^(dr^(ds^(dt^du)))
bK= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bK
bL= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bL
*_i64(a,uint32(b)+208)=bL
*_i64(a,uint32(b)+216)=bK
f8= *_i64(a,uint32(b)+384)
*_i64(a,uint32(b)+192)=f8
f9= *_i64(a,uint32(b)+392)
*_i64(a,uint32(b)+200)=f9
af=b+496
ag=b+208
ah=b+192
dv= *_i32(a,uint32(ah))
ai= *_i32(a,uint32(ag)+12)
aj=22
g=1020
dw= *_i32(a,uint32(int32(uint32(ai)>>(uint(aj)%32))&g)+uint32(_consts[156]))
ak= *_i32(a,uint32(ag)+8)
al=14
dx= *_i32(a,uint32(int32(uint32(ak)>>(uint(al)%32))&g)+uint32(_consts[157]))
am= *_i32(a,uint32(ag)+4)
an=6
dy= *_i32(a,uint32(int32(uint32(am)>>(uint(an)%32))&g)+uint32(_consts[158]))
ao= *_i32(a,uint32(ag))
ap=255
aq=2
dz= *_i32(a,uint32(ao&ap<<(uint(aq)%32))+uint32(_consts[159]))
*_i32(a,uint32(af))=dv^(dw^(dx^(dy^dz)))
dA= *_i32(a,uint32(ah)+4)
dB= *_i32(a,uint32(int32(uint32(ao)>>(uint(aj)%32))&g)+uint32(_consts[156]))
dC= *_i32(a,uint32(int32(uint32(ai)>>(uint(al)%32))&g)+uint32(_consts[157]))
dD= *_i32(a,uint32(int32(uint32(ak)>>(uint(an)%32))&g)+uint32(_consts[158]))
dE= *_i32(a,uint32(am&ap<<(uint(aq)%32))+uint32(_consts[159]))
*_i32(a,uint32(af)+4)=dA^(dB^(dC^(dD^dE)))
dF= *_i32(a,uint32(ah)+8)
dG= *_i32(a,uint32(int32(uint32(am)>>(uint(aj)%32))&g)+uint32(_consts[156]))
dH= *_i32(a,uint32(int32(uint32(ao)>>(uint(al)%32))&g)+uint32(_consts[157]))
dI= *_i32(a,uint32(int32(uint32(ai)>>(uint(an)%32))&g)+uint32(_consts[158]))
dJ= *_i32(a,uint32(ak&ap<<(uint(aq)%32))+uint32(_consts[159]))
*_i32(a,uint32(af)+8)=dF^(dG^(dH^(dI^dJ)))
dK= *_i32(a,uint32(ah)+12)
dL= *_i32(a,uint32(int32(uint32(ak)>>(uint(aj)%32))&g)+uint32(_consts[156]))
dM= *_i32(a,uint32(int32(uint32(am)>>(uint(al)%32))&g)+uint32(_consts[157]))
dN= *_i32(a,uint32(int32(uint32(ao)>>(uint(an)%32))&g)+uint32(_consts[158]))
dO= *_i32(a,uint32(ai&ap<<(uint(aq)%32))+uint32(_consts[159]))
*_i32(a,uint32(af)+12)=dK^(dL^(dM^(dN^dO)))
bM= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bM
bN= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bN
*_i64(a,uint32(b)+176)=bN
*_i64(a,uint32(b)+184)=bM
ga= *_i64(a,uint32(b)+400)
*_i64(a,uint32(b)+160)=ga
gb= *_i64(a,uint32(b)+408)
*_i64(a,uint32(b)+168)=gb
ar=b+496
as=b+176
at=b+160
dP= *_i32(a,uint32(at))
au= *_i32(a,uint32(as)+12)
av=22
h=1020
dQ= *_i32(a,uint32(int32(uint32(au)>>(uint(av)%32))&h)+uint32(_consts[156]))
aw= *_i32(a,uint32(as)+8)
ax=14
dR= *_i32(a,uint32(int32(uint32(aw)>>(uint(ax)%32))&h)+uint32(_consts[157]))
ay= *_i32(a,uint32(as)+4)
az=6
dS= *_i32(a,uint32(int32(uint32(ay)>>(uint(az)%32))&h)+uint32(_consts[158]))
aA= *_i32(a,uint32(as))
aB=255
aC=2
dT= *_i32(a,uint32(aA&aB<<(uint(aC)%32))+uint32(_consts[159]))
*_i32(a,uint32(ar))=dP^(dQ^(dR^(dS^dT)))
dU= *_i32(a,uint32(at)+4)
dV= *_i32(a,uint32(int32(uint32(aA)>>(uint(av)%32))&h)+uint32(_consts[156]))
dW= *_i32(a,uint32(int32(uint32(au)>>(uint(ax)%32))&h)+uint32(_consts[157]))
dX= *_i32(a,uint32(int32(uint32(aw)>>(uint(az)%32))&h)+uint32(_consts[158]))
dY= *_i32(a,uint32(ay&aB<<(uint(aC)%32))+uint32(_consts[159]))
*_i32(a,uint32(ar)+4)=dU^(dV^(dW^(dX^dY)))
dZ= *_i32(a,uint32(at)+8)
d0= *_i32(a,uint32(int32(uint32(ay)>>(uint(av)%32))&h)+uint32(_consts[156]))
d1= *_i32(a,uint32(int32(uint32(aA)>>(uint(ax)%32))&h)+uint32(_consts[157]))
d2= *_i32(a,uint32(int32(uint32(au)>>(uint(az)%32))&h)+uint32(_consts[158]))
d3= *_i32(a,uint32(aw&aB<<(uint(aC)%32))+uint32(_consts[159]))
*_i32(a,uint32(ar)+8)=dZ^(d0^(d1^(d2^d3)))
d4= *_i32(a,uint32(at)+12)
d5= *_i32(a,uint32(int32(uint32(aw)>>(uint(av)%32))&h)+uint32(_consts[156]))
d6= *_i32(a,uint32(int32(uint32(ay)>>(uint(ax)%32))&h)+uint32(_consts[157]))
d7= *_i32(a,uint32(int32(uint32(aA)>>(uint(az)%32))&h)+uint32(_consts[158]))
d8= *_i32(a,uint32(au&aB<<(uint(aC)%32))+uint32(_consts[159]))
*_i32(a,uint32(ar)+12)=d4^(d5^(d6^(d7^d8)))
bO= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bO
bP= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bP
*_i64(a,uint32(b)+144)=bP
*_i64(a,uint32(b)+152)=bO
gc= *_i64(a,uint32(b)+416)
*_i64(a,uint32(b)+128)=gc
gd= *_i64(a,uint32(b)+424)
*_i64(a,uint32(b)+136)=gd
aD=b+496
aE=b+144
aF=b+128
d9= *_i32(a,uint32(aF))
aG= *_i32(a,uint32(aE)+12)
aH=22
i=1020
ea= *_i32(a,uint32(int32(uint32(aG)>>(uint(aH)%32))&i)+uint32(_consts[156]))
aI= *_i32(a,uint32(aE)+8)
aJ=14
eb= *_i32(a,uint32(int32(uint32(aI)>>(uint(aJ)%32))&i)+uint32(_consts[157]))
aK= *_i32(a,uint32(aE)+4)
aL=6
ec= *_i32(a,uint32(int32(uint32(aK)>>(uint(aL)%32))&i)+uint32(_consts[158]))
aM= *_i32(a,uint32(aE))
aN=255
aO=2
ed= *_i32(a,uint32(aM&aN<<(uint(aO)%32))+uint32(_consts[159]))
*_i32(a,uint32(aD))=d9^(ea^(eb^(ec^ed)))
ee= *_i32(a,uint32(aF)+4)
ef= *_i32(a,uint32(int32(uint32(aM)>>(uint(aH)%32))&i)+uint32(_consts[156]))
eg= *_i32(a,uint32(int32(uint32(aG)>>(uint(aJ)%32))&i)+uint32(_consts[157]))
eh= *_i32(a,uint32(int32(uint32(aI)>>(uint(aL)%32))&i)+uint32(_consts[158]))
ei= *_i32(a,uint32(aK&aN<<(uint(aO)%32))+uint32(_consts[159]))
*_i32(a,uint32(aD)+4)=ee^(ef^(eg^(eh^ei)))
ej= *_i32(a,uint32(aF)+8)
ek= *_i32(a,uint32(int32(uint32(aK)>>(uint(aH)%32))&i)+uint32(_consts[156]))
el= *_i32(a,uint32(int32(uint32(aM)>>(uint(aJ)%32))&i)+uint32(_consts[157]))
em= *_i32(a,uint32(int32(uint32(aG)>>(uint(aL)%32))&i)+uint32(_consts[158]))
en= *_i32(a,uint32(aI&aN<<(uint(aO)%32))+uint32(_consts[159]))
*_i32(a,uint32(aD)+8)=ej^(ek^(el^(em^en)))
eo= *_i32(a,uint32(aF)+12)
ep= *_i32(a,uint32(int32(uint32(aI)>>(uint(aH)%32))&i)+uint32(_consts[156]))
eq= *_i32(a,uint32(int32(uint32(aK)>>(uint(aJ)%32))&i)+uint32(_consts[157]))
er= *_i32(a,uint32(int32(uint32(aM)>>(uint(aL)%32))&i)+uint32(_consts[158]))
es= *_i32(a,uint32(aG&aN<<(uint(aO)%32))+uint32(_consts[159]))
*_i32(a,uint32(aD)+12)=eo^(ep^(eq^(er^es)))
bQ= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bQ
bR= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bR
*_i64(a,uint32(b)+112)=bR
*_i64(a,uint32(b)+120)=bQ
ge= *_i64(a,uint32(b)+432)
*_i64(a,uint32(b)+96)=ge
gf= *_i64(a,uint32(b)+440)
*_i64(a,uint32(b)+104)=gf
aP=b+496
aQ=b+112
aR=b+96
et= *_i32(a,uint32(aR))
aS= *_i32(a,uint32(aQ)+12)
aT=22
j=1020
eu= *_i32(a,uint32(int32(uint32(aS)>>(uint(aT)%32))&j)+uint32(_consts[156]))
aU= *_i32(a,uint32(aQ)+8)
aV=14
ev= *_i32(a,uint32(int32(uint32(aU)>>(uint(aV)%32))&j)+uint32(_consts[157]))
aW= *_i32(a,uint32(aQ)+4)
aX=6
ew= *_i32(a,uint32(int32(uint32(aW)>>(uint(aX)%32))&j)+uint32(_consts[158]))
aY= *_i32(a,uint32(aQ))
aZ=255
a0=2
ex= *_i32(a,uint32(aY&aZ<<(uint(a0)%32))+uint32(_consts[159]))
*_i32(a,uint32(aP))=et^(eu^(ev^(ew^ex)))
ey= *_i32(a,uint32(aR)+4)
ez= *_i32(a,uint32(int32(uint32(aY)>>(uint(aT)%32))&j)+uint32(_consts[156]))
eA= *_i32(a,uint32(int32(uint32(aS)>>(uint(aV)%32))&j)+uint32(_consts[157]))
eB= *_i32(a,uint32(int32(uint32(aU)>>(uint(aX)%32))&j)+uint32(_consts[158]))
eC= *_i32(a,uint32(aW&aZ<<(uint(a0)%32))+uint32(_consts[159]))
*_i32(a,uint32(aP)+4)=ey^(ez^(eA^(eB^eC)))
eD= *_i32(a,uint32(aR)+8)
eE= *_i32(a,uint32(int32(uint32(aW)>>(uint(aT)%32))&j)+uint32(_consts[156]))
eF= *_i32(a,uint32(int32(uint32(aY)>>(uint(aV)%32))&j)+uint32(_consts[157]))
eG= *_i32(a,uint32(int32(uint32(aS)>>(uint(aX)%32))&j)+uint32(_consts[158]))
eH= *_i32(a,uint32(aU&aZ<<(uint(a0)%32))+uint32(_consts[159]))
*_i32(a,uint32(aP)+8)=eD^(eE^(eF^(eG^eH)))
eI= *_i32(a,uint32(aR)+12)
eJ= *_i32(a,uint32(int32(uint32(aU)>>(uint(aT)%32))&j)+uint32(_consts[156]))
eK= *_i32(a,uint32(int32(uint32(aW)>>(uint(aV)%32))&j)+uint32(_consts[157]))
eL= *_i32(a,uint32(int32(uint32(aY)>>(uint(aX)%32))&j)+uint32(_consts[158]))
eM= *_i32(a,uint32(aS&aZ<<(uint(a0)%32))+uint32(_consts[159]))
*_i32(a,uint32(aP)+12)=eI^(eJ^(eK^(eL^eM)))
bS= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bS
bT= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bT
*_i64(a,uint32(b)+80)=bT
*_i64(a,uint32(b)+88)=bS
gg= *_i64(a,uint32(b)+448)
*_i64(a,uint32(b)+64)=gg
gh= *_i64(a,uint32(b)+456)
*_i64(a,uint32(b)+72)=gh
a1=b+496
a2=b+80
a3=b- -64
eN= *_i32(a,uint32(a3))
a4= *_i32(a,uint32(a2)+12)
a5=22
k=1020
eO= *_i32(a,uint32(int32(uint32(a4)>>(uint(a5)%32))&k)+uint32(_consts[156]))
a6= *_i32(a,uint32(a2)+8)
a7=14
eP= *_i32(a,uint32(int32(uint32(a6)>>(uint(a7)%32))&k)+uint32(_consts[157]))
a8= *_i32(a,uint32(a2)+4)
a9=6
eQ= *_i32(a,uint32(int32(uint32(a8)>>(uint(a9)%32))&k)+uint32(_consts[158]))
ba= *_i32(a,uint32(a2))
bb=255
bc=2
eR= *_i32(a,uint32(ba&bb<<(uint(bc)%32))+uint32(_consts[159]))
*_i32(a,uint32(a1))=eN^(eO^(eP^(eQ^eR)))
eS= *_i32(a,uint32(a3)+4)
eT= *_i32(a,uint32(int32(uint32(ba)>>(uint(a5)%32))&k)+uint32(_consts[156]))
eU= *_i32(a,uint32(int32(uint32(a4)>>(uint(a7)%32))&k)+uint32(_consts[157]))
eV= *_i32(a,uint32(int32(uint32(a6)>>(uint(a9)%32))&k)+uint32(_consts[158]))
eW= *_i32(a,uint32(a8&bb<<(uint(bc)%32))+uint32(_consts[159]))
*_i32(a,uint32(a1)+4)=eS^(eT^(eU^(eV^eW)))
eX= *_i32(a,uint32(a3)+8)
eY= *_i32(a,uint32(int32(uint32(a8)>>(uint(a5)%32))&k)+uint32(_consts[156]))
eZ= *_i32(a,uint32(int32(uint32(ba)>>(uint(a7)%32))&k)+uint32(_consts[157]))
e0= *_i32(a,uint32(int32(uint32(a4)>>(uint(a9)%32))&k)+uint32(_consts[158]))
e1= *_i32(a,uint32(a6&bb<<(uint(bc)%32))+uint32(_consts[159]))
*_i32(a,uint32(a1)+8)=eX^(eY^(eZ^(e0^e1)))
e2= *_i32(a,uint32(a3)+12)
e3= *_i32(a,uint32(int32(uint32(a6)>>(uint(a5)%32))&k)+uint32(_consts[156]))
e4= *_i32(a,uint32(int32(uint32(a8)>>(uint(a7)%32))&k)+uint32(_consts[157]))
e5= *_i32(a,uint32(int32(uint32(ba)>>(uint(a9)%32))&k)+uint32(_consts[158]))
e6= *_i32(a,uint32(a4&bb<<(uint(bc)%32))+uint32(_consts[159]))
*_i32(a,uint32(a1)+12)=e2^(e3^(e4^(e5^e6)))
bU= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bU
bV= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bV
*_i64(a,uint32(b)+48)=bV
*_i64(a,uint32(b)+56)=bU
gi= *_i64(a,uint32(b)+464)
*_i64(a,uint32(b)+32)=gi
gj= *_i64(a,uint32(b)+472)
*_i64(a,uint32(b)+40)=gj
bd=b+496
be=b+48
bf=b+32
e7= *_i32(a,uint32(bf))
bg= *_i32(a,uint32(be)+12)
bh=22
l=1020
e8= *_i32(a,uint32(int32(uint32(bg)>>(uint(bh)%32))&l)+uint32(_consts[156]))
bi= *_i32(a,uint32(be)+8)
bj=14
e9= *_i32(a,uint32(int32(uint32(bi)>>(uint(bj)%32))&l)+uint32(_consts[157]))
bk= *_i32(a,uint32(be)+4)
bl=6
fa= *_i32(a,uint32(int32(uint32(bk)>>(uint(bl)%32))&l)+uint32(_consts[158]))
bm= *_i32(a,uint32(be))
bn=255
bo=2
fb= *_i32(a,uint32(bm&bn<<(uint(bo)%32))+uint32(_consts[159]))
*_i32(a,uint32(bd))=e7^(e8^(e9^(fa^fb)))
fc= *_i32(a,uint32(bf)+4)
fd= *_i32(a,uint32(int32(uint32(bm)>>(uint(bh)%32))&l)+uint32(_consts[156]))
fe= *_i32(a,uint32(int32(uint32(bg)>>(uint(bj)%32))&l)+uint32(_consts[157]))
ff= *_i32(a,uint32(int32(uint32(bi)>>(uint(bl)%32))&l)+uint32(_consts[158]))
fg= *_i32(a,uint32(bk&bn<<(uint(bo)%32))+uint32(_consts[159]))
*_i32(a,uint32(bd)+4)=fc^(fd^(fe^(ff^fg)))
fh= *_i32(a,uint32(bf)+8)
fi= *_i32(a,uint32(int32(uint32(bk)>>(uint(bh)%32))&l)+uint32(_consts[156]))
fj= *_i32(a,uint32(int32(uint32(bm)>>(uint(bj)%32))&l)+uint32(_consts[157]))
fk= *_i32(a,uint32(int32(uint32(bg)>>(uint(bl)%32))&l)+uint32(_consts[158]))
fl= *_i32(a,uint32(bi&bn<<(uint(bo)%32))+uint32(_consts[159]))
*_i32(a,uint32(bd)+8)=fh^(fi^(fj^(fk^fl)))
fm= *_i32(a,uint32(bf)+12)
fn= *_i32(a,uint32(int32(uint32(bi)>>(uint(bh)%32))&l)+uint32(_consts[156]))
fo= *_i32(a,uint32(int32(uint32(bk)>>(uint(bj)%32))&l)+uint32(_consts[157]))
fp= *_i32(a,uint32(int32(uint32(bm)>>(uint(bl)%32))&l)+uint32(_consts[158]))
fq= *_i32(a,uint32(bg&bn<<(uint(bo)%32))+uint32(_consts[159]))
*_i32(a,uint32(bd)+12)=fm^(fn^(fo^(fp^fq)))
bW= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bW
bX= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bX
*_i64(a,uint32(b)+16)=bX
*_i64(a,uint32(b)+24)=bW
gk= *_i64(a,uint32(b)+480)
*_i64(a,uint32(b))=gk
gl= *_i64(a,uint32(b)+488)
*_i64(a,uint32(b)+8)=gl
bp=b+496
o=16
bq=b+o
fr= *_i32(a,uint32(b))
br= *_i32(a,uint32(bq)+4)
p=8
n=255
fs=int32(*_u8(a,uint32(int32(uint32(br)>>(uint(p)%32))&n)+uint32(_consts[161])))
bs= *_i32(a,uint32(bq))
ft=int32(*_u8(a,uint32(bs&n)+uint32(_consts[161])))
bt= *_i32(a,uint32(bq)+8)
fu=int32(*_u8(a,uint32(int32(uint32(bt)>>(uint(o)%32))&n)+uint32(_consts[161])))
bu= *_i32(a,uint32(bq)+12)
q=24
fv=int32(*_u8(a,uint32(int32(uint32(bu)>>(uint(q)%32)))+uint32(_consts[161])))
*_i32(a,uint32(bp))=fr^(fs<<(uint(p)%32)|ft|fu<<(uint(o)%32)|fv<<(uint(q)%32))
fw= *_i32(a,uint32(b)+4)
fx=int32(*_u8(a,uint32(br&n)+uint32(_consts[161])))
fy=int32(*_u8(a,uint32(int32(uint32(bt)>>(uint(p)%32))&n)+uint32(_consts[161])))
fz=int32(*_u8(a,uint32(int32(uint32(bu)>>(uint(o)%32))&n)+uint32(_consts[161])))
fA=int32(*_u8(a,uint32(int32(uint32(bs)>>(uint(q)%32)))+uint32(_consts[161])))
*_i32(a,uint32(bp)+4)=fw^(fx|fy<<(uint(p)%32)|fz<<(uint(o)%32)|fA<<(uint(q)%32))
fB= *_i32(a,uint32(b)+8)
fC=int32(*_u8(a,uint32(bt&n)+uint32(_consts[161])))
fD=int32(*_u8(a,uint32(int32(uint32(bu)>>(uint(p)%32))&n)+uint32(_consts[161])))
fE=int32(*_u8(a,uint32(int32(uint32(bs)>>(uint(o)%32))&n)+uint32(_consts[161])))
fF=int32(*_u8(a,uint32(int32(uint32(br)>>(uint(q)%32)))+uint32(_consts[161])))
*_i32(a,uint32(bp)+8)=fB^(fC|fD<<(uint(p)%32)|fE<<(uint(o)%32)|fF<<(uint(q)%32))
fG= *_i32(a,uint32(b)+12)
fH=int32(*_u8(a,uint32(bu&n)+uint32(_consts[161])))
fI=int32(*_u8(a,uint32(int32(uint32(bs)>>(uint(p)%32))&n)+uint32(_consts[161])))
fJ=int32(*_u8(a,uint32(int32(uint32(br)>>(uint(o)%32))&n)+uint32(_consts[161])))
fK=int32(*_u8(a,uint32(int32(uint32(bt)>>(uint(q)%32)))+uint32(_consts[161])))
*_i32(a,uint32(bp)+12)=fG^(fH|fI<<(uint(p)%32)|fJ<<(uint(o)%32)|fK<<(uint(q)%32))
bY= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+520)=bY
bZ= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+512)=bZ
*_i64(a,uint32(l0+8))=bY
*_i64(a,uint32(l0))=bZ
m.G0=b+528
return
}
func Fn36918(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bB,b,bC,bD,bE,bF,bG,bH,bI,bJ,q,r,s,bK,t,u int32
var c,bL,v,w,bM,x,y,bN,z,A,B,bO,bP,bQ,bR,bS int32
var bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,C,D,E,b4,F int32
var G,d,b5,H,I,b6,J,K,b7,L,N,O,b8,b9,ca,cb int32
var cc,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,P,Q,R,co int32
var S,T,e,cp,U,V,cq,W,X,cr,Y,Z,aa,cs,ct,cu int32
var cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,ab,ac,ad int32
var cI,ae,af,f,cJ,ag,ah,cK,ai,aj,cL,ak,al,am,cM,cN int32
var cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1,an,ao int32
var ap,c2,aq,ar,g,c3,as,at,c4,au,av,c5,aw,ax,ay,c6 int32
var c7,c8,c9,da,db,dc,dd,de,df,dg,dh,di,dj,dk,dl,az int32
var aA,aB,dm,aC,aD,h,dn,aE,aF,do,aG,aH,dp,aI,aJ,aK int32
var dq,dr,ds,dt,du,dv,dw,dx,dy,dz,dA,dB,dC,dD,dE,dF int32
var br,aL,aM,aN,dG,aO,aP,i,dH,aQ,aR,dI,aS,aT,dJ,aU int32
var aV,aW,dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT,dU,dV,dW,dX int32
var dY,dZ,aX,aY,aZ,d0,a0,a1,j,d1,a2,a3,d2,a4,a5,d3 int32
var a6,a7,a8,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg int32
var eh,ei,ej,a9,ba,bb,ek,bc,bd,k,el,be,bf,em,bg,bh int32
var en,bi,bj,bk,eo,ep,eq,er,es,et,eu,ev,ew,ex,ey,ez int32
var eA,eB,eC,eD,bl,n,bm,eE,bn,o,l,eF,bo,eG,bp,eH int32
var bq,p,eI,eJ,eK,eL,eM,eN,eO,eP,eQ,eR,eS,eT,eU,eV int32
var eW,eX int32
var eY,eZ,e0,e1,e2,bs,e3,e4,e5,e6,bt,e7,e8,e9,fa,bu int64
var fb,fc,fd,fe,bv,ff,fg,fh,fi,bw,fj,fk,fl,fm,bx,fn int64
var fo,fp,fq,by,fr,fs,ft,fu,bz,fv,fw,fx,fy,bA,fz,fA int64
var fB,fC,fD int64
bB=m.G0
b=bB-336
m.G0=b
bC= *_i32(a,uint32(l2))
bD= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=bC^bD
bE= *_i32(a,uint32(l2)+12)
bF= *_i32(a,uint32(l1+12))
*_i32(a,uint32(l0)+12)=bE^bF
bG= *_i32(a,uint32(l2)+8)
bH= *_i32(a,uint32(l1+8))
*_i32(a,uint32(l0)+8)=bG^bH
bI= *_i32(a,uint32(l2)+4)
bJ= *_i32(a,uint32(l1+4))
*_i32(a,uint32(l0)+4)=bI^bJ
eY= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+304)=eY
eZ= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+312)=eZ
e0= *_i64(a,uint32(l2+16))
*_i64(a,uint32(b)+288)=e0
e1= *_i64(a,uint32(l2+24))
*_i64(a,uint32(b)+296)=e1
q=b+320
r=b+304
s=b+288
bK= *_i32(a,uint32(s))
t= *_i32(a,uint32(r)+12)
u=22
c=1020
bL= *_i32(a,uint32(int32(uint32(t)>>(uint(u)%32))&c)+uint32(_consts[156]))
v= *_i32(a,uint32(r)+8)
w=14
bM= *_i32(a,uint32(int32(uint32(v)>>(uint(w)%32))&c)+uint32(_consts[157]))
x= *_i32(a,uint32(r)+4)
y=6
bN= *_i32(a,uint32(int32(uint32(x)>>(uint(y)%32))&c)+uint32(_consts[158]))
z= *_i32(a,uint32(r))
A=255
B=2
bO= *_i32(a,uint32(z&A<<(uint(B)%32))+uint32(_consts[159]))
*_i32(a,uint32(q))=bK^(bL^(bM^(bN^bO)))
bP= *_i32(a,uint32(s)+4)
bQ= *_i32(a,uint32(int32(uint32(z)>>(uint(u)%32))&c)+uint32(_consts[156]))
bR= *_i32(a,uint32(int32(uint32(t)>>(uint(w)%32))&c)+uint32(_consts[157]))
bS= *_i32(a,uint32(int32(uint32(v)>>(uint(y)%32))&c)+uint32(_consts[158]))
bT= *_i32(a,uint32(x&A<<(uint(B)%32))+uint32(_consts[159]))
*_i32(a,uint32(q)+4)=bP^(bQ^(bR^(bS^bT)))
bU= *_i32(a,uint32(s)+8)
bV= *_i32(a,uint32(int32(uint32(x)>>(uint(u)%32))&c)+uint32(_consts[156]))
bW= *_i32(a,uint32(int32(uint32(z)>>(uint(w)%32))&c)+uint32(_consts[157]))
bX= *_i32(a,uint32(int32(uint32(t)>>(uint(y)%32))&c)+uint32(_consts[158]))
bY= *_i32(a,uint32(v&A<<(uint(B)%32))+uint32(_consts[159]))
*_i32(a,uint32(q)+8)=bU^(bV^(bW^(bX^bY)))
bZ= *_i32(a,uint32(s)+12)
b0= *_i32(a,uint32(int32(uint32(v)>>(uint(u)%32))&c)+uint32(_consts[156]))
b1= *_i32(a,uint32(int32(uint32(x)>>(uint(w)%32))&c)+uint32(_consts[157]))
b2= *_i32(a,uint32(int32(uint32(z)>>(uint(y)%32))&c)+uint32(_consts[158]))
b3= *_i32(a,uint32(t&A<<(uint(B)%32))+uint32(_consts[159]))
*_i32(a,uint32(q)+12)=bZ^(b0^(b1^(b2^b3)))
e2= *_i64(a,uint32(b)+328)
*_i64(a,uint32(l0)+8)=e2
bs= *_i64(a,uint32(b)+320)
*_i64(a,uint32(l0))=bs
*_i64(a,uint32(b)+272)=bs
e3= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+280)=e3
e4= *_i64(a,uint32(l2+32))
*_i64(a,uint32(b)+256)=e4
e5= *_i64(a,uint32(l2+40))
*_i64(a,uint32(b)+264)=e5
C=b+320
D=b+272
E=b+256
b4= *_i32(a,uint32(E))
F= *_i32(a,uint32(D)+12)
G=22
d=1020
b5= *_i32(a,uint32(int32(uint32(F)>>(uint(G)%32))&d)+uint32(_consts[156]))
H= *_i32(a,uint32(D)+8)
I=14
b6= *_i32(a,uint32(int32(uint32(H)>>(uint(I)%32))&d)+uint32(_consts[157]))
J= *_i32(a,uint32(D)+4)
K=6
b7= *_i32(a,uint32(int32(uint32(J)>>(uint(K)%32))&d)+uint32(_consts[158]))
L= *_i32(a,uint32(D))
N=255
O=2
b8= *_i32(a,uint32(L&N<<(uint(O)%32))+uint32(_consts[159]))
*_i32(a,uint32(C))=b4^(b5^(b6^(b7^b8)))
b9= *_i32(a,uint32(E)+4)
ca= *_i32(a,uint32(int32(uint32(L)>>(uint(G)%32))&d)+uint32(_consts[156]))
cb= *_i32(a,uint32(int32(uint32(F)>>(uint(I)%32))&d)+uint32(_consts[157]))
cc= *_i32(a,uint32(int32(uint32(H)>>(uint(K)%32))&d)+uint32(_consts[158]))
cd= *_i32(a,uint32(J&N<<(uint(O)%32))+uint32(_consts[159]))
*_i32(a,uint32(C)+4)=b9^(ca^(cb^(cc^cd)))
ce= *_i32(a,uint32(E)+8)
cf= *_i32(a,uint32(int32(uint32(J)>>(uint(G)%32))&d)+uint32(_consts[156]))
cg= *_i32(a,uint32(int32(uint32(L)>>(uint(I)%32))&d)+uint32(_consts[157]))
ch= *_i32(a,uint32(int32(uint32(F)>>(uint(K)%32))&d)+uint32(_consts[158]))
ci= *_i32(a,uint32(H&N<<(uint(O)%32))+uint32(_consts[159]))
*_i32(a,uint32(C)+8)=ce^(cf^(cg^(ch^ci)))
cj= *_i32(a,uint32(E)+12)
ck= *_i32(a,uint32(int32(uint32(H)>>(uint(G)%32))&d)+uint32(_consts[156]))
cl= *_i32(a,uint32(int32(uint32(J)>>(uint(I)%32))&d)+uint32(_consts[157]))
cm= *_i32(a,uint32(int32(uint32(L)>>(uint(K)%32))&d)+uint32(_consts[158]))
cn= *_i32(a,uint32(F&N<<(uint(O)%32))+uint32(_consts[159]))
*_i32(a,uint32(C)+12)=cj^(ck^(cl^(cm^cn)))
e6= *_i64(a,uint32(b)+328)
*_i64(a,uint32(l0)+8)=e6
bt= *_i64(a,uint32(b)+320)
*_i64(a,uint32(l0))=bt
*_i64(a,uint32(b)+240)=bt
e7= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+248)=e7
e8= *_i64(a,uint32(l2+48))
*_i64(a,uint32(b)+224)=e8
e9= *_i64(a,uint32(l2+56))
*_i64(a,uint32(b)+232)=e9
P=b+320
Q=b+240
R=b+224
co= *_i32(a,uint32(R))
S= *_i32(a,uint32(Q)+12)
T=22
e=1020
cp= *_i32(a,uint32(int32(uint32(S)>>(uint(T)%32))&e)+uint32(_consts[156]))
U= *_i32(a,uint32(Q)+8)
V=14
cq= *_i32(a,uint32(int32(uint32(U)>>(uint(V)%32))&e)+uint32(_consts[157]))
W= *_i32(a,uint32(Q)+4)
X=6
cr= *_i32(a,uint32(int32(uint32(W)>>(uint(X)%32))&e)+uint32(_consts[158]))
Y= *_i32(a,uint32(Q))
Z=255
aa=2
cs= *_i32(a,uint32(Y&Z<<(uint(aa)%32))+uint32(_consts[159]))
*_i32(a,uint32(P))=co^(cp^(cq^(cr^cs)))
ct= *_i32(a,uint32(R)+4)
cu= *_i32(a,uint32(int32(uint32(Y)>>(uint(T)%32))&e)+uint32(_consts[156]))
cv= *_i32(a,uint32(int32(uint32(S)>>(uint(V)%32))&e)+uint32(_consts[157]))
cw= *_i32(a,uint32(int32(uint32(U)>>(uint(X)%32))&e)+uint32(_consts[158]))
cx= *_i32(a,uint32(W&Z<<(uint(aa)%32))+uint32(_consts[159]))
*_i32(a,uint32(P)+4)=ct^(cu^(cv^(cw^cx)))
cy= *_i32(a,uint32(R)+8)
cz= *_i32(a,uint32(int32(uint32(W)>>(uint(T)%32))&e)+uint32(_consts[156]))
cA= *_i32(a,uint32(int32(uint32(Y)>>(uint(V)%32))&e)+uint32(_consts[157]))
cB= *_i32(a,uint32(int32(uint32(S)>>(uint(X)%32))&e)+uint32(_consts[158]))
cC= *_i32(a,uint32(U&Z<<(uint(aa)%32))+uint32(_consts[159]))
*_i32(a,uint32(P)+8)=cy^(cz^(cA^(cB^cC)))
cD= *_i32(a,uint32(R)+12)
cE= *_i32(a,uint32(int32(uint32(U)>>(uint(T)%32))&e)+uint32(_consts[156]))
cF= *_i32(a,uint32(int32(uint32(W)>>(uint(V)%32))&e)+uint32(_consts[157]))
cG= *_i32(a,uint32(int32(uint32(Y)>>(uint(X)%32))&e)+uint32(_consts[158]))
cH= *_i32(a,uint32(S&Z<<(uint(aa)%32))+uint32(_consts[159]))
*_i32(a,uint32(P)+12)=cD^(cE^(cF^(cG^cH)))
fa= *_i64(a,uint32(b)+328)
*_i64(a,uint32(l0)+8)=fa
bu= *_i64(a,uint32(b)+320)
*_i64(a,uint32(l0))=bu
*_i64(a,uint32(b)+208)=bu
fb= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+216)=fb
fc= *_i64(a,uint32(l2- -64))
*_i64(a,uint32(b)+192)=fc
fd= *_i64(a,uint32(l2+72))
*_i64(a,uint32(b)+200)=fd
ab=b+320
ac=b+208
ad=b+192
cI= *_i32(a,uint32(ad))
ae= *_i32(a,uint32(ac)+12)
af=22
f=1020
cJ= *_i32(a,uint32(int32(uint32(ae)>>(uint(af)%32))&f)+uint32(_consts[156]))
ag= *_i32(a,uint32(ac)+8)
ah=14
cK= *_i32(a,uint32(int32(uint32(ag)>>(uint(ah)%32))&f)+uint32(_consts[157]))
ai= *_i32(a,uint32(ac)+4)
aj=6
cL= *_i32(a,uint32(int32(uint32(ai)>>(uint(aj)%32))&f)+uint32(_consts[158]))
ak= *_i32(a,uint32(ac))
al=255
am=2
cM= *_i32(a,uint32(ak&al<<(uint(am)%32))+uint32(_consts[159]))
*_i32(a,uint32(ab))=cI^(cJ^(cK^(cL^cM)))
cN= *_i32(a,uint32(ad)+4)
cO= *_i32(a,uint32(int32(uint32(ak)>>(uint(af)%32))&f)+uint32(_consts[156]))
cP= *_i32(a,uint32(int32(uint32(ae)>>(uint(ah)%32))&f)+uint32(_consts[157]))
cQ= *_i32(a,uint32(int32(uint32(ag)>>(uint(aj)%32))&f)+uint32(_consts[158]))
cR= *_i32(a,uint32(ai&al<<(uint(am)%32))+uint32(_consts[159]))
*_i32(a,uint32(ab)+4)=cN^(cO^(cP^(cQ^cR)))
cS= *_i32(a,uint32(ad)+8)
cT= *_i32(a,uint32(int32(uint32(ai)>>(uint(af)%32))&f)+uint32(_consts[156]))
cU= *_i32(a,uint32(int32(uint32(ak)>>(uint(ah)%32))&f)+uint32(_consts[157]))
cV= *_i32(a,uint32(int32(uint32(ae)>>(uint(aj)%32))&f)+uint32(_consts[158]))
cW= *_i32(a,uint32(ag&al<<(uint(am)%32))+uint32(_consts[159]))
*_i32(a,uint32(ab)+8)=cS^(cT^(cU^(cV^cW)))
cX= *_i32(a,uint32(ad)+12)
cY= *_i32(a,uint32(int32(uint32(ag)>>(uint(af)%32))&f)+uint32(_consts[156]))
cZ= *_i32(a,uint32(int32(uint32(ai)>>(uint(ah)%32))&f)+uint32(_consts[157]))
c0= *_i32(a,uint32(int32(uint32(ak)>>(uint(aj)%32))&f)+uint32(_consts[158]))
c1= *_i32(a,uint32(ae&al<<(uint(am)%32))+uint32(_consts[159]))
*_i32(a,uint32(ab)+12)=cX^(cY^(cZ^(c0^c1)))
fe= *_i64(a,uint32(b)+328)
*_i64(a,uint32(l0)+8)=fe
bv= *_i64(a,uint32(b)+320)
*_i64(a,uint32(l0))=bv
*_i64(a,uint32(b)+176)=bv
ff= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+184)=ff
fg= *_i64(a,uint32(l2+80))
*_i64(a,uint32(b)+160)=fg
fh= *_i64(a,uint32(l2+88))
*_i64(a,uint32(b)+168)=fh
an=b+320
ao=b+176
ap=b+160
c2= *_i32(a,uint32(ap))
aq= *_i32(a,uint32(ao)+12)
ar=22
g=1020
c3= *_i32(a,uint32(int32(uint32(aq)>>(uint(ar)%32))&g)+uint32(_consts[156]))
as= *_i32(a,uint32(ao)+8)
at=14
c4= *_i32(a,uint32(int32(uint32(as)>>(uint(at)%32))&g)+uint32(_consts[157]))
au= *_i32(a,uint32(ao)+4)
av=6
c5= *_i32(a,uint32(int32(uint32(au)>>(uint(av)%32))&g)+uint32(_consts[158]))
aw= *_i32(a,uint32(ao))
ax=255
ay=2
c6= *_i32(a,uint32(aw&ax<<(uint(ay)%32))+uint32(_consts[159]))
*_i32(a,uint32(an))=c2^(c3^(c4^(c5^c6)))
c7= *_i32(a,uint32(ap)+4)
c8= *_i32(a,uint32(int32(uint32(aw)>>(uint(ar)%32))&g)+uint32(_consts[156]))
c9= *_i32(a,uint32(int32(uint32(aq)>>(uint(at)%32))&g)+uint32(_consts[157]))
da= *_i32(a,uint32(int32(uint32(as)>>(uint(av)%32))&g)+uint32(_consts[158]))
db= *_i32(a,uint32(au&ax<<(uint(ay)%32))+uint32(_consts[159]))
*_i32(a,uint32(an)+4)=c7^(c8^(c9^(da^db)))
dc= *_i32(a,uint32(ap)+8)
dd= *_i32(a,uint32(int32(uint32(au)>>(uint(ar)%32))&g)+uint32(_consts[156]))
de= *_i32(a,uint32(int32(uint32(aw)>>(uint(at)%32))&g)+uint32(_consts[157]))
df= *_i32(a,uint32(int32(uint32(aq)>>(uint(av)%32))&g)+uint32(_consts[158]))
dg= *_i32(a,uint32(as&ax<<(uint(ay)%32))+uint32(_consts[159]))
*_i32(a,uint32(an)+8)=dc^(dd^(de^(df^dg)))
dh= *_i32(a,uint32(ap)+12)
di= *_i32(a,uint32(int32(uint32(as)>>(uint(ar)%32))&g)+uint32(_consts[156]))
dj= *_i32(a,uint32(int32(uint32(au)>>(uint(at)%32))&g)+uint32(_consts[157]))
dk= *_i32(a,uint32(int32(uint32(aw)>>(uint(av)%32))&g)+uint32(_consts[158]))
dl= *_i32(a,uint32(aq&ax<<(uint(ay)%32))+uint32(_consts[159]))
*_i32(a,uint32(an)+12)=dh^(di^(dj^(dk^dl)))
fi= *_i64(a,uint32(b)+328)
*_i64(a,uint32(l0)+8)=fi
bw= *_i64(a,uint32(b)+320)
*_i64(a,uint32(l0))=bw
*_i64(a,uint32(b)+144)=bw
fj= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+152)=fj
fk= *_i64(a,uint32(l2+96))
*_i64(a,uint32(b)+128)=fk
fl= *_i64(a,uint32(l2+104))
*_i64(a,uint32(b)+136)=fl
az=b+320
aA=b+144
aB=b+128
dm= *_i32(a,uint32(aB))
aC= *_i32(a,uint32(aA)+12)
aD=22
h=1020
dn= *_i32(a,uint32(int32(uint32(aC)>>(uint(aD)%32))&h)+uint32(_consts[156]))
aE= *_i32(a,uint32(aA)+8)
aF=14
do= *_i32(a,uint32(int32(uint32(aE)>>(uint(aF)%32))&h)+uint32(_consts[157]))
aG= *_i32(a,uint32(aA)+4)
aH=6
dp= *_i32(a,uint32(int32(uint32(aG)>>(uint(aH)%32))&h)+uint32(_consts[158]))
aI= *_i32(a,uint32(aA))
aJ=255
aK=2
dq= *_i32(a,uint32(aI&aJ<<(uint(aK)%32))+uint32(_consts[159]))
*_i32(a,uint32(az))=dm^(dn^(do^(dp^dq)))
dr= *_i32(a,uint32(aB)+4)
ds= *_i32(a,uint32(int32(uint32(aI)>>(uint(aD)%32))&h)+uint32(_consts[156]))
dt= *_i32(a,uint32(int32(uint32(aC)>>(uint(aF)%32))&h)+uint32(_consts[157]))
du= *_i32(a,uint32(int32(uint32(aE)>>(uint(aH)%32))&h)+uint32(_consts[158]))
dv= *_i32(a,uint32(aG&aJ<<(uint(aK)%32))+uint32(_consts[159]))
*_i32(a,uint32(az)+4)=dr^(ds^(dt^(du^dv)))
dw= *_i32(a,uint32(aB)+8)
dx= *_i32(a,uint32(int32(uint32(aG)>>(uint(aD)%32))&h)+uint32(_consts[156]))
dy= *_i32(a,uint32(int32(uint32(aI)>>(uint(aF)%32))&h)+uint32(_consts[157]))
dz= *_i32(a,uint32(int32(uint32(aC)>>(uint(aH)%32))&h)+uint32(_consts[158]))
dA= *_i32(a,uint32(aE&aJ<<(uint(aK)%32))+uint32(_consts[159]))
*_i32(a,uint32(az)+8)=dw^(dx^(dy^(dz^dA)))
dB= *_i32(a,uint32(aB)+12)
dC= *_i32(a,uint32(int32(uint32(aE)>>(uint(aD)%32))&h)+uint32(_consts[156]))
dD= *_i32(a,uint32(int32(uint32(aG)>>(uint(aF)%32))&h)+uint32(_consts[157]))
dE= *_i32(a,uint32(int32(uint32(aI)>>(uint(aH)%32))&h)+uint32(_consts[158]))
dF= *_i32(a,uint32(aC&aJ<<(uint(aK)%32))+uint32(_consts[159]))
*_i32(a,uint32(az)+12)=dB^(dC^(dD^(dE^dF)))
fm= *_i64(a,uint32(b)+328)
*_i64(a,uint32(l0)+8)=fm
bx= *_i64(a,uint32(b)+320)
*_i64(a,uint32(l0))=bx
*_i64(a,uint32(b)+112)=bx
fn= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+120)=fn
br=112
fo= *_i64(a,uint32(l2+br))
*_i64(a,uint32(b)+96)=fo
fp= *_i64(a,uint32(l2+120))
*_i64(a,uint32(b)+104)=fp
aL=b+320
aM=b+br
aN=b+96
dG= *_i32(a,uint32(aN))
aO= *_i32(a,uint32(aM)+12)
aP=22
i=1020
dH= *_i32(a,uint32(int32(uint32(aO)>>(uint(aP)%32))&i)+uint32(_consts[156]))
aQ= *_i32(a,uint32(aM)+8)
aR=14
dI= *_i32(a,uint32(int32(uint32(aQ)>>(uint(aR)%32))&i)+uint32(_consts[157]))
aS= *_i32(a,uint32(aM)+4)
aT=6
dJ= *_i32(a,uint32(int32(uint32(aS)>>(uint(aT)%32))&i)+uint32(_consts[158]))
aU= *_i32(a,uint32(aM))
aV=255
aW=2
dK= *_i32(a,uint32(aU&aV<<(uint(aW)%32))+uint32(_consts[159]))
*_i32(a,uint32(aL))=dG^(dH^(dI^(dJ^dK)))
dL= *_i32(a,uint32(aN)+4)
dM= *_i32(a,uint32(int32(uint32(aU)>>(uint(aP)%32))&i)+uint32(_consts[156]))
dN= *_i32(a,uint32(int32(uint32(aO)>>(uint(aR)%32))&i)+uint32(_consts[157]))
dO= *_i32(a,uint32(int32(uint32(aQ)>>(uint(aT)%32))&i)+uint32(_consts[158]))
dP= *_i32(a,uint32(aS&aV<<(uint(aW)%32))+uint32(_consts[159]))
*_i32(a,uint32(aL)+4)=dL^(dM^(dN^(dO^dP)))
dQ= *_i32(a,uint32(aN)+8)
dR= *_i32(a,uint32(int32(uint32(aS)>>(uint(aP)%32))&i)+uint32(_consts[156]))
dS= *_i32(a,uint32(int32(uint32(aU)>>(uint(aR)%32))&i)+uint32(_consts[157]))
dT= *_i32(a,uint32(int32(uint32(aO)>>(uint(aT)%32))&i)+uint32(_consts[158]))
dU= *_i32(a,uint32(aQ&aV<<(uint(aW)%32))+uint32(_consts[159]))
*_i32(a,uint32(aL)+8)=dQ^(dR^(dS^(dT^dU)))
dV= *_i32(a,uint32(aN)+12)
dW= *_i32(a,uint32(int32(uint32(aQ)>>(uint(aP)%32))&i)+uint32(_consts[156]))
dX= *_i32(a,uint32(int32(uint32(aS)>>(uint(aR)%32))&i)+uint32(_consts[157]))
dY= *_i32(a,uint32(int32(uint32(aU)>>(uint(aT)%32))&i)+uint32(_consts[158]))
dZ= *_i32(a,uint32(aO&aV<<(uint(aW)%32))+uint32(_consts[159]))
*_i32(a,uint32(aL)+12)=dV^(dW^(dX^(dY^dZ)))
fq= *_i64(a,uint32(b)+328)
*_i64(a,uint32(l0)+8)=fq
by= *_i64(a,uint32(b)+320)
*_i64(a,uint32(l0))=by
*_i64(a,uint32(b)+80)=by
fr= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+88)=fr
fs= *_i64(a,uint32(l2+128))
*_i64(a,uint32(b)+64)=fs
ft= *_i64(a,uint32(l2+136))
*_i64(a,uint32(b)+72)=ft
aX=b+320
aY=b+80
aZ=b- -64
d0= *_i32(a,uint32(aZ))
a0= *_i32(a,uint32(aY)+12)
a1=22
j=1020
d1= *_i32(a,uint32(int32(uint32(a0)>>(uint(a1)%32))&j)+uint32(_consts[156]))
a2= *_i32(a,uint32(aY)+8)
a3=14
d2= *_i32(a,uint32(int32(uint32(a2)>>(uint(a3)%32))&j)+uint32(_consts[157]))
a4= *_i32(a,uint32(aY)+4)
a5=6
d3= *_i32(a,uint32(int32(uint32(a4)>>(uint(a5)%32))&j)+uint32(_consts[158]))
a6= *_i32(a,uint32(aY))
a7=255
a8=2
d4= *_i32(a,uint32(a6&a7<<(uint(a8)%32))+uint32(_consts[159]))
*_i32(a,uint32(aX))=d0^(d1^(d2^(d3^d4)))
d5= *_i32(a,uint32(aZ)+4)
d6= *_i32(a,uint32(int32(uint32(a6)>>(uint(a1)%32))&j)+uint32(_consts[156]))
d7= *_i32(a,uint32(int32(uint32(a0)>>(uint(a3)%32))&j)+uint32(_consts[157]))
d8= *_i32(a,uint32(int32(uint32(a2)>>(uint(a5)%32))&j)+uint32(_consts[158]))
d9= *_i32(a,uint32(a4&a7<<(uint(a8)%32))+uint32(_consts[159]))
*_i32(a,uint32(aX)+4)=d5^(d6^(d7^(d8^d9)))
ea= *_i32(a,uint32(aZ)+8)
eb= *_i32(a,uint32(int32(uint32(a4)>>(uint(a1)%32))&j)+uint32(_consts[156]))
ec= *_i32(a,uint32(int32(uint32(a6)>>(uint(a3)%32))&j)+uint32(_consts[157]))
ed= *_i32(a,uint32(int32(uint32(a0)>>(uint(a5)%32))&j)+uint32(_consts[158]))
ee= *_i32(a,uint32(a2&a7<<(uint(a8)%32))+uint32(_consts[159]))
*_i32(a,uint32(aX)+8)=ea^(eb^(ec^(ed^ee)))
ef= *_i32(a,uint32(aZ)+12)
eg= *_i32(a,uint32(int32(uint32(a2)>>(uint(a1)%32))&j)+uint32(_consts[156]))
eh= *_i32(a,uint32(int32(uint32(a4)>>(uint(a3)%32))&j)+uint32(_consts[157]))
ei= *_i32(a,uint32(int32(uint32(a6)>>(uint(a5)%32))&j)+uint32(_consts[158]))
ej= *_i32(a,uint32(a0&a7<<(uint(a8)%32))+uint32(_consts[159]))
*_i32(a,uint32(aX)+12)=ef^(eg^(eh^(ei^ej)))
fu= *_i64(a,uint32(b)+328)
*_i64(a,uint32(l0)+8)=fu
bz= *_i64(a,uint32(b)+320)
*_i64(a,uint32(l0))=bz
*_i64(a,uint32(b)+48)=bz
fv= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+56)=fv
fw= *_i64(a,uint32(l2+144))
*_i64(a,uint32(b)+32)=fw
fx= *_i64(a,uint32(l2+152))
*_i64(a,uint32(b)+40)=fx
a9=b+320
ba=b+48
bb=b+32
ek= *_i32(a,uint32(bb))
bc= *_i32(a,uint32(ba)+12)
bd=22
k=1020
el= *_i32(a,uint32(int32(uint32(bc)>>(uint(bd)%32))&k)+uint32(_consts[156]))
be= *_i32(a,uint32(ba)+8)
bf=14
em= *_i32(a,uint32(int32(uint32(be)>>(uint(bf)%32))&k)+uint32(_consts[157]))
bg= *_i32(a,uint32(ba)+4)
bh=6
en= *_i32(a,uint32(int32(uint32(bg)>>(uint(bh)%32))&k)+uint32(_consts[158]))
bi= *_i32(a,uint32(ba))
bj=255
bk=2
eo= *_i32(a,uint32(bi&bj<<(uint(bk)%32))+uint32(_consts[159]))
*_i32(a,uint32(a9))=ek^(el^(em^(en^eo)))
ep= *_i32(a,uint32(bb)+4)
eq= *_i32(a,uint32(int32(uint32(bi)>>(uint(bd)%32))&k)+uint32(_consts[156]))
er= *_i32(a,uint32(int32(uint32(bc)>>(uint(bf)%32))&k)+uint32(_consts[157]))
es= *_i32(a,uint32(int32(uint32(be)>>(uint(bh)%32))&k)+uint32(_consts[158]))
et= *_i32(a,uint32(bg&bj<<(uint(bk)%32))+uint32(_consts[159]))
*_i32(a,uint32(a9)+4)=ep^(eq^(er^(es^et)))
eu= *_i32(a,uint32(bb)+8)
ev= *_i32(a,uint32(int32(uint32(bg)>>(uint(bd)%32))&k)+uint32(_consts[156]))
ew= *_i32(a,uint32(int32(uint32(bi)>>(uint(bf)%32))&k)+uint32(_consts[157]))
ex= *_i32(a,uint32(int32(uint32(bc)>>(uint(bh)%32))&k)+uint32(_consts[158]))
ey= *_i32(a,uint32(be&bj<<(uint(bk)%32))+uint32(_consts[159]))
*_i32(a,uint32(a9)+8)=eu^(ev^(ew^(ex^ey)))
ez= *_i32(a,uint32(bb)+12)
eA= *_i32(a,uint32(int32(uint32(be)>>(uint(bd)%32))&k)+uint32(_consts[156]))
eB= *_i32(a,uint32(int32(uint32(bg)>>(uint(bf)%32))&k)+uint32(_consts[157]))
eC= *_i32(a,uint32(int32(uint32(bi)>>(uint(bh)%32))&k)+uint32(_consts[158]))
eD= *_i32(a,uint32(bc&bj<<(uint(bk)%32))+uint32(_consts[159]))
*_i32(a,uint32(a9)+12)=ez^(eA^(eB^(eC^eD)))
fy= *_i64(a,uint32(b)+328)
*_i64(a,uint32(l0)+8)=fy
bA= *_i64(a,uint32(b)+320)
*_i64(a,uint32(l0))=bA
*_i64(a,uint32(b)+16)=bA
fz= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+24)=fz
fA= *_i64(a,uint32(l2+160))
*_i64(a,uint32(b))=fA
fB= *_i64(a,uint32(l2+168))
*_i64(a,uint32(b)+8)=fB
bl=b+320
n=16
bm=b+n
eE= *_i32(a,uint32(b))
bn= *_i32(a,uint32(bm)+4)
o=8
l=255
eF=int32(*_u8(a,uint32(int32(uint32(bn)>>(uint(o)%32))&l)+uint32(_consts[161])))
bo= *_i32(a,uint32(bm))
eG=int32(*_u8(a,uint32(bo&l)+uint32(_consts[161])))
bp= *_i32(a,uint32(bm)+8)
eH=int32(*_u8(a,uint32(int32(uint32(bp)>>(uint(n)%32))&l)+uint32(_consts[161])))
bq= *_i32(a,uint32(bm)+12)
p=24
eI=int32(*_u8(a,uint32(int32(uint32(bq)>>(uint(p)%32)))+uint32(_consts[161])))
*_i32(a,uint32(bl))=eE^(eF<<(uint(o)%32)|eG|eH<<(uint(n)%32)|eI<<(uint(p)%32))
eJ= *_i32(a,uint32(b)+4)
eK=int32(*_u8(a,uint32(bn&l)+uint32(_consts[161])))
eL=int32(*_u8(a,uint32(int32(uint32(bp)>>(uint(o)%32))&l)+uint32(_consts[161])))
eM=int32(*_u8(a,uint32(int32(uint32(bq)>>(uint(n)%32))&l)+uint32(_consts[161])))
eN=int32(*_u8(a,uint32(int32(uint32(bo)>>(uint(p)%32)))+uint32(_consts[161])))
*_i32(a,uint32(bl)+4)=eJ^(eK|eL<<(uint(o)%32)|eM<<(uint(n)%32)|eN<<(uint(p)%32))
eO= *_i32(a,uint32(b)+8)
eP=int32(*_u8(a,uint32(bp&l)+uint32(_consts[161])))
eQ=int32(*_u8(a,uint32(int32(uint32(bq)>>(uint(o)%32))&l)+uint32(_consts[161])))
eR=int32(*_u8(a,uint32(int32(uint32(bo)>>(uint(n)%32))&l)+uint32(_consts[161])))
eS=int32(*_u8(a,uint32(int32(uint32(bn)>>(uint(p)%32)))+uint32(_consts[161])))
*_i32(a,uint32(bl)+8)=eO^(eP|eQ<<(uint(o)%32)|eR<<(uint(n)%32)|eS<<(uint(p)%32))
eT= *_i32(a,uint32(b)+12)
eU=int32(*_u8(a,uint32(bq&l)+uint32(_consts[161])))
eV=int32(*_u8(a,uint32(int32(uint32(bo)>>(uint(o)%32))&l)+uint32(_consts[161])))
eW=int32(*_u8(a,uint32(int32(uint32(bn)>>(uint(n)%32))&l)+uint32(_consts[161])))
eX=int32(*_u8(a,uint32(int32(uint32(bp)>>(uint(p)%32)))+uint32(_consts[161])))
*_i32(a,uint32(bl)+12)=eT^(eU|eV<<(uint(o)%32)|eW<<(uint(n)%32)|eX<<(uint(p)%32))
fC= *_i64(a,uint32(b)+328)
*_i64(a,uint32(l0)+8)=fC
fD= *_i64(a,uint32(b)+320)
*_i64(a,uint32(l0))=fD
m.G0=b+336
return
}
func Fn37211(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,aP,aQ,aR,e,G,ab,aS,H,I,aT,r,s,ac,ad,ae int32
var aU,af,ag,aV,c,aW,ah,aX,J,ai,aY,K,L,aZ,t,u int32
var aj,ak,al,a0,am,an,a1,h,a2,v,a3,a4,ao,a5,N,ap int32
var a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,w,x,aq,ar,as int32
var bh,at,au,bi,o,bj,bk,bl,bm,bn,av,bo,bp,bq,f,O int32
var aw,br,b,bs,bt,ax,bu,bv,bw,P,bx,by,ay,bz,az,bA int32
var bB,p,y,bC,bD,aA,z,aB,aC,bE,aD,bF,bG,bH,Q,aE int32
var bI,bJ,A,bK,bL,bM,R,bN,bO,bP,bQ,bR,bS,g,B,bT int32
var bU,C,D,aF,aG,aH,bV,aI,aJ,bW,d,bX,S,bY,bZ,b0 int32
var T,b1,U,b2,V,i,W,b3,b4,aK,b5,aL,b6,aM,X,b7 int32
var b8,Y,aN,E,b9,ca,cb,cc,l,Z,cd,ce,aO,cf,cg,j int32
var n,k,ch,ci,cj,ck,cl,cm,cn,F,co,aa,cp int32
q=0
aP=m.G0
aQ=m.G4
if aP-aQ<65536{goto x
}
aR=m.G0
e=aR-16
m.G0=e
if l1!=2{goto y
}
r=0
if l0==r{c=r
goto g
}
s= *_i32(a,uint32(l0)+20)
if s<=0{c=r
goto g
}
ac=1
ad=s-ac
*_i32(a,uint32(l0)+20)=ad
ae= *_i32(a,uint32(l0)+28)
if s!=ac{goto z
}
af=r
A: *_i32(a,uint32(l0)+16)=af
ag=ae+ad<<2
aV= *_i32(a,uint32(ag))
*_i32(a,uint32(ag))=0
c=aV
g:Fn16215(m,l0,1)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if c==0{goto h
}
ah= *_i32(a,uint32(l0)+16)
if ah==0{goto h
}
aX= *_i32(a,uint32(ah))
if aX==4{goto B
}
h:J=0
if l0==J{K=J
goto i
}
ai= *_i32(a,uint32(l0)+12)
if ai==0{K=J
goto i
}
aY= *_i32(a,uint32(ai)+100)
K=aY
i:L=0
Fn37099(m,K,L,L,9756383,L)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
aa=c
j:Fn16142(m,aa)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
k:m.G0=e+16
return
x:base.Wasm_trap_unreachable()
for{}
y:G=0
if l0==G{H=G
goto l
}
ab= *_i32(a,uint32(l0)+12)
if ab==0{H=G
goto l
}
aS= *_i32(a,uint32(ab)+100)
H=aS
l:I=0
Fn37099(m,H,I,I,9729548,I)
a=m.M
aT=m.ExcPending
if aT==0{*_i32(a,uint32(l0)+8)=12
goto k
}
a:return
z:aU= *_i32(a,uint32(ae+s<<2-8))
af=aU
goto A
B:t=0
if l0==t{h=t
goto m
}
u= *_i32(a,uint32(l0)+20)
if u<=0{h=t
goto m
}
aj=1
ak=u-aj
*_i32(a,uint32(l0)+20)=ak
al= *_i32(a,uint32(l0)+28)
if u!=aj{goto C
}
am=t
D: *_i32(a,uint32(l0)+16)=am
an=al+ak<<2
a1= *_i32(a,uint32(an))
*_i32(a,uint32(an))=0
h=a1
m:a2= *_i32(a,uint32(c))
switch a2-1{case 0,8:goto E
default:}
f= *_i32(a,uint32(l0)+12)
O=0
if l0==O{b=O
goto n
}
aw= *_i32(a,uint32(l0)+12)
if aw==0{b=O
goto n
}
br= *_i32(a,uint32(aw)+100)
b=br
n:bs= *_i32(a,uint32(b)+68)
bt= *_i32(a,uint32(f)+4)
if bt==0{goto F
}
bw= *_i32(a,uint32(h)+24)
P=Fn15347(m,bw,e+12)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if P==0{goto G
}
p= *_i32(a,uint32(e)+12)
if p==0{goto H
}
y=0
if f==y{A=y
goto d
}
if p==0{A=y
goto d
}
bC=Fn15581(m,p,8792038)
a=m.M
if bC!=0{A=8994066
goto d
}
bD= *_i32(a,uint32(f)+56)
if bD==0{goto o
}
aA= *_i32(a,uint32(f)+60)
if aA<=0{goto o
}
z=0
aB=aA
aC=y
I:bE= *_i32(a,uint32(f)+56)
aD= *_i32(a,uint32(bE+z))
if aD!=0{goto J
}
Q=aB
K:aE=aC+1
if aE<Q{z=z+4
aB=Q
aC=aE
goto I
}
o:bI= *_i32(a,uint32(f)+88)
bJ=Fn15177(m,bI,p)
a=m.M
A=bJ
d:R=A
L:if R==0{goto M
}
N:bQ= *_i32(a,uint32(e)+12)
bR= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[bR].(func(*base.Module,int32))(m,bQ)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
g=P
B=R
e:Fn16145(m,l0,c)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Fn16215(m,l0,1)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
C=0
if l0==C{d=C
goto p
}
D= *_i32(a,uint32(l0)+20)
if D<=0{d=C
goto p
}
aF=1
aG=D-aF
*_i32(a,uint32(l0)+20)=aG
aH= *_i32(a,uint32(l0)+28)
if D!=aF{goto O
}
aI=C
P: *_i32(a,uint32(l0)+16)=aI
aJ=aH+aG<<2
bW= *_i32(a,uint32(aJ))
*_i32(a,uint32(aJ))=0
d=bW
p:if d!=0{goto Q
}
R:S=0
bY= *_i32(a,uint32(b)+100)
Fn37099(m,b,S,bY,9756383,S)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
j=d
n=S
k=g
b: *_i32(a,uint32(b)+68)=bs
ch=Fn16162(m,0,n)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj=Fn16165(m,ch)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
Fn16145(m,l0,cj)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if k==0{F=j
goto q
}
cm= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[cm].(func(*base.Module,int32))(m,k)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
F=j
q:if h!=0{goto S
}
r:if F==0{goto k
}
aa=F
goto j
C:a0= *_i32(a,uint32(al+u<<2-8))
am=a0
goto D
E:v=Fn16163(m,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if v==0{goto T
}
ao= *_i32(a,uint32(c)+4)
if ao==0{goto s
}
a5= *_i32(a,uint32(ao))
if a5<=0{goto s
}
N=0
ap=q
U:a6=Fn16170(m,h)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn16145(m,l0,a6)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(c)+4)
ba= *_i32(a,uint32(a9)+8)
bb= *_i32(a,uint32(ba+N))
bc=Fn16163(m,bb)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn16145(m,l0,bc)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn16215(m,l0,1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn37211(m,l0,2)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
w=0
if l0==w{o=w
goto t
}
x= *_i32(a,uint32(l0)+20)
if x<=0{o=w
goto t
}
aq=1
ar=x-aq
*_i32(a,uint32(l0)+20)=ar
as= *_i32(a,uint32(l0)+28)
if x!=aq{goto V
}
at=w
W: *_i32(a,uint32(l0)+16)=at
au=as+ar<<2
bi= *_i32(a,uint32(au))
*_i32(a,uint32(au))=0
o=bi
t:if o!=0{goto X
}
Y:Fn16142(m,o)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
av=ap+1
bo= *_i32(a,uint32(c)+4)
bp= *_i32(a,uint32(bo))
if av<bp{N=N+4
ap=av
goto U
}
s:Fn16145(m,l0,v)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
F=c
goto q
T: *_i32(a,uint32(l0)+8)=15
Fn16142(m,h)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
aa=c
goto j
V:bh= *_i32(a,uint32(as+x<<2-8))
at=bh
goto W
X:bj= *_i32(a,uint32(v)+4)
bk= *_i32(a,uint32(o)+4)
bl=Fn16162(m,bj,bk)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(v)+4)=bl
goto Y
F:ax=0
bu= *_i32(a,uint32(b)+100)
Fn37099(m,b,ax,bu,9794661,ax)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(b)+92)=2
j=c
n=0
k=q
goto b
G:by= *_i32(a,uint32(h)+24)
ay=Fn15578(m,by)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
az= *_i32(a,uint32(e)+12)
if az==0{g=ay
B=q
goto e
}
bA= *(*int32)(unsafe.Add(a,_consts[162]))
m.T0[bA].(func(*base.Module,int32))(m,az)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
g=ay
B=q
goto e
H:g=P
B=0
goto e
Z:bK= *_i32(a,uint32(f)+56)
bL= *_i32(a,uint32(bK+z))
bM= *_i32(a,uint32(bL)+8)
R=bM
goto L
J:bF= *_i32(a,uint32(aD)+12)
bG=Fn15581(m,bF,p)
a=m.M
if bG!=0{goto Z
}
bH= *_i32(a,uint32(f)+60)
Q=bH
goto K
M:bN= *_i32(a,uint32(b)+100)
bO= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e))=bO
Fn37099(m,b,0,bN,9763373,e)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto N
aa:b0= *_i32(a,uint32(d)+24)
T= *_i32(a,uint32(f)+4)
b1= *_i32(a,uint32(T)+4)
if b1==18{goto ab
}
V=T
ac:i= *_i32(a,uint32(V)+32)
if i!=0{goto ad
}
u:W=0
b3= *_i32(a,uint32(b)+100)
Fn37099(m,b,W,b3,9812476,W)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
j=d
n=W
k=g
goto b
O:bV= *_i32(a,uint32(aH+D<<2-8))
aI=bV
goto P
Q:bX= *_i32(a,uint32(d))
if bX==4{goto aa
}
goto R
ad:aK= *_i32(a,uint32(b)+68)
if aK!=0{goto ae
}
af:aL= *_i32(a,uint32(i)+8)
if aL==0{goto v
}
b6=int32(*_u8(a,uint32(aL)))
if b6!=32{goto v
}
aM= *_i32(a,uint32(i))
if aM!=0{aO=aM
goto w
}
X=Fn37195(m,b,i)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *_i32(a,uint32(V)+32)
*_i32(a,uint32(b8))=X
if X!=0{aO=X
goto w
}
j=d
n=0
k=g
goto b
ab:U= *_i32(a,uint32(T))
if U==0{goto u
}
b2= *_i32(a,uint32(U)+4)
if b2!=1{goto u
}
V=U
goto ac
f:cf=Fn37155(m,b,g,B,b0)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
j=d
n=cf
k=g
goto b
ae:b5= *_i32(a,uint32(aK)+8)
if b5==i{goto f
}
goto af
w: *_i32(a,uint32(b)+68)=aO
goto f
v:Y=0
if b==Y{l=Y
goto c
}
if i==0{l=Y
goto c
}
aN=b- -64
ag:E= *_i32(a,uint32(aN))
if E!=0{goto ah
}
ca= *_i32(a,uint32(b))
cb= *_i32(a,uint32(ca)+16)
if i!=cb{l=0
goto c
}
cc= *_i32(a,uint32(b)+68)
l=cc
c: *_i32(a,uint32(b)+68)=l
if l!=0{goto f
}
Z=0
cd= *_i32(a,uint32(b)+100)
Fn37099(m,b,Z,cd,9815870,Z)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
*_i32(a,uint32(b)+92)=2
j=d
n=Z
k=g
goto b
ah:b9= *_i32(a,uint32(E)+8)
if b9!=i{aN=E
goto ag
}
l=E
goto c
S:Fn16142(m,h)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto r
goto r
}
func Fn37657(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var F,e,af,ag,u,ah,d,ai,G,g,H,I,aj,b,ak,c int32
var al,am,v,J,an,q,ao,K,w,L,N,O,P,Q,R,S int32
var T,U,x,V,W,ap,aq,ar,as,at,au,av,X,Y,h,k int32
var y,z,n,o,A,aw,ax,ay,az,aA,aB,r,B,Z,aC,aD int32
var aa,s,aE,ab,ac,aF,ad,ae,t,aG,aH,p int32
var C,f,l,D,i,E,j int64
F=m.G0
e=F+ -64
m.G0=e
af= *_i32(a,uint32(l0)+16)
if af!=23733{goto e
}
f: *_i32(a,uint32(l0)+16)=23733
if l2==0{goto g
}
u= *_i32(a,uint32(l0))
if u!=0{goto h
}
d=Fn37541(m,1416,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if d==0{goto i
}
*_i32(a,uint32(l0)+40)=23734
*_i32(a,uint32(l0)+24)=23735
*_i32(a,uint32(l0)+20)=23736
*_i32(a,uint32(l0))=d
C= -1
*_i64(a,uint32(d)+248)=C
*_i64(a,uint32(d)+16)=C
*_i64(a,uint32(d)+336)=C
f=0
*_i64(a,uint32(d)+24)=f
*_i64(a,uint32(d)+8)=f
*_i64(a,uint32(d)+32)=f
*_i64(a,uint32(d)+40)=f
*_i64(a,uint32(d)+48)=f
*_i64(a,uint32(d)+344)=f
*_i64(a,uint32(d)+328)=f
*_i64(a,uint32(d)+352)=f
*_i64(a,uint32(d)+360)=f
*_i64(a,uint32(d)+368)=f
G=0
*_i32(a,uint32(d)+376)=G
g=d
H=G
j: *_i32(a,uint32(g)+64)=l3
I=0
*_i32(a,uint32(g)+56)=I
*_i32(a,uint32(g))=I
Fn37588(m,H,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
b=Fn37541(m,80,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if b==0{n=0
goto c
}
l=0
*_i64(a,uint32(b)+8)=l
*_i64(a,uint32(b))=l
*_i64(a,uint32(b)+40)=l
D=9223372036854775807
*_i64(a,uint32(b)+32)=D
*_i64(a,uint32(b)+24)=D
*_i64(a,uint32(b)+16)=D
*_i64(a,uint32(b)+48)=l
*_i64(a,uint32(b)+56)=l
*_i64(a,uint32(b)+64)=l
*_i64(a,uint32(b)+72)=512
c=Fn37541(m,144,l1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if c==0{goto k
}
i=0
*_i64(a,uint32(c)+48)=i
v=0
*_i32(a,uint32(c)+24)=v
*_i64(a,uint32(c)+16)=i
*_i64(a,uint32(c)+56)=i
*_i64(a,uint32(c)+64)=i
*_i64(a,uint32(c)+72)=i
E=9223372036854775807
*_i64(a,uint32(c)+40)=E
*_i32(a,uint32(c)+32)=v
*_i64(a,uint32(c)+8)=E
*_i64(a,uint32(c))=E
*_i64(a,uint32(c)+136)=i
*_i32(a,uint32(c)+80)= -1
J= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c)+16)=J
*_i64(a,uint32(c)+20)=i
an= *_i32(a,uint32(b)+12)
q=an+1
*_i32(a,uint32(b)+12)=q
ao= *_i32(a,uint32(b))
if ao==v{goto l
}
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(J)+20)=c
if int32(1)<<(uint(base.I32_clz(q)^31)%32)!=q{goto m
}
n:n=b
c: *_i32(a,uint32(g)+376)=n
if n==0{goto o
}
j=0
*_i64(a,uint32(e)+24)=j
*_i64(a,uint32(e)+56)=j
*_i64(a,uint32(e)+48)=j
*_i64(a,uint32(e)+40)=j
*_i64(a,uint32(e)+32)=j
*_i64(a,uint32(e)+16)=j
*_i64(a,uint32(e)+8)=j
*_i32(a,uint32(e)+24)=l3
o=g+388
A=F+ -56
aw= *_i32(a,uint32(A))
if aw!=0{t=8
goto d
}
ax=int32(*(*uint16)(unsafe.Add(a,_consts[163])))
*_u16(a,uint32(o)+4)=uint16(ax)
ay= *(*int32)(unsafe.Add(a,_consts[164]))
*_i32(a,uint32(o))=ay
az= *_i32(a,uint32(A)+16)
if 15<uint32(az){t=11
goto d
}
aA=0
*_u8(a,uint32(o)+6)=uint8(aA)
aB= *_i32(a,uint32(A)+16)
*_u8(a,uint32(o)+7)=uint8(aB)
r=g+394
B= -1
Z=2
p:aC=int32(*_u8(a,uint32(r+1)))
aD=int32(*_u8(a,uint32(r)))
aa=255
s=2
aE= *_i32(a,uint32((aD^B&aa)<<(uint(s)%32))+uint32(_consts[165]))
ab=8
ac=aE^int32(uint32(B)>>(uint(ab)%32))
aF= *_i32(a,uint32((aC^ac&aa)<<(uint(s)%32))+uint32(_consts[165]))
ad=aF^int32(uint32(ac)>>(uint(ab)%32))
ae=Z-s
if ae!=0{r=r+s
B=ad
Z=ae
goto p
}
*_i32(a,uint32(o)+8)=ad^ -1
t=0
d:if t!=0{p=t
goto b
}
*_i64(a,uint32(g)+380)=51539607552
aG=Fn37658(m,g,l1,l2,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
p=aG
b:m.G0=e- -64
return p
e:Fn37545(m,l0,l1)
a=m.M
ag=m.ExcPending
if ag==0{goto f
}
a:return 0
g:p=11
goto b
h:ah= *_i32(a,uint32(u)+376)
g=u
H=ah
goto j
i:p=5
goto b
k:Fn37542(m,b,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
n=0
goto c
l: *_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=c
n=b
goto c
m:K=base.I32_ctz(q)
w=K+2
L=w&7
if L!=0{goto q
}
U=w
x=c
r:if 6<=uint32(K){goto s
}
h=x
t:k= *_i32(a,uint32(h)+20)
y= *_i32(a,uint32(h)+16)
if y!=0{goto u
}
*_i32(a,uint32(b))=k
v: *_i32(a,uint32(k)+16)=y
z= *_i32(a,uint32(k)+24)
*_i32(a,uint32(h)+20)=z
if z!=0{goto w
}
x: *_i32(a,uint32(h)+16)=k
*_i32(a,uint32(k)+24)=h
goto n
q:N=w
O=c
P=L
y:Q=1
R=N-Q
S= *_i32(a,uint32(O)+16)
T=P-Q
if T!=0{N=R
O=S
P=T
goto y
}
U=R
x=S
goto r
s:V=U
W=x
z:ap= *_i32(a,uint32(W)+16)
aq= *_i32(a,uint32(ap)+16)
ar= *_i32(a,uint32(aq)+16)
as= *_i32(a,uint32(ar)+16)
at= *_i32(a,uint32(as)+16)
au= *_i32(a,uint32(at)+16)
av= *_i32(a,uint32(au)+16)
X= *_i32(a,uint32(av)+16)
Y=V-8
if Y!=0{V=Y
W=X
goto z
}
h=X
goto t
u: *_i32(a,uint32(y)+20)=k
goto v
w: *_i32(a,uint32(z)+16)=h
goto x
o:p=5
goto b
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
